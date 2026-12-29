//go:build !arm64 && !amd64

package p12

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p11"
	"sync/atomic"
	"unsafe"
)

func Fn2235(m *base.Module, l0 int32) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var t uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K9, avD, ap, vg, La, vh, avE, no, avF, Lb, avG, Lc, Ld, q, Le, Lf int32
	var vi, np, avH, vj, avI, avJ, vk, vl, Lg, nq, Lh, Li, Lj, avK, avL, Lk int32
	var Ll, Lm, avM, Ln, Lo, avN, avO, Lp, Lq, vm, Lr, s, avP, vn, vo, avQ int32
	var avR, hF, avS, nr, hG, vp, Ls, avT, ns, Lt, hH, avU, avV, Lu, nt, Lv int32
	var Lw, vq, avW, avX, hI, vr, Lx, Ly, avY, Lz, LA, vs, avZ, nu, LB, vt int32
	var LC, LD, hJ, av0, LE, av1, av2, LF, nv, LG, vu, av3, nw, av4, av5, vv int32
	var av6, av7, vw, vx, vy, H, B, nx, vz, dE, vA, vB, vC, vD, vE, vF int32
	var vG, vH, av8, LH, av9, awa, awb, cb, awc, vI, LI, hK, hL, awd, hM, hN int32
	var awe, vJ, ny, awf, bV, dF, hO, vK, awg, awh, awi, LJ, awj, LK, LL, LM int32
	var awk, awl, vL, fd, nz, awm, vM, awn, awo, awp, awq, awr, aws, awt, awu, awv int32
	var fe, nA, aww, vN, awx, awy, awz, awA, awB, awC, awD, awE, awF, awG, LN, cc int32
	var ff, nB, awH, vO, awI, awJ, awK, awL, awM, awN, awO, awP, awQ, fg, nC, awR int32
	var vP, awS, awT, awU, awV, awW, awX, awY, awZ, aw0, dG, aw1, LO, aw2, LP, LQ int32
	var hP, hQ, fh, hR, aw3, hS, aw4, LR, fi, LS, aw5, aw6, LT, LU, aw7, vQ int32
	var LV, LW, aw8, aw9, nD, axa, LX, LY, axb, vR, axc, axd, axe, axf, nE, vS int32
	var axg, axh, axi, axj, LZ, axk, L0, L1, L4, axl, axm, hT, dH, axn, L5, vT int32
	var hU, vU, axo, fj, vV, axp, nF, vW, axq, vX, ba, L7, bb, bc, hV, ai int32
	var D, bd, aN, be, bf, bg, bh, av, aO, bi, bj, N, bk, bl, bm, bn int32
	var bo, aP, vY, axr, axs, axt, L9, axu, Ma, Mb, Mc, axv, cd, axw, vZ, Md int32
	var hW, hX, axx, hY, hZ, axy, v0, nG, axz, Me, nH, nI, nJ, h0, axA, Mf int32
	var bW, fk, Mg, Mh, nK, h1, axB, Mi, nL, axC, v1, nM, h2, h3, h4, axD int32
	var axE, v2, v3, nN, nO, axF, v4, nP, h5, v5, v6, axG, axH, v7, v8, Mj int32
	var axI, axJ, Mk, axK, v9, fl, nQ, h6, axL, axM, axN, Ml, nR, axO, wa, nS int32
	var h7, dI, nT, axP, axQ, wb, wc, axR, axS, nU, wd, bX, axT, nV, axU, we int32
	var nW, aq, nX, axV, wf, wg, h8, fm, h9, axW, ia, Mm, Mn, nY, Mo, nZ int32
	var wh, Mp, Mq, wi, axX, Mr, Ms, Mt, Mu, n0, wj, wk, axY, Mv, Mw, Mx int32
	var My, axZ, n1, ax0, ax1, fn, fo, Mz, MA, MB, MC, ax2, ax3, ax4, ax5, ax6 int32
	var ax7, wl, MD, wm, fp, ME, n2, ib, ax8, MF, n3, ax9, wn, n4, ic, id int32
	var ie, aya, ayb, wo, wp, n5, n6, ayc, wq, n7, ig, wr, ws, ayd, aye, wt int32
	var wu, MG, ayf, ayg, MH, ayh, wv, n8, ayi, ayj, ayk, ayl, aym, ayn, ayo, n9 int32
	var ayp, ayq, oa, ayr, ays, ww, MI, wx, ayt, ayu, ayv, wy, ayw, ayx, ob, ayy int32
	var ayz, MJ, ayA, ayB, ih, ayC, ayD, ayE, ayF, ayG, MK, ML, MM, ayH, oc, ayI int32
	var ii, MN, wz, MO, od, MP, wA, MQ, wB, MR, MS, MT, MU, ayJ, MV, MW int32
	var MX, MY, MZ, wC, wD, wE, M0, M1, ayK, M2, M3, M4, M5, M6, M7, ayL int32
	var ayM, oe, ayN, ayO, of, fq, ij, ayP, ayQ, M8, M9, ayR, wF, ayS, ayT, ayU int32
	var dJ, dK, dL, ar, A, dM, bY, dN, ce, dO, dP, dQ, dR, aw, dS, dT int32
	var dU, dV, dW, dX, dY, ayV, ayW, ik, il, og, Na, oh, Nb, ayX, Nc, Nd int32
	var oi, bp, Ne, ayY, wG, wH, im, ayZ, ay0, bq, ay1, in, Nf, wI, Ng, oj int32
	var Nh, Ni, Nj, Nk, wJ, Nl, Nm, Nn, ay2, No, Np, Nq, Nr, Ns, wK, wL int32
	var wM, Nt, ay3, Nu, Nv, Nw, wN, wO, Nx, ay4, ay5, Ny, Nz, ay6, ay7, ok int32
	var ay8, io, ay9, fr, br, ol, aza, wP, azb, azc, azd, aze, azf, azg, azh, azi int32
	var azj, azk, wQ, wR, azl, ip, azm, azn, NA, NB, wS, NC, ND, NE, fs, wT int32
	var om, NF, wU, azo, azp, azq, azr, azs, azt, azu, azv, azw, NG, NH, iq, azx int32
	var azy, bs, azz, ir, NI, wV, NJ, on, NK, NL, NM, NN, wW, NO, NP, NQ int32
	var azA, NR, NS, NT, NU, NV, wX, wY, wZ, NW, azB, NX, NY, NZ, w0, w1 int32
	var N0, azC, azD, N1, N2, azE, azF, oo, azG, op, ft, azH, w2, N3, is, azI int32
	var azJ, bt, azK, it, N4, w3, N5, oq, N6, N7, N8, N9, w4, Oa, Ob, Oc int32
	var azL, Od, Oe, Of, Og, Oh, w5, w6, w7, Oi, azM, Oj, Ok, Ol, w8, w9 int32
	var Om, azN, azO, On, Oo, azP, azQ, or, azR, azS, Op, xa, Oq, iu, azT, azU int32
	var bu, azV, iv, Or, xb, Os, os, Ot, Ou, Ov, Ow, xc, Ox, Oy, Oz, azW int32
	var OA, OB, OC, OD, OE, xd, xe, xf, OF, azX, OG, OH, OI, xg, xh, OJ int32
	var azY, azZ, OK, OL, az0, az1, ot, az2, az3, OM, ON, az4, OO, fu, az5, OP int32
	var xi, xj, ou, az6, fv, xk, az7, ov, iw, OQ, xl, az8, az9, aAa, xm, aAb int32
	var F, OR, OS, OT, fw, xn, OU, OV, OW, ow, OX, OY, xo, aAc, OZ, O0 int32
	var O1, xp, xq, xr, O2, O3, O4, aAd, xs, ix, xt, O5, ox, O6, O7, xu int32
	var aAe, aAf, O8, O9, aAg, aAh, Pa, Pb, iy, oy, Pc, aAi, Pd, G, Pe, Pf int32
	var aAj, aAk, aAl, aAm, aAn, aAo, oz, Pg, xv, Ph, Pi, oA, Pj, Pk, Pl, Pm int32
	var aAp, aAq, aAr, aAs, fx, cf, xw, oB, Pn, xx, aAt, aAu, aAv, aAw, aAx, aAy int32
	var aAz, aAA, aAB, aAC, Po, xy, Pp, iz, aAD, aAE, cg, xz, oC, Pq, xA, aAF int32
	var aAG, aAH, aAI, aAJ, aAK, aAL, aAM, aAN, aAO, Pr, xB, Ps, iA, aAP, aAQ, Pt int32
	var aAR, Pu, aAS, aAT, aAU, aAV, aAW, aAX, aAY, ch, xC, aAZ, aA0, aA1, aA2, aQ int32
	var Pv, aA3, xD, Pw, aA4, aA5, Px, Py, aA6, aA7, aA8, aA9, xE, Pz, aBa, fy int32
	var aBb, PA, xF, xG, oD, aBc, fz, xH, aBd, oE, iB, PB, xI, aBe, PC, iC int32
	var oF, PD, aBf, aBg, aBh, ci, aBi, aBj, PE, PF, aBk, PG, aBl, xJ, aBm, aBn int32
	var aBo, aBp, aBq, bv, aBr, xK, aBs, PH, aBt, aBu, PI, oG, aBv, PJ, PK, aBw int32
	var PL, aBx, aBy, aBz, aBA, aBB, O, cj, ck, aBC, oH, iD, oI, aBD, iE, iF int32
	var aBE, xL, oJ, aBF, dZ, iG, oK, d0, PM, aBG, aBH, PN, aBI, PO, PP, PQ int32
	var aBJ, aBK, aBL, aBM, aBN, aBO, PR, aBP, aBQ, aBR, oL, iH, PS, aBS, PT, PU int32
	var d1, iI, aBT, aBU, PV, aBV, aBW, aBX, PW, aBY, aBZ, aB0, aB1, aB2, aB3, aB4 int32
	var aB5, aB6, PX, oM, iJ, PY, aB7, PZ, P0, d2, iK, aB8, aB9, P1, aCa, aCb int32
	var aCc, P2, aCd, aCe, aCf, aCg, aCh, aCi, aCj, aCk, P3, aCl, P4, aCm, aCn, oN int32
	var oO, fA, iL, fB, aCo, P5, aCp, aCq, P, cl, cm, aCr, oP, iM, oQ, aCs int32
	var iN, iO, aCt, xM, oR, aCu, aCv, P6, fC, oS, xN, oT, P7, aCw, aCx, P8 int32
	var aCy, P9, Qa, Qb, aCz, aCA, aCB, aCC, aCD, aCE, aCF, Qc, d3, iP, aCG, aCH int32
	var Qd, aCI, aCJ, aCK, Qe, aCL, aCM, aCN, aCO, aCP, aCQ, aCR, aCS, Qf, fD, d4 int32
	var iQ, aCT, aCU, Qg, aCV, aCW, aCX, Qh, aCY, aCZ, aC0, aC1, aC2, aC3, aC4, fE int32
	var aC5, Qi, aC6, aC7, xO, xP, iR, iS, fF, aC8, cn, co, cp, d5, cq, aF int32
	var cr, cs, ct, cu, cv, cw, d6, cx, d7, cy, d8, cz, cA, cB, cC, cD int32
	var aC9, Qj, Qk, iT, fG, Ql, aDa, oU, oV, oW, r, E, xQ, iU, oX, bw int32
	var iV, Qm, Qn, oY, oZ, o0, o1, o2, o3, aDb, Qo, Qp, fH, fI, o4, Qq int32
	var xR, aDc, aDd, aDe, aDf, aDg, aDh, aDi, aDj, aDk, Qr, Qs, iW, aDl, aDm, bx int32
	var aDn, iX, Qt, xS, Qu, o5, Qv, Qw, Qx, Qy, xT, Qz, QA, QB, aDo, QC int32
	var QD, QE, QF, QG, xU, xV, xW, QH, aDp, QI, QJ, QK, xX, xY, QL, aDq int32
	var aDr, QM, QN, aDs, aDt, o6, aDu, QO, QP, QQ, fJ, fK, o7, QR, xZ, aDv int32
	var aDw, aDx, aDy, aDz, aDA, aDB, aDC, aDD, QS, QT, iY, aDE, aDF, by, aDG, iZ int32
	var QU, x0, QV, o8, QW, QX, QY, QZ, x1, Q0, Q1, Q2, aDH, Q3, Q4, Q5 int32
	var Q6, Q7, x2, x3, x4, Q8, aDI, Q9, Ra, Rb, x5, x6, Rc, aDJ, aDK, Rd int32
	var Re, aDL, aDM, o9, aDN, Rf, Rg, Rh, i0, Ri, x7, i1, Rj, aDO, i2, Rk int32
	var x8, i3, Rl, aDP, aDQ, aDR, aDS, aDT, aDU, aDV, pa, aDW, Rm, Rn, x9, Ro int32
	var fL, aDX, fM, pb, Rp, ya, aDY, aDZ, aD0, aD1, aD2, aD3, aD4, aD5, aD6, Rq int32
	var Rr, i4, aD7, aD8, bz, aD9, i5, Rs, yb, Rt, pc, Ru, Rv, Rw, Rx, yc int32
	var Ry, Rz, RA, aEa, RB, RC, RD, RE, RF, yd, ye, yf, RG, aEb, RH, RI int32
	var RJ, yg, yh, RK, aEc, aEd, RL, RM, aEe, aEf, pd, aEg, RN, aEh, aEi, yi int32
	var RO, fN, fO, pe, RP, yj, aEj, aEk, aEl, aEm, aEn, aEo, aEp, aEq, aEr, RQ int32
	var RR, i6, aEs, aEt, bA, aEu, i7, RS, yk, RT, pf, RU, RV, RW, RX, yl int32
	var RY, RZ, R0, aEv, R1, R2, R3, R4, R5, ym, yn, yo, R6, aEw, R7, R8 int32
	var R9, yp, yq, Sa, aEx, aEy, Sb, Sc, aEz, aEA, pg, aEB, Sd, aEC, yr, ys int32
	var Se, fP, fQ, ph, Sf, yt, aED, aEE, aEF, aEG, aEH, aEI, aEJ, aEK, aEL, Sg int32
	var Sh, i8, aEM, aEN, bB, aEO, i9, Si, yu, Sj, pi, Sk, Sl, Sm, Sn, yv int32
	var So, Sp, Sq, aEP, Sr, Ss, St, Su, Sv, yw, yx, yy, Sw, aEQ, Sx, Sy int32
	var Sz, yz, yA, SA, aER, aES, SB, SC, aET, aEU, pj, aEV, SD, aEW, yB, SE int32
	var aEX, aEY, aEZ, fR, yC, fS, SF, yD, aE0, aE1, aE2, aE3, aE4, aE5, aE6, aE7 int32
	var aE8, SG, yE, SH, ja, aE9, aFa, bC, aFb, jb, SI, yF, SJ, pk, SK, SL int32
	var SM, SN, yG, SO, SP, SQ, aFc, SR, SS, ST, SU, SV, yH, yI, yJ, SW int32
	var aFd, SX, SY, SZ, yK, yL, S0, aFe, aFf, S1, S2, aFg, aFh, pl, aFi, S3 int32
	var yM, aFj, S4, S5, pm, S6, aFk, yN, S7, jc, aFl, aFm, bD, aFn, jd, S8 int32
	var yO, S9, pn, Ta, Tb, Tc, Td, yP, Te, Tf, Tg, aFo, Th, Ti, Tj, Tk int32
	var Tl, yQ, yR, yS, Tm, aFp, Tn, To, Tp, yT, yU, Tq, aFq, aFr, Tr, Ts int32
	var aFs, aFt, po, aFu, Tt, aFv, aFw, fT, fU, Tu, yV, aFx, aFy, aFz, aFA, aFB int32
	var aFC, aFD, aFE, aFF, Tv, yW, Tw, je, aFG, aFH, bE, aFI, jf, Tx, yX, Ty int32
	var pp, Tz, TA, TB, TC, yY, TD, TE, TF, aFJ, TG, TH, TI, TJ, TK, yZ int32
	var y0, y1, TL, aFK, TM, TN, TO, y2, y3, TP, aFL, aFM, TQ, TR, aFN, aFO int32
	var pq, aFP, aFQ, y4, aFR, aFS, TS, aFT, TT, aFU, aFV, aFW, g, i, pr, ps int32
	var ax, c, aG, jg, fV, jh, ji, jj, y5, aFX, aFY, TU, aFZ, aF0, aF1, TV int32
	var d9, aF2, aF3, jk, aF4, TW, aF5, TX, TY, TZ, aF6, T1, T2, T3, T4, T5 int32
	var aF7, aF8, aF9, aGa, aGb, jl, T6, aGc, aGd, T7, aGe, jm, T8, aGf, T9, aGg int32
	var Ua, Ub, aGh, jn, aGi, y6, aGj, aGk, fW, aGl, cE, Uc, aGm, aGn, aGo, aGp int32
	var aGq, Ud, jo, aGr, y7, aGs, pt, aGt, aGu, Ue, y8, aGv, aGw, Uf, aGx, aGy int32
	var aGz, Ug, ea, aGA, aGB, jp, aGC, Uh, aGD, Ui, Uj, Uk, aGE, Ul, Um, Un int32
	var Uo, Up, aGF, aGG, aGH, aGI, aGJ, jq, Uq, aGK, aGL, Ur, aGM, jr, Us, aGN int32
	var Ut, aGO, Uu, Uv, aGP, js, aGQ, y9, aGR, aGS, fX, aGT, cF, Uw, aGU, aGV int32
	var aGW, aGX, aGY, Ux, jt, aGZ, za, aG0, pu, aG1, aG2, Uy, zb, zc, zd, cG int32
	var Uz, UA, pv, UB, aG3, pw, ju, aG4, UC, aG5, px, aG6, UD, UE, ze, aG7 int32
	var zf, aG8, aG9, UF, aHa, aHb, aHc, aHd, aHe, UG, x, aHf, aHg, aHh, zg, UH int32
	var UI, aHi, aHj, aHk, zh, zi, UJ, py, UK, aHl, pz, zj, aHm, UL, aHn, aHo int32
	var zk, UM, UN, UO, zl, aHp, aHq, bZ, zm, UP, UQ, pA, UR, aHr, pB, zn int32
	var aHs, US, aHt, aHu, aHv, zo, UT, aHw, zp, aHx, aHy, aHz, aHA, aHB, UU, aHC int32
	var aHD, UV, fY, aHE, jv, aHF, UW, aHG, UX, UY, UZ, aHH, U0, U1, U2, U3 int32
	var U4, zq, U5, aHI, aHJ, aHK, aR, U6, zr, zs, aHL, zt, aHM, U7, aHN, aHO int32
	var aHP, aHQ, aHR, jw, aHS, zu, aHT, pC, aHU, aHV, aHW, U8, U9, Va, Vb, Vc int32
	var aHX, aHY, pD, fZ, aHZ, jx, aH0, Vd, aH1, Ve, Vf, Vg, aH2, Vh, Vi, Vj int32
	var Vk, aH3, Vl, aH4, aH5, aH6, aS, Vm, zv, zw, aH7, zx, aH8, Vn, aH9, aIa int32
	var aIb, aIc, aId, jy, aIe, zy, aIf, pE, aIg, aIh, aIi, Vo, Vp, Vq, zz, pF int32
	var Vr, aIj, Vs, Vt, pG, aIk, Vu, Vv, Vw, Vx, zA, zB, zC, zD, zE, aIl int32
	var zF, pH, aIm, zG, zH, zI, aIn, aIo, Vy, aIp, aIq, aIr, Vz, eb, aIs, aIt int32
	var jz, aIu, VA, aIv, VB, VC, VD, aIw, VE, VF, VG, VH, VI, aIx, aIy, aIz int32
	var aIA, aIB, jA, VJ, aIC, aID, VK, aIE, jB, VL, aIF, VM, aIG, VN, VO, aIH int32
	var jC, aII, zJ, aIJ, aIK, f0, aIL, cH, VP, aIM, aIN, aIO, aIP, aIQ, VQ, jD int32
	var aIR, zK, aIS, pI, aIT, aIU, VR, zL, aIV, aIW, VS, aIX, aIY, aIZ, VT, ec int32
	var aI0, aI1, jE, aI2, VU, aI3, VV, VW, VX, aI4, VY, VZ, V0, V1, V2, aI5 int32
	var aI6, aI7, aI8, aI9, jF, V3, aJa, aJb, V4, aJc, jG, V5, aJd, V6, aJe, V7 int32
	var V8, aJf, jH, aJg, zM, aJh, aJi, f1, aJj, cI, V9, aJk, aJl, aJm, aJn, aJo int32
	var Wa, jI, aJp, zN, aJq, pJ, aJr, aJs, Wb, Wc, aJt, aJu, aH, Wd, We, jJ int32
	var zO, Wf, zP, aJv, aJw, zQ, pK, Wg, aJx, Wh, Wi, pL, aJy, Wj, Wk, Wl int32
	var Wm, zR, zS, zT, Wn, zU, aJz, zV, pM, aJA, zW, zX, Wo, aJB, aJC, Wp int32
	var f2, aJD, jK, aJE, Wq, aJF, Wr, Ws, Wt, aJG, Wu, Wv, Ww, Wx, Wy, zY int32
	var pN, aJH, aJI, aJJ, aT, Wz, zZ, z0, aJK, z1, aJL, WA, aJM, aJN, aJO, aJP int32
	var aJQ, jL, aJR, z2, aJS, pO, aJT, aJU, aJV, WB, WC, WD, z3, z4, aJW, aJX int32
	var pP, jM, f3, aJY, jN, aJZ, WE, aJ0, WF, WG, WH, aJ1, WI, WJ, WK, WL int32
	var aJ2, WM, aJ3, aJ4, aJ5, aU, WN, z5, z6, aJ6, z7, aJ7, WO, aJ8, aJ9, aKa int32
	var aKb, aKc, jO, aKd, z8, aKe, pQ, aKf, aKg, aKh, WP, WQ, WR, pR, aKi, aKj int32
	var aKk, z9, cJ, WS, WT, pS, WU, aKl, jP, jQ, aKm, WV, aKn, pT, aKo, WW int32
	var WX, pU, aKp, Aa, aKq, aKr, WY, Ab, aKs, aKt, aKu, Ac, aKv, aKw, pV, aKx int32
	var pW, aKy, jR, aKz, aKA, aKB, aKC, WZ, W0, jS, aKD, aKE, bF, aKF, jT, W1 int32
	var Ad, W2, pX, W3, W4, W5, W6, Ae, W7, W8, W9, aKG, Xa, Xb, Xc, Xd int32
	var Xe, Af, Ag, Ah, Xf, aKH, Xg, Xh, Xi, Ai, Aj, Xj, aKI, aKJ, Xk, Xl int32
	var aKK, aKL, pY, aKM, aKN, Xm, b0, pZ, aKO, Ak, aKP, aKQ, aKR, aKS, aKT, aKU int32
	var aKV, aKW, aKX, aKY, Xn, aKZ, Xo, aK0, Xp, aK1, aK2, aK3, y, aK4, aK5, aK6 int32
	var Al, Xq, Xr, aK7, aK8, aK9, Am, An, Xs, p0, Xt, aLa, p1, Ao, aLb, Xu int32
	var aLc, aLd, Ap, Xv, Xw, Xx, Aq, aLe, aLf, b1, Ar, Xy, Xz, p2, XA, aLg int32
	var p3, As, aLh, XB, aLi, aLj, aLk, At, XC, aLl, Au, aLm, aLn, aLo, XD, aLp int32
	var aLq, Av, Aw, cK, XE, XF, p4, XG, aLr, p5, jU, aLs, XH, aLt, p6, aLu int32
	var XI, XJ, Ax, aLv, Ay, aLw, aLx, XK, aLy, aLz, aLA, Az, aLB, aLC, XL, f4 int32
	var aLD, XM, ab, ed, aLE, XN, AA, jV, p7, aLF, f5, AB, aLG, AC, p8, aLH int32
	var cL, f6, jW, aLI, AD, AE, aLJ, aLK, aLL, XO, aLM, XP, XQ, XR, aLN, aLO int32
	var XS, aLP, aLQ, XT, aLR, aLS, aLT, jX, jY, ee, XU, f7, jZ, XV, aLU, j0 int32
	var aLV, XW, ay, XX, aLW, aLX, XY, XZ, aLY, AF, X0, X1, aLZ, X2, AG, X3 int32
	var X4, ef, X5, aL0, p9, X6, X7, aL1, X8, aL2, X9, aL3, Ya, qa, Yb, aL4 int32
	var Yc, Yd, Ye, Yf, Yg, f8, Yh, Yi, j1, Yj, Yk, AH, qb, Yl, AI, Ym int32
	var Yn, Yo, AJ, Yp, Yq, AK, Yr, Ys, AL, AM, AN, AO, Yt, Yu, Yv, aL5 int32
	var aL6, aL7, aL8, Yw, Yx, aL9, AP, AQ, Yy, Yz, YA, aMa, qc, aMb, YB, YC int32
	var aMc, AR, aMd, aMe, aMf, z, aMg, aMh, aMi, AS, YD, YE, aMj, aMk, aMl, AT int32
	var AU, YF, qd, YG, aMm, qe, AV, aMn, YH, aMo, aMp, AW, YI, YJ, YK, AX int32
	var aMq, aMr, b2, AY, YL, YM, qf, YN, aMs, qg, AZ, aMt, YO, aMu, aMv, aMw int32
	var A0, YP, aMx, A1, aMy, aMz, aMA, aMB, aMC, aV, YQ, A2, aMD, aME, YR, aMF int32
	var aMG, aMH, YS, eg, aMI, aMJ, j2, aMK, YT, aML, YU, YV, YW, aMM, YX, YY int32
	var YZ, Y0, Y1, aMN, aMO, aMP, aMQ, aMR, j3, Y2, aMS, aMT, Y3, aMU, j4, Y4 int32
	var aMV, Y5, aMW, Y6, Y7, aMX, j5, aMY, A3, aMZ, aM0, f9, aM1, cM, Y8, aM2 int32
	var aM3, aM4, aM5, aM6, Y9, j6, aM7, A4, aM8, qh, aM9, aNa, Za, Zb, A5, Zc int32
	var A6, Zd, Ze, qi, Zf, aNb, aNc, Zg, Zh, Zi, bG, qj, aNd, aNe, aNf, aNg int32
	var aNh, aNi, aNj, aNk, Zj, A7, aNl, aNm, Zk, aNn, aNo, aNp, Zl, eh, aNq, aNr int32
	var j7, aNs, Zm, aNt, Zn, Zo, Zp, aNu, Zq, Zr, Zs, Zt, Zu, aNv, aNw, aNx int32
	var aNy, aNz, j8, Zv, aNA, aNB, Zw, aNC, j9, Zx, aND, Zy, aNE, Zz, ZA, aNF int32
	var ka, aNG, A8, aNH, aNI, ga, aNJ, cN, ZB, aNK, aNL, aNM, aNN, aNO, ZC, kb int32
	var aNP, A9, aNQ, qk, aNR, aNS, ZD, aI, ZE, Ba, ZF, Bb, ZG, ZH, ql, ZI int32
	var aNT, aNU, ZJ, ZK, ZL, bH, aNV, aNW, aNX, aNY, aNZ, aN0, aN1, aN2, ZM, ZN int32
	var aN3, aN4, ZO, gb, aN5, kc, aN6, ZP, aN7, ZQ, ZR, ZS, aN8, ZT, ZU, ZV int32
	var ZW, ZX, ZY, aN9, aOa, aOb, aW, ZZ, Bc, Bd, aOc, Be, aOd, Z0, aOe, aOf int32
	var aOg, aOh, aOi, kd, aOj, Bf, aOk, qm, aOl, aOm, aOn, Z1, Z2, Z3, Z4, Bg int32
	var aOo, aOp, Z5, aOq, aOr, aOs, Z6, ei, aOt, aOu, ke, aOv, Z7, aOw, Z8, Z9 int32
	var aaa, aOx, aab, aac, aad, aae, aaf, aOy, aOz, aOA, aOB, aOC, kf, aag, aOD, aOE int32
	var aah, aOF, kg, aai, aOG, aaj, aOH, aak, aal, aOI, kh, aOJ, Bh, aOK, aOL, gc int32
	var aOM, cO, aam, aON, aOO, aOP, aOQ, aOR, aan, ki, aOS, Bi, aOT, qn, aOU, aOV int32
	var aao, aap, gd, aaq, Bj, qo, aOW, aar, kj, Bk, aas, Bl, aat, aau, qp, aav int32
	var aOX, aOY, aaw, aax, aay, bI, aOZ, aO0, aO1, aO2, aO3, aO4, aO5, aO6, aaz, aO7 int32
	var Bm, aaA, Bn, aO8, aO9, aaB, aPa, aPb, aaC, ge, aPc, kk, aPd, aaD, aPe, aaE int32
	var aaF, aaG, aPf, aaH, aaI, aaJ, aaK, aPg, aaL, aPh, aPi, aPj, aX, aaM, Bo, Bp int32
	var aPk, Bq, aPl, aaN, aPm, aPn, aPo, aPp, aPq, kl, aPr, Br, aPs, qq, aPt, aPu int32
	var aPv, aaO, aaP, aaQ, aaR, Bs, aaS, Bt, aaT, aaU, qr, aaV, aaW, aPw, aPx, aaX int32
	var aaY, aaZ, bJ, qs, aPy, aPz, aPA, aPB, aPC, aPD, aPE, aPF, aa0, aa1, aPG, aPH int32
	var aa2, gf, aPI, km, aPJ, aa3, aPK, aa4, aa5, aa6, aPL, aa7, aa8, aa9, aba, aPM int32
	var abb, aPN, aPO, aPP, aY, abc, Bu, Bv, aPQ, Bw, aPR, abd, aPS, aPT, aPU, aPV int32
	var aPW, kn, aPX, Bx, aPY, qt, aPZ, aP0, aP1, abe, abf, abg, By, qu, abh, aP2 int32
	var abi, abj, qv, aP3, abk, abl, abm, abn, Bz, BA, BB, abo, BC, aP4, BD, qw int32
	var aP5, BE, BF, BG, aP6, aP7, abp, aP8, aP9, aQa, abq, ej, aQb, aQc, ko, aQd int32
	var abr, aQe, abs, abt, abu, aQf, abv, abw, abx, aby, abz, aQg, aQh, aQi, aQj, aQk int32
	var kp, abA, aQl, aQm, abB, aQn, kq, abC, aQo, abD, aQp, abE, abF, aQq, kr, aQr int32
	var BH, aQs, aQt, gg, aQu, cP, abG, aQv, aQw, aQx, aQy, aQz, abH, ks, aQA, BI int32
	var aQB, qx, aQC, aQD, abI, abJ, qy, kt, qz, qA, qB, qC, ku, qD, qE, qF int32
	var kv, BJ, BK, ek, aQE, BL, abK, BM, BN, aQF, kw, kx, aQG, qG, ky, cQ int32
	var cR, cS, aZ, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, aj, abL int32
	var aQH, aQI, abM, aQJ, abN, abO, abP, aQK, aQL, a0, abQ, BO, aQM, bK, aQN, aQO int32
	var aQP, abR, aQQ, aQR, abS, kz, abT, abU, abV, abW, BP, BQ, BR, BS, abX, aQS int32
	var abY, abZ, BT, ab0, ab1, ab2, BU, ab3, BV, aQT, BW, ab4, ab5, kA, BX, aQU int32
	var ab6, aQV, ab7, ab8, el, ab9, aca, BY, BZ, B0, B1, acb, B2, aQW, B3, B4 int32
	var acc, acd, ace, acf, acg, ach, qH, B5, B6, B7, qI, aQX, aci, aQY, acj, ack int32
	var acl, acm, aQZ, qJ, qK, qL, qM, qN, b3, gh, B8, u, acn, v, qO, ak int32
	var Q, aJ, qP, n, em, gi, gj, qQ, qR, qS, qT, qU, qV, qW, qX, qY int32
	var B9, aco, acp, aQ0, acq, qZ, Ca, Cb, Cc, Cd, Ce, acr, Cf, aQ1, Cg, Ch int32
	var q0, aQ2, Ci, acs, act, acu, Cj, bL, Ck, q1, en, acv, Cl, aQ3, aQ4, aQ5 int32
	var acw, acx, acy, Cm, aQ6, aQ7, aQ8, acz, acA, q2, acB, aQ9, acC, acD, c4, c5 int32
	var acE, Cn, acF, acG, q3, acH, acI, Co, acJ, acK, aRa, acL, acM, acN, acO, Cp int32
	var acP, Cq, aRb, acQ, acR, aRc, acS, acT, aRd, acU, acV, aRe, acW, acX, acY, c6 int32
	var q4, acZ, Cr, bM, gk, eo, gl, ac0, aRf, ac1, ac2, ac3, aRg, ac4, ac5, az int32
	var Cs, gm, ac6, ac7, Ct, ac8, Cu, ac9, ada, Cv, aRh, adb, adc, add, ade, Cw int32
	var Cx, Cy, adf, adg, aRi, ep, Cz, CA, CB, CC, adh, adi, CD, aRj, adj, q5 int32
	var CE, kB, aRk, kC, kD, CF, adk, aRl, aRm, adl, adm, CG, CH, adn, CI, ado int32
	var adp, adq, adr, CJ, ads, adt, CK, adu, CL, CM, adv, aRn, aRo, aRp, adw, adx int32
	var aRq, aRr, ady, adz, CN, CO, adA, aRs, adB, adC, CP, CQ, adD, CR, adE, adF int32
	var adG, adH, CS, adI, adJ, CT, adK, CU, CV, adL, aRt, gn, gp, eq, aRu, adM int32
	var aRv, aRw, adN, adO, aRx, adP, adQ, adR, gq, adS, adT, adU, adV, q6, aRy, adW int32
	var q7, CW, CX, CY, CZ, C0, adX, C1, aRz, C2, C3, q8, aRA, aRB, aRC, aRD int32
	var adY, q9, C4, C5, C6, C7, C8, adZ, C9, aRE, Da, Db, ra, aRF, Dc, gr int32
	var aRG, Dd, ad0, aRH, ad1, bN, kE, aRI, gs, rb, aRJ, aRK, rc, De, Df, Dg int32
	var aRL, aRM, Dh, aRN, aRO, b4, kF, ad2, aRP, aRQ, aRR, ad3, kG, aRS, aRT, aRU int32
	var ad4, ad5, aRV, aRW, Di, aRX, aRY, aRZ, Dj, gt, aR0, Dk, ad6, aR1, ad7, bO int32
	var kH, aR2, gu, rd, aR3, aR4, re, Dl, Dm, Dn, aR5, aR6, Do, aR7, aR8, b5 int32
	var kI, ad8, aR9, aSa, aSb, ad9, kJ, aSc, aSd, aSe, aea, aeb, aSf, aSg, Dp, aSh int32
	var aSi, aSj, aec, aSk, aSl, rf, aSm, aSn, aed, rg, aSo, Dq, rh, Dr, ri, aSp int32
	var aee, aSq, kK, aef, Ds, aSr, aeg, aeh, aSs, Dt, aei, aSt, Du, Dv, aej, aek int32
	var rj, gv, ael, aSu, aem, aSv, kL, aen, Dw, aSw, aeo, aep, aSx, Dx, aeq, aSy int32
	var gw, aer, Dy, kM, aes, aSz, aet, aSA, kN, aeu, Dz, aSB, aev, aew, aSC, DA int32
	var aex, aSD, kO, rk, rl, aey, aez, aeA, aSE, aeB, rm, DB, DC, DD, DE, DF int32
	var aeC, DG, aSF, DH, DI, rn, aSG, er, aeD, aSH, aeE, aeF, aeG, DJ, ro, aSI int32
	var aeH, aeI, aeJ, aeK, aeL, aeM, DK, aSJ, aeN, kP, aeO, aeP, aeQ, aeR, DL, DM int32
	var DN, DO, aeS, aSK, aeT, aeU, DP, aeV, aeW, aeX, DQ, DR, aeY, aSL, DS, aeZ int32
	var ae0, kQ, rp, aSM, ae1, DT, gx, DU, ae2, DV, DW, DX, ae3, DY, aSN, es int32
	var DZ, aSO, rq, ae4, D0, D1, ae5, kR, D2, D3, D4, ae6, D5, aSP, et, D6 int32
	var aSQ, rr, ae7, D7, gy, aSR, D8, ae8, aSS, ae9, bP, kS, aST, gz, rs, aSU int32
	var aSV, rt, D9, Ea, Eb, aSW, aSX, Ec, aSY, aSZ, b6, kT, afa, aS0, aS1, aS2 int32
	var afb, kU, aS3, aS4, aS5, afc, afd, aS6, aS7, Ed, aS8, aS9, aTa, aTb, afe, aTc int32
	var aff, afg, aTd, aTe, afh, c7, c8, c9, da, db, dc, dd, de, Ee, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, Ef, aTf, aTg, aTh, afi, aTi, aTj, eu, ev int32
	var ew, ex, ey, ez, do, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var aTk, aTl, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8 int32
	var k9, la, gA, gB, lb, lc, gC, gD, gE, eL, gF, gG, gH, gI, gJ, gK int32
	var gL, ld, ru, aTm, le, rv, lf, lg, lh, li, Eg, lj, lk, Eh, ll, Ei int32
	var Ej, aTn, aTo, l, f, h, Ek, rw, rx, ry, rz, afj, aTp, aTq, afk, gM int32
	var aTr, lm, aTs, afl, aTt, afm, afn, afo, aTu, afp, afq, afr, afs, aTv, aft, aTw int32
	var aTx, aTy, a1, afu, El, Em, aTz, En, aTA, afv, aTB, aTC, aTD, aTE, aTF, ln int32
	var aTG, Eo, aTH, rA, aTI, aTJ, aTK, afw, afx, afy, afz, Ep, afA, Eq, aTL, aTM int32
	var afB, aTN, aTO, aTP, afC, eM, aTQ, aTR, lo, aTS, afD, aTT, afE, afF, afG, aTU int32
	var afH, afI, afJ, afK, afL, aTV, aTW, aTX, aTY, aTZ, lp, afM, aT0, aT1, afN, aT2 int32
	var lq, afO, aT3, afP, aT4, afQ, afR, aT5, lr, aT6, Er, aT7, aT8, gN, aT9, dp int32
	var afS, aUa, aUb, aUc, aUd, aUe, afT, ls, aUf, Es, aUg, rB, aUh, aUi, afU, C int32
	var aUj, afV, gO, rC, gP, aK, aUk, afW, rD, aUl, afX, rE, aUm, afY, rF, aUn int32
	var afZ, rG, aUo, af0, rH, lt, af1, gQ, af2, af3, rI, aUp, lu, aUq, aUr, aUs int32
	var aUt, aUu, aUv, af4, aUw, aUx, aUy, af5, Et, aUz, af6, af7, af8, Eu, aUA, aUB int32
	var af9, aga, rJ, aUC, Ev, aUD, aUE, aUF, agb, aUG, aUH, aUI, agc, Ew, aUJ, agd int32
	var age, agf, agg, aUK, agh, agi, agj, agk, agl, agm, Ex, aUL, aUM, aUN, agn, ago int32
	var agp, agq, agr, ags, rK, aUO, aUP, agt, Ey, agu, rL, I, aUQ, Ez, agv, agw int32
	var EA, lv, EB, aUR, J, agx, aUS, agy, agz, lw, EC, aUT, agA, agB, aUU, ED int32
	var aUV, agC, b7, EE, rM, agD, aUW, agE, agF, rN, aUX, agG, agH, agI, agJ, EF int32
	var EG, EH, EI, EJ, aUY, EK, rO, aUZ, EL, EM, aU0, agK, EN, agL, aU1, aU2 int32
	var aU3, aU4, agM, aU5, EO, aU6, aU7, aU8, EP, aU9, aVa, agN, aVb, aVc, aVd, agO int32
	var eN, aVe, aVf, lx, aVg, agP, aVh, agQ, agR, agS, aVi, agT, agU, agV, agW, agX int32
	var aVj, aVk, aVl, aVm, aVn, ly, agY, aVo, aVp, agZ, aVq, lz, ag0, aVr, ag1, aVs int32
	var ag2, ag3, aVt, lA, aVu, EQ, aVv, aVw, gR, aVx, dq, ag4, aVy, aVz, aVA, aVB int32
	var aVC, ag5, lB, aVD, ER, aVE, rP, aVF, aVG, ag6, ag7, ag8, ag9, aha, aVH, aVI int32
	var ahb, gS, aVJ, lC, aVK, ahc, aVL, ahd, ahe, ahf, aVM, ahg, ahh, ahi, ahj, ahk int32
	var ahl, aVN, aVO, aVP, a2, ahm, ES, ET, aVQ, EU, aVR, ahn, aVS, aVT, aVU, aVV int32
	var aVW, lD, aVX, EV, aVY, rQ, aVZ, aV0, aV1, aho, ahp, ahq, ahr, EW, aV2, aV3 int32
	var ahs, aV4, aV5, aV6, aht, eO, aV7, aV8, lE, aV9, ahu, aWa, ahv, ahw, ahx, aWb int32
	var ahy, ahz, ahA, ahB, ahC, aWc, aWd, aWe, aWf, aWg, lF, ahD, aWh, aWi, ahE, aWj int32
	var lG, ahF, aWk, ahG, aWl, ahH, ahI, aWm, lH, aWn, EX, aWo, aWp, gT, aWq, dr int32
	var ahJ, aWr, aWs, aWt, aWu, aWv, ahK, lI, aWw, EY, aWx, rR, aWy, aWz, ahL, ahM int32
	var lJ, lK, gU, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX int32
	var lY, ahN, EZ, aWA, aWB, ds, aWC, aWD, ahO, aWE, aWF, aWG, aWH, aWI, aWJ, aWK int32
	var aWL, aWM, aWN, aWO, aWP, aWQ, ahP, aWR, E0, ahQ, aWS, aWT, ahR, aWU, ahS, ahT int32
	var ahU, aWV, aWW, ahV, ahW, ahX, rS, ahY, ahZ, eP, gV, rT, aWX, aWY, ah0, aWZ int32
	var aW0, ah1, ah2, aW1, ah3, aW2, ah4, ah5, E1, ah6, ah7, E2, rU, ah8, ah9, rV int32
	var aia, aib, eQ, rW, gW, aW3, aW4, aic, aW5, aW6, aid, aie, aW7, aif, aW8, aig int32
	var aih, aii, gX, gY, lZ, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, E3, aW9, aXa, aXb, rX, aXc, k, E4, e, E5, E6, E7, E8 int32
	var d, E9, Fa, Fb, Fc, eR, Fd, eS, eT, aij, aXd, aXe, aik, hd, aXf, l3 int32
	var aXg, ail, aXh, aim, ain, aio, aXi, aip, aiq, air, ais, ait, aiu, aXj, aXk, aXl int32
	var a3, aiv, Fe, Ff, aXm, Fg, aXn, aiw, aXo, aXp, aXq, aXr, aXs, l4, aXt, Fh int32
	var aXu, rY, aXv, aXw, aXx, aix, aiy, aiz, aiA, Fi, aXy, aXz, aiB, aXA, aXB, aXC int32
	var aiC, eU, aXD, aXE, l5, aXF, aiD, aXG, aiE, aiF, aiG, aXH, aiH, aiI, aiJ, aiK int32
	var aiL, aXI, aXJ, aXK, aXL, aXM, l6, aiM, aXN, aXO, aiN, aXP, l7, aiO, aXQ, aiP int32
	var aXR, aiQ, aiR, aXS, l8, aXT, Fj, aXU, aXV, he, aXW, dt, aiS, aXX, aXY, aXZ int32
	var aX0, aX1, aiT, l9, aX2, Fk, aX3, rZ, aX4, aX5, aiU, aiV, r0, aiW, Fl, aX6 int32
	var aX7, aX8, aX9, aYa, a4, aiX, r1, aYb, b8, aYc, aYd, aYe, p, Fm, aiY, aYf int32
	var aYg, aiZ, ai0, aYh, aYi, aYj, aYk, aYl, ai1, ai2, aYm, aYn, ai3, aYo, aYp, ai4 int32
	var aYq, Fn, aYr, ai5, aYs, ai6, aYt, aYu, aYv, aYw, aYx, r2, aYy, aYz, aYA, aYB int32
	var Fo, aYC, aYD, aYE, aYF, ai7, r3, ai8, aYG, aYH, aYI, aYJ, ai9, aYK, Fp, aYL int32
	var aja, aYM, ajb, aYN, aYO, aYP, ajc, ajd, aYQ, aYR, aje, aYS, ajf, r4, aYT, ajg int32
	var ajh, aYU, aYV, aji, hf, aYW, ma, aYX, ajj, aYY, ajk, ajl, ajm, aYZ, ajn, ajo int32
	var ajp, ajq, aY0, ajr, aY1, aY2, aY3, a5, ajs, Fq, Fr, aY4, Fs, aY5, ajt, aY6 int32
	var aY7, aY8, aY9, aZa, mb, aZb, Ft, aZc, r5, aZd, aZe, aZf, aju, ajv, ajw, Fu int32
	var aZg, aZh, ajx, aZi, aZj, aZk, ajy, eV, aZl, aZm, mc, aZn, ajz, aZo, ajA, ajB int32
	var ajC, aZp, ajD, ajE, ajF, ajG, ajH, aZq, aZr, aZs, aZt, aZu, md, ajI, aZv, aZw int32
	var ajJ, aZx, me, ajK, aZy, ajL, aZz, ajM, ajN, aZA, mf, aZB, Fv, aZC, aZD, hg int32
	var aZE, du, ajO, aZF, aZG, aZH, aZI, aZJ, ajP, mg, aZK, Fw, aZL, r6, aZM, aZN int32
	var ajQ, ajR, aZO, aZP, aZQ, ajS, mh, ajT, ajU, Fx, hh, aZR, aZS, aZT, aZU, aZV int32
	var aZW, aZX, aZY, aZZ, ajV, Fy, aZ0, aZ1, ajW, ajX, Fz, hi, aZ2, aZ3, aZ4, aZ5 int32
	var aZ6, aZ7, aZ8, aZ9, a0a, ajY, ajZ, a0b, a0c, aj0, hj, a0d, mi, a0e, aj1, a0f int32
	var aj2, aj3, aj4, a0g, aj5, aj6, aj7, aj8, a0h, aj9, a0i, a0j, a0k, a6, aka, FA int32
	var FB, a0l, FC, a0m, akb, a0n, a0o, a0p, a0q, a0r, mj, a0s, FD, a0t, r7, a0u int32
	var a0v, a0w, akc, akd, ake, a0x, akf, a0y, r8, akg, a0z, R, a0A, a0B, eW, mk int32
	var FE, a0C, a0D, akh, a0E, a0F, a0G, aki, akj, a0H, akk, a0I, a0J, a0K, a0L, a0M int32
	var a0N, akl, a0O, a0P, akm, a0Q, akn, a0R, a0S, ako, a0T, a0U, a0V, a0W, FF, FG int32
	var a0X, a0Y, a0Z, a00, a01, FH, FI, a02, a03, a04, a05, a06, FJ, FK, a07, a08 int32
	var a09, a1a, a1b, FL, FM, a1c, a1d, a1e, a1f, a1g, FN, FO, a1h, a1i, a1j, a1k int32
	var a1l, FP, FQ, a1m, a1n, a1o, a1p, a1q, FR, FS, a1r, a1s, a1t, a1u, a1v, FT int32
	var a1w, a1x, akp, S, a1y, a1z, eX, ml, FU, a1A, a1B, akq, a1C, a1D, a1E, akr int32
	var aks, a1F, akt, a1G, a1H, a1I, a1J, a1K, a1L, aku, a1M, a1N, akv, a1O, akw, a1P int32
	var a1Q, a1R, FV, a1S, a1T, T, a1U, a1V, eY, mm, FW, a1W, a1X, akx, a1Y, a1Z int32
	var a10, aky, akz, a11, akA, a12, a13, a14, a15, a16, a17, akB, a18, a19, akC, a2a int32
	var akD, a2b, a2c, a2d, FX, a2e, a2f, U, a2g, a2h, eZ, mn, FY, a2i, a2j, akE int32
	var a2k, a2l, a2m, akF, akG, a2n, akH, a2o, a2p, a2q, a2r, a2s, a2t, akI, a2u, a2v int32
	var akJ, a2w, akK, a2x, a2y, a2z, FZ, a2A, a2B, V, a2C, a2D, e0, mo, F0, a2E int32
	var a2F, akL, a2G, a2H, a2I, akM, akN, a2J, akO, a2K, a2L, a2M, a2N, a2O, a2P, akP int32
	var a2Q, a2R, akQ, a2S, akR, a2T, a2U, a2V, F1, a2W, a2X, W, a2Y, a2Z, e1, mp int32
	var F2, a20, a21, akS, a22, a23, a24, akT, akU, a25, akV, a26, a27, a28, a29, a3a int32
	var a3b, akW, a3c, a3d, akX, a3e, akY, a3f, a3g, a3h, F3, a3i, a3j, X, a3k, a3l int32
	var e2, mq, F4, a3m, a3n, akZ, a3o, a3p, a3q, ak0, ak1, a3r, ak2, a3s, a3t, a3u int32
	var a3v, a3w, a3x, ak3, a3y, a3z, ak4, a3A, ak5, a3B, a3C, a3D, F5, a3E, a3F, ak6 int32
	var a3G, a3H, ak7, hk, a3I, mr, a3J, ak8, a3K, ak9, ala, alb, a3L, alc, ald, ale int32
	var alf, a3M, alg, a3N, a3O, a3P, a7, alh, F6, F7, a3Q, F8, a3R, ali, a3S, a3T int32
	var a3U, a3V, a3W, ms, a3X, F9, a3Y, r9, a3Z, a30, a31, alj, alk, all, b9, Ga int32
	var sa, alm, a32, aln, alo, sb, a33, alp, alq, alr, als, Gb, Gc, Gd, Ge, Gf int32
	var a34, Gg, sc, a35, Gh, Gi, a36, alt, Gj, alu, a37, a38, a39, a4a, alv, a4b int32
	var alw, Gk, a4c, a4d, alx, a4e, a4f, a4g, aly, e3, a4h, a4i, mt, a4j, alz, a4k int32
	var alA, alB, alC, a4l, alD, alE, alF, alG, alH, a4m, a4n, a4o, a4p, a4q, mu, alI int32
	var a4r, a4s, alJ, a4t, mv, alK, a4u, alL, a4v, alM, alN, a4w, mw, a4x, Gl, a4y int32
	var a4z, hl, a4A, dv, alO, a4B, a4C, a4D, a4E, a4F, alP, mx, a4G, Gm, a4H, sd int32
	var a4I, a4J, alQ, Gn, a4K, o, a4L, alR, alS, my, a4M, a4N, Go, alT, alU, Gp int32
	var a4O, a4P, mz, alV, a4Q, alW, Gq, alX, a4R, alY, se, alZ, al0, a4S, a4T, a4U int32
	var a4V, al, mA, j, al1, a4W, al2, a4X, a4Y, Gr, al3, al4, al5, Gs, al6, al7 int32
	var al8, al9, a4Z, ama, a40, a41, amb, sf, Gt, Gu, a42, Gv, Gw, amc, amd, ame int32
	var amf, amg, amh, mB, sg, Gx, hm, Y, ad, a43, ami, a44, a45, Gy, amj, a46 int32
	var amk, a47, Gz, aml, a48, a49, GA, amm, a5a, a5b, GB, amn, a5c, a5d, GC, amo int32
	var a5e, a5f, GD, amp, a5g, a5h, GE, amq, a5i, a5j, GF, amr, a5k, a5l, GG, ams int32
	var a5m, a5n, GH, amt, a5o, a5p, GI, amu, a5q, a5r, GJ, amv, a5s, a5t, GK, amw int32
	var a5u, a5v, GL, amx, a5w, a5x, GM, amy, a5y, amz, amA, Z, amB, a5z, amC, amD int32
	var amE, GN, amF, a5A, amG, amH, amI, GO, amJ, a5B, amK, amL, GP, amM, a5C, amN int32
	var amO, GQ, amP, a5D, amQ, amR, GR, amS, a5E, amT, amU, GS, amV, a5F, amW, amX int32
	var GT, amY, a5G, amZ, am0, GU, am1, a5H, am2, am3, GV, am4, a5I, am5, am6, GW int32
	var am7, a5J, am8, am9, GX, ana, a5K, anb, anc, GY, and, a5L, ane, anf, GZ, ang int32
	var a5M, anh, ani, G2, anj, a5N, ank, anl, G3, anm, a5O, ann, ano, a5P, a5Q, anp int32
	var anq, sh, G4, mC, G5, a5R, G6, G7, G8, a5S, si, a5T, sj, G9, mD, aa int32
	var ae, a5U, anr, a5V, a5W, Ha, ans, a5X, ant, a5Y, Hb, anu, a5Z, a50, Hc, anv int32
	var a51, a52, Hd, anw, a53, a54, He, anx, a55, a56, Hf, anz, a57, a58, Hg, anA int32
	var a59, a6a, Hh, anB, a6b, a6c, Hi, anC, a6d, a6e, Hj, anD, a6f, a6g, Hk, anE int32
	var a6h, a6i, Hl, anF, a6j, a6k, Hm, anG, a6l, a6m, Hn, anH, a6n, a6o, Ho, anI int32
	var a6p, a6q, a6r, anJ, anK, sk, Hp, mE, Hq, a6s, Hr, anL, anM, anN, mF, mG int32
	var a6t, sl, a6u, anO, a6v, sm, a6w, anP, a6x, sn, a6y, aA, aB, a6z, so, a6A int32
	var aC, aD, a6B, sp, a6C, as, at, a6D, sq, a6E, a6F, anQ, anR, mH, a6G, a6H int32
	var Hs, anS, anT, Ht, a6I, a6J, hn, Hu, anU, a6K, Hv, mI, Hw, a6L, a6M, anV int32
	var anW, anX, anY, Hx, anZ, bQ, e4, a6N, sr, Hy, ss, a6O, mJ, mK, a6P, mL int32
	var st, su, mM, an0, Hz, a6Q, an1, an2, HA, an3, an4, sv, sw, HB, an5, an6 int32
	var an7, a6R, a6S, a6T, an8, an9, aoa, aob, aoc, a6U, aod, a6V, a6W, aoe, HC, mN int32
	var sx, a6X, a6Y, sy, a6Z, a60, aof, aog, a61, HD, a62, a63, a64, sz, aoh, aoi int32
	var a65, a66, a67, aoj, aok, mO, a68, a69, aol, HE, aom, HF, a7a, a7b, ho, HG int32
	var a7c, a7d, HH, mP, aon, a7e, a7f, aoo, HI, HJ, a7g, a7h, a7i, aop, aoq, HK int32
	var a7j, HL, HM, aor, aos, aot, aou, aov, sA, sB, HN, e5, aow, aox, hp, aoy int32
	var aoz, aoA, dw, aoB, af, ag, aoC, aoD, aoE, aoF, aoG, aoH, aoI, aoJ, aoK, aoL int32
	var aoM, aoN, aoO, aoP, aoQ, a7k, mQ, aoR, aoS, HO, aoT, sC, aoU, sD, HP, aoV int32
	var aoW, HQ, a7l, aoX, aoY, aoZ, ao0, HR, sE, HS, a7m, ao1, ao2, ao3, ao4, ao5 int32
	var HT, ao6, ao7, sF, HU, mR, HV, a7n, ao8, a7o, ao9, a7p, sG, a7q, apa, apb int32
	var a7r, a7s, apc, apd, a7t, mS, ape, apf, HW, apg, sH, aph, sI, HX, api, apj int32
	var HY, a7u, apk, apl, apm, apn, HZ, sJ, H0, a7v, apo, app, apq, apr, aps, H1 int32
	var apt, sK, H2, mT, apu, a7w, sL, a7x, a7y, apv, a7z, sM, a7A, a7B, apw, apx int32
	var a7C, a7D, apy, apz, sN, H3, H4, mU, a7E, H5, a7F, sO, a7G, a7H, sP, a7I int32
	var apA, sQ, a7J, apB, a7K, a7L, apC, w, apD, a7M, a8, a7N, a7O, apE, H6, apF int32
	var H7, a7P, H8, H9, apG, apH, apI, apJ, apK, apL, sR, sS, Ia, mV, ac, a7Q int32
	var ah, a7R, a7S, a7T, Ib, apM, a7U, apN, a7V, a7W, Ic, apO, a7X, a7Y, a7Z, Id int32
	var apP, a70, a71, a72, Ie, apQ, a73, a74, a75, If, apR, a76, a77, a78, Ig, apS int32
	var a79, a8a, a8b, Ih, apT, a8c, a8d, a8e, Ii, apU, a8f, a8g, a8h, Ij, apV, a8i int32
	var a8j, a8k, Ik, apW, a8l, a8m, a8n, Il, apX, a8o, a8p, a8q, Im, apY, a8r, a8s int32
	var a8t, In, apZ, a8u, a8v, a8w, Io, ap0, a8x, a8y, a8z, Ip, ap1, a8A, a8B, a8C int32
	var a8D, a8E, ap2, ap3, sT, Iq, mW, Ir, a8F, Is, a8G, sU, a8H, am, an, a8I int32
	var sV, a8J, a8K, sW, a8L, ap4, ap5, sX, a8M, a8N, K, hq, a8O, ap6, It, Iu int32
	var sY, a8P, hr, Iv, a8Q, sZ, mX, Iw, mY, s0, a8R, a8S, a8T, a8U, a8V, a8W int32
	var a8X, a8Y, ap7, a8Z, a80, ap8, s1, ap9, s2, mZ, aqa, a81, aqb, aqc, aqd, a82 int32
	var aqe, aqf, aqg, a83, Ix, a84, a85, a86, a87, aqh, aqi, a88, Iy, a89, a9a, a9b int32
	var a9c, au, hs, a9d, aE, ht, hu, a9e, aqj, Iz, IA, aqk, a9f, m0, aql, a9g int32
	var a9h, aqm, a9i, aqn, a9j, a9k, a9l, a9m, aqo, L, e6, a9n, aqp, IB, m1, s3 int32
	var a9o, hv, IC, a9p, ID, s4, a9q, m2, hw, s5, IE, aqq, a9r, a9s, a9t, a9u int32
	var a9v, a9w, a9x, aqr, a9y, a9z, aqs, a9A, a9B, a9C, IF, IG, m3, aqt, hx, m4 int32
	var aqu, a9D, aqv, a9E, a9F, aqw, hy, a9G, m5, a9H, aqx, a9I, aqy, aqz, aqA, a9J int32
	var aqB, aqC, aqD, aqE, a9K, aqF, a9L, a9M, a9N, a9, aqG, IH, II, a9O, IJ, a9P int32
	var aqH, a9Q, a9R, a9S, a9T, a9U, m6, a9V, IK, a9W, s6, a9X, a9Y, a9Z, aqI, aqJ int32
	var aqK, ao, ca, m7, m8, aqL, bR, aqM, aqN, a90, aqO, aqP, a91, aqQ, dx, IL int32
	var aqR, a92, a93, a94, aqS, aqT, aqU, IM, IN, a95, a96, a97, s7, a98, a99, baa int32
	var bS, m9, IO, na, bab, IP, IQ, IR, aqV, aqW, aqX, aqY, aqZ, IS, nb, IT int32
	var aq0, s8, nc, s9, IU, IV, IW, aq1, aq2, IX, IY, aq3, aq4, IZ, I0, aq5 int32
	var aq6, I1, ta, bac, aq7, bad, aq8, tb, aq9, ara, arb, arc, bae, ard, are, I2 int32
	var baf, tc, bag, arf, bah, arg, bai, arh, baj, td, bak, I3, bal, ari, bam, I4 int32
	var ban, arj, bao, ark, bap, baq, arl, bar, bas, arm, bat, bau, bav, baw, I5, bax int32
	var bay, arn, baz, aro, baA, baB, arp, baC, baD, arq, baE, baF, baG, baH, I6, baI int32
	var baJ, arr, baK, ars, baL, te, baM int32
	var art, aru, arv, baN, I7, I8, I9, Ja, baO, baP, bT, bU, arw, baQ, e7, e8 int64
	var arx, baR, baS, baT, Jb, Jc, baU, baV, tf, tg, baW, nd, dy, dz, th, ti int64
	var ne, nf, baX, baY, ary, Jd, tj, baZ, Je, arz, tk, arA, arB, Jf, ba0, ba1 int64
	var ba2, ba3, ba4, ba5, Jg, arC, tl, ba6, ba7, arD, Jh, tm, ba8, Ji, arE, tn int64
	var arF, arG, Jj, ba9, bba, bbb, bbc, bbd, bbe, Jk, arH, to, bbf, bbg, arI, Jl int64
	var tp, bbh, Jm, arJ, tq, arK, arL, Jn, bbi, bbj, arM, bbk, arN, bbl, bbm, arO int64
	var tr, arP, arQ, arR, bbn, bbo, bbp, bbq, Jo, arS, ts, bbr, bbs, arT, Jp, tt int64
	var bbt, Jq, arU, tu, arV, arW, Jr, bbu, bbv, arX, bbw, arY, bbx, bby, arZ, tv int64
	var ar0, ar1, ar2, bbz, bbA, bbB, bbC, Js, ar3, tw, bbD, bbE, ar4, Jt, tx, bbF int64
	var Ju, ar5, ty, ar6, ar7, Jv, bbG, bbH, bbI, bbJ, bbK, bbL, Jw, ar8, tz, bbM int64
	var bbN, ar9, Jx, tA, bbO, Jy, asa, tB, asb, asc, Jz, bbP, bbQ, bbR, bbS, bbT int64
	var bbU, JA, asd, tC, bbV, bbW, ase, JB, tD, bbX, JC, asf, tE, asg, ash, JD int64
	var bbY, bbZ, asi, bb0, asj, bb1, bb2, ask, tF, asl, asm, asn, bb3, bb4, bb5, bb6 int64
	var JE, aso, tG, bb7, bb8, asp, JF, tH, bb9, JG, asq, tI, asr, ass, JH, bca int64
	var bcb, ast, bcc, asu, bcd, bce, asv, tJ, asw, asx, asy, bcf, bcg, bch, bci, JI int64
	var asz, tK, asA, bcj, asB, asC, asD, bck, JJ, bcl, bcm, asE, JK, tL, bcn, JL int64
	var asF, tM, asG, asH, JM, bco, bcp, bcq, bcr, bcs, bct, JN, asI, tN, bcu, bcv int64
	var asJ, JO, tO, bcw, JP, asK, tP, asL, asM, JQ, bcx, bcy, bcz, bcA, bcB, bcC int64
	var JR, asN, tQ, bcD, bcE, asO, JS, tR, bcF, JT, asP, tS, asQ, asR, JU, bcG int64
	var bcH, asS, bcI, asT, bcJ, bcK, asU, tT, asV, asW, asX, bcL, bcM, bcN, bcO, JV int64
	var asY, tU, bcP, bcQ, asZ, JW, tV, bcR, JX, as0, tW, as1, as2, JY, bcS, bcT int64
	var bcU, bcV, bcW, bcX, JZ, as3, tX, bcY, bcZ, as4, J0, tY, bc0, J1, as5, tZ int64
	var as6, as7, J2, bc1, bc2, as8, bc3, as9, bc4, bc5, ata, t0, atb, atc, atd, bc6 int64
	var bc7, bc8, bc9, J3, ate, t1, bda, bdb, atf, J4, t2, bdc, J5, atg, t3, ath int64
	var ati, J6, bdd, bde, atj, bdf, atk, bdg, bdh, atl, t4, atm, atn, ato, bdi, bdj int64
	var bdk, bdl, J7, atp, t5, bdm, bdn, atq, J8, t6, bdo, J9, atr, t7, ats, att int64
	var Ka, bdp, bdq, bdr, bds, bdt, bdu, Kb, atu, t8, t9, ua, dA, dB, bdv, atv int64
	var ub, uc, ud, bdw, aL, atw, bdx, bdy, bdz, Kc, Kd, bdA, bdB, ue, uf, bdC int64
	var ug, atx, aty, bdD, atz, bdE, hz, atA, bdF, e9, fa, ng, uh, atB, ui, bdG int64
	var Ke, Kf, uj, bdH, nh, Kg, uk, atC, atD, atE, dC, dD, fb, fc, ni, nj int64
	var hA, hB, nk, nl, ul, um, bdI, bdJ, atF, Kh, un, bdK, Ki, atG, uo, atH int64
	var atI, Kj, bdL, bdM, atJ, bdN, atK, bdO, bdP, atL, up, atM, atN, atO, bdQ, bdR int64
	var bdS, bdT, Kk, atP, uq, bdU, bdV, atQ, Kl, ur, bdW, Km, atR, us, atS, atT int64
	var Kn, bdX, bdY, bdZ, bd0, bd1, bd2, Ko, atU, ut, aM, hC, atV, bd3, bd4, bd5 int64
	var atW, Kp, uu, bd6, Kq, atX, uv, atY, atZ, Kr, bd7, bd8, bd9, bea, beb, bec int64
	var Ks, at0, uw, bed, bee, at1, Kt, ux, bef, Ku, at2, uy, at3, at4, Kv, beg int64
	var beh, at5, bei, at6, bej, bek, at7, uz, at8, at9, aua, bel, bem, ben, beo, Kw int64
	var aub, uA, bep, beq, auc, Kx, uB, ber, Ky, aud, uC, aue, auf, Kz, bes, bet int64
	var beu, bev, bew, bex, KA, aug, uD, nm, nn, bey, bez, hD, hE, KB, KC, beA int64
	var beB, auh, KD, uE, beC, KE, aui, uF, auj, auk, KF, beD, beE, aul, beF, aum int64
	var beG, beH, aun, uG, auo, aup, auq, beI, beJ, beK, beL, KG, aur, uH, beM, beN int64
	var aus, KH, uI, beO, KI, aut, uJ, auu, auv, KJ, beP, beQ, beR, beS, beT, beU int64
	var KK, auw, uK, beV, beW, aux, KL, uL, beX, KM, auy, uM, auz, auA, KN, beY int64
	var beZ, auB, be0, auC, be1, be2, auD, uN, auE, auF, auG, be3, be4, be5, be6, KO int64
	var auH, uO, be7, be8, auI, KP, uP, be9, KQ, auJ, uQ, auK, auL, KR, bfa, bfb int64
	var bfc, bfd, bfe, bff, KS, auM, uR, bfg, bfh, auN, KT, uS, bfi, KU, auO, uT int64
	var auP, auQ, KV, bfj, bfk, auR, bfl, auS, bfm, bfn, auT, uU, auU, auV, auW, bfo int64
	var bfp, bfq, bfr, KW, auX, uV, uW, uX, uY, uZ, u0, u1, u2, bfs, bft, auY int64
	var KX, u3, bfu, KY, auZ, u4, au0, au1, KZ, bfv, bfw, au2, bfx, au3, bfy, bfz int64
	var au4, u5, au5, au6, au7, bfA, bfB, bfC, bfD, K0, au8, u6, bfE, bfF, au9, K1 int64
	var u7, bfG, K2, ava, u8, avb, avc, K3, bfH, bfI, bfJ, bfK, bfL, bfM, K4, avd int64
	var u9, ave, bfN, bfO, bfP, bfQ, bfR, bfS, bfT, bfU, avf, bfV, bfW, bfX, bfY, avg int64
	var K5, va, bfZ, K6, avh, vb, avi, avj, K7, bf0, bf1, avk, bf2, avl, bf3, bf4 int64
	var avm, vc, avn, avo, avp, bf5, bf6, bf7, bf8, K8, avq, vd, avr, avs, ve, bf9 int64
	var bga, avt, avu, avv, bgb, bgc, avw, bgd, bge, avx, avy, avz, vf, avA, avB, avC int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = avK, avT, av0, axe, axB, axI, axK, axN, axR, axS, axV, ax8, ayf, ayh, ayO, ayU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ay8, azG, azR, az2, aAT, aAU, aDu, aDN, aDP, aDQ, aDR, aDS, aDT, aDU, aDV, aEg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aEi, aEB, aEV, aEZ, aFi, aFu, aFw, aFP, aFV, aFW, aF4, aGm, aGq, aGC, aGU, aGY
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aHa, aHB, aHF, aHM, aHN, aHR, aH0, aH8, aH9, aId, aIm, aIu, aIM, aIQ, aI2, aJk
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aJo, aJA, aJE, aJL, aJM, aJQ, aJZ, aJ7, aJ8, aKc, aKs, aKM, aK2, aK3, aLq, aLy
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aMf, aMC, aMK, aM2, aM6, aNs, aNK, aNO, aN6, aOd, aOe, aOi, aOv, aON, aOR, aPd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aPl, aPm, aPq, aPJ, aPR, aPS, aPW, aP5, aQd, aQv, aQz, aQW, aQ1, aQ9, aRz, aRE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aRI, aR2, aSF, aSN, aSP, aST, aTs, aTA, aTB, aTF, aTS, aUa, aUe, aUZ, aVg, aVy
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aVC, aVK, aVR, aVS, aVW, aV9, aWr, aWv, aXg, aXn, aXo, aXs, aXF, aXX, aX1, aYt
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aYA, aYN, aYX, aY5, aY6, aZa, aZn, aZF, aZJ, aZW, aZZ, aZ7, a0a, a0e, a0m, a0n
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a0r, a0N, a1L, a17, a2t, a2P, a3b, a3x, a3J, a3R, a3S, a3W, a35, a4j, a4B, a4F
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a4L, a4T, a6F, a64, a66, a67, a7L, a7T, a7W, a7Z, a72, a75, a78, a8b, a8e, a8h
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a8k, a8n, a8q, a8t, a8w, a8z, a8C, a86, a9b, a9H, a9P, a9Q, a9U, a94, bax, baz
	_, _ = baI, baK
	K9 = 0
	avD = m.G0
	ap = avD - 1680
	m.G0 = ap
	vg = *(*int32)(unsafe.Add(a, uint32(l0)+3536))
	La = 8
	vh = ap + La
	avE = m.G0
	no = avE - 16
	m.G0 = no
	avF = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	Lb = Fn918(m, avF, 1, no+La)
	a = m.M
	b = m.StepsLeft
	if Lb != 0 {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(vh)+12)) = 0
	art = *(*int64)(unsafe.Add(a, uint32(no)+8))
	aru = 1000000000
	arv = base.I64_div_u_s(art, aru)
	*(*int64)(unsafe.Add(a, uint32(vh))) = arv
	baN = art - arv*aru
	*(*uint32)(unsafe.Add(a, uint32(vh)+8)) = uint32(baN)
fX:
	m.G0 = no + 16
	I7 = int64(*(*int32)(unsafe.Add(a, uint32(ap)+16)))
	I8 = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	Lc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2837)) = uint8(Lc)
	Ld = *(*int32)(unsafe.Add(a, uint32(l0)+3552))
	if Ld == Lc {
		hF = K9
		goto cD
	}
	q = Ld
	Le = K9
fY:
	t++
	if t&1023 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 4
	Lf = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q)+8)), uint32(Lf))
	vi = Lf
fZ:
	t++
	if t&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	np = *(*int32)(unsafe.Add(a, uint32(q+392+vi<<2)))
	avH = int32(*(*uint16)(unsafe.Add(a, uint32(np))))
	if avH == 0 {
		goto cE
	}
	vj = *(*int32)(unsafe.Add(a, uint32(np)))
	if vj&65535 == 0 {
		goto cE
	}
	avI = int32(*(*uint8)(unsafe.Add(a, uint32(np)+4)))
	avJ = int32(*(*uint8)(unsafe.Add(a, uint32(avI)+uint32(_consts[1]))))
	vk = vj
	vl = vj
f0:
	t++
	if t&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Lg = vk & 65535
	nq = Lg + np
	Lh = nq&-1048576 | 64
	Li = 256
	Lj = Lh + int32(uint32(nq)>>6)&16380 - Li
	avK = 0
	avL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Lj)))))
	Lk = -2
	Ll = 3
	Lm = int32(uint32(nq) >> (uint(Ll) % 32))
	avM = avL & base.I32_rotl(Lk, Lm)
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Lj))), uint32(avM))
	Ln = Lm&131071 + 1
	Lo = Lh + int32(uint32(Ln)>>(uint(Ll)%32))&32764 - Li
	avN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Lo)))))
	avO = avN & base.I32_rotl(Lk, Ln)
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Lo))), uint32(avO))
	if int32(uint32(vl)>>16) == Lg {
		goto f1
	}
	Lq = vl
	vm = vk + avJ
f2:
	if vm&65535 != 0 {
		vk = vm
		vl = Lq
		goto f0
	}
cE:
	Lr = vi + 1
	if Lr != 45 {
		vi = Lr
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(q)+1296)) = l0 + 4496
	s = 25953020
	*(*int32)(unsafe.Add(a, uint32(q)+568)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+560)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+556)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+552)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+548)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+544)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+540)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+536)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+532)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+528)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+524)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+520)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+516)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+512)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+508)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+504)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+500)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+496)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+492)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+488)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+484)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+480)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+476)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+472)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+468)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+464)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+460)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+456)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+452)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+448)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+444)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+440)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+436)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+432)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+428)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+424)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+420)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+416)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+412)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+408)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+404)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+400)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+396)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+392)) = s
	avP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	vn = base.B2i32(avP == 1) | Le
	vo = *(*int32)(unsafe.Add(a, uint32(q)+192))
	if vo == 0 {
		hF = vn
		goto cD
	}
	avQ = *(*int32)(unsafe.Add(a, uint32(q)+196))
	avR = *(*int32)(unsafe.Add(a, uint32(vo)+196))
	if avQ == avR {
		q = vo
		Le = vn
		goto fY
	}
	hF = vn
cD:
	avS = m.G1
	nr = avS + 160
	hG = *(*int32)(unsafe.Add(a, uint32(nr)))
	vp = *(*int32)(unsafe.Add(a, uint32(hG)+16))
	*(*int32)(unsafe.Add(a, uint32(hG)+16)) = 4
	Ls = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+3616)) = uint8(Ls)
	avT = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(Ls)))
	ns = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Lt = ns << 2
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ns == 0 {
		hI = hH
		vr = ns
		goto cF
	}
	avU = *(*int32)(unsafe.Add(a, uint32(hH)))
	avV = *(*int32)(unsafe.Add(a, uint32(avU)+12))
	if avV != 0 {
		hI = hH
		vr = ns
		goto cF
	}
	Lu = hH
	nt = Lt - 4
f3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nt == 0 {
		hJ = nt
		goto aA
	}
	Lv = 4
	Lw = nt - Lv
	vq = Lu + Lv
	avW = *(*int32)(unsafe.Add(a, uint32(vq)))
	avX = *(*int32)(unsafe.Add(a, uint32(avW)+12))
	if avX == 0 {
		Lu = vq
		nt = Lw
		goto f3
	}
	hI = vq
	vr = Lw
cF:
	Lx = hH + Lt
	if hI == Lx {
		hJ = vr
		goto aA
	}
	Ly = *(*int32)(unsafe.Add(a, uint32(hI)))
	avY = *(*int32)(unsafe.Add(a, uint32(Ly)+12))
	Lz = hI
	LA = avY
	vs = Ly
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if int32(1)<<(uint(LA)%32)&12 != 0 {
		goto f5
	}
f6:
	nu = Lz + 4
	LB = vs
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nu == Lx {
		hJ = LB
		goto aA
	}
	vt = *(*int32)(unsafe.Add(a, uint32(nu)))
	LC = nu + 4
	LD = *(*int32)(unsafe.Add(a, uint32(vt)+12))
	if LD == 0 {
		nu = LC
		LB = vt
		goto f7
	}
	Lz = LC - 4
	LA = LD
	vs = vt
	goto f4
fW:
	avG = m.G1
	*(*int32)(unsafe.Add(a, uint32(avG+40))) = Lb
	goto fX
f1:
	Lp = *(*int32)(unsafe.Add(a, uint32(nq)))
	Lq = Lp
	vm = Lp
	goto f2
aA:
	av0 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
	*(*int64)(unsafe.Add(a, uint32(ap)+1136)) = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+1132)) = -1
	LE = 0
	*(*uint8)(unsafe.Add(a, uint32(ap)+1144)) = uint8(LE)
	av1 = 259
	*(*uint16)(unsafe.Add(a, uint32(ap)+1149)) = uint16(av1)
	av2 = 4
	*(*uint8)(unsafe.Add(a, uint32(ap)+1148)) = uint8(av2)
	*(*int32)(unsafe.Add(a, uint32(ap)+1124)) = 25400140
	LF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ap)+1128)) = LF
	nv = LF + 5328
	m.StepsLeft = b - 1
	LG = Fn1044(m, nv)
	a = m.M
	b = m.StepsLeft
	if LG == LE {
		goto f8
	}
	I3 = LG
cG:
	bal = m.G1
	*(*int32)(unsafe.Add(a, uint32(bal+40))) = I3
f9:
	ark = 8530256
	bap = m.G1
	baq = *(*int32)(unsafe.Add(a, uint32(bap+40)))
	m.StepsLeft = b - 1
	arl = Fn927(m, baq)
	a = m.M
	b = m.StepsLeft
	bar = *(*int32)(unsafe.Add(a, _consts[2]))
	if bar < 0 {
		goto ga
	}
	m.StepsLeft = b - 1
	bas = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	arm = bas
gb:
	bat = *(*int32)(unsafe.Add(a, _consts[3]))
	bau = *(*int32)(unsafe.Add(a, _consts[4]))
	bav = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if bav == 0 {
		goto gc
	}
	m.StepsLeft = b - 1
	baw = Fn1018(m, ark)
	a = m.M
	b = m.StepsLeft
	I5 = 25925896
	m.StepsLeft = b - 1
	bax = Fn985(m, ark, baw, 1, I5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, I5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, I5)
	a = m.M
	b = m.StepsLeft
gc:
	m.StepsLeft = b - 1
	bay = Fn1018(m, arl)
	a = m.M
	b = m.StepsLeft
	arn = 25925896
	m.StepsLeft = b - 1
	baz = Fn985(m, arl, bay, 1, arn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, arn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = bau
	*(*int32)(unsafe.Add(a, _consts[3])) = bat
	if base.B2i32(arm == 0) == 0 {
		goto gd
	}
ge:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
f5:
	avZ = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(vs)+8)), uint32(avZ))
	goto f6
u:
	ars = 0
	baL = m.G0
	te = baL - 16
	m.G0 = te
	*(*int32)(unsafe.Add(a, uint32(te)+4)) = ars
	*(*int32)(unsafe.Add(a, uint32(te))) = ars
	m.StepsLeft = b - 1
	baM = Fn10873(m, 8584077, te)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = baM
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	aro = 8530192
	baA = m.G1
	baB = *(*int32)(unsafe.Add(a, uint32(baA+40)))
	m.StepsLeft = b - 1
	arp = Fn927(m, baB)
	a = m.M
	b = m.StepsLeft
	baC = *(*int32)(unsafe.Add(a, _consts[2]))
	if baC < 0 {
		goto gf
	}
	m.StepsLeft = b - 1
	baD = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	arq = baD
gg:
	baE = *(*int32)(unsafe.Add(a, _consts[3]))
	baF = *(*int32)(unsafe.Add(a, _consts[4]))
	baG = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if baG == 0 {
		goto gh
	}
	m.StepsLeft = b - 1
	baH = Fn1018(m, aro)
	a = m.M
	b = m.StepsLeft
	I6 = 25925896
	m.StepsLeft = b - 1
	baI = Fn985(m, aro, baH, 1, I6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, I6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, I6)
	a = m.M
	b = m.StepsLeft
gh:
	m.StepsLeft = b - 1
	baJ = Fn1018(m, arp)
	a = m.M
	b = m.StepsLeft
	arr = 25925896
	m.StepsLeft = b - 1
	baK = Fn985(m, arp, baJ, 1, arr)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, arr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = baF
	*(*int32)(unsafe.Add(a, _consts[3])) = baE
	if base.B2i32(arq == 0) == 0 {
		goto gi
	}
gj:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	bao = m.G1
	*(*int32)(unsafe.Add(a, uint32(bao+40))) = arj
	goto f9
aC:
	ban = m.G1
	*(*int32)(unsafe.Add(a, uint32(ban+40))) = I4
	goto cH
cJ:
	bam = m.G1
	*(*int32)(unsafe.Add(a, uint32(bam+40))) = ari
	goto cH
U:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	aHA = *(*int32)(unsafe.Add(a, uint32(i)+36))
	aHB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aHA)+3188)), base.Ui32(int32(1))))
	UU = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if UU != 0 {
		goto gk
	}
	UV = 127
gl:
	fY = UV & 255
	aHE = m.G0
	jv = aHE - 16
	m.G0 = jv
	m.StepsLeft = b - 1
	aHF = Fn914(m, 25349928, jv)
	a = m.M
	b = m.StepsLeft
	if uint32(fY) < 127 {
		goto gm
	}
	m.StepsLeft = b - 1
	Fn10874(m, fY, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f8:
	vu = l0 + 144
	av3 = m.G0
	nw = av3 + -64
	m.G0 = nw
	av4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	av5 = *(*int32)(unsafe.Add(a, uint32(av4)))
	vv = *(*int32)(unsafe.Add(a, uint32(av5)+692))
	if vv == 0 {
		g = l0
		i = ap
		pr = hJ
		ps = nw
		ax = l1
		c = vu
		aG = nv
		jg = vg
		fV = nr
		jh = hF
		ji = hG
		jj = vp
		ne = I7
		nf = I8
		goto aD
	}
	av6 = int32(*(*uint8)(unsafe.Add(a, uint32(vv)+8)))
	if av6&1 != 0 {
		g = l0
		i = ap
		pr = hJ
		ps = nw
		ax = l1
		c = vu
		aG = nv
		jg = vg
		fV = nr
		jh = hF
		ji = hG
		jj = vp
		ne = I7
		nf = I8
		goto aD
	}
	av7 = m.G1
	vw = l0
	vx = ap
	vy = hJ
	H = vv
	B = nw
	nx = l1
	vz = vu
	dE = av7 + 172
	vA = nv
	vB = vg
	vC = nr
	vD = hF
	vE = hG
	vF = vp
	I9 = I7
	Ja = I8
gn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vG = H + 12
	vH = *(*int32)(unsafe.Add(a, uint32(H)))
	av8 = int32(*(*uint8)(unsafe.Add(a, uint32(vH)+8)))
	LH = *(*int32)(unsafe.Add(a, uint32(H)+12))
	av9 = *(*int32)(unsafe.Add(a, uint32(LH)))
	awa = *(*int32)(unsafe.Add(a, uint32(av9&-1048576)+32))
	awb = *(*int32)(unsafe.Add(a, uint32(awa)+12))
	if awb == 4 {
		goto gp
	}
	nE = LH
gq:
	vS = nE & -1048576
	axg = *(*int32)(unsafe.Add(a, uint32(vS)))
	if axg != 0 {
		hT = 0
		goto aE
	}
	axh = *(*int32)(unsafe.Add(a, uint32(vS)+32))
	axi = *(*int32)(unsafe.Add(a, uint32(axh)+12))
	if axi != 4 {
		hT = 0
		goto aE
	}
	axj = 0
	LZ = vS - -64
	axk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(LZ+int32(uint32(nE)>>6)&16380-256)))))
	L0 = int32(uint32(nE) >> 3)
	if int32(uint32(axk)>>(uint(L0)%32))&1 != 0 {
		hT = axj
		goto aE
	}
	L1 = 1
	L4 = L0&131071 + L1
	axl = 0
	axm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(LZ+int32(uint32(L4)>>3)&32764-256)))))
	hT = base.B2i32(int32(uint32(axm)>>(uint(L4)%32))&L1 == axl)
aE:
	dH = *(*int32)(unsafe.Add(a, uint32(H)+32))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = dH
	axn = int32(*(*uint8)(unsafe.Add(a, uint32(H)+24)))
	if dH != 0 {
		goto gr
	}
	L5 = 0
gs:
	vT = L5 << 2
	hU = dH + vT
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = hU
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = hU
	vU = hU + vT
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = vU
	if dH == 0 {
		goto gt
	}
	axo = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1 < uint32(axo) {
		nF = hU
		vW = dH
		goto cL
	}
	fj = dH + 4
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vV = fj + vT
	if uint32(vV) < uint32(vU) {
		goto gv
	}
gw:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = fj
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = vV
	nF = vV
	vW = fj
cL:
	axq = 0
	*(*uint16)(unsafe.Add(a, uint32(B)+32)) = uint16(axq)
	vX = H + 16
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = vX
	if nF != vU {
		goto gx
	}
	oU = vw
	oV = vx
	oW = vy
	r = H
	E = B
	xQ = vH
	iU = nx
	oX = vz
	bw = dE
	iV = vG
	Qm = vX
	Qn = hT
	oY = vA
	oZ = vB
	o0 = vC
	o1 = vD
	o2 = vE
	o3 = vF
	th = I9
	ti = Ja
gy:
	m.StepsLeft = b - 1
	Fn2521(m, E+12)
	a = m.M
	b = m.StepsLeft
	if Qn != 0 {
		goto gz
	}
gA:
	if xQ == 0 {
		g = oU
		i = oV
		pr = oW
		ps = E
		ax = iU
		c = oX
		aG = oY
		jg = oZ
		fV = o0
		jh = o1
		ji = o2
		jj = o3
		ne = th
		nf = ti
		goto aD
	}
	if av8&1 == 0 {
		vw = oU
		vx = oV
		vy = oW
		H = xQ
		B = E
		nx = iU
		vz = oX
		dE = bw
		vA = oY
		vB = oZ
		vC = o0
		vD = o1
		vE = o2
		vF = o3
		I9 = th
		Ja = ti
		goto gn
	}
	g = oU
	i = oV
	pr = oW
	ps = E
	ax = iU
	c = oX
	aG = oY
	jg = oZ
	fV = o0
	jh = o1
	ji = o2
	jj = o3
	ne = th
	nf = ti
aD:
	m.G0 = ps - -64
	y5 = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if y5 == 0 {
		goto aF
	}
	aFX = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	aFY = int32(*(*uint8)(unsafe.Add(a, uint32(aFX+y5-1))))
	if aFY != 0 {
		goto aF
	}
	TU = y5
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aFZ = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aF0 = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	aF1 = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	TV = 1
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aF1+TU-TV))))
	*(*uint8)(unsafe.Add(a, uint32(aFZ+aF0))) = uint8(d9)
	aF2 = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	*(*int32)(unsafe.Add(a, uint32(g)+2404)) = aF2 + TV
	aF3 = m.G0
	jk = aF3 - 16
	m.G0 = jk
	m.StepsLeft = b - 1
	aF4 = Fn914(m, 25349928, jk)
	a = m.M
	b = m.StepsLeft
	if uint32(d9) < 127 {
		goto gC
	}
	m.StepsLeft = b - 1
	Fn10874(m, d9, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gp:
	cb = *(*int32)(unsafe.Add(a, uint32(H)+280))
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = cb
	awc = int32(*(*uint8)(unsafe.Add(a, uint32(H)+272)))
	if cb != 0 {
		goto gD
	}
	vI = 0
gE:
	LI = vI << 2
	hK = cb + LI
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = hK
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = hK
	hL = hK + vI<<3
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = hL
	if cb == 0 {
		goto gF
	}
	awd = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1 < uint32(awd) {
		vJ = cb
		ny = hK
		goto cM
	}
	hM = cb + 4
	hN = cb + LI + 8
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(hL) <= uint32(hN) {
		goto gH
	}
	awe = *(*int32)(unsafe.Add(a, uint32(hM)))
	if uint32(awe) < 2 {
		hM = hM + 4
		hN = hN + 8
		goto gG
	}
gH:
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = hM
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = hN
	vJ = hM
	ny = hN
cM:
	awf = 0
	*(*uint16)(unsafe.Add(a, uint32(B)+56)) = uint16(awf)
	*(*int32)(unsafe.Add(a, uint32(B)+52)) = H + 264
	if ny != hL {
		goto gI
	}
gJ:
	hS = B + 36
	aw4 = int32(*(*uint8)(unsafe.Add(a, uint32(hS)+20)))
	if aw4 != 1 {
		goto aG
	}
	LR = *(*int32)(unsafe.Add(a, uint32(hS)+16))
	baP = *(*int64)(unsafe.Add(a, uint32(LR)+8))
	*(*int64)(unsafe.Add(a, uint32(LR)+8)) = baP + 256
	fi = *(*int32)(unsafe.Add(a, uint32(hS)+16))
	LS = *(*int32)(unsafe.Add(a, uint32(fi)+24))
	aw5 = *(*int32)(unsafe.Add(a, uint32(fi)+20))
	aw6 = int32(*(*uint8)(unsafe.Add(a, uint32(fi)+8)))
	LT = 32 - aw6
	LU = int32(1) << (uint(LT) % 32)
	aw7 = *(*int32)(unsafe.Add(a, uint32(fi)+16))
	if aw7 != 0 {
		goto gK
	}
	vQ = 0
gL:
	if uint32(LS+aw5) < uint32(int32(uint32(vQ*3)>>2)) {
		goto aG
	}
	LV = 2
	if uint32(LS) < uint32(int32(uint32(vQ)>>(uint(LV)%32))) {
		goto gM
	}
	LW = LU
gN:
	m.StepsLeft = b - 1
	aw8 = Fn2497(m, fi, LW, 0)
	a = m.M
	b = m.StepsLeft
	if aw8 != 2 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn2534(m, fi)
	a = m.M
	b = m.StepsLeft
aG:
	aw9 = int32(*(*uint8)(unsafe.Add(a, uint32(hS)+21)))
	if aw9 != 1 {
		goto aH
	}
	nD = *(*int32)(unsafe.Add(a, uint32(hS)+16))
	axa = *(*int32)(unsafe.Add(a, uint32(nD)+20))
	LX = axa << 2
	if 12 <= uint32(LX) {
		goto gO
	}
	vR = 4
gP:
	axc = *(*int32)(unsafe.Add(a, uint32(nD)+16))
	if axc == 0 {
		goto aH
	}
	axd = int32(*(*uint8)(unsafe.Add(a, uint32(nD)+8)))
	if int32(uint32(vR)>>(uint(32-axd)%32)) != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	axe = Fn2497(m, nD, vR, 0)
	a = m.M
	b = m.StepsLeft
aH:
	axf = *(*int32)(unsafe.Add(a, uint32(vG)))
	nE = axf
	goto gq
gD:
	vI = int32(1) << (uint(32-awc) % 32)
	goto gE
gF:
	vJ = 0
	ny = hK
	goto cM
gI:
	bV = vJ
	dF = ny
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	vK = hO & -1048576
	awg = *(*int32)(unsafe.Add(a, uint32(vK)))
	if awg != 0 {
		hP = bV
		hQ = dF
		goto V
	}
	awh = *(*int32)(unsafe.Add(a, uint32(vK)+32))
	awi = *(*int32)(unsafe.Add(a, uint32(awh)+12))
	if awi != 4 {
		hP = bV
		hQ = dF
		goto V
	}
	LJ = vK - -64
	awj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(LJ+int32(uint32(hO)>>6)&16380-256)))))
	LK = int32(uint32(hO) >> 3)
	if int32(uint32(awj)>>(uint(LK)%32))&1 != 0 {
		hP = bV
		hQ = dF
		goto V
	}
	LL = 1
	LM = LK&131071 + LL
	awk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(LJ+int32(uint32(LM)>>3)&32764-256)))))
	if int32(uint32(awk)>>(uint(LM)%32))&LL != 0 {
		hP = bV
		hQ = dF
		goto V
	}
	baO = int64(*(*uint32)(unsafe.Add(a, uint32(hO+60))))
	if baO<<32 != -523986010112 {
		goto gR
	}
	LP = bV
	LQ = dF
gS:
	m.StepsLeft = b - 1
	Fn2469(m, hO, nx, 0)
	a = m.M
	b = m.StepsLeft
	hP = LP
	hQ = LQ
V:
	fh = hQ + 8
	hR = hP + 4
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(hL) <= uint32(fh) {
		goto gU
	}
	aw3 = *(*int32)(unsafe.Add(a, uint32(hR)))
	if uint32(aw3) < 2 {
		fh = fh + 8
		hR = hR + 4
		goto gT
	}
gU:
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = hR
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = fh
	if fh != hL {
		bV = hR
		dF = fh
		goto gQ
	}
	goto gJ
gR:
	awl = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if awl&1 != 0 {
		goto gV
	}
	LN = 0
	*(*int32)(unsafe.Add(a, uint32(bV))) = LN
	cc = *(*int32)(unsafe.Add(a, uint32(B)+36))
	ff = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if ff == LN {
		goto E
	}
	nB = ff & -1048576
	awH = *(*int32)(unsafe.Add(a, uint32(nB)))
	if awH != 0 {
		goto E
	}
	vO = *(*int32)(unsafe.Add(a, uint32(nB)+32))
	awI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(vO)+8))))
	if awI == 0 {
		goto E
	}
	awJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nB+int32(uint32(ff)>>6)&16380-192)))))
	if int32(uint32(awJ)>>(uint(int32(uint32(ff)>>3))%32))&1 != 0 {
		goto E
	}
	awK = int32(*(*uint8)(unsafe.Add(a, uint32(vO)+16)))
	if awK == 1 {
		goto gW
	}
gX:
	awO = *(*int32)(unsafe.Add(a, uint32(vO)+4))
	awP = int32(*(*uint8)(unsafe.Add(a, uint32(ff&-4096)+4)))
	awQ = *(*int32)(unsafe.Add(a, uint32(awP<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, awO, ff, awQ)
	a = m.M
	b = m.StepsLeft
E:
	fg = *(*int32)(unsafe.Add(a, uint32(cc)))
	if fg == 0 {
		dG = cc
		goto x
	}
	nC = fg & -1048576
	awR = *(*int32)(unsafe.Add(a, uint32(nC)))
	if awR != 0 {
		dG = cc
		goto x
	}
	vP = *(*int32)(unsafe.Add(a, uint32(nC)+32))
	awS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(vP)+8))))
	if awS == 0 {
		dG = cc
		goto x
	}
	awT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nC+int32(uint32(fg)>>6)&16380-192)))))
	if int32(uint32(awT)>>(uint(int32(uint32(fg)>>3))%32))&1 != 0 {
		dG = cc
		goto x
	}
	awU = int32(*(*uint8)(unsafe.Add(a, uint32(vP)+16)))
	if awU == 1 {
		goto gY
	}
gZ:
	awY = *(*int32)(unsafe.Add(a, uint32(vP)+4))
	awZ = int32(*(*uint8)(unsafe.Add(a, uint32(fg&-4096)+4)))
	aw0 = *(*int32)(unsafe.Add(a, uint32(awZ<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, awY, fg, aw0)
	a = m.M
	b = m.StepsLeft
	dG = cc
x:
	aw1 = *(*int32)(unsafe.Add(a, uint32(H)+284))
	LO = 1
	*(*int32)(unsafe.Add(a, uint32(H)+284)) = aw1 - LO
	*(*uint8)(unsafe.Add(a, uint32(B)+57)) = uint8(LO)
	aw2 = *(*int32)(unsafe.Add(a, uint32(B)+40))
	LP = aw2
	LQ = dG
	goto gS
gV:
	*(*int32)(unsafe.Add(a, uint32(bV))) = 1
	vL = *(*int32)(unsafe.Add(a, uint32(B)+36))
	fd = *(*int32)(unsafe.Add(a, uint32(vL)+4))
	if fd == 0 {
		goto F
	}
	nz = fd & -1048576
	awm = *(*int32)(unsafe.Add(a, uint32(nz)))
	if awm != 0 {
		goto F
	}
	vM = *(*int32)(unsafe.Add(a, uint32(nz)+32))
	awn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(vM)+8))))
	if awn == 0 {
		goto F
	}
	awo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nz+int32(uint32(fd)>>6)&16380-192)))))
	if int32(uint32(awo)>>(uint(int32(uint32(fd)>>3))%32))&1 != 0 {
		goto F
	}
	awp = int32(*(*uint8)(unsafe.Add(a, uint32(vM)+16)))
	if awp == 1 {
		goto g0
	}
g1:
	awt = *(*int32)(unsafe.Add(a, uint32(vM)+4))
	awu = int32(*(*uint8)(unsafe.Add(a, uint32(fd&-4096)+4)))
	awv = *(*int32)(unsafe.Add(a, uint32(awu<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, awt, fd, awv)
	a = m.M
	b = m.StepsLeft
F:
	fe = *(*int32)(unsafe.Add(a, uint32(vL)))
	if fe == 0 {
		goto G
	}
	nA = fe & -1048576
	aww = *(*int32)(unsafe.Add(a, uint32(nA)))
	if aww != 0 {
		goto G
	}
	vN = *(*int32)(unsafe.Add(a, uint32(nA)+32))
	awx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(vN)+8))))
	if awx == 0 {
		goto G
	}
	awy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nA+int32(uint32(fe)>>6)&16380-192)))))
	if int32(uint32(awy)>>(uint(int32(uint32(fe)>>3))%32))&1 != 0 {
		goto G
	}
	awz = int32(*(*uint8)(unsafe.Add(a, uint32(vN)+16)))
	if awz == 1 {
		goto g2
	}
g3:
	awD = *(*int32)(unsafe.Add(a, uint32(vN)+4))
	awE = int32(*(*uint8)(unsafe.Add(a, uint32(fe&-4096)+4)))
	awF = *(*int32)(unsafe.Add(a, uint32(awE<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, awD, fe, awF)
	a = m.M
	b = m.StepsLeft
G:
	awG = *(*int32)(unsafe.Add(a, uint32(H)+288))
	*(*int32)(unsafe.Add(a, uint32(H)+288)) = awG + 1
	dG = vL
	goto x
g0:
	awq = *(*int32)(unsafe.Add(a, uint32(nz)+4))
	awr = *(*int32)(unsafe.Add(a, uint32(awq)+68))
	aws = *(*int32)(unsafe.Add(a, uint32(dE)))
	if awr != aws {
		goto F
	}
	goto g1
g2:
	awA = *(*int32)(unsafe.Add(a, uint32(nA)+4))
	awB = *(*int32)(unsafe.Add(a, uint32(awA)+68))
	awC = *(*int32)(unsafe.Add(a, uint32(dE)))
	if awB != awC {
		goto G
	}
	goto g3
gW:
	awL = *(*int32)(unsafe.Add(a, uint32(nB)+4))
	awM = *(*int32)(unsafe.Add(a, uint32(awL)+68))
	awN = *(*int32)(unsafe.Add(a, uint32(dE)))
	if awM != awN {
		goto E
	}
	goto gX
gY:
	awV = *(*int32)(unsafe.Add(a, uint32(nC)+4))
	awW = *(*int32)(unsafe.Add(a, uint32(awV)+68))
	awX = *(*int32)(unsafe.Add(a, uint32(dE)))
	if awW != awX {
		dG = cc
		goto x
	}
	goto gZ
gK:
	vQ = LU
	goto gL
gM:
	LW = LV << (uint(LT) % 32)
	goto gN
gO:
	LY = 1
	axb = base.I32_div_u_s(LX|2, int32(3))
	vR = LY << (uint(0-base.I32_clz(axb-LY)) % 32)
	goto gP
gr:
	L5 = int32(1) << (uint(32-axn) % 32)
	goto gs
gt:
	nF = hU
	vW = 0
	goto cL
gv:
	axp = *(*int32)(unsafe.Add(a, uint32(fj)))
	if uint32(axp) < 2 {
		fj = fj + 4
		goto gu
	}
	goto gw
gx:
	ba = vw
	L7 = nF
	bb = vx
	bc = vy
	hV = vW
	ai = H
	D = B
	bd = vH
	aN = nx
	be = vz
	bf = dE
	bg = vG
	bh = vX
	av = H + 200
	aO = hT
	bi = H + 48
	bj = vA
	N = H + 264
	bk = vB
	bl = vC
	bm = vD
	bn = vE
	bo = vF
	bT = I9
	bU = Ja
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(L7)))
	if aO == 0 {
		goto g5
	}
g6:
	cd = *(*int32)(unsafe.Add(a, uint32(ai)+216))
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = cd
	axw = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+208)))
	if cd != 0 {
		goto g7
	}
	vZ = 0
g8:
	Md = vZ << 2
	hW = cd + Md
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = hW
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = hW
	hX = hW + vZ<<3
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = hX
	if cd == 0 {
		goto g9
	}
	axx = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1 < uint32(axx) {
		v0 = cd
		nG = hW
		goto cN
	}
	hY = cd + 4
	hZ = cd + Md + 8
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(hX) <= uint32(hZ) {
		goto hb
	}
	axy = *(*int32)(unsafe.Add(a, uint32(hY)))
	if uint32(axy) < 2 {
		hY = hY + 4
		hZ = hZ + 8
		goto ha
	}
hb:
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = hY
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = hZ
	v0 = hY
	nG = hZ
cN:
	axz = 0
	*(*uint16)(unsafe.Add(a, uint32(D)+56)) = uint16(axz)
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = av
	if nG == hX {
		dJ = ba
		dK = bb
		dL = bc
		ar = ai
		A = D
		dM = bd
		bY = aN
		dN = be
		ce = bf
		dO = bg
		dP = bh
		dQ = av
		dR = aO
		aw = bi
		dS = bj
		dT = N
		dU = bk
		dV = bl
		dW = bm
		dX = bn
		dY = bo
		e7 = bT
		e8 = bU
		goto W
	}
	Me = v0
	nH = nG
	nI = 0
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(nH)))
	h0 = nJ & -4
	switch nJ&3 - 1 {
	case 0:
		goto hd
	case 1:
		goto he
	case 2:
		goto hf
	default:
	}
	ays = *(*int32)(unsafe.Add(a, uint32(h0)+8))
	ih = ays
X:
	ayC = *(*int32)(unsafe.Add(a, uint32(ih)+12))
	ayD = *(*int32)(unsafe.Add(a, uint32(ayC)))
	ayE = *(*int32)(unsafe.Add(a, uint32(ayD)))
	ayF = *(*int32)(unsafe.Add(a, uint32(ayE)+4))
	ayG = *(*int32)(unsafe.Add(a, uint32(ayF)+72))
	if aP != ayG {
		of = nI
		goto cO
	}
hg:
	MK = *(*int32)(unsafe.Add(a, uint32(nH)+4))
	if nJ != 0 {
		goto hh
	}
	MM = nI
hi:
	arw = *(*int64)(unsafe.Add(a, uint32(MK+56)))
	if arw&-4294967296 != -523986010112 {
		goto hj
	}
hk:
	m.StepsLeft = b - 1
	Fn2469(m, MK, aN, nJ)
	a = m.M
	b = m.StepsLeft
	of = MM
cO:
	fq = nH + 8
	ij = Me + 4
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = ij
	if uint32(hX) <= uint32(fq) {
		goto hm
	}
	ayP = *(*int32)(unsafe.Add(a, uint32(ij)))
	if uint32(ayP) < 2 {
		fq = fq + 8
		ij = ij + 4
		goto hl
	}
hm:
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = fq
	if fq != hX {
		Me = ij
		nH = fq
		nI = of
		goto hc
	}
	if of == 0 {
		dJ = ba
		dK = bb
		dL = bc
		ar = ai
		A = D
		dM = bd
		bY = aN
		dN = be
		ce = bf
		dO = bg
		dP = bh
		dQ = av
		dR = aO
		aw = bi
		dS = bj
		dT = N
		dU = bk
		dV = bl
		dW = bm
		dX = bn
		dY = bo
		e7 = bT
		e8 = bU
		goto W
	}
	ayQ = *(*int32)(unsafe.Add(a, uint32(ai)+220))
	M8 = ayQ << 2
	if 12 <= uint32(M8) {
		goto hn
	}
	wF = 4
ho:
	ayS = *(*int32)(unsafe.Add(a, uint32(ai)+216))
	if ayS == 0 {
		dJ = ba
		dK = bb
		dL = bc
		ar = ai
		A = D
		dM = bd
		bY = aN
		dN = be
		ce = bf
		dO = bg
		dP = bh
		dQ = av
		dR = aO
		aw = bi
		dS = bj
		dT = N
		dU = bk
		dV = bl
		dW = bm
		dX = bn
		dY = bo
		e7 = bT
		e8 = bU
		goto W
	}
	ayT = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+208)))
	if int32(uint32(wF)>>(uint(32-ayT)%32)) != 0 {
		dJ = ba
		dK = bb
		dL = bc
		ar = ai
		A = D
		dM = bd
		bY = aN
		dN = be
		ce = bf
		dO = bg
		dP = bh
		dQ = av
		dR = aO
		aw = bi
		dS = bj
		dT = N
		dU = bk
		dV = bl
		dW = bm
		dX = bn
		dY = bo
		e7 = bT
		e8 = bU
		goto W
	}
	m.StepsLeft = b - 1
	ayU = Fn2466(m, av, wF, 0)
	a = m.M
	b = m.StepsLeft
	dJ = ba
	dK = bb
	dL = bc
	ar = ai
	A = D
	dM = bd
	bY = aN
	dN = be
	ce = bf
	dO = bg
	dP = bh
	dQ = av
	dR = aO
	aw = bi
	dS = bj
	dT = N
	dU = bk
	dV = bl
	dW = bm
	dX = bn
	dY = bo
	e7 = bT
	e8 = bU
W:
	ayV = *(*int32)(unsafe.Add(a, uint32(aP)))
	ayW = *(*int32)(unsafe.Add(a, uint32(ayV)))
	ik = *(*int32)(unsafe.Add(a, uint32(ayW)+4))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+820))
	og = *(*int32)(unsafe.Add(a, uint32(ik)+824))
	if og == 0 {
		oi = il
		goto cP
	}
	Na = og << 3
	oh = il
	Nb = Na
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ayX = *(*int32)(unsafe.Add(a, uint32(oh)))
	if ayX == ar {
		oi = oh
		goto cP
	}
	Nc = 8
	Nd = Nb - Nc
	if Nd != 0 {
		oh = oh + Nc
		Nb = Nd
		goto hp
	}
	oi = il + Na
cP:
	if uint32(oi+8) < uint32(il+og<<3) {
		goto hq
	}
	wS = og
	NC = il
hr:
	if wS != 0 {
		goto hs
	}
	goto u
ht:
	oU = cn
	oV = co
	oW = cp
	r = cq
	E = aF
	xQ = cr
	iU = cs
	oX = ct
	bw = cu
	iV = cv
	Qm = cw
	Qn = cx
	oY = cy
	oZ = cz
	o0 = cA
	o1 = cB
	o2 = cC
	o3 = cD
	th = dy
	ti = dz
	goto gy
v:
	aC9 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	Qj = 4
	Qk = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	iT = d5 + Qj
	fG = aC9 + Qj
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Qk) <= uint32(fG) {
		goto hv
	}
	Ql = 4
	aDa = *(*int32)(unsafe.Add(a, uint32(iT)))
	if uint32(aDa) < 2 {
		iT = iT + Ql
		fG = fG + Ql
		goto hu
	}
hv:
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = iT
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = fG
	if fG != Qk {
		ba = cn
		L7 = fG
		bb = co
		bc = cp
		hV = iT
		ai = cq
		D = aF
		bd = cr
		aN = cs
		be = ct
		bf = cu
		bg = cv
		bh = cw
		av = d6
		aO = cx
		bi = d7
		bj = cy
		N = d8
		bk = cz
		bl = cA
		bm = cB
		bn = cC
		bo = cD
		bT = dy
		bU = dz
		goto g4
	}
	goto ht
g5:
	vY = aP & -1048576
	axr = *(*int32)(unsafe.Add(a, uint32(vY)))
	if axr != 0 {
		cn = ba
		co = bb
		cp = bc
		d5 = hV
		cq = ai
		aF = D
		cr = bd
		cs = aN
		ct = be
		cu = bf
		cv = bg
		cw = bh
		d6 = av
		cx = aO
		d7 = bi
		cy = bj
		d8 = N
		cz = bk
		cA = bl
		cB = bm
		cC = bn
		cD = bo
		dy = bT
		dz = bU
		goto v
	}
	axs = *(*int32)(unsafe.Add(a, uint32(vY)+32))
	axt = *(*int32)(unsafe.Add(a, uint32(axs)+12))
	if axt != 4 {
		cn = ba
		co = bb
		cp = bc
		d5 = hV
		cq = ai
		aF = D
		cr = bd
		cs = aN
		ct = be
		cu = bf
		cv = bg
		cw = bh
		d6 = av
		cx = aO
		d7 = bi
		cy = bj
		d8 = N
		cz = bk
		cA = bl
		cB = bm
		cC = bn
		cD = bo
		dy = bT
		dz = bU
		goto v
	}
	L9 = vY - -64
	axu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L9+int32(uint32(aP)>>6)&16380-256)))))
	Ma = int32(uint32(aP) >> 3)
	if int32(uint32(axu)>>(uint(Ma)%32))&1 != 0 {
		cn = ba
		co = bb
		cp = bc
		d5 = hV
		cq = ai
		aF = D
		cr = bd
		cs = aN
		ct = be
		cu = bf
		cv = bg
		cw = bh
		d6 = av
		cx = aO
		d7 = bi
		cy = bj
		d8 = N
		cz = bk
		cA = bl
		cB = bm
		cC = bn
		cD = bo
		dy = bT
		dz = bU
		goto v
	}
	Mb = 1
	Mc = Ma&131071 + Mb
	axv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L9+int32(uint32(Mc)>>3)&32764-256)))))
	if int32(uint32(axv)>>(uint(Mc)%32))&Mb != 0 {
		cn = ba
		co = bb
		cp = bc
		d5 = hV
		cq = ai
		aF = D
		cr = bd
		cs = aN
		ct = be
		cu = bf
		cv = bg
		cw = bh
		d6 = av
		cx = aO
		d7 = bi
		cy = bj
		d8 = N
		cz = bk
		cA = bl
		cB = bm
		cC = bn
		cD = bo
		dy = bT
		dz = bU
		goto v
	}
	goto g6
g7:
	vZ = int32(1) << (uint(32-axw) % 32)
	goto g8
g9:
	v0 = 0
	nG = hW
	goto cN
he:
	ayB = *(*int32)(unsafe.Add(a, uint32(h0)+24))
	ih = ayB
	goto X
hd:
	ww = *(*int32)(unsafe.Add(a, uint32(h0)+60))
	MI = ww & 3
	if 2 <= uint32(MI) {
		goto hw
	}
	wy = ww & -4
	ayw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(wy)))))
	if ayw&1 != 0 {
		goto hx
	}
	ob = wy
hy:
	ayy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ob)))))
	if ayy&1 != 0 {
		goto hz
	}
	MJ = ob
hA:
	ayA = *(*int32)(unsafe.Add(a, uint32(MJ+32)))
	ih = ayA
	goto X
hf:
	axA = m.G0
	Mf = 32
	bW = axA - Mf
	m.G0 = bW
	fk = *(*int32)(unsafe.Add(a, uint32(h0)+36))
	Mg = 0
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = Mg
	Mh = h0 + Mf
	nK = bW + 8
	h1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[9]))))
	if h1 != 0 {
		goto hB
	}
	Mk = 0
hC:
	v9 = Mk
hD:
	if v9 == 0 {
		n8 = Mh
		goto aI
	}
	fl = fk
	nQ = Mh
	h6 = v9
hE:
	t++
	if t&511 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	axL = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	axM = int32(*(*uint8)(unsafe.Add(a, uint32(axL)+24)))
	if uint32((axM-1)&255) < 2 {
		n8 = nQ
		goto aI
	}
	axN = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h6)+280)), base.Ui32(int32(1))))
	Ml = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h6)+276))))
	nR = *(*int32)(unsafe.Add(a, uint32(Ml)+4))
	if nR != 0 {
		goto hF
	}
hG:
	axR = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(h6)+280)), base.Ui32(int32(1))))
Y:
	wm = *(*int32)(unsafe.Add(a, uint32(nQ)))
	fp = *(*int32)(unsafe.Add(a, uint32(wm)+4))
	ME = 0
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = ME
	n2 = bW + 8
	ib = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[9]))))
	if ib != 0 {
		goto hH
	}
	MH = 0
hI:
	wv = MH
hJ:
	if wv != 0 {
		fl = fp
		nQ = wm
		h6 = wv
		goto hE
	}
	n8 = wm
aI:
	ayi = *(*int32)(unsafe.Add(a, uint32(n8+8)))
	ayj = *(*int32)(unsafe.Add(a, uint32(ayi)+92))
	ayk = *(*int32)(unsafe.Add(a, uint32(ayj)))
	ayl = *(*int32)(unsafe.Add(a, uint32(ayk)))
	aym = *(*int32)(unsafe.Add(a, uint32(ayl)+4))
	ayn = *(*int32)(unsafe.Add(a, uint32(aym)+72))
	m.G0 = bW + 32
	if ayn == aP {
		goto hg
	}
	of = nI
	goto cO
hK:
	ayq = m.G0
	oa = ayq - 16
	m.G0 = oa
	*(*int32)(unsafe.Add(a, uint32(oa)+4)) = nU
	*(*int32)(unsafe.Add(a, uint32(oa))) = aq
	m.StepsLeft = b - 1
	ayr = Fn10873(m, 8584077, oa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = ayr
	base.Wasm_trap_unreachable()
	for {
	}
hL:
	ayo = m.G0
	n9 = ayo - 16
	m.G0 = n9
	*(*int32)(unsafe.Add(a, uint32(n9)+4)) = nR
	*(*int32)(unsafe.Add(a, uint32(n9))) = h7
	m.StepsLeft = b - 1
	ayp = Fn10873(m, 8584077, n9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = ayp
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	axK = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(h1)+56)), base.Ui32(int32(1))))
	v9 = 0
	goto hD
hM:
	m.StepsLeft = b - 1
	Fn10874(m, h5, nN)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hN:
	m.StepsLeft = b - 1
	Fn10874(m, h2, nL)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hB:
	axB = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h1)+56)), base.Ui32(int32(1))))
	Mi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h1)+52))))
	nL = *(*int32)(unsafe.Add(a, uint32(Mi)+4))
	if nL != 0 {
		goto hO
	}
hP:
	if nK != 0 {
		goto hQ
	}
	goto cQ
hR:
	if nK != 0 {
		goto hS
	}
hT:
	axI = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(h1)+56)), base.Ui32(int32(1))))
	axJ = *(*int32)(unsafe.Add(a, uint32(h3)))
	Mk = axJ
	goto hC
hO:
	axC = *(*int32)(unsafe.Add(a, uint32(Mi)))
	v1 = nL
	nM = Mg
hU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = int32(uint32(v1-nM)>>1) + nM
	if uint32(nL) <= uint32(h2) {
		goto hN
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(axC+h2<<2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+16))
	axD = base.B2i32(uint32(fk) < uint32(h4))
	if axD == 0 {
		goto hV
	}
hW:
	if uint32(fk) < uint32(h4) {
		goto hX
	}
	v2 = v1
hY:
	if uint32(fk) < uint32(h4) {
		goto hZ
	}
	v3 = h2 + 1
h0:
	if v2 != v3 {
		v1 = v2
		nM = v3
		goto hU
	}
	goto hP
hV:
	axE = *(*int32)(unsafe.Add(a, uint32(h3)+20))
	if uint32(fk) < uint32(h4+axE) {
		goto hR
	}
	goto hW
hX:
	v2 = h2
	goto hY
hZ:
	v3 = nM
	goto h0
hQ:
	*(*int32)(unsafe.Add(a, uint32(nK))) = 0
	goto cQ
hS:
	nN = *(*int32)(unsafe.Add(a, uint32(h3)+76))
	if nN != 0 {
		goto h1
	}
h2:
	Mj = 0
h3:
	*(*int32)(unsafe.Add(a, uint32(nK))) = Mj
	goto hT
h1:
	nO = fk - h4
	axF = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	v4 = nN
	nP = 0
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h5 = int32(uint32(v4-nP)>>1) + nP
	if uint32(nN) <= uint32(h5) {
		goto hM
	}
	v5 = axF + h5*28
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	axG = base.B2i32(uint32(nO) < uint32(v6))
	if axG == 0 {
		goto h5
	}
h6:
	if uint32(nO) < uint32(v6) {
		goto h7
	}
	v7 = v4
h8:
	if uint32(nO) < uint32(v6) {
		goto h9
	}
	v8 = h5 + 1
ia:
	if v7 != v8 {
		v4 = v7
		nP = v8
		goto h4
	}
	goto h2
h5:
	axH = *(*int32)(unsafe.Add(a, uint32(v5)+8))
	if uint32(nO) < uint32(axH) {
		Mj = v5
		goto h3
	}
	goto h6
h7:
	v7 = h5
	goto h8
h9:
	v8 = nP
	goto ia
ib:
	axS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(h6)+280)), base.Ui32(int32(1))))
	nU = *(*int32)(unsafe.Add(a, uint32(dI)+132))
	if nU == 0 {
		goto Y
	}
	wd = dI + 84
	bX = dI + 104
	axT = *(*int32)(unsafe.Add(a, uint32(dI)+16))
	nV = fl - axT
	axU = *(*int32)(unsafe.Add(a, uint32(dI)+128))
	we = nU
	nW = 0
ic:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(uint32(we-nW)>>1) + nW
	if uint32(nU) <= uint32(aq) {
		goto hK
	}
	nX = *(*int32)(unsafe.Add(a, uint32(axU+aq<<2)))
	if nX != nV {
		goto id
	}
	h8 = bW + 12
	fm = 0
	h9 = -1
	axW = *(*int32)(unsafe.Add(a, uint32(bX)+52))
	if axW == fm {
		fn = h9
		fo = fm
		goto H
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bX)+48))
	Mm = -2
	Mn = aq * -1640531527
	if uint32(Mn) <= 1 {
		goto ie
	}
	nY = Mn & Mm
ig:
	Mo = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+40)))
	nZ = int32(uint32(nY) >> (uint(Mo) % 32))
	wh = *(*int32)(unsafe.Add(a, uint32(ia+nZ<<2)))
	if wh == 0 {
		fn = h9
		fo = fm
		goto H
	}
	Mp = 32 - Mo
	if ia != 0 {
		goto ih
	}
	Mq = 0
ii:
	wi = ia + Mq<<2
	if nY == wh&-2 {
		goto ij
	}
ik:
	Mr = -1
	Ms = int32(int64(Mr<<(uint(Mp)%32)) ^ int64(Mr))
	Mt = Ms & (nZ + 1)
	Mu = *(*int32)(unsafe.Add(a, uint32(ia+Mt<<2)))
	if Mu == 0 {
		fn = h9
		fo = fm
		goto H
	}
	n0 = Mt
	wj = Mu
	wk = 2
il:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nY == wj&-2 {
		goto im
	}
in:
	Mv = (n0 + wk) & Ms
	Mw = *(*int32)(unsafe.Add(a, uint32(ia+Mv<<2)))
	if Mw != 0 {
		n0 = Mv
		wj = Mw
		wk = wk + 1
		goto il
	}
	fn = h9
	fo = fm
H:
	Mz = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	if uint32(Mz) <= uint32(aq) {
		wl = Mz
		goto aJ
	}
	MA = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if uint32(MA) <= uint32(aq) {
		wl = MA
		goto aJ
	}
	MB = *(*int32)(unsafe.Add(a, uint32(bX)+28))
	if uint32(MB) <= uint32(aq) {
		wl = MB
		goto aJ
	}
	MC = aq << 2
	ax2 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	ax3 = *(*int32)(unsafe.Add(a, uint32(MC+ax2)))
	*(*int32)(unsafe.Add(a, uint32(h8)+16)) = fo
	*(*int32)(unsafe.Add(a, uint32(h8)+4)) = fn
	*(*int32)(unsafe.Add(a, uint32(h8))) = ax3
	ax4 = *(*int32)(unsafe.Add(a, uint32(bX)+24))
	ax5 = *(*int32)(unsafe.Add(a, uint32(MC+ax4)))
	*(*int32)(unsafe.Add(a, uint32(h8)+12)) = ax5
	ax6 = *(*int32)(unsafe.Add(a, uint32(bX)))
	ax7 = int32(*(*uint8)(unsafe.Add(a, uint32(ax6+aq))))
	*(*uint8)(unsafe.Add(a, uint32(h8)+8)) = uint8(ax7)
	MD = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+20)))
	if 12 < uint32(MD) {
		goto Y
	}
	if int32(1)<<(uint(MD)%32)&4246 != 0 {
		n8 = nQ
		goto aI
	}
	goto Y
hF:
	axO = *(*int32)(unsafe.Add(a, uint32(Ml)))
	wa = nR
	nS = 0
io:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = int32(uint32(wa-nS)>>1) + nS
	if uint32(nR) <= uint32(h7) {
		goto hL
	}
	dI = *(*int32)(unsafe.Add(a, uint32(axO+h7<<2)))
	nT = *(*int32)(unsafe.Add(a, uint32(dI)+16))
	axP = base.B2i32(uint32(fl) < uint32(nT))
	if axP == 0 {
		goto ip
	}
iq:
	if uint32(fl) < uint32(nT) {
		goto ir
	}
	wb = wa
is:
	if uint32(fl) < uint32(nT) {
		goto it
	}
	wc = h7 + 1
iu:
	if wb != wc {
		wa = wb
		nS = wc
		goto io
	}
	goto hG
ip:
	axQ = *(*int32)(unsafe.Add(a, uint32(dI)+20))
	if uint32(fl) < uint32(nT+axQ) {
		goto ib
	}
	goto iq
ir:
	wb = h7
	goto is
it:
	wc = nS
	goto iu
id:
	axV = base.B2i32(uint32(nV) < uint32(nX))
	if uint32(nV) < uint32(nX) {
		goto iv
	}
	wf = we
iw:
	if uint32(nV) < uint32(nX) {
		goto ix
	}
	wg = aq + 1
iy:
	if wf != wg {
		we = wf
		nW = wg
		goto ic
	}
	goto Y
iv:
	wf = aq
	goto iw
ix:
	wg = nW
	goto iy
aJ:
	m.StepsLeft = b - 1
	Fn10874(m, aq, wl)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iz:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8618556
	base.Wasm_trap_unreachable()
	for {
	}
iA:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619786
	base.Wasm_trap_unreachable()
	for {
	}
iB:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8607314
	base.Wasm_trap_unreachable()
	for {
	}
ie:
	nY = Mm
	goto ig
ih:
	Mq = int32(1) << (uint(Mp) % 32)
	goto ii
cR:
	if uint32(My) < 2 {
		fn = h9
		fo = fm
		goto H
	}
	axZ = int32(*(*uint8)(unsafe.Add(a, uint32(wd)+12)))
	if axZ == 1 {
		goto iB
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(wi+Mx<<3)+4))
	if n1 == -1 {
		goto iA
	}
	ax0 = *(*int32)(unsafe.Add(a, uint32(wd)+4))
	if uint32(ax0) <= uint32(n1) {
		goto iz
	}
	ax1 = *(*int32)(unsafe.Add(a, uint32(wd)))
	fn = n1
	fo = ax1 + n1*28
	goto H
ij:
	axX = *(*int32)(unsafe.Add(a, uint32(wi+nZ<<3)))
	if axX == aq {
		Mx = nZ
		My = wh
		goto cR
	}
	goto ik
im:
	axY = *(*int32)(unsafe.Add(a, uint32(wi+n0<<3)))
	if axY == aq {
		Mx = n0
		My = wj
		goto cR
	}
	goto in
cS:
	ayh = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ib)+56)), base.Ui32(int32(1))))
	wv = 0
	goto hJ
iC:
	m.StepsLeft = b - 1
	Fn10874(m, ig, n5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iD:
	m.StepsLeft = b - 1
	Fn10874(m, ic, n3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hH:
	ax8 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ib)+56)), base.Ui32(int32(1))))
	MF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ib)+52))))
	n3 = *(*int32)(unsafe.Add(a, uint32(MF)+4))
	if n3 != 0 {
		goto iE
	}
iF:
	if n2 != 0 {
		goto iG
	}
	goto cS
iH:
	if n2 != 0 {
		goto iI
	}
iJ:
	ayf = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ib)+56)), base.Ui32(int32(1))))
	ayg = *(*int32)(unsafe.Add(a, uint32(id)))
	MH = ayg
	goto hI
iE:
	ax9 = *(*int32)(unsafe.Add(a, uint32(MF)))
	wn = n3
	n4 = ME
iK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = int32(uint32(wn-n4)>>1) + n4
	if uint32(n3) <= uint32(ic) {
		goto iD
	}
	id = *(*int32)(unsafe.Add(a, uint32(ax9+ic<<2)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+16))
	aya = base.B2i32(uint32(fp) < uint32(ie))
	if aya == 0 {
		goto iL
	}
iM:
	if uint32(fp) < uint32(ie) {
		goto iN
	}
	wo = wn
iO:
	if uint32(fp) < uint32(ie) {
		goto iP
	}
	wp = ic + 1
iQ:
	if wo != wp {
		wn = wo
		n4 = wp
		goto iK
	}
	goto iF
iL:
	ayb = *(*int32)(unsafe.Add(a, uint32(id)+20))
	if uint32(fp) < uint32(ie+ayb) {
		goto iH
	}
	goto iM
iN:
	wo = ic
	goto iO
iP:
	wp = n4
	goto iQ
iG:
	*(*int32)(unsafe.Add(a, uint32(n2))) = 0
	goto cS
iI:
	n5 = *(*int32)(unsafe.Add(a, uint32(id)+76))
	if n5 != 0 {
		goto iR
	}
iS:
	MG = 0
iT:
	*(*int32)(unsafe.Add(a, uint32(n2))) = MG
	goto iJ
iR:
	n6 = fp - ie
	ayc = *(*int32)(unsafe.Add(a, uint32(id)+72))
	wq = n5
	n7 = 0
iU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = int32(uint32(wq-n7)>>1) + n7
	if uint32(n5) <= uint32(ig) {
		goto iC
	}
	wr = ayc + ig*28
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	ayd = base.B2i32(uint32(n6) < uint32(ws))
	if ayd == 0 {
		goto iV
	}
iW:
	if uint32(n6) < uint32(ws) {
		goto iX
	}
	wt = wq
iY:
	if uint32(n6) < uint32(ws) {
		goto iZ
	}
	wu = ig + 1
i0:
	if wt != wu {
		wq = wt
		n7 = wu
		goto iU
	}
	goto iS
iV:
	aye = *(*int32)(unsafe.Add(a, uint32(wr)+8))
	if uint32(n6) < uint32(aye) {
		MG = wr
		goto iT
	}
	goto iW
iX:
	wt = ig
	goto iY
iZ:
	wu = n7
	goto i0
i1:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
hw:
	if MI == 3 {
		goto i1
	}
	wx = ww & -4
	ayt = 0
	ayu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(wx)))))
	if ayu&1 == ayt {
		ih = wx
		goto X
	}
	ayv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(wx)))))
	ih = ayv & -8
	goto X
hx:
	ayx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(wy)))))
	ob = ayx & -8
	goto hy
hz:
	ayz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ob)))))
	MJ = ayz & -8
	goto hA
hh:
	m.StepsLeft = b - 1
	Fn2526(m, av, D+36)
	a = m.M
	b = m.StepsLeft
	ML = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+57)) = uint8(ML)
	MM = ML
	goto hi
hj:
	baQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(arw))))
	*(*uint32)(unsafe.Add(a, uint32(D)+60)) = uint32(baQ)
	ayH = m.G0
	oc = ayH - 16
	m.G0 = oc
	ayI = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if ayI == 0 {
		goto w
	}
	ii = *(*int32)(unsafe.Add(a, uint32(N)+16))
	MN = -2
	wz = *(*int32)(unsafe.Add(a, uint32(D+60)))
	MO = wz * -480352335
	if uint32(MO) <= 1 {
		goto i2
	}
	od = MO & MN
i3:
	MP = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	wA = int32(uint32(od) >> (uint(MP) % 32))
	MQ = ii + wA<<2
	wB = *(*int32)(unsafe.Add(a, uint32(MQ)))
	if wB == 0 {
		goto w
	}
	MR = 32 - MP
	if ii != 0 {
		goto i4
	}
	MS = 0
i5:
	MT = ii + MS<<2
	if od == wB&-2 {
		goto i6
	}
i7:
	MV = -1
	MW = int32(int64(MV<<(uint(MR)%32)) ^ int64(MV))
	MX = MW & (wA + 1)
	MY = ii + MX<<2
	MZ = *(*int32)(unsafe.Add(a, uint32(MY)))
	if MZ == 0 {
		goto w
	}
	wC = 2
	wD = MX
	wE = MZ
	M0 = MY
i8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if od == wE&-2 {
		goto i9
	}
ja:
	M2 = (wC + wD) & MW
	M3 = ii + M2<<2
	M4 = *(*int32)(unsafe.Add(a, uint32(M3)))
	if M4 != 0 {
		wC = wC + 1
		wD = M2
		wE = M4
		M0 = M3
		goto i8
	}
w:
	m.G0 = oc + 16
	goto hk
i2:
	od = MN
	goto i3
i4:
	MS = int32(1) << (uint(MR) % 32)
	goto i5
cT:
	if uint32(M5) < 2 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(oc)+8)) = base.I64_extend_i32_u(M7) | base.I64_extend_i32_u(M6)<<32
	m.StepsLeft = b - 1
	Fn2560(m, N, oc+8)
	a = m.M
	b = m.StepsLeft
	ayL = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	ayM = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if ayM != 0 {
		goto jb
	}
	oe = 0
jc:
	if uint32(oe) < 5 {
		goto w
	}
	ayN = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if uint32(int32(uint32(oe)>>2)) < uint32(ayN) {
		goto w
	}
	m.StepsLeft = b - 1
	ayO = Fn2497(m, N, int32(uint32(oe)>>1), 0)
	a = m.M
	b = m.StepsLeft
	goto w
i6:
	MU = MT + wA<<3
	ayJ = *(*int32)(unsafe.Add(a, uint32(MU)))
	if ayJ == wz {
		M5 = wB
		M6 = MQ
		M7 = MU
		goto cT
	}
	goto i7
i9:
	M1 = MT + wD<<3
	ayK = *(*int32)(unsafe.Add(a, uint32(M1)))
	if ayK == wz {
		M5 = wE
		M6 = M0
		M7 = M1
		goto cT
	}
	goto ja
jb:
	oe = int32(1) << (uint(32-ayL) % 32)
	goto jc
hn:
	M9 = 1
	ayR = base.I32_div_u_s(M8|2, int32(3))
	wF = M9 << (uint(0-base.I32_clz(ayR-M9)) % 32)
	goto ho
hq:
	bp = oi + 12
jd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ne = bp - 4
	ayY = *(*int32)(unsafe.Add(a, uint32(Ne)))
	*(*int32)(unsafe.Add(a, uint32(bp-12))) = ayY
	wG = 0
	*(*int32)(unsafe.Add(a, uint32(Ne))) = wG
	wH = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = wG
	if wH == wG {
		goto p
	}
	im = *(*int32)(unsafe.Add(a, uint32(wH&-1048576)))
	if im == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = bp
	ayZ = int32(*(*uint8)(unsafe.Add(a, uint32(im)+273)))
	if ayZ != 1 {
		goto p
	}
	ay0 = *(*int32)(unsafe.Add(a, uint32(im)+156))
	if ay0 == bp {
		goto je
	}
	bq = im + 128
	ay1 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if ay1 == 0 {
		goto p
	}
	in = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	Nf = -2
	wI = *(*int32)(unsafe.Add(a, uint32(A+36)))
	Ng = wI * -480352335
	if uint32(Ng) <= 1 {
		goto jf
	}
	oj = Ng & Nf
jg:
	Nh = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	Ni = int32(uint32(oj) >> (uint(Nh) % 32))
	Nj = Ni << 2
	Nk = in + Nj
	wJ = *(*int32)(unsafe.Add(a, uint32(Nk)))
	if wJ == 0 {
		goto p
	}
	Nl = 32 - Nh
	if in != 0 {
		goto jh
	}
	Nm = 0
ji:
	Nn = in + Nm<<2
	if oj == wJ&-2 {
		goto jj
	}
jk:
	No = -1
	Np = int32(int64(No<<(uint(Nl)%32)) ^ int64(No))
	Nq = Np & (Ni + 1)
	Nr = in + Nq<<2
	Ns = *(*int32)(unsafe.Add(a, uint32(Nr)))
	if Ns == 0 {
		goto p
	}
	wK = 2
	wL = Ns
	wM = Nq
	Nt = Nr
jl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if oj == wL&-2 {
		goto jm
	}
jn:
	Nu = (wK + wM) & Np
	Nv = in + Nu<<2
	Nw = *(*int32)(unsafe.Add(a, uint32(Nv)))
	if Nw != 0 {
		wK = wK + 1
		wL = Nw
		wM = Nu
		Nt = Nv
		goto jl
	}
p:
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = wH
	io = bp - 8
	ay9 = m.G0
	fr = ay9 - 16
	m.G0 = fr
	br = *(*int32)(unsafe.Add(a, uint32(io)))
	if br == 0 {
		goto I
	}
	ol = br & -1048576
	aza = *(*int32)(unsafe.Add(a, uint32(ol)))
	if aza != 0 {
		goto I
	}
	wP = *(*int32)(unsafe.Add(a, uint32(ol)+32))
	azb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(wP)+8))))
	if azb == 0 {
		goto I
	}
	azc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ol+int32(uint32(br)>>6)&16380-192)))))
	if int32(uint32(azc)>>(uint(int32(uint32(br)>>3))%32))&1 != 0 {
		goto I
	}
	azd = int32(*(*uint8)(unsafe.Add(a, uint32(wP)+16)))
	if azd == 1 {
		goto jo
	}
jp:
	azi = *(*int32)(unsafe.Add(a, uint32(wP)+4))
	azj = int32(*(*uint8)(unsafe.Add(a, uint32(br&-4096)+4)))
	azk = *(*int32)(unsafe.Add(a, uint32(azj<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, azi, br, azk)
	a = m.M
	b = m.StepsLeft
I:
	wQ = *(*int32)(unsafe.Add(a, uint32(A+36)))
	*(*int32)(unsafe.Add(a, uint32(io))) = wQ
	if wQ == 0 {
		goto cU
	}
	wR = *(*int32)(unsafe.Add(a, uint32(wQ&-1048576)))
	if wR == 0 {
		goto cU
	}
	if br != 0 {
		goto jq
	}
jr:
	*(*int32)(unsafe.Add(a, uint32(fr)+8)) = io
	m.StepsLeft = b - 1
	Fn1422(m, wR, wR+128, fr+8, 20)
	a = m.M
	b = m.StepsLeft
y:
	m.G0 = fr + 16
	NA = *(*int32)(unsafe.Add(a, uint32(ik)+820))
	NB = *(*int32)(unsafe.Add(a, uint32(ik)+824))
	if uint32(bp+4) < uint32(NA+NB<<3) {
		bp = bp + 8
		goto jd
	}
	wS = NB
	NC = NA
	goto hr
je:
	*(*int32)(unsafe.Add(a, uint32(im)+156)) = 0
	goto p
jf:
	oj = Nf
	goto jg
jh:
	Nm = int32(1) << (uint(Nl) % 32)
	goto ji
cV:
	if uint32(wN) < 2 {
		goto p
	}
	if wN&1 != 0 {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(wO))) = 0
jt:
	ay5 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	Ny = 1
	Nz = ay5 - Ny
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = Nz
	ay6 = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	ay7 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if ay7 != 0 {
		goto ju
	}
	ok = 0
jv:
	if base.B2i32(uint32(ok) < 5)|base.B2i32(uint32(int32(uint32(ok)>>2)) < uint32(Nz)) != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ay8 = Fn1135(m, bq, int32(uint32(ok)>>1))
	a = m.M
	b = m.StepsLeft
	goto p
jj:
	ay2 = *(*int32)(unsafe.Add(a, uint32(Nj+Nn)))
	if ay2 == wI {
		wN = wJ
		wO = Nk
		goto cV
	}
	goto jk
jm:
	ay3 = *(*int32)(unsafe.Add(a, uint32(Nn+wM<<2)))
	if ay3 == wI {
		wN = wL
		wO = Nt
		goto cV
	}
	goto jn
js:
	Nx = 1
	*(*int32)(unsafe.Add(a, uint32(wO))) = Nx
	ay4 = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = ay4 + Nx
	goto jt
ju:
	ok = Ny << (uint(32-ay6) % 32)
	goto jv
jo:
	aze = *(*int32)(unsafe.Add(a, uint32(ol)+4))
	azf = *(*int32)(unsafe.Add(a, uint32(aze)+68))
	azg = m.G1
	azh = *(*int32)(unsafe.Add(a, uint32(azg+172)))
	if azf != azh {
		goto I
	}
	goto jp
cU:
	if br == 0 {
		goto y
	}
	ip = *(*int32)(unsafe.Add(a, uint32(br&-1048576)))
	if ip == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(fr)+12)) = io
	azm = int32(*(*uint8)(unsafe.Add(a, uint32(ip)+273)))
	if azm != 1 {
		goto y
	}
	azn = *(*int32)(unsafe.Add(a, uint32(ip)+156))
	if io == azn {
		goto jw
	}
	m.StepsLeft = b - 1
	Fn1413(m, ip+128, fr+12)
	a = m.M
	b = m.StepsLeft
	goto y
jq:
	azl = *(*int32)(unsafe.Add(a, uint32(br&-1048576)))
	if azl != 0 {
		goto y
	}
	goto jr
jw:
	*(*int32)(unsafe.Add(a, uint32(ip)+156)) = 0
	goto y
cW:
	aA0 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+160)))
	if aA0 == 0 {
		goto Z
	}
	aA1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	aA2 = *(*int32)(unsafe.Add(a, uint32(aA1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aA2)+4))
	Pv = *(*int32)(unsafe.Add(a, uint32(aQ)+824))
	if Pv == 0 {
		goto cX
	}
	aA3 = *(*int32)(unsafe.Add(a, uint32(aQ)+820))
	xD = aA3
	Pw = Pv << 3
jx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA4 = *(*int32)(unsafe.Add(a, uint32(xD)))
	aA5 = int32(*(*uint8)(unsafe.Add(a, uint32(aA4)+160)))
	if aA5 != 1 {
		goto jy
	}
	m.StepsLeft = b - 1
	Fn5621(m, aQ+664, aQ)
	a = m.M
	b = m.StepsLeft
Z:
	aBg = *(*int32)(unsafe.Add(a, uint32(aP)))
	aBh = *(*int32)(unsafe.Add(a, uint32(aBg)))
	ci = *(*int32)(unsafe.Add(a, uint32(aBh)+4))
	aBi = *(*int32)(unsafe.Add(a, uint32(ci)+824))
	if aBi != 0 {
		goto cY
	}
	aBj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+840)))
	if aBj != 0 {
		goto cY
	}
	PE = *(*int32)(unsafe.Add(a, uint32(ci)+832))
	if PE&1 == 0 {
		cn = dJ
		co = dK
		cp = dL
		d5 = ft
		cq = ar
		aF = A
		cr = dM
		cs = bY
		ct = dN
		cu = ce
		cv = dO
		cw = dP
		d6 = dQ
		cx = dR
		d7 = aw
		cy = dS
		d8 = dT
		cz = dU
		cA = dV
		cB = dW
		cC = dX
		cD = dY
		dy = e7
		dz = e8
		goto v
	}
	if PE&4 != 0 {
		goto jz
	}
jA:
	*(*int32)(unsafe.Add(a, uint32(ci)+832)) = 0
	m.StepsLeft = b - 1
	Fn6513(m, ci)
	a = m.M
	b = m.StepsLeft
	PG = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	aBl = *(*int32)(unsafe.Add(a, uint32(PG)+720))
	*(*int32)(unsafe.Add(a, uint32(PG)+720)) = aBl - 1
	cn = dJ
	co = dK
	cp = dL
	d5 = ft
	cq = ar
	aF = A
	cr = dM
	cs = bY
	ct = dN
	cu = ce
	cv = dO
	cw = dP
	d6 = dQ
	cx = dR
	d7 = aw
	cy = dS
	d8 = dT
	cz = dU
	cA = dV
	cB = dW
	cC = dX
	cD = dY
	dy = e7
	dz = e8
	goto v
jB:
	aAY = m.G0
	ch = aAY - 1056
	m.G0 = ch
	*(*int32)(unsafe.Add(a, uint32(ch)+16)) = 8483585
	xC = ch + 32
	m.StepsLeft = b - 1
	Fn3720(m, xC, 8452071, ch+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(ch))) = xC
	aAZ = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn973(m, aAZ, 8631474, ch)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = xC
	base.Wasm_trap_unreachable()
	for {
	}
hs:
	ND = wS - 1
	*(*int32)(unsafe.Add(a, uint32(ik)+824)) = ND
	NE = NC + ND<<3
	fs = *(*int32)(unsafe.Add(a, uint32(NE)+4))
	if fs == 0 {
		goto c
	}
	wT = NE + 4
	om = fs & -1048576
	NF = *(*int32)(unsafe.Add(a, uint32(om)))
	if NF == 0 {
		goto jC
	}
	iq = NF
jD:
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = wT
	azx = int32(*(*uint8)(unsafe.Add(a, uint32(iq)+273)))
	if azx != 1 {
		goto c
	}
	azy = *(*int32)(unsafe.Add(a, uint32(iq)+156))
	if wT == azy {
		goto jE
	}
	bs = iq + 128
	azz = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if azz == 0 {
		goto c
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	NI = -2
	wV = *(*int32)(unsafe.Add(a, uint32(A+36)))
	NJ = wV * -480352335
	if uint32(NJ) <= 1 {
		goto jF
	}
	on = NJ & NI
jG:
	NK = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	NL = int32(uint32(on) >> (uint(NK) % 32))
	NM = NL << 2
	NN = ir + NM
	wW = *(*int32)(unsafe.Add(a, uint32(NN)))
	if wW == 0 {
		goto c
	}
	NO = 32 - NK
	if ir != 0 {
		goto jH
	}
	NP = 0
jI:
	NQ = ir + NP<<2
	if on == wW&-2 {
		goto jJ
	}
jK:
	NR = -1
	NS = int32(int64(NR<<(uint(NO)%32)) ^ int64(NR))
	NT = NS & (NL + 1)
	NU = ir + NT<<2
	NV = *(*int32)(unsafe.Add(a, uint32(NU)))
	if NV == 0 {
		goto c
	}
	wX = 2
	wY = NV
	wZ = NT
	NW = NU
jL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if on == wY&-2 {
		goto jM
	}
jN:
	NX = (wX + wZ) & NS
	NY = ir + NX<<2
	NZ = *(*int32)(unsafe.Add(a, uint32(NY)))
	if NZ != 0 {
		wX = wX + 1
		wY = NZ
		wZ = NX
		NW = NY
		goto jL
	}
c:
	op = *(*int32)(unsafe.Add(a, uint32(A)+28))
	ft = *(*int32)(unsafe.Add(a, uint32(A)+16))
	azH = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	if azH&1 != 0 {
		goto jO
	}
	Op = 0
	*(*int32)(unsafe.Add(a, uint32(ft))) = Op
	xa = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Oq = *(*int32)(unsafe.Add(a, uint32(xa)))
	if Oq == Op {
		goto n
	}
	iu = *(*int32)(unsafe.Add(a, uint32(Oq&-1048576)))
	if iu == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = xa
	azT = int32(*(*uint8)(unsafe.Add(a, uint32(iu)+273)))
	if azT != 1 {
		goto n
	}
	azU = *(*int32)(unsafe.Add(a, uint32(iu)+156))
	if xa == azU {
		goto jP
	}
	bu = iu + 128
	azV = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if azV == 0 {
		goto n
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	Or = -2
	xb = *(*int32)(unsafe.Add(a, uint32(A+36)))
	Os = xb * -480352335
	if uint32(Os) <= 1 {
		goto jQ
	}
	os = Os & Or
jR:
	Ot = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	Ou = int32(uint32(os) >> (uint(Ot) % 32))
	Ov = Ou << 2
	Ow = iv + Ov
	xc = *(*int32)(unsafe.Add(a, uint32(Ow)))
	if xc == 0 {
		goto n
	}
	Ox = 32 - Ot
	if iv != 0 {
		goto jS
	}
	Oy = 0
jT:
	Oz = iv + Oy<<2
	if os == xc&-2 {
		goto jU
	}
jV:
	OA = -1
	OB = int32(int64(OA<<(uint(Ox)%32)) ^ int64(OA))
	OC = OB & (Ou + 1)
	OD = iv + OC<<2
	OE = *(*int32)(unsafe.Add(a, uint32(OD)))
	if OE == 0 {
		goto n
	}
	xd = 2
	xe = OE
	xf = OC
	OF = OD
jW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if os == xe&-2 {
		goto jX
	}
jY:
	OG = (xd + xf) & OB
	OH = iv + OG<<2
	OI = *(*int32)(unsafe.Add(a, uint32(OH)))
	if OI != 0 {
		xd = xd + 1
		xe = OI
		xf = OG
		OF = OH
		goto jW
	}
n:
	az3 = *(*int32)(unsafe.Add(a, uint32(op)+20))
	OM = 1
	*(*int32)(unsafe.Add(a, uint32(op)+20)) = az3 - OM
	*(*uint8)(unsafe.Add(a, uint32(A)+33)) = uint8(OM)
	ON = *(*int32)(unsafe.Add(a, uint32(ar)+56))
	if ON == 0 {
		goto cZ
	}
	az4 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	OO = int32(4) << (uint(32-az4) % 32)
	if OO == 0 {
		goto cZ
	}
	base.MemoryFill(m, ON, int32(0), OO)
cZ:
	*(*int64)(unsafe.Add(a, uint32(ar)+60)) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	az5 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+24)))
	if fu != 0 {
		goto jZ
	}
	OP = 0
j0:
	xi = OP << 2
	xj = fu + xi
	ou = xj + xi
	if fu == 0 {
		goto j1
	}
	az6 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1 < uint32(az6) {
		ov = fu
		iw = xj
		goto aK
	}
	fv = fu + 4
j2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xk = fv + xi
	if uint32(ou) <= uint32(xk) {
		ov = fv
		iw = xk
		goto aK
	}
	az7 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if uint32(az7) < 2 {
		fv = fv + 4
		goto j2
	}
	ov = fv
	iw = xk
aK:
	if iw != ou {
		goto j3
	}
j4:
	Pd = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if Pd == 0 {
		goto cW
	}
	G = Pd
j5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Pe = *(*int32)(unsafe.Add(a, uint32(G)+16))
	Pf = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aAj = *(*int32)(unsafe.Add(a, uint32(Pf)))
	aAk = *(*int32)(unsafe.Add(a, uint32(aAj)+20))
	m.StepsLeft = b - 1
	aAl = m.T0[aAk].(func(*base.Module, int32) int32)(m, Pf)
	a = m.M
	b = m.StepsLeft
	aAm = *(*int32)(unsafe.Add(a, uint32(aP)))
	aAn = *(*int32)(unsafe.Add(a, uint32(aAm)))
	aAo = *(*int32)(unsafe.Add(a, uint32(aAn)+4))
	if aAl != aAo {
		goto c0
	}
	oz = *(*int32)(unsafe.Add(a, uint32(G)+16))
	Pg = *(*int32)(unsafe.Add(a, uint32(G)))
	xv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	Ph = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if Ph != 0 {
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(Pg)+84)) = oz
j7:
	Pi = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if oz != 0 {
		goto j8
	}
	*(*int32)(unsafe.Add(a, uint32(Pg)+88)) = Pi
j9:
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = 0
	oA = *(*int32)(unsafe.Add(a, uint32(G)+24))
	Pj = *(*int32)(unsafe.Add(a, uint32(G)+8))
	Pk = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if Pk != 0 {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(Pj)+4)) = oA
kb:
	Pl = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if oA != 0 {
		goto kc
	}
	*(*int32)(unsafe.Add(a, uint32(Pj)+8)) = Pl
kd:
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = 0
	Pm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aAp = *(*int32)(unsafe.Add(a, uint32(Pm)))
	aAq = *(*int32)(unsafe.Add(a, uint32(aAp)+8))
	m.StepsLeft = b - 1
	aAr = m.T0[aAq].(func(*base.Module, int32) int32)(m, Pm)
	a = m.M
	b = m.StepsLeft
	aAs = m.G0
	fx = aAs - 16
	m.G0 = fx
	cf = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if cf == 0 {
		goto z
	}
	xw = G + 12
	oB = cf & -1048576
	Pn = *(*int32)(unsafe.Add(a, uint32(oB)))
	if Pn == 0 {
		goto ke
	}
	iz = Pn
kf:
	*(*int32)(unsafe.Add(a, uint32(fx)+8)) = xw
	aAD = int32(*(*uint8)(unsafe.Add(a, uint32(iz)+273)))
	if aAD != 1 {
		goto z
	}
	aAE = *(*int32)(unsafe.Add(a, uint32(iz)+156))
	if xw == aAE {
		goto kg
	}
	m.StepsLeft = b - 1
	Fn1413(m, iz+128, fx+8)
	a = m.M
	b = m.StepsLeft
z:
	cg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if cg == 0 {
		goto A
	}
	xz = G + 4
	oC = cg & -1048576
	Pq = *(*int32)(unsafe.Add(a, uint32(oC)))
	if Pq == 0 {
		goto kh
	}
	iA = Pq
ki:
	*(*int32)(unsafe.Add(a, uint32(fx)+12)) = xz
	aAP = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+273)))
	if aAP != 1 {
		goto A
	}
	aAQ = *(*int32)(unsafe.Add(a, uint32(iA)+156))
	if xz == aAQ {
		goto kj
	}
	m.StepsLeft = b - 1
	Fn1413(m, iA+128, fx+12)
	a = m.M
	b = m.StepsLeft
A:
	m.G0 = fx + 16
	Pt = aAr & -1048576
	aAR = *(*int32)(unsafe.Add(a, uint32(Pt)))
	if aAR == 0 {
		goto kk
	}
kl:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	aAV = *(*int32)(unsafe.Add(a, uint32(xv)+4))
	if aAV != 0 {
		goto c0
	}
	aAW = *(*int32)(unsafe.Add(a, uint32(xv)))
	aAX = *(*int32)(unsafe.Add(a, uint32(aAW)+16))
	m.StepsLeft = b - 1
	m.T0[aAX].(func(*base.Module, int32, int32))(m, xv, bY)
	a = m.M
	b = m.StepsLeft
c0:
	if Pe != 0 {
		G = Pe
		goto j5
	}
	goto cW
jC:
	wU = *(*int32)(unsafe.Add(a, uint32(om)+32))
	azo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(wU)+8))))
	if azo == 0 {
		goto c
	}
	azp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(om+int32(uint32(fs)>>6)&16380-192)))))
	if int32(uint32(azp)>>(uint(int32(uint32(fs)>>3))%32))&1 != 0 {
		goto c
	}
	azq = int32(*(*uint8)(unsafe.Add(a, uint32(wU)+16)))
	if azq == 1 {
		goto km
	}
kn:
	azu = *(*int32)(unsafe.Add(a, uint32(wU)+4))
	azv = int32(*(*uint8)(unsafe.Add(a, uint32(fs&-4096)+4)))
	azw = *(*int32)(unsafe.Add(a, uint32(azv<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, azu, fs, azw)
	a = m.M
	b = m.StepsLeft
	NG = *(*int32)(unsafe.Add(a, uint32(wT)))
	if NG == 0 {
		goto c
	}
	NH = *(*int32)(unsafe.Add(a, uint32(NG&-1048576)))
	if NH == 0 {
		goto c
	}
	iq = NH
	goto jD
km:
	azr = *(*int32)(unsafe.Add(a, uint32(om)+4))
	azs = *(*int32)(unsafe.Add(a, uint32(azr)+68))
	azt = *(*int32)(unsafe.Add(a, uint32(ce)))
	if azs != azt {
		goto c
	}
	goto kn
jE:
	*(*int32)(unsafe.Add(a, uint32(iq)+156)) = 0
	goto c
jF:
	on = NI
	goto jG
jH:
	NP = int32(1) << (uint(NO) % 32)
	goto jI
c1:
	if uint32(w0) < 2 {
		goto c
	}
	if w0&1 != 0 {
		goto ko
	}
	*(*int32)(unsafe.Add(a, uint32(w1))) = 0
kp:
	azD = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	N1 = 1
	N2 = azD - N1
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = N2
	azE = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	azF = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if azF != 0 {
		goto kq
	}
	oo = 0
kr:
	if base.B2i32(uint32(oo) < 5)|base.B2i32(uint32(int32(uint32(oo)>>2)) < uint32(N2)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	azG = Fn1135(m, bs, int32(uint32(oo)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
jJ:
	azA = *(*int32)(unsafe.Add(a, uint32(NM+NQ)))
	if azA == wV {
		w0 = wW
		w1 = NN
		goto c1
	}
	goto jK
jM:
	azB = *(*int32)(unsafe.Add(a, uint32(NQ+wZ<<2)))
	if azB == wV {
		w0 = wY
		w1 = NW
		goto c1
	}
	goto jN
ko:
	N0 = 1
	*(*int32)(unsafe.Add(a, uint32(w1))) = N0
	azC = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = azC + N0
	goto kp
kq:
	oo = N1 << (uint(32-azE) % 32)
	goto kr
jO:
	*(*int32)(unsafe.Add(a, uint32(ft))) = 1
	w2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	N3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	if N3 == 0 {
		goto q
	}
	is = *(*int32)(unsafe.Add(a, uint32(N3&-1048576)))
	if is == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = w2
	azI = int32(*(*uint8)(unsafe.Add(a, uint32(is)+273)))
	if azI != 1 {
		goto q
	}
	azJ = *(*int32)(unsafe.Add(a, uint32(is)+156))
	if w2 == azJ {
		goto ks
	}
	bt = is + 128
	azK = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if azK == 0 {
		goto q
	}
	it = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	N4 = -2
	w3 = *(*int32)(unsafe.Add(a, uint32(A+36)))
	N5 = w3 * -480352335
	if uint32(N5) <= 1 {
		goto kt
	}
	oq = N5 & N4
ku:
	N6 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	N7 = int32(uint32(oq) >> (uint(N6) % 32))
	N8 = N7 << 2
	N9 = it + N8
	w4 = *(*int32)(unsafe.Add(a, uint32(N9)))
	if w4 == 0 {
		goto q
	}
	Oa = 32 - N6
	if it != 0 {
		goto kv
	}
	Ob = 0
kw:
	Oc = it + Ob<<2
	if oq == w4&-2 {
		goto kx
	}
ky:
	Od = -1
	Oe = int32(int64(Od<<(uint(Oa)%32)) ^ int64(Od))
	Of = Oe & (N7 + 1)
	Og = it + Of<<2
	Oh = *(*int32)(unsafe.Add(a, uint32(Og)))
	if Oh == 0 {
		goto q
	}
	w5 = 2
	w6 = Oh
	w7 = Of
	Oi = Og
kz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if oq == w6&-2 {
		goto kA
	}
kB:
	Oj = (w5 + w7) & Oe
	Ok = it + Oj<<2
	Ol = *(*int32)(unsafe.Add(a, uint32(Ok)))
	if Ol != 0 {
		w5 = w5 + 1
		w6 = Ol
		w7 = Oj
		Oi = Ok
		goto kz
	}
q:
	azS = *(*int32)(unsafe.Add(a, uint32(op)+24))
	*(*int32)(unsafe.Add(a, uint32(op)+24)) = azS + 1
	goto n
ks:
	*(*int32)(unsafe.Add(a, uint32(is)+156)) = 0
	goto q
kt:
	oq = N4
	goto ku
kv:
	Ob = int32(1) << (uint(Oa) % 32)
	goto kw
c2:
	if uint32(w8) < 2 {
		goto q
	}
	if w8&1 != 0 {
		goto kC
	}
	*(*int32)(unsafe.Add(a, uint32(w9))) = 0
kD:
	azO = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	On = 1
	Oo = azO - On
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = Oo
	azP = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	azQ = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if azQ != 0 {
		goto kE
	}
	or = 0
kF:
	if base.B2i32(uint32(or) < 5)|base.B2i32(uint32(int32(uint32(or)>>2)) < uint32(Oo)) != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	azR = Fn1135(m, bt, int32(uint32(or)>>1))
	a = m.M
	b = m.StepsLeft
	goto q
kx:
	azL = *(*int32)(unsafe.Add(a, uint32(N8+Oc)))
	if azL == w3 {
		w8 = w4
		w9 = N9
		goto c2
	}
	goto ky
kA:
	azM = *(*int32)(unsafe.Add(a, uint32(Oc+w7<<2)))
	if azM == w3 {
		w8 = w6
		w9 = Oi
		goto c2
	}
	goto kB
kC:
	Om = 1
	*(*int32)(unsafe.Add(a, uint32(w9))) = Om
	azN = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = azN + Om
	goto kD
kE:
	or = On << (uint(32-azP) % 32)
	goto kF
jP:
	*(*int32)(unsafe.Add(a, uint32(iu)+156)) = 0
	goto n
jQ:
	os = Or
	goto jR
jS:
	Oy = int32(1) << (uint(Ox) % 32)
	goto jT
c3:
	if uint32(xg) < 2 {
		goto n
	}
	if xg&1 != 0 {
		goto kG
	}
	*(*int32)(unsafe.Add(a, uint32(xh))) = 0
kH:
	azZ = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	OK = 1
	OL = azZ - OK
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = OL
	az0 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	az1 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if az1 != 0 {
		goto kI
	}
	ot = 0
kJ:
	if base.B2i32(uint32(ot) < 5)|base.B2i32(uint32(int32(uint32(ot)>>2)) < uint32(OL)) != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	az2 = Fn1135(m, bu, int32(uint32(ot)>>1))
	a = m.M
	b = m.StepsLeft
	goto n
jU:
	azW = *(*int32)(unsafe.Add(a, uint32(Ov+Oz)))
	if azW == xb {
		xg = xc
		xh = Ow
		goto c3
	}
	goto jV
jX:
	azX = *(*int32)(unsafe.Add(a, uint32(Oz+xf<<2)))
	if azX == xb {
		xg = xe
		xh = OF
		goto c3
	}
	goto jY
kG:
	OJ = 1
	*(*int32)(unsafe.Add(a, uint32(xh))) = OJ
	azY = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = azY + OJ
	goto kH
kI:
	ot = OK << (uint(32-az0) % 32)
	goto kJ
jZ:
	OP = int32(1) << (uint(32-az5) % 32)
	goto j0
j1:
	ov = 0
	iw = xj
	goto aK
j3:
	OQ = ov
	xl = iw
kK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az8 = *(*int32)(unsafe.Add(a, uint32(xl)))
	az9 = *(*int32)(unsafe.Add(a, uint32(az8)))
	aAa = *(*int32)(unsafe.Add(a, uint32(az9&-1048576)+32))
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = aAa
	xm = A + 36
	aAb = m.G0
	F = aAb - 32
	m.G0 = F
	OR = -2
	OS = *(*int32)(unsafe.Add(a, uint32(xm)))
	OT = OS * -480352335
	if uint32(OT) <= 1 {
		goto kL
	}
	fw = OT & OR
kM:
	xn = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if xn == 0 {
		goto kN
	}
	arx = *(*int64)(unsafe.Add(a, uint32(aw)))
	OU = base.I32_wrap_i64(arx) & 255
	OV = int32(uint32(fw) >> (uint(OU) % 32))
	OW = 2
	ow = xn + OV<<(uint(OW)%32)
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = ow
	OX = 32 - OU
	OY = ow + int32(1)<<(uint(OX)%32)<<(uint(OW)%32)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = OY
	xo = *(*int32)(unsafe.Add(a, uint32(ow)))
	if xo == 0 {
		goto kO
	}
	if xo&-2 != fw {
		goto c4
	}
	aAc = *(*int32)(unsafe.Add(a, uint32(OY)))
	if aAc != OS {
		goto c4
	}
	baS = *(*int64)(unsafe.Add(a, uint32(F)+24))
	nd = baS
c5:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = fw
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = nd
	if base.I32_wrap_i64(nd) == 0 {
		goto c6
	}
	O9 = 1
	aAg = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(nd)>>32)))))
	if uint32(O9) < uint32(aAg) {
		Pa = O9
		goto kP
	}
c6:
	m.StepsLeft = b - 1
	aAh = Fn1536(m, aw, F+8, xm)
	a = m.M
	b = m.StepsLeft
	Pa = aAh
kP:
	m.G0 = F + 32
	if Pa == 0 {
		goto jB
	}
	Pb = 4
	iy = xl + Pb
	oy = OQ + Pb
kQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ou) <= uint32(iy) {
		goto kR
	}
	Pc = 4
	aAi = *(*int32)(unsafe.Add(a, uint32(oy)))
	if uint32(aAi) < 2 {
		iy = iy + Pc
		oy = oy + Pc
		goto kQ
	}
kR:
	if iy != ou {
		OQ = oy
		xl = iy
		goto kK
	}
	goto j4
kL:
	fw = OR
	goto kM
kN:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = fw
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	goto c6
kO:
	baR = *(*int64)(unsafe.Add(a, uint32(F)+24))
	nd = baR
	goto c5
c4:
	OZ = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+8)) = uint8(OZ)
	O0 = -1
	baT = *(*int64)(unsafe.Add(a, uint32(F)+8))
	O1 = ow
	xp = xo
	xq = 1
	xr = xn
	O2 = OZ
	O3 = OV
	Jb = arx
	Jc = baT
kS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O4 = F + 8
	if O2 != 0 {
		xs = O4
		ix = xr
		tf = Jb
		tg = Jc
		xt = 1
		goto c7
	}
	if xp == 1 {
		goto kT
	}
	*(*int32)(unsafe.Add(a, uint32(O1))) = xp | 1
	baV = *(*int64)(unsafe.Add(a, uint32(aw)))
	aAd = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	xs = F + 24
	ix = aAd
	tf = baV
	tg = Jc
	xt = 0
c7:
	O5 = (xq + O3) & int32(int64(O0<<(uint(OX)%32))^int64(O0))
	ox = ix + O5<<2
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = ox
	if ix != 0 {
		goto kU
	}
	O6 = 0
kV:
	O7 = ox + O6<<2
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = O7
	xu = *(*int32)(unsafe.Add(a, uint32(ox)))
	if xu != 0 {
		goto kW
	}
	O8 = xs
kX:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = tg
	baW = *(*int64)(unsafe.Add(a, uint32(O8)))
	nd = baW
	goto c5
kT:
	baU = *(*int64)(unsafe.Add(a, uint32(F)+24))
	xs = O4
	ix = xr
	tf = Jb
	tg = baU
	xt = 1
	goto c7
kU:
	O6 = int32(1) << (uint(32-base.I32_wrap_i64(tf)&255) % 32)
	goto kV
c8:
	O1 = ox
	xp = xu
	xq = xq + 1
	xr = ix
	O2 = xt
	O3 = O5
	Jb = tf
	Jc = tg
	goto kS
kW:
	if xu&-2 != fw {
		goto c8
	}
	aAe = *(*int32)(unsafe.Add(a, uint32(O7)))
	aAf = *(*int32)(unsafe.Add(a, uint32(xm)))
	if aAe != aAf {
		goto c8
	}
	O8 = F + 24
	goto kX
j6:
	*(*int32)(unsafe.Add(a, uint32(Ph)+16)) = oz
	goto j7
j8:
	*(*int32)(unsafe.Add(a, uint32(oz)+20)) = Pi
	goto j9
ka:
	*(*int32)(unsafe.Add(a, uint32(Pk)+24)) = oA
	goto kb
kc:
	*(*int32)(unsafe.Add(a, uint32(oA)+28)) = Pl
	goto kd
ke:
	xx = *(*int32)(unsafe.Add(a, uint32(oB)+32))
	aAt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(xx)+8))))
	if aAt == 0 {
		goto z
	}
	aAu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(oB+int32(uint32(cf)>>6)&16380-192)))))
	if int32(uint32(aAu)>>(uint(int32(uint32(cf)>>3))%32))&1 != 0 {
		xy = cf
		goto c9
	}
	aAv = int32(*(*uint8)(unsafe.Add(a, uint32(xx)+16)))
	if aAv == 1 {
		goto kY
	}
kZ:
	aAA = *(*int32)(unsafe.Add(a, uint32(xx)+4))
	aAB = int32(*(*uint8)(unsafe.Add(a, uint32(cf&-4096)+4)))
	aAC = *(*int32)(unsafe.Add(a, uint32(aAB<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, aAA, cf, aAC)
	a = m.M
	b = m.StepsLeft
	Po = *(*int32)(unsafe.Add(a, uint32(xw)))
	if Po == 0 {
		goto z
	}
	xy = Po
c9:
	Pp = *(*int32)(unsafe.Add(a, uint32(xy&-1048576)))
	if Pp == 0 {
		goto z
	}
	iz = Pp
	goto kf
kY:
	aAw = *(*int32)(unsafe.Add(a, uint32(oB)+4))
	aAx = *(*int32)(unsafe.Add(a, uint32(aAw)+68))
	aAy = m.G1
	aAz = *(*int32)(unsafe.Add(a, uint32(aAy+172)))
	if aAx != aAz {
		xy = cf
		goto c9
	}
	goto kZ
kg:
	*(*int32)(unsafe.Add(a, uint32(iz)+156)) = 0
	goto z
kh:
	xA = *(*int32)(unsafe.Add(a, uint32(oC)+32))
	aAF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(xA)+8))))
	if aAF == 0 {
		goto A
	}
	aAG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(oC+int32(uint32(cg)>>6)&16380-192)))))
	if int32(uint32(aAG)>>(uint(int32(uint32(cg)>>3))%32))&1 != 0 {
		xB = cg
		goto da
	}
	aAH = int32(*(*uint8)(unsafe.Add(a, uint32(xA)+16)))
	if aAH == 1 {
		goto k0
	}
k1:
	aAM = *(*int32)(unsafe.Add(a, uint32(xA)+4))
	aAN = int32(*(*uint8)(unsafe.Add(a, uint32(cg&-4096)+4)))
	aAO = *(*int32)(unsafe.Add(a, uint32(aAN<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, aAM, cg, aAO)
	a = m.M
	b = m.StepsLeft
	Pr = *(*int32)(unsafe.Add(a, uint32(xz)))
	if Pr == 0 {
		goto A
	}
	xB = Pr
da:
	Ps = *(*int32)(unsafe.Add(a, uint32(xB&-1048576)))
	if Ps == 0 {
		goto A
	}
	iA = Ps
	goto ki
k0:
	aAI = *(*int32)(unsafe.Add(a, uint32(oC)+4))
	aAJ = *(*int32)(unsafe.Add(a, uint32(aAI)+68))
	aAK = m.G1
	aAL = *(*int32)(unsafe.Add(a, uint32(aAK+172)))
	if aAJ != aAL {
		xB = cg
		goto da
	}
	goto k1
kj:
	*(*int32)(unsafe.Add(a, uint32(iA)+156)) = 0
	goto A
kk:
	Pu = *(*int32)(unsafe.Add(a, uint32(Pt)+32))
	aAS = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	if aAS == 5 {
		goto k2
	}
k3:
	aAU = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Pu)+48)), base.Ui32(int32(32))))
	goto kl
k2:
	aAT = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Pu)+56)), base.Ui32(int32(32))))
	goto k3
cX:
	aA6 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aA7 = *(*int32)(unsafe.Add(a, uint32(aA6)+708))
	if aA7 != 0 {
		goto Z
	}
	aA8 = *(*int32)(unsafe.Add(a, uint32(aQ)+796))
	if aA8 == 0 {
		goto Z
	}
	aA9 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = aA9
	xE = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+44)) = uint8(xE)
	m.StepsLeft = b - 1
	Fn6653(m, A+36)
	a = m.M
	b = m.StepsLeft
	Pz = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	aBa = *(*int32)(unsafe.Add(a, uint32(Pz)+2312))
	*(*int32)(unsafe.Add(a, uint32(Pz)+2312)) = aBa - xE
	fy = *(*int32)(unsafe.Add(a, uint32(aQ)+864))
	aBb = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+856)))
	if fy != 0 {
		goto k4
	}
	PA = 0
k5:
	xF = PA << 2
	xG = fy + xF
	oD = xG + xF
	if fy == 0 {
		goto k6
	}
	aBc = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1 < uint32(aBc) {
		oE = fy
		iB = xG
		goto aL
	}
	fz = fy + 4
k7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xH = fz + xF
	if uint32(oD) <= uint32(xH) {
		oE = fz
		iB = xH
		goto aL
	}
	aBd = *(*int32)(unsafe.Add(a, uint32(fz)))
	if uint32(aBd) < 2 {
		fz = fz + 4
		goto k7
	}
	oE = fz
	iB = xH
aL:
	if iB != oD {
		goto k8
	}
k9:
	*(*int32)(unsafe.Add(a, uint32(aQ)+796)) = 0
	goto Z
jy:
	Px = 8
	Py = Pw - Px
	if Py != 0 {
		xD = xD + Px
		Pw = Py
		goto jx
	}
	goto cX
k4:
	PA = xE << (uint(32-aBb) % 32)
	goto k5
k6:
	oE = 0
	iB = xG
	goto aL
k8:
	PB = oE
	xI = iB
la:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aBe = *(*int32)(unsafe.Add(a, uint32(xI)))
	*(*int32)(unsafe.Add(a, uint32(aBe)+160)) = 0
	PC = 4
	iC = xI + PC
	oF = PB + PC
lb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(oD) <= uint32(iC) {
		goto lc
	}
	PD = 4
	aBf = *(*int32)(unsafe.Add(a, uint32(oF)))
	if uint32(aBf) < 2 {
		iC = iC + PD
		oF = oF + PD
		goto lb
	}
lc:
	if iC != oD {
		PB = oF
		xI = iC
		goto la
	}
	goto k9
cY:
	xJ = 2
	m.StepsLeft = b - 1
	Fn5499(m, ci, xJ)
	a = m.M
	b = m.StepsLeft
	aBm = *(*int32)(unsafe.Add(a, uint32(aP)))
	aBn = *(*int32)(unsafe.Add(a, uint32(aBm)))
	aBo = *(*int32)(unsafe.Add(a, uint32(aBn)+4))
	m.StepsLeft = b - 1
	Fn5499(m, aBo, 8)
	a = m.M
	b = m.StepsLeft
	aBp = *(*int32)(unsafe.Add(a, uint32(aP)))
	aBq = *(*int32)(unsafe.Add(a, uint32(aBp)))
	bv = *(*int32)(unsafe.Add(a, uint32(aBq)+4))
	aBr = *(*int32)(unsafe.Add(a, uint32(bv)+832))
	xK = 4
	m.StepsLeft = b - 1
	Fn5499(m, bv, xK)
	a = m.M
	b = m.StepsLeft
	aBs = *(*int32)(unsafe.Add(a, uint32(bv)+832))
	PH = aBs & xK
	if int32(uint32(aBr&xK)>>(uint(xJ)%32)) == int32(uint32(PH)>>(uint(xJ)%32)) {
		goto aa
	}
	if PH != 0 {
		goto ld
	}
	PL = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	aBx = *(*int32)(unsafe.Add(a, uint32(PL)+724))
	*(*int32)(unsafe.Add(a, uint32(PL)+724)) = aBx - 1
	aBy = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+832)))
	if aBy&4 != 0 {
		goto aa
	}
	aBz = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if aBz&1 != 0 {
		goto aa
	}
	aBA = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	aBB = m.G0
	O = aBB - 32
	m.G0 = O
	cj = *(*int32)(unsafe.Add(a, uint32(aBA)+1316))
	if cj != 0 {
		goto le
	}
lf:
	P5 = 32
	m.G0 = O + P5
	aCp = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	aCq = m.G0
	P = aCq - P5
	m.G0 = P
	cl = *(*int32)(unsafe.Add(a, uint32(aCp)+1320))
	if cl != 0 {
		goto lg
	}
lh:
	m.G0 = P + 32
aa:
	cn = dJ
	co = dK
	cp = dL
	d5 = ft
	cq = ar
	aF = A
	cr = dM
	cs = bY
	ct = dN
	cu = ce
	cv = dO
	cw = dP
	d6 = dQ
	cx = dR
	d7 = aw
	cy = dS
	d8 = dT
	cz = dU
	cA = dV
	cB = dW
	cC = dX
	cD = dY
	dy = e7
	dz = e8
	goto v
jz:
	PF = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	aBk = *(*int32)(unsafe.Add(a, uint32(PF)+724))
	*(*int32)(unsafe.Add(a, uint32(PF)+724)) = aBk - 1
	goto jA
ld:
	aBt = m.G1
	aBu = *(*int32)(unsafe.Add(a, uint32(aBt+172)))
	PI = *(*int32)(unsafe.Add(a, uint32(aBu)+132))
	if PI != 0 {
		goto li
	}
lj:
	PK = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	aBw = *(*int32)(unsafe.Add(a, uint32(PK)+724))
	*(*int32)(unsafe.Add(a, uint32(PK)+724)) = aBw + 1
	goto aa
li:
	oG = PI
lk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aBv = int32(*(*uint8)(unsafe.Add(a, uint32(oG)+34)))
	if aBv == 0 {
		goto ll
	}
lm:
	PJ = *(*int32)(unsafe.Add(a, uint32(oG)+8))
	if PJ != 0 {
		oG = PJ
		goto lk
	}
	goto lj
ll:
	*(*int32)(unsafe.Add(a, uint32(oG)+52)) = 255
	goto lm
le:
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+24))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ck
	aBC = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+16)))
	if ck != 0 {
		goto ln
	}
	oH = 0
lo:
	iD = ck + oH<<2
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = iD
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = iD
	oI = iD + oH<<3
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = oI
	if ck == 0 {
		goto lp
	}
	aBD = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1 < uint32(aBD) {
		xL = ck
		oJ = iD
		goto db
	}
	iE = oH<<2 + ck + 8
	iF = ck + 4
lq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(oI) <= uint32(iE) {
		goto lr
	}
	aBE = *(*int32)(unsafe.Add(a, uint32(iF)))
	if uint32(aBE) < 2 {
		iE = iE + 8
		iF = iF + 4
		goto lq
	}
lr:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = iF
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = iE
	xL = iF
	oJ = iE
db:
	aBF = 0
	*(*uint16)(unsafe.Add(a, uint32(O)+28)) = uint16(aBF)
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = cj + 16
	if oJ != oI {
		goto ls
	}
lt:
	m.StepsLeft = b - 1
	Fn3843(m, O+8)
	a = m.M
	b = m.StepsLeft
	goto lf
ln:
	oH = int32(1) << (uint(32-aBC) % 32)
	goto lo
lp:
	xL = 0
	oJ = iD
	goto db
ls:
	dZ = xL
	iG = oJ
	oK = oI
lu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(iG)))
	PM = d0 & -1048576
	aBG = *(*int32)(unsafe.Add(a, uint32(PM)+32))
	aBH = *(*int32)(unsafe.Add(a, uint32(aBG)+12))
	if aBH != 4 {
		goto dc
	}
	PN = PM - -64
	aBI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(PN+int32(uint32(d0)>>6)&16380-256)))))
	PO = int32(uint32(d0) >> 3)
	if int32(uint32(aBI)>>(uint(PO)%32))&1 != 0 {
		goto dc
	}
	PP = 1
	PQ = PO&131071 + PP
	aBJ = 0
	aBK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(PN+int32(uint32(PQ)>>3)&32764-256)))))
	if int32(uint32(aBK)>>(uint(PQ)%32))&PP == aBJ {
		oN = dZ
		oO = iG
		fA = oK
		goto aM
	}
dc:
	aBL = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	aBM = *(*int32)(unsafe.Add(a, uint32(aBL)))
	aBN = *(*int32)(unsafe.Add(a, uint32(aBM)))
	aBO = *(*int32)(unsafe.Add(a, uint32(aBN)+4))
	if aBO != bv {
		oN = dZ
		oO = iG
		fA = oK
		goto aM
	}
	PR = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if PR&3 == 0 {
		goto lv
	}
lw:
	aBQ = *(*int32)(unsafe.Add(a, uint32(d0)+44))
	*(*int32)(unsafe.Add(a, uint32(d0)+44)) = aBQ & -1025
	aBR = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if aBR&1 != 0 {
		goto lx
	}
	PX = 0
	*(*int32)(unsafe.Add(a, uint32(dZ))) = PX
	oM = *(*int32)(unsafe.Add(a, uint32(O)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(oM)+4))
	*(*int32)(unsafe.Add(a, uint32(oM)+4)) = PX
	if iJ != 0 {
		goto ly
	}
lz:
	d2 = *(*int32)(unsafe.Add(a, uint32(oM)))
	if d2 == 0 {
		goto ab
	}
	iK = d2 & -1048576
	aB8 = *(*int32)(unsafe.Add(a, uint32(iK)))
	if aB8 == 0 {
		goto lA
	}
	aB9 = *(*int32)(unsafe.Add(a, uint32(d2-8)))
	P1 = aB9 & -4
lB:
	aCa = *(*int32)(unsafe.Add(a, uint32(P1)))
	aCb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aCa)+8))))
	if aCb == 0 {
		goto ab
	}
	aCc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iK+int32(uint32(d2)>>6)&16380-192)))))
	if int32(uint32(aCc)>>(uint(int32(uint32(d2)>>3))%32))&1 != 0 {
		goto ab
	}
	P2 = *(*int32)(unsafe.Add(a, uint32(iK)+32))
	aCd = int32(*(*uint8)(unsafe.Add(a, uint32(P2)+16)))
	if aCd == 1 {
		goto lC
	}
lD:
	aCi = *(*int32)(unsafe.Add(a, uint32(P2)+4))
	aCj = int32(*(*uint8)(unsafe.Add(a, uint32(d2&-4096)+4)))
	aCk = *(*int32)(unsafe.Add(a, uint32(aCj<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, aCi, d2, aCk)
	a = m.M
	b = m.StepsLeft
ab:
	P3 = oM
lE:
	aCl = *(*int32)(unsafe.Add(a, uint32(cj)+28))
	P4 = 1
	*(*int32)(unsafe.Add(a, uint32(cj)+28)) = aCl - P4
	*(*uint8)(unsafe.Add(a, uint32(O)+29)) = uint8(P4)
	aCm = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aCn = *(*int32)(unsafe.Add(a, uint32(O)+16))
	oN = aCm
	oO = P3
	fA = aCn
aM:
	iL = oN + 4
	fB = oO + 8
lF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = iL
	if uint32(fA) <= uint32(fB) {
		goto lG
	}
	aCo = *(*int32)(unsafe.Add(a, uint32(iL)))
	if uint32(aCo) < 2 {
		iL = iL + 4
		fB = fB + 8
		goto lF
	}
lG:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = fB
	if fB != fA {
		dZ = iL
		iG = fB
		oK = fA
		goto lu
	}
	goto lt
lv:
	aBP = *(*int32)(unsafe.Add(a, uint32(PR)+24))
	if aBP != 0 {
		oN = dZ
		oO = iG
		fA = oK
		goto aM
	}
	goto lw
lx:
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 1
	oL = *(*int32)(unsafe.Add(a, uint32(O)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(oL)+4))
	*(*int32)(unsafe.Add(a, uint32(oL)+4)) = 0
	if iH != 0 {
		goto lH
	}
lI:
	d1 = *(*int32)(unsafe.Add(a, uint32(oL)))
	if d1 == 0 {
		goto ac
	}
	iI = d1 & -1048576
	aBT = *(*int32)(unsafe.Add(a, uint32(iI)))
	if aBT == 0 {
		goto lJ
	}
	aBU = *(*int32)(unsafe.Add(a, uint32(d1-8)))
	PV = aBU & -4
lK:
	aBV = *(*int32)(unsafe.Add(a, uint32(PV)))
	aBW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aBV)+8))))
	if aBW == 0 {
		goto ac
	}
	aBX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iI+int32(uint32(d1)>>6)&16380-192)))))
	if int32(uint32(aBX)>>(uint(int32(uint32(d1)>>3))%32))&1 != 0 {
		goto ac
	}
	PW = *(*int32)(unsafe.Add(a, uint32(iI)+32))
	aBY = int32(*(*uint8)(unsafe.Add(a, uint32(PW)+16)))
	if aBY == 1 {
		goto lL
	}
lM:
	aB3 = *(*int32)(unsafe.Add(a, uint32(PW)+4))
	aB4 = int32(*(*uint8)(unsafe.Add(a, uint32(d1&-4096)+4)))
	aB5 = *(*int32)(unsafe.Add(a, uint32(aB4<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, aB3, d1, aB5)
	a = m.M
	b = m.StepsLeft
ac:
	aB6 = *(*int32)(unsafe.Add(a, uint32(cj)+32))
	*(*int32)(unsafe.Add(a, uint32(cj)+32)) = aB6 + 1
	P3 = oL
	goto lE
lH:
	PS = *(*int32)(unsafe.Add(a, uint32(iH)+24))
	if PS != 0 {
		goto lN
	}
lO:
	PT = *(*int32)(unsafe.Add(a, uint32(iH)+12))
	if PT != 16 {
		goto lP
	}
lQ:
	PU = *(*int32)(unsafe.Add(a, uint32(iH)))
	if PU != 16 {
		goto lR
	}
lS:
	m.StepsLeft = b - 1
	Fn1062(m, iH)
	a = m.M
	b = m.StepsLeft
	goto lI
lN:
	m.StepsLeft = b - 1
	aBS = Fn3870(m, PS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aBS)
	a = m.M
	b = m.StepsLeft
	goto lO
lP:
	m.StepsLeft = b - 1
	Fn1062(m, PT)
	a = m.M
	b = m.StepsLeft
	goto lQ
lR:
	m.StepsLeft = b - 1
	Fn1062(m, PU)
	a = m.M
	b = m.StepsLeft
	goto lS
lJ:
	PV = iI + 32
	goto lK
lL:
	aBZ = *(*int32)(unsafe.Add(a, uint32(iI)+4))
	aB0 = *(*int32)(unsafe.Add(a, uint32(aBZ)+68))
	aB1 = m.G1
	aB2 = *(*int32)(unsafe.Add(a, uint32(aB1+172)))
	if aB0 != aB2 {
		goto ac
	}
	goto lM
ly:
	PY = *(*int32)(unsafe.Add(a, uint32(iJ)+24))
	if PY != 0 {
		goto lT
	}
lU:
	PZ = *(*int32)(unsafe.Add(a, uint32(iJ)+12))
	if PZ != 16 {
		goto lV
	}
lW:
	P0 = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if P0 != 16 {
		goto lX
	}
lY:
	m.StepsLeft = b - 1
	Fn1062(m, iJ)
	a = m.M
	b = m.StepsLeft
	goto lz
lT:
	m.StepsLeft = b - 1
	aB7 = Fn3870(m, PY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aB7)
	a = m.M
	b = m.StepsLeft
	goto lU
lV:
	m.StepsLeft = b - 1
	Fn1062(m, PZ)
	a = m.M
	b = m.StepsLeft
	goto lW
lX:
	m.StepsLeft = b - 1
	Fn1062(m, P0)
	a = m.M
	b = m.StepsLeft
	goto lY
lA:
	P1 = iK + 32
	goto lB
lC:
	aCe = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	aCf = *(*int32)(unsafe.Add(a, uint32(aCe)+68))
	aCg = m.G1
	aCh = *(*int32)(unsafe.Add(a, uint32(aCg+172)))
	if aCf != aCh {
		goto ab
	}
	goto lD
lg:
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+24))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cm
	aCr = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+16)))
	if cm != 0 {
		goto lZ
	}
	oP = 0
l0:
	iM = cm + oP<<2
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = iM
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = iM
	oQ = iM + oP*12
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = oQ
	if cm == 0 {
		goto l1
	}
	aCs = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1 < uint32(aCs) {
		xM = cm
		oR = iM
		goto dd
	}
	iN = oP<<2 + cm + 12
	iO = cm + 4
l2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(oQ) <= uint32(iN) {
		goto l3
	}
	aCt = *(*int32)(unsafe.Add(a, uint32(iO)))
	if uint32(aCt) < 2 {
		iN = iN + 12
		iO = iO + 4
		goto l2
	}
l3:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = iO
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = iN
	xM = iO
	oR = iN
dd:
	aCu = 0
	*(*uint16)(unsafe.Add(a, uint32(P)+28)) = uint16(aCu)
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = cl + 16
	if oR != oQ {
		goto l4
	}
l5:
	m.StepsLeft = b - 1
	Fn3845(m, P+8)
	a = m.M
	b = m.StepsLeft
	goto lh
lZ:
	oP = int32(1) << (uint(32-aCr) % 32)
	goto l0
l1:
	xM = 0
	oR = iM
	goto dd
l4:
	aCv = m.G1
	P6 = aCv + 172
	fC = xM
	oS = oR
	xN = oQ
l6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	P7 = oT & -1048576
	aCw = *(*int32)(unsafe.Add(a, uint32(P7)+32))
	aCx = *(*int32)(unsafe.Add(a, uint32(aCw)+12))
	if aCx != 4 {
		goto de
	}
	P8 = P7 - -64
	aCy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P8+int32(uint32(oT)>>6)&16380-256)))))
	P9 = int32(uint32(oT) >> 3)
	if int32(uint32(aCy)>>(uint(P9)%32))&1 != 0 {
		goto de
	}
	Qa = 1
	Qb = P9&131071 + Qa
	aCz = 0
	aCA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P8+int32(uint32(Qb)>>3)&32764-256)))))
	if int32(uint32(aCA)>>(uint(Qb)%32))&Qa == aCz {
		xO = fC
		xP = oS
		iR = xN
		goto df
	}
de:
	aCB = *(*int32)(unsafe.Add(a, uint32(oT)+12))
	aCC = *(*int32)(unsafe.Add(a, uint32(aCB)))
	aCD = *(*int32)(unsafe.Add(a, uint32(aCC)))
	aCE = *(*int32)(unsafe.Add(a, uint32(aCD)+4))
	if aCE != bv {
		xO = fC
		xP = oS
		iR = xN
		goto df
	}
	aCF = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if aCF&1 != 0 {
		goto l7
	}
	Qf = 0
	*(*int32)(unsafe.Add(a, uint32(fC))) = Qf
	fD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if d4 == Qf {
		fE = fD
		goto J
	}
	iQ = d4 & -1048576
	aCT = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if aCT == 0 {
		goto l8
	}
	aCU = *(*int32)(unsafe.Add(a, uint32(d4-8)))
	Qg = aCU & -4
l9:
	aCV = *(*int32)(unsafe.Add(a, uint32(Qg)))
	aCW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aCV)+8))))
	if aCW == 0 {
		fE = fD
		goto J
	}
	aCX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iQ+int32(uint32(d4)>>6)&16380-192)))))
	if int32(uint32(aCX)>>(uint(int32(uint32(d4)>>3))%32))&1 != 0 {
		fE = fD
		goto J
	}
	Qh = *(*int32)(unsafe.Add(a, uint32(iQ)+32))
	aCY = int32(*(*uint8)(unsafe.Add(a, uint32(Qh)+16)))
	if aCY == 1 {
		goto ma
	}
mb:
	aC2 = *(*int32)(unsafe.Add(a, uint32(Qh)+4))
	aC3 = int32(*(*uint8)(unsafe.Add(a, uint32(d4&-4096)+4)))
	aC4 = *(*int32)(unsafe.Add(a, uint32(aC3<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, aC2, d4, aC4)
	a = m.M
	b = m.StepsLeft
	fE = fD
J:
	aC5 = *(*int32)(unsafe.Add(a, uint32(cl)+28))
	Qi = 1
	*(*int32)(unsafe.Add(a, uint32(cl)+28)) = aC5 - Qi
	*(*uint8)(unsafe.Add(a, uint32(P)+29)) = uint8(Qi)
	aC6 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	aC7 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	xO = aC6
	xP = fE
	iR = aC7
df:
	iS = xO + 4
	fF = xP + 12
mc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = iS
	if uint32(iR) <= uint32(fF) {
		goto md
	}
	aC8 = *(*int32)(unsafe.Add(a, uint32(iS)))
	if uint32(aC8) < 2 {
		iS = iS + 4
		fF = fF + 12
		goto mc
	}
md:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = fF
	if fF != iR {
		fC = iS
		oS = fF
		xN = iR
		goto l6
	}
	goto l5
l7:
	*(*int32)(unsafe.Add(a, uint32(fC))) = 1
	Qc = *(*int32)(unsafe.Add(a, uint32(P)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(Qc)))
	if d3 == 0 {
		goto ad
	}
	iP = d3 & -1048576
	aCG = *(*int32)(unsafe.Add(a, uint32(iP)))
	if aCG == 0 {
		goto me
	}
	aCH = *(*int32)(unsafe.Add(a, uint32(d3-8)))
	Qd = aCH & -4
mf:
	aCI = *(*int32)(unsafe.Add(a, uint32(Qd)))
	aCJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aCI)+8))))
	if aCJ == 0 {
		goto ad
	}
	aCK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iP+int32(uint32(d3)>>6)&16380-192)))))
	if int32(uint32(aCK)>>(uint(int32(uint32(d3)>>3))%32))&1 != 0 {
		goto ad
	}
	Qe = *(*int32)(unsafe.Add(a, uint32(iP)+32))
	aCL = int32(*(*uint8)(unsafe.Add(a, uint32(Qe)+16)))
	if aCL == 1 {
		goto mg
	}
mh:
	aCP = *(*int32)(unsafe.Add(a, uint32(Qe)+4))
	aCQ = int32(*(*uint8)(unsafe.Add(a, uint32(d3&-4096)+4)))
	aCR = *(*int32)(unsafe.Add(a, uint32(aCQ<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, aCP, d3, aCR)
	a = m.M
	b = m.StepsLeft
ad:
	aCS = *(*int32)(unsafe.Add(a, uint32(cl)+32))
	*(*int32)(unsafe.Add(a, uint32(cl)+32)) = aCS + 1
	fE = Qc
	goto J
me:
	Qd = iP + 32
	goto mf
mg:
	aCM = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	aCN = *(*int32)(unsafe.Add(a, uint32(aCM)+68))
	aCO = *(*int32)(unsafe.Add(a, uint32(P6)))
	if aCN != aCO {
		goto ad
	}
	goto mh
l8:
	Qg = iQ + 32
	goto l9
ma:
	aCZ = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	aC0 = *(*int32)(unsafe.Add(a, uint32(aCZ)+68))
	aC1 = *(*int32)(unsafe.Add(a, uint32(P6)))
	if aC0 != aC1 {
		fE = fD
		goto J
	}
	goto mb
gz:
	aDb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Qo = *(*int32)(unsafe.Add(a, uint32(r)+136))
	if Qo != 0 {
		goto mi
	}
mj:
	*(*int32)(unsafe.Add(a, uint32(r)+136)) = 0
	QP = *(*int32)(unsafe.Add(a, uint32(r)+152))
	if QP != 0 {
		goto mk
	}
ml:
	Rg = 0
	*(*int32)(unsafe.Add(a, uint32(r)+152)) = Rg
	Rh = *(*int32)(unsafe.Add(a, uint32(bw)))
	i0 = *(*int32)(unsafe.Add(a, uint32(Rh)+112))
	Ri = *(*int32)(unsafe.Add(a, uint32(i0)+676))
	if Ri == Rg {
		i2 = i0
		goto dg
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(r)+188))
	i1 = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if x7|(i1|base.B2i32(Ri == r)) == 0 {
		i2 = i0
		goto dg
	}
	if x7 != 0 {
		goto mm
	}
	*(*int32)(unsafe.Add(a, uint32(i0)+676)) = i1
mn:
	Rj = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if i1 != 0 {
		goto mo
	}
	*(*int32)(unsafe.Add(a, uint32(i0)+680)) = Rj
mp:
	*(*int64)(unsafe.Add(a, uint32(r)+184)) = 0
	aDO = *(*int32)(unsafe.Add(a, uint32(Rh)+112))
	i2 = aDO
dg:
	Rk = *(*int32)(unsafe.Add(a, uint32(i2)+684))
	if Rk == 0 {
		goto dh
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(r)+196))
	i3 = *(*int32)(unsafe.Add(a, uint32(r)+192))
	if x8|(i3|base.B2i32(Rk == r)) == 0 {
		goto dh
	}
	if x8 != 0 {
		goto mq
	}
	*(*int32)(unsafe.Add(a, uint32(i2)+684)) = i3
mr:
	Rl = *(*int32)(unsafe.Add(a, uint32(r)+196))
	if i3 != 0 {
		goto ms
	}
	*(*int32)(unsafe.Add(a, uint32(i2)+688)) = Rl
mt:
	*(*int64)(unsafe.Add(a, uint32(r)+192)) = 0
dh:
	m.StepsLeft = b - 1
	aDP = Fn11112(m, r+760, 25395320)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aDQ = Fn11112(m, r+672, 25395372)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aDR = Fn11112(m, r+584, 25395424)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aDS = Fn11112(m, r+496, 25395476)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aDT = Fn11112(m, r+408, 25395528)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aDU = Fn11112(m, r+320, 25395580)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aDV = Fn11112(m, r+232, 25395632)
	a = m.M
	b = m.StepsLeft
	pa = *(*int32)(unsafe.Add(a, uint32(r)+216))
	if pa != 0 {
		goto mu
	}
mv:
	yi = *(*int32)(unsafe.Add(a, uint32(r)+148))
	RO = *(*int32)(unsafe.Add(a, uint32(r)+152))
	if RO != 0 {
		goto mw
	}
	yr = yi
mx:
	if yr != 32 {
		goto my
	}
mz:
	ys = *(*int32)(unsafe.Add(a, uint32(r)+132))
	Se = *(*int32)(unsafe.Add(a, uint32(r)+136))
	if Se != 0 {
		goto mA
	}
	yB = ys
mB:
	if yB != 32 {
		goto mC
	}
mD:
	SE = *(*int32)(unsafe.Add(a, uint32(r)+112))
	if SE != 0 {
		goto mE
	}
mF:
	fR = *(*int32)(unsafe.Add(a, uint32(r)+72))
	if fR == 0 {
		goto l
	}
	yC = r + 72
	fS = fR & -1048576
	SF = *(*int32)(unsafe.Add(a, uint32(fS)))
	if SF == 0 {
		goto mG
	}
	ja = SF
mH:
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = yC
	aE9 = int32(*(*uint8)(unsafe.Add(a, uint32(ja)+273)))
	if aE9 != 1 {
		goto l
	}
	aFa = *(*int32)(unsafe.Add(a, uint32(ja)+156))
	if yC == aFa {
		goto mI
	}
	bC = ja + 128
	aFb = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if aFb == 0 {
		goto l
	}
	jb = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	SI = -2
	yF = *(*int32)(unsafe.Add(a, uint32(E+36)))
	SJ = yF * -480352335
	if uint32(SJ) <= 1 {
		goto mJ
	}
	pk = SJ & SI
mK:
	SK = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	SL = int32(uint32(pk) >> (uint(SK) % 32))
	SM = SL << 2
	SN = jb + SM
	yG = *(*int32)(unsafe.Add(a, uint32(SN)))
	if yG == 0 {
		goto l
	}
	SO = 32 - SK
	if jb != 0 {
		goto mL
	}
	SP = 0
mM:
	SQ = jb + SP<<2
	if pk == yG&-2 {
		goto mN
	}
mO:
	SR = -1
	SS = int32(int64(SR<<(uint(SO)%32)) ^ int64(SR))
	ST = SS & (SL + 1)
	SU = jb + ST<<2
	SV = *(*int32)(unsafe.Add(a, uint32(SU)))
	if SV == 0 {
		goto l
	}
	yH = 2
	yI = SV
	yJ = ST
	SW = SU
mP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pk == yI&-2 {
		goto mQ
	}
mR:
	SX = (yH + yJ) & SS
	SY = jb + SX<<2
	SZ = *(*int32)(unsafe.Add(a, uint32(SY)))
	if SZ != 0 {
		yH = yH + 1
		yI = SZ
		yJ = SX
		SW = SY
		goto mP
	}
l:
	S3 = *(*int32)(unsafe.Add(a, uint32(r)+56))
	if S3 != 0 {
		goto mS
	}
mT:
	yM = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if yM != 0 {
		goto mU
	}
mV:
	fT = *(*int32)(unsafe.Add(a, uint32(iV)))
	if fT == 0 {
		goto m
	}
	fU = fT & -1048576
	Tu = *(*int32)(unsafe.Add(a, uint32(fU)))
	if Tu == 0 {
		goto mW
	}
	je = Tu
mX:
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = iV
	aFG = int32(*(*uint8)(unsafe.Add(a, uint32(je)+273)))
	if aFG != 1 {
		goto m
	}
	aFH = *(*int32)(unsafe.Add(a, uint32(je)+156))
	if iV == aFH {
		goto mY
	}
	bE = je + 128
	aFI = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if aFI == 0 {
		goto m
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	Tx = -2
	yX = *(*int32)(unsafe.Add(a, uint32(E+36)))
	Ty = yX * -480352335
	if uint32(Ty) <= 1 {
		goto mZ
	}
	pp = Ty & Tx
m0:
	Tz = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	TA = int32(uint32(pp) >> (uint(Tz) % 32))
	TB = TA << 2
	TC = jf + TB
	yY = *(*int32)(unsafe.Add(a, uint32(TC)))
	if yY == 0 {
		goto m
	}
	TD = 32 - Tz
	if jf != 0 {
		goto m1
	}
	TE = 0
m2:
	TF = jf + TE<<2
	if pp == yY&-2 {
		goto m3
	}
m4:
	TG = -1
	TH = int32(int64(TG<<(uint(TD)%32)) ^ int64(TG))
	TI = TH & (TA + 1)
	TJ = jf + TI<<2
	TK = *(*int32)(unsafe.Add(a, uint32(TJ)))
	if TK == 0 {
		goto m
	}
	yZ = 2
	y0 = TK
	y1 = TI
	TL = TJ
m5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pp == y0&-2 {
		goto m6
	}
m7:
	TM = (yZ + y1) & TH
	TN = jf + TM<<2
	TO = *(*int32)(unsafe.Add(a, uint32(TN)))
	if TO != 0 {
		yZ = yZ + 1
		y0 = TO
		y1 = TM
		TL = TN
		goto m5
	}
m:
	aFQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aFQ != 0 {
		goto di
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if y4 == r {
		goto di
	}
	aFR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(aFR))) = y4
	aFS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(y4)+4)) = aFS
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(r))) = r
di:
	TS = aDb & -1048576
	aFT = *(*int32)(unsafe.Add(a, uint32(TS)))
	if aFT == 0 {
		goto m8
	}
m9:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto gA
mi:
	Qp = *(*int32)(unsafe.Add(a, uint32(r)+132))
	fH = Qp
na:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	if fI == 0 {
		goto d
	}
	o4 = fI & -1048576
	Qq = *(*int32)(unsafe.Add(a, uint32(o4)))
	if Qq == 0 {
		goto nb
	}
	iW = Qq
nc:
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = fH
	aDl = int32(*(*uint8)(unsafe.Add(a, uint32(iW)+273)))
	if aDl != 1 {
		goto d
	}
	aDm = *(*int32)(unsafe.Add(a, uint32(iW)+156))
	if aDm == fH {
		goto nd
	}
	bx = iW + 128
	aDn = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if aDn == 0 {
		goto d
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	Qt = -2
	xS = *(*int32)(unsafe.Add(a, uint32(E+36)))
	Qu = xS * -480352335
	if uint32(Qu) <= 1 {
		goto ne
	}
	o5 = Qu & Qt
nf:
	Qv = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	Qw = int32(uint32(o5) >> (uint(Qv) % 32))
	Qx = Qw << 2
	Qy = iX + Qx
	xT = *(*int32)(unsafe.Add(a, uint32(Qy)))
	if xT == 0 {
		goto d
	}
	Qz = 32 - Qv
	if iX != 0 {
		goto ng
	}
	QA = 0
nh:
	QB = iX + QA<<2
	if o5 == xT&-2 {
		goto ni
	}
nj:
	QC = -1
	QD = int32(int64(QC<<(uint(Qz)%32)) ^ int64(QC))
	QE = QD & (Qw + 1)
	QF = iX + QE<<2
	QG = *(*int32)(unsafe.Add(a, uint32(QF)))
	if QG == 0 {
		goto d
	}
	xU = 2
	xV = QG
	xW = QE
	QH = QF
nk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o5 == xV&-2 {
		goto nl
	}
nm:
	QI = (xU + xW) & QD
	QJ = iX + QI<<2
	QK = *(*int32)(unsafe.Add(a, uint32(QJ)))
	if QK != 0 {
		xU = xU + 1
		xV = QK
		xW = QI
		QH = QJ
		goto nk
	}
d:
	QO = fH + 32
	if uint32(QO) < uint32(Qp+Qo<<5) {
		fH = QO
		goto na
	}
	goto mj
nb:
	xR = *(*int32)(unsafe.Add(a, uint32(o4)+32))
	aDc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(xR)+8))))
	if aDc == 0 {
		goto d
	}
	aDd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o4+int32(uint32(fI)>>6)&16380-192)))))
	if int32(uint32(aDd)>>(uint(int32(uint32(fI)>>3))%32))&1 != 0 {
		goto d
	}
	aDe = int32(*(*uint8)(unsafe.Add(a, uint32(xR)+16)))
	if aDe == 1 {
		goto nn
	}
no:
	aDi = *(*int32)(unsafe.Add(a, uint32(xR)+4))
	aDj = int32(*(*uint8)(unsafe.Add(a, uint32(fI&-4096)+4)))
	aDk = *(*int32)(unsafe.Add(a, uint32(aDj<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, aDi, fI, aDk)
	a = m.M
	b = m.StepsLeft
	Qr = *(*int32)(unsafe.Add(a, uint32(fH)))
	if Qr == 0 {
		goto d
	}
	Qs = *(*int32)(unsafe.Add(a, uint32(Qr&-1048576)))
	if Qs == 0 {
		goto d
	}
	iW = Qs
	goto nc
nn:
	aDf = *(*int32)(unsafe.Add(a, uint32(o4)+4))
	aDg = *(*int32)(unsafe.Add(a, uint32(aDf)+68))
	aDh = *(*int32)(unsafe.Add(a, uint32(bw)))
	if aDg != aDh {
		goto d
	}
	goto no
nd:
	*(*int32)(unsafe.Add(a, uint32(iW)+156)) = 0
	goto d
ne:
	o5 = Qt
	goto nf
ng:
	QA = int32(1) << (uint(Qz) % 32)
	goto nh
dj:
	if uint32(xX) < 2 {
		goto d
	}
	if xX&1 != 0 {
		goto np
	}
	*(*int32)(unsafe.Add(a, uint32(xY))) = 0
nq:
	aDr = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	QM = 1
	QN = aDr - QM
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = QN
	aDs = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	aDt = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if aDt != 0 {
		goto nr
	}
	o6 = 0
ns:
	if base.B2i32(uint32(o6) < 5)|base.B2i32(uint32(int32(uint32(o6)>>2)) < uint32(QN)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aDu = Fn1135(m, bx, int32(uint32(o6)>>1))
	a = m.M
	b = m.StepsLeft
	goto d
ni:
	aDo = *(*int32)(unsafe.Add(a, uint32(Qx+QB)))
	if aDo == xS {
		xX = xT
		xY = Qy
		goto dj
	}
	goto nj
nl:
	aDp = *(*int32)(unsafe.Add(a, uint32(QB+xW<<2)))
	if aDp == xS {
		xX = xV
		xY = QH
		goto dj
	}
	goto nm
np:
	QL = 1
	*(*int32)(unsafe.Add(a, uint32(xY))) = QL
	aDq = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = aDq + QL
	goto nq
nr:
	o6 = QM << (uint(32-aDs) % 32)
	goto ns
mk:
	QQ = *(*int32)(unsafe.Add(a, uint32(r)+148))
	fJ = QQ
nt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if fK == 0 {
		goto e
	}
	o7 = fK & -1048576
	QR = *(*int32)(unsafe.Add(a, uint32(o7)))
	if QR == 0 {
		goto nu
	}
	iY = QR
nv:
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = fJ
	aDE = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+273)))
	if aDE != 1 {
		goto e
	}
	aDF = *(*int32)(unsafe.Add(a, uint32(iY)+156))
	if aDF == fJ {
		goto nw
	}
	by = iY + 128
	aDG = *(*int32)(unsafe.Add(a, uint32(by)+12))
	if aDG == 0 {
		goto e
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(by)+8))
	QU = -2
	x0 = *(*int32)(unsafe.Add(a, uint32(E+36)))
	QV = x0 * -480352335
	if uint32(QV) <= 1 {
		goto nx
	}
	o8 = QV & QU
ny:
	QW = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	QX = int32(uint32(o8) >> (uint(QW) % 32))
	QY = QX << 2
	QZ = iZ + QY
	x1 = *(*int32)(unsafe.Add(a, uint32(QZ)))
	if x1 == 0 {
		goto e
	}
	Q0 = 32 - QW
	if iZ != 0 {
		goto nz
	}
	Q1 = 0
nA:
	Q2 = iZ + Q1<<2
	if o8 == x1&-2 {
		goto nB
	}
nC:
	Q3 = -1
	Q4 = int32(int64(Q3<<(uint(Q0)%32)) ^ int64(Q3))
	Q5 = Q4 & (QX + 1)
	Q6 = iZ + Q5<<2
	Q7 = *(*int32)(unsafe.Add(a, uint32(Q6)))
	if Q7 == 0 {
		goto e
	}
	x2 = 2
	x3 = Q7
	x4 = Q5
	Q8 = Q6
nD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o8 == x3&-2 {
		goto nE
	}
nF:
	Q9 = (x2 + x4) & Q4
	Ra = iZ + Q9<<2
	Rb = *(*int32)(unsafe.Add(a, uint32(Ra)))
	if Rb != 0 {
		x2 = x2 + 1
		x3 = Rb
		x4 = Q9
		Q8 = Ra
		goto nD
	}
e:
	Rf = fJ + 32
	if uint32(Rf) < uint32(QQ+QP<<5) {
		fJ = Rf
		goto nt
	}
	goto ml
nu:
	xZ = *(*int32)(unsafe.Add(a, uint32(o7)+32))
	aDv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(xZ)+8))))
	if aDv == 0 {
		goto e
	}
	aDw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o7+int32(uint32(fK)>>6)&16380-192)))))
	if int32(uint32(aDw)>>(uint(int32(uint32(fK)>>3))%32))&1 != 0 {
		goto e
	}
	aDx = int32(*(*uint8)(unsafe.Add(a, uint32(xZ)+16)))
	if aDx == 1 {
		goto nG
	}
nH:
	aDB = *(*int32)(unsafe.Add(a, uint32(xZ)+4))
	aDC = int32(*(*uint8)(unsafe.Add(a, uint32(fK&-4096)+4)))
	aDD = *(*int32)(unsafe.Add(a, uint32(aDC<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, aDB, fK, aDD)
	a = m.M
	b = m.StepsLeft
	QS = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if QS == 0 {
		goto e
	}
	QT = *(*int32)(unsafe.Add(a, uint32(QS&-1048576)))
	if QT == 0 {
		goto e
	}
	iY = QT
	goto nv
nG:
	aDy = *(*int32)(unsafe.Add(a, uint32(o7)+4))
	aDz = *(*int32)(unsafe.Add(a, uint32(aDy)+68))
	aDA = *(*int32)(unsafe.Add(a, uint32(bw)))
	if aDz != aDA {
		goto e
	}
	goto nH
nw:
	*(*int32)(unsafe.Add(a, uint32(iY)+156)) = 0
	goto e
nx:
	o8 = QU
	goto ny
nz:
	Q1 = int32(1) << (uint(Q0) % 32)
	goto nA
dk:
	if uint32(x5) < 2 {
		goto e
	}
	if x5&1 != 0 {
		goto nI
	}
	*(*int32)(unsafe.Add(a, uint32(x6))) = 0
nJ:
	aDK = *(*int32)(unsafe.Add(a, uint32(by)+12))
	Rd = 1
	Re = aDK - Rd
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = Re
	aDL = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	aDM = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if aDM != 0 {
		goto nK
	}
	o9 = 0
nL:
	if base.B2i32(uint32(o9) < 5)|base.B2i32(uint32(int32(uint32(o9)>>2)) < uint32(Re)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aDN = Fn1135(m, by, int32(uint32(o9)>>1))
	a = m.M
	b = m.StepsLeft
	goto e
nB:
	aDH = *(*int32)(unsafe.Add(a, uint32(QY+Q2)))
	if aDH == x0 {
		x5 = x1
		x6 = QZ
		goto dk
	}
	goto nC
nE:
	aDI = *(*int32)(unsafe.Add(a, uint32(Q2+x4<<2)))
	if aDI == x0 {
		x5 = x3
		x6 = Q8
		goto dk
	}
	goto nF
nI:
	Rc = 1
	*(*int32)(unsafe.Add(a, uint32(x6))) = Rc
	aDJ = *(*int32)(unsafe.Add(a, uint32(by)+16))
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = aDJ + Rc
	goto nJ
nK:
	o9 = Rd << (uint(32-aDL) % 32)
	goto nL
mm:
	*(*int32)(unsafe.Add(a, uint32(x7)+184)) = i1
	goto mn
mo:
	*(*int32)(unsafe.Add(a, uint32(i1)+188)) = Rj
	goto mp
mq:
	*(*int32)(unsafe.Add(a, uint32(x8)+192)) = i3
	goto mr
ms:
	*(*int32)(unsafe.Add(a, uint32(i3)+196)) = Rl
	goto mt
mu:
	aDW = int32(*(*uint8)(unsafe.Add(a, uint32(r)+208)))
	Rm = 32 - aDW
	Rn = int32(1) << (uint(Rm) % 32)
	x9 = pa
	Ro = Rn
	fL = pa + Rn<<2 + 4
nM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aDX = *(*int32)(unsafe.Add(a, uint32(x9)))
	if uint32(aDX) < 2 {
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	if fM == 0 {
		goto a
	}
	pb = fM & -1048576
	Rp = *(*int32)(unsafe.Add(a, uint32(pb)))
	if Rp == 0 {
		goto nN
	}
	i4 = Rp
nO:
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = fL
	aD7 = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+273)))
	if aD7 != 1 {
		goto a
	}
	aD8 = *(*int32)(unsafe.Add(a, uint32(i4)+156))
	if aD8 == fL {
		goto nP
	}
	bz = i4 + 128
	aD9 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	if aD9 == 0 {
		goto a
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	Rs = -2
	yb = *(*int32)(unsafe.Add(a, uint32(E+36)))
	Rt = yb * -480352335
	if uint32(Rt) <= 1 {
		goto nQ
	}
	pc = Rt & Rs
nR:
	Ru = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	Rv = int32(uint32(pc) >> (uint(Ru) % 32))
	Rw = Rv << 2
	Rx = i5 + Rw
	yc = *(*int32)(unsafe.Add(a, uint32(Rx)))
	if yc == 0 {
		goto a
	}
	Ry = 32 - Ru
	if i5 != 0 {
		goto nS
	}
	Rz = 0
nT:
	RA = i5 + Rz<<2
	if pc == yc&-2 {
		goto nU
	}
nV:
	RB = -1
	RC = int32(int64(RB<<(uint(Ry)%32)) ^ int64(RB))
	RD = RC & (Rv + 1)
	RE = i5 + RD<<2
	RF = *(*int32)(unsafe.Add(a, uint32(RE)))
	if RF == 0 {
		goto a
	}
	yd = 2
	ye = RF
	yf = RD
	RG = RE
nW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pc == ye&-2 {
		goto nX
	}
nY:
	RH = (yd + yf) & RC
	RI = i5 + RH<<2
	RJ = *(*int32)(unsafe.Add(a, uint32(RI)))
	if RJ != 0 {
		yd = yd + 1
		ye = RJ
		yf = RH
		RG = RI
		goto nW
	}
a:
	RN = Ro - 1
	if RN != 0 {
		x9 = x9 + 4
		Ro = RN
		fL = fL + 8
		goto nM
	}
	aEh = *(*int32)(unsafe.Add(a, uint32(r)+200))
	aEi = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aEh)+48)), base.Ui32(int32(12)<<(uint(Rm)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, pa)
	a = m.M
	b = m.StepsLeft
	goto mv
nN:
	ya = *(*int32)(unsafe.Add(a, uint32(pb)+32))
	aDY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ya)+8))))
	if aDY == 0 {
		goto a
	}
	aDZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(pb+int32(uint32(fM)>>6)&16380-192)))))
	if int32(uint32(aDZ)>>(uint(int32(uint32(fM)>>3))%32))&1 != 0 {
		goto a
	}
	aD0 = int32(*(*uint8)(unsafe.Add(a, uint32(ya)+16)))
	if aD0 == 1 {
		goto nZ
	}
n0:
	aD4 = *(*int32)(unsafe.Add(a, uint32(ya)+4))
	aD5 = int32(*(*uint8)(unsafe.Add(a, uint32(fM&-4096)+4)))
	aD6 = *(*int32)(unsafe.Add(a, uint32(aD5<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, aD4, fM, aD6)
	a = m.M
	b = m.StepsLeft
	Rq = *(*int32)(unsafe.Add(a, uint32(fL)))
	if Rq == 0 {
		goto a
	}
	Rr = *(*int32)(unsafe.Add(a, uint32(Rq&-1048576)))
	if Rr == 0 {
		goto a
	}
	i4 = Rr
	goto nO
nZ:
	aD1 = *(*int32)(unsafe.Add(a, uint32(pb)+4))
	aD2 = *(*int32)(unsafe.Add(a, uint32(aD1)+68))
	aD3 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if aD2 != aD3 {
		goto a
	}
	goto n0
nP:
	*(*int32)(unsafe.Add(a, uint32(i4)+156)) = 0
	goto a
nQ:
	pc = Rs
	goto nR
nS:
	Rz = int32(1) << (uint(Ry) % 32)
	goto nT
dl:
	if uint32(yg) < 2 {
		goto a
	}
	if yg&1 != 0 {
		goto n1
	}
	*(*int32)(unsafe.Add(a, uint32(yh))) = 0
n2:
	aEd = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	RL = 1
	RM = aEd - RL
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = RM
	aEe = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	aEf = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if aEf != 0 {
		goto n3
	}
	pd = 0
n4:
	if base.B2i32(uint32(pd) < 5)|base.B2i32(uint32(int32(uint32(pd)>>2)) < uint32(RM)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aEg = Fn1135(m, bz, int32(uint32(pd)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
nU:
	aEa = *(*int32)(unsafe.Add(a, uint32(Rw+RA)))
	if aEa == yb {
		yg = yc
		yh = Rx
		goto dl
	}
	goto nV
nX:
	aEb = *(*int32)(unsafe.Add(a, uint32(RA+yf<<2)))
	if aEb == yb {
		yg = ye
		yh = RG
		goto dl
	}
	goto nY
n1:
	RK = 1
	*(*int32)(unsafe.Add(a, uint32(yh))) = RK
	aEc = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = aEc + RK
	goto n2
n3:
	pd = RL << (uint(32-aEe) % 32)
	goto n4
mw:
	fN = yi
n5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	if fO == 0 {
		goto f
	}
	pe = fO & -1048576
	RP = *(*int32)(unsafe.Add(a, uint32(pe)))
	if RP == 0 {
		goto n6
	}
	i6 = RP
n7:
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = fN
	aEs = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+273)))
	if aEs != 1 {
		goto f
	}
	aEt = *(*int32)(unsafe.Add(a, uint32(i6)+156))
	if aEt == fN {
		goto n8
	}
	bA = i6 + 128
	aEu = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if aEu == 0 {
		goto f
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	RS = -2
	yk = *(*int32)(unsafe.Add(a, uint32(E+36)))
	RT = yk * -480352335
	if uint32(RT) <= 1 {
		goto n9
	}
	pf = RT & RS
oa:
	RU = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	RV = int32(uint32(pf) >> (uint(RU) % 32))
	RW = RV << 2
	RX = i7 + RW
	yl = *(*int32)(unsafe.Add(a, uint32(RX)))
	if yl == 0 {
		goto f
	}
	RY = 32 - RU
	if i7 != 0 {
		goto ob
	}
	RZ = 0
oc:
	R0 = i7 + RZ<<2
	if pf == yl&-2 {
		goto od
	}
oe:
	R1 = -1
	R2 = int32(int64(R1<<(uint(RY)%32)) ^ int64(R1))
	R3 = R2 & (RV + 1)
	R4 = i7 + R3<<2
	R5 = *(*int32)(unsafe.Add(a, uint32(R4)))
	if R5 == 0 {
		goto f
	}
	ym = 2
	yn = R5
	yo = R3
	R6 = R4
of:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pf == yn&-2 {
		goto og
	}
oh:
	R7 = (ym + yo) & R2
	R8 = i7 + R7<<2
	R9 = *(*int32)(unsafe.Add(a, uint32(R8)))
	if R9 != 0 {
		ym = ym + 1
		yn = R9
		yo = R7
		R6 = R8
		goto of
	}
f:
	Sd = fN + 32
	if uint32(Sd) < uint32(yi+RO<<5) {
		fN = Sd
		goto n5
	}
	aEC = *(*int32)(unsafe.Add(a, uint32(r)+148))
	yr = aEC
	goto mx
n6:
	yj = *(*int32)(unsafe.Add(a, uint32(pe)+32))
	aEj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(yj)+8))))
	if aEj == 0 {
		goto f
	}
	aEk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(pe+int32(uint32(fO)>>6)&16380-192)))))
	if int32(uint32(aEk)>>(uint(int32(uint32(fO)>>3))%32))&1 != 0 {
		goto f
	}
	aEl = int32(*(*uint8)(unsafe.Add(a, uint32(yj)+16)))
	if aEl == 1 {
		goto oi
	}
oj:
	aEp = *(*int32)(unsafe.Add(a, uint32(yj)+4))
	aEq = int32(*(*uint8)(unsafe.Add(a, uint32(fO&-4096)+4)))
	aEr = *(*int32)(unsafe.Add(a, uint32(aEq<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, aEp, fO, aEr)
	a = m.M
	b = m.StepsLeft
	RQ = *(*int32)(unsafe.Add(a, uint32(fN)))
	if RQ == 0 {
		goto f
	}
	RR = *(*int32)(unsafe.Add(a, uint32(RQ&-1048576)))
	if RR == 0 {
		goto f
	}
	i6 = RR
	goto n7
oi:
	aEm = *(*int32)(unsafe.Add(a, uint32(pe)+4))
	aEn = *(*int32)(unsafe.Add(a, uint32(aEm)+68))
	aEo = *(*int32)(unsafe.Add(a, uint32(bw)))
	if aEn != aEo {
		goto f
	}
	goto oj
n8:
	*(*int32)(unsafe.Add(a, uint32(i6)+156)) = 0
	goto f
n9:
	pf = RS
	goto oa
ob:
	RZ = int32(1) << (uint(RY) % 32)
	goto oc
dm:
	if uint32(yp) < 2 {
		goto f
	}
	if yp&1 != 0 {
		goto ok
	}
	*(*int32)(unsafe.Add(a, uint32(yq))) = 0
ol:
	aEy = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	Sb = 1
	Sc = aEy - Sb
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = Sc
	aEz = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	aEA = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if aEA != 0 {
		goto om
	}
	pg = 0
on:
	if base.B2i32(uint32(pg) < 5)|base.B2i32(uint32(int32(uint32(pg)>>2)) < uint32(Sc)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aEB = Fn1135(m, bA, int32(uint32(pg)>>1))
	a = m.M
	b = m.StepsLeft
	goto f
od:
	aEv = *(*int32)(unsafe.Add(a, uint32(RW+R0)))
	if aEv == yk {
		yp = yl
		yq = RX
		goto dm
	}
	goto oe
og:
	aEw = *(*int32)(unsafe.Add(a, uint32(R0+yo<<2)))
	if aEw == yk {
		yp = yn
		yq = R6
		goto dm
	}
	goto oh
ok:
	Sa = 1
	*(*int32)(unsafe.Add(a, uint32(yq))) = Sa
	aEx = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = aEx + Sa
	goto ol
om:
	pg = Sb << (uint(32-aEz) % 32)
	goto on
my:
	m.StepsLeft = b - 1
	Fn1062(m, yr)
	a = m.M
	b = m.StepsLeft
	goto mz
mA:
	fP = ys
oo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	if fQ == 0 {
		goto g
	}
	ph = fQ & -1048576
	Sf = *(*int32)(unsafe.Add(a, uint32(ph)))
	if Sf == 0 {
		goto op
	}
	i8 = Sf
oq:
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = fP
	aEM = int32(*(*uint8)(unsafe.Add(a, uint32(i8)+273)))
	if aEM != 1 {
		goto g
	}
	aEN = *(*int32)(unsafe.Add(a, uint32(i8)+156))
	if aEN == fP {
		goto or
	}
	bB = i8 + 128
	aEO = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if aEO == 0 {
		goto g
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	Si = -2
	yu = *(*int32)(unsafe.Add(a, uint32(E+36)))
	Sj = yu * -480352335
	if uint32(Sj) <= 1 {
		goto os
	}
	pi = Sj & Si
ot:
	Sk = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	Sl = int32(uint32(pi) >> (uint(Sk) % 32))
	Sm = Sl << 2
	Sn = i9 + Sm
	yv = *(*int32)(unsafe.Add(a, uint32(Sn)))
	if yv == 0 {
		goto g
	}
	So = 32 - Sk
	if i9 != 0 {
		goto ou
	}
	Sp = 0
ov:
	Sq = i9 + Sp<<2
	if pi == yv&-2 {
		goto ow
	}
ox:
	Sr = -1
	Ss = int32(int64(Sr<<(uint(So)%32)) ^ int64(Sr))
	St = Ss & (Sl + 1)
	Su = i9 + St<<2
	Sv = *(*int32)(unsafe.Add(a, uint32(Su)))
	if Sv == 0 {
		goto g
	}
	yw = 2
	yx = Sv
	yy = St
	Sw = Su
oy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pi == yx&-2 {
		goto oz
	}
oA:
	Sx = (yw + yy) & Ss
	Sy = i9 + Sx<<2
	Sz = *(*int32)(unsafe.Add(a, uint32(Sy)))
	if Sz != 0 {
		yw = yw + 1
		yx = Sz
		yy = Sx
		Sw = Sy
		goto oy
	}
g:
	SD = fP + 32
	if uint32(SD) < uint32(ys+Se<<5) {
		fP = SD
		goto oo
	}
	aEW = *(*int32)(unsafe.Add(a, uint32(r)+132))
	yB = aEW
	goto mB
op:
	yt = *(*int32)(unsafe.Add(a, uint32(ph)+32))
	aED = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(yt)+8))))
	if aED == 0 {
		goto g
	}
	aEE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ph+int32(uint32(fQ)>>6)&16380-192)))))
	if int32(uint32(aEE)>>(uint(int32(uint32(fQ)>>3))%32))&1 != 0 {
		goto g
	}
	aEF = int32(*(*uint8)(unsafe.Add(a, uint32(yt)+16)))
	if aEF == 1 {
		goto oB
	}
oC:
	aEJ = *(*int32)(unsafe.Add(a, uint32(yt)+4))
	aEK = int32(*(*uint8)(unsafe.Add(a, uint32(fQ&-4096)+4)))
	aEL = *(*int32)(unsafe.Add(a, uint32(aEK<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, aEJ, fQ, aEL)
	a = m.M
	b = m.StepsLeft
	Sg = *(*int32)(unsafe.Add(a, uint32(fP)))
	if Sg == 0 {
		goto g
	}
	Sh = *(*int32)(unsafe.Add(a, uint32(Sg&-1048576)))
	if Sh == 0 {
		goto g
	}
	i8 = Sh
	goto oq
oB:
	aEG = *(*int32)(unsafe.Add(a, uint32(ph)+4))
	aEH = *(*int32)(unsafe.Add(a, uint32(aEG)+68))
	aEI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if aEH != aEI {
		goto g
	}
	goto oC
or:
	*(*int32)(unsafe.Add(a, uint32(i8)+156)) = 0
	goto g
os:
	pi = Si
	goto ot
ou:
	Sp = int32(1) << (uint(So) % 32)
	goto ov
dn:
	if uint32(yz) < 2 {
		goto g
	}
	if yz&1 != 0 {
		goto oD
	}
	*(*int32)(unsafe.Add(a, uint32(yA))) = 0
oE:
	aES = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	SB = 1
	SC = aES - SB
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = SC
	aET = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	aEU = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if aEU != 0 {
		goto oF
	}
	pj = 0
oG:
	if base.B2i32(uint32(pj) < 5)|base.B2i32(uint32(int32(uint32(pj)>>2)) < uint32(SC)) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aEV = Fn1135(m, bB, int32(uint32(pj)>>1))
	a = m.M
	b = m.StepsLeft
	goto g
ow:
	aEP = *(*int32)(unsafe.Add(a, uint32(Sm+Sq)))
	if aEP == yu {
		yz = yv
		yA = Sn
		goto dn
	}
	goto ox
oz:
	aEQ = *(*int32)(unsafe.Add(a, uint32(Sq+yy<<2)))
	if aEQ == yu {
		yz = yx
		yA = Sw
		goto dn
	}
	goto oA
oD:
	SA = 1
	*(*int32)(unsafe.Add(a, uint32(yA))) = SA
	aER = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = aER + SA
	goto oE
oF:
	pj = SB << (uint(32-aET) % 32)
	goto oG
mC:
	m.StepsLeft = b - 1
	Fn1062(m, yB)
	a = m.M
	b = m.StepsLeft
	goto mD
mE:
	aEX = *(*int32)(unsafe.Add(a, uint32(r)+96))
	aEY = int32(*(*uint8)(unsafe.Add(a, uint32(r)+104)))
	aEZ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aEX)+48)), base.Ui32(int32(12)<<(uint(32-aEY)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, SE)
	a = m.M
	b = m.StepsLeft
	goto mF
mG:
	yD = *(*int32)(unsafe.Add(a, uint32(fS)+32))
	aE0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(yD)+8))))
	if aE0 == 0 {
		goto l
	}
	aE1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fS+int32(uint32(fR)>>6)&16380-192)))))
	if int32(uint32(aE1)>>(uint(int32(uint32(fR)>>3))%32))&1 != 0 {
		yE = fS
		goto do
	}
	aE2 = int32(*(*uint8)(unsafe.Add(a, uint32(yD)+16)))
	if aE2 == 1 {
		goto oH
	}
oI:
	aE6 = *(*int32)(unsafe.Add(a, uint32(yD)+4))
	aE7 = int32(*(*uint8)(unsafe.Add(a, uint32(fR&-4096)+4)))
	aE8 = *(*int32)(unsafe.Add(a, uint32(aE7<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, aE6, fR, aE8)
	a = m.M
	b = m.StepsLeft
	SG = *(*int32)(unsafe.Add(a, uint32(yC)))
	if SG == 0 {
		goto l
	}
	yE = SG & -1048576
do:
	SH = *(*int32)(unsafe.Add(a, uint32(yE)))
	if SH == 0 {
		goto l
	}
	ja = SH
	goto mH
oH:
	aE3 = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	aE4 = *(*int32)(unsafe.Add(a, uint32(aE3)+68))
	aE5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if aE4 != aE5 {
		yE = fS
		goto do
	}
	goto oI
mI:
	*(*int32)(unsafe.Add(a, uint32(ja)+156)) = 0
	goto l
mJ:
	pk = SI
	goto mK
mL:
	SP = int32(1) << (uint(SO) % 32)
	goto mM
dp:
	if uint32(yK) < 2 {
		goto l
	}
	if yK&1 != 0 {
		goto oJ
	}
	*(*int32)(unsafe.Add(a, uint32(yL))) = 0
oK:
	aFf = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	S1 = 1
	S2 = aFf - S1
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = S2
	aFg = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	aFh = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if aFh != 0 {
		goto oL
	}
	pl = 0
oM:
	if base.B2i32(uint32(pl) < 5)|base.B2i32(uint32(int32(uint32(pl)>>2)) < uint32(S2)) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aFi = Fn1135(m, bC, int32(uint32(pl)>>1))
	a = m.M
	b = m.StepsLeft
	goto l
mN:
	aFc = *(*int32)(unsafe.Add(a, uint32(SM+SQ)))
	if aFc == yF {
		yK = yG
		yL = SN
		goto dp
	}
	goto mO
mQ:
	aFd = *(*int32)(unsafe.Add(a, uint32(SQ+yJ<<2)))
	if aFd == yF {
		yK = yI
		yL = SW
		goto dp
	}
	goto mR
oJ:
	S0 = 1
	*(*int32)(unsafe.Add(a, uint32(yL))) = S0
	aFe = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	*(*int32)(unsafe.Add(a, uint32(bC)+16)) = aFe + S0
	goto oK
oL:
	pl = S1 << (uint(32-aFg) % 32)
	goto oM
mS:
	m.StepsLeft = b - 1
	Fn1062(m, S3)
	a = m.M
	b = m.StepsLeft
	goto mT
mU:
	aFj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	S4 = 32 - aFj
	S5 = int32(1) << (uint(S4) % 32)
	pm = yM
	S6 = S5
oN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aFk = *(*int32)(unsafe.Add(a, uint32(pm)))
	if uint32(aFk) < 2 {
		goto o
	}
	yN = pm + S5<<2
	S7 = *(*int32)(unsafe.Add(a, uint32(yN)))
	if S7 == 0 {
		goto o
	}
	jc = *(*int32)(unsafe.Add(a, uint32(S7&-1048576)))
	if jc == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = yN
	aFl = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+273)))
	if aFl != 1 {
		goto o
	}
	aFm = *(*int32)(unsafe.Add(a, uint32(jc)+156))
	if aFm == yN {
		goto oO
	}
	bD = jc + 128
	aFn = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	if aFn == 0 {
		goto o
	}
	jd = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	S8 = -2
	yO = *(*int32)(unsafe.Add(a, uint32(E+36)))
	S9 = yO * -480352335
	if uint32(S9) <= 1 {
		goto oP
	}
	pn = S9 & S8
oQ:
	Ta = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	Tb = int32(uint32(pn) >> (uint(Ta) % 32))
	Tc = Tb << 2
	Td = jd + Tc
	yP = *(*int32)(unsafe.Add(a, uint32(Td)))
	if yP == 0 {
		goto o
	}
	Te = 32 - Ta
	if jd != 0 {
		goto oR
	}
	Tf = 0
oS:
	Tg = jd + Tf<<2
	if pn == yP&-2 {
		goto oT
	}
oU:
	Th = -1
	Ti = int32(int64(Th<<(uint(Te)%32)) ^ int64(Th))
	Tj = Ti & (Tb + 1)
	Tk = jd + Tj<<2
	Tl = *(*int32)(unsafe.Add(a, uint32(Tk)))
	if Tl == 0 {
		goto o
	}
	yQ = 2
	yR = Tl
	yS = Tj
	Tm = Tk
oV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pn == yR&-2 {
		goto oW
	}
oX:
	Tn = (yQ + yS) & Ti
	To = jd + Tn<<2
	Tp = *(*int32)(unsafe.Add(a, uint32(To)))
	if Tp != 0 {
		yQ = yQ + 1
		yR = Tp
		yS = Tn
		Tm = To
		goto oV
	}
o:
	Tt = S6 - 1
	if Tt != 0 {
		pm = pm + 4
		S6 = Tt
		goto oN
	}
	aFv = *(*int32)(unsafe.Add(a, uint32(Qm)))
	aFw = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aFv)+48)), base.Ui32(int32(8)<<(uint(S4)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, yM)
	a = m.M
	b = m.StepsLeft
	goto mV
oO:
	*(*int32)(unsafe.Add(a, uint32(jc)+156)) = 0
	goto o
oP:
	pn = S8
	goto oQ
oR:
	Tf = int32(1) << (uint(Te) % 32)
	goto oS
dq:
	if uint32(yT) < 2 {
		goto o
	}
	if yT&1 != 0 {
		goto oY
	}
	*(*int32)(unsafe.Add(a, uint32(yU))) = 0
oZ:
	aFr = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	Tr = 1
	Ts = aFr - Tr
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = Ts
	aFs = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	aFt = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if aFt != 0 {
		goto o0
	}
	po = 0
o1:
	if base.B2i32(uint32(po) < 5)|base.B2i32(uint32(int32(uint32(po)>>2)) < uint32(Ts)) != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	aFu = Fn1135(m, bD, int32(uint32(po)>>1))
	a = m.M
	b = m.StepsLeft
	goto o
oT:
	aFo = *(*int32)(unsafe.Add(a, uint32(Tc+Tg)))
	if aFo == yO {
		yT = yP
		yU = Td
		goto dq
	}
	goto oU
oW:
	aFp = *(*int32)(unsafe.Add(a, uint32(Tg+yS<<2)))
	if aFp == yO {
		yT = yR
		yU = Tm
		goto dq
	}
	goto oX
oY:
	Tq = 1
	*(*int32)(unsafe.Add(a, uint32(yU))) = Tq
	aFq = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = aFq + Tq
	goto oZ
o0:
	po = Tr << (uint(32-aFs) % 32)
	goto o1
mW:
	yV = *(*int32)(unsafe.Add(a, uint32(fU)+32))
	aFx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(yV)+8))))
	if aFx == 0 {
		goto m
	}
	aFy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fU+int32(uint32(fT)>>6)&16380-192)))))
	if int32(uint32(aFy)>>(uint(int32(uint32(fT)>>3))%32))&1 != 0 {
		yW = fU
		goto dr
	}
	aFz = int32(*(*uint8)(unsafe.Add(a, uint32(yV)+16)))
	if aFz == 1 {
		goto o2
	}
o3:
	aFD = *(*int32)(unsafe.Add(a, uint32(yV)+4))
	aFE = int32(*(*uint8)(unsafe.Add(a, uint32(fT&-4096)+4)))
	aFF = *(*int32)(unsafe.Add(a, uint32(aFE<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, aFD, fT, aFF)
	a = m.M
	b = m.StepsLeft
	Tv = *(*int32)(unsafe.Add(a, uint32(iV)))
	if Tv == 0 {
		goto m
	}
	yW = Tv & -1048576
dr:
	Tw = *(*int32)(unsafe.Add(a, uint32(yW)))
	if Tw == 0 {
		goto m
	}
	je = Tw
	goto mX
o2:
	aFA = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	aFB = *(*int32)(unsafe.Add(a, uint32(aFA)+68))
	aFC = *(*int32)(unsafe.Add(a, uint32(bw)))
	if aFB != aFC {
		yW = fU
		goto dr
	}
	goto o3
mY:
	*(*int32)(unsafe.Add(a, uint32(je)+156)) = 0
	goto m
mZ:
	pp = Tx
	goto m0
m1:
	TE = int32(1) << (uint(TD) % 32)
	goto m2
ds:
	if uint32(y2) < 2 {
		goto m
	}
	if y2&1 != 0 {
		goto o4
	}
	*(*int32)(unsafe.Add(a, uint32(y3))) = 0
o5:
	aFM = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	TQ = 1
	TR = aFM - TQ
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = TR
	aFN = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	aFO = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if aFO != 0 {
		goto o6
	}
	pq = 0
o7:
	if base.B2i32(uint32(pq) < 5)|base.B2i32(uint32(int32(uint32(pq)>>2)) < uint32(TR)) != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aFP = Fn1135(m, bE, int32(uint32(pq)>>1))
	a = m.M
	b = m.StepsLeft
	goto m
m3:
	aFJ = *(*int32)(unsafe.Add(a, uint32(TB+TF)))
	if aFJ == yX {
		y2 = yY
		y3 = TC
		goto ds
	}
	goto m4
m6:
	aFK = *(*int32)(unsafe.Add(a, uint32(TF+y1<<2)))
	if aFK == yX {
		y2 = y0
		y3 = TL
		goto ds
	}
	goto m7
o4:
	TP = 1
	*(*int32)(unsafe.Add(a, uint32(y3))) = TP
	aFL = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	*(*int32)(unsafe.Add(a, uint32(bE)+16)) = aFL + TP
	goto o5
o6:
	pq = TQ << (uint(32-aFN) % 32)
	goto o7
m8:
	TT = *(*int32)(unsafe.Add(a, uint32(TS)+32))
	aFU = *(*int32)(unsafe.Add(a, uint32(iU)+16))
	if aFU == 5 {
		goto o8
	}
o9:
	aFW = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(TT)+48)), base.Ui32(int32(848))))
	goto m9
o8:
	aFV = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(TT)+56)), base.Ui32(int32(848))))
	goto o9
aF:
	aGb = m.G0
	jl = aGb - 16
	m.G0 = jl
	switch int32(-16) {
	case 0:
		goto pa
	case 1:
		fW = 128
		goto aN
	default:
	}
	T6 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if T6 != 0 {
		goto pb
	}
	T7 = 127
pc:
	aGe = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	jm = aGe
pd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(jm) {
		goto pe
	}
	T8 = jm << 4
	aGf = int32(*(*uint8)(unsafe.Add(a, uint32(T8)+uint32(_consts[13]))))
	if aGf == T7 {
		fW = jm
		goto aN
	}
	T9 = int32(*(*uint8)(unsafe.Add(a, uint32(T8)+uint32(_consts[14]))))
	if T9 != 127 {
		jm = T9
		goto pd
	}
	m.StepsLeft = b - 1
	aGg = Fn3719(m, 50)
	a = m.M
	b = m.StepsLeft
	Ua = 66
	Ub = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Ub == 0 {
		y6 = Ua
		goto dt
	}
	aGh = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(aGh+Ub-1))))
	if base.B2i32(jn == 0)|base.B2i32(jn == 127) != 0 {
		y6 = Ua
		goto dt
	}
	if 127 <= uint32(jn) {
		goto pf
	}
	aGi = int32(*(*uint8)(unsafe.Add(a, uint32(jn<<4)+uint32(_consts[15]))))
	y6 = aGi
dt:
	m.StepsLeft = b - 1
	aGj = Fn3719(m, y6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(jl)+4)) = aGj
	*(*int32)(unsafe.Add(a, uint32(jl))) = aGg
	m.StepsLeft = b - 1
	aGk = Fn10873(m, 8451942, jl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aGk
	base.Wasm_trap_unreachable()
	for {
	}
pg:
	aF7 = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aF8 = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	aF9 = 128
	*(*uint8)(unsafe.Add(a, uint32(aF7+aF8))) = uint8(aF9)
	aGa = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	*(*int32)(unsafe.Add(a, uint32(g)+2404)) = aGa + 1
	goto aF
ph:
	T5 = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if T5 != 0 {
		TU = T5
		goto gB
	}
	goto pg
pi:
	T4 = 0
	m.StepsLeft = b - 1
	Fn10874(m, T4, T4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
pj:
	T3 = 0
	m.StepsLeft = b - 1
	Fn10874(m, T3, T3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gC:
	baX = int64(*(*int32)(unsafe.Add(a, uint32(jk)+8)))
	baY = *(*int64)(unsafe.Add(a, uint32(jk)))
	ary = baX + baY*1000000000
	TW = c - -64 + d9<<3
	Jd = *(*int64)(unsafe.Add(a, uint32(TW)))
	if uint64(ary) < uint64(Jd) {
		goto pk
	}
	tj = ary
pl:
	if d9 != 0 {
		goto pm
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = tj
	TY = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if TY == 0 {
		goto pi
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = TY - 1
	baZ = *(*int64)(unsafe.Add(a, uint32(c)+64))
	Je = baZ
pn:
	arz = 9223372036854775807
	tk = tj - Je
	if uint64(arz) <= uint64(tk) {
		goto po
	}
	arA = tk
pp:
	if 0 < tk {
		goto pq
	}
	arB = tk
pr:
	if uint64(Je) < uint64(tj) {
		goto ps
	}
	Jf = arB
pt:
	TZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if TZ != 0 {
		goto pu
	}
pv:
	*(*int64)(unsafe.Add(a, uint32(TW))) = 0
	T2 = c + d9<<3
	ba1 = *(*int64)(unsafe.Add(a, uint32(T2)+1104))
	*(*int64)(unsafe.Add(a, uint32(T2)+1104)) = ba1 + Jf
	m.G0 = jk + 16
	goto ph
pk:
	aF5 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aF5)
	tj = Jd
	goto pl
pm:
	TX = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if TX == 0 {
		goto pj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = TX - 1
	Je = Jd
	goto pn
po:
	arA = arz
	goto pp
pq:
	arB = int64(-9223372036854775807 - 1)
	goto pr
ps:
	Jf = arA
	goto pt
pu:
	aF6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	T1 = aF6 + TZ*2176 + d9<<3 - 2072
	ba0 = *(*int64)(unsafe.Add(a, uint32(T1)))
	*(*int64)(unsafe.Add(a, uint32(T1))) = ba0 + Jf
	goto pv
pw:
	aGl = m.G0
	cE = aGl - 16
	m.G0 = cE
	Uc = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Uc == 0 {
		goto px
	}
	aGo = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aGp = int32(*(*uint8)(unsafe.Add(a, uint32(aGo+Uc-1))))
	m.StepsLeft = b - 1
	aGq = Fn914(m, 25349928, cE)
	a = m.M
	b = m.StepsLeft
	ba4 = int64(*(*int32)(unsafe.Add(a, uint32(cE)+8)))
	ba5 = *(*int64)(unsafe.Add(a, uint32(cE)))
	Jg = ba4 + ba5*1000000000
	Ud = 127
	jo = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aGp == Ud {
		goto py
	}
	if jo == 0 {
		Ue = Ud
		goto du
	}
	aGr = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	y7 = int32(*(*uint8)(unsafe.Add(a, uint32(aGr+jo-1))))
	if 127 <= uint32(y7) {
		Ue = y7
		goto du
	}
	arC = *(*int64)(unsafe.Add(a, uint32(c - -64 + y7<<3)))
	if uint64(arC) <= uint64(Jg) {
		goto pz
	}
	aGs = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aGs)
	pt = jo
	tl = arC
aO:
	aGt = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(aGt+pt))) = uint8(fW)
	aGu = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aGu + 1
	if 127 <= uint32(fW) {
		goto pA
	}
	*(*int64)(unsafe.Add(a, uint32(c+fW<<3)+64)) = tl
	m.G0 = cE + 16
	y8 = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if y8 == 0 {
		goto aP
	}
	aGv = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	aGw = int32(*(*uint8)(unsafe.Add(a, uint32(aGv+y8-1))))
	if aGw != 0 {
		goto aP
	}
	Uf = y8
pB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aGx = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aGy = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	aGz = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	Ug = 1
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(aGz+Uf-Ug))))
	*(*uint8)(unsafe.Add(a, uint32(aGx+aGy))) = uint8(ea)
	aGA = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	*(*int32)(unsafe.Add(a, uint32(g)+2404)) = aGA + Ug
	aGB = m.G0
	jp = aGB - 16
	m.G0 = jp
	m.StepsLeft = b - 1
	aGC = Fn914(m, 25349928, jp)
	a = m.M
	b = m.StepsLeft
	if uint32(ea) < 127 {
		goto pC
	}
	m.StepsLeft = b - 1
	Fn10874(m, ea, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
pe:
	m.StepsLeft = b - 1
	Fn10874(m, jm, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	m.G0 = jl + 16
	goto pw
pa:
	fW = 127
	goto aN
pb:
	aGc = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aGd = int32(*(*uint8)(unsafe.Add(a, uint32(aGc+T6-1))))
	T7 = aGd
	goto pc
pf:
	m.StepsLeft = b - 1
	Fn10874(m, jn, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
pA:
	m.StepsLeft = b - 1
	Fn10874(m, fW, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
du:
	m.StepsLeft = b - 1
	Fn10874(m, Ue, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
px:
	m.StepsLeft = b - 1
	aGm = Fn914(m, 25349928, cE)
	a = m.M
	b = m.StepsLeft
	ba2 = int64(*(*int32)(unsafe.Add(a, uint32(cE)+8)))
	ba3 = *(*int64)(unsafe.Add(a, uint32(cE)))
	aGn = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	pt = aGn
	tl = ba2 + ba3*1000000000
	goto aO
py:
	pt = jo
	tl = Jg
	goto aO
pz:
	pt = jo
	tl = Jg
	goto aO
aP:
	aGJ = m.G0
	jq = aGJ - 16
	m.G0 = jq
	switch int32(-17) {
	case 0:
		goto pD
	case 1:
		fX = 128
		goto aQ
	default:
	}
	Uq = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Uq != 0 {
		goto pE
	}
	Ur = 127
pF:
	aGM = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	jr = aGM
pG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(jr) {
		goto pH
	}
	Us = jr << 4
	aGN = int32(*(*uint8)(unsafe.Add(a, uint32(Us)+uint32(_consts[13]))))
	if aGN == Ur {
		fX = jr
		goto aQ
	}
	Ut = int32(*(*uint8)(unsafe.Add(a, uint32(Us)+uint32(_consts[14]))))
	if Ut != 127 {
		jr = Ut
		goto pG
	}
	m.StepsLeft = b - 1
	aGO = Fn3719(m, 49)
	a = m.M
	b = m.StepsLeft
	Uu = 66
	Uv = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Uv == 0 {
		y9 = Uu
		goto dv
	}
	aGP = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(aGP+Uv-1))))
	if base.B2i32(js == 0)|base.B2i32(js == 127) != 0 {
		y9 = Uu
		goto dv
	}
	if 127 <= uint32(js) {
		goto pI
	}
	aGQ = int32(*(*uint8)(unsafe.Add(a, uint32(js<<4)+uint32(_consts[15]))))
	y9 = aGQ
dv:
	m.StepsLeft = b - 1
	aGR = Fn3719(m, y9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(jq)+4)) = aGR
	*(*int32)(unsafe.Add(a, uint32(jq))) = aGO
	m.StepsLeft = b - 1
	aGS = Fn10873(m, 8451942, jq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aGS
	base.Wasm_trap_unreachable()
	for {
	}
pJ:
	aGF = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aGG = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	aGH = 128
	*(*uint8)(unsafe.Add(a, uint32(aGF+aGG))) = uint8(aGH)
	aGI = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	*(*int32)(unsafe.Add(a, uint32(g)+2404)) = aGI + 1
	goto aP
pK:
	Up = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if Up != 0 {
		Uf = Up
		goto pB
	}
	goto pJ
pL:
	Uo = 0
	m.StepsLeft = b - 1
	Fn10874(m, Uo, Uo)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
pM:
	Un = 0
	m.StepsLeft = b - 1
	Fn10874(m, Un, Un)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
pC:
	ba6 = int64(*(*int32)(unsafe.Add(a, uint32(jp)+8)))
	ba7 = *(*int64)(unsafe.Add(a, uint32(jp)))
	arD = ba6 + ba7*1000000000
	Uh = c - -64 + ea<<3
	Jh = *(*int64)(unsafe.Add(a, uint32(Uh)))
	if uint64(arD) < uint64(Jh) {
		goto pN
	}
	tm = arD
pO:
	if ea != 0 {
		goto pP
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = tm
	Uj = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Uj == 0 {
		goto pL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = Uj - 1
	ba8 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	Ji = ba8
pQ:
	arE = 9223372036854775807
	tn = tm - Ji
	if uint64(arE) <= uint64(tn) {
		goto pR
	}
	arF = tn
pS:
	if 0 < tn {
		goto pT
	}
	arG = tn
pU:
	if uint64(Ji) < uint64(tm) {
		goto pV
	}
	Jj = arG
pW:
	Uk = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if Uk != 0 {
		goto pX
	}
pY:
	*(*int64)(unsafe.Add(a, uint32(Uh))) = 0
	Um = c + ea<<3
	bba = *(*int64)(unsafe.Add(a, uint32(Um)+1104))
	*(*int64)(unsafe.Add(a, uint32(Um)+1104)) = bba + Jj
	m.G0 = jp + 16
	goto pK
pN:
	aGD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aGD)
	tm = Jh
	goto pO
pP:
	Ui = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Ui == 0 {
		goto pM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = Ui - 1
	Ji = Jh
	goto pQ
pR:
	arF = arE
	goto pS
pT:
	arG = int64(-9223372036854775807 - 1)
	goto pU
pV:
	Jj = arF
	goto pW
pX:
	aGE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Ul = aGE + Uk*2176 + ea<<3 - 2072
	ba9 = *(*int64)(unsafe.Add(a, uint32(Ul)))
	*(*int64)(unsafe.Add(a, uint32(Ul))) = ba9 + Jj
	goto pY
pZ:
	aGT = m.G0
	cF = aGT - 16
	m.G0 = cF
	Uw = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Uw == 0 {
		goto p0
	}
	aGW = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aGX = int32(*(*uint8)(unsafe.Add(a, uint32(aGW+Uw-1))))
	m.StepsLeft = b - 1
	aGY = Fn914(m, 25349928, cF)
	a = m.M
	b = m.StepsLeft
	bbd = int64(*(*int32)(unsafe.Add(a, uint32(cF)+8)))
	bbe = *(*int64)(unsafe.Add(a, uint32(cF)))
	Jk = bbd + bbe*1000000000
	Ux = 127
	jt = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aGX == Ux {
		goto p1
	}
	if jt == 0 {
		Uy = Ux
		goto dw
	}
	aGZ = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	za = int32(*(*uint8)(unsafe.Add(a, uint32(aGZ+jt-1))))
	if 127 <= uint32(za) {
		Uy = za
		goto dw
	}
	arH = *(*int64)(unsafe.Add(a, uint32(c - -64 + za<<3)))
	if uint64(arH) <= uint64(Jk) {
		goto p2
	}
	aG0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aG0)
	pu = jt
	to = arH
aR:
	aG1 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(aG1+pu))) = uint8(fX)
	aG2 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aG2 + 1
	if 127 <= uint32(fX) {
		goto p3
	}
	*(*int64)(unsafe.Add(a, uint32(c+fX<<3)+64)) = to
	m.G0 = cF + 16
	zb = 0
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = zb
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(zb)
	zc = *(*int32)(unsafe.Add(a, uint32(g)))
	zd = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = zd
	if zd == zb {
		goto dx
	}
	cG = zd
	Uz = pr
p4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	UA = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(UA)
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = UA
	pv = *(*int32)(unsafe.Add(a, uint32(cG)+1752))
	UB = *(*int32)(unsafe.Add(a, uint32(cG)+1756))
	if UB != 0 {
		goto p5
	}
	aG3 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	UD = aG3
	UE = pv
	ze = Uz
p6:
	aG7 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(aG7)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = UD
	zf = *(*int32)(unsafe.Add(a, uint32(cG)+192))
	if zf != 0 {
		goto p7
	}
p8:
	UF = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(UF)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ze
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = UE
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = UF
dx:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = zc + 832
	aHa = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(zc)+4020)), base.Ui32(int32(1))))
	aHb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	if aHb == 0 {
		goto cK
	}
p9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aHc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if aHc == 0 {
		goto U
	}
	aHd = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aHe = *(*int32)(unsafe.Add(a, uint32(aHd)))
	UG = *(*int32)(unsafe.Add(a, uint32(aHe)+656))
	if UG != 0 {
		goto qa
	}
qb:
	x = i + 8
	aHf = int32(*(*uint8)(unsafe.Add(a, uint32(x)+24)))
	if aHf != 0 {
		goto qc
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
pH:
	m.StepsLeft = b - 1
	Fn10874(m, jr, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.G0 = jq + 16
	goto pZ
pD:
	fX = 127
	goto aQ
pE:
	aGK = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aGL = int32(*(*uint8)(unsafe.Add(a, uint32(aGK+Uq-1))))
	Ur = aGL
	goto pF
pI:
	m.StepsLeft = b - 1
	Fn10874(m, js, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p3:
	m.StepsLeft = b - 1
	Fn10874(m, fX, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	m.StepsLeft = b - 1
	Fn10874(m, Uy, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p0:
	m.StepsLeft = b - 1
	aGU = Fn914(m, 25349928, cF)
	a = m.M
	b = m.StepsLeft
	bbb = int64(*(*int32)(unsafe.Add(a, uint32(cF)+8)))
	bbc = *(*int64)(unsafe.Add(a, uint32(cF)))
	aGV = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	pu = aGV
	to = bbb + bbc*1000000000
	goto aR
p1:
	pu = jt
	to = Jk
	goto aR
p2:
	pu = jt
	to = Jk
	goto aR
p5:
	pw = pv
qd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = *(*int32)(unsafe.Add(a, uint32(pw)))
	aG4 = *(*int32)(unsafe.Add(a, uint32(ju)+64))
	if aG4 != 0 {
		goto qe
	}
	px = pw + 4
	if base.B2i32(uint32(pv) <= uint32(px))&base.B2i32(uint32(px) < uint32(pv+UB<<2)) != 0 {
		pw = px
		goto qd
	}
	aG6 = *(*int32)(unsafe.Add(a, uint32(ju)+60))
	UD = ju
	UE = px
	ze = aG6
	goto p6
qe:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cG
	UC = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(UC)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cG
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(UC)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = pw
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ju
	aG5 = *(*int32)(unsafe.Add(a, uint32(ju)+60))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aG5
	goto dx
p7:
	aG8 = *(*int32)(unsafe.Add(a, uint32(zf)+196))
	aG9 = *(*int32)(unsafe.Add(a, uint32(cG)+196))
	if aG8 == aG9 {
		cG = zf
		Uz = ze
		goto p4
	}
	goto p8
qa:
	m.StepsLeft = b - 1
	Fn6503(m, UG, i+1124)
	a = m.M
	b = m.StepsLeft
	goto qb
aS:
	aHz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	if aHz != 0 {
		goto p9
	}
	goto cK
dy:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	goto aS
qf:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
qc:
	aHg = int32(*(*uint8)(unsafe.Add(a, uint32(x)+20)))
	if aHg == 0 {
		goto qf
	}
	aHh = *(*int32)(unsafe.Add(a, uint32(x)+16))
	zg = aHh + 4
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = zg
	UH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	UI = *(*int32)(unsafe.Add(a, uint32(UH)+60))
	if uint32(UI) <= uint32(zg) {
		goto qg
	}
qh:
	aHj = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+20)) = uint8(aHj)
	aHk = *(*int32)(unsafe.Add(a, uint32(x)+8))
	zh = aHk + 4
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = zh
	zi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	UJ = *(*int32)(unsafe.Add(a, uint32(zi)+1752))
	if uint32(zh) < uint32(UJ) {
		goto dz
	}
	py = zh
	UK = UJ
qi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aHl = *(*int32)(unsafe.Add(a, uint32(zi)+1756))
	if uint32(UK+aHl<<2) <= uint32(py) {
		goto dz
	}
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = pz
	zj = *(*int32)(unsafe.Add(a, uint32(pz)+60))
	aHm = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+20)) = uint8(aHm)
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = zj
	UL = *(*int32)(unsafe.Add(a, uint32(pz)+60))
	if uint32(UL) <= uint32(zj) {
		goto qj
	}
qk:
	aHo = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+20)) = uint8(aHo)
	zk = py + 4
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = zk
	UM = *(*int32)(unsafe.Add(a, uint32(zi)+1752))
	if uint32(UM) <= uint32(zk) {
		py = zk
		UK = UM
		goto qi
	}
dz:
	UN = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+24)) = uint8(UN)
	UO = *(*int32)(unsafe.Add(a, uint32(x)))
	zl = *(*int32)(unsafe.Add(a, uint32(UO)+192))
	if zl == UN {
		goto dy
	}
	aHp = *(*int32)(unsafe.Add(a, uint32(zl)+196))
	aHq = *(*int32)(unsafe.Add(a, uint32(UO)+196))
	if aHp != aHq {
		goto dy
	}
	bZ = zl
ql:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ
	zm = *(*int32)(unsafe.Add(a, uint32(bZ)+1752))
	UP = 0
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = UP
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(UP)
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = zm
	UQ = *(*int32)(unsafe.Add(a, uint32(bZ)+1752))
	if uint32(zm) < uint32(UQ) {
		goto aT
	}
	pA = zm
	UR = UQ
qm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aHr = *(*int32)(unsafe.Add(a, uint32(bZ)+1756))
	if uint32(UR+aHr<<2) <= uint32(pA) {
		goto aT
	}
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = pB
	zn = *(*int32)(unsafe.Add(a, uint32(pB)+60))
	aHs = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+20)) = uint8(aHs)
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = zn
	US = *(*int32)(unsafe.Add(a, uint32(pB)+60))
	if uint32(zn) < uint32(US) {
		goto dA
	}
	aHt = *(*int32)(unsafe.Add(a, uint32(pB)+64))
	if uint32(US+aHt<<2) <= uint32(zn) {
		goto dA
	}
	aHu = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+24)) = uint8(aHu)
	goto aS
aU:
	goto aS
qg:
	aHi = *(*int32)(unsafe.Add(a, uint32(UH)+64))
	if uint32(zg) < uint32(UI+aHi<<2) {
		goto aU
	}
	goto qh
qj:
	aHn = *(*int32)(unsafe.Add(a, uint32(pz)+64))
	if uint32(zj) < uint32(UL+aHn<<2) {
		goto aU
	}
	goto qk
qn:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	goto aU
aT:
	aHw = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+24)) = uint8(aHw)
	zp = *(*int32)(unsafe.Add(a, uint32(bZ)+192))
	if zp != 0 {
		goto qo
	}
qp:
	goto qn
dA:
	aHv = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+20)) = uint8(aHv)
	zo = pA + 4
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = zo
	UT = *(*int32)(unsafe.Add(a, uint32(bZ)+1752))
	if uint32(UT) <= uint32(zo) {
		pA = zo
		UR = UT
		goto qm
	}
	goto aT
qo:
	aHx = *(*int32)(unsafe.Add(a, uint32(bZ)+196))
	aHy = *(*int32)(unsafe.Add(a, uint32(zp)+196))
	if aHx == aHy {
		bZ = zp
		goto ql
	}
	goto qp
gk:
	aHC = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	aHD = int32(*(*uint8)(unsafe.Add(a, uint32(aHC+UU-1))))
	UV = aHD
	goto gl
qq:
	U4 = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if U4 == 0 {
		goto qr
	}
	Vc = U4
qs:
	aHX = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	aHY = int32(*(*uint8)(unsafe.Add(a, uint32(aHX+Vc-1))))
	pD = aHY
aV:
	fZ = pD & 255
	aHZ = m.G0
	jx = aHZ - 16
	m.G0 = jx
	m.StepsLeft = b - 1
	aH0 = Fn914(m, 25349928, jx)
	a = m.M
	b = m.StepsLeft
	if uint32(fZ) < 127 {
		goto qt
	}
	m.StepsLeft = b - 1
	Fn10874(m, fZ, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qu:
	U3 = 0
	m.StepsLeft = b - 1
	Fn10874(m, U3, U3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qv:
	U2 = 0
	m.StepsLeft = b - 1
	Fn10874(m, U2, U2)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gm:
	bbf = int64(*(*int32)(unsafe.Add(a, uint32(jv)+8)))
	bbg = *(*int64)(unsafe.Add(a, uint32(jv)))
	arI = bbf + bbg*1000000000
	UW = c - -64 + fY<<3
	Jl = *(*int64)(unsafe.Add(a, uint32(UW)))
	if uint64(arI) < uint64(Jl) {
		goto qw
	}
	tp = arI
qx:
	if fY != 0 {
		goto qy
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = tp
	UY = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if UY == 0 {
		goto qu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = UY - 1
	bbh = *(*int64)(unsafe.Add(a, uint32(c)+64))
	Jm = bbh
qz:
	arJ = 9223372036854775807
	tq = tp - Jm
	if uint64(arJ) <= uint64(tq) {
		goto qA
	}
	arK = tq
qB:
	if 0 < tq {
		goto qC
	}
	arL = tq
qD:
	if uint64(Jm) < uint64(tp) {
		goto qE
	}
	Jn = arL
qF:
	UZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if UZ != 0 {
		goto qG
	}
qH:
	*(*int64)(unsafe.Add(a, uint32(UW))) = 0
	U1 = c + fY<<3
	bbj = *(*int64)(unsafe.Add(a, uint32(U1)+1104))
	*(*int64)(unsafe.Add(a, uint32(U1)+1104)) = bbj + Jn
	m.G0 = jv + 16
	goto qq
qw:
	aHG = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aHG)
	tp = Jl
	goto qx
qy:
	UX = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if UX == 0 {
		goto qv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = UX - 1
	Jm = Jl
	goto qz
qA:
	arK = arJ
	goto qB
qC:
	arL = int64(-9223372036854775807 - 1)
	goto qD
qE:
	Jn = arK
	goto qF
qG:
	aHH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	U0 = aHH + UZ*2176 + fY<<3 - 2072
	bbi = *(*int64)(unsafe.Add(a, uint32(U0)))
	*(*int64)(unsafe.Add(a, uint32(U0))) = bbi + Jn
	goto qH
qr:
	zq = 127
	U5 = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	if U5 == 0 {
		pD = zq
		goto aV
	}
	aHI = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aHJ = int32(*(*uint8)(unsafe.Add(a, uint32(aHI+U5-1))))
	if aHJ != 128 {
		pD = zq
		goto aV
	}
	aHK = m.G0
	aR = aHK - 16
	m.G0 = aR
	U6 = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if U6 != 0 {
		goto qI
	}
	U9 = 0
	m.StepsLeft = b - 1
	Fn10874(m, U9, U9)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qJ:
	Vb = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if Vb == 0 {
		pD = zq
		goto aV
	}
	Vc = Vb
	goto qs
dB:
	m.StepsLeft = b - 1
	Fn10874(m, Va, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qI:
	zr = U6 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = zr
	if zr == 0 {
		goto dC
	}
	zs = zr
qK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aHL = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	zt = int32(*(*uint8)(unsafe.Add(a, uint32(aHL+zs-1))))
	if uint32((zt-127)&255) < 2 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = zs - 1
	if zt != 0 {
		goto qL
	}
	arM = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	aHM = Fn914(m, 25349928, aR)
	a = m.M
	b = m.StepsLeft
	bbk = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	arN = 9223372036854775807
	bbl = int64(*(*int32)(unsafe.Add(a, uint32(aR)+8)))
	bbm = *(*int64)(unsafe.Add(a, uint32(aR)))
	arO = bbl + bbm*1000000000
	tr = arO - arM
	if uint64(arN) <= uint64(tr) {
		goto qM
	}
	arP = tr
qN:
	if 0 < tr {
		goto qO
	}
	arQ = tr
qP:
	if uint64(arM) < uint64(arO) {
		goto qQ
	}
	arR = arQ
qR:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = bbk + arR
	U7 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if U7 == 0 {
		goto qS
	}
	aHP = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aHQ = int32(*(*uint8)(unsafe.Add(a, uint32(aHP+U7-1))))
	m.StepsLeft = b - 1
	aHR = Fn914(m, 25349928, aR)
	a = m.M
	b = m.StepsLeft
	bbp = int64(*(*int32)(unsafe.Add(a, uint32(aR)+8)))
	bbq = *(*int64)(unsafe.Add(a, uint32(aR)))
	Jo = bbp + bbq*1000000000
	jw = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aHQ == 127 {
		goto qT
	}
	if jw == 0 {
		goto qU
	}
	aHS = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(aHS+jw-1))))
	if 127 <= uint32(zu) {
		Va = zu
		goto dB
	}
	arS = *(*int64)(unsafe.Add(a, uint32(c - -64 + zu<<3)))
	if uint64(arS) <= uint64(Jo) {
		goto qV
	}
	aHT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aHT)
	pC = jw
	ts = arS
aW:
	aHU = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aHV = 0
	*(*uint8)(unsafe.Add(a, uint32(aHU+pC))) = uint8(aHV)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ts
	aHW = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aHW + 1
qW:
	U8 = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if U8 != 0 {
		zs = U8
		goto qK
	}
dC:
	m.G0 = aR + 16
	goto qJ
qL:
	m.StepsLeft = b - 1
	Fn3730(m, c, zt)
	a = m.M
	b = m.StepsLeft
	goto qW
qM:
	arP = arN
	goto qN
qO:
	arQ = int64(-9223372036854775807 - 1)
	goto qP
qQ:
	arR = arP
	goto qR
qS:
	m.StepsLeft = b - 1
	aHN = Fn914(m, 25349928, aR)
	a = m.M
	b = m.StepsLeft
	bbn = int64(*(*int32)(unsafe.Add(a, uint32(aR)+8)))
	bbo = *(*int64)(unsafe.Add(a, uint32(aR)))
	aHO = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	pC = aHO
	ts = bbn + bbo*1000000000
	goto aW
qT:
	pC = jw
	ts = Jo
	goto aW
qU:
	Va = 127
	goto dB
qV:
	pC = jw
	ts = Jo
	goto aW
qX:
	aH3 = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if aH3 != 0 {
		goto ae
	}
	Vl = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	if Vl == 0 {
		goto ae
	}
	aH4 = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aH5 = int32(*(*uint8)(unsafe.Add(a, uint32(aH4+Vl-1))))
	if aH5 != 128 {
		goto ae
	}
	aH6 = m.G0
	aS = aH6 - 16
	m.G0 = aS
	Vm = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if Vm != 0 {
		goto qY
	}
	Vp = 0
	m.StepsLeft = b - 1
	Fn10874(m, Vp, Vp)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qZ:
	Vk = 0
	m.StepsLeft = b - 1
	Fn10874(m, Vk, Vk)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q0:
	Vj = 0
	m.StepsLeft = b - 1
	Fn10874(m, Vj, Vj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qt:
	bbr = int64(*(*int32)(unsafe.Add(a, uint32(jx)+8)))
	bbs = *(*int64)(unsafe.Add(a, uint32(jx)))
	arT = bbr + bbs*1000000000
	Vd = c - -64 + fZ<<3
	Jp = *(*int64)(unsafe.Add(a, uint32(Vd)))
	if uint64(arT) < uint64(Jp) {
		goto q1
	}
	tt = arT
q2:
	if fZ != 0 {
		goto q3
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = tt
	Vf = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Vf == 0 {
		goto qZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = Vf - 1
	bbt = *(*int64)(unsafe.Add(a, uint32(c)+64))
	Jq = bbt
q4:
	arU = 9223372036854775807
	tu = tt - Jq
	if uint64(arU) <= uint64(tu) {
		goto q5
	}
	arV = tu
q6:
	if 0 < tu {
		goto q7
	}
	arW = tu
q8:
	if uint64(Jq) < uint64(tt) {
		goto q9
	}
	Jr = arW
ra:
	Vg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if Vg != 0 {
		goto rb
	}
rc:
	*(*int64)(unsafe.Add(a, uint32(Vd))) = 0
	Vi = c + fZ<<3
	bbv = *(*int64)(unsafe.Add(a, uint32(Vi)+1104))
	*(*int64)(unsafe.Add(a, uint32(Vi)+1104)) = bbv + Jr
	m.G0 = jx + 16
	goto qX
q1:
	aH1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aH1)
	tt = Jp
	goto q2
q3:
	Ve = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Ve == 0 {
		goto q0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = Ve - 1
	Jq = Jp
	goto q4
q5:
	arV = arU
	goto q6
q7:
	arW = int64(-9223372036854775807 - 1)
	goto q8
q9:
	Jr = arV
	goto ra
rb:
	aH2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Vh = aH2 + Vg*2176 + fZ<<3 - 2072
	bbu = *(*int64)(unsafe.Add(a, uint32(Vh)))
	*(*int64)(unsafe.Add(a, uint32(Vh))) = bbu + Jr
	goto rc
ae:
	zz = 0
	pF = *(*int32)(unsafe.Add(a, uint32(aG)))
	Vr = pF & 128
	aIj = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	Vs = pF & 15
	if Vs == zz {
		zB = zz
		zC = zz
		goto aX
	}
	Vt = m.G1
	pG = Vt + 52
	aIk = *(*int32)(unsafe.Add(a, uint32(pG)+20))
	Vu = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aIk != Vu&1073741823 {
		zG = 63
		goto aY
	}
	if pF&3 != 1 {
		goto dD
	}
	Vv = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if Vv == 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = Vv - 1
	zH = 0
rd:
	if zH != 0 {
		ari = zH
		goto cJ
	}
	zI = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if zI == 0 {
		goto aZ
	}
	aIn = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	aIo = int32(*(*uint8)(unsafe.Add(a, uint32(aIn+zI-1))))
	if aIo != 0 {
		goto aZ
	}
	Vy = zI
re:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aIp = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aIq = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	aIr = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	Vz = 1
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aIr+Vy-Vz))))
	*(*uint8)(unsafe.Add(a, uint32(aIp+aIq))) = uint8(eb)
	aIs = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	*(*int32)(unsafe.Add(a, uint32(g)+2404)) = aIs + Vz
	aIt = m.G0
	jz = aIt - 16
	m.G0 = jz
	m.StepsLeft = b - 1
	aIu = Fn914(m, 25349928, jz)
	a = m.M
	b = m.StepsLeft
	if uint32(eb) < 127 {
		goto rf
	}
	m.StepsLeft = b - 1
	Fn10874(m, eb, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rg:
	goto ae
dE:
	m.StepsLeft = b - 1
	Fn10874(m, Vq, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
qY:
	zv = Vm - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = zv
	if zv == 0 {
		goto dF
	}
	zw = zv
rh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH7 = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(aH7+zw-1))))
	if uint32((zx-127)&255) < 2 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = zw - 1
	if zx != 0 {
		goto ri
	}
	arX = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	aH8 = Fn914(m, 25349928, aS)
	a = m.M
	b = m.StepsLeft
	bbw = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	arY = 9223372036854775807
	bbx = int64(*(*int32)(unsafe.Add(a, uint32(aS)+8)))
	bby = *(*int64)(unsafe.Add(a, uint32(aS)))
	arZ = bbx + bby*1000000000
	tv = arZ - arX
	if uint64(arY) <= uint64(tv) {
		goto rj
	}
	ar0 = tv
rk:
	if 0 < tv {
		goto rl
	}
	ar1 = tv
rm:
	if uint64(arX) < uint64(arZ) {
		goto rn
	}
	ar2 = ar1
ro:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = bbw + ar2
	Vn = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Vn == 0 {
		goto rp
	}
	aIb = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aIc = int32(*(*uint8)(unsafe.Add(a, uint32(aIb+Vn-1))))
	m.StepsLeft = b - 1
	aId = Fn914(m, 25349928, aS)
	a = m.M
	b = m.StepsLeft
	bbB = int64(*(*int32)(unsafe.Add(a, uint32(aS)+8)))
	bbC = *(*int64)(unsafe.Add(a, uint32(aS)))
	Js = bbB + bbC*1000000000
	jy = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aIc == 127 {
		goto rq
	}
	if jy == 0 {
		goto rr
	}
	aIe = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	zy = int32(*(*uint8)(unsafe.Add(a, uint32(aIe+jy-1))))
	if 127 <= uint32(zy) {
		Vq = zy
		goto dE
	}
	ar3 = *(*int64)(unsafe.Add(a, uint32(c - -64 + zy<<3)))
	if uint64(ar3) <= uint64(Js) {
		goto rs
	}
	aIf = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aIf)
	pE = jy
	tw = ar3
a0:
	aIg = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aIh = 0
	*(*uint8)(unsafe.Add(a, uint32(aIg+pE))) = uint8(aIh)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = tw
	aIi = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aIi + 1
rt:
	Vo = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if Vo != 0 {
		zw = Vo
		goto rh
	}
dF:
	m.G0 = aS + 16
	goto rg
ri:
	m.StepsLeft = b - 1
	Fn3730(m, c, zx)
	a = m.M
	b = m.StepsLeft
	goto rt
rj:
	ar0 = arY
	goto rk
rl:
	ar1 = int64(-9223372036854775807 - 1)
	goto rm
rn:
	ar2 = ar0
	goto ro
rp:
	m.StepsLeft = b - 1
	aH9 = Fn914(m, 25349928, aS)
	a = m.M
	b = m.StepsLeft
	bbz = int64(*(*int32)(unsafe.Add(a, uint32(aS)+8)))
	bbA = *(*int64)(unsafe.Add(a, uint32(aS)))
	aIa = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	pE = aIa
	tw = bbz + bbA*1000000000
	goto a0
rq:
	pE = jy
	tw = Js
	goto a0
rr:
	Vq = 127
	goto dE
rs:
	pE = jy
	tw = Js
	goto a0
aY:
	zH = zG
	goto rd
aX:
	zD = aG + 4
ru:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zE = *(*int32)(unsafe.Add(a, uint32(zD)))
	aIl = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(zD))), base.Ui32(zE), base.Ui32(zB)))
	if zE != aIl {
		goto ru
	}
	zF = 0
	if base.B2i32(Vs == zF)|base.B2i32(Vr == zF) == zF {
		goto rv
	}
rw:
	pH = 0
	if base.B2i32(aIj == pH)&base.B2i32(pH <= zE) != 0 {
		zG = pH
		goto aY
	}
	aIm = base.AtomicNotify(m, zD, int32(0), int32(1))
	zG = pH
	goto aY
dD:
	if Vr != 0 {
		goto rx
	}
ry:
	Vw = Vu << 1 & (pF << 29) >> 31 & 2147483647
	Vx = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	zA = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	*(*int32)(unsafe.Add(a, uint32(Vx))) = zA
	if zA == Vt+124 {
		zB = Vw
		zC = pG
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(zA-4))) = Vx
	zB = Vw
	zC = pG
	goto aX
rx:
	*(*int32)(unsafe.Add(a, uint32(pG)+80)) = aG + 16
	goto ry
rv:
	*(*int32)(unsafe.Add(a, uint32(zC)+80)) = 0
	goto rw
aZ:
	aIB = m.G0
	jA = aIB - 16
	m.G0 = jA
	switch int32(-16) {
	case 0:
		goto rz
	case 1:
		f0 = 128
		goto a1
	default:
	}
	VJ = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if VJ != 0 {
		goto rA
	}
	VK = 127
rB:
	aIE = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	jB = aIE
rC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(jB) {
		goto rD
	}
	VL = jB << 4
	aIF = int32(*(*uint8)(unsafe.Add(a, uint32(VL)+uint32(_consts[13]))))
	if aIF == VK {
		f0 = jB
		goto a1
	}
	VM = int32(*(*uint8)(unsafe.Add(a, uint32(VL)+uint32(_consts[14]))))
	if VM != 127 {
		jB = VM
		goto rC
	}
	m.StepsLeft = b - 1
	aIG = Fn3719(m, 50)
	a = m.M
	b = m.StepsLeft
	VN = 66
	VO = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if VO == 0 {
		zJ = VN
		goto dG
	}
	aIH = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(aIH+VO-1))))
	if base.B2i32(jC == 0)|base.B2i32(jC == 127) != 0 {
		zJ = VN
		goto dG
	}
	if 127 <= uint32(jC) {
		goto rE
	}
	aII = int32(*(*uint8)(unsafe.Add(a, uint32(jC<<4)+uint32(_consts[15]))))
	zJ = aII
dG:
	m.StepsLeft = b - 1
	aIJ = Fn3719(m, zJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(jA)+4)) = aIJ
	*(*int32)(unsafe.Add(a, uint32(jA))) = aIG
	m.StepsLeft = b - 1
	aIK = Fn10873(m, 8451942, jA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aIK
	base.Wasm_trap_unreachable()
	for {
	}
rF:
	aIx = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aIy = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	aIz = 128
	*(*uint8)(unsafe.Add(a, uint32(aIx+aIy))) = uint8(aIz)
	aIA = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	*(*int32)(unsafe.Add(a, uint32(g)+2404)) = aIA + 1
	goto aZ
rG:
	VI = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if VI != 0 {
		Vy = VI
		goto re
	}
	goto rF
rH:
	VH = 0
	m.StepsLeft = b - 1
	Fn10874(m, VH, VH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rI:
	VG = 0
	m.StepsLeft = b - 1
	Fn10874(m, VG, VG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rf:
	bbD = int64(*(*int32)(unsafe.Add(a, uint32(jz)+8)))
	bbE = *(*int64)(unsafe.Add(a, uint32(jz)))
	ar4 = bbD + bbE*1000000000
	VA = c - -64 + eb<<3
	Jt = *(*int64)(unsafe.Add(a, uint32(VA)))
	if uint64(ar4) < uint64(Jt) {
		goto rJ
	}
	tx = ar4
rK:
	if eb != 0 {
		goto rL
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = tx
	VC = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if VC == 0 {
		goto rH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = VC - 1
	bbF = *(*int64)(unsafe.Add(a, uint32(c)+64))
	Ju = bbF
rM:
	ar5 = 9223372036854775807
	ty = tx - Ju
	if uint64(ar5) <= uint64(ty) {
		goto rN
	}
	ar6 = ty
rO:
	if 0 < ty {
		goto rP
	}
	ar7 = ty
rQ:
	if uint64(Ju) < uint64(tx) {
		goto rR
	}
	Jv = ar7
rS:
	VD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if VD != 0 {
		goto rT
	}
rU:
	*(*int64)(unsafe.Add(a, uint32(VA))) = 0
	VF = c + eb<<3
	bbH = *(*int64)(unsafe.Add(a, uint32(VF)+1104))
	*(*int64)(unsafe.Add(a, uint32(VF)+1104)) = bbH + Jv
	m.G0 = jz + 16
	goto rG
rJ:
	aIv = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aIv)
	tx = Jt
	goto rK
rL:
	VB = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if VB == 0 {
		goto rI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = VB - 1
	Ju = Jt
	goto rM
rN:
	ar6 = ar5
	goto rO
rP:
	ar7 = int64(-9223372036854775807 - 1)
	goto rQ
rR:
	Jv = ar6
	goto rS
rT:
	aIw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	VE = aIw + VD*2176 + eb<<3 - 2072
	bbG = *(*int64)(unsafe.Add(a, uint32(VE)))
	*(*int64)(unsafe.Add(a, uint32(VE))) = bbG + Jv
	goto rU
rV:
	aIL = m.G0
	cH = aIL - 16
	m.G0 = cH
	VP = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if VP == 0 {
		goto rW
	}
	aIO = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aIP = int32(*(*uint8)(unsafe.Add(a, uint32(aIO+VP-1))))
	m.StepsLeft = b - 1
	aIQ = Fn914(m, 25349928, cH)
	a = m.M
	b = m.StepsLeft
	bbK = int64(*(*int32)(unsafe.Add(a, uint32(cH)+8)))
	bbL = *(*int64)(unsafe.Add(a, uint32(cH)))
	Jw = bbK + bbL*1000000000
	VQ = 127
	jD = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aIP == VQ {
		goto rX
	}
	if jD == 0 {
		VR = VQ
		goto dH
	}
	aIR = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(aIR+jD-1))))
	if 127 <= uint32(zK) {
		VR = zK
		goto dH
	}
	ar8 = *(*int64)(unsafe.Add(a, uint32(c - -64 + zK<<3)))
	if uint64(ar8) <= uint64(Jw) {
		goto rY
	}
	aIS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aIS)
	pI = jD
	tz = ar8
a2:
	aIT = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(aIT+pI))) = uint8(f0)
	aIU = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aIU + 1
	if 127 <= uint32(f0) {
		goto rZ
	}
	*(*int64)(unsafe.Add(a, uint32(c+f0<<3)+64)) = tz
	m.G0 = cH + 16
	zL = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if zL == 0 {
		goto a3
	}
	aIV = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	aIW = int32(*(*uint8)(unsafe.Add(a, uint32(aIV+zL-1))))
	if aIW != 0 {
		goto a3
	}
	VS = zL
r0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aIX = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aIY = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	aIZ = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	VT = 1
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(aIZ+VS-VT))))
	*(*uint8)(unsafe.Add(a, uint32(aIX+aIY))) = uint8(ec)
	aI0 = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	*(*int32)(unsafe.Add(a, uint32(g)+2404)) = aI0 + VT
	aI1 = m.G0
	jE = aI1 - 16
	m.G0 = jE
	m.StepsLeft = b - 1
	aI2 = Fn914(m, 25349928, jE)
	a = m.M
	b = m.StepsLeft
	if uint32(ec) < 127 {
		goto r1
	}
	m.StepsLeft = b - 1
	Fn10874(m, ec, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rD:
	m.StepsLeft = b - 1
	Fn10874(m, jB, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m.G0 = jA + 16
	goto rV
rz:
	f0 = 127
	goto a1
rA:
	aIC = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aID = int32(*(*uint8)(unsafe.Add(a, uint32(aIC+VJ-1))))
	VK = aID
	goto rB
rE:
	m.StepsLeft = b - 1
	Fn10874(m, jC, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rZ:
	m.StepsLeft = b - 1
	Fn10874(m, f0, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	m.StepsLeft = b - 1
	Fn10874(m, VR, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
rW:
	m.StepsLeft = b - 1
	aIM = Fn914(m, 25349928, cH)
	a = m.M
	b = m.StepsLeft
	bbI = int64(*(*int32)(unsafe.Add(a, uint32(cH)+8)))
	bbJ = *(*int64)(unsafe.Add(a, uint32(cH)))
	aIN = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	pI = aIN
	tz = bbI + bbJ*1000000000
	goto a2
rX:
	pI = jD
	tz = Jw
	goto a2
rY:
	pI = jD
	tz = Jw
	goto a2
a3:
	aI9 = m.G0
	jF = aI9 - 16
	m.G0 = jF
	switch int32(-20) {
	case 0:
		goto r2
	case 1:
		f1 = 128
		goto a4
	default:
	}
	V3 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if V3 != 0 {
		goto r3
	}
	V4 = 127
r4:
	aJc = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	jG = aJc
r5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(jG) {
		goto r6
	}
	V5 = jG << 4
	aJd = int32(*(*uint8)(unsafe.Add(a, uint32(V5)+uint32(_consts[13]))))
	if aJd == V4 {
		f1 = jG
		goto a4
	}
	V6 = int32(*(*uint8)(unsafe.Add(a, uint32(V5)+uint32(_consts[14]))))
	if V6 != 127 {
		jG = V6
		goto r5
	}
	m.StepsLeft = b - 1
	aJe = Fn3719(m, 46)
	a = m.M
	b = m.StepsLeft
	V7 = 66
	V8 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if V8 == 0 {
		zM = V7
		goto dI
	}
	aJf = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(aJf+V8-1))))
	if base.B2i32(jH == 0)|base.B2i32(jH == 127) != 0 {
		zM = V7
		goto dI
	}
	if 127 <= uint32(jH) {
		goto r7
	}
	aJg = int32(*(*uint8)(unsafe.Add(a, uint32(jH<<4)+uint32(_consts[15]))))
	zM = aJg
dI:
	m.StepsLeft = b - 1
	aJh = Fn3719(m, zM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(jF)+4)) = aJh
	*(*int32)(unsafe.Add(a, uint32(jF))) = aJe
	m.StepsLeft = b - 1
	aJi = Fn10873(m, 8451942, jF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aJi
	base.Wasm_trap_unreachable()
	for {
	}
r8:
	aI5 = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aI6 = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	aI7 = 128
	*(*uint8)(unsafe.Add(a, uint32(aI5+aI6))) = uint8(aI7)
	aI8 = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	*(*int32)(unsafe.Add(a, uint32(g)+2404)) = aI8 + 1
	goto a3
r9:
	V2 = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if V2 != 0 {
		VS = V2
		goto r0
	}
	goto r8
sa:
	V1 = 0
	m.StepsLeft = b - 1
	Fn10874(m, V1, V1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sb:
	V0 = 0
	m.StepsLeft = b - 1
	Fn10874(m, V0, V0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r1:
	bbM = int64(*(*int32)(unsafe.Add(a, uint32(jE)+8)))
	bbN = *(*int64)(unsafe.Add(a, uint32(jE)))
	ar9 = bbM + bbN*1000000000
	VU = c - -64 + ec<<3
	Jx = *(*int64)(unsafe.Add(a, uint32(VU)))
	if uint64(ar9) < uint64(Jx) {
		goto sc
	}
	tA = ar9
sd:
	if ec != 0 {
		goto se
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = tA
	VW = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if VW == 0 {
		goto sa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = VW - 1
	bbO = *(*int64)(unsafe.Add(a, uint32(c)+64))
	Jy = bbO
sf:
	asa = 9223372036854775807
	tB = tA - Jy
	if uint64(asa) <= uint64(tB) {
		goto sg
	}
	asb = tB
sh:
	if 0 < tB {
		goto si
	}
	asc = tB
sj:
	if uint64(Jy) < uint64(tA) {
		goto sk
	}
	Jz = asc
sl:
	VX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if VX != 0 {
		goto sm
	}
sn:
	*(*int64)(unsafe.Add(a, uint32(VU))) = 0
	VZ = c + ec<<3
	bbQ = *(*int64)(unsafe.Add(a, uint32(VZ)+1104))
	*(*int64)(unsafe.Add(a, uint32(VZ)+1104)) = bbQ + Jz
	m.G0 = jE + 16
	goto r9
sc:
	aI3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aI3)
	tA = Jx
	goto sd
se:
	VV = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if VV == 0 {
		goto sb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = VV - 1
	Jy = Jx
	goto sf
sg:
	asb = asa
	goto sh
si:
	asc = int64(-9223372036854775807 - 1)
	goto sj
sk:
	Jz = asb
	goto sl
sm:
	aI4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	VY = aI4 + VX*2176 + ec<<3 - 2072
	bbP = *(*int64)(unsafe.Add(a, uint32(VY)))
	*(*int64)(unsafe.Add(a, uint32(VY))) = bbP + Jz
	goto sn
so:
	aJj = m.G0
	cI = aJj - 16
	m.G0 = cI
	V9 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if V9 == 0 {
		goto sp
	}
	aJm = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aJn = int32(*(*uint8)(unsafe.Add(a, uint32(aJm+V9-1))))
	m.StepsLeft = b - 1
	aJo = Fn914(m, 25349928, cI)
	a = m.M
	b = m.StepsLeft
	bbT = int64(*(*int32)(unsafe.Add(a, uint32(cI)+8)))
	bbU = *(*int64)(unsafe.Add(a, uint32(cI)))
	JA = bbT + bbU*1000000000
	Wa = 127
	jI = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aJn == Wa {
		goto sq
	}
	if jI == 0 {
		Wb = Wa
		goto dJ
	}
	aJp = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	zN = int32(*(*uint8)(unsafe.Add(a, uint32(aJp+jI-1))))
	if 127 <= uint32(zN) {
		Wb = zN
		goto dJ
	}
	asd = *(*int64)(unsafe.Add(a, uint32(c - -64 + zN<<3)))
	if uint64(asd) <= uint64(JA) {
		goto sr
	}
	aJq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aJq)
	pJ = jI
	tC = asd
a5:
	aJr = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(aJr+pJ))) = uint8(f1)
	aJs = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aJs + 1
	if 127 <= uint32(f1) {
		goto ss
	}
	*(*int64)(unsafe.Add(a, uint32(c+f1<<3)+64)) = tC
	m.G0 = cI + 16
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	Wc = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(Wc)
	aJt = 259
	*(*uint16)(unsafe.Add(a, uint32(i)+33)) = uint16(aJt)
	aJu = 4
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(aJu)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 25400140
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aH
	m.StepsLeft = b - 1
	Wd = Fn1044(m, aH+5328)
	a = m.M
	b = m.StepsLeft
	if Wd == Wc {
		goto st
	}
	I3 = Wd
	goto cG
r6:
	m.StepsLeft = b - 1
	Fn10874(m, jG, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	m.G0 = jF + 16
	goto so
r2:
	f1 = 127
	goto a4
r3:
	aJa = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aJb = int32(*(*uint8)(unsafe.Add(a, uint32(aJa+V3-1))))
	V4 = aJb
	goto r4
r7:
	m.StepsLeft = b - 1
	Fn10874(m, jH, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ss:
	m.StepsLeft = b - 1
	Fn10874(m, f1, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	m.StepsLeft = b - 1
	Fn10874(m, Wb, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sp:
	m.StepsLeft = b - 1
	aJk = Fn914(m, 25349928, cI)
	a = m.M
	b = m.StepsLeft
	bbR = int64(*(*int32)(unsafe.Add(a, uint32(cI)+8)))
	bbS = *(*int64)(unsafe.Add(a, uint32(cI)))
	aJl = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	pJ = aJl
	tC = bbR + bbS*1000000000
	goto a5
sq:
	pJ = jI
	tC = JA
	goto a5
sr:
	pJ = jI
	tC = JA
	goto a5
a6:
	zQ = 0
	pK = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[19])))
	Wg = pK & 128
	aJx = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[20])))
	Wh = pK & 15
	if Wh == zQ {
		zS = zQ
		zT = zQ
		goto a7
	}
	Wi = m.G1
	pL = Wi + 52
	aJy = *(*int32)(unsafe.Add(a, uint32(pL)+20))
	Wj = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[21])))
	if aJy != Wj&1073741823 {
		zW = 63
		goto a8
	}
	if pK&3 != 1 {
		goto dK
	}
	Wk = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[22])))
	if Wk == 0 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[22]))) = Wk - 1
	zX = 0
su:
	if zX == 0 {
		goto sv
	}
	ari = zX
	goto cJ
st:
	We = *(*int32)(unsafe.Add(a, uint32(g)+3552))
	if We == 0 {
		goto a6
	}
	jJ = We
sw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zO = *(*int32)(unsafe.Add(a, uint32(jJ)+2304))
	if zO != 0 {
		goto sx
	}
sy:
	zP = *(*int32)(unsafe.Add(a, uint32(jJ)+192))
	if zP == 0 {
		goto a6
	}
	aJv = *(*int32)(unsafe.Add(a, uint32(jJ)+196))
	aJw = *(*int32)(unsafe.Add(a, uint32(zP)+196))
	if aJv == aJw {
		jJ = zP
		goto sw
	}
	goto a6
sx:
	Wf = i + 8
	m.StepsLeft = b - 1
	Fn3441(m, zO, Wf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3442(m, zO, Wf, jJ)
	a = m.M
	b = m.StepsLeft
	goto sy
a9:
	aaB = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if aaB != 0 {
		goto sz
	}
	aaC = 127
sA:
	ge = aaC & 255
	aPc = m.G0
	kk = aPc - 16
	m.G0 = kk
	m.StepsLeft = b - 1
	aPd = Fn914(m, 25349928, kk)
	a = m.M
	b = m.StepsLeft
	if uint32(ge) < 127 {
		goto sB
	}
	m.StepsLeft = b - 1
	Fn10874(m, ge, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	zX = zW
	goto su
a7:
	Wn = aH + 5332
sC:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zU = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[21])))
	aJz = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(Wn))), base.Ui32(zU), base.Ui32(zS)))
	if zU != aJz {
		goto sC
	}
	zV = 0
	if base.B2i32(Wh == zV)|base.B2i32(Wg == zV) == zV {
		goto sD
	}
sE:
	pM = 0
	if base.B2i32(aJx == pM)&base.B2i32(pM <= zU) != 0 {
		zW = pM
		goto a8
	}
	aJA = base.AtomicNotify(m, Wn, int32(0), int32(1))
	zW = pM
	goto a8
dK:
	if Wg != 0 {
		goto sF
	}
sG:
	Wl = Wj << 1 & (pK << 29) >> 31 & 2147483647
	Wm = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[23])))
	zR = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(Wm))) = zR
	if zR == Wi+124 {
		zS = Wl
		zT = pL
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(zR-4))) = Wm
	zS = Wl
	zT = pL
	goto a7
sF:
	*(*int32)(unsafe.Add(a, uint32(pL)+80)) = aH + 5344
	goto sG
sD:
	*(*int32)(unsafe.Add(a, uint32(zT)+80)) = 0
	goto sE
sv:
	Wo = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if Wo != 0 {
		goto sH
	}
	Wp = 127
sI:
	f2 = Wp & 255
	aJD = m.G0
	jK = aJD - 16
	m.G0 = jK
	m.StepsLeft = b - 1
	aJE = Fn914(m, 25349928, jK)
	a = m.M
	b = m.StepsLeft
	if uint32(f2) < 127 {
		goto sJ
	}
	m.StepsLeft = b - 1
	Fn10874(m, f2, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sH:
	aJB = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	aJC = int32(*(*uint8)(unsafe.Add(a, uint32(aJB+Wo-1))))
	Wp = aJC
	goto sI
sK:
	Wy = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if Wy == 0 {
		goto sL
	}
	z4 = Wy
sM:
	aJW = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	aJX = int32(*(*uint8)(unsafe.Add(a, uint32(aJW+z4-1))))
	pP = aJX
	jM = z4
ba:
	f3 = pP & 255
	aJY = m.G0
	jN = aJY - 16
	m.G0 = jN
	m.StepsLeft = b - 1
	aJZ = Fn914(m, 25349928, jN)
	a = m.M
	b = m.StepsLeft
	if uint32(f3) < 127 {
		goto sN
	}
	m.StepsLeft = b - 1
	Fn10874(m, f3, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sO:
	Wx = 0
	m.StepsLeft = b - 1
	Fn10874(m, Wx, Wx)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sP:
	Ww = 0
	m.StepsLeft = b - 1
	Fn10874(m, Ww, Ww)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sJ:
	bbV = int64(*(*int32)(unsafe.Add(a, uint32(jK)+8)))
	bbW = *(*int64)(unsafe.Add(a, uint32(jK)))
	ase = bbV + bbW*1000000000
	Wq = c - -64 + f2<<3
	JB = *(*int64)(unsafe.Add(a, uint32(Wq)))
	if uint64(ase) < uint64(JB) {
		goto sQ
	}
	tD = ase
sR:
	if f2 != 0 {
		goto sS
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = tD
	Ws = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Ws == 0 {
		goto sO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = Ws - 1
	bbX = *(*int64)(unsafe.Add(a, uint32(c)+64))
	JC = bbX
sT:
	asf = 9223372036854775807
	tE = tD - JC
	if uint64(asf) <= uint64(tE) {
		goto sU
	}
	asg = tE
sV:
	if 0 < tE {
		goto sW
	}
	ash = tE
sX:
	if uint64(JC) < uint64(tD) {
		goto sY
	}
	JD = ash
sZ:
	Wt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if Wt != 0 {
		goto s0
	}
s1:
	*(*int64)(unsafe.Add(a, uint32(Wq))) = 0
	Wv = c + f2<<3
	bbZ = *(*int64)(unsafe.Add(a, uint32(Wv)+1104))
	*(*int64)(unsafe.Add(a, uint32(Wv)+1104)) = bbZ + JD
	m.G0 = jK + 16
	goto sK
sQ:
	aJF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aJF)
	tD = JB
	goto sR
sS:
	Wr = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Wr == 0 {
		goto sP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = Wr - 1
	JC = JB
	goto sT
sU:
	asg = asf
	goto sV
sW:
	ash = int64(-9223372036854775807 - 1)
	goto sX
sY:
	JD = asg
	goto sZ
s0:
	aJG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Wu = aJG + Wt*2176 + f2<<3 - 2072
	bbY = *(*int64)(unsafe.Add(a, uint32(Wu)))
	*(*int64)(unsafe.Add(a, uint32(Wu))) = bbY + JD
	goto s1
sL:
	zY = 127
	pN = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	if pN == 0 {
		pP = zY
		jM = pN
		goto ba
	}
	aJH = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aJI = int32(*(*uint8)(unsafe.Add(a, uint32(aJH+pN-1))))
	if aJI != 128 {
		pP = zY
		jM = pN
		goto ba
	}
	aJJ = m.G0
	aT = aJJ - 16
	m.G0 = aT
	Wz = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if Wz != 0 {
		goto s2
	}
	WC = 0
	m.StepsLeft = b - 1
	Fn10874(m, WC, WC)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s3:
	z3 = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if z3 == 0 {
		pP = zY
		jM = z3
		goto ba
	}
	z4 = z3
	goto sM
dL:
	m.StepsLeft = b - 1
	Fn10874(m, WD, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s2:
	zZ = Wz - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = zZ
	if zZ == 0 {
		goto dM
	}
	z0 = zZ
s4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJK = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	z1 = int32(*(*uint8)(unsafe.Add(a, uint32(aJK+z0-1))))
	if uint32((z1-127)&255) < 2 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = z0 - 1
	if z1 != 0 {
		goto s5
	}
	asi = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	aJL = Fn914(m, 25349928, aT)
	a = m.M
	b = m.StepsLeft
	bb0 = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	asj = 9223372036854775807
	bb1 = int64(*(*int32)(unsafe.Add(a, uint32(aT)+8)))
	bb2 = *(*int64)(unsafe.Add(a, uint32(aT)))
	ask = bb1 + bb2*1000000000
	tF = ask - asi
	if uint64(asj) <= uint64(tF) {
		goto s6
	}
	asl = tF
s7:
	if 0 < tF {
		goto s8
	}
	asm = tF
s9:
	if uint64(asi) < uint64(ask) {
		goto ta
	}
	asn = asm
tb:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = bb0 + asn
	WA = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if WA == 0 {
		goto tc
	}
	aJO = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aJP = int32(*(*uint8)(unsafe.Add(a, uint32(aJO+WA-1))))
	m.StepsLeft = b - 1
	aJQ = Fn914(m, 25349928, aT)
	a = m.M
	b = m.StepsLeft
	bb5 = int64(*(*int32)(unsafe.Add(a, uint32(aT)+8)))
	bb6 = *(*int64)(unsafe.Add(a, uint32(aT)))
	JE = bb5 + bb6*1000000000
	jL = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aJP == 127 {
		goto td
	}
	if jL == 0 {
		goto te
	}
	aJR = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(aJR+jL-1))))
	if 127 <= uint32(z2) {
		WD = z2
		goto dL
	}
	aso = *(*int64)(unsafe.Add(a, uint32(c - -64 + z2<<3)))
	if uint64(aso) <= uint64(JE) {
		goto tf
	}
	aJS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aJS)
	pO = jL
	tG = aso
bb:
	aJT = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aJU = 0
	*(*uint8)(unsafe.Add(a, uint32(aJT+pO))) = uint8(aJU)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = tG
	aJV = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aJV + 1
tg:
	WB = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if WB != 0 {
		z0 = WB
		goto s4
	}
dM:
	m.G0 = aT + 16
	goto s3
s5:
	m.StepsLeft = b - 1
	Fn3730(m, c, z1)
	a = m.M
	b = m.StepsLeft
	goto tg
s6:
	asl = asj
	goto s7
s8:
	asm = int64(-9223372036854775807 - 1)
	goto s9
ta:
	asn = asl
	goto tb
tc:
	m.StepsLeft = b - 1
	aJM = Fn914(m, 25349928, aT)
	a = m.M
	b = m.StepsLeft
	bb3 = int64(*(*int32)(unsafe.Add(a, uint32(aT)+8)))
	bb4 = *(*int64)(unsafe.Add(a, uint32(aT)))
	aJN = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	pO = aJN
	tG = bb3 + bb4*1000000000
	goto bb
td:
	pO = jL
	tG = JE
	goto bb
te:
	WD = 127
	goto dL
tf:
	pO = jL
	tG = JE
	goto bb
th:
	aJ2 = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if aJ2 != 0 {
		goto af
	}
	WM = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	if WM == 0 {
		goto af
	}
	aJ3 = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aJ4 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ3+WM-1))))
	if aJ4 != 128 {
		goto af
	}
	aJ5 = m.G0
	aU = aJ5 - 16
	m.G0 = aU
	WN = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if WN != 0 {
		goto ti
	}
	WQ = 0
	m.StepsLeft = b - 1
	Fn10874(m, WQ, WQ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
tj:
	WL = 0
	m.StepsLeft = b - 1
	Fn10874(m, WL, WL)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
tk:
	WK = 0
	m.StepsLeft = b - 1
	Fn10874(m, WK, WK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sN:
	bb7 = int64(*(*int32)(unsafe.Add(a, uint32(jN)+8)))
	bb8 = *(*int64)(unsafe.Add(a, uint32(jN)))
	asp = bb7 + bb8*1000000000
	WE = c - -64 + f3<<3
	JF = *(*int64)(unsafe.Add(a, uint32(WE)))
	if uint64(asp) < uint64(JF) {
		goto tl
	}
	tH = asp
tm:
	if f3 != 0 {
		goto tn
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = tH
	WG = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if WG == 0 {
		goto tj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = WG - 1
	bb9 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	JG = bb9
to:
	asq = 9223372036854775807
	tI = tH - JG
	if uint64(asq) <= uint64(tI) {
		goto tp
	}
	asr = tI
tq:
	if 0 < tI {
		goto tr
	}
	ass = tI
ts:
	if uint64(JG) < uint64(tH) {
		goto tt
	}
	JH = ass
tu:
	WH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if WH != 0 {
		goto tv
	}
tw:
	*(*int64)(unsafe.Add(a, uint32(WE))) = 0
	WJ = c + f3<<3
	bcb = *(*int64)(unsafe.Add(a, uint32(WJ)+1104))
	*(*int64)(unsafe.Add(a, uint32(WJ)+1104)) = bcb + JH
	m.G0 = jN + 16
	goto th
tl:
	aJ0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aJ0)
	tH = JF
	goto tm
tn:
	WF = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if WF == 0 {
		goto tk
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = WF - 1
	JG = JF
	goto to
tp:
	asr = asq
	goto tq
tr:
	ass = int64(-9223372036854775807 - 1)
	goto ts
tt:
	JH = asr
	goto tu
tv:
	aJ1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	WI = aJ1 + WH*2176 + f3<<3 - 2072
	bca = *(*int64)(unsafe.Add(a, uint32(WI)))
	*(*int64)(unsafe.Add(a, uint32(WI))) = bca + JH
	goto tw
af:
	*(*int64)(unsafe.Add(a, uint32(i)+1136)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+1132)) = -1
	pR = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+1144)) = uint8(pR)
	aKi = 259
	*(*uint16)(unsafe.Add(a, uint32(i)+1149)) = uint16(aKi)
	aKj = 4
	*(*uint8)(unsafe.Add(a, uint32(i)+1148)) = uint8(aKj)
	*(*int32)(unsafe.Add(a, uint32(i)+1124)) = 25400140
	aKk = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(i)+1128)) = aKk
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = pR
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(pR)
	z9 = *(*int32)(unsafe.Add(a, uint32(g)+3552))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z9
	if z9 == pR {
		Ab = jM
		goto dN
	}
	cJ = z9
	WS = jM
tx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	WT = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(WT)
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = WT
	pS = *(*int32)(unsafe.Add(a, uint32(cJ)+1752))
	WU = *(*int32)(unsafe.Add(a, uint32(cJ)+1756))
	if WU != 0 {
		goto ty
	}
	aKl = *(*int32)(unsafe.Add(a, uint32(i)+20))
	WW = aKl
	WX = pS
	pU = WS
tz:
	aKp = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(aKp)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = WW
	Aa = *(*int32)(unsafe.Add(a, uint32(cJ)+192))
	if Aa != 0 {
		goto tA
	}
tB:
	WY = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(WY)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = pU
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = WX
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = WY
	Ab = pU
dN:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = g
	aKs = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g)+3188)), base.Ui32(int32(1))))
	aKt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	if aKt != 0 {
		goto dO
	}
	XD = Ab
tC:
	aLp = *(*int32)(unsafe.Add(a, uint32(i)+36))
	aLq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aLp)+3188)), base.Ui32(int32(1))))
	Av = 0
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = Av
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(Av)
	Aw = *(*int32)(unsafe.Add(a, uint32(g)+3552))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Aw
	if Aw == Av {
		goto dP
	}
	cK = Aw
	XE = XD
tD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	XF = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(XF)
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = XF
	p4 = *(*int32)(unsafe.Add(a, uint32(cK)+1752))
	XG = *(*int32)(unsafe.Add(a, uint32(cK)+1756))
	if XG != 0 {
		goto tE
	}
	aLr = *(*int32)(unsafe.Add(a, uint32(i)+20))
	XI = aLr
	XJ = p4
	Ax = XE
tF:
	aLv = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(aLv)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = XI
	Ay = *(*int32)(unsafe.Add(a, uint32(cK)+192))
	if Ay != 0 {
		goto tG
	}
tH:
	XK = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(XK)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = Ax
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = XJ
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = XK
dP:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = g
	aLy = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g)+3188)), base.Ui32(int32(1))))
	aLz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	if aLz != 0 {
		goto dQ
	}
tI:
	aMB = *(*int32)(unsafe.Add(a, uint32(i)+36))
	aMC = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aMB)+3188)), base.Ui32(int32(1))))
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	YQ = Fn1044(m, aV+5328)
	a = m.M
	b = m.StepsLeft
	if YQ == 0 {
		goto tJ
	}
	I3 = YQ
	goto cG
dR:
	m.StepsLeft = b - 1
	Fn10874(m, WR, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ti:
	z5 = WN - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = z5
	if z5 == 0 {
		goto dS
	}
	z6 = z5
tK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ6 = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ6+z6-1))))
	if uint32((z7-127)&255) < 2 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = z6 - 1
	if z7 != 0 {
		goto tL
	}
	ast = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	aJ7 = Fn914(m, 25349928, aU)
	a = m.M
	b = m.StepsLeft
	bcc = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	asu = 9223372036854775807
	bcd = int64(*(*int32)(unsafe.Add(a, uint32(aU)+8)))
	bce = *(*int64)(unsafe.Add(a, uint32(aU)))
	asv = bcd + bce*1000000000
	tJ = asv - ast
	if uint64(asu) <= uint64(tJ) {
		goto tM
	}
	asw = tJ
tN:
	if 0 < tJ {
		goto tO
	}
	asx = tJ
tP:
	if uint64(ast) < uint64(asv) {
		goto tQ
	}
	asy = asx
tR:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = bcc + asy
	WO = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if WO == 0 {
		goto tS
	}
	aKa = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aKb = int32(*(*uint8)(unsafe.Add(a, uint32(aKa+WO-1))))
	m.StepsLeft = b - 1
	aKc = Fn914(m, 25349928, aU)
	a = m.M
	b = m.StepsLeft
	bch = int64(*(*int32)(unsafe.Add(a, uint32(aU)+8)))
	bci = *(*int64)(unsafe.Add(a, uint32(aU)))
	JI = bch + bci*1000000000
	jO = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aKb == 127 {
		goto tT
	}
	if jO == 0 {
		goto tU
	}
	aKd = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	z8 = int32(*(*uint8)(unsafe.Add(a, uint32(aKd+jO-1))))
	if 127 <= uint32(z8) {
		WR = z8
		goto dR
	}
	asz = *(*int64)(unsafe.Add(a, uint32(c - -64 + z8<<3)))
	if uint64(asz) <= uint64(JI) {
		goto tV
	}
	aKe = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aKe)
	pQ = jO
	tK = asz
bc:
	aKf = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aKg = 0
	*(*uint8)(unsafe.Add(a, uint32(aKf+pQ))) = uint8(aKg)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = tK
	aKh = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aKh + 1
tW:
	WP = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if WP != 0 {
		z6 = WP
		goto tK
	}
dS:
	m.G0 = aU + 16
	goto af
tL:
	m.StepsLeft = b - 1
	Fn3730(m, c, z7)
	a = m.M
	b = m.StepsLeft
	goto tW
tM:
	asw = asu
	goto tN
tO:
	asx = int64(-9223372036854775807 - 1)
	goto tP
tQ:
	asy = asw
	goto tR
tS:
	m.StepsLeft = b - 1
	aJ8 = Fn914(m, 25349928, aU)
	a = m.M
	b = m.StepsLeft
	bcf = int64(*(*int32)(unsafe.Add(a, uint32(aU)+8)))
	bcg = *(*int64)(unsafe.Add(a, uint32(aU)))
	aJ9 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	pQ = aJ9
	tK = bcf + bcg*1000000000
	goto bc
tT:
	pQ = jO
	tK = JI
	goto bc
tU:
	WR = 127
	goto dR
tV:
	pQ = jO
	tK = JI
	goto bc
ty:
	jP = pS
tX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	aKm = *(*int32)(unsafe.Add(a, uint32(jQ)+64))
	if aKm != 0 {
		goto tY
	}
	pT = jP + 4
	if base.B2i32(uint32(pS) <= uint32(pT))&base.B2i32(uint32(pT) < uint32(pS+WU<<2)) != 0 {
		jP = pT
		goto tX
	}
	aKo = *(*int32)(unsafe.Add(a, uint32(jQ)+60))
	WW = jQ
	WX = pT
	pU = aKo
	goto tz
tY:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cJ
	WV = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(WV)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cJ
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(WV)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = jP
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = jQ
	aKn = *(*int32)(unsafe.Add(a, uint32(jQ)+60))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aKn
	Ab = jP
	goto dN
tA:
	aKq = *(*int32)(unsafe.Add(a, uint32(Aa)+196))
	aKr = *(*int32)(unsafe.Add(a, uint32(cJ)+196))
	if aKq == aKr {
		cJ = Aa
		WS = pU
		goto tx
	}
	goto tB
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aKu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if aKu == 0 {
		goto U
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(fV)))
	aKv = *(*int32)(unsafe.Add(a, uint32(Ac)+16))
	*(*int32)(unsafe.Add(a, uint32(Ac)+16)) = 4
	aKw = *(*int32)(unsafe.Add(a, uint32(i)+24))
	pV = *(*int32)(unsafe.Add(a, uint32(aKw)))
	aKx = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+1144)) = uint8(aKx)
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+72))
	if pW == 0 {
		goto tZ
	}
	jR = pV + 72
	aKz = *(*int32)(unsafe.Add(a, uint32(i)+1124))
	aKA = *(*int32)(unsafe.Add(a, uint32(aKz)+12))
	m.StepsLeft = b - 1
	aKB = m.T0[aKA].(func(*base.Module, int32, int32, int32) int32)(m, i+1124, jR, 8538440)
	a = m.M
	b = m.StepsLeft
	aKC = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+1144)) = uint8(aKC)
	if aKB != 0 {
		goto bd
	}
	WZ = *(*int32)(unsafe.Add(a, uint32(jR)))
	W0 = 0
	*(*int32)(unsafe.Add(a, uint32(jR))) = W0
	if WZ == W0 {
		goto r
	}
	jS = *(*int32)(unsafe.Add(a, uint32(WZ&-1048576)))
	if jS == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i)+1560)) = jR
	aKD = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+273)))
	if aKD != 1 {
		goto r
	}
	aKE = *(*int32)(unsafe.Add(a, uint32(jS)+156))
	if jR == aKE {
		goto t0
	}
	bF = jS + 128
	aKF = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	if aKF == 0 {
		goto r
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	W1 = -2
	Ad = *(*int32)(unsafe.Add(a, uint32(i+1560)))
	W2 = Ad * -480352335
	if uint32(W2) <= 1 {
		goto t1
	}
	pX = W2 & W1
t2:
	W3 = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	W4 = int32(uint32(pX) >> (uint(W3) % 32))
	W5 = W4 << 2
	W6 = jT + W5
	Ae = *(*int32)(unsafe.Add(a, uint32(W6)))
	if Ae == 0 {
		goto r
	}
	W7 = 32 - W3
	if jT != 0 {
		goto t3
	}
	W8 = 0
t4:
	W9 = jT + W8<<2
	if pX == Ae&-2 {
		goto t5
	}
t6:
	Xa = -1
	Xb = int32(int64(Xa<<(uint(W7)%32)) ^ int64(Xa))
	Xc = Xb & (W4 + 1)
	Xd = jT + Xc<<2
	Xe = *(*int32)(unsafe.Add(a, uint32(Xd)))
	if Xe == 0 {
		goto r
	}
	Af = 2
	Ag = Xe
	Ah = Xc
	Xf = Xd
t7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pX == Ag&-2 {
		goto t8
	}
t9:
	Xg = (Af + Ah) & Xb
	Xh = jT + Xg<<2
	Xi = *(*int32)(unsafe.Add(a, uint32(Xh)))
	if Xi != 0 {
		Af = Af + 1
		Ag = Xi
		Ah = Xg
		Xf = Xh
		goto t7
	}
r:
	aKN = *(*int32)(unsafe.Add(a, uint32(pV)+8))
	Xm = pW + 56
	asA = *(*int64)(unsafe.Add(a, uint32(Xm)))
	b0 = base.I32_wrap_i64(asA)
	if uint64(asA) < 18446743571198377984 {
		goto be
	}
	pZ = b0 & -1048576
	aKO = *(*int32)(unsafe.Add(a, uint32(pZ)))
	if aKO != 0 {
		goto be
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(pZ)+32))
	aKP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Ak)+8))))
	if aKP == 0 {
		goto be
	}
	aKQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(pZ+int32(uint32(b0)>>6)&16380-192)))))
	if int32(uint32(aKQ)>>(uint(int32(uint32(b0)>>3))%32))&1 != 0 {
		goto dT
	}
	aKR = int32(*(*uint8)(unsafe.Add(a, uint32(Ak)+16)))
	if aKR == 1 {
		goto ua
	}
ub:
	aKW = *(*int32)(unsafe.Add(a, uint32(Ak)+4))
	aKX = int32(*(*uint8)(unsafe.Add(a, uint32(b0&-4096)+4)))
	aKY = *(*int32)(unsafe.Add(a, uint32(aKX<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, aKW, b0, aKY)
	a = m.M
	b = m.StepsLeft
dT:
	*(*int64)(unsafe.Add(a, uint32(pW+56))) = 0
uc:
	Xn = *(*int32)(unsafe.Add(a, uint32(b0)+920))
	*(*int32)(unsafe.Add(a, uint32(b0)+920)) = 0
	if Xn != 0 {
		goto ud
	}
ue:
	Xo = pW & -1048576
	aK0 = *(*int32)(unsafe.Add(a, uint32(Xo)))
	if aK0 == 0 {
		goto uf
	}
ug:
	m.StepsLeft = b - 1
	Fn1062(m, b0)
	a = m.M
	b = m.StepsLeft
bd:
	*(*int32)(unsafe.Add(a, uint32(Ac)+16)) = aKv
	y = i + 8
	aK4 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+24)))
	if aK4 != 0 {
		goto uh
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ui:
	XD = pV
	goto tC
tZ:
	aKy = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+1144)) = uint8(aKy)
	goto bd
t0:
	*(*int32)(unsafe.Add(a, uint32(jS)+156)) = 0
	goto r
t1:
	pX = W1
	goto t2
t3:
	W8 = int32(1) << (uint(W7) % 32)
	goto t4
dU:
	if uint32(Ai) < 2 {
		goto r
	}
	if Ai&1 != 0 {
		goto uj
	}
	*(*int32)(unsafe.Add(a, uint32(Aj))) = 0
uk:
	aKJ = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	Xk = 1
	Xl = aKJ - Xk
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = Xl
	aKK = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	aKL = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if aKL != 0 {
		goto ul
	}
	pY = 0
um:
	if base.B2i32(uint32(pY) < 5)|base.B2i32(uint32(int32(uint32(pY)>>2)) < uint32(Xl)) != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	aKM = Fn1135(m, bF, int32(uint32(pY)>>1))
	a = m.M
	b = m.StepsLeft
	goto r
t5:
	aKG = *(*int32)(unsafe.Add(a, uint32(W5+W9)))
	if aKG == Ad {
		Ai = Ae
		Aj = W6
		goto dU
	}
	goto t6
t8:
	aKH = *(*int32)(unsafe.Add(a, uint32(W9+Ah<<2)))
	if aKH == Ad {
		Ai = Ag
		Aj = Xf
		goto dU
	}
	goto t9
uj:
	Xj = 1
	*(*int32)(unsafe.Add(a, uint32(Aj))) = Xj
	aKI = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = aKI + Xj
	goto uk
ul:
	pY = Xk << (uint(32-aKK) % 32)
	goto um
be:
	*(*int64)(unsafe.Add(a, uint32(Xm))) = 0
	if b0 == 0 {
		goto bd
	}
	goto uc
ua:
	aKS = *(*int32)(unsafe.Add(a, uint32(pZ)+4))
	aKT = *(*int32)(unsafe.Add(a, uint32(aKS)+68))
	aKU = m.G1
	aKV = *(*int32)(unsafe.Add(a, uint32(aKU+172)))
	if aKT != aKV {
		goto dT
	}
	goto ub
ud:
	m.StepsLeft = b - 1
	aKZ = Fn6637(m, Xn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aKZ)
	a = m.M
	b = m.StepsLeft
	goto ue
uf:
	Xp = *(*int32)(unsafe.Add(a, uint32(Xo)+32))
	aK1 = *(*int32)(unsafe.Add(a, uint32(aKN+840)+16))
	if aK1 == 5 {
		goto un
	}
uo:
	aK3 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Xp)+48)), base.Ui32(int32(1040))))
	goto ug
un:
	aK2 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Xp)+56)), base.Ui32(int32(1040))))
	goto uo
bf:
	aLo = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	if aLo != 0 {
		goto dO
	}
	goto ui
dV:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	goto bf
up:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
uh:
	aK5 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+20)))
	if aK5 == 0 {
		goto up
	}
	aK6 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Al = aK6 + 4
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = Al
	Xq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Xr = *(*int32)(unsafe.Add(a, uint32(Xq)+60))
	if uint32(Xr) <= uint32(Al) {
		goto uq
	}
ur:
	aK8 = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+20)) = uint8(aK8)
	aK9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	Am = aK9 + 4
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Am
	An = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Xs = *(*int32)(unsafe.Add(a, uint32(An)+1752))
	if uint32(Am) < uint32(Xs) {
		goto dW
	}
	p0 = Am
	Xt = Xs
us:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aLa = *(*int32)(unsafe.Add(a, uint32(An)+1756))
	if uint32(Xt+aLa<<2) <= uint32(p0) {
		goto dW
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = p1
	Ao = *(*int32)(unsafe.Add(a, uint32(p1)+60))
	aLb = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+20)) = uint8(aLb)
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = Ao
	Xu = *(*int32)(unsafe.Add(a, uint32(p1)+60))
	if uint32(Xu) <= uint32(Ao) {
		goto ut
	}
uu:
	aLd = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+20)) = uint8(aLd)
	Ap = p0 + 4
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Ap
	Xv = *(*int32)(unsafe.Add(a, uint32(An)+1752))
	if uint32(Xv) <= uint32(Ap) {
		p0 = Ap
		Xt = Xv
		goto us
	}
dW:
	Xw = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+24)) = uint8(Xw)
	Xx = *(*int32)(unsafe.Add(a, uint32(y)))
	Aq = *(*int32)(unsafe.Add(a, uint32(Xx)+192))
	if Aq == Xw {
		goto dV
	}
	aLe = *(*int32)(unsafe.Add(a, uint32(Aq)+196))
	aLf = *(*int32)(unsafe.Add(a, uint32(Xx)+196))
	if aLe != aLf {
		goto dV
	}
	b1 = Aq
uv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(y))) = b1
	Ar = *(*int32)(unsafe.Add(a, uint32(b1)+1752))
	Xy = 0
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = Xy
	*(*uint8)(unsafe.Add(a, uint32(y)+12)) = uint8(Xy)
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Ar
	Xz = *(*int32)(unsafe.Add(a, uint32(b1)+1752))
	if uint32(Ar) < uint32(Xz) {
		goto bg
	}
	p2 = Ar
	XA = Xz
uw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aLg = *(*int32)(unsafe.Add(a, uint32(b1)+1756))
	if uint32(XA+aLg<<2) <= uint32(p2) {
		goto bg
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = p3
	As = *(*int32)(unsafe.Add(a, uint32(p3)+60))
	aLh = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+20)) = uint8(aLh)
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = As
	XB = *(*int32)(unsafe.Add(a, uint32(p3)+60))
	if uint32(As) < uint32(XB) {
		goto dX
	}
	aLi = *(*int32)(unsafe.Add(a, uint32(p3)+64))
	if uint32(XB+aLi<<2) <= uint32(As) {
		goto dX
	}
	aLj = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+24)) = uint8(aLj)
	goto bf
bh:
	goto bf
uq:
	aK7 = *(*int32)(unsafe.Add(a, uint32(Xq)+64))
	if uint32(Al) < uint32(Xr+aK7<<2) {
		goto bh
	}
	goto ur
ut:
	aLc = *(*int32)(unsafe.Add(a, uint32(p1)+64))
	if uint32(Ao) < uint32(Xu+aLc<<2) {
		goto bh
	}
	goto uu
ux:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	goto bh
bg:
	aLl = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+24)) = uint8(aLl)
	Au = *(*int32)(unsafe.Add(a, uint32(b1)+192))
	if Au != 0 {
		goto uy
	}
uz:
	goto ux
dX:
	aLk = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+20)) = uint8(aLk)
	At = p2 + 4
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = At
	XC = *(*int32)(unsafe.Add(a, uint32(b1)+1752))
	if uint32(XC) <= uint32(At) {
		p2 = At
		XA = XC
		goto uw
	}
	goto bg
uy:
	aLm = *(*int32)(unsafe.Add(a, uint32(b1)+196))
	aLn = *(*int32)(unsafe.Add(a, uint32(Au)+196))
	if aLm == aLn {
		b1 = Au
		goto uv
	}
	goto uz
tE:
	p5 = p4
uA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = *(*int32)(unsafe.Add(a, uint32(p5)))
	aLs = *(*int32)(unsafe.Add(a, uint32(jU)+64))
	if aLs != 0 {
		goto uB
	}
	p6 = p5 + 4
	if base.B2i32(uint32(p4) <= uint32(p6))&base.B2i32(uint32(p6) < uint32(p4+XG<<2)) != 0 {
		p5 = p6
		goto uA
	}
	aLu = *(*int32)(unsafe.Add(a, uint32(jU)+60))
	XI = jU
	XJ = p6
	Ax = aLu
	goto tF
uB:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cK
	XH = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(XH)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cK
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(XH)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = p5
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = jU
	aLt = *(*int32)(unsafe.Add(a, uint32(jU)+60))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aLt
	goto dP
tG:
	aLw = *(*int32)(unsafe.Add(a, uint32(Ay)+196))
	aLx = *(*int32)(unsafe.Add(a, uint32(cK)+196))
	if aLw == aLx {
		cK = Ay
		XE = Ax
		goto tD
	}
	goto tH
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aLA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if aLA == 0 {
		goto U
	}
	Az = *(*int32)(unsafe.Add(a, uint32(fV)))
	aLB = *(*int32)(unsafe.Add(a, uint32(Az)+16))
	*(*int32)(unsafe.Add(a, uint32(Az)+16)) = 4
	aLC = *(*int32)(unsafe.Add(a, uint32(i)+24))
	XL = *(*int32)(unsafe.Add(a, uint32(aLC)))
	f4 = XL + 848
	aLD = m.G0
	XM = 32
	ab = aLD - XM
	m.G0 = ab
	ed = *(*int32)(unsafe.Add(a, uint32(f4)+16))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ed
	aLE = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+8)))
	if ed != 0 {
		goto uC
	}
	XN = 0
uD:
	AA = XN << 2
	jV = ed + AA
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = jV
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = jV
	p7 = jV + AA
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = p7
	if ed == 0 {
		goto uE
	}
	aLF = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1 < uint32(aLF) {
		AC = ed
		p8 = jV
		goto dY
	}
	f5 = ed + 4
uF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AB = f5 + AA
	if uint32(AB) < uint32(p7) {
		goto uG
	}
uH:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = f5
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = AB
	AC = f5
	p8 = AB
dY:
	aLH = 0
	*(*uint16)(unsafe.Add(a, uint32(ab)+28)) = uint16(aLH)
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = XL + 856
	if p8 != p7 {
		goto uI
	}
uJ:
	j0 = ab + 8
	aLV = int32(*(*uint8)(unsafe.Add(a, uint32(j0)+20)))
	if aLV != 1 {
		goto B
	}
	XW = *(*int32)(unsafe.Add(a, uint32(j0)+16))
	bcj = *(*int64)(unsafe.Add(a, uint32(XW)))
	*(*int64)(unsafe.Add(a, uint32(XW))) = bcj + 256
	ay = *(*int32)(unsafe.Add(a, uint32(j0)+16))
	XX = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aLW = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aLX = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	XY = 32 - aLX
	XZ = int32(1) << (uint(XY) % 32)
	aLY = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if aLY != 0 {
		goto uK
	}
	AF = 0
uL:
	if uint32(XX+aLW) < uint32(int32(uint32(AF*3)>>2)) {
		goto B
	}
	X0 = 2
	if uint32(XX) < uint32(int32(uint32(AF)>>(uint(X0)%32))) {
		goto uM
	}
	X1 = XZ
uN:
	m.StepsLeft = b - 1
	aLZ = Fn1135(m, ay, X1)
	a = m.M
	b = m.StepsLeft
	if aLZ != 2 {
		goto B
	}
	X2 = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = X2
	asB = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(ay))) = asB + 256
	AG = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if AG == X2 {
		goto B
	}
	X3 = 32 - base.I32_wrap_i64(asB)&255
	X4 = int32(1) << (uint(X3) % 32)
	if 2 <= uint32(X3) {
		goto uO
	}
	qa = AG
	Yb = X4
uP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL4 = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = aL4 & -2
	Yc = Yb - 1
	if Yc != 0 {
		qa = qa + 4
		Yb = Yc
		goto uP
	}
uQ:
	Yd = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if Yd == 0 {
		goto B
	}
	asC = *(*int64)(unsafe.Add(a, uint32(ay)))
	Ye = base.I32_wrap_i64(asC) & 255
	Yf = 32 - Ye
	Yg = Ye
	f8 = Yd
	Yh = int32(1) << (uint(Yf) % 32)
	Yi = Yf
	j1 = 0
	asD = asC
uR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Yj = 2
	Yk = j1 << (uint(Yj) % 32)
	AH = f8 + Yk
	qb = *(*int32)(unsafe.Add(a, uint32(AH)))
	Yl = 0
	if base.B2i32(uint32(Yj) <= uint32(qb))&base.B2i32(qb&1 == Yl) == Yl {
		goto uS
	}
	AI = int32(uint32(qb) >> (uint(Yg) % 32))
	Ym = f8 + AI<<2
	Yn = *(*int32)(unsafe.Add(a, uint32(Ym)))
	if Yn&1 != 0 {
		goto uT
	}
	AL = AI
	AM = Ym
	AN = Yn
uU:
	if AL != j1 {
		goto uV
	}
	Yw = qb
	Yx = AN
uW:
	*(*int32)(unsafe.Add(a, uint32(AH))) = Yx
	*(*int32)(unsafe.Add(a, uint32(AM))) = Yw | 1
	bck = *(*int64)(unsafe.Add(a, uint32(ay)))
	aL9 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	AP = aL9
	AQ = j1
	JJ = bck
uX:
	if AP == 0 {
		goto B
	}
	Yy = base.I32_wrap_i64(JJ) & 255
	Yz = 32 - Yy
	YA = int32(1) << (uint(Yz) % 32)
	if uint32(AQ) < uint32(YA) {
		Yg = Yy
		f8 = AP
		Yh = YA
		Yi = Yz
		j1 = AQ
		asD = JJ
		goto uR
	}
B:
	aMa = int32(*(*uint8)(unsafe.Add(a, uint32(j0)+21)))
	if aMa != 1 {
		goto bi
	}
	qc = *(*int32)(unsafe.Add(a, uint32(j0)+16))
	aMb = *(*int32)(unsafe.Add(a, uint32(qc)+12))
	YB = aMb << 2
	if 12 <= uint32(YB) {
		goto uY
	}
	AR = 4
uZ:
	aMd = *(*int32)(unsafe.Add(a, uint32(qc)+8))
	if aMd == 0 {
		goto bi
	}
	aMe = int32(*(*uint8)(unsafe.Add(a, uint32(qc))))
	if int32(uint32(AR)>>(uint(32-aMe)%32)) != 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	aMf = Fn1135(m, qc, AR)
	a = m.M
	b = m.StepsLeft
bi:
	m.G0 = ab + 32
	*(*int32)(unsafe.Add(a, uint32(Az)+16)) = aLB
	z = i + 8
	aMg = int32(*(*uint8)(unsafe.Add(a, uint32(z)+24)))
	if aMg != 0 {
		goto u0
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
u1:
	goto tI
uC:
	XN = int32(1) << (uint(XM-aLE) % 32)
	goto uD
uE:
	AC = 0
	p8 = jV
	goto dY
uG:
	aLG = *(*int32)(unsafe.Add(a, uint32(f5)))
	if uint32(aLG) < 2 {
		f5 = f5 + 4
		goto uF
	}
	goto uH
uI:
	cL = AC
	f6 = p8
	jW = p7
u2:
	t++
	if t&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aLI = *(*int32)(unsafe.Add(a, uint32(f6)))
	AD = *(*int32)(unsafe.Add(a, uint32(aLI)+92))
	AE = AD & -1048576
	aLJ = *(*int32)(unsafe.Add(a, uint32(AE)))
	if aLJ != 0 {
		jX = cL
		jY = f6
		ee = jW
		goto ag
	}
	aLK = *(*int32)(unsafe.Add(a, uint32(AE)+32))
	aLL = *(*int32)(unsafe.Add(a, uint32(aLK)+12))
	if aLL != 4 {
		jX = cL
		jY = f6
		ee = jW
		goto ag
	}
	XO = AE - -64
	aLM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(XO+int32(uint32(AD)>>6)&16380-256)))))
	XP = int32(uint32(AD) >> 3)
	if int32(uint32(aLM)>>(uint(XP)%32))&1 != 0 {
		jX = cL
		jY = f6
		ee = jW
		goto ag
	}
	XQ = 1
	XR = XP&131071 + XQ
	aLN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(XO+int32(uint32(XR)>>3)&32764-256)))))
	if int32(uint32(aLN)>>(uint(XR)%32))&XQ != 0 {
		jX = cL
		jY = f6
		ee = jW
		goto ag
	}
	aLO = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if aLO&1 != 0 {
		goto u3
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
u4:
	aLQ = *(*int32)(unsafe.Add(a, uint32(f4)+20))
	XT = 1
	*(*int32)(unsafe.Add(a, uint32(f4)+20)) = aLQ - XT
	*(*uint8)(unsafe.Add(a, uint32(ab)+29)) = uint8(XT)
	aLR = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	aLS = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	aLT = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	jX = aLR
	jY = aLS
	ee = aLT
ag:
	XU = 4
	f7 = jY + XU
	jZ = jX + XU
u5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = jZ
	if uint32(ee) <= uint32(f7) {
		goto u6
	}
	XV = 4
	aLU = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if uint32(aLU) < 2 {
		f7 = f7 + XV
		jZ = jZ + XV
		goto u5
	}
u6:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = f7
	if f7 != ee {
		cL = jZ
		f6 = f7
		jW = ee
		goto u2
	}
	goto uJ
u3:
	XS = 1
	*(*int32)(unsafe.Add(a, uint32(cL))) = XS
	aLP = *(*int32)(unsafe.Add(a, uint32(f4)+24))
	*(*int32)(unsafe.Add(a, uint32(f4)+24)) = aLP + XS
	goto u4
uK:
	AF = XZ
	goto uL
uM:
	X1 = X0 << (uint(XY) % 32)
	goto uN
uO:
	ef = AG
	X5 = X4 & -4
u7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL0 = *(*int32)(unsafe.Add(a, uint32(ef)))
	p9 = -2
	*(*int32)(unsafe.Add(a, uint32(ef))) = aL0 & p9
	X6 = 4
	X7 = ef + X6
	aL1 = *(*int32)(unsafe.Add(a, uint32(X7)))
	*(*int32)(unsafe.Add(a, uint32(X7))) = aL1 & p9
	X8 = ef + 8
	aL2 = *(*int32)(unsafe.Add(a, uint32(X8)))
	*(*int32)(unsafe.Add(a, uint32(X8))) = aL2 & p9
	X9 = ef + 12
	aL3 = *(*int32)(unsafe.Add(a, uint32(X9)))
	*(*int32)(unsafe.Add(a, uint32(X9))) = aL3 & p9
	Ya = X5 - X6
	if Ya != 0 {
		ef = ef + 16
		X5 = Ya
		goto u7
	}
	goto uQ
uS:
	AP = f8
	AQ = j1 + 1
	JJ = asD
	goto uX
uT:
	Yo = -1
	AJ = 1
	Yp = AI
u8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Yq = 1
	AK = (AJ + Yp) & int32(int64(Yo<<(uint(Yi)%32))^int64(Yo))
	Yr = f8 + AK<<2
	Ys = *(*int32)(unsafe.Add(a, uint32(Yr)))
	if Ys&Yq != 0 {
		AJ = AJ + Yq
		Yp = AK
		goto u8
	}
	AL = AK
	AM = Yr
	AN = Ys
	goto uU
uV:
	AO = 2
	Yt = f8 + Yh<<(uint(AO)%32)
	Yu = Yt + AL<<(uint(AO)%32)
	Yv = Yt + Yk
	aL5 = *(*int32)(unsafe.Add(a, uint32(Yv)))
	if uint32(AO) <= uint32(AN) {
		goto u9
	}
va:
	*(*int32)(unsafe.Add(a, uint32(Yu))) = aL5
	aL7 = *(*int32)(unsafe.Add(a, uint32(AM)))
	aL8 = *(*int32)(unsafe.Add(a, uint32(AH)))
	Yw = aL8
	Yx = aL7
	goto uW
u9:
	aL6 = *(*int32)(unsafe.Add(a, uint32(Yu)))
	*(*int32)(unsafe.Add(a, uint32(Yv))) = aL6
	goto va
uY:
	YC = 1
	aMc = base.I32_div_u_s(YB|2, int32(3))
	AR = YC << (uint(0-base.I32_clz(aMc-YC)) % 32)
	goto uZ
bj:
	aMA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	if aMA != 0 {
		goto dQ
	}
	goto u1
dZ:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	goto bj
vb:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
u0:
	aMh = int32(*(*uint8)(unsafe.Add(a, uint32(z)+20)))
	if aMh == 0 {
		goto vb
	}
	aMi = *(*int32)(unsafe.Add(a, uint32(z)+16))
	AS = aMi + 4
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = AS
	YD = *(*int32)(unsafe.Add(a, uint32(z)+12))
	YE = *(*int32)(unsafe.Add(a, uint32(YD)+60))
	if uint32(YE) <= uint32(AS) {
		goto vc
	}
vd:
	aMk = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+20)) = uint8(aMk)
	aMl = *(*int32)(unsafe.Add(a, uint32(z)+8))
	AT = aMl + 4
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = AT
	AU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	YF = *(*int32)(unsafe.Add(a, uint32(AU)+1752))
	if uint32(AT) < uint32(YF) {
		goto d0
	}
	qd = AT
	YG = YF
ve:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aMm = *(*int32)(unsafe.Add(a, uint32(AU)+1756))
	if uint32(YG+aMm<<2) <= uint32(qd) {
		goto d0
	}
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = qe
	AV = *(*int32)(unsafe.Add(a, uint32(qe)+60))
	aMn = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+20)) = uint8(aMn)
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = AV
	YH = *(*int32)(unsafe.Add(a, uint32(qe)+60))
	if uint32(YH) <= uint32(AV) {
		goto vf
	}
vg:
	aMp = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+20)) = uint8(aMp)
	AW = qd + 4
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = AW
	YI = *(*int32)(unsafe.Add(a, uint32(AU)+1752))
	if uint32(YI) <= uint32(AW) {
		qd = AW
		YG = YI
		goto ve
	}
d0:
	YJ = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+24)) = uint8(YJ)
	YK = *(*int32)(unsafe.Add(a, uint32(z)))
	AX = *(*int32)(unsafe.Add(a, uint32(YK)+192))
	if AX == YJ {
		goto dZ
	}
	aMq = *(*int32)(unsafe.Add(a, uint32(AX)+196))
	aMr = *(*int32)(unsafe.Add(a, uint32(YK)+196))
	if aMq != aMr {
		goto dZ
	}
	b2 = AX
vh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	AY = *(*int32)(unsafe.Add(a, uint32(b2)+1752))
	YL = 0
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = YL
	*(*uint8)(unsafe.Add(a, uint32(z)+12)) = uint8(YL)
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = AY
	YM = *(*int32)(unsafe.Add(a, uint32(b2)+1752))
	if uint32(AY) < uint32(YM) {
		goto bk
	}
	qf = AY
	YN = YM
vi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aMs = *(*int32)(unsafe.Add(a, uint32(b2)+1756))
	if uint32(YN+aMs<<2) <= uint32(qf) {
		goto bk
	}
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = qg
	AZ = *(*int32)(unsafe.Add(a, uint32(qg)+60))
	aMt = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+20)) = uint8(aMt)
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = AZ
	YO = *(*int32)(unsafe.Add(a, uint32(qg)+60))
	if uint32(AZ) < uint32(YO) {
		goto d1
	}
	aMu = *(*int32)(unsafe.Add(a, uint32(qg)+64))
	if uint32(YO+aMu<<2) <= uint32(AZ) {
		goto d1
	}
	aMv = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+24)) = uint8(aMv)
	goto bj
bl:
	goto bj
vc:
	aMj = *(*int32)(unsafe.Add(a, uint32(YD)+64))
	if uint32(AS) < uint32(YE+aMj<<2) {
		goto bl
	}
	goto vd
vf:
	aMo = *(*int32)(unsafe.Add(a, uint32(qe)+64))
	if uint32(AV) < uint32(YH+aMo<<2) {
		goto bl
	}
	goto vg
vj:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	goto bl
bk:
	aMx = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+24)) = uint8(aMx)
	A1 = *(*int32)(unsafe.Add(a, uint32(b2)+192))
	if A1 != 0 {
		goto vk
	}
vl:
	goto vj
d1:
	aMw = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+20)) = uint8(aMw)
	A0 = qf + 4
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = A0
	YP = *(*int32)(unsafe.Add(a, uint32(b2)+1752))
	if uint32(YP) <= uint32(A0) {
		qf = A0
		YN = YP
		goto vi
	}
	goto bk
vk:
	aMy = *(*int32)(unsafe.Add(a, uint32(b2)+196))
	aMz = *(*int32)(unsafe.Add(a, uint32(A1)+196))
	if aMy == aMz {
		b2 = A1
		goto vh
	}
	goto vl
tJ:
	A2 = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if A2 == 0 {
		goto bm
	}
	aMD = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	aME = int32(*(*uint8)(unsafe.Add(a, uint32(aMD+A2-1))))
	if aME != 0 {
		goto bm
	}
	YR = A2
vm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aMF = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aMG = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	aMH = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	YS = 1
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aMH+YR-YS))))
	*(*uint8)(unsafe.Add(a, uint32(aMF+aMG))) = uint8(eg)
	aMI = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	*(*int32)(unsafe.Add(a, uint32(g)+2404)) = aMI + YS
	aMJ = m.G0
	j2 = aMJ - 16
	m.G0 = j2
	m.StepsLeft = b - 1
	aMK = Fn914(m, 25349928, j2)
	a = m.M
	b = m.StepsLeft
	if uint32(eg) < 127 {
		goto vn
	}
	m.StepsLeft = b - 1
	Fn10874(m, eg, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	aMR = m.G0
	j3 = aMR - 16
	m.G0 = j3
	switch int32(-33) {
	case 0:
		goto vo
	case 1:
		f9 = 128
		goto bn
	default:
	}
	Y2 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Y2 != 0 {
		goto vp
	}
	Y3 = 127
vq:
	aMU = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	j4 = aMU
vr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(j4) {
		goto vs
	}
	Y4 = j4 << 4
	aMV = int32(*(*uint8)(unsafe.Add(a, uint32(Y4)+uint32(_consts[13]))))
	if aMV == Y3 {
		f9 = j4
		goto bn
	}
	Y5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y4)+uint32(_consts[14]))))
	if Y5 != 127 {
		j4 = Y5
		goto vr
	}
	m.StepsLeft = b - 1
	aMW = Fn3719(m, 33)
	a = m.M
	b = m.StepsLeft
	Y6 = 66
	Y7 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Y7 == 0 {
		A3 = Y6
		goto d2
	}
	aMX = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(aMX+Y7-1))))
	if base.B2i32(j5 == 0)|base.B2i32(j5 == 127) != 0 {
		A3 = Y6
		goto d2
	}
	if 127 <= uint32(j5) {
		goto vt
	}
	aMY = int32(*(*uint8)(unsafe.Add(a, uint32(j5<<4)+uint32(_consts[15]))))
	A3 = aMY
d2:
	m.StepsLeft = b - 1
	aMZ = Fn3719(m, A3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j3)+4)) = aMZ
	*(*int32)(unsafe.Add(a, uint32(j3))) = aMW
	m.StepsLeft = b - 1
	aM0 = Fn10873(m, 8451942, j3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aM0
	base.Wasm_trap_unreachable()
	for {
	}
vu:
	aMN = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aMO = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	aMP = 128
	*(*uint8)(unsafe.Add(a, uint32(aMN+aMO))) = uint8(aMP)
	aMQ = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	*(*int32)(unsafe.Add(a, uint32(g)+2404)) = aMQ + 1
	goto bm
vv:
	Y1 = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if Y1 != 0 {
		YR = Y1
		goto vm
	}
	goto vu
vw:
	Y0 = 0
	m.StepsLeft = b - 1
	Fn10874(m, Y0, Y0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vx:
	YZ = 0
	m.StepsLeft = b - 1
	Fn10874(m, YZ, YZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vn:
	bcl = int64(*(*int32)(unsafe.Add(a, uint32(j2)+8)))
	bcm = *(*int64)(unsafe.Add(a, uint32(j2)))
	asE = bcl + bcm*1000000000
	YT = c - -64 + eg<<3
	JK = *(*int64)(unsafe.Add(a, uint32(YT)))
	if uint64(asE) < uint64(JK) {
		goto vy
	}
	tL = asE
vz:
	if eg != 0 {
		goto vA
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = tL
	YV = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if YV == 0 {
		goto vw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = YV - 1
	bcn = *(*int64)(unsafe.Add(a, uint32(c)+64))
	JL = bcn
vB:
	asF = 9223372036854775807
	tM = tL - JL
	if uint64(asF) <= uint64(tM) {
		goto vC
	}
	asG = tM
vD:
	if 0 < tM {
		goto vE
	}
	asH = tM
vF:
	if uint64(JL) < uint64(tL) {
		goto vG
	}
	JM = asH
vH:
	YW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if YW != 0 {
		goto vI
	}
vJ:
	*(*int64)(unsafe.Add(a, uint32(YT))) = 0
	YY = c + eg<<3
	bcp = *(*int64)(unsafe.Add(a, uint32(YY)+1104))
	*(*int64)(unsafe.Add(a, uint32(YY)+1104)) = bcp + JM
	m.G0 = j2 + 16
	goto vv
vy:
	aML = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aML)
	tL = JK
	goto vz
vA:
	YU = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if YU == 0 {
		goto vx
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = YU - 1
	JL = JK
	goto vB
vC:
	asG = asF
	goto vD
vE:
	asH = int64(-9223372036854775807 - 1)
	goto vF
vG:
	JM = asG
	goto vH
vI:
	aMM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	YX = aMM + YW*2176 + eg<<3 - 2072
	bco = *(*int64)(unsafe.Add(a, uint32(YX)))
	*(*int64)(unsafe.Add(a, uint32(YX))) = bco + JM
	goto vJ
vK:
	aM1 = m.G0
	cM = aM1 - 16
	m.G0 = cM
	Y8 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Y8 == 0 {
		goto vL
	}
	aM4 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aM5 = int32(*(*uint8)(unsafe.Add(a, uint32(aM4+Y8-1))))
	m.StepsLeft = b - 1
	aM6 = Fn914(m, 25349928, cM)
	a = m.M
	b = m.StepsLeft
	bcs = int64(*(*int32)(unsafe.Add(a, uint32(cM)+8)))
	bct = *(*int64)(unsafe.Add(a, uint32(cM)))
	JN = bcs + bct*1000000000
	Y9 = 127
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aM5 == Y9 {
		goto vM
	}
	if j6 == 0 {
		Za = Y9
		goto d3
	}
	aM7 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	A4 = int32(*(*uint8)(unsafe.Add(a, uint32(aM7+j6-1))))
	if 127 <= uint32(A4) {
		Za = A4
		goto d3
	}
	asI = *(*int64)(unsafe.Add(a, uint32(c - -64 + A4<<3)))
	if uint64(asI) <= uint64(JN) {
		goto vN
	}
	aM8 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aM8)
	qh = j6
	tN = asI
bo:
	aM9 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(aM9+qh))) = uint8(f9)
	aNa = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aNa + 1
	if 127 <= uint32(f9) {
		goto vO
	}
	*(*int64)(unsafe.Add(a, uint32(c+f9<<3)+64)) = tN
	m.G0 = cM + 16
	Zb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	if Zb == 0 {
		goto d4
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	Zc = Zb << 3
	A6 = Zc - 8
	Zd = 24
	if A6&Zd != Zd {
		goto vP
	}
	Zi = A5
vQ:
	if uint32(A6) < 24 {
		goto d4
	}
	bG = Zi
vR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qj = 0
	aNd = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	aNe = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.StepsLeft = b - 1
	m.T0[aNe].(func(*base.Module, int32, int32, int32))(m, ax, qj, aNd)
	a = m.M
	b = m.StepsLeft
	aNf = *(*int32)(unsafe.Add(a, uint32(bG+12)))
	aNg = *(*int32)(unsafe.Add(a, uint32(bG+8)))
	m.StepsLeft = b - 1
	m.T0[aNg].(func(*base.Module, int32, int32, int32))(m, ax, qj, aNf)
	a = m.M
	b = m.StepsLeft
	aNh = *(*int32)(unsafe.Add(a, uint32(bG+20)))
	aNi = *(*int32)(unsafe.Add(a, uint32(bG+16)))
	m.StepsLeft = b - 1
	m.T0[aNi].(func(*base.Module, int32, int32, int32))(m, ax, qj, aNh)
	a = m.M
	b = m.StepsLeft
	aNj = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	aNk = *(*int32)(unsafe.Add(a, uint32(bG+24)))
	m.StepsLeft = b - 1
	m.T0[aNk].(func(*base.Module, int32, int32, int32))(m, ax, qj, aNj)
	a = m.M
	b = m.StepsLeft
	Zj = bG + 32
	if Zj != Zc+A5 {
		bG = Zj
		goto vR
	}
d4:
	A7 = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if A7 == 0 {
		goto bp
	}
	aNl = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	aNm = int32(*(*uint8)(unsafe.Add(a, uint32(aNl+A7-1))))
	if aNm != 0 {
		goto bp
	}
	Zk = A7
vS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aNn = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aNo = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	aNp = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	Zl = 1
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aNp+Zk-Zl))))
	*(*uint8)(unsafe.Add(a, uint32(aNn+aNo))) = uint8(eh)
	aNq = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	*(*int32)(unsafe.Add(a, uint32(g)+2404)) = aNq + Zl
	aNr = m.G0
	j7 = aNr - 16
	m.G0 = j7
	m.StepsLeft = b - 1
	aNs = Fn914(m, 25349928, j7)
	a = m.M
	b = m.StepsLeft
	if uint32(eh) < 127 {
		goto vT
	}
	m.StepsLeft = b - 1
	Fn10874(m, eh, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vs:
	m.StepsLeft = b - 1
	Fn10874(m, j4, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	m.G0 = j3 + 16
	goto vK
vo:
	f9 = 127
	goto bn
vp:
	aMS = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aMT = int32(*(*uint8)(unsafe.Add(a, uint32(aMS+Y2-1))))
	Y3 = aMT
	goto vq
vt:
	m.StepsLeft = b - 1
	Fn10874(m, j5, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vO:
	m.StepsLeft = b - 1
	Fn10874(m, f9, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	m.StepsLeft = b - 1
	Fn10874(m, Za, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vL:
	m.StepsLeft = b - 1
	aM2 = Fn914(m, 25349928, cM)
	a = m.M
	b = m.StepsLeft
	bcq = int64(*(*int32)(unsafe.Add(a, uint32(cM)+8)))
	bcr = *(*int64)(unsafe.Add(a, uint32(cM)))
	aM3 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	qh = aM3
	tN = bcq + bcr*1000000000
	goto bo
vM:
	qh = j6
	tN = JN
	goto bo
vN:
	qh = j6
	tN = JN
	goto bo
vP:
	Ze = 3
	qi = A5
	Zf = 0 - (int32(uint32(A6)>>(uint(Ze)%32))+1)&Ze
vU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aNb = *(*int32)(unsafe.Add(a, uint32(qi+4)))
	aNc = *(*int32)(unsafe.Add(a, uint32(qi)))
	m.StepsLeft = b - 1
	m.T0[aNc].(func(*base.Module, int32, int32, int32))(m, ax, 0, aNb)
	a = m.M
	b = m.StepsLeft
	Zg = qi + 8
	Zh = Zf + 1
	if Zh != 0 {
		qi = Zg
		Zf = Zh
		goto vU
	}
	Zi = Zg
	goto vQ
bp:
	aNz = m.G0
	j8 = aNz - 16
	m.G0 = j8
	switch int32(-35) {
	case 0:
		goto vV
	case 1:
		ga = 128
		goto bq
	default:
	}
	Zv = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Zv != 0 {
		goto vW
	}
	Zw = 127
vX:
	aNC = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	j9 = aNC
vY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(j9) {
		goto vZ
	}
	Zx = j9 << 4
	aND = int32(*(*uint8)(unsafe.Add(a, uint32(Zx)+uint32(_consts[13]))))
	if aND == Zw {
		ga = j9
		goto bq
	}
	Zy = int32(*(*uint8)(unsafe.Add(a, uint32(Zx)+uint32(_consts[14]))))
	if Zy != 127 {
		j9 = Zy
		goto vY
	}
	m.StepsLeft = b - 1
	aNE = Fn3719(m, 31)
	a = m.M
	b = m.StepsLeft
	Zz = 66
	ZA = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ZA == 0 {
		A8 = Zz
		goto d5
	}
	aNF = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(aNF+ZA-1))))
	if base.B2i32(ka == 0)|base.B2i32(ka == 127) != 0 {
		A8 = Zz
		goto d5
	}
	if 127 <= uint32(ka) {
		goto v0
	}
	aNG = int32(*(*uint8)(unsafe.Add(a, uint32(ka<<4)+uint32(_consts[15]))))
	A8 = aNG
d5:
	m.StepsLeft = b - 1
	aNH = Fn3719(m, A8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j8)+4)) = aNH
	*(*int32)(unsafe.Add(a, uint32(j8))) = aNE
	m.StepsLeft = b - 1
	aNI = Fn10873(m, 8451942, j8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aNI
	base.Wasm_trap_unreachable()
	for {
	}
v1:
	aNv = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aNw = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	aNx = 128
	*(*uint8)(unsafe.Add(a, uint32(aNv+aNw))) = uint8(aNx)
	aNy = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	*(*int32)(unsafe.Add(a, uint32(g)+2404)) = aNy + 1
	goto bp
v2:
	Zu = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if Zu != 0 {
		Zk = Zu
		goto vS
	}
	goto v1
v3:
	Zt = 0
	m.StepsLeft = b - 1
	Fn10874(m, Zt, Zt)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v4:
	Zs = 0
	m.StepsLeft = b - 1
	Fn10874(m, Zs, Zs)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vT:
	bcu = int64(*(*int32)(unsafe.Add(a, uint32(j7)+8)))
	bcv = *(*int64)(unsafe.Add(a, uint32(j7)))
	asJ = bcu + bcv*1000000000
	Zm = c - -64 + eh<<3
	JO = *(*int64)(unsafe.Add(a, uint32(Zm)))
	if uint64(asJ) < uint64(JO) {
		goto v5
	}
	tO = asJ
v6:
	if eh != 0 {
		goto v7
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = tO
	Zo = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Zo == 0 {
		goto v3
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = Zo - 1
	bcw = *(*int64)(unsafe.Add(a, uint32(c)+64))
	JP = bcw
v8:
	asK = 9223372036854775807
	tP = tO - JP
	if uint64(asK) <= uint64(tP) {
		goto v9
	}
	asL = tP
wa:
	if 0 < tP {
		goto wb
	}
	asM = tP
wc:
	if uint64(JP) < uint64(tO) {
		goto wd
	}
	JQ = asM
we:
	Zp = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if Zp != 0 {
		goto wf
	}
wg:
	*(*int64)(unsafe.Add(a, uint32(Zm))) = 0
	Zr = c + eh<<3
	bcy = *(*int64)(unsafe.Add(a, uint32(Zr)+1104))
	*(*int64)(unsafe.Add(a, uint32(Zr)+1104)) = bcy + JQ
	m.G0 = j7 + 16
	goto v2
v5:
	aNt = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aNt)
	tO = JO
	goto v6
v7:
	Zn = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Zn == 0 {
		goto v4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = Zn - 1
	JP = JO
	goto v8
v9:
	asL = asK
	goto wa
wb:
	asM = int64(-9223372036854775807 - 1)
	goto wc
wd:
	JQ = asL
	goto we
wf:
	aNu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Zq = aNu + Zp*2176 + eh<<3 - 2072
	bcx = *(*int64)(unsafe.Add(a, uint32(Zq)))
	*(*int64)(unsafe.Add(a, uint32(Zq))) = bcx + JQ
	goto wg
wh:
	aNJ = m.G0
	cN = aNJ - 16
	m.G0 = cN
	ZB = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ZB == 0 {
		goto wi
	}
	aNM = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aNN = int32(*(*uint8)(unsafe.Add(a, uint32(aNM+ZB-1))))
	m.StepsLeft = b - 1
	aNO = Fn914(m, 25349928, cN)
	a = m.M
	b = m.StepsLeft
	bcB = int64(*(*int32)(unsafe.Add(a, uint32(cN)+8)))
	bcC = *(*int64)(unsafe.Add(a, uint32(cN)))
	JR = bcB + bcC*1000000000
	ZC = 127
	kb = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aNN == ZC {
		goto wj
	}
	if kb == 0 {
		ZD = ZC
		goto d6
	}
	aNP = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(aNP+kb-1))))
	if 127 <= uint32(A9) {
		ZD = A9
		goto d6
	}
	asN = *(*int64)(unsafe.Add(a, uint32(c - -64 + A9<<3)))
	if uint64(asN) <= uint64(JR) {
		goto wk
	}
	aNQ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aNQ)
	qk = kb
	tQ = asN
br:
	aNR = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(aNR+qk))) = uint8(ga)
	aNS = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aNS + 1
	if 127 <= uint32(ga) {
		goto wl
	}
	*(*int64)(unsafe.Add(a, uint32(c+ga<<3)+64)) = tQ
	m.G0 = cN + 16
	aI = g + 2632
	ZE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	if ZE == 0 {
		goto d7
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	ZF = ZE << 3
	Bb = ZF - 8
	ZG = 24
	if Bb&ZG != ZG {
		goto wm
	}
	ZL = Ba
wn:
	if uint32(Bb) < 24 {
		goto d7
	}
	bH = ZL
wo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aNV = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	aNW = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.StepsLeft = b - 1
	m.T0[aNW].(func(*base.Module, int32, int32))(m, aI, aNV)
	a = m.M
	b = m.StepsLeft
	aNX = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	aNY = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	m.StepsLeft = b - 1
	m.T0[aNY].(func(*base.Module, int32, int32))(m, aI, aNX)
	a = m.M
	b = m.StepsLeft
	aNZ = *(*int32)(unsafe.Add(a, uint32(bH+20)))
	aN0 = *(*int32)(unsafe.Add(a, uint32(bH+16)))
	m.StepsLeft = b - 1
	m.T0[aN0].(func(*base.Module, int32, int32))(m, aI, aNZ)
	a = m.M
	b = m.StepsLeft
	aN1 = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	aN2 = *(*int32)(unsafe.Add(a, uint32(bH+24)))
	m.StepsLeft = b - 1
	m.T0[aN2].(func(*base.Module, int32, int32))(m, aI, aN1)
	a = m.M
	b = m.StepsLeft
	ZM = bH + 32
	if ZM != Ba+ZF {
		bH = ZM
		goto wo
	}
d7:
	ZN = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if ZN != 0 {
		goto wp
	}
	ZO = 127
wq:
	gb = ZO & 255
	aN5 = m.G0
	kc = aN5 - 16
	m.G0 = kc
	m.StepsLeft = b - 1
	aN6 = Fn914(m, 25349928, kc)
	a = m.M
	b = m.StepsLeft
	if uint32(gb) < 127 {
		goto wr
	}
	m.StepsLeft = b - 1
	Fn10874(m, gb, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vZ:
	m.StepsLeft = b - 1
	Fn10874(m, j9, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	m.G0 = j8 + 16
	goto wh
vV:
	ga = 127
	goto bq
vW:
	aNA = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aNB = int32(*(*uint8)(unsafe.Add(a, uint32(aNA+Zv-1))))
	Zw = aNB
	goto vX
v0:
	m.StepsLeft = b - 1
	Fn10874(m, ka, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wl:
	m.StepsLeft = b - 1
	Fn10874(m, ga, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	m.StepsLeft = b - 1
	Fn10874(m, ZD, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wi:
	m.StepsLeft = b - 1
	aNK = Fn914(m, 25349928, cN)
	a = m.M
	b = m.StepsLeft
	bcz = int64(*(*int32)(unsafe.Add(a, uint32(cN)+8)))
	bcA = *(*int64)(unsafe.Add(a, uint32(cN)))
	aNL = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	qk = aNL
	tQ = bcz + bcA*1000000000
	goto br
wj:
	qk = kb
	tQ = JR
	goto br
wk:
	qk = kb
	tQ = JR
	goto br
wm:
	ZH = 3
	ql = Ba
	ZI = 0 - (int32(uint32(Bb)>>(uint(ZH)%32))+1)&ZH
ws:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aNT = *(*int32)(unsafe.Add(a, uint32(ql+4)))
	aNU = *(*int32)(unsafe.Add(a, uint32(ql)))
	m.StepsLeft = b - 1
	m.T0[aNU].(func(*base.Module, int32, int32))(m, aI, aNT)
	a = m.M
	b = m.StepsLeft
	ZJ = ql + 8
	ZK = ZI + 1
	if ZK != 0 {
		ql = ZJ
		ZI = ZK
		goto ws
	}
	ZL = ZJ
	goto wn
wp:
	aN3 = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	aN4 = int32(*(*uint8)(unsafe.Add(a, uint32(aN3+ZN-1))))
	ZO = aN4
	goto wq
wt:
	ZX = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if ZX == 0 {
		goto wu
	}
	Bg = ZX
wv:
	aOo = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	aOp = int32(*(*uint8)(unsafe.Add(a, uint32(aOo+Bg-1))))
	if aOp != 0 {
		goto K
	}
	Z5 = Bg
ww:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aOq = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aOr = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	aOs = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	Z6 = 1
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aOs+Z5-Z6))))
	*(*uint8)(unsafe.Add(a, uint32(aOq+aOr))) = uint8(ei)
	aOt = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	*(*int32)(unsafe.Add(a, uint32(g)+2404)) = aOt + Z6
	aOu = m.G0
	ke = aOu - 16
	m.G0 = ke
	m.StepsLeft = b - 1
	aOv = Fn914(m, 25349928, ke)
	a = m.M
	b = m.StepsLeft
	if uint32(ei) < 127 {
		goto wx
	}
	m.StepsLeft = b - 1
	Fn10874(m, ei, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wy:
	ZW = 0
	m.StepsLeft = b - 1
	Fn10874(m, ZW, ZW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wz:
	ZV = 0
	m.StepsLeft = b - 1
	Fn10874(m, ZV, ZV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wr:
	bcD = int64(*(*int32)(unsafe.Add(a, uint32(kc)+8)))
	bcE = *(*int64)(unsafe.Add(a, uint32(kc)))
	asO = bcD + bcE*1000000000
	ZP = c - -64 + gb<<3
	JS = *(*int64)(unsafe.Add(a, uint32(ZP)))
	if uint64(asO) < uint64(JS) {
		goto wA
	}
	tR = asO
wB:
	if gb != 0 {
		goto wC
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = tR
	ZR = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ZR == 0 {
		goto wy
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = ZR - 1
	bcF = *(*int64)(unsafe.Add(a, uint32(c)+64))
	JT = bcF
wD:
	asP = 9223372036854775807
	tS = tR - JT
	if uint64(asP) <= uint64(tS) {
		goto wE
	}
	asQ = tS
wF:
	if 0 < tS {
		goto wG
	}
	asR = tS
wH:
	if uint64(JT) < uint64(tR) {
		goto wI
	}
	JU = asR
wJ:
	ZS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ZS != 0 {
		goto wK
	}
wL:
	*(*int64)(unsafe.Add(a, uint32(ZP))) = 0
	ZU = c + gb<<3
	bcH = *(*int64)(unsafe.Add(a, uint32(ZU)+1104))
	*(*int64)(unsafe.Add(a, uint32(ZU)+1104)) = bcH + JU
	m.G0 = kc + 16
	goto wt
wA:
	aN7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aN7)
	tR = JS
	goto wB
wC:
	ZQ = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ZQ == 0 {
		goto wz
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = ZQ - 1
	JT = JS
	goto wD
wE:
	asQ = asP
	goto wF
wG:
	asR = int64(-9223372036854775807 - 1)
	goto wH
wI:
	JU = asQ
	goto wJ
wK:
	aN8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ZT = aN8 + ZS*2176 + gb<<3 - 2072
	bcG = *(*int64)(unsafe.Add(a, uint32(ZT)))
	*(*int64)(unsafe.Add(a, uint32(ZT))) = bcG + JU
	goto wL
K:
	aOC = m.G0
	kf = aOC - 16
	m.G0 = kf
	switch int32(-34) {
	case 0:
		goto wM
	case 1:
		gc = 128
		goto bs
	default:
	}
	aag = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aag != 0 {
		goto wN
	}
	aah = 127
wO:
	aOF = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	kg = aOF
wP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(kg) {
		goto wQ
	}
	aai = kg << 4
	aOG = int32(*(*uint8)(unsafe.Add(a, uint32(aai)+uint32(_consts[13]))))
	if aOG == aah {
		gc = kg
		goto bs
	}
	aaj = int32(*(*uint8)(unsafe.Add(a, uint32(aai)+uint32(_consts[14]))))
	if aaj != 127 {
		kg = aaj
		goto wP
	}
	m.StepsLeft = b - 1
	aOH = Fn3719(m, 32)
	a = m.M
	b = m.StepsLeft
	aak = 66
	aal = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aal == 0 {
		Bh = aak
		goto d8
	}
	aOI = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(aOI+aal-1))))
	if base.B2i32(kh == 0)|base.B2i32(kh == 127) != 0 {
		Bh = aak
		goto d8
	}
	if 127 <= uint32(kh) {
		goto wR
	}
	aOJ = int32(*(*uint8)(unsafe.Add(a, uint32(kh<<4)+uint32(_consts[15]))))
	Bh = aOJ
d8:
	m.StepsLeft = b - 1
	aOK = Fn3719(m, Bh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(kf)+4)) = aOK
	*(*int32)(unsafe.Add(a, uint32(kf))) = aOH
	m.StepsLeft = b - 1
	aOL = Fn10873(m, 8451942, kf)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aOL
	base.Wasm_trap_unreachable()
	for {
	}
wu:
	ZY = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	if ZY == 0 {
		goto K
	}
	aN9 = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aOa = int32(*(*uint8)(unsafe.Add(a, uint32(aN9+ZY-1))))
	if aOa != 128 {
		goto K
	}
	aOb = m.G0
	aW = aOb - 16
	m.G0 = aW
	ZZ = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if ZZ != 0 {
		goto wS
	}
	Z2 = 0
	m.StepsLeft = b - 1
	Fn10874(m, Z2, Z2)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wT:
	Z4 = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if Z4 == 0 {
		goto K
	}
	Bg = Z4
	goto wv
d9:
	m.StepsLeft = b - 1
	Fn10874(m, Z3, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wS:
	Bc = ZZ - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = Bc
	if Bc == 0 {
		goto ea
	}
	Bd = Bc
wU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aOc = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(aOc+Bd-1))))
	if uint32((Be-127)&255) < 2 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = Bd - 1
	if Be != 0 {
		goto wV
	}
	asS = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	aOd = Fn914(m, 25349928, aW)
	a = m.M
	b = m.StepsLeft
	bcI = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	asT = 9223372036854775807
	bcJ = int64(*(*int32)(unsafe.Add(a, uint32(aW)+8)))
	bcK = *(*int64)(unsafe.Add(a, uint32(aW)))
	asU = bcJ + bcK*1000000000
	tT = asU - asS
	if uint64(asT) <= uint64(tT) {
		goto wW
	}
	asV = tT
wX:
	if 0 < tT {
		goto wY
	}
	asW = tT
wZ:
	if uint64(asS) < uint64(asU) {
		goto w0
	}
	asX = asW
w1:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = bcI + asX
	Z0 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Z0 == 0 {
		goto w2
	}
	aOg = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aOh = int32(*(*uint8)(unsafe.Add(a, uint32(aOg+Z0-1))))
	m.StepsLeft = b - 1
	aOi = Fn914(m, 25349928, aW)
	a = m.M
	b = m.StepsLeft
	bcN = int64(*(*int32)(unsafe.Add(a, uint32(aW)+8)))
	bcO = *(*int64)(unsafe.Add(a, uint32(aW)))
	JV = bcN + bcO*1000000000
	kd = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aOh == 127 {
		goto w3
	}
	if kd == 0 {
		goto w4
	}
	aOj = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(aOj+kd-1))))
	if 127 <= uint32(Bf) {
		Z3 = Bf
		goto d9
	}
	asY = *(*int64)(unsafe.Add(a, uint32(c - -64 + Bf<<3)))
	if uint64(asY) <= uint64(JV) {
		goto w5
	}
	aOk = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aOk)
	qm = kd
	tU = asY
bt:
	aOl = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aOm = 0
	*(*uint8)(unsafe.Add(a, uint32(aOl+qm))) = uint8(aOm)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = tU
	aOn = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aOn + 1
w6:
	Z1 = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if Z1 != 0 {
		Bd = Z1
		goto wU
	}
ea:
	m.G0 = aW + 16
	goto wT
wV:
	m.StepsLeft = b - 1
	Fn3730(m, c, Be)
	a = m.M
	b = m.StepsLeft
	goto w6
wW:
	asV = asT
	goto wX
wY:
	asW = int64(-9223372036854775807 - 1)
	goto wZ
w0:
	asX = asV
	goto w1
w2:
	m.StepsLeft = b - 1
	aOe = Fn914(m, 25349928, aW)
	a = m.M
	b = m.StepsLeft
	bcL = int64(*(*int32)(unsafe.Add(a, uint32(aW)+8)))
	bcM = *(*int64)(unsafe.Add(a, uint32(aW)))
	aOf = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	qm = aOf
	tU = bcL + bcM*1000000000
	goto bt
w3:
	qm = kd
	tU = JV
	goto bt
w4:
	Z3 = 127
	goto d9
w5:
	qm = kd
	tU = JV
	goto bt
w7:
	aOy = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aOz = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	aOA = 128
	*(*uint8)(unsafe.Add(a, uint32(aOy+aOz))) = uint8(aOA)
	aOB = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	*(*int32)(unsafe.Add(a, uint32(g)+2404)) = aOB + 1
	goto K
w8:
	aaf = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if aaf != 0 {
		Z5 = aaf
		goto ww
	}
	goto w7
w9:
	aae = 0
	m.StepsLeft = b - 1
	Fn10874(m, aae, aae)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xa:
	aad = 0
	m.StepsLeft = b - 1
	Fn10874(m, aad, aad)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wx:
	bcP = int64(*(*int32)(unsafe.Add(a, uint32(ke)+8)))
	bcQ = *(*int64)(unsafe.Add(a, uint32(ke)))
	asZ = bcP + bcQ*1000000000
	Z7 = c - -64 + ei<<3
	JW = *(*int64)(unsafe.Add(a, uint32(Z7)))
	if uint64(asZ) < uint64(JW) {
		goto xb
	}
	tV = asZ
xc:
	if ei != 0 {
		goto xd
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = tV
	Z9 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Z9 == 0 {
		goto w9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = Z9 - 1
	bcR = *(*int64)(unsafe.Add(a, uint32(c)+64))
	JX = bcR
xe:
	as0 = 9223372036854775807
	tW = tV - JX
	if uint64(as0) <= uint64(tW) {
		goto xf
	}
	as1 = tW
xg:
	if 0 < tW {
		goto xh
	}
	as2 = tW
xi:
	if uint64(JX) < uint64(tV) {
		goto xj
	}
	JY = as2
xk:
	aaa = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aaa != 0 {
		goto xl
	}
xm:
	*(*int64)(unsafe.Add(a, uint32(Z7))) = 0
	aac = c + ei<<3
	bcT = *(*int64)(unsafe.Add(a, uint32(aac)+1104))
	*(*int64)(unsafe.Add(a, uint32(aac)+1104)) = bcT + JY
	m.G0 = ke + 16
	goto w8
xb:
	aOw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aOw)
	tV = JW
	goto xc
xd:
	Z8 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if Z8 == 0 {
		goto xa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = Z8 - 1
	JX = JW
	goto xe
xf:
	as1 = as0
	goto xg
xh:
	as2 = int64(-9223372036854775807 - 1)
	goto xi
xj:
	JY = as1
	goto xk
xl:
	aOx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aab = aOx + aaa*2176 + ei<<3 - 2072
	bcS = *(*int64)(unsafe.Add(a, uint32(aab)))
	*(*int64)(unsafe.Add(a, uint32(aab))) = bcS + JY
	goto xm
xn:
	aOM = m.G0
	cO = aOM - 16
	m.G0 = cO
	aam = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aam == 0 {
		goto xo
	}
	aOP = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aOQ = int32(*(*uint8)(unsafe.Add(a, uint32(aOP+aam-1))))
	m.StepsLeft = b - 1
	aOR = Fn914(m, 25349928, cO)
	a = m.M
	b = m.StepsLeft
	bcW = int64(*(*int32)(unsafe.Add(a, uint32(cO)+8)))
	bcX = *(*int64)(unsafe.Add(a, uint32(cO)))
	JZ = bcW + bcX*1000000000
	aan = 127
	ki = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aOQ == aan {
		goto xp
	}
	if ki == 0 {
		aao = aan
		goto eb
	}
	aOS = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(aOS+ki-1))))
	if 127 <= uint32(Bi) {
		aao = Bi
		goto eb
	}
	as3 = *(*int64)(unsafe.Add(a, uint32(c - -64 + Bi<<3)))
	if uint64(as3) <= uint64(JZ) {
		goto xq
	}
	aOT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aOT)
	qn = ki
	tX = as3
bu:
	aOU = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(aOU+qn))) = uint8(gc)
	aOV = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aOV + 1
	if 127 <= uint32(gc) {
		goto xr
	}
	*(*int64)(unsafe.Add(a, uint32(c+gc<<3)+64)) = tX
	m.G0 = cO + 16
	aap = *(*int32)(unsafe.Add(a, uint32(g)+3552))
	if aap == 0 {
		goto a9
	}
	gd = aap
xs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aaq = *(*int32)(unsafe.Add(a, uint32(gd)+1752))
	Bj = aaq
	qo = aaq
xt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aOW = *(*int32)(unsafe.Add(a, uint32(gd)+1756))
	if uint32(qo) < uint32(Bj+aOW<<2) {
		goto xu
	}
xv:
	Bn = *(*int32)(unsafe.Add(a, uint32(gd)+192))
	if Bn == 0 {
		goto a9
	}
	aO8 = *(*int32)(unsafe.Add(a, uint32(gd)+196))
	aO9 = *(*int32)(unsafe.Add(a, uint32(Bn)+196))
	if aO8 == aO9 {
		gd = Bn
		goto xs
	}
	goto a9
wQ:
	m.StepsLeft = b - 1
	Fn10874(m, kg, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	m.G0 = kf + 16
	goto xn
wM:
	gc = 127
	goto bs
wN:
	aOD = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aOE = int32(*(*uint8)(unsafe.Add(a, uint32(aOD+aag-1))))
	aah = aOE
	goto wO
wR:
	m.StepsLeft = b - 1
	Fn10874(m, kh, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xr:
	m.StepsLeft = b - 1
	Fn10874(m, gc, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	m.StepsLeft = b - 1
	Fn10874(m, aao, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xo:
	m.StepsLeft = b - 1
	aON = Fn914(m, 25349928, cO)
	a = m.M
	b = m.StepsLeft
	bcU = int64(*(*int32)(unsafe.Add(a, uint32(cO)+8)))
	bcV = *(*int64)(unsafe.Add(a, uint32(cO)))
	aOO = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	qn = aOO
	tX = bcU + bcV*1000000000
	goto bu
xp:
	qn = ki
	tX = JZ
	goto bu
xq:
	qn = ki
	tX = JZ
	goto bu
xu:
	aar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	if aar != 0 {
		goto xw
	}
	Bm = Bj
xx:
	aaA = qo + 4
	if uint32(Bm) <= uint32(aaA) {
		Bj = Bm
		qo = aaA
		goto xt
	}
	goto xv
xw:
	kj = *(*int32)(unsafe.Add(a, uint32(qo)))
	Bk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	aas = aar << 3
	Bl = aas - 8
	aat = 24
	if Bl&aat != aat {
		goto xy
	}
	aay = Bk
xz:
	if 24 <= uint32(Bl) {
		goto xA
	}
xB:
	aO7 = *(*int32)(unsafe.Add(a, uint32(gd)+1752))
	Bm = aO7
	goto xx
xy:
	aau = 3
	qp = Bk
	aav = 0 - (int32(uint32(Bl)>>(uint(aau)%32))+1)&aau
xC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aOX = *(*int32)(unsafe.Add(a, uint32(qp+4)))
	aOY = *(*int32)(unsafe.Add(a, uint32(qp)))
	m.StepsLeft = b - 1
	m.T0[aOY].(func(*base.Module, int32, int32, int32))(m, aI, kj, aOX)
	a = m.M
	b = m.StepsLeft
	aaw = qp + 8
	aax = aav + 1
	if aax != 0 {
		qp = aaw
		aav = aax
		goto xC
	}
	aay = aaw
	goto xz
xA:
	bI = aay
xD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aOZ = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	aO0 = *(*int32)(unsafe.Add(a, uint32(bI)))
	m.StepsLeft = b - 1
	m.T0[aO0].(func(*base.Module, int32, int32, int32))(m, aI, kj, aOZ)
	a = m.M
	b = m.StepsLeft
	aO1 = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	aO2 = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	m.StepsLeft = b - 1
	m.T0[aO2].(func(*base.Module, int32, int32, int32))(m, aI, kj, aO1)
	a = m.M
	b = m.StepsLeft
	aO3 = *(*int32)(unsafe.Add(a, uint32(bI+20)))
	aO4 = *(*int32)(unsafe.Add(a, uint32(bI+16)))
	m.StepsLeft = b - 1
	m.T0[aO4].(func(*base.Module, int32, int32, int32))(m, aI, kj, aO3)
	a = m.M
	b = m.StepsLeft
	aO5 = *(*int32)(unsafe.Add(a, uint32(bI+28)))
	aO6 = *(*int32)(unsafe.Add(a, uint32(bI+24)))
	m.StepsLeft = b - 1
	m.T0[aO6].(func(*base.Module, int32, int32, int32))(m, aI, kj, aO5)
	a = m.M
	b = m.StepsLeft
	aaz = bI + 32
	if aaz != aas+Bk {
		bI = aaz
		goto xD
	}
	goto xB
sz:
	aPa = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	aPb = int32(*(*uint8)(unsafe.Add(a, uint32(aPa+aaB-1))))
	aaC = aPb
	goto sA
xE:
	aPg = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if aPg != 0 {
		goto ah
	}
	aaL = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	if aaL == 0 {
		goto ah
	}
	aPh = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aPi = int32(*(*uint8)(unsafe.Add(a, uint32(aPh+aaL-1))))
	if aPi != 128 {
		goto ah
	}
	aPj = m.G0
	aX = aPj - 16
	m.G0 = aX
	aaM = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if aaM != 0 {
		goto xF
	}
	aaP = 0
	m.StepsLeft = b - 1
	Fn10874(m, aaP, aaP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xG:
	aaK = 0
	m.StepsLeft = b - 1
	Fn10874(m, aaK, aaK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xH:
	aaJ = 0
	m.StepsLeft = b - 1
	Fn10874(m, aaJ, aaJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
sB:
	bcY = int64(*(*int32)(unsafe.Add(a, uint32(kk)+8)))
	bcZ = *(*int64)(unsafe.Add(a, uint32(kk)))
	as4 = bcY + bcZ*1000000000
	aaD = c - -64 + ge<<3
	J0 = *(*int64)(unsafe.Add(a, uint32(aaD)))
	if uint64(as4) < uint64(J0) {
		goto xI
	}
	tY = as4
xJ:
	if ge != 0 {
		goto xK
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = tY
	aaF = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aaF == 0 {
		goto xG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aaF - 1
	bc0 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	J1 = bc0
xL:
	as5 = 9223372036854775807
	tZ = tY - J1
	if uint64(as5) <= uint64(tZ) {
		goto xM
	}
	as6 = tZ
xN:
	if 0 < tZ {
		goto xO
	}
	as7 = tZ
xP:
	if uint64(J1) < uint64(tY) {
		goto xQ
	}
	J2 = as7
xR:
	aaG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aaG != 0 {
		goto xS
	}
xT:
	*(*int64)(unsafe.Add(a, uint32(aaD))) = 0
	aaI = c + ge<<3
	bc2 = *(*int64)(unsafe.Add(a, uint32(aaI)+1104))
	*(*int64)(unsafe.Add(a, uint32(aaI)+1104)) = bc2 + J2
	m.G0 = kk + 16
	goto xE
xI:
	aPe = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aPe)
	tY = J0
	goto xJ
xK:
	aaE = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aaE == 0 {
		goto xH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aaE - 1
	J1 = J0
	goto xL
xM:
	as6 = as5
	goto xN
xO:
	as7 = int64(-9223372036854775807 - 1)
	goto xP
xQ:
	J2 = as6
	goto xR
xS:
	aPf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aaH = aPf + aaG*2176 + ge<<3 - 2072
	bc1 = *(*int64)(unsafe.Add(a, uint32(aaH)))
	*(*int64)(unsafe.Add(a, uint32(aaH))) = bc1 + J2
	goto xT
ah:
	aaR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	if aaR == 0 {
		goto ec
	}
	Bs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	aaS = aaR << 3
	Bt = aaS - 8
	aaT = 24
	if Bt&aaT != aaT {
		goto xU
	}
	aaZ = Bs
xV:
	if uint32(Bt) < 24 {
		goto ec
	}
	bJ = aaZ
xW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qs = 1
	aPy = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	aPz = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.StepsLeft = b - 1
	m.T0[aPz].(func(*base.Module, int32, int32, int32))(m, ax, qs, aPy)
	a = m.M
	b = m.StepsLeft
	aPA = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	aPB = *(*int32)(unsafe.Add(a, uint32(bJ+8)))
	m.StepsLeft = b - 1
	m.T0[aPB].(func(*base.Module, int32, int32, int32))(m, ax, qs, aPA)
	a = m.M
	b = m.StepsLeft
	aPC = *(*int32)(unsafe.Add(a, uint32(bJ+20)))
	aPD = *(*int32)(unsafe.Add(a, uint32(bJ+16)))
	m.StepsLeft = b - 1
	m.T0[aPD].(func(*base.Module, int32, int32, int32))(m, ax, qs, aPC)
	a = m.M
	b = m.StepsLeft
	aPE = *(*int32)(unsafe.Add(a, uint32(bJ+28)))
	aPF = *(*int32)(unsafe.Add(a, uint32(bJ+24)))
	m.StepsLeft = b - 1
	m.T0[aPF].(func(*base.Module, int32, int32, int32))(m, ax, qs, aPE)
	a = m.M
	b = m.StepsLeft
	aa0 = bJ + 32
	if aa0 != Bs+aaS {
		bJ = aa0
		goto xW
	}
ec:
	aa1 = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if aa1 != 0 {
		goto xX
	}
	aa2 = 127
xY:
	gf = aa2 & 255
	aPI = m.G0
	km = aPI - 16
	m.G0 = km
	m.StepsLeft = b - 1
	aPJ = Fn914(m, 25349928, km)
	a = m.M
	b = m.StepsLeft
	if uint32(gf) < 127 {
		goto xZ
	}
	m.StepsLeft = b - 1
	Fn10874(m, gf, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x0:
	goto ah
ed:
	m.StepsLeft = b - 1
	Fn10874(m, aaQ, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xF:
	Bo = aaM - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = Bo
	if Bo == 0 {
		goto ee
	}
	Bp = Bo
x1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aPk = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	Bq = int32(*(*uint8)(unsafe.Add(a, uint32(aPk+Bp-1))))
	if uint32((Bq-127)&255) < 2 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = Bp - 1
	if Bq != 0 {
		goto x2
	}
	as8 = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	aPl = Fn914(m, 25349928, aX)
	a = m.M
	b = m.StepsLeft
	bc3 = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	as9 = 9223372036854775807
	bc4 = int64(*(*int32)(unsafe.Add(a, uint32(aX)+8)))
	bc5 = *(*int64)(unsafe.Add(a, uint32(aX)))
	ata = bc4 + bc5*1000000000
	t0 = ata - as8
	if uint64(as9) <= uint64(t0) {
		goto x3
	}
	atb = t0
x4:
	if 0 < t0 {
		goto x5
	}
	atc = t0
x6:
	if uint64(as8) < uint64(ata) {
		goto x7
	}
	atd = atc
x8:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = bc3 + atd
	aaN = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aaN == 0 {
		goto x9
	}
	aPo = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aPp = int32(*(*uint8)(unsafe.Add(a, uint32(aPo+aaN-1))))
	m.StepsLeft = b - 1
	aPq = Fn914(m, 25349928, aX)
	a = m.M
	b = m.StepsLeft
	bc8 = int64(*(*int32)(unsafe.Add(a, uint32(aX)+8)))
	bc9 = *(*int64)(unsafe.Add(a, uint32(aX)))
	J3 = bc8 + bc9*1000000000
	kl = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aPp == 127 {
		goto ya
	}
	if kl == 0 {
		goto yb
	}
	aPr = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	Br = int32(*(*uint8)(unsafe.Add(a, uint32(aPr+kl-1))))
	if 127 <= uint32(Br) {
		aaQ = Br
		goto ed
	}
	ate = *(*int64)(unsafe.Add(a, uint32(c - -64 + Br<<3)))
	if uint64(ate) <= uint64(J3) {
		goto yc
	}
	aPs = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aPs)
	qq = kl
	t1 = ate
bv:
	aPt = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aPu = 0
	*(*uint8)(unsafe.Add(a, uint32(aPt+qq))) = uint8(aPu)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = t1
	aPv = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aPv + 1
yd:
	aaO = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if aaO != 0 {
		Bp = aaO
		goto x1
	}
ee:
	m.G0 = aX + 16
	goto x0
x2:
	m.StepsLeft = b - 1
	Fn3730(m, c, Bq)
	a = m.M
	b = m.StepsLeft
	goto yd
x3:
	atb = as9
	goto x4
x5:
	atc = int64(-9223372036854775807 - 1)
	goto x6
x7:
	atd = atb
	goto x8
x9:
	m.StepsLeft = b - 1
	aPm = Fn914(m, 25349928, aX)
	a = m.M
	b = m.StepsLeft
	bc6 = int64(*(*int32)(unsafe.Add(a, uint32(aX)+8)))
	bc7 = *(*int64)(unsafe.Add(a, uint32(aX)))
	aPn = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	qq = aPn
	t1 = bc6 + bc7*1000000000
	goto bv
ya:
	qq = kl
	t1 = J3
	goto bv
yb:
	aaQ = 127
	goto ed
yc:
	qq = kl
	t1 = J3
	goto bv
xU:
	aaU = 3
	qr = Bs
	aaV = 0 - (int32(uint32(Bt)>>(uint(aaU)%32))+1)&aaU
ye:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aaW = 1
	aPw = *(*int32)(unsafe.Add(a, uint32(qr+4)))
	aPx = *(*int32)(unsafe.Add(a, uint32(qr)))
	m.StepsLeft = b - 1
	m.T0[aPx].(func(*base.Module, int32, int32, int32))(m, ax, aaW, aPw)
	a = m.M
	b = m.StepsLeft
	aaX = qr + 8
	aaY = aaV + aaW
	if aaY != 0 {
		qr = aaX
		aaV = aaY
		goto ye
	}
	aaZ = aaX
	goto xV
xX:
	aPG = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	aPH = int32(*(*uint8)(unsafe.Add(a, uint32(aPG+aa1-1))))
	aa2 = aPH
	goto xY
yf:
	aPM = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if aPM != 0 {
		goto ai
	}
	abb = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	if abb == 0 {
		goto ai
	}
	aPN = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aPO = int32(*(*uint8)(unsafe.Add(a, uint32(aPN+abb-1))))
	if aPO != 128 {
		goto ai
	}
	aPP = m.G0
	aY = aPP - 16
	m.G0 = aY
	abc = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if abc != 0 {
		goto yg
	}
	abf = 0
	m.StepsLeft = b - 1
	Fn10874(m, abf, abf)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yh:
	aba = 0
	m.StepsLeft = b - 1
	Fn10874(m, aba, aba)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yi:
	aa9 = 0
	m.StepsLeft = b - 1
	Fn10874(m, aa9, aa9)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
xZ:
	bda = int64(*(*int32)(unsafe.Add(a, uint32(km)+8)))
	bdb = *(*int64)(unsafe.Add(a, uint32(km)))
	atf = bda + bdb*1000000000
	aa3 = c - -64 + gf<<3
	J4 = *(*int64)(unsafe.Add(a, uint32(aa3)))
	if uint64(atf) < uint64(J4) {
		goto yj
	}
	t2 = atf
yk:
	if gf != 0 {
		goto yl
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = t2
	aa5 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aa5 == 0 {
		goto yh
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aa5 - 1
	bdc = *(*int64)(unsafe.Add(a, uint32(c)+64))
	J5 = bdc
ym:
	atg = 9223372036854775807
	t3 = t2 - J5
	if uint64(atg) <= uint64(t3) {
		goto yn
	}
	ath = t3
yo:
	if 0 < t3 {
		goto yp
	}
	ati = t3
yq:
	if uint64(J5) < uint64(t2) {
		goto yr
	}
	J6 = ati
ys:
	aa6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aa6 != 0 {
		goto yt
	}
yu:
	*(*int64)(unsafe.Add(a, uint32(aa3))) = 0
	aa8 = c + gf<<3
	bde = *(*int64)(unsafe.Add(a, uint32(aa8)+1104))
	*(*int64)(unsafe.Add(a, uint32(aa8)+1104)) = bde + J6
	m.G0 = km + 16
	goto yf
yj:
	aPK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aPK)
	t2 = J4
	goto yk
yl:
	aa4 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aa4 == 0 {
		goto yi
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aa4 - 1
	J5 = J4
	goto ym
yn:
	ath = atg
	goto yo
yp:
	ati = int64(-9223372036854775807 - 1)
	goto yq
yr:
	J6 = ath
	goto ys
yt:
	aPL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aa7 = aPL + aa6*2176 + gf<<3 - 2072
	bdd = *(*int64)(unsafe.Add(a, uint32(aa7)))
	*(*int64)(unsafe.Add(a, uint32(aa7))) = bdd + J6
	goto yu
ai:
	By = 0
	qu = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[19])))
	abh = qu & 128
	aP2 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[20])))
	abi = qu & 15
	if abi == By {
		BA = By
		BB = By
		goto bw
	}
	abj = m.G1
	qv = abj + 52
	aP3 = *(*int32)(unsafe.Add(a, uint32(qv)+20))
	abk = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[21])))
	if aP3 != abk&1073741823 {
		BE = 63
		goto bx
	}
	if qu&3 != 1 {
		goto ef
	}
	abl = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[22])))
	if abl == 0 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[22]))) = abl - 1
	BF = 0
yv:
	if BF != 0 {
		I4 = BF
		goto aC
	}
	BG = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if BG == 0 {
		goto by
	}
	aP6 = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	aP7 = int32(*(*uint8)(unsafe.Add(a, uint32(aP6+BG-1))))
	if aP7 != 0 {
		goto by
	}
	abp = BG
yw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP8 = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aP9 = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	aQa = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	abq = 1
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aQa+abp-abq))))
	*(*uint8)(unsafe.Add(a, uint32(aP8+aP9))) = uint8(ej)
	aQb = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	*(*int32)(unsafe.Add(a, uint32(g)+2404)) = aQb + abq
	aQc = m.G0
	ko = aQc - 16
	m.G0 = ko
	m.StepsLeft = b - 1
	aQd = Fn914(m, 25349928, ko)
	a = m.M
	b = m.StepsLeft
	if uint32(ej) < 127 {
		goto yx
	}
	m.StepsLeft = b - 1
	Fn10874(m, ej, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yy:
	goto ai
eg:
	m.StepsLeft = b - 1
	Fn10874(m, abg, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yg:
	Bu = abc - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = Bu
	if Bu == 0 {
		goto eh
	}
	Bv = Bu
yz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aPQ = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	Bw = int32(*(*uint8)(unsafe.Add(a, uint32(aPQ+Bv-1))))
	if uint32((Bw-127)&255) < 2 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = Bv - 1
	if Bw != 0 {
		goto yA
	}
	atj = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	aPR = Fn914(m, 25349928, aY)
	a = m.M
	b = m.StepsLeft
	bdf = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	atk = 9223372036854775807
	bdg = int64(*(*int32)(unsafe.Add(a, uint32(aY)+8)))
	bdh = *(*int64)(unsafe.Add(a, uint32(aY)))
	atl = bdg + bdh*1000000000
	t4 = atl - atj
	if uint64(atk) <= uint64(t4) {
		goto yB
	}
	atm = t4
yC:
	if 0 < t4 {
		goto yD
	}
	atn = t4
yE:
	if uint64(atj) < uint64(atl) {
		goto yF
	}
	ato = atn
yG:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = bdf + ato
	abd = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if abd == 0 {
		goto yH
	}
	aPU = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aPV = int32(*(*uint8)(unsafe.Add(a, uint32(aPU+abd-1))))
	m.StepsLeft = b - 1
	aPW = Fn914(m, 25349928, aY)
	a = m.M
	b = m.StepsLeft
	bdk = int64(*(*int32)(unsafe.Add(a, uint32(aY)+8)))
	bdl = *(*int64)(unsafe.Add(a, uint32(aY)))
	J7 = bdk + bdl*1000000000
	kn = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aPV == 127 {
		goto yI
	}
	if kn == 0 {
		goto yJ
	}
	aPX = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	Bx = int32(*(*uint8)(unsafe.Add(a, uint32(aPX+kn-1))))
	if 127 <= uint32(Bx) {
		abg = Bx
		goto eg
	}
	atp = *(*int64)(unsafe.Add(a, uint32(c - -64 + Bx<<3)))
	if uint64(atp) <= uint64(J7) {
		goto yK
	}
	aPY = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aPY)
	qt = kn
	t5 = atp
bz:
	aPZ = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aP0 = 0
	*(*uint8)(unsafe.Add(a, uint32(aPZ+qt))) = uint8(aP0)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = t5
	aP1 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aP1 + 1
yL:
	abe = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if abe != 0 {
		Bv = abe
		goto yz
	}
eh:
	m.G0 = aY + 16
	goto yy
yA:
	m.StepsLeft = b - 1
	Fn3730(m, c, Bw)
	a = m.M
	b = m.StepsLeft
	goto yL
yB:
	atm = atk
	goto yC
yD:
	atn = int64(-9223372036854775807 - 1)
	goto yE
yF:
	ato = atm
	goto yG
yH:
	m.StepsLeft = b - 1
	aPS = Fn914(m, 25349928, aY)
	a = m.M
	b = m.StepsLeft
	bdi = int64(*(*int32)(unsafe.Add(a, uint32(aY)+8)))
	bdj = *(*int64)(unsafe.Add(a, uint32(aY)))
	aPT = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	qt = aPT
	t5 = bdi + bdj*1000000000
	goto bz
yI:
	qt = kn
	t5 = J7
	goto bz
yJ:
	abg = 127
	goto eg
yK:
	qt = kn
	t5 = J7
	goto bz
bx:
	BF = BE
	goto yv
bw:
	abo = aV + 5332
yM:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BC = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[21])))
	aP4 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(abo))), base.Ui32(BC), base.Ui32(BA)))
	if BC != aP4 {
		goto yM
	}
	BD = 0
	if base.B2i32(abi == BD)|base.B2i32(abh == BD) == BD {
		goto yN
	}
yO:
	qw = 0
	if base.B2i32(aP2 == qw)&base.B2i32(qw <= BC) != 0 {
		BE = qw
		goto bx
	}
	aP5 = base.AtomicNotify(m, abo, int32(0), int32(1))
	BE = qw
	goto bx
ef:
	if abh != 0 {
		goto yP
	}
yQ:
	abm = abk << 1 & (qu << 29) >> 31 & 2147483647
	abn = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[23])))
	Bz = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(abn))) = Bz
	if Bz == abj+124 {
		BA = abm
		BB = qv
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(Bz-4))) = abn
	BA = abm
	BB = qv
	goto bw
yP:
	*(*int32)(unsafe.Add(a, uint32(qv)+80)) = aV + 5344
	goto yQ
yN:
	*(*int32)(unsafe.Add(a, uint32(BB)+80)) = 0
	goto yO
by:
	aQk = m.G0
	kp = aQk - 16
	m.G0 = kp
	switch int32(-15) {
	case 0:
		goto yR
	case 1:
		gg = 128
		goto bA
	default:
	}
	abA = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if abA != 0 {
		goto yS
	}
	abB = 127
yT:
	aQn = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	kq = aQn
yU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(kq) {
		goto yV
	}
	abC = kq << 4
	aQo = int32(*(*uint8)(unsafe.Add(a, uint32(abC)+uint32(_consts[13]))))
	if aQo == abB {
		gg = kq
		goto bA
	}
	abD = int32(*(*uint8)(unsafe.Add(a, uint32(abC)+uint32(_consts[14]))))
	if abD != 127 {
		kq = abD
		goto yU
	}
	m.StepsLeft = b - 1
	aQp = Fn3719(m, 51)
	a = m.M
	b = m.StepsLeft
	abE = 66
	abF = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if abF == 0 {
		BH = abE
		goto ei
	}
	aQq = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(aQq+abF-1))))
	if base.B2i32(kr == 0)|base.B2i32(kr == 127) != 0 {
		BH = abE
		goto ei
	}
	if 127 <= uint32(kr) {
		goto yW
	}
	aQr = int32(*(*uint8)(unsafe.Add(a, uint32(kr<<4)+uint32(_consts[15]))))
	BH = aQr
ei:
	m.StepsLeft = b - 1
	aQs = Fn3719(m, BH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(kp)+4)) = aQs
	*(*int32)(unsafe.Add(a, uint32(kp))) = aQp
	m.StepsLeft = b - 1
	aQt = Fn10873(m, 8451942, kp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aQt
	base.Wasm_trap_unreachable()
	for {
	}
yX:
	aQg = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	aQh = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	aQi = 128
	*(*uint8)(unsafe.Add(a, uint32(aQg+aQh))) = uint8(aQi)
	aQj = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	*(*int32)(unsafe.Add(a, uint32(g)+2404)) = aQj + 1
	goto by
yY:
	abz = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if abz != 0 {
		abp = abz
		goto yw
	}
	goto yX
yZ:
	aby = 0
	m.StepsLeft = b - 1
	Fn10874(m, aby, aby)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y0:
	abx = 0
	m.StepsLeft = b - 1
	Fn10874(m, abx, abx)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yx:
	bdm = int64(*(*int32)(unsafe.Add(a, uint32(ko)+8)))
	bdn = *(*int64)(unsafe.Add(a, uint32(ko)))
	atq = bdm + bdn*1000000000
	abr = c - -64 + ej<<3
	J8 = *(*int64)(unsafe.Add(a, uint32(abr)))
	if uint64(atq) < uint64(J8) {
		goto y1
	}
	t6 = atq
y2:
	if ej != 0 {
		goto y3
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = t6
	abt = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if abt == 0 {
		goto yZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = abt - 1
	bdo = *(*int64)(unsafe.Add(a, uint32(c)+64))
	J9 = bdo
y4:
	atr = 9223372036854775807
	t7 = t6 - J9
	if uint64(atr) <= uint64(t7) {
		goto y5
	}
	ats = t7
y6:
	if 0 < t7 {
		goto y7
	}
	att = t7
y8:
	if uint64(J9) < uint64(t6) {
		goto y9
	}
	Ka = att
za:
	abu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if abu != 0 {
		goto zb
	}
zc:
	*(*int64)(unsafe.Add(a, uint32(abr))) = 0
	abw = c + ej<<3
	bdq = *(*int64)(unsafe.Add(a, uint32(abw)+1104))
	*(*int64)(unsafe.Add(a, uint32(abw)+1104)) = bdq + Ka
	m.G0 = ko + 16
	goto yY
y1:
	aQe = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aQe)
	t6 = J8
	goto y2
y3:
	abs = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if abs == 0 {
		goto y0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = abs - 1
	J9 = J8
	goto y4
y5:
	ats = atr
	goto y6
y7:
	att = int64(-9223372036854775807 - 1)
	goto y8
y9:
	Ka = ats
	goto za
zb:
	aQf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	abv = aQf + abu*2176 + ej<<3 - 2072
	bdp = *(*int64)(unsafe.Add(a, uint32(abv)))
	*(*int64)(unsafe.Add(a, uint32(abv))) = bdp + Ka
	goto zc
zd:
	aQu = m.G0
	cP = aQu - 16
	m.G0 = cP
	abG = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if abG == 0 {
		goto ze
	}
	aQx = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aQy = int32(*(*uint8)(unsafe.Add(a, uint32(aQx+abG-1))))
	m.StepsLeft = b - 1
	aQz = Fn914(m, 25349928, cP)
	a = m.M
	b = m.StepsLeft
	bdt = int64(*(*int32)(unsafe.Add(a, uint32(cP)+8)))
	bdu = *(*int64)(unsafe.Add(a, uint32(cP)))
	Kb = bdt + bdu*1000000000
	abH = 127
	ks = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aQy == abH {
		goto zf
	}
	if ks == 0 {
		abI = abH
		goto ej
	}
	aQA = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	BI = int32(*(*uint8)(unsafe.Add(a, uint32(aQA+ks-1))))
	if 127 <= uint32(BI) {
		abI = BI
		goto ej
	}
	atu = *(*int64)(unsafe.Add(a, uint32(c - -64 + BI<<3)))
	if uint64(atu) <= uint64(Kb) {
		goto zg
	}
	aQB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(aQB)
	qx = ks
	t8 = atu
bB:
	aQC = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(aQC+qx))) = uint8(gg)
	aQD = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aQD + 1
	if 127 <= uint32(gg) {
		goto zh
	}
	*(*int64)(unsafe.Add(a, uint32(c+gg<<3)+64)) = t8
	m.G0 = cP + 16
	abJ = *(*int32)(unsafe.Add(a, uint32(g)+3552))
	if abJ == 0 {
		l = g
		f = i
		h = c
		Ek = aI
		rw = jg
		rx = jh
		ry = ji
		rz = jj
		ul = ne
		um = nf
		goto ek
	}
	qy = g
	kt = abJ
	qz = i
	qA = c
	qB = aI
	qC = jg
	ku = fV
	qD = jh
	qE = ji
	qF = jj
	t9 = ne
	ua = nf
zi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	BJ = *(*int32)(unsafe.Add(a, uint32(kv)+16))
	*(*int32)(unsafe.Add(a, uint32(kv)+16)) = 4
	BK = *(*int32)(unsafe.Add(a, uint32(kt)+1320))
	if BK == 0 {
		le = qy
		rv = kt
		lf = qz
		lg = qA
		lh = qB
		li = qC
		Eg = ku
		lj = qD
		lk = qE
		Eh = kv
		ll = qF
		Ei = BJ
		nk = t9
		nl = ua
		goto el
	}
	ek = *(*int32)(unsafe.Add(a, uint32(BK)+24))
	aQE = int32(*(*uint8)(unsafe.Add(a, uint32(BK)+16)))
	if ek != 0 {
		goto zj
	}
	BL = 0
zk:
	abK = BL << 2
	BM = ek + abK
	BN = BM + BL*12
	if ek == 0 {
		goto zl
	}
	aQF = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1 < uint32(aQF) {
		qG = ek
		ky = BM
		goto bC
	}
	kw = ek + 4
	kx = ek + abK + 12
zm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(BN) <= uint32(kx) {
		qG = kw
		ky = kx
		goto bC
	}
	aQG = *(*int32)(unsafe.Add(a, uint32(kw)))
	if uint32(aQG) < 2 {
		kw = kw + 4
		kx = kx + 12
		goto zm
	}
	qG = kw
	ky = kx
bC:
	if ky == BN {
		le = qy
		rv = kt
		lf = qz
		lg = qA
		lh = qB
		li = qC
		Eg = ku
		lj = qD
		lk = qE
		Eh = kv
		ll = qF
		Ei = BJ
		nk = t9
		nl = ua
		goto el
	}
	cQ = qy
	cR = kt
	cS = qG
	aZ = ky
	cT = qz
	cU = qA
	cV = qB
	cW = BN
	cX = qC
	cY = ku
	cZ = qD
	c0 = qE
	c1 = kv
	c2 = qF
	c3 = BJ
	dA = t9
	dB = ua
zn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	abL = aj & -1048576
	aQH = *(*int32)(unsafe.Add(a, uint32(abL)+32))
	aQI = *(*int32)(unsafe.Add(a, uint32(aQH)+12))
	if aQI != 4 {
		gA = cQ
		gB = cR
		lb = cS
		lc = aZ
		gC = cT
		gD = cU
		gE = cV
		eL = cW
		gF = cX
		gG = cY
		gH = cZ
		gI = c0
		gJ = c1
		gK = c2
		gL = c3
		hA = dA
		hB = dB
		goto aj
	}
	abM = abL - -64
	aQJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(abM+int32(uint32(aj)>>6)&16380-256)))))
	abN = int32(uint32(aj) >> 3)
	if int32(uint32(aQJ)>>(uint(abN)%32))&1 != 0 {
		gA = cQ
		gB = cR
		lb = cS
		lc = aZ
		gC = cT
		gD = cU
		gE = cV
		eL = cW
		gF = cX
		gG = cY
		gH = cZ
		gI = c0
		gJ = c1
		gK = c2
		gL = c3
		hA = dA
		hB = dB
		goto aj
	}
	abO = 1
	abP = abN&131071 + abO
	aQK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(abM+int32(uint32(abP)>>3)&32764-256)))))
	if int32(uint32(aQK)>>(uint(abP)%32))&abO != 0 {
		gA = cQ
		gB = cR
		lb = cS
		lc = aZ
		gC = cT
		gD = cU
		gE = cV
		eL = cW
		gF = cX
		gG = cY
		gH = cZ
		gI = c0
		gJ = c1
		gK = c2
		gL = c3
		hA = dA
		hB = dB
		goto aj
	}
	aQL = *(*int32)(unsafe.Add(a, uint32(aj)+52))
	if aQL == 0 {
		gA = cQ
		gB = cR
		lb = cS
		lc = aZ
		gC = cT
		gD = cU
		gE = cV
		eL = cW
		gF = cX
		gG = cY
		gH = cZ
		gI = c0
		gJ = c1
		gK = c2
		gL = c3
		hA = dA
		hB = dB
		goto aj
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	abQ = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	BO = 0
	aQM = m.G0
	bK = aQM - 160
	m.G0 = bK
	aQN = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+132)))
	if aQN&2 != 0 {
		kV = cQ
		kW = cR
		kX = cS
		kY = aZ
		kZ = cT
		k0 = bK
		k1 = cU
		k2 = cV
		k3 = cW
		k4 = cX
		k5 = cY
		k6 = cZ
		k7 = c0
		k8 = c1
		k9 = c2
		la = c3
		ni = dA
		nj = dB
		goto ak
	}
	aQO = *(*int32)(unsafe.Add(a, uint32(a0)+52))
	*(*int32)(unsafe.Add(a, uint32(a0)+52)) = aQO + 1
	aQP = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	*(*int32)(unsafe.Add(a, uint32(bK)+132)) = abQ
	*(*int32)(unsafe.Add(a, uint32(bK)+128)) = aQP
	abR = 4
	m.StepsLeft = b - 1
	Fn5445(m, a0+abR, 8630860, bK+128)
	a = m.M
	b = m.StepsLeft
	aQQ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+45)))
	if aQQ&abR != 0 {
		goto zo
	}
	acd = BO
	atv = 0
zp:
	ace = *(*int32)(unsafe.Add(a, uint32(aj)+52))
	if ace == 0 {
		goto zq
	}
	acg = *(*int32)(unsafe.Add(a, uint32(ace)+8))
	ach = acg + 33
	qH = acg
	B5 = ach
	B6 = ach
zr:
	B7 = *(*int32)(unsafe.Add(a, uint32(qH)+4))
	qI = B7 + B5
	aQX = *(*int32)(unsafe.Add(a, uint32(qH)))
	aci = aQX - 33
	aQY = int32(*(*uint8)(unsafe.Add(a, uint32(qH+32))))
	acj = B7 + int32(uint32(aQY)>>2)&12
	if aci != acj {
		goto zs
	}
	acm = B6
zt:
	if B7 != 0 {
		goto zu
	}
	c7 = cQ
	c8 = cR
	c9 = cS
	da = aZ
	db = cT
	dc = a0
	dd = bK
	de = cU
	Ee = aj
	df = cV
	dg = cW
	dh = cX
	di = cY
	dj = cZ
	dk = c0
	dl = c1
	dm = c2
	dn = c3
	dC = dA
	dD = dB
zv:
	Ef = 2
	aTf = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+8)))
	if aTf != 0 {
		eu = c7
		ev = c8
		ew = c9
		ex = da
		ey = db
		ez = Ef
		do = dc
		eA = dd
		eB = de
		eC = df
		eD = dg
		eE = dh
		eF = di
		eG = dj
		eH = dk
		eI = dl
		eJ = dm
		eK = dn
		fb = dC
		fc = dD
		goto C
	}
	aTg = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+32)))
	if aTg&1 != 0 {
		eu = c7
		ev = c8
		ew = c9
		ex = da
		ey = db
		ez = Ef
		do = dc
		eA = dd
		eB = de
		eC = df
		eD = dg
		eE = dh
		eF = di
		eG = dj
		eH = dk
		eI = dl
		eJ = dm
		eK = dn
		fb = dC
		fc = dD
		goto C
	}
	aTh = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+64)))
	if aTh&1 != 0 {
		eu = c7
		ev = c8
		ew = c9
		ex = da
		ey = db
		ez = Ef
		do = dc
		eA = dd
		eB = de
		eC = df
		eD = dg
		eE = dh
		eF = di
		eG = dj
		eH = dk
		eI = dl
		eJ = dm
		eK = dn
		fb = dC
		fc = dD
		goto C
	}
	afi = *(*int32)(unsafe.Add(a, uint32(Ee)+52))
	if afi == 0 {
		kV = c7
		kW = c8
		kX = c9
		kY = da
		kZ = db
		k0 = dd
		k1 = de
		k2 = df
		k3 = dg
		k4 = dh
		k5 = di
		k6 = dj
		k7 = dk
		k8 = dl
		k9 = dm
		la = dn
		ni = dC
		nj = dD
		goto ak
	}
	aTi = *(*int32)(unsafe.Add(a, uint32(afi)+8))
	if aTi == -33 {
		kV = c7
		kW = c8
		kX = c9
		kY = da
		kZ = db
		k0 = dd
		k1 = de
		k2 = df
		k3 = dg
		k4 = dh
		k5 = di
		k6 = dj
		k7 = dk
		k8 = dl
		k9 = dm
		la = dn
		ni = dC
		nj = dD
		goto ak
	}
	aTj = int32(*(*uint8)(unsafe.Add(a, uint32(Ee)+40)))
	if aTj&4 != 0 {
		kV = c7
		kW = c8
		kX = c9
		kY = da
		kZ = db
		k0 = dd
		k1 = de
		k2 = df
		k3 = dg
		k4 = dh
		k5 = di
		k6 = dj
		k7 = dk
		k8 = dl
		k9 = dm
		la = dn
		ni = dC
		nj = dD
		goto ak
	}
	eu = c7
	ev = c8
	ew = c9
	ex = da
	ey = db
	ez = 1
	do = dc
	eA = dd
	eB = de
	eC = df
	eD = dg
	eE = dh
	eF = di
	eG = dj
	eH = dk
	eI = dl
	eJ = dm
	eK = dn
	fb = dC
	fc = dD
C:
	aTk = int32(*(*uint8)(unsafe.Add(a, uint32(do)+132)))
	aTl = aTk | ez
	*(*uint8)(unsafe.Add(a, uint32(do)+132)) = uint8(aTl)
	kV = eu
	kW = ev
	kX = ew
	kY = ex
	kZ = ey
	k0 = eA
	k1 = eB
	k2 = eC
	k3 = eD
	k4 = eE
	k5 = eF
	k6 = eG
	k7 = eH
	k8 = eI
	k9 = eJ
	la = eK
	ni = fb
	nj = fc
ak:
	m.G0 = k0 + 160
	gA = kV
	gB = kW
	lb = kX
	lc = kY
	gC = kZ
	gD = k1
	gE = k2
	eL = k3
	gF = k4
	gG = k5
	gH = k6
	gI = k7
	gJ = k8
	gK = k9
	gL = la
	hA = ni
	hB = nj
aj:
	ld = lc + 12
	ru = lb + 4
zw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eL) <= uint32(ld) {
		goto zx
	}
	aTm = *(*int32)(unsafe.Add(a, uint32(ru)))
	if uint32(aTm) < 2 {
		ld = ld + 12
		ru = ru + 4
		goto zw
	}
zx:
	if ld != eL {
		cQ = gA
		cR = gB
		cS = ru
		aZ = ld
		cT = gC
		cU = gD
		cV = gE
		cW = eL
		cX = gF
		cY = gG
		cZ = gH
		c0 = gI
		c1 = gJ
		c2 = gK
		c3 = gL
		dA = hA
		dB = hB
		goto zn
	}
	le = gA
	rv = gB
	lf = gC
	lg = gD
	lh = gE
	li = gF
	Eg = gG
	lj = gH
	lk = gI
	Eh = gJ
	ll = gK
	Ei = gL
	nk = hA
	nl = hB
el:
	*(*int32)(unsafe.Add(a, uint32(Eh)+16)) = Ei
	Ej = *(*int32)(unsafe.Add(a, uint32(rv)+192))
	if Ej == 0 {
		l = le
		f = lf
		h = lg
		Ek = lh
		rw = li
		rx = lj
		ry = lk
		rz = ll
		ul = nk
		um = nl
		goto ek
	}
	aTn = *(*int32)(unsafe.Add(a, uint32(rv)+196))
	aTo = *(*int32)(unsafe.Add(a, uint32(Ej)+196))
	if aTn == aTo {
		qy = le
		kt = Ej
		qz = lf
		qA = lg
		qB = lh
		qC = li
		ku = Eg
		qD = lj
		qE = lk
		qF = ll
		t9 = nk
		ua = nl
		goto zi
	}
	l = le
	f = lf
	h = lg
	Ek = lh
	rw = li
	rx = lj
	ry = lk
	rz = ll
	ul = nk
	um = nl
ek:
	afj = *(*int32)(unsafe.Add(a, uint32(l)+2388))
	if afj != 0 {
		goto zy
	}
	afk = 127
zz:
	gM = afk & 255
	aTr = m.G0
	lm = aTr - 16
	m.G0 = lm
	m.StepsLeft = b - 1
	aTs = Fn914(m, 25349928, lm)
	a = m.M
	b = m.StepsLeft
	if uint32(gM) < 127 {
		goto zA
	}
	m.StepsLeft = b - 1
	Fn10874(m, gM, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yV:
	m.StepsLeft = b - 1
	Fn10874(m, kq, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	m.G0 = kp + 16
	goto zd
yR:
	gg = 127
	goto bA
yS:
	aQl = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aQm = int32(*(*uint8)(unsafe.Add(a, uint32(aQl+abA-1))))
	abB = aQm
	goto yT
yW:
	m.StepsLeft = b - 1
	Fn10874(m, kr, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
zh:
	m.StepsLeft = b - 1
	Fn10874(m, gg, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	m.StepsLeft = b - 1
	Fn10874(m, abI, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ze:
	m.StepsLeft = b - 1
	aQv = Fn914(m, 25349928, cP)
	a = m.M
	b = m.StepsLeft
	bdr = int64(*(*int32)(unsafe.Add(a, uint32(cP)+8)))
	bds = *(*int64)(unsafe.Add(a, uint32(cP)))
	aQw = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	qx = aQw
	t8 = bdr + bds*1000000000
	goto bB
zf:
	qx = ks
	t8 = Kb
	goto bB
zg:
	qx = ks
	t8 = Kb
	goto bB
zj:
	BL = int32(1) << (uint(32-aQE) % 32)
	goto zk
zl:
	qG = 0
	ky = BM
	goto bC
bD:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
zo:
	aQR = *(*int32)(unsafe.Add(a, uint32(aj&-1048576)+32))
	abS = *(*int32)(unsafe.Add(a, uint32(aQR)+1316))
	kz = *(*int32)(unsafe.Add(a, uint32(abS)+24))
	abT = int32(*(*uint8)(unsafe.Add(a, uint32(abS)+16)))
	abU = 32 - abT
	if kz != 0 {
		goto zB
	}
	abV = 0
zC:
	abW = 2
	BP = kz + abV<<(uint(abW)%32)
	BQ = aj * -480352335
	BR = int32(uint32(BQ) >> (uint(abT) % 32))
	BS = BP + BR<<3
	abX = *(*int32)(unsafe.Add(a, uint32(kz+BR<<(uint(abW)%32))))
	if abX == 0 {
		kA = BS
		goto al
	}
	if BQ == abX&-2 {
		goto zD
	}
zE:
	abY = -1
	abZ = int32(int64(abY<<(uint(abU)%32)) ^ int64(abY))
	BT = abZ & (BR + 1)
	ab0 = BP + BT<<3
	ab1 = *(*int32)(unsafe.Add(a, uint32(kz+BT<<2)))
	if ab1 == 0 {
		kA = ab0
		goto al
	}
	ab2 = ab1
	BU = 2
	ab3 = BT
	BV = ab0
zF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if BQ == ab2&-2 {
		goto zG
	}
zH:
	BW = (BU + ab3) & abZ
	ab4 = BP + BW<<3
	ab5 = *(*int32)(unsafe.Add(a, uint32(kz+BW<<2)))
	if ab5 != 0 {
		ab2 = ab5
		BU = BU + 1
		ab3 = BW
		BV = ab4
		goto zF
	}
	kA = ab4
al:
	BX = *(*int32)(unsafe.Add(a, uint32(kA)+4))
	aQU = *(*int32)(unsafe.Add(a, uint32(a0)+56))
	*(*int32)(unsafe.Add(a, uint32(a0)+56)) = aQU + 1
	ab6 = *(*int32)(unsafe.Add(a, uint32(aj)+52))
	if ab6 == 0 {
		goto zI
	}
	ab7 = *(*int32)(unsafe.Add(a, uint32(ab6)+8))
	ab8 = ab7
	el = ab7 + 33
zJ:
	ab9 = *(*int32)(unsafe.Add(a, uint32(BX)))
	aca = *(*int32)(unsafe.Add(a, uint32(BX)+4))
	if aca != 0 {
		goto zK
	}
	acc = ab9
zL:
	bdv = *(*int64)(unsafe.Add(a, uint32(acc)+8))
	*(*int32)(unsafe.Add(a, uint32(bK)+120)) = abQ
	*(*int64)(unsafe.Add(a, uint32(bK)+112)) = bdv
	m.StepsLeft = b - 1
	Fn5445(m, a0+28, 8630846, bK+112)
	a = m.M
	b = m.StepsLeft
	acd = BX
	atv = 1
	goto zp
zB:
	abV = int32(1) << (uint(abU) % 32)
	goto zC
zD:
	aQS = *(*int32)(unsafe.Add(a, uint32(BS)))
	if aQS == aj {
		kA = BS
		goto al
	}
	goto zE
zG:
	aQT = *(*int32)(unsafe.Add(a, uint32(BV)))
	if aQT == aj {
		kA = BV
		goto al
	}
	goto zH
zI:
	aQV = *(*int32)(unsafe.Add(a, 8))
	ab8 = aQV
	el = 0
	goto zJ
zK:
	BY = *(*int32)(unsafe.Add(a, uint32(ab8)+8))
	BZ = aca
	B0 = ab9
zM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B1 = int32(uint32(BZ) >> 1)
	acb = B0 + B1<<4
	B2 = *(*int32)(unsafe.Add(a, uint32(acb)))
	aQW = base.B2i32(uint32(B2) < uint32(el+BY-el))
	if uint32(B2) < uint32(el+BY-el) {
		goto zN
	}
	B3 = B0
zO:
	if uint32(B2) < uint32(el+BY-el) {
		goto zP
	}
	B4 = B1
zQ:
	if B4 != 0 {
		BZ = B4
		B0 = B3
		goto zM
	}
	acc = B3
	goto zL
zN:
	B3 = acb + 16
	goto zO
zP:
	B4 = BZ + (B1 ^ -1)
	goto zQ
zq:
	acf = *(*int32)(unsafe.Add(a, 8))
	qH = acf
	B5 = acf + 33
	B6 = 0
	goto zr
zs:
	ack = int32(*(*int8)(unsafe.Add(a, uint32(qI))))
	if ack < 0 {
		goto zR
	}
	acl = 15
zS:
	acm = B6 + acl&ack
	goto zt
zR:
	acl = 127
	goto zS
zu:
	aQZ = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	qJ = cQ
	qK = cR
	qL = cS
	qM = aZ
	qN = cT
	b3 = aQZ
	gh = qI
	B8 = qI + (aci - acj)
	u = a0
	acn = qI
	v = bK
	qO = cU
	ak = aj
	Q = B5
	aJ = acd
	qP = cV
	n = a0 + 60
	em = BO
	gi = a0 + 96
	gj = acm
	qQ = BO
	qR = cW
	qS = cX
	qT = cY
	qU = cZ
	qV = c0
	qW = c1
	qX = c2
	qY = c3
	ub = atv
	uc = dA
	ud = dB
zT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B9 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aco = (B9 + 115) & 255
	if aJ == 0 {
		aL = ub
		goto bE
	}
	acp = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	if acp != 0 {
		goto zU
	}
	acq = 0
zV:
	qZ = Q - acq
	Ca = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Cb = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if Cb != 0 {
		goto zW
	}
	q0 = Ca
zX:
	if q0 == Ca+Cb<<4 {
		aL = ub
		goto bE
	}
	aQ2 = *(*int32)(unsafe.Add(a, uint32(q0)))
	if aQ2 != qZ {
		aL = ub
		goto bE
	}
	bdw = *(*int64)(unsafe.Add(a, uint32(q0)+8))
	aL = bdw
bE:
	Ci = int32(base.Ui32(int32(315092990))>>(uint(aco)%32)) | base.B2i32(30 < uint32(aco))
	acs = base.B2i32(uint32(Q) < uint32(gj))
	if acs&qQ == 0 {
		goto zY
	}
	adP = b3
	adQ = gh
	adR = gj
zZ:
	gq = adP
	adS = adQ
	adT = adR
	adU = 1
z0:
	adV = B9 + 103
	if aJ != 0 {
		goto z1
	}
	if base.B2i32(uint32(adV&255) < 9)&Ci != 0 {
		e9 = aL
		fa = 0
		goto am
	}
	rf = em
	ng = aL
em:
	if B9 != 161 {
		goto en
	}
	aSm = *(*int32)(unsafe.Add(a, uint32(Q)+9))
	aSn = *(*int32)(unsafe.Add(a, uint32(Q)+5))
	aed = aSm - aSn
	rg = aed + 2
	if rg == 0 {
		goto en
	}
	aSo = *(*int32)(unsafe.Add(a, uint32(Q)+1))
	Dq = Q + aSo
	rh = aed + 1
	Dr = acn
	ri = 0
z2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ri) < uint32(rh) {
		goto z3
	}
	Du = Dq
z4:
	if uint32(Du) < uint32(Dr) {
		goto z5
	}
	Dv = Dr
z6:
	aej = ri + 1
	if rg != aej {
		Dr = Dv
		ri = aej
		goto z2
	}
	aek = 0
	rj = aek
	gv = aek
	uh = ng
z7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ael = base.B2i32(uint32(rh) <= uint32(gv))
	if ael == 0 {
		goto z8
	}
	gw = Dq
z9:
	aer = 0
	Dy = Dv - 1
	kM = aer
	aes = aer
Aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(kM) < uint32(rh) {
		goto Ab
	}
	kO = Dq
Ac:
	if (base.B2i32(kO != gw)|base.B2i32(uint32(gv) <= uint32(kM)))&base.B2i32(uint32(gw) <= uint32(kO))|base.B2i32(uint32(kO) <= uint32(Dy)) == 0 {
		goto Ad
	}
	rk = Dy
	rl = aes
Ae:
	aey = kM + 1
	if rg != aey {
		Dy = rk
		kM = aey
		aes = rl
		goto Aa
	}
	if rl&base.B2i32(rk == gw) == 0 {
		goto Af
	}
	aff = rj
	atE = uh
Ag:
	afg = gv + 1
	if afg != rg {
		rj = aff
		gv = afg
		uh = atE
		goto z7
	}
en:
	aTd = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aTe = int32(*(*uint8)(unsafe.Add(a, uint32(aTd<<3)+uint32(_consts[35]))))
	afh = Q + aTe
	if afh != acn {
		b3 = gq
		gh = adS
		Q = afh
		em = rf
		gj = adT
		qQ = adU
		ub = ng
		goto zT
	}
	c7 = qJ
	c8 = qK
	c9 = qL
	da = qM
	db = qN
	dc = u
	dd = v
	de = qO
	Ee = ak
	df = qP
	dg = qR
	dh = qS
	di = qT
	dj = qU
	dk = qV
	dl = qW
	dm = qX
	dn = qY
	dC = uc
	dD = ud
	goto zv
zU:
	aQ0 = *(*int32)(unsafe.Add(a, uint32(acp)+8))
	acq = aQ0 + 33
	goto zV
zW:
	Cc = Cb
	Cd = Ca
Ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ce = int32(uint32(Cc) >> 1)
	acr = Cd + Ce<<4
	Cf = *(*int32)(unsafe.Add(a, uint32(acr)))
	aQ1 = base.B2i32(uint32(Cf) < uint32(qZ))
	if uint32(Cf) < uint32(qZ) {
		goto Ai
	}
	Cg = Cd
Aj:
	if uint32(Cf) < uint32(qZ) {
		goto Ak
	}
	Ch = Ce
Al:
	if Ch != 0 {
		Cc = Ch
		Cd = Cg
		goto Ah
	}
	q0 = Cg
	goto zX
Ai:
	Cg = acr + 16
	goto Aj
Ak:
	Ch = Cc + (Ce ^ -1)
	goto Al
zY:
	if gh == B8 {
		goto Am
	}
	act = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	if base.B2i32(act == 128)|acs == 0 {
		goto An
	}
	bM = b3
	gk = gh
	eo = b3
	gl = gj
an:
	if base.B2i32(b3 == eo)&qQ != 0 {
		goto eo
	}
	ac0 = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	if ac0 == 0 {
		goto Ao
	}
	ac1 = *(*int32)(unsafe.Add(a, uint32(ac0)+8))
	ac2 = ac1
	ac3 = ac1 + 33
Ap:
	aRg = *(*int32)(unsafe.Add(a, uint32(ac2)+8))
	if (Ci^-1|base.B2i32(uint32(Q) < uint32(ac3+aRg)))&1 != 0 {
		goto Aq
	}
	ac4 = -2
	ac5 = eo * -1640531527
	if uint32(ac5) <= 1 {
		goto Ar
	}
	az = ac5 & ac4
As:
	Cs = 0
	gm = *(*int32)(unsafe.Add(a, uint32(u)+104))
	if gm == Cs {
		goto At
	}
	atw = *(*int64)(unsafe.Add(a, uint32(gi)))
	ac7 = base.I32_wrap_i64(atw) & 255
	Ct = int32(uint32(az) >> (uint(ac7) % 32))
	ac8 = 2
	Cu = gm + Ct<<(uint(ac8)%32)
	*(*int32)(unsafe.Add(a, uint32(v)+156)) = Cu
	ac9 = 32 - ac7
	ada = gm + int32(1)<<(uint(ac9)%32)<<(uint(ac8)%32) + Ct<<4
	*(*int32)(unsafe.Add(a, uint32(v)+152)) = ada
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)))
	if Cv == 0 {
		goto Au
	}
	if Cv&-2 != az {
		goto ep
	}
	aRh = *(*int32)(unsafe.Add(a, uint32(ada)))
	if aRh != eo {
		goto ep
	}
	bdy = *(*int64)(unsafe.Add(a, uint32(v)+152))
	q5 = gm
	ug = bdy
eq:
	CE = base.I32_wrap_i64(int64(uint64(ug) >> 32))
	kB = base.I32_wrap_i64(ug)
	if kB == 0 {
		kC = CE
		kD = Cs
		CF = q5
		goto er
	}
	aRk = *(*int32)(unsafe.Add(a, uint32(CE)))
	if 1 < uint32(aRk) {
		goto Av
	}
	kC = CE
	kD = kB
	CF = q5
er:
	if az == 0 {
		goto Aw
	}
	if kD == 0 {
		goto Ax
	}
	aRo = *(*int32)(unsafe.Add(a, uint32(kC)))
	if aRo == 1 {
		goto Ay
	}
	adx = *(*int32)(unsafe.Add(a, uint32(u)+112))
	aRq = *(*int32)(unsafe.Add(a, uint32(u)+108))
	aRr = int32(*(*uint8)(unsafe.Add(a, uint32(u)+96)))
	ady = 32 - aRr
	adz = int32(1) << (uint(ady) % 32)
	if CF != 0 {
		goto Az
	}
	CN = 0
AA:
	if uint32(adx+aRq) < uint32(int32(uint32(CN*3)>>2)) {
		gn = kC
		gp = az
		eq = kD
		goto L
	}
	CO = 2
	if uint32(adx) < uint32(int32(uint32(CN)>>(uint(CO)%32))) {
		goto AB
	}
	adA = adz
AC:
	m.StepsLeft = b - 1
	aRs = Fn2954(m, gi, adA)
	a = m.M
	b = m.StepsLeft
	if aRs == 2 {
		eu = qJ
		ev = qK
		ew = qL
		ex = qM
		ey = qN
		ez = CO
		do = u
		eA = v
		eB = qO
		eC = qP
		eD = qR
		eE = qS
		eF = qT
		eG = qU
		eH = qV
		eI = qW
		eJ = qX
		eK = qY
		fb = uc
		fc = ud
		goto C
	}
	adB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+96)))
	adC = 32 - adB
	CP = *(*int32)(unsafe.Add(a, uint32(u)+104))
	CQ = int32(uint32(az) >> (uint(adB) % 32))
	adD = 2
	CR = CP + CQ<<(uint(adD)%32)
	adE = *(*int32)(unsafe.Add(a, uint32(CR)))
	if uint32(adE) < uint32(adD) {
		goto AD
	}
	adG = -1
	adH = CR
	CS = 1
	adI = CQ
	adJ = adE
AE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CT = 1
	*(*int32)(unsafe.Add(a, uint32(adH))) = adJ | CT
	adK = *(*int32)(unsafe.Add(a, uint32(u)+104))
	CU = int32(int64(adG<<(uint(adC)%32))^int64(adG)) & (CS + adI)
	CV = adK + CU<<2
	adL = *(*int32)(unsafe.Add(a, uint32(CV)))
	if uint32(CT) < uint32(adL) {
		adH = CV
		CS = CS + CT
		adI = CU
		adJ = adL
		goto AE
	}
	aRt = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	gn = CV
	gp = az
	eq = adK + int32(1)<<(uint(32-aRt)%32)<<2 + CU<<4
L:
	*(*int32)(unsafe.Add(a, uint32(gn))) = gp
	*(*int64)(unsafe.Add(a, uint32(eq)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(eq))) = bM
	aRu = *(*int32)(unsafe.Add(a, uint32(u)+108))
	adM = 1
	*(*int32)(unsafe.Add(a, uint32(u)+108)) = aRu + adM
	aRv = *(*int32)(unsafe.Add(a, uint32(u)+120))
	*(*int32)(unsafe.Add(a, uint32(u)+120)) = aRv + adM
	if base.B2i32(aL == 0) == 0 {
		goto AF
	}
AG:
	adN = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if uint32(adN) < uint32(bM) {
		goto AH
	}
	adO = adN
AI:
	*(*int32)(unsafe.Add(a, uint32(u)+128)) = adO
eo:
	adP = bM
	adQ = gk
	adR = gl
	goto zZ
Am:
	bM = b3
	gk = B8
	eo = b3
	gl = gj
	goto an
An:
	acu = b3
	Cj = act
	bL = gh
	Ck = b3
	q1 = gj
AJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(Cj) < 0 {
		goto AK
	}
	en = int32(uint32(Cj&240) >> 4)
AL:
	switch en - 3 {
	case 0:
		goto AM
	case 1:
		goto AN
	default:
	}
	q2 = 1
	acB = Ck + q2
	aQ9 = base.B2i32(uint32(en-q2) < 2)
	if uint32(en-q2) < 2 {
		goto AO
	}
	acC = Ck
AP:
	if uint32(en-q2) < 2 {
		goto AQ
	}
	acD = acu
AR:
	c4 = acD
	c5 = acC
ao:
	acE = 1
	Cn = bL + acE
	if acE<<(uint(en)%32)&482 != 0 {
		c6 = Cn
		goto es
	}
	acF = 3
	acG = int32(*(*uint8)(unsafe.Add(a, uint32(en<<(uint(acF)%32))+uint32(_consts[36]))))
	q3 = base.I32_extend8_s(acG)
	if acG&acF != 0 {
		goto AS
	}
	acO = q3
	Cp = Cn
AT:
	if uint32(q3-1) < 3 {
		c6 = Cp
		goto es
	}
	acP = acO
	Cq = Cp
AU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aRb = int32(*(*int8)(unsafe.Add(a, uint32(Cq))))
	if aRb < 0 {
		goto AV
	}
	acQ = 1
AW:
	acR = Cq + acQ
	aRc = int32(*(*int8)(unsafe.Add(a, uint32(acR))))
	if aRc < 0 {
		goto AX
	}
	acS = 1
AY:
	acT = acR + acS
	aRd = int32(*(*int8)(unsafe.Add(a, uint32(acT))))
	if aRd < 0 {
		goto AZ
	}
	acU = 1
A0:
	acV = acT + acU
	aRe = int32(*(*int8)(unsafe.Add(a, uint32(acV))))
	if aRe < 0 {
		goto A1
	}
	acW = 1
A2:
	acX = acV + acW
	acY = acP - 4
	if acY != 0 {
		acP = acY
		Cq = acX
		goto AU
	}
	c6 = acX
es:
	if c6 == B8 {
		bM = c4
		gk = c6
		eo = c5
		gl = q1
		goto an
	}
	q4 = int32(*(*int8)(unsafe.Add(a, uint32(c6))))
	if q4 == -128 {
		bM = c4
		gk = c6
		eo = c5
		gl = q1
		goto an
	}
	if q4 < 0 {
		goto A3
	}
	acZ = 15
A4:
	Cr = q1 + acZ&q4
	if uint32(Cr) <= uint32(Q) {
		acu = c4
		Cj = q4
		bL = c6
		Ck = c5
		q1 = Cr
		goto AJ
	}
	bM = c4
	gk = c6
	eo = c5
	gl = Cr
	goto an
AN:
	acy = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	Cm = int32(*(*int8)(unsafe.Add(a, uint32(bL)+1)))
	if Cm < 0 {
		goto A5
	}
	acA = acy + Cm
	c4 = acA
	c5 = acA
	goto ao
AM:
	acv = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	Cl = int32(*(*int8)(unsafe.Add(a, uint32(bL)+1)))
	if Cl < 0 {
		goto A6
	}
	acx = acv + Cl
	c4 = acx
	c5 = acx
	goto ao
AK:
	en = 8
	goto AL
A6:
	aQ3 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+4)))
	aQ4 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+2)))
	aQ5 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+3)))
	acw = aQ3 | (aQ4<<16 | Cl&127<<24 | aQ5<<8) + acv
	c4 = acw
	c5 = acw
	goto ao
A5:
	aQ6 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+4)))
	aQ7 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+2)))
	aQ8 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+3)))
	acz = aQ6 | (aQ7<<16 | Cm&127<<24 | aQ8<<8) + acy
	c4 = acz
	c5 = acz
	goto ao
AO:
	acC = acB
	goto AP
AQ:
	acD = acB
	goto AR
AS:
	acH = q3 & 3
	acI = q3
	Co = Cn
A7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	acJ = 1
	acK = acI - acJ
	aRa = int32(*(*int8)(unsafe.Add(a, uint32(Co))))
	if aRa < 0 {
		goto A8
	}
	acL = acJ
A9:
	acM = Co + acL
	acN = acH - 1
	if acN != 0 {
		acH = acN
		acI = acK
		Co = acM
		goto A7
	}
	acO = acK
	Cp = acM
	goto AT
A8:
	acL = 4
	goto A9
AV:
	acQ = 4
	goto AW
AX:
	acS = 4
	goto AY
AZ:
	acU = 4
	goto A0
A1:
	acW = 4
	goto A2
A3:
	acZ = 127
	goto A4
Ao:
	aRf = *(*int32)(unsafe.Add(a, 8))
	ac2 = aRf
	ac3 = 0
	goto Ap
Aq:
	gq = bM
	adS = gk
	adT = gl
	adU = qQ
	goto z0
Ar:
	az = ac4
	goto As
Av:
	atx = 0
	aty = *(*int64)(unsafe.Add(a, uint32(kB)+8))
	if base.B2i32(aL == atx)|base.B2i32(aty != atx) != 0 {
		goto Ba
	}
	aRx = *(*int32)(unsafe.Add(a, uint32(u)+124))
	*(*int32)(unsafe.Add(a, uint32(u)+124)) = aRx + 1
	bdD = *(*int64)(unsafe.Add(a, uint32(kB)+8))
	atz = bdD
Bb:
	*(*int64)(unsafe.Add(a, uint32(kB)+8)) = atz + aL
	goto eo
At:
	ac6 = 0
	kC = ac6
	kD = Cs
	CF = ac6
	goto er
Au:
	bdx = *(*int64)(unsafe.Add(a, uint32(v)+152))
	q5 = gm
	ug = bdx
	goto eq
ep:
	adb = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+144)) = uint8(adb)
	adc = -1
	bdz = *(*int64)(unsafe.Add(a, uint32(v)+144))
	add = adb
	ade = Ct
	Cw = gm
	Cx = 1
	Cy = Cv
	adf = Cu
	Kc = atw
	Kd = bdz
Bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adg = v + 144
	if add != 0 {
		ep = Cw
		Cz = adg
		ue = Kc
		uf = Kd
		CA = 1
		goto et
	}
	if Cy == 1 {
		goto Bd
	}
	*(*int32)(unsafe.Add(a, uint32(adf))) = Cy | 1
	bdB = *(*int64)(unsafe.Add(a, uint32(u)+96))
	aRi = *(*int32)(unsafe.Add(a, uint32(u)+104))
	ep = aRi
	Cz = v + 152
	ue = bdB
	uf = Kd
	CA = 0
et:
	CB = (ade + Cx) & int32(int64(adc<<(uint(ac9)%32))^int64(adc))
	CC = ep + CB<<2
	*(*int32)(unsafe.Add(a, uint32(v)+156)) = CC
	if ep != 0 {
		goto Be
	}
	adh = 0
Bf:
	adi = ep + adh<<2 + CB<<4
	*(*int32)(unsafe.Add(a, uint32(v)+152)) = adi
	CD = *(*int32)(unsafe.Add(a, uint32(CC)))
	if CD != 0 {
		goto Bg
	}
	adj = Cz
Bh:
	*(*int64)(unsafe.Add(a, uint32(v)+144)) = uf
	bdC = *(*int64)(unsafe.Add(a, uint32(adj)))
	q5 = ep
	ug = bdC
	goto eq
Bd:
	bdA = *(*int64)(unsafe.Add(a, uint32(v)+152))
	ep = Cw
	Cz = adg
	ue = Kc
	uf = bdA
	CA = 1
	goto et
Be:
	adh = int32(1) << (uint(32-base.I32_wrap_i64(ue)&255) % 32)
	goto Bf
eu:
	add = CA
	ade = CB
	Cw = ep
	Cx = Cx + 1
	Cy = CD
	adf = CC
	Kc = ue
	Kd = uf
	goto Bc
Bg:
	if CD&-2 != az {
		goto eu
	}
	aRj = *(*int32)(unsafe.Add(a, uint32(adi)))
	if aRj != bM {
		goto eu
	}
	adj = v + 152
	goto Bh
Aw:
	eu = qJ
	ev = qK
	ew = qL
	ex = qM
	ey = qN
	ez = 2
	do = u
	eA = v
	eB = qO
	eC = qP
	eD = qR
	eE = qS
	eF = qT
	eG = qU
	eH = qV
	eI = qW
	eJ = qX
	eK = qY
	fb = uc
	fc = ud
	goto C
Ax:
	adk = 2
	aRl = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	m.StepsLeft = b - 1
	aRm = Fn2954(m, gi, int32(1)<<(uint(32-aRl)%32))
	a = m.M
	b = m.StepsLeft
	if aRm == adk {
		eu = qJ
		ev = qK
		ew = qL
		ex = qM
		ey = qN
		ez = adk
		do = u
		eA = v
		eB = qO
		eC = qP
		eD = qR
		eE = qS
		eF = qT
		eG = qU
		eH = qV
		eI = qW
		eJ = qX
		eK = qY
		fb = uc
		fc = ud
		goto C
	}
	adl = int32(*(*uint8)(unsafe.Add(a, uint32(u)+96)))
	adm = 32 - adl
	CG = *(*int32)(unsafe.Add(a, uint32(u)+104))
	CH = int32(uint32(az) >> (uint(adl) % 32))
	adn = 2
	CI = CG + CH<<(uint(adn)%32)
	ado = *(*int32)(unsafe.Add(a, uint32(CI)))
	if uint32(ado) < uint32(adn) {
		goto Bi
	}
	adq = -1
	adr = CI
	CJ = 1
	ads = CH
	adt = ado
Bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CK = 1
	*(*int32)(unsafe.Add(a, uint32(adr))) = adt | CK
	adu = *(*int32)(unsafe.Add(a, uint32(u)+104))
	CL = int32(int64(adq<<(uint(adm)%32))^int64(adq)) & (CJ + ads)
	CM = adu + CL<<2
	adv = *(*int32)(unsafe.Add(a, uint32(CM)))
	if uint32(CK) < uint32(adv) {
		adr = CM
		CJ = CJ + CK
		ads = CL
		adt = adv
		goto Bj
	}
	aRn = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	gn = CM
	gp = az
	eq = adu + int32(1)<<(uint(32-aRn)%32)<<2 + CL<<4
	goto L
Bi:
	if CG != 0 {
		goto Bk
	}
	adp = 0
Bl:
	gn = CI
	gp = az
	eq = CG + adp<<2 + CH<<4
	goto L
Bk:
	adp = int32(1) << (uint(adm) % 32)
	goto Bl
Ay:
	aRp = *(*int32)(unsafe.Add(a, uint32(u)+112))
	adw = 1
	*(*int32)(unsafe.Add(a, uint32(u)+112)) = aRp - adw
	gn = kC
	gp = az | adw
	eq = kD
	goto L
Az:
	CN = adz
	goto AA
AB:
	adA = CO << (uint(ady) % 32)
	goto AC
AD:
	if CP != 0 {
		goto Bm
	}
	adF = 0
Bn:
	gn = CR
	gp = az
	eq = CP + adF<<2 + CQ<<4
	goto L
Bm:
	adF = int32(1) << (uint(adC) % 32)
	goto Bn
AF:
	aRw = *(*int32)(unsafe.Add(a, uint32(u)+124))
	*(*int32)(unsafe.Add(a, uint32(u)+124)) = aRw + 1
	goto AG
AH:
	adO = bM
	goto AI
Ba:
	atz = aty
	goto Bb
am:
	*(*int32)(unsafe.Add(a, uint32(v)+100)) = em
	*(*int32)(unsafe.Add(a, uint32(v)+96)) = gq
	m.StepsLeft = b - 1
	Fn5445(m, n, 8582537, v+96)
	a = m.M
	b = m.StepsLeft
	if e9 == 0 {
		goto Bo
	}
	*(*int64)(unsafe.Add(a, uint32(v)+80)) = e9 - fa
	aec = 8630073
	m.StepsLeft = b - 1
	Fn5445(m, n, aec, v+80)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+68)) = em
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = gq
	m.StepsLeft = b - 1
	Fn5445(m, n, 8582521, v - -64)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = fa
	m.StepsLeft = b - 1
	Fn5445(m, n, aec, v+48)
	a = m.M
	b = m.StepsLeft
	aSk = *(*int32)(unsafe.Add(a, uint32(u)+88))
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = aSk + (base.B2i32(e9 != fa) + base.B2i32(fa != 0))
Bp:
	aSl = *(*int32)(unsafe.Add(a, uint32(u)+84))
	*(*int32)(unsafe.Add(a, uint32(u)+84)) = aSl + 2
	rf = em + 1
	ng = e9
	goto em
ev:
	q9 = Q + aRC - adY
	C4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	C5 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if C5 != 0 {
		goto Bq
	}
	ra = C4
Br:
	atA = 0
	if ra == C4+C5<<4 {
		e9 = hz
		fa = atA
		goto am
	}
	aRF = *(*int32)(unsafe.Add(a, uint32(ra)))
	if aRF != q9 {
		e9 = hz
		fa = atA
		goto am
	}
	bdF = *(*int64)(unsafe.Add(a, uint32(ra)+8))
	e9 = hz
	fa = bdF
	goto am
Bs:
	aRD = *(*int32)(unsafe.Add(a, uint32(q6)+8))
	adY = aRD + 33
	goto ev
z1:
	q6 = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	if q6 != 0 {
		goto Bt
	}
	adW = 0
Bu:
	q7 = Q - adW
	CW = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	CX = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if CX != 0 {
		goto Bv
	}
	q8 = CW
Bw:
	if q8 == CW+CX<<4 {
		hz = aL
		goto ew
	}
	aRA = *(*int32)(unsafe.Add(a, uint32(q8)))
	if aRA != q7 {
		hz = aL
		goto ew
	}
	bdE = *(*int64)(unsafe.Add(a, uint32(q8)+8))
	hz = aL - bdE
ew:
	if base.B2i32(uint32(adV&255) < 9)&Ci == 0 {
		rf = em
		ng = hz
		goto em
	}
	aRB = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aRC = int32(*(*uint8)(unsafe.Add(a, uint32(aRB<<3)+uint32(_consts[35]))))
	if q6 != 0 {
		goto Bs
	}
	adY = 0
	goto ev
Bt:
	aRy = *(*int32)(unsafe.Add(a, uint32(q6)+8))
	adW = aRy + 33
	goto Bu
Bv:
	CY = CX
	CZ = CW
Bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C0 = int32(uint32(CY) >> 1)
	adX = CZ + C0<<4
	C1 = *(*int32)(unsafe.Add(a, uint32(adX)))
	aRz = base.B2i32(uint32(C1) < uint32(q7))
	if uint32(C1) < uint32(q7) {
		goto By
	}
	C2 = CZ
Bz:
	if uint32(C1) < uint32(q7) {
		goto BA
	}
	C3 = C0
BB:
	if C3 != 0 {
		CY = C3
		CZ = C2
		goto Bx
	}
	q8 = C2
	goto Bw
By:
	C2 = adX + 16
	goto Bz
BA:
	C3 = CY + (C0 ^ -1)
	goto BB
Bq:
	C6 = C5
	C7 = C4
BC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C8 = int32(uint32(C6) >> 1)
	adZ = C7 + C8<<4
	C9 = *(*int32)(unsafe.Add(a, uint32(adZ)))
	aRE = base.B2i32(uint32(C9) < uint32(q9))
	if uint32(C9) < uint32(q9) {
		goto BD
	}
	Da = C7
BE:
	if uint32(C9) < uint32(q9) {
		goto BF
	}
	Db = C8
BG:
	if Db != 0 {
		C6 = Db
		C7 = Da
		goto BC
	}
	ra = Da
	goto Br
BD:
	Da = adZ + 16
	goto BE
BF:
	Db = C6 + (C8 ^ -1)
	goto BG
Bo:
	Dc = 8637013
	gr = 2
	aRG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aRG != 0 {
		goto ap
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(gr) < uint32(Dd) {
		goto BH
	}
	ad0 = Dd
BI:
	aRH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aRH != 0 {
		goto BJ
	}
	ad1 = 0
BK:
	if Dd != 0 {
		goto BL
	}
	bN = 0
BM:
	kE = gr - bN
	aRI = base.B2i32(gr == bN)
	if gr == bN {
		b4 = 0
		kF = 0
		goto bF
	}
	gs = kE + (0-kE)&7 + 8
	rb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aRJ = *(*int32)(unsafe.Add(a, uint32(rb)+32))
	if uint32(aRJ) < uint32(gs) {
		goto BN
	}
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+4))
	if rc == 0 {
		goto ex
	}
	De = *(*int32)(unsafe.Add(a, uint32(rc)+4))
	Df = (0-De)&7 + De
	Dg = Df + gs
	aRL = *(*int32)(unsafe.Add(a, uint32(rc)+8))
	if base.B2i32(uint32(aRL) < uint32(Dg))|base.B2i32(uint32(Dg) < uint32(De)) != 0 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(rc)+4)) = Dg
	if Df != 0 {
		b4 = Df
		kF = gs
		goto bF
	}
ex:
	m.StepsLeft = b - 1
	aRM = Fn2611(m, rb, gs)
	a = m.M
	b = m.StepsLeft
	Dh = aRM
BO:
	if Dh != 0 {
		b4 = Dh
		kF = gs
		goto bF
	}
	aRN = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aRN != 0 {
		goto ap
	}
	aRO = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(aRO)
BP:
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = em
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = gq
	m.StepsLeft = b - 1
	Fn5445(m, n, 8582521, v+32)
	a = m.M
	b = m.StepsLeft
	Dj = 8637013
	gt = 2
	aR0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aR0 != 0 {
		goto aq
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(gt) < uint32(Dk) {
		goto BQ
	}
	ad6 = Dk
BR:
	aR1 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aR1 != 0 {
		goto BS
	}
	ad7 = 0
BT:
	if Dk != 0 {
		goto BU
	}
	bO = 0
BV:
	kH = gt - bO
	aR2 = base.B2i32(gt == bO)
	if gt == bO {
		b5 = 0
		kI = 0
		goto bG
	}
	gu = kH + (0-kH)&7 + 8
	rd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aR3 = *(*int32)(unsafe.Add(a, uint32(rd)+32))
	if uint32(aR3) < uint32(gu) {
		goto BW
	}
	re = *(*int32)(unsafe.Add(a, uint32(rd)+4))
	if re == 0 {
		goto ey
	}
	Dl = *(*int32)(unsafe.Add(a, uint32(re)+4))
	Dm = (0-Dl)&7 + Dl
	Dn = Dm + gu
	aR5 = *(*int32)(unsafe.Add(a, uint32(re)+8))
	if base.B2i32(uint32(aR5) < uint32(Dn))|base.B2i32(uint32(Dn) < uint32(Dl)) != 0 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(re)+4)) = Dn
	if Dm != 0 {
		b5 = Dm
		kI = gu
		goto bG
	}
ey:
	m.StepsLeft = b - 1
	aR6 = Fn2611(m, rd, gu)
	a = m.M
	b = m.StepsLeft
	Do = aR6
BX:
	if Do != 0 {
		b5 = Do
		kI = gu
		goto bG
	}
	aR7 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aR7 != 0 {
		goto aq
	}
	aR8 = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(aR8)
BY:
	goto Bp
ap:
	goto BP
BH:
	ad0 = gr
	goto BI
BJ:
	ad1 = ad0
	goto BK
BL:
	bN = ad1
	goto BM
bF:
	if bN != 0 {
		goto BZ
	}
	ad3 = Dc
B0:
	if gr == bN {
		goto ap
	}
	kG = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if kG == 0 {
		goto ez
	}
	aRS = *(*int32)(unsafe.Add(a, uint32(kG)+4))
	if b4 != kG+aRS+8 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = kF
	aRT = *(*int32)(unsafe.Add(a, uint32(kG)+4))
	*(*int32)(unsafe.Add(a, uint32(kG)+4)) = aRT + kF
	aRU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	Di = aRU
B1:
	if kE != 0 {
		goto B2
	}
B3:
	aRZ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aRZ - kE
	goto ap
BN:
	m.StepsLeft = b - 1
	aRK = Fn2612(m, rb, gs)
	a = m.M
	b = m.StepsLeft
	Dh = aRK
	goto BO
BZ:
	if bN != 0 {
		goto B4
	}
B5:
	aRR = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aRR - bN
	ad3 = Dc + bN
	goto B0
B4:
	ad2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aRP = *(*int32)(unsafe.Add(a, uint32(ad2)+4))
	aRQ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	base.MemoryCopy(m, ad2+aRP-aRQ+8, Dc, bN)
	goto B5
ez:
	ad4 = 0
	*(*int32)(unsafe.Add(a, uint32(b4))) = ad4
	ad5 = kF - 8
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = ad5
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ad5
	aRV = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aRV == ad4 {
		goto B6
	}
	aRW = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(aRW))) = b4
B7:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = b4
	Di = b4
	goto B1
B6:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b4
	goto B7
B2:
	aRX = *(*int32)(unsafe.Add(a, uint32(Di)+4))
	aRY = *(*int32)(unsafe.Add(a, uint32(n)+20))
	base.MemoryCopy(m, Di+aRX-aRY+8, ad3, kE)
	goto B3
aq:
	goto BY
BQ:
	ad6 = gt
	goto BR
BS:
	ad7 = ad6
	goto BT
BU:
	bO = ad7
	goto BV
bG:
	if bO != 0 {
		goto B8
	}
	ad9 = Dj
B9:
	if gt == bO {
		goto aq
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if kJ == 0 {
		goto eA
	}
	aSc = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	if b5 != kJ+aSc+8 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = kI
	aSd = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	*(*int32)(unsafe.Add(a, uint32(kJ)+4)) = aSd + kI
	aSe = *(*int32)(unsafe.Add(a, uint32(n)+16))
	Dp = aSe
Ca:
	if kH != 0 {
		goto Cb
	}
Cc:
	aSj = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aSj - kH
	goto aq
BW:
	m.StepsLeft = b - 1
	aR4 = Fn2612(m, rd, gu)
	a = m.M
	b = m.StepsLeft
	Do = aR4
	goto BX
B8:
	if bO != 0 {
		goto Cd
	}
Ce:
	aSb = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aSb - bO
	ad9 = Dj + bO
	goto B9
Cd:
	ad8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aR9 = *(*int32)(unsafe.Add(a, uint32(ad8)+4))
	aSa = *(*int32)(unsafe.Add(a, uint32(n)+20))
	base.MemoryCopy(m, ad8+aR9-aSa+8, Dj, bO)
	goto Ce
eA:
	aea = 0
	*(*int32)(unsafe.Add(a, uint32(b5))) = aea
	aeb = kI - 8
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = aeb
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aeb
	aSf = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aSf == aea {
		goto Cf
	}
	aSg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(aSg))) = b5
Cg:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = b5
	Dp = b5
	goto Ca
Cf:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b5
	goto Cg
Cb:
	aSh = *(*int32)(unsafe.Add(a, uint32(Dp)+4))
	aSi = *(*int32)(unsafe.Add(a, uint32(n)+20))
	base.MemoryCopy(m, Dp+aSh-aSi+8, ad9, kH)
	goto Cc
z3:
	aSp = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aee = ri + int32(uint32(aSp)>>8)
	aSq = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	kK = *(*int32)(unsafe.Add(a, uint32(aSq)+8))
	aef = *(*int32)(unsafe.Add(a, uint32(kK)))
	Ds = aef + kK
	aSr = int32(*(*uint8)(unsafe.Add(a, uint32(kK+32))))
	aeg = aSr & 3
	if aeg != 0 {
		goto Ch
	}
	aeh = kK
Ci:
	aSs = *(*int32)(unsafe.Add(a, uint32(aeh)))
	if uint32((aSs-aef)>>2) <= uint32(aee) {
		goto bD
	}
	if Ds != 0 {
		goto Cj
	}
	Dt = 4
Ck:
	if Dt != 0 {
		goto Cl
	}
	aei = 4
Cm:
	aSt = *(*int32)(unsafe.Add(a, uint32(aee<<2+aei)))
	Du = kK + aSt + 33
	goto z4
Ch:
	aeh = Ds - aeg<<2
	goto Ci
Cj:
	Dt = Ds
	goto Ck
Cl:
	aei = Dt
	goto Cm
z5:
	Dv = Du
	goto z6
z8:
	aSu = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aem = int32(uint32(aSu)>>8) + gv
	aSv = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	kL = *(*int32)(unsafe.Add(a, uint32(aSv)+8))
	aen = *(*int32)(unsafe.Add(a, uint32(kL)))
	Dw = aen + kL
	aSw = int32(*(*uint8)(unsafe.Add(a, uint32(kL+32))))
	aeo = aSw & 3
	if aeo != 0 {
		goto Cn
	}
	aep = kL
Co:
	aSx = *(*int32)(unsafe.Add(a, uint32(aep)))
	if uint32((aSx-aen)>>2) <= uint32(aem) {
		goto bD
	}
	if Dw != 0 {
		goto Cp
	}
	Dx = 4
Cq:
	if Dx != 0 {
		goto Cr
	}
	aeq = 4
Cs:
	aSy = *(*int32)(unsafe.Add(a, uint32(aem<<2+aeq)))
	gw = kL + aSy + 33
	goto z9
Cn:
	aep = Dw - aeo<<2
	goto Co
Cp:
	Dx = Dw
	goto Cq
Cr:
	aeq = Dx
	goto Cs
Ab:
	aSz = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aet = kM + int32(uint32(aSz)>>8)
	aSA = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	kN = *(*int32)(unsafe.Add(a, uint32(aSA)+8))
	aeu = *(*int32)(unsafe.Add(a, uint32(kN)))
	Dz = aeu + kN
	aSB = int32(*(*uint8)(unsafe.Add(a, uint32(kN+32))))
	aev = aSB & 3
	if aev != 0 {
		goto Ct
	}
	aew = kN
Cu:
	aSC = *(*int32)(unsafe.Add(a, uint32(aew)))
	if uint32((aSC-aeu)>>2) <= uint32(aet) {
		goto bD
	}
	if Dz != 0 {
		goto Cv
	}
	DA = 4
Cw:
	if DA != 0 {
		goto Cx
	}
	aex = 4
Cy:
	aSD = *(*int32)(unsafe.Add(a, uint32(aet<<2+aex)))
	kO = kN + aSD + 33
	goto Ac
Ct:
	aew = Dz - aev<<2
	goto Cu
Cv:
	DA = Dz
	goto Cw
Cx:
	aex = DA
	goto Cy
Ad:
	rk = kO
	rl = 1
	goto Ae
Af:
	if aJ != 0 {
		goto Cz
	}
	atB = 0
CA:
	aez = 0
	if base.B2i32(aJ == aez)|ael == aez {
		goto CB
	}
	uk = atB
CC:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = rj
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = rf
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = gq
	m.StepsLeft = b - 1
	Fn5445(m, n, 8582503, v+16)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(ng == 0) == 0 {
		goto CD
	}
	D7 = 8637013
	gy = 2
	aSR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aSR != 0 {
		goto ar
	}
	D8 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(gy) < uint32(D8) {
		goto CE
	}
	ae8 = D8
CF:
	aSS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aSS != 0 {
		goto CG
	}
	ae9 = 0
CH:
	if D8 != 0 {
		goto CI
	}
	bP = 0
CJ:
	kS = gy - bP
	aST = base.B2i32(gy == bP)
	if gy == bP {
		b6 = 0
		kT = 0
		goto bH
	}
	gz = kS + (0-kS)&7 + 8
	rs = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aSU = *(*int32)(unsafe.Add(a, uint32(rs)+32))
	if uint32(aSU) < uint32(gz) {
		goto CK
	}
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+4))
	if rt == 0 {
		goto eB
	}
	D9 = *(*int32)(unsafe.Add(a, uint32(rt)+4))
	Ea = (0-D9)&7 + D9
	Eb = Ea + gz
	aSW = *(*int32)(unsafe.Add(a, uint32(rt)+8))
	if base.B2i32(uint32(aSW) < uint32(Eb))|base.B2i32(uint32(Eb) < uint32(D9)) != 0 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(rt)+4)) = Eb
	if Ea != 0 {
		b6 = Ea
		kT = gz
		goto bH
	}
eB:
	m.StepsLeft = b - 1
	aSX = Fn2611(m, rs, gz)
	a = m.M
	b = m.StepsLeft
	Ec = aSX
CL:
	if Ec != 0 {
		b6 = Ec
		kT = gz
		goto bH
	}
	aSY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aSY != 0 {
		goto ar
	}
	aSZ = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(aSZ)
eC:
	aTb = *(*int32)(unsafe.Add(a, uint32(u)+84))
	afe = 1
	*(*int32)(unsafe.Add(a, uint32(u)+84)) = aTb + afe
	aTc = *(*int32)(unsafe.Add(a, uint32(u)+88))
	atC = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = aTc + base.B2i32(uk != atC)
	if uint32(rh) <= uint32(gv) {
		goto CM
	}
	atD = uk
CN:
	aff = rj + afe
	atE = uh - atD
	goto Ag
Cz:
	atB = uh
	goto CA
CB:
	aeA = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	if aeA != 0 {
		goto CO
	}
	aeB = 0
CP:
	rm = gw - aeB
	DB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	DC = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if DC != 0 {
		goto CQ
	}
	rn = DB
CR:
	ui = 0
	if rn == DB+DC<<4 {
		Ke = ui
		goto eD
	}
	aSG = *(*int32)(unsafe.Add(a, uint32(rn)))
	if aSG != rm {
		Ke = 0
		goto eD
	}
	bdG = *(*int64)(unsafe.Add(a, uint32(rn)+8))
	Ke = bdG
eD:
	if rl&1 == 0 {
		Kg = ui
		goto bI
	}
	er = rk
CS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aeD = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	aSH = int32(*(*uint8)(unsafe.Add(a, uint32(aeD<<3)+uint32(_consts[35]))))
	aeE = er + aSH
	if uint32(aeE) < uint32(gw) {
		er = aeE
		goto CS
	}
	aeF = aeD - 141
	if int32(1)<<(uint(aeF)%32)&1832390657 != 0 {
		goto CT
	}
	aeG = 0
CU:
	if aeG != 0 {
		Kg = ui
		goto bI
	}
	DJ = 0
	ro = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	if ro == DJ {
		goto CV
	}
	aeI = *(*int32)(unsafe.Add(a, uint32(ro)+8))
	aeJ = aeI + 33
	aeK = *(*int32)(unsafe.Add(a, uint32(aeI)+8))
	if uint32(aeJ+aeK) <= uint32(er) {
		DK = er
		goto eE
	}
	aeL = aeJ
	aeM = aeK
CW:
	DK = aeL + aeM
eE:
	aSJ = *(*int32)(unsafe.Add(a, uint32(ak&-1048576)+32))
	aeN = *(*int32)(unsafe.Add(a, uint32(aSJ)+1316))
	kP = *(*int32)(unsafe.Add(a, uint32(aeN)+24))
	aeO = int32(*(*uint8)(unsafe.Add(a, uint32(aeN)+16)))
	aeP = 32 - aeO
	if kP != 0 {
		goto CX
	}
	aeQ = 0
CY:
	aeR = 2
	DL = kP + aeQ<<(uint(aeR)%32)
	DM = ak * -480352335
	DN = int32(uint32(DM) >> (uint(aeO) % 32))
	DO = DL + DN<<3
	aeS = *(*int32)(unsafe.Add(a, uint32(kP+DN<<(uint(aeR)%32))))
	if aeS == 0 {
		kQ = DO
		goto as
	}
	if DM == aeS&-2 {
		goto CZ
	}
C0:
	aeT = -1
	aeU = int32(int64(aeT<<(uint(aeP)%32)) ^ int64(aeT))
	DP = aeU & (DN + 1)
	aeV = DL + DP<<3
	aeW = *(*int32)(unsafe.Add(a, uint32(kP+DP<<2)))
	if aeW == 0 {
		kQ = aeV
		goto as
	}
	aeX = DP
	DQ = 2
	DR = aeV
	aeY = aeW
C1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if DM == aeY&-2 {
		goto C2
	}
C3:
	DS = (aeX + DQ) & aeU
	aeZ = DL + DS<<3
	ae0 = *(*int32)(unsafe.Add(a, uint32(kP+DS<<2)))
	if ae0 != 0 {
		aeX = DS
		DQ = DQ + 1
		DR = aeZ
		aeY = ae0
		goto C1
	}
	kQ = aeZ
as:
	rp = *(*int32)(unsafe.Add(a, uint32(kQ)+4))
	if ro != 0 {
		goto C4
	}
	ae1 = DJ
C5:
	DT = *(*int32)(unsafe.Add(a, uint32(rp)+4))
	if DT != 0 {
		goto C6
	}
	goto u
CO:
	aSE = *(*int32)(unsafe.Add(a, uint32(aeA)+8))
	aeB = aSE + 33
	goto CP
CQ:
	DD = DC
	DE = DB
C7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DF = int32(uint32(DD) >> 1)
	aeC = DE + DF<<4
	DG = *(*int32)(unsafe.Add(a, uint32(aeC)))
	aSF = base.B2i32(uint32(DG) < uint32(rm))
	if uint32(DG) < uint32(rm) {
		goto C8
	}
	DH = DE
C9:
	if uint32(DG) < uint32(rm) {
		goto Da
	}
	DI = DF
Db:
	if DI != 0 {
		DD = DI
		DE = DH
		goto C7
	}
	rn = DH
	goto CR
C8:
	DH = aeC + 16
	goto C9
Da:
	DI = DD + (DF ^ -1)
	goto Db
bI:
	uk = Ke - Kg
	goto CC
CT:
	aeG = base.B2i32(uint32(aeF) <= 30)
	goto CU
Dc:
	Kg = nh
	goto bI
CV:
	aSI = *(*int32)(unsafe.Add(a, 8))
	aeH = *(*int32)(unsafe.Add(a, uint32(aSI)+8))
	if uint32(er) < uint32(aeH) {
		aeL = DJ
		aeM = aeH
		goto CW
	}
	DK = er
	goto eE
CX:
	aeQ = int32(1) << (uint(aeP) % 32)
	goto CY
CZ:
	aSK = *(*int32)(unsafe.Add(a, uint32(DO)))
	if aSK == ak {
		kQ = DO
		goto as
	}
	goto C0
C2:
	aSL = *(*int32)(unsafe.Add(a, uint32(DR)))
	if aSL == ak {
		kQ = DR
		goto as
	}
	goto C3
C4:
	aSM = *(*int32)(unsafe.Add(a, uint32(ro)+8))
	ae1 = aSM + 33
	goto C5
C6:
	gx = DK - ae1
	DU = *(*int32)(unsafe.Add(a, uint32(rp)))
	ae2 = DU + DT<<4
	DV = DU
	DW = DT
Dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DX = int32(uint32(DW) >> 1)
	ae3 = DV + DX<<4
	DY = *(*int32)(unsafe.Add(a, uint32(ae3)))
	aSN = base.B2i32(uint32(DY) < uint32(gx))
	if uint32(DY) < uint32(gx) {
		goto De
	}
	es = DV
Df:
	if uint32(DY) < uint32(gx) {
		goto Dg
	}
	DZ = DX
Dh:
	if DZ != 0 {
		DV = es
		DW = DZ
		goto Dd
	}
	if es == ae2 {
		goto Di
	}
	aSO = *(*int32)(unsafe.Add(a, uint32(es)))
	if aSO == gx {
		rq = es
		goto eF
	}
	if es == DU {
		nh = ui
		goto M
	}
	rq = es - 16
eF:
	Kf = *(*int64)(unsafe.Add(a, uint32(rq)+8))
	ae4 = *(*int32)(unsafe.Add(a, uint32(rq)))
	if ae4 == gx {
		nh = Kf
		goto M
	}
	D0 = *(*int32)(unsafe.Add(a, uint32(rp)+16))
	if D0 == 0 {
		nh = Kf
		goto M
	}
	D1 = *(*int32)(unsafe.Add(a, uint32(rp)+12))
	ae5 = D1 + D0<<4
	kR = gx
	uj = Kf
Dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D2 = D1
	D3 = D0
Dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D4 = int32(uint32(D3) >> 1)
	ae6 = D2 + D4<<4
	D5 = *(*int32)(unsafe.Add(a, uint32(ae6)))
	aSP = base.B2i32(uint32(D5) < uint32(kR))
	if uint32(D5) < uint32(kR) {
		goto Dl
	}
	et = D2
Dm:
	if uint32(D5) < uint32(kR) {
		goto Dn
	}
	D6 = D4
Do:
	if D6 != 0 {
		D2 = et
		D3 = D6
		goto Dk
	}
	if et == ae5 {
		rr = ae5 - 16
		goto eG
	}
	aSQ = *(*int32)(unsafe.Add(a, uint32(et)))
	if kR == aSQ {
		rr = et
		goto eG
	}
	if et == D1 {
		nh = uj
		goto M
	}
	rr = et - 16
eG:
	ae7 = *(*int32)(unsafe.Add(a, uint32(rr)))
	if uint32(ae7) <= uint32(ae4) {
		nh = uj
		goto M
	}
	bdH = *(*int64)(unsafe.Add(a, uint32(rr)+8))
	kR = ae7 - 1
	uj = uj - bdH
	goto Dj
De:
	es = ae3 + 16
	goto Df
Dg:
	DZ = DW + (DX ^ -1)
	goto Dh
M:
	goto Dc
Di:
	rq = ae2 - 16
	goto eF
Dl:
	et = ae6 + 16
	goto Dm
Dn:
	D6 = D3 + (D4 ^ -1)
	goto Do
CD:
	*(*int64)(unsafe.Add(a, uint32(v))) = uk
	m.StepsLeft = b - 1
	Fn5445(m, n, 8630073, v)
	a = m.M
	b = m.StepsLeft
	goto eC
ar:
	goto eC
CE:
	ae8 = gy
	goto CF
CG:
	ae9 = ae8
	goto CH
CI:
	bP = ae9
	goto CJ
bH:
	if bP != 0 {
		goto Dp
	}
	afb = D7
Dq:
	if gy == bP {
		goto ar
	}
	kU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if kU == 0 {
		goto eH
	}
	aS3 = *(*int32)(unsafe.Add(a, uint32(kU)+4))
	if b6 != kU+aS3+8 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = kT
	aS4 = *(*int32)(unsafe.Add(a, uint32(kU)+4))
	*(*int32)(unsafe.Add(a, uint32(kU)+4)) = aS4 + kT
	aS5 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	Ed = aS5
Dr:
	if kS != 0 {
		goto Ds
	}
Dt:
	aTa = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aTa - kS
	goto ar
CK:
	m.StepsLeft = b - 1
	aSV = Fn2612(m, rs, gz)
	a = m.M
	b = m.StepsLeft
	Ec = aSV
	goto CL
Dp:
	if bP != 0 {
		goto Du
	}
Dv:
	aS2 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aS2 - bP
	afb = D7 + bP
	goto Dq
Du:
	afa = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aS0 = *(*int32)(unsafe.Add(a, uint32(afa)+4))
	aS1 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	base.MemoryCopy(m, afa+aS0-aS1+8, D7, bP)
	goto Dv
eH:
	afc = 0
	*(*int32)(unsafe.Add(a, uint32(b6))) = afc
	afd = kT - 8
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = afd
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = afd
	aS6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aS6 == afc {
		goto Dw
	}
	aS7 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(aS7))) = b6
Dx:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = b6
	Ed = b6
	goto Dr
Dw:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b6
	goto Dx
Ds:
	aS8 = *(*int32)(unsafe.Add(a, uint32(Ed)+4))
	aS9 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	base.MemoryCopy(m, Ed+aS8-aS9+8, afb, kS)
	goto Dt
CM:
	atD = atC
	goto CN
zy:
	aTp = *(*int32)(unsafe.Add(a, uint32(l)+2384))
	aTq = int32(*(*uint8)(unsafe.Add(a, uint32(aTp+afj-1))))
	afk = aTq
	goto zz
Dy:
	aTv = *(*int32)(unsafe.Add(a, uint32(l)+2388))
	if aTv != 0 {
		goto at
	}
	aft = *(*int32)(unsafe.Add(a, uint32(l)+2404))
	if aft == 0 {
		goto at
	}
	aTw = *(*int32)(unsafe.Add(a, uint32(l)+2400))
	aTx = int32(*(*uint8)(unsafe.Add(a, uint32(aTw+aft-1))))
	if aTx != 128 {
		goto at
	}
	aTy = m.G0
	a1 = aTy - 16
	m.G0 = a1
	afu = *(*int32)(unsafe.Add(a, uint32(h)+2260))
	if afu != 0 {
		goto Dz
	}
	afx = 0
	m.StepsLeft = b - 1
	Fn10874(m, afx, afx)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
DA:
	afs = 0
	m.StepsLeft = b - 1
	Fn10874(m, afs, afs)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
DB:
	afr = 0
	m.StepsLeft = b - 1
	Fn10874(m, afr, afr)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
zA:
	bdI = int64(*(*int32)(unsafe.Add(a, uint32(lm)+8)))
	bdJ = *(*int64)(unsafe.Add(a, uint32(lm)))
	atF = bdI + bdJ*1000000000
	afl = h - -64 + gM<<3
	Kh = *(*int64)(unsafe.Add(a, uint32(afl)))
	if uint64(atF) < uint64(Kh) {
		goto DC
	}
	un = atF
DD:
	if gM != 0 {
		goto DE
	}
	*(*int64)(unsafe.Add(a, uint32(h)+1088)) = un
	afn = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if afn == 0 {
		goto DA
	}
	*(*int32)(unsafe.Add(a, uint32(h)+2244)) = afn - 1
	bdK = *(*int64)(unsafe.Add(a, uint32(h)+64))
	Ki = bdK
DF:
	atG = 9223372036854775807
	uo = un - Ki
	if uint64(atG) <= uint64(uo) {
		goto DG
	}
	atH = uo
DH:
	if 0 < uo {
		goto DI
	}
	atI = uo
DJ:
	if uint64(Ki) < uint64(un) {
		goto DK
	}
	Kj = atI
DL:
	afo = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if afo != 0 {
		goto DM
	}
DN:
	*(*int64)(unsafe.Add(a, uint32(afl))) = 0
	afq = h + gM<<3
	bdM = *(*int64)(unsafe.Add(a, uint32(afq)+1104))
	*(*int64)(unsafe.Add(a, uint32(afq)+1104)) = bdM + Kj
	m.G0 = lm + 16
	goto Dy
DC:
	aTt = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2308)) = uint8(aTt)
	un = Kh
	goto DD
DE:
	afm = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if afm == 0 {
		goto DB
	}
	*(*int32)(unsafe.Add(a, uint32(h)+2244)) = afm - 1
	Ki = Kh
	goto DF
DG:
	atH = atG
	goto DH
DI:
	atI = int64(-9223372036854775807 - 1)
	goto DJ
DK:
	Kj = atH
	goto DL
DM:
	aTu = *(*int32)(unsafe.Add(a, uint32(h)+48))
	afp = aTu + afo*2176 + gM<<3 - 2072
	bdL = *(*int64)(unsafe.Add(a, uint32(afp)))
	*(*int64)(unsafe.Add(a, uint32(afp))) = bdL + Kj
	goto DN
at:
	afz = 25954296
	*(*int32)(unsafe.Add(a, uint32(f)+1648)) = afz
	*(*int64)(unsafe.Add(a, uint32(f)+1636)) = 4294967296
	Ep = f + 1644
	*(*int32)(unsafe.Add(a, uint32(f)+1632)) = Ep
	m.StepsLeft = b - 1
	afA = Fn1044(m, afz)
	a = m.M
	b = m.StepsLeft
	if afA == 0 {
		goto DO
	}
	arj = afA
	goto cI
eI:
	m.StepsLeft = b - 1
	Fn10874(m, afy, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Dz:
	El = afu - 1
	*(*int32)(unsafe.Add(a, uint32(h)+2260)) = El
	if El == 0 {
		goto eJ
	}
	Em = El
DP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aTz = *(*int32)(unsafe.Add(a, uint32(h)+2256))
	En = int32(*(*uint8)(unsafe.Add(a, uint32(aTz+Em-1))))
	if uint32((En-127)&255) < 2 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(h)+2260)) = Em - 1
	if En != 0 {
		goto DQ
	}
	atJ = *(*int64)(unsafe.Add(a, uint32(h)+1088))
	m.StepsLeft = b - 1
	aTA = Fn914(m, 25349928, a1)
	a = m.M
	b = m.StepsLeft
	bdN = *(*int64)(unsafe.Add(a, uint32(h)+1096))
	atK = 9223372036854775807
	bdO = int64(*(*int32)(unsafe.Add(a, uint32(a1)+8)))
	bdP = *(*int64)(unsafe.Add(a, uint32(a1)))
	atL = bdO + bdP*1000000000
	up = atL - atJ
	if uint64(atK) <= uint64(up) {
		goto DR
	}
	atM = up
DS:
	if 0 < up {
		goto DT
	}
	atN = up
DU:
	if uint64(atJ) < uint64(atL) {
		goto DV
	}
	atO = atN
DW:
	*(*int64)(unsafe.Add(a, uint32(h)+1096)) = bdN + atO
	afv = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if afv == 0 {
		goto DX
	}
	aTD = *(*int32)(unsafe.Add(a, uint32(h)+2240))
	aTE = int32(*(*uint8)(unsafe.Add(a, uint32(aTD+afv-1))))
	m.StepsLeft = b - 1
	aTF = Fn914(m, 25349928, a1)
	a = m.M
	b = m.StepsLeft
	bdS = int64(*(*int32)(unsafe.Add(a, uint32(a1)+8)))
	bdT = *(*int64)(unsafe.Add(a, uint32(a1)))
	Kk = bdS + bdT*1000000000
	ln = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if aTE == 127 {
		goto DY
	}
	if ln == 0 {
		goto DZ
	}
	aTG = *(*int32)(unsafe.Add(a, uint32(h)+2240))
	Eo = int32(*(*uint8)(unsafe.Add(a, uint32(aTG+ln-1))))
	if 127 <= uint32(Eo) {
		afy = Eo
		goto eI
	}
	atP = *(*int64)(unsafe.Add(a, uint32(h - -64 + Eo<<3)))
	if uint64(atP) <= uint64(Kk) {
		goto D0
	}
	aTH = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2308)) = uint8(aTH)
	rA = ln
	uq = atP
bJ:
	aTI = *(*int32)(unsafe.Add(a, uint32(h)+2240))
	aTJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aTI+rA))) = uint8(aTJ)
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = uq
	aTK = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	*(*int32)(unsafe.Add(a, uint32(h)+2244)) = aTK + 1
D1:
	afw = *(*int32)(unsafe.Add(a, uint32(h)+2260))
	if afw != 0 {
		Em = afw
		goto DP
	}
eJ:
	m.G0 = a1 + 16
	goto at
DQ:
	m.StepsLeft = b - 1
	Fn3730(m, h, En)
	a = m.M
	b = m.StepsLeft
	goto D1
DR:
	atM = atK
	goto DS
DT:
	atN = int64(-9223372036854775807 - 1)
	goto DU
DV:
	atO = atM
	goto DW
DX:
	m.StepsLeft = b - 1
	aTB = Fn914(m, 25349928, a1)
	a = m.M
	b = m.StepsLeft
	bdQ = int64(*(*int32)(unsafe.Add(a, uint32(a1)+8)))
	bdR = *(*int64)(unsafe.Add(a, uint32(a1)))
	aTC = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	rA = aTC
	uq = bdQ + bdR*1000000000
	goto bJ
DY:
	rA = ln
	uq = Kk
	goto bJ
DZ:
	afy = 127
	goto eI
D0:
	rA = ln
	uq = Kk
	goto bJ
bK:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(f)+1120)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+1116)) = f + 1124
	*(*uint8)(unsafe.Add(a, uint32(f)+1104)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(f)+976)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(f)+968)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(f)+840)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(f)+832)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(f)+704)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(f)+696)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(f)+568)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(f)+560)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(f)+432)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(f)+424)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(f)+296)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(f)+288)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(f)+160)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(f)+152)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = I
	aUQ = 48
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(aUQ)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = f + 1632
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	Ez = *(*int32)(unsafe.Add(a, uint32(l)+2852))
	if Ez == I {
		goto eK
	}
	agv = 8
	if uint32(agv) <= uint32(Ez) {
		goto D2
	}
	agw = Ez
D3:
	EA = 0
D4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lv = *(*int32)(unsafe.Add(a, uint32(f)+1120))
	EB = *(*int32)(unsafe.Add(a, uint32(f)+1116))
	aUR = *(*int32)(unsafe.Add(a, uint32(EB)+4))
	if uint32(aUR) <= uint32(lv) {
		goto eK
	}
	J = f + 8 + EA
	agx = J + 144
	aUS = int32(*(*uint8)(unsafe.Add(a, uint32(agx))))
	if aUS != 0 {
		goto aB
	}
	agy = J + 16
	*(*int32)(unsafe.Add(a, uint32(agy))) = 25404524
	atV = 0
	*(*int64)(unsafe.Add(a, uint32(J+56))) = atV
	agz = 48
	lw = 0
	*(*uint8)(unsafe.Add(a, uint32(J+agz))) = uint8(lw)
	*(*int64)(unsafe.Add(a, uint32(J+40))) = 4
	*(*uint8)(unsafe.Add(a, uint32(J+36))) = uint8(agz)
	*(*int32)(unsafe.Add(a, uint32(J+32))) = l
	*(*uint8)(unsafe.Add(a, uint32(J+28))) = uint8(lw)
	EC = J + 20
	*(*int32)(unsafe.Add(a, uint32(J+24))) = EC
	*(*int64)(unsafe.Add(a, uint32(J - -64))) = atV
	*(*int32)(unsafe.Add(a, uint32(J+72))) = lw
	*(*int32)(unsafe.Add(a, uint32(J+128))) = lw
	aUT = 2
	*(*uint8)(unsafe.Add(a, uint32(J+120))) = uint8(aUT)
	*(*int32)(unsafe.Add(a, uint32(J+96))) = lw
	*(*int64)(unsafe.Add(a, uint32(J+88))) = 9223372036854775807
	*(*int32)(unsafe.Add(a, uint32(J+76))) = 1767
	*(*int32)(unsafe.Add(a, uint32(EC))) = EC
	*(*int32)(unsafe.Add(a, uint32(J+80))) = f + 1116
	agA = *(*int32)(unsafe.Add(a, uint32(EB)+4))
	if uint32(agA) <= uint32(lv) {
		goto D5
	}
	agB = 136
	aUU = *(*int32)(unsafe.Add(a, uint32(EB)))
	bd3 = *(*int64)(unsafe.Add(a, uint32(aUU+lv<<3)))
	*(*int64)(unsafe.Add(a, uint32(J+agB))) = bd3
	ED = 1
	*(*uint8)(unsafe.Add(a, uint32(agx))) = uint8(ED)
	*(*int32)(unsafe.Add(a, uint32(f)+1120)) = lv + ED
	m.StepsLeft = b - 1
	Fn3763(m, l, agy, f+1632)
	a = m.M
	b = m.StepsLeft
	aUV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aUV + ED
	agC = EA + agB
	if agw*136 != agC {
		EA = agC
		goto D4
	}
eK:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+1648))
	EE = 0
	rM = *(*int32)(unsafe.Add(a, uint32(b7)))
	agD = rM & 128
	aUW = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	agE = rM & 15
	if agE == EE {
		EG = EE
		EH = EE
		goto bL
	}
	agF = m.G1
	rN = agF + 52
	aUX = *(*int32)(unsafe.Add(a, uint32(rN)+20))
	agG = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if aUX != agG&1073741823 {
		EL = 63
		goto bM
	}
	if rM&3 != 1 {
		goto eL
	}
	agH = *(*int32)(unsafe.Add(a, uint32(b7)+20))
	if agH == 0 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+20)) = agH - 1
	EM = 0
D6:
	if EM == 0 {
		goto D7
	}
	I4 = EM
	goto aC
eM:
	Ey = 0
	*(*int32)(unsafe.Add(a, uint32(f)+1128)) = Ey
	agu = *(*int32)(unsafe.Add(a, uint32(f)+1124))
	if agu == lt {
		rL = Ey
		goto bK
	}
	m.StepsLeft = b - 1
	Fn1062(m, agu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+1132)) = 8
	*(*int32)(unsafe.Add(a, uint32(f)+1124)) = lt
	rL = Ey
	goto bK
DO:
	Eq = *(*int32)(unsafe.Add(a, uint32(l)+2388))
	if Eq == 0 {
		goto bN
	}
	aTL = *(*int32)(unsafe.Add(a, uint32(l)+2384))
	aTM = int32(*(*uint8)(unsafe.Add(a, uint32(aTL+Eq-1))))
	if aTM != 0 {
		goto bN
	}
	afB = Eq
D8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aTN = *(*int32)(unsafe.Add(a, uint32(l)+2400))
	aTO = *(*int32)(unsafe.Add(a, uint32(l)+2404))
	aTP = *(*int32)(unsafe.Add(a, uint32(l)+2384))
	afC = 1
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aTP+afB-afC))))
	*(*uint8)(unsafe.Add(a, uint32(aTN+aTO))) = uint8(eM)
	aTQ = *(*int32)(unsafe.Add(a, uint32(l)+2404))
	*(*int32)(unsafe.Add(a, uint32(l)+2404)) = aTQ + afC
	aTR = m.G0
	lo = aTR - 16
	m.G0 = lo
	m.StepsLeft = b - 1
	aTS = Fn914(m, 25349928, lo)
	a = m.M
	b = m.StepsLeft
	if uint32(eM) < 127 {
		goto D9
	}
	m.StepsLeft = b - 1
	Fn10874(m, eM, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	aTZ = m.G0
	lp = aTZ - 16
	m.G0 = lp
	switch int32(-16) {
	case 0:
		goto Ea
	case 1:
		gN = 128
		goto bO
	default:
	}
	afM = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if afM != 0 {
		goto Eb
	}
	afN = 127
Ec:
	aT2 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	lq = aT2
Ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(lq) {
		goto Ee
	}
	afO = lq << 4
	aT3 = int32(*(*uint8)(unsafe.Add(a, uint32(afO)+uint32(_consts[13]))))
	if aT3 == afN {
		gN = lq
		goto bO
	}
	afP = int32(*(*uint8)(unsafe.Add(a, uint32(afO)+uint32(_consts[14]))))
	if afP != 127 {
		lq = afP
		goto Ed
	}
	m.StepsLeft = b - 1
	aT4 = Fn3719(m, 50)
	a = m.M
	b = m.StepsLeft
	afQ = 66
	afR = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if afR == 0 {
		Er = afQ
		goto eN
	}
	aT5 = *(*int32)(unsafe.Add(a, uint32(h)+2240))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(aT5+afR-1))))
	if base.B2i32(lr == 0)|base.B2i32(lr == 127) != 0 {
		Er = afQ
		goto eN
	}
	if 127 <= uint32(lr) {
		goto Ef
	}
	aT6 = int32(*(*uint8)(unsafe.Add(a, uint32(lr<<4)+uint32(_consts[15]))))
	Er = aT6
eN:
	m.StepsLeft = b - 1
	aT7 = Fn3719(m, Er)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(lp)+4)) = aT7
	*(*int32)(unsafe.Add(a, uint32(lp))) = aT4
	m.StepsLeft = b - 1
	aT8 = Fn10873(m, 8451942, lp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aT8
	base.Wasm_trap_unreachable()
	for {
	}
Eg:
	aTV = *(*int32)(unsafe.Add(a, uint32(l)+2400))
	aTW = *(*int32)(unsafe.Add(a, uint32(l)+2404))
	aTX = 128
	*(*uint8)(unsafe.Add(a, uint32(aTV+aTW))) = uint8(aTX)
	aTY = *(*int32)(unsafe.Add(a, uint32(l)+2404))
	*(*int32)(unsafe.Add(a, uint32(l)+2404)) = aTY + 1
	goto bN
Eh:
	afL = *(*int32)(unsafe.Add(a, uint32(l)+2388))
	if afL != 0 {
		afB = afL
		goto D8
	}
	goto Eg
Ei:
	afK = 0
	m.StepsLeft = b - 1
	Fn10874(m, afK, afK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ej:
	afJ = 0
	m.StepsLeft = b - 1
	Fn10874(m, afJ, afJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D9:
	bdU = int64(*(*int32)(unsafe.Add(a, uint32(lo)+8)))
	bdV = *(*int64)(unsafe.Add(a, uint32(lo)))
	atQ = bdU + bdV*1000000000
	afD = h - -64 + eM<<3
	Kl = *(*int64)(unsafe.Add(a, uint32(afD)))
	if uint64(atQ) < uint64(Kl) {
		goto Ek
	}
	ur = atQ
El:
	if eM != 0 {
		goto Em
	}
	*(*int64)(unsafe.Add(a, uint32(h)+1088)) = ur
	afF = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if afF == 0 {
		goto Ei
	}
	*(*int32)(unsafe.Add(a, uint32(h)+2244)) = afF - 1
	bdW = *(*int64)(unsafe.Add(a, uint32(h)+64))
	Km = bdW
En:
	atR = 9223372036854775807
	us = ur - Km
	if uint64(atR) <= uint64(us) {
		goto Eo
	}
	atS = us
Ep:
	if 0 < us {
		goto Eq
	}
	atT = us
Er:
	if uint64(Km) < uint64(ur) {
		goto Es
	}
	Kn = atT
Et:
	afG = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if afG != 0 {
		goto Eu
	}
Ev:
	*(*int64)(unsafe.Add(a, uint32(afD))) = 0
	afI = h + eM<<3
	bdY = *(*int64)(unsafe.Add(a, uint32(afI)+1104))
	*(*int64)(unsafe.Add(a, uint32(afI)+1104)) = bdY + Kn
	m.G0 = lo + 16
	goto Eh
Ek:
	aTT = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2308)) = uint8(aTT)
	ur = Kl
	goto El
Em:
	afE = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if afE == 0 {
		goto Ej
	}
	*(*int32)(unsafe.Add(a, uint32(h)+2244)) = afE - 1
	Km = Kl
	goto En
Eo:
	atS = atR
	goto Ep
Eq:
	atT = int64(-9223372036854775807 - 1)
	goto Er
Es:
	Kn = atS
	goto Et
Eu:
	aTU = *(*int32)(unsafe.Add(a, uint32(h)+48))
	afH = aTU + afG*2176 + eM<<3 - 2072
	bdX = *(*int64)(unsafe.Add(a, uint32(afH)))
	*(*int64)(unsafe.Add(a, uint32(afH))) = bdX + Kn
	goto Ev
Ew:
	aT9 = m.G0
	dp = aT9 - 16
	m.G0 = dp
	afS = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if afS == 0 {
		goto Ex
	}
	aUc = *(*int32)(unsafe.Add(a, uint32(h)+2240))
	aUd = int32(*(*uint8)(unsafe.Add(a, uint32(aUc+afS-1))))
	m.StepsLeft = b - 1
	aUe = Fn914(m, 25349928, dp)
	a = m.M
	b = m.StepsLeft
	bd1 = int64(*(*int32)(unsafe.Add(a, uint32(dp)+8)))
	bd2 = *(*int64)(unsafe.Add(a, uint32(dp)))
	Ko = bd1 + bd2*1000000000
	afT = 127
	ls = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if aUd == afT {
		goto Ey
	}
	if ls == 0 {
		afU = afT
		goto eO
	}
	aUf = *(*int32)(unsafe.Add(a, uint32(h)+2240))
	Es = int32(*(*uint8)(unsafe.Add(a, uint32(aUf+ls-1))))
	if 127 <= uint32(Es) {
		afU = Es
		goto eO
	}
	atU = *(*int64)(unsafe.Add(a, uint32(h - -64 + Es<<3)))
	if uint64(atU) <= uint64(Ko) {
		goto Ez
	}
	aUg = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2308)) = uint8(aUg)
	rB = ls
	ut = atU
bP:
	aUh = *(*int32)(unsafe.Add(a, uint32(h)+2240))
	*(*uint8)(unsafe.Add(a, uint32(aUh+rB))) = uint8(gN)
	aUi = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	*(*int32)(unsafe.Add(a, uint32(h)+2244)) = aUi + 1
	if 127 <= uint32(gN) {
		goto EA
	}
	*(*int64)(unsafe.Add(a, uint32(h+gN<<3)+64)) = ut
	m.G0 = dp + 16
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(f)+1600)) = aM
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+1592)) = uint8(C)
	hC = 4
	*(*int64)(unsafe.Add(a, uint32(f)+1584)) = hC
	aUj = 38
	*(*uint8)(unsafe.Add(a, uint32(f)+1580)) = uint8(aUj)
	*(*int32)(unsafe.Add(a, uint32(f)+1576)) = l
	*(*uint8)(unsafe.Add(a, uint32(f)+1572)) = uint8(C)
	afV = f + 1560
	gO = 4
	rC = afV | gO
	*(*int32)(unsafe.Add(a, uint32(f)+1568)) = rC
	*(*int32)(unsafe.Add(a, uint32(f)+1564)) = rC
	*(*int64)(unsafe.Add(a, uint32(f)+1608)) = aM
	*(*int32)(unsafe.Add(a, uint32(f)+1616)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+1624)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+1620)) = 1761
	gP = 25404164
	*(*int32)(unsafe.Add(a, uint32(f)+1560)) = gP
	aK = f + 1632
	*(*int32)(unsafe.Add(a, uint32(f)+1628)) = aK
	m.StepsLeft = b - 1
	Fn3763(m, l, afV, aK)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(f)+1528)) = aM
	*(*uint8)(unsafe.Add(a, uint32(f)+1520)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(f)+1512)) = hC
	aUk = 49
	*(*uint8)(unsafe.Add(a, uint32(f)+1508)) = uint8(aUk)
	*(*int32)(unsafe.Add(a, uint32(f)+1504)) = l
	*(*uint8)(unsafe.Add(a, uint32(f)+1500)) = uint8(C)
	afW = f + 1488
	rD = afW | gO
	*(*int32)(unsafe.Add(a, uint32(f)+1496)) = rD
	*(*int32)(unsafe.Add(a, uint32(f)+1492)) = rD
	*(*int64)(unsafe.Add(a, uint32(f)+1536)) = aM
	*(*int32)(unsafe.Add(a, uint32(f)+1544)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+1552)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+1548)) = 1762
	*(*int32)(unsafe.Add(a, uint32(f)+1488)) = gP
	*(*int32)(unsafe.Add(a, uint32(f)+1556)) = aK
	m.StepsLeft = b - 1
	Fn3763(m, l, afW, aK)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(f)+1456)) = aM
	*(*uint8)(unsafe.Add(a, uint32(f)+1448)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(f)+1440)) = hC
	aUl = 42
	*(*uint8)(unsafe.Add(a, uint32(f)+1436)) = uint8(aUl)
	*(*int32)(unsafe.Add(a, uint32(f)+1432)) = l
	*(*uint8)(unsafe.Add(a, uint32(f)+1428)) = uint8(C)
	afX = f + 1416
	rE = afX | gO
	*(*int32)(unsafe.Add(a, uint32(f)+1424)) = rE
	*(*int32)(unsafe.Add(a, uint32(f)+1420)) = rE
	*(*int64)(unsafe.Add(a, uint32(f)+1464)) = aM
	*(*int32)(unsafe.Add(a, uint32(f)+1472)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+1480)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+1476)) = 1763
	*(*int32)(unsafe.Add(a, uint32(f)+1416)) = gP
	*(*int32)(unsafe.Add(a, uint32(f)+1484)) = aK
	m.StepsLeft = b - 1
	Fn3763(m, l, afX, aK)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(f)+1384)) = aM
	*(*uint8)(unsafe.Add(a, uint32(f)+1376)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(f)+1368)) = hC
	aUm = 43
	*(*uint8)(unsafe.Add(a, uint32(f)+1364)) = uint8(aUm)
	*(*int32)(unsafe.Add(a, uint32(f)+1360)) = l
	*(*uint8)(unsafe.Add(a, uint32(f)+1356)) = uint8(C)
	afY = f + 1344
	rF = afY | gO
	*(*int32)(unsafe.Add(a, uint32(f)+1352)) = rF
	*(*int32)(unsafe.Add(a, uint32(f)+1348)) = rF
	*(*int64)(unsafe.Add(a, uint32(f)+1392)) = aM
	*(*int32)(unsafe.Add(a, uint32(f)+1400)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+1408)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+1404)) = 1764
	*(*int32)(unsafe.Add(a, uint32(f)+1344)) = gP
	*(*int32)(unsafe.Add(a, uint32(f)+1412)) = aK
	m.StepsLeft = b - 1
	Fn3763(m, l, afY, aK)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(f)+1312)) = aM
	*(*uint8)(unsafe.Add(a, uint32(f)+1304)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(f)+1296)) = hC
	aUn = 44
	*(*uint8)(unsafe.Add(a, uint32(f)+1292)) = uint8(aUn)
	*(*int32)(unsafe.Add(a, uint32(f)+1288)) = l
	*(*uint8)(unsafe.Add(a, uint32(f)+1284)) = uint8(C)
	afZ = f + 1272
	rG = afZ | gO
	*(*int32)(unsafe.Add(a, uint32(f)+1280)) = rG
	*(*int32)(unsafe.Add(a, uint32(f)+1276)) = rG
	*(*int64)(unsafe.Add(a, uint32(f)+1320)) = aM
	*(*int32)(unsafe.Add(a, uint32(f)+1328)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+1336)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+1332)) = 1765
	*(*int32)(unsafe.Add(a, uint32(f)+1272)) = gP
	*(*int32)(unsafe.Add(a, uint32(f)+1340)) = aK
	m.StepsLeft = b - 1
	Fn3763(m, l, afZ, aK)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(f)+1240)) = aM
	*(*uint8)(unsafe.Add(a, uint32(f)+1232)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(f)+1224)) = hC
	aUo = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+1220)) = uint8(aUo)
	*(*int32)(unsafe.Add(a, uint32(f)+1216)) = l
	*(*uint8)(unsafe.Add(a, uint32(f)+1212)) = uint8(C)
	af0 = f + 1200
	rH = af0 | gO
	*(*int32)(unsafe.Add(a, uint32(f)+1208)) = rH
	*(*int32)(unsafe.Add(a, uint32(f)+1204)) = rH
	*(*int64)(unsafe.Add(a, uint32(f)+1248)) = aM
	*(*int32)(unsafe.Add(a, uint32(f)+1256)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+1264)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+1260)) = 1766
	*(*int32)(unsafe.Add(a, uint32(f)+1200)) = gP
	*(*int32)(unsafe.Add(a, uint32(f)+1268)) = aK
	m.StepsLeft = b - 1
	Fn3763(m, l, af0, aK)
	a = m.M
	b = m.StepsLeft
	lt = f + 1136
	*(*int32)(unsafe.Add(a, uint32(f)+1124)) = lt
	*(*int64)(unsafe.Add(a, uint32(f)+1128)) = 34359738368
	af1 = *(*int32)(unsafe.Add(a, uint32(l)+3552))
	if af1 == C {
		goto eP
	}
	gQ = af1
EB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af2 = *(*int32)(unsafe.Add(a, uint32(gQ)+1816))
	af3 = gQ + 1816
	if af2 != af3 {
		goto EC
	}
ED:
	Eu = *(*int32)(unsafe.Add(a, uint32(gQ)+192))
	if Eu == 0 {
		goto eP
	}
	aUA = *(*int32)(unsafe.Add(a, uint32(gQ)+196))
	aUB = *(*int32)(unsafe.Add(a, uint32(Eu)+196))
	if aUA == aUB {
		gQ = Eu
		goto EB
	}
eP:
	af9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	aga = l + 6312
	if af9 != aga {
		goto EE
	}
EF:
	aUK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3604)))
	if aUK == 0 {
		goto EG
	}
	goto aB
Ee:
	m.StepsLeft = b - 1
	Fn10874(m, lq, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	m.G0 = lp + 16
	goto Ew
Ea:
	gN = 127
	goto bO
Eb:
	aT0 = *(*int32)(unsafe.Add(a, uint32(h)+2240))
	aT1 = int32(*(*uint8)(unsafe.Add(a, uint32(aT0+afM-1))))
	afN = aT1
	goto Ec
Ef:
	m.StepsLeft = b - 1
	Fn10874(m, lr, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
EA:
	m.StepsLeft = b - 1
	Fn10874(m, gN, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	m.StepsLeft = b - 1
	Fn10874(m, afU, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ex:
	m.StepsLeft = b - 1
	aUa = Fn914(m, 25349928, dp)
	a = m.M
	b = m.StepsLeft
	bdZ = int64(*(*int32)(unsafe.Add(a, uint32(dp)+8)))
	bd0 = *(*int64)(unsafe.Add(a, uint32(dp)))
	aUb = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	rB = aUb
	ut = bdZ + bd0*1000000000
	goto bP
Ey:
	rB = ls
	ut = Ko
	goto bP
Ez:
	rB = ls
	ut = Ko
	goto bP
EC:
	rI = af2
EH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aUp = int32(*(*uint8)(unsafe.Add(a, uint32(rI)+8)))
	lu = rI - 4
	aUq = *(*int32)(unsafe.Add(a, uint32(lu)))
	aUr = *(*int32)(unsafe.Add(a, uint32(aUq)+12))
	m.StepsLeft = b - 1
	aUs = m.T0[aUr].(func(*base.Module, int32) int32)(m, lu)
	a = m.M
	b = m.StepsLeft
	if aUs != 0 {
		goto eQ
	}
	aUt = *(*int32)(unsafe.Add(a, uint32(lu)))
	aUu = *(*int32)(unsafe.Add(a, uint32(aUt)+16))
	m.StepsLeft = b - 1
	aUv = m.T0[aUu].(func(*base.Module, int32, int32) int32)(m, lu, Ek)
	a = m.M
	b = m.StepsLeft
	if aUv != 0 {
		goto eQ
	}
	af4 = *(*int32)(unsafe.Add(a, uint32(f)+1128))
	aUw = *(*int32)(unsafe.Add(a, uint32(f)+1132))
	if af4 == aUw {
		goto EI
	}
	af5 = af4
EJ:
	Et = af5 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+1128)) = Et
	if Et == 0 {
		goto u
	}
	aUz = *(*int32)(unsafe.Add(a, uint32(f)+1124))
	af6 = aUz + Et<<3
	*(*int32)(unsafe.Add(a, uint32(af6-4))) = gQ
	if aUp != 0 {
		goto EK
	}
	af7 = lu
EL:
	*(*int32)(unsafe.Add(a, uint32(af6-8))) = af7
eQ:
	af8 = *(*int32)(unsafe.Add(a, uint32(rI)))
	if af8 != af3 {
		rI = af8
		goto EH
	}
	goto ED
EI:
	m.StepsLeft = b - 1
	aUx = Fn11094(m, f+1124, 3, 7, 4, 16, 128, 134217727)
	a = m.M
	b = m.StepsLeft
	if aUx == 0 {
		goto eM
	}
	aUy = *(*int32)(unsafe.Add(a, uint32(f)+1128))
	af5 = aUy
	goto EJ
EK:
	af7 = 0
	goto EL
EE:
	rJ = af9
EM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aUC = int32(*(*uint8)(unsafe.Add(a, uint32(rJ)+8)))
	Ev = rJ - 4
	aUD = *(*int32)(unsafe.Add(a, uint32(Ev)))
	aUE = *(*int32)(unsafe.Add(a, uint32(aUD)+12))
	m.StepsLeft = b - 1
	aUF = m.T0[aUE].(func(*base.Module, int32) int32)(m, Ev)
	a = m.M
	b = m.StepsLeft
	if aUF == 0 {
		goto EN
	}
EO:
	agg = *(*int32)(unsafe.Add(a, uint32(rJ)))
	if agg != aga {
		rJ = agg
		goto EM
	}
	goto EF
EN:
	agb = *(*int32)(unsafe.Add(a, uint32(f)+1128))
	aUG = *(*int32)(unsafe.Add(a, uint32(f)+1132))
	if agb == aUG {
		goto EP
	}
	agc = agb
EQ:
	Ew = agc + 1
	*(*int32)(unsafe.Add(a, uint32(f)+1128)) = Ew
	if Ew == 0 {
		goto u
	}
	aUJ = *(*int32)(unsafe.Add(a, uint32(f)+1124))
	agd = aUJ + Ew<<3
	age = 0
	*(*int32)(unsafe.Add(a, uint32(agd-4))) = age
	if aUC != 0 {
		goto ER
	}
	agf = Ev
ES:
	*(*int32)(unsafe.Add(a, uint32(agd-8))) = agf
	goto EO
EP:
	m.StepsLeft = b - 1
	aUH = Fn11094(m, f+1124, 3, 7, 4, 16, 128, 134217727)
	a = m.M
	b = m.StepsLeft
	if aUH == 0 {
		goto eM
	}
	aUI = *(*int32)(unsafe.Add(a, uint32(f)+1128))
	agc = aUI
	goto EQ
ER:
	agf = age
	goto ES
EG:
	agh = *(*int32)(unsafe.Add(a, uint32(l)+3552))
	*(*int32)(unsafe.Add(a, uint32(l)+3596)) = agh
	agi = agh
ET:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	agj = *(*int32)(unsafe.Add(a, uint32(agi)+1816))
	agk = agj - 4
	agl = int32(*(*uint8)(unsafe.Add(a, uint32(agj)+8)))
	if agl != 0 {
		goto EU
	}
	agm = agk
EV:
	*(*int32)(unsafe.Add(a, uint32(l)+3600)) = agm
	if agl != 0 {
		goto eR
	}
	Ex = agk
EW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aUL = *(*int32)(unsafe.Add(a, uint32(Ex)))
	aUM = *(*int32)(unsafe.Add(a, uint32(aUL)+20))
	m.StepsLeft = b - 1
	aUN = m.T0[aUM].(func(*base.Module, int32) int32)(m, Ex)
	a = m.M
	b = m.StepsLeft
	agn = *(*int32)(unsafe.Add(a, uint32(l)+3600))
	if aUN != 0 {
		goto EX
	}
	ago = *(*int32)(unsafe.Add(a, uint32(agn)+4))
	agp = ago - 4
	agq = int32(*(*uint8)(unsafe.Add(a, uint32(ago)+8)))
	if agq != 0 {
		goto EY
	}
	agr = agp
EZ:
	*(*int32)(unsafe.Add(a, uint32(l)+3600)) = agr
	if agq == 0 {
		Ex = agp
		goto EW
	}
eR:
	ags = *(*int32)(unsafe.Add(a, uint32(l)+3596))
	rK = *(*int32)(unsafe.Add(a, uint32(ags)+192))
	if rK != 0 {
		goto E0
	}
E1:
	*(*int32)(unsafe.Add(a, uint32(l)+3596)) = 0
E2:
	agt = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+3604)) = uint8(agt)
	rL = agt
	goto bK
EU:
	agm = 0
	goto EV
E3:
	*(*int32)(unsafe.Add(a, uint32(l)+3596)) = rK
	agi = rK
	goto ET
EX:
	if agn != 0 {
		goto E2
	}
	goto eR
EY:
	agr = 0
	goto EZ
E0:
	aUO = *(*int32)(unsafe.Add(a, uint32(rK)+196))
	aUP = *(*int32)(unsafe.Add(a, uint32(ags)+196))
	if aUO == aUP {
		goto E3
	}
	goto E1
bQ:
	aij = *(*int32)(unsafe.Add(a, uint32(k)+2388))
	if aij != 0 {
		goto E4
	}
	aik = 127
E5:
	hd = aik & 255
	aXf = m.G0
	l3 = aXf - 16
	m.G0 = l3
	m.StepsLeft = b - 1
	aXg = Fn914(m, 25349928, l3)
	a = m.M
	b = m.StepsLeft
	if uint32(hd) < 127 {
		goto E6
	}
	m.StepsLeft = b - 1
	Fn10874(m, hd, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D5:
	aXb = m.G0
	rX = aXb - 16
	m.G0 = rX
	*(*int32)(unsafe.Add(a, uint32(rX)+4)) = agA
	*(*int32)(unsafe.Add(a, uint32(rX))) = lv
	m.StepsLeft = b - 1
	aXc = Fn10873(m, 8584077, rX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aXc
	base.Wasm_trap_unreachable()
	for {
	}
D2:
	agw = agv
	goto D3
bM:
	EM = EL
	goto D6
bL:
	EI = b7 + 4
E7:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)))
	aUY = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(EI))), base.Ui32(EJ), base.Ui32(EG)))
	if EJ != aUY {
		goto E7
	}
	EK = 0
	if base.B2i32(agE == EK)|base.B2i32(agD == EK) == EK {
		goto E8
	}
E9:
	rO = 0
	if base.B2i32(aUW == rO)&base.B2i32(rO <= EJ) != 0 {
		EL = rO
		goto bM
	}
	aUZ = base.AtomicNotify(m, EI, int32(0), int32(1))
	EL = rO
	goto bM
eL:
	if agD != 0 {
		goto Fa
	}
Fb:
	agI = agG << 1 & (rM << 29) >> 31 & 2147483647
	agJ = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	EF = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	*(*int32)(unsafe.Add(a, uint32(agJ))) = EF
	if EF == agF+124 {
		EG = agI
		EH = rN
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(EF-4))) = agJ
	EG = agI
	EH = rN
	goto bL
Fa:
	*(*int32)(unsafe.Add(a, uint32(rN)+80)) = b7 + 16
	goto Fb
E8:
	*(*int32)(unsafe.Add(a, uint32(EH)+80)) = 0
	goto E9
D7:
	aU0 = *(*int32)(unsafe.Add(a, uint32(f)+1636))
	if aU0 != 0 {
		goto Fc
	}
Fd:
	EO = 0
	*(*int32)(unsafe.Add(a, uint32(f)+1636)) = EO
	*(*int64)(unsafe.Add(a, uint32(f)+1664)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+1660)) = -1
	*(*uint8)(unsafe.Add(a, uint32(f)+1672)) = uint8(EO)
	aU6 = 259
	*(*uint16)(unsafe.Add(a, uint32(f)+1677)) = uint16(aU6)
	aU7 = 4
	*(*uint8)(unsafe.Add(a, uint32(f)+1676)) = uint8(aU7)
	*(*int32)(unsafe.Add(a, uint32(f)+1652)) = 25400140
	aU8 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(f)+1656)) = aU8
	EP = *(*int32)(unsafe.Add(a, uint32(l)+2388))
	if EP == EO {
		goto bR
	}
	aU9 = *(*int32)(unsafe.Add(a, uint32(l)+2384))
	aVa = int32(*(*uint8)(unsafe.Add(a, uint32(aU9+EP-1))))
	if aVa != 0 {
		goto bR
	}
	agN = EP
Fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aVb = *(*int32)(unsafe.Add(a, uint32(l)+2400))
	aVc = *(*int32)(unsafe.Add(a, uint32(l)+2404))
	aVd = *(*int32)(unsafe.Add(a, uint32(l)+2384))
	agO = 1
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aVd+agN-agO))))
	*(*uint8)(unsafe.Add(a, uint32(aVb+aVc))) = uint8(eN)
	aVe = *(*int32)(unsafe.Add(a, uint32(l)+2404))
	*(*int32)(unsafe.Add(a, uint32(l)+2404)) = aVe + agO
	aVf = m.G0
	lx = aVf - 16
	m.G0 = lx
	m.StepsLeft = b - 1
	aVg = Fn914(m, 25349928, lx)
	a = m.M
	b = m.StepsLeft
	if uint32(eN) < 127 {
		goto Ff
	}
	m.StepsLeft = b - 1
	Fn10874(m, eN, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Fc:
	agK = 0
	EN = agK
	agL = agK
Fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU1 = *(*int32)(unsafe.Add(a, uint32(f)+1632))
	aU2 = *(*int32)(unsafe.Add(a, uint32(aU1+EN)))
	aU3 = *(*int32)(unsafe.Add(a, _consts[38]))
	aU4 = *(*int32)(unsafe.Add(a, uint32(aU3)+324))
	m.StepsLeft = b - 1
	m.T0[aU4].(func(*base.Module, int32))(m, aU2)
	a = m.M
	b = m.StepsLeft
	agM = agL + 1
	aU5 = *(*int32)(unsafe.Add(a, uint32(f)+1636))
	if uint32(agM) < uint32(aU5) {
		EN = EN + 4
		agL = agM
		goto Fg
	}
	goto Fd
bR:
	aVn = m.G0
	ly = aVn - 16
	m.G0 = ly
	switch int32(-19) {
	case 0:
		goto Fh
	case 1:
		gR = 128
		goto bS
	default:
	}
	agY = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if agY != 0 {
		goto Fi
	}
	agZ = 127
Fj:
	aVq = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	lz = aVq
Fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(lz) {
		goto Fl
	}
	ag0 = lz << 4
	aVr = int32(*(*uint8)(unsafe.Add(a, uint32(ag0)+uint32(_consts[13]))))
	if aVr == agZ {
		gR = lz
		goto bS
	}
	ag1 = int32(*(*uint8)(unsafe.Add(a, uint32(ag0)+uint32(_consts[14]))))
	if ag1 != 127 {
		lz = ag1
		goto Fk
	}
	m.StepsLeft = b - 1
	aVs = Fn3719(m, 47)
	a = m.M
	b = m.StepsLeft
	ag2 = 66
	ag3 = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if ag3 == 0 {
		EQ = ag2
		goto eS
	}
	aVt = *(*int32)(unsafe.Add(a, uint32(h)+2240))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(aVt+ag3-1))))
	if base.B2i32(lA == 0)|base.B2i32(lA == 127) != 0 {
		EQ = ag2
		goto eS
	}
	if 127 <= uint32(lA) {
		goto Fm
	}
	aVu = int32(*(*uint8)(unsafe.Add(a, uint32(lA<<4)+uint32(_consts[15]))))
	EQ = aVu
eS:
	m.StepsLeft = b - 1
	aVv = Fn3719(m, EQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ly)+4)) = aVv
	*(*int32)(unsafe.Add(a, uint32(ly))) = aVs
	m.StepsLeft = b - 1
	aVw = Fn10873(m, 8451942, ly)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aVw
	base.Wasm_trap_unreachable()
	for {
	}
Fn:
	aVj = *(*int32)(unsafe.Add(a, uint32(l)+2400))
	aVk = *(*int32)(unsafe.Add(a, uint32(l)+2404))
	aVl = 128
	*(*uint8)(unsafe.Add(a, uint32(aVj+aVk))) = uint8(aVl)
	aVm = *(*int32)(unsafe.Add(a, uint32(l)+2404))
	*(*int32)(unsafe.Add(a, uint32(l)+2404)) = aVm + 1
	goto bR
Fo:
	agX = *(*int32)(unsafe.Add(a, uint32(l)+2388))
	if agX != 0 {
		agN = agX
		goto Fe
	}
	goto Fn
Fp:
	agW = 0
	m.StepsLeft = b - 1
	Fn10874(m, agW, agW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Fq:
	agV = 0
	m.StepsLeft = b - 1
	Fn10874(m, agV, agV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ff:
	bd4 = int64(*(*int32)(unsafe.Add(a, uint32(lx)+8)))
	bd5 = *(*int64)(unsafe.Add(a, uint32(lx)))
	atW = bd4 + bd5*1000000000
	agP = h - -64 + eN<<3
	Kp = *(*int64)(unsafe.Add(a, uint32(agP)))
	if uint64(atW) < uint64(Kp) {
		goto Fr
	}
	uu = atW
Fs:
	if eN != 0 {
		goto Ft
	}
	*(*int64)(unsafe.Add(a, uint32(h)+1088)) = uu
	agR = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if agR == 0 {
		goto Fp
	}
	*(*int32)(unsafe.Add(a, uint32(h)+2244)) = agR - 1
	bd6 = *(*int64)(unsafe.Add(a, uint32(h)+64))
	Kq = bd6
Fu:
	atX = 9223372036854775807
	uv = uu - Kq
	if uint64(atX) <= uint64(uv) {
		goto Fv
	}
	atY = uv
Fw:
	if 0 < uv {
		goto Fx
	}
	atZ = uv
Fy:
	if uint64(Kq) < uint64(uu) {
		goto Fz
	}
	Kr = atZ
FA:
	agS = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if agS != 0 {
		goto FB
	}
FC:
	*(*int64)(unsafe.Add(a, uint32(agP))) = 0
	agU = h + eN<<3
	bd8 = *(*int64)(unsafe.Add(a, uint32(agU)+1104))
	*(*int64)(unsafe.Add(a, uint32(agU)+1104)) = bd8 + Kr
	m.G0 = lx + 16
	goto Fo
Fr:
	aVh = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2308)) = uint8(aVh)
	uu = Kp
	goto Fs
Ft:
	agQ = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if agQ == 0 {
		goto Fq
	}
	*(*int32)(unsafe.Add(a, uint32(h)+2244)) = agQ - 1
	Kq = Kp
	goto Fu
Fv:
	atY = atX
	goto Fw
Fx:
	atZ = int64(-9223372036854775807 - 1)
	goto Fy
Fz:
	Kr = atY
	goto FA
FB:
	aVi = *(*int32)(unsafe.Add(a, uint32(h)+48))
	agT = aVi + agS*2176 + eN<<3 - 2072
	bd7 = *(*int64)(unsafe.Add(a, uint32(agT)))
	*(*int64)(unsafe.Add(a, uint32(agT))) = bd7 + Kr
	goto FC
FD:
	aVx = m.G0
	dq = aVx - 16
	m.G0 = dq
	ag4 = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if ag4 == 0 {
		goto FE
	}
	aVA = *(*int32)(unsafe.Add(a, uint32(h)+2240))
	aVB = int32(*(*uint8)(unsafe.Add(a, uint32(aVA+ag4-1))))
	m.StepsLeft = b - 1
	aVC = Fn914(m, 25349928, dq)
	a = m.M
	b = m.StepsLeft
	beb = int64(*(*int32)(unsafe.Add(a, uint32(dq)+8)))
	bec = *(*int64)(unsafe.Add(a, uint32(dq)))
	Ks = beb + bec*1000000000
	ag5 = 127
	lB = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if aVB == ag5 {
		goto FF
	}
	if lB == 0 {
		ag6 = ag5
		goto eT
	}
	aVD = *(*int32)(unsafe.Add(a, uint32(h)+2240))
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(aVD+lB-1))))
	if 127 <= uint32(ER) {
		ag6 = ER
		goto eT
	}
	at0 = *(*int64)(unsafe.Add(a, uint32(h - -64 + ER<<3)))
	if uint64(at0) <= uint64(Ks) {
		goto FG
	}
	aVE = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2308)) = uint8(aVE)
	rP = lB
	uw = at0
bT:
	aVF = *(*int32)(unsafe.Add(a, uint32(h)+2240))
	*(*uint8)(unsafe.Add(a, uint32(aVF+rP))) = uint8(gR)
	aVG = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	*(*int32)(unsafe.Add(a, uint32(h)+2244)) = aVG + 1
	if 127 <= uint32(gR) {
		goto FH
	}
	*(*int64)(unsafe.Add(a, uint32(h+gR<<3)+64)) = uw
	m.G0 = dq + 16
	ag7 = *(*int32)(unsafe.Add(a, uint32(l)))
	ag8 = *(*int32)(unsafe.Add(a, uint32(ag7)+776))
	if ag8 == 0 {
		goto eU
	}
	ag9 = *(*int32)(unsafe.Add(a, uint32(ag8)+436))
	if ag9 == 0 {
		goto eU
	}
	m.StepsLeft = b - 1
	Fn4992(m, ag9, ag7, f+1652)
	a = m.M
	b = m.StepsLeft
eU:
	aha = *(*int32)(unsafe.Add(a, uint32(l)+2388))
	if aha != 0 {
		goto FI
	}
	ahb = 127
FJ:
	gS = ahb & 255
	aVJ = m.G0
	lC = aVJ - 16
	m.G0 = lC
	m.StepsLeft = b - 1
	aVK = Fn914(m, 25349928, lC)
	a = m.M
	b = m.StepsLeft
	if uint32(gS) < 127 {
		goto FK
	}
	m.StepsLeft = b - 1
	Fn10874(m, gS, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Fl:
	m.StepsLeft = b - 1
	Fn10874(m, lz, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	m.G0 = ly + 16
	goto FD
Fh:
	gR = 127
	goto bS
Fi:
	aVo = *(*int32)(unsafe.Add(a, uint32(h)+2240))
	aVp = int32(*(*uint8)(unsafe.Add(a, uint32(aVo+agY-1))))
	agZ = aVp
	goto Fj
Fm:
	m.StepsLeft = b - 1
	Fn10874(m, lA, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
FH:
	m.StepsLeft = b - 1
	Fn10874(m, gR, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eT:
	m.StepsLeft = b - 1
	Fn10874(m, ag6, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
FE:
	m.StepsLeft = b - 1
	aVy = Fn914(m, 25349928, dq)
	a = m.M
	b = m.StepsLeft
	bd9 = int64(*(*int32)(unsafe.Add(a, uint32(dq)+8)))
	bea = *(*int64)(unsafe.Add(a, uint32(dq)))
	aVz = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	rP = aVz
	uw = bd9 + bea*1000000000
	goto bT
FF:
	rP = lB
	uw = Ks
	goto bT
FG:
	rP = lB
	uw = Ks
	goto bT
FI:
	aVH = *(*int32)(unsafe.Add(a, uint32(l)+2384))
	aVI = int32(*(*uint8)(unsafe.Add(a, uint32(aVH+aha-1))))
	ahb = aVI
	goto FJ
FL:
	ahk = *(*int32)(unsafe.Add(a, uint32(l)+2388))
	if ahk == 0 {
		goto FM
	}
	EW = ahk
FN:
	aV2 = *(*int32)(unsafe.Add(a, uint32(l)+2384))
	aV3 = int32(*(*uint8)(unsafe.Add(a, uint32(aV2+EW-1))))
	if aV3 != 0 {
		goto N
	}
	ahs = EW
FO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV4 = *(*int32)(unsafe.Add(a, uint32(l)+2400))
	aV5 = *(*int32)(unsafe.Add(a, uint32(l)+2404))
	aV6 = *(*int32)(unsafe.Add(a, uint32(l)+2384))
	aht = 1
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aV6+ahs-aht))))
	*(*uint8)(unsafe.Add(a, uint32(aV4+aV5))) = uint8(eO)
	aV7 = *(*int32)(unsafe.Add(a, uint32(l)+2404))
	*(*int32)(unsafe.Add(a, uint32(l)+2404)) = aV7 + aht
	aV8 = m.G0
	lE = aV8 - 16
	m.G0 = lE
	m.StepsLeft = b - 1
	aV9 = Fn914(m, 25349928, lE)
	a = m.M
	b = m.StepsLeft
	if uint32(eO) < 127 {
		goto FP
	}
	m.StepsLeft = b - 1
	Fn10874(m, eO, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
FQ:
	ahj = 0
	m.StepsLeft = b - 1
	Fn10874(m, ahj, ahj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
FR:
	ahi = 0
	m.StepsLeft = b - 1
	Fn10874(m, ahi, ahi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
FK:
	bed = int64(*(*int32)(unsafe.Add(a, uint32(lC)+8)))
	bee = *(*int64)(unsafe.Add(a, uint32(lC)))
	at1 = bed + bee*1000000000
	ahc = h - -64 + gS<<3
	Kt = *(*int64)(unsafe.Add(a, uint32(ahc)))
	if uint64(at1) < uint64(Kt) {
		goto FS
	}
	ux = at1
FT:
	if gS != 0 {
		goto FU
	}
	*(*int64)(unsafe.Add(a, uint32(h)+1088)) = ux
	ahe = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if ahe == 0 {
		goto FQ
	}
	*(*int32)(unsafe.Add(a, uint32(h)+2244)) = ahe - 1
	bef = *(*int64)(unsafe.Add(a, uint32(h)+64))
	Ku = bef
FV:
	at2 = 9223372036854775807
	uy = ux - Ku
	if uint64(at2) <= uint64(uy) {
		goto FW
	}
	at3 = uy
FX:
	if 0 < uy {
		goto FY
	}
	at4 = uy
FZ:
	if uint64(Ku) < uint64(ux) {
		goto F0
	}
	Kv = at4
F1:
	ahf = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if ahf != 0 {
		goto F2
	}
F3:
	*(*int64)(unsafe.Add(a, uint32(ahc))) = 0
	ahh = h + gS<<3
	beh = *(*int64)(unsafe.Add(a, uint32(ahh)+1104))
	*(*int64)(unsafe.Add(a, uint32(ahh)+1104)) = beh + Kv
	m.G0 = lC + 16
	goto FL
FS:
	aVL = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2308)) = uint8(aVL)
	ux = Kt
	goto FT
FU:
	ahd = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if ahd == 0 {
		goto FR
	}
	*(*int32)(unsafe.Add(a, uint32(h)+2244)) = ahd - 1
	Ku = Kt
	goto FV
FW:
	at3 = at2
	goto FX
FY:
	at4 = int64(-9223372036854775807 - 1)
	goto FZ
F0:
	Kv = at3
	goto F1
F2:
	aVM = *(*int32)(unsafe.Add(a, uint32(h)+48))
	ahg = aVM + ahf*2176 + gS<<3 - 2072
	beg = *(*int64)(unsafe.Add(a, uint32(ahg)))
	*(*int64)(unsafe.Add(a, uint32(ahg))) = beg + Kv
	goto F3
N:
	aWg = m.G0
	lF = aWg - 16
	m.G0 = lF
	switch int32(-30) {
	case 0:
		goto F4
	case 1:
		gT = 128
		goto bU
	default:
	}
	ahD = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if ahD != 0 {
		goto F5
	}
	ahE = 127
F6:
	aWj = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	lG = aWj
F7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(lG) {
		goto F8
	}
	ahF = lG << 4
	aWk = int32(*(*uint8)(unsafe.Add(a, uint32(ahF)+uint32(_consts[13]))))
	if aWk == ahE {
		gT = lG
		goto bU
	}
	ahG = int32(*(*uint8)(unsafe.Add(a, uint32(ahF)+uint32(_consts[14]))))
	if ahG != 127 {
		lG = ahG
		goto F7
	}
	m.StepsLeft = b - 1
	aWl = Fn3719(m, 36)
	a = m.M
	b = m.StepsLeft
	ahH = 66
	ahI = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if ahI == 0 {
		EX = ahH
		goto eV
	}
	aWm = *(*int32)(unsafe.Add(a, uint32(h)+2240))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(aWm+ahI-1))))
	if base.B2i32(lH == 0)|base.B2i32(lH == 127) != 0 {
		EX = ahH
		goto eV
	}
	if 127 <= uint32(lH) {
		goto F9
	}
	aWn = int32(*(*uint8)(unsafe.Add(a, uint32(lH<<4)+uint32(_consts[15]))))
	EX = aWn
eV:
	m.StepsLeft = b - 1
	aWo = Fn3719(m, EX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(lF)+4)) = aWo
	*(*int32)(unsafe.Add(a, uint32(lF))) = aWl
	m.StepsLeft = b - 1
	aWp = Fn10873(m, 8451942, lF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aWp
	base.Wasm_trap_unreachable()
	for {
	}
FM:
	ahl = *(*int32)(unsafe.Add(a, uint32(l)+2404))
	if ahl == 0 {
		goto N
	}
	aVN = *(*int32)(unsafe.Add(a, uint32(l)+2400))
	aVO = int32(*(*uint8)(unsafe.Add(a, uint32(aVN+ahl-1))))
	if aVO != 128 {
		goto N
	}
	aVP = m.G0
	a2 = aVP - 16
	m.G0 = a2
	ahm = *(*int32)(unsafe.Add(a, uint32(h)+2260))
	if ahm != 0 {
		goto Ga
	}
	ahp = 0
	m.StepsLeft = b - 1
	Fn10874(m, ahp, ahp)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Gb:
	ahr = *(*int32)(unsafe.Add(a, uint32(l)+2388))
	if ahr == 0 {
		goto N
	}
	EW = ahr
	goto FN
eW:
	m.StepsLeft = b - 1
	Fn10874(m, ahq, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ga:
	ES = ahm - 1
	*(*int32)(unsafe.Add(a, uint32(h)+2260)) = ES
	if ES == 0 {
		goto eX
	}
	ET = ES
Gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aVQ = *(*int32)(unsafe.Add(a, uint32(h)+2256))
	EU = int32(*(*uint8)(unsafe.Add(a, uint32(aVQ+ET-1))))
	if uint32((EU-127)&255) < 2 {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(h)+2260)) = ET - 1
	if EU != 0 {
		goto Gd
	}
	at5 = *(*int64)(unsafe.Add(a, uint32(h)+1088))
	m.StepsLeft = b - 1
	aVR = Fn914(m, 25349928, a2)
	a = m.M
	b = m.StepsLeft
	bei = *(*int64)(unsafe.Add(a, uint32(h)+1096))
	at6 = 9223372036854775807
	bej = int64(*(*int32)(unsafe.Add(a, uint32(a2)+8)))
	bek = *(*int64)(unsafe.Add(a, uint32(a2)))
	at7 = bej + bek*1000000000
	uz = at7 - at5
	if uint64(at6) <= uint64(uz) {
		goto Ge
	}
	at8 = uz
Gf:
	if 0 < uz {
		goto Gg
	}
	at9 = uz
Gh:
	if uint64(at5) < uint64(at7) {
		goto Gi
	}
	aua = at9
Gj:
	*(*int64)(unsafe.Add(a, uint32(h)+1096)) = bei + aua
	ahn = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if ahn == 0 {
		goto Gk
	}
	aVU = *(*int32)(unsafe.Add(a, uint32(h)+2240))
	aVV = int32(*(*uint8)(unsafe.Add(a, uint32(aVU+ahn-1))))
	m.StepsLeft = b - 1
	aVW = Fn914(m, 25349928, a2)
	a = m.M
	b = m.StepsLeft
	ben = int64(*(*int32)(unsafe.Add(a, uint32(a2)+8)))
	beo = *(*int64)(unsafe.Add(a, uint32(a2)))
	Kw = ben + beo*1000000000
	lD = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if aVV == 127 {
		goto Gl
	}
	if lD == 0 {
		goto Gm
	}
	aVX = *(*int32)(unsafe.Add(a, uint32(h)+2240))
	EV = int32(*(*uint8)(unsafe.Add(a, uint32(aVX+lD-1))))
	if 127 <= uint32(EV) {
		ahq = EV
		goto eW
	}
	aub = *(*int64)(unsafe.Add(a, uint32(h - -64 + EV<<3)))
	if uint64(aub) <= uint64(Kw) {
		goto Gn
	}
	aVY = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2308)) = uint8(aVY)
	rQ = lD
	uA = aub
bV:
	aVZ = *(*int32)(unsafe.Add(a, uint32(h)+2240))
	aV0 = 0
	*(*uint8)(unsafe.Add(a, uint32(aVZ+rQ))) = uint8(aV0)
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = uA
	aV1 = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	*(*int32)(unsafe.Add(a, uint32(h)+2244)) = aV1 + 1
Go:
	aho = *(*int32)(unsafe.Add(a, uint32(h)+2260))
	if aho != 0 {
		ET = aho
		goto Gc
	}
eX:
	m.G0 = a2 + 16
	goto Gb
Gd:
	m.StepsLeft = b - 1
	Fn3730(m, h, EU)
	a = m.M
	b = m.StepsLeft
	goto Go
Ge:
	at8 = at6
	goto Gf
Gg:
	at9 = int64(-9223372036854775807 - 1)
	goto Gh
Gi:
	aua = at8
	goto Gj
Gk:
	m.StepsLeft = b - 1
	aVS = Fn914(m, 25349928, a2)
	a = m.M
	b = m.StepsLeft
	bel = int64(*(*int32)(unsafe.Add(a, uint32(a2)+8)))
	bem = *(*int64)(unsafe.Add(a, uint32(a2)))
	aVT = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	rQ = aVT
	uA = bel + bem*1000000000
	goto bV
Gl:
	rQ = lD
	uA = Kw
	goto bV
Gm:
	ahq = 127
	goto eW
Gn:
	rQ = lD
	uA = Kw
	goto bV
Gp:
	aWc = *(*int32)(unsafe.Add(a, uint32(l)+2400))
	aWd = *(*int32)(unsafe.Add(a, uint32(l)+2404))
	aWe = 128
	*(*uint8)(unsafe.Add(a, uint32(aWc+aWd))) = uint8(aWe)
	aWf = *(*int32)(unsafe.Add(a, uint32(l)+2404))
	*(*int32)(unsafe.Add(a, uint32(l)+2404)) = aWf + 1
	goto N
Gq:
	ahC = *(*int32)(unsafe.Add(a, uint32(l)+2388))
	if ahC != 0 {
		ahs = ahC
		goto FO
	}
	goto Gp
Gr:
	ahB = 0
	m.StepsLeft = b - 1
	Fn10874(m, ahB, ahB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Gs:
	ahA = 0
	m.StepsLeft = b - 1
	Fn10874(m, ahA, ahA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
FP:
	bep = int64(*(*int32)(unsafe.Add(a, uint32(lE)+8)))
	beq = *(*int64)(unsafe.Add(a, uint32(lE)))
	auc = bep + beq*1000000000
	ahu = h - -64 + eO<<3
	Kx = *(*int64)(unsafe.Add(a, uint32(ahu)))
	if uint64(auc) < uint64(Kx) {
		goto Gt
	}
	uB = auc
Gu:
	if eO != 0 {
		goto Gv
	}
	*(*int64)(unsafe.Add(a, uint32(h)+1088)) = uB
	ahw = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if ahw == 0 {
		goto Gr
	}
	*(*int32)(unsafe.Add(a, uint32(h)+2244)) = ahw - 1
	ber = *(*int64)(unsafe.Add(a, uint32(h)+64))
	Ky = ber
Gw:
	aud = 9223372036854775807
	uC = uB - Ky
	if uint64(aud) <= uint64(uC) {
		goto Gx
	}
	aue = uC
Gy:
	if 0 < uC {
		goto Gz
	}
	auf = uC
GA:
	if uint64(Ky) < uint64(uB) {
		goto GB
	}
	Kz = auf
GC:
	ahx = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if ahx != 0 {
		goto GD
	}
GE:
	*(*int64)(unsafe.Add(a, uint32(ahu))) = 0
	ahz = h + eO<<3
	bet = *(*int64)(unsafe.Add(a, uint32(ahz)+1104))
	*(*int64)(unsafe.Add(a, uint32(ahz)+1104)) = bet + Kz
	m.G0 = lE + 16
	goto Gq
Gt:
	aWa = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2308)) = uint8(aWa)
	uB = Kx
	goto Gu
Gv:
	ahv = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if ahv == 0 {
		goto Gs
	}
	*(*int32)(unsafe.Add(a, uint32(h)+2244)) = ahv - 1
	Ky = Kx
	goto Gw
Gx:
	aue = aud
	goto Gy
Gz:
	auf = int64(-9223372036854775807 - 1)
	goto GA
GB:
	Kz = aue
	goto GC
GD:
	aWb = *(*int32)(unsafe.Add(a, uint32(h)+48))
	ahy = aWb + ahx*2176 + eO<<3 - 2072
	bes = *(*int64)(unsafe.Add(a, uint32(ahy)))
	*(*int64)(unsafe.Add(a, uint32(ahy))) = bes + Kz
	goto GE
GF:
	aWq = m.G0
	dr = aWq - 16
	m.G0 = dr
	ahJ = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if ahJ == 0 {
		goto GG
	}
	aWt = *(*int32)(unsafe.Add(a, uint32(h)+2240))
	aWu = int32(*(*uint8)(unsafe.Add(a, uint32(aWt+ahJ-1))))
	m.StepsLeft = b - 1
	aWv = Fn914(m, 25349928, dr)
	a = m.M
	b = m.StepsLeft
	bew = int64(*(*int32)(unsafe.Add(a, uint32(dr)+8)))
	bex = *(*int64)(unsafe.Add(a, uint32(dr)))
	KA = bew + bex*1000000000
	ahK = 127
	lI = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	if aWu == ahK {
		goto GH
	}
	if lI == 0 {
		ahL = ahK
		goto eY
	}
	aWw = *(*int32)(unsafe.Add(a, uint32(h)+2240))
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(aWw+lI-1))))
	if 127 <= uint32(EY) {
		ahL = EY
		goto eY
	}
	aug = *(*int64)(unsafe.Add(a, uint32(h - -64 + EY<<3)))
	if uint64(aug) <= uint64(KA) {
		goto GI
	}
	aWx = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2308)) = uint8(aWx)
	rR = lI
	uD = aug
bW:
	aWy = *(*int32)(unsafe.Add(a, uint32(h)+2240))
	*(*uint8)(unsafe.Add(a, uint32(aWy+rR))) = uint8(gT)
	aWz = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	*(*int32)(unsafe.Add(a, uint32(h)+2244)) = aWz + 1
	if 127 <= uint32(gT) {
		goto GJ
	}
	*(*int64)(unsafe.Add(a, uint32(h+gT<<3)+64)) = uD
	m.G0 = dr + 16
	ahM = *(*int32)(unsafe.Add(a, uint32(l)+3552))
	if ahM == 0 {
		k = l
		E4 = rL
		e = f
		E5 = rC
		E6 = rE
		E7 = lt
		E8 = rF
		d = h
		E9 = rD
		Fa = rG
		Fb = rH
		Fc = Ep
		eR = rw
		Fd = rx
		eS = ry
		eT = rz
		KB = ul
		KC = um
		goto bQ
	}
	lJ = l
	lK = rL
	gU = ahM
	lL = f
	lM = rC
	lN = rE
	lO = lt
	lP = rF
	lQ = h
	lR = rD
	lS = rG
	lT = rH
	lU = Ep
	lV = rw
	lW = rx
	lX = ry
	lY = rz
	nm = ul
	nn = um
GK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ahN = *(*int32)(unsafe.Add(a, uint32(gU)+2308))
	if ahN == 0 {
		gX = lJ
		gY = lK
		lZ = gU
		gZ = lL
		g0 = lM
		g1 = lN
		g2 = lO
		g3 = lP
		g4 = lQ
		g5 = lR
		g6 = lS
		g7 = lT
		g8 = lU
		g9 = lV
		ha = lW
		hb = lX
		hc = lY
		hD = nm
		hE = nn
		goto bX
	}
	EZ = *(*int32)(unsafe.Add(a, uint32(ahN+104)))
	if EZ == 0 {
		gX = lJ
		gY = lK
		lZ = gU
		gZ = lL
		g0 = lM
		g1 = lN
		g2 = lO
		g3 = lP
		g4 = lQ
		g5 = lR
		g6 = lS
		g7 = lT
		g8 = lU
		g9 = lV
		ha = lW
		hb = lX
		hc = lY
		hD = nm
		hE = nn
		goto bX
	}
	aWA = int32(*(*uint8)(unsafe.Add(a, uint32(EZ)+8)))
	if aWA&1 != 0 {
		gX = lJ
		gY = lK
		lZ = gU
		gZ = lL
		g0 = lM
		g1 = lN
		g2 = lO
		g3 = lP
		g4 = lQ
		g5 = lR
		g6 = lS
		g7 = lT
		g8 = lU
		g9 = lV
		ha = lW
		hb = lX
		hc = lY
		hD = nm
		hE = nn
		goto bX
	}
	aWB = lJ
	ds = EZ
	aWC = lK
	aWD = gU
	ahO = lL
	aWE = lM
	aWF = lN
	aWG = lO
	aWH = lP
	aWI = lQ
	aWJ = lR
	aWK = lS
	aWL = lT
	aWM = lU
	aWN = lV
	aWO = lW
	aWP = lX
	aWQ = lY
	bey = nm
	bez = nn
GL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ahP = *(*int32)(unsafe.Add(a, uint32(ds)))
	aWR = int32(*(*uint8)(unsafe.Add(a, uint32(ahP)+8)))
	E0 = *(*int32)(unsafe.Add(a, uint32(ds)+16))
	ahQ = E0 & -1048576
	aWS = *(*int32)(unsafe.Add(a, uint32(ahQ)+32))
	aWT = *(*int32)(unsafe.Add(a, uint32(aWS)+12))
	if aWT != 4 {
		goto eZ
	}
	ahR = ahQ - -64
	aWU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ahR+int32(uint32(E0)>>6)&16380-256)))))
	ahS = int32(uint32(E0) >> 3)
	if int32(uint32(aWU)>>(uint(ahS)%32))&1 != 0 {
		goto eZ
	}
	ahT = 1
	ahU = ahS&131071 + ahT
	aWV = 0
	aWW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ahR+int32(uint32(ahU)>>3)&32764-256)))))
	if int32(uint32(aWW)>>(uint(ahU)%32))&ahT == aWV {
		goto e0
	}
eZ:
	ahV = ahO + 1652
	ahW = *(*int32)(unsafe.Add(a, uint32(ds)+132))
	if ahW&-4 != 108 {
		goto GM
	}
GN:
	E1 = *(*int32)(unsafe.Add(a, uint32(ds)+40))
	if E1 != 0 {
		goto GO
	}
e0:
	if aWR&1 == 0 {
		ds = ahP
		goto GL
	}
	gX = aWB
	gY = aWC
	lZ = aWD
	gZ = ahO
	g0 = aWE
	g1 = aWF
	g2 = aWG
	g3 = aWH
	g4 = aWI
	g5 = aWJ
	g6 = aWK
	g7 = aWL
	g8 = aWM
	g9 = aWN
	ha = aWO
	hb = aWP
	hc = aWQ
	hD = bey
	hE = bez
bX:
	E3 = *(*int32)(unsafe.Add(a, uint32(lZ)+192))
	if E3 == 0 {
		k = gX
		E4 = gY
		e = gZ
		E5 = g0
		E6 = g1
		E7 = g2
		E8 = g3
		d = g4
		E9 = g5
		Fa = g6
		Fb = g7
		Fc = g8
		eR = g9
		Fd = ha
		eS = hb
		eT = hc
		KB = hD
		KC = hE
		goto bQ
	}
	aW9 = *(*int32)(unsafe.Add(a, uint32(lZ)+196))
	aXa = *(*int32)(unsafe.Add(a, uint32(E3)+196))
	if aW9 == aXa {
		lJ = gX
		lK = gY
		gU = E3
		lL = gZ
		lM = g0
		lN = g1
		lO = g2
		lP = g3
		lQ = g4
		lR = g5
		lS = g6
		lT = g7
		lU = g8
		lV = g9
		lW = ha
		lX = hb
		lY = hc
		nm = hD
		nn = hE
		goto GK
	}
	k = gX
	E4 = gY
	e = gZ
	E5 = g0
	E6 = g1
	E7 = g2
	E8 = g3
	d = g4
	E9 = g5
	Fa = g6
	Fb = g7
	Fc = g8
	eR = g9
	Fd = ha
	eS = hb
	eT = hc
	KB = hD
	KC = hE
	goto bQ
F8:
	m.StepsLeft = b - 1
	Fn10874(m, lG, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	m.G0 = lF + 16
	goto GF
F4:
	gT = 127
	goto bU
F5:
	aWh = *(*int32)(unsafe.Add(a, uint32(h)+2240))
	aWi = int32(*(*uint8)(unsafe.Add(a, uint32(aWh+ahD-1))))
	ahE = aWi
	goto F6
F9:
	m.StepsLeft = b - 1
	Fn10874(m, lH, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
GJ:
	m.StepsLeft = b - 1
	Fn10874(m, gT, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eY:
	m.StepsLeft = b - 1
	Fn10874(m, ahL, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
GG:
	m.StepsLeft = b - 1
	aWr = Fn914(m, 25349928, dr)
	a = m.M
	b = m.StepsLeft
	beu = int64(*(*int32)(unsafe.Add(a, uint32(dr)+8)))
	bev = *(*int64)(unsafe.Add(a, uint32(dr)))
	aWs = *(*int32)(unsafe.Add(a, uint32(h)+2244))
	rR = aWs
	uD = beu + bev*1000000000
	goto bW
GH:
	rR = lI
	uD = KA
	goto bW
GI:
	rR = lI
	uD = KA
	goto bW
GM:
	ahX = ahW
	rS = 0
GP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ahY = ds + 156 + rS<<2
	ahZ = *(*int32)(unsafe.Add(a, uint32(ahY)))
	eP = ahX + (ds + 48) + rS*20
	if ahZ != eP {
		goto GQ
	}
GR:
	aW1 = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+17)))
	if aW1 != 0 {
		goto e1
	}
	ah3 = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+16)))
	if ah3&64 == 0 {
		goto e1
	}
	aW2 = ah3 & 191
	*(*uint8)(unsafe.Add(a, uint32(eP)+16)) = uint8(aW2)
e1:
	ah4 = rS + 1
	ah5 = *(*int32)(unsafe.Add(a, uint32(ds)+132))
	if uint32(ah4) < uint32(int32(uint32(ah5-108)>>2)) {
		ahX = ah5
		rS = ah4
		goto GP
	}
	goto GN
GQ:
	gV = ahZ
	rT = 0
GS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aWX = *(*int32)(unsafe.Add(a, uint32(gV)+16))
	m.StepsLeft = b - 1
	aWY = Fn4908(m, ahV, gV, aWX)
	a = m.M
	b = m.StepsLeft
	if aWY != 0 {
		goto GT
	}
	ah0 = *(*int32)(unsafe.Add(a, uint32(gV)+12))
	if rT != 0 {
		goto GU
	}
	*(*int32)(unsafe.Add(a, uint32(ahY))) = ah0
GV:
	aWZ = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+17)))
	aW0 = aWZ - 1
	*(*uint8)(unsafe.Add(a, uint32(eP)+17)) = uint8(aW0)
	ah1 = rT
GW:
	ah2 = *(*int32)(unsafe.Add(a, uint32(gV)+12))
	if ah2 != eP {
		gV = ah2
		rT = ah1
		goto GS
	}
	goto GR
GT:
	ah1 = gV
	goto GW
GU:
	*(*int32)(unsafe.Add(a, uint32(rT)+12)) = ah0
	goto GV
GO:
	ah6 = *(*int32)(unsafe.Add(a, uint32(E1)+12))
	if ah6 != 0 {
		goto GX
	}
GY:
	goto e0
GX:
	ah7 = *(*int32)(unsafe.Add(a, uint32(E1)+8))
	E2 = ah7
GZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rU = *(*int32)(unsafe.Add(a, uint32(E2)))
	ah8 = *(*int32)(unsafe.Add(a, uint32(rU)+84))
	if ah8&-4 != 108 {
		goto G0
	}
G1:
	aii = E2 + 4
	if aii != ah7+ah6<<2 {
		E2 = aii
		goto GZ
	}
	goto GY
G0:
	ah9 = ah8
	rV = 0
G2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aia = rU + 108 + rV<<2
	aib = *(*int32)(unsafe.Add(a, uint32(aia)))
	eQ = ah9 + rU + rV*20
	if aib != eQ {
		goto G3
	}
G4:
	aW7 = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+17)))
	if aW7 != 0 {
		goto e2
	}
	aif = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+16)))
	if aif&64 == 0 {
		goto e2
	}
	aW8 = aif & 191
	*(*uint8)(unsafe.Add(a, uint32(eQ)+16)) = uint8(aW8)
e2:
	aig = rV + 1
	aih = *(*int32)(unsafe.Add(a, uint32(rU)+84))
	if uint32(aig) < uint32(int32(uint32(aih-108)>>2)) {
		ah9 = aih
		rV = aig
		goto G2
	}
	goto G1
G3:
	rW = 0
	gW = aib
G5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW3 = *(*int32)(unsafe.Add(a, uint32(gW)+16))
	m.StepsLeft = b - 1
	aW4 = Fn4908(m, ahV, gW, aW3)
	a = m.M
	b = m.StepsLeft
	if aW4 != 0 {
		goto G6
	}
	aic = *(*int32)(unsafe.Add(a, uint32(gW)+12))
	if rW != 0 {
		goto G7
	}
	*(*int32)(unsafe.Add(a, uint32(aia))) = aic
G8:
	aW5 = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+17)))
	aW6 = aW5 - 1
	*(*uint8)(unsafe.Add(a, uint32(eQ)+17)) = uint8(aW6)
	aid = rW
G9:
	aie = *(*int32)(unsafe.Add(a, uint32(gW)+12))
	if aie != eQ {
		rW = aid
		gW = aie
		goto G5
	}
	goto G4
G6:
	aid = gW
	goto G9
G7:
	*(*int32)(unsafe.Add(a, uint32(rW)+12)) = aic
	goto G8
E4:
	aXd = *(*int32)(unsafe.Add(a, uint32(k)+2384))
	aXe = int32(*(*uint8)(unsafe.Add(a, uint32(aXd+aij-1))))
	aik = aXe
	goto E5
Ha:
	ait = *(*int32)(unsafe.Add(a, uint32(k)+2388))
	if ait == 0 {
		goto Hb
	}
	Fi = ait
Hc:
	aXy = *(*int32)(unsafe.Add(a, uint32(k)+2384))
	aXz = int32(*(*uint8)(unsafe.Add(a, uint32(aXy+Fi-1))))
	if aXz != 0 {
		goto O
	}
	aiB = Fi
Hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aXA = *(*int32)(unsafe.Add(a, uint32(k)+2400))
	aXB = *(*int32)(unsafe.Add(a, uint32(k)+2404))
	aXC = *(*int32)(unsafe.Add(a, uint32(k)+2384))
	aiC = 1
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aXC+aiB-aiC))))
	*(*uint8)(unsafe.Add(a, uint32(aXA+aXB))) = uint8(eU)
	aXD = *(*int32)(unsafe.Add(a, uint32(k)+2404))
	*(*int32)(unsafe.Add(a, uint32(k)+2404)) = aXD + aiC
	aXE = m.G0
	l5 = aXE - 16
	m.G0 = l5
	m.StepsLeft = b - 1
	aXF = Fn914(m, 25349928, l5)
	a = m.M
	b = m.StepsLeft
	if uint32(eU) < 127 {
		goto He
	}
	m.StepsLeft = b - 1
	Fn10874(m, eU, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Hf:
	ais = 0
	m.StepsLeft = b - 1
	Fn10874(m, ais, ais)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Hg:
	air = 0
	m.StepsLeft = b - 1
	Fn10874(m, air, air)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E6:
	beA = int64(*(*int32)(unsafe.Add(a, uint32(l3)+8)))
	beB = *(*int64)(unsafe.Add(a, uint32(l3)))
	auh = beA + beB*1000000000
	ail = d - -64 + hd<<3
	KD = *(*int64)(unsafe.Add(a, uint32(ail)))
	if uint64(auh) < uint64(KD) {
		goto Hh
	}
	uE = auh
Hi:
	if hd != 0 {
		goto Hj
	}
	*(*int64)(unsafe.Add(a, uint32(d)+1088)) = uE
	ain = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if ain == 0 {
		goto Hf
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = ain - 1
	beC = *(*int64)(unsafe.Add(a, uint32(d)+64))
	KE = beC
Hk:
	aui = 9223372036854775807
	uF = uE - KE
	if uint64(aui) <= uint64(uF) {
		goto Hl
	}
	auj = uF
Hm:
	if 0 < uF {
		goto Hn
	}
	auk = uF
Ho:
	if uint64(KE) < uint64(uE) {
		goto Hp
	}
	KF = auk
Hq:
	aio = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if aio != 0 {
		goto Hr
	}
Hs:
	*(*int64)(unsafe.Add(a, uint32(ail))) = 0
	aiq = d + hd<<3
	beE = *(*int64)(unsafe.Add(a, uint32(aiq)+1104))
	*(*int64)(unsafe.Add(a, uint32(aiq)+1104)) = beE + KF
	m.G0 = l3 + 16
	goto Ha
Hh:
	aXh = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(aXh)
	uE = KD
	goto Hi
Hj:
	aim = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if aim == 0 {
		goto Hg
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = aim - 1
	KE = KD
	goto Hk
Hl:
	auj = aui
	goto Hm
Hn:
	auk = int64(-9223372036854775807 - 1)
	goto Ho
Hp:
	KF = auj
	goto Hq
Hr:
	aXi = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aip = aXi + aio*2176 + hd<<3 - 2072
	beD = *(*int64)(unsafe.Add(a, uint32(aip)))
	*(*int64)(unsafe.Add(a, uint32(aip))) = beD + KF
	goto Hs
O:
	aXM = m.G0
	l6 = aXM - 16
	m.G0 = l6
	switch int32(-19) {
	case 0:
		goto Ht
	case 1:
		he = 128
		goto bY
	default:
	}
	aiM = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if aiM != 0 {
		goto Hu
	}
	aiN = 127
Hv:
	aXP = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	l7 = aXP
Hw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(l7) {
		goto Hx
	}
	aiO = l7 << 4
	aXQ = int32(*(*uint8)(unsafe.Add(a, uint32(aiO)+uint32(_consts[13]))))
	if aXQ == aiN {
		he = l7
		goto bY
	}
	aiP = int32(*(*uint8)(unsafe.Add(a, uint32(aiO)+uint32(_consts[14]))))
	if aiP != 127 {
		l7 = aiP
		goto Hw
	}
	m.StepsLeft = b - 1
	aXR = Fn3719(m, 47)
	a = m.M
	b = m.StepsLeft
	aiQ = 66
	aiR = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if aiR == 0 {
		Fj = aiQ
		goto e3
	}
	aXS = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(aXS+aiR-1))))
	if base.B2i32(l8 == 0)|base.B2i32(l8 == 127) != 0 {
		Fj = aiQ
		goto e3
	}
	if 127 <= uint32(l8) {
		goto Hy
	}
	aXT = int32(*(*uint8)(unsafe.Add(a, uint32(l8<<4)+uint32(_consts[15]))))
	Fj = aXT
e3:
	m.StepsLeft = b - 1
	aXU = Fn3719(m, Fj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = aXU
	*(*int32)(unsafe.Add(a, uint32(l6))) = aXR
	m.StepsLeft = b - 1
	aXV = Fn10873(m, 8451942, l6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aXV
	base.Wasm_trap_unreachable()
	for {
	}
Hb:
	aiu = *(*int32)(unsafe.Add(a, uint32(k)+2404))
	if aiu == 0 {
		goto O
	}
	aXj = *(*int32)(unsafe.Add(a, uint32(k)+2400))
	aXk = int32(*(*uint8)(unsafe.Add(a, uint32(aXj+aiu-1))))
	if aXk != 128 {
		goto O
	}
	aXl = m.G0
	a3 = aXl - 16
	m.G0 = a3
	aiv = *(*int32)(unsafe.Add(a, uint32(d)+2260))
	if aiv != 0 {
		goto Hz
	}
	aiy = 0
	m.StepsLeft = b - 1
	Fn10874(m, aiy, aiy)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
HA:
	aiA = *(*int32)(unsafe.Add(a, uint32(k)+2388))
	if aiA == 0 {
		goto O
	}
	Fi = aiA
	goto Hc
e4:
	m.StepsLeft = b - 1
	Fn10874(m, aiz, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Hz:
	Fe = aiv - 1
	*(*int32)(unsafe.Add(a, uint32(d)+2260)) = Fe
	if Fe == 0 {
		goto e5
	}
	Ff = Fe
HB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aXm = *(*int32)(unsafe.Add(a, uint32(d)+2256))
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(aXm+Ff-1))))
	if uint32((Fg-127)&255) < 2 {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2260)) = Ff - 1
	if Fg != 0 {
		goto HC
	}
	aul = *(*int64)(unsafe.Add(a, uint32(d)+1088))
	m.StepsLeft = b - 1
	aXn = Fn914(m, 25349928, a3)
	a = m.M
	b = m.StepsLeft
	beF = *(*int64)(unsafe.Add(a, uint32(d)+1096))
	aum = 9223372036854775807
	beG = int64(*(*int32)(unsafe.Add(a, uint32(a3)+8)))
	beH = *(*int64)(unsafe.Add(a, uint32(a3)))
	aun = beG + beH*1000000000
	uG = aun - aul
	if uint64(aum) <= uint64(uG) {
		goto HD
	}
	auo = uG
HE:
	if 0 < uG {
		goto HF
	}
	aup = uG
HG:
	if uint64(aul) < uint64(aun) {
		goto HH
	}
	auq = aup
HI:
	*(*int64)(unsafe.Add(a, uint32(d)+1096)) = beF + auq
	aiw = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if aiw == 0 {
		goto HJ
	}
	aXq = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	aXr = int32(*(*uint8)(unsafe.Add(a, uint32(aXq+aiw-1))))
	m.StepsLeft = b - 1
	aXs = Fn914(m, 25349928, a3)
	a = m.M
	b = m.StepsLeft
	beK = int64(*(*int32)(unsafe.Add(a, uint32(a3)+8)))
	beL = *(*int64)(unsafe.Add(a, uint32(a3)))
	KG = beK + beL*1000000000
	l4 = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if aXr == 127 {
		goto HK
	}
	if l4 == 0 {
		goto HL
	}
	aXt = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	Fh = int32(*(*uint8)(unsafe.Add(a, uint32(aXt+l4-1))))
	if 127 <= uint32(Fh) {
		aiz = Fh
		goto e4
	}
	aur = *(*int64)(unsafe.Add(a, uint32(d - -64 + Fh<<3)))
	if uint64(aur) <= uint64(KG) {
		goto HM
	}
	aXu = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(aXu)
	rY = l4
	uH = aur
bZ:
	aXv = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	aXw = 0
	*(*uint8)(unsafe.Add(a, uint32(aXv+rY))) = uint8(aXw)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = uH
	aXx = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = aXx + 1
HN:
	aix = *(*int32)(unsafe.Add(a, uint32(d)+2260))
	if aix != 0 {
		Ff = aix
		goto HB
	}
e5:
	m.G0 = a3 + 16
	goto HA
HC:
	m.StepsLeft = b - 1
	Fn3730(m, d, Fg)
	a = m.M
	b = m.StepsLeft
	goto HN
HD:
	auo = aum
	goto HE
HF:
	aup = int64(-9223372036854775807 - 1)
	goto HG
HH:
	auq = auo
	goto HI
HJ:
	m.StepsLeft = b - 1
	aXo = Fn914(m, 25349928, a3)
	a = m.M
	b = m.StepsLeft
	beI = int64(*(*int32)(unsafe.Add(a, uint32(a3)+8)))
	beJ = *(*int64)(unsafe.Add(a, uint32(a3)))
	aXp = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	rY = aXp
	uH = beI + beJ*1000000000
	goto bZ
HK:
	rY = l4
	uH = KG
	goto bZ
HL:
	aiz = 127
	goto e4
HM:
	rY = l4
	uH = KG
	goto bZ
HO:
	aXI = *(*int32)(unsafe.Add(a, uint32(k)+2400))
	aXJ = *(*int32)(unsafe.Add(a, uint32(k)+2404))
	aXK = 128
	*(*uint8)(unsafe.Add(a, uint32(aXI+aXJ))) = uint8(aXK)
	aXL = *(*int32)(unsafe.Add(a, uint32(k)+2404))
	*(*int32)(unsafe.Add(a, uint32(k)+2404)) = aXL + 1
	goto O
HP:
	aiL = *(*int32)(unsafe.Add(a, uint32(k)+2388))
	if aiL != 0 {
		aiB = aiL
		goto Hd
	}
	goto HO
HQ:
	aiK = 0
	m.StepsLeft = b - 1
	Fn10874(m, aiK, aiK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
HR:
	aiJ = 0
	m.StepsLeft = b - 1
	Fn10874(m, aiJ, aiJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
He:
	beM = int64(*(*int32)(unsafe.Add(a, uint32(l5)+8)))
	beN = *(*int64)(unsafe.Add(a, uint32(l5)))
	aus = beM + beN*1000000000
	aiD = d - -64 + eU<<3
	KH = *(*int64)(unsafe.Add(a, uint32(aiD)))
	if uint64(aus) < uint64(KH) {
		goto HS
	}
	uI = aus
HT:
	if eU != 0 {
		goto HU
	}
	*(*int64)(unsafe.Add(a, uint32(d)+1088)) = uI
	aiF = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if aiF == 0 {
		goto HQ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = aiF - 1
	beO = *(*int64)(unsafe.Add(a, uint32(d)+64))
	KI = beO
HV:
	aut = 9223372036854775807
	uJ = uI - KI
	if uint64(aut) <= uint64(uJ) {
		goto HW
	}
	auu = uJ
HX:
	if 0 < uJ {
		goto HY
	}
	auv = uJ
HZ:
	if uint64(KI) < uint64(uI) {
		goto H0
	}
	KJ = auv
H1:
	aiG = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if aiG != 0 {
		goto H2
	}
H3:
	*(*int64)(unsafe.Add(a, uint32(aiD))) = 0
	aiI = d + eU<<3
	beQ = *(*int64)(unsafe.Add(a, uint32(aiI)+1104))
	*(*int64)(unsafe.Add(a, uint32(aiI)+1104)) = beQ + KJ
	m.G0 = l5 + 16
	goto HP
HS:
	aXG = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(aXG)
	uI = KH
	goto HT
HU:
	aiE = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if aiE == 0 {
		goto HR
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = aiE - 1
	KI = KH
	goto HV
HW:
	auu = aut
	goto HX
HY:
	auv = int64(-9223372036854775807 - 1)
	goto HZ
H0:
	KJ = auu
	goto H1
H2:
	aXH = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aiH = aXH + aiG*2176 + eU<<3 - 2072
	beP = *(*int64)(unsafe.Add(a, uint32(aiH)))
	*(*int64)(unsafe.Add(a, uint32(aiH))) = beP + KJ
	goto H3
H4:
	aXW = m.G0
	dt = aXW - 16
	m.G0 = dt
	aiS = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if aiS == 0 {
		goto H5
	}
	aXZ = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	aX0 = int32(*(*uint8)(unsafe.Add(a, uint32(aXZ+aiS-1))))
	m.StepsLeft = b - 1
	aX1 = Fn914(m, 25349928, dt)
	a = m.M
	b = m.StepsLeft
	beT = int64(*(*int32)(unsafe.Add(a, uint32(dt)+8)))
	beU = *(*int64)(unsafe.Add(a, uint32(dt)))
	KK = beT + beU*1000000000
	aiT = 127
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if aX0 == aiT {
		goto H6
	}
	if l9 == 0 {
		aiU = aiT
		goto e6
	}
	aX2 = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	Fk = int32(*(*uint8)(unsafe.Add(a, uint32(aX2+l9-1))))
	if 127 <= uint32(Fk) {
		aiU = Fk
		goto e6
	}
	auw = *(*int64)(unsafe.Add(a, uint32(d - -64 + Fk<<3)))
	if uint64(auw) <= uint64(KK) {
		goto H7
	}
	aX3 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(aX3)
	rZ = l9
	uK = auw
b0:
	aX4 = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	*(*uint8)(unsafe.Add(a, uint32(aX4+rZ))) = uint8(he)
	aX5 = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = aX5 + 1
	if 127 <= uint32(he) {
		goto H8
	}
	*(*int64)(unsafe.Add(a, uint32(d+he<<3)+64)) = uK
	m.G0 = dt + 16
	aiV = *(*int32)(unsafe.Add(a, uint32(k)+3552))
	if aiV == 0 {
		goto e7
	}
	r0 = aiV
H9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aiW = *(*int32)(unsafe.Add(a, uint32(r0)+2308))
	if aiW != 0 {
		goto Ia
	}
Ib:
	Fl = *(*int32)(unsafe.Add(a, uint32(r0)+192))
	if Fl == 0 {
		goto e7
	}
	aX6 = *(*int32)(unsafe.Add(a, uint32(r0)+196))
	aX7 = *(*int32)(unsafe.Add(a, uint32(Fl)+196))
	if aX6 == aX7 {
		r0 = Fl
		goto H9
	}
e7:
	aX8 = *(*int32)(unsafe.Add(a, uint32(k)))
	aX9 = *(*int32)(unsafe.Add(a, uint32(aX8)+68))
	aYa = m.G0
	a4 = aYa - 80
	m.G0 = a4
	aiX = *(*int32)(unsafe.Add(a, uint32(aX9)+132))
	if aiX == 0 {
		goto e8
	}
	r1 = aiX
Ic:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aYb = int32(*(*uint8)(unsafe.Add(a, uint32(r1)+34)))
	if aYb != 0 {
		goto Id
	}
	ajg = *(*int32)(unsafe.Add(a, uint32(r1)+8))
	if ajg != 0 {
		r1 = ajg
		goto Ic
	}
e8:
	m.G0 = a4 + 80
	ajh = *(*int32)(unsafe.Add(a, uint32(k)+2388))
	if ajh != 0 {
		goto Ie
	}
	aji = 127
If:
	hf = aji & 255
	aYW = m.G0
	ma = aYW - 16
	m.G0 = ma
	m.StepsLeft = b - 1
	aYX = Fn914(m, 25349928, ma)
	a = m.M
	b = m.StepsLeft
	if uint32(hf) < 127 {
		goto Ig
	}
	m.StepsLeft = b - 1
	Fn10874(m, hf, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Hx:
	m.StepsLeft = b - 1
	Fn10874(m, l7, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	m.G0 = l6 + 16
	goto H4
Ht:
	he = 127
	goto bY
Hu:
	aXN = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	aXO = int32(*(*uint8)(unsafe.Add(a, uint32(aXN+aiM-1))))
	aiN = aXO
	goto Hv
Hy:
	m.StepsLeft = b - 1
	Fn10874(m, l8, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H8:
	m.StepsLeft = b - 1
	Fn10874(m, he, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e6:
	m.StepsLeft = b - 1
	Fn10874(m, aiU, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H5:
	m.StepsLeft = b - 1
	aXX = Fn914(m, 25349928, dt)
	a = m.M
	b = m.StepsLeft
	beR = int64(*(*int32)(unsafe.Add(a, uint32(dt)+8)))
	beS = *(*int64)(unsafe.Add(a, uint32(dt)))
	aXY = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	rZ = aXY
	uK = beR + beS*1000000000
	goto b0
H6:
	rZ = l9
	uK = KK
	goto b0
H7:
	rZ = l9
	uK = KK
	goto b0
Ia:
	m.StepsLeft = b - 1
	Fn4920(m, aiW, e+1652)
	a = m.M
	b = m.StepsLeft
	goto Ib
Id:
	b8 = r1
Ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aYc = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	aYd = *(*int32)(unsafe.Add(a, uint32(aYc)))
	aYe = *(*int32)(unsafe.Add(a, uint32(aYd)+12))
	if aYe != 4 {
		goto au
	}
	p = a4 + 4
	Fm = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+72)) = uint8(Fm)
	*(*int32)(unsafe.Add(a, uint32(p))) = b8
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = Fm
	aiY = a4 + 8
	aYf = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+36)))
	if aYf&1 == Fm {
		goto Ii
	}
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = 2
	m.StepsLeft = b - 1
	aYi = Fn7120(m, aiY, b8, 0)
	a = m.M
	b = m.StepsLeft
	aYj = *(*int32)(unsafe.Add(a, uint32(p)+68))
	switch aYj - 1 {
	case 0:
		goto b1
	case 1:
		goto Ij
	default:
	}
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aYu = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	switch aYu {
	case 0:
		goto au
	case 1:
		goto Ik
	case 2:
		goto Il
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
au:
	ajf = b8
Im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(ajf)+8))
	if r4 == 0 {
		goto e8
	}
	aYT = int32(*(*uint8)(unsafe.Add(a, uint32(r4)+34)))
	if aYT == 0 {
		ajf = r4
		goto Im
	}
	b8 = r4
	goto Ih
b1:
	aYp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aYp != 8 {
		goto D
	}
	ai4 = *(*int32)(unsafe.Add(a, uint32(p)))
	aYq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn = *(*int32)(unsafe.Add(a, uint32(aYq)))
	aYr = int32(*(*uint8)(unsafe.Add(a, uint32(p)+72)))
	if aYr == 1 {
		goto In
	}
	ai6 = ai4
Io:
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = 2
	m.StepsLeft = b - 1
	aYt = Fn7120(m, aiY, ai6, Fn)
	a = m.M
	b = m.StepsLeft
	goto D
Ii:
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = 1
	aYg = *(*int32)(unsafe.Add(a, uint32(b8)+36))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = b8
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = 0
	aiZ = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(aiZ)
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aYg
	ai0 = *(*int32)(unsafe.Add(a, uint32(b8)+120))
	if ai0 == aiZ {
		goto b1
	}
	aYh = *(*int32)(unsafe.Add(a, uint32(ai0)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aYh
	goto b1
Ij:
	aYk = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if aYk != 0 {
		goto D
	}
	aYl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+64)))
	if aYl&1 == 0 {
		goto D
	}
	ai1 = *(*int32)(unsafe.Add(a, uint32(p)))
	ai2 = *(*int32)(unsafe.Add(a, uint32(p)+60))
	aYm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+72)))
	if aYm == 1 {
		goto Ip
	}
	ai3 = ai1
Iq:
	*(*int32)(unsafe.Add(a, uint32(aYi))) = ai2
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = ai3
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = 0
	aYo = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(aYo)
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 6
	goto D
Ip:
	*(*int32)(unsafe.Add(a, uint32(ai1)+36)) = ai2
	aYn = *(*int32)(unsafe.Add(a, uint32(p)))
	ai3 = aYn
	goto Iq
In:
	if Fn != 0 {
		goto Ir
	}
	ai5 = 0
Is:
	*(*int32)(unsafe.Add(a, uint32(ai4)+36)) = ai5
	aYs = *(*int32)(unsafe.Add(a, uint32(p)))
	ai6 = aYs
	goto Io
Ir:
	ai5 = Fn | 1
	goto Is
P:
	aYB = *(*int32)(unsafe.Add(a, uint32(p)+68))
	switch aYB - 1 {
	case 0:
		goto It
	case 1:
		goto Iu
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
Iv:
	aYx = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	r2 = *(*int32)(unsafe.Add(a, uint32(aYx-4)))
	if r2 == 0 {
		goto P
	}
	aYy = int32(*(*uint8)(unsafe.Add(a, uint32(r2)+9)))
	if aYy != 0 {
		goto P
	}
	aYz = *(*int32)(unsafe.Add(a, uint32(r2)+16))
	m.StepsLeft = b - 1
	aYA = Fn4908(m, e+1652, r2, aYz)
	a = m.M
	b = m.StepsLeft
	goto P
Il:
	aYw = *(*int32)(unsafe.Add(a, uint32(a4)+44))
	if aYw != 0 {
		goto P
	}
	goto au
Ik:
	aYv = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	switch aYv - 2 {
	case 0:
		goto Iv
	case 1, 6:
		goto au
	default:
		goto P
	}
e9:
	goto D
Q:
	aYI = *(*int32)(unsafe.Add(a, uint32(p)+68))
	switch aYI - 1 {
	case 0:
		goto Iw
	case 1:
		goto Ix
	default:
	}
av:
	goto e9
fa:
	m.StepsLeft = b - 1
	Fn4934(m, Fo)
	a = m.M
	b = m.StepsLeft
	goto Q
Iu:
	aYH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, a4+8, aYH)
	a = m.M
	b = m.StepsLeft
	goto Q
It:
	Fo = a4 + 8
	aYC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+72)))
	if aYC != 1 {
		goto fa
	}
	aYD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	switch aYD {
	case 0, 1:
		ai7 = Fo
	default:
		goto fa
	case 7:
		goto Iy
	}
Iz:
	r3 = *(*int32)(unsafe.Add(a, uint32(ai7)))
	m.StepsLeft = b - 1
	Fn4934(m, Fo)
	a = m.M
	b = m.StepsLeft
	if r3 == 0 {
		goto Q
	}
	ai8 = *(*int32)(unsafe.Add(a, uint32(p)))
	aYG = *(*int32)(unsafe.Add(a, uint32(ai8)+36))
	if aYG == r3 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ai8)+36)) = r3
	*(*int32)(unsafe.Add(a, uint32(r3-4))) = 9
	goto Q
Iy:
	aYE = *(*int32)(unsafe.Add(a, uint32(p)+28))
	aYF = *(*int32)(unsafe.Add(a, uint32(aYE)+120))
	ai7 = aYF + 20
	goto Iz
Ix:
	aYO = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if aYO != 0 {
		goto av
	}
	aYP = int32(*(*uint8)(unsafe.Add(a, uint32(p)+64)))
	if aYP&1 == 0 {
		goto av
	}
	ajc = *(*int32)(unsafe.Add(a, uint32(p)))
	ajd = *(*int32)(unsafe.Add(a, uint32(p)+60))
	aYQ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+72)))
	if aYQ == 1 {
		goto IA
	}
	aje = ajc
IB:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = aje
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = 0
	aYS = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(aYS)
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ajd
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = 1
	goto av
Iw:
	aYJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aYJ != 8 {
		goto av
	}
	ai9 = *(*int32)(unsafe.Add(a, uint32(p)))
	aYK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fp = *(*int32)(unsafe.Add(a, uint32(aYK)))
	aYL = int32(*(*uint8)(unsafe.Add(a, uint32(p)+72)))
	if aYL == 1 {
		goto IC
	}
	ajb = ai9
ID:
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = 2
	m.StepsLeft = b - 1
	aYN = Fn7120(m, a4+8, ajb, Fp)
	a = m.M
	b = m.StepsLeft
	goto e9
IC:
	if Fp != 0 {
		goto IE
	}
	aja = 0
IF:
	*(*int32)(unsafe.Add(a, uint32(ai9)+36)) = aja
	aYM = *(*int32)(unsafe.Add(a, uint32(p)))
	ajb = aYM
	goto ID
IE:
	aja = Fp | 1
	goto IF
IA:
	*(*int32)(unsafe.Add(a, uint32(ajc)+36)) = ajd
	aYR = *(*int32)(unsafe.Add(a, uint32(p)))
	aje = aYR
	goto IB
Ie:
	aYU = *(*int32)(unsafe.Add(a, uint32(k)+2384))
	aYV = int32(*(*uint8)(unsafe.Add(a, uint32(aYU+ajh-1))))
	aji = aYV
	goto If
IG:
	aY0 = *(*int32)(unsafe.Add(a, uint32(k)+2388))
	if aY0 != 0 {
		goto aw
	}
	ajr = *(*int32)(unsafe.Add(a, uint32(k)+2404))
	if ajr == 0 {
		goto aw
	}
	aY1 = *(*int32)(unsafe.Add(a, uint32(k)+2400))
	aY2 = int32(*(*uint8)(unsafe.Add(a, uint32(aY1+ajr-1))))
	if aY2 != 128 {
		goto aw
	}
	aY3 = m.G0
	a5 = aY3 - 16
	m.G0 = a5
	ajs = *(*int32)(unsafe.Add(a, uint32(d)+2260))
	if ajs != 0 {
		goto IH
	}
	ajv = 0
	m.StepsLeft = b - 1
	Fn10874(m, ajv, ajv)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
II:
	ajq = 0
	m.StepsLeft = b - 1
	Fn10874(m, ajq, ajq)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
IJ:
	ajp = 0
	m.StepsLeft = b - 1
	Fn10874(m, ajp, ajp)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ig:
	beV = int64(*(*int32)(unsafe.Add(a, uint32(ma)+8)))
	beW = *(*int64)(unsafe.Add(a, uint32(ma)))
	aux = beV + beW*1000000000
	ajj = d - -64 + hf<<3
	KL = *(*int64)(unsafe.Add(a, uint32(ajj)))
	if uint64(aux) < uint64(KL) {
		goto IK
	}
	uL = aux
IL:
	if hf != 0 {
		goto IM
	}
	*(*int64)(unsafe.Add(a, uint32(d)+1088)) = uL
	ajl = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if ajl == 0 {
		goto II
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = ajl - 1
	beX = *(*int64)(unsafe.Add(a, uint32(d)+64))
	KM = beX
IN:
	auy = 9223372036854775807
	uM = uL - KM
	if uint64(auy) <= uint64(uM) {
		goto IO
	}
	auz = uM
IP:
	if 0 < uM {
		goto IQ
	}
	auA = uM
IR:
	if uint64(KM) < uint64(uL) {
		goto IS
	}
	KN = auA
IT:
	ajm = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if ajm != 0 {
		goto IU
	}
IV:
	*(*int64)(unsafe.Add(a, uint32(ajj))) = 0
	ajo = d + hf<<3
	beZ = *(*int64)(unsafe.Add(a, uint32(ajo)+1104))
	*(*int64)(unsafe.Add(a, uint32(ajo)+1104)) = beZ + KN
	m.G0 = ma + 16
	goto IG
IK:
	aYY = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(aYY)
	uL = KL
	goto IL
IM:
	ajk = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if ajk == 0 {
		goto IJ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = ajk - 1
	KM = KL
	goto IN
IO:
	auz = auy
	goto IP
IQ:
	auA = int64(-9223372036854775807 - 1)
	goto IR
IS:
	KN = auz
	goto IT
IU:
	aYZ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ajn = aYZ + ajm*2176 + hf<<3 - 2072
	beY = *(*int64)(unsafe.Add(a, uint32(ajn)))
	*(*int64)(unsafe.Add(a, uint32(ajn))) = beY + KN
	goto IV
aw:
	if E4 != 0 {
		goto R
	}
	Fu = *(*int32)(unsafe.Add(a, uint32(k)+2388))
	if Fu == 0 {
		goto b2
	}
	aZg = *(*int32)(unsafe.Add(a, uint32(k)+2384))
	aZh = int32(*(*uint8)(unsafe.Add(a, uint32(aZg+Fu-1))))
	if aZh != 0 {
		goto b2
	}
	ajx = Fu
IW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZi = *(*int32)(unsafe.Add(a, uint32(k)+2400))
	aZj = *(*int32)(unsafe.Add(a, uint32(k)+2404))
	aZk = *(*int32)(unsafe.Add(a, uint32(k)+2384))
	ajy = 1
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aZk+ajx-ajy))))
	*(*uint8)(unsafe.Add(a, uint32(aZi+aZj))) = uint8(eV)
	aZl = *(*int32)(unsafe.Add(a, uint32(k)+2404))
	*(*int32)(unsafe.Add(a, uint32(k)+2404)) = aZl + ajy
	aZm = m.G0
	mc = aZm - 16
	m.G0 = mc
	m.StepsLeft = b - 1
	aZn = Fn914(m, 25349928, mc)
	a = m.M
	b = m.StepsLeft
	if uint32(eV) < 127 {
		goto IX
	}
	m.StepsLeft = b - 1
	Fn10874(m, eV, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
IY:
	goto aw
fb:
	m.StepsLeft = b - 1
	Fn10874(m, ajw, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
IH:
	Fq = ajs - 1
	*(*int32)(unsafe.Add(a, uint32(d)+2260)) = Fq
	if Fq == 0 {
		goto fc
	}
	Fr = Fq
IZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY4 = *(*int32)(unsafe.Add(a, uint32(d)+2256))
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(aY4+Fr-1))))
	if uint32((Fs-127)&255) < 2 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2260)) = Fr - 1
	if Fs != 0 {
		goto I0
	}
	auB = *(*int64)(unsafe.Add(a, uint32(d)+1088))
	m.StepsLeft = b - 1
	aY5 = Fn914(m, 25349928, a5)
	a = m.M
	b = m.StepsLeft
	be0 = *(*int64)(unsafe.Add(a, uint32(d)+1096))
	auC = 9223372036854775807
	be1 = int64(*(*int32)(unsafe.Add(a, uint32(a5)+8)))
	be2 = *(*int64)(unsafe.Add(a, uint32(a5)))
	auD = be1 + be2*1000000000
	uN = auD - auB
	if uint64(auC) <= uint64(uN) {
		goto I1
	}
	auE = uN
I2:
	if 0 < uN {
		goto I3
	}
	auF = uN
I4:
	if uint64(auB) < uint64(auD) {
		goto I5
	}
	auG = auF
I6:
	*(*int64)(unsafe.Add(a, uint32(d)+1096)) = be0 + auG
	ajt = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if ajt == 0 {
		goto I7
	}
	aY8 = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	aY9 = int32(*(*uint8)(unsafe.Add(a, uint32(aY8+ajt-1))))
	m.StepsLeft = b - 1
	aZa = Fn914(m, 25349928, a5)
	a = m.M
	b = m.StepsLeft
	be5 = int64(*(*int32)(unsafe.Add(a, uint32(a5)+8)))
	be6 = *(*int64)(unsafe.Add(a, uint32(a5)))
	KO = be5 + be6*1000000000
	mb = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if aY9 == 127 {
		goto I8
	}
	if mb == 0 {
		goto I9
	}
	aZb = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	Ft = int32(*(*uint8)(unsafe.Add(a, uint32(aZb+mb-1))))
	if 127 <= uint32(Ft) {
		ajw = Ft
		goto fb
	}
	auH = *(*int64)(unsafe.Add(a, uint32(d - -64 + Ft<<3)))
	if uint64(auH) <= uint64(KO) {
		goto Ja
	}
	aZc = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(aZc)
	r5 = mb
	uO = auH
b3:
	aZd = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	aZe = 0
	*(*uint8)(unsafe.Add(a, uint32(aZd+r5))) = uint8(aZe)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = uO
	aZf = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = aZf + 1
Jb:
	aju = *(*int32)(unsafe.Add(a, uint32(d)+2260))
	if aju != 0 {
		Fr = aju
		goto IZ
	}
fc:
	m.G0 = a5 + 16
	goto IY
I0:
	m.StepsLeft = b - 1
	Fn3730(m, d, Fs)
	a = m.M
	b = m.StepsLeft
	goto Jb
I1:
	auE = auC
	goto I2
I3:
	auF = int64(-9223372036854775807 - 1)
	goto I4
I5:
	auG = auE
	goto I6
I7:
	m.StepsLeft = b - 1
	aY6 = Fn914(m, 25349928, a5)
	a = m.M
	b = m.StepsLeft
	be3 = int64(*(*int32)(unsafe.Add(a, uint32(a5)+8)))
	be4 = *(*int64)(unsafe.Add(a, uint32(a5)))
	aY7 = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	r5 = aY7
	uO = be3 + be4*1000000000
	goto b3
I8:
	r5 = mb
	uO = KO
	goto b3
I9:
	ajw = 127
	goto fb
Ja:
	r5 = mb
	uO = KO
	goto b3
R:
	a0x = *(*int32)(unsafe.Add(a, uint32(e)+1648))
	m.StepsLeft = b - 1
	akf = Fn1044(m, a0x)
	a = m.M
	b = m.StepsLeft
	if akf == 0 {
		goto Jc
	}
	arj = akf
	goto cI
b2:
	aZu = m.G0
	md = aZu - 16
	m.G0 = md
	switch int32(-18) {
	case 0:
		goto Jd
	case 1:
		hg = 128
		goto b4
	default:
	}
	ajI = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if ajI != 0 {
		goto Je
	}
	ajJ = 127
Jf:
	aZx = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	me = aZx
Jg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(me) {
		goto Jh
	}
	ajK = me << 4
	aZy = int32(*(*uint8)(unsafe.Add(a, uint32(ajK)+uint32(_consts[13]))))
	if aZy == ajJ {
		hg = me
		goto b4
	}
	ajL = int32(*(*uint8)(unsafe.Add(a, uint32(ajK)+uint32(_consts[14]))))
	if ajL != 127 {
		me = ajL
		goto Jg
	}
	m.StepsLeft = b - 1
	aZz = Fn3719(m, 48)
	a = m.M
	b = m.StepsLeft
	ajM = 66
	ajN = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if ajN == 0 {
		Fv = ajM
		goto fd
	}
	aZA = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(aZA+ajN-1))))
	if base.B2i32(mf == 0)|base.B2i32(mf == 127) != 0 {
		Fv = ajM
		goto fd
	}
	if 127 <= uint32(mf) {
		goto Ji
	}
	aZB = int32(*(*uint8)(unsafe.Add(a, uint32(mf<<4)+uint32(_consts[15]))))
	Fv = aZB
fd:
	m.StepsLeft = b - 1
	aZC = Fn3719(m, Fv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(md)+4)) = aZC
	*(*int32)(unsafe.Add(a, uint32(md))) = aZz
	m.StepsLeft = b - 1
	aZD = Fn10873(m, 8451942, md)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aZD
	base.Wasm_trap_unreachable()
	for {
	}
Jj:
	aZq = *(*int32)(unsafe.Add(a, uint32(k)+2400))
	aZr = *(*int32)(unsafe.Add(a, uint32(k)+2404))
	aZs = 128
	*(*uint8)(unsafe.Add(a, uint32(aZq+aZr))) = uint8(aZs)
	aZt = *(*int32)(unsafe.Add(a, uint32(k)+2404))
	*(*int32)(unsafe.Add(a, uint32(k)+2404)) = aZt + 1
	goto b2
Jk:
	ajH = *(*int32)(unsafe.Add(a, uint32(k)+2388))
	if ajH != 0 {
		ajx = ajH
		goto IW
	}
	goto Jj
Jl:
	ajG = 0
	m.StepsLeft = b - 1
	Fn10874(m, ajG, ajG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Jm:
	ajF = 0
	m.StepsLeft = b - 1
	Fn10874(m, ajF, ajF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
IX:
	be7 = int64(*(*int32)(unsafe.Add(a, uint32(mc)+8)))
	be8 = *(*int64)(unsafe.Add(a, uint32(mc)))
	auI = be7 + be8*1000000000
	ajz = d - -64 + eV<<3
	KP = *(*int64)(unsafe.Add(a, uint32(ajz)))
	if uint64(auI) < uint64(KP) {
		goto Jn
	}
	uP = auI
Jo:
	if eV != 0 {
		goto Jp
	}
	*(*int64)(unsafe.Add(a, uint32(d)+1088)) = uP
	ajB = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if ajB == 0 {
		goto Jl
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = ajB - 1
	be9 = *(*int64)(unsafe.Add(a, uint32(d)+64))
	KQ = be9
Jq:
	auJ = 9223372036854775807
	uQ = uP - KQ
	if uint64(auJ) <= uint64(uQ) {
		goto Jr
	}
	auK = uQ
Js:
	if 0 < uQ {
		goto Jt
	}
	auL = uQ
Ju:
	if uint64(KQ) < uint64(uP) {
		goto Jv
	}
	KR = auL
Jw:
	ajC = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if ajC != 0 {
		goto Jx
	}
Jy:
	*(*int64)(unsafe.Add(a, uint32(ajz))) = 0
	ajE = d + eV<<3
	bfb = *(*int64)(unsafe.Add(a, uint32(ajE)+1104))
	*(*int64)(unsafe.Add(a, uint32(ajE)+1104)) = bfb + KR
	m.G0 = mc + 16
	goto Jk
Jn:
	aZo = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(aZo)
	uP = KP
	goto Jo
Jp:
	ajA = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if ajA == 0 {
		goto Jm
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = ajA - 1
	KQ = KP
	goto Jq
Jr:
	auK = auJ
	goto Js
Jt:
	auL = int64(-9223372036854775807 - 1)
	goto Ju
Jv:
	KR = auK
	goto Jw
Jx:
	aZp = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ajD = aZp + ajC*2176 + eV<<3 - 2072
	bfa = *(*int64)(unsafe.Add(a, uint32(ajD)))
	*(*int64)(unsafe.Add(a, uint32(ajD))) = bfa + KR
	goto Jy
Jz:
	aZE = m.G0
	du = aZE - 16
	m.G0 = du
	ajO = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if ajO == 0 {
		goto JA
	}
	aZH = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	aZI = int32(*(*uint8)(unsafe.Add(a, uint32(aZH+ajO-1))))
	m.StepsLeft = b - 1
	aZJ = Fn914(m, 25349928, du)
	a = m.M
	b = m.StepsLeft
	bfe = int64(*(*int32)(unsafe.Add(a, uint32(du)+8)))
	bff = *(*int64)(unsafe.Add(a, uint32(du)))
	KS = bfe + bff*1000000000
	ajP = 127
	mg = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if aZI == ajP {
		goto JB
	}
	if mg == 0 {
		ajQ = ajP
		goto fe
	}
	aZK = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	Fw = int32(*(*uint8)(unsafe.Add(a, uint32(aZK+mg-1))))
	if 127 <= uint32(Fw) {
		ajQ = Fw
		goto fe
	}
	auM = *(*int64)(unsafe.Add(a, uint32(d - -64 + Fw<<3)))
	if uint64(auM) <= uint64(KS) {
		goto JC
	}
	aZL = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(aZL)
	r6 = mg
	uR = auM
b5:
	aZM = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	*(*uint8)(unsafe.Add(a, uint32(aZM+r6))) = uint8(hg)
	aZN = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = aZN + 1
	if 127 <= uint32(hg) {
		goto JD
	}
	*(*int64)(unsafe.Add(a, uint32(d+hg<<3)+64)) = uR
	m.G0 = du + 16
	*(*int64)(unsafe.Add(a, uint32(e)+1664)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+1660)) = -1
	ajR = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+1672)) = uint8(ajR)
	aZO = 259
	*(*uint16)(unsafe.Add(a, uint32(e)+1677)) = uint16(aZO)
	aZP = 4
	*(*uint8)(unsafe.Add(a, uint32(e)+1676)) = uint8(aZP)
	*(*int32)(unsafe.Add(a, uint32(e)+1652)) = 25400140
	aZQ = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(e)+1656)) = aZQ
	ajS = *(*int32)(unsafe.Add(a, uint32(k)+3552))
	if ajS == ajR {
		goto ff
	}
	mh = ajS
JE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ajT = *(*int32)(unsafe.Add(a, uint32(mh)+1816))
	ajU = mh + 1816
	if ajT != ajU {
		goto JF
	}
JG:
	Fy = *(*int32)(unsafe.Add(a, uint32(mh)+192))
	if Fy == 0 {
		goto ff
	}
	aZ0 = *(*int32)(unsafe.Add(a, uint32(mh)+196))
	aZ1 = *(*int32)(unsafe.Add(a, uint32(Fy)+196))
	if aZ0 == aZ1 {
		mh = Fy
		goto JE
	}
ff:
	ajW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	ajX = k + 6312
	if ajW != ajX {
		goto JH
	}
JI:
	ajZ = *(*int32)(unsafe.Add(a, uint32(k)+2388))
	if ajZ != 0 {
		goto JJ
	}
	aj0 = 127
JK:
	hj = aj0 & 255
	a0d = m.G0
	mi = a0d - 16
	m.G0 = mi
	m.StepsLeft = b - 1
	a0e = Fn914(m, 25349928, mi)
	a = m.M
	b = m.StepsLeft
	if uint32(hj) < 127 {
		goto JL
	}
	m.StepsLeft = b - 1
	Fn10874(m, hj, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Jh:
	m.StepsLeft = b - 1
	Fn10874(m, me, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	m.G0 = md + 16
	goto Jz
Jd:
	hg = 127
	goto b4
Je:
	aZv = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	aZw = int32(*(*uint8)(unsafe.Add(a, uint32(aZv+ajI-1))))
	ajJ = aZw
	goto Jf
Ji:
	m.StepsLeft = b - 1
	Fn10874(m, mf, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
JD:
	m.StepsLeft = b - 1
	Fn10874(m, hg, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fe:
	m.StepsLeft = b - 1
	Fn10874(m, ajQ, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
JA:
	m.StepsLeft = b - 1
	aZF = Fn914(m, 25349928, du)
	a = m.M
	b = m.StepsLeft
	bfc = int64(*(*int32)(unsafe.Add(a, uint32(du)+8)))
	bfd = *(*int64)(unsafe.Add(a, uint32(du)))
	aZG = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	r6 = aZG
	uR = bfc + bfd*1000000000
	goto b5
JB:
	r6 = mg
	uR = KS
	goto b5
JC:
	r6 = mg
	uR = KS
	goto b5
JF:
	Fx = ajT
JM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = Fx - 4
	aZR = *(*int32)(unsafe.Add(a, uint32(hh)))
	aZS = *(*int32)(unsafe.Add(a, uint32(aZR)+20))
	m.StepsLeft = b - 1
	aZT = m.T0[aZS].(func(*base.Module, int32) int32)(m, hh)
	a = m.M
	b = m.StepsLeft
	if aZT != 0 {
		goto JN
	}
JO:
	aZX = *(*int32)(unsafe.Add(a, uint32(hh)))
	aZY = *(*int32)(unsafe.Add(a, uint32(aZX)+8))
	m.StepsLeft = b - 1
	aZZ = m.T0[aZY].(func(*base.Module, int32, int32, int32) int32)(m, hh, e+1652, 1)
	a = m.M
	b = m.StepsLeft
	ajV = *(*int32)(unsafe.Add(a, uint32(Fx)))
	if ajV != ajU {
		Fx = ajV
		goto JM
	}
	goto JG
JN:
	aZU = *(*int32)(unsafe.Add(a, uint32(hh)))
	aZV = *(*int32)(unsafe.Add(a, uint32(aZU)+16))
	m.StepsLeft = b - 1
	aZW = m.T0[aZV].(func(*base.Module, int32, int32) int32)(m, hh, 0)
	a = m.M
	b = m.StepsLeft
	goto JO
JH:
	Fz = ajW
JP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = Fz - 4
	aZ2 = *(*int32)(unsafe.Add(a, uint32(hi)))
	aZ3 = *(*int32)(unsafe.Add(a, uint32(aZ2)+20))
	m.StepsLeft = b - 1
	aZ4 = m.T0[aZ3].(func(*base.Module, int32) int32)(m, hi)
	a = m.M
	b = m.StepsLeft
	if aZ4 != 0 {
		goto JQ
	}
JR:
	aZ8 = *(*int32)(unsafe.Add(a, uint32(hi)))
	aZ9 = *(*int32)(unsafe.Add(a, uint32(aZ8)+8))
	m.StepsLeft = b - 1
	a0a = m.T0[aZ9].(func(*base.Module, int32, int32, int32) int32)(m, hi, e+1652, 1)
	a = m.M
	b = m.StepsLeft
	ajY = *(*int32)(unsafe.Add(a, uint32(Fz)))
	if ajY != ajX {
		Fz = ajY
		goto JP
	}
	goto JI
JQ:
	aZ5 = *(*int32)(unsafe.Add(a, uint32(hi)))
	aZ6 = *(*int32)(unsafe.Add(a, uint32(aZ5)+16))
	m.StepsLeft = b - 1
	aZ7 = m.T0[aZ6].(func(*base.Module, int32, int32) int32)(m, hi, 0)
	a = m.M
	b = m.StepsLeft
	goto JR
JJ:
	a0b = *(*int32)(unsafe.Add(a, uint32(k)+2384))
	a0c = int32(*(*uint8)(unsafe.Add(a, uint32(a0b+ajZ-1))))
	aj0 = a0c
	goto JK
JS:
	a0h = *(*int32)(unsafe.Add(a, uint32(k)+2388))
	if a0h != 0 {
		goto R
	}
	aj9 = *(*int32)(unsafe.Add(a, uint32(k)+2404))
	if aj9 == 0 {
		goto R
	}
	a0i = *(*int32)(unsafe.Add(a, uint32(k)+2400))
	a0j = int32(*(*uint8)(unsafe.Add(a, uint32(a0i+aj9-1))))
	if a0j != 128 {
		goto R
	}
	a0k = m.G0
	a6 = a0k - 16
	m.G0 = a6
	aka = *(*int32)(unsafe.Add(a, uint32(d)+2260))
	if aka != 0 {
		goto JT
	}
	akd = 0
	m.StepsLeft = b - 1
	Fn10874(m, akd, akd)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
JU:
	aj8 = 0
	m.StepsLeft = b - 1
	Fn10874(m, aj8, aj8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
JV:
	aj7 = 0
	m.StepsLeft = b - 1
	Fn10874(m, aj7, aj7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
JL:
	bfg = int64(*(*int32)(unsafe.Add(a, uint32(mi)+8)))
	bfh = *(*int64)(unsafe.Add(a, uint32(mi)))
	auN = bfg + bfh*1000000000
	aj1 = d - -64 + hj<<3
	KT = *(*int64)(unsafe.Add(a, uint32(aj1)))
	if uint64(auN) < uint64(KT) {
		goto JW
	}
	uS = auN
JX:
	if hj != 0 {
		goto JY
	}
	*(*int64)(unsafe.Add(a, uint32(d)+1088)) = uS
	aj3 = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if aj3 == 0 {
		goto JU
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = aj3 - 1
	bfi = *(*int64)(unsafe.Add(a, uint32(d)+64))
	KU = bfi
JZ:
	auO = 9223372036854775807
	uT = uS - KU
	if uint64(auO) <= uint64(uT) {
		goto J0
	}
	auP = uT
J1:
	if 0 < uT {
		goto J2
	}
	auQ = uT
J3:
	if uint64(KU) < uint64(uS) {
		goto J4
	}
	KV = auQ
J5:
	aj4 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if aj4 != 0 {
		goto J6
	}
J7:
	*(*int64)(unsafe.Add(a, uint32(aj1))) = 0
	aj6 = d + hj<<3
	bfk = *(*int64)(unsafe.Add(a, uint32(aj6)+1104))
	*(*int64)(unsafe.Add(a, uint32(aj6)+1104)) = bfk + KV
	m.G0 = mi + 16
	goto JS
JW:
	a0f = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(a0f)
	uS = KT
	goto JX
JY:
	aj2 = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if aj2 == 0 {
		goto JV
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = aj2 - 1
	KU = KT
	goto JZ
J0:
	auP = auO
	goto J1
J2:
	auQ = int64(-9223372036854775807 - 1)
	goto J3
J4:
	KV = auP
	goto J5
J6:
	a0g = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aj5 = a0g + aj4*2176 + hj<<3 - 2072
	bfj = *(*int64)(unsafe.Add(a, uint32(aj5)))
	*(*int64)(unsafe.Add(a, uint32(aj5))) = bfj + KV
	goto J7
fg:
	m.StepsLeft = b - 1
	Fn10874(m, ake, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
JT:
	FA = aka - 1
	*(*int32)(unsafe.Add(a, uint32(d)+2260)) = FA
	if FA == 0 {
		goto fh
	}
	FB = FA
J8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0l = *(*int32)(unsafe.Add(a, uint32(d)+2256))
	FC = int32(*(*uint8)(unsafe.Add(a, uint32(a0l+FB-1))))
	if uint32((FC-127)&255) < 2 {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2260)) = FB - 1
	if FC != 0 {
		goto J9
	}
	auR = *(*int64)(unsafe.Add(a, uint32(d)+1088))
	m.StepsLeft = b - 1
	a0m = Fn914(m, 25349928, a6)
	a = m.M
	b = m.StepsLeft
	bfl = *(*int64)(unsafe.Add(a, uint32(d)+1096))
	auS = 9223372036854775807
	bfm = int64(*(*int32)(unsafe.Add(a, uint32(a6)+8)))
	bfn = *(*int64)(unsafe.Add(a, uint32(a6)))
	auT = bfm + bfn*1000000000
	uU = auT - auR
	if uint64(auS) <= uint64(uU) {
		goto Ka
	}
	auU = uU
Kb:
	if 0 < uU {
		goto Kc
	}
	auV = uU
Kd:
	if uint64(auR) < uint64(auT) {
		goto Ke
	}
	auW = auV
Kf:
	*(*int64)(unsafe.Add(a, uint32(d)+1096)) = bfl + auW
	akb = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if akb == 0 {
		goto Kg
	}
	a0p = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	a0q = int32(*(*uint8)(unsafe.Add(a, uint32(a0p+akb-1))))
	m.StepsLeft = b - 1
	a0r = Fn914(m, 25349928, a6)
	a = m.M
	b = m.StepsLeft
	bfq = int64(*(*int32)(unsafe.Add(a, uint32(a6)+8)))
	bfr = *(*int64)(unsafe.Add(a, uint32(a6)))
	KW = bfq + bfr*1000000000
	mj = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if a0q == 127 {
		goto Kh
	}
	if mj == 0 {
		goto Ki
	}
	a0s = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	FD = int32(*(*uint8)(unsafe.Add(a, uint32(a0s+mj-1))))
	if 127 <= uint32(FD) {
		ake = FD
		goto fg
	}
	auX = *(*int64)(unsafe.Add(a, uint32(d - -64 + FD<<3)))
	if uint64(auX) <= uint64(KW) {
		goto Kj
	}
	a0t = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(a0t)
	r7 = mj
	uV = auX
b6:
	a0u = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	a0v = 0
	*(*uint8)(unsafe.Add(a, uint32(a0u+r7))) = uint8(a0v)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = uV
	a0w = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = a0w + 1
Kk:
	akc = *(*int32)(unsafe.Add(a, uint32(d)+2260))
	if akc != 0 {
		FB = akc
		goto J8
	}
fh:
	m.G0 = a6 + 16
	goto R
J9:
	m.StepsLeft = b - 1
	Fn3730(m, d, FC)
	a = m.M
	b = m.StepsLeft
	goto Kk
Ka:
	auU = auS
	goto Kb
Kc:
	auV = int64(-9223372036854775807 - 1)
	goto Kd
Ke:
	auW = auU
	goto Kf
Kg:
	m.StepsLeft = b - 1
	a0n = Fn914(m, 25349928, a6)
	a = m.M
	b = m.StepsLeft
	bfo = int64(*(*int32)(unsafe.Add(a, uint32(a6)+8)))
	bfp = *(*int64)(unsafe.Add(a, uint32(a6)))
	a0o = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	r7 = a0o
	uV = bfo + bfp*1000000000
	goto b6
Kh:
	r7 = mj
	uV = KW
	goto b6
Ki:
	ake = 127
	goto fg
Kj:
	r7 = mj
	uV = KW
	goto b6
b7:
	a99 = 1
	*(*uint8)(unsafe.Add(a, uint32(ao)+3270)) = uint8(a99)
	baa = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(ao)+3271)) = uint8(baa)
	*(*int32)(unsafe.Add(a, uint32(m7)+16)) = m8
	bS = ao + 2424
	m9 = *(*int32)(unsafe.Add(a, uint32(ao)+2428))
	if uint32(m9) <= uint32(ca) {
		goto Kl
	}
Km:
	are = 8
	I2 = e + are
	baf = m.G0
	tc = baf - 16
	m.G0 = tc
	bag = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	arf = Fn918(m, bag, 1, tc+are)
	a = m.M
	b = m.StepsLeft
	if arf != 0 {
		goto Kn
	}
	*(*int32)(unsafe.Add(a, uint32(I2)+12)) = 0
	avt = *(*int64)(unsafe.Add(a, uint32(tc)+8))
	avu = 1000000000
	avv = base.I64_div_u_s(avt, avu)
	*(*int64)(unsafe.Add(a, uint32(I2))) = avv
	bgb = avt - avv*avu
	*(*uint32)(unsafe.Add(a, uint32(I2)+8)) = uint32(bgb)
Ko:
	m.G0 = tc + 16
	arg = *(*int32)(unsafe.Add(a, uint32(ao)+2428))
	if uint32(arg) <= uint32(ca) {
		goto Kp
	}
	bai = *(*int32)(unsafe.Add(a, uint32(bS)))
	arh = bai + ca<<3
	bgc = *(*int64)(unsafe.Add(a, uint32(arh)))
	avw = 9223372036854775807
	bgd = int64(*(*int32)(unsafe.Add(a, uint32(e)+16)))
	bge = *(*int64)(unsafe.Add(a, uint32(e)+8))
	avx = 1000000000
	avy = bgd + bge*avx
	avz = KC*avx + KB
	vf = avy - avz
	if uint64(avw) <= uint64(vf) {
		goto Kq
	}
	avA = vf
Kr:
	if 0 < vf {
		goto Ks
	}
	avB = vf
Kt:
	if uint64(avz) < uint64(avy) {
		goto Ku
	}
	avC = avB
Kv:
	*(*int64)(unsafe.Add(a, uint32(arh))) = bgc + avC
Kw:
	m.G0 = e + 1680
	m.StepsLeft = b
	return 1
Kx:
	a97 = m.G0
	s7 = a97 - 16
	m.G0 = s7
	*(*int32)(unsafe.Add(a, uint32(s7)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(s7))) = IL
	m.StepsLeft = b - 1
	a98 = Fn10873(m, 8584077, s7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a98
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
Jc:
	a0y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a0y != 0 {
		goto Ky
	}
Kz:
	a0U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1104)))
	if a0U == 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(e)+976)) = 25404524
	a0V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1080)))
	if 3 <= uint32(a0V) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+976)) = 25400100
	a0W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+988)))
	if a0W != 0 {
		goto b8
	}
	FF = *(*int32)(unsafe.Add(a, uint32(e)+980))
	FG = e + 980
	if FF == FG {
		goto b8
	}
	a0X = *(*int32)(unsafe.Add(a, uint32(e)+984))
	*(*int32)(unsafe.Add(a, uint32(a0X))) = FF
	a0Y = *(*int32)(unsafe.Add(a, uint32(e)+984))
	*(*int32)(unsafe.Add(a, uint32(FF)+4)) = a0Y
	*(*int32)(unsafe.Add(a, uint32(e)+984)) = FG
	*(*int32)(unsafe.Add(a, uint32(e)+980)) = FG
b8:
	a0Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+968)))
	if a0Z == 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(e)+840)) = 25404524
	a00 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+944)))
	if 2 < uint32(a00) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+840)) = 25400100
	a01 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+852)))
	if a01 != 0 {
		goto b9
	}
	FH = *(*int32)(unsafe.Add(a, uint32(e)+844))
	FI = e + 844
	if FH == FI {
		goto b9
	}
	a02 = *(*int32)(unsafe.Add(a, uint32(e)+848))
	*(*int32)(unsafe.Add(a, uint32(a02))) = FH
	a03 = *(*int32)(unsafe.Add(a, uint32(e)+848))
	*(*int32)(unsafe.Add(a, uint32(FH)+4)) = a03
	*(*int32)(unsafe.Add(a, uint32(e)+848)) = FI
	*(*int32)(unsafe.Add(a, uint32(e)+844)) = FI
b9:
	a04 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+832)))
	if a04 == 0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(e)+704)) = 25404524
	a05 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+808)))
	if 2 < uint32(a05) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+704)) = 25400100
	a06 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+716)))
	if a06 != 0 {
		goto ca
	}
	FJ = *(*int32)(unsafe.Add(a, uint32(e)+708))
	FK = e + 708
	if FJ == FK {
		goto ca
	}
	a07 = *(*int32)(unsafe.Add(a, uint32(e)+712))
	*(*int32)(unsafe.Add(a, uint32(a07))) = FJ
	a08 = *(*int32)(unsafe.Add(a, uint32(e)+712))
	*(*int32)(unsafe.Add(a, uint32(FJ)+4)) = a08
	*(*int32)(unsafe.Add(a, uint32(e)+712)) = FK
	*(*int32)(unsafe.Add(a, uint32(e)+708)) = FK
ca:
	a09 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+696)))
	if a09 == 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(e)+568)) = 25404524
	a1a = int32(*(*uint8)(unsafe.Add(a, uint32(e)+672)))
	if 2 < uint32(a1a) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+568)) = 25400100
	a1b = int32(*(*uint8)(unsafe.Add(a, uint32(e)+580)))
	if a1b != 0 {
		goto cb
	}
	FL = *(*int32)(unsafe.Add(a, uint32(e)+572))
	FM = e + 572
	if FL == FM {
		goto cb
	}
	a1c = *(*int32)(unsafe.Add(a, uint32(e)+576))
	*(*int32)(unsafe.Add(a, uint32(a1c))) = FL
	a1d = *(*int32)(unsafe.Add(a, uint32(e)+576))
	*(*int32)(unsafe.Add(a, uint32(FL)+4)) = a1d
	*(*int32)(unsafe.Add(a, uint32(e)+576)) = FM
	*(*int32)(unsafe.Add(a, uint32(e)+572)) = FM
cb:
	a1e = int32(*(*uint8)(unsafe.Add(a, uint32(e)+560)))
	if a1e == 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(e)+432)) = 25404524
	a1f = int32(*(*uint8)(unsafe.Add(a, uint32(e)+536)))
	if 2 < uint32(a1f) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+432)) = 25400100
	a1g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+444)))
	if a1g != 0 {
		goto cc
	}
	FN = *(*int32)(unsafe.Add(a, uint32(e)+436))
	FO = e + 436
	if FN == FO {
		goto cc
	}
	a1h = *(*int32)(unsafe.Add(a, uint32(e)+440))
	*(*int32)(unsafe.Add(a, uint32(a1h))) = FN
	a1i = *(*int32)(unsafe.Add(a, uint32(e)+440))
	*(*int32)(unsafe.Add(a, uint32(FN)+4)) = a1i
	*(*int32)(unsafe.Add(a, uint32(e)+440)) = FO
	*(*int32)(unsafe.Add(a, uint32(e)+436)) = FO
cc:
	a1j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+424)))
	if a1j == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(e)+296)) = 25404524
	a1k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+400)))
	if 2 < uint32(a1k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+296)) = 25400100
	a1l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+308)))
	if a1l != 0 {
		goto cd
	}
	FP = *(*int32)(unsafe.Add(a, uint32(e)+300))
	FQ = e + 300
	if FP == FQ {
		goto cd
	}
	a1m = *(*int32)(unsafe.Add(a, uint32(e)+304))
	*(*int32)(unsafe.Add(a, uint32(a1m))) = FP
	a1n = *(*int32)(unsafe.Add(a, uint32(e)+304))
	*(*int32)(unsafe.Add(a, uint32(FP)+4)) = a1n
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = FQ
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = FQ
cd:
	a1o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+288)))
	if a1o == 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = 25404524
	a1p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+264)))
	if 2 < uint32(a1p) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = 25400100
	a1q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+172)))
	if a1q != 0 {
		goto ce
	}
	FR = *(*int32)(unsafe.Add(a, uint32(e)+164))
	FS = e + 164
	if FR == FS {
		goto ce
	}
	a1r = *(*int32)(unsafe.Add(a, uint32(e)+168))
	*(*int32)(unsafe.Add(a, uint32(a1r))) = FR
	a1s = *(*int32)(unsafe.Add(a, uint32(e)+168))
	*(*int32)(unsafe.Add(a, uint32(FR)+4)) = a1s
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = FS
	*(*int32)(unsafe.Add(a, uint32(e)+164)) = FS
ce:
	a1t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+152)))
	if a1t == 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 25404524
	a1u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+128)))
	if 2 < uint32(a1u) {
		goto s
	}
	a1v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if a1v != 0 {
		goto cf
	}
	FT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if FT == e+28 {
		goto cf
	}
	a1w = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(a1w))) = FT
	a1x = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(FT)+4)) = a1x
cf:
	akp = *(*int32)(unsafe.Add(a, uint32(e)+1124))
	if E7 != akp {
		goto KA
	}
KB:
	*(*int32)(unsafe.Add(a, uint32(e)+1200)) = 25404164
	S = *(*int32)(unsafe.Add(a, uint32(e)+1216))
	a1y = *(*int32)(unsafe.Add(a, uint32(e)+1268))
	a1z = m.G0
	eX = a1z - 32
	m.G0 = eX
	ml = S + 144
	FU = *(*int32)(unsafe.Add(a, uint32(S)+2388))
	if FU == 0 {
		goto fi
	}
	a1A = *(*int32)(unsafe.Add(a, uint32(S)+2384))
	a1B = int32(*(*uint8)(unsafe.Add(a, uint32(a1A+FU-1))))
	if a1B != 0 {
		goto fi
	}
	akq = FU
KC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1C = *(*int32)(unsafe.Add(a, uint32(S)+2400))
	a1D = *(*int32)(unsafe.Add(a, uint32(S)+2404))
	a1E = *(*int32)(unsafe.Add(a, uint32(S)+2384))
	akr = 1
	aks = int32(*(*uint8)(unsafe.Add(a, uint32(a1E+akq-akr))))
	*(*uint8)(unsafe.Add(a, uint32(a1C+a1D))) = uint8(aks)
	a1F = *(*int32)(unsafe.Add(a, uint32(S)+2404))
	*(*int32)(unsafe.Add(a, uint32(S)+2404)) = a1F + akr
	m.StepsLeft = b - 1
	Fn3729(m, ml, aks)
	a = m.M
	b = m.StepsLeft
	akt = *(*int32)(unsafe.Add(a, uint32(S)+2388))
	if akt != 0 {
		akq = akt
		goto KC
	}
	a1G = *(*int32)(unsafe.Add(a, uint32(S)+2400))
	a1H = *(*int32)(unsafe.Add(a, uint32(S)+2404))
	a1I = 128
	*(*uint8)(unsafe.Add(a, uint32(a1G+a1H))) = uint8(a1I)
	a1J = *(*int32)(unsafe.Add(a, uint32(S)+2404))
	*(*int32)(unsafe.Add(a, uint32(S)+2404)) = a1J + 1
fi:
	m.StepsLeft = b - 1
	a1K = Fn3718(m, ml, 19)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3730(m, ml, a1K)
	a = m.M
	b = m.StepsLeft
	uX = 0
	*(*int64)(unsafe.Add(a, uint32(eX)+24)) = uX
	*(*int64)(unsafe.Add(a, uint32(eX)+16)) = uX
	*(*int64)(unsafe.Add(a, uint32(eX))) = uX
	*(*int64)(unsafe.Add(a, uint32(eX)+8)) = uX
	m.StepsLeft = b - 1
	a1L = Fn3478(m, e+1200, a1y, eX)
	a = m.M
	b = m.StepsLeft
	aku = *(*int32)(unsafe.Add(a, uint32(S)+2388))
	if aku != 0 {
		goto KD
	}
	akv = 127
KE:
	m.StepsLeft = b - 1
	Fn3729(m, ml, akv&255)
	a = m.M
	b = m.StepsLeft
	a1O = *(*int32)(unsafe.Add(a, uint32(S)+2388))
	if a1O != 0 {
		goto cg
	}
	akw = *(*int32)(unsafe.Add(a, uint32(S)+2404))
	if akw == 0 {
		goto cg
	}
	a1P = *(*int32)(unsafe.Add(a, uint32(S)+2400))
	a1Q = int32(*(*uint8)(unsafe.Add(a, uint32(a1P+akw-1))))
	if a1Q != 128 {
		goto cg
	}
	m.StepsLeft = b - 1
	Fn3731(m, ml)
	a = m.M
	b = m.StepsLeft
cg:
	m.G0 = eX + 32
	a1R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1212)))
	if a1R != 0 {
		goto fj
	}
	FV = *(*int32)(unsafe.Add(a, uint32(e)+1204))
	if FV == Fb {
		goto fj
	}
	a1S = *(*int32)(unsafe.Add(a, uint32(e)+1208))
	*(*int32)(unsafe.Add(a, uint32(a1S))) = FV
	a1T = *(*int32)(unsafe.Add(a, uint32(e)+1208))
	*(*int32)(unsafe.Add(a, uint32(FV)+4)) = a1T
fj:
	*(*int32)(unsafe.Add(a, uint32(e)+1272)) = 25404164
	T = *(*int32)(unsafe.Add(a, uint32(e)+1288))
	a1U = *(*int32)(unsafe.Add(a, uint32(e)+1340))
	a1V = m.G0
	eY = a1V - 32
	m.G0 = eY
	mm = T + 144
	FW = *(*int32)(unsafe.Add(a, uint32(T)+2388))
	if FW == 0 {
		goto fk
	}
	a1W = *(*int32)(unsafe.Add(a, uint32(T)+2384))
	a1X = int32(*(*uint8)(unsafe.Add(a, uint32(a1W+FW-1))))
	if a1X != 0 {
		goto fk
	}
	akx = FW
KF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1Y = *(*int32)(unsafe.Add(a, uint32(T)+2400))
	a1Z = *(*int32)(unsafe.Add(a, uint32(T)+2404))
	a10 = *(*int32)(unsafe.Add(a, uint32(T)+2384))
	aky = 1
	akz = int32(*(*uint8)(unsafe.Add(a, uint32(a10+akx-aky))))
	*(*uint8)(unsafe.Add(a, uint32(a1Y+a1Z))) = uint8(akz)
	a11 = *(*int32)(unsafe.Add(a, uint32(T)+2404))
	*(*int32)(unsafe.Add(a, uint32(T)+2404)) = a11 + aky
	m.StepsLeft = b - 1
	Fn3729(m, mm, akz)
	a = m.M
	b = m.StepsLeft
	akA = *(*int32)(unsafe.Add(a, uint32(T)+2388))
	if akA != 0 {
		akx = akA
		goto KF
	}
	a12 = *(*int32)(unsafe.Add(a, uint32(T)+2400))
	a13 = *(*int32)(unsafe.Add(a, uint32(T)+2404))
	a14 = 128
	*(*uint8)(unsafe.Add(a, uint32(a12+a13))) = uint8(a14)
	a15 = *(*int32)(unsafe.Add(a, uint32(T)+2404))
	*(*int32)(unsafe.Add(a, uint32(T)+2404)) = a15 + 1
fk:
	m.StepsLeft = b - 1
	a16 = Fn3718(m, mm, 19)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3730(m, mm, a16)
	a = m.M
	b = m.StepsLeft
	uY = 0
	*(*int64)(unsafe.Add(a, uint32(eY)+24)) = uY
	*(*int64)(unsafe.Add(a, uint32(eY)+16)) = uY
	*(*int64)(unsafe.Add(a, uint32(eY))) = uY
	*(*int64)(unsafe.Add(a, uint32(eY)+8)) = uY
	m.StepsLeft = b - 1
	a17 = Fn3478(m, e+1272, a1U, eY)
	a = m.M
	b = m.StepsLeft
	akB = *(*int32)(unsafe.Add(a, uint32(T)+2388))
	if akB != 0 {
		goto KG
	}
	akC = 127
KH:
	m.StepsLeft = b - 1
	Fn3729(m, mm, akC&255)
	a = m.M
	b = m.StepsLeft
	a2a = *(*int32)(unsafe.Add(a, uint32(T)+2388))
	if a2a != 0 {
		goto ch
	}
	akD = *(*int32)(unsafe.Add(a, uint32(T)+2404))
	if akD == 0 {
		goto ch
	}
	a2b = *(*int32)(unsafe.Add(a, uint32(T)+2400))
	a2c = int32(*(*uint8)(unsafe.Add(a, uint32(a2b+akD-1))))
	if a2c != 128 {
		goto ch
	}
	m.StepsLeft = b - 1
	Fn3731(m, mm)
	a = m.M
	b = m.StepsLeft
ch:
	m.G0 = eY + 32
	a2d = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1284)))
	if a2d != 0 {
		goto fl
	}
	FX = *(*int32)(unsafe.Add(a, uint32(e)+1276))
	if FX == Fa {
		goto fl
	}
	a2e = *(*int32)(unsafe.Add(a, uint32(e)+1280))
	*(*int32)(unsafe.Add(a, uint32(a2e))) = FX
	a2f = *(*int32)(unsafe.Add(a, uint32(e)+1280))
	*(*int32)(unsafe.Add(a, uint32(FX)+4)) = a2f
fl:
	*(*int32)(unsafe.Add(a, uint32(e)+1344)) = 25404164
	U = *(*int32)(unsafe.Add(a, uint32(e)+1360))
	a2g = *(*int32)(unsafe.Add(a, uint32(e)+1412))
	a2h = m.G0
	eZ = a2h - 32
	m.G0 = eZ
	mn = U + 144
	FY = *(*int32)(unsafe.Add(a, uint32(U)+2388))
	if FY == 0 {
		goto fm
	}
	a2i = *(*int32)(unsafe.Add(a, uint32(U)+2384))
	a2j = int32(*(*uint8)(unsafe.Add(a, uint32(a2i+FY-1))))
	if a2j != 0 {
		goto fm
	}
	akE = FY
KI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2k = *(*int32)(unsafe.Add(a, uint32(U)+2400))
	a2l = *(*int32)(unsafe.Add(a, uint32(U)+2404))
	a2m = *(*int32)(unsafe.Add(a, uint32(U)+2384))
	akF = 1
	akG = int32(*(*uint8)(unsafe.Add(a, uint32(a2m+akE-akF))))
	*(*uint8)(unsafe.Add(a, uint32(a2k+a2l))) = uint8(akG)
	a2n = *(*int32)(unsafe.Add(a, uint32(U)+2404))
	*(*int32)(unsafe.Add(a, uint32(U)+2404)) = a2n + akF
	m.StepsLeft = b - 1
	Fn3729(m, mn, akG)
	a = m.M
	b = m.StepsLeft
	akH = *(*int32)(unsafe.Add(a, uint32(U)+2388))
	if akH != 0 {
		akE = akH
		goto KI
	}
	a2o = *(*int32)(unsafe.Add(a, uint32(U)+2400))
	a2p = *(*int32)(unsafe.Add(a, uint32(U)+2404))
	a2q = 128
	*(*uint8)(unsafe.Add(a, uint32(a2o+a2p))) = uint8(a2q)
	a2r = *(*int32)(unsafe.Add(a, uint32(U)+2404))
	*(*int32)(unsafe.Add(a, uint32(U)+2404)) = a2r + 1
fm:
	m.StepsLeft = b - 1
	a2s = Fn3718(m, mn, 19)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3730(m, mn, a2s)
	a = m.M
	b = m.StepsLeft
	uZ = 0
	*(*int64)(unsafe.Add(a, uint32(eZ)+24)) = uZ
	*(*int64)(unsafe.Add(a, uint32(eZ)+16)) = uZ
	*(*int64)(unsafe.Add(a, uint32(eZ))) = uZ
	*(*int64)(unsafe.Add(a, uint32(eZ)+8)) = uZ
	m.StepsLeft = b - 1
	a2t = Fn3478(m, e+1344, a2g, eZ)
	a = m.M
	b = m.StepsLeft
	akI = *(*int32)(unsafe.Add(a, uint32(U)+2388))
	if akI != 0 {
		goto KJ
	}
	akJ = 127
KK:
	m.StepsLeft = b - 1
	Fn3729(m, mn, akJ&255)
	a = m.M
	b = m.StepsLeft
	a2w = *(*int32)(unsafe.Add(a, uint32(U)+2388))
	if a2w != 0 {
		goto ci
	}
	akK = *(*int32)(unsafe.Add(a, uint32(U)+2404))
	if akK == 0 {
		goto ci
	}
	a2x = *(*int32)(unsafe.Add(a, uint32(U)+2400))
	a2y = int32(*(*uint8)(unsafe.Add(a, uint32(a2x+akK-1))))
	if a2y != 128 {
		goto ci
	}
	m.StepsLeft = b - 1
	Fn3731(m, mn)
	a = m.M
	b = m.StepsLeft
ci:
	m.G0 = eZ + 32
	a2z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1356)))
	if a2z != 0 {
		goto fn
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(e)+1348))
	if FZ == E8 {
		goto fn
	}
	a2A = *(*int32)(unsafe.Add(a, uint32(e)+1352))
	*(*int32)(unsafe.Add(a, uint32(a2A))) = FZ
	a2B = *(*int32)(unsafe.Add(a, uint32(e)+1352))
	*(*int32)(unsafe.Add(a, uint32(FZ)+4)) = a2B
fn:
	*(*int32)(unsafe.Add(a, uint32(e)+1416)) = 25404164
	V = *(*int32)(unsafe.Add(a, uint32(e)+1432))
	a2C = *(*int32)(unsafe.Add(a, uint32(e)+1484))
	a2D = m.G0
	e0 = a2D - 32
	m.G0 = e0
	mo = V + 144
	F0 = *(*int32)(unsafe.Add(a, uint32(V)+2388))
	if F0 == 0 {
		goto fo
	}
	a2E = *(*int32)(unsafe.Add(a, uint32(V)+2384))
	a2F = int32(*(*uint8)(unsafe.Add(a, uint32(a2E+F0-1))))
	if a2F != 0 {
		goto fo
	}
	akL = F0
KL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2G = *(*int32)(unsafe.Add(a, uint32(V)+2400))
	a2H = *(*int32)(unsafe.Add(a, uint32(V)+2404))
	a2I = *(*int32)(unsafe.Add(a, uint32(V)+2384))
	akM = 1
	akN = int32(*(*uint8)(unsafe.Add(a, uint32(a2I+akL-akM))))
	*(*uint8)(unsafe.Add(a, uint32(a2G+a2H))) = uint8(akN)
	a2J = *(*int32)(unsafe.Add(a, uint32(V)+2404))
	*(*int32)(unsafe.Add(a, uint32(V)+2404)) = a2J + akM
	m.StepsLeft = b - 1
	Fn3729(m, mo, akN)
	a = m.M
	b = m.StepsLeft
	akO = *(*int32)(unsafe.Add(a, uint32(V)+2388))
	if akO != 0 {
		akL = akO
		goto KL
	}
	a2K = *(*int32)(unsafe.Add(a, uint32(V)+2400))
	a2L = *(*int32)(unsafe.Add(a, uint32(V)+2404))
	a2M = 128
	*(*uint8)(unsafe.Add(a, uint32(a2K+a2L))) = uint8(a2M)
	a2N = *(*int32)(unsafe.Add(a, uint32(V)+2404))
	*(*int32)(unsafe.Add(a, uint32(V)+2404)) = a2N + 1
fo:
	m.StepsLeft = b - 1
	a2O = Fn3718(m, mo, 19)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3730(m, mo, a2O)
	a = m.M
	b = m.StepsLeft
	u0 = 0
	*(*int64)(unsafe.Add(a, uint32(e0)+24)) = u0
	*(*int64)(unsafe.Add(a, uint32(e0)+16)) = u0
	*(*int64)(unsafe.Add(a, uint32(e0))) = u0
	*(*int64)(unsafe.Add(a, uint32(e0)+8)) = u0
	m.StepsLeft = b - 1
	a2P = Fn3478(m, e+1416, a2C, e0)
	a = m.M
	b = m.StepsLeft
	akP = *(*int32)(unsafe.Add(a, uint32(V)+2388))
	if akP != 0 {
		goto KM
	}
	akQ = 127
KN:
	m.StepsLeft = b - 1
	Fn3729(m, mo, akQ&255)
	a = m.M
	b = m.StepsLeft
	a2S = *(*int32)(unsafe.Add(a, uint32(V)+2388))
	if a2S != 0 {
		goto cj
	}
	akR = *(*int32)(unsafe.Add(a, uint32(V)+2404))
	if akR == 0 {
		goto cj
	}
	a2T = *(*int32)(unsafe.Add(a, uint32(V)+2400))
	a2U = int32(*(*uint8)(unsafe.Add(a, uint32(a2T+akR-1))))
	if a2U != 128 {
		goto cj
	}
	m.StepsLeft = b - 1
	Fn3731(m, mo)
	a = m.M
	b = m.StepsLeft
cj:
	m.G0 = e0 + 32
	a2V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1428)))
	if a2V != 0 {
		goto fp
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(e)+1420))
	if F1 == E6 {
		goto fp
	}
	a2W = *(*int32)(unsafe.Add(a, uint32(e)+1424))
	*(*int32)(unsafe.Add(a, uint32(a2W))) = F1
	a2X = *(*int32)(unsafe.Add(a, uint32(e)+1424))
	*(*int32)(unsafe.Add(a, uint32(F1)+4)) = a2X
fp:
	*(*int32)(unsafe.Add(a, uint32(e)+1488)) = 25404164
	W = *(*int32)(unsafe.Add(a, uint32(e)+1504))
	a2Y = *(*int32)(unsafe.Add(a, uint32(e)+1556))
	a2Z = m.G0
	e1 = a2Z - 32
	m.G0 = e1
	mp = W + 144
	F2 = *(*int32)(unsafe.Add(a, uint32(W)+2388))
	if F2 == 0 {
		goto fq
	}
	a20 = *(*int32)(unsafe.Add(a, uint32(W)+2384))
	a21 = int32(*(*uint8)(unsafe.Add(a, uint32(a20+F2-1))))
	if a21 != 0 {
		goto fq
	}
	akS = F2
KO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a22 = *(*int32)(unsafe.Add(a, uint32(W)+2400))
	a23 = *(*int32)(unsafe.Add(a, uint32(W)+2404))
	a24 = *(*int32)(unsafe.Add(a, uint32(W)+2384))
	akT = 1
	akU = int32(*(*uint8)(unsafe.Add(a, uint32(a24+akS-akT))))
	*(*uint8)(unsafe.Add(a, uint32(a22+a23))) = uint8(akU)
	a25 = *(*int32)(unsafe.Add(a, uint32(W)+2404))
	*(*int32)(unsafe.Add(a, uint32(W)+2404)) = a25 + akT
	m.StepsLeft = b - 1
	Fn3729(m, mp, akU)
	a = m.M
	b = m.StepsLeft
	akV = *(*int32)(unsafe.Add(a, uint32(W)+2388))
	if akV != 0 {
		akS = akV
		goto KO
	}
	a26 = *(*int32)(unsafe.Add(a, uint32(W)+2400))
	a27 = *(*int32)(unsafe.Add(a, uint32(W)+2404))
	a28 = 128
	*(*uint8)(unsafe.Add(a, uint32(a26+a27))) = uint8(a28)
	a29 = *(*int32)(unsafe.Add(a, uint32(W)+2404))
	*(*int32)(unsafe.Add(a, uint32(W)+2404)) = a29 + 1
fq:
	m.StepsLeft = b - 1
	a3a = Fn3718(m, mp, 19)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3730(m, mp, a3a)
	a = m.M
	b = m.StepsLeft
	u1 = 0
	*(*int64)(unsafe.Add(a, uint32(e1)+24)) = u1
	*(*int64)(unsafe.Add(a, uint32(e1)+16)) = u1
	*(*int64)(unsafe.Add(a, uint32(e1))) = u1
	*(*int64)(unsafe.Add(a, uint32(e1)+8)) = u1
	m.StepsLeft = b - 1
	a3b = Fn3478(m, e+1488, a2Y, e1)
	a = m.M
	b = m.StepsLeft
	akW = *(*int32)(unsafe.Add(a, uint32(W)+2388))
	if akW != 0 {
		goto KP
	}
	akX = 127
KQ:
	m.StepsLeft = b - 1
	Fn3729(m, mp, akX&255)
	a = m.M
	b = m.StepsLeft
	a3e = *(*int32)(unsafe.Add(a, uint32(W)+2388))
	if a3e != 0 {
		goto ck
	}
	akY = *(*int32)(unsafe.Add(a, uint32(W)+2404))
	if akY == 0 {
		goto ck
	}
	a3f = *(*int32)(unsafe.Add(a, uint32(W)+2400))
	a3g = int32(*(*uint8)(unsafe.Add(a, uint32(a3f+akY-1))))
	if a3g != 128 {
		goto ck
	}
	m.StepsLeft = b - 1
	Fn3731(m, mp)
	a = m.M
	b = m.StepsLeft
ck:
	m.G0 = e1 + 32
	a3h = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1500)))
	if a3h != 0 {
		goto fr
	}
	F3 = *(*int32)(unsafe.Add(a, uint32(e)+1492))
	if F3 == E9 {
		goto fr
	}
	a3i = *(*int32)(unsafe.Add(a, uint32(e)+1496))
	*(*int32)(unsafe.Add(a, uint32(a3i))) = F3
	a3j = *(*int32)(unsafe.Add(a, uint32(e)+1496))
	*(*int32)(unsafe.Add(a, uint32(F3)+4)) = a3j
fr:
	*(*int32)(unsafe.Add(a, uint32(e)+1560)) = 25404164
	X = *(*int32)(unsafe.Add(a, uint32(e)+1576))
	a3k = *(*int32)(unsafe.Add(a, uint32(e)+1628))
	a3l = m.G0
	e2 = a3l - 32
	m.G0 = e2
	mq = X + 144
	F4 = *(*int32)(unsafe.Add(a, uint32(X)+2388))
	if F4 == 0 {
		goto fs
	}
	a3m = *(*int32)(unsafe.Add(a, uint32(X)+2384))
	a3n = int32(*(*uint8)(unsafe.Add(a, uint32(a3m+F4-1))))
	if a3n != 0 {
		goto fs
	}
	akZ = F4
KR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3o = *(*int32)(unsafe.Add(a, uint32(X)+2400))
	a3p = *(*int32)(unsafe.Add(a, uint32(X)+2404))
	a3q = *(*int32)(unsafe.Add(a, uint32(X)+2384))
	ak0 = 1
	ak1 = int32(*(*uint8)(unsafe.Add(a, uint32(a3q+akZ-ak0))))
	*(*uint8)(unsafe.Add(a, uint32(a3o+a3p))) = uint8(ak1)
	a3r = *(*int32)(unsafe.Add(a, uint32(X)+2404))
	*(*int32)(unsafe.Add(a, uint32(X)+2404)) = a3r + ak0
	m.StepsLeft = b - 1
	Fn3729(m, mq, ak1)
	a = m.M
	b = m.StepsLeft
	ak2 = *(*int32)(unsafe.Add(a, uint32(X)+2388))
	if ak2 != 0 {
		akZ = ak2
		goto KR
	}
	a3s = *(*int32)(unsafe.Add(a, uint32(X)+2400))
	a3t = *(*int32)(unsafe.Add(a, uint32(X)+2404))
	a3u = 128
	*(*uint8)(unsafe.Add(a, uint32(a3s+a3t))) = uint8(a3u)
	a3v = *(*int32)(unsafe.Add(a, uint32(X)+2404))
	*(*int32)(unsafe.Add(a, uint32(X)+2404)) = a3v + 1
fs:
	m.StepsLeft = b - 1
	a3w = Fn3718(m, mq, 19)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3730(m, mq, a3w)
	a = m.M
	b = m.StepsLeft
	u2 = 0
	*(*int64)(unsafe.Add(a, uint32(e2)+24)) = u2
	*(*int64)(unsafe.Add(a, uint32(e2)+16)) = u2
	*(*int64)(unsafe.Add(a, uint32(e2))) = u2
	*(*int64)(unsafe.Add(a, uint32(e2)+8)) = u2
	m.StepsLeft = b - 1
	a3x = Fn3478(m, e+1560, a3k, e2)
	a = m.M
	b = m.StepsLeft
	ak3 = *(*int32)(unsafe.Add(a, uint32(X)+2388))
	if ak3 != 0 {
		goto KS
	}
	ak4 = 127
KT:
	m.StepsLeft = b - 1
	Fn3729(m, mq, ak4&255)
	a = m.M
	b = m.StepsLeft
	a3A = *(*int32)(unsafe.Add(a, uint32(X)+2388))
	if a3A != 0 {
		goto cl
	}
	ak5 = *(*int32)(unsafe.Add(a, uint32(X)+2404))
	if ak5 == 0 {
		goto cl
	}
	a3B = *(*int32)(unsafe.Add(a, uint32(X)+2400))
	a3C = int32(*(*uint8)(unsafe.Add(a, uint32(a3B+ak5-1))))
	if a3C != 128 {
		goto cl
	}
	m.StepsLeft = b - 1
	Fn3731(m, mq)
	a = m.M
	b = m.StepsLeft
cl:
	m.G0 = e2 + 32
	a3D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1572)))
	if a3D != 0 {
		goto ft
	}
	F5 = *(*int32)(unsafe.Add(a, uint32(e)+1564))
	if F5 == E5 {
		goto ft
	}
	a3E = *(*int32)(unsafe.Add(a, uint32(e)+1568))
	*(*int32)(unsafe.Add(a, uint32(a3E))) = F5
	a3F = *(*int32)(unsafe.Add(a, uint32(e)+1568))
	*(*int32)(unsafe.Add(a, uint32(F5)+4)) = a3F
ft:
	ak6 = *(*int32)(unsafe.Add(a, uint32(k)+2388))
	if ak6 != 0 {
		goto KU
	}
	ak7 = 127
KV:
	hk = ak7 & 255
	a3I = m.G0
	mr = a3I - 16
	m.G0 = mr
	m.StepsLeft = b - 1
	a3J = Fn914(m, 25349928, mr)
	a = m.M
	b = m.StepsLeft
	if uint32(hk) < 127 {
		goto KW
	}
	m.StepsLeft = b - 1
	Fn10874(m, hk, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ky:
	r8 = e + 152
	akg = 0
KX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0z = int32(*(*uint8)(unsafe.Add(a, uint32(r8))))
	if a0z == 0 {
		goto U
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a0A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a0B = m.G0
	eW = a0B - 32
	m.G0 = eW
	mk = R + 144
	FE = *(*int32)(unsafe.Add(a, uint32(R)+2388))
	if FE == 0 {
		goto fu
	}
	a0C = *(*int32)(unsafe.Add(a, uint32(R)+2384))
	a0D = int32(*(*uint8)(unsafe.Add(a, uint32(a0C+FE-1))))
	if a0D != 0 {
		goto fu
	}
	akh = FE
KY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0E = *(*int32)(unsafe.Add(a, uint32(R)+2400))
	a0F = *(*int32)(unsafe.Add(a, uint32(R)+2404))
	a0G = *(*int32)(unsafe.Add(a, uint32(R)+2384))
	aki = 1
	akj = int32(*(*uint8)(unsafe.Add(a, uint32(a0G+akh-aki))))
	*(*uint8)(unsafe.Add(a, uint32(a0E+a0F))) = uint8(akj)
	a0H = *(*int32)(unsafe.Add(a, uint32(R)+2404))
	*(*int32)(unsafe.Add(a, uint32(R)+2404)) = a0H + aki
	m.StepsLeft = b - 1
	Fn3729(m, mk, akj)
	a = m.M
	b = m.StepsLeft
	akk = *(*int32)(unsafe.Add(a, uint32(R)+2388))
	if akk != 0 {
		akh = akk
		goto KY
	}
	a0I = *(*int32)(unsafe.Add(a, uint32(R)+2400))
	a0J = *(*int32)(unsafe.Add(a, uint32(R)+2404))
	a0K = 128
	*(*uint8)(unsafe.Add(a, uint32(a0I+a0J))) = uint8(a0K)
	a0L = *(*int32)(unsafe.Add(a, uint32(R)+2404))
	*(*int32)(unsafe.Add(a, uint32(R)+2404)) = a0L + 1
fu:
	m.StepsLeft = b - 1
	a0M = Fn3718(m, mk, 19)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3730(m, mk, a0M)
	a = m.M
	b = m.StepsLeft
	uW = 0
	*(*int64)(unsafe.Add(a, uint32(eW)+24)) = uW
	*(*int64)(unsafe.Add(a, uint32(eW)+16)) = uW
	*(*int64)(unsafe.Add(a, uint32(eW))) = uW
	*(*int64)(unsafe.Add(a, uint32(eW)+8)) = uW
	m.StepsLeft = b - 1
	a0N = Fn3478(m, r8-128, a0A, eW)
	a = m.M
	b = m.StepsLeft
	akl = *(*int32)(unsafe.Add(a, uint32(R)+2388))
	if akl != 0 {
		goto KZ
	}
	akm = 127
K0:
	m.StepsLeft = b - 1
	Fn3729(m, mk, akm&255)
	a = m.M
	b = m.StepsLeft
	a0Q = *(*int32)(unsafe.Add(a, uint32(R)+2388))
	if a0Q != 0 {
		goto cm
	}
	akn = *(*int32)(unsafe.Add(a, uint32(R)+2404))
	if akn == 0 {
		goto cm
	}
	a0R = *(*int32)(unsafe.Add(a, uint32(R)+2400))
	a0S = int32(*(*uint8)(unsafe.Add(a, uint32(a0R+akn-1))))
	if a0S != 128 {
		goto cm
	}
	m.StepsLeft = b - 1
	Fn3731(m, mk)
	a = m.M
	b = m.StepsLeft
cm:
	m.G0 = eW + 32
	ako = akg + 1
	a0T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ako) < uint32(a0T) {
		r8 = r8 + 136
		akg = ako
		goto KX
	}
	goto Kz
KZ:
	a0O = *(*int32)(unsafe.Add(a, uint32(R)+2384))
	a0P = int32(*(*uint8)(unsafe.Add(a, uint32(a0O+akl-1))))
	akm = a0P
	goto K0
KA:
	m.StepsLeft = b - 1
	Fn1062(m, akp)
	a = m.M
	b = m.StepsLeft
	goto KB
KD:
	a1M = *(*int32)(unsafe.Add(a, uint32(S)+2384))
	a1N = int32(*(*uint8)(unsafe.Add(a, uint32(a1M+aku-1))))
	akv = a1N
	goto KE
KG:
	a18 = *(*int32)(unsafe.Add(a, uint32(T)+2384))
	a19 = int32(*(*uint8)(unsafe.Add(a, uint32(a18+akB-1))))
	akC = a19
	goto KH
KJ:
	a2u = *(*int32)(unsafe.Add(a, uint32(U)+2384))
	a2v = int32(*(*uint8)(unsafe.Add(a, uint32(a2u+akI-1))))
	akJ = a2v
	goto KK
KM:
	a2Q = *(*int32)(unsafe.Add(a, uint32(V)+2384))
	a2R = int32(*(*uint8)(unsafe.Add(a, uint32(a2Q+akP-1))))
	akQ = a2R
	goto KN
KP:
	a3c = *(*int32)(unsafe.Add(a, uint32(W)+2384))
	a3d = int32(*(*uint8)(unsafe.Add(a, uint32(a3c+akW-1))))
	akX = a3d
	goto KQ
KS:
	a3y = *(*int32)(unsafe.Add(a, uint32(X)+2384))
	a3z = int32(*(*uint8)(unsafe.Add(a, uint32(a3y+ak3-1))))
	ak4 = a3z
	goto KT
KU:
	a3G = *(*int32)(unsafe.Add(a, uint32(k)+2384))
	a3H = int32(*(*uint8)(unsafe.Add(a, uint32(a3G+ak6-1))))
	ak7 = a3H
	goto KV
K1:
	a3M = *(*int32)(unsafe.Add(a, uint32(k)+2388))
	if a3M != 0 {
		goto ax
	}
	alg = *(*int32)(unsafe.Add(a, uint32(k)+2404))
	if alg == 0 {
		goto ax
	}
	a3N = *(*int32)(unsafe.Add(a, uint32(k)+2400))
	a3O = int32(*(*uint8)(unsafe.Add(a, uint32(a3N+alg-1))))
	if a3O != 128 {
		goto ax
	}
	a3P = m.G0
	a7 = a3P - 16
	m.G0 = a7
	alh = *(*int32)(unsafe.Add(a, uint32(d)+2260))
	if alh != 0 {
		goto K2
	}
	alk = 0
	m.StepsLeft = b - 1
	Fn10874(m, alk, alk)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K3:
	alf = 0
	m.StepsLeft = b - 1
	Fn10874(m, alf, alf)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K4:
	ale = 0
	m.StepsLeft = b - 1
	Fn10874(m, ale, ale)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
KW:
	bfs = int64(*(*int32)(unsafe.Add(a, uint32(mr)+8)))
	bft = *(*int64)(unsafe.Add(a, uint32(mr)))
	auY = bfs + bft*1000000000
	ak8 = d - -64 + hk<<3
	KX = *(*int64)(unsafe.Add(a, uint32(ak8)))
	if uint64(auY) < uint64(KX) {
		goto K5
	}
	u3 = auY
K6:
	if hk != 0 {
		goto K7
	}
	*(*int64)(unsafe.Add(a, uint32(d)+1088)) = u3
	ala = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if ala == 0 {
		goto K3
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = ala - 1
	bfu = *(*int64)(unsafe.Add(a, uint32(d)+64))
	KY = bfu
K8:
	auZ = 9223372036854775807
	u4 = u3 - KY
	if uint64(auZ) <= uint64(u4) {
		goto K9
	}
	au0 = u4
La:
	if 0 < u4 {
		goto Lb
	}
	au1 = u4
Lc:
	if uint64(KY) < uint64(u3) {
		goto Ld
	}
	KZ = au1
Le:
	alb = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if alb != 0 {
		goto Lf
	}
Lg:
	*(*int64)(unsafe.Add(a, uint32(ak8))) = 0
	ald = d + hk<<3
	bfw = *(*int64)(unsafe.Add(a, uint32(ald)+1104))
	*(*int64)(unsafe.Add(a, uint32(ald)+1104)) = bfw + KZ
	m.G0 = mr + 16
	goto K1
K5:
	a3K = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(a3K)
	u3 = KX
	goto K6
K7:
	ak9 = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if ak9 == 0 {
		goto K4
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = ak9 - 1
	KY = KX
	goto K8
K9:
	au0 = auZ
	goto La
Lb:
	au1 = int64(-9223372036854775807 - 1)
	goto Lc
Ld:
	KZ = au0
	goto Le
Lf:
	a3L = *(*int32)(unsafe.Add(a, uint32(d)+48))
	alc = a3L + alb*2176 + hk<<3 - 2072
	bfv = *(*int64)(unsafe.Add(a, uint32(alc)))
	*(*int64)(unsafe.Add(a, uint32(alc))) = bfv + KZ
	goto Lg
ax:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+1648))
	Ga = 0
	sa = *(*int32)(unsafe.Add(a, uint32(b9)))
	alm = sa & 128
	a32 = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	aln = sa & 15
	if aln == Ga {
		Gc = Ga
		Gd = Ga
		goto cn
	}
	alo = m.G1
	sb = alo + 52
	a33 = *(*int32)(unsafe.Add(a, uint32(sb)+20))
	alp = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if a33 != alp&1073741823 {
		Gh = 63
		goto co
	}
	if sa&3 != 1 {
		goto fv
	}
	alq = *(*int32)(unsafe.Add(a, uint32(b9)+20))
	if alq == 0 {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(b9)+20)) = alq - 1
	Gi = 0
Lh:
	if Gi != 0 {
		I4 = Gi
		goto aC
	}
	a36 = *(*int32)(unsafe.Add(a, uint32(e)+1636))
	if a36 != 0 {
		goto Li
	}
Lj:
	*(*int32)(unsafe.Add(a, uint32(e)+1636)) = 0
	alw = *(*int32)(unsafe.Add(a, uint32(e)+1632))
	if Fc != alw {
		goto Lk
	}
Ll:
	if Fd&1 == 0 {
		ao = k
		ca = eR
		m7 = eS
		m8 = eT
		goto S
	}
	Gk = *(*int32)(unsafe.Add(a, uint32(k)+2388))
	if Gk == 0 {
		goto cp
	}
	a4c = *(*int32)(unsafe.Add(a, uint32(k)+2384))
	a4d = int32(*(*uint8)(unsafe.Add(a, uint32(a4c+Gk-1))))
	if a4d != 0 {
		goto cp
	}
	alx = Gk
Lm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4e = *(*int32)(unsafe.Add(a, uint32(k)+2400))
	a4f = *(*int32)(unsafe.Add(a, uint32(k)+2404))
	a4g = *(*int32)(unsafe.Add(a, uint32(k)+2384))
	aly = 1
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(a4g+alx-aly))))
	*(*uint8)(unsafe.Add(a, uint32(a4e+a4f))) = uint8(e3)
	a4h = *(*int32)(unsafe.Add(a, uint32(k)+2404))
	*(*int32)(unsafe.Add(a, uint32(k)+2404)) = a4h + aly
	a4i = m.G0
	mt = a4i - 16
	m.G0 = mt
	m.StepsLeft = b - 1
	a4j = Fn914(m, 25349928, mt)
	a = m.M
	b = m.StepsLeft
	if uint32(e3) < 127 {
		goto Ln
	}
	m.StepsLeft = b - 1
	Fn10874(m, e3, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Lo:
	goto ax
fw:
	m.StepsLeft = b - 1
	Fn10874(m, all, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K2:
	F6 = alh - 1
	*(*int32)(unsafe.Add(a, uint32(d)+2260)) = F6
	if F6 == 0 {
		goto fx
	}
	F7 = F6
Lp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3Q = *(*int32)(unsafe.Add(a, uint32(d)+2256))
	F8 = int32(*(*uint8)(unsafe.Add(a, uint32(a3Q+F7-1))))
	if uint32((F8-127)&255) < 2 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2260)) = F7 - 1
	if F8 != 0 {
		goto Lq
	}
	au2 = *(*int64)(unsafe.Add(a, uint32(d)+1088))
	m.StepsLeft = b - 1
	a3R = Fn914(m, 25349928, a7)
	a = m.M
	b = m.StepsLeft
	bfx = *(*int64)(unsafe.Add(a, uint32(d)+1096))
	au3 = 9223372036854775807
	bfy = int64(*(*int32)(unsafe.Add(a, uint32(a7)+8)))
	bfz = *(*int64)(unsafe.Add(a, uint32(a7)))
	au4 = bfy + bfz*1000000000
	u5 = au4 - au2
	if uint64(au3) <= uint64(u5) {
		goto Lr
	}
	au5 = u5
Ls:
	if 0 < u5 {
		goto Lt
	}
	au6 = u5
Lu:
	if uint64(au2) < uint64(au4) {
		goto Lv
	}
	au7 = au6
Lw:
	*(*int64)(unsafe.Add(a, uint32(d)+1096)) = bfx + au7
	ali = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if ali == 0 {
		goto Lx
	}
	a3U = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	a3V = int32(*(*uint8)(unsafe.Add(a, uint32(a3U+ali-1))))
	m.StepsLeft = b - 1
	a3W = Fn914(m, 25349928, a7)
	a = m.M
	b = m.StepsLeft
	bfC = int64(*(*int32)(unsafe.Add(a, uint32(a7)+8)))
	bfD = *(*int64)(unsafe.Add(a, uint32(a7)))
	K0 = bfC + bfD*1000000000
	ms = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if a3V == 127 {
		goto Ly
	}
	if ms == 0 {
		goto Lz
	}
	a3X = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(a3X+ms-1))))
	if 127 <= uint32(F9) {
		all = F9
		goto fw
	}
	au8 = *(*int64)(unsafe.Add(a, uint32(d - -64 + F9<<3)))
	if uint64(au8) <= uint64(K0) {
		goto LA
	}
	a3Y = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(a3Y)
	r9 = ms
	u6 = au8
cq:
	a3Z = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	a30 = 0
	*(*uint8)(unsafe.Add(a, uint32(a3Z+r9))) = uint8(a30)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = u6
	a31 = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = a31 + 1
LB:
	alj = *(*int32)(unsafe.Add(a, uint32(d)+2260))
	if alj != 0 {
		F7 = alj
		goto Lp
	}
fx:
	m.G0 = a7 + 16
	goto Lo
Lq:
	m.StepsLeft = b - 1
	Fn3730(m, d, F8)
	a = m.M
	b = m.StepsLeft
	goto LB
Lr:
	au5 = au3
	goto Ls
Lt:
	au6 = int64(-9223372036854775807 - 1)
	goto Lu
Lv:
	au7 = au5
	goto Lw
Lx:
	m.StepsLeft = b - 1
	a3S = Fn914(m, 25349928, a7)
	a = m.M
	b = m.StepsLeft
	bfA = int64(*(*int32)(unsafe.Add(a, uint32(a7)+8)))
	bfB = *(*int64)(unsafe.Add(a, uint32(a7)))
	a3T = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	r9 = a3T
	u6 = bfA + bfB*1000000000
	goto cq
Ly:
	r9 = ms
	u6 = K0
	goto cq
Lz:
	all = 127
	goto fw
LA:
	r9 = ms
	u6 = K0
	goto cq
co:
	Gi = Gh
	goto Lh
cn:
	Ge = b9 + 4
LC:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gf = *(*int32)(unsafe.Add(a, uint32(Ge)))
	a34 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(Ge))), base.Ui32(Gf), base.Ui32(Gc)))
	if Gf != a34 {
		goto LC
	}
	Gg = 0
	if base.B2i32(aln == Gg)|base.B2i32(alm == Gg) == Gg {
		goto LD
	}
LE:
	sc = 0
	if base.B2i32(a32 == sc)&base.B2i32(sc <= Gf) != 0 {
		Gh = sc
		goto co
	}
	a35 = base.AtomicNotify(m, Ge, int32(0), int32(1))
	Gh = sc
	goto co
fv:
	if alm != 0 {
		goto LF
	}
LG:
	alr = alp << 1 & (sa << 29) >> 31 & 2147483647
	als = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	Gb = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	*(*int32)(unsafe.Add(a, uint32(als))) = Gb
	if Gb == alo+124 {
		Gc = alr
		Gd = sb
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(Gb-4))) = als
	Gc = alr
	Gd = sb
	goto cn
LF:
	*(*int32)(unsafe.Add(a, uint32(sb)+80)) = b9 + 16
	goto LG
LD:
	*(*int32)(unsafe.Add(a, uint32(Gd)+80)) = 0
	goto LE
Li:
	alt = 0
	Gj = alt
	alu = alt
LH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a37 = *(*int32)(unsafe.Add(a, uint32(e)+1632))
	a38 = *(*int32)(unsafe.Add(a, uint32(a37+Gj)))
	a39 = *(*int32)(unsafe.Add(a, _consts[38]))
	a4a = *(*int32)(unsafe.Add(a, uint32(a39)+324))
	m.StepsLeft = b - 1
	m.T0[a4a].(func(*base.Module, int32))(m, a38)
	a = m.M
	b = m.StepsLeft
	alv = alu + 1
	a4b = *(*int32)(unsafe.Add(a, uint32(e)+1636))
	if uint32(alv) < uint32(a4b) {
		Gj = Gj + 4
		alu = alv
		goto LH
	}
	goto Lj
Lk:
	m.StepsLeft = b - 1
	Fn1062(m, alw)
	a = m.M
	b = m.StepsLeft
	goto Ll
S:
	aqL = *(*int32)(unsafe.Add(a, uint32(ao)+3552))
	if aqL == 0 {
		goto b7
	}
	bR = aqL
LI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aqM = 0
	*(*int32)(unsafe.Add(a, uint32(bR)+1296)) = aqM
	aqN = *(*int32)(unsafe.Add(a, uint32(bR)+880))
	if aqN != 0 {
		goto LJ
	}
	aqO = 0
LK:
	*(*int32)(unsafe.Add(a, uint32(bR)+932)) = aqO
	aqP = *(*int32)(unsafe.Add(a, uint32(bR)+884))
	if aqP != 0 {
		goto LL
	}
	aqQ = 0
LM:
	*(*int32)(unsafe.Add(a, uint32(bR)+936)) = aqQ
	dx = aqM
LN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IL = dx & 255
	if 45 <= uint32(IL) {
		goto Kx
	}
	aqR = IL << 2
	a92 = *(*int32)(unsafe.Add(a, uint32(bR+752+aqR)))
	if a92 != 0 {
		goto LO
	}
LP:
	avr = base.I64_extend_i32_u(dx)
	a94 = base.B2i32(63 < uint32(dx))
	if 63 < uint32(dx) {
		goto LQ
	}
	avs = 63
LR:
	if 63 < uint32(dx) {
		goto LS
	}
	aqS = 63
LT:
	aqT = dx
	ve = avr
LU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ve == avs {
		goto LV
	}
	aqU = aqT + 1
	if int64(2)<<(uint(ve)%64)&34634276256694 == 0 {
		aqT = aqU
		ve = ve + 1
		goto LU
	}
	IM = aqU
LW:
	if IM != 64 {
		dx = IM
		goto LN
	}
	IN = *(*int32)(unsafe.Add(a, uint32(bR)+192))
	if IN == 0 {
		goto b7
	}
	a95 = *(*int32)(unsafe.Add(a, uint32(bR)+196))
	a96 = *(*int32)(unsafe.Add(a, uint32(IN)+196))
	if a95 == a96 {
		bR = IN
		goto LI
	}
	goto b7
cp:
	a4q = m.G0
	mu = a4q - 16
	m.G0 = mu
	switch int32(-32) {
	case 0:
		goto LX
	case 1:
		hl = 128
		goto cr
	default:
	}
	alI = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if alI != 0 {
		goto LY
	}
	alJ = 127
LZ:
	a4t = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	mv = a4t
L0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(mv) {
		goto L1
	}
	alK = mv << 4
	a4u = int32(*(*uint8)(unsafe.Add(a, uint32(alK)+uint32(_consts[13]))))
	if a4u == alJ {
		hl = mv
		goto cr
	}
	alL = int32(*(*uint8)(unsafe.Add(a, uint32(alK)+uint32(_consts[14]))))
	if alL != 127 {
		mv = alL
		goto L0
	}
	m.StepsLeft = b - 1
	a4v = Fn3719(m, 34)
	a = m.M
	b = m.StepsLeft
	alM = 66
	alN = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if alN == 0 {
		Gl = alM
		goto fy
	}
	a4w = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(a4w+alN-1))))
	if base.B2i32(mw == 0)|base.B2i32(mw == 127) != 0 {
		Gl = alM
		goto fy
	}
	if 127 <= uint32(mw) {
		goto L2
	}
	a4x = int32(*(*uint8)(unsafe.Add(a, uint32(mw<<4)+uint32(_consts[15]))))
	Gl = a4x
fy:
	m.StepsLeft = b - 1
	a4y = Fn3719(m, Gl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(mu)+4)) = a4y
	*(*int32)(unsafe.Add(a, uint32(mu))) = a4v
	m.StepsLeft = b - 1
	a4z = Fn10873(m, 8451942, mu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a4z
	base.Wasm_trap_unreachable()
	for {
	}
L3:
	a4m = *(*int32)(unsafe.Add(a, uint32(k)+2400))
	a4n = *(*int32)(unsafe.Add(a, uint32(k)+2404))
	a4o = 128
	*(*uint8)(unsafe.Add(a, uint32(a4m+a4n))) = uint8(a4o)
	a4p = *(*int32)(unsafe.Add(a, uint32(k)+2404))
	*(*int32)(unsafe.Add(a, uint32(k)+2404)) = a4p + 1
	goto cp
L4:
	alH = *(*int32)(unsafe.Add(a, uint32(k)+2388))
	if alH != 0 {
		alx = alH
		goto Lm
	}
	goto L3
L5:
	alG = 0
	m.StepsLeft = b - 1
	Fn10874(m, alG, alG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L6:
	alF = 0
	m.StepsLeft = b - 1
	Fn10874(m, alF, alF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ln:
	bfE = int64(*(*int32)(unsafe.Add(a, uint32(mt)+8)))
	bfF = *(*int64)(unsafe.Add(a, uint32(mt)))
	au9 = bfE + bfF*1000000000
	alz = d - -64 + e3<<3
	K1 = *(*int64)(unsafe.Add(a, uint32(alz)))
	if uint64(au9) < uint64(K1) {
		goto L7
	}
	u7 = au9
L8:
	if e3 != 0 {
		goto L9
	}
	*(*int64)(unsafe.Add(a, uint32(d)+1088)) = u7
	alB = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if alB == 0 {
		goto L5
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = alB - 1
	bfG = *(*int64)(unsafe.Add(a, uint32(d)+64))
	K2 = bfG
Ma:
	ava = 9223372036854775807
	u8 = u7 - K2
	if uint64(ava) <= uint64(u8) {
		goto Mb
	}
	avb = u8
Mc:
	if 0 < u8 {
		goto Md
	}
	avc = u8
Me:
	if uint64(K2) < uint64(u7) {
		goto Mf
	}
	K3 = avc
Mg:
	alC = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if alC != 0 {
		goto Mh
	}
Mi:
	*(*int64)(unsafe.Add(a, uint32(alz))) = 0
	alE = d + e3<<3
	bfI = *(*int64)(unsafe.Add(a, uint32(alE)+1104))
	*(*int64)(unsafe.Add(a, uint32(alE)+1104)) = bfI + K3
	m.G0 = mt + 16
	goto L4
L7:
	a4k = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(a4k)
	u7 = K1
	goto L8
L9:
	alA = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if alA == 0 {
		goto L6
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = alA - 1
	K2 = K1
	goto Ma
Mb:
	avb = ava
	goto Mc
Md:
	avc = int64(-9223372036854775807 - 1)
	goto Me
Mf:
	K3 = avb
	goto Mg
Mh:
	a4l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	alD = a4l + alC*2176 + e3<<3 - 2072
	bfH = *(*int64)(unsafe.Add(a, uint32(alD)))
	*(*int64)(unsafe.Add(a, uint32(alD))) = bfH + K3
	goto Mi
Mj:
	a4A = m.G0
	dv = a4A - 16
	m.G0 = dv
	alO = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if alO == 0 {
		goto Mk
	}
	a4D = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	a4E = int32(*(*uint8)(unsafe.Add(a, uint32(a4D+alO-1))))
	m.StepsLeft = b - 1
	a4F = Fn914(m, 25349928, dv)
	a = m.M
	b = m.StepsLeft
	bfL = int64(*(*int32)(unsafe.Add(a, uint32(dv)+8)))
	bfM = *(*int64)(unsafe.Add(a, uint32(dv)))
	K4 = bfL + bfM*1000000000
	alP = 127
	mx = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if a4E == alP {
		goto Ml
	}
	if mx == 0 {
		alQ = alP
		goto fz
	}
	a4G = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	Gm = int32(*(*uint8)(unsafe.Add(a, uint32(a4G+mx-1))))
	if 127 <= uint32(Gm) {
		alQ = Gm
		goto fz
	}
	avd = *(*int64)(unsafe.Add(a, uint32(d - -64 + Gm<<3)))
	if uint64(avd) <= uint64(K4) {
		goto Mm
	}
	a4H = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(a4H)
	sd = mx
	u9 = avd
cs:
	a4I = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	*(*uint8)(unsafe.Add(a, uint32(a4I+sd))) = uint8(hl)
	a4J = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = a4J + 1
	if 127 <= uint32(hl) {
		goto Mn
	}
	*(*int64)(unsafe.Add(a, uint32(d+hl<<3)+64)) = u9
	m.G0 = dv + 16
	Gn = 0
	a4K = m.G0
	o = a4K - 96
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = Gn
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 4
	a4L = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k)+3188)), base.Ui32(int32(1))))
	alR = *(*int32)(unsafe.Add(a, uint32(k)+112))
	alS = alR << 2
	my = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if alR == Gn {
		mz = my
		goto fA
	}
	a4M = *(*int32)(unsafe.Add(a, uint32(my)))
	a4N = *(*int32)(unsafe.Add(a, uint32(a4M)+12))
	if a4N != 0 {
		mz = my
		goto fA
	}
	Go = alS - 4
	alT = my
Mo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Go == 0 {
		goto ct
	}
	alU = 4
	Gp = alT + alU
	a4O = *(*int32)(unsafe.Add(a, uint32(Gp)))
	a4P = *(*int32)(unsafe.Add(a, uint32(a4O)+12))
	if a4P == 0 {
		Go = Go - alU
		alT = Gp
		goto Mo
	}
	mz = Gp
fA:
	alV = alS + my
	if mz == alV {
		goto ct
	}
	a4Q = *(*int32)(unsafe.Add(a, uint32(mz)))
	alW = a4Q
	Gq = 0
	alX = mz
Mp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4R = int32(*(*uint8)(unsafe.Add(a, uint32(alW)+16)))
	if a4R == 1 {
		goto Mq
	}
	if Gq != 0 {
		goto Mr
	}
	alY = 1
Ms:
	se = alX + 4
Mt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if alV == se {
		goto ct
	}
	alZ = *(*int32)(unsafe.Add(a, uint32(se)))
	al0 = se + 4
	a4S = *(*int32)(unsafe.Add(a, uint32(alZ)+12))
	if a4S == 0 {
		se = al0
		goto Mt
	}
	alW = alZ
	Gq = alY
	alX = al0 - 4
	goto Mp
L1:
	m.StepsLeft = b - 1
	Fn10874(m, mv, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	m.G0 = mu + 16
	goto Mj
LX:
	hl = 127
	goto cr
LY:
	a4r = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	a4s = int32(*(*uint8)(unsafe.Add(a, uint32(a4r+alI-1))))
	alJ = a4s
	goto LZ
L2:
	m.StepsLeft = b - 1
	Fn10874(m, mw, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Mn:
	m.StepsLeft = b - 1
	Fn10874(m, hl, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fz:
	m.StepsLeft = b - 1
	Fn10874(m, alQ, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Mk:
	m.StepsLeft = b - 1
	a4B = Fn914(m, 25349928, dv)
	a = m.M
	b = m.StepsLeft
	bfJ = int64(*(*int32)(unsafe.Add(a, uint32(dv)+8)))
	bfK = *(*int64)(unsafe.Add(a, uint32(dv)))
	a4C = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	sd = a4C
	u9 = bfJ + bfK*1000000000
	goto cs
Ml:
	sd = mx
	u9 = K4
	goto cs
Mm:
	sd = mx
	u9 = K4
	goto cs
t:
	a7L = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k)+3188)), base.Ui32(int32(1))))
	apC = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if apC != 4 {
		goto Mu
	}
Mv:
	m.G0 = o + 96
	w = *(*int32)(unsafe.Add(a, uint32(k)+2920))
	if w != 0 {
		goto Mw
	}
Mx:
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	sX = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(sX)
	a8M = 259
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(a8M)
	a8N = 4
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(a8N)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25400140
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	hq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[44])))
	a8O = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[45]))))
	if hq != 0 {
		goto My
	}
	ap6 = sX
Mz:
	It = ap6 << 2
	Iu = hq + It
	sY = Iu + It
	if hq == 0 {
		goto MA
	}
	a8P = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1 < uint32(a8P) {
		sZ = hq
		mX = Iu
		goto cu
	}
	hr = hq + 4
MB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Iv = hr + It
	if uint32(sY) <= uint32(Iv) {
		sZ = hr
		mX = Iv
		goto cu
	}
	a8Q = *(*int32)(unsafe.Add(a, uint32(hr)))
	if uint32(a8Q) < 2 {
		hr = hr + 4
		goto MB
	}
	sZ = hr
	mX = Iv
cu:
	if mX != sY {
		goto MC
	}
	aqb = sX
MD:
	aqc = K + 7272
	aqd = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[46])))
	if aqd == 0 {
		goto ME
	}
	aqf = aqd << 2
	if 12 <= uint32(aqf) {
		goto MF
	}
	Ix = 4
MG:
	a84 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[44])))
	if a84 == 0 {
		goto cv
	}
	a85 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[45]))))
	if int32(uint32(Ix)>>(uint(32-a85)%32)) != 0 {
		goto cv
	}
	m.StepsLeft = b - 1
	a86 = Fn3768(m, aqc, Ix)
	a = m.M
	b = m.StepsLeft
cv:
	if aqb&1 == 0 {
		goto cw
	}
	a87 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[46])))
	aqh = a87 << 2
	if 12 <= uint32(aqh) {
		goto MH
	}
	Iy = 4
MI:
	a89 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[44])))
	if a89 == 0 {
		goto cw
	}
	a9a = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[45]))))
	if int32(uint32(Iy)>>(uint(32-a9a)%32)) != 0 {
		goto cw
	}
	m.StepsLeft = b - 1
	a9b = Fn3768(m, aqc, Iy)
	a = m.M
	b = m.StepsLeft
cw:
	a9c = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(a9c)+uint32(_consts[47])))
	if au == 0 {
		goto fB
	}
	hs = k + 3568
	a9d = m.G0
	aE = a9d - 32
	m.G0 = aE
	m.StepsLeft = b - 1
	ht = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if ht == 0 {
		goto MJ
	}
	avf = 0
	*(*int64)(unsafe.Add(a, uint32(ht)+8)) = avf
	*(*int64)(unsafe.Add(a, uint32(ht))) = 27
	*(*int64)(unsafe.Add(a, uint32(ht)+16)) = avf
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = hu
	a9e = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if hu != 0 {
		goto MK
	}
	aqj = 0
ML:
	Iz = aqj << 2
	IA = hu + Iz
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = IA
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = IA
	aqk = IA + Iz
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = aqk
	if hu == 0 {
		goto fC
	}
	a9f = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1 < uint32(a9f) {
		goto fC
	}
	m0 = hu + 4
MM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aql = m0 + Iz
	if uint32(aql) < uint32(aqk) {
		goto MN
	}
MO:
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = m0
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aql
fC:
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = au
	a9h = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+24)))
	if a9h != 0 {
		goto aB
	}
	bfV = *(*int64)(unsafe.Add(a, uint32(aE)+16))
	*(*int64)(unsafe.Add(a, uint32(hs)+8)) = bfV
	bfW = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	*(*int64)(unsafe.Add(a, uint32(hs))) = bfW
	aqm = 0
	*(*uint16)(unsafe.Add(a, uint32(hs)+20)) = uint16(aqm)
	*(*int32)(unsafe.Add(a, uint32(hs)+16)) = au
	a9i = 1
	*(*uint8)(unsafe.Add(a, uint32(hs)+24)) = uint8(a9i)
	*(*uint16)(unsafe.Add(a, uint32(aE)+28)) = uint16(aqm)
	m.StepsLeft = b - 1
	Fn3776(m, aE+8)
	a = m.M
	b = m.StepsLeft
MP:
	m.G0 = aE + 32
	if ht != 0 {
		goto fB
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	aqn = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(aqn)
	a9j = 259
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(a9j)
	a9k = 4
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(a9k)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25400140
	a9l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a9l
	a9m = m.G0
	aqo = 32
	L = a9m - aqo
	m.G0 = L
	e6 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = e6
	a9n = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if e6 != 0 {
		goto MQ
	}
	aqp = aqn
MR:
	IB = aqp << 2
	m1 = e6 + IB
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = m1
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = m1
	s3 = m1 + IB
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = s3
	if e6 == 0 {
		goto MS
	}
	a9o = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1 < uint32(a9o) {
		ID = e6
		s4 = m1
		goto fD
	}
	hv = e6 + 4
MT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IC = hv + IB
	if uint32(IC) < uint32(s3) {
		goto MU
	}
MV:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = hv
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = IC
	ID = hv
	s4 = IC
fD:
	a9q = 0
	*(*uint16)(unsafe.Add(a, uint32(L)+28)) = uint16(a9q)
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = au
	if s4 != s3 {
		goto MW
	}
MX:
	m.StepsLeft = b - 1
	Fn3776(m, L+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + 32
fB:
	aqv = *(*int32)(unsafe.Add(a, uint32(k)+2388))
	if aqv != 0 {
		goto MY
	}
	aqw = 127
MZ:
	hy = aqw & 255
	a9G = m.G0
	m5 = a9G - 16
	m.G0 = m5
	m.StepsLeft = b - 1
	a9H = Fn914(m, 25349928, m5)
	a = m.M
	b = m.StepsLeft
	if uint32(hy) < 127 {
		goto M0
	}
	m.StepsLeft = b - 1
	Fn10874(m, hy, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fE:
	a67 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k)+3188)), base.Ui32(int32(1))))
	aoj = *(*int32)(unsafe.Add(a, uint32(k)+112))
	aok = aoj << 2
	mO = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if aoj == 0 {
		ho = mO
		goto fF
	}
	a68 = *(*int32)(unsafe.Add(a, uint32(mO)))
	a69 = *(*int32)(unsafe.Add(a, uint32(a68)+12))
	if a69 != 0 {
		ho = mO
		goto fF
	}
	aol = mO
	HE = aok - 4
M1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if HE == 0 {
		goto t
	}
	aom = 4
	HF = aol + aom
	a7a = *(*int32)(unsafe.Add(a, uint32(HF)))
	a7b = *(*int32)(unsafe.Add(a, uint32(a7a)+12))
	if a7b == 0 {
		aol = HF
		HE = HE - aom
		goto M1
	}
	ho = HF
fF:
	HG = aok + mO
	if ho == HG {
		goto t
	}
	a7c = *(*int32)(unsafe.Add(a, uint32(ho)))
	a7d = int32(*(*uint8)(unsafe.Add(a, uint32(a7c)+16)))
	if a7d == 1 {
		goto M2
	}
	aoo = ho
M3:
	HI = aoo
M4:
	t++
	if t&511 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HJ = 0
M5:
	t++
	if t&511 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7g = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if a7g != 0 {
		goto M6
	}
	goto u
ct:
	a66 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k)+3188)), base.Ui32(int32(1))))
	goto fE
Mr:
	a4T = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k)+3188)), base.Ui32(int32(1))))
	a4U = m.G0
	a4V = 32
	al = a4U - a4V
	m.G0 = al
	mA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+2884)+32))))
	j = o + 20
	al1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a4W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(a4W) < uint32(mA+al1) {
		goto M7
	}
	Gr = al1
M8:
	if mA != 0 {
		goto M9
	}
	ama = Gr
Na:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ama + mA
	a40 = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if a40 == 0 {
		goto u
	}
	a41 = *(*int32)(unsafe.Add(a, uint32(k)+108))
	amb = *(*int32)(unsafe.Add(a, uint32(a41)))
	sf = Gn
Nb:
	t++
	if t&255 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gt = sf << 2
	Gu = *(*int32)(unsafe.Add(a, uint32(Gt+(amb+572))))
	if Gu != 0 {
		goto Nc
	}
	Gv = 0
Nd:
	Gw = *(*int32)(unsafe.Add(a, uint32(amb+752+Gt)))
	if Gw == 0 {
		goto Ne
	}
	amd = *(*int32)(unsafe.Add(a, uint32(Gw)+8))
	if amd != 0 {
		goto Nf
	}
	ame = 2
Ng:
	amf = amd
	amg = Gw
	amh = ame
Nh:
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = amg
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = amf
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = Gu
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = Gv
	if Gv != 0 {
		goto Ni
	}
	mB = amh
Nj:
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = mB
	if mB == 2 {
		goto ay
	}
	if sf != 39 {
		goto Nk
	}
	sj = mB
Nl:
	t++
	if t&1023 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 1 < uint32(sj) {
		anP = sj
		goto fG
	}
	G9 = al + 12 + sj<<3
	mD = *(*int32)(unsafe.Add(a, uint32(G9)))
	aa = *(*int32)(unsafe.Add(a, uint32(mD)+16))
	ae = mD&-1048576 | int32(uint32(mD)>>6)&16380 - 192
	a5U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)))))
	anr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(anr) <= uint32(aa) {
		mF = aa
		mG = anr
		goto T
	}
	a5V = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a5V+aa<<2))) = a5U
	a5W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+4))))
	Ha = aa + 1
	ans = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ans) <= uint32(Ha) {
		as = ans
		at = Ha
		goto h
	}
	a5X = *(*int32)(unsafe.Add(a, uint32(j)))
	ant = 2
	*(*int32)(unsafe.Add(a, uint32(a5X+Ha<<(uint(ant)%32)))) = a5W
	a5Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+8))))
	Hb = aa + ant
	anu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(anu) <= uint32(Hb) {
		as = anu
		at = Hb
		goto h
	}
	a5Z = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a5Z+Hb<<2))) = a5Y
	a50 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+12))))
	Hc = aa + 3
	anv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(anv) <= uint32(Hc) {
		as = anv
		at = Hc
		goto h
	}
	a51 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a51+Hc<<2))) = a50
	a52 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+16))))
	Hd = aa + 4
	anw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(anw) <= uint32(Hd) {
		as = anw
		at = Hd
		goto h
	}
	a53 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a53+Hd<<2))) = a52
	a54 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+20))))
	He = aa + 5
	anx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(anx) <= uint32(He) {
		as = anx
		at = He
		goto h
	}
	a55 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a55+He<<2))) = a54
	a56 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+24))))
	Hf = aa + 6
	anz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(anz) <= uint32(Hf) {
		as = anz
		at = Hf
		goto h
	}
	a57 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a57+Hf<<2))) = a56
	a58 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+28))))
	Hg = aa + 7
	anA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(anA) <= uint32(Hg) {
		as = anA
		at = Hg
		goto h
	}
	a59 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a59+Hg<<2))) = a58
	a6a = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+32))))
	Hh = aa + 8
	anB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(anB) <= uint32(Hh) {
		as = anB
		at = Hh
		goto h
	}
	a6b = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a6b+Hh<<2))) = a6a
	a6c = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+36))))
	Hi = aa + 9
	anC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(anC) <= uint32(Hi) {
		as = anC
		at = Hi
		goto h
	}
	a6d = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a6d+Hi<<2))) = a6c
	a6e = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+40))))
	Hj = aa + 10
	anD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(anD) <= uint32(Hj) {
		as = anD
		at = Hj
		goto h
	}
	a6f = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a6f+Hj<<2))) = a6e
	a6g = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+44))))
	Hk = aa + 11
	anE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(anE) <= uint32(Hk) {
		as = anE
		at = Hk
		goto h
	}
	a6h = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a6h+Hk<<2))) = a6g
	a6i = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+48))))
	Hl = aa + 12
	anF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(anF) <= uint32(Hl) {
		as = anF
		at = Hl
		goto h
	}
	a6j = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a6j+Hl<<2))) = a6i
	a6k = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+52))))
	Hm = aa + 13
	anG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(anG) <= uint32(Hm) {
		as = anG
		at = Hm
		goto h
	}
	a6l = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a6l+Hm<<2))) = a6k
	a6m = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+56))))
	Hn = aa + 14
	anH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(anH) <= uint32(Hn) {
		as = anH
		at = Hn
		goto h
	}
	a6n = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a6n+Hn<<2))) = a6m
	a6o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+60))))
	Ho = aa + 15
	anI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(anI) <= uint32(Ho) {
		mF = Ho
		mG = anI
		goto T
	}
	a6p = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a6p+Ho<<2))) = a6o
	a6q = *(*int32)(unsafe.Add(a, uint32(G9)+4))
	if a6q == mD {
		goto Nm
	}
	a6r = *(*int32)(unsafe.Add(a, uint32(mD)+8))
	anJ = a6r
Nn:
	*(*int32)(unsafe.Add(a, uint32(G9))) = anJ
	anK = 2
	sk = *(*int32)(unsafe.Add(a, uint32(al)+28))
	if uint32(sk) <= uint32(anK) {
		goto No
	}
	Hp = sk
Np:
	mE = sk
	Hq = al + 12 + sk<<3
Nq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mE == Hp {
		anO = Hp
		goto fH
	}
	a6s = *(*int32)(unsafe.Add(a, uint32(Hq)))
	if a6s == 0 {
		goto Nr
	}
	if mE != 2 {
		sj = mE
		goto Nl
	}
ay:
	anL = 1
	anM = sf + anL
	if anM != 45 {
		sf = anM
		goto Nb
	}
	anN = anL
Ns:
	m.G0 = al + 32
	if anN == 0 {
		goto fE
	}
	a6F = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k)+3188)), base.Ui32(int32(1))))
	anQ = *(*int32)(unsafe.Add(a, uint32(k)+112))
	anR = anQ << 2
	mH = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if anQ == 0 {
		hn = mH
		goto fI
	}
	a6G = *(*int32)(unsafe.Add(a, uint32(mH)))
	a6H = *(*int32)(unsafe.Add(a, uint32(a6G)+12))
	if a6H != 0 {
		hn = mH
		goto fI
	}
	Hs = anR - 4
	anS = mH
Nt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Hs == 0 {
		goto t
	}
	anT = 4
	Ht = anS + anT
	a6I = *(*int32)(unsafe.Add(a, uint32(Ht)))
	a6J = *(*int32)(unsafe.Add(a, uint32(a6I)+12))
	if a6J == 0 {
		Hs = Hs - anT
		anS = Ht
		goto Nt
	}
	hn = Ht
fI:
	Hu = anR + mH
	if hn == Hu {
		goto t
	}
	anU = *(*int32)(unsafe.Add(a, uint32(hn)))
	a6K = int32(*(*uint8)(unsafe.Add(a, uint32(anU)+16)))
	if a6K == 1 {
		goto Nu
	}
	anV = anU
	anW = hn
Nv:
	anX = anV
	anY = anW
Nw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hx = o + 20
	anZ = 0
	bQ = anX + 1864
	e4 = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	a6N = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if e4 != 0 {
		goto Nx
	}
	sr = anZ
Ny:
	Hy = e4 + sr<<2
	ss = Hy + sr<<3
	if e4 == 0 {
		goto Nz
	}
	a6O = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1 < uint32(a6O) {
		mL = Hy
		st = e4
		goto cx
	}
	mJ = e4 + 4
	mK = sr<<2 + e4 + 8
NA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ss) <= uint32(mK) {
		mL = mK
		st = mJ
		goto cx
	}
	a6P = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if uint32(a6P) < 2 {
		mJ = mJ + 4
		mK = mK + 8
		goto NA
	}
	mL = mK
	st = mJ
cx:
	if mL == ss {
		goto az
	}
	su = mL
	mM = st
	an0 = anZ
NB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hz = *(*int32)(unsafe.Add(a, uint32(su)+4))
	a6Q = *(*int32)(unsafe.Add(a, uint32(Hx)+4))
	an1 = *(*int32)(unsafe.Add(a, uint32(su)))
	an2 = an1 << 10
	HA = a6Q - an2
	if 0 < HA {
		goto NC
	}
	if Hz == 0 {
		goto ND
	}
NE:
	m.StepsLeft = b - 1
	Fn1062(m, Hz)
	a = m.M
	b = m.StepsLeft
ND:
	a6U = int32(*(*uint8)(unsafe.Add(a, uint32(mM))))
	if a6U&1 != 0 {
		goto NF
	}
	*(*int32)(unsafe.Add(a, uint32(mM))) = 0
NG:
	a6W = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	aoe = 1
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = a6W - aoe
	HC = aoe
NH:
	mN = su + 8
	sx = mM + 4
NI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ss) <= uint32(mN) {
		goto NJ
	}
	a6X = *(*int32)(unsafe.Add(a, uint32(sx)))
	if uint32(a6X) < 2 {
		mN = mN + 8
		sx = sx + 4
		goto NI
	}
NJ:
	if mN != ss {
		su = mN
		mM = sx
		an0 = HC
		goto NB
	}
	if HC == 0 {
		goto az
	}
	a60 = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	aof = a60 << 2
	if 12 <= uint32(aof) {
		goto NK
	}
	HD = 4
NL:
	a62 = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if a62 == 0 {
		goto az
	}
	a63 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if int32(uint32(HD)>>(uint(32-a63)%32)) != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	a64 = Fn2608(m, bQ, HD)
	a = m.M
	b = m.StepsLeft
az:
	sz = anY + 4
NM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if sz == Hu {
		goto t
	}
	aoh = *(*int32)(unsafe.Add(a, uint32(sz)))
	aoi = sz + 4
	a65 = *(*int32)(unsafe.Add(a, uint32(aoh)+12))
	if a65 == 0 {
		sz = aoi
		goto NM
	}
	anX = aoh
	anY = aoi - 4
	goto Nw
Mq:
	alY = Gq
	goto Ms
h:
	a6D = m.G0
	sq = a6D - 16
	m.G0 = sq
	*(*int32)(unsafe.Add(a, uint32(sq)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(sq))) = at
	m.StepsLeft = b - 1
	a6E = Fn10873(m, 8584077, sq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a6E
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a6B = m.G0
	sp = a6B - 16
	m.G0 = sp
	*(*int32)(unsafe.Add(a, uint32(sp)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(sp))) = aC
	m.StepsLeft = b - 1
	a6C = Fn10873(m, 8584077, sp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a6C
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a6z = m.G0
	so = a6z - 16
	m.G0 = so
	*(*int32)(unsafe.Add(a, uint32(so)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(so))) = aA
	m.StepsLeft = b - 1
	a6A = Fn10873(m, 8584077, so)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a6A
	base.Wasm_trap_unreachable()
	for {
	}
fG:
	a6x = m.G0
	sn = a6x - 16
	m.G0 = sn
	*(*int32)(unsafe.Add(a, uint32(sn)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(sn))) = anP
	m.StepsLeft = b - 1
	a6y = Fn10873(m, 8584077, sn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a6y
	base.Wasm_trap_unreachable()
	for {
	}
fH:
	a6v = m.G0
	sm = a6v - 16
	m.G0 = sm
	*(*int32)(unsafe.Add(a, uint32(sm)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(sm))) = anO
	m.StepsLeft = b - 1
	a6w = Fn10873(m, 8584077, sm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a6w
	base.Wasm_trap_unreachable()
	for {
	}
T:
	a6t = m.G0
	sl = a6t - 16
	m.G0 = sl
	*(*int32)(unsafe.Add(a, uint32(sl)+4)) = mG
	*(*int32)(unsafe.Add(a, uint32(sl))) = mF
	m.StepsLeft = b - 1
	a6u = Fn10873(m, 8584077, sl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a6u
	base.Wasm_trap_unreachable()
	for {
	}
M7:
	al2 = 3
	m.StepsLeft = b - 1
	a4X = Fn11080(m, j, mA, 4, 2, al2, al2, 268435455)
	a = m.M
	b = m.StepsLeft
	if a4X != 0 {
		a4Y = *(*int32)(unsafe.Add(a, uint32(j)+4))
		Gr = a4Y
		goto M8
	}
	anN = 0
	goto Ns
M9:
	al3 = *(*int32)(unsafe.Add(a, uint32(j)))
	al4 = 2
	al5 = Gr << (uint(al4) % 32)
	Gs = al3 + al5
	al6 = Gs + mA<<(uint(al4)%32)
	al7 = Gs + 4
	if uint32(al7) < uint32(al6) {
		goto NN
	}
	al8 = al7
NO:
	al9 = (al3^-1-al5+al8)&-4 + 4
	if al9 != 0 {
		goto NP
	}
NQ:
	a4Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ama = a4Z
	goto Na
NN:
	al8 = al6
	goto NO
NP:
	base.MemoryFill(m, Gs, int32(0), al9)
	goto NQ
Nc:
	a42 = *(*int32)(unsafe.Add(a, uint32(Gu)+8))
	Gv = a42
	goto Nd
Ne:
	amc = 0
	amf = amc
	amg = amc
	amh = 2
	goto Nh
Nf:
	ame = 1
	goto Ng
Ni:
	mB = 0
	goto Nj
Nk:
	sg = mB
NR:
	t++
	if t&511 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(sg) {
		anP = sg
		goto fG
	}
	Gx = al + 12 + sg<<3
	hm = *(*int32)(unsafe.Add(a, uint32(Gx)))
	Y = *(*int32)(unsafe.Add(a, uint32(hm)+16))
	ad = hm&-1048576 | int32(uint32(hm)>>6)&16380 - 192
	a43 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	ami = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ami) <= uint32(Y) {
		mF = Y
		mG = ami
		goto T
	}
	a44 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a44+Y<<2))) = a43
	a45 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)+4))))
	Gy = Y + 1
	amj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(amj) <= uint32(Gy) {
		goto NS
	}
	a46 = *(*int32)(unsafe.Add(a, uint32(j)))
	amk = 2
	*(*int32)(unsafe.Add(a, uint32(a46+Gy<<(uint(amk)%32)))) = a45
	a47 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)+8))))
	Gz = Y + amk
	aml = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(aml) <= uint32(Gz) {
		aA = Gz
		aB = aml
		goto k
	}
	a48 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a48+Gz<<2))) = a47
	a49 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)+12))))
	GA = Y + 3
	amm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(amm) <= uint32(GA) {
		aA = GA
		aB = amm
		goto k
	}
	a5a = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a5a+GA<<2))) = a49
	a5b = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)+16))))
	GB = Y + 4
	amn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(amn) <= uint32(GB) {
		aA = GB
		aB = amn
		goto k
	}
	a5c = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a5c+GB<<2))) = a5b
	a5d = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)+20))))
	GC = Y + 5
	amo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(amo) <= uint32(GC) {
		aA = GC
		aB = amo
		goto k
	}
	a5e = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a5e+GC<<2))) = a5d
	a5f = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)+24))))
	GD = Y + 6
	amp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(amp) <= uint32(GD) {
		aA = GD
		aB = amp
		goto k
	}
	a5g = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a5g+GD<<2))) = a5f
	a5h = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)+28))))
	GE = Y + 7
	amq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(amq) <= uint32(GE) {
		aA = GE
		aB = amq
		goto k
	}
	a5i = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a5i+GE<<2))) = a5h
	a5j = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)+32))))
	GF = Y + 8
	amr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(amr) <= uint32(GF) {
		aA = GF
		aB = amr
		goto k
	}
	a5k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a5k+GF<<2))) = a5j
	a5l = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)+36))))
	GG = Y + 9
	ams = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ams) <= uint32(GG) {
		aA = GG
		aB = ams
		goto k
	}
	a5m = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a5m+GG<<2))) = a5l
	a5n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)+40))))
	GH = Y + 10
	amt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(amt) <= uint32(GH) {
		aA = GH
		aB = amt
		goto k
	}
	a5o = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a5o+GH<<2))) = a5n
	a5p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)+44))))
	GI = Y + 11
	amu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(amu) <= uint32(GI) {
		aA = GI
		aB = amu
		goto k
	}
	a5q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a5q+GI<<2))) = a5p
	a5r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)+48))))
	GJ = Y + 12
	amv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(amv) <= uint32(GJ) {
		aA = GJ
		aB = amv
		goto k
	}
	a5s = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a5s+GJ<<2))) = a5r
	a5t = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)+52))))
	GK = Y + 13
	amw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(amw) <= uint32(GK) {
		aA = GK
		aB = amw
		goto k
	}
	a5u = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a5u+GK<<2))) = a5t
	a5v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)+56))))
	GL = Y + 14
	amx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(amx) <= uint32(GL) {
		aA = GL
		aB = amx
		goto k
	}
	a5w = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a5w+GL<<2))) = a5v
	a5x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)+60))))
	GM = Y + 15
	amy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(amy) <= uint32(GM) {
		mF = GM
		mG = amy
		goto T
	}
	a5y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a5y+GM<<2))) = a5x
	amz = *(*int32)(unsafe.Add(a, uint32(Gt)+uint32(_consts[48])))
	if uint32(amz) <= 12 {
		goto NT
	}
NU:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8611787
	base.Wasm_trap_unreachable()
	for {
	}
NV:
	a5S = m.G0
	si = a5S - 16
	m.G0 = si
	*(*int32)(unsafe.Add(a, uint32(si)+4)) = G8
	*(*int32)(unsafe.Add(a, uint32(si))) = G7
	m.StepsLeft = b - 1
	a5T = Fn10873(m, 8584077, si)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a5T
	base.Wasm_trap_unreachable()
	for {
	}
NS:
	mF = Gy
	mG = amj
	goto T
cy:
	goto NV
fJ:
	a5P = *(*int32)(unsafe.Add(a, uint32(Gx)+4))
	if a5P == hm {
		goto NW
	}
	a5Q = *(*int32)(unsafe.Add(a, uint32(hm)+8))
	anp = a5Q
NX:
	*(*int32)(unsafe.Add(a, uint32(Gx))) = anp
	anq = 2
	sh = *(*int32)(unsafe.Add(a, uint32(al)+28))
	if uint32(sh) <= uint32(anq) {
		goto NY
	}
	G4 = sh
NZ:
	mC = sh
	G5 = al + 12 + sh<<3
N0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mC == G4 {
		anO = G4
		goto fH
	}
	a5R = *(*int32)(unsafe.Add(a, uint32(G5)))
	if a5R == 0 {
		goto N1
	}
	if mC != 2 {
		sg = mC
		goto NR
	}
	goto ay
N2:
	Z = *(*int32)(unsafe.Add(a, uint32(hm)+16))
	amB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(amB) <= uint32(Z) {
		G7 = Z
		G8 = amB
		goto cy
	}
	a5z = *(*int32)(unsafe.Add(a, uint32(j)))
	amC = a5z + Z<<2
	amD = *(*int32)(unsafe.Add(a, uint32(amC)))
	amE = 1
	*(*int32)(unsafe.Add(a, uint32(amC))) = int32(uint32(amD)>>(uint(amE)%32))&1431655765 | amD
	GN = Z + amE
	amF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(amF) <= uint32(GN) {
		goto N3
	}
	a5A = *(*int32)(unsafe.Add(a, uint32(j)))
	amG = 2
	amH = a5A + GN<<(uint(amG)%32)
	amI = *(*int32)(unsafe.Add(a, uint32(amH)))
	*(*int32)(unsafe.Add(a, uint32(amH))) = int32(uint32(amI)>>1)&1431655765 | amI
	GO = Z + amG
	amJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(amJ) <= uint32(GO) {
		aC = GO
		aD = amJ
		goto j
	}
	a5B = *(*int32)(unsafe.Add(a, uint32(j)))
	amK = a5B + GO<<2
	amL = *(*int32)(unsafe.Add(a, uint32(amK)))
	*(*int32)(unsafe.Add(a, uint32(amK))) = int32(uint32(amL)>>1)&1431655765 | amL
	GP = Z + 3
	amM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(amM) <= uint32(GP) {
		aC = GP
		aD = amM
		goto j
	}
	a5C = *(*int32)(unsafe.Add(a, uint32(j)))
	amN = a5C + GP<<2
	amO = *(*int32)(unsafe.Add(a, uint32(amN)))
	*(*int32)(unsafe.Add(a, uint32(amN))) = int32(uint32(amO)>>1)&1431655765 | amO
	GQ = Z + 4
	amP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(amP) <= uint32(GQ) {
		aC = GQ
		aD = amP
		goto j
	}
	a5D = *(*int32)(unsafe.Add(a, uint32(j)))
	amQ = a5D + GQ<<2
	amR = *(*int32)(unsafe.Add(a, uint32(amQ)))
	*(*int32)(unsafe.Add(a, uint32(amQ))) = int32(uint32(amR)>>1)&1431655765 | amR
	GR = Z + 5
	amS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(amS) <= uint32(GR) {
		aC = GR
		aD = amS
		goto j
	}
	a5E = *(*int32)(unsafe.Add(a, uint32(j)))
	amT = a5E + GR<<2
	amU = *(*int32)(unsafe.Add(a, uint32(amT)))
	*(*int32)(unsafe.Add(a, uint32(amT))) = int32(uint32(amU)>>1)&1431655765 | amU
	GS = Z + 6
	amV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(amV) <= uint32(GS) {
		aC = GS
		aD = amV
		goto j
	}
	a5F = *(*int32)(unsafe.Add(a, uint32(j)))
	amW = a5F + GS<<2
	amX = *(*int32)(unsafe.Add(a, uint32(amW)))
	*(*int32)(unsafe.Add(a, uint32(amW))) = int32(uint32(amX)>>1)&1431655765 | amX
	GT = Z + 7
	amY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(amY) <= uint32(GT) {
		aC = GT
		aD = amY
		goto j
	}
	a5G = *(*int32)(unsafe.Add(a, uint32(j)))
	amZ = a5G + GT<<2
	am0 = *(*int32)(unsafe.Add(a, uint32(amZ)))
	*(*int32)(unsafe.Add(a, uint32(amZ))) = int32(uint32(am0)>>1)&1431655765 | am0
	GU = Z + 8
	am1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(am1) <= uint32(GU) {
		aC = GU
		aD = am1
		goto j
	}
	a5H = *(*int32)(unsafe.Add(a, uint32(j)))
	am2 = a5H + GU<<2
	am3 = *(*int32)(unsafe.Add(a, uint32(am2)))
	*(*int32)(unsafe.Add(a, uint32(am2))) = int32(uint32(am3)>>1)&1431655765 | am3
	GV = Z + 9
	am4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(am4) <= uint32(GV) {
		aC = GV
		aD = am4
		goto j
	}
	a5I = *(*int32)(unsafe.Add(a, uint32(j)))
	am5 = a5I + GV<<2
	am6 = *(*int32)(unsafe.Add(a, uint32(am5)))
	*(*int32)(unsafe.Add(a, uint32(am5))) = int32(uint32(am6)>>1)&1431655765 | am6
	GW = Z + 10
	am7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(am7) <= uint32(GW) {
		aC = GW
		aD = am7
		goto j
	}
	a5J = *(*int32)(unsafe.Add(a, uint32(j)))
	am8 = a5J + GW<<2
	am9 = *(*int32)(unsafe.Add(a, uint32(am8)))
	*(*int32)(unsafe.Add(a, uint32(am8))) = int32(uint32(am9)>>1)&1431655765 | am9
	GX = Z + 11
	ana = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ana) <= uint32(GX) {
		aC = GX
		aD = ana
		goto j
	}
	a5K = *(*int32)(unsafe.Add(a, uint32(j)))
	anb = a5K + GX<<2
	anc = *(*int32)(unsafe.Add(a, uint32(anb)))
	*(*int32)(unsafe.Add(a, uint32(anb))) = int32(uint32(anc)>>1)&1431655765 | anc
	GY = Z + 12
	and = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(and) <= uint32(GY) {
		aC = GY
		aD = and
		goto j
	}
	a5L = *(*int32)(unsafe.Add(a, uint32(j)))
	ane = a5L + GY<<2
	anf = *(*int32)(unsafe.Add(a, uint32(ane)))
	*(*int32)(unsafe.Add(a, uint32(ane))) = int32(uint32(anf)>>1)&1431655765 | anf
	GZ = Z + 13
	ang = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ang) <= uint32(GZ) {
		aC = GZ
		aD = ang
		goto j
	}
	a5M = *(*int32)(unsafe.Add(a, uint32(j)))
	anh = a5M + GZ<<2
	ani = *(*int32)(unsafe.Add(a, uint32(anh)))
	*(*int32)(unsafe.Add(a, uint32(anh))) = int32(uint32(ani)>>1)&1431655765 | ani
	G2 = Z + 14
	anj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(anj) <= uint32(G2) {
		aC = G2
		aD = anj
		goto j
	}
	a5N = *(*int32)(unsafe.Add(a, uint32(j)))
	ank = a5N + G2<<2
	anl = *(*int32)(unsafe.Add(a, uint32(ank)))
	*(*int32)(unsafe.Add(a, uint32(ank))) = int32(uint32(anl)>>1)&1431655765 | anl
	G3 = Z + 15
	anm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(anm) <= uint32(G3) {
		G7 = G3
		G8 = anm
		goto cy
	}
	a5O = *(*int32)(unsafe.Add(a, uint32(j)))
	ann = a5O + G3<<2
	ano = *(*int32)(unsafe.Add(a, uint32(ann)))
	*(*int32)(unsafe.Add(a, uint32(ann))) = int32(uint32(ano)>>1)&1431655765 | ano
	goto fJ
NT:
	amA = int32(1) << (uint(amz) % 32)
	if amA&8121 != 0 {
		goto N2
	}
	if amA&6 != 0 {
		goto fJ
	}
	goto NU
N3:
	G7 = GN
	G8 = amF
	goto cy
NW:
	anp = 0
	goto NX
NY:
	G4 = anq
	goto NZ
N1:
	G6 = mC + 1
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = G6
	if G6 == 2 {
		goto ay
	}
	mC = G6
	G5 = G5 + 8
	goto N0
Nm:
	anJ = 0
	goto Nn
No:
	Hp = anK
	goto Np
Nr:
	Hr = mE + 1
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = Hr
	if Hr != 2 {
		mE = Hr
		Hq = Hq + 8
		goto Nq
	}
	goto ay
Nu:
	Hv = hn
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mI = Hv + 4
	if mI == Hu {
		goto t
	}
	Hw = *(*int32)(unsafe.Add(a, uint32(mI)))
	a6L = *(*int32)(unsafe.Add(a, uint32(Hw)+12))
	if a6L == 0 {
		Hv = mI
		goto fK
	}
	a6M = int32(*(*uint8)(unsafe.Add(a, uint32(Hw)+16)))
	if a6M == 1 {
		Hv = mI
		goto fK
	}
	anV = Hw
	anW = mI
	goto Nv
Nx:
	sr = int32(1) << (uint(32-a6N) % 32)
	goto Ny
Nz:
	mL = Hy
	st = 0
	goto cx
N4:
	a6Y = m.G0
	sy = a6Y - 16
	m.G0 = sy
	*(*int32)(unsafe.Add(a, uint32(sy)+4)) = an7
	*(*int32)(unsafe.Add(a, uint32(sy))) = sw
	m.StepsLeft = b - 1
	a6Z = Fn10873(m, 8584077, sy)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a6Z
	base.Wasm_trap_unreachable()
	for {
	}
N5:
	goto N4
NC:
	an3 = 1024
	if uint32(an3) <= uint32(HA) {
		goto N6
	}
	an4 = HA
N7:
	sv = Hz
	sw = an2
	HB = an1 << 12
	an5 = 0
	an6 = an4
N8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an7 = *(*int32)(unsafe.Add(a, uint32(Hx)+4))
	if uint32(an7) <= uint32(sw) {
		goto N5
	}
	a6R = *(*int32)(unsafe.Add(a, uint32(sv)))
	a6S = *(*int32)(unsafe.Add(a, uint32(Hx)))
	a6T = *(*int32)(unsafe.Add(a, uint32(a6S+HB)))
	an8 = a6R & a6T
	*(*int32)(unsafe.Add(a, uint32(sv))) = an8
	an9 = 4
	aoa = 1
	aob = an5 | base.B2i32(an8 != 0)
	aoc = an6 - aoa
	if aoc != 0 {
		sv = sv + an9
		sw = sw + aoa
		HB = HB + an9
		an5 = aob
		an6 = aoc
		goto N8
	}
	if aob&1 == 0 {
		goto NE
	}
	HC = an0
	goto NH
N6:
	an4 = an3
	goto N7
NF:
	aod = 1
	*(*int32)(unsafe.Add(a, uint32(mM))) = aod
	a6V = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = a6V + aod
	goto NG
NK:
	aog = 1
	a61 = base.I32_div_u_s(aof|2, int32(3))
	HD = aog << (uint(0-base.I32_clz(a61-aog)) % 32)
	goto NL
M2:
	HH = ho
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mP = HH + 4
	if mP == HG {
		goto t
	}
	aon = *(*int32)(unsafe.Add(a, uint32(mP)))
	a7e = *(*int32)(unsafe.Add(a, uint32(aon)+12))
	if a7e == 0 {
		HH = mP
		goto fL
	}
	a7f = int32(*(*uint8)(unsafe.Add(a, uint32(aon)+16)))
	if a7f == 1 {
		HH = mP
		goto fL
	}
	aoo = mP
	goto M3
N9:
	sQ = HI + 4
Oa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if sQ == HG {
		goto t
	}
	a7J = *(*int32)(unsafe.Add(a, uint32(sQ)))
	apB = sQ + 4
	a7K = *(*int32)(unsafe.Add(a, uint32(a7J)+12))
	if a7K == 0 {
		sQ = apB
		goto Oa
	}
	HI = apB - 4
	goto M4
cz:
	apA = HJ + 1
	if apA != 45 {
		HJ = apA
		goto M5
	}
	goto N9
M6:
	a7h = *(*int32)(unsafe.Add(a, uint32(k)+108))
	a7i = *(*int32)(unsafe.Add(a, uint32(a7h)))
	aop = a7i + HJ<<2
	aoq = 0
	HK = *(*int32)(unsafe.Add(a, uint32(aop)+572))
	if HK != 0 {
		goto Ob
	}
	HL = aoq
Oc:
	HM = *(*int32)(unsafe.Add(a, uint32(aop+752)))
	if HM == 0 {
		goto Od
	}
	aor = *(*int32)(unsafe.Add(a, uint32(HM)+8))
	if aor != 0 {
		goto Oe
	}
	aos = 2
Of:
	aot = aor
	aou = HM
	aov = aos
Og:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aou
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aot
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = HK
	*(*int32)(unsafe.Add(a, uint32(o))) = HL
	if HL != 0 {
		goto Oh
	}
	sA = aov
Oi:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = sA
	if sA == 2 {
		goto cz
	}
	sB = sA
Oj:
	t++
	if t&511 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(sB) < 2 {
		goto Ok
	}
	a7F = m.G0
	sO = a7F - 16
	m.G0 = sO
	*(*int32)(unsafe.Add(a, uint32(sO)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(sO))) = sB
	m.StepsLeft = b - 1
	a7G = Fn10873(m, 8584077, sO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a7G
	base.Wasm_trap_unreachable()
	for {
	}
Ob:
	a7j = *(*int32)(unsafe.Add(a, uint32(HK)+8))
	HL = a7j
	goto Oc
Od:
	aot = aoq
	aou = 0
	aov = 2
	goto Og
Oe:
	aos = 1
	goto Of
Oh:
	sA = 0
	goto Oi
Ol:
	if mU != 2 {
		sB = mU
		goto Oj
	}
	goto cz
Om:
	a7H = m.G0
	sP = a7H - 16
	m.G0 = sP
	*(*int32)(unsafe.Add(a, uint32(sP)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(sP))) = H3
	m.StepsLeft = b - 1
	a7I = Fn10873(m, 8584077, sP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a7I
	base.Wasm_trap_unreachable()
	for {
	}
Ok:
	HN = o + sB<<3
	e5 = *(*int32)(unsafe.Add(a, uint32(HN)))
	aow = e5 & -1048576
	aox = int32(uint32(e5)>>8) & 4095 << 2
	hp = *(*int32)(unsafe.Add(a, uint32(HI)))
	aoy = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+4)))
	if aoy == 39 {
		goto fM
	}
	aoz = *(*int32)(unsafe.Add(a, uint32(aoy<<2)+uint32(_consts[48])))
	if uint32(aoz) <= 12 {
		goto On
	}
Oo:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8611787
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a7C = *(*int32)(unsafe.Add(a, uint32(HN)+4))
	if a7C == e5 {
		goto Op
	}
	a7D = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	apy = a7D
Oq:
	*(*int32)(unsafe.Add(a, uint32(HN))) = apy
	apz = 2
	sN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if uint32(sN) <= uint32(apz) {
		goto Or
	}
	H3 = sN
Os:
	H4 = o + sN<<3
	mU = sN
Ot:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H3 == mU {
		goto Om
	}
	a7E = *(*int32)(unsafe.Add(a, uint32(H4)))
	if a7E != 0 {
		goto Ol
	}
	H5 = mU + 1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = H5
	if H5 != 2 {
		H4 = H4 + 8
		mU = H5
		goto Ot
	}
	goto cz
fM:
	a7t = *(*int32)(unsafe.Add(a, uint32(hp)+1876))
	if a7t == 0 {
		goto i
	}
	mS = *(*int32)(unsafe.Add(a, uint32(hp)+1872))
	ape = -2
	apf = *(*int32)(unsafe.Add(a, uint32(e5)+16))
	HW = int32(uint32(apf) >> 10)
	apg = HW * -1640531527
	if uint32(apg) <= 1 {
		goto Ou
	}
	sH = apg & ape
Ov:
	aph = int32(*(*uint8)(unsafe.Add(a, uint32(hp)+1864)))
	sI = int32(uint32(sH) >> (uint(aph) % 32))
	HX = *(*int32)(unsafe.Add(a, uint32(mS+sI<<2)))
	if HX == 0 {
		goto i
	}
	api = 32 - aph
	if mS != 0 {
		goto Ow
	}
	apj = 0
Ox:
	HY = mS + apj<<2
	if sH == HX&-2 {
		goto Oy
	}
Oz:
	apk = -1
	apl = int32(int64(apk<<(uint(api)%32)) ^ int64(apk))
	apm = apl & (sI + 1)
	apn = *(*int32)(unsafe.Add(a, uint32(mS+apm<<2)))
	if apn == 0 {
		goto i
	}
	HZ = apn
	sJ = apm
	H0 = 2
OA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if sH == HZ&-2 {
		goto OB
	}
OC:
	apo = (sJ + H0) & apl
	app = *(*int32)(unsafe.Add(a, uint32(mS+apo<<2)))
	if app != 0 {
		HZ = app
		sJ = apo
		H0 = H0 + 1
		goto OA
	}
	goto i
OD:
	dw = aow | aox - 192
	ave = *(*int64)(unsafe.Add(a, uint32(dw)))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = ave
	bfN = *(*int64)(unsafe.Add(a, uint32(dw)+56))
	*(*int64)(unsafe.Add(a, uint32(o)+88)) = bfN
	bfO = *(*int64)(unsafe.Add(a, uint32(dw)+48))
	*(*int64)(unsafe.Add(a, uint32(o)+80)) = bfO
	bfP = *(*int64)(unsafe.Add(a, uint32(dw)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+72)) = bfP
	bfQ = *(*int64)(unsafe.Add(a, uint32(dw)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+64)) = bfQ
	bfR = *(*int64)(unsafe.Add(a, uint32(dw)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+56)) = bfR
	bfS = *(*int64)(unsafe.Add(a, uint32(dw)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = bfS
	bfT = *(*int64)(unsafe.Add(a, uint32(dw)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = bfT
	aoB = base.I32_wrap_i64(ave)
	af = 1
	ag = 1431655765
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = int32(uint32(aoB)>>(uint(af)%32))&ag | aoB
	aoC = *(*int32)(unsafe.Add(a, uint32(o)+36))
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = int32(uint32(aoC)>>(uint(af)%32))&ag | aoC
	aoD = *(*int32)(unsafe.Add(a, uint32(o)+40))
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = int32(uint32(aoD)>>(uint(af)%32))&ag | aoD
	aoE = *(*int32)(unsafe.Add(a, uint32(o)+44))
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = int32(uint32(aoE)>>(uint(af)%32))&ag | aoE
	aoF = *(*int32)(unsafe.Add(a, uint32(o)+48))
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = int32(uint32(aoF)>>(uint(af)%32))&ag | aoF
	aoG = *(*int32)(unsafe.Add(a, uint32(o)+52))
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = int32(uint32(aoG)>>(uint(af)%32))&ag | aoG
	aoH = *(*int32)(unsafe.Add(a, uint32(o)+56))
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = int32(uint32(aoH)>>(uint(af)%32))&ag | aoH
	aoI = *(*int32)(unsafe.Add(a, uint32(o)+60))
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = int32(uint32(aoI)>>(uint(af)%32))&ag | aoI
	aoJ = *(*int32)(unsafe.Add(a, uint32(o)+64))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = int32(uint32(aoJ)>>(uint(af)%32))&ag | aoJ
	aoK = *(*int32)(unsafe.Add(a, uint32(o)+68))
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = int32(uint32(aoK)>>(uint(af)%32))&ag | aoK
	aoL = *(*int32)(unsafe.Add(a, uint32(o)+72))
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = int32(uint32(aoL)>>(uint(af)%32))&ag | aoL
	aoM = *(*int32)(unsafe.Add(a, uint32(o)+76))
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = int32(uint32(aoM)>>(uint(af)%32))&ag | aoM
	aoN = *(*int32)(unsafe.Add(a, uint32(o)+80))
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = int32(uint32(aoN)>>(uint(af)%32))&ag | aoN
	aoO = *(*int32)(unsafe.Add(a, uint32(o)+84))
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = int32(uint32(aoO)>>(uint(af)%32))&ag | aoO
	aoP = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = int32(uint32(aoP)>>(uint(af)%32))&ag | aoP
	aoQ = *(*int32)(unsafe.Add(a, uint32(o)+92))
	*(*int32)(unsafe.Add(a, uint32(o)+92)) = int32(uint32(aoQ)>>(uint(af)%32))&ag | aoQ
	a7k = *(*int32)(unsafe.Add(a, uint32(hp)+1876))
	if a7k == 0 {
		goto i
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(hp)+1872))
	aoR = -2
	aoS = *(*int32)(unsafe.Add(a, uint32(e5)+16))
	HO = int32(uint32(aoS) >> 10)
	aoT = HO * -1640531527
	if uint32(aoT) <= 1 {
		goto OE
	}
	sC = aoT & aoR
OF:
	aoU = int32(*(*uint8)(unsafe.Add(a, uint32(hp)+1864)))
	sD = int32(uint32(sC) >> (uint(aoU) % 32))
	HP = *(*int32)(unsafe.Add(a, uint32(mQ+sD<<2)))
	if HP == 0 {
		goto i
	}
	aoV = 32 - aoU
	if mQ != 0 {
		goto OG
	}
	aoW = 0
OH:
	HQ = mQ + aoW<<2
	if sC == HP&-2 {
		goto OI
	}
OJ:
	aoX = -1
	aoY = int32(int64(aoX<<(uint(aoV)%32)) ^ int64(aoX))
	aoZ = aoY & (sD + 1)
	ao0 = *(*int32)(unsafe.Add(a, uint32(mQ+aoZ<<2)))
	if ao0 == 0 {
		goto i
	}
	HR = ao0
	sE = aoZ
	HS = 2
OK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if sC == HR&-2 {
		goto OL
	}
OM:
	ao1 = (sE + HS) & aoY
	ao2 = *(*int32)(unsafe.Add(a, uint32(mQ+ao1<<2)))
	if ao2 != 0 {
		HR = ao2
		sE = ao1
		HS = HS + 1
		goto OK
	}
	goto i
On:
	aoA = int32(1) << (uint(aoz) % 32)
	if aoA&8121 != 0 {
		goto OD
	}
	if aoA&6 != 0 {
		goto fM
	}
	goto Oo
OE:
	sC = aoR
	goto OF
OG:
	aoW = int32(1) << (uint(aoV) % 32)
	goto OH
fN:
	if uint32(ao3) < 2 {
		goto i
	}
	ao5 = *(*int32)(unsafe.Add(a, uint32(HQ+ao4<<3)+4))
	if ao5 == 0 {
		goto i
	}
	HT = aoS & 1023
	ao6 = HT << 2
	ao7 = 0
	sF = HT
	HU = ao7
	mR = ao7
ON:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mR+ao6 != 4096 {
		goto OO
	}
	ao9 = sF
OP:
	a7p = m.G0
	sG = a7p - 16
	m.G0 = sG
	*(*int32)(unsafe.Add(a, uint32(sG)+4)) = 1024
	*(*int32)(unsafe.Add(a, uint32(sG))) = ao9
	m.StepsLeft = b - 1
	a7q = Fn10873(m, 8584077, sG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a7q
	base.Wasm_trap_unreachable()
	for {
	}
OI:
	a7l = *(*int32)(unsafe.Add(a, uint32(HQ+sD<<3)))
	if a7l == HO {
		ao3 = HP
		ao4 = sD
		goto fN
	}
	goto OJ
OL:
	a7m = *(*int32)(unsafe.Add(a, uint32(HQ+sE<<3)))
	if a7m == HO {
		ao3 = HR
		ao4 = sE
		goto fN
	}
	goto OM
OQ:
	apa = 4
	apb = HV + apa
	a7r = *(*int32)(unsafe.Add(a, uint32(apb)))
	a7s = *(*int32)(unsafe.Add(a, uint32(ao8+apa)))
	*(*int32)(unsafe.Add(a, uint32(apb))) = a7r & a7s
	apc = 2
	apd = HU + apc
	if apd != 16 {
		sF = sF + apc
		HU = apd
		mR = mR + 8
		goto ON
	}
	goto i
OO:
	HV = mR + (ao5 + ao6)
	a7n = *(*int32)(unsafe.Add(a, uint32(HV)))
	ao8 = o + 32 + mR
	a7o = *(*int32)(unsafe.Add(a, uint32(ao8)))
	*(*int32)(unsafe.Add(a, uint32(HV))) = a7n & a7o
	if HU|1 != 1024-HT {
		goto OQ
	}
	ao9 = sF + 1
	goto OP
Ou:
	sH = ape
	goto Ov
Ow:
	apj = int32(1) << (uint(api) % 32)
	goto Ox
fO:
	if uint32(apq) < 2 {
		goto i
	}
	aps = *(*int32)(unsafe.Add(a, uint32(HY+apr<<3)+4))
	if aps == 0 {
		goto i
	}
	H1 = apf & 1023
	apt = H1 << 2
	sK = H1
	H2 = 0
	mT = -4096
OR:
	t++
	if t&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	apu = mT + (aow + aox)
	a7w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(apu+3904)))))
	if mT+apt != 0 {
		goto OS
	}
	apv = sK
OT:
	a7z = m.G0
	sM = a7z - 16
	m.G0 = sM
	*(*int32)(unsafe.Add(a, uint32(sM)+4)) = 1024
	*(*int32)(unsafe.Add(a, uint32(sM))) = apv
	m.StepsLeft = b - 1
	a7A = Fn10873(m, 8584077, sM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a7A
	base.Wasm_trap_unreachable()
	for {
	}
Oy:
	a7u = *(*int32)(unsafe.Add(a, uint32(HY+sI<<3)))
	if a7u == HW {
		apq = HX
		apr = sI
		goto fO
	}
	goto Oz
OB:
	a7v = *(*int32)(unsafe.Add(a, uint32(HY+sJ<<3)))
	if a7v == HW {
		apq = HZ
		apr = sJ
		goto fO
	}
	goto OC
OU:
	a7B = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[49]))) = a7B & a7y
	apw = 2
	apx = H2 + apw
	if apx != 16 {
		sK = sK + apw
		H2 = apx
		mT = mT + 8
		goto OR
	}
	goto i
OS:
	sL = mT + (aps + apt)
	a7x = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[50]))) = a7x & a7w
	a7y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(apu+3908)))))
	if H2|1 != 1024-H1 {
		goto OU
	}
	apv = sK + 1
	goto OT
Op:
	apy = 0
	goto Oq
Or:
	H3 = apz
	goto Os
Mu:
	m.StepsLeft = b - 1
	Fn1062(m, apC)
	a = m.M
	b = m.StepsLeft
	goto Mv
Mw:
	apD = 0
	*(*int32)(unsafe.Add(a, uint32(k)+2920)) = apD
	a7M = m.G0
	a8 = a7M - 32
	m.G0 = a8
	a7N = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if a7N == 0 {
		goto u
	}
	a7O = *(*int32)(unsafe.Add(a, uint32(k)+108))
	apE = *(*int32)(unsafe.Add(a, uint32(a7O)))
	H6 = apD
OV:
	t++
	if t&1023 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	apF = H6 << 2
	H7 = *(*int32)(unsafe.Add(a, uint32(apF+(apE+572))))
	if H7 != 0 {
		goto OW
	}
	H8 = 0
OX:
	H9 = *(*int32)(unsafe.Add(a, uint32(apE+752+apF)))
	if H9 == 0 {
		goto OY
	}
	apH = *(*int32)(unsafe.Add(a, uint32(H9)+8))
	if apH != 0 {
		goto OZ
	}
	apI = 2
O0:
	apJ = H9
	apK = apH
	apL = apI
O1:
	*(*int32)(unsafe.Add(a, uint32(a8)+24)) = apJ
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = apK
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = H7
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = H8
	if H8 != 0 {
		goto O2
	}
	sR = apL
O3:
	*(*int32)(unsafe.Add(a, uint32(a8)+28)) = sR
	if sR == 2 {
		goto cA
	}
	sS = sR
O4:
	t++
	if t&1023 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(sS) < 2 {
		goto O5
	}
	a8G = m.G0
	sU = a8G - 16
	m.G0 = sU
	*(*int32)(unsafe.Add(a, uint32(sU)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(sU))) = sS
	m.StepsLeft = b - 1
	a8H = Fn10873(m, 8584077, sU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a8H
	base.Wasm_trap_unreachable()
	for {
	}
O6:
	if w != 0 {
		goto O7
	}
O8:
	m.G0 = a8 + 32
	goto Mx
OW:
	a7P = *(*int32)(unsafe.Add(a, uint32(H7)+8))
	H8 = a7P
	goto OX
OY:
	apG = 0
	apJ = apG
	apK = apG
	apL = 2
	goto O1
OZ:
	apI = 1
	goto O0
O2:
	sR = 0
	goto O3
cA:
	ap4 = H6 + 1
	if ap4 != 45 {
		H6 = ap4
		goto OV
	}
	goto O6
O9:
	if mW != 2 {
		sS = mW
		goto O4
	}
	goto cA
Pa:
	a8K = m.G0
	sW = a8K - 16
	m.G0 = sW
	*(*int32)(unsafe.Add(a, uint32(sW)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(sW))) = Iq
	m.StepsLeft = b - 1
	a8L = Fn10873(m, 8584077, sW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a8L
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a8I = m.G0
	sV = a8I - 16
	m.G0 = sV
	*(*int32)(unsafe.Add(a, uint32(sV)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(sV))) = am
	m.StepsLeft = b - 1
	a8J = Fn10873(m, 8584077, sV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a8J
	base.Wasm_trap_unreachable()
	for {
	}
O5:
	Ia = a8 + 12 + sS<<3
	mV = *(*int32)(unsafe.Add(a, uint32(Ia)))
	ac = *(*int32)(unsafe.Add(a, uint32(mV)+16))
	a7Q = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(ac) < uint32(a7Q) {
		goto Pb
	}
Pc:
	a8D = *(*int32)(unsafe.Add(a, uint32(Ia)+4))
	if a8D == mV {
		goto Pd
	}
	a8E = *(*int32)(unsafe.Add(a, uint32(mV)+8))
	ap2 = a8E
Pe:
	*(*int32)(unsafe.Add(a, uint32(Ia))) = ap2
	ap3 = 2
	sT = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	if uint32(sT) <= uint32(ap3) {
		goto Pf
	}
	Iq = sT
Pg:
	mW = sT
	Ir = a8 + 12 + sT<<3
Ph:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mW == Iq {
		goto Pa
	}
	a8F = *(*int32)(unsafe.Add(a, uint32(Ir)))
	if a8F != 0 {
		goto O9
	}
	Is = mW + 1
	*(*int32)(unsafe.Add(a, uint32(a8)+28)) = Is
	if Is != 2 {
		mW = Is
		Ir = Ir + 8
		goto Ph
	}
	goto cA
Pb:
	ah = mV&-1048576 | int32(uint32(mV)>>6)&16380 - 192
	a7R = *(*int32)(unsafe.Add(a, uint32(w)))
	a7S = *(*int32)(unsafe.Add(a, uint32(a7R+ac<<2)))
	a7T = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ah))), base.Ui32(a7S)))
	Ib = ac + 1
	apM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(apM) <= uint32(Ib) {
		am = Ib
		an = apM
		goto b
	}
	a7U = *(*int32)(unsafe.Add(a, uint32(w)))
	apN = 2
	a7V = *(*int32)(unsafe.Add(a, uint32(a7U+Ib<<(uint(apN)%32))))
	a7W = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ah)+4)), base.Ui32(a7V)))
	Ic = ac + apN
	apO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(apO) <= uint32(Ic) {
		am = Ic
		an = apO
		goto b
	}
	a7X = *(*int32)(unsafe.Add(a, uint32(w)))
	a7Y = *(*int32)(unsafe.Add(a, uint32(a7X+Ic<<2)))
	a7Z = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ah)+8)), base.Ui32(a7Y)))
	Id = ac + 3
	apP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(apP) <= uint32(Id) {
		am = Id
		an = apP
		goto b
	}
	a70 = *(*int32)(unsafe.Add(a, uint32(w)))
	a71 = *(*int32)(unsafe.Add(a, uint32(a70+Id<<2)))
	a72 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ah)+12)), base.Ui32(a71)))
	Ie = ac + 4
	apQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(apQ) <= uint32(Ie) {
		am = Ie
		an = apQ
		goto b
	}
	a73 = *(*int32)(unsafe.Add(a, uint32(w)))
	a74 = *(*int32)(unsafe.Add(a, uint32(a73+Ie<<2)))
	a75 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ah)+16)), base.Ui32(a74)))
	If = ac + 5
	apR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(apR) <= uint32(If) {
		am = If
		an = apR
		goto b
	}
	a76 = *(*int32)(unsafe.Add(a, uint32(w)))
	a77 = *(*int32)(unsafe.Add(a, uint32(a76+If<<2)))
	a78 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ah)+20)), base.Ui32(a77)))
	Ig = ac + 6
	apS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(apS) <= uint32(Ig) {
		am = Ig
		an = apS
		goto b
	}
	a79 = *(*int32)(unsafe.Add(a, uint32(w)))
	a8a = *(*int32)(unsafe.Add(a, uint32(a79+Ig<<2)))
	a8b = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ah)+24)), base.Ui32(a8a)))
	Ih = ac + 7
	apT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(apT) <= uint32(Ih) {
		am = Ih
		an = apT
		goto b
	}
	a8c = *(*int32)(unsafe.Add(a, uint32(w)))
	a8d = *(*int32)(unsafe.Add(a, uint32(a8c+Ih<<2)))
	a8e = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ah)+28)), base.Ui32(a8d)))
	Ii = ac + 8
	apU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(apU) <= uint32(Ii) {
		am = Ii
		an = apU
		goto b
	}
	a8f = *(*int32)(unsafe.Add(a, uint32(w)))
	a8g = *(*int32)(unsafe.Add(a, uint32(a8f+Ii<<2)))
	a8h = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ah)+32)), base.Ui32(a8g)))
	Ij = ac + 9
	apV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(apV) <= uint32(Ij) {
		am = Ij
		an = apV
		goto b
	}
	a8i = *(*int32)(unsafe.Add(a, uint32(w)))
	a8j = *(*int32)(unsafe.Add(a, uint32(a8i+Ij<<2)))
	a8k = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ah)+36)), base.Ui32(a8j)))
	Ik = ac + 10
	apW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(apW) <= uint32(Ik) {
		am = Ik
		an = apW
		goto b
	}
	a8l = *(*int32)(unsafe.Add(a, uint32(w)))
	a8m = *(*int32)(unsafe.Add(a, uint32(a8l+Ik<<2)))
	a8n = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ah)+40)), base.Ui32(a8m)))
	Il = ac + 11
	apX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(apX) <= uint32(Il) {
		am = Il
		an = apX
		goto b
	}
	a8o = *(*int32)(unsafe.Add(a, uint32(w)))
	a8p = *(*int32)(unsafe.Add(a, uint32(a8o+Il<<2)))
	a8q = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ah)+44)), base.Ui32(a8p)))
	Im = ac + 12
	apY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(apY) <= uint32(Im) {
		am = Im
		an = apY
		goto b
	}
	a8r = *(*int32)(unsafe.Add(a, uint32(w)))
	a8s = *(*int32)(unsafe.Add(a, uint32(a8r+Im<<2)))
	a8t = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ah)+48)), base.Ui32(a8s)))
	In = ac + 13
	apZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(apZ) <= uint32(In) {
		am = In
		an = apZ
		goto b
	}
	a8u = *(*int32)(unsafe.Add(a, uint32(w)))
	a8v = *(*int32)(unsafe.Add(a, uint32(a8u+In<<2)))
	a8w = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ah)+52)), base.Ui32(a8v)))
	Io = ac + 14
	ap0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(ap0) <= uint32(Io) {
		am = Io
		an = ap0
		goto b
	}
	a8x = *(*int32)(unsafe.Add(a, uint32(w)))
	a8y = *(*int32)(unsafe.Add(a, uint32(a8x+Io<<2)))
	a8z = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ah)+56)), base.Ui32(a8y)))
	Ip = ac + 15
	ap1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(ap1) <= uint32(Ip) {
		am = Ip
		an = ap1
		goto b
	}
	a8A = *(*int32)(unsafe.Add(a, uint32(w)))
	a8B = *(*int32)(unsafe.Add(a, uint32(a8A+Ip<<2)))
	a8C = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ah)+60)), base.Ui32(a8B)))
	goto Pc
Pd:
	ap2 = 0
	goto Pe
Pf:
	Iq = ap3
	goto Pg
O7:
	ap5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if ap5 != 4 {
		goto Pi
	}
Pj:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto O8
Pi:
	m.StepsLeft = b - 1
	Fn1062(m, ap5)
	a = m.M
	b = m.StepsLeft
	goto Pj
My:
	ap6 = int32(1) << (uint(32-a8O) % 32)
	goto Mz
MA:
	sZ = 0
	mX = Iu
	goto cu
MC:
	Iw = sX
	mY = sZ
	s0 = mX
Pk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8R = *(*int32)(unsafe.Add(a, uint32(s0)))
	a8S = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(a8S)
	if a8R == 0 {
		goto Pl
	}
	a8U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a8V = *(*int32)(unsafe.Add(a, uint32(a8U)+28))
	m.StepsLeft = b - 1
	a8W = m.T0[a8V].(func(*base.Module, int32, int32, int32) int32)(m, e+8, s0, 8487296)
	a = m.M
	b = m.StepsLeft
	a8X = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(a8X)
	if a8W != 0 {
		s1 = Iw
		goto fP
	}
	a8Y = int32(*(*uint8)(unsafe.Add(a, uint32(mY))))
	if a8Y&1 != 0 {
		goto Pm
	}
	*(*int32)(unsafe.Add(a, uint32(mY))) = 0
Pn:
	a80 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[46])))
	ap8 = 1
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[46]))) = a80 - ap8
	s1 = ap8
fP:
	ap9 = 4
	s2 = mY + ap9
	mZ = s0 + ap9
Po:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(sY) <= uint32(mZ) {
		goto Pp
	}
	aqa = 4
	a81 = *(*int32)(unsafe.Add(a, uint32(s2)))
	if uint32(a81) < 2 {
		s2 = s2 + aqa
		mZ = mZ + aqa
		goto Po
	}
Pp:
	if mZ != sY {
		Iw = s1
		mY = s2
		s0 = mZ
		goto Pk
	}
	aqb = s1
	goto MD
Pl:
	a8T = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(a8T)
	s1 = Iw
	goto fP
Pm:
	ap7 = 1
	*(*int32)(unsafe.Add(a, uint32(mY))) = ap7
	a8Z = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[51]))) = a8Z + ap7
	goto Pn
ME:
	a82 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[44])))
	m.StepsLeft = b - 1
	Fn1062(m, a82)
	a = m.M
	b = m.StepsLeft
	aqe = 0
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[51]))) = aqe
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[44]))) = aqe
	bfU = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[45]))) = bfU&-256 + 286
	goto cv
MF:
	aqg = 1
	a83 = base.I32_div_u_s(aqf|2, int32(3))
	Ix = aqg << (uint(0-base.I32_clz(a83-aqg)) % 32)
	goto MG
MH:
	aqi = 1
	a88 = base.I32_div_u_s(aqh|2, int32(3))
	Iy = aqi << (uint(0-base.I32_clz(a88-aqi)) % 32)
	goto MI
MJ:
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = 0
	goto MP
MK:
	aqj = int32(1) << (uint(32-a9e) % 32)
	goto ML
MN:
	a9g = *(*int32)(unsafe.Add(a, uint32(m0)))
	if uint32(a9g) < 2 {
		m0 = m0 + 4
		goto MM
	}
	goto MO
MQ:
	aqp = int32(1) << (uint(aqo-a9n) % 32)
	goto MR
MS:
	ID = 0
	s4 = m1
	goto fD
MU:
	a9p = *(*int32)(unsafe.Add(a, uint32(hv)))
	if uint32(a9p) < 2 {
		hv = hv + 4
		goto MT
	}
	goto MV
MW:
	m2 = e + 8
	hw = ID
	s5 = s4
	IE = s3
Pq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aqq = *(*int32)(unsafe.Add(a, uint32(s5)))
	a9r = 1
	*(*uint8)(unsafe.Add(a, uint32(m2)+20)) = uint8(a9r)
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aqq
	if aqq == 0 {
		goto Pr
	}
	a9t = *(*int32)(unsafe.Add(a, uint32(m2)))
	a9u = *(*int32)(unsafe.Add(a, uint32(a9t)+24))
	m.StepsLeft = b - 1
	a9v = m.T0[a9u].(func(*base.Module, int32, int32, int32) int32)(m, m2, L+4, 8441393)
	a = m.M
	b = m.StepsLeft
	a9w = 0
	*(*uint8)(unsafe.Add(a, uint32(m2)+20)) = uint8(a9w)
	if a9v != 0 {
		IF = hw
		IG = s5
		m3 = IE
		goto fQ
	}
	a9x = int32(*(*uint8)(unsafe.Add(a, uint32(hw))))
	if a9x&1 != 0 {
		goto Ps
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = 0
Pt:
	a9z = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aqs = 1
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a9z - aqs
	*(*uint8)(unsafe.Add(a, uint32(L)+29)) = uint8(aqs)
	a9A = *(*int32)(unsafe.Add(a, uint32(L)+12))
	a9B = *(*int32)(unsafe.Add(a, uint32(L)+8))
	a9C = *(*int32)(unsafe.Add(a, uint32(L)+16))
	IF = a9A
	IG = a9B
	m3 = a9C
fQ:
	aqt = 4
	hx = IG + aqt
	m4 = IF + aqt
Pu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = m4
	if uint32(m3) <= uint32(hx) {
		goto Pv
	}
	aqu = 4
	a9D = *(*int32)(unsafe.Add(a, uint32(m4)))
	if uint32(a9D) < 2 {
		hx = hx + aqu
		m4 = m4 + aqu
		goto Pu
	}
Pv:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = hx
	if hx != m3 {
		hw = m4
		s5 = hx
		IE = m3
		goto Pq
	}
	goto MX
Pr:
	a9s = 0
	*(*uint8)(unsafe.Add(a, uint32(m2)+20)) = uint8(a9s)
	IF = hw
	IG = s5
	m3 = IE
	goto fQ
Ps:
	aqr = 1
	*(*int32)(unsafe.Add(a, uint32(hw))) = aqr
	a9y = *(*int32)(unsafe.Add(a, uint32(au)+16))
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = a9y + aqr
	goto Pt
MY:
	a9E = *(*int32)(unsafe.Add(a, uint32(k)+2384))
	a9F = int32(*(*uint8)(unsafe.Add(a, uint32(a9E+aqv-1))))
	aqw = a9F
	goto MZ
Pw:
	a9K = *(*int32)(unsafe.Add(a, uint32(k)+2388))
	if a9K != 0 {
		ao = k
		ca = eR
		m7 = eS
		m8 = eT
		goto S
	}
	aqF = *(*int32)(unsafe.Add(a, uint32(k)+2404))
	if aqF == 0 {
		ao = k
		ca = eR
		m7 = eS
		m8 = eT
		goto S
	}
	a9L = *(*int32)(unsafe.Add(a, uint32(k)+2400))
	a9M = int32(*(*uint8)(unsafe.Add(a, uint32(a9L+aqF-1))))
	if a9M != 128 {
		ao = k
		ca = eR
		m7 = eS
		m8 = eT
		goto S
	}
	a9N = m.G0
	a9 = a9N - 16
	m.G0 = a9
	aqG = *(*int32)(unsafe.Add(a, uint32(d)+2260))
	if aqG != 0 {
		goto Px
	}
	aqJ = 0
	m.StepsLeft = b - 1
	Fn10874(m, aqJ, aqJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Py:
	aqE = 0
	m.StepsLeft = b - 1
	Fn10874(m, aqE, aqE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Pz:
	aqD = 0
	m.StepsLeft = b - 1
	Fn10874(m, aqD, aqD)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M0:
	bfX = int64(*(*int32)(unsafe.Add(a, uint32(m5)+8)))
	bfY = *(*int64)(unsafe.Add(a, uint32(m5)))
	avg = bfX + bfY*1000000000
	aqx = d - -64 + hy<<3
	K5 = *(*int64)(unsafe.Add(a, uint32(aqx)))
	if uint64(avg) < uint64(K5) {
		goto PA
	}
	va = avg
PB:
	if hy != 0 {
		goto PC
	}
	*(*int64)(unsafe.Add(a, uint32(d)+1088)) = va
	aqz = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if aqz == 0 {
		goto Py
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = aqz - 1
	bfZ = *(*int64)(unsafe.Add(a, uint32(d)+64))
	K6 = bfZ
PD:
	avh = 9223372036854775807
	vb = va - K6
	if uint64(avh) <= uint64(vb) {
		goto PE
	}
	avi = vb
PF:
	if 0 < vb {
		goto PG
	}
	avj = vb
PH:
	if uint64(K6) < uint64(va) {
		goto PI
	}
	K7 = avj
PJ:
	aqA = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if aqA != 0 {
		goto PK
	}
PL:
	*(*int64)(unsafe.Add(a, uint32(aqx))) = 0
	aqC = d + hy<<3
	bf1 = *(*int64)(unsafe.Add(a, uint32(aqC)+1104))
	*(*int64)(unsafe.Add(a, uint32(aqC)+1104)) = bf1 + K7
	m.G0 = m5 + 16
	goto Pw
PA:
	a9I = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(a9I)
	va = K5
	goto PB
PC:
	aqy = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if aqy == 0 {
		goto Pz
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = aqy - 1
	K6 = K5
	goto PD
PE:
	avi = avh
	goto PF
PG:
	avj = int64(-9223372036854775807 - 1)
	goto PH
PI:
	K7 = avi
	goto PJ
PK:
	a9J = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aqB = a9J + aqA*2176 + hy<<3 - 2072
	bf0 = *(*int64)(unsafe.Add(a, uint32(aqB)))
	*(*int64)(unsafe.Add(a, uint32(aqB))) = bf0 + K7
	goto PL
PM:
	ao = k
	ca = eR
	m7 = eS
	m8 = eT
	goto S
fR:
	m.StepsLeft = b - 1
	Fn10874(m, aqK, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Px:
	IH = aqG - 1
	*(*int32)(unsafe.Add(a, uint32(d)+2260)) = IH
	if IH == 0 {
		goto fS
	}
	II = IH
PN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9O = *(*int32)(unsafe.Add(a, uint32(d)+2256))
	IJ = int32(*(*uint8)(unsafe.Add(a, uint32(a9O+II-1))))
	if uint32((IJ-127)&255) < 2 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2260)) = II - 1
	if IJ != 0 {
		goto PO
	}
	avk = *(*int64)(unsafe.Add(a, uint32(d)+1088))
	m.StepsLeft = b - 1
	a9P = Fn914(m, 25349928, a9)
	a = m.M
	b = m.StepsLeft
	bf2 = *(*int64)(unsafe.Add(a, uint32(d)+1096))
	avl = 9223372036854775807
	bf3 = int64(*(*int32)(unsafe.Add(a, uint32(a9)+8)))
	bf4 = *(*int64)(unsafe.Add(a, uint32(a9)))
	avm = bf3 + bf4*1000000000
	vc = avm - avk
	if uint64(avl) <= uint64(vc) {
		goto PP
	}
	avn = vc
PQ:
	if 0 < vc {
		goto PR
	}
	avo = vc
PS:
	if uint64(avk) < uint64(avm) {
		goto PT
	}
	avp = avo
PU:
	*(*int64)(unsafe.Add(a, uint32(d)+1096)) = bf2 + avp
	aqH = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if aqH == 0 {
		goto PV
	}
	a9S = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	a9T = int32(*(*uint8)(unsafe.Add(a, uint32(a9S+aqH-1))))
	m.StepsLeft = b - 1
	a9U = Fn914(m, 25349928, a9)
	a = m.M
	b = m.StepsLeft
	bf7 = int64(*(*int32)(unsafe.Add(a, uint32(a9)+8)))
	bf8 = *(*int64)(unsafe.Add(a, uint32(a9)))
	K8 = bf7 + bf8*1000000000
	m6 = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if a9T == 127 {
		goto PW
	}
	if m6 == 0 {
		goto PX
	}
	a9V = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	IK = int32(*(*uint8)(unsafe.Add(a, uint32(a9V+m6-1))))
	if 127 <= uint32(IK) {
		aqK = IK
		goto fR
	}
	avq = *(*int64)(unsafe.Add(a, uint32(d - -64 + IK<<3)))
	if uint64(avq) <= uint64(K8) {
		goto PY
	}
	a9W = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(a9W)
	s6 = m6
	vd = avq
cB:
	a9X = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	a9Y = 0
	*(*uint8)(unsafe.Add(a, uint32(a9X+s6))) = uint8(a9Y)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = vd
	a9Z = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = a9Z + 1
PZ:
	aqI = *(*int32)(unsafe.Add(a, uint32(d)+2260))
	if aqI != 0 {
		II = aqI
		goto PN
	}
fS:
	m.G0 = a9 + 16
	goto PM
PO:
	m.StepsLeft = b - 1
	Fn3730(m, d, IJ)
	a = m.M
	b = m.StepsLeft
	goto PZ
PP:
	avn = avl
	goto PQ
PR:
	avo = int64(-9223372036854775807 - 1)
	goto PS
PT:
	avp = avn
	goto PU
PV:
	m.StepsLeft = b - 1
	a9Q = Fn914(m, 25349928, a9)
	a = m.M
	b = m.StepsLeft
	bf5 = int64(*(*int32)(unsafe.Add(a, uint32(a9)+8)))
	bf6 = *(*int64)(unsafe.Add(a, uint32(a9)))
	a9R = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	s6 = a9R
	vd = bf5 + bf6*1000000000
	goto cB
PW:
	s6 = m6
	vd = K8
	goto cB
PX:
	aqK = 127
	goto fR
PY:
	s6 = m6
	vd = K8
	goto cB
LJ:
	a90 = *(*int32)(unsafe.Add(a, uint32(aqN)+8))
	aqO = a90
	goto LK
LL:
	a91 = *(*int32)(unsafe.Add(a, uint32(aqP)+8))
	aqQ = a91
	goto LM
LO:
	a93 = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aqR+(bR+212)))), uint32(a93))
	goto LP
LQ:
	avs = avr
	goto LR
LS:
	aqS = dx
	goto LT
LV:
	IM = aqS + 1
	goto LW
Kp:
	baj = m.G0
	td = baj - 16
	m.G0 = td
	*(*int32)(unsafe.Add(a, uint32(td)+4)) = arg
	*(*int32)(unsafe.Add(a, uint32(td))) = ca
	m.StepsLeft = b - 1
	bak = Fn10873(m, 8584077, td)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = bak
	base.Wasm_trap_unreachable()
	for {
	}
Kl:
	IO = ca + 1
	if uint32(m9) < uint32(IO) {
		goto P0
	}
	ard = IO
P1:
	*(*int32)(unsafe.Add(a, uint32(ao)+2428)) = ard
	goto Km
P0:
	na = IO - m9
	bab = *(*int32)(unsafe.Add(a, uint32(ao)+2432))
	if uint32(bab-m9) < uint32(na) {
		goto P2
	}
	aq7 = m9
P3:
	bad = *(*int32)(unsafe.Add(a, uint32(ao)+2424))
	aq8 = 3
	tb = bad + aq7<<(uint(aq8)%32)
	aq9 = tb + na<<(uint(aq8)%32)
	ara = tb + 8
	if uint32(ara) < uint32(aq9) {
		goto P4
	}
	arb = ara
P5:
	arc = (arb+(tb^-1))&-8 + 8
	if arc != 0 {
		goto P6
	}
P7:
	bae = *(*int32)(unsafe.Add(a, uint32(ao)+2428))
	ard = bae + na
	goto P1
P2:
	IP = 1
	if na != IP {
		goto P8
	}
	IS = *(*int32)(unsafe.Add(a, uint32(bS)))
	if IS == 8 {
		IX = IP
		goto fT
	}
	nb = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if nb == 0 {
		goto P9
	}
	if 134217727 < uint32(nb) {
		goto Qa
	}
	IT = 1
	aq0 = nb << 4
	s8 = nb
	nc = IS
	s9 = nb<<(uint(IT)%32) | base.B2i32(7 < uint32(IT<<(uint(0-base.I32_clz(aq0-IT))%32)-aq0))
fU:
	m.StepsLeft = b - 1
	IU = Fn1061(m, s9<<3)
	a = m.M
	b = m.StepsLeft
	if IU == 0 {
		goto Qb
	}
	if s8 != 0 {
		goto Qc
	}
Qd:
	m.StepsLeft = b - 1
	Fn1062(m, nc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = s9
	*(*int32)(unsafe.Add(a, uint32(bS))) = IU
Qe:
	I1 = 1
fV:
	ta = I1
cC:
	if ta == 0 {
		goto Kw
	}
	bac = *(*int32)(unsafe.Add(a, uint32(ao)+2428))
	aq7 = bac
	goto P3
fT:
	m.StepsLeft = b - 1
	IY = Fn1061(m, IX<<3)
	a = m.M
	b = m.StepsLeft
	if IY == 0 {
		goto Qf
	}
	aq3 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if aq3 != 0 {
		goto Qg
	}
Qh:
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = IX
	*(*int32)(unsafe.Add(a, uint32(bS))) = IY
	goto Qe
P8:
	IQ = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	IR = na + IQ
	if base.B2i32(uint32(IR) < uint32(IQ))|base.B2i32(134217727 < uint32(IR)) != 0 {
		I1 = 0
		goto fV
	}
	aqV = 0
	aqW = 3
	aqX = (aqV - base.I32_clz(IR<<(uint(aqW)%32)-1)) & 31
	if uint32(aqX) < uint32(aqW) {
		I1 = aqV
		goto fV
	}
	aqY = int32(uint32(int32(1)<<(uint(aqX)%32)) >> 3)
	aqZ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if aqZ != 8 {
		s8 = IQ
		nc = aqZ
		s9 = aqY
		goto fU
	}
	IX = aqY
	goto fT
P9:
	s8 = 0
	nc = IS
	s9 = IP
	goto fU
Qa:
	ta = 0
	goto cC
Qb:
	ta = 0
	goto cC
Qc:
	IV = nc
	IW = IU
Qi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf9 = *(*int64)(unsafe.Add(a, uint32(IV)))
	*(*int64)(unsafe.Add(a, uint32(IW))) = bf9
	aq1 = 8
	aq2 = IV + aq1
	if uint32(aq2) < uint32(nc+s8<<3) {
		IV = aq2
		IW = IW + aq1
		goto Qi
	}
	goto Qd
Qf:
	ta = 0
	goto cC
Qg:
	aq4 = 8
	IZ = aq4
	I0 = IY
Qj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bga = *(*int64)(unsafe.Add(a, uint32(IZ)))
	*(*int64)(unsafe.Add(a, uint32(I0))) = bga
	aq5 = 8
	aq6 = IZ + aq5
	if uint32(aq6) < uint32(aq3<<3+aq4) {
		IZ = aq6
		I0 = I0 + aq5
		goto Qj
	}
	goto Qh
P4:
	arb = aq9
	goto P5
P6:
	base.MemoryFill(m, tb, int32(0), arc)
	goto P7
Kn:
	bah = m.G1
	*(*int32)(unsafe.Add(a, uint32(bah+40))) = arf
	goto Ko
Kq:
	avA = avw
	goto Kr
Ks:
	avB = int64(-9223372036854775807 - 1)
	goto Kt
Ku:
	avC = avA
	goto Kv
ga:
	arm = 0
	goto gb
gd:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ge
gf:
	arq = 0
	goto gg
gi:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto gj
}
func Fn5372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dJ, kY, c, aK, n, o, j, dK, kZ, k0, bD, dL, k1, bE, dM, bF int32
	var bG, dN, dO, dP, dQ, dR, k2, bH, bI, aL, dS, dT, X, aM, aN, dU int32
	var I, dV, dW, dX, dY, dZ, d0, Y, bJ, d1, d2, d3, bK, d4, Z, bL int32
	var d5, d6, d7, aa, d8, ab, k, ac, d9, ea, bM, bN, eb, J, ec, ed int32
	var ee, ef, eg, ad, bO, eh, ei, bP, ej, ek, bQ, ae, el, em, en, eo int32
	var ep, eq, k3, er, es, aO, bR, k4, et, k5, aP, eu, ev, ew, bS, bT int32
	var ex, bU, ey, ez, bV, eA, eB, eC, bW, bX, eD, eE, bY, k6, k7, af int32
	var k8, f, ag, k9, bZ, eF, eG, la, eH, eI, lb, b0, lc, ah, eJ, b1 int32
	var eK, eL, ld, le, eM, lf, lg, lh, li, A, lj, b2, eN, eO, lk, eP int32
	var ll, b3, eQ, eR, lm, ln, eS, eT, lo, aQ, b4, eU, lp, b5, lq, v int32
	var lr, ai, ls, g, aj, lt, b6, eV, eW, lu, eX, eY, lv, b7, lw, ak int32
	var eZ, b8, e0, e1, lx, ly, e2, lz, lA, lB, lC, B, lD, b9, e3, e4 int32
	var lE, e5, lF, ca, e6, e7, lG, lH, e8, e9, lI, aR, cb, fa, lJ, cc int32
	var lK, C, fb, aS, cd, aT, lL, lM, lN, lO, fc, fd, fe, aU, ce, cf int32
	var ff, fg, fh, lP, cg, fi, fj, lQ, fk, ch, h, e, lR, ci, p, fl int32
	var d, fm, fn, al, fo, am, l, an, fp, fq, cj, ck, fr, K, fs, ft int32
	var fu, fv, fw, ao, cl, fx, fy, cm, fz, fA, cn, ap, fB, fC, fD, fE int32
	var fF, fG, lS, fH, fI, aV, co, lT, fJ, lU, aW, fK, fL, fM, cp, cq int32
	var fN, cr, fO, fP, cs, fQ, fR, fS, ct, cu, fT, fU, fV, w, fW, cv int32
	var cw, fX, lV, fY, cx, fZ, aX, cy, aq, G, f0, lW, f1, f2, cz, L int32
	var x, aY, y, f3, N, aZ, f4, H, O, f5, f6, a0, cA, a1, f7, cB int32
	var f8, f9, ga, gb, gc, gd, lX, ge, cC, gf, gg, a2, gh, gi, lY, gj int32
	var gk, gl, gm, gn, gp, gq, lZ, gr, l3, gs, gt, gu, gv, gw, gx, l4 int32
	var gy, l5, a3, l6, gz, gA, a4, cD, a5, a6, gB, gC, l7, gD, gE, a7 int32
	var gF, gG, gH, cE, gI, a8, cF, l8, l9, gJ, a9, ma, i, mb, gK, gL int32
	var gM, cG, gN, gO, q, ar, ba, gP, gQ, gR, gS, gT, r, as, gU, gV int32
	var cH, cI, gW, P, gX, gY, gZ, g0, g1, g2, g3, at, cJ, g4, g5, cK int32
	var g6, g7, au, cL, g8, g9, ha, hb, bb, cM, hc, bc, mc, hd, Q, cN int32
	var he, R, hf, hg, hh, S, hi, cO, D, cP, hj, cQ, bd, hk, hl, be int32
	var md, cR, hm, cS, hn, ho, me, bf, bg, hp, hq, cT, av, hr, bh, bi int32
	var hs, ht, hu, cU, hv, hw, hx, hy, aw, bj, hz, hA, hB, hC, cV, hD int32
	var hE, hF, hG, ax, bk, hH, hI, hJ, hK, cW, hL, hM, hN, hO, mf, hP int32
	var cX, mg, mh, mi, cY, cZ, hQ, bl, bm, z, hR, hS, mj, mk, c0, hT int32
	var hU, bn, ay, hV, c1, ml, hW, mm, mn, mo, hX, mp, hY, c2, hZ, h0 int32
	var h1, h2, h3, h4, c3, h5, h6, az, h7, h8, h9, ia, ib, mq, mr, ic int32
	var id, ms, ie, ig, ih, ii, c4, ij, ik, s, aA, bo, il, im, in, io int32
	var ip, t, aB, iq, ir, c5, c6, is, T, it, iu, iv, iw, ix, iy, iz int32
	var aC, c7, iA, iB, c8, iC, iD, aD, c9, iE, iF, iG, iH, bp, da, iI int32
	var bq, mt, iJ, U, db, iK, V, iL, iM, iN, W, iO, dc, E, dd, iP int32
	var de, br, iQ, iR, bs, mu, df, iS, dg, iT, iU, mv, bt, bu, iV, iW int32
	var dh, aE, iX, bv, bw, iY, iZ, i0, di, i1, i2, i3, i4, aF, bx, i5 int32
	var i6, i7, i8, dj, i9, ja, jb, jc, aG, by, jd, je, jf, jg, dk, jh int32
	var ji, jj, jk, mw, jl, jm, jn, bz, dl, jo, jp, jq, dm, dn, jr, js int32
	var jt, ju, mx, jv, my, do, jw, bA, bB, jx, jy, mz, mA, jz, jA, dp int32
	var dq, dr, bC, ds, mB, dt, aH, mC, mD, du, jB, aI, mE, dv, aJ, mF int32
	var dw, jC, jD, mG, jE, jF, mH, mI, mJ, F, jG, jH, dx, dy, jI, u int32
	var mK, jJ, jK, jL, jM, mL, jN, jO, jP, jQ, jR, jS, mM, jT, mN, jU int64
	var jV, jW, jX, mO, mP, mQ, dz, jY, jZ, j0, j1, dA, j2, j3, mR, j4 int64
	var mS, j5, j6, dB, j7, mT, j8, j9, ka, kb, mU, mV, kc, kd, mW, mX int64
	var ke, kf, dC, kg, kh, mY, mZ, ki, kj, kk, kl, m0, m1, km, m2, m3 int64
	var kn, ko, dD, kp, m4, m5, kq, kr, ks, kt, m6, m7, m8, dE, ku, kv int64
	var kw, kx, dF, ky, kz, m9, kA, na, kB, kC, dG, kD, nb, kE, kF, kG int64
	var kH, nc, nd, kI, kJ, ne, nf, kK, kL, dH, kM, kN, ng, nh, kO, kP int64
	var kQ, kR, ni, nj, kS, nk, nl, kT, kU, dI, kV, nm, nn, kW, kX int64
	_, _, _ = k0, md, mu
	dJ = 0
	kY = m.G0
	c = kY - 384
	m.G0 = c
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if n == dJ {
		goto E
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if j == 0 {
		u = o
		goto a
	}
	if j != n {
		goto F
	}
	dK = n<<2 - 4
	kZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	k0 = base.B2i32(uint32(n) < 3)
	if uint32(n) < 3 {
		goto G
	}
	bD = kZ
H:
	if bD != 0 {
		goto I
	}
	dL = 4
J:
	k1 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if uint32(n) < 3 {
		goto K
	}
	bE = k1
L:
	if bE != 0 {
		goto M
	}
	dM = 4
N:
	bF = dK + dL
	bG = dK + dM
	dN = n + 1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = dN - 1
	if dO == 0 {
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bG)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bF)))
	dR = 4
	if dP == dQ {
		bF = bF - dR
		bG = bG - dR
		dN = dO
		goto O
	}
	if uint32(dQ) <= uint32(dP) {
		u = o
		goto a
	}
p:
	if n == 1 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 68719476736
	aS = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aS
	cd = 0
	aT = j + 1
	if aT == cd {
		goto Q
	}
	if 17 <= uint32(aT) {
		goto R
	}
	fc = o
	fd = cd
	fe = aS
S:
	aU = fc
	ce = fd + aT
	cf = fe
T:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ce
	if uint32(j) <= uint32(ce) {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619111
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 384
	m.StepsLeft = b
	return u
E:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 696, 0, 1)
	a = m.M
	b = m.StepsLeft
	u = dJ
	goto a
F:
	if 0 <= j-n {
		goto p
	}
	u = o
	goto a
G:
	bD = o + 8
	goto H
I:
	dL = bD
	goto J
K:
	bE = aK + 8
	goto L
M:
	dM = bE
	goto N
P:
	k2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(j) < 3 {
		goto V
	}
	bH = k2
W:
	if bH != 0 {
		goto X
	}
	bI = 4
Y:
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if j == 1 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = j
	mK = *(*int64)(unsafe.Add(a, uint32(c)+308))
	*(*int64)(unsafe.Add(a, uint32(c))) = mK
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1 < uint32(aa) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8595808
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bH = o + 8
	goto W
X:
	bI = bH
	goto Y
q:
	if bY != 0 {
		goto ab
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1313)))
	if ls != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	lK = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	C = lK
j:
	if C == 0 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	fb = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C))), uint32(fb))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = fb
	u = C
	goto a
Z:
	dS = *(*int32)(unsafe.Add(a, uint32(bI)))
	dT = 0
	X = base.I32_clz(aL)
	if X != 0 {
		goto ae
	}
	aM = dT
af:
	aN = aL << (uint(X) % 32)
	dU = 16
	I = int32(uint32(aN) >> (uint(dU) % 32))
	dV = base.I32_div_u_s(aM, I)
	dW = dS << (uint(X) % 32)
	dX = 65535
	dY = dW & dX
	dZ = int32(uint32(dW) >> (uint(dU) % 32))
	d0 = aN & dX
	Y = dV
	bJ = aM - dV*I
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(Y) <= 65535)&base.B2i32(uint32(Y*d0) <= uint32(bJ<<16|dZ)) == 0 {
		goto ah
	}
	d3 = Y
ai:
	bK = aM<<16 | dZ - d3*aN
	d4 = base.I32_div_u_s(bK, I)
	Z = d4
	bL = bK - d4*I
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(Z) <= 65535)&base.B2i32(uint32(Z*d0) <= uint32(bL<<16|dY)) == 0 {
		goto ak
	}
	d7 = Z
al:
	bY = int32(uint32(bK<<16|dY-d7*aN) >> (uint(X) % 32))
	goto q
ae:
	aM = int32(uint32(dS) >> (uint(dT-X) % 32))
	goto af
ah:
	d1 = Y - 1
	d2 = I + bJ
	if uint32(d2) < 65536 {
		Y = d1
		bJ = d2
		goto ag
	}
	d3 = d1
	goto ai
ak:
	d5 = Z - 1
	d6 = I + bL
	if uint32(d6) < 65536 {
		Z = d5
		bL = d6
		goto aj
	}
	d7 = d5
	goto al
am:
	bY = int32(uint32(eE) >> (uint(ab) % 32))
	goto q
aa:
	d8 = 0
	ab = base.I32_clz(aL)
	k = aL << (uint(ab) % 32)
	ac = base.I32_clz(k)
	if ac != 0 {
		goto an
	}
	d9 = d8
ao:
	ea = -1
	bM = int32(int64(d9) | int64(int32(int64(k)^int64(ea))<<(uint(ac)%32)))
	bN = k << (uint(ac) % 32)
	eb = 16
	J = int32(uint32(bN) >> (uint(eb) % 32))
	ec = base.I32_div_u_s(bM, J)
	ed = 65535
	ee = bN & ed
	ef = ea << (uint(ac) % 32)
	eg = int32(uint32(ef) >> (uint(eb) % 32))
	ad = ec
	bO = bM - ec*J
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(ad) <= 65535)&base.B2i32(uint32(ad*ee) <= uint32(bO<<16|eg)) == 0 {
		goto aq
	}
	bP = ad
ar:
	ej = bM<<16 | eg - bP*bN
	ek = base.I32_div_u_s(ej, J)
	bQ = ej - ek*J
	ae = ek
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(ae) <= 65535)&base.B2i32(uint32(ae*ee) <= uint32(bQ<<16|ef&ed)) == 0 {
		goto at
	}
	en = ae
au:
	eo = en + bP<<16
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab != 0 {
		goto av
	}
	bU = aa<<2 + ep - 4
	ey = 0
	ez = aa
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = base.I64_extend_i32_u(ey)
	jM = jL * base.I64_extend_i32_u(eo)
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	eA = bV + base.I32_wrap_i64(jM)
	eB = k*(base.I32_wrap_i64(int64(uint64(jM)>>32)+jL+base.I64_extend_i32_u(base.B2i32(uint32(eA) < uint32(bV))))^-1) + bV
	if uint32(eA) < uint32(eB) {
		goto ax
	}
	eC = 0
ay:
	bW = eC + eB
	if uint32(k) <= uint32(bW) {
		goto az
	}
	bX = bW
aA:
	eD = ez - 1
	if eD != 0 {
		bU = bU - 4
		ey = bX
		ez = eD
		goto aw
	}
	eE = bX
aB:
	goto am
an:
	d9 = int32(base.Ui32(int32(-1)) >> (uint(d8-ac) % 32))
	goto ao
aq:
	eh = ad - 1
	ei = bO + J
	if uint32(ei) < 65536 {
		ad = eh
		bO = ei
		goto ap
	}
	bP = eh
	goto ar
at:
	el = ae - 1
	em = bQ + J
	if uint32(em) < 65536 {
		bQ = em
		ae = el
		goto as
	}
	en = el
	goto au
av:
	eq = ep + aa<<2
	k3 = *(*int32)(unsafe.Add(a, uint32(eq-4)))
	er = 32 - ab
	es = int32(uint32(k3) >> (uint(er) % 32))
	aO = eq - 8
	bR = aa
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	et = k4 << (uint(ab) % 32)
	if bR != 1 {
		goto aD
	}
	aP = et
aE:
	jJ = base.I64_extend_i32_u(es)
	jK = jJ * base.I64_extend_i32_u(eo)
	eu = aP + base.I32_wrap_i64(jK)
	ev = k*(base.I32_wrap_i64(int64(uint64(jK)>>32)+jJ+base.I64_extend_i32_u(base.B2i32(uint32(eu) < uint32(aP))))^-1) + aP
	if uint32(eu) < uint32(ev) {
		goto aF
	}
	ew = 0
aG:
	bS = ew + ev
	if uint32(k) <= uint32(bS) {
		goto aH
	}
	bT = bS
aI:
	ex = bR - 1
	if ex != 0 {
		es = bT
		aO = aO - 4
		bR = ex
		goto aC
	}
	eE = bT
	goto aB
aD:
	k5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = int32(int64(int32(uint32(k5)>>(uint(er)%32))) | int64(et))
	goto aE
aF:
	ew = k
	goto aG
aH:
	bT = bS - k
	goto aI
ax:
	eC = k
	goto ay
az:
	bX = bW - k
	goto aA
ab:
	k6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1313)))
	if k8 != 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	lq = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	v = lq
k:
	if v == 0 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	lr = k7 & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v))), uint32(lr))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 1
	u = v
	goto a
aJ:
	f = af + 1424
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	k9 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	eF = bZ + 24
	if uint32(eF) <= uint32(k9) {
		goto aL
	}
	b0 = 1
	lc = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	eJ = Fn3680(m, ah)
	a = m.M
	b = m.StepsLeft
	if eJ == 99 {
		goto aM
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if lf != 0 {
		goto e
	}
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, lg+832, eJ)
	a = m.M
	b = m.StepsLeft
	lh = *(*int32)(unsafe.Add(a, _consts[52]))
	li = int32(*(*uint8)(unsafe.Add(a, uint32(lc+lh))))
	if li != 1 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	lj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	eN = b2 + 8
	eO = b2 + 24
	if uint32(eO) <= uint32(lj) {
		goto aN
	}
	m.StepsLeft = b - 1
	ll = Fn3680(m, A)
	a = m.M
	b = m.StepsLeft
	if ll != 99 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	eQ = b3 + 8
	eR = b3 + 24
	lm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(lm) < uint32(eR) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eR
	*(*int32)(unsafe.Add(a, uint32(b3))) = b0 | f
	ln = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eS = ln + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eS
	if eS != 200 {
		aQ = eQ
		goto f
	}
	eT = eQ
aO:
	b4 = A
	eU = eT
aP:
	lp = *(*int32)(unsafe.Add(a, uint32(b4)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = lp
	*(*int32)(unsafe.Add(a, uint32(b4)+156)) = f
	b5 = eU
r:
	v = b5
	goto k
aL:
	*(*int32)(unsafe.Add(a, uint32(ag))) = eF
	eG = 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = f | eG
	la = *(*int32)(unsafe.Add(a, uint32(af)+1440))
	eH = la + eG
	*(*int32)(unsafe.Add(a, uint32(af)+1440)) = eH
	eI = bZ + 8
	if eH != 200 {
		v = eI
		goto k
	}
	lb = *(*int32)(unsafe.Add(a, uint32(ag)+156))
	*(*int32)(unsafe.Add(a, uint32(af)+1432)) = lb
	*(*int32)(unsafe.Add(a, uint32(ag)+156)) = f
	v = eI
	goto k
f:
	b5 = aQ
	goto r
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	eK = b1 + 8
	eL = b1 + 24
	ld = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if uint32(ld) < uint32(eL) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eL
	*(*int32)(unsafe.Add(a, uint32(b1))) = b0 | f
	le = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eM = le + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eM
	if eM != 200 {
		aQ = eK
		goto f
	}
	b4 = ah
	eU = eK
	goto aP
aQ:
	b5 = 0
	goto r
e:
	m.StepsLeft = b - 1
	lo = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	aQ = lo
	goto f
aN:
	*(*int32)(unsafe.Add(a, uint32(A))) = eO
	*(*int32)(unsafe.Add(a, uint32(b2))) = b0 | f
	lk = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eP = lk + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eP
	if eP == 200 {
		eT = eN
		goto aO
	}
	aQ = eN
	goto f
aK:
	u = 0
	goto a
ac:
	g = ai + 1424
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	lt = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	eV = b6 + 24
	if uint32(eV) <= uint32(lt) {
		goto aR
	}
	b7 = 1
	lw = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	eZ = Fn3680(m, ak)
	a = m.M
	b = m.StepsLeft
	if eZ == 99 {
		goto aS
	}
	lz = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if lz != 0 {
		goto g
	}
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, lA+832, eZ)
	a = m.M
	b = m.StepsLeft
	lB = *(*int32)(unsafe.Add(a, _consts[52]))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(lw+lB))))
	if lC != 1 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	lD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	e3 = b9 + 8
	e4 = b9 + 24
	if uint32(e4) <= uint32(lD) {
		goto aT
	}
	m.StepsLeft = b - 1
	lF = Fn3680(m, B)
	a = m.M
	b = m.StepsLeft
	if lF != 99 {
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(B)))
	e6 = ca + 8
	e7 = ca + 24
	lG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(lG) < uint32(e7) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = e7
	*(*int32)(unsafe.Add(a, uint32(ca))) = b7 | g
	lH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e8 = lH + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e8
	if e8 != 200 {
		aR = e6
		goto h
	}
	e9 = e6
aU:
	cb = B
	fa = e9
aV:
	lJ = *(*int32)(unsafe.Add(a, uint32(cb)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = lJ
	*(*int32)(unsafe.Add(a, uint32(cb)+156)) = g
	cc = fa
s:
	C = cc
	goto j
aR:
	*(*int32)(unsafe.Add(a, uint32(aj))) = eV
	eW = 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = g | eW
	lu = *(*int32)(unsafe.Add(a, uint32(ai)+1440))
	eX = lu + eW
	*(*int32)(unsafe.Add(a, uint32(ai)+1440)) = eX
	eY = b6 + 8
	if eX != 200 {
		C = eY
		goto j
	}
	lv = *(*int32)(unsafe.Add(a, uint32(aj)+156))
	*(*int32)(unsafe.Add(a, uint32(ai)+1432)) = lv
	*(*int32)(unsafe.Add(a, uint32(aj)+156)) = g
	C = eY
	goto j
h:
	cc = aR
	goto s
aS:
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	e0 = b8 + 8
	e1 = b8 + 24
	lx = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if uint32(lx) < uint32(e1) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = e1
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7 | g
	ly = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e2 = ly + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e2
	if e2 != 200 {
		aR = e0
		goto h
	}
	cb = ak
	fa = e0
	goto aV
aW:
	cc = 0
	goto s
g:
	m.StepsLeft = b - 1
	lI = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	aR = lI
	goto h
aT:
	*(*int32)(unsafe.Add(a, uint32(B))) = e4
	*(*int32)(unsafe.Add(a, uint32(b9))) = b7 | g
	lE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e5 = lE + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e5
	if e5 == 200 {
		e9 = e3
		goto aU
	}
	aR = e3
	goto h
ad:
	u = 0
	goto a
t:
	jI = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if jI == aS {
		u = dy
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, jI)
	a = m.M
	b = m.StepsLeft
	u = dy
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = n
	jy = c + 84
	mz = *(*int32)(unsafe.Add(a, uint32(l1)))
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(jy)))
	if jA != 0 {
		goto aX
	}
	dp = 4
aY:
	dq = jz<<2 + 4
	dr = jz + 1
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dr == 1 {
		goto a0
	}
	bC = dr - 1
	ds = dq - 4
	mB = *(*int32)(unsafe.Add(a, uint32(dq+dp-8)))
	if mB == 0 {
		dq = ds
		dr = bC
		goto aZ
	}
	dt = 0
	m.StepsLeft = b - 1
	aH = Fn5350(m, l0, bC, int32(uint32(mA&8)>>3), dt)
	a = m.M
	b = m.StepsLeft
	if aH == dt {
		jH = dt
		goto u
	}
	mC = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if mC != bC {
		goto a1
	}
	if ds != 0 {
		goto a2
	}
a3:
	dx = aH
v:
	dy = dx
	goto t
a4:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619111
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	dy = 0
	goto t
Q:
	aU = o
	ce = cd
	cf = aS
	goto T
R:
	m.StepsLeft = b - 1
	lL = Fn11123(m, c+84, aT, 32)
	a = m.M
	b = m.StepsLeft
	if lL == 0 {
		goto w
	}
	lM = *(*int32)(unsafe.Add(a, uint32(c)+84))
	lN = *(*int32)(unsafe.Add(a, uint32(c)+88))
	lO = *(*int32)(unsafe.Add(a, uint32(l1)))
	fc = lO
	fd = lN
	fe = lM
	goto S
i:
	jx = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if bB != jx {
		goto a5
	}
a6:
	if bA != 0 {
		goto b
	}
	goto w
x:
	ma = *(*int32)(unsafe.Add(a, uint32(fW)))
	i = base.I32_clz(ma)
	if i == 0 {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 68719476736
	cX = c + 208
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = cX
	if 17 <= uint32(h) {
		goto a8
	}
	cY = cX
	cZ = 0
a9:
	hQ = h + cZ
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = hQ
	if uint32(hQ) < uint32(cZ) {
		goto a4
	}
	if cY != 0 {
		goto ba
	}
	bl = 4
bb:
	bm = h - 2
	z = 32 - i
	if w&1 != 0 {
		goto bc
	}
	c0 = w
bd:
	if bm != 0 {
		goto be
	}
bf:
	mp = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = mp << (uint(i) % 32)
	hY = 1
	c2 = e - hY
	hZ = d + c2<<2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if c2&hY != 0 {
		goto bg
	}
	h4 = h0
	c3 = c2
bh:
	if e != 2 {
		goto bi
	}
bj:
	mq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = mq << (uint(i) % 32)
	mr = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = mr
	ic = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if ic != 0 {
		goto bk
	}
	id = 4
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = id
	ms = *(*int32)(unsafe.Add(a, uint32(c)+312))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = ms
	ie = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if ie != 0 {
		goto bm
	}
	ig = 4
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ig
	ks = 17179869184
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = ks
	kt = base.I64_extend_i32_u(e) | base.I64_extend_i32_u(d)<<32
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = kt
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = kt
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ks
	m6 = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = m7
	ih = 1
	ii = c + 72
	c4 = c - -64
	ij = c + 56
	ik = c + 48
	s = *(*int32)(unsafe.Add(a, uint32(c4)))
	if uint32(ih) < uint32(s) {
		goto bo
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8608995
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if 17 <= uint32(a8) {
		goto bp
	}
	gJ = 0
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = a8 + gJ
	a9 = cF
	goto x
l:
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = 68719476736
	cE = c + 320
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = cE
	gI = h + 1
	if gI == 0 {
		a9 = cE
		goto x
	}
	a8 = gI
	cF = cE
	goto y
z:
	gz = -1
	gA = aq
	a4 = d
	cD = 1
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = a5 + gA
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6
	gB = base.B2i32(uint32(a6) < uint32(a5))
	if uint32(a5) <= uint32(a6) {
		goto bs
	}
	if uint32(cD) < uint32(G) {
		gA = gB
		a4 = a4 + 4
		cD = cD + 1
		goto br
	}
bs:
	if uint32(G) < uint32(e) {
		goto bt
	}
	if uint32(a6) < uint32(a5) {
		goto b
	}
bu:
	gE = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = gE + cx
	if uint32(aq) <= uint32(gE) {
		goto b
	}
	a7 = d + 4
	gF = e
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = gF - 1
	if gG != 0 {
		goto bw
	}
	goto c
bx:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8609395
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8593726
	base.Wasm_trap_unreachable()
	for {
	}
by:
	l5 = m.G0
	a3 = l5 - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = fj
	*(*int32)(unsafe.Add(a, uint32(a3))) = j
	m.StepsLeft = b - 1
	l6 = Fn10873(m, 8584077, a3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = l6
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ff = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if j != ff {
		goto bz
	}
	fg = j << 2
	if fg != 0 {
		goto bA
	}
bB:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if uint32(fj) <= uint32(j) {
		goto by
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(lQ+j<<2))) = fk
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if h == fk {
		goto A
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if uint32(e) <= uint32(h) {
		goto A
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	if uint32(h) < 3 {
		goto bC
	}
	ci = lR
bD:
	if ci != 0 {
		goto bE
	}
	p = 4
bF:
	fl = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if fl != 0 {
		goto bG
	}
	d = 4
bH:
	if h == 1 {
		goto bI
	}
	fV = 1
	w = h - fV
	fW = p + w<<2
	cv = *(*int32)(unsafe.Add(a, uint32(fW)))
	if (cv+fV)&cv == 0 {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = 68719476736
	gy = c + 320
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = gy
	a8 = h + 1
	cF = gy
	goto y
bA:
	if cf != 0 {
		goto bK
	}
	fh = 4
bL:
	lP = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if uint32(ff) < 3 {
		goto bM
	}
	cg = lP
bN:
	if cg != 0 {
		goto bO
	}
	fi = 4
bP:
	base.MemoryCopy(m, fh, fi, fg)
	goto bB
bK:
	fh = cf
	goto bL
bM:
	cg = aU + 8
	goto bN
bO:
	fi = cg
	goto bP
bC:
	ci = ch + 8
	goto bD
bE:
	p = ci
	goto bF
bG:
	d = fl
	goto bH
bI:
	fm = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = e
	mL = *(*int64)(unsafe.Add(a, uint32(c)+308))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = mL
	fn = c + 8
	al = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1 < uint32(al) {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8595808
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(uint32(fU) >> (uint(am) % 32))
	goto b
bQ:
	fo = 0
	am = base.I32_clz(fm)
	l = fm << (uint(am) % 32)
	an = base.I32_clz(l)
	if an != 0 {
		goto bS
	}
	fp = fo
bT:
	fq = -1
	cj = int32(int64(fp) | int64(int32(int64(l)^int64(fq))<<(uint(an)%32)))
	ck = l << (uint(an) % 32)
	fr = 16
	K = int32(uint32(ck) >> (uint(fr) % 32))
	fs = base.I32_div_u_s(cj, K)
	ft = 65535
	fu = ck & ft
	fv = fq << (uint(an) % 32)
	fw = int32(uint32(fv) >> (uint(fr) % 32))
	ao = fs
	cl = cj - fs*K
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(ao) <= 65535)&base.B2i32(uint32(ao*fu) <= uint32(cl<<16|fw)) == 0 {
		goto bV
	}
	cm = ao
bW:
	fz = cj<<16 | fw - cm*ck
	fA = base.I32_div_u_s(fz, K)
	cn = fz - fA*K
	ap = fA
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(ap) <= 65535)&base.B2i32(uint32(ap*fu) <= uint32(cn<<16|fv&ft)) == 0 {
		goto bY
	}
	fD = ap
bZ:
	fE = fD + cm<<16
	fF = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	if am != 0 {
		goto b0
	}
	cr = al<<2 + fF - 4
	fO = 0
	fP = al
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = base.I64_extend_i32_u(fO)
	jQ = jP * base.I64_extend_i32_u(fE)
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	fQ = cs + base.I32_wrap_i64(jQ)
	fR = l*(base.I32_wrap_i64(int64(uint64(jQ)>>32)+jP+base.I64_extend_i32_u(base.B2i32(uint32(fQ) < uint32(cs))))^-1) + cs
	if uint32(fQ) < uint32(fR) {
		goto b2
	}
	fS = 0
b3:
	ct = fS + fR
	if uint32(l) <= uint32(ct) {
		goto b4
	}
	cu = ct
b5:
	fT = fP - 1
	if fT != 0 {
		cr = cr - 4
		fO = cu
		fP = fT
		goto b1
	}
	fU = cu
b6:
	goto bR
bS:
	fp = int32(base.Ui32(int32(-1)) >> (uint(fo-an) % 32))
	goto bT
bV:
	fx = ao - 1
	fy = cl + K
	if uint32(fy) < 65536 {
		ao = fx
		cl = fy
		goto bU
	}
	cm = fx
	goto bW
bY:
	fB = ap - 1
	fC = cn + K
	if uint32(fC) < 65536 {
		cn = fC
		ap = fB
		goto bX
	}
	fD = fB
	goto bZ
b0:
	fG = fF + al<<2
	lS = *(*int32)(unsafe.Add(a, uint32(fG-4)))
	fH = 32 - am
	fI = int32(uint32(lS) >> (uint(fH) % 32))
	aV = fG - 8
	co = al
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lT = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	fJ = lT << (uint(am) % 32)
	if co != 1 {
		goto b8
	}
	aW = fJ
b9:
	jN = base.I64_extend_i32_u(fI)
	jO = jN * base.I64_extend_i32_u(fE)
	fK = aW + base.I32_wrap_i64(jO)
	fL = l*(base.I32_wrap_i64(int64(uint64(jO)>>32)+jN+base.I64_extend_i32_u(base.B2i32(uint32(fK) < uint32(aW))))^-1) + aW
	if uint32(fK) < uint32(fL) {
		goto ca
	}
	fM = 0
cb:
	cp = fM + fL
	if uint32(l) <= uint32(cp) {
		goto cc
	}
	cq = cp
cd:
	fN = co - 1
	if fN != 0 {
		fI = cq
		aV = aV - 4
		co = fN
		goto b7
	}
	fU = cq
	goto b6
b8:
	lU = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = int32(int64(int32(uint32(lU)>>(uint(fH)%32))) | int64(fJ))
	goto b9
ca:
	fM = l
	goto cb
cc:
	cq = cp - l
	goto cd
b2:
	fS = l
	goto b3
b4:
	cu = ct - l
	goto b5
bJ:
	if 2 <= uint32(w) {
		goto ce
	}
cf:
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if cx == 0 {
		goto l
	}
	fZ = base.I32_clz(cv)
	aX = w<<5 - fZ
	cy = aX + 32
	aq = 0 - cx
	if uint32(cy) < uint32(64-base.I32_clz(aq)<<1) {
		goto l
	}
	if 4294967264 <= uint32(aX) {
		goto bx
	}
	G = int32(uint32(cy) >> 5)
	if uint32(G) <= uint32(e) {
		goto cg
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8585348
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	cw = p + 4
	fX = h - 2
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lV = *(*int32)(unsafe.Add(a, uint32(cw)))
	if lV != -1 {
		goto l
	}
	fY = fX - 1
	if fY != 0 {
		cw = cw + 4
		fX = fY
		goto ch
	}
	goto cf
ci:
	f2 = e
	cz = fZ + e<<(uint(f1)%32) - h<<(uint(f1)%32) - 32
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = f2 - 1
	if uint32(e) <= uint32(L) {
		goto c
	}
	if L == G {
		goto ck
	}
	x = 0
cl:
	aY = int32(int64(int32(-1)<<(uint(x)%32)) ^ int64(int32(-1)))
	y = d + L<<2
	f3 = 5
	N = L<<(uint(f3)%32) - cy + x
	aZ = int32(uint32(N) >> (uint(f3) % 32))
	if uint32(e) <= uint32(aZ) {
		goto cm
	}
	H = N & 31
	O = d + aZ<<2
	f5 = aZ + 1
	if uint32(f5) < uint32(e) {
		goto cn
	}
	gw = *(*int32)(unsafe.Add(a, uint32(y)))
	gx = int32(uint32(gw) >> (uint(x) % 32))
	if gx != 0 {
		goto co
	}
d:
	if uint32(L) <= uint32(G) {
		goto z
	}
	f2 = L
	cz = cz - 32
	goto cj
cg:
	f0 = aX & 31
	lW = base.B2i32(uint32(G) < uint32(e))
	if lW == 0 {
		goto z
	}
	f1 = 5
	jR = base.I64_extend_i32_u(aq)
	goto ci
cp:
	*(*int32)(unsafe.Add(a, uint32(y))) = f4 & aY
	goto c
co:
	*(*int32)(unsafe.Add(a, uint32(y))) = gw & aY
	l4 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = int32(int64(l4) + int64(gx*aq<<(uint(H)%32)))
	goto c
ck:
	x = f0
	goto cl
cm:
	f4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if int32(uint32(f4)>>(uint(x)%32)) != 0 {
		goto cp
	}
	goto d
cn:
	f6 = 2
	a0 = d + f5<<(uint(f6)%32)
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	a1 = int32(uint32(cA) >> (uint(x) % 32))
	f7 = aZ + f6
	if uint32(f7) < uint32(e) {
		goto cq
	}
	if a1 == 0 {
		goto d
	}
	gm = a1
	gn = cA
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = gn & aY
	jV = base.I64_extend_i32_u(gm) * jR
	gp = base.I32_wrap_i64(jV)
	gq = gp << (uint(H) % 32)
	lZ = *(*int32)(unsafe.Add(a, uint32(O)))
	gr = int32(int64(gq) + int64(lZ))
	*(*int32)(unsafe.Add(a, uint32(O))) = gr
	l3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	gs = base.I32_wrap_i64(int64(uint64(jV) >> 32))
	if H != 0 {
		goto cs
	}
	gt = gs
ct:
	*(*int32)(unsafe.Add(a, uint32(a0))) = l3 + gt + base.B2i32(uint32(gr) < uint32(gq))
	gu = *(*int32)(unsafe.Add(a, uint32(y)))
	gv = int32(uint32(gu) >> (uint(x) % 32))
	if gv != 0 {
		gm = gv
		gn = gu
		goto cr
	}
	goto d
cq:
	if a1 == 0 {
		goto d
	}
	cB = 2
	f8 = d + f7<<(uint(cB)%32)
	f9 = int32(uint32(x+cz) >> 5)
	ga = a1
	gb = cA
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = gb & aY
	jS = base.I64_extend_i32_u(ga) * jR
	gc = base.I32_wrap_i64(jS)
	gd = gc << (uint(H) % 32)
	lX = *(*int32)(unsafe.Add(a, uint32(O)))
	ge = int32(int64(gd) + int64(lX))
	*(*int32)(unsafe.Add(a, uint32(O))) = ge
	mM = int64(*(*uint32)(unsafe.Add(a, uint32(a0))))
	cC = base.I32_wrap_i64(int64(uint64(jS) >> 32))
	if H != 0 {
		goto cv
	}
	gf = cC
cw:
	jT = base.I64_extend_i32_u(base.B2i32(uint32(ge) < uint32(gd))) + (mM + base.I64_extend_i32_u(gf))
	*(*uint32)(unsafe.Add(a, uint32(a0))) = uint32(jT)
	mN = int64(*(*uint32)(unsafe.Add(a, uint32(f8))))
	if H != 0 {
		goto cx
	}
	gg = 0
cy:
	jU = mN + base.I64_extend_i32_u(gg) + int64(uint64(jT)>>32)
	*(*uint32)(unsafe.Add(a, uint32(f8))) = uint32(jU)
	if 4294967296 <= uint64(jU) {
		goto cz
	}
cA:
	gk = *(*int32)(unsafe.Add(a, uint32(y)))
	gl = int32(uint32(gk) >> (uint(x) % 32))
	if gl != 0 {
		ga = gl
		gb = gk
		goto cu
	}
	goto d
cv:
	gf = int32(int64(cC<<(uint(N)%32)) | int64(int32(uint32(int32(uint32(gc)>>1))>>(uint(N^-1)%32))))
	goto cw
cx:
	gg = int32(uint32(cC) >> (uint(32-H) % 32))
	goto cy
cz:
	a2 = d + 12 + f9<<(uint(cB)%32)
	gh = f9 + cB
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = gh + 1
	if uint32(e) <= uint32(gi) {
		goto c
	}
	lY = *(*int32)(unsafe.Add(a, uint32(a2)))
	gj = lY + 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gj
	if gj == 0 {
		a2 = a2 + 4
		gh = gi
		goto cB
	}
	goto cA
cs:
	gt = int32(int64(gs<<(uint(N)%32)) | int64(int32(uint32(int32(uint32(gp)>>1))>>(uint(N^-1)%32))))
	goto ct
bt:
	gC = d + G<<2
	l7 = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = l7 + gB
	*(*int32)(unsafe.Add(a, uint32(gC))) = gD & int32(int64(gz<<(uint(aX)%32))^int64(gz))
	if int32(uint32(gD)>>(uint(f0)%32)) == 0 {
		goto bu
	}
	goto b
bw:
	gH = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = gH - 1
	if gH == 0 {
		a7 = a7 + 4
		gF = gG
		goto bv
	}
	goto b
bp:
	m.StepsLeft = b - 1
	l8 = Fn11123(m, c+308, a8, 32)
	a = m.M
	b = m.StepsLeft
	if l8 != 0 {
		l9 = *(*int32)(unsafe.Add(a, uint32(c)+312))
		gJ = l9
		goto bq
	}
	bA = 0
	bB = cF
	goto i
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = e
	mb = *(*int32)(unsafe.Add(a, uint32(c)+312))
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = mb
	gK = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if gK != 0 {
		goto cC
	}
	gL = 4
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = gL
	jW = base.I64_extend_i32_u(h) | base.I64_extend_i32_u(p)<<32
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = jW
	jX = 17179869184
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = jX
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = jW
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = jX
	mO = *(*int64)(unsafe.Add(a, uint32(c)+300))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = mP
	gM = c + 40
	cG = c + 32
	gN = c + 24
	gO = c + 16
	q = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1 < uint32(q) {
		goto cE
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8608995
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	gL = gK
	goto cD
cF:
	bA = 1
	bB = a9
	goto i
m:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619111
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8609287
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8593768
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8593693
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	ar = *(*int32)(unsafe.Add(a, uint32(gM)))
	if uint32(ar) <= uint32(q) {
		goto cL
	}
	ba = *(*int32)(unsafe.Add(a, uint32(gN)))
	if ba != ar-q {
		goto cM
	}
	gP = 0
cN:
	if gP != 0 {
		goto cK
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(gO)))
	if gQ != q+1 {
		goto cJ
	}
	gR = 0
	gS = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	gT = q - 1
	r = *(*int32)(unsafe.Add(a, uint32(gS+gT<<2)))
	as = base.I32_clz(r)
	if as != 0 {
		goto cO
	}
	gU = gR
cP:
	gV = -1
	cH = int32(int64(gU) | int64((r^gV)<<(uint(as)%32)))
	cI = r << (uint(as) % 32)
	gW = 16
	P = int32(uint32(cI) >> (uint(gW) % 32))
	gX = base.I32_div_u_s(cH, P)
	gY = 65535
	gZ = cI & gY
	g0 = gV << (uint(as) % 32)
	g1 = int32(uint32(g0) >> (uint(gW) % 32))
	g2 = 2
	g3 = q - g2
	mQ = int64(*(*uint32)(unsafe.Add(a, uint32(gS+g3<<(uint(g2)%32)))))
	at = gX
	cJ = cH - P*gX
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(at) <= 65535)&base.B2i32(uint32(at*gZ) <= uint32(cJ<<16|g1)) == 0 {
		goto cR
	}
	cK = at
cS:
	g6 = cH<<16 | g1 - cK*cI
	g7 = base.I32_div_u_s(g6, P)
	au = g7
	cL = g6 - g7*P
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(au) <= 65535)&base.B2i32(uint32(au*gZ) <= uint32(cL<<16|g0&gY)) == 0 {
		goto cU
	}
	ha = au
cV:
	hb = ar + (q ^ -1)
	if uint32(ar) < uint32(hb) {
		goto cI
	}
	dz = *(*int64)(unsafe.Add(a, uint32(gO)))
	bb = base.I32_wrap_i64(int64(uint64(dz) >> 32))
	if uint64(dz) < 4294967296 {
		goto cW
	}
	cM = bb
cX:
	hc = q << 2
	jY = *(*int64)(unsafe.Add(a, uint32(cG)))
	bc = base.I32_wrap_i64(int64(uint64(jY) >> 32))
	mc = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	Q = base.I32_wrap_i64(jY)
	cN = 1
	he = Q & cN
	R = base.I32_wrap_i64(dz)
	hf = -2
	hg = Q & hf
	hh = Q - cN
	S = hb
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ar-S) <= uint32(q) {
		goto m
	}
	hi = S << 2
	if hd != 0 {
		goto cZ
	}
	cO = 4
c0:
	if cO != 0 {
		goto c1
	}
	D = 4
c2:
	cP = D + hc
	hj = *(*int32)(unsafe.Add(a, uint32(cP)))
	if hj == r {
		av = -1
		goto B
	}
	jZ = base.I64_extend_i32_u(hj)
	j0 = jZ * base.I64_extend_i32_u(ha+cK<<16)
	cQ = *(*int32)(unsafe.Add(a, uint32(D+gT<<2)))
	bd = cQ + base.I32_wrap_i64(j0)
	hk = base.I32_wrap_i64(int64(uint64(j0)>>32) + jZ + base.I64_extend_i32_u(base.B2i32(uint32(bd) < uint32(cQ))))
	hl = hk + 1
	be = cQ - hl*r
	md = base.B2i32(uint32(bd) < uint32(be))
	if uint32(bd) < uint32(be) {
		goto c3
	}
	cR = hl
c4:
	if uint32(bd) < uint32(be) {
		goto c5
	}
	hm = 0
c6:
	cS = hm + be
	if uint32(r) <= uint32(cS) {
		goto c7
	}
	hn = cS
	ho = cR
c8:
	me = *(*int32)(unsafe.Add(a, uint32(D+g3<<2)))
	bf = hn
	bg = ho
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = base.I64_extend_i32_u(bg) * mQ
	hp = base.I32_wrap_i64(int64(uint64(j1) >> 32))
	if base.B2i32(uint32(hp) <= uint32(bf))&(base.B2i32(bf != hp)|base.B2i32(uint32(base.I32_wrap_i64(j1)) <= uint32(me))) != 0 {
		av = bg
		goto B
	}
	hq = bg - 1
	cT = bf + r
	if uint32(cT+(0-r)) <= uint32(cT) {
		bf = cT
		bg = hq
		goto c9
	}
	av = hq
B:
	if uint32(R) < uint32(Q) {
		goto m
	}
	if Q != 0 {
		goto da
	}
	hx = 0
db:
	if uint32(R) <= uint32(q) {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bb+hc))) = hx
	if uint32(gQ) < uint32(R) {
		goto m
	}
	ka = 0
	hy = 0
	if R != 1 {
		goto dc
	}
	hD = hy
	kh = ka
dd:
	hE = hD << 2
	hF = D + hE
	mY = int64(*(*uint32)(unsafe.Add(a, uint32(hF))))
	mZ = int64(*(*uint32)(unsafe.Add(a, uint32(bb+hE))))
	ki = mY - (mZ + kh&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(hF))) = uint32(ki)
	kj = ki
de:
	if 4294967296 <= uint64(kj) {
		goto df
	}
	hP = av
dg:
	if ba != 0 {
		goto dh
	}
di:
	if S != 0 {
		S = S - 1
		goto cY
	}
	goto cF
cM:
	gP = ba
	goto cN
cO:
	gU = int32(base.Ui32(int32(-1)) >> (uint(gR-as) % 32))
	goto cP
cR:
	g4 = at - 1
	g5 = cJ + P
	if uint32(g5) < 65536 {
		at = g4
		cJ = g5
		goto cQ
	}
	cK = g4
	goto cS
cU:
	g8 = au - 1
	g9 = cL + P
	if uint32(g9) < 65536 {
		au = g8
		cL = g9
		goto cT
	}
	ha = g8
	goto cV
cW:
	cM = 4
	goto cX
cZ:
	cO = hd + hi
	goto c0
c1:
	D = cO
	goto c2
c3:
	cR = hk
	goto c4
c5:
	hm = r
	goto c6
c7:
	hn = cS - r
	ho = cR + 1
	goto c8
da:
	dA = base.I64_extend_i32_u(av)
	j2 = 0
	hr = 0
	if hh != 0 {
		goto dj
	}
	hv = hr
	j7 = j2
dk:
	hw = hv << 2
	mT = int64(*(*uint32)(unsafe.Add(a, uint32(bc+hw))))
	j8 = mT*dA + j7
	*(*uint32)(unsafe.Add(a, uint32(cM+hw))) = uint32(j8)
	j9 = int64(uint64(j8) >> 32)
dl:
	hx = base.I32_wrap_i64(j9)
	goto db
dj:
	bh = cM
	bi = bc
	hs = hr
	j3 = j2
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mR = int64(*(*uint32)(unsafe.Add(a, uint32(bi))))
	j4 = mR*dA + j3
	*(*uint32)(unsafe.Add(a, uint32(bh))) = uint32(j4)
	ht = 4
	mS = int64(*(*uint32)(unsafe.Add(a, uint32(bi+ht))))
	j5 = 32
	j6 = mS*dA + int64(uint64(j4)>>(uint(j5)%64))
	*(*uint32)(unsafe.Add(a, uint32(bh+ht))) = uint32(j6)
	dB = int64(uint64(j6) >> (uint(j5) % 64))
	hu = 8
	cU = hs + 2
	if hg != cU {
		bh = bh + hu
		bi = bi + hu
		hs = cU
		j3 = dB
		goto dm
	}
	if he == 0 {
		j9 = dB
		goto dl
	}
	hv = cU
	j7 = dB
	goto dk
dc:
	aw = D
	bj = bb
	hz = hy
	kb = ka
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mU = int64(*(*uint32)(unsafe.Add(a, uint32(aw))))
	mV = int64(*(*uint32)(unsafe.Add(a, uint32(bj))))
	kc = 4294967295
	kd = mU - (mV + kb&kc)
	*(*uint32)(unsafe.Add(a, uint32(aw))) = uint32(kd)
	hA = 4
	hB = aw + hA
	mW = int64(*(*uint32)(unsafe.Add(a, uint32(hB))))
	mX = int64(*(*uint32)(unsafe.Add(a, uint32(bj+hA))))
	ke = 0
	kf = 32
	dC = mW - (mX + (ke-int64(uint64(kd)>>(uint(kf)%64)))&kc)
	*(*uint32)(unsafe.Add(a, uint32(hB))) = uint32(dC)
	kg = ke - int64(uint64(dC)>>(uint(kf)%64))
	hC = 8
	cV = hz + 2
	if R&hf != cV {
		aw = aw + hC
		bj = bj + hC
		hz = cV
		kb = kg
		goto dn
	}
	if R&cN == 0 {
		kj = dC
		goto de
	}
	hD = cV
	kh = kg
	goto dd
df:
	if Q != 0 {
		goto do
	}
	hO = 0
dp:
	mf = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = hO + mf
	hP = av - 1
	goto dg
do:
	kk = 0
	hG = 0
	if hh != 0 {
		goto dq
	}
	hL = hG
	kp = kk
dr:
	hM = hL << 2
	hN = D + hM
	m4 = int64(*(*uint32)(unsafe.Add(a, uint32(bc+hM))))
	m5 = int64(*(*uint32)(unsafe.Add(a, uint32(hN))))
	kq = m4 + (kp + m5)
	*(*uint32)(unsafe.Add(a, uint32(hN))) = uint32(kq)
	kr = int64(uint64(kq) >> 32)
ds:
	hO = base.I32_wrap_i64(kr)
	goto dp
dq:
	ax = D
	bk = bc
	hH = hG
	kl = kk
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m0 = int64(*(*uint32)(unsafe.Add(a, uint32(bk))))
	m1 = int64(*(*uint32)(unsafe.Add(a, uint32(ax))))
	km = m0 + (kl + m1)
	*(*uint32)(unsafe.Add(a, uint32(ax))) = uint32(km)
	hI = 4
	hJ = ax + hI
	m2 = int64(*(*uint32)(unsafe.Add(a, uint32(bk+hI))))
	m3 = int64(*(*uint32)(unsafe.Add(a, uint32(hJ))))
	kn = 32
	ko = m2 + (m3 + int64(uint64(km)>>(uint(kn)%64)))
	*(*uint32)(unsafe.Add(a, uint32(hJ))) = uint32(ko)
	dD = int64(uint64(ko) >> (uint(kn) % 64))
	hK = 8
	cW = hH + 2
	if hg != cW {
		ax = ax + hK
		bk = bk + hK
		hH = cW
		kl = dD
		goto dt
	}
	if he == 0 {
		kr = dD
		goto ds
	}
	hL = cW
	kp = dD
	goto dr
dh:
	if uint32(ba) <= uint32(S) {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(mc+hi))) = hP
	goto di
C:
	jw = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if jw == cX {
		bA = do
		bB = a9
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, jw)
	a = m.M
	b = m.StepsLeft
	bA = do
	bB = a9
	goto i
a8:
	m.StepsLeft = b - 1
	mg = Fn11123(m, c+196, h, 32)
	a = m.M
	b = m.StepsLeft
	if mg == 0 {
		do = 0
		goto C
	}
	mh = *(*int32)(unsafe.Add(a, uint32(c)+196))
	mi = *(*int32)(unsafe.Add(a, uint32(c)+200))
	cY = mh
	cZ = mi
	goto a9
ba:
	bl = cY
	goto bb
bc:
	hR = 2
	hS = w << (uint(hR) % 32)
	mj = *(*int32)(unsafe.Add(a, uint32(hS+p)))
	mk = *(*int32)(unsafe.Add(a, uint32(p+bm<<(uint(hR)%32))))
	*(*int32)(unsafe.Add(a, uint32(bl+hS))) = int32(int64(mj<<(uint(i)%32)) | int64(int32(uint32(mk)>>(uint(z)%32))))
	c0 = bm
	goto bd
be:
	hT = c0 << 2
	hU = c0
	bn = hT + bl - 4
	ay = hT + p - 8
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = 4
	c1 = 8
	ml = *(*int32)(unsafe.Add(a, uint32(ay+c1)))
	hW = ay + hV
	mm = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(bn+hV))) = int32(int64(ml<<(uint(i)%32)) | int64(int32(uint32(mm)>>(uint(z)%32))))
	mn = *(*int32)(unsafe.Add(a, uint32(hW)))
	mo = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = int32(int64(mn<<(uint(i)%32)) | int64(int32(uint32(mo)>>(uint(z)%32))))
	hX = hU - 2
	if hX != 0 {
		hU = hX
		bn = bn - c1
		ay = ay - c1
		goto du
	}
	goto bf
bg:
	h1 = 2
	h2 = e - h1
	h3 = *(*int32)(unsafe.Add(a, uint32(d+h2<<(uint(h1)%32))))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = int32(int64(h0<<(uint(i)%32)) | int64(int32(uint32(h3)>>(uint(z)%32))))
	h4 = h3
	c3 = h2
	goto bh
bi:
	h5 = h4
	h6 = c3
	az = c3<<2 + d - 8
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = 8
	h8 = az + 4
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(az+h7))) = int32(int64(h5<<(uint(i)%32)) | int64(int32(uint32(h9)>>(uint(z)%32))))
	ia = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = int32(int64(h9<<(uint(i)%32)) | int64(int32(uint32(ia)>>(uint(z)%32))))
	ib = h6 - 2
	if ib != 0 {
		h5 = ia
		h6 = ib
		az = az - h7
		goto dv
	}
	goto bj
bk:
	id = ic
	goto bl
bm:
	ig = ie
	goto bn
dw:
	jm = *(*int32)(unsafe.Add(a, uint32(d)))
	if bm == 0 {
		goto dx
	}
	jn = jm
	bz = d
	dl = 0
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = bz + 4
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = int32(int64(jp<<(uint(z)%32)) | int64(int32(uint32(jn)>>(uint(i)%32))))
	jq = bz + 8
	dm = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = int32(int64(dm<<(uint(z)%32)) | int64(int32(uint32(jp)>>(uint(i)%32))))
	dn = dl + 2
	if w&-2 != dn {
		jn = dm
		bz = jq
		dl = dn
		goto dy
	}
	if w&1 == 0 {
		goto dz
	}
	jr = dm
	js = dl + 3
	jt = dn
dA:
	ju = 2
	mx = *(*int32)(unsafe.Add(a, uint32(d+js<<(uint(ju)%32))))
	*(*int32)(unsafe.Add(a, uint32(d+jt<<(uint(ju)%32)))) = int32(int64(mx<<(uint(z)%32)) | int64(int32(uint32(jr)>>(uint(i)%32))))
dz:
	jv = d + w<<2
	my = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = int32(uint32(my) >> (uint(i) % 32))
	do = 1
	goto C
n:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619111
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8609287
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8593768
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8593693
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	aA = *(*int32)(unsafe.Add(a, uint32(ii)))
	if uint32(aA) <= uint32(s) {
		goto dG
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ij)))
	if bo != aA-s {
		goto dH
	}
	il = 0
dI:
	if il != 0 {
		goto dF
	}
	im = *(*int32)(unsafe.Add(a, uint32(ik)))
	if im != s+1 {
		goto dE
	}
	in = 0
	io = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	ip = s - 1
	t = *(*int32)(unsafe.Add(a, uint32(io+ip<<2)))
	aB = base.I32_clz(t)
	if aB != 0 {
		goto dJ
	}
	iq = in
dK:
	ir = -1
	c5 = int32(int64(iq) | int64((t^ir)<<(uint(aB)%32)))
	c6 = t << (uint(aB) % 32)
	is = 16
	T = int32(uint32(c6) >> (uint(is) % 32))
	it = base.I32_div_u_s(c5, T)
	iu = 65535
	iv = c6 & iu
	iw = ir << (uint(aB) % 32)
	ix = int32(uint32(iw) >> (uint(is) % 32))
	iy = 2
	iz = s - iy
	m8 = int64(*(*uint32)(unsafe.Add(a, uint32(io+iz<<(uint(iy)%32)))))
	aC = it
	c7 = c5 - T*it
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(aC) <= 65535)&base.B2i32(uint32(aC*iv) <= uint32(c7<<16|ix)) == 0 {
		goto dM
	}
	c8 = aC
dN:
	iC = c5<<16 | ix - c8*c6
	iD = base.I32_div_u_s(iC, T)
	aD = iD
	c9 = iC - iD*T
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(aD) <= 65535)&base.B2i32(uint32(aD*iv) <= uint32(c9<<16|iw&iu)) == 0 {
		goto dP
	}
	iG = aD
dQ:
	iH = aA + (s ^ -1)
	if uint32(aA) < uint32(iH) {
		goto dD
	}
	dE = *(*int64)(unsafe.Add(a, uint32(ik)))
	bp = base.I32_wrap_i64(int64(uint64(dE) >> 32))
	if uint64(dE) < 4294967296 {
		goto dR
	}
	da = bp
dS:
	iI = s << 2
	ku = *(*int64)(unsafe.Add(a, uint32(c4)))
	bq = base.I32_wrap_i64(int64(uint64(ku) >> 32))
	mt = *(*int32)(unsafe.Add(a, uint32(ij)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(ii)+4))
	U = base.I32_wrap_i64(ku)
	db = 1
	iK = U & db
	V = base.I32_wrap_i64(dE)
	iL = -2
	iM = U & iL
	iN = U - db
	W = iH
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aA-W) <= uint32(s) {
		goto n
	}
	iO = W << 2
	if iJ != 0 {
		goto dU
	}
	dc = 4
dV:
	if dc != 0 {
		goto dW
	}
	E = 4
dX:
	dd = E + iI
	iP = *(*int32)(unsafe.Add(a, uint32(dd)))
	if iP == t {
		aE = -1
		goto D
	}
	kv = base.I64_extend_i32_u(iP)
	kw = kv * base.I64_extend_i32_u(iG+c8<<16)
	de = *(*int32)(unsafe.Add(a, uint32(E+ip<<2)))
	br = de + base.I32_wrap_i64(kw)
	iQ = base.I32_wrap_i64(int64(uint64(kw)>>32) + kv + base.I64_extend_i32_u(base.B2i32(uint32(br) < uint32(de))))
	iR = iQ + 1
	bs = de - iR*t
	mu = base.B2i32(uint32(br) < uint32(bs))
	if uint32(br) < uint32(bs) {
		goto dY
	}
	df = iR
dZ:
	if uint32(br) < uint32(bs) {
		goto d0
	}
	iS = 0
d1:
	dg = iS + bs
	if uint32(t) <= uint32(dg) {
		goto d2
	}
	iT = dg
	iU = df
d3:
	mv = *(*int32)(unsafe.Add(a, uint32(E+iz<<2)))
	bt = iT
	bu = iU
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kx = base.I64_extend_i32_u(bu) * m8
	iV = base.I32_wrap_i64(int64(uint64(kx) >> 32))
	if base.B2i32(uint32(iV) <= uint32(bt))&(base.B2i32(bt != iV)|base.B2i32(uint32(base.I32_wrap_i64(kx)) <= uint32(mv))) != 0 {
		aE = bu
		goto D
	}
	iW = bu - 1
	dh = bt + t
	if uint32(dh+(0-t)) <= uint32(dh) {
		bt = dh
		bu = iW
		goto d4
	}
	aE = iW
D:
	if uint32(V) < uint32(U) {
		goto n
	}
	if U != 0 {
		goto d5
	}
	i3 = 0
d6:
	if uint32(V) <= uint32(s) {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(bp+iI))) = i3
	if uint32(im) < uint32(V) {
		goto n
	}
	kG = 0
	i4 = 0
	if V != 1 {
		goto d7
	}
	i9 = i4
	kN = kG
d8:
	ja = i9 << 2
	jb = E + ja
	ng = int64(*(*uint32)(unsafe.Add(a, uint32(jb))))
	nh = int64(*(*uint32)(unsafe.Add(a, uint32(bp+ja))))
	kO = ng - (nh + kN&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(jb))) = uint32(kO)
	kP = kO
d9:
	if 4294967296 <= uint64(kP) {
		goto ea
	}
	jl = aE
eb:
	if bo != 0 {
		goto ec
	}
ed:
	if W != 0 {
		W = W - 1
		goto dT
	}
	goto dw
dH:
	il = bo
	goto dI
dJ:
	iq = int32(base.Ui32(int32(-1)) >> (uint(in-aB) % 32))
	goto dK
dM:
	iA = aC - 1
	iB = c7 + T
	if uint32(iB) < 65536 {
		aC = iA
		c7 = iB
		goto dL
	}
	c8 = iA
	goto dN
dP:
	iE = aD - 1
	iF = c9 + T
	if uint32(iF) < 65536 {
		aD = iE
		c9 = iF
		goto dO
	}
	iG = iE
	goto dQ
dR:
	da = 4
	goto dS
dU:
	dc = iJ + iO
	goto dV
dW:
	E = dc
	goto dX
dY:
	df = iQ
	goto dZ
d0:
	iS = t
	goto d1
d2:
	iT = dg - t
	iU = df + 1
	goto d3
d5:
	dF = base.I64_extend_i32_u(aE)
	ky = 0
	iX = 0
	if iN != 0 {
		goto ee
	}
	i1 = iX
	kD = ky
ef:
	i2 = i1 << 2
	nb = int64(*(*uint32)(unsafe.Add(a, uint32(bq+i2))))
	kE = nb*dF + kD
	*(*uint32)(unsafe.Add(a, uint32(da+i2))) = uint32(kE)
	kF = int64(uint64(kE) >> 32)
eg:
	i3 = base.I32_wrap_i64(kF)
	goto d6
ee:
	bv = da
	bw = bq
	iY = iX
	kz = ky
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m9 = int64(*(*uint32)(unsafe.Add(a, uint32(bw))))
	kA = m9*dF + kz
	*(*uint32)(unsafe.Add(a, uint32(bv))) = uint32(kA)
	iZ = 4
	na = int64(*(*uint32)(unsafe.Add(a, uint32(bw+iZ))))
	kB = 32
	kC = na*dF + int64(uint64(kA)>>(uint(kB)%64))
	*(*uint32)(unsafe.Add(a, uint32(bv+iZ))) = uint32(kC)
	dG = int64(uint64(kC) >> (uint(kB) % 64))
	i0 = 8
	di = iY + 2
	if iM != di {
		bv = bv + i0
		bw = bw + i0
		iY = di
		kz = dG
		goto eh
	}
	if iK == 0 {
		kF = dG
		goto eg
	}
	i1 = di
	kD = dG
	goto ef
d7:
	aF = E
	bx = bp
	i5 = i4
	kH = kG
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nc = int64(*(*uint32)(unsafe.Add(a, uint32(aF))))
	nd = int64(*(*uint32)(unsafe.Add(a, uint32(bx))))
	kI = 4294967295
	kJ = nc - (nd + kH&kI)
	*(*uint32)(unsafe.Add(a, uint32(aF))) = uint32(kJ)
	i6 = 4
	i7 = aF + i6
	ne = int64(*(*uint32)(unsafe.Add(a, uint32(i7))))
	nf = int64(*(*uint32)(unsafe.Add(a, uint32(bx+i6))))
	kK = 0
	kL = 32
	dH = ne - (nf + (kK-int64(uint64(kJ)>>(uint(kL)%64)))&kI)
	*(*uint32)(unsafe.Add(a, uint32(i7))) = uint32(dH)
	kM = kK - int64(uint64(dH)>>(uint(kL)%64))
	i8 = 8
	dj = i5 + 2
	if V&iL != dj {
		aF = aF + i8
		bx = bx + i8
		i5 = dj
		kH = kM
		goto ei
	}
	if V&db == 0 {
		kP = dH
		goto d9
	}
	i9 = dj
	kN = kM
	goto d8
ea:
	if U != 0 {
		goto ej
	}
	jk = 0
ek:
	mw = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = jk + mw
	jl = aE - 1
	goto eb
ej:
	kQ = 0
	jc = 0
	if iN != 0 {
		goto el
	}
	jh = jc
	kV = kQ
em:
	ji = jh << 2
	jj = E + ji
	nm = int64(*(*uint32)(unsafe.Add(a, uint32(bq+ji))))
	nn = int64(*(*uint32)(unsafe.Add(a, uint32(jj))))
	kW = nm + (kV + nn)
	*(*uint32)(unsafe.Add(a, uint32(jj))) = uint32(kW)
	kX = int64(uint64(kW) >> 32)
en:
	jk = base.I32_wrap_i64(kX)
	goto ek
el:
	aG = E
	by = bq
	jd = jc
	kR = kQ
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ni = int64(*(*uint32)(unsafe.Add(a, uint32(by))))
	nj = int64(*(*uint32)(unsafe.Add(a, uint32(aG))))
	kS = ni + (kR + nj)
	*(*uint32)(unsafe.Add(a, uint32(aG))) = uint32(kS)
	je = 4
	jf = aG + je
	nk = int64(*(*uint32)(unsafe.Add(a, uint32(by+je))))
	nl = int64(*(*uint32)(unsafe.Add(a, uint32(jf))))
	kT = 32
	kU = nk + (nl + int64(uint64(kS)>>(uint(kT)%64)))
	*(*uint32)(unsafe.Add(a, uint32(jf))) = uint32(kU)
	dI = int64(uint64(kU) >> (uint(kT) % 64))
	jg = 8
	dk = jd + 2
	if iM != dk {
		aG = aG + jg
		by = by + jg
		jd = dk
		kR = dI
		goto eo
	}
	if iK == 0 {
		kX = dI
		goto en
	}
	jh = dk
	kV = dI
	goto em
ec:
	if uint32(bo) <= uint32(W) {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(mt+iO))) = jl
	goto ed
dx:
	jr = jm
	js = ih
	jt = 0
	goto dA
a5:
	m.StepsLeft = b - 1
	Fn1062(m, jx)
	a = m.M
	b = m.StepsLeft
	goto a6
aX:
	dp = jA
	goto aY
a1:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dx = jH
	goto v
a0:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1313)))
	if mE != 0 {
		goto ep
	}
	m.StepsLeft = b - 1
	mJ = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	F = mJ
o:
	if F == 0 {
		goto eq
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	jG = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(F))), uint32(jG))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = jG
	jH = F
	goto u
a2:
	mD = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if uint32(bC) < 3 {
		goto er
	}
	du = mD
es:
	if du != 0 {
		goto et
	}
	jB = 4
eu:
	base.MemoryCopy(m, jB, dp, ds)
	goto a3
er:
	du = aH + 8
	goto es
et:
	jB = du
	goto eu
ep:
	dv = aI + 1424
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	mF = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(aJ)))
	jC = dw + 24
	if !(uint32(jC) <= uint32(mF)) {
		m.StepsLeft = b - 1
		mI = Fn3395(m, l0, 1, 42, 16, dv)
		a = m.M
		b = m.StepsLeft
		F = mI
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jC
	jD = 1
	*(*int32)(unsafe.Add(a, uint32(dw))) = dv | jD
	mG = *(*int32)(unsafe.Add(a, uint32(aI)+1440))
	jE = mG + jD
	*(*int32)(unsafe.Add(a, uint32(aI)+1440)) = jE
	jF = dw + 8
	if jE != 200 {
		F = jF
		goto o
	}
	mH = *(*int32)(unsafe.Add(a, uint32(aJ)+156))
	*(*int32)(unsafe.Add(a, uint32(aI)+1432)) = mH
	*(*int32)(unsafe.Add(a, uint32(aJ)+156)) = dv
	F = jF
	goto o
eq:
	dx = 0
	goto v
}
func Fn8479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, Uk, g, Ul, iw, p1, AE, p2, AF, Um, kV, Un, Uo, fb, ix, dX int32
	var Up, AG, AH, p3, iy, fc, kW, iz, AI, iA, p4, AJ, Uq, AK, iB, fd int32
	var Ur, AL, AM, kX, kY, kZ, p5, dj, dk, ar, AN, AO, Us, dl, AP, AQ int32
	var Ut, gW, p6, AR, p7, AS, p8, AT, iC, k0, AU, AV, Uu, k1, AW, p9 int32
	var AX, qa, AY, qb, AZ, iD, k2, A0, A1, Uv, qc, A2, cv, fe, A3, A4 int32
	var Uw, gX, A5, A6, Ux, gY, A7, A8, A9, Ba, Bb, Bc, Uy, Bd, k3, dm int32
	var Uz, Be, k4, k5, iE, UA, UB, UC, UD, UE, qd, k6, Bf, k7, k8, UF int32
	var k9, la, lb, cw, ff, lc, fg, cx, ld, fh, Bg, UG, UH, Bh, qe, qf int32
	var UI, Bi, UJ, Bj, UK, qg, Bk, Bl, Bm, Bn, dY, qh, qi, qj, le, qk int32
	var ql, qm, lf, Bo, UL, qn, UM, Bp, UN, Bq, iF, Br, qo, lg, Bs, iG int32
	var Bt, qp, Bu, Bv, qq, Bw, Bx, UO, UP, UQ, UR, as, US, UT, By, Bz int32
	var dn, UU, UV, UW, UX, UY, qr, BA, qs, qt, qu, lh, BB, qv, qw, UZ int32
	var BC, U0, qx, U1, do, U2, fi, U3, az, qy, qz, BD, qA, qB, li, BE int32
	var qC, U4, U5, gZ, U6, qD, qE, qF, BF, BG, BH, U7, U8, U9, qG, BI int32
	var aj, fj, Va, e, dZ, d, Vb, Vc, Vd, Ve, cy, bn, BJ, Vf, cz, Vg int32
	var qH, BK, BL, BM, Vh, Vi, Vj, Vk, Vl, Vm, Vn, Vo, Vp, Vq, Vr, Vs int32
	var o, BN, d0, Vt, cA, Vu, qI, BO, BP, BQ, Vv, Vw, Vx, Vy, Vz, VA int32
	var VB, VC, VD, VE, VF, VG, K, BR, d1, VH, cB, VI, qJ, BS, BT, BU int32
	var VJ, VK, VL, VM, VN, VO, VP, VQ, VR, VS, VT, VU, L, BV, d2, VV int32
	var cC, VW, qK, BW, BX, BY, VX, VY, VZ, V0, V1, V2, V3, V4, V5, V6 int32
	var V7, V8, N, BZ, d3, V9, cD, Wa, qL, B0, B1, B2, Wb, Wc, Wd, We int32
	var Wf, Wg, Wh, Wi, Wj, Wk, Wl, Wm, O, B3, d4, Wn, cE, Wo, qM, B4 int32
	var B5, B6, Wp, Wq, Wr, Ws, Wt, Wu, Wv, Ww, Wx, Wy, Wz, WA, P, WB int32
	var qN, bM, WC, B7, WD, WE, qO, lj, fk, B8, WF, fl, qP, aL, qQ, qR int32
	var B9, qS, Ca, Cb, Cc, B, C, d5, qT, WG, WH, bN, WI, iH, WJ, Cd int32
	var WK, lk, qU, Ce, qV, Cf, WL, Cg, WM, WN, WO, WP, WQ, Ch, WR, WS int32
	var WT, WU, WV, WW, WX, u, bo, WY, WZ, Ci, d6, W0, Cj, W1, Ck, fm int32
	var Cl, W2, W3, Cm, W4, W5, W6, W7, d7, qW, qX, Cn, W8, d8, W9, ll int32
	var iI, Co, Xa, lm, Cp, Xb, Xc, Cq, Xd, Cr, Cs, qY, ln, Xe, Ct, Cu int32
	var Cv, Cw, Cx, lo, lp, Cy, lq, Xf, Cz, lr, Xg, CA, qZ, CB, Xh, Xi int32
	var CC, CD, CE, Xj, q0, CF, ls, Xk, CG, q1, CH, lt, CI, CJ, Xl, Xm int32
	var q2, Xn, CK, lu, Xo, CL, q3, CM, lv, CN, CO, Xp, Xq, Xr, CP, CQ int32
	var CR, CS, CT, q4, q5, CU, q6, CV, ab, ac, g0, q7, Xs, Xt, bO, Xu int32
	var iJ, Xv, CW, Xw, lw, q8, CX, q9, CY, Xx, CZ, Xy, Xz, XA, XB, XC int32
	var C0, XD, XE, XF, XG, XH, XI, XJ, v, cF, XK, XL, C1, d9, XM, C2 int32
	var XN, C3, fn, C4, XO, XP, C5, XQ, XR, XS, XT, ea, ra, rb, C6, XU int32
	var eb, XV, lx, iK, C7, XW, ly, C8, XX, XY, C9, XZ, Da, Db, rc, lz int32
	var X0, Dc, Dd, De, Df, Dg, lA, lB, Dh, lC, X1, Di, lD, X2, Dj, rd int32
	var Dk, X3, X4, Dl, Dm, Dn, X5, re, Do, lE, X6, Dp, rf, Dq, lF, Dr int32
	var Ds, X7, X8, rg, X9, Dt, lG, Ya, Du, rh, Dv, lH, Dw, Dx, Yb, Yc int32
	var Yd, Dy, ri, rj, rk, Dz, rl, DA, am, an, ec, rm, Ye, Yf, bP, Yg int32
	var iL, Yh, DB, Yi, lI, rn, DC, ro, DD, Yj, DE, Yk, Yl, Ym, Yn, Yo int32
	var DF, Yp, Yq, Yr, Ys, Yt, Yu, Yv, w, ed, Yw, Yx, DG, ee, Yy, DH int32
	var Yz, DI, fo, DJ, YA, YB, DK, YC, YD, YE, YF, ef, rp, rq, DL, YG int32
	var eg, YH, lJ, iM, DM, YI, lK, DN, YJ, YK, DO, YL, DP, DQ, rr, lL int32
	var YM, DR, DS, DT, DU, DV, lM, lN, DW, lO, YN, DX, lP, YO, DY, rs int32
	var DZ, YP, YQ, D0, D1, D2, YR, rt, D3, lQ, YS, D4, ru, D5, lR, D6 int32
	var D7, YT, YU, rv, YV, D8, lS, YW, D9, rw, Ea, lT, Eb, Ec, YX, YY int32
	var YZ, lU, lV, lW, lX, lY, lZ, l3, Ed, rx, ry, rz, Ee, rA, Ef, aW int32
	var aX, cG, rB, Y0, Y1, bQ, Y2, iN, Y3, Eg, Y4, l4, rC, Eh, rD, Ei int32
	var Y5, Ej, Y6, Y7, Y8, Y9, Za, Ek, Zb, Zc, Zd, Ze, Zf, Zg, Zh, x int32
	var l5, Zi, Zj, El, eh, Zk, Em, Zl, En, fp, Eo, Zm, Zn, Ep, Zo, Zp int32
	var Zq, Zr, ei, rE, rF, Eq, Zs, ej, Zt, l6, iO, Er, Zu, l7, Es, Zv int32
	var Zw, Et, Zx, Eu, Ev, rG, l8, Zy, Ew, Ex, Ey, Ez, EA, l9, ma, EB int32
	var mb, Zz, EC, mc, ZA, ED, rH, EE, ZB, ZC, EF, EG, EH, ZD, rI, EI int32
	var md, ZE, EJ, rJ, EK, me, EL, EM, ZF, ZG, rK, ZH, EN, mf, ZI, EO int32
	var rL, EP, mg, EQ, ER, ZJ, ZK, ZL, rM, rN, rO, rP, rQ, rR, rS, rT int32
	var rU, ES, rV, rW, ET, rX, EU, iP, iQ, iR, rY, ZM, ZN, bR, ZO, iS int32
	var ZP, EV, ZQ, mh, rZ, EW, r0, EX, ZR, EY, ZS, ZT, ZU, ZV, ZW, EZ int32
	var ZX, ZY, ZZ, Z0, Z1, Z2, Z3, y, Z4, Z5, E0, ek, Z6, E1, Z7, E2 int32
	var fq, E3, Z8, Z9, E4, aaa, aab, aac, aad, el, r1, r2, E5, aae, em, aaf int32
	var mi, iT, E6, aag, mj, E7, aah, aai, E8, aaj, E9, Fa, r3, mk, aak, Fb int32
	var Fc, Fd, Fe, Ff, ml, mm, Fg, mn, aal, Fh, mo, aam, Fi, r4, Fj, aan int32
	var aao, Fk, Fl, Fm, aap, r5, Fn, mp, aaq, Fo, r6, Fp, mq, Fq, Fr, aar int32
	var aas, r7, aat, Fs, mr, aau, Ft, r8, Fu, ms, Fv, Fw, aav, aaw, aax, aay int32
	var Fx, aaz, aaA, aA, r9, sa, Fy, sb, sc, mt, Fz, sd, aaB, aaC, fr, aaD int32
	var se, sf, sg, sh, FA, aaE, aaF, aaG, mu, FB, aaH, FC, FD, FE, aaI, aB int32
	var si, sj, FF, sk, sl, mv, FG, sm, aaJ, aaK, fs, aaL, sn, so, sp, FH int32
	var FI, FJ, aaM, aaN, aaO, mw, FK, aaP, FL, FM, aaQ, aaR, aC, sq, sr, FN int32
	var ss, st, mx, FO, su, aaS, aaT, ft, aaU, sv, sw, sx, sy, FP, aaV, aaW int32
	var aaX, my, FQ, aaY, FR, FS, FT, aaZ, aD, sz, sA, FU, sB, sC, mz, FV int32
	var sD, aa0, aa1, fu, aa2, sE, sF, sG, FW, FX, FY, aa3, aa4, aa5, mA, FZ int32
	var aa6, F0, mB, F1, aa7, aE, sH, sI, F2, sJ, sK, mC, F3, sL, aa8, aa9 int32
	var fv, aba, sM, sN, sO, F4, F5, F6, abb, abc, abd, mD, F7, F8, F9, en int32
	var abe, g1, mE, mF, mG, mH, mI, mJ, g2, Ga, mK, Gb, sP, sQ, sR, sS int32
	var sT, Gc, Gd, Ge, Gf, Gg, Gh, Gi, sU, sV, sW, sX, sY, sZ, s0, s1 int32
	var Gj, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, fw, fx, fy, fz int32
	var fA, fB, fC, fD, fE, fF, fG, mL, mM, mN, s2, b3, s3, mO, s4, mP int32
	var s5, s6, mQ, s7, mR, s8, mS, s9, ta, mT, mU, mV, mW, mX, mY, mZ int32
	var iU, abf, Gk, Gl, Gm, Gn, Go, tb, abg, tc, abh, abi, abj, td, Gp, abk int32
	var Gq, fH, fI, fJ, fK, fL, aM, fM, aN, fN, aO, aP, aQ, aR, fO, fP int32
	var aS, Gr, m0, abl, Gs, te, Gt, m1, Gu, Gv, abm, abn, Gw, m2, abo, Gx int32
	var tf, Gy, m3, Gz, GA, abp, abq, GB, m4, abr, GC, tg, GD, m5, GE, GF int32
	var abs, abt, GG, m6, abu, GH, th, GI, m7, GJ, GK, abv, abw, GL, m8, abx int32
	var GM, ti, GN, m9, GO, GP, aby, abz, GQ, na, abA, GR, tj, GS, nb, GT int32
	var GU, abB, abC, GV, nc, abD, GW, tk, GX, nd, GY, GZ, abE, abF, iV, iW int32
	var iX, iY, g3, iZ, i0, i1, i2, abG, tl, tm, tn, to, tp, tq, tr, ts int32
	var abH, s, G1, i, f, aw, l, ax, h, G2, abI, G3, abJ, G4, abK, i3 int32
	var abL, G5, g4, abM, i4, abN, G6, tt, abO, i5, abP, G7, abQ, tu, G8, G9 int32
	var Ha, Hb, tv, abR, Hc, Hd, He, Hf, cH, ne, bp, tw, cI, abS, Hg, dp int32
	var tx, i6, Hh, abT, Hi, abU, abV, ty, abW, abX, abY, abZ, ab0, Hj, Hk, ab1 int32
	var ab2, ab3, ab4, Hl, ab5, ab6, ab7, ab8, aF, i7, nf, tz, tA, ab9, Hm, Hn int32
	var Ho, aca, tB, g5, tC, Hp, acb, tD, acc, Hq, Hr, tE, acd, Hs, ace, acf int32
	var Ht, acg, ach, tF, Hu, aci, Hv, acj, ng, tG, tH, ack, Hw, g6, Hx, tI int32
	var tJ, acl, acm, tK, nh, Hy, Hz, HA, HB, ni, HC, HD, acn, tL, aco, fQ int32
	var acp, tM, acq, HE, HF, tN, acr, HG, acs, act, HH, acu, acv, tO, HI, acw int32
	var HJ, acx, nj, tP, tQ, acy, HK, g7, HL, tR, tS, acz, acA, tT, nk, HM int32
	var HN, HO, HP, i8, acB, acC, acD, i9, acE, HQ, fR, tU, tV, tW, tX, ja int32
	var acF, HR, acG, HS, acH, HT, acI, HU, acJ, HV, HW, acK, acL, aY, HX, HY int32
	var acM, tY, HZ, tZ, acN, g8, acO, t0, H0, g9, acP, cJ, acQ, dq, acR, H1 int32
	var acS, H2, acT, H3, acU, H4, acV, H5, acW, H6, acX, H7, acY, eo, acZ, t1 int32
	var ac0, H8, ep, ac1, t2, H9, ha, ac2, hb, ac3, Ia, ac4, ac5, ac6, ac7, ac8 int32
	var ac9, t3, bq, ada, adb, adc, Ib, Ic, t4, t5, Id, add, jb, t6, Ie, t7 int32
	var If, ade, adf, adg, adh, adi, Ig, adj, nl, nm, jc, eq, Z, t8, t9, cK int32
	var adk, Ih, Ii, adl, cL, ua, jd, Ij, adm, Ik, adn, ado, ub, adp, adq, adr int32
	var ads, adt, Il, Im, adu, adv, adw, adx, In, ady, adz, Io, adA, je, adB, Ip int32
	var adC, Iq, adD, uc, Ir, Is, aa, ud, nn, ue, cM, adE, It, Iu, adF, cN int32
	var uf, jf, Iv, adG, Iw, adH, adI, ug, adJ, adK, adL, adM, adN, Ix, Iy, adO int32
	var adP, adQ, adR, Iz, adS, adT, IA, adU, jg, adV, IB, adW, IC, adX, ID, IE int32
	var IF, IG, adY, adZ, IH, II, jh, ad0, IJ, uh, ad1, ji, ui, IK, uj, IL int32
	var IM, uk, IN, ul, IO, IP, ad2, ad3, IQ, ad4, um, IR, IS, IT, jj, un int32
	var ad5, ad6, ad7, hc, jk, uo, IU, IV, up, uq, ur, no, IW, us, ut, ad8 int32
	var uu, IX, IY, IZ, ad9, uv, I0, uw, I1, ux, uy, uz, np, I2, uA, uB int32
	var I3, I4, jl, uC, uD, aea, uE, uF, I5, uG, uH, uI, nq, I6, uJ, uK int32
	var I7, I8, uL, aeb, I9, Ja, aec, Jb, Jc, aed, Jd, uM, Je, aee, nr, Jf int32
	var Jg, Jh, aef, Ji, Jj, aeg, aeh, Jk, Jl, aZ, er, ns, aei, Jm, nt, uN int32
	var nu, aej, Jn, nv, uO, nw, aek, uP, nx, uQ, ny, ael, Jo, Jp, fS, fT int32
	var jm, aem, nz, uR, aen, Jq, Jr, Js, Jt, uS, Ju, uT, hd, he, nA, Jv int32
	var aeo, Jw, Jx, uU, hf, dr, aep, jn, uV, cO, aeq, Jy, Jz, aer, cP, uW int32
	var jo, JA, aes, JB, aet, aeu, uX, aev, aew, aex, aey, aez, JC, JD, aeA, aeB int32
	var aeC, aeD, JE, aeE, aeF, JF, aeG, aeH, aeI, aeJ, JG, aeK, aeL, aeM, aeN, ds int32
	var aeO, jp, uY, cQ, aeP, JH, JI, aeQ, cR, uZ, jq, JJ, aeR, JK, aeS, aeT int32
	var u0, aeU, aeV, aeW, aeX, aeY, JL, JM, aeZ, ae0, ae1, ae2, JN, ae3, ae4, JO int32
	var ae5, ae6, ae7, ae8, JP, ae9, afa, afb, afc, dt, afd, jr, u1, cS, afe, JQ int32
	var JR, aff, cT, u2, js, JS, afg, JT, afh, afi, u3, afj, afk, afl, afm, afn int32
	var JU, JV, afo, afp, afq, afr, JW, afs, aft, afu, JX, afv, JY, afw, afx, afy int32
	var afz, JZ, afA, afB, afC, afD, afE, nB, afF, afG, afH, afI, afJ, J0, u4, u5 int32
	var afK, afL, afM, J1, afN, afO, afP, afQ, J2, afR, afS, u6, J3, afT, du, hg int32
	var u7, cU, afU, J4, J5, afV, cV, u8, jt, J6, afW, J7, afX, afY, u9, afZ int32
	var af0, af1, af2, af3, J8, J9, af4, af5, af6, af7, Ka, af8, af9, Kb, aga, Kc int32
	var nC, va, vb, Kd, agb, vc, br, ju, hh, vd, cW, agc, ve, jv, Ke, agd int32
	var Kf, age, agf, vf, agg, agh, agi, agj, agk, Kg, Kh, agl, agm, agn, ago, Ki int32
	var agp, agq, dv, agr, jw, bs, vg, cX, ags, Kj, Kk, agt, cY, vh, jx, Kl int32
	var agu, Km, agv, agw, vi, agx, agy, agz, agA, agB, Kn, Ko, agC, agD, agE, agF int32
	var Kp, agG, agH, agI, vj, hi, agJ, agK, Kq, Kr, Ks, Kt, es, nD, vk, cZ int32
	var agL, Ku, Kv, agM, c0, vl, jy, Kw, agN, Kx, agO, agP, vm, agQ, agR, agS int32
	var agT, agU, Ky, Kz, agV, agW, agX, agY, KA, agZ, ag0, ag1, jz, vn, KB, vo int32
	var KC, ag2, KD, KE, ag3, ag4, nE, dw, ag5, ak, ag6, ag7, ag8, KF, KG, vp int32
	var vq, ag9, KH, aha, nF, ahb, et, bt, KI, ahc, KJ, ahd, KK, KL, jA, ahe int32
	var hj, ahf, KM, a0, ahg, KN, ahh, ahi, KO, KP, E, q, k, z, Q, F int32
	var R, S, G, T, H, U, V, I, J, hk, KQ, ahj, vr, KR, KS, ahk int32
	var vs, ahl, KT, ahm, vt, ahn, aho, ahp, KU, KV, KW, ahq, KX, ahr, ahs, aht int32
	var ad, vu, ahu, ahv, b4, KY, KZ, ahw, vv, ahx, fU, vw, vx, c1, ahy, K0 int32
	var K1, ahz, c2, vy, jB, K2, ahA, K3, ahB, ahC, vz, ahD, ahE, ahF, ahG, ahH int32
	var K4, K5, ahI, ahJ, ahK, ahL, K6, ahM, ahN, jC, hl, vA, c3, ahO, vB, jD int32
	var K7, ahP, K8, ahQ, ahR, vC, ahS, ahT, ahU, ahV, ahW, K9, La, ahX, ahY, ahZ int32
	var ah0, Lb, ah1, ah2, jE, Lc, ah, jF, ah3, j, ah4, ah5, hm, Ld, hn, vD int32
	var Le, ah6, Lf, ah7, ah8, vE, Lg, jG, Lh, ah9, aia, aib, Li, W, vF, Lj int32
	var aic, aG, c4, Lk, nG, aid, vG, Ll, aie, aif, aig, vH, Lm, aih, dx, Ln int32
	var aii, vI, vJ, aij, jH, vK, Lo, vL, Lp, aik, ail, aim, ain, aio, Lq, aip int32
	var ae, jI, nH, vM, Lr, vN, aiq, air, ais, bu, nI, bv, nJ, vO, ait, aiu int32
	var Ls, aiv, Lt, aiw, Lu, aix, Lv, aiy, Lw, aiz, Lx, aiA, Ly, aiB, eu, aiC int32
	var Lz, fV, aiD, ev, aiE, aiF, aiG, aiH, aiI, aiJ, aiK, aiL, LA, nK, aiM, dy int32
	var nL, vP, aiN, aiO, aiP, aiQ, aiR, aiS, aiT, LB, aiU, vQ, LC, LD, LE, LF int32
	var vR, aiV, LG, LH, LI, LJ, jJ, b5, aiW, nM, vS, LK, jK, LL, LM, c5 int32
	var LN, vT, vU, nN, LO, LP, LQ, nO, LR, LS, vV, vW, nP, LT, LU, nQ int32
	var LV, dz, nR, fW, fX, aiX, aiY, LW, nS, vX, aiZ, ho, nT, vY, LX, jL int32
	var ai0, ai1, jM, vZ, LY, v0, LZ, nU, v1, L0, v2, ai2, ai3, ai4, L2, L3 int32
	var L5, ai5, L8, Ma, dA, nV, v3, bw, v4, c6, ai6, Mb, Mc, ai7, c7, v5 int32
	var jN, Md, ai8, Me, ai9, aja, v6, ajb, ajc, ajd, aje, ajf, Mf, Mg, ajg, ajh int32
	var aji, ajj, Mh, ajk, ajl, Mi, ajm, jO, v7, Mj, v8, Mk, ajn, v9, wa, ajo int32
	var dB, Ml, ajp, wb, wc, ajq, jP, wd, Mm, we, Mn, ajr, ajs, ajt, aju, ajv int32
	var Mo, ajw, wf, ao, ajx, ajy, Mp, Mq, wg, t, Mr, ajz, c, ajA, Ms, Mt int32
	var ajB, nW, ajC, ajD, Mu, Mv, wh, Mw, nX, Mx, My, ajE, Mz, ajF, wi, bx int32
	var ew, nY, ajG, MA, nZ, wj, n0, ajH, MB, n1, wk, n2, ajI, wl, n3, wm int32
	var n4, ajJ, MC, MD, fY, fZ, jQ, ajK, n5, wn, ajL, ME, MF, MG, MH, wo int32
	var MI, wp, hp, hq, n6, MJ, ajM, MK, ML, wq, wr, MM, a1, ajN, MN, ajO int32
	var MO, ajP, MP, MQ, ws, ajQ, ajR, ajS, wt, ajT, ajU, wu, ajV, ajW, ajX, ajY int32
	var ajZ, aj0, aj1, aj2, aj3, MR, wv, aj4, MS, aj5, MT, aj6, MU, aj7, f0, jR int32
	var aj8, aj9, by, aka, dC, akb, MV, akc, MW, akd, MX, ake, MY, akf, MZ, akg int32
	var M0, akh, M1, aki, ex, hr, M2, akj, ww, M3, M4, wx, wy, wz, n7, M5 int32
	var wA, wB, M6, akk, akl, akm, M7, akn, ako, akp, akq, akr, M8, aks, akt, aku int32
	var M9, jS, Na, wC, akv, ey, akw, n8, akx, wD, jT, aky, Nb, akz, akA, akB int32
	var akC, akD, akE, akF, akG, akH, akI, akJ, Nc, akK, akL, akM, Nd, jU, Ne, wE int32
	var akN, ez, akO, n9, akP, wF, hs, akQ, Nf, akR, akS, akT, akU, akV, akW, akX int32
	var aT, akY, akZ, ak0, ak1, ak2, ak3, ak4, ak5, ak6, ak7, ak8, ak9, ala, alb, alc int32
	var ald, ht, Ng, ale, alf, alg, alh, Nh, ali, alj, alk, oa, jV, Ni, Nj, all int32
	var eA, alm, ob, Nk, Nl, aln, alo, jW, Nm, Nn, af, eB, ap, dD, wG, alp int32
	var No, oc, wH, Np, Nq, Nr, Ns, alq, wI, Nt, wJ, wK, wL, od, Nu, wM int32
	var wN, alr, c8, Nv, Nw, oe, Nx, wO, Ny, Nz, wP, wQ, wR, of, NA, wS int32
	var wT, NB, wU, NC, eC, ND, NE, NF, NG, NH, NI, NJ, NK, NL, NM, NN int32
	var NO, NP, NQ, NR, NS, wV, NT, NU, a2, f1, og, als, jX, NV, oh, wW int32
	var wX, wY, NW, NX, wZ, w0, w1, oi, NY, w2, w3, NZ, N0, w4, alt, alu int32
	var N1, alv, alw, alx, N2, oj, N3, jY, aly, N4, alz, N5, f2, w5, b6, N6 int32
	var N7, eD, N8, f3, aH, c9, N9, Oa, Ob, bz, alA, w6, Oc, Od, Oe, b7 int32
	var w7, w8, Of, w9, xa, xb, ok, Og, xc, xd, ol, a3, Oh, om, alB, Oi int32
	var aU, alC, eE, Oj, alD, hu, xe, on, hv, xf, xg, xh, alE, alF, Ok, Ol int32
	var xi, xj, xk, alG, alH, Om, On, xl, xm, Oo, alI, alJ, alK, alL, Op, oo int32
	var alM, op, alN, hw, alO, hx, Oq, Or, xn, Os, Ot, alP, alQ, Ou, alR, b8 int32
	var Ov, alS, Ow, alT, b9, Ox, Oy, hy, alU, hz, Oz, OA, xo, OB, OC, alV int32
	var alW, OD, alX, dE, OE, alY, alZ, al0, OF, al1, oq, al2, jZ, OG, xp, OH int32
	var OI, xq, xr, xs, or, OJ, xt, xu, OK, OL, os, OM, ot, ON, xv, OO int32
	var OP, xw, xx, xy, ou, OQ, xz, xA, OR, OS, OT, OU, ca, cb, al3, OV int32
	var OW, al4, ov, al5, al6, OX, xB, al7, OY, OZ, O0, O1, O2, al8, ow, al9 int32
	var j0, ama, amb, amc, ox, amd, aq, O3, j1, ame, amf, xC, amg, O4, oy, amh int32
	var ami, amj, O5, amk, xD, xE, O6, O7, O8, xF, O9, Pa, j2, xG, aml, amm int32
	var Pb, xH, amn, Pc, amo, Pd, amp, amq, amr, ams, amt, Pe, amu, cc, Pf, Pg int32
	var hA, amv, hB, Ph, Pi, xI, Pj, Pk, amw, amx, Pl, amy, dF, Pm, amz, amA int32
	var amB, Pn, amC, j3, Po, Pp, oz, xJ, xK, amD, hC, Pq, amE, Pr, xL, Ps int32
	var Pt, amF, eF, hD, amG, hE, Pu, Pv, xM, Pw, Px, amH, amI, Py, amJ, al int32
	var Pz, amK, xN, hF, xO, da, amL, PA, PB, amM, db, xP, j4, PC, amN, PD int32
	var amO, amP, xQ, amQ, amR, amS, amT, amU, PE, PF, amV, amW, amX, amY, PG, amZ int32
	var am0, PH, am1, PI, am2, f4, hG, f5, hH, am3, hI, PJ, PK, xR, PL, PM int32
	var am4, am5, PN, am6, xS, aI, am7, PO, PP, am8, PQ, xT, xU, xV, oA, am9 int32
	var oB, f6, xW, xX, xY, PR, ana, xZ, x0, PS, f7, x1, x2, x3, oC, anb int32
	var PT, anc, and, ane, x4, PU, PV, j5, j6, eG, x5, oD, oE, oF, oG, PW int32
	var hJ, eH, hK, hL, anf, PX, ang, eI, ai, hM, eJ, dc, eK, eL, eM, eN int32
	var ag, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, hN, anh int32
	var hO, PY, PZ, x6, P0, P1, ani, anj, P2, ank, x7, aJ, anl, P3, P4, anm int32
	var P5, x8, P6, x9, oH, ann, oI, f8, ya, yb, yc, P7, ano, yd, ye, P8 int32
	var f9, yf, yg, yh, oJ, anp, P9, anq, anr, ans, yi, Qa, Qb, j7, j8, ant int32
	var Qc, ga, Qd, yj, anu, anv, anw, anx, Qe, yk, Qf, yl, Qg, ym, yn, yo int32
	var oK, Qh, yp, yq, yr, anz, anA, Qi, anB, anC, anD, Qj, anE, anF, Qk, anG int32
	var anH, anI, oL, ys, Ql, yt, yu, yv, oM, Qm, yw, yx, yy, Qn, yz, yA int32
	var yB, oN, Qo, yC, yD, anJ, anK, Qp, anL, anM, anN, Qq, gb, bA, gc, gd int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu int32
	var gv, gw, Qr, Qs, yE, Qt, Qu, anO, j9, anP, Qv, anQ, yF, Qw, anR, Qx int32
	var ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp int32
	var kq, kr, ks, kt, ku, kv, hP, r, hQ, gx, hR, hS, hT, hU, aV, hV int32
	var hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, Qy, Qz, yG, QA, QB int32
	var anS, kw, anT, QC, anU, yH, QD, anV, QE, QF, QG, yI, QH, QI, anW, yJ int32
	var QJ, anX, yK, QK, anY, QL, QM, QN, yL, QO, QP, anZ, yM, QQ, an0, yN int32
	var QR, an1, QS, an2, an3, an4, oO, kx, QT, an5, e1, an6, oP, an7, an8, an9 int32
	var QU, yO, at, h7, h8, QV, QW, aoa, QX, oQ, yP, QY, QZ, Q0, e2, Q1 int32
	var Q2, Q3, Q4, Q5, Q6, Q7, Q8, Q9, Ra, Rb, Rc, Rd, Re, Rf, aob, Rg int32
	var yQ, aoc, aod, aoe, aof, aog, aoh, aoi, aoj, aok, aol, aom, aon, aoo, Rh, Ri int32
	var aop, Rj, a4, aK, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, aoq, Rk, oR, oS, oT, oU, oV, oW, oX, oY int32
	var oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, cd, ce, bB, cf int32
	var X, cg, h9, gy, ch, ci, cj, ck, ay, cl, cm, cn, co, cp, cq, aor int32
	var Rl, yR, Rm, yS, aos, Rn, Ro, aot, Rp, aou, Rq, pb, yT, yU, aov, ky int32
	var yV, Rr, yW, Rs, dG, dH, A, dI, p, dJ, gz, dK, dL, dM, dN, n int32
	var dO, dP, dQ, dR, dS, dT, Rt, Ru, Rv, yX, Rw, Rx, aow, kz, Ry, ia int32
	var yY, Rz, aox, RA, aoy, aoz, yZ, RB, kA, RC, aoA, aoB, aoC, RD, gA, aoD int32
	var aoE, aoF, aoG, RE, RF, RG, y0, y1, RH, e3, RI, aoH, ib, y2, pc, ic int32
	var y3, y4, y5, aoI, aoJ, RJ, RK, y6, y7, y8, aoK, aoL, RL, RM, y9, za int32
	var RN, aoM, aoN, aoO, aoP, aoQ, aoR, aoS, aoT, bC, RO, RP, aoU, pd, RQ, pe int32
	var pf, zb, dd, aoV, RR, RS, aoW, de, zc, kB, RT, aoX, RU, aoY, aoZ, zd int32
	var ao0, ao1, ao2, ze, ao3, RV, RW, ao4, ao5, ao6, ao7, RX, ao8, ao9, D, apa int32
	var e4, RY, apb, id, zf, pg, ie, zg, zh, zi, apc, apd, RZ, R0, zj, zk int32
	var zl, ape, apf, R1, R2, zm, zn, R3, apg, aph, api, apj, apk, apl, apm, kC int32
	var apn, apo, zo, app, R4, ph, apq, apr, aps, R5, apt, zp, zq, R6, R7, R8 int32
	var zr, R9, Sa, kD, zs, apu, apv, Sb, zt, apw, Sc, apx, Sd, apy, apz, apA int32
	var apB, e5, kE, zu, df, apC, Se, Sf, apD, dg, zv, kF, Sg, apE, Sh, apF int32
	var apG, zw, apH, apI, apJ, apK, apL, Si, Sj, apM, apN, apO, apP, Sk, apQ, apR int32
	var Sl, apS, apT, apU, Sm, apV, kG, zx, Sn, zy, So, apW, Sp, pi, pj, Sq int32
	var Sr, Ss, pk, St, Su, zz, Sv, Sw, Sx, gB, gC, gD, gE, gF, gG, gH int32
	var gI, gJ, gK, gL, gM, gN, gO, gP, gQ, pl, pm, pn, zA, zB, po, pp int32
	var pq, pr, ps, pt, pu, pv, pw, px, py, zC, Sy, pz, zD, pA, Sz, SA int32
	var SB, SC, SD, SE, SF, SG, SH, SI, SJ, zE, apX, bD, apY, SK, apZ, SL int32
	var zF, kH, pB, zG, zH, zI, zJ, zK, zL, zM, zN, zO, zP, zQ, ap0, ap1 int32
	var SM, zR, ig, SN, zS, SO, SP, SQ, SR, pC, SS, zT, ST, SU, SV, SW int32
	var ap2, SX, kI, gR, ih, kJ, SY, zU, zV, SZ, gS, S0, kK, kL, S1, S2 int32
	var ap3, ap4, S3, S4, ap5, ap6, S5, S6, S7, bE, e6, pD, ap7, S8, pE, zW int32
	var pF, ap8, S9, pG, zX, pH, ap9, zY, pI, zZ, pJ, aqa, Ta, Tb, gT, gU int32
	var kM, aqb, pK, z0, aqc, Tc, Td, Te, Tf, z1, Tg, z2, ii, ij, pL, Th int32
	var aqd, Ti, Tj, z3, z4, ik, il, bF, im, bG, in, io, au, pM, z5, dh int32
	var aqe, Tk, Tl, aqf, di, z6, kN, Tm, aqg, Tn, aqh, aqi, z7, aqj, aqk, aql int32
	var aqm, aqn, To, Tp, aqo, aqp, aqq, aqr, Tq, aqs, aqt, Tr, Ts, Tt, Tu, z8 int32
	var Tv, Tw, aqu, aqv, z9, pN, Tx, Aa, Ab, Ty, Ac, aqw, kO, Ad, Tz, Ae int32
	var TA, TB, aqx, ip, Af, Ag, Ah, pO, TC, aqy, aqz, TD, TE, TF, Ai, Aj int32
	var TG, TH, Ak, Al, Am, pP, TI, An, Ao, Ap, aqA, aqB, aqC, Aq, aqD, kP int32
	var Ar, TJ, As, TK, At, aqE, bH, bI, av, bJ, bK, pQ, aqF, iq, pR, TL int32
	var pS, TM, TN, TO, Au, TP, TQ, ir, TR, TS, TT, TU, TV, TW, is, it int32
	var e7, iu, iv, aqG, TX, cr, pT, pU, cs, gV, aqH, Av, TY, aqI, dU, TZ int32
	var aqJ, Aw, T1, Ax, aqK, kQ, Ay, T2, Az, T3, aqL, aqM, aqN, T4, aqO, T5 int32
	var e8, e9, dV, ct, cu, bL, fa, kR, aqP, kS, AA, T6, AB, T7, aqQ, AC int32
	var AD int32
	var dW, T8, T9, pV, pW, pX, Ua, pY, aqR, aqS, aqT, aqU, pZ, aqV, aqW, aqX int64
	var aqY, aqZ, aq0, Ub, aq1, Uc, aq2, Ud, aq3, Ue, aq4, aq5, Uf, kT, aq6, Ug int64
	var p0, aq7, aq8, Uh, kU, aq9, ara, arb, arc, Ui, Uj, ard, are, arf, arg, arh int64
	var ari, arj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Uz, abW, abZ, ac9, adg, adp, ads, adJ, adM, aev, aey, aeU, aeX, afj, afm, afZ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = af2, agg, agj, agx, agA, agQ, agT, ag4, ahD, ahG, ahS, ahV, aim, ajb, aje, ajt
	_, _, _, _, _, _, _, _, _, _, _, _, _ = al0, amB, amQ, amT, ao0, apH, apK, apT, apW, aqj, aqm, aqH, aqN
	Y = 0
	Uk = m.G0
	g = Uk - 208
	m.G0 = g
	Ul = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Ul != 2 {
		goto aZ
	}
	iw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if iw == 0 {
		goto aZ
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(iw)+8))
	AE = 0
	if base.B2i32(p1 == AE)|base.B2i32(p1 == 25542640) == AE {
		goto gc
	}
gd:
	p2 = *(*int32)(unsafe.Add(a, uint32(iw)+4))
	AF = 0
	if base.B2i32(p2 == AF)|base.B2i32(p2 == 25542640) == AF {
		goto ge
	}
gf:
	if iw == 25542640 {
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn1062(m, iw)
	a = m.M
	b = m.StepsLeft
aZ:
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = dW
	Um = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(Um)
	*(*int64)(unsafe.Add(a, uint32(l0)+13)) = dW
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = dW
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dW
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = kV
	*(*int64)(unsafe.Add(a, uint32(g)+136)) = dW
	*(*int64)(unsafe.Add(a, uint32(g)+128)) = dW
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = kV
	*(*int64)(unsafe.Add(a, uint32(g)+104)) = dW
	*(*int64)(unsafe.Add(a, uint32(g)+96)) = dW
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = kV
	Un = *(*int32)(unsafe.Add(a, uint32(l1)))
	Uo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = dW
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 17
	fb = l0 + 19
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = fb
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 25543348
	*(*uint8)(unsafe.Add(a, uint32(g)+56)) = uint8(kV)
	T8 = base.I64_extend_i32_u(Un)
	T9 = base.I64_extend_i32_u(Uo)
	pV = T8 | T9<<32
	if l2 != 0 {
		goto gg
	}
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = pV
	*(*int64)(unsafe.Add(a, uint32(g)+160)) = pV
	m.StepsLeft = b - 1
	Fn8640(m, g+16, g+36, 0, g+92)
	a = m.M
	b = m.StepsLeft
gh:
	ix = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if 0 < ix {
		goto gi
	}
	dX = *(*int32)(unsafe.Add(a, uint32(g)+52))
	Up = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if Up != 0 {
		kW = dX
		goto cs
	}
	if dX < 0 {
		iy = ix
		fc = dX
		goto a0
	}
	if uint32(dX) <= 16 {
		goto gj
	}
	if dX == 17 {
		goto gk
	}
	AH = 15
gl:
	p3 = AH
gm:
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = p3
	iy = p3
	fc = dX
a0:
	if 16 < fc {
		kW = fc
		goto cs
	}
	if iy != 15 {
		p5 = iy
		dj = fc
		dk = Y
		ar = fb
		goto gn
	}
	kW = fc
cs:
	iz = kW + 1
	if iz != 0 {
		goto gp
	}
	iA = 25542640
gq:
	p4 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = p4
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 0
	if p4 < iz {
		goto gr
	}
	AJ = p4
gs:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = AJ
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = iA
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 25543348
	Uq = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+56)) = uint8(Uq)
	pW = T9<<32 | T8
	if l2 != 0 {
		goto gt
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = pW
	*(*int64)(unsafe.Add(a, uint32(g)+160)) = pW
	m.StepsLeft = b - 1
	Fn8640(m, g, g+36, 0, g+92)
	a = m.M
	b = m.StepsLeft
gu:
	AK = 0
	iB = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if AK < iB {
		kY = iB
		kZ = AK
		goto a1
	}
	fd = *(*int32)(unsafe.Add(a, uint32(g)+52))
	Ur = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if Ur != 0 {
		kX = 15
		goto ct
	}
	if fd < 0 {
		kY = iB
		kZ = fd
		goto a1
	}
	if fd <= kW {
		goto gv
	}
	if iz == fd {
		goto gw
	}
	AM = 15
gx:
	kX = AM
ct:
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = kX
	kY = kX
	kZ = fd
a1:
	p5 = kY
	dj = kZ
	dk = iA
	ar = iA
gn:
	if base.B2i32(p5 == -124)|base.B2i32(0 < p5) != 0 {
		ct = l0
		cu = g
		bL = dk
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = ar
	AN = 64
	m.StepsLeft = b - 1
	AO = Fn1014(m, ar, AN)
	a = m.M
	b = m.StepsLeft
	Us = int32(*(*uint8)(unsafe.Add(a, uint32(AO))))
	if Us == AN {
		goto gy
	}
	dl = 0
gz:
	AP = 95
	m.StepsLeft = b - 1
	AQ = Fn1014(m, ar, AP)
	a = m.M
	b = m.StepsLeft
	Ut = int32(*(*uint8)(unsafe.Add(a, uint32(AQ))))
	if Ut == AP {
		goto gA
	}
	gW = 0
gB:
	if dl != 0 {
		goto gC
	}
	if gW == 0 {
		goto gD
	}
	p9 = gW
	AX = ar
	qa = g + 96
	AY = Y
	qb = g + 128 | 4
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(qa))) = p9 - AX
	AZ = 1
	iD = p9 + AZ
	*(*int32)(unsafe.Add(a, uint32(qb))) = iD
	k2 = AY + AZ
	A0 = 95
	m.StepsLeft = b - 1
	A1 = Fn1014(m, iD, A0)
	a = m.M
	b = m.StepsLeft
	Uv = int32(*(*uint8)(unsafe.Add(a, uint32(A1))))
	if Uv == A0 {
		goto gF
	}
	qc = 0
gG:
	if qc == 0 {
		cv = iD
		fe = k2
		goto W
	}
	A2 = 4
	if uint32(k2) < 3 {
		p9 = qc
		AX = iD
		qa = qa + A2
		AY = k2
		qb = qb + A2
		goto gE
	}
	cv = iD
	fe = k2
W:
	A3 = 64
	m.StepsLeft = b - 1
	A4 = Fn1014(m, cv, A3)
	a = m.M
	b = m.StepsLeft
	Uw = int32(*(*uint8)(unsafe.Add(a, uint32(A4))))
	if Uw == A3 {
		goto gH
	}
	gX = 0
gI:
	A5 = 46
	m.StepsLeft = b - 1
	A6 = Fn1014(m, cv, A5)
	a = m.M
	b = m.StepsLeft
	Ux = int32(*(*uint8)(unsafe.Add(a, uint32(A6))))
	if Ux == A5 {
		goto gJ
	}
	gY = 0
gK:
	if gX|gY != 0 {
		goto gL
	}
	Ba = ar + dj - cv
gM:
	*(*int32)(unsafe.Add(a, uint32(g+96+fe<<2))) = Ba
	if dl != 0 {
		goto gN
	}
	k3 = 0
gO:
	dm = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if 11 < dm {
		ct = l0
		cu = g
		bL = dk
		goto e
	}
	Uz = base.B2i32(0 < dm)
	Be = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if Be != 4 {
		goto gP
	}
	k4 = 1
	k5 = 0
	iE = *(*int32)(unsafe.Add(a, uint32(g)+132))
	UA = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	if uint32((UA&223-91)&255) < 230 {
		k9 = Y
		la = k4
		lb = k5
		goto av
	}
	UB = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+1)))
	if uint32((UB&223-91)&255) < 230 {
		k9 = Y
		la = k4
		lb = k5
		goto av
	}
	UC = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+2)))
	if uint32((UC&223-91)&255) < 230 {
		k9 = Y
		la = k4
		lb = k5
		goto av
	}
	UD = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+3)))
	if uint32((UD&223-91)&255) < 230 {
		cw = 0
		ff = Y
		lc = k4
		fg = Y
		cx = k5
		goto a2
	}
	UE = *(*int32)(unsafe.Add(a, uint32(g)+104))
	qd = UE
	k6 = iE
	Bf = g + 128 | 8
	k7 = 4
	k8 = 2
gQ:
	switch qd {
	case 0:
		goto gR
	default:
		cw = 0
		ff = k6
		lc = k8
		fg = Y
		cx = k7
	case 2, 3:
		goto gS
	}
a2:
	ld = l0 + 5
	if 0 < dm {
		goto gT
	}
	fh = 0
gU:
	Bg = lc << 2
	UG = *(*int32)(unsafe.Add(a, uint32(Bg+(g+96))))
	if UG <= 0 {
		goto gV
	}
	UH = *(*int32)(unsafe.Add(a, uint32(g+128+Bg)))
	Bh = UH - ar
	if k3 != 0 {
		qg = Bh
		goto a3
	}
	qe = Bh
gW:
	if base.B2i32(16 < dj)|base.B2i32(3 < dm) != 0 {
		qg = qe
		goto a3
	}
	qf = 0
	if base.B2i32(fh == qf)|base.B2i32(dm <= qf) == qf {
		goto gX
	}
gY:
	UI = 0
	*(*uint8)(unsafe.Add(a, uint32(fh+ld))) = uint8(UI)
	Bi = l0 + 9
	if cx != 0 {
		goto gZ
	}
g0:
	UJ = 0
	*(*uint8)(unsafe.Add(a, uint32(Bi+cx))) = uint8(UJ)
	Bj = l0 + 14
	if cw != 0 {
		goto g1
	}
g2:
	UK = 0
	*(*uint8)(unsafe.Add(a, uint32(Bj+cw))) = uint8(UK)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(qe)
	as = dk
cu:
	if l2 == 0 {
		e8 = l0
		e9 = g
		dV = as
		goto J
	}
	US = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch US {
	case 0:
		dn = 8637602
		goto a4
	case 1:
		goto g3
	case 2:
		goto g4
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gc:
	m.StepsLeft = b - 1
	Fn1062(m, p1)
	a = m.M
	b = m.StepsLeft
	goto gd
ge:
	m.StepsLeft = b - 1
	Fn1062(m, p2)
	a = m.M
	b = m.StepsLeft
	goto gf
gg:
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = pV
	*(*int64)(unsafe.Add(a, uint32(g)+160)) = pV
	m.StepsLeft = b - 1
	Fn8640(m, g+24, g+36, 1, g+92)
	a = m.M
	b = m.StepsLeft
	goto gh
a5:
	m.G0 = AD + 208
	m.StepsLeft = b
	return AC
ah:
	aqP = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+4)))
	if aqP != 2 {
		goto a6
	}
	kS = *(*int32)(unsafe.Add(a, uint32(fa)+28))
	if kS == 0 {
		goto a6
	}
	AA = *(*int32)(unsafe.Add(a, uint32(kS)+8))
	T6 = 0
	if base.B2i32(AA == T6)|base.B2i32(AA == 25542640) == T6 {
		goto g5
	}
g6:
	AB = *(*int32)(unsafe.Add(a, uint32(kS)+4))
	T7 = 0
	if base.B2i32(AB == T7)|base.B2i32(AB == 25542640) == T7 {
		goto g7
	}
g8:
	if kS == 25542640 {
		goto a6
	}
	m.StepsLeft = b - 1
	Fn1062(m, kS)
	a = m.M
	b = m.StepsLeft
a6:
	aqQ = 0
	*(*uint8)(unsafe.Add(a, uint32(fa)+4)) = uint8(aqQ)
	AC = fa
	AD = kR
	goto a5
gi:
	iy = ix
	fc = 0
	goto a0
gj:
	AG = 0
	*(*uint8)(unsafe.Add(a, uint32(dX+fb))) = uint8(AG)
	if ix == -124 {
		p3 = AG
		goto gm
	}
	iy = ix
	fc = dX
	goto a0
gk:
	AH = -124
	goto gl
gp:
	m.StepsLeft = b - 1
	AI = Fn1061(m, iz)
	a = m.M
	b = m.StepsLeft
	if AI == 0 {
		fa = l0
		kR = g
		goto ah
	}
	iA = AI
	goto gq
gr:
	AJ = iz
	goto gs
gt:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = pW
	*(*int64)(unsafe.Add(a, uint32(g)+160)) = pW
	m.StepsLeft = b - 1
	Fn8640(m, g+8, g+36, 1, g+92)
	a = m.M
	b = m.StepsLeft
	goto gu
gv:
	AL = 0
	*(*uint8)(unsafe.Add(a, uint32(fd+iA))) = uint8(AL)
	if iB == -124 {
		kX = AL
		goto ct
	}
	kY = iB
	kZ = fd
	goto a1
gw:
	AM = -124
	goto gx
e:
	if base.B2i32(bL == 0)|base.B2i32(bL == 25542640) != 0 {
		fa = ct
		kR = cu
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, bL)
	a = m.M
	b = m.StepsLeft
	fa = ct
	kR = cu
	goto ah
gy:
	dl = AO
	goto gz
gA:
	gW = AQ
	goto gB
gC:
	if uint32(dl) <= uint32(gW) {
		goto g9
	}
	if gW == 0 {
		cv = ar
		fe = Y
		goto W
	}
	p6 = gW
	AR = ar
	p7 = g + 96
	AS = Y
	p8 = g + 128 | 4
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p7))) = p6 - AR
	AT = 1
	iC = p6 + AT
	*(*int32)(unsafe.Add(a, uint32(p8))) = iC
	k0 = AS + AT
	AU = 95
	m.StepsLeft = b - 1
	AV = Fn1014(m, iC, AU)
	a = m.M
	b = m.StepsLeft
	Uu = int32(*(*uint8)(unsafe.Add(a, uint32(AV))))
	if Uu == AU {
		goto hb
	}
	k1 = 0
hc:
	if base.B2i32(uint32(dl) <= uint32(k1))|base.B2i32(k1 == 0) != 0 {
		cv = iC
		fe = k0
		goto W
	}
	AW = 4
	if uint32(k0) < 3 {
		p6 = k1
		AR = iC
		p7 = p7 + AW
		AS = k0
		p8 = p8 + AW
		goto ha
	}
	cv = iC
	fe = k0
	goto W
g9:
	cv = ar
	fe = Y
	goto W
hb:
	k1 = AV
	goto hc
gD:
	cv = ar
	fe = Y
	goto W
gF:
	qc = A1
	goto gG
gH:
	gX = A4
	goto gI
gJ:
	gY = A6
	goto gK
gL:
	if uint32(gY) < uint32(gX) {
		goto hd
	}
	A7 = gX
he:
	if gY != 0 {
		goto hf
	}
	A8 = gX
hg:
	if gX != 0 {
		goto hh
	}
	A9 = gY
hi:
	Ba = A9 - cv
	goto gM
hd:
	A7 = gY
	goto he
hf:
	A8 = A7
	goto hg
hh:
	A9 = A8
	goto hi
gN:
	Bb = 61
	m.StepsLeft = b - 1
	Bc = Fn1014(m, dl+1, Bb)
	a = m.M
	b = m.StepsLeft
	Uy = int32(*(*uint8)(unsafe.Add(a, uint32(Bc))))
	if Uy == Bb {
		goto hj
	}
	Bd = 0
hk:
	k3 = base.B2i32(Bd != 0)
	goto gO
hj:
	Bd = Bc
	goto hk
av:
	cw = 0
	ff = k9
	lc = la
	fg = Y
	cx = lb
	goto a2
gP:
	qd = Be
	k6 = Y
	Bf = g + 128 | 4
	k7 = 0
	k8 = 1
	goto gQ
gR:
	k9 = k6
	la = k8 + 1
	lb = k7
	goto av
gS:
	UF = *(*int32)(unsafe.Add(a, uint32(Bf)))
	cw = qd
	ff = k6
	lc = k8 + 1
	fg = UF
	cx = k7
	goto a2
gT:
	fh = dm
	goto gU
a3:
	if ar != fb {
		goto hl
	}
	if dj == 0 {
		ct = l0
		cu = g
		bL = dk
		goto e
	}
	Bl = 0
	if base.B2i32(dk == Bl)|base.B2i32(dk == 25542640) == Bl {
		goto hm
	}
hn:
	Bm = dj + 1
	if Bm == 0 {
		goto ho
	}
	m.StepsLeft = b - 1
	Bn = Fn1061(m, Bm)
	a = m.M
	b = m.StepsLeft
	if Bn == 0 {
		fa = l0
		kR = g
		goto ah
	}
	dY = Bn
hp:
	if dj != 0 {
		goto hq
	}
hr:
	qh = 0
	*(*uint8)(unsafe.Add(a, uint32(dY+dj))) = uint8(qh)
	if qh < dm {
		goto hs
	}
	qi = qh
ht:
	if cx != 0 {
		goto hu
	}
	qj = ff
hv:
	if cw == 0 {
		le = dY
		qk = qj
		ql = qi
		qm = fg
		goto cv
	}
	le = dY
	qk = qj
	ql = qi
	qm = dY + (fg - fb)
cv:
	m.StepsLeft = b - 1
	lf = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if lf == 0 {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(lf)+12)) = qg
	*(*int64)(unsafe.Add(a, uint32(lf)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = lf
	UL = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(UL)
	qn = 0
	if base.B2i32(fh == qn)|base.B2i32(dm <= qn) == qn {
		goto hx
	}
hy:
	UM = 0
	*(*uint8)(unsafe.Add(a, uint32(fh+ld))) = uint8(UM)
	Bp = l0 + 17
	if cx != 0 {
		goto hz
	}
hA:
	UN = 0
	*(*uint8)(unsafe.Add(a, uint32(Bp+cx))) = uint8(UN)
	Bq = l0 + 23
	if cw != 0 {
		goto hB
	}
hC:
	iF = 0
	*(*uint8)(unsafe.Add(a, uint32(cw+Bq))) = uint8(iF)
	Br = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	qo = *(*int32)(unsafe.Add(a, uint32(Br)+4))
	if base.B2i32(qo == iF)|base.B2i32(qo == 25542640) == iF {
		goto hD
	}
hE:
	*(*int32)(unsafe.Add(a, uint32(Br)+4)) = le
	if k3^1|base.B2i32(ar == dl) != 0 {
		as = iF
		goto cu
	}
	lg = dl - ar
	Bs = lg + 1
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Bt = *(*int32)(unsafe.Add(a, uint32(iG)+4))
	qp = *(*int32)(unsafe.Add(a, uint32(iG)+8))
	Bu = 0
	if base.B2i32(qp == Bu)|base.B2i32(qp == 25542640) == Bu {
		goto hF
	}
hG:
	if Bs == 0 {
		goto hH
	}
	m.StepsLeft = b - 1
	qq = Fn1061(m, Bs)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(iG)+8)) = qq
	if qq == 0 {
		goto hI
	}
	Bw = qq
hJ:
	if lg != 0 {
		goto hK
	}
hL:
	UO = *(*int32)(unsafe.Add(a, uint32(iG)+8))
	UP = 0
	*(*uint8)(unsafe.Add(a, uint32(UO+lg))) = uint8(UP)
hI:
	UQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	UR = *(*int32)(unsafe.Add(a, uint32(UQ)+8))
	if UR == 0 {
		fa = l0
		kR = g
		goto ah
	}
	as = iF
	goto cu
gV:
	if k3 == 0 {
		qe = dj
		goto gW
	}
	qg = dl - ar
	goto a3
gX:
	base.MemoryCopy(m, ld, ar, fh)
	goto gY
gZ:
	base.MemoryCopy(m, Bi, ff, cx)
	goto g0
g1:
	base.MemoryCopy(m, Bj, fg, cw)
	goto g2
hl:
	if 0 < dm {
		goto hM
	}
	Bk = 0
hN:
	le = dk
	qk = ff
	ql = Bk
	qm = fg
	goto cv
hM:
	Bk = ar
	goto hN
hm:
	m.StepsLeft = b - 1
	Fn1062(m, dk)
	a = m.M
	b = m.StepsLeft
	goto hn
ho:
	dY = 25542640
	goto hp
hq:
	base.MemoryCopy(m, dY, ar, dj)
	goto hr
hs:
	qi = dY
	goto ht
hu:
	qj = dY + (ff - fb)
	goto hv
hw:
	Bo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(Bo)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Bo
	ct = l0
	cu = g
	bL = le
	goto e
hx:
	base.MemoryCopy(m, ld, ql, fh)
	goto hy
hz:
	base.MemoryCopy(m, Bp, qk, cx)
	goto hA
hB:
	base.MemoryCopy(m, Bq, qm, cw)
	goto hC
hD:
	m.StepsLeft = b - 1
	Fn1062(m, qo)
	a = m.M
	b = m.StepsLeft
	goto hE
hF:
	m.StepsLeft = b - 1
	Fn1062(m, qp)
	a = m.M
	b = m.StepsLeft
	goto hG
hH:
	Bv = 25542640
	*(*int32)(unsafe.Add(a, uint32(iG)+8)) = Bv
	Bw = Bv
	goto hJ
hK:
	if Bt != 0 {
		goto hO
	}
	Bx = 8637602
hP:
	base.MemoryCopy(m, Bw, Bx, lg)
	goto hL
hO:
	Bx = Bt
	goto hP
J:
	if base.B2i32(dV == 0)|base.B2i32(dV == 25542640) != 0 {
		AC = e8
		AD = e9
		goto a5
	}
	m.StepsLeft = b - 1
	Fn1062(m, dV)
	a = m.M
	b = m.StepsLeft
	AC = e8
	AD = e9
	goto a5
a4:
	UU = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if 0 < UU {
		ct = l0
		cu = g
		bL = as
		goto e
	}
	UV = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	switch UV - 99 {
	case 0:
		goto hQ
	default:
	case 2:
		goto hR
	}
a7:
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	BA = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if base.B2i32(qr == 0)|base.B2i32(qr != BA) != 0 {
		qv = qr
		qw = BA
		goto cw
	}
	qs = dn + 1
	qt = 8546097
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(qt))))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(qs))))
	if lh == 0 {
		qv = lh
		qw = qu
		goto cw
	}
	BB = 1
	if lh == qu {
		qs = qs + BB
		qt = qt + BB
		goto hS
	}
	qv = lh
	qw = qu
cw:
	if qv-qw == 0 {
		e8 = l0
		e9 = g
		dV = as
		goto J
	}
	UZ = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if UZ != 0 {
		goto hT
	}
	U0 = 1
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(U0)
	qx = 0
	U1 = m.G0
	do = U1 - 32
	m.G0 = do
	*(*int32)(unsafe.Add(a, _consts[55])) = 4742
	U2 = 4
	fi = g + 92
	U3 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if U3 <= qx {
		goto hU
	}
hV:
	gZ = 0
cx:
	U6 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 0 < U6 {
		goto cy
	}
	qD = 25543472
	qE = qx
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qF = 1
	*(*int32)(unsafe.Add(a, uint32(do)+12)) = qF
	BF = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(do)+24)) = BF
	*(*int32)(unsafe.Add(a, uint32(do)+20)) = qF
	*(*int32)(unsafe.Add(a, uint32(do)+16)) = BF
	m.StepsLeft = b - 1
	Fn8594(m, do+28, gZ, do+16, do+12, qF, fi)
	a = m.M
	b = m.StepsLeft
	BG = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 0 < BG {
		goto hX
	}
	if uint32(qE) < 177 {
		qD = qD + 4
		qE = qE + 1
		goto hW
	}
hX:
	if 0 < BG {
		goto cy
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = gZ
cz:
	m.G0 = do + 32
	BH = *(*int32)(unsafe.Add(a, uint32(g)+92))
	*(*int32)(unsafe.Add(a, _consts[57])) = BH
	if 0 < BH {
		ct = l0
		cu = g
		bL = as
		goto e
	}
hY:
	U7 = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	U8 = Fn8593(m, U7, dn)
	a = m.M
	b = m.StepsLeft
	if U8 != 0 {
		e8 = l0
		e9 = g
		dV = as
		goto J
	}
	U9 = *(*int32)(unsafe.Add(a, uint32(g)+92))
	qG = 0
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = qG
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 40
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = g + 45
	*(*uint16)(unsafe.Add(a, uint32(g)+44)) = uint16(qG)
	if qG < U9 {
		ct = l0
		cu = g
		bL = as
		goto e
	}
	pX = 0
	*(*int64)(unsafe.Add(a, uint32(g)+168)) = pX
	*(*int64)(unsafe.Add(a, uint32(g)+160)) = pX
	*(*int64)(unsafe.Add(a, uint32(g)+180)) = pX
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = 25857440
	*(*int64)(unsafe.Add(a, uint32(g)+188)) = pX
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 4741
	m.StepsLeft = b - 1
	BI = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = BI
	if BI == 0 {
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = 8
h0:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(g)+200)) = aj
	fj = g + 36
	Va = m.G0
	e = Va - 416
	m.G0 = e
	dZ = g + 160
	d = g + 92
	Vb = *(*int32)(unsafe.Add(a, uint32(d)))
	if Vb <= aj {
		goto h1
	}
	s = l0
	G1 = aj
	i = e
	f = d
	aw = g
	l = dZ
	ax = as
	h = fj
	G2 = 0
h2:
	*(*int32)(unsafe.Add(a, uint32(dZ)+40)) = G2
	abI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < abI {
		cr = s
		pT = G1
		pU = i
		cs = aw
		gV = ax
		goto aw
	}
	G3 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = G3
	abJ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(abJ))) = uint8(G3)
	G4 = 8637602
	abK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	switch abK {
	case 0:
		i3 = G4
		goto a8
	case 1:
		goto h3
	case 2:
		goto h4
	default:
	}
X:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g3:
	dn = fb
	goto a4
g4:
	UT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	By = *(*int32)(unsafe.Add(a, uint32(UT)+4))
	if By != 0 {
		goto h5
	}
	Bz = 8637602
h6:
	dn = Bz
	goto a4
h5:
	Bz = By
	goto h6
hQ:
	UY = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+1)))
	if UY == 0 {
		e8 = l0
		e9 = g
		dV = as
		goto J
	}
	goto a7
hR:
	UW = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+1)))
	if UW != 110 {
		goto a7
	}
	UX = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+2)))
	if UX == 0 {
		e8 = l0
		e9 = g
		dV = as
		goto J
	}
	goto a7
hT:
	BC = *(*int32)(unsafe.Add(a, _consts[57]))
	if BC <= 0 {
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = BC
	ct = l0
	cu = g
	bL = as
	goto e
hU:
	m.StepsLeft = b - 1
	az = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto h7
	}
	*(*int64)(unsafe.Add(a, uint32(az)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = qx
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 4738
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(az)+48)) = uint8(U2)
	*(*int64)(unsafe.Add(a, uint32(az)+40)) = 1056964608
	qy = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(az)+28)) = qy
	qz = qy * 12
	if qz == 0 {
		goto h8
	}
	m.StepsLeft = b - 1
	qA = Fn1061(m, qz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az))) = qA
	if qA == 0 {
		goto h9
	}
	qB = qA
ia:
	li = qB
ib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(li))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(li+8))) = 0
	BE = li + 12
	if uint32(BE) < uint32(qz+qB) {
		li = BE
		goto ib
	}
	qC = 0
	*(*int32)(unsafe.Add(a, uint32(az)+36)) = qC
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = qC
	U4 = 1
	*(*uint8)(unsafe.Add(a, uint32(az)+49)) = uint8(U4)
	*(*int32)(unsafe.Add(a, uint32(az)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(qy), float32(0.5)))
	U5 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if qC < U5 {
		goto cA
	}
	gZ = az
	goto cx
h7:
	*(*int32)(unsafe.Add(a, uint32(fi))) = 7
	gZ = 0
	goto cx
cA:
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
	goto hV
h9:
	*(*int32)(unsafe.Add(a, uint32(fi))) = 7
	goto cA
h8:
	BD = 25542640
	*(*int32)(unsafe.Add(a, uint32(az))) = BD
	qB = BD
	goto ia
cy:
	if gZ == 0 {
		goto cz
	}
	m.StepsLeft = b - 1
	Fn8591(m, gZ)
	a = m.M
	b = m.StepsLeft
	goto cz
hZ:
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = 7
	goto h0
ic:
	m.StepsLeft = b - 1
	aqH = Fn8928(m, g+176)
	a = m.M
	b = m.StepsLeft
	if pT != 0 {
		goto id
	}
ie:
	T4 = *(*int32)(unsafe.Add(a, uint32(cs)+92))
	aqO = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+44)))
	if aqO != 0 {
		goto ig
	}
	if 0 < T4 {
		ct = cr
		cu = cs
		bL = gV
		goto e
	}
	e8 = cr
	e9 = cs
	dV = gV
	goto J
h1:
	Vc = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if Vc == 0 {
		goto ih
	}
	Cc = *(*int32)(unsafe.Add(a, _consts[60]))
	if Cc <= 0 {
		tl = l0
		tm = aj
		tn = e
		to = d
		tp = g
		tq = dZ
		tr = as
		ts = fj
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Cc
	tl = l0
	tm = aj
	tn = e
	to = d
	tp = g
	tq = dZ
	tr = as
	ts = fj
cB:
	abH = *(*int32)(unsafe.Add(a, _consts[61]))
	s = tl
	G1 = tm
	i = tn
	f = to
	aw = tp
	l = tq
	ax = tr
	h = ts
	G2 = abH
	goto h2
ai:
	*(*int32)(unsafe.Add(a, _consts[61])) = iW
	abG = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, _consts[60])) = abG
	tl = iV
	tm = iX
	tn = iY
	to = g3
	tp = iZ
	tq = i0
	tr = i1
	ts = i2
	goto cB
ax:
	if aQ == 0 {
		goto a9
	}
	Gr = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if Gr != 0 {
		goto ii
	}
ij:
	te = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	Gt = 0
	if base.B2i32(te == Gt)|base.B2i32(te == 25542640) == Gt {
		goto ik
	}
il:
	m1 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	Gu = 0
	if base.B2i32(m1 == 25542640)|base.B2i32(m1 == Gu)|base.B2i32(m1 == aQ+20) == Gu {
		goto im
	}
in:
	Gv = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+84)) = Gv
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = Gv
	abm = *(*int32)(unsafe.Add(a, uint32(aQ)+96))
	if base.B2i32(aQ == 25542640)|base.B2i32(abm != 19700503) != 0 {
		goto a9
	}
	abn = *(*int32)(unsafe.Add(a, uint32(aQ)+100))
	if abn != 19641227 {
		goto a9
	}
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
a9:
	if aP == 0 {
		goto ba
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if Gw != 0 {
		goto io
	}
ip:
	tf = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	Gy = 0
	if base.B2i32(tf == Gy)|base.B2i32(tf == 25542640) == Gy {
		goto iq
	}
ir:
	m3 = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	Gz = 0
	if base.B2i32(m3 == 25542640)|base.B2i32(m3 == Gz)|base.B2i32(m3 == aP+20) == Gz {
		goto is
	}
it:
	GA = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+84)) = GA
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = GA
	abp = *(*int32)(unsafe.Add(a, uint32(aP)+96))
	if base.B2i32(aP == 25542640)|base.B2i32(abp != 19700503) != 0 {
		goto ba
	}
	abq = *(*int32)(unsafe.Add(a, uint32(aP)+100))
	if abq != 19641227 {
		goto ba
	}
	m.StepsLeft = b - 1
	Fn1062(m, aP)
	a = m.M
	b = m.StepsLeft
ba:
	if aO == 0 {
		goto bb
	}
	GB = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if GB != 0 {
		goto iu
	}
iv:
	tg = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	GD = 0
	if base.B2i32(tg == GD)|base.B2i32(tg == 25542640) == GD {
		goto iw
	}
ix:
	m5 = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	GE = 0
	if base.B2i32(m5 == 25542640)|base.B2i32(m5 == GE)|base.B2i32(m5 == aO+20) == GE {
		goto iy
	}
iz:
	GF = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+84)) = GF
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = GF
	abs = *(*int32)(unsafe.Add(a, uint32(aO)+96))
	if base.B2i32(aO == 25542640)|base.B2i32(abs != 19700503) != 0 {
		goto bb
	}
	abt = *(*int32)(unsafe.Add(a, uint32(aO)+100))
	if abt != 19641227 {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
bb:
	if aN == 0 {
		goto bc
	}
	GG = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if GG != 0 {
		goto iA
	}
iB:
	th = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	GI = 0
	if base.B2i32(th == GI)|base.B2i32(th == 25542640) == GI {
		goto iC
	}
iD:
	m7 = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	GJ = 0
	if base.B2i32(m7 == 25542640)|base.B2i32(m7 == GJ)|base.B2i32(m7 == aN+20) == GJ {
		goto iE
	}
iF:
	GK = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+84)) = GK
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = GK
	abv = *(*int32)(unsafe.Add(a, uint32(aN)+96))
	if base.B2i32(aN == 25542640)|base.B2i32(abv != 19700503) != 0 {
		goto bc
	}
	abw = *(*int32)(unsafe.Add(a, uint32(aN)+100))
	if abw != 19641227 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn1062(m, aN)
	a = m.M
	b = m.StepsLeft
bc:
	if aM == 0 {
		goto bd
	}
	GL = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if GL != 0 {
		goto iG
	}
iH:
	ti = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	GN = 0
	if base.B2i32(ti == GN)|base.B2i32(ti == 25542640) == GN {
		goto iI
	}
iJ:
	m9 = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	GO = 0
	if base.B2i32(m9 == 25542640)|base.B2i32(m9 == GO)|base.B2i32(m9 == aM+20) == GO {
		goto iK
	}
iL:
	GP = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+84)) = GP
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = GP
	aby = *(*int32)(unsafe.Add(a, uint32(aM)+96))
	if base.B2i32(aM == 25542640)|base.B2i32(aby != 19700503) != 0 {
		goto bd
	}
	abz = *(*int32)(unsafe.Add(a, uint32(aM)+100))
	if abz != 19641227 {
		goto bd
	}
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
bd:
	if aR == 0 {
		goto be
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if GQ != 0 {
		goto iM
	}
iN:
	tj = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	GS = 0
	if base.B2i32(tj == GS)|base.B2i32(tj == 25542640) == GS {
		goto iO
	}
iP:
	nb = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	GT = 0
	if base.B2i32(nb == 25542640)|base.B2i32(nb == GT)|base.B2i32(nb == aR+20) == GT {
		goto iQ
	}
iR:
	GU = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+84)) = GU
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = GU
	abB = *(*int32)(unsafe.Add(a, uint32(aR)+96))
	if base.B2i32(aR == 25542640)|base.B2i32(abB != 19700503) != 0 {
		goto be
	}
	abC = *(*int32)(unsafe.Add(a, uint32(aR)+100))
	if abC != 19641227 {
		goto be
	}
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
be:
	if aS == 0 {
		iV = fH
		iW = fI
		iX = fJ
		iY = fK
		g3 = fL
		iZ = fM
		i0 = fN
		i1 = fO
		i2 = fP
		goto ai
	}
	GV = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if GV != 0 {
		goto iS
	}
iT:
	tk = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	GX = 0
	if base.B2i32(tk == GX)|base.B2i32(tk == 25542640) == GX {
		goto iU
	}
iV:
	nd = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	GY = 0
	if base.B2i32(nd == 25542640)|base.B2i32(nd == GY)|base.B2i32(nd == aS+20) == GY {
		goto iW
	}
iX:
	GZ = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+84)) = GZ
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = GZ
	abE = *(*int32)(unsafe.Add(a, uint32(aS)+96))
	if base.B2i32(aS == 25542640)|base.B2i32(abE != 19700503) != 0 {
		iV = fH
		iW = fI
		iX = fJ
		iY = fK
		g3 = fL
		iZ = fM
		i0 = fN
		i1 = fO
		i2 = fP
		goto ai
	}
	abF = *(*int32)(unsafe.Add(a, uint32(aS)+100))
	if abF != 19641227 {
		iV = fH
		iW = fI
		iX = fJ
		iY = fK
		g3 = fL
		iZ = fM
		i0 = fN
		i1 = fO
		i2 = fP
		goto ai
	}
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
	iV = fH
	iW = fI
	iX = fJ
	iY = fK
	g3 = fL
	iZ = fM
	i0 = fN
	i1 = fO
	i2 = fP
	goto ai
cC:
	if ta != 25542640 {
		goto iY
	}
iZ:
	if s8 != 25542640 {
		goto i0
	}
i1:
	if s6 != 25542640 {
		goto i2
	}
i3:
	if s4 != 25542640 {
		goto i4
	}
i5:
	if s5 != 25542640 {
		goto i6
	}
i7:
	if s3 != 25542640 {
		goto i8
	}
i9:
	if s7 != 25542640 {
		goto ja
	}
jb:
	if s9 != 25542640 {
		goto jc
	}
jd:
	if s2 != 25542640 {
		goto je
	}
jf:
	m.StepsLeft = b - 1
	Fn8591(m, b3+300)
	a = m.M
	b = m.StepsLeft
	iU = *(*int32)(unsafe.Add(a, uint32(b3)+352))
	if iU == 0 {
		goto cD
	}
	abf = int32(*(*uint8)(unsafe.Add(a, uint32(iU)+8)))
	if abf == 0 {
		goto cE
	}
	Gk = *(*int32)(unsafe.Add(a, uint32(iU)))
	if Gk == 25542640 {
		goto cE
	}
	m.StepsLeft = b - 1
	Fn1062(m, Gk)
	a = m.M
	b = m.StepsLeft
cE:
	if iU == 25542640 {
		goto cD
	}
	m.StepsLeft = b - 1
	Fn1062(m, iU)
	a = m.M
	b = m.StepsLeft
cD:
	Gl = *(*int32)(unsafe.Add(a, uint32(b3)+356))
	if 0 < Gl {
		goto jg
	}
jh:
	abk = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+368)))
	if abk == 0 {
		fH = mL
		fI = mM
		fJ = mN
		fK = b3
		fL = mO
		aM = mP
		fM = mQ
		aN = mR
		fN = mS
		aO = mT
		aP = mU
		aQ = mV
		aR = mW
		fO = mX
		fP = mY
		aS = mZ
		goto ax
	}
	Gq = *(*int32)(unsafe.Add(a, uint32(b3)+360))
	if Gq == 25542640 {
		fH = mL
		fI = mM
		fJ = mN
		fK = b3
		fL = mO
		aM = mP
		fM = mQ
		aN = mR
		fN = mS
		aO = mT
		aP = mU
		aQ = mV
		aR = mW
		fO = mX
		fP = mY
		aS = mZ
		goto ax
	}
	m.StepsLeft = b - 1
	Fn1062(m, Gq)
	a = m.M
	b = m.StepsLeft
	fH = mL
	fI = mM
	fJ = mN
	fK = b3
	fL = mO
	aM = mP
	fM = mQ
	aN = mR
	fN = mS
	aO = mT
	aP = mU
	aQ = mV
	aR = mW
	fO = mX
	fP = mY
	aS = mZ
	goto ax
K:
	m.StepsLeft = b - 1
	Fn1062(m, fE)
	a = m.M
	b = m.StepsLeft
	mL = l0
	mM = fw
	mN = aj
	s2 = fx
	b3 = e
	s3 = fy
	mO = d
	s4 = fz
	mP = K
	s5 = fA
	s6 = fB
	mQ = g
	s7 = fC
	mR = L
	s8 = fD
	mS = dZ
	s9 = fF
	ta = fG
	mT = N
	mU = O
	mV = P
	mW = o
	mX = as
	mY = fj
	mZ = bn
	goto cC
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	fw = bT
	fx = bU
	fy = bV
	fz = bW
	fA = bX
	fB = bY
	fC = bZ
	fD = b0
	fE = 0
	fF = b1
	fG = b2
	goto K
bf:
	Gj = 0
	bS = sU
	bT = Y
	bU = sV
	bV = sW
	bW = sX
	bX = sY
	bY = Gj
	bZ = sZ
	b0 = s0
	b1 = s1
	b2 = Gj
	goto c
cF:
	Gi = 0
	sU = Gc
	sV = Gd
	sW = Gi
	sX = Ge
	sY = Gf
	sZ = Gg
	s0 = Gi
	s1 = Gh
	goto bf
bg:
	Gc = sP
	Gd = sQ
	Ge = sR
	Gf = sT
	Gg = 0
	Gh = sS
	goto cF
ay:
	Gb = 0
	sP = mK
	sQ = Gb
	sR = aj
	sS = aj
	sT = Gb
	goto bg
bh:
	sP = aL
	sQ = B
	sR = d5
	sS = C
	sT = 0
	goto bg
bi:
	sU = aL
	sV = B
	sW = ab
	sX = g0
	sY = 0
	sZ = ac
	s0 = ri
	s1 = C
	goto bf
bj:
	Ga = 0
	bS = aL
	bT = ec
	bU = B
	bV = ab
	bW = am
	bX = an
	bY = Ga
	bZ = ac
	b0 = Ga
	b1 = C
	b2 = rx
	goto c
cG:
	if P == 0 {
		goto ji
	}
	rV = *(*int32)(unsafe.Add(a, uint32(P)+108))
	if rV <= 0 {
		goto jj
	}
	rW = rV << 2
	if rW == 0 {
		goto jk
	}
	m.StepsLeft = b - 1
	rX = Fn1061(m, rW)
	a = m.M
	b = m.StepsLeft
	if rX == 0 {
		goto jl
	}
	m.StepsLeft = b - 1
	EU = Fn1061(m, rW)
	a = m.M
	b = m.StepsLeft
	if EU == 0 {
		bS = aL
		bT = cG
		bU = B
		bV = ab
		bW = am
		bX = an
		bY = aW
		bZ = ac
		b0 = aX
		b1 = C
		b2 = rX
		goto c
	}
	iP = EU
	iQ = rX
jm:
	iR = cG
	rY = 0
jn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ZM = *(*int32)(unsafe.Add(a, uint32(P)+104))
	ZN = *(*int32)(unsafe.Add(a, uint32(P)+108))
	if ZN-1 <= ZM {
		goto jo
	}
	bR = 0
	ZO = m.G0
	iS = ZO - 16
	m.G0 = iS
	*(*int32)(unsafe.Add(a, uint32(iS)+12)) = bR
	if d == bR {
		y = bR
		goto C
	}
	ZP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ZP {
		y = bR
		goto C
	}
	if P == 0 {
		goto jp
	}
	EV = *(*int32)(unsafe.Add(a, uint32(P)+104))
	ZQ = *(*int32)(unsafe.Add(a, uint32(P)+108))
	if EV == ZQ-1 {
		goto jq
	}
	mh = EV + 1
	*(*int32)(unsafe.Add(a, uint32(P)+104)) = mh
	rZ = *(*int32)(unsafe.Add(a, uint32(P)+88))
	EW = int32(uint32(rZ) >> 28)
	if 14 < uint32(EW) {
		y = bR
		goto C
	}
	r0 = int32(1) << (uint(EW) % 32)
	if r0&16579 == 0 {
		goto jr
	}
	m.StepsLeft = b - 1
	ZV = Fn8839(m, bR, P, d)
	a = m.M
	b = m.StepsLeft
	y = ZV
C:
	m.G0 = iS + 16
	if y == 0 {
		goto js
	}
	Z5 = *(*int32)(unsafe.Add(a, uint32(y)))
	E0 = 0
	m.StepsLeft = b - 1
	ek = Fn8857(m, y, 8414075, E0, d)
	a = m.M
	b = m.StepsLeft
	Z6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z6 <= E0 {
		goto jt
	}
	if y == 0 {
		goto bk
	}
	Fs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if Fs != 0 {
		goto ju
	}
jv:
	r8 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	Fu = 0
	if base.B2i32(r8 == Fu)|base.B2i32(r8 == 25542640) == Fu {
		goto jw
	}
jx:
	ms = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Fv = 0
	if base.B2i32(ms == 25542640)|base.B2i32(ms == Fv)|base.B2i32(ms == y+20) == Fv {
		goto jy
	}
jz:
	Fw = 0
	*(*int32)(unsafe.Add(a, uint32(y)+84)) = Fw
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = Fw
	aav = *(*int32)(unsafe.Add(a, uint32(y)+96))
	if base.B2i32(y == 25542640)|base.B2i32(aav != 19700503) != 0 {
		goto bk
	}
	aaw = *(*int32)(unsafe.Add(a, uint32(y)+100))
	if aaw != 19641227 {
		goto bk
	}
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
bk:
	aax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aax {
		g2 = iR
		goto az
	}
jo:
	aay = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+404)) = uint8(aay)
	Fx = 4738
	aaz = 6
	aaA = *(*int32)(unsafe.Add(a, uint32(d)))
	if aaA <= 0 {
		goto jA
	}
jB:
	fr = 0
cH:
	aaD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aaD {
		goto cI
	}
	se = B
	sf = C
	sg = 1
jC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sh = 0
	FA = *(*int32)(unsafe.Add(a, uint32(sf)))
	if FA <= sh {
		mu = sh
		goto cJ
	}
	aaE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+404)))
	if aaE&1 == 0 {
		mu = sh
		goto cJ
	}
	aaF = *(*int32)(unsafe.Add(a, uint32(e)+352))
	aaG = *(*int32)(unsafe.Add(a, uint32(aaF)))
	mu = aaG + FA
cJ:
	FB = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = FB
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = FB
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = mu
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = mu
	m.StepsLeft = b - 1
	Fn8594(m, e+244, fr, e+124, e+120, 3, d)
	a = m.M
	b = m.StepsLeft
	aaH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aaH {
		goto cI
	}
	FC = 4
	if sg < qQ {
		se = se + FC
		sf = sf + FC
		sg = sg + 1
		goto jC
	}
cI:
	FD = 4738
	FE = 0
	aaI = *(*int32)(unsafe.Add(a, uint32(d)))
	if aaI <= FE {
		goto jD
	}
jE:
	fs = 0
cK:
	aaL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aaL {
		goto cL
	}
	sn = ac
	so = ab
	sp = 1
jF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FH = 0
	FI = *(*int32)(unsafe.Add(a, uint32(so)))
	if FI <= FH {
		mw = FH
		goto cM
	}
	FJ = 0
	aaM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+404)))
	if aaM&1 == FJ {
		mw = FJ
		goto cM
	}
	aaN = *(*int32)(unsafe.Add(a, uint32(e)+352))
	aaO = *(*int32)(unsafe.Add(a, uint32(aaN)))
	mw = aaO + FI
cM:
	FK = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = FK
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = FK
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = mw
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = mw
	m.StepsLeft = b - 1
	Fn8594(m, e+244, fs, e+116, e+112, 3, d)
	a = m.M
	b = m.StepsLeft
	aaP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aaP {
		goto cL
	}
	FL = 4
	if sp < q4 {
		sn = sn + FL
		so = so + FL
		sp = sp + 1
		goto jF
	}
cL:
	FM = 4738
	aaQ = 7
	aaR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aaR <= 0 {
		goto jG
	}
jH:
	ft = 0
cN:
	aaU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aaU {
		goto cO
	}
	sv = an
	sw = am
	sx = 1
jI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sy = 0
	FP = *(*int32)(unsafe.Add(a, uint32(sw)))
	if FP <= sy {
		my = sy
		goto cP
	}
	aaV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+404)))
	if aaV&1 == 0 {
		my = sy
		goto cP
	}
	aaW = *(*int32)(unsafe.Add(a, uint32(e)+352))
	aaX = *(*int32)(unsafe.Add(a, uint32(aaW)))
	my = aaX + FP
cP:
	FQ = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = FQ
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = FQ
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = my
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = my
	m.StepsLeft = b - 1
	Fn8594(m, e+244, ft, e+108, e+104, 3, d)
	a = m.M
	b = m.StepsLeft
	aaY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aaY {
		goto cO
	}
	FR = 4
	if sx < rj {
		sv = sv + FR
		sw = sw + FR
		sx = sx + 1
		goto jI
	}
cO:
	FS = 4738
	FT = 0
	aaZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aaZ <= FT {
		goto jJ
	}
jK:
	fu = 0
cQ:
	aa2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aa2 {
		goto cR
	}
	sE = aW
	sF = aX
	sG = 1
jL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FW = 0
	FX = *(*int32)(unsafe.Add(a, uint32(sF)))
	if FX <= FW {
		mA = FW
		goto cS
	}
	FY = 0
	aa3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+404)))
	if aa3&1 == FY {
		mA = FY
		goto cS
	}
	aa4 = *(*int32)(unsafe.Add(a, uint32(e)+352))
	aa5 = *(*int32)(unsafe.Add(a, uint32(aa4)))
	mA = aa5 + FX
cS:
	FZ = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = FZ
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = FZ
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = mA
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = mA
	m.StepsLeft = b - 1
	Fn8594(m, e+244, fu, e+100, e+96, 3, d)
	a = m.M
	b = m.StepsLeft
	aa6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aa6 {
		goto cR
	}
	F0 = 4
	if sG < ry {
		sE = sE + F0
		sF = sF + F0
		sG = sG + 1
		goto jL
	}
cR:
	mB = 0
	F1 = 4738
	aa7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa7 <= mB {
		goto jM
	}
jN:
	fv = 0
cT:
	aba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aba {
		mE = mB
		mF = fv
		mG = ft
		mH = fr
		mI = fs
		mJ = fu
		goto bl
	}
	sM = iQ
	sN = iP
	sO = 1
jO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F4 = 0
	F5 = *(*int32)(unsafe.Add(a, uint32(sN)))
	if F5 <= F4 {
		mD = F4
		goto cU
	}
	F6 = 0
	abb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+404)))
	if abb&1 == F6 {
		mD = F6
		goto cU
	}
	abc = *(*int32)(unsafe.Add(a, uint32(e)+352))
	abd = *(*int32)(unsafe.Add(a, uint32(abc)))
	mD = abd + F5
cU:
	F7 = *(*int32)(unsafe.Add(a, uint32(sM)))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = F7
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = F7
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = mD
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = mD
	m.StepsLeft = b - 1
	Fn8594(m, e+244, fv, e+92, e+88, 3, d)
	a = m.M
	b = m.StepsLeft
	F8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if F8 <= 0 {
		goto jP
	}
jQ:
	if 0 < F8 {
		mE = mB
		mF = fv
		mG = ft
		mH = fr
		mI = fs
		mJ = fu
		goto bl
	}
	m.StepsLeft = b - 1
	en = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if en != 0 {
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	mE = 0
	mF = fv
	mG = ft
	mH = fr
	mI = fs
	mJ = fu
bl:
	m.StepsLeft = b - 1
	Fn8591(m, mF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8591(m, mJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8591(m, mG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8591(m, mI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8591(m, mH)
	a = m.M
	b = m.StepsLeft
	g2 = mE
az:
	if iP == 25542640 {
		mL = l0
		mM = g2
		mN = aj
		s2 = B
		b3 = e
		s3 = ab
		mO = d
		s4 = am
		mP = K
		s5 = an
		s6 = aW
		mQ = g
		s7 = ac
		mR = L
		s8 = aX
		mS = dZ
		s9 = C
		ta = iQ
		mT = N
		mU = O
		mV = P
		mW = o
		mX = as
		mY = fj
		mZ = bn
		goto cC
	}
	fw = g2
	fx = B
	fy = ab
	fz = am
	fA = an
	fB = aW
	fC = ac
	fD = aX
	fE = iP
	fF = C
	fG = iQ
	goto K
bm:
	ES = 0
	fw = rM
	fx = rN
	fy = rO
	fz = rP
	fA = rQ
	fB = rR
	fC = rS
	fD = rT
	fE = ES
	fF = rU
	fG = ES
	goto K
cV:
	rx = 0
	if O == rx {
		goto bj
	}
	ry = *(*int32)(unsafe.Add(a, uint32(O)+108))
	if ry <= 0 {
		goto bj
	}
	rz = ry << 2
	if rz == 0 {
		goto jS
	}
	m.StepsLeft = b - 1
	rA = Fn1061(m, rz)
	a = m.M
	b = m.StepsLeft
	if rA == 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	Ef = Fn1061(m, rz)
	a = m.M
	b = m.StepsLeft
	if Ef != 0 {
		aW = rA
		aX = Ef
		goto cW
	}
	bS = aL
	bT = ec
	bU = B
	bV = ab
	bW = am
	bX = an
	bY = rA
	bZ = ac
	b0 = 0
	b1 = C
	b2 = rx
	goto c
aA:
	Ed = 0
	rM = lU
	rN = lV
	rO = lW
	rP = lX
	rQ = lY
	rR = Ed
	rS = lZ
	rT = Ed
	rU = l3
	goto bm
cX:
	if L == 0 {
		goto bh
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(L)+108))
	if q4 <= 0 {
		goto bh
	}
	q5 = q4 << 2
	if q5 == 0 {
		goto jT
	}
	m.StepsLeft = b - 1
	q6 = Fn1061(m, q5)
	a = m.M
	b = m.StepsLeft
	if q6 == 0 {
		goto bh
	}
	m.StepsLeft = b - 1
	CV = Fn1061(m, q5)
	a = m.M
	b = m.StepsLeft
	if CV != 0 {
		ab = CV
		ac = q6
		goto cY
	}
	Gc = aL
	Gd = B
	Ge = d5
	Gf = 0
	Gg = q6
	Gh = C
	goto cF
cZ:
	lU = Y
	lV = CQ
	lW = 0
	lX = CR
	lY = CT
	lZ = aj
	l3 = CS
	goto aA
c0:
	d5 = aj
	qT = aj
jU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	WG = *(*int32)(unsafe.Add(a, uint32(K)+104))
	WH = *(*int32)(unsafe.Add(a, uint32(K)+108))
	if WH-1 <= WG {
		goto cX
	}
	bN = 0
	WI = m.G0
	iH = WI - 16
	m.G0 = iH
	*(*int32)(unsafe.Add(a, uint32(iH)+12)) = bN
	if d == bN {
		u = bN
		goto D
	}
	WJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < WJ {
		u = bN
		goto D
	}
	if K == 0 {
		goto jV
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(K)+104))
	WK = *(*int32)(unsafe.Add(a, uint32(K)+108))
	if Cd == WK-1 {
		goto jW
	}
	lk = Cd + 1
	*(*int32)(unsafe.Add(a, uint32(K)+104)) = lk
	qU = *(*int32)(unsafe.Add(a, uint32(K)+88))
	Ce = int32(uint32(qU) >> 28)
	if 14 < uint32(Ce) {
		u = bN
		goto D
	}
	qV = int32(1) << (uint(Ce) % 32)
	if qV&16579 == 0 {
		goto jX
	}
	m.StepsLeft = b - 1
	WP = Fn8839(m, bN, K, d)
	a = m.M
	b = m.StepsLeft
	u = WP
D:
	m.G0 = iH + 16
	if u == 0 {
		goto jY
	}
	WZ = *(*int32)(unsafe.Add(a, uint32(u)))
	Ci = 0
	m.StepsLeft = b - 1
	d6 = Fn8857(m, u, 8414075, Ci, d)
	a = m.M
	b = m.StepsLeft
	W0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if W0 <= Ci {
		goto jZ
	}
	if u == 0 {
		goto bn
	}
	CK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if CK != 0 {
		goto j0
	}
j1:
	q3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	CM = 0
	if base.B2i32(q3 == CM)|base.B2i32(q3 == 25542640) == CM {
		goto j2
	}
j3:
	lv = *(*int32)(unsafe.Add(a, uint32(u)+16))
	CN = 0
	if base.B2i32(lv == 25542640)|base.B2i32(lv == CN)|base.B2i32(lv == u+20) == CN {
		goto j4
	}
j5:
	CO = 0
	*(*int32)(unsafe.Add(a, uint32(u)+84)) = CO
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = CO
	Xp = *(*int32)(unsafe.Add(a, uint32(u)+96))
	if base.B2i32(u == 25542640)|base.B2i32(Xp != 19700503) != 0 {
		goto bn
	}
	Xq = *(*int32)(unsafe.Add(a, uint32(u)+100))
	if Xq != 19641227 {
		goto bn
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
bn:
	Xr = *(*int32)(unsafe.Add(a, uint32(d)))
	if Xr <= 0 {
		goto cX
	}
	CP = d5
j6:
	CQ = B
	CR = CP
	CS = C
	CT = 0
	goto cZ
ih:
	*(*int32)(unsafe.Add(a, _consts[62])) = 4743
	Vd = 1
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(Vd)
	Ve = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Ve {
		iV = l0
		iW = Y
		iX = aj
		iY = e
		g3 = d
		iZ = g
		i0 = dZ
		i1 = as
		i2 = fj
		goto ai
	}
	cy = 0
	m.StepsLeft = b - 1
	bn = Fn8848(m, cy, cy, 8535962, 2, d)
	a = m.M
	b = m.StepsLeft
	BJ = 8449554
	Vf = m.G0
	cz = Vf - 16
	m.G0 = cz
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = BJ
	if d == cy {
		o = cy
		goto Y
	}
	Vg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Vg {
		o = cy
		goto Y
	}
	if bn == 0 {
		goto j7
	}
	qH = *(*int32)(unsafe.Add(a, uint32(bn)+88))
	if base.B2i32(qH&-268435456 != 536870912)&base.B2i32(qH&-536870912 != 1073741824) == 0 {
		goto j8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 17
	o = cy
Y:
	m.G0 = cz + 16
	BN = 8517546
	d0 = 0
	Vt = m.G0
	cA = Vt - 16
	m.G0 = cA
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = BN
	if d == d0 {
		K = d0
		goto Z
	}
	Vu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Vu {
		K = d0
		goto Z
	}
	if o == 0 {
		goto j9
	}
	qI = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if base.B2i32(qI&-268435456 != 536870912)&base.B2i32(qI&-536870912 != 1073741824) == 0 {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 17
	K = d0
Z:
	m.G0 = cA + 16
	BR = 8409645
	d1 = 0
	VH = m.G0
	cB = VH - 16
	m.G0 = cB
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = BR
	if d == d1 {
		L = d1
		goto aa
	}
	VI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < VI {
		L = d1
		goto aa
	}
	if o == 0 {
		goto kb
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if base.B2i32(qJ&-268435456 != 536870912)&base.B2i32(qJ&-536870912 != 1073741824) == 0 {
		goto kc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 17
	L = d1
aa:
	m.G0 = cB + 16
	BV = 8396083
	d2 = 0
	VV = m.G0
	cC = VV - 16
	m.G0 = cC
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = BV
	if d == d2 {
		N = d2
		goto ab
	}
	VW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < VW {
		N = d2
		goto ab
	}
	if o == 0 {
		goto kd
	}
	qK = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if base.B2i32(qK&-268435456 != 536870912)&base.B2i32(qK&-536870912 != 1073741824) == 0 {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 17
	N = d2
ab:
	m.G0 = cC + 16
	BZ = 8414622
	d3 = 0
	V9 = m.G0
	cD = V9 - 16
	m.G0 = cD
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = BZ
	if d == d3 {
		O = d3
		goto ac
	}
	Wa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Wa {
		O = d3
		goto ac
	}
	if o == 0 {
		goto kf
	}
	qL = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if base.B2i32(qL&-268435456 != 536870912)&base.B2i32(qL&-536870912 != 1073741824) == 0 {
		goto kg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 17
	O = d3
ac:
	m.G0 = cD + 16
	B3 = 8475550
	d4 = 0
	Wn = m.G0
	cE = Wn - 16
	m.G0 = cE
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = B3
	if d == d4 {
		P = d4
		goto ad
	}
	Wo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Wo {
		P = d4
		goto ad
	}
	if o == 0 {
		goto kh
	}
	qM = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if base.B2i32(qM&-268435456 != 536870912)&base.B2i32(qM&-536870912 != 1073741824) == 0 {
		goto ki
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 17
	P = d4
ad:
	m.G0 = cE + 16
	WB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < WB {
		fH = l0
		fI = Y
		fJ = aj
		fK = e
		fL = d
		aM = K
		fM = g
		aN = L
		fN = dZ
		aO = N
		aP = O
		aQ = P
		aR = o
		fO = as
		fP = fj
		aS = bn
		goto ax
	}
	qN = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+404)) = uint8(qN)
	*(*uint8)(unsafe.Add(a, uint32(e)+368)) = uint8(qN)
	*(*int32)(unsafe.Add(a, uint32(e)+364)) = 8
	*(*int64)(unsafe.Add(a, uint32(e)+352)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = e + 372
	bM = e + 300
	WC = *(*int32)(unsafe.Add(a, uint32(d)))
	if qN < WC {
		goto bo
	}
	B7 = 0
	*(*uint8)(unsafe.Add(a, uint32(bM)+49)) = uint8(B7)
	*(*int64)(unsafe.Add(a, uint32(bM)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = 4746
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = 4745
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = 4744
	*(*int64)(unsafe.Add(a, uint32(bM)+40)) = 1056964608
	WD = *(*int32)(unsafe.Add(a, uint32(d)))
	if B7 < WD {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bM)+28)) = 127
	WE = 4
	*(*uint8)(unsafe.Add(a, uint32(bM)+48)) = uint8(WE)
	m.StepsLeft = b - 1
	qO = Fn1061(m, 1524)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bM))) = qO
	if qO == 0 {
		goto kj
	}
	lj = 0
kk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = qO + lj
	Ua = 2147483649
	*(*int64)(unsafe.Add(a, uint32(fk))) = Ua
	*(*int64)(unsafe.Add(a, uint32(fk+8))) = -9223372032559808512
	*(*int64)(unsafe.Add(a, uint32(fk+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(fk+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(fk+24))) = Ua
	if uint32(lj) <= 1487 {
		goto kl
	}
	*(*int32)(unsafe.Add(a, uint32(bM)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(bM)+32)) = 63
bo:
	B8 = 0
	WF = *(*int32)(unsafe.Add(a, uint32(d)))
	if B8 < WF {
		CQ = aj
		CR = aj
		CS = aj
		CT = B8
		goto cZ
	}
	m.StepsLeft = b - 1
	fl = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if fl == 0 {
		goto km
	}
	qP = 0
	*(*int32)(unsafe.Add(a, uint32(fl)+52)) = qP
	*(*int32)(unsafe.Add(a, uint32(fl)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(fl)+8)) = uint16(qP)
	*(*int32)(unsafe.Add(a, uint32(fl))) = fl + 9
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = fl
	aL = 7
	if K == qP {
		mK = aL
		goto ay
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(K)+108))
	if qQ <= 0 {
		mK = aL
		goto ay
	}
	qR = qQ << 2
	if qR == 0 {
		goto kn
	}
	m.StepsLeft = b - 1
	qS = Fn1061(m, qR)
	a = m.M
	b = m.StepsLeft
	if qS == 0 {
		mK = aL
		goto ay
	}
	m.StepsLeft = b - 1
	Ca = Fn1061(m, qR)
	a = m.M
	b = m.StepsLeft
	if Ca != 0 {
		B = qS
		C = Ca
		goto c0
	}
	Cb = 0
	sP = aL
	sQ = qS
	sR = aj
	sS = Cb
	sT = Cb
	goto bg
j7:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	o = cy
	goto Y
j8:
	BK = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	BL = cz + 8
	m.StepsLeft = b - 1
	BM = Fn8891(m, BK+20, qH, cz+4, BL)
	a = m.M
	b = m.StepsLeft
	if BM == -1 {
		goto ko
	}
	Vp = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	Vq = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	Vr = *(*int32)(unsafe.Add(a, uint32(bn+16)))
	m.StepsLeft = b - 1
	Vs = Fn8846(m, BK, BM, Vp, -1, Vq, Vr, 0, cy, d)
	a = m.M
	b = m.StepsLeft
	o = Vs
	goto Y
c1:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	o = cy
	goto Y
ko:
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = BJ
	Vh = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+92)))
	if Vh == 0 {
		goto c1
	}
	m.StepsLeft = b - 1
	Vi = Fn8856(m, bn, BL, cz+12, d)
	a = m.M
	b = m.StepsLeft
	Vj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Vj {
		goto c1
	}
	Vk = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	Vl = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	Vm = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	Vn = *(*int32)(unsafe.Add(a, uint32(bn+16)))
	m.StepsLeft = b - 1
	Vo = Fn8846(m, Vi, Vk, Vl, -1, Vm, Vn, 0, cy, d)
	a = m.M
	b = m.StepsLeft
	o = Vo
	goto Y
j9:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	K = d0
	goto Z
ka:
	BO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	BP = cA + 8
	m.StepsLeft = b - 1
	BQ = Fn8891(m, BO+20, qI, cA+4, BP)
	a = m.M
	b = m.StepsLeft
	if BQ == -1 {
		goto kp
	}
	VD = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	VE = *(*int32)(unsafe.Add(a, uint32(o+12)))
	VF = *(*int32)(unsafe.Add(a, uint32(o+16)))
	m.StepsLeft = b - 1
	VG = Fn8846(m, BO, BQ, VD, -1, VE, VF, 0, d0, d)
	a = m.M
	b = m.StepsLeft
	K = VG
	goto Z
c2:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	K = d0
	goto Z
kp:
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = BN
	Vv = int32(*(*uint8)(unsafe.Add(a, uint32(o)+92)))
	if Vv == 0 {
		goto c2
	}
	m.StepsLeft = b - 1
	Vw = Fn8856(m, o, BP, cA+12, d)
	a = m.M
	b = m.StepsLeft
	Vx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Vx {
		goto c2
	}
	Vy = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	Vz = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	VA = *(*int32)(unsafe.Add(a, uint32(o+12)))
	VB = *(*int32)(unsafe.Add(a, uint32(o+16)))
	m.StepsLeft = b - 1
	VC = Fn8846(m, Vw, Vy, Vz, -1, VA, VB, 0, d0, d)
	a = m.M
	b = m.StepsLeft
	K = VC
	goto Z
kb:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	L = d1
	goto aa
kc:
	BS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	BT = cB + 8
	m.StepsLeft = b - 1
	BU = Fn8891(m, BS+20, qJ, cB+4, BT)
	a = m.M
	b = m.StepsLeft
	if BU == -1 {
		goto kq
	}
	VR = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	VS = *(*int32)(unsafe.Add(a, uint32(o+12)))
	VT = *(*int32)(unsafe.Add(a, uint32(o+16)))
	m.StepsLeft = b - 1
	VU = Fn8846(m, BS, BU, VR, -1, VS, VT, 0, d1, d)
	a = m.M
	b = m.StepsLeft
	L = VU
	goto aa
c3:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	L = d1
	goto aa
kq:
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = BR
	VJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+92)))
	if VJ == 0 {
		goto c3
	}
	m.StepsLeft = b - 1
	VK = Fn8856(m, o, BT, cB+12, d)
	a = m.M
	b = m.StepsLeft
	VL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < VL {
		goto c3
	}
	VM = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	VN = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	VO = *(*int32)(unsafe.Add(a, uint32(o+12)))
	VP = *(*int32)(unsafe.Add(a, uint32(o+16)))
	m.StepsLeft = b - 1
	VQ = Fn8846(m, VK, VM, VN, -1, VO, VP, 0, d1, d)
	a = m.M
	b = m.StepsLeft
	L = VQ
	goto aa
kd:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	N = d2
	goto ab
ke:
	BW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	BX = cC + 8
	m.StepsLeft = b - 1
	BY = Fn8891(m, BW+20, qK, cC+4, BX)
	a = m.M
	b = m.StepsLeft
	if BY == -1 {
		goto kr
	}
	V5 = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	V6 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	V7 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	m.StepsLeft = b - 1
	V8 = Fn8846(m, BW, BY, V5, -1, V6, V7, 0, d2, d)
	a = m.M
	b = m.StepsLeft
	N = V8
	goto ab
c4:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	N = d2
	goto ab
kr:
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = BV
	VX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+92)))
	if VX == 0 {
		goto c4
	}
	m.StepsLeft = b - 1
	VY = Fn8856(m, o, BX, cC+12, d)
	a = m.M
	b = m.StepsLeft
	VZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < VZ {
		goto c4
	}
	V0 = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	V1 = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	V2 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	V3 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	m.StepsLeft = b - 1
	V4 = Fn8846(m, VY, V0, V1, -1, V2, V3, 0, d2, d)
	a = m.M
	b = m.StepsLeft
	N = V4
	goto ab
kf:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	O = d3
	goto ac
kg:
	B0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	B1 = cD + 8
	m.StepsLeft = b - 1
	B2 = Fn8891(m, B0+20, qL, cD+4, B1)
	a = m.M
	b = m.StepsLeft
	if B2 == -1 {
		goto ks
	}
	Wj = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	Wk = *(*int32)(unsafe.Add(a, uint32(o+12)))
	Wl = *(*int32)(unsafe.Add(a, uint32(o+16)))
	m.StepsLeft = b - 1
	Wm = Fn8846(m, B0, B2, Wj, -1, Wk, Wl, 0, d3, d)
	a = m.M
	b = m.StepsLeft
	O = Wm
	goto ac
c5:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	O = d3
	goto ac
ks:
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = BZ
	Wb = int32(*(*uint8)(unsafe.Add(a, uint32(o)+92)))
	if Wb == 0 {
		goto c5
	}
	m.StepsLeft = b - 1
	Wc = Fn8856(m, o, B1, cD+12, d)
	a = m.M
	b = m.StepsLeft
	Wd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Wd {
		goto c5
	}
	We = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	Wf = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	Wg = *(*int32)(unsafe.Add(a, uint32(o+12)))
	Wh = *(*int32)(unsafe.Add(a, uint32(o+16)))
	m.StepsLeft = b - 1
	Wi = Fn8846(m, Wc, We, Wf, -1, Wg, Wh, 0, d3, d)
	a = m.M
	b = m.StepsLeft
	O = Wi
	goto ac
kh:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	P = d4
	goto ad
ki:
	B4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	B5 = cE + 8
	m.StepsLeft = b - 1
	B6 = Fn8891(m, B4+20, qM, cE+4, B5)
	a = m.M
	b = m.StepsLeft
	if B6 == -1 {
		goto kt
	}
	Wx = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	Wy = *(*int32)(unsafe.Add(a, uint32(o+12)))
	Wz = *(*int32)(unsafe.Add(a, uint32(o+16)))
	m.StepsLeft = b - 1
	WA = Fn8846(m, B4, B6, Wx, -1, Wy, Wz, 0, d4, d)
	a = m.M
	b = m.StepsLeft
	P = WA
	goto ad
c6:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	P = d4
	goto ad
kt:
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = B3
	Wp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+92)))
	if Wp == 0 {
		goto c6
	}
	m.StepsLeft = b - 1
	Wq = Fn8856(m, o, B5, cE+12, d)
	a = m.M
	b = m.StepsLeft
	Wr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Wr {
		goto c6
	}
	Ws = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	Wt = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	Wu = *(*int32)(unsafe.Add(a, uint32(o+12)))
	Wv = *(*int32)(unsafe.Add(a, uint32(o+16)))
	m.StepsLeft = b - 1
	Ww = Fn8846(m, Wq, Ws, Wt, -1, Wu, Wv, 0, d4, d)
	a = m.M
	b = m.StepsLeft
	P = Ww
	goto ad
kj:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto bo
kl:
	*(*int32)(unsafe.Add(a, uint32(fk+44))) = 0
	*(*int64)(unsafe.Add(a, uint32(fk+36))) = 2147483649
	lj = lj + 48
	goto kk
km:
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = 0
	mK = 7
	goto ay
kn:
	B9 = 25542640
	B = B9
	C = B9
	goto c0
jV:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	u = bN
	goto D
jW:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8
	u = bN
	goto D
ku:
	WQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Ch = 12
	m.StepsLeft = b - 1
	WR = Fn8892(m, WQ+20, qU, lk, iH+Ch)
	a = m.M
	b = m.StepsLeft
	WS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	WT = *(*int32)(unsafe.Add(a, uint32(iH)+12))
	WU = *(*int32)(unsafe.Add(a, uint32(K)+104))
	WV = *(*int32)(unsafe.Add(a, uint32(K+Ch)))
	WW = *(*int32)(unsafe.Add(a, uint32(K+16)))
	m.StepsLeft = b - 1
	WX = Fn8846(m, WS, WR, WT, WU, WV, WW, 0, bN, d)
	a = m.M
	b = m.StepsLeft
	u = WX
	goto D
jX:
	if qV&52 != 0 {
		goto ku
	}
	if qV&768 == 0 {
		u = bN
		goto D
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(K)+4))
	m.StepsLeft = b - 1
	WL = Fn8894(m, Cf+20, qU, lk)
	a = m.M
	b = m.StepsLeft
	Cg = 0
	WM = *(*int32)(unsafe.Add(a, uint32(K+12)))
	WN = *(*int32)(unsafe.Add(a, uint32(K+16)))
	m.StepsLeft = b - 1
	WO = Fn8846(m, Cf, WL, Cg, lk, WM, WN, Cg, bN, d)
	a = m.M
	b = m.StepsLeft
	u = WO
	goto D
jY:
	bo = 0
	WY = *(*int32)(unsafe.Add(a, uint32(d)))
	if WY <= bo {
		bS = 1
		bT = Y
		bU = B
		bV = bo
		bW = d5
		bX = bo
		bY = bo
		bZ = aj
		b0 = bo
		b1 = C
		b2 = bo
		goto c
	}
	fw = Y
	fx = B
	fy = bo
	fz = d5
	fA = bo
	fB = bo
	fC = aj
	fD = bo
	fE = bo
	fF = C
	fG = bo
	goto K
jZ:
	Cj = qT << 2
	*(*int32)(unsafe.Add(a, uint32(B+Cj))) = WZ
	W1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+404)))
	if W1 == 1 {
		goto kv
	}
	m.StepsLeft = b - 1
	Ck = Fn8593(m, e+300, d6)
	a = m.M
	b = m.StepsLeft
	if Ck != 0 {
		q0 = Ck
		goto c7
	}
	fm = *(*int32)(unsafe.Add(a, uint32(e)+352))
	Cl = 0
	W2 = *(*int32)(unsafe.Add(a, uint32(fm)+52))
	m.StepsLeft = b - 1
	W3 = Fn8438(m, fm, W2+2, Cl, d)
	a = m.M
	b = m.StepsLeft
	if W3 != 0 {
		goto kw
	}
kx:
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+352))
	qW = *(*int32)(unsafe.Add(a, uint32(d7)+52))
	qX = d5
ky:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cn = qX + 2
	W8 = int32(*(*uint16)(unsafe.Add(a, uint32(d6+qX))))
	if W8 != 0 {
		qX = Cn
		goto ky
	}
	d8 = (Cn - 2) >> 1
	W9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < W9 {
		goto bp
	}
	ll = d6
	iI = d8
kz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iI < 0 {
		goto kA
	}
	if iI == 0 {
		goto c8
	}
	Xa = int32(*(*uint16)(unsafe.Add(a, uint32(ll))))
	lm = Xa
	Cp = iI - 1
kB:
	if uint32(lm&65535) <= 127 {
		goto kC
	}
kD:
	*(*int32)(unsafe.Add(a, uint32(d))) = 26
kE:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = d6
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = qW
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = d6
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = qW
	m.StepsLeft = b - 1
	Fn8594(m, e+244, e+300, e+52, e+48, 1, d)
	a = m.M
	b = m.StepsLeft
	q0 = qW
c7:
	*(*int32)(unsafe.Add(a, uint32(Cj+C))) = q0
	if u == 0 {
		goto bq
	}
	CF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if CF != 0 {
		goto kF
	}
kG:
	q1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	CH = 0
	if base.B2i32(q1 == CH)|base.B2i32(q1 == 25542640) == CH {
		goto kH
	}
kI:
	lt = *(*int32)(unsafe.Add(a, uint32(u)+16))
	CI = 0
	if base.B2i32(lt == 25542640)|base.B2i32(lt == CI)|base.B2i32(lt == u+20) == CI {
		goto kJ
	}
kK:
	CJ = 0
	*(*int32)(unsafe.Add(a, uint32(u)+84)) = CJ
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = CJ
	Xl = *(*int32)(unsafe.Add(a, uint32(u)+96))
	if base.B2i32(u == 25542640)|base.B2i32(Xl != 19700503) != 0 {
		goto bq
	}
	Xm = *(*int32)(unsafe.Add(a, uint32(u)+100))
	if Xm != 19641227 {
		goto bq
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
bq:
	q2 = 0
	Xn = *(*int32)(unsafe.Add(a, uint32(d)))
	if Xn <= q2 {
		d5 = q2
		qT = qT + 1
		goto jU
	}
	CP = q2
	goto j6
kv:
	*(*int32)(unsafe.Add(a, uint32(d))) = 30
	q0 = -1
	goto c7
kw:
	Cm = *(*int32)(unsafe.Add(a, uint32(fm)+52))
	*(*int32)(unsafe.Add(a, uint32(fm)+52)) = Cm + 1
	W4 = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*uint8)(unsafe.Add(a, uint32(Cm+W4))) = uint8(Cl)
	W5 = *(*int32)(unsafe.Add(a, uint32(fm)))
	W6 = *(*int32)(unsafe.Add(a, uint32(fm)+52))
	W7 = 0
	*(*uint8)(unsafe.Add(a, uint32(W5+W6))) = uint8(W7)
	goto kx
bp:
	goto kE
c8:
	Xc = *(*int32)(unsafe.Add(a, uint32(d7)+52))
	Cq = 0
	m.StepsLeft = b - 1
	Xd = Fn8438(m, d7, d8+Xc+1, Cq, d)
	a = m.M
	b = m.StepsLeft
	if Xd == Cq {
		goto bp
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(d7)+52))
	Cs = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 0 < d8 {
		goto kL
	}
	CC = Cs
	CD = Cr
kM:
	CE = d8 + CD
	*(*int32)(unsafe.Add(a, uint32(d7)+52)) = CE
	Xj = 0
	*(*uint8)(unsafe.Add(a, uint32(CE+CC))) = uint8(Xj)
	goto bp
kA:
	Co = int32(*(*uint16)(unsafe.Add(a, uint32(ll))))
	if Co != 0 {
		lm = Co
		Cp = iI
		goto kB
	}
	goto c8
kC:
	Xb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lm)>>3)&8188)+uint32(_consts[63])))
	if int32(uint32(Xb)>>(uint(lm)%32))&1 != 0 {
		ll = ll + 2
		iI = Cp
		goto kz
	}
	goto kD
kL:
	qY = Cs + Cr
	if d8&1 != 0 {
		goto kN
	}
	Cv = d6
	Cw = qY
	Cx = d8
kO:
	if d8 != 1 {
		goto kP
	}
kQ:
	Xh = *(*int32)(unsafe.Add(a, uint32(d7)+52))
	Xi = *(*int32)(unsafe.Add(a, uint32(d7)))
	CC = Xi
	CD = Xh
	goto kM
kN:
	ln = int32(*(*uint16)(unsafe.Add(a, uint32(d6))))
	if uint32(ln) <= 127 {
		goto kR
	}
kS:
	Ct = 0
kT:
	*(*uint8)(unsafe.Add(a, uint32(qY))) = uint8(Ct)
	Cu = 1
	Cv = d6 + 2
	Cw = qY + Cu
	Cx = d8 - Cu
	goto kO
kR:
	Xe = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ln)>>3)&8188)+uint32(_consts[63])))
	if int32(uint32(Xe)>>(uint(ln)%32))&1 != 0 {
		Ct = ln
		goto kT
	}
	goto kS
kP:
	lo = Cv
	lp = Cw
	Cy = Cx + 2
kU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lq = int32(*(*uint16)(unsafe.Add(a, uint32(lo))))
	if uint32(lq) <= 127 {
		goto kV
	}
kW:
	Cz = 0
kX:
	*(*uint8)(unsafe.Add(a, uint32(lp))) = uint8(Cz)
	lr = int32(*(*uint16)(unsafe.Add(a, uint32(lo+2))))
	if uint32(lr) <= 127 {
		goto kY
	}
kZ:
	CA = 0
k0:
	*(*uint8)(unsafe.Add(a, uint32(lp+1))) = uint8(CA)
	qZ = 2
	CB = Cy - qZ
	if qZ < CB {
		lo = lo + 4
		lp = lp + qZ
		Cy = CB
		goto kU
	}
	goto kQ
kV:
	Xf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lq)>>3)&8188)+uint32(_consts[63])))
	if int32(uint32(Xf)>>(uint(lq)%32))&1 != 0 {
		Cz = lq
		goto kX
	}
	goto kW
kY:
	Xg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lr)>>3)&8188)+uint32(_consts[63])))
	if int32(uint32(Xg)>>(uint(lr)%32))&1 != 0 {
		CA = lr
		goto k0
	}
	goto kZ
kF:
	ls = CF
k1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Xk = *(*int32)(unsafe.Add(a, uint32(ls)+64))
	*(*int32)(unsafe.Add(a, uint32(ls)+64)) = Xk - 1
	CG = *(*int32)(unsafe.Add(a, uint32(ls)+8))
	if CG != 0 {
		ls = CG
		goto k1
	}
	goto kG
kH:
	m.StepsLeft = b - 1
	Fn1062(m, q1)
	a = m.M
	b = m.StepsLeft
	goto kI
kJ:
	m.StepsLeft = b - 1
	Fn1062(m, lt)
	a = m.M
	b = m.StepsLeft
	goto kK
j0:
	lu = CK
k2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Xo = *(*int32)(unsafe.Add(a, uint32(lu)+64))
	*(*int32)(unsafe.Add(a, uint32(lu)+64)) = Xo - 1
	CL = *(*int32)(unsafe.Add(a, uint32(lu)+8))
	if CL != 0 {
		lu = CL
		goto k2
	}
	goto j1
j2:
	m.StepsLeft = b - 1
	Fn1062(m, q3)
	a = m.M
	b = m.StepsLeft
	goto j3
j4:
	m.StepsLeft = b - 1
	Fn1062(m, lv)
	a = m.M
	b = m.StepsLeft
	goto j5
cY:
	g0 = d5
	q7 = 0
k3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Xs = *(*int32)(unsafe.Add(a, uint32(L)+104))
	Xt = *(*int32)(unsafe.Add(a, uint32(L)+108))
	if Xt-1 <= Xs {
		goto c9
	}
	bO = 0
	Xu = m.G0
	iJ = Xu - 16
	m.G0 = iJ
	*(*int32)(unsafe.Add(a, uint32(iJ)+12)) = bO
	if d == bO {
		v = bO
		goto E
	}
	Xv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Xv {
		v = bO
		goto E
	}
	if L == 0 {
		goto k4
	}
	CW = *(*int32)(unsafe.Add(a, uint32(L)+104))
	Xw = *(*int32)(unsafe.Add(a, uint32(L)+108))
	if CW == Xw-1 {
		goto k5
	}
	lw = CW + 1
	*(*int32)(unsafe.Add(a, uint32(L)+104)) = lw
	q8 = *(*int32)(unsafe.Add(a, uint32(L)+88))
	CX = int32(uint32(q8) >> 28)
	if 14 < uint32(CX) {
		v = bO
		goto E
	}
	q9 = int32(1) << (uint(CX) % 32)
	if q9&16579 == 0 {
		goto k6
	}
	m.StepsLeft = b - 1
	XB = Fn8839(m, bO, L, d)
	a = m.M
	b = m.StepsLeft
	v = XB
E:
	m.G0 = iJ + 16
	if v == 0 {
		goto k7
	}
	XL = *(*int32)(unsafe.Add(a, uint32(v)))
	C1 = 0
	m.StepsLeft = b - 1
	d9 = Fn8857(m, v, 8414075, C1, d)
	a = m.M
	b = m.StepsLeft
	XM = *(*int32)(unsafe.Add(a, uint32(d)))
	if XM <= C1 {
		goto k8
	}
	if v == 0 {
		goto br
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if Dt != 0 {
		goto k9
	}
la:
	rh = *(*int32)(unsafe.Add(a, uint32(v)+8))
	Dv = 0
	if base.B2i32(rh == Dv)|base.B2i32(rh == 25542640) == Dv {
		goto lb
	}
lc:
	lH = *(*int32)(unsafe.Add(a, uint32(v)+16))
	Dw = 0
	if base.B2i32(lH == 25542640)|base.B2i32(lH == Dw)|base.B2i32(lH == v+20) == Dw {
		goto ld
	}
le:
	Dx = 0
	*(*int32)(unsafe.Add(a, uint32(v)+84)) = Dx
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Dx
	Yb = *(*int32)(unsafe.Add(a, uint32(v)+96))
	if base.B2i32(v == 25542640)|base.B2i32(Yb != 19700503) != 0 {
		goto br
	}
	Yc = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if Yc != 19641227 {
		goto br
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
br:
	Yd = *(*int32)(unsafe.Add(a, uint32(d)))
	if Yd <= 0 {
		goto c9
	}
	Dy = g0
lf:
	lU = Y
	lV = B
	lW = ab
	lX = Dy
	lY = 0
	lZ = ac
	l3 = C
	goto aA
jT:
	CU = 25542640
	ab = CU
	ac = CU
	goto cY
c9:
	ri = 0
	if N == ri {
		goto bi
	}
	rj = *(*int32)(unsafe.Add(a, uint32(N)+108))
	if rj <= 0 {
		goto bi
	}
	rk = rj << 2
	if rk == 0 {
		goto lg
	}
	m.StepsLeft = b - 1
	rl = Fn1061(m, rk)
	a = m.M
	b = m.StepsLeft
	if rl == 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	DA = Fn1061(m, rk)
	a = m.M
	b = m.StepsLeft
	if DA != 0 {
		am = DA
		an = rl
		goto da
	}
	sU = aL
	sV = B
	sW = ab
	sX = 0
	sY = rl
	sZ = ac
	s0 = ri
	s1 = C
	goto bf
k4:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	v = bO
	goto E
k5:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8
	v = bO
	goto E
lh:
	XC = *(*int32)(unsafe.Add(a, uint32(L)+4))
	C0 = 12
	m.StepsLeft = b - 1
	XD = Fn8892(m, XC+20, q8, lw, iJ+C0)
	a = m.M
	b = m.StepsLeft
	XE = *(*int32)(unsafe.Add(a, uint32(L)+4))
	XF = *(*int32)(unsafe.Add(a, uint32(iJ)+12))
	XG = *(*int32)(unsafe.Add(a, uint32(L)+104))
	XH = *(*int32)(unsafe.Add(a, uint32(L+C0)))
	XI = *(*int32)(unsafe.Add(a, uint32(L+16)))
	m.StepsLeft = b - 1
	XJ = Fn8846(m, XE, XD, XF, XG, XH, XI, 0, bO, d)
	a = m.M
	b = m.StepsLeft
	v = XJ
	goto E
k6:
	if q9&52 != 0 {
		goto lh
	}
	if q9&768 == 0 {
		v = bO
		goto E
	}
	CY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.StepsLeft = b - 1
	Xx = Fn8894(m, CY+20, q8, lw)
	a = m.M
	b = m.StepsLeft
	CZ = 0
	Xy = *(*int32)(unsafe.Add(a, uint32(L+12)))
	Xz = *(*int32)(unsafe.Add(a, uint32(L+16)))
	m.StepsLeft = b - 1
	XA = Fn8846(m, CY, Xx, CZ, lw, Xy, Xz, CZ, bO, d)
	a = m.M
	b = m.StepsLeft
	v = XA
	goto E
k7:
	cF = 0
	XK = *(*int32)(unsafe.Add(a, uint32(d)))
	if XK <= cF {
		bS = 1
		bT = Y
		bU = B
		bV = ab
		bW = g0
		bX = cF
		bY = cF
		bZ = ac
		b0 = cF
		b1 = C
		b2 = cF
		goto c
	}
	fw = Y
	fx = B
	fy = ab
	fz = g0
	fA = cF
	fB = cF
	fC = ac
	fD = cF
	fE = cF
	fF = C
	fG = cF
	goto K
k8:
	C2 = q7 << 2
	*(*int32)(unsafe.Add(a, uint32(ac+C2))) = XL
	XN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+404)))
	if XN == 1 {
		goto li
	}
	m.StepsLeft = b - 1
	C3 = Fn8593(m, e+300, d9)
	a = m.M
	b = m.StepsLeft
	if C3 != 0 {
		re = C3
		goto db
	}
	fn = *(*int32)(unsafe.Add(a, uint32(e)+352))
	C4 = 0
	XO = *(*int32)(unsafe.Add(a, uint32(fn)+52))
	m.StepsLeft = b - 1
	XP = Fn8438(m, fn, XO+2, C4, d)
	a = m.M
	b = m.StepsLeft
	if XP != 0 {
		goto lj
	}
lk:
	ea = *(*int32)(unsafe.Add(a, uint32(e)+352))
	ra = *(*int32)(unsafe.Add(a, uint32(ea)+52))
	rb = g0
ll:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C6 = rb + 2
	XU = int32(*(*uint16)(unsafe.Add(a, uint32(d9+rb))))
	if XU != 0 {
		rb = C6
		goto ll
	}
	eb = (C6 - 2) >> 1
	XV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < XV {
		goto bs
	}
	lx = d9
	iK = eb
lm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iK < 0 {
		goto ln
	}
	if iK == 0 {
		goto dc
	}
	XW = int32(*(*uint16)(unsafe.Add(a, uint32(lx))))
	ly = XW
	C8 = iK - 1
lo:
	if uint32(ly&65535) <= 127 {
		goto lp
	}
lq:
	*(*int32)(unsafe.Add(a, uint32(d))) = 26
lr:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = d9
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ra
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = d9
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = ra
	m.StepsLeft = b - 1
	Fn8594(m, e+244, e+300, e+60, e+56, 1, d)
	a = m.M
	b = m.StepsLeft
	re = ra
db:
	*(*int32)(unsafe.Add(a, uint32(ab+C2))) = re
	if v == 0 {
		goto bt
	}
	Do = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if Do != 0 {
		goto ls
	}
lt:
	rf = *(*int32)(unsafe.Add(a, uint32(v)+8))
	Dq = 0
	if base.B2i32(rf == Dq)|base.B2i32(rf == 25542640) == Dq {
		goto lu
	}
lv:
	lF = *(*int32)(unsafe.Add(a, uint32(v)+16))
	Dr = 0
	if base.B2i32(lF == 25542640)|base.B2i32(lF == Dr)|base.B2i32(lF == v+20) == Dr {
		goto lw
	}
lx:
	Ds = 0
	*(*int32)(unsafe.Add(a, uint32(v)+84)) = Ds
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Ds
	X7 = *(*int32)(unsafe.Add(a, uint32(v)+96))
	if base.B2i32(v == 25542640)|base.B2i32(X7 != 19700503) != 0 {
		goto bt
	}
	X8 = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if X8 != 19641227 {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
bt:
	rg = 0
	X9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if X9 <= rg {
		g0 = rg
		q7 = q7 + 1
		goto k3
	}
	Dy = rg
	goto lf
li:
	*(*int32)(unsafe.Add(a, uint32(d))) = 30
	re = -1
	goto db
lj:
	C5 = *(*int32)(unsafe.Add(a, uint32(fn)+52))
	*(*int32)(unsafe.Add(a, uint32(fn)+52)) = C5 + 1
	XQ = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*uint8)(unsafe.Add(a, uint32(C5+XQ))) = uint8(C4)
	XR = *(*int32)(unsafe.Add(a, uint32(fn)))
	XS = *(*int32)(unsafe.Add(a, uint32(fn)+52))
	XT = 0
	*(*uint8)(unsafe.Add(a, uint32(XR+XS))) = uint8(XT)
	goto lk
bs:
	goto lr
dc:
	XY = *(*int32)(unsafe.Add(a, uint32(ea)+52))
	C9 = 0
	m.StepsLeft = b - 1
	XZ = Fn8438(m, ea, eb+XY+1, C9, d)
	a = m.M
	b = m.StepsLeft
	if XZ == C9 {
		goto bs
	}
	Da = *(*int32)(unsafe.Add(a, uint32(ea)+52))
	Db = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 0 < eb {
		goto ly
	}
	Dl = Db
	Dm = Da
lz:
	Dn = eb + Dm
	*(*int32)(unsafe.Add(a, uint32(ea)+52)) = Dn
	X5 = 0
	*(*uint8)(unsafe.Add(a, uint32(Dn+Dl))) = uint8(X5)
	goto bs
ln:
	C7 = int32(*(*uint16)(unsafe.Add(a, uint32(lx))))
	if C7 != 0 {
		ly = C7
		C8 = iK
		goto lo
	}
	goto dc
lp:
	XX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ly)>>3)&8188)+uint32(_consts[63])))
	if int32(uint32(XX)>>(uint(ly)%32))&1 != 0 {
		lx = lx + 2
		iK = C8
		goto lm
	}
	goto lq
ly:
	rc = Db + Da
	if eb&1 != 0 {
		goto lA
	}
	De = d9
	Df = rc
	Dg = eb
lB:
	if eb != 1 {
		goto lC
	}
lD:
	X3 = *(*int32)(unsafe.Add(a, uint32(ea)+52))
	X4 = *(*int32)(unsafe.Add(a, uint32(ea)))
	Dl = X4
	Dm = X3
	goto lz
lA:
	lz = int32(*(*uint16)(unsafe.Add(a, uint32(d9))))
	if uint32(lz) <= 127 {
		goto lE
	}
lF:
	Dc = 0
lG:
	*(*uint8)(unsafe.Add(a, uint32(rc))) = uint8(Dc)
	Dd = 1
	De = d9 + 2
	Df = rc + Dd
	Dg = eb - Dd
	goto lB
lE:
	X0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lz)>>3)&8188)+uint32(_consts[63])))
	if int32(uint32(X0)>>(uint(lz)%32))&1 != 0 {
		Dc = lz
		goto lG
	}
	goto lF
lC:
	lA = De
	lB = Df
	Dh = Dg + 2
lH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lC = int32(*(*uint16)(unsafe.Add(a, uint32(lA))))
	if uint32(lC) <= 127 {
		goto lI
	}
lJ:
	Di = 0
lK:
	*(*uint8)(unsafe.Add(a, uint32(lB))) = uint8(Di)
	lD = int32(*(*uint16)(unsafe.Add(a, uint32(lA+2))))
	if uint32(lD) <= 127 {
		goto lL
	}
lM:
	Dj = 0
lN:
	*(*uint8)(unsafe.Add(a, uint32(lB+1))) = uint8(Dj)
	rd = 2
	Dk = Dh - rd
	if rd < Dk {
		lA = lA + 4
		lB = lB + rd
		Dh = Dk
		goto lH
	}
	goto lD
lI:
	X1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lC)>>3)&8188)+uint32(_consts[63])))
	if int32(uint32(X1)>>(uint(lC)%32))&1 != 0 {
		Di = lC
		goto lK
	}
	goto lJ
lL:
	X2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lD)>>3)&8188)+uint32(_consts[63])))
	if int32(uint32(X2)>>(uint(lD)%32))&1 != 0 {
		Dj = lD
		goto lN
	}
	goto lM
ls:
	lE = Do
lO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X6 = *(*int32)(unsafe.Add(a, uint32(lE)+64))
	*(*int32)(unsafe.Add(a, uint32(lE)+64)) = X6 - 1
	Dp = *(*int32)(unsafe.Add(a, uint32(lE)+8))
	if Dp != 0 {
		lE = Dp
		goto lO
	}
	goto lt
lu:
	m.StepsLeft = b - 1
	Fn1062(m, rf)
	a = m.M
	b = m.StepsLeft
	goto lv
lw:
	m.StepsLeft = b - 1
	Fn1062(m, lF)
	a = m.M
	b = m.StepsLeft
	goto lx
k9:
	lG = Dt
lP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ya = *(*int32)(unsafe.Add(a, uint32(lG)+64))
	*(*int32)(unsafe.Add(a, uint32(lG)+64)) = Ya - 1
	Du = *(*int32)(unsafe.Add(a, uint32(lG)+8))
	if Du != 0 {
		lG = Du
		goto lP
	}
	goto la
lb:
	m.StepsLeft = b - 1
	Fn1062(m, rh)
	a = m.M
	b = m.StepsLeft
	goto lc
ld:
	m.StepsLeft = b - 1
	Fn1062(m, lH)
	a = m.M
	b = m.StepsLeft
	goto le
da:
	ec = Y
	rm = 0
lQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ye = *(*int32)(unsafe.Add(a, uint32(N)+104))
	Yf = *(*int32)(unsafe.Add(a, uint32(N)+108))
	if Yf-1 <= Ye {
		goto cV
	}
	bP = 0
	Yg = m.G0
	iL = Yg - 16
	m.G0 = iL
	*(*int32)(unsafe.Add(a, uint32(iL)+12)) = bP
	if d == bP {
		w = bP
		goto F
	}
	Yh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Yh {
		w = bP
		goto F
	}
	if N == 0 {
		goto lR
	}
	DB = *(*int32)(unsafe.Add(a, uint32(N)+104))
	Yi = *(*int32)(unsafe.Add(a, uint32(N)+108))
	if DB == Yi-1 {
		goto lS
	}
	lI = DB + 1
	*(*int32)(unsafe.Add(a, uint32(N)+104)) = lI
	rn = *(*int32)(unsafe.Add(a, uint32(N)+88))
	DC = int32(uint32(rn) >> 28)
	if 14 < uint32(DC) {
		w = bP
		goto F
	}
	ro = int32(1) << (uint(DC) % 32)
	if ro&16579 == 0 {
		goto lT
	}
	m.StepsLeft = b - 1
	Yn = Fn8839(m, bP, N, d)
	a = m.M
	b = m.StepsLeft
	w = Yn
F:
	m.G0 = iL + 16
	if w == 0 {
		goto lU
	}
	Yx = *(*int32)(unsafe.Add(a, uint32(w)))
	DG = 0
	m.StepsLeft = b - 1
	ee = Fn8857(m, w, 8414075, DG, d)
	a = m.M
	b = m.StepsLeft
	Yy = *(*int32)(unsafe.Add(a, uint32(d)))
	if Yy <= DG {
		goto lV
	}
	if w == 0 {
		goto bu
	}
	D8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if D8 != 0 {
		goto lW
	}
lX:
	rw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	Ea = 0
	if base.B2i32(rw == Ea)|base.B2i32(rw == 25542640) == Ea {
		goto lY
	}
lZ:
	lT = *(*int32)(unsafe.Add(a, uint32(w)+16))
	Eb = 0
	if base.B2i32(lT == 25542640)|base.B2i32(lT == Eb)|base.B2i32(lT == w+20) == Eb {
		goto l0
	}
l1:
	Ec = 0
	*(*int32)(unsafe.Add(a, uint32(w)+84)) = Ec
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = Ec
	YX = *(*int32)(unsafe.Add(a, uint32(w)+96))
	if base.B2i32(w == 25542640)|base.B2i32(YX != 19700503) != 0 {
		goto bu
	}
	YY = *(*int32)(unsafe.Add(a, uint32(w)+100))
	if YY != 19641227 {
		goto bu
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
bu:
	YZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if YZ <= 0 {
		goto cV
	}
	lU = ec
	lV = B
	lW = ab
	lX = am
	lY = an
	lZ = ac
	l3 = C
	goto aA
lg:
	Dz = 25542640
	am = Dz
	an = Dz
	goto da
lR:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	w = bP
	goto F
lS:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8
	w = bP
	goto F
l2:
	Yo = *(*int32)(unsafe.Add(a, uint32(N)+4))
	DF = 12
	m.StepsLeft = b - 1
	Yp = Fn8892(m, Yo+20, rn, lI, iL+DF)
	a = m.M
	b = m.StepsLeft
	Yq = *(*int32)(unsafe.Add(a, uint32(N)+4))
	Yr = *(*int32)(unsafe.Add(a, uint32(iL)+12))
	Ys = *(*int32)(unsafe.Add(a, uint32(N)+104))
	Yt = *(*int32)(unsafe.Add(a, uint32(N+DF)))
	Yu = *(*int32)(unsafe.Add(a, uint32(N+16)))
	m.StepsLeft = b - 1
	Yv = Fn8846(m, Yq, Yp, Yr, Ys, Yt, Yu, 0, bP, d)
	a = m.M
	b = m.StepsLeft
	w = Yv
	goto F
lT:
	if ro&52 != 0 {
		goto l2
	}
	if ro&768 == 0 {
		w = bP
		goto F
	}
	DD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.StepsLeft = b - 1
	Yj = Fn8894(m, DD+20, rn, lI)
	a = m.M
	b = m.StepsLeft
	DE = 0
	Yk = *(*int32)(unsafe.Add(a, uint32(N+12)))
	Yl = *(*int32)(unsafe.Add(a, uint32(N+16)))
	m.StepsLeft = b - 1
	Ym = Fn8846(m, DD, Yj, DE, lI, Yk, Yl, DE, bP, d)
	a = m.M
	b = m.StepsLeft
	w = Ym
	goto F
lU:
	ed = 0
	Yw = *(*int32)(unsafe.Add(a, uint32(d)))
	if Yw <= ed {
		bS = 1
		bT = ec
		bU = B
		bV = ab
		bW = am
		bX = an
		bY = ed
		bZ = ac
		b0 = ed
		b1 = C
		b2 = ed
		goto c
	}
	fw = ec
	fx = B
	fy = ab
	fz = am
	fA = an
	fB = ed
	fC = ac
	fD = ed
	fE = ed
	fF = C
	fG = ed
	goto K
lV:
	DH = rm << 2
	*(*int32)(unsafe.Add(a, uint32(an+DH))) = Yx
	Yz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+404)))
	if Yz == 1 {
		goto l3
	}
	m.StepsLeft = b - 1
	DI = Fn8593(m, e+300, ee)
	a = m.M
	b = m.StepsLeft
	if DI != 0 {
		rt = DI
		goto dd
	}
	fo = *(*int32)(unsafe.Add(a, uint32(e)+352))
	DJ = 0
	YA = *(*int32)(unsafe.Add(a, uint32(fo)+52))
	m.StepsLeft = b - 1
	YB = Fn8438(m, fo, YA+2, DJ, d)
	a = m.M
	b = m.StepsLeft
	if YB != 0 {
		goto l4
	}
l5:
	ef = *(*int32)(unsafe.Add(a, uint32(e)+352))
	rp = *(*int32)(unsafe.Add(a, uint32(ef)+52))
	rq = ec
l6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DL = rq + 2
	YG = int32(*(*uint16)(unsafe.Add(a, uint32(ee+rq))))
	if YG != 0 {
		rq = DL
		goto l6
	}
	eg = (DL - 2) >> 1
	YH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < YH {
		goto bv
	}
	lJ = ee
	iM = eg
l7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iM < 0 {
		goto l8
	}
	if iM == 0 {
		goto de
	}
	YI = int32(*(*uint16)(unsafe.Add(a, uint32(lJ))))
	lK = YI
	DN = iM - 1
l9:
	if uint32(lK&65535) <= 127 {
		goto ma
	}
mb:
	*(*int32)(unsafe.Add(a, uint32(d))) = 26
mc:
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = ee
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = rp
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = ee
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = rp
	m.StepsLeft = b - 1
	Fn8594(m, e+244, e+300, e+68, e - -64, 1, d)
	a = m.M
	b = m.StepsLeft
	rt = rp
dd:
	*(*int32)(unsafe.Add(a, uint32(am+DH))) = rt
	if w == 0 {
		goto bw
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if D3 != 0 {
		goto md
	}
me:
	ru = *(*int32)(unsafe.Add(a, uint32(w)+8))
	D5 = 0
	if base.B2i32(ru == D5)|base.B2i32(ru == 25542640) == D5 {
		goto mf
	}
mg:
	lR = *(*int32)(unsafe.Add(a, uint32(w)+16))
	D6 = 0
	if base.B2i32(lR == 25542640)|base.B2i32(lR == D6)|base.B2i32(lR == w+20) == D6 {
		goto mh
	}
mi:
	D7 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+84)) = D7
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = D7
	YT = *(*int32)(unsafe.Add(a, uint32(w)+96))
	if base.B2i32(w == 25542640)|base.B2i32(YT != 19700503) != 0 {
		goto bw
	}
	YU = *(*int32)(unsafe.Add(a, uint32(w)+100))
	if YU != 19641227 {
		goto bw
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
bw:
	rv = 0
	YV = *(*int32)(unsafe.Add(a, uint32(d)))
	if YV <= rv {
		ec = rv
		rm = rm + 1
		goto lQ
	}
	lU = rv
	lV = B
	lW = ab
	lX = am
	lY = an
	lZ = ac
	l3 = C
	goto aA
l3:
	*(*int32)(unsafe.Add(a, uint32(d))) = 30
	rt = -1
	goto dd
l4:
	DK = *(*int32)(unsafe.Add(a, uint32(fo)+52))
	*(*int32)(unsafe.Add(a, uint32(fo)+52)) = DK + 1
	YC = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*uint8)(unsafe.Add(a, uint32(DK+YC))) = uint8(DJ)
	YD = *(*int32)(unsafe.Add(a, uint32(fo)))
	YE = *(*int32)(unsafe.Add(a, uint32(fo)+52))
	YF = 0
	*(*uint8)(unsafe.Add(a, uint32(YD+YE))) = uint8(YF)
	goto l5
bv:
	goto mc
de:
	YK = *(*int32)(unsafe.Add(a, uint32(ef)+52))
	DO = 0
	m.StepsLeft = b - 1
	YL = Fn8438(m, ef, eg+YK+1, DO, d)
	a = m.M
	b = m.StepsLeft
	if YL == DO {
		goto bv
	}
	DP = *(*int32)(unsafe.Add(a, uint32(ef)+52))
	DQ = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 0 < eg {
		goto mj
	}
	D0 = DQ
	D1 = DP
mk:
	D2 = eg + D1
	*(*int32)(unsafe.Add(a, uint32(ef)+52)) = D2
	YR = 0
	*(*uint8)(unsafe.Add(a, uint32(D2+D0))) = uint8(YR)
	goto bv
l8:
	DM = int32(*(*uint16)(unsafe.Add(a, uint32(lJ))))
	if DM != 0 {
		lK = DM
		DN = iM
		goto l9
	}
	goto de
ma:
	YJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lK)>>3)&8188)+uint32(_consts[63])))
	if int32(uint32(YJ)>>(uint(lK)%32))&1 != 0 {
		lJ = lJ + 2
		iM = DN
		goto l7
	}
	goto mb
mj:
	rr = DQ + DP
	if eg&1 != 0 {
		goto ml
	}
	DT = ee
	DU = rr
	DV = eg
mm:
	if eg != 1 {
		goto mn
	}
mo:
	YP = *(*int32)(unsafe.Add(a, uint32(ef)+52))
	YQ = *(*int32)(unsafe.Add(a, uint32(ef)))
	D0 = YQ
	D1 = YP
	goto mk
ml:
	lL = int32(*(*uint16)(unsafe.Add(a, uint32(ee))))
	if uint32(lL) <= 127 {
		goto mp
	}
mq:
	DR = 0
mr:
	*(*uint8)(unsafe.Add(a, uint32(rr))) = uint8(DR)
	DS = 1
	DT = ee + 2
	DU = rr + DS
	DV = eg - DS
	goto mm
mp:
	YM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lL)>>3)&8188)+uint32(_consts[63])))
	if int32(uint32(YM)>>(uint(lL)%32))&1 != 0 {
		DR = lL
		goto mr
	}
	goto mq
mn:
	lM = DT
	lN = DU
	DW = DV + 2
ms:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lO = int32(*(*uint16)(unsafe.Add(a, uint32(lM))))
	if uint32(lO) <= 127 {
		goto mt
	}
mu:
	DX = 0
mv:
	*(*uint8)(unsafe.Add(a, uint32(lN))) = uint8(DX)
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(lM+2))))
	if uint32(lP) <= 127 {
		goto mw
	}
mx:
	DY = 0
my:
	*(*uint8)(unsafe.Add(a, uint32(lN+1))) = uint8(DY)
	rs = 2
	DZ = DW - rs
	if rs < DZ {
		lM = lM + 4
		lN = lN + rs
		DW = DZ
		goto ms
	}
	goto mo
mt:
	YN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lO)>>3)&8188)+uint32(_consts[63])))
	if int32(uint32(YN)>>(uint(lO)%32))&1 != 0 {
		DX = lO
		goto mv
	}
	goto mu
mw:
	YO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lP)>>3)&8188)+uint32(_consts[63])))
	if int32(uint32(YO)>>(uint(lP)%32))&1 != 0 {
		DY = lP
		goto my
	}
	goto mx
md:
	lQ = D3
mz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	YS = *(*int32)(unsafe.Add(a, uint32(lQ)+64))
	*(*int32)(unsafe.Add(a, uint32(lQ)+64)) = YS - 1
	D4 = *(*int32)(unsafe.Add(a, uint32(lQ)+8))
	if D4 != 0 {
		lQ = D4
		goto mz
	}
	goto me
mf:
	m.StepsLeft = b - 1
	Fn1062(m, ru)
	a = m.M
	b = m.StepsLeft
	goto mg
mh:
	m.StepsLeft = b - 1
	Fn1062(m, lR)
	a = m.M
	b = m.StepsLeft
	goto mi
lW:
	lS = D8
mA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	YW = *(*int32)(unsafe.Add(a, uint32(lS)+64))
	*(*int32)(unsafe.Add(a, uint32(lS)+64)) = YW - 1
	D9 = *(*int32)(unsafe.Add(a, uint32(lS)+8))
	if D9 != 0 {
		lS = D9
		goto mA
	}
	goto lX
lY:
	m.StepsLeft = b - 1
	Fn1062(m, rw)
	a = m.M
	b = m.StepsLeft
	goto lZ
l0:
	m.StepsLeft = b - 1
	Fn1062(m, lT)
	a = m.M
	b = m.StepsLeft
	goto l1
cW:
	cG = ec
	rB = Y
mB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y0 = *(*int32)(unsafe.Add(a, uint32(O)+104))
	Y1 = *(*int32)(unsafe.Add(a, uint32(O)+108))
	if Y1-1 <= Y0 {
		goto cG
	}
	bQ = 0
	Y2 = m.G0
	iN = Y2 - 16
	m.G0 = iN
	*(*int32)(unsafe.Add(a, uint32(iN)+12)) = bQ
	if d == bQ {
		x = bQ
		goto G
	}
	Y3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Y3 {
		x = bQ
		goto G
	}
	if O == 0 {
		goto mC
	}
	Eg = *(*int32)(unsafe.Add(a, uint32(O)+104))
	Y4 = *(*int32)(unsafe.Add(a, uint32(O)+108))
	if Eg == Y4-1 {
		goto mD
	}
	l4 = Eg + 1
	*(*int32)(unsafe.Add(a, uint32(O)+104)) = l4
	rC = *(*int32)(unsafe.Add(a, uint32(O)+88))
	Eh = int32(uint32(rC) >> 28)
	if 14 < uint32(Eh) {
		x = bQ
		goto G
	}
	rD = int32(1) << (uint(Eh) % 32)
	if rD&16579 == 0 {
		goto mE
	}
	m.StepsLeft = b - 1
	Y9 = Fn8839(m, bQ, O, d)
	a = m.M
	b = m.StepsLeft
	x = Y9
G:
	m.G0 = iN + 16
	if x == 0 {
		goto mF
	}
	Zj = *(*int32)(unsafe.Add(a, uint32(x)))
	El = 0
	m.StepsLeft = b - 1
	eh = Fn8857(m, x, 8414075, El, d)
	a = m.M
	b = m.StepsLeft
	Zk = *(*int32)(unsafe.Add(a, uint32(d)))
	if Zk <= El {
		goto mG
	}
	if x == 0 {
		goto bx
	}
	EN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if EN != 0 {
		goto mH
	}
mI:
	rL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	EP = 0
	if base.B2i32(rL == EP)|base.B2i32(rL == 25542640) == EP {
		goto mJ
	}
mK:
	mg = *(*int32)(unsafe.Add(a, uint32(x)+16))
	EQ = 0
	if base.B2i32(mg == 25542640)|base.B2i32(mg == EQ)|base.B2i32(mg == x+20) == EQ {
		goto mL
	}
mM:
	ER = 0
	*(*int32)(unsafe.Add(a, uint32(x)+84)) = ER
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ER
	ZJ = *(*int32)(unsafe.Add(a, uint32(x)+96))
	if base.B2i32(x == 25542640)|base.B2i32(ZJ != 19700503) != 0 {
		goto bx
	}
	ZK = *(*int32)(unsafe.Add(a, uint32(x)+100))
	if ZK != 19641227 {
		goto bx
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
bx:
	ZL = *(*int32)(unsafe.Add(a, uint32(d)))
	if ZL <= 0 {
		goto cG
	}
	rM = cG
	rN = B
	rO = ab
	rP = am
	rQ = an
	rR = aW
	rS = ac
	rT = aX
	rU = C
	goto bm
jS:
	Ee = 25542640
	aW = Ee
	aX = Ee
	goto cW
mC:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	x = bQ
	goto G
mD:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8
	x = bQ
	goto G
mN:
	Za = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Ek = 12
	m.StepsLeft = b - 1
	Zb = Fn8892(m, Za+20, rC, l4, iN+Ek)
	a = m.M
	b = m.StepsLeft
	Zc = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Zd = *(*int32)(unsafe.Add(a, uint32(iN)+12))
	Ze = *(*int32)(unsafe.Add(a, uint32(O)+104))
	Zf = *(*int32)(unsafe.Add(a, uint32(O+Ek)))
	Zg = *(*int32)(unsafe.Add(a, uint32(O+16)))
	m.StepsLeft = b - 1
	Zh = Fn8846(m, Zc, Zb, Zd, Ze, Zf, Zg, 0, bQ, d)
	a = m.M
	b = m.StepsLeft
	x = Zh
	goto G
mE:
	if rD&52 != 0 {
		goto mN
	}
	if rD&768 == 0 {
		x = bQ
		goto G
	}
	Ei = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = b - 1
	Y5 = Fn8894(m, Ei+20, rC, l4)
	a = m.M
	b = m.StepsLeft
	Ej = 0
	Y6 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	Y7 = *(*int32)(unsafe.Add(a, uint32(O+16)))
	m.StepsLeft = b - 1
	Y8 = Fn8846(m, Ei, Y5, Ej, l4, Y6, Y7, Ej, bQ, d)
	a = m.M
	b = m.StepsLeft
	x = Y8
	goto G
mF:
	l5 = 0
	Zi = *(*int32)(unsafe.Add(a, uint32(d)))
	if l5 < Zi {
		fw = cG
		fx = B
		fy = ab
		fz = am
		fA = an
		fB = aW
		fC = ac
		fD = aX
		fE = l5
		fF = C
		fG = l5
		goto K
	}
	bS = 1
	bT = cG
	bU = B
	bV = ab
	bW = am
	bX = an
	bY = aW
	bZ = ac
	b0 = aX
	b1 = C
	b2 = l5
	goto c
mG:
	Em = rB << 2
	*(*int32)(unsafe.Add(a, uint32(aW+Em))) = Zj
	Zl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+404)))
	if Zl == 1 {
		goto mO
	}
	m.StepsLeft = b - 1
	En = Fn8593(m, e+300, eh)
	a = m.M
	b = m.StepsLeft
	if En != 0 {
		rI = En
		goto df
	}
	fp = *(*int32)(unsafe.Add(a, uint32(e)+352))
	Eo = 0
	Zm = *(*int32)(unsafe.Add(a, uint32(fp)+52))
	m.StepsLeft = b - 1
	Zn = Fn8438(m, fp, Zm+2, Eo, d)
	a = m.M
	b = m.StepsLeft
	if Zn != 0 {
		goto mP
	}
mQ:
	ei = *(*int32)(unsafe.Add(a, uint32(e)+352))
	rE = *(*int32)(unsafe.Add(a, uint32(ei)+52))
	rF = cG
mR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Eq = rF + 2
	Zs = int32(*(*uint16)(unsafe.Add(a, uint32(eh+rF))))
	if Zs != 0 {
		rF = Eq
		goto mR
	}
	ej = (Eq - 2) >> 1
	Zt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Zt {
		goto by
	}
	l6 = eh
	iO = ej
mS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iO < 0 {
		goto mT
	}
	if iO == 0 {
		goto dg
	}
	Zu = int32(*(*uint16)(unsafe.Add(a, uint32(l6))))
	l7 = Zu
	Es = iO - 1
mU:
	if uint32(l7&65535) <= 127 {
		goto mV
	}
mW:
	*(*int32)(unsafe.Add(a, uint32(d))) = 26
mX:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = eh
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = rE
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = eh
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = rE
	m.StepsLeft = b - 1
	Fn8594(m, e+244, e+300, e+76, e+72, 1, d)
	a = m.M
	b = m.StepsLeft
	rI = rE
df:
	*(*int32)(unsafe.Add(a, uint32(aX+Em))) = rI
	if x == 0 {
		goto bz
	}
	EI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if EI != 0 {
		goto mY
	}
mZ:
	rJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	EK = 0
	if base.B2i32(rJ == EK)|base.B2i32(rJ == 25542640) == EK {
		goto m0
	}
m1:
	me = *(*int32)(unsafe.Add(a, uint32(x)+16))
	EL = 0
	if base.B2i32(me == 25542640)|base.B2i32(me == EL)|base.B2i32(me == x+20) == EL {
		goto m2
	}
m3:
	EM = 0
	*(*int32)(unsafe.Add(a, uint32(x)+84)) = EM
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = EM
	ZF = *(*int32)(unsafe.Add(a, uint32(x)+96))
	if base.B2i32(x == 25542640)|base.B2i32(ZF != 19700503) != 0 {
		goto bz
	}
	ZG = *(*int32)(unsafe.Add(a, uint32(x)+100))
	if ZG != 19641227 {
		goto bz
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
bz:
	rK = 0
	ZH = *(*int32)(unsafe.Add(a, uint32(d)))
	if ZH <= rK {
		cG = rK
		rB = rB + 1
		goto mB
	}
	rM = rK
	rN = B
	rO = ab
	rP = am
	rQ = an
	rR = aW
	rS = ac
	rT = aX
	rU = C
	goto bm
mO:
	*(*int32)(unsafe.Add(a, uint32(d))) = 30
	rI = -1
	goto df
mP:
	Ep = *(*int32)(unsafe.Add(a, uint32(fp)+52))
	*(*int32)(unsafe.Add(a, uint32(fp)+52)) = Ep + 1
	Zo = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*uint8)(unsafe.Add(a, uint32(Ep+Zo))) = uint8(Eo)
	Zp = *(*int32)(unsafe.Add(a, uint32(fp)))
	Zq = *(*int32)(unsafe.Add(a, uint32(fp)+52))
	Zr = 0
	*(*uint8)(unsafe.Add(a, uint32(Zp+Zq))) = uint8(Zr)
	goto mQ
by:
	goto mX
dg:
	Zw = *(*int32)(unsafe.Add(a, uint32(ei)+52))
	Et = 0
	m.StepsLeft = b - 1
	Zx = Fn8438(m, ei, ej+Zw+1, Et, d)
	a = m.M
	b = m.StepsLeft
	if Zx == Et {
		goto by
	}
	Eu = *(*int32)(unsafe.Add(a, uint32(ei)+52))
	Ev = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 0 < ej {
		goto m4
	}
	EF = Ev
	EG = Eu
m5:
	EH = ej + EG
	*(*int32)(unsafe.Add(a, uint32(ei)+52)) = EH
	ZD = 0
	*(*uint8)(unsafe.Add(a, uint32(EH+EF))) = uint8(ZD)
	goto by
mT:
	Er = int32(*(*uint16)(unsafe.Add(a, uint32(l6))))
	if Er != 0 {
		l7 = Er
		Es = iO
		goto mU
	}
	goto dg
mV:
	Zv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l7)>>3)&8188)+uint32(_consts[63])))
	if int32(uint32(Zv)>>(uint(l7)%32))&1 != 0 {
		l6 = l6 + 2
		iO = Es
		goto mS
	}
	goto mW
m4:
	rG = Ev + Eu
	if ej&1 != 0 {
		goto m6
	}
	Ey = eh
	Ez = rG
	EA = ej
m7:
	if ej != 1 {
		goto m8
	}
m9:
	ZB = *(*int32)(unsafe.Add(a, uint32(ei)+52))
	ZC = *(*int32)(unsafe.Add(a, uint32(ei)))
	EF = ZC
	EG = ZB
	goto m5
m6:
	l8 = int32(*(*uint16)(unsafe.Add(a, uint32(eh))))
	if uint32(l8) <= 127 {
		goto na
	}
nb:
	Ew = 0
nc:
	*(*uint8)(unsafe.Add(a, uint32(rG))) = uint8(Ew)
	Ex = 1
	Ey = eh + 2
	Ez = rG + Ex
	EA = ej - Ex
	goto m7
na:
	Zy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l8)>>3)&8188)+uint32(_consts[63])))
	if int32(uint32(Zy)>>(uint(l8)%32))&1 != 0 {
		Ew = l8
		goto nc
	}
	goto nb
m8:
	l9 = Ey
	ma = Ez
	EB = EA + 2
nd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mb = int32(*(*uint16)(unsafe.Add(a, uint32(l9))))
	if uint32(mb) <= 127 {
		goto ne
	}
nf:
	EC = 0
ng:
	*(*uint8)(unsafe.Add(a, uint32(ma))) = uint8(EC)
	mc = int32(*(*uint16)(unsafe.Add(a, uint32(l9+2))))
	if uint32(mc) <= 127 {
		goto nh
	}
ni:
	ED = 0
nj:
	*(*uint8)(unsafe.Add(a, uint32(ma+1))) = uint8(ED)
	rH = 2
	EE = EB - rH
	if rH < EE {
		l9 = l9 + 4
		ma = ma + rH
		EB = EE
		goto nd
	}
	goto m9
ne:
	Zz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mb)>>3)&8188)+uint32(_consts[63])))
	if int32(uint32(Zz)>>(uint(mb)%32))&1 != 0 {
		EC = mb
		goto ng
	}
	goto nf
nh:
	ZA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mc)>>3)&8188)+uint32(_consts[63])))
	if int32(uint32(ZA)>>(uint(mc)%32))&1 != 0 {
		ED = mc
		goto nj
	}
	goto ni
mY:
	md = EI
nk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ZE = *(*int32)(unsafe.Add(a, uint32(md)+64))
	*(*int32)(unsafe.Add(a, uint32(md)+64)) = ZE - 1
	EJ = *(*int32)(unsafe.Add(a, uint32(md)+8))
	if EJ != 0 {
		md = EJ
		goto nk
	}
	goto mZ
m0:
	m.StepsLeft = b - 1
	Fn1062(m, rJ)
	a = m.M
	b = m.StepsLeft
	goto m1
m2:
	m.StepsLeft = b - 1
	Fn1062(m, me)
	a = m.M
	b = m.StepsLeft
	goto m3
mH:
	mf = EN
nl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ZI = *(*int32)(unsafe.Add(a, uint32(mf)+64))
	*(*int32)(unsafe.Add(a, uint32(mf)+64)) = ZI - 1
	EO = *(*int32)(unsafe.Add(a, uint32(mf)+8))
	if EO != 0 {
		mf = EO
		goto nl
	}
	goto mI
mJ:
	m.StepsLeft = b - 1
	Fn1062(m, rL)
	a = m.M
	b = m.StepsLeft
	goto mK
mL:
	m.StepsLeft = b - 1
	Fn1062(m, mg)
	a = m.M
	b = m.StepsLeft
	goto mM
ji:
	bS = aL
	bT = cG
	bU = B
	bV = ab
	bW = am
	bX = an
	bY = aW
	bZ = ac
	b0 = aX
	b1 = C
	b2 = 0
	goto c
jj:
	bS = aL
	bT = cG
	bU = B
	bV = ab
	bW = am
	bX = an
	bY = aW
	bZ = ac
	b0 = aX
	b1 = C
	b2 = 0
	goto c
jk:
	ET = 25542640
	iP = ET
	iQ = ET
	goto jm
jl:
	bS = aL
	bT = cG
	bU = B
	bV = ab
	bW = am
	bX = an
	bY = aW
	bZ = ac
	b0 = aX
	b1 = C
	b2 = 0
	goto c
jp:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	y = bR
	goto C
jq:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8
	y = bR
	goto C
nm:
	ZW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	EZ = 12
	m.StepsLeft = b - 1
	ZX = Fn8892(m, ZW+20, rZ, mh, iS+EZ)
	a = m.M
	b = m.StepsLeft
	ZY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ZZ = *(*int32)(unsafe.Add(a, uint32(iS)+12))
	Z0 = *(*int32)(unsafe.Add(a, uint32(P)+104))
	Z1 = *(*int32)(unsafe.Add(a, uint32(P+EZ)))
	Z2 = *(*int32)(unsafe.Add(a, uint32(P+16)))
	m.StepsLeft = b - 1
	Z3 = Fn8846(m, ZY, ZX, ZZ, Z0, Z1, Z2, 0, bR, d)
	a = m.M
	b = m.StepsLeft
	y = Z3
	goto C
jr:
	if r0&52 != 0 {
		goto nm
	}
	if r0&768 == 0 {
		y = bR
		goto C
	}
	EX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.StepsLeft = b - 1
	ZR = Fn8894(m, EX+20, rZ, mh)
	a = m.M
	b = m.StepsLeft
	EY = 0
	ZS = *(*int32)(unsafe.Add(a, uint32(P+12)))
	ZT = *(*int32)(unsafe.Add(a, uint32(P+16)))
	m.StepsLeft = b - 1
	ZU = Fn8846(m, EX, ZR, EY, mh, ZS, ZT, EY, bR, d)
	a = m.M
	b = m.StepsLeft
	y = ZU
	goto C
js:
	Z4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Z4 {
		g2 = iR
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	g2 = iR
	goto az
jt:
	E1 = rY << 2
	*(*int32)(unsafe.Add(a, uint32(iQ+E1))) = Z5
	Z7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+404)))
	if Z7 == 1 {
		goto nn
	}
	m.StepsLeft = b - 1
	E2 = Fn8593(m, e+300, ek)
	a = m.M
	b = m.StepsLeft
	if E2 != 0 {
		r5 = E2
		goto dh
	}
	fq = *(*int32)(unsafe.Add(a, uint32(e)+352))
	E3 = 0
	Z8 = *(*int32)(unsafe.Add(a, uint32(fq)+52))
	m.StepsLeft = b - 1
	Z9 = Fn8438(m, fq, Z8+2, E3, d)
	a = m.M
	b = m.StepsLeft
	if Z9 != 0 {
		goto no
	}
np:
	el = *(*int32)(unsafe.Add(a, uint32(e)+352))
	r1 = *(*int32)(unsafe.Add(a, uint32(el)+52))
	r2 = iR
nq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E5 = r2 + 2
	aae = int32(*(*uint16)(unsafe.Add(a, uint32(ek+r2))))
	if aae != 0 {
		r2 = E5
		goto nq
	}
	em = (E5 - 2) >> 1
	aaf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aaf {
		goto bA
	}
	mi = ek
	iT = em
nr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iT < 0 {
		goto ns
	}
	if iT == 0 {
		goto di
	}
	aag = int32(*(*uint16)(unsafe.Add(a, uint32(mi))))
	mj = aag
	E7 = iT - 1
nt:
	if uint32(mj&65535) <= 127 {
		goto nu
	}
nv:
	*(*int32)(unsafe.Add(a, uint32(d))) = 26
nw:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = ek
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = r1
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = ek
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = r1
	m.StepsLeft = b - 1
	Fn8594(m, e+244, e+300, e+84, e+80, 1, d)
	a = m.M
	b = m.StepsLeft
	r5 = r1
dh:
	*(*int32)(unsafe.Add(a, uint32(iP+E1))) = r5
	if y == 0 {
		goto bB
	}
	Fn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if Fn != 0 {
		goto nx
	}
ny:
	r6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	Fp = 0
	if base.B2i32(r6 == Fp)|base.B2i32(r6 == 25542640) == Fp {
		goto nz
	}
nA:
	mq = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Fq = 0
	if base.B2i32(mq == 25542640)|base.B2i32(mq == Fq)|base.B2i32(mq == y+20) == Fq {
		goto nB
	}
nC:
	Fr = 0
	*(*int32)(unsafe.Add(a, uint32(y)+84)) = Fr
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = Fr
	aar = *(*int32)(unsafe.Add(a, uint32(y)+96))
	if base.B2i32(y == 25542640)|base.B2i32(aar != 19700503) != 0 {
		goto bB
	}
	aas = *(*int32)(unsafe.Add(a, uint32(y)+100))
	if aas != 19641227 {
		goto bB
	}
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
bB:
	r7 = 0
	aat = *(*int32)(unsafe.Add(a, uint32(d)))
	if aat <= r7 {
		iR = r7
		rY = rY + 1
		goto jn
	}
	g2 = r7
	goto az
nn:
	*(*int32)(unsafe.Add(a, uint32(d))) = 30
	r5 = -1
	goto dh
no:
	E4 = *(*int32)(unsafe.Add(a, uint32(fq)+52))
	*(*int32)(unsafe.Add(a, uint32(fq)+52)) = E4 + 1
	aaa = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*uint8)(unsafe.Add(a, uint32(E4+aaa))) = uint8(E3)
	aab = *(*int32)(unsafe.Add(a, uint32(fq)))
	aac = *(*int32)(unsafe.Add(a, uint32(fq)+52))
	aad = 0
	*(*uint8)(unsafe.Add(a, uint32(aab+aac))) = uint8(aad)
	goto np
bA:
	goto nw
di:
	aai = *(*int32)(unsafe.Add(a, uint32(el)+52))
	E8 = 0
	m.StepsLeft = b - 1
	aaj = Fn8438(m, el, em+aai+1, E8, d)
	a = m.M
	b = m.StepsLeft
	if aaj == E8 {
		goto bA
	}
	E9 = *(*int32)(unsafe.Add(a, uint32(el)+52))
	Fa = *(*int32)(unsafe.Add(a, uint32(el)))
	if 0 < em {
		goto nD
	}
	Fk = Fa
	Fl = E9
nE:
	Fm = em + Fl
	*(*int32)(unsafe.Add(a, uint32(el)+52)) = Fm
	aap = 0
	*(*uint8)(unsafe.Add(a, uint32(Fm+Fk))) = uint8(aap)
	goto bA
ns:
	E6 = int32(*(*uint16)(unsafe.Add(a, uint32(mi))))
	if E6 != 0 {
		mj = E6
		E7 = iT
		goto nt
	}
	goto di
nu:
	aah = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mj)>>3)&8188)+uint32(_consts[63])))
	if int32(uint32(aah)>>(uint(mj)%32))&1 != 0 {
		mi = mi + 2
		iT = E7
		goto nr
	}
	goto nv
nD:
	r3 = Fa + E9
	if em&1 != 0 {
		goto nF
	}
	Fd = ek
	Fe = r3
	Ff = em
nG:
	if em != 1 {
		goto nH
	}
nI:
	aan = *(*int32)(unsafe.Add(a, uint32(el)+52))
	aao = *(*int32)(unsafe.Add(a, uint32(el)))
	Fk = aao
	Fl = aan
	goto nE
nF:
	mk = int32(*(*uint16)(unsafe.Add(a, uint32(ek))))
	if uint32(mk) <= 127 {
		goto nJ
	}
nK:
	Fb = 0
nL:
	*(*uint8)(unsafe.Add(a, uint32(r3))) = uint8(Fb)
	Fc = 1
	Fd = ek + 2
	Fe = r3 + Fc
	Ff = em - Fc
	goto nG
nJ:
	aak = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mk)>>3)&8188)+uint32(_consts[63])))
	if int32(uint32(aak)>>(uint(mk)%32))&1 != 0 {
		Fb = mk
		goto nL
	}
	goto nK
nH:
	ml = Fd
	mm = Fe
	Fg = Ff + 2
nM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mn = int32(*(*uint16)(unsafe.Add(a, uint32(ml))))
	if uint32(mn) <= 127 {
		goto nN
	}
nO:
	Fh = 0
nP:
	*(*uint8)(unsafe.Add(a, uint32(mm))) = uint8(Fh)
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(ml+2))))
	if uint32(mo) <= 127 {
		goto nQ
	}
nR:
	Fi = 0
nS:
	*(*uint8)(unsafe.Add(a, uint32(mm+1))) = uint8(Fi)
	r4 = 2
	Fj = Fg - r4
	if r4 < Fj {
		ml = ml + 4
		mm = mm + r4
		Fg = Fj
		goto nM
	}
	goto nI
nN:
	aal = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mn)>>3)&8188)+uint32(_consts[63])))
	if int32(uint32(aal)>>(uint(mn)%32))&1 != 0 {
		Fh = mn
		goto nP
	}
	goto nO
nQ:
	aam = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mo)>>3)&8188)+uint32(_consts[63])))
	if int32(uint32(aam)>>(uint(mo)%32))&1 != 0 {
		Fi = mo
		goto nS
	}
	goto nR
nx:
	mp = Fn
nT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aaq = *(*int32)(unsafe.Add(a, uint32(mp)+64))
	*(*int32)(unsafe.Add(a, uint32(mp)+64)) = aaq - 1
	Fo = *(*int32)(unsafe.Add(a, uint32(mp)+8))
	if Fo != 0 {
		mp = Fo
		goto nT
	}
	goto ny
nz:
	m.StepsLeft = b - 1
	Fn1062(m, r6)
	a = m.M
	b = m.StepsLeft
	goto nA
nB:
	m.StepsLeft = b - 1
	Fn1062(m, mq)
	a = m.M
	b = m.StepsLeft
	goto nC
ju:
	mr = Fs
nU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aau = *(*int32)(unsafe.Add(a, uint32(mr)+64))
	*(*int32)(unsafe.Add(a, uint32(mr)+64)) = aau - 1
	Ft = *(*int32)(unsafe.Add(a, uint32(mr)+8))
	if Ft != 0 {
		mr = Ft
		goto nU
	}
	goto jv
jw:
	m.StepsLeft = b - 1
	Fn1062(m, r8)
	a = m.M
	b = m.StepsLeft
	goto jx
jy:
	m.StepsLeft = b - 1
	Fn1062(m, ms)
	a = m.M
	b = m.StepsLeft
	goto jz
jA:
	m.StepsLeft = b - 1
	aA = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto nV
	}
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = Fx
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = Fx
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(aA)+48)) = uint8(aaz)
	*(*int64)(unsafe.Add(a, uint32(aA)+40)) = 1056964608
	r9 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = r9
	sa = r9 * 12
	if sa == 0 {
		goto nW
	}
	m.StepsLeft = b - 1
	sb = Fn1061(m, sa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA))) = sb
	if sb == 0 {
		goto nX
	}
	sc = sb
nY:
	mt = sc
nZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(mt))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(mt+8))) = 0
	Fz = mt + 12
	if uint32(Fz) < uint32(sa+sc) {
		mt = Fz
		goto nZ
	}
	sd = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+36)) = sd
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = sd
	aaB = 1
	*(*uint8)(unsafe.Add(a, uint32(aA)+49)) = uint8(aaB)
	*(*int32)(unsafe.Add(a, uint32(aA)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(r9), float32(0.5)))
	aaC = *(*int32)(unsafe.Add(a, uint32(d)))
	if sd < aaC {
		goto dj
	}
	fr = aA
	goto cH
nV:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	fr = 0
	goto cH
dj:
	m.StepsLeft = b - 1
	Fn1062(m, aA)
	a = m.M
	b = m.StepsLeft
	goto jB
nX:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto dj
nW:
	Fy = 25542640
	*(*int32)(unsafe.Add(a, uint32(aA))) = Fy
	sc = Fy
	goto nY
jD:
	m.StepsLeft = b - 1
	aB = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		goto n0
	}
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = FD
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = FD
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(aB)+48)) = uint8(FE)
	*(*int64)(unsafe.Add(a, uint32(aB)+40)) = 1056964608
	si = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(aB)+28)) = si
	sj = si * 12
	if sj == 0 {
		goto n1
	}
	m.StepsLeft = b - 1
	sk = Fn1061(m, sj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB))) = sk
	if sk == 0 {
		goto n2
	}
	sl = sk
n3:
	mv = sl
n4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(mv))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(mv+8))) = 0
	FG = mv + 12
	if uint32(FG) < uint32(sj+sl) {
		mv = FG
		goto n4
	}
	sm = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+36)) = sm
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = sm
	aaJ = 1
	*(*uint8)(unsafe.Add(a, uint32(aB)+49)) = uint8(aaJ)
	*(*int32)(unsafe.Add(a, uint32(aB)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(si), float32(0.5)))
	aaK = *(*int32)(unsafe.Add(a, uint32(d)))
	if sm < aaK {
		goto dk
	}
	fs = aB
	goto cK
n0:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	fs = 0
	goto cK
dk:
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
	goto jE
n2:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto dk
n1:
	FF = 25542640
	*(*int32)(unsafe.Add(a, uint32(aB))) = FF
	sl = FF
	goto n3
jG:
	m.StepsLeft = b - 1
	aC = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto n5
	}
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = FM
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = FM
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(aC)+48)) = uint8(aaQ)
	*(*int64)(unsafe.Add(a, uint32(aC)+40)) = 1056964608
	sq = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(aC)+28)) = sq
	sr = sq * 12
	if sr == 0 {
		goto n6
	}
	m.StepsLeft = b - 1
	ss = Fn1061(m, sr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC))) = ss
	if ss == 0 {
		goto n7
	}
	st = ss
n8:
	mx = st
n9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(mx))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(mx+8))) = 0
	FO = mx + 12
	if uint32(FO) < uint32(sr+st) {
		mx = FO
		goto n9
	}
	su = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+36)) = su
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = su
	aaS = 1
	*(*uint8)(unsafe.Add(a, uint32(aC)+49)) = uint8(aaS)
	*(*int32)(unsafe.Add(a, uint32(aC)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(sq), float32(0.5)))
	aaT = *(*int32)(unsafe.Add(a, uint32(d)))
	if su < aaT {
		goto dl
	}
	ft = aC
	goto cN
n5:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	ft = 0
	goto cN
dl:
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
	goto jH
n7:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto dl
n6:
	FN = 25542640
	*(*int32)(unsafe.Add(a, uint32(aC))) = FN
	st = FN
	goto n8
jJ:
	m.StepsLeft = b - 1
	aD = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto oa
	}
	*(*int64)(unsafe.Add(a, uint32(aD)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = FS
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = FS
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(aD)+48)) = uint8(FT)
	*(*int64)(unsafe.Add(a, uint32(aD)+40)) = 1056964608
	sz = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(aD)+28)) = sz
	sA = sz * 12
	if sA == 0 {
		goto ob
	}
	m.StepsLeft = b - 1
	sB = Fn1061(m, sA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD))) = sB
	if sB == 0 {
		goto oc
	}
	sC = sB
od:
	mz = sC
oe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(mz))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(mz+8))) = 0
	FV = mz + 12
	if uint32(FV) < uint32(sA+sC) {
		mz = FV
		goto oe
	}
	sD = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+36)) = sD
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = sD
	aa0 = 1
	*(*uint8)(unsafe.Add(a, uint32(aD)+49)) = uint8(aa0)
	*(*int32)(unsafe.Add(a, uint32(aD)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(sz), float32(0.5)))
	aa1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if sD < aa1 {
		goto dm
	}
	fu = aD
	goto cQ
oa:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	fu = 0
	goto cQ
dm:
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	goto jK
oc:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto dm
ob:
	FU = 25542640
	*(*int32)(unsafe.Add(a, uint32(aD))) = FU
	sC = FU
	goto od
jM:
	m.StepsLeft = b - 1
	aE = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto of
	}
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = F1
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = F1
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(aE)+48)) = uint8(mB)
	*(*int64)(unsafe.Add(a, uint32(aE)+40)) = 1056964608
	sH = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(aE)+28)) = sH
	sI = sH * 12
	if sI == 0 {
		goto og
	}
	m.StepsLeft = b - 1
	sJ = Fn1061(m, sI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE))) = sJ
	if sJ == 0 {
		goto oh
	}
	sK = sJ
oi:
	mC = sK
oj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(mC))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(mC+8))) = 0
	F3 = mC + 12
	if uint32(F3) < uint32(sI+sK) {
		mC = F3
		goto oj
	}
	sL = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+36)) = sL
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = sL
	aa8 = 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+49)) = uint8(aa8)
	*(*int32)(unsafe.Add(a, uint32(aE)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(sH), float32(0.5)))
	aa9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if sL < aa9 {
		goto dn
	}
	fv = aE
	goto cT
of:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	fv = 0
	goto cT
dn:
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto jN
oh:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto dn
og:
	F2 = 25542640
	*(*int32)(unsafe.Add(a, uint32(aE))) = F2
	sK = F2
	goto oi
jP:
	F9 = 4
	if sO < rV {
		sM = sM + F9
		sN = sN + F9
		sO = sO + 1
		goto jO
	}
	goto jQ
jR:
	abe = *(*int32)(unsafe.Add(a, uint32(e)+352))
	*(*int32)(unsafe.Add(a, uint32(en)+24)) = abe
	*(*int32)(unsafe.Add(a, uint32(en)+20)) = fv
	*(*int32)(unsafe.Add(a, uint32(en)+16)) = fu
	*(*int32)(unsafe.Add(a, uint32(en)+12)) = ft
	*(*int32)(unsafe.Add(a, uint32(en)+8)) = fs
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = fr
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = g1
	mE = en
	mF = g1
	mG = g1
	mH = g1
	mI = g1
	mJ = g1
	goto bl
iY:
	m.StepsLeft = b - 1
	Fn1062(m, ta)
	a = m.M
	b = m.StepsLeft
	goto iZ
i0:
	m.StepsLeft = b - 1
	Fn1062(m, s8)
	a = m.M
	b = m.StepsLeft
	goto i1
i2:
	m.StepsLeft = b - 1
	Fn1062(m, s6)
	a = m.M
	b = m.StepsLeft
	goto i3
i4:
	m.StepsLeft = b - 1
	Fn1062(m, s4)
	a = m.M
	b = m.StepsLeft
	goto i5
i6:
	m.StepsLeft = b - 1
	Fn1062(m, s5)
	a = m.M
	b = m.StepsLeft
	goto i7
i8:
	m.StepsLeft = b - 1
	Fn1062(m, s3)
	a = m.M
	b = m.StepsLeft
	goto i9
ja:
	m.StepsLeft = b - 1
	Fn1062(m, s7)
	a = m.M
	b = m.StepsLeft
	goto jb
jc:
	m.StepsLeft = b - 1
	Fn1062(m, s9)
	a = m.M
	b = m.StepsLeft
	goto jd
je:
	m.StepsLeft = b - 1
	Fn1062(m, s2)
	a = m.M
	b = m.StepsLeft
	goto jf
jg:
	Gm = 0
	Gn = Gl
	Go = Gm
	tb = Gm
ok:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abg = *(*int32)(unsafe.Add(a, uint32(b3)+360))
	tc = *(*int32)(unsafe.Add(a, uint32(abg+tb)))
	if tc != 0 {
		goto ol
	}
	td = Gn
om:
	Gp = Go + 1
	if Gp < td {
		Gn = td
		Go = Gp
		tb = tb + 4
		goto ok
	}
	goto jh
ol:
	abh = *(*int32)(unsafe.Add(a, uint32(tc)))
	abi = *(*int32)(unsafe.Add(a, uint32(abh)+4))
	m.StepsLeft = b - 1
	m.T0[abi].(func(*base.Module, int32))(m, tc)
	a = m.M
	b = m.StepsLeft
	abj = *(*int32)(unsafe.Add(a, uint32(b3)+356))
	td = abj
	goto om
ii:
	m0 = Gr
on:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abl = *(*int32)(unsafe.Add(a, uint32(m0)+64))
	*(*int32)(unsafe.Add(a, uint32(m0)+64)) = abl - 1
	Gs = *(*int32)(unsafe.Add(a, uint32(m0)+8))
	if Gs != 0 {
		m0 = Gs
		goto on
	}
	goto ij
ik:
	m.StepsLeft = b - 1
	Fn1062(m, te)
	a = m.M
	b = m.StepsLeft
	goto il
im:
	m.StepsLeft = b - 1
	Fn1062(m, m1)
	a = m.M
	b = m.StepsLeft
	goto in
io:
	m2 = Gw
oo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abo = *(*int32)(unsafe.Add(a, uint32(m2)+64))
	*(*int32)(unsafe.Add(a, uint32(m2)+64)) = abo - 1
	Gx = *(*int32)(unsafe.Add(a, uint32(m2)+8))
	if Gx != 0 {
		m2 = Gx
		goto oo
	}
	goto ip
iq:
	m.StepsLeft = b - 1
	Fn1062(m, tf)
	a = m.M
	b = m.StepsLeft
	goto ir
is:
	m.StepsLeft = b - 1
	Fn1062(m, m3)
	a = m.M
	b = m.StepsLeft
	goto it
iu:
	m4 = GB
op:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abr = *(*int32)(unsafe.Add(a, uint32(m4)+64))
	*(*int32)(unsafe.Add(a, uint32(m4)+64)) = abr - 1
	GC = *(*int32)(unsafe.Add(a, uint32(m4)+8))
	if GC != 0 {
		m4 = GC
		goto op
	}
	goto iv
iw:
	m.StepsLeft = b - 1
	Fn1062(m, tg)
	a = m.M
	b = m.StepsLeft
	goto ix
iy:
	m.StepsLeft = b - 1
	Fn1062(m, m5)
	a = m.M
	b = m.StepsLeft
	goto iz
iA:
	m6 = GG
oq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abu = *(*int32)(unsafe.Add(a, uint32(m6)+64))
	*(*int32)(unsafe.Add(a, uint32(m6)+64)) = abu - 1
	GH = *(*int32)(unsafe.Add(a, uint32(m6)+8))
	if GH != 0 {
		m6 = GH
		goto oq
	}
	goto iB
iC:
	m.StepsLeft = b - 1
	Fn1062(m, th)
	a = m.M
	b = m.StepsLeft
	goto iD
iE:
	m.StepsLeft = b - 1
	Fn1062(m, m7)
	a = m.M
	b = m.StepsLeft
	goto iF
iG:
	m8 = GL
or:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abx = *(*int32)(unsafe.Add(a, uint32(m8)+64))
	*(*int32)(unsafe.Add(a, uint32(m8)+64)) = abx - 1
	GM = *(*int32)(unsafe.Add(a, uint32(m8)+8))
	if GM != 0 {
		m8 = GM
		goto or
	}
	goto iH
iI:
	m.StepsLeft = b - 1
	Fn1062(m, ti)
	a = m.M
	b = m.StepsLeft
	goto iJ
iK:
	m.StepsLeft = b - 1
	Fn1062(m, m9)
	a = m.M
	b = m.StepsLeft
	goto iL
iM:
	na = GQ
os:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abA = *(*int32)(unsafe.Add(a, uint32(na)+64))
	*(*int32)(unsafe.Add(a, uint32(na)+64)) = abA - 1
	GR = *(*int32)(unsafe.Add(a, uint32(na)+8))
	if GR != 0 {
		na = GR
		goto os
	}
	goto iN
iO:
	m.StepsLeft = b - 1
	Fn1062(m, tj)
	a = m.M
	b = m.StepsLeft
	goto iP
iQ:
	m.StepsLeft = b - 1
	Fn1062(m, nb)
	a = m.M
	b = m.StepsLeft
	goto iR
iS:
	nc = GV
ot:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abD = *(*int32)(unsafe.Add(a, uint32(nc)+64))
	*(*int32)(unsafe.Add(a, uint32(nc)+64)) = abD - 1
	GW = *(*int32)(unsafe.Add(a, uint32(nc)+8))
	if GW != 0 {
		nc = GW
		goto ot
	}
	goto iT
iU:
	m.StepsLeft = b - 1
	Fn1062(m, tk)
	a = m.M
	b = m.StepsLeft
	goto iV
iW:
	m.StepsLeft = b - 1
	Fn1062(m, nd)
	a = m.M
	b = m.StepsLeft
	goto iX
aw:
	m.G0 = pU + 416
	goto ic
a8:
	*(*int32)(unsafe.Add(a, uint32(l))) = i3
	abL = int32(*(*uint8)(unsafe.Add(a, uint32(i3))))
	if abL != 0 {
		goto ou
	}
	G5 = 0
ov:
	*(*int32)(unsafe.Add(a, uint32(l))) = G5
	g4 = s + 4
	abM = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	switch abM {
	case 0:
		i4 = G4
		goto bC
	case 1:
		goto ow
	case 2:
		goto ox
	default:
		goto X
	}
h3:
	i3 = s + 5
	goto a8
h4:
	i3 = s + 5
	goto a8
ou:
	G5 = i3
	goto ov
bC:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i4
	abN = int32(*(*uint8)(unsafe.Add(a, uint32(i4))))
	if abN != 0 {
		goto oy
	}
	G6 = 0
oz:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = G6
	tt = 8637602
	abO = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	switch abO {
	case 0:
		i5 = tt
		goto bD
	case 1:
		goto oA
	case 2:
		goto oB
	default:
		goto X
	}
ow:
	i4 = s + 9
	goto bC
ox:
	i4 = s + 17
	goto bC
oy:
	G6 = i4
	goto oz
bD:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = i5
	abP = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	if abP != 0 {
		goto oC
	}
	G7 = 0
oD:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = G7
	abQ = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	switch abQ {
	case 0:
		cH = tt
		goto aB
	case 1:
		goto oE
	case 2:
		goto oF
	default:
		goto X
	}
oA:
	i5 = s + 14
	goto bD
oB:
	i5 = s + 23
	goto bD
oC:
	G7 = i5
	goto oD
aB:
	ne = 0
	*(*int32)(unsafe.Add(a, uint32(i)+296)) = ne
	*(*int32)(unsafe.Add(a, uint32(i)+248)) = 40
	*(*uint16)(unsafe.Add(a, uint32(i)+252)) = uint16(ne)
	*(*int32)(unsafe.Add(a, uint32(i)+244)) = i + 253
	bp = i + 244
	tw = m.G0
	cI = tw + -64
	m.G0 = cI
	abS = *(*int32)(unsafe.Add(a, uint32(f)))
	if ne < abS {
		goto k
	}
	if cH|0 != 0 {
		goto oG
	}
	Hg = 0
oH:
	if Hg == 0 {
		goto oI
	}
	m.StepsLeft = b - 1
	dp = Fn1018(m, cH)
	a = m.M
	b = m.StepsLeft
	if dp <= 0 {
		goto k
	}
	tx = *(*int32)(unsafe.Add(a, uint32(bp)))
	i6 = *(*int32)(unsafe.Add(a, uint32(bp)+52))
	Hh = tx + i6
	if Hh == cH {
		goto oJ
	}
	if base.B2i32(uint32(cH) < uint32(tx))|base.B2i32(uint32(Hh) <= uint32(cH)) != 0 {
		goto do
	}
	abV = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if dp < abV-i6 {
		goto do
	}
	ty = 0
	*(*int32)(unsafe.Add(a, uint32(cI)+60)) = ty
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(cI)+16)) = uint16(ty)
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = tw + -47
	m.StepsLeft = b - 1
	abW = Fn8440(m, tw+-56, cH, dp, f)
	a = m.M
	b = m.StepsLeft
	abX = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	abY = *(*int32)(unsafe.Add(a, uint32(cI)+60))
	m.StepsLeft = b - 1
	abZ = Fn8440(m, bp, abX, abY, f)
	a = m.M
	b = m.StepsLeft
	ab0 = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+16)))
	if ab0 == ty {
		goto k
	}
	Hj = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if Hj == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, Hj)
	a = m.M
	b = m.StepsLeft
k:
	m.G0 = cI - -64
	ab7 = *(*int32)(unsafe.Add(a, uint32(i)+296))
	if ab7 == 0 {
		goto L
	}
	ab8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < ab8 {
		is = s
		it = ne
		e7 = i
		iu = aw
		iv = ax
		goto bE
	}
	aF = l + 16
	i7 = *(*int32)(unsafe.Add(a, uint32(i)+244))
	if i7 != 0 {
		goto oK
	}
	Hm = 0
oL:
	Hn = 95
	m.StepsLeft = b - 1
	Ho = Fn1014(m, i7, Hn)
	a = m.M
	b = m.StepsLeft
	aca = int32(*(*uint8)(unsafe.Add(a, uint32(Ho))))
	if aca == Hn {
		goto oM
	}
	tB = 0
oN:
	if Hm|base.B2i32(tB == 0) != 0 {
		fQ = i7
		goto dp
	}
	g5 = i7
	tC = tB
oO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hp = 0
	*(*uint8)(unsafe.Add(a, uint32(tC))) = uint8(Hp)
	acb = int32(*(*uint8)(unsafe.Add(a, uint32(g5))))
	if acb == Hp {
		goto ae
	}
	tD = *(*int32)(unsafe.Add(a, uint32(l)+20))
	acc = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if acc != 0 {
		goto oP
	}
	if tD <= 0 {
		goto bF
	}
	ach = *(*int32)(unsafe.Add(a, uint32(l)+28))
	tF = ach
	Hu = tD
oQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aci = *(*int32)(unsafe.Add(a, uint32(tF)))
	if g5 == aci {
		goto ae
	}
	Hv = Hu - 1
	if Hv != 0 {
		tF = tF + 4
		Hu = Hv
		goto oQ
	}
bF:
	acj = *(*int32)(unsafe.Add(a, uint32(f)))
	if acj <= 0 {
		goto oR
	}
ae:
	ni = tC + 1
	HC = 95
	m.StepsLeft = b - 1
	HD = Fn1014(m, ni, HC)
	a = m.M
	b = m.StepsLeft
	acn = int32(*(*uint8)(unsafe.Add(a, uint32(HD))))
	if acn == HC {
		goto oS
	}
	tL = 0
oT:
	if tL == 0 {
		fQ = ni
		goto dp
	}
	aco = *(*int32)(unsafe.Add(a, uint32(f)))
	if aco <= 0 {
		g5 = ni
		tC = tL
		goto oO
	}
	fQ = ni
dp:
	acp = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	if acp == 0 {
		goto L
	}
	tM = *(*int32)(unsafe.Add(a, uint32(l)+20))
	acq = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if acq != 0 {
		goto oU
	}
	if tM <= 0 {
		goto bG
	}
	acv = *(*int32)(unsafe.Add(a, uint32(l)+28))
	tO = acv
	HI = tM
oV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	acw = *(*int32)(unsafe.Add(a, uint32(tO)))
	if fQ == acw {
		goto L
	}
	HJ = HI - 1
	if HJ != 0 {
		tO = tO + 4
		HI = HJ
		goto oV
	}
bG:
	acx = *(*int32)(unsafe.Add(a, uint32(f)))
	if acx <= 0 {
		goto oW
	}
L:
	i8 = 0
	acB = *(*int32)(unsafe.Add(a, uint32(f)))
	if i8 < acB {
		is = s
		it = i8
		e7 = i
		iu = aw
		iv = ax
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(i)+300)) = 4747
	acC = *(*int32)(unsafe.Add(a, uint32(l)+28))
	acD = *(*int32)(unsafe.Add(a, uint32(l)+20))
	i9 = 0
	m.StepsLeft = b - 1
	Fn8607(m, acC, acD, 4, 4748, i+300, i9, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+240)) = i9
	*(*int32)(unsafe.Add(a, uint32(i)+236)) = 4749
	*(*int32)(unsafe.Add(a, uint32(i)+232)) = i9
	*(*int64)(unsafe.Add(a, uint32(i)+224)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+220)) = 25857440
	acE = *(*int32)(unsafe.Add(a, uint32(f)))
	if acE <= i9 {
		goto oX
	}
	TR = s
	TS = i8
	TT = i9
	TU = i
	TV = aw
	TW = ax
oY:
	m.StepsLeft = b - 1
	Fn1062(m, TT)
	a = m.M
	b = m.StepsLeft
	is = TR
	it = TS
	e7 = TU
	iu = TV
	iv = TW
bE:
	aqG = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+252)))
	if aqG == 0 {
		cr = is
		pT = it
		pU = e7
		cs = iu
		gV = iv
		goto aw
	}
	TX = *(*int32)(unsafe.Add(a, uint32(e7)+244))
	if TX == 25542640 {
		cr = is
		pT = it
		pU = e7
		cs = iu
		gV = iv
		goto aw
	}
	m.StepsLeft = b - 1
	Fn1062(m, TX)
	a = m.M
	b = m.StepsLeft
	cr = is
	pT = it
	pU = e7
	cs = iu
	gV = iv
	goto aw
oE:
	He = int32(*(*uint8)(unsafe.Add(a, uint32(s)+18)))
	if He != 0 {
		goto oZ
	}
	Hf = 8637602
o0:
	cH = Hf
	goto aB
oF:
	tu = *(*int32)(unsafe.Add(a, uint32(s)+28))
	G8 = *(*int32)(unsafe.Add(a, uint32(tu)+12))
	if G8 == 0 {
		cH = tt
		goto aB
	}
	G9 = *(*int32)(unsafe.Add(a, uint32(tu)+8))
	if G9 != 0 {
		goto o1
	}
	Ha = 8637602
	Hb = *(*int32)(unsafe.Add(a, uint32(tu)+4))
	if Hb != 0 {
		goto o2
	}
	tv = Ha
o3:
	abR = int32(*(*uint8)(unsafe.Add(a, uint32(tv))))
	if abR == 64 {
		goto o4
	}
	Hc = tv
o5:
	Hd = Hc
o6:
	cH = Hd + G8
	goto aB
o1:
	Hd = G9
	goto o6
o2:
	tv = Hb
	goto o3
o4:
	Hc = Ha
	goto o5
oZ:
	Hf = s + He + 19
	goto o0
oG:
	Hg = 1
	goto oH
oI:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto k
oJ:
	abT = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if !(abT-i6 <= dp) {
		Hi = dp + i6
		*(*int32)(unsafe.Add(a, uint32(bp)+52)) = Hi
		abU = 0
		*(*uint8)(unsafe.Add(a, uint32(Hi+tx))) = uint8(abU)
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	goto k
do:
	Hk = 0
	m.StepsLeft = b - 1
	ab1 = Fn8438(m, bp, dp+i6+1, Hk, f)
	a = m.M
	b = m.StepsLeft
	if ab1 == Hk {
		goto k
	}
	if dp != 0 {
		goto o7
	}
o8:
	ab4 = *(*int32)(unsafe.Add(a, uint32(bp)+52))
	Hl = ab4 + dp
	*(*int32)(unsafe.Add(a, uint32(bp)+52)) = Hl
	ab5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	ab6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ab5+Hl))) = uint8(ab6)
	goto k
o7:
	ab2 = *(*int32)(unsafe.Add(a, uint32(bp)))
	ab3 = *(*int32)(unsafe.Add(a, uint32(bp)+52))
	base.MemoryCopy(m, ab2+ab3, cH, dp)
	goto o8
oK:
	nf = i7
o9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(nf))))
	if uint32((tz-65)&255) < 26 {
		goto pa
	}
	tA = tz
pb:
	*(*uint8)(unsafe.Add(a, uint32(nf))) = uint8(tA)
	if tA&255 != 0 {
		nf = nf + 1
		goto o9
	}
	ab9 = *(*int32)(unsafe.Add(a, uint32(f)))
	Hm = base.B2i32(0 < ab9)
	goto oL
pa:
	tA = tz | 32
	goto pb
oM:
	tB = Ho
	goto oN
oP:
	if tD <= 0 {
		goto bF
	}
	Hq = 0
	Hr = Hq
	tE = Hq
pc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i)+300)) = g5
	acd = *(*int32)(unsafe.Add(a, uint32(l)+28))
	Hs = *(*int32)(unsafe.Add(a, uint32(acd+tE)))
	ace = *(*int32)(unsafe.Add(a, uint32(l)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = g5
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = Hs
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = Hs
	m.StepsLeft = b - 1
	acf = m.T0[ace].(func(*base.Module, int32, int32) int32)(m, i+44, i+40)
	a = m.M
	b = m.StepsLeft
	if acf != 0 {
		goto ae
	}
	Ht = Hr + 1
	acg = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if Ht < acg {
		Hr = Ht
		tE = tE + 4
		goto pc
	}
	goto bF
bH:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto ae
dq:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = HA
	*(*int32)(unsafe.Add(a, uint32(HB+Hz<<2))) = g5
	goto ae
bI:
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = g6
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = nh
	Hy = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	Hz = Hy
	HA = Hy + 1
	HB = nh
	goto dq
oR:
	ng = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if ng <= -2 {
		goto bH
	}
	tG = ng + 1
	tH = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if ng < tH {
		goto pd
	}
	if 1073741824 <= tH {
		goto bH
	}
	Hw = tH << 1
	if tG < Hw {
		goto pe
	}
	g6 = tG
pf:
	if 536870912 <= uint32(g6) {
		goto bH
	}
	Hx = g6 << 2
	tI = 25542640
	tJ = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if tJ == tI {
		goto pg
	}
	if g6 == 0 {
		goto ph
	}
	m.StepsLeft = b - 1
	acm = Fn1064(m, tJ, Hx)
	a = m.M
	b = m.StepsLeft
	tK = acm
pi:
	if tK != 0 {
		nh = tK
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto ae
pd:
	ack = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	Hz = ng
	HA = tG
	HB = ack
	goto dq
pe:
	g6 = Hw
	goto pf
pg:
	if g6 == 0 {
		nh = tI
		goto bI
	}
	m.StepsLeft = b - 1
	acl = Fn1061(m, Hx)
	a = m.M
	b = m.StepsLeft
	tK = acl
	goto pi
ph:
	m.StepsLeft = b - 1
	Fn1062(m, tJ)
	a = m.M
	b = m.StepsLeft
	nh = tI
	goto bI
oS:
	tL = HD
	goto oT
oU:
	if tM <= 0 {
		goto bG
	}
	HE = 0
	HF = HE
	tN = HE
pj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i)+300)) = fQ
	acr = *(*int32)(unsafe.Add(a, uint32(l)+28))
	HG = *(*int32)(unsafe.Add(a, uint32(acr+tN)))
	acs = *(*int32)(unsafe.Add(a, uint32(l)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = fQ
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = HG
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = HG
	m.StepsLeft = b - 1
	act = m.T0[acs].(func(*base.Module, int32, int32) int32)(m, i+36, i+32)
	a = m.M
	b = m.StepsLeft
	if act != 0 {
		goto L
	}
	HH = HF + 1
	acu = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if HH < acu {
		HF = HH
		tN = tN + 4
		goto pj
	}
	goto bG
bJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto L
dr:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = HO
	*(*int32)(unsafe.Add(a, uint32(HP+HN<<2))) = fQ
	goto L
bK:
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = g7
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = nk
	HM = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	HN = HM
	HO = HM + 1
	HP = nk
	goto dr
oW:
	nj = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if nj <= -2 {
		goto bJ
	}
	tP = nj + 1
	tQ = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if nj < tQ {
		goto pk
	}
	if 1073741824 <= tQ {
		goto bJ
	}
	HK = tQ << 1
	if tP < HK {
		goto pl
	}
	g7 = tP
pm:
	if 536870912 <= uint32(g7) {
		goto bJ
	}
	HL = g7 << 2
	tR = 25542640
	tS = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if tS == tR {
		goto pn
	}
	if g7 == 0 {
		goto po
	}
	m.StepsLeft = b - 1
	acA = Fn1064(m, tS, HL)
	a = m.M
	b = m.StepsLeft
	tT = acA
pp:
	if tT != 0 {
		nk = tT
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto L
pk:
	acy = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	HN = nj
	HO = tP
	HP = acy
	goto dr
pl:
	g7 = HK
	goto pm
pn:
	if g7 == 0 {
		nk = tR
		goto bK
	}
	m.StepsLeft = b - 1
	acz = Fn1061(m, HL)
	a = m.M
	b = m.StepsLeft
	tT = acz
	goto pp
po:
	m.StepsLeft = b - 1
	Fn1062(m, tS)
	a = m.M
	b = m.StepsLeft
	nk = tR
	goto bK
oX:
	m.StepsLeft = b - 1
	HQ = Fn1061(m, 40)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+232)) = HQ
	if HQ == 0 {
		goto pq
	}
	fR = l + 16
	*(*int32)(unsafe.Add(a, uint32(i)+228)) = 10
	tU = i + 132
	tV = i8
	tW = 0
pr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tX = 1
	ja = i + 220
	m.StepsLeft = b - 1
	acF = Fn8509(m, l, tX, tX, tX, ja, f)
	a = m.M
	b = m.StepsLeft
	if acF != 0 {
		goto f
	}
	HR = 1
	m.StepsLeft = b - 1
	acG = Fn8509(m, l, HR, HR, 0, ja, f)
	a = m.M
	b = m.StepsLeft
	if acG != 0 {
		goto f
	}
	HS = 1
	m.StepsLeft = b - 1
	acH = Fn8509(m, l, HS, 0, HS, ja, f)
	a = m.M
	b = m.StepsLeft
	if acH != 0 {
		goto f
	}
	HT = 0
	m.StepsLeft = b - 1
	acI = Fn8509(m, l, 1, HT, HT, ja, f)
	a = m.M
	b = m.StepsLeft
	if acI != 0 {
		goto f
	}
	HU = 0
	m.StepsLeft = b - 1
	acJ = Fn8509(m, l, HU, HU, 1, ja, f)
	a = m.M
	b = m.StepsLeft
	if acJ != 0 {
		goto f
	}
	HV = *(*int32)(unsafe.Add(a, uint32(f)))
	if HV <= 0 {
		goto ps
	}
	bH = s
	bI = tV
	av = i
	bJ = aw
	bK = ax
g:
	*(*int32)(unsafe.Add(a, uint32(av)+220)) = 25857440
	pQ = *(*int32)(unsafe.Add(a, uint32(av)+236))
	if pQ == 0 {
		goto pt
	}
	iq = *(*int32)(unsafe.Add(a, uint32(av)+232))
	pR = *(*int32)(unsafe.Add(a, uint32(av)+224))
	if pR <= 0 {
		ir = iq
		goto aC
	}
	TL = 0
	if pR != 1 {
		goto pu
	}
	TP = TL
pv:
	TQ = *(*int32)(unsafe.Add(a, uint32(iq+TP<<2)))
	if TQ == 0 {
		ir = iq
		goto aC
	}
	m.StepsLeft = b - 1
	m.T0[pQ].(func(*base.Module, int32))(m, TQ)
	a = m.M
	b = m.StepsLeft
	ir = iq
aC:
	*(*int32)(unsafe.Add(a, uint32(av)+224)) = 0
	if ir == 25542640 {
		is = bH
		it = bI
		e7 = av
		iu = bJ
		iv = bK
		goto bE
	}
	TR = bH
	TS = bI
	TT = ir
	TU = av
	TV = bJ
	TW = bK
	goto oY
pq:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	bH = s
	bI = i8
	av = i
	bJ = aw
	bK = ax
	goto g
pw:
	bH = s
	bI = At
	av = i
	bJ = aw
	bK = ax
	goto g
f:
	At = 0
	aqE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aqE <= At {
		tV = At
		tW = tW + 1
		goto pr
	}
	goto pw
px:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = IQ
	goto f
bL:
	Kd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Kd == 0 {
		goto aj
	}
	agb = int32(*(*uint8)(unsafe.Add(a, uint32(Kd))))
	if agb == 0 {
		goto aj
	}
	vc = 0
	*(*int32)(unsafe.Add(a, uint32(i)+352)) = vc
	*(*int32)(unsafe.Add(a, uint32(i)+304)) = 40
	*(*uint16)(unsafe.Add(a, uint32(i)+308)) = uint16(vc)
	*(*int32)(unsafe.Add(a, uint32(i)+300)) = i + 309
	br = i + 300
	ju = 8539181
	hh = 4
	vd = m.G0
	cW = vd + -64
	m.G0 = cW
	agc = *(*int32)(unsafe.Add(a, uint32(f)))
	if vc < agc {
		goto M
	}
	ve = *(*int32)(unsafe.Add(a, uint32(br)))
	jv = *(*int32)(unsafe.Add(a, uint32(br)+52))
	Ke = ve + jv
	if Ke == ju {
		goto py
	}
	if base.B2i32(uint32(ju) < uint32(ve))|base.B2i32(uint32(Ke) <= uint32(ju)) != 0 {
		goto ds
	}
	agf = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if hh < agf-jv {
		goto ds
	}
	vf = 0
	*(*int32)(unsafe.Add(a, uint32(cW)+60)) = vf
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(cW)+16)) = uint16(vf)
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = vd + -47
	m.StepsLeft = b - 1
	agg = Fn8440(m, vd+-56, ju, hh, f)
	a = m.M
	b = m.StepsLeft
	agh = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	agi = *(*int32)(unsafe.Add(a, uint32(cW)+60))
	m.StepsLeft = b - 1
	agj = Fn8440(m, br, agh, agi, f)
	a = m.M
	b = m.StepsLeft
	agk = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+16)))
	if agk == vf {
		goto M
	}
	Kg = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if Kg == 25542640 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, Kg)
	a = m.M
	b = m.StepsLeft
M:
	m.G0 = cW - -64
	dv = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dv != 0 {
		goto pz
	}
	jw = 0
pA:
	bs = i + 300
	vg = m.G0
	cX = vg + -64
	m.G0 = cX
	ags = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < ags {
		goto l
	}
	Kj = 0
	if dv|base.B2i32(jw == Kj) != 0 {
		goto pB
	}
	Kk = Kj
pC:
	if Kk == 0 {
		goto pD
	}
	if jw < 0 {
		goto pE
	}
	cY = jw
pF:
	if cY <= 0 {
		goto l
	}
	vh = *(*int32)(unsafe.Add(a, uint32(bs)))
	jx = *(*int32)(unsafe.Add(a, uint32(bs)+52))
	Kl = vh + jx
	if Kl == dv {
		goto pG
	}
	if base.B2i32(uint32(dv) < uint32(vh))|base.B2i32(uint32(Kl) <= uint32(dv)) != 0 {
		goto dt
	}
	agw = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if cY < agw-jx {
		goto dt
	}
	vi = 0
	*(*int32)(unsafe.Add(a, uint32(cX)+60)) = vi
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(cX)+16)) = uint16(vi)
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = vg + -47
	m.StepsLeft = b - 1
	agx = Fn8440(m, vg+-56, dv, cY, f)
	a = m.M
	b = m.StepsLeft
	agy = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	agz = *(*int32)(unsafe.Add(a, uint32(cX)+60))
	m.StepsLeft = b - 1
	agA = Fn8440(m, bs, agy, agz, f)
	a = m.M
	b = m.StepsLeft
	agB = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+16)))
	if agB == vi {
		goto l
	}
	Kn = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	if Kn == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, Kn)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = cX - -64
	agI = *(*int32)(unsafe.Add(a, uint32(i)+300))
	vj = 0
	m.StepsLeft = b - 1
	hi = Fn8485(m, i+128, agI, vj, vj, vj)
	a = m.M
	b = m.StepsLeft
	agJ = int32(*(*uint8)(unsafe.Add(a, uint32(hi)+4)))
	switch agJ {
	case 0:
		Ks = 8637602
		goto du
	case 1:
		goto pH
	case 2:
		goto pI
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	Kc = *(*int32)(unsafe.Add(a, uint32(h)))
	if Kc == 0 {
		goto bL
	}
	nC = afI + Kc
pJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	va = int32(*(*uint8)(unsafe.Add(a, uint32(nC))))
	if uint32((va-97)&255) < 26 {
		goto pK
	}
	vb = va
pL:
	*(*uint8)(unsafe.Add(a, uint32(nC))) = uint8(vb)
	if vb&255 != 0 {
		nC = nC + 1
		goto pJ
	}
	goto bL
ps:
	HW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if HW != 0 {
		goto pM
	}
	ul = tV
	IO = HV
pN:
	IP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if IP != 0 {
		goto pO
	}
	um = IO
pP:
	IR = *(*int32)(unsafe.Add(a, uint32(l)+20))
	IS = 0
	if base.B2i32(IR <= IS)|base.B2i32(IS < um) != 0 {
		goto pQ
	}
	IT = 0
	jj = IT
	un = IT
pR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad5 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	ad6 = *(*int32)(unsafe.Add(a, uint32(ad5)+16))
	ad7 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	hc = *(*int32)(unsafe.Add(a, uint32(ad7+un)))
	m.StepsLeft = b - 1
	jk = Fn8593(m, ad6, hc)
	a = m.M
	b = m.StepsLeft
	if jk == 0 {
		goto dw
	}
	if hc != 0 {
		goto pS
	}
pT:
	if jj < 0 {
		goto dx
	}
	ad8 = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	if ad8 <= jj {
		goto dx
	}
	uu = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	IX = jj << 2
	IY = *(*int32)(unsafe.Add(a, uint32(uu+IX)))
	if IY == 0 {
		uv = uu
		goto dy
	}
	IZ = *(*int32)(unsafe.Add(a, uint32(fR)+16))
	if IZ == 0 {
		uv = uu
		goto dy
	}
	m.StepsLeft = b - 1
	m.T0[IZ].(func(*base.Module, int32))(m, IY)
	a = m.M
	b = m.StepsLeft
	ad9 = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	uv = ad9
dy:
	*(*int32)(unsafe.Add(a, uint32(IX+uv))) = jk
pU:
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(hc))))
	I1 = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if base.B2i32(uw == 0)|base.B2i32(uw != I1) != 0 {
		uA = uw
		uB = I1
		goto dz
	}
	ux = hc + 1
	uy = 8533244
pV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(uy))))
	np = int32(*(*uint8)(unsafe.Add(a, uint32(ux))))
	if np == 0 {
		uA = np
		uB = uz
		goto dz
	}
	I2 = 1
	if np == uz {
		ux = ux + I2
		uy = uy + I2
		goto pV
	}
	uA = np
	uB = uz
dz:
	if uA-uB != 0 {
		goto f
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if I3 <= 0 {
		goto f
	}
	I4 = 0
	jl = I4
	uC = I3
	uD = I4
pW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aea = *(*int32)(unsafe.Add(a, uint32(l)+28))
	uE = *(*int32)(unsafe.Add(a, uint32(aea+jl<<2)))
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(uE))))
	I5 = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if base.B2i32(uF == 0)|base.B2i32(uF != I5) != 0 {
		uJ = uF
		uK = I5
		goto dA
	}
	uG = uE + 1
	uH = 8469769
pX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(uH))))
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(uG))))
	if nq == 0 {
		uJ = nq
		uK = uI
		goto dA
	}
	I6 = 1
	if nq == uI {
		uG = uG + I6
		uH = uH + I6
		goto pX
	}
	uJ = nq
	uK = uI
dA:
	if uJ-uK != 0 {
		nr = uC
		goto dB
	}
	I7 = uC - 1
	if uint32(jl) < uint32(I7) {
		goto pY
	}
	uM = I7
pZ:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = uM
	Je = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if Je == 0 {
		nr = uM
		goto dB
	}
	m.StepsLeft = b - 1
	m.T0[Je].(func(*base.Module, int32))(m, uE)
	a = m.M
	b = m.StepsLeft
	aee = *(*int32)(unsafe.Add(a, uint32(l)+20))
	nr = aee
dB:
	Jf = jl + 1
	if Jf < nr {
		jl = Jf
		uC = nr
		uD = uD + 4
		goto pW
	}
	goto f
pM:
	acK = *(*int32)(unsafe.Add(a, uint32(l)+40))
	acL = *(*int32)(unsafe.Add(a, uint32(acK)+12))
	m.StepsLeft = b - 1
	aY = Fn8593(m, acL, HW)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		goto dC
	}
	HX = 32
	m.StepsLeft = b - 1
	HY = Fn1014(m, aY, HX)
	a = m.M
	b = m.StepsLeft
	acM = int32(*(*uint8)(unsafe.Add(a, uint32(HY))))
	if acM == HX {
		goto p0
	}
	tY = 0
p1:
	if tY != 0 {
		goto p2
	}
	IM = aY
p3:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = IM
	goto f
dC:
	uk = 0
	IN = *(*int32)(unsafe.Add(a, uint32(f)))
	if uk < IN {
		bH = s
		bI = uk
		av = i
		bJ = aw
		bK = ax
		goto g
	}
	ul = uk
	IO = IN
	goto pN
p0:
	tY = HY
	goto p1
p2:
	pY = 0
	*(*int64)(unsafe.Add(a, uint32(tU))) = pY
	*(*int64)(unsafe.Add(a, uint32(tU)+8)) = pY
	*(*int64)(unsafe.Add(a, uint32(tU)+14)) = pY
	*(*int64)(unsafe.Add(a, uint32(i)+156)) = pY
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = 25544324
	HZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if HZ != 0 {
		goto p4
	}
	tZ = 8522472
p5:
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = tZ
	m.StepsLeft = b - 1
	acN = Fn1018(m, tZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = acN
	aqR = *(*int64)(unsafe.Add(a, uint32(i)+184))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aqR
	g8 = i + 128
	acO = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	if acO <= 0 {
		goto p6
	}
bM:
	t1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+408)) = t1
	if t1 != 0 {
		goto p7
	}
	H8 = 0
p8:
	*(*int32)(unsafe.Add(a, uint32(i)+412)) = H8
	aqS = *(*int64)(unsafe.Add(a, uint32(i)+408))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aqS
	ep = i + 300
	ac1 = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	if ac1 <= 0 {
		goto p9
	}
bN:
	m.StepsLeft = b - 1
	Fn8514(m, ep, g8, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ac9 = Fn8512(m, g8)
	a = m.M
	b = m.StepsLeft
	t3 = m.G0
	bq = t3 + -64
	m.G0 = bq
	ada = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < ada {
		goto aD
	}
	adb = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+4)))
	switch adb {
	case 0:
		t4 = 8637602
		goto bO
	case 1:
		goto qa
	case 2:
		goto qb
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p4:
	tZ = HZ
	goto p5
p6:
	t0 = i + 136
	H0 = i + 24
	g9 = *(*int32)(unsafe.Add(a, uint32(H0)+4))
	if g9 == 0 {
		goto qc
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(H0)))
	if g9 < 0 {
		goto qd
	}
	dq = g9
qe:
	if 6 < uint32(dq-2) {
		goto dD
	}
	acR = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	H1 = (acR&223 - 65) & 255
	if base.B2i32(dq == 1)|base.B2i32(25 < uint32(H1)) != 0 {
		eo = base.B2i32(uint32(H1) < 26)
		goto N
	}
	acS = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+1)))
	H2 = (acS&223 - 65) & 255
	if base.B2i32(dq == 2)|base.B2i32(25 < uint32(H2)) != 0 {
		eo = base.B2i32(uint32(H2) < 26)
		goto N
	}
	acT = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+2)))
	H3 = (acT&223 - 65) & 255
	if base.B2i32(dq == 3)|base.B2i32(25 < uint32(H3)) != 0 {
		eo = base.B2i32(uint32(H3) < 26)
		goto N
	}
	acU = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+3)))
	H4 = (acU&223 - 65) & 255
	if base.B2i32(dq == 4)|base.B2i32(25 < uint32(H4)) != 0 {
		eo = base.B2i32(uint32(H4) < 26)
		goto N
	}
	acV = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+4)))
	H5 = (acV&223 - 65) & 255
	if base.B2i32(dq == 5)|base.B2i32(25 < uint32(H5)) != 0 {
		eo = base.B2i32(uint32(H5) < 26)
		goto N
	}
	acW = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+5)))
	H6 = (acW&223 - 65) & 255
	if base.B2i32(dq == 6)|base.B2i32(25 < uint32(H6)) != 0 {
		eo = base.B2i32(uint32(H6) < 26)
		goto N
	}
	acX = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+6)))
	H7 = (acX&223 - 65) & 255
	if base.B2i32(dq == 7)|base.B2i32(25 < uint32(H7)) != 0 {
		eo = base.B2i32(uint32(H7) < 26)
		goto N
	}
	acY = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+7)))
	eo = base.B2i32(uint32((acY&223-65)&255) < 26)
N:
	if eo == 0 {
		goto dD
	}
	if g9 != 0 {
		goto qf
	}
qg:
	acZ = 0
	*(*uint8)(unsafe.Add(a, uint32(g9+t0))) = uint8(acZ)
	goto bM
qc:
	acP = 0
	*(*uint8)(unsafe.Add(a, uint32(t0))) = uint8(acP)
	goto bM
qd:
	m.StepsLeft = b - 1
	acQ = Fn1018(m, cJ)
	a = m.M
	b = m.StepsLeft
	dq = acQ
	goto qe
dD:
	*(*int32)(unsafe.Add(a, uint32(g8)+4)) = 1
	goto bM
qf:
	base.MemoryCopy(m, t0, cJ, g9)
	goto qg
p7:
	m.StepsLeft = b - 1
	ac0 = Fn1018(m, t1)
	a = m.M
	b = m.StepsLeft
	H8 = ac0
	goto p8
p9:
	t2 = i + 145
	H9 = i + 16
	ha = *(*int32)(unsafe.Add(a, uint32(H9)+4))
	if ha == 0 {
		goto qh
	}
	hb = *(*int32)(unsafe.Add(a, uint32(H9)))
	if ha < 0 {
		goto qi
	}
	Ia = ha
qj:
	if Ia != 4 {
		goto ak
	}
	ac4 = int32(*(*uint8)(unsafe.Add(a, uint32(hb))))
	if 25 < uint32((ac4&223-65)&255) {
		goto ak
	}
	ac5 = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+1)))
	if 25 < uint32((ac5&223-65)&255) {
		goto ak
	}
	ac6 = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+2)))
	if 25 < uint32((ac6&223-65)&255) {
		goto ak
	}
	ac7 = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+3)))
	if 25 < uint32((ac7&223-65)&255) {
		goto ak
	}
	if ha != 0 {
		goto qk
	}
ql:
	ac8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ha+t2))) = uint8(ac8)
	goto bN
qh:
	ac2 = 0
	*(*uint8)(unsafe.Add(a, uint32(t2))) = uint8(ac2)
	goto bN
ak:
	*(*int32)(unsafe.Add(a, uint32(g8)+4)) = 1
	goto bN
qi:
	m.StepsLeft = b - 1
	ac3 = Fn1018(m, hb)
	a = m.M
	b = m.StepsLeft
	Ia = ac3
	goto qj
qk:
	base.MemoryCopy(m, t2, hb, ha)
	goto ql
qm:
	adj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+304)))
	switch adj {
	case 0:
		nl = 8637602
		goto bP
	case 1:
		goto qn
	case 2:
		goto qo
	default:
		goto X
	}
aD:
	m.G0 = bq - -64
	goto qm
bO:
	t5 = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+52)) = t5
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(bq)+8)) = uint16(t5)
	*(*int32)(unsafe.Add(a, uint32(bq))) = t3 + -55
	*(*int32)(unsafe.Add(a, uint32(bq)+56)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(bq)+60)) = bq
	m.StepsLeft = b - 1
	Fn8515(m, t4, t3+-8, f)
	a = m.M
	b = m.StepsLeft
	Id = *(*int32)(unsafe.Add(a, uint32(f)))
	if t5 < Id {
		goto qp
	}
	adf = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.StepsLeft = b - 1
	adg = Fn8480(m, ep, adf, 0)
	a = m.M
	b = m.StepsLeft
	adh = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+4)))
	if adh != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
bQ:
	adi = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+8)))
	if adi == 0 {
		goto aD
	}
	Ig = *(*int32)(unsafe.Add(a, uint32(bq)))
	if Ig == 25542640 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn1062(m, Ig)
	a = m.M
	b = m.StepsLeft
	goto aD
qa:
	t4 = i + 319
	goto bO
qb:
	adc = *(*int32)(unsafe.Add(a, uint32(ep)+28))
	Ib = *(*int32)(unsafe.Add(a, uint32(adc)+4))
	if Ib != 0 {
		goto qq
	}
	Ic = 8637602
qr:
	t4 = Ic
	goto bO
qq:
	Ic = Ib
	goto qr
qp:
	if Id != 7 {
		goto bQ
	}
	add = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+4)))
	if add != 2 {
		goto bR
	}
	jb = *(*int32)(unsafe.Add(a, uint32(ep)+28))
	if jb == 0 {
		goto bR
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(jb)+8))
	Ie = 0
	if base.B2i32(t6 == Ie)|base.B2i32(t6 == 25542640) == Ie {
		goto qs
	}
qt:
	t7 = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	If = 0
	if base.B2i32(t7 == If)|base.B2i32(t7 == 25542640) == If {
		goto qu
	}
qv:
	if jb == 25542640 {
		goto bR
	}
	m.StepsLeft = b - 1
	Fn1062(m, jb)
	a = m.M
	b = m.StepsLeft
bR:
	ade = 0
	*(*uint8)(unsafe.Add(a, uint32(ep)+4)) = uint8(ade)
	goto bQ
qs:
	m.StepsLeft = b - 1
	Fn1062(m, t6)
	a = m.M
	b = m.StepsLeft
	goto qt
qu:
	m.StepsLeft = b - 1
	Fn1062(m, t7)
	a = m.M
	b = m.StepsLeft
	goto qv
bP:
	nm = 0
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = nm
	m.StepsLeft = b - 1
	jc = Fn1018(m, nl)
	a = m.M
	b = m.StepsLeft
	if jc == nm {
		uc = nm
		goto dE
	}
	m.StepsLeft = b - 1
	eq = Fn1023(m, aY, nl)
	a = m.M
	b = m.StepsLeft
	if eq == 0 {
		uc = nm
		goto dE
	}
	m.StepsLeft = b - 1
	Z = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto qw
	}
qx:
	Io = i + 128
	adA = *(*int32)(unsafe.Add(a, uint32(f)))
	if adA <= 0 {
		goto qy
	}
	if Z == 0 {
		goto aE
	}
	adC = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if adC == 0 {
		goto dF
	}
	Iq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if Iq == 25542640 {
		goto dF
	}
	m.StepsLeft = b - 1
	Fn1062(m, Iq)
	a = m.M
	b = m.StepsLeft
dF:
	if Z == 25542640 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
aE:
	adD = *(*int32)(unsafe.Add(a, uint32(i)+128))
	uc = base.B2i32(adD != 0)
dE:
	Ir = *(*int32)(unsafe.Add(a, uint32(f)))
	Is = 0
	if uc|base.B2i32(Is < Ir) == Is {
		goto qz
	}
	ID = Ir
qA:
	IE = 0
	if ID <= IE {
		goto qB
	}
	IH = IE
	II = aY
qC:
	jh = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if jh == 0 {
		goto dG
	}
	ad0 = int32(*(*uint8)(unsafe.Add(a, uint32(jh)+8)))
	if ad0 == 0 {
		goto dH
	}
	IJ = *(*int32)(unsafe.Add(a, uint32(jh)))
	if IJ == 25542640 {
		goto dH
	}
	m.StepsLeft = b - 1
	Fn1062(m, IJ)
	a = m.M
	b = m.StepsLeft
dH:
	if jh == 25542640 {
		goto dG
	}
	m.StepsLeft = b - 1
	Fn1062(m, jh)
	a = m.M
	b = m.StepsLeft
dG:
	uh = i + 300
	*(*int32)(unsafe.Add(a, uint32(uh))) = 25543456
	ad1 = int32(*(*uint8)(unsafe.Add(a, uint32(uh)+4)))
	if ad1 != 2 {
		goto bS
	}
	ji = *(*int32)(unsafe.Add(a, uint32(uh)+28))
	if ji == 0 {
		goto bS
	}
	ui = *(*int32)(unsafe.Add(a, uint32(ji)+8))
	IK = 0
	if base.B2i32(ui == IK)|base.B2i32(ui == 25542640) == IK {
		goto qD
	}
qE:
	uj = *(*int32)(unsafe.Add(a, uint32(ji)+4))
	IL = 0
	if base.B2i32(uj == IL)|base.B2i32(uj == 25542640) == IL {
		goto qF
	}
qG:
	if ji == 25542640 {
		goto bS
	}
	m.StepsLeft = b - 1
	Fn1062(m, ji)
	a = m.M
	b = m.StepsLeft
bS:
	if IH == 0 {
		goto dC
	}
	IM = II
	goto p3
qn:
	nl = i + 314
	goto bP
qo:
	nl = i + 323
	goto bP
qw:
	t8 = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+52)) = t8
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(Z)+8)) = uint16(t8)
	*(*int32)(unsafe.Add(a, uint32(Z))) = Z + 9
	t9 = m.G0
	cK = t9 + -64
	m.G0 = cK
	adk = *(*int32)(unsafe.Add(a, uint32(f)))
	if t8 < adk {
		goto m
	}
	Ih = 0
	if eq|base.B2i32(jc == Ih) != 0 {
		goto qH
	}
	Ii = Ih
qI:
	if Ii == 0 {
		goto qJ
	}
	if jc < 0 {
		goto qK
	}
	cL = jc
qL:
	if cL <= 0 {
		goto m
	}
	ua = *(*int32)(unsafe.Add(a, uint32(Z)))
	jd = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	Ij = ua + jd
	if Ij == eq {
		goto qM
	}
	if base.B2i32(uint32(eq) < uint32(ua))|base.B2i32(uint32(Ij) <= uint32(eq)) != 0 {
		goto dI
	}
	ado = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if cL < ado-jd {
		goto dI
	}
	ub = 0
	*(*int32)(unsafe.Add(a, uint32(cK)+60)) = ub
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(cK)+16)) = uint16(ub)
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = t9 + -47
	m.StepsLeft = b - 1
	adp = Fn8440(m, t9+-56, eq, cL, f)
	a = m.M
	b = m.StepsLeft
	adq = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	adr = *(*int32)(unsafe.Add(a, uint32(cK)+60))
	m.StepsLeft = b - 1
	ads = Fn8440(m, Z, adq, adr, f)
	a = m.M
	b = m.StepsLeft
	adt = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+16)))
	if adt == ub {
		goto m
	}
	Il = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if Il == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, Il)
	a = m.M
	b = m.StepsLeft
m:
	m.G0 = cK - -64
	goto qx
qH:
	Ii = base.B2i32(-1 <= jc)
	goto qI
qJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto m
qK:
	m.StepsLeft = b - 1
	adl = Fn1018(m, eq)
	a = m.M
	b = m.StepsLeft
	cL = adl
	goto qL
qM:
	adm = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if !(adm-jd <= cL) {
		Ik = cL + jd
		*(*int32)(unsafe.Add(a, uint32(Z)+52)) = Ik
		adn = 0
		*(*uint8)(unsafe.Add(a, uint32(Ik+ua))) = uint8(adn)
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	goto m
dI:
	Im = 0
	m.StepsLeft = b - 1
	adu = Fn8438(m, Z, cL+jd+1, Im, f)
	a = m.M
	b = m.StepsLeft
	if adu == Im {
		goto m
	}
	if cL != 0 {
		goto qN
	}
qO:
	adx = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	In = adx + cL
	*(*int32)(unsafe.Add(a, uint32(Z)+52)) = In
	ady = *(*int32)(unsafe.Add(a, uint32(Z)))
	adz = 0
	*(*uint8)(unsafe.Add(a, uint32(ady+In))) = uint8(adz)
	goto m
qN:
	adv = *(*int32)(unsafe.Add(a, uint32(Z)))
	adw = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	base.MemoryCopy(m, adv+adw, eq, cL)
	goto qO
qy:
	je = *(*int32)(unsafe.Add(a, uint32(Io)))
	if je == 0 {
		goto dJ
	}
	adB = int32(*(*uint8)(unsafe.Add(a, uint32(je)+8)))
	if adB == 0 {
		goto dK
	}
	Ip = *(*int32)(unsafe.Add(a, uint32(je)))
	if Ip == 25542640 {
		goto dK
	}
	m.StepsLeft = b - 1
	Fn1062(m, Ip)
	a = m.M
	b = m.StepsLeft
dK:
	if je == 25542640 {
		goto dJ
	}
	m.StepsLeft = b - 1
	Fn1062(m, je)
	a = m.M
	b = m.StepsLeft
dJ:
	*(*int32)(unsafe.Add(a, uint32(Io))) = Z
	if Z != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto aE
qz:
	m.StepsLeft = b - 1
	aa = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto qP
	}
qQ:
	IA = i + 128
	adU = *(*int32)(unsafe.Add(a, uint32(f)))
	if adU <= 0 {
		goto qR
	}
	if aa == 0 {
		goto aF
	}
	adW = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if adW == 0 {
		goto dL
	}
	IC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if IC == 25542640 {
		goto dL
	}
	m.StepsLeft = b - 1
	Fn1062(m, IC)
	a = m.M
	b = m.StepsLeft
dL:
	if aa == 25542640 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
aF:
	adX = *(*int32)(unsafe.Add(a, uint32(f)))
	ID = adX
	goto qA
qP:
	ud = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+52)) = ud
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(aa)+8)) = uint16(ud)
	*(*int32)(unsafe.Add(a, uint32(aa))) = aa + 9
	nn = tY - aY
	ue = m.G0
	cM = ue + -64
	m.G0 = cM
	adE = *(*int32)(unsafe.Add(a, uint32(f)))
	if ud < adE {
		goto n
	}
	It = 0
	if aY|base.B2i32(nn == It) != 0 {
		goto qS
	}
	Iu = It
qT:
	if Iu == 0 {
		goto qU
	}
	if nn < 0 {
		goto qV
	}
	cN = nn
qW:
	if cN <= 0 {
		goto n
	}
	uf = *(*int32)(unsafe.Add(a, uint32(aa)))
	jf = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	Iv = uf + jf
	if Iv == aY {
		goto qX
	}
	if base.B2i32(uint32(aY) < uint32(uf))|base.B2i32(uint32(Iv) <= uint32(aY)) != 0 {
		goto dM
	}
	adI = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if cN < adI-jf {
		goto dM
	}
	ug = 0
	*(*int32)(unsafe.Add(a, uint32(cM)+60)) = ug
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(cM)+16)) = uint16(ug)
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = ue + -47
	m.StepsLeft = b - 1
	adJ = Fn8440(m, ue+-56, aY, cN, f)
	a = m.M
	b = m.StepsLeft
	adK = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	adL = *(*int32)(unsafe.Add(a, uint32(cM)+60))
	m.StepsLeft = b - 1
	adM = Fn8440(m, aa, adK, adL, f)
	a = m.M
	b = m.StepsLeft
	adN = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+16)))
	if adN == ug {
		goto n
	}
	Ix = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	if Ix == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, Ix)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = cM - -64
	goto qQ
qS:
	Iu = base.B2i32(-1 <= nn)
	goto qT
qU:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto n
qV:
	m.StepsLeft = b - 1
	adF = Fn1018(m, aY)
	a = m.M
	b = m.StepsLeft
	cN = adF
	goto qW
qX:
	adG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if !(adG-jf <= cN) {
		Iw = cN + jf
		*(*int32)(unsafe.Add(a, uint32(aa)+52)) = Iw
		adH = 0
		*(*uint8)(unsafe.Add(a, uint32(Iw+uf))) = uint8(adH)
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	goto n
dM:
	Iy = 0
	m.StepsLeft = b - 1
	adO = Fn8438(m, aa, cN+jf+1, Iy, f)
	a = m.M
	b = m.StepsLeft
	if adO == Iy {
		goto n
	}
	if cN != 0 {
		goto qY
	}
qZ:
	adR = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	Iz = adR + cN
	*(*int32)(unsafe.Add(a, uint32(aa)+52)) = Iz
	adS = *(*int32)(unsafe.Add(a, uint32(aa)))
	adT = 0
	*(*uint8)(unsafe.Add(a, uint32(adS+Iz))) = uint8(adT)
	goto n
qY:
	adP = *(*int32)(unsafe.Add(a, uint32(aa)))
	adQ = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	base.MemoryCopy(m, adP+adQ, aY, cN)
	goto qZ
qR:
	jg = *(*int32)(unsafe.Add(a, uint32(IA)))
	if jg == 0 {
		goto dN
	}
	adV = int32(*(*uint8)(unsafe.Add(a, uint32(jg)+8)))
	if adV == 0 {
		goto dO
	}
	IB = *(*int32)(unsafe.Add(a, uint32(jg)))
	if IB == 25542640 {
		goto dO
	}
	m.StepsLeft = b - 1
	Fn1062(m, IB)
	a = m.M
	b = m.StepsLeft
dO:
	if jg == 25542640 {
		goto dN
	}
	m.StepsLeft = b - 1
	Fn1062(m, jg)
	a = m.M
	b = m.StepsLeft
dN:
	*(*int32)(unsafe.Add(a, uint32(IA))) = aa
	if aa != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto aF
qB:
	IF = *(*int32)(unsafe.Add(a, uint32(i)+128))
	IG = 0
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = IG
	adY = *(*int32)(unsafe.Add(a, uint32(IF)))
	m.StepsLeft = b - 1
	Fn8933(m, i+220, IF, f)
	a = m.M
	b = m.StepsLeft
	adZ = *(*int32)(unsafe.Add(a, uint32(f)))
	IH = base.B2i32(adZ <= IG)
	II = adY
	goto qC
qD:
	m.StepsLeft = b - 1
	Fn1062(m, ui)
	a = m.M
	b = m.StepsLeft
	goto qE
qF:
	m.StepsLeft = b - 1
	Fn1062(m, uj)
	a = m.M
	b = m.StepsLeft
	goto qG
pO:
	ad2 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	ad3 = *(*int32)(unsafe.Add(a, uint32(ad2)+8))
	m.StepsLeft = b - 1
	IQ = Fn8593(m, ad3, IP)
	a = m.M
	b = m.StepsLeft
	if IQ != 0 {
		goto px
	}
	ad4 = *(*int32)(unsafe.Add(a, uint32(f)))
	um = ad4
	goto pP
pQ:
	Ji = IR
	Jj = um
q0:
	if 0 < Jj {
		bH = s
		bI = ul
		av = i
		bJ = aw
		bK = ax
		goto g
	}
	aeg = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	switch aeg {
	case 0:
		aZ = 8637602
		goto bT
	case 1:
		goto q1
	case 2:
		goto q2
	default:
		goto X
	}
q3:
	aef = *(*int32)(unsafe.Add(a, uint32(f)))
	Ji = Jh
	Jj = aef
	goto q0
dw:
	Jg = jj + 1
	Jh = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if Jg < Jh {
		jj = Jg
		un = un + 4
		goto pR
	}
	goto q3
pS:
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(hc))))
	IU = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	if base.B2i32(uo == 0)|base.B2i32(uo != IU) != 0 {
		us = uo
		ut = IU
		goto dP
	}
	IV = 1
	up = hc + IV
	uq = jk + IV
q4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(uq))))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(up))))
	if no == 0 {
		us = no
		ut = ur
		goto dP
	}
	IW = 1
	if no == ur {
		up = up + IW
		uq = uq + IW
		goto q4
	}
	us = no
	ut = ur
dP:
	if us-ut == 0 {
		goto dw
	}
	goto pT
dx:
	I0 = *(*int32)(unsafe.Add(a, uint32(fR)+16))
	if I0 != 0 {
		goto q5
	}
q6:
	goto pU
q5:
	m.StepsLeft = b - 1
	m.T0[I0].(func(*base.Module, int32))(m, jk)
	a = m.M
	b = m.StepsLeft
	goto q6
pY:
	I8 = jl
	uL = uD
q7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aeb = *(*int32)(unsafe.Add(a, uint32(l)+28))
	I9 = aeb + uL
	Ja = 4
	aec = *(*int32)(unsafe.Add(a, uint32(I9+Ja)))
	*(*int32)(unsafe.Add(a, uint32(I9))) = aec
	Jb = 1
	Jc = I8 + Jb
	aed = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Jd = aed - Jb
	if Jc < Jd {
		I8 = Jc
		uL = uL + Ja
		goto q7
	}
	uM = Jd
	goto pZ
bT:
	m.StepsLeft = b - 1
	er = Fn1018(m, aZ)
	a = m.M
	b = m.StepsLeft
	ns = 0
	if base.B2i32(aZ&3 == ns)|base.B2i32(er == ns) == ns {
		goto q8
	}
	fS = aZ
	fT = er
	jm = base.B2i32(er != ns)
aG:
	if jm == 0 {
		goto dQ
	}
	aem = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	if base.B2i32(64 == aem)|base.B2i32(uint32(fT) < 4) == 0 {
		goto q9
	}
	Ju = fS
	uT = fT
ra:
	if uT == 0 {
		goto dQ
	}
	hd = Ju
	he = uT
al:
	nA = hd
	Jv = he
rb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aeo = int32(*(*uint8)(unsafe.Add(a, uint32(nA))))
	if 64 == aeo {
		goto rc
	}
	Jw = 1
	Jx = Jv - Jw
	if Jx != 0 {
		nA = nA + Jw
		Jv = Jx
		goto rb
	}
dQ:
	uU = 0
rd:
	if uU != 0 {
		goto re
	}
	hf = -1
rf:
	if tW|base.B2i32(1 < Ji)|base.B2i32(hf != -1) == 0 {
		bH = s
		bI = ul
		av = i
		bJ = aw
		bK = ax
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l)))
	if dr != 0 {
		goto rg
	}
	jn = 0
rh:
	uV = m.G0
	cO = uV + -64
	m.G0 = cO
	aeq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < aeq {
		goto o
	}
	Jy = 0
	if dr|base.B2i32(jn == Jy) != 0 {
		goto ri
	}
	Jz = Jy
rj:
	if Jz == 0 {
		goto rk
	}
	if jn < 0 {
		goto rl
	}
	cP = jn
rm:
	if cP <= 0 {
		goto o
	}
	uW = *(*int32)(unsafe.Add(a, uint32(h)))
	jo = *(*int32)(unsafe.Add(a, uint32(h)+52))
	JA = uW + jo
	if JA == dr {
		goto rn
	}
	if base.B2i32(uint32(dr) < uint32(uW))|base.B2i32(uint32(JA) <= uint32(dr)) != 0 {
		goto dR
	}
	aeu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cP < aeu-jo {
		goto dR
	}
	uX = 0
	*(*int32)(unsafe.Add(a, uint32(cO)+60)) = uX
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(cO)+16)) = uint16(uX)
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = uV + -47
	m.StepsLeft = b - 1
	aev = Fn8440(m, uV+-56, dr, cP, f)
	a = m.M
	b = m.StepsLeft
	aew = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	aex = *(*int32)(unsafe.Add(a, uint32(cO)+60))
	m.StepsLeft = b - 1
	aey = Fn8440(m, h, aew, aex, f)
	a = m.M
	b = m.StepsLeft
	aez = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+16)))
	if aez == uX {
		goto o
	}
	JC = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	if JC == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, JC)
	a = m.M
	b = m.StepsLeft
o:
	m.G0 = cO - -64
	JF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if JF == 0 {
		goto dS
	}
	aeG = int32(*(*uint8)(unsafe.Add(a, uint32(JF))))
	if aeG == 0 {
		goto dS
	}
	aeH = 95
	aeI = *(*int32)(unsafe.Add(a, uint32(h)+52))
	m.StepsLeft = b - 1
	aeJ = Fn8438(m, h, aeI+2, 0, f)
	a = m.M
	b = m.StepsLeft
	if aeJ != 0 {
		goto ro
	}
rp:
	ds = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ds != 0 {
		goto rq
	}
	jp = 0
rr:
	uY = m.G0
	cQ = uY + -64
	m.G0 = cQ
	aeP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < aeP {
		goto p
	}
	JH = 0
	if ds|base.B2i32(jp == JH) != 0 {
		goto rs
	}
	JI = JH
rt:
	if JI == 0 {
		goto ru
	}
	if jp < 0 {
		goto rv
	}
	cR = jp
rw:
	if cR <= 0 {
		goto p
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(h)))
	jq = *(*int32)(unsafe.Add(a, uint32(h)+52))
	JJ = uZ + jq
	if JJ == ds {
		goto rx
	}
	if base.B2i32(uint32(ds) < uint32(uZ))|base.B2i32(uint32(JJ) <= uint32(ds)) != 0 {
		goto dT
	}
	aeT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cR < aeT-jq {
		goto dT
	}
	u0 = 0
	*(*int32)(unsafe.Add(a, uint32(cQ)+60)) = u0
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(cQ)+16)) = uint16(u0)
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = uY + -47
	m.StepsLeft = b - 1
	aeU = Fn8440(m, uY+-56, ds, cR, f)
	a = m.M
	b = m.StepsLeft
	aeV = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	aeW = *(*int32)(unsafe.Add(a, uint32(cQ)+60))
	m.StepsLeft = b - 1
	aeX = Fn8440(m, h, aeV, aeW, f)
	a = m.M
	b = m.StepsLeft
	aeY = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+16)))
	if aeY == u0 {
		goto p
	}
	JL = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if JL == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, JL)
	a = m.M
	b = m.StepsLeft
p:
	m.G0 = cQ - -64
dS:
	JO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if JO == 0 {
		goto dU
	}
	ae5 = int32(*(*uint8)(unsafe.Add(a, uint32(JO))))
	if ae5 == 0 {
		goto dU
	}
	ae6 = 95
	ae7 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	m.StepsLeft = b - 1
	ae8 = Fn8438(m, h, ae7+2, 0, f)
	a = m.M
	b = m.StepsLeft
	if ae8 != 0 {
		goto ry
	}
rz:
	dt = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dt != 0 {
		goto rA
	}
	jr = 0
rB:
	u1 = m.G0
	cS = u1 + -64
	m.G0 = cS
	afe = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < afe {
		goto q
	}
	JQ = 0
	if dt|base.B2i32(jr == JQ) != 0 {
		goto rC
	}
	JR = JQ
rD:
	if JR == 0 {
		goto rE
	}
	if jr < 0 {
		goto rF
	}
	cT = jr
rG:
	if cT <= 0 {
		goto q
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(h)))
	js = *(*int32)(unsafe.Add(a, uint32(h)+52))
	JS = u2 + js
	if JS == dt {
		goto rH
	}
	if base.B2i32(uint32(dt) < uint32(u2))|base.B2i32(uint32(JS) <= uint32(dt)) != 0 {
		goto dV
	}
	afi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cT < afi-js {
		goto dV
	}
	u3 = 0
	*(*int32)(unsafe.Add(a, uint32(cS)+60)) = u3
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(cS)+16)) = uint16(u3)
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = u1 + -47
	m.StepsLeft = b - 1
	afj = Fn8440(m, u1+-56, dt, cT, f)
	a = m.M
	b = m.StepsLeft
	afk = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	afl = *(*int32)(unsafe.Add(a, uint32(cS)+60))
	m.StepsLeft = b - 1
	afm = Fn8440(m, h, afk, afl, f)
	a = m.M
	b = m.StepsLeft
	afn = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+16)))
	if afn == u3 {
		goto q
	}
	JU = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	if JU == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, JU)
	a = m.M
	b = m.StepsLeft
q:
	m.G0 = cS - -64
dU:
	afu = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if afu <= 0 {
		goto bL
	}
	JX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if JX != 0 {
		goto rI
	}
rJ:
	JY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if JY != 0 {
		goto rK
	}
rL:
	afx = 95
	afy = *(*int32)(unsafe.Add(a, uint32(h)+52))
	m.StepsLeft = b - 1
	afz = Fn8438(m, h, afy+2, 0, f)
	a = m.M
	b = m.StepsLeft
	if afz != 0 {
		goto rM
	}
bU:
	afE = m.G0
	nB = afE - 16
	m.G0 = nB
	*(*int32)(unsafe.Add(a, uint32(nB)+12)) = 4750
	afF = *(*int32)(unsafe.Add(a, uint32(f)))
	if afF <= 0 {
		goto rN
	}
rO:
	m.G0 = nB + 16
	afI = *(*int32)(unsafe.Add(a, uint32(h)+52))
	afJ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if afJ <= 0 {
		goto dv
	}
	J0 = 0
	u4 = J0
	u5 = J0
rP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	afK = 95
	afL = *(*int32)(unsafe.Add(a, uint32(h)+52))
	m.StepsLeft = b - 1
	afM = Fn8438(m, h, afL+2, 0, f)
	a = m.M
	b = m.StepsLeft
	if afM != 0 {
		goto rQ
	}
rR:
	J2 = 0
	afR = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if afR <= u4 {
		du = J2
		hg = J2
		goto dW
	}
	afS = *(*int32)(unsafe.Add(a, uint32(l)+28))
	u6 = *(*int32)(unsafe.Add(a, uint32(afS+u5)))
	if u6 == 0 {
		goto rS
	}
	m.StepsLeft = b - 1
	afT = Fn1018(m, u6)
	a = m.M
	b = m.StepsLeft
	du = u6
	hg = afT
dW:
	u7 = m.G0
	cU = u7 + -64
	m.G0 = cU
	afU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < afU {
		goto r
	}
	J4 = 0
	if du|base.B2i32(hg == J4) != 0 {
		goto rT
	}
	J5 = J4
rU:
	if J5 == 0 {
		goto rV
	}
	if hg < 0 {
		goto rW
	}
	cV = hg
rX:
	if cV <= 0 {
		goto r
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(h)))
	jt = *(*int32)(unsafe.Add(a, uint32(h)+52))
	J6 = u8 + jt
	if J6 == du {
		goto rY
	}
	if base.B2i32(uint32(du) < uint32(u8))|base.B2i32(uint32(J6) <= uint32(du)) != 0 {
		goto dX
	}
	afY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cV < afY-jt {
		goto dX
	}
	u9 = 0
	*(*int32)(unsafe.Add(a, uint32(cU)+60)) = u9
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(cU)+16)) = uint16(u9)
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = u7 + -47
	m.StepsLeft = b - 1
	afZ = Fn8440(m, u7+-56, du, cV, f)
	a = m.M
	b = m.StepsLeft
	af0 = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	af1 = *(*int32)(unsafe.Add(a, uint32(cU)+60))
	m.StepsLeft = b - 1
	af2 = Fn8440(m, h, af0, af1, f)
	a = m.M
	b = m.StepsLeft
	af3 = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+16)))
	if af3 == u9 {
		goto r
	}
	J8 = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if J8 == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, J8)
	a = m.M
	b = m.StepsLeft
r:
	m.G0 = cU - -64
	Kb = u4 + 1
	aga = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if Kb < aga {
		u4 = Kb
		u5 = u5 + 4
		goto rP
	}
	goto dv
q1:
	aZ = s + 19
	goto bT
q2:
	aeh = *(*int32)(unsafe.Add(a, uint32(s)+28))
	Jk = *(*int32)(unsafe.Add(a, uint32(aeh)+4))
	if Jk != 0 {
		goto rZ
	}
	Jl = 8637602
r0:
	aZ = Jl
	goto bT
rZ:
	Jl = Jk
	goto r0
q8:
	aei = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if aei == 64 {
		goto r1
	}
	Jm = 1
	nt = er - Jm
	uN = 0
	nu = aZ + Jm
	if base.B2i32(nu&3 == uN)|base.B2i32(nt == uN) != 0 {
		fS = nu
		fT = nt
		jm = base.B2i32(nt != uN)
		goto aG
	}
	aej = int32(*(*uint8)(unsafe.Add(a, uint32(nu))))
	if aej == 64 {
		hd = nu
		he = nt
		goto al
	}
	Jn = 2
	nv = er - Jn
	uO = 0
	nw = aZ + Jn
	if base.B2i32(nw&3 == uO)|base.B2i32(nv == uO) != 0 {
		fS = nw
		fT = nv
		jm = base.B2i32(nv != uO)
		goto aG
	}
	aek = int32(*(*uint8)(unsafe.Add(a, uint32(nw))))
	if aek == 64 {
		hd = nw
		he = nv
		goto al
	}
	uP = 3
	nx = er - uP
	uQ = 0
	ny = aZ + uP
	if base.B2i32(ny&uP == uQ)|base.B2i32(nx == uQ) != 0 {
		fS = ny
		fT = nx
		jm = base.B2i32(nx != uQ)
		goto aG
	}
	ael = int32(*(*uint8)(unsafe.Add(a, uint32(ny))))
	if ael == 64 {
		hd = ny
		he = nx
		goto al
	}
	Jo = 4
	Jp = er - Jo
	fS = aZ + Jo
	fT = Jp
	jm = base.B2i32(Jp != 0)
	goto aG
r1:
	hd = aZ
	he = er
	goto al
q9:
	nz = fS
	uR = fT
r2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aen = *(*int32)(unsafe.Add(a, uint32(nz)))
	Jq = aen ^ 1077952576
	Jr = -2139062144
	if (16843008-Jq|Jq)&Jr != Jr {
		hd = nz
		he = uR
		goto al
	}
	Js = 4
	Jt = nz + Js
	uS = uR - Js
	if 3 < uint32(uS) {
		nz = Jt
		uR = uS
		goto r2
	}
	Ju = Jt
	uT = uS
	goto ra
rc:
	uU = nA
	goto rd
re:
	hf = uU - aZ
	goto rf
rg:
	m.StepsLeft = b - 1
	aep = Fn1018(m, dr)
	a = m.M
	b = m.StepsLeft
	jn = aep
	goto rh
ri:
	Jz = base.B2i32(-1 <= jn)
	goto rj
rk:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto o
rl:
	m.StepsLeft = b - 1
	aer = Fn1018(m, dr)
	a = m.M
	b = m.StepsLeft
	cP = aer
	goto rm
rn:
	aes = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(aes-jo <= cP) {
		JB = cP + jo
		*(*int32)(unsafe.Add(a, uint32(h)+52)) = JB
		aet = 0
		*(*uint8)(unsafe.Add(a, uint32(JB+uW))) = uint8(aet)
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	goto o
dR:
	JD = 0
	m.StepsLeft = b - 1
	aeA = Fn8438(m, h, cP+jo+1, JD, f)
	a = m.M
	b = m.StepsLeft
	if aeA == JD {
		goto o
	}
	if cP != 0 {
		goto r3
	}
r4:
	aeD = *(*int32)(unsafe.Add(a, uint32(h)+52))
	JE = aeD + cP
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = JE
	aeE = *(*int32)(unsafe.Add(a, uint32(h)))
	aeF = 0
	*(*uint8)(unsafe.Add(a, uint32(aeE+JE))) = uint8(aeF)
	goto o
r3:
	aeB = *(*int32)(unsafe.Add(a, uint32(h)))
	aeC = *(*int32)(unsafe.Add(a, uint32(h)+52))
	base.MemoryCopy(m, aeB+aeC, dr, cP)
	goto r4
ro:
	JG = *(*int32)(unsafe.Add(a, uint32(h)+52))
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = JG + 1
	aeK = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(JG+aeK))) = uint8(aeH)
	aeL = *(*int32)(unsafe.Add(a, uint32(h)))
	aeM = *(*int32)(unsafe.Add(a, uint32(h)+52))
	aeN = 0
	*(*uint8)(unsafe.Add(a, uint32(aeL+aeM))) = uint8(aeN)
	goto rp
rq:
	m.StepsLeft = b - 1
	aeO = Fn1018(m, ds)
	a = m.M
	b = m.StepsLeft
	jp = aeO
	goto rr
rs:
	JI = base.B2i32(-1 <= jp)
	goto rt
ru:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto p
rv:
	m.StepsLeft = b - 1
	aeQ = Fn1018(m, ds)
	a = m.M
	b = m.StepsLeft
	cR = aeQ
	goto rw
rx:
	aeR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(aeR-jq <= cR) {
		JK = cR + jq
		*(*int32)(unsafe.Add(a, uint32(h)+52)) = JK
		aeS = 0
		*(*uint8)(unsafe.Add(a, uint32(JK+uZ))) = uint8(aeS)
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	goto p
dT:
	JM = 0
	m.StepsLeft = b - 1
	aeZ = Fn8438(m, h, cR+jq+1, JM, f)
	a = m.M
	b = m.StepsLeft
	if aeZ == JM {
		goto p
	}
	if cR != 0 {
		goto r5
	}
r6:
	ae2 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	JN = ae2 + cR
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = JN
	ae3 = *(*int32)(unsafe.Add(a, uint32(h)))
	ae4 = 0
	*(*uint8)(unsafe.Add(a, uint32(ae3+JN))) = uint8(ae4)
	goto p
r5:
	ae0 = *(*int32)(unsafe.Add(a, uint32(h)))
	ae1 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	base.MemoryCopy(m, ae0+ae1, ds, cR)
	goto r6
ry:
	JP = *(*int32)(unsafe.Add(a, uint32(h)+52))
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = JP + 1
	ae9 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(JP+ae9))) = uint8(ae6)
	afa = *(*int32)(unsafe.Add(a, uint32(h)))
	afb = *(*int32)(unsafe.Add(a, uint32(h)+52))
	afc = 0
	*(*uint8)(unsafe.Add(a, uint32(afa+afb))) = uint8(afc)
	goto rz
rA:
	m.StepsLeft = b - 1
	afd = Fn1018(m, dt)
	a = m.M
	b = m.StepsLeft
	jr = afd
	goto rB
rC:
	JR = base.B2i32(-1 <= jr)
	goto rD
rE:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto q
rF:
	m.StepsLeft = b - 1
	aff = Fn1018(m, dt)
	a = m.M
	b = m.StepsLeft
	cT = aff
	goto rG
rH:
	afg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(afg-js <= cT) {
		JT = cT + js
		*(*int32)(unsafe.Add(a, uint32(h)+52)) = JT
		afh = 0
		*(*uint8)(unsafe.Add(a, uint32(JT+u2))) = uint8(afh)
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	goto q
dV:
	JV = 0
	m.StepsLeft = b - 1
	afo = Fn8438(m, h, cT+js+1, JV, f)
	a = m.M
	b = m.StepsLeft
	if afo == JV {
		goto q
	}
	if cT != 0 {
		goto r7
	}
r8:
	afr = *(*int32)(unsafe.Add(a, uint32(h)+52))
	JW = afr + cT
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = JW
	afs = *(*int32)(unsafe.Add(a, uint32(h)))
	aft = 0
	*(*uint8)(unsafe.Add(a, uint32(afs+JW))) = uint8(aft)
	goto q
r7:
	afp = *(*int32)(unsafe.Add(a, uint32(h)))
	afq = *(*int32)(unsafe.Add(a, uint32(h)+52))
	base.MemoryCopy(m, afp+afq, dt, cT)
	goto r8
rI:
	afv = int32(*(*uint8)(unsafe.Add(a, uint32(JX))))
	if afv != 0 {
		goto bU
	}
	goto rJ
rK:
	afw = int32(*(*uint8)(unsafe.Add(a, uint32(JY))))
	if afw != 0 {
		goto bU
	}
	goto rL
rM:
	JZ = *(*int32)(unsafe.Add(a, uint32(h)+52))
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = JZ + 1
	afA = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(JZ+afA))) = uint8(afx)
	afB = *(*int32)(unsafe.Add(a, uint32(h)))
	afC = *(*int32)(unsafe.Add(a, uint32(h)+52))
	afD = 0
	*(*uint8)(unsafe.Add(a, uint32(afB+afC))) = uint8(afD)
	goto bU
rN:
	afG = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	afH = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	m.StepsLeft = b - 1
	Fn8607(m, afG, afH, 4, 4748, nB+12, 0, f)
	a = m.M
	b = m.StepsLeft
	goto rO
rQ:
	J1 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = J1 + 1
	afN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(J1+afN))) = uint8(afK)
	afO = *(*int32)(unsafe.Add(a, uint32(h)))
	afP = *(*int32)(unsafe.Add(a, uint32(h)+52))
	afQ = 0
	*(*uint8)(unsafe.Add(a, uint32(afO+afP))) = uint8(afQ)
	goto rR
rS:
	J3 = 0
	du = J3
	hg = J3
	goto dW
rT:
	J5 = base.B2i32(-1 <= hg)
	goto rU
rV:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto r
rW:
	m.StepsLeft = b - 1
	afV = Fn1018(m, du)
	a = m.M
	b = m.StepsLeft
	cV = afV
	goto rX
rY:
	afW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(afW-jt <= cV) {
		J7 = cV + jt
		*(*int32)(unsafe.Add(a, uint32(h)+52)) = J7
		afX = 0
		*(*uint8)(unsafe.Add(a, uint32(J7+u8))) = uint8(afX)
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	goto r
dX:
	J9 = 0
	m.StepsLeft = b - 1
	af4 = Fn8438(m, h, cV+jt+1, J9, f)
	a = m.M
	b = m.StepsLeft
	if af4 == J9 {
		goto r
	}
	if cV != 0 {
		goto r9
	}
sa:
	af7 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	Ka = af7 + cV
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = Ka
	af8 = *(*int32)(unsafe.Add(a, uint32(h)))
	af9 = 0
	*(*uint8)(unsafe.Add(a, uint32(af8+Ka))) = uint8(af9)
	goto r
r9:
	af5 = *(*int32)(unsafe.Add(a, uint32(h)))
	af6 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	base.MemoryCopy(m, af5+af6, du, cV)
	goto sa
pK:
	vb = va - 32
	goto pL
aj:
	KE = 0
	ag3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if KE < ag3 {
		bH = s
		bI = KE
		av = i
		bJ = aw
		bK = ax
		goto g
	}
	ag4 = base.B2i32(hf != -1)
	if hf != -1 {
		goto sb
	}
	ip = s
	Af = i
	Ag = aw
	Ah = ax
	pO = h
sc:
	TC = *(*int32)(unsafe.Add(a, uint32(pO)))
	aqy = int32(*(*uint8)(unsafe.Add(a, uint32(ip)+4)))
	switch aqy {
	case 0:
		TF = 8637602
		goto dY
	case 1:
		goto sd
	case 2:
		goto se
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
py:
	agd = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if !(agd-jv <= hh) {
		Kf = hh + jv
		*(*int32)(unsafe.Add(a, uint32(br)+52)) = Kf
		age = 0
		*(*uint8)(unsafe.Add(a, uint32(Kf+ve))) = uint8(age)
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	goto M
ds:
	Kh = 0
	m.StepsLeft = b - 1
	agl = Fn8438(m, br, jv+5, Kh, f)
	a = m.M
	b = m.StepsLeft
	if agl == Kh {
		goto M
	}
	agm = *(*int32)(unsafe.Add(a, uint32(br)))
	agn = *(*int32)(unsafe.Add(a, uint32(br)+52))
	base.MemoryCopy(m, agm+agn, ju, hh)
	ago = *(*int32)(unsafe.Add(a, uint32(br)+52))
	Ki = ago + hh
	*(*int32)(unsafe.Add(a, uint32(br)+52)) = Ki
	agp = *(*int32)(unsafe.Add(a, uint32(br)))
	agq = 0
	*(*uint8)(unsafe.Add(a, uint32(agp+Ki))) = uint8(agq)
	goto M
pz:
	m.StepsLeft = b - 1
	agr = Fn1018(m, dv)
	a = m.M
	b = m.StepsLeft
	jw = agr
	goto pA
pB:
	Kk = base.B2i32(-1 <= jw)
	goto pC
pD:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto l
pE:
	m.StepsLeft = b - 1
	agt = Fn1018(m, dv)
	a = m.M
	b = m.StepsLeft
	cY = agt
	goto pF
pG:
	agu = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if !(agu-jx <= cY) {
		Km = cY + jx
		*(*int32)(unsafe.Add(a, uint32(bs)+52)) = Km
		agv = 0
		*(*uint8)(unsafe.Add(a, uint32(Km+vh))) = uint8(agv)
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	goto l
dt:
	Ko = 0
	m.StepsLeft = b - 1
	agC = Fn8438(m, bs, cY+jx+1, Ko, f)
	a = m.M
	b = m.StepsLeft
	if agC == Ko {
		goto l
	}
	if cY != 0 {
		goto sf
	}
sg:
	agF = *(*int32)(unsafe.Add(a, uint32(bs)+52))
	Kp = agF + cY
	*(*int32)(unsafe.Add(a, uint32(bs)+52)) = Kp
	agG = *(*int32)(unsafe.Add(a, uint32(bs)))
	agH = 0
	*(*uint8)(unsafe.Add(a, uint32(agG+Kp))) = uint8(agH)
	goto l
sf:
	agD = *(*int32)(unsafe.Add(a, uint32(bs)))
	agE = *(*int32)(unsafe.Add(a, uint32(bs)+52))
	base.MemoryCopy(m, agD+agE, dv, cY)
	goto sg
dZ:
	es = Kt + 1
	m.StepsLeft = b - 1
	nD = Fn1018(m, es)
	a = m.M
	b = m.StepsLeft
	vk = m.G0
	cZ = vk + -64
	m.G0 = cZ
	agL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < agL {
		goto s
	}
	Ku = 0
	if es|base.B2i32(nD == Ku) != 0 {
		goto sh
	}
	Kv = Ku
si:
	if Kv == 0 {
		goto sj
	}
	if nD < 0 {
		goto sk
	}
	c0 = nD
sl:
	if c0 <= 0 {
		goto s
	}
	vl = *(*int32)(unsafe.Add(a, uint32(h)))
	jy = *(*int32)(unsafe.Add(a, uint32(h)+52))
	Kw = vl + jy
	if Kw == es {
		goto sm
	}
	if base.B2i32(uint32(es) < uint32(vl))|base.B2i32(uint32(Kw) <= uint32(es)) != 0 {
		goto d0
	}
	agP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if c0 < agP-jy {
		goto d0
	}
	vm = 0
	*(*int32)(unsafe.Add(a, uint32(cZ)+60)) = vm
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(cZ)+16)) = uint16(vm)
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = vk + -47
	m.StepsLeft = b - 1
	agQ = Fn8440(m, vk+-56, es, c0, f)
	a = m.M
	b = m.StepsLeft
	agR = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	agS = *(*int32)(unsafe.Add(a, uint32(cZ)+60))
	m.StepsLeft = b - 1
	agT = Fn8440(m, h, agR, agS, f)
	a = m.M
	b = m.StepsLeft
	agU = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+16)))
	if agU == vm {
		goto s
	}
	Ky = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	if Ky == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, Ky)
	a = m.M
	b = m.StepsLeft
s:
	m.G0 = cZ - -64
	*(*int32)(unsafe.Add(a, uint32(hi))) = 25543456
	ag1 = int32(*(*uint8)(unsafe.Add(a, uint32(hi)+4)))
	if ag1 != 2 {
		goto bV
	}
	jz = *(*int32)(unsafe.Add(a, uint32(hi)+28))
	if jz == 0 {
		goto bV
	}
	vn = *(*int32)(unsafe.Add(a, uint32(jz)+8))
	KB = 0
	if base.B2i32(vn == KB)|base.B2i32(vn == 25542640) == KB {
		goto sn
	}
so:
	vo = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	KC = 0
	if base.B2i32(vo == KC)|base.B2i32(vo == 25542640) == KC {
		goto sp
	}
sq:
	if jz == 25542640 {
		goto bV
	}
	m.StepsLeft = b - 1
	Fn1062(m, jz)
	a = m.M
	b = m.StepsLeft
bV:
	ag2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+308)))
	if ag2 == 0 {
		goto aj
	}
	KD = *(*int32)(unsafe.Add(a, uint32(i)+300))
	if KD == 25542640 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn1062(m, KD)
	a = m.M
	b = m.StepsLeft
	goto aj
du:
	Kt = Ks
	goto dZ
pH:
	Ks = hi + 19
	goto du
pI:
	agK = *(*int32)(unsafe.Add(a, uint32(hi)+28))
	Kq = *(*int32)(unsafe.Add(a, uint32(agK)+4))
	if Kq != 0 {
		goto sr
	}
	Kr = 8637602
ss:
	Kt = Kr
	goto dZ
sr:
	Kr = Kq
	goto ss
sh:
	Kv = base.B2i32(-1 <= nD)
	goto si
sj:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto s
sk:
	m.StepsLeft = b - 1
	agM = Fn1018(m, es)
	a = m.M
	b = m.StepsLeft
	c0 = agM
	goto sl
sm:
	agN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(agN-jy <= c0) {
		Kx = c0 + jy
		*(*int32)(unsafe.Add(a, uint32(h)+52)) = Kx
		agO = 0
		*(*uint8)(unsafe.Add(a, uint32(Kx+vl))) = uint8(agO)
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	goto s
d0:
	Kz = 0
	m.StepsLeft = b - 1
	agV = Fn8438(m, h, c0+jy+1, Kz, f)
	a = m.M
	b = m.StepsLeft
	if agV == Kz {
		goto s
	}
	if c0 != 0 {
		goto st
	}
su:
	agY = *(*int32)(unsafe.Add(a, uint32(h)+52))
	KA = agY + c0
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = KA
	agZ = *(*int32)(unsafe.Add(a, uint32(h)))
	ag0 = 0
	*(*uint8)(unsafe.Add(a, uint32(agZ+KA))) = uint8(ag0)
	goto s
st:
	agW = *(*int32)(unsafe.Add(a, uint32(h)))
	agX = *(*int32)(unsafe.Add(a, uint32(h)+52))
	base.MemoryCopy(m, agW+agX, es, c0)
	goto su
sn:
	m.StepsLeft = b - 1
	Fn1062(m, vn)
	a = m.M
	b = m.StepsLeft
	goto so
sp:
	m.StepsLeft = b - 1
	Fn1062(m, vo)
	a = m.M
	b = m.StepsLeft
	goto sq
sv:
	aqB = *(*int32)(unsafe.Add(a, uint32(pC)))
	aqC = *(*int32)(unsafe.Add(a, uint32(aqB)+4))
	m.StepsLeft = b - 1
	m.T0[aqC].(func(*base.Module, int32))(m, pC)
	a = m.M
	b = m.StepsLeft
	Aq = ig + 184
	*(*int32)(unsafe.Add(a, uint32(Aq))) = 25543456
	aqD = int32(*(*uint8)(unsafe.Add(a, uint32(Aq)+4)))
	if aqD != 2 {
		goto bW
	}
	kP = *(*int32)(unsafe.Add(a, uint32(Aq)+28))
	if kP == 0 {
		goto bW
	}
	Ar = *(*int32)(unsafe.Add(a, uint32(kP)+8))
	TJ = 0
	if base.B2i32(Ar == TJ)|base.B2i32(Ar == 25542640) == TJ {
		goto sw
	}
sx:
	As = *(*int32)(unsafe.Add(a, uint32(kP)+4))
	TK = 0
	if base.B2i32(As == TK)|base.B2i32(As == 25542640) == TK {
		goto sy
	}
sz:
	if kP == 25542640 {
		goto bW
	}
	m.StepsLeft = b - 1
	Fn1062(m, kP)
	a = m.M
	b = m.StepsLeft
bW:
	bH = zR
	bI = 0
	av = ig
	bJ = zS
	bK = zT
	goto g
sb:
	nE = hf + aZ
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+188)) = uint8(dw)
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = 25543456
	m.StepsLeft = b - 1
	Fn8478(m, i+188, g4)
	a = m.M
	b = m.StepsLeft
	ag5 = m.G0
	ak = ag5 - 80
	m.G0 = ak
	ag6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if dw < ag6 {
		a0 = dw
		goto O
	}
	ag7 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	switch ag7 {
	case 0:
		a0 = dw
		goto O
	case 1:
		goto sA
	case 2:
		goto sB
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	Ac = pN + 184
	*(*int32)(unsafe.Add(a, uint32(Ac))) = 25543456
	aqw = int32(*(*uint8)(unsafe.Add(a, uint32(Ac)+4)))
	if aqw != 2 {
		goto bX
	}
	kO = *(*int32)(unsafe.Add(a, uint32(Ac)+28))
	if kO == 0 {
		goto bX
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(kO)+8))
	Tz = 0
	if base.B2i32(Ad == Tz)|base.B2i32(Ad == 25542640) == Tz {
		goto sC
	}
sD:
	Ae = *(*int32)(unsafe.Add(a, uint32(kO)+4))
	TA = 0
	if base.B2i32(Ae == TA)|base.B2i32(Ae == 25542640) == TA {
		goto sE
	}
sF:
	if kO == 25542640 {
		goto bX
	}
	m.StepsLeft = b - 1
	Fn1062(m, kO)
	a = m.M
	b = m.StepsLeft
bX:
	TB = 0
	aqx = *(*int32)(unsafe.Add(a, uint32(Tx)))
	if TB < aqx {
		bH = z9
		bI = TB
		av = pN
		bJ = Aa
		bK = Ab
		goto g
	}
	ip = z9
	Af = pN
	Ag = Aa
	Ah = Ab
	pO = Ty
	goto sc
d2:
	aqu = *(*int32)(unsafe.Add(a, uint32(z8)))
	aqv = *(*int32)(unsafe.Add(a, uint32(aqu)+4))
	m.StepsLeft = b - 1
	m.T0[aqv].(func(*base.Module, int32))(m, z8)
	a = m.M
	b = m.StepsLeft
	z9 = Tr
	pN = Ts
	Tx = Tt
	Aa = Tu
	Ab = Tv
	Ty = Tw
	goto d1
am:
	m.StepsLeft = b - 1
	pM = Fn1018(m, bG)
	a = m.M
	b = m.StepsLeft
	z5 = m.G0
	dh = z5 + -64
	m.G0 = dh
	aqe = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 0 < aqe {
		goto t
	}
	Tk = 0
	if bG|base.B2i32(pM == Tk) != 0 {
		goto sG
	}
	Tl = Tk
sH:
	if Tl == 0 {
		goto sI
	}
	if pM < 0 {
		goto sJ
	}
	di = pM
sK:
	if di <= 0 {
		goto t
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(au)))
	kN = *(*int32)(unsafe.Add(a, uint32(au)+52))
	Tm = z6 + kN
	if Tm == bG {
		goto sL
	}
	if base.B2i32(uint32(bG) < uint32(z6))|base.B2i32(uint32(Tm) <= uint32(bG)) != 0 {
		goto d3
	}
	aqi = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if di < aqi-kN {
		goto d3
	}
	z7 = 0
	*(*int32)(unsafe.Add(a, uint32(dh)+60)) = z7
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(dh)+16)) = uint16(z7)
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = z5 + -47
	m.StepsLeft = b - 1
	aqj = Fn8440(m, z5+-56, bG, di, bF)
	a = m.M
	b = m.StepsLeft
	aqk = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	aql = *(*int32)(unsafe.Add(a, uint32(dh)+60))
	m.StepsLeft = b - 1
	aqm = Fn8440(m, au, aqk, aql, bF)
	a = m.M
	b = m.StepsLeft
	aqn = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+16)))
	if aqn == z7 {
		goto t
	}
	To = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	if To == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, To)
	a = m.M
	b = m.StepsLeft
t:
	m.G0 = dh - -64
	if in == 0 {
		z9 = ik
		pN = il
		Tx = bF
		Aa = im
		Ab = io
		Ty = au
		goto d1
	}
	Tr = ik
	Ts = il
	Tt = bF
	Tu = im
	z8 = in
	Tv = io
	Tw = au
	goto d2
sM:
	if a0 == 0 {
		ik = s
		il = i
		bF = f
		im = aw
		bG = nE
		in = a0
		io = ax
		au = h
		goto am
	}
	ahg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < ahg {
		ik = s
		il = i
		bF = f
		im = aw
		bG = nE
		in = a0
		io = ax
		au = h
		goto am
	}
	KN = 0
	ahh = *(*int32)(unsafe.Add(a, uint32(a0)))
	ahi = *(*int32)(unsafe.Add(a, uint32(ahh)+20))
	m.StepsLeft = b - 1
	KO = m.T0[ahi].(func(*base.Module, int32, int32, int32) int32)(m, a0, KN, f)
	a = m.M
	b = m.StepsLeft
	if KO == KN {
		ik = s
		il = i
		bF = f
		im = aw
		bG = nE
		in = a0
		io = ax
		au = h
		goto am
	}
	if hf != -1 {
		goto sN
	}
	KP = 0
sO:
	E = s
	q = i
	k = f
	z = KO
	Q = aw
	F = l
	R = 0
	S = KP
	G = s + 19
	T = a0
	H = g4
	U = ax
	V = h
	I = i + 137
	J = i + 309
sP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if hk != 115 {
		goto sQ
	}
	KQ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if KQ != 100 {
		goto sR
	}
	ahj = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	vr = 0 - ahj
d4:
	if vr == 0 {
		goto d5
	}
	KR = 114
	if hk != KR {
		vs = KR - hk
		goto d6
	}
	KS = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if KS != 103 {
		goto sS
	}
	ahk = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	vs = 0 - ahk
d6:
	if vs == 0 {
		goto d5
	}
	if hk != 116 {
		goto sT
	}
	ahl = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	KT = ahl
sU:
	if KT != 0 {
		kI = E
		gR = q
		ih = k
		kJ = Q
		SY = F
		zU = R
		zV = S
		SZ = G
		gS = T
		S0 = H
		kK = U
		kL = V
		S1 = I
		S2 = J
		goto d7
	}
d5:
	m.StepsLeft = b - 1
	ahm = Fn1018(m, z)
	a = m.M
	b = m.StepsLeft
	vt = 0
	*(*int32)(unsafe.Add(a, uint32(q)+352)) = vt
	*(*int32)(unsafe.Add(a, uint32(q)+304)) = 40
	*(*int32)(unsafe.Add(a, uint32(q)+300)) = J
	*(*uint16)(unsafe.Add(a, uint32(q)+308)) = uint16(vt)
	ahn = *(*int32)(unsafe.Add(a, uint32(k)))
	if vt < ahn {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(q)+408)) = 25543192
	*(*int32)(unsafe.Add(a, uint32(q)+412)) = q + 300
	aho = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	switch aho {
	case 0:
		goto bY
	case 1:
		KW = G
		goto d8
	case 2:
		goto sV
	default:
		goto X
	}
O:
	m.G0 = ak + 80
	goto sM
d9:
	m.StepsLeft = b - 1
	vq = Fn1013(m, vp, 64)
	a = m.M
	b = m.StepsLeft
	if vq == 0 {
		a0 = dw
		goto O
	}
	m.StepsLeft = b - 1
	ag9 = Fn1013(m, vp, 61)
	a = m.M
	b = m.StepsLeft
	if uint32(vq) < uint32(ag9) {
		goto sW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	a0 = dw
	goto O
sB:
	ag8 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	KF = *(*int32)(unsafe.Add(a, uint32(ag8)+4))
	if KF != 0 {
		goto sX
	}
	KG = 8637602
sY:
	vp = KG
	goto d9
sA:
	vp = s + 19
	goto d9
sX:
	KG = KF
	goto sY
sW:
	KH = vq + 1
	m.StepsLeft = b - 1
	aha = Fn1018(m, KH)
	a = m.M
	b = m.StepsLeft
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+60)) = nF
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ak + 17
	*(*uint16)(unsafe.Add(a, uint32(ak)+16)) = uint16(nF)
	*(*int32)(unsafe.Add(a, uint32(ak)+64)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = ak + 8
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = aha
	*(*int32)(unsafe.Add(a, uint32(ak)+72)) = KH
	aqT = *(*int64)(unsafe.Add(a, uint32(ak)+72))
	*(*int64)(unsafe.Add(a, uint32(ak))) = aqT
	m.StepsLeft = b - 1
	Fn8627(m, ak, ak - -64, nF, f)
	a = m.M
	b = m.StepsLeft
	ahb = *(*int32)(unsafe.Add(a, uint32(f)))
	if nF < ahb {
		hj = dw
		goto bZ
	}
	et = *(*int32)(unsafe.Add(a, uint32(ak)+60))
	if et == 0 {
		hj = dw
		goto bZ
	}
	m.StepsLeft = b - 1
	bt = Fn1061(m, 120)
	a = m.M
	b = m.StepsLeft
	if bt != 0 {
		goto sZ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	hj = dw
bZ:
	ahf = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	if ahf == 0 {
		a0 = hj
		goto O
	}
	KM = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if KM == 25542640 {
		a0 = hj
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, KM)
	a = m.M
	b = m.StepsLeft
	a0 = hj
	goto O
sZ:
	KI = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	ahc = 2
	*(*uint16)(unsafe.Add(a, uint32(bt)+8)) = uint16(ahc)
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = 25837860
	KJ = 0
	*(*int32)(unsafe.Add(a, uint32(bt)+116)) = KJ
	*(*int32)(unsafe.Add(a, uint32(bt)+112)) = et
	*(*int64)(unsafe.Add(a, uint32(bt)+104)) = 32
	*(*int32)(unsafe.Add(a, uint32(bt))) = 25544196
	*(*int32)(unsafe.Add(a, uint32(bt)+100)) = bt + 68
	if et == KJ {
		goto aH
	}
	ahd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < ahd {
		goto aH
	}
	KK = 0
	if KK <= et {
		goto s0
	}
	KL = KK
s1:
	if KL == 0 {
		goto s2
	}
	m.StepsLeft = b - 1
	jA = Fn1061(m, et+1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bt)+108)) = jA
	if jA == 0 {
		goto s3
	}
	if et != 0 {
		goto s4
	}
s5:
	*(*int32)(unsafe.Add(a, uint32(bt)+116)) = jA
	ahe = 0
	*(*uint8)(unsafe.Add(a, uint32(et+jA))) = uint8(ahe)
aH:
	hj = bt
	goto bZ
s0:
	KL = KI
	goto s1
s2:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto aH
s3:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto aH
s4:
	base.MemoryCopy(m, jA, KI, et)
	goto s5
sN:
	KP = nE
	goto sO
s6:
	if zU == 0 {
		ik = kI
		il = gR
		bF = ih
		im = kJ
		bG = zV
		in = gS
		io = kK
		au = kL
		goto am
	}
	S4 = gR + 184
	ap5 = int32(*(*uint8)(unsafe.Add(a, uint32(S4)+4)))
	switch ap5 {
	case 0:
		S7 = 8637602
		goto ea
	case 1:
		goto s7
	case 2:
		goto s8
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	ap3 = *(*int32)(unsafe.Add(a, uint32(gS)))
	ap4 = *(*int32)(unsafe.Add(a, uint32(ap3)+20))
	m.StepsLeft = b - 1
	S3 = m.T0[ap4].(func(*base.Module, int32, int32, int32) int32)(m, gS, 0, ih)
	a = m.M
	b = m.StepsLeft
	if S3 != 0 {
		E = kI
		q = gR
		k = ih
		z = S3
		Q = kJ
		F = SY
		R = zU
		S = zV
		G = SZ
		T = gS
		H = S0
		U = kK
		V = kL
		I = S1
		J = S2
		goto sP
	}
	goto s6
sQ:
	vr = 115 - hk
	goto d4
sR:
	vr = 100 - KQ
	goto d4
sS:
	vs = 103 - KS
	goto d6
sT:
	KT = 116 - hk
	goto sU
eb:
	ap2 = int32(*(*uint8)(unsafe.Add(a, uint32(ig)+308)))
	if ap2 == 0 {
		goto ec
	}
	SX = *(*int32)(unsafe.Add(a, uint32(ig)+300))
	if SX == 25542640 {
		goto ec
	}
	m.StepsLeft = b - 1
	Fn1062(m, SX)
	a = m.M
	b = m.StepsLeft
ec:
	switch SW {
	case 0, 6:
		kI = zR
		gR = ig
		ih = SN
		kJ = zS
		SY = SO
		zU = SP
		zV = SQ
		SZ = SR
		gS = pC
		S0 = SS
		kK = zT
		kL = ST
		S1 = SU
		S2 = SV
		goto d7
	default:
		goto sv
	}
s9:
	KX = 0
	*(*int32)(unsafe.Add(a, uint32(q)+180)) = KX
	*(*int32)(unsafe.Add(a, uint32(q)+132)) = 40
	*(*int32)(unsafe.Add(a, uint32(q)+128)) = I
	*(*uint16)(unsafe.Add(a, uint32(q)+136)) = uint16(KX)
	m.StepsLeft = b - 1
	ahr = Fn1018(m, z)
	a = m.M
	b = m.StepsLeft
	if ahr == 2 {
		goto ta
	}
	Lc = q + 300
	ah = q + 128
	jF = 0
	ah3 = m.G0
	j = ah3 - 176
	m.G0 = j
	ah4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if jF < ah4 {
		pl = E
		pm = q
		pn = k
		zA = z
		zB = j
		po = Q
		pp = F
		pq = R
		pr = S
		ps = G
		pt = T
		pu = H
		pv = U
		pw = V
		px = I
		py = J
		zC = jF
		goto ed
	}
	ah5 = *(*int32)(unsafe.Add(a, uint32(Lc)+52))
	hm = *(*int32)(unsafe.Add(a, uint32(Lc)))
	m.StepsLeft = b - 1
	Ld = Fn1013(m, hm, 45)
	a = m.M
	b = m.StepsLeft
	if Ld != 0 {
		goto tb
	}
	jG = hm
tc:
	Lh = 0
	m.StepsLeft = b - 1
	ah9 = Fn1018(m, jG)
	a = m.M
	b = m.StepsLeft
	if ah9 != 2 {
		W = Lh
		goto b0
	}
	aia = int32(*(*uint8)(unsafe.Add(a, uint32(jG))))
	if uint32((aia&223-91)&255) < 230 {
		W = Lh
		goto b0
	}
	aib = int32(*(*uint8)(unsafe.Add(a, uint32(jG)+1)))
	if uint32((aib-48)&255) < 10 {
		goto td
	}
	Li = 0
te:
	W = Li
b0:
	if W == hm {
		dG = E
		dH = q
		A = k
		dI = z
		p = j
		dJ = Q
		gz = W
		dK = F
		dL = R
		dM = S
		dN = G
		n = ah
		dO = T
		dP = H
		dQ = U
		dR = V
		dS = I
		dT = J
		goto an
	}
	if W != 0 {
		goto tf
	}
	vF = ah5
tg:
	if vF <= 0 {
		dG = E
		dH = q
		A = k
		dI = z
		p = j
		dJ = Q
		gz = W
		dK = F
		dL = R
		dM = S
		dN = G
		n = ah
		dO = T
		dP = H
		dQ = U
		dR = V
		dS = I
		dT = J
		goto an
	}
	pZ = 0
	*(*int64)(unsafe.Add(a, uint32(j)+68)) = pZ
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 25544324
	*(*int64)(unsafe.Add(a, uint32(j)+44)) = pZ
	*(*int64)(unsafe.Add(a, uint32(j)+52)) = pZ
	*(*int64)(unsafe.Add(a, uint32(j)+58)) = pZ
	*(*int32)(unsafe.Add(a, uint32(j)+116)) = vF
	*(*int32)(unsafe.Add(a, uint32(j)+112)) = hm
	aqV = *(*int64)(unsafe.Add(a, uint32(j)+112))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aqV
	Lj = j + 16
	aic = m.G0
	aG = aic - 80
	m.G0 = aG
	c4 = j + 120
	Lk = 0
	*(*uint8)(unsafe.Add(a, uint32(c4)+4)) = uint8(Lk)
	*(*int32)(unsafe.Add(a, uint32(c4))) = 25543456
	nG = j + 44
	aid = *(*int32)(unsafe.Add(a, uint32(nG)))
	if Lk < aid {
		goto b1
	}
	vG = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+64)) = vG
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = 40
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aG + 21
	*(*uint16)(unsafe.Add(a, uint32(aG)+20)) = uint16(vG)
	Ll = *(*int32)(unsafe.Add(a, uint32(Lj)+4))
	aie = *(*int32)(unsafe.Add(a, uint32(Lj)))
	*(*int32)(unsafe.Add(a, uint32(aG)+72)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(aG)+76)) = aG + 12
	m.StepsLeft = b - 1
	Fn8663(m, aie, Ll, aG+72, aG+68, nG)
	a = m.M
	b = m.StepsLeft
	aif = *(*int32)(unsafe.Add(a, uint32(nG)))
	if vG < aif {
		goto ee
	}
	aig = *(*int32)(unsafe.Add(a, uint32(aG)+68))
	if Ll == aig {
		goto th
	}
ti:
	*(*int32)(unsafe.Add(a, uint32(nG))) = 1
ee:
	aio = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+20)))
	if aio == 0 {
		goto b1
	}
	Lq = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if Lq == 25542640 {
		goto b1
	}
	m.StepsLeft = b - 1
	Fn1062(m, Lq)
	a = m.M
	b = m.StepsLeft
b1:
	m.G0 = aG + 80
	aip = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if aip <= 0 {
		goto tj
	}
tk:
	*(*int32)(unsafe.Add(a, uint32(j)+120)) = 25543456
	ai1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+124)))
	if ai1 != 2 {
		goto b2
	}
	jM = *(*int32)(unsafe.Add(a, uint32(j)+148))
	if jM == 0 {
		goto b2
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(jM)+8))
	LY = 0
	if base.B2i32(vZ == LY)|base.B2i32(vZ == 25542640) == LY {
		goto tl
	}
tm:
	v0 = *(*int32)(unsafe.Add(a, uint32(jM)+4))
	LZ = 0
	if base.B2i32(v0 == LZ)|base.B2i32(v0 == 25542640) == LZ {
		goto tn
	}
to:
	if jM == 25542640 {
		goto b2
	}
	m.StepsLeft = b - 1
	Fn1062(m, jM)
	a = m.M
	b = m.StepsLeft
b2:
	m.StepsLeft = b - 1
	Fn8514(m, j+76, j+40, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 25544324
	nU = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if nU == 0 {
		goto ef
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(nU)))
	L0 = 0
	if base.B2i32(v1 == L0)|base.B2i32(v1 == 25542640) == L0 {
		goto tp
	}
tq:
	if nU == 25542640 {
		goto ef
	}
	m.StepsLeft = b - 1
	Fn1062(m, nU)
	a = m.M
	b = m.StepsLeft
ef:
	v2 = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if v2 != 0 {
		goto tr
	}
ts:
	ai4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if ai4 <= 0 {
		goto tt
	}
tu:
	L3 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+172)) = L3
	*(*int32)(unsafe.Add(a, uint32(j)+124)) = 40
	*(*uint16)(unsafe.Add(a, uint32(j)+128)) = uint16(L3)
	L5 = j + 129
	*(*int32)(unsafe.Add(a, uint32(j)+120)) = L5
	cd = E
	ce = q
	bB = k
	cf = z
	X = j
	cg = Q
	h9 = L5
	gy = W
	ch = F
	ci = R
	cj = S
	ck = G
	ay = ah
	cl = T
	cm = H
	cn = U
	co = V
	cp = I
	cq = J
b3:
	aor = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	if aor == 0 {
		goto eg
	}
	Rl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if Rl == 25542640 {
		goto eg
	}
	m.StepsLeft = b - 1
	Fn1062(m, Rl)
	a = m.M
	b = m.StepsLeft
eg:
	yR = *(*int32)(unsafe.Add(a, uint32(X)+124))
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = yR
	Rm = int32(*(*uint8)(unsafe.Add(a, uint32(X)+128)))
	*(*uint8)(unsafe.Add(a, uint32(ay)+8)) = uint8(Rm)
	yS = *(*int32)(unsafe.Add(a, uint32(X)+120))
	if h9 != yS {
		goto tv
	}
	Ro = ay + 9
	*(*int32)(unsafe.Add(a, uint32(ay))) = Ro
	if yR != 0 {
		goto tw
	}
tx:
	aot = *(*int32)(unsafe.Add(a, uint32(X)+172))
	*(*int32)(unsafe.Add(a, uint32(ay)+52)) = aot
	Rp = 0
	*(*int32)(unsafe.Add(a, uint32(X)+172)) = Rp
	if Rm == Rp {
		goto eh
	}
	m.StepsLeft = b - 1
	Fn1062(m, yS)
	a = m.M
	b = m.StepsLeft
eh:
	aou = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 0 < aou {
		goto ty
	}
	Rq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if Rq != 0 {
		goto tz
	}
tA:
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = 25543456
	aov = int32(*(*uint8)(unsafe.Add(a, uint32(X)+80)))
	if aov != 2 {
		dG = cd
		dH = ce
		A = bB
		dI = cf
		p = X
		dJ = cg
		gz = gy
		dK = ch
		dL = ci
		dM = cj
		dN = ck
		n = ay
		dO = cl
		dP = cm
		dQ = cn
		dR = co
		dS = cp
		dT = cq
		goto an
	}
	ky = *(*int32)(unsafe.Add(a, uint32(X)+104))
	if ky == 0 {
		dG = cd
		dH = ce
		A = bB
		dI = cf
		p = X
		dJ = cg
		gz = gy
		dK = ch
		dL = ci
		dM = cj
		dN = ck
		n = ay
		dO = cl
		dP = cm
		dQ = cn
		dR = co
		dS = cp
		dT = cq
		goto an
	}
	yV = *(*int32)(unsafe.Add(a, uint32(ky)+8))
	Rr = 0
	if base.B2i32(yV == Rr)|base.B2i32(yV == 25542640) == Rr {
		goto tB
	}
tC:
	yW = *(*int32)(unsafe.Add(a, uint32(ky)+4))
	Rs = 0
	if base.B2i32(yW == Rs)|base.B2i32(yW == 25542640) == Rs {
		goto tD
	}
tE:
	if ky == 25542640 {
		dG = cd
		dH = ce
		A = bB
		dI = cf
		p = X
		dJ = cg
		gz = gy
		dK = ch
		dL = ci
		dM = cj
		dN = ck
		n = ay
		dO = cl
		dP = cm
		dQ = cn
		dR = co
		dS = cp
		dT = cq
		goto an
	}
	m.StepsLeft = b - 1
	Fn1062(m, ky)
	a = m.M
	b = m.StepsLeft
	dG = cd
	dH = ce
	A = bB
	dI = cf
	p = X
	dJ = cg
	gz = gy
	dK = ch
	dL = ci
	dM = cj
	dN = ck
	n = ay
	dO = cl
	dP = cm
	dQ = cn
	dR = co
	dS = cp
	dT = cq
an:
	Rt = *(*int32)(unsafe.Add(a, uint32(A)))
	if gz != 0 {
		goto tF
	}
	Sm = Rt
tG:
	pl = dG
	pm = dH
	pn = A
	zA = dI
	zB = p
	po = dJ
	pp = dK
	pq = dL
	pr = dM
	ps = dN
	pt = dO
	pu = dP
	pv = dQ
	pw = dR
	px = dS
	py = dT
	zC = base.B2i32(Sm <= 0)
ed:
	m.G0 = zB + 176
	if zC == 0 {
		zF = pl
		kH = pm
		pB = pn
		zG = po
		zH = pp
		zI = pq
		zJ = pr
		zK = ps
		zL = pt
		zM = pu
		zN = pv
		zO = pw
		zP = px
		zQ = py
		goto ei
	}
	Sy = pl
	pz = pm
	zD = pn
	pA = zA
	Sz = po
	SA = pp
	SB = pq
	SC = pr
	SD = ps
	SE = pt
	SF = pu
	SG = pv
	SH = pw
	SI = px
	SJ = py
tH:
	zE = *(*int32)(unsafe.Add(a, uint32(pz)+128))
	apX = m.G0
	bD = apX - 32
	m.G0 = bD
	*(*int32)(unsafe.Add(a, uint32(bD)+24)) = pA
	if pA != 0 {
		goto tI
	}
	SK = 0
tJ:
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = zE
	*(*int32)(unsafe.Add(a, uint32(bD)+28)) = SK
	if zE != 0 {
		goto tK
	}
	SL = 0
tL:
	*(*int32)(unsafe.Add(a, uint32(bD)+20)) = SL
	arh = *(*int64)(unsafe.Add(a, uint32(bD)+24))
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = arh
	ari = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	*(*int64)(unsafe.Add(a, uint32(bD))) = ari
	m.StepsLeft = b - 1
	Fn8497(m, pz+184, bD+8, bD, zD)
	a = m.M
	b = m.StepsLeft
	m.G0 = bD + 32
	zF = Sy
	kH = pz
	pB = zD
	zG = Sz
	zH = SA
	zI = SB + 1
	zJ = SC
	zK = SD
	zL = SE
	zM = SF
	zN = SG
	zO = SH
	zP = SI
	zQ = SJ
ei:
	ap0 = *(*int32)(unsafe.Add(a, uint32(pB)))
	ap1 = int32(*(*uint8)(unsafe.Add(a, uint32(kH)+136)))
	if ap1 == 0 {
		goto ej
	}
	SM = *(*int32)(unsafe.Add(a, uint32(kH)+128))
	if SM == 25542640 {
		goto ej
	}
	m.StepsLeft = b - 1
	Fn1062(m, SM)
	a = m.M
	b = m.StepsLeft
ej:
	zR = zF
	ig = kH
	SN = pB
	zS = zG
	SO = zH
	SP = zI
	SQ = zJ
	SR = zK
	pC = zL
	SS = zM
	zT = zN
	ST = zO
	SU = zP
	SV = zQ
	SW = base.B2i32(0 < ap0)
	goto eb
bY:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	zR = E
	ig = q
	SN = k
	zS = Q
	SO = F
	SP = R
	SQ = S
	SR = G
	pC = T
	SS = H
	zT = U
	ST = V
	SU = I
	SV = J
	SW = 6
	goto eb
d8:
	*(*int32)(unsafe.Add(a, uint32(q)+132)) = ahm
	*(*int32)(unsafe.Add(a, uint32(q)+128)) = z
	aqU = *(*int64)(unsafe.Add(a, uint32(q)+128))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aqU
	m.StepsLeft = b - 1
	Fn8629(m, KW, q+8, q+408, k)
	a = m.M
	b = m.StepsLeft
	ahq = *(*int32)(unsafe.Add(a, uint32(k)))
	if ahq <= 0 {
		goto s9
	}
	goto bY
sV:
	ahp = *(*int32)(unsafe.Add(a, uint32(E)+28))
	KU = *(*int32)(unsafe.Add(a, uint32(ahp)+4))
	if KU != 0 {
		goto tM
	}
	KV = 8637602
tN:
	KW = KV
	goto d8
tM:
	KV = KU
	goto tN
ta:
	ahs = *(*int32)(unsafe.Add(a, uint32(F)+40))
	aht = *(*int32)(unsafe.Add(a, uint32(q)+300))
	ad = q + 128
	vu = 0
	ahu = *(*int32)(unsafe.Add(a, uint32(k)))
	if vu < ahu {
		jE = vu
		goto aI
	}
	ahv = *(*int32)(unsafe.Add(a, uint32(ahs)+20))
	m.StepsLeft = b - 1
	b4 = Fn8593(m, ahv, aht)
	a = m.M
	b = m.StepsLeft
	if b4 == 0 {
		jE = vu
		goto aI
	}
	KY = 32
	m.StepsLeft = b - 1
	KZ = Fn1014(m, b4, KY)
	a = m.M
	b = m.StepsLeft
	ahw = int32(*(*uint8)(unsafe.Add(a, uint32(KZ))))
	if ahw == KY {
		goto tO
	}
	vv = 0
tP:
	if vv != 0 {
		goto tQ
	}
	m.StepsLeft = b - 1
	ahx = Fn1018(m, b4)
	a = m.M
	b = m.StepsLeft
	fU = ahx
tR:
	vw = 1
	if 6 < uint32(fU-2) {
		jE = vw
		goto aI
	}
	vx = m.G0
	c1 = vx + -64
	m.G0 = c1
	ahy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < ahy {
		goto u
	}
	K0 = 0
	if b4|base.B2i32(fU == K0) != 0 {
		goto tS
	}
	K1 = K0
tT:
	if K1 == 0 {
		goto tU
	}
	if fU < 0 {
		goto tV
	}
	c2 = fU
tW:
	if c2 <= 0 {
		goto u
	}
	vy = *(*int32)(unsafe.Add(a, uint32(ad)))
	jB = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	K2 = vy + jB
	if K2 == b4 {
		goto tX
	}
	if base.B2i32(uint32(b4) < uint32(vy))|base.B2i32(uint32(K2) <= uint32(b4)) != 0 {
		goto ek
	}
	ahC = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if c2 < ahC-jB {
		goto ek
	}
	vz = 0
	*(*int32)(unsafe.Add(a, uint32(c1)+60)) = vz
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c1)+16)) = uint16(vz)
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = vx + -47
	m.StepsLeft = b - 1
	ahD = Fn8440(m, vx+-56, b4, c2, k)
	a = m.M
	b = m.StepsLeft
	ahE = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	ahF = *(*int32)(unsafe.Add(a, uint32(c1)+60))
	m.StepsLeft = b - 1
	ahG = Fn8440(m, ad, ahE, ahF, k)
	a = m.M
	b = m.StepsLeft
	ahH = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+16)))
	if ahH == vz {
		goto u
	}
	K4 = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if K4 == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, K4)
	a = m.M
	b = m.StepsLeft
u:
	m.G0 = c1 - -64
	if fU != 2 {
		jE = vw
		goto aI
	}
	jC = 8394158
	hl = 4
	vA = m.G0
	c3 = vA + -64
	m.G0 = c3
	ahO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < ahO {
		goto P
	}
	vB = *(*int32)(unsafe.Add(a, uint32(ad)))
	jD = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	K7 = vB + jD
	if K7 == jC {
		goto tY
	}
	if base.B2i32(uint32(jC) < uint32(vB))|base.B2i32(uint32(K7) <= uint32(jC)) != 0 {
		goto el
	}
	ahR = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if hl < ahR-jD {
		goto el
	}
	vC = 0
	*(*int32)(unsafe.Add(a, uint32(c3)+60)) = vC
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c3)+16)) = uint16(vC)
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = vA + -47
	m.StepsLeft = b - 1
	ahS = Fn8440(m, vA+-56, jC, hl, k)
	a = m.M
	b = m.StepsLeft
	ahT = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	ahU = *(*int32)(unsafe.Add(a, uint32(c3)+60))
	m.StepsLeft = b - 1
	ahV = Fn8440(m, ad, ahT, ahU, k)
	a = m.M
	b = m.StepsLeft
	ahW = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+16)))
	if ahW == vC {
		goto P
	}
	K9 = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	if K9 == 25542640 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, K9)
	a = m.M
	b = m.StepsLeft
P:
	m.G0 = c3 - -64
	jE = vw
aI:
	if jE != 0 {
		Sy = E
		pz = q
		zD = k
		pA = z
		Sz = Q
		SA = F
		SB = R
		SC = S
		SD = G
		SE = T
		SF = H
		SG = U
		SH = V
		SI = I
		SJ = J
		goto tH
	}
	zF = E
	kH = q
	pB = k
	zG = Q
	zH = F
	zI = R
	zJ = S
	zK = G
	zL = T
	zM = H
	zN = U
	zO = V
	zP = I
	zQ = J
	goto ei
tO:
	vv = KZ
	goto tP
tQ:
	fU = vv - b4
	goto tR
tS:
	K1 = base.B2i32(-1 <= fU)
	goto tT
tU:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto u
tV:
	m.StepsLeft = b - 1
	ahz = Fn1018(m, b4)
	a = m.M
	b = m.StepsLeft
	c2 = ahz
	goto tW
tX:
	ahA = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if !(ahA-jB <= c2) {
		K3 = c2 + jB
		*(*int32)(unsafe.Add(a, uint32(ad)+52)) = K3
		ahB = 0
		*(*uint8)(unsafe.Add(a, uint32(K3+vy))) = uint8(ahB)
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 5
	goto u
ek:
	K5 = 0
	m.StepsLeft = b - 1
	ahI = Fn8438(m, ad, c2+jB+1, K5, k)
	a = m.M
	b = m.StepsLeft
	if ahI == K5 {
		goto u
	}
	if c2 != 0 {
		goto tZ
	}
t0:
	ahL = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	K6 = ahL + c2
	*(*int32)(unsafe.Add(a, uint32(ad)+52)) = K6
	ahM = *(*int32)(unsafe.Add(a, uint32(ad)))
	ahN = 0
	*(*uint8)(unsafe.Add(a, uint32(ahM+K6))) = uint8(ahN)
	goto u
tZ:
	ahJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	ahK = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	base.MemoryCopy(m, ahJ+ahK, b4, c2)
	goto t0
tY:
	ahP = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if !(ahP-jD <= hl) {
		K8 = hl + jD
		*(*int32)(unsafe.Add(a, uint32(ad)+52)) = K8
		ahQ = 0
		*(*uint8)(unsafe.Add(a, uint32(K8+vB))) = uint8(ahQ)
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 5
	goto P
el:
	La = 0
	m.StepsLeft = b - 1
	ahX = Fn8438(m, ad, jD+5, La, k)
	a = m.M
	b = m.StepsLeft
	if ahX == La {
		goto P
	}
	ahY = *(*int32)(unsafe.Add(a, uint32(ad)))
	ahZ = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	base.MemoryCopy(m, ahY+ahZ, jC, hl)
	ah0 = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	Lb = ah0 + hl
	*(*int32)(unsafe.Add(a, uint32(ad)+52)) = Lb
	ah1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ah2 = 0
	*(*uint8)(unsafe.Add(a, uint32(ah1+Lb))) = uint8(ah2)
	goto P
Q:
	pl = gB
	pm = gC
	pn = gD
	zA = gE
	zB = gF
	po = gG
	pp = gH
	pq = gI
	pr = gJ
	ps = gK
	pt = gL
	pu = gM
	pv = gN
	pw = gO
	px = gP
	py = gQ
	zC = 0
	goto ed
b4:
	pi = *(*int32)(unsafe.Add(a, uint32(p)+136))
	if pi == 0 {
		goto aJ
	}
	pj = *(*int32)(unsafe.Add(a, uint32(p)+124))
	if pj <= 0 {
		goto aJ
	}
	Sq = 0
	Sr = *(*int32)(unsafe.Add(a, uint32(p)+132))
	if pj != 1 {
		goto t1
	}
	Sv = Sq
t2:
	Sw = *(*int32)(unsafe.Add(a, uint32(Sr+Sv<<2)))
	if Sw == 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	m.T0[pi].(func(*base.Module, int32))(m, Sw)
	a = m.M
	b = m.StepsLeft
aJ:
	Sx = *(*int32)(unsafe.Add(a, uint32(p)+132))
	if Sx == 25542640 {
		gB = dG
		gC = dH
		gD = A
		gE = dI
		gF = p
		gG = dJ
		gH = dK
		gI = dL
		gJ = dM
		gK = dN
		gL = dO
		gM = dP
		gN = dQ
		gO = dR
		gP = dS
		gQ = dT
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, Sx)
	a = m.M
	b = m.StepsLeft
	gB = dG
	gC = dH
	gD = A
	gE = dI
	gF = p
	gG = dJ
	gH = dK
	gI = dL
	gJ = dM
	gK = dN
	gL = dO
	gM = dP
	gN = dQ
	gO = dR
	gP = dS
	gQ = dT
	goto Q
em:
	*(*int32)(unsafe.Add(a, uint32(A))) = Sp
	goto b4
t3:
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	m.StepsLeft = b - 1
	apW = Fn8928(m, p+120)
	a = m.M
	b = m.StepsLeft
	gB = dG
	gC = dH
	gD = A
	gE = dI
	gF = p
	gG = dJ
	gH = dK
	gI = dL
	gJ = dM
	gK = dN
	gL = dO
	gM = dP
	gN = dQ
	gO = dR
	gP = dS
	gQ = dT
	goto Q
ty:
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = 25543456
	apV = int32(*(*uint8)(unsafe.Add(a, uint32(X)+80)))
	if apV != 2 {
		gB = cd
		gC = ce
		gD = bB
		gE = cf
		gF = X
		gG = cg
		gH = ch
		gI = ci
		gJ = cj
		gK = ck
		gL = cl
		gM = cm
		gN = cn
		gO = co
		gP = cp
		gQ = cq
		goto Q
	}
	kG = *(*int32)(unsafe.Add(a, uint32(X)+104))
	if kG == 0 {
		gB = cd
		gC = ce
		gD = bB
		gE = cf
		gF = X
		gG = cg
		gH = ch
		gI = ci
		gJ = cj
		gK = ck
		gL = cl
		gM = cm
		gN = cn
		gO = co
		gP = cp
		gQ = cq
		goto Q
	}
	zx = *(*int32)(unsafe.Add(a, uint32(kG)+8))
	Sn = 0
	if base.B2i32(zx == Sn)|base.B2i32(zx == 25542640) == Sn {
		goto t4
	}
t5:
	zy = *(*int32)(unsafe.Add(a, uint32(kG)+4))
	So = 0
	if base.B2i32(zy == So)|base.B2i32(zy == 25542640) == So {
		goto t6
	}
t7:
	if kG == 25542640 {
		gB = cd
		gC = ce
		gD = bB
		gE = cf
		gF = X
		gG = cg
		gH = ch
		gI = ci
		gJ = cj
		gK = ck
		gL = cl
		gM = cm
		gN = cn
		gO = co
		gP = cp
		gQ = cq
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, kG)
	a = m.M
	b = m.StepsLeft
	gB = cd
	gC = ce
	gD = bB
	gE = cf
	gF = X
	gG = cg
	gH = ch
	gI = ci
	gJ = cj
	gK = ck
	gL = cl
	gM = cm
	gN = cn
	gO = co
	gP = cp
	gQ = cq
	goto Q
tb:
	hn = hm
	vD = Ld
t8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Le = vD - hn
	if Le < 0 {
		goto t9
	}
	Lf = Le
ua:
	if Lf != 2 {
		goto en
	}
	ah7 = int32(*(*uint8)(unsafe.Add(a, uint32(hn))))
	if uint32((ah7&223-91)&255) < 230 {
		goto en
	}
	ah8 = int32(*(*uint8)(unsafe.Add(a, uint32(hn)+1)))
	if uint32((ah8-48)&255) < 10 {
		W = hn
		goto b0
	}
en:
	vE = vD + 1
	m.StepsLeft = b - 1
	Lg = Fn1013(m, vE, 45)
	a = m.M
	b = m.StepsLeft
	if Lg != 0 {
		hn = vE
		vD = Lg
		goto t8
	}
	jG = vE
	goto tc
t9:
	m.StepsLeft = b - 1
	ah6 = Fn1018(m, hn)
	a = m.M
	b = m.StepsLeft
	Lf = ah6
	goto ua
td:
	Li = jG
	goto te
tf:
	vF = W + (hm ^ -1)
	goto tg
th:
	vH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	Lm = 0
	aih = m.G0
	dx = aih - 32
	m.G0 = dx
	if vH == Lm {
		goto ub
	}
	*(*int32)(unsafe.Add(a, uint32(dx)+20)) = vH
	m.StepsLeft = b - 1
	ail = Fn1018(m, vH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dx)+24)) = ail
	aqW = *(*int64)(unsafe.Add(a, uint32(dx)+20))
	*(*int64)(unsafe.Add(a, uint32(dx)+8)) = aqW
	m.StepsLeft = b - 1
	aim = Fn8479(m, c4, dx+8, Lm)
	a = m.M
	b = m.StepsLeft
eo:
	m.G0 = dx + 32
	ain = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+4)))
	if ain != 0 {
		goto ee
	}
	goto ti
ub:
	Ln = *(*int32)(unsafe.Add(a, _consts[69]))
	if Ln == 0 {
		goto uc
	}
	vI = Ln
ud:
	if c4 == vI {
		goto eo
	}
	vJ = j + 124
	aij = int32(*(*uint8)(unsafe.Add(a, uint32(vJ))))
	if aij != 2 {
		goto b5
	}
	jH = *(*int32)(unsafe.Add(a, uint32(c4)+28))
	if jH == 0 {
		goto b5
	}
	vK = *(*int32)(unsafe.Add(a, uint32(jH)+8))
	Lo = 0
	if base.B2i32(vK == Lo)|base.B2i32(vK == 25542640) == Lo {
		goto ue
	}
uf:
	vL = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	Lp = 0
	if base.B2i32(vL == Lp)|base.B2i32(vL == 25542640) == Lp {
		goto ug
	}
uh:
	if jH == 25542640 {
		goto b5
	}
	m.StepsLeft = b - 1
	Fn1062(m, jH)
	a = m.M
	b = m.StepsLeft
b5:
	aik = 0
	*(*uint8)(unsafe.Add(a, uint32(vJ))) = uint8(aik)
	m.StepsLeft = b - 1
	Fn8478(m, vJ, vI+4)
	a = m.M
	b = m.StepsLeft
	goto eo
uc:
	*(*int32)(unsafe.Add(a, uint32(dx)+28)) = 0
	m.StepsLeft = b - 1
	aii = Fn8475(m, dx+28)
	a = m.M
	b = m.StepsLeft
	vI = aii
	goto ud
ue:
	m.StepsLeft = b - 1
	Fn1062(m, vK)
	a = m.M
	b = m.StepsLeft
	goto uf
ug:
	m.StepsLeft = b - 1
	Fn1062(m, vL)
	a = m.M
	b = m.StepsLeft
	goto uh
tj:
	ae = j + 40
	jI = 0
	*(*uint8)(unsafe.Add(a, uint32(ae)+22)) = uint8(jI)
	*(*uint8)(unsafe.Add(a, uint32(ae)+17)) = uint8(jI)
	*(*uint8)(unsafe.Add(a, uint32(ae)+8)) = uint8(jI)
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = jI
	nH = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	if nH == jI {
		goto ep
	}
	vM = *(*int32)(unsafe.Add(a, uint32(nH)))
	Lr = 0
	if base.B2i32(vM == Lr)|base.B2i32(vM == 25542640) == Lr {
		goto ui
	}
uj:
	if nH == 25542640 {
		goto ep
	}
	m.StepsLeft = b - 1
	Fn1062(m, nH)
	a = m.M
	b = m.StepsLeft
ep:
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = 0
	vN = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	if vN != 0 {
		goto uk
	}
ul:
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = 0
	ais = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+4)))
	switch ais {
	case 0:
		bu = 8637602
		goto b6
	case 1:
		goto um
	case 2:
		goto un
	default:
	}
b7:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ui:
	m.StepsLeft = b - 1
	Fn1062(m, vM)
	a = m.M
	b = m.StepsLeft
	goto uj
uk:
	aiq = *(*int32)(unsafe.Add(a, uint32(vN)))
	air = *(*int32)(unsafe.Add(a, uint32(aiq)+4))
	m.StepsLeft = b - 1
	m.T0[air].(func(*base.Module, int32))(m, vN)
	a = m.M
	b = m.StepsLeft
	goto ul
aK:
	m.StepsLeft = b - 1
	b5 = Fn1018(m, jJ)
	a = m.M
	b = m.StepsLeft
	aiW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if 0 < aiW {
		goto aL
	}
	if b5 == 0 {
		goto uo
	}
	m.StepsLeft = b - 1
	jK = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if jK != 0 {
		goto up
	}
uq:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 7
aL:
	m.StepsLeft = b - 1
	jL = Fn1061(m, 36)
	a = m.M
	b = m.StepsLeft
	if jL != 0 {
		goto ur
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 7
us:
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = jL
	goto tk
ut:
	LI = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+18)))
	if LI != 0 {
		goto uu
	}
	LJ = 8637602
uv:
	jJ = LJ
	goto aK
b6:
	nI = j + 124
	m.StepsLeft = b - 1
	bv = Fn1018(m, bu)
	a = m.M
	b = m.StepsLeft
	nJ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if 0 < nJ {
		fV = nJ
		goto b8
	}
	vO = j + 48
	if bv == 0 {
		goto uw
	}
	if 6 < uint32(bv-2) {
		goto eq
	}
	aiu = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	Ls = (aiu&223 - 65) & 255
	if base.B2i32(bv == 1)|base.B2i32(25 < uint32(Ls)) != 0 {
		eu = base.B2i32(uint32(Ls) < 26)
		goto R
	}
	aiv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+1)))
	Lt = (aiv&223 - 65) & 255
	if base.B2i32(bv == 2)|base.B2i32(25 < uint32(Lt)) != 0 {
		eu = base.B2i32(uint32(Lt) < 26)
		goto R
	}
	aiw = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+2)))
	Lu = (aiw&223 - 65) & 255
	if base.B2i32(bv == 3)|base.B2i32(25 < uint32(Lu)) != 0 {
		eu = base.B2i32(uint32(Lu) < 26)
		goto R
	}
	aix = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+3)))
	Lv = (aix&223 - 65) & 255
	if base.B2i32(bv == 4)|base.B2i32(25 < uint32(Lv)) != 0 {
		eu = base.B2i32(uint32(Lv) < 26)
		goto R
	}
	aiy = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+4)))
	Lw = (aiy&223 - 65) & 255
	if base.B2i32(bv == 5)|base.B2i32(25 < uint32(Lw)) != 0 {
		eu = base.B2i32(uint32(Lw) < 26)
		goto R
	}
	aiz = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+5)))
	Lx = (aiz&223 - 65) & 255
	if base.B2i32(bv == 6)|base.B2i32(25 < uint32(Lx)) != 0 {
		eu = base.B2i32(uint32(Lx) < 26)
		goto R
	}
	aiA = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+6)))
	Ly = (aiA&223 - 65) & 255
	if base.B2i32(bv == 7)|base.B2i32(25 < uint32(Ly)) != 0 {
		eu = base.B2i32(uint32(Ly) < 26)
		goto R
	}
	aiB = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+7)))
	eu = base.B2i32(uint32((aiB&223-65)&255) < 26)
R:
	if eu == 0 {
		goto eq
	}
	if bv != 0 {
		goto ux
	}
uy:
	aiC = 0
	*(*uint8)(unsafe.Add(a, uint32(bv+vO))) = uint8(aiC)
	fV = nJ
b8:
	aiD = int32(*(*uint8)(unsafe.Add(a, uint32(nI))))
	switch aiD {
	case 0:
		ev = 8637602
		goto b9
	case 1:
		goto uz
	case 2:
		goto uA
	default:
		goto b7
	}
um:
	bu = j + 125
	goto b6
un:
	bu = j + 125
	goto b6
uw:
	ait = 0
	*(*uint8)(unsafe.Add(a, uint32(vO))) = uint8(ait)
	fV = nJ
	goto b8
eq:
	Lz = 1
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = Lz
	fV = Lz
	goto b8
ux:
	base.MemoryCopy(m, vO, bu, bv)
	goto uy
b9:
	if 0 < fV {
		nK = fV
		goto ca
	}
	m.StepsLeft = b - 1
	aiE = Fn1018(m, ev)
	a = m.M
	b = m.StepsLeft
	switch aiE {
	case 0:
		goto uB
	default:
	case 4:
		goto uC
	}
aM:
	LA = 1
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = LA
	nK = LA
ca:
	aiM = int32(*(*uint8)(unsafe.Add(a, uint32(nI))))
	switch aiM {
	case 0:
		dy = 8637602
		goto cb
	case 1:
		goto uD
	case 2:
		goto uE
	default:
		goto b7
	}
uz:
	ev = j + 129
	goto b9
uA:
	ev = j + 137
	goto b9
uC:
	aiG = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	if 25 < uint32((aiG&223-65)&255) {
		goto aM
	}
	aiH = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+1)))
	if 25 < uint32((aiH&223-65)&255) {
		goto aM
	}
	aiI = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+2)))
	if 25 < uint32((aiI&223-65)&255) {
		goto aM
	}
	aiJ = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+3)))
	if 25 < uint32((aiJ&223-65)&255) {
		goto aM
	}
	aiK = *(*int32)(unsafe.Add(a, uint32(ev)))
	aiL = 0
	*(*uint8)(unsafe.Add(a, uint32(ae)+21)) = uint8(aiL)
	*(*int32)(unsafe.Add(a, uint32(ae)+17)) = aiK
	nK = fV
	goto ca
uB:
	aiF = 0
	*(*uint8)(unsafe.Add(a, uint32(ae)+17)) = uint8(aiF)
	nK = fV
	goto ca
cb:
	m.StepsLeft = b - 1
	nL = Fn1018(m, dy)
	a = m.M
	b = m.StepsLeft
	if 0 < nK {
		goto cc
	}
	vP = j + 62
	switch nL {
	case 0:
		goto uF
	default:
	case 2:
		goto uG
	case 3:
		goto uH
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 1
cc:
	LB = 8637602
	aiU = int32(*(*uint8)(unsafe.Add(a, uint32(nI))))
	switch aiU {
	case 0:
		jJ = LB
		goto aK
	case 1:
		goto ut
	case 2:
		goto uI
	default:
		goto b7
	}
uD:
	dy = j + 134
	goto cb
uE:
	dy = j + 143
	goto cb
er:
	if nL != 0 {
		goto uJ
	}
uK:
	aiT = 0
	*(*uint8)(unsafe.Add(a, uint32(nL+vP))) = uint8(aiT)
	goto cc
uH:
	aiQ = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if 9 < uint32((aiQ-48)&255) {
		goto ao
	}
	aiR = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+1)))
	if 9 < uint32((aiR-48)&255) {
		goto ao
	}
	aiS = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+2)))
	if 9 < uint32((aiS-48)&255) {
		goto ao
	}
	goto er
uG:
	aiO = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if 25 < uint32((aiO&223-65)&255) {
		goto ao
	}
	aiP = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+1)))
	if uint32((aiP&223-65)&255) < 26 {
		goto er
	}
	goto ao
uF:
	aiN = 0
	*(*uint8)(unsafe.Add(a, uint32(vP))) = uint8(aiN)
	goto cc
uJ:
	base.MemoryCopy(m, vP, dy, nL)
	goto uK
uI:
	vQ = *(*int32)(unsafe.Add(a, uint32(c4)+28))
	LC = *(*int32)(unsafe.Add(a, uint32(vQ)+12))
	if LC == 0 {
		jJ = LB
		goto aK
	}
	LD = *(*int32)(unsafe.Add(a, uint32(vQ)+8))
	if LD != 0 {
		goto uL
	}
	LE = 8637602
	LF = *(*int32)(unsafe.Add(a, uint32(vQ)+4))
	if LF != 0 {
		goto uM
	}
	vR = LE
uN:
	aiV = int32(*(*uint8)(unsafe.Add(a, uint32(vR))))
	if aiV == 64 {
		goto uO
	}
	LG = vR
uP:
	LH = LG
uQ:
	jJ = LH + LC
	goto aK
uL:
	LH = LD
	goto uQ
uM:
	vR = LF
	goto uN
uO:
	LG = LE
	goto uP
uu:
	LJ = c4 + LI + 19
	goto uv
uo:
	nM = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	if nM == 0 {
		goto es
	}
	vS = *(*int32)(unsafe.Add(a, uint32(nM)))
	LK = 0
	if base.B2i32(vS == LK)|base.B2i32(vS == 25542640) == LK {
		goto uR
	}
uS:
	if nM == 25542640 {
		goto es
	}
	m.StepsLeft = b - 1
	Fn1062(m, nM)
	a = m.M
	b = m.StepsLeft
es:
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = 0
	goto aL
uR:
	m.StepsLeft = b - 1
	Fn1062(m, vS)
	a = m.M
	b = m.StepsLeft
	goto uS
uT:
	nT = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	if nT == 0 {
		goto et
	}
	vY = *(*int32)(unsafe.Add(a, uint32(nT)))
	LX = 0
	if base.B2i32(vY == LX)|base.B2i32(vY == 25542640) == LX {
		goto uU
	}
uV:
	if nT == 25542640 {
		goto et
	}
	m.StepsLeft = b - 1
	Fn1062(m, nT)
	a = m.M
	b = m.StepsLeft
et:
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = jK
	goto aL
ap:
	if ho != 25542640 {
		goto uW
	}
uX:
	m.StepsLeft = b - 1
	Fn1062(m, jK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 1
	goto aL
cd:
	fW = 0
	fX = dz
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aiX = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	if aiX == 45 {
		goto uY
	}
	if fW != 0 {
		goto uZ
	}
	nS = fX
u0:
	vX = fX + 1
	if vX-dz < nR {
		fW = nS
		fX = vX
		goto eu
	}
	m.StepsLeft = b - 1
	aiZ = Fn8654(m, nS, vX-nS)
	a = m.M
	b = m.StepsLeft
	if aiZ != 0 {
		goto uT
	}
	ho = dz
	goto ap
ev:
	m.StepsLeft = b - 1
	LV = Fn1018(m, nQ)
	a = m.M
	b = m.StepsLeft
	if LV <= 0 {
		ho = nQ
		goto ap
	}
	dz = nQ
	nR = LV
	goto cd
u1:
	if b5 != 0 {
		goto u2
	}
u3:
	LN = 0
	*(*uint8)(unsafe.Add(a, uint32(c5+b5))) = uint8(LN)
	if b5 <= LN {
		nQ = c5
		goto ev
	}
	if b5 != 1 {
		goto u4
	}
	vW = c5
u5:
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(vW))))
	if uint32((nP-65)&255) < 26 {
		goto u6
	}
	LT = nP
u7:
	if nP == 95 {
		goto u8
	}
	LU = LT
u9:
	*(*uint8)(unsafe.Add(a, uint32(vW))) = uint8(LU)
	dz = c5
	nR = b5
	goto cd
up:
	LL = b5 + 1
	if LL == 0 {
		goto va
	}
	m.StepsLeft = b - 1
	c5 = Fn1061(m, LL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(jK))) = c5
	if c5 != 0 {
		goto u1
	}
	goto uq
va:
	LM = 25542640
	*(*int32)(unsafe.Add(a, uint32(jK))) = LM
	nQ = LM
	goto ev
u2:
	base.MemoryCopy(m, c5, jJ, b5)
	goto u3
u4:
	vT = 0
vb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vU = c5 + vT
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(vU))))
	if uint32((nN-65)&255) < 26 {
		goto vc
	}
	LO = nN
vd:
	if nN == 95 {
		goto ve
	}
	LP = LO
vf:
	*(*uint8)(unsafe.Add(a, uint32(vU))) = uint8(LP)
	LQ = vU + 1
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(LQ))))
	if uint32((nO-65)&255) < 26 {
		goto vg
	}
	LR = nO
vh:
	if nO == 95 {
		goto vi
	}
	LS = LR
vj:
	*(*uint8)(unsafe.Add(a, uint32(LQ))) = uint8(LS)
	vV = vT + 2
	if b5&2147483646 != vV {
		vT = vV
		goto vb
	}
	if b5&1 == 0 {
		dz = c5
		nR = b5
		goto cd
	}
	vW = c5 + vV
	goto u5
vc:
	LO = nN | 32
	goto vd
ve:
	LP = 45
	goto vf
vg:
	LR = nO | 32
	goto vh
vi:
	LS = 45
	goto vj
u6:
	LT = nP | 32
	goto u7
u8:
	LU = 45
	goto u9
uY:
	if fW == 0 {
		ho = dz
		goto ap
	}
	m.StepsLeft = b - 1
	aiY = Fn8654(m, fW, fX-fW)
	a = m.M
	b = m.StepsLeft
	if aiY == 0 {
		ho = dz
		goto ap
	}
	LW = fX + 1
	if LW-dz < nR {
		fW = 0
		fX = LW
		goto eu
	}
	ho = dz
	goto ap
uZ:
	nS = fW
	goto u0
uW:
	m.StepsLeft = b - 1
	Fn1062(m, ho)
	a = m.M
	b = m.StepsLeft
	goto uX
uU:
	m.StepsLeft = b - 1
	Fn1062(m, vY)
	a = m.M
	b = m.StepsLeft
	goto uV
ur:
	ai0 = 0
	*(*uint8)(unsafe.Add(a, uint32(jL)+4)) = uint8(ai0)
	*(*int32)(unsafe.Add(a, uint32(jL))) = 25543456
	m.StepsLeft = b - 1
	Fn8478(m, jL+4, nI)
	a = m.M
	b = m.StepsLeft
	goto us
tl:
	m.StepsLeft = b - 1
	Fn1062(m, vZ)
	a = m.M
	b = m.StepsLeft
	goto tm
tn:
	m.StepsLeft = b - 1
	Fn1062(m, v0)
	a = m.M
	b = m.StepsLeft
	goto to
tp:
	m.StepsLeft = b - 1
	Fn1062(m, v1)
	a = m.M
	b = m.StepsLeft
	goto tq
tr:
	ai2 = *(*int32)(unsafe.Add(a, uint32(v2)))
	ai3 = *(*int32)(unsafe.Add(a, uint32(ai2)+4))
	m.StepsLeft = b - 1
	m.T0[ai3].(func(*base.Module, int32))(m, v2)
	a = m.M
	b = m.StepsLeft
	goto ts
vk:
	switch L2 - 1 {
	case 0:
		goto vl
	case 1:
		goto vm
	default:
	}
vn:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
tt:
	L2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+80)))
	if L2 != 0 {
		goto vk
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto tu
ew:
	t = j + 40
	Mr = 0
	ajz = m.G0
	c = ajz - 496
	m.G0 = c
	ajA = *(*int32)(unsafe.Add(a, uint32(k)))
	if Mr < ajA {
		oR = E
		oS = c
		oT = q
		oU = k
		oV = z
		oW = j
		oX = Q
		oY = ao
		oZ = W
		o0 = F
		o1 = R
		o2 = S
		o3 = G
		o4 = ah
		o5 = T
		o6 = H
		o7 = U
		o8 = V
		o9 = I
		pa = J
		goto aN
	}
	Ms = 0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = Ms
	if wg == Ms {
		goto vo
	}
	nX = wg
	Mx = 1
	My = Mr
vp:
	m.StepsLeft = b - 1
	ajE = Fn1018(m, nX)
	a = m.M
	b = m.StepsLeft
	Mz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = Mz
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 97
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(Mz)
	if Mx != 0 {
		goto vq
	}
	wi = My
vr:
	if 0 < wi {
		goto vs
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+140))
	nY = 0
	if base.B2i32(bx&3 == nY)|base.B2i32(ew == nY) == nY {
		goto vt
	}
	fY = bx
	fZ = ew
	jQ = base.B2i32(ew != nY)
aO:
	if jQ == 0 {
		goto ex
	}
	ajK = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	if base.B2i32(64 == ajK)|base.B2i32(uint32(fZ) < 4) == 0 {
		goto vu
	}
	MI = fY
	wp = fZ
vv:
	if wp == 0 {
		goto ex
	}
	hp = MI
	hq = wp
aq:
	n6 = hp
	MJ = hq
vw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ajM = int32(*(*uint8)(unsafe.Add(a, uint32(n6))))
	if 64 == ajM {
		goto vx
	}
	MK = 1
	ML = MJ - MK
	if ML != 0 {
		n6 = n6 + MK
		MJ = ML
		goto vw
	}
ex:
	wq = 0
vy:
	if wq != 0 {
		goto vz
	}
	wr = -1
vA:
	if wr != -1 {
		goto vB
	}
	MM = 0
vC:
	if bx != MM {
		goto ar
	}
	m.StepsLeft = b - 1
	a1 = Fn8637(m, bx, c+144)
	a = m.M
	b = m.StepsLeft
	ajN = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if ajN <= 0 {
		goto vD
	}
	if a1 == 0 {
		goto ar
	}
v:
	MR = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if MR != 0 {
		goto vE
	}
	if a1 == 25542640 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn1062(m, a1)
	a = m.M
	b = m.StepsLeft
ar:
	aq0 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+140)))
	aj6 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	MU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = MU
	aj7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if MU < aj7 {
		a4 = E
		aK = c
		a5 = q
		a6 = k
		a7 = z
		a8 = j
		a9 = Q
		ba = ao
		bb = W
		bc = F
		bd = R
		be = S
		bf = G
		bg = ah
		bh = T
		bi = H
		bj = U
		bk = V
		bl = I
		bm = J
		goto d
	}
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = f0
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+448)) = uint16(f0)
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = c + 449
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = 25543276
	Ub = base.I64_extend_i32_u(aj6) | aq0<<32
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = Ub
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = c + 440
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = Ub
	m.StepsLeft = b - 1
	Fn8631(m, c - -64, c+392, f0, f0, f0, f0, c+344)
	a = m.M
	b = m.StepsLeft
	jR = *(*int32)(unsafe.Add(a, uint32(c)+492))
	if jR == f0 {
		goto vF
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if jR < 0 {
		goto vG
	}
	dC = jR
vH:
	if 6 < uint32(dC-2) {
		goto ey
	}
	akb = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	MV = (akb&223 - 65) & 255
	if base.B2i32(dC == 1)|base.B2i32(25 < uint32(MV)) != 0 {
		ex = base.B2i32(uint32(MV) < 26)
		goto S
	}
	akc = int32(*(*uint8)(unsafe.Add(a, uint32(by)+1)))
	MW = (akc&223 - 65) & 255
	if base.B2i32(dC == 2)|base.B2i32(25 < uint32(MW)) != 0 {
		ex = base.B2i32(uint32(MW) < 26)
		goto S
	}
	akd = int32(*(*uint8)(unsafe.Add(a, uint32(by)+2)))
	MX = (akd&223 - 65) & 255
	if base.B2i32(dC == 3)|base.B2i32(25 < uint32(MX)) != 0 {
		ex = base.B2i32(uint32(MX) < 26)
		goto S
	}
	ake = int32(*(*uint8)(unsafe.Add(a, uint32(by)+3)))
	MY = (ake&223 - 65) & 255
	if base.B2i32(dC == 4)|base.B2i32(25 < uint32(MY)) != 0 {
		ex = base.B2i32(uint32(MY) < 26)
		goto S
	}
	akf = int32(*(*uint8)(unsafe.Add(a, uint32(by)+4)))
	MZ = (akf&223 - 65) & 255
	if base.B2i32(dC == 5)|base.B2i32(25 < uint32(MZ)) != 0 {
		ex = base.B2i32(uint32(MZ) < 26)
		goto S
	}
	akg = int32(*(*uint8)(unsafe.Add(a, uint32(by)+5)))
	M0 = (akg&223 - 65) & 255
	if base.B2i32(dC == 6)|base.B2i32(25 < uint32(M0)) != 0 {
		ex = base.B2i32(uint32(M0) < 26)
		goto S
	}
	akh = int32(*(*uint8)(unsafe.Add(a, uint32(by)+6)))
	M1 = (akh&223 - 65) & 255
	if base.B2i32(dC == 7)|base.B2i32(25 < uint32(M1)) != 0 {
		ex = base.B2i32(uint32(M1) < 26)
		goto S
	}
	aki = int32(*(*uint8)(unsafe.Add(a, uint32(by)+7)))
	ex = base.B2i32(uint32((aki&223-65)&255) < 26)
S:
	if ex == 0 {
		goto ey
	}
	hr = 25806928
	M2 = -2
vI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	akj = Fn1018(m, hr)
	a = m.M
	b = m.StepsLeft
	if akj <= jR {
		goto vJ
	}
vK:
	akn = *(*int32)(unsafe.Add(a, uint32(t)))
	ako = *(*int32)(unsafe.Add(a, uint32(akn)+8))
	m.StepsLeft = b - 1
	m.T0[ako].(func(*base.Module, int32, int32, int32))(m, t, by, jR)
	a = m.M
	b = m.StepsLeft
ce:
	akr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+448)))
	if akr == 0 {
		goto ez
	}
	M8 = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if M8 == 25542640 {
		goto ez
	}
	m.StepsLeft = b - 1
	Fn1062(m, M8)
	a = m.M
	b = m.StepsLeft
ez:
	aks = *(*int32)(unsafe.Add(a, uint32(k)))
	akt = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aku = *(*int32)(unsafe.Add(a, uint32(c)+140))
	M9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = M9
	if M9 < aks {
		a4 = E
		aK = c
		a5 = q
		a6 = k
		a7 = z
		a8 = j
		a9 = Q
		ba = ao
		bb = W
		bc = F
		bd = R
		be = S
		bf = G
		bg = ah
		bh = T
		bi = H
		bj = U
		bk = V
		bl = I
		bm = J
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = aku
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = akt
	aq1 = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aq1
	jS = c + 440
	Na = c + 392
	wC = 0
	akv = m.G0
	ey = akv - 32
	m.G0 = ey
	*(*int32)(unsafe.Add(a, uint32(jS)+52)) = wC
	*(*int32)(unsafe.Add(a, uint32(jS)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(jS)+8)) = uint16(wC)
	*(*int32)(unsafe.Add(a, uint32(jS))) = c + 449
	akw = *(*int32)(unsafe.Add(a, uint32(Na)))
	if akw <= wC {
		goto vL
	}
vM:
	m.G0 = ey + 32
	akx = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if 0 < akx {
		goto T
	}
	wD = *(*int32)(unsafe.Add(a, uint32(c)+492))
	if wD == 0 {
		goto T
	}
	jT = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if wD < 0 {
		goto vN
	}
	Nb = wD
vO:
	if Nb != 4 {
		goto T
	}
	akz = int32(*(*uint8)(unsafe.Add(a, uint32(jT))))
	if 25 < uint32((akz&223-65)&255) {
		goto T
	}
	akA = int32(*(*uint8)(unsafe.Add(a, uint32(jT)+1)))
	if 25 < uint32((akA&223-65)&255) {
		goto T
	}
	akB = int32(*(*uint8)(unsafe.Add(a, uint32(jT)+2)))
	if 25 < uint32((akB&223-65)&255) {
		goto T
	}
	akC = int32(*(*uint8)(unsafe.Add(a, uint32(jT)+3)))
	if 26 <= uint32((akC&223-65)&255) {
		goto T
	}
	akD = *(*int32)(unsafe.Add(a, uint32(t)))
	akE = *(*int32)(unsafe.Add(a, uint32(akD)+8))
	m.StepsLeft = b - 1
	m.T0[akE].(func(*base.Module, int32, int32, int32))(m, t, 8582501, 1)
	a = m.M
	b = m.StepsLeft
	akF = *(*int32)(unsafe.Add(a, uint32(c)+440))
	akG = *(*int32)(unsafe.Add(a, uint32(c)+492))
	akH = *(*int32)(unsafe.Add(a, uint32(t)))
	akI = *(*int32)(unsafe.Add(a, uint32(akH)+8))
	m.StepsLeft = b - 1
	m.T0[akI].(func(*base.Module, int32, int32, int32))(m, t, akF, akG)
	a = m.M
	b = m.StepsLeft
T:
	akJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+448)))
	if akJ == 0 {
		goto eA
	}
	Nc = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if Nc == 25542640 {
		goto eA
	}
	m.StepsLeft = b - 1
	Fn1062(m, Nc)
	a = m.M
	b = m.StepsLeft
eA:
	akK = *(*int32)(unsafe.Add(a, uint32(k)))
	akL = *(*int32)(unsafe.Add(a, uint32(c)+88))
	akM = *(*int32)(unsafe.Add(a, uint32(c)+140))
	Nd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = Nd
	if Nd < akK {
		a4 = E
		aK = c
		a5 = q
		a6 = k
		a7 = z
		a8 = j
		a9 = Q
		ba = ao
		bb = W
		bc = F
		bd = R
		be = S
		bf = G
		bg = ah
		bh = T
		bi = H
		bj = U
		bk = V
		bl = I
		bm = J
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = akM
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = akL
	aq2 = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aq2
	jU = c + 440
	Ne = c + 392
	wE = 0
	akN = m.G0
	ez = akN - 32
	m.G0 = ez
	*(*int32)(unsafe.Add(a, uint32(jU)+52)) = wE
	*(*int32)(unsafe.Add(a, uint32(jU)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(jU)+8)) = uint16(wE)
	*(*int32)(unsafe.Add(a, uint32(jU))) = c + 449
	akO = *(*int32)(unsafe.Add(a, uint32(Ne)))
	if akO <= wE {
		goto vP
	}
vQ:
	m.G0 = ez + 32
	akP = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if 0 < akP {
		goto w
	}
	wF = *(*int32)(unsafe.Add(a, uint32(c)+492))
	if wF == 0 {
		goto w
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if wF < 0 {
		goto vR
	}
	Nf = wF
vS:
	switch Nf - 2 {
	case 0:
		goto vT
	case 1:
		goto vU
	default:
	}
w:
	alh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+448)))
	if alh == 0 {
		goto eB
	}
	Nh = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if Nh == 25542640 {
		goto eB
	}
	m.StepsLeft = b - 1
	Fn1062(m, Nh)
	a = m.M
	b = m.StepsLeft
eB:
	ali = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < ali {
		a4 = E
		aK = c
		a5 = q
		a6 = k
		a7 = z
		a8 = j
		a9 = Q
		ba = ao
		bb = W
		bc = F
		bd = R
		be = S
		bf = G
		bg = ah
		bh = T
		bi = H
		bj = U
		bk = V
		bl = I
		bm = J
		goto d
	}
	alj = *(*int32)(unsafe.Add(a, uint32(c)+88))
	alk = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = alk
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = alj
	aq3 = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aq3
	oa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = oa
	jV = c + 440
	Ni = 40
	Nj = c + 392
	all = m.G0
	eA = all - 32
	m.G0 = eA
	*(*int32)(unsafe.Add(a, uint32(jV)+52)) = oa
	*(*int32)(unsafe.Add(a, uint32(jV)+4)) = Ni
	*(*uint16)(unsafe.Add(a, uint32(jV)+8)) = uint16(oa)
	*(*int32)(unsafe.Add(a, uint32(jV))) = c + 449
	alm = *(*int32)(unsafe.Add(a, uint32(Nj)))
	if alm <= oa {
		goto vV
	}
vW:
	m.G0 = eA + 32
	Nk = *(*int32)(unsafe.Add(a, uint32(c)+392))
	Nl = 0
	if base.B2i32(Nk <= Nl)&base.B2i32(Nk != -124) == Nl {
		jY = jF
		goto aP
	}
	aln = *(*int32)(unsafe.Add(a, uint32(c)+492))
	if aln == 0 {
		jY = jF
		goto aP
	}
	alo = *(*int32)(unsafe.Add(a, uint32(c)+440))
	jW = 0
	Nm = alo
	Nn = jF
vX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 0
	eB = Nm
	ap = Nn
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	wG = 0
	if base.B2i32(base.B2i32(dD == wG)|base.B2i32(dD == 95) == wG)&base.B2i32(dD != 45) == wG {
		goto vY
	}
	if af != 0 {
		goto vZ
	}
	Ns = eB
v0:
	af = Ns
	eB = eB + 1
	goto eC
v1:
	wg = j + 95
	goto ew
eD:
	m.StepsLeft = b - 1
	nV = Fn1018(m, dA)
	a = m.M
	b = m.StepsLeft
	v3 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+172)) = v3
	*(*int32)(unsafe.Add(a, uint32(j)+124)) = 40
	*(*int32)(unsafe.Add(a, uint32(j)+120)) = j + 129
	*(*uint16)(unsafe.Add(a, uint32(j)+128)) = uint16(v3)
	bw = j + 120
	v4 = m.G0
	c6 = v4 + -64
	m.G0 = c6
	ai6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if v3 < ai6 {
		goto x
	}
	Mb = 0
	if dA|base.B2i32(nV == Mb) != 0 {
		goto v2
	}
	Mc = Mb
v3:
	if Mc == 0 {
		goto v4
	}
	if nV < 0 {
		goto v5
	}
	c7 = nV
v6:
	if c7 <= 0 {
		goto x
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	jN = *(*int32)(unsafe.Add(a, uint32(bw)+52))
	Md = v5 + jN
	if Md == dA {
		goto v7
	}
	if base.B2i32(uint32(dA) < uint32(v5))|base.B2i32(uint32(Md) <= uint32(dA)) != 0 {
		goto eE
	}
	aja = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if c7 < aja-jN {
		goto eE
	}
	v6 = 0
	*(*int32)(unsafe.Add(a, uint32(c6)+60)) = v6
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c6)+16)) = uint16(v6)
	*(*int32)(unsafe.Add(a, uint32(c6)+8)) = v4 + -47
	m.StepsLeft = b - 1
	ajb = Fn8440(m, v4+-56, dA, c7, k)
	a = m.M
	b = m.StepsLeft
	ajc = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	ajd = *(*int32)(unsafe.Add(a, uint32(c6)+60))
	m.StepsLeft = b - 1
	aje = Fn8440(m, bw, ajc, ajd, k)
	a = m.M
	b = m.StepsLeft
	ajf = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+16)))
	if ajf == v6 {
		goto x
	}
	Mf = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	if Mf == 25542640 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, Mf)
	a = m.M
	b = m.StepsLeft
x:
	m.G0 = c6 - -64
	Mi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < Mi {
		goto v8
	}
	v9 = j + 76
	wa = *(*int32)(unsafe.Add(a, uint32(j)+120))
	ajo = m.G0
	dB = ajo - 32
	m.G0 = dB
	if wa == 0 {
		goto v9
	}
	*(*int32)(unsafe.Add(a, uint32(dB)+20)) = wa
	m.StepsLeft = b - 1
	ajs = Fn1018(m, wa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dB)+24)) = ajs
	aqX = *(*int64)(unsafe.Add(a, uint32(dB)+20))
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = aqX
	m.StepsLeft = b - 1
	ajt = Fn8479(m, v9, dB+8, 1)
	a = m.M
	b = m.StepsLeft
eF:
	m.G0 = dB + 32
	aju = int32(*(*uint8)(unsafe.Add(a, uint32(j)+80)))
	if aju != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
cf:
	ajv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+128)))
	if ajv == 0 {
		goto eG
	}
	Mo = *(*int32)(unsafe.Add(a, uint32(j)+120))
	if Mo == 25542640 {
		goto eG
	}
	m.StepsLeft = b - 1
	Fn1062(m, Mo)
	a = m.M
	b = m.StepsLeft
eG:
	ajw = *(*int32)(unsafe.Add(a, uint32(k)))
	wf = 0
	*(*int32)(unsafe.Add(a, uint32(j)+172)) = wf
	*(*int32)(unsafe.Add(a, uint32(j)+124)) = 40
	ao = j + 129
	*(*int32)(unsafe.Add(a, uint32(j)+120)) = ao
	*(*uint16)(unsafe.Add(a, uint32(j)+128)) = uint16(wf)
	if wf < ajw {
		cd = E
		ce = q
		bB = k
		cf = z
		X = j
		cg = Q
		h9 = ao
		gy = W
		ch = F
		ci = R
		cj = S
		ck = G
		ay = ah
		cl = T
		cm = H
		cn = U
		co = V
		cp = I
		cq = J
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 25543192
	ajx = int32(*(*uint8)(unsafe.Add(a, uint32(j)+80)))
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = j + 120
	switch ajx {
	case 0:
		goto wa
	case 1:
		goto v1
	case 2:
		goto wb
	default:
		goto vn
	}
vl:
	dA = j + 95
	goto eD
vm:
	ai5 = *(*int32)(unsafe.Add(a, uint32(j)+104))
	L8 = *(*int32)(unsafe.Add(a, uint32(ai5)+4))
	if L8 != 0 {
		goto wc
	}
	Ma = 8637602
wd:
	dA = Ma
	goto eD
wc:
	Ma = L8
	goto wd
v2:
	Mc = base.B2i32(-1 <= nV)
	goto v3
v4:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto x
v5:
	m.StepsLeft = b - 1
	ai7 = Fn1018(m, dA)
	a = m.M
	b = m.StepsLeft
	c7 = ai7
	goto v6
v7:
	ai8 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if !(ai8-jN <= c7) {
		Me = c7 + jN
		*(*int32)(unsafe.Add(a, uint32(bw)+52)) = Me
		ai9 = 0
		*(*uint8)(unsafe.Add(a, uint32(Me+v5))) = uint8(ai9)
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 5
	goto x
eE:
	Mg = 0
	m.StepsLeft = b - 1
	ajg = Fn8438(m, bw, c7+jN+1, Mg, k)
	a = m.M
	b = m.StepsLeft
	if ajg == Mg {
		goto x
	}
	if c7 != 0 {
		goto we
	}
wf:
	ajj = *(*int32)(unsafe.Add(a, uint32(bw)+52))
	Mh = ajj + c7
	*(*int32)(unsafe.Add(a, uint32(bw)+52)) = Mh
	ajk = *(*int32)(unsafe.Add(a, uint32(bw)))
	ajl = 0
	*(*uint8)(unsafe.Add(a, uint32(ajk+Mh))) = uint8(ajl)
	goto x
we:
	ajh = *(*int32)(unsafe.Add(a, uint32(bw)))
	aji = *(*int32)(unsafe.Add(a, uint32(bw)+52))
	base.MemoryCopy(m, ajh+aji, dA, c7)
	goto wf
v8:
	if Mi != 7 {
		goto cf
	}
	ajm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+80)))
	if ajm != 2 {
		goto cg
	}
	jO = *(*int32)(unsafe.Add(a, uint32(j)+104))
	if jO == 0 {
		goto cg
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(jO)+8))
	Mj = 0
	if base.B2i32(v7 == Mj)|base.B2i32(v7 == 25542640) == Mj {
		goto wg
	}
wh:
	v8 = *(*int32)(unsafe.Add(a, uint32(jO)+4))
	Mk = 0
	if base.B2i32(v8 == Mk)|base.B2i32(v8 == 25542640) == Mk {
		goto wi
	}
wj:
	if jO == 25542640 {
		goto cg
	}
	m.StepsLeft = b - 1
	Fn1062(m, jO)
	a = m.M
	b = m.StepsLeft
cg:
	ajn = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+80)) = uint8(ajn)
	goto cf
wg:
	m.StepsLeft = b - 1
	Fn1062(m, v7)
	a = m.M
	b = m.StepsLeft
	goto wh
wi:
	m.StepsLeft = b - 1
	Fn1062(m, v8)
	a = m.M
	b = m.StepsLeft
	goto wj
v9:
	Ml = *(*int32)(unsafe.Add(a, _consts[69]))
	if Ml == 0 {
		goto wk
	}
	wb = Ml
wl:
	if v9 == wb {
		goto eF
	}
	wc = j + 80
	ajq = int32(*(*uint8)(unsafe.Add(a, uint32(wc))))
	if ajq != 2 {
		goto ch
	}
	jP = *(*int32)(unsafe.Add(a, uint32(v9)+28))
	if jP == 0 {
		goto ch
	}
	wd = *(*int32)(unsafe.Add(a, uint32(jP)+8))
	Mm = 0
	if base.B2i32(wd == Mm)|base.B2i32(wd == 25542640) == Mm {
		goto wm
	}
wn:
	we = *(*int32)(unsafe.Add(a, uint32(jP)+4))
	Mn = 0
	if base.B2i32(we == Mn)|base.B2i32(we == 25542640) == Mn {
		goto wo
	}
wp:
	if jP == 25542640 {
		goto ch
	}
	m.StepsLeft = b - 1
	Fn1062(m, jP)
	a = m.M
	b = m.StepsLeft
ch:
	ajr = 0
	*(*uint8)(unsafe.Add(a, uint32(wc))) = uint8(ajr)
	m.StepsLeft = b - 1
	Fn8478(m, wc, wb+4)
	a = m.M
	b = m.StepsLeft
	goto eF
wk:
	*(*int32)(unsafe.Add(a, uint32(dB)+28)) = 0
	m.StepsLeft = b - 1
	ajp = Fn8475(m, dB+28)
	a = m.M
	b = m.StepsLeft
	wb = ajp
	goto wl
wm:
	m.StepsLeft = b - 1
	Fn1062(m, wd)
	a = m.M
	b = m.StepsLeft
	goto wn
wo:
	m.StepsLeft = b - 1
	Fn1062(m, we)
	a = m.M
	b = m.StepsLeft
	goto wp
wb:
	ajy = *(*int32)(unsafe.Add(a, uint32(j)+104))
	Mp = *(*int32)(unsafe.Add(a, uint32(ajy)+4))
	if Mp != 0 {
		goto wq
	}
	Mq = 8637602
wr:
	wg = Mq
	goto ew
wa:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	cd = E
	ce = q
	bB = k
	cf = z
	X = j
	cg = Q
	h9 = ao
	gy = W
	ch = F
	ci = R
	cj = S
	ck = G
	ay = ah
	cl = T
	cm = H
	cn = U
	co = V
	cp = I
	cq = J
	goto b3
wq:
	Mq = Mp
	goto wr
aN:
	m.G0 = oS + 496
	cd = oR
	ce = oT
	bB = oU
	cf = oV
	X = oW
	cg = oX
	h9 = oY
	gy = oZ
	ch = o0
	ci = o1
	cj = o2
	ck = o3
	ay = o4
	cl = o5
	cm = o6
	cn = o7
	co = o8
	cp = o9
	cq = pa
	goto b3
vo:
	Mt = *(*int32)(unsafe.Add(a, _consts[69]))
	if Mt == 0 {
		goto ws
	}
	nW = Mt
wt:
	ajC = int32(*(*uint8)(unsafe.Add(a, uint32(nW)+4)))
	switch ajC {
	case 0:
		wh = 8637602
		goto ci
	case 1:
		goto wu
	case 2:
		goto wv
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ws:
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 0
	m.StepsLeft = b - 1
	ajB = Fn8475(m, c+440)
	a = m.M
	b = m.StepsLeft
	nW = ajB
	goto wt
ci:
	Mw = *(*int32)(unsafe.Add(a, uint32(c)+144))
	nX = wh
	Mx = base.B2i32(Mw <= 0)
	My = Mw
	goto vp
wu:
	wh = nW + 19
	goto ci
wv:
	ajD = *(*int32)(unsafe.Add(a, uint32(nW)+28))
	Mu = *(*int32)(unsafe.Add(a, uint32(ajD)+4))
	if Mu != 0 {
		goto ww
	}
	Mv = 8637602
wx:
	wh = Mv
	goto ci
ww:
	Mv = Mu
	goto wx
vq:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = ajE
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = nX
	aqY = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = aqY
	m.StepsLeft = b - 1
	Fn8640(m, c+80, c+184, 1, c+144)
	a = m.M
	b = m.StepsLeft
	ajF = *(*int32)(unsafe.Add(a, uint32(c)+144))
	wi = ajF
	goto vr
d:
	aoq = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+96)))
	if aoq == 0 {
		oR = a4
		oS = aK
		oT = a5
		oU = a6
		oV = a7
		oW = a8
		oX = a9
		oY = ba
		oZ = bb
		o0 = bc
		o1 = bd
		o2 = be
		o3 = bf
		o4 = bg
		o5 = bh
		o6 = bi
		o7 = bj
		o8 = bk
		o9 = bl
		pa = bm
		goto aN
	}
	Rk = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	if Rk == 25542640 {
		oR = a4
		oS = aK
		oT = a5
		oU = a6
		oV = a7
		oW = a8
		oX = a9
		oY = ba
		oZ = bb
		o0 = bc
		o1 = bd
		o2 = be
		o3 = bf
		o4 = bg
		o5 = bh
		o6 = bi
		o7 = bj
		o8 = bk
		o9 = bl
		pa = bm
		goto aN
	}
	m.StepsLeft = b - 1
	Fn1062(m, Rk)
	a = m.M
	b = m.StepsLeft
	oR = a4
	oS = aK
	oT = a5
	oU = a6
	oV = a7
	oW = a8
	oX = a9
	oY = ba
	oZ = bb
	o0 = bc
	o1 = bd
	o2 = be
	o3 = bf
	o4 = bg
	o5 = bh
	o6 = bi
	o7 = bj
	o8 = bk
	o9 = bl
	pa = bm
	goto aN
vs:
	*(*int32)(unsafe.Add(a, uint32(k))) = wi
	a4 = E
	aK = c
	a5 = q
	a6 = k
	a7 = z
	a8 = j
	a9 = Q
	ba = ao
	bb = W
	bc = F
	bd = R
	be = S
	bf = G
	bg = ah
	bh = T
	bi = H
	bj = U
	bk = V
	bl = I
	bm = J
	goto d
vt:
	ajG = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if ajG == 64 {
		goto wy
	}
	MA = 1
	nZ = ew - MA
	wj = 0
	n0 = bx + MA
	if base.B2i32(n0&3 == wj)|base.B2i32(nZ == wj) != 0 {
		fY = n0
		fZ = nZ
		jQ = base.B2i32(nZ != wj)
		goto aO
	}
	ajH = int32(*(*uint8)(unsafe.Add(a, uint32(n0))))
	if ajH == 64 {
		hp = n0
		hq = nZ
		goto aq
	}
	MB = 2
	n1 = ew - MB
	wk = 0
	n2 = bx + MB
	if base.B2i32(n2&3 == wk)|base.B2i32(n1 == wk) != 0 {
		fY = n2
		fZ = n1
		jQ = base.B2i32(n1 != wk)
		goto aO
	}
	ajI = int32(*(*uint8)(unsafe.Add(a, uint32(n2))))
	if ajI == 64 {
		hp = n2
		hq = n1
		goto aq
	}
	wl = 3
	n3 = ew - wl
	wm = 0
	n4 = bx + wl
	if base.B2i32(n4&wl == wm)|base.B2i32(n3 == wm) != 0 {
		fY = n4
		fZ = n3
		jQ = base.B2i32(n3 != wm)
		goto aO
	}
	ajJ = int32(*(*uint8)(unsafe.Add(a, uint32(n4))))
	if ajJ == 64 {
		hp = n4
		hq = n3
		goto aq
	}
	MC = 4
	MD = ew - MC
	fY = bx + MC
	fZ = MD
	jQ = base.B2i32(MD != 0)
	goto aO
wy:
	hp = bx
	hq = ew
	goto aq
vu:
	n5 = fY
	wn = fZ
wz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ajL = *(*int32)(unsafe.Add(a, uint32(n5)))
	ME = ajL ^ 1077952576
	MF = -2139062144
	if (16843008-ME|ME)&MF != MF {
		hp = n5
		hq = wn
		goto aq
	}
	MG = 4
	MH = n5 + MG
	wo = wn - MG
	if 3 < uint32(wo) {
		n5 = MH
		wn = wo
		goto wz
	}
	MI = MH
	wp = wo
	goto vv
vx:
	wq = n6
	goto vy
vz:
	wr = wq - bx
	goto vA
vB:
	MM = bx + wr
	goto vC
eH:
	aj5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+448)))
	if aj5 == 0 {
		goto eI
	}
	MT = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if MT == 25542640 {
		goto eI
	}
	m.StepsLeft = b - 1
	Fn1062(m, MT)
	a = m.M
	b = m.StepsLeft
eI:
	m.StepsLeft = b - 1
	Fn8586(m, a1)
	a = m.M
	b = m.StepsLeft
	a4 = E
	aK = c
	a5 = q
	a6 = k
	a7 = z
	a8 = j
	a9 = Q
	ba = ao
	bb = W
	bc = F
	bd = R
	be = S
	bf = G
	bg = ah
	bh = T
	bi = H
	bj = U
	bk = V
	bl = I
	bm = J
	goto d
eJ:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto eH
vD:
	if a1 == 0 {
		goto ar
	}
	MN = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if MN == 0 {
		goto wA
	}
	m.StepsLeft = b - 1
	ajO = m.T0[MN].(func(*base.Module, int32, int32) int32)(m, a1, c+144)
	a = m.M
	b = m.StepsLeft
	if ajO != 1 {
		goto v
	}
	MO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = MO
	ajP = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if MO < ajP {
		goto v
	}
	MP = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if MP == 0 {
		goto wB
	}
	MQ = c + 144
	m.StepsLeft = b - 1
	ws = m.T0[MP].(func(*base.Module, int32, int32, int32) int32)(m, a1, c+344, MQ)
	a = m.M
	b = m.StepsLeft
	ajQ = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if ajQ != 1 {
		goto v
	}
	ajR = int32(*(*uint8)(unsafe.Add(a, uint32(ws))))
	if ajR != 120 {
		goto v
	}
	m.StepsLeft = b - 1
	ajS = Fn1018(m, ws)
	a = m.M
	b = m.StepsLeft
	wt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = wt
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = c + 449
	*(*uint16)(unsafe.Add(a, uint32(c)+448)) = uint16(wt)
	ajT = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if wt < ajT {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = c + 440
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = ajS
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ws
	aqZ = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aqZ
	m.StepsLeft = b - 1
	Fn8629(m, nX, c+72, c+392, MQ)
	a = m.M
	b = m.StepsLeft
	ajU = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if 0 < ajU {
		goto eJ
	}
	wu = *(*int32)(unsafe.Add(a, uint32(c)+440))
	ajV = *(*int32)(unsafe.Add(a, uint32(c)+492))
	m.StepsLeft = b - 1
	ajW = Fn10992(m, wu, ajV, 7, 1)
	a = m.M
	b = m.StepsLeft
	if ajW != 0 {
		goto wC
	}
	if wu == 25542640 {
		goto v
	}
	aj3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+448)))
	if aj3 == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, wu)
	a = m.M
	b = m.StepsLeft
	goto v
wA:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 16
	goto v
wB:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 16
	goto v
wC:
	ajX = *(*int32)(unsafe.Add(a, uint32(t)))
	ajY = *(*int32)(unsafe.Add(a, uint32(ajX)+8))
	m.StepsLeft = b - 1
	m.T0[ajY].(func(*base.Module, int32, int32, int32))(m, t, 8582257, 6)
	a = m.M
	b = m.StepsLeft
	ajZ = *(*int32)(unsafe.Add(a, uint32(c)+440))
	aj0 = *(*int32)(unsafe.Add(a, uint32(c)+492))
	aj1 = *(*int32)(unsafe.Add(a, uint32(t)))
	aj2 = *(*int32)(unsafe.Add(a, uint32(aj1)+8))
	m.StepsLeft = b - 1
	m.T0[aj2].(func(*base.Module, int32, int32, int32))(m, t, ajZ, aj0)
	a = m.M
	b = m.StepsLeft
	goto eH
vE:
	wv = *(*int32)(unsafe.Add(a, uint32(a1)))
	if base.B2i32(wv == 0)|base.B2i32(wv == 25542640) != 0 {
		goto wD
	}
	m.StepsLeft = b - 1
	Fn1062(m, wv)
	a = m.M
	b = m.StepsLeft
	aj4 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	MS = aj4
wE:
	m.StepsLeft = b - 1
	m.T0[MS].(func(*base.Module, int32))(m, a1)
	a = m.M
	b = m.StepsLeft
	goto ar
wD:
	MS = MR
	goto wE
vF:
	aj8 = *(*int32)(unsafe.Add(a, uint32(t)))
	aj9 = *(*int32)(unsafe.Add(a, uint32(aj8)+8))
	m.StepsLeft = b - 1
	m.T0[aj9].(func(*base.Module, int32, int32, int32))(m, t, 25806912, 3)
	a = m.M
	b = m.StepsLeft
	goto ce
vG:
	m.StepsLeft = b - 1
	aka = Fn1018(m, by)
	a = m.M
	b = m.StepsLeft
	dC = aka
	goto vH
ey:
	akp = *(*int32)(unsafe.Add(a, uint32(t)))
	akq = *(*int32)(unsafe.Add(a, uint32(akp)+8))
	m.StepsLeft = b - 1
	m.T0[akq].(func(*base.Module, int32, int32, int32))(m, t, 25806912, 3)
	a = m.M
	b = m.StepsLeft
	goto ce
vJ:
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	M3 = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	if base.B2i32(ww == 0)|base.B2i32(ww != M3) != 0 {
		wA = ww
		wB = M3
		goto eK
	}
	M4 = 1
	wx = by + M4
	wy = hr + M4
wF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(wy))))
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(wx))))
	if n7 == 0 {
		wA = n7
		wB = wz
		goto eK
	}
	M5 = 1
	if n7 == wz {
		wx = wx + M5
		wy = wy + M5
		goto wF
	}
	wA = n7
	wB = wz
eK:
	if wA-wB == 0 {
		goto wG
	}
	M7 = M2 + 2
	if uint32(M7) < 154 {
		hr = hr + 8
		M2 = M7
		goto vI
	}
	goto vK
wG:
	M6 = hr + 4
	m.StepsLeft = b - 1
	akk = Fn1018(m, M6)
	a = m.M
	b = m.StepsLeft
	akl = *(*int32)(unsafe.Add(a, uint32(t)))
	akm = *(*int32)(unsafe.Add(a, uint32(akl)+8))
	m.StepsLeft = b - 1
	m.T0[akm].(func(*base.Module, int32, int32, int32))(m, t, M6, akk)
	a = m.M
	b = m.StepsLeft
	goto ce
vL:
	*(*int32)(unsafe.Add(a, uint32(ey)+20)) = jS
	*(*int32)(unsafe.Add(a, uint32(ey)+16)) = 25543276
	Uc = *(*int64)(unsafe.Add(a, uint32(c+56)))
	*(*int64)(unsafe.Add(a, uint32(ey)+8)) = Uc
	*(*int64)(unsafe.Add(a, uint32(ey)+24)) = Uc
	n8 = 0
	m.StepsLeft = b - 1
	Fn8631(m, ey+8, n8, ey+16, n8, n8, n8, Na)
	a = m.M
	b = m.StepsLeft
	goto vM
vN:
	m.StepsLeft = b - 1
	aky = Fn1018(m, jT)
	a = m.M
	b = m.StepsLeft
	Nb = aky
	goto vO
vP:
	*(*int32)(unsafe.Add(a, uint32(ez)+20)) = jU
	*(*int32)(unsafe.Add(a, uint32(ez)+16)) = 25543276
	Ud = *(*int64)(unsafe.Add(a, uint32(c+48)))
	*(*int64)(unsafe.Add(a, uint32(ez)+8)) = Ud
	*(*int64)(unsafe.Add(a, uint32(ez)+24)) = Ud
	n9 = 0
	m.StepsLeft = b - 1
	Fn8631(m, ez+8, n9, n9, ez+16, n9, n9, Ne)
	a = m.M
	b = m.StepsLeft
	goto vQ
eL:
	akW = *(*int32)(unsafe.Add(a, uint32(t)))
	akX = *(*int32)(unsafe.Add(a, uint32(akW)+8))
	m.StepsLeft = b - 1
	m.T0[akX].(func(*base.Module, int32, int32, int32))(m, t, 8582501, 1)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(c)+440))
	akY = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	switch akY - 66 {
	case 0:
		goto wH
	default:
	case 2:
		goto wI
	case 4:
		goto wJ
	case 18:
		goto wK
	case 23:
		goto wL
	case 24:
		goto wM
	}
b:
	alb = *(*int32)(unsafe.Add(a, uint32(c)+492))
	alc = *(*int32)(unsafe.Add(a, uint32(t)))
	ald = *(*int32)(unsafe.Add(a, uint32(alc)+8))
	m.StepsLeft = b - 1
	m.T0[ald].(func(*base.Module, int32, int32, int32))(m, t, aT, alb)
	a = m.M
	b = m.StepsLeft
	goto w
vU:
	akT = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	if 9 < uint32((akT-48)&255) {
		goto w
	}
	akU = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+1)))
	if 9 < uint32((akU-48)&255) {
		goto w
	}
	akV = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+2)))
	if uint32((akV-48)&255) < 10 {
		goto eL
	}
	goto w
vT:
	akR = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	if 25 < uint32((akR&223-65)&255) {
		goto w
	}
	akS = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+1)))
	if 26 <= uint32((akS&223-65)&255) {
		goto w
	}
	goto eL
vR:
	m.StepsLeft = b - 1
	akQ = Fn1018(m, hs)
	a = m.M
	b = m.StepsLeft
	Nf = akQ
	goto vS
af:
	Ng = ht*3 + 25807552
	m.StepsLeft = b - 1
	ale = Fn1018(m, Ng)
	a = m.M
	b = m.StepsLeft
	alf = *(*int32)(unsafe.Add(a, uint32(t)))
	alg = *(*int32)(unsafe.Add(a, uint32(alf)+8))
	m.StepsLeft = b - 1
	m.T0[alg].(func(*base.Module, int32, int32, int32))(m, t, Ng, ale)
	a = m.M
	b = m.StepsLeft
	goto w
wM:
	ak9 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	if ak9 != 82 {
		goto b
	}
	ala = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+2)))
	if ala != 0 {
		goto b
	}
	ht = 11
	goto af
wL:
	ak7 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	if ak7 != 68 {
		goto b
	}
	ak8 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+2)))
	if ak8 != 0 {
		goto b
	}
	ht = 9
	goto af
wK:
	ak5 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	if ak5 != 80 {
		goto b
	}
	ak6 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+2)))
	if ak6 != 0 {
		goto b
	}
	ht = 7
	goto af
wJ:
	ak3 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	if ak3 != 88 {
		goto b
	}
	ak4 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+2)))
	if ak4 != 0 {
		goto b
	}
	ht = 5
	goto af
wI:
	ak1 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	if ak1 != 68 {
		goto b
	}
	ak2 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+2)))
	if ak2 != 0 {
		goto b
	}
	ht = 3
	goto af
wH:
	akZ = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	if akZ != 85 {
		goto b
	}
	ak0 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+2)))
	if ak0 != 0 {
		goto b
	}
	ht = 1
	goto af
vV:
	*(*int32)(unsafe.Add(a, uint32(eA)+20)) = jV
	*(*int32)(unsafe.Add(a, uint32(eA)+16)) = 25543276
	Ue = *(*int64)(unsafe.Add(a, uint32(c+Ni)))
	*(*int64)(unsafe.Add(a, uint32(eA)+8)) = Ue
	*(*int64)(unsafe.Add(a, uint32(eA)+24)) = Ue
	ob = 0
	m.StepsLeft = b - 1
	Fn8631(m, eA+8, ob, ob, ob, eA+16, ob, Nj)
	a = m.M
	b = m.StepsLeft
	goto vW
aP:
	aly = int32(*(*uint8)(unsafe.Add(a, uint32(c)+448)))
	if aly == 0 {
		goto eM
	}
	N4 = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if N4 == 25542640 {
		goto eM
	}
	m.StepsLeft = b - 1
	Fn1062(m, N4)
	a = m.M
	b = m.StepsLeft
eM:
	alz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < alz {
		a4 = E
		aK = c
		a5 = q
		a6 = k
		a7 = z
		a8 = j
		a9 = Q
		ba = ao
		bb = W
		bc = F
		bd = R
		be = S
		bf = G
		bg = ah
		bh = T
		bi = H
		bj = U
		bk = V
		bl = I
		bm = J
		goto d
	}
	N5 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+404)) = uint8(f2)
	w5 = 8
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = w5
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = f2
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = c + 408
	*(*uint8)(unsafe.Add(a, uint32(c)+356)) = uint8(f2)
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = w5
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = c + 360
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = f2
	*(*uint8)(unsafe.Add(a, uint32(c)+308)) = uint8(f2)
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = w5
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = c + 312
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = f2
	m.StepsLeft = b - 1
	b6 = Fn8637(m, N5, k)
	a = m.M
	b = m.StepsLeft
	N6 = jY ^ -1
	N7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if N6&base.B2i32(f2 < N7) != 0 {
		ka = E
		kb = c
		kc = q
		kd = k
		ke = z
		kf = j
		kg = Q
		kh = ao
		ki = t
		kj = W
		kk = F
		kl = R
		km = S
		kn = G
		ko = ah
		kp = T
		kq = b6
		kr = H
		ks = U
		kt = V
		ku = I
		kv = J
		goto cj
	}
	if N6&base.B2i32(b6 == 0) != 0 {
		hP = E
		r = c
		hQ = q
		gx = k
		hR = z
		hS = j
		hT = Q
		hU = ao
		aV = t
		hV = W
		hW = F
		hX = R
		hY = S
		hZ = G
		h0 = ah
		h1 = T
		h2 = H
		h3 = U
		h4 = V
		h5 = I
		h6 = J
		goto eN
	}
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = eD
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(eD)
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = c + 260
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = eD
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = eD
	if base.B2i32(b6 == eD)|base.B2i32(eD < N7) != 0 {
		eI = E
		ai = c
		hM = eD
		eJ = q
		dc = k
		eK = z
		eL = j
		eM = Q
		eN = ao
		ag = t
		eO = W
		eP = F
		eQ = R
		eR = S
		eS = G
		eT = ah
		eU = T
		eV = b6
		eW = H
		eX = U
		eY = V
		eZ = I
		e0 = J
		goto as
	}
	N8 = 0
	f3 = N8
	aH = eD
	c9 = N8
wN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N9 = *(*int32)(unsafe.Add(a, uint32(b6)+20))
	if N9 == 0 {
		goto wO
	}
	Oa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = Oa
	Ob = c + 440
	m.StepsLeft = b - 1
	bz = m.T0[N9].(func(*base.Module, int32, int32, int32) int32)(m, b6, Ob, k)
	a = m.M
	b = m.StepsLeft
	if bz == Oa {
		eI = E
		ai = c
		hM = aH
		eJ = q
		dc = k
		eK = z
		eL = j
		eM = Q
		eN = ao
		ag = t
		eO = W
		eP = F
		eQ = R
		eR = S
		eS = G
		eT = ah
		eU = T
		eV = b6
		eW = H
		eX = U
		eY = V
		eZ = I
		e0 = J
		goto as
	}
	m.StepsLeft = b - 1
	alA = Fn1018(m, bz)
	a = m.M
	b = m.StepsLeft
	w6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = w6
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = c + 449
	*(*uint16)(unsafe.Add(a, uint32(c)+448)) = uint16(w6)
	Oc = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if Oc <= w6 {
		goto wP
	}
	Oe = Oc
wQ:
	if Oe == 7 {
		goto wR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 0
	hJ = f3
	eH = aH
	hK = 2
	hL = c9
at:
	anf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+448)))
	if anf == 0 {
		goto eO
	}
	PX = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if PX == 25542640 {
		goto eO
	}
	m.StepsLeft = b - 1
	Fn1062(m, PX)
	a = m.M
	b = m.StepsLeft
eO:
	switch hK {
	case 0, 2:
		goto wS
	default:
		gb = E
		bA = c
		gc = q
		gd = k
		ge = z
		gf = j
		gg = Q
		gh = ao
		gi = t
		gj = W
		gk = F
		gl = R
		gm = S
		gn = G
		gp = ah
		gq = T
		gr = b6
		gs = H
		gt = U
		gu = V
		gv = I
		gw = J
	case 3:
		eI = E
		ai = c
		hM = eH
		eJ = q
		dc = k
		eK = z
		eL = j
		eM = Q
		eN = ao
		ag = t
		eO = W
		eP = F
		eQ = R
		eR = S
		eS = G
		eT = ah
		eU = T
		eV = b6
		eW = H
		eX = U
		eY = V
		eZ = I
		e0 = J
		goto as
	}
aQ:
	Qr = *(*int32)(unsafe.Add(a, uint32(bA)+244))
	if 0 < Qr {
		goto wT
	}
wU:
	anR = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+256)))
	if anR == 0 {
		ka = gb
		kb = bA
		kc = gc
		kd = gd
		ke = ge
		kf = gf
		kg = gg
		kh = gh
		ki = gi
		kj = gj
		kk = gk
		kl = gl
		km = gm
		kn = gn
		ko = gp
		kp = gq
		kq = gr
		kr = gs
		ks = gt
		kt = gu
		ku = gv
		kv = gw
		goto cj
	}
	Qx = *(*int32)(unsafe.Add(a, uint32(bA)+248))
	if Qx == 25542640 {
		ka = gb
		kb = bA
		kc = gc
		kd = gd
		ke = ge
		kf = gf
		kg = gg
		kh = gh
		ki = gi
		kj = gj
		kk = gk
		kl = gl
		km = gm
		kn = gn
		ko = gp
		kp = gq
		kq = gr
		kr = gs
		ks = gt
		kt = gu
		ku = gv
		kv = gw
		goto cj
	}
	m.StepsLeft = b - 1
	Fn1062(m, Qx)
	a = m.M
	b = m.StepsLeft
	ka = gb
	kb = bA
	kc = gc
	kd = gd
	ke = ge
	kf = gf
	kg = gg
	kh = gh
	ki = gi
	kj = gj
	kk = gk
	kl = gl
	km = gm
	kn = gn
	ko = gp
	kp = gq
	kq = gr
	kr = gs
	ks = gt
	kt = gu
	ku = gv
	kv = gw
cj:
	if kq == 0 {
		hP = ka
		r = kb
		hQ = kc
		gx = kd
		hR = ke
		hS = kf
		hT = kg
		hU = kh
		aV = ki
		hV = kj
		hW = kk
		hX = kl
		hY = km
		hZ = kn
		h0 = ko
		h1 = kp
		h2 = kr
		h3 = ks
		h4 = kt
		h5 = ku
		h6 = kv
		goto eN
	}
	m.StepsLeft = b - 1
	Fn8586(m, kq)
	a = m.M
	b = m.StepsLeft
	hP = ka
	r = kb
	hQ = kc
	gx = kd
	hR = ke
	hS = kf
	hT = kg
	hU = kh
	aV = ki
	hV = kj
	hW = kk
	hX = kl
	hY = km
	hZ = kn
	h0 = ko
	h1 = kp
	h2 = kr
	h3 = ks
	h4 = kt
	h5 = ku
	h6 = kv
eN:
	Qy = *(*int32)(unsafe.Add(a, uint32(r)+296))
	if 0 < Qy {
		goto wV
	}
wW:
	anV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+308)))
	if anV == 0 {
		goto eP
	}
	QE = *(*int32)(unsafe.Add(a, uint32(r)+300))
	if QE == 25542640 {
		goto eP
	}
	m.StepsLeft = b - 1
	Fn1062(m, QE)
	a = m.M
	b = m.StepsLeft
eP:
	QF = *(*int32)(unsafe.Add(a, uint32(r)+344))
	if 0 < QF {
		goto wX
	}
wY:
	anY = int32(*(*uint8)(unsafe.Add(a, uint32(r)+356)))
	if anY == 0 {
		goto eQ
	}
	QL = *(*int32)(unsafe.Add(a, uint32(r)+348))
	if QL == 25542640 {
		goto eQ
	}
	m.StepsLeft = b - 1
	Fn1062(m, QL)
	a = m.M
	b = m.StepsLeft
eQ:
	QM = *(*int32)(unsafe.Add(a, uint32(r)+392))
	if 0 < QM {
		goto wZ
	}
w0:
	an1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+404)))
	if an1 == 0 {
		goto eR
	}
	QS = *(*int32)(unsafe.Add(a, uint32(r)+396))
	if QS == 25542640 {
		goto eR
	}
	m.StepsLeft = b - 1
	Fn1062(m, QS)
	a = m.M
	b = m.StepsLeft
eR:
	an2 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 0 < an2 {
		a4 = hP
		aK = r
		a5 = hQ
		a6 = gx
		a7 = hR
		a8 = hS
		a9 = hT
		ba = hU
		bb = hV
		bc = hW
		bd = hX
		be = hY
		bf = hZ
		bg = h0
		bh = h1
		bi = h2
		bj = h3
		bk = h4
		bl = h5
		bm = h6
		goto d
	}
	an3 = *(*int32)(unsafe.Add(a, uint32(r)+88))
	an4 = *(*int32)(unsafe.Add(a, uint32(r)+140))
	*(*int32)(unsafe.Add(a, uint32(r)+188)) = an4
	*(*int32)(unsafe.Add(a, uint32(r)+184)) = an3
	oO = 0
	*(*int32)(unsafe.Add(a, uint32(r)+392)) = oO
	arc = *(*int64)(unsafe.Add(a, uint32(r)+184))
	*(*int64)(unsafe.Add(a, uint32(r))) = arc
	kx = r + 440
	QT = r + 392
	an5 = m.G0
	e1 = an5 - 32
	m.G0 = e1
	*(*int32)(unsafe.Add(a, uint32(kx)+52)) = oO
	*(*int32)(unsafe.Add(a, uint32(kx)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(kx)+8)) = uint16(oO)
	*(*int32)(unsafe.Add(a, uint32(kx))) = r + 449
	an6 = *(*int32)(unsafe.Add(a, uint32(QT)))
	if an6 <= oO {
		goto w1
	}
w2:
	m.G0 = e1 + 32
	an7 = *(*int32)(unsafe.Add(a, uint32(r)+392))
	if 0 < an7 {
		goto aR
	}
	an8 = *(*int32)(unsafe.Add(a, uint32(r)+492))
	if an8 == 0 {
		goto aR
	}
	an9 = *(*int32)(unsafe.Add(a, uint32(r)+440))
	QU = an9
	yO = 1
w3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = 0
	h7 = QU
w4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(h7))))
	QV = 0
	if base.B2i32(base.B2i32(h8 == QV)|base.B2i32(h8 == 95) == QV)&base.B2i32(h8 != 45) != 0 {
		goto w5
	}
	if h8 != 0 {
		goto w6
	}
w7:
	if at == 0 {
		Rh = yO
		goto eS
	}
	QX = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if QX != 0 {
		goto w8
	}
w9:
	m.StepsLeft = b - 1
	e2 = Fn1018(m, at)
	a = m.M
	b = m.StepsLeft
	if 7 < uint32(e2-1) {
		goto y
	}
	Q1 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	Q2 = 255
	if base.B2i32(10 <= uint32((Q1-48)&Q2))&base.B2i32(25 < uint32((Q1&-33-65)&Q2)) != 0 {
		goto y
	}
	if e2 == 1 {
		goto H
	}
	Q3 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	Q4 = 255
	if base.B2i32(10 <= uint32((Q3-48)&Q4))&base.B2i32(25 < uint32((Q3&-33-65)&Q4)) != 0 {
		goto y
	}
	if e2 == 2 {
		goto H
	}
	Q5 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+2)))
	Q6 = 255
	if base.B2i32(10 <= uint32((Q5-48)&Q6))&base.B2i32(25 < uint32((Q5&-33-65)&Q6)) != 0 {
		goto y
	}
	if e2 == 3 {
		goto H
	}
	Q7 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+3)))
	Q8 = 255
	if base.B2i32(10 <= uint32((Q7-48)&Q8))&base.B2i32(25 < uint32((Q7&-33-65)&Q8)) != 0 {
		goto y
	}
	if e2 == 4 {
		goto H
	}
	Q9 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	Ra = 255
	if base.B2i32(10 <= uint32((Q9-48)&Ra))&base.B2i32(25 < uint32((Q9&-33-65)&Ra)) != 0 {
		goto y
	}
	if e2 == 5 {
		goto H
	}
	Rb = int32(*(*uint8)(unsafe.Add(a, uint32(at)+5)))
	Rc = 255
	if base.B2i32(10 <= uint32((Rb-48)&Rc))&base.B2i32(25 < uint32((Rb&-33-65)&Rc)) != 0 {
		goto y
	}
	if e2 == 6 {
		goto H
	}
	Rd = int32(*(*uint8)(unsafe.Add(a, uint32(at)+6)))
	Re = 255
	if base.B2i32(10 <= uint32((Rd-48)&Re))&base.B2i32(25 < uint32((Rd&-33-65)&Re)) != 0 {
		goto y
	}
	if e2 == 7 {
		goto H
	}
	Rf = int32(*(*uint8)(unsafe.Add(a, uint32(at)+7)))
	if uint32((Rf-48)&255) < 10 {
		goto H
	}
	if 26 <= uint32((Rf&-33-65)&255) {
		goto y
	}
H:
	if yO&1 != 0 {
		goto xa
	}
xb:
	aok = *(*int32)(unsafe.Add(a, uint32(aV)))
	aol = *(*int32)(unsafe.Add(a, uint32(aok)+8))
	m.StepsLeft = b - 1
	m.T0[aol].(func(*base.Module, int32, int32, int32))(m, aV, 8582501, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aom = Fn1018(m, at)
	a = m.M
	b = m.StepsLeft
	aon = *(*int32)(unsafe.Add(a, uint32(aV)))
	aoo = *(*int32)(unsafe.Add(a, uint32(aon)+8))
	m.StepsLeft = b - 1
	m.T0[aoo].(func(*base.Module, int32, int32, int32))(m, aV, at, aom)
	a = m.M
	b = m.StepsLeft
	if h8 != 0 {
		Ri = 0
		goto eT
	}
aR:
	aop = int32(*(*uint8)(unsafe.Add(a, uint32(r)+448)))
	if aop == 0 {
		a4 = hP
		aK = r
		a5 = hQ
		a6 = gx
		a7 = hR
		a8 = hS
		a9 = hT
		ba = hU
		bb = hV
		bc = hW
		bd = hX
		be = hY
		bf = hZ
		bg = h0
		bh = h1
		bi = h2
		bj = h3
		bk = h4
		bl = h5
		bm = h6
		goto d
	}
	Rj = *(*int32)(unsafe.Add(a, uint32(r)+440))
	if Rj == 25542640 {
		a4 = hP
		aK = r
		a5 = hQ
		a6 = gx
		a7 = hR
		a8 = hS
		a9 = hT
		ba = hU
		bb = hV
		bc = hW
		bd = hX
		be = hY
		bf = hZ
		bg = h0
		bh = h1
		bi = h2
		bj = h3
		bk = h4
		bl = h5
		bm = h6
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, Rj)
	a = m.M
	b = m.StepsLeft
	a4 = hP
	aK = r
	a5 = hQ
	a6 = gx
	a7 = hR
	a8 = hS
	a9 = hT
	ba = hU
	bb = hV
	bc = hW
	bd = hX
	be = hY
	bf = hZ
	bg = h0
	bh = h1
	bi = h2
	bj = h3
	bk = h4
	bl = h5
	bm = h6
	goto d
ck:
	if f1 == 0 {
		goto eU
	}
	als = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < als {
		goto eU
	}
	jX = f1
xc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	NV = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	if NV != 0 {
		goto xd
	}
xe:
	w4 = f1
xf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	alt = *(*int32)(unsafe.Add(a, uint32(t)))
	alu = *(*int32)(unsafe.Add(a, uint32(alt)+8))
	m.StepsLeft = b - 1
	m.T0[alu].(func(*base.Module, int32, int32, int32))(m, t, 8582501, 1)
	a = m.M
	b = m.StepsLeft
	N1 = *(*int32)(unsafe.Add(a, uint32(w4)))
	m.StepsLeft = b - 1
	alv = Fn1018(m, N1)
	a = m.M
	b = m.StepsLeft
	alw = *(*int32)(unsafe.Add(a, uint32(t)))
	alx = *(*int32)(unsafe.Add(a, uint32(alw)+8))
	m.StepsLeft = b - 1
	m.T0[alx].(func(*base.Module, int32, int32, int32))(m, t, N1, alv)
	a = m.M
	b = m.StepsLeft
	N2 = *(*int32)(unsafe.Add(a, uint32(w4)+4))
	if N2 != 0 {
		w4 = N2
		goto xf
	}
eU:
	if f1 == 0 {
		jY = og
		goto aP
	}
	oj = f1
xg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N3 = *(*int32)(unsafe.Add(a, uint32(oj)+4))
	if oj != 25542640 {
		goto xh
	}
xi:
	if N3 != 0 {
		oj = N3
		goto xg
	}
	jY = og
	goto aP
xj:
	f1 = jW
	og = a2
	goto ck
a:
	goto xj
eV:
	af = NT
	eB = eB + 1
	ap = NU
	goto eC
cl:
	NT = 0
	NU = wV
	goto eV
h:
	if dD == 0 {
		a2 = ap
		goto a
	}
	wV = ap
	goto cl
eW:
	m.StepsLeft = b - 1
	alq = Fn8654(m, af, -1)
	a = m.M
	b = m.StepsLeft
	if alq != 0 {
		goto xk
	}
	m.StepsLeft = b - 1
	eC = Fn1018(m, af)
	a = m.M
	b = m.StepsLeft
	if 7 < uint32(eC-1) {
		goto h
	}
	ND = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	NE = 255
	if base.B2i32(10 <= uint32((ND-48)&NE))&base.B2i32(25 < uint32((ND&-33-65)&NE)) != 0 {
		goto h
	}
	if eC == 1 {
		a2 = ap
		goto a
	}
	NF = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	NG = 255
	if base.B2i32(10 <= uint32((NF-48)&NG))&base.B2i32(25 < uint32((NF&-33-65)&NG)) != 0 {
		goto h
	}
	if eC == 2 {
		a2 = ap
		goto a
	}
	NH = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	NI = 255
	if base.B2i32(10 <= uint32((NH-48)&NI))&base.B2i32(25 < uint32((NH&-33-65)&NI)) != 0 {
		goto h
	}
	if eC == 3 {
		a2 = ap
		goto a
	}
	NJ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	NK = 255
	if base.B2i32(10 <= uint32((NJ-48)&NK))&base.B2i32(25 < uint32((NJ&-33-65)&NK)) != 0 {
		goto h
	}
	if eC == 4 {
		a2 = ap
		goto a
	}
	NL = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	NM = 255
	if base.B2i32(10 <= uint32((NL-48)&NM))&base.B2i32(25 < uint32((NL&-33-65)&NM)) != 0 {
		goto h
	}
	if eC == 5 {
		a2 = ap
		goto a
	}
	NN = int32(*(*uint8)(unsafe.Add(a, uint32(af)+5)))
	NO = 255
	if base.B2i32(10 <= uint32((NN-48)&NO))&base.B2i32(25 < uint32((NN&-33-65)&NO)) != 0 {
		goto h
	}
	if eC == 6 {
		a2 = ap
		goto a
	}
	NP = int32(*(*uint8)(unsafe.Add(a, uint32(af)+6)))
	NQ = 255
	if base.B2i32(10 <= uint32((NP-48)&NQ))&base.B2i32(25 < uint32((NP&-33-65)&NQ)) != 0 {
		goto h
	}
	if eC == 7 {
		a2 = ap
		goto a
	}
	NR = int32(*(*uint8)(unsafe.Add(a, uint32(af)+7)))
	NS = 255
	if base.B2i32(dD == 0)|(base.B2i32(uint32((NR-48)&NS) < 10)|base.B2i32(uint32((NR&-33-65)&NS) < 26)) != 0 {
		a2 = ap
		goto a
	}
	wV = ap
	goto cl
vY:
	if dD != 0 {
		goto xl
	}
xm:
	if af != 0 {
		goto xn
	}
	goto h
xl:
	alp = 0
	*(*uint8)(unsafe.Add(a, uint32(eB))) = uint8(alp)
	goto xm
xo:
	oc = No
	wH = af
xp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((oc-65)&255) < 26 {
		goto xq
	}
	Np = oc
xr:
	*(*uint8)(unsafe.Add(a, uint32(wH))) = uint8(Np)
	Nq = wH + 1
	Nr = int32(*(*uint8)(unsafe.Add(a, uint32(Nq))))
	if Nr != 0 {
		oc = Nr
		wH = Nq
		goto xp
	}
	goto eW
xn:
	No = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if No != 0 {
		goto xo
	}
	goto eW
xq:
	Np = oc | 32
	goto xr
vZ:
	Ns = af
	goto v0
xs:
	m.StepsLeft = b - 1
	Fn1062(m, c8)
	a = m.M
	b = m.StepsLeft
	goto h
xk:
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	Nt = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if base.B2i32(wI == 0)|base.B2i32(wI != Nt) != 0 {
		wM = wI
		wN = Nt
		goto eX
	}
	wJ = af + 1
	wK = 25807589
xt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(wK))))
	od = int32(*(*uint8)(unsafe.Add(a, uint32(wJ))))
	if od == 0 {
		wM = od
		wN = wL
		goto eX
	}
	Nu = 1
	if od == wL {
		wJ = wJ + Nu
		wK = wK + Nu
		goto xt
	}
	wM = od
	wN = wL
eX:
	if wM-wN == 0 {
		goto xu
	}
xv:
	m.StepsLeft = b - 1
	c8 = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	Nv = *(*int32)(unsafe.Add(a, uint32(k)))
	Nw = 0
	if c8|base.B2i32(Nw < Nv) == Nw {
		goto xw
	}
	if Nv <= 0 {
		goto xx
	}
	if c8 == 0 {
		a2 = ap
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, c8)
	a = m.M
	b = m.StepsLeft
	a2 = ap
	goto a
xy:
	NC = 1
	if dD == 0 {
		a2 = NC
		goto a
	}
	wV = NC
	goto cl
xu:
	alr = *(*int32)(unsafe.Add(a, uint32(c)+492))
	if alr == 5 {
		goto xy
	}
	goto xv
xw:
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
	f1 = jW
	og = ap
	goto ck
xx:
	*(*int32)(unsafe.Add(a, uint32(c8))) = af
	if jW == 0 {
		goto xz
	}
	oe = jW
xA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nx = *(*int32)(unsafe.Add(a, uint32(oe)))
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	Ny = int32(*(*uint8)(unsafe.Add(a, uint32(Nx))))
	if base.B2i32(wO == 0)|base.B2i32(wO != Ny) != 0 {
		wS = wO
		wT = Ny
		goto eY
	}
	Nz = 1
	wP = af + Nz
	wQ = Nx + Nz
xB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(wQ))))
	of = int32(*(*uint8)(unsafe.Add(a, uint32(wP))))
	if of == 0 {
		wS = of
		wT = wR
		goto eY
	}
	NA = 1
	if of == wR {
		wP = wP + NA
		wQ = wQ + NA
		goto xB
	}
	wS = of
	wT = wR
eY:
	if wS-wT == 0 {
		goto xs
	}
	NB = *(*int32)(unsafe.Add(a, uint32(oe)+4))
	if NB != 0 {
		oe = NB
		goto xA
	}
	wU = 0
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = wU
	*(*int32)(unsafe.Add(a, uint32(oe)+4)) = c8
	if dD == wU {
		a2 = ap
		goto a
	}
	NT = wU
	NU = ap
	goto eV
xz:
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = 0
	if dD != 0 {
		jW = c8
		Nm = eB + 1
		Nn = ap
		goto vX
	}
	f1 = c8
	og = ap
	goto ck
xd:
	oh = NV
xC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wW = *(*int32)(unsafe.Add(a, uint32(jX)))
	wX = *(*int32)(unsafe.Add(a, uint32(oh)))
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(wW))))
	NW = int32(*(*uint8)(unsafe.Add(a, uint32(wX))))
	if base.B2i32(wY == 0)|base.B2i32(wY != NW) != 0 {
		w2 = wY
		w3 = NW
		goto eZ
	}
	NX = 1
	wZ = wW + NX
	w0 = wX + NX
xD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(w0))))
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(wZ))))
	if oi == 0 {
		w2 = oi
		w3 = w1
		goto eZ
	}
	NY = 1
	if oi == w1 {
		wZ = wZ + NY
		w0 = w0 + NY
		goto xD
	}
	w2 = oi
	w3 = w1
eZ:
	if 0 < w2-w3 {
		goto xE
	}
xF:
	NZ = *(*int32)(unsafe.Add(a, uint32(oh)+4))
	if NZ != 0 {
		oh = NZ
		goto xC
	}
	N0 = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	if N0 != 0 {
		jX = N0
		goto xc
	}
	goto xe
xE:
	*(*int32)(unsafe.Add(a, uint32(jX))) = wX
	*(*int32)(unsafe.Add(a, uint32(oh))) = wW
	goto xF
xh:
	m.StepsLeft = b - 1
	Fn1062(m, oj)
	a = m.M
	b = m.StepsLeft
	goto xi
as:
	if jY != 0 {
		goto xG
	}
xH:
	ant = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 0 < ant {
		gb = eI
		bA = ai
		gc = eJ
		gd = dc
		ge = eK
		gf = eL
		gg = eM
		gh = eN
		gi = ag
		gj = eO
		gk = eP
		gl = eQ
		gm = eR
		gn = eS
		gp = eT
		gq = eU
		gr = eV
		gs = eW
		gt = eX
		gu = eY
		gv = eZ
		gw = e0
		goto aQ
	}
	Qc = *(*int32)(unsafe.Add(a, uint32(ai)+292))
	if Qc == 0 {
		gb = eI
		bA = ai
		gc = eJ
		gd = dc
		ge = eK
		gf = eL
		gg = eM
		gh = eN
		gi = ag
		gj = eO
		gk = eP
		gl = eQ
		gm = eR
		gn = eS
		gp = eT
		gq = eU
		gr = eV
		gs = eW
		gt = eX
		gu = eY
		gv = eZ
		gw = e0
		goto aQ
	}
	ga = Qc
	Qd = 0
xI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yj = *(*int32)(unsafe.Add(a, uint32(ga)))
	if Qd&1 == 0 {
		goto xJ
	}
	Qe = yj
xK:
	yk = Qe
	Qf = 1
xL:
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(yk))))
	Qg = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if base.B2i32(yl == 0)|base.B2i32(yl != Qg) != 0 {
		yp = yl
		yq = Qg
		goto e0
	}
	ym = yk + 1
	yn = 25807595
xM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(yn))))
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(ym))))
	if oK == 0 {
		yp = oK
		yq = yo
		goto e0
	}
	Qh = 1
	if oK == yo {
		ym = ym + Qh
		yn = yn + Qh
		goto xM
	}
	yp = oK
	yq = yo
e0:
	if yp-yq == 0 {
		goto xN
	}
	anE = *(*int32)(unsafe.Add(a, uint32(ag)))
	anF = *(*int32)(unsafe.Add(a, uint32(anE)+8))
	m.StepsLeft = b - 1
	m.T0[anF].(func(*base.Module, int32, int32, int32))(m, ag, 8582501, 1)
	a = m.M
	b = m.StepsLeft
	Qk = *(*int32)(unsafe.Add(a, uint32(ga)))
	m.StepsLeft = b - 1
	anG = Fn1018(m, Qk)
	a = m.M
	b = m.StepsLeft
	anH = *(*int32)(unsafe.Add(a, uint32(ag)))
	anI = *(*int32)(unsafe.Add(a, uint32(anH)+8))
	m.StepsLeft = b - 1
	m.T0[anI].(func(*base.Module, int32, int32, int32))(m, ag, Qk, anG)
	a = m.M
	b = m.StepsLeft
	oL = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(oL))))
	Ql = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if base.B2i32(ys == 0)|base.B2i32(ys != Ql) != 0 {
		yw = ys
		yx = Ql
		goto e1
	}
	yt = oL + 1
	yu = 8500504
xO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yv = int32(*(*uint8)(unsafe.Add(a, uint32(yu))))
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(yt))))
	if oM == 0 {
		yw = oM
		yx = yv
		goto e1
	}
	Qm = 1
	if oM == yv {
		yt = yt + Qm
		yu = yu + Qm
		goto xO
	}
	yw = oM
	yx = yv
e1:
	if yw-yx == 0 {
		goto aS
	}
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(oL))))
	Qn = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if base.B2i32(yy == 0)|base.B2i32(yy != Qn) != 0 {
		yC = yy
		yD = Qn
		goto e2
	}
	yz = oL + 1
	yA = 25807608
xP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(yA))))
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(yz))))
	if oN == 0 {
		yC = oN
		yD = yB
		goto e2
	}
	Qo = 1
	if oN == yB {
		yz = yz + Qo
		yA = yA + Qo
		goto xP
	}
	yC = oN
	yD = yB
e2:
	if yC-yD == 0 {
		goto aS
	}
	anJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	anK = *(*int32)(unsafe.Add(a, uint32(anJ)+8))
	m.StepsLeft = b - 1
	m.T0[anK].(func(*base.Module, int32, int32, int32))(m, ag, 8582501, 1)
	a = m.M
	b = m.StepsLeft
	Qp = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	m.StepsLeft = b - 1
	anL = Fn1018(m, Qp)
	a = m.M
	b = m.StepsLeft
	anM = *(*int32)(unsafe.Add(a, uint32(ag)))
	anN = *(*int32)(unsafe.Add(a, uint32(anM)+8))
	m.StepsLeft = b - 1
	m.T0[anN].(func(*base.Module, int32, int32, int32))(m, ag, Qp, anL)
	a = m.M
	b = m.StepsLeft
aS:
	Qq = *(*int32)(unsafe.Add(a, uint32(ga)+8))
	if Qq != 0 {
		ga = Qq
		Qd = Qf
		goto xI
	}
	gb = eI
	bA = ai
	gc = eJ
	gd = dc
	ge = eK
	gf = eL
	gg = eM
	gh = eN
	gi = ag
	gj = eO
	gk = eP
	gl = eQ
	gm = eR
	gn = eS
	gp = eT
	gq = eU
	gr = eV
	gs = eW
	gt = eX
	gu = eY
	gv = eZ
	gw = e0
	goto aQ
xQ:
	eI = E
	ai = c
	hM = eH
	eJ = q
	dc = k
	eK = z
	eL = j
	eM = Q
	eN = ao
	ag = t
	eO = W
	eP = F
	eQ = R
	eR = S
	eS = G
	eT = ah
	eU = T
	eV = b6
	eW = H
	eX = U
	eY = V
	eZ = I
	e0 = J
	goto as
wO:
	*(*int32)(unsafe.Add(a, uint32(k))) = 16
	eI = E
	ai = c
	hM = aH
	eJ = q
	dc = k
	eK = z
	eL = j
	eM = Q
	eN = ao
	ag = t
	eO = W
	eP = F
	eQ = R
	eR = S
	eS = G
	eT = ah
	eU = T
	eV = b6
	eW = H
	eX = U
	eY = V
	eZ = I
	e0 = J
	goto as
xR:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+492))
	m.StepsLeft = b - 1
	w7 = Fn1018(m, bz)
	a = m.M
	b = m.StepsLeft
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	Of = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if base.B2i32(w8 == 0)|base.B2i32(w8 != Of) != 0 {
		xc = w8
		xd = Of
		goto e3
	}
	w9 = bz + 1
	xa = 25807595
xS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(xa))))
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(w9))))
	if ok == 0 {
		xc = ok
		xd = xb
		goto e3
	}
	Og = 1
	if ok == xb {
		w9 = w9 + Og
		xa = xa + Og
		goto xS
	}
	xc = ok
	xd = xb
e3:
	if xc-xd == 0 {
		goto xT
	}
	if 2 <= w7 {
		goto xU
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if hC == 120 {
		goto xV
	}
	Pr = 65
	xL = 255
	if uint32((hC-Pr)&xL) < 26 {
		goto xW
	}
	Ps = hC
xX:
	if base.B2i32(25 < uint32((hC&223-Pr)&xL))&base.B2i32(10 <= uint32((hC-48)&xL))|base.B2i32(w7 != 1)|base.B2i32(Ps == 120) == 0 {
		goto xY
	}
e4:
	hJ = f3
	eH = aH
	hK = 2
	hL = c9
	goto at
wP:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = Ob
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = alA
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = bz
	aq4 = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aq4
	m.StepsLeft = b - 1
	Fn8629(m, N5, c+32, c+164, c+240)
	a = m.M
	b = m.StepsLeft
	Od = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if Od <= 0 {
		goto xR
	}
	Oe = Od
	goto wQ
wR:
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
	hJ = f3
	eH = aH
	hK = 3
	hL = c9
	goto at
e5:
	*(*int32)(unsafe.Add(a, uint32(k))) = PW
	hJ = j0
	eH = aH
	hK = 3
	hL = c9
	goto at
aT:
	hJ = oD
	eH = oE
	hK = oF
	hL = oG
	goto at
ag:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+352))
	am3 = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if hH == am3 {
		goto xZ
	}
x0:
	xS = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(12)))
	m.StepsLeft = b - 1
	aI = Fn1061(m, xS)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		goto e6
	}
	am7 = int32(*(*uint8)(unsafe.Add(a, uint32(aI-4))))
	PO = 0
	if base.B2i32(am7&3 == PO)|base.B2i32(xS == PO) != 0 {
		goto e6
	}
	base.MemoryFill(m, aI, int32(0), xS)
e6:
	PP = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = PP + 1
	am8 = *(*int32)(unsafe.Add(a, uint32(c)+348))
	PQ = am8 + PP<<2
	if aI != 0 {
		goto x1
	}
	*(*int32)(unsafe.Add(a, uint32(PQ))) = 0
e7:
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
	x5 = 3
e8:
	oD = f4
	oE = hG
	oF = x5
	oG = f5
	goto aT
xT:
	if b7 <= 0 {
		goto x2
	}
	ol = 0
	a3 = aH
x3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Oh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = Oh
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = c + 193
	*(*uint16)(unsafe.Add(a, uint32(c)+192)) = uint16(Oh)
	if b7 <= ol {
		oo = ol
		goto e9
	}
	om = ol
x4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	alB = *(*int32)(unsafe.Add(a, uint32(c)+440))
	Oi = int32(*(*uint8)(unsafe.Add(a, uint32(alB+om))))
	if Oi == 45 {
		goto x5
	}
	aU = c + 184
	alC = *(*int32)(unsafe.Add(a, uint32(c)+236))
	eE = alC + 2
	Oj = 0
	alD = *(*int32)(unsafe.Add(a, uint32(k)))
	if Oj < alD {
		xl = Oj
		goto cm
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if eE <= hu {
		xl = 1
		goto cm
	}
	xe = *(*int32)(unsafe.Add(a, uint32(aU)+52))
	on = xe + 1
	hv = eE + hu
	if base.B2i32(hv <= eE)|base.B2i32(hv <= 0) != 0 {
		goto fa
	}
	m.StepsLeft = b - 1
	xf = Fn1061(m, hv)
	a = m.M
	b = m.StepsLeft
	if xf == 0 {
		goto fa
	}
	if xe < 0 {
		goto fb
	}
	if on < hu {
		goto x6
	}
	xg = hu
x7:
	if xg < hv {
		goto x8
	}
	xh = hv
x9:
	if xh == 0 {
		goto fb
	}
	alE = *(*int32)(unsafe.Add(a, uint32(aU)))
	base.MemoryCopy(m, xf, alE, xh)
fb:
	alF = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	if alF == 0 {
		goto fc
	}
	Ok = *(*int32)(unsafe.Add(a, uint32(aU)))
	if Ok == 25542640 {
		goto fc
	}
	m.StepsLeft = b - 1
	Fn1062(m, Ok)
	a = m.M
	b = m.StepsLeft
fc:
	Ol = 1
	*(*uint8)(unsafe.Add(a, uint32(aU)+8)) = uint8(Ol)
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = hv
	*(*int32)(unsafe.Add(a, uint32(aU))) = xf
	xm = Ol
fd:
	if xm != 0 {
		goto ya
	}
yb:
	Op = om + 1
	if b7 != Op {
		om = Op
		goto x4
	}
	oo = b7
e9:
	alM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < alM {
		goto yc
	}
	op = 5
	alN = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if base.B2i32(alN == 0)&base.B2i32(b7 <= oo) != 0 {
		ca = a3
		cb = op
		goto I
	}
	hw = *(*int32)(unsafe.Add(a, uint32(c)+400))
	alO = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if hw == alO {
		goto yd
	}
ye:
	m.StepsLeft = b - 1
	b8 = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if b8 != 0 {
		goto yf
	}
	Ov = *(*int32)(unsafe.Add(a, uint32(c)+392))
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = Ov + 1
	alS = *(*int32)(unsafe.Add(a, uint32(c)+396))
	*(*int32)(unsafe.Add(a, uint32(alS+Ov<<2))) = 0
fe:
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
	ca = a3
	cb = op
I:
	al3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	if al3 == 0 {
		goto ff
	}
	OV = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if OV == 25542640 {
		goto ff
	}
	m.StepsLeft = b - 1
	Fn1062(m, OV)
	a = m.M
	b = m.StepsLeft
ff:
	if cb == 0 {
		ol = oo
		a3 = ca
		goto x3
	}
	if cb != 5 {
		oD = f3
		oE = ca
		oF = cb
		oG = c9
		goto aT
	}
	f4 = 25807594
	hG = ca
	f5 = 0
	goto ag
x2:
	f4 = f3
	hG = aH
	f5 = c9
	goto ag
x5:
	oo = om + 1
	goto e9
cm:
	xm = xl
	goto fd
fa:
	if eE <= 0 {
		goto fg
	}
	m.StepsLeft = b - 1
	xi = Fn1061(m, eE)
	a = m.M
	b = m.StepsLeft
	if xi == 0 {
		goto fg
	}
	if xe < 0 {
		goto fh
	}
	if on < hu {
		goto yg
	}
	xj = hu
yh:
	if xj < eE {
		goto yi
	}
	xk = eE
yj:
	if xk == 0 {
		goto fh
	}
	alG = *(*int32)(unsafe.Add(a, uint32(aU)))
	base.MemoryCopy(m, xi, alG, xk)
fh:
	alH = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	if alH == 0 {
		goto fi
	}
	Om = *(*int32)(unsafe.Add(a, uint32(aU)))
	if Om == 25542640 {
		goto fi
	}
	m.StepsLeft = b - 1
	Fn1062(m, Om)
	a = m.M
	b = m.StepsLeft
fi:
	On = 1
	*(*uint8)(unsafe.Add(a, uint32(aU)+8)) = uint8(On)
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = eE
	*(*int32)(unsafe.Add(a, uint32(aU))) = xi
	xm = On
	goto fd
x6:
	xg = on
	goto x7
x8:
	xh = xg
	goto x9
fg:
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
	xl = 0
	goto cm
yg:
	xj = on
	goto yh
yi:
	xk = xj
	goto yj
ya:
	Oo = *(*int32)(unsafe.Add(a, uint32(c)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = Oo + 1
	alI = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*uint8)(unsafe.Add(a, uint32(Oo+alI))) = uint8(Oi)
	alJ = *(*int32)(unsafe.Add(a, uint32(c)+184))
	alK = *(*int32)(unsafe.Add(a, uint32(c)+236))
	alL = 0
	*(*uint8)(unsafe.Add(a, uint32(alJ+alK))) = uint8(alL)
	goto yb
yc:
	ca = a3
	cb = 1
	goto I
yf:
	*(*int64)(unsafe.Add(a, uint32(b8))) = 0
	Ow = *(*int32)(unsafe.Add(a, uint32(c)+392))
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = Ow + 1
	alT = *(*int32)(unsafe.Add(a, uint32(c)+396))
	*(*int32)(unsafe.Add(a, uint32(alT+Ow<<2))) = b8
	b9 = c + 296
	Ox = c + 184
	Oy = 0
	hy = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	alU = *(*int32)(unsafe.Add(a, uint32(b9)))
	if hy == alU {
		goto yk
	}
yl:
	m.StepsLeft = b - 1
	dE = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if dE != 0 {
		goto ym
	}
yn:
	OF = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = OF + 1
	al1 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	*(*int32)(unsafe.Add(a, uint32(al1+OF<<2))) = dE
	oq = dE
fj:
	if oq != 0 {
		goto yo
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
	ca = a3
	cb = op
	goto I
yd:
	if hw == 8 {
		goto yp
	}
	hx = hw << 1
yq:
	if hx <= 0 {
		goto fe
	}
	Oq = hx << 2
	if Oq == 0 {
		goto yr
	}
	m.StepsLeft = b - 1
	Or = Fn1061(m, Oq)
	a = m.M
	b = m.StepsLeft
	if Or == 0 {
		goto fe
	}
	xn = Or
ys:
	if hw <= 0 {
		goto fk
	}
	if uint32(hw) < uint32(hx) {
		goto yt
	}
	Os = hx
yu:
	Ot = Os << 2
	if Ot == 0 {
		goto fk
	}
	alP = *(*int32)(unsafe.Add(a, uint32(c)+396))
	base.MemoryCopy(m, xn, alP, Ot)
fk:
	alQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+404)))
	if alQ == 0 {
		goto fl
	}
	Ou = *(*int32)(unsafe.Add(a, uint32(c)+396))
	if Ou == 25542640 {
		goto fl
	}
	m.StepsLeft = b - 1
	Fn1062(m, Ou)
	a = m.M
	b = m.StepsLeft
fl:
	alR = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+404)) = uint8(alR)
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = hx
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = xn
	goto ye
yp:
	hx = 32
	goto yq
yr:
	xn = 25542640
	goto ys
yt:
	Os = hw
	goto yu
yk:
	if hy == 8 {
		goto yv
	}
	hz = hy << 1
yw:
	if hz <= 0 {
		oq = Oy
		goto fj
	}
	Oz = hz << 2
	if Oz == 0 {
		goto yx
	}
	m.StepsLeft = b - 1
	OA = Fn1061(m, Oz)
	a = m.M
	b = m.StepsLeft
	if OA == 0 {
		oq = Oy
		goto fj
	}
	xo = OA
yy:
	if hy <= 0 {
		goto fm
	}
	if uint32(hy) < uint32(hz) {
		goto yz
	}
	OB = hz
yA:
	OC = OB << 2
	if OC == 0 {
		goto fm
	}
	alV = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	base.MemoryCopy(m, xo, alV, OC)
fm:
	alW = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+12)))
	if alW == 0 {
		goto fn
	}
	OD = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if OD == 25542640 {
		goto fn
	}
	m.StepsLeft = b - 1
	Fn1062(m, OD)
	a = m.M
	b = m.StepsLeft
fn:
	alX = 1
	*(*uint8)(unsafe.Add(a, uint32(b9)+12)) = uint8(alX)
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = hz
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = xo
	goto yl
yv:
	hz = 32
	goto yw
yx:
	xo = 25542640
	goto yy
yz:
	OB = hy
	goto yA
ym:
	OE = 0
	*(*int32)(unsafe.Add(a, uint32(dE)+52)) = OE
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(dE)+8)) = uint16(OE)
	*(*int32)(unsafe.Add(a, uint32(dE))) = dE + 9
	alY = *(*int32)(unsafe.Add(a, uint32(Ox)))
	alZ = *(*int32)(unsafe.Add(a, uint32(Ox)+52))
	m.StepsLeft = b - 1
	al0 = Fn8440(m, dE, alY, alZ, k)
	a = m.M
	b = m.StepsLeft
	goto yn
yo:
	al2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < al2 {
		ca = a3
		cb = op
		goto I
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = jZ
	if a3 != 0 {
		goto yB
	}
	OL = 0
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = OL
	ca = b8
	cb = OL
	goto I
yC:
	ca = a3
	cb = 0
	goto I
yD:
	*(*int32)(unsafe.Add(a, uint32(os)+4)) = b8
	OU = 0
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = OU
	ca = a3
	cb = OU
	goto I
fo:
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = OT
	ca = OS
	cb = 0
	goto I
yE:
	os = a3
	OM = OK
yF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if OM == 0 {
		goto yC
	}
	ot = *(*int32)(unsafe.Add(a, uint32(os)+4))
	if ot == 0 {
		goto yD
	}
	ON = *(*int32)(unsafe.Add(a, uint32(ot)))
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(jZ))))
	OO = int32(*(*uint8)(unsafe.Add(a, uint32(ON))))
	if base.B2i32(xv == 0)|base.B2i32(xv != OO) != 0 {
		xz = xv
		xA = OO
		goto fp
	}
	OP = 1
	xw = jZ + OP
	xx = ON + OP
yG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(xx))))
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(xw))))
	if ou == 0 {
		xz = ou
		xA = xy
		goto fp
	}
	OQ = 1
	if ou == xy {
		xw = xw + OQ
		xx = xx + OQ
		goto yG
	}
	xz = ou
	xA = xy
fp:
	OR = xz - xA
	if 0 <= OR {
		os = ot
		OM = OR
		goto yF
	}
	*(*int32)(unsafe.Add(a, uint32(os)+4)) = b8
	OS = a3
	OT = ot
	goto fo
yB:
	OG = *(*int32)(unsafe.Add(a, uint32(a3)))
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(jZ))))
	OH = int32(*(*uint8)(unsafe.Add(a, uint32(OG))))
	if base.B2i32(xp == 0)|base.B2i32(xp != OH) != 0 {
		xt = xp
		xu = OH
		goto fq
	}
	OI = 1
	xq = jZ + OI
	xr = OG + OI
yH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(xr))))
	or = int32(*(*uint8)(unsafe.Add(a, uint32(xq))))
	if or == 0 {
		xt = or
		xu = xs
		goto fq
	}
	OJ = 1
	if or == xs {
		xq = xq + OJ
		xr = xr + OJ
		goto yH
	}
	xt = or
	xu = xs
fq:
	OK = xt - xu
	if 0 <= OK {
		goto yE
	}
	OS = b8
	OT = a3
	goto fo
xU:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = w7
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = bz
	aq5 = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aq5
	OW = c + 184
	Uf = 0
	al4 = m.G0
	ov = al4 - 16
	m.G0 = ov
	kT = *(*int64)(unsafe.Add(a, uint32(c+24)))
	*(*int64)(unsafe.Add(a, uint32(ov)+8)) = kT
	m.StepsLeft = b - 1
	al5 = Fn8646(m)
	a = m.M
	b = m.StepsLeft
	if al5 == 0 {
		goto fr
	}
	al6 = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = b - 1
	OX = Fn8593(m, al6, ov+8)
	a = m.M
	b = m.StepsLeft
	if OX == 0 {
		goto fr
	}
	aq6 = *(*int64)(unsafe.Add(a, uint32(OX)+8))
	ow = 1
	p0 = aq6
cn:
	*(*uint8)(unsafe.Add(a, uint32(OW)+8)) = uint8(ow)
	*(*int64)(unsafe.Add(a, uint32(OW))) = p0
	m.G0 = ov + 16
	al9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	if al9 == 0 {
		goto yI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bz
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	ama = Fn1018(m, bz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = ama
	amb = *(*int32)(unsafe.Add(a, uint32(c)+492))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = amb
	amc = *(*int32)(unsafe.Add(a, uint32(c)+440))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = amc
	aq7 = *(*int64)(unsafe.Add(a, uint32(c)+156))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq7
	aq8 = *(*int64)(unsafe.Add(a, uint32(c)+148))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aq8
	ox = c + 164
	amd = m.G0
	aq = amd - 48
	m.G0 = aq
	Uh = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = Uh
	O3 = 8
	kU = *(*int64)(unsafe.Add(a, uint32(c+O3)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = kU
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = Uh
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = kU
	j1 = aq + 36
	m.StepsLeft = b - 1
	ame = Fn8646(m)
	a = m.M
	b = m.StepsLeft
	if ame == 0 {
		goto i
	}
	amf = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = b - 1
	xC = Fn8593(m, amf, aq+O3)
	a = m.M
	b = m.StepsLeft
	if xC == 0 {
		goto i
	}
	amg = *(*int32)(unsafe.Add(a, uint32(xC)+16))
	m.StepsLeft = b - 1
	O4 = Fn8593(m, amg, aq)
	a = m.M
	b = m.StepsLeft
	if O4 != 0 {
		goto yJ
	}
	oy = *(*int32)(unsafe.Add(a, uint32(xC)+20))
	if oy == 0 {
		goto i
	}
	if oy&1 != 0 {
		goto yK
	}
yL:
	if oy&2 == 0 {
		goto aU
	}
	O5 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if O5 == 0 {
		goto aU
	}
	amk = *(*int32)(unsafe.Add(a, uint32(aq)))
	xD = amk
	xE = 0
	O6 = O5
yM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O7 = int32(*(*uint8)(unsafe.Add(a, uint32(xD))))
	if O7 != 45 {
		goto yN
	}
	if 5 < uint32(xE-3) {
		goto aU
	}
	xF = 0
yO:
	O9 = 1
	Pa = O6 - O9
	if Pa != 0 {
		xD = xD + O9
		xE = xF
		O6 = Pa
		goto yM
	}
	if uint32(xF-3) < 6 {
		goto fs
	}
aU:
	if oy&4 == 0 {
		goto i
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if j2 == 0 {
		goto i
	}
	xG = *(*int32)(unsafe.Add(a, uint32(aq)))
	aml = int32(*(*uint8)(unsafe.Add(a, uint32(xG))))
	if base.B2i32(j2 == 1)|base.B2i32(uint32((aml&223-91)&255) < 230) != 0 {
		goto i
	}
	amm = int32(*(*uint8)(unsafe.Add(a, uint32(xG)+1)))
	if uint32((amm&223-91)&255) < 230 {
		goto i
	}
	Pb = 2
	if j2 == Pb {
		goto i
	}
	xH = Pb
yP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	amn = int32(*(*uint8)(unsafe.Add(a, uint32(xH+xG))))
	if amn&223 != 90 {
		goto i
	}
	Pc = xH + 1
	if j2 != Pc {
		xH = Pc
		goto yP
	}
	if j2 != 6 {
		goto i
	}
fs:
	ara = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(j1))) = ara
yQ:
	amo = 1
	*(*uint8)(unsafe.Add(a, uint32(j1)+8)) = uint8(amo)
yR:
	amp = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+44)))
	if amp != 0 {
		goto ft
	}
	m.StepsLeft = b - 1
	amq = Fn10992(m, base.I32_wrap_i64(kU), base.I32_wrap_i64(int64(uint64(kU)>>32)), 5, 3)
	a = m.M
	b = m.StepsLeft
	if amq == 0 {
		goto ft
	}
	amr = 1
	*(*uint8)(unsafe.Add(a, uint32(ox)+8)) = uint8(amr)
	*(*int64)(unsafe.Add(a, uint32(ox))) = kU
yS:
	m.G0 = aq + 48
	amt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	if amt == 0 {
		goto yT
	}
	Pe = *(*int32)(unsafe.Add(a, uint32(c)+164))
	amu = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if Pe != amu {
		f4 = j0
		hG = aH
		f5 = Pe
		goto ag
	}
	cc = c + 244
	Pf = c + 440
	Pg = 0
	hA = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	amv = *(*int32)(unsafe.Add(a, uint32(cc)))
	if hA == amv {
		goto yU
	}
yV:
	m.StepsLeft = b - 1
	dF = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if dF != 0 {
		goto yW
	}
yX:
	Pn = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = Pn + 1
	amC = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	*(*int32)(unsafe.Add(a, uint32(amC+Pn<<2))) = dF
	j3 = dF
fu:
	if j3 == 0 {
		goto yY
	}
	Po = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if 0 < Po {
		PW = Po
		goto e5
	}
	Pp = *(*int32)(unsafe.Add(a, uint32(j3)))
	if Pp == 0 {
		goto yZ
	}
	oz = Pp
y0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xJ = int32(*(*uint8)(unsafe.Add(a, uint32(oz))))
	if uint32((xJ-65)&255) < 26 {
		goto y1
	}
	xK = xJ
y2:
	*(*uint8)(unsafe.Add(a, uint32(oz))) = uint8(xK)
	if xK&255 != 0 {
		oz = oz + 1
		goto y0
	}
	amD = *(*int32)(unsafe.Add(a, uint32(j3)))
	f4 = j0
	hG = aH
	f5 = amD
	goto ag
fr:
	xB = base.I32_wrap_i64(kT)
	if 0 <= kT {
		goto y3
	}
	m.StepsLeft = b - 1
	al7 = Fn1018(m, xB)
	a = m.M
	b = m.StepsLeft
	OY = al7
y4:
	OZ = 0
	if OY != 2 {
		ow = OZ
		p0 = Uf
		goto cn
	}
	O0 = int32(*(*uint8)(unsafe.Add(a, uint32(xB))))
	O1 = 255
	if base.B2i32(10 <= uint32((O0-48)&O1))&base.B2i32(25 < uint32((O0&-33-65)&O1)) != 0 {
		ow = OZ
		p0 = Uf
		goto cn
	}
	O2 = int32(*(*uint8)(unsafe.Add(a, uint32(xB)+1)))
	al8 = base.B2i32(uint32((O2&223-65)&255) < 26)
	if uint32((O2&223-65)&255) < 26 {
		goto y5
	}
	Ug = 0
y6:
	ow = al8
	p0 = Ug
	goto cn
y3:
	OY = base.I32_wrap_i64(int64(uint64(kT) >> 32))
	goto y4
y5:
	Ug = kT
	goto y6
yI:
	oD = f3
	oE = aH
	oF = 2
	oG = c9
	goto aT
i:
	Pd = 0
	*(*uint8)(unsafe.Add(a, uint32(j1))) = uint8(Pd)
	*(*uint8)(unsafe.Add(a, uint32(j1)+8)) = uint8(Pd)
	goto yR
yJ:
	aq9 = *(*int64)(unsafe.Add(a, uint32(O4)+8))
	*(*int64)(unsafe.Add(a, uint32(j1))) = aq9
	goto yQ
yK:
	amh = *(*int32)(unsafe.Add(a, uint32(aq)))
	ami = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m.StepsLeft = b - 1
	amj = Fn8651(m, amh, ami)
	a = m.M
	b = m.StepsLeft
	if amj != 0 {
		goto fs
	}
	goto yL
yN:
	O8 = base.B2i32(uint32((O7&223-65)&255) < 26)
	if O8 == 0 {
		goto aU
	}
	xF = xE + O8
	goto yO
ft:
	ams = *(*int32)(unsafe.Add(a, uint32(aq)+44))
	*(*int32)(unsafe.Add(a, uint32(ox)+8)) = ams
	arb = *(*int64)(unsafe.Add(a, uint32(aq)+36))
	*(*int64)(unsafe.Add(a, uint32(ox))) = arb
	goto yS
yT:
	oD = j0
	oE = aH
	oF = 2
	oG = c9
	goto aT
yU:
	if hA == 8 {
		goto y7
	}
	hB = hA << 1
y8:
	if hB <= 0 {
		j3 = Pg
		goto fu
	}
	Ph = hB << 2
	if Ph == 0 {
		goto y9
	}
	m.StepsLeft = b - 1
	Pi = Fn1061(m, Ph)
	a = m.M
	b = m.StepsLeft
	if Pi == 0 {
		j3 = Pg
		goto fu
	}
	xI = Pi
za:
	if hA <= 0 {
		goto fv
	}
	if uint32(hA) < uint32(hB) {
		goto zb
	}
	Pj = hB
zc:
	Pk = Pj << 2
	if Pk == 0 {
		goto fv
	}
	amw = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	base.MemoryCopy(m, xI, amw, Pk)
fv:
	amx = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+12)))
	if amx == 0 {
		goto fw
	}
	Pl = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if Pl == 25542640 {
		goto fw
	}
	m.StepsLeft = b - 1
	Fn1062(m, Pl)
	a = m.M
	b = m.StepsLeft
fw:
	amy = 1
	*(*uint8)(unsafe.Add(a, uint32(cc)+12)) = uint8(amy)
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = hB
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = xI
	goto yV
y7:
	hB = 32
	goto y8
y9:
	xI = 25542640
	goto za
zb:
	Pj = hA
	goto zc
yW:
	Pm = 0
	*(*int32)(unsafe.Add(a, uint32(dF)+52)) = Pm
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(dF)+8)) = uint16(Pm)
	*(*int32)(unsafe.Add(a, uint32(dF))) = dF + 9
	amz = *(*int32)(unsafe.Add(a, uint32(Pf)))
	amA = *(*int32)(unsafe.Add(a, uint32(Pf)+52))
	m.StepsLeft = b - 1
	amB = Fn8440(m, dF, amz, amA, c+240)
	a = m.M
	b = m.StepsLeft
	goto yX
yY:
	PW = 7
	goto e5
yZ:
	f4 = j0
	hG = aH
	f5 = 0
	goto ag
y1:
	xK = xJ | 32
	goto y2
fx:
	hD = *(*int32)(unsafe.Add(a, uint32(c)+252))
	amG = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if hD == amG {
		goto zd
	}
ze:
	m.StepsLeft = b - 1
	al = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		goto zf
	}
	Pz = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = Pz + 1
	amK = *(*int32)(unsafe.Add(a, uint32(c)+248))
	*(*int32)(unsafe.Add(a, uint32(amK+Pz<<2))) = 0
fy:
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
zg:
	hJ = bz
	eH = aH
	hK = 3
	hL = c9
	goto at
xV:
	Pq = *(*int32)(unsafe.Add(a, uint32(c)+440))
	m.StepsLeft = b - 1
	amE = Fn10992(m, Pq, b7, 7, 1)
	a = m.M
	b = m.StepsLeft
	if amE != 0 {
		eF = Pq
		goto fx
	}
	goto e4
xW:
	Ps = hC | 32
	goto xX
xY:
	Pt = *(*int32)(unsafe.Add(a, uint32(c)+440))
	m.StepsLeft = b - 1
	amF = Fn10992(m, Pt, b7, 6, 2)
	a = m.M
	b = m.StepsLeft
	if amF != 0 {
		eF = Pt
		goto fx
	}
	goto e4
zh:
	am2 = *(*int32)(unsafe.Add(a, uint32(al)))
	f4 = bz
	hG = aH
	f5 = am2
	goto ag
zf:
	xN = 0
	*(*int32)(unsafe.Add(a, uint32(al)+52)) = xN
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(al)+8)) = uint16(xN)
	*(*int32)(unsafe.Add(a, uint32(al))) = al + 9
	hF = c + 240
	xO = m.G0
	da = xO + -64
	m.G0 = da
	amL = *(*int32)(unsafe.Add(a, uint32(hF)))
	if xN < amL {
		goto z
	}
	PA = 0
	if eF|base.B2i32(b7 == PA) != 0 {
		goto zi
	}
	PB = PA
zj:
	if PB == 0 {
		goto zk
	}
	if b7 < 0 {
		goto zl
	}
	db = b7
zm:
	if db <= 0 {
		goto z
	}
	xP = *(*int32)(unsafe.Add(a, uint32(al)))
	j4 = *(*int32)(unsafe.Add(a, uint32(al)+52))
	PC = xP + j4
	if PC == eF {
		goto zn
	}
	if base.B2i32(uint32(eF) < uint32(xP))|base.B2i32(uint32(PC) <= uint32(eF)) != 0 {
		goto fz
	}
	amP = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if db < amP-j4 {
		goto fz
	}
	xQ = 0
	*(*int32)(unsafe.Add(a, uint32(da)+60)) = xQ
	*(*int32)(unsafe.Add(a, uint32(da)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(da)+16)) = uint16(xQ)
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = xO + -47
	m.StepsLeft = b - 1
	amQ = Fn8440(m, xO+-56, eF, db, hF)
	a = m.M
	b = m.StepsLeft
	amR = *(*int32)(unsafe.Add(a, uint32(da)+8))
	amS = *(*int32)(unsafe.Add(a, uint32(da)+60))
	m.StepsLeft = b - 1
	amT = Fn8440(m, al, amR, amS, hF)
	a = m.M
	b = m.StepsLeft
	amU = int32(*(*uint8)(unsafe.Add(a, uint32(da)+16)))
	if amU == xQ {
		goto z
	}
	PE = *(*int32)(unsafe.Add(a, uint32(da)+8))
	if PE == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, PE)
	a = m.M
	b = m.StepsLeft
z:
	m.G0 = da - -64
	PH = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = PH + 1
	am1 = *(*int32)(unsafe.Add(a, uint32(c)+248))
	*(*int32)(unsafe.Add(a, uint32(am1+PH<<2))) = al
	PI = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if PI <= 0 {
		goto zh
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = PI
	goto zg
zd:
	if hD == 8 {
		goto zo
	}
	hE = hD << 1
zp:
	if hE <= 0 {
		goto fy
	}
	Pu = hE << 2
	if Pu == 0 {
		goto zq
	}
	m.StepsLeft = b - 1
	Pv = Fn1061(m, Pu)
	a = m.M
	b = m.StepsLeft
	if Pv == 0 {
		goto fy
	}
	xM = Pv
zr:
	if hD <= 0 {
		goto fA
	}
	if uint32(hD) < uint32(hE) {
		goto zs
	}
	Pw = hE
zt:
	Px = Pw << 2
	if Px == 0 {
		goto fA
	}
	amH = *(*int32)(unsafe.Add(a, uint32(c)+248))
	base.MemoryCopy(m, xM, amH, Px)
fA:
	amI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	if amI == 0 {
		goto fB
	}
	Py = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if Py == 25542640 {
		goto fB
	}
	m.StepsLeft = b - 1
	Fn1062(m, Py)
	a = m.M
	b = m.StepsLeft
fB:
	amJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(amJ)
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = hE
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = xM
	goto ze
zo:
	hE = 32
	goto zp
zq:
	xM = 25542640
	goto zr
zs:
	Pw = hD
	goto zt
zi:
	PB = base.B2i32(-1 <= b7)
	goto zj
zk:
	*(*int32)(unsafe.Add(a, uint32(hF))) = 1
	goto z
zl:
	m.StepsLeft = b - 1
	amM = Fn1018(m, eF)
	a = m.M
	b = m.StepsLeft
	db = amM
	goto zm
zn:
	amN = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if !(amN-j4 <= db) {
		PD = db + j4
		*(*int32)(unsafe.Add(a, uint32(al)+52)) = PD
		amO = 0
		*(*uint8)(unsafe.Add(a, uint32(PD+xP))) = uint8(amO)
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(hF))) = 5
	goto z
fz:
	PF = 0
	m.StepsLeft = b - 1
	amV = Fn8438(m, al, db+j4+1, PF, hF)
	a = m.M
	b = m.StepsLeft
	if amV == PF {
		goto z
	}
	if db != 0 {
		goto zu
	}
zv:
	amY = *(*int32)(unsafe.Add(a, uint32(al)+52))
	PG = amY + db
	*(*int32)(unsafe.Add(a, uint32(al)+52)) = PG
	amZ = *(*int32)(unsafe.Add(a, uint32(al)))
	am0 = 0
	*(*uint8)(unsafe.Add(a, uint32(amZ+PG))) = uint8(am0)
	goto z
zu:
	amW = *(*int32)(unsafe.Add(a, uint32(al)))
	amX = *(*int32)(unsafe.Add(a, uint32(al)+52))
	base.MemoryCopy(m, amW+amX, eF, db)
	goto zv
x1:
	*(*int32)(unsafe.Add(a, uint32(PQ))) = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = f5
	*(*int32)(unsafe.Add(a, uint32(aI))) = f4
	xT = 0
	xU = c + 292
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	if xV != 0 {
		goto zw
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(xU))) = aI
	eG = 1
U:
	if eG|1 != 0 {
		x5 = xT
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	x5 = 3
	goto e8
xZ:
	if hH == 8 {
		goto zx
	}
	hI = hH << 1
zy:
	if hI <= 0 {
		goto e7
	}
	PJ = hI << 2
	if PJ == 0 {
		goto zz
	}
	m.StepsLeft = b - 1
	PK = Fn1061(m, PJ)
	a = m.M
	b = m.StepsLeft
	if PK == 0 {
		goto e7
	}
	xR = PK
zA:
	if hH <= 0 {
		goto fC
	}
	if uint32(hH) < uint32(hI) {
		goto zB
	}
	PL = hI
zC:
	PM = PL << 2
	if PM == 0 {
		goto fC
	}
	am4 = *(*int32)(unsafe.Add(a, uint32(c)+348))
	base.MemoryCopy(m, xR, am4, PM)
fC:
	am5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+356)))
	if am5 == 0 {
		goto fD
	}
	PN = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if PN == 25542640 {
		goto fD
	}
	m.StepsLeft = b - 1
	Fn1062(m, PN)
	a = m.M
	b = m.StepsLeft
fD:
	am6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+356)) = uint8(am6)
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = hI
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = xR
	goto x0
zx:
	hI = 32
	goto zy
zz:
	xR = 25542640
	goto zA
zB:
	PL = hH
	goto zC
zD:
	*(*int32)(unsafe.Add(a, uint32(j6)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = j5
	eG = 1
	goto U
aV:
	if j6 != 0 {
		goto zD
	}
	*(*int32)(unsafe.Add(a, uint32(xU))) = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = j5
	eG = 1
	goto U
fE:
	*(*int32)(unsafe.Add(a, uint32(PV)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = 0
	eG = 1
	goto U
zE:
	x1 = xV
	x3 = xT
	f7 = x1
	x2 = x3
zF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oC = *(*int32)(unsafe.Add(a, uint32(f7)))
	m.StepsLeft = b - 1
	anb = Fn1018(m, oC)
	a = m.M
	b = m.StepsLeft
	if anb != 1 {
		goto zG
	}
	ane = int32(*(*int8)(unsafe.Add(a, uint32(oC))))
	x4 = 117 - ane
zH:
	if x4 < 0 {
		j5 = f7
		j6 = x2
		goto aV
	}
	if x4 == 0 {
		goto zI
	}
zJ:
	PU = *(*int32)(unsafe.Add(a, uint32(f7)+8))
	if PU != 0 {
		x1 = PU
		x3 = f7
		f7 = x1
		x2 = x3
		goto zF
	}
	PV = f7
	goto fE
zw:
	oA = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.StepsLeft = b - 1
	am9 = Fn1018(m, oA)
	a = m.M
	b = m.StepsLeft
	if am9 != 1 {
		goto zE
	}
	oB = int32(*(*int8)(unsafe.Add(a, uint32(oA))))
	xW = xV
	xY = xT
	f6 = xW
	xX = xY
zK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	PR = *(*int32)(unsafe.Add(a, uint32(f6)))
	m.StepsLeft = b - 1
	ana = Fn1018(m, PR)
	a = m.M
	b = m.StepsLeft
	if ana == 1 {
		goto zL
	}
	x0 = oB - 117
zM:
	if x0 < 0 {
		j5 = f6
		j6 = xX
		goto aV
	}
	if x0 != 0 {
		goto fF
	}
	eG = 0
	goto U
zN:
	PV = f6
	goto fE
fF:
	PS = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	if PS != 0 {
		xW = PS
		xY = f6
		f6 = xW
		xX = xY
		goto zK
	}
	goto zN
zL:
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(PR))))
	if xZ == oB&255 {
		goto zO
	}
	if oB == 120 {
		goto fF
	}
	if xZ == 120 {
		j5 = f6
		j6 = xX
		goto aV
	}
	x0 = oB - base.I32_extend8_s(xZ)
	goto zM
zO:
	eG = 0
	goto U
zI:
	eG = 0
	goto U
zG:
	m.StepsLeft = b - 1
	PT = Fn1015(m, oA, oC)
	a = m.M
	b = m.StepsLeft
	if PT == 0 {
		goto zP
	}
	m.StepsLeft = b - 1
	anc = Fn1015(m, oC, 25807594)
	a = m.M
	b = m.StepsLeft
	if anc == 0 {
		goto zJ
	}
	m.StepsLeft = b - 1
	and = Fn1015(m, oA, 25807594)
	a = m.M
	b = m.StepsLeft
	if and != 0 {
		x4 = PT
		goto zH
	}
	j5 = f7
	j6 = x2
	goto aV
zP:
	eG = 0
	goto U
wS:
	ang = *(*int32)(unsafe.Add(a, uint32(k)))
	if ang <= 0 {
		f3 = hJ
		aH = eH
		c9 = hL
		goto wN
	}
	goto xQ
xG:
	hN = *(*int32)(unsafe.Add(a, uint32(ai)+352))
	anh = *(*int32)(unsafe.Add(a, uint32(ai)+344))
	if hN == anh {
		goto zQ
	}
zR:
	x7 = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(12)))
	m.StepsLeft = b - 1
	aJ = Fn1061(m, x7)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		goto fG
	}
	anl = int32(*(*uint8)(unsafe.Add(a, uint32(aJ-4))))
	P3 = 0
	if base.B2i32(anl&3 == P3)|base.B2i32(x7 == P3) != 0 {
		goto fG
	}
	base.MemoryFill(m, aJ, int32(0), x7)
fG:
	P4 = *(*int32)(unsafe.Add(a, uint32(ai)+344))
	*(*int32)(unsafe.Add(a, uint32(ai)+344)) = P4 + 1
	anm = *(*int32)(unsafe.Add(a, uint32(ai)+348))
	P5 = anm + P4<<2
	if aJ != 0 {
		goto zS
	}
	*(*int32)(unsafe.Add(a, uint32(P5))) = 0
fH:
	*(*int32)(unsafe.Add(a, uint32(dc))) = 7
	gb = eI
	bA = ai
	gc = eJ
	gd = dc
	ge = eK
	gf = eL
	gg = eM
	gh = eN
	gi = ag
	gj = eO
	gk = eP
	gl = eQ
	gm = eR
	gn = eS
	gp = eT
	gq = eU
	gr = eV
	gs = eW
	gt = eX
	gu = eY
	gv = eZ
	gw = e0
	goto aQ
zS:
	*(*int32)(unsafe.Add(a, uint32(P5))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = 25807588
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 25807604
	x8 = ai + 292
	P6 = 0
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)))
	if x9 != 0 {
		goto zT
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(x8))) = aJ
V:
	goto xH
zQ:
	if hN == 8 {
		goto zU
	}
	hO = hN << 1
zV:
	if hO <= 0 {
		goto fH
	}
	PY = hO << 2
	if PY == 0 {
		goto zW
	}
	m.StepsLeft = b - 1
	PZ = Fn1061(m, PY)
	a = m.M
	b = m.StepsLeft
	if PZ == 0 {
		goto fH
	}
	x6 = PZ
zX:
	if hN <= 0 {
		goto fI
	}
	if uint32(hN) < uint32(hO) {
		goto zY
	}
	P0 = hO
zZ:
	P1 = P0 << 2
	if P1 == 0 {
		goto fI
	}
	ani = *(*int32)(unsafe.Add(a, uint32(ai)+348))
	base.MemoryCopy(m, x6, ani, P1)
fI:
	anj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+356)))
	if anj == 0 {
		goto fJ
	}
	P2 = *(*int32)(unsafe.Add(a, uint32(ai)+348))
	if P2 == 25542640 {
		goto fJ
	}
	m.StepsLeft = b - 1
	Fn1062(m, P2)
	a = m.M
	b = m.StepsLeft
fJ:
	ank = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+356)) = uint8(ank)
	*(*int32)(unsafe.Add(a, uint32(ai)+352)) = hO
	*(*int32)(unsafe.Add(a, uint32(ai)+348)) = x6
	goto zR
zU:
	hO = 32
	goto zV
zW:
	x6 = 25542640
	goto zX
zY:
	P0 = hN
	goto zZ
z0:
	*(*int32)(unsafe.Add(a, uint32(j8)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = j7
	goto V
aW:
	if j8 != 0 {
		goto z0
	}
	*(*int32)(unsafe.Add(a, uint32(x8))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = j7
	goto V
fK:
	*(*int32)(unsafe.Add(a, uint32(Qb)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = 0
	goto V
z1:
	yf = x9
	yh = P6
	f9 = yf
	yg = yh
z2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(f9)))
	m.StepsLeft = b - 1
	anp = Fn1018(m, oJ)
	a = m.M
	b = m.StepsLeft
	if anp != 1 {
		goto z3
	}
	ans = int32(*(*int8)(unsafe.Add(a, uint32(oJ))))
	yi = 117 - ans
z4:
	if yi < 0 {
		j7 = f9
		j8 = yg
		goto aW
	}
	if yi == 0 {
		goto V
	}
z5:
	Qa = *(*int32)(unsafe.Add(a, uint32(f9)+8))
	if Qa != 0 {
		yf = Qa
		yh = f9
		f9 = yf
		yg = yh
		goto z2
	}
	Qb = f9
	goto fK
zT:
	oH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.StepsLeft = b - 1
	ann = Fn1018(m, oH)
	a = m.M
	b = m.StepsLeft
	if ann != 1 {
		goto z1
	}
	oI = int32(*(*int8)(unsafe.Add(a, uint32(oH))))
	ya = x9
	yc = P6
	f8 = ya
	yb = yc
z6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P7 = *(*int32)(unsafe.Add(a, uint32(f8)))
	m.StepsLeft = b - 1
	ano = Fn1018(m, P7)
	a = m.M
	b = m.StepsLeft
	if ano == 1 {
		goto z7
	}
	ye = oI - 117
z8:
	if ye < 0 {
		j7 = f8
		j8 = yb
		goto aW
	}
	if ye != 0 {
		goto fL
	}
	goto V
z9:
	Qb = f8
	goto fK
fL:
	P8 = *(*int32)(unsafe.Add(a, uint32(f8)+8))
	if P8 != 0 {
		ya = P8
		yc = f8
		f8 = ya
		yb = yc
		goto z6
	}
	goto z9
z7:
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(P7))))
	if yd == oI&255 {
		goto V
	}
	if oI == 120 {
		goto fL
	}
	if yd == 120 {
		j7 = f8
		j8 = yb
		goto aW
	}
	ye = oI - base.I32_extend8_s(yd)
	goto z8
z3:
	m.StepsLeft = b - 1
	P9 = Fn1015(m, oH, oJ)
	a = m.M
	b = m.StepsLeft
	if P9 == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	anq = Fn1015(m, oJ, 25807594)
	a = m.M
	b = m.StepsLeft
	if anq == 0 {
		goto z5
	}
	m.StepsLeft = b - 1
	anr = Fn1015(m, oH, 25807594)
	a = m.M
	b = m.StepsLeft
	if anr != 0 {
		yi = P9
		goto z4
	}
	j7 = f9
	j8 = yg
	goto aW
xJ:
	m.StepsLeft = b - 1
	anu = Fn1018(m, yj)
	a = m.M
	b = m.StepsLeft
	if uint32(anu) < 2 {
		yk = yj
		Qf = 0
		goto xL
	}
	anv = *(*int32)(unsafe.Add(a, uint32(ag)))
	anw = *(*int32)(unsafe.Add(a, uint32(anv)+8))
	m.StepsLeft = b - 1
	m.T0[anw].(func(*base.Module, int32, int32, int32))(m, ag, 8406294, 2)
	a = m.M
	b = m.StepsLeft
	anx = *(*int32)(unsafe.Add(a, uint32(ga)))
	Qe = anx
	goto xK
xN:
	if hM == 0 {
		goto aS
	}
	yr = hM
Aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	anz = *(*int32)(unsafe.Add(a, uint32(ag)))
	anA = *(*int32)(unsafe.Add(a, uint32(anz)+8))
	m.StepsLeft = b - 1
	m.T0[anA].(func(*base.Module, int32, int32, int32))(m, ag, 8582501, 1)
	a = m.M
	b = m.StepsLeft
	Qi = *(*int32)(unsafe.Add(a, uint32(yr)))
	m.StepsLeft = b - 1
	anB = Fn1018(m, Qi)
	a = m.M
	b = m.StepsLeft
	anC = *(*int32)(unsafe.Add(a, uint32(ag)))
	anD = *(*int32)(unsafe.Add(a, uint32(anC)+8))
	m.StepsLeft = b - 1
	m.T0[anD].(func(*base.Module, int32, int32, int32))(m, ag, Qi, anB)
	a = m.M
	b = m.StepsLeft
	Qj = *(*int32)(unsafe.Add(a, uint32(yr)+4))
	if Qj != 0 {
		yr = Qj
		goto Aa
	}
	goto aS
wT:
	Qs = 0
	yE = Qs
	Qt = Qs
	Qu = Qr
Ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	anO = *(*int32)(unsafe.Add(a, uint32(bA)+248))
	j9 = *(*int32)(unsafe.Add(a, uint32(anO+yE)))
	if j9 != 0 {
		goto Ac
	}
	yF = Qu
Ad:
	Qw = Qt + 1
	if Qw < yF {
		yE = yE + 4
		Qt = Qw
		Qu = yF
		goto Ab
	}
	goto wU
Ac:
	anP = int32(*(*uint8)(unsafe.Add(a, uint32(j9)+8)))
	if anP == 0 {
		goto fM
	}
	Qv = *(*int32)(unsafe.Add(a, uint32(j9)))
	if Qv == 25542640 {
		goto fM
	}
	m.StepsLeft = b - 1
	Fn1062(m, Qv)
	a = m.M
	b = m.StepsLeft
fM:
	if j9 != 25542640 {
		goto Ae
	}
Af:
	anQ = *(*int32)(unsafe.Add(a, uint32(bA)+244))
	yF = anQ
	goto Ad
Ae:
	m.StepsLeft = b - 1
	Fn1062(m, j9)
	a = m.M
	b = m.StepsLeft
	goto Af
wV:
	Qz = 0
	yG = Qz
	QA = Qz
	QB = Qy
Ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	anS = *(*int32)(unsafe.Add(a, uint32(r)+300))
	kw = *(*int32)(unsafe.Add(a, uint32(anS+yG)))
	if kw != 0 {
		goto Ah
	}
	yH = QB
Ai:
	QD = QA + 1
	if QD < yH {
		yG = yG + 4
		QA = QD
		QB = yH
		goto Ag
	}
	goto wW
Ah:
	anT = int32(*(*uint8)(unsafe.Add(a, uint32(kw)+8)))
	if anT == 0 {
		goto fN
	}
	QC = *(*int32)(unsafe.Add(a, uint32(kw)))
	if QC == 25542640 {
		goto fN
	}
	m.StepsLeft = b - 1
	Fn1062(m, QC)
	a = m.M
	b = m.StepsLeft
fN:
	if kw != 25542640 {
		goto Aj
	}
Ak:
	anU = *(*int32)(unsafe.Add(a, uint32(r)+296))
	yH = anU
	goto Ai
Aj:
	m.StepsLeft = b - 1
	Fn1062(m, kw)
	a = m.M
	b = m.StepsLeft
	goto Ak
wX:
	QG = 0
	yI = QG
	QH = QF
	QI = QG
Al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	anW = *(*int32)(unsafe.Add(a, uint32(r)+348))
	yJ = *(*int32)(unsafe.Add(a, uint32(anW+yI)))
	QJ = 0
	if base.B2i32(yJ == QJ)|base.B2i32(yJ == 25542640) == QJ {
		goto Am
	}
	yK = QH
An:
	QK = QI + 1
	if QK < yK {
		yI = yI + 4
		QH = yK
		QI = QK
		goto Al
	}
	goto wY
Am:
	m.StepsLeft = b - 1
	Fn1062(m, yJ)
	a = m.M
	b = m.StepsLeft
	anX = *(*int32)(unsafe.Add(a, uint32(r)+344))
	yK = anX
	goto An
wZ:
	QN = 0
	yL = QN
	QO = QM
	QP = QN
Ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	anZ = *(*int32)(unsafe.Add(a, uint32(r)+396))
	yM = *(*int32)(unsafe.Add(a, uint32(anZ+yL)))
	QQ = 0
	if base.B2i32(yM == QQ)|base.B2i32(yM == 25542640) == QQ {
		goto Ap
	}
	yN = QO
Aq:
	QR = QP + 1
	if QR < yN {
		yL = yL + 4
		QO = yN
		QP = QR
		goto Ao
	}
	goto w0
Ap:
	m.StepsLeft = b - 1
	Fn1062(m, yM)
	a = m.M
	b = m.StepsLeft
	an0 = *(*int32)(unsafe.Add(a, uint32(r)+392))
	yN = an0
	goto Aq
w1:
	*(*int32)(unsafe.Add(a, uint32(e1)+20)) = kx
	*(*int32)(unsafe.Add(a, uint32(e1)+16)) = 25543276
	Ui = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(e1)+8)) = Ui
	*(*int64)(unsafe.Add(a, uint32(e1)+24)) = Ui
	oP = 0
	m.StepsLeft = b - 1
	Fn8631(m, e1+8, oP, oP, oP, e1+16, oP, QT)
	a = m.M
	b = m.StepsLeft
	goto w2
y:
	goto aR
eT:
	QU = h7 + 1
	yO = Ri
	goto w3
eS:
	if h8 == 0 {
		goto aR
	}
	Ri = Rh
	goto eT
w8:
	oQ = QX
	yP = at
Ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((oQ-65)&255) < 26 {
		goto As
	}
	QY = oQ
At:
	*(*uint8)(unsafe.Add(a, uint32(yP))) = uint8(QY)
	QZ = yP + 1
	Q0 = int32(*(*uint8)(unsafe.Add(a, uint32(QZ))))
	if Q0 != 0 {
		oQ = Q0
		yP = QZ
		goto Ar
	}
	goto w9
w5:
	if at != 0 {
		goto Au
	}
	QW = h7
Av:
	at = QW
	h7 = h7 + 1
	goto w4
Au:
	QW = at
	goto Av
w6:
	aoa = 0
	*(*uint8)(unsafe.Add(a, uint32(h7))) = uint8(aoa)
	goto w7
As:
	QY = oQ | 32
	goto At
xa:
	m.StepsLeft = b - 1
	aob = Fn8654(m, at, -1)
	a = m.M
	b = m.StepsLeft
	if aob != 0 {
		Rh = 1
		goto eS
	}
	Rg = 8582501
	yQ = 1
	aoc = *(*int32)(unsafe.Add(a, uint32(aV)))
	aod = *(*int32)(unsafe.Add(a, uint32(aoc)+8))
	m.StepsLeft = b - 1
	m.T0[aod].(func(*base.Module, int32, int32, int32))(m, aV, Rg, yQ)
	a = m.M
	b = m.StepsLeft
	aoe = *(*int32)(unsafe.Add(a, uint32(aV)))
	aof = *(*int32)(unsafe.Add(a, uint32(aoe)+8))
	m.StepsLeft = b - 1
	m.T0[aof].(func(*base.Module, int32, int32, int32))(m, aV, 25807611, yQ)
	a = m.M
	b = m.StepsLeft
	aog = *(*int32)(unsafe.Add(a, uint32(aV)))
	aoh = *(*int32)(unsafe.Add(a, uint32(aog)+8))
	m.StepsLeft = b - 1
	m.T0[aoh].(func(*base.Module, int32, int32, int32))(m, aV, Rg, yQ)
	a = m.M
	b = m.StepsLeft
	aoi = *(*int32)(unsafe.Add(a, uint32(aV)))
	aoj = *(*int32)(unsafe.Add(a, uint32(aoi)+8))
	m.StepsLeft = b - 1
	m.T0[aoj].(func(*base.Module, int32, int32, int32))(m, aV, 25807613, 8)
	a = m.M
	b = m.StepsLeft
	goto xb
tv:
	*(*int32)(unsafe.Add(a, uint32(ay))) = yS
	aos = *(*int32)(unsafe.Add(a, uint32(X)+172))
	*(*int32)(unsafe.Add(a, uint32(ay)+52)) = aos
	Rn = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+128)) = uint8(Rn)
	*(*int32)(unsafe.Add(a, uint32(X)+124)) = 40
	*(*int32)(unsafe.Add(a, uint32(X)+120)) = h9
	*(*int32)(unsafe.Add(a, uint32(X)+172)) = Rn
	goto eh
tw:
	base.MemoryCopy(m, Ro, h9, yR)
	goto tx
tz:
	pb = Rq
Aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yT = int32(*(*uint8)(unsafe.Add(a, uint32(pb))))
	if uint32((yT-65)&255) < 26 {
		goto Ax
	}
	yU = yT
Ay:
	*(*uint8)(unsafe.Add(a, uint32(pb))) = uint8(yU)
	if yU&255 != 0 {
		pb = pb + 1
		goto Aw
	}
	goto tA
Ax:
	yU = yT | 32
	goto Ay
tB:
	m.StepsLeft = b - 1
	Fn1062(m, yV)
	a = m.M
	b = m.StepsLeft
	goto tC
tD:
	m.StepsLeft = b - 1
	Fn1062(m, yW)
	a = m.M
	b = m.StepsLeft
	goto tE
tF:
	Uj = 0
	*(*int64)(unsafe.Add(a, uint32(p)+124)) = Uj
	*(*int32)(unsafe.Add(a, uint32(p)+120)) = 25857440
	*(*int64)(unsafe.Add(a, uint32(p)+132)) = Uj
	Ru = 0
	*(*int32)(unsafe.Add(a, uint32(p)+140)) = Ru
	if Ru < Rt {
		goto b4
	}
	m.StepsLeft = b - 1
	Rv = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+132)) = Rv
	if Rv == 0 {
		goto Az
	}
	*(*int32)(unsafe.Add(a, uint32(p)+128)) = 8
	yX = gz
AA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rw = 45
	m.StepsLeft = b - 1
	Rx = Fn1014(m, yX, Rw)
	a = m.M
	b = m.StepsLeft
	aow = int32(*(*uint8)(unsafe.Add(a, uint32(Rx))))
	if aow == Rw {
		goto AB
	}
	kz = 0
AC:
	if kz == 0 {
		goto AD
	}
	m.StepsLeft = b - 1
	Ry = Fn1013(m, kz, 45)
	a = m.M
	b = m.StepsLeft
	if Ry != 0 {
		goto AE
	}
	kA = kz
AF:
	RC = 0
	m.StepsLeft = b - 1
	aoA = Fn1018(m, kA)
	a = m.M
	b = m.StepsLeft
	if aoA != 2 {
		gA = RC
		goto co
	}
	aoB = int32(*(*uint8)(unsafe.Add(a, uint32(kA))))
	if uint32((aoB&223-91)&255) < 230 {
		gA = RC
		goto co
	}
	aoC = int32(*(*uint8)(unsafe.Add(a, uint32(kA)+1)))
	if uint32((aoC-48)&255) < 10 {
		goto AG
	}
	RD = 0
AH:
	gA = RD
co:
	if gA != 0 {
		goto AI
	}
AJ:
	aoE = *(*int32)(unsafe.Add(a, uint32(p)+124))
	m.StepsLeft = b - 1
	Fn8934(m, p+120, yX, aoE, A)
	a = m.M
	b = m.StepsLeft
	aoF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 0 < aoF {
		goto b4
	}
	if gA != 0 {
		yX = gA
		goto AA
	}
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = 4751
	aoG = *(*int32)(unsafe.Add(a, uint32(p)+132))
	RE = *(*int32)(unsafe.Add(a, uint32(p)+124))
	RF = 0
	m.StepsLeft = b - 1
	Fn8607(m, aoG, RE, 4, 4748, p+76, RF, A)
	a = m.M
	b = m.StepsLeft
	if RF < RE {
		goto AK
	}
AL:
	m.StepsLeft = b - 1
	apT = Fn8928(m, p+120)
	a = m.M
	b = m.StepsLeft
	apU = *(*int32)(unsafe.Add(a, uint32(A)))
	Sm = apU
	goto tG
Az:
	Sp = 7
	goto em
AB:
	kz = Rx
	goto AC
AD:
	Sp = 1
	goto em
AE:
	ia = kz
	yY = Ry
AM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rz = yY - ia
	if Rz < 0 {
		goto AN
	}
	RA = Rz
AO:
	if RA != 2 {
		goto fO
	}
	aoy = int32(*(*uint8)(unsafe.Add(a, uint32(ia))))
	if uint32((aoy&223-91)&255) < 230 {
		goto fO
	}
	aoz = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+1)))
	if uint32((aoz-48)&255) < 10 {
		gA = ia
		goto co
	}
fO:
	yZ = yY + 1
	m.StepsLeft = b - 1
	RB = Fn1013(m, yZ, 45)
	a = m.M
	b = m.StepsLeft
	if RB != 0 {
		ia = yZ
		yY = RB
		goto AM
	}
	kA = yZ
	goto AF
AN:
	m.StepsLeft = b - 1
	aox = Fn1018(m, ia)
	a = m.M
	b = m.StepsLeft
	RA = aox
	goto AO
AG:
	RD = kA
	goto AH
AI:
	aoD = 0
	*(*uint8)(unsafe.Add(a, uint32(gA-1))) = uint8(aoD)
	goto AJ
AK:
	RG = 0
	y0 = RG
	y1 = RG
AP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RH = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if RH <= 0 {
		goto fP
	}
	e3 = RH + 2
	RI = 0
	aoH = *(*int32)(unsafe.Add(a, uint32(A)))
	if RI < aoH {
		y9 = RI
		goto cp
	}
	ib = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if e3 <= ib {
		y9 = 1
		goto cp
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(n)+52))
	pc = y2 + 1
	ic = e3 + ib
	if base.B2i32(ic <= e3)|base.B2i32(ic <= 0) != 0 {
		goto fQ
	}
	m.StepsLeft = b - 1
	y3 = Fn1061(m, ic)
	a = m.M
	b = m.StepsLeft
	if y3 == 0 {
		goto fQ
	}
	if y2 < 0 {
		goto fR
	}
	if pc < ib {
		goto AQ
	}
	y4 = ib
AR:
	if y4 < ic {
		goto AS
	}
	y5 = ic
AT:
	if y5 == 0 {
		goto fR
	}
	aoI = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, y3, aoI, y5)
fR:
	aoJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aoJ == 0 {
		goto fS
	}
	RJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if RJ == 25542640 {
		goto fS
	}
	m.StepsLeft = b - 1
	Fn1062(m, RJ)
	a = m.M
	b = m.StepsLeft
fS:
	RK = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(RK)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ic
	*(*int32)(unsafe.Add(a, uint32(n))) = y3
	za = RK
fT:
	if za == 0 {
		goto fP
	}
	RN = *(*int32)(unsafe.Add(a, uint32(n)+52))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = RN + 1
	aoM = *(*int32)(unsafe.Add(a, uint32(n)))
	aoN = 45
	*(*uint8)(unsafe.Add(a, uint32(RN+aoM))) = uint8(aoN)
	aoO = *(*int32)(unsafe.Add(a, uint32(n)))
	aoP = *(*int32)(unsafe.Add(a, uint32(n)+52))
	aoQ = 0
	*(*uint8)(unsafe.Add(a, uint32(aoO+aoP))) = uint8(aoQ)
fP:
	aoR = *(*int32)(unsafe.Add(a, uint32(p)+124))
	if y1 < aoR {
		goto AU
	}
	bC = 0
AV:
	RO = 45
	m.StepsLeft = b - 1
	RP = Fn1014(m, bC, RO)
	a = m.M
	b = m.StepsLeft
	aoU = int32(*(*uint8)(unsafe.Add(a, uint32(RP))))
	if aoU == RO {
		goto AW
	}
	pd = 0
AX:
	if pd == 0 {
		goto t3
	}
	RQ = 0
	*(*uint8)(unsafe.Add(a, uint32(pd))) = uint8(RQ)
	pe = pd + 1
	m.StepsLeft = b - 1
	pf = Fn1018(m, bC)
	a = m.M
	b = m.StepsLeft
	zb = m.G0
	dd = zb + -64
	m.G0 = dd
	aoV = *(*int32)(unsafe.Add(a, uint32(A)))
	if RQ < aoV {
		D = n
		goto A
	}
	RR = 0
	if bC|base.B2i32(pf == RR) != 0 {
		goto AY
	}
	RS = RR
AZ:
	if RS == 0 {
		goto A0
	}
	if pf < 0 {
		goto A1
	}
	de = pf
A2:
	if de <= 0 {
		D = n
		goto A
	}
	zc = *(*int32)(unsafe.Add(a, uint32(n)))
	kB = *(*int32)(unsafe.Add(a, uint32(n)+52))
	RT = zc + kB
	if RT == bC {
		goto A3
	}
	if base.B2i32(uint32(bC) < uint32(zc))|base.B2i32(uint32(RT) <= uint32(bC)) != 0 {
		goto fU
	}
	aoZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if de < aoZ-kB {
		goto fU
	}
	zd = 0
	*(*int32)(unsafe.Add(a, uint32(dd)+60)) = zd
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(dd)+16)) = uint16(zd)
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = zb + -47
	m.StepsLeft = b - 1
	ao0 = Fn8440(m, zb+-56, bC, de, A)
	a = m.M
	b = m.StepsLeft
	ao1 = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	ao2 = *(*int32)(unsafe.Add(a, uint32(dd)+60))
	m.StepsLeft = b - 1
	ze = Fn8440(m, n, ao1, ao2, A)
	a = m.M
	b = m.StepsLeft
	ao3 = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+16)))
	if ao3 == zd {
		D = ze
		goto A
	}
	RV = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	if RV == 25542640 {
		D = ze
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, RV)
	a = m.M
	b = m.StepsLeft
	D = ze
A:
	m.G0 = dd - -64
	apa = *(*int32)(unsafe.Add(a, uint32(D)+52))
	e4 = apa + 2
	RY = 0
	apb = *(*int32)(unsafe.Add(a, uint32(A)))
	if RY < apb {
		zm = RY
		goto cq
	}
	id = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if e4 <= id {
		zm = 1
		goto cq
	}
	zf = *(*int32)(unsafe.Add(a, uint32(D)+52))
	pg = zf + 1
	ie = e4 + id
	if base.B2i32(ie <= e4)|base.B2i32(ie <= 0) != 0 {
		goto fV
	}
	m.StepsLeft = b - 1
	zg = Fn1061(m, ie)
	a = m.M
	b = m.StepsLeft
	if zg == 0 {
		goto fV
	}
	if zf < 0 {
		goto fW
	}
	if pg < id {
		goto A4
	}
	zh = id
A5:
	if zh < ie {
		goto A6
	}
	zi = ie
A7:
	if zi == 0 {
		goto fW
	}
	apc = *(*int32)(unsafe.Add(a, uint32(D)))
	base.MemoryCopy(m, zg, apc, zi)
fW:
	apd = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if apd == 0 {
		goto fX
	}
	RZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if RZ == 25542640 {
		goto fX
	}
	m.StepsLeft = b - 1
	Fn1062(m, RZ)
	a = m.M
	b = m.StepsLeft
fX:
	R0 = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(R0)
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ie
	*(*int32)(unsafe.Add(a, uint32(D))) = zg
	zn = R0
fY:
	if zn != 0 {
		goto A8
	}
A9:
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = bC
	m.StepsLeft = b - 1
	apl = Fn1018(m, bC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = pe
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = apl
	m.StepsLeft = b - 1
	apm = Fn1018(m, pe)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = apm
	ard = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ard
	are = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(p))) = are
	kC = p + 76
	m.StepsLeft = b - 1
	apn = Fn8646(m)
	a = m.M
	b = m.StepsLeft
	if apn == 0 {
		goto j
	}
	apo = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = b - 1
	zo = Fn8593(m, apo, p+8)
	a = m.M
	b = m.StepsLeft
	if zo == 0 {
		goto j
	}
	app = *(*int32)(unsafe.Add(a, uint32(zo)+16))
	m.StepsLeft = b - 1
	R4 = Fn8593(m, app, p)
	a = m.M
	b = m.StepsLeft
	if R4 != 0 {
		goto Ba
	}
	ph = *(*int32)(unsafe.Add(a, uint32(zo)+20))
	if ph == 0 {
		goto j
	}
	if ph&1 != 0 {
		goto Bb
	}
Bc:
	if ph&2 == 0 {
		goto aX
	}
	R5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if R5 == 0 {
		goto aX
	}
	apt = *(*int32)(unsafe.Add(a, uint32(p)))
	zp = apt
	zq = 0
	R6 = R5
Bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R7 = int32(*(*uint8)(unsafe.Add(a, uint32(zp))))
	if R7 != 45 {
		goto Be
	}
	if 5 < uint32(zq-3) {
		goto aX
	}
	zr = 0
Bf:
	R9 = 1
	Sa = R6 - R9
	if Sa != 0 {
		zp = zp + R9
		zq = zr
		R6 = Sa
		goto Bd
	}
	if uint32(zr-3) < 6 {
		goto fZ
	}
aX:
	if ph&4 == 0 {
		goto j
	}
	kD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if kD == 0 {
		goto j
	}
	zs = *(*int32)(unsafe.Add(a, uint32(p)))
	apu = int32(*(*uint8)(unsafe.Add(a, uint32(zs))))
	if base.B2i32(kD == 1)|base.B2i32(uint32((apu&223-91)&255) < 230) != 0 {
		goto j
	}
	apv = int32(*(*uint8)(unsafe.Add(a, uint32(zs)+1)))
	if uint32((apv&223-91)&255) < 230 {
		goto j
	}
	Sb = 2
	if kD == Sb {
		goto j
	}
	zt = Sb
Bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	apw = int32(*(*uint8)(unsafe.Add(a, uint32(zt+zs))))
	if apw&223 != 90 {
		goto j
	}
	Sc = zt + 1
	if kD != Sc {
		zt = Sc
		goto Bg
	}
	if kD != 6 {
		goto j
	}
fZ:
	arg = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(kC))) = arg
Bh:
	apx = 1
	*(*uint8)(unsafe.Add(a, uint32(kC)+8)) = uint8(apx)
Bi:
	apy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+84)))
	if apy == 1 {
		goto Bj
	}
	m.StepsLeft = b - 1
	apB = Fn1018(m, pe)
	a = m.M
	b = m.StepsLeft
	e5 = pe
	kE = apB
Bk:
	zu = m.G0
	df = zu + -64
	m.G0 = df
	apC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 0 < apC {
		goto B
	}
	Se = 0
	if e5|base.B2i32(kE == Se) != 0 {
		goto Bl
	}
	Sf = Se
Bm:
	if Sf == 0 {
		goto Bn
	}
	if kE < 0 {
		goto Bo
	}
	dg = kE
Bp:
	if dg <= 0 {
		goto B
	}
	zv = *(*int32)(unsafe.Add(a, uint32(n)))
	kF = *(*int32)(unsafe.Add(a, uint32(n)+52))
	Sg = zv + kF
	if Sg == e5 {
		goto Bq
	}
	if base.B2i32(uint32(e5) < uint32(zv))|base.B2i32(uint32(Sg) <= uint32(e5)) != 0 {
		goto f0
	}
	apG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if dg < apG-kF {
		goto f0
	}
	zw = 0
	*(*int32)(unsafe.Add(a, uint32(df)+60)) = zw
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(df)+16)) = uint16(zw)
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = zu + -47
	m.StepsLeft = b - 1
	apH = Fn8440(m, zu+-56, e5, dg, A)
	a = m.M
	b = m.StepsLeft
	apI = *(*int32)(unsafe.Add(a, uint32(df)+8))
	apJ = *(*int32)(unsafe.Add(a, uint32(df)+60))
	m.StepsLeft = b - 1
	apK = Fn8440(m, n, apI, apJ, A)
	a = m.M
	b = m.StepsLeft
	apL = int32(*(*uint8)(unsafe.Add(a, uint32(df)+16)))
	if apL == zw {
		goto B
	}
	Si = *(*int32)(unsafe.Add(a, uint32(df)+8))
	if Si == 25542640 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, Si)
	a = m.M
	b = m.StepsLeft
B:
	m.G0 = df - -64
	Sl = y1 + 1
	apS = *(*int32)(unsafe.Add(a, uint32(p)+124))
	if Sl < apS {
		y0 = y0 + 4
		y1 = Sl
		goto AP
	}
	goto AL
cp:
	za = y9
	goto fT
fQ:
	if e3 <= 0 {
		goto f1
	}
	m.StepsLeft = b - 1
	y6 = Fn1061(m, e3)
	a = m.M
	b = m.StepsLeft
	if y6 == 0 {
		goto f1
	}
	if y2 < 0 {
		goto f2
	}
	if pc < ib {
		goto Br
	}
	y7 = ib
Bs:
	if y7 < e3 {
		goto Bt
	}
	y8 = e3
Bu:
	if y8 == 0 {
		goto f2
	}
	aoK = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, y6, aoK, y8)
f2:
	aoL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aoL == 0 {
		goto f3
	}
	RL = *(*int32)(unsafe.Add(a, uint32(n)))
	if RL == 25542640 {
		goto f3
	}
	m.StepsLeft = b - 1
	Fn1062(m, RL)
	a = m.M
	b = m.StepsLeft
f3:
	RM = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(RM)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e3
	*(*int32)(unsafe.Add(a, uint32(n))) = y6
	za = RM
	goto fT
AQ:
	y4 = pc
	goto AR
AS:
	y5 = y4
	goto AT
f1:
	*(*int32)(unsafe.Add(a, uint32(A))) = 7
	y9 = 0
	goto cp
Br:
	y7 = pc
	goto Bs
Bt:
	y8 = y7
	goto Bu
AU:
	aoS = *(*int32)(unsafe.Add(a, uint32(p)+132))
	aoT = *(*int32)(unsafe.Add(a, uint32(aoS+y0)))
	bC = aoT
	goto AV
AW:
	pd = RP
	goto AX
AY:
	RS = base.B2i32(-1 <= pf)
	goto AZ
A0:
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	D = n
	goto A
A1:
	m.StepsLeft = b - 1
	aoW = Fn1018(m, bC)
	a = m.M
	b = m.StepsLeft
	de = aoW
	goto A2
A3:
	aoX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if !(aoX-kB <= de) {
		RU = de + kB
		*(*int32)(unsafe.Add(a, uint32(n)+52)) = RU
		aoY = 0
		*(*uint8)(unsafe.Add(a, uint32(RU+zc))) = uint8(aoY)
		D = n
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 5
	D = n
	goto A
fU:
	RW = 0
	m.StepsLeft = b - 1
	ao4 = Fn8438(m, n, de+kB+1, RW, A)
	a = m.M
	b = m.StepsLeft
	if ao4 == RW {
		D = n
		goto A
	}
	if de != 0 {
		goto Bv
	}
Bw:
	ao7 = *(*int32)(unsafe.Add(a, uint32(n)+52))
	RX = ao7 + de
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = RX
	ao8 = *(*int32)(unsafe.Add(a, uint32(n)))
	ao9 = 0
	*(*uint8)(unsafe.Add(a, uint32(ao8+RX))) = uint8(ao9)
	D = n
	goto A
Bv:
	ao5 = *(*int32)(unsafe.Add(a, uint32(n)))
	ao6 = *(*int32)(unsafe.Add(a, uint32(n)+52))
	base.MemoryCopy(m, ao5+ao6, bC, de)
	goto Bw
cq:
	zn = zm
	goto fY
fV:
	if e4 <= 0 {
		goto f4
	}
	m.StepsLeft = b - 1
	zj = Fn1061(m, e4)
	a = m.M
	b = m.StepsLeft
	if zj == 0 {
		goto f4
	}
	if zf < 0 {
		goto f5
	}
	if pg < id {
		goto Bx
	}
	zk = id
By:
	if zk < e4 {
		goto Bz
	}
	zl = e4
BA:
	if zl == 0 {
		goto f5
	}
	ape = *(*int32)(unsafe.Add(a, uint32(D)))
	base.MemoryCopy(m, zj, ape, zl)
f5:
	apf = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if apf == 0 {
		goto f6
	}
	R1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if R1 == 25542640 {
		goto f6
	}
	m.StepsLeft = b - 1
	Fn1062(m, R1)
	a = m.M
	b = m.StepsLeft
f6:
	R2 = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(R2)
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = e4
	*(*int32)(unsafe.Add(a, uint32(D))) = zj
	zn = R2
	goto fY
A4:
	zh = pg
	goto A5
A6:
	zi = zh
	goto A7
f4:
	*(*int32)(unsafe.Add(a, uint32(A))) = 7
	zm = 0
	goto cq
Bx:
	zk = pg
	goto By
Bz:
	zl = zk
	goto BA
A8:
	R3 = *(*int32)(unsafe.Add(a, uint32(D)+52))
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = R3 + 1
	apg = *(*int32)(unsafe.Add(a, uint32(D)))
	aph = 45
	*(*uint8)(unsafe.Add(a, uint32(R3+apg))) = uint8(aph)
	api = *(*int32)(unsafe.Add(a, uint32(D)))
	apj = *(*int32)(unsafe.Add(a, uint32(D)+52))
	apk = 0
	*(*uint8)(unsafe.Add(a, uint32(api+apj))) = uint8(apk)
	goto A9
j:
	Sd = 0
	*(*uint8)(unsafe.Add(a, uint32(kC))) = uint8(Sd)
	*(*uint8)(unsafe.Add(a, uint32(kC)+8)) = uint8(Sd)
	goto Bi
Ba:
	arf = *(*int64)(unsafe.Add(a, uint32(R4)+8))
	*(*int64)(unsafe.Add(a, uint32(kC))) = arf
	goto Bh
Bb:
	apq = *(*int32)(unsafe.Add(a, uint32(p)))
	apr = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	aps = Fn8651(m, apq, apr)
	a = m.M
	b = m.StepsLeft
	if aps != 0 {
		goto fZ
	}
	goto Bc
Be:
	R8 = base.B2i32(uint32((R7&223-65)&255) < 26)
	if R8 == 0 {
		goto aX
	}
	zr = zq + R8
	goto Bf
Bj:
	apz = *(*int32)(unsafe.Add(a, uint32(p)+76))
	apA = *(*int32)(unsafe.Add(a, uint32(p)+80))
	e5 = apz
	kE = apA
	goto Bk
Bl:
	Sf = base.B2i32(-1 <= kE)
	goto Bm
Bn:
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	goto B
Bo:
	m.StepsLeft = b - 1
	apD = Fn1018(m, e5)
	a = m.M
	b = m.StepsLeft
	dg = apD
	goto Bp
Bq:
	apE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if !(apE-kF <= dg) {
		Sh = dg + kF
		*(*int32)(unsafe.Add(a, uint32(n)+52)) = Sh
		apF = 0
		*(*uint8)(unsafe.Add(a, uint32(Sh+zv))) = uint8(apF)
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 5
	goto B
f0:
	Sj = 0
	m.StepsLeft = b - 1
	apM = Fn8438(m, n, dg+kF+1, Sj, A)
	a = m.M
	b = m.StepsLeft
	if apM == Sj {
		goto B
	}
	if dg != 0 {
		goto BB
	}
BC:
	apP = *(*int32)(unsafe.Add(a, uint32(n)+52))
	Sk = apP + dg
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = Sk
	apQ = *(*int32)(unsafe.Add(a, uint32(n)))
	apR = 0
	*(*uint8)(unsafe.Add(a, uint32(apQ+Sk))) = uint8(apR)
	goto B
BB:
	apN = *(*int32)(unsafe.Add(a, uint32(n)))
	apO = *(*int32)(unsafe.Add(a, uint32(n)+52))
	base.MemoryCopy(m, apN+apO, e5, dg)
	goto BC
t4:
	m.StepsLeft = b - 1
	Fn1062(m, zx)
	a = m.M
	b = m.StepsLeft
	goto t5
t6:
	m.StepsLeft = b - 1
	Fn1062(m, zy)
	a = m.M
	b = m.StepsLeft
	goto t7
t1:
	Ss = Sq
	pk = Sr
BD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	St = *(*int32)(unsafe.Add(a, uint32(pk)))
	if St != 0 {
		goto BE
	}
BF:
	Su = *(*int32)(unsafe.Add(a, uint32(pk+4)))
	if Su != 0 {
		goto BG
	}
BH:
	zz = Ss + 2
	if pj&-2 != zz {
		Ss = zz
		pk = pk + 8
		goto BD
	}
	if pj&1 == 0 {
		goto aJ
	}
	Sv = zz
	goto t2
BE:
	m.StepsLeft = b - 1
	m.T0[pi].(func(*base.Module, int32))(m, St)
	a = m.M
	b = m.StepsLeft
	goto BF
BG:
	m.StepsLeft = b - 1
	m.T0[pi].(func(*base.Module, int32))(m, Su)
	a = m.M
	b = m.StepsLeft
	goto BH
tI:
	m.StepsLeft = b - 1
	apY = Fn1018(m, pA)
	a = m.M
	b = m.StepsLeft
	SK = apY
	goto tJ
tK:
	m.StepsLeft = b - 1
	apZ = Fn1018(m, zE)
	a = m.M
	b = m.StepsLeft
	SL = apZ
	goto tL
f7:
	m.StepsLeft = b - 1
	e6 = Fn1018(m, bE)
	a = m.M
	b = m.StepsLeft
	pD = 0
	if base.B2i32(bE&3 == pD)|base.B2i32(e6 == pD) == pD {
		goto BI
	}
	gT = bE
	gU = e6
	kM = base.B2i32(e6 != pD)
aY:
	if kM == 0 {
		goto f8
	}
	aqb = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	if base.B2i32(64 == aqb)|base.B2i32(uint32(gU) < 4) == 0 {
		goto BJ
	}
	Tg = gT
	z2 = gU
BK:
	if z2 == 0 {
		goto f8
	}
	ii = Tg
	ij = z2
au:
	pL = ii
	Th = ij
BL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aqd = int32(*(*uint8)(unsafe.Add(a, uint32(pL))))
	if 64 == aqd {
		goto BM
	}
	Ti = 1
	Tj = Th - Ti
	if Tj != 0 {
		pL = pL + Ti
		Th = Tj
		goto BL
	}
f8:
	z3 = 0
BN:
	if z3 != 0 {
		goto BO
	}
	z4 = -1
BP:
	if z4 == -1 {
		Tr = kI
		Ts = gR
		Tt = ih
		Tu = kJ
		z8 = gS
		Tv = kK
		Tw = kL
		goto d2
	}
	ik = kI
	il = gR
	bF = ih
	im = kJ
	bG = bE + z4
	in = gS
	io = kK
	au = kL
	goto am
ea:
	bE = S7
	goto f7
s7:
	S7 = gR + 203
	goto ea
s8:
	ap6 = *(*int32)(unsafe.Add(a, uint32(S4)+28))
	S5 = *(*int32)(unsafe.Add(a, uint32(ap6)+4))
	if S5 != 0 {
		goto BQ
	}
	S6 = 8637602
BR:
	bE = S6
	goto f7
BQ:
	S6 = S5
	goto BR
BI:
	ap7 = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if ap7 == 64 {
		goto BS
	}
	S8 = 1
	pE = e6 - S8
	zW = 0
	pF = bE + S8
	if base.B2i32(pF&3 == zW)|base.B2i32(pE == zW) != 0 {
		gT = pF
		gU = pE
		kM = base.B2i32(pE != zW)
		goto aY
	}
	ap8 = int32(*(*uint8)(unsafe.Add(a, uint32(pF))))
	if ap8 == 64 {
		ii = pF
		ij = pE
		goto au
	}
	S9 = 2
	pG = e6 - S9
	zX = 0
	pH = bE + S9
	if base.B2i32(pH&3 == zX)|base.B2i32(pG == zX) != 0 {
		gT = pH
		gU = pG
		kM = base.B2i32(pG != zX)
		goto aY
	}
	ap9 = int32(*(*uint8)(unsafe.Add(a, uint32(pH))))
	if ap9 == 64 {
		ii = pH
		ij = pG
		goto au
	}
	zY = 3
	pI = e6 - zY
	zZ = 0
	pJ = bE + zY
	if base.B2i32(pJ&zY == zZ)|base.B2i32(pI == zZ) != 0 {
		gT = pJ
		gU = pI
		kM = base.B2i32(pI != zZ)
		goto aY
	}
	aqa = int32(*(*uint8)(unsafe.Add(a, uint32(pJ))))
	if aqa == 64 {
		ii = pJ
		ij = pI
		goto au
	}
	Ta = 4
	Tb = e6 - Ta
	gT = bE + Ta
	gU = Tb
	kM = base.B2i32(Tb != 0)
	goto aY
BS:
	ii = bE
	ij = e6
	goto au
BJ:
	pK = gT
	z0 = gU
BT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aqc = *(*int32)(unsafe.Add(a, uint32(pK)))
	Tc = aqc ^ 1077952576
	Td = -2139062144
	if (16843008-Tc|Tc)&Td != Td {
		ii = pK
		ij = z0
		goto au
	}
	Te = 4
	Tf = pK + Te
	z1 = z0 - Te
	if 3 < uint32(z1) {
		pK = Tf
		z0 = z1
		goto BT
	}
	Tg = Tf
	z2 = z1
	goto BK
BM:
	z3 = pL
	goto BN
BO:
	z4 = z3 - bE
	goto BP
sG:
	Tl = base.B2i32(-1 <= pM)
	goto sH
sI:
	*(*int32)(unsafe.Add(a, uint32(bF))) = 1
	goto t
sJ:
	m.StepsLeft = b - 1
	aqf = Fn1018(m, bG)
	a = m.M
	b = m.StepsLeft
	di = aqf
	goto sK
sL:
	aqg = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if !(aqg-kN <= di) {
		Tn = di + kN
		*(*int32)(unsafe.Add(a, uint32(au)+52)) = Tn
		aqh = 0
		*(*uint8)(unsafe.Add(a, uint32(Tn+z6))) = uint8(aqh)
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = 5
	goto t
d3:
	Tp = 0
	m.StepsLeft = b - 1
	aqo = Fn8438(m, au, di+kN+1, Tp, bF)
	a = m.M
	b = m.StepsLeft
	if aqo == Tp {
		goto t
	}
	if di != 0 {
		goto BU
	}
BV:
	aqr = *(*int32)(unsafe.Add(a, uint32(au)+52))
	Tq = aqr + di
	*(*int32)(unsafe.Add(a, uint32(au)+52)) = Tq
	aqs = *(*int32)(unsafe.Add(a, uint32(au)))
	aqt = 0
	*(*uint8)(unsafe.Add(a, uint32(aqs+Tq))) = uint8(aqt)
	goto t
BU:
	aqp = *(*int32)(unsafe.Add(a, uint32(au)))
	aqq = *(*int32)(unsafe.Add(a, uint32(au)+52))
	base.MemoryCopy(m, aqp+aqq, bG, di)
	goto BV
sC:
	m.StepsLeft = b - 1
	Fn1062(m, Ad)
	a = m.M
	b = m.StepsLeft
	goto sD
sE:
	m.StepsLeft = b - 1
	Fn1062(m, Ae)
	a = m.M
	b = m.StepsLeft
	goto sF
f9:
	Aj = int32(*(*uint8)(unsafe.Add(a, uint32(TC))))
	TG = int32(*(*uint8)(unsafe.Add(a, uint32(Ai))))
	if base.B2i32(Aj == 0)|base.B2i32(Aj != TG) != 0 {
		An = Aj
		Ao = TG
		goto ga
	}
	TH = 1
	Ak = TC + TH
	Al = Ai + TH
BW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(Al))))
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(Ak))))
	if pP == 0 {
		An = pP
		Ao = Am
		goto ga
	}
	TI = 1
	if pP == Am {
		Ak = Ak + TI
		Al = Al + TI
		goto BW
	}
	An = pP
	Ao = Am
ga:
	if An-Ao != 0 {
		bH = ip
		bI = 1
		av = Af
		bJ = Ag
		bK = Ah
		goto g
	}
	Ap = 0
	*(*int32)(unsafe.Add(a, uint32(pO)+52)) = Ap
	aqA = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*uint8)(unsafe.Add(a, uint32(aqA))) = uint8(Ap)
	bH = ip
	bI = Ap
	av = Af
	bJ = Ag
	bK = Ah
	goto g
dY:
	Ai = TF
	goto f9
sd:
	TF = ip + 19
	goto dY
se:
	aqz = *(*int32)(unsafe.Add(a, uint32(ip)+28))
	TD = *(*int32)(unsafe.Add(a, uint32(aqz)+4))
	if TD != 0 {
		goto BX
	}
	TE = 8637602
BY:
	Ai = TE
	goto f9
BX:
	TE = TD
	goto BY
sw:
	m.StepsLeft = b - 1
	Fn1062(m, Ar)
	a = m.M
	b = m.StepsLeft
	goto sx
sy:
	m.StepsLeft = b - 1
	Fn1062(m, As)
	a = m.M
	b = m.StepsLeft
	goto sz
pt:
	aqF = *(*int32)(unsafe.Add(a, uint32(av)+232))
	ir = aqF
	goto aC
pu:
	pS = iq
	TM = TL
BZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	TN = *(*int32)(unsafe.Add(a, uint32(pS)))
	if TN != 0 {
		goto B0
	}
B1:
	TO = *(*int32)(unsafe.Add(a, uint32(pS+4)))
	if TO != 0 {
		goto B2
	}
B3:
	Au = TM + 2
	if pR&-2 != Au {
		pS = pS + 8
		TM = Au
		goto BZ
	}
	if pR&1 == 0 {
		ir = iq
		goto aC
	}
	TP = Au
	goto pv
B0:
	m.StepsLeft = b - 1
	m.T0[pQ].(func(*base.Module, int32))(m, TN)
	a = m.M
	b = m.StepsLeft
	goto B1
B2:
	m.StepsLeft = b - 1
	m.T0[pQ].(func(*base.Module, int32))(m, TO)
	a = m.M
	b = m.StepsLeft
	goto B3
id:
	Av = *(*int32)(unsafe.Add(a, uint32(cs)+36))
	TY = 0
	aqI = m.G0
	dU = aqI - 32
	m.G0 = dU
	if Av == TY {
		goto B4
	}
	*(*int32)(unsafe.Add(a, uint32(dU)+20)) = Av
	m.StepsLeft = b - 1
	aqM = Fn1018(m, Av)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dU)+24)) = aqM
	arj = *(*int64)(unsafe.Add(a, uint32(dU)+20))
	*(*int64)(unsafe.Add(a, uint32(dU)+8)) = arj
	m.StepsLeft = b - 1
	aqN = Fn8479(m, cr, dU+8, TY)
	a = m.M
	b = m.StepsLeft
gb:
	m.G0 = dU + 32
	goto ie
B4:
	TZ = *(*int32)(unsafe.Add(a, _consts[69]))
	if TZ == 0 {
		goto B5
	}
	Aw = TZ
B6:
	if cr == Aw {
		goto gb
	}
	T1 = 4
	Ax = cr + T1
	aqK = int32(*(*uint8)(unsafe.Add(a, uint32(Ax))))
	if aqK != 2 {
		goto cr
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(cr)+28))
	if kQ == 0 {
		goto cr
	}
	Ay = *(*int32)(unsafe.Add(a, uint32(kQ)+8))
	T2 = 0
	if base.B2i32(Ay == T2)|base.B2i32(Ay == 25542640) == T2 {
		goto B7
	}
B8:
	Az = *(*int32)(unsafe.Add(a, uint32(kQ)+4))
	T3 = 0
	if base.B2i32(Az == T3)|base.B2i32(Az == 25542640) == T3 {
		goto B9
	}
Ca:
	if kQ == 25542640 {
		goto cr
	}
	m.StepsLeft = b - 1
	Fn1062(m, kQ)
	a = m.M
	b = m.StepsLeft
cr:
	aqL = 0
	*(*uint8)(unsafe.Add(a, uint32(Ax))) = uint8(aqL)
	m.StepsLeft = b - 1
	Fn8478(m, Ax, Aw+T1)
	a = m.M
	b = m.StepsLeft
	goto gb
B5:
	*(*int32)(unsafe.Add(a, uint32(dU)+28)) = 0
	m.StepsLeft = b - 1
	aqJ = Fn8475(m, dU+28)
	a = m.M
	b = m.StepsLeft
	Aw = aqJ
	goto B6
B7:
	m.StepsLeft = b - 1
	Fn1062(m, Ay)
	a = m.M
	b = m.StepsLeft
	goto B8
B9:
	m.StepsLeft = b - 1
	Fn1062(m, Az)
	a = m.M
	b = m.StepsLeft
	goto Ca
ig:
	T5 = *(*int32)(unsafe.Add(a, uint32(cs)+36))
	if T5 != 25542640 {
		goto Cb
	}
Cc:
	if 0 < T4 {
		ct = cr
		cu = cs
		bL = gV
		goto e
	}
	e8 = cr
	e9 = cs
	dV = gV
	goto J
Cb:
	m.StepsLeft = b - 1
	Fn1062(m, T5)
	a = m.M
	b = m.StepsLeft
	goto Cc
g5:
	m.StepsLeft = b - 1
	Fn1062(m, AA)
	a = m.M
	b = m.StepsLeft
	goto g6
g7:
	m.StepsLeft = b - 1
	Fn1062(m, AB)
	a = m.M
	b = m.StepsLeft
	goto g8
}
