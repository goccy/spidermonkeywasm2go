//go:build !arm64 && !amd64

package p8

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p7"
	"sync/atomic"
	"unsafe"
)

func Fn3878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cT, aBv, cu, aBw, aBx, Ai, aBy, aBz, pr, Aj, aBA, Ak, T1, aBB, Al, Am int32
	var aBC, k7, k8, An, aBD, Ao, T2, aBE, Ap, Aq, aBF, k9, g6, fY, aBG, Ar int32
	var aBH, As, aBI, aBJ, At, ps, h7, aBK, T3, fZ, Au, Av, Aw, T4, T5, aBL int32
	var aBM, T6, aBN, T7, aBO, ac, pt, aBP, T8, h8, eW, aBQ, pu, h9, aBR, aBS int32
	var aBT, aBU, aBV, aBW, aM, Ax, Ay, T9, ia, aBX, aBY, aBZ, aB0, o, p, q int32
	var l, d, h, r, ag, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, ad, dU, pv, pw, aB1, aB2, Ua, Ub, aB3, aB4, aB5, aB6, aB7 int32
	var Uc, Ud, aB8, aB9, px, Az, aCa, aCb, aCc, AA, aCd, aCe, aCf, dV, ib, Ue int32
	var ic, aCg, id, aCh, Uf, AB, Ug, Uh, Ui, la, Uj, ie, ig, Uk, aCi, py int32
	var aCj, aCk, pz, AC, AD, AE, aCl, aCm, AF, f0, AG, Ul, aCn, aCo, Um, Un int32
	var AH, AI, Uo, aCp, aCq, AJ, pA, Up, Uq, aCr, AK, eX, Ur, pB, aCs, aCt int32
	var pC, AL, AM, AN, aCu, aCv, AO, f1, Us, Ut, Uu, aCw, AP, ih, Uv, Uw int32
	var pD, aCx, Ux, aCy, Uy, AQ, AR, AS, AT, Uz, UA, UB, UC, UD, AU, lb int32
	var UE, UF, aCz, UG, aCA, UH, AV, AW, AX, UI, AY, UJ, UK, UL, UM, UN int32
	var UO, UP, UQ, aCB, AZ, A0, A1, A2, UR, US, UT, di, UU, A3, A4, aCC int32
	var UV, A5, aCD, UW, A6, A7, A8, UX, UY, UZ, A9, U0, Ba, U1, U2, pE int32
	var aCE, aCF, pF, Bb, Bc, Bd, aCG, aCH, Be, ii, aCI, Bf, Bg, aCJ, U3, U4 int32
	var U5, aCK, aCL, aCM, U6, aCN, aCO, U7, U8, U9, Va, aCP, Bh, lc, dW, aCQ int32
	var Vb, aCR, Bi, ld, aCS, pG, Vc, Vd, Bj, Bk, Ve, Vf, Vg, Vh, Vi, Vj int32
	var Bl, Bm, Vk, Vl, Vm, Vn, Vo, Vp, pH, Bn, aCT, pI, aCU, aCV, pJ, Bo int32
	var Bp, Bq, aCW, aCX, Br, f2, aCY, Vq, aCZ, le, pK, aC0, pL, bU, aC1, ep int32
	var pM, Bs, aC2, aC3, f3, Bt, aC4, lf, aC5, aC6, Vr, eY, aC7, aC8, ij, Bu int32
	var pN, aC9, aDa, Vs, Vt, eZ, Bv, aDb, lg, aDc, aDd, Vu, e0, aDe, aDf, ik int32
	var Bw, pO, aDg, aDh, Bx, eq, By, Vv, aDi, aDj, Vw, Vx, Bz, BA, Vy, aDk int32
	var aDl, BB, Vz, lh, li, VA, BC, VB, VC, cM, bR, pP, pQ, aDm, VD, aDn int32
	var VE, VF, VG, pR, VH, BD, aDo, aDp, aDq, aDr, VI, VJ, VK, VL, aDs, aDt int32
	var e1, dX, g7, pS, VM, BE, BF, aDu, il, VN, BG, VO, VP, VQ, BH, pT int32
	var VR, VS, VT, pU, BI, VU, VV, VW, BJ, pV, VX, VY, VZ, V0, er, pW int32
	var pX, aDv, BK, aDw, pY, lj, lk, V1, V2, V3, BL, ll, V4, aDx, pZ, BM int32
	var BN, p0, BO, V5, V6, V7, p1, lm, p2, V8, aDy, aDz, aDA, aDB, aDC, im int32
	var p3, V9, BP, Wa, Wb, aDD, Wc, Wd, We, Wf, BQ, Wg, aDE, aDF, Wh, Wi int32
	var Wj, Wk, BR, aDG, aDH, Wl, aDI, aDJ, aDK, Wm, aDL, aDM, Wn, Wo, Wp, aDN int32
	var aDO, aDP, BS, aDQ, p4, BT, aDR, aDS, Wq, Wr, Ws, Wt, Wu, aDT, aDU, Wv int32
	var Ww, aDV, aDW, Wx, Wy, Wz, WA, aDX, aDY, WB, bS, cv, p5, aDZ, aD0, ln int32
	var aD1, aD2, aD3, WC, BU, BV, aD4, aD5, aD6, WD, aD7, aD8, aD9, aEa, p6, aEb int32
	var aEc, p7, BW, BX, BY, aEd, aEe, BZ, p8, aEf, WE, aEg, WF, p9, qa, aEh int32
	var aEi, qb, B0, B1, B2, aEj, aEk, lo, aEl, WG, aEm, B3, WH, WI, lp, B4 int32
	var qc, qd, aEn, aEo, qe, B5, B6, B7, aEp, aEq, lq, WJ, WK, lr, aEr, WL int32
	var B8, aEs, aEt, aEu, in, WM, e2, B9, aEv, aEw, WN, Ca, WO, WP, WQ, WR int32
	var WS, WT, qf, qg, aEx, aEy, Cb, WU, WV, WW, Cc, Cd, aEz, g8, WX, aEA int32
	var aEB, io, WY, WZ, qh, W0, W1, ip, W2, aEC, cD, iq, aED, ir, ls, is int32
	var lt, qi, cU, aEE, W3, Ce, W4, W5, W6, aEF, W7, dE, cV, dF, W8, it int32
	var qj, qk, g9, ql, aEG, Cf, W9, Cg, Xa, aEH, Xb, Xc, Xd, Xe, Xf, ha int32
	var dY, f4, lu, hb, Xg, Xh, Xi, Xj, Ch, Xk, iu, iv, iw, lv, lw, Ci int32
	var Cj, qm, aEI, Xl, lx, Ck, Xm, Xn, aEJ, Xo, Xp, Xq, Xr, Xs, Xt, Xu int32
	var Xv, e3, es, e4, et, aEK, dG, e5, aEL, aEM, aEN, aEO, aEP, Cl, aEQ, aER int32
	var aES, aET, qn, aEU, aEV, Cm, aEW, Xw, aEX, Xx, Xy, Xz, XA, aEY, aEZ, Cn int32
	var Co, aE0, aE1, aE2, XB, aE3, aE4, aE5, aE6, qo, aE7, aE8, qp, Cp, Cq, Cr int32
	var aE9, aFa, Cs, qq, aFb, XC, aFc, XD, qr, qs, aFd, aFe, qt, Ct, Cu, Cv int32
	var aFf, aFg, ly, aFh, XE, aFi, Cw, XF, XG, lz, Cx, qu, qv, aFj, aFk, qw int32
	var Cy, Cz, CA, aFl, aFm, lA, XH, XI, lB, aFn, XJ, CB, aFo, CC, aFp, aFq int32
	var aFr, XK, aFs, aFt, aFu, aFv, qx, aFw, aFx, qy, CD, CE, CF, aFy, aFz, CG int32
	var qz, aFA, XL, aFB, XM, qA, qB, aFC, aFD, qC, CH, CI, CJ, aFE, aFF, lC int32
	var aFG, XN, aFH, CK, XO, XP, lD, CL, qD, qE, aFI, aFJ, qF, CM, CN, CO int32
	var aFK, aFL, lE, XQ, XR, lF, aFM, XS, CP, aFN, aFO, aFP, CQ, XT, XU, qG int32
	var aFQ, aFR, qH, CR, CS, CT, aFS, aFT, CU, cE, aFU, CV, CW, aFV, XV, XW int32
	var aFW, XX, XY, aFX, XZ, aFY, aFZ, X0, qI, aF0, aF1, qJ, CX, CY, CZ, aF2 int32
	var aF3, C0, e6, qK, aF4, X1, aF5, X2, X3, C1, C2, X4, aF6, aF7, C3, aF8 int32
	var X5, C4, X6, aF9, X7, C5, aGa, X8, aGb, aGc, aGd, X9, qL, C6, aGe, Ya int32
	var aGf, Yb, Yc, Yd, Ye, aGg, aGh, aGi, aGj, aGk, aGl, aGm, C7, Yf, qM, aGn int32
	var aGo, qN, C8, C9, Da, aGp, aGq, Db, hc, aGr, Dc, Dd, aGs, Yg, qO, Yh int32
	var Yi, qP, aGt, aGu, qQ, De, Df, Dg, aGv, aGw, Dh, f5, Yj, aGx, Yk, Di int32
	var aGy, aGz, Yl, aGA, Ym, aGB, Dj, aGC, aGD, qR, aGE, aGF, qS, Dk, Dl, Dm int32
	var aGG, aGH, Dn, Yn, aGI, aGJ, aGK, aGL, aGM, Yo, qT, Do, aGN, Yp, aGO, Yq int32
	var Yr, Ys, Yt, aGP, aGQ, aGR, aGS, aGT, Dp, aGU, ix, Yu, Yv, qU, Yw, Yx int32
	var iy, Yy, aGV, cF, iz, aGW, iA, lG, iB, lH, qV, cW, aGX, Yz, Dq, YA int32
	var YB, YC, aGY, YD, dH, cX, dI, YE, iC, qW, qX, hd, qY, aGZ, Dr, YF int32
	var Ds, YG, aG0, YH, YI, YJ, YK, YL, he, dZ, f6, lI, hf, YM, YN, YO int32
	var YP, Dt, YQ, iD, iE, iF, lJ, lK, Du, Dv, qZ, aG1, YR, lL, Dw, YS int32
	var YT, aG2, YU, YV, YW, YX, YY, YZ, Y0, Y1, e7, eu, e8, ev, aG3, dJ int32
	var e9, aG4, aG5, aG6, aG7, aG8, Dx, aG9, aHa, aHb, aHc, Dy, Y2, aHd, aHe, aHf int32
	var Y3, Dz, q0, iG, aHg, Y4, Y5, q1, aHh, Y6, aHi, Y7, Y8, Y9, Za, Zb int32
	var aHj, Zc, aHk, q2, DA, DB, aHl, Zd, DC, aHm, Ze, DD, DE, DF, Zf, Zg int32
	var Zh, DG, Zi, DH, Zj, Zk, Zl, q3, aHn, aHo, q4, DI, DJ, DK, aHp, aHq int32
	var DL, ew, aHr, q5, aHs, aHt, q6, DM, DN, DO, aHu, aHv, DP, Zm, Zn, Zo int32
	var q7, aHw, aHx, q8, DQ, DR, DS, aHy, aHz, DT, hg, aHA, DU, DV, aHB, Zp int32
	var d0, DW, Zq, aHC, aHD, Zr, Zs, DX, DY, Zt, aHE, aHF, DZ, aHG, aHH, aHI int32
	var aHJ, aHK, aHL, Zu, hh, fa, aHM, q9, aHN, Zv, Zw, aHO, iH, aHP, Zx, D0 int32
	var Zy, Zz, ZA, lM, ZB, iI, iJ, ZC, aHQ, ra, aHR, aHS, rb, D1, D2, D3 int32
	var aHT, aHU, D4, f7, D5, ZD, aHV, aHW, ZE, ZF, D6, D7, ZG, aHX, aHY, D8 int32
	var rc, ZH, ZI, aHZ, ZJ, D9, rd, aH0, aH1, re, Ea, Eb, Ec, aH2, aH3, Ed int32
	var c1, rf, aH4, aH5, rg, Ee, Ef, Eg, aH6, aH7, Eh, Ei, Ej, ZK, ZL, ZM int32
	var Ek, El, ZN, aH8, aH9, Em, aIa, aIb, aIc, aId, ZO, ZP, aIe, aIf, ZQ, ZR int32
	var ZS, rh, En, aIg, ZT, aIh, ZU, ri, Eo, aIi, aIj, ZV, aIk, ZW, ZX, ZY int32
	var ZZ, aIl, aIm, aIn, aIo, aIp, aIq, f8, fb, aIr, aIs, Z0, aIt, Z1, Z2, Z3 int32
	var Z4, aIu, aIv, Z5, aIw, Z6, iK, aIx, aIy, Z7, aIz, aIA, aIB, aIC, Z8, Z9 int32
	var aaa, aab, aac, Ep, rj, rk, lN, hi, Eq, aID, aIE, aIF, aad, aae, aaf, aag int32
	var aIG, aah, aai, rl, iL, lO, aIH, aII, aaj, aak, Er, lP, rm, aIJ, aIK, aIL int32
	var aIM, rn, aal, aIN, aam, aan, aIO, Es, lQ, aIP, aIQ, aIR, aIS, aIT, aao, aap int32
	var aIU, aaq, aIV, aIW, aIX, Et, aIY, aIZ, aI0, aI1, aI2, dq, Eu, dd, a7, aI3 int32
	var aI4, Ev, Ew, aI5, d1, Ex, d2, dr, f9, ro, Ey, aar, dK, aas, rp, Ez int32
	var aat, aau, EA, EB, aav, rq, lR, aaw, d3, iM, fc, fd, EC, aax, aay, rr int32
	var aaz, d4, rs, ED, aaA, EE, aaB, EF, EG, EH, aaC, rt, iN, aaD, aI6, aaE int32
	var ru, EI, aaF, aaG, EJ, aI7, EK, aI8, aaH, aaI, aI9, aaJ, aaK, aJa, aaL, aaM int32
	var EL, aaN, aaO, aJb, aJc, aaP, aaQ, aaR, aaS, aaT, aaU, aJd, lS, rv, rw, rx int32
	var ry, EM, aJe, aJf, lT, rz, aaV, aJg, aaW, aaX, aaY, lU, rA, rB, rC, rD int32
	var EN, aJh, aJi, lV, rE, aaZ, aJj, aa0, aa1, aa2, lW, rF, rG, rH, EO, aa3 int32
	var aJk, aa4, aa5, EP, EQ, rI, ER, ES, ET, EU, EV, aa6, aJl, aa7, aa8, aa9 int32
	var EW, aba, aJm, hj, EX, abb, aJn, EY, EZ, abc, aJo, abd, E0, abe, aJp, abf int32
	var abg, abh, abi, iO, iP, hk, iQ, hl, rJ, aJq, aJr, rK, E1, E2, E3, aJs int32
	var aJt, E4, an, aJu, abj, aJv, aJw, aJx, aJy, abk, abl, lX, aJz, aJA, aJB, E5 int32
	var abm, abn, abo, E6, E7, abp, abq, aJC, abr, aJD, aJE, rL, E8, aJF, aJG, aJH int32
	var E9, aJI, aJJ, aJK, abs, rM, aJL, aJM, rN, Fa, Fb, Fc, aJN, aJO, Fd, cG int32
	var aJP, Fe, Ff, aJQ, abt, aJR, abu, aJS, abv, rO, aJT, aJU, rP, Fg, Fh, Fi int32
	var aJV, aJW, Fj, fe, rQ, aJX, abw, aJY, abx, aby, Fk, Fl, abz, aJZ, aJ0, Fm int32
	var aJ1, abA, Fn, abB, aJ2, abC, Fo, aJ3, abD, aJ4, rR, Fp, aJ5, aJ6, aJ7, Fq int32
	var aJ8, aJ9, aKa, aKb, aKc, rS, aKd, aKe, rT, Fr, Fs, Ft, aKf, aKg, Fu, rU int32
	var abE, aKh, abF, aKi, abG, rV, rW, aKj, aKk, rX, Fv, Fw, Fx, aKl, aKm, lY int32
	var aKn, abH, aKo, Fy, abI, abJ, lZ, Fz, rY, rZ, aKp, aKq, r0, FA, FB, FC int32
	var aKr, aKs, l3, abK, abL, l4, aKt, abM, FD, aKu, r1, FE, aKv, aKw, aKx, FF int32
	var aKy, aKz, aKA, aKB, aKC, r2, aKD, aKE, r3, FG, FH, FI, aKF, aKG, FJ, r4 int32
	var abN, abO, aKH, abP, r5, r6, aKI, aKJ, r7, FK, FL, FM, aKK, aKL, l5, aKM int32
	var abQ, aKN, FN, abR, abS, l6, FO, r8, r9, aKO, aKP, sa, FP, FQ, FR, aKQ int32
	var aKR, l7, abT, abU, l8, aKS, abV, FS, aKT, aKU, aKV, abW, abX, aKW, aKX, sb int32
	var FT, aKY, aKZ, aK0, FU, aK1, aK2, aK3, l9, FV, sc, sd, aK4, abY, aK5, abZ int32
	var se, sf, ab0, ab1, sg, sh, aK6, aK7, aK8, ab2, aK9, aLa, aLb, aLc, aLd, si int32
	var aLe, aLf, sj, FW, FX, FY, aLg, aLh, FZ, ff, aLi, aLj, aLk, aLl, sk, aLm int32
	var aLn, sl, F0, F1, F2, aLo, aLp, F3, hm, aLq, aLr, aLs, aLt, aLu, aLv, aLw int32
	var aLx, aLy, ab3, aLz, aLA, ab4, ab5, ab6, aLB, aLC, iR, aLD, ab7, F4, ab8, ab9 int32
	var aca, ma, acb, iS, iT, acc, aLE, sm, aLF, aLG, sn, F5, F6, F7, aLH, aLI int32
	var F8, ga, F9, acd, aLJ, aLK, ace, acf, Ga, Gb, acg, aLL, aLM, Gc, so, ach int32
	var aci, aLN, sp, aLO, aLP, aLQ, aLR, aLS, aLT, Gd, Ge, Gf, mb, Gg, Gh, Gi int32
	var Gj, Gk, Gl, Gm, Gn, Go, Gp, Gq, Gr, Gs, Gt, Gu, Gv, Gw, Gx, aLU int32
	var acj, aLV, bh, bi, bj, bV, f, ak, cN, bk, cw, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, sq, Gy, aLW, ack, acl, aLX, acm int32
	var Gz, GA, sr, GB, aLY, aLZ, acn, ss, aL0, aco, acp, acq, acr, mc, st, aL1 int32
	var aL2, GC, su, aL3, acs, act, GD, acu, md, me, acv, GE, acw, acx, cO, bT int32
	var sv, sw, aL4, acy, aL5, acz, acA, acB, sx, acC, GF, aL6, aL7, aL8, aL9, acD int32
	var acE, acF, acG, aMa, aMb, fg, d5, hn, sy, acH, GG, GH, aMc, iU, acI, GI int32
	var acJ, acK, acL, GJ, sz, acM, acN, acO, sA, GK, acP, acQ, acR, GL, sB, acS int32
	var acT, acU, acV, ex, sC, sD, aMd, GM, aMe, sE, mf, mg, acW, acX, acY, GN int32
	var mh, acZ, aMf, sF, GO, GP, sG, GQ, ac0, ac1, ac2, sH, mi, sI, ac3, aMg int32
	var aMh, aMi, aMj, aMk, iV, sJ, ac4, GR, ac5, ac6, aMl, ac7, ac8, ac9, ada, GS int32
	var adb, aMm, aMn, adc, add, ade, adf, GT, aMo, aMp, adg, adh, adi, aMq, aMr, aMs int32
	var aMt, aMu, aMv, adj, adk, adl, sK, sL, sM, aMw, aMx, mj, sN, mk, ml, aMy int32
	var aMz, aMA, sO, aMB, aMC, adm, aMD, adn, iW, ado, iX, adp, aME, sP, GU, aMF int32
	var adq, aMG, aMH, GV, aMI, aMJ, aMK, c2, c3, c4, aML, aMM, aMN, GW, aMO, aMP int32
	var adr, aMQ, aMR, ads, adt, adu, aMS, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, bW, bX, bY, cx, a9, bZ int32
	var Z, b0, b1, b2, bd, cy, b3, b4, b5, b6, b7, b8, b9, ca, aMT, gb int32
	var GX, aMU, aMV, gc, GY, aMW, aMX, GZ, aMY, aMZ, adv, G2, aM0, d6, aM1, sQ int32
	var aM2, aM3, sR, G3, G4, G5, aM4, aM5, G6, iY, G7, adw, adx, ady, aM6, G8 int32
	var iZ, adz, adA, sS, aM7, adB, aM8, adC, G9, Ha, Hb, Hc, adD, adE, adF, adG int32
	var adH, Hd, mm, adI, adJ, aM9, adK, aNa, adL, He, Hf, adM, Hg, Hh, adN, adO int32
	var adP, adQ, aNb, adR, adS, aNc, Hi, adT, gd, aNd, aNe, i0, aNf, adU, Hj, adV int32
	var adW, adX, mn, adY, i1, i2, adZ, aNg, sT, aNh, aNi, sU, Hk, Hl, Hm, aNj int32
	var aNk, Hn, ge, Ho, ad0, aNl, aNm, ad1, ad2, Hp, Hq, ad3, aNn, aNo, Hr, sV int32
	var ad4, ad5, aNp, ad6, Hs, ad7, aNq, aNr, ad8, ad9, Ht, Hu, aea, aNs, aNt, Hv int32
	var aeb, aec, aed, aee, aNu, aNv, aNw, aNx, aNy, aNz, aNA, aNB, aNC, aND, aNE, aNF int32
	var aNG, aNH, aef, aeg, aeh, aei, aej, i3, aNI, aNJ, aNK, aek, sW, ael, Hw, Hx int32
	var aNL, aNM, aN, Hy, Hz, aem, i4, aNN, aNO, aNP, aNQ, G, H, I, c, n int32
	var J, ah, i, K, L, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, ae, d7, sX, sY, aNR, aNS, aen, aeo, aNT, aNU, aNV, aNW, aNX, aep, aeq int32
	var aNY, aNZ, mo, sZ, aN0, aN1, aN2, HA, aN3, aN4, aer, HB, s0, aes, s1, aet int32
	var HC, HD, aN5, d8, i5, aeu, i6, aN6, i7, aN7, aev, HE, aew, aex, aey, mp int32
	var aez, i8, i9, aeA, aN8, s2, aN9, aOa, s3, HF, HG, HH, aOb, aOc, HI, gf int32
	var HJ, aeB, aOd, aOe, aeC, aeD, HK, HL, aeE, aOf, aOg, HM, s4, aeF, aeG, aOh int32
	var HN, fh, aeH, s5, aOi, aOj, s6, HO, HP, HQ, aOk, aOl, HR, gg, aeI, aeJ int32
	var aeK, aOm, HS, ja, aeL, aeM, s7, aOn, aeN, aOo, aeO, HT, HU, HV, aeP, HW int32
	var aeQ, aeR, aeS, aeT, HX, mq, aeU, aeV, aOp, aeW, aOq, aeX, HY, HZ, aeY, H0 int32
	var H1, aeZ, ae0, ae1, ae2, ae3, ae4, ae5, ae6, aOr, H2, H3, H4, H5, ae7, ae8 int32
	var ae9, dj, afa, H6, H7, aOs, afb, H8, aOt, afc, H9, Ia, Ib, afd, afe, aff int32
	var Ic, afg, Id, afh, afi, s8, aOu, aOv, s9, Ie, If, Ig, aOw, aOx, Ih, jb int32
	var aOy, Ii, Ij, aOz, afj, afk, afl, aOA, aOB, aOC, afm, aOD, aOE, afn, afo, afp int32
	var afq, aOF, Ik, mr, d9, aOG, afr, aOH, Il, ms, aOI, ta, afs, aft, Im, afu int32
	var In, afv, afw, afx, afy, afz, Io, afA, Ip, afB, afC, afD, afE, afF, tb, Iq int32
	var aOJ, tc, aOK, aOL, td, Ir, Is, It, aOM, aON, Iu, gh, aOO, afG, aOP, mt int32
	var te, aOQ, tf, cb, aOR, ey, tg, Iv, aOS, aOT, gi, Iw, aOU, mu, aOV, aOW int32
	var afH, fi, aOX, aOY, jc, Ix, th, aOZ, aO0, afI, afJ, fj, Iy, aO1, mv, aO2 int32
	var aO3, afK, fk, aO4, aO5, jd, Iz, ti, aO6, aO7, IA, ez, IB, afL, aO8, aO9 int32
	var afM, afN, IC, ID, afO, aPa, aPb, IE, afP, tj, je, afQ, IF, afR, afS, cH int32
	var aK, IG, mw, aPc, afT, afU, IH, jf, jg, aPd, aPe, afV, afW, jh, ji, tk int32
	var afX, afY, II, aPf, aPg, aPh, aPi, afZ, af0, af1, af2, aPj, aPk, af3, IJ, tl int32
	var af4, tm, af5, IK, IL, af6, aPl, aPm, fl, cP, ea, tn, gj, af7, IM, IN int32
	var aPn, af8, ho, IO, af9, aga, mx, my, agb, mz, mA, to, IP, agc, agd, age int32
	var tp, IQ, agf, agg, mB, mC, agh, mD, mE, tq, IR, agi, agj, agk, agl, tr int32
	var ds, ts, aPo, IS, agm, tt, tu, agn, IT, IU, tv, ago, hp, agp, jj, tw int32
	var aPp, IV, IW, tx, IX, agq, agr, ags, IY, jk, agt, aPq, mF, agu, mG, mH int32
	var agv, jl, jm, agw, mI, mJ, agx, hq, jn, agy, agz, agA, ty, tz, jo, agB int32
	var agC, tA, tB, agD, IZ, I0, aPr, aPs, tC, tD, agE, I1, I2, aPt, jp, tE int32
	var agF, agG, agH, agI, agJ, agK, aPu, I3, aPv, I4, aPw, agL, agM, agN, agO, agP int32
	var tF, tG, agQ, I5, I6, agR, aPx, aPy, aPz, agS, aPA, aPB, agT, agU, agV, aPC int32
	var aPD, aPE, I7, aPF, mK, tH, aPG, aPH, agW, agX, agY, agZ, ag0, aPI, aPJ, ag1 int32
	var ag2, aPK, aPL, ag3, ag4, ag5, aPM, aPN, ag6, I8, tI, ag7, tJ, ag8, tK, I9 int32
	var ag9, aPO, ai, ap, aPP, aha, ahb, mL, aPQ, aPR, ahc, ahd, ahe, gk, aPS, aPT int32
	var aPU, ahf, Ja, Jb, aPV, aPW, aPX, ahg, ahh, tL, tM, ahi, Jc, Jd, aPY, aPZ int32
	var tN, aP0, aP1, tO, Je, Jf, Jg, aP2, aP3, Jh, tP, aP4, ahj, aP5, ahk, tQ int32
	var tR, aP6, aP7, tS, Ji, Jj, Jk, aP8, aP9, mM, aQa, ahl, aQb, Jl, ahm, ahn int32
	var mN, Jm, tT, tU, aQc, aQd, tV, Jn, Jo, Jp, aQe, aQf, mO, aho, ahp, mP int32
	var aQg, ahq, Jq, aQh, ahr, ahs, mQ, jq, aQi, aQj, aht, ahu, gl, mR, fm, jr int32
	var aQk, aQl, Jr, hr, ahv, tW, aQm, aQn, ahw, Js, tX, ahx, tY, gm, Jt, ahy int32
	var ahz, ahA, ahB, Ju, Jv, ahC, tZ, ahD, ahE, ahF, ahG, mS, ahH, t0, ahI, mT int32
	var mU, ahJ, mV, mW, ahK, ahL, Jw, aQo, aQp, aQq, ahM, ahN, mX, mY, aQr, aQs int32
	var ahO, ahP, t1, t2, aQt, aQu, t3, aQv, aQw, t4, Jx, Jy, Jz, aQx, aQy, JA int32
	var t5, aQz, ahQ, aQA, ahR, t6, t7, aQB, aQC, t8, JB, JC, JD, aQD, aQE, mZ int32
	var aQF, ahS, aQG, JE, ahT, ahU, m0, JF, t9, ua, aQH, aQI, ub, JG, JH, JI int32
	var aQJ, aQK, m1, ahV, ahW, m2, aQL, ahX, JJ, aQM, JK, aQN, aQO, aQP, ahY, ahZ int32
	var m3, m4, aQQ, aQR, ah0, ah1, uc, ud, aQS, aQT, ue, aQU, aQV, uf, JL, JM int32
	var JN, aQW, aQX, JO, ug, aQY, ah2, aQZ, ah3, uh, ui, aQ0, aQ1, uj, JP, JQ int32
	var JR, aQ2, aQ3, m5, aQ4, ah4, aQ5, JS, ah5, ah6, m6, JT, uk, ul, aQ6, aQ7 int32
	var um, JU, JV, JW, aQ8, aQ9, m7, ah7, ah8, m8, aRa, ah9, JX, aRb, aia, aib int32
	var m9, aRc, aRd, aic, aid, aie, js, aif, aig, un, aRe, aRf, uo, JY, JZ, J0 int32
	var aRg, aRh, J1, cI, aRi, J2, J3, aRj, aih, aii, aRk, aij, aik, aRl, ail, aRm int32
	var aRn, aim, up, aRo, aRp, uq, J4, J5, J6, aRq, aRr, J7, fn, ur, aRs, ain int32
	var aRt, aio, aip, J8, J9, aiq, aRu, aRv, Ka, aRw, air, Kb, ais, aRx, ait, Kc int32
	var aRy, aiu, aRz, aRA, aRB, aiv, us, Kd, aRC, aiw, aRD, aix, aiy, aiz, aiA, aRE int32
	var aRF, aRG, aRH, aRI, aiB, aiC, na, aRJ, aRK, aiD, aiE, aiF, jt, aiG, ut, aRL int32
	var aRM, uu, Ke, Kf, Kg, aRN, aRO, Kh, hs, aRP, Ki, Kj, aRQ, aiH, uv, aiI int32
	var aiJ, uw, aRR, aRS, ux, Kk, Kl, Km, aRT, aRU, Kn, gn, aiK, aRV, aiL, Ko int32
	var aRW, aRX, aiM, aRY, aiN, aRZ, Kp, aR0, aR1, uy, aR2, aR3, uz, Kq, Kr, Ks int32
	var aR4, aR5, Kt, aiO, aR6, aR7, aR8, aR9, aSa, aiP, uA, Ku, aSb, aiQ, aSc, aiR int32
	var aiS, aiT, aiU, aSd, aSe, aSf, aSg, aSh, Kv, aSi, ju, aiV, aiW, uB, aiX, aiY int32
	var ht, aiZ, ai0, ba, hu, aSj, jv, aSk, dL, nb, nc, hv, uC, c5, aSl, ai1 int32
	var Kw, ai2, ai3, uD, uE, ai4, uF, uG, aSm, ai5, dM, cc, dk, ai6, hw, uH int32
	var ai7, uI, uJ, hx, aSn, Kx, ai8, ai9, uK, uL, aja, nd, ne, aSo, ajb, ajc int32
	var ajd, aje, ajf, ajg, hy, eb, gp, hz, nf, hA, ajh, aji, ajj, ajk, ajl, uM int32
	var uN, ajm, ng, nh, jw, ni, jx, jy, nj, nk, Ky, ajn, hB, jz, uO, aSp int32
	var Kz, KA, uP, uQ, ajo, gq, jA, aSq, ajp, ajq, ajr, aSr, ajs, ajt, aju, ajv int32
	var ajw, ajx, ajy, uR, uS, ajz, uT, uU, uV, uW, uX, fo, gr, gs, fp, aSs int32
	var dt, fq, aSt, aSu, aSv, aSw, aSx, KB, aSy, aSz, ajA, KC, uY, ajB, uZ, ajC int32
	var KD, KE, aSA, aSB, KF, ajD, aSC, aSD, aSE, ajE, aSF, KG, u0, u1, aSG, aSH int32
	var ajF, aSI, ajG, ajH, ajI, ajJ, ajK, nl, nm, aSJ, aSK, ajL, ajM, u2, u3, aSL int32
	var KH, aSM, aSN, aSO, aSP, aSQ, ajN, ajO, ajP, nn, u4, aSR, aSS, aST, KI, aSU int32
	var aSV, ajQ, KJ, u5, ajR, u6, ajS, KK, KL, aSW, u7, KM, KN, aSX, ajT, KO int32
	var aSY, ajU, KP, KQ, KR, ajV, ajW, ajX, KS, ajY, KT, ajZ, aj0, aj1, u8, aSZ int32
	var aS0, u9, KU, KV, KW, aS1, aS2, KX, eA, aS3, va, aS4, aS5, vb, KY, KZ int32
	var K0, aS6, aS7, K1, aj2, aj3, aj4, vc, aS8, aS9, vd, K2, K3, K4, aTa, aTb int32
	var K5, hC, aTc, K6, K7, aTd, aj5, ec, K8, aj6, aTe, aTf, aj7, aj8, K9, La int32
	var aj9, aTg, aTh, Lb, aTi, aTj, aTk, aTl, aTm, aTn, Lc, Ld, aTo, gt, aka, aTp int32
	var aTq, jB, akb, akc, ve, akd, ake, hD, akf, akg, bb, hE, aTr, jC, aTs, dN int32
	var no, np, hF, vf, c6, aTt, akh, Le, aki, akj, vg, vh, akk, vi, vj, aTu int32
	var akl, dO, cd, dl, akm, hG, vk, akn, vl, vm, hH, aTv, Lf, ako, akp, vn int32
	var vo, akq, nq, nr, aTw, akr, aks, akt, aku, akv, akw, hI, ed, gu, hJ, ns int32
	var hK, akx, aky, akz, akA, akB, vp, vq, akC, nt, nu, jD, nv, jE, jF, nw int32
	var nx, Lg, akD, hL, jG, vr, aTx, Lh, Li, vs, vt, akE, gv, jH, aTy, akF int32
	var akG, akH, aTz, akI, akJ, akK, akL, akM, akN, akO, vu, vv, akP, vw, vx, vy int32
	var vz, vA, fr, gw, gx, fs, aTA, du, ft, aTB, aTC, aTD, aTE, aTF, Lj, aTG int32
	var aTH, akQ, Lk, vB, akR, vC, akS, Ll, Lm, aTI, aTJ, ny, aTK, aTL, vD, aTM int32
	var akT, aTN, akU, akV, akW, akX, akY, nz, aTO, aTP, akZ, ak0, vE, vF, Ln, ak1 int32
	var vG, ak2, Lo, Lp, ak3, ak4, ak5, Lq, hM, fu, aTQ, vH, aTR, ak6, ak7, aTS int32
	var jI, aTT, ak8, Lr, ak9, ala, alb, nA, alc, jJ, jK, ald, aTU, vI, aTV, aTW int32
	var vJ, Ls, Lt, Lu, aTX, aTY, Lv, gy, Lw, ale, aTZ, aT0, alf, alg, Lx, Ly int32
	var alh, aT1, aT2, Lz, vK, ali, alj, aT3, alk, LA, vL, aT4, aT5, vM, LB, LC int32
	var LD, aT6, aT7, LE, c7, vN, aT8, aT9, vO, LF, LG, LH, aUa, aUb, LI, LJ int32
	var LK, all, alm, aln, LL, LM, alo, aUc, aUd, LN, aUe, aUf, aUg, aUh, alp, alq int32
	var aUi, aUj, alr, als, alt, vP, LO, aUk, alu, aUl, LP, vQ, vR, aUm, aUn, alv int32
	var aUo, alw, alx, aly, alz, aUp, alA, nB, nC, aUq, aUr, alB, alC, vS, vT, aUs int32
	var aUt, aUu, dP, fv, aUv, aUw, alD, aUx, alE, alF, alG, alH, aUy, aUz, alI, LQ int32
	var vU, alJ, vV, alK, LR, LS, aUA, LT, jL, aUB, aUC, alL, aUD, alM, vW, alN int32
	var alO, alP, aUE, aUF, alQ, alR, alS, alT, alU, aUG, vX, vY, jM, dQ, aUH, LU int32
	var aUI, aUJ, alV, alW, alX, alY, aUK, aUL, alZ, LV, vZ, al0, v0, al1, v1, v2 int32
	var v3, hN, nD, aUM, aUN, LW, aUO, aUP, al2, LX, v4, al3, v5, al4, v6, v7 int32
	var LY, jN, v8, aUQ, aUR, LZ, aUS, aUT, al5, L0, v9, al6, wa, al7, L2, L3 int32
	var aUU, wb, aUV, aUW, jO, al8, aUX, aUY, aUZ, aU0, aU1, al9, ama, aU2, amb, aU3 int32
	var aU4, aU5, L5, aU6, aU7, aU8, aU9, aVa, ee, wc, gz, aj, aVb, aVc, L6, aVd int32
	var aVe, amc, dv, L7, c8, a8, jP, wd, aVf, L9, Ma, Mb, aVg, eB, we, gA int32
	var fw, amd, ame, nE, hO, nF, amf, amg, nG, dm, amh, gB, fx, ami, amj, nH int32
	var Mc, fy, amk, wf, aml, wg, Md, amm, amn, wh, nI, nJ, amo, amp, eC, ef int32
	var hP, eg, amq, gC, fz, amr, ams, nK, amt, amu, jQ, amv, nL, dn, amw, gD int32
	var fA, amx, amy, nM, nN, amz, wi, amA, wj, Me, amB, amC, jR, jS, jT, amD int32
	var aVh, amE, amF, amG, amH, wk, wl, hQ, wm, fB, hR, fC, fD, wn, amI, nO int32
	var dR, amJ, aVi, amK, amL, amM, Mf, Mg, fE, Mh, amN, wo, amO, wp, amP, wq int32
	var amQ, wr, ws, amR, amS, amT, amU, amV, Mi, wt, amW, wu, amX, wv, ww, amY int32
	var amZ, am0, am1, aVj, wx, am2, wy, wz, am3, aVk, am4, wA, am5, nP, wB, jU int32
	var wC, wD, wE, wF, am6, wG, am7, Mj, wH, aVl, am8, wI, wJ, am9, ana, aVm int32
	var anb, anc, and, nQ, wK, jV, wL, wM, wN, wO, ane, wP, anf, Mk, wQ, aVn int32
	var ang, wR, wS, anh, ani, aVo, anj, ank, anl, nR, wT, jW, wU, wV, wW, anm int32
	var wX, ann, wY, wZ, ano, anp, anq, anr, ans, ant, eD, fF, eh, fG, fH, eE int32
	var eF, fI, anu, aVp, anv, anw, anx, anz, anA, anB, aVq, aVr, Ml, anC, Mm, anD int32
	var anE, anF, w0, w1, w2, Mn, anG, aVs, anH, anI, anJ, eG, fJ, anK, aVt, anL int32
	var anM, anN, w3, w4, anO, aVu, Mo, anP, anQ, aVv, anR, anS, anT, anU, Mp, Mq int32
	var w5, Mr, hS, w6, aVw, aVx, w7, Ms, Mt, Mu, aVy, aVz, Mv, ao, aVA, anV int32
	var aVB, aVC, aVD, aVE, anW, anX, nS, aVF, aVG, aVH, Mw, anY, anZ, an0, Mx, My int32
	var an1, an2, aVI, an3, aVJ, aVK, nT, w8, aVL, aVM, aVN, Mz, aVO, aVP, an4, MA int32
	var w9, an5, xa, an6, MB, MC, aVQ, an7, xb, aVR, aVS, xc, MD, ME, MF, aVT int32
	var aVU, MG, cJ, aVV, MH, MI, aVW, an8, aVX, an9, aVY, aoa, xd, aVZ, aV0, xe int32
	var MJ, MK, ML, aV1, aV2, MM, fK, xf, aV3, aob, aV4, aoc, aod, MN, MO, aoe int32
	var aV5, aV6, MP, aV7, aof, MQ, aog, aV8, aoh, MR, aV9, aoi, aWa, nU, xg, aWb int32
	var aWc, aWd, MS, aWe, aWf, aoj, MT, xh, aok, xi, aol, MU, MV, aWg, aWh, aWi int32
	var xj, aWj, aWk, xk, MW, MX, MY, aWl, aWm, MZ, xl, aom, aWn, aon, aWo, aoo int32
	var xm, xn, aWp, aWq, xo, M0, M1, M2, aWr, aWs, nV, aWt, aop, aWu, M3, aoq int32
	var aor, nW, M4, xp, xq, aWv, aWw, xr, M5, M6, M7, aWx, aWy, nX, aos, aot int32
	var nY, aWz, aou, M8, aWA, nZ, xs, aWB, aWC, aWD, M9, aWE, aWF, aov, Na, xt int32
	var aow, xu, aox, Nb, Nc, aWG, aWH, aWI, xv, aWJ, aWK, xw, Nd, Ne, Nf, aWL int32
	var aWM, Ng, xx, aoy, aoz, aWN, aoA, xy, xz, aWO, aWP, xA, Nh, Ni, Nj, aWQ int32
	var aWR, n0, aWS, aoB, aWT, Nk, aoC, aoD, n1, Nl, xB, xC, aWU, aWV, xD, Nm int32
	var Nn, No, aWW, aWX, n2, aoE, aoF, n3, aWY, aoG, Np, aWZ, aW0, aW1, aoH, aoI int32
	var aW2, aW3, n4, xE, aW4, aW5, aW6, Nq, aW7, aW8, aoJ, Nr, xF, aoK, xG, aoL int32
	var Ns, Nt, aW9, n5, Nu, xH, xI, aXa, aoM, aXb, aoN, xJ, xK, aoO, aoP, xL int32
	var xM, aXc, aXd, aXe, aoQ, aXf, aXg, aXh, aXi, aXj, xN, aXk, aXl, xO, Nv, Nw int32
	var Nx, aXm, aXn, Ny, fL, aXo, aXp, aXq, aXr, xP, aXs, aXt, xQ, Nz, NA, NB int32
	var aXu, aXv, NC, hT, aXw, aXx, aXy, aXz, aXA, aXB, aXC, aXD, aXE, aoR, aXF, aXG int32
	var aoS, aoT, aoU, aXH, aXI, jX, aXJ, aoV, ND, aoW, aoX, aoY, n6, aoZ, jY, jZ int32
	var ao0, aXK, xR, aXL, aXM, xS, NE, NF, NG, aXN, aXO, NH, gE, NI, ao1, aXP int32
	var aXQ, ao2, ao3, NJ, NK, ao4, aXR, aXS, NL, xT, ao5, ao6, aXT, xU, aXU, aXV int32
	var aXW, aXX, aXY, aXZ, NM, NN, NO, NP, n7, NQ, NR, NS, NT, NU, NV, NW int32
	var NX, NY, NZ, N0, N1, N2, N3, N4, N5, N6, aX0, ao7, aX1, bz, bA, bB int32
	var cQ, e, ce, bC, cz, al, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, n8, xV, aX2, ao8, ao9, aX3, apa, N7, aX4, aX5, apb, N8 int32
	var xW, apc, xX, apd, N9, xY, Oa, n9, xZ, aX6, aX7, ape, x0, aX8, aX9, apf int32
	var Ob, x1, apg, x2, aph, Oc, x3, api, apj, j0, oa, aYa, aYb, Od, x4, aYc int32
	var aYd, apk, Oe, x5, apl, x6, apm, Of, x7, Og, apn, x8, j1, apo, Oh, app int32
	var apq, cK, aL, Oi, ob, aYe, apr, aps, Oj, j2, j3, aYf, aYg, apt, apu, j4 int32
	var j5, x9, apv, apw, Ok, aYh, aYi, aYj, aYk, apx, apy, apz, apA, aYl, aYm, apB int32
	var Ol, ya, apC, yb, apD, Om, On, apE, aYn, aYo, fM, cR, ei, yc, gF, apF int32
	var Oo, Op, aYp, apG, hU, Oq, apH, apI, oc, od, apJ, oe, of, yd, Or, apK int32
	var apL, apM, ye, Os, apN, apO, og, oh, apP, oi, oj, yf, Ot, apQ, apR, apS int32
	var apT, yg, dw, yh, aYq, Ou, apU, yi, yj, apV, Ov, Ow, yk, apW, hV, apX int32
	var j6, yl, aYr, Ox, Oy, ym, Oz, apY, apZ, ap0, OA, j7, ap1, aYs, ok, ap2 int32
	var ol, om, ap3, j8, j9, ap4, on, oo, ap5, hW, ka, ap6, ap7, ap8, yn, yo int32
	var kb, ap9, aqa, yp, yq, aqb, OB, OC, aYt, aYu, yr, ys, aqc, OD, OE, aYv int32
	var kc, yt, aqd, aqe, aqf, aqg, aqh, aqi, aYw, OF, aYx, OG, aYy, aqj, aqk, aql int32
	var aqm, aqn, yu, yv, aqo, OH, OI, aqp, aqq, aqr, aYz, op, oq, or, aYA, aYB int32
	var os, ot, ou, kd, aYC, aYD, aYE, aYF, aYG, aYH, aYI, yw, aYJ, aYK, aqs, OJ int32
	var yx, aqt, yy, aqu, OK, OL, aYL, aqv, ke, aqw, kf, aqx, aYM, ov, yz, aYN int32
	var aqy, aYO, aYP, OM, aYQ, aYR, aqz, ON, yA, aqA, yB, aqB, OO, OP, aYS, c9 int32
	var da, db, aYT, aYU, aYV, OQ, aYW, aYX, aqC, aYY, aYZ, aqD, aqE, aqF, aY0, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, cf, cg, ch, bc, ci, cA, aa, cj, ck, cl, be, cB, cm, cn int32
	var co, cp, cq, cr, cs, ct, aY1, gG, OR, aY2, aY3, gH, OS, aY4, aY5, OT int32
	var aY6, aY7, aqG, OU, aY8, ej, aY9, yC, aZa, aZb, yD, OV, OW, OX, aZc, aZd int32
	var OY, kg, OZ, aqH, aqI, aqJ, aZe, O0, kh, aqK, aqL, yE, aZf, aqM, aZg, aqN int32
	var O1, O2, O3, O4, aqO, aqP, aqQ, aqR, aqS, O5, ow, aqT, aqU, aZh, aqV, aZi int32
	var aqW, O6, O7, aqX, O8, O9, aqY, aqZ, aq0, aq1, aZj, aq2, aq3, aZk, Pa, aq4 int32
	var gI, aZl, aZm, ki, aZn, aq5, Pb, aq6, aq7, aq8, ox, aq9, kj, kk, ara, aZo int32
	var yF, aZp, aZq, yG, Pc, Pd, Pe, aZr, aZs, Pf, gJ, Pg, arb, aZt, aZu, arc int32
	var ard, Ph, Pi, are, aZv, aZw, Pj, yH, arf, arg, aZx, arh, Pk, ari, aZy, aZz int32
	var arj, ark, Pl, Pm, arl, aZA, aZB, Pn, arm, arn, aro, arp, aZC, aZD, aZE, aZF int32
	var aZG, aZH, aZI, aZJ, aZK, aZL, aZM, aZN, aZO, aZP, arq, arr, ars, art, aru, ek int32
	var Po, aZQ, eH, arv, aZR, aZS, aZT, aZU, aZV, aZW, aZX, aZY, aZZ, aZ0, arw, aZ1 int32
	var aZ2, aZ3, aZ4, arx, aZ5, aZ6, ary, yI, aZ7, aZ8, yJ, Pp, Pq, Pr, aZ9, a0a int32
	var Ps, de, arz, arA, arB, yK, arC, arD, a0b, Pt, arE, gK, a0c, a0d, kl, a0e int32
	var arF, Pu, arG, arH, arI, oy, arJ, km, kn, arK, a0f, yL, a0g, a0h, yM, Pv int32
	var Pw, Px, a0i, a0j, Py, gL, Pz, arL, a0k, a0l, arM, arN, PA, PB, arO, a0m int32
	var a0n, PC, yN, arP, arQ, a0o, arR, yO, arS, arT, arU, PD, arV, arW, arX, oz int32
	var oA, a0p, yP, a0q, a0r, yQ, PE, PF, PG, a0s, a0t, PH, yR, PI, a0u, arY int32
	var PJ, arZ, ar0, PK, ar1, ar2, PL, ar3, PM, PN, a0v, PO, PP, el, PQ, a0w int32
	var eI, ar4, a0x, a0y, a0z, a0A, a0B, a0C, a0D, a0E, a0F, a0G, ar5, a0H, a0I, a0J int32
	var a0K, ar6, a0L, a0M, ar7, yS, a0N, a0O, yT, PR, PS, PT, a0P, a0Q, PU, df int32
	var ar8, ar9, asa, yU, asb, asc, a0R, PV, asd, gM, a0S, a0T, ko, a0U, ase, PW int32
	var asf, asg, ash, oB, asi, kp, kq, asj, a0V, yV, a0W, a0X, yW, PX, PY, PZ int32
	var a0Y, a0Z, P0, gN, P1, ask, a00, a01, asl, asm, P2, P3, asn, a02, a03, P4 int32
	var yX, aso, asp, a04, asq, yY, asr, ass, ast, P5, asu, asv, asw, oC, oD, a05 int32
	var yZ, a06, a07, y0, P6, P7, P8, a08, a09, P9, y1, Qa, a1a, asx, Qb, asy int32
	var asz, Qc, asA, asB, Qd, asC, Qe, Qf, a1b, Qg, Qh, af, cY, hX, y2, g int32
	var y3, oE, y4, oF, gO, kr, hY, eJ, eK, eL, eM, dx, oG, asD, oH, asE int32
	var asF, a1c, Qi, a1d, a1e, Qj, a1f, a1g, a1h, a1i, a1j, a1k, a1l, a1m, am, oI int32
	var ks, gP, a1n, a1o, a1p, a1q, a1r, a1s, a1t, y5, a1u, asG, a1v, kt, asH, asI int32
	var asJ, a1w, a1x, asK, a1y, a1z, asL, asM, asN, asO, asP, y6, a1A, asQ, Qk, Ql int32
	var asR, a1B, asS, asT, asU, a1C, ku, a1D, fN, asV, asW, Qm, asX, Qn, a1E, asY int32
	var a1F, Qo, a1G, a1H, asZ, as0, a1I, a1J, a1K, as1, Qp, a1L, a1M, as2, a1N, a1O int32
	var a1P, a1Q, a1R, as3, as4, a1S, a1T, a1U, a1V, as5, a1W, a1X, as6, a1Y, a1Z, Qq int32
	var a10, Qr, eN, dy, as7, dg, a11, as8, cZ, Qs, a12, as9, Qt, ata, atb, a13 int32
	var atc, a14, atd, ate, Qu, a15, atf, a16, atg, ath, Qv, a17, ati, a18, atj, atk int32
	var Qw, a19, atl, a2a, atm, atn, Qx, a2b, ato, a2c, atp, atq, Qy, a2d, atr, a2e int32
	var ats, att, atu, a2f, atv, a2g, a2h, atw, Qz, a2i, atx, QA, aty, atz, a2j, atA int32
	var a2k, atB, atC, QB, a2l, atD, a2m, atE, atF, QC, a2n, atG, a2o, atH, atI, QD int32
	var a2p, atJ, a2q, atK, atL, QE, a2r, atM, a2s, atN, atO, QF, a2t, atP, a2u, atQ int32
	var atR, atS, a2v, atT, a2w, a2x, atU, atV, y7, kv, y8, a2y, QG, a2z, a2A, a2B int32
	var a2C, a2D, a2E, a2F, a2G, a2H, a2I, a2J, kw, atW, a2K, a2L, a2M, a2N, y9, atX int32
	var atY, atZ, at0, hZ, a2O, at1, kx, QH, at2, za, a2P, QI, zb, a2Q, at3, QJ int32
	var a2R, at4, QK, QL, QM, at5, at6, at7, QN, at8, QO, at9, a2S, a2T, a2U, aua int32
	var zc, aub, auc, ky, a2V, zd, aud, QP, ze, a2W, QQ, aue, QR, auf, aug, QS int32
	var auh, aui, auj, auk, aul, a2X, a2Y, aum, aun, auo, aup, auq, zf, QT, zg, QU int32
	var a2Z, aur, aus, aut, oJ, gQ, QV, auu, a20, QW, a21, fO, QX, a22, a23, a24 int32
	var a25, a26, auv, oK, auw, a27, a28, aux, auy, auz, a29, auA, a3a, a3b, a3c, auB int32
	var auC, auD, QY, a3d, dz, a3e, auE, eO, oL, a3f, a3g, a3h, zh, auF, auG, kz int32
	var oM, QZ, auH, auI, a3i, auJ, a3j, a3k, auK, a3l, a3m, a3n, a3o, a3p, auL, Q0 int32
	var auM, Q1, auN, auO, auP, Q2, auQ, Q3, a3q, auR, auS, auT, auU, zi, kA, auV int32
	var kB, a3r, Q4, a3s, auW, a3t, auX, a3u, auY, auZ, au0, Q5, au1, au2, oN, zj int32
	var Q6, au3, au4, a3v, au5, a3w, a3x, au6, a3y, a3z, a3A, a3B, a3C, au7, Q7, au8 int32
	var Q8, au9, ava, avb, Q9, avc, Ra, a3D, avd, ave, avf, avg, zk, kC, avh, kD int32
	var a3E, Rb, a3F, avi, a3G, avj, a3H, avk, avl, avm, Rc, avn, a3I, a3J, a3K, oO int32
	var a3L, kE, eP, zl, a3M, Rd, a3N, a3O, a3P, a3Q, a3R, a3S, a3T, a3U, a3V, a3W int32
	var Re, Rf, a3X, oP, a3Y, a3Z, a30, a31, avo, a32, fP, a33, a34, a35, a36, avp int32
	var avq, a37, avr, avs, Rg, fQ, a38, a39, Rh, a4a, a4b, a4c, avt, avu, a4d, Ri int32
	var a4e, a4f, a4g, avv, zm, a4h, avw, Rj, avx, Rk, avy, Rl, avz, a4i, avA, avB int32
	var avC, avD, eQ, a4j, gR, a4k, a4l, a4m, a4n, a4o, a4p, a4q, avE, a4r, a4s, a4t int32
	var a4u, a4v, Rm, a4w, a4x, avF, a4y, fR, a4z, a4A, a4B, a4C, avG, avH, a4D, avI int32
	var avJ, Rn, fS, a4E, a4F, Ro, a4G, a4H, a4I, avK, avL, a4J, Rp, a4K, a4L, a4M int32
	var avM, zn, a4N, avN, Rq, avO, Rr, avP, Rs, avQ, a4O, avR, avS, avT, avU, eR int32
	var a4P, gS, a4Q, a4R, a4S, a4T, a4U, a4V, a4W, avV, a4X, a4Y, a4Z, a40, a41, Rt int32
	var a42, a43, avW, gT, gU, gV, a44, a45, a46, a47, avX, avY, zo, a48, a49, a5a int32
	var zp, a5b, avZ, av0, av1, oQ, av2, av3, Ru, Rv, Rw, Rx, av4, zq, av5, Ry int32
	var av6, av7, av8, av9, Rz, awa, RA, awb, awc, awd, awe, awf, awg, RB, a5c, a5d int32
	var a5e, dA, gW, RC, ab, RD, kF, kG, kH, kI, kJ, a5f, RE, a5g, a5h, a5i int32
	var a5j, oR, k, awh, a5k, RF, zr, awi, kK, zs, a5l, a5m, zt, RG, RH, RI int32
	var a5n, a5o, RJ, em, oS, oT, a5p, RK, RL, awj, oU, zu, RM, a5q, awk, RN int32
	var a5r, a5s, awl, a5t, RO, awm, a5u, awn, kL, a5v, do, zv, RP, awo, a5w, awp int32
	var a5x, RQ, a5y, RR, awq, a5z, RS, a5A, awr, a5B, aws, a5C, a5D, awt, a5E, a5F int32
	var a5G, a5H, a5I, a5J, RT, en, RU, awu, awv, fT, aww, awx, awy, RV, zw, h0 int32
	var a5K, a5L, awz, a5M, awA, a5N, a5O, awB, a5P, a5Q, a5R, RW, awC, a5S, awD, a5T int32
	var awE, a5U, awF, a5V, a5W, a5X, a5Y, a5Z, a50, a51, zx, awG, a52, a53, a54, a55 int32
	var a56, a57, a58, a59, a6a, a6b, zy, a6c, a6d, zz, RX, RY, RZ, a6e, a6f, R0 int32
	var kM, zA, a6g, a6h, awH, a6i, a6j, a6k, a6l, a6m, a6n, zB, zC, a6o, a6p, zD int32
	var R1, R2, R3, a6q, a6r, R4, cC, awI, zE, a6s, a6t, zF, R5, R6, R7, a6u int32
	var a6v, R8, dc, a6w, R9, Sa, a6x, awJ, a6y, Sb, awK, a6z, a6A, awL, awM, Sc int32
	var Sd, awN, a6B, a6C, Se, Sf, a6D, zG, a6E, a6F, zH, Sg, Sh, Si, a6G, a6H int32
	var Sj, kN, awO, a6I, a6J, eS, Sk, awP, a6K, a6L, awQ, awR, Sl, Sm, awS, a6M int32
	var a6N, Sn, So, awT, awU, eo, awV, awW, fU, awX, awY, awZ, Sp, zI, h1, a6O int32
	var a6P, aw0, a6Q, aw1, a6R, a6S, aw2, a6T, a6U, a6V, Sq, aw3, a6W, aw4, a6X, aw5 int32
	var a6Y, aw6, a6Z, a60, a61, a62, dS, a63, aw7, a64, a65, Sr, a66, aw8, Ss, aw9 int32
	var eT, zJ, St, a67, axa, a68, axb, axc, a69, axd, a7a, Su, a7b, axe, a7c, a7d int32
	var a7e, a7f, a7g, axf, gX, a7h, Sv, a7i, Sw, a7j, oV, aq, zK, axg, axh, axi int32
	var Sx, a7k, a7l, a7m, axj, axk, a7n, a7o, a7p, axl, a7q, a7r, a7s, axm, a7t, a7u int32
	var axn, Sy, a7v, a7w, a7x, a7y, Sz, a7z, axo, a7A, a7B, a7C, a7D, a7E, axp, axq int32
	var a7F, a7G, axr, a7H, gY, zL, a7I, a7J, a7K, a7L, a7M, axs, a7N, axt, SA, a7O int32
	var a7P, a7Q, a7R, fV, zM, kO, a7S, axu, gZ, SB, SC, SD, axv, axw, a7T, SE int32
	var kP, dT, dB, a7U, j, a7V, axx, a7W, a7X, axy, a7Y, a7Z, a70, axz, a71, a72 int32
	var a73, SF, axA, SG, axB, axC, axD, a74, a75, axE, a76, a77, axF, a78, a79, SH int32
	var kQ, a8a, a8b, a8c, a8d, axG, axH, a8e, a8f, axI, a8g, a8h, axJ, a8i, a8j, axK int32
	var a8k, a8l, axL, SI, SJ, axM, a8m, a8n, axN, a8o, a8p, axO, a8q, a8r, axP, a8s int32
	var a8t, axQ, a8u, SK, oW, a8v, axR, a8w, a8x, a8y, a8z, axS, axT, axU, a8A, a8B int32
	var a8C, a8D, a8E, SL, a8F, a8G, axV, a8H, a8I, a8J, a8K, a8L, a8M, SM, a8N, zN int32
	var axW, axX, SN, a8O, a8P, oX, SO, axY, a8Q, axZ, ax0, h2, ax1, SP, kR, zO int32
	var ax2, ax3, ax4, a8R, ax5, a8S, ax6, a8T, SQ, zP, a8U, SR, ax7, SS, ST, ax8 int32
	var ax9, aya, ayb, a8V, ayc, a8W, SU, a8X, a8Y, a8Z, oY, a80, zQ, a81, a82, zR int32
	var SV, SW, SX, a83, a84, SY, ayd, a85, cS, aye, a86, zS, ayf, a87, ayg, SZ int32
	var oZ, ayh, dC, S0, o0, o1, o2, c0, o3, g0, S1, ayi, ayj, ayk, kS, S2 int32
	var S3, ayl, S4, a88, aym, ayn, ayo, S5, ayp, ayq, kT, a89, ayr, ays, ayt, a9a int32
	var ayu, ayv, a9b, ayw, ayx, a9c, ayy, ayz, ayA, a9d, ayB, ayC, S6, S7, ayD, ayE int32
	var ayF, ayG, ayH, ayI, ayJ, ayK, o4, ayL, ayM, ayN, ayO, S8, ayP, ayQ, ayR, zT int32
	var zU, ayS, ayT, ayU, ayV, ayW, ayX, ayY, ayZ, ay0, ay1, ay2, zV, zW, ay3, ay4 int32
	var ay5, ay6, S9, ay7, Ta, ay8, ay9, a9e, zX, aza, h3, azb, azc, zY, h4, azd int32
	var aze, o5, azf, a9f, azg, azh, o6, azi, azj, azk, azl, a9g, Tb, azm, azn, a9h int32
	var azo, azp, a9i, a9j, a9k, a9l, a9m, a9n, a9o, a9p, Tc, Td, Te, Tf, Tg, Th int32
	var Ti, Tj, a9q, fW, a9r, a9s, a9t, a9u, a9v, a9w, a9x, azq, a9y, a9z, a9A, azr int32
	var azs, a9B, a9C, Tk, Tl, Tm, a9D, azt, azu, azv, azw, azx, kU, a9E, o7, a9F int32
	var a9G, azy, azz, azA, azB, Tn, To, zZ, a9H, a9I, Tp, azC, azD, azE, azF, azG int32
	var azH, kV, azI, a9J, azJ, a9K, g1, a9L, a9M, a9N, a9O, a9P, azK, azL, a9Q, azM int32
	var a9R, azN, Tq, kW, a9S, a9T, a9U, Tr, a9V, azO, azP, azQ, dp, azR, azS, azT int32
	var azU, azV, azW, azX, azY, azZ, az0, az1, Ts, az2, z0, az3, az4, a9W, Tt, a9X int32
	var a9Y, a9Z, bf, a90, a91, a92, o8, a93, o9, az5, az6, az7, a94, az8, a95, a96 int32
	var a97, a98, pa, pb, az9, aAa, aAb, a99, aAc, baa, bab, bac, bad, pc, pd, aAd int32
	var aAe, aAf, bae, aAg, baf, bag, bah, aAh, aAi, bai, aAj, Tu, aAk, Tv, baj, bak int32
	var aAl, kX, kY, kZ, k0, k1, k2, eU, aAm, Tw, bal, bam, eV, Tx, Ty, dh int32
	var Tz, aAn, pe, aAo, TA, aAp, aAq, z1, aAr, z2, ban, bao, aAs, TB, aAt, TC int32
	var aAu, aAv, TD, bap, baq, pf, z3, bar, bas, pg, z4, bat, bau, dD, k3, fX int32
	var k4, k5, h5, bav, bg, baw, bax, bay, ph, baz, pi, aAw, aAx, aAy, baA, aAz int32
	var baB, baC, baD, baE, pj, pk, aAA, aAB, aAC, baF, aAD, baG, baH, baI, baJ, pl int32
	var pm, aAE, aAF, aAG, baK, aAH, baL, baM, baN, z5, TE, baO, TF, aAI, baP, TG int32
	var TH, baQ, z6, pn, g2, baR, TI, baS, aAJ, baT, aAK, z7, TJ, baU, TK, aAL int32
	var baV, TL, TM, baW, z8, po, cL, baX, z9, TN, baY, aAM, baZ, aAN, aAO, Aa int32
	var aAP, aAQ, ba0, TO, aAR, ba1, TP, ba2, ba3, aAS, aAT, aAU, aAV, aAW, ba4, aAX int32
	var aAY, aAZ, ba5, ba6, ba7, g3, TQ, ba8, ba9, g4, TR, bba, aA0, bbb, Ab, bbc int32
	var aA1, TS, bbd, Ac, TT, aA2, aA3, aA4, aA5, TU, bbe, aA6, aA7, aA8, TV, aA9 int64
	var Ad, TW, aBa, aBb, aBc, aBd, TX, bbf, aBe, aBf, aBg, TY, aBh, bbg, aBi, bbh int64
	var aBj, pp, aBk, h6, aBl, Ae, Af, bbi, bbj, bbk, Ag, k6, aBm, aBn, aBo, bbl int64
	var bbm, bbn, bbo, aBp, aBq, aBr, g5, pq, aBs, TZ, aBt, bbp, bbq, bbr, bbs, bbt int64
	var aBu, bbu, bbv, bbw, bbx, bby, bbz, Ah, bbA, bbB, bbC, bbD, bbE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aCS, aOI, aPp, aSp, aTx, aVf, aYr, aZY, aZZ, aZ0, a0E, a0F, a0G, a1f, a1H, a3p
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a3C, a33, a34, a35, a4h, a4r, a4w, a4z, a4A, a4B, a4N, a4X, a42, a5B, a5D, a5I
	_, _, _, _, _, _, _, _, _, _, _ = a5U, a5W, a6Y, a60, a7O, a7R, a8y, a9L, a9M, a9N, a9U
	cT = 0
	aBv = m.G0
	cu = aBv - 3216
	m.G0 = cu
	aBw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aBx = *(*int32)(unsafe.Add(a, uint32(aBw)))
	*(*int32)(unsafe.Add(a, uint32(cu)+1308)) = aBx
	Ai = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(cu)+1300)) = Ai
	aBy = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cu + 1300
	*(*int32)(unsafe.Add(a, uint32(cu)+1304)) = aBy
	aBz = *(*int32)(unsafe.Add(a, uint32(l1)))
	pr = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Aj = *(*int32)(unsafe.Add(a, uint32(pr)))
	if Aj == cT {
		k7 = cT
		goto a9
	}
	aBA = int32(*(*uint8)(unsafe.Add(a, uint32(Aj)+8)))
	if aBA&1 != 0 {
		k7 = cT
		goto a9
	}
	Ak = Aj
	T1 = cT
iJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aBB = *(*int32)(unsafe.Add(a, uint32(Ak)+12))
	Al = aBB + T1
	Am = *(*int32)(unsafe.Add(a, uint32(Ak)))
	if Am == 0 {
		k7 = Al
		goto a9
	}
	aBC = int32(*(*uint8)(unsafe.Add(a, uint32(Am)+8)))
	if aBC&1 == 0 {
		Ak = Am
		T1 = Al
		goto iJ
	}
	k7 = Al
a9:
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(aBz)+28)))
	An = *(*int32)(unsafe.Add(a, uint32(pr)+12))
	if An == 0 {
		k9 = cT
		goto ba
	}
	aBD = int32(*(*uint8)(unsafe.Add(a, uint32(An)+8)))
	if aBD&1 != 0 {
		k9 = cT
		goto ba
	}
	Ao = An
	T2 = cT
iK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aBE = *(*int32)(unsafe.Add(a, uint32(Ao)+12))
	Ap = aBE + T2
	Aq = *(*int32)(unsafe.Add(a, uint32(Ao)))
	if Aq == 0 {
		k9 = Ap
		goto ba
	}
	aBF = int32(*(*uint8)(unsafe.Add(a, uint32(Aq)+8)))
	if aBF&1 == 0 {
		Ao = Aq
		T2 = Ap
		goto iK
	}
	k9 = Ap
ba:
	g6 = l0 + 1044
	*(*int32)(unsafe.Add(a, uint32(cu)+1276)) = g6
	fY = cu + 1280
	aA1 = 0
	*(*int64)(unsafe.Add(a, uint32(fY))) = aA1
	*(*int64)(unsafe.Add(a, uint32(fY)+8)) = aA1
	aBG = *(*int32)(unsafe.Add(a, uint32(g6)+24))
	*(*int32)(unsafe.Add(a, uint32(g6)+24)) = aBG + 1
	Ar = *(*int32)(unsafe.Add(a, uint32(g6)+4))
	if Ar != 0 {
		goto iL
	}
iM:
	As = *(*int32)(unsafe.Add(a, uint32(g6)+12))
	if As != 0 {
		goto iN
	}
iO:
	TS = 0
	*(*int64)(unsafe.Add(a, uint32(cu)+1252)) = TS
	aBJ = 1
	*(*uint16)(unsafe.Add(a, uint32(cu)+1248)) = uint16(aBJ)
	At = 0
	*(*int32)(unsafe.Add(a, uint32(cu)+1244)) = At
	*(*int64)(unsafe.Add(a, uint32(cu)+1236)) = TS
	*(*int64)(unsafe.Add(a, uint32(cu)+1260)) = TS
	*(*int32)(unsafe.Add(a, uint32(cu)+1268)) = At
	bbd = int64(*(*uint32)(unsafe.Add(a, uint32(cu)+1308)))
	ps = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	h7 = *(*int32)(unsafe.Add(a, uint32(ps)+4))
	if h7 == At {
		goto bb
	}
	aBK = int32(*(*uint8)(unsafe.Add(a, uint32(h7)+8)))
	if aBK&1 != 0 {
		goto bb
	}
	T3 = *(*int32)(unsafe.Add(a, uint32(h7)+12))
	if T3 == 30 {
		goto bb
	}
	Av = h7
	Aw = T3
iP:
	*(*int32)(unsafe.Add(a, uint32(Av)+12)) = Aw + 1
	T4 = 3
	*(*int64)(unsafe.Add(a, uint32(Av+Aw<<(uint(T4)%32))+16)) = bbd | -489626271744
	T5 = *(*int32)(unsafe.Add(a, uint32(ps)+4))
	aBL = *(*int32)(unsafe.Add(a, uint32(T5)+12))
	*(*int32)(unsafe.Add(a, uint32(cu+1160))) = T5 + aBL<<(uint(T4)%32) + 8
	aBM = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	T6 = cu + 1276
	aBN = *(*int32)(unsafe.Add(a, uint32(cu)+1160))
	T7 = cu + 1236
	aBO = m.G0
	ac = aBO - 192
	m.G0 = ac
	pt = *(*int32)(unsafe.Add(a, uint32(aBN)))
	aBP = *(*int32)(unsafe.Add(a, uint32(pt)+8))
	T8 = *(*int32)(unsafe.Add(a, uint32(pt)))
	if T8&64 != 0 {
		goto iQ
	}
	h8 = aBP
iR:
	eW = *(*int32)(unsafe.Add(a, uint32(pt)+4))
	aBQ = *(*int32)(unsafe.Add(a, uint32(aBM)+24))
	pu = *(*int32)(unsafe.Add(a, uint32(aBQ)+92))
	if T8&1024 != 0 {
		goto iS
	}
	Ad = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+12)) = Ad
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = T6
	*(*int64)(unsafe.Add(a, uint32(ac)+20)) = Ad
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = i3
	*(*int64)(unsafe.Add(a, uint32(ac)+48)) = Ad
	*(*uint8)(unsafe.Add(a, uint32(ac)+45)) = uint8(i3)
	*(*uint8)(unsafe.Add(a, uint32(ac)+44)) = uint8(k8)
	*(*int32)(unsafe.Add(a, uint32(ac)+40)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = h8
	*(*int64)(unsafe.Add(a, uint32(ac)+56)) = Ad
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = i3
	*(*int32)(unsafe.Add(a, uint32(ac)+69)) = i3
	*(*uint8)(unsafe.Add(a, uint32(ac)+73)) = uint8(i3)
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = pu
	aNI = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+68)) = uint8(aNI)
	*(*int32)(unsafe.Add(a, uint32(ac)+36)) = eW
	if i3 < eW {
		goto iT
	}
	aNL = 0
	*(*uint8)(unsafe.Add(a, uint32(ac)+68)) = uint8(aNL)
	*(*int32)(unsafe.Add(a, uint32(ac)+48)) = eW + 1
cJ:
	aNM = m.G0
	aN = aNM - 240
	m.G0 = aN
	Hy = 0
	*(*uint8)(unsafe.Add(a, uint32(aN)+32)) = uint8(Hy)
	*(*int32)(unsafe.Add(a, uint32(aN)+24)) = Hy
	Hz = ac + 4
	aem = int32(*(*uint8)(unsafe.Add(a, uint32(Hz)+40)))
	*(*uint8)(unsafe.Add(a, uint32(aN)+33)) = uint8(aem)
	i4 = *(*int32)(unsafe.Add(a, uint32(Hz)+4))
	*(*int32)(unsafe.Add(a, uint32(aN)+28)) = i4
	aNN = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(aN)+36)) = aNN
	*(*int32)(unsafe.Add(a, uint32(aN)+40)) = aN + 52
	TW = 34359738368
	*(*int64)(unsafe.Add(a, uint32(aN)+44)) = TW
	aNO = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(aN)+84)) = aNO
	*(*int32)(unsafe.Add(a, uint32(aN)+88)) = aN + 100
	*(*int32)(unsafe.Add(a, uint32(aN)+132)) = i4
	*(*uint8)(unsafe.Add(a, uint32(aN)+136)) = uint8(aem)
	*(*int32)(unsafe.Add(a, uint32(aN)+140)) = Hy
	*(*int32)(unsafe.Add(a, uint32(aN)+144)) = aN + 36
	*(*int64)(unsafe.Add(a, uint32(aN)+92)) = TW
	aNP = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(aN)+148)) = aNP
	aBa = 0
	*(*int64)(unsafe.Add(a, uint32(aN)+204)) = aBa
	*(*int32)(unsafe.Add(a, uint32(aN)+152)) = aN + 164
	*(*int64)(unsafe.Add(a, uint32(aN)+196)) = aBa
	*(*int64)(unsafe.Add(a, uint32(aN)+156)) = TW
	aNQ = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(aN)+212)) = aNQ
	*(*int32)(unsafe.Add(a, uint32(aN)+216)) = aN + 228
	*(*int64)(unsafe.Add(a, uint32(aN)+220)) = 4294967296
	G = l0
	H = l1
	I = l2
	c = Hz
	n = aN + 28
	J = cu
	ah = aN + 24
	i = aN
	K = ac
	L = cT
	N = cT
	O = cT
	P = T7
	Q = cT
	R = k8
	S = Ai
	T = g6
	U = pr
	V = k7
	W = k9
	X = fY
	Y = cT
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = n + 8
	d7 = n + 104
	sX = n + 5
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	switch sY - 36 {
	case 0:
		goto iU
	case 1, 2, 3, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86:
		I7 = sY
		goto bc
	case 4:
		goto iV
	case 5:
		goto iW
	case 6, 7, 27:
		goto iX
	case 10:
		goto iY
	case 55:
		goto iZ
	case 56:
		goto i0
	case 57, 89:
		goto cK
	case 58:
		goto i1
	case 87:
		goto i2
	case 88:
		goto i3
	default:
	}
	if sY != 2097152 {
		I7 = sY
		goto bc
	}
	aNR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aNR != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	aNS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aNS != 0 {
		goto i4
	}
	m.StepsLeft = b - 1
	aNV = Fn4272(m, n)
	a = m.M
	b = m.StepsLeft
	cf = G
	cg = H
	ch = I
	bc = aNV
	ci = J
	cA = i
	aa = K
	cj = L
	ck = N
	cl = O
	be = P
	cB = Q
	cm = R
	cn = S
	co = T
	cp = U
	cq = V
	cr = W
	cs = X
	ct = Y
c:
	m.G0 = cA + 240
	aY5 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+73)))
	if aY5 != 0 {
		goto i5
	}
	OT = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	if OT == 0 {
		goto bd
	}
	aY6 = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if aY6 == 0 {
		goto cL
	}
	aY7 = *(*int32)(unsafe.Add(a, uint32(OT)+8))
	if aY7 <= 0 {
		goto bd
	}
	aqG = OT
	OU = cB
i6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY8 = *(*int32)(unsafe.Add(a, uint32(aqG)))
	ej = *(*int32)(unsafe.Add(a, uint32(aY8+OU<<2)))
	aY9 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	yC = *(*int32)(unsafe.Add(a, uint32(aY9)))
	aZa = *(*int32)(unsafe.Add(a, uint32(yC)+32))
	if uint32(aZa) <= 27 {
		goto i7
	}
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+4))
	if yD == 0 {
		goto cM
	}
	OV = *(*int32)(unsafe.Add(a, uint32(yD)+4))
	OW = (0-OV)&7 + OV
	OX = OW + 28
	aZc = *(*int32)(unsafe.Add(a, uint32(yD)+8))
	if base.B2i32(uint32(aZc) < uint32(OX))|base.B2i32(uint32(OX) < uint32(OV)) != 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(yD)+4)) = OX
	if OW != 0 {
		kg = OW
		goto i8
	}
cM:
	m.StepsLeft = b - 1
	aZd = Fn2611(m, yC, 28)
	a = m.M
	b = m.StepsLeft
	OY = aZd
i9:
	if OY == 0 {
		goto x
	}
	kg = OY
i8:
	TY = 0
	*(*int64)(unsafe.Add(a, uint32(kg)+4)) = TY
	*(*int32)(unsafe.Add(a, uint32(kg))) = 25409840
	*(*int64)(unsafe.Add(a, uint32(kg)+12)) = TY
	*(*int64)(unsafe.Add(a, uint32(kg)+17)) = TY
	OZ = *(*int32)(unsafe.Add(a, uint32(ej)+16))
	*(*int32)(unsafe.Add(a, uint32(kg)+20)) = OZ
	aqH = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	aqI = *(*int32)(unsafe.Add(a, uint32(aqH)+4))
	if aqI == 0 {
		goto ak
	}
	aqJ = 4
	aZe = *(*int32)(unsafe.Add(a, uint32(OZ+aqJ)))
	O0 = *(*int32)(unsafe.Add(a, uint32(OZ)))
	kh = (aZe - O0) >> 1
	aqK = aqH + aqJ
	aqL = aqK
	yE = aqI
ja:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZf = *(*int32)(unsafe.Add(a, uint32(yE)+16))
	aqM = *(*int32)(unsafe.Add(a, uint32(aZf+20)))
	aZg = *(*int32)(unsafe.Add(a, uint32(aqM+4)))
	aqN = *(*int32)(unsafe.Add(a, uint32(aqM)))
	O1 = (aZg - aqN) >> 1
	if kh < O1 {
		goto jb
	}
	O2 = O1
jc:
	if 0 < O2 {
		goto jd
	}
je:
	O5 = base.B2i32(O1 < kh)
jf:
	if O5 != 0 {
		goto jg
	}
	ow = yE
jh:
	if O5 != 0 {
		goto ji
	}
	aqT = 0
jj:
	aqU = *(*int32)(unsafe.Add(a, uint32(yE+aqT)))
	if aqU != 0 {
		aqL = ow
		yE = aqU
		goto ja
	}
	if ow == aqK {
		goto ak
	}
	aZh = *(*int32)(unsafe.Add(a, uint32(ow)+16))
	aqV = *(*int32)(unsafe.Add(a, uint32(aZh+20)))
	aZi = *(*int32)(unsafe.Add(a, uint32(aqV+4)))
	aqW = *(*int32)(unsafe.Add(a, uint32(aqV)))
	O6 = (aZi - aqW) >> 1
	if O6 < kh {
		goto jk
	}
	O7 = kh
jl:
	if 0 < O7 {
		goto jm
	}
jn:
	if kh < O6 {
		goto ak
	}
jo:
	aq2 = *(*int32)(unsafe.Add(a, uint32(ow)+20))
	aq3 = *(*int32)(unsafe.Add(a, uint32(aq2)+8))
	if aq3 != 0 {
		goto jp
	}
jq:
	aro = OU + 1
	arp = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	aZC = *(*int32)(unsafe.Add(a, uint32(arp)+8))
	if aro < aZC {
		aqG = arp
		OU = aro
		goto i6
	}
	aZD = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+73)))
	if aZD == 0 {
		goto bd
	}
	ek = 0
J:
	Po = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+73)))
	if Po == 1 {
		goto jr
	}
	aZQ = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if aZQ == 1 {
		goto js
	}
jt:
	*(*int32)(unsafe.Add(a, uint32(be))) = ek
	arw = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	aZ1 = *(*int32)(unsafe.Add(a, uint32(ek)))
	aZ2 = *(*int32)(unsafe.Add(a, uint32(aZ1)+96))
	m.StepsLeft = b - 1
	aZ3 = m.T0[aZ2].(func(*base.Module, int32) int32)(m, ek)
	a = m.M
	b = m.StepsLeft
	if aZ3 != 0 {
		goto ju
	}
	arx = 0
jv:
	*(*uint8)(unsafe.Add(a, uint32(be)+12)) = uint8(arx)
	*(*int32)(unsafe.Add(a, uint32(be)+28)) = arw
	aZ5 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+70)))
	*(*uint8)(unsafe.Add(a, uint32(be)+13)) = uint8(aZ5)
	aZ6 = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if aZ6 == 0 {
		PP = 0
		goto cN
	}
	ary = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	yI = *(*int32)(unsafe.Add(a, uint32(ary)))
	aZ7 = *(*int32)(unsafe.Add(a, uint32(yI)+32))
	if uint32(aZ7) <= 15 {
		goto jw
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)+4))
	if yJ == 0 {
		goto cO
	}
	Pp = *(*int32)(unsafe.Add(a, uint32(yJ)+4))
	Pq = (0-Pp)&7 + Pp
	Pr = Pq + 16
	aZ9 = *(*int32)(unsafe.Add(a, uint32(yJ)+8))
	if base.B2i32(uint32(aZ9) < uint32(Pr))|base.B2i32(uint32(Pr) < uint32(Pp)) != 0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(yJ)+4)) = Pr
	if Pq != 0 {
		de = Pq
		goto jx
	}
cO:
	m.StepsLeft = b - 1
	a0a = Fn2611(m, yI, 16)
	a = m.M
	b = m.StepsLeft
	Ps = a0a
jy:
	if Ps == 0 {
		goto x
	}
	de = Ps
jx:
	*(*int32)(unsafe.Add(a, uint32(de)+12)) = ary
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(de))) = 0
	arz = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	arA = *(*int32)(unsafe.Add(a, uint32(arz)))
	arB = arz + 4
	if arA == arB {
		PP = de
		goto cN
	}
	yK = arA
jz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	arC = *(*int32)(unsafe.Add(a, uint32(yK)+20))
	arD = *(*int32)(unsafe.Add(a, uint32(arC)+8))
	if arD == 0 {
		goto jA
	}
	a0b = *(*int32)(unsafe.Add(a, uint32(arC)))
	Pt = a0b
	arE = arD << 2
jB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = aa + 4
	a0c = *(*int32)(unsafe.Add(a, uint32(Pt)))
	a0d = m.G0
	kl = a0d - 16
	m.G0 = kl
	a0e = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+67)))
	if a0e != 0 {
		goto jC
	}
	arF = 48
jD:
	Pu = *(*int32)(unsafe.Add(a, uint32(gK+arF)))
	*(*int32)(unsafe.Add(a, uint32(kl)+12)) = Pu
	arG = *(*int32)(unsafe.Add(a, uint32(gK)+16))
	if arG == 0 {
		goto jE
	}
	oy = arG
jF:
	arJ = *(*int32)(unsafe.Add(a, uint32(oy)+8))
	if arJ < Pu {
		goto jG
	}
	arQ = oy
jH:
	a0o = *(*int32)(unsafe.Add(a, uint32(arQ)))
	arR = *(*int32)(unsafe.Add(a, uint32(a0o+a0c<<2-4)))
	m.G0 = kl + 16
	yO = *(*int32)(unsafe.Add(a, uint32(de)+4))
	arS = *(*int32)(unsafe.Add(a, uint32(de)+8))
	if uint32(yO) < uint32(arS) {
		goto jI
	}
	arT = *(*int32)(unsafe.Add(a, uint32(de)))
	arU = yO - arT
	PD = arU>>2 + 1
	if 1073741824 <= uint32(PD) {
		goto cP
	}
	arV = arS - arT
	arW = arV >> 1
	if uint32(PD) < uint32(arW) {
		goto jJ
	}
	arX = PD
jK:
	if 2147483644 <= uint32(arV) {
		goto jL
	}
	oz = arX
jM:
	if oz == 0 {
		goto jN
	}
	if 1073741823 < uint32(oz) {
		goto cQ
	}
	oA = oz << 2
	if oA < 0 {
		goto cQ
	}
	a0p = *(*int32)(unsafe.Add(a, uint32(de)+12))
	yP = *(*int32)(unsafe.Add(a, uint32(a0p)))
	a0q = *(*int32)(unsafe.Add(a, uint32(yP)+32))
	if uint32(a0q) < uint32(oA) {
		goto jO
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)+4))
	if yQ == 0 {
		goto cR
	}
	PE = *(*int32)(unsafe.Add(a, uint32(yQ)+4))
	PF = (0-PE)&7 + PE
	PG = PF + oA
	a0s = *(*int32)(unsafe.Add(a, uint32(yQ)+8))
	if base.B2i32(uint32(a0s) < uint32(PG))|base.B2i32(uint32(PG) < uint32(PE)) != 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(yQ)+4)) = PG
	if PF != 0 {
		yR = PF
		goto cS
	}
cR:
	m.StepsLeft = b - 1
	a0t = Fn2611(m, yP, oA)
	a = m.M
	b = m.StepsLeft
	PH = a0t
jP:
	if PH == 0 {
		goto al
	}
	yR = PH
cS:
	PI = yR + arU
	*(*int32)(unsafe.Add(a, uint32(PI))) = arR
	a0u = *(*int32)(unsafe.Add(a, uint32(de)+4))
	arY = *(*int32)(unsafe.Add(a, uint32(de)))
	PJ = a0u - arY
	arZ = PI - PJ
	if PJ != 0 {
		goto jQ
	}
jR:
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = yR + oz<<2
	*(*int32)(unsafe.Add(a, uint32(de))) = arZ
	ar0 = PI
jS:
	PK = 4
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = ar0 + PK
	ar1 = arE - PK
	if ar1 != 0 {
		Pt = Pt + PK
		arE = ar1
		goto jB
	}
jA:
	ar2 = *(*int32)(unsafe.Add(a, uint32(yK)+4))
	if ar2 != 0 {
		goto jT
	}
	PM = yK
jU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	PN = *(*int32)(unsafe.Add(a, uint32(PM)+8))
	a0v = *(*int32)(unsafe.Add(a, uint32(PN)))
	if PM != a0v {
		PM = PN
		goto jU
	}
	PO = PN
jV:
	if PO != arB {
		yK = PO
		goto jz
	}
	PP = de
cN:
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = PP
	af = cf
	cY = cg
	hX = ch
	y2 = Po
	g = ci
	y3 = aa
	oE = cj
	y4 = ck
	oF = cl
	gO = cm
	kr = cn
	hY = co
	eJ = cp
	eK = cq
	eL = cr
	eM = cs
	dx = ct
be:
	m.G0 = y3 + 192
	if y2^1 == 0 {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(g)+1164)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+1160)) = 25405400
	asZ = *(*int32)(unsafe.Add(a, uint32(g)+1236))
	as0 = 0
	a1I = *(*int32)(unsafe.Add(a, uint32(asZ)))
	a1J = *(*int32)(unsafe.Add(a, uint32(a1I)+8))
	m.StepsLeft = b - 1
	a1K = m.T0[a1J].(func(*base.Module, int32, int32, int32) int32)(m, asZ, g+1160, as0)
	a = m.M
	b = m.StepsLeft
	if a1K == as0 {
		goto jX
	}
	a1N = *(*int32)(unsafe.Add(a, uint32(cY)))
	a1O = int32(*(*uint8)(unsafe.Add(a, uint32(a1N)+30)))
	if a1O == 0 {
		goto jY
	}
	dA = af
	gW = cY
	RC = hX
	ab = g
	RD = gO
	kF = hY
	kG = eJ
	kH = eK
	kI = eL
	kJ = eM
jZ:
	a5f = *(*int32)(unsafe.Add(a, uint32(dA)+128))
	RE = ab + 1276
	a5g = *(*int32)(unsafe.Add(a, uint32(ab)+1264))
	a5h = *(*int32)(unsafe.Add(a, uint32(RC)))
	a5i = *(*int32)(unsafe.Add(a, uint32(a5h)))
	a5j = int32(uint32(a5i&1024) >> 10)
	oR = 0
	k = ab + 72
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = oR
	*(*uint16)(unsafe.Add(a, uint32(k)+33)) = uint16(oR)
	*(*uint8)(unsafe.Add(a, uint32(k)+32)) = uint8(a5j)
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = oR
	*(*uint8)(unsafe.Add(a, uint32(k)+24)) = uint8(RD)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = -1
	awh = 1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a5g<<(uint(awh)%32) + 2
	a5k = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = awh
	*(*uint16)(unsafe.Add(a, uint32(k)+41)) = uint16(oR)
	*(*uint8)(unsafe.Add(a, uint32(k)+40)) = uint8(a5k)
	RF = oR
j0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zr = k + RF
	Ag = -4294967296
	*(*int64)(unsafe.Add(a, uint32(zr+72))) = Ag
	*(*int64)(unsafe.Add(a, uint32(zr - -64))) = Ag
	*(*int64)(unsafe.Add(a, uint32(zr+56))) = Ag
	*(*int64)(unsafe.Add(a, uint32(zr+48))) = Ag
	awi = RF + 32
	if awi != 1024 {
		RF = awi
		goto j0
	}
	*(*int32)(unsafe.Add(a, uint32(k)+1072)) = 0
	kK = ab + 144
	k6 = 12884901888
j1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(kK))) = k6
	*(*int64)(unsafe.Add(a, uint32(kK-8))) = k6 - 4294967296
	*(*int64)(unsafe.Add(a, uint32(kK-16))) = k6 - 8589934592
	*(*int64)(unsafe.Add(a, uint32(kK-24))) = k6 - 12884901888
	aBm = k6 - -17179869184
	if aBm != 562640715776 {
		kK = kK + 32
		k6 = aBm
		goto j1
	}
	*(*int32)(unsafe.Add(a, uint32(k)+1084)) = RE
	*(*int32)(unsafe.Add(a, uint32(k)+1080)) = a5f
	*(*int32)(unsafe.Add(a, uint32(k)+1076)) = 0
	zs = *(*int32)(unsafe.Add(a, uint32(RE)))
	a5l = *(*int32)(unsafe.Add(a, uint32(zs)+32))
	if uint32(a5l) <= 43 {
		goto j2
	}
	zt = *(*int32)(unsafe.Add(a, uint32(zs)+4))
	if zt == 0 {
		goto cT
	}
	RG = *(*int32)(unsafe.Add(a, uint32(zt)+4))
	RH = (0-RG)&7 + RG
	RI = RH + 44
	a5n = *(*int32)(unsafe.Add(a, uint32(zt)+8))
	if base.B2i32(uint32(a5n) < uint32(RI))|base.B2i32(uint32(RI) < uint32(RG)) != 0 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(zt)+4)) = RI
	if RH != 0 {
		em = RH
		goto cU
	}
cT:
	m.StepsLeft = b - 1
	a5o = Fn2611(m, zs, 44)
	a = m.M
	b = m.StepsLeft
	RJ = a5o
j3:
	if RJ != 0 {
		em = RJ
		goto cU
	}
x:
	ba7 = m.G0
	g3 = ba7 - 1056
	m.G0 = g3
	*(*int32)(unsafe.Add(a, uint32(g3)+16)) = 8402548
	TQ = g3 + 32
	m.StepsLeft = b - 1
	Fn3720(m, TQ, 8452071, g3+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g3)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g3)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g3))) = TQ
	ba8 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, ba8, 8631474, g3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = TQ
	base.Wasm_trap_unreachable()
	for {
	}
iL:
	*(*int32)(unsafe.Add(a, uint32(fY))) = Ar
	aBH = *(*int32)(unsafe.Add(a, uint32(Ar)+4))
	*(*int32)(unsafe.Add(a, uint32(fY)+4)) = aBH
	goto iM
iN:
	*(*int32)(unsafe.Add(a, uint32(fY)+8)) = As
	aBI = *(*int32)(unsafe.Add(a, uint32(As)+4))
	*(*int32)(unsafe.Add(a, uint32(fY)+12)) = aBI
	goto iO
j4:
	m.StepsLeft = b - 1
	Fn6691(m, 8474120)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.StepsLeft = b - 1
	fZ = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if fZ == 0 {
		goto j4
	}
	Au = 0
	*(*int32)(unsafe.Add(a, uint32(fZ)+12)) = Au
	*(*uint8)(unsafe.Add(a, uint32(fZ)+8)) = uint8(Au)
	*(*int32)(unsafe.Add(a, uint32(fZ)+4)) = h7
	*(*int32)(unsafe.Add(a, uint32(fZ))) = ps
	*(*int32)(unsafe.Add(a, uint32(h7))) = fZ
	*(*int32)(unsafe.Add(a, uint32(ps)+4)) = fZ
	Av = fZ
	Aw = Au
	goto iP
k:
	aA0 = 0
	bbb = m.G0
	Ab = bbb - 16
	m.G0 = Ab
	*(*int32)(unsafe.Add(a, uint32(Ab)+4)) = aA0
	*(*int32)(unsafe.Add(a, uint32(Ab))) = aA0
	m.StepsLeft = b - 1
	bbc = Fn10873(m, 8584077, Ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = bbc
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8620123
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ba9 = m.G0
	g4 = ba9 - 1056
	m.G0 = g4
	*(*int32)(unsafe.Add(a, uint32(g4)+16)) = 8398187
	TR = g4 + 32
	m.StepsLeft = b - 1
	Fn3720(m, TR, 8452071, g4+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g4)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g4)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g4))) = TR
	bba = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, bba, 8631474, g4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = TR
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bbD = *(*int64)(unsafe.Add(a, uint32(h5)))
	*(*int64)(unsafe.Add(a, uint32(dD))) = bbD
	bbE = *(*int64)(unsafe.Add(a, uint32(h5)+8))
	*(*int64)(unsafe.Add(a, uint32(dD)+8)) = bbE
	bav = *(*int32)(unsafe.Add(a, uint32(dD)+1276))
	m.StepsLeft = b - 1
	Fn2614(m, bav, dD)
	a = m.M
	b = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(dD)+1276))
	baw = *(*int32)(unsafe.Add(a, uint32(bg)+24))
	if baw != 0 {
		goto cV
	}
	bax = *(*int32)(unsafe.Add(a, uint32(bg)+36))
	if uint32(bax) < 52428801 {
		goto cV
	}
	bay = m.G0
	ph = bay - 16
	m.G0 = ph
	*(*int32)(unsafe.Add(a, uint32(bg)+44)) = 0
	baz = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if baz != 0 {
		goto cW
	}
j5:
	baE = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if baE != 0 {
		goto j6
	}
j7:
	baJ = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	if baJ != 0 {
		goto j8
	}
j9:
	m.G0 = ph + 16
cV:
	z5 = 0
	TE = *(*int32)(unsafe.Add(a, uint32(fX)))
	if TE == z5 {
		z6 = z5
		goto bf
	}
	baO = int32(*(*uint8)(unsafe.Add(a, uint32(TE)+8)))
	if baO&1 != 0 {
		z6 = z5
		goto bf
	}
	TF = TE
	aAI = z5
ka:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	baP = *(*int32)(unsafe.Add(a, uint32(TF)+12))
	TG = baP + aAI
	TH = *(*int32)(unsafe.Add(a, uint32(TF)))
	if TH == 0 {
		z6 = TG
		goto bf
	}
	baQ = int32(*(*uint8)(unsafe.Add(a, uint32(TH)+8)))
	if baQ&1 == 0 {
		TF = TH
		aAI = TG
		goto ka
	}
	z6 = TG
bf:
	pn = z6 - k4
kb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	if g2 == 0 {
		goto an
	}
	baR = int32(*(*uint8)(unsafe.Add(a, uint32(g2)+8)))
	if baR&1 != 0 {
		goto an
	}
	TI = *(*int32)(unsafe.Add(a, uint32(g2)+12))
	if uint32(TI) <= uint32(pn) {
		goto kc
	}
	if pn == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(g2)+12)) = TI - pn
an:
	z7 = 0
	TJ = *(*int32)(unsafe.Add(a, uint32(fX)+12))
	if TJ == z7 {
		z8 = z7
		goto bg
	}
	baU = int32(*(*uint8)(unsafe.Add(a, uint32(TJ)+8)))
	if baU&1 != 0 {
		z8 = z7
		goto bg
	}
	TK = TJ
	aAL = z7
kd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	baV = *(*int32)(unsafe.Add(a, uint32(TK)+12))
	TL = baV + aAL
	TM = *(*int32)(unsafe.Add(a, uint32(TK)))
	if TM == 0 {
		z8 = TL
		goto bg
	}
	baW = int32(*(*uint8)(unsafe.Add(a, uint32(TM)+8)))
	if baW&1 == 0 {
		TK = TM
		aAL = TL
		goto kd
	}
	z8 = TL
bg:
	po = z8 - k5
ke:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = *(*int32)(unsafe.Add(a, uint32(fX)+16))
	if cL == 0 {
		goto ao
	}
	baX = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+8)))
	if baX&1 != 0 {
		goto ao
	}
	z9 = cL + 12
	TN = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	if uint32(TN) <= uint32(po) {
		goto kf
	}
	if po == 0 {
		goto ao
	}
	aAT = po
	aAU = TN
kg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aAV = z9 + aAU<<2
	aAW = *(*int32)(unsafe.Add(a, uint32(aAV)))
	*(*int32)(unsafe.Add(a, uint32(aAV))) = 0
	if aAW != 0 {
		goto kh
	}
ki:
	ba4 = *(*int32)(unsafe.Add(a, uint32(z9)))
	aAX = 1
	aAY = ba4 - aAX
	*(*int32)(unsafe.Add(a, uint32(z9))) = aAY
	aAZ = aAT - aAX
	if aAZ != 0 {
		aAT = aAZ
		aAU = aAY
		goto kg
	}
ao:
	ba5 = *(*int32)(unsafe.Add(a, uint32(dD)+1300))
	ba6 = *(*int32)(unsafe.Add(a, uint32(dD)+1304))
	*(*int32)(unsafe.Add(a, uint32(ba5))) = ba6
	m.G0 = dD + 3216
	m.StepsLeft = b
	return k3
iQ:
	h8 = pt + 8
	goto iR
al:
	goto am
bh:
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = Qh
	af = bW
	cY = bX
	hX = bY
	y2 = PQ
	g = bZ
	y3 = Z
	oE = b0
	y4 = b1
	oF = b2
	gO = b3
	kr = b4
	hY = b5
	eJ = b6
	eK = b7
	eL = b8
	eM = b9
	dx = ca
	goto be
cP:
	m.StepsLeft = b - 1
	Fn155(m, 8453963)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	PQ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+73)))
	if PQ == 1 {
		goto kj
	}
	a0w = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if a0w == 1 {
		goto kk
	}
kl:
	*(*int32)(unsafe.Add(a, uint32(bd))) = el
	ar5 = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	a0H = *(*int32)(unsafe.Add(a, uint32(el)))
	a0I = *(*int32)(unsafe.Add(a, uint32(a0H)+96))
	m.StepsLeft = b - 1
	a0J = m.T0[a0I].(func(*base.Module, int32) int32)(m, el)
	a = m.M
	b = m.StepsLeft
	if a0J != 0 {
		goto km
	}
	ar6 = 0
kn:
	*(*uint8)(unsafe.Add(a, uint32(bd)+12)) = uint8(ar6)
	*(*int32)(unsafe.Add(a, uint32(bd)+28)) = ar5
	a0L = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+70)))
	*(*uint8)(unsafe.Add(a, uint32(bd)+13)) = uint8(a0L)
	a0M = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if a0M == 0 {
		Qh = 0
		goto bh
	}
	ar7 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	yS = *(*int32)(unsafe.Add(a, uint32(ar7)))
	a0N = *(*int32)(unsafe.Add(a, uint32(yS)+32))
	if uint32(a0N) <= 15 {
		goto ko
	}
	yT = *(*int32)(unsafe.Add(a, uint32(yS)+4))
	if yT == 0 {
		goto cX
	}
	PR = *(*int32)(unsafe.Add(a, uint32(yT)+4))
	PS = (0-PR)&7 + PR
	PT = PS + 16
	a0P = *(*int32)(unsafe.Add(a, uint32(yT)+8))
	if base.B2i32(uint32(a0P) < uint32(PT))|base.B2i32(uint32(PT) < uint32(PR)) != 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(yT)+4)) = PT
	if PS != 0 {
		df = PS
		goto kp
	}
cX:
	m.StepsLeft = b - 1
	a0Q = Fn2611(m, yS, 16)
	a = m.M
	b = m.StepsLeft
	PU = a0Q
kq:
	if PU == 0 {
		goto x
	}
	df = PU
kp:
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = ar7
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(df))) = 0
	ar8 = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	ar9 = *(*int32)(unsafe.Add(a, uint32(ar8)))
	asa = ar8 + 4
	if ar9 == asa {
		Qh = df
		goto bh
	}
	yU = ar9
kr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	asb = *(*int32)(unsafe.Add(a, uint32(yU)+20))
	asc = *(*int32)(unsafe.Add(a, uint32(asb)+8))
	if asc == 0 {
		goto ks
	}
	a0R = *(*int32)(unsafe.Add(a, uint32(asb)))
	PV = a0R
	asd = asc << 2
kt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = Z + 4
	a0S = *(*int32)(unsafe.Add(a, uint32(PV)))
	a0T = m.G0
	ko = a0T - 16
	m.G0 = ko
	a0U = int32(*(*uint8)(unsafe.Add(a, uint32(gM)+67)))
	if a0U != 0 {
		goto ku
	}
	ase = 48
kv:
	PW = *(*int32)(unsafe.Add(a, uint32(gM+ase)))
	*(*int32)(unsafe.Add(a, uint32(ko)+12)) = PW
	asf = *(*int32)(unsafe.Add(a, uint32(gM)+16))
	if asf == 0 {
		goto kw
	}
	oB = asf
kx:
	asi = *(*int32)(unsafe.Add(a, uint32(oB)+8))
	if asi < PW {
		goto ky
	}
	asp = oB
kz:
	a04 = *(*int32)(unsafe.Add(a, uint32(asp)))
	asq = *(*int32)(unsafe.Add(a, uint32(a04+a0S<<2-4)))
	m.G0 = ko + 16
	yY = *(*int32)(unsafe.Add(a, uint32(df)+4))
	asr = *(*int32)(unsafe.Add(a, uint32(df)+8))
	if uint32(yY) < uint32(asr) {
		goto kA
	}
	ass = *(*int32)(unsafe.Add(a, uint32(df)))
	ast = yY - ass
	P5 = ast>>2 + 1
	if 1073741824 <= uint32(P5) {
		goto cP
	}
	asu = asr - ass
	asv = asu >> 1
	if uint32(P5) < uint32(asv) {
		goto kB
	}
	asw = P5
kC:
	if 2147483644 <= uint32(asu) {
		goto kD
	}
	oC = asw
kE:
	if oC == 0 {
		goto kF
	}
	if 1073741823 < uint32(oC) {
		goto cY
	}
	oD = oC << 2
	if oD < 0 {
		goto cY
	}
	a05 = *(*int32)(unsafe.Add(a, uint32(df)+12))
	yZ = *(*int32)(unsafe.Add(a, uint32(a05)))
	a06 = *(*int32)(unsafe.Add(a, uint32(yZ)+32))
	if uint32(a06) < uint32(oD) {
		goto kG
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+4))
	if y0 == 0 {
		goto cZ
	}
	P6 = *(*int32)(unsafe.Add(a, uint32(y0)+4))
	P7 = (0-P6)&7 + P6
	P8 = P7 + oD
	a08 = *(*int32)(unsafe.Add(a, uint32(y0)+8))
	if base.B2i32(uint32(a08) < uint32(P8))|base.B2i32(uint32(P8) < uint32(P6)) != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(y0)+4)) = P8
	if P7 != 0 {
		y1 = P7
		goto c0
	}
cZ:
	m.StepsLeft = b - 1
	a09 = Fn2611(m, yZ, oD)
	a = m.M
	b = m.StepsLeft
	P9 = a09
kH:
	if P9 == 0 {
		goto al
	}
	y1 = P9
c0:
	Qa = y1 + ast
	*(*int32)(unsafe.Add(a, uint32(Qa))) = asq
	a1a = *(*int32)(unsafe.Add(a, uint32(df)+4))
	asx = *(*int32)(unsafe.Add(a, uint32(df)))
	Qb = a1a - asx
	asy = Qa - Qb
	if Qb != 0 {
		goto kI
	}
kJ:
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = y1 + oC<<2
	*(*int32)(unsafe.Add(a, uint32(df))) = asy
	asz = Qa
kK:
	Qc = 4
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = asz + Qc
	asA = asd - Qc
	if asA != 0 {
		PV = PV + Qc
		asd = asA
		goto kt
	}
ks:
	asB = *(*int32)(unsafe.Add(a, uint32(yU)+4))
	if asB != 0 {
		goto kL
	}
	Qe = yU
kM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Qf = *(*int32)(unsafe.Add(a, uint32(Qe)+8))
	a1b = *(*int32)(unsafe.Add(a, uint32(Qf)))
	if Qe != a1b {
		Qe = Qf
		goto kM
	}
	Qg = Qf
kN:
	if Qg != asa {
		yU = Qg
		goto kr
	}
	Qh = df
	goto bh
iS:
	Ac = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+12)) = Ac
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = T6
	*(*int64)(unsafe.Add(a, uint32(ac)+20)) = Ac
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = h9
	*(*int64)(unsafe.Add(a, uint32(ac)+48)) = Ac
	*(*uint8)(unsafe.Add(a, uint32(ac)+45)) = uint8(h9)
	*(*uint8)(unsafe.Add(a, uint32(ac)+44)) = uint8(k8)
	*(*int32)(unsafe.Add(a, uint32(ac)+40)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = h8
	*(*int64)(unsafe.Add(a, uint32(ac)+56)) = Ac
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = h9
	*(*int32)(unsafe.Add(a, uint32(ac)+69)) = h9
	*(*uint8)(unsafe.Add(a, uint32(ac)+73)) = uint8(h9)
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = pu
	aBR = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+68)) = uint8(aBR)
	*(*int32)(unsafe.Add(a, uint32(ac)+36)) = eW
	if h9 < eW {
		goto kO
	}
	aBV = 0
	*(*uint8)(unsafe.Add(a, uint32(ac)+68)) = uint8(aBV)
	*(*int32)(unsafe.Add(a, uint32(ac)+48)) = eW + 1
c1:
	aBW = m.G0
	aM = aBW - 240
	m.G0 = aM
	Ax = 0
	*(*uint8)(unsafe.Add(a, uint32(aM)+32)) = uint8(Ax)
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = Ax
	Ay = ac + 4
	T9 = int32(*(*uint8)(unsafe.Add(a, uint32(Ay)+40)))
	*(*uint8)(unsafe.Add(a, uint32(aM)+33)) = uint8(T9)
	ia = *(*int32)(unsafe.Add(a, uint32(Ay)+4))
	*(*int32)(unsafe.Add(a, uint32(aM)+28)) = ia
	aBX = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(aM)+36)) = aBX
	*(*int32)(unsafe.Add(a, uint32(aM)+40)) = aM + 52
	TT = 34359738368
	*(*int64)(unsafe.Add(a, uint32(aM)+44)) = TT
	aBY = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(aM)+84)) = aBY
	*(*int32)(unsafe.Add(a, uint32(aM)+88)) = aM + 100
	*(*int32)(unsafe.Add(a, uint32(aM)+132)) = ia
	*(*uint8)(unsafe.Add(a, uint32(aM)+136)) = uint8(T9)
	*(*int32)(unsafe.Add(a, uint32(aM)+140)) = Ax
	*(*int32)(unsafe.Add(a, uint32(aM)+144)) = aM + 36
	*(*int64)(unsafe.Add(a, uint32(aM)+92)) = TT
	aBZ = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(aM)+148)) = aBZ
	aA2 = 0
	*(*int64)(unsafe.Add(a, uint32(aM)+204)) = aA2
	*(*int32)(unsafe.Add(a, uint32(aM)+152)) = aM + 164
	*(*int64)(unsafe.Add(a, uint32(aM)+196)) = aA2
	*(*int64)(unsafe.Add(a, uint32(aM)+156)) = TT
	aB0 = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(aM)+212)) = aB0
	*(*int32)(unsafe.Add(a, uint32(aM)+216)) = aM + 228
	*(*int64)(unsafe.Add(a, uint32(aM)+220)) = 4294967296
	o = l0
	p = l1
	q = l2
	l = aM + 28
	d = Ay
	h = aM
	r = cu
	ag = aM + 24
	s = ac
	t = cT
	u = cT
	v = cT
	w = T7
	x = cT
	y = k8
	z = Ai
	A = g6
	B = pr
	C = k7
	D = k9
	E = fY
	F = cT
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = l + 8
	dU = l + 104
	pv = l + 5
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	switch pw - 36 {
	case 0:
		goto kP
	case 1, 2, 3, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86:
		BS = pw
		goto bi
	case 4:
		goto kQ
	case 5:
		goto kR
	case 6, 7, 27:
		goto kS
	case 10:
		goto kT
	case 55:
		goto kU
	case 56:
		goto kV
	case 57, 89:
		goto c2
	case 58:
		goto kW
	case 87:
		goto kX
	case 88:
		goto kY
	default:
	}
	if pw != 2097152 {
		BS = pw
		goto bi
	}
	aB1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aB1 != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	aB2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aB2 != 0 {
		goto kZ
	}
	m.StepsLeft = b - 1
	aB5 = Fn4272(m, l)
	a = m.M
	b = m.StepsLeft
	bW = o
	bX = p
	bY = q
	cx = h
	a9 = aB5
	bZ = r
	Z = s
	b0 = t
	b1 = u
	b2 = v
	bd = w
	cy = x
	b3 = y
	b4 = z
	b5 = A
	b6 = B
	b7 = C
	b8 = D
	b9 = E
	ca = F
d:
	m.G0 = cx + 240
	aMX = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+73)))
	if aMX != 0 {
		goto k0
	}
	GZ = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	if GZ == 0 {
		goto bj
	}
	aMY = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if aMY == 0 {
		goto c3
	}
	aMZ = *(*int32)(unsafe.Add(a, uint32(GZ)+8))
	if aMZ <= 0 {
		goto bj
	}
	adv = GZ
	G2 = cy
k1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM0 = *(*int32)(unsafe.Add(a, uint32(adv)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aM0+G2<<2)))
	aM1 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	sQ = *(*int32)(unsafe.Add(a, uint32(aM1)))
	aM2 = *(*int32)(unsafe.Add(a, uint32(sQ)+32))
	if uint32(aM2) <= 27 {
		goto k2
	}
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+4))
	if sR == 0 {
		goto c4
	}
	G3 = *(*int32)(unsafe.Add(a, uint32(sR)+4))
	G4 = (0-G3)&7 + G3
	G5 = G4 + 28
	aM4 = *(*int32)(unsafe.Add(a, uint32(sR)+8))
	if base.B2i32(uint32(aM4) < uint32(G5))|base.B2i32(uint32(G5) < uint32(G3)) != 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(sR)+4)) = G5
	if G4 != 0 {
		iY = G4
		goto k3
	}
c4:
	m.StepsLeft = b - 1
	aM5 = Fn2611(m, sQ, 28)
	a = m.M
	b = m.StepsLeft
	G6 = aM5
k4:
	if G6 == 0 {
		goto x
	}
	iY = G6
k3:
	TV = 0
	*(*int64)(unsafe.Add(a, uint32(iY)+4)) = TV
	*(*int32)(unsafe.Add(a, uint32(iY))) = 25409840
	*(*int64)(unsafe.Add(a, uint32(iY)+12)) = TV
	*(*int64)(unsafe.Add(a, uint32(iY)+17)) = TV
	G7 = *(*int32)(unsafe.Add(a, uint32(d6)+16))
	*(*int32)(unsafe.Add(a, uint32(iY)+20)) = G7
	adw = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	adx = *(*int32)(unsafe.Add(a, uint32(adw)+4))
	if adx == 0 {
		goto ap
	}
	ady = 4
	aM6 = *(*int32)(unsafe.Add(a, uint32(G7+ady)))
	G8 = *(*int32)(unsafe.Add(a, uint32(G7)))
	iZ = (aM6 - G8) >> 1
	adz = adw + ady
	adA = adz
	sS = adx
k5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM7 = *(*int32)(unsafe.Add(a, uint32(sS)+16))
	adB = *(*int32)(unsafe.Add(a, uint32(aM7+20)))
	aM8 = *(*int32)(unsafe.Add(a, uint32(adB+4)))
	adC = *(*int32)(unsafe.Add(a, uint32(adB)))
	G9 = (aM8 - adC) >> 1
	if iZ < G9 {
		goto k6
	}
	Ha = G9
k7:
	if 0 < Ha {
		goto k8
	}
k9:
	Hd = base.B2i32(G9 < iZ)
la:
	if Hd != 0 {
		goto lb
	}
	mm = sS
lc:
	if Hd != 0 {
		goto ld
	}
	adI = 0
le:
	adJ = *(*int32)(unsafe.Add(a, uint32(sS+adI)))
	if adJ != 0 {
		adA = mm
		sS = adJ
		goto k5
	}
	if mm == adz {
		goto ap
	}
	aM9 = *(*int32)(unsafe.Add(a, uint32(mm)+16))
	adK = *(*int32)(unsafe.Add(a, uint32(aM9+20)))
	aNa = *(*int32)(unsafe.Add(a, uint32(adK+4)))
	adL = *(*int32)(unsafe.Add(a, uint32(adK)))
	He = (aNa - adL) >> 1
	if He < iZ {
		goto lf
	}
	Hf = iZ
lg:
	if 0 < Hf {
		goto lh
	}
li:
	if iZ < He {
		goto ap
	}
lj:
	adR = *(*int32)(unsafe.Add(a, uint32(mm)+20))
	adS = *(*int32)(unsafe.Add(a, uint32(adR)+8))
	if adS != 0 {
		goto lk
	}
ll:
	aed = G2 + 1
	aee = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	aNu = *(*int32)(unsafe.Add(a, uint32(aee)+8))
	if aed < aNu {
		adv = aee
		G2 = aed
		goto k1
	}
	aNv = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+73)))
	if aNv == 0 {
		goto bj
	}
	el = 0
	goto y
kO:
	if !(uint32(ac) < uint32(pu)) {
		aBU = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
		*(*int32)(unsafe.Add(a, uint32(ac)+40)) = aBU
		*(*int32)(unsafe.Add(a, uint32(ac)+48)) = 1
		goto c1
	}
	aBS = 0
	*(*uint8)(unsafe.Add(a, uint32(ac)+68)) = uint8(aBS)
	*(*int32)(unsafe.Add(a, uint32(ac)+48)) = eW
	*(*int64)(unsafe.Add(a, uint32(ac)+12)) = -4294967295
	aBT = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+73)) = uint8(aBT)
	goto c1
ad:
	aMV = m.G0
	gc = aMV - 1056
	m.G0 = gc
	*(*int32)(unsafe.Add(a, uint32(gc)+16)) = 8487058
	GY = gc + 32
	m.StepsLeft = b - 1
	Fn3720(m, GY, 8452071, gc+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gc)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(gc)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(gc))) = GY
	aMW = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, aMW, 8631474, gc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = GY
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aMT = m.G0
	gb = aMT - 1056
	m.G0 = gb
	*(*int32)(unsafe.Add(a, uint32(gb)+16)) = 8402548
	GX = gb + 32
	m.StepsLeft = b - 1
	Fn3720(m, GX, 8452071, gb+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gb)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(gb)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(gb))) = GX
	aMU = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, aMU, 8631474, gb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = GX
	base.Wasm_trap_unreachable()
	for {
	}
lm:
	bW = ar
	bX = as
	bY = at
	cx = au
	a9 = 0
	bZ = av
	Z = aw
	b0 = ax
	b1 = ay
	b2 = az
	bd = aA
	cy = aB
	b3 = aC
	b4 = aD
	b5 = aE
	b6 = aF
	b7 = aG
	b8 = aH
	b9 = aI
	ca = aJ
	goto d
a:
	goto lm
e:
	switch cN - 42 {
	case 0:
		goto ln
	case 1:
		goto lo
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		o = bh
		p = bi
		q = bj
		l = bV
		d = f
		h = ak
		r = bk
		ag = cw
		s = bl
		t = bm
		u = bn
		v = bo
		w = bp
		x = bq
		y = br
		z = bs
		A = bt
		B = bu
		C = bv
		D = bw
		E = bx
		F = by
		goto L
	case 21:
		goto lp
	default:
	}
	if cN != 123 {
		o = bh
		p = bi
		q = bj
		l = bV
		d = f
		h = ak
		r = bk
		ag = cw
		s = bl
		t = bm
		u = bn
		v = bo
		w = bp
		x = bq
		y = br
		z = bs
		A = bt
		B = bu
		C = bv
		D = bw
		E = bx
		F = by
		goto L
	}
	md = m.G0
	me = *(*int32)(unsafe.Add(a, uint32(f)+44))
	acv = -1
	GE = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if 65535 < uint32(GE) {
		goto lq
	}
	acw = acv
lr:
	if GE == 2097152 {
		goto ls
	}
	acx = acw
lt:
	cO = me + acx
	bT = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if me < bT {
		goto lu
	}
lv:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2097152
	GF = 2097152
lw:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = cO
	aL6 = base.B2i32(cO < bT)
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(aL6)
	if cO < bT {
		goto lx
	}
bk:
	aMo = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(aMo)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = bT + 1
z:
	adg = 0
ly:
	if adg != 0 {
		goto lz
	}
	aMs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if aMs&144 == 0 {
		goto lA
	}
lB:
	aMu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+69)))
	if aMu != 0 {
		ar = bh
		as = bi
		at = bj
		au = ak
		av = bk
		aw = bl
		ax = bm
		ay = bn
		az = bo
		aA = bp
		aB = bq
		aC = br
		aD = bs
		aE = bt
		aF = bu
		aG = bv
		aH = bw
		aI = bx
		aJ = by
		goto a
	}
	GW = 14
c5:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = GW
	aMO = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+69)) = uint8(aMO)
	aMP = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(aMP)
	adr = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2097152
	aMQ = *(*int32)(unsafe.Add(a, uint32(f)+44))
	aMR = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aMR
	ads = -1
	if 65535 < uint32(adr) {
		goto lC
	}
	adt = ads
lD:
	if adr == 2097152 {
		goto lE
	}
	adu = adt
lF:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aMQ + adu
	bW = bh
	bX = bi
	bY = bj
	cx = ak
	a9 = 0
	bZ = bk
	Z = bl
	b0 = bm
	b1 = bn
	b2 = bo
	bd = bp
	cy = bq
	b3 = br
	b4 = bs
	b5 = bt
	b6 = bu
	b7 = bv
	b8 = bw
	b9 = bx
	ca = by
	goto d
bl:
	Gx = *(*int32)(unsafe.Add(a, uint32(ag)))
	aLU = int32(*(*uint8)(unsafe.Add(a, uint32(Gx+9))))
	*(*uint8)(unsafe.Add(a, uint32(mb)+40)) = uint8(aLU)
	acj = Gx + 4
	m.StepsLeft = b - 1
	Fn4282(m, acj, Gh)
	a = m.M
	b = m.StepsLeft
	aLV = *(*int32)(unsafe.Add(a, uint32(mb)+36))
	bh = Gd
	bi = Ge
	bj = Gf
	bV = acj
	f = mb
	ak = Gg
	cN = aLV
	bk = Gi
	cw = Gx
	bl = Gj
	bm = Gk
	bn = Gl
	bo = Gm
	bp = Gn
	bq = Go
	br = Gp
	bs = Gq
	bt = Gr
	bu = Gs
	bv = Gt
	bw = Gu
	bx = Gv
	by = Gw
	goto e
c6:
	aLC = m.G0
	iR = aLC - 16
	m.G0 = iR
	aLD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+67)))
	if aLD != 0 {
		goto lG
	}
	ab7 = 48
lH:
	F4 = *(*int32)(unsafe.Add(a, uint32(d+ab7)))
	*(*int32)(unsafe.Add(a, uint32(iR)+12)) = F4
	ab8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ab8 == 0 {
		goto lI
	}
	ma = ab8
lJ:
	acb = *(*int32)(unsafe.Add(a, uint32(ma)+8))
	if acb < F4 {
		goto lK
	}
	aci = ma
lL:
	aLN = *(*int32)(unsafe.Add(a, uint32(aci)))
	sp = *(*int32)(unsafe.Add(a, uint32(aLN+ib<<2-4)))
	m.G0 = iR + 16
	*(*int32)(unsafe.Add(a, uint32(sp)+4)) = dV
	aLO = *(*int32)(unsafe.Add(a, uint32(dV)))
	aLP = *(*int32)(unsafe.Add(a, uint32(aLO)+28))
	m.StepsLeft = b - 1
	aLQ = m.T0[aLP].(func(*base.Module, int32) int32)(m, dV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(sp)+12)) = aLQ
	aLR = *(*int32)(unsafe.Add(a, uint32(dV)))
	aLS = *(*int32)(unsafe.Add(a, uint32(aLR)+32))
	m.StepsLeft = b - 1
	aLT = m.T0[aLS].(func(*base.Module, int32) int32)(m, dV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(sp)+16)) = aLT
	Gd = o
	Ge = p
	Gf = q
	mb = d
	Gg = h
	Gh = sp
	Gi = r
	Gj = s
	Gk = t
	Gl = u
	Gm = v
	Gn = w
	Go = x
	Gp = y
	Gq = z
	Gr = A
	Gs = B
	Gt = C
	Gu = D
	Gv = E
	Gw = F
	goto bl
N:
	aLB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aLB != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	goto c6
bm:
	aLw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aLw != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 23
	aLx = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(aLx)
	aLy = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aLy)
	ab3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	aLz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aLA = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aLA
	ab4 = -1
	if 65535 < uint32(ab3) {
		goto lM
	}
	ab5 = ab4
lN:
	if ab3 == 2097152 {
		goto lO
	}
	ab6 = ab5
lP:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aLz + ab6
	goto N
lQ:
	aLk = int32(*(*uint8)(unsafe.Add(a, uint32(pv))))
	aLl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sk = *(*int32)(unsafe.Add(a, uint32(aLl)))
	aLm = *(*int32)(unsafe.Add(a, uint32(sk)+32))
	if uint32(aLm) <= 19 {
		goto lR
	}
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+4))
	if sl == 0 {
		goto c7
	}
	F0 = *(*int32)(unsafe.Add(a, uint32(sl)+4))
	F1 = (0-F0)&7 + F0
	F2 = F1 + 20
	aLo = *(*int32)(unsafe.Add(a, uint32(sl)+8))
	if base.B2i32(uint32(aLo) < uint32(F2))|base.B2i32(uint32(F2) < uint32(F0)) != 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(sl)+4)) = F2
	if F1 != 0 {
		hm = F1
		goto lS
	}
c7:
	m.StepsLeft = b - 1
	aLp = Fn2611(m, sk, 20)
	a = m.M
	b = m.StepsLeft
	F3 = aLp
lT:
	if F3 == 0 {
		goto l
	}
	hm = F3
lS:
	*(*uint8)(unsafe.Add(a, uint32(hm)+8)) = uint8(aLk)
	*(*int32)(unsafe.Add(a, uint32(hm)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(hm))) = 25410004
	aLq = *(*int32)(unsafe.Add(a, uint32(dV)))
	aLr = *(*int32)(unsafe.Add(a, uint32(aLq)+28))
	m.StepsLeft = b - 1
	aLs = m.T0[aLr].(func(*base.Module, int32) int32)(m, dV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(hm)+12)) = aLs
	aLt = *(*int32)(unsafe.Add(a, uint32(dV)))
	aLu = *(*int32)(unsafe.Add(a, uint32(aLt)+32))
	m.StepsLeft = b - 1
	aLv = m.T0[aLu].(func(*base.Module, int32) int32)(m, dV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(hm)+16)) = aLv
	Gd = o
	Ge = p
	Gf = q
	mb = d
	Gg = h
	Gh = hm
	Gi = r
	Gj = s
	Gk = t
	Gl = u
	Gm = v
	Gn = w
	Go = x
	Gp = y
	Gq = z
	Gr = A
	Gs = B
	Gt = C
	Gu = D
	Gv = E
	Gw = F
	goto bl
lU:
	aLb = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aLc = *(*int32)(unsafe.Add(a, uint32(ag+176)))
	aLd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	si = *(*int32)(unsafe.Add(a, uint32(aLd)))
	aLe = *(*int32)(unsafe.Add(a, uint32(si)+32))
	if uint32(aLe) <= 27 {
		goto lV
	}
	sj = *(*int32)(unsafe.Add(a, uint32(si)+4))
	if sj == 0 {
		goto c8
	}
	FW = *(*int32)(unsafe.Add(a, uint32(sj)+4))
	FX = (0-FW)&7 + FW
	FY = FX + 28
	aLg = *(*int32)(unsafe.Add(a, uint32(sj)+8))
	if base.B2i32(uint32(aLg) < uint32(FY))|base.B2i32(uint32(FY) < uint32(FW)) != 0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(sj)+4)) = FY
	if FX != 0 {
		ff = FX
		goto lW
	}
c8:
	m.StepsLeft = b - 1
	aLh = Fn2611(m, si, 28)
	a = m.M
	b = m.StepsLeft
	FZ = aLh
lX:
	if FZ == 0 {
		goto l
	}
	ff = FZ
lW:
	aLi = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(ff)+24)) = aLi
	*(*int32)(unsafe.Add(a, uint32(ff)+20)) = aLc
	*(*int32)(unsafe.Add(a, uint32(ff)+16)) = ib
	*(*int32)(unsafe.Add(a, uint32(ff)+12)) = aLb - ib
	*(*uint8)(unsafe.Add(a, uint32(ff)+8)) = uint8(base.B2i32(Ue == 2))
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(ff))) = 25410168
	aLj = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aLj + 1
	Gd = o
	Ge = p
	Gf = q
	mb = d
	Gg = h
	Gh = ff
	Gi = r
	Gj = s
	Gk = t
	Gl = u
	Gm = v
	Gn = w
	Go = x
	Gp = y
	Gq = z
	Gr = A
	Gs = B
	Gt = C
	Gu = D
	Gv = E
	Gw = F
	goto bl
kY:
	sb = *(*int32)(unsafe.Add(a, uint32(d)+44))
	FT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if sb < FT {
		goto lY
	}
	aK3 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aK3)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = FT + 1
bn:
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	FV = *(*int32)(unsafe.Add(a, uint32(ag)+180))
	if l9 != FV {
		goto lZ
	}
c9:
	m.StepsLeft = b - 1
	Fn4289(m, l)
	a = m.M
	b = m.StepsLeft
	goto M
kS:
	aKV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aKV != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 11
	abW = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(abW)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	abX = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(abX)
	aKW = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aKX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aKX
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aKW - abW
	bW = o
	bX = p
	bY = q
	cx = h
	a9 = abX
	bZ = r
	Z = s
	b0 = t
	b1 = u
	b2 = v
	bd = w
	cy = x
	b3 = y
	b4 = z
	b5 = A
	b6 = B
	b7 = C
	b8 = D
	b9 = E
	ca = F
	goto d
kW:
	r1 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	FE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if r1 < FE {
		goto l0
	}
	aKA = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aKA)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = FE + 1
bo:
	aKB = int32(*(*uint8)(unsafe.Add(a, uint32(pv))))
	aKC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r2 = *(*int32)(unsafe.Add(a, uint32(aKC)))
	aKD = *(*int32)(unsafe.Add(a, uint32(r2)+32))
	if uint32(aKD) <= 7 {
		goto l1
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+4))
	if r3 == 0 {
		goto da
	}
	FG = *(*int32)(unsafe.Add(a, uint32(r3)+4))
	FH = (0-FG)&7 + FG
	FI = FH + 8
	aKF = *(*int32)(unsafe.Add(a, uint32(r3)+8))
	if base.B2i32(uint32(aKF) < uint32(FI))|base.B2i32(uint32(FI) < uint32(FG)) != 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(r3)+4)) = FI
	if FH != 0 {
		r4 = FH
		goto l2
	}
da:
	m.StepsLeft = b - 1
	aKG = Fn2611(m, r2, 8)
	a = m.M
	b = m.StepsLeft
	FJ = aKG
l3:
	if FJ == 0 {
		goto l
	}
	r4 = FJ
l2:
	abN = 0
	*(*int32)(unsafe.Add(a, uint32(r4)+4)) = base.B2i32(aKB&4 == abN)
	*(*int32)(unsafe.Add(a, uint32(r4))) = 25409184
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(abN)
	m.StepsLeft = b - 1
	Fn4274(m, dU)
	a = m.M
	b = m.StepsLeft
	abO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aKH = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if abO == aKH {
		goto l4
	}
	abV = abO
l5:
	FS = abV + 1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = FS
	if FS == 0 {
		goto k
	}
	aKT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(aKT+FS<<2-4))) = r4
	aKU = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+66)) = uint8(aKU)
	goto M
kP:
	rR = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fp = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if rR < Fp {
		goto l6
	}
	aKa = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aKa)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Fp + 1
bp:
	aKb = int32(*(*uint8)(unsafe.Add(a, uint32(pv))))
	aKc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rS = *(*int32)(unsafe.Add(a, uint32(aKc)))
	aKd = *(*int32)(unsafe.Add(a, uint32(rS)+32))
	if uint32(aKd) <= 7 {
		goto l7
	}
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+4))
	if rT == 0 {
		goto db
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(rT)+4))
	Fs = (0-Fr)&7 + Fr
	Ft = Fs + 8
	aKf = *(*int32)(unsafe.Add(a, uint32(rT)+8))
	if base.B2i32(uint32(aKf) < uint32(Ft))|base.B2i32(uint32(Ft) < uint32(Fr)) != 0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(rT)+4)) = Ft
	if Fs != 0 {
		rU = Fs
		goto l8
	}
db:
	m.StepsLeft = b - 1
	aKg = Fn2611(m, rS, 8)
	a = m.M
	b = m.StepsLeft
	Fu = aKg
l9:
	if Fu == 0 {
		goto l
	}
	rU = Fu
l8:
	if aKb&4 != 0 {
		goto ma
	}
	abE = 3
mb:
	*(*int32)(unsafe.Add(a, uint32(rU)+4)) = abE
	*(*int32)(unsafe.Add(a, uint32(rU))) = 25409184
	aKh = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(aKh)
	m.StepsLeft = b - 1
	Fn4274(m, dU)
	a = m.M
	b = m.StepsLeft
	abF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aKi = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if abF == aKi {
		goto mc
	}
	abM = abF
md:
	FD = abM + 1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = FD
	if FD == 0 {
		goto k
	}
	aKu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(aKu+FD<<2-4))) = rU
	goto M
kT:
	rL = *(*int32)(unsafe.Add(a, uint32(d)+44))
	E8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if rL < E8 {
		goto me
	}
	aJK = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aJK)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = E8 + 1
bq:
	abs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+236)) = abs
	rM = *(*int32)(unsafe.Add(a, uint32(abs)))
	aJL = *(*int32)(unsafe.Add(a, uint32(rM)+32))
	if uint32(aJL) <= 11 {
		goto mf
	}
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+4))
	if rN == 0 {
		goto dc
	}
	Fa = *(*int32)(unsafe.Add(a, uint32(rN)+4))
	Fb = (0-Fa)&7 + Fa
	Fc = Fb + 12
	aJN = *(*int32)(unsafe.Add(a, uint32(rN)+8))
	if base.B2i32(uint32(aJN) < uint32(Fc))|base.B2i32(uint32(Fc) < uint32(Fa)) != 0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(rN)+4)) = Fc
	if Fb != 0 {
		cG = Fb
		goto mg
	}
dc:
	m.StepsLeft = b - 1
	aJO = Fn2611(m, rM, 12)
	a = m.M
	b = m.StepsLeft
	Fd = aJO
mh:
	if Fd == 0 {
		goto mi
	}
	cG = Fd
mg:
	aJP = *(*int32)(unsafe.Add(a, uint32(h+236)))
	Fe = *(*int32)(unsafe.Add(a, uint32(h+16)))
	Ff = 0
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = Ff
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = Fe
	*(*int32)(unsafe.Add(a, uint32(cG))) = Ff
	if Ff < Fe {
		goto mj
	}
	abt = 0
mk:
	*(*int32)(unsafe.Add(a, uint32(cG))) = abt
	aJR = int32(*(*uint8)(unsafe.Add(a, uint32(pv))))
	if aJR&32 != 0 {
		goto ml
	}
	abu = 46
mm:
	aJS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn4079(m, abu, cG, 0, aJS)
	a = m.M
	b = m.StepsLeft
	abv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rO = *(*int32)(unsafe.Add(a, uint32(abv)))
	aJT = *(*int32)(unsafe.Add(a, uint32(rO)+32))
	if uint32(aJT) <= 15 {
		goto mn
	}
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+4))
	if rP == 0 {
		goto dd
	}
	Fg = *(*int32)(unsafe.Add(a, uint32(rP)+4))
	Fh = (0-Fg)&7 + Fg
	Fi = Fh + 16
	aJV = *(*int32)(unsafe.Add(a, uint32(rP)+8))
	if base.B2i32(uint32(aJV) < uint32(Fi))|base.B2i32(uint32(Fi) < uint32(Fg)) != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(rP)+4)) = Fi
	if Fh != 0 {
		fe = Fh
		goto mo
	}
dd:
	m.StepsLeft = b - 1
	aJW = Fn2611(m, rO, 16)
	a = m.M
	b = m.StepsLeft
	Fj = aJW
mp:
	if Fj == 0 {
		goto l
	}
	fe = Fj
mo:
	rQ = 0
	*(*int32)(unsafe.Add(a, uint32(fe)+12)) = rQ
	*(*uint16)(unsafe.Add(a, uint32(fe)+8)) = uint16(rQ)
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(fe))) = 25409020
	aJX = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if aJX == rQ {
		goto mq
	}
	Fn = rQ
mr:
	if Fn&21 != 4 {
		goto de
	}
	abB = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if 0 < abB {
		goto ms
	}
mt:
	*(*int32)(unsafe.Add(a, uint32(fe)+12)) = Fn | 16
de:
	m.StepsLeft = b - 1
	Fn4277(m, l, fe)
	a = m.M
	b = m.StepsLeft
	aJ4 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bh = o
	bi = p
	bj = q
	bV = l
	f = d
	ak = h
	cN = aJ4
	bk = r
	cw = ag
	bl = s
	bm = t
	bn = u
	bo = v
	bp = w
	bq = x
	br = y
	bs = z
	bt = A
	bu = B
	bv = C
	bw = D
	bx = E
	by = F
	goto e
kQ:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(ag+9))))
	Eu = *(*int32)(unsafe.Add(a, uint32(ag+176)))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if dd < a7 {
		goto mu
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Ew = a7 + 1
mv:
	aI5 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aI5)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Ew
	EY = Ew
	EZ = 2097152
df:
	abc = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if abc < 32767 {
		goto mw
	}
	aJo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aJo != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	abd = EY
	E0 = EZ
mx:
	abe = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(abe)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 21
	aJp = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(aJp)
	abf = -1
	if 65535 < uint32(E0) {
		goto my
	}
	abg = abf
mz:
	if E0 == 2097152 {
		goto mA
	}
	abh = abg
mB:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = abh + abd
	bW = o
	bX = p
	bY = q
	cx = h
	a9 = abe
	bZ = r
	Z = s
	b0 = t
	b1 = u
	b2 = v
	bd = w
	cy = x
	b3 = y
	b4 = z
	b5 = A
	b6 = B
	b7 = C
	b8 = D
	b9 = E
	ca = F
	goto d
aq:
	aI2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bh = o
	bi = p
	bj = q
	bV = l
	f = d
	ak = h
	cN = aI2
	bk = r
	cw = ag
	bl = s
	bm = t
	bn = u
	bo = v
	bp = w
	bq = x
	br = y
	bs = z
	bt = A
	bu = B
	bv = C
	bw = D
	bx = E
	by = F
	goto e
kU:
	m.StepsLeft = b - 1
	Fn4286(m, h+16, d)
	a = m.M
	b = m.StepsLeft
	aIU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aIU != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	aaq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aIV = *(*int32)(unsafe.Add(a, uint32(aaq)))
	aIW = *(*int32)(unsafe.Add(a, uint32(aIV)+72))
	m.StepsLeft = b - 1
	aIX = m.T0[aIW].(func(*base.Module, int32) int32)(m, aaq)
	a = m.M
	b = m.StepsLeft
	Et = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aIX != 0 {
		goto mC
	}
	m.StepsLeft = b - 1
	Fn4280(m, l, Et)
	a = m.M
	b = m.StepsLeft
	goto aq
kV:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+32))
	p5 = base.B2i32(cv <= bS)
	if p5 == 0 {
		goto mD
	}
	ln = 2097152
mE:
	aD1 = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if aD1 != 1 {
		goto dg
	}
	aD2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if aD2&144 == 0 {
		goto mF
	}
mG:
	switch ln - 48 {
	case 0:
		f8 = bS
		fb = cv
		goto ar
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto dh
	case 10, 11, 12, 13, 14, 15, 16, 19, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 36, 37, 38, 40, 41, 43, 44, 45, 46, 47, 48, 49, 51, 53, 54, 55, 56, 57, 58, 60, 61, 62, 63, 65, 66, 68, 69, 70, 72, 73:
		goto as
	case 17:
		goto mH
	case 18:
		goto di
	case 20, 35, 39, 52, 67, 71:
		goto dj
	case 32, 64:
		goto dk
	case 42:
		goto mI
	case 50:
		goto dl
	case 59:
		goto dm
	case 74:
		BU = 3
		goto br
	default:
	}
	if ln == 2097152 {
		goto dn
	}
as:
	m.StepsLeft = b - 1
	aHG = Fn4283(m, d, 1)
	a = m.M
	b = m.StepsLeft
	aHH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aHH != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	aHI = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(aHI)
	m.StepsLeft = b - 1
	Fn4273(m, dU, aHG)
	a = m.M
	b = m.StepsLeft
	aHJ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bh = o
	bi = p
	bj = q
	bV = l
	f = d
	ak = h
	cN = aHJ
	bk = r
	cw = ag
	bl = s
	bm = t
	bn = u
	bo = v
	bp = w
	bq = x
	br = y
	bs = z
	bt = A
	bu = B
	bv = C
	bw = D
	bx = E
	by = F
	goto e
mJ:
	aDY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	WB = int32(*(*uint8)(unsafe.Add(a, uint32(aDY+p4))))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = p4 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = WB
	bh = o
	bi = p
	bj = q
	bV = l
	f = d
	ak = h
	cN = WB
	bk = r
	cw = ag
	bl = s
	bm = t
	bn = u
	bo = v
	bp = w
	bq = x
	br = y
	bs = z
	bt = A
	bu = B
	bv = C
	bw = D
	bx = E
	by = F
	goto e
do:
	aDX = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aDX)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = WA
	goto L
mK:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	WA = BT + 1
	goto do
dp:
	aDT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aDT != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 12
	aDU = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(aDU)
	Wv = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(Wv)
	Ww = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	aDV = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aDW = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aDW
	Wx = -1
	if 65535 < uint32(Ww) {
		goto mL
	}
	Wy = Wx
mM:
	if Ww == 2097152 {
		goto mN
	}
	Wz = Wy
mO:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aDV + Wz
	bW = o
	bX = p
	bY = q
	cx = h
	a9 = Wv
	bZ = r
	Z = s
	b0 = t
	b1 = u
	b2 = v
	bd = w
	cy = x
	b3 = y
	b4 = z
	b5 = A
	b6 = B
	b7 = C
	b8 = D
	b9 = E
	ca = F
	goto d
bi:
	aDQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(aDQ)
	m.StepsLeft = b - 1
	Fn4273(m, dU, BS)
	a = m.M
	b = m.StepsLeft
	p4 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	BT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if BT <= p4 {
		goto mK
	}
	aDR = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if uint32(aDR) <= uint32(h) {
		goto mJ
	}
	aDS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aDS != 0 {
		goto aq
	}
	Wq = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Wq
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Wq)
	Wr = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Ws = -1
	if 65535 < uint32(Wr) {
		goto mP
	}
	Wt = Ws
mQ:
	if Wr == 2097152 {
		goto mR
	}
	Wu = Wt
mS:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Wu + p4
	WA = BT
	goto do
c2:
	aDN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if aDN&144 != 0 {
		goto dp
	}
	aDO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	if aDO&1 != 0 {
		goto dp
	}
	aDP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	BS = aDP
	goto bi
kX:
	Vz = h + 16
	lh = m.G0
	li = *(*int32)(unsafe.Add(a, uint32(d)+44))
	VA = -1
	BC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if 65535 < uint32(BC) {
		goto mT
	}
	VB = VA
mU:
	if BC == 2097152 {
		goto mV
	}
	VC = VB
mW:
	cM = li + VC
	bR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if li < bR {
		goto mX
	}
mY:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	BD = 2097152
mZ:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cM
	aDo = base.B2i32(cM < bR)
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aDo)
	if cM < bR {
		goto m0
	}
bs:
	aDG = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aDG)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bR + 1
A:
	Wl = 0
m1:
	aDI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aDI != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	if Wl == 0 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 11
	aDJ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(aDJ)
	aDK = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aDK)
	Wm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	aDL = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aDM = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aDM
	Wn = -1
	if 65535 < uint32(Wm) {
		goto m2
	}
	Wo = Wn
m3:
	if Wm == 2097152 {
		goto m4
	}
	Wp = Wo
m5:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aDL + Wp
	ar = o
	as = p
	at = q
	au = h
	av = r
	aw = s
	ax = t
	ay = u
	az = v
	aA = w
	aB = x
	aC = y
	aD = z
	aE = A
	aF = B
	aG = C
	aH = D
	aI = E
	aJ = F
	goto a
kR:
	aB6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aB6 == 0 {
		goto m6
	}
	px = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Az = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if px < Az {
		goto m7
	}
	aCf = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aCf)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Az + 1
bt:
	m.StepsLeft = b - 1
	dV = Fn4272(m, l)
	a = m.M
	b = m.StepsLeft
	ib = *(*int32)(unsafe.Add(a, uint32(ag+180)))
	Ue = *(*int32)(unsafe.Add(a, uint32(ag+172)))
	switch Ue - 1 {
	case 0:
		goto m8
	default:
		goto lU
	case 3:
		goto lQ
	}
kZ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	Ua = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Ua)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Ub = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(Ub)
	aB3 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aB4 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aB4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB3 - Ua
	bW = o
	bX = p
	bY = q
	cx = h
	a9 = Ub
	bZ = r
	Z = s
	b0 = t
	b1 = u
	b2 = v
	bd = w
	cy = x
	b3 = y
	b4 = z
	b5 = A
	b6 = B
	b7 = C
	b8 = D
	b9 = E
	ca = F
	goto d
m6:
	aB7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aB7 != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 5
	Uc = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Uc)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Ud = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(Ud)
	aB8 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aB9 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aB9
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB8 - Uc
	bW = o
	bX = p
	bY = q
	cx = h
	a9 = Ud
	bZ = r
	Z = s
	b0 = t
	b1 = u
	b2 = v
	bd = w
	cy = x
	b3 = y
	b4 = z
	b5 = A
	b6 = B
	b7 = C
	b8 = D
	b9 = E
	ca = F
	goto d
m7:
	aCa = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if !(uint32(h) < uint32(aCa)) {
		aCd = *(*int32)(unsafe.Add(a, uint32(d)+28))
		aCe = int32(*(*uint8)(unsafe.Add(a, uint32(aCd+px))))
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = px + 1
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = aCe
		goto bt
	}
	aCb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aCb != 0 {
		goto bt
	}
	aCc = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aCc)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Az
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	AA = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = AA
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(AA)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = px - AA
	goto bt
m8:
	ic = *(*int32)(unsafe.Add(a, uint32(ag+184)))
	if ic == 0 {
		goto c6
	}
	aCg = m.G0
	id = aCg - 16
	m.G0 = id
	aCh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+67)))
	if aCh != 0 {
		goto m9
	}
	Uf = 48
na:
	AB = *(*int32)(unsafe.Add(a, uint32(d+Uf)))
	*(*int32)(unsafe.Add(a, uint32(id)+12)) = AB
	Ug = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if Ug == 0 {
		goto nb
	}
	la = Ug
nc:
	Uj = *(*int32)(unsafe.Add(a, uint32(la)+8))
	if Uj < AB {
		goto nd
	}
	Uq = la
ne:
	aCr = *(*int32)(unsafe.Add(a, uint32(Uq)))
	AK = *(*int32)(unsafe.Add(a, uint32(aCr+ib<<2-4)))
	m.G0 = id + 16
	*(*int32)(unsafe.Add(a, uint32(AK)+20)) = ic
	eX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if eX == 0 {
		goto nf
	}
	Ut = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	if Ut == 0 {
		di = eX
		goto O
	}
	Uu = 4
	aCw = *(*int32)(unsafe.Add(a, uint32(ic+Uu)))
	AP = *(*int32)(unsafe.Add(a, uint32(ic)))
	ih = (aCw - AP) >> 1
	Uv = eX + Uu
	Uw = Uv
	pD = Ut
ng:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aCx = *(*int32)(unsafe.Add(a, uint32(pD)+16))
	Ux = *(*int32)(unsafe.Add(a, uint32(aCx+20)))
	aCy = *(*int32)(unsafe.Add(a, uint32(Ux+4)))
	Uy = *(*int32)(unsafe.Add(a, uint32(Ux)))
	AQ = (aCy - Uy) >> 1
	if ih < AQ {
		goto nh
	}
	AR = AQ
ni:
	if 0 < AR {
		goto nj
	}
nk:
	AU = base.B2i32(AQ < ih)
nl:
	if AU != 0 {
		goto nm
	}
	lb = pD
nn:
	if AU != 0 {
		goto no
	}
	UE = 0
np:
	UF = *(*int32)(unsafe.Add(a, uint32(pD+UE)))
	if UF != 0 {
		Uw = lb
		pD = UF
		goto ng
	}
	if lb == Uv {
		di = eX
		goto O
	}
	aCz = *(*int32)(unsafe.Add(a, uint32(lb)+16))
	UG = *(*int32)(unsafe.Add(a, uint32(aCz+20)))
	aCA = *(*int32)(unsafe.Add(a, uint32(UG+4)))
	UH = *(*int32)(unsafe.Add(a, uint32(UG)))
	AV = (aCA - UH) >> 1
	if AV < ih {
		goto nq
	}
	AW = ih
nr:
	if 0 < AW {
		goto ns
	}
nt:
	if AV <= ih {
		goto dq
	}
	di = eX
O:
	UU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if UU != 0 {
		goto nu
	}
nv:
	U2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+236)) = U2
	pE = *(*int32)(unsafe.Add(a, uint32(U2)))
	aCE = *(*int32)(unsafe.Add(a, uint32(pE)+32))
	if uint32(aCE) <= 11 {
		goto nw
	}
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+4))
	if pF == 0 {
		goto dr
	}
	Bb = *(*int32)(unsafe.Add(a, uint32(pF)+4))
	Bc = (0-Bb)&7 + Bb
	Bd = Bc + 12
	aCG = *(*int32)(unsafe.Add(a, uint32(pF)+8))
	if base.B2i32(uint32(aCG) < uint32(Bd))|base.B2i32(uint32(Bd) < uint32(Bb)) != 0 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(pF)+4)) = Bd
	if Bc != 0 {
		ii = Bc
		goto nx
	}
dr:
	m.StepsLeft = b - 1
	aCH = Fn2611(m, pE, 12)
	a = m.M
	b = m.StepsLeft
	Be = aCH
ny:
	if Be == 0 {
		goto nz
	}
	ii = Be
nx:
	aCI = *(*int32)(unsafe.Add(a, uint32(h+236)))
	Bf = *(*int32)(unsafe.Add(a, uint32(h+16)))
	Bg = 0
	*(*int32)(unsafe.Add(a, uint32(ii)+8)) = Bg
	*(*int32)(unsafe.Add(a, uint32(ii)+4)) = Bf
	*(*int32)(unsafe.Add(a, uint32(ii))) = Bg
	if Bg < Bf {
		goto nA
	}
	U3 = 0
nB:
	*(*int32)(unsafe.Add(a, uint32(ii))) = U3
	U4 = *(*int32)(unsafe.Add(a, uint32(di)+4))
	if U4 != 0 {
		goto nC
	}
	U5 = di + 4
	pH = U5
	Bn = U5
ds:
	aCT = *(*int32)(unsafe.Add(a, uint32(di)+8))
	pI = *(*int32)(unsafe.Add(a, uint32(aCT)))
	aCU = *(*int32)(unsafe.Add(a, uint32(pI)+32))
	if uint32(aCU) <= 23 {
		goto nD
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+4))
	if pJ == 0 {
		goto dt
	}
	Bo = *(*int32)(unsafe.Add(a, uint32(pJ)+4))
	Bp = (0-Bo)&7 + Bo
	Bq = Bp + 24
	aCW = *(*int32)(unsafe.Add(a, uint32(pJ)+8))
	if base.B2i32(uint32(aCW) < uint32(Bq))|base.B2i32(uint32(Bq) < uint32(Bo)) != 0 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(pJ)+4)) = Bq
	if Bp != 0 {
		f2 = Bp
		goto nE
	}
dt:
	m.StepsLeft = b - 1
	aCX = Fn2611(m, pI, 24)
	a = m.M
	b = m.StepsLeft
	Br = aCX
nF:
	if Br == 0 {
		goto am
	}
	f2 = Br
nE:
	*(*int32)(unsafe.Add(a, uint32(f2)+20)) = ii
	*(*int32)(unsafe.Add(a, uint32(f2)+16)) = AK
	*(*int32)(unsafe.Add(a, uint32(f2)+8)) = Bn
	*(*int64)(unsafe.Add(a, uint32(f2))) = 0
	*(*int32)(unsafe.Add(a, uint32(pH))) = f2
	aCY = *(*int32)(unsafe.Add(a, uint32(di)))
	Vq = *(*int32)(unsafe.Add(a, uint32(aCY)))
	if Vq != 0 {
		goto nG
	}
	le = f2
nH:
	pK = *(*int32)(unsafe.Add(a, uint32(di)+4))
	aC0 = base.B2i32(pK == le)
	*(*uint8)(unsafe.Add(a, uint32(le)+12)) = uint8(aC0)
	if pK == le {
		goto at
	}
	pL = le
nI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(pL)+8))
	aC1 = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+12)))
	if aC1 != 0 {
		goto at
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	pM = *(*int32)(unsafe.Add(a, uint32(ep)))
	if pM == bU {
		goto nJ
	}
	if pM == 0 {
		goto du
	}
	aDa = int32(*(*uint8)(unsafe.Add(a, uint32(pM)+12)))
	if aDa != 0 {
		goto du
	}
	Vs = pM
nK:
	Vt = 1
	*(*uint8)(unsafe.Add(a, uint32(bU)+12)) = uint8(Vt)
	*(*uint8)(unsafe.Add(a, uint32(ep)+12)) = uint8(base.B2i32(pK == ep))
	*(*uint8)(unsafe.Add(a, uint32(Vs)+12)) = uint8(Vt)
	if ep != pK {
		pL = ep
		goto nI
	}
at:
	aDh = *(*int32)(unsafe.Add(a, uint32(di)+12))
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = aDh + 1
	Bx = f2
dv:
	eq = *(*int32)(unsafe.Add(a, uint32(Bx)+20))
	By = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	Vv = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	if By < Vv {
		goto nL
	}
	aDj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Vw = 1
	Vx = Vv<<(uint(Vw)%32) | Vw
	m.StepsLeft = b - 1
	Bz = Fn11164(m, aDj, Vx, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	BA = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	if 0 < BA {
		goto nM
	}
	BB = BA
nN:
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = Vx
	*(*int32)(unsafe.Add(a, uint32(eq))) = Bz
	*(*int32)(unsafe.Add(a, uint32(eq)+8)) = BB + 1
	*(*int32)(unsafe.Add(a, uint32(Bz+BB<<2))) = ib
	goto N
m9:
	Uf = 52
	goto na
nb:
	Uh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(id)+8)) = Uh
	m.StepsLeft = b - 1
	Ui = Fn3988(m, Uh, id+12, id+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Ui
	la = Ui
	goto nc
nO:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
nd:
	ie = la
	ig = la + 8
	Uk = Uj
nP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aCi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	py = *(*int32)(unsafe.Add(a, uint32(aCi)))
	aCj = *(*int32)(unsafe.Add(a, uint32(py)+32))
	if uint32(aCj) <= 27 {
		goto nQ
	}
	pz = *(*int32)(unsafe.Add(a, uint32(py)+4))
	if pz == 0 {
		goto dw
	}
	AC = *(*int32)(unsafe.Add(a, uint32(pz)+4))
	AD = (0-AC)&7 + AC
	AE = AD + 28
	aCl = *(*int32)(unsafe.Add(a, uint32(pz)+8))
	if base.B2i32(uint32(aCl) < uint32(AE))|base.B2i32(uint32(AE) < uint32(AC)) != 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(pz)+4)) = AE
	if AD != 0 {
		f0 = AD
		goto nR
	}
dw:
	m.StepsLeft = b - 1
	aCm = Fn2611(m, py, 28)
	a = m.M
	b = m.StepsLeft
	AF = aCm
nS:
	if AF == 0 {
		goto nO
	}
	f0 = AF
nR:
	aA3 = 0
	*(*int64)(unsafe.Add(a, uint32(f0)+12)) = aA3
	*(*int32)(unsafe.Add(a, uint32(f0)+8)) = Uk + 1
	*(*int32)(unsafe.Add(a, uint32(f0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f0))) = 25409840
	*(*int64)(unsafe.Add(a, uint32(f0)+17)) = aA3
	AG = *(*int32)(unsafe.Add(a, uint32(ig)))
	Ul = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	if AG < Ul {
		goto nT
	}
	aCo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Um = 1
	Un = Ul<<(uint(Um)%32) | Um
	m.StepsLeft = b - 1
	AH = Fn3989(m, aCo, Un)
	a = m.M
	b = m.StepsLeft
	AI = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 0 < AI {
		goto nU
	}
	AJ = AI
nV:
	*(*int32)(unsafe.Add(a, uint32(ie)+4)) = Un
	*(*int32)(unsafe.Add(a, uint32(ie))) = AH
	*(*int32)(unsafe.Add(a, uint32(ig))) = AJ + 1
	*(*int32)(unsafe.Add(a, uint32(AH+AJ<<2))) = f0
nW:
	pA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Up = *(*int32)(unsafe.Add(a, uint32(pA)+8))
	if Up < AB {
		ie = pA
		ig = pA + 8
		Uk = Up
		goto nP
	}
	Uq = pA
	goto ne
nQ:
	m.StepsLeft = b - 1
	aCk = Fn2612(m, py, 28)
	a = m.M
	b = m.StepsLeft
	AF = aCk
	goto nS
nT:
	*(*int32)(unsafe.Add(a, uint32(ig))) = AG + 1
	aCn = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(aCn+AG<<2))) = f0
	goto nW
nU:
	Uo = AI << 2
	if Uo != 0 {
		goto nX
	}
nY:
	aCq = *(*int32)(unsafe.Add(a, uint32(ig)))
	AJ = aCq
	goto nV
nX:
	aCp = *(*int32)(unsafe.Add(a, uint32(ie)))
	base.MemoryCopy(m, AH, aCp, Uo)
	goto nY
nf:
	Ur = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pB = *(*int32)(unsafe.Add(a, uint32(Ur)))
	aCs = *(*int32)(unsafe.Add(a, uint32(pB)+32))
	if uint32(aCs) <= 15 {
		goto nZ
	}
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+4))
	if pC == 0 {
		goto dx
	}
	AL = *(*int32)(unsafe.Add(a, uint32(pC)+4))
	AM = (0-AL)&7 + AL
	AN = AM + 16
	aCu = *(*int32)(unsafe.Add(a, uint32(pC)+8))
	if base.B2i32(uint32(aCu) < uint32(AN))|base.B2i32(uint32(AN) < uint32(AL)) != 0 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(pC)+4)) = AN
	if AM != 0 {
		f1 = AM
		goto n0
	}
dx:
	m.StepsLeft = b - 1
	aCv = Fn2611(m, pB, 16)
	a = m.M
	b = m.StepsLeft
	AO = aCv
n1:
	if AO == 0 {
		goto l
	}
	f1 = AO
n0:
	Us = 0
	*(*int32)(unsafe.Add(a, uint32(f1)+12)) = Us
	*(*int32)(unsafe.Add(a, uint32(f1)+8)) = Ur
	*(*int32)(unsafe.Add(a, uint32(f1)+4)) = Us
	*(*int32)(unsafe.Add(a, uint32(f1))) = f1 + 4
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f1
	di = f1
	goto O
nZ:
	m.StepsLeft = b - 1
	aCt = Fn2612(m, pB, 16)
	a = m.M
	b = m.StepsLeft
	AO = aCt
	goto n1
n2:
	AU = base.B2i32(uint32(UA) < uint32(UB))
	goto nl
nh:
	AR = ih
	goto ni
nj:
	AS = Uy
	AT = AP
	Uz = AR
n3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	UA = int32(*(*uint16)(unsafe.Add(a, uint32(AS))))
	UB = int32(*(*uint16)(unsafe.Add(a, uint32(AT))))
	if UA != UB {
		goto n2
	}
	UC = 2
	UD = Uz - 1
	if UD != 0 {
		AS = AS + UC
		AT = AT + UC
		Uz = UD
		goto n3
	}
	goto nk
nm:
	lb = Uw
	goto nn
no:
	UE = 4
	goto np
dq:
	UN = *(*int32)(unsafe.Add(a, uint32(lb)+20))
	UO = *(*int32)(unsafe.Add(a, uint32(UN)+8))
	if UO == 0 {
		di = eX
		goto O
	}
	UP = *(*int32)(unsafe.Add(a, uint32(ag)+196))
	if UP == 0 {
		goto bm
	}
	UQ = *(*int32)(unsafe.Add(a, uint32(UN)))
	aCB = *(*int32)(unsafe.Add(a, uint32(ag)+192))
	AZ = UQ
n4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)))
	A1 = aCB
	A2 = UP<<3 - 8
n5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA4 = *(*int64)(unsafe.Add(a, uint32(A1)))
	UR = base.I32_wrap_i64(aA4)
	if base.B2i32(UR <= A0)&base.B2i32(A0 <= base.I32_wrap_i64(int64(uint64(aA4)>>32))) == 0 {
		goto n6
	}
	UT = AZ + 4
	if UT != UQ+UO<<2 {
		AZ = UT
		goto n4
	}
	di = eX
	goto O
n7:
	if uint32(UJ) < uint32(UK) {
		di = eX
		goto O
	}
	goto dq
nq:
	AW = AV
	goto nr
ns:
	AX = UH
	UI = AW
	AY = AP
n8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	UJ = int32(*(*uint16)(unsafe.Add(a, uint32(AY))))
	UK = int32(*(*uint16)(unsafe.Add(a, uint32(AX))))
	if UJ != UK {
		goto n7
	}
	UL = 2
	UM = UI - 1
	if UM != 0 {
		AX = AX + UL
		UI = UM
		AY = AY + UL
		goto n8
	}
	goto nt
n6:
	if A0 <= UR {
		goto bm
	}
	US = 8
	if A2 != 0 {
		A1 = A1 + US
		A2 = A2 - US
		goto n5
	}
	goto bm
nC:
	Va = *(*int32)(unsafe.Add(a, uint32(AK)+20))
	aCP = *(*int32)(unsafe.Add(a, uint32(Va+4)))
	Bh = *(*int32)(unsafe.Add(a, uint32(Va)))
	lc = (aCP - Bh) >> 1
	dW = U4
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aCQ = *(*int32)(unsafe.Add(a, uint32(dW)+16))
	Vb = *(*int32)(unsafe.Add(a, uint32(aCQ+20)))
	aCR = *(*int32)(unsafe.Add(a, uint32(Vb+4)))
	Bi = *(*int32)(unsafe.Add(a, uint32(Vb)))
	ld = (aCR - Bi) >> 1
	aCS = base.B2i32(ld < lc)
	if ld < lc {
		goto n9
	}
	pG = lc
oa:
	Vc = 0
	Vd = base.B2i32(pG <= Vc)
	if Vd == Vc {
		goto ob
	}
oc:
	if lc < ld {
		goto dz
	}
od:
	if Vd == 0 {
		goto oe
	}
of:
	if ld < lc {
		goto dA
	}
	Bx = dW
	goto dv
og:
	aCK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aCK != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 23
	aCL = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(aCL)
	aCM = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aCM)
	U6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	aCN = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aCO = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aCO
	U7 = -1
	if 65535 < uint32(U6) {
		goto oh
	}
	U8 = U7
oi:
	if U6 == 2097152 {
		goto oj
	}
	U9 = U8
ok:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aCN + U9
	goto N
nu:
	A3 = UU
ol:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(A3+184)))
	if A4 == 0 {
		goto dB
	}
	aCC = *(*int32)(unsafe.Add(a, uint32(A4)+4))
	UV = *(*int32)(unsafe.Add(a, uint32(A4)))
	A5 = aCC - UV
	aCD = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	UW = *(*int32)(unsafe.Add(a, uint32(ic)))
	if A5 != aCD-UW {
		goto dB
	}
	A6 = 0
	if A5 == A6 {
		Ba = A6
		goto dC
	}
	A7 = UV
	A8 = UW
	UX = A5
om:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	UY = int32(*(*uint8)(unsafe.Add(a, uint32(A7))))
	UZ = int32(*(*uint8)(unsafe.Add(a, uint32(A8))))
	if UY == UZ {
		goto on
	}
	Ba = UY - UZ
dC:
	if Ba == 0 {
		goto og
	}
dB:
	U1 = *(*int32)(unsafe.Add(a, uint32(A3)))
	if U1 != 0 {
		A3 = U1
		goto ol
	}
	goto nv
on:
	A9 = 1
	U0 = UX - A9
	if U0 != 0 {
		A7 = A7 + A9
		A8 = A8 + A9
		UX = U0
		goto om
	}
	Ba = A6
	goto dC
nz:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
nw:
	m.StepsLeft = b - 1
	aCF = Fn2612(m, pE, 12)
	a = m.M
	b = m.StepsLeft
	Be = aCF
	goto ny
nA:
	m.StepsLeft = b - 1
	aCJ = Fn3989(m, aCI, Bf)
	a = m.M
	b = m.StepsLeft
	U3 = aCJ
	goto nB
oh:
	U8 = -2
	goto oi
oj:
	U9 = U7
	goto ok
oo:
	pH = dW + 4
	Bn = dW
	goto ds
dz:
	Vj = *(*int32)(unsafe.Add(a, uint32(dW)))
	if Vj != 0 {
		dW = Vj
		goto dy
	}
	pH = dW
	Bn = dW
	goto ds
op:
	if uint32(Vg) <= uint32(Vf) {
		goto od
	}
	goto dz
n9:
	pG = ld
	goto oa
ob:
	Bj = Bh
	Bk = Bi
	Ve = pG
oq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Vf = int32(*(*uint16)(unsafe.Add(a, uint32(Bj))))
	Vg = int32(*(*uint16)(unsafe.Add(a, uint32(Bk))))
	if Vf != Vg {
		goto op
	}
	Vh = 2
	Vi = Ve - 1
	if Vi != 0 {
		Bj = Bj + Vh
		Bk = Bk + Vh
		Ve = Vi
		goto oq
	}
	goto oc
dA:
	Vp = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	if Vp != 0 {
		dW = Vp
		goto dy
	}
	goto oo
or:
	if uint32(Vl) < uint32(Vm) {
		goto dA
	}
	Bx = dW
	goto dv
oe:
	Bl = Bh
	Bm = Bi
	Vk = pG
os:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Vl = int32(*(*uint16)(unsafe.Add(a, uint32(Bm))))
	Vm = int32(*(*uint16)(unsafe.Add(a, uint32(Bl))))
	if Vl != Vm {
		goto or
	}
	Vn = 2
	Vo = Vk - 1
	if Vo != 0 {
		Bl = Bl + Vn
		Bm = Bm + Vn
		Vk = Vo
		goto os
	}
	goto of
nD:
	m.StepsLeft = b - 1
	aCV = Fn2612(m, pI, 24)
	a = m.M
	b = m.StepsLeft
	Br = aCV
	goto nF
nG:
	*(*int32)(unsafe.Add(a, uint32(di))) = Vq
	aCZ = *(*int32)(unsafe.Add(a, uint32(pH)))
	le = aCZ
	goto nH
ot:
	eZ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if eZ != pL {
		goto ou
	}
	Bv = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	*(*int32)(unsafe.Add(a, uint32(bU))) = Bv
	if Bv != 0 {
		goto ov
	}
	lg = ep
ow:
	*(*int32)(unsafe.Add(a, uint32(eZ)+8)) = lg
	aDc = *(*int32)(unsafe.Add(a, uint32(lg)))
	if aDc == bU {
		goto ox
	}
	*(*int32)(unsafe.Add(a, uint32(lg)+4)) = eZ
oy:
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = eZ
	aDd = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	Vu = eZ
	e0 = aDd
oz:
	aDe = 1
	*(*uint8)(unsafe.Add(a, uint32(Vu)+12)) = uint8(aDe)
	aDf = 0
	*(*uint8)(unsafe.Add(a, uint32(e0)+12)) = uint8(aDf)
	ik = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	Bw = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(e0)+4)) = Bw
	if Bw != 0 {
		goto oA
	}
oB:
	pO = *(*int32)(unsafe.Add(a, uint32(e0)+8))
	*(*int32)(unsafe.Add(a, uint32(ik)+8)) = pO
	aDg = *(*int32)(unsafe.Add(a, uint32(pO)))
	if aDg == e0 {
		goto oC
	}
	*(*int32)(unsafe.Add(a, uint32(pO)+4)) = ik
oD:
	*(*int32)(unsafe.Add(a, uint32(ik))) = e0
	*(*int32)(unsafe.Add(a, uint32(e0)+8)) = ik
	goto at
du:
	goto ot
nJ:
	Bs = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	if Bs == 0 {
		goto oE
	}
	aC2 = int32(*(*uint8)(unsafe.Add(a, uint32(Bs)+12)))
	if aC2 == 0 {
		Vs = Bs
		goto nK
	}
oE:
	aC3 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if aC3 == pL {
		goto oF
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	Bt = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = Bt
	if Bt != 0 {
		goto oG
	}
	lf = ep
oH:
	*(*int32)(unsafe.Add(a, uint32(f3)+8)) = lf
	aC5 = *(*int32)(unsafe.Add(a, uint32(lf)))
	if aC5 == bU {
		goto oI
	}
	*(*int32)(unsafe.Add(a, uint32(lf)+4)) = f3
oJ:
	*(*int32)(unsafe.Add(a, uint32(f3))) = bU
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = f3
	aC6 = *(*int32)(unsafe.Add(a, uint32(f3)+8))
	Vr = f3
	eY = aC6
oK:
	aC7 = 1
	*(*uint8)(unsafe.Add(a, uint32(Vr)+12)) = uint8(aC7)
	aC8 = 0
	*(*uint8)(unsafe.Add(a, uint32(eY)+12)) = uint8(aC8)
	ij = *(*int32)(unsafe.Add(a, uint32(eY)))
	Bu = *(*int32)(unsafe.Add(a, uint32(ij)+4))
	*(*int32)(unsafe.Add(a, uint32(eY))) = Bu
	if Bu != 0 {
		goto oL
	}
oM:
	pN = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	*(*int32)(unsafe.Add(a, uint32(ij)+8)) = pN
	aC9 = *(*int32)(unsafe.Add(a, uint32(pN)))
	if aC9 == eY {
		goto oN
	}
	*(*int32)(unsafe.Add(a, uint32(pN)+4)) = ij
oO:
	*(*int32)(unsafe.Add(a, uint32(ij)+4)) = eY
	*(*int32)(unsafe.Add(a, uint32(eY)+8)) = ij
	goto at
oF:
	Vr = bU
	eY = ep
	goto oK
oG:
	*(*int32)(unsafe.Add(a, uint32(Bt)+8)) = bU
	aC4 = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	lf = aC4
	goto oH
oI:
	*(*int32)(unsafe.Add(a, uint32(lf))) = f3
	goto oJ
oL:
	*(*int32)(unsafe.Add(a, uint32(Bu)+8)) = eY
	goto oM
oN:
	*(*int32)(unsafe.Add(a, uint32(pN))) = ij
	goto oO
ou:
	Vu = bU
	e0 = ep
	goto oz
ov:
	*(*int32)(unsafe.Add(a, uint32(Bv)+8)) = bU
	aDb = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	lg = aDb
	goto ow
ox:
	*(*int32)(unsafe.Add(a, uint32(lg))) = eZ
	goto oy
oA:
	*(*int32)(unsafe.Add(a, uint32(Bw)+8)) = e0
	goto oB
oC:
	*(*int32)(unsafe.Add(a, uint32(pO))) = ik
	goto oD
nL:
	*(*int32)(unsafe.Add(a, uint32(eq)+8)) = By + 1
	aDi = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(aDi+By<<2))) = ib
	goto N
nM:
	Vy = BA << 2
	if Vy != 0 {
		goto oP
	}
oQ:
	aDl = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	BB = aDl
	goto nN
oP:
	aDk = *(*int32)(unsafe.Add(a, uint32(eq)))
	base.MemoryCopy(m, Bz, aDk, Vy)
	goto oQ
mT:
	VB = -2
	goto mU
mV:
	VC = VA
	goto mW
dD:
	aDH = int32(*(*uint8)(unsafe.Add(a, uint32(cM+e1))))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aDH
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cM + 1
	goto A
oR:
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	g7 = VG
	pS = pR
	VM = VH
	BE = dX
	BF = 0
oS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aDu = base.I32_div_u_s(-2147483601-pS, int32(10))
	if aDu < BF {
		goto oT
	}
	if bR <= g7 {
		BI = dX
		goto dE
	}
	if uint32(pP) <= uint32(lh) {
		goto oU
	}
	VS = 1
	if BE&VS != 0 {
		BJ = g7
		pV = pS
		VX = VS
		goto dF
	}
	VT = g7
oV:
	pU = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = pU
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(pU)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = VT - pU
	BI = pU
dE:
	VU = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = VU
	BQ = VU
	Wg = BI
oW:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cM
	aDE = base.B2i32(cM < bR)
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aDE)
	if cM < bR {
		goto oX
	}
	goto bs
dG:
	VH = pR - 48
	if uint32(VH) <= 9 {
		goto oR
	}
	BD = pR
	goto mZ
oY:
	aDn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	VE = int32(*(*uint8)(unsafe.Add(a, uint32(aDn+li))))
	VF = li + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = VF
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = VE
	VG = VF
	pR = VE
	goto dG
mX:
	pP = *(*int32)(unsafe.Add(a, uint32(d)+72))
	pQ = base.B2i32(uint32(pP) <= uint32(lh))
	if uint32(pP) <= uint32(lh) {
		goto oY
	}
	aDm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aDm != 0 {
		VG = li
		pR = BC
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cM
	VD = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = VD
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(VD)
	goto mY
m0:
	aDp = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if !(uint32(lh) < uint32(aDp)) {
		aDs = *(*int32)(unsafe.Add(a, uint32(d)+28))
		aDt = int32(*(*uint8)(unsafe.Add(a, uint32(aDs+cM))))
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = cM + 1
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = aDt
		goto A
	}
	aDq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aDq != 0 {
		goto A
	}
	aDr = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aDr)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bR
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	VI = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = VI
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(VI)
	VJ = -1
	if 65535 < uint32(BD) {
		goto oZ
	}
	VK = VJ
o0:
	if BD == 2097152 {
		goto o1
	}
	VL = VK
o2:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = VL + cM
	goto A
oZ:
	VK = -2
	goto o0
o1:
	VL = VJ
	goto o2
bu:
	Wl = BR
	goto m1
o3:
	if pW != 44 {
		goto o4
	}
	if bR <= er {
		p3 = dX
		goto au
	}
	if pQ == 0 {
		goto o5
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(er+e1))))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = lj
	lk = er + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = lk
	if lj == 125 {
		goto o6
	}
	V1 = 0
	V2 = lj - 48
	if 9 < uint32(V2) {
		p1 = V1
		lm = lk
		p2 = lj
		goto dH
	}
	V3 = V2
	BL = V1
	ll = lk
	V4 = lj
o7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aDx = base.I32_div_u_s(-2147483601-V4, int32(10))
	if aDx < BL {
		goto o8
	}
	if ll == bR {
		p3 = dX
		goto au
	}
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(ll+e1))))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = p0
	BO = ll + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = BO
	V5 = 10
	V6 = BL*V5 + V3
	V7 = p0 - 48
	if uint32(V7) < uint32(V5) {
		V3 = V7
		BL = V6
		ll = BO
		V4 = p0
		goto o7
	}
	p1 = V6
	lm = BO
	p2 = p0
dH:
	if p2 == 125 {
		goto o9
	}
	BP = p2
	Wa = dX
pa:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cM
	Wb = base.B2i32(cM < bR)
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(Wb)
	if Wb == 0 {
		goto bs
	}
	if pQ == 0 {
		goto pb
	}
	goto dD
dI:
	goto o3
dF:
	VY = 10
	VZ = BF*VY + VM
	V0 = pV - 48
	if uint32(V0) < uint32(VY) {
		g7 = BJ
		pS = pV
		VM = V0
		BE = VX
		BF = VZ
		goto oS
	}
	er = BJ
	pW = pV
	pX = VZ
	goto dI
oU:
	VV = int32(*(*uint8)(unsafe.Add(a, uint32(g7+e1))))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = VV
	VW = g7 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = VW
	BJ = VW
	pV = VV
	VX = BE
	goto dF
oT:
	il = g7
	VN = pS
	BG = dX
pc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bR <= il {
		BI = dX
		goto dE
	}
	if pQ == 0 {
		goto pd
	}
	VP = int32(*(*uint8)(unsafe.Add(a, uint32(il+e1))))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = VP
	VQ = il + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = VQ
	BH = VQ
	pT = VP
	VR = BG
pe:
	if uint32(pT-48) < 10 {
		il = BH
		VN = pT
		BG = VR
		goto pc
	}
	er = BH
	pW = pT
	pX = 2147483647
	goto dI
pd:
	VO = 1
	if BG&VO != 0 {
		BH = il
		pT = VN
		VR = VO
		goto pe
	}
	VT = il
	goto oV
au:
	V9 = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = V9
	BP = V9
	Wa = p3
	goto pa
P:
	*(*int32)(unsafe.Add(a, uint32(Vz))) = pX
	*(*int32)(unsafe.Add(a, uint32(Vz))) = im
	BR = 1
	goto bu
o6:
	if lk < bR {
		goto pf
	}
	aDC = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aDC)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bR + 1
	im = 2147483647
	goto P
bv:
	im = pX
	goto P
pg:
	aDA = int32(*(*uint8)(unsafe.Add(a, uint32(er+e1))))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aDA
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = er + 1
	goto bv
o4:
	if pW != 125 {
		BQ = pW
		Wg = dX
		goto oW
	}
	if !(er < bR) {
		aDw = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aDw)
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = bR + 1
		goto bv
	}
	if uint32(pP) <= uint32(lh) {
		goto pg
	}
	if dX&1 != 0 {
		im = pX
		goto P
	}
	aDv = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aDv)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bR
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	BK = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = BK
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(BK)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = er - BK
	goto bv
o9:
	if lm < bR {
		goto ph
	}
	aDz = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aDz)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bR + 1
	im = p1
	goto P
pi:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cM
	V8 = base.B2i32(cM < bR)
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(V8)
	if V8 == 0 {
		goto bs
	}
	goto A
o5:
	if dX&1 != 0 {
		goto pi
	}
	pY = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = pY
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(pY)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = er - pY
	p3 = pY
	goto au
o8:
	pZ = ll
pj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bR <= pZ {
		p3 = dX
		goto au
	}
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(pZ+e1))))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = BM
	BN = pZ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = BN
	if uint32((BM-48)&255) < 10 {
		pZ = BN
		goto pj
	}
	p1 = 2147483647
	lm = BN
	p2 = BM
	goto dH
ph:
	aDy = int32(*(*uint8)(unsafe.Add(a, uint32(lm+e1))))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aDy
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = lm + 1
	im = p1
	goto P
pf:
	aDB = int32(*(*uint8)(unsafe.Add(a, uint32(lk+e1))))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aDB
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = er + 2
	im = 2147483647
	goto P
pb:
	if Wa&1 != 0 {
		BR = 0
		goto bu
	}
	aDD = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aDD)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bR
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Wc = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Wc
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Wc)
	Wd = -1
	if 65535 < uint32(BP) {
		goto pk
	}
	We = Wd
pl:
	if BP == 2097152 {
		goto pm
	}
	Wf = We
pn:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Wf + cM
	goto A
pk:
	We = -2
	goto pl
pm:
	Wf = Wd
	goto pn
oX:
	if pQ != 0 {
		goto dD
	}
	if Wg&1 != 0 {
		BR = 0
		goto bu
	}
	aDF = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aDF)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bR
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Wh = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Wh
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Wh)
	Wi = -1
	if 65535 < uint32(BQ) {
		goto po
	}
	Wj = Wi
pp:
	if BQ == 2097152 {
		goto pq
	}
	Wk = Wj
pr:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Wk + cM
	goto A
po:
	Wj = -2
	goto pp
pq:
	Wk = Wi
	goto pr
m2:
	Wo = -2
	goto m3
m4:
	Wp = Wn
	goto m5
mP:
	Wt = -2
	goto mQ
mR:
	Wu = Ws
	goto mS
mL:
	Wy = -2
	goto mM
mN:
	Wz = Wx
	goto mO
mD:
	aDZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aD0 = int32(*(*uint8)(unsafe.Add(a, uint32(aDZ+bS))))
	ln = aD0
	goto mE
dn:
	aIT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aIT != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	aao = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aao)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cv
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 6
	aap = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(aap)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bS - aap
	bW = o
	bX = p
	bY = q
	cx = h
	a9 = aao
	bZ = r
	Z = s
	b0 = t
	b1 = u
	b2 = v
	bd = w
	cy = x
	b3 = y
	b4 = z
	b5 = A
	b6 = B
	b7 = C
	b8 = D
	b9 = E
	ca = F
	goto d
ps:
	aIR = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(aIR)
	aIS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bh = o
	bi = p
	bj = q
	bV = l
	f = d
	ak = h
	cN = aIS
	bk = r
	cw = ag
	bl = s
	bm = t
	bn = u
	bo = v
	bp = w
	bq = x
	br = y
	bs = z
	bt = A
	bu = B
	bv = C
	bw = D
	bx = E
	by = F
	goto e
ar:
	if f8 < fb {
		goto pt
	}
	aIw = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aIw)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Z6 = fb + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Z6
	iK = Z6
bw:
	aIx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	aIy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	Z7 = 0
	if base.B2i32((aIx|base.B2i32(aIy&144 != Z7))&1 == Z7)|base.B2i32(fb <= iK) != 0 {
		goto dJ
	}
	aIz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aIA = int32(*(*uint8)(unsafe.Add(a, uint32(aIz+iK))))
	if 9 < uint32((aIA-48)&255) {
		goto dJ
	}
	aIB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aIB != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 9
	aIC = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(aIC)
	Z8 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(Z8)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = fb
	Z9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	aaa = -1
	if 65535 < uint32(Z9) {
		goto pu
	}
	aab = aaa
pv:
	if Z9 == 2097152 {
		goto pw
	}
	aac = aab
px:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aac + iK
	bW = o
	bX = p
	bY = q
	cx = h
	a9 = Z8
	bZ = r
	Z = s
	b0 = t
	b1 = u
	b2 = v
	bd = w
	cy = x
	b3 = y
	b4 = z
	b5 = A
	b6 = B
	b7 = C
	b8 = D
	b9 = E
	ca = F
	goto d
B:
	aHM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aHM != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	if hh != 0 {
		goto py
	}
	aIb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if aIb&144 == 0 {
		goto pz
	}
pA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8
	aId = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(aId)
	ZO = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(ZO)
	ZP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	aIe = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aIf = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aIf
	ZQ = -1
	if 65535 < uint32(ZP) {
		goto pB
	}
	ZR = ZQ
pC:
	if ZP == 2097152 {
		goto pD
	}
	ZS = ZR
pE:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aIe + ZS
	bW = o
	bX = p
	bY = q
	cx = h
	a9 = ZO
	bZ = r
	Z = s
	b0 = t
	b1 = u
	b2 = v
	bd = w
	cy = x
	b3 = y
	b4 = z
	b5 = A
	b6 = B
	b7 = C
	b8 = D
	b9 = E
	ca = F
	goto d
dK:
	Zu = 0
	hh = Zu
	fa = Zu
	goto B
Q:
	aHL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aHL != 0 {
		bW = o
		bX = p
		bY = q
		cx = h
		a9 = Y2
		bZ = r
		Z = s
		b0 = t
		b1 = u
		b2 = v
		bd = w
		cy = x
		b3 = y
		b4 = z
		b5 = A
		b6 = B
		b7 = C
		b8 = D
		b9 = E
		ca = F
		goto d
	}
	goto aq
pF:
	aHK = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(aHK)
	goto Q
dm:
	Dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	if Dp != 0 {
		Dy = Dp
		goto dL
	}
	aGU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+67)))
	if aGU&1 != 0 {
		Dy = Dp
		goto dL
	}
	ix = m.G0
	Yu = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Yv = -1
	qU = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if 65535 < uint32(qU) {
		goto pG
	}
	Yw = Yv
pH:
	if qU == 2097152 {
		goto pI
	}
	Yx = Yw
pJ:
	iy = Yu + Yx
	Yy = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if qU == 2097152 {
		goto pK
	}
	aGV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+32))
	iz = cF + 1
	aGW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	iA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lG = *(*int32)(unsafe.Add(a, uint32(d)+72))
	iB = Yu
	lH = qU
	qV = aGW
	cW = Yy
pL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iB < cF {
		goto pM
	}
	aGY = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aGY)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = iz
	YD = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = YD
	dH = YD
	cX = iz
	dI = qV
bx:
	switch lH - 91 {
	case 0:
		goto pN
	case 1:
		goto pO
	default:
	}
	if lH == 40 {
		goto pP
	}
	e7 = cX
	eu = dH
	e8 = dI
	ev = cW
p:
	if eu != 2097152 {
		iB = e7
		lH = eu
		qV = e8
		cW = ev
		goto pL
	}
	dJ = cF
	e9 = ev
q:
	aG4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+67)) = uint8(aG4)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = e9
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = iy
	aG5 = base.B2i32(iy < dJ)
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aG5)
	if iy < dJ {
		goto pQ
	}
	aHb = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aHb)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dJ + 1
by:
	aHc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	Dy = aHc
dL:
	Y2 = 0
	aHd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aHd != 0 {
		bW = o
		bX = p
		bY = q
		cx = h
		a9 = Y2
		bZ = r
		Z = s
		b0 = t
		b1 = u
		b2 = v
		bd = w
		cy = x
		b3 = y
		b4 = z
		b5 = A
		b6 = B
		b7 = C
		b8 = D
		b9 = E
		ca = F
		goto d
	}
	aHe = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	aHf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	Y3 = 0
	if (Dy|(aHe|base.B2i32(aHf&144 != Y3)))&1 == Y3 {
		goto as
	}
	Dz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	q0 = Dz + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = q0
	iG = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if q0 < iG {
		goto pR
	}
	Zb = iG + 1
pS:
	aHj = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aHj)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = iG
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 24
	Zc = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Zc)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Zb - Zc
	goto Q
dk:
	if p5 == 0 {
		goto pT
	}
	C7 = 2097152
pU:
	Yf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Yf
	qM = *(*int32)(unsafe.Add(a, uint32(Yf)))
	aGn = *(*int32)(unsafe.Add(a, uint32(qM)+32))
	if uint32(aGn) <= 11 {
		goto pV
	}
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+4))
	if qN == 0 {
		goto dM
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(qN)+4))
	C9 = (0-C8)&7 + C8
	Da = C9 + 12
	aGp = *(*int32)(unsafe.Add(a, uint32(qN)+8))
	if base.B2i32(uint32(aGp) < uint32(Da))|base.B2i32(uint32(Da) < uint32(C8)) != 0 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(qN)+4)) = Da
	if C9 != 0 {
		hc = C9
		goto pW
	}
dM:
	m.StepsLeft = b - 1
	aGq = Fn2611(m, qM, 12)
	a = m.M
	b = m.StepsLeft
	Db = aGq
pX:
	if Db == 0 {
		goto pY
	}
	hc = Db
pW:
	aGr = *(*int32)(unsafe.Add(a, uint32(h+12)))
	Dc = *(*int32)(unsafe.Add(a, uint32(h+16)))
	Dd = 0
	*(*int32)(unsafe.Add(a, uint32(hc)+8)) = Dd
	*(*int32)(unsafe.Add(a, uint32(hc)+4)) = Dc
	*(*int32)(unsafe.Add(a, uint32(hc))) = Dd
	if Dd < Dc {
		goto pZ
	}
	Yg = 0
p0:
	*(*int32)(unsafe.Add(a, uint32(hc))) = Yg
	*(*int32)(unsafe.Add(a, uint32(h)+236)) = hc
	qO = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = qO
	Yh = int32(*(*int8)(unsafe.Add(a, uint32(d)+40)))
	if Yh < qO {
		goto p1
	}
	Yk = qO
	Di = Yh
p2:
	aGy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Di&144 == 0 {
		goto p3
	}
p4:
	Yl = Di & 1
p5:
	m.StepsLeft = b - 1
	Fn4276(m, h+16, d, C7, 1, hc, Yk, aGy, Yl)
	a = m.M
	b = m.StepsLeft
	aGA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aGA != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	Ym = int32(*(*int8)(unsafe.Add(a, uint32(d)+40)))
	aGB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+21)))
	if aGB == 1 {
		goto p6
	}
	if Ym&-112 != 0 {
		goto o
	}
	aGM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	if aGM&1 != 0 {
		goto o
	}
	Yo = *(*int32)(unsafe.Add(a, uint32(d)+44))
	qT = Yo + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = qT
	Do = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if qT < Do {
		goto p7
	}
	aGR = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aGR)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Do + 1
dN:
	aGS = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(aGS)
	m.StepsLeft = b - 1
	Fn4278(m, dU, C7&65535)
	a = m.M
	b = m.StepsLeft
	aGT = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bh = o
	bi = p
	bj = q
	bV = l
	f = d
	ak = h
	cN = aGT
	bk = r
	cw = ag
	bl = s
	bm = t
	bn = u
	bo = v
	bp = w
	bq = x
	br = y
	bs = z
	bt = A
	bu = B
	bv = C
	bw = D
	bx = E
	by = F
	goto e
dj:
	if p5 == 0 {
		goto p8
	}
	CQ = 2097152
p9:
	XT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+236)) = XT
	XU = h + 16
	qG = *(*int32)(unsafe.Add(a, uint32(XT)))
	aFQ = *(*int32)(unsafe.Add(a, uint32(qG)+32))
	if uint32(aFQ) <= 11 {
		goto qa
	}
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+4))
	if qH == 0 {
		goto dO
	}
	CR = *(*int32)(unsafe.Add(a, uint32(qH)+4))
	CS = (0-CR)&7 + CR
	CT = CS + 12
	aFS = *(*int32)(unsafe.Add(a, uint32(qH)+8))
	if base.B2i32(uint32(aFS) < uint32(CT))|base.B2i32(uint32(CT) < uint32(CR)) != 0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(qH)+4)) = CT
	if CS != 0 {
		cE = CS
		goto qb
	}
dO:
	m.StepsLeft = b - 1
	aFT = Fn2611(m, qG, 12)
	a = m.M
	b = m.StepsLeft
	CU = aFT
qc:
	if CU == 0 {
		goto qd
	}
	cE = CU
qb:
	aFU = *(*int32)(unsafe.Add(a, uint32(h+236)))
	CV = *(*int32)(unsafe.Add(a, uint32(XU)))
	CW = 0
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = CW
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = CV
	*(*int32)(unsafe.Add(a, uint32(cE))) = CW
	if CW < CV {
		goto qe
	}
	XV = 0
qf:
	*(*int32)(unsafe.Add(a, uint32(cE))) = XV
	XW = 0
	aFW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	XX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if XX&144 == XW {
		goto qg
	}
qh:
	XZ = XX & 1
qi:
	m.StepsLeft = b - 1
	Fn4276(m, XU, d, CQ, 1, cE, XW, aFW, XZ)
	a = m.M
	b = m.StepsLeft
	aFY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aFY != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	aFZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+21)))
	if aFZ == 1 {
		goto qj
	}
	aGc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if aGc&144 != 0 {
		goto o
	}
	aGd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	if aGd&1 != 0 {
		goto o
	}
	X9 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	qL = X9 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = qL
	C6 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if qL < C6 {
		goto qk
	}
	aGi = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aGi)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = C6 + 1
dP:
	aGj = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(aGj)
	m.StepsLeft = b - 1
	Fn4278(m, dU, CQ&65535)
	a = m.M
	b = m.StepsLeft
	aGk = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bh = o
	bi = p
	bj = q
	bV = l
	f = d
	ak = h
	cN = aGk
	bk = r
	cw = ag
	bl = s
	bm = t
	bn = u
	bo = v
	bp = w
	bq = x
	br = y
	bs = z
	bt = A
	bu = B
	bv = C
	bw = D
	bx = E
	by = F
	goto e
di:
	CC = bS + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = CC
	if CC < cv {
		goto ql
	}
	aFu = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aFu)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cv + 1
bz:
	aFv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qx = *(*int32)(unsafe.Add(a, uint32(aFv)))
	aFw = *(*int32)(unsafe.Add(a, uint32(qx)+32))
	if uint32(aFw) <= 7 {
		goto qm
	}
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+4))
	if qy == 0 {
		goto dQ
	}
	CD = *(*int32)(unsafe.Add(a, uint32(qy)+4))
	CE = (0-CD)&7 + CD
	CF = CE + 8
	aFy = *(*int32)(unsafe.Add(a, uint32(qy)+8))
	if base.B2i32(uint32(aFy) < uint32(CF))|base.B2i32(uint32(CF) < uint32(CD)) != 0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(qy)+4)) = CF
	if CE != 0 {
		qz = CE
		goto qn
	}
dQ:
	m.StepsLeft = b - 1
	aFz = Fn2611(m, qx, 8)
	a = m.M
	b = m.StepsLeft
	CG = aFz
qo:
	if CG == 0 {
		goto l
	}
	qz = CG
qn:
	*(*int32)(unsafe.Add(a, uint32(qz)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(qz))) = 25409184
	aFA = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(aFA)
	m.StepsLeft = b - 1
	Fn4274(m, dU)
	a = m.M
	b = m.StepsLeft
	XL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aFB = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if XL == aFB {
		goto qp
	}
	XS = XL
qq:
	CP = XS + 1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = CP
	if CP == 0 {
		goto k
	}
	aFN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(aFN+CP<<2-4))) = qz
	goto M
dl:
	Co = bS + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Co
	if Co < cv {
		goto qr
	}
	aE5 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aE5)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cv + 1
bA:
	aE6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qo = *(*int32)(unsafe.Add(a, uint32(aE6)))
	aE7 = *(*int32)(unsafe.Add(a, uint32(qo)+32))
	if uint32(aE7) <= 7 {
		goto qs
	}
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+4))
	if qp == 0 {
		goto dR
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(qp)+4))
	Cq = (0-Cp)&7 + Cp
	Cr = Cq + 8
	aE9 = *(*int32)(unsafe.Add(a, uint32(qp)+8))
	if base.B2i32(uint32(aE9) < uint32(Cr))|base.B2i32(uint32(Cr) < uint32(Cp)) != 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(qp)+4)) = Cr
	if Cq != 0 {
		qq = Cq
		goto qt
	}
dR:
	m.StepsLeft = b - 1
	aFa = Fn2611(m, qo, 8)
	a = m.M
	b = m.StepsLeft
	Cs = aFa
qu:
	if Cs == 0 {
		goto l
	}
	qq = Cs
qt:
	*(*int32)(unsafe.Add(a, uint32(qq)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(qq))) = 25409184
	aFb = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(aFb)
	m.StepsLeft = b - 1
	Fn4274(m, dU)
	a = m.M
	b = m.StepsLeft
	XC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aFc = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if XC == aFc {
		goto qv
	}
	XJ = XC
qw:
	CB = XJ + 1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = CB
	if CB == 0 {
		goto k
	}
	aFo = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(aFo+CB<<2-4))) = qq
	goto M
dh:
	if p5 == 0 {
		goto qx
	}
	in = 2097104
qy:
	WM = 1
	e2 = bS - WM
	B9 = bS + WM
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = B9
	if B9 < cv {
		goto qz
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Cc = cv + 1
	Cd = in
dS:
	aEz = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aEz)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Cc
	g8 = Cd
bB:
	WX = 1
	aEA = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if g8 <= aEA {
		hh = WX
		fa = g8
		goto B
	}
	aEB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+67)))
	if aEB == 0 {
		goto qA
	}
qB:
	aET = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if g8 <= aET {
		hh = WX
		fa = g8
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = e2
	qn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aEU = base.B2i32(e2 < qn)
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aEU)
	if e2 < qn {
		goto qC
	}
	Cn = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(Cn)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = qn + 1
	hh = Cn
	fa = Cn
	goto B
dg:
	switch ln - 48 {
	case 0:
		f8 = bS
		fb = cv
		goto ar
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto dh
	case 10, 11, 12, 13, 14, 15, 16, 17, 19, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 36, 37, 38, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 51, 53, 54, 55, 56, 57, 58, 60, 61, 62, 63, 65, 66, 68, 69, 70:
		goto as
	case 18:
		goto di
	case 20, 35, 39, 52, 67, 71:
		goto dj
	case 32, 64:
		goto dk
	case 50:
		goto dl
	case 59:
		goto dm
	default:
	}
	if ln != 2097152 {
		goto as
	}
	goto dn
mF:
	aD3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	if aD3&1 == 0 {
		goto dg
	}
	goto mG
br:
	BV = bS + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = BV
	if BV < cv {
		goto qD
	}
	aD9 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aD9)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cv + 1
bC:
	aEa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p6 = *(*int32)(unsafe.Add(a, uint32(aEa)))
	aEb = *(*int32)(unsafe.Add(a, uint32(p6)+32))
	if uint32(aEb) <= 7 {
		goto qE
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+4))
	if p7 == 0 {
		goto dT
	}
	BW = *(*int32)(unsafe.Add(a, uint32(p7)+4))
	BX = (0-BW)&7 + BW
	BY = BX + 8
	aEd = *(*int32)(unsafe.Add(a, uint32(p7)+8))
	if base.B2i32(uint32(aEd) < uint32(BY))|base.B2i32(uint32(BY) < uint32(BW)) != 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(p7)+4)) = BY
	if BX != 0 {
		p8 = BX
		goto qF
	}
dT:
	m.StepsLeft = b - 1
	aEe = Fn2611(m, p6, 8)
	a = m.M
	b = m.StepsLeft
	BZ = aEe
qG:
	if BZ == 0 {
		goto l
	}
	p8 = BZ
qF:
	*(*int32)(unsafe.Add(a, uint32(p8)+4)) = BU
	*(*int32)(unsafe.Add(a, uint32(p8))) = 25409184
	aEf = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(aEf)
	m.StepsLeft = b - 1
	Fn4274(m, dU)
	a = m.M
	b = m.StepsLeft
	WE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aEg = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if WE == aEg {
		goto qH
	}
	WL = WE
qI:
	B8 = WL + 1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = B8
	if B8 == 0 {
		goto k
	}
	aEs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(aEs+B8<<2-4))) = p8
	goto M
mI:
	BU = 4
	goto br
mH:
	WC = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+66)) = uint8(WC)
	BU = WC
	goto br
qD:
	aD4 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if !(uint32(h) < uint32(aD4)) {
		aD7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
		aD8 = int32(*(*uint8)(unsafe.Add(a, uint32(aD7+BV))))
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = bS + 2
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = aD8
		goto bC
	}
	aD5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aD5 != 0 {
		goto bC
	}
	aD6 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aD6)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cv
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bS
	WD = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = WD
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(WD)
	goto bC
qE:
	m.StepsLeft = b - 1
	aEc = Fn2612(m, p6, 8)
	a = m.M
	b = m.StepsLeft
	BZ = aEc
	goto qG
qH:
	WF = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if WF != l+24 {
		goto qJ
	}
	qa = *(*int32)(unsafe.Add(a, uint32(ad)))
	aEh = *(*int32)(unsafe.Add(a, uint32(qa)+32))
	if uint32(aEh) <= 63 {
		goto qK
	}
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+4))
	if qb == 0 {
		goto dU
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(qb)+4))
	B1 = (0-B0)&7 + B0
	B2 = B1 - -64
	aEj = *(*int32)(unsafe.Add(a, uint32(qb)+8))
	if base.B2i32(uint32(aEj) < uint32(B2))|base.B2i32(uint32(B2) < uint32(B0)) != 0 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(qb)+4)) = B2
	if B1 != 0 {
		lo = B1
		goto dV
	}
dU:
	m.StepsLeft = b - 1
	aEk = Fn2611(m, qa, 64)
	a = m.M
	b = m.StepsLeft
	lo = aEk
dV:
	if lo == 0 {
		goto qL
	}
	aEl = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	WG = aEl << 2
	if WG != 0 {
		goto qM
	}
qN:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = lo
	lr = 1
av:
	if lr == 0 {
		goto ad
	}
	aEr = *(*int32)(unsafe.Add(a, uint32(l)+16))
	WL = aEr
	goto qI
dW:
	B4 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	qc = lp << 2
	qd = *(*int32)(unsafe.Add(a, uint32(ad)))
	aEn = *(*int32)(unsafe.Add(a, uint32(qd)+32))
	if uint32(aEn) < uint32(qc) {
		goto qO
	}
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+4))
	if qe == 0 {
		goto dX
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(qe)+4))
	B6 = (0-B5)&7 + B5
	B7 = B6 + qc
	aEp = *(*int32)(unsafe.Add(a, uint32(qe)+8))
	if base.B2i32(uint32(aEp) < uint32(B7))|base.B2i32(uint32(B7) < uint32(B5)) != 0 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(qe)+4)) = B7
	if B6 != 0 {
		lq = B6
		goto dY
	}
dX:
	m.StepsLeft = b - 1
	aEq = Fn2611(m, qd, qc)
	a = m.M
	b = m.StepsLeft
	lq = aEq
dY:
	if lq == 0 {
		goto qP
	}
	if B4 == 0 {
		goto dZ
	}
	if uint32(lp) < uint32(B4) {
		goto qQ
	}
	WJ = B4
qR:
	WK = WJ << 2
	if WK == 0 {
		goto dZ
	}
	base.MemoryCopy(m, lq, WF, WK)
dZ:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = lp
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = lq
	lr = 1
	goto av
qS:
	B3 = 1
	WH = 3
	WI = p9 << (uint(WH) % 32)
	lp = p9<<(uint(B3)%32) | base.B2i32(uint32(WH) < uint32(B3<<(uint(0-base.I32_clz(WI-B3))%32)-WI))
	goto dW
qJ:
	p9 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if p9 == 0 {
		lp = 1
		goto dW
	}
	if uint32(p9) <= 268435455 {
		goto qS
	}
	lr = 0
	goto av
qK:
	m.StepsLeft = b - 1
	aEi = Fn2612(m, qa, 64)
	a = m.M
	b = m.StepsLeft
	lo = aEi
	goto dV
qL:
	lr = 0
	goto av
qM:
	aEm = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	base.MemoryCopy(m, lo, aEm, WG)
	goto qN
qO:
	m.StepsLeft = b - 1
	aEo = Fn2612(m, qd, qc)
	a = m.M
	b = m.StepsLeft
	lq = aEo
	goto dY
qP:
	lr = 0
	goto av
qQ:
	WJ = lp
	goto qR
qx:
	aEt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aEu = int32(*(*uint8)(unsafe.Add(a, uint32(aEt+bS))))
	in = aEu - 48
	goto qy
qT:
	Ca = *(*int32)(unsafe.Add(a, uint32(d)+28))
	WO = int32(*(*uint8)(unsafe.Add(a, uint32(Ca+B9))))
	WP = bS + 2
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = WP
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = WO
	WQ = WO - 48
	if 9 < uint32(WQ) {
		g8 = in
		goto bB
	}
	WR = cv + 1
	WS = in
	WT = WQ
	qf = WP
qU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qg = WS*10 + WT
	if 32768 <= qg {
		goto qV
	}
	if cv != qf {
		goto qW
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Cc = WR
	Cd = qg
	goto dS
qz:
	aEv = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if uint32(aEv) <= uint32(h) {
		goto qT
	}
	aEw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aEw != 0 {
		g8 = in
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bS
	WN = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = WN
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(WN)
	Cc = cv
	Cd = in
	goto dS
qV:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = e2
	aEx = base.B2i32(e2 < cv)
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aEx)
	if !(e2 < cv) {
		Cb = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(Cb)
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = WR
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
		hh = Cb
		fa = Cb
		goto B
	}
	aEy = int32(*(*uint8)(unsafe.Add(a, uint32(e2+Ca))))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aEy
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bS
	goto dK
qW:
	WU = int32(*(*uint8)(unsafe.Add(a, uint32(qf+Ca))))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = WU
	WV = qf + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = WV
	WW = WU - 48
	if uint32(WW) < 10 {
		WS = qg
		WT = WW
		qf = WV
		goto qU
	}
	g8 = qg
	goto bB
qA:
	io = m.G0
	WY = *(*int32)(unsafe.Add(a, uint32(d)+44))
	WZ = -1
	qh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if 65535 < uint32(qh) {
		goto qX
	}
	W0 = WZ
qY:
	if qh == 2097152 {
		goto qZ
	}
	W1 = W0
q0:
	ip = WY + W1
	W2 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if qh == 2097152 {
		goto q1
	}
	aEC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	iq = cD + 1
	aED = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	ir = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ls = *(*int32)(unsafe.Add(a, uint32(d)+72))
	is = WY
	lt = qh
	qi = aED
	cU = W2
q2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if is < cD {
		goto q3
	}
	aEF = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aEF)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = iq
	W7 = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = W7
	dE = W7
	cV = iq
	dF = qi
bD:
	switch lt - 91 {
	case 0:
		goto q4
	case 1:
		goto q5
	default:
	}
	if lt == 40 {
		goto q6
	}
	e3 = cV
	es = dE
	e4 = dF
	et = cU
r:
	if es != 2097152 {
		is = e3
		lt = es
		qi = e4
		cU = et
		goto q2
	}
	dG = cD
	e5 = et
s:
	aEL = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+67)) = uint8(aEL)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = e5
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ip
	aEM = base.B2i32(ip < dG)
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aEM)
	if ip < dG {
		goto q7
	}
	aES = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aES)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dG + 1
bE:
	goto qB
qX:
	W0 = -2
	goto qY
qZ:
	W1 = WZ
	goto q0
q1:
	aEK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dG = aEK
	e5 = W2
	goto s
q3:
	if !(uint32(io) < uint32(ls)) {
		W5 = int32(*(*uint8)(unsafe.Add(a, uint32(is+ir))))
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = W5
		W6 = is + 1
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = W6
		dE = W5
		cV = W6
		dF = qi
		goto bD
	}
	if qi&1 != 0 {
		goto q8
	}
	aEE = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aEE)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cD
	W3 = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = W3
	Ce = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Ce
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Ce)
	if 65535 < uint32(lt) {
		goto q9
	}
	W4 = -1
ra:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W4 + is
	dE = W3
	cV = cD
	dF = Ce
	goto bD
q8:
	dE = lt
	cV = is
	dF = 1
	goto bD
q9:
	W4 = -2
	goto ra
q5:
	if cV < cD {
		goto rb
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	dG = cD
	e5 = cU
	goto s
q6:
	if dE != 63 {
		goto rc
	}
	if cV < cD {
		goto rd
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	dG = cD
	e5 = cU
	goto s
q4:
	if dE == 2097152 {
		dG = cD
		e5 = cU
		goto s
	}
	W8 = dE
	it = cV
	qj = dE
	qk = dF
	g9 = 0
	ql = dF
re:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if it < cD {
		goto rf
	}
	aEH = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aEH)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = iq
	Xb = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Xb
	Xc = iq
	Xd = qk
	Xe = ql
	Xf = Xb
rg:
	ha = Xf
	dY = Xc
	f4 = 2097152
	lu = Xd
	hb = Xe
d0:
	switch qj - 91 {
	case 0:
		goto rh
	case 1:
		goto ri
	case 2:
		goto rj
	default:
		iu = ha
		iv = dY
		iw = f4
		lv = g9
		lw = hb
	}
aw:
	if iw != 2097152 {
		W8 = iu
		it = iv
		qj = iw
		qk = lu
		g9 = lv
		ql = lw
		goto re
	}
	e3 = iv
	es = iu
	e4 = lu
	et = cU
	goto r
rf:
	if !(uint32(io) < uint32(ls)) {
		Cg = int32(*(*uint8)(unsafe.Add(a, uint32(it+ir))))
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = Cg
		Xa = it + 1
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = Xa
		ha = Cg
		dY = Xa
		f4 = Cg
		lu = qk
		hb = ql
		goto d0
	}
	if ql&1 != 0 {
		goto rk
	}
	aEG = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aEG)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cD
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Cf = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Cf
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Cf)
	if 65535 < uint32(qj) {
		goto rl
	}
	W9 = -1
rm:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W9 + it
	Xc = cD
	Xd = Cf
	Xe = 1
	Xf = 2097152
	goto rg
rk:
	ha = W8
	dY = it
	f4 = qj
	lu = qk
	hb = 1
	goto d0
rl:
	W9 = -2
	goto rm
rj:
	if g9 == 0 {
		goto rn
	}
	iu = ha
	iv = dY
	iw = f4
	lv = g9 - 1
	lw = hb
	goto aw
rh:
	iu = ha
	iv = dY
	iw = f4
	lv = g9 + int32(uint32(aEC)>>7)
	lw = hb
	goto aw
ri:
	if !(dY < cD) {
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
		dG = cD
		e5 = cU
		goto s
	}
	if !(uint32(io) < uint32(ls)) {
		Ch = int32(*(*uint8)(unsafe.Add(a, uint32(dY+ir))))
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = Ch
		Xk = dY + 1
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = Xk
		iu = Ch
		iv = Xk
		iw = Ch
		lv = g9
		lw = hb
		goto aw
	}
	if hb&1 != 0 {
		goto ro
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Xg = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Xg
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Xg)
	Xh = -1
	if 65535 < uint32(f4) {
		goto rp
	}
	Xi = Xh
rq:
	if f4 == 2097152 {
		goto rr
	}
	Xj = Xi
rs:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Xj + dY
	dG = cD
	e5 = cU
	goto s
ro:
	iu = ha
	iv = dY
	iw = f4
	lv = g9
	lw = 1
	goto aw
rp:
	Xi = -2
	goto rq
rr:
	Xj = Xh
	goto rs
rn:
	e3 = dY
	es = ha
	e4 = lu
	et = cU
	goto r
d1:
	e3 = Xo
	es = Xp
	e4 = dF
	et = cU + 1
	goto r
rc:
	Xo = cV
	Xp = dE
	goto d1
rt:
	Cj = int32(*(*uint8)(unsafe.Add(a, uint32(cV+ir))))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Cj
	qm = cV + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = qm
	if Cj != 60 {
		goto ru
	}
	if cD <= qm {
		goto rv
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(qm+ir))))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = lx
	Ck = cV + 2
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Ck
	if base.B2i32(lx == 33)|base.B2i32(lx == 61) != 0 {
		e3 = Ck
		es = lx
		e4 = dF
		et = cU
		goto r
	}
	Xm = Ck
	Xn = lx
rw:
	aEJ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(aEJ)
	Xo = Xm
	Xp = Xn
	goto d1
rd:
	if uint32(ls) <= uint32(io) {
		goto rt
	}
	if dF&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
		Ci = 1
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = Ci
		*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Ci)
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = cV - Ci
		dG = cD
		e5 = cU
		goto s
	}
	e3 = cV
	es = 63
	e4 = 1
	et = cU
	goto r
ru:
	e3 = qm
	es = Cj
	e4 = dF
	et = cU
	goto r
rv:
	aEI = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aEI)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = iq
	Xl = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Xl
	Xm = iq
	Xn = Xl
	goto rw
rb:
	if !(uint32(io) < uint32(ls)) {
		Xu = int32(*(*uint8)(unsafe.Add(a, uint32(cV+ir))))
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = Xu
		Xv = cV + 1
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = Xv
		e3 = Xv
		es = Xu
		e4 = dF
		et = cU
		goto r
	}
	if dF&1 != 0 {
		goto rx
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Xq = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Xq
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Xq)
	Xr = -1
	if 65535 < uint32(dE) {
		goto ry
	}
	Xs = Xr
rz:
	if dE == 2097152 {
		goto rA
	}
	Xt = Xs
rB:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Xt + cV
	dG = cD
	e5 = cU
	goto s
rx:
	e3 = cV
	es = dE
	e4 = 1
	et = cU
	goto r
ry:
	Xs = -2
	goto rz
rA:
	Xt = Xr
	goto rB
q7:
	aEN = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if !(uint32(io) < uint32(aEN)) {
		aEQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
		aER = int32(*(*uint8)(unsafe.Add(a, uint32(aEQ+ip))))
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = ip + 1
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = aER
		goto bE
	}
	aEO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aEO != 0 {
		goto bE
	}
	aEP = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aEP)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dG
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Cl = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Cl
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Cl)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ip - Cl
	goto bE
qC:
	aEV = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if !(uint32(h) < uint32(aEV)) {
		aEY = *(*int32)(unsafe.Add(a, uint32(d)+28))
		aEZ = int32(*(*uint8)(unsafe.Add(a, uint32(aEY+e2))))
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = bS
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = aEZ
		goto dK
	}
	Cm = 0
	aEW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aEW != 0 {
		hh = Cm
		fa = Cm
		goto B
	}
	Xw = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Xw
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Xw)
	aEX = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aEX)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = qn
	Xx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Xy = -1
	if 65535 < uint32(Xx) {
		goto rC
	}
	Xz = Xy
rD:
	if Xx == 2097152 {
		goto rE
	}
	XA = Xz
rF:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = XA + e2
	hh = 0
	fa = Cm
	goto B
rC:
	Xz = -2
	goto rD
rE:
	XA = Xy
	goto rF
qr:
	aE0 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if !(uint32(h) < uint32(aE0)) {
		aE3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
		aE4 = int32(*(*uint8)(unsafe.Add(a, uint32(aE3+Co))))
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = bS + 2
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = aE4
		goto bA
	}
	aE1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aE1 != 0 {
		goto bA
	}
	aE2 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aE2)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cv
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bS
	XB = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = XB
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(XB)
	goto bA
qs:
	m.StepsLeft = b - 1
	aE8 = Fn2612(m, qo, 8)
	a = m.M
	b = m.StepsLeft
	Cs = aE8
	goto qu
qv:
	XD = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if XD != l+24 {
		goto rG
	}
	qs = *(*int32)(unsafe.Add(a, uint32(ad)))
	aFd = *(*int32)(unsafe.Add(a, uint32(qs)+32))
	if uint32(aFd) <= 63 {
		goto rH
	}
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+4))
	if qt == 0 {
		goto d2
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(qt)+4))
	Cu = (0-Ct)&7 + Ct
	Cv = Cu - -64
	aFf = *(*int32)(unsafe.Add(a, uint32(qt)+8))
	if base.B2i32(uint32(aFf) < uint32(Cv))|base.B2i32(uint32(Cv) < uint32(Ct)) != 0 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(qt)+4)) = Cv
	if Cu != 0 {
		ly = Cu
		goto d3
	}
d2:
	m.StepsLeft = b - 1
	aFg = Fn2611(m, qs, 64)
	a = m.M
	b = m.StepsLeft
	ly = aFg
d3:
	if ly == 0 {
		goto rI
	}
	aFh = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	XE = aFh << 2
	if XE != 0 {
		goto rJ
	}
rK:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ly
	lB = 1
ax:
	if lB == 0 {
		goto ad
	}
	aFn = *(*int32)(unsafe.Add(a, uint32(l)+16))
	XJ = aFn
	goto qw
d4:
	Cx = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	qu = lz << 2
	qv = *(*int32)(unsafe.Add(a, uint32(ad)))
	aFj = *(*int32)(unsafe.Add(a, uint32(qv)+32))
	if uint32(aFj) < uint32(qu) {
		goto rL
	}
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+4))
	if qw == 0 {
		goto d5
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(qw)+4))
	Cz = (0-Cy)&7 + Cy
	CA = Cz + qu
	aFl = *(*int32)(unsafe.Add(a, uint32(qw)+8))
	if base.B2i32(uint32(aFl) < uint32(CA))|base.B2i32(uint32(CA) < uint32(Cy)) != 0 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(qw)+4)) = CA
	if Cz != 0 {
		lA = Cz
		goto d6
	}
d5:
	m.StepsLeft = b - 1
	aFm = Fn2611(m, qv, qu)
	a = m.M
	b = m.StepsLeft
	lA = aFm
d6:
	if lA == 0 {
		goto rM
	}
	if Cx == 0 {
		goto d7
	}
	if uint32(lz) < uint32(Cx) {
		goto rN
	}
	XH = Cx
rO:
	XI = XH << 2
	if XI == 0 {
		goto d7
	}
	base.MemoryCopy(m, lA, XD, XI)
d7:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = lz
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = lA
	lB = 1
	goto ax
rP:
	Cw = 1
	XF = 3
	XG = qr << (uint(XF) % 32)
	lz = qr<<(uint(Cw)%32) | base.B2i32(uint32(XF) < uint32(Cw<<(uint(0-base.I32_clz(XG-Cw))%32)-XG))
	goto d4
rG:
	qr = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if qr == 0 {
		lz = 1
		goto d4
	}
	if uint32(qr) <= 268435455 {
		goto rP
	}
	lB = 0
	goto ax
rH:
	m.StepsLeft = b - 1
	aFe = Fn2612(m, qs, 64)
	a = m.M
	b = m.StepsLeft
	ly = aFe
	goto d3
rI:
	lB = 0
	goto ax
rJ:
	aFi = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	base.MemoryCopy(m, ly, aFi, XE)
	goto rK
rL:
	m.StepsLeft = b - 1
	aFk = Fn2612(m, qv, qu)
	a = m.M
	b = m.StepsLeft
	lA = aFk
	goto d6
rM:
	lB = 0
	goto ax
rN:
	XH = lz
	goto rO
ql:
	aFp = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if !(uint32(h) < uint32(aFp)) {
		aFs = *(*int32)(unsafe.Add(a, uint32(d)+28))
		aFt = int32(*(*uint8)(unsafe.Add(a, uint32(aFs+CC))))
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = bS + 2
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = aFt
		goto bz
	}
	aFq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aFq != 0 {
		goto bz
	}
	aFr = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aFr)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cv
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bS
	XK = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = XK
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(XK)
	goto bz
qm:
	m.StepsLeft = b - 1
	aFx = Fn2612(m, qx, 8)
	a = m.M
	b = m.StepsLeft
	CG = aFx
	goto qo
qp:
	XM = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if XM != l+24 {
		goto rQ
	}
	qB = *(*int32)(unsafe.Add(a, uint32(ad)))
	aFC = *(*int32)(unsafe.Add(a, uint32(qB)+32))
	if uint32(aFC) <= 63 {
		goto rR
	}
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+4))
	if qC == 0 {
		goto d8
	}
	CH = *(*int32)(unsafe.Add(a, uint32(qC)+4))
	CI = (0-CH)&7 + CH
	CJ = CI - -64
	aFE = *(*int32)(unsafe.Add(a, uint32(qC)+8))
	if base.B2i32(uint32(aFE) < uint32(CJ))|base.B2i32(uint32(CJ) < uint32(CH)) != 0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(qC)+4)) = CJ
	if CI != 0 {
		lC = CI
		goto d9
	}
d8:
	m.StepsLeft = b - 1
	aFF = Fn2611(m, qB, 64)
	a = m.M
	b = m.StepsLeft
	lC = aFF
d9:
	if lC == 0 {
		goto rS
	}
	aFG = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	XN = aFG << 2
	if XN != 0 {
		goto rT
	}
rU:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = lC
	lF = 1
ay:
	if lF == 0 {
		goto ad
	}
	aFM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	XS = aFM
	goto qq
ea:
	CL = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	qD = lD << 2
	qE = *(*int32)(unsafe.Add(a, uint32(ad)))
	aFI = *(*int32)(unsafe.Add(a, uint32(qE)+32))
	if uint32(aFI) < uint32(qD) {
		goto rV
	}
	qF = *(*int32)(unsafe.Add(a, uint32(qE)+4))
	if qF == 0 {
		goto eb
	}
	CM = *(*int32)(unsafe.Add(a, uint32(qF)+4))
	CN = (0-CM)&7 + CM
	CO = CN + qD
	aFK = *(*int32)(unsafe.Add(a, uint32(qF)+8))
	if base.B2i32(uint32(aFK) < uint32(CO))|base.B2i32(uint32(CO) < uint32(CM)) != 0 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(qF)+4)) = CO
	if CN != 0 {
		lE = CN
		goto ec
	}
eb:
	m.StepsLeft = b - 1
	aFL = Fn2611(m, qE, qD)
	a = m.M
	b = m.StepsLeft
	lE = aFL
ec:
	if lE == 0 {
		goto rW
	}
	if CL == 0 {
		goto ed
	}
	if uint32(lD) < uint32(CL) {
		goto rX
	}
	XQ = CL
rY:
	XR = XQ << 2
	if XR == 0 {
		goto ed
	}
	base.MemoryCopy(m, lE, XM, XR)
ed:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = lD
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = lE
	lF = 1
	goto ay
rZ:
	CK = 1
	XO = 3
	XP = qA << (uint(XO) % 32)
	lD = qA<<(uint(CK)%32) | base.B2i32(uint32(XO) < uint32(CK<<(uint(0-base.I32_clz(XP-CK))%32)-XP))
	goto ea
rQ:
	qA = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if qA == 0 {
		lD = 1
		goto ea
	}
	if uint32(qA) <= 268435455 {
		goto rZ
	}
	lF = 0
	goto ay
rR:
	m.StepsLeft = b - 1
	aFD = Fn2612(m, qB, 64)
	a = m.M
	b = m.StepsLeft
	lC = aFD
	goto d9
rS:
	lF = 0
	goto ay
rT:
	aFH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	base.MemoryCopy(m, lC, aFH, XN)
	goto rU
rV:
	m.StepsLeft = b - 1
	aFJ = Fn2612(m, qE, qD)
	a = m.M
	b = m.StepsLeft
	lE = aFJ
	goto ec
rW:
	lF = 0
	goto ay
rX:
	XQ = lD
	goto rY
p8:
	aFO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aFP = int32(*(*uint8)(unsafe.Add(a, uint32(aFO+bS))))
	CQ = aFP
	goto p9
qd:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qa:
	m.StepsLeft = b - 1
	aFR = Fn2612(m, qG, 12)
	a = m.M
	b = m.StepsLeft
	CU = aFR
	goto qc
qe:
	m.StepsLeft = b - 1
	aFV = Fn4037(m, aFU, CV)
	a = m.M
	b = m.StepsLeft
	XV = aFV
	goto qf
qg:
	XY = 0
	aFX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	if aFX&1 == XY {
		XZ = XY
		goto qi
	}
	goto qh
qj:
	X0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qI = *(*int32)(unsafe.Add(a, uint32(X0)))
	aF0 = *(*int32)(unsafe.Add(a, uint32(qI)+32))
	if uint32(aF0) <= 15 {
		goto r0
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+4))
	if qJ == 0 {
		goto ee
	}
	CX = *(*int32)(unsafe.Add(a, uint32(qJ)+4))
	CY = (0-CX)&7 + CX
	CZ = CY + 16
	aF2 = *(*int32)(unsafe.Add(a, uint32(qJ)+8))
	if base.B2i32(uint32(aF2) < uint32(CZ))|base.B2i32(uint32(CZ) < uint32(CX)) != 0 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(qJ)+4)) = CZ
	if CY != 0 {
		e6 = CY
		goto r1
	}
ee:
	m.StepsLeft = b - 1
	aF3 = Fn2611(m, qI, 16)
	a = m.M
	b = m.StepsLeft
	C0 = aF3
r2:
	if C0 == 0 {
		goto l
	}
	e6 = C0
r1:
	qK = 0
	*(*int32)(unsafe.Add(a, uint32(e6)+12)) = qK
	*(*uint16)(unsafe.Add(a, uint32(e6)+8)) = uint16(qK)
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(e6))) = 25409020
	aF4 = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	if aF4 == qK {
		goto r3
	}
	C4 = qK
r4:
	if C4&21 != 4 {
		goto ef
	}
	X6 = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	if 0 < X6 {
		goto r5
	}
r6:
	*(*int32)(unsafe.Add(a, uint32(e6)+12)) = C4 | 16
ef:
	m.StepsLeft = b - 1
	Fn4277(m, l, e6)
	a = m.M
	b = m.StepsLeft
	aGb = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bh = o
	bi = p
	bj = q
	bV = l
	f = d
	ak = h
	cN = aGb
	bk = r
	cw = ag
	bl = s
	bm = t
	bn = u
	bo = v
	bp = w
	bq = x
	br = y
	bs = z
	bt = A
	bu = B
	bv = C
	bw = D
	bx = E
	by = F
	goto e
r0:
	m.StepsLeft = b - 1
	aF1 = Fn2612(m, qI, 16)
	a = m.M
	b = m.StepsLeft
	C0 = aF1
	goto r2
r3:
	X1 = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if 0 < X1 {
		goto r7
	}
	X2 = 1
	X3 = X1<<(uint(X2)%32) | X2
	m.StepsLeft = b - 1
	C1 = Fn4037(m, X0, X3)
	a = m.M
	b = m.StepsLeft
	C2 = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	if 0 < C2 {
		goto r8
	}
	C3 = C2
r9:
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = X3
	*(*int32)(unsafe.Add(a, uint32(cE))) = C1
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = C3 + 1
	*(*int64)(unsafe.Add(a, uint32(C1+C3<<3))) = 4785070309113856
sa:
	aF8 = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	X5 = aF8 ^ 1
	*(*int32)(unsafe.Add(a, uint32(e6)+12)) = X5
	C4 = X5
	goto r4
r7:
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = 1
	aF5 = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int64)(unsafe.Add(a, uint32(aF5))) = 4785070309113856
	goto sa
r8:
	X4 = C2 << 3
	if X4 != 0 {
		goto sb
	}
sc:
	aF7 = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	C3 = aF7
	goto r9
sb:
	aF6 = *(*int32)(unsafe.Add(a, uint32(cE)))
	base.MemoryCopy(m, C1, aF6, X4)
	goto sc
r5:
	aF9 = *(*int32)(unsafe.Add(a, uint32(cE)))
	X7 = X6
	C5 = aF9
sd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aGa = *(*int32)(unsafe.Add(a, uint32(C5)))
	if uint32(aGa) < 65536 {
		goto ef
	}
	X8 = X7 - 1
	if X8 != 0 {
		X7 = X8
		C5 = C5 + 8
		goto sd
	}
	goto r6
qk:
	aGe = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if !(uint32(h) < uint32(aGe)) {
		aGg = *(*int32)(unsafe.Add(a, uint32(d)+28))
		aGh = int32(*(*uint8)(unsafe.Add(a, uint32(aGg+qL))))
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = X9 + 2
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = aGh
		goto dP
	}
	Ya = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Ya
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Ya)
	aGf = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aGf)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = C6
	Yb = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Yc = -1
	if 65535 < uint32(Yb) {
		goto se
	}
	Yd = Yc
sf:
	if Yb == 2097152 {
		goto sg
	}
	Ye = Yd
sh:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Ye + qL
	goto dP
se:
	Yd = -2
	goto sf
sg:
	Ye = Yc
	goto sh
pT:
	aGl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aGm = int32(*(*uint8)(unsafe.Add(a, uint32(aGl+bS))))
	C7 = aGm
	goto pU
pY:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
pV:
	m.StepsLeft = b - 1
	aGo = Fn2612(m, qM, 12)
	a = m.M
	b = m.StepsLeft
	Db = aGo
	goto pX
pZ:
	m.StepsLeft = b - 1
	aGs = Fn4037(m, aGr, Dc)
	a = m.M
	b = m.StepsLeft
	Yg = aGs
	goto p0
p1:
	Yi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qP = *(*int32)(unsafe.Add(a, uint32(Yi)))
	aGt = *(*int32)(unsafe.Add(a, uint32(qP)+32))
	if uint32(aGt) <= 15 {
		goto si
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)+4))
	if qQ == 0 {
		goto eg
	}
	De = *(*int32)(unsafe.Add(a, uint32(qQ)+4))
	Df = (0-De)&7 + De
	Dg = Df + 16
	aGv = *(*int32)(unsafe.Add(a, uint32(qQ)+8))
	if base.B2i32(uint32(aGv) < uint32(Dg))|base.B2i32(uint32(Dg) < uint32(De)) != 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(qQ)+4)) = Dg
	if Df != 0 {
		f5 = Df
		goto sj
	}
eg:
	m.StepsLeft = b - 1
	aGw = Fn2611(m, qP, 16)
	a = m.M
	b = m.StepsLeft
	Dh = aGw
sk:
	if Dh == 0 {
		goto l
	}
	f5 = Dh
sj:
	*(*int32)(unsafe.Add(a, uint32(f5))) = f5 + 4
	Yj = 0
	*(*int32)(unsafe.Add(a, uint32(f5)+12)) = Yj
	*(*int32)(unsafe.Add(a, uint32(f5)+8)) = Yi
	*(*int32)(unsafe.Add(a, uint32(f5)+4)) = Yj
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f5
	aGx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	Yk = f5
	Di = aGx
	goto p2
si:
	m.StepsLeft = b - 1
	aGu = Fn2612(m, qP, 16)
	a = m.M
	b = m.StepsLeft
	Dh = aGu
	goto sk
p3:
	aGz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	if aGz&1 == 0 {
		Yl = qO
		goto p5
	}
	goto p4
p6:
	Dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Ym < 0 {
		goto sl
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Dj
	qR = *(*int32)(unsafe.Add(a, uint32(Dj)))
	aGE = *(*int32)(unsafe.Add(a, uint32(qR)+32))
	if uint32(aGE) <= 15 {
		goto sm
	}
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+4))
	if qS == 0 {
		goto eh
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(qS)+4))
	Dl = (0-Dk)&7 + Dk
	Dm = Dl + 16
	aGG = *(*int32)(unsafe.Add(a, uint32(qS)+8))
	if base.B2i32(uint32(aGG) < uint32(Dm))|base.B2i32(uint32(Dm) < uint32(Dk)) != 0 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(qS)+4)) = Dm
	if Dl != 0 {
		Yn = Dl
		goto ei
	}
eh:
	m.StepsLeft = b - 1
	aGH = Fn2611(m, qR, 16)
	a = m.M
	b = m.StepsLeft
	Dn = aGH
sn:
	if Dn != 0 {
		Yn = Dn
		goto ei
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sl:
	m.StepsLeft = b - 1
	aGC = Fn4279(m, Dj, h+236, h+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4280(m, l, aGC)
	a = m.M
	b = m.StepsLeft
	aGD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bh = o
	bi = p
	bj = q
	bV = l
	f = d
	ak = h
	cN = aGD
	bk = r
	cw = ag
	bl = s
	bm = t
	bn = u
	bo = v
	bp = w
	bq = x
	br = y
	bs = z
	bt = A
	bu = B
	bv = C
	bw = D
	bx = E
	by = F
	goto e
so:
	m.StepsLeft = b - 1
	Fn4280(m, l, aGK)
	a = m.M
	b = m.StepsLeft
	aGL = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bh = o
	bi = p
	bj = q
	bV = l
	f = d
	ak = h
	cN = aGL
	bk = r
	cw = ag
	bl = s
	bm = t
	bn = u
	bo = v
	bp = w
	bq = x
	br = y
	bs = z
	bt = A
	bu = B
	bv = C
	bw = D
	bx = E
	by = F
	goto e
ei:
	aGI = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aGJ = *(*int32)(unsafe.Add(a, uint32(h+236)))
	m.StepsLeft = b - 1
	aGK = Fn4155(m, Yn, aGI, aGJ, 0)
	a = m.M
	b = m.StepsLeft
	goto so
sm:
	m.StepsLeft = b - 1
	aGF = Fn2612(m, qR, 16)
	a = m.M
	b = m.StepsLeft
	Dn = aGF
	goto sn
p7:
	aGN = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if !(uint32(h) < uint32(aGN)) {
		aGP = *(*int32)(unsafe.Add(a, uint32(d)+28))
		aGQ = int32(*(*uint8)(unsafe.Add(a, uint32(aGP+qT))))
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = Yo + 2
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = aGQ
		goto dN
	}
	Yp = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Yp
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Yp)
	aGO = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aGO)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Do
	Yq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Yr = -1
	if 65535 < uint32(Yq) {
		goto sp
	}
	Ys = Yr
sq:
	if Yq == 2097152 {
		goto sr
	}
	Yt = Ys
ss:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Yt + qT
	goto dN
sp:
	Ys = -2
	goto sq
sr:
	Yt = Yr
	goto ss
pG:
	Yw = -2
	goto pH
pI:
	Yx = Yv
	goto pJ
pK:
	aG3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dJ = aG3
	e9 = Yy
	goto q
pM:
	if !(uint32(ix) < uint32(lG)) {
		YB = int32(*(*uint8)(unsafe.Add(a, uint32(iB+iA))))
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = YB
		YC = iB + 1
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = YC
		dH = YB
		cX = YC
		dI = qV
		goto bx
	}
	if qV&1 != 0 {
		goto st
	}
	aGX = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aGX)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cF
	Yz = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Yz
	Dq = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Dq
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Dq)
	if 65535 < uint32(lH) {
		goto su
	}
	YA = -1
sv:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = YA + iB
	dH = Yz
	cX = cF
	dI = Dq
	goto bx
st:
	dH = lH
	cX = iB
	dI = 1
	goto bx
su:
	YA = -2
	goto sv
pO:
	if cX < cF {
		goto sw
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	dJ = cF
	e9 = cW
	goto q
pP:
	if dH != 63 {
		goto sx
	}
	if cX < cF {
		goto sy
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	dJ = cF
	e9 = cW
	goto q
pN:
	if dH == 2097152 {
		dJ = cF
		e9 = cW
		goto q
	}
	YE = dH
	iC = cX
	qW = dH
	qX = dI
	hd = 0
	qY = dI
sz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iC < cF {
		goto sA
	}
	aG0 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aG0)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = iz
	YH = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = YH
	YI = iz
	YJ = qX
	YK = qY
	YL = YH
sB:
	he = YL
	dZ = YI
	f6 = 2097152
	lI = YJ
	hf = YK
ej:
	switch qW - 91 {
	case 0:
		goto sC
	case 1:
		goto sD
	case 2:
		goto sE
	default:
		iD = he
		iE = dZ
		iF = f6
		lJ = hd
		lK = hf
	}
az:
	if iF != 2097152 {
		YE = iD
		iC = iE
		qW = iF
		qX = lI
		hd = lJ
		qY = lK
		goto sz
	}
	e7 = iE
	eu = iD
	e8 = lI
	ev = cW
	goto p
sA:
	if !(uint32(ix) < uint32(lG)) {
		Ds = int32(*(*uint8)(unsafe.Add(a, uint32(iC+iA))))
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = Ds
		YG = iC + 1
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = YG
		he = Ds
		dZ = YG
		f6 = Ds
		lI = qX
		hf = qY
		goto ej
	}
	if qY&1 != 0 {
		goto sF
	}
	aGZ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aGZ)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cF
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Dr = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Dr
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Dr)
	if 65535 < uint32(qW) {
		goto sG
	}
	YF = -1
sH:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = YF + iC
	YI = cF
	YJ = Dr
	YK = 1
	YL = 2097152
	goto sB
sF:
	he = YE
	dZ = iC
	f6 = qW
	lI = qX
	hf = 1
	goto ej
sG:
	YF = -2
	goto sH
sE:
	if hd == 0 {
		goto sI
	}
	iD = he
	iE = dZ
	iF = f6
	lJ = hd - 1
	lK = hf
	goto az
sC:
	iD = he
	iE = dZ
	iF = f6
	lJ = hd + int32(uint32(aGV)>>7)
	lK = hf
	goto az
sD:
	if !(dZ < cF) {
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
		dJ = cF
		e9 = cW
		goto q
	}
	if !(uint32(ix) < uint32(lG)) {
		Dt = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+iA))))
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = Dt
		YQ = dZ + 1
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = YQ
		iD = Dt
		iE = YQ
		iF = Dt
		lJ = hd
		lK = hf
		goto az
	}
	if hf&1 != 0 {
		goto sJ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	YM = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = YM
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(YM)
	YN = -1
	if 65535 < uint32(f6) {
		goto sK
	}
	YO = YN
sL:
	if f6 == 2097152 {
		goto sM
	}
	YP = YO
sN:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = YP + dZ
	dJ = cF
	e9 = cW
	goto q
sJ:
	iD = he
	iE = dZ
	iF = f6
	lJ = hd
	lK = 1
	goto az
sK:
	YO = -2
	goto sL
sM:
	YP = YN
	goto sN
sI:
	e7 = dZ
	eu = he
	e8 = lI
	ev = cW
	goto p
ek:
	e7 = YU
	eu = YV
	e8 = dI
	ev = cW + 1
	goto p
sx:
	YU = cX
	YV = dH
	goto ek
sO:
	Dv = int32(*(*uint8)(unsafe.Add(a, uint32(cX+iA))))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Dv
	qZ = cX + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = qZ
	if Dv != 60 {
		goto sP
	}
	if cF <= qZ {
		goto sQ
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(qZ+iA))))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = lL
	Dw = cX + 2
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Dw
	if base.B2i32(lL == 33)|base.B2i32(lL == 61) != 0 {
		e7 = Dw
		eu = lL
		e8 = dI
		ev = cW
		goto p
	}
	YS = Dw
	YT = lL
sR:
	aG2 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(aG2)
	YU = YS
	YV = YT
	goto ek
sy:
	if uint32(lG) <= uint32(ix) {
		goto sO
	}
	if dI&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
		Du = 1
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = Du
		*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Du)
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = cX - Du
		dJ = cF
		e9 = cW
		goto q
	}
	e7 = cX
	eu = 63
	e8 = 1
	ev = cW
	goto p
sP:
	e7 = qZ
	eu = Dv
	e8 = dI
	ev = cW
	goto p
sQ:
	aG1 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aG1)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = iz
	YR = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = YR
	YS = iz
	YT = YR
	goto sR
sw:
	if !(uint32(ix) < uint32(lG)) {
		Y0 = int32(*(*uint8)(unsafe.Add(a, uint32(cX+iA))))
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = Y0
		Y1 = cX + 1
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = Y1
		e7 = Y1
		eu = Y0
		e8 = dI
		ev = cW
		goto p
	}
	if dI&1 != 0 {
		goto sS
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	YW = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = YW
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(YW)
	YX = -1
	if 65535 < uint32(dH) {
		goto sT
	}
	YY = YX
sU:
	if dH == 2097152 {
		goto sV
	}
	YZ = YY
sW:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = YZ + cX
	dJ = cF
	e9 = cW
	goto q
sS:
	e7 = cX
	eu = dH
	e8 = 1
	ev = cW
	goto p
sT:
	YY = -2
	goto sU
sV:
	YZ = YX
	goto sW
pQ:
	aG6 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if !(uint32(ix) < uint32(aG6)) {
		aG9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
		aHa = int32(*(*uint8)(unsafe.Add(a, uint32(aG9+iy))))
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = iy + 1
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = aHa
		goto by
	}
	aG7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aG7 != 0 {
		goto by
	}
	aG8 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aG8)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dJ
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Dx = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Dx
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Dx)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = iy - Dx
	goto by
el:
	m.StepsLeft = b - 1
	q2 = Fn4229(m, d)
	a = m.M
	b = m.StepsLeft
	if q2 == 0 {
		goto Q
	}
	DA = ag
sX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DB = *(*int32)(unsafe.Add(a, uint32(DA+184)))
	if DB == 0 {
		goto em
	}
	aHl = *(*int32)(unsafe.Add(a, uint32(DB)+4))
	Zd = *(*int32)(unsafe.Add(a, uint32(DB)))
	DC = aHl - Zd
	aHm = *(*int32)(unsafe.Add(a, uint32(q2)+4))
	Ze = *(*int32)(unsafe.Add(a, uint32(q2)))
	if DC != aHm-Ze {
		goto em
	}
	DD = 0
	if DC == DD {
		DH = DD
		goto en
	}
	DE = Zd
	DF = Ze
	Zf = DC
sY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Zg = int32(*(*uint8)(unsafe.Add(a, uint32(DE))))
	Zh = int32(*(*uint8)(unsafe.Add(a, uint32(DF))))
	if Zg == Zh {
		goto sZ
	}
	DH = Zg - Zh
en:
	if DH == 0 {
		goto pF
	}
em:
	Zj = *(*int32)(unsafe.Add(a, uint32(DA)))
	if Zj != 0 {
		DA = Zj
		goto sX
	}
	Zk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Zk
	Zl = h + 16
	q3 = *(*int32)(unsafe.Add(a, uint32(Zk)))
	aHn = *(*int32)(unsafe.Add(a, uint32(q3)+32))
	if uint32(aHn) <= 19 {
		goto s0
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+4))
	if q4 == 0 {
		goto eo
	}
	DI = *(*int32)(unsafe.Add(a, uint32(q4)+4))
	DJ = (0-DI)&7 + DI
	DK = DJ + 20
	aHp = *(*int32)(unsafe.Add(a, uint32(q4)+8))
	if base.B2i32(uint32(aHp) < uint32(DK))|base.B2i32(uint32(DK) < uint32(DI)) != 0 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(q4)+4)) = DK
	if DJ != 0 {
		ew = DJ
		goto s1
	}
eo:
	m.StepsLeft = b - 1
	aHq = Fn2611(m, q3, 20)
	a = m.M
	b = m.StepsLeft
	DL = aHq
s2:
	if DL == 0 {
		goto s3
	}
	ew = DL
s1:
	aHr = *(*int32)(unsafe.Add(a, uint32(Zl)))
	*(*int32)(unsafe.Add(a, uint32(ew)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ew)+4)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(ew))) = 25410332
	q5 = *(*int32)(unsafe.Add(a, uint32(aHr)))
	aHs = *(*int32)(unsafe.Add(a, uint32(q5)+32))
	if uint32(aHs) <= 3 {
		goto s4
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+4))
	if q6 == 0 {
		goto ep
	}
	DM = *(*int32)(unsafe.Add(a, uint32(q6)+4))
	DN = (0-DM)&7 + DM
	DO = DN + 4
	aHu = *(*int32)(unsafe.Add(a, uint32(q6)+8))
	if base.B2i32(uint32(aHu) < uint32(DO))|base.B2i32(uint32(DO) < uint32(DM)) != 0 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(q6)+4)) = DO
	if DN != 0 {
		Zm = DN
		goto s5
	}
ep:
	m.StepsLeft = b - 1
	aHv = Fn2611(m, q5, 4)
	a = m.M
	b = m.StepsLeft
	DP = aHv
s6:
	if DP == 0 {
		goto s7
	}
	Zm = DP
s5:
	*(*int32)(unsafe.Add(a, uint32(ew)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = Zm
	*(*int32)(unsafe.Add(a, uint32(ew)+16)) = q2
	m.StepsLeft = b - 1
	Fn4282(m, l, ew)
	a = m.M
	b = m.StepsLeft
	Zn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if Zn == 0 {
		goto s8
	}
	d0 = Zn
s9:
	DW = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	Zq = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if DW < Zq {
		goto ta
	}
	aHD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Zr = 1
	Zs = Zq<<(uint(Zr)%32) | Zr
	m.StepsLeft = b - 1
	DX = Fn11164(m, aHD, Zs, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	DY = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	if 0 < DY {
		goto tb
	}
	DZ = DY
tc:
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = Zs
	*(*int32)(unsafe.Add(a, uint32(d0))) = DX
	*(*int32)(unsafe.Add(a, uint32(d0)+8)) = DZ + 1
	*(*int32)(unsafe.Add(a, uint32(DX+DZ<<2))) = ew
	goto Q
td:
	aHk = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aHk)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = iG + 1
	goto el
pR:
	aHg = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if uint32(aHg) <= uint32(h) {
		goto te
	}
	Y6 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y6
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Y6)
	aHi = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aHi)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = iG
	Y7 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Y8 = -1
	if 65535 < uint32(Y7) {
		goto tf
	}
	Y9 = Y8
tg:
	if Y7 == 2097152 {
		goto th
	}
	Za = Y9
ti:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Za + q0
	goto Q
te:
	Y4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Y5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y4+q0))))
	q1 = Dz + 2
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = q1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Y5
	if Y5 != 60 {
		Zb = q1
		goto pS
	}
	if iG <= q1 {
		goto td
	}
	aHh = int32(*(*uint8)(unsafe.Add(a, uint32(Y4+q1))))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aHh
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Dz + 3
	goto el
tf:
	Y9 = -2
	goto tg
th:
	Za = Y8
	goto ti
sZ:
	DG = 1
	Zi = Zf - DG
	if Zi != 0 {
		DE = DE + DG
		DF = DF + DG
		Zf = Zi
		goto sY
	}
	DH = DD
	goto en
s7:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s3:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s0:
	m.StepsLeft = b - 1
	aHo = Fn2612(m, q3, 20)
	a = m.M
	b = m.StepsLeft
	DL = aHo
	goto s2
s4:
	m.StepsLeft = b - 1
	aHt = Fn2612(m, q5, 4)
	a = m.M
	b = m.StepsLeft
	DP = aHt
	goto s6
s8:
	Zo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+236)) = Zo
	q7 = *(*int32)(unsafe.Add(a, uint32(Zo)))
	aHw = *(*int32)(unsafe.Add(a, uint32(q7)+32))
	if uint32(aHw) <= 11 {
		goto tj
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+4))
	if q8 == 0 {
		goto eq
	}
	DQ = *(*int32)(unsafe.Add(a, uint32(q8)+4))
	DR = (0-DQ)&7 + DQ
	DS = DR + 12
	aHy = *(*int32)(unsafe.Add(a, uint32(q8)+8))
	if base.B2i32(uint32(aHy) < uint32(DS))|base.B2i32(uint32(DS) < uint32(DQ)) != 0 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(q8)+4)) = DS
	if DR != 0 {
		hg = DR
		goto tk
	}
eq:
	m.StepsLeft = b - 1
	aHz = Fn2611(m, q7, 12)
	a = m.M
	b = m.StepsLeft
	DT = aHz
tl:
	if DT == 0 {
		goto tm
	}
	hg = DT
tk:
	aHA = *(*int32)(unsafe.Add(a, uint32(h+236)))
	DU = *(*int32)(unsafe.Add(a, uint32(Zl)))
	DV = 0
	*(*int32)(unsafe.Add(a, uint32(hg)+8)) = DV
	*(*int32)(unsafe.Add(a, uint32(hg)+4)) = DU
	*(*int32)(unsafe.Add(a, uint32(hg))) = DV
	if DV < DU {
		goto tn
	}
	Zp = 0
to:
	*(*int32)(unsafe.Add(a, uint32(hg))) = Zp
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = hg
	d0 = hg
	goto s9
tm:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
tj:
	m.StepsLeft = b - 1
	aHx = Fn2612(m, q7, 12)
	a = m.M
	b = m.StepsLeft
	DT = aHx
	goto tl
tn:
	m.StepsLeft = b - 1
	aHB = Fn3989(m, aHA, DU)
	a = m.M
	b = m.StepsLeft
	Zp = aHB
	goto to
ta:
	*(*int32)(unsafe.Add(a, uint32(d0)+8)) = DW + 1
	aHC = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(aHC+DW<<2))) = ew
	goto Q
tb:
	Zt = DY << 2
	if Zt != 0 {
		goto tp
	}
tq:
	aHF = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	DZ = aHF
	goto tc
tp:
	aHE = *(*int32)(unsafe.Add(a, uint32(d0)))
	base.MemoryCopy(m, DX, aHE, Zt)
	goto tq
py:
	q9 = ag
tr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aHN = *(*int32)(unsafe.Add(a, uint32(q9+172)))
	if aHN == 1 {
		goto ts
	}
tt:
	Zw = *(*int32)(unsafe.Add(a, uint32(q9)))
	if Zw != 0 {
		q9 = Zw
		goto tr
	}
tu:
	aHO = m.G0
	iH = aHO - 16
	m.G0 = iH
	aHP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+67)))
	if aHP != 0 {
		goto tv
	}
	Zx = 48
tw:
	D0 = *(*int32)(unsafe.Add(a, uint32(d+Zx)))
	*(*int32)(unsafe.Add(a, uint32(iH)+12)) = D0
	Zy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if Zy == 0 {
		goto tx
	}
	lM = Zy
ty:
	ZB = *(*int32)(unsafe.Add(a, uint32(lM)+8))
	if ZB < D0 {
		goto tz
	}
	ZI = lM
tA:
	aHZ = *(*int32)(unsafe.Add(a, uint32(ZI)))
	ZJ = *(*int32)(unsafe.Add(a, uint32(aHZ+fa<<2-4)))
	m.G0 = iH + 16
	D9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rd = *(*int32)(unsafe.Add(a, uint32(D9)))
	aH0 = *(*int32)(unsafe.Add(a, uint32(rd)+32))
	if uint32(aH0) <= 19 {
		goto tB
	}
	re = *(*int32)(unsafe.Add(a, uint32(rd)+4))
	if re == 0 {
		goto er
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(re)+4))
	Eb = (0-Ea)&7 + Ea
	Ec = Eb + 20
	aH2 = *(*int32)(unsafe.Add(a, uint32(re)+8))
	if base.B2i32(uint32(aH2) < uint32(Ec))|base.B2i32(uint32(Ec) < uint32(Ea)) != 0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(re)+4)) = Ec
	if Eb != 0 {
		c1 = Eb
		goto tC
	}
er:
	m.StepsLeft = b - 1
	aH3 = Fn2611(m, rd, 20)
	a = m.M
	b = m.StepsLeft
	Ed = aH3
tD:
	if Ed == 0 {
		goto l
	}
	c1 = Ed
tC:
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c1)+4)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c1))) = 25410332
	rf = *(*int32)(unsafe.Add(a, uint32(D9)))
	aH4 = *(*int32)(unsafe.Add(a, uint32(rf)+32))
	if uint32(aH4) <= 3 {
		goto tE
	}
	rg = *(*int32)(unsafe.Add(a, uint32(rf)+4))
	if rg == 0 {
		goto es
	}
	Ee = *(*int32)(unsafe.Add(a, uint32(rg)+4))
	Ef = (0-Ee)&7 + Ee
	Eg = Ef + 4
	aH6 = *(*int32)(unsafe.Add(a, uint32(rg)+8))
	if base.B2i32(uint32(aH6) < uint32(Eg))|base.B2i32(uint32(Eg) < uint32(Ee)) != 0 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(rg)+4)) = Eg
	if Ef != 0 {
		Ei = Ef
		goto tF
	}
es:
	m.StepsLeft = b - 1
	aH7 = Fn2611(m, rf, 4)
	a = m.M
	b = m.StepsLeft
	Eh = aH7
tG:
	if Eh == 0 {
		goto tH
	}
	Ei = Eh
tF:
	*(*int32)(unsafe.Add(a, uint32(c1)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = Ei
	Ej = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	ZK = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if Ej < ZK {
		goto tI
	}
	ZL = 1
	ZM = ZK<<(uint(ZL)%32) | ZL
	m.StepsLeft = b - 1
	Ek = Fn3989(m, D9, ZM)
	a = m.M
	b = m.StepsLeft
	El = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	if 0 < El {
		goto tJ
	}
	Em = El
tK:
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = ZM
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = Ek
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = Em + 1
	*(*int32)(unsafe.Add(a, uint32(Ek+Em<<2))) = ZJ
tL:
	m.StepsLeft = b - 1
	Fn4282(m, l, c1)
	a = m.M
	b = m.StepsLeft
	aIa = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bh = o
	bi = p
	bj = q
	bV = l
	f = d
	ak = h
	cN = aIa
	bk = r
	cw = ag
	bl = s
	bm = t
	bn = u
	bo = v
	bp = w
	bq = x
	br = y
	bs = z
	bt = A
	bu = B
	bv = C
	bw = D
	bx = E
	by = F
	goto e
ts:
	Zv = *(*int32)(unsafe.Add(a, uint32(q9+180)))
	if fa == Zv {
		goto ps
	}
	if Zv < fa {
		goto tu
	}
	goto tt
tv:
	Zx = 52
	goto tw
tx:
	Zz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(iH)+8)) = Zz
	m.StepsLeft = b - 1
	ZA = Fn3988(m, Zz, iH+12, iH+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ZA
	lM = ZA
	goto ty
tM:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
tz:
	iI = lM
	iJ = lM + 8
	ZC = ZB
tN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aHQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ra = *(*int32)(unsafe.Add(a, uint32(aHQ)))
	aHR = *(*int32)(unsafe.Add(a, uint32(ra)+32))
	if uint32(aHR) <= 27 {
		goto tO
	}
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+4))
	if rb == 0 {
		goto et
	}
	D1 = *(*int32)(unsafe.Add(a, uint32(rb)+4))
	D2 = (0-D1)&7 + D1
	D3 = D2 + 28
	aHT = *(*int32)(unsafe.Add(a, uint32(rb)+8))
	if base.B2i32(uint32(aHT) < uint32(D3))|base.B2i32(uint32(D3) < uint32(D1)) != 0 {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(rb)+4)) = D3
	if D2 != 0 {
		f7 = D2
		goto tP
	}
et:
	m.StepsLeft = b - 1
	aHU = Fn2611(m, ra, 28)
	a = m.M
	b = m.StepsLeft
	D4 = aHU
tQ:
	if D4 == 0 {
		goto tM
	}
	f7 = D4
tP:
	aA5 = 0
	*(*int64)(unsafe.Add(a, uint32(f7)+12)) = aA5
	*(*int32)(unsafe.Add(a, uint32(f7)+8)) = ZC + 1
	*(*int32)(unsafe.Add(a, uint32(f7)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f7))) = 25409840
	*(*int64)(unsafe.Add(a, uint32(f7)+17)) = aA5
	D5 = *(*int32)(unsafe.Add(a, uint32(iJ)))
	ZD = *(*int32)(unsafe.Add(a, uint32(iI)+4))
	if D5 < ZD {
		goto tR
	}
	aHW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ZE = 1
	ZF = ZD<<(uint(ZE)%32) | ZE
	m.StepsLeft = b - 1
	D6 = Fn3989(m, aHW, ZF)
	a = m.M
	b = m.StepsLeft
	D7 = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 0 < D7 {
		goto tS
	}
	D8 = D7
tT:
	*(*int32)(unsafe.Add(a, uint32(iI)+4)) = ZF
	*(*int32)(unsafe.Add(a, uint32(iI))) = D6
	*(*int32)(unsafe.Add(a, uint32(iJ))) = D8 + 1
	*(*int32)(unsafe.Add(a, uint32(D6+D8<<2))) = f7
tU:
	rc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ZH = *(*int32)(unsafe.Add(a, uint32(rc)+8))
	if ZH < D0 {
		iI = rc
		iJ = rc + 8
		ZC = ZH
		goto tN
	}
	ZI = rc
	goto tA
tO:
	m.StepsLeft = b - 1
	aHS = Fn2612(m, ra, 28)
	a = m.M
	b = m.StepsLeft
	D4 = aHS
	goto tQ
tR:
	*(*int32)(unsafe.Add(a, uint32(iJ))) = D5 + 1
	aHV = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(aHV+D5<<2))) = f7
	goto tU
tS:
	ZG = D7 << 2
	if ZG != 0 {
		goto tV
	}
tW:
	aHY = *(*int32)(unsafe.Add(a, uint32(iJ)))
	D8 = aHY
	goto tT
tV:
	aHX = *(*int32)(unsafe.Add(a, uint32(iI)))
	base.MemoryCopy(m, D6, aHX, ZG)
	goto tW
tB:
	m.StepsLeft = b - 1
	aH1 = Fn2612(m, rd, 20)
	a = m.M
	b = m.StepsLeft
	Ed = aH1
	goto tD
tH:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
tE:
	m.StepsLeft = b - 1
	aH5 = Fn2612(m, rf, 4)
	a = m.M
	b = m.StepsLeft
	Eh = aH5
	goto tG
tI:
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = Ej + 1
	*(*int32)(unsafe.Add(a, uint32(Ei+Ej<<2))) = ZJ
	goto tL
tJ:
	ZN = El << 2
	if ZN != 0 {
		goto tX
	}
tY:
	aH9 = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	Em = aH9
	goto tK
tX:
	aH8 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	base.MemoryCopy(m, Ek, aH8, ZN)
	goto tY
tZ:
	rh = *(*int32)(unsafe.Add(a, uint32(d)+44))
	En = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if En <= rh {
		f8 = rh
		fb = En
		goto ar
	}
	aIg = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ZT = int32(*(*uint8)(unsafe.Add(a, uint32(aIg+rh))))
	if ZT&254 != 56 {
		f8 = rh
		fb = En
		goto ar
	}
	aIh = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(aIh)
	m.StepsLeft = b - 1
	Fn4278(m, dU, ZT)
	a = m.M
	b = m.StepsLeft
	ZU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ri = ZU + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ri
	Eo = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ri < Eo {
		goto t0
	}
	aIp = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aIp)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Eo + 1
	aIq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bh = o
	bi = p
	bj = q
	bV = l
	f = d
	ak = h
	cN = aIq
	bk = r
	cw = ag
	bl = s
	bm = t
	bn = u
	bo = v
	bp = w
	bq = x
	br = y
	bs = z
	bt = A
	bu = B
	bv = C
	bw = D
	bx = E
	by = F
	goto e
pz:
	aIc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	if aIc&1 == 0 {
		goto tZ
	}
	goto pA
pB:
	ZR = -2
	goto pC
pD:
	ZS = ZQ
	goto pE
t0:
	aIi = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if !(uint32(h) < uint32(aIi)) {
		aIm = *(*int32)(unsafe.Add(a, uint32(d)+28))
		aIn = int32(*(*uint8)(unsafe.Add(a, uint32(aIm+ri))))
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = ZU + 2
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = aIn
		aIo = *(*int32)(unsafe.Add(a, uint32(d)+36))
		bh = o
		bi = p
		bj = q
		bV = l
		f = d
		ak = h
		cN = aIo
		bk = r
		cw = ag
		bl = s
		bm = t
		bn = u
		bo = v
		bp = w
		bq = x
		br = y
		bs = z
		bt = A
		bu = B
		bv = C
		bw = D
		bx = E
		by = F
		goto e
	}
	aIj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aIj != 0 {
		goto aq
	}
	ZV = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ZV
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(ZV)
	aIk = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aIk)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Eo
	ZW = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	ZX = -1
	if 65535 < uint32(ZW) {
		goto t1
	}
	ZY = ZX
t2:
	if ZW == 2097152 {
		goto t3
	}
	ZZ = ZY
t4:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ZZ + ri
	aIl = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bh = o
	bi = p
	bj = q
	bV = l
	f = d
	ak = h
	cN = aIl
	bk = r
	cw = ag
	bl = s
	bm = t
	bn = u
	bo = v
	bp = w
	bq = x
	br = y
	bs = z
	bt = A
	bu = B
	bv = C
	bw = D
	bx = E
	by = F
	goto e
t1:
	ZY = -2
	goto t2
t3:
	ZZ = ZX
	goto t4
pt:
	aIr = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if !(uint32(h) < uint32(aIr)) {
		aIu = *(*int32)(unsafe.Add(a, uint32(d)+28))
		aIv = int32(*(*uint8)(unsafe.Add(a, uint32(aIu+f8))))
		Z5 = f8 + 1
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = Z5
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = aIv
		iK = Z5
		goto bw
	}
	aIs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aIs != 0 {
		iK = f8
		goto bw
	}
	Z0 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z0
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Z0)
	aIt = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aIt)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = fb
	Z1 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Z2 = -1
	if 65535 < uint32(Z1) {
		goto t5
	}
	Z3 = Z2
t6:
	if Z1 == 2097152 {
		goto t7
	}
	Z4 = Z3
t8:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z4 + f8
	iK = fb
	goto bw
t5:
	Z3 = -2
	goto t6
t7:
	Z4 = Z2
	goto t8
dJ:
	Ep = m.G0
	rj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	rk = rj - 48
	lN = *(*int32)(unsafe.Add(a, uint32(d)+44))
	hi = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if lN < hi {
		goto t9
	}
	aal = rk
ua:
	aIN = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aIN)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = hi + 1
	lQ = aal
aA:
	aIP = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(aIP)
	m.StepsLeft = b - 1
	Fn4278(m, dU, lQ&65535)
	a = m.M
	b = m.StepsLeft
	aIQ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bh = o
	bi = p
	bj = q
	bV = l
	f = d
	ak = h
	cN = aIQ
	bk = r
	cw = ag
	bl = s
	bm = t
	bn = u
	bo = v
	bp = w
	bq = x
	br = y
	bs = z
	bt = A
	bu = B
	bv = C
	bw = D
	bx = E
	by = F
	goto e
pu:
	aab = -2
	goto pv
pw:
	aac = aaa
	goto px
eu:
	aIO = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aIO)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = hi
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Es = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Es
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Es)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aam - Es
	lQ = aan
	goto aA
ev:
	if rl&-8 != 48 {
		rn = rk
		goto aB
	}
	lO = rk<<3 + rl - 48
	if iL < hi {
		goto ub
	}
	aal = lO
	goto ua
uc:
	aIG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aah = int32(*(*uint8)(unsafe.Add(a, uint32(aIG+lN))))
	aai = lN + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aai
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aah
	rl = aah
	iL = aai
	goto ev
t9:
	Eq = *(*int32)(unsafe.Add(a, uint32(d)+72))
	aID = base.B2i32(uint32(Eq) <= uint32(Ep))
	if uint32(Eq) <= uint32(Ep) {
		goto uc
	}
	aIE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aIE != 0 {
		rl = rj
		iL = lN
		goto ev
	}
	aIF = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aIF)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = hi
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	aad = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aad
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(aad)
	aae = -1
	if 65535 < uint32(rj) {
		goto ud
	}
	aaf = aae
ue:
	if rj == 2097152 {
		goto uf
	}
	aag = aaf
ug:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aag + lN
	lQ = rk
	goto aA
ud:
	aaf = -2
	goto ue
uf:
	aag = aae
	goto ug
aB:
	lQ = rn
	goto aA
ew:
	if base.B2i32(Er&248 != 48)|base.B2i32(31 < uint32(lO)) != 0 {
		rn = lO
		goto aB
	}
	rm = lO<<3 + Er - 48
	if lP < hi {
		goto uh
	}
	aIM = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aIM)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = hi + 1
	rn = rm
	goto aB
ui:
	aII = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aaj = int32(*(*uint8)(unsafe.Add(a, uint32(aII+iL))))
	aak = iL + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aak
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aaj
	Er = aaj
	lP = aak
	goto ew
ub:
	if uint32(Eq) <= uint32(Ep) {
		goto ui
	}
	aIH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aIH != 0 {
		Er = rl
		lP = iL
		goto ew
	}
	aam = iL
	aan = lO
	goto eu
uh:
	if aID != 0 {
		aIK = *(*int32)(unsafe.Add(a, uint32(d)+28))
		aIL = int32(*(*uint8)(unsafe.Add(a, uint32(aIK+lP))))
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = lP + 1
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = aIL
		lQ = rm
		goto aA
	}
	aIJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aIJ != 0 {
		rn = rm
		goto aB
	}
	aam = lP
	aan = rm
	goto eu
mC:
	aIY = *(*int32)(unsafe.Add(a, uint32(Et)))
	aIZ = *(*int32)(unsafe.Add(a, uint32(aIY)+68))
	m.StepsLeft = b - 1
	aI0 = m.T0[aIZ].(func(*base.Module, int32) int32)(m, Et)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4277(m, l, aI0)
	a = m.M
	b = m.StepsLeft
	aI1 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bh = o
	bi = p
	bj = q
	bV = l
	f = d
	ak = h
	cN = aI1
	bk = r
	cw = ag
	bl = s
	bm = t
	bn = u
	bo = v
	bp = w
	bq = x
	br = y
	bs = z
	bt = A
	bu = B
	bv = C
	bw = D
	bx = E
	by = F
	goto e
R:
	hl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rJ = *(*int32)(unsafe.Add(a, uint32(hl)))
	aJq = *(*int32)(unsafe.Add(a, uint32(rJ)+32))
	if uint32(aJq) <= 211 {
		goto uj
	}
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+4))
	if rK == 0 {
		goto ex
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(rK)+4))
	E2 = (0-E1)&7 + E1
	E3 = E2 + 212
	aJs = *(*int32)(unsafe.Add(a, uint32(rK)+8))
	if base.B2i32(uint32(aJs) < uint32(E3))|base.B2i32(uint32(E3) < uint32(E1)) != 0 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(rK)+4)) = E3
	if E2 != 0 {
		an = E2
		goto uk
	}
ex:
	m.StepsLeft = b - 1
	aJt = Fn2611(m, rJ, 212)
	a = m.M
	b = m.StepsLeft
	E4 = aJt
ul:
	if E4 == 0 {
		goto l
	}
	an = E4
uk:
	aJu = *(*int32)(unsafe.Add(a, uint32(d)+48))
	abj = 0
	*(*uint8)(unsafe.Add(a, uint32(an)+9)) = uint8(hk)
	*(*uint8)(unsafe.Add(a, uint32(an)+8)) = uint8(abj)
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = hl
	*(*int32)(unsafe.Add(a, uint32(an))) = ag
	aJv = *(*int32)(unsafe.Add(a, uint32(hl)))
	TU = 34359738368
	*(*int64)(unsafe.Add(a, uint32(an)+20)) = TU
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aJv
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = an + 28
	aJw = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int64)(unsafe.Add(a, uint32(an)+68)) = TU
	*(*int32)(unsafe.Add(a, uint32(an)+60)) = aJw
	*(*int32)(unsafe.Add(a, uint32(an)+120)) = an + 12
	*(*int32)(unsafe.Add(a, uint32(an)+116)) = abj
	*(*uint8)(unsafe.Add(a, uint32(an)+112)) = uint8(hk)
	*(*int32)(unsafe.Add(a, uint32(an)+108)) = hl
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = an + 76
	aJx = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int64)(unsafe.Add(a, uint32(an)+132)) = TU
	*(*int32)(unsafe.Add(a, uint32(an)+124)) = aJx
	*(*int32)(unsafe.Add(a, uint32(an)+184)) = iQ
	*(*int32)(unsafe.Add(a, uint32(an)+180)) = aJu
	*(*int32)(unsafe.Add(a, uint32(an)+176)) = iP
	*(*int32)(unsafe.Add(a, uint32(an)+172)) = iO
	*(*int32)(unsafe.Add(a, uint32(an)+128)) = an + 140
	aJy = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int64)(unsafe.Add(a, uint32(an)+196)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(an)+188)) = aJy
	abk = an + 204
	*(*int32)(unsafe.Add(a, uint32(an)+192)) = abk
	if ag != 0 {
		goto um
	}
un:
	aJD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aJD != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	aJE = int32(*(*uint8)(unsafe.Add(a, uint32(an+9))))
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(aJE)
	l = an + 4
	ag = an
	goto L
mw:
	abi = 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = abc + abi
	iO = abi
	iP = Eu
	hk = dq
	iQ = 0
	goto R
uo:
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Ex = int32(*(*uint8)(unsafe.Add(a, uint32(d1+dd))))
	d2 = dd + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d2
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Ex
	if Ex != 63 {
		EY = d2
		EZ = Ex
		goto df
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if d2 < a7 {
		goto up
	}
	if dr&1 != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	EX = dd
ey:
	abb = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(abb)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = EX
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16
	aJn = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(aJn)
	bW = o
	bX = p
	bY = q
	cx = h
	a9 = abb
	bZ = r
	Z = s
	b0 = t
	b1 = u
	b2 = v
	bd = w
	cy = x
	b3 = y
	b4 = z
	b5 = A
	b6 = B
	b7 = C
	b8 = D
	b9 = E
	ca = F
	goto d
mu:
	aI3 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if uint32(aI3) <= uint32(h) {
		goto uo
	}
	aI4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aI4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
		Ev = 1
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = Ev
		*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Ev)
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = dd - Ev
		Ew = a7
		goto mv
	}
	EY = dd
	EZ = 40
	goto df
C:
	if dr&1 != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	EX = hj - 1
	goto ey
bF:
	aba = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aba)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = EW
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 17
	aJm = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(aJm)
	bW = o
	bX = p
	bY = q
	cx = h
	a9 = aba
	bZ = r
	Z = s
	b0 = t
	b1 = u
	b2 = v
	bd = w
	cy = x
	b3 = y
	b4 = z
	b5 = A
	b6 = B
	b7 = C
	b8 = D
	b9 = E
	ca = F
	goto d
uq:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 45
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dd + 3
	if dr&1 != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	EW = dK
	goto bF
ez:
	m.StepsLeft = b - 1
	Fn624(m, 8518415, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	if ER&1|EU&255 != 0 {
		iO = EV
		iP = ES
		hk = ET
		iQ = 0
		goto R
	}
	if dr&1 != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	aa6 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aa6)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 20
	aJl = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(aJl)
	aa7 = -1
	if 65535 < uint32(rI) {
		goto ur
	}
	aa8 = aa7
us:
	if rI == 2097152 {
		goto ut
	}
	aa9 = aa8
uu:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa9 + EQ
	bW = o
	bX = p
	bY = q
	cx = h
	a9 = aa6
	bZ = r
	Z = s
	b0 = t
	b1 = u
	b2 = v
	bd = w
	cy = x
	b3 = y
	b4 = z
	b5 = A
	b6 = B
	b7 = C
	b8 = D
	b9 = E
	ca = F
	goto d
aC:
	EO = lW + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = EO
	if EO < a7 {
		goto uv
	}
	aJk = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aJk)
	aa4 = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aa4
	aa5 = aa4
	EP = a7 + 1
uw:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = EP
	EQ = EP
	rI = aa5
	ER = rF
	ES = Eu
	ET = rG
	EU = rH
	EV = 4
	goto bG
aD:
	EN = lU + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = EN
	if EN < a7 {
		goto ux
	}
	aJi = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aJi)
	lV = 2097152
	rE = a7 + 1
uy:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = lV
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = rE
	if rB == 0 {
		goto uz
	}
	if dr&1 != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	aaZ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aaZ)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16
	aJj = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(aJj)
	aa0 = -1
	if 65535 < uint32(lV) {
		goto uA
	}
	aa1 = aa0
uB:
	if lV == 2097152 {
		goto uC
	}
	aa2 = aa1
uD:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa2 + rE
	bW = o
	bX = p
	bY = q
	cx = h
	a9 = aaZ
	bZ = r
	Z = s
	b0 = t
	b1 = u
	b2 = v
	bd = w
	cy = x
	b3 = y
	b4 = z
	b5 = A
	b6 = B
	b7 = C
	b8 = D
	b9 = E
	ca = F
	goto d
aE:
	EM = lS + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = EM
	if EM < a7 {
		goto uE
	}
	aJf = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aJf)
	lT = 2097152
	rz = a7 + 1
uF:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = lT
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = rz
	if rw == 0 {
		goto uG
	}
	if dr&1 != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	aaV = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aaV)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16
	aJg = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(aJg)
	aaW = -1
	if 65535 < uint32(lT) {
		goto uH
	}
	aaX = aaW
uI:
	if lT == 2097152 {
		goto uJ
	}
	aaY = aaX
uK:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aaY + rz
	bW = o
	bX = p
	bY = q
	cx = h
	a9 = aaV
	bZ = r
	Z = s
	b0 = t
	b1 = u
	b2 = v
	bd = w
	cy = x
	b3 = y
	b4 = z
	b5 = A
	b6 = B
	b7 = C
	b8 = D
	b9 = E
	ca = F
	goto d
eA:
	aaU = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aaU)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aaT
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16
	aJd = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(aJd)
	bW = o
	bX = p
	bY = q
	cx = h
	a9 = aaU
	bZ = r
	Z = s
	b0 = t
	b1 = u
	b2 = v
	bd = w
	cy = x
	b3 = y
	b4 = z
	b5 = A
	b6 = B
	b7 = C
	b8 = D
	b9 = E
	ca = F
	goto d
uL:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 60
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dd + 3
	if dr&1 != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	aaT = dK
	goto eA
uM:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 60
	EI = dd + 2
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = EI
	if EI < a7 {
		goto uN
	}
	aI9 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aI9)
	aaJ = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aaJ
	aaK = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(aaK)
	aaM = aaJ
	EL = a7 + aaK
uO:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = EL
	aaN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if 32766 < aaN {
		goto uP
	}
	aaO = 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aaN + aaO
	m.StepsLeft = b - 1
	aJb = Fn4229(m, d)
	a = m.M
	b = m.StepsLeft
	aJc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aJc == 0 {
		iO = aaO
		iP = Eu
		hk = dq
		iQ = aJb
		goto R
	}
	ar = o
	as = p
	at = q
	au = h
	av = r
	aw = s
	ax = t
	ay = u
	az = v
	aA = w
	aB = x
	aC = y
	aD = z
	aE = A
	aF = B
	aG = C
	aH = D
	aI = E
	aJ = F
	goto a
up:
	f9 = 0
	ro = 1
	Ey = int32(*(*uint8)(unsafe.Add(a, uint32(d2+d1))))
	switch Ey - 33 {
	case 0:
		lS = d2
		rv = ro
		rw = f9
		rx = dq
		ry = f9
		goto aE
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26:
		hj = d2
		goto C
	case 12:
		goto uQ
	case 25:
		lW = d2
		rF = ro
		rG = dq
		rH = f9
		goto aC
	case 27:
		goto uM
	case 28:
		lU = d2
		rA = ro
		rB = f9
		rC = dq
		rD = f9
		goto aD
	default:
	}
	aar = Ey - 105
	if 10 < uint32(aar) {
		hj = d2
		goto C
	}
	if int32(1)<<(uint(aar)%32)&1041 != 0 {
		aau = d2
		EA = ro
		EB = Ey
		goto eB
	}
	hj = d2
	goto C
eB:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = EB
	aav = 1
	rq = aau + aav
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = rq
	switch EB - 105 {
	case 0:
		lR = aav
		goto bH
	default:
		goto ez
	case 4:
		goto uR
	case 10:
		goto uS
	}
uQ:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 45
	dK = dd + 2
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dK
	if a7 <= dK {
		hj = dK
		goto C
	}
	aas = 1
	rp = 0
	Ez = int32(*(*uint8)(unsafe.Add(a, uint32(dK+d1))))
	switch Ez - 33 {
	case 0:
		lS = dK
		rv = rp
		rw = aas
		rx = dq
		ry = f9
		goto aE
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26:
		hj = dK
		goto C
	case 12:
		goto uq
	case 25:
		lW = dK
		rF = rp
		rG = dq
		rH = f9
		goto aC
	case 27:
		goto uL
	case 28:
		lU = dK
		rA = rp
		rB = aas
		rC = dq
		rD = f9
		goto aD
	default:
	}
	aat = Ez - 105
	if base.B2i32(10 < uint32(aat))|base.B2i32(int32(1)<<(uint(aat)%32)&1041 == 0) != 0 {
		hj = dK
		goto C
	}
	aau = dK
	EA = rp
	EB = Ez
	goto eB
bH:
	if a7 <= rq {
		goto uT
	}
	if EA != 0 {
		goto uU
	}
	aaw = dq & (lR ^ -1)
uV:
	d3 = rq
	iM = EA
	fc = aaw
	fd = lR
uW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EC = int32(*(*uint8)(unsafe.Add(a, uint32(d3+d1))))
	aax = EC - 105
	aay = 0
	if base.B2i32(10 < uint32(aax))|base.B2i32(int32(1)<<(uint(aax)%32)&1041 == aay) == aay {
		goto uX
	}
	rr = 1
	switch EC - 33 {
	case 0:
		lS = d3
		rv = iM
		rw = rr
		rx = fc
		ry = fd
		goto aE
	default:
		ru = d3
	case 12:
		goto uY
	case 25:
		lW = d3
		rF = iM
		rG = fc
		rH = fd
		goto aC
	case 27:
		EE = d3
		goto eC
	case 28:
		lU = d3
		rA = iM
		rB = rr
		rC = fc
		rD = fd
		goto aD
	}
bI:
	if dr&1 != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	EX = ru - 1
	goto ey
uS:
	lR = 32
	goto bH
uR:
	lR = 4
	goto bH
uT:
	hj = rq
	goto C
uU:
	aaw = dq | lR
	goto uV
eD:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = EH
	aaC = 1
	rt = EF + aaC
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = rt
	switch EH - 105 {
	case 0:
		iN = aaC
		goto bJ
	default:
		goto ez
	case 4:
		goto uZ
	case 10:
		goto u0
	}
uX:
	EF = d3
	EG = iM
	EH = EC
	goto eD
eC:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 60
	aaB = 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = EE + aaB
	if dr&aaB == 0 {
		aaT = EE
		goto eA
	}
	ar = o
	as = p
	at = q
	au = h
	av = r
	aw = s
	ax = t
	ay = u
	az = v
	aA = w
	aB = x
	aC = y
	aD = z
	aE = A
	aF = B
	aG = C
	aH = D
	aI = E
	aJ = F
	goto a
uY:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 45
	aaz = 1
	d4 = d3 + aaz
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d4
	if iM&aaz != 0 {
		goto u1
	}
	if dr&1 != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	EW = d3
	goto bF
eE:
	switch ED - 33 {
	case 0:
		lS = d4
		rv = rs
		rw = rr
		rx = fc
		ry = fd
		goto aE
	default:
		ru = d4
		goto bI
	case 12:
		goto u2
	case 25:
		lW = d4
		rF = rs
		rG = fc
		rH = fd
		goto aC
	case 27:
		EE = d4
		goto eC
	case 28:
		lU = d4
		rA = rs
		rB = rr
		rC = fc
		rD = fd
		goto aD
	}
u1:
	if a7 <= d4 {
		ru = d4
		goto bI
	}
	rs = 0
	ED = int32(*(*uint8)(unsafe.Add(a, uint32(d4+d1))))
	aaA = ED - 105
	if 10 < uint32(aaA) {
		goto eE
	}
	if int32(1)<<(uint(aaA)%32)&1041 != 0 {
		EF = d4
		EG = rs
		EH = ED
		goto eD
	}
	goto eE
u2:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 45
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d3 + 2
	if dr&1 == 0 {
		EW = d4
		goto bF
	}
	ar = o
	as = p
	at = q
	au = h
	av = r
	aw = s
	ax = t
	ay = u
	az = v
	aA = w
	aB = x
	aC = y
	aD = z
	aE = A
	aF = B
	aG = C
	aH = D
	aI = E
	aJ = F
	goto a
bJ:
	if iN&fd != 0 {
		goto u3
	}
	if EG&1 != 0 {
		goto u4
	}
	aaE = fc & (iN ^ -1)
u5:
	if rt < a7 {
		d3 = rt
		iM = EG
		fc = aaE
		fd = iN | fd
		goto uW
	}
	ru = rt
	goto bI
uZ:
	iN = 4
	goto bJ
u0:
	iN = 32
	goto bJ
u3:
	if dr&1 != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	aaD = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aaD)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = EF
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 19
	aI6 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(aI6)
	bW = o
	bX = p
	bY = q
	cx = h
	a9 = aaD
	bZ = r
	Z = s
	b0 = t
	b1 = u
	b2 = v
	bd = w
	cy = x
	b3 = y
	b4 = z
	b5 = A
	b6 = B
	b7 = C
	b8 = D
	b9 = E
	ca = F
	goto d
u4:
	aaE = iN | fc
	goto u5
eF:
	iO = 2
	iP = aaR
	hk = dq
	iQ = aaS
	goto R
u6:
	aaP = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aaP)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	aaQ = 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a7 + aaQ
	aaR = aaQ
	aaS = aaP
	goto eF
u7:
	aJa = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(aJa)
	aaL = int32(*(*uint8)(unsafe.Add(a, uint32(aaF))))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aaL
	aaM = aaL
	EL = dd + 3
	goto uO
uN:
	aaF = EI + d1
	aaG = int32(*(*uint8)(unsafe.Add(a, uint32(aaF))))
	if aaG != 33 {
		goto u8
	}
	EK = dd + 3
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = EK
	if EK < a7 {
		goto u9
	}
	aaH = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aaH)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	aaI = 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a7 + aaI
	iO = 3
	iP = aaI
	hk = dq
	iQ = aaH
	goto R
u8:
	if aaG != 61 {
		goto u7
	}
	EJ = dd + 3
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = EJ
	if a7 <= EJ {
		goto u6
	}
	aI7 = int32(*(*uint8)(unsafe.Add(a, uint32(EJ+d1))))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aI7
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dd + 4
	aaR = 1
	aaS = 0
	goto eF
u9:
	aI8 = int32(*(*uint8)(unsafe.Add(a, uint32(EK+d1))))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aI8
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dd + 4
	iO = 3
	iP = 1
	hk = dq
	iQ = 0
	goto R
uP:
	if dr&1 != 0 {
		ar = o
		as = p
		at = q
		au = h
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		aI = E
		aJ = F
		goto a
	}
	abd = EL
	E0 = aaM
	goto mx
uE:
	aJe = int32(*(*uint8)(unsafe.Add(a, uint32(EM+d1))))
	lT = aJe
	rz = lS + 2
	goto uF
uG:
	EQ = rz
	rI = lT
	ER = rv
	ES = 0
	ET = rx
	EU = ry
	EV = 3
	goto bG
uH:
	aaX = -2
	goto uI
uJ:
	aaY = aaW
	goto uK
ux:
	aJh = int32(*(*uint8)(unsafe.Add(a, uint32(EN+d1))))
	lV = aJh
	rE = lU + 2
	goto uy
uz:
	EQ = rE
	rI = lV
	ER = rA
	ES = 0
	ET = rC
	EU = rD
	EV = 2
	goto bG
uA:
	aa1 = -2
	goto uB
uC:
	aa2 = aa0
	goto uD
uv:
	aa3 = int32(*(*uint8)(unsafe.Add(a, uint32(EO+d1))))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aa3
	aa5 = aa3
	EP = lW + 2
	goto uw
ur:
	aa8 = -2
	goto us
ut:
	aa9 = aa7
	goto uu
my:
	abg = -2
	goto mz
mA:
	abh = abf
	goto mB
uj:
	m.StepsLeft = b - 1
	aJr = Fn2612(m, rJ, 212)
	a = m.M
	b = m.StepsLeft
	E4 = aJr
	goto ul
va:
	m.StepsLeft = b - 1
	Fn6691(m, 8409047)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
um:
	abl = *(*int32)(unsafe.Add(a, uint32(ag)+192))
	lX = *(*int32)(unsafe.Add(a, uint32(ag)+196))
	if 2 <= uint32(lX) {
		goto vb
	}
	E5 = 0
	if lX == E5 {
		abr = E5
		goto vc
	}
	abm = E5
	abn = abk
vd:
	abo = 3
	E6 = abn + abm<<(uint(abo)%32)
	E7 = abl
ve:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bbe = *(*int64)(unsafe.Add(a, uint32(E7)))
	*(*int64)(unsafe.Add(a, uint32(E6))) = bbe
	abp = 8
	abq = E7 + abp
	if uint32(abq) < uint32(abl+lX<<(uint(abo)%32)) {
		E6 = E6 + abp
		E7 = abq
		goto ve
	}
	aJC = *(*int32)(unsafe.Add(a, uint32(an)+196))
	abr = aJC
vc:
	*(*int32)(unsafe.Add(a, uint32(an)+196)) = abr + lX
	goto un
vb:
	m.StepsLeft = b - 1
	aJz = Fn4247(m, an+188, lX)
	a = m.M
	b = m.StepsLeft
	if aJz == 0 {
		goto va
	}
	aJA = *(*int32)(unsafe.Add(a, uint32(an)+196))
	aJB = *(*int32)(unsafe.Add(a, uint32(an)+192))
	abm = aJA
	abn = aJB
	goto vd
me:
	aJF = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if !(uint32(h) < uint32(aJF)) {
		aJI = *(*int32)(unsafe.Add(a, uint32(d)+28))
		aJJ = int32(*(*uint8)(unsafe.Add(a, uint32(aJI+rL))))
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = rL + 1
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = aJJ
		goto bq
	}
	aJG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aJG != 0 {
		goto bq
	}
	aJH = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aJH)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = E8
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	E9 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E9
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(E9)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = rL - E9
	goto bq
mi:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mf:
	m.StepsLeft = b - 1
	aJM = Fn2612(m, rM, 12)
	a = m.M
	b = m.StepsLeft
	Fd = aJM
	goto mh
mj:
	m.StepsLeft = b - 1
	aJQ = Fn4037(m, aJP, Fe)
	a = m.M
	b = m.StepsLeft
	abt = aJQ
	goto mk
ml:
	abu = 42
	goto mm
mn:
	m.StepsLeft = b - 1
	aJU = Fn2612(m, rO, 16)
	a = m.M
	b = m.StepsLeft
	Fj = aJU
	goto mp
mq:
	abw = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if 0 < abw {
		goto vf
	}
	abx = 1
	aby = abw<<(uint(abx)%32) | abx
	m.StepsLeft = b - 1
	Fk = Fn4037(m, abv, aby)
	a = m.M
	b = m.StepsLeft
	Fl = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if 0 < Fl {
		goto vg
	}
	Fm = Fl
vh:
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = aby
	*(*int32)(unsafe.Add(a, uint32(cG))) = Fk
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = Fm + 1
	*(*int64)(unsafe.Add(a, uint32(Fk+Fm<<3))) = 4785070309113856
vi:
	aJ1 = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	abA = aJ1 ^ 1
	*(*int32)(unsafe.Add(a, uint32(fe)+12)) = abA
	Fn = abA
	goto mr
vf:
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = 1
	aJY = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int64)(unsafe.Add(a, uint32(aJY))) = 4785070309113856
	goto vi
vg:
	abz = Fl << 3
	if abz != 0 {
		goto vj
	}
vk:
	aJ0 = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	Fm = aJ0
	goto vh
vj:
	aJZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	base.MemoryCopy(m, Fk, aJZ, abz)
	goto vk
ms:
	aJ2 = *(*int32)(unsafe.Add(a, uint32(cG)))
	abC = abB
	Fo = aJ2
vl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ3 = *(*int32)(unsafe.Add(a, uint32(Fo)))
	if uint32(aJ3) < 65536 {
		goto de
	}
	abD = abC - 1
	if abD != 0 {
		abC = abD
		Fo = Fo + 8
		goto vl
	}
	goto mt
l6:
	aJ5 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if !(uint32(h) < uint32(aJ5)) {
		aJ8 = *(*int32)(unsafe.Add(a, uint32(d)+28))
		aJ9 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ8+rR))))
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = rR + 1
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = aJ9
		goto bp
	}
	aJ6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aJ6 != 0 {
		goto bp
	}
	aJ7 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aJ7)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Fp
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	Fq = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Fq
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(Fq)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = rR - Fq
	goto bp
l7:
	m.StepsLeft = b - 1
	aKe = Fn2612(m, rS, 8)
	a = m.M
	b = m.StepsLeft
	Fu = aKe
	goto l9
ma:
	abE = 2
	goto mb
mc:
	abG = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if abG != l+24 {
		goto vm
	}
	rW = *(*int32)(unsafe.Add(a, uint32(ad)))
	aKj = *(*int32)(unsafe.Add(a, uint32(rW)+32))
	if uint32(aKj) <= 63 {
		goto vn
	}
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+4))
	if rX == 0 {
		goto eG
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(rX)+4))
	Fw = (0-Fv)&7 + Fv
	Fx = Fw - -64
	aKl = *(*int32)(unsafe.Add(a, uint32(rX)+8))
	if base.B2i32(uint32(aKl) < uint32(Fx))|base.B2i32(uint32(Fx) < uint32(Fv)) != 0 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(rX)+4)) = Fx
	if Fw != 0 {
		lY = Fw
		goto eH
	}
eG:
	m.StepsLeft = b - 1
	aKm = Fn2611(m, rW, 64)
	a = m.M
	b = m.StepsLeft
	lY = aKm
eH:
	if lY == 0 {
		goto vo
	}
	aKn = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	abH = aKn << 2
	if abH != 0 {
		goto vp
	}
vq:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = lY
	l4 = 1
aF:
	if l4 == 0 {
		goto ad
	}
	aKt = *(*int32)(unsafe.Add(a, uint32(l)+16))
	abM = aKt
	goto md
eI:
	Fz = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	rY = lZ << 2
	rZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	aKp = *(*int32)(unsafe.Add(a, uint32(rZ)+32))
	if uint32(aKp) < uint32(rY) {
		goto vr
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+4))
	if r0 == 0 {
		goto eJ
	}
	FA = *(*int32)(unsafe.Add(a, uint32(r0)+4))
	FB = (0-FA)&7 + FA
	FC = FB + rY
	aKr = *(*int32)(unsafe.Add(a, uint32(r0)+8))
	if base.B2i32(uint32(aKr) < uint32(FC))|base.B2i32(uint32(FC) < uint32(FA)) != 0 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(r0)+4)) = FC
	if FB != 0 {
		l3 = FB
		goto eK
	}
eJ:
	m.StepsLeft = b - 1
	aKs = Fn2611(m, rZ, rY)
	a = m.M
	b = m.StepsLeft
	l3 = aKs
eK:
	if l3 == 0 {
		goto vs
	}
	if Fz == 0 {
		goto eL
	}
	if uint32(lZ) < uint32(Fz) {
		goto vt
	}
	abK = Fz
vu:
	abL = abK << 2
	if abL == 0 {
		goto eL
	}
	base.MemoryCopy(m, l3, abG, abL)
eL:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = lZ
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = l3
	l4 = 1
	goto aF
vv:
	Fy = 1
	abI = 3
	abJ = rV << (uint(abI) % 32)
	lZ = rV<<(uint(Fy)%32) | base.B2i32(uint32(abI) < uint32(Fy<<(uint(0-base.I32_clz(abJ-Fy))%32)-abJ))
	goto eI
vm:
	rV = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if rV == 0 {
		lZ = 1
		goto eI
	}
	if uint32(rV) <= 268435455 {
		goto vv
	}
	l4 = 0
	goto aF
vn:
	m.StepsLeft = b - 1
	aKk = Fn2612(m, rW, 64)
	a = m.M
	b = m.StepsLeft
	lY = aKk
	goto eH
vo:
	l4 = 0
	goto aF
vp:
	aKo = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	base.MemoryCopy(m, lY, aKo, abH)
	goto vq
vr:
	m.StepsLeft = b - 1
	aKq = Fn2612(m, rZ, rY)
	a = m.M
	b = m.StepsLeft
	l3 = aKq
	goto eK
vs:
	l4 = 0
	goto aF
vt:
	abK = lZ
	goto vu
l0:
	aKv = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if !(uint32(h) < uint32(aKv)) {
		aKy = *(*int32)(unsafe.Add(a, uint32(d)+28))
		aKz = int32(*(*uint8)(unsafe.Add(a, uint32(aKy+r1))))
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = r1 + 1
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = aKz
		goto bo
	}
	aKw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aKw != 0 {
		goto bo
	}
	aKx = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aKx)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = FE
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	FF = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = FF
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(FF)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r1 - FF
	goto bo
l1:
	m.StepsLeft = b - 1
	aKE = Fn2612(m, r2, 8)
	a = m.M
	b = m.StepsLeft
	FJ = aKE
	goto l3
l4:
	abP = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if abP != l+24 {
		goto vw
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	aKI = *(*int32)(unsafe.Add(a, uint32(r6)+32))
	if uint32(aKI) <= 63 {
		goto vx
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+4))
	if r7 == 0 {
		goto eM
	}
	FK = *(*int32)(unsafe.Add(a, uint32(r7)+4))
	FL = (0-FK)&7 + FK
	FM = FL - -64
	aKK = *(*int32)(unsafe.Add(a, uint32(r7)+8))
	if base.B2i32(uint32(aKK) < uint32(FM))|base.B2i32(uint32(FM) < uint32(FK)) != 0 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(r7)+4)) = FM
	if FL != 0 {
		l5 = FL
		goto eN
	}
eM:
	m.StepsLeft = b - 1
	aKL = Fn2611(m, r6, 64)
	a = m.M
	b = m.StepsLeft
	l5 = aKL
eN:
	if l5 == 0 {
		goto vy
	}
	aKM = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	abQ = aKM << 2
	if abQ != 0 {
		goto vz
	}
vA:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = l5
	l8 = 1
aG:
	if l8 == 0 {
		goto ad
	}
	aKS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	abV = aKS
	goto l5
eO:
	FO = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	r8 = l6 << 2
	r9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	aKO = *(*int32)(unsafe.Add(a, uint32(r9)+32))
	if uint32(aKO) < uint32(r8) {
		goto vB
	}
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+4))
	if sa == 0 {
		goto eP
	}
	FP = *(*int32)(unsafe.Add(a, uint32(sa)+4))
	FQ = (0-FP)&7 + FP
	FR = FQ + r8
	aKQ = *(*int32)(unsafe.Add(a, uint32(sa)+8))
	if base.B2i32(uint32(aKQ) < uint32(FR))|base.B2i32(uint32(FR) < uint32(FP)) != 0 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(sa)+4)) = FR
	if FQ != 0 {
		l7 = FQ
		goto eQ
	}
eP:
	m.StepsLeft = b - 1
	aKR = Fn2611(m, r9, r8)
	a = m.M
	b = m.StepsLeft
	l7 = aKR
eQ:
	if l7 == 0 {
		goto vC
	}
	if FO == 0 {
		goto eR
	}
	if uint32(l6) < uint32(FO) {
		goto vD
	}
	abT = FO
vE:
	abU = abT << 2
	if abU == 0 {
		goto eR
	}
	base.MemoryCopy(m, l7, abP, abU)
eR:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = l7
	l8 = 1
	goto aG
vF:
	FN = 1
	abR = 3
	abS = r5 << (uint(abR) % 32)
	l6 = r5<<(uint(FN)%32) | base.B2i32(uint32(abR) < uint32(FN<<(uint(0-base.I32_clz(abS-FN))%32)-abS))
	goto eO
vw:
	r5 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if r5 == 0 {
		l6 = 1
		goto eO
	}
	if uint32(r5) <= 268435455 {
		goto vF
	}
	l8 = 0
	goto aG
vx:
	m.StepsLeft = b - 1
	aKJ = Fn2612(m, r6, 64)
	a = m.M
	b = m.StepsLeft
	l5 = aKJ
	goto eN
vy:
	l8 = 0
	goto aG
vz:
	aKN = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	base.MemoryCopy(m, l5, aKN, abQ)
	goto vA
vB:
	m.StepsLeft = b - 1
	aKP = Fn2612(m, r9, r8)
	a = m.M
	b = m.StepsLeft
	l7 = aKP
	goto eQ
vC:
	l8 = 0
	goto aG
vD:
	abT = l6
	goto vE
lY:
	aKY = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if !(uint32(h) < uint32(aKY)) {
		aK1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
		aK2 = int32(*(*uint8)(unsafe.Add(a, uint32(aK1+sb))))
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = sb + 1
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = aK2
		goto bn
	}
	aKZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if aKZ != 0 {
		goto bn
	}
	aK0 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aK0)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = FT
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097152
	FU = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = FU
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(FU)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = sb - FU
	goto bn
vG:
	m.StepsLeft = b - 1
	Fn6691(m, 8487027)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lZ:
	sc = FV + 1
	sd = *(*int32)(unsafe.Add(a, uint32(ag)+196))
	if sd == 0 {
		goto eS
	}
	aK4 = *(*int32)(unsafe.Add(a, uint32(ag)+192))
	abY = aK4 + sd<<3
	aK5 = *(*int32)(unsafe.Add(a, uint32(abY-4)))
	if aK5+1 != l9 {
		goto eS
	}
	abZ = -2
	se = abY - 8
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	if sf == abZ {
		goto vH
	}
	switch FV + 3 {
	case 0:
		sg = abZ
		sh = l9
		goto bK
	case 1:
		goto vI
	default:
	}
	if sc < sf {
		goto vJ
	}
	ab0 = sf
vK:
	if sf == -1 {
		goto vL
	}
	ab1 = ab0
vM:
	sg = ab1
	sh = l9
bK:
	*(*int64)(unsafe.Add(a, uint32(se))) = base.I64_extend_i32_u(sg) | base.I64_extend_i32_u(sh)<<32
	goto c9
eS:
	aK6 = *(*int32)(unsafe.Add(a, uint32(ag)+200))
	if aK6 == sd {
		goto vN
	}
	ab2 = sd
vO:
	aK9 = *(*int32)(unsafe.Add(a, uint32(ag)+192))
	*(*int64)(unsafe.Add(a, uint32(aK9+ab2<<3))) = base.I64_extend_i32_u(sc) | base.I64_extend_i32_u(l9)<<32
	aLa = *(*int32)(unsafe.Add(a, uint32(ag)+196))
	*(*int32)(unsafe.Add(a, uint32(ag)+196)) = aLa + 1
	goto c9
vH:
	aA6 = *(*int64)(unsafe.Add(a, uint32(se)))
	sg = base.I32_wrap_i64(aA6)
	sh = base.I32_wrap_i64(int64(uint64(aA6) >> 32))
	goto bK
vI:
	aA7 = *(*int64)(unsafe.Add(a, uint32(se)))
	sg = base.I32_wrap_i64(aA7)
	sh = base.I32_wrap_i64(int64(uint64(aA7) >> 32))
	goto bK
vJ:
	ab0 = sc
	goto vK
vL:
	ab1 = sc
	goto vM
vN:
	m.StepsLeft = b - 1
	aK7 = Fn4247(m, ag+188, 1)
	a = m.M
	b = m.StepsLeft
	if aK7 == 0 {
		goto vG
	}
	aK8 = *(*int32)(unsafe.Add(a, uint32(ag)+196))
	ab2 = aK8
	goto vO
lV:
	m.StepsLeft = b - 1
	aLf = Fn2612(m, si, 28)
	a = m.M
	b = m.StepsLeft
	FZ = aLf
	goto lX
lR:
	m.StepsLeft = b - 1
	aLn = Fn2612(m, sk, 20)
	a = m.M
	b = m.StepsLeft
	F3 = aLn
	goto lT
lM:
	ab5 = -2
	goto lN
lO:
	ab6 = ab4
	goto lP
lG:
	ab7 = 52
	goto lH
lI:
	ab9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(iR)+8)) = ab9
	m.StepsLeft = b - 1
	aca = Fn3988(m, ab9, iR+12, iR+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aca
	ma = aca
	goto lJ
vP:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lK:
	iS = ma
	iT = ma + 8
	acc = acb
vQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aLE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sm = *(*int32)(unsafe.Add(a, uint32(aLE)))
	aLF = *(*int32)(unsafe.Add(a, uint32(sm)+32))
	if uint32(aLF) <= 27 {
		goto vR
	}
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+4))
	if sn == 0 {
		goto eT
	}
	F5 = *(*int32)(unsafe.Add(a, uint32(sn)+4))
	F6 = (0-F5)&7 + F5
	F7 = F6 + 28
	aLH = *(*int32)(unsafe.Add(a, uint32(sn)+8))
	if base.B2i32(uint32(aLH) < uint32(F7))|base.B2i32(uint32(F7) < uint32(F5)) != 0 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(sn)+4)) = F7
	if F6 != 0 {
		ga = F6
		goto vS
	}
eT:
	m.StepsLeft = b - 1
	aLI = Fn2611(m, sm, 28)
	a = m.M
	b = m.StepsLeft
	F8 = aLI
vT:
	if F8 == 0 {
		goto vP
	}
	ga = F8
vS:
	aA8 = 0
	*(*int64)(unsafe.Add(a, uint32(ga)+12)) = aA8
	*(*int32)(unsafe.Add(a, uint32(ga)+8)) = acc + 1
	*(*int32)(unsafe.Add(a, uint32(ga)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ga))) = 25409840
	*(*int64)(unsafe.Add(a, uint32(ga)+17)) = aA8
	F9 = *(*int32)(unsafe.Add(a, uint32(iT)))
	acd = *(*int32)(unsafe.Add(a, uint32(iS)+4))
	if F9 < acd {
		goto vU
	}
	aLK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ace = 1
	acf = acd<<(uint(ace)%32) | ace
	m.StepsLeft = b - 1
	Ga = Fn3989(m, aLK, acf)
	a = m.M
	b = m.StepsLeft
	Gb = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 0 < Gb {
		goto vV
	}
	Gc = Gb
vW:
	*(*int32)(unsafe.Add(a, uint32(iS)+4)) = acf
	*(*int32)(unsafe.Add(a, uint32(iS))) = Ga
	*(*int32)(unsafe.Add(a, uint32(iT))) = Gc + 1
	*(*int32)(unsafe.Add(a, uint32(Ga+Gc<<2))) = ga
vX:
	so = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ach = *(*int32)(unsafe.Add(a, uint32(so)+8))
	if ach < F4 {
		iS = so
		iT = so + 8
		acc = ach
		goto vQ
	}
	aci = so
	goto lL
vR:
	m.StepsLeft = b - 1
	aLG = Fn2612(m, sm, 28)
	a = m.M
	b = m.StepsLeft
	F8 = aLG
	goto vT
vU:
	*(*int32)(unsafe.Add(a, uint32(iT))) = F9 + 1
	aLJ = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(aLJ+F9<<2))) = ga
	goto vX
vV:
	acg = Gb << 2
	if acg != 0 {
		goto vY
	}
vZ:
	aLM = *(*int32)(unsafe.Add(a, uint32(iT)))
	Gc = aLM
	goto vW
vY:
	aLL = *(*int32)(unsafe.Add(a, uint32(iS)))
	base.MemoryCopy(m, Ga, aLL, acg)
	goto vZ
v0:
	aMS = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aMS + 1
	o = bh
	p = bi
	q = bj
	l = bV
	d = f
	h = ak
	r = bk
	ag = cw
	s = bl
	t = bm
	u = bn
	v = bo
	w = bp
	x = bq
	y = br
	z = bs
	A = bt
	B = bu
	C = bv
	D = bw
	E = bx
	F = by
	goto L
g:
	aML = *(*int32)(unsafe.Add(a, uint32(f)+56))
	m.StepsLeft = b - 1
	aMM = Fn4290(m, bV, c3, c4, aML, c2)
	a = m.M
	b = m.StepsLeft
	if aMM != 0 {
		goto v0
	}
	aMN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+69)))
	if aMN != 0 {
		ar = bh
		as = bi
		at = bj
		au = ak
		av = bk
		aw = bl
		ax = bm
		ay = bn
		az = bo
		aA = bp
		aB = bq
		aC = br
		aD = bs
		aE = bt
		aF = bu
		aG = bv
		aH = bw
		aI = bx
		aJ = by
		goto a
	}
	GW = 15
	goto c5
eU:
	adp = 0
	if ado != 43 {
		c2 = adp
		c3 = iW
		c4 = iX
		goto g
	}
	aME = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if aME&1 == 0 {
		c2 = adp
		c3 = iW
		c4 = iX
		goto g
	}
	sP = *(*int32)(unsafe.Add(a, uint32(f)+44))
	GU = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if sP < GU {
		goto v1
	}
	aMK = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(aMK)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = GU + 1
v2:
	c2 = 2
	c3 = iW
	c4 = iX
	goto g
eV:
	if ml < sN {
		goto v3
	}
	aMD = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(aMD)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2097152
	adn = 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = sN + adn
	c2 = adn
	c3 = mj
	c4 = mk
	goto g
bL:
	if sL != 63 {
		iW = sK
		ado = sL
		iX = sM
		goto eU
	}
	aMw = *(*int32)(unsafe.Add(a, uint32(f)+44))
	aMx = *(*int32)(unsafe.Add(a, uint32(f)+32))
	mj = sK
	sN = aMx
	mk = sM
	ml = aMw
	goto eV
eW:
	sK = adl
	sL = adk
	sM = 2147483647
	goto bL
v4:
	aMv = *(*int32)(unsafe.Add(a, uint32(f)+28))
	adj = int32(*(*uint8)(unsafe.Add(a, uint32(aMv+sq))))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = sq + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = adj
	adk = adj
	adl = 0
	goto eW
lp:
	*(*int32)(unsafe.Add(a, uint32(ak)+236)) = 1
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = 0
	mc = *(*int32)(unsafe.Add(a, uint32(f)+44))
	st = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if mc < st {
		goto v5
	}
	GD = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(GD)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2097152
	acu = 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = st + acu
	c2 = GD
	c3 = GD
	c4 = acu
	goto g
lo:
	*(*int32)(unsafe.Add(a, uint32(ak)+236)) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = 1
	sr = *(*int32)(unsafe.Add(a, uint32(f)+44))
	GB = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if sr < GB {
		goto v6
	}
	acq = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(acq)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2097152
	acr = 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = GB + acr
	c2 = acq
	c3 = acr
	c4 = 2147483647
	goto g
ln:
	*(*int32)(unsafe.Add(a, uint32(ak)+236)) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = 0
	sq = *(*int32)(unsafe.Add(a, uint32(f)+44))
	Gy = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if !(sq < Gy) {
		GA = 0
		*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(GA)
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(f)+44)) = Gy + 1
		c2 = GA
		c3 = GA
		c4 = 2147483647
		goto g
	}
	aLW = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if uint32(aLW) <= uint32(ak) {
		goto v4
	}
	ack = 2147483647
	acl = 0
	aLX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+69)))
	if aLX == 0 {
		acm = 0
		*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(acm)
		*(*int32)(unsafe.Add(a, uint32(f)+44)) = Gy
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2097152
		Gz = 1
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = Gz
		*(*uint8)(unsafe.Add(a, uint32(f)+69)) = uint8(Gz)
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = sq - Gz
		c2 = acm
		c3 = acl
		c4 = ack
		goto g
	}
	c2 = 0
	c3 = acl
	c4 = ack
	goto g
v6:
	aLY = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if !(uint32(ak) < uint32(aLY)) {
		aL0 = *(*int32)(unsafe.Add(a, uint32(f)+28))
		aco = int32(*(*uint8)(unsafe.Add(a, uint32(aL0+sr))))
		acp = 1
		*(*int32)(unsafe.Add(a, uint32(f)+44)) = sr + acp
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = aco
		adk = aco
		adl = acp
		goto eW
	}
	aLZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+69)))
	if aLZ == 0 {
		acn = 0
		*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(acn)
		*(*int32)(unsafe.Add(a, uint32(f)+44)) = GB
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2097152
		ss = 1
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = ss
		*(*uint8)(unsafe.Add(a, uint32(f)+69)) = uint8(ss)
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = sr - ss
		c2 = acn
		c3 = ss
		c4 = 2147483647
		goto g
	}
	iW = 1
	ado = 43
	iX = 2147483647
	goto eU
v5:
	aL1 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if !(uint32(ak) < uint32(aL1)) {
		aL3 = *(*int32)(unsafe.Add(a, uint32(f)+28))
		acs = int32(*(*uint8)(unsafe.Add(a, uint32(aL3+mc))))
		act = 1
		*(*int32)(unsafe.Add(a, uint32(f)+44)) = mc + act
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = acs
		sK = 0
		sL = acs
		sM = act
		goto bL
	}
	aL2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+69)))
	if aL2 == 0 {
		GC = 0
		*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(GC)
		*(*int32)(unsafe.Add(a, uint32(f)+44)) = st
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2097152
		su = 1
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = su
		*(*uint8)(unsafe.Add(a, uint32(f)+69)) = uint8(su)
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = mc - su
		c2 = GC
		c3 = GC
		c4 = su
		goto g
	}
	mj = 0
	sN = st
	mk = 1
	ml = mc
	goto eV
lq:
	acw = -2
	goto lr
ls:
	acx = acv
	goto lt
eX:
	aMp = int32(*(*uint8)(unsafe.Add(a, uint32(cO+fg))))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aMp
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = cO + 1
	goto z
v7:
	fg = *(*int32)(unsafe.Add(a, uint32(f)+28))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+69)))
	hn = acB
	sy = sx
	acH = acC
	GG = d5
	GH = 0
v8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aMc = base.I32_div_u_s(-2147483601-sy, int32(10))
	if aMc < GH {
		goto v9
	}
	if bT <= hn {
		GK = d5
		goto eY
	}
	if uint32(sv) <= uint32(md) {
		goto wa
	}
	acN = 1
	if GG&acN != 0 {
		GL = hn
		sB = sy
		acS = acN
		goto eZ
	}
	acO = hn
wb:
	sA = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = sA
	*(*uint8)(unsafe.Add(a, uint32(f)+69)) = uint8(sA)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = acO - sA
	GK = sA
eY:
	acP = 2097152
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = acP
	GS = acP
	adb = GK
wc:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = cO
	aMm = base.B2i32(cO < bT)
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(aMm)
	if cO < bT {
		goto wd
	}
	goto bk
e0:
	acC = sx - 48
	if uint32(acC) <= 9 {
		goto v7
	}
	GF = sx
	goto lw
we:
	aL5 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	acz = int32(*(*uint8)(unsafe.Add(a, uint32(aL5+me))))
	acA = me + 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = acA
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = acz
	acB = acA
	sx = acz
	goto e0
lu:
	sv = *(*int32)(unsafe.Add(a, uint32(f)+72))
	sw = base.B2i32(uint32(sv) <= uint32(md))
	if uint32(sv) <= uint32(md) {
		goto we
	}
	aL4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+69)))
	if aL4 != 0 {
		acB = me
		sx = GE
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cO
	acy = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = acy
	*(*uint8)(unsafe.Add(a, uint32(f)+69)) = uint8(acy)
	goto lv
lx:
	aL7 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if !(uint32(md) < uint32(aL7)) {
		aMa = *(*int32)(unsafe.Add(a, uint32(f)+28))
		aMb = int32(*(*uint8)(unsafe.Add(a, uint32(aMa+cO))))
		*(*int32)(unsafe.Add(a, uint32(f)+44)) = cO + 1
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = aMb
		goto z
	}
	aL8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+69)))
	if aL8 != 0 {
		goto z
	}
	aL9 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(aL9)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = bT
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2097152
	acD = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = acD
	*(*uint8)(unsafe.Add(a, uint32(f)+69)) = uint8(acD)
	acE = -1
	if 65535 < uint32(GF) {
		goto wf
	}
	acF = acE
wg:
	if GF == 2097152 {
		goto wh
	}
	acG = acF
wi:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = acG + cO
	goto z
wf:
	acF = -2
	goto wg
wh:
	acG = acE
	goto wi
bM:
	adg = GT
	goto ly
wj:
	if sC != 44 {
		goto wk
	}
	if bT <= ex {
		sJ = d5
		goto aH
	}
	if sw == 0 {
		goto wl
	}
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(ex+fg))))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = mf
	mg = ex + 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = mg
	if mf == 125 {
		goto wm
	}
	acW = 0
	acX = mf - 48
	if 9 < uint32(acX) {
		sH = acW
		mi = mg
		sI = mf
		goto e1
	}
	acY = acX
	GN = acW
	mh = mg
	acZ = mf
wn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aMf = base.I32_div_u_s(-2147483601-acZ, int32(10))
	if aMf < GN {
		goto wo
	}
	if mh == bT {
		sJ = d5
		goto aH
	}
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(mh+fg))))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = sG
	GQ = mh + 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = GQ
	ac0 = 10
	ac1 = GN*ac0 + acY
	ac2 = sG - 48
	if uint32(ac2) < uint32(ac0) {
		acY = ac2
		GN = ac1
		mh = GQ
		acZ = sG
		goto wn
	}
	sH = ac1
	mi = GQ
	sI = sG
e1:
	if sI == 125 {
		goto wp
	}
	GR = sI
	ac5 = d5
wq:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = cO
	ac6 = base.B2i32(cO < bT)
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(ac6)
	if ac6 == 0 {
		goto bk
	}
	if sw == 0 {
		goto wr
	}
	goto eX
e2:
	goto wj
eZ:
	acT = 10
	acU = GH*acT + acH
	acV = sB - 48
	if uint32(acV) < uint32(acT) {
		hn = GL
		sy = sB
		acH = acV
		GG = acS
		GH = acU
		goto v8
	}
	ex = GL
	sC = sB
	sD = acU
	goto e2
wa:
	acQ = int32(*(*uint8)(unsafe.Add(a, uint32(hn+fg))))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = acQ
	acR = hn + 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = acR
	GL = acR
	sB = acQ
	acS = GG
	goto eZ
v9:
	iU = hn
	acI = sy
	GI = d5
ws:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bT <= iU {
		GK = d5
		goto eY
	}
	if sw == 0 {
		goto wt
	}
	acK = int32(*(*uint8)(unsafe.Add(a, uint32(iU+fg))))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = acK
	acL = iU + 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = acL
	GJ = acL
	sz = acK
	acM = GI
wu:
	if uint32(sz-48) < 10 {
		iU = GJ
		acI = sz
		GI = acM
		goto ws
	}
	ex = GJ
	sC = sz
	sD = 2147483647
	goto e2
wt:
	acJ = 1
	if GI&acJ != 0 {
		GJ = iU
		sz = acI
		acM = acJ
		goto wu
	}
	acO = iU
	goto wb
aH:
	ac4 = 2097152
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ac4
	GR = ac4
	ac5 = sJ
	goto wq
S:
	*(*int32)(unsafe.Add(a, uint32(ak+16))) = sD
	*(*int32)(unsafe.Add(a, uint32(ak+236))) = iV
	GT = 1
	goto bM
wm:
	if mg < bT {
		goto wv
	}
	aMk = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(aMk)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = bT + 1
	iV = 2147483647
	goto S
bN:
	iV = sD
	goto S
ww:
	aMi = int32(*(*uint8)(unsafe.Add(a, uint32(ex+fg))))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aMi
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ex + 1
	goto bN
wk:
	if sC != 125 {
		GS = sC
		adb = d5
		goto wc
	}
	if !(ex < bT) {
		aMe = 0
		*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(aMe)
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(f)+44)) = bT + 1
		goto bN
	}
	if uint32(sv) <= uint32(md) {
		goto ww
	}
	if d5&1 != 0 {
		iV = sD
		goto S
	}
	aMd = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(aMd)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = bT
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2097152
	GM = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = GM
	*(*uint8)(unsafe.Add(a, uint32(f)+69)) = uint8(GM)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ex - GM
	goto bN
wp:
	if mi < bT {
		goto wx
	}
	aMh = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(aMh)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = bT + 1
	iV = sH
	goto S
wy:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = cO
	ac3 = base.B2i32(cO < bT)
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(ac3)
	if ac3 == 0 {
		goto bk
	}
	goto z
wl:
	if d5&1 != 0 {
		goto wy
	}
	sE = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = sE
	*(*uint8)(unsafe.Add(a, uint32(f)+69)) = uint8(sE)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ex - sE
	sJ = sE
	goto aH
wo:
	sF = mh
wz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bT <= sF {
		sJ = d5
		goto aH
	}
	GO = int32(*(*uint8)(unsafe.Add(a, uint32(sF+fg))))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = GO
	GP = sF + 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = GP
	if uint32((GO-48)&255) < 10 {
		sF = GP
		goto wz
	}
	sH = 2147483647
	mi = GP
	sI = GO
	goto e1
wx:
	aMg = int32(*(*uint8)(unsafe.Add(a, uint32(mi+fg))))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aMg
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = mi + 1
	iV = sH
	goto S
wv:
	aMj = int32(*(*uint8)(unsafe.Add(a, uint32(mg+fg))))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aMj
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ex + 2
	iV = 2147483647
	goto S
wr:
	if ac5&1 != 0 {
		GT = 0
		goto bM
	}
	aMl = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(aMl)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = bT
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2097152
	ac7 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ac7
	*(*uint8)(unsafe.Add(a, uint32(f)+69)) = uint8(ac7)
	ac8 = -1
	if 65535 < uint32(GR) {
		goto wA
	}
	ac9 = ac8
wB:
	if GR == 2097152 {
		goto wC
	}
	ada = ac9
wD:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ada + cO
	goto z
wA:
	ac9 = -2
	goto wB
wC:
	ada = ac8
	goto wD
wd:
	if sw != 0 {
		goto eX
	}
	if adb&1 != 0 {
		GT = 0
		goto bM
	}
	aMn = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(aMn)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = bT
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2097152
	adc = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = adc
	*(*uint8)(unsafe.Add(a, uint32(f)+69)) = uint8(adc)
	add = -1
	if 65535 < uint32(GS) {
		goto wE
	}
	ade = add
wF:
	if GS == 2097152 {
		goto wG
	}
	adf = ade
wH:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = adf + cO
	goto z
wE:
	ade = -2
	goto wF
wG:
	adf = add
	goto wH
lz:
	adh = *(*int32)(unsafe.Add(a, uint32(ak)+236))
	adi = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if adi <= adh {
		goto wI
	}
	aMr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+69)))
	if aMr != 0 {
		ar = bh
		as = bi
		at = bj
		au = ak
		av = bk
		aw = bl
		ax = bm
		ay = bn
		az = bo
		aA = bp
		aB = bq
		aC = br
		aD = bs
		aE = bt
		aF = bu
		aG = bv
		aH = bw
		aI = bx
		aJ = by
		goto a
	}
	GW = 13
	goto c5
wI:
	aMq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	sK = adi
	sL = aMq
	sM = adh
	goto bL
lA:
	aMt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	if aMt&1 == 0 {
		o = bh
		p = bi
		q = bj
		l = bV
		d = f
		h = ak
		r = bk
		ag = cw
		s = bl
		t = bm
		u = bn
		v = bo
		w = bp
		x = bq
		y = br
		z = bs
		A = bt
		B = bu
		C = bv
		D = bw
		E = bx
		F = by
		goto L
	}
	goto lB
v3:
	aMy = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if !(uint32(ak) < uint32(aMy)) {
		aMB = *(*int32)(unsafe.Add(a, uint32(f)+28))
		aMC = int32(*(*uint8)(unsafe.Add(a, uint32(aMB+ml))))
		adm = 1
		*(*int32)(unsafe.Add(a, uint32(f)+44)) = ml + adm
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = aMC
		c2 = adm
		c3 = mj
		c4 = mk
		goto g
	}
	aMz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+69)))
	if aMz == 0 {
		aMA = 0
		*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(aMA)
		*(*int32)(unsafe.Add(a, uint32(f)+44)) = sN
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2097152
		sO = 1
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = sO
		*(*uint8)(unsafe.Add(a, uint32(f)+69)) = uint8(sO)
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = ml - sO
		c2 = sO
		c3 = mj
		c4 = mk
		goto g
	}
	c2 = 1
	c3 = mj
	c4 = mk
	goto g
v1:
	aMF = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if !(uint32(ak) < uint32(aMF)) {
		aMI = *(*int32)(unsafe.Add(a, uint32(f)+28))
		aMJ = int32(*(*uint8)(unsafe.Add(a, uint32(aMI+sP))))
		*(*int32)(unsafe.Add(a, uint32(f)+44)) = sP + 1
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = aMJ
		goto v2
	}
	adq = 2
	aMG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+69)))
	if aMG != 0 {
		c2 = adq
		c3 = iW
		c4 = iX
		goto g
	}
	aMH = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(aMH)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = GU
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2097152
	GV = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = GV
	*(*uint8)(unsafe.Add(a, uint32(f)+69)) = uint8(GV)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = sP - GV
	c2 = adq
	c3 = iW
	c4 = iX
	goto g
lC:
	adt = -2
	goto lD
lE:
	adu = ads
	goto lF
k0:
	el = 0
	goto y
c3:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 25
	aNF = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+73)) = uint8(aNF)
	aNG = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	aNH = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	*(*int32)(unsafe.Add(a, uint32(Z)+48)) = aNH
	aef = 0
	*(*uint8)(unsafe.Add(a, uint32(Z)+68)) = uint8(aef)
	aeg = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	*(*int32)(unsafe.Add(a, uint32(Z)+40)) = 2097152
	aeh = -1
	if 65535 < uint32(aeg) {
		goto wJ
	}
	aei = aeh
wK:
	if aeg == 2097152 {
		goto wL
	}
	aej = aei
wM:
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = aNG + aej
	el = aef
	goto y
bj:
	aNw = *(*int32)(unsafe.Add(a, uint32(a9)))
	aNx = *(*int32)(unsafe.Add(a, uint32(aNw)+96))
	m.StepsLeft = b - 1
	aNy = m.T0[aNx].(func(*base.Module, int32) int32)(m, a9)
	a = m.M
	b = m.StepsLeft
	if aNy == 0 {
		el = a9
		goto y
	}
	aNz = *(*int32)(unsafe.Add(a, uint32(a9)))
	aNA = *(*int32)(unsafe.Add(a, uint32(aNz)+92))
	m.StepsLeft = b - 1
	aNB = m.T0[aNA].(func(*base.Module, int32) int32)(m, a9)
	a = m.M
	b = m.StepsLeft
	aNC = *(*int32)(unsafe.Add(a, uint32(aNB)+8))
	aND = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	if aNC != aND {
		el = a9
		goto y
	}
	aNE = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+69)) = uint8(aNE)
	el = a9
	goto y
k2:
	m.StepsLeft = b - 1
	aM3 = Fn2612(m, sQ, 28)
	a = m.M
	b = m.StepsLeft
	G6 = aM3
	goto k4
ap:
	aNb = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+73)))
	if aNb == 0 {
		goto c3
	}
	el = 0
	goto y
wN:
	Hd = base.B2i32(uint32(adE) < uint32(adF))
	goto la
k6:
	Ha = iZ
	goto k7
k8:
	Hb = G8
	Hc = adC
	adD = Ha
wO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adE = int32(*(*uint16)(unsafe.Add(a, uint32(Hc))))
	adF = int32(*(*uint16)(unsafe.Add(a, uint32(Hb))))
	if adE != adF {
		goto wN
	}
	adG = 2
	adH = adD - 1
	if adH != 0 {
		Hb = Hb + adG
		Hc = Hc + adG
		adD = adH
		goto wO
	}
	goto k9
lb:
	mm = adA
	goto lc
ld:
	adI = 4
	goto le
wP:
	if uint32(adO) <= uint32(adN) {
		goto lj
	}
	goto ap
lf:
	Hf = He
	goto lg
lh:
	adM = Hf
	Hg = adL
	Hh = G8
wQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adN = int32(*(*uint16)(unsafe.Add(a, uint32(Hh))))
	adO = int32(*(*uint16)(unsafe.Add(a, uint32(Hg))))
	if adN != adO {
		goto wP
	}
	adP = 2
	adQ = adM - 1
	if adQ != 0 {
		adM = adQ
		Hg = Hg + adP
		Hh = Hh + adP
		goto wQ
	}
	goto li
lk:
	aNc = *(*int32)(unsafe.Add(a, uint32(adR)))
	Hi = aNc
	adT = adS << 2
wR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = Z + 4
	aNd = *(*int32)(unsafe.Add(a, uint32(Hi)))
	aNe = m.G0
	i0 = aNe - 16
	m.G0 = i0
	aNf = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+67)))
	if aNf != 0 {
		goto wS
	}
	adU = 48
wT:
	Hj = *(*int32)(unsafe.Add(a, uint32(gd+adU)))
	*(*int32)(unsafe.Add(a, uint32(i0)+12)) = Hj
	adV = *(*int32)(unsafe.Add(a, uint32(gd)+16))
	if adV == 0 {
		goto wU
	}
	mn = adV
wV:
	adY = *(*int32)(unsafe.Add(a, uint32(mn)+8))
	if adY < Hj {
		goto wW
	}
	ad5 = mn
wX:
	aNp = *(*int32)(unsafe.Add(a, uint32(ad5)))
	ad6 = *(*int32)(unsafe.Add(a, uint32(aNp+aNd<<2-4)))
	m.G0 = i0 + 16
	Hs = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	ad7 = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	if Hs < ad7 {
		goto wY
	}
	aNr = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ad8 = 1
	ad9 = ad7<<(uint(ad8)%32) | ad8
	m.StepsLeft = b - 1
	Ht = Fn11164(m, aNr, ad9, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	Hu = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	if 0 < Hu {
		goto wZ
	}
	Hv = Hu
w0:
	*(*int32)(unsafe.Add(a, uint32(d6)+8)) = ad9
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = Ht
	*(*int32)(unsafe.Add(a, uint32(d6)+12)) = Hv + 1
	*(*int32)(unsafe.Add(a, uint32(Ht+Hv<<2))) = ad6
w1:
	aeb = 4
	aec = adT - aeb
	if aec != 0 {
		Hi = Hi + aeb
		adT = aec
		goto wR
	}
	goto ll
wS:
	adU = 52
	goto wT
wU:
	adW = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	*(*int32)(unsafe.Add(a, uint32(i0)+8)) = adW
	m.StepsLeft = b - 1
	adX = Fn3988(m, adW, i0+12, i0+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gd)+16)) = adX
	mn = adX
	goto wV
w2:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wW:
	i1 = mn
	i2 = mn + 8
	adZ = adY
w3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aNg = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	sT = *(*int32)(unsafe.Add(a, uint32(aNg)))
	aNh = *(*int32)(unsafe.Add(a, uint32(sT)+32))
	if uint32(aNh) <= 27 {
		goto w4
	}
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+4))
	if sU == 0 {
		goto e3
	}
	Hk = *(*int32)(unsafe.Add(a, uint32(sU)+4))
	Hl = (0-Hk)&7 + Hk
	Hm = Hl + 28
	aNj = *(*int32)(unsafe.Add(a, uint32(sU)+8))
	if base.B2i32(uint32(aNj) < uint32(Hm))|base.B2i32(uint32(Hm) < uint32(Hk)) != 0 {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(sU)+4)) = Hm
	if Hl != 0 {
		ge = Hl
		goto w5
	}
e3:
	m.StepsLeft = b - 1
	aNk = Fn2611(m, sT, 28)
	a = m.M
	b = m.StepsLeft
	Hn = aNk
w6:
	if Hn == 0 {
		goto w2
	}
	ge = Hn
w5:
	aA9 = 0
	*(*int64)(unsafe.Add(a, uint32(ge)+12)) = aA9
	*(*int32)(unsafe.Add(a, uint32(ge)+8)) = adZ + 1
	*(*int32)(unsafe.Add(a, uint32(ge)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ge))) = 25409840
	*(*int64)(unsafe.Add(a, uint32(ge)+17)) = aA9
	Ho = *(*int32)(unsafe.Add(a, uint32(i2)))
	ad0 = *(*int32)(unsafe.Add(a, uint32(i1)+4))
	if Ho < ad0 {
		goto w7
	}
	aNm = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	ad1 = 1
	ad2 = ad0<<(uint(ad1)%32) | ad1
	m.StepsLeft = b - 1
	Hp = Fn3989(m, aNm, ad2)
	a = m.M
	b = m.StepsLeft
	Hq = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 0 < Hq {
		goto w8
	}
	Hr = Hq
w9:
	*(*int32)(unsafe.Add(a, uint32(i1)+4)) = ad2
	*(*int32)(unsafe.Add(a, uint32(i1))) = Hp
	*(*int32)(unsafe.Add(a, uint32(i2))) = Hr + 1
	*(*int32)(unsafe.Add(a, uint32(Hp+Hr<<2))) = ge
xa:
	sV = *(*int32)(unsafe.Add(a, uint32(gd)+16))
	ad4 = *(*int32)(unsafe.Add(a, uint32(sV)+8))
	if ad4 < Hj {
		i1 = sV
		i2 = sV + 8
		adZ = ad4
		goto w3
	}
	ad5 = sV
	goto wX
w4:
	m.StepsLeft = b - 1
	aNi = Fn2612(m, sT, 28)
	a = m.M
	b = m.StepsLeft
	Hn = aNi
	goto w6
w7:
	*(*int32)(unsafe.Add(a, uint32(i2))) = Ho + 1
	aNl = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(aNl+Ho<<2))) = ge
	goto xa
w8:
	ad3 = Hq << 2
	if ad3 != 0 {
		goto xb
	}
xc:
	aNo = *(*int32)(unsafe.Add(a, uint32(i2)))
	Hr = aNo
	goto w9
xb:
	aNn = *(*int32)(unsafe.Add(a, uint32(i1)))
	base.MemoryCopy(m, Hp, aNn, ad3)
	goto xc
wY:
	*(*int32)(unsafe.Add(a, uint32(d6)+12)) = Hs + 1
	aNq = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	*(*int32)(unsafe.Add(a, uint32(aNq+Hs<<2))) = ad6
	goto w1
wZ:
	aea = Hu << 2
	if aea != 0 {
		goto xd
	}
xe:
	aNt = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	Hv = aNt
	goto w0
xd:
	aNs = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	base.MemoryCopy(m, Ht, aNs, aea)
	goto xe
wJ:
	aei = -2
	goto wK
wL:
	aej = aeh
	goto wM
iT:
	if uint32(ac) < uint32(pu) {
		goto xf
	}
	aek = 1
	sW = int32(*(*uint16)(unsafe.Add(a, uint32(h8))))
	if base.B2i32(k8&144 == 0)|base.B2i32(eW == aek)|base.B2i32(sW&64512 != 55296) != 0 {
		Hw = sW
		Hx = aek
		goto e4
	}
	ael = int32(*(*uint16)(unsafe.Add(a, uint32(h8)+2)))
	if ael&64512 != 56320 {
		Hw = sW
		Hx = 1
		goto e4
	}
	Hw = sW<<10 + ael - 56613888
	Hx = 2
e4:
	*(*int32)(unsafe.Add(a, uint32(ac)+40)) = Hw
	*(*int32)(unsafe.Add(a, uint32(ac)+48)) = Hx
	goto cJ
xf:
	aNJ = 0
	*(*uint8)(unsafe.Add(a, uint32(ac)+68)) = uint8(aNJ)
	*(*int32)(unsafe.Add(a, uint32(ac)+48)) = eW
	*(*int64)(unsafe.Add(a, uint32(ac)+12)) = -4294967295
	aNK = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+73)) = uint8(aNK)
	goto cJ
m:
	aY3 = m.G0
	gH = aY3 - 1056
	m.G0 = gH
	*(*int32)(unsafe.Add(a, uint32(gH)+16)) = 8402548
	OS = gH + 32
	m.StepsLeft = b - 1
	Fn3720(m, OS, 8452071, gH+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gH)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(gH)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(gH))) = OS
	aY4 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, aY4, 8631474, gH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = OS
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aY1 = m.G0
	gG = aY1 - 1056
	m.G0 = gG
	*(*int32)(unsafe.Add(a, uint32(gG)+16)) = 8487058
	OR = gG + 32
	m.StepsLeft = b - 1
	Fn3720(m, OR, 8452071, gG+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gG)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(gG)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(gG))) = OR
	aY2 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, aY2, 8631474, gG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = OR
	base.Wasm_trap_unreachable()
	for {
	}
xg:
	cf = aO
	cg = aP
	ch = aQ
	bc = 0
	ci = aR
	cA = aS
	aa = aT
	cj = aU
	ck = aV
	cl = aW
	be = aX
	cB = aY
	cm = aZ
	cn = a0
	co = a1
	cp = a2
	cq = a3
	cr = a4
	cs = a5
	ct = a6
	goto c
b:
	goto xg
f:
	switch cQ - 42 {
	case 0:
		goto xh
	case 1:
		goto xi
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		G = bz
		H = bA
		I = bB
		c = e
		n = ce
		J = bC
		ah = cz
		i = al
		K = bD
		L = bE
		N = bF
		O = bG
		P = bH
		Q = bI
		R = bJ
		S = bK
		T = bL
		U = bM
		V = bN
		W = bO
		X = bP
		Y = bQ
		goto H
	case 21:
		goto xj
	default:
	}
	if cQ != 123 {
		G = bz
		H = bA
		I = bB
		c = e
		n = ce
		J = bC
		ah = cz
		i = al
		K = bD
		L = bE
		N = bF
		O = bG
		P = bH
		Q = bI
		R = bJ
		S = bK
		T = bL
		U = bM
		V = bN
		W = bO
		X = bP
		Y = bQ
		goto H
	}
	x8 = m.G0
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	apo = -1
	Oh = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if 65535 < uint32(Oh) {
		goto xk
	}
	app = apo
xl:
	if Oh == 2097152 {
		goto xm
	}
	apq = app
xn:
	cK = j1 + apq
	aL = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if j1 < aL {
		goto xo
	}
xp:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 2097152
	Ok = 2097152
xq:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cK
	aYh = base.B2i32(cK < aL)
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(aYh)
	if cK < aL {
		goto xr
	}
bO:
	aYx = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(aYx)
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aL + 1
T:
	aqp = 0
xs:
	if aqp == 0 {
		goto xt
	}
	aqq = *(*int32)(unsafe.Add(a, uint32(al)+236))
	aqr = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if aqq < aqr {
		goto xu
	}
	aYz = *(*int32)(unsafe.Add(a, uint32(e)+36))
	op = aqq
	oq = aYz
	or = aqr
bP:
	if oq != 63 {
		ke = op
		aqw = oq
		kf = or
		goto e5
	}
	aYA = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aYB = *(*int32)(unsafe.Add(a, uint32(e)+32))
	os = op
	ot = aYB
	ou = or
	kd = aYA
xv:
	if ot <= kd {
		goto xw
	}
	aYC = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if uint32(aYC) <= uint32(al) {
		goto xx
	}
	aYD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if aYD == 0 {
		goto xy
	}
	c9 = 1
	da = os
	db = ou
h:
	aYT = *(*int32)(unsafe.Add(a, uint32(e)+56))
	m.StepsLeft = b - 1
	aYU = Fn4290(m, ce, db, da, aYT, c9)
	a = m.M
	b = m.StepsLeft
	if aYU != 0 {
		goto xz
	}
	aYV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if aYV != 0 {
		aO = bz
		aP = bA
		aQ = bB
		aR = bC
		aS = al
		aT = bD
		aU = bE
		aV = bF
		aW = bG
		aX = bH
		aY = bI
		aZ = bJ
		a0 = bK
		a1 = bL
		a2 = bM
		a3 = bN
		a4 = bO
		a5 = bP
		a6 = bQ
		goto b
	}
	OQ = 15
e6:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = OQ
	aYW = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+69)) = uint8(aYW)
	aYX = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(aYX)
	aqC = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 2097152
	aYY = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aYZ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aYZ
	aqD = -1
	if 65535 < uint32(aqC) {
		goto xA
	}
	aqE = aqD
xB:
	if aqC == 2097152 {
		goto xC
	}
	aqF = aqE
xD:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aYY + aqF
	cf = bz
	cg = bA
	ch = bB
	bc = 0
	ci = bC
	cA = al
	aa = bD
	cj = bE
	ck = bF
	cl = bG
	be = bH
	cB = bI
	cm = bJ
	cn = bK
	co = bL
	cp = bM
	cq = bN
	cr = bO
	cs = bP
	ct = bQ
	goto c
bQ:
	N6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	aX0 = int32(*(*uint8)(unsafe.Add(a, uint32(N6+9))))
	*(*uint8)(unsafe.Add(a, uint32(n7)+40)) = uint8(aX0)
	ao7 = N6 + 4
	m.StepsLeft = b - 1
	Fn4282(m, ao7, NP)
	a = m.M
	b = m.StepsLeft
	aX1 = *(*int32)(unsafe.Add(a, uint32(n7)+36))
	bz = NM
	bA = NN
	bB = NO
	cQ = aX1
	e = n7
	ce = ao7
	bC = NQ
	cz = N6
	al = NR
	bD = NS
	bE = NT
	bF = NU
	bG = NV
	bH = NW
	bI = NX
	bJ = NY
	bK = NZ
	bL = N0
	bM = N1
	bN = N2
	bO = N3
	bP = N4
	bQ = N5
	goto f
e7:
	aXI = m.G0
	jX = aXI - 16
	m.G0 = jX
	aXJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+67)))
	if aXJ != 0 {
		goto xE
	}
	aoV = 48
xF:
	ND = *(*int32)(unsafe.Add(a, uint32(c+aoV)))
	*(*int32)(unsafe.Add(a, uint32(jX)+12)) = ND
	aoW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aoW == 0 {
		goto xG
	}
	n6 = aoW
xH:
	aoZ = *(*int32)(unsafe.Add(a, uint32(n6)+8))
	if aoZ < ND {
		goto xI
	}
	ao6 = n6
xJ:
	aXT = *(*int32)(unsafe.Add(a, uint32(ao6)))
	xU = *(*int32)(unsafe.Add(a, uint32(aXT+i5<<2-4)))
	m.G0 = jX + 16
	*(*int32)(unsafe.Add(a, uint32(xU)+4)) = d8
	aXU = *(*int32)(unsafe.Add(a, uint32(d8)))
	aXV = *(*int32)(unsafe.Add(a, uint32(aXU)+28))
	m.StepsLeft = b - 1
	aXW = m.T0[aXV].(func(*base.Module, int32) int32)(m, d8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(xU)+12)) = aXW
	aXX = *(*int32)(unsafe.Add(a, uint32(d8)))
	aXY = *(*int32)(unsafe.Add(a, uint32(aXX)+32))
	m.StepsLeft = b - 1
	aXZ = m.T0[aXY].(func(*base.Module, int32) int32)(m, d8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(xU)+16)) = aXZ
	NM = G
	NN = H
	NO = I
	NP = xU
	n7 = c
	NQ = J
	NR = i
	NS = K
	NT = L
	NU = N
	NV = O
	NW = P
	NX = Q
	NY = R
	NZ = S
	N0 = T
	N1 = U
	N2 = V
	N3 = W
	N4 = X
	N5 = Y
	goto bQ
U:
	aXH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aXH != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	goto e7
bR:
	aXC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aXC != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23
	aXD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aXD)
	aXE = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aXE)
	aoR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	aXF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aXG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aXG
	aoS = -1
	if 65535 < uint32(aoR) {
		goto xK
	}
	aoT = aoS
xL:
	if aoR == 2097152 {
		goto xM
	}
	aoU = aoT
xN:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aXF + aoU
	goto U
xO:
	aXq = int32(*(*uint8)(unsafe.Add(a, uint32(sX))))
	aXr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xP = *(*int32)(unsafe.Add(a, uint32(aXr)))
	aXs = *(*int32)(unsafe.Add(a, uint32(xP)+32))
	if uint32(aXs) <= 19 {
		goto xP
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)+4))
	if xQ == 0 {
		goto e8
	}
	Nz = *(*int32)(unsafe.Add(a, uint32(xQ)+4))
	NA = (0-Nz)&7 + Nz
	NB = NA + 20
	aXu = *(*int32)(unsafe.Add(a, uint32(xQ)+8))
	if base.B2i32(uint32(aXu) < uint32(NB))|base.B2i32(uint32(NB) < uint32(Nz)) != 0 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(xQ)+4)) = NB
	if NA != 0 {
		hT = NA
		goto xQ
	}
e8:
	m.StepsLeft = b - 1
	aXv = Fn2611(m, xP, 20)
	a = m.M
	b = m.StepsLeft
	NC = aXv
xR:
	if NC == 0 {
		goto m
	}
	hT = NC
xQ:
	*(*uint8)(unsafe.Add(a, uint32(hT)+8)) = uint8(aXq)
	*(*int32)(unsafe.Add(a, uint32(hT)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(hT))) = 25410004
	aXw = *(*int32)(unsafe.Add(a, uint32(d8)))
	aXx = *(*int32)(unsafe.Add(a, uint32(aXw)+28))
	m.StepsLeft = b - 1
	aXy = m.T0[aXx].(func(*base.Module, int32) int32)(m, d8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(hT)+12)) = aXy
	aXz = *(*int32)(unsafe.Add(a, uint32(d8)))
	aXA = *(*int32)(unsafe.Add(a, uint32(aXz)+32))
	m.StepsLeft = b - 1
	aXB = m.T0[aXA].(func(*base.Module, int32) int32)(m, d8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(hT)+16)) = aXB
	NM = G
	NN = H
	NO = I
	NP = hT
	n7 = c
	NQ = J
	NR = i
	NS = K
	NT = L
	NU = N
	NV = O
	NW = P
	NX = Q
	NY = R
	NZ = S
	N0 = T
	N1 = U
	N2 = V
	N3 = W
	N4 = X
	N5 = Y
	goto bQ
xS:
	aXh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aXi = *(*int32)(unsafe.Add(a, uint32(ah+176)))
	aXj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xN = *(*int32)(unsafe.Add(a, uint32(aXj)))
	aXk = *(*int32)(unsafe.Add(a, uint32(xN)+32))
	if uint32(aXk) <= 27 {
		goto xT
	}
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+4))
	if xO == 0 {
		goto e9
	}
	Nv = *(*int32)(unsafe.Add(a, uint32(xO)+4))
	Nw = (0-Nv)&7 + Nv
	Nx = Nw + 28
	aXm = *(*int32)(unsafe.Add(a, uint32(xO)+8))
	if base.B2i32(uint32(aXm) < uint32(Nx))|base.B2i32(uint32(Nx) < uint32(Nv)) != 0 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(xO)+4)) = Nx
	if Nw != 0 {
		fL = Nw
		goto xU
	}
e9:
	m.StepsLeft = b - 1
	aXn = Fn2611(m, xN, 28)
	a = m.M
	b = m.StepsLeft
	Ny = aXn
xV:
	if Ny == 0 {
		goto m
	}
	fL = Ny
xU:
	aXo = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(fL)+24)) = aXo
	*(*int32)(unsafe.Add(a, uint32(fL)+20)) = aXi
	*(*int32)(unsafe.Add(a, uint32(fL)+16)) = i5
	*(*int32)(unsafe.Add(a, uint32(fL)+12)) = aXh - i5
	*(*uint8)(unsafe.Add(a, uint32(fL)+8)) = uint8(base.B2i32(aeu == 2))
	*(*int32)(unsafe.Add(a, uint32(fL)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(fL))) = 25410168
	aXp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aXp + 1
	NM = G
	NN = H
	NO = I
	NP = fL
	n7 = c
	NQ = J
	NR = i
	NS = K
	NT = L
	NU = N
	NV = O
	NW = P
	NX = Q
	NY = R
	NZ = S
	N0 = T
	N1 = U
	N2 = V
	N3 = W
	N4 = X
	N5 = Y
	goto bQ
i3:
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	xE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if n4 < xE {
		goto xW
	}
	aW9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aW9)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = xE + 1
bS:
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Nu = *(*int32)(unsafe.Add(a, uint32(ah)+180))
	if n5 != Nu {
		goto xX
	}
fa:
	m.StepsLeft = b - 1
	Fn4289(m, n)
	a = m.M
	b = m.StepsLeft
	goto I
iX:
	aW1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aW1 != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 11
	aoH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aoH)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	aoI = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aoI)
	aW2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aW3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aW3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW2 - aoH
	cf = G
	cg = H
	ch = I
	bc = aoI
	ci = J
	cA = i
	aa = K
	cj = L
	ck = N
	cl = O
	be = P
	cB = Q
	cm = R
	cn = S
	co = T
	cp = U
	cq = V
	cr = W
	cs = X
	ct = Y
	goto c
i1:
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	xs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if nZ < xs {
		goto xY
	}
	aWG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aWG)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = xs + 1
bT:
	aWH = int32(*(*uint8)(unsafe.Add(a, uint32(sX))))
	aWI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xv = *(*int32)(unsafe.Add(a, uint32(aWI)))
	aWJ = *(*int32)(unsafe.Add(a, uint32(xv)+32))
	if uint32(aWJ) <= 7 {
		goto xZ
	}
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+4))
	if xw == 0 {
		goto fb
	}
	Nd = *(*int32)(unsafe.Add(a, uint32(xw)+4))
	Ne = (0-Nd)&7 + Nd
	Nf = Ne + 8
	aWL = *(*int32)(unsafe.Add(a, uint32(xw)+8))
	if base.B2i32(uint32(aWL) < uint32(Nf))|base.B2i32(uint32(Nf) < uint32(Nd)) != 0 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(xw)+4)) = Nf
	if Ne != 0 {
		xx = Ne
		goto x0
	}
fb:
	m.StepsLeft = b - 1
	aWM = Fn2611(m, xv, 8)
	a = m.M
	b = m.StepsLeft
	Ng = aWM
x1:
	if Ng == 0 {
		goto m
	}
	xx = Ng
x0:
	aoy = 0
	*(*int32)(unsafe.Add(a, uint32(xx)+4)) = base.B2i32(aWH&4 == aoy)
	*(*int32)(unsafe.Add(a, uint32(xx))) = 25409184
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(aoy)
	m.StepsLeft = b - 1
	Fn4274(m, d7)
	a = m.M
	b = m.StepsLeft
	aoz = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aWN = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aoz == aWN {
		goto x2
	}
	aoG = aoz
x3:
	Np = aoG + 1
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Np
	if Np == 0 {
		goto k
	}
	aWZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(aWZ+Np<<2-4))) = xx
	aW0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+66)) = uint8(aW0)
	goto I
iU:
	nU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	xg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if nU < xg {
		goto x4
	}
	aWg = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aWg)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = xg + 1
bU:
	aWh = int32(*(*uint8)(unsafe.Add(a, uint32(sX))))
	aWi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xj = *(*int32)(unsafe.Add(a, uint32(aWi)))
	aWj = *(*int32)(unsafe.Add(a, uint32(xj)+32))
	if uint32(aWj) <= 7 {
		goto x5
	}
	xk = *(*int32)(unsafe.Add(a, uint32(xj)+4))
	if xk == 0 {
		goto fc
	}
	MW = *(*int32)(unsafe.Add(a, uint32(xk)+4))
	MX = (0-MW)&7 + MW
	MY = MX + 8
	aWl = *(*int32)(unsafe.Add(a, uint32(xk)+8))
	if base.B2i32(uint32(aWl) < uint32(MY))|base.B2i32(uint32(MY) < uint32(MW)) != 0 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(xk)+4)) = MY
	if MX != 0 {
		xl = MX
		goto x6
	}
fc:
	m.StepsLeft = b - 1
	aWm = Fn2611(m, xj, 8)
	a = m.M
	b = m.StepsLeft
	MZ = aWm
x7:
	if MZ == 0 {
		goto m
	}
	xl = MZ
x6:
	if aWh&4 != 0 {
		goto x8
	}
	aom = 3
x9:
	*(*int32)(unsafe.Add(a, uint32(xl)+4)) = aom
	*(*int32)(unsafe.Add(a, uint32(xl))) = 25409184
	aWn = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(aWn)
	m.StepsLeft = b - 1
	Fn4274(m, d7)
	a = m.M
	b = m.StepsLeft
	aon = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aWo = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aon == aWo {
		goto ya
	}
	aou = aon
yb:
	M8 = aou + 1
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = M8
	if M8 == 0 {
		goto k
	}
	aWA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(aWA+M8<<2-4))) = xl
	goto I
iY:
	nT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	w8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if nT < w8 {
		goto yc
	}
	aVQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aVQ)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w8 + 1
bV:
	an7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+236)) = an7
	xb = *(*int32)(unsafe.Add(a, uint32(an7)))
	aVR = *(*int32)(unsafe.Add(a, uint32(xb)+32))
	if uint32(aVR) <= 11 {
		goto yd
	}
	xc = *(*int32)(unsafe.Add(a, uint32(xb)+4))
	if xc == 0 {
		goto fd
	}
	MD = *(*int32)(unsafe.Add(a, uint32(xc)+4))
	ME = (0-MD)&7 + MD
	MF = ME + 12
	aVT = *(*int32)(unsafe.Add(a, uint32(xc)+8))
	if base.B2i32(uint32(aVT) < uint32(MF))|base.B2i32(uint32(MF) < uint32(MD)) != 0 {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(xc)+4)) = MF
	if ME != 0 {
		cJ = ME
		goto ye
	}
fd:
	m.StepsLeft = b - 1
	aVU = Fn2611(m, xb, 12)
	a = m.M
	b = m.StepsLeft
	MG = aVU
yf:
	if MG == 0 {
		goto yg
	}
	cJ = MG
ye:
	aVV = *(*int32)(unsafe.Add(a, uint32(i+236)))
	MH = *(*int32)(unsafe.Add(a, uint32(i+16)))
	MI = 0
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = MI
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = MH
	*(*int32)(unsafe.Add(a, uint32(cJ))) = MI
	if MI < MH {
		goto yh
	}
	an8 = 0
yi:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = an8
	aVX = int32(*(*uint8)(unsafe.Add(a, uint32(sX))))
	if aVX&32 != 0 {
		goto yj
	}
	an9 = 46
yk:
	aVY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn4079(m, an9, cJ, 0, aVY)
	a = m.M
	b = m.StepsLeft
	aoa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xd = *(*int32)(unsafe.Add(a, uint32(aoa)))
	aVZ = *(*int32)(unsafe.Add(a, uint32(xd)+32))
	if uint32(aVZ) <= 15 {
		goto yl
	}
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+4))
	if xe == 0 {
		goto fe
	}
	MJ = *(*int32)(unsafe.Add(a, uint32(xe)+4))
	MK = (0-MJ)&7 + MJ
	ML = MK + 16
	aV1 = *(*int32)(unsafe.Add(a, uint32(xe)+8))
	if base.B2i32(uint32(aV1) < uint32(ML))|base.B2i32(uint32(ML) < uint32(MJ)) != 0 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(xe)+4)) = ML
	if MK != 0 {
		fK = MK
		goto ym
	}
fe:
	m.StepsLeft = b - 1
	aV2 = Fn2611(m, xd, 16)
	a = m.M
	b = m.StepsLeft
	MM = aV2
yn:
	if MM == 0 {
		goto m
	}
	fK = MM
ym:
	xf = 0
	*(*int32)(unsafe.Add(a, uint32(fK)+12)) = xf
	*(*uint16)(unsafe.Add(a, uint32(fK)+8)) = uint16(xf)
	*(*int32)(unsafe.Add(a, uint32(fK)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(fK))) = 25409020
	aV3 = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if aV3 == xf {
		goto yo
	}
	MQ = xf
yp:
	if MQ&21 != 4 {
		goto ff
	}
	aog = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if 0 < aog {
		goto yq
	}
yr:
	*(*int32)(unsafe.Add(a, uint32(fK)+12)) = MQ | 16
ff:
	m.StepsLeft = b - 1
	Fn4277(m, n, fK)
	a = m.M
	b = m.StepsLeft
	aWa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bz = G
	bA = H
	bB = I
	cQ = aWa
	e = c
	ce = n
	bC = J
	cz = ah
	al = i
	bD = K
	bE = L
	bF = N
	bG = O
	bH = P
	bI = Q
	bJ = R
	bK = S
	bL = T
	bM = U
	bN = V
	bO = W
	bP = X
	bQ = Y
	goto f
iV:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ah+9))))
	wc = *(*int32)(unsafe.Add(a, uint32(ah+176)))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if gz < aj {
		goto ys
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	Mb = aj + 1
yt:
	aVg = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aVg)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Mb
	w3 = 2097152
	w4 = Mb
bW:
	anO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if anO < 32767 {
		goto yu
	}
	aVu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aVu != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	Mo = w3
	anP = w4
yv:
	anQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(anQ)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 21
	aVv = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aVv)
	anR = -1
	if 65535 < uint32(Mo) {
		goto yw
	}
	anS = anR
yx:
	if Mo == 2097152 {
		goto yy
	}
	anT = anS
yz:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = anT + anP
	cf = G
	cg = H
	ch = I
	bc = anQ
	ci = J
	cA = i
	aa = K
	cj = L
	ck = N
	cl = O
	be = P
	cB = Q
	cm = R
	cn = S
	co = T
	cp = U
	cq = V
	cr = W
	cs = X
	ct = Y
	goto c
aI:
	aVa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bz = G
	bA = H
	bB = I
	cQ = aVa
	e = c
	ce = n
	bC = J
	cz = ah
	al = i
	bD = K
	bE = L
	bF = N
	bG = O
	bH = P
	bI = Q
	bJ = R
	bK = S
	bL = T
	bM = U
	bN = V
	bO = W
	bP = X
	bQ = Y
	goto f
iZ:
	m.StepsLeft = b - 1
	Fn4307(m, i+16, c)
	a = m.M
	b = m.StepsLeft
	aU2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aU2 != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	amb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aU3 = *(*int32)(unsafe.Add(a, uint32(amb)))
	aU4 = *(*int32)(unsafe.Add(a, uint32(aU3)+72))
	m.StepsLeft = b - 1
	aU5 = m.T0[aU4].(func(*base.Module, int32) int32)(m, amb)
	a = m.M
	b = m.StepsLeft
	L5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aU5 != 0 {
		goto yA
	}
	m.StepsLeft = b - 1
	Fn4280(m, n, L5)
	a = m.M
	b = m.StepsLeft
	goto aI
i0:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aPP = base.B2i32(ap <= ai)
	if ap <= ai {
		gk = 2097152
		goto aJ
	}
	aha = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ahb = 1
	mL = int32(*(*uint16)(unsafe.Add(a, uint32(aha+ai<<(uint(ahb)%32)))))
	aPQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aPR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	ahc = 0
	if (aPQ|base.B2i32(aPR&144 != ahc))&ahb == ahc {
		gk = mL
		goto aJ
	}
	ahd = ai + 1
	if base.B2i32(mL&64512 != 55296)|base.B2i32(ap <= ahd) != 0 {
		gk = mL
		goto aJ
	}
	ahe = int32(*(*uint16)(unsafe.Add(a, uint32(aha+ahd<<1))))
	if ahe&64512 != 56320 {
		gk = mL
		goto aJ
	}
	gk = mL<<10 + ahe - 56613888
aJ:
	aPS = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if aPS != 1 {
		goto fg
	}
	aPT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if aPT&144 == 0 {
		goto yB
	}
yC:
	switch gk - 48 {
	case 0:
		dP = ap
		fv = ai
		goto aK
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto fh
	case 10, 11, 12, 13, 14, 15, 16, 19, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 36, 37, 38, 40, 41, 43, 44, 45, 46, 47, 48, 49, 51, 53, 54, 55, 56, 57, 58, 60, 61, 62, 63, 65, 66, 68, 69, 70, 72, 73:
		goto aL
	case 17:
		goto yD
	case 18:
		goto fi
	case 20, 35, 39, 52, 67, 71:
		goto fj
	case 32, 64:
		goto fk
	case 42:
		goto yE
	case 50:
		goto fl
	case 59:
		goto fm
	case 74:
		Ja = 3
		goto bX
	default:
	}
	if gk == 2097152 {
		goto fn
	}
aL:
	m.StepsLeft = b - 1
	aTi = Fn4263(m, c, 1)
	a = m.M
	b = m.StepsLeft
	aTj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aTj != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	aTk = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(aTk)
	m.StepsLeft = b - 1
	Fn4273(m, d7, aTi)
	a = m.M
	b = m.StepsLeft
	aTl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bz = G
	bA = H
	bB = I
	cQ = aTl
	e = c
	ce = n
	bC = J
	cz = ah
	al = i
	bD = K
	bE = L
	bF = N
	bG = O
	bH = P
	bI = Q
	bJ = R
	bK = S
	bL = T
	bM = U
	bN = V
	bO = W
	bP = X
	bQ = Y
	goto f
fo:
	aPO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aPO)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ag9
	goto H
yF:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	ag9 = tH + 1
	goto fo
yG:
	aPM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aPN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	ag6 = 0
	I8 = 1
	tI = mK + I8
	ag7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	tJ = int32(*(*uint16)(unsafe.Add(a, uint32(ag7+mK<<(uint(I8)%32)))))
	if base.B2i32((aPM|base.B2i32(aPN&144 != ag6))&I8 == ag6)|base.B2i32(tH <= tI)|base.B2i32(tJ&64512 != 55296) != 0 {
		tK = tJ
		I9 = tI
		goto fp
	}
	ag8 = int32(*(*uint16)(unsafe.Add(a, uint32(ag7+tI<<1))))
	if ag8&64512 != 56320 {
		tK = tJ
		I9 = tI
		goto fp
	}
	tK = tJ<<10 + ag8 - 56613888
	I9 = mK + 2
fp:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = tK
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = I9
	bz = G
	bA = H
	bB = I
	cQ = tK
	e = c
	ce = n
	bC = J
	cz = ah
	al = i
	bD = K
	bE = L
	bF = N
	bG = O
	bH = P
	bI = Q
	bJ = R
	bK = S
	bL = T
	bM = U
	bN = V
	bO = W
	bP = X
	bQ = Y
	goto f
fq:
	aPI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aPI != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	aPJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aPJ)
	ag1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(ag1)
	ag2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	aPK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aPL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aPL
	ag3 = -1
	if 65535 < uint32(ag2) {
		goto yH
	}
	ag4 = ag3
yI:
	if ag2 == 2097152 {
		goto yJ
	}
	ag5 = ag4
yK:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aPK + ag5
	cf = G
	cg = H
	ch = I
	bc = ag1
	ci = J
	cA = i
	aa = K
	cj = L
	ck = N
	cl = O
	be = P
	cB = Q
	cm = R
	cn = S
	co = T
	cp = U
	cq = V
	cr = W
	cs = X
	ct = Y
	goto c
bc:
	aPF = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(aPF)
	m.StepsLeft = b - 1
	Fn4273(m, d7, I7)
	a = m.M
	b = m.StepsLeft
	mK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	tH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if tH <= mK {
		goto yF
	}
	aPG = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(aPG) <= uint32(i) {
		goto yG
	}
	aPH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aPH != 0 {
		goto aI
	}
	agW = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = agW
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(agW)
	agX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	agY = -1
	if 65535 < uint32(agX) {
		goto yL
	}
	agZ = agY
yM:
	if agX == 2097152 {
		goto yN
	}
	ag0 = agZ
yO:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag0 + mK
	ag9 = tH
	goto fo
cK:
	aPC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if aPC&144 != 0 {
		goto fq
	}
	aPD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if aPD&1 != 0 {
		goto fq
	}
	aPE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	I7 = aPE
	goto bc
i2:
	afP = i + 16
	tj = m.G0
	je = *(*int32)(unsafe.Add(a, uint32(c)+44))
	afQ = -1
	IF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if 65535 < uint32(IF) {
		goto yP
	}
	afR = afQ
yQ:
	if IF == 2097152 {
		goto yR
	}
	afS = afR
yS:
	cH = je + afS
	aK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if je < aK {
		goto yT
	}
yU:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	II = 2097152
yV:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cH
	aPf = base.B2i32(cH < aK)
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aPf)
	if cH < aK {
		goto yW
	}
bY:
	aPv = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aPv)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aK + 1
V:
	agR = 0
yX:
	aPx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aPx != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	if agR == 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 11
	aPy = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aPy)
	aPz = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aPz)
	agS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	aPA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aPB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aPB
	agT = -1
	if 65535 < uint32(agS) {
		goto yY
	}
	agU = agT
yZ:
	if agS == 2097152 {
		goto y0
	}
	agV = agU
y1:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aPA + agV
	aO = G
	aP = H
	aQ = I
	aR = J
	aS = i
	aT = K
	aU = L
	aV = N
	aW = O
	aX = P
	aY = Q
	aZ = R
	a0 = S
	a1 = T
	a2 = U
	a3 = V
	a4 = W
	a5 = X
	a6 = Y
	goto b
iW:
	aNW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aNW == 0 {
		goto y2
	}
	mo = *(*int32)(unsafe.Add(a, uint32(c)+44))
	sZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if mo < sZ {
		goto y3
	}
	aN5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aN5)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = sZ + 1
bZ:
	m.StepsLeft = b - 1
	d8 = Fn4272(m, n)
	a = m.M
	b = m.StepsLeft
	i5 = *(*int32)(unsafe.Add(a, uint32(ah+180)))
	aeu = *(*int32)(unsafe.Add(a, uint32(ah+172)))
	switch aeu - 1 {
	case 0:
		goto y4
	default:
		goto xS
	case 3:
		goto xO
	}
i4:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	aen = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aen)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	aeo = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aeo)
	aNT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aNU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aNU
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aNT - aen
	cf = G
	cg = H
	ch = I
	bc = aeo
	ci = J
	cA = i
	aa = K
	cj = L
	ck = N
	cl = O
	be = P
	cB = Q
	cm = R
	cn = S
	co = T
	cp = U
	cq = V
	cr = W
	cs = X
	ct = Y
	goto c
y2:
	aNX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aNX != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	aep = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aep)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	aeq = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aeq)
	aNY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aNZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aNZ
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aNY - aep
	cf = G
	cg = H
	ch = I
	bc = aeq
	ci = J
	cA = i
	aa = K
	cj = L
	ck = N
	cl = O
	be = P
	cB = Q
	cm = R
	cn = S
	co = T
	cp = U
	cq = V
	cr = W
	cs = X
	ct = Y
	goto c
y3:
	aN0 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(i) < uint32(aN0) {
		goto y5
	}
	aN3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aN4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	aer = 0
	HB = 1
	s0 = mo + HB
	aes = *(*int32)(unsafe.Add(a, uint32(c)+28))
	s1 = int32(*(*uint16)(unsafe.Add(a, uint32(aes+mo<<(uint(HB)%32)))))
	if base.B2i32((aN3|base.B2i32(aN4&144 != aer))&HB == aer)|base.B2i32(sZ <= s0)|base.B2i32(s1&64512 != 55296) != 0 {
		HC = s1
		HD = s0
		goto fr
	}
	aet = int32(*(*uint16)(unsafe.Add(a, uint32(aes+s0<<1))))
	if aet&64512 != 56320 {
		HC = s1
		HD = s0
		goto fr
	}
	HC = s1<<10 + aet - 56613888
	HD = mo + 2
fr:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = HC
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = HD
	goto bZ
y5:
	aN1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aN1 != 0 {
		goto bZ
	}
	aN2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aN2)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = sZ
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	HA = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = HA
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(HA)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = mo - HA
	goto bZ
y4:
	i6 = *(*int32)(unsafe.Add(a, uint32(ah+184)))
	if i6 == 0 {
		goto e7
	}
	aN6 = m.G0
	i7 = aN6 - 16
	m.G0 = i7
	aN7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+67)))
	if aN7 != 0 {
		goto y6
	}
	aev = 48
y7:
	HE = *(*int32)(unsafe.Add(a, uint32(c+aev)))
	*(*int32)(unsafe.Add(a, uint32(i7)+12)) = HE
	aew = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aew == 0 {
		goto y8
	}
	mp = aew
y9:
	aez = *(*int32)(unsafe.Add(a, uint32(mp)+8))
	if aez < HE {
		goto za
	}
	aeG = mp
zb:
	aOh = *(*int32)(unsafe.Add(a, uint32(aeG)))
	HN = *(*int32)(unsafe.Add(a, uint32(aOh+i5<<2-4)))
	m.G0 = i7 + 16
	*(*int32)(unsafe.Add(a, uint32(HN)+20)) = i6
	fh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if fh == 0 {
		goto zc
	}
	aeJ = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	if aeJ == 0 {
		dj = fh
		goto W
	}
	aeK = 4
	aOm = *(*int32)(unsafe.Add(a, uint32(i6+aeK)))
	HS = *(*int32)(unsafe.Add(a, uint32(i6)))
	ja = (aOm - HS) >> 1
	aeL = fh + aeK
	aeM = aeL
	s7 = aeJ
zd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aOn = *(*int32)(unsafe.Add(a, uint32(s7)+16))
	aeN = *(*int32)(unsafe.Add(a, uint32(aOn+20)))
	aOo = *(*int32)(unsafe.Add(a, uint32(aeN+4)))
	aeO = *(*int32)(unsafe.Add(a, uint32(aeN)))
	HT = (aOo - aeO) >> 1
	if ja < HT {
		goto ze
	}
	HU = HT
zf:
	if 0 < HU {
		goto zg
	}
zh:
	HX = base.B2i32(HT < ja)
zi:
	if HX != 0 {
		goto zj
	}
	mq = s7
zk:
	if HX != 0 {
		goto zl
	}
	aeU = 0
zm:
	aeV = *(*int32)(unsafe.Add(a, uint32(s7+aeU)))
	if aeV != 0 {
		aeM = mq
		s7 = aeV
		goto zd
	}
	if mq == aeL {
		dj = fh
		goto W
	}
	aOp = *(*int32)(unsafe.Add(a, uint32(mq)+16))
	aeW = *(*int32)(unsafe.Add(a, uint32(aOp+20)))
	aOq = *(*int32)(unsafe.Add(a, uint32(aeW+4)))
	aeX = *(*int32)(unsafe.Add(a, uint32(aeW)))
	HY = (aOq - aeX) >> 1
	if HY < ja {
		goto zn
	}
	HZ = ja
zo:
	if 0 < HZ {
		goto zp
	}
zq:
	if HY <= ja {
		goto fs
	}
	dj = fh
W:
	afa = *(*int32)(unsafe.Add(a, uint32(ah)))
	if afa != 0 {
		goto zr
	}
zs:
	afi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+236)) = afi
	s8 = *(*int32)(unsafe.Add(a, uint32(afi)))
	aOu = *(*int32)(unsafe.Add(a, uint32(s8)+32))
	if uint32(aOu) <= 11 {
		goto zt
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+4))
	if s9 == 0 {
		goto ft
	}
	Ie = *(*int32)(unsafe.Add(a, uint32(s9)+4))
	If = (0-Ie)&7 + Ie
	Ig = If + 12
	aOw = *(*int32)(unsafe.Add(a, uint32(s9)+8))
	if base.B2i32(uint32(aOw) < uint32(Ig))|base.B2i32(uint32(Ig) < uint32(Ie)) != 0 {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(s9)+4)) = Ig
	if If != 0 {
		jb = If
		goto zu
	}
ft:
	m.StepsLeft = b - 1
	aOx = Fn2611(m, s8, 12)
	a = m.M
	b = m.StepsLeft
	Ih = aOx
zv:
	if Ih == 0 {
		goto zw
	}
	jb = Ih
zu:
	aOy = *(*int32)(unsafe.Add(a, uint32(i+236)))
	Ii = *(*int32)(unsafe.Add(a, uint32(i+16)))
	Ij = 0
	*(*int32)(unsafe.Add(a, uint32(jb)+8)) = Ij
	*(*int32)(unsafe.Add(a, uint32(jb)+4)) = Ii
	*(*int32)(unsafe.Add(a, uint32(jb))) = Ij
	if Ij < Ii {
		goto zx
	}
	afj = 0
zy:
	*(*int32)(unsafe.Add(a, uint32(jb))) = afj
	afk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if afk != 0 {
		goto zz
	}
	afl = dj + 4
	tb = afl
	Iq = afl
fu:
	aOJ = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	tc = *(*int32)(unsafe.Add(a, uint32(aOJ)))
	aOK = *(*int32)(unsafe.Add(a, uint32(tc)+32))
	if uint32(aOK) <= 23 {
		goto zA
	}
	td = *(*int32)(unsafe.Add(a, uint32(tc)+4))
	if td == 0 {
		goto fv
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(td)+4))
	Is = (0-Ir)&7 + Ir
	It = Is + 24
	aOM = *(*int32)(unsafe.Add(a, uint32(td)+8))
	if base.B2i32(uint32(aOM) < uint32(It))|base.B2i32(uint32(It) < uint32(Ir)) != 0 {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(td)+4)) = It
	if Is != 0 {
		gh = Is
		goto zB
	}
fv:
	m.StepsLeft = b - 1
	aON = Fn2611(m, tc, 24)
	a = m.M
	b = m.StepsLeft
	Iu = aON
zC:
	if Iu == 0 {
		goto am
	}
	gh = Iu
zB:
	*(*int32)(unsafe.Add(a, uint32(gh)+20)) = jb
	*(*int32)(unsafe.Add(a, uint32(gh)+16)) = HN
	*(*int32)(unsafe.Add(a, uint32(gh)+8)) = Iq
	*(*int64)(unsafe.Add(a, uint32(gh))) = 0
	*(*int32)(unsafe.Add(a, uint32(tb))) = gh
	aOO = *(*int32)(unsafe.Add(a, uint32(dj)))
	afG = *(*int32)(unsafe.Add(a, uint32(aOO)))
	if afG != 0 {
		goto zD
	}
	mt = gh
zE:
	te = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	aOQ = base.B2i32(te == mt)
	*(*uint8)(unsafe.Add(a, uint32(mt)+12)) = uint8(aOQ)
	if te == mt {
		goto aM
	}
	tf = mt
zF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(tf)+8))
	aOR = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+12)))
	if aOR != 0 {
		goto aM
	}
	ey = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	tg = *(*int32)(unsafe.Add(a, uint32(ey)))
	if tg == cb {
		goto zG
	}
	if tg == 0 {
		goto fw
	}
	aO0 = int32(*(*uint8)(unsafe.Add(a, uint32(tg)+12)))
	if aO0 != 0 {
		goto fw
	}
	afI = tg
zH:
	afJ = 1
	*(*uint8)(unsafe.Add(a, uint32(cb)+12)) = uint8(afJ)
	*(*uint8)(unsafe.Add(a, uint32(ey)+12)) = uint8(base.B2i32(te == ey))
	*(*uint8)(unsafe.Add(a, uint32(afI)+12)) = uint8(afJ)
	if ey != te {
		tf = ey
		goto zF
	}
aM:
	aO7 = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = aO7 + 1
	IA = gh
fx:
	ez = *(*int32)(unsafe.Add(a, uint32(IA)+20))
	IB = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	afL = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	if IB < afL {
		goto zI
	}
	aO9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	afM = 1
	afN = afL<<(uint(afM)%32) | afM
	m.StepsLeft = b - 1
	IC = Fn11164(m, aO9, afN, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	ID = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	if 0 < ID {
		goto zJ
	}
	IE = ID
zK:
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = afN
	*(*int32)(unsafe.Add(a, uint32(ez))) = IC
	*(*int32)(unsafe.Add(a, uint32(ez)+8)) = IE + 1
	*(*int32)(unsafe.Add(a, uint32(IC+IE<<2))) = i5
	goto U
y6:
	aev = 52
	goto y7
y8:
	aex = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(i7)+8)) = aex
	m.StepsLeft = b - 1
	aey = Fn3988(m, aex, i7+12, i7+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aey
	mp = aey
	goto y9
zL:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
za:
	i8 = mp
	i9 = mp + 8
	aeA = aez
zM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s2 = *(*int32)(unsafe.Add(a, uint32(aN8)))
	aN9 = *(*int32)(unsafe.Add(a, uint32(s2)+32))
	if uint32(aN9) <= 27 {
		goto zN
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+4))
	if s3 == 0 {
		goto fy
	}
	HF = *(*int32)(unsafe.Add(a, uint32(s3)+4))
	HG = (0-HF)&7 + HF
	HH = HG + 28
	aOb = *(*int32)(unsafe.Add(a, uint32(s3)+8))
	if base.B2i32(uint32(aOb) < uint32(HH))|base.B2i32(uint32(HH) < uint32(HF)) != 0 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(s3)+4)) = HH
	if HG != 0 {
		gf = HG
		goto zO
	}
fy:
	m.StepsLeft = b - 1
	aOc = Fn2611(m, s2, 28)
	a = m.M
	b = m.StepsLeft
	HI = aOc
zP:
	if HI == 0 {
		goto zL
	}
	gf = HI
zO:
	aBb = 0
	*(*int64)(unsafe.Add(a, uint32(gf)+12)) = aBb
	*(*int32)(unsafe.Add(a, uint32(gf)+8)) = aeA + 1
	*(*int32)(unsafe.Add(a, uint32(gf)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(gf))) = 25409840
	*(*int64)(unsafe.Add(a, uint32(gf)+17)) = aBb
	HJ = *(*int32)(unsafe.Add(a, uint32(i9)))
	aeB = *(*int32)(unsafe.Add(a, uint32(i8)+4))
	if HJ < aeB {
		goto zQ
	}
	aOe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aeC = 1
	aeD = aeB<<(uint(aeC)%32) | aeC
	m.StepsLeft = b - 1
	HK = Fn3989(m, aOe, aeD)
	a = m.M
	b = m.StepsLeft
	HL = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 0 < HL {
		goto zR
	}
	HM = HL
zS:
	*(*int32)(unsafe.Add(a, uint32(i8)+4)) = aeD
	*(*int32)(unsafe.Add(a, uint32(i8))) = HK
	*(*int32)(unsafe.Add(a, uint32(i9))) = HM + 1
	*(*int32)(unsafe.Add(a, uint32(HK+HM<<2))) = gf
zT:
	s4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aeF = *(*int32)(unsafe.Add(a, uint32(s4)+8))
	if aeF < HE {
		i8 = s4
		i9 = s4 + 8
		aeA = aeF
		goto zM
	}
	aeG = s4
	goto zb
zN:
	m.StepsLeft = b - 1
	aOa = Fn2612(m, s2, 28)
	a = m.M
	b = m.StepsLeft
	HI = aOa
	goto zP
zQ:
	*(*int32)(unsafe.Add(a, uint32(i9))) = HJ + 1
	aOd = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(aOd+HJ<<2))) = gf
	goto zT
zR:
	aeE = HL << 2
	if aeE != 0 {
		goto zU
	}
zV:
	aOg = *(*int32)(unsafe.Add(a, uint32(i9)))
	HM = aOg
	goto zS
zU:
	aOf = *(*int32)(unsafe.Add(a, uint32(i8)))
	base.MemoryCopy(m, HK, aOf, aeE)
	goto zV
zc:
	aeH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s5 = *(*int32)(unsafe.Add(a, uint32(aeH)))
	aOi = *(*int32)(unsafe.Add(a, uint32(s5)+32))
	if uint32(aOi) <= 15 {
		goto zW
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+4))
	if s6 == 0 {
		goto fz
	}
	HO = *(*int32)(unsafe.Add(a, uint32(s6)+4))
	HP = (0-HO)&7 + HO
	HQ = HP + 16
	aOk = *(*int32)(unsafe.Add(a, uint32(s6)+8))
	if base.B2i32(uint32(aOk) < uint32(HQ))|base.B2i32(uint32(HQ) < uint32(HO)) != 0 {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(s6)+4)) = HQ
	if HP != 0 {
		gg = HP
		goto zX
	}
fz:
	m.StepsLeft = b - 1
	aOl = Fn2611(m, s5, 16)
	a = m.M
	b = m.StepsLeft
	HR = aOl
zY:
	if HR == 0 {
		goto m
	}
	gg = HR
zX:
	aeI = 0
	*(*int32)(unsafe.Add(a, uint32(gg)+12)) = aeI
	*(*int32)(unsafe.Add(a, uint32(gg)+8)) = aeH
	*(*int32)(unsafe.Add(a, uint32(gg)+4)) = aeI
	*(*int32)(unsafe.Add(a, uint32(gg))) = gg + 4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gg
	dj = gg
	goto W
zW:
	m.StepsLeft = b - 1
	aOj = Fn2612(m, s5, 16)
	a = m.M
	b = m.StepsLeft
	HR = aOj
	goto zY
zZ:
	HX = base.B2i32(uint32(aeQ) < uint32(aeR))
	goto zi
ze:
	HU = ja
	goto zf
zg:
	HV = HS
	aeP = HU
	HW = aeO
z0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aeQ = int32(*(*uint16)(unsafe.Add(a, uint32(HW))))
	aeR = int32(*(*uint16)(unsafe.Add(a, uint32(HV))))
	if aeQ != aeR {
		goto zZ
	}
	aeS = 2
	aeT = aeP - 1
	if aeT != 0 {
		HV = HV + aeS
		aeP = aeT
		HW = HW + aeS
		goto z0
	}
	goto zh
zj:
	mq = aeM
	goto zk
zl:
	aeU = 4
	goto zm
fs:
	ae3 = *(*int32)(unsafe.Add(a, uint32(mq)+20))
	ae4 = *(*int32)(unsafe.Add(a, uint32(ae3)+8))
	if ae4 == 0 {
		dj = fh
		goto W
	}
	ae5 = *(*int32)(unsafe.Add(a, uint32(ah)+196))
	if ae5 == 0 {
		goto bR
	}
	ae6 = *(*int32)(unsafe.Add(a, uint32(ae3)))
	aOr = *(*int32)(unsafe.Add(a, uint32(ah)+192))
	H2 = ae6
z1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H3 = *(*int32)(unsafe.Add(a, uint32(H2)))
	H4 = ae5<<3 - 8
	H5 = aOr
z2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aBc = *(*int64)(unsafe.Add(a, uint32(H5)))
	ae7 = base.I32_wrap_i64(aBc)
	if base.B2i32(ae7 <= H3)&base.B2i32(H3 <= base.I32_wrap_i64(int64(uint64(aBc)>>32))) == 0 {
		goto z3
	}
	ae9 = H2 + 4
	if ae9 != ae6+ae4<<2 {
		H2 = ae9
		goto z1
	}
	dj = fh
	goto W
z4:
	if uint32(aeZ) < uint32(ae0) {
		dj = fh
		goto W
	}
	goto fs
zn:
	HZ = HY
	goto zo
zp:
	aeY = HZ
	H0 = aeX
	H1 = HS
z5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aeZ = int32(*(*uint16)(unsafe.Add(a, uint32(H1))))
	ae0 = int32(*(*uint16)(unsafe.Add(a, uint32(H0))))
	if aeZ != ae0 {
		goto z4
	}
	ae1 = 2
	ae2 = aeY - 1
	if ae2 != 0 {
		aeY = ae2
		H0 = H0 + ae1
		H1 = H1 + ae1
		goto z5
	}
	goto zq
z3:
	if H3 <= ae7 {
		goto bR
	}
	ae8 = 8
	if H4 != 0 {
		H4 = H4 - ae8
		H5 = H5 + ae8
		goto z2
	}
	goto bR
zz:
	afq = *(*int32)(unsafe.Add(a, uint32(HN)+20))
	aOF = *(*int32)(unsafe.Add(a, uint32(afq+4)))
	Ik = *(*int32)(unsafe.Add(a, uint32(afq)))
	mr = (aOF - Ik) >> 1
	d9 = afk
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aOG = *(*int32)(unsafe.Add(a, uint32(d9)+16))
	afr = *(*int32)(unsafe.Add(a, uint32(aOG+20)))
	aOH = *(*int32)(unsafe.Add(a, uint32(afr+4)))
	Il = *(*int32)(unsafe.Add(a, uint32(afr)))
	ms = (aOH - Il) >> 1
	aOI = base.B2i32(ms < mr)
	if ms < mr {
		goto z6
	}
	ta = mr
z7:
	afs = 0
	aft = base.B2i32(ta <= afs)
	if aft == afs {
		goto z8
	}
z9:
	if mr < ms {
		goto fB
	}
Aa:
	if aft == 0 {
		goto Ab
	}
Ac:
	if ms < mr {
		goto fC
	}
	IA = d9
	goto fx
Ad:
	aOA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aOA != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23
	aOB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aOB)
	aOC = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aOC)
	afm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	aOD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aOE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aOE
	afn = -1
	if 65535 < uint32(afm) {
		goto Ae
	}
	afo = afn
Af:
	if afm == 2097152 {
		goto Ag
	}
	afp = afo
Ah:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aOD + afp
	goto U
zr:
	H6 = afa
Ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H7 = *(*int32)(unsafe.Add(a, uint32(H6+184)))
	if H7 == 0 {
		goto fD
	}
	aOs = *(*int32)(unsafe.Add(a, uint32(H7)+4))
	afb = *(*int32)(unsafe.Add(a, uint32(H7)))
	H8 = aOs - afb
	aOt = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	afc = *(*int32)(unsafe.Add(a, uint32(i6)))
	if H8 != aOt-afc {
		goto fD
	}
	H9 = 0
	if H8 == H9 {
		Id = H9
		goto fE
	}
	Ia = afb
	Ib = afc
	afd = H8
Aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	afe = int32(*(*uint8)(unsafe.Add(a, uint32(Ia))))
	aff = int32(*(*uint8)(unsafe.Add(a, uint32(Ib))))
	if afe == aff {
		goto Ak
	}
	Id = afe - aff
fE:
	if Id == 0 {
		goto Ad
	}
fD:
	afh = *(*int32)(unsafe.Add(a, uint32(H6)))
	if afh != 0 {
		H6 = afh
		goto Ai
	}
	goto zs
Ak:
	Ic = 1
	afg = afd - Ic
	if afg != 0 {
		Ia = Ia + Ic
		Ib = Ib + Ic
		afd = afg
		goto Aj
	}
	Id = H9
	goto fE
zw:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
zt:
	m.StepsLeft = b - 1
	aOv = Fn2612(m, s8, 12)
	a = m.M
	b = m.StepsLeft
	Ih = aOv
	goto zv
zx:
	m.StepsLeft = b - 1
	aOz = Fn3989(m, aOy, Ii)
	a = m.M
	b = m.StepsLeft
	afj = aOz
	goto zy
Ae:
	afo = -2
	goto Af
Ag:
	afp = afn
	goto Ah
Al:
	tb = d9 + 4
	Iq = d9
	goto fu
fB:
	afz = *(*int32)(unsafe.Add(a, uint32(d9)))
	if afz != 0 {
		d9 = afz
		goto fA
	}
	tb = d9
	Iq = d9
	goto fu
Am:
	if uint32(afw) <= uint32(afv) {
		goto Aa
	}
	goto fB
z6:
	ta = ms
	goto z7
z8:
	Im = Il
	afu = ta
	In = Ik
An:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	afv = int32(*(*uint16)(unsafe.Add(a, uint32(In))))
	afw = int32(*(*uint16)(unsafe.Add(a, uint32(Im))))
	if afv != afw {
		goto Am
	}
	afx = 2
	afy = afu - 1
	if afy != 0 {
		Im = Im + afx
		afu = afy
		In = In + afx
		goto An
	}
	goto z9
fC:
	afF = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if afF != 0 {
		d9 = afF
		goto fA
	}
	goto Al
Ao:
	if uint32(afB) < uint32(afC) {
		goto fC
	}
	IA = d9
	goto fx
Ab:
	Io = Ik
	afA = ta
	Ip = Il
Ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	afB = int32(*(*uint16)(unsafe.Add(a, uint32(Ip))))
	afC = int32(*(*uint16)(unsafe.Add(a, uint32(Io))))
	if afB != afC {
		goto Ao
	}
	afD = 2
	afE = afA - 1
	if afE != 0 {
		Io = Io + afD
		afA = afE
		Ip = Ip + afD
		goto Ap
	}
	goto Ac
zA:
	m.StepsLeft = b - 1
	aOL = Fn2612(m, tc, 24)
	a = m.M
	b = m.StepsLeft
	Iu = aOL
	goto zC
zD:
	*(*int32)(unsafe.Add(a, uint32(dj))) = afG
	aOP = *(*int32)(unsafe.Add(a, uint32(tb)))
	mt = aOP
	goto zE
Aq:
	fj = *(*int32)(unsafe.Add(a, uint32(cb)))
	if fj != tf {
		goto Ar
	}
	Iy = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	*(*int32)(unsafe.Add(a, uint32(cb))) = Iy
	if Iy != 0 {
		goto As
	}
	mv = ey
At:
	*(*int32)(unsafe.Add(a, uint32(fj)+8)) = mv
	aO2 = *(*int32)(unsafe.Add(a, uint32(mv)))
	if aO2 == cb {
		goto Au
	}
	*(*int32)(unsafe.Add(a, uint32(mv)+4)) = fj
Av:
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = fj
	aO3 = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	afK = fj
	fk = aO3
Aw:
	aO4 = 1
	*(*uint8)(unsafe.Add(a, uint32(afK)+12)) = uint8(aO4)
	aO5 = 0
	*(*uint8)(unsafe.Add(a, uint32(fk)+12)) = uint8(aO5)
	jd = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	Iz = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(fk)+4)) = Iz
	if Iz != 0 {
		goto Ax
	}
Ay:
	ti = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	*(*int32)(unsafe.Add(a, uint32(jd)+8)) = ti
	aO6 = *(*int32)(unsafe.Add(a, uint32(ti)))
	if aO6 == fk {
		goto Az
	}
	*(*int32)(unsafe.Add(a, uint32(ti)+4)) = jd
AA:
	*(*int32)(unsafe.Add(a, uint32(jd))) = fk
	*(*int32)(unsafe.Add(a, uint32(fk)+8)) = jd
	goto aM
fw:
	goto Aq
zG:
	Iv = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	if Iv == 0 {
		goto AB
	}
	aOS = int32(*(*uint8)(unsafe.Add(a, uint32(Iv)+12)))
	if aOS == 0 {
		afI = Iv
		goto zH
	}
AB:
	aOT = *(*int32)(unsafe.Add(a, uint32(cb)))
	if aOT == tf {
		goto AC
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	Iw = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = Iw
	if Iw != 0 {
		goto AD
	}
	mu = ey
AE:
	*(*int32)(unsafe.Add(a, uint32(gi)+8)) = mu
	aOV = *(*int32)(unsafe.Add(a, uint32(mu)))
	if aOV == cb {
		goto AF
	}
	*(*int32)(unsafe.Add(a, uint32(mu)+4)) = gi
AG:
	*(*int32)(unsafe.Add(a, uint32(gi))) = cb
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = gi
	aOW = *(*int32)(unsafe.Add(a, uint32(gi)+8))
	afH = gi
	fi = aOW
AH:
	aOX = 1
	*(*uint8)(unsafe.Add(a, uint32(afH)+12)) = uint8(aOX)
	aOY = 0
	*(*uint8)(unsafe.Add(a, uint32(fi)+12)) = uint8(aOY)
	jc = *(*int32)(unsafe.Add(a, uint32(fi)))
	Ix = *(*int32)(unsafe.Add(a, uint32(jc)+4))
	*(*int32)(unsafe.Add(a, uint32(fi))) = Ix
	if Ix != 0 {
		goto AI
	}
AJ:
	th = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	*(*int32)(unsafe.Add(a, uint32(jc)+8)) = th
	aOZ = *(*int32)(unsafe.Add(a, uint32(th)))
	if aOZ == fi {
		goto AK
	}
	*(*int32)(unsafe.Add(a, uint32(th)+4)) = jc
AL:
	*(*int32)(unsafe.Add(a, uint32(jc)+4)) = fi
	*(*int32)(unsafe.Add(a, uint32(fi)+8)) = jc
	goto aM
AC:
	afH = cb
	fi = ey
	goto AH
AD:
	*(*int32)(unsafe.Add(a, uint32(Iw)+8)) = cb
	aOU = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	mu = aOU
	goto AE
AF:
	*(*int32)(unsafe.Add(a, uint32(mu))) = gi
	goto AG
AI:
	*(*int32)(unsafe.Add(a, uint32(Ix)+8)) = fi
	goto AJ
AK:
	*(*int32)(unsafe.Add(a, uint32(th))) = jc
	goto AL
Ar:
	afK = cb
	fk = ey
	goto Aw
As:
	*(*int32)(unsafe.Add(a, uint32(Iy)+8)) = cb
	aO1 = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	mv = aO1
	goto At
Au:
	*(*int32)(unsafe.Add(a, uint32(mv))) = fj
	goto Av
Ax:
	*(*int32)(unsafe.Add(a, uint32(Iz)+8)) = fk
	goto Ay
Az:
	*(*int32)(unsafe.Add(a, uint32(ti))) = jd
	goto AA
zI:
	*(*int32)(unsafe.Add(a, uint32(ez)+8)) = IB + 1
	aO8 = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(aO8+IB<<2))) = i5
	goto U
zJ:
	afO = ID << 2
	if afO != 0 {
		goto AM
	}
AN:
	aPb = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	IE = aPb
	goto zK
AM:
	aPa = *(*int32)(unsafe.Add(a, uint32(ez)))
	base.MemoryCopy(m, IC, aPa, afO)
	goto AN
yP:
	afR = -2
	goto yQ
yR:
	afS = afQ
	goto yS
fF:
	agP = 1
	tF = cH + agP
	tG = int32(*(*uint16)(unsafe.Add(a, uint32(cP+cH<<(uint(agP)%32)))))
	if base.B2i32(fl&base.B2i32(tF < aK) == 0)|base.B2i32(tG&64512 != 55296) != 0 {
		I5 = tG
		I6 = tF
		goto fG
	}
	agQ = int32(*(*uint16)(unsafe.Add(a, uint32(cP+tF<<1))))
	if agQ&64512 != 56320 {
		I5 = tG
		I6 = tF
		goto fG
	}
	I5 = tG<<10 + agQ - 56613888
	I6 = cH + 2
fG:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I5
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = I6
	goto V
fH:
	aPw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aPw)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	agL = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = agL
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(agL)
	agM = -1
	if 65535 < uint32(I4) {
		goto AO
	}
	agN = agM
AP:
	if I4 == 2097152 {
		goto AQ
	}
	agO = agN
AR:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = agO + cH
	goto V
AS:
	af6 = 0
	aPl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aPm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	fl = aPl | base.B2i32(aPm&144 != af6)
	cP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	tn = tk
	gj = afX
	af7 = afY
	IM = af6
	IN = ea
AT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aPn = base.I32_div_u_s(-2147483601-tn, int32(10))
	if aPn < IM {
		goto AU
	}
	if aK <= gj {
		IQ = ea
		goto fI
	}
	if uint32(IG) <= uint32(tj) {
		goto AV
	}
	agd = 1
	if IN&agd != 0 {
		tq = tn
		IR = gj
		agi = agd
		goto fJ
	}
	age = gj
AW:
	tp = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = tp
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(tp)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = age - tp
	IQ = tp
fI:
	agf = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = agf
	agJ = agf
	agK = IQ
AX:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cH
	aPu = base.B2i32(cH < aK)
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aPu)
	if cH < aK {
		goto AY
	}
	goto bY
fK:
	afY = tk - 48
	if uint32(afY) <= 9 {
		goto AS
	}
	II = tk
	goto yV
AZ:
	afU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	IH = 1
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(afU+je<<(uint(IH)%32)))))
	jg = je + IH
	aPd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aPe = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	afV = 0
	if (aPd|base.B2i32(aPe&144 != afV))&IH == afV {
		jh = jf
		ji = jg
		goto aN
	}
	if aK <= jg {
		jh = jf
		ji = jg
		goto aN
	}
	if jf&64512 != 55296 {
		jh = jf
		ji = jg
		goto aN
	}
	afW = int32(*(*uint16)(unsafe.Add(a, uint32(afU+jg<<1))))
	if afW&64512 != 56320 {
		jh = jf
		ji = jg
		goto aN
	}
	jh = jf<<10 + afW - 56613888
	ji = je + 2
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jh
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ji
	tk = jh
	afX = ji
	goto fK
yT:
	IG = *(*int32)(unsafe.Add(a, uint32(c)+72))
	mw = base.B2i32(uint32(IG) <= uint32(tj))
	if uint32(IG) <= uint32(tj) {
		goto AZ
	}
	aPc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aPc != 0 {
		tk = IF
		afX = je
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cH
	afT = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = afT
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(afT)
	goto yU
yW:
	aPg = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(tj) < uint32(aPg) {
		goto A0
	}
	aPj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aPk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	af3 = 0
	IJ = 1
	tl = cH + IJ
	af4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	tm = int32(*(*uint16)(unsafe.Add(a, uint32(af4+cH<<(uint(IJ)%32)))))
	if base.B2i32((aPj|base.B2i32(aPk&144 != af3))&IJ == af3)|base.B2i32(aK <= tl)|base.B2i32(tm&64512 != 55296) != 0 {
		IK = tl
		IL = tm
		goto fL
	}
	af5 = int32(*(*uint16)(unsafe.Add(a, uint32(af4+tl<<1))))
	if af5&64512 != 56320 {
		IK = tl
		IL = tm
		goto fL
	}
	IK = cH + 2
	IL = tm<<10 + af5 - 56613888
fL:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = IL
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = IK
	goto V
A0:
	aPh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aPh != 0 {
		goto V
	}
	aPi = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aPi)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	afZ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = afZ
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(afZ)
	af0 = -1
	if 65535 < uint32(II) {
		goto A1
	}
	af1 = af0
A2:
	if II == 2097152 {
		goto A3
	}
	af2 = af1
A4:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af2 + cH
	goto V
A1:
	af1 = -2
	goto A2
A3:
	af2 = af0
	goto A4
b0:
	agR = I3
	goto yX
A5:
	if tr != 44 {
		goto A6
	}
	if aK <= ds {
		tE = ea
		goto aO
	}
	if mw == 0 {
		goto A7
	}
	ago = 1
	hp = ds + ago
	agp = 0
	jj = int32(*(*uint16)(unsafe.Add(a, uint32(cP+ds<<(uint(ago)%32)))))
	if base.B2i32(fl&base.B2i32(hp < aK) == agp)|base.B2i32(jj&64512 != 55296) == agp {
		goto A8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jj
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hp
	if jj == 125 {
		goto A9
	}
	tx = jj
	IX = hp
Ba:
	agq = 0
	agr = tx - 48
	if 9 < uint32(agr) {
		ty = tx
		tz = agq
		jo = IX
		goto fM
	}
	ags = tx
	IY = agq
	jk = IX
	agt = agr
Bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aPq = base.I32_div_u_s(-2147483601-ags, int32(10))
	if aPq < IY {
		goto Bc
	}
	if aK <= jk {
		tE = ea
		goto aO
	}
	agw = 1
	mI = int32(*(*uint16)(unsafe.Add(a, uint32(cP+jk<<(uint(agw)%32)))))
	mJ = jk + agw
	if base.B2i32(mJ < aK)&fl == 0 {
		goto Bd
	}
	if mI&64512 != 55296 {
		hq = mI
		jn = mJ
		goto b1
	}
	agx = int32(*(*uint16)(unsafe.Add(a, uint32(cP+mJ<<1))))
	if agx&64512 != 56320 {
		hq = mI
		jn = mJ
		goto b1
	}
	hq = mI<<10 + agx - 56613888
	jn = jk + 2
b1:
	agy = 10
	agz = IY*agy + agt
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hq
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = jn
	agA = hq - 48
	if uint32(agA) < uint32(agy) {
		ags = hq
		IY = agz
		jk = jn
		agt = agA
		goto Bb
	}
	ty = hq
	tz = agz
	jo = jn
fM:
	if ty == 125 {
		goto Be
	}
	agG = ty
	agH = ea
Bf:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cH
	agI = base.B2i32(cH < aK)
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(agI)
	if agI == 0 {
		goto bY
	}
	if mw == 0 {
		goto Bg
	}
	goto fF
fN:
	goto A5
fJ:
	agj = 10
	agk = IM*agj + af7
	agl = tq - 48
	if uint32(agl) < uint32(agj) {
		tn = tq
		gj = IR
		af7 = agl
		IM = agk
		IN = agi
		goto AT
	}
	tr = tq
	ds = IR
	ts = agk
	goto fN
AV:
	agg = 1
	mB = int32(*(*uint16)(unsafe.Add(a, uint32(cP+gj<<(uint(agg)%32)))))
	mC = gj + agg
	if base.B2i32(mC < aK)&fl == 0 {
		goto Bh
	}
	if mB&64512 != 55296 {
		mD = mB
		mE = mC
		goto b2
	}
	agh = int32(*(*uint16)(unsafe.Add(a, uint32(cP+mC<<1))))
	if agh&64512 != 56320 {
		mD = mB
		mE = mC
		goto b2
	}
	mD = mB<<10 + agh - 56613888
	mE = gj + 2
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = mD
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = mE
	tq = mD
	IR = mE
	agi = IN
	goto fJ
AU:
	af8 = tn
	ho = gj
	IO = ea
Bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK <= ho {
		IQ = ea
		goto fI
	}
	if mw == 0 {
		goto Bj
	}
	aga = 1
	mx = int32(*(*uint16)(unsafe.Add(a, uint32(cP+ho<<(uint(aga)%32)))))
	my = ho + aga
	if base.B2i32(my < aK)&fl == 0 {
		goto Bk
	}
	if mx&64512 != 55296 {
		mz = mx
		mA = my
		goto b3
	}
	agb = int32(*(*uint16)(unsafe.Add(a, uint32(cP+my<<1))))
	if agb&64512 != 56320 {
		mz = mx
		mA = my
		goto b3
	}
	mz = mx<<10 + agb - 56613888
	mA = ho + 2
b3:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = mz
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = mA
	to = mz
	IP = mA
	agc = IO
Bl:
	if uint32(to-48) < 10 {
		af8 = to
		ho = IP
		IO = agc
		goto Bi
	}
	tr = to
	ds = IP
	ts = 2147483647
	goto fN
Bj:
	af9 = 1
	if IO&af9 != 0 {
		to = af8
		IP = ho
		agc = af9
		goto Bl
	}
	age = ho
	goto AW
Bk:
	mz = mx
	mA = my
	goto b3
Bh:
	mD = mB
	mE = mC
	goto b2
aO:
	agF = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = agF
	agG = agF
	agH = tE
	goto Bf
X:
	*(*int32)(unsafe.Add(a, uint32(afP))) = ts
	*(*int32)(unsafe.Add(a, uint32(afP))) = jp
	I3 = 1
	goto b0
A9:
	if hp < aK {
		goto Bm
	}
	aPt = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aPt)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aK + 1
	jp = 2147483647
	goto X
b4:
	jp = ts
	goto X
Bn:
	aPs = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aPs)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aK + 1
	goto b4
A6:
	if tr != 125 {
		agJ = tr
		agK = ea
		goto AX
	}
	if aK <= ds {
		goto Bn
	}
	if mw == 0 {
		goto Bo
	}
	agm = 1
	tt = ds + agm
	tu = int32(*(*uint16)(unsafe.Add(a, uint32(cP+ds<<(uint(agm)%32)))))
	if base.B2i32(fl&base.B2i32(tt < aK) == 0)|base.B2i32(tu&64512 != 55296) != 0 {
		IT = tu
		IU = tt
		goto fO
	}
	agn = int32(*(*uint16)(unsafe.Add(a, uint32(cP+tt<<1))))
	if agn&64512 != 56320 {
		IT = tu
		IU = tt
		goto fO
	}
	IT = tu<<10 + agn - 56613888
	IU = ds + 2
fO:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = IT
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = IU
	goto b4
Bo:
	if ea&1 != 0 {
		jp = ts
		goto X
	}
	aPo = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aPo)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	IS = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = IS
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(IS)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ds - IS
	goto b4
Be:
	if jo < aK {
		goto Bp
	}
	aPr = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aPr)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aK + 1
	jp = tz
	goto X
Bq:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cH
	agB = base.B2i32(cH < aK)
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(agB)
	if agB == 0 {
		goto bY
	}
	goto V
A7:
	if ea&1 != 0 {
		goto Bq
	}
	tv = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = tv
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(tv)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ds - tv
	tE = tv
	goto aO
A8:
	tw = int32(*(*uint16)(unsafe.Add(a, uint32(cP+hp<<1))))
	aPp = base.B2i32(tw&64512 == 56320)
	if tw&64512 == 56320 {
		goto Br
	}
	IV = jj
Bs:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = IV
	if tw&64512 == 56320 {
		goto Bt
	}
	IW = hp
Bu:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = IW
	tx = IV
	IX = IW
	goto Ba
Br:
	IV = tw + jj<<10 - 56613888
	goto Bs
Bt:
	IW = ds + 2
	goto Bu
Bc:
	mF = jk
Bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK <= mF {
		tE = ea
		goto aO
	}
	agu = 1
	mG = int32(*(*uint16)(unsafe.Add(a, uint32(cP+mF<<(uint(agu)%32)))))
	mH = mF + agu
	if base.B2i32(mH < aK)&fl == 0 {
		goto Bw
	}
	if mG&64512 != 55296 {
		jl = mG
		jm = mH
		goto b5
	}
	agv = int32(*(*uint16)(unsafe.Add(a, uint32(cP+mH<<1))))
	if agv&64512 != 56320 {
		jl = mG
		jm = mH
		goto b5
	}
	jl = mG<<10 + agv - 56613888
	jm = mF + 2
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jl
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = jm
	if uint32(jl-48) < 10 {
		mF = jm
		goto Bv
	}
	ty = jl
	tz = 2147483647
	jo = jm
	goto fM
Bw:
	jl = mG
	jm = mH
	goto b5
Bd:
	hq = mI
	jn = mJ
	goto b1
Bp:
	agC = 1
	tA = jo + agC
	tB = int32(*(*uint16)(unsafe.Add(a, uint32(cP+jo<<(uint(agC)%32)))))
	if base.B2i32(fl&base.B2i32(tA < aK) == 0)|base.B2i32(tB&64512 != 55296) != 0 {
		IZ = tB
		I0 = tA
		goto fP
	}
	agD = int32(*(*uint16)(unsafe.Add(a, uint32(cP+tA<<1))))
	if agD&64512 != 56320 {
		IZ = tB
		I0 = tA
		goto fP
	}
	IZ = tB<<10 + agD - 56613888
	I0 = jo + 2
fP:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = IZ
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = I0
	jp = tz
	goto X
Bm:
	tC = ds + 2
	tD = int32(*(*uint16)(unsafe.Add(a, uint32(cP+hp<<1))))
	if base.B2i32(fl&base.B2i32(tC < aK) == 0)|base.B2i32(tD&64512 != 55296) != 0 {
		I1 = tD
		I2 = tC
		goto fQ
	}
	agE = int32(*(*uint16)(unsafe.Add(a, uint32(cP+tC<<1))))
	if agE&64512 != 56320 {
		I1 = tD
		I2 = tC
		goto fQ
	}
	I1 = tD<<10 + agE - 56613888
	I2 = ds + 3
fQ:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = I2
	jp = 2147483647
	goto X
Bg:
	if agH&1 != 0 {
		I3 = 0
		goto b0
	}
	I4 = agG
	goto fH
AY:
	if mw != 0 {
		goto fF
	}
	if agK&1 != 0 {
		I3 = 0
		goto b0
	}
	I4 = agJ
	goto fH
AO:
	agN = -2
	goto AP
AQ:
	agO = agM
	goto AR
yY:
	agU = -2
	goto yZ
y0:
	agV = agT
	goto y1
yL:
	agZ = -2
	goto yM
yN:
	ag0 = agY
	goto yO
yH:
	ag4 = -2
	goto yI
yJ:
	ag5 = ag3
	goto yK
fn:
	aU1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aU1 != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	al9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(al9)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 6
	ama = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(ama)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai - ama
	cf = G
	cg = H
	ch = I
	bc = al9
	ci = J
	cA = i
	aa = K
	cj = L
	ck = N
	cl = O
	be = P
	cB = Q
	cm = R
	cn = S
	co = T
	cp = U
	cq = V
	cr = W
	cs = X
	ct = Y
	goto c
Bx:
	aUZ = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(aUZ)
	aU0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bz = G
	bA = H
	bB = I
	cQ = aU0
	e = c
	ce = n
	bC = J
	cz = ah
	al = i
	bD = K
	bE = L
	bF = N
	bG = O
	bH = P
	bI = Q
	bJ = R
	bK = S
	bL = T
	bM = U
	bN = V
	bO = W
	bP = X
	bQ = Y
	goto f
aK:
	if fv < dP {
		goto By
	}
	aUA = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aUA)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	LT = dP + 1
Bz:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = LT
	jL = LT
fR:
	aUB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aUC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	alL = 0
	if base.B2i32((aUB|base.B2i32(aUC&144 != alL))&1 == alL)|base.B2i32(dP <= jL) != 0 {
		goto fS
	}
	aUD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	alM = 1
	vW = int32(*(*uint16)(unsafe.Add(a, uint32(aUD+jL<<(uint(alM)%32)))))
	alN = 55296
	alO = jL + alM
	alP = 0
	if base.B2i32(base.B2i32(vW&64512 == alN)&base.B2i32(alO < dP) == alP)&base.B2i32(uint32(vW) < 48)|(base.B2i32(base.B2i32(vW&-1024 != alN)|base.B2i32(dP <= alO) == alP)|base.B2i32(57 < uint32(vW))) != 0 {
		goto fS
	}
	aUE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aUE != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 9
	aUF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aUF)
	alQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(alQ)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dP
	alR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	alS = -1
	if 65535 < uint32(alR) {
		goto BA
	}
	alT = alS
BB:
	if alR == 2097152 {
		goto BC
	}
	alU = alT
BD:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = alU + jL
	cf = G
	cg = H
	ch = I
	bc = alQ
	ci = J
	cA = i
	aa = K
	cj = L
	ck = N
	cl = O
	be = P
	cB = Q
	cm = R
	cn = S
	co = T
	cp = U
	cq = V
	cr = W
	cs = X
	ct = Y
	goto c
D:
	aTQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aTQ != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	if hM != 0 {
		goto BE
	}
	aUf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if aUf&144 == 0 {
		goto BF
	}
BG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8
	aUh = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aUh)
	alp = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(alp)
	alq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	aUi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aUj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aUj
	alr = -1
	if 65535 < uint32(alq) {
		goto BH
	}
	als = alr
BI:
	if alq == 2097152 {
		goto BJ
	}
	alt = als
BK:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aUi + alt
	cf = G
	cg = H
	ch = I
	bc = alp
	ci = J
	cA = i
	aa = K
	cj = L
	ck = N
	cl = O
	be = P
	cB = Q
	cm = R
	cn = S
	co = T
	cp = U
	cq = V
	cr = W
	cs = X
	ct = Y
	goto c
BL:
	Lq = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(Lq)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ahz
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	hM = Lq
	fu = Lq
	goto D
fT:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak3
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ak4
	ak5 = 0
	hM = ak5
	fu = ak5
	goto D
fU:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fm
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(base.B2i32(fm < ap))
	if ap <= fm {
		goto BL
	}
	ak1 = 1
	vG = int32(*(*uint16)(unsafe.Add(a, uint32(hr+fm<<(uint(ak1)%32)))))
	if (aPP|(Js^-1))&ak1|base.B2i32(vG&64512 != 55296) != 0 {
		Lo = vG
		Lp = ai
		goto fV
	}
	ak2 = int32(*(*uint16)(unsafe.Add(a, uint32(hr+ai<<1))))
	if ak2&64512 != 56320 {
		Lo = vG
		Lp = ai
		goto fV
	}
	Lo = vG<<10 + ak2 - 56613888
	Lp = ai + 1
fV:
	ak3 = Lo
	ak4 = Lp
	goto fT
af:
	aka = 1
	aTp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if gt <= aTp {
		hM = aka
		fu = gt
		goto D
	}
	aTq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+67)))
	if aTq == 0 {
		goto BM
	}
BN:
	aTJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if gt <= aTJ {
		hM = aka
		fu = gt
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fm
	ny = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aTK = base.B2i32(fm < ny)
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aTK)
	if fm < ny {
		goto BO
	}
	Ln = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(Ln)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ny + 1
	hM = Ln
	fu = Ln
	goto D
b6:
	aTo = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aTo)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Lc
	gt = Ld
	goto af
Y:
	aTn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aTn != 0 {
		cf = G
		cg = H
		ch = I
		bc = ajD
		ci = J
		cA = i
		aa = K
		cj = L
		ck = N
		cl = O
		be = P
		cB = Q
		cm = R
		cn = S
		co = T
		cp = U
		cq = V
		cr = W
		cs = X
		ct = Y
		goto c
	}
	goto aI
BP:
	aTm = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(aTm)
	goto Y
BQ:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	Lc = ap + 1
	Ld = jr
	goto b6
fm:
	Kv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if Kv != 0 {
		KF = Kv
		goto fW
	}
	aSi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+67)))
	if aSi&1 != 0 {
		KF = Kv
		goto fW
	}
	ju = m.G0
	aiV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aiW = -1
	uB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if 65535 < uint32(uB) {
		goto BR
	}
	aiX = aiW
BS:
	if uB == 2097152 {
		goto BT
	}
	aiY = aiX
BU:
	ht = aiV + aiY
	aiZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uB == 2097152 {
		goto BV
	}
	ai0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hu = ba + 1
	aSj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	jv = aSj | base.B2i32(ai0&144 != 0)
	aSk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	nc = uB
	hv = aiV
	uC = aSk
	c5 = aiZ
BW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hv < ba {
		goto BX
	}
	aSm = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aSm)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hu
	ai5 = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ai5
	dM = ai5
	cc = hu
	dk = uC
b7:
	switch nc - 91 {
	case 0:
		goto BY
	case 1:
		goto BZ
	default:
	}
	if nc == 40 {
		goto B0
	}
	uV = dM
	uW = cc
	uX = dk
b8:
	fo = uV
	gr = uW
	gs = uX
	fp = c5
E:
	if fo != 2097152 {
		nc = fo
		hv = gr
		uC = gs
		c5 = fp
		goto BW
	}
	dt = ba
	fq = fp
t:
	aSt = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+67)) = uint8(aSt)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fq
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ht
	aSu = base.B2i32(ht < dt)
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aSu)
	if ht < dt {
		goto B1
	}
	aSA = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aSA)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dt + 1
b9:
	aSB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	KF = aSB
fW:
	ajD = 0
	aSC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aSC != 0 {
		cf = G
		cg = H
		ch = I
		bc = ajD
		ci = J
		cA = i
		aa = K
		cj = L
		ck = N
		cl = O
		be = P
		cB = Q
		cm = R
		cn = S
		co = T
		cp = U
		cq = V
		cr = W
		cs = X
		ct = Y
		goto c
	}
	aSD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aSE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	ajE = 0
	if (KF|(aSD|base.B2i32(aSE&144 != ajE)))&1 == ajE {
		goto aL
	}
	aSF = m.G0
	KG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	u0 = KG + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u0
	u1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if u0 < u1 {
		goto B2
	}
	aSL = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aSL)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u1 + 1
ca:
	KH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if KH != 60 {
		goto B3
	}
	nn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	u4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if nn < u4 {
		goto B4
	}
	aSW = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aSW)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u4 + 1
cb:
	m.StepsLeft = b - 1
	u7 = Fn4262(m, c)
	a = m.M
	b = m.StepsLeft
	if u7 == 0 {
		goto Y
	}
	KM = ah
B5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KN = *(*int32)(unsafe.Add(a, uint32(KM+184)))
	if KN == 0 {
		goto fX
	}
	aSX = *(*int32)(unsafe.Add(a, uint32(KN)+4))
	ajT = *(*int32)(unsafe.Add(a, uint32(KN)))
	KO = aSX - ajT
	aSY = *(*int32)(unsafe.Add(a, uint32(u7)+4))
	ajU = *(*int32)(unsafe.Add(a, uint32(u7)))
	if KO != aSY-ajU {
		goto fX
	}
	KP = 0
	if KO == KP {
		KT = KP
		goto fY
	}
	KQ = ajT
	KR = ajU
	ajV = KO
B6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ajW = int32(*(*uint8)(unsafe.Add(a, uint32(KQ))))
	ajX = int32(*(*uint8)(unsafe.Add(a, uint32(KR))))
	if ajW == ajX {
		goto B7
	}
	KT = ajW - ajX
fY:
	if KT == 0 {
		goto BP
	}
fX:
	ajZ = *(*int32)(unsafe.Add(a, uint32(KM)))
	if ajZ != 0 {
		KM = ajZ
		goto B5
	}
	aj0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aj0
	aj1 = i + 16
	u8 = *(*int32)(unsafe.Add(a, uint32(aj0)))
	aSZ = *(*int32)(unsafe.Add(a, uint32(u8)+32))
	if uint32(aSZ) <= 19 {
		goto B8
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+4))
	if u9 == 0 {
		goto fZ
	}
	KU = *(*int32)(unsafe.Add(a, uint32(u9)+4))
	KV = (0-KU)&7 + KU
	KW = KV + 20
	aS1 = *(*int32)(unsafe.Add(a, uint32(u9)+8))
	if base.B2i32(uint32(aS1) < uint32(KW))|base.B2i32(uint32(KW) < uint32(KU)) != 0 {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(u9)+4)) = KW
	if KV != 0 {
		eA = KV
		goto B9
	}
fZ:
	m.StepsLeft = b - 1
	aS2 = Fn2611(m, u8, 20)
	a = m.M
	b = m.StepsLeft
	KX = aS2
Ca:
	if KX == 0 {
		goto Cb
	}
	eA = KX
B9:
	aS3 = *(*int32)(unsafe.Add(a, uint32(aj1)))
	*(*int32)(unsafe.Add(a, uint32(eA)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(eA)+4)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(eA))) = 25410332
	va = *(*int32)(unsafe.Add(a, uint32(aS3)))
	aS4 = *(*int32)(unsafe.Add(a, uint32(va)+32))
	if uint32(aS4) <= 3 {
		goto Cc
	}
	vb = *(*int32)(unsafe.Add(a, uint32(va)+4))
	if vb == 0 {
		goto f0
	}
	KY = *(*int32)(unsafe.Add(a, uint32(vb)+4))
	KZ = (0-KY)&7 + KY
	K0 = KZ + 4
	aS6 = *(*int32)(unsafe.Add(a, uint32(vb)+8))
	if base.B2i32(uint32(aS6) < uint32(K0))|base.B2i32(uint32(K0) < uint32(KY)) != 0 {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(vb)+4)) = K0
	if KZ != 0 {
		aj2 = KZ
		goto Cd
	}
f0:
	m.StepsLeft = b - 1
	aS7 = Fn2611(m, va, 4)
	a = m.M
	b = m.StepsLeft
	K1 = aS7
Ce:
	if K1 == 0 {
		goto Cf
	}
	aj2 = K1
Cd:
	*(*int32)(unsafe.Add(a, uint32(eA)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = aj2
	*(*int32)(unsafe.Add(a, uint32(eA)+16)) = u7
	m.StepsLeft = b - 1
	Fn4282(m, n, eA)
	a = m.M
	b = m.StepsLeft
	aj3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aj3 == 0 {
		goto Cg
	}
	ec = aj3
Ch:
	K8 = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	aj6 = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	if K8 < aj6 {
		goto Ci
	}
	aTf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj7 = 1
	aj8 = aj6<<(uint(aj7)%32) | aj7
	m.StepsLeft = b - 1
	K9 = Fn11164(m, aTf, aj8, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	La = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	if 0 < La {
		goto Cj
	}
	Lb = La
Ck:
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = aj8
	*(*int32)(unsafe.Add(a, uint32(ec))) = K9
	*(*int32)(unsafe.Add(a, uint32(ec)+8)) = Lb + 1
	*(*int32)(unsafe.Add(a, uint32(K9+Lb<<2))) = eA
	goto Y
fk:
	if ap <= ai {
		jt = 2097152
		goto aP
	}
	aiB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aiC = 1
	na = int32(*(*uint16)(unsafe.Add(a, uint32(aiB+ai<<(uint(aiC)%32)))))
	aRJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aRK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	aiD = 0
	if (aRJ|base.B2i32(aRK&144 != aiD))&aiC == aiD {
		jt = na
		goto aP
	}
	aiE = ai + 1
	if base.B2i32(na&64512 != 55296)|base.B2i32(ap <= aiE) != 0 {
		jt = na
		goto aP
	}
	aiF = int32(*(*uint16)(unsafe.Add(a, uint32(aiB+aiE<<1))))
	if aiF&64512 != 56320 {
		jt = na
		goto aP
	}
	jt = na<<10 + aiF - 56613888
aP:
	aiG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aiG
	ut = *(*int32)(unsafe.Add(a, uint32(aiG)))
	aRL = *(*int32)(unsafe.Add(a, uint32(ut)+32))
	if uint32(aRL) <= 11 {
		goto Cl
	}
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+4))
	if uu == 0 {
		goto f1
	}
	Ke = *(*int32)(unsafe.Add(a, uint32(uu)+4))
	Kf = (0-Ke)&7 + Ke
	Kg = Kf + 12
	aRN = *(*int32)(unsafe.Add(a, uint32(uu)+8))
	if base.B2i32(uint32(aRN) < uint32(Kg))|base.B2i32(uint32(Kg) < uint32(Ke)) != 0 {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(uu)+4)) = Kg
	if Kf != 0 {
		hs = Kf
		goto Cm
	}
f1:
	m.StepsLeft = b - 1
	aRO = Fn2611(m, ut, 12)
	a = m.M
	b = m.StepsLeft
	Kh = aRO
Cn:
	if Kh == 0 {
		goto Co
	}
	hs = Kh
Cm:
	aRP = *(*int32)(unsafe.Add(a, uint32(i+12)))
	Ki = *(*int32)(unsafe.Add(a, uint32(i+16)))
	Kj = 0
	*(*int32)(unsafe.Add(a, uint32(hs)+8)) = Kj
	*(*int32)(unsafe.Add(a, uint32(hs)+4)) = Ki
	*(*int32)(unsafe.Add(a, uint32(hs))) = Kj
	if Kj < Ki {
		goto Cp
	}
	aiH = 0
Cq:
	*(*int32)(unsafe.Add(a, uint32(hs))) = aiH
	*(*int32)(unsafe.Add(a, uint32(i)+236)) = hs
	uv = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = uv
	aiI = int32(*(*int8)(unsafe.Add(a, uint32(c)+40)))
	if aiI < uv {
		goto Cr
	}
	aiL = uv
	Ko = aiI
Cs:
	aRW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Ko&144 == 0 {
		goto Ct
	}
Cu:
	aiM = Ko & 1
Cv:
	m.StepsLeft = b - 1
	Fn4306(m, i+16, c, jt, 1, hs, aiL, aRW, aiM)
	a = m.M
	b = m.StepsLeft
	aRY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aRY != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	aiN = int32(*(*int8)(unsafe.Add(a, uint32(c)+40)))
	aRZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+21)))
	if aRZ == 1 {
		goto Cw
	}
	if aiN&-112 != 0 {
		goto o
	}
	aSa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if aSa&1 != 0 {
		goto o
	}
	aiP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	uA = aiP + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = uA
	Ku = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uA < Ku {
		goto Cx
	}
	aSf = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aSf)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Ku + 1
f2:
	aSg = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(aSg)
	m.StepsLeft = b - 1
	Fn4278(m, d7, jt&65535)
	a = m.M
	b = m.StepsLeft
	aSh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bz = G
	bA = H
	bB = I
	cQ = aSh
	e = c
	ce = n
	bC = J
	cz = ah
	al = i
	bD = K
	bE = L
	bF = N
	bG = O
	bH = P
	bI = Q
	bJ = R
	bK = S
	bL = T
	bM = U
	bN = V
	bO = W
	bP = X
	bQ = Y
	goto f
fj:
	if ap <= ai {
		js = 2097152
		goto aQ
	}
	aia = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aib = 1
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(aia+ai<<(uint(aib)%32)))))
	aRc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aRd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	aic = 0
	if (aRc|base.B2i32(aRd&144 != aic))&aib == aic {
		js = m9
		goto aQ
	}
	aid = ai + 1
	if base.B2i32(m9&64512 != 55296)|base.B2i32(ap <= aid) != 0 {
		js = m9
		goto aQ
	}
	aie = int32(*(*uint16)(unsafe.Add(a, uint32(aia+aid<<1))))
	if aie&64512 != 56320 {
		js = m9
		goto aQ
	}
	js = m9<<10 + aie - 56613888
aQ:
	aif = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+236)) = aif
	aig = i + 16
	un = *(*int32)(unsafe.Add(a, uint32(aif)))
	aRe = *(*int32)(unsafe.Add(a, uint32(un)+32))
	if uint32(aRe) <= 11 {
		goto Cy
	}
	uo = *(*int32)(unsafe.Add(a, uint32(un)+4))
	if uo == 0 {
		goto f3
	}
	JY = *(*int32)(unsafe.Add(a, uint32(uo)+4))
	JZ = (0-JY)&7 + JY
	J0 = JZ + 12
	aRg = *(*int32)(unsafe.Add(a, uint32(uo)+8))
	if base.B2i32(uint32(aRg) < uint32(J0))|base.B2i32(uint32(J0) < uint32(JY)) != 0 {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(uo)+4)) = J0
	if JZ != 0 {
		cI = JZ
		goto Cz
	}
f3:
	m.StepsLeft = b - 1
	aRh = Fn2611(m, un, 12)
	a = m.M
	b = m.StepsLeft
	J1 = aRh
CA:
	if J1 == 0 {
		goto CB
	}
	cI = J1
Cz:
	aRi = *(*int32)(unsafe.Add(a, uint32(i+236)))
	J2 = *(*int32)(unsafe.Add(a, uint32(aig)))
	J3 = 0
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = J3
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = J2
	*(*int32)(unsafe.Add(a, uint32(cI))) = J3
	if J3 < J2 {
		goto CC
	}
	aih = 0
CD:
	*(*int32)(unsafe.Add(a, uint32(cI))) = aih
	aii = 0
	aRk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aij = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if aij&144 == aii {
		goto CE
	}
CF:
	ail = aij & 1
CG:
	m.StepsLeft = b - 1
	Fn4306(m, aig, c, js, 1, cI, aii, aRk, ail)
	a = m.M
	b = m.StepsLeft
	aRm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aRm != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	aRn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+21)))
	if aRn == 1 {
		goto CH
	}
	aRA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if aRA&144 != 0 {
		goto o
	}
	aRB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if aRB&1 != 0 {
		goto o
	}
	aiv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	us = aiv + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = us
	Kd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if us < Kd {
		goto CI
	}
	aRG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aRG)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Kd + 1
f4:
	aRH = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(aRH)
	m.StepsLeft = b - 1
	Fn4278(m, d7, js&65535)
	a = m.M
	b = m.StepsLeft
	aRI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bz = G
	bA = H
	bB = I
	cQ = aRI
	e = c
	ce = n
	bC = J
	cz = ah
	al = i
	bD = K
	bE = L
	bF = N
	bG = O
	bH = P
	bI = Q
	bJ = R
	bK = S
	bL = T
	bM = U
	bN = V
	bO = W
	bP = X
	bQ = Y
	goto f
fi:
	JK = ai + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = JK
	if JK < ap {
		goto CJ
	}
	aQS = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aQS)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ap + 1
cc:
	aQT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ue = *(*int32)(unsafe.Add(a, uint32(aQT)))
	aQU = *(*int32)(unsafe.Add(a, uint32(ue)+32))
	if uint32(aQU) <= 7 {
		goto CK
	}
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+4))
	if uf == 0 {
		goto f5
	}
	JL = *(*int32)(unsafe.Add(a, uint32(uf)+4))
	JM = (0-JL)&7 + JL
	JN = JM + 8
	aQW = *(*int32)(unsafe.Add(a, uint32(uf)+8))
	if base.B2i32(uint32(aQW) < uint32(JN))|base.B2i32(uint32(JN) < uint32(JL)) != 0 {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(uf)+4)) = JN
	if JM != 0 {
		ug = JM
		goto CL
	}
f5:
	m.StepsLeft = b - 1
	aQX = Fn2611(m, ue, 8)
	a = m.M
	b = m.StepsLeft
	JO = aQX
CM:
	if JO == 0 {
		goto m
	}
	ug = JO
CL:
	*(*int32)(unsafe.Add(a, uint32(ug)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(ug))) = 25409184
	aQY = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(aQY)
	m.StepsLeft = b - 1
	Fn4274(m, d7)
	a = m.M
	b = m.StepsLeft
	ah2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aQZ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ah2 == aQZ {
		goto CN
	}
	ah9 = ah2
CO:
	JX = ah9 + 1
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = JX
	if JX == 0 {
		goto k
	}
	aRb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(aRb+JX<<2-4))) = ug
	goto I
fl:
	Jw = ai + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Jw
	if Jw < ap {
		goto CP
	}
	aQt = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aQt)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ap + 1
cd:
	aQu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t3 = *(*int32)(unsafe.Add(a, uint32(aQu)))
	aQv = *(*int32)(unsafe.Add(a, uint32(t3)+32))
	if uint32(aQv) <= 7 {
		goto CQ
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)+4))
	if t4 == 0 {
		goto f6
	}
	Jx = *(*int32)(unsafe.Add(a, uint32(t4)+4))
	Jy = (0-Jx)&7 + Jx
	Jz = Jy + 8
	aQx = *(*int32)(unsafe.Add(a, uint32(t4)+8))
	if base.B2i32(uint32(aQx) < uint32(Jz))|base.B2i32(uint32(Jz) < uint32(Jx)) != 0 {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(t4)+4)) = Jz
	if Jy != 0 {
		t5 = Jy
		goto CR
	}
f6:
	m.StepsLeft = b - 1
	aQy = Fn2611(m, t3, 8)
	a = m.M
	b = m.StepsLeft
	JA = aQy
CS:
	if JA == 0 {
		goto m
	}
	t5 = JA
CR:
	*(*int32)(unsafe.Add(a, uint32(t5)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(t5))) = 25409184
	aQz = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(aQz)
	m.StepsLeft = b - 1
	Fn4274(m, d7)
	a = m.M
	b = m.StepsLeft
	ahQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aQA = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ahQ == aQA {
		goto CT
	}
	ahX = ahQ
CU:
	JJ = ahX + 1
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = JJ
	if JJ == 0 {
		goto k
	}
	aQM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(aQM+JJ<<2-4))) = t5
	goto I
fh:
	if ap <= ai {
		goto CV
	}
	ahr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ahs = 1
	mQ = int32(*(*uint16)(unsafe.Add(a, uint32(ahr+ai<<(uint(ahs)%32)))))
	jq = ai + ahs
	if ap <= jq {
		gl = jq
		mR = mQ
		goto aR
	}
	aQi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aQj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	aht = 0
	if base.B2i32((aQi|base.B2i32(aQj&144 != aht))&1 == aht)|base.B2i32(mQ&64512 != 55296) != 0 {
		gl = jq
		mR = mQ
		goto aR
	}
	ahu = int32(*(*uint16)(unsafe.Add(a, uint32(ahr+jq<<1))))
	if ahu&64512 != 56320 {
		gl = jq
		mR = mQ
		goto aR
	}
	gl = jq
	mR = mQ<<10 + ahu - 56613888
aR:
	fm = ai - 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gl
	jr = mR - 48
	if ap <= gl {
		goto BQ
	}
	aQk = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(i) < uint32(aQk) {
		goto CW
	}
	hr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ahv = 1
	tW = int32(*(*uint16)(unsafe.Add(a, uint32(hr+gl<<(uint(ahv)%32)))))
	aQm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aQn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	ahw = 0
	Js = aQm | base.B2i32(aQn&144 != ahw)
	tX = ai + 2
	if base.B2i32(Js&ahv == ahw)|base.B2i32(ap <= tX)|base.B2i32(tW&64512 != 55296) != 0 {
		tY = tW
		gm = tX
		goto f7
	}
	ahx = int32(*(*uint16)(unsafe.Add(a, uint32(hr+tX<<1))))
	if ahx&64512 != 56320 {
		tY = tW
		gm = tX
		goto f7
	}
	tY = tW<<10 + ahx - 56613888
	gm = ai + 3
f7:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = tY
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gm
	Jt = tY - 48
	if 9 < uint32(Jt) {
		gt = jr
		goto af
	}
	ahy = 1
	ahz = ap + ahy
	if Js&ahy == 0 {
		goto CX
	}
	ahG = Jt
	mS = gm
	ahH = jr
CY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t0 = ahH*10 + ahG
	if 32768 <= t0 {
		goto fU
	}
	if ap <= mS {
		ahL = t0
		goto f8
	}
	ahI = 1
	mT = int32(*(*uint16)(unsafe.Add(a, uint32(hr+mS<<(uint(ahI)%32)))))
	mU = mS + ahI
	if ap <= mU {
		goto CZ
	}
	if mT&64512 != 55296 {
		mV = mT
		mW = mU
		goto ce
	}
	ahJ = int32(*(*uint16)(unsafe.Add(a, uint32(hr+mU<<1))))
	if ahJ&64512 != 56320 {
		mV = mT
		mW = mU
		goto ce
	}
	mV = mT<<10 + ahJ - 56613888
	mW = mS + 2
ce:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = mV
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = mW
	ahK = mV - 48
	if uint32(ahK) < 10 {
		ahG = ahK
		mS = mW
		ahH = t0
		goto CY
	}
	gt = t0
	goto af
fg:
	switch gk - 48 {
	case 0:
		dP = ap
		fv = ai
		goto aK
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto fh
	case 10, 11, 12, 13, 14, 15, 16, 17, 19, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 36, 37, 38, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 51, 53, 54, 55, 56, 57, 58, 60, 61, 62, 63, 65, 66, 68, 69, 70:
		goto aL
	case 18:
		goto fi
	case 20, 35, 39, 52, 67, 71:
		goto fj
	case 32, 64:
		goto fk
	case 50:
		goto fl
	case 59:
		goto fm
	default:
	}
	if gk != 2097152 {
		goto aL
	}
	goto fn
yB:
	aPU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if aPU&1 == 0 {
		goto fg
	}
	goto yC
bX:
	Jb = ai + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Jb
	if Jb < ap {
		goto C0
	}
	aPY = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aPY)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ap + 1
cf:
	aPZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tN = *(*int32)(unsafe.Add(a, uint32(aPZ)))
	aP0 = *(*int32)(unsafe.Add(a, uint32(tN)+32))
	if uint32(aP0) <= 7 {
		goto C1
	}
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+4))
	if tO == 0 {
		goto f9
	}
	Je = *(*int32)(unsafe.Add(a, uint32(tO)+4))
	Jf = (0-Je)&7 + Je
	Jg = Jf + 8
	aP2 = *(*int32)(unsafe.Add(a, uint32(tO)+8))
	if base.B2i32(uint32(aP2) < uint32(Jg))|base.B2i32(uint32(Jg) < uint32(Je)) != 0 {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(tO)+4)) = Jg
	if Jf != 0 {
		tP = Jf
		goto C2
	}
f9:
	m.StepsLeft = b - 1
	aP3 = Fn2611(m, tN, 8)
	a = m.M
	b = m.StepsLeft
	Jh = aP3
C3:
	if Jh == 0 {
		goto m
	}
	tP = Jh
C2:
	*(*int32)(unsafe.Add(a, uint32(tP)+4)) = Ja
	*(*int32)(unsafe.Add(a, uint32(tP))) = 25409184
	aP4 = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(aP4)
	m.StepsLeft = b - 1
	Fn4274(m, d7)
	a = m.M
	b = m.StepsLeft
	ahj = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aP5 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ahj == aP5 {
		goto C4
	}
	ahq = ahj
C5:
	Jq = ahq + 1
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Jq
	if Jq == 0 {
		goto k
	}
	aQh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(aQh+Jq<<2-4))) = tP
	goto I
yE:
	Ja = 4
	goto bX
yD:
	ahf = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+66)) = uint8(ahf)
	Ja = ahf
	goto bX
C0:
	aPV = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(i) < uint32(aPV) {
		goto C6
	}
	ahh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	tL = int32(*(*uint16)(unsafe.Add(a, uint32(ahh+Jb<<1))))
	tM = ai + 2
	if base.B2i32(tL&64512 != 55296)|base.B2i32(ap <= tM) != 0 {
		Jc = tL
		Jd = tM
		goto ga
	}
	ahi = int32(*(*uint16)(unsafe.Add(a, uint32(ahh+tM<<1))))
	if ahi&64512 != 56320 {
		Jc = tL
		Jd = tM
		goto ga
	}
	Jc = tL<<10 + ahi - 56613888
	Jd = ai + 3
ga:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Jc
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Jd
	goto cf
C6:
	aPW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aPW != 0 {
		goto cf
	}
	aPX = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aPX)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	ahg = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ahg
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(ahg)
	goto cf
C1:
	m.StepsLeft = b - 1
	aP1 = Fn2612(m, tN, 8)
	a = m.M
	b = m.StepsLeft
	Jh = aP1
	goto C3
C4:
	ahk = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if ahk != n+24 {
		goto C7
	}
	tR = *(*int32)(unsafe.Add(a, uint32(ae)))
	aP6 = *(*int32)(unsafe.Add(a, uint32(tR)+32))
	if uint32(aP6) <= 63 {
		goto C8
	}
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+4))
	if tS == 0 {
		goto gb
	}
	Ji = *(*int32)(unsafe.Add(a, uint32(tS)+4))
	Jj = (0-Ji)&7 + Ji
	Jk = Jj - -64
	aP8 = *(*int32)(unsafe.Add(a, uint32(tS)+8))
	if base.B2i32(uint32(aP8) < uint32(Jk))|base.B2i32(uint32(Jk) < uint32(Ji)) != 0 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(tS)+4)) = Jk
	if Jj != 0 {
		mM = Jj
		goto gc
	}
gb:
	m.StepsLeft = b - 1
	aP9 = Fn2611(m, tR, 64)
	a = m.M
	b = m.StepsLeft
	mM = aP9
gc:
	if mM == 0 {
		goto C9
	}
	aQa = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ahl = aQa << 2
	if ahl != 0 {
		goto Da
	}
Db:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = mM
	mP = 1
aS:
	if mP == 0 {
		goto ae
	}
	aQg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ahq = aQg
	goto C5
gd:
	Jm = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	tT = mN << 2
	tU = *(*int32)(unsafe.Add(a, uint32(ae)))
	aQc = *(*int32)(unsafe.Add(a, uint32(tU)+32))
	if uint32(aQc) < uint32(tT) {
		goto Dc
	}
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+4))
	if tV == 0 {
		goto ge
	}
	Jn = *(*int32)(unsafe.Add(a, uint32(tV)+4))
	Jo = (0-Jn)&7 + Jn
	Jp = Jo + tT
	aQe = *(*int32)(unsafe.Add(a, uint32(tV)+8))
	if base.B2i32(uint32(aQe) < uint32(Jp))|base.B2i32(uint32(Jp) < uint32(Jn)) != 0 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(tV)+4)) = Jp
	if Jo != 0 {
		mO = Jo
		goto gf
	}
ge:
	m.StepsLeft = b - 1
	aQf = Fn2611(m, tU, tT)
	a = m.M
	b = m.StepsLeft
	mO = aQf
gf:
	if mO == 0 {
		goto Dd
	}
	if Jm == 0 {
		goto gg
	}
	if uint32(mN) < uint32(Jm) {
		goto De
	}
	aho = Jm
Df:
	ahp = aho << 2
	if ahp == 0 {
		goto gg
	}
	base.MemoryCopy(m, mO, ahk, ahp)
gg:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = mN
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = mO
	mP = 1
	goto aS
Dg:
	Jl = 1
	ahm = 3
	ahn = tQ << (uint(ahm) % 32)
	mN = tQ<<(uint(Jl)%32) | base.B2i32(uint32(ahm) < uint32(Jl<<(uint(0-base.I32_clz(ahn-Jl))%32)-ahn))
	goto gd
C7:
	tQ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if tQ == 0 {
		mN = 1
		goto gd
	}
	if uint32(tQ) <= 268435455 {
		goto Dg
	}
	mP = 0
	goto aS
C8:
	m.StepsLeft = b - 1
	aP7 = Fn2612(m, tR, 64)
	a = m.M
	b = m.StepsLeft
	mM = aP7
	goto gc
C9:
	mP = 0
	goto aS
Da:
	aQb = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	base.MemoryCopy(m, mM, aQb, ahl)
	goto Db
Dc:
	m.StepsLeft = b - 1
	aQd = Fn2612(m, tU, tT)
	a = m.M
	b = m.StepsLeft
	mO = aQd
	goto gf
Dd:
	mP = 0
	goto aS
De:
	aho = mN
	goto Df
CV:
	gl = ai + 1
	mR = 2097152
	goto aR
CW:
	aQl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aQl != 0 {
		gt = jr
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	Jr = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Jr
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(Jr)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gl - Jr
	Lc = ap
	Ld = jr
	goto b6
f8:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	Lc = ahz
	Ld = ahL
	goto b6
CX:
	if ap < gm {
		goto Dh
	}
	ahA = ap
Di:
	ahB = Jt
	Ju = hr + gm<<1
	Jv = gm
	ahC = jr
Dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tZ = ahC*10 + ahB
	if 32767 < tZ {
		goto fU
	}
	if Jv == ahA {
		ahL = tZ
		goto f8
	}
	ahD = int32(*(*uint16)(unsafe.Add(a, uint32(Ju))))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ahD
	ahE = Jv + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ahE
	ahF = ahD - 48
	if uint32(ahF) < 10 {
		ahB = ahF
		Ju = Ju + 2
		Jv = ahE
		ahC = tZ
		goto Dj
	}
	gt = tZ
	goto af
Dh:
	ahA = gm
	goto Di
CZ:
	mV = mT
	mW = mU
	goto ce
CP:
	aQo = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(i) < uint32(aQo) {
		goto Dk
	}
	ahN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(ahN+Jw<<1))))
	mY = ai + 2
	if ap <= mY {
		t1 = mX
		t2 = mY
		goto cg
	}
	aQr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aQs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	ahO = 0
	if base.B2i32((aQr|base.B2i32(aQs&144 != ahO))&1 == ahO)|base.B2i32(mX&64512 != 55296) != 0 {
		t1 = mX
		t2 = mY
		goto cg
	}
	ahP = int32(*(*uint16)(unsafe.Add(a, uint32(ahN+mY<<1))))
	if ahP&64512 != 56320 {
		t1 = mX
		t2 = mY
		goto cg
	}
	t1 = mX<<10 + ahP - 56613888
	t2 = ai + 3
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t2
	goto cd
Dk:
	aQp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aQp != 0 {
		goto cd
	}
	aQq = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aQq)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	ahM = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ahM
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(ahM)
	goto cd
CQ:
	m.StepsLeft = b - 1
	aQw = Fn2612(m, t3, 8)
	a = m.M
	b = m.StepsLeft
	JA = aQw
	goto CS
CT:
	ahR = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if ahR != n+24 {
		goto Dl
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	aQB = *(*int32)(unsafe.Add(a, uint32(t7)+32))
	if uint32(aQB) <= 63 {
		goto Dm
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+4))
	if t8 == 0 {
		goto gh
	}
	JB = *(*int32)(unsafe.Add(a, uint32(t8)+4))
	JC = (0-JB)&7 + JB
	JD = JC - -64
	aQD = *(*int32)(unsafe.Add(a, uint32(t8)+8))
	if base.B2i32(uint32(aQD) < uint32(JD))|base.B2i32(uint32(JD) < uint32(JB)) != 0 {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(t8)+4)) = JD
	if JC != 0 {
		mZ = JC
		goto gi
	}
gh:
	m.StepsLeft = b - 1
	aQE = Fn2611(m, t7, 64)
	a = m.M
	b = m.StepsLeft
	mZ = aQE
gi:
	if mZ == 0 {
		goto Dn
	}
	aQF = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ahS = aQF << 2
	if ahS != 0 {
		goto Do
	}
Dp:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = mZ
	m2 = 1
aT:
	if m2 == 0 {
		goto ae
	}
	aQL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ahX = aQL
	goto CU
gj:
	JF = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	t9 = m0 << 2
	ua = *(*int32)(unsafe.Add(a, uint32(ae)))
	aQH = *(*int32)(unsafe.Add(a, uint32(ua)+32))
	if uint32(aQH) < uint32(t9) {
		goto Dq
	}
	ub = *(*int32)(unsafe.Add(a, uint32(ua)+4))
	if ub == 0 {
		goto gk
	}
	JG = *(*int32)(unsafe.Add(a, uint32(ub)+4))
	JH = (0-JG)&7 + JG
	JI = JH + t9
	aQJ = *(*int32)(unsafe.Add(a, uint32(ub)+8))
	if base.B2i32(uint32(aQJ) < uint32(JI))|base.B2i32(uint32(JI) < uint32(JG)) != 0 {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(ub)+4)) = JI
	if JH != 0 {
		m1 = JH
		goto gl
	}
gk:
	m.StepsLeft = b - 1
	aQK = Fn2611(m, ua, t9)
	a = m.M
	b = m.StepsLeft
	m1 = aQK
gl:
	if m1 == 0 {
		goto Dr
	}
	if JF == 0 {
		goto gm
	}
	if uint32(m0) < uint32(JF) {
		goto Ds
	}
	ahV = JF
Dt:
	ahW = ahV << 2
	if ahW == 0 {
		goto gm
	}
	base.MemoryCopy(m, m1, ahR, ahW)
gm:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = m0
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = m1
	m2 = 1
	goto aT
Du:
	JE = 1
	ahT = 3
	ahU = t6 << (uint(ahT) % 32)
	m0 = t6<<(uint(JE)%32) | base.B2i32(uint32(ahT) < uint32(JE<<(uint(0-base.I32_clz(ahU-JE))%32)-ahU))
	goto gj
Dl:
	t6 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if t6 == 0 {
		m0 = 1
		goto gj
	}
	if uint32(t6) <= 268435455 {
		goto Du
	}
	m2 = 0
	goto aT
Dm:
	m.StepsLeft = b - 1
	aQC = Fn2612(m, t7, 64)
	a = m.M
	b = m.StepsLeft
	mZ = aQC
	goto gi
Dn:
	m2 = 0
	goto aT
Do:
	aQG = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	base.MemoryCopy(m, mZ, aQG, ahS)
	goto Dp
Dq:
	m.StepsLeft = b - 1
	aQI = Fn2612(m, ua, t9)
	a = m.M
	b = m.StepsLeft
	m1 = aQI
	goto gl
Dr:
	m2 = 0
	goto aT
Ds:
	ahV = m0
	goto Dt
CJ:
	aQN = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(i) < uint32(aQN) {
		goto Dv
	}
	ahZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(ahZ+JK<<1))))
	m4 = ai + 2
	if ap <= m4 {
		uc = m3
		ud = m4
		goto ch
	}
	aQQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aQR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	ah0 = 0
	if base.B2i32((aQQ|base.B2i32(aQR&144 != ah0))&1 == ah0)|base.B2i32(m3&64512 != 55296) != 0 {
		uc = m3
		ud = m4
		goto ch
	}
	ah1 = int32(*(*uint16)(unsafe.Add(a, uint32(ahZ+m4<<1))))
	if ah1&64512 != 56320 {
		uc = m3
		ud = m4
		goto ch
	}
	uc = m3<<10 + ah1 - 56613888
	ud = ai + 3
ch:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = uc
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ud
	goto cc
Dv:
	aQO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aQO != 0 {
		goto cc
	}
	aQP = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aQP)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	ahY = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ahY
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(ahY)
	goto cc
CK:
	m.StepsLeft = b - 1
	aQV = Fn2612(m, ue, 8)
	a = m.M
	b = m.StepsLeft
	JO = aQV
	goto CM
CN:
	ah3 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if ah3 != n+24 {
		goto Dw
	}
	ui = *(*int32)(unsafe.Add(a, uint32(ae)))
	aQ0 = *(*int32)(unsafe.Add(a, uint32(ui)+32))
	if uint32(aQ0) <= 63 {
		goto Dx
	}
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+4))
	if uj == 0 {
		goto gn
	}
	JP = *(*int32)(unsafe.Add(a, uint32(uj)+4))
	JQ = (0-JP)&7 + JP
	JR = JQ - -64
	aQ2 = *(*int32)(unsafe.Add(a, uint32(uj)+8))
	if base.B2i32(uint32(aQ2) < uint32(JR))|base.B2i32(uint32(JR) < uint32(JP)) != 0 {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(uj)+4)) = JR
	if JQ != 0 {
		m5 = JQ
		goto gp
	}
gn:
	m.StepsLeft = b - 1
	aQ3 = Fn2611(m, ui, 64)
	a = m.M
	b = m.StepsLeft
	m5 = aQ3
gp:
	if m5 == 0 {
		goto Dy
	}
	aQ4 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ah4 = aQ4 << 2
	if ah4 != 0 {
		goto Dz
	}
DA:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = m5
	m8 = 1
aU:
	if m8 == 0 {
		goto ae
	}
	aRa = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ah9 = aRa
	goto CO
gq:
	JT = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	uk = m6 << 2
	ul = *(*int32)(unsafe.Add(a, uint32(ae)))
	aQ6 = *(*int32)(unsafe.Add(a, uint32(ul)+32))
	if uint32(aQ6) < uint32(uk) {
		goto DB
	}
	um = *(*int32)(unsafe.Add(a, uint32(ul)+4))
	if um == 0 {
		goto gr
	}
	JU = *(*int32)(unsafe.Add(a, uint32(um)+4))
	JV = (0-JU)&7 + JU
	JW = JV + uk
	aQ8 = *(*int32)(unsafe.Add(a, uint32(um)+8))
	if base.B2i32(uint32(aQ8) < uint32(JW))|base.B2i32(uint32(JW) < uint32(JU)) != 0 {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(um)+4)) = JW
	if JV != 0 {
		m7 = JV
		goto gs
	}
gr:
	m.StepsLeft = b - 1
	aQ9 = Fn2611(m, ul, uk)
	a = m.M
	b = m.StepsLeft
	m7 = aQ9
gs:
	if m7 == 0 {
		goto DC
	}
	if JT == 0 {
		goto gt
	}
	if uint32(m6) < uint32(JT) {
		goto DD
	}
	ah7 = JT
DE:
	ah8 = ah7 << 2
	if ah8 == 0 {
		goto gt
	}
	base.MemoryCopy(m, m7, ah3, ah8)
gt:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = m6
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = m7
	m8 = 1
	goto aU
DF:
	JS = 1
	ah5 = 3
	ah6 = uh << (uint(ah5) % 32)
	m6 = uh<<(uint(JS)%32) | base.B2i32(uint32(ah5) < uint32(JS<<(uint(0-base.I32_clz(ah6-JS))%32)-ah6))
	goto gq
Dw:
	uh = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uh == 0 {
		m6 = 1
		goto gq
	}
	if uint32(uh) <= 268435455 {
		goto DF
	}
	m8 = 0
	goto aU
Dx:
	m.StepsLeft = b - 1
	aQ1 = Fn2612(m, ui, 64)
	a = m.M
	b = m.StepsLeft
	m5 = aQ1
	goto gp
Dy:
	m8 = 0
	goto aU
Dz:
	aQ5 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	base.MemoryCopy(m, m5, aQ5, ah4)
	goto DA
DB:
	m.StepsLeft = b - 1
	aQ7 = Fn2612(m, ul, uk)
	a = m.M
	b = m.StepsLeft
	m7 = aQ7
	goto gs
DC:
	m8 = 0
	goto aU
DD:
	ah7 = m6
	goto DE
CB:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Cy:
	m.StepsLeft = b - 1
	aRf = Fn2612(m, un, 12)
	a = m.M
	b = m.StepsLeft
	J1 = aRf
	goto CA
CC:
	m.StepsLeft = b - 1
	aRj = Fn4037(m, aRi, J2)
	a = m.M
	b = m.StepsLeft
	aih = aRj
	goto CD
CE:
	aik = 0
	aRl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if aRl&1 == aik {
		ail = aik
		goto CG
	}
	goto CF
CH:
	aim = *(*int32)(unsafe.Add(a, uint32(c)+4))
	up = *(*int32)(unsafe.Add(a, uint32(aim)))
	aRo = *(*int32)(unsafe.Add(a, uint32(up)+32))
	if uint32(aRo) <= 15 {
		goto DG
	}
	uq = *(*int32)(unsafe.Add(a, uint32(up)+4))
	if uq == 0 {
		goto gu
	}
	J4 = *(*int32)(unsafe.Add(a, uint32(uq)+4))
	J5 = (0-J4)&7 + J4
	J6 = J5 + 16
	aRq = *(*int32)(unsafe.Add(a, uint32(uq)+8))
	if base.B2i32(uint32(aRq) < uint32(J6))|base.B2i32(uint32(J6) < uint32(J4)) != 0 {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(uq)+4)) = J6
	if J5 != 0 {
		fn = J5
		goto DH
	}
gu:
	m.StepsLeft = b - 1
	aRr = Fn2611(m, up, 16)
	a = m.M
	b = m.StepsLeft
	J7 = aRr
DI:
	if J7 == 0 {
		goto m
	}
	fn = J7
DH:
	ur = 0
	*(*int32)(unsafe.Add(a, uint32(fn)+12)) = ur
	*(*uint16)(unsafe.Add(a, uint32(fn)+8)) = uint16(ur)
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(fn))) = 25409020
	aRs = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if aRs == ur {
		goto DJ
	}
	Kb = ur
DK:
	if Kb&21 != 4 {
		goto gv
	}
	ais = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if 0 < ais {
		goto DL
	}
DM:
	*(*int32)(unsafe.Add(a, uint32(fn)+12)) = Kb | 16
gv:
	m.StepsLeft = b - 1
	Fn4277(m, n, fn)
	a = m.M
	b = m.StepsLeft
	aRz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bz = G
	bA = H
	bB = I
	cQ = aRz
	e = c
	ce = n
	bC = J
	cz = ah
	al = i
	bD = K
	bE = L
	bF = N
	bG = O
	bH = P
	bI = Q
	bJ = R
	bK = S
	bL = T
	bM = U
	bN = V
	bO = W
	bP = X
	bQ = Y
	goto f
DG:
	m.StepsLeft = b - 1
	aRp = Fn2612(m, up, 16)
	a = m.M
	b = m.StepsLeft
	J7 = aRp
	goto DI
DJ:
	ain = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if 0 < ain {
		goto DN
	}
	aio = 1
	aip = ain<<(uint(aio)%32) | aio
	m.StepsLeft = b - 1
	J8 = Fn4037(m, aim, aip)
	a = m.M
	b = m.StepsLeft
	J9 = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if 0 < J9 {
		goto DO
	}
	Ka = J9
DP:
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = aip
	*(*int32)(unsafe.Add(a, uint32(cI))) = J8
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = Ka + 1
	*(*int64)(unsafe.Add(a, uint32(J8+Ka<<3))) = 4785070309113856
DQ:
	aRw = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	air = aRw ^ 1
	*(*int32)(unsafe.Add(a, uint32(fn)+12)) = air
	Kb = air
	goto DK
DN:
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = 1
	aRt = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int64)(unsafe.Add(a, uint32(aRt))) = 4785070309113856
	goto DQ
DO:
	aiq = J9 << 3
	if aiq != 0 {
		goto DR
	}
DS:
	aRv = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	Ka = aRv
	goto DP
DR:
	aRu = *(*int32)(unsafe.Add(a, uint32(cI)))
	base.MemoryCopy(m, J8, aRu, aiq)
	goto DS
DL:
	aRx = *(*int32)(unsafe.Add(a, uint32(cI)))
	ait = ais
	Kc = aRx
DT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aRy = *(*int32)(unsafe.Add(a, uint32(Kc)))
	if uint32(aRy) < 65536 {
		goto gv
	}
	aiu = ait - 1
	if aiu != 0 {
		ait = aiu
		Kc = Kc + 8
		goto DT
	}
	goto DM
CI:
	aRC = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if !(uint32(i) < uint32(aRC)) {
		aRE = *(*int32)(unsafe.Add(a, uint32(c)+28))
		aRF = int32(*(*uint16)(unsafe.Add(a, uint32(aRE+us<<1))))
		*(*int32)(unsafe.Add(a, uint32(c)+44)) = aiv + 2
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = aRF
		goto f4
	}
	aiw = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aiw
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aiw)
	aRD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aRD)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Kd
	aix = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	aiy = -1
	if 65535 < uint32(aix) {
		goto DU
	}
	aiz = aiy
DV:
	if aix == 2097152 {
		goto DW
	}
	aiA = aiz
DX:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aiA + us
	goto f4
DU:
	aiz = -2
	goto DV
DW:
	aiA = aiy
	goto DX
Co:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Cl:
	m.StepsLeft = b - 1
	aRM = Fn2612(m, ut, 12)
	a = m.M
	b = m.StepsLeft
	Kh = aRM
	goto Cn
Cp:
	m.StepsLeft = b - 1
	aRQ = Fn4037(m, aRP, Ki)
	a = m.M
	b = m.StepsLeft
	aiH = aRQ
	goto Cq
Cr:
	aiJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uw = *(*int32)(unsafe.Add(a, uint32(aiJ)))
	aRR = *(*int32)(unsafe.Add(a, uint32(uw)+32))
	if uint32(aRR) <= 15 {
		goto DY
	}
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+4))
	if ux == 0 {
		goto gw
	}
	Kk = *(*int32)(unsafe.Add(a, uint32(ux)+4))
	Kl = (0-Kk)&7 + Kk
	Km = Kl + 16
	aRT = *(*int32)(unsafe.Add(a, uint32(ux)+8))
	if base.B2i32(uint32(aRT) < uint32(Km))|base.B2i32(uint32(Km) < uint32(Kk)) != 0 {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(ux)+4)) = Km
	if Kl != 0 {
		gn = Kl
		goto DZ
	}
gw:
	m.StepsLeft = b - 1
	aRU = Fn2611(m, uw, 16)
	a = m.M
	b = m.StepsLeft
	Kn = aRU
D0:
	if Kn == 0 {
		goto m
	}
	gn = Kn
DZ:
	*(*int32)(unsafe.Add(a, uint32(gn))) = gn + 4
	aiK = 0
	*(*int32)(unsafe.Add(a, uint32(gn)+12)) = aiK
	*(*int32)(unsafe.Add(a, uint32(gn)+8)) = aiJ
	*(*int32)(unsafe.Add(a, uint32(gn)+4)) = aiK
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = gn
	aRV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	aiL = gn
	Ko = aRV
	goto Cs
DY:
	m.StepsLeft = b - 1
	aRS = Fn2612(m, uw, 16)
	a = m.M
	b = m.StepsLeft
	Kn = aRS
	goto D0
Ct:
	aRX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if aRX&1 == 0 {
		aiM = uv
		goto Cv
	}
	goto Cu
Cw:
	Kp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aiN < 0 {
		goto D1
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Kp
	uy = *(*int32)(unsafe.Add(a, uint32(Kp)))
	aR2 = *(*int32)(unsafe.Add(a, uint32(uy)+32))
	if uint32(aR2) <= 15 {
		goto D2
	}
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+4))
	if uz == 0 {
		goto gx
	}
	Kq = *(*int32)(unsafe.Add(a, uint32(uz)+4))
	Kr = (0-Kq)&7 + Kq
	Ks = Kr + 16
	aR4 = *(*int32)(unsafe.Add(a, uint32(uz)+8))
	if base.B2i32(uint32(aR4) < uint32(Ks))|base.B2i32(uint32(Ks) < uint32(Kq)) != 0 {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(uz)+4)) = Ks
	if Kr != 0 {
		aiO = Kr
		goto gy
	}
gx:
	m.StepsLeft = b - 1
	aR5 = Fn2611(m, uy, 16)
	a = m.M
	b = m.StepsLeft
	Kt = aR5
D3:
	if Kt != 0 {
		aiO = Kt
		goto gy
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D1:
	m.StepsLeft = b - 1
	aR0 = Fn4279(m, Kp, i+236, i+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4280(m, n, aR0)
	a = m.M
	b = m.StepsLeft
	aR1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bz = G
	bA = H
	bB = I
	cQ = aR1
	e = c
	ce = n
	bC = J
	cz = ah
	al = i
	bD = K
	bE = L
	bF = N
	bG = O
	bH = P
	bI = Q
	bJ = R
	bK = S
	bL = T
	bM = U
	bN = V
	bO = W
	bP = X
	bQ = Y
	goto f
D4:
	m.StepsLeft = b - 1
	Fn4280(m, n, aR8)
	a = m.M
	b = m.StepsLeft
	aR9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bz = G
	bA = H
	bB = I
	cQ = aR9
	e = c
	ce = n
	bC = J
	cz = ah
	al = i
	bD = K
	bE = L
	bF = N
	bG = O
	bH = P
	bI = Q
	bJ = R
	bK = S
	bL = T
	bM = U
	bN = V
	bO = W
	bP = X
	bQ = Y
	goto f
gy:
	aR6 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aR7 = *(*int32)(unsafe.Add(a, uint32(i+236)))
	m.StepsLeft = b - 1
	aR8 = Fn4155(m, aiO, aR6, aR7, 0)
	a = m.M
	b = m.StepsLeft
	goto D4
D2:
	m.StepsLeft = b - 1
	aR3 = Fn2612(m, uy, 16)
	a = m.M
	b = m.StepsLeft
	Kt = aR3
	goto D3
Cx:
	aSb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if !(uint32(i) < uint32(aSb)) {
		aSd = *(*int32)(unsafe.Add(a, uint32(c)+28))
		aSe = int32(*(*uint16)(unsafe.Add(a, uint32(aSd+uA<<1))))
		*(*int32)(unsafe.Add(a, uint32(c)+44)) = aiP + 2
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = aSe
		goto f2
	}
	aiQ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aiQ
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aiQ)
	aSc = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aSc)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Ku
	aiR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	aiS = -1
	if 65535 < uint32(aiR) {
		goto D5
	}
	aiT = aiS
D6:
	if aiR == 2097152 {
		goto D7
	}
	aiU = aiT
D8:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aiU + uA
	goto f2
D5:
	aiT = -2
	goto D6
D7:
	aiU = aiS
	goto D8
BR:
	aiX = -2
	goto BS
BT:
	aiY = aiW
	goto BU
BV:
	aSs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dt = aSs
	fq = aiZ
	goto t
BX:
	if uint32(ju) < uint32(nb) {
		goto D9
	}
	ai3 = 1
	uD = hv + ai3
	uE = int32(*(*uint16)(unsafe.Add(a, uint32(dL+hv<<(uint(ai3)%32)))))
	if base.B2i32(jv&base.B2i32(uD < ba) == 0)|base.B2i32(uE&64512 != 55296) != 0 {
		uF = uE
		uG = uD
		goto gz
	}
	ai4 = int32(*(*uint16)(unsafe.Add(a, uint32(dL+uD<<1))))
	if ai4&64512 != 56320 {
		uF = uE
		uG = uD
		goto gz
	}
	uF = uE<<10 + ai4 - 56613888
	uG = hv + 2
gz:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = uF
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = uG
	dM = uF
	cc = uG
	dk = uC
	goto b7
D9:
	if uC&1 != 0 {
		goto Ea
	}
	aSl = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aSl)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ba
	ai1 = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ai1
	Kw = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Kw
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(Kw)
	if 65535 < uint32(nc) {
		goto Eb
	}
	ai2 = -1
Ec:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai2 + hv
	dM = ai1
	cc = ba
	dk = Kw
	goto b7
Ea:
	dM = nc
	cc = hv
	dk = 1
	goto b7
Eb:
	ai2 = -2
	goto Ec
BZ:
	if cc < ba {
		goto Ed
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	dt = ba
	fq = c5
	goto t
B0:
	if dM != 63 {
		goto Ee
	}
	if cc < ba {
		goto Ef
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	dt = ba
	fq = c5
	goto t
BY:
	if dM == 2097152 {
		dt = ba
		fq = c5
		goto t
	}
	ai6 = dM
	hw = cc
	uH = dM
	ai7 = cc
	uI = dk
	uJ = dk
	hx = 0
Eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hw < ba {
		goto Eh
	}
	aSo = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aSo)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hu
	ajb = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ajb
	ajc = hu
	ajd = hu
	aje = uI
	ajf = uJ
	ajg = ajb
Ei:
	hy = ajg
	eb = ajc
	gp = 2097152
	hz = ajd
	nf = aje
	hA = ajf
gA:
	switch uH - 91 {
	case 0:
		goto Ej
	case 1:
		goto Ek
	case 2:
		goto El
	default:
		jw = hy
		ni = eb
		jx = gp
		jy = hz
		nj = hA
		nk = hx
	}
aV:
	if jx != 2097152 {
		ai6 = jw
		hw = ni
		uH = jx
		ai7 = jy
		uI = nf
		uJ = nj
		hx = nk
		goto Eg
	}
	uV = jw
	uW = jy
	uX = nf
	goto b8
Eh:
	if uint32(ju) < uint32(nb) {
		goto Em
	}
	ai9 = 1
	uK = hw + ai9
	uL = int32(*(*uint16)(unsafe.Add(a, uint32(dL+hw<<(uint(ai9)%32)))))
	if base.B2i32(jv&base.B2i32(uK < ba) == 0)|base.B2i32(uL&64512 != 55296) != 0 {
		nd = uL
		ne = uK
		goto gB
	}
	aja = int32(*(*uint16)(unsafe.Add(a, uint32(dL+uK<<1))))
	if aja&64512 != 56320 {
		nd = uL
		ne = uK
		goto gB
	}
	nd = uL<<10 + aja - 56613888
	ne = hw + 2
gB:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = nd
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ne
	hy = nd
	eb = ne
	gp = nd
	hz = ne
	nf = uI
	hA = uJ
	goto gA
Em:
	if uJ&1 != 0 {
		goto En
	}
	aSn = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aSn)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	Kx = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Kx
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(Kx)
	if 65535 < uint32(uH) {
		goto Eo
	}
	ai8 = -1
Ep:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai8 + hw
	ajc = ba
	ajd = ba
	aje = Kx
	ajf = 1
	ajg = 2097152
	goto Ei
En:
	hy = ai6
	eb = hw
	gp = uH
	hz = ai7
	nf = uI
	hA = 1
	goto gA
Eo:
	ai8 = -2
	goto Ep
El:
	if hx == 0 {
		uV = hy
		uW = hz
		uX = nf
		goto b8
	}
	jw = hy
	ni = eb
	jx = gp
	jy = hz
	nj = hA
	nk = hx - 1
	goto aV
Ej:
	jw = hy
	ni = eb
	jx = gp
	jy = hz
	nj = hA
	nk = hx + int32(uint32(ai0)>>7)
	goto aV
Ek:
	if !(eb < ba) {
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
		dt = ba
		fq = c5
		goto t
	}
	if uint32(ju) < uint32(nb) {
		goto Eq
	}
	ajl = 1
	uM = eb + ajl
	uN = int32(*(*uint16)(unsafe.Add(a, uint32(dL+eb<<(uint(ajl)%32)))))
	if base.B2i32(jv&base.B2i32(uM < ba) == 0)|base.B2i32(uN&64512 != 55296) != 0 {
		ng = uN
		nh = uM
		goto gC
	}
	ajm = int32(*(*uint16)(unsafe.Add(a, uint32(dL+uM<<1))))
	if ajm&64512 != 56320 {
		ng = uN
		nh = uM
		goto gC
	}
	ng = uN<<10 + ajm - 56613888
	nh = eb + 2
gC:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ng
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = nh
	jw = ng
	ni = nh
	jx = ng
	jy = nh
	nj = hA
	nk = hx
	goto aV
Eq:
	if hA&1 != 0 {
		goto Er
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	ajh = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ajh
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(ajh)
	aji = -1
	if 65535 < uint32(gp) {
		goto Es
	}
	ajj = aji
Et:
	if gp == 2097152 {
		goto Eu
	}
	ajk = ajj
Ev:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ajk + eb
	dt = ba
	fq = c5
	goto t
Er:
	jw = hy
	ni = eb
	jx = gp
	jy = hz
	nj = 1
	nk = hx
	goto aV
Es:
	ajj = -2
	goto Et
Eu:
	ajk = aji
	goto Ev
gD:
	fo = ajs
	gr = ajt
	gs = dk
	fp = c5 + 1
	goto E
Ee:
	ajs = dM
	ajt = cc
	goto gD
Ew:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jz
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hB
	if jz != 60 {
		fo = jz
		gr = hB
		gs = dk
		fp = c5
		goto E
	}
	if hB < ba {
		goto Ex
	}
	aSq = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aSq)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hu
	ajp = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ajp
	ajq = ajp
	ajr = hu
Ey:
	aSr = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(aSr)
	ajs = ajq
	ajt = ajr
	goto gD
Ef:
	if uint32(ju) < uint32(nb) {
		goto Ez
	}
	ajn = 1
	hB = cc + ajn
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(dL+cc<<(uint(ajn)%32)))))
	if base.B2i32(jv&base.B2i32(hB < ba) == 0)|base.B2i32(jz&64512 != 55296) != 0 {
		goto Ew
	}
	uO = int32(*(*uint16)(unsafe.Add(a, uint32(dL+hB<<1))))
	aSp = base.B2i32(uO&64512 == 56320)
	if uO&64512 == 56320 {
		goto EA
	}
	Kz = jz
EB:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Kz
	if uO&64512 == 56320 {
		goto EC
	}
	KA = hB
ED:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = KA
	fo = Kz
	gr = KA
	gs = dk
	fp = c5
	goto E
Ez:
	if dk&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
		Ky = 1
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = Ky
		*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(Ky)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = cc - Ky
		dt = ba
		fq = c5
		goto t
	}
	fo = 63
	gr = cc
	gs = 1
	fp = c5
	goto E
EA:
	Kz = uO + jz<<10 - 56613888
	goto EB
EC:
	KA = cc + 2
	goto ED
Ex:
	uP = int32(*(*uint16)(unsafe.Add(a, uint32(dL+hB<<1))))
	uQ = cc + 2
	if base.B2i32(jv&base.B2i32(uQ < ba) == 0)|base.B2i32(uP&64512 != 55296) != 0 {
		gq = uP
		jA = uQ
		goto gE
	}
	ajo = int32(*(*uint16)(unsafe.Add(a, uint32(dL+uQ<<1))))
	if ajo&64512 != 56320 {
		gq = uP
		jA = uQ
		goto gE
	}
	gq = uP<<10 + ajo - 56613888
	jA = cc + 3
gE:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gq
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = jA
	if gq == 33 {
		fo = gq
		gr = jA
		gs = dk
		fp = c5
		goto E
	}
	if gq != 61 {
		ajq = gq
		ajr = jA
		goto Ey
	}
	fo = gq
	gr = jA
	gs = dk
	fp = c5
	goto E
Ed:
	if uint32(ju) < uint32(nb) {
		goto EE
	}
	ajy = 1
	uR = cc + ajy
	uS = int32(*(*uint16)(unsafe.Add(a, uint32(dL+cc<<(uint(ajy)%32)))))
	if base.B2i32(jv&base.B2i32(uR < ba) == 0)|base.B2i32(uS&64512 != 55296) != 0 {
		uT = uS
		uU = uR
		goto gF
	}
	ajz = int32(*(*uint16)(unsafe.Add(a, uint32(dL+uR<<1))))
	if ajz&64512 != 56320 {
		uT = uS
		uU = uR
		goto gF
	}
	uT = uS<<10 + ajz - 56613888
	uU = cc + 2
gF:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = uT
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = uU
	fo = uT
	gr = uU
	gs = dk
	fp = c5
	goto E
EE:
	if dk&1 != 0 {
		goto EF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	aju = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aju
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aju)
	ajv = -1
	if 65535 < uint32(dM) {
		goto EG
	}
	ajw = ajv
EH:
	if dM == 2097152 {
		goto EI
	}
	ajx = ajw
EJ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ajx + cc
	dt = ba
	fq = c5
	goto t
EF:
	uV = dM
	uW = cc
	uX = 1
	goto b8
EG:
	ajw = -2
	goto EH
EI:
	ajx = ajv
	goto EJ
B1:
	aSv = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(ju) < uint32(aSv) {
		goto EK
	}
	aSy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aSz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	ajA = 0
	KC = 1
	uY = ht + KC
	ajB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	uZ = int32(*(*uint16)(unsafe.Add(a, uint32(ajB+ht<<(uint(KC)%32)))))
	if base.B2i32((aSy|base.B2i32(aSz&144 != ajA))&KC == ajA)|base.B2i32(dt <= uY)|base.B2i32(uZ&64512 != 55296) != 0 {
		KD = uY
		KE = uZ
		goto gG
	}
	ajC = int32(*(*uint16)(unsafe.Add(a, uint32(ajB+uY<<1))))
	if ajC&64512 != 56320 {
		KD = uY
		KE = uZ
		goto gG
	}
	KD = ht + 2
	KE = uZ<<10 + ajC - 56613888
gG:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = KE
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = KD
	goto b9
EK:
	aSw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aSw != 0 {
		goto b9
	}
	aSx = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aSx)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dt
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	KB = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = KB
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(KB)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ht - KB
	goto b9
B2:
	aSG = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(aSF) < uint32(aSG) {
		goto EL
	}
	ajK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nl = int32(*(*uint16)(unsafe.Add(a, uint32(ajK+u0<<1))))
	nm = KG + 2
	if u1 <= nm {
		u2 = nl
		u3 = nm
		goto ci
	}
	aSJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aSK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	ajL = 0
	if base.B2i32((aSJ|base.B2i32(aSK&144 != ajL))&1 == ajL)|base.B2i32(nl&64512 != 55296) != 0 {
		u2 = nl
		u3 = nm
		goto ci
	}
	ajM = int32(*(*uint16)(unsafe.Add(a, uint32(ajK+nm<<1))))
	if ajM&64512 != 56320 {
		u2 = nl
		u3 = nm
		goto ci
	}
	u2 = nl<<10 + ajM - 56613888
	u3 = KG + 3
ci:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u3
	goto ca
EL:
	aSH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aSH != 0 {
		goto ca
	}
	ajF = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ajF
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(ajF)
	aSI = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aSI)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u1
	ajG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	ajH = -1
	if 65535 < uint32(ajG) {
		goto EM
	}
	ajI = ajH
EN:
	if ajG == 2097152 {
		goto EO
	}
	ajJ = ajI
EP:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ajJ + u0
	goto ca
EM:
	ajI = -2
	goto EN
EO:
	ajJ = ajH
	goto EP
B3:
	aSM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aSM != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 24
	aSN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aSN)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	aSO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aSO)
	aSP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aSQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aSQ
	ajN = -1
	if 65535 < uint32(KH) {
		goto EQ
	}
	ajO = ajN
ER:
	if KH == 2097152 {
		goto ES
	}
	ajP = ajO
ET:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aSP + ajP
	goto Y
EQ:
	ajO = -2
	goto ER
ES:
	ajP = ajN
	goto ET
B4:
	aSR = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(i) < uint32(aSR) {
		goto EU
	}
	aSU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aSV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	ajQ = 0
	KJ = 1
	u5 = nn + KJ
	ajR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u6 = int32(*(*uint16)(unsafe.Add(a, uint32(ajR+nn<<(uint(KJ)%32)))))
	if base.B2i32((aSU|base.B2i32(aSV&144 != ajQ))&KJ == ajQ)|base.B2i32(u4 <= u5)|base.B2i32(u6&64512 != 55296) != 0 {
		KK = u6
		KL = u5
		goto gH
	}
	ajS = int32(*(*uint16)(unsafe.Add(a, uint32(ajR+u5<<1))))
	if ajS&64512 != 56320 {
		KK = u6
		KL = u5
		goto gH
	}
	KK = u6<<10 + ajS - 56613888
	KL = nn + 2
gH:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = KK
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = KL
	goto cb
EU:
	aSS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aSS != 0 {
		goto cb
	}
	aST = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aST)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	KI = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = KI
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(KI)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = nn - KI
	goto cb
B7:
	KS = 1
	ajY = ajV - KS
	if ajY != 0 {
		KQ = KQ + KS
		KR = KR + KS
		ajV = ajY
		goto B6
	}
	KT = KP
	goto fY
Cf:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Cb:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B8:
	m.StepsLeft = b - 1
	aS0 = Fn2612(m, u8, 20)
	a = m.M
	b = m.StepsLeft
	KX = aS0
	goto Ca
Cc:
	m.StepsLeft = b - 1
	aS5 = Fn2612(m, va, 4)
	a = m.M
	b = m.StepsLeft
	K1 = aS5
	goto Ce
Cg:
	aj4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+236)) = aj4
	vc = *(*int32)(unsafe.Add(a, uint32(aj4)))
	aS8 = *(*int32)(unsafe.Add(a, uint32(vc)+32))
	if uint32(aS8) <= 11 {
		goto EV
	}
	vd = *(*int32)(unsafe.Add(a, uint32(vc)+4))
	if vd == 0 {
		goto gI
	}
	K2 = *(*int32)(unsafe.Add(a, uint32(vd)+4))
	K3 = (0-K2)&7 + K2
	K4 = K3 + 12
	aTa = *(*int32)(unsafe.Add(a, uint32(vd)+8))
	if base.B2i32(uint32(aTa) < uint32(K4))|base.B2i32(uint32(K4) < uint32(K2)) != 0 {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(vd)+4)) = K4
	if K3 != 0 {
		hC = K3
		goto EW
	}
gI:
	m.StepsLeft = b - 1
	aTb = Fn2611(m, vc, 12)
	a = m.M
	b = m.StepsLeft
	K5 = aTb
EX:
	if K5 == 0 {
		goto EY
	}
	hC = K5
EW:
	aTc = *(*int32)(unsafe.Add(a, uint32(i+236)))
	K6 = *(*int32)(unsafe.Add(a, uint32(aj1)))
	K7 = 0
	*(*int32)(unsafe.Add(a, uint32(hC)+8)) = K7
	*(*int32)(unsafe.Add(a, uint32(hC)+4)) = K6
	*(*int32)(unsafe.Add(a, uint32(hC))) = K7
	if K7 < K6 {
		goto EZ
	}
	aj5 = 0
E0:
	*(*int32)(unsafe.Add(a, uint32(hC))) = aj5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hC
	ec = hC
	goto Ch
EY:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
EV:
	m.StepsLeft = b - 1
	aS9 = Fn2612(m, vc, 12)
	a = m.M
	b = m.StepsLeft
	K5 = aS9
	goto EX
EZ:
	m.StepsLeft = b - 1
	aTd = Fn3989(m, aTc, K6)
	a = m.M
	b = m.StepsLeft
	aj5 = aTd
	goto E0
Ci:
	*(*int32)(unsafe.Add(a, uint32(ec)+8)) = K8 + 1
	aTe = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(aTe+K8<<2))) = eA
	goto Y
Cj:
	aj9 = La << 2
	if aj9 != 0 {
		goto E1
	}
E2:
	aTh = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	Lb = aTh
	goto Ck
E1:
	aTg = *(*int32)(unsafe.Add(a, uint32(ec)))
	base.MemoryCopy(m, K9, aTg, aj9)
	goto E2
BM:
	jB = m.G0
	akb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	akc = -1
	ve = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if 65535 < uint32(ve) {
		goto E3
	}
	akd = akc
E4:
	if ve == 2097152 {
		goto E5
	}
	ake = akd
E6:
	hD = akb + ake
	akf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ve == 2097152 {
		goto E7
	}
	akg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hE = bb + 1
	aTr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	jC = aTr | base.B2i32(akg&144 != 0)
	aTs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	no = *(*int32)(unsafe.Add(a, uint32(c)+72))
	np = ve
	hF = akb
	vf = aTs
	c6 = akf
E8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hF < bb {
		goto E9
	}
	aTu = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aTu)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hE
	akl = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = akl
	dO = akl
	cd = hE
	dl = vf
cj:
	switch np - 91 {
	case 0:
		goto Fa
	case 1:
		goto Fb
	default:
	}
	if np == 40 {
		goto Fc
	}
	vy = dO
	vz = cd
	vA = dl
ck:
	fr = vy
	gw = vz
	gx = vA
	fs = c6
F:
	if fr != 2097152 {
		np = fr
		hF = gw
		vf = gx
		c6 = fs
		goto E8
	}
	du = bb
	ft = fs
u:
	aTB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+67)) = uint8(aTB)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ft
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hD
	aTC = base.B2i32(hD < du)
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aTC)
	if hD < du {
		goto Fd
	}
	aTI = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aTI)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = du + 1
cl:
	goto BN
E3:
	akd = -2
	goto E4
E5:
	ake = akc
	goto E6
E7:
	aTA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	du = aTA
	ft = akf
	goto u
E9:
	if uint32(jB) < uint32(no) {
		goto Fe
	}
	akj = 1
	vg = hF + akj
	vh = int32(*(*uint16)(unsafe.Add(a, uint32(dN+hF<<(uint(akj)%32)))))
	if base.B2i32(jC&base.B2i32(vg < bb) == 0)|base.B2i32(vh&64512 != 55296) != 0 {
		vi = vh
		vj = vg
		goto gJ
	}
	akk = int32(*(*uint16)(unsafe.Add(a, uint32(dN+vg<<1))))
	if akk&64512 != 56320 {
		vi = vh
		vj = vg
		goto gJ
	}
	vi = vh<<10 + akk - 56613888
	vj = hF + 2
gJ:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = vi
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = vj
	dO = vi
	cd = vj
	dl = vf
	goto cj
Fe:
	if vf&1 != 0 {
		goto Ff
	}
	aTt = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aTt)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bb
	akh = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = akh
	Le = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Le
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(Le)
	if 65535 < uint32(np) {
		goto Fg
	}
	aki = -1
Fh:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aki + hF
	dO = akh
	cd = bb
	dl = Le
	goto cj
Ff:
	dO = np
	cd = hF
	dl = 1
	goto cj
Fg:
	aki = -2
	goto Fh
Fb:
	if cd < bb {
		goto Fi
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	du = bb
	ft = c6
	goto u
Fc:
	if dO != 63 {
		goto Fj
	}
	if cd < bb {
		goto Fk
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	du = bb
	ft = c6
	goto u
Fa:
	if dO == 2097152 {
		du = bb
		ft = c6
		goto u
	}
	akm = dO
	hG = cd
	vk = dO
	akn = cd
	vl = dl
	vm = dl
	hH = 0
Fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hG < bb {
		goto Fm
	}
	aTw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aTw)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hE
	akr = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = akr
	aks = hE
	akt = hE
	aku = vl
	akv = vm
	akw = akr
Fn:
	hI = akw
	ed = aks
	gu = 2097152
	hJ = akt
	ns = aku
	hK = akv
gK:
	switch vk - 91 {
	case 0:
		goto Fo
	case 1:
		goto Fp
	case 2:
		goto Fq
	default:
		jD = hI
		nv = ed
		jE = gu
		jF = hJ
		nw = hK
		nx = hH
	}
aW:
	if jE != 2097152 {
		akm = jD
		hG = nv
		vk = jE
		akn = jF
		vl = ns
		vm = nw
		hH = nx
		goto Fl
	}
	vy = jD
	vz = jF
	vA = ns
	goto ck
Fm:
	if uint32(jB) < uint32(no) {
		goto Fr
	}
	akp = 1
	vn = hG + akp
	vo = int32(*(*uint16)(unsafe.Add(a, uint32(dN+hG<<(uint(akp)%32)))))
	if base.B2i32(jC&base.B2i32(vn < bb) == 0)|base.B2i32(vo&64512 != 55296) != 0 {
		nq = vo
		nr = vn
		goto gL
	}
	akq = int32(*(*uint16)(unsafe.Add(a, uint32(dN+vn<<1))))
	if akq&64512 != 56320 {
		nq = vo
		nr = vn
		goto gL
	}
	nq = vo<<10 + akq - 56613888
	nr = hG + 2
gL:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = nq
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = nr
	hI = nq
	ed = nr
	gu = nq
	hJ = nr
	ns = vl
	hK = vm
	goto gK
Fr:
	if vm&1 != 0 {
		goto Fs
	}
	aTv = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aTv)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	Lf = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Lf
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(Lf)
	if 65535 < uint32(vk) {
		goto Ft
	}
	ako = -1
Fu:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ako + hG
	aks = bb
	akt = bb
	aku = Lf
	akv = 1
	akw = 2097152
	goto Fn
Fs:
	hI = akm
	ed = hG
	gu = vk
	hJ = akn
	ns = vl
	hK = 1
	goto gK
Ft:
	ako = -2
	goto Fu
Fq:
	if hH == 0 {
		vy = hI
		vz = hJ
		vA = ns
		goto ck
	}
	jD = hI
	nv = ed
	jE = gu
	jF = hJ
	nw = hK
	nx = hH - 1
	goto aW
Fo:
	jD = hI
	nv = ed
	jE = gu
	jF = hJ
	nw = hK
	nx = hH + int32(uint32(akg)>>7)
	goto aW
Fp:
	if !(ed < bb) {
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
		du = bb
		ft = c6
		goto u
	}
	if uint32(jB) < uint32(no) {
		goto Fv
	}
	akB = 1
	vp = ed + akB
	vq = int32(*(*uint16)(unsafe.Add(a, uint32(dN+ed<<(uint(akB)%32)))))
	if base.B2i32(jC&base.B2i32(vp < bb) == 0)|base.B2i32(vq&64512 != 55296) != 0 {
		nt = vq
		nu = vp
		goto gM
	}
	akC = int32(*(*uint16)(unsafe.Add(a, uint32(dN+vp<<1))))
	if akC&64512 != 56320 {
		nt = vq
		nu = vp
		goto gM
	}
	nt = vq<<10 + akC - 56613888
	nu = ed + 2
gM:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = nt
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = nu
	jD = nt
	nv = nu
	jE = nt
	jF = nu
	nw = hK
	nx = hH
	goto aW
Fv:
	if hK&1 != 0 {
		goto Fw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	akx = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = akx
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(akx)
	aky = -1
	if 65535 < uint32(gu) {
		goto Fx
	}
	akz = aky
Fy:
	if gu == 2097152 {
		goto Fz
	}
	akA = akz
FA:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = akA + ed
	du = bb
	ft = c6
	goto u
Fw:
	jD = hI
	nv = ed
	jE = gu
	jF = hJ
	nw = 1
	nx = hH
	goto aW
Fx:
	akz = -2
	goto Fy
Fz:
	akA = aky
	goto FA
gN:
	fr = akI
	gw = akJ
	gx = dl
	fs = c6 + 1
	goto F
Fj:
	akI = dO
	akJ = cd
	goto gN
FB:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jG
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hL
	if jG != 60 {
		fr = jG
		gw = hL
		gx = dl
		fs = c6
		goto F
	}
	if hL < bb {
		goto FC
	}
	aTy = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aTy)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hE
	akF = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = akF
	akG = akF
	akH = hE
FD:
	aTz = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(aTz)
	akI = akG
	akJ = akH
	goto gN
Fk:
	if uint32(jB) < uint32(no) {
		goto FE
	}
	akD = 1
	hL = cd + akD
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(dN+cd<<(uint(akD)%32)))))
	if base.B2i32(jC&base.B2i32(hL < bb) == 0)|base.B2i32(jG&64512 != 55296) != 0 {
		goto FB
	}
	vr = int32(*(*uint16)(unsafe.Add(a, uint32(dN+hL<<1))))
	aTx = base.B2i32(vr&64512 == 56320)
	if vr&64512 == 56320 {
		goto FF
	}
	Lh = jG
FG:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Lh
	if vr&64512 == 56320 {
		goto FH
	}
	Li = hL
FI:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Li
	fr = Lh
	gw = Li
	gx = dl
	fs = c6
	goto F
FE:
	if dl&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
		Lg = 1
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = Lg
		*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(Lg)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = cd - Lg
		du = bb
		ft = c6
		goto u
	}
	fr = 63
	gw = cd
	gx = 1
	fs = c6
	goto F
FF:
	Lh = vr + jG<<10 - 56613888
	goto FG
FH:
	Li = cd + 2
	goto FI
FC:
	vs = int32(*(*uint16)(unsafe.Add(a, uint32(dN+hL<<1))))
	vt = cd + 2
	if base.B2i32(jC&base.B2i32(vt < bb) == 0)|base.B2i32(vs&64512 != 55296) != 0 {
		gv = vs
		jH = vt
		goto gO
	}
	akE = int32(*(*uint16)(unsafe.Add(a, uint32(dN+vt<<1))))
	if akE&64512 != 56320 {
		gv = vs
		jH = vt
		goto gO
	}
	gv = vs<<10 + akE - 56613888
	jH = cd + 3
gO:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gv
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = jH
	if gv == 33 {
		fr = gv
		gw = jH
		gx = dl
		fs = c6
		goto F
	}
	if gv != 61 {
		akG = gv
		akH = jH
		goto FD
	}
	fr = gv
	gw = jH
	gx = dl
	fs = c6
	goto F
Fi:
	if uint32(jB) < uint32(no) {
		goto FJ
	}
	akO = 1
	vu = cd + akO
	vv = int32(*(*uint16)(unsafe.Add(a, uint32(dN+cd<<(uint(akO)%32)))))
	if base.B2i32(jC&base.B2i32(vu < bb) == 0)|base.B2i32(vv&64512 != 55296) != 0 {
		vw = vv
		vx = vu
		goto gP
	}
	akP = int32(*(*uint16)(unsafe.Add(a, uint32(dN+vu<<1))))
	if akP&64512 != 56320 {
		vw = vv
		vx = vu
		goto gP
	}
	vw = vv<<10 + akP - 56613888
	vx = cd + 2
gP:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = vw
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = vx
	fr = vw
	gw = vx
	gx = dl
	fs = c6
	goto F
FJ:
	if dl&1 != 0 {
		goto FK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	akK = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = akK
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(akK)
	akL = -1
	if 65535 < uint32(dO) {
		goto FL
	}
	akM = akL
FM:
	if dO == 2097152 {
		goto FN
	}
	akN = akM
FO:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = akN + cd
	du = bb
	ft = c6
	goto u
FK:
	vy = dO
	vz = cd
	vA = 1
	goto ck
FL:
	akM = -2
	goto FM
FN:
	akN = akL
	goto FO
Fd:
	aTD = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(jB) < uint32(aTD) {
		goto FP
	}
	aTG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aTH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	akQ = 0
	Lk = 1
	vB = hD + Lk
	akR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	vC = int32(*(*uint16)(unsafe.Add(a, uint32(akR+hD<<(uint(Lk)%32)))))
	if base.B2i32((aTG|base.B2i32(aTH&144 != akQ))&Lk == akQ)|base.B2i32(du <= vB)|base.B2i32(vC&64512 != 55296) != 0 {
		Ll = vB
		Lm = vC
		goto gQ
	}
	akS = int32(*(*uint16)(unsafe.Add(a, uint32(akR+vB<<1))))
	if akS&64512 != 56320 {
		Ll = vB
		Lm = vC
		goto gQ
	}
	Ll = hD + 2
	Lm = vC<<10 + akS - 56613888
gQ:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Lm
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Ll
	goto cl
FP:
	aTE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aTE != 0 {
		goto cl
	}
	aTF = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aTF)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = du
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	Lj = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Lj
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(Lj)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hD - Lj
	goto cl
BO:
	aTL = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(i) < uint32(aTL) {
		goto FQ
	}
	akY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nz = int32(*(*uint16)(unsafe.Add(a, uint32(akY+fm<<1))))
	if ny <= ai {
		vE = nz
		vF = ai
		goto cm
	}
	aTO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aTP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	akZ = 0
	if base.B2i32((aTO|base.B2i32(aTP&144 != akZ))&1 == akZ)|base.B2i32(nz&64512 != 55296) != 0 {
		vE = nz
		vF = ai
		goto cm
	}
	ak0 = int32(*(*uint16)(unsafe.Add(a, uint32(akY+ai<<1))))
	if ak0&64512 != 56320 {
		vE = nz
		vF = ai
		goto cm
	}
	vE = nz<<10 + ak0 - 56613888
	vF = ai + 1
cm:
	ak3 = vE
	ak4 = vF
	goto fT
FQ:
	vD = 0
	aTM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aTM != 0 {
		hM = vD
		fu = vD
		goto D
	}
	akT = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = akT
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(akT)
	aTN = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aTN)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ny
	akU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	akV = -1
	if 65535 < uint32(akU) {
		goto FR
	}
	akW = akV
FS:
	if akU == 2097152 {
		goto FT
	}
	akX = akW
FU:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = akX + fm
	hM = vD
	fu = vD
	goto D
FR:
	akW = -2
	goto FS
FT:
	akX = akV
	goto FU
BE:
	vH = ah
FV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aTR = *(*int32)(unsafe.Add(a, uint32(vH+172)))
	if aTR == 1 {
		goto FW
	}
FX:
	ak7 = *(*int32)(unsafe.Add(a, uint32(vH)))
	if ak7 != 0 {
		vH = ak7
		goto FV
	}
FY:
	aTS = m.G0
	jI = aTS - 16
	m.G0 = jI
	aTT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+67)))
	if aTT != 0 {
		goto FZ
	}
	ak8 = 48
F0:
	Lr = *(*int32)(unsafe.Add(a, uint32(c+ak8)))
	*(*int32)(unsafe.Add(a, uint32(jI)+12)) = Lr
	ak9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ak9 == 0 {
		goto F1
	}
	nA = ak9
F2:
	alc = *(*int32)(unsafe.Add(a, uint32(nA)+8))
	if alc < Lr {
		goto F3
	}
	alj = nA
F4:
	aT3 = *(*int32)(unsafe.Add(a, uint32(alj)))
	alk = *(*int32)(unsafe.Add(a, uint32(aT3+fu<<2-4)))
	m.G0 = jI + 16
	LA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vL = *(*int32)(unsafe.Add(a, uint32(LA)))
	aT4 = *(*int32)(unsafe.Add(a, uint32(vL)+32))
	if uint32(aT4) <= 19 {
		goto F5
	}
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+4))
	if vM == 0 {
		goto gR
	}
	LB = *(*int32)(unsafe.Add(a, uint32(vM)+4))
	LC = (0-LB)&7 + LB
	LD = LC + 20
	aT6 = *(*int32)(unsafe.Add(a, uint32(vM)+8))
	if base.B2i32(uint32(aT6) < uint32(LD))|base.B2i32(uint32(LD) < uint32(LB)) != 0 {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(vM)+4)) = LD
	if LC != 0 {
		c7 = LC
		goto F6
	}
gR:
	m.StepsLeft = b - 1
	aT7 = Fn2611(m, vL, 20)
	a = m.M
	b = m.StepsLeft
	LE = aT7
F7:
	if LE == 0 {
		goto m
	}
	c7 = LE
F6:
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c7)+4)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c7))) = 25410332
	vN = *(*int32)(unsafe.Add(a, uint32(LA)))
	aT8 = *(*int32)(unsafe.Add(a, uint32(vN)+32))
	if uint32(aT8) <= 3 {
		goto F8
	}
	vO = *(*int32)(unsafe.Add(a, uint32(vN)+4))
	if vO == 0 {
		goto gS
	}
	LF = *(*int32)(unsafe.Add(a, uint32(vO)+4))
	LG = (0-LF)&7 + LF
	LH = LG + 4
	aUa = *(*int32)(unsafe.Add(a, uint32(vO)+8))
	if base.B2i32(uint32(aUa) < uint32(LH))|base.B2i32(uint32(LH) < uint32(LF)) != 0 {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(vO)+4)) = LH
	if LG != 0 {
		LJ = LG
		goto F9
	}
gS:
	m.StepsLeft = b - 1
	aUb = Fn2611(m, vN, 4)
	a = m.M
	b = m.StepsLeft
	LI = aUb
Ga:
	if LI == 0 {
		goto Gb
	}
	LJ = LI
F9:
	*(*int32)(unsafe.Add(a, uint32(c7)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = LJ
	LK = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	all = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if LK < all {
		goto Gc
	}
	alm = 1
	aln = all<<(uint(alm)%32) | alm
	m.StepsLeft = b - 1
	LL = Fn3989(m, LA, aln)
	a = m.M
	b = m.StepsLeft
	LM = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	if 0 < LM {
		goto Gd
	}
	LN = LM
Ge:
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = aln
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = LL
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = LN + 1
	*(*int32)(unsafe.Add(a, uint32(LL+LN<<2))) = alk
Gf:
	m.StepsLeft = b - 1
	Fn4282(m, n, c7)
	a = m.M
	b = m.StepsLeft
	aUe = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bz = G
	bA = H
	bB = I
	cQ = aUe
	e = c
	ce = n
	bC = J
	cz = ah
	al = i
	bD = K
	bE = L
	bF = N
	bG = O
	bH = P
	bI = Q
	bJ = R
	bK = S
	bL = T
	bM = U
	bN = V
	bO = W
	bP = X
	bQ = Y
	goto f
FW:
	ak6 = *(*int32)(unsafe.Add(a, uint32(vH+180)))
	if fu == ak6 {
		goto Bx
	}
	if ak6 < fu {
		goto FY
	}
	goto FX
FZ:
	ak8 = 52
	goto F0
F1:
	ala = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(jI)+8)) = ala
	m.StepsLeft = b - 1
	alb = Fn3988(m, ala, jI+12, jI+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = alb
	nA = alb
	goto F2
Gg:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F3:
	jJ = nA
	jK = nA + 8
	ald = alc
Gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aTU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vI = *(*int32)(unsafe.Add(a, uint32(aTU)))
	aTV = *(*int32)(unsafe.Add(a, uint32(vI)+32))
	if uint32(aTV) <= 27 {
		goto Gi
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)+4))
	if vJ == 0 {
		goto gT
	}
	Ls = *(*int32)(unsafe.Add(a, uint32(vJ)+4))
	Lt = (0-Ls)&7 + Ls
	Lu = Lt + 28
	aTX = *(*int32)(unsafe.Add(a, uint32(vJ)+8))
	if base.B2i32(uint32(aTX) < uint32(Lu))|base.B2i32(uint32(Lu) < uint32(Ls)) != 0 {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(vJ)+4)) = Lu
	if Lt != 0 {
		gy = Lt
		goto Gj
	}
gT:
	m.StepsLeft = b - 1
	aTY = Fn2611(m, vI, 28)
	a = m.M
	b = m.StepsLeft
	Lv = aTY
Gk:
	if Lv == 0 {
		goto Gg
	}
	gy = Lv
Gj:
	aBd = 0
	*(*int64)(unsafe.Add(a, uint32(gy)+12)) = aBd
	*(*int32)(unsafe.Add(a, uint32(gy)+8)) = ald + 1
	*(*int32)(unsafe.Add(a, uint32(gy)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(gy))) = 25409840
	*(*int64)(unsafe.Add(a, uint32(gy)+17)) = aBd
	Lw = *(*int32)(unsafe.Add(a, uint32(jK)))
	ale = *(*int32)(unsafe.Add(a, uint32(jJ)+4))
	if Lw < ale {
		goto Gl
	}
	aT0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	alf = 1
	alg = ale<<(uint(alf)%32) | alf
	m.StepsLeft = b - 1
	Lx = Fn3989(m, aT0, alg)
	a = m.M
	b = m.StepsLeft
	Ly = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 0 < Ly {
		goto Gm
	}
	Lz = Ly
Gn:
	*(*int32)(unsafe.Add(a, uint32(jJ)+4)) = alg
	*(*int32)(unsafe.Add(a, uint32(jJ))) = Lx
	*(*int32)(unsafe.Add(a, uint32(jK))) = Lz + 1
	*(*int32)(unsafe.Add(a, uint32(Lx+Lz<<2))) = gy
Go:
	vK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ali = *(*int32)(unsafe.Add(a, uint32(vK)+8))
	if ali < Lr {
		jJ = vK
		jK = vK + 8
		ald = ali
		goto Gh
	}
	alj = vK
	goto F4
Gi:
	m.StepsLeft = b - 1
	aTW = Fn2612(m, vI, 28)
	a = m.M
	b = m.StepsLeft
	Lv = aTW
	goto Gk
Gl:
	*(*int32)(unsafe.Add(a, uint32(jK))) = Lw + 1
	aTZ = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(aTZ+Lw<<2))) = gy
	goto Go
Gm:
	alh = Ly << 2
	if alh != 0 {
		goto Gp
	}
Gq:
	aT2 = *(*int32)(unsafe.Add(a, uint32(jK)))
	Lz = aT2
	goto Gn
Gp:
	aT1 = *(*int32)(unsafe.Add(a, uint32(jJ)))
	base.MemoryCopy(m, Lx, aT1, alh)
	goto Gq
F5:
	m.StepsLeft = b - 1
	aT5 = Fn2612(m, vL, 20)
	a = m.M
	b = m.StepsLeft
	LE = aT5
	goto F7
Gb:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F8:
	m.StepsLeft = b - 1
	aT9 = Fn2612(m, vN, 4)
	a = m.M
	b = m.StepsLeft
	LI = aT9
	goto Ga
Gc:
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = LK + 1
	*(*int32)(unsafe.Add(a, uint32(LJ+LK<<2))) = alk
	goto Gf
Gd:
	alo = LM << 2
	if alo != 0 {
		goto Gr
	}
Gs:
	aUd = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	LN = aUd
	goto Ge
Gr:
	aUc = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	base.MemoryCopy(m, LL, aUc, alo)
	goto Gs
Gt:
	vP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	LO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if LO <= vP {
		dP = LO
		fv = vP
		goto aK
	}
	aUk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	alu = int32(*(*uint16)(unsafe.Add(a, uint32(aUk+vP<<1))))
	if alu&65534 != 56 {
		dP = LO
		fv = vP
		goto aK
	}
	aUl = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(aUl)
	m.StepsLeft = b - 1
	Fn4278(m, d7, alu)
	a = m.M
	b = m.StepsLeft
	LP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	vQ = LP + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = vQ
	vR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if vQ < vR {
		goto Gu
	}
	aUt = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aUt)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = vR + 1
	aUu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bz = G
	bA = H
	bB = I
	cQ = aUu
	e = c
	ce = n
	bC = J
	cz = ah
	al = i
	bD = K
	bE = L
	bF = N
	bG = O
	bH = P
	bI = Q
	bJ = R
	bK = S
	bL = T
	bM = U
	bN = V
	bO = W
	bP = X
	bQ = Y
	goto f
BF:
	aUg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if aUg&1 == 0 {
		goto Gt
	}
	goto BG
BH:
	als = -2
	goto BI
BJ:
	alt = alr
	goto BK
Gu:
	aUm = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(i) < uint32(aUm) {
		goto Gv
	}
	alA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(alA+vQ<<1))))
	nC = LP + 2
	if vR <= nC {
		vS = nB
		vT = nC
		goto cn
	}
	aUq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aUr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	alB = 0
	if base.B2i32((aUq|base.B2i32(aUr&144 != alB))&1 == alB)|base.B2i32(nB&64512 != 55296) != 0 {
		vS = nB
		vT = nC
		goto cn
	}
	alC = int32(*(*uint16)(unsafe.Add(a, uint32(alA+nC<<1))))
	if alC&64512 != 56320 {
		vS = nB
		vT = nC
		goto cn
	}
	vS = nB<<10 + alC - 56613888
	vT = LP + 3
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = vS
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = vT
	aUs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bz = G
	bA = H
	bB = I
	cQ = aUs
	e = c
	ce = n
	bC = J
	cz = ah
	al = i
	bD = K
	bE = L
	bF = N
	bG = O
	bH = P
	bI = Q
	bJ = R
	bK = S
	bL = T
	bM = U
	bN = V
	bO = W
	bP = X
	bQ = Y
	goto f
Gv:
	aUn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aUn != 0 {
		goto aI
	}
	alv = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = alv
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(alv)
	aUo = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aUo)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = vR
	alw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	alx = -1
	if 65535 < uint32(alw) {
		goto Gw
	}
	aly = alx
Gx:
	if alw == 2097152 {
		goto Gy
	}
	alz = aly
Gz:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = alz + vQ
	aUp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bz = G
	bA = H
	bB = I
	cQ = aUp
	e = c
	ce = n
	bC = J
	cz = ah
	al = i
	bD = K
	bE = L
	bF = N
	bG = O
	bH = P
	bI = Q
	bJ = R
	bK = S
	bL = T
	bM = U
	bN = V
	bO = W
	bP = X
	bQ = Y
	goto f
Gw:
	aly = -2
	goto Gx
Gy:
	alz = alx
	goto Gz
By:
	aUv = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(i) < uint32(aUv) {
		goto GA
	}
	aUy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aUz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	alI = 0
	LQ = 1
	vU = fv + LQ
	alJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	vV = int32(*(*uint16)(unsafe.Add(a, uint32(alJ+fv<<(uint(LQ)%32)))))
	if base.B2i32((aUy|base.B2i32(aUz&144 != alI))&LQ == alI)|base.B2i32(dP <= vU)|base.B2i32(vV&64512 != 55296) != 0 {
		LR = vU
		LS = vV
		goto gU
	}
	alK = int32(*(*uint16)(unsafe.Add(a, uint32(alJ+vU<<1))))
	if alK&64512 != 56320 {
		LR = vU
		LS = vV
		goto gU
	}
	LR = fv + 2
	LS = vV<<10 + alK - 56613888
gU:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = LS
	LT = LR
	goto Bz
GA:
	aUw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aUw != 0 {
		goto GB
	}
	alD = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = alD
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(alD)
	aUx = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aUx)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dP
	alE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	alF = -1
	if 65535 < uint32(alE) {
		goto GC
	}
	alG = alF
GD:
	if alE == 2097152 {
		goto GE
	}
	alH = alG
GF:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = alH + fv
	jL = dP
	goto fR
GB:
	jL = fv
	goto fR
GC:
	alG = -2
	goto GD
GE:
	alH = alF
	goto GF
fS:
	aUG = m.G0
	vX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	vY = vX - 48
	jM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if jM < dQ {
		goto GG
	}
	aUV = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aUV)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dQ + 1
	jO = vY
ag:
	al8 = jO
GH:
	aUX = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(aUX)
	m.StepsLeft = b - 1
	Fn4278(m, d7, al8&65535)
	a = m.M
	b = m.StepsLeft
	aUY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bz = G
	bA = H
	bB = I
	cQ = aUY
	e = c
	ce = n
	bC = J
	cz = ah
	al = i
	bD = K
	bE = L
	bF = N
	bG = O
	bH = P
	bI = Q
	bJ = R
	bK = S
	bL = T
	bM = U
	bN = V
	bO = W
	bP = X
	bQ = Y
	goto f
BA:
	alT = -2
	goto BB
BC:
	alU = alS
	goto BD
GI:
	aUW = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aUW)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dQ + 1
	al8 = nD
	goto GH
GG:
	aUH = *(*int32)(unsafe.Add(a, uint32(c)+72))
	LU = base.B2i32(uint32(aUH) <= uint32(aUG))
	if LU == 0 {
		goto GJ
	}
	aUK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aUL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	alZ = 0
	LV = 1
	vZ = jM + LV
	al0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v0 = int32(*(*uint16)(unsafe.Add(a, uint32(al0+jM<<(uint(LV)%32)))))
	if base.B2i32((aUK|base.B2i32(aUL&144 != alZ))&LV == alZ)|base.B2i32(dQ <= vZ)|base.B2i32(v0&64512 != 55296) != 0 {
		v1 = v0
		v2 = vZ
		goto gV
	}
	al1 = int32(*(*uint16)(unsafe.Add(a, uint32(al0+vZ<<1))))
	if al1&64512 != 56320 {
		v1 = v0
		v2 = vZ
		goto gV
	}
	v1 = v0<<10 + al1 - 56613888
	v2 = jM + 2
gV:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v2
	v3 = v1
	hN = v2
GK:
	if v3&-8 != 48 {
		wb = vY
		goto co
	}
	nD = vY<<3 + v3 - 48
	if dQ <= hN {
		goto GI
	}
	if LU == 0 {
		goto GL
	}
	aUO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aUP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	al2 = 0
	LX = 1
	v4 = hN + LX
	al3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v5 = int32(*(*uint16)(unsafe.Add(a, uint32(al3+hN<<(uint(LX)%32)))))
	if base.B2i32((aUO|base.B2i32(aUP&144 != al2))&LX == al2)|base.B2i32(dQ <= v4)|base.B2i32(v5&64512 != 55296) != 0 {
		v6 = v5
		v7 = v4
		goto gW
	}
	al4 = int32(*(*uint16)(unsafe.Add(a, uint32(al3+v4<<1))))
	if al4&64512 != 56320 {
		v6 = v5
		v7 = v4
		goto gW
	}
	v6 = v5<<10 + al4 - 56613888
	v7 = hN + 2
gW:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v6
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v7
	LY = v6
	jN = v7
GM:
	if base.B2i32(LY&-8 != 48)|base.B2i32(31 < uint32(nD)) != 0 {
		wb = nD
		goto co
	}
	v8 = nD<<3 + LY - 48
	if jN < dQ {
		goto GN
	}
	aUU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aUU)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dQ + 1
	wb = v8
co:
	jO = wb
	goto ag
GJ:
	aUI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aUI != 0 {
		goto GO
	}
	aUJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aUJ)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dQ
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	alV = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = alV
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(alV)
	alW = -1
	if 65535 < uint32(vX) {
		goto GP
	}
	alX = alW
GQ:
	if vX == 2097152 {
		goto GR
	}
	alY = alX
GS:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = alY + jM
	jO = vY
	goto ag
GO:
	v3 = vX
	hN = jM
	goto GK
GP:
	alX = -2
	goto GQ
GR:
	alY = alW
	goto GS
GL:
	aUM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aUM == 0 {
		aUN = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aUN)
		*(*int32)(unsafe.Add(a, uint32(c)+44)) = dQ
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
		LW = 1
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = LW
		*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(LW)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = hN - LW
		jO = nD
		goto ag
	}
	LY = v3
	jN = hN
	goto GM
GN:
	if LU == 0 {
		goto GT
	}
	aUS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aUT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	al5 = 0
	L0 = 1
	v9 = jN + L0
	al6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	wa = int32(*(*uint16)(unsafe.Add(a, uint32(al6+jN<<(uint(L0)%32)))))
	if base.B2i32((aUS|base.B2i32(aUT&144 != al5))&L0 == al5)|base.B2i32(dQ <= v9)|base.B2i32(wa&64512 != 55296) != 0 {
		L2 = v9
		L3 = wa
		goto gX
	}
	al7 = int32(*(*uint16)(unsafe.Add(a, uint32(al6+v9<<1))))
	if al7&64512 != 56320 {
		L2 = v9
		L3 = wa
		goto gX
	}
	L2 = jN + 2
	L3 = wa<<10 + al7 - 56613888
gX:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = L3
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = L2
	jO = v8
	goto ag
GT:
	aUQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aUQ != 0 {
		wb = v8
		goto co
	}
	aUR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aUR)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dQ
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	LZ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = LZ
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(LZ)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = jN - LZ
	jO = v8
	goto ag
yA:
	aU6 = *(*int32)(unsafe.Add(a, uint32(L5)))
	aU7 = *(*int32)(unsafe.Add(a, uint32(aU6)+68))
	m.StepsLeft = b - 1
	aU8 = m.T0[aU7].(func(*base.Module, int32) int32)(m, L5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4277(m, n, aU8)
	a = m.M
	b = m.StepsLeft
	aU9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bz = G
	bA = H
	bB = I
	cQ = aU9
	e = c
	ce = n
	bC = J
	cz = ah
	al = i
	bD = K
	bE = L
	bF = N
	bG = O
	bH = P
	bI = Q
	bJ = R
	bK = S
	bL = T
	bM = U
	bN = V
	bO = W
	bP = X
	bQ = Y
	goto f
cp:
	hS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w6 = *(*int32)(unsafe.Add(a, uint32(hS)))
	aVw = *(*int32)(unsafe.Add(a, uint32(w6)+32))
	if uint32(aVw) <= 211 {
		goto GU
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+4))
	if w7 == 0 {
		goto gY
	}
	Ms = *(*int32)(unsafe.Add(a, uint32(w7)+4))
	Mt = (0-Ms)&7 + Ms
	Mu = Mt + 212
	aVy = *(*int32)(unsafe.Add(a, uint32(w7)+8))
	if base.B2i32(uint32(aVy) < uint32(Mu))|base.B2i32(uint32(Mu) < uint32(Ms)) != 0 {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(w7)+4)) = Mu
	if Mt != 0 {
		ao = Mt
		goto GV
	}
gY:
	m.StepsLeft = b - 1
	aVz = Fn2611(m, w6, 212)
	a = m.M
	b = m.StepsLeft
	Mv = aVz
GW:
	if Mv == 0 {
		goto m
	}
	ao = Mv
GV:
	aVA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	anV = 0
	*(*uint8)(unsafe.Add(a, uint32(ao)+9)) = uint8(w5)
	*(*uint8)(unsafe.Add(a, uint32(ao)+8)) = uint8(anV)
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = hS
	*(*int32)(unsafe.Add(a, uint32(ao))) = ah
	aVB = *(*int32)(unsafe.Add(a, uint32(hS)))
	TX = 34359738368
	*(*int64)(unsafe.Add(a, uint32(ao)+20)) = TX
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aVB
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = ao + 28
	aVC = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int64)(unsafe.Add(a, uint32(ao)+68)) = TX
	*(*int32)(unsafe.Add(a, uint32(ao)+60)) = aVC
	*(*int32)(unsafe.Add(a, uint32(ao)+120)) = ao + 12
	*(*int32)(unsafe.Add(a, uint32(ao)+116)) = anV
	*(*uint8)(unsafe.Add(a, uint32(ao)+112)) = uint8(w5)
	*(*int32)(unsafe.Add(a, uint32(ao)+108)) = hS
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = ao + 76
	aVD = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int64)(unsafe.Add(a, uint32(ao)+132)) = TX
	*(*int32)(unsafe.Add(a, uint32(ao)+124)) = aVD
	*(*int32)(unsafe.Add(a, uint32(ao)+184)) = Mq
	*(*int32)(unsafe.Add(a, uint32(ao)+180)) = aVA
	*(*int32)(unsafe.Add(a, uint32(ao)+176)) = Mr
	*(*int32)(unsafe.Add(a, uint32(ao)+172)) = Mp
	*(*int32)(unsafe.Add(a, uint32(ao)+128)) = ao + 140
	aVE = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int64)(unsafe.Add(a, uint32(ao)+196)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(ao)+188)) = aVE
	anW = ao + 204
	*(*int32)(unsafe.Add(a, uint32(ao)+192)) = anW
	if ah != 0 {
		goto GX
	}
GY:
	aVJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aVJ != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	aVK = int32(*(*uint8)(unsafe.Add(a, uint32(ao+9))))
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(aVK)
	n = ao + 4
	ah = ao
	goto H
yu:
	anU = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = anO + anU
	Mp = anU
	Mq = 0
	w5 = ee
	Mr = wc
	goto cp
GZ:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jP
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c8
	if jP != 63 {
		w3 = jP
		w4 = c8
		goto bW
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	we = 63
	if aj <= c8 {
		eG = we
		fJ = c8
		goto v
	}
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(a8+c8<<1))))
	fw = gz + 2
	amd = base.B2i32(fw < aj) & dv & base.B2i32(gA&64512 == 55296)
	if amd == 0 {
		nE = gA
		goto gZ
	}
	ame = int32(*(*uint16)(unsafe.Add(a, uint32(a8+fw<<1))))
	if ame&64512 != 56320 {
		nE = gA
		goto gZ
	}
	nE = gA<<10 + ame - 56613888
gZ:
	hO = 0
	nF = 1
	switch nE - 33 {
	case 0:
		nP = c8
		wB = hO
		jU = fw
		wC = nF
		wD = ee
		wE = hO
		goto aX
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26:
		eG = we
		fJ = c8
		goto v
	case 12:
		goto G0
	case 25:
		nR = c8
		wT = hO
		jW = fw
		wU = nF
		wV = ee
		goto aY
	case 27:
		hQ = gA
		wm = c8
		fB = hO
		hR = fw
		fC = nF
		fD = ee
		wn = hO
		goto aZ
	case 28:
		nQ = c8
		wK = hO
		jV = fw
		wL = nF
		wM = ee
		wN = hO
		goto a0
	default:
	}
	amf = nE - 105
	if 10 < uint32(amf) {
		eG = we
		fJ = c8
		goto v
	}
	if int32(1)<<(uint(amf)%32)&1041 != 0 {
		wf = gA
		aml = c8
		wg = fw
		Md = nF
		amm = nE
		goto g0
	}
	eG = we
	fJ = c8
v:
	if eB&1 != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	anK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(anK)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16
	aVt = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aVt)
	anL = -1
	if 65535 < uint32(eG) {
		goto G1
	}
	anM = anL
G2:
	if eG == 2097152 {
		goto G3
	}
	anN = anM
G4:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = anN + fJ
	cf = G
	cg = H
	ch = I
	bc = anK
	ci = J
	cA = i
	aa = K
	cj = L
	ck = N
	cl = O
	be = P
	cB = Q
	cm = R
	cn = S
	co = T
	cp = U
	cq = V
	cr = W
	cs = X
	ct = Y
	goto c
ys:
	aVb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(i) < uint32(aVb) {
		goto G5
	}
	aVd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aVe = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	amc = 0
	dv = aVd | base.B2i32(aVe&144 != amc)
	L7 = 1
	c8 = gz + L7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jP = int32(*(*uint16)(unsafe.Add(a, uint32(a8+gz<<(uint(L7)%32)))))
	if base.B2i32(dv&L7 == amc)|base.B2i32(aj <= c8)|base.B2i32(jP&64512 != 55296) != 0 {
		goto GZ
	}
	wd = int32(*(*uint16)(unsafe.Add(a, uint32(a8+c8<<1))))
	aVf = base.B2i32(wd&64512 == 56320)
	if wd&64512 == 56320 {
		goto G6
	}
	L9 = jP
G7:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = L9
	if wd&64512 == 56320 {
		goto G8
	}
	Ma = c8
G9:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Ma
	w3 = L9
	w4 = Ma
	goto bW
G5:
	aVc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aVc == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
		L6 = 1
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = L6
		*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(L6)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = gz - L6
		Mb = aj
		goto yt
	}
	w3 = 40
	w4 = gz
	goto bW
G6:
	L9 = wd + jP<<10 - 56613888
	goto G7
G8:
	Ma = gz + 2
	goto G9
cq:
	anG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(anG)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 17
	aVs = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aVs)
	anH = -1
	if 65535 < uint32(w2) {
		goto Ha
	}
	anI = anH
Hb:
	if w2 == 2097152 {
		goto Hc
	}
	anJ = anI
Hd:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = anJ + Mn
	cf = G
	cg = H
	ch = I
	bc = anG
	ci = J
	cA = i
	aa = K
	cj = L
	ck = N
	cl = O
	be = P
	cB = Q
	cm = R
	cn = S
	co = T
	cp = U
	cq = V
	cr = W
	cs = X
	ct = Y
	goto c
cr:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w1
	if eB&1 != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	w2 = w0
	Mn = w1
	goto cq
g1:
	anD = int32(*(*uint16)(unsafe.Add(a, uint32(a8+Mm<<1))))
	if anD&64512 != 56320 {
		w0 = Ml
		w1 = Mm
		goto cr
	}
	anE = anC + 2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = anE
	anF = Ml<<10 + anD - 56613888
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = anF
	if eB&1 == 0 {
		w2 = anF
		Mn = anE
		goto cq
	}
	aO = G
	aP = H
	aQ = I
	aR = J
	aS = i
	aT = K
	aU = L
	aV = N
	aW = O
	aX = P
	aY = Q
	aZ = R
	a0 = S
	a1 = T
	a2 = U
	a3 = V
	a4 = W
	a5 = X
	a6 = Y
	goto b
g2:
	m.StepsLeft = b - 1
	Fn624(m, 8518415, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if fH&1|fG&255 == 0 {
		goto He
	}
	anz = 0
	if fI == anz {
		Mp = fF
		Mq = anz
		w5 = eE
		Mr = eF
		goto cp
	}
	anA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if 32766 < anA {
		goto Hf
	}
	anB = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = anA + anB
	m.StepsLeft = b - 1
	aVq = Fn4262(m, c)
	a = m.M
	b = m.StepsLeft
	aVr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aVr == 0 {
		Mp = anB
		Mq = aVq
		w5 = eE
		Mr = eF
		goto cp
	}
	aO = G
	aP = H
	aQ = I
	aR = J
	aS = i
	aT = K
	aU = L
	aV = N
	aW = O
	aX = P
	aY = Q
	aZ = R
	a0 = S
	a1 = T
	a2 = U
	a3 = V
	a4 = W
	a5 = X
	a6 = Y
	goto b
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = jW
	if jW < aj {
		goto Hg
	}
	ano = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(ano)
	anp = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = anp
	anq = aj + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = anq
	anr = anq
	ans = anp
	ant = ano
Hh:
	eD = anr
	fF = 4
	eh = ans
	fG = wT
	fH = wU
	eE = wV
	eF = wc
	fI = ant
	goto n
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = jV
	if jV < aj {
		goto Hi
	}
	aVn = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aVn)
	ang = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ang
	wR = aj + 1
	wS = ang
Hj:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = wR
	if wN == 0 {
		goto Hk
	}
	if eB&1 != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	ani = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(ani)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16
	aVo = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aVo)
	anj = -1
	if 65535 < uint32(wS) {
		goto Hl
	}
	ank = anj
Hm:
	if wS == 2097152 {
		goto Hn
	}
	anl = ank
Ho:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = anl + wR
	cf = G
	cg = H
	ch = I
	bc = ani
	ci = J
	cA = i
	aa = K
	cj = L
	ck = N
	cl = O
	be = P
	cB = Q
	cm = R
	cn = S
	co = T
	cp = U
	cq = V
	cr = W
	cs = X
	ct = Y
	goto c
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = jU
	if jU < aj {
		goto Hp
	}
	aVl = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aVl)
	am8 = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = am8
	wI = aj + 1
	wJ = am8
Hq:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = wI
	if wE == 0 {
		goto Hr
	}
	if eB&1 != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	ana = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(ana)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16
	aVm = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aVm)
	anb = -1
	if 65535 < uint32(wJ) {
		goto Hs
	}
	anc = anb
Ht:
	if wJ == 2097152 {
		goto Hu
	}
	and = anc
Hv:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = and + wI
	cf = G
	cg = H
	ch = I
	bc = ana
	ci = J
	cA = i
	aa = K
	cj = L
	ck = N
	cl = O
	be = P
	cB = Q
	cm = R
	cn = S
	co = T
	cp = U
	cq = V
	cr = W
	cs = X
	ct = Y
	goto c
aZ:
	if base.B2i32(dv&base.B2i32(hR < aj) == 0)|base.B2i32(hQ&64512 != 55296) != 0 {
		nO = hQ
		dR = hR
		goto g3
	}
	amI = int32(*(*uint16)(unsafe.Add(a, uint32(a8+hR<<1))))
	if amI&64512 != 56320 {
		nO = hQ
		dR = hR
		goto g3
	}
	nO = hQ<<10 + amI - 56613888
	dR = wm + 2
g3:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = nO
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dR
	if wn != 0 {
		goto Hw
	}
	if dR < aj {
		goto Hx
	}
	aVk = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aVk)
	am4 = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = am4
	wA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(wA)
	am5 = aj + wA
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = am5
	eD = am5
	fF = wA
	eh = am4
	fG = fB
	fH = fC
	eE = fD
	eF = wc
	fI = wA
	goto n
g4:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = wh
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = nI
	switch amm - 105 {
	case 0:
		nJ = 1
		goto cs
	default:
		goto g2
	case 4:
		goto Hy
	case 10:
		goto Hz
	}
g5:
	wh = wf
	nI = wg
	goto g4
HA:
	if ami == 0 {
		w0 = gB
		w1 = fx
		goto cr
	}
	Ml = gB
	anC = dm
	Mm = fx
	goto g1
g0:
	if base.B2i32(dv&base.B2i32(wg < aj) == 0)|base.B2i32(wf&64512 != 55296) != 0 {
		goto g5
	}
	amn = int32(*(*uint16)(unsafe.Add(a, uint32(a8+wg<<1))))
	if amn&64512 != 56320 {
		goto g5
	}
	wh = wf<<10 + amn - 56613888
	nI = aml + 2
	goto g4
G0:
	if amd == 0 {
		goto g6
	}
	amg = int32(*(*uint16)(unsafe.Add(a, uint32(a8+fw<<1))))
	if amg&64512 != 56320 {
		goto g6
	}
	nG = gA<<10 + amg - 56613888
	dm = gz + 3
HB:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = nG
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dm
	if aj <= dm {
		eG = nG
		fJ = dm
		goto v
	}
	amh = 1
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(a8+dm<<(uint(amh)%32)))))
	fx = dm + amh
	ami = dv & base.B2i32(fx < aj) & base.B2i32(gB&64512 == 55296)
	if ami == 0 {
		nH = gB
		goto g7
	}
	amj = int32(*(*uint16)(unsafe.Add(a, uint32(a8+fx<<1))))
	if amj&64512 != 56320 {
		nH = gB
		goto g7
	}
	nH = gB<<10 + amj - 56613888
g7:
	Mc = 1
	fy = 0
	switch nH - 33 {
	case 0:
		nP = dm
		wB = fy
		jU = fx
		wC = fy
		wD = ee
		wE = Mc
		goto aX
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26:
		eG = nG
		fJ = dm
		goto v
	case 12:
		goto HA
	case 25:
		nR = dm
		wT = fy
		jW = fx
		wU = fy
		wV = ee
		goto aY
	case 27:
		hQ = gB
		wm = dm
		fB = fy
		hR = fx
		fC = fy
		fD = ee
		wn = Mc
		goto aZ
	case 28:
		nQ = dm
		wK = fy
		jV = fx
		wL = fy
		wM = ee
		wN = Mc
		goto a0
	default:
	}
	amk = nH - 105
	if base.B2i32(10 < uint32(amk))|base.B2i32(int32(1)<<(uint(amk)%32)&1041 == 0) != 0 {
		eG = nG
		fJ = dm
		goto v
	}
	wf = gB
	aml = dm
	wg = fx
	Md = fy
	amm = nH
	goto g0
g6:
	nG = gA
	dm = fw
	goto HB
cs:
	if aj <= nI {
		eG = wh
		fJ = nI
		goto v
	}
	if Md != 0 {
		goto HC
	}
	amo = ee & (nJ ^ -1)
HD:
	amp = wh
	eC = nI
	ef = nJ
	hP = Md
	eg = amo
HE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	amq = 1
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(a8+eC<<(uint(amq)%32)))))
	fz = eC + amq
	amr = dv & base.B2i32(fz < aj) & base.B2i32(gC&64512 == 55296)
	if amr == 0 {
		nK = gC
		goto g8
	}
	ams = int32(*(*uint16)(unsafe.Add(a, uint32(a8+fz<<1))))
	if ams&64512 != 56320 {
		nK = gC
		goto g8
	}
	nK = gC<<10 + ams - 56613888
g8:
	amt = nK - 105
	if int32(1)<<(uint(amt)%32)&1041 != 0 {
		goto HF
	}
	amu = 0
HG:
	if amu != 0 {
		wi = gC
		amA = eC
		wj = fz
		Me = hP
		amB = nK
		goto g9
	}
	jQ = 1
	switch nK - 33 {
	case 0:
		nP = eC
		wB = ef
		jU = fz
		wC = hP
		wD = eg
		wE = jQ
		goto aX
	default:
		wk = amp
		wl = eC
	case 12:
		goto HH
	case 25:
		nR = eC
		wT = ef
		jW = fz
		wU = hP
		wV = eg
		goto aY
	case 27:
		hQ = gC
		wm = eC
		fB = ef
		hR = fz
		fC = hP
		fD = eg
		wn = jQ
		goto aZ
	case 28:
		nQ = eC
		wK = ef
		jV = fz
		wL = hP
		wM = eg
		wN = jQ
		goto a0
	}
ct:
	eG = wk
	fJ = wl
	goto v
Hz:
	nJ = 32
	goto cs
Hy:
	nJ = 4
	goto cs
HC:
	amo = nJ | ee
	goto HD
g9:
	if base.B2i32(dv&base.B2i32(wj < aj) == 0)|base.B2i32(wi&64512 != 55296) != 0 {
		goto ha
	}
	amC = int32(*(*uint16)(unsafe.Add(a, uint32(a8+wj<<1))))
	if amC&64512 != 56320 {
		goto ha
	}
	jR = wi<<10 + amC - 56613888
	jS = amA + 2
HI:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jR
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = jS
	switch amB - 105 {
	case 0:
		jT = 1
		goto cu
	default:
		goto g2
	case 4:
		goto HJ
	case 10:
		goto HK
	}
HF:
	amu = base.B2i32(uint32(amt) <= 10)
	goto HG
HH:
	if amr == 0 {
		goto hb
	}
	amv = int32(*(*uint16)(unsafe.Add(a, uint32(a8+fz<<1))))
	if amv&64512 != 56320 {
		goto hb
	}
	nL = gC<<10 + amv - 56613888
	dn = eC + 2
HL:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = nL
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dn
	if hP&1 != 0 {
		goto HM
	}
	if eB&1 != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	w2 = nL
	Mn = dn
	goto cq
hb:
	nL = gC
	dn = fz
	goto HL
hc:
	switch nM - 33 {
	case 0:
		nP = dn
		wB = ef
		jU = fA
		wC = nN
		wD = eg
		wE = jQ
		goto aX
	default:
		wk = nL
		wl = dn
		goto ct
	case 12:
		goto HN
	case 25:
		nR = dn
		wT = ef
		jW = fA
		wU = nN
		wV = eg
		goto aY
	case 27:
		hQ = gD
		wm = dn
		fB = ef
		hR = fA
		fC = nN
		fD = eg
		wn = jQ
		goto aZ
	case 28:
		nQ = dn
		wK = ef
		jV = fA
		wL = nN
		wM = eg
		wN = jQ
		goto a0
	}
HM:
	if aj <= dn {
		wk = nL
		wl = dn
		goto ct
	}
	amw = 1
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(a8+dn<<(uint(amw)%32)))))
	fA = dn + amw
	amx = dv & base.B2i32(fA < aj) & base.B2i32(gD&64512 == 55296)
	if amx == 0 {
		nM = gD
		goto hd
	}
	amy = int32(*(*uint16)(unsafe.Add(a, uint32(a8+fA<<1))))
	if amy&64512 != 56320 {
		nM = gD
		goto hd
	}
	nM = gD<<10 + amy - 56613888
hd:
	nN = 0
	amz = nM - 105
	if 10 < uint32(amz) {
		goto hc
	}
	if int32(1)<<(uint(amz)%32)&1041 != 0 {
		wi = gD
		amA = dn
		wj = fA
		Me = nN
		amB = nM
		goto g9
	}
	goto hc
HN:
	if amx != 0 {
		Ml = gD
		anC = dn
		Mm = fA
		goto g1
	}
	w0 = gD
	w1 = fA
	goto cr
ha:
	jR = wi
	jS = wj
	goto HI
cu:
	if jT&ef != 0 {
		goto HO
	}
	if Me&1 != 0 {
		goto HP
	}
	amH = eg & (jT ^ -1)
HQ:
	if jS < aj {
		amp = jR
		eC = jS
		ef = jT | ef
		hP = Me
		eg = amH
		goto HE
	}
	wk = jR
	wl = jS
	goto ct
HJ:
	jT = 4
	goto cu
HK:
	jT = 32
	goto cu
HO:
	if eB&1 != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	amD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(amD)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19
	aVh = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aVh)
	amE = -1
	if 65535 < uint32(jR) {
		goto HR
	}
	amF = amE
HS:
	if jR == 2097152 {
		goto HT
	}
	amG = amF
HU:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = amG + jS
	cf = G
	cg = H
	ch = I
	bc = amD
	ci = J
	cA = i
	aa = K
	cj = L
	ck = N
	cl = O
	be = P
	cB = Q
	cm = R
	cn = S
	co = T
	cp = U
	cq = V
	cr = W
	cs = X
	ct = Y
	goto c
HR:
	amF = -2
	goto HS
HT:
	amG = amE
	goto HU
HP:
	amH = jT | eg
	goto HQ
Hw:
	if eB&1 != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	amJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(amJ)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16
	aVi = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aVi)
	amK = -1
	if 65535 < uint32(nO) {
		goto HV
	}
	amL = amK
HW:
	if nO == 2097152 {
		goto HX
	}
	amM = amL
HY:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = amM + dR
	cf = G
	cg = H
	ch = I
	bc = amJ
	ci = J
	cA = i
	aa = K
	cj = L
	ck = N
	cl = O
	be = P
	cB = Q
	cm = R
	cn = S
	co = T
	cp = U
	cq = V
	cr = W
	cs = X
	ct = Y
	goto c
HV:
	amL = -2
	goto HW
HX:
	amM = amK
	goto HY
Hx:
	Mf = dv ^ -1
	Mg = 1
	fE = dR + Mg
	Mh = base.B2i32(aj <= fE)
	amN = a8 + dR<<(uint(Mg)%32)
	wo = int32(*(*uint16)(unsafe.Add(a, uint32(amN))))
	amO = 0
	if base.B2i32((Mf|Mh|base.B2i32(wo&64512 != 55296))&Mg == amO)|base.B2i32(wo != 61) == amO {
		goto HZ
	}
	amV = dv & base.B2i32(fE < aj)
	Mi = 0
	if base.B2i32(base.B2i32(amV == Mi)|base.B2i32(wo&-1024 != 55296) == Mi)|base.B2i32(wo != 33) == Mi {
		goto H0
	}
	aVj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(aVj)
	wx = int32(*(*uint16)(unsafe.Add(a, uint32(amN))))
	if base.B2i32(wx&64512 == 55296)&amV == 0 {
		wy = wx
		wz = fE
		goto he
	}
	am2 = int32(*(*uint16)(unsafe.Add(a, uint32(a8+fE<<1))))
	if am2&64512 != 56320 {
		wy = wx
		wz = fE
		goto he
	}
	wy = wx<<10 + am2 - 56613888
	wz = dR + 2
he:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = wy
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = wz
	am3 = 1
	eD = wz
	fF = am3
	eh = wy
	fG = fB
	fH = fC
	eE = fD
	eF = wc
	fI = am3
	goto n
HZ:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fE
	if Mh != 0 {
		amR = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(amR)
		amS = 2097152
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = amS
		amT = 1
		amU = aj + amT
		*(*int32)(unsafe.Add(a, uint32(c)+44)) = amU
		eD = amU
		fF = 2
		eh = amS
		fG = fB
		fH = fC
		eE = fD
		eF = amT
		fI = amR
		goto n
	}
	wp = dR + 2
	amP = 1
	wq = int32(*(*uint16)(unsafe.Add(a, uint32(a8+fE<<(uint(amP)%32)))))
	if (Mf|base.B2i32(aj <= wp))&amP|base.B2i32(wq&64512 != 55296) != 0 {
		wr = wp
		ws = wq
		goto hf
	}
	amQ = int32(*(*uint16)(unsafe.Add(a, uint32(a8+wp<<1))))
	if amQ&64512 != 56320 {
		wr = wp
		ws = wq
		goto hf
	}
	wr = dR + 3
	ws = wq<<10 + amQ - 56613888
hf:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ws
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = wr
	eD = wr
	fF = 2
	eh = ws
	fG = fB
	fH = fC
	eE = fD
	eF = 1
	fI = 0
	goto n
H0:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fE
	if Mh != 0 {
		amY = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(amY)
		amZ = 2097152
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = amZ
		am0 = 1
		am1 = aj + am0
		*(*int32)(unsafe.Add(a, uint32(c)+44)) = am1
		eD = am1
		fF = 3
		eh = amZ
		fG = fB
		fH = fC
		eE = fD
		eF = am0
		fI = amY
		goto n
	}
	wt = dR + 2
	amW = 1
	wu = int32(*(*uint16)(unsafe.Add(a, uint32(a8+fE<<(uint(amW)%32)))))
	if (Mf|base.B2i32(aj <= wt))&amW|base.B2i32(wu&64512 != 55296) != 0 {
		wv = wt
		ww = wu
		goto hg
	}
	amX = int32(*(*uint16)(unsafe.Add(a, uint32(a8+wt<<1))))
	if amX&64512 != 56320 {
		wv = wt
		ww = wu
		goto hg
	}
	wv = dR + 3
	ww = wu<<10 + amX - 56613888
hg:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ww
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = wv
	eD = wv
	fF = 3
	eh = ww
	fG = fB
	fH = fC
	eE = fD
	eF = 1
	fI = 0
	goto n
Hp:
	wF = nP + 2
	am6 = 1
	wG = int32(*(*uint16)(unsafe.Add(a, uint32(a8+jU<<(uint(am6)%32)))))
	if (dv^-1|base.B2i32(aj <= wF))&am6|base.B2i32(wG&64512 != 55296) != 0 {
		Mj = wF
		wH = wG
		goto hh
	}
	am7 = int32(*(*uint16)(unsafe.Add(a, uint32(a8+wF<<1))))
	if am7&64512 != 56320 {
		Mj = wF
		wH = wG
		goto hh
	}
	Mj = nP + 3
	wH = wG<<10 + am7 - 56613888
hh:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = wH
	wI = Mj
	wJ = wH
	goto Hq
Hr:
	am9 = 0
	eD = wI
	fF = 3
	eh = wJ
	fG = wB
	fH = wC
	eE = wD
	eF = am9
	fI = am9
	goto n
Hs:
	anc = -2
	goto Ht
Hu:
	and = anb
	goto Hv
Hi:
	wO = nQ + 2
	ane = 1
	wP = int32(*(*uint16)(unsafe.Add(a, uint32(a8+jV<<(uint(ane)%32)))))
	if (dv^-1|base.B2i32(aj <= wO))&ane|base.B2i32(wP&64512 != 55296) != 0 {
		Mk = wO
		wQ = wP
		goto hi
	}
	anf = int32(*(*uint16)(unsafe.Add(a, uint32(a8+wO<<1))))
	if anf&64512 != 56320 {
		Mk = wO
		wQ = wP
		goto hi
	}
	Mk = nQ + 3
	wQ = wP<<10 + anf - 56613888
hi:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = wQ
	wR = Mk
	wS = wQ
	goto Hj
Hk:
	anh = 0
	eD = wR
	fF = 2
	eh = wS
	fG = wK
	fH = wL
	eE = wM
	eF = anh
	fI = anh
	goto n
Hl:
	ank = -2
	goto Hm
Hn:
	anl = anj
	goto Ho
Hg:
	wW = nR + 2
	anm = 1
	wX = int32(*(*uint16)(unsafe.Add(a, uint32(a8+jW<<(uint(anm)%32)))))
	if (dv^-1|base.B2i32(aj <= wW))&anm|base.B2i32(wX&64512 != 55296) != 0 {
		wY = wW
		wZ = wX
		goto hj
	}
	ann = int32(*(*uint16)(unsafe.Add(a, uint32(a8+wW<<1))))
	if ann&64512 != 56320 {
		wY = wW
		wZ = wX
		goto hj
	}
	wY = nR + 3
	wZ = wX<<10 + ann - 56613888
hj:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = wZ
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = wY
	anr = wY
	ans = wZ
	ant = 0
	goto Hh
He:
	if eB&1 != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	anu = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(anu)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 20
	aVp = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aVp)
	anv = -1
	if 65535 < uint32(eh) {
		goto H1
	}
	anw = anv
H2:
	if eh == 2097152 {
		goto H3
	}
	anx = anw
H4:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = anx + eD
	cf = G
	cg = H
	ch = I
	bc = anu
	ci = J
	cA = i
	aa = K
	cj = L
	ck = N
	cl = O
	be = P
	cB = Q
	cm = R
	cn = S
	co = T
	cp = U
	cq = V
	cr = W
	cs = X
	ct = Y
	goto c
H1:
	anw = -2
	goto H2
H3:
	anx = anv
	goto H4
Hf:
	if eB&1 != 0 {
		aO = G
		aP = H
		aQ = I
		aR = J
		aS = i
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		goto b
	}
	Mo = eh
	anP = eD
	goto yv
Ha:
	anI = -2
	goto Hb
Hc:
	anJ = anH
	goto Hd
G1:
	anM = -2
	goto G2
G3:
	anN = anL
	goto G4
yw:
	anS = -2
	goto yx
yy:
	anT = anR
	goto yz
GU:
	m.StepsLeft = b - 1
	aVx = Fn2612(m, w6, 212)
	a = m.M
	b = m.StepsLeft
	Mv = aVx
	goto GW
H5:
	m.StepsLeft = b - 1
	Fn6691(m, 8409047)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
GX:
	anX = *(*int32)(unsafe.Add(a, uint32(ah)+192))
	nS = *(*int32)(unsafe.Add(a, uint32(ah)+196))
	if 2 <= uint32(nS) {
		goto H6
	}
	Mw = 0
	if nS == Mw {
		an3 = Mw
		goto H7
	}
	anY = Mw
	anZ = anW
H8:
	an0 = 3
	Mx = anZ + anY<<(uint(an0)%32)
	My = anX
H9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bbf = *(*int64)(unsafe.Add(a, uint32(My)))
	*(*int64)(unsafe.Add(a, uint32(Mx))) = bbf
	an1 = 8
	an2 = My + an1
	if uint32(an2) < uint32(anX+nS<<(uint(an0)%32)) {
		Mx = Mx + an1
		My = an2
		goto H9
	}
	aVI = *(*int32)(unsafe.Add(a, uint32(ao)+196))
	an3 = aVI
H7:
	*(*int32)(unsafe.Add(a, uint32(ao)+196)) = an3 + nS
	goto GY
H6:
	m.StepsLeft = b - 1
	aVF = Fn4247(m, ao+188, nS)
	a = m.M
	b = m.StepsLeft
	if aVF == 0 {
		goto H5
	}
	aVG = *(*int32)(unsafe.Add(a, uint32(ao)+196))
	aVH = *(*int32)(unsafe.Add(a, uint32(ao)+192))
	anY = aVG
	anZ = aVH
	goto H8
yc:
	aVL = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(i) < uint32(aVL) {
		goto Ia
	}
	aVO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aVP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	an4 = 0
	MA = 1
	w9 = nT + MA
	an5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	xa = int32(*(*uint16)(unsafe.Add(a, uint32(an5+nT<<(uint(MA)%32)))))
	if base.B2i32((aVO|base.B2i32(aVP&144 != an4))&MA == an4)|base.B2i32(w8 <= w9)|base.B2i32(xa&64512 != 55296) != 0 {
		MB = xa
		MC = w9
		goto hk
	}
	an6 = int32(*(*uint16)(unsafe.Add(a, uint32(an5+w9<<1))))
	if an6&64512 != 56320 {
		MB = xa
		MC = w9
		goto hk
	}
	MB = xa<<10 + an6 - 56613888
	MC = nT + 2
hk:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = MB
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = MC
	goto bV
Ia:
	aVM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aVM != 0 {
		goto bV
	}
	aVN = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aVN)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w8
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	Mz = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Mz
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(Mz)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = nT - Mz
	goto bV
yg:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yd:
	m.StepsLeft = b - 1
	aVS = Fn2612(m, xb, 12)
	a = m.M
	b = m.StepsLeft
	MG = aVS
	goto yf
yh:
	m.StepsLeft = b - 1
	aVW = Fn4037(m, aVV, MH)
	a = m.M
	b = m.StepsLeft
	an8 = aVW
	goto yi
yj:
	an9 = 42
	goto yk
yl:
	m.StepsLeft = b - 1
	aV0 = Fn2612(m, xd, 16)
	a = m.M
	b = m.StepsLeft
	MM = aV0
	goto yn
yo:
	aob = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if 0 < aob {
		goto Ib
	}
	aoc = 1
	aod = aob<<(uint(aoc)%32) | aoc
	m.StepsLeft = b - 1
	MN = Fn4037(m, aoa, aod)
	a = m.M
	b = m.StepsLeft
	MO = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if 0 < MO {
		goto Ic
	}
	MP = MO
Id:
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = aod
	*(*int32)(unsafe.Add(a, uint32(cJ))) = MN
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = MP + 1
	*(*int64)(unsafe.Add(a, uint32(MN+MP<<3))) = 4785070309113856
Ie:
	aV7 = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	aof = aV7 ^ 1
	*(*int32)(unsafe.Add(a, uint32(fK)+12)) = aof
	MQ = aof
	goto yp
Ib:
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = 1
	aV4 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int64)(unsafe.Add(a, uint32(aV4))) = 4785070309113856
	goto Ie
Ic:
	aoe = MO << 3
	if aoe != 0 {
		goto If
	}
Ig:
	aV6 = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	MP = aV6
	goto Id
If:
	aV5 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	base.MemoryCopy(m, MN, aV5, aoe)
	goto Ig
yq:
	aV8 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aoh = aog
	MR = aV8
Ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV9 = *(*int32)(unsafe.Add(a, uint32(MR)))
	if uint32(aV9) < 65536 {
		goto ff
	}
	aoi = aoh - 1
	if aoi != 0 {
		aoh = aoi
		MR = MR + 8
		goto Ih
	}
	goto yr
x4:
	aWb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(i) < uint32(aWb) {
		goto Ii
	}
	aWe = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aWf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	aoj = 0
	MT = 1
	xh = nU + MT
	aok = *(*int32)(unsafe.Add(a, uint32(c)+28))
	xi = int32(*(*uint16)(unsafe.Add(a, uint32(aok+nU<<(uint(MT)%32)))))
	if base.B2i32((aWe|base.B2i32(aWf&144 != aoj))&MT == aoj)|base.B2i32(xg <= xh)|base.B2i32(xi&64512 != 55296) != 0 {
		MU = xh
		MV = xi
		goto hl
	}
	aol = int32(*(*uint16)(unsafe.Add(a, uint32(aok+xh<<1))))
	if aol&64512 != 56320 {
		MU = xh
		MV = xi
		goto hl
	}
	MU = nU + 2
	MV = xi<<10 + aol - 56613888
hl:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = MV
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = MU
	goto bU
Ii:
	aWc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aWc != 0 {
		goto bU
	}
	aWd = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aWd)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = xg
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	MS = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = MS
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(MS)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = nU - MS
	goto bU
x5:
	m.StepsLeft = b - 1
	aWk = Fn2612(m, xj, 8)
	a = m.M
	b = m.StepsLeft
	MZ = aWk
	goto x7
x8:
	aom = 2
	goto x9
ya:
	aoo = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aoo != n+24 {
		goto Ij
	}
	xn = *(*int32)(unsafe.Add(a, uint32(ae)))
	aWp = *(*int32)(unsafe.Add(a, uint32(xn)+32))
	if uint32(aWp) <= 63 {
		goto Ik
	}
	xo = *(*int32)(unsafe.Add(a, uint32(xn)+4))
	if xo == 0 {
		goto hm
	}
	M0 = *(*int32)(unsafe.Add(a, uint32(xo)+4))
	M1 = (0-M0)&7 + M0
	M2 = M1 - -64
	aWr = *(*int32)(unsafe.Add(a, uint32(xo)+8))
	if base.B2i32(uint32(aWr) < uint32(M2))|base.B2i32(uint32(M2) < uint32(M0)) != 0 {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(xo)+4)) = M2
	if M1 != 0 {
		nV = M1
		goto hn
	}
hm:
	m.StepsLeft = b - 1
	aWs = Fn2611(m, xn, 64)
	a = m.M
	b = m.StepsLeft
	nV = aWs
hn:
	if nV == 0 {
		goto Il
	}
	aWt = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	aop = aWt << 2
	if aop != 0 {
		goto Im
	}
In:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = nV
	nY = 1
a1:
	if nY == 0 {
		goto ae
	}
	aWz = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aou = aWz
	goto yb
ho:
	M4 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	xp = nW << 2
	xq = *(*int32)(unsafe.Add(a, uint32(ae)))
	aWv = *(*int32)(unsafe.Add(a, uint32(xq)+32))
	if uint32(aWv) < uint32(xp) {
		goto Io
	}
	xr = *(*int32)(unsafe.Add(a, uint32(xq)+4))
	if xr == 0 {
		goto hp
	}
	M5 = *(*int32)(unsafe.Add(a, uint32(xr)+4))
	M6 = (0-M5)&7 + M5
	M7 = M6 + xp
	aWx = *(*int32)(unsafe.Add(a, uint32(xr)+8))
	if base.B2i32(uint32(aWx) < uint32(M7))|base.B2i32(uint32(M7) < uint32(M5)) != 0 {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(xr)+4)) = M7
	if M6 != 0 {
		nX = M6
		goto hq
	}
hp:
	m.StepsLeft = b - 1
	aWy = Fn2611(m, xq, xp)
	a = m.M
	b = m.StepsLeft
	nX = aWy
hq:
	if nX == 0 {
		goto Ip
	}
	if M4 == 0 {
		goto hr
	}
	if uint32(nW) < uint32(M4) {
		goto Iq
	}
	aos = M4
Ir:
	aot = aos << 2
	if aot == 0 {
		goto hr
	}
	base.MemoryCopy(m, nX, aoo, aot)
hr:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = nW
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = nX
	nY = 1
	goto a1
Is:
	M3 = 1
	aoq = 3
	aor = xm << (uint(aoq) % 32)
	nW = xm<<(uint(M3)%32) | base.B2i32(uint32(aoq) < uint32(M3<<(uint(0-base.I32_clz(aor-M3))%32)-aor))
	goto ho
Ij:
	xm = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if xm == 0 {
		nW = 1
		goto ho
	}
	if uint32(xm) <= 268435455 {
		goto Is
	}
	nY = 0
	goto a1
Ik:
	m.StepsLeft = b - 1
	aWq = Fn2612(m, xn, 64)
	a = m.M
	b = m.StepsLeft
	nV = aWq
	goto hn
Il:
	nY = 0
	goto a1
Im:
	aWu = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	base.MemoryCopy(m, nV, aWu, aop)
	goto In
Io:
	m.StepsLeft = b - 1
	aWw = Fn2612(m, xq, xp)
	a = m.M
	b = m.StepsLeft
	nX = aWw
	goto hq
Ip:
	nY = 0
	goto a1
Iq:
	aos = nW
	goto Ir
xY:
	aWB = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(i) < uint32(aWB) {
		goto It
	}
	aWE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aWF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	aov = 0
	Na = 1
	xt = nZ + Na
	aow = *(*int32)(unsafe.Add(a, uint32(c)+28))
	xu = int32(*(*uint16)(unsafe.Add(a, uint32(aow+nZ<<(uint(Na)%32)))))
	if base.B2i32((aWE|base.B2i32(aWF&144 != aov))&Na == aov)|base.B2i32(xs <= xt)|base.B2i32(xu&64512 != 55296) != 0 {
		Nb = xt
		Nc = xu
		goto hs
	}
	aox = int32(*(*uint16)(unsafe.Add(a, uint32(aow+xt<<1))))
	if aox&64512 != 56320 {
		Nb = xt
		Nc = xu
		goto hs
	}
	Nb = nZ + 2
	Nc = xu<<10 + aox - 56613888
hs:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Nc
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Nb
	goto bT
It:
	aWC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aWC != 0 {
		goto bT
	}
	aWD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aWD)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = xs
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	M9 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = M9
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(M9)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = nZ - M9
	goto bT
xZ:
	m.StepsLeft = b - 1
	aWK = Fn2612(m, xv, 8)
	a = m.M
	b = m.StepsLeft
	Ng = aWK
	goto x1
x2:
	aoA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aoA != n+24 {
		goto Iu
	}
	xz = *(*int32)(unsafe.Add(a, uint32(ae)))
	aWO = *(*int32)(unsafe.Add(a, uint32(xz)+32))
	if uint32(aWO) <= 63 {
		goto Iv
	}
	xA = *(*int32)(unsafe.Add(a, uint32(xz)+4))
	if xA == 0 {
		goto ht
	}
	Nh = *(*int32)(unsafe.Add(a, uint32(xA)+4))
	Ni = (0-Nh)&7 + Nh
	Nj = Ni - -64
	aWQ = *(*int32)(unsafe.Add(a, uint32(xA)+8))
	if base.B2i32(uint32(aWQ) < uint32(Nj))|base.B2i32(uint32(Nj) < uint32(Nh)) != 0 {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(xA)+4)) = Nj
	if Ni != 0 {
		n0 = Ni
		goto hu
	}
ht:
	m.StepsLeft = b - 1
	aWR = Fn2611(m, xz, 64)
	a = m.M
	b = m.StepsLeft
	n0 = aWR
hu:
	if n0 == 0 {
		goto Iw
	}
	aWS = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	aoB = aWS << 2
	if aoB != 0 {
		goto Ix
	}
Iy:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = n0
	n3 = 1
a2:
	if n3 == 0 {
		goto ae
	}
	aWY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aoG = aWY
	goto x3
hv:
	Nl = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	xB = n1 << 2
	xC = *(*int32)(unsafe.Add(a, uint32(ae)))
	aWU = *(*int32)(unsafe.Add(a, uint32(xC)+32))
	if uint32(aWU) < uint32(xB) {
		goto Iz
	}
	xD = *(*int32)(unsafe.Add(a, uint32(xC)+4))
	if xD == 0 {
		goto hw
	}
	Nm = *(*int32)(unsafe.Add(a, uint32(xD)+4))
	Nn = (0-Nm)&7 + Nm
	No = Nn + xB
	aWW = *(*int32)(unsafe.Add(a, uint32(xD)+8))
	if base.B2i32(uint32(aWW) < uint32(No))|base.B2i32(uint32(No) < uint32(Nm)) != 0 {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(xD)+4)) = No
	if Nn != 0 {
		n2 = Nn
		goto hx
	}
hw:
	m.StepsLeft = b - 1
	aWX = Fn2611(m, xC, xB)
	a = m.M
	b = m.StepsLeft
	n2 = aWX
hx:
	if n2 == 0 {
		goto IA
	}
	if Nl == 0 {
		goto hy
	}
	if uint32(n1) < uint32(Nl) {
		goto IB
	}
	aoE = Nl
IC:
	aoF = aoE << 2
	if aoF == 0 {
		goto hy
	}
	base.MemoryCopy(m, n2, aoA, aoF)
hy:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = n1
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = n2
	n3 = 1
	goto a2
ID:
	Nk = 1
	aoC = 3
	aoD = xy << (uint(aoC) % 32)
	n1 = xy<<(uint(Nk)%32) | base.B2i32(uint32(aoC) < uint32(Nk<<(uint(0-base.I32_clz(aoD-Nk))%32)-aoD))
	goto hv
Iu:
	xy = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if xy == 0 {
		n1 = 1
		goto hv
	}
	if uint32(xy) <= 268435455 {
		goto ID
	}
	n3 = 0
	goto a2
Iv:
	m.StepsLeft = b - 1
	aWP = Fn2612(m, xz, 64)
	a = m.M
	b = m.StepsLeft
	n0 = aWP
	goto hu
Iw:
	n3 = 0
	goto a2
Ix:
	aWT = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	base.MemoryCopy(m, n0, aWT, aoB)
	goto Iy
Iz:
	m.StepsLeft = b - 1
	aWV = Fn2612(m, xC, xB)
	a = m.M
	b = m.StepsLeft
	n2 = aWV
	goto hx
IA:
	n3 = 0
	goto a2
IB:
	aoE = n1
	goto IC
xW:
	aW4 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(i) < uint32(aW4) {
		goto IE
	}
	aW7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aW8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	aoJ = 0
	Nr = 1
	xF = n4 + Nr
	aoK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	xG = int32(*(*uint16)(unsafe.Add(a, uint32(aoK+n4<<(uint(Nr)%32)))))
	if base.B2i32((aW7|base.B2i32(aW8&144 != aoJ))&Nr == aoJ)|base.B2i32(xE <= xF)|base.B2i32(xG&64512 != 55296) != 0 {
		Ns = xF
		Nt = xG
		goto hz
	}
	aoL = int32(*(*uint16)(unsafe.Add(a, uint32(aoK+xF<<1))))
	if aoL&64512 != 56320 {
		Ns = xF
		Nt = xG
		goto hz
	}
	Ns = n4 + 2
	Nt = xG<<10 + aoL - 56613888
hz:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Nt
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Ns
	goto bS
IE:
	aW5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if aW5 != 0 {
		goto bS
	}
	aW6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aW6)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = xE
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2097152
	Nq = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Nq
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(Nq)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n4 - Nq
	goto bS
IF:
	m.StepsLeft = b - 1
	Fn6691(m, 8487027)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xX:
	xH = Nu + 1
	xI = *(*int32)(unsafe.Add(a, uint32(ah)+196))
	if xI == 0 {
		goto hA
	}
	aXa = *(*int32)(unsafe.Add(a, uint32(ah)+192))
	aoM = aXa + xI<<3
	aXb = *(*int32)(unsafe.Add(a, uint32(aoM-4)))
	if aXb+1 != n5 {
		goto hA
	}
	aoN = -2
	xJ = aoM - 8
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)))
	if xK == aoN {
		goto IG
	}
	switch Nu + 3 {
	case 0:
		xL = aoN
		xM = n5
		goto cv
	case 1:
		goto IH
	default:
	}
	if xH < xK {
		goto II
	}
	aoO = xK
IJ:
	if xK == -1 {
		goto IK
	}
	aoP = aoO
IL:
	xL = aoP
	xM = n5
cv:
	*(*int64)(unsafe.Add(a, uint32(xJ))) = base.I64_extend_i32_u(xL) | base.I64_extend_i32_u(xM)<<32
	goto fa
hA:
	aXc = *(*int32)(unsafe.Add(a, uint32(ah)+200))
	if aXc == xI {
		goto IM
	}
	aoQ = xI
IN:
	aXf = *(*int32)(unsafe.Add(a, uint32(ah)+192))
	*(*int64)(unsafe.Add(a, uint32(aXf+aoQ<<3))) = base.I64_extend_i32_u(xH) | base.I64_extend_i32_u(n5)<<32
	aXg = *(*int32)(unsafe.Add(a, uint32(ah)+196))
	*(*int32)(unsafe.Add(a, uint32(ah)+196)) = aXg + 1
	goto fa
IG:
	aBe = *(*int64)(unsafe.Add(a, uint32(xJ)))
	xL = base.I32_wrap_i64(aBe)
	xM = base.I32_wrap_i64(int64(uint64(aBe) >> 32))
	goto cv
IH:
	aBf = *(*int64)(unsafe.Add(a, uint32(xJ)))
	xL = base.I32_wrap_i64(aBf)
	xM = base.I32_wrap_i64(int64(uint64(aBf) >> 32))
	goto cv
II:
	aoO = xH
	goto IJ
IK:
	aoP = xH
	goto IL
IM:
	m.StepsLeft = b - 1
	aXd = Fn4247(m, ah+188, 1)
	a = m.M
	b = m.StepsLeft
	if aXd == 0 {
		goto IF
	}
	aXe = *(*int32)(unsafe.Add(a, uint32(ah)+196))
	aoQ = aXe
	goto IN
xT:
	m.StepsLeft = b - 1
	aXl = Fn2612(m, xN, 28)
	a = m.M
	b = m.StepsLeft
	Ny = aXl
	goto xV
xP:
	m.StepsLeft = b - 1
	aXt = Fn2612(m, xP, 20)
	a = m.M
	b = m.StepsLeft
	NC = aXt
	goto xR
xK:
	aoT = -2
	goto xL
xM:
	aoU = aoS
	goto xN
xE:
	aoV = 52
	goto xF
xG:
	aoX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(jX)+8)) = aoX
	m.StepsLeft = b - 1
	aoY = Fn3988(m, aoX, jX+12, jX+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aoY
	n6 = aoY
	goto xH
IO:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xI:
	jY = n6
	jZ = n6 + 8
	ao0 = aoZ
IP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aXK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xR = *(*int32)(unsafe.Add(a, uint32(aXK)))
	aXL = *(*int32)(unsafe.Add(a, uint32(xR)+32))
	if uint32(aXL) <= 27 {
		goto IQ
	}
	xS = *(*int32)(unsafe.Add(a, uint32(xR)+4))
	if xS == 0 {
		goto hB
	}
	NE = *(*int32)(unsafe.Add(a, uint32(xS)+4))
	NF = (0-NE)&7 + NE
	NG = NF + 28
	aXN = *(*int32)(unsafe.Add(a, uint32(xS)+8))
	if base.B2i32(uint32(aXN) < uint32(NG))|base.B2i32(uint32(NG) < uint32(NE)) != 0 {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(xS)+4)) = NG
	if NF != 0 {
		gE = NF
		goto IR
	}
hB:
	m.StepsLeft = b - 1
	aXO = Fn2611(m, xR, 28)
	a = m.M
	b = m.StepsLeft
	NH = aXO
IS:
	if NH == 0 {
		goto IO
	}
	gE = NH
IR:
	aBg = 0
	*(*int64)(unsafe.Add(a, uint32(gE)+12)) = aBg
	*(*int32)(unsafe.Add(a, uint32(gE)+8)) = ao0 + 1
	*(*int32)(unsafe.Add(a, uint32(gE)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(gE))) = 25409840
	*(*int64)(unsafe.Add(a, uint32(gE)+17)) = aBg
	NI = *(*int32)(unsafe.Add(a, uint32(jZ)))
	ao1 = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	if NI < ao1 {
		goto IT
	}
	aXQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao2 = 1
	ao3 = ao1<<(uint(ao2)%32) | ao2
	m.StepsLeft = b - 1
	NJ = Fn3989(m, aXQ, ao3)
	a = m.M
	b = m.StepsLeft
	NK = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 0 < NK {
		goto IU
	}
	NL = NK
IV:
	*(*int32)(unsafe.Add(a, uint32(jY)+4)) = ao3
	*(*int32)(unsafe.Add(a, uint32(jY))) = NJ
	*(*int32)(unsafe.Add(a, uint32(jZ))) = NL + 1
	*(*int32)(unsafe.Add(a, uint32(NJ+NL<<2))) = gE
IW:
	xT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao5 = *(*int32)(unsafe.Add(a, uint32(xT)+8))
	if ao5 < ND {
		jY = xT
		jZ = xT + 8
		ao0 = ao5
		goto IP
	}
	ao6 = xT
	goto xJ
IQ:
	m.StepsLeft = b - 1
	aXM = Fn2612(m, xR, 28)
	a = m.M
	b = m.StepsLeft
	NH = aXM
	goto IS
IT:
	*(*int32)(unsafe.Add(a, uint32(jZ))) = NI + 1
	aXP = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(aXP+NI<<2))) = gE
	goto IW
IU:
	ao4 = NK << 2
	if ao4 != 0 {
		goto IX
	}
IY:
	aXS = *(*int32)(unsafe.Add(a, uint32(jZ)))
	NL = aXS
	goto IV
IX:
	aXR = *(*int32)(unsafe.Add(a, uint32(jY)))
	base.MemoryCopy(m, NJ, aXR, ao4)
	goto IY
xz:
	aY0 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aY0 + 1
	G = bz
	H = bA
	I = bB
	c = e
	n = ce
	J = bC
	ah = cz
	i = al
	K = bD
	L = bE
	N = bF
	O = bG
	P = bH
	Q = bI
	R = bJ
	S = bK
	T = bL
	U = bM
	V = bN
	W = bO
	X = bP
	Y = bQ
	goto H
e5:
	aqx = 0
	if aqw != 43 {
		c9 = aqx
		da = ke
		db = kf
		goto h
	}
	aYM = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if aYM&1 == 0 {
		c9 = aqx
		da = ke
		db = kf
		goto h
	}
	ov = *(*int32)(unsafe.Add(a, uint32(e)+44))
	yz = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ov < yz {
		goto IZ
	}
	aYS = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(aYS)
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = yz + 1
I0:
	c9 = 2
	da = ke
	db = kf
	goto h
xw:
	aYL = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(aYL)
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 2097152
	aqv = 1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ot + aqv
	c9 = aqv
	da = os
	db = ou
	goto h
xx:
	aYJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	aYK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	aqs = 0
	OJ = 1
	yx = kd + OJ
	aqt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	yy = int32(*(*uint16)(unsafe.Add(a, uint32(aqt+kd<<(uint(OJ)%32)))))
	if base.B2i32((aYJ|base.B2i32(aYK&144 != aqs))&OJ == aqs)|base.B2i32(ot <= yx)|base.B2i32(yy&64512 != 55296) != 0 {
		OK = yx
		OL = yy
		goto hC
	}
	aqu = int32(*(*uint16)(unsafe.Add(a, uint32(aqt+yx<<1))))
	if aqu&64512 != 56320 {
		OK = yx
		OL = yy
		goto hC
	}
	OK = kd + 2
	OL = yy<<10 + aqu - 56613888
hC:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = OL
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = OK
	c9 = 1
	da = os
	db = ou
	goto h
xy:
	aYI = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(aYI)
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ot
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 2097152
	yw = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = yw
	*(*uint8)(unsafe.Add(a, uint32(e)+69)) = uint8(yw)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = kd - yw
	c9 = yw
	da = os
	db = ou
	goto h
xt:
	aYF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if aYF&144 == 0 {
		goto I1
	}
I2:
	aYH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if aYH != 0 {
		aO = bz
		aP = bA
		aQ = bB
		aR = bC
		aS = al
		aT = bD
		aU = bE
		aV = bF
		aW = bG
		aX = bH
		aY = bI
		aZ = bJ
		a0 = bK
		a1 = bL
		a2 = bM
		a3 = bN
		a4 = bO
		a5 = bP
		a6 = bQ
		goto b
	}
	OQ = 14
	goto e6
xu:
	aYE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if aYE != 0 {
		aO = bz
		aP = bA
		aQ = bB
		aR = bC
		aS = al
		aT = bD
		aU = bE
		aV = bF
		aW = bG
		aX = bH
		aY = bI
		aZ = bJ
		a0 = bK
		a1 = bL
		a2 = bM
		a3 = bN
		a4 = bO
		a5 = bP
		a6 = bQ
		goto b
	}
	OQ = 13
	goto e6
xj:
	*(*int32)(unsafe.Add(a, uint32(al)+236)) = 1
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = 0
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	oa = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if j0 < oa {
		goto I3
	}
	Og = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(Og)
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 2097152
	apn = 1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = oa + apn
	c9 = Og
	da = apn
	db = Og
	goto h
xi:
	*(*int32)(unsafe.Add(a, uint32(al)+236)) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = 1
	n9 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	xZ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if n9 < xZ {
		goto I4
	}
	api = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(api)
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 2097152
	apj = 1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = xZ + apj
	c9 = api
	da = 2147483647
	db = apj
	goto h
xh:
	*(*int32)(unsafe.Add(a, uint32(al)+236)) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = 0
	n8 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	xV = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if !(n8 < xV) {
		Oa = 0
		*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(Oa)
		*(*int32)(unsafe.Add(a, uint32(e)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(e)+44)) = xV + 1
		c9 = Oa
		da = 2147483647
		db = Oa
		goto h
	}
	aX2 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if uint32(al) < uint32(aX2) {
		goto I5
	}
	aX4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	aX5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	apb = 0
	N8 = 1
	xW = n8 + N8
	apc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	xX = int32(*(*uint16)(unsafe.Add(a, uint32(apc+n8<<(uint(N8)%32)))))
	if base.B2i32((aX4|base.B2i32(aX5&144 != apb))&N8 == apb)|base.B2i32(xV <= xW)|base.B2i32(xX&64512 != 55296) != 0 {
		N9 = xW
		xY = xX
		goto hD
	}
	apd = int32(*(*uint16)(unsafe.Add(a, uint32(apc+xW<<1))))
	if apd&64512 != 56320 {
		N9 = xW
		xY = xX
		goto hD
	}
	N9 = n8 + 2
	xY = xX<<10 + apd - 56613888
hD:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = xY
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = N9
	op = 2147483647
	oq = xY
	or = 0
	goto bP
I5:
	ao8 = 2147483647
	ao9 = 0
	aX3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if aX3 == 0 {
		apa = 0
		*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(apa)
		*(*int32)(unsafe.Add(a, uint32(e)+44)) = xV
		*(*int32)(unsafe.Add(a, uint32(e)+36)) = 2097152
		N7 = 1
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = N7
		*(*uint8)(unsafe.Add(a, uint32(e)+69)) = uint8(N7)
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = n8 - N7
		c9 = apa
		da = ao8
		db = ao9
		goto h
	}
	c9 = 0
	da = ao8
	db = ao9
	goto h
I4:
	aX6 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if uint32(al) < uint32(aX6) {
		goto I6
	}
	aX8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	aX9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	apf = 0
	Ob = 1
	x1 = n9 + Ob
	apg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	x2 = int32(*(*uint16)(unsafe.Add(a, uint32(apg+n9<<(uint(Ob)%32)))))
	if base.B2i32((aX8|base.B2i32(aX9&144 != apf))&Ob == apf)|base.B2i32(xZ <= x1)|base.B2i32(x2&64512 != 55296) != 0 {
		Oc = x1
		x3 = x2
		goto hE
	}
	aph = int32(*(*uint16)(unsafe.Add(a, uint32(apg+x1<<1))))
	if aph&64512 != 56320 {
		Oc = x1
		x3 = x2
		goto hE
	}
	Oc = n9 + 2
	x3 = x2<<10 + aph - 56613888
hE:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = x3
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = Oc
	op = 2147483647
	oq = x3
	or = 1
	goto bP
I6:
	aX7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if aX7 == 0 {
		ape = 0
		*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(ape)
		*(*int32)(unsafe.Add(a, uint32(e)+44)) = xZ
		*(*int32)(unsafe.Add(a, uint32(e)+36)) = 2097152
		x0 = 1
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = x0
		*(*uint8)(unsafe.Add(a, uint32(e)+69)) = uint8(x0)
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = n9 - x0
		c9 = ape
		da = 2147483647
		db = x0
		goto h
	}
	ke = 2147483647
	aqw = 43
	kf = 1
	goto e5
I3:
	aYa = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if uint32(al) < uint32(aYa) {
		goto I7
	}
	aYc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	aYd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	apk = 0
	Oe = 1
	x5 = j0 + Oe
	apl = *(*int32)(unsafe.Add(a, uint32(e)+28))
	x6 = int32(*(*uint16)(unsafe.Add(a, uint32(apl+j0<<(uint(Oe)%32)))))
	if base.B2i32((aYc|base.B2i32(aYd&144 != apk))&Oe == apk)|base.B2i32(oa <= x5)|base.B2i32(x6&64512 != 55296) != 0 {
		Of = x5
		x7 = x6
		goto hF
	}
	apm = int32(*(*uint16)(unsafe.Add(a, uint32(apl+x5<<1))))
	if apm&64512 != 56320 {
		Of = x5
		x7 = x6
		goto hF
	}
	Of = j0 + 2
	x7 = x6<<10 + apm - 56613888
hF:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = x7
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = Of
	op = 1
	oq = x7
	or = 0
	goto bP
I7:
	aYb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if aYb == 0 {
		Od = 0
		*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(Od)
		*(*int32)(unsafe.Add(a, uint32(e)+44)) = oa
		*(*int32)(unsafe.Add(a, uint32(e)+36)) = 2097152
		x4 = 1
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = x4
		*(*uint8)(unsafe.Add(a, uint32(e)+69)) = uint8(x4)
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = j0 - x4
		c9 = Od
		da = x4
		db = Od
		goto h
	}
	os = 1
	ot = oa
	ou = 0
	kd = j0
	goto xv
xk:
	app = -2
	goto xl
xm:
	apq = apo
	goto xn
hG:
	aqn = 1
	yu = cK + aqn
	yv = int32(*(*uint16)(unsafe.Add(a, uint32(cR+cK<<(uint(aqn)%32)))))
	if base.B2i32(fM&base.B2i32(yu < aL) == 0)|base.B2i32(yv&64512 != 55296) != 0 {
		OH = yv
		OI = yu
		goto hH
	}
	aqo = int32(*(*uint16)(unsafe.Add(a, uint32(cR+yu<<1))))
	if aqo&64512 != 56320 {
		OH = yv
		OI = yu
		goto hH
	}
	OH = yv<<10 + aqo - 56613888
	OI = cK + 2
hH:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = OH
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = OI
	goto T
hI:
	aYy = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(aYy)
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 2097152
	aqj = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aqj
	*(*uint8)(unsafe.Add(a, uint32(e)+69)) = uint8(aqj)
	aqk = -1
	if 65535 < uint32(OG) {
		goto I8
	}
	aql = aqk
I9:
	if OG == 2097152 {
		goto Ja
	}
	aqm = aql
Jb:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aqm + cK
	goto T
Jc:
	apE = 0
	aYn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	aYo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	fM = aYn | base.B2i32(aYo&144 != apE)
	cR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	yc = x9
	gF = apv
	apF = apw
	Oo = apE
	Op = ei
Jd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aYp = base.I32_div_u_s(-2147483601-yc, int32(10))
	if aYp < Oo {
		goto Je
	}
	if aL <= gF {
		Os = ei
		goto hJ
	}
	if uint32(Oi) <= uint32(x8) {
		goto Jf
	}
	apL = 1
	if Op&apL != 0 {
		yf = yc
		Ot = gF
		apQ = apL
		goto hK
	}
	apM = gF
Jg:
	ye = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ye
	*(*uint8)(unsafe.Add(a, uint32(e)+69)) = uint8(ye)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = apM - ye
	Os = ye
hJ:
	apN = 2097152
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = apN
	aqh = apN
	aqi = Os
Jh:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cK
	aYw = base.B2i32(cK < aL)
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(aYw)
	if cK < aL {
		goto Ji
	}
	goto bO
hL:
	apw = x9 - 48
	if uint32(apw) <= 9 {
		goto Jc
	}
	Ok = x9
	goto xq
Jj:
	aps = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Oj = 1
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(aps+j1<<(uint(Oj)%32)))))
	j3 = j1 + Oj
	aYf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	aYg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	apt = 0
	if (aYf|base.B2i32(aYg&144 != apt))&Oj == apt {
		j4 = j2
		j5 = j3
		goto a3
	}
	if aL <= j3 {
		j4 = j2
		j5 = j3
		goto a3
	}
	if j2&64512 != 55296 {
		j4 = j2
		j5 = j3
		goto a3
	}
	apu = int32(*(*uint16)(unsafe.Add(a, uint32(aps+j3<<1))))
	if apu&64512 != 56320 {
		j4 = j2
		j5 = j3
		goto a3
	}
	j4 = j2<<10 + apu - 56613888
	j5 = j1 + 2
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = j4
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = j5
	x9 = j4
	apv = j5
	goto hL
xo:
	Oi = *(*int32)(unsafe.Add(a, uint32(e)+72))
	ob = base.B2i32(uint32(Oi) <= uint32(x8))
	if uint32(Oi) <= uint32(x8) {
		goto Jj
	}
	aYe = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if aYe != 0 {
		x9 = Oh
		apv = j1
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cK
	apr = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = apr
	*(*uint8)(unsafe.Add(a, uint32(e)+69)) = uint8(apr)
	goto xp
xr:
	aYi = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if uint32(x8) < uint32(aYi) {
		goto Jk
	}
	aYl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	aYm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	apB = 0
	Ol = 1
	ya = cK + Ol
	apC = *(*int32)(unsafe.Add(a, uint32(e)+28))
	yb = int32(*(*uint16)(unsafe.Add(a, uint32(apC+cK<<(uint(Ol)%32)))))
	if base.B2i32((aYl|base.B2i32(aYm&144 != apB))&Ol == apB)|base.B2i32(aL <= ya)|base.B2i32(yb&64512 != 55296) != 0 {
		Om = ya
		On = yb
		goto hM
	}
	apD = int32(*(*uint16)(unsafe.Add(a, uint32(apC+ya<<1))))
	if apD&64512 != 56320 {
		Om = ya
		On = yb
		goto hM
	}
	Om = cK + 2
	On = yb<<10 + apD - 56613888
hM:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = On
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = Om
	goto T
Jk:
	aYj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if aYj != 0 {
		goto T
	}
	aYk = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(aYk)
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 2097152
	apx = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = apx
	*(*uint8)(unsafe.Add(a, uint32(e)+69)) = uint8(apx)
	apy = -1
	if 65535 < uint32(Ok) {
		goto Jl
	}
	apz = apy
Jm:
	if Ok == 2097152 {
		goto Jn
	}
	apA = apz
Jo:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = apA + cK
	goto T
Jl:
	apz = -2
	goto Jm
Jn:
	apA = apy
	goto Jo
cw:
	aqp = OF
	goto xs
Jp:
	if yg != 44 {
		goto Jq
	}
	if aL <= dw {
		yt = ei
		goto a4
	}
	if ob == 0 {
		goto Jr
	}
	apW = 1
	hV = dw + apW
	apX = 0
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(cR+dw<<(uint(apW)%32)))))
	if base.B2i32(fM&base.B2i32(hV < aL) == apX)|base.B2i32(j6&64512 != 55296) == apX {
		goto Js
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = j6
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = hV
	if j6 == 125 {
		goto Jt
	}
	ym = j6
	Oz = hV
Ju:
	apY = 0
	apZ = ym - 48
	if 9 < uint32(apZ) {
		yn = ym
		yo = apY
		kb = Oz
		goto hN
	}
	ap0 = ym
	OA = apY
	j7 = Oz
	ap1 = apZ
Jv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aYs = base.I32_div_u_s(-2147483601-ap0, int32(10))
	if aYs < OA {
		goto Jw
	}
	if aL <= j7 {
		yt = ei
		goto a4
	}
	ap4 = 1
	on = int32(*(*uint16)(unsafe.Add(a, uint32(cR+j7<<(uint(ap4)%32)))))
	oo = j7 + ap4
	if base.B2i32(oo < aL)&fM == 0 {
		goto Jx
	}
	if on&64512 != 55296 {
		hW = on
		ka = oo
		goto cx
	}
	ap5 = int32(*(*uint16)(unsafe.Add(a, uint32(cR+oo<<1))))
	if ap5&64512 != 56320 {
		hW = on
		ka = oo
		goto cx
	}
	hW = on<<10 + ap5 - 56613888
	ka = j7 + 2
cx:
	ap6 = 10
	ap7 = OA*ap6 + ap1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = hW
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ka
	ap8 = hW - 48
	if uint32(ap8) < uint32(ap6) {
		ap0 = hW
		OA = ap7
		j7 = ka
		ap1 = ap8
		goto Jv
	}
	yn = hW
	yo = ap7
	kb = ka
hN:
	if yn == 125 {
		goto Jy
	}
	aqe = yn
	aqf = ei
Jz:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cK
	aqg = base.B2i32(cK < aL)
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(aqg)
	if aqg == 0 {
		goto bO
	}
	if ob == 0 {
		goto JA
	}
	goto hG
hO:
	goto Jp
hK:
	apR = 10
	apS = Oo*apR + apF
	apT = yf - 48
	if uint32(apT) < uint32(apR) {
		yc = yf
		gF = Ot
		apF = apT
		Oo = apS
		Op = apQ
		goto Jd
	}
	yg = yf
	dw = Ot
	yh = apS
	goto hO
Jf:
	apO = 1
	og = int32(*(*uint16)(unsafe.Add(a, uint32(cR+gF<<(uint(apO)%32)))))
	oh = gF + apO
	if base.B2i32(oh < aL)&fM == 0 {
		goto JB
	}
	if og&64512 != 55296 {
		oi = og
		oj = oh
		goto cy
	}
	apP = int32(*(*uint16)(unsafe.Add(a, uint32(cR+oh<<1))))
	if apP&64512 != 56320 {
		oi = og
		oj = oh
		goto cy
	}
	oi = og<<10 + apP - 56613888
	oj = gF + 2
cy:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = oi
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = oj
	yf = oi
	Ot = oj
	apQ = Op
	goto hK
Je:
	apG = yc
	hU = gF
	Oq = ei
JC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL <= hU {
		Os = ei
		goto hJ
	}
	if ob == 0 {
		goto JD
	}
	apI = 1
	oc = int32(*(*uint16)(unsafe.Add(a, uint32(cR+hU<<(uint(apI)%32)))))
	od = hU + apI
	if base.B2i32(od < aL)&fM == 0 {
		goto JE
	}
	if oc&64512 != 55296 {
		oe = oc
		of = od
		goto cz
	}
	apJ = int32(*(*uint16)(unsafe.Add(a, uint32(cR+od<<1))))
	if apJ&64512 != 56320 {
		oe = oc
		of = od
		goto cz
	}
	oe = oc<<10 + apJ - 56613888
	of = hU + 2
cz:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = oe
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = of
	yd = oe
	Or = of
	apK = Oq
JF:
	if uint32(yd-48) < 10 {
		apG = yd
		hU = Or
		Oq = apK
		goto JC
	}
	yg = yd
	dw = Or
	yh = 2147483647
	goto hO
JD:
	apH = 1
	if Oq&apH != 0 {
		yd = apG
		Or = hU
		apK = apH
		goto JF
	}
	apM = hU
	goto Jg
JE:
	oe = oc
	of = od
	goto cz
JB:
	oi = og
	oj = oh
	goto cy
a4:
	aqd = 2097152
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aqd
	aqe = aqd
	aqf = yt
	goto Jz
Z:
	*(*int32)(unsafe.Add(a, uint32(al+16))) = yh
	*(*int32)(unsafe.Add(a, uint32(al+236))) = kc
	OF = 1
	goto cw
Jt:
	if hV < aL {
		goto JG
	}
	aYv = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(aYv)
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aL + 1
	kc = 2147483647
	goto Z
cA:
	kc = yh
	goto Z
JH:
	aYu = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(aYu)
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aL + 1
	goto cA
Jq:
	if yg != 125 {
		aqh = yg
		aqi = ei
		goto Jh
	}
	if aL <= dw {
		goto JH
	}
	if ob == 0 {
		goto JI
	}
	apU = 1
	yi = dw + apU
	yj = int32(*(*uint16)(unsafe.Add(a, uint32(cR+dw<<(uint(apU)%32)))))
	if base.B2i32(fM&base.B2i32(yi < aL) == 0)|base.B2i32(yj&64512 != 55296) != 0 {
		Ov = yj
		Ow = yi
		goto hP
	}
	apV = int32(*(*uint16)(unsafe.Add(a, uint32(cR+yi<<1))))
	if apV&64512 != 56320 {
		Ov = yj
		Ow = yi
		goto hP
	}
	Ov = yj<<10 + apV - 56613888
	Ow = dw + 2
hP:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = Ov
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = Ow
	goto cA
JI:
	if ei&1 != 0 {
		kc = yh
		goto Z
	}
	aYq = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(aYq)
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 2097152
	Ou = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Ou
	*(*uint8)(unsafe.Add(a, uint32(e)+69)) = uint8(Ou)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dw - Ou
	goto cA
Jy:
	if kb < aL {
		goto JJ
	}
	aYt = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(aYt)
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aL + 1
	kc = yo
	goto Z
JK:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cK
	ap9 = base.B2i32(cK < aL)
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(ap9)
	if ap9 == 0 {
		goto bO
	}
	goto T
Jr:
	if ei&1 != 0 {
		goto JK
	}
	yk = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = yk
	*(*uint8)(unsafe.Add(a, uint32(e)+69)) = uint8(yk)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dw - yk
	yt = yk
	goto a4
Js:
	yl = int32(*(*uint16)(unsafe.Add(a, uint32(cR+hV<<1))))
	aYr = base.B2i32(yl&64512 == 56320)
	if yl&64512 == 56320 {
		goto JL
	}
	Ox = j6
JM:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = Ox
	if yl&64512 == 56320 {
		goto JN
	}
	Oy = hV
JO:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = Oy
	ym = Ox
	Oz = Oy
	goto Ju
JL:
	Ox = yl + j6<<10 - 56613888
	goto JM
JN:
	Oy = dw + 2
	goto JO
Jw:
	ok = j7
JP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL <= ok {
		yt = ei
		goto a4
	}
	ap2 = 1
	ol = int32(*(*uint16)(unsafe.Add(a, uint32(cR+ok<<(uint(ap2)%32)))))
	om = ok + ap2
	if base.B2i32(om < aL)&fM == 0 {
		goto JQ
	}
	if ol&64512 != 55296 {
		j8 = ol
		j9 = om
		goto cB
	}
	ap3 = int32(*(*uint16)(unsafe.Add(a, uint32(cR+om<<1))))
	if ap3&64512 != 56320 {
		j8 = ol
		j9 = om
		goto cB
	}
	j8 = ol<<10 + ap3 - 56613888
	j9 = ok + 2
cB:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = j8
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = j9
	if uint32(j8-48) < 10 {
		ok = j9
		goto JP
	}
	yn = j8
	yo = 2147483647
	kb = j9
	goto hN
JQ:
	j8 = ol
	j9 = om
	goto cB
Jx:
	hW = on
	ka = oo
	goto cx
JJ:
	aqa = 1
	yp = kb + aqa
	yq = int32(*(*uint16)(unsafe.Add(a, uint32(cR+kb<<(uint(aqa)%32)))))
	if base.B2i32(fM&base.B2i32(yp < aL) == 0)|base.B2i32(yq&64512 != 55296) != 0 {
		OB = yq
		OC = yp
		goto hQ
	}
	aqb = int32(*(*uint16)(unsafe.Add(a, uint32(cR+yp<<1))))
	if aqb&64512 != 56320 {
		OB = yq
		OC = yp
		goto hQ
	}
	OB = yq<<10 + aqb - 56613888
	OC = kb + 2
hQ:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = OB
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = OC
	kc = yo
	goto Z
JG:
	yr = dw + 2
	ys = int32(*(*uint16)(unsafe.Add(a, uint32(cR+hV<<1))))
	if base.B2i32(fM&base.B2i32(yr < aL) == 0)|base.B2i32(ys&64512 != 55296) != 0 {
		OD = ys
		OE = yr
		goto hR
	}
	aqc = int32(*(*uint16)(unsafe.Add(a, uint32(cR+yr<<1))))
	if aqc&64512 != 56320 {
		OD = ys
		OE = yr
		goto hR
	}
	OD = ys<<10 + aqc - 56613888
	OE = dw + 3
hR:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = OD
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = OE
	kc = 2147483647
	goto Z
JA:
	if aqf&1 != 0 {
		OF = 0
		goto cw
	}
	OG = aqe
	goto hI
Ji:
	if ob != 0 {
		goto hG
	}
	if aqi&1 != 0 {
		OF = 0
		goto cw
	}
	OG = aqh
	goto hI
I8:
	aql = -2
	goto I9
Ja:
	aqm = aqk
	goto Jb
I1:
	aYG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	if aYG&1 == 0 {
		G = bz
		H = bA
		I = bB
		c = e
		n = ce
		J = bC
		ah = cz
		i = al
		K = bD
		L = bE
		N = bF
		O = bG
		P = bH
		Q = bI
		R = bJ
		S = bK
		T = bL
		U = bM
		V = bN
		W = bO
		X = bP
		Y = bQ
		goto H
	}
	goto I2
IZ:
	aYN = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if uint32(al) < uint32(aYN) {
		goto JR
	}
	aYQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	aYR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	aqz = 0
	ON = 1
	yA = ov + ON
	aqA = *(*int32)(unsafe.Add(a, uint32(e)+28))
	yB = int32(*(*uint16)(unsafe.Add(a, uint32(aqA+ov<<(uint(ON)%32)))))
	if base.B2i32((aYQ|base.B2i32(aYR&144 != aqz))&ON == aqz)|base.B2i32(yz <= yA)|base.B2i32(yB&64512 != 55296) != 0 {
		OO = yA
		OP = yB
		goto hS
	}
	aqB = int32(*(*uint16)(unsafe.Add(a, uint32(aqA+yA<<1))))
	if aqB&64512 != 56320 {
		OO = yA
		OP = yB
		goto hS
	}
	OO = ov + 2
	OP = yB<<10 + aqB - 56613888
hS:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = OP
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = OO
	goto I0
JR:
	aqy = 2
	aYO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if aYO != 0 {
		c9 = aqy
		da = ke
		db = kf
		goto h
	}
	aYP = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(aYP)
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = yz
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 2097152
	OM = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = OM
	*(*uint8)(unsafe.Add(a, uint32(e)+69)) = uint8(OM)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ov - OM
	c9 = aqy
	da = ke
	db = kf
	goto h
xA:
	aqE = -2
	goto xB
xC:
	aqF = aqD
	goto xD
i5:
	ek = 0
	goto J
cL:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 25
	aZN = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+73)) = uint8(aZN)
	aZO = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	aZP = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	*(*int32)(unsafe.Add(a, uint32(aa)+48)) = aZP
	arq = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+68)) = uint8(arq)
	arr = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	*(*int32)(unsafe.Add(a, uint32(aa)+40)) = 2097152
	ars = -1
	if 65535 < uint32(arr) {
		goto JS
	}
	art = ars
JT:
	if arr == 2097152 {
		goto JU
	}
	aru = art
JV:
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = aZO + aru
	ek = arq
	goto J
bd:
	aZE = *(*int32)(unsafe.Add(a, uint32(bc)))
	aZF = *(*int32)(unsafe.Add(a, uint32(aZE)+96))
	m.StepsLeft = b - 1
	aZG = m.T0[aZF].(func(*base.Module, int32) int32)(m, bc)
	a = m.M
	b = m.StepsLeft
	if aZG == 0 {
		ek = bc
		goto J
	}
	aZH = *(*int32)(unsafe.Add(a, uint32(bc)))
	aZI = *(*int32)(unsafe.Add(a, uint32(aZH)+92))
	m.StepsLeft = b - 1
	aZJ = m.T0[aZI].(func(*base.Module, int32) int32)(m, bc)
	a = m.M
	b = m.StepsLeft
	aZK = *(*int32)(unsafe.Add(a, uint32(aZJ)+8))
	aZL = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	if aZK != aZL {
		ek = bc
		goto J
	}
	aZM = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+69)) = uint8(aZM)
	ek = bc
	goto J
i7:
	m.StepsLeft = b - 1
	aZb = Fn2612(m, yC, 28)
	a = m.M
	b = m.StepsLeft
	OY = aZb
	goto i9
ak:
	aZj = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+73)))
	if aZj == 0 {
		goto cL
	}
	ek = 0
	goto J
JW:
	O5 = base.B2i32(uint32(aqP) < uint32(aqQ))
	goto jf
jb:
	O2 = kh
	goto jc
jd:
	O3 = O0
	O4 = aqN
	aqO = O2
JX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aqP = int32(*(*uint16)(unsafe.Add(a, uint32(O4))))
	aqQ = int32(*(*uint16)(unsafe.Add(a, uint32(O3))))
	if aqP != aqQ {
		goto JW
	}
	aqR = 2
	aqS = aqO - 1
	if aqS != 0 {
		O3 = O3 + aqR
		O4 = O4 + aqR
		aqO = aqS
		goto JX
	}
	goto je
jg:
	ow = aqL
	goto jh
ji:
	aqT = 4
	goto jj
JY:
	if uint32(aqZ) <= uint32(aqY) {
		goto jo
	}
	goto ak
jk:
	O7 = O6
	goto jl
jm:
	aqX = O7
	O8 = aqW
	O9 = O0
JZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aqY = int32(*(*uint16)(unsafe.Add(a, uint32(O9))))
	aqZ = int32(*(*uint16)(unsafe.Add(a, uint32(O8))))
	if aqY != aqZ {
		goto JY
	}
	aq0 = 2
	aq1 = aqX - 1
	if aq1 != 0 {
		aqX = aq1
		O8 = O8 + aq0
		O9 = O9 + aq0
		goto JZ
	}
	goto jn
jp:
	aZk = *(*int32)(unsafe.Add(a, uint32(aq2)))
	Pa = aZk
	aq4 = aq3 << 2
J0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = aa + 4
	aZl = *(*int32)(unsafe.Add(a, uint32(Pa)))
	aZm = m.G0
	ki = aZm - 16
	m.G0 = ki
	aZn = int32(*(*uint8)(unsafe.Add(a, uint32(gI)+67)))
	if aZn != 0 {
		goto J1
	}
	aq5 = 48
J2:
	Pb = *(*int32)(unsafe.Add(a, uint32(gI+aq5)))
	*(*int32)(unsafe.Add(a, uint32(ki)+12)) = Pb
	aq6 = *(*int32)(unsafe.Add(a, uint32(gI)+16))
	if aq6 == 0 {
		goto J3
	}
	ox = aq6
J4:
	aq9 = *(*int32)(unsafe.Add(a, uint32(ox)+8))
	if aq9 < Pb {
		goto J5
	}
	arg = ox
J6:
	aZx = *(*int32)(unsafe.Add(a, uint32(arg)))
	arh = *(*int32)(unsafe.Add(a, uint32(aZx+aZl<<2-4)))
	m.G0 = ki + 16
	Pk = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	ari = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	if Pk < ari {
		goto J7
	}
	aZz = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	arj = 1
	ark = ari<<(uint(arj)%32) | arj
	m.StepsLeft = b - 1
	Pl = Fn11164(m, aZz, ark, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	Pm = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	if 0 < Pm {
		goto J8
	}
	Pn = Pm
J9:
	*(*int32)(unsafe.Add(a, uint32(ej)+8)) = ark
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = Pl
	*(*int32)(unsafe.Add(a, uint32(ej)+12)) = Pn + 1
	*(*int32)(unsafe.Add(a, uint32(Pl+Pn<<2))) = arh
Ka:
	arm = 4
	arn = aq4 - arm
	if arn != 0 {
		Pa = Pa + arm
		aq4 = arn
		goto J0
	}
	goto jq
J1:
	aq5 = 52
	goto J2
J3:
	aq7 = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	*(*int32)(unsafe.Add(a, uint32(ki)+8)) = aq7
	m.StepsLeft = b - 1
	aq8 = Fn3988(m, aq7, ki+12, ki+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gI)+16)) = aq8
	ox = aq8
	goto J4
Kb:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J5:
	kj = ox
	kk = ox + 8
	ara = aq9
Kc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZo = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	yF = *(*int32)(unsafe.Add(a, uint32(aZo)))
	aZp = *(*int32)(unsafe.Add(a, uint32(yF)+32))
	if uint32(aZp) <= 27 {
		goto Kd
	}
	yG = *(*int32)(unsafe.Add(a, uint32(yF)+4))
	if yG == 0 {
		goto hT
	}
	Pc = *(*int32)(unsafe.Add(a, uint32(yG)+4))
	Pd = (0-Pc)&7 + Pc
	Pe = Pd + 28
	aZr = *(*int32)(unsafe.Add(a, uint32(yG)+8))
	if base.B2i32(uint32(aZr) < uint32(Pe))|base.B2i32(uint32(Pe) < uint32(Pc)) != 0 {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(yG)+4)) = Pe
	if Pd != 0 {
		gJ = Pd
		goto Ke
	}
hT:
	m.StepsLeft = b - 1
	aZs = Fn2611(m, yF, 28)
	a = m.M
	b = m.StepsLeft
	Pf = aZs
Kf:
	if Pf == 0 {
		goto Kb
	}
	gJ = Pf
Ke:
	aBh = 0
	*(*int64)(unsafe.Add(a, uint32(gJ)+12)) = aBh
	*(*int32)(unsafe.Add(a, uint32(gJ)+8)) = ara + 1
	*(*int32)(unsafe.Add(a, uint32(gJ)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 25409840
	*(*int64)(unsafe.Add(a, uint32(gJ)+17)) = aBh
	Pg = *(*int32)(unsafe.Add(a, uint32(kk)))
	arb = *(*int32)(unsafe.Add(a, uint32(kj)+4))
	if Pg < arb {
		goto Kg
	}
	aZu = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	arc = 1
	ard = arb<<(uint(arc)%32) | arc
	m.StepsLeft = b - 1
	Ph = Fn3989(m, aZu, ard)
	a = m.M
	b = m.StepsLeft
	Pi = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 0 < Pi {
		goto Kh
	}
	Pj = Pi
Ki:
	*(*int32)(unsafe.Add(a, uint32(kj)+4)) = ard
	*(*int32)(unsafe.Add(a, uint32(kj))) = Ph
	*(*int32)(unsafe.Add(a, uint32(kk))) = Pj + 1
	*(*int32)(unsafe.Add(a, uint32(Ph+Pj<<2))) = gJ
Kj:
	yH = *(*int32)(unsafe.Add(a, uint32(gI)+16))
	arf = *(*int32)(unsafe.Add(a, uint32(yH)+8))
	if arf < Pb {
		kj = yH
		kk = yH + 8
		ara = arf
		goto Kc
	}
	arg = yH
	goto J6
Kd:
	m.StepsLeft = b - 1
	aZq = Fn2612(m, yF, 28)
	a = m.M
	b = m.StepsLeft
	Pf = aZq
	goto Kf
Kg:
	*(*int32)(unsafe.Add(a, uint32(kk))) = Pg + 1
	aZt = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(aZt+Pg<<2))) = gJ
	goto Kj
Kh:
	are = Pi << 2
	if are != 0 {
		goto Kk
	}
Kl:
	aZw = *(*int32)(unsafe.Add(a, uint32(kk)))
	Pj = aZw
	goto Ki
Kk:
	aZv = *(*int32)(unsafe.Add(a, uint32(kj)))
	base.MemoryCopy(m, Ph, aZv, are)
	goto Kl
J7:
	*(*int32)(unsafe.Add(a, uint32(ej)+12)) = Pk + 1
	aZy = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	*(*int32)(unsafe.Add(a, uint32(aZy+Pk<<2))) = arh
	goto Ka
J8:
	arl = Pm << 2
	if arl != 0 {
		goto Km
	}
Kn:
	aZB = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	Pn = aZB
	goto J9
Km:
	aZA = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	base.MemoryCopy(m, Pl, aZA, arl)
	goto Kn
JS:
	art = -2
	goto JT
JU:
	aru = ars
	goto JV
jr:
	bbg = *(*int64)(unsafe.Add(a, uint32(aa)+12))
	*(*int64)(unsafe.Add(a, uint32(be)+20)) = bbg
	af = cf
	cY = cg
	hX = ch
	y2 = Po
	g = ci
	y3 = aa
	oE = cj
	y4 = ck
	oF = cl
	gO = cm
	kr = cn
	hY = co
	eJ = cp
	eK = cq
	eL = cr
	eM = cs
	dx = ct
	goto be
js:
	eH = aa + 104
	arv = 0
	*(*int32)(unsafe.Add(a, uint32(eH)+32)) = arv
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = 25341788
	aZR = *(*int32)(unsafe.Add(a, _consts[6]))
	aZS = *(*int32)(unsafe.Add(a, uint32(aZR-12)))
	aZT = *(*int32)(unsafe.Add(a, uint32(aZS)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = 25406992
	*(*int32)(unsafe.Add(a, uint32(eH))) = 25406972
	m.StepsLeft = b - 1
	Fn634(m, aa+108, aZT)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(eH)+84)) = uint8(arv)
	*(*int64)(unsafe.Add(a, uint32(eH)+76)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = 25406936
	*(*int32)(unsafe.Add(a, uint32(eH))) = 25406916
	*(*int32)(unsafe.Add(a, uint32(aa)+80)) = 25408280
	aZU = 116
	*(*uint8)(unsafe.Add(a, uint32(aa)+100)) = uint8(aZU)
	*(*int64)(unsafe.Add(a, uint32(aa)+92)) = 0
	aZV = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = aZV
	*(*int32)(unsafe.Add(a, uint32(aa)+84)) = eH
	aZW = *(*int32)(unsafe.Add(a, uint32(ek)))
	aZX = *(*int32)(unsafe.Add(a, uint32(aZW)+8))
	m.StepsLeft = b - 1
	aZY = m.T0[aZX].(func(*base.Module, int32, int32, int32) int32)(m, ek, aa+80, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aZZ = Fn3887(m, eH, 8637599, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aZ0 = Fn631(m, aa+108)
	a = m.M
	b = m.StepsLeft
	goto jt
ju:
	aZ4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+69)))
	arx = aZ4 & base.B2i32(arw == 0)
	goto jv
jw:
	m.StepsLeft = b - 1
	aZ8 = Fn2612(m, yI, 16)
	a = m.M
	b = m.StepsLeft
	Ps = aZ8
	goto jy
cQ:
	goto al
jC:
	arF = 52
	goto jD
jE:
	arH = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	*(*int32)(unsafe.Add(a, uint32(kl)+8)) = arH
	m.StepsLeft = b - 1
	arI = Fn3988(m, arH, kl+12, kl+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gK)+16)) = arI
	oy = arI
	goto jF
Ko:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jG:
	km = oy
	kn = oy + 8
	arK = arJ
Kp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0f = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	yL = *(*int32)(unsafe.Add(a, uint32(a0f)))
	a0g = *(*int32)(unsafe.Add(a, uint32(yL)+32))
	if uint32(a0g) <= 27 {
		goto Kq
	}
	yM = *(*int32)(unsafe.Add(a, uint32(yL)+4))
	if yM == 0 {
		goto hU
	}
	Pv = *(*int32)(unsafe.Add(a, uint32(yM)+4))
	Pw = (0-Pv)&7 + Pv
	Px = Pw + 28
	a0i = *(*int32)(unsafe.Add(a, uint32(yM)+8))
	if base.B2i32(uint32(a0i) < uint32(Px))|base.B2i32(uint32(Px) < uint32(Pv)) != 0 {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(yM)+4)) = Px
	if Pw != 0 {
		gL = Pw
		goto Kr
	}
hU:
	m.StepsLeft = b - 1
	a0j = Fn2611(m, yL, 28)
	a = m.M
	b = m.StepsLeft
	Py = a0j
Ks:
	if Py == 0 {
		goto Ko
	}
	gL = Py
Kr:
	aBi = 0
	*(*int64)(unsafe.Add(a, uint32(gL)+12)) = aBi
	*(*int32)(unsafe.Add(a, uint32(gL)+8)) = arK + 1
	*(*int32)(unsafe.Add(a, uint32(gL)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(gL))) = 25409840
	*(*int64)(unsafe.Add(a, uint32(gL)+17)) = aBi
	Pz = *(*int32)(unsafe.Add(a, uint32(kn)))
	arL = *(*int32)(unsafe.Add(a, uint32(km)+4))
	if Pz < arL {
		goto Kt
	}
	a0l = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	arM = 1
	arN = arL<<(uint(arM)%32) | arM
	m.StepsLeft = b - 1
	PA = Fn3989(m, a0l, arN)
	a = m.M
	b = m.StepsLeft
	PB = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 0 < PB {
		goto Ku
	}
	PC = PB
Kv:
	*(*int32)(unsafe.Add(a, uint32(km)+4)) = arN
	*(*int32)(unsafe.Add(a, uint32(km))) = PA
	*(*int32)(unsafe.Add(a, uint32(kn))) = PC + 1
	*(*int32)(unsafe.Add(a, uint32(PA+PC<<2))) = gL
Kw:
	yN = *(*int32)(unsafe.Add(a, uint32(gK)+16))
	arP = *(*int32)(unsafe.Add(a, uint32(yN)+8))
	if arP < Pu {
		km = yN
		kn = yN + 8
		arK = arP
		goto Kp
	}
	arQ = yN
	goto jH
Kq:
	m.StepsLeft = b - 1
	a0h = Fn2612(m, yL, 28)
	a = m.M
	b = m.StepsLeft
	Py = a0h
	goto Ks
Kt:
	*(*int32)(unsafe.Add(a, uint32(kn))) = Pz + 1
	a0k = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(a0k+Pz<<2))) = gL
	goto Kw
Ku:
	arO = PB << 2
	if arO != 0 {
		goto Kx
	}
Ky:
	a0n = *(*int32)(unsafe.Add(a, uint32(kn)))
	PC = a0n
	goto Kv
Kx:
	a0m = *(*int32)(unsafe.Add(a, uint32(km)))
	base.MemoryCopy(m, PA, a0m, arO)
	goto Ky
jI:
	*(*int32)(unsafe.Add(a, uint32(yO))) = arR
	ar0 = yO
	goto jS
jJ:
	arX = arW
	goto jK
jL:
	oz = 1073741823
	goto jM
jN:
	yR = 0
	goto cS
jO:
	m.StepsLeft = b - 1
	a0r = Fn2612(m, yP, oA)
	a = m.M
	b = m.StepsLeft
	PH = a0r
	goto jP
jQ:
	base.MemoryCopy(m, arZ, arY, PJ)
	goto jR
jT:
	PL = ar2
Kz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar3 = *(*int32)(unsafe.Add(a, uint32(PL)))
	if ar3 != 0 {
		PL = ar3
		goto Kz
	}
	PO = PL
	goto jV
kj:
	bbh = *(*int64)(unsafe.Add(a, uint32(Z)+12))
	*(*int64)(unsafe.Add(a, uint32(bd)+20)) = bbh
	af = bW
	cY = bX
	hX = bY
	y2 = PQ
	g = bZ
	y3 = Z
	oE = b0
	y4 = b1
	oF = b2
	gO = b3
	kr = b4
	hY = b5
	eJ = b6
	eK = b7
	eL = b8
	eM = b9
	dx = ca
	goto be
kk:
	eI = Z + 104
	ar4 = 0
	*(*int32)(unsafe.Add(a, uint32(eI)+32)) = ar4
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = 25341788
	a0x = *(*int32)(unsafe.Add(a, _consts[6]))
	a0y = *(*int32)(unsafe.Add(a, uint32(a0x-12)))
	a0z = *(*int32)(unsafe.Add(a, uint32(a0y)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = 25406992
	*(*int32)(unsafe.Add(a, uint32(eI))) = 25406972
	m.StepsLeft = b - 1
	Fn634(m, Z+108, a0z)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(eI)+84)) = uint8(ar4)
	*(*int64)(unsafe.Add(a, uint32(eI)+76)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = 25406936
	*(*int32)(unsafe.Add(a, uint32(eI))) = 25406916
	*(*int32)(unsafe.Add(a, uint32(Z)+80)) = 25408280
	a0A = 116
	*(*uint8)(unsafe.Add(a, uint32(Z)+100)) = uint8(a0A)
	*(*int64)(unsafe.Add(a, uint32(Z)+92)) = 0
	a0B = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(Z)+88)) = a0B
	*(*int32)(unsafe.Add(a, uint32(Z)+84)) = eI
	a0C = *(*int32)(unsafe.Add(a, uint32(el)))
	a0D = *(*int32)(unsafe.Add(a, uint32(a0C)+8))
	m.StepsLeft = b - 1
	a0E = m.T0[a0D].(func(*base.Module, int32, int32, int32) int32)(m, el, Z+80, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a0F = Fn3887(m, eI, 8637599, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a0G = Fn631(m, Z+108)
	a = m.M
	b = m.StepsLeft
	goto kl
km:
	a0K = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+69)))
	ar6 = a0K & base.B2i32(ar5 == 0)
	goto kn
ko:
	m.StepsLeft = b - 1
	a0O = Fn2612(m, yS, 16)
	a = m.M
	b = m.StepsLeft
	PU = a0O
	goto kq
cY:
	goto al
ku:
	ase = 52
	goto kv
kw:
	asg = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	*(*int32)(unsafe.Add(a, uint32(ko)+8)) = asg
	m.StepsLeft = b - 1
	ash = Fn3988(m, asg, ko+12, ko+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gM)+16)) = ash
	oB = ash
	goto kx
KA:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ky:
	kp = oB
	kq = oB + 8
	asj = asi
KB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0V = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	yV = *(*int32)(unsafe.Add(a, uint32(a0V)))
	a0W = *(*int32)(unsafe.Add(a, uint32(yV)+32))
	if uint32(a0W) <= 27 {
		goto KC
	}
	yW = *(*int32)(unsafe.Add(a, uint32(yV)+4))
	if yW == 0 {
		goto hV
	}
	PX = *(*int32)(unsafe.Add(a, uint32(yW)+4))
	PY = (0-PX)&7 + PX
	PZ = PY + 28
	a0Y = *(*int32)(unsafe.Add(a, uint32(yW)+8))
	if base.B2i32(uint32(a0Y) < uint32(PZ))|base.B2i32(uint32(PZ) < uint32(PX)) != 0 {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(yW)+4)) = PZ
	if PY != 0 {
		gN = PY
		goto KD
	}
hV:
	m.StepsLeft = b - 1
	a0Z = Fn2611(m, yV, 28)
	a = m.M
	b = m.StepsLeft
	P0 = a0Z
KE:
	if P0 == 0 {
		goto KA
	}
	gN = P0
KD:
	aBj = 0
	*(*int64)(unsafe.Add(a, uint32(gN)+12)) = aBj
	*(*int32)(unsafe.Add(a, uint32(gN)+8)) = asj + 1
	*(*int32)(unsafe.Add(a, uint32(gN)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(gN))) = 25409840
	*(*int64)(unsafe.Add(a, uint32(gN)+17)) = aBj
	P1 = *(*int32)(unsafe.Add(a, uint32(kq)))
	ask = *(*int32)(unsafe.Add(a, uint32(kp)+4))
	if P1 < ask {
		goto KF
	}
	a01 = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	asl = 1
	asm = ask<<(uint(asl)%32) | asl
	m.StepsLeft = b - 1
	P2 = Fn3989(m, a01, asm)
	a = m.M
	b = m.StepsLeft
	P3 = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 0 < P3 {
		goto KG
	}
	P4 = P3
KH:
	*(*int32)(unsafe.Add(a, uint32(kp)+4)) = asm
	*(*int32)(unsafe.Add(a, uint32(kp))) = P2
	*(*int32)(unsafe.Add(a, uint32(kq))) = P4 + 1
	*(*int32)(unsafe.Add(a, uint32(P2+P4<<2))) = gN
KI:
	yX = *(*int32)(unsafe.Add(a, uint32(gM)+16))
	aso = *(*int32)(unsafe.Add(a, uint32(yX)+8))
	if aso < PW {
		kp = yX
		kq = yX + 8
		asj = aso
		goto KB
	}
	asp = yX
	goto kz
KC:
	m.StepsLeft = b - 1
	a0X = Fn2612(m, yV, 28)
	a = m.M
	b = m.StepsLeft
	P0 = a0X
	goto KE
KF:
	*(*int32)(unsafe.Add(a, uint32(kq))) = P1 + 1
	a00 = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(a00+P1<<2))) = gN
	goto KI
KG:
	asn = P3 << 2
	if asn != 0 {
		goto KJ
	}
KK:
	a03 = *(*int32)(unsafe.Add(a, uint32(kq)))
	P4 = a03
	goto KH
KJ:
	a02 = *(*int32)(unsafe.Add(a, uint32(kp)))
	base.MemoryCopy(m, P2, a02, asn)
	goto KK
kA:
	*(*int32)(unsafe.Add(a, uint32(yY))) = asq
	asz = yY
	goto kK
kB:
	asw = asv
	goto kC
kD:
	oC = 1073741823
	goto kE
kF:
	y1 = 0
	goto c0
kG:
	m.StepsLeft = b - 1
	a07 = Fn2612(m, yZ, oD)
	a = m.M
	b = m.StepsLeft
	P9 = a07
	goto kH
kI:
	base.MemoryCopy(m, asy, asx, Qb)
	goto kJ
kL:
	Qd = asB
KL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	asC = *(*int32)(unsafe.Add(a, uint32(Qd)))
	if asC != 0 {
		Qd = asC
		goto KL
	}
	Qg = Qd
	goto kN
jW:
	oG = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+128)) = uint8(oG)
	*(*uint8)(unsafe.Add(a, uint32(g)+76)) = uint8(oG)
	*(*int64)(unsafe.Add(a, uint32(g)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+132)) = 52
	*(*uint8)(unsafe.Add(a, uint32(g)+148)) = uint8(oG)
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+168)) = oG
	*(*uint8)(unsafe.Add(a, uint32(g)+156)) = uint8(oG)
	*(*int32)(unsafe.Add(a, uint32(g)+172)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+152)) = af + 184
	asD = *(*int32)(unsafe.Add(a, uint32(af)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = asD + 7456
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = g + 72
	oH = *(*int32)(unsafe.Add(a, uint32(af)+88))
	if oH != 0 {
		goto KM
	}
KN:
	Qi = 1
hW:
	a1d = *(*int32)(unsafe.Add(a, uint32(af+Qi<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(g)+164)) = a1d
	pp = 0
	*(*int64)(unsafe.Add(a, uint32(g)+1183)) = pp
	*(*int64)(unsafe.Add(a, uint32(g)+1176)) = pp
	*(*int64)(unsafe.Add(a, uint32(g)+1168)) = pp
	a1e = 255
	*(*uint8)(unsafe.Add(a, uint32(g)+1197)) = uint8(a1e)
	Qj = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+1195)) = uint16(Qj)
	*(*int32)(unsafe.Add(a, uint32(g)+1191)) = 16777217
	a1f = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	*(*int64)(unsafe.Add(a, uint32(g)+1205)) = pp
	*(*int64)(unsafe.Add(a, uint32(g)+1200)) = pp
	*(*uint16)(unsafe.Add(a, uint32(g)+1228)) = uint16(Qj)
	*(*int32)(unsafe.Add(a, uint32(g)+1224)) = Qj
	*(*int64)(unsafe.Add(a, uint32(g)+1216)) = 4294967297
	a1g = int32(*(*uint8)(unsafe.Add(a, uint32(af)+118)))
	*(*uint8)(unsafe.Add(a, uint32(g)+1197)) = uint8(a1g)
	a1h = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if a1h == 1 {
		goto KO
	}
KP:
	if oH != 0 {
		goto KQ
	}
KR:
	a1l = int32(*(*uint8)(unsafe.Add(a, uint32(af)+117)))
	if a1l&1 != 0 {
		goto KS
	}
KT:
	am = g + 1424
	oI = g + 72
	ks = g + 1168
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = gP
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ks
	*(*int32)(unsafe.Add(a, uint32(am))) = oI
	a1n = *(*int32)(unsafe.Add(a, uint32(ks)))
	aBk = 4294967295
	*(*int64)(unsafe.Add(a, uint32(am)+56)) = aBk
	*(*int64)(unsafe.Add(a, uint32(am)+48)) = aBk
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = gP
	h6 = 0
	*(*int64)(unsafe.Add(a, uint32(am)+32)) = h6
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = 27
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = oI
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = a1n
	a1o = *(*int32)(unsafe.Add(a, uint32(ks)+56))
	a1p = *(*int32)(unsafe.Add(a, uint32(ks)+48))
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = oI
	*(*int32)(unsafe.Add(a, uint32(am)+596)) = gP
	*(*int32)(unsafe.Add(a, uint32(am)+592)) = a1p
	*(*int32)(unsafe.Add(a, uint32(am)+68)) = g + 1504
	*(*int32)(unsafe.Add(a, uint32(am)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(am)+80)) = a1o
	*(*int64)(unsafe.Add(a, uint32(am)+728)) = h6
	*(*uint8)(unsafe.Add(a, uint32(am)+696)) = uint8(gP)
	*(*uint8)(unsafe.Add(a, uint32(am)+664)) = uint8(gP)
	*(*uint8)(unsafe.Add(a, uint32(am)+632)) = uint8(gP)
	*(*uint8)(unsafe.Add(a, uint32(am)+600)) = uint8(gP)
	*(*int64)(unsafe.Add(a, uint32(am)+72)) = 549755813890
	*(*int64)(unsafe.Add(a, uint32(am)+700)) = h6
	*(*int64)(unsafe.Add(a, uint32(am)+668)) = h6
	*(*int64)(unsafe.Add(a, uint32(am)+636)) = h6
	*(*int64)(unsafe.Add(a, uint32(am)+604)) = h6
	a1q = *(*int32)(unsafe.Add(a, uint32(ks)+48))
	*(*int32)(unsafe.Add(a, uint32(am)+736)) = a1q
	*(*int64)(unsafe.Add(a, uint32(am)+752)) = h6
	*(*int64)(unsafe.Add(a, uint32(am)+744)) = -4294967296
	a1r = int32(*(*uint8)(unsafe.Add(a, uint32(am)+740)))
	a1s = a1r & 224
	*(*uint8)(unsafe.Add(a, uint32(am)+740)) = uint8(a1s)
	a1t = int32(*(*uint8)(unsafe.Add(a, uint32(ks)+12)))
	*(*uint8)(unsafe.Add(a, uint32(am)+760)) = uint8(a1t)
	base.MemoryFill(m, g+2185, gP, int32(126))
	y5 = 1
	*(*uint8)(unsafe.Add(a, uint32(am)+777)) = uint8(y5)
	*(*uint8)(unsafe.Add(a, uint32(am)+766)) = uint8(y5)
	a1u = 257
	*(*uint16)(unsafe.Add(a, uint32(am)+763)) = uint16(a1u)
	*(*uint8)(unsafe.Add(a, uint32(am)+775)) = uint8(y5)
	*(*uint8)(unsafe.Add(a, uint32(am)+773)) = uint8(y5)
	*(*int64)(unsafe.Add(a, uint32(g)+1328)) = 137438953472
	aBl = 0
	*(*int64)(unsafe.Add(a, uint32(g)+1412)) = aBl
	*(*int64)(unsafe.Add(a, uint32(g)+1400)) = aBl
	asG = g + 1336
	*(*int32)(unsafe.Add(a, uint32(g)+1324)) = asG
	*(*int32)(unsafe.Add(a, uint32(g)+1312)) = 25393424
	a1v = *(*int32)(unsafe.Add(a, uint32(g)+1224))
	*(*int32)(unsafe.Add(a, uint32(g)+1408)) = a1v
	kt = *(*int32)(unsafe.Add(a, uint32(g)+1308))
	asH = kt + 8
	*(*int32)(unsafe.Add(a, uint32(g)+1320)) = oI
	*(*int32)(unsafe.Add(a, uint32(g)+1316)) = oI
	asI = *(*int32)(unsafe.Add(a, uint32(kt)))
	asJ = asI & 64
	if asI&1024 != 0 {
		goto KU
	}
	Af = 0
	*(*int64)(unsafe.Add(a, uint32(g)+3184)) = Af
	*(*int64)(unsafe.Add(a, uint32(g)+3200)) = Af
	a1y = *(*int32)(unsafe.Add(a, uint32(kt)+4))
	a1z = *(*int32)(unsafe.Add(a, uint32(kt)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = Af
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = Af
	if asJ != 0 {
		goto KV
	}
	asL = a1z
KW:
	m.StepsLeft = b - 1
	Fn3874(m, am, g+48, g+40, g+1236, asL, a1y)
	a = m.M
	b = m.StepsLeft
KX:
	asM = *(*int32)(unsafe.Add(a, uint32(g)+1324))
	if asG != asM {
		goto KY
	}
KZ:
	asN = *(*int32)(unsafe.Add(a, uint32(g)+2180))
	*(*int32)(unsafe.Add(a, uint32(g)+2180)) = 0
	if asN != 0 {
		goto K0
	}
K1:
	asO = *(*int32)(unsafe.Add(a, uint32(g)+2176))
	*(*int32)(unsafe.Add(a, uint32(g)+2176)) = 0
	if asO != 0 {
		goto K2
	}
K3:
	asP = *(*int32)(unsafe.Add(a, uint32(g)+1492))
	if asP != g+1504 {
		goto K4
	}
K5:
	y6 = *(*int32)(unsafe.Add(a, uint32(g)+1456))
	if y6 != 0 {
		goto K6
	}
K7:
	asU = *(*int32)(unsafe.Add(a, uint32(g)+176))
	if asU != 0 {
		goto K8
	}
K9:
	ku = g + 72
	a1D = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+84)))
	if a1D != 1 {
		goto hX
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ku)+80))
	if fN == 0 {
		goto hX
	}
	m.StepsLeft = b - 1
	Fn3108(m, fN+560)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3108(m, fN+280)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3109(m, fN)
	a = m.M
	b = m.StepsLeft
	asV = *(*int32)(unsafe.Add(a, uint32(fN)+140))
	if asV != fN+152 {
		goto La
	}
Lb:
	asW = *(*int32)(unsafe.Add(a, uint32(fN)))
	if asW != fN+12 {
		goto Lc
	}
Ld:
	m.StepsLeft = b - 1
	Fn1062(m, fN)
	a = m.M
	b = m.StepsLeft
hX:
	Qm = *(*int32)(unsafe.Add(a, uint32(ku)+60))
	asX = *(*int32)(unsafe.Add(a, uint32(ku)+64))
	if asX != 0 {
		goto Le
	}
	Qo = Qm
Lf:
	if Qo != 52 {
		goto Lg
	}
Lh:
	a1G = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+56)))
	if a1G != 0 {
		goto Li
	}
Lj:
	dD = g
	k3 = 0
	fX = eJ
	k4 = eK
	k5 = eL
	h5 = eM
	goto K
KM:
	asE = 2
	asF = *(*int32)(unsafe.Add(a, uint32(asD)+568))
	if asF == 0 {
		Qi = asE
		goto hW
	}
	a1c = *(*int32)(unsafe.Add(a, uint32(oH)+296))
	if a1c != asF {
		Qi = asE
		goto hW
	}
	goto KN
KO:
	a1i = 4
	*(*uint8)(unsafe.Add(a, uint32(g)+1186)) = uint8(a1i)
	goto KP
KQ:
	a1j = int32(*(*uint8)(unsafe.Add(a, uint32(oH)+48)))
	*(*uint8)(unsafe.Add(a, uint32(g)+1182)) = uint8(a1j)
	a1k = int32(*(*uint8)(unsafe.Add(a, uint32(oH)+66)))
	*(*uint8)(unsafe.Add(a, uint32(g)+1189)) = uint8(a1k)
	goto KR
KS:
	a1m = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1183)) = uint8(a1m)
	goto KT
KU:
	Ae = 0
	*(*int64)(unsafe.Add(a, uint32(g)+3184)) = Ae
	*(*int64)(unsafe.Add(a, uint32(g)+3200)) = Ae
	a1w = *(*int32)(unsafe.Add(a, uint32(kt)+4))
	a1x = *(*int32)(unsafe.Add(a, uint32(kt)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = Ae
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = Ae
	if asJ != 0 {
		goto Lk
	}
	asK = a1x
Ll:
	m.StepsLeft = b - 1
	Fn3877(m, am, g - -64, g+56, g+1236, asK, a1w)
	a = m.M
	b = m.StepsLeft
	goto KX
Lk:
	asK = asH
	goto Ll
KV:
	asL = asH
	goto KW
KY:
	m.StepsLeft = b - 1
	Fn1062(m, asM)
	a = m.M
	b = m.StepsLeft
	goto KZ
K0:
	m.StepsLeft = b - 1
	Fn1062(m, asN)
	a = m.M
	b = m.StepsLeft
	goto K1
K2:
	m.StepsLeft = b - 1
	Fn1062(m, asO)
	a = m.M
	b = m.StepsLeft
	goto K3
K4:
	m.StepsLeft = b - 1
	Fn1062(m, asP)
	a = m.M
	b = m.StepsLeft
	goto K5
K6:
	a1A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1448)))
	asQ = int32(1) << (uint(32-a1A) % 32)
	Qk = asQ<<2 + y6 + 8
	Ql = y6
	asR = asQ
Lm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1B = *(*int32)(unsafe.Add(a, uint32(Ql)))
	if uint32(a1B) < 2 {
		goto hY
	}
	asS = *(*int32)(unsafe.Add(a, uint32(Qk)))
	if asS == 5 {
		goto hY
	}
	m.StepsLeft = b - 1
	Fn1062(m, asS)
	a = m.M
	b = m.StepsLeft
hY:
	asT = asR - 1
	if asT != 0 {
		Qk = Qk + 20
		Ql = Ql + 4
		asR = asT
		goto Lm
	}
	m.StepsLeft = b - 1
	Fn1062(m, y6)
	a = m.M
	b = m.StepsLeft
	goto K7
K8:
	a1C = *(*int32)(unsafe.Add(a, uint32(g)+180))
	m.StepsLeft = b - 1
	Fn3111(m, g+72, asU, a1C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = 0
	goto K9
La:
	m.StepsLeft = b - 1
	Fn1062(m, asV)
	a = m.M
	b = m.StepsLeft
	goto Lb
Lc:
	m.StepsLeft = b - 1
	Fn1062(m, asW)
	a = m.M
	b = m.StepsLeft
	goto Ld
Le:
	Qn = Qm
Ln:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a1E = Fn3110(m, Qn)
	a = m.M
	b = m.StepsLeft
	asY = 52
	if uint32(a1E+asY) < uint32(Qm+asX*52) {
		Qn = Qn + asY
		goto Ln
	}
	a1F = *(*int32)(unsafe.Add(a, uint32(ku)+60))
	Qo = a1F
	goto Lf
Lg:
	m.StepsLeft = b - 1
	Fn1062(m, Qo)
	a = m.M
	b = m.StepsLeft
	goto Lh
Li:
	m.StepsLeft = b - 1
	a1H = Fn3110(m, g+76)
	a = m.M
	b = m.StepsLeft
	goto Lj
jX:
	as1 = 0
	Qp = *(*int32)(unsafe.Add(a, uint32(af)+84))
	a1L = int32(*(*uint8)(unsafe.Add(a, uint32(Qp)+1304)))
	a1M = 1
	*(*uint8)(unsafe.Add(a, uint32(Qp)+1304)) = uint8(a1M)
	m.StepsLeft = b - 1
	Fn1069(m, af, 135, as1)
	a = m.M
	b = m.StepsLeft
	as2 = *(*int32)(unsafe.Add(a, uint32(af)+1100))
	if base.B2i32(as2 < 2)|base.B2i32(as2 == 3) == as1 {
		goto Lo
	}
Lp:
	*(*uint8)(unsafe.Add(a, uint32(Qp)+1304)) = uint8(a1L)
	dD = g
	k3 = oE
	fX = eJ
	k4 = eK
	k5 = eL
	h5 = eM
	goto K
Lo:
	*(*int32)(unsafe.Add(a, uint32(af)+1100)) = 4
	goto Lp
jY:
	if gO&9 == 0 {
		goto Lq
	}
Lr:
	y9 = *(*int32)(unsafe.Add(a, uint32(g)+1252))
	if y9 != 0 {
		goto Ls
	}
	av9 = af
	Rz = cY
	awa = hX
	RA = g
	awb = gO
	awc = hY
	awd = eJ
	awe = eK
	awf = eL
	awg = eM
Lt:
	RB = *(*int32)(unsafe.Add(a, uint32(Rz)))
	a5c = *(*int32)(unsafe.Add(a, uint32(RA)+1264))
	*(*int32)(unsafe.Add(a, uint32(RB)+24)) = a5c + 1
	a5d = 2
	*(*uint8)(unsafe.Add(a, uint32(RB)+30)) = uint8(a5d)
	a5e = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(RB)+76)) = a5e
	dA = av9
	gW = Rz
	RC = awa
	ab = RA
	RD = awb
	kF = awc
	kG = awd
	kH = awe
	kI = awf
	kJ = awg
	goto jZ
Lq:
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = kr
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = 0
	a1P = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = g + 72
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = a1P
	a1Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1248)))
	if a1Q == 1 {
		goto Lu
	}
	as4 = *(*int32)(unsafe.Add(a, uint32(g)+1236))
	a1S = *(*int32)(unsafe.Add(a, uint32(as4)))
	a1T = *(*int32)(unsafe.Add(a, uint32(a1S)+96))
	m.StepsLeft = b - 1
	a1U = m.T0[a1T].(func(*base.Module, int32) int32)(m, as4)
	a = m.M
	b = m.StepsLeft
	if a1U == 0 {
		goto hZ
	}
	a1V = *(*int32)(unsafe.Add(a, uint32(g)+1264))
	if a1V != 0 {
		goto hZ
	}
	as5 = *(*int32)(unsafe.Add(a, uint32(g)+1236))
	a1W = *(*int32)(unsafe.Add(a, uint32(as5)))
	a1X = *(*int32)(unsafe.Add(a, uint32(a1W)+92))
	m.StepsLeft = b - 1
	as6 = m.T0[a1X].(func(*base.Module, int32) int32)(m, as5)
	a = m.M
	b = m.StepsLeft
	a1Y = *(*int32)(unsafe.Add(a, uint32(as6)+4))
	a1Z = *(*int32)(unsafe.Add(a, uint32(as6)+8))
	m.StepsLeft = b - 1
	Qq = Fn6721(m, af, a1Y, a1Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = Qq
	if Qq != 0 {
		eN = Qq
		goto h0
	}
	atW = oE
Lv:
	a2K = *(*int32)(unsafe.Add(a, uint32(g)+72))
	a2L = *(*int32)(unsafe.Add(a, uint32(g)+76))
	*(*int32)(unsafe.Add(a, uint32(a2K))) = a2L
	dD = g
	k3 = atW
	fX = eJ
	k4 = eK
	k5 = eL
	h5 = eM
	goto K
i:
	a2M = *(*int32)(unsafe.Add(a, uint32(g)+72))
	a2N = *(*int32)(unsafe.Add(a, uint32(g)+76))
	*(*int32)(unsafe.Add(a, uint32(a2M))) = a2N
	goto Lr
h0:
	dy = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	if uint32(dy) < 3 {
		goto j
	}
	as7 = 8
	if uint32(as7) <= uint32(dy) {
		goto Lw
	}
	dg = dy
Lx:
	a11 = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	as8 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if as8&64 != 0 {
		goto Ly
	}
	cZ = a11
Lz:
	if as8&1024 != 0 {
		goto LA
	}
	Qz = g + 1312
	base.MemoryFill(m, Qz, int32(0), int32(128))
	a2i = int32(*(*uint16)(unsafe.Add(a, uint32(cZ))))
	atx = a2i&127 + Qz
	QA = int32(*(*uint8)(unsafe.Add(a, uint32(atx))))
	if QA != 0 {
		goto LB
	}
	aty = 1
LC:
	*(*uint8)(unsafe.Add(a, uint32(atx))) = uint8(aty)
	atz = QA ^ 1
	a2j = int32(*(*uint16)(unsafe.Add(a, uint32(cZ)+2)))
	atA = a2j&127 + Qz
	a2k = int32(*(*uint8)(unsafe.Add(a, uint32(atA))))
	if a2k == 0 {
		goto LD
	}
	QB = atz
LE:
	a2l = int32(*(*uint16)(unsafe.Add(a, uint32(cZ)+4)))
	atD = g + 1312 + a2l&127
	a2m = int32(*(*uint8)(unsafe.Add(a, uint32(atD))))
	if a2m == 0 {
		goto LF
	}
	QC = QB
LG:
	if dy == 3 {
		goto i
	}
	a2n = int32(*(*uint16)(unsafe.Add(a, uint32(cZ)+6)))
	atG = g + 1312 + a2n&127
	a2o = int32(*(*uint8)(unsafe.Add(a, uint32(atG))))
	if a2o == 0 {
		goto LH
	}
	QD = QC
LI:
	if dy == 4 {
		goto i
	}
	a2p = int32(*(*uint16)(unsafe.Add(a, uint32(cZ)+8)))
	atJ = g + 1312 + a2p&127
	a2q = int32(*(*uint8)(unsafe.Add(a, uint32(atJ))))
	if a2q == 0 {
		goto LJ
	}
	QE = QD
LK:
	if dy == 5 {
		goto i
	}
	a2r = int32(*(*uint16)(unsafe.Add(a, uint32(cZ)+10)))
	atM = g + 1312 + a2r&127
	a2s = int32(*(*uint8)(unsafe.Add(a, uint32(atM))))
	if a2s == 0 {
		goto LL
	}
	QF = QE
LM:
	if dy == 6 {
		goto i
	}
	a2t = int32(*(*uint16)(unsafe.Add(a, uint32(cZ)+12)))
	atP = g + 1312 + a2t&127
	a2u = int32(*(*uint8)(unsafe.Add(a, uint32(atP))))
	if a2u == 0 {
		goto LN
	}
	atS = QF
LO:
	if dy == 7 {
		goto i
	}
	a2v = int32(*(*uint16)(unsafe.Add(a, uint32(cZ)+14)))
	atT = g + 1312 + a2v&127
	a2w = int32(*(*uint8)(unsafe.Add(a, uint32(atT))))
	if a2w != 0 {
		goto i
	}
	a2x = 1
	*(*uint8)(unsafe.Add(a, uint32(atT))) = uint8(a2x)
	atU = 3
	if uint32(atS*atU+atU) <= uint32(dg) {
		goto i
	}
j:
	atV = 1
	y7 = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*uint8)(unsafe.Add(a, uint32(y7)+30)) = uint8(atV)
	kv = *(*int32)(unsafe.Add(a, uint32(y7)+20))
	if kv == 0 {
		kw = eN
		goto ah
	}
	y8 = kv & -1048576
	a2y = *(*int32)(unsafe.Add(a, uint32(y8)))
	if a2y != 0 {
		kw = eN
		goto ah
	}
	QG = *(*int32)(unsafe.Add(a, uint32(y8)+32))
	a2z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(QG)+8))))
	if a2z == 0 {
		kw = eN
		goto ah
	}
	a2A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y8+int32(uint32(kv)>>6)&16380-192)))))
	if int32(uint32(a2A)>>(uint(int32(uint32(kv)>>3))%32))&1 != 0 {
		kw = eN
		goto ah
	}
	a2B = int32(*(*uint8)(unsafe.Add(a, uint32(QG)+16)))
	if a2B == 1 {
		goto LP
	}
LQ:
	a2G = *(*int32)(unsafe.Add(a, uint32(QG)+4))
	a2H = int32(*(*uint8)(unsafe.Add(a, uint32(kv&-4096)+4)))
	a2I = *(*int32)(unsafe.Add(a, uint32(a2H<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, a2G, kv, a2I)
	a = m.M
	b = m.StepsLeft
	a2J = *(*int32)(unsafe.Add(a, uint32(g)+80))
	kw = a2J
ah:
	*(*int32)(unsafe.Add(a, uint32(y7)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(y7)+20)) = kw
	atW = atV
	goto Lv
h1:
	if Qr == 0 {
		goto i
	}
	eN = Qr
	goto h0
Lu:
	a1R = *(*int32)(unsafe.Add(a, uint32(cY)))
	as3 = *(*int32)(unsafe.Add(a, uint32(a1R)))
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = as3
	Qr = as3
	goto h1
hZ:
	a10 = *(*int32)(unsafe.Add(a, uint32(g)+80))
	Qr = a10
	goto h1
Lw:
	dg = as7
	goto Lx
Ly:
	cZ = eN + 8
	goto Lz
LA:
	Qs = g + 1312
	base.MemoryFill(m, Qs, int32(0), int32(128))
	a12 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	as9 = a12&127 + Qs
	Qt = int32(*(*uint8)(unsafe.Add(a, uint32(as9))))
	if Qt != 0 {
		goto LR
	}
	ata = 1
LS:
	*(*uint8)(unsafe.Add(a, uint32(as9))) = uint8(ata)
	atb = Qt ^ 1
	a13 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+1)))
	atc = a13&127 + Qs
	a14 = int32(*(*uint8)(unsafe.Add(a, uint32(atc))))
	if a14 == 0 {
		goto LT
	}
	Qu = atb
LU:
	a15 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+2)))
	atf = g + 1312 + a15&127
	a16 = int32(*(*uint8)(unsafe.Add(a, uint32(atf))))
	if a16 == 0 {
		goto LV
	}
	Qv = Qu
LW:
	if dy == 3 {
		goto i
	}
	a17 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+3)))
	ati = g + 1312 + a17&127
	a18 = int32(*(*uint8)(unsafe.Add(a, uint32(ati))))
	if a18 == 0 {
		goto LX
	}
	Qw = Qv
LY:
	if dy == 4 {
		goto i
	}
	a19 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+4)))
	atl = g + 1312 + a19&127
	a2a = int32(*(*uint8)(unsafe.Add(a, uint32(atl))))
	if a2a == 0 {
		goto LZ
	}
	Qx = Qw
L0:
	if dy == 5 {
		goto i
	}
	a2b = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+5)))
	ato = g + 1312 + a2b&127
	a2c = int32(*(*uint8)(unsafe.Add(a, uint32(ato))))
	if a2c == 0 {
		goto L1
	}
	Qy = Qx
L2:
	if dy == 6 {
		goto i
	}
	a2d = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+6)))
	atr = g + 1312 + a2d&127
	a2e = int32(*(*uint8)(unsafe.Add(a, uint32(atr))))
	if a2e == 0 {
		goto L3
	}
	atu = Qy
L4:
	if dy == 7 {
		goto i
	}
	a2f = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+7)))
	atv = g + 1312 + a2f&127
	a2g = int32(*(*uint8)(unsafe.Add(a, uint32(atv))))
	if a2g != 0 {
		goto i
	}
	a2h = 1
	*(*uint8)(unsafe.Add(a, uint32(atv))) = uint8(a2h)
	atw = 3
	if uint32(dg) < uint32(atu*atw+atw) {
		goto j
	}
	goto i
LR:
	ata = Qt
	goto LS
LT:
	atd = 1
	*(*uint8)(unsafe.Add(a, uint32(atc))) = uint8(atd)
	ate = atb + atd
	if uint32(dg) < uint32(ate*3) {
		goto j
	}
	Qu = ate
	goto LU
LV:
	atg = 1
	*(*uint8)(unsafe.Add(a, uint32(atf))) = uint8(atg)
	ath = Qu + atg
	if uint32(dg) < uint32(ath*3) {
		goto j
	}
	Qv = ath
	goto LW
LX:
	atj = 1
	*(*uint8)(unsafe.Add(a, uint32(ati))) = uint8(atj)
	atk = Qv + atj
	if uint32(dg) < uint32(atk*3) {
		goto j
	}
	Qw = atk
	goto LY
LZ:
	atm = 1
	*(*uint8)(unsafe.Add(a, uint32(atl))) = uint8(atm)
	atn = Qw + atm
	if uint32(dg) < uint32(atn*3) {
		goto j
	}
	Qx = atn
	goto L0
L1:
	atp = 1
	*(*uint8)(unsafe.Add(a, uint32(ato))) = uint8(atp)
	atq = Qx + atp
	if uint32(dg) < uint32(atq*3) {
		goto j
	}
	Qy = atq
	goto L2
L3:
	ats = 1
	*(*uint8)(unsafe.Add(a, uint32(atr))) = uint8(ats)
	att = Qy + ats
	if uint32(dg) < uint32(att*3) {
		goto j
	}
	atu = att
	goto L4
LB:
	aty = QA
	goto LC
LD:
	atB = 1
	*(*uint8)(unsafe.Add(a, uint32(atA))) = uint8(atB)
	atC = atz + atB
	if uint32(dg) < uint32(atC*3) {
		goto j
	}
	QB = atC
	goto LE
LF:
	atE = 1
	*(*uint8)(unsafe.Add(a, uint32(atD))) = uint8(atE)
	atF = QB + atE
	if uint32(dg) < uint32(atF*3) {
		goto j
	}
	QC = atF
	goto LG
LH:
	atH = 1
	*(*uint8)(unsafe.Add(a, uint32(atG))) = uint8(atH)
	atI = QC + atH
	if uint32(dg) < uint32(atI*3) {
		goto j
	}
	QD = atI
	goto LI
LJ:
	atK = 1
	*(*uint8)(unsafe.Add(a, uint32(atJ))) = uint8(atK)
	atL = QD + atK
	if uint32(dg) < uint32(atL*3) {
		goto j
	}
	QE = atL
	goto LK
LL:
	atN = 1
	*(*uint8)(unsafe.Add(a, uint32(atM))) = uint8(atN)
	atO = QE + atN
	if uint32(dg) < uint32(atO*3) {
		goto j
	}
	QF = atO
	goto LM
LN:
	atQ = 1
	*(*uint8)(unsafe.Add(a, uint32(atP))) = uint8(atQ)
	atR = QF + atQ
	if uint32(dg) < uint32(atR*3) {
		goto j
	}
	atS = atR
	goto LO
LP:
	a2C = *(*int32)(unsafe.Add(a, uint32(y8)+4))
	a2D = *(*int32)(unsafe.Add(a, uint32(a2C)+68))
	a2E = m.G1
	a2F = *(*int32)(unsafe.Add(a, uint32(a2E+172)))
	if a2D != a2F {
		kw = eN
		goto ah
	}
	goto LQ
Ls:
	atX = *(*int32)(unsafe.Add(a, uint32(y9)))
	atY = *(*int32)(unsafe.Add(a, uint32(y9)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = 0
	atZ = af | 1
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = atZ
	*(*int64)(unsafe.Add(a, uint32(g)+76)) = 20
	at0 = atY - atX
	hZ = at0 >> 2
	if atX == atY {
		goto L5
	}
	m.StepsLeft = b - 1
	a2O = Fn3879(m, g+72, hZ)
	a = m.M
	b = m.StepsLeft
	if a2O == 0 {
		goto cC
	}
	at1 = 0
	kx = at1
	QH = at1
	at2 = hZ
	za = oF
L6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2P = *(*int32)(unsafe.Add(a, uint32(y9)))
	QI = *(*int32)(unsafe.Add(a, uint32(a2P+QH)))
	zb = *(*int32)(unsafe.Add(a, uint32(QI)+20))
	if kx == 0 {
		goto h2
	}
	a2Q = *(*int32)(unsafe.Add(a, uint32(zb)+4))
	at3 = *(*int32)(unsafe.Add(a, uint32(zb)))
	QJ = a2Q - at3
	a2R = *(*int32)(unsafe.Add(a, uint32(kx)+4))
	at4 = *(*int32)(unsafe.Add(a, uint32(kx)))
	if QJ != a2R-at4 {
		goto h2
	}
	QK = 0
	if QJ == QK {
		QO = QK
		goto h3
	}
	QL = at3
	QM = at4
	at5 = QJ
L7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at6 = int32(*(*uint8)(unsafe.Add(a, uint32(QL))))
	at7 = int32(*(*uint8)(unsafe.Add(a, uint32(QM))))
	if at6 == at7 {
		goto L8
	}
	QO = at6 - at7
h3:
	if QO == 0 {
		goto L9
	}
h2:
	at9 = *(*int32)(unsafe.Add(a, uint32(g)+80))
	a2S = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if at9 == a2S {
		goto Ma
	}
	aua = at9
Mb:
	zc = aua + 1
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = zc
	if zc == 0 {
		goto k
	}
	aub = *(*int32)(unsafe.Add(a, uint32(g)+76))
	auc = 20
	ky = aub + zc*auc
	*(*int32)(unsafe.Add(a, uint32(ky-4))) = 0
	*(*int32)(unsafe.Add(a, uint32(ky-16))) = atZ
	*(*int32)(unsafe.Add(a, uint32(ky-auc))) = zb
	*(*int64)(unsafe.Add(a, uint32(ky-12))) = 4
	a2V = *(*int32)(unsafe.Add(a, uint32(QI)+8))
	QR = ky
	auf = a2V
	aug = zb
	QS = ky - 8
	auh = zc
	aui = za + 1
	auj = aub
Mc:
	auk = 1
	aul = 3
	m.StepsLeft = b - 1
	a2X = Fn11042(m, QR-16, auk, 2, aul, aul, 268435455, 4, auk)
	a = m.M
	b = m.StepsLeft
	if a2X == 0 {
		goto cC
	}
	a2Y = *(*int32)(unsafe.Add(a, uint32(QS)))
	aum = QR
	aun = auf
	auo = aug
	aup = QS
	auq = a2Y
	zf = auh
	QT = aui
	zg = auj
Md:
	QU = auq + 1
	*(*int32)(unsafe.Add(a, uint32(aup))) = QU
	if QU == 0 {
		goto k
	}
	a2Z = *(*int32)(unsafe.Add(a, uint32(aum-12)))
	aur = 4
	*(*int32)(unsafe.Add(a, uint32(a2Z+QU<<2-aur))) = aun
	aus = at2 - 1
	if aus != 0 {
		kx = auo
		QH = QH + aur
		at2 = aus
		za = QT
		goto L6
	}
	aut = 1
	m.StepsLeft = b - 1
	Fn3880(m, zg, zg+zf*20, base.I32_clz(zf)<<(uint(aut)%32)^62, aut)
	a = m.M
	b = m.StepsLeft
	oJ = zf
	gQ = QT
	QV = zg
Me:
	auu = 0
	*(*int32)(unsafe.Add(a, uint32(g)+1324)) = auu
	a20 = 45
	*(*uint8)(unsafe.Add(a, uint32(g)+1320)) = uint8(a20)
	*(*int64)(unsafe.Add(a, uint32(g)+1312)) = 1
	QW = g + 1312
	a21 = m.G0
	fO = a21 - 16
	m.G0 = fO
	QX = *(*int32)(unsafe.Add(a, _consts[12]))
	if QX == auu {
		goto h4
	}
	a22 = *(*int32)(unsafe.Add(a, uint32(af)+88))
	a23 = *(*int32)(unsafe.Add(a, uint32(a22)+72))
	a24 = *(*int32)(unsafe.Add(a, uint32(a23+56)))
	a25 = *(*int32)(unsafe.Add(a, uint32(a24)+12))
	if QX != a25 {
		goto h4
	}
	m.StepsLeft = b - 1
	a26 = Fn5435(m, af, QW)
	a = m.M
	b = m.StepsLeft
	QY = a26
Mf:
	m.G0 = fO + 16
	*(*int32)(unsafe.Add(a, uint32(g)+3200)) = af + 12
	*(*int32)(unsafe.Add(a, uint32(g)+3208)) = QY
	a3d = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = g + 3200
	*(*int32)(unsafe.Add(a, uint32(g)+3204)) = a3d
	if QY == 0 {
		zo = dx
		goto cD
	}
	m.StepsLeft = b - 1
	dz = Fn1061(m, at0)
	a = m.M
	b = m.StepsLeft
	if dz == 0 {
		goto Mg
	}
	a3e = base.B2i32(hZ == gQ)
	if hZ == gQ {
		eO = 0
		goto h5
	}
	m.StepsLeft = b - 1
	auE = Fn1061(m, gQ<<2)
	a = m.M
	b = m.StepsLeft
	if auE != 0 {
		eO = auE
		goto h5
	}
	m.StepsLeft = b - 1
	Fn6684(m, af)
	a = m.M
	b = m.StepsLeft
	avX = dz
	avY = dx
Mh:
	m.StepsLeft = b - 1
	Fn1062(m, avX)
	a = m.M
	b = m.StepsLeft
	zo = avY
cD:
	a48 = *(*int32)(unsafe.Add(a, uint32(g)+3200))
	a49 = *(*int32)(unsafe.Add(a, uint32(g)+3204))
	*(*int32)(unsafe.Add(a, uint32(a48))) = a49
	avZ = af
	av0 = cY
	av1 = hX
	oQ = g
	av2 = gO
	av3 = hY
	Ru = eJ
	Rv = eK
	Rw = eL
	Rx = eM
	av4 = zo
Mi:
	zq = *(*int32)(unsafe.Add(a, uint32(oQ)+76))
	av5 = *(*int32)(unsafe.Add(a, uint32(oQ)+80))
	if av5 != 0 {
		goto Mj
	}
Mk:
	if zq != 20 {
		goto Ml
	}
Mm:
	av8 = 0
	if av4 == av8 {
		dD = oQ
		k3 = av8
		fX = Ru
		k4 = Rv
		k5 = Rw
		h5 = Rx
		goto K
	}
	av9 = avZ
	Rz = av0
	awa = av1
	RA = oQ
	awb = av2
	awc = av3
	awd = Ru
	awe = Rv
	awf = Rw
	awg = Rx
	goto Lt
cC:
	m.StepsLeft = b - 1
	Fn6684(m, af)
	a = m.M
	b = m.StepsLeft
	avZ = af
	av0 = cY
	av1 = hX
	oQ = g
	av2 = gO
	av3 = hY
	Ru = eJ
	Rv = eK
	Rw = eL
	Rx = eM
	av4 = dx
	goto Mi
L5:
	oJ = y4
	gQ = oF
	QV = 20
	goto Me
L9:
	zd = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if zd == 0 {
		goto k
	}
	aud = *(*int32)(unsafe.Add(a, uint32(QI)+8))
	QP = *(*int32)(unsafe.Add(a, uint32(g)+76))
	ze = QP + zd*20
	a2W = *(*int32)(unsafe.Add(a, uint32(ze-4)))
	QQ = ze - 8
	aue = *(*int32)(unsafe.Add(a, uint32(QQ)))
	if a2W != aue {
		aum = ze
		aun = aud
		auo = kx
		aup = QQ
		auq = aue
		zf = zd
		QT = za
		zg = QP
		goto Md
	}
	QR = ze
	auf = aud
	aug = kx
	QS = QQ
	auh = zd
	aui = za
	auj = QP
	goto Mc
L8:
	QN = 1
	at8 = at5 - QN
	if at8 != 0 {
		QL = QL + QN
		QM = QM + QN
		at5 = at8
		goto L7
	}
	QO = QK
	goto h3
Ma:
	m.StepsLeft = b - 1
	a2T = Fn3879(m, g+72, 1)
	a = m.M
	b = m.StepsLeft
	if a2T == 0 {
		goto cC
	}
	a2U = *(*int32)(unsafe.Add(a, uint32(g)+80))
	aua = a2U
	goto Mb
Mn:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
h4:
	auv = int32(*(*uint8)(unsafe.Add(a, uint32(QW)+8)))
	if auv == 45 {
		goto Mo
	}
	oK = auv
Mp:
	if base.B2i32(28 <= uint32(oK))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(oK)%32))&1 == 0) != 0 {
		goto Mn
	}
	auw = 0
	a27 = *(*int32)(unsafe.Add(a, uint32(af)+88))
	a28 = *(*int32)(unsafe.Add(a, uint32(oK<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	aux = Fn5881(m, af, 25377512, a27, QX, a28, auw)
	a = m.M
	b = m.StepsLeft
	auy = af + 20
	*(*int32)(unsafe.Add(a, uint32(fO)+4)) = auy
	*(*int32)(unsafe.Add(a, uint32(fO)+12)) = aux
	auz = *(*int32)(unsafe.Add(a, uint32(af)+20))
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = fO + 4
	*(*int32)(unsafe.Add(a, uint32(fO)+8)) = auz
	if aux != 0 {
		goto Mq
	}
	auB = auw
	auC = auz
	auD = auy
Mr:
	*(*int32)(unsafe.Add(a, uint32(auD))) = auC
	QY = auB
	goto Mf
Mo:
	oK = 2
	goto Mp
Mq:
	a29 = *(*int32)(unsafe.Add(a, uint32(QW)))
	auA = 0
	m.StepsLeft = b - 1
	a3a = Fn1633(m, af, oK, base.B2i32(a29 != auA), fO+12, auA)
	a = m.M
	b = m.StepsLeft
	a3b = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	a3c = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	auB = a3a
	auC = a3c
	auD = a3b
	goto Mr
h6:
	a5a = m.G0
	zp = a5a - 16
	m.G0 = zp
	*(*int32)(unsafe.Add(a, uint32(zp)+4)) = oJ
	*(*int32)(unsafe.Add(a, uint32(zp))) = oJ
	m.StepsLeft = b - 1
	a5b = Fn10873(m, 8584077, zp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = a5b
	base.Wasm_trap_unreachable()
	for {
	}
Mg:
	m.StepsLeft = b - 1
	Fn6684(m, af)
	a = m.M
	b = m.StepsLeft
	zo = dx
	goto cD
h5:
	oL = g + 3208
	*(*int32)(unsafe.Add(a, uint32(g)+3192)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+3184)) = af + 48
	a3f = *(*int32)(unsafe.Add(a, uint32(af)+48))
	*(*int32)(unsafe.Add(a, uint32(af)+48)) = g + 3184
	*(*int32)(unsafe.Add(a, uint32(g)+3188)) = a3f
	*(*int32)(unsafe.Add(a, uint32(g)+1168)) = af + 52
	a3g = *(*int32)(unsafe.Add(a, uint32(af)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+1172)) = a3g
	a3h = *(*int32)(unsafe.Add(a, uint32(af)+112))
	bbi = int64(*(*uint32)(unsafe.Add(a, uint32(a3h)+uint32(_consts[14]))))
	*(*int32)(unsafe.Add(a, uint32(af)+52)) = g + 1168
	*(*int64)(unsafe.Add(a, uint32(g)+1176)) = bbi | -489626271744
	if gQ == 0 {
		goto h7
	}
	zh = g + 3192
	auF = af + 56
	if a3e == 0 {
		goto Ms
	}
	au2 = 0
	oN = au2
	zj = au2
Mt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if zj == oJ {
		goto h6
	}
	Q6 = QV + zj*20
	au3 = *(*int32)(unsafe.Add(a, uint32(Q6)))
	au4 = *(*int32)(unsafe.Add(a, uint32(au3)))
	a3v = *(*int32)(unsafe.Add(a, uint32(au3)+4))
	m.StepsLeft = b - 1
	au5 = Fn6721(m, af, au4, (a3v-au4)>>1)
	a = m.M
	b = m.StepsLeft
	if au5 == 0 {
		gT = eO
		gU = dz
		gV = dx
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g)+3192)) = au5
	*(*int32)(unsafe.Add(a, uint32(g)+3212)) = -1
	a3w = *(*int32)(unsafe.Add(a, uint32(af)+56))
	*(*int32)(unsafe.Add(a, uint32(af)+56)) = g + 1312 | 4
	bbk = *(*int64)(unsafe.Add(a, uint32(g)+1176))
	*(*int64)(unsafe.Add(a, uint32(g)+1344)) = bbk
	*(*int64)(unsafe.Add(a, uint32(g)+1332)) = 0
	a3x = 127
	*(*uint16)(unsafe.Add(a, uint32(g)+1328)) = uint16(a3x)
	*(*int32)(unsafe.Add(a, uint32(g)+1312)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(g)+1316)) = auF
	*(*int32)(unsafe.Add(a, uint32(g)+1320)) = a3w
	au6 = g + 3212
	m.StepsLeft = b - 1
	a3y = Fn7000(m, af, oL, zh, g+1328, au6)
	a = m.M
	b = m.StepsLeft
	a3z = *(*int32)(unsafe.Add(a, uint32(g)+1316))
	a3A = *(*int32)(unsafe.Add(a, uint32(g)+1320))
	*(*int32)(unsafe.Add(a, uint32(a3z))) = a3A
	if a3y == 0 {
		gT = eO
		gU = dz
		gV = dx
		goto aa
	}
	a3B = *(*int32)(unsafe.Add(a, uint32(g)+3212))
	if a3B != 0 {
		goto Mu
	}
	au7 = *(*int32)(unsafe.Add(a, uint32(Q6)+12))
	if au7 == 0 {
		Rc = oN
		goto h8
	}
	Q7 = *(*int32)(unsafe.Add(a, uint32(Q6)+8))
	au8 = au7 << 2
	Q8 = au8 - 4
	au9 = 12
	if Q8&au9 == au9 {
		goto Mv
	}
	ava = 2
	avb = (int32(uint32(Q8)>>(uint(ava)%32)) + 1) & 3
	Q9 = Q7
	avc = 0 - avb
	Ra = dz + oN<<(uint(ava)%32)
Mw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3D = *(*int32)(unsafe.Add(a, uint32(Q9)))
	*(*int32)(unsafe.Add(a, uint32(Ra))) = a3D
	avd = 4
	ave = Q9 + avd
	avf = avc + 1
	if avf != 0 {
		Q9 = ave
		avc = avf
		Ra = Ra + avd
		goto Mw
	}
	avg = ave
	zk = oN + avb
Mx:
	if uint32(Q8) < 12 {
		Rc = zk
		goto h8
	}
	kC = avg
	avh = zk
	kD = dz + zk<<2
My:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3E = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = a3E
	Rb = 4
	a3F = *(*int32)(unsafe.Add(a, uint32(kC+Rb)))
	*(*int32)(unsafe.Add(a, uint32(kD+Rb))) = a3F
	avi = 8
	a3G = *(*int32)(unsafe.Add(a, uint32(kC+avi)))
	*(*int32)(unsafe.Add(a, uint32(kD+avi))) = a3G
	avj = 12
	a3H = *(*int32)(unsafe.Add(a, uint32(kC+avj)))
	*(*int32)(unsafe.Add(a, uint32(kD+avj))) = a3H
	avk = 16
	avl = avh + Rb
	avm = kC + avk
	if avm != Q7+au8 {
		kC = avm
		avh = avl
		kD = kD + avk
		goto My
	}
	Rc = avl
h8:
	avn = zj + 1
	if avn != hZ {
		oN = Rc
		zj = avn
		goto Mt
	}
h7:
	a3I = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(a3I)+80)) = hZ
	a3J = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(a3J)+84)) = gQ
	a3K = *(*int32)(unsafe.Add(a, uint32(cY)))
	oO = a3K + 96
	a3L = m.G0
	kE = a3L - 16
	m.G0 = kE
	eP = *(*int32)(unsafe.Add(a, uint32(oO)))
	if eP == 0 {
		goto ai
	}
	zl = eP & -1048576
	a3M = *(*int32)(unsafe.Add(a, uint32(zl)))
	if a3M != 0 {
		goto ai
	}
	Rd = *(*int32)(unsafe.Add(a, uint32(zl)+32))
	a3N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Rd)+8))))
	if a3N == 0 {
		goto ai
	}
	a3O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(zl+int32(uint32(eP)>>6)&16380-192)))))
	if int32(uint32(a3O)>>(uint(int32(uint32(eP)>>3))%32))&1 != 0 {
		goto ai
	}
	a3P = int32(*(*uint8)(unsafe.Add(a, uint32(Rd)+16)))
	if a3P == 1 {
		goto Mz
	}
MA:
	a3U = *(*int32)(unsafe.Add(a, uint32(Rd)+4))
	a3V = int32(*(*uint8)(unsafe.Add(a, uint32(eP&-4096)+4)))
	a3W = *(*int32)(unsafe.Add(a, uint32(a3V<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, a3U, eP, a3W)
	a = m.M
	b = m.StepsLeft
ai:
	Re = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = Re
	if Re == 0 {
		goto h9
	}
	Rf = *(*int32)(unsafe.Add(a, uint32(Re&-1048576)))
	if Rf == 0 {
		goto h9
	}
	if eP != 0 {
		goto MB
	}
MC:
	*(*int32)(unsafe.Add(a, uint32(kE)+8)) = oO
	m.StepsLeft = b - 1
	Fn1422(m, Rf, Rf+128, kE+8, 20)
	a = m.M
	b = m.StepsLeft
ab:
	m.G0 = kE + 16
	a30 = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(a30)+88)) = dz
	a31 = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(a31)+92)) = eO
	avo = hZ << 2
	if avo == 0 {
		goto G
	}
	a32 = *(*int32)(unsafe.Add(a, uint32(cY)))
	fP = *(*int32)(unsafe.Add(a, uint32(a32&-1048576)+32))
	a33 = 48
	a34 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fP)+48))))
	a35 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(fP)+48)), base.Ui32(avo)))
	a36 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fP)+48))))
	avp = *(*int32)(unsafe.Add(a, uint32(fP)+60))
	if uint32(a36) < uint32(avp) {
		goto G
	}
	avq = *(*int32)(unsafe.Add(a, uint32(fP)))
	a37 = *(*int32)(unsafe.Add(a, uint32(avq)+968))
	if a37 != 0 {
		goto G
	}
	avr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fP)+48))))
	avs = *(*int32)(unsafe.Add(a, uint32(fP)+68))
	if avs == -1 {
		goto MD
	}
	Rg = avs
ME:
	if uint32(avr) < uint32(Rg) {
		goto G
	}
	fQ = avq + 832
	a38 = 5
	a39 = m.G1
	Rh = *(*int32)(unsafe.Add(a, uint32(a39+172)))
	a4a = *(*int32)(unsafe.Add(a, uint32(Rh)+112))
	a4b = *(*int32)(unsafe.Add(a, uint32(a4a)+968))
	if a4b != 0 {
		goto G
	}
	a4c = int32(*(*uint8)(unsafe.Add(a, uint32(fP)+16)))
	avt = 0
	*(*uint16)(unsafe.Add(a, uint32(fQ)+2349)) = uint16(avt)
	avu = 1
	*(*uint8)(unsafe.Add(a, uint32(fQ)+2348)) = uint8(avu)
	*(*uint8)(unsafe.Add(a, uint32(fQ)+2351)) = uint8(avt)
	*(*int64)(unsafe.Add(a, uint32(fQ)+2340)) = base.I64_extend_i32_u(avr) | base.I64_extend_i32_u(Rg)<<32
	if a4c == avu {
		goto MF
	}
	a4t = 1
	*(*uint8)(unsafe.Add(a, uint32(fP)+2316)) = uint8(a4t)
	a4u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fQ)+3196))))
	if a4u != 99 {
		goto G
	}
MG:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fQ)+3196)), uint32(a38))
	a4v = *(*int32)(unsafe.Add(a, uint32(fQ)))
	Rm = *(*int32)(unsafe.Add(a, uint32(a4v)+68))
	a4w = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(Rm)+1260)), base.Ui32(int32(2))))
	a4x = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Rm)+1276)), uint32(a4x))
	m.StepsLeft = b - 1
	Fn7353(m, Rm)
	a = m.M
	b = m.StepsLeft
G:
	if eO == 0 {
		goto w
	}
	avF = gQ << 2
	if avF == 0 {
		goto w
	}
	a4y = *(*int32)(unsafe.Add(a, uint32(cY)))
	fR = *(*int32)(unsafe.Add(a, uint32(a4y&-1048576)+32))
	a4z = 48
	a4A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fR)+48))))
	a4B = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(fR)+48)), base.Ui32(avF)))
	a4C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fR)+48))))
	avG = *(*int32)(unsafe.Add(a, uint32(fR)+60))
	if uint32(a4C) < uint32(avG) {
		goto w
	}
	avH = *(*int32)(unsafe.Add(a, uint32(fR)))
	a4D = *(*int32)(unsafe.Add(a, uint32(avH)+968))
	if a4D != 0 {
		goto w
	}
	avI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fR)+48))))
	avJ = *(*int32)(unsafe.Add(a, uint32(fR)+68))
	if avJ == -1 {
		goto MH
	}
	Rn = avJ
MI:
	if uint32(avI) < uint32(Rn) {
		goto w
	}
	fS = avH + 832
	a4E = 5
	a4F = m.G1
	Ro = *(*int32)(unsafe.Add(a, uint32(a4F+172)))
	a4G = *(*int32)(unsafe.Add(a, uint32(Ro)+112))
	a4H = *(*int32)(unsafe.Add(a, uint32(a4G)+968))
	if a4H != 0 {
		goto w
	}
	a4I = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+16)))
	avK = 0
	*(*uint16)(unsafe.Add(a, uint32(fS)+2349)) = uint16(avK)
	avL = 1
	*(*uint8)(unsafe.Add(a, uint32(fS)+2348)) = uint8(avL)
	*(*uint8)(unsafe.Add(a, uint32(fS)+2351)) = uint8(avK)
	*(*int64)(unsafe.Add(a, uint32(fS)+2340)) = base.I64_extend_i32_u(avI) | base.I64_extend_i32_u(Rn)<<32
	if a4I == avL {
		goto MJ
	}
	a4Z = 1
	*(*uint8)(unsafe.Add(a, uint32(fR)+2316)) = uint8(a4Z)
	a40 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fS)+3196))))
	if a40 != 99 {
		goto w
	}
MK:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fS)+3196)), uint32(a4E))
	a41 = *(*int32)(unsafe.Add(a, uint32(fS)))
	Rt = *(*int32)(unsafe.Add(a, uint32(a41)+68))
	a42 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(Rt)+1260)), base.Ui32(int32(2))))
	a43 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Rt)+1276)), uint32(a43))
	m.StepsLeft = b - 1
	Fn7353(m, Rt)
	a = m.M
	b = m.StepsLeft
w:
	avW = 0
	gT = avW
	gU = avW
	gV = 1
aa:
	a44 = *(*int32)(unsafe.Add(a, uint32(g)+1168))
	a45 = *(*int32)(unsafe.Add(a, uint32(g)+1172))
	*(*int32)(unsafe.Add(a, uint32(a44))) = a45
	a46 = *(*int32)(unsafe.Add(a, uint32(g)+3184))
	a47 = *(*int32)(unsafe.Add(a, uint32(g)+3188))
	*(*int32)(unsafe.Add(a, uint32(a46))) = a47
	if gT != 0 {
		goto ML
	}
MM:
	if gU == 0 {
		zo = gV
		goto cD
	}
	avX = gU
	avY = gV
	goto Mh
Ms:
	auG = 0
	kz = auG
	oM = auG
MN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if oM == oJ {
		goto h6
	}
	QZ = QV + oM*20
	auH = *(*int32)(unsafe.Add(a, uint32(QZ)))
	auI = *(*int32)(unsafe.Add(a, uint32(auH)))
	a3i = *(*int32)(unsafe.Add(a, uint32(auH)+4))
	m.StepsLeft = b - 1
	auJ = Fn6721(m, af, auI, (a3i-auI)>>1)
	a = m.M
	b = m.StepsLeft
	if auJ == 0 {
		gT = eO
		gU = dz
		gV = dx
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g)+3192)) = auJ
	*(*int32)(unsafe.Add(a, uint32(g)+3212)) = -1
	a3j = *(*int32)(unsafe.Add(a, uint32(af)+56))
	*(*int32)(unsafe.Add(a, uint32(af)+56)) = g + 1312 | 4
	bbj = *(*int64)(unsafe.Add(a, uint32(g)+1176))
	*(*int64)(unsafe.Add(a, uint32(g)+1344)) = bbj
	*(*int64)(unsafe.Add(a, uint32(g)+1332)) = 0
	a3k = 127
	*(*uint16)(unsafe.Add(a, uint32(g)+1328)) = uint16(a3k)
	*(*int32)(unsafe.Add(a, uint32(g)+1312)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(g)+1316)) = auF
	*(*int32)(unsafe.Add(a, uint32(g)+1320)) = a3j
	auK = g + 3212
	m.StepsLeft = b - 1
	a3l = Fn7000(m, af, oL, zh, g+1328, auK)
	a = m.M
	b = m.StepsLeft
	a3m = *(*int32)(unsafe.Add(a, uint32(g)+1316))
	a3n = *(*int32)(unsafe.Add(a, uint32(g)+1320))
	*(*int32)(unsafe.Add(a, uint32(a3m))) = a3n
	if a3l == 0 {
		gT = eO
		gU = dz
		gV = dx
		goto aa
	}
	a3o = *(*int32)(unsafe.Add(a, uint32(g)+3212))
	if a3o != 0 {
		goto MO
	}
	*(*int32)(unsafe.Add(a, uint32(eO+oM<<2))) = kz
	auL = *(*int32)(unsafe.Add(a, uint32(QZ)+12))
	if auL == 0 {
		Q5 = kz
		goto ia
	}
	Q0 = *(*int32)(unsafe.Add(a, uint32(QZ)+8))
	auM = auL << 2
	Q1 = auM - 4
	auN = 12
	if Q1&auN == auN {
		goto MP
	}
	auO = 2
	auP = (int32(uint32(Q1)>>(uint(auO)%32)) + 1) & 3
	Q2 = Q0
	auQ = 0 - auP
	Q3 = dz + kz<<(uint(auO)%32)
MQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3q = *(*int32)(unsafe.Add(a, uint32(Q2)))
	*(*int32)(unsafe.Add(a, uint32(Q3))) = a3q
	auR = 4
	auS = Q2 + auR
	auT = auQ + 1
	if auT != 0 {
		Q2 = auS
		auQ = auT
		Q3 = Q3 + auR
		goto MQ
	}
	auU = auS
	zi = kz + auP
MR:
	if uint32(Q1) < 12 {
		Q5 = zi
		goto ia
	}
	kA = auU
	auV = zi
	kB = dz + zi<<2
MS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3r = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = a3r
	Q4 = 4
	a3s = *(*int32)(unsafe.Add(a, uint32(kA+Q4)))
	*(*int32)(unsafe.Add(a, uint32(kB+Q4))) = a3s
	auW = 8
	a3t = *(*int32)(unsafe.Add(a, uint32(kA+auW)))
	*(*int32)(unsafe.Add(a, uint32(kB+auW))) = a3t
	auX = 12
	a3u = *(*int32)(unsafe.Add(a, uint32(kA+auX)))
	*(*int32)(unsafe.Add(a, uint32(kB+auX))) = a3u
	auY = 16
	auZ = auV + Q4
	au0 = kA + auY
	if au0 != Q0+auM {
		kA = au0
		auV = auZ
		kB = kB + auY
		goto MS
	}
	Q5 = auZ
ia:
	au1 = oM + 1
	if au1 != gQ {
		kz = Q5
		oM = au1
		goto MN
	}
	goto h7
MO:
	m.StepsLeft = b - 1
	a3p = Fn1070(m, auK, af, oL, zh)
	a = m.M
	b = m.StepsLeft
	gT = eO
	gU = dz
	gV = dx
	goto aa
MP:
	auU = Q0
	zi = kz
	goto MR
Mu:
	m.StepsLeft = b - 1
	a3C = Fn1070(m, au6, af, oL, zh)
	a = m.M
	b = m.StepsLeft
	gT = eO
	gU = dz
	gV = dx
	goto aa
Mv:
	avg = Q7
	zk = oN
	goto Mx
Mz:
	a3Q = *(*int32)(unsafe.Add(a, uint32(zl)+4))
	a3R = *(*int32)(unsafe.Add(a, uint32(a3Q)+68))
	a3S = m.G1
	a3T = *(*int32)(unsafe.Add(a, uint32(a3S+172)))
	if a3R != a3T {
		goto ai
	}
	goto MA
h9:
	if eP == 0 {
		goto ab
	}
	oP = *(*int32)(unsafe.Add(a, uint32(eP&-1048576)))
	if oP == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(kE)+12)) = oO
	a3Y = int32(*(*uint8)(unsafe.Add(a, uint32(oP)+273)))
	if a3Y != 1 {
		goto ab
	}
	a3Z = *(*int32)(unsafe.Add(a, uint32(oP)+156))
	if oO == a3Z {
		goto MT
	}
	m.StepsLeft = b - 1
	Fn1413(m, oP+128, kE+12)
	a = m.M
	b = m.StepsLeft
	goto ab
MB:
	a3X = *(*int32)(unsafe.Add(a, uint32(eP&-1048576)))
	if a3X != 0 {
		goto ab
	}
	goto MC
MT:
	*(*int32)(unsafe.Add(a, uint32(oP)+156)) = 0
	goto ab
MD:
	Rg = avp
	goto ME
MF:
	a4d = *(*int32)(unsafe.Add(a, uint32(fQ)))
	Ri = *(*int32)(unsafe.Add(a, uint32(a4d)+68))
	if Ri != Rh {
		goto ib
	}
	a4e = *(*int32)(unsafe.Add(a, uint32(Rh)+112))
	a4f = *(*int32)(unsafe.Add(a, uint32(a4e)+968))
	if a4f&-2 == 2 {
		goto ib
	}
	a4g = *(*int32)(unsafe.Add(a, uint32(Ri)+112))
	avv = 1
	*(*uint8)(unsafe.Add(a, uint32(a4g)+3668)) = uint8(avv)
	zm = *(*int32)(unsafe.Add(a, uint32(Ri)+112))
	a4h = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(zm)+4020)), base.Ui32(avv)))
	avw = *(*int32)(unsafe.Add(a, uint32(zm)+944))
	if avw == 0 {
		goto ic
	}
	Rj = *(*int32)(unsafe.Add(a, uint32(zm)+940))
	avx = avw << 2
	Rk = avx - 4
	avy = 28
	if Rk&avy != avy {
		goto MU
	}
	avD = Rj
MV:
	if uint32(Rk) < 28 {
		goto ic
	}
	eQ = avD
MW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4j = *(*int32)(unsafe.Add(a, uint32(eQ)))
	gR = 1
	*(*uint8)(unsafe.Add(a, uint32(a4j)+2316)) = uint8(gR)
	a4k = *(*int32)(unsafe.Add(a, uint32(eQ+4)))
	*(*uint8)(unsafe.Add(a, uint32(a4k)+2316)) = uint8(gR)
	a4l = *(*int32)(unsafe.Add(a, uint32(eQ+8)))
	*(*uint8)(unsafe.Add(a, uint32(a4l)+2316)) = uint8(gR)
	a4m = *(*int32)(unsafe.Add(a, uint32(eQ+12)))
	*(*uint8)(unsafe.Add(a, uint32(a4m)+2316)) = uint8(gR)
	a4n = *(*int32)(unsafe.Add(a, uint32(eQ+16)))
	*(*uint8)(unsafe.Add(a, uint32(a4n)+2316)) = uint8(gR)
	a4o = *(*int32)(unsafe.Add(a, uint32(eQ+20)))
	*(*uint8)(unsafe.Add(a, uint32(a4o)+2316)) = uint8(gR)
	a4p = *(*int32)(unsafe.Add(a, uint32(eQ+24)))
	*(*uint8)(unsafe.Add(a, uint32(a4p)+2316)) = uint8(gR)
	a4q = *(*int32)(unsafe.Add(a, uint32(eQ+28)))
	*(*uint8)(unsafe.Add(a, uint32(a4q)+2316)) = uint8(gR)
	avE = eQ + 32
	if avE != Rj+avx {
		eQ = avE
		goto MW
	}
ic:
	a4r = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(zm)+4020)), base.Ui32(int32(1))))
	a4s = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fQ)+3196))))
	if a4s == 99 {
		goto MG
	}
	goto G
ib:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
MU:
	Rl = Rj
	avz = 0 - (int32(uint32(Rk)>>2)+1)&7
MX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4i = *(*int32)(unsafe.Add(a, uint32(Rl)))
	avA = 1
	*(*uint8)(unsafe.Add(a, uint32(a4i)+2316)) = uint8(avA)
	avB = Rl + 4
	avC = avz + avA
	if avC != 0 {
		Rl = avB
		avz = avC
		goto MX
	}
	avD = avB
	goto MV
MH:
	Rn = avG
	goto MI
MJ:
	a4J = *(*int32)(unsafe.Add(a, uint32(fS)))
	Rp = *(*int32)(unsafe.Add(a, uint32(a4J)+68))
	if Rp != Ro {
		goto id
	}
	a4K = *(*int32)(unsafe.Add(a, uint32(Ro)+112))
	a4L = *(*int32)(unsafe.Add(a, uint32(a4K)+968))
	if a4L&-2 == 2 {
		goto id
	}
	a4M = *(*int32)(unsafe.Add(a, uint32(Rp)+112))
	avM = 1
	*(*uint8)(unsafe.Add(a, uint32(a4M)+3668)) = uint8(avM)
	zn = *(*int32)(unsafe.Add(a, uint32(Rp)+112))
	a4N = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(zn)+4020)), base.Ui32(avM)))
	avN = *(*int32)(unsafe.Add(a, uint32(zn)+944))
	if avN == 0 {
		goto ie
	}
	Rq = *(*int32)(unsafe.Add(a, uint32(zn)+940))
	avO = avN << 2
	Rr = avO - 4
	avP = 28
	if Rr&avP != avP {
		goto MY
	}
	avU = Rq
MZ:
	if uint32(Rr) < 28 {
		goto ie
	}
	eR = avU
M0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4P = *(*int32)(unsafe.Add(a, uint32(eR)))
	gS = 1
	*(*uint8)(unsafe.Add(a, uint32(a4P)+2316)) = uint8(gS)
	a4Q = *(*int32)(unsafe.Add(a, uint32(eR+4)))
	*(*uint8)(unsafe.Add(a, uint32(a4Q)+2316)) = uint8(gS)
	a4R = *(*int32)(unsafe.Add(a, uint32(eR+8)))
	*(*uint8)(unsafe.Add(a, uint32(a4R)+2316)) = uint8(gS)
	a4S = *(*int32)(unsafe.Add(a, uint32(eR+12)))
	*(*uint8)(unsafe.Add(a, uint32(a4S)+2316)) = uint8(gS)
	a4T = *(*int32)(unsafe.Add(a, uint32(eR+16)))
	*(*uint8)(unsafe.Add(a, uint32(a4T)+2316)) = uint8(gS)
	a4U = *(*int32)(unsafe.Add(a, uint32(eR+20)))
	*(*uint8)(unsafe.Add(a, uint32(a4U)+2316)) = uint8(gS)
	a4V = *(*int32)(unsafe.Add(a, uint32(eR+24)))
	*(*uint8)(unsafe.Add(a, uint32(a4V)+2316)) = uint8(gS)
	a4W = *(*int32)(unsafe.Add(a, uint32(eR+28)))
	*(*uint8)(unsafe.Add(a, uint32(a4W)+2316)) = uint8(gS)
	avV = eR + 32
	if avV != Rq+avO {
		eR = avV
		goto M0
	}
ie:
	a4X = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(zn)+4020)), base.Ui32(int32(1))))
	a4Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fS)+3196))))
	if a4Y == 99 {
		goto MK
	}
	goto w
id:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
MY:
	Rs = Rq
	avQ = 0 - (int32(uint32(Rr)>>2)+1)&7
M1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4O = *(*int32)(unsafe.Add(a, uint32(Rs)))
	avR = 1
	*(*uint8)(unsafe.Add(a, uint32(a4O)+2316)) = uint8(avR)
	avS = Rs + 4
	avT = avQ + avR
	if avT != 0 {
		Rs = avS
		avQ = avT
		goto M1
	}
	avU = avS
	goto MZ
ML:
	m.StepsLeft = b - 1
	Fn1062(m, gT)
	a = m.M
	b = m.StepsLeft
	goto MM
Mj:
	Ry = zq
M2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av6 = *(*int32)(unsafe.Add(a, uint32(Ry+8)))
	if av6 != 4 {
		goto M3
	}
M4:
	av7 = Ry + 20
	if uint32(av7) < uint32(zq+av5*20) {
		Ry = av7
		goto M2
	}
	goto Mk
M3:
	m.StepsLeft = b - 1
	Fn1062(m, av6)
	a = m.M
	b = m.StepsLeft
	goto M4
Ml:
	m.StepsLeft = b - 1
	Fn1062(m, zq)
	a = m.M
	b = m.StepsLeft
	goto Mm
cU:
	oS = 0
	*(*int32)(unsafe.Add(a, uint32(em)+24)) = oS
	*(*uint8)(unsafe.Add(a, uint32(em)+16)) = uint8(RD)
	*(*int32)(unsafe.Add(a, uint32(em)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(em)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(em)+36)) = RE
	*(*int32)(unsafe.Add(a, uint32(em)+17)) = oS
	*(*int64)(unsafe.Add(a, uint32(em)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(em)+40)) = oS
	*(*int32)(unsafe.Add(a, uint32(em))) = 25407368
	*(*int32)(unsafe.Add(a, uint32(k))) = em
	oT = *(*int32)(unsafe.Add(a, uint32(RC)))
	a5p = *(*int32)(unsafe.Add(a, uint32(oT)))
	RK = a5p & 1024
	RL = *(*int32)(unsafe.Add(a, uint32(oT)+4))
	awj = base.I32_div_s(RL-128, int32(2))
	if oS < awj {
		goto M5
	}
	oU = oS
M6:
	if RL <= oU {
		goto ig
	}
	zu = 0
	RM = oU << 1
M7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5q = *(*int32)(unsafe.Add(a, uint32(oT)+8))
	awk = *(*int32)(unsafe.Add(a, uint32(oT)))
	if awk&64 != 0 {
		goto M8
	}
	RN = a5q
M9:
	if awk&1024 != 0 {
		goto Na
	}
	a5s = int32(*(*uint16)(unsafe.Add(a, uint32(RN+RM))))
	awl = a5s
Nb:
	a5t = *(*int32)(unsafe.Add(a, uint32(k)+1072))
	RO = 1
	*(*int32)(unsafe.Add(a, uint32(k)+1072)) = a5t + RO
	awm = ab + 120 + awl&127<<3
	a5u = *(*int32)(unsafe.Add(a, uint32(awm)))
	*(*int32)(unsafe.Add(a, uint32(awm))) = a5u + RO
	awn = zu + RO
	if RL <= awn+oU {
		goto ig
	}
	if uint32(zu) < 127 {
		zu = awn
		RM = RM + 2
		goto M7
	}
ig:
	kL = ab + 1236
	a5v = m.G0
	do = a5v - 32
	m.G0 = do
	zv = *(*int32)(unsafe.Add(a, uint32(k)+1076))
	if zv != 0 {
		goto Nc
	}
	awo = 0
	*(*int32)(unsafe.Add(a, uint32(do)+20)) = awo
	*(*int64)(unsafe.Add(a, uint32(do)+12)) = -4294967296
	RQ = awo
Nd:
	a5y = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if a5y == 1 {
		goto Ne
	}
	RT = RQ
Nf:
	if RT == 0 {
		goto cE
	}
	en = *(*int32)(unsafe.Add(a, uint32(RT)))
	if en == 0 {
		goto cE
	}
	RU = *(*int32)(unsafe.Add(a, uint32(k)))
	awu = *(*int32)(unsafe.Add(a, uint32(en)+4))
	if awu == 0 {
		goto Ng
	}
	fT = awu
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aww = *(*int32)(unsafe.Add(a, uint32(fT)+16))
	if uint32(RU) < uint32(aww) {
		goto Nh
	}
	if uint32(RU) <= uint32(aww) {
		goto ii
	}
	awy = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	if awy != 0 {
		fT = awy
		goto ih
	}
	RV = fT
	zw = fT + 4
ij:
	m.StepsLeft = b - 1
	h0 = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if h0 != 0 {
		goto Ni
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j2:
	m.StepsLeft = b - 1
	a5m = Fn2612(m, zs, 44)
	a = m.M
	b = m.StepsLeft
	RJ = a5m
	goto j3
M5:
	oU = awj
	goto M6
M8:
	RN = oT + 8
	goto M9
Na:
	a5r = int32(*(*uint8)(unsafe.Add(a, uint32(RN+oU+zu))))
	awl = a5r
	goto Nb
Nj:
	*(*int32)(unsafe.Add(a, uint32(ab)+1240)) = dS
	a65 = *(*int32)(unsafe.Add(a, uint32(ab)+1256))
	if a65 != 0 {
		goto Nk
	}
	aw9 = *(*int32)(unsafe.Add(a, uint32(dA)+128))
	eT = *(*int32)(unsafe.Add(a, uint32(aw9)+24))
	zJ = *(*int32)(unsafe.Add(a, uint32(eT)+104))
	St = zJ + 1
	*(*int32)(unsafe.Add(a, uint32(eT)+104)) = St
	*(*int32)(unsafe.Add(a, uint32(ab)+1324)) = 0
	a67 = int32(uint32(RK) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(ab)+1320)) = uint8(a67)
	*(*int32)(unsafe.Add(a, uint32(ab)+1316)) = aw9
	*(*int32)(unsafe.Add(a, uint32(ab)+1312)) = 25407140
	axa = *(*int32)(unsafe.Add(a, uint32(eT)+108))
	if uint32(axa) <= uint32(St) {
		goto ik
	}
	a68 = *(*int32)(unsafe.Add(a, uint32(eT)+100))
	if uint32(ab) <= uint32(a68) {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(eT)+104)) = zJ
Nl:
	axe = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+18)))
	if axe&3 != 0 {
		goto Nm
	}
	a7c = axe | 1
	*(*uint8)(unsafe.Add(a, uint32(dS)+18)) = uint8(a7c)
	a7d = *(*int32)(unsafe.Add(a, uint32(dS)))
	a7e = *(*int32)(unsafe.Add(a, uint32(a7d)+8))
	m.StepsLeft = b - 1
	m.T0[a7e].(func(*base.Module, int32, int32))(m, dS, ab+1312)
	a = m.M
	b = m.StepsLeft
	a7f = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+18)))
	a7g = a7f&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(dS)+18)) = uint8(a7g)
	axf = *(*int32)(unsafe.Add(a, uint32(ab)+1324))
	*(*int32)(unsafe.Add(a, uint32(ab)+1256)) = axf
	if axf != 0 {
		goto il
	}
Nn:
	*(*int32)(unsafe.Add(a, uint32(ab)+1168)) = kF
	gX = ab + 1172
	aBn = 0
	*(*int64)(unsafe.Add(a, uint32(gX))) = aBn
	*(*int64)(unsafe.Add(a, uint32(gX)+8)) = aBn
	a7h = *(*int32)(unsafe.Add(a, uint32(kF)+24))
	*(*int32)(unsafe.Add(a, uint32(kF)+24)) = a7h + 1
	Sv = *(*int32)(unsafe.Add(a, uint32(kF)+4))
	if Sv != 0 {
		goto No
	}
Np:
	Sw = *(*int32)(unsafe.Add(a, uint32(kF)+12))
	if Sw != 0 {
		goto Nq
	}
Nr:
	oV = 0
	*(*uint8)(unsafe.Add(a, uint32(ab)+3208)) = uint8(oV)
	*(*uint8)(unsafe.Add(a, uint32(ab)+3200)) = uint8(oV)
	*(*uint8)(unsafe.Add(a, uint32(ab)+3168)) = uint8(oV)
	*(*uint8)(unsafe.Add(a, uint32(ab)+1312)) = uint8(oV)
	m.StepsLeft = b - 1
	aq = Fn1061(m, 96)
	a = m.M
	b = m.StepsLeft
	if aq == oV {
		goto Ns
	}
	zK = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+68)) = zK
	*(*int32)(unsafe.Add(a, uint32(aq)+60)) = zK
	*(*int32)(unsafe.Add(a, uint32(aq)+52)) = zK
	*(*int32)(unsafe.Add(a, uint32(aq)+44)) = zK
	*(*int64)(unsafe.Add(a, uint32(aq)+36)) = 0
	if RK != 0 {
		goto Nt
	}
	axg = 2
Nu:
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = axg
	aBo = 0
	*(*int64)(unsafe.Add(a, uint32(aq)+12)) = aBo
	axh = 0
	*(*uint16)(unsafe.Add(a, uint32(aq)+8)) = uint16(axh)
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = axh
	*(*int32)(unsafe.Add(a, uint32(aq)+88)) = -1
	*(*int64)(unsafe.Add(a, uint32(aq)+80)) = aBo
	*(*int64)(unsafe.Add(a, uint32(aq)+72)) = -2
	*(*int32)(unsafe.Add(a, uint32(aq)+32)) = 25405384
	*(*int32)(unsafe.Add(a, uint32(aq))) = 25405084
	axi = *(*int32)(unsafe.Add(a, uint32(dA)+128))
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = axi
	*(*int32)(unsafe.Add(a, uint32(aq)+56)) = aq + 60
	*(*int32)(unsafe.Add(a, uint32(aq)+92)) = axi
	Sx = ab + 1276
	*(*int32)(unsafe.Add(a, uint32(aq)+64)) = Sx
	*(*int32)(unsafe.Add(a, uint32(aq)+48)) = Sx
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = Sx
	a7k = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	if a7k == 1 {
		goto Nv
	}
Nw:
	axj = *(*int32)(unsafe.Add(a, uint32(ab)+1236))
	axk = 200
	a7n = *(*int32)(unsafe.Add(a, uint32(axj)))
	a7o = *(*int32)(unsafe.Add(a, uint32(a7n)+20))
	m.StepsLeft = b - 1
	a7p = m.T0[a7o].(func(*base.Module, int32, int32) int32)(m, axj, axk)
	a = m.M
	b = m.StepsLeft
	axl = *(*int32)(unsafe.Add(a, uint32(ab)+1236))
	a7q = *(*int32)(unsafe.Add(a, uint32(axl)))
	a7r = *(*int32)(unsafe.Add(a, uint32(a7q)+24))
	m.StepsLeft = b - 1
	a7s = m.T0[a7r].(func(*base.Module, int32, int32) int32)(m, axl, axk)
	a = m.M
	b = m.StepsLeft
	axm = *(*int32)(unsafe.Add(a, uint32(ab)+1236))
	a7t = *(*int32)(unsafe.Add(a, uint32(axm)))
	a7u = *(*int32)(unsafe.Add(a, uint32(a7t)+32))
	m.StepsLeft = b - 1
	axn = m.T0[a7u].(func(*base.Module, int32) int32)(m, axm)
	a = m.M
	b = m.StepsLeft
	Sy = *(*int32)(unsafe.Add(a, uint32(gW)))
	if a7p|base.B2i32(a7s == 0)|base.B2i32(1023 < axn) != 0 {
		Sz = Sy
		goto im
	}
	a7v = int32(*(*uint8)(unsafe.Add(a, uint32(Sy)+28)))
	if a7v&8 != 0 {
		Sz = Sy
		goto im
	}
	a7w = *(*int32)(unsafe.Add(a, uint32(aq)))
	a7x = *(*int32)(unsafe.Add(a, uint32(a7w)+236))
	m.StepsLeft = b - 1
	m.T0[a7x].(func(*base.Module, int32, int32))(m, aq, axn)
	a = m.M
	b = m.StepsLeft
	a7y = *(*int32)(unsafe.Add(a, uint32(gW)))
	Sz = a7y
im:
	a7z = int32(*(*uint8)(unsafe.Add(a, uint32(Sz)+28)))
	if a7z&2 != 0 {
		goto Nx
	}
Ny:
	axr = 1
	a7H = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if a7H != axr {
		goto Nz
	}
	m.StepsLeft = b - 1
	gY = Fn1061(m, 36)
	a = m.M
	b = m.StepsLeft
	if gY != 0 {
		goto NA
	}
	a7P = *(*int32)(unsafe.Add(a, uint32(aq)))
	a7Q = *(*int32)(unsafe.Add(a, uint32(a7P)))
	m.StepsLeft = b - 1
	a7R = m.T0[a7Q].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	fV = 0
in:
	bbo = int64(*(*uint32)(unsafe.Add(a, uint32(gW))))
	zM = *(*int32)(unsafe.Add(a, uint32(dA)+128))
	kO = *(*int32)(unsafe.Add(a, uint32(zM)+4))
	if kO == 0 {
		goto cF
	}
	a7S = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+8)))
	if a7S&1 != 0 {
		goto cF
	}
	axu = *(*int32)(unsafe.Add(a, uint32(kO)+12))
	if axu == 30 {
		goto cF
	}
	SC = kO
	SD = axu
NB:
	*(*int32)(unsafe.Add(a, uint32(SC)+12)) = SD + 1
	axv = 3
	*(*int64)(unsafe.Add(a, uint32(SC+SD<<(uint(axv)%32))+16)) = bbo | -502511173632
	axw = *(*int32)(unsafe.Add(a, uint32(zM)+4))
	a7T = *(*int32)(unsafe.Add(a, uint32(axw)+12))
	*(*int32)(unsafe.Add(a, uint32(ab+3212))) = axw + a7T<<(uint(axv)%32) + 8
	SE = ab + 3184
	kP = *(*int32)(unsafe.Add(a, uint32(ab)+1240))
	dT = *(*int32)(unsafe.Add(a, uint32(ab)+3212))
	dB = 0
	a7U = m.G0
	j = a7U - 256
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = fV
	*(*int32)(unsafe.Add(a, uint32(j)+136)) = dB
	*(*int64)(unsafe.Add(a, uint32(j)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = j + 128
	a7V = *(*int32)(unsafe.Add(a, uint32(k)+1084))
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = a7V
	*(*int32)(unsafe.Add(a, uint32(j)+124)) = k
	*(*int64)(unsafe.Add(a, uint32(j)+116)) = -2
	axx = j + 116
	a7W = *(*int32)(unsafe.Add(a, uint32(fV)))
	a7X = *(*int32)(unsafe.Add(a, uint32(a7W)+280))
	m.StepsLeft = b - 1
	m.T0[a7X].(func(*base.Module, int32, int32))(m, fV, axx)
	a = m.M
	b = m.StepsLeft
	axy = *(*int32)(unsafe.Add(a, uint32(k)+28))
	a7Y = *(*int32)(unsafe.Add(a, uint32(axy)))
	a7Z = *(*int32)(unsafe.Add(a, uint32(a7Y)+284))
	m.StepsLeft = b - 1
	a70 = m.T0[a7Z].(func(*base.Module, int32) int32)(m, axy)
	a = m.M
	b = m.StepsLeft
	if a70 == dB {
		goto NC
	}
ND:
	a73 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	if a73 != 0 {
		goto io
	}
	SF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if SF&144 == 0 {
		goto io
	}
	if SF&2 == 0 {
		goto NE
	}
	*(*int32)(unsafe.Add(a, uint32(j)+112)) = k
	aBp = -2
	*(*int64)(unsafe.Add(a, uint32(j)+104)) = aBp
	*(*int64)(unsafe.Add(a, uint32(j)+96)) = aBp
NF:
	SG = 1
	axB = *(*int32)(unsafe.Add(a, uint32(k)+28))
	axC = 0
	axD = j + 96
	a74 = *(*int32)(unsafe.Add(a, uint32(axB)))
	a75 = *(*int32)(unsafe.Add(a, uint32(a74)+204))
	m.StepsLeft = b - 1
	m.T0[a75].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, axB, axC, axD, SG, SG, axC)
	a = m.M
	b = m.StepsLeft
	axE = *(*int32)(unsafe.Add(a, uint32(k)+28))
	a76 = *(*int32)(unsafe.Add(a, uint32(axE)))
	a77 = *(*int32)(unsafe.Add(a, uint32(a76)+80))
	m.StepsLeft = b - 1
	m.T0[a77].(func(*base.Module, int32, int32, int32, int32))(m, axE, 56320, 57343, j+104)
	a = m.M
	b = m.StepsLeft
	axF = *(*int32)(unsafe.Add(a, uint32(k)+28))
	a78 = *(*int32)(unsafe.Add(a, uint32(axF)))
	a79 = *(*int32)(unsafe.Add(a, uint32(a78)+28))
	m.StepsLeft = b - 1
	m.T0[a79].(func(*base.Module, int32, int32))(m, axF, axD)
	a = m.M
	b = m.StepsLeft
	SH = SG
ip:
	g5 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = g5
	kQ = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+56)) = uint16(kQ)
	*(*int64)(unsafe.Add(a, uint32(j)+60)) = g5
	*(*uint16)(unsafe.Add(a, uint32(j)+68)) = uint16(kQ)
	*(*int64)(unsafe.Add(a, uint32(j)+72)) = g5
	*(*uint16)(unsafe.Add(a, uint32(j)+80)) = uint16(kQ)
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = kQ
	*(*int64)(unsafe.Add(a, uint32(j)+84)) = g5
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = g5
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = g5
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = g5
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = g5
	*(*uint16)(unsafe.Add(a, uint32(j)+44)) = uint16(kQ)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 2
	a8a = 100
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(a8a)
	*(*int32)(unsafe.Add(a, uint32(j))) = kQ
	a8b = *(*int32)(unsafe.Add(a, uint32(kP)))
	a8c = *(*int32)(unsafe.Add(a, uint32(a8b)+12))
	m.StepsLeft = b - 1
	a8d = m.T0[a8c].(func(*base.Module, int32, int32, int32) int32)(m, kP, k, j)
	a = m.M
	b = m.StepsLeft
	if a8d == 1 {
		goto NG
	}
	axI = *(*int32)(unsafe.Add(a, uint32(k)+28))
	a8g = *(*int32)(unsafe.Add(a, uint32(axI)))
	a8h = *(*int32)(unsafe.Add(a, uint32(a8g)+180))
	m.StepsLeft = b - 1
	m.T0[a8h].(func(*base.Module, int32, int32))(m, axI, j+116)
	a = m.M
	b = m.StepsLeft
	axJ = *(*int32)(unsafe.Add(a, uint32(k)+28))
	a8i = *(*int32)(unsafe.Add(a, uint32(axJ)))
	a8j = *(*int32)(unsafe.Add(a, uint32(a8i)+184))
	m.StepsLeft = b - 1
	m.T0[a8j].(func(*base.Module, int32))(m, axJ)
	a = m.M
	b = m.StepsLeft
	if SH != 0 {
		goto NH
	}
NI:
	axQ = *(*int32)(unsafe.Add(a, uint32(j)+132))
	a8u = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if axQ != a8u {
		goto NJ
	}
NK:
	a8G = int32(*(*uint8)(unsafe.Add(a, uint32(k)+33)))
	if a8G == 1 {
		goto NL
	}
	axV = *(*int32)(unsafe.Add(a, uint32(k)+28))
	a8H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	a8I = *(*int32)(unsafe.Add(a, uint32(axV)))
	a8J = *(*int32)(unsafe.Add(a, uint32(a8I)+8))
	m.StepsLeft = b - 1
	a8K = m.T0[a8J].(func(*base.Module, int32, int32, int32) int32)(m, axV, dT, a8H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	a8L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+42)))
	if a8L != 0 {
		goto ac
	}
	a8M = int32(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	if a8M != 1 {
		goto ac
	}
	SM = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+19)))
	if SM == 0 {
		goto ac
	}
	a8N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if a8N&4 != 0 {
		goto ac
	}
	pq = 0
	*(*int64)(unsafe.Add(a, uint32(j)+212)) = pq
	zN = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+220)) = uint16(zN)
	*(*int64)(unsafe.Add(a, uint32(j)+224)) = pq
	*(*uint16)(unsafe.Add(a, uint32(j)+232)) = uint16(zN)
	*(*int64)(unsafe.Add(a, uint32(j)+236)) = pq
	*(*uint16)(unsafe.Add(a, uint32(j)+244)) = uint16(zN)
	*(*int64)(unsafe.Add(a, uint32(j)+248)) = pq
	*(*int64)(unsafe.Add(a, uint32(j)+200)) = pq
	*(*uint16)(unsafe.Add(a, uint32(j)+208)) = uint16(zN)
	axW = 4
	if uint32(axW) <= uint32(SM) {
		goto NM
	}
	axX = SM
NN:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = axX
	SN = 0
	a8O = *(*int32)(unsafe.Add(a, uint32(kP)))
	a8P = *(*int32)(unsafe.Add(a, uint32(a8O)+16))
	m.StepsLeft = b - 1
	m.T0[a8P].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, kP, j+196, k, SN, SN, 200)
	a = m.M
	b = m.StepsLeft
	oX = *(*int32)(unsafe.Add(a, uint32(j)+196))
	if oX <= SN {
		goto NO
	}
	SO = j + 209
	axY = oX
NP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8Q = int32(*(*uint8)(unsafe.Add(a, uint32(SO))))
	if a8Q != 0 {
		oY = dB
		goto cG
	}
	axZ = axY - 1
	if axZ != 0 {
		SO = SO + 12
		axY = axZ
		goto NP
	}
	*(*int64)(unsafe.Add(a, uint32(j)+248)) = 0
	ax0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	if ax0 != 0 {
		goto NQ
	}
	h2 = 65535
NR:
	ax1 = 0
	if oX != 1 {
		goto NS
	}
	ST = ax1
	ax8 = dB
	ax9 = dB
	aya = dB
NT:
	ayb = j + 200 + aya*12
	a8V = *(*int32)(unsafe.Add(a, uint32(ayb)))
	ayc = int32(int64(a8V&h2<<(uint(ST)%32)) | int64(ax9))
	*(*int32)(unsafe.Add(a, uint32(j)+248)) = ayc
	a8W = *(*int32)(unsafe.Add(a, uint32(ayb)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+252)) = int32(int64(a8W&h2<<(uint(ST)%32)) | int64(ax8))
	SU = ayc
NU:
	if SU == 0 {
		goto NV
	}
	a8X = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(a8X)+32)) = SU
	a8Y = *(*int32)(unsafe.Add(a, uint32(dT)))
	a8Z = *(*int32)(unsafe.Add(a, uint32(j)+252))
	*(*int32)(unsafe.Add(a, uint32(a8Y)+36)) = a8Z
	oY = 1
cG:
	*(*int64)(unsafe.Add(a, uint32(j)+188)) = 2
	a80 = *(*int32)(unsafe.Add(a, uint32(k)+1084))
	zQ = *(*int32)(unsafe.Add(a, uint32(a80)))
	a81 = *(*int32)(unsafe.Add(a, uint32(zQ)+32))
	if uint32(a81) <= 15 {
		goto NW
	}
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)+4))
	if zR == 0 {
		goto iq
	}
	SV = *(*int32)(unsafe.Add(a, uint32(zR)+4))
	SW = (0-SV)&7 + SV
	SX = SW + 16
	a83 = *(*int32)(unsafe.Add(a, uint32(zR)+8))
	if base.B2i32(uint32(a83) < uint32(SX))|base.B2i32(uint32(SX) < uint32(SV)) != 0 {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(zR)+4)) = SX
	if SW != 0 {
		ayd = SW
		goto NX
	}
iq:
	m.StepsLeft = b - 1
	a84 = Fn2611(m, zQ, 16)
	a = m.M
	b = m.StepsLeft
	SY = a84
NY:
	if SY == 0 {
		goto am
	}
	ayd = SY
NX:
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = ayd
	a85 = *(*int32)(unsafe.Add(a, uint32(k)+1084))
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = 500
	*(*int32)(unsafe.Add(a, uint32(j)+148)) = a85
	*(*int32)(unsafe.Add(a, uint32(j)+144)) = k
	cS = j + 184
	*(*int32)(unsafe.Add(a, uint32(j)+152)) = cS
	aye = 0
	m.StepsLeft = b - 1
	a86 = Fn3982(m, j+144, kP, aye)
	a = m.M
	b = m.StepsLeft
	if a86 != 0 {
		goto NZ
	}
	if oY == 0 {
		goto ac
	}
N0:
	azq = *(*int32)(unsafe.Add(a, uint32(dT)))
	a9y = int32(*(*uint8)(unsafe.Add(a, uint32(azq)+29)))
	a9z = a9y | 1
	*(*uint8)(unsafe.Add(a, uint32(azq)+29)) = uint8(a9z)
ac:
	a9A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Tk = a9A
	Tl = a8K
	Tm = dB
ir:
	*(*int32)(unsafe.Add(a, uint32(SE)+8)) = Tk
	*(*int32)(unsafe.Add(a, uint32(SE)+4)) = Tl
	*(*int32)(unsafe.Add(a, uint32(SE))) = Tm
	m.G0 = j + 256
	a9D = *(*int32)(unsafe.Add(a, uint32(ab)+3184))
	if a9D != 0 {
		kW = axr
		goto a5
	}
	azt = *(*int32)(unsafe.Add(a, uint32(ab)+3188))
	bbA = int64(*(*uint32)(unsafe.Add(a, uint32(azt)+4)))
	if bbA<<32 == -523986010112 {
		kW = 2
		goto a5
	}
	azu = *(*int32)(unsafe.Add(a, uint32(gW)))
	azv = *(*int32)(unsafe.Add(a, uint32(azu)+72))
	azw = *(*int32)(unsafe.Add(a, uint32(ab)+3192))
	if uint32(azw) < uint32(azv) {
		goto N1
	}
	azx = azw
N2:
	*(*int32)(unsafe.Add(a, uint32(azu)+72)) = azx
	kU = 0
	a9E = *(*int32)(unsafe.Add(a, uint32(dA)+128))
	o7 = *(*int32)(unsafe.Add(a, uint32(a9E)+16))
	if o7 == kU {
		kV = kU
		goto a6
	}
	a9F = int32(*(*uint8)(unsafe.Add(a, uint32(o7)+8)))
	if a9F&1 != 0 {
		kV = kU
		goto a6
	}
	a9G = *(*int32)(unsafe.Add(a, uint32(o7)+12))
	azy = a9G - 1
	azz = o7 + azy<<2
	azA = *(*int32)(unsafe.Add(a, uint32(azz)+16))
	azB = *(*int32)(unsafe.Add(a, uint32(azt)))
	if azA == azB {
		goto N3
	}
	Tn = azy
	To = o7
N4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Tn != 0 {
		goto N5
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(To)+4))
	if zZ == 0 {
		goto N6
	}
	a9H = int32(*(*uint8)(unsafe.Add(a, uint32(zZ)+8)))
	if a9H&1 != 0 {
		goto N7
	}
	a9I = *(*int32)(unsafe.Add(a, uint32(zZ)+12))
	Tp = zZ
	azC = a9I
N8:
	azD = azC - 1
	azE = azD<<2 + Tp
	azF = *(*int32)(unsafe.Add(a, uint32(azE)+16))
	if azF != azB {
		Tn = azD
		To = Tp
		goto N4
	}
	azG = azF
	azH = azE + 16
N9:
	*(*int32)(unsafe.Add(a, uint32(azH))) = 0
	kV = azG
a6:
	azI = *(*int32)(unsafe.Add(a, uint32(kV)))
	a9J = *(*int32)(unsafe.Add(a, uint32(gW)))
	if RK != 0 {
		goto Oa
	}
	azJ = 12
Ob:
	*(*int32)(unsafe.Add(a, uint32(a9J+azJ)+4)) = kV
	if azI == 0 {
		kW = kU
		goto a5
	}
	a9K = *(*int32)(unsafe.Add(a, uint32(gW)))
	g1 = *(*int32)(unsafe.Add(a, uint32(a9K&-1048576)+32))
	a9L = 48
	a9M = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g1)+48))))
	a9N = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g1)+48)), base.Ui32(azI)))
	a9O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g1)+48))))
	a9P = *(*int32)(unsafe.Add(a, uint32(g1)+60))
	if uint32(a9O) < uint32(a9P) {
		kW = kU
		goto a5
	}
	azK = *(*int32)(unsafe.Add(a, uint32(g1)))
	azL = g1 + 60
	a9Q = *(*int32)(unsafe.Add(a, uint32(azK)+968))
	if a9Q != 0 {
		goto is
	}
	azM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g1+48)))))
	a9R = *(*int32)(unsafe.Add(a, uint32(azL)))
	azN = *(*int32)(unsafe.Add(a, uint32(azL)+8))
	if azN == -1 {
		goto Oc
	}
	Tq = azN
Od:
	if uint32(azM) < uint32(Tq) {
		goto is
	}
	m.StepsLeft = b - 1
	Fn3485(m, azK+832, g1, 5, azM, Tq)
	a = m.M
	b = m.StepsLeft
is:
	kW = kU
a5:
	if fV == 0 {
		Tr = kW
		goto it
	}
	a9S = *(*int32)(unsafe.Add(a, uint32(fV)))
	a9T = *(*int32)(unsafe.Add(a, uint32(a9S)))
	m.StepsLeft = b - 1
	a9U = m.T0[a9T].(func(*base.Module, int32) int32)(m, fV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, fV)
	a = m.M
	b = m.StepsLeft
	Tr = kW
it:
	a9V = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3168)))
	if a9V != 0 {
		goto Oe
	}
Of:
	a9X = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3208)))
	if a9X != 0 {
		goto Og
	}
Oh:
	bbB = *(*int64)(unsafe.Add(a, uint32(gX)))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = bbB
	bbC = *(*int64)(unsafe.Add(a, uint32(gX)+8))
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = bbC
	a9Z = *(*int32)(unsafe.Add(a, uint32(ab)+1168))
	m.StepsLeft = b - 1
	Fn2614(m, a9Z, ab+16)
	a = m.M
	b = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(ab)+1168))
	a90 = *(*int32)(unsafe.Add(a, uint32(bf)+24))
	if a90 != 0 {
		goto iu
	}
	a91 = *(*int32)(unsafe.Add(a, uint32(bf)+36))
	if uint32(a91) < 52428801 {
		goto iu
	}
	a92 = m.G0
	o8 = a92 - 16
	m.G0 = o8
	*(*int32)(unsafe.Add(a, uint32(bf)+44)) = 0
	a93 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if a93 != 0 {
		goto iv
	}
Oi:
	a98 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if a98 != 0 {
		goto Oj
	}
Ok:
	bad = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if bad != 0 {
		goto Ol
	}
Om:
	m.G0 = o8 + 16
iu:
	aAh = 0
	switch Tr - 1 {
	case 0:
		goto On
	case 1:
		kX = ab
		kY = aAh
		kZ = kG
		k0 = kH
		k1 = kI
		k2 = kJ
		goto a7
	default:
	}
	kX = ab
	kY = 1
	kZ = kG
	k0 = kH
	k1 = kI
	k2 = kJ
a7:
	eU = *(*int32)(unsafe.Add(a, uint32(k)+1076))
	aAm = 0
	*(*int32)(unsafe.Add(a, uint32(k)+1076)) = aAm
	if eU == aAm {
		dD = kX
		k3 = kY
		fX = kZ
		k4 = k0
		k5 = k1
		h5 = k2
		goto K
	}
	Tw = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	*(*int32)(unsafe.Add(a, uint32(eU)+12)) = 0
	if Tw != 0 {
		goto Oo
	}
Op:
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	*(*int32)(unsafe.Add(a, uint32(eU)+8)) = 0
	if eV != 0 {
		goto Oq
	}
Or:
	pf = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = 0
	if pf != 0 {
		goto Os
	}
Ot:
	pg = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	if pg != 0 {
		goto Ou
	}
Ov:
	m.StepsLeft = b - 1
	Fn1062(m, eU)
	a = m.M
	b = m.StepsLeft
	dD = kX
	k3 = kY
	fX = kZ
	k4 = k0
	k5 = k1
	h5 = k2
	goto K
iw:
	*(*int32)(unsafe.Add(a, uint32(zv)+16)) = do + 12
	*(*int32)(unsafe.Add(a, uint32(do)+20)) = zv
	*(*int32)(unsafe.Add(a, uint32(do)+16)) = awp
	a5x = *(*int32)(unsafe.Add(a, uint32(k)+1076))
	RQ = a5x
	goto Nd
Ow:
	a5w = *(*int32)(unsafe.Add(a, uint32(RP)+4))
	awp = a5w + 1
	goto iw
Nc:
	RP = *(*int32)(unsafe.Add(a, uint32(zv)+16))
	*(*int32)(unsafe.Add(a, uint32(do)+12)) = RP
	if RP != 0 {
		goto Ow
	}
	awp = -1
	goto iw
Ne:
	RR = *(*int32)(unsafe.Add(a, uint32(RQ)+16))
	awq = 0
	a5z = *(*int32)(unsafe.Add(a, uint32(RR)+8))
	RS = *(*int32)(unsafe.Add(a, uint32(a5z)+20))
	a5A = *(*int32)(unsafe.Add(a, uint32(RR)+4))
	if awq < a5A {
		goto Ox
	}
Oy:
	m.StepsLeft = b - 1
	a5D = Fn3887(m, RS, 8628392, 20)
	a = m.M
	b = m.StepsLeft
	awt = *(*int32)(unsafe.Add(a, uint32(kL)))
	a5E = *(*int32)(unsafe.Add(a, uint32(k)+1076))
	a5F = *(*int32)(unsafe.Add(a, uint32(a5E)+12))
	a5G = *(*int32)(unsafe.Add(a, uint32(awt)))
	a5H = *(*int32)(unsafe.Add(a, uint32(a5G)+8))
	m.StepsLeft = b - 1
	a5I = m.T0[a5H].(func(*base.Module, int32, int32, int32) int32)(m, awt, a5F, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, RS)
	a = m.M
	b = m.StepsLeft
	a5J = *(*int32)(unsafe.Add(a, uint32(k)+1076))
	RT = a5J
	goto Nf
Ox:
	awr = awq
Oz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a5B = Fn3887(m, RS, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	aws = awr + 1
	a5C = *(*int32)(unsafe.Add(a, uint32(RR)+4))
	if aws < a5C {
		awr = aws
		goto Oz
	}
	goto Oy
cE:
	a5Q = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if a5Q == 1 {
		goto OA
	}
OB:
	a50 = *(*int32)(unsafe.Add(a, uint32(kL)))
	a51 = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	zx = Fn4108(m, a50, k, a51, 0)
	a = m.M
	b = m.StepsLeft
	awG = *(*int32)(unsafe.Add(a, uint32(kL)))
	a52 = *(*int32)(unsafe.Add(a, uint32(awG)))
	a53 = *(*int32)(unsafe.Add(a, uint32(a52)+20))
	m.StepsLeft = b - 1
	a54 = m.T0[a53].(func(*base.Module, int32, int32) int32)(m, awG, 200)
	a = m.M
	b = m.StepsLeft
	if a54 != 0 {
		goto OC
	}
	a55 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if a55&8 != 0 {
		goto OD
	}
	a56 = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if a56 == 1 {
		goto OE
	}
OF:
	a6a = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+42)) = uint8(a6a)
	a6b = *(*int32)(unsafe.Add(a, uint32(k)+1084))
	zy = *(*int32)(unsafe.Add(a, uint32(a6b)))
	a6c = *(*int32)(unsafe.Add(a, uint32(zy)+32))
	if uint32(a6c) <= 15 {
		goto OG
	}
	zz = *(*int32)(unsafe.Add(a, uint32(zy)+4))
	if zz == 0 {
		goto ix
	}
	RX = *(*int32)(unsafe.Add(a, uint32(zz)+4))
	RY = (0-RX)&7 + RX
	RZ = RY + 16
	a6e = *(*int32)(unsafe.Add(a, uint32(zz)+8))
	if base.B2i32(uint32(a6e) < uint32(RZ))|base.B2i32(uint32(RZ) < uint32(RX)) != 0 {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(zz)+4)) = RZ
	if RY != 0 {
		kM = RY
		goto OH
	}
ix:
	m.StepsLeft = b - 1
	a6f = Fn2611(m, zy, 16)
	a = m.M
	b = m.StepsLeft
	R0 = a6f
OI:
	if R0 == 0 {
		goto x
	}
	kM = R0
OH:
	zA = 0
	*(*int32)(unsafe.Add(a, uint32(kM)+12)) = zA
	a6g = 298
	*(*uint16)(unsafe.Add(a, uint32(kM)+8)) = uint16(a6g)
	*(*int32)(unsafe.Add(a, uint32(kM)+4)) = zA
	*(*int32)(unsafe.Add(a, uint32(kM))) = 25409020
	a6h = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+13)))
	m.StepsLeft = b - 1
	awH = Fn4095(m, zA, 2147483647, zA, kM, k, zx, a6h)
	a = m.M
	b = m.StepsLeft
	a6i = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+13)))
	if a6i != 1 {
		goto OJ
	}
	a6j = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if a6j == 1 {
		goto OK
	}
OL:
	a6n = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	zB = *(*int32)(unsafe.Add(a, uint32(k)+1084))
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	a6o = *(*int32)(unsafe.Add(a, uint32(zC)+32))
	if uint32(a6o) <= 47 {
		goto OM
	}
	zD = *(*int32)(unsafe.Add(a, uint32(zC)+4))
	if zD == 0 {
		goto iy
	}
	R1 = *(*int32)(unsafe.Add(a, uint32(zD)+4))
	R2 = (0-R1)&7 + R1
	R3 = R2 + 48
	a6q = *(*int32)(unsafe.Add(a, uint32(zD)+8))
	if base.B2i32(uint32(a6q) < uint32(R3))|base.B2i32(uint32(R3) < uint32(R1)) != 0 {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(zD)+4)) = R3
	if R2 != 0 {
		cC = R2
		goto ON
	}
iy:
	m.StepsLeft = b - 1
	a6r = Fn2611(m, zC, 48)
	a = m.M
	b = m.StepsLeft
	R4 = a6r
OO:
	if R4 == 0 {
		goto x
	}
	cC = R4
ON:
	awI = 0
	*(*int32)(unsafe.Add(a, uint32(cC)+24)) = awI
	*(*uint8)(unsafe.Add(a, uint32(cC)+16)) = uint8(a6n)
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(cC)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(cC)+36)) = zB
	*(*int32)(unsafe.Add(a, uint32(cC)+17)) = awI
	*(*int64)(unsafe.Add(a, uint32(cC)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(do)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(do)+24)) = zB
	*(*int32)(unsafe.Add(a, uint32(cC))) = 25407544
	zE = *(*int32)(unsafe.Add(a, uint32(zB)))
	a6s = *(*int32)(unsafe.Add(a, uint32(zE)+32))
	if uint32(a6s) <= 11 {
		goto OP
	}
	zF = *(*int32)(unsafe.Add(a, uint32(zE)+4))
	if zF == 0 {
		goto iz
	}
	R5 = *(*int32)(unsafe.Add(a, uint32(zF)+4))
	R6 = (0-R5)&7 + R5
	R7 = R6 + 12
	a6u = *(*int32)(unsafe.Add(a, uint32(zF)+8))
	if base.B2i32(uint32(a6u) < uint32(R7))|base.B2i32(uint32(R7) < uint32(R5)) != 0 {
		goto iz
	}
	*(*int32)(unsafe.Add(a, uint32(zF)+4)) = R7
	if R6 != 0 {
		dc = R6
		goto OQ
	}
iz:
	m.StepsLeft = b - 1
	a6v = Fn2611(m, zE, 12)
	a = m.M
	b = m.StepsLeft
	R8 = a6v
OR:
	if R8 == 0 {
		goto OS
	}
	dc = R8
OQ:
	a6w = *(*int32)(unsafe.Add(a, uint32(do+24)))
	R9 = *(*int32)(unsafe.Add(a, uint32(do+28)))
	Sa = 0
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = Sa
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = R9
	*(*int32)(unsafe.Add(a, uint32(dc))) = Sa
	if Sa < R9 {
		goto OT
	}
	awJ = 0
OU:
	*(*int32)(unsafe.Add(a, uint32(dc))) = awJ
	a6y = 0
	*(*uint16)(unsafe.Add(a, uint32(cC)+44)) = uint16(a6y)
	*(*int32)(unsafe.Add(a, uint32(cC)+40)) = dc
	Sb = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	awK = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if Sb < awK {
		goto OV
	}
	a6A = *(*int32)(unsafe.Add(a, uint32(cC)+36))
	awL = 1
	awM = awK<<(uint(awL)%32) | awL
	m.StepsLeft = b - 1
	Sc = Fn11164(m, a6A, awM, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	Sd = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	if 0 < Sd {
		goto OW
	}
	Se = Sd
OX:
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = awM
	*(*int32)(unsafe.Add(a, uint32(dc))) = Sc
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = Se + 1
	Sf = Sc + Se<<3
OY:
	*(*int32)(unsafe.Add(a, uint32(Sf))) = zx
	*(*int32)(unsafe.Add(a, uint32(Sf)+4)) = 0
	a6D = *(*int32)(unsafe.Add(a, uint32(k)+1084))
	zG = *(*int32)(unsafe.Add(a, uint32(a6D)))
	a6E = *(*int32)(unsafe.Add(a, uint32(zG)+32))
	if uint32(a6E) <= 15 {
		goto OZ
	}
	zH = *(*int32)(unsafe.Add(a, uint32(zG)+4))
	if zH == 0 {
		goto iA
	}
	Sg = *(*int32)(unsafe.Add(a, uint32(zH)+4))
	Sh = (0-Sg)&7 + Sg
	Si = Sh + 16
	a6G = *(*int32)(unsafe.Add(a, uint32(zH)+8))
	if base.B2i32(uint32(a6G) < uint32(Si))|base.B2i32(uint32(Si) < uint32(Sg)) != 0 {
		goto iA
	}
	*(*int32)(unsafe.Add(a, uint32(zH)+4)) = Si
	if Sh != 0 {
		kN = Sh
		goto O0
	}
iA:
	m.StepsLeft = b - 1
	a6H = Fn2611(m, zG, 16)
	a = m.M
	b = m.StepsLeft
	Sj = a6H
O1:
	if Sj == 0 {
		goto x
	}
	kN = Sj
O0:
	awO = 0
	*(*int32)(unsafe.Add(a, uint32(kN)+12)) = awO
	a6I = 298
	*(*uint16)(unsafe.Add(a, uint32(kN)+8)) = uint16(a6I)
	*(*int32)(unsafe.Add(a, uint32(kN)+4)) = awO
	*(*int32)(unsafe.Add(a, uint32(kN))) = 25409020
	m.StepsLeft = b - 1
	a6J = Fn4075(m, kN, k, awH)
	a = m.M
	b = m.StepsLeft
	eS = *(*int32)(unsafe.Add(a, uint32(cC)+40))
	Sk = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	awP = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	if Sk < awP {
		goto O2
	}
	a6L = *(*int32)(unsafe.Add(a, uint32(cC)+36))
	awQ = 1
	awR = awP<<(uint(awQ)%32) | awQ
	m.StepsLeft = b - 1
	Sl = Fn11164(m, a6L, awR, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	Sm = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	if 0 < Sm {
		goto O3
	}
	Sn = Sm
O4:
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = awR
	*(*int32)(unsafe.Add(a, uint32(eS))) = Sl
	*(*int32)(unsafe.Add(a, uint32(eS)+8)) = Sn + 1
	So = Sl + Sn<<3
O5:
	*(*int32)(unsafe.Add(a, uint32(So))) = a6J
	awT = 0
	*(*int32)(unsafe.Add(a, uint32(So)+4)) = awT
	awU = *(*int32)(unsafe.Add(a, uint32(k)+1076))
	if awU == awT {
		goto cH
	}
	eo = *(*int32)(unsafe.Add(a, uint32(awU)))
	if eo == 0 {
		goto cH
	}
	awV = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	if awV == 0 {
		goto O6
	}
	fU = awV
iB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	awX = *(*int32)(unsafe.Add(a, uint32(fU)+16))
	if uint32(cC) < uint32(awX) {
		goto O7
	}
	if uint32(cC) <= uint32(awX) {
		goto iC
	}
	awZ = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	if awZ != 0 {
		fU = awZ
		goto iB
	}
	Sp = fU
	zI = fU + 4
iD:
	m.StepsLeft = b - 1
	h1 = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if h1 != 0 {
		goto O8
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ii:
	goto cE
Ng:
	awv = en + 4
	RV = awv
	zw = awv
	goto ij
Nh:
	awx = *(*int32)(unsafe.Add(a, uint32(fT)))
	if awx != 0 {
		fT = awx
		goto ih
	}
	RV = fT
	zw = fT
	goto ij
Ni:
	*(*int32)(unsafe.Add(a, uint32(h0)+16)) = RU
	*(*int32)(unsafe.Add(a, uint32(h0)+8)) = RV
	*(*int64)(unsafe.Add(a, uint32(h0))) = 0
	a5K = *(*int32)(unsafe.Add(a, uint32(en)+12))
	*(*int32)(unsafe.Add(a, uint32(h0)+20)) = a5K
	*(*int32)(unsafe.Add(a, uint32(zw))) = h0
	a5L = *(*int32)(unsafe.Add(a, uint32(en)))
	awz = *(*int32)(unsafe.Add(a, uint32(a5L)))
	if awz != 0 {
		goto O9
	}
	awA = h0
Pa:
	a5N = *(*int32)(unsafe.Add(a, uint32(en)+4))
	m.StepsLeft = b - 1
	Fn3977(m, a5N, awA)
	a = m.M
	b = m.StepsLeft
	a5O = *(*int32)(unsafe.Add(a, uint32(en)+8))
	awB = 1
	*(*int32)(unsafe.Add(a, uint32(en)+8)) = a5O + awB
	a5P = *(*int32)(unsafe.Add(a, uint32(en)+12))
	*(*int32)(unsafe.Add(a, uint32(en)+12)) = a5P + awB
	goto ii
O9:
	*(*int32)(unsafe.Add(a, uint32(en))) = awz
	a5M = *(*int32)(unsafe.Add(a, uint32(zw)))
	awA = a5M
	goto Pa
OA:
	a5R = *(*int32)(unsafe.Add(a, uint32(k)+1076))
	RW = *(*int32)(unsafe.Add(a, uint32(a5R)+16))
	awC = 0
	a5S = *(*int32)(unsafe.Add(a, uint32(RW)+8))
	awD = *(*int32)(unsafe.Add(a, uint32(a5S)+20))
	a5T = *(*int32)(unsafe.Add(a, uint32(RW)+4))
	if awC < a5T {
		goto Pb
	}
Pc:
	m.StepsLeft = b - 1
	a5W = Fn3887(m, awD, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	a5X = *(*int32)(unsafe.Add(a, uint32(k)+1076))
	a5Y = *(*int32)(unsafe.Add(a, uint32(a5X)+8))
	a5Z = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4070(m, a5Y, a5Z)
	a = m.M
	b = m.StepsLeft
	goto OB
Pb:
	awE = awC
Pd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a5U = Fn3887(m, awD, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	awF = awE + 1
	a5V = *(*int32)(unsafe.Add(a, uint32(RW)+4))
	if awF < a5V {
		awE = awF
		goto Pd
	}
	goto Pc
aj:
	a63 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+33)))
	if a63 == 1 {
		goto Pe
	}
Pf:
	if dS != 0 {
		goto Pg
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8613603
	base.Wasm_trap_unreachable()
	for {
	}
OC:
	dS = zx
	goto aj
OD:
	dS = zx
	goto aj
OE:
	a57 = *(*int32)(unsafe.Add(a, uint32(k)+1076))
	a58 = *(*int32)(unsafe.Add(a, uint32(a57)+20))
	m.StepsLeft = b - 1
	a59 = Fn3887(m, a58, 8465624, 55)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, a59)
	a = m.M
	b = m.StepsLeft
	goto OF
OG:
	m.StepsLeft = b - 1
	a6d = Fn2612(m, zy, 16)
	a = m.M
	b = m.StepsLeft
	R0 = a6d
	goto OI
OJ:
	dS = awH
	goto aj
OK:
	a6k = *(*int32)(unsafe.Add(a, uint32(k)+1076))
	a6l = *(*int32)(unsafe.Add(a, uint32(a6k)+20))
	m.StepsLeft = b - 1
	a6m = Fn3887(m, a6l, 8520055, 18)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, a6m)
	a = m.M
	b = m.StepsLeft
	goto OL
OM:
	m.StepsLeft = b - 1
	a6p = Fn2612(m, zC, 48)
	a = m.M
	b = m.StepsLeft
	R4 = a6p
	goto OO
OS:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
OP:
	m.StepsLeft = b - 1
	a6t = Fn2612(m, zE, 12)
	a = m.M
	b = m.StepsLeft
	R8 = a6t
	goto OR
OT:
	m.StepsLeft = b - 1
	a6x = Fn4037(m, a6w, R9)
	a = m.M
	b = m.StepsLeft
	awJ = a6x
	goto OU
OV:
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = Sb + 1
	a6z = *(*int32)(unsafe.Add(a, uint32(dc)))
	Sf = a6z + Sb<<3
	goto OY
OW:
	awN = Sd << 3
	if awN != 0 {
		goto Ph
	}
Pi:
	a6C = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	Se = a6C
	goto OX
Ph:
	a6B = *(*int32)(unsafe.Add(a, uint32(dc)))
	base.MemoryCopy(m, Sc, a6B, awN)
	goto Pi
OZ:
	m.StepsLeft = b - 1
	a6F = Fn2612(m, zG, 16)
	a = m.M
	b = m.StepsLeft
	Sj = a6F
	goto O1
O2:
	*(*int32)(unsafe.Add(a, uint32(eS)+8)) = Sk + 1
	a6K = *(*int32)(unsafe.Add(a, uint32(eS)))
	So = a6K + Sk<<3
	goto O5
O3:
	awS = Sm << 3
	if awS != 0 {
		goto Pj
	}
Pk:
	a6N = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	Sn = a6N
	goto O4
Pj:
	a6M = *(*int32)(unsafe.Add(a, uint32(eS)))
	base.MemoryCopy(m, Sl, a6M, awS)
	goto Pk
cH:
	a6U = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if a6U != 1 {
		dS = cC
		goto aj
	}
	a6V = *(*int32)(unsafe.Add(a, uint32(k)+1076))
	Sq = *(*int32)(unsafe.Add(a, uint32(a6V)+16))
	aw3 = 0
	a6W = *(*int32)(unsafe.Add(a, uint32(Sq)+8))
	aw4 = *(*int32)(unsafe.Add(a, uint32(a6W)+20))
	a6X = *(*int32)(unsafe.Add(a, uint32(Sq)+4))
	if aw3 < a6X {
		goto Pl
	}
Pm:
	m.StepsLeft = b - 1
	a60 = Fn3887(m, aw4, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	a61 = *(*int32)(unsafe.Add(a, uint32(k)+1076))
	a62 = *(*int32)(unsafe.Add(a, uint32(a61)+8))
	m.StepsLeft = b - 1
	Fn4070(m, a62, cC)
	a = m.M
	b = m.StepsLeft
	dS = cC
	goto aj
iC:
	goto cH
O6:
	awW = eo + 4
	Sp = awW
	zI = awW
	goto iD
O7:
	awY = *(*int32)(unsafe.Add(a, uint32(fU)))
	if awY != 0 {
		fU = awY
		goto iB
	}
	Sp = fU
	zI = fU
	goto iD
O8:
	*(*int32)(unsafe.Add(a, uint32(h1)+16)) = cC
	*(*int32)(unsafe.Add(a, uint32(h1)+8)) = Sp
	*(*int64)(unsafe.Add(a, uint32(h1))) = 0
	a6O = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	*(*int32)(unsafe.Add(a, uint32(h1)+20)) = a6O
	*(*int32)(unsafe.Add(a, uint32(zI))) = h1
	a6P = *(*int32)(unsafe.Add(a, uint32(eo)))
	aw0 = *(*int32)(unsafe.Add(a, uint32(a6P)))
	if aw0 != 0 {
		goto Pn
	}
	aw1 = h1
Po:
	a6R = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	m.StepsLeft = b - 1
	Fn3977(m, a6R, aw1)
	a = m.M
	b = m.StepsLeft
	a6S = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	aw2 = 1
	*(*int32)(unsafe.Add(a, uint32(eo)+8)) = a6S + aw2
	a6T = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	*(*int32)(unsafe.Add(a, uint32(eo)+12)) = a6T + aw2
	goto iC
Pn:
	*(*int32)(unsafe.Add(a, uint32(eo))) = aw0
	a6Q = *(*int32)(unsafe.Add(a, uint32(zI)))
	aw1 = a6Q
	goto Po
Pl:
	aw5 = aw3
Pp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a6Y = Fn3887(m, aw4, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	aw6 = aw5 + 1
	a6Z = *(*int32)(unsafe.Add(a, uint32(Sq)+4))
	if aw6 < a6Z {
		aw5 = aw6
		goto Pp
	}
	goto Pm
Pe:
	*(*int32)(unsafe.Add(a, uint32(kL)+20)) = 3
	goto Pf
Pg:
	aw7 = *(*int32)(unsafe.Add(a, uint32(do)+20))
	if aw7 != 0 {
		goto Pq
	}
Pr:
	m.G0 = do + 32
	goto Nj
Pq:
	a64 = *(*int32)(unsafe.Add(a, uint32(do)+12))
	*(*int32)(unsafe.Add(a, uint32(aw7)+16)) = a64
	goto Pr
Nk:
	Sr = 0
	a66 = m.G0
	aw8 = 16
	Ss = a66 - aw8
	m.G0 = Ss
	*(*int32)(unsafe.Add(a, uint32(Ss)+12)) = Sr
	m.StepsLeft = b - 1
	Fn6549(m, dA, 8496258, 1, Sr)
	a = m.M
	b = m.StepsLeft
	m.G0 = Ss + aw8
	kX = ab
	kY = Sr
	kZ = kG
	k0 = kH
	k1 = kI
	k2 = kJ
	goto a7
il:
	aAk = 0
	Tv = *(*int32)(unsafe.Add(a, uint32(dA)+84))
	baj = int32(*(*uint8)(unsafe.Add(a, uint32(Tv)+1304)))
	bak = 1
	*(*uint8)(unsafe.Add(a, uint32(Tv)+1304)) = uint8(bak)
	m.StepsLeft = b - 1
	Fn1069(m, dA, 135, aAk)
	a = m.M
	b = m.StepsLeft
	aAl = *(*int32)(unsafe.Add(a, uint32(dA)+1100))
	if base.B2i32(aAl < 2)|base.B2i32(aAl == 3) == aAk {
		goto Ps
	}
Pt:
	*(*uint8)(unsafe.Add(a, uint32(Tv)+1304)) = uint8(baj)
	kX = ab
	kY = 0
	kZ = kG
	k0 = kH
	k1 = kI
	k2 = kJ
	goto a7
iE:
	*(*int32)(unsafe.Add(a, uint32(ab)+1256)) = 2
	goto il
ik:
	axb = *(*int32)(unsafe.Add(a, uint32(eT)+88))
	if axb != 0 {
		goto Pu
	}
Pv:
	Su = 1
iF:
	if uint32(axa) <= uint32(St) {
		goto Pw
	}
	a7b = *(*int32)(unsafe.Add(a, uint32(eT+92+Su<<2)))
	*(*int32)(unsafe.Add(a, uint32(eT)+104)) = zJ
	if uint32(ab) <= uint32(a7b) {
		goto iE
	}
	goto Nl
Pu:
	axc = 2
	a69 = *(*int32)(unsafe.Add(a, uint32(eT)+112))
	axd = *(*int32)(unsafe.Add(a, uint32(a69)+568))
	if axd == 0 {
		Su = axc
		goto iF
	}
	a7a = *(*int32)(unsafe.Add(a, uint32(axb)+296))
	if a7a != axd {
		Su = axc
		goto iF
	}
	goto Pv
Pw:
	*(*int32)(unsafe.Add(a, uint32(eT)+104)) = zJ
	goto iE
Nm:
	*(*int32)(unsafe.Add(a, uint32(ab)+1256)) = 0
	goto Nn
No:
	*(*int32)(unsafe.Add(a, uint32(gX))) = Sv
	a7i = *(*int32)(unsafe.Add(a, uint32(Sv)+4))
	*(*int32)(unsafe.Add(a, uint32(gX)+4)) = a7i
	goto Np
Nq:
	*(*int32)(unsafe.Add(a, uint32(gX)+8)) = Sw
	a7j = *(*int32)(unsafe.Add(a, uint32(Sw)+4))
	*(*int32)(unsafe.Add(a, uint32(gX)+12)) = a7j
	goto Nr
Ns:
	m.StepsLeft = b - 1
	Fn6684(m, dA)
	a = m.M
	b = m.StepsLeft
	Tr = 2
	goto it
Nt:
	axg = 1
	goto Nu
Nv:
	a7l = *(*int32)(unsafe.Add(a, uint32(ab)+1308))
	a7m = *(*int32)(unsafe.Add(a, uint32(a7l)+4))
	*(*uint8)(unsafe.Add(a, uint32(k)+40)) = uint8(base.B2i32(uint32(a7m) < 20481))
	goto Nw
Nx:
	axo = *(*int32)(unsafe.Add(a, uint32(ab)+1236))
	a7A = *(*int32)(unsafe.Add(a, uint32(axo)))
	a7B = *(*int32)(unsafe.Add(a, uint32(a7A)+28))
	m.StepsLeft = b - 1
	a7C = m.T0[a7B].(func(*base.Module, int32) int32)(m, axo)
	a = m.M
	b = m.StepsLeft
	if a7C <= 0 {
		goto Px
	}
	axq = 1
Py:
	a7F = *(*int32)(unsafe.Add(a, uint32(aq)))
	a7G = *(*int32)(unsafe.Add(a, uint32(a7F)+288))
	m.StepsLeft = b - 1
	m.T0[a7G].(func(*base.Module, int32, int32))(m, aq, axq)
	a = m.M
	b = m.StepsLeft
	goto Ny
Px:
	a7D = *(*int32)(unsafe.Add(a, uint32(gW)))
	a7E = int32(*(*uint8)(unsafe.Add(a, uint32(a7D)+28)))
	if a7E&16 != 0 {
		goto Pz
	}
	axp = 2
PA:
	axq = axp
	goto Py
Pz:
	axp = 3
	goto PA
Nz:
	fV = aq
	goto in
NA:
	*(*int32)(unsafe.Add(a, uint32(gY)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(gY))) = 25410744
	zL = aq + 4
	a7I = *(*int32)(unsafe.Add(a, uint32(zL)+24))
	*(*int32)(unsafe.Add(a, uint32(gY)+28)) = a7I
	bbl = *(*int64)(unsafe.Add(a, uint32(zL)+16))
	*(*int64)(unsafe.Add(a, uint32(gY)+20)) = bbl
	bbm = *(*int64)(unsafe.Add(a, uint32(zL)+8))
	*(*int64)(unsafe.Add(a, uint32(gY)+12)) = bbm
	bbn = *(*int64)(unsafe.Add(a, uint32(zL)))
	*(*int64)(unsafe.Add(a, uint32(gY)+4)) = bbn
	a7J = *(*int32)(unsafe.Add(a, uint32(aq)))
	a7K = *(*int32)(unsafe.Add(a, uint32(a7J)+268))
	m.StepsLeft = b - 1
	a7L = m.T0[a7K].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	b = m.StepsLeft
	a7M = *(*int32)(unsafe.Add(a, uint32(a7L<<2)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = a7M
	axs = ab + 32
	a7N = m.G0
	axt = 16
	SA = a7N - axt
	m.G0 = SA
	*(*int32)(unsafe.Add(a, uint32(SA)+12)) = axs
	m.StepsLeft = b - 1
	a7O = Fn1052(m, 25926168, 8634254, axs)
	a = m.M
	b = m.StepsLeft
	m.G0 = SA + axt
	fV = gY
	goto in
PB:
	m.StepsLeft = b - 1
	Fn6691(m, 8474120)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	m.StepsLeft = b - 1
	gZ = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if gZ == 0 {
		goto PB
	}
	SB = 0
	*(*int32)(unsafe.Add(a, uint32(gZ)+12)) = SB
	*(*uint8)(unsafe.Add(a, uint32(gZ)+8)) = uint8(SB)
	*(*int32)(unsafe.Add(a, uint32(gZ)+4)) = kO
	*(*int32)(unsafe.Add(a, uint32(gZ))) = zM
	*(*int32)(unsafe.Add(a, uint32(kO))) = gZ
	*(*int32)(unsafe.Add(a, uint32(zM)+4)) = gZ
	SC = gZ
	SD = SB
	goto NB
NC:
	axz = *(*int32)(unsafe.Add(a, uint32(k)+28))
	a71 = *(*int32)(unsafe.Add(a, uint32(axz)))
	a72 = *(*int32)(unsafe.Add(a, uint32(a71)+216))
	m.StepsLeft = b - 1
	m.T0[a72].(func(*base.Module, int32, int32))(m, axz, axx)
	a = m.M
	b = m.StepsLeft
	goto ND
NE:
	*(*int32)(unsafe.Add(a, uint32(j)+112)) = k
	aBr = -2
	*(*int64)(unsafe.Add(a, uint32(j)+104)) = aBr
	*(*int64)(unsafe.Add(a, uint32(j)+96)) = aBr
	axA = 0
	if SF&8 == axA {
		SH = axA
		goto ip
	}
	goto NF
io:
	*(*int32)(unsafe.Add(a, uint32(j)+112)) = k
	aBq = -2
	*(*int64)(unsafe.Add(a, uint32(j)+104)) = aBq
	*(*int64)(unsafe.Add(a, uint32(j)+96)) = aBq
	SH = 0
	goto ip
NG:
	axG = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = axG
	axH = *(*int32)(unsafe.Add(a, uint32(k)+28))
	a8e = *(*int32)(unsafe.Add(a, uint32(axH)))
	a8f = *(*int32)(unsafe.Add(a, uint32(a8e)+12))
	m.StepsLeft = b - 1
	m.T0[a8f].(func(*base.Module, int32))(m, axH)
	a = m.M
	b = m.StepsLeft
	Tk = axG
	Tl = dB
	Tm = 3
	goto ir
NH:
	axK = *(*int32)(unsafe.Add(a, uint32(k)+28))
	a8k = *(*int32)(unsafe.Add(a, uint32(axK)))
	a8l = *(*int32)(unsafe.Add(a, uint32(a8k)+28))
	m.StepsLeft = b - 1
	m.T0[a8l].(func(*base.Module, int32, int32))(m, axK, j+104)
	a = m.M
	b = m.StepsLeft
	axL = *(*int32)(unsafe.Add(a, uint32(k)+28))
	SI = -1
	SJ = j + 96
	axM = 1
	a8m = *(*int32)(unsafe.Add(a, uint32(axL)))
	a8n = *(*int32)(unsafe.Add(a, uint32(a8m)+204))
	m.StepsLeft = b - 1
	m.T0[a8n].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, axL, SI, SJ, axM, axM, SI)
	a = m.M
	b = m.StepsLeft
	axN = *(*int32)(unsafe.Add(a, uint32(k)+28))
	a8o = *(*int32)(unsafe.Add(a, uint32(axN)))
	a8p = *(*int32)(unsafe.Add(a, uint32(a8o)+84))
	m.StepsLeft = b - 1
	m.T0[a8p].(func(*base.Module, int32, int32, int32, int32))(m, axN, 55296, 56319, SJ)
	a = m.M
	b = m.StepsLeft
	axO = *(*int32)(unsafe.Add(a, uint32(k)+28))
	a8q = *(*int32)(unsafe.Add(a, uint32(axO)))
	a8r = *(*int32)(unsafe.Add(a, uint32(a8q)+16))
	m.StepsLeft = b - 1
	m.T0[a8r].(func(*base.Module, int32, int32))(m, axO, SI)
	a = m.M
	b = m.StepsLeft
	axP = *(*int32)(unsafe.Add(a, uint32(k)+28))
	a8s = *(*int32)(unsafe.Add(a, uint32(axP)))
	a8t = *(*int32)(unsafe.Add(a, uint32(a8s)+188))
	m.StepsLeft = b - 1
	m.T0[a8t].(func(*base.Module, int32, int32))(m, axP, SJ)
	a = m.M
	b = m.StepsLeft
	goto NI
NL:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8618800
	base.Wasm_trap_unreachable()
	for {
	}
PC:
	azr = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = azr
	azs = *(*int32)(unsafe.Add(a, uint32(k)+28))
	a9B = *(*int32)(unsafe.Add(a, uint32(azs)))
	a9C = *(*int32)(unsafe.Add(a, uint32(a9B)+12))
	m.StepsLeft = b - 1
	m.T0[a9C].(func(*base.Module, int32))(m, azs)
	a = m.M
	b = m.StepsLeft
	Tk = azr
	Tl = dB
	Tm = 3
	goto ir
NJ:
	SK = axQ
PD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oW = *(*int32)(unsafe.Add(a, uint32(SK-4)))
	a8v = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if a8v == 1 {
		goto PE
	}
	axS = SK
PF:
	axT = 0
	*(*uint8)(unsafe.Add(a, uint32(oW)+17)) = uint8(axT)
	axU = axS - 4
	*(*int32)(unsafe.Add(a, uint32(j)+132)) = axU
	a8A = int32(*(*uint8)(unsafe.Add(a, uint32(oW)+8)))
	if a8A&1 == axT {
		goto PG
	}
	SL = axU
PH:
	a8F = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if a8F != SL {
		SK = SL
		goto PD
	}
	goto NK
PE:
	axR = *(*int32)(unsafe.Add(a, uint32(k)+1076))
	a8w = *(*int32)(unsafe.Add(a, uint32(axR)+8))
	a8x = *(*int32)(unsafe.Add(a, uint32(axR)+20))
	m.StepsLeft = b - 1
	a8y = Fn3887(m, a8x, 8628224, 22)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4070(m, a8w, oW)
	a = m.M
	b = m.StepsLeft
	a8z = *(*int32)(unsafe.Add(a, uint32(j)+132))
	axS = a8z
	goto PF
PG:
	a8B = *(*int32)(unsafe.Add(a, uint32(oW)))
	a8C = *(*int32)(unsafe.Add(a, uint32(a8B)+12))
	m.StepsLeft = b - 1
	a8D = m.T0[a8C].(func(*base.Module, int32, int32, int32) int32)(m, oW, k, j)
	a = m.M
	b = m.StepsLeft
	if a8D == 1 {
		goto PC
	}
	a8E = *(*int32)(unsafe.Add(a, uint32(j)+132))
	SL = a8E
	goto PH
NM:
	axX = axW
	goto NN
NO:
	*(*int64)(unsafe.Add(a, uint32(j)+248)) = 0
	oY = dB
	goto cG
NQ:
	h2 = 255
	goto NR
NS:
	if ax0 != 0 {
		goto PI
	}
	SP = 16
PJ:
	kR = j + 216
	zO = ax1
	ax2 = dB
	ax3 = dB
	ax4 = dB
PK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8R = *(*int32)(unsafe.Add(a, uint32(kR-16)))
	ax5 = int32(int64(a8R&h2<<(uint(zO)%32)) | int64(ax3))
	*(*int32)(unsafe.Add(a, uint32(j)+248)) = ax5
	a8S = *(*int32)(unsafe.Add(a, uint32(kR-12)))
	ax6 = int32(int64(a8S&h2<<(uint(zO)%32)) | int64(ax2))
	*(*int32)(unsafe.Add(a, uint32(j)+252)) = ax6
	a8T = *(*int32)(unsafe.Add(a, uint32(kR-4)))
	SQ = zO + SP
	zP = int32(int64(a8T&h2<<(uint(SQ)%32)) | int64(ax5))
	*(*int32)(unsafe.Add(a, uint32(j)+248)) = zP
	a8U = *(*int32)(unsafe.Add(a, uint32(kR)))
	SR = int32(int64(a8U&h2<<(uint(SQ)%32)) | int64(ax6))
	*(*int32)(unsafe.Add(a, uint32(j)+252)) = SR
	ax7 = SQ + SP
	SS = ax4 + 2
	if oX&2147483646 != SS {
		kR = kR + 24
		zO = ax7
		ax2 = SR
		ax3 = zP
		ax4 = SS
		goto PK
	}
	if oX&1 == 0 {
		SU = zP
		goto NU
	}
	ST = ax7
	ax8 = SR
	ax9 = zP
	aya = SS
	goto NT
PI:
	SP = 8
	goto PJ
NV:
	oY = 0
	goto cG
NW:
	m.StepsLeft = b - 1
	a82 = Fn2612(m, zQ, 16)
	a = m.M
	b = m.StepsLeft
	SY = a82
	goto NY
NZ:
	zS = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	if zS < 2 {
		goto cI
	}
	ayf = *(*int32)(unsafe.Add(a, uint32(cS)))
	a87 = *(*int32)(unsafe.Add(a, uint32(ayf)+4))
	ayg = a87
	SZ = ayf + 8
	oZ = 1
PL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aBs = *(*int64)(unsafe.Add(a, uint32(SZ)))
	if uint32(ayg+1) < uint32(base.I32_wrap_i64(aBs)) {
		goto PM
	}
	if oZ == zS {
		goto cI
	}
	dC = oZ
	S0 = oZ
PN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(cS)))
	TZ = *(*int64)(unsafe.Add(a, uint32(o0+S0<<3)))
	o1 = base.I32_wrap_i64(int64(uint64(TZ) >> 32))
	o2 = base.I32_wrap_i64(TZ)
	c0 = dC
PO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o3 = c0 << 3
	g0 = c0
	S1 = o0 - 8 + o3
PP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ayi = 0
	if g0 <= ayi {
		kS = ayi
		goto PQ
	}
	aBt = *(*int64)(unsafe.Add(a, uint32(S1)))
	if uint32(o1+1) < uint32(base.I32_wrap_i64(aBt)) {
		goto PR
	}
	ayj = 1
	ayk = g0 - ayj
	if uint32(o2) <= uint32(base.I32_wrap_i64(int64(uint64(aBt)>>32))+ayj) {
		g0 = ayk
		S1 = S1 - 8
		goto PP
	}
	kS = ayk + 1
PQ:
	if c0 == kS {
		goto PS
	}
	ayC = kS << 3
	S6 = o0 + ayC
	S7 = kS + 1
	if c0 == S7 {
		goto PT
	}
	ayH = *(*int32)(unsafe.Add(a, uint32(o3+o0-4)))
	if uint32(o1) < uint32(ayH) {
		goto PU
	}
	ayI = o1
PV:
	ayJ = *(*int32)(unsafe.Add(a, uint32(S6)))
	if uint32(o2) < uint32(ayJ) {
		goto PW
	}
	ayK = ayJ
PX:
	if dC <= c0 {
		goto a8
	}
	o4 = dC - c0
	if c0 <= kS {
		goto PY
	}
	ayZ = 0
	if c0+1 != dC {
		goto PZ
	}
	ay7 = ayZ
P0:
	Ta = 3
	ay8 = ay7 << (uint(Ta) % 32)
	ay9 = *(*int32)(unsafe.Add(a, uint32(cS)))
	bbz = *(*int64)(unsafe.Add(a, uint32(ay9+c0<<(uint(Ta)%32)+ay8)))
	*(*int64)(unsafe.Add(a, uint32(ay8+(ay9+S7<<(uint(Ta)%32))))) = bbz
a8:
	a9e = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int64)(unsafe.Add(a, uint32(a9e+ayC))) = base.I64_extend_i32_u(ayK) | base.I64_extend_i32_u(ayI)<<32
	zX = dC - c0 + kS + 1
iG:
	aza = S0 + 1
	if aza < zS {
		dC = zX
		S0 = aza
		goto PN
	}
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = zX
cI:
	Ah = 0
	*(*int64)(unsafe.Add(a, uint32(j)+168)) = Ah
	*(*int64)(unsafe.Add(a, uint32(j)+160)) = Ah
	*(*int64)(unsafe.Add(a, uint32(j)+152)) = Ah
	*(*int64)(unsafe.Add(a, uint32(j)+144)) = Ah
	h3 = 0
	azb = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if azb != 0 {
		goto P1
	}
	Tc = aye
	Td = h3
	Te = h3
	Tf = h3
	Tg = h3
	Th = h3
	Ti = h3
	Tj = h3
P2:
	a9q = *(*int32)(unsafe.Add(a, uint32(dT)))
	fW = -1
	*(*int32)(unsafe.Add(a, uint32(a9q)+40)) = Tf ^ fW
	a9r = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(a9r)+44)) = Tg ^ fW
	a9s = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(a9s)+48)) = Tj ^ fW
	a9t = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(a9t)+52)) = Ti ^ fW
	a9u = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(a9u)+56)) = Th ^ fW
	a9v = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(a9v)+60)) = Te ^ fW
	a9w = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(a9w)+64)) = Td ^ fW
	a9x = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(a9x)+68)) = Tc ^ fW
	if oY|base.B2i32(Tc&Td&Te&Th&Ti&Tj&Tg&Tf != fW) != 0 {
		goto N0
	}
	goto ac
PM:
	ayh = oZ + 1
	if zS != ayh {
		ayg = base.I32_wrap_i64(int64(uint64(aBs) >> 32))
		SZ = SZ + 8
		oZ = ayh
		goto PL
	}
	goto cI
PR:
	c0 = g0 - 1
	goto PO
PS:
	if c0 < dC {
		goto P3
	}
	ayB = o0
P4:
	*(*int64)(unsafe.Add(a, uint32(ayB+c0<<3))) = TZ
	zX = dC + 1
	goto iG
P3:
	S2 = dC - c0
	S3 = S2 & 3
	if S3 != 0 {
		goto P5
	}
	S5 = S2
P6:
	if uint32(c0-dC) <= 4294967292 {
		goto P7
	}
P8:
	a9d = *(*int32)(unsafe.Add(a, uint32(cS)))
	ayB = a9d
	goto P4
P5:
	ayl = S3
	S4 = dC << 3
P9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a88 = *(*int32)(unsafe.Add(a, uint32(cS)))
	aym = a88 + S4
	ayn = 8
	bbp = *(*int64)(unsafe.Add(a, uint32(aym-ayn)))
	*(*int64)(unsafe.Add(a, uint32(aym))) = bbp
	ayo = ayl - 1
	if ayo != 0 {
		ayl = ayo
		S4 = S4 - ayn
		goto P9
	}
	S5 = S2 - S3
	goto P6
P7:
	ayp = 3
	ayq = S5 + 4
	kT = S5<<(uint(ayp)%32) + c0<<(uint(ayp)%32) - 32
Qa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a89 = *(*int32)(unsafe.Add(a, uint32(cS)))
	ayr = a89 + kT
	ays = 32
	ayt = 24
	bbq = *(*int64)(unsafe.Add(a, uint32(ayr+ayt)))
	*(*int64)(unsafe.Add(a, uint32(ayr+ays))) = bbq
	a9a = *(*int32)(unsafe.Add(a, uint32(cS)))
	ayu = a9a + kT
	ayv = 16
	bbr = *(*int64)(unsafe.Add(a, uint32(ayu+ayv)))
	*(*int64)(unsafe.Add(a, uint32(ayu+ayt))) = bbr
	a9b = *(*int32)(unsafe.Add(a, uint32(cS)))
	ayw = a9b + kT
	ayx = 8
	bbs = *(*int64)(unsafe.Add(a, uint32(ayw+ayx)))
	*(*int64)(unsafe.Add(a, uint32(ayw+ayv))) = bbs
	a9c = *(*int32)(unsafe.Add(a, uint32(cS)))
	ayy = a9c + kT
	bbt = *(*int64)(unsafe.Add(a, uint32(ayy)))
	*(*int64)(unsafe.Add(a, uint32(ayy+ayx))) = bbt
	ayz = 4
	ayA = ayq - ayz
	if ayz < ayA {
		ayq = ayA
		kT = kT - ays
		goto Qa
	}
	goto P8
PT:
	aBu = *(*int64)(unsafe.Add(a, uint32(S6)))
	ayD = base.I32_wrap_i64(int64(uint64(aBu) >> 32))
	if uint32(ayD) < uint32(o1) {
		goto Qb
	}
	ayE = ayD
Qc:
	ayF = base.I32_wrap_i64(aBu)
	if uint32(o2) < uint32(ayF) {
		goto Qd
	}
	ayG = ayF
Qe:
	*(*int64)(unsafe.Add(a, uint32(S6))) = base.I64_extend_i32_u(ayE)<<32 | base.I64_extend_i32_u(ayG)
	zX = dC
	goto iG
Qb:
	ayE = o1
	goto Qc
Qd:
	ayG = o2
	goto Qe
PU:
	ayI = ayH
	goto PV
PW:
	ayK = o2
	goto PX
PY:
	if o4&1 != 0 {
		goto Qf
	}
	S8 = o4
Qg:
	if dC == c0+1 {
		goto a8
	}
	ayP = S8 << 3
	ayQ = 0
	if ayQ < g0 {
		goto Qh
	}
	ayR = ayQ
Qi:
	zT = ayP + ayR<<3
	zU = ayP + o3 - 8
	ayS = S8 + 2
Qj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ayT = *(*int32)(unsafe.Add(a, uint32(cS)))
	bbv = *(*int64)(unsafe.Add(a, uint32(zU+ayT)))
	*(*int64)(unsafe.Add(a, uint32(ayT+zT))) = bbv
	ayU = *(*int32)(unsafe.Add(a, uint32(cS)))
	ayV = 8
	bbw = *(*int64)(unsafe.Add(a, uint32(zU+ayU-ayV)))
	*(*int64)(unsafe.Add(a, uint32(ayU+zT-ayV))) = bbw
	ayW = 16
	ayX = 2
	ayY = ayS - ayX
	if ayX < ayY {
		zT = zT - ayW
		zU = zU - ayW
		ayS = ayY
		goto Qj
	}
	goto a8
Qf:
	ayL = o4 - 1
	ayM = 3
	ayN = ayL << (uint(ayM) % 32)
	ayO = *(*int32)(unsafe.Add(a, uint32(cS)))
	bbu = *(*int64)(unsafe.Add(a, uint32(ayO+o3+ayN)))
	*(*int64)(unsafe.Add(a, uint32(ayN+(ayO+S7<<(uint(ayM)%32))))) = bbu
	S8 = ayL
	goto Qg
Qh:
	ayR = g0
	goto Qi
PZ:
	ay0 = 0
	if ay0 < g0 {
		goto Qk
	}
	ay1 = ay0
Ql:
	ay2 = ayZ
	zV = ay1<<3 + 16
	zW = o3
Qm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay3 = *(*int32)(unsafe.Add(a, uint32(cS)))
	ay4 = 8
	bbx = *(*int64)(unsafe.Add(a, uint32(ay3+zW)))
	*(*int64)(unsafe.Add(a, uint32(ay3+zV-ay4))) = bbx
	ay5 = *(*int32)(unsafe.Add(a, uint32(cS)))
	bby = *(*int64)(unsafe.Add(a, uint32(ay5+zW+ay4)))
	*(*int64)(unsafe.Add(a, uint32(ay5+zV))) = bby
	ay6 = 16
	S9 = ay2 + 2
	if o4&-2 != S9 {
		ay2 = S9
		zV = zV + ay6
		zW = zW + ay6
		goto Qm
	}
	if o4&1 == 0 {
		goto a8
	}
	ay7 = S9
	goto P0
Qk:
	ay1 = g0
	goto Ql
P1:
	azc = *(*int32)(unsafe.Add(a, uint32(j)+184))
	zY = azc
Qn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(zY)))
	azd = 255
	aze = *(*int32)(unsafe.Add(a, uint32(zY)+4))
	if uint32(azd) <= uint32(aze) {
		goto Qo
	}
	o5 = aze
Qp:
	if uint32(o5) < uint32(h4) {
		goto iH
	}
	if (o5+h4)&1 == 0 {
		goto Qq
	}
	azh = h4
Qr:
	if h4 == o5 {
		goto iH
	}
	o6 = azh
Qs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	azi = j + 144
	azj = 3
	azk = 28
	azl = azi + int32(uint32(o6)>>(uint(azj)%32))&azk
	a9g = *(*int32)(unsafe.Add(a, uint32(azl)))
	Tb = 1
	*(*int32)(unsafe.Add(a, uint32(azl))) = int32(int64(a9g) | int64(Tb<<(uint(o6)%32)))
	azm = o6 + Tb
	azn = azi + int32(uint32(azm)>>(uint(azj)%32))&azk
	a9h = *(*int32)(unsafe.Add(a, uint32(azn)))
	*(*int32)(unsafe.Add(a, uint32(azn))) = int32(int64(a9h) | int64(Tb<<(uint(azm)%32)))
	azo = o6 + 2
	if o5+1 != azo {
		o6 = azo
		goto Qs
	}
iH:
	azp = zY + 8
	if azp != azc+azb<<3 {
		zY = azp
		goto Qn
	}
	a9i = *(*int32)(unsafe.Add(a, uint32(j)+164))
	a9j = *(*int32)(unsafe.Add(a, uint32(j)+160))
	a9k = *(*int32)(unsafe.Add(a, uint32(j)+156))
	a9l = *(*int32)(unsafe.Add(a, uint32(j)+152))
	a9m = *(*int32)(unsafe.Add(a, uint32(j)+148))
	a9n = *(*int32)(unsafe.Add(a, uint32(j)+144))
	a9o = *(*int32)(unsafe.Add(a, uint32(j)+168))
	a9p = *(*int32)(unsafe.Add(a, uint32(j)+172))
	Tc = a9p
	Td = a9o
	Te = a9i
	Tf = a9n
	Tg = a9m
	Th = a9j
	Ti = a9k
	Tj = a9l
	goto P2
Qo:
	o5 = azd
	goto Qp
Qq:
	azf = j + 144 + int32(uint32(h4)>>3)&28
	a9f = *(*int32)(unsafe.Add(a, uint32(azf)))
	azg = 1
	*(*int32)(unsafe.Add(a, uint32(azf))) = int32(int64(a9f) | int64(azg<<(uint(h4)%32)))
	azh = h4 + azg
	goto Qr
N1:
	azx = azv
	goto N2
N3:
	azG = azA
	azH = azz + 16
	goto N9
N5:
	Tp = To
	azC = Tn
	goto N8
N6:
	kV = 0
	goto a6
N7:
	kV = 0
	goto a6
Oa:
	azJ = 4
	goto Ob
Oc:
	Tq = a9R
	goto Od
Oe:
	azO = *(*int32)(unsafe.Add(a, uint32(ab)+3152))
	if azO != 4 {
		goto Qt
	}
Qu:
	azP = *(*int32)(unsafe.Add(a, uint32(ab)+2660))
	if azP != ab+2672 {
		goto Qv
	}
Qw:
	azQ = *(*int32)(unsafe.Add(a, uint32(ab)+2156))
	if azQ != ab+2168 {
		goto Qx
	}
Qy:
	dp = ab + 1312
	azR = *(*int32)(unsafe.Add(a, uint32(dp)+828))
	if azR != 8 {
		goto Qz
	}
QA:
	azS = *(*int32)(unsafe.Add(a, uint32(dp)+816))
	if azS != 4 {
		goto QB
	}
QC:
	azT = *(*int32)(unsafe.Add(a, uint32(dp)+804))
	if azT != 4 {
		goto QD
	}
QE:
	azU = *(*int32)(unsafe.Add(a, uint32(dp)+792))
	if azU != 8 {
		goto QF
	}
QG:
	azV = *(*int32)(unsafe.Add(a, uint32(dp)+780))
	if azV != 16 {
		goto QH
	}
QI:
	azW = *(*int32)(unsafe.Add(a, uint32(dp)+768))
	if azW != 8 {
		goto QJ
	}
QK:
	m.StepsLeft = b - 1
	Fn4726(m, ab+1408)
	a = m.M
	b = m.StepsLeft
	azX = *(*int32)(unsafe.Add(a, uint32(dp)+80))
	if azX != 4 {
		goto QL
	}
QM:
	azY = *(*int32)(unsafe.Add(a, uint32(dp)+64))
	if azY != 0 {
		goto QN
	}
QO:
	azZ = *(*int32)(unsafe.Add(a, uint32(dp)+40))
	if azZ != 4 {
		goto QP
	}
QQ:
	az0 = *(*int32)(unsafe.Add(a, uint32(dp)+28))
	if az0 != 4 {
		goto QR
	}
QS:
	az1 = *(*int32)(unsafe.Add(a, uint32(dp)+16))
	if az1 != 1 {
		goto QT
	}
QU:
	Ts = *(*int32)(unsafe.Add(a, uint32(dp)))
	az2 = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if az2 != 0 {
		goto QV
	}
	Tt = Ts
QW:
	if Tt != 28 {
		goto QX
	}
QY:
	goto Of
Qt:
	m.StepsLeft = b - 1
	Fn1062(m, azO)
	a = m.M
	b = m.StepsLeft
	goto Qu
Qv:
	m.StepsLeft = b - 1
	Fn1062(m, azP)
	a = m.M
	b = m.StepsLeft
	goto Qw
Qx:
	m.StepsLeft = b - 1
	Fn1062(m, azQ)
	a = m.M
	b = m.StepsLeft
	goto Qy
Qz:
	m.StepsLeft = b - 1
	Fn1062(m, azR)
	a = m.M
	b = m.StepsLeft
	goto QA
QB:
	m.StepsLeft = b - 1
	Fn1062(m, azS)
	a = m.M
	b = m.StepsLeft
	goto QC
QD:
	m.StepsLeft = b - 1
	Fn1062(m, azT)
	a = m.M
	b = m.StepsLeft
	goto QE
QF:
	m.StepsLeft = b - 1
	Fn1062(m, azU)
	a = m.M
	b = m.StepsLeft
	goto QG
QH:
	m.StepsLeft = b - 1
	Fn1062(m, azV)
	a = m.M
	b = m.StepsLeft
	goto QI
QJ:
	m.StepsLeft = b - 1
	Fn1062(m, azW)
	a = m.M
	b = m.StepsLeft
	goto QK
QL:
	m.StepsLeft = b - 1
	Fn1062(m, azX)
	a = m.M
	b = m.StepsLeft
	goto QM
QN:
	m.StepsLeft = b - 1
	Fn1062(m, azY)
	a = m.M
	b = m.StepsLeft
	goto QO
QP:
	m.StepsLeft = b - 1
	Fn1062(m, azZ)
	a = m.M
	b = m.StepsLeft
	goto QQ
QR:
	m.StepsLeft = b - 1
	Fn1062(m, az0)
	a = m.M
	b = m.StepsLeft
	goto QS
QT:
	m.StepsLeft = b - 1
	Fn1062(m, az1)
	a = m.M
	b = m.StepsLeft
	goto QU
QV:
	z0 = Ts
QZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az3 = *(*int32)(unsafe.Add(a, uint32(z0)))
	if az3 != z0+12 {
		goto Q0
	}
Q1:
	az4 = z0 + 28
	if uint32(az4) < uint32(Ts+az2*28) {
		z0 = az4
		goto QZ
	}
	a9W = *(*int32)(unsafe.Add(a, uint32(dp)))
	Tt = a9W
	goto QW
Q0:
	m.StepsLeft = b - 1
	Fn1062(m, az3)
	a = m.M
	b = m.StepsLeft
	goto Q1
QX:
	m.StepsLeft = b - 1
	Fn1062(m, Tt)
	a = m.M
	b = m.StepsLeft
	goto QY
Og:
	a9Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(a9Y+164))) = 0
	goto Oh
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(bf)))
	az5 = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = az5
	az6 = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = az5
	az7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = az6
	if az7 != 0 {
		goto Q2
	}
	az8 = az6
Q3:
	if az8 == 0 {
		goto Q4
	}
Q5:
	a95 = *(*int32)(unsafe.Add(a, uint32(bf)+36))
	a96 = *(*int32)(unsafe.Add(a, uint32(o9)+8))
	*(*int32)(unsafe.Add(a, uint32(bf)+36)) = a95 + (o9 - a96)
	*(*int32)(unsafe.Add(a, uint32(o8)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, o9)
	a = m.M
	b = m.StepsLeft
	a97 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if a97 != 0 {
		goto iv
	}
	goto Oi
Q2:
	m.StepsLeft = b - 1
	Fn2133(m, az7)
	a = m.M
	b = m.StepsLeft
	a94 = *(*int32)(unsafe.Add(a, uint32(bf)))
	az8 = a94
	goto Q3
Q4:
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = 0
	goto Q5
Oj:
	pa = bf + 8
Q6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	az9 = 0
	*(*int32)(unsafe.Add(a, uint32(pa))) = az9
	aAa = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = az9
	aAb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = aAa
	if aAb != 0 {
		goto Q7
	}
	aAc = aAa
Q8:
	if aAc == 0 {
		goto Q9
	}
Ra:
	baa = *(*int32)(unsafe.Add(a, uint32(bf)+36))
	bab = *(*int32)(unsafe.Add(a, uint32(pb)+8))
	*(*int32)(unsafe.Add(a, uint32(bf)+36)) = baa + (pb - bab)
	*(*int32)(unsafe.Add(a, uint32(o8)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, pb)
	a = m.M
	b = m.StepsLeft
	bac = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if bac != 0 {
		goto Q6
	}
	goto Ok
Q7:
	m.StepsLeft = b - 1
	Fn2133(m, aAb)
	a = m.M
	b = m.StepsLeft
	a99 = *(*int32)(unsafe.Add(a, uint32(pa)))
	aAc = a99
	goto Q8
Q9:
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = 0
	goto Ra
Ol:
	pc = bf + 16
Rb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	aAd = 0
	*(*int32)(unsafe.Add(a, uint32(pc))) = aAd
	aAe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = aAd
	aAf = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = aAe
	if aAf != 0 {
		goto Rc
	}
	aAg = aAe
Rd:
	if aAg == 0 {
		goto Re
	}
Rf:
	baf = *(*int32)(unsafe.Add(a, uint32(bf)+36))
	bag = *(*int32)(unsafe.Add(a, uint32(pd)+8))
	*(*int32)(unsafe.Add(a, uint32(bf)+36)) = baf + (pd - bag)
	*(*int32)(unsafe.Add(a, uint32(o8)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, pd)
	a = m.M
	b = m.StepsLeft
	bah = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if bah != 0 {
		goto Rb
	}
	goto Om
Rc:
	m.StepsLeft = b - 1
	Fn2133(m, aAf)
	a = m.M
	b = m.StepsLeft
	bae = *(*int32)(unsafe.Add(a, uint32(pc)))
	aAg = bae
	goto Rd
Re:
	*(*int32)(unsafe.Add(a, uint32(bf)+20)) = 0
	goto Rf
On:
	aAi = 0
	bai = m.G0
	aAj = 16
	Tu = bai - aAj
	m.G0 = Tu
	*(*int32)(unsafe.Add(a, uint32(Tu)+12)) = aAi
	m.StepsLeft = b - 1
	Fn6549(m, dA, 8496258, 1, aAi)
	a = m.M
	b = m.StepsLeft
	m.G0 = Tu + aAj
	kX = ab
	kY = aAh
	kZ = kG
	k0 = kH
	k1 = kI
	k2 = kJ
	goto a7
Ps:
	*(*int32)(unsafe.Add(a, uint32(dA)+1100)) = 4
	goto Pt
Oo:
	bal = *(*int32)(unsafe.Add(a, uint32(Tw)))
	bam = *(*int32)(unsafe.Add(a, uint32(bal)+4))
	m.StepsLeft = b - 1
	m.T0[bam].(func(*base.Module, int32))(m, Tw)
	a = m.M
	b = m.StepsLeft
	goto Op
Oq:
	Tx = *(*int32)(unsafe.Add(a, uint32(eV)+20))
	if Tx != 0 {
		goto Rg
	}
Rh:
	Ty = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	if Ty != 0 {
		goto Ri
	}
Rj:
	dh = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = 0
	if dh != 0 {
		goto Rk
	}
Rl:
	TD = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	if TD != 0 {
		goto Rm
	}
Rn:
	m.StepsLeft = b - 1
	Fn1062(m, eV)
	a = m.M
	b = m.StepsLeft
	goto Or
Rg:
	*(*int32)(unsafe.Add(a, uint32(eV)+24)) = Tx
	m.StepsLeft = b - 1
	Fn1062(m, Tx)
	a = m.M
	b = m.StepsLeft
	goto Rh
Ri:
	*(*int32)(unsafe.Add(a, uint32(eV)+12)) = Ty
	m.StepsLeft = b - 1
	Fn1062(m, Ty)
	a = m.M
	b = m.StepsLeft
	goto Rj
Rk:
	Tz = *(*int32)(unsafe.Add(a, uint32(dh)+76))
	if Tz != 0 {
		goto Ro
	}
Rp:
	aAn = *(*int32)(unsafe.Add(a, uint32(dh)+64))
	if aAn != 0 {
		goto Rq
	}
Rr:
	aAp = *(*int32)(unsafe.Add(a, uint32(dh)+56))
	*(*int32)(unsafe.Add(a, uint32(dh)+56)) = 0
	if aAp != 0 {
		goto Rs
	}
Rt:
	aAq = *(*int32)(unsafe.Add(a, uint32(dh)+44))
	if aAq != 0 {
		goto Ru
	}
Rv:
	aAs = *(*int32)(unsafe.Add(a, uint32(dh)+36))
	*(*int32)(unsafe.Add(a, uint32(dh)+36)) = 0
	if aAs != 0 {
		goto Rw
	}
Rx:
	TB = *(*int32)(unsafe.Add(a, uint32(dh)+24))
	if TB != 0 {
		goto Ry
	}
Rz:
	aAt = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	if aAt != 0 {
		goto RA
	}
RB:
	aAv = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = 0
	if aAv != 0 {
		goto RC
	}
RD:
	m.StepsLeft = b - 1
	Fn1062(m, dh)
	a = m.M
	b = m.StepsLeft
	goto Rl
Ro:
	*(*int32)(unsafe.Add(a, uint32(dh)+80)) = Tz
	m.StepsLeft = b - 1
	Fn1062(m, Tz)
	a = m.M
	b = m.StepsLeft
	goto Rp
Rq:
	pe = aAn
RE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aAo = *(*int32)(unsafe.Add(a, uint32(pe)))
	TA = *(*int32)(unsafe.Add(a, uint32(pe)+12))
	if TA != 0 {
		goto RF
	}
RG:
	m.StepsLeft = b - 1
	Fn1062(m, pe)
	a = m.M
	b = m.StepsLeft
	if aAo != 0 {
		pe = aAo
		goto RE
	}
	goto Rr
RF:
	*(*int32)(unsafe.Add(a, uint32(pe)+16)) = TA
	m.StepsLeft = b - 1
	Fn1062(m, TA)
	a = m.M
	b = m.StepsLeft
	goto RG
Rs:
	m.StepsLeft = b - 1
	Fn1062(m, aAp)
	a = m.M
	b = m.StepsLeft
	goto Rt
Ru:
	z1 = aAq
RH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aAr = *(*int32)(unsafe.Add(a, uint32(z1)))
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)+16))
	if z2 != 0 {
		goto RI
	}
RJ:
	m.StepsLeft = b - 1
	Fn1062(m, z1)
	a = m.M
	b = m.StepsLeft
	if aAr != 0 {
		z1 = aAr
		goto RH
	}
	goto Rv
RI:
	ban = *(*int32)(unsafe.Add(a, uint32(z2)))
	m.StepsLeft = b - 1
	Fn4073(m, ban)
	a = m.M
	b = m.StepsLeft
	bao = *(*int32)(unsafe.Add(a, uint32(z2)+4))
	m.StepsLeft = b - 1
	Fn4073(m, bao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, z2)
	a = m.M
	b = m.StepsLeft
	goto RJ
Rw:
	m.StepsLeft = b - 1
	Fn1062(m, aAs)
	a = m.M
	b = m.StepsLeft
	goto Rx
Ry:
	*(*int32)(unsafe.Add(a, uint32(dh)+28)) = TB
	m.StepsLeft = b - 1
	Fn1062(m, TB)
	a = m.M
	b = m.StepsLeft
	goto Rz
RA:
	TC = aAt
RK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aAu = *(*int32)(unsafe.Add(a, uint32(TC)))
	m.StepsLeft = b - 1
	Fn1062(m, TC)
	a = m.M
	b = m.StepsLeft
	if aAu != 0 {
		TC = aAu
		goto RK
	}
	goto RB
RC:
	m.StepsLeft = b - 1
	Fn1062(m, aAv)
	a = m.M
	b = m.StepsLeft
	goto RD
Rm:
	bap = *(*int32)(unsafe.Add(a, uint32(TD)))
	baq = *(*int32)(unsafe.Add(a, uint32(bap)+4))
	m.StepsLeft = b - 1
	m.T0[baq].(func(*base.Module, int32))(m, TD)
	a = m.M
	b = m.StepsLeft
	goto Rn
Os:
	z3 = *(*int32)(unsafe.Add(a, uint32(pf)+4))
	if z3 != 0 {
		goto RL
	}
RM:
	m.StepsLeft = b - 1
	Fn1062(m, pf)
	a = m.M
	b = m.StepsLeft
	goto Ot
RL:
	bar = *(*int32)(unsafe.Add(a, uint32(z3)))
	m.StepsLeft = b - 1
	Fn4237(m, pf, bar)
	a = m.M
	b = m.StepsLeft
	bas = *(*int32)(unsafe.Add(a, uint32(z3)+4))
	m.StepsLeft = b - 1
	Fn4237(m, pf, bas)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, z3)
	a = m.M
	b = m.StepsLeft
	goto RM
Ou:
	z4 = *(*int32)(unsafe.Add(a, uint32(pg)+4))
	if z4 != 0 {
		goto RN
	}
RO:
	m.StepsLeft = b - 1
	Fn1062(m, pg)
	a = m.M
	b = m.StepsLeft
	goto Ov
RN:
	bat = *(*int32)(unsafe.Add(a, uint32(z4)))
	m.StepsLeft = b - 1
	Fn4238(m, pg, bat)
	a = m.M
	b = m.StepsLeft
	bau = *(*int32)(unsafe.Add(a, uint32(z4)+4))
	m.StepsLeft = b - 1
	Fn4238(m, pg, bau)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, z4)
	a = m.M
	b = m.StepsLeft
	goto RO
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pi = *(*int32)(unsafe.Add(a, uint32(bg)))
	aAw = 0
	*(*int32)(unsafe.Add(a, uint32(bg))) = aAw
	aAx = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = aAw
	aAy = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = aAx
	if aAy != 0 {
		goto RP
	}
	aAz = aAx
RQ:
	if aAz == 0 {
		goto RR
	}
RS:
	baB = *(*int32)(unsafe.Add(a, uint32(bg)+36))
	baC = *(*int32)(unsafe.Add(a, uint32(pi)+8))
	*(*int32)(unsafe.Add(a, uint32(bg)+36)) = baB + (pi - baC)
	*(*int32)(unsafe.Add(a, uint32(ph)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, pi)
	a = m.M
	b = m.StepsLeft
	baD = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if baD != 0 {
		goto cW
	}
	goto j5
RP:
	m.StepsLeft = b - 1
	Fn2133(m, aAy)
	a = m.M
	b = m.StepsLeft
	baA = *(*int32)(unsafe.Add(a, uint32(bg)))
	aAz = baA
	goto RQ
RR:
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = 0
	goto RS
j6:
	pj = bg + 8
RT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	aAA = 0
	*(*int32)(unsafe.Add(a, uint32(pj))) = aAA
	aAB = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = aAA
	aAC = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = aAB
	if aAC != 0 {
		goto RU
	}
	aAD = aAB
RV:
	if aAD == 0 {
		goto RW
	}
RX:
	baG = *(*int32)(unsafe.Add(a, uint32(bg)+36))
	baH = *(*int32)(unsafe.Add(a, uint32(pk)+8))
	*(*int32)(unsafe.Add(a, uint32(bg)+36)) = baG + (pk - baH)
	*(*int32)(unsafe.Add(a, uint32(ph)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, pk)
	a = m.M
	b = m.StepsLeft
	baI = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if baI != 0 {
		goto RT
	}
	goto j7
RU:
	m.StepsLeft = b - 1
	Fn2133(m, aAC)
	a = m.M
	b = m.StepsLeft
	baF = *(*int32)(unsafe.Add(a, uint32(pj)))
	aAD = baF
	goto RV
RW:
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = 0
	goto RX
j8:
	pl = bg + 16
RY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	aAE = 0
	*(*int32)(unsafe.Add(a, uint32(pl))) = aAE
	aAF = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = aAE
	aAG = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = aAF
	if aAG != 0 {
		goto RZ
	}
	aAH = aAF
R0:
	if aAH == 0 {
		goto R1
	}
R2:
	baL = *(*int32)(unsafe.Add(a, uint32(bg)+36))
	baM = *(*int32)(unsafe.Add(a, uint32(pm)+8))
	*(*int32)(unsafe.Add(a, uint32(bg)+36)) = baL + (pm - baM)
	*(*int32)(unsafe.Add(a, uint32(ph)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, pm)
	a = m.M
	b = m.StepsLeft
	baN = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	if baN != 0 {
		goto RY
	}
	goto j9
RZ:
	m.StepsLeft = b - 1
	Fn2133(m, aAG)
	a = m.M
	b = m.StepsLeft
	baK = *(*int32)(unsafe.Add(a, uint32(pl)))
	aAH = baK
	goto R0
R1:
	*(*int32)(unsafe.Add(a, uint32(bg)+20)) = 0
	goto R2
kc:
	baS = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	aAJ = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(baS))) = aAJ
	baT = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	*(*int32)(unsafe.Add(a, uint32(aAJ)+4)) = baT
	m.StepsLeft = b - 1
	Fn1062(m, g2)
	a = m.M
	b = m.StepsLeft
	aAK = pn - TI
	if aAK != 0 {
		pn = aAK
		goto kb
	}
	goto an
kf:
	baY = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	aAM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(baY))) = aAM
	baZ = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	*(*int32)(unsafe.Add(a, uint32(aAM)+4)) = baZ
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(cL))) = cL
	aAN = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	if aAN != 0 {
		goto R3
	}
R4:
	ba1 = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+8)))
	if ba1 != 0 {
		goto iI
	}
	TP = *(*int32)(unsafe.Add(a, uint32(cL)))
	if TP == cL {
		goto iI
	}
	ba2 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	*(*int32)(unsafe.Add(a, uint32(ba2))) = TP
	ba3 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	*(*int32)(unsafe.Add(a, uint32(TP)+4)) = ba3
iI:
	m.StepsLeft = b - 1
	Fn1062(m, cL)
	a = m.M
	b = m.StepsLeft
	aAS = po - TN
	if aAS != 0 {
		po = aAS
		goto ke
	}
	goto ao
R3:
	aAO = 0
	Aa = cL + 16
	aAP = aAN
R5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aAQ = *(*int32)(unsafe.Add(a, uint32(Aa)))
	*(*int32)(unsafe.Add(a, uint32(Aa))) = 0
	if aAQ != 0 {
		goto R6
	}
	TO = aAP
R7:
	aAR = aAO + 1
	if uint32(aAR) < uint32(TO) {
		aAO = aAR
		Aa = Aa + 4
		aAP = TO
		goto R5
	}
	goto R4
R6:
	m.StepsLeft = b - 1
	Fn1062(m, aAQ)
	a = m.M
	b = m.StepsLeft
	ba0 = *(*int32)(unsafe.Add(a, uint32(z9)))
	TO = ba0
	goto R7
kh:
	m.StepsLeft = b - 1
	Fn1062(m, aAW)
	a = m.M
	b = m.StepsLeft
	goto ki
}
func Fn3985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cM, c, d, cN, be, cO, X, cP, cQ, cR, cS, bf, cT, ag, bg int32
	var cU, cV, cW, N, cX, cY, cZ, c0, c1, c2, h, c3, c4, bh, bi, bj int32
	var Y, bk, c5, c6, bl, bm, c7, c8, c9, bn, av, da, db, dc, bo, dd int32
	var de, df, dg, bp, dh, bq, br, bs, aw, di, dj, dk, dl, dm, dn, O int32
	var do, n, dp, dq, ah, bt, ax, o, bu, dr, bv, ay, ds, bw, dt, e int32
	var ai, P, bx, du, az, dv, dw, by, dx, dy, dz, dA, dB, dC, aA, bz int32
	var bA, bB, dD, dE, dF, bC, dG, D, bD, aj, Z, bE, dH, dI, bF, dJ int32
	var dK, aB, dL, dM, dN, dO, dP, bG, dQ, dR, dS, bH, dT, p, bI, dU int32
	var bJ, E, dV, f, ak, Q, bK, dW, aC, dX, dY, bL, dZ, d0, d1, d2 int32
	var d3, d4, aD, bM, bN, bO, d5, d6, d7, bP, d8, F, bQ, al, aa, bR int32
	var d9, ea, bS, eb, ec, aE, ed, ee, ef, eg, eh, bT, ei, ej, ek, bU int32
	var el, q, bV, em, bW, bX, G, r, u, v, w, ab, aF, en, aG, j int32
	var x, bY, eo, bZ, aH, ep, b0, eq, g, am, R, b1, er, aI, es, et int32
	var b2, eu, ev, ew, ex, ey, ez, aJ, b3, b4, b5, eA, eB, eC, b6, eD int32
	var H, b7, an, ac, b8, eE, eF, b9, eG, eH, aK, eI, eJ, eK, eL, eM int32
	var ca, eN, eO, eP, cb, eQ, s, cc, eR, aL, eS, eT, eU, cd, aM, aN int32
	var ad, eV, ce, ao, eW, eX, ap, aO, aP, aQ, eY, eZ, aR, I, e0, aS int32
	var aT, e1, cf, l, ae, e2, cg, aU, e3, ch, ci, e4, cj, ck, aV, aW int32
	var cl, e5, e6, aX, S, cm, e7, aY, e8, aq, ar, e9, fa, T, as, aZ int32
	var a0, a1, fb, fc, fd, U, fe, ff, fg, fh, fi, J, fj, fk, fl, cn int32
	var fm, fn, fo, fp, fq, V, fr, co, fs, ft, fu, fv, fw, fx, t, at int32
	var cp, cq, cr, a2, cs, ct, cu, au, fy, fz, a3, a4, fA, cv, a5, cw int32
	var cx, fB, fC, fD, fE, W, a6, fF, a7, i, cy, fG, cz, a8, fH, cA int32
	var cB, fI, fJ, cC, fK, cD, a9, fL, cE, ba, cF, bb, cG, K, bc, cH int32
	var fM, bd, cI, fN, cJ, y, fO, fP, L, cK, fQ, fR, fS, fT, fU, cL int32
	var fV, fW, af int32
	var z, A, B, C int64
	_, _, _, _ = cP, cQ, cR, cS
	k = 0
	cM = m.G0
	c = cM - 144
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if cN == 1 {
		goto O
	}
P:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bf == 0 {
		ag = k
		goto y
	}
	if l3 == 0 {
		goto Q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = base.B2i32(cT != 0)
y:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bg&4 != 0 {
		goto z
	}
	if l3 == 0 {
		goto R
	}
S:
	if ag != 0 {
		goto T
	}
U:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = z
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(N)
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = z
	*(*uint16)(unsafe.Add(a, uint32(c)+108)) = uint16(N)
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = z
	*(*uint16)(unsafe.Add(a, uint32(c)+120)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = z
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	cX = 100
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(cX)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	cY = *(*int32)(unsafe.Add(a, uint32(l2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	m.StepsLeft = b - 1
	c0 = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, l2, l1, c+40)
	a = m.M
	b = m.StepsLeft
	af = c0
l:
	m.G0 = c + 144
	m.StepsLeft = b
	return af
O:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	cO = *(*int32)(unsafe.Add(a, uint32(be)+8))
	X = *(*int32)(unsafe.Add(a, uint32(be)+20))
	m.StepsLeft = b - 1
	cP = Fn3887(m, X, 8623587, 18)
	a = m.M
	b = m.StepsLeft
	if l3&1 == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	cR = Fn3887(m, X, 8434547, 7)
	a = m.M
	b = m.StepsLeft
W:
	m.StepsLeft = b - 1
	cS = Fn3887(m, X, 8629113, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4072(m, cO, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, X)
	a = m.M
	b = m.StepsLeft
	goto P
V:
	m.StepsLeft = b - 1
	cQ = Fn3887(m, X, 8480095, 4)
	a = m.M
	b = m.StepsLeft
	goto W
Q:
	ag = 1
	goto y
X:
	m.StepsLeft = b - 1
	Fn155(m, 8453963)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	if l3|base.B2i32(bg&24 == 0) != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+44))
	m.StepsLeft = b - 1
	h = m.T0[c2].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bh = *(*int32)(unsafe.Add(a, uint32(c4)))
	if h != bh {
		goto Y
	}
	av = k
Z:
	da = *(*int32)(unsafe.Add(a, uint32(h)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+84))
	m.StepsLeft = b - 1
	dc = m.T0[db].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	if dc != 0 {
		goto aa
	}
	bo = av
ab:
	if bo != 1 {
		goto a
	}
	dd = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if dd != 1 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(h)+58)))
	if df == 1 {
		goto ac
	}
	m.StepsLeft = b - 1
	bp = Fn3987(m, h)
	a = m.M
	b = m.StepsLeft
	dh = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+58)) = uint8(dh)
	*(*uint8)(unsafe.Add(a, uint32(h)+59)) = uint8(bp)
	bq = bp
ad:
	br = de & 16
	switch bq&255 - 1 {
	case 0, 1, 3:
		goto ae
	case 2:
		goto af
	default:
	}
a:
	if l3 != 0 {
		goto A
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dj == 0 {
		goto A
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+220))
	m.StepsLeft = b - 1
	m.T0[dl].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
A:
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	m.StepsLeft = b - 1
	dn = Fn3983(m, l0, c+32, dm)
	a = m.M
	b = m.StepsLeft
	G = l1 + 1084
	r = dn
	u = 0
	v = k
	w = 1
h:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	if r < ab {
		goto ag
	}
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	en = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	j = 0
	x = k
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 32 <= uint32(j) {
		goto ai
	}
	if int32(uint32(en)>>(uint(j)%32))&1 == 0 {
		T = x
		goto i
	}
aj:
	eq = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(eq)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = -2147483648
	g = c + 40
	if 2 <= j {
		goto ak
	}
	an = l0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if ac == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	eE = *(*int32)(unsafe.Add(a, uint32(ac)+48))
	if uint32(eE-b8) < uint32(j-b8) {
		goto o
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ac)+64))
	switch eF {
	case 0:
		goto am
	case 1:
		goto an
	case 2, 3:
		goto ao
	default:
	case 8:
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cU != 0 {
		goto z
	}
	goto S
T:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	m.StepsLeft = b - 1
	m.T0[cW].(func(*base.Module, int32, int32))(m, d, bf)
	a = m.M
	b = m.StepsLeft
	goto U
p:
	if ag != 0 {
		goto ar
	}
as:
	if l3 != 0 {
		goto at
	}
	if a0 != 0 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+216))
	m.StepsLeft = b - 1
	m.T0[fo].(func(*base.Module, int32, int32))(m, d, c+4)
	a = m.M
	b = m.StepsLeft
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if fp != 0 {
		goto B
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if 100 < fq {
		goto B
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = C
	V = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = C
	*(*uint16)(unsafe.Add(a, uint32(c)+108)) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = C
	*(*uint16)(unsafe.Add(a, uint32(c)+120)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = C
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	fr = 100
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(fr)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = V
	co = 1
	fs = *(*int32)(unsafe.Add(a, uint32(l2)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	m.StepsLeft = b - 1
	fu = m.T0[ft].(func(*base.Module, int32, int32, int32) int32)(m, l2, l1, c+40)
	a = m.M
	b = m.StepsLeft
	if fu != co {
		goto C
	}
	af = co
	goto l
q:
	O = l1 + 1084
	do = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	m.StepsLeft = b - 1
	n = Fn3983(m, l0, c+32, do)
	a = m.M
	b = m.StepsLeft
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if dp != 0 {
		G = O
		r = n
		u = h
		v = k
		w = k
		goto h
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if 100 < dq {
		G = O
		r = n
		u = h
		v = k
		w = k
		goto h
	}
	if n < 0 {
		goto av
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ax != 0 {
		goto aw
	}
	E = 0
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(int32(uint32(bt)>>(uint(E)%32))&1 == 0)|base.B2i32(31 < uint32(E)) != 0 {
		goto D
	}
	dV = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(dV)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = -2147483648
	f = c + 40
	if 2 <= E {
		goto ay
	}
	al = l0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if aa == 0 {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if uint32(d9-bR) < uint32(E-bR) {
		goto r
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aa)+64))
	switch ea {
	case 0:
		goto aA
	case 1:
		goto aB
	case 2, 3:
		goto aC
	default:
	case 8:
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bi = 102
	bj = k
	Y = bh
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = bi - 1
	if bk == 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	m.StepsLeft = b - 1
	bl = m.T0[c6].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	if bl == -2147483648 {
		goto a
	}
	bm = bj + bl
	c7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	m.StepsLeft = b - 1
	c9 = m.T0[c8].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(c9)+40))
	if bn != h {
		bi = bk
		bj = bm
		Y = bn
		goto aF
	}
	av = bm
	goto Z
aa:
	bo = 0 - av
	goto ab
ac:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+59)))
	bq = dg
	goto ad
af:
	if br == 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < di {
		goto q
	}
	goto a
ae:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bs == 0 {
		goto q
	}
	aw = 0
	if base.B2i32(br != aw)&base.B2i32(aw < bs) == aw {
		goto a
	}
	goto q
av:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	as = -1
	aZ = h
	a0 = 1
	a1 = k
	goto p
aw:
	o = 0
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 32 <= uint32(o) {
		goto aH
	}
	if int32(uint32(bt)>>(uint(o)%32))&1 == 0 {
		goto m
	}
aI:
	dt = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(dt)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = -2147483648
	e = c + 40
	if 2 <= o {
		goto aJ
	}
	aj = l0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if Z == 0 {
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	dH = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	if uint32(dH-bE) < uint32(o-bE) {
		goto s
	}
	dI = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	switch dI {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2, 3:
		goto aN
	default:
	case 8:
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	G = O
	r = n
	u = h
	v = bJ
	w = k
	goto h
m:
	bJ = 1
	if o != n {
		o = o + bJ
		goto aG
	}
	goto aQ
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if bu <= 0 {
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ax)))
	bv = bu
	ay = dr
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ds == o {
		goto aI
	}
	bw = bv - 1
	if bw != 0 {
		bv = bw
		ay = ay + 4
		goto aR
	}
	goto m
aS:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if dU == 0 {
		goto m
	}
	G = O
	r = n
	u = h
	v = 0
	w = k
	goto h
E:
	goto aS
aJ:
	ai = l0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if P == 0 {
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(P)+44))
	du = *(*int32)(unsafe.Add(a, uint32(P)+48))
	if uint32(du-bx) < uint32(o-bx) {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(P)+64))
	switch az {
	case 0:
		goto aU
	case 1:
		goto aV
	case 2, 3:
		goto aW
	default:
		goto aP
	case 8:
		goto aX
	}
t:
	bD = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	if bD != 0 {
		ai = bD
		goto aT
	}
	goto E
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	goto t
aY:
	dF = *(*int32)(unsafe.Add(a, uint32(P)+52))
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bC)
	dG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dF + dG
	D = bC
	goto e
aX:
	bB = 1
	dD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dD != -2147483648 {
		D = bB
		goto e
	}
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(dE)
	D = bB
	goto e
aW:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if dy != 0 {
		aA = az
		goto F
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dz != -2147483648 {
		aA = az
		goto F
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(P)+64))
	aA = dC
F:
	bz = 2
	if aA == bz {
		goto aZ
	}
	bA = 1
a0:
	D = bA
	goto e
aV:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if dw != 0 {
		goto a1
	}
	by = 1
	dx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dx + by
	D = by
	goto e
aU:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if dv == 0 {
		goto aY
	}
	D = 1
	goto e
a1:
	D = 1
	goto e
aZ:
	bA = bz
	goto a0
s:
	bI = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	if bI != 0 {
		aj = bI
		goto aK
	}
	goto E
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	goto s
aL:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if dR != 0 {
		goto a2
	}
	dS = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bH)
	dT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dS + dT
	p = bH
	goto b
aM:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if dP != 0 {
		goto a3
	}
	bG = 1
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dQ + bG
	p = bG
	goto b
aN:
	aB = 0
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if dL != 0 {
		p = aB
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dM != -2147483648 {
		p = aB
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dO
	p = aB
	goto b
aO:
	bF = 1
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dJ != -2147483648 {
		p = bF
		goto b
	}
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(dK)
	p = bF
	goto b
a3:
	p = 1
	goto b
a2:
	p = 1
	goto b
a4:
	G = O
	r = n
	u = h
	v = bW
	w = k
	goto h
D:
	bW = 1
	bX = E + bW
	if n+1 != bX {
		E = bX
		goto ax
	}
	goto a4
a5:
	em = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if em == 0 {
		goto D
	}
	G = O
	r = n
	u = h
	v = 0
	w = k
	goto h
G:
	goto a5
ay:
	ak = l0
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if Q == 0 {
		goto u
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Q)+44))
	dW = *(*int32)(unsafe.Add(a, uint32(Q)+48))
	if uint32(dW-bK) < uint32(E-bK) {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(Q)+64))
	switch aC {
	case 0:
		goto a7
	case 1:
		goto a8
	case 2, 3:
		goto a9
	default:
		goto aE
	case 8:
		goto ba
	}
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	if bQ != 0 {
		ak = bQ
		goto a6
	}
	goto G
f:
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	goto u
bb:
	d7 = *(*int32)(unsafe.Add(a, uint32(Q)+52))
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bP)
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d7 + d8
	F = bP
	goto f
ba:
	bO = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d5 != -2147483648 {
		F = bO
		goto f
	}
	d6 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(d6)
	F = bO
	goto f
a9:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if d0 != 0 {
		aD = aC
		goto H
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d1 != -2147483648 {
		aD = aC
		goto H
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(Q)+64))
	aD = d4
H:
	bM = 2
	if aD == bM {
		goto bc
	}
	bN = 1
bd:
	F = bN
	goto f
a8:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if dY != 0 {
		goto be
	}
	bL = 1
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dZ + bL
	F = bL
	goto f
a7:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if dX == 0 {
		goto bb
	}
	F = 1
	goto f
be:
	F = 1
	goto f
bc:
	bN = bM
	goto bd
r:
	bV = *(*int32)(unsafe.Add(a, uint32(al)+92))
	if bV != 0 {
		al = bV
		goto az
	}
	goto G
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	goto r
aA:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ej != 0 {
		goto bf
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bU)
	el = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ek + el
	q = bU
	goto c
aB:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if eh != 0 {
		goto bg
	}
	bT = 1
	ei = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ei + bT
	q = bT
	goto c
aC:
	aE = 0
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if ed != 0 {
		q = aE
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ee != -2147483648 {
		q = aE
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(al)+92))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eg
	q = aE
	goto c
aD:
	bS = 1
	eb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eb != -2147483648 {
		q = bS
		goto c
	}
	ec = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(ec)
	q = bS
	goto c
bg:
	q = 1
	goto c
bf:
	q = 1
	goto c
ag:
	as = -1
	aZ = u
	a0 = v
	a1 = w
	goto p
bh:
	as = r
	aZ = u
	a0 = v
	a1 = w
	goto p
i:
	if j != r {
		j = j + 1
		x = T
		goto ah
	}
	goto bh
ai:
	if aG == 0 {
		T = x
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if bY <= 0 {
		T = x
		goto i
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aG)))
	bZ = bY
	aH = eo
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aH)))
	if ep == j {
		goto aj
	}
	b0 = bZ - 1
	if b0 != 0 {
		bZ = b0
		aH = aH + 4
		goto bi
	}
	T = x
	goto i
bj:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	switch eR - 1 {
	case 0:
		goto bk
	case 1:
		aM = c + 16
		aN = c + 20
		ad = x
		goto I
	default:
		S = x
	}
n:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cm != -2147483648 {
		aq = cm
		ar = 248
		goto v
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if e7 != 0 {
		goto bl
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if e8&1 != 0 {
		aq = aY
		ar = 240
		goto v
	}
	if aY == 0 {
		T = S
		goto i
	}
	aq = aY
	ar = 20
v:
	e9 = *(*int32)(unsafe.Add(a, uint32(d)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+ar)))
	m.StepsLeft = b - 1
	m.T0[fa].(func(*base.Module, int32, int32, int32))(m, d, j, aq)
	a = m.M
	b = m.StepsLeft
	T = S
	goto i
J:
	goto bj
ak:
	am = l0
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if R == 0 {
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+44))
	er = *(*int32)(unsafe.Add(a, uint32(R)+48))
	if uint32(er-b1) < uint32(j-b1) {
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(R)+64))
	switch aI {
	case 0:
		goto bn
	case 1:
		goto bo
	case 2, 3:
		goto bp
	default:
		goto aq
	case 8:
		goto bq
	}
w:
	b7 = *(*int32)(unsafe.Add(a, uint32(am)+92))
	if b7 != 0 {
		am = b7
		goto bm
	}
	goto J
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	goto w
br:
	eC = *(*int32)(unsafe.Add(a, uint32(R)+52))
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(b6)
	eD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eC + eD
	H = b6
	goto g
bq:
	b5 = 1
	eA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eA != -2147483648 {
		H = b5
		goto g
	}
	eB = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(eB)
	H = b5
	goto g
bp:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if ev != 0 {
		aJ = aI
		goto K
	}
	ew = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ew != -2147483648 {
		aJ = aI
		goto K
	}
	ex = *(*int32)(unsafe.Add(a, uint32(am)+92))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(R)+64))
	aJ = ez
K:
	b3 = 2
	if aJ == b3 {
		goto bs
	}
	b4 = 1
bt:
	H = b4
	goto g
bo:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if et != 0 {
		goto bu
	}
	b2 = 1
	eu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eu + b2
	H = b2
	goto g
bn:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if es == 0 {
		goto br
	}
	H = 1
	goto g
bu:
	H = 1
	goto g
bs:
	b4 = b3
	goto bt
o:
	cc = *(*int32)(unsafe.Add(a, uint32(an)+92))
	if cc != 0 {
		an = cc
		goto al
	}
	goto J
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	goto o
am:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if eO != 0 {
		goto bv
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(cb)
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eP + eQ
	s = cb
	goto d
an:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if eM != 0 {
		goto bw
	}
	ca = 1
	eN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eN + ca
	s = ca
	goto d
ao:
	aK = 0
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if eI != 0 {
		s = aK
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eJ != -2147483648 {
		s = aK
		goto d
	}
	eK = *(*int32)(unsafe.Add(a, uint32(an)+92))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eL
	s = aK
	goto d
ap:
	b9 = 1
	eG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eG != -2147483648 {
		s = b9
		goto d
	}
	eH = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(eH)
	s = b9
	goto d
bw:
	s = 1
	goto d
bv:
	s = 1
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aF
	if uint32(j) <= 31 {
		goto bx
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ce == 0 {
		goto by
	}
	l = ce
bz:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 0 < ae {
		goto bA
	}
bB:
	ci = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ae < ci {
		goto bC
	}
	cj = 1
	ck = ci<<(uint(cj)%32) | cj
	m.StepsLeft = b - 1
	aV = Fn11164(m, aF, ck, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 0 < aW {
		goto bD
	}
	aX = aW
bE:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aX + 1
	*(*int32)(unsafe.Add(a, uint32(aV+aX<<2))) = j
	S = ad
	goto n
bk:
	aL = x + 1
	eS = base.B2i32(aL == 32)
	eT = *(*int32)(unsafe.Add(a, uint32(d)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+224))
	m.StepsLeft = b - 1
	m.T0[eU].(func(*base.Module, int32, int32, int32))(m, d, j, eS)
	a = m.M
	b = m.StepsLeft
	if aL == 32 {
		goto bF
	}
	cd = aL
bG:
	aM = c + 24
	aN = c + 28
	ad = cd
	goto I
bF:
	cd = 0
	goto bG
bx:
	eV = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = int32(int64(eV) | int64(int32(1)<<(uint(j)%32)))
	S = ad
	goto n
by:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 1
	ao = *(*int32)(unsafe.Add(a, uint32(aF)))
	eW = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	if uint32(eW) <= 11 {
		goto bH
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if ap == 0 {
		goto L
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aP = (0-aO)&7 + aO
	aQ = aP + 12
	eY = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if base.B2i32(uint32(eY) < uint32(aQ))|base.B2i32(uint32(aQ) < uint32(aO)) != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aQ
	if aP != 0 {
		I = aP
		goto bI
	}
L:
	m.StepsLeft = b - 1
	eZ = Fn2611(m, ao, 12)
	a = m.M
	b = m.StepsLeft
	aR = eZ
bJ:
	if aR == 0 {
		goto bK
	}
	I = aR
bI:
	e0 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(c+140)))
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(I))) = aT
	if aT < aS {
		goto bL
	}
	cf = 0
bM:
	*(*int32)(unsafe.Add(a, uint32(I))) = cf
	*(*int32)(unsafe.Add(a, uint32(aM))) = I
	l = I
	goto bz
bK:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	eX = Fn2612(m, ao, 12)
	a = m.M
	b = m.StepsLeft
	aR = eX
	goto bJ
bL:
	m.StepsLeft = b - 1
	e1 = Fn3989(m, e0, aS)
	a = m.M
	b = m.StepsLeft
	cf = e1
	goto bM
bA:
	e2 = *(*int32)(unsafe.Add(a, uint32(l)))
	cg = ae
	aU = e2
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if e3 == j {
		S = ad
		goto n
	}
	ch = cg - 1
	if ch != 0 {
		cg = ch
		aU = aU + 4
		goto bN
	}
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ae + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e4+ae<<2))) = j
	S = ad
	goto n
bD:
	cl = aW << 2
	if cl != 0 {
		goto bO
	}
bP:
	e6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aX = e6
	goto bE
bO:
	e5 = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, aV, e5, cl)
	goto bP
bl:
	aq = j
	ar = 252
	goto v
ar:
	fb = *(*int32)(unsafe.Add(a, uint32(l0)))
	fc = *(*int32)(unsafe.Add(a, uint32(d)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+16))
	m.StepsLeft = b - 1
	m.T0[fd].(func(*base.Module, int32, int32))(m, d, fb)
	a = m.M
	b = m.StepsLeft
	goto as
at:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = A
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = A
	*(*uint16)(unsafe.Add(a, uint32(c)+108)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = A
	*(*uint16)(unsafe.Add(a, uint32(c)+120)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = A
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	fe = 100
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(fe)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U
	ff = *(*int32)(unsafe.Add(a, uint32(l2)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	m.StepsLeft = b - 1
	fh = m.T0[fg].(func(*base.Module, int32, int32, int32) int32)(m, l2, l1, c+40)
	a = m.M
	b = m.StepsLeft
	af = fh
	goto l
au:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = B
	fi = 100
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(fi)
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = J
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(J)
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = B
	*(*uint16)(unsafe.Add(a, uint32(c)+108)) = uint16(J)
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = B
	*(*uint16)(unsafe.Add(a, uint32(c)+120)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = B
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(J)
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J < fl {
		goto bQ
	}
	cn = fk&24 | 2
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cn
	m.StepsLeft = b - 1
	fm = Fn3990(m, aZ, l1, c+40)
	a = m.M
	b = m.StepsLeft
	af = fm
	goto l
bQ:
	cn = 26
	goto bR
C:
	fD = *(*int32)(unsafe.Add(a, uint32(d)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+180))
	m.StepsLeft = b - 1
	m.T0[fE].(func(*base.Module, int32, int32))(m, d, c+4)
	a = m.M
	b = m.StepsLeft
	if 0 <= as {
		goto bS
	}
bT:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cK == 0 {
		goto bU
	}
	if a1 != 0 {
		goto bV
	}
	cL = cK
bW:
	fV = *(*int32)(unsafe.Add(a, uint32(d)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+188))
	m.StepsLeft = b - 1
	m.T0[fW].(func(*base.Module, int32, int32))(m, d, cL)
	a = m.M
	b = m.StepsLeft
bX:
	af = 0
	goto l
B:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	if fv != 0 {
		goto M
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if fw&1 != 0 {
		goto M
	}
	fx = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+17)) = uint8(fx)
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(at) < uint32(cp) {
		goto bY
	}
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	cr = at - cq
	a2 = cr>>2 + 1
	if 1073741824 <= uint32(a2) {
		goto X
	}
	cs = cp - cq
	ct = cs >> 1
	if uint32(a2) < uint32(ct) {
		goto bZ
	}
	cu = a2
b0:
	if 2147483644 <= uint32(cs) {
		goto b1
	}
	au = cu
b2:
	if au != 0 {
		goto b3
	}
	a3 = 0
b4:
	a4 = cr + a3
	*(*int32)(unsafe.Add(a, uint32(a4))) = l2
	fA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	a5 = fA - cv
	cw = a4 - a5
	if a5 != 0 {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = a3 + au<<2
	*(*int32)(unsafe.Add(a, uint32(t))) = cw
	cx = a4
b7:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cx + 4
M:
	fB = *(*int32)(unsafe.Add(a, uint32(d)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+188))
	m.StepsLeft = b - 1
	m.T0[fC].(func(*base.Module, int32, int32))(m, d, l2+8)
	a = m.M
	b = m.StepsLeft
	goto C
bY:
	*(*int32)(unsafe.Add(a, uint32(at))) = l2
	cx = at
	goto b7
bZ:
	cu = ct
	goto b0
b1:
	au = 1073741823
	goto b2
b3:
	fy = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	fz = Fn11164(m, fy, au, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	a3 = fz
	goto b4
b5:
	base.MemoryCopy(m, cw, cv, a5)
	goto b6
bS:
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = as
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 32 <= uint32(i) {
		goto b9
	}
	cB = int32(1) << (uint(i) % 32)
	if fF&cB == 0 {
		goto ca
	}
cb:
	fI = *(*int32)(unsafe.Add(a, uint32(d)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+212))
	m.StepsLeft = b - 1
	m.T0[fJ].(func(*base.Module, int32, int32))(m, d, i)
	a = m.M
	b = m.StepsLeft
	L = i
k:
	if 0 < L {
		i = L - 1
		goto b8
	}
	goto bT
N:
	if i <= 0 {
		y = i
		goto j
	}
	if W == 0 {
		goto cc
	}
	K = i
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = K - 1
	if 33 <= uint32(K) {
		goto ce
	}
	if int32(uint32(a6)>>(uint(bc)%32))&1 == 0 {
		y = K
		goto j
	}
cf:
	if 1 < K {
		K = bc
		goto cd
	}
cg:
	y = 0
j:
	fO = *(*int32)(unsafe.Add(a, uint32(d)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+252))
	m.StepsLeft = b - 1
	m.T0[fP].(func(*base.Module, int32, int32, int32))(m, d, y, i)
	a = m.M
	b = m.StepsLeft
	L = y
	goto k
x:
	if W == 0 {
		goto ch
	}
	cC = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if cC <= 0 {
		goto ci
	}
	fK = *(*int32)(unsafe.Add(a, uint32(W)))
	cD = cC
	a9 = fK
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if fL == i {
		goto N
	}
	cE = cD - 1
	if cE != 0 {
		cD = cE
		a9 = a9 + 4
		goto cj
	}
	L = i
	goto k
ca:
	if cB&a6 != 0 {
		goto N
	}
	L = i
	goto k
b9:
	if a7 == 0 {
		goto x
	}
	cy = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if cy <= 0 {
		goto x
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a7)))
	cz = cy
	a8 = fG
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if fH == i {
		goto cb
	}
	cA = cz - 1
	if cA != 0 {
		cz = cA
		a8 = a8 + 4
		goto ck
	}
	goto x
ch:
	L = i
	goto k
ci:
	L = i
	goto k
cc:
	if 32 < uint32(i) {
		y = i
		goto j
	}
	ba = i
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = 1
	bb = ba - cF
	if int32(uint32(a6)>>(uint(bb)%32))&cF == 0 {
		y = ba
		goto j
	}
	cG = 1
	if uint32(cG) < uint32(bb+cG) {
		ba = bb
		goto cl
	}
	goto cg
ce:
	cH = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if cH <= 0 {
		y = K
		goto j
	}
	fM = *(*int32)(unsafe.Add(a, uint32(W)))
	bd = fM
	cI = cH
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if fN == bc {
		goto cf
	}
	cJ = cI - 1
	if cJ != 0 {
		bd = bd + 4
		cI = cJ
		goto cm
	}
	y = K
	goto j
bU:
	fQ = *(*int32)(unsafe.Add(a, uint32(d)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+24))
	m.StepsLeft = b - 1
	m.T0[fR].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	goto bX
bV:
	fS = *(*int32)(unsafe.Add(a, uint32(d)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+208))
	m.StepsLeft = b - 1
	m.T0[fT].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cL = fU
	goto bW
}
func Fn3990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, uF, c, uG, iz, iA, eM, uH, uI, uJ, uK, iB, F, iC, uL, iD int32
	var uM, uN, uO, iE, uP, uQ, uR, uS, uT, as, uU, iF, uV, uW, iG, iH int32
	var bx, iI, iJ, iK, uX, uY, iL, iM, uZ, u0, u1, iN, eN, u2, u3, u4 int32
	var eO, iO, by, eP, iP, iQ, u5, ct, eQ, cu, u6, u7, cv, eR, eS, eT int32
	var u8, u9, eU, z, iR, cw, iS, bz, cx, eV, eW, cy, va, vb, cz, eX int32
	var eY, eZ, vc, vd, e0, A, iT, cA, iU, e1, e2, iV, cB, e3, aH, cC int32
	var ve, vf, cD, iW, vg, iX, iY, iZ, vh, vi, vj, vk, vl, vm, i0, at int32
	var aI, i1, aJ, aK, i2, aL, aa, vn, vo, i3, vp, vq, e4, i4, i5, vr int32
	var vs, aM, vt, i6, i7, e5, i8, i9, vu, cE, aN, bA, aO, e6, ja, cF int32
	var vv, jb, e7, e8, vw, jc, vx, cG, jd, je, e9, jf, vy, jg, aP, aQ int32
	var aR, aS, jh, cH, vz, vA, ab, vB, vC, vD, ji, vE, jj, vF, vG, cI int32
	var fa, jk, fb, fc, fd, jl, cJ, fe, vH, vI, bB, vJ, jm, jn, jo, jp int32
	var vK, cK, aT, bC, ff, aU, jq, cL, vL, jr, fg, fh, vM, js, vN, cM int32
	var jt, ju, fi, jv, vO, jw, aV, aW, aX, aY, jx, jy, jz, jA, jB, fj int32
	var jC, cN, cO, cP, cQ, cR, cS, jD, jE, k, vP, vQ, E, cT, vR, vS int32
	var vT, jF, vU, fk, jG, vV, vW, jH, jI, bD, jJ, jK, jL, vX, vY, jM int32
	var jN, vZ, v0, v1, jO, fl, v2, v3, v4, jP, bE, v5, jQ, v6, v7, jR int32
	var jS, jT, v8, v9, jU, wa, jV, K, wb, jW, wc, wd, we, wf, wg, wh int32
	var wi, wj, wk, bF, wl, wm, wn, jX, wo, jY, jZ, wp, wq, j0, j1, wr int32
	var ws, wt, j2, j3, wu, wv, ww, wx, au, wy, wz, wA, wB, o, wC, wD int32
	var wE, av, wF, j4, wG, wH, wI, wJ, wK, wL, wM, wN, wO, wP, wQ, fm int32
	var wR, wS, wT, wU, j5, j6, j7, wV, wW, wX, fn, wY, j8, wZ, j9, ka int32
	var w0, kb, kc, cU, w1, w2, cV, fo, fp, fq, w3, w4, fr, f, w5, fs int32
	var ft, w6, kd, ke, w7, aw, bG, kf, cW, w8, w9, cX, fu, fv, fw, xa int32
	var xb, fx, ax, xc, fy, fz, xd, kg, xe, xf, xg, xh, fA, xi, kh, fB int32
	var fC, xj, cY, xk, ki, kj, kk, xl, kl, bH, km, xm, xn, kn, ko, xo int32
	var xp, kp, fD, kq, kr, ks, xq, xr, cZ, kt, xs, ku, fE, bI, kv, G int32
	var fF, bJ, bK, bL, v, bM, ac, fG, kw, kx, ky, aZ, fH, fI, kz, fJ int32
	var xt, kA, kB, kC, fK, kD, kE, a0, xu, kF, kG, kH, xv, kI, kJ, xw int32
	var kK, kL, xx, kM, kN, kO, xy, kP, kQ, fL, fM, kR, kS, kT, kU, kV int32
	var kW, kX, kY, bN, kZ, k0, k1, k2, fN, k3, k4, k5, c0, c1, k6, k7 int32
	var k8, k9, la, lb, lc, ld, le, lf, lg, c2, c3, lh, li, lj, lk, fO int32
	var ll, fP, lm, ln, xz, c4, lo, xA, lp, c5, xB, xC, c6, fQ, fR, fS int32
	var xD, xE, fT, n, xF, fU, fV, xG, lq, lr, c7, fW, ls, xH, xI, lt int32
	var c8, bO, fX, fY, lu, xJ, lv, fZ, lw, xK, lx, ly, f0, f1, lz, xL int32
	var xM, f2, lA, lB, lC, c9, f3, lD, xN, lE, lF, f4, f5, lG, xO, xP int32
	var f6, f7, lH, lI, lJ, da, f8, bP, bQ, f9, xQ, db, ga, gb, lK, lL int32
	var lM, gc, lN, lO, dc, xR, xS, xT, xU, xV, xW, xX, xY, xZ, lP, a1 int32
	var lQ, dd, lR, ay, lS, x0, x1, gd, lT, x2, x3, lU, x4, x5, x6, x7 int32
	var a2, lV, x8, lW, lX, lY, x9, ya, yb, yc, yd, ye, yf, yg, t, ge int32
	var yh, gf, yi, lZ, de, yj, yk, df, gg, gh, gi, yl, ym, gj, l3, l4 int32
	var gk, l5, yn, yo, l6, l7, yp, yq, q, ad, yr, l8, az, ys, yt, yu int32
	var s, gl, yv, yw, dg, yx, yy, yz, l9, yA, ae, ma, yB, yC, mb, yD int32
	var mc, gm, yE, yF, yG, yH, dh, yI, yJ, yK, yL, md, yM, yN, yO, yP int32
	var me, yQ, yR, yS, gn, a3, yT, yU, bR, mf, yV, yW, yX, V, yY, aA int32
	var yZ, y0, gp, y1, mg, y2, af, mh, y3, y4, mi, y5, mj, gq, y6, y7 int32
	var mk, y8, ml, di, dj, gr, y9, za, zb, ag, dk, gs, gt, mm, zc, zd int32
	var mn, ze, zf, zg, zh, zi, gu, zj, zk, zl, zm, zn, dl, zo, zp, mo int32
	var zq, zr, gv, zs, zt, gw, mp, zu, zv, mq, mr, zw, zx, zy, gx, zz int32
	var dm, zA, zB, zC, ms, zD, ah, mt, zE, zF, mu, zG, mv, gy, zH, zI int32
	var zJ, mw, zK, zL, Q, zM, dn, do, zN, zO, zP, zQ, zR, zS, dp, zT int32
	var zU, gz, zV, mx, dq, zW, zX, gA, zY, a4, zZ, z0, gB, my, dr, z1 int32
	var z2, gC, z3, mz, ds, z4, z5, gD, z6, a5, z7, z8, a6, z9, Aa, Ab int32
	var Ac, Ad, dt, Ae, Af, gE, Ag, mA, du, Ah, Ai, gF, Aj, bS, Ak, Al int32
	var L, Am, An, Ao, Ap, Aq, Ar, As, At, Au, Av, mB, Aw, mC, mD, Ax int32
	var Ay, Az, AA, AB, mE, AC, AD, mF, AE, AF, ai, gG, AG, AH, mG, mH int32
	var AI, mI, AJ, AK, mJ, AL, AM, mK, mL, AN, mM, AO, AP, mN, AQ, mO int32
	var AR, AS, mP, gH, AT, mQ, AU, AV, mR, mS, AW, AX, AY, AZ, A0, A1 int32
	var A2, A3, A4, bT, A5, A6, u, mT, gI, gJ, A7, A8, mU, mV, dv, dw int32
	var bU, a7, mW, mX, dx, A9, Ba, mY, dy, Bb, Bc, mZ, Bd, m0, m1, dz int32
	var Be, Bf, m2, aB, Bg, m3, Bh, m4, Bi, Bj, m5, Bk, Bl, Bm, Bn, Bo int32
	var m6, aC, Bp, Bq, m7, gK, m8, Br, m9, dA, na, a8, nb, gL, nc, dB int32
	var dC, nd, ne, nf, ng, nh, ni, Bs, nj, nk, nl, nm, Bt, Bu, Bv, Bw int32
	var Bx, gM, C, By, Bz, nn, no, BA, BB, np, gN, nq, BC, nr, dD, ns int32
	var a9, nt, gO, nu, dE, dF, nv, nw, nx, ny, nz, nA, BD, nB, nC, nD int32
	var nE, BE, BF, BG, nF, bV, gP, BH, BI, nG, gQ, nH, BJ, nI, nJ, ba int32
	var nK, gR, nL, dG, dH, nM, nN, nO, nP, nQ, nR, BK, nS, nT, nU, nV int32
	var BL, BM, BN, nW, bW, gS, BO, BP, nX, gT, nY, BQ, nZ, n0, bb, n1 int32
	var gU, n2, dI, dJ, n3, n4, n5, n6, n7, n8, BR, n9, oa, ob, oc, od int32
	var BS, BT, BU, BV, BW, oe, dK, BX, BY, BZ, B0, of, og, B1, B2, bX int32
	var B3, B4, B5, B6, B7, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci int32
	var Cj, Ck, aj, gV, gW, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs, oh, R, N int32
	var Ct, Cu, Cv, bc, oi, oj, Cw, i, Cx, ok, dL, ol, om, Cy, Cz, CA int32
	var CB, CC, on, W, CD, gX, CE, oo, CF, op, oq, CG, j, CH, or, dM int32
	var os, ot, CI, CJ, CK, CL, CM, ou, ov, CN, gY, bY, ow, CO, CP, CQ int32
	var CR, CS, CT, bZ, bd, b0, CU, CV, CW, ox, CX, CY, CZ, oy, oz, oA int32
	var C0, gZ, C1, C2, C3, C4, oB, b1, oC, C5, C6, C7, oD, oE, b2, oF int32
	var oG, oH, dN, C8, C9, oI, dO, Da, Db, oJ, Dc, oK, oL, dP, Dd, De int32
	var oM, aD, Df, oN, Dg, oO, Dh, Di, oP, Dj, dQ, Dk, g0, Dl, Dm, Dn int32
	var Do, X, Dp, Dq, Dr, Ds, Dt, oQ, Du, Dv, Dw, Dx, dR, oR, Dy, Dz int32
	var oS, oT, DA, oU, oV, oW, DB, DC, DD, DE, DF, DG, dS, oX, DH, DI int32
	var g1, DJ, oY, dT, DK, DL, g2, DM, be, DN, DO, dU, oZ, dV, DP, DQ int32
	var g3, DR, o0, dW, DS, DT, g4, DU, B, h, DV, DW, d, DX, o1, DY int32
	var o2, DZ, o3, D0, D1, J, o4, D2, D3, o5, D4, D5, D6, o6, D7, D8 int32
	var D9, Ea, o7, o8, Eb, o9, pa, Ec, Ed, Ee, Ef, pb, pc, Eg, pd, Eh int32
	var Ei, Ej, pe, pf, pg, ph, pi, pj, O, Ek, El, pk, Em, En, pl, g5 int32
	var pm, Eo, pn, po, Ep, Eq, pp, g6, Er, Es, pq, pr, g7, Et, ps, pt int32
	var Eu, Ev, g8, g9, pu, dX, ha, pv, b3, pw, dY, dZ, bf, Ew, Ex, Ey int32
	var d0, px, hb, Ez, EA, EB, EC, ED, d1, py, EE, pz, EF, pA, pB, EG int32
	var d2, pC, d3, bg, bh, pD, hc, pE, d4, d5, pF, pG, pH, pI, pJ, pK int32
	var EH, pL, pM, pN, pO, pP, d6, bi, pQ, hd, pR, d7, d8, pS, pT, pU int32
	var pV, pW, pX, EI, pY, pZ, p0, p1, p2, d9, bj, p3, he, p4, ea, eb int32
	var p5, p6, p7, p8, p9, qa, EJ, qb, qc, qd, qe, qf, EK, EL, qg, qh int32
	var hf, EM, EN, EO, EP, w, qi, EQ, ER, ec, ed, ES, ET, EU, EV, EW int32
	var qj, qk, ql, EX, EY, hg, EZ, E0, E1, E2, E3, E4, qm, E5, E6, E7 int32
	var E8, E9, Fa, Fb, Fc, qn, Fd, Fe, qo, Ff, Fg, qp, Fh, Fi, hh, Fj int32
	var qq, Fk, Fl, b4, Fm, e, Fn, r, ee, S, Fo, Fp, ef, Fq, qr, Fr int32
	var qs, Fs, bk, Ft, qt, qu, qv, eg, Fu, Fv, eh, hi, hj, hk, Fw, Fx int32
	var hl, g, Fy, hm, hn, Fz, qw, qx, qy, ei, FA, FB, ej, ho, hp, hq int32
	var FC, FD, hr, aE, FE, hs, ht, FF, qz, FG, FH, FI, FJ, hu, qA, hv int32
	var hw, FK, ek, FL, FM, qB, qC, qD, FN, qE, qF, b5, FO, FP, qG, qH int32
	var FQ, FR, qI, hx, qJ, qK, qL, FS, FT, el, qM, FU, qN, hy, b6, qO int32
	var H, hz, b7, b8, b9, x, ca, ak, hA, qP, qQ, qR, bl, hB, hC, qS int32
	var hD, FV, qT, qU, qV, hE, qW, qX, bm, FW, qY, qZ, q0, FX, q1, q2 int32
	var FY, q3, q4, FZ, q5, q6, q7, F0, q8, q9, hF, hG, ra, rb, rc, rd int32
	var re, rf, rg, rh, cb, ri, rj, rk, rl, hH, rm, rn, ro, em, en, rp int32
	var rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, eo, ep, rA, rB, rC, rD int32
	var hI, rE, hJ, rF, rG, F1, eq, rH, rI, rJ, cc, er, cd, hK, hL, rK int32
	var hM, hN, hO, rL, rM, rN, hP, rO, hQ, F2, F3, F4, F5, es, rP, rQ int32
	var F6, F7, rR, hR, rS, rT, F8, F9, rU, rV, Ga, Gb, Gc, Gd, bn, Ge int32
	var aF, Gf, Gg, hS, rW, hT, Gh, rX, rY, et, rZ, r0, eu, r1, ev, r2 int32
	var r3, hU, Gi, hV, r4, r5, hW, Gj, Gk, Gl, Gm, r6, r7, r8, r9, Gn int32
	var sa, sb, Go, Gp, Gq, Gr, Gs, Gt, Gu, Gv, Gw, Gx, Gy, Gz, GA, bo int32
	var sc, GB, GC, GD, GE, sd, se, sf, ew, GF, GG, ex, hX, hY, hZ, GH int32
	var GI, h0, aG, GJ, h1, h2, GK, sg, GL, GM, GN, GO, l, ey, sh, GP int32
	var si, h3, ce, sj, I, h4, cf, cg, ch, y, ci, al, h5, sk, sl, sm int32
	var bp, h6, h7, sn, h8, GQ, so, sp, sq, h9, sr, ss, bq, GR, st, su int32
	var sv, GS, sw, sx, GT, sy, sz, GU, sA, sB, sC, GV, sD, sE, ia, ib int32
	var sF, sG, sH, sI, sJ, sK, sL, sM, cj, sN, sO, sP, sQ, ic, sR, sS int32
	var sT, ez, eA, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4, eB, eC int32
	var s5, s6, s7, s8, id, s9, ie, ta, tb, GW, eD, tc, ck, ig, ih, td int32
	var te, tf, GX, tg, th, ti, tj, GY, GZ, P, tk, tl, am, tm, tn, eE int32
	var to, tp, eF, tq, tr, eG, cl, ts, tt, tu, ii, G1, ij, tv, tw, tx int32
	var br, G2, eH, cm, G3, G4, G5, ty, tz, tA, tB, tC, tD, eI, an, tE int32
	var tF, cn, G6, ik, G7, tG, G8, G9, tH, bs, Ha, tI, co, Hb, tJ, tK int32
	var Hc, tL, tM, Hd, He, il, Hf, tN, Hg, Hh, tO, tP, bt, Hi, Hj, Hk int32
	var Hl, tQ, im, Hm, Hn, Ho, Hp, tR, in, Hq, Hr, tS, Hs, Ht, Hu, Hv int32
	var Hw, eJ, Hx, Hy, tT, Hz, tU, HA, HB, HC, HD, HE, HF, HG, HH, HI int32
	var HJ, HK, HL, HM, HN, HO, HP, HQ, HR, io, HS, HT, p, HU, tV, tW int32
	var tX, HV, tY, HW, tZ, t0, HX, HY, t1, HZ, H0, t2, t3, ao, ap, t4 int32
	var eK, ip, iq, t5, H1, H2, H3, H4, t6, H5, H6, t7, H7, H8, t8, H9 int32
	var t9, Y, Z, ir, ua, eL, ub, Ia, uc, Ib, ud, Ic, cp, cq int32
	var aq, ue, bu, uf, bv, ug, ar, Id, Ie, If, uh, is, ui, Ig, Ih, Ii int64
	var Ij, Ik, uj, Il, Im, In, Io, Ip, Iq, uk, Ir, Is, It, Iu, Iv, Iw int64
	var Ix, Iy, ul, um, Iz, IA, un, uo, cr, D, IB, IC, ID, IE, it, up int64
	var IF, iu, uq, IG, IH, II, iv, ur, IJ, iw, us, IK, IL, IM, ut, uu int64
	var IN, IO, uv, uw, T, IP, IQ, IR, IS, IT, IU, IV, IW, IX, IY, IZ int64
	var I0, I1, I2, I3, bw, I4, I5, I6, ux, ix, uy, I7, I8, I9, Ja, Jb int64
	var uz, Jc, Jd, Je, Jf, Jg, Jh, cs, uA, iy, uB, Ji, Jj, Jk, Jl, Jm int64
	var uC, Jn, Jo, Jp, Jq, Jr, Js, Jt, Ju, Jv, Jw, Jx, Jy, Jz, JA, JB int64
	var uD, JC, JD, JE, JF, JG, JH, JI, JJ, JK, uE int64
	_, _, _, _, _, _, _, _, _, _, _ = uJ, uK, yt, yz, yM, yS, y1, zv, zy, zC, Ct
	U = 0
	uF = m.G0
	c = uF - 560
	m.G0 = c
	uG = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if uG == 1 {
		goto aQ
	}
aR:
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = *(*int32)(unsafe.Add(a, uint32(iB)+8))
	if F != 1 {
		goto O
	}
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	uL = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	if uL != 0 {
		goto O
	}
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	uM = *(*int32)(unsafe.Add(a, uint32(iD)))
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+12))
	m.StepsLeft = b - 1
	uO = m.T0[uN].(func(*base.Module, int32, int32, int32) int32)(m, iD, l1, l2)
	a = m.M
	b = m.StepsLeft
	cp = c
	cq = uO
r:
	m.G0 = cp + 560
	m.StepsLeft = b
	return cq
aQ:
	iz = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(iz)+20))
	m.StepsLeft = b - 1
	uH = Fn3887(m, eM, 8628560, 13)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	uI = Fn3887(m, uH, 8520893, 6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	uJ = Fn3887(m, uI, 8629114, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4071(m, iA, l0)
	a = m.M
	b = m.StepsLeft
	if l2 != 0 {
		goto aS
	}
aT:
	m.StepsLeft = b - 1
	Fn3986(m, eM)
	a = m.M
	b = m.StepsLeft
	goto aR
aS:
	m.StepsLeft = b - 1
	uK = Fn3887(m, eM, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4072(m, iA, l2)
	a = m.M
	b = m.StepsLeft
	goto aT
O:
	m.StepsLeft = b - 1
	iE = Fn3991(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	switch iE {
	case 0:
		cp = c
		cq = iE
		goto r
	default:
	case 2:
		goto aU
	}
	uP = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if uP != 0 {
		goto P
	}
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if uQ&4 == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	uR = Fn3985(m, l2, l1, l0, 0)
	a = m.M
	b = m.StepsLeft
	cp = c
	cq = uR
	goto r
aU:
	cp = c
	cq = 1
	goto r
P:
	uS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = uS + 1
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = -1
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = aq
	uT = 100
	*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(uT)
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l1
	ue = -2
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = ue
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ue
	*(*uint16)(unsafe.Add(a, uint32(c)+156)) = uint16(as)
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = aq
	*(*uint16)(unsafe.Add(a, uint32(c)+168)) = uint16(as)
	*(*int64)(unsafe.Add(a, uint32(c)+172)) = aq
	*(*uint16)(unsafe.Add(a, uint32(c)+180)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = aq
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(as)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l0
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if uU != 0 {
		goto aV
	}
	iF = 2
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = iF
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = c + 72
	uV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	iG = *(*int32)(unsafe.Add(a, uint32(uW)))
	if l0 != iG {
		goto aX
	}
	eN = U
aY:
	u2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+84))
	m.StepsLeft = b - 1
	u4 = m.T0[u3].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	if u4 != 0 {
		goto aZ
	}
	eO = eN
a0:
	if uint32(eO-32768) < 4294901761 {
		goto a1
	}
	iO = eO
a2:
	by = iO
Q:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eP
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eP
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = F
	iP = 1
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = l1
	if F <= eP {
		goto a3
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	m.StepsLeft = b - 1
	ct = Fn11164(m, u5, F, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ct
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	cu = *(*int32)(unsafe.Add(a, uint32(eQ)))
	u6 = *(*int32)(unsafe.Add(a, uint32(cu)+32))
	if uint32(u6) <= 87 {
		goto a4
	}
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if cv == 0 {
		goto R
	}
	eR = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	eS = (0-eR)&7 + eR
	eT = eS + 88
	u8 = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	if base.B2i32(uint32(u8) < uint32(eT))|base.B2i32(uint32(eT) < uint32(eR)) != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = eT
	if eS != 0 {
		z = eS
		goto S
	}
R:
	m.StepsLeft = b - 1
	u9 = Fn2611(m, cu, 88)
	a = m.M
	b = m.StepsLeft
	eU = u9
a5:
	if eU != 0 {
		z = eU
		goto S
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	iF = as
	goto aW
aX:
	iH = 102
	bx = iG
	iI = U
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iJ = iH - 1
	if iJ == 0 {
		goto a7
	}
	iK = -2147483648
	uX = *(*int32)(unsafe.Add(a, uint32(bx)))
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+20))
	m.StepsLeft = b - 1
	iL = m.T0[uY].(func(*base.Module, int32) int32)(m, bx)
	a = m.M
	b = m.StepsLeft
	if iL == iK {
		by = iK
		goto Q
	}
	iM = iL + iI
	uZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+72))
	m.StepsLeft = b - 1
	u1 = m.T0[u0].(func(*base.Module, int32) int32)(m, bx)
	a = m.M
	b = m.StepsLeft
	iN = *(*int32)(unsafe.Add(a, uint32(u1)+40))
	if iN != l0 {
		iH = iJ
		bx = iN
		iI = iM
		goto a6
	}
	eN = iM
	goto aY
a7:
	by = -2147483648
	goto Q
aZ:
	eO = 0 - eN
	goto a0
a1:
	iO = -2147483648
	goto a2
E:
	ve = *(*int32)(unsafe.Add(a, uint32(l0)))
	vf = *(*int32)(unsafe.Add(a, uint32(ve)+44))
	m.StepsLeft = b - 1
	cD = m.T0[vf].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	if cD == 0 {
		k = U
		goto a
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cD)+40))
	vg = *(*int32)(unsafe.Add(a, uint32(iW)+8))
	if vg != 2 {
		k = U
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(iX)+12))
	if iZ != 0 {
		goto a8
	}
a9:
	vi = *(*int32)(unsafe.Add(a, uint32(iY)))
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+24))
	m.StepsLeft = b - 1
	vk = m.T0[vj].(func(*base.Module, int32, int32) int32)(m, iY, l1)
	a = m.M
	b = m.StepsLeft
	if vk != cD {
		k = U
		goto a
	}
	vl = *(*int32)(unsafe.Add(a, uint32(cD)+40))
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	i0 = 0
	at = 1
	aI = i0
	i1 = vm
	aJ = i0
	aK = U
	i2 = U
	aL = U
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i1)))
	vn = *(*int32)(unsafe.Add(a, uint32(aa)))
	vo = *(*int32)(unsafe.Add(a, uint32(vn)+56))
	m.StepsLeft = b - 1
	i3 = m.T0[vo].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	b = m.StepsLeft
	if i3 != 0 {
		cN = at
		cO = aI
		cP = aJ
		cQ = aK
		cR = i3
		cS = aL
		goto s
	}
	vp = *(*int32)(unsafe.Add(a, uint32(aa)))
	vq = *(*int32)(unsafe.Add(a, uint32(vp)+36))
	m.StepsLeft = b - 1
	e4 = m.T0[vq].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	b = m.StepsLeft
	if e4 != 0 {
		goto bb
	}
	vr = *(*int32)(unsafe.Add(a, uint32(aa)))
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+60))
	m.StepsLeft = b - 1
	aM = m.T0[vs].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		goto bc
	}
	cH = 1
	vz = *(*int32)(unsafe.Add(a, uint32(aa)))
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+44))
	m.StepsLeft = b - 1
	ab = m.T0[vA].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		k = cH
		goto a
	}
	vB = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if vB&1 == 0 {
		k = cH
		goto a
	}
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+58)))
	if vC == 1 {
		goto bd
	}
	m.StepsLeft = b - 1
	ji = Fn3987(m, ab)
	a = m.M
	b = m.StepsLeft
	vE = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+58)) = uint8(vE)
	*(*uint8)(unsafe.Add(a, uint32(ab)+59)) = uint8(ji)
	jj = ji
be:
	if jj&255 == 0 {
		k = cH
		goto a
	}
	vF = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	cI = at
	fa = aI
	jk = vG
	fb = aJ
	fc = aK
	fd = aL
	jl = 0
	cJ = cH
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*int32)(unsafe.Add(a, uint32(jk)))
	if ab == fe {
		goto bg
	}
	vH = *(*int32)(unsafe.Add(a, uint32(fe)))
	vI = *(*int32)(unsafe.Add(a, uint32(vH)+60))
	m.StepsLeft = b - 1
	bB = m.T0[vI].(func(*base.Module, int32) int32)(m, fe)
	a = m.M
	b = m.StepsLeft
	if bB == 0 {
		k = cJ
		goto a
	}
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+48)))
	if vJ != 0 {
		k = cJ
		goto a
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+16)))
	if cI&1 != 0 {
		goto bh
	}
	if (jm^fc)&1 != 0 {
		k = cJ
		goto a
	}
	jn = fc
bi:
	jo = *(*int32)(unsafe.Add(a, uint32(bB)+44))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+8))
	if 0 < jp {
		goto bj
	}
	jy = cI
	jz = fa
	jA = fb
	jB = fd
bk:
	fj = 1
	jC = jl + fj
	if jC != 101 {
		cI = jy
		fa = jz
		jk = bB + 40
		fb = jA
		fc = jn
		fd = jB
		jl = jC
		cJ = fj
		goto bf
	}
	k = fj
a:
	vP = *(*int32)(unsafe.Add(a, uint32(l0)))
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)+44))
	m.StepsLeft = b - 1
	E = m.T0[vQ].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(by == -2147483648)|base.B2i32(F < 2) == 0 {
		goto bl
	}
	a2 = -1
	if E == 0 {
		X = a2
		goto f
	}
	lV = *(*int32)(unsafe.Add(a, uint32(E)+40))
	x8 = *(*int32)(unsafe.Add(a, uint32(lV)+8))
	if x8 != 2 {
		X = a2
		goto f
	}
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+8))
	lY = *(*int32)(unsafe.Add(a, uint32(lW)+12))
	if lY != 0 {
		goto bm
	}
bn:
	ya = *(*int32)(unsafe.Add(a, uint32(lX)))
	yb = *(*int32)(unsafe.Add(a, uint32(ya)+24))
	m.StepsLeft = b - 1
	yc = m.T0[yb].(func(*base.Module, int32, int32) int32)(m, lX, l1)
	a = m.M
	b = m.StepsLeft
	if yc != E {
		X = a2
		goto f
	}
	yd = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if yd == 1 {
		goto bo
	}
bp:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ge != 0 {
		goto T
	}
	yh = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if yh&1 == 0 {
		goto T
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if gf == 0 {
		goto bq
	}
	yi = *(*int32)(unsafe.Add(a, uint32(t)+20))
	lZ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	de = *(*int32)(unsafe.Add(a, uint32(lZ)))
	yj = *(*int32)(unsafe.Add(a, uint32(de)+32))
	if uint32(yj) <= 19 {
		goto br
	}
	df = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if df == 0 {
		goto U
	}
	gg = *(*int32)(unsafe.Add(a, uint32(df)+4))
	gh = (0-gg)&7 + gg
	gi = gh + 20
	yl = *(*int32)(unsafe.Add(a, uint32(df)+8))
	if base.B2i32(uint32(yl) < uint32(gi))|base.B2i32(uint32(gi) < uint32(gg)) != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = gi
	if gh != 0 {
		l3 = gh
		goto bs
	}
U:
	m.StepsLeft = b - 1
	ym = Fn2611(m, de, 20)
	a = m.M
	b = m.StepsLeft
	gj = ym
bt:
	if gj == 0 {
		goto bu
	}
	l3 = gj
bs:
	l4 = 8
	if uint32(l4) <= uint32(gf) {
		goto bv
	}
	gk = gf
bw:
	m.StepsLeft = b - 1
	l5 = Fn3994(m, l3, gk, l1, lZ)
	a = m.M
	b = m.StepsLeft
	yn = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	l6 = *(*int32)(unsafe.Add(a, uint32(yo)))
	l7 = 0
	yp = *(*int32)(unsafe.Add(a, uint32(l6)))
	yq = *(*int32)(unsafe.Add(a, uint32(yp)+28))
	m.StepsLeft = b - 1
	m.T0[yq].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l6, yi, l7, 200, l5, l7)
	a = m.M
	b = m.StepsLeft
	q = l5
	ad = gk
bx:
	yr = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if yr == 1 {
		goto by
	}
bz:
	zO = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if zO != 1 {
		goto b
	}
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if zP != 1 {
		goto b
	}
	zQ = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if zQ&1 == 0 {
		goto b
	}
	zR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	dp = *(*int32)(unsafe.Add(a, uint32(zS)))
	zT = *(*int32)(unsafe.Add(a, uint32(dp)))
	zU = *(*int32)(unsafe.Add(a, uint32(zT)+36))
	m.StepsLeft = b - 1
	gz = m.T0[zU].(func(*base.Module, int32) int32)(m, dp)
	a = m.M
	b = m.StepsLeft
	if gz == 0 {
		a4 = dp
		goto F
	}
	zV = *(*int32)(unsafe.Add(a, uint32(gz)+64))
	if zV != 9 {
		a4 = dp
		goto F
	}
	mx = gz
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(mx)+40))
	zW = *(*int32)(unsafe.Add(a, uint32(dq)))
	zX = *(*int32)(unsafe.Add(a, uint32(zW)+36))
	m.StepsLeft = b - 1
	gA = m.T0[zX].(func(*base.Module, int32) int32)(m, dq)
	a = m.M
	b = m.StepsLeft
	if gA == 0 {
		a4 = dq
		goto F
	}
	zY = *(*int32)(unsafe.Add(a, uint32(gA)+64))
	if zY == 9 {
		mx = gA
		goto bA
	}
	a4 = dq
F:
	zZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+36))
	m.StepsLeft = b - 1
	gB = m.T0[z0].(func(*base.Module, int32) int32)(m, a4)
	a = m.M
	b = m.StepsLeft
	if gB == 0 {
		a5 = a4
		goto t
	}
	my = *(*int32)(unsafe.Add(a, uint32(gB)+64))
	if base.B2i32(4 <= uint32(my))&base.B2i32(my != 8) != 0 {
		goto V
	}
	dr = *(*int32)(unsafe.Add(a, uint32(gB)+40))
	z1 = *(*int32)(unsafe.Add(a, uint32(dr)))
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)+36))
	m.StepsLeft = b - 1
	gC = m.T0[z2].(func(*base.Module, int32) int32)(m, dr)
	a = m.M
	b = m.StepsLeft
	if gC == 0 {
		a5 = dr
		goto t
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(gC)+64))
	if z3 != 9 {
		a5 = dr
		goto t
	}
	mz = gC
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = *(*int32)(unsafe.Add(a, uint32(mz)+40))
	z4 = *(*int32)(unsafe.Add(a, uint32(ds)))
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)+36))
	m.StepsLeft = b - 1
	gD = m.T0[z5].(func(*base.Module, int32) int32)(m, ds)
	a = m.M
	b = m.StepsLeft
	if gD == 0 {
		a5 = ds
		goto t
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(gD)+64))
	if z6 == 9 {
		mz = gD
		goto bB
	}
	a5 = ds
t:
	z7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)+60))
	m.StepsLeft = b - 1
	a6 = m.T0[z8].(func(*base.Module, int32) int32)(m, a5)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		goto V
	}
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+48)))
	if z9 != 1 {
		goto bC
	}
V:
	Aa = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if Aa != 1 {
		goto b
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Ac = *(*int32)(unsafe.Add(a, uint32(Ab)+20))
	m.StepsLeft = b - 1
	Ad = Fn3887(m, Ac, 8593134, 66)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, Ad)
	a = m.M
	b = m.StepsLeft
b:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = aj
	gV = c + 484
	gW = c + 296
	m.StepsLeft = b - 1
	Cl = Fn3997(m, q, 4, aj, gV, gW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Cm = Fn3997(m, q, 8, Cl, gV, gW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Cn = Fn3997(m, q, 16, Cm, gV, gW)
	a = m.M
	b = m.StepsLeft
	if Cn == aj {
		goto bD
	}
	oh = -1
	R = *(*int32)(unsafe.Add(a, uint32(c)+296))
	N = *(*int32)(unsafe.Add(a, uint32(c)+484))
	Ct = base.B2i32(R < N)
	if R < N {
		goto bE
	}
	Cu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)))
	bc = *(*int32)(unsafe.Add(a, uint32(Cv+N<<2)))
	oi = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	if oi != 0 {
		goto bF
	}
bG:
	CS = *(*int32)(unsafe.Add(a, uint32(t)))
	CT = *(*int32)(unsafe.Add(a, uint32(CS)+24))
	m.StepsLeft = b - 1
	m.T0[CT].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = ad
d:
	tR = 0
	m.StepsLeft = b - 1
	in = Fn3999(m, l0, l1, c+60, tR, l2, c+196, k)
	a = m.M
	b = m.StepsLeft
	if F <= tR {
		Y = c
		Z = in
		goto i
	}
	if in != 0 {
		Y = c
		Z = in
		goto i
	}
	p = l2
W:
	HU = *(*int32)(unsafe.Add(a, uint32(aH)))
	tV = *(*int32)(unsafe.Add(a, uint32(c)+200))
	tW = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+308)) = uint16(tW)
	tX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = tX
	HV = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = HV
	tY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = tY
	Jt = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = Jt
	Ju = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = Ju
	Jv = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = Jv
	Jw = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = Jw
	Jx = *(*int64)(unsafe.Add(a, uint32(p)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = Jx
	Jy = *(*int64)(unsafe.Add(a, uint32(p)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = Jy
	Jz = *(*int64)(unsafe.Add(a, uint32(p)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = Jz
	JA = *(*int64)(unsafe.Add(a, uint32(p)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = JA
	JB = *(*int64)(unsafe.Add(a, uint32(p)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = JB
	HW = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = HW
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = p
	tZ = F - 1
	t0 = base.I32_div_u_s(tW, F)
	if tY&4 != 0 {
		goto bH
	}
bI:
	if tZ != 0 {
		goto bJ
	}
	t1 = tX
bK:
	HZ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H0 = *(*int32)(unsafe.Add(a, uint32(HZ)))
	uD = *(*int64)(unsafe.Add(a, uint32(H0)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = uD
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = uD
	t2 = 1
	m.StepsLeft = b - 1
	t3 = Fn4000(m, l0, l1, c+304, c+8, HU, tV, t1&t2, k)
	a = m.M
	b = m.StepsLeft
	if t3|base.B2i32(F == t2) != 0 {
		Y = c
		Z = t3
		goto i
	}
	ao = p + 32
	ap = c + 336
	t4 = 8
	eK = aH + t4
	ip = tZ
	iq = t4
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t5 = 4
	H1 = *(*int32)(unsafe.Add(a, uint32(eK-t5)))
	JC = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = JC
	JD = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = JD
	JE = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = JE
	JF = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = JF
	JG = *(*int64)(unsafe.Add(a, uint32(ao)+32))
	*(*int64)(unsafe.Add(a, uint32(ap)+32)) = JG
	JH = *(*int64)(unsafe.Add(a, uint32(ao)+40))
	*(*int64)(unsafe.Add(a, uint32(ap)+40)) = JH
	JI = *(*int64)(unsafe.Add(a, uint32(ao)+48))
	*(*int64)(unsafe.Add(a, uint32(ap)+48)) = JI
	H2 = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	*(*int32)(unsafe.Add(a, uint32(ap)+56)) = H2
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = 0
	H3 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = H3
	H4 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+308)) = uint16(H4)
	t6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = t6
	JJ = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = JJ
	JK = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = JK
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = p
	if t6&t5 != 0 {
		goto bM
	}
bN:
	if ip != 1 {
		goto bO
	}
	t7 = 0
bP:
	H7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)))
	uE = *(*int64)(unsafe.Add(a, uint32(H8+iq)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = uE
	*(*int64)(unsafe.Add(a, uint32(c))) = uE
	t8 = 1
	m.StepsLeft = b - 1
	H9 = Fn4000(m, l0, l1, c+304, c, H1, tV, t7&t8, 0)
	a = m.M
	b = m.StepsLeft
	if H9 != 0 {
		Y = c
		Z = t8
		goto i
	}
	t9 = ip - 1
	if t9 != 0 {
		eK = eK + 4
		ip = t9
		iq = iq + 8
		goto bL
	}
	Y = c
	Z = 0
i:
	if 0 < cC {
		goto bQ
	}
X:
	Ic = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = Ic - 1
	cp = Y
	cq = Z
	goto r
a3:
	iQ = 0
	aH = iQ
	cC = iQ
	goto E
bR:
	*(*int32)(unsafe.Add(a, uint32(ct))) = z
	iS = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = iS
	if F == iS {
		aH = ct
		cC = iP
		goto E
	}
	bz = 4
	cx = F
	eV = ct
	eW = iP
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(eQ)))
	va = *(*int32)(unsafe.Add(a, uint32(cy)+32))
	if uint32(va) <= 87 {
		goto bT
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz == 0 {
		goto Y
	}
	eX = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	eY = (0-eX)&7 + eX
	eZ = eY + 88
	vc = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	if base.B2i32(uint32(vc) < uint32(eZ))|base.B2i32(uint32(eZ) < uint32(eX)) != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = eZ
	if eY != 0 {
		A = eY
		goto Z
	}
Y:
	m.StepsLeft = b - 1
	vd = Fn2611(m, cy, 88)
	a = m.M
	b = m.StepsLeft
	e0 = vd
bU:
	if e0 != 0 {
		A = e0
		goto Z
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	iR = *(*int32)(unsafe.Add(a, uint32(c+304)))
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(z)+44)) = bu
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = iR
	uf = -2
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = uf
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+12)) = uint8(cw)
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = iR
	*(*int64)(unsafe.Add(a, uint32(z))) = uf
	*(*uint16)(unsafe.Add(a, uint32(z)+52)) = uint16(cw)
	*(*int64)(unsafe.Add(a, uint32(z)+56)) = bu
	*(*uint16)(unsafe.Add(a, uint32(z)+64)) = uint16(cw)
	*(*int64)(unsafe.Add(a, uint32(z)+68)) = bu
	*(*uint16)(unsafe.Add(a, uint32(z)+76)) = uint16(cw)
	*(*int64)(unsafe.Add(a, uint32(z)+80)) = bu
	*(*int64)(unsafe.Add(a, uint32(z)+28)) = bu
	*(*int64)(unsafe.Add(a, uint32(z)+34)) = bu
	goto bR
a4:
	m.StepsLeft = b - 1
	u7 = Fn2612(m, cu, 88)
	a = m.M
	b = m.StepsLeft
	eU = u7
	goto a5
bV:
	aH = cB
	cC = F
	goto E
bW:
	if cx <= eW {
		goto bX
	}
	iV = cx
	cB = eV
bY:
	e3 = eW + 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e3
	*(*int32)(unsafe.Add(a, uint32(bz+cB))) = A
	if F != e3 {
		bz = bz + 4
		cx = iV
		eV = cB
		eW = e3
		goto bS
	}
	goto bV
Z:
	iT = *(*int32)(unsafe.Add(a, uint32(c+304)))
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(A)+44)) = bv
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = iT
	ug = -2
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = ug
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+12)) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = iT
	*(*int64)(unsafe.Add(a, uint32(A))) = ug
	*(*uint16)(unsafe.Add(a, uint32(A)+52)) = uint16(cA)
	*(*int64)(unsafe.Add(a, uint32(A)+56)) = bv
	*(*uint16)(unsafe.Add(a, uint32(A)+64)) = uint16(cA)
	*(*int64)(unsafe.Add(a, uint32(A)+68)) = bv
	*(*uint16)(unsafe.Add(a, uint32(A)+76)) = uint16(cA)
	*(*int64)(unsafe.Add(a, uint32(A)+80)) = bv
	*(*int64)(unsafe.Add(a, uint32(A)+28)) = bv
	*(*int64)(unsafe.Add(a, uint32(A)+34)) = bv
	goto bW
bT:
	m.StepsLeft = b - 1
	vb = Fn2612(m, cy, 88)
	a = m.M
	b = m.StepsLeft
	e0 = vb
	goto bU
bX:
	iU = 1
	e1 = cx<<(uint(iU)%32) | iU
	m.StepsLeft = b - 1
	e2 = Fn11164(m, eQ, e1, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto bZ
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e2
	iV = e1
	cB = e2
	goto bY
bZ:
	base.MemoryCopy(m, e2, eV, bz)
	goto b0
a8:
	vh = *(*int32)(unsafe.Add(a, uint32(iZ)+8))
	if vh != 0 {
		k = U
		goto a
	}
	goto a9
b1:
	k = jD
	goto a
s:
	jD = 1
	jE = i2 + jD
	if jE != 101 {
		at = cN
		aI = cO
		i1 = cR + 40
		aJ = cP
		aK = cQ
		i2 = jE
		aL = cS
		goto ba
	}
	goto b1
bb:
	i4 = 1
	i5 = *(*int32)(unsafe.Add(a, uint32(e4)+64))
	if base.B2i32(9 < uint32(i5))|base.B2i32(i4<<(uint(i5)%32)&775 == 0) != 0 {
		k = i4
		goto a
	}
	cN = at
	cO = aI
	cP = aJ
	cQ = aK
	cR = e4
	cS = aL
	goto s
bc:
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+48)))
	if vt != 0 {
		goto b2
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+16)))
	if at&1 != 0 {
		goto b3
	}
	i7 = 1
	if (i6^aK)&i7 != 0 {
		k = i7
		goto a
	}
	e5 = aK
b4:
	i8 = *(*int32)(unsafe.Add(a, uint32(aM)+44))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+8))
	if i9 <= 0 {
		cN = at
		cO = aI
		cP = aJ
		cQ = e5
		cR = aM
		cS = aL
		goto s
	}
	vu = *(*int32)(unsafe.Add(a, uint32(i8)))
	cE = at
	aN = aI
	bA = aJ
	aO = aL
	e6 = 0
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ja = vu + e6*12
	cF = *(*int32)(unsafe.Add(a, uint32(ja)+8))
	vv = *(*int32)(unsafe.Add(a, uint32(ja)+4))
	if vv == 1 {
		goto b6
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if e7 <= 0 {
		aP = cE
		aQ = aN
		aR = bA
		aS = aO
		goto u
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if cE&1 != 0 {
		goto b7
	}
	jc = 1
	if bA == 0 {
		k = jc
		goto a
	}
	vx = int32(*(*uint16)(unsafe.Add(a, uint32(e8))))
	if aO != vx {
		k = jc
		goto a
	}
	cG = aO
b8:
	jd = 1
	je = 0
	if e7 == jd {
		aP = je
		aQ = aN
		aR = jd
		aS = cG
		goto u
	}
	e9 = e8 + 2
	jf = e7 - 1
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vy = int32(*(*uint16)(unsafe.Add(a, uint32(e9))))
	if vy != cG {
		goto ca
	}
	jg = jf - 1
	if jg != 0 {
		e9 = e9 + 2
		jf = jg
		goto b9
	}
	aP = je
	aQ = aN
	aR = 1
	aS = cG
u:
	jh = e6 + 1
	if i9 != jh {
		cE = aP
		aN = aQ
		bA = aR
		aO = aS
		e6 = jh
		goto b5
	}
	cN = aP
	cO = aQ
	cP = aR
	cQ = e5
	cR = aM
	cS = aS
	goto s
b2:
	k = 1
	goto a
b3:
	e5 = i6
	goto b4
b6:
	if cE&1 != 0 {
		goto cb
	}
	if base.B2i32(aN != cF)|bA != 0 {
		k = 1
		goto a
	}
	jb = 0
	aP = jb
	aQ = aN
	aR = jb
	aS = aO
	goto u
cb:
	aP = 0
	aQ = cF
	aR = bA
	aS = aO
	goto u
b7:
	vw = int32(*(*uint16)(unsafe.Add(a, uint32(e8))))
	cG = vw
	goto b8
ca:
	k = 1
	goto a
bd:
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+59)))
	jj = vD
	goto be
bg:
	k = 2
	goto a
bh:
	jn = jm
	goto bi
bj:
	vK = *(*int32)(unsafe.Add(a, uint32(jo)))
	cK = cI
	aT = fa
	bC = fb
	ff = 0
	aU = fd
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jq = vK + ff*12
	cL = *(*int32)(unsafe.Add(a, uint32(jq)+8))
	vL = *(*int32)(unsafe.Add(a, uint32(jq)+4))
	if vL == 1 {
		goto cd
	}
	fg = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if fg <= 0 {
		aV = cK
		aW = aT
		aX = bC
		aY = aU
		goto v
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if cK&1 != 0 {
		goto ce
	}
	js = 1
	if bC == 0 {
		k = js
		goto a
	}
	vN = int32(*(*uint16)(unsafe.Add(a, uint32(fh))))
	if aU != vN {
		k = js
		goto a
	}
	cM = aU
cf:
	jt = 1
	ju = 0
	if fg == jt {
		aV = ju
		aW = aT
		aX = jt
		aY = cM
		goto v
	}
	fi = fh + 2
	jv = fg - 1
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vO = int32(*(*uint16)(unsafe.Add(a, uint32(fi))))
	if vO != cM {
		goto ch
	}
	jw = jv - 1
	if jw != 0 {
		fi = fi + 2
		jv = jw
		goto cg
	}
	aV = ju
	aW = aT
	aX = 1
	aY = cM
v:
	jx = ff + 1
	if jx != jp {
		cK = aV
		aT = aW
		bC = aX
		ff = jx
		aU = aY
		goto cc
	}
	jy = aV
	jz = aW
	jA = aX
	jB = aY
	goto bk
cd:
	if cK&1 != 0 {
		goto ci
	}
	if base.B2i32(aT != cL)|bC != 0 {
		k = 1
		goto a
	}
	jr = 0
	aV = jr
	aW = aT
	aX = jr
	aY = aU
	goto v
ci:
	aV = 0
	aW = cL
	aX = bC
	aY = aU
	goto v
ce:
	vM = int32(*(*uint16)(unsafe.Add(a, uint32(fh))))
	cM = vM
	goto cf
ch:
	k = 1
	goto a
aa:
	eJ = c + 100
	if au == 3 {
		goto cj
	}
	tU = 1
	m.StepsLeft = b - 1
	HA = Fn3999(m, l0, l1, c+60, tU, eJ, c+196, k)
	a = m.M
	b = m.StepsLeft
	if HA != 0 {
		Y = c
		Z = tU
		goto i
	}
	HB = *(*int32)(unsafe.Add(a, uint32(o)))
	HC = *(*int32)(unsafe.Add(a, uint32(HB)+28))
	m.StepsLeft = b - 1
	m.T0[HC].(func(*base.Module, int32, int32))(m, o, c+72)
	a = m.M
	b = m.StepsLeft
	switch au - 1 {
	case 0:
		goto ck
	case 1:
		goto cl
	default:
	}
	HD = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	HE = *(*int32)(unsafe.Add(a, uint32(o)))
	HF = *(*int32)(unsafe.Add(a, uint32(HE)+48))
	m.StepsLeft = b - 1
	m.T0[HF].(func(*base.Module, int32, int32))(m, o, HD)
	a = m.M
	b = m.StepsLeft
	HG = *(*int32)(unsafe.Add(a, uint32(o)))
	HH = *(*int32)(unsafe.Add(a, uint32(HG)+16))
	m.StepsLeft = b - 1
	m.T0[HH].(func(*base.Module, int32, int32))(m, o, 0-by)
	a = m.M
	b = m.StepsLeft
	io = c + 484
ab:
	HS = *(*int32)(unsafe.Add(a, uint32(o)))
	HT = *(*int32)(unsafe.Add(a, uint32(HS)+188))
	m.StepsLeft = b - 1
	m.T0[HT].(func(*base.Module, int32, int32))(m, o, io)
	a = m.M
	b = m.StepsLeft
	p = eJ
	goto W
e:
	Hq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Hr = *(*int32)(unsafe.Add(a, uint32(Hq)))
	tS = *(*int32)(unsafe.Add(a, uint32(Hr)))
	Hs = *(*int32)(unsafe.Add(a, uint32(tS)))
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs)+12))
	m.StepsLeft = b - 1
	Hu = m.T0[Ht].(func(*base.Module, int32, int32, int32) int32)(m, tS, l1, c+304)
	a = m.M
	b = m.StepsLeft
	Hv = *(*int32)(unsafe.Add(a, uint32(o)))
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)+28))
	m.StepsLeft = b - 1
	m.T0[Hw].(func(*base.Module, int32, int32))(m, o, c+484)
	a = m.M
	b = m.StepsLeft
	if Hu != 1 {
		goto aa
	}
	Y = c
	Z = 1
	goto i
bl:
	cT = 0
	if E == cT {
		au = cT
		goto n
	}
	vR = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if vR&1 == 0 {
		au = cT
		goto n
	}
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(E)+58)))
	if vS == 1 {
		goto cm
	}
	m.StepsLeft = b - 1
	jF = Fn3987(m, E)
	a = m.M
	b = m.StepsLeft
	vU = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+58)) = uint8(vU)
	*(*uint8)(unsafe.Add(a, uint32(E)+59)) = uint8(jF)
	fk = jF
cn:
	if fk&255 == 0 {
		au = cT
		goto n
	}
	jG = 0
	vV = *(*int32)(unsafe.Add(a, uint32(E)+40))
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	jH = *(*int32)(unsafe.Add(a, uint32(vW)))
	if E != jH {
		goto co
	}
	fl = jG
cp:
	v2 = *(*int32)(unsafe.Add(a, uint32(E)))
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)+84))
	m.StepsLeft = b - 1
	v4 = m.T0[v3].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	if v4 != 0 {
		goto cq
	}
	jP = fl
cr:
	bE = base.B2i32(jP == 1)
ac:
	switch fk&255 - 1 {
	case 0, 1:
		goto cs
	case 2:
		goto ct
	case 3:
		goto cu
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
n:
	wy = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if wy == 1 {
		goto cv
	}
cw:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if au != 3 {
		goto cx
	}
cy:
	*(*int64)(unsafe.Add(a, uint32(c)+484)) = -2
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(c)+316)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = ar
	wE = 100
	*(*uint16)(unsafe.Add(a, uint32(c)+308)) = uint16(wE)
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = av
	*(*uint16)(unsafe.Add(a, uint32(c)+360)) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(c)+364)) = ar
	*(*uint16)(unsafe.Add(a, uint32(c)+372)) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = ar
	*(*uint16)(unsafe.Add(a, uint32(c)+384)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = av
	*(*int64)(unsafe.Add(a, uint32(c)+388)) = ar
	*(*uint16)(unsafe.Add(a, uint32(c)+348)) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(c)+340)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+332)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+324)) = ar
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if wF != 0 {
		goto cz
	}
	j4 = 2
cA:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = j4
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = c + 484
	wG = *(*int32)(unsafe.Add(a, uint32(o)))
	wH = *(*int32)(unsafe.Add(a, uint32(wG)+28))
	m.StepsLeft = b - 1
	m.T0[wH].(func(*base.Module, int32, int32))(m, o, c+84)
	a = m.M
	b = m.StepsLeft
	wI = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = c + 72
	if wI != 1 {
		goto e
	}
	wJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if wJ != 0 {
		goto ad
	}
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if wK&144 == 0 {
		goto ad
	}
	wL = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if wL != 1 {
		goto e
	}
	wM = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	wN = *(*int32)(unsafe.Add(a, uint32(wM)+20))
	m.StepsLeft = b - 1
	wO = Fn3887(m, wN, 8602053, 64)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, wO)
	a = m.M
	b = m.StepsLeft
	goto e
cm:
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(E)+59)))
	fk = vT
	goto cn
co:
	jI = 0
	bD = jH
	jJ = 102
	jK = jG
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = jJ - 1
	if jL == 0 {
		bE = jI
		goto ac
	}
	vX = *(*int32)(unsafe.Add(a, uint32(bD)))
	vY = *(*int32)(unsafe.Add(a, uint32(vX)+20))
	m.StepsLeft = b - 1
	jM = m.T0[vY].(func(*base.Module, int32) int32)(m, bD)
	a = m.M
	b = m.StepsLeft
	if jM == -2147483648 {
		bE = jI
		goto ac
	}
	jN = jM + jK
	vZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)+72))
	m.StepsLeft = b - 1
	v1 = m.T0[v0].(func(*base.Module, int32) int32)(m, bD)
	a = m.M
	b = m.StepsLeft
	jO = *(*int32)(unsafe.Add(a, uint32(v1)+40))
	if jO != E {
		bD = jO
		jJ = jL
		jK = jN
		goto cB
	}
	fl = jN
	goto cp
cq:
	jP = 0 - fl
	goto cr
g:
	wb = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if wb != 1 {
		au = K
		goto n
	}
	jW = (K - 1) & 255 << 2
	wc = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[23])))
	wd = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[24])))
	we = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	wf = *(*int32)(unsafe.Add(a, uint32(we)+20))
	m.StepsLeft = b - 1
	wg = Fn3887(m, wf, 8629065, 29)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	wh = Fn3887(m, wg, wd, wc)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	wi = Fn3887(m, wh, 8628685, 7)
	a = m.M
	b = m.StepsLeft
	wj = *(*int32)(unsafe.Add(a, uint32(l0)))
	wk = *(*int32)(unsafe.Add(a, uint32(wj)+44))
	m.StepsLeft = b - 1
	bF = m.T0[wk].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	wl = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if wl == 0 {
		goto cC
	}
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+58)))
	if wm == 1 {
		goto cD
	}
	m.StepsLeft = b - 1
	jX = Fn3987(m, bF)
	a = m.M
	b = m.StepsLeft
	wo = 1
	*(*uint8)(unsafe.Add(a, uint32(bF)+58)) = uint8(wo)
	*(*uint8)(unsafe.Add(a, uint32(bF)+59)) = uint8(jX)
	jY = jX
cE:
	jZ = jY << 2 & 1020
	wp = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[25])))
	wq = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[26])))
	j0 = wp
	j1 = wq
cF:
	m.StepsLeft = b - 1
	wr = Fn3887(m, wi, j1, j0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ws = Fn3887(m, wr, 8628247, 8)
	a = m.M
	b = m.StepsLeft
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	j2 = 1
	j3 = int32(uint32(wt)>>(uint(j2)%32)) & 12
	wu = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[27])))
	wv = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	ww = Fn3887(m, ws, wu, wv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	wx = Fn3887(m, ww, 8623502, j2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, wx)
	a = m.M
	b = m.StepsLeft
	au = K
	goto n
cG:
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if wa&24 != 0 {
		goto cH
	}
	jV = 2
cI:
	K = jV
	goto g
cu:
	jT = 2
	if bE == 0 {
		K = jT
		goto g
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if v8 == 0 {
		K = jT
		goto g
	}
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if v9&24 != 0 {
		goto cJ
	}
	jU = 2
cK:
	K = jU
	goto g
ct:
	jQ = 1
	if bE == 0 {
		K = jQ
		goto g
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if v6 == 0 {
		K = jQ
		goto g
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	jR = 24
	if v7&jR == jR {
		goto cL
	}
	jS = 1
cM:
	K = jS
	goto g
cs:
	if bE == 0 {
		goto cN
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if v5 != 0 {
		goto cG
	}
	K = 3
	goto g
cN:
	K = 2
	goto g
cL:
	jS = 3
	goto cM
cJ:
	jU = 3
	goto cK
cH:
	jV = 3
	goto cI
cC:
	j0 = 4
	j1 = 8509385
	goto cF
cD:
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+59)))
	jY = wn
	goto cE
cv:
	wz = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	wA = *(*int32)(unsafe.Add(a, uint32(wz)+20))
	m.StepsLeft = b - 1
	wB = Fn3887(m, wA, 8466543, 24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, wB)
	a = m.M
	b = m.StepsLeft
	goto cw
cx:
	wC = *(*int32)(unsafe.Add(a, uint32(o)))
	wD = *(*int32)(unsafe.Add(a, uint32(wC)+220))
	m.StepsLeft = b - 1
	m.T0[wD].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	goto cy
cz:
	j4 = av
	goto cA
ad:
	wP = *(*int32)(unsafe.Add(a, uint32(l0)))
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+44))
	m.StepsLeft = b - 1
	fm = m.T0[wQ].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	if fm == 0 {
		goto e
	}
	wR = *(*int32)(unsafe.Add(a, uint32(fm)))
	wS = *(*int32)(unsafe.Add(a, uint32(wR)+84))
	m.StepsLeft = b - 1
	wT = m.T0[wS].(func(*base.Module, int32) int32)(m, fm)
	a = m.M
	b = m.StepsLeft
	if wT != 0 {
		goto e
	}
	wU = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j5 = *(*int32)(unsafe.Add(a, uint32(wU)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j5)+4))
	if j7 != 0 {
		goto cO
	}
cP:
	wW = *(*int32)(unsafe.Add(a, uint32(j6)))
	wX = *(*int32)(unsafe.Add(a, uint32(wW)+60))
	m.StepsLeft = b - 1
	fn = m.T0[wX].(func(*base.Module, int32) int32)(m, j6)
	a = m.M
	b = m.StepsLeft
	if fn == 0 {
		goto e
	}
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+48)))
	if wY != 0 {
		goto e
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(fn)+44))
	wZ = *(*int32)(unsafe.Add(a, uint32(j8)+8))
	j9 = 1
	if base.B2i32(wZ != j9)|base.B2i32(by != j9) != 0 {
		goto e
	}
	ka = *(*int32)(unsafe.Add(a, uint32(j8)))
	w0 = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	if w0 != 1 {
		goto e
	}
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+8))
	kc = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = kc
	cU = *(*int32)(unsafe.Add(a, uint32(kc)))
	w1 = *(*int32)(unsafe.Add(a, uint32(cU)+32))
	if uint32(w1) <= 11 {
		goto cQ
	}
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if cV == 0 {
		goto ae
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	fp = (0-fo)&7 + fo
	fq = fp + 12
	w3 = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	if base.B2i32(uint32(w3) < uint32(fq))|base.B2i32(uint32(fq) < uint32(fo)) != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = fq
	if fp != 0 {
		f = fp
		goto cR
	}
ae:
	m.StepsLeft = b - 1
	w4 = Fn2611(m, cU, 12)
	a = m.M
	b = m.StepsLeft
	fr = w4
cS:
	if fr == 0 {
		goto cT
	}
	f = fr
cR:
	w5 = *(*int32)(unsafe.Add(a, uint32(c+296)))
	fs = *(*int32)(unsafe.Add(a, uint32(c+208)))
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = fs
	*(*int32)(unsafe.Add(a, uint32(f))) = ft
	if ft < fs {
		goto cU
	}
	kd = 0
cV:
	*(*int32)(unsafe.Add(a, uint32(f))) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w7 = m.G0
	aw = w7 - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = ke
	bG = kb + 4
	kf = *(*int32)(unsafe.Add(a, uint32(bG)))
	if kf == 0 {
		goto cW
	}
	fA = kf
cX:
	m.G0 = aw + 16
	xi = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	kh = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	fC = fB & 536870911
	xj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cY = fC + xj
	xk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if xk < cY {
		goto cY
	}
cZ:
	if fC == 0 {
		goto af
	}
	kl = 0
	if fC != 1 {
		goto c0
	}
	kq = kl
c1:
	kr = 3
	ks = kq << (uint(kr) % 32)
	xq = *(*int32)(unsafe.Add(a, uint32(f)))
	xr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	If = *(*int64)(unsafe.Add(a, uint32(ks+kh)))
	*(*int64)(unsafe.Add(a, uint32(ks+(xq+xr<<(uint(kr)%32))))) = If
af:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cZ < 2 {
		goto G
	}
	kt = *(*int32)(unsafe.Add(a, uint32(f)))
	xs = *(*int32)(unsafe.Add(a, uint32(kt)+4))
	ku = xs
	fE = kt + 8
	bI = 1
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uh = *(*int64)(unsafe.Add(a, uint32(fE)))
	if uint32(ku+1) < uint32(base.I32_wrap_i64(uh)) {
		goto c3
	}
	if bI == cZ {
		goto G
	}
	G = bI
	fF = bI
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	is = *(*int64)(unsafe.Add(a, uint32(bJ+fF<<3)))
	bK = base.I32_wrap_i64(int64(uint64(is) >> 32))
	bL = base.I32_wrap_i64(is)
	v = G
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = v << 3
	ac = v
	fG = bJ - 8 + bM
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kw = 0
	if ac <= kw {
		aZ = kw
		goto c7
	}
	ui = *(*int64)(unsafe.Add(a, uint32(fG)))
	if uint32(bK+1) < uint32(base.I32_wrap_i64(ui)) {
		goto c8
	}
	kx = 1
	ky = ac - kx
	if uint32(bL) <= uint32(base.I32_wrap_i64(int64(uint64(ui)>>32))+kx) {
		ac = ky
		fG = fG - 8
		goto c6
	}
	aZ = ky + 1
c7:
	if v == aZ {
		goto c9
	}
	kQ = aZ << 3
	fL = bJ + kQ
	fM = aZ + 1
	if v == fM {
		goto da
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bM+bJ-4)))
	if uint32(bK) < uint32(kV) {
		goto db
	}
	kW = bK
dc:
	kX = *(*int32)(unsafe.Add(a, uint32(fL)))
	if uint32(bL) < uint32(kX) {
		goto dd
	}
	kY = kX
de:
	if G <= v {
		goto w
	}
	bN = G - v
	if v <= aZ {
		goto df
	}
	ld = 0
	if v+1 != G {
		goto dg
	}
	ll = ld
dh:
	fP = 3
	lm = ll << (uint(fP) % 32)
	ln = *(*int32)(unsafe.Add(a, uint32(f)))
	Iq = *(*int64)(unsafe.Add(a, uint32(ln+v<<(uint(fP)%32)+lm)))
	*(*int64)(unsafe.Add(a, uint32(lm+(ln+fM<<(uint(fP)%32))))) = Iq
w:
	xz = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(xz+kQ))) = base.I64_extend_i32_u(kY) | base.I64_extend_i32_u(kW)<<32
	c4 = G - v + aZ + 1
ag:
	lo = fF + 1
	if lo < cZ {
		G = c4
		fF = lo
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c4
G:
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(kb)+12)))
	if xA&1 == 0 {
		goto di
	}
	f7 = f
dj:
	lH = *(*int32)(unsafe.Add(a, uint32(f7)))
	lI = *(*int32)(unsafe.Add(a, uint32(f7+8)))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if lJ != 0 {
		goto dk
	}
	da = 65535
dl:
	f8 = 0
	if lI == f8 {
		dc = f8
		goto ah
	}
	bP = lH
	bQ = f8
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if uint32(f9) <= uint32(da) {
		goto dn
	}
	lO = bQ
do:
	dc = lO
ah:
	switch dc + 1 {
	case 0:
		goto dp
	case 1:
		goto e
	default:
	}
	xV = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if xV == 1 {
		goto dq
	}
	lP = lJ
dr:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	lQ = 1
	dd = *(*int32)(unsafe.Add(a, uint32(c)+208))
	lR = *(*int32)(unsafe.Add(a, uint32(c)+212))
	ay = c + 484
	if dc == lQ {
		goto ds
	}
	gd = dd ^ lR
	if gd&(gd-1) == 0 {
		goto dt
	}
	lU = 0
	x4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)+132))
	m.StepsLeft = b - 1
	m.T0[x5].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, a1, lU, 1, dd, lR, lU, ay, ay)
	a = m.M
	b = m.StepsLeft
ai:
	x6 = *(*int32)(unsafe.Add(a, uint32(o)))
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+28))
	m.StepsLeft = b - 1
	m.T0[x7].(func(*base.Module, int32, int32))(m, o, ay)
	a = m.M
	b = m.StepsLeft
	goto aa
cO:
	wV = *(*int32)(unsafe.Add(a, uint32(j7)+8))
	if wV != 0 {
		goto e
	}
	goto cP
cT:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	m.StepsLeft = b - 1
	w2 = Fn2612(m, cU, 12)
	a = m.M
	b = m.StepsLeft
	fr = w2
	goto cS
cU:
	m.StepsLeft = b - 1
	w6 = Fn4037(m, w5, fs)
	a = m.M
	b = m.StepsLeft
	kd = w6
	goto cV
du:
	m.StepsLeft = b - 1
	Fn624(m, 8518415, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 2
	cW = *(*int32)(unsafe.Add(a, uint32(ke)))
	w8 = *(*int32)(unsafe.Add(a, uint32(cW)+32))
	if uint32(w8) <= 11 {
		goto dv
	}
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if cX == 0 {
		goto aj
	}
	fu = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	fv = (0-fu)&7 + fu
	fw = fv + 12
	xa = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	if base.B2i32(uint32(xa) < uint32(fw))|base.B2i32(uint32(fw) < uint32(fu)) != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = fw
	if fv != 0 {
		ax = fv
		goto dw
	}
aj:
	m.StepsLeft = b - 1
	xb = Fn2611(m, cW, 12)
	a = m.M
	b = m.StepsLeft
	fx = xb
dx:
	if fx == 0 {
		goto dy
	}
	ax = fx
dw:
	xc = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	fy = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = fz
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = fy
	*(*int32)(unsafe.Add(a, uint32(ax))) = fz
	if fz < fy {
		goto dz
	}
	kg = 0
dA:
	*(*int32)(unsafe.Add(a, uint32(ax))) = kg
	*(*int32)(unsafe.Add(a, uint32(bG))) = ax
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+5)))
	if xe == 0 {
		goto du
	}
	xf = int32(*(*int8)(unsafe.Add(a, uint32(bG)+4)))
	xg = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	m.StepsLeft = b - 1
	Fn4079(m, xf, ax, 0, xg)
	a = m.M
	b = m.StepsLeft
	xh = *(*int32)(unsafe.Add(a, uint32(bG)))
	fA = xh
	goto cX
dy:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	m.StepsLeft = b - 1
	w9 = Fn2612(m, cW, 12)
	a = m.M
	b = m.StepsLeft
	fx = w9
	goto dx
dz:
	m.StepsLeft = b - 1
	xd = Fn4037(m, xc, fy)
	a = m.M
	b = m.StepsLeft
	kg = xd
	goto dA
cY:
	m.StepsLeft = b - 1
	ki = Fn11164(m, xi, cY, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	kj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if kj <= 0 {
		goto ak
	}
	kk = kj << 3
	if kk == 0 {
		goto ak
	}
	xl = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, ki, xl, kk)
ak:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(f))) = ki
	goto cZ
c0:
	bH = 0
	km = kl
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xm = *(*int32)(unsafe.Add(a, uint32(f)))
	xn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	kn = 3
	ko = bH + kh
	Id = *(*int64)(unsafe.Add(a, uint32(ko)))
	*(*int64)(unsafe.Add(a, uint32(xm+xn<<(uint(kn)%32)+bH))) = Id
	xo = *(*int32)(unsafe.Add(a, uint32(f)))
	xp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	kp = 8
	Ie = *(*int64)(unsafe.Add(a, uint32(ko+kp)))
	*(*int64)(unsafe.Add(a, uint32(xo+xp<<(uint(kn)%32)+bH+kp))) = Ie
	fD = km + 2
	if fB&536870910 != fD {
		bH = bH + 16
		km = fD
		goto dB
	}
	if fB&1 == 0 {
		goto af
	}
	kq = fD
	goto c1
c3:
	kv = bI + 1
	if cZ != kv {
		ku = base.I32_wrap_i64(int64(uint64(uh) >> 32))
		fE = fE + 8
		bI = kv
		goto c2
	}
	goto G
c8:
	v = ac - 1
	goto c5
c9:
	if v < G {
		goto dC
	}
	kP = bJ
dD:
	*(*int64)(unsafe.Add(a, uint32(kP+v<<3))) = is
	c4 = G + 1
	goto ag
dC:
	fH = G - v
	fI = fH & 3
	if fI != 0 {
		goto dE
	}
	fK = fH
dF:
	if uint32(v-G) <= 4294967292 {
		goto dG
	}
dH:
	xy = *(*int32)(unsafe.Add(a, uint32(f)))
	kP = xy
	goto dD
dE:
	kz = fI
	fJ = G << 3
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xt = *(*int32)(unsafe.Add(a, uint32(f)))
	kA = xt + fJ
	kB = 8
	Ig = *(*int64)(unsafe.Add(a, uint32(kA-kB)))
	*(*int64)(unsafe.Add(a, uint32(kA))) = Ig
	kC = kz - 1
	if kC != 0 {
		kz = kC
		fJ = fJ - kB
		goto dI
	}
	fK = fH - fI
	goto dF
dG:
	kD = 3
	kE = fK + 4
	a0 = fK<<(uint(kD)%32) + v<<(uint(kD)%32) - 32
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xu = *(*int32)(unsafe.Add(a, uint32(f)))
	kF = xu + a0
	kG = 32
	kH = 24
	Ih = *(*int64)(unsafe.Add(a, uint32(kF+kH)))
	*(*int64)(unsafe.Add(a, uint32(kF+kG))) = Ih
	xv = *(*int32)(unsafe.Add(a, uint32(f)))
	kI = xv + a0
	kJ = 16
	Ii = *(*int64)(unsafe.Add(a, uint32(kI+kJ)))
	*(*int64)(unsafe.Add(a, uint32(kI+kH))) = Ii
	xw = *(*int32)(unsafe.Add(a, uint32(f)))
	kK = xw + a0
	kL = 8
	Ij = *(*int64)(unsafe.Add(a, uint32(kK+kL)))
	*(*int64)(unsafe.Add(a, uint32(kK+kJ))) = Ij
	xx = *(*int32)(unsafe.Add(a, uint32(f)))
	kM = xx + a0
	Ik = *(*int64)(unsafe.Add(a, uint32(kM)))
	*(*int64)(unsafe.Add(a, uint32(kM+kL))) = Ik
	kN = 4
	kO = kE - kN
	if kN < kO {
		kE = kO
		a0 = a0 - kG
		goto dJ
	}
	goto dH
da:
	uj = *(*int64)(unsafe.Add(a, uint32(fL)))
	kR = base.I32_wrap_i64(int64(uint64(uj) >> 32))
	if uint32(kR) < uint32(bK) {
		goto dK
	}
	kS = kR
dL:
	kT = base.I32_wrap_i64(uj)
	if uint32(bL) < uint32(kT) {
		goto dM
	}
	kU = kT
dN:
	*(*int64)(unsafe.Add(a, uint32(fL))) = base.I64_extend_i32_u(kS)<<32 | base.I64_extend_i32_u(kU)
	c4 = G
	goto ag
dK:
	kS = bK
	goto dL
dM:
	kU = bL
	goto dN
db:
	kW = kV
	goto dc
dd:
	kY = bL
	goto de
df:
	if bN&1 != 0 {
		goto dO
	}
	fN = bN
dP:
	if G == v+1 {
		goto w
	}
	k3 = fN << 3
	k4 = 0
	if k4 < ac {
		goto dQ
	}
	k5 = k4
dR:
	c0 = k3 + k5<<3
	c1 = k3 + bM - 8
	k6 = fN + 2
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(f)))
	Im = *(*int64)(unsafe.Add(a, uint32(c1+k7)))
	*(*int64)(unsafe.Add(a, uint32(k7+c0))) = Im
	k8 = *(*int32)(unsafe.Add(a, uint32(f)))
	k9 = 8
	In = *(*int64)(unsafe.Add(a, uint32(c1+k8-k9)))
	*(*int64)(unsafe.Add(a, uint32(k8+c0-k9))) = In
	la = 16
	lb = 2
	lc = k6 - lb
	if lb < lc {
		c0 = c0 - la
		c1 = c1 - la
		k6 = lc
		goto dS
	}
	goto w
dO:
	kZ = bN - 1
	k0 = 3
	k1 = kZ << (uint(k0) % 32)
	k2 = *(*int32)(unsafe.Add(a, uint32(f)))
	Il = *(*int64)(unsafe.Add(a, uint32(k2+bM+k1)))
	*(*int64)(unsafe.Add(a, uint32(k1+(k2+fM<<(uint(k0)%32))))) = Il
	fN = kZ
	goto dP
dQ:
	k5 = ac
	goto dR
dg:
	le = 0
	if le < ac {
		goto dT
	}
	lf = le
dU:
	lg = ld
	c2 = lf<<3 + 16
	c3 = bM
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lh = *(*int32)(unsafe.Add(a, uint32(f)))
	li = 8
	Io = *(*int64)(unsafe.Add(a, uint32(lh+c3)))
	*(*int64)(unsafe.Add(a, uint32(lh+c2-li))) = Io
	lj = *(*int32)(unsafe.Add(a, uint32(f)))
	Ip = *(*int64)(unsafe.Add(a, uint32(lj+c3+li)))
	*(*int64)(unsafe.Add(a, uint32(lj+c2))) = Ip
	lk = 16
	fO = lg + 2
	if bN&-2 != fO {
		lg = fO
		c2 = c2 + lk
		c3 = c3 + lk
		goto dV
	}
	if bN&1 == 0 {
		goto w
	}
	ll = fO
	goto dh
dT:
	lf = ac
	goto dU
di:
	lp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = lp
	c5 = *(*int32)(unsafe.Add(a, uint32(lp)))
	xB = *(*int32)(unsafe.Add(a, uint32(c5)+32))
	if uint32(xB) <= 11 {
		goto dW
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if c6 == 0 {
		goto al
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	fR = (0-fQ)&7 + fQ
	fS = fR + 12
	xD = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	if base.B2i32(uint32(xD) < uint32(fS))|base.B2i32(uint32(fS) < uint32(fQ)) != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = fS
	if fR != 0 {
		n = fR
		goto dX
	}
al:
	m.StepsLeft = b - 1
	xE = Fn2611(m, c5, 12)
	a = m.M
	b = m.StepsLeft
	fT = xE
dY:
	if fT == 0 {
		goto dZ
	}
	n = fT
dX:
	xF = *(*int32)(unsafe.Add(a, uint32(c+296)))
	fU = *(*int32)(unsafe.Add(a, uint32(c+208)))
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = fV
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = fU
	*(*int32)(unsafe.Add(a, uint32(n))) = fV
	if fV < fU {
		goto d0
	}
	lq = 0
d1:
	*(*int32)(unsafe.Add(a, uint32(n))) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c7 = 0
	fW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fW <= c7 {
		c8 = c7
		bO = c7
		goto am
	}
	ls = *(*int32)(unsafe.Add(a, uint32(f)))
	xH = *(*int32)(unsafe.Add(a, uint32(ls)))
	if xH != 0 {
		c8 = c7
		bO = 0
		goto am
	}
	xI = *(*int32)(unsafe.Add(a, uint32(ls)+4))
	lt = 1
	c8 = xI + lt
	bO = lt
am:
	if bO < fW {
		goto d2
	}
	c9 = c8
d3:
	if uint32(c9) <= 1114110 {
		goto d4
	}
an:
	f7 = n
	goto dj
dZ:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	m.StepsLeft = b - 1
	xC = Fn2612(m, c5, 12)
	a = m.M
	b = m.StepsLeft
	fT = xC
	goto dY
d0:
	m.StepsLeft = b - 1
	xG = Fn4037(m, xF, fU)
	a = m.M
	b = m.StepsLeft
	lq = xG
	goto d1
d2:
	fX = c8
	fY = bO << 3
	lu = fW - bO
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(f)))
	uk = *(*int64)(unsafe.Add(a, uint32(xJ+fY)))
	lv = base.I32_wrap_i64(uk) - 1
	fZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	lw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if fZ < lw {
		goto d6
	}
	lx = 1
	ly = lw<<(uint(lx)%32) | lx
	m.StepsLeft = b - 1
	f0 = Fn4037(m, lr, ly)
	a = m.M
	b = m.StepsLeft
	f1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < f1 {
		goto d7
	}
	f2 = f1
d8:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ly
	*(*int32)(unsafe.Add(a, uint32(n))) = f0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f2 + 1
	*(*int64)(unsafe.Add(a, uint32(f0+f2<<3))) = base.I64_extend_i32_u(fX) | base.I64_extend_i32_u(lv)<<32
d9:
	lA = 1
	lB = base.I32_wrap_i64(int64(uint64(uk)>>32)) + lA
	lC = lu - lA
	if lC != 0 {
		fX = lB
		fY = fY + 8
		lu = lC
		goto d5
	}
	c9 = lB
	goto d3
d6:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = fZ + 1
	xK = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(xK+fZ<<3))) = base.I64_extend_i32_u(fX) | base.I64_extend_i32_u(lv)<<32
	goto d9
d7:
	lz = f1 << 3
	if lz != 0 {
		goto ea
	}
eb:
	xM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f2 = xM
	goto d8
ea:
	xL = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, f0, xL, lz)
	goto eb
d4:
	f3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if f3 < lD {
		goto ec
	}
	lE = 1
	lF = lD<<(uint(lE)%32) | lE
	m.StepsLeft = b - 1
	f4 = Fn4037(m, lr, lF)
	a = m.M
	b = m.StepsLeft
	f5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < f5 {
		goto ed
	}
	f6 = f5
ee:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = lF
	*(*int32)(unsafe.Add(a, uint32(n))) = f4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f6 + 1
	*(*int64)(unsafe.Add(a, uint32(f4+f6<<3))) = base.I64_extend_i32_u(c9) | 4785070309113856
	goto an
ec:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f3 + 1
	xN = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(xN+f3<<3))) = base.I64_extend_i32_u(c9) | 4785070309113856
	goto an
ed:
	lG = f5 << 3
	if lG != 0 {
		goto ef
	}
eg:
	xP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f6 = xP
	goto ee
ef:
	xO = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, f4, xO, lG)
	goto eg
dp:
	xR = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if xR != 1 {
		goto e
	}
	xS = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	xT = *(*int32)(unsafe.Add(a, uint32(xS)+20))
	m.StepsLeft = b - 1
	xU = Fn3887(m, xT, 8588487, 50)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, xU)
	a = m.M
	b = m.StepsLeft
	goto e
dk:
	da = 255
	goto dl
dn:
	xQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if uint32(f9) <= uint32(xQ) {
		goto eh
	}
	gc = bQ
ei:
	lN = bP + 8
	if lN != lH+lI<<3 {
		bP = lN
		bQ = gc
		goto dm
	}
	lO = gc
	goto do
eh:
	db = f9
	ga = bQ
	gb = c + 208 + bQ<<2
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ga == 2 {
		dc = -1
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = db
	lK = ga + 1
	lL = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if uint32(da) < uint32(lL) {
		goto ek
	}
	lM = lL
el:
	if uint32(db) < uint32(lM) {
		db = db + 1
		ga = lK
		gb = gb + 4
		goto ej
	}
	gc = lK
	goto ei
ek:
	lM = da
	goto el
dq:
	xW = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+20))
	m.StepsLeft = b - 1
	xY = Fn3887(m, xX, 8477444, 30)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, xY)
	a = m.M
	b = m.StepsLeft
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	lP = xZ
	goto dr
ds:
	lS = 0
	x0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+120))
	m.StepsLeft = b - 1
	m.T0[x1].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, a1, lS, 1, dd, lS, ay, ay)
	a = m.M
	b = m.StepsLeft
	goto ai
dt:
	if lP&lQ != 0 {
		goto em
	}
	lT = 65535
en:
	x2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)+108))
	m.StepsLeft = b - 1
	m.T0[x3].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, a1, 0, 1, dd, gd^lT, 0, ay, ay)
	a = m.M
	b = m.StepsLeft
	goto ai
em:
	lT = 255
	goto en
f:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = X
	Dp = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if Dp != 1 {
		goto d
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(l0)))
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)+44))
	m.StepsLeft = b - 1
	Ds = m.T0[Dr].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	if Ds == 0 {
		goto d
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if Dt != 0 {
		goto d
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if base.B2i32(oQ&3 != 2)|oQ&4 != 0 {
		goto d
	}
	Du = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Du != 0 {
		goto d
	}
	Dv = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if Dv != 0 {
		goto d
	}
	Dw = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if Dw != 0 {
		goto d
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if Dx != 0 {
		goto d
	}
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dR
	oR = c + 208
	Dy = *(*int32)(unsafe.Add(a, uint32(l0)))
	Dz = *(*int32)(unsafe.Add(a, uint32(Dy)+44))
	m.StepsLeft = b - 1
	oS = m.T0[Dz].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+40))
	DA = *(*int32)(unsafe.Add(a, uint32(oT)+8))
	if DA != 2 {
		B = dR
		goto j
	}
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+8))
	oW = *(*int32)(unsafe.Add(a, uint32(oU)+12))
	if oW != 0 {
		goto eo
	}
ep:
	DC = *(*int32)(unsafe.Add(a, uint32(oV)))
	DD = *(*int32)(unsafe.Add(a, uint32(DC)+24))
	m.StepsLeft = b - 1
	DE = m.T0[DD].(func(*base.Module, int32, int32) int32)(m, oV, l1)
	a = m.M
	b = m.StepsLeft
	if DE != oS {
		B = dR
		goto j
	}
	DF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	DG = *(*int32)(unsafe.Add(a, uint32(DF)))
	dS = *(*int32)(unsafe.Add(a, uint32(DG)))
	oX = 0
	*(*int32)(unsafe.Add(a, uint32(oR))) = oX
	DH = *(*int32)(unsafe.Add(a, uint32(dS)))
	DI = *(*int32)(unsafe.Add(a, uint32(DH)+36))
	m.StepsLeft = b - 1
	g1 = m.T0[DI].(func(*base.Module, int32) int32)(m, dS)
	a = m.M
	b = m.StepsLeft
	if g1 == oX {
		be = dS
		goto H
	}
	DJ = *(*int32)(unsafe.Add(a, uint32(g1)+64))
	if DJ != 9 {
		be = dS
		goto H
	}
	oY = g1
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(oY)+40))
	DK = *(*int32)(unsafe.Add(a, uint32(dT)))
	DL = *(*int32)(unsafe.Add(a, uint32(DK)+36))
	m.StepsLeft = b - 1
	g2 = m.T0[DL].(func(*base.Module, int32) int32)(m, dT)
	a = m.M
	b = m.StepsLeft
	if g2 == 0 {
		be = dT
		goto H
	}
	DM = *(*int32)(unsafe.Add(a, uint32(g2)+64))
	if DM == 9 {
		oY = g2
		goto eq
	}
	be = dT
H:
	DN = *(*int32)(unsafe.Add(a, uint32(be)))
	DO = *(*int32)(unsafe.Add(a, uint32(DN)+36))
	m.StepsLeft = b - 1
	dU = m.T0[DO].(func(*base.Module, int32) int32)(m, be)
	a = m.M
	b = m.StepsLeft
	if dU == 0 {
		B = be
		goto j
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(dU)+64))
	if 4 <= uint32(oZ) {
		goto er
	}
es:
	*(*int32)(unsafe.Add(a, uint32(oR))) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+40))
	DP = *(*int32)(unsafe.Add(a, uint32(dV)))
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)+36))
	m.StepsLeft = b - 1
	g3 = m.T0[DQ].(func(*base.Module, int32) int32)(m, dV)
	a = m.M
	b = m.StepsLeft
	if g3 == 0 {
		B = dV
		goto j
	}
	DR = *(*int32)(unsafe.Add(a, uint32(g3)+64))
	if DR != 9 {
		B = dV
		goto j
	}
	o0 = g3
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = *(*int32)(unsafe.Add(a, uint32(o0)+40))
	DS = *(*int32)(unsafe.Add(a, uint32(dW)))
	DT = *(*int32)(unsafe.Add(a, uint32(DS)+36))
	m.StepsLeft = b - 1
	g4 = m.T0[DT].(func(*base.Module, int32) int32)(m, dW)
	a = m.M
	b = m.StepsLeft
	if g4 == 0 {
		B = dW
		goto j
	}
	DU = *(*int32)(unsafe.Add(a, uint32(g4)+64))
	if DU == 9 {
		o0 = g4
		goto et
	}
	B = dW
j:
	if B == 0 {
		goto d
	}
	h = c + 304
	DV = *(*int32)(unsafe.Add(a, uint32(c)+208))
	DW = m.G0
	d = DW - 352
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = DV
	*(*int32)(unsafe.Add(a, uint32(d)+348)) = l1
	DX = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if DX == 0 {
		goto eu
	}
	DY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if DY == 0 {
		goto ev
	}
	DZ = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if DZ == 0 {
		goto ew
	}
	D0 = *(*int32)(unsafe.Add(a, uint32(B)))
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)+40))
	m.StepsLeft = b - 1
	J = m.T0[D1].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = J
	if J == 0 {
		goto ex
	}
	D2 = *(*int32)(unsafe.Add(a, uint32(J)+40))
	D3 = *(*int32)(unsafe.Add(a, uint32(D2)+8))
	if D3 != 2 {
		goto ey
	}
	D4 = *(*int32)(unsafe.Add(a, uint32(J)))
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)+44))
	m.StepsLeft = b - 1
	D6 = m.T0[D5].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	if D6 != 0 {
		goto ez
	}
	D7 = *(*int32)(unsafe.Add(a, uint32(J)))
	D8 = *(*int32)(unsafe.Add(a, uint32(D7)+48))
	m.StepsLeft = b - 1
	D9 = m.T0[D8].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	if D9 == 0 {
		goto eA
	}
	o9 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(o9)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(o9)
c:
	m.G0 = d + 352
	Fk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+308)))
	if Fk == 1 {
		goto eB
	}
	b4 = 0
	Fm = m.G0
	e = Fm - 80
	m.G0 = e
	Fn = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if Fn != 1 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	*(*int64)(unsafe.Add(a, uint32(e)+68)) = -2
	if ee != 0 {
		goto eC
	}
	S = 65535
eD:
	Fo = *(*int32)(unsafe.Add(a, uint32(B)))
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)+60))
	m.StepsLeft = b - 1
	ef = m.T0[Fp].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	b = m.StepsLeft
	if ef == 0 {
		bn = b4
		goto l
	}
	Fq = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+48)))
	if Fq != 0 {
		bn = b4
		goto l
	}
	qr = *(*int32)(unsafe.Add(a, uint32(ef)+44))
	Fr = *(*int32)(unsafe.Add(a, uint32(qr)+8))
	if Fr == 0 {
		bn = b4
		goto l
	}
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	Fs = *(*int32)(unsafe.Add(a, uint32(qs)+4))
	if Fs != 1 {
		bn = b4
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(qs)+8))
	Ft = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+12)))
	if Ft&1 != 0 {
		bn = ee
		goto l
	}
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = qt
	qu = e + 8
	qv = e + 76
	eg = *(*int32)(unsafe.Add(a, uint32(qt)))
	Fu = *(*int32)(unsafe.Add(a, uint32(eg)+32))
	if uint32(Fu) <= 11 {
		goto eE
	}
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	if eh == 0 {
		goto ao
	}
	hi = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	hj = (0-hi)&7 + hi
	hk = hj + 12
	Fw = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	if base.B2i32(uint32(Fw) < uint32(hk))|base.B2i32(uint32(hk) < uint32(hi)) != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = hk
	if hj != 0 {
		g = hj
		goto eF
	}
ao:
	m.StepsLeft = b - 1
	Fx = Fn2611(m, eg, 12)
	a = m.M
	b = m.StepsLeft
	hl = Fx
eG:
	if hl == 0 {
		goto eH
	}
	g = hl
eF:
	Fy = *(*int32)(unsafe.Add(a, uint32(qv)))
	hm = *(*int32)(unsafe.Add(a, uint32(qu)))
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = hn
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hm
	*(*int32)(unsafe.Add(a, uint32(g))) = hn
	if hn < hm {
		goto eI
	}
	qw = 0
eJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = qw
	qx = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = qx
	qy = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if qy == 0 {
		goto eK
	}
	hu = qy
eL:
	qA = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+8))
	hw = hv & 536870911
	FK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ek = hw + FK
	FL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if FL < ek {
		goto eM
	}
eN:
	if hw == 0 {
		goto ap
	}
	qE = 0
	if hw != 1 {
		goto eO
	}
	qJ = qE
eP:
	qK = 3
	qL = qJ << (uint(qK) % 32)
	FS = *(*int32)(unsafe.Add(a, uint32(g)))
	FT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I6 = *(*int64)(unsafe.Add(a, uint32(qL+qA)))
	*(*int64)(unsafe.Add(a, uint32(qL+(FS+FT<<(uint(qK)%32))))) = I6
ap:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if el < 2 {
		goto I
	}
	qM = *(*int32)(unsafe.Add(a, uint32(g)))
	FU = *(*int32)(unsafe.Add(a, uint32(qM)+4))
	qN = FU
	hy = qM + 8
	b6 = 1
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ux = *(*int64)(unsafe.Add(a, uint32(hy)))
	if uint32(qN+1) < uint32(base.I32_wrap_i64(ux)) {
		goto eR
	}
	if b6 == el {
		goto I
	}
	H = b6
	hz = b6
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	ix = *(*int64)(unsafe.Add(a, uint32(b7+hz<<3)))
	b8 = base.I32_wrap_i64(int64(uint64(ix) >> 32))
	b9 = base.I32_wrap_i64(ix)
	x = H
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = x << 3
	ak = x
	hA = b7 - 8 + ca
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qP = 0
	if ak <= qP {
		bl = qP
		goto eV
	}
	uy = *(*int64)(unsafe.Add(a, uint32(hA)))
	if uint32(b8+1) < uint32(base.I32_wrap_i64(uy)) {
		goto eW
	}
	qQ = 1
	qR = ak - qQ
	if uint32(b9) <= uint32(base.I32_wrap_i64(int64(uint64(uy)>>32))+qQ) {
		ak = qR
		hA = hA - 8
		goto eU
	}
	bl = qR + 1
eV:
	if x == bl {
		goto eX
	}
	q9 = bl << 3
	hF = b7 + q9
	hG = bl + 1
	if x == hG {
		goto eY
	}
	re = *(*int32)(unsafe.Add(a, uint32(ca+b7-4)))
	if uint32(b8) < uint32(re) {
		goto eZ
	}
	rf = b8
e0:
	rg = *(*int32)(unsafe.Add(a, uint32(hF)))
	if uint32(b9) < uint32(rg) {
		goto e1
	}
	rh = rg
e2:
	if H <= x {
		goto x
	}
	cb = H - x
	if x <= bl {
		goto e3
	}
	rw = 0
	if x+1 != H {
		goto e4
	}
	rE = rw
e5:
	hJ = 3
	rF = rE << (uint(hJ) % 32)
	rG = *(*int32)(unsafe.Add(a, uint32(g)))
	Jh = *(*int64)(unsafe.Add(a, uint32(rG+x<<(uint(hJ)%32)+rF)))
	*(*int64)(unsafe.Add(a, uint32(rF+(rG+hG<<(uint(hJ)%32))))) = Jh
x:
	F1 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(F1+q9))) = base.I64_extend_i32_u(rh) | base.I64_extend_i32_u(rf)<<32
	eq = H - x + bl + 1
aq:
	rH = hz + 1
	if rH < el {
		H = eq
		hz = rH
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = eq
I:
	rI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if rI == 0 {
		goto J
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(g)))
	cc = 0
	er = rJ
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(er)))
	if uint32(cd) <= uint32(S) {
		goto e7
	}
	hQ = cc
e8:
	if hQ <= 0 {
		goto J
	}
	F2 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if F2 == 1 {
		goto e9
	}
fa:
	es = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hQ == 1 {
		goto fb
	}
	rR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hR = rR ^ es
	if hR&(hR-1) == 0 {
		goto fc
	}
	rU = 0
	rV = e + 68
	Ga = *(*int32)(unsafe.Add(a, uint32(r)))
	Gb = *(*int32)(unsafe.Add(a, uint32(Ga)+132))
	m.StepsLeft = b - 1
	m.T0[Gb].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, r, rU, 1, es, rR, rU, rV, rV)
	a = m.M
	b = m.StepsLeft
ar:
	Gc = *(*int32)(unsafe.Add(a, uint32(r)))
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)+28))
	m.StepsLeft = b - 1
	m.T0[Gd].(func(*base.Module, int32, int32))(m, r, e+68)
	a = m.M
	b = m.StepsLeft
k:
	m.G0 = e + 80
	goto d
bm:
	x9 = *(*int32)(unsafe.Add(a, uint32(lY)+8))
	if x9 != 0 {
		X = a2
		goto f
	}
	goto bn
bo:
	ye = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	yf = *(*int32)(unsafe.Add(a, uint32(ye)+20))
	m.StepsLeft = b - 1
	yg = Fn3887(m, yf, 8491038, 34)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, yg)
	a = m.M
	b = m.StepsLeft
	goto bp
K:
	Ch = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if Ch != 1 {
		goto b
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)+20))
	m.StepsLeft = b - 1
	Ck = Fn3887(m, Cj, 8597403, 48)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, Ck)
	a = m.M
	b = m.StepsLeft
	goto b
fd:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+548)) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = bT
	A5 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	A6 = m.G0
	u = A6 - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bT
	mT = 8
	gI = u + 12
	gJ = u + mT
	m.StepsLeft = b - 1
	A7 = Fn3997(m, q, 4, bT, gI, gJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	A8 = Fn3997(m, q, mT, A7, gI, gJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mU = Fn3997(m, q, 16, A8, gI, gJ)
	a = m.M
	b = m.StepsLeft
	if mU != 0 {
		goto fe
	}
ff:
	m.G0 = u + 32
	if base.B2i32(mU != 0) == 0 {
		goto fg
	}
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = cr
	m6 = 4
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = m6
	aC = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+496)) = uint16(aC)
	*(*int64)(unsafe.Add(a, uint32(c)+500)) = cr
	*(*uint16)(unsafe.Add(a, uint32(c)+508)) = uint16(aC)
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = cr
	*(*uint16)(unsafe.Add(a, uint32(c)+520)) = uint16(aC)
	*(*int64)(unsafe.Add(a, uint32(c)+524)) = cr
	*(*uint16)(unsafe.Add(a, uint32(c)+532)) = uint16(aC)
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = cr
	Bp = *(*int32)(unsafe.Add(a, uint32(a6)))
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)+16))
	m.StepsLeft = b - 1
	m.T0[Bq].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, a6, c+484, l1, aC, aC, m6)
	a = m.M
	b = m.StepsLeft
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if aC < m7 {
		goto fh
	}
fi:
	dA = c + 484
	na = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(dA)+52)) = 0
	nb = *(*int32)(unsafe.Add(a, uint32(dA)))
	if a8 < nb {
		goto fj
	}
	nm = a8
fk:
	if nm&1 == 0 {
		goto as
	}
	Bt = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if Bt != 0 {
		goto fl
	}
as:
	Bu = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if Bu != 1 {
		goto b
	}
	Bv = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)+20))
	m.StepsLeft = b - 1
	Bx = Fn3887(m, Bw, 8601584, 58)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, Bx)
	a = m.M
	b = m.StepsLeft
	goto b
m:
	A1 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if A1 != 1 {
		goto b
	}
	A2 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)+20))
	m.StepsLeft = b - 1
	A4 = Fn3887(m, A3, 8584835, 60)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, A4)
	a = m.M
	b = m.StepsLeft
	goto b
fm:
	AH = *(*int32)(unsafe.Add(a, uint32(L)+40))
	mG = *(*int32)(unsafe.Add(a, uint32(AH)))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+12))
	if mH != 0 {
		goto fn
	}
fo:
	mI = *(*int32)(unsafe.Add(a, uint32(mG)+8))
	AJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	AK = *(*int32)(unsafe.Add(a, uint32(AJ)+60))
	m.StepsLeft = b - 1
	mJ = m.T0[AK].(func(*base.Module, int32) int32)(m, mI)
	a = m.M
	b = m.StepsLeft
	if mJ == 0 {
		goto m
	}
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(mJ)+48)))
	if AL != 0 {
		goto m
	}
	AM = *(*int32)(unsafe.Add(a, uint32(L)+40))
	mK = *(*int32)(unsafe.Add(a, uint32(AM)))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+20))
	if mL != 0 {
		goto fp
	}
fq:
	mM = *(*int32)(unsafe.Add(a, uint32(mK)+16))
	AO = *(*int32)(unsafe.Add(a, uint32(mM)))
	AP = *(*int32)(unsafe.Add(a, uint32(AO)+60))
	m.StepsLeft = b - 1
	mN = m.T0[AP].(func(*base.Module, int32) int32)(m, mM)
	a = m.M
	b = m.StepsLeft
	if mN == 0 {
		goto m
	}
	AQ = int32(*(*uint8)(unsafe.Add(a, uint32(mN)+48)))
	if AQ != 0 {
		goto m
	}
	mO = *(*int32)(unsafe.Add(a, uint32(a6)+44))
	AR = *(*int32)(unsafe.Add(a, uint32(mO)))
	AS = *(*int32)(unsafe.Add(a, uint32(mO)+8))
	mP = 12
	gH = AR + AS*mP
	AT = *(*int32)(unsafe.Add(a, uint32(gH-mP)))
	mQ = *(*int32)(unsafe.Add(a, uint32(gH-8)))
	switch mQ {
	case 0:
		goto fr
	case 1:
		mR = mQ
		goto at
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	AF = m.G0
	ai = AF - 1056
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = 8402548
	gG = ai + 32
	m.StepsLeft = b - 1
	Fn3720(m, gG, 8452071, ai+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(ai))) = gG
	AG = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, AG, 8631474, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = gG
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if ge == 0 {
		X = a2
		goto f
	}
	q = ge
	ad = a2
	goto bx
bq:
	X = 0
	goto f
br:
	m.StepsLeft = b - 1
	yk = Fn2612(m, de, 20)
	a = m.M
	b = m.StepsLeft
	gj = yk
	goto bt
bv:
	gk = l4
	goto bw
by:
	l8 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	az = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	ys = *(*int32)(unsafe.Add(a, uint32(l8)+20))
	m.StepsLeft = b - 1
	yt = Fn3887(m, ys, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	yu = m.G0
	s = yu - 32
	m.G0 = s
	gl = s + 20
	yv = *(*int32)(unsafe.Add(a, uint32(az)))
	yw = *(*int32)(unsafe.Add(a, uint32(yv)+4))
	m.StepsLeft = b - 1
	dg = Fn3887(m, yw, 8573300, 8)
	a = m.M
	b = m.StepsLeft
	yx = *(*int32)(unsafe.Add(a, uint32(dg)))
	yy = *(*int32)(unsafe.Add(a, uint32(yx-12)))
	m.StepsLeft = b - 1
	yz = Fn805(m, gl, dg+yy+28)
	a = m.M
	b = m.StepsLeft
	l9 = 25946928
	yA = m.G0
	ae = yA - 16
	m.G0 = ae
	ma = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = l9
	yB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[29]))))
	if yB != -1 {
		goto fs
	}
ft:
	yC = *(*int32)(unsafe.Add(a, _consts[30]))
	mb = yC - 1
	yD = *(*int32)(unsafe.Add(a, uint32(ma)+12))
	mc = *(*int32)(unsafe.Add(a, uint32(ma)+8))
	if uint32(mb) < uint32((yD-mc)>>2) {
		goto fu
	}
fv:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fw:
	yE = *(*int32)(unsafe.Add(a, uint32(gm)))
	yF = *(*int32)(unsafe.Add(a, uint32(yE)+28))
	m.StepsLeft = b - 1
	yG = m.T0[yF].(func(*base.Module, int32, int32) int32)(m, gm, 10)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn806(m, gl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn659(m, dg, yG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn651(m, dg)
	a = m.M
	b = m.StepsLeft
	yH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 0 < yH {
		goto fx
	}
fy:
	m.G0 = s + 32
	goto bz
fs:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ae + 4
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ae + 12
	m.StepsLeft = b - 1
	Fn605(m, l9, ae+8, 186)
	a = m.M
	b = m.StepsLeft
	goto ft
fz:
	m.G0 = ae + 16
	goto fw
fu:
	gm = *(*int32)(unsafe.Add(a, uint32(mc+mb<<2)))
	if gm != 0 {
		goto fz
	}
	goto fv
fA:
	zL = m.G0
	Q = zL + -64
	m.G0 = Q
	zM = int32(*(*uint16)(unsafe.Add(a, _consts[31])))
	*(*uint16)(unsafe.Add(a, uint32(Q)+48)) = uint16(zM)
	Ir = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(Q)+40)) = Ir
	Is = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(Q)+32)) = Is
	It = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = It
	Iu = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = Iu
	Iv = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = Iv
	Iw = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(Q))) = Iw
	if dk == 0 {
		goto au
	}
	dn = dk
	do = 32
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zN = int32(*(*uint8)(unsafe.Add(a, uint32(dn&15)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(Q+do))) = uint8(zN)
	if uint32(dn) < 16 {
		goto au
	}
	if 17 < uint32(do) {
		dn = int32(uint32(dn) >> 4)
		do = do - 1
		goto fB
	}
au:
	m.StepsLeft = b - 1
	Fn10871(m, Q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fC:
	m.StepsLeft = b - 1
	Fn155(m, 8493326)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fx:
	dh = 0
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yI = *(*int32)(unsafe.Add(a, uint32(az)))
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)+4))
	m.StepsLeft = b - 1
	yK = Fn3887(m, yJ, 8629189, 5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	yL = Fn658(m, yK, dh)
	a = m.M
	b = m.StepsLeft
	md = 2
	m.StepsLeft = b - 1
	yM = Fn3887(m, yL, 8629114, md)
	a = m.M
	b = m.StepsLeft
	yN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	yO = *(*int32)(unsafe.Add(a, uint32(yN)))
	yP = *(*int32)(unsafe.Add(a, uint32(yO+dh<<(uint(md)%32))))
	me = 1
	yQ = *(*int32)(unsafe.Add(a, uint32(az)))
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)+4))
	m.StepsLeft = b - 1
	yS = Fn3887(m, yR, 8539854, me)
	a = m.M
	b = m.StepsLeft
	gn = me
	a3 = 0
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yT = *(*int32)(unsafe.Add(a, uint32(yP+int32(uint32(a3)>>3)&536870908)))
	if int32(uint32(yT)>>(uint(a3)%32))&1 != 0 {
		goto fF
	}
	mq = gn
fG:
	mr = a3 + 1
	if mr != 128 {
		gn = mq
		a3 = mr
		goto fE
	}
	zw = *(*int32)(unsafe.Add(a, uint32(az)))
	zx = *(*int32)(unsafe.Add(a, uint32(zw)+4))
	m.StepsLeft = b - 1
	zy = Fn3887(m, zx, 8539784, 1)
	a = m.M
	b = m.StepsLeft
	gx = s + 20
	zz = *(*int32)(unsafe.Add(a, uint32(az)))
	dm = *(*int32)(unsafe.Add(a, uint32(zz)+4))
	zA = *(*int32)(unsafe.Add(a, uint32(dm)))
	zB = *(*int32)(unsafe.Add(a, uint32(zA-12)))
	m.StepsLeft = b - 1
	zC = Fn805(m, gx, dm+zB+28)
	a = m.M
	b = m.StepsLeft
	ms = 25946928
	zD = m.G0
	ah = zD - 16
	m.G0 = ah
	mt = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ms
	zE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[29]))))
	if zE != -1 {
		goto fH
	}
fI:
	zF = *(*int32)(unsafe.Add(a, _consts[30]))
	mu = zF - 1
	zG = *(*int32)(unsafe.Add(a, uint32(mt)+12))
	mv = *(*int32)(unsafe.Add(a, uint32(mt)+8))
	if uint32(mu) < uint32((zG-mv)>>2) {
		goto fJ
	}
fK:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	goto fy
fF:
	if gn == 0 {
		goto fM
	}
fN:
	zs = *(*int32)(unsafe.Add(a, uint32(az)))
	zt = *(*int32)(unsafe.Add(a, uint32(zs)+4))
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	gw = s + 20
	if uint32((a3-33)&65535) < 94 {
		goto fO
	}
	mp = 8401508
fP:
	m.StepsLeft = b - 1
	Fn11121(m, gw, mp, s, 9, 10)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zu = Fn1018(m, gw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zv = Fn3887(m, zt, gw, zu)
	a = m.M
	b = m.StepsLeft
	mq = 0
	goto fG
fM:
	yU = *(*int32)(unsafe.Add(a, uint32(az)))
	bR = *(*int32)(unsafe.Add(a, uint32(yU)+4))
	m.StepsLeft = b - 1
	mf = Fn656(m, s+12, bR)
	a = m.M
	b = m.StepsLeft
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(mf))))
	if yV != 1 {
		goto L
	}
	yW = *(*int32)(unsafe.Add(a, uint32(bR)))
	yX = *(*int32)(unsafe.Add(a, uint32(yW-12)))
	V = bR + yX
	yY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(V)+24))
	yZ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+80)))
	if yZ == 1 {
		goto fQ
	}
	gp = s + 20
	m.StepsLeft = b - 1
	y1 = Fn805(m, gp, V+28)
	a = m.M
	b = m.StepsLeft
	mg = 25946928
	y2 = m.G0
	af = y2 - 16
	m.G0 = af
	mh = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = mg
	y3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[29]))))
	if y3 != -1 {
		goto fR
	}
fS:
	y4 = *(*int32)(unsafe.Add(a, _consts[30]))
	mi = y4 - 1
	y5 = *(*int32)(unsafe.Add(a, uint32(mh)+12))
	mj = *(*int32)(unsafe.Add(a, uint32(mh)+8))
	if uint32(mi) < uint32((y5-mj)>>2) {
		goto fT
	}
fU:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	Fn657(m, mf)
	a = m.M
	b = m.StepsLeft
	goto fN
av:
	if aA == 0 {
		goto y
	}
	di = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if yY&176 == 32 {
		goto fV
	}
	dj = 8582551
fW:
	gr = dj - 8582551
	if 0 < gr {
		goto fX
	}
fY:
	if 2 <= di {
		goto fZ
	}
f0:
	gu = 8582552 - dj
	if 0 < gu {
		goto f1
	}
f2:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 0
	goto L
fQ:
	y0 = *(*int32)(unsafe.Add(a, uint32(V)+76))
	ml = y0
	goto av
f3:
	y6 = *(*int32)(unsafe.Add(a, uint32(gq)))
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)+28))
	m.StepsLeft = b - 1
	mk = m.T0[y7].(func(*base.Module, int32, int32) int32)(m, gq, 32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn806(m, gp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = mk
	y8 = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+80)) = uint8(y8)
	ml = mk
	goto av
fR:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = af + 4
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = af + 12
	m.StepsLeft = b - 1
	Fn605(m, mg, af+8, 186)
	a = m.M
	b = m.StepsLeft
	goto fS
f4:
	m.G0 = af + 16
	goto f3
fT:
	gq = *(*int32)(unsafe.Add(a, uint32(mj+mi<<2)))
	if gq != 0 {
		goto f4
	}
	goto fU
y:
	zm = *(*int32)(unsafe.Add(a, uint32(bR)))
	zn = *(*int32)(unsafe.Add(a, uint32(zm-12)))
	dl = bR + zn
	zo = *(*int32)(unsafe.Add(a, uint32(dl)+16))
	zp = *(*int32)(unsafe.Add(a, uint32(dl)+24))
	mo = zo | 5 | base.B2i32(zp == 0)
	*(*int32)(unsafe.Add(a, uint32(dl)+16)) = mo
	zq = *(*int32)(unsafe.Add(a, uint32(dl)+20))
	if zq&mo != 0 {
		goto f5
	}
	goto L
fV:
	dj = 8582552
	goto fW
fX:
	y9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	za = *(*int32)(unsafe.Add(a, uint32(y9)+48))
	m.StepsLeft = b - 1
	zb = m.T0[za].(func(*base.Module, int32, int32, int32) int32)(m, aA, 8582551, gr)
	a = m.M
	b = m.StepsLeft
	if zb != gr {
		goto y
	}
	goto fY
fZ:
	if 2147483640 <= uint32(di) {
		goto fC
	}
	ag = di - 1
	if 12 <= uint32(di) {
		goto f6
	}
	*(*uint8)(unsafe.Add(a, uint32(s)+31)) = uint8(ag)
	gt = s + 20
f7:
	if ag != 0 {
		goto f8
	}
f9:
	mm = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+gt))) = uint8(mm)
	zc = *(*int32)(unsafe.Add(a, uint32(s)+20))
	zd = int32(*(*int8)(unsafe.Add(a, uint32(s)+31)))
	if zd < mm {
		goto ga
	}
	mn = s + 20
gb:
	ze = *(*int32)(unsafe.Add(a, uint32(aA)))
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+48))
	m.StepsLeft = b - 1
	zg = m.T0[zf].(func(*base.Module, int32, int32, int32) int32)(m, aA, mn, ag)
	a = m.M
	b = m.StepsLeft
	zh = int32(*(*int8)(unsafe.Add(a, uint32(s)+31)))
	if zh < 0 {
		goto gc
	}
gd:
	if ag != zg {
		goto y
	}
	goto f0
f6:
	dk = ag | 7 + 1
	m.StepsLeft = b - 1
	gs = Fn1061(m, dk)
	a = m.M
	b = m.StepsLeft
	if gs == 0 {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = gs
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = dk | -2147483648
	gt = gs
	goto f7
f8:
	base.MemoryFill(m, gt, ml, ag)
	goto f9
ga:
	mn = zc
	goto gb
gc:
	zi = *(*int32)(unsafe.Add(a, uint32(s)+20))
	m.StepsLeft = b - 1
	Fn1062(m, zi)
	a = m.M
	b = m.StepsLeft
	goto gd
f1:
	zj = *(*int32)(unsafe.Add(a, uint32(aA)))
	zk = *(*int32)(unsafe.Add(a, uint32(zj)+48))
	m.StepsLeft = b - 1
	zl = m.T0[zk].(func(*base.Module, int32, int32, int32) int32)(m, aA, dj, gu)
	a = m.M
	b = m.StepsLeft
	if zl != gu {
		goto y
	}
	goto f2
f5:
	zr = m.G0
	gv = zr - 16
	m.G0 = gv
	*(*int32)(unsafe.Add(a, uint32(gv))) = 8464649
	m.StepsLeft = b - 1
	Fn624(m, 8627506, gv)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fO:
	mp = 8534825
	goto fP
ge:
	zH = *(*int32)(unsafe.Add(a, uint32(gy)))
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+28))
	m.StepsLeft = b - 1
	zJ = m.T0[zI].(func(*base.Module, int32, int32) int32)(m, gy, 10)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn806(m, gx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn659(m, dm, zJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn651(m, dm)
	a = m.M
	b = m.StepsLeft
	mw = dh + 1
	zK = *(*int32)(unsafe.Add(a, uint32(q)))
	if mw < zK {
		dh = mw
		goto fD
	}
	goto fL
fH:
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ah + 4
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ah + 12
	m.StepsLeft = b - 1
	Fn605(m, ms, ah+8, 186)
	a = m.M
	b = m.StepsLeft
	goto fI
gf:
	m.G0 = ah + 16
	goto ge
fJ:
	gy = *(*int32)(unsafe.Add(a, uint32(mv+mu<<2)))
	if gy != 0 {
		goto gf
	}
	goto fK
bC:
	dt = *(*int32)(unsafe.Add(a, uint32(a6)+40))
	Ae = *(*int32)(unsafe.Add(a, uint32(dt)))
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)+36))
	m.StepsLeft = b - 1
	gE = m.T0[Af].(func(*base.Module, int32) int32)(m, dt)
	a = m.M
	b = m.StepsLeft
	if gE == 0 {
		bS = dt
		goto M
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(gE)+64))
	if Ag != 9 {
		bS = dt
		goto M
	}
	mA = gE
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int32)(unsafe.Add(a, uint32(mA)+40))
	Ah = *(*int32)(unsafe.Add(a, uint32(du)))
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)+36))
	m.StepsLeft = b - 1
	gF = m.T0[Ai].(func(*base.Module, int32) int32)(m, du)
	a = m.M
	b = m.StepsLeft
	if gF == 0 {
		bS = du
		goto M
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(gF)+64))
	if Aj == 9 {
		mA = gF
		goto gg
	}
	bS = du
M:
	Ak = *(*int32)(unsafe.Add(a, uint32(bS)))
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)+40))
	m.StepsLeft = b - 1
	L = m.T0[Al].(func(*base.Module, int32) int32)(m, bS)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto aw
	}
	Am = *(*int32)(unsafe.Add(a, uint32(L)))
	An = *(*int32)(unsafe.Add(a, uint32(Am)+44))
	m.StepsLeft = b - 1
	Ao = m.T0[An].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	if Ao != 0 {
		goto aw
	}
	Ap = *(*int32)(unsafe.Add(a, uint32(L)))
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)+48))
	m.StepsLeft = b - 1
	Ar = m.T0[Aq].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	if Ar == 0 {
		goto gh
	}
aw:
	As = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if As != 1 {
		goto b
	}
	At = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Au = *(*int32)(unsafe.Add(a, uint32(At)+20))
	m.StepsLeft = b - 1
	Av = Fn3887(m, Au, 8593134, 66)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, Av)
	a = m.M
	b = m.StepsLeft
	goto b
gh:
	mB = *(*int32)(unsafe.Add(a, uint32(L)+40))
	Aw = *(*int32)(unsafe.Add(a, uint32(mB)+8))
	if Aw == 3 {
		goto gi
	}
	Ay = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if Ay != 1 {
		goto b
	}
	Az = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	AA = *(*int32)(unsafe.Add(a, uint32(Az)+20))
	m.StepsLeft = b - 1
	AB = Fn3887(m, AA, 8583486, 53)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, AB)
	a = m.M
	b = m.StepsLeft
	goto b
ax:
	mE = *(*int32)(unsafe.Add(a, uint32(mC)))
	AC = *(*int32)(unsafe.Add(a, uint32(mE)))
	AD = *(*int32)(unsafe.Add(a, uint32(AC)+60))
	m.StepsLeft = b - 1
	mF = m.T0[AD].(func(*base.Module, int32) int32)(m, mE)
	a = m.M
	b = m.StepsLeft
	if mF == 0 {
		goto m
	}
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(mF)+48)))
	if AE != 1 {
		goto fm
	}
	goto m
gi:
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+4))
	if mD == 0 {
		goto ax
	}
	Ax = *(*int32)(unsafe.Add(a, uint32(mD)+8))
	if Ax == 0 {
		goto ax
	}
	goto K
fn:
	AI = *(*int32)(unsafe.Add(a, uint32(mH)+8))
	if AI != 0 {
		goto K
	}
	goto fo
fp:
	AN = *(*int32)(unsafe.Add(a, uint32(mL)+8))
	if AN != 0 {
		goto K
	}
	goto fq
gj:
	AW = *(*int32)(unsafe.Add(a, uint32(q)))
	if mS+4 <= AW {
		goto fd
	}
	AX = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if AX != 1 {
		goto b
	}
	AY = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)+20))
	m.StepsLeft = b - 1
	A0 = Fn3887(m, AZ, 8593833, 52)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, A0)
	a = m.M
	b = m.StepsLeft
	goto b
at:
	mS = mR + AT
	goto gj
fr:
	AU = *(*int32)(unsafe.Add(a, uint32(gH-4)))
	AV = *(*int32)(unsafe.Add(a, uint32(AU)+8))
	mR = AV
	goto at
gk:
	m.StepsLeft = b - 1
	Fn11063(m, 8517152, 8627577)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fe:
	mV = *(*int32)(unsafe.Add(a, uint32(A5)+20))
	m.StepsLeft = b - 1
	dv = Fn11151(m, mV, 128, 8398136)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dw = Fn11151(m, mV, 16, 8398136)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(u)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	mW = *(*int32)(unsafe.Add(a, uint32(dv)))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	if mX != 0 {
		goto gl
	}
gm:
	if dw == 0 {
		goto gn
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(dw)))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	if m1 != 0 {
		goto gp
	}
gq:
	if a7 < bU {
		goto z
	}
	dz = a7
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Be = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)))
	m2 = *(*int32)(unsafe.Add(a, uint32(Bf+dz<<2)))
	Iz = *(*int64)(unsafe.Add(a, uint32(m2)))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = Iz
	IA = *(*int64)(unsafe.Add(a, uint32(m2)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = IA
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	un = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(un == 0) == 0 {
		goto gt
	}
	uo = *(*int64)(unsafe.Add(a, uint32(u)+24))
	if uo == 0 {
		goto gu
	}
	aB = base.I32_wrap_i64(base.I64_ctz(uo)) - -64
gv:
	Bg = *(*int32)(unsafe.Add(a, uint32(dv)))
	m3 = 1
	*(*uint8)(unsafe.Add(a, uint32(aB+Bg)+4)) = uint8(m3)
	Bh = *(*int32)(unsafe.Add(a, uint32(dw)))
	m4 = Bh + aB&15
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(m4)+4)))
	Bj = int32(int64(Bi) | int64(m3<<(uint(int32(uint32(aB)>>4)&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(m4)+4)) = uint8(Bj)
	if 128 <= uint32(aB) {
		goto gk
	}
	m5 = u + 16 + int32(uint32(aB)>>3)&28
	Bk = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = Bk & base.I32_rotl(int32(-2), aB)
	goto gs
gl:
	base.MemoryFill(m, mW+4, int32(0), mX)
	goto gm
z:
	*(*int32)(unsafe.Add(a, uint32(c+556))) = a7
	*(*int32)(unsafe.Add(a, uint32(c+552))) = a7 - bU + 1
	*(*int32)(unsafe.Add(a, uint32(c+548))) = dv
	*(*int32)(unsafe.Add(a, uint32(c+544))) = dw
	goto ff
gn:
	if a7 < bU {
		goto z
	}
	dx = a7
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	mY = *(*int32)(unsafe.Add(a, uint32(Ba+dx<<2)))
	Ix = *(*int64)(unsafe.Add(a, uint32(mY)))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = Ix
	Iy = *(*int64)(unsafe.Add(a, uint32(mY)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = Iy
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ul = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(ul == 0) == 0 {
		goto gy
	}
	um = *(*int64)(unsafe.Add(a, uint32(u)+24))
	if um == 0 {
		goto gz
	}
	dy = base.I32_wrap_i64(base.I64_ctz(um)) | 64
gA:
	Bb = *(*int32)(unsafe.Add(a, uint32(dv)))
	Bc = 1
	*(*uint8)(unsafe.Add(a, uint32(dy+Bb)+4)) = uint8(Bc)
	mZ = u + 16 + int32(uint32(dy)>>3)&12
	Bd = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = Bd & base.I32_rotl(int32(-2), dy)
	goto gx
gz:
	if bU < dx {
		dx = dx - 1
		goto gw
	}
	goto z
gy:
	dy = base.I32_wrap_i64(base.I64_ctz(ul))
	goto gA
gp:
	base.MemoryFill(m, m0+4, int32(0), m1)
	goto gq
gu:
	if bU < dz {
		dz = dz - 1
		goto gr
	}
	goto z
gt:
	aB = base.I32_wrap_i64(base.I64_ctz(un))
	goto gv
fg:
	Bl = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if Bl != 1 {
		goto b
	}
	Bm = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm)+20))
	m.StepsLeft = b - 1
	Bo = Fn3887(m, Bn, 8601459, 42)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, Bo)
	a = m.M
	b = m.StepsLeft
	goto b
fl:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+308)) = D
	gM = 4
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = gM
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+316)) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = D
	*(*uint16)(unsafe.Add(a, uint32(c)+328)) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(c)+332)) = D
	*(*uint16)(unsafe.Add(a, uint32(c)+340)) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = D
	*(*uint16)(unsafe.Add(a, uint32(c)+352)) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = gM
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = D
	*(*uint16)(unsafe.Add(a, uint32(c)+376)) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(c)+380)) = D
	*(*uint16)(unsafe.Add(a, uint32(c)+388)) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = D
	*(*uint16)(unsafe.Add(a, uint32(c)+400)) = uint16(C)
	*(*uint16)(unsafe.Add(a, uint32(c)+412)) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(c)+404)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = gM
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+428)) = D
	*(*uint16)(unsafe.Add(a, uint32(c)+436)) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = D
	*(*uint16)(unsafe.Add(a, uint32(c)+448)) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = D
	*(*uint16)(unsafe.Add(a, uint32(c)+460)) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = D
	*(*uint16)(unsafe.Add(a, uint32(c)+472)) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(c)+476)) = D
	By = *(*int32)(unsafe.Add(a, uint32(L)+40))
	Bz = *(*int32)(unsafe.Add(a, uint32(By)))
	nn = *(*int32)(unsafe.Add(a, uint32(Bz)))
	no = c + 304
	BA = *(*int32)(unsafe.Add(a, uint32(nn)))
	BB = *(*int32)(unsafe.Add(a, uint32(BA)+16))
	m.StepsLeft = b - 1
	m.T0[BB].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, nn, no, l1, C, C, 1)
	a = m.M
	b = m.StepsLeft
	np = *(*int32)(unsafe.Add(a, uint32(c)+304))
	if C < np {
		goto gB
	}
gC:
	dD = c + 304
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(dD)+52)) = 0
	nt = *(*int32)(unsafe.Add(a, uint32(dD)))
	if a9 < nt {
		goto gD
	}
	nE = a9
gE:
	if nE&1 == 0 {
		goto h
	}
	BE = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if BE == 0 {
		goto h
	}
	BF = *(*int32)(unsafe.Add(a, uint32(L)+40))
	BG = *(*int32)(unsafe.Add(a, uint32(BF)))
	nF = *(*int32)(unsafe.Add(a, uint32(BG)+8))
	bV = c + 364
	gP = 0
	BH = *(*int32)(unsafe.Add(a, uint32(nF)))
	BI = *(*int32)(unsafe.Add(a, uint32(BH)+16))
	m.StepsLeft = b - 1
	m.T0[BI].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, nF, bV, l1, gP, gP, 1)
	a = m.M
	b = m.StepsLeft
	nG = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if gP < nG {
		goto gF
	}
gG:
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(bV)+52)) = 0
	nK = *(*int32)(unsafe.Add(a, uint32(bV)))
	if ba < nK {
		goto gH
	}
	nV = ba
gI:
	if nV&1 == 0 {
		goto h
	}
	BL = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if BL == 0 {
		goto h
	}
	BM = *(*int32)(unsafe.Add(a, uint32(L)+40))
	BN = *(*int32)(unsafe.Add(a, uint32(BM)))
	nW = *(*int32)(unsafe.Add(a, uint32(BN)+16))
	bW = c + 424
	gS = 0
	BO = *(*int32)(unsafe.Add(a, uint32(nW)))
	BP = *(*int32)(unsafe.Add(a, uint32(BO)+16))
	m.StepsLeft = b - 1
	m.T0[BP].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, nW, bW, l1, gS, gS, 1)
	a = m.M
	b = m.StepsLeft
	nX = *(*int32)(unsafe.Add(a, uint32(c)+424))
	if gS < nX {
		goto gJ
	}
gK:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(bW)+52)) = 0
	n1 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bb < n1 {
		goto gL
	}
	oc = bb
gM:
	if oc&1 == 0 {
		goto h
	}
	od = *(*int32)(unsafe.Add(a, uint32(c)+476))
	if od == 0 {
		goto h
	}
	BS = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if BS != 0 {
		goto gN
	}
	oe = od
gO:
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = -2
	BX = *(*int32)(unsafe.Add(a, uint32(q)))
	BY = *(*int32)(unsafe.Add(a, uint32(c)+556))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = BY
	BZ = *(*int32)(unsafe.Add(a, uint32(c)+552))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = BZ
	B0 = *(*int32)(unsafe.Add(a, uint32(c)+548))
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = B0
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 0
	of = 1
	og = BX - of
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = og
	B1 = *(*int32)(unsafe.Add(a, uint32(c)+544))
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = B1
	B2 = *(*int32)(unsafe.Add(a, uint32(c)+540))
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = B2
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = mS
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = og
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = of
	bX = c + 296
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = bX
	B3 = *(*int32)(unsafe.Add(a, uint32(c)+536))
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = B3
	B4 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = B4
	B5 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = B5
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = bX
	B6 = *(*int32)(unsafe.Add(a, uint32(c)+420))
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = B6
	B7 = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = B7
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = bX
	B8 = *(*int32)(unsafe.Add(a, uint32(c)+480))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = oe
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = B8
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = bX
	B9 = *(*int32)(unsafe.Add(a, uint32(dK)))
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)+156))
	m.StepsLeft = b - 1
	m.T0[Ca].(func(*base.Module, int32, int32))(m, dK, c+208)
	a = m.M
	b = m.StepsLeft
	Cb = *(*int32)(unsafe.Add(a, uint32(dK)))
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)+28))
	m.StepsLeft = b - 1
	m.T0[Cc].(func(*base.Module, int32, int32))(m, dK, bX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = ad
	goto d
fh:
	gK = c + 497
	m8 = m7
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Br = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	if Br != 0 {
		goto as
	}
	m9 = m8 - 1
	if m9 != 0 {
		gK = gK + 12
		m8 = m9
		goto gP
	}
	goto fi
fj:
	if na != 0 {
		goto gQ
	}
	gL = 65535
gR:
	if na != 0 {
		goto gS
	}
	nc = 16
gT:
	dB = c + 488
	dC = a8
	nd = nb
	ne = a8
	nf = a8
	ng = a8
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nh = *(*int32)(unsafe.Add(a, uint32(dB)))
	ni = int32(int64(nh&gL<<(uint(dC)%32)) | int64(nf))
	*(*int32)(unsafe.Add(a, uint32(dA)+52)) = ni
	Bs = *(*int32)(unsafe.Add(a, uint32(dB+4)))
	nj = int32(int64(Bs&gL<<(uint(dC)%32)) | int64(ng))
	*(*int32)(unsafe.Add(a, uint32(dA)+56)) = nj
	nk = base.B2i32(nh&255 != 0) | ne
	nl = nd - 1
	if nl != 0 {
		dB = dB + 12
		dC = dC + nc
		nd = nl
		ne = nk
		nf = ni
		ng = nj
		goto gU
	}
	nm = nk
	goto fk
gQ:
	gL = 255
	goto gR
gS:
	nc = 8
	goto gT
h:
	Cd = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if Cd != 1 {
		goto b
	}
	Ce = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)+20))
	m.StepsLeft = b - 1
	Cg = Fn3887(m, Cf, 8601522, 61)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, Cg)
	a = m.M
	b = m.StepsLeft
	goto b
gB:
	gN = no | 13
	nq = np
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	if BC != 0 {
		goto h
	}
	nr = nq - 1
	if nr != 0 {
		gN = gN + 12
		nq = nr
		goto gV
	}
	goto gC
gD:
	if ns != 0 {
		goto gW
	}
	gO = 65535
gX:
	if ns != 0 {
		goto gY
	}
	nu = 16
gZ:
	dE = c + 308
	dF = a9
	nv = nt
	nw = a9
	nx = a9
	ny = a9
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nz = *(*int32)(unsafe.Add(a, uint32(dE)))
	nA = int32(int64(nz&gO<<(uint(dF)%32)) | int64(nx))
	*(*int32)(unsafe.Add(a, uint32(dD)+52)) = nA
	BD = *(*int32)(unsafe.Add(a, uint32(dE+4)))
	nB = int32(int64(BD&gO<<(uint(dF)%32)) | int64(ny))
	*(*int32)(unsafe.Add(a, uint32(dD)+56)) = nB
	nC = base.B2i32(nz&255 != 0) | nw
	nD = nv - 1
	if nD != 0 {
		dE = dE + 12
		dF = dF + nu
		nv = nD
		nw = nC
		nx = nA
		ny = nB
		goto g0
	}
	nE = nC
	goto gE
gW:
	gO = 255
	goto gX
gY:
	nu = 8
	goto gZ
gF:
	gQ = c + 377
	nH = nG
g1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BJ = int32(*(*uint8)(unsafe.Add(a, uint32(gQ))))
	if BJ != 0 {
		goto h
	}
	nI = nH - 1
	if nI != 0 {
		gQ = gQ + 12
		nH = nI
		goto g1
	}
	goto gG
gH:
	if nJ != 0 {
		goto g2
	}
	gR = 65535
g3:
	if nJ != 0 {
		goto g4
	}
	nL = 16
g5:
	dG = c + 368
	dH = ba
	nM = nK
	nN = ba
	nO = ba
	nP = ba
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(dG)))
	nR = int32(int64(nQ&gR<<(uint(dH)%32)) | int64(nO))
	*(*int32)(unsafe.Add(a, uint32(bV)+52)) = nR
	BK = *(*int32)(unsafe.Add(a, uint32(dG+4)))
	nS = int32(int64(BK&gR<<(uint(dH)%32)) | int64(nP))
	*(*int32)(unsafe.Add(a, uint32(bV)+56)) = nS
	nT = base.B2i32(nQ&255 != 0) | nN
	nU = nM - 1
	if nU != 0 {
		dG = dG + 12
		dH = dH + nL
		nM = nU
		nN = nT
		nO = nR
		nP = nS
		goto g6
	}
	nV = nT
	goto gI
g2:
	gR = 255
	goto g3
g4:
	nL = 8
	goto g5
gJ:
	gT = c + 437
	nY = nX
g7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	if BQ != 0 {
		goto h
	}
	nZ = nY - 1
	if nZ != 0 {
		gT = gT + 12
		nY = nZ
		goto g7
	}
	goto gK
gL:
	if n0 != 0 {
		goto g8
	}
	gU = 65535
g9:
	if n0 != 0 {
		goto ha
	}
	n2 = 16
hb:
	dI = c + 428
	dJ = bb
	n3 = n1
	n4 = bb
	n5 = bb
	n6 = bb
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(dI)))
	n8 = int32(int64(n7&gU<<(uint(dJ)%32)) | int64(n5))
	*(*int32)(unsafe.Add(a, uint32(bW)+52)) = n8
	BR = *(*int32)(unsafe.Add(a, uint32(dI+4)))
	n9 = int32(int64(BR&gU<<(uint(dJ)%32)) | int64(n6))
	*(*int32)(unsafe.Add(a, uint32(bW)+56)) = n9
	oa = base.B2i32(n7&255 != 0) | n4
	ob = n3 - 1
	if ob != 0 {
		dI = dI + 12
		dJ = dJ + n2
		n3 = ob
		n4 = oa
		n5 = n8
		n6 = n9
		goto hc
	}
	oc = oa
	goto gM
g8:
	gU = 255
	goto g9
ha:
	n2 = 8
	goto hb
gN:
	BT = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+20))
	m.StepsLeft = b - 1
	BV = Fn3887(m, BU, 8518248, 41)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, BV)
	a = m.M
	b = m.StepsLeft
	BW = *(*int32)(unsafe.Add(a, uint32(c)+476))
	oe = BW
	goto gO
bD:
	Co = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if Co != 1 {
		X = ad
		goto f
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)+1076))
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)+20))
	m.StepsLeft = b - 1
	Cs = Fn3887(m, Cr, 8522405, 30)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, Cs)
	a = m.M
	b = m.StepsLeft
	X = ad
	goto f
hd:
	m.StepsLeft = b - 1
	Fn11063(m, 8517152, 8627577)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = -2
	Dk = *(*int32)(unsafe.Add(a, uint32(q)))
	g0 = c + 304
	Dl = *(*int32)(unsafe.Add(a, uint32(t)))
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)+100))
	m.StepsLeft = b - 1
	m.T0[Dm].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, t, R, b1, dQ, oC, Dk-1, g0, g0)
	a = m.M
	b = m.StepsLeft
	Dn = *(*int32)(unsafe.Add(a, uint32(t)))
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+28))
	m.StepsLeft = b - 1
	m.T0[Do].(func(*base.Module, int32, int32))(m, t, g0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = ad
	goto d
he:
	oK = *(*int32)(unsafe.Add(a, uint32(b2)))
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	if oL != 0 {
		goto hf
	}
hg:
	if R < N {
		dQ = b2
		goto A
	}
	dP = R
hh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	De = *(*int32)(unsafe.Add(a, uint32(Dd)))
	oM = *(*int32)(unsafe.Add(a, uint32(De+dP<<2)))
	IN = *(*int64)(unsafe.Add(a, uint32(oM)))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = IN
	IO = *(*int64)(unsafe.Add(a, uint32(oM)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = IO
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uv = *(*int64)(unsafe.Add(a, uint32(c)+304))
	if base.B2i32(uv == 0) == 0 {
		goto hj
	}
	uw = *(*int64)(unsafe.Add(a, uint32(c)+312))
	if uw == 0 {
		goto hk
	}
	aD = base.I32_wrap_i64(base.I64_ctz(uw)) - -64
hl:
	Df = *(*int32)(unsafe.Add(a, uint32(b1)))
	oN = 1
	*(*uint8)(unsafe.Add(a, uint32(aD+Df)+4)) = uint8(oN)
	Dg = *(*int32)(unsafe.Add(a, uint32(b2)))
	oO = Dg + aD&15
	Dh = int32(*(*uint8)(unsafe.Add(a, uint32(oO)+4)))
	Di = int32(int64(Dh) | int64(oN<<(uint(int32(uint32(aD)>>4)&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(oO)+4)) = uint8(Di)
	if 128 <= uint32(aD) {
		goto hd
	}
	oP = c + 304 + int32(uint32(aD)>>3)&28
	Dj = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = Dj & base.I32_rotl(int32(-2), aD)
	goto hi
hm:
	m.StepsLeft = b - 1
	Fn11063(m, 8517152, 8627577)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	CU = *(*int32)(unsafe.Add(a, uint32(t)))
	CV = *(*int32)(unsafe.Add(a, uint32(CU)+112))
	m.StepsLeft = b - 1
	CW = m.T0[CV].(func(*base.Module, int32, int32) int32)(m, t, 1)
	a = m.M
	b = m.StepsLeft
	if CW != 0 {
		goto hn
	}
	ox = 1
	CX = *(*int32)(unsafe.Add(a, uint32(t)))
	CY = *(*int32)(unsafe.Add(a, uint32(CX)+104))
	m.StepsLeft = b - 1
	CZ = m.T0[CY].(func(*base.Module, int32, int32) int32)(m, t, ox)
	a = m.M
	b = m.StepsLeft
	oy = CZ ^ ox
ho:
	if oy&bZ == 1 {
		goto hp
	}
	oB = *(*int32)(unsafe.Add(a, uint32(t)+20))
	m.StepsLeft = b - 1
	b1 = Fn11151(m, oB, 128, 8398136)
	a = m.M
	b = m.StepsLeft
	oC = R - N + 1
	C5 = *(*int32)(unsafe.Add(a, uint32(t)))
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)+104))
	m.StepsLeft = b - 1
	C7 = m.T0[C6].(func(*base.Module, int32, int32) int32)(m, t, oC)
	a = m.M
	b = m.StepsLeft
	if C7 == 0 {
		goto hq
	}
	m.StepsLeft = b - 1
	b2 = Fn11151(m, oB, 16, 8398136)
	a = m.M
	b = m.StepsLeft
	oF = *(*int32)(unsafe.Add(a, uint32(b1)))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	if oG != 0 {
		goto hr
	}
hs:
	if b2 != 0 {
		goto he
	}
ay:
	oH = 0
	if R < N {
		dQ = oH
		goto A
	}
	dN = R
ht:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	C9 = *(*int32)(unsafe.Add(a, uint32(C8)))
	oI = *(*int32)(unsafe.Add(a, uint32(C9+dN<<2)))
	IL = *(*int64)(unsafe.Add(a, uint32(oI)))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = IL
	IM = *(*int64)(unsafe.Add(a, uint32(oI)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = IM
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ut = *(*int64)(unsafe.Add(a, uint32(c)+304))
	if base.B2i32(ut == 0) == 0 {
		goto hv
	}
	uu = *(*int64)(unsafe.Add(a, uint32(c)+312))
	if uu == 0 {
		goto hw
	}
	dO = base.I32_wrap_i64(base.I64_ctz(uu)) | 64
hx:
	Da = *(*int32)(unsafe.Add(a, uint32(b1)))
	Db = 1
	*(*uint8)(unsafe.Add(a, uint32(dO+Da)+4)) = uint8(Db)
	oJ = c + 304 + int32(uint32(dO)>>3)&12
	Dc = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = Dc & base.I32_rotl(int32(-2), dO)
	goto hu
bE:
	bZ = aj
	bd = -1
	b0 = oh
	goto o
hy:
	if N < 3 {
		X = ad
		goto f
	}
	bZ = 1
	bd = W
	b0 = bY
	goto o
bF:
	if 2 < oi {
		goto hz
	}
	IB = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = IB
	IC = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = IC
	ID = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ID
	IE = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = IE
	oj = c + 32
	Cw = m.G0
	i = Cw - 80
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 0
	it = *(*int64)(unsafe.Add(a, uint32(oj)))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = it
	Cx = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+55)) = uint8(Cx)
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = 0
	ok = i + 40
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = ok
	dL = i + 48
	up = base.I64_extend_i32_u(dL)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = up
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = up
	IF = *(*int64)(unsafe.Add(a, uint32(i)+72))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = IF
	ol = i + 56
	om = i + 55
	m.StepsLeft = b - 1
	Fn4043(m, ol, i+24, i+16, om)
	a = m.M
	b = m.StepsLeft
	Cy = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if Cy != dL {
		goto B
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if Cz != 0 {
		goto B
	}
	if it == 0 {
		goto hA
	}
	W = base.I32_wrap_i64(base.I64_ctz(it))
hB:
	m.G0 = i + 80
	CE = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	if CE == 2 {
		goto hC
	}
	bY = W
hD:
	ow = W ^ bY
	if ow&(ow-1) != 0 {
		bZ = aj
		bd = W
		b0 = bY
		goto o
	}
	if R == N {
		goto hy
	}
	CO = *(*int32)(unsafe.Add(a, uint32(q)+12))
	CP = *(*int32)(unsafe.Add(a, uint32(CO)))
	CQ = *(*int32)(unsafe.Add(a, uint32(CP+N<<2+4)))
	CR = *(*int32)(unsafe.Add(a, uint32(CQ)+16))
	if CR != 0 {
		bZ = aj
		bd = W
		b0 = bY
		goto o
	}
	goto bG
hz:
	bZ = aj
	bd = -1
	b0 = oh
	goto o
B:
	CD = m.G0
	gX = CD - 16
	m.G0 = gX
	*(*int32)(unsafe.Add(a, uint32(gX))) = 8455759
	m.StepsLeft = b - 1
	Fn624(m, 8627305, gX)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hA:
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 0
	iu = *(*int64)(unsafe.Add(a, uint32(oj)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = iu
	CA = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+55)) = uint8(CA)
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = ok
	uq = base.I64_extend_i32_u(dL)
	*(*int64)(unsafe.Add(a, uint32(i))) = uq
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = uq
	IG = *(*int64)(unsafe.Add(a, uint32(i)+72))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = IG
	m.StepsLeft = b - 1
	Fn4043(m, ol, i+8, i, om)
	a = m.M
	b = m.StepsLeft
	CB = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if CB != dL {
		goto B
	}
	CC = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if CC != 0 {
		goto B
	}
	if iu == 0 {
		goto hE
	}
	on = base.I32_wrap_i64(base.I64_ctz(iu)) - -64
hF:
	W = on
	goto hB
hE:
	on = -1
	goto hF
hC:
	if 127 < uint32(W) {
		goto hm
	}
	oo = c + 208 + int32(uint32(W)>>3)&536870908
	CF = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = CF & base.I32_rotl(int32(-2), W)
	IH = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = IH
	II = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = II
	op = 16
	oq = c + op
	CG = m.G0
	j = CG - 80
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 0
	iv = *(*int64)(unsafe.Add(a, uint32(oq)))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = iv
	CH = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+55)) = uint8(CH)
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = 0
	or = j + 40
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = or
	dM = j + 48
	ur = base.I64_extend_i32_u(dM)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ur
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = ur
	IJ = *(*int64)(unsafe.Add(a, uint32(j)+72))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = IJ
	os = j + 56
	ot = j + 55
	m.StepsLeft = b - 1
	Fn4043(m, os, j+24, j+op, ot)
	a = m.M
	b = m.StepsLeft
	CI = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if CI != dM {
		goto C
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if CJ != 0 {
		goto C
	}
	if iv == 0 {
		goto hG
	}
	ov = base.I32_wrap_i64(base.I64_ctz(iv))
hH:
	m.G0 = j + 80
	bY = ov
	goto hD
C:
	CN = m.G0
	gY = CN - 16
	m.G0 = gY
	*(*int32)(unsafe.Add(a, uint32(gY))) = 8455759
	m.StepsLeft = b - 1
	Fn624(m, 8627305, gY)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hG:
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 0
	iw = *(*int64)(unsafe.Add(a, uint32(oq)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = iw
	CK = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+55)) = uint8(CK)
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = or
	us = base.I64_extend_i32_u(dM)
	*(*int64)(unsafe.Add(a, uint32(j))) = us
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = us
	IK = *(*int64)(unsafe.Add(a, uint32(j)+72))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = IK
	m.StepsLeft = b - 1
	Fn4043(m, os, j+8, j, ot)
	a = m.M
	b = m.StepsLeft
	CL = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if CL != dM {
		goto C
	}
	CM = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if CM != 0 {
		goto C
	}
	if iw == 0 {
		goto hI
	}
	ou = base.I32_wrap_i64(base.I64_ctz(iw)) - -64
hJ:
	ov = ou
	goto hH
hI:
	ou = -1
	goto hJ
hn:
	oy = 1
	goto ho
hp:
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = -2
	oz = 1
	oA = (bd ^ b0 ^ -1) & 127
	C0 = *(*int32)(unsafe.Add(a, uint32(q)))
	gZ = c + 304
	C1 = *(*int32)(unsafe.Add(a, uint32(t)))
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)+108))
	m.StepsLeft = b - 1
	m.T0[C2].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, t, R, oz, oA&bd, oA, C0-oz, gZ, gZ)
	a = m.M
	b = m.StepsLeft
	C3 = *(*int32)(unsafe.Add(a, uint32(t)))
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)+28))
	m.StepsLeft = b - 1
	m.T0[C4].(func(*base.Module, int32, int32))(m, t, gZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = ad
	goto d
hq:
	oD = *(*int32)(unsafe.Add(a, uint32(b1)))
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	if oE == 0 {
		goto ay
	}
	base.MemoryFill(m, oD+4, int32(0), oE)
	goto ay
hr:
	base.MemoryFill(m, oF+4, int32(0), oG)
	goto hs
hK:
	dQ = oH
	goto A
hw:
	if N < dN {
		dN = dN - 1
		goto ht
	}
	goto hK
hv:
	dO = base.I32_wrap_i64(base.I64_ctz(ut))
	goto hx
hf:
	base.MemoryFill(m, oK+4, int32(0), oL)
	goto hg
hL:
	dQ = b2
	goto A
hk:
	if N < dP {
		dP = dP - 1
		goto hh
	}
	goto hL
hj:
	aD = base.I32_wrap_i64(base.I64_ctz(uv))
	goto hl
eo:
	DB = *(*int32)(unsafe.Add(a, uint32(oW)+8))
	if DB != 0 {
		B = dR
		goto j
	}
	goto ep
er:
	if oZ != 8 {
		B = 0
		goto j
	}
	goto es
eu:
	o1 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(o1)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(o1)
	goto c
ev:
	o2 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(o2)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(o2)
	goto c
ew:
	o3 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(o3)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(o3)
	goto c
ex:
	o4 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(o4)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(o4)
	goto c
ey:
	o5 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(o5)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(o5)
	goto c
ez:
	o6 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(o6)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(o6)
	goto c
az:
	qq = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(qq)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(qq)
	goto c
aA:
	pa = *(*int32)(unsafe.Add(a, uint32(o7)))
	Ec = *(*int32)(unsafe.Add(a, uint32(pa)))
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)+60))
	m.StepsLeft = b - 1
	Ee = m.T0[Ed].(func(*base.Module, int32) int32)(m, pa)
	a = m.M
	b = m.StepsLeft
	if Ee == 0 {
		goto aB
	}
	Ef = *(*int32)(unsafe.Add(a, uint32(J)+40))
	pb = *(*int32)(unsafe.Add(a, uint32(Ef)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+12))
	if pc != 0 {
		goto hM
	}
hN:
	pd = *(*int32)(unsafe.Add(a, uint32(pb)+8))
	Eh = *(*int32)(unsafe.Add(a, uint32(pd)))
	Ei = *(*int32)(unsafe.Add(a, uint32(Eh)+60))
	m.StepsLeft = b - 1
	Ej = m.T0[Ei].(func(*base.Module, int32) int32)(m, pd)
	a = m.M
	b = m.StepsLeft
	if Ej == 0 {
		goto aB
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(J)+19)))
	if 4 <= uint32(pe) {
		goto hO
	}
	pf = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(pf)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(pf)
	goto c
eA:
	Ea = *(*int32)(unsafe.Add(a, uint32(J)+40))
	o7 = *(*int32)(unsafe.Add(a, uint32(Ea)))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+4))
	if o8 == 0 {
		goto aA
	}
	Eb = *(*int32)(unsafe.Add(a, uint32(o8)+8))
	if Eb == 0 {
		goto aA
	}
	goto az
hO:
	ph = 1
	pi = pe - ph
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = pi
	T = 0
	*(*int64)(unsafe.Add(a, uint32(d)+280)) = T
	pj = 4
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = pj
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+288)) = uint16(O)
	*(*int64)(unsafe.Add(a, uint32(d)+292)) = T
	*(*uint16)(unsafe.Add(a, uint32(d)+300)) = uint16(O)
	*(*int64)(unsafe.Add(a, uint32(d)+304)) = T
	*(*uint16)(unsafe.Add(a, uint32(d)+312)) = uint16(O)
	*(*int64)(unsafe.Add(a, uint32(d)+316)) = T
	*(*uint16)(unsafe.Add(a, uint32(d)+324)) = uint16(O)
	*(*int64)(unsafe.Add(a, uint32(d)+328)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+256)) = T
	*(*uint16)(unsafe.Add(a, uint32(d)+264)) = uint16(O)
	*(*int64)(unsafe.Add(a, uint32(d)+268)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+220)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = pj
	*(*uint16)(unsafe.Add(a, uint32(d)+228)) = uint16(O)
	*(*int64)(unsafe.Add(a, uint32(d)+232)) = T
	*(*uint16)(unsafe.Add(a, uint32(d)+240)) = uint16(O)
	*(*int64)(unsafe.Add(a, uint32(d)+244)) = T
	*(*uint16)(unsafe.Add(a, uint32(d)+252)) = uint16(O)
	Ek = *(*int32)(unsafe.Add(a, uint32(J)+40))
	El = *(*int32)(unsafe.Add(a, uint32(Ek)))
	pk = *(*int32)(unsafe.Add(a, uint32(El)))
	Em = *(*int32)(unsafe.Add(a, uint32(pk)))
	En = *(*int32)(unsafe.Add(a, uint32(Em)+16))
	m.StepsLeft = b - 1
	m.T0[En].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, pk, d+276, l1, O, O, ph)
	a = m.M
	b = m.StepsLeft
	pl = *(*int32)(unsafe.Add(a, uint32(d)+276))
	if pl <= O {
		goto aC
	}
	g5 = d + 289
	pm = pl
hP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Eo = int32(*(*uint8)(unsafe.Add(a, uint32(g5))))
	if Eo != 1 {
		goto hQ
	}
	po = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(po)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(po)
	goto c
aB:
	pg = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(pg)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(pg)
	goto c
hM:
	Eg = *(*int32)(unsafe.Add(a, uint32(pc)+8))
	if Eg != 0 {
		goto az
	}
	goto hN
aC:
	Ep = *(*int32)(unsafe.Add(a, uint32(J)+40))
	Eq = *(*int32)(unsafe.Add(a, uint32(Ep)))
	pp = *(*int32)(unsafe.Add(a, uint32(Eq)+8))
	g6 = 0
	Er = *(*int32)(unsafe.Add(a, uint32(pp)))
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+16))
	m.StepsLeft = b - 1
	m.T0[Es].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, pp, d+216, l1, g6, g6, 1)
	a = m.M
	b = m.StepsLeft
	pq = *(*int32)(unsafe.Add(a, uint32(d)+216))
	if pq <= g6 {
		goto aD
	}
	pr = pq
	g7 = d + 229
hR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Et = int32(*(*uint8)(unsafe.Add(a, uint32(g7))))
	if Et != 1 {
		goto hS
	}
	pt = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(pt)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(pt)
	goto c
hQ:
	pn = pm - 1
	if pn != 0 {
		g5 = g5 + 12
		pm = pn
		goto hP
	}
	goto aC
aD:
	Eu = *(*int32)(unsafe.Add(a, uint32(d)+332))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = Eu
	IP = *(*int64)(unsafe.Add(a, uint32(d)+324))
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = IP
	IQ = *(*int64)(unsafe.Add(a, uint32(d)+316))
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = IQ
	IR = *(*int64)(unsafe.Add(a, uint32(d)+308))
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = IR
	IS = *(*int64)(unsafe.Add(a, uint32(d)+300))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = IS
	IT = *(*int64)(unsafe.Add(a, uint32(d)+292))
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = IT
	IU = *(*int64)(unsafe.Add(a, uint32(d)+284))
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = IU
	IV = *(*int64)(unsafe.Add(a, uint32(d)+276))
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = IV
	Ev = *(*int32)(unsafe.Add(a, uint32(d)+272))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = Ev
	IW = *(*int64)(unsafe.Add(a, uint32(d)+264))
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = IW
	IX = *(*int64)(unsafe.Add(a, uint32(d)+256))
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = IX
	IY = *(*int64)(unsafe.Add(a, uint32(d)+248))
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = IY
	IZ = *(*int64)(unsafe.Add(a, uint32(d)+240))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = IZ
	I0 = *(*int64)(unsafe.Add(a, uint32(d)+232))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = I0
	I1 = *(*int64)(unsafe.Add(a, uint32(d)+224))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = I1
	I2 = *(*int64)(unsafe.Add(a, uint32(d)+216))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = I2
	g8 = 0
	g9 = d + 152
	pu = *(*int32)(unsafe.Add(a, uint32(g9)))
	if g8 < pu {
		goto hT
	}
hU:
	d3 = d + 276
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(d3)+52)) = 0
	pD = *(*int32)(unsafe.Add(a, uint32(d3)))
	if bh < pD {
		goto hV
	}
	pO = bh
hW:
	if pO&1 == 0 {
		goto hX
	}
	d6 = d + 216
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(d6)+52)) = 0
	pQ = *(*int32)(unsafe.Add(a, uint32(d6)))
	if bi < pQ {
		goto hY
	}
	p1 = bi
hZ:
	if p1&1 == 0 {
		goto h0
	}
	d9 = d + 152
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(d9)+52)) = 0
	p3 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if bj < p3 {
		goto h1
	}
	qe = bj
h2:
	if qe&1 == 0 {
		goto h3
	}
	EK = *(*int32)(unsafe.Add(a, uint32(d)+328))
	if EK == 0 {
		goto aE
	}
	EL = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if EL == 0 {
		goto aE
	}
	qg = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if qg != 0 {
		goto h4
	}
aE:
	qh = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(qh)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(qh)
	goto c
hS:
	ps = pr - 1
	if ps != 0 {
		pr = ps
		g7 = g7 + 12
		goto hR
	}
	goto aD
hT:
	dX = g8
	ha = pu
	pv = g8
h5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = dX + (d + 88)
	pw = 4
	dY = b3 + pw
	dZ = dX + g9
	bf = dZ + pw
	Ew = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+13))))
	if Ew == 1 {
		goto h6
	}
	Ey = int32(*(*uint8)(unsafe.Add(a, uint32(b3+13))))
	if Ey != 0 {
		d2 = ha
		goto aF
	}
	d0 = dZ + 8
	px = *(*int32)(unsafe.Add(a, uint32(d0)))
	hb = *(*int32)(unsafe.Add(a, uint32(bf)))
	Ez = *(*int32)(unsafe.Add(a, uint32(dY)))
	if hb != Ez {
		goto aG
	}
	EA = *(*int32)(unsafe.Add(a, uint32(b3+8)))
	if px != EA {
		goto aG
	}
	EB = int32(*(*uint8)(unsafe.Add(a, uint32(b3+12))))
	if EB != 0 {
		d1 = hb
		goto h7
	}
aG:
	EC = 0
	*(*uint8)(unsafe.Add(a, uint32(dZ+12))) = uint8(EC)
	ED = *(*int32)(unsafe.Add(a, uint32(dY)))
	d1 = ED & hb
h7:
	*(*int32)(unsafe.Add(a, uint32(bf))) = d1
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1 & px
	py = b3 + 8
	EE = *(*int32)(unsafe.Add(a, uint32(py)))
	pz = EE & d1
	*(*int32)(unsafe.Add(a, uint32(py))) = pz
	EF = *(*int32)(unsafe.Add(a, uint32(bf)))
	pA = *(*int32)(unsafe.Add(a, uint32(d0)))
	pB = EF & (pz ^ pA ^ -1)
	*(*int32)(unsafe.Add(a, uint32(bf))) = pB
	*(*int32)(unsafe.Add(a, uint32(d0))) = pA & pB
	EG = *(*int32)(unsafe.Add(a, uint32(g9)))
	d2 = EG
aF:
	pC = pv + 1
	if pC < d2 {
		dX = dX + 12
		ha = d2
		pv = pC
		goto h5
	}
	goto hU
h6:
	Ex = int32(*(*uint16)(unsafe.Add(a, uint32(dY)+8)))
	*(*uint16)(unsafe.Add(a, uint32(bf)+8)) = uint16(Ex)
	I3 = *(*int64)(unsafe.Add(a, uint32(dY)))
	*(*int64)(unsafe.Add(a, uint32(bf))) = I3
	d2 = ha
	goto aF
hV:
	if bg != 0 {
		goto h8
	}
	hc = 65535
h9:
	if bg != 0 {
		goto ia
	}
	pE = 16
ib:
	d4 = d + 280
	d5 = bh
	pF = pD
	pG = bh
	pH = bh
	pI = bh
ic:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(d4)))
	pK = int32(int64(pJ&hc<<(uint(d5)%32)) | int64(pH))
	*(*int32)(unsafe.Add(a, uint32(d3)+52)) = pK
	EH = *(*int32)(unsafe.Add(a, uint32(d4+4)))
	pL = int32(int64(EH&hc<<(uint(d5)%32)) | int64(pI))
	*(*int32)(unsafe.Add(a, uint32(d3)+56)) = pL
	pM = base.B2i32(pJ&255 != 0) | pG
	pN = pF - 1
	if pN != 0 {
		d4 = d4 + 12
		d5 = d5 + pE
		pF = pN
		pG = pM
		pH = pK
		pI = pL
		goto ic
	}
	pO = pM
	goto hW
h8:
	hc = 255
	goto h9
ia:
	pE = 8
	goto ib
hX:
	pP = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(pP)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(pP)
	goto c
hY:
	if bg != 0 {
		goto id
	}
	hd = 65535
ie:
	if bg != 0 {
		goto ig
	}
	pR = 16
ih:
	d7 = d + 220
	d8 = bi
	pS = pQ
	pT = bi
	pU = bi
	pV = bi
ii:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pW = *(*int32)(unsafe.Add(a, uint32(d7)))
	pX = int32(int64(pW&hd<<(uint(d8)%32)) | int64(pU))
	*(*int32)(unsafe.Add(a, uint32(d6)+52)) = pX
	EI = *(*int32)(unsafe.Add(a, uint32(d7+4)))
	pY = int32(int64(EI&hd<<(uint(d8)%32)) | int64(pV))
	*(*int32)(unsafe.Add(a, uint32(d6)+56)) = pY
	pZ = base.B2i32(pW&255 != 0) | pT
	p0 = pS - 1
	if p0 != 0 {
		d7 = d7 + 12
		d8 = d8 + pR
		pS = p0
		pT = pZ
		pU = pX
		pV = pY
		goto ii
	}
	p1 = pZ
	goto hZ
id:
	hd = 255
	goto ie
ig:
	pR = 8
	goto ih
h0:
	p2 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(p2)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(p2)
	goto c
h1:
	if bg != 0 {
		goto ij
	}
	he = 65535
ik:
	if bg != 0 {
		goto il
	}
	p4 = 16
im:
	ea = d + 156
	eb = bj
	p5 = p3
	p6 = bj
	p7 = bj
	p8 = bj
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(ea)))
	qa = int32(int64(p9&he<<(uint(eb)%32)) | int64(p7))
	*(*int32)(unsafe.Add(a, uint32(d9)+52)) = qa
	EJ = *(*int32)(unsafe.Add(a, uint32(ea+4)))
	qb = int32(int64(EJ&he<<(uint(eb)%32)) | int64(p8))
	*(*int32)(unsafe.Add(a, uint32(d9)+56)) = qb
	qc = base.B2i32(p9&255 != 0) | p6
	qd = p5 - 1
	if qd != 0 {
		ea = ea + 12
		eb = eb + p4
		p5 = qd
		p6 = qc
		p7 = qa
		p8 = qb
		goto in
	}
	qe = qc
	goto h2
ij:
	he = 255
	goto ik
il:
	p4 = 8
	goto im
h3:
	qf = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(qf)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(qf)
	goto c
h4:
	hf = 1
	EM = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if EM == hf {
		goto io
	}
ip:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = l1
	bw = -2
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = bw
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = bw
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bw
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = bw
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bw
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = bw
	qi = d + 72
	EQ = *(*int32)(unsafe.Add(a, uint32(w)))
	ER = *(*int32)(unsafe.Add(a, uint32(EQ)+28))
	m.StepsLeft = b - 1
	m.T0[ER].(func(*base.Module, int32, int32))(m, w, qi)
	a = m.M
	b = m.StepsLeft
	ec = 0
	ed = 1
	ES = *(*int32)(unsafe.Add(a, uint32(d)+208))
	ET = *(*int32)(unsafe.Add(a, uint32(d)+332))
	EU = *(*int32)(unsafe.Add(a, uint32(d)+328))
	EV = *(*int32)(unsafe.Add(a, uint32(d)+272))
	EW = *(*int32)(unsafe.Add(a, uint32(d)+268))
	qj = d + 36
	qk = d + 24
	ql = d + 12
	EX = *(*int32)(unsafe.Add(a, uint32(w)))
	EY = *(*int32)(unsafe.Add(a, uint32(EX)+148))
	m.StepsLeft = b - 1
	m.T0[EY].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, w, ec, ed, ES, qg, pi, ET, EU, EV, EW, qj, qk, ql)
	a = m.M
	b = m.StepsLeft
	hg = d + 60
	EZ = *(*int32)(unsafe.Add(a, uint32(w)))
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)+28))
	m.StepsLeft = b - 1
	m.T0[E0].(func(*base.Module, int32, int32))(m, w, hg)
	a = m.M
	b = m.StepsLeft
	E1 = *(*int32)(unsafe.Add(a, uint32(w)))
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)+16))
	m.StepsLeft = b - 1
	m.T0[E2].(func(*base.Module, int32, int32))(m, w, ed)
	a = m.M
	b = m.StepsLeft
	E3 = *(*int32)(unsafe.Add(a, uint32(w)))
	E4 = *(*int32)(unsafe.Add(a, uint32(E3)+188))
	m.StepsLeft = b - 1
	m.T0[E4].(func(*base.Module, int32, int32))(m, w, qi)
	a = m.M
	b = m.StepsLeft
	qm = d + 48
	E5 = *(*int32)(unsafe.Add(a, uint32(w)))
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)+28))
	m.StepsLeft = b - 1
	m.T0[E6].(func(*base.Module, int32, int32))(m, w, qm)
	a = m.M
	b = m.StepsLeft
	E7 = *(*int32)(unsafe.Add(a, uint32(w)))
	E8 = *(*int32)(unsafe.Add(a, uint32(E7)+204))
	m.StepsLeft = b - 1
	m.T0[E8].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, w, ec, ec, ec, 4, 3)
	a = m.M
	b = m.StepsLeft
	E9 = *(*int32)(unsafe.Add(a, uint32(d)+272))
	Fa = *(*int32)(unsafe.Add(a, uint32(d)+268))
	Fb = *(*int32)(unsafe.Add(a, uint32(w)))
	Fc = *(*int32)(unsafe.Add(a, uint32(Fb)+72))
	m.StepsLeft = b - 1
	m.T0[Fc].(func(*base.Module, int32, int32, int32, int32))(m, w, E9, Fa, hg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = d + 344
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d + 340
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = d + 348
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = d + 336
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = d + 84
	qn = d + 88
	m.StepsLeft = b - 1
	Fd = Fn4044(m, qn, qk, ed, d+216, hg)
	a = m.M
	b = m.StepsLeft
	if Fd == ed {
		hh = hf
		goto aH
	}
	m.StepsLeft = b - 1
	Fe = Fn4044(m, qn, qj, 0, d+276, qm)
	a = m.M
	b = m.StepsLeft
	if Fe == 1 {
		hh = hf
		goto aH
	}
	qo = *(*int32)(unsafe.Add(a, uint32(d)+84))
	Ff = *(*int32)(unsafe.Add(a, uint32(qo)))
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)+28))
	m.StepsLeft = b - 1
	m.T0[Fg].(func(*base.Module, int32, int32))(m, qo, ql)
	a = m.M
	b = m.StepsLeft
	qp = *(*int32)(unsafe.Add(a, uint32(d)+84))
	Fh = *(*int32)(unsafe.Add(a, uint32(qp)))
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+24))
	m.StepsLeft = b - 1
	m.T0[Fi].(func(*base.Module, int32))(m, qp)
	a = m.M
	b = m.StepsLeft
	hh = 0
aH:
	Fj = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(Fj)
	*(*int32)(unsafe.Add(a, uint32(h))) = hh
	goto c
io:
	EN = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	EO = *(*int32)(unsafe.Add(a, uint32(EN)+20))
	m.StepsLeft = b - 1
	EP = Fn3887(m, EO, 8490329, 36)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, EP)
	a = m.M
	b = m.StepsLeft
	goto ip
eB:
	Fl = *(*int32)(unsafe.Add(a, uint32(c)+304))
	Y = c
	Z = base.B2i32(Fl == 1)
	goto i
aI:
	m.StepsLeft = b - 1
	Fn624(m, 8518415, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eC:
	S = 255
	goto eD
l:
	Ge = int32(*(*uint8)(unsafe.Add(a, uint32(B)+19)))
	if Ge != 0 {
		goto iq
	}
	Gr = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if Gr != 1 {
		goto p
	}
	Gs = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Gt = *(*int32)(unsafe.Add(a, uint32(Gs)+20))
	m.StepsLeft = b - 1
	Gu = Fn3887(m, Gt, 8518290, 65)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, Gu)
	a = m.M
	b = m.StepsLeft
p:
	if bn == 0 {
		goto ir
	}
	Gz = *(*int32)(unsafe.Add(a, uint32(ef)+44))
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)))
	bo = *(*int32)(unsafe.Add(a, uint32(GA)+8))
	sc = 1
	GB = *(*int32)(unsafe.Add(a, uint32(r)))
	GC = *(*int32)(unsafe.Add(a, uint32(GB)+104))
	m.StepsLeft = b - 1
	GD = m.T0[GC].(func(*base.Module, int32, int32) int32)(m, r, sc)
	a = m.M
	b = m.StepsLeft
	GE = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+12)))
	if GE&sc != 0 {
		goto k
	}
	sd = *(*int32)(unsafe.Add(a, uint32(r)+20))
	se = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = se
	sf = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if sf == 0 {
		goto is
	}
	l = sf
it:
	ey = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ey < 2 {
		goto N
	}
	sh = *(*int32)(unsafe.Add(a, uint32(l)))
	GP = *(*int32)(unsafe.Add(a, uint32(sh)+4))
	si = GP
	h3 = sh + 8
	ce = 1
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uA = *(*int64)(unsafe.Add(a, uint32(h3)))
	if uint32(si+1) < uint32(base.I32_wrap_i64(uA)) {
		goto iv
	}
	if ce == ey {
		goto N
	}
	I = ce
	h4 = ce
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	iy = *(*int64)(unsafe.Add(a, uint32(cf+h4<<3)))
	cg = base.I32_wrap_i64(int64(uint64(iy) >> 32))
	ch = base.I32_wrap_i64(iy)
	y = I
ix:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = y << 3
	al = y
	h5 = cf - 8 + ci
iy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sk = 0
	if al <= sk {
		bp = sk
		goto iz
	}
	uB = *(*int64)(unsafe.Add(a, uint32(h5)))
	if uint32(cg+1) < uint32(base.I32_wrap_i64(uB)) {
		goto iA
	}
	sl = 1
	sm = al - sl
	if uint32(ch) <= uint32(base.I32_wrap_i64(int64(uint64(uB)>>32))+sl) {
		al = sm
		h5 = h5 - 8
		goto iy
	}
	bp = sm + 1
iz:
	if y == bp {
		goto iB
	}
	sE = bp << 3
	ia = cf + sE
	ib = bp + 1
	if y == ib {
		goto iC
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(ci+cf-4)))
	if uint32(cg) < uint32(sJ) {
		goto iD
	}
	sK = cg
iE:
	sL = *(*int32)(unsafe.Add(a, uint32(ia)))
	if uint32(ch) < uint32(sL) {
		goto iF
	}
	sM = sL
iG:
	if I <= y {
		goto D
	}
	cj = I - y
	if y <= bp {
		goto iH
	}
	s1 = 0
	if y+1 != I {
		goto iI
	}
	s9 = s1
iJ:
	ie = 3
	ta = s9 << (uint(ie) % 32)
	tb = *(*int32)(unsafe.Add(a, uint32(l)))
	Js = *(*int64)(unsafe.Add(a, uint32(tb+y<<(uint(ie)%32)+ta)))
	*(*int64)(unsafe.Add(a, uint32(ta+(tb+ib<<(uint(ie)%32))))) = Js
D:
	GW = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(GW+sE))) = base.I64_extend_i32_u(sM) | base.I64_extend_i32_u(sK)<<32
	eD = I - y + bp + 1
aJ:
	tc = h4 + 1
	if tc < ey {
		I = eD
		h4 = tc
		goto iw
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = eD
N:
	ck = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ig = ck
	ih = ck<<3 | 4
iK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ig <= 0 {
		goto iL
	}
	td = ig - 1
	te = *(*int32)(unsafe.Add(a, uint32(l)))
	tf = ih - 8
	GX = *(*int32)(unsafe.Add(a, uint32(te+ih-12)))
	if 255 < uint32(GX) {
		ig = td
		ih = tf
		goto iK
	}
	tg = tf + te
	th = 255
	ti = *(*int32)(unsafe.Add(a, uint32(tg)))
	if uint32(th) <= uint32(ti) {
		goto iM
	}
	tj = ti
iN:
	*(*int32)(unsafe.Add(a, uint32(tg))) = tj
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = td + 1
iO:
	GY = *(*int32)(unsafe.Add(a, uint32(l)))
	GZ = *(*int32)(unsafe.Add(a, uint32(GY)))
	if 255 < uint32(GZ) {
		goto k
	}
	m.StepsLeft = b - 1
	P = Fn11151(m, sd, 128, 8398136)
	a = m.M
	b = m.StepsLeft
	if GD == 0 {
		goto iP
	}
	m.StepsLeft = b - 1
	am = Fn11151(m, sd, 16, 8398136)
	a = m.M
	b = m.StepsLeft
	tm = *(*int32)(unsafe.Add(a, uint32(P)))
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	if tn != 0 {
		goto iQ
	}
iR:
	if am != 0 {
		goto iS
	}
aK:
	eE = 0
	to = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if to == eE {
		bt = eE
		goto q
	}
	tp = *(*int32)(unsafe.Add(a, uint32(l)))
	eF = tp
iT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tq = 255
	tr = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	if uint32(tq) <= uint32(tr) {
		goto iU
	}
	eG = tr
iV:
	cl = *(*int32)(unsafe.Add(a, uint32(eF)))
	if uint32(eG) < uint32(cl) {
		bt = eE
		goto q
	}
	ts = eG + 1
	tt = (ts - cl) & 3
	if tt != 0 {
		goto iW
	}
	tx = cl
iX:
	if 3 <= uint32(eG-cl) {
		goto iY
	}
iZ:
	tz = eF + 8
	if tz != tp+to<<3 {
		eF = tz
		goto iT
	}
	bt = eE
q:
	Hi = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if Hi == 1 {
		goto i0
	}
i1:
	tQ = 0
	im = e + 68
	Hm = *(*int32)(unsafe.Add(a, uint32(r)))
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)+100))
	m.StepsLeft = b - 1
	m.T0[Hn].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, r, tQ, P, bt, 1, tQ, im, im)
	a = m.M
	b = m.StepsLeft
	Ho = *(*int32)(unsafe.Add(a, uint32(r)))
	Hp = *(*int32)(unsafe.Add(a, uint32(Ho)+28))
	m.StepsLeft = b - 1
	m.T0[Hp].(func(*base.Module, int32, int32))(m, r, im)
	a = m.M
	b = m.StepsLeft
	goto k
eH:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eE:
	m.StepsLeft = b - 1
	Fv = Fn2612(m, eg, 12)
	a = m.M
	b = m.StepsLeft
	hl = Fv
	goto eG
eI:
	m.StepsLeft = b - 1
	Fz = Fn4037(m, Fy, hm)
	a = m.M
	b = m.StepsLeft
	qw = Fz
	goto eJ
eK:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 2
	ei = *(*int32)(unsafe.Add(a, uint32(qx)))
	FA = *(*int32)(unsafe.Add(a, uint32(ei)+32))
	if uint32(FA) <= 11 {
		goto i2
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if ej == 0 {
		goto aL
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	hp = (0-ho)&7 + ho
	hq = hp + 12
	FC = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	if base.B2i32(uint32(FC) < uint32(hq))|base.B2i32(uint32(hq) < uint32(ho)) != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = hq
	if hp != 0 {
		aE = hp
		goto i3
	}
aL:
	m.StepsLeft = b - 1
	FD = Fn2611(m, ei, 12)
	a = m.M
	b = m.StepsLeft
	hr = FD
i4:
	if hr == 0 {
		goto i5
	}
	aE = hr
i3:
	FE = *(*int32)(unsafe.Add(a, uint32(qu)))
	hs = *(*int32)(unsafe.Add(a, uint32(qv)))
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = ht
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = hs
	*(*int32)(unsafe.Add(a, uint32(aE))) = ht
	if ht < hs {
		goto i6
	}
	qz = 0
i7:
	*(*int32)(unsafe.Add(a, uint32(aE))) = qz
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = aE
	FG = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+9)))
	if FG == 0 {
		goto aI
	}
	FH = int32(*(*int8)(unsafe.Add(a, uint32(bk)+8)))
	FI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn4079(m, FH, aE, 0, FI)
	a = m.M
	b = m.StepsLeft
	FJ = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	hu = FJ
	goto eL
i5:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i2:
	m.StepsLeft = b - 1
	FB = Fn2612(m, ei, 12)
	a = m.M
	b = m.StepsLeft
	hr = FB
	goto i4
i6:
	m.StepsLeft = b - 1
	FF = Fn4037(m, FE, hs)
	a = m.M
	b = m.StepsLeft
	qz = FF
	goto i7
eM:
	FM = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	qB = Fn11164(m, FM, ek, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	qC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if qC <= 0 {
		goto aM
	}
	qD = qC << 3
	if qD == 0 {
		goto aM
	}
	FN = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, qB, FN, qD)
aM:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(g))) = qB
	goto eN
eO:
	qF = qE
	b5 = b4
i8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FO = *(*int32)(unsafe.Add(a, uint32(g)))
	FP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	qG = 3
	qH = b5 + qA
	I4 = *(*int64)(unsafe.Add(a, uint32(qH)))
	*(*int64)(unsafe.Add(a, uint32(FO+FP<<(uint(qG)%32)+b5))) = I4
	FQ = *(*int32)(unsafe.Add(a, uint32(g)))
	FR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	qI = 8
	I5 = *(*int64)(unsafe.Add(a, uint32(qH+qI)))
	*(*int64)(unsafe.Add(a, uint32(FQ+FR<<(uint(qG)%32)+b5+qI))) = I5
	hx = qF + 2
	if hv&536870910 != hx {
		qF = hx
		b5 = b5 + 16
		goto i8
	}
	if hv&1 == 0 {
		goto ap
	}
	qJ = hx
	goto eP
eR:
	qO = b6 + 1
	if el != qO {
		qN = base.I32_wrap_i64(int64(uint64(ux) >> 32))
		hy = hy + 8
		b6 = qO
		goto eQ
	}
	goto I
eW:
	x = ak - 1
	goto eT
eX:
	if x < H {
		goto i9
	}
	q8 = b7
ja:
	*(*int64)(unsafe.Add(a, uint32(q8+x<<3))) = ix
	eq = H + 1
	goto aq
i9:
	hB = H - x
	hC = hB & 3
	if hC != 0 {
		goto jb
	}
	hE = hB
jc:
	if uint32(x-H) <= 4294967292 {
		goto jd
	}
je:
	F0 = *(*int32)(unsafe.Add(a, uint32(g)))
	q8 = F0
	goto ja
jb:
	qS = hC
	hD = H << 3
jf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FV = *(*int32)(unsafe.Add(a, uint32(g)))
	qT = FV + hD
	qU = 8
	I7 = *(*int64)(unsafe.Add(a, uint32(qT-qU)))
	*(*int64)(unsafe.Add(a, uint32(qT))) = I7
	qV = qS - 1
	if qV != 0 {
		qS = qV
		hD = hD - qU
		goto jf
	}
	hE = hB - hC
	goto jc
jd:
	qW = 3
	qX = hE + 4
	bm = hE<<(uint(qW)%32) + x<<(uint(qW)%32) - 32
jg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FW = *(*int32)(unsafe.Add(a, uint32(g)))
	qY = FW + bm
	qZ = 32
	q0 = 24
	I8 = *(*int64)(unsafe.Add(a, uint32(qY+q0)))
	*(*int64)(unsafe.Add(a, uint32(qY+qZ))) = I8
	FX = *(*int32)(unsafe.Add(a, uint32(g)))
	q1 = FX + bm
	q2 = 16
	I9 = *(*int64)(unsafe.Add(a, uint32(q1+q2)))
	*(*int64)(unsafe.Add(a, uint32(q1+q0))) = I9
	FY = *(*int32)(unsafe.Add(a, uint32(g)))
	q3 = FY + bm
	q4 = 8
	Ja = *(*int64)(unsafe.Add(a, uint32(q3+q4)))
	*(*int64)(unsafe.Add(a, uint32(q3+q2))) = Ja
	FZ = *(*int32)(unsafe.Add(a, uint32(g)))
	q5 = FZ + bm
	Jb = *(*int64)(unsafe.Add(a, uint32(q5)))
	*(*int64)(unsafe.Add(a, uint32(q5+q4))) = Jb
	q6 = 4
	q7 = qX - q6
	if q6 < q7 {
		qX = q7
		bm = bm - qZ
		goto jg
	}
	goto je
eY:
	uz = *(*int64)(unsafe.Add(a, uint32(hF)))
	ra = base.I32_wrap_i64(int64(uint64(uz) >> 32))
	if uint32(ra) < uint32(b8) {
		goto jh
	}
	rb = ra
ji:
	rc = base.I32_wrap_i64(uz)
	if uint32(b9) < uint32(rc) {
		goto jj
	}
	rd = rc
jk:
	*(*int64)(unsafe.Add(a, uint32(hF))) = base.I64_extend_i32_u(rb)<<32 | base.I64_extend_i32_u(rd)
	eq = H
	goto aq
jh:
	rb = b8
	goto ji
jj:
	rd = b9
	goto jk
eZ:
	rf = re
	goto e0
e1:
	rh = b9
	goto e2
e3:
	if cb&1 != 0 {
		goto jl
	}
	hH = cb
jm:
	if H == x+1 {
		goto x
	}
	rm = hH << 3
	rn = 0
	if rn < ak {
		goto jn
	}
	ro = rn
jo:
	em = rm + ro<<3
	en = rm + ca - 8
	rp = hH + 2
jp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rq = *(*int32)(unsafe.Add(a, uint32(g)))
	Jd = *(*int64)(unsafe.Add(a, uint32(en+rq)))
	*(*int64)(unsafe.Add(a, uint32(rq+em))) = Jd
	rr = *(*int32)(unsafe.Add(a, uint32(g)))
	rs = 8
	Je = *(*int64)(unsafe.Add(a, uint32(en+rr-rs)))
	*(*int64)(unsafe.Add(a, uint32(rr+em-rs))) = Je
	rt = 16
	ru = 2
	rv = rp - ru
	if ru < rv {
		em = em - rt
		en = en - rt
		rp = rv
		goto jp
	}
	goto x
jl:
	ri = cb - 1
	rj = 3
	rk = ri << (uint(rj) % 32)
	rl = *(*int32)(unsafe.Add(a, uint32(g)))
	Jc = *(*int64)(unsafe.Add(a, uint32(rl+ca+rk)))
	*(*int64)(unsafe.Add(a, uint32(rk+(rl+hG<<(uint(rj)%32))))) = Jc
	hH = ri
	goto jm
jn:
	ro = ak
	goto jo
e4:
	rx = 0
	if rx < ak {
		goto jq
	}
	ry = rx
jr:
	rz = rw
	eo = ry<<3 + 16
	ep = ca
js:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rA = *(*int32)(unsafe.Add(a, uint32(g)))
	rB = 8
	Jf = *(*int64)(unsafe.Add(a, uint32(rA+ep)))
	*(*int64)(unsafe.Add(a, uint32(rA+eo-rB))) = Jf
	rC = *(*int32)(unsafe.Add(a, uint32(g)))
	Jg = *(*int64)(unsafe.Add(a, uint32(rC+ep+rB)))
	*(*int64)(unsafe.Add(a, uint32(rC+eo))) = Jg
	rD = 16
	hI = rz + 2
	if cb&-2 != hI {
		rz = hI
		eo = eo + rD
		ep = ep + rD
		goto js
	}
	if cb&1 == 0 {
		goto x
	}
	rE = hI
	goto e5
jq:
	ry = ak
	goto jr
J:
	bn = ee
	goto l
e7:
	hK = *(*int32)(unsafe.Add(a, uint32(er)+4))
	if uint32(cd) <= uint32(hK) {
		goto jt
	}
	hP = cc
ju:
	rO = er + 8
	if rO != rJ+rI<<3 {
		cc = hP
		er = rO
		goto e6
	}
	hQ = hP
	goto e8
jt:
	if uint32(S) < uint32(hK) {
		goto jv
	}
	hL = hK
jw:
	if uint32(hL) < uint32(cd) {
		goto jx
	}
	rK = hL
jy:
	hM = cc
	hN = e + 8 + cc<<2
	hO = cd
jz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hM == 2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(hN))) = hO
	rL = 1
	rM = hM + rL
	rN = hO + rL
	if rK+1 != rN {
		hM = rM
		hN = hN + 4
		hO = rN
		goto jz
	}
	hP = rM
	goto ju
jv:
	hL = S
	goto jw
jx:
	rK = cd
	goto jy
e9:
	F3 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)+20))
	m.StepsLeft = b - 1
	F5 = Fn3887(m, F4, 8588004, 54)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, F5)
	a = m.M
	b = m.StepsLeft
	goto fa
fb:
	rP = 0
	rQ = e + 68
	F6 = *(*int32)(unsafe.Add(a, uint32(r)))
	F7 = *(*int32)(unsafe.Add(a, uint32(F6)+120))
	m.StepsLeft = b - 1
	m.T0[F7].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, r, rP, 1, es, rP, rQ, rQ)
	a = m.M
	b = m.StepsLeft
	goto ar
fc:
	rS = 0
	rT = e + 68
	F8 = *(*int32)(unsafe.Add(a, uint32(r)))
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)+108))
	m.StepsLeft = b - 1
	m.T0[F9].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, r, rS, 1, es, hR^S, rS, rT, rT)
	a = m.M
	b = m.StepsLeft
	goto ar
iq:
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cs
	aF = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+32)) = uint16(aF)
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = cs
	*(*uint16)(unsafe.Add(a, uint32(e)+44)) = uint16(aF)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = cs
	*(*uint16)(unsafe.Add(a, uint32(e)+56)) = uint16(aF)
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = cs
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = cs
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	Gf = *(*int32)(unsafe.Add(a, uint32(B)))
	Gg = *(*int32)(unsafe.Add(a, uint32(Gf)+16))
	m.StepsLeft = b - 1
	m.T0[Gg].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, B, e+8, l1, aF, aF, 200)
	a = m.M
	b = m.StepsLeft
	hS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hS <= aF {
		goto p
	}
	rW = hS
	hT = e + 21
jA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gh = int32(*(*uint8)(unsafe.Add(a, uint32(hT))))
	if Gh != 0 {
		goto p
	}
	rX = rW - 1
	if rX != 0 {
		rW = rX
		hT = hT + 12
		goto jA
	}
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = 0
	if ee != 0 {
		goto jB
	}
	rY = 16
jC:
	et = 0
	rZ = et
	r0 = hS
	eu = e + 12
	r1 = et
	ev = et
	r2 = et
jD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(eu)))
	hU = int32(int64(r3&S<<(uint(ev)%32)) | int64(rZ))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = hU
	Gi = *(*int32)(unsafe.Add(a, uint32(eu+4)))
	hV = int32(int64(Gi&S<<(uint(ev)%32)) | int64(r2))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = hV
	r4 = base.B2i32(r3&255 != 0) | r1
	r5 = r0 - 1
	if r5 != 0 {
		rZ = hU
		r0 = r5
		eu = eu + 12
		r1 = r4
		ev = ev + rY
		r2 = hV
		goto jD
	}
	if r4&1 == 0 {
		goto p
	}
	hW = hU & S
	if hW == 0 {
		goto p
	}
	Gj = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if Gj == 1 {
		goto jE
	}
jF:
	r6 = S & hV
	r7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if hW == S {
		goto jG
	}
	sa = 0
	sb = e + 68
	Go = *(*int32)(unsafe.Add(a, uint32(r7)+108))
	m.StepsLeft = b - 1
	m.T0[Go].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, r, sa, 1, r6, hW, sa, sb, sb)
	a = m.M
	b = m.StepsLeft
jH:
	Gp = *(*int32)(unsafe.Add(a, uint32(r)))
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)+28))
	m.StepsLeft = b - 1
	m.T0[Gq].(func(*base.Module, int32, int32))(m, r, e+68)
	a = m.M
	b = m.StepsLeft
	goto k
jB:
	rY = 8
	goto jC
jE:
	Gk = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Gl = *(*int32)(unsafe.Add(a, uint32(Gk)+20))
	m.StepsLeft = b - 1
	Gm = Fn3887(m, Gl, 8594868, 51)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, Gm)
	a = m.M
	b = m.StepsLeft
	goto jF
jG:
	r8 = 0
	r9 = e + 68
	Gn = *(*int32)(unsafe.Add(a, uint32(r7)+120))
	m.StepsLeft = b - 1
	m.T0[Gn].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, r, r8, 1, r6, r8, r9, r9)
	a = m.M
	b = m.StepsLeft
	goto jH
ir:
	Gv = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if Gv != 1 {
		goto k
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Gx = *(*int32)(unsafe.Add(a, uint32(Gw)+20))
	m.StepsLeft = b - 1
	Gy = Fn3887(m, Gx, 8526324, 38)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, Gy)
	a = m.M
	b = m.StepsLeft
	goto k
is:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 2
	ew = *(*int32)(unsafe.Add(a, uint32(se)))
	GF = *(*int32)(unsafe.Add(a, uint32(ew)+32))
	if uint32(GF) <= 11 {
		goto jI
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	if ex == 0 {
		goto aN
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	hY = (0-hX)&7 + hX
	hZ = hY + 12
	GH = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	if base.B2i32(uint32(GH) < uint32(hZ))|base.B2i32(uint32(hZ) < uint32(hX)) != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = hZ
	if hY != 0 {
		aG = hY
		goto jJ
	}
aN:
	m.StepsLeft = b - 1
	GI = Fn2611(m, ew, 12)
	a = m.M
	b = m.StepsLeft
	h0 = GI
jK:
	if h0 == 0 {
		goto jL
	}
	aG = h0
jJ:
	GJ = *(*int32)(unsafe.Add(a, uint32(e+8)))
	h1 = *(*int32)(unsafe.Add(a, uint32(e+76)))
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = h2
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = h1
	*(*int32)(unsafe.Add(a, uint32(aG))) = h2
	if h2 < h1 {
		goto jM
	}
	sg = 0
jN:
	*(*int32)(unsafe.Add(a, uint32(aG))) = sg
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = aG
	GL = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+9)))
	if GL == 0 {
		goto aI
	}
	GM = int32(*(*int8)(unsafe.Add(a, uint32(bo)+8)))
	GN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn4079(m, GM, aG, 0, GN)
	a = m.M
	b = m.StepsLeft
	GO = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	l = GO
	goto it
jL:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jI:
	m.StepsLeft = b - 1
	GG = Fn2612(m, ew, 12)
	a = m.M
	b = m.StepsLeft
	h0 = GG
	goto jK
jM:
	m.StepsLeft = b - 1
	GK = Fn4037(m, GJ, h1)
	a = m.M
	b = m.StepsLeft
	sg = GK
	goto jN
iv:
	sj = ce + 1
	if ey != sj {
		si = base.I32_wrap_i64(int64(uint64(uA) >> 32))
		h3 = h3 + 8
		ce = sj
		goto iu
	}
	goto N
iA:
	y = al - 1
	goto ix
iB:
	if y < I {
		goto jO
	}
	sD = cf
jP:
	*(*int64)(unsafe.Add(a, uint32(sD+y<<3))) = iy
	eD = I + 1
	goto aJ
jO:
	h6 = I - y
	h7 = h6 & 3
	if h7 != 0 {
		goto jQ
	}
	h9 = h6
jR:
	if uint32(y-I) <= 4294967292 {
		goto jS
	}
jT:
	GV = *(*int32)(unsafe.Add(a, uint32(l)))
	sD = GV
	goto jP
jQ:
	sn = h7
	h8 = I << 3
jU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(l)))
	so = GQ + h8
	sp = 8
	Ji = *(*int64)(unsafe.Add(a, uint32(so-sp)))
	*(*int64)(unsafe.Add(a, uint32(so))) = Ji
	sq = sn - 1
	if sq != 0 {
		sn = sq
		h8 = h8 - sp
		goto jU
	}
	h9 = h6 - h7
	goto jR
jS:
	sr = 3
	ss = h9 + 4
	bq = h9<<(uint(sr)%32) + y<<(uint(sr)%32) - 32
jV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GR = *(*int32)(unsafe.Add(a, uint32(l)))
	st = GR + bq
	su = 32
	sv = 24
	Jj = *(*int64)(unsafe.Add(a, uint32(st+sv)))
	*(*int64)(unsafe.Add(a, uint32(st+su))) = Jj
	GS = *(*int32)(unsafe.Add(a, uint32(l)))
	sw = GS + bq
	sx = 16
	Jk = *(*int64)(unsafe.Add(a, uint32(sw+sx)))
	*(*int64)(unsafe.Add(a, uint32(sw+sv))) = Jk
	GT = *(*int32)(unsafe.Add(a, uint32(l)))
	sy = GT + bq
	sz = 8
	Jl = *(*int64)(unsafe.Add(a, uint32(sy+sz)))
	*(*int64)(unsafe.Add(a, uint32(sy+sx))) = Jl
	GU = *(*int32)(unsafe.Add(a, uint32(l)))
	sA = GU + bq
	Jm = *(*int64)(unsafe.Add(a, uint32(sA)))
	*(*int64)(unsafe.Add(a, uint32(sA+sz))) = Jm
	sB = 4
	sC = ss - sB
	if sB < sC {
		ss = sC
		bq = bq - su
		goto jV
	}
	goto jT
iC:
	uC = *(*int64)(unsafe.Add(a, uint32(ia)))
	sF = base.I32_wrap_i64(int64(uint64(uC) >> 32))
	if uint32(sF) < uint32(cg) {
		goto jW
	}
	sG = sF
jX:
	sH = base.I32_wrap_i64(uC)
	if uint32(ch) < uint32(sH) {
		goto jY
	}
	sI = sH
jZ:
	*(*int64)(unsafe.Add(a, uint32(ia))) = base.I64_extend_i32_u(sG)<<32 | base.I64_extend_i32_u(sI)
	eD = I
	goto aJ
jW:
	sG = cg
	goto jX
jY:
	sI = ch
	goto jZ
iD:
	sK = sJ
	goto iE
iF:
	sM = ch
	goto iG
iH:
	if cj&1 != 0 {
		goto j0
	}
	ic = cj
j1:
	if I == y+1 {
		goto D
	}
	sR = ic << 3
	sS = 0
	if sS < al {
		goto j2
	}
	sT = sS
j3:
	ez = sR + sT<<3
	eA = sR + ci - 8
	sU = ic + 2
j4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sV = *(*int32)(unsafe.Add(a, uint32(l)))
	Jo = *(*int64)(unsafe.Add(a, uint32(eA+sV)))
	*(*int64)(unsafe.Add(a, uint32(sV+ez))) = Jo
	sW = *(*int32)(unsafe.Add(a, uint32(l)))
	sX = 8
	Jp = *(*int64)(unsafe.Add(a, uint32(eA+sW-sX)))
	*(*int64)(unsafe.Add(a, uint32(sW+ez-sX))) = Jp
	sY = 16
	sZ = 2
	s0 = sU - sZ
	if sZ < s0 {
		ez = ez - sY
		eA = eA - sY
		sU = s0
		goto j4
	}
	goto D
j0:
	sN = cj - 1
	sO = 3
	sP = sN << (uint(sO) % 32)
	sQ = *(*int32)(unsafe.Add(a, uint32(l)))
	Jn = *(*int64)(unsafe.Add(a, uint32(sQ+ci+sP)))
	*(*int64)(unsafe.Add(a, uint32(sP+(sQ+ib<<(uint(sO)%32))))) = Jn
	ic = sN
	goto j1
j2:
	sT = al
	goto j3
iI:
	s2 = 0
	if s2 < al {
		goto j5
	}
	s3 = s2
j6:
	s4 = s1
	eB = s3<<3 + 16
	eC = ci
j7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(l)))
	s6 = 8
	Jq = *(*int64)(unsafe.Add(a, uint32(s5+eC)))
	*(*int64)(unsafe.Add(a, uint32(s5+eB-s6))) = Jq
	s7 = *(*int32)(unsafe.Add(a, uint32(l)))
	Jr = *(*int64)(unsafe.Add(a, uint32(s7+eC+s6)))
	*(*int64)(unsafe.Add(a, uint32(s7+eB))) = Jr
	s8 = 16
	id = s4 + 2
	if cj&-2 != id {
		s4 = id
		eB = eB + s8
		eC = eC + s8
		goto j7
	}
	if cj&1 == 0 {
		goto D
	}
	s9 = id
	goto iJ
j5:
	s3 = al
	goto j6
iL:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ck >> 31 & ck
	if 0 <= ck {
		goto k
	}
	goto iO
iM:
	tj = th
	goto iN
iS:
	tA = *(*int32)(unsafe.Add(a, uint32(am)))
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	if tB != 0 {
		goto j8
	}
j9:
	tC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if tC == 0 {
		bt = am
		goto q
	}
	tD = *(*int32)(unsafe.Add(a, uint32(l)))
	eI = tD
ka:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(eI)))
	tE = 255
	tF = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	if uint32(tE) <= uint32(tF) {
		goto kb
	}
	cn = tF
kc:
	if uint32(cn) < uint32(an) {
		bt = am
		goto q
	}
	if (cn+an)&1 == 0 {
		goto kd
	}
	tH = an
ke:
	if an != cn {
		goto kf
	}
kg:
	tP = eI + 8
	if tP != tD+tC<<3 {
		eI = tP
		goto ka
	}
	bt = am
	goto q
iP:
	tk = *(*int32)(unsafe.Add(a, uint32(P)))
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	if tl == 0 {
		goto aK
	}
	base.MemoryFill(m, tk+4, int32(0), tl)
	goto aK
iQ:
	base.MemoryFill(m, tm+4, int32(0), tn)
	goto iR
iU:
	eG = tq
	goto iV
iW:
	tu = tt
	ii = cl
kh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G1 = *(*int32)(unsafe.Add(a, uint32(P)))
	ij = 1
	*(*uint8)(unsafe.Add(a, uint32(G1+ii&127)+4)) = uint8(ij)
	tv = ii + ij
	tw = tu - ij
	if tw != 0 {
		tu = tw
		ii = tv
		goto kh
	}
	tx = tv
	goto iX
iY:
	br = tx
ki:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G2 = *(*int32)(unsafe.Add(a, uint32(P)))
	eH = 127
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(G2+br&eH)+4)) = uint8(cm)
	G3 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*uint8)(unsafe.Add(a, uint32(G3+(br+cm)&eH)+4)) = uint8(cm)
	G4 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*uint8)(unsafe.Add(a, uint32(G4+(br+2)&eH)+4)) = uint8(cm)
	G5 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*uint8)(unsafe.Add(a, uint32(G5+(br+3)&eH)+4)) = uint8(cm)
	ty = br + 4
	if ts != ty {
		br = ty
		goto ki
	}
	goto iZ
j8:
	base.MemoryFill(m, tA+4, int32(0), tB)
	goto j9
kb:
	cn = tE
	goto kc
kd:
	G6 = *(*int32)(unsafe.Add(a, uint32(P)))
	ik = 1
	*(*uint8)(unsafe.Add(a, uint32(G6+an&127)+4)) = uint8(ik)
	G7 = *(*int32)(unsafe.Add(a, uint32(am)))
	tG = G7 + an&15
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(tG)+4)))
	G9 = int32(int64(G8) | int64(ik<<(uint(int32(uint32(an)>>4)&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(tG)+4)) = uint8(G9)
	tH = an + ik
	goto ke
kf:
	bs = tH
kj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ha = *(*int32)(unsafe.Add(a, uint32(P)))
	tI = 127
	co = 1
	*(*uint8)(unsafe.Add(a, uint32(Ha+bs&tI)+4)) = uint8(co)
	Hb = *(*int32)(unsafe.Add(a, uint32(am)))
	tJ = 15
	tK = Hb + bs&tJ
	Hc = int32(*(*uint8)(unsafe.Add(a, uint32(tK)+4)))
	tL = 4
	tM = 7
	Hd = int32(int64(Hc) | int64(co<<(uint(int32(uint32(bs)>>(uint(tL)%32))&tM)%32)))
	*(*uint8)(unsafe.Add(a, uint32(tK)+4)) = uint8(Hd)
	He = *(*int32)(unsafe.Add(a, uint32(P)))
	il = bs + co
	*(*uint8)(unsafe.Add(a, uint32(He+il&tI)+4)) = uint8(co)
	Hf = *(*int32)(unsafe.Add(a, uint32(am)))
	tN = Hf + il&tJ
	Hg = int32(*(*uint8)(unsafe.Add(a, uint32(tN)+4)))
	Hh = int32(int64(Hg) | int64(co<<(uint(int32(uint32(il)>>(uint(tL)%32))&tM)%32)))
	*(*uint8)(unsafe.Add(a, uint32(tN)+4)) = uint8(Hh)
	tO = bs + 2
	if cn+1 != tO {
		bs = tO
		goto kj
	}
	goto kg
i0:
	Hj = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Hk = *(*int32)(unsafe.Add(a, uint32(Hj)+20))
	m.StepsLeft = b - 1
	Hl = Fn3887(m, Hk, 8518208, 39)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, Hl)
	a = m.M
	b = m.StepsLeft
	goto i1
cj:
	Hx = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = Hx
	Hy = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = Hy & -25
	tT = 1
	m.StepsLeft = b - 1
	Hz = Fn3999(m, l0, l1, c+60, tT, eJ, c+196, k)
	a = m.M
	b = m.StepsLeft
	if Hz == 0 {
		p = eJ
		goto W
	}
	Y = c
	Z = tT
	goto i
cl:
	HP = *(*int32)(unsafe.Add(a, uint32(o)))
	HQ = *(*int32)(unsafe.Add(a, uint32(HP)+208))
	m.StepsLeft = b - 1
	m.T0[HQ].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	HR = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	io = HR
	goto ab
ck:
	HI = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	HJ = *(*int32)(unsafe.Add(a, uint32(o)))
	HK = *(*int32)(unsafe.Add(a, uint32(HJ)+48))
	m.StepsLeft = b - 1
	m.T0[HK].(func(*base.Module, int32, int32))(m, o, HI)
	a = m.M
	b = m.StepsLeft
	HL = *(*int32)(unsafe.Add(a, uint32(o)))
	HM = *(*int32)(unsafe.Add(a, uint32(HL)+208))
	m.StepsLeft = b - 1
	m.T0[HM].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	HN = *(*int32)(unsafe.Add(a, uint32(o)))
	HO = *(*int32)(unsafe.Add(a, uint32(HN)+220))
	m.StepsLeft = b - 1
	m.T0[HO].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	io = c + 484
	goto ab
bH:
	*(*uint16)(unsafe.Add(a, uint32(c)+308)) = uint16(t0)
	goto bI
bJ:
	HX = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	HY = int32(*(*uint8)(unsafe.Add(a, uint32(HX)+12)))
	t1 = HY
	goto bK
bM:
	*(*uint16)(unsafe.Add(a, uint32(c)+308)) = uint16(t0)
	goto bN
bO:
	H5 = *(*int32)(unsafe.Add(a, uint32(eK)))
	H6 = int32(*(*uint8)(unsafe.Add(a, uint32(H5)+12)))
	t7 = H6
	goto bP
bQ:
	ir = aH
	ua = cC
kk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ir)))
	ub = *(*int32)(unsafe.Add(a, uint32(eL)+24))
	if ub == 0 {
		goto aO
	}
	Ia = int32(*(*uint8)(unsafe.Add(a, uint32(ub)+33)))
	if Ia != 1 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(eL)+16)) = -2
aO:
	uc = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	if uc == 0 {
		goto aP
	}
	Ib = int32(*(*uint8)(unsafe.Add(a, uint32(uc)+33)))
	if Ib != 1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = -2
aP:
	ud = ua - 1
	if ud != 0 {
		ir = ir + 4
		ua = ud
		goto kk
	}
	goto X
	goto X
}
func Fn3991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, n, H, I, J, K, e, h, L, N, O, P, o, Q, R int32
	var S, T, U, V, W, X, Y, c, f, p, q, r, i, s, t, u int32
	var g, Z, aa, j, k, ab, v, l, w, x, ac, ad, y, z, ae, A int32
	var af, ag, ah, ai, aj, ak, B, C, D, al, E, d int32
	F = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if F != 0 {
		d = 1
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if G != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if base.B2i32(n&3 != 2)|n&4 != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if K != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	h = l0 + 8
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if L&1 != 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if N&1 != 0 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if O != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if P < 101 {
		goto e
	}
c:
	o = 0
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if Q == 1 {
		goto f
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+188))
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32, int32))(m, e, h)
	a = m.M
	b = m.StepsLeft
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if W != 0 {
		d = o
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if X&1 != 0 {
		d = o
		goto b
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(Y)
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(f) < uint32(p) {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = f - q
	i = r>>2 + 1
	if 1073741824 <= uint32(i) {
		goto i
	}
	s = p - q
	t = s >> 1
	if uint32(i) < uint32(t) {
		goto j
	}
	u = i
k:
	if 2147483644 <= uint32(s) {
		goto l
	}
	g = u
m:
	if g != 0 {
		goto n
	}
	j = 0
o:
	k = r + j
	*(*int32)(unsafe.Add(a, uint32(k))) = l0
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	l = ab - v
	w = k - l
	if l != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j + g<<2
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = k
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + 4
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn155(m, 8453963)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return d
a:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if z != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if 100 < ae {
		goto d
	}
	A = 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if af != A {
		goto d
	}
	if y < 9 {
		d = A
		goto b
	}
d:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if ag == 1 {
		goto s
	}
	B = z
t:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+34)) = uint8(C)
	D = 0
	m.StepsLeft = b - 1
	al = Fn3985(m, l2, l1, l0, D)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l1)+34)) = uint8(B)
	if al == C {
		goto u
	}
	E = D
v:
	d = E
	goto b
e:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32, int32))(m, e, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
f:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	m.StepsLeft = b - 1
	T = Fn3887(m, S, 8515569, 43)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, T)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	x = f
	goto r
j:
	u = t
	goto k
l:
	g = 1073741823
	goto m
n:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aa = Fn11164(m, Z, g, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	j = aa
	goto o
p:
	base.MemoryCopy(m, w, v, l)
	goto q
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	m.StepsLeft = b - 1
	aj = Fn3887(m, ai, 8475455, 43)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	B = ak
	goto t
u:
	E = 2
	goto v
}
func Fn4978(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, e, f, c, n, h, o, A, B, i, p, C, q, r, s int32
	var D, t, j, g, u, v, d, E, F, G, H, I, J, w, K, x int32
	var L, N, y, z int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if k&-4 != 108 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	l = k
	e = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = l0 + 108 + e<<2
	c = l0 + l + e*20
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if n&28 != 8 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = B + 4
	p = o << 3
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if A != C {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s == c {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = s
	j = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	g = Fn4905(m, t, D, l2, 1)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = g
j:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if u != c {
		t = u
		j = g
		goto h
	}
b:
	y = e + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if uint32(y) < uint32(int32(uint32(z-108)>>2)) {
		l = z
		e = y
		goto e
	}
	goto d
a:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if c != v {
		goto k
	}
	x = n
l:
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(L)
	N = x & 128
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(N)
	goto b
g:
	q = 8
	r = p - q
	if r != 0 {
		i = i + q
		p = r
		goto f
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	goto j
k:
	d = v
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)+8))))
	if E != 0 {
		goto n
	}
o:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	J = I - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(J)
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w != c {
		d = w
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	x = K
	goto l
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn4907(m, F, d, G)
	a = m.M
	b = m.StepsLeft
	goto o
}
