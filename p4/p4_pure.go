//go:build !arm64 && !amd64

package p4

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p3"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn5211(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var lp, awF, d, w, GN, GO, awG, GP, GQ, q, GR, e, g, awH, fH, lq int32
	var lr, J, b, f, ls, lt, rq, awI, GS, awJ, GT, GU, GV, awK, GW, GX int32
	var GY, rr, lu, awL, GZ, G2, awM, G3, G4, awN, awO, G5, G6, awP, awQ, G7 int32
	var G8, awR, awS, G9, Ha, awT, awU, Hb, Hc, Hd, He, awV, Hf, Hg, b0, Hh int32
	var Hi, awW, Hj, Hk, Hl, awX, Hm, Hn, awY, Ho, Hp, Hq, Hr, fI, awZ, aw0 int32
	var aw1, Hs, aw2, lv, aw3, Ht, Hu, aw4, Hv, Hw, Hx, Hy, aw5, aw6, Hz, HA int32
	var aw7, b1, HB, HC, aw8, HD, aw9, HE, HF, axa, HG, HH, axb, HI, axc, HJ int32
	var HK, HL, axd, rs, lw, axe, HM, HN, axf, HO, axg, HP, axh, HQ, HR, HS int32
	var axi, rt, lx, axj, HT, HU, axk, HV, axl, axm, HW, axn, HX, axo, axp, K int32
	var axq, L, axr, HY, axs, axt, ly, axu, HZ, axv, ru, axw, axx, H0, axy, axz int32
	var H1, H2, axA, axB, H3, axC, H4, axD, axE, axF, axG, axH, axI, axJ, axK, axL int32
	var H5, fJ, H6, axM, H7, axN, axO, axP, H8, H9, axQ, lz, axR, Ia, Ib, axS int32
	var axT, axU, axV, axW, Ic, axX, fK, axY, rv, axZ, ax0, ax1, ax2, ax3, ax4, ax5 int32
	var ax6, ax7, ax8, ax9, aya, Id, Ie, ayb, ayc, ayd, aye, ayf, ayg, ayh, ayi, ayj int32
	var If, ayk, ayl, Ig, aym, Ih, ayn, ayo, ayp, ayq, Ii, ayr, ays, ayt, ayu, ayv int32
	var ayw, ayx, ayy, Ij, ayz, ayA, ayB, ayC, Ik, ayD, Il, ayE, ayF, ayG, ayH, ayI int32
	var ayJ, ayK, ayL, ayM, ayN, Im, ayO, ayP, ayQ, ayR, ayS, In, ayT, ayU, ayV, ayW int32
	var ayX, Io, ayY, ayZ, ay0, ay1, ay2, Ip, ay3, ay4, ay5, ay6, ay7, Iq, ay8, ay9 int32
	var aza, azb, azc, hu, Ir, azd, aze, azf, azg, azh, rw, Is, It, Iu, azi, azj int32
	var azk, azl, azm, azn, azo, Iv, azp, azq, azr, azs, azt, Iw, azu, azv, azw, azx int32
	var azy, azz, Ix, azA, azB, Iy, azC, azD, azE, Iz, azF, dL, azG, azH, azI, IA int32
	var fL, IB, azJ, azK, IC, ID, IE, azL, lA, azM, IF, IG, azN, IH, azO, azP int32
	var azQ, azR, azS, II, lB, azT, IJ, IK, azU, azV, azW, IL, azX, azY, azZ, az0 int32
	var IM, az1, az2, az3, az4, az5, IN, az6, IO, az7, cQ, IP, az8, IQ, dM, dN int32
	var bE, az9, dO, lC, aAa, IR, rx, IS, aAb, IT, IU, aAc, IV, ry, IW, aAd int32
	var IX, IY, rz, aAe, hv, aAf, aAg, IZ, I0, aAh, aAi, I1, I2, dP, I3, bF int32
	var I4, I5, I6, aAj, I7, aAk, lD, I8, ao, I9, Ja, rA, aAl, lE, hw, aAm int32
	var rB, Jb, aAn, rC, aAo, rD, Jc, rE, aAp, rF, Jd, Je, Jf, Jg, Jh, Ji int32
	var aAq, Jj, aAr, lF, Jk, ap, Jl, Jm, rG, aAs, lG, hx, aAt, rH, Jn, aAu int32
	var rI, aAv, rJ, Jo, rK, aAw, rL, Jp, Jq, Jr, Js, aAx, Jt, aAy, Ju, Jv int32
	var Jw, aAz, al, aAA, rM, aAB, Jx, aAC, Jy, H, aAD, rN, b2, aAE, Jz, fM int32
	var rO, JA, aAF, aAG, aAH, aAI, aAJ, JB, JC, dQ, b3, S, aAK, JD, aAL, JE int32
	var bk, aAM, aAN, JF, JG, rP, aAO, hy, JH, JI, JJ, rQ, JK, aAP, aAQ, JL int32
	var JM, aAR, rR, JN, lH, JO, JP, rS, rT, JQ, JR, aAS, JS, JT, JU, JV int32
	var JW, rU, JX, rV, rW, JY, JZ, J0, J1, aAT, J2, J3, J4, rX, J5, hz int32
	var hA, rY, J6, aAU, aAV, rZ, J7, aAW, aAX, aAY, r0, r1, J8, aAZ, r2, aA0 int32
	var r3, J9, r4, aA1, r5, Ka, Kb, aA2, aA3, aA4, aA5, aA6, aA7, aA8, aA9, r6 int32
	var aBa, aq, aBb, aBc, aBd, aBe, aBf, aBg, aBh, aBi, Kc, Kd, Ke, Kf, Kg, Kh int32
	var Ki, b4, b5, lI, r7, aBj, aBk, aBl, r8, r9, aBm, aBn, Kj, aBo, Kk, sa int32
	var aBp, aBq, aBr, aBs, aBt, lJ, Kl, sb, aBu, Km, aBv, aBw, aBx, aBy, aBz, lK int32
	var sc, Kn, Ko, bQ, Kp, aBA, aBB, aBC, Kq, aBD, aBE, sd, aBF, aBG, aBH, aBI int32
	var aBJ, aBK, Kr, aBL, aBM, Ks, aBN, aBO, aBP, aBQ, aBR, Kt, aBS, aBT, Ku, aBU int32
	var Kv, aBV, aBW, aBX, aBY, Kw, aBZ, aB0, aB1, aB2, aB3, Kx, aB4, Ky, aB5, aB6 int32
	var Kz, aB7, KA, aB8, aB9, aCa, aCb, se, aCc, KB, KC, aCd, KD, aCe, lL, aCf int32
	var aCg, aCh, aCi, aCj, KE, KF, aCk, KG, aCl, aCm, aCn, KH, aCo, aCp, aCq, aCr int32
	var KI, aCs, aCt, aCu, KJ, aCv, aCw, aCx, aCy, KK, aCz, aCA, aCB, KL, aCC, aCD int32
	var KM, aCE, aCF, aCG, aCH, sf, aCI, aCJ, aCK, KN, aCL, aCM, aCN, aCO, aCP, KO int32
	var aCQ, KP, aCR, aCS, KQ, KR, lM, aCT, KS, KT, KU, aCU, aCV, KV, KW, lN int32
	var aCW, KX, KY, KZ, aCX, K0, aCY, K1, K2, aCZ, K3, aC0, aC1, aC2, K4, K5 int32
	var K6, K7, aC3, K8, aC4, K9, La, Lb, Lc, aC5, Ld, aC6, aC7, hB, aC8, aC9 int32
	var Le, Lf, aDa, Lg, Lh, aDb, Li, hC, sg, Lj, Lk, Ll, Lm, sh, Ln, Lo int32
	var aDc, aDd, fN, aDe, aDf, aDg, aDh, B, ad, Lp, aDi, Lq, fO, lO, dR, aDj int32
	var Lr, Ls, Lt, aDk, aP, aDl, aDm, aDn, aDo, dS, Lu, Lv, Lw, Lx, aDp, aDq int32
	var aDr, aDs, aDt, aDu, aDv, aDw, aDx, aDy, aDz, si, Ly, Lz, LA, LB, aDA, aDB int32
	var LC, LD, lP, sj, LE, aDC, LF, LG, cR, lQ, b6, T, aDD, LH, aDE, LI int32
	var bl, aDF, aDG, LJ, LK, sk, aDH, hD, LL, LM, LN, sl, LO, aDI, aDJ, LP int32
	var LQ, aDK, sm, LR, lR, LS, LT, sn, so, LU, LV, aDL, LW, LX, LY, LZ int32
	var L0, sp, L3, sq, sr, L4, Ma, Mb, Mc, aDM, Md, Me, Mf, ss, Mg, hE int32
	var hF, st, Mh, aDN, aDO, su, Mi, aDP, aDQ, aDR, sv, sw, Mj, aDS, sx, aDT int32
	var sy, Mk, sz, aDU, sA, Ml, Mm, aDV, aDW, aDX, aDY, aDZ, aD0, aD1, aD2, sB int32
	var aD3, ar, aD4, aD5, aD6, aD7, aD8, aD9, aEa, aEb, Mn, Mo, Mp, Mq, Mr, Ms int32
	var Mt, b7, b8, lS, sC, aEc, aEd, aEe, sD, Mu, fP, aEf, aEg, Mv, Mw, Mx int32
	var aEh, My, aEi, Mz, aEj, aEk, lT, lU, sE, aEl, sF, MA, aEm, aEn, aEo, aEp int32
	var MB, aEq, lV, lW, MC, aEr, aEs, MD, sG, aEt, aEu, sH, ME, hG, sI, sJ int32
	var aEv, aEw, MF, MG, aEx, dT, MH, aEy, MI, MJ, aEz, fQ, aEA, aEB, aEC, MK int32
	var v, fR, aED, ML, b9, hH, sK, MM, sL, aEE, hI, fS, aEF, dU, lX, aEG int32
	var MN, sM, aEH, MO, MP, aEI, sN, aEJ, sO, MQ, sP, aEK, sQ, MR, aEL, MS int32
	var sR, aEM, MT, MU, MV, lY, lZ, aEN, aEO, aEP, aEQ, aER, aES, aET, aEU, MW int32
	var aEV, MX, MY, aEW, sS, aEX, sT, MZ, sU, aEY, sV, M0, M1, hJ, M2, aEZ int32
	var z, l4, dV, aE0, M3, M4, M5, aE1, aQ, aE2, aE3, aE4, aE5, dW, M6, M7 int32
	var M8, aE6, aE7, aE8, aE9, aFa, aFb, aFc, aFd, aFe, aFf, aFg, sW, M9, Na, Nb int32
	var Nc, aFh, aFi, Nd, Ne, l5, sX, Nf, aFj, Ng, aFk, Nh, Ni, cS, l6, ca int32
	var U, aFl, Nj, aFm, Nk, bm, aFn, aFo, Nl, Nm, sY, aFp, hK, Nn, No, Np int32
	var sZ, Nq, aFq, aFr, Nr, Ns, aFs, s0, Nt, l7, Nu, Nv, s1, s2, Nw, Nx int32
	var aFt, Ny, Nz, NA, NB, NC, s3, ND, s4, s5, NE, NF, NG, NH, aFu, NI int32
	var NJ, NK, s6, NL, hL, hM, s7, NM, aFv, aFw, s8, NN, aFx, aFy, aFz, s9 int32
	var ta, NO, aFA, tb, aFB, tc, NP, td, aFC, te, NQ, NR, aFD, aFE, aFF, aFG int32
	var aFH, aFI, aFJ, aFK, tf, aFL, as, aFM, aFN, aFO, aFP, aFQ, aFR, aFS, aFT, NS int32
	var NT, NU, NV, NW, NX, NY, cb, cc, l8, tg, aFU, aFV, aFW, th, NZ, fT int32
	var aFX, aFY, N0, N1, N2, aFZ, N3, aF0, N4, aF1, N5, aF2, l9, ma, ti, aF3 int32
	var tj, N6, aF4, aF5, aF6, aF7, N7, aF8, mb, mc, N8, aF9, aGa, N9, tk, aGb int32
	var aGc, tl, Oa, hN, tm, tn, aGd, aGe, Ob, Oc, ba, Od, aGf, Oe, Of, aGg int32
	var to, Og, aGh, Oh, aGi, aGj, y, Oi, aGk, tp, Oj, Ok, md, Ol, Om, aGl int32
	var On, aGm, Oo, Op, Oq, tq, tr, Or, aGn, aR, hO, cT, Os, aGo, aGp, me int32
	var ts, aGq, aGr, mf, aGs, aGt, aGu, tt, Ot, tu, aGv, dX, tv, aGw, Ou, dY int32
	var mg, aGx, Ov, Ow, tw, aGy, Ox, Oy, aGz, Oz, OA, tx, aGA, OB, OC, mh int32
	var mi, mj, aGB, aGC, aGD, aGE, aGF, aGG, aGH, aGI, OD, aGJ, OE, OF, aGK, ty int32
	var aGL, tz, OG, tA, aGM, tB, OH, OI, hP, OJ, aGN, mk, OK, tC, aGO, aGP int32
	var tD, aGQ, tE, OL, tF, aGR, tG, OM, aGS, cU, aGT, aGU, aGV, aGW, ml, ON int32
	var aGX, aGY, OO, aGZ, aG0, aG1, aG2, aG3, OP, aG4, aG5, OQ, hQ, OR, aG6, fU int32
	var hR, mm, aG7, tH, aG8, aG9, aHa, aHb, aHc, aHd, aHe, aHf, aHg, aHh, tI, aHi int32
	var hS, aHj, aHk, aHl, aHm, OS, OT, aHn, hT, aHo, aHp, aHq, aHr, aHs, OU, OV int32
	var fV, OW, aHt, aHu, aHv, tJ, aHw, OX, aHx, aHy, aHz, aHA, aHB, aHC, aHD, aHE int32
	var ae, dZ, OY, fW, OZ, aHF, aHG, O0, tK, tL, tM, O1, aHH, aHI, aHJ, aHK int32
	var aHL, aHM, O2, aHN, aHO, cd, O3, aHP, aHQ, aHR, aHS, aHT, tN, O4, aHU, aHV int32
	var aHW, tO, aHX, aHY, aHZ, aH0, aH1, aH2, mn, aH3, aH4, aH5, cV, O5, O6, aH6 int32
	var tP, aH7, O7, tQ, tR, aH8, tS, O8, O9, aH9, Pa, Pb, aIa, aIb, d0, hU int32
	var aIc, aId, Pc, aIe, aIf, aIg, Pd, aIh, aIi, aIj, aIk, aIl, aIm, aIn, Pe, bG int32
	var Pf, aIo, Pg, mo, Ph, aIp, tT, Pi, aIq, Pj, Pk, Pl, aIr, tU, Pm, aIs int32
	var Pn, Po, aIt, aIu, aIv, aIw, aIx, aIy, aIz, aIA, aIB, d1, aIC, aID, aIE, cW int32
	var Pp, Pq, aIF, tV, aIG, Pr, tW, tX, aIH, tY, Ps, Pt, aII, Pu, Pv, Pw int32
	var Px, d2, hV, aIJ, aIK, Py, aIL, aIM, aIN, Pz, aIO, aIP, aIQ, aIR, aIS, aIT int32
	var aIU, aIV, aIW, af, d3, PA, fX, PB, aIX, aIY, PC, tZ, t0, t1, PD, aIZ int32
	var aI0, aI1, aI2, aI3, aI4, PE, aI5, aI6, ce, PF, aI7, aI8, aI9, aJa, aJb, t2 int32
	var PG, aJc, aJd, aJe, t3, aJf, aJg, aJh, aJi, aJj, aJk, aJl, d4, aJm, aJn, aJo int32
	var cX, PH, PI, aJp, t4, aJq, PJ, t5, t6, aJr, t7, PK, PL, aJs, t8, t9 int32
	var PM, PN, at, aJt, aJu, aJv, aJw, aJx, ua, aJy, ub, PO, uc, aJz, ud, PP int32
	var d5, hW, aJA, aJB, PQ, aJC, aJD, aJE, PR, aJF, aJG, aJH, aJI, aJJ, aJK, aJL int32
	var aJM, aJN, aF, d6, ue, PS, uf, fY, PT, aJO, aJP, PU, ug, uh, ui, PV int32
	var aJQ, aJR, aJS, aJT, aJU, aJV, aJW, hX, aJX, PW, uj, uk, aJY, aJZ, aJ0, PX int32
	var PY, PZ, aJ1, P0, P1, P2, hY, mp, aJ2, ul, aJ3, aJ4, aJ5, aJ6, aJ7, aJ8 int32
	var aJ9, aKa, aKb, aG, mq, d7, P3, um, fZ, P4, aKc, aKd, P5, un, uo, up int32
	var P6, aKe, aKf, aKg, aKh, aKi, aKj, aKk, uq, P7, aKl, aH, P8, mr, f0, aKm int32
	var cY, aKn, P9, f1, Qa, aKo, aKp, aKq, ur, aKr, Qb, aKs, aKt, aKu, aKv, aKw int32
	var aKx, aKy, aKz, aI, ms, d8, Qc, us, f2, Qd, aKA, aKB, Qe, ut, uu, uv int32
	var Qf, aKC, aKD, aKE, aKF, aKG, aKH, aKI, au, aKJ, Qg, Qh, aKK, aKL, mt, aKM int32
	var mu, aKN, aKO, aKP, aKQ, uw, aKR, Qi, aKS, aKT, ux, aKU, uy, Qj, uz, aKV int32
	var uA, Qk, Ql, aKW, Qm, aKX, Qn, uB, Qo, Qp, uC, aKY, hZ, mv, aKZ, uD int32
	var aK0, aK1, aK2, aK3, aK4, aK5, aK6, aK7, aK8, Qq, aK9, Qr, uE, aLa, aLb, aLc int32
	var Qs, Qt, Qu, Qv, aLd, aLe, Qw, aLf, mw, aLg, aJ, mx, d9, Qx, uF, f3 int32
	var Qy, aLh, aLi, Qz, uG, uH, uI, QA, aLj, aLk, aLl, aLm, aLn, aLo, aLp, bn int32
	var aLq, my, aLr, cZ, aLs, QB, uJ, av, QC, aLt, aLu, mz, aLv, mA, aLw, aLx int32
	var aLy, aLz, uK, aLA, aLB, aLC, uL, aLD, uM, QD, uN, aLE, uO, QE, aLF, QF int32
	var aLG, uP, QG, uQ, QH, uR, aLH, h0, mB, aLI, uS, aLJ, aLK, aLL, aLM, aLN int32
	var aLO, aLP, aLQ, aLR, QI, aLS, QJ, aLT, QK, QL, aLU, QM, aLV, aK, mC, ea int32
	var QN, uT, f4, QO, aLW, aLX, QP, uU, uV, uW, QQ, aLY, aLZ, aL0, aL1, aL2 int32
	var aL3, aL4, QR, aL5, QS, aL6, uX, aL7, aL8, QT, QU, aL9, aMa, uY, aMb, aMc int32
	var aMd, aMe, O, QV, aMf, f5, aMg, aMh, QW, aMi, aMj, aMk, aMl, c0, QX, aMm int32
	var aMn, QY, aMo, aMp, aMq, aMr, aMs, aMt, aMu, aMv, h1, QZ, Q0, Q1, Q2, Q3 int32
	var f6, aMw, aMx, Q4, aMy, aMz, aMA, aMB, c1, Q5, aMC, aMD, Q6, aME, aMF, aMG int32
	var aMH, aMI, aMJ, aMK, aML, aMM, h2, Q7, Q8, Q9, uZ, aMN, Ra, aMO, Rb, aMP int32
	var aMQ, Rc, aMR, aMS, Rd, aMT, V, Re, aMU, f7, aMV, aMW, Rf, aMX, aMY, aMZ int32
	var aM0, c2, Rg, aM1, aM2, Rh, aM3, aM4, aM5, aM6, aM7, aM8, aM9, aNa, h3, Ri int32
	var Rj, Rk, Rl, Rm, f8, aNb, aNc, Rn, aNd, aNe, aNf, aNg, c3, Ro, mD, aNh int32
	var aNi, Rp, aNj, aNk, aNl, aNm, aNn, aNo, aNp, aNq, aNr, h4, Rq, Rr, Rs, u0 int32
	var aNs, Rt, aNt, h5, Ru, aNu, aNv, Rv, bH, aNw, F, Rw, aNx, f9, aNy, aNz int32
	var Rx, aNA, aNB, aNC, aND, c4, Ry, aNE, aNF, Rz, aNG, aNH, aNI, aNJ, aNK, aNL int32
	var aNM, aNN, h6, RA, RB, RC, RD, RE, ga, aNO, aNP, RF, aNQ, aNR, aNS, aNT int32
	var c5, RG, aNU, aNV, RH, aNW, aNX, aNY, aNZ, aN0, aN1, aN2, aN3, aN4, h7, RI int32
	var RJ, RK, u1, aN5, RL, aN6, RM, bI, aN7, aN8, u2, RN, RO, RP, aN9, aOa int32
	var aOb, RQ, aOc, RR, aOd, aOe, u3, aOf, aOg, aOh, aOi, RS, RT, gb, RU, RV int32
	var RW, RX, RY, aOj, RZ, u4, aOk, R0, aOl, aOm, aOn, R1, R2, R3, aOo, R4 int32
	var R5, R6, R7, aOp, R8, R9, aOq, Sa, Sb, mE, mF, Sc, aOr, aOs, mG, mH int32
	var aOt, u5, Sd, gc, gd, aOu, Se, u6, u7, aOv, aOw, h8, Sf, u8, aOx, aOy int32
	var Sg, Sh, mI, Si, Sj, aOz, Sk, aOA, Sl, Sm, Sn, aOB, aOC, So, aOD, aOE int32
	var aOF, aOG, Sp, Sq, h9, mJ, Sr, aOH, aOI, aOJ, Ss, St, Su, Sv, Sw, Sx int32
	var Sy, u9, Sz, aOK, ia, va, mK, mL, aOL, ib, SA, ge, c6, aOM, SB, vb int32
	var vc, aON, aOO, ic, SC, vd, aOP, aOQ, SD, SE, ve, SF, vf, vg, mM, SG int32
	var mN, SH, SI, SJ, SK, vh, SL, SM, mO, aOR, aOS, aOT, mP, aOU, SN, SO int32
	var aOV, aOW, SP, aOX, aOY, SQ, aOZ, SR, vi, aO0, aO1, aO2, aO3, aO4, aO5, SS int32
	var aO6, aO7, aO8, mQ, aO9, aPa, vj, ST, aPb, aPc, aPd, aPe, aPf, vk, aPg, aPh int32
	var SU, aPi, aPj, aPk, vl, aPl, aPm, SV, aPn, aPo, aPp, vm, aPq, aPr, SW, aPs int32
	var aPt, aPu, vn, aPv, aPw, SX, aPx, SY, aPy, aPz, aPA, aPB, SZ, aPC, S0, aPD int32
	var aPE, aPF, S1, S2, S3, aPG, aPH, aPI, aPJ, aPK, aPL, aPM, aPN, aPO, aPP, aPQ int32
	var aPR, aPS, aPT, aPU, aPV, S4, aPW, S5, aPX, S6, S7, aPY, S8, aPZ, S9, Ta int32
	var Tb, Tc, mR, aP0, mS, vo, aP1, vp, Td, id, Te, Tf, aP2, Tg, Th, Ti int32
	var aP3, Tj, Tk, aP4, aP5, Tl, Tm, Tn, eb, aP6, aP7, gf, aP8, ie, aP9, aQa int32
	var aQb, aQc, mT, aQd, To, Tp, Tq, aQe, Tr, Ts, Tt, Tu, mU, aQf, mV, vq int32
	var aQg, vr, Tv, ig, Tw, Tx, aQh, Ty, Tz, TA, aQi, TB, TC, aQj, aQk, TD int32
	var ec, aQl, aQm, ed, aQn, cf, TE, mW, aQo, TF, TG, aQp, TH, TI, aQq, ee int32
	var mX, TJ, TK, aQr, aQs, vs, aQt, vt, aQu, aQv, aQw, ef, c7, vu, TL, vv int32
	var aQx, aQy, aQz, vw, aQA, vx, TM, ih, TN, aQB, TO, TP, aQC, aQD, aQE, ii int32
	var aQF, vy, ij, aQG, vz, TQ, aQH, TR, TS, aQI, aQJ, aQK, c8, aQL, mY, aQM int32
	var aQN, TT, TU, vA, aQO, aQP, aQQ, gg, aQR, ik, aQS, aQT, TV, TW, aQU, mZ int32
	var eg, TX, TY, aQV, aQW, vB, aQX, vC, aQY, aQZ, m0, TZ, aQ0, aQ1, T1, T2 int32
	var aQ2, eh, m1, T3, T4, aQ3, aQ4, vD, aQ5, vE, aQ6, aQ7, vF, m2, il, aQ8 int32
	var T5, T6, aQ9, ei, m3, T7, T8, aRa, aRb, vG, aRc, vH, aRd, aRe, vI, ej int32
	var T9, aRf, aRg, aRh, Ua, aRi, aRj, aRk, aRl, aRm, aRn, aRo, aRp, aRq, aRr, Ub int32
	var aRs, aRt, aRu, aRv, aRw, Uc, aRx, aRy, Ud, Ue, Uf, aRz, aRA, aRB, aRC, aRD int32
	var Ug, aRE, Uh, aRF, aRG, Ui, aRH, Uj, aRI, aRJ, Uk, aRK, Ul, aRL, aRM, Um int32
	var aRN, Un, aRO, aRP, Uo, aRQ, Up, im, aRR, aRS, Uq, aRT, Ur, aRU, aRV, Us int32
	var aRW, aRX, aRY, Ut, aRZ, aR0, aR1, Uu, aR2, aR3, aR4, aR5, aR6, aR7, aR8, aR9 int32
	var aSa, Uv, aSb, aSc, aSd, Uw, aSe, aSf, aSg, Ux, aSh, aSi, aSj, aSk, aSl, aSm int32
	var aSn, aSo, Uy, aSp, aSq, aSr, aSs, aSt, Uz, aSu, aSv, aSw, aSx, aSy, UA, aSz int32
	var aSA, aSB, vJ, aSC, aSD, aSE, aSF, aSG, aSH, aSI, UB, aSJ, aSK, aSL, aSM, aSN int32
	var aSO, aSP, aSQ, aSR, aSS, UC, aST, aSU, aSV, aSW, aSX, aSY, aSZ, aS0, m4, vK int32
	var aS1, vL, UD, in, UE, aS2, UF, UG, UH, UI, UJ, aS3, vM, vN, UK, UL int32
	var aS4, aS5, UM, aS6, aS7, aS8, vO, aS9, aTa, aL, vP, aTb, vQ, UN, io, UO int32
	var aTc, UP, UQ, vR, UR, US, gh, c9, da, ip, aTd, aTe, aTf, aTg, aTh, aTi int32
	var aTj, aTk, aTl, aTm, aTn, aTo, aTp, UT, vS, aTq, UU, cg, vT, aTr, UV, bR int32
	var iq, UW, UX, gi, m5, aTs, UY, aTt, UZ, aTu, aTv, U0, aTw, U1, vU, vV int32
	var vW, U2, U3, U4, U5, aTx, vX, aTy, U6, aTz, aTA, U7, vY, vZ, v0, U8 int32
	var U9, Va, Vb, m6, ir, Vc, aTB, v1, m7, m8, aTC, Vd, Ve, aTD, Vf, Vg int32
	var aTE, Vh, v2, m9, na, aTF, Vi, Vj, aTG, Vk, Vl, aTH, Vm, v3, nb, nc int32
	var aTI, Vn, Vo, aTJ, Vp, Vq, aTK, Vr, v4, nd, ne, aTL, Vs, Vt, aTM, Vu int32
	var Vv, aTN, Vw, v5, Vx, v6, aTO, Vy, ch, v7, aTP, Vz, bS, is, VA, VB int32
	var gj, nf, aTQ, VC, aTR, VD, aTS, aTT, VE, aTU, VF, v8, v9, wa, VG, VH int32
	var VI, VJ, aTV, wb, aTW, VK, aTX, aTY, VL, wc, wd, we, VM, VN, VO, VP int32
	var ng, it, wf, VQ, aTZ, aT0, aT1, VR, aT2, aT3, gk, aT4, aT5, VS, aT6, VT int32
	var aT7, gl, aT8, VU, aT9, aUa, VV, aUb, aUc, aUd, aUe, aUf, aUg, aUh, aUi, aUj int32
	var aUk, aUl, aUm, ci, aUn, aUo, VW, VX, aUp, VY, aUq, VZ, aUr, aUs, V0, V1 int32
	var aUt, V2, aUu, V3, aUv, V4, aUw, aUx, V5, wg, aUy, aUz, wh, V6, aUA, aUB int32
	var V7, aUC, aUD, aUE, aUF, aUG, V8, aUH, aUI, V9, aUJ, aUK, Wa, aUL, aUM, Wb int32
	var aUN, aUO, aUP, Wc, aUQ, aUR, aUS, nh, aUT, aUU, Wd, aUV, We, Wf, db, dc int32
	var aUW, Wg, Wh, ni, gm, Wi, Wj, Wk, nj, ek, nk, Wl, Wm, Wn, nl, wi int32
	var nm, aUX, Wo, aUY, Wp, aUZ, Wq, aU0, Wr, aU1, aU2, Ws, aU3, Wt, aU4, Wu int32
	var aU5, Wv, aU6, aU7, Ww, aU8, Wx, aU9, aVa, Wy, aVb, aVc, Wz, aVd, aVe, WA int32
	var aVf, aVg, WB, aVh, aVi, WC, aVj, aVk, WD, aVl, aVm, WE, aVn, WF, WG, aVo int32
	var WH, aVp, WI, WJ, WK, WL, aVq, aVr, aVs, wj, wk, WM, aVt, iu, wl, WN int32
	var nn, WO, WP, wm, WQ, WR, aVu, aVv, aVw, wn, wo, WS, WT, wp, WU, WV int32
	var aVx, WW, aVy, WX, aVz, aVA, aVB, WY, aVC, aVD, iv, wq, aVE, wr, WZ, W0 int32
	var iw, W1, aVF, W2, W3, W4, W5, ws, no, aVG, aVH, aVI, aVJ, aVK, aVL, aVM int32
	var W6, aVN, aVO, W7, W8, aVP, W9, Xa, Xb, aVQ, Xc, aVR, Xd, Xe, Xf, Xg int32
	var aVS, aVT, aVU, aVV, aVW, wt, Xh, aVX, aVY, aVZ, aV0, aV1, Xi, wu, aV2, aV3 int32
	var ix, Xj, wv, aV4, np, aV5, nq, aV6, Xk, Xl, aV7, ww, Xm, aV8, iy, nr int32
	var aV9, wx, aWa, aWb, aWc, aWd, aWe, aWf, aWg, aWh, aWi, Xn, aWj, Xo, aWk, Xp int32
	var aWl, aWm, aWn, bJ, Xq, wy, aWo, Xr, aWp, Xs, wz, ns, Xt, Xu, cj, Xv int32
	var iz, nt, aWq, wA, aWr, aWs, aWt, aWu, aWv, aWw, aWx, aWy, aWz, aWA, aWB, aWC int32
	var Xw, aWD, wB, Xx, Xy, wC, aWE, Xz, XA, aWF, wD, XB, aWG, iA, nu, aWH int32
	var wE, aWI, aWJ, aWK, aWL, aWM, aWN, aWO, aWP, aWQ, XC, aWR, XD, aWS, XE, aWT int32
	var aWU, aWV, XF, aWW, aWX, aWY, XG, iB, aWZ, iC, aa, wF, aW0, wG, XH, iD int32
	var XI, aW1, XJ, XK, XL, gn, gp, aM, aW2, gq, wH, XM, XN, aW3, XO, aW4 int32
	var aW5, wI, aW6, aW7, XP, aW8, aW9, aXa, aXb, aXc, aXd, iE, aXe, aXf, aXg, nv int32
	var nw, aXh, dd, aXi, aXj, nx, iF, aXk, aXl, wJ, aXm, aXn, XQ, aXo, XR, ny int32
	var nz, aXp, XS, XT, aXq, aXr, aXs, aXt, aXu, aXv, aXw, iG, aXx, de, aXy, aXz int32
	var XU, wK, wL, aXA, aXB, XV, aXC, XW, aXD, aXE, XX, wM, aXF, aXG, XY, wN int32
	var wO, wP, aXH, aXI, aXJ, XZ, X0, X1, X2, wQ, aXK, X3, aXL, X4, gr, X5 int32
	var X6, X7, X8, wR, ck, X9, Ya, Yb, Yc, nA, iH, nB, Yd, Ye, iI, aXM int32
	var Yf, Yg, aXN, aXO, nC, aXP, nD, aXQ, aXR, aXS, aXT, wS, aXU, Yh, aXV, aXW int32
	var aXX, aXY, aXZ, aX0, aX1, aX2, aX3, Yi, nE, aX4, aX5, aX6, aX7, aX8, wT, aX9 int32
	var Yj, aYa, aYb, aYc, aYd, aYe, wU, aYf, aYg, aYh, aYi, aYj, aYk, aYl, aYm, Yk int32
	var aYn, aYo, Yl, Ym, aYp, aYq, iJ, wV, aYr, wW, Yn, iK, Yo, aYs, Yp, Yq int32
	var Yr, wX, Ys, aYt, aYu, aYv, aYw, aYx, aYy, Yt, aYz, aYA, Yu, Yv, Yw, aYB int32
	var Yx, aYC, Yy, Yz, aYD, YA, YB, YC, aYE, YD, aYF, aYG, YE, YF, YG, aYH int32
	var aYI, YH, aYJ, YI, nF, aYK, YJ, YK, aW, YL, aYL, wY, YM, nG, YN, YO int32
	var aYM, YP, aYN, aYO, nH, aYP, iL, aYQ, aYR, aYS, YQ, aYT, aYU, YR, wZ, aYV int32
	var YS, aYW, iM, aYX, aYY, aYZ, aY0, aY1, aY2, aY3, YT, aY4, YU, iN, w0, aY5 int32
	var w1, YV, iO, YW, aY6, YX, YY, aY7, YZ, aY8, aY9, aZa, aZb, aZc, aZd, Y0 int32
	var aZe, Y1, aZf, aZg, Y2, aZh, Y3, bo, Y4, aZi, w2, w3, nI, Y5, Y6, aZj int32
	var Y7, aZk, aZl, gs, aZm, aZn, el, aZo, aZp, aZq, nJ, Y8, aZr, nK, w4, aZs int32
	var Y9, aZt, aZu, aZv, aZw, aZx, aZy, aZz, aZA, aZB, aZC, aZD, iP, w5, aZE, w6 int32
	var Za, iQ, Zb, aZF, Zc, Zd, Ze, w7, Zf, aZG, aZH, aZI, aZJ, aZK, aZL, aZM int32
	var aZN, aZO, w8, Zg, aZP, Zh, aZQ, r, Zi, aZR, w9, Zj, Zk, nL, Zl, aZS int32
	var Zm, aZT, Zn, Zo, Zp, Zq, u, N, C, aZU, t, Zr, aZV, aZW, aZX, xa int32
	var Zs, Zt, Zu, aZY, Zv, aZZ, Zw, aZ0, nM, Zx, Zy, aZ1, Zz, xb, xc, aZ2 int32
	var aX, aZ3, aZ4, ZA, aZ5, aZ6, aZ7, xd, ZB, ZC, nN, aZ8, ZD, aZ9, a0a, nO int32
	var ZE, a0b, a0c, a0d, a0e, a0f, a0g, a0h, nP, ZF, a0i, ZG, a0j, ZH, a0k, nQ int32
	var ZI, ZJ, a0l, ZK, xe, xf, a0m, aY, a0n, a0o, ZL, a0p, a0q, a0r, xg, ZM int32
	var ZN, nR, a0s, ZO, a0t, a0u, nS, ZP, a0v, a0w, a0x, a0y, a0z, a0A, a0B, nT int32
	var ZQ, a0C, ZR, a0D, ZS, a0E, nU, ZT, ZU, a0F, ZV, xh, xi, a0G, aZ, a0H int32
	var a0I, ZW, a0J, a0K, a0L, xj, ZX, ZY, nV, a0M, ZZ, a0N, a0O, nW, Z0, a0P int32
	var a0Q, a0R, a0S, a0T, a0U, a0V, nX, Z1, a0W, Z2, a0X, Z3, a0Y, nY, Z4, Z5 int32
	var a0Z, Z6, xk, xl, a00, a0, a01, a02, Z7, a03, a04, a05, xm, Z8, Z9, nZ int32
	var a06, aaa, a07, a08, n0, aab, a09, a1a, a1b, a1c, a1d, a1e, a1f, n1, aac, a1g int32
	var aad, a1h, aae, a1i, n2, aaf, aag, a1j, aah, xn, xo, a1k, a1, a1l, a1m, aai int32
	var a1n, a1o, a1p, xp, aaj, aak, n3, a1q, aal, a1r, a1s, n4, aam, a1t, a1u, a1v int32
	var a1w, a1x, a1y, a1z, n5, aan, a1A, aao, a1B, aap, a1C, n6, aaq, aar, a1D, aas int32
	var xq, xr, a1E, a2, a1F, a1G, aat, a1H, a1I, a1J, xs, aau, aav, n7, a1K, aaw int32
	var a1L, a1M, n8, aax, a1N, a1O, a1P, a1Q, a1R, a1S, a1T, n9, aay, a1U, aaz, a1V int32
	var aaA, a1W, oa, aaB, aaC, a1X, aaD, xt, xu, a1Y, a3, a1Z, a10, aaE, a11, a12 int32
	var a13, xv, aaF, aaG, ob, a14, aaH, a15, a16, oc, aaI, a17, a18, a19, a2a, a2b int32
	var a2c, a2d, od, aaJ, a2e, aaK, a2f, aaL, a2g, oe, aaM, aaN, a2h, aaO, xw, xx int32
	var a2i, a4, a2j, a2k, aaP, a2l, a2m, a2n, xy, aaQ, aaR, of, a2o, aaS, a2p, a2q int32
	var og, aaT, a2r, a2s, a2t, a2u, a2v, a2w, a2x, oh, aaU, a2y, aaV, a2z, aaW, a2A int32
	var oi, aaX, aaY, a2B, aaZ, xz, xA, a2C, a5, a2D, a2E, aa0, a2F, a2G, a2H, xB int32
	var aa1, aa2, oj, a2I, aa3, a2J, a2K, ok, aa4, a2L, a2M, a2N, a2O, a2P, a2Q, a2R int32
	var ol, aa5, a2S, aa6, a2T, aa7, a2U, om, aa8, aa9, a2V, aba, xC, xD, a2W, a6 int32
	var a2X, a2Y, abb, a2Z, a20, a21, xE, abc, abd, on, a22, abe, a23, a24, oo, abf int32
	var a25, a26, a27, a28, a29, a3a, a3b, op, abg, a3c, abh, a3d, abi, a3e, oq, abj int32
	var abk, a3f, abl, xF, xG, a3g, a7, a3h, a3i, abm, a3j, a3k, a3l, xH, abn, abo int32
	var or, a3m, abp, a3n, a3o, os, abq, a3p, a3q, a3r, a3s, a3t, a3u, a3v, ot, abr int32
	var a3w, abs, a3x, abt, a3y, ou, abu, abv, a3z, abw, xI, xJ, a3A, a8, a3B, a3C int32
	var abx, a3D, a3E, a3F, xK, aby, abz, ov, a3G, abA, a3H, a3I, ow, abB, a3J, a3K int32
	var a3L, a3M, a3N, a3O, a3P, ox, abC, a3Q, x, xL, a3R, a3S, a3T, a3U, a3V, a3W int32
	var a3X, aN, xM, a3Y, xN, abD, iR, abE, a3Z, abF, abG, abH, abI, a9, xO, a30 int32
	var a31, a32, xP, abJ, abK, abL, a33, a34, a35, a36, a37, a38, a39, a4a, a4b, a4c int32
	var a4d, a4e, a4f, bb, abM, a4g, a4h, abN, a4i, a4j, a4k, a4l, a4m, oy, xQ, a4n int32
	var xR, abO, iS, abP, a4o, abQ, abR, abS, abT, a4p, a4q, a4r, a4s, a4t, a4u, a4v int32
	var abU, abV, bc, abW, a4w, xS, abX, oz, abY, a4x, abZ, a4y, iT, xT, oA, xU int32
	var a4z, a4A, a4B, oB, a4C, a4D, a4E, a4F, a4G, xV, a4H, a4I, xW, a4J, ab0, a4K int32
	var ab1, a4L, a4M, a4N, a4O, a4P, a4Q, a4R, ab2, ab3, a4S, xX, bd, ab4, a4T, xY int32
	var ab5, oC, ab6, a4U, ab7, a4V, iU, xZ, x0, x1, a4W, a4X, a4Y, oD, a4Z, a40 int32
	var a41, a42, a43, ab8, a44, a45, x2, a46, ab9, a47, x3, a48, a49, a5a, aca, a5b int32
	var acb, a5c, a5d, a5e, acc, a5f, a5g, x4, a5h, a5i, a5j, a5k, a5l, a5m, df, x5 int32
	var a5n, x6, acd, iV, ace, a5o, acf, acg, ach, x7, a5p, a5q, a5r, iW, a5s, x8 int32
	var iX, a5t, x9, aci, a5u, acj, ack, a5v, a5w, a5x, dg, a5y, oE, a5z, a5A, acl int32
	var a5B, a5C, dh, a5D, a5E, a5F, a5G, bp, ya, a5H, yb, acm, iY, acn, a5I, aco int32
	var acp, acq, a5J, a5K, a5L, iZ, a5M, yc, i0, a5N, yd, acr, a5O, acs, act, a5P int32
	var a5Q, a5R, di, a5S, i1, a5T, ye, i2, a5U, yf, acu, a5V, acv, acw, a5W, a5X int32
	var a5Y, dj, a5Z, gt, a50, a51, acx, a52, a53, acy, acz, a54, gu, yg, a55, yh int32
	var acA, i3, acB, acC, a56, acD, acE, oF, oG, yi, a57, acF, a58, oH, acG, a59 int32
	var acH, acI, a6a, a6b, acJ, yj, a6c, a6d, a6e, a6f, a6g, acK, yk, a6h, gv, yl int32
	var a6i, ym, acL, i4, acM, a6j, acN, acO, oI, oJ, oK, a6k, acP, a6l, oL, acQ int32
	var a6m, acR, acS, a6n, acT, a6o, a6p, a6q, a6r, acU, oM, a6s, gw, yn, a6t, yo int32
	var acV, i5, acW, a6u, acX, acY, oN, oO, i6, acZ, yp, i7, a6v, ac0, a6w, oP int32
	var oQ, a6x, ac1, i8, a6y, ac2, be, a6z, ac3, bq, ac4, ac5, oR, ac6, a6A, i9 int32
	var a6B, oS, ac7, a6C, a6D, ac8, ac9, a6E, yq, oT, a6F, oU, yr, a6G, a6H, ada int32
	var adb, adc, add, a6I, ys, oV, a6J, oW, yt, a6K, a6L, ade, adf, adg, a6M, ja int32
	var a6N, oX, adh, a6O, a6P, adi, adj, oY, oZ, adk, a6Q, a6R, a6S, a6T, adl, yu int32
	var a6U, gx, yv, a6V, yw, adm, jb, adn, a6W, ado, adp, o0, o1, a6X, o2, a6Y int32
	var a6Z, adq, a60, o3, o4, a61, adr, cl, a62, ads, yx, o5, adt, adu, gy, adv int32
	var a63, adw, a64, a65, adx, yy, yz, yA, ady, adz, adA, adB, a66, yB, adC, adD int32
	var a67, yC, yD, yE, adE, adF, adG, adH, jc, o6, adI, a68, a69, a7a, a7b, adJ int32
	var yF, a7c, gz, yG, a7d, yH, adK, jd, adL, a7e, adM, adN, o7, o8, a7f, o9 int32
	var a7g, a7h, adO, a7i, pa, je, a7j, adP, bT, a7k, a7l, adQ, a7m, adR, yI, pb int32
	var adS, adT, gA, adU, a7n, adV, a7o, a7p, adW, yJ, yK, yL, adX, adY, adZ, ad0 int32
	var a7q, yM, ad1, ad2, a7r, yN, yO, yP, ad3, ad4, ad5, ad6, jf, pc, ad7, a7s int32
	var a7t, a7u, a7v, a7w, jg, yQ, a7x, yR, ad8, jh, ad9, a7y, aea, aeb, aec, a7z int32
	var a7A, a7B, a7C, a7D, a7E, a7F, ji, yS, a7G, yT, aed, jj, aee, a7H, aef, aeg int32
	var aeh, a7I, a7J, a7K, a7L, a7M, a7N, pd, aei, gB, yU, a7O, yV, aej, jk, aek int32
	var ael, a7P, aem, aen, yW, jl, aeo, yX, a7Q, jm, yY, a7R, jn, br, aep, jo int32
	var yZ, a7S, aeq, cm, jp, y0, a7T, aer, pe, y1, jq, a7U, aes, a7V, a7W, aet int32
	var cn, pf, y2, jr, a7X, aeu, a7Y, a7Z, aev, y3, em, dk, a70, y4, a71, a72 int32
	var a73, a74, a75, a76, pg, aew, gC, y5, a77, y6, aex, js, aey, aez, a78, aeA int32
	var aeB, y7, jt, aeC, y8, a79, ju, y9, a8a, jv, bs, aeD, jw, za, a8b, aeE int32
	var co, jx, zb, a8c, aeF, ph, zc, jy, a8d, aeG, a8e, a8f, aeH, cp, pi, zd int32
	var jz, a8g, aeI, a8h, a8i, aeJ, ze, en, dl, a8j, zf, a8k, a8l, a8m, a8n, a8o int32
	var a8p, pj, gD, zg, a8q, zh, aeK, jA, aeL, aeM, a8r, aeN, aeO, zi, gE, aeP int32
	var zj, a8s, jB, zk, a8t, jC, bt, aeQ, jD, zl, a8u, aeR, cq, jE, zm, a8v int32
	var aeS, pk, zn, jF, a8w, aeT, a8x, a8y, aeU, cr, pl, zo, jG, a8z, aeV, a8A int32
	var a8B, aeW, zp, eo, dm, a8C, zq, a8D, a8E, a8F, a8G, a8H, a8I, zr, a8J, a8K int32
	var a8L, a8M, jH, zs, a8N, zt, aeX, jI, aeY, a8O, aeZ, ae0, ae1, zu, ae2, a8P int32
	var a8Q, a8R, a8S, a8T, a8U, zv, a8V, a8W, pm, ae3, a8X, zw, ae4, pn, ae5, a8Y int32
	var ae6, a8Z, ae7, ae8, ae9, afa, afb, afc, zx, po, a80, a81, a82, a83, afd, a84 int32
	var jJ, zy, a85, zz, afe, jK, aff, a86, afg, afh, afi, afj, zA, zB, afk, afl int32
	var a87, a88, afm, a89, a9a, a9b, afn, a9c, zC, a9d, aw, afo, a9e, zD, a9f, zE int32
	var afp, zF, a9g, zG, afq, afr, afs, aft, a9h, pp, a9i, afu, afv, zH, a9j, a9k int32
	var a9l, afw, pq, zI, a9m, zJ, afx, jL, afy, a9n, afz, afA, afB, afC, afD, a9o int32
	var a9p, afE, a9q, ax, zK, a9r, zL, afF, jM, afG, a9s, afH, afI, a9t, ag, afJ int32
	var a9u, a9v, afK, a9w, afL, a9x, a9y, a9z, a9A, afM, afN, a9B, a9C, afO, afP, a9D int32
	var a9E, a9F, a9G, pr, zM, zN, a9H, a9I, a9J, a9K, a9L, a9M, afQ, a9N, a9O, afR int32
	var a9P, a9Q, a9R, afS, a9S, a9T, ps, a9U, afT, a9V, a9W, a9X, jN, afU, a9Y, pt int32
	var a9Z, a90, a91, afV, a92, a93, a94, afW, afX, a95, jO, a96, a97, zO, a98, afY int32
	var a99, baa, bab, afZ, bac, bad, bae, baf, zP, af0, bag, af1, af2, bah, bai, baj int32
	var bak, bU, zQ, bal, zR, pu, jP, zS, af3, bam, af4, af5, ban, bu, bao, af6 int32
	var jQ, bap, af7, jR, baq, gF, bar, bas, bat, bau, af8, bav, baw, bax, bay, baz int32
	var zT, baA, baB, af9, baC, bv, baD, baE, baF, baG, baH, baI, baJ, baK, baL, P int32
	var aga, baM, gG, baN, baO, agb, baP, baQ, baR, baS, dn, agc, baT, baU, agd, baV int32
	var baW, baX, baY, baZ, ba0, ba1, ba2, jS, age, agf, agg, agh, agi, gH, ba3, ba4 int32
	var agj, ba5, ba6, ba7, ba8, do, agk, pv, ba9, bba, agl, bbb, bbc, bbd, bbe, bbf int32
	var bbg, bbh, bbi, bbj, jT, agm, agn, ago, zU, bbk, agp, bbl, jU, bbm, bbn, zV int32
	var agq, agr, ags, zW, bbo, agt, bbp, bbq, Q, agu, bbr, gI, bbs, bbt, agv, bbu int32
	var bbv, bbw, bbx, dp, agw, bby, bbz, agx, bbA, bbB, bbC, bbD, bbE, bbF, bbG, bbH int32
	var jV, agy, agz, agA, agB, agC, gJ, bbI, bbJ, agD, bbK, bbL, bbM, bbN, dq, agE int32
	var pw, bbO, bbP, agF, bbQ, bbR, bbS, bbT, bbU, bbV, bbW, bbX, bbY, jW, agG, agH int32
	var agI, zX, bbZ, agJ, bb0, jX, bb1, bb2, zY, agK, agL, agM, zZ, bb3, bb4, bb5 int32
	var bb6, bb7, bb8, agN, agO, bb9, bca, bV, agP, bcb, z0, agQ, agR, px, agS, agT int32
	var bcc, agU, bcd, agV, agW, agX, jY, py, agY, bce, ay, dr, ds, agZ, bcf, bcg int32
	var pz, z1, bch, bci, pA, bcj, bck, bcl, z2, bcm, bcn, bco, bcp, dt, bcq, ag0 int32
	var bcr, bcs, bct, bcu, ag1, ag2, bcv, bcw, ag3, bcx, bcy, jZ, bcz, bcA, pB, ag4 int32
	var bcB, bcC, bcD, bcE, du, bcF, bcG, bcH, bcI, ag5, s, z3, bcJ, z4, ag6, j0 int32
	var ag7, bcK, ag8, ag9, bK, bcL, aha, cs, z5, z6, ahb, z7, bcM, j1, gK, bcN int32
	var ep, pC, bcO, ahc, z8, bcP, ahd, ahe, bcQ, z9, bcR, Aa, ahf, Ab, bcS, Ac int32
	var ahg, bcT, ahh, Ad, bcU, ahi, ahj, ahk, pD, pE, bcV, bcW, bcX, bcY, bcZ, bc0 int32
	var bc1, bc2, ahl, bc3, ahm, ahn, bc4, Ae, bc5, Af, aho, Ag, bc6, Ah, ahp, ahq int32
	var j2, ahr, Ai, gL, Aj, pF, bc7, ahs, aht, ahu, bc8, bW, ahv, E, ct, W int32
	var bc9, ahw, bda, ahx, bf, bdb, bdc, ahy, ahz, Ak, bdd, j3, ahA, ahB, ahC, Al int32
	var ahD, bde, bdf, ahE, ahF, bdg, Am, ahG, pG, ahH, ahI, An, Ao, ahJ, ahK, bdh int32
	var ahL, ahM, ahN, ahO, ahP, Ap, ahQ, Aq, Ar, ahR, ahS, ahT, ahU, bdi, ahV, ahW int32
	var ahX, As, ahY, j4, j5, At, ahZ, bdj, bdk, ah0, bdl, bdm, Au, Av, ah1, bdn int32
	var Aw, bdo, Ax, ah2, Ay, bdp, Az, ah3, ah4, bdq, bdr, bds, bdt, bdu, bdv, bdw int32
	var bdx, AA, bdy, az, bdz, bdA, bdB, bdC, bdD, bdE, bdF, bdG, ah5, ah6, ah7, dv int32
	var dw, ah8, dx, eq, bdH, bdI, bdJ, AB, bdK, bdL, bdM, bdN, AC, ah9, aia, aib int32
	var bdO, bdP, pH, AD, bdQ, aic, bdR, bdS, bdT, bdU, bdV, bdW, pI, aid, bdX, bdY int32
	var aie, AE, bdZ, bd0, AF, aif, j6, bd1, bd2, bw, bL, bd3, aig, cu, AG, AH int32
	var aih, AI, bd4, j7, gM, bd5, er, pJ, bd6, aii, AJ, bd7, aij, aik, bd8, AK int32
	var bd9, AL, ail, AM, bea, AN, aim, beb, ain, AO, bec, aio, aip, aiq, pK, pL int32
	var bed, bee, bef, beg, beh, bei, bej, bek, air, bel, ais, ait, bem, AP, ben, AQ int32
	var aiu, AR, beo, AS, aiv, aiw, j8, aix, bep, A, pM, AT, beq, aiy, aiz, aiA int32
	var ber, bX, gN, pN, aiB, aiC, cv, X, bes, aiD, bet, aiE, bx, beu, bev, aiF int32
	var aiG, AU, bew, j9, aiH, aiI, aiJ, AV, aiK, bex, bey, aiL, aiM, bez, AW, aiN int32
	var pO, aiO, aiP, AX, AY, aiQ, aiR, beA, aiS, aiT, aiU, aiV, aiW, AZ, aiX, A0 int32
	var A1, aiY, aiZ, ai0, ai1, beB, ai2, ai3, ai4, A2, ai5, ka, kb, A3, ai6, beC int32
	var beD, A4, ai7, beE, beF, beG, A5, A6, ai8, beH, A7, beI, A8, ai9, A9, beJ int32
	var Ba, aja, ajb, beK, beL, beM, beN, beO, beP, beQ, beR, Bb, beS, aA, beT, beU int32
	var beV, beW, beX, beY, beZ, be0, ajc, ajd, aje, ajf, ajg, ajh, aji, cw, cx, pP int32
	var Bc, be1, be2, be3, Bd, be4, be5, be6, Be, ajj, ajk, ajl, be7, pQ, pR, Bf int32
	var be8, ajm, be9, bfa, bfb, bfc, ajn, bfd, pS, pT, ajo, bfe, bff, ajp, Bg, bfg int32
	var bfh, Bh, ajq, kc, Bi, ajr, bfi, bfj, by, bfk, bfl, bfm, ajs, bfn, ajt, dy int32
	var Bj, bfo, Bk, aju, kd, ajv, bfp, ajw, ajx, pU, pV, bfq, bfr, bfs, bft, ajy int32
	var ajz, bfu, bfv, ajA, bfw, bfx, bfy, bfz, ajB, ajC, bfA, bfB, ajD, aS, Bl, bfC int32
	var Bm, ajE, ajF, ke, ajG, ajH, bfD, ajI, ajJ, Bn, ajK, kf, Bo, bfE, bfF, bfG int32
	var ajL, bfH, bz, gO, es, bfI, pW, pX, ajM, bfJ, bfK, bfL, ajN, Bp, ajO, bfM int32
	var bfN, bfO, bfP, bfQ, bfR, bfS, bfT, bfU, bfV, bfW, bfX, ajP, bfY, ajQ, ajR, ajS int32
	var bfZ, bf0, bf1, ajT, bf2, bf3, bf4, bf5, bf6, bf7, ajU, dz, Bq, bf8, Br, ajV int32
	var kg, ajW, bf9, ajX, ajY, pY, bga, bgb, bgc, bgd, ajZ, bge, bgf, bgg, bgh, bgi int32
	var bgj, bgk, aj0, aT, aj1, bgl, Bs, Bt, pZ, Bu, aj2, bgm, aj3, bgn, aj4, bgo int32
	var aj5, bgp, bgq, bgr, aj6, bgs, Bv, bgt, cy, Bw, bgu, bgv, bgw, bgx, bgy, aj7 int32
	var kh, aj8, bgz, bgA, aj9, aka, akb, bgB, akc, bgC, bgD, bgE, akd, ake, akf, p0 int32
	var bgF, bgG, bgH, bgI, bgJ, bgK, bgL, akg, bgM, akh, gP, Bx, bgN, By, aki, ki int32
	var akj, bgO, akk, akl, akm, Bz, bgP, bg, bgQ, gQ, akn, bgR, ako, bgS, bgT, bgU int32
	var akp, bgV, akq, BA, kj, akr, bgW, bgX, bgY, bgZ, aks, bg0, bg1, p1, BB, bg2 int32
	var BC, akt, kk, aku, bg3, akv, akw, akx, aky, bg4, bg5, bg6, akz, akA, akB, bg7 int32
	var bg8, bg9, bha, akC, akD, bhb, bhc, bhd, bhe, BD, kl, BE, bhf, BF, akE, km int32
	var akF, akG, bhg, akH, akI, akJ, BG, bhh, p2, BH, bhi, BI, p3, akK, p4, bhj int32
	var akL, akM, p5, bhk, akN, gR, bhl, bhm, bhn, akO, bho, akP, bhp, bhq, akQ, akR int32
	var bhr, akS, bhs, akT, bht, akU, akV, bhu, bhv, akW, bhw, akX, bhx, akY, BJ, et int32
	var bhy, bhz, bhA, bhB, akZ, bhC, aU, BK, bhD, kn, ak0, ko, gS, bhE, ak1, ak2 int32
	var ak3, BL, ak4, ak5, BM, BN, ak6, p6, ak7, p7, ak8, ak9, ala, alb, BO, bhF int32
	var BP, alc, bhG, bhH, R, BQ, bhI, BR, ald, kp, ale, bhJ, alf, alg, alh, ali int32
	var kq, kr, alj, ks, alk, bhK, aO, bhL, all, BS, bhM, alm, aln, alo, bhN, bhO int32
	var bhP, bhQ, bhR, bhS, p8, alp, BT, bhT, cz, bhU, BU, BV, bhV, alq, alr, als int32
	var BW, alt, bhW, bhX, alu, alv, alw, alx, bhY, bhZ, bh0, aly, bh1, bh2, bh3, bh4 int32
	var bh5, alz, bh6, eu, alA, bh7, BX, BY, p9, alB, alC, bh8, alD, bh9, bia, alE int32
	var alF, alG, alH, alI, bib, bic, bid, bie, bif, big, alJ, bih, alK, aB, alL, bii int32
	var BZ, alM, B0, qa, alN, alO, bij, alP, bik, bil, alQ, alR, qb, kt, alS, bim int32
	var aC, bin, B1, B2, bio, alT, alU, alV, bip, alW, biq, bir, alX, ku, qc, bis int32
	var B3, bit, biu, biv, biw, bix, biy, biz, biA, biB, biC, alY, alZ, B4, biD, biE int32
	var biF, al0, biG, biH, al1, biI, biJ, B5, B6, al2, al3, al4, al5, biK, al6, kv int32
	var qd, biL, B7, biM, biN, biO, biP, biQ, biR, biS, biT, biU, biV, gT, al7, biW int32
	var biX, biY, biZ, bi0, bi1, al8, bi2, al9, bh, ama, bi3, B8, B9, qe, amb, amc int32
	var bi4, amd, bi5, bi6, ame, bi7, Ca, amf, bi8, cA, bi9, Cb, Cc, bja, amg, amh int32
	var ami, bjb, amj, bjc, bjd, bje, amk, kw, qf, bjf, Cd, bjg, bjh, bji, bjj, bjk int32
	var bjl, bjm, bjn, bjo, bjp, aml, amm, qg, bjq, amn, bjr, bjs, amo, kx, qh, bjt int32
	var Ce, bju, bjv, bjw, bjx, bjy, bjz, bjA, bjB, bjC, bjD, amp, qi, amq, bjE, bjF int32
	var bjG, bjH, bjI, bjJ, bjK, bjL, bjM, bjN, aD, Cf, bjO, Cg, amr, ky, ams, bjP int32
	var amt, amu, bjQ, ah, amv, bjR, bjS, amw, bjT, amx, bjU, bjV, bjW, bjX, amy, amz int32
	var bjY, bjZ, amA, amB, bj0, bj1, bj2, bj3, qj, Ch, Ci, bj4, bj5, bj6, bj7, bj8 int32
	var bj9, amC, bka, bkb, ev, D, amD, bkc, Cj, amE, Ck, qk, amF, amG, amH, bkd int32
	var amI, bke, bkf, amJ, cB, bkg, ab, bkh, I, bki, amK, bkj, cC, Y, bkk, amL int32
	var bkl, amM, bi, bkm, bkn, amN, amO, bko, kz, amP, amQ, amR, Cl, amS, bkp, bkq int32
	var amT, amU, bkr, Cm, amV, ql, amW, amX, Cn, Co, amY, amZ, bks, am0, am1, am2 int32
	var am3, am4, Cp, am5, Cq, Cr, am6, am7, am8, am9, bkt, ana, anb, anc, Cs, and int32
	var kA, kB, Ct, ane, bku, bkv, anf, bkw, bkx, Cu, Cv, ang, bky, Cw, bkz, Cx int32
	var anh, Cy, bkA, Cz, ani, anj, bkB, bkC, bkD, bkE, bkF, bkG, bkH, bkI, CA, bkJ int32
	var aE, bkK, bkL, bkM, bkN, bkO, bkP, bkQ, bkR, ank, anl, anm, dA, dB, ann, dC int32
	var ew, bkS, bkT, bkU, dD, qm, qn, CB, CC, bkV, bkW, ano, bkX, anp, CD, CE int32
	var bkY, bkZ, anq, bk0, anr, bk1, bk2, ans, ant, qo, ai, CF, CG, bk3, bk4, anu int32
	var bk5, anv, bk6, bk7, bk8, anw, bk9, bla, blb, blc, bld, anx, ble, blf, CH, blg int32
	var CI, blh, bli, CJ, blj, blk, qp, qq, qr, CK, bll, blm, bln, blo, blp, blq int32
	var blr, qs, qt, qu, qv, bls, blt, blu, anz, blv, anA, blw, blx, anB, bly, blz int32
	var anC, blA, blB, anD, blC, blD, blE, blF, blG, blH, anE, anF, anG, CL, anH, anI int32
	var anJ, CM, anK, gU, anL, qw, blI, blJ, blK, aj, blL, blM, blN, anM, blO, CN int32
	var ac, blP, blQ, anN, blR, blS, blT, CO, aV, anO, kC, blU, blV, anP, CP, anQ int32
	var CQ, anR, anS, blW, blX, blY, blZ, bl0, bl1, anT, bl2, bl3, bl4, CR, anU, am int32
	var anV, bl5, bl6, bl7, CS, anW, anX, bl8, bl9, bma, bmb, bmc, bmd, anY, bme, bmf int32
	var cD, anZ, bmg, bmh, bmi, bmj, bmk, CT, an0, bml, bmm, bmn, CU, bmo, bmp, an int32
	var an1, kD, bmq, bmr, an2, CV, an3, CW, an4, an5, bms, bmt, bmu, bmv, bmw, bmx int32
	var an6, bmy, bmz, cE, an7, bmA, bmB, bmC, bmD, bmE, CX, an8, bmF, bmG, bmH, CY int32
	var bmI, bmJ, an9, aoa, aob, kE, qx, ex, bmK, aoc, ak, aod, gV, bmL, bmM, aoe int32
	var CZ, C0, aof, aog, bmN, bmO, bmP, bmQ, bmR, bmS, aoh, bmT, bmU, cF, aoi, bmV int32
	var bmW, bmX, bmY, bmZ, C1, aoj, bm0, bm1, bm2, C2, bm3, bm4, aok, bm5, bm6, bm7 int32
	var bm8, C3, bm9, bna, bnb, bnc, bnd, bne, bnf, bng, bnh, bni, bnj, aol, bnk, bnl int32
	var bnm, aom, aon, aoo, aop, C4, aoq, aor, C5, aos, qy, C6, kF, C7, bnn, bno int32
	var aot, bnp, bnq, aou, aov, aow, aox, qz, aoy, bnr, aoz, bns, aoA, aoB, aoC, bnt int32
	var bnu, aoD, bnv, bnw, bnx, aoE, aoF, aoG, aoH, C8, bny, aoI, bnz, bnA, aoJ, qA int32
	var ey, gW, qB, aoK, ez, bnB, gX, aoL, aoM, aoN, aoO, gY, aoP, Z, qC, bnC int32
	var eA, aoQ, gZ, dE, bnD, aoR, C9, Da, bnE, bnF, aoS, kG, aoT, Db, bnG, bnH int32
	var aoU, bnI, qD, aoV, bnJ, aoW, aoX, Dc, aoY, g0, eB, Dd, aoZ, bnK, bnL, bnM int32
	var g1, bnN, bY, ao0, bnO, bnP, ao1, bnQ, bnR, ao2, bnS, bnT, bnU, bnV, De, bnW int32
	var bnX, Df, ao3, ao4, bnY, qE, Dg, ao5, bnZ, bn0, bn1, Dh, bn2, bn3, eC, bn4 int32
	var bn5, bn6, ao6, bn7, cG, bn8, bn9, ao7, ao8, boa, ao9, bob, apa, Di, apb, apc int32
	var apd, boc, ape, Dj, apf, apg, qF, Dk, g2, aph, api, cH, apj, qG, apk, apl int32
	var apm, apn, Dl, apo, g3, app, qH, apq, apr, Dm, aps, Dn, Do, qI, apt, qJ int32
	var apu, apv, apw, apx, Dp, apy, apz, apA, Dq, apB, apC, apD, Dr, apE, bj, bod int32
	var boe, apF, bof, bog, boh, apG, boi, boj, bok, bol, bom, bon, boo, apH, bop, boq int32
	var apI, apJ, apK, apL, bor, apM, bos, apN, apO, apP, bot, bou, apQ, bov, bow, box int32
	var bM, bN, bO, bP, boy, boz, Ds, Dt, qK, Du, dF, boA, boB, boC, boD, boE int32
	var boF, apR, boG, h, i, j, apS, boH, n, boI, dG, Dv, boJ int32
	var kH, boK, p, G, boL, boM, boN, boO, apT, boP, boQ, apU, boR, boS, boT, boU int64
	var boV, boW, boX, boY, boZ, bo0, apV, apW, bo1, bo2, apX, bo3, bo4, apY, bo5, bo6 int64
	var bo7, bo8, apZ, bo9, bpa, bpb, bpc, bpd, bpe, bpf, bpg, ap0, bph, bpi, qL, bpj int64
	var bpk, bpl, qM, bpm, bpn, eD, bpo, ap1, bpp, bpq, bpr, bps, bpt, ap2, ap3, ap4 int64
	var ap5, bpu, bpv, ap6, bpw, bpx, bpy, bpz, bpA, bpB, bpC, bpD, bpE, ap7, bpF, bpG int64
	var bpH, bpI, bpJ, ap8, bpK, bpL, bpM, bpN, bpO, Dw, kI, ap9, aqa, bpP, bpQ, aqb int64
	var bpR, bpS, bpT, g4, bpU, bpV, bpW, bA, aqc, qN, aqd, bpX, bpY, aqe, bpZ, bp0 int64
	var bp1, bp2, bp3, bp4, bp5, bB, aqf, qO, aqg, qP, aqh, bp6, bp7, g5, Dx, bp8 int64
	var bp9, Dy, aqi, bqa, bqb, Dz, bqc, bqd, DA, bqe, bqf, DB, bqg, aqj, DC, bqh int64
	var bqi, DD, bqj, bqk, g6, aqk, aql, bql, bqm, aqm, DE, aqn, bqn, bqo, aqo, aqp int64
	var aqq, aqr, DF, aqs, aqt, aqu, aqv, aqw, qQ, bqp, aqx, aqy, aqz, aqA, aqB, aqC int64
	var aqD, aqE, aqF, bqq, bqr, bqs, bqt, aqG, bqu, aqH, aqI, bqv, aqJ, bqw, bqx, bqy int64
	var bqz, bqA, aqK, aqL, aqM, aqN, aqO, bqB, bqC, bqD, bqE, aqP, aqQ, bqF, aqR, DG int64
	var aqS, DH, bqG, aqT, bqH, qR, bqI, aqU, aqV, aqW, aqX, aqY, aqZ, aq0, aq1, qS int64
	var aq2, bqJ, aq3, qT, DI, DJ, aq4, bqK, aq5, bqL, aq6, bqM, aq7, bqN, aq8, bqO int64
	var bqP, DK, DL, bqQ, aq9, ara, bqR, bqS, arb, bqT, bqU, DM, bqV, bqW, DN, arc int64
	var bqX, bqY, DO, bqZ, bq0, DP, ard, bq1, bq2, DQ, bq3, bq4, DR, are, bq5, bq6 int64
	var DS, bq7, bq8, DT, arf, bq9, bra, DU, brb, brc, DV, arg, arh, ari, arj, ark int64
	var brd, bre, DW, brf, brg, DX, arl, brh, bri, arm, arn, brj, brk, aro, arp, arq int64
	var arr, DY, ars, art, aru, arv, arw, arx, ary, DZ, arz, D0, arA, arB, arC, arD int64
	var arE, arF, arG, arH, brl, brm, arI, brn, bro, arJ, brp, brq, arK, brr, arL, arM int64
	var kJ, qU, qV, arN, D1, arO, arP, D2, arQ, arR, arS, arT, D3, brs, arU, arV int64
	var brt, bru, D4, arW, arX, arY, arZ, ar0, brv, brw, ar1, brx, g7, g8, ar2, bry int64
	var brz, D5, brA, brB, D6, ar3, brC, brD, qW, dH, ar4, ar5, ar6, ar7, brE, brF int64
	var D7, D8, ar8, D9, ar9, brG, brH, Ea, asa, asb, asc, Eb, brI, brJ, Ec, asd int64
	var brK, brL, Ed, ase, Ee, brM, brN, asf, brO, brP, Ef, asg, ash, qX, asi, asj int64
	var ask, brQ, brR, Eg, brS, brT, Eh, asl, asm, asn, aso, asp, asq, asr, brU, brV int64
	var Ei, brW, brX, Ej, brY, brZ, Ek, ass, br0, br1, El, br2, br3, Em, br4, br5 int64
	var En, br6, br7, Eo, ast, br8, br9, Ep, bsa, bsb, Eq, asu, bsc, bsd, Er, asv int64
	var bse, bsf, Es, asw, bsg, bsh, Et, asx, bsi, bsj, Eu, asy, bsk, bsl, Ev, asz int64
	var bsm, bsn, Ew, asA, bso, bsp, Ex, asB, bsq, bsr, Ey, bss, bst, Ez, asC, asD int64
	var asE, asF, asG, qY, qZ, asH, asI, asJ, bsu, bsv, EA, asK, bsw, asL, bsx, bsy int64
	var EB, asM, bsz, bsA, EC, bsB, asN, bsC, asO, ED, bsD, asP, bsE, bsF, asQ, EE int64
	var asR, bsG, bsH, asS, asT, asU, asV, asW, bsI, asX, asY, asZ, as0, as1, bsJ, as2 int64
	var bsK, bsL, EF, EG, as3, EH, EI, as4, bsM, bsN, bsO, bsP, bsQ, cI, eE, EJ int64
	var g9, as5, EK, kK, EL, bsR, EM, as6, eF, EN, ha, as7, EO, kL, EP, bsS int64
	var EQ, as8, eG, ER, ES, kM, as9, ET, kN, EU, bsT, EV, ata, eH, EW, EX int64
	var kO, atb, EY, kP, EZ, bsU, E0, atc, eI, E1, E2, kQ, atd, E3, kR, E4 int64
	var bsV, E5, ate, eJ, E6, E7, kS, atf, E8, kT, E9, bsW, Fa, atg, eK, Fb int64
	var Fc, kU, ath, Fd, kV, Fe, bsX, Ff, ati, eL, Fg, Fh, kW, atj, Fi, kX int64
	var Fj, bsY, Fk, atk, eM, Fl, hb, atl, Fm, kY, Fn, bsZ, Fo, atm, eN, Fp int64
	var Fq, kZ, atn, Fr, k0, Fs, bs0, Ft, ato, eO, Fu, Fv, k1, atp, Fw, k2 int64
	var Fx, bs1, Fy, atq, eP, Fz, FA, k3, atr, FB, k4, FC, bs2, FD, ats, FE int64
	var FF, att, bs3, atu, atv, bs4, bs5, bs6, bs7, bs8, bs9, FG, FH, atw, bta, btb int64
	var btc, btd, atx, bte, btf, FI, btg, bth, aty, FJ, FK, atz, atA, atB, bti, atC int64
	var btj, FL, btk, atD, btl, FM, btm, FN, atE, atF, atG, atH, atI, btn, atJ, bto int64
	var btp, btq, FO, FP, btr, bts, atK, btt, btu, FQ, FR, btv, atL, btw, btx, atM int64
	var FS, bty, btz, atN, k5, atO, FT, k6, FU, atP, btA, hc, atQ, q0, atR, atS int64
	var atT, atU, atV, atW, atX, atY, atZ, at0, at1, at2, at3, btB, btC, btD, FV, btE int64
	var btF, bC, at4, q1, at5, btG, at6, bD, at7, q2, at8, btH, at9, btI, btJ, btK int64
	var btL, aua, aub, btM, btN, btO, q3, btP, btQ, auc, btR, aud, aue, FW, FX, btS int64
	var btT, FY, q4, auf, btU, btV, btW, aug, auh, btX, btY, btZ, bt0, bt1, bt2, bt3 int64
	var bt4, bt5, bt6, FZ, bt7, aui, bt8, bt9, bua, F0, F1, bub, buc, auj, bud, auk int64
	var bue, F2, F3, buf, bug, aul, buh, aum, aun, bui, F4, F5, auo, aup, buj, buk int64
	var auq, bul, bum, aur, aus, aut, auu, bun, F6, F7, buo, bup, buq, auv, auw, aux int64
	var auy, F8, F9, auz, auA, bur, auB, bus, but, buu, auC, buv, auD, buw, auE, bux int64
	var auF, auG, Ga, buy, auH, dI, buz, buA, buB, buC, buD, auI, buE, Gb, Gc, Gd int64
	var Ge, k, l, buF, o int64
	var Gf, auJ, buG, buH, Gg, hd, buI, buJ, Gh, Gi, auK, k7, auL, k8, auM, Gj float64
	var auN, auO, auP, auQ, Gk, auR, auS, auT, Gl, auU, auV, auW, Gm, auX, k9, q5 float64
	var auY, auZ, Gn, Go, cJ, cK, au0, au1, Gp, q6, au2, au3, Gq, au4, Gr, au5 float64
	var eQ, eR, Gs, eS, au6, q7, au7, he, au8, au9, Gt, hf, ava, avb, la, lb float64
	var avc, lc, avd, ld, ave, avf, le, lf, avg, eT, dJ, Gu, q8, avh, Gv, avi float64
	var avj, Gw, lg, avk, Gx, hg, hh, hi, lh, hj, li, Gy, avl, avm, avn, avo float64
	var avp, avq, avr, hk, q9, avs, avt, avu, ra, avv, avw, avx, Gz, rb, avy, avz float64
	var avA, avB, GA, lj, hl, hm, hn, ho, hp, avC, lk, avD, ll, avE, lm, avF float64
	var avG, avH, avI, avJ, avK, avL, avM, hq, rc, avN, avO, GB, GC, avP, avQ, avR float64
	var eU, rd, avS, re, avT, avU, avV, rf, rg, dK, avW, avX, avY, GD, avZ, rh float64
	var av0, ri, av1, rj, av2, rk, GE, rl, GF, rm, GG, hr, cL, cM, av3, av4 float64
	var av5, av6, rn, GH, GI, cN, cO, av7, av8, av9, awa, awb, ro, rp, awc, awd float64
	var GJ, awe, hs, ht, buK, eV, awf, eW, buL, eX, awg, eY, buM, eZ, awh, e0 float64
	var buN, e1, awi, e2, buO, e3, awj, e4, buP, e5, awk, e6, buQ, e7, awl, e8 float64
	var buR, e9, awm, fa, buS, fb, awn, fc, buT, fd, awo, fe, buU, ff, awp, fg float64
	var buV, fh, awq, fi, buW, fj, awr, fk, buX, fl, aws, fm, buY, fn, awt, fo float64
	var buZ, fp, awu, fq, bu0, fr, awv, fs, bu1, ft, aww, fu, bu2, fv, awx, fw float64
	var bu3, fx, awy, fy, bu4, fz, awz, fA, bu5, fB, awA, fC, bu6, fD, awB, fE float64
	var bu7, fF, awC, fG, ln, awD, lo, awE, bZ, bu8, cP, GK float64
	var GL, GM float32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = awL, awX, aw3, aw9, axR, azM, azT, aCT, aCW, aHO, aHX, aI6, aJf, aMt, aMQ, aM8
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aNL, aOU, aQd, aQo, aUW, aZo, ba0, bbF, bmf, bmo, bmz, bmI, bmU, bm3
	lp = 0
	kH = 0
	awF = m.G0
	d = awF - 80
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	GN = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l3)+144)) = kH
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = l0
	*(*int64)(unsafe.Add(a, uint32(l3)+152)) = kH
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(l3)+160)) = kH
	boK = *(*int64)(unsafe.Add(a, uint32(l3)+296))
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = boK
	GO = w + 8
	if GN == lp {
		goto hW
	}
	awG = int32(*(*uint16)(unsafe.Add(a, uint32(w)+8)))
	GP = awG
	GQ = w + 10
hX:
	q = l3 + 144
	GR = 16
	e = l3 + GR
	g = GN + GO
	awH = m.G1
	fH = awH + 172
	lq = d + GR | 4
	lr = d + 32
	J = d + 24
	b = GQ
	f = GP
	ls = lp
	lt = lp
	rq = lp
	p = kH
	G = kH
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch f & 65535 {
	case 0:
		goto hY
	case 1:
		goto hZ
	case 2:
		goto h0
	case 3:
		goto h1
	default:
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
	case 5:
		goto h2
	case 6:
		goto h3
	case 7:
		goto h4
	case 8:
		goto h5
	case 9:
		goto h6
	case 10:
		goto h7
	case 11:
		goto h8
	case 12:
		goto h9
	case 13:
		goto ia
	case 14:
		goto ib
	case 15:
		goto ic
	case 16:
		goto id
	case 17:
		goto ie
	case 19:
		goto ig
	case 20:
		dF = b
		goto aS
	case 23:
		goto ih
	case 24:
		goto ii
	case 25:
		goto ij
	case 26:
		goto ik
	case 28:
		goto il
	case 29:
		goto im
	case 30:
		goto in
	case 31:
		goto io
	case 33, 34:
		goto ip
	case 35:
		goto iq
	case 36:
		goto ir
	case 37:
		goto is
	case 38:
		goto it
	case 39:
		goto iu
	case 40:
		goto iv
	case 41:
		goto iw
	case 42:
		goto ix
	case 43:
		goto iy
	case 44:
		goto iz
	case 45:
		goto iA
	case 46:
		goto iB
	case 47:
		goto iC
	case 48:
		goto iD
	case 51:
		goto iE
	case 52:
		goto iF
	case 54:
		goto iG
	case 55:
		goto iH
	case 56:
		goto iI
	case 57:
		goto iJ
	case 58:
		dL = b
		goto dt
	case 59:
		goto iK
	case 60:
		goto iL
	case 61:
		fI = b
		goto du
	case 62:
		goto iM
	case 64:
		goto iN
	case 65:
		goto iO
	case 66:
		goto iP
	case 67:
		goto iQ
	case 68:
		goto iR
	case 69:
		goto iS
	case 71:
		goto iT
	case 72:
		goto iU
	case 75:
		goto iV
	case 76:
		goto iW
	case 79:
		goto iX
	case 80:
		goto iY
	case 81:
		goto iZ
	case 82:
		goto i0
	case 86:
		goto i1
	case 87:
		goto i2
	case 91:
		goto i3
	case 93:
		goto i4
	case 94:
		goto i5
	case 95:
		goto i6
	case 96:
		goto i7
	case 97:
		goto i8
	case 98:
		goto i9
	case 99:
		goto ja
	case 101:
		goto jb
	case 102:
		goto jc
	case 103:
		fJ = b
		goto dv
	case 104:
		goto jd
	case 105:
		goto je
	case 106:
		goto jf
	case 107:
		fL = b
		goto dw
	case 108:
		goto jg
	case 109:
		goto jh
	case 111:
		goto ji
	case 112:
		goto jj
	case 115:
		goto jk
	case 116:
		goto jl
	case 117:
		goto jm
	case 119:
		goto jn
	case 125:
		goto jo
	case 126:
		goto jp
	case 127:
		goto jq
	case 128:
		goto jr
	case 129:
		goto js
	case 130:
		goto jt
	case 131:
		goto ju
	case 132:
		goto jv
	case 133:
		goto jw
	case 134:
		goto jx
	case 135:
		goto jy
	case 136:
		goto jz
	case 137:
		goto jA
	case 139:
		goto jB
	case 141:
		goto jC
	case 142:
		goto jD
	case 143:
		goto jE
	case 144:
		goto jF
	case 145:
		goto jG
	case 146:
		goto jH
	case 147:
		goto jI
	case 148:
		goto jJ
	case 149:
		goto jK
	case 150:
		goto jL
	case 151:
		goto jM
	case 167:
		goto jN
	case 168:
		goto jO
	case 169:
		goto jP
	case 170:
		goto jQ
	case 171:
		goto jR
	case 172:
		goto jS
	case 173:
		goto jT
	case 179:
		goto jU
	case 180:
		goto jV
	case 181:
		goto jW
	case 182:
		goto jX
	case 183:
		goto jY
	case 184:
		goto jZ
	case 185:
		goto j0
	case 186:
		goto j1
	case 187:
		goto j2
	case 188:
		goto j3
	case 189:
		goto j4
	case 190:
		goto j5
	case 191:
		goto j6
	case 192:
		goto j7
	case 193:
		goto j8
	case 194:
		goto j9
	case 195:
		goto ka
	case 196:
		goto kb
	case 197:
		goto kc
	case 198:
		goto kd
	case 199:
		goto ke
	case 201:
		goto kf
	case 202:
		goto kg
	case 203:
		goto kh
	case 204:
		goto ki
	case 205:
		goto kj
	case 206:
		goto kk
	case 207:
		goto kl
	case 208:
		goto km
	case 210:
		goto kn
	case 211:
		goto ko
	case 212:
		goto kp
	case 213:
		goto kq
	case 214:
		goto kr
	case 215:
		goto ks
	case 216:
		goto kt
	case 217:
		goto ku
	case 218:
		goto kv
	case 219:
		goto kw
	case 220:
		goto kx
	case 221:
		goto ky
	case 223:
		goto kz
	case 235:
		goto kA
	case 236, 307:
		goto kB
	case 239:
		goto kC
	case 243:
		goto kD
	case 244:
		goto kE
	case 245:
		goto kF
	case 246:
		goto kG
	case 247, 252:
		goto kH
	case 248:
		goto kI
	case 257:
		goto kJ
	case 258, 259:
		goto kK
	case 260, 261, 262:
		goto kL
	case 263:
		goto kM
	case 264:
		goto kN
	case 265:
		goto kO
	case 266:
		goto kP
	case 267:
		goto kQ
	case 268:
		goto kR
	case 269:
		goto kS
	case 270:
		goto kT
	case 273:
		goto kU
	case 274:
		goto kV
	case 275:
		goto kW
	case 278:
		goto kX
	case 279:
		goto kY
	case 282:
		goto kZ
	case 283:
		goto k0
	case 286:
		goto k1
	case 287:
		goto k2
	case 288:
		goto k3
	case 289:
		goto k4
	case 292:
		goto k5
	case 293:
		goto k6
	case 295, 296:
		Tn = f
		eb = b
		goto dx
	case 297:
		goto k7
	case 298:
		ec = b
		goto dy
	case 299:
		goto k8
	case 301:
		goto k9
	case 302:
		goto la
	case 303:
		goto lb
	case 304:
		goto lc
	case 305:
		goto ld
	case 306:
		goto le
	case 309:
		goto lf
	case 318:
		goto lg
	case 319:
		goto lh
	case 320:
		goto li
	case 322:
		goto lj
	case 323:
		goto lk
	case 324:
		goto ll
	case 325:
		goto lm
	case 326:
		goto ln
	case 327:
		goto lo
	case 328:
		goto lp
	case 330:
		goto lq
	case 331:
		goto lr
	case 332:
		goto ls
	case 333:
		goto lt
	case 334:
		goto lu
	case 335:
		goto lv
	case 336:
		goto lw
	case 337:
		goto lx
	case 338:
		goto ly
	case 339:
		goto lz
	case 340:
		goto lA
	case 341:
		goto lB
	case 356:
		goto lC
	case 357:
		goto lD
	case 358:
		goto lE
	case 359:
		goto lF
	case 360:
		goto lG
	case 361:
		goto lH
	case 362:
		goto lI
	case 379:
		goto lJ
	case 387:
		goto lK
	case 388:
		goto lL
	case 389:
		goto lM
	case 390:
		goto lN
	case 393:
		goto lO
	case 396:
		goto lP
	case 397:
		goto lQ
	case 398:
		goto lR
	case 400:
		goto lS
	case 403:
		goto lT
	case 404:
		goto lU
	case 405:
		goto lV
	case 406:
		goto lW
	case 407:
		goto lX
	case 412:
		goto lY
	case 415:
		goto lZ
	case 463:
		goto l0
	case 464:
		goto l1
	case 465:
		n = d
		o = p
		goto c
	}
b:
	apS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	boH = *(*int32)(unsafe.Add(a, uint32(apS)))
	m.StepsLeft = c - 1
	buF = m.T0[boH].(func(*base.Module, int64, int64, int32, int32) int64)(m, k, l, apS, i)
	a = m.M
	c = m.StepsLeft
	n = j
	o = buF
c:
	m.G0 = n + 80
	m.StepsLeft = c
	return o
hW:
	GP = 465
	GQ = GO
	goto hX
ar:
	boI = m.G0
	dG = boI - 1056
	m.G0 = dG
	*(*int32)(unsafe.Add(a, uint32(dG)+16)) = 8579281
	Dv = dG + 32
	m.StepsLeft = c - 1
	Fn3720(m, Dv, 8452071, dG+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dG)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(dG))) = Dv
	boJ = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = c - 1
	Fn973(m, boJ, 8631474, dG)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = Dv
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	boA = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	boB = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+1)))
	boC = *(*int32)(unsafe.Add(a, uint32(l2+boA+boB<<2)))
	boD = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	boE = *(*int32)(unsafe.Add(a, uint32(e+boD<<3)))
	boF = *(*int32)(unsafe.Add(a, uint32(boE)))
	if boC != boF {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	apR = dF + 2
	if uint32(g) <= uint32(apR) {
		b = apR
		f = 465
		goto a
	}
	boG = int32(*(*uint16)(unsafe.Add(a, uint32(dF)+2)))
	b = dF + 4
	f = boG
	goto a
bW:
	if Du == 1 {
		n = qK
		o = Ge
		goto c
	}
	k = Gc
	l = Gd
	h = Ds
	i = Dt
	j = qK
	goto b
dz:
	Gc = l0
	Gd = l1
	Ds = l2
	Dt = l3
	qK = d
	Ge = G
	Du = 484
	goto bW
h:
	boy = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = boy
	boz = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(boz)+60)) = bP
	n = d
	o = -506806140916
	goto c
dA:
	if qA&79 != 65 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	ez = qA & 32
	if ez != 0 {
		goto l2
	}
l3:
	gX = base.I32_wrap_i64(auD)
	aoL = 0
	if gW == aoL {
		goto l4
	}
	gY = aoL
l5:
	aoP = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = aoP
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	qC = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bnC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(eA-8))) = 4294967296
	aoQ = 12
	gZ = eA - aoQ
	*(*int32)(unsafe.Add(a, uint32(gZ))) = bnC + 48
	*(*int32)(unsafe.Add(a, uint32(qC))) = gZ
	dE = eA - 16
	*(*int32)(unsafe.Add(a, uint32(dE))) = aoQ
	bnD = *(*int32)(unsafe.Add(a, uint32(Z)+132))
	*(*int32)(unsafe.Add(a, uint32(bnD)+36)) = gZ
	aoR = *(*int32)(unsafe.Add(a, uint32(Z)+112))
	C9 = *(*int32)(unsafe.Add(a, uint32(aoR)+60))
	*(*int32)(unsafe.Add(a, uint32(aoR)+60)) = dE
	Da = Z + 112
	bnE = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bnF = *(*int32)(unsafe.Add(a, uint32(bnE)+4))
	if ez != 0 {
		goto l6
	}
	aoS = aoP
l7:
	if uint32(dE) < uint32(bnF+(aoS+gW+gX+gY)<<3+1080) {
		goto l8
	}
	bnI = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	qD = *(*int32)(unsafe.Add(a, uint32(bnI)+2308))
	aoV = int32(*(*uint8)(unsafe.Add(a, uint32(qD)+160)))
	bnJ = 1
	*(*uint8)(unsafe.Add(a, uint32(qD)+160)) = uint8(bnJ)
	aoW = 0
	aoX = gW | base.B2i32(ez == aoW)
	if aoX == aoW {
		goto l9
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = l2
	auG = -523986010112
	if ez == 0 {
		qF = dE
		Dk = eA
		g2 = ey
		auH = auG
		goto ma
	}
	Dj = ey
	Ga = auG
dB:
	apf = 8
	apg = dE - apf
	buy = *(*int64)(unsafe.Add(a, uint32(eA)))
	*(*int64)(unsafe.Add(a, uint32(apg))) = buy
	qF = apg
	Dk = eA + apf
	g2 = Dj
	auH = Ga
ma:
	if gY == 0 {
		g3 = qF
		goto dC
	}
	aph = gY & 7
	if 8 <= uint32(gY) {
		goto mb
	}
	apl = qF
mc:
	apm = aph
	apn = apl
md:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Dl = apn - 8
	*(*int64)(unsafe.Add(a, uint32(Dl))) = -523986010112
	apo = apm - 1
	if apo != 0 {
		apm = apo
		apn = Dl
		goto md
	}
	g3 = Dl
dC:
	if gW != 0 {
		goto me
	}
	app = 1
mf:
	qH = app + gX
	if qH == 0 {
		bj = g3
		goto dD
	}
	apq = 3
	apr = qH & apq
	if uint32(apq) <= uint32(qH-1) {
		goto mg
	}
	apz = g3
	apA = 0
mh:
	Dq = Dk + apA<<3
	apB = apz
	apC = apr
mi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	apD = 8
	Dr = apB - apD
	buD = *(*int64)(unsafe.Add(a, uint32(Dq)))
	*(*int64)(unsafe.Add(a, uint32(Dr))) = buD
	apE = apC - 1
	if apE != 0 {
		Dq = Dq + apD
		apB = Dr
		apC = apE
		goto mi
	}
	bj = Dr
dD:
	if aoX == 0 {
		goto mj
	}
	if gW == 0 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(bj-8))) = gX
	*(*int32)(unsafe.Add(a, uint32(bj-4))) = g2
	*(*int32)(unsafe.Add(a, uint32(bj-12))) = 2
	bod = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	boe = *(*int32)(unsafe.Add(a, uint32(bod)))
	*(*int32)(unsafe.Add(a, uint32(bj-16))) = 0
	apF = bj - 20
	bof = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bog = *(*int32)(unsafe.Add(a, uint32(bof)))
	*(*int32)(unsafe.Add(a, uint32(apF))) = bog
	boh = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	*(*int32)(unsafe.Add(a, uint32(boh))) = apF
	apG = bj - 24
	*(*int32)(unsafe.Add(a, uint32(apG))) = int32(uint32(ez) >> 5)
	boi = *(*int32)(unsafe.Add(a, uint32(Z)+132))
	boj = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bok = *(*int32)(unsafe.Add(a, uint32(boj)))
	*(*int32)(unsafe.Add(a, uint32(boi)+36)) = bok
	bol = *(*int32)(unsafe.Add(a, uint32(Z)+112))
	*(*int32)(unsafe.Add(a, uint32(bol)+60)) = apG
	if aoK != 0 {
		goto mk
	}
	boo = *(*int32)(unsafe.Add(a, uint32(g2+24)))
	apH = boo
ml:
	m.StepsLeft = c - 1
	bop = m.T0[apH].(func(*base.Module, int32, int32, int32) int32)(m, Z, gX, bj)
	a = m.M
	c = m.StepsLeft
	boq = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	*(*int32)(unsafe.Add(a, uint32(boq))) = boe
	if bop != 0 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
dG:
	*(*uint8)(unsafe.Add(a, uint32(qD)+160)) = uint8(aoV)
	bM = gZ
	bN = qC
	bO = Da
	bP = C9
	goto h
dH:
	C8 = *(*int32)(unsafe.Add(a, uint32(e+aoE&255<<3)))
	bny = int32(*(*uint8)(unsafe.Add(a, uint32(C8+16))))
	if bny&32 == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aoI = *(*int32)(unsafe.Add(a, uint32(C8+32)))
	bnz = *(*int32)(unsafe.Add(a, uint32(aoI)+52))
	if bnz == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	bnA = int32(*(*uint8)(unsafe.Add(a, uint32(aoI)+4)))
	if bnA&3 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aoJ = 0
	buv = *(*int64)(unsafe.Add(a, uint32(e+aoG&255<<3)))
	qA = aoF
	ey = C8
	gW = aoJ
	qB = aoH
	aoK = aoJ
	auD = buv
	goto dA
bX:
	if Sz == 0 {
		goto mm
	}
	C6 = Ss<<27 | Su<<19 | Sx<<11 | u9<<3
	kF = 0
	C7 = St + Sw + Sy + u9 + 2
mn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bnn = *(*int32)(unsafe.Add(a, uint32(h9)+8))
	if bnn&-8 == 0 {
		goto mo
	}
	bnp = *(*int32)(unsafe.Add(a, uint32(h9)+24))
	bnq = *(*int32)(unsafe.Add(a, uint32(bnp)+12))
	aou = bnq + C6 + kF - 8
mp:
	aov = kF - 8
	aow = aov + qy
	but = *(*int64)(unsafe.Add(a, uint32(aou)))
	*(*int64)(unsafe.Add(a, uint32(aow))) = but
	aox = C7 - 1
	if aox != 2 {
		kF = aov
		C7 = aox
		goto mn
	}
	qz = aow
mq:
	buu = *(*int64)(unsafe.Add(a, uint32(h9)+16))
	*(*int32)(unsafe.Add(a, uint32(qz-12))) = mJ
	*(*int64)(unsafe.Add(a, uint32(qz-8))) = buu
	aoy = qz - 16
	*(*int32)(unsafe.Add(a, uint32(aoy))) = va<<7 | 2
	bnr = *(*int32)(unsafe.Add(a, uint32(mJ+32)))
	aoz = *(*int32)(unsafe.Add(a, uint32(bnr)+52))
	if aoz == 0 {
		goto mr
	}
	aoA = *(*int32)(unsafe.Add(a, uint32(aoz)+8))
	aoB = aoA
	aoC = aoA + 33
ms:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	bnt = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bnu = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	m.StepsLeft = c - 1
	aoD = Fn5212(m, mK, bnt, bnu, aoy, 0, d+16, aoC, aoB)
	a = m.M
	c = m.StepsLeft
	if aoD != 0 {
		goto mt
	}
	auC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bnv = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = bnv
	bnw = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(bnw)+60)) = vb
	if uint32(g) <= uint32(b+8) {
		n = d
		o = auC
		goto c
	}
	bnx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	b = b + 10
	f = bnx
	p = auC
	goto a
dI:
	aop = aon
	C4 = aoo<<3 + ib
	aoq = SE
mu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aor = 8
	C5 = aop - aor
	bus = *(*int64)(unsafe.Add(a, uint32(C4)))
	*(*int64)(unsafe.Add(a, uint32(C5))) = bus
	aos = aoq - 1
	if aos != 0 {
		aop = C5
		C4 = C4 + aor
		aoq = aos
		goto mu
	}
	qy = C5
	goto bX
mv:
	aom = c6 - SK
	if SE == 0 {
		qy = aom
		goto bX
	}
	aon = aom
	aoo = 0 - vh
	goto dI
i:
	bur = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aol = 0
	*(*int32)(unsafe.Add(a, uint32(da))) = aol
	*(*int32)(unsafe.Add(a, uint32(c9))) = aol
	bnk = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(vP))) = bnk
	bnl = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	*(*int32)(unsafe.Add(a, uint32(bnl)+60)) = UQ
	auB = bur | -515396075520
	if uint32(g) <= uint32(b+3) {
		n = d
		o = auB
		goto c
	}
	bnm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = bnm
	p = auB
	goto a
dJ:
	auA = *(*int64)(unsafe.Add(a, uint32(d)+24))
	bnh = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(z3))) = bnh
	bni = *(*int32)(unsafe.Add(a, uint32(s)+112))
	*(*int32)(unsafe.Add(a, uint32(bni)+60)) = ag9
	if uint32(g) <= uint32(b+3) {
		Gc = l0
		Gd = l1
		Ds = l2
		Dt = l3
		qK = d
		Ge = auA
		Du = 1
		goto bW
	}
	bnj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = bnj
	p = auA
	goto a
dK:
	*(*int64)(unsafe.Add(a, uint32(Bo))) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(kf))) = 0
	bne = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(Bl))) = bne
	bnf = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	*(*int32)(unsafe.Add(a, uint32(bnf)+60)) = ajJ
	if uint32(g) <= uint32(b+3) {
		n = d
		o = p
		goto c
	}
	bng = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = bng
	goto a
bY:
	anL = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(anL)+88)) = bhC
	qw = anL + 88
	if f&65535 == 258 {
		goto mw
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = akZ
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aU + 12
	blJ = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = blJ
	blK = m.G0
	aj = blK - 32
	m.G0 = aj
	blL = *(*int32)(unsafe.Add(a, uint32(aU)+56))
	*(*int32)(unsafe.Add(a, uint32(aU)+56)) = aj + 4
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = gU
	*(*int32)(unsafe.Add(a, uint32(aj))) = 25412120
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = et
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aU + 56
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = blL
	blM = *(*int32)(unsafe.Add(a, uint32(J)))
	blN = *(*int32)(unsafe.Add(a, uint32(blM)))
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = blN
	anM = 20
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = aU + anM
	blO = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = aj + anM
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = blO
	CN = 0
	m.StepsLeft = c - 1
	ac = Fn1633(m, aU, 17, CN, aj+28, CN)
	a = m.M
	c = m.StepsLeft
	if ac == CN {
		goto mx
	}
	anN = 24
	blR = *(*int32)(unsafe.Add(a, uint32(J)))
	buq = int64(*(*uint32)(unsafe.Add(a, uint32(blR+anN))))
	*(*int64)(unsafe.Add(a, uint32(ac+anN))) = buq | -541165879296
	blS = *(*int32)(unsafe.Add(a, uint32(J)))
	blT = *(*int32)(unsafe.Add(a, uint32(blS - -64)))
	cP = base.F64_convert_i32_s(blT)
	CO = 0
	auv = base.I64_reinterpret_f64(cP)
	auw = auv & 9223372036854775807
	aux = 9218868437227405312
	if base.B2i32(base.F64_ge(cP, float64(-2.147483648e+09)) == CO)|(base.B2i32(auv == int64(-9223372036854775807-1))|base.B2i32(auw == aux)|base.B2i32(uint64(aux) < uint64(auw)))|(base.B2i32(base.F64_le(cP, float64(2.147483647e+09)) == CO)|base.F64_ne(cP, base.F64_trunc(cP))) == CO {
		goto my
	}
	if base.F64_ne(cP, cP) != 0 {
		goto mz
	}
	GK = cP
mA:
	*(*float64)(unsafe.Add(a, uint32(ac - -64))) = GK
	auy = base.I64_reinterpret_f64(GK)
	if uint64(auy) < 18446743571198377984 {
		goto X
	}
	aV = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(auy)&-1048576)))
	if aV == 0 {
		goto X
	}
	anO = *(*int32)(unsafe.Add(a, uint32(aV)+188))
	if anO != ac {
		goto bZ
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aV)+192))
	if 7 <= uint32(kC) {
		goto mB
	}
	blV = *(*int32)(unsafe.Add(a, uint32(aV)+196))
	anP = blV + kC
	if uint32(anP) < 6 {
		goto bZ
	}
	CP = anP
mC:
	anQ = 6
	if uint32(anQ) <= uint32(kC) {
		goto mD
	}
	CQ = kC
mE:
	*(*int32)(unsafe.Add(a, uint32(aV)+192)) = CQ
	anR = 7
	if uint32(CP) <= uint32(anR) {
		goto mF
	}
	anS = CP
mG:
	*(*int32)(unsafe.Add(a, uint32(aV)+196)) = anS - CQ
dL:
	bl1 = *(*int32)(unsafe.Add(a, uint32(J)))
	anT = 72
	bl2 = *(*int32)(unsafe.Add(a, uint32(bl1+anT)))
	m.StepsLeft = c - 1
	Fn11190(m, ac, bl2, 4294967303, 8, 7, -489626271744, anT)
	a = m.M
	c = m.StepsLeft
	bl3 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	bl4 = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	*(*int32)(unsafe.Add(a, uint32(bl3))) = bl4
	CR = ac + 16
	anU = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int64)(unsafe.Add(a, uint32(CR))) = base.I64_extend_i32_u(anU) | -498216206336
	am = *(*int32)(unsafe.Add(a, uint32(anU&-1048576)))
	if am == 0 {
		goto y
	}
	anV = *(*int32)(unsafe.Add(a, uint32(am)+188))
	if anV != ac {
		goto mH
	}
	bl5 = *(*int32)(unsafe.Add(a, uint32(am)+192))
	switch bl5 {
	case 0:
		goto mI
	case 1:
		goto mJ
	default:
	}
mH:
	bl8 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+273)))
	if bl8 != 1 {
		goto y
	}
	bl9 = *(*int32)(unsafe.Add(a, uint32(ac&-1048576)))
	if bl9 != 0 {
		goto y
	}
	if anV != 0 {
		goto mK
	}
mL:
	*(*int64)(unsafe.Add(a, uint32(am)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(am)+188)) = ac
	bmb = *(*int32)(unsafe.Add(a, uint32(am)+172))
	bmc = *(*int32)(unsafe.Add(a, uint32(am)+184))
	if uint32(bmb) < uint32(bmc) {
		goto y
	}
	bmd = int32(*(*uint8)(unsafe.Add(a, uint32(am)+272)))
	if bmd == 0 {
		goto mM
	}
mN:
	cD = *(*int32)(unsafe.Add(a, uint32(am)+256))
	anZ = *(*int32)(unsafe.Add(a, uint32(cD)+144))
	bmg = *(*int32)(unsafe.Add(a, uint32(anZ)))
	bmh = *(*int32)(unsafe.Add(a, uint32(bmg)+968))
	if bmh == 3 {
		goto y
	}
	bmi = *(*int32)(unsafe.Add(a, uint32(cD)+204))
	if bmi != 99 {
		goto y
	}
	bmj = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cD)+208)) = bmj
	bmk = *(*int32)(unsafe.Add(a, uint32(cD)+20))
	CT = bmk - 1
	an0 = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	if uint32(an0) <= uint32(CT) {
		goto mO
	}
	bml = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	bmm = *(*int32)(unsafe.Add(a, uint32(bml+CT<<2)))
	*(*int32)(unsafe.Add(a, uint32(cD)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(cD))) = bmm - -1048576
	bmn = *(*int32)(unsafe.Add(a, uint32(anZ)))
	CU = *(*int32)(unsafe.Add(a, uint32(bmn)+68))
	bmo = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(CU)+1260)), base.Ui32(int32(1))))
	bmp = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(CU)+1276)), uint32(bmp))
	m.StepsLeft = c - 1
	Fn7353(m, CU)
	a = m.M
	c = m.StepsLeft
y:
	if et == 0 {
		goto b0
	}
	F8 = *(*int64)(unsafe.Add(a, uint32(gU)))
	*(*int64)(unsafe.Add(a, uint32(CR)+16)) = F8
	if uint64(F8) < 18446743571198377984 {
		goto Y
	}
	an = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(F8)&-1048576)))
	if an == 0 {
		goto Y
	}
	an1 = *(*int32)(unsafe.Add(a, uint32(an)+188))
	if an1 != ac {
		goto b1
	}
	kD = *(*int32)(unsafe.Add(a, uint32(an)+192))
	if 3 <= uint32(kD) {
		goto mP
	}
	bmr = *(*int32)(unsafe.Add(a, uint32(an)+196))
	an2 = bmr + kD
	if uint32(an2) < 2 {
		goto b1
	}
	CV = an2
mQ:
	an3 = 2
	if uint32(an3) <= uint32(kD) {
		goto mR
	}
	CW = kD
mS:
	*(*int32)(unsafe.Add(a, uint32(an)+192)) = CW
	an4 = 3
	if uint32(CV) <= uint32(an4) {
		goto mT
	}
	an5 = CV
mU:
	*(*int32)(unsafe.Add(a, uint32(an)+196)) = an5 - CW
Y:
	if et == 1 {
		goto b0
	}
	an9 = 1
	aoa = et - base.B2i32(et != 0)
	if uint32(aoa) <= uint32(an9) {
		goto mV
	}
	aob = aoa
mW:
	kE = 0
	qx = 8
mX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ex = kE + 3
	if uint32(ex) <= 15 {
		goto mY
	}
	bmK = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	aoc = bmK + qx - 112
mZ:
	F9 = *(*int64)(unsafe.Add(a, uint32(gU+qx)))
	*(*int64)(unsafe.Add(a, uint32(aoc))) = F9
	if uint64(F9) < 18446743571198377984 {
		goto Z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(F9)&-1048576)))
	if ak == 0 {
		goto Z
	}
	aod = *(*int32)(unsafe.Add(a, uint32(ak)+188))
	if aod != ac {
		goto b2
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ak)+192))
	if uint32(ex) < uint32(gV) {
		goto m0
	}
	bmM = *(*int32)(unsafe.Add(a, uint32(ak)+196))
	aoe = bmM + gV
	if uint32(aoe) < uint32(ex) {
		goto b2
	}
	CZ = aoe
m1:
	if uint32(ex) < uint32(gV) {
		goto m2
	}
	C0 = gV
m3:
	*(*int32)(unsafe.Add(a, uint32(ak)+192)) = C0
	aof = kE + 4
	if uint32(aof) < uint32(CZ) {
		goto m4
	}
	aog = aof
m5:
	*(*int32)(unsafe.Add(a, uint32(ak)+196)) = aog - C0
Z:
	aok = kE + 1
	if aob != aok {
		kE = aok
		qx = qx + 8
		goto mX
	}
b0:
	bm5 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bm6 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	*(*int32)(unsafe.Add(a, uint32(bm5))) = bm6
	m.G0 = aj + 32
	bm7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bm8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(bm7))) = bm8
	C3 = ac
m6:
	if C3 == 0 {
		goto m7
	}
	*(*int32)(unsafe.Add(a, uint32(qw))) = 0
	bnb = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(BK))) = bnb
	bnc = *(*int32)(unsafe.Add(a, uint32(aU)+112))
	*(*int32)(unsafe.Add(a, uint32(bnc)+60)) = ak2
	auz = base.I64_extend_i32_u(C3) | -498216206336
	if uint32(g) <= uint32(b+6) {
		n = d
		o = auz
		goto c
	}
	bnd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	b = b + 8
	f = bnd
	p = auz
	goto a
dM:
	CL = kn + anG<<3
	anH = anF
	anI = BL
m8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	anJ = 8
	CM = anH - anJ
	bup = *(*int64)(unsafe.Add(a, uint32(CL)))
	*(*int64)(unsafe.Add(a, uint32(CM))) = bup
	anK = anI - 1
	if anK != 0 {
		CL = CL + anJ
		anH = CM
		anI = anK
		goto m8
	}
	gU = CM
	goto bY
m9:
	anE = gS - alb
	if BL == 0 {
		gU = anE
		goto bY
	}
	anF = anE
	anG = BO
	goto dM
na:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	blG = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(BE))) = blG
	blH = *(*int32)(unsafe.Add(a, uint32(kl)+112))
	*(*int32)(unsafe.Add(a, uint32(blH)+60)) = akI
	n = d
	o = -506806140916
	goto c
nb:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
nc:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
nd:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	blE = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(zQ))) = blE
	blF = *(*int32)(unsafe.Add(a, uint32(bU)+112))
	*(*int32)(unsafe.Add(a, uint32(blF)+60)) = af5
	n = d
	o = -506806140916
	goto c
dN:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	anD = 0
	*(*int32)(unsafe.Add(a, uint32(o8)+136)) = anD
	*(*int32)(unsafe.Add(a, uint32(o7)+124)) = anD
	blC = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(yG))) = blC
	blD = *(*int32)(unsafe.Add(a, uint32(gz)+112))
	*(*int32)(unsafe.Add(a, uint32(blD)+60)) = adN
	n = d
	o = -506806140916
	goto c
dO:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	anC = 0
	*(*int32)(unsafe.Add(a, uint32(o1)+136)) = anC
	*(*int32)(unsafe.Add(a, uint32(o0)+124)) = anC
	blA = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(yv))) = blA
	blB = *(*int32)(unsafe.Add(a, uint32(gx)+112))
	*(*int32)(unsafe.Add(a, uint32(blB)+60)) = adp
	n = d
	o = -506806140916
	goto c
dP:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	anB = 0
	*(*int32)(unsafe.Add(a, uint32(oO)+136)) = anB
	*(*int32)(unsafe.Add(a, uint32(oN)+124)) = anB
	bly = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(yn))) = bly
	blz = *(*int32)(unsafe.Add(a, uint32(gw)+112))
	*(*int32)(unsafe.Add(a, uint32(blz)+60)) = acY
	n = d
	o = -506806140916
	goto c
dQ:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	anA = 0
	*(*int32)(unsafe.Add(a, uint32(oJ)+136)) = anA
	*(*int32)(unsafe.Add(a, uint32(oI)+124)) = anA
	blw = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(yl))) = blw
	blx = *(*int32)(unsafe.Add(a, uint32(gv)+112))
	*(*int32)(unsafe.Add(a, uint32(blx)+60)) = acO
	n = d
	o = -506806140916
	goto c
ne:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8592844
	base.Wasm_trap_unreachable()
	for {
	}
nf:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8621032
	base.Wasm_trap_unreachable()
	for {
	}
ng:
	blu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	anz = 3
	blv = *(*int32)(unsafe.Add(a, uint32(e+R6<<(uint(anz)%32))))
	buo = *(*int64)(unsafe.Add(a, uint32(e+R5<<(uint(anz)%32))))
	qA = R4
	ey = blv
	gW = 1
	qB = b + 8
	aoK = base.B2i32(blu != 0)
	auD = buo
	goto dA
nh:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604800
	base.Wasm_trap_unreachable()
	for {
	}
ni:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8598007
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bls = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = bls
	blt = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(blt)+60)) = qu
	k = l0
	l = l1
	h = l2
	i = l3
	j = d
	goto b
kP:
	bj9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	amC = 3
	bka = *(*int32)(unsafe.Add(a, uint32(e+bj9<<(uint(amC)%32))))
	bkb = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	buj = *(*int64)(unsafe.Add(a, uint32(e+bkb<<(uint(amC)%32))))
	ev = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = ev
	D = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	amD = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bkc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Cj = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	amE = 8
	*(*int64)(unsafe.Add(a, uint32(Cj-amE))) = 4294967296
	Ck = 12
	qk = Cj - Ck
	amF = 48
	*(*int32)(unsafe.Add(a, uint32(qk))) = bkc + amF
	*(*int32)(unsafe.Add(a, uint32(amD))) = qk
	amG = 16
	amH = Cj - amG
	*(*int32)(unsafe.Add(a, uint32(amH))) = Ck
	bkd = *(*int32)(unsafe.Add(a, uint32(D)+132))
	*(*int32)(unsafe.Add(a, uint32(bkd)+36)) = qk
	amI = *(*int32)(unsafe.Add(a, uint32(D)+112))
	bke = *(*int32)(unsafe.Add(a, uint32(amI)+60))
	*(*int32)(unsafe.Add(a, uint32(amI)+60)) = amH
	bkf = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = d + amG
	*(*uint32)(unsafe.Add(a, uint32(d)+24)) = uint32(buj)
	amJ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(amJ)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D + Ck
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bkf
	cB = amJ + amE
	bkg = m.G0
	ab = bkg - 32
	m.G0 = ab
	bkh = *(*int32)(unsafe.Add(a, uint32(D)+48))
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = ab + 20
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = D + amF
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = bkh
	I = bka<<(uint(ev)%32) | ev
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = I
	bki = *(*int32)(unsafe.Add(a, uint32(J)))
	amK = *(*int32)(unsafe.Add(a, uint32(bki)))
	bkj = *(*int32)(unsafe.Add(a, uint32(amK)+4))
	cC = bkj & 15
	if cC == 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(amK)+16))
	bkk = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bkk&64 != 0 {
		goto nj
	}
nk:
	anj = 0
	bkB = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if bkB == I {
		dA = Y
		dB = anj
		goto q
	}
	if cC == 1 {
		goto r
	}
	bkC = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if bkC == I {
		ann = Y
		goto dR
	}
	if uint32(cC) < 3 {
		goto r
	}
	bkD = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if bkD == I {
		anm = Y
		goto dS
	}
	if cC == 3 {
		goto r
	}
	bkE = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if I == bkE {
		goto nl
	}
	if uint32(cC) < 5 {
		goto r
	}
	bkF = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if bkF == I {
		anl = Y
		goto dT
	}
	if cC == 5 {
		goto r
	}
	bkG = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if I == bkG {
		goto nm
	}
	if uint32(cC) < 7 {
		goto r
	}
	bkH = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	if bkH == I {
		ank = Y
		goto dU
	}
	if cC == 7 {
		goto r
	}
	bkI = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	if bkI != I {
		goto r
	}
	dC = Y
	ew = 7
at:
	bkS = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	if bkS&8 != 0 {
		goto nn
	}
	bkU = *(*int32)(unsafe.Add(a, uint32(dC+ew<<2)+44))
	dD = bkU
no:
	qm = D + 52
	*(*int32)(unsafe.Add(a, uint32(ab))) = qm
	bul = int64(*(*uint32)(unsafe.Add(a, uint32(J))))
	qn = *(*int32)(unsafe.Add(a, uint32(D)+52))
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = qn
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = bul | -498216206336
	if dD&24 == 0 {
		goto np
	}
	*(*int64)(unsafe.Add(a, uint32(cB))) = -523986010112
	if dD&16 == 0 {
		goto nq
	}
nr:
	ans = 8
	ant = ab + 28
	qo = m.G0
	ai = qo + -64
	m.G0 = ai
	if dD&ans != 0 {
		goto ns
	}
	anx = *(*int32)(unsafe.Add(a, uint32(J)))
	ble = *(*int32)(unsafe.Add(a, uint32(anx)))
	blf = *(*int32)(unsafe.Add(a, uint32(ble)))
	CH = *(*int32)(unsafe.Add(a, uint32(blf)))
	if CH == 25358736 {
		goto nt
	}
	if CH == 25454128 {
		goto nu
	}
	if CH != 25454104 {
		goto nv
	}
	m.StepsLeft = c - 1
	bli = Fn5265(m, J, ant, cB)
	a = m.M
	c = m.StepsLeft
	if bli != 0 {
		goto b3
	}
nw:
	CJ = 0
dV:
	m.G0 = ai - -64
	blj = *(*int32)(unsafe.Add(a, uint32(ab)))
	blk = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	qp = blk
	qq = blj
	qr = CJ
b4:
	*(*int32)(unsafe.Add(a, uint32(qq))) = qp
	CK = qr
nx:
	bll = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	blm = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	*(*int32)(unsafe.Add(a, uint32(bll))) = blm
	m.G0 = ab + 32
	if CK == 0 {
		goto ny
	}
	bun = *(*int64)(unsafe.Add(a, uint32(cB)))
	F6 = bun
	F7 = G
nz:
	*(*int64)(unsafe.Add(a, uint32(cB))) = -523986010112
	bln = *(*int32)(unsafe.Add(a, uint32(d)+16))
	blo = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(bln))) = blo
	blp = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(amD))) = blp
	blq = *(*int32)(unsafe.Add(a, uint32(D)+112))
	*(*int32)(unsafe.Add(a, uint32(blq)+60)) = bke
	if CK == 0 {
		goto nA
	}
	if uint32(g) <= uint32(b+2) {
		n = d
		o = F6
		goto c
	}
	blr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = blr
	p = F6
	G = F7
	goto a
jO:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Cf = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bjO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Cg = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(Cg-8))) = 4294967296
	amr = 12
	ky = Cg - amr
	*(*int32)(unsafe.Add(a, uint32(ky))) = bjO + 48
	*(*int32)(unsafe.Add(a, uint32(Cf))) = ky
	ams = Cg - 16
	*(*int32)(unsafe.Add(a, uint32(ams))) = amr
	bjP = *(*int32)(unsafe.Add(a, uint32(aD)+132))
	*(*int32)(unsafe.Add(a, uint32(bjP)+36)) = ky
	amt = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	amu = *(*int32)(unsafe.Add(a, uint32(amt)+60))
	*(*int32)(unsafe.Add(a, uint32(amt)+60)) = ams
	bjQ = m.G0
	ah = bjQ - 32
	m.G0 = ah
	amv = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	bjR = *(*int32)(unsafe.Add(a, uint32(amv)+72))
	bjS = *(*int32)(unsafe.Add(a, uint32(bjR+56)))
	amw = *(*int32)(unsafe.Add(a, uint32(bjS)+784))
	if amw != 0 {
		goto nB
	}
	amx = amv + 72
	bjU = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	bjV = *(*int32)(unsafe.Add(a, uint32(bjU)+uint32(_consts[2])))
	m.StepsLeft = c - 1
	bjW = Fn6698(m, aD, amx, bjV+1536)
	a = m.M
	c = m.StepsLeft
	if bjW == 0 {
		goto nC
	}
	amy = aD + 12
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = amy
	amz = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = amz
	bjY = *(*int32)(unsafe.Add(a, uint32(amx)))
	bjZ = *(*int32)(unsafe.Add(a, uint32(bjY+56)))
	amA = *(*int32)(unsafe.Add(a, uint32(bjZ)+784))
	*(*int32)(unsafe.Add(a, uint32(ah)+28)) = amA
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = ah + 20
	if amA == 0 {
		goto nD
	}
	amB = ah + 28
nE:
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = 0
	bj0 = 45
	*(*uint8)(unsafe.Add(a, uint32(ah)+12)) = uint8(bj0)
	*(*int64)(unsafe.Add(a, uint32(ah)+4)) = 0
	m.StepsLeft = c - 1
	bj1 = Fn6850(m, aD, 25515448, amB, ah+4)
	a = m.M
	c = m.StepsLeft
	bj2 = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	bj3 = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	qj = bj1
	Ch = bj3
	Ci = bj2
dW:
	*(*int32)(unsafe.Add(a, uint32(Ci))) = Ch
	m.G0 = ah + 32
	if qj == 0 {
		goto nF
	}
	bj6 = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(Cf))) = bj6
	bj7 = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	*(*int32)(unsafe.Add(a, uint32(bj7)+60)) = amu
	aup = base.I64_extend_i32_u(qj) | -498216206336
	if uint32(g) <= uint32(b+1) {
		n = d
		o = aup
		goto c
	}
	bj8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = bj8
	p = aup
	goto a
iu:
	bjJ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bjK = *(*int32)(unsafe.Add(a, uint32(e+bjJ<<3)))
	bjL = *(*int32)(unsafe.Add(a, uint32(bjK+32)))
	bjM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	auo = base.I64_extend_i32_u(base.B2i32(bjL&bjM != 0)) | -515396075520
	if uint32(g) <= uint32(b+5) {
		n = d
		o = auo
		goto c
	}
	bjN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	b = b + 7
	f = bjN
	p = auo
	goto a
it:
	bi1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	al8 = 3
	buf = *(*int64)(unsafe.Add(a, uint32(e+bi1<<(uint(al8)%32))))
	bi2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bug = *(*int64)(unsafe.Add(a, uint32(e+bi2<<(uint(al8)%32))))
	al9 = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = al9
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ama = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bi3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B8 = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(B8-8))) = 4294967296
	B9 = 12
	qe = B8 - B9
	*(*int32)(unsafe.Add(a, uint32(qe))) = bi3 + 48
	*(*int32)(unsafe.Add(a, uint32(ama))) = qe
	amb = 16
	amc = B8 - amb
	*(*int32)(unsafe.Add(a, uint32(amc))) = B9
	bi4 = *(*int32)(unsafe.Add(a, uint32(bh)+132))
	*(*int32)(unsafe.Add(a, uint32(bi4)+36)) = qe
	amd = *(*int32)(unsafe.Add(a, uint32(bh)+112))
	bi5 = *(*int32)(unsafe.Add(a, uint32(amd)+60))
	*(*int32)(unsafe.Add(a, uint32(amd)+60)) = amc
	bi6 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = d + amb
	ame = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(ame)+124)) = uint32(bug)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bh + B9
	*(*uint32)(unsafe.Add(a, uint32(d)+24)) = uint32(buf)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bi6
	bi7 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(bi7)
	Ca = ame + 124
	amf = d + 68
	bi8 = m.G0
	cA = bi8 - 112
	m.G0 = cA
	bi9 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1144)))
	if bi9 == al9 {
		goto nG
	}
	ami = *(*int32)(unsafe.Add(a, uint32(J)))
	bjb = int32(*(*uint8)(unsafe.Add(a, uint32(ami+32))))
	if bjb&10 == 0 {
		goto nH
	}
	amj = *(*int32)(unsafe.Add(a, uint32(ami+16)))
	bjc = *(*int32)(unsafe.Add(a, uint32(Ca)))
	bjd = *(*int32)(unsafe.Add(a, uint32(bjc)+4))
	if uint32(amj) <= uint32(bjd) {
		aml = amj
		goto dX
	}
	bje = 0
	*(*uint8)(unsafe.Add(a, uint32(amf))) = uint8(bje)
	amk = *(*int32)(unsafe.Add(a, uint32(J)))
	aul = *(*int64)(unsafe.Add(a, uint32(amk+16)))
	if uint64(aul) < 18446743571198377984 {
		goto au
	}
	kw = base.I32_wrap_i64(aul)
	qf = kw & -1048576
	bjf = *(*int32)(unsafe.Add(a, uint32(qf)))
	if bjf != 0 {
		goto au
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(qf)+32))
	bjg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Cd)+8))))
	if bjg == 0 {
		goto au
	}
	bjh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qf+int32(uint32(kw)>>6)&16380-192)))))
	if int32(uint32(bjh)>>(uint(int32(uint32(kw)>>3))%32))&1 != 0 {
		goto au
	}
	bji = int32(*(*uint8)(unsafe.Add(a, uint32(Cd)+16)))
	if bji == 1 {
		goto nI
	}
nJ:
	bjn = *(*int32)(unsafe.Add(a, uint32(Cd)+4))
	bjo = int32(*(*uint8)(unsafe.Add(a, uint32(kw&-4096)+4)))
	bjp = *(*int32)(unsafe.Add(a, uint32(bjo<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, bjn, kw, bjp)
	a = m.M
	c = m.StepsLeft
au:
	*(*int64)(unsafe.Add(a, uint32(amk+16))) = -541165879296
	qi = 1
dY:
	m.G0 = cA + 112
	if qi == 0 {
		goto nK
	}
	bui = int64(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	F4 = bui | -515396075520
	F5 = G
nL:
	amq = 0
	*(*int32)(unsafe.Add(a, uint32(Ca))) = amq
	bjE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bjF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(bjE))) = bjF
	bjG = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(ama))) = bjG
	bjH = *(*int32)(unsafe.Add(a, uint32(bh)+112))
	*(*int32)(unsafe.Add(a, uint32(bjH)+60)) = bi5
	if qi == amq {
		goto nM
	}
	if uint32(g) <= uint32(b+3) {
		n = d
		o = F4
		goto c
	}
	bjI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = bjI
	p = F4
	G = F5
	goto a
is:
	big = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	alJ = 3
	bub = *(*int64)(unsafe.Add(a, uint32(e+big<<(uint(alJ)%32))))
	bih = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	buc = *(*int64)(unsafe.Add(a, uint32(e+bih<<(uint(alJ)%32))))
	alK = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = alK
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	alL = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bii = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	BZ = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	alM = 8
	*(*int64)(unsafe.Add(a, uint32(BZ-alM))) = 4294967296
	B0 = 12
	qa = BZ - B0
	*(*int32)(unsafe.Add(a, uint32(qa))) = bii + 48
	*(*int32)(unsafe.Add(a, uint32(alL))) = qa
	alN = 16
	alO = BZ - alN
	*(*int32)(unsafe.Add(a, uint32(alO))) = B0
	bij = *(*int32)(unsafe.Add(a, uint32(aB)+132))
	*(*int32)(unsafe.Add(a, uint32(bij)+36)) = qa
	alP = *(*int32)(unsafe.Add(a, uint32(aB)+112))
	bik = *(*int32)(unsafe.Add(a, uint32(alP)+60))
	*(*int32)(unsafe.Add(a, uint32(alP)+60)) = alO
	bil = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = d + alN
	alQ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(alQ)+124)) = uint32(buc)
	*(*uint32)(unsafe.Add(a, uint32(d)+24)) = uint32(bub)
	alR = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(alR)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aB + B0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bil
	qb = alQ + 124
	kt = alR + alM
	alS = 0
	bim = m.G0
	aC = bim - 112
	m.G0 = aC
	bin = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1144)))
	if bin == alK {
		goto nN
	}
	alV = *(*int32)(unsafe.Add(a, uint32(J)))
	bip = int32(*(*uint8)(unsafe.Add(a, uint32(alV+32))))
	if bip&10 == 0 {
		alY = alS
		goto dZ
	}
	alW = *(*int32)(unsafe.Add(a, uint32(alV+16)))
	biq = *(*int32)(unsafe.Add(a, uint32(qb)))
	bir = *(*int32)(unsafe.Add(a, uint32(biq)+4))
	if uint32(alW) <= uint32(bir) {
		alY = alW
		goto dZ
	}
	*(*int64)(unsafe.Add(a, uint32(kt))) = -532575944704
	alX = *(*int32)(unsafe.Add(a, uint32(J)))
	auj = *(*int64)(unsafe.Add(a, uint32(alX+16)))
	if uint64(auj) < 18446743571198377984 {
		goto av
	}
	ku = base.I32_wrap_i64(auj)
	qc = ku & -1048576
	bis = *(*int32)(unsafe.Add(a, uint32(qc)))
	if bis != 0 {
		goto av
	}
	B3 = *(*int32)(unsafe.Add(a, uint32(qc)+32))
	bit = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B3)+8))))
	if bit == 0 {
		goto av
	}
	biu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qc+int32(uint32(ku)>>6)&16380-192)))))
	if int32(uint32(biu)>>(uint(int32(uint32(ku)>>3))%32))&1 != 0 {
		goto av
	}
	biv = int32(*(*uint8)(unsafe.Add(a, uint32(B3)+16)))
	if biv == 1 {
		goto nO
	}
nP:
	biA = *(*int32)(unsafe.Add(a, uint32(B3)+4))
	biB = int32(*(*uint8)(unsafe.Add(a, uint32(ku&-4096)+4)))
	biC = *(*int32)(unsafe.Add(a, uint32(biB<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, biA, ku, biC)
	a = m.M
	c = m.StepsLeft
av:
	*(*int64)(unsafe.Add(a, uint32(alX+16))) = -541165879296
	gT = 1
aU:
	m.G0 = aC + 112
	if gT == 0 {
		goto nQ
	}
	bue = *(*int64)(unsafe.Add(a, uint32(kt)))
	F2 = bue
	F3 = G
nR:
	*(*int64)(unsafe.Add(a, uint32(kt))) = -523986010112
	al7 = 0
	*(*int32)(unsafe.Add(a, uint32(qb))) = al7
	biW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	biX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(biW))) = biX
	biY = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(alL))) = biY
	biZ = *(*int32)(unsafe.Add(a, uint32(aB)+112))
	*(*int32)(unsafe.Add(a, uint32(biZ)+60)) = bik
	if gT == al7 {
		goto nS
	}
	if uint32(g) <= uint32(b+3) {
		n = d
		o = F2
		goto c
	}
	bi0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = bi0
	p = F2
	G = F3
	goto a
ir:
	bh5 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	alz = 3
	bt8 = *(*int64)(unsafe.Add(a, uint32(e+bh5<<(uint(alz)%32))))
	bh6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bt9 = *(*int64)(unsafe.Add(a, uint32(e+bh6<<(uint(alz)%32))))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	eu = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	alA = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bh7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	BX = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(BX-8))) = 4294967296
	BY = 12
	p9 = BX - BY
	*(*int32)(unsafe.Add(a, uint32(p9))) = bh7 + 48
	*(*int32)(unsafe.Add(a, uint32(alA))) = p9
	alB = 16
	alC = BX - alB
	*(*int32)(unsafe.Add(a, uint32(alC))) = BY
	bh8 = *(*int32)(unsafe.Add(a, uint32(eu)+132))
	*(*int32)(unsafe.Add(a, uint32(bh8)+36)) = p9
	alD = *(*int32)(unsafe.Add(a, uint32(eu)+112))
	bh9 = *(*int32)(unsafe.Add(a, uint32(alD)+60))
	*(*int32)(unsafe.Add(a, uint32(alD)+60)) = alC
	bia = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	*(*int32)(unsafe.Add(a, uint32(eu)+12)) = d + alB
	alE = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(alE)+124)) = uint32(bt9)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eu + BY
	*(*uint32)(unsafe.Add(a, uint32(d)+24)) = uint32(bt8)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bia
	alF = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(alF)
	alG = alE + 124
	m.StepsLeft = c - 1
	alH = Fn2323(m, eu, J, alG, d+68)
	a = m.M
	c = m.StepsLeft
	if alH == alF {
		goto nT
	}
	bua = int64(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	F0 = bua | -515396075520
	F1 = G
nU:
	alI = 0
	*(*int32)(unsafe.Add(a, uint32(alG))) = alI
	bib = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bic = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(bib))) = bic
	bid = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(alA))) = bid
	bie = *(*int32)(unsafe.Add(a, uint32(eu)+112))
	*(*int32)(unsafe.Add(a, uint32(bie)+60)) = bh9
	if alH == alI {
		goto nV
	}
	if uint32(g) <= uint32(b+2) {
		n = d
		o = F0
		goto c
	}
	bif = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = bif
	p = F0
	G = F1
	goto a
iq:
	bh3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bt7 = int64(*(*uint32)(unsafe.Add(a, uint32(bh3)+176)))
	aui = bt7 | -541165879296
	if uint32(g) <= uint32(b) {
		n = d
		o = aui
		goto c
	}
	bh4 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	b = b + 2
	f = bh4
	p = aui
	goto a
ip:
	bhF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	BP = 3
	alc = *(*int32)(unsafe.Add(a, uint32(e+bhF<<(uint(BP)%32))))
	bhG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bt2 = *(*int64)(unsafe.Add(a, uint32(e+bhG<<(uint(BP)%32))))
	bhH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bt3 = *(*int64)(unsafe.Add(a, uint32(e+bhH<<(uint(BP)%32))))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	R = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	BQ = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bhI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	BR = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(BR-8))) = 4294967296
	ald = 12
	kp = BR - ald
	*(*int32)(unsafe.Add(a, uint32(kp))) = bhI + 48
	*(*int32)(unsafe.Add(a, uint32(BQ))) = kp
	ale = BR - 16
	*(*int32)(unsafe.Add(a, uint32(ale))) = ald
	bhJ = *(*int32)(unsafe.Add(a, uint32(R)+132))
	*(*int32)(unsafe.Add(a, uint32(bhJ)+36)) = kp
	alf = *(*int32)(unsafe.Add(a, uint32(R)+112))
	alg = *(*int32)(unsafe.Add(a, uint32(alf)+60))
	*(*int32)(unsafe.Add(a, uint32(alf)+60)) = ale
	alh = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(alh)+88)) = uint32(bt3)
	ali = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(ali)+124)) = uint32(bt2)
	kq = alh + 88
	kr = ali + 124
	if f&65535 == 33 {
		goto nW
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	bhT = m.G0
	cz = bhT - 112
	m.G0 = cz
	bhU = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1144)))
	if bhU == 1 {
		goto nX
	}
	*(*int64)(unsafe.Add(a, uint32(cz)+24)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(cz)+12)) = 0
	als = cz + 32
	*(*int32)(unsafe.Add(a, uint32(cz)+20)) = als
	m.StepsLeft = c - 1
	BW = Fn2319(m, R, kq, kr, alc, cz+12)
	a = m.M
	c = m.StepsLeft
	if BW != -1 {
		goto nY
	}
nZ:
	alv = *(*int32)(unsafe.Add(a, uint32(cz)+20))
	if als != alv {
		goto n0
	}
n1:
	alw = base.B2i32(BW != -1)
n2:
	m.G0 = cz + 112
	if alw == 0 {
		goto n3
	}
	bt6 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	FZ = bt6 | -541165879296
n4:
	alx = 0
	*(*int32)(unsafe.Add(a, uint32(kr))) = alx
	*(*int32)(unsafe.Add(a, uint32(kq))) = alx
	bhY = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(BQ))) = bhY
	bhZ = *(*int32)(unsafe.Add(a, uint32(R)+112))
	*(*int32)(unsafe.Add(a, uint32(bhZ)+60)) = alg
	if uint32(g) <= uint32(b+4) {
		n = d
		o = FZ
		goto c
	}
	bh0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	b = b + 6
	f = bh0
	p = FZ
	goto a
kK:
	bhv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	akW = bhv << 24
	bhw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	akX = bhw << 16
	bhx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	akY = bhx << 8
	BJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	et = akW | (akX | (akY | BJ))
	bhy = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f&65535 == 259 {
		goto n5
	}
	akZ = 0
n6:
	bhC = *(*int32)(unsafe.Add(a, uint32(e+bhy<<3)))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	BK = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bhD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	kn = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(kn-8))) = 4294967296
	ak0 = 12
	ko = kn - ak0
	*(*int32)(unsafe.Add(a, uint32(ko))) = bhD + 48
	*(*int32)(unsafe.Add(a, uint32(BK))) = ko
	gS = kn - 16
	*(*int32)(unsafe.Add(a, uint32(gS))) = ak0
	bhE = *(*int32)(unsafe.Add(a, uint32(aU)+132))
	*(*int32)(unsafe.Add(a, uint32(bhE)+36)) = ko
	ak1 = *(*int32)(unsafe.Add(a, uint32(aU)+112))
	ak2 = *(*int32)(unsafe.Add(a, uint32(ak1)+60))
	*(*int32)(unsafe.Add(a, uint32(ak1)+60)) = gS
	if et == 0 {
		gU = gS
		goto bY
	}
	ak3 = 3
	BL = BJ & ak3
	ak4 = akW + akX + akY + BJ
	if uint32(ak4-1) < uint32(ak3) {
		goto n7
	}
	ak5 = 0
	BM = ak5
	BN = -32
	ak6 = ak5
n8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p6 = gS + BN
	ak7 = 24
	p7 = kn + BM
	btY = *(*int64)(unsafe.Add(a, uint32(p7)))
	*(*int64)(unsafe.Add(a, uint32(p6+ak7))) = btY
	ak8 = 16
	ak9 = 8
	btZ = *(*int64)(unsafe.Add(a, uint32(p7+ak9)))
	*(*int64)(unsafe.Add(a, uint32(p6+ak8))) = btZ
	bt0 = *(*int64)(unsafe.Add(a, uint32(p7+ak8)))
	*(*int64)(unsafe.Add(a, uint32(p6+ak9))) = bt0
	bt1 = *(*int64)(unsafe.Add(a, uint32(p7+ak7)))
	*(*int64)(unsafe.Add(a, uint32(p6))) = bt1
	ala = 32
	alb = BM + ala
	BO = ak6 + 4
	if ak4-BL != BO {
		BM = alb
		BN = BN - ala
		ak6 = BO
		goto n8
	}
	goto m9
k0:
	akS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(akS) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	bhs = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	akT = 3
	bht = *(*int32)(unsafe.Add(a, uint32(e+bhs<<(uint(akT)%32))))
	btX = int64(*(*uint32)(unsafe.Add(a, uint32(bht+16))))
	akU = akS << (uint(akT) % 32)
	*(*int64)(unsafe.Add(a, uint32(q+akU))) = -498216206336
	*(*int64)(unsafe.Add(a, uint32(akU+e))) = btX
	akV = b + 2
	if uint32(g) <= uint32(akV) {
		b = akV
		f = 465
		goto a
	}
	bhu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = bhu
	goto a
kZ:
	akO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(akO) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	bho = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	akP = 3
	bhp = *(*int32)(unsafe.Add(a, uint32(e+bho<<(uint(akP)%32))))
	bhq = *(*int32)(unsafe.Add(a, uint32(bhp+24)))
	akQ = akO << (uint(akP) % 32)
	*(*int64)(unsafe.Add(a, uint32(q+akQ))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(akQ+e))) = base.I64_extend_i32_u(bhq >> 1)
	akR = b + 2
	if uint32(g) <= uint32(akR) {
		b = akR
		f = 465
		goto a
	}
	bhr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = bhr
	goto a
iy:
	bhe = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	BD = *(*int32)(unsafe.Add(a, uint32(e+bhe<<3)))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	kl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	BE = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bhf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	BF = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(BF-8))) = 4294967296
	akE = 12
	km = BF - akE
	*(*int32)(unsafe.Add(a, uint32(km))) = bhf + 48
	*(*int32)(unsafe.Add(a, uint32(BE))) = km
	akF = 16
	akG = BF - akF
	*(*int32)(unsafe.Add(a, uint32(akG))) = akE
	bhg = *(*int32)(unsafe.Add(a, uint32(kl)+132))
	*(*int32)(unsafe.Add(a, uint32(bhg)+36)) = km
	akH = *(*int32)(unsafe.Add(a, uint32(kl)+112))
	akI = *(*int32)(unsafe.Add(a, uint32(akH)+60))
	*(*int32)(unsafe.Add(a, uint32(akH)+60)) = akG
	akJ = *(*int32)(unsafe.Add(a, uint32(BD)))
	if akJ&akF == 0 {
		goto n9
	}
	p2 = BD
	BH = akJ
oa:
	bhi = *(*int32)(unsafe.Add(a, uint32(p2)+8))
	if BH&64 != 0 {
		goto ob
	}
	BI = bhi
oc:
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+4))
	if BH&1024 != 0 {
		goto od
	}
	akM = -1
	if p3 == 0 {
		gR = akM
		goto aw
	}
	p5 = 0
oe:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bhk = int32(*(*uint16)(unsafe.Add(a, uint32(p5+BI))))
	if bhk == 36 {
		goto of
	}
	akN = p5 + 2
	if p3<<1 != akN {
		p5 = akN
		goto oe
	}
	gR = akM
aw:
	bhl = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(BE))) = bhl
	bhm = *(*int32)(unsafe.Add(a, uint32(kl)+112))
	*(*int32)(unsafe.Add(a, uint32(bhm)+60)) = akI
	auh = base.I64_extend_i32_u(gR) | -541165879296
	if uint32(g) <= uint32(b+1) {
		n = d
		o = auh
		goto c
	}
	bhn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = bhn
	p = auh
	goto a
lZ:
	bhc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	btW = int64(*(*uint32)(unsafe.Add(a, uint32(e+bhc<<3))))
	aug = btW | -541165879296
	if uint32(g) <= uint32(b+1) {
		n = d
		o = aug
		goto c
	}
	bhd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = bhd
	p = aug
	goto a
kG:
	akz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(akz) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	akA = 3
	akB = akz << (uint(akA) % 32)
	bg7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bg8 = *(*int32)(unsafe.Add(a, uint32(bg7)+112))
	bg9 = *(*int32)(unsafe.Add(a, uint32(bg8)+uint32(_consts[2])))
	bha = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	btU = *(*int64)(unsafe.Add(a, uint32(e+bha<<(uint(akA)%32))))
	if btU == 0 {
		goto og
	}
	akC = 1876
oh:
	btV = int64(*(*uint32)(unsafe.Add(a, uint32(bg9+akC))))
	*(*int64)(unsafe.Add(a, uint32(e+akB))) = btV
	*(*int64)(unsafe.Add(a, uint32(akB+q))) = -489626271744
	akD = b + 2
	if uint32(g) <= uint32(akD) {
		b = akD
		f = 465
		goto a
	}
	bhb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = bhb
	goto a
kF:
	bgZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aks = *(*int32)(unsafe.Add(a, uint32(e+bgZ<<3)))
	if uint32(aks-37) < 4294967261 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	bg0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bg1 = *(*int32)(unsafe.Add(a, uint32(e+bg0<<3)))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	p1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	BB = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bg2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	BC = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(BC-8))) = 4294967296
	akt = 12
	kk = BC - akt
	*(*int32)(unsafe.Add(a, uint32(kk))) = bg2 + 48
	*(*int32)(unsafe.Add(a, uint32(BB))) = kk
	aku = BC - 16
	*(*int32)(unsafe.Add(a, uint32(aku))) = akt
	bg3 = *(*int32)(unsafe.Add(a, uint32(p1)+132))
	*(*int32)(unsafe.Add(a, uint32(bg3)+36)) = kk
	akv = *(*int32)(unsafe.Add(a, uint32(p1)+112))
	akw = *(*int32)(unsafe.Add(a, uint32(akv)+60))
	*(*int32)(unsafe.Add(a, uint32(akv)+60)) = aku
	akx = p1 + 112
	m.StepsLeft = c - 1
	aky = Fn1791(m, p1, bg1, aks)
	a = m.M
	c = m.StepsLeft
	if aky == 0 {
		goto oi
	}
	bg4 = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(BB))) = bg4
	bg5 = *(*int32)(unsafe.Add(a, uint32(akx)))
	*(*int32)(unsafe.Add(a, uint32(bg5)+60)) = akw
	auf = base.I64_extend_i32_u(aky) | -489626271744
	if uint32(g) <= uint32(b+2) {
		n = d
		o = auf
		goto c
	}
	bg6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = bg6
	p = auf
	goto a
kE:
	akg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(akg) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	bgM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	akh = bgM << 3
	btS = *(*int64)(unsafe.Add(a, uint32(q+akh)))
	btT = *(*int64)(unsafe.Add(a, uint32(akh+e)))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	gP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Bx = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bgN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	By = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(By-8))) = 4294967296
	aki = 12
	ki = By - aki
	*(*int32)(unsafe.Add(a, uint32(ki))) = bgN + 48
	*(*int32)(unsafe.Add(a, uint32(Bx))) = ki
	akj = By - 16
	*(*int32)(unsafe.Add(a, uint32(akj))) = aki
	bgO = *(*int32)(unsafe.Add(a, uint32(gP)+132))
	*(*int32)(unsafe.Add(a, uint32(bgO)+36)) = ki
	akk = *(*int32)(unsafe.Add(a, uint32(gP)+112))
	akl = *(*int32)(unsafe.Add(a, uint32(akk)+60))
	*(*int32)(unsafe.Add(a, uint32(akk)+60)) = akj
	akm = gP + 112
	FY = btS | btT
	if uint64(FY) < 18446743528248705024 {
		goto oj
	}
	bZ = base.F64_convert_i32_s(base.I32_wrap_i64(FY))
ok:
	Bz = 0
	bgP = m.G0
	bg = bgP - 48
	m.G0 = bg
	if base.B2i32(base.F64_ge(bZ, float64(-2.147483648e+09)) == Bz)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(bZ)&9223372036854775807))|(base.B2i32(base.F64_le(bZ, float64(2.147483647e+09)) == Bz)|base.F64_ne(bZ, base.F64_trunc(bZ))) == Bz {
		goto ol
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+88))
	akn = *(*int32)(unsafe.Add(a, uint32(gQ)+892))
	if akn == 0 {
		goto d0
	}
	bgR = *(*int32)(unsafe.Add(a, uint32(gQ)+888))
	if bgR != 10 {
		goto d0
	}
	bu8 = *(*float64)(unsafe.Add(a, uint32(gQ)+880))
	if base.F64_eq(bZ, bu8) != 0 {
		kj = akn
		goto b5
	}
d0:
	q4 = 0
	*(*int64)(unsafe.Add(a, uint32(bg)+24)) = q4
	*(*int64)(unsafe.Add(a, uint32(bg)+16)) = q4
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = q4
	*(*int64)(unsafe.Add(a, uint32(bg))) = q4
	ako = 0
	bgS = base.AtomicLoad32_8u(m, int32(25959620), ako)
	if bgS&1 != 0 {
		goto d1
	}
	m.StepsLeft = c - 1
	bgT = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if bgT == 0 {
		goto d1
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = 6
	*(*int64)(unsafe.Add(a, _consts[5])) = 94489280506
	bgU = 101
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(bgU)
	*(*int32)(unsafe.Add(a, _consts[7])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[8])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[9])) = 9
	*(*int32)(unsafe.Add(a, _consts[10])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
d1:
	*(*int64)(unsafe.Add(a, uint32(bg)+40)) = 32
	*(*int32)(unsafe.Add(a, uint32(bg)+36)) = bg
	m.StepsLeft = c - 1
	Fn10886(m, bZ, bg+36)
	a = m.M
	c = m.StepsLeft
	akp = *(*int32)(unsafe.Add(a, uint32(bg)+44))
	bgV = *(*int32)(unsafe.Add(a, uint32(bg)+36))
	akq = 0
	*(*uint8)(unsafe.Add(a, uint32(akp+bgV))) = uint8(akq)
	m.StepsLeft = c - 1
	BA = Fn5982(m, gP, bg, akp)
	a = m.M
	c = m.StepsLeft
	if BA == akq {
		kj = ako
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(gQ)+892)) = BA
	*(*float64)(unsafe.Add(a, uint32(gQ)+880)) = bZ
	*(*int32)(unsafe.Add(a, uint32(gQ)+888)) = 10
	kj = BA
b5:
	m.G0 = bg + 48
	if kj == 0 {
		qs = Bx
		qt = ki
		qu = akl
		qv = akm
		goto aT
	}
	akr = akg << 3
	*(*int64)(unsafe.Add(a, uint32(q+akr))) = -489626271744
	*(*int64)(unsafe.Add(a, uint32(akr+e))) = base.I64_extend_i32_u(kj)
	bgW = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(Bx))) = bgW
	bgX = *(*int32)(unsafe.Add(a, uint32(akm)))
	*(*int32)(unsafe.Add(a, uint32(bgX)+60)) = akl
	if uint32(g) <= uint32(b+2) {
		n = d
		o = p
		goto c
	}
	bgY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = bgY
	goto a
jP:
	bgj = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	bgk = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aj0 = *(*int32)(unsafe.Add(a, uint32(l2+bgj+bgk<<2)))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aj1 = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bgl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Bs = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(Bs-8))) = 4294967296
	Bt = 12
	pZ = Bs - Bt
	*(*int32)(unsafe.Add(a, uint32(pZ))) = bgl + 48
	*(*int32)(unsafe.Add(a, uint32(aj1))) = pZ
	Bu = 16
	aj2 = Bs - Bu
	*(*int32)(unsafe.Add(a, uint32(aj2))) = Bt
	bgm = *(*int32)(unsafe.Add(a, uint32(aT)+132))
	*(*int32)(unsafe.Add(a, uint32(bgm)+36)) = pZ
	aj3 = *(*int32)(unsafe.Add(a, uint32(aT)+112))
	bgn = *(*int32)(unsafe.Add(a, uint32(aj3)+60))
	*(*int32)(unsafe.Add(a, uint32(aj3)+60)) = aj2
	aj4 = aT + Bt
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aj4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj0
	bgo = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aj5 = d + 4
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = aj5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bgo
	bgp = *(*int32)(unsafe.Add(a, uint32(aj0)))
	bgq = *(*int32)(unsafe.Add(a, uint32(bgp)))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aj4
	bgr = *(*int32)(unsafe.Add(a, uint32(bgq)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bgr
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = d + 68
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aj5
	aj6 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aj6
	bgs = 9
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(bgs)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	Bv = d + Bu
	bgt = m.G0
	cy = bgt - Bu
	m.G0 = cy
	Bw = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if Bw == aj6 {
		goto d2
	}
	bgu = *(*int32)(unsafe.Add(a, uint32(aT)+88))
	bgv = *(*int32)(unsafe.Add(a, uint32(bgu)+72))
	bgw = *(*int32)(unsafe.Add(a, uint32(bgv+56)))
	bgx = *(*int32)(unsafe.Add(a, uint32(bgw)+12))
	if Bw != bgx {
		goto d2
	}
	m.StepsLeft = c - 1
	bgy = Fn5435(m, aT, Bv)
	a = m.M
	c = m.StepsLeft
	p0 = bgy
om:
	m.G0 = cy + 16
	bgF = *(*int32)(unsafe.Add(a, uint32(d)+68))
	bgG = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(bgF))) = bgG
	if p0 == 0 {
		goto on
	}
	FW = base.I64_extend_i32_u(p0) | -498216206336
	FX = G
oo:
	bgH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bgI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(bgH))) = bgI
	bgJ = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(aj1))) = bgJ
	bgK = *(*int32)(unsafe.Add(a, uint32(aT)+112))
	*(*int32)(unsafe.Add(a, uint32(bgK)+60)) = bgn
	if p0 == 0 {
		goto op
	}
	if uint32(g) <= uint32(b+1) {
		n = d
		o = FW
		goto c
	}
	bgL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = bgL
	p = FW
	G = FX
	goto a
jx:
	bf7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	btQ = *(*int64)(unsafe.Add(a, uint32(e+bf7<<3)))
	ajU = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = ajU
	dz = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Bq = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bf8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Br = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(Br-8))) = 4294967296
	ajV = 12
	kg = Br - ajV
	*(*int32)(unsafe.Add(a, uint32(kg))) = bf8 + 48
	*(*int32)(unsafe.Add(a, uint32(Bq))) = kg
	ajW = Br - 16
	*(*int32)(unsafe.Add(a, uint32(ajW))) = ajV
	bf9 = *(*int32)(unsafe.Add(a, uint32(dz)+132))
	*(*int32)(unsafe.Add(a, uint32(bf9)+36)) = kg
	ajX = *(*int32)(unsafe.Add(a, uint32(dz)+112))
	ajY = *(*int32)(unsafe.Add(a, uint32(ajX)+60))
	*(*int32)(unsafe.Add(a, uint32(ajX)+60)) = ajW
	pY = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(pY)+88)) = uint32(btQ)
	bga = *(*int32)(unsafe.Add(a, uint32(dz)+56))
	*(*int32)(unsafe.Add(a, uint32(dz)+56)) = lq
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dz + 56
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25362028
	auc = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = auc
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = auc
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bga
	btR = int64(*(*uint32)(unsafe.Add(a, uint32(pY)+88)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = btR | -498216206336
	m.StepsLeft = c - 1
	bgb = Fn1830(m, dz, ajU, lr)
	a = m.M
	c = m.StepsLeft
	aud = int64(*(*uint32)(unsafe.Add(a, uint32(d)+32)))
	bgc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bgd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(bgc))) = bgd
	if aud != 0 {
		goto oq
	}
	ajZ = 0
or:
	if ajZ == 0 {
		goto os
	}
	*(*int32)(unsafe.Add(a, uint32(pY)+88)) = 0
	bgg = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(Bq))) = bgg
	bgh = *(*int32)(unsafe.Add(a, uint32(dz)+112))
	*(*int32)(unsafe.Add(a, uint32(bgh)+60)) = ajY
	aue = aud | -498216206336
	if uint32(g) <= uint32(b+2) {
		n = d
		o = aue
		goto c
	}
	bgi = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = bgi
	p = aue
	goto a
kC:
	bfz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ajB = 3
	ajC = bfz << (uint(ajB) % 32)
	btM = *(*int64)(unsafe.Add(a, uint32(q+ajC)))
	btN = *(*int64)(unsafe.Add(a, uint32(ajC+e)))
	bfA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	btO = *(*int64)(unsafe.Add(a, uint32(e+bfA<<(uint(ajB)%32))))
	bfB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ajD = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = ajD
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Bl = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bfC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Bm = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	ajE = 8
	*(*int64)(unsafe.Add(a, uint32(Bm-ajE))) = 4294967296
	ajF = 12
	ke = Bm - ajF
	*(*int32)(unsafe.Add(a, uint32(ke))) = bfC + 48
	*(*int32)(unsafe.Add(a, uint32(Bl))) = ke
	ajG = 16
	ajH = Bm - ajG
	*(*int32)(unsafe.Add(a, uint32(ajH))) = ajF
	bfD = *(*int32)(unsafe.Add(a, uint32(aS)+132))
	*(*int32)(unsafe.Add(a, uint32(bfD)+36)) = ke
	ajI = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	ajJ = *(*int32)(unsafe.Add(a, uint32(ajI)+60))
	*(*int32)(unsafe.Add(a, uint32(ajI)+60)) = ajH
	Bn = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(Bn)+88)) = uint32(btO)
	ajK = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(ajK)+8)) = btM | btN
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = -1
	kf = Bn + 88
	Bo = ajK + ajE
	bfE = *(*int32)(unsafe.Add(a, uint32(Bn)+88))
	bfF = *(*int32)(unsafe.Add(a, uint32(bfE)+12))
	bfG = int32(*(*uint8)(unsafe.Add(a, uint32(bfF-ajG))))
	if bfG&2 == 0 {
		goto ot
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 9
	ajQ = ajD
ou:
	ajR = aS + 48
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ajR
	ajS = *(*int32)(unsafe.Add(a, uint32(aS)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ajS
	bfZ = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	bf0 = *(*int32)(unsafe.Add(a, uint32(bfZ)+uint32(_consts[2])))
	bf1 = *(*int32)(unsafe.Add(a, uint32(bf0)+1004))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bf1
	*(*int32)(unsafe.Add(a, uint32(aS)+48)) = d + 16
	if ajQ != 0 {
		goto ov
	}
	ajT = 0
ow:
	if ajT == 0 {
		goto ox
	}
	m.StepsLeft = c - 1
	bf2 = Fn1070(m, d+68, aS, kf, J)
	a = m.M
	c = m.StepsLeft
	bf3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bf4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(bf3))) = bf4
	if bf2 != 0 {
		goto dK
	}
oy:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	*(*int64)(unsafe.Add(a, uint32(Bo))) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(kf))) = 0
	bf5 = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(Bl))) = bf5
	bf6 = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	*(*int32)(unsafe.Add(a, uint32(bf6)+60)) = ajJ
	n = d
	o = -506806140916
	goto c
jw:
	bfm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ajs = 3
	btI = *(*int64)(unsafe.Add(a, uint32(e+bfm<<(uint(ajs)%32))))
	bfn = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	btJ = *(*int64)(unsafe.Add(a, uint32(e+bfn<<(uint(ajs)%32))))
	ajt = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = ajt
	dy = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Bj = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bfo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Bk = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(Bk-8))) = 4294967296
	aju = 12
	kd = Bk - aju
	*(*int32)(unsafe.Add(a, uint32(kd))) = bfo + 48
	*(*int32)(unsafe.Add(a, uint32(Bj))) = kd
	ajv = Bk - 16
	*(*int32)(unsafe.Add(a, uint32(ajv))) = aju
	bfp = *(*int32)(unsafe.Add(a, uint32(dy)+132))
	*(*int32)(unsafe.Add(a, uint32(bfp)+36)) = kd
	ajw = *(*int32)(unsafe.Add(a, uint32(dy)+112))
	ajx = *(*int32)(unsafe.Add(a, uint32(ajw)+60))
	*(*int32)(unsafe.Add(a, uint32(ajw)+60)) = ajv
	pU = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(pU)+88)) = uint32(btJ)
	pV = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(pV)+124)) = uint32(btI)
	bfq = *(*int32)(unsafe.Add(a, uint32(dy)+56))
	*(*int32)(unsafe.Add(a, uint32(dy)+56)) = lq
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dy + 56
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25362028
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bfq
	btK = int64(*(*uint32)(unsafe.Add(a, uint32(pU)+88)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = btK | -498216206336
	btL = int64(*(*uint32)(unsafe.Add(a, uint32(pV)+124)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = btL | -489626271744
	m.StepsLeft = c - 1
	bfr = Fn1157(m, dy, ajt, lr)
	a = m.M
	c = m.StepsLeft
	aua = int64(*(*uint32)(unsafe.Add(a, uint32(d)+32)))
	bfs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bft = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(bfs))) = bft
	if aua != 0 {
		goto oz
	}
	ajy = 0
oA:
	if ajy == 0 {
		goto oB
	}
	ajA = 0
	*(*int32)(unsafe.Add(a, uint32(pV)+124)) = ajA
	*(*int32)(unsafe.Add(a, uint32(pU)+88)) = ajA
	bfw = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(Bj))) = bfw
	bfx = *(*int32)(unsafe.Add(a, uint32(dy)+112))
	*(*int32)(unsafe.Add(a, uint32(bfx)+60)) = ajx
	aub = aua | -489626271744
	if uint32(g) <= uint32(b+2) {
		n = d
		o = aub
		goto c
	}
	bfy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = bfy
	p = aub
	goto a
jm:
	bcE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	du = *(*int32)(unsafe.Add(a, uint32(e+bcE<<3)))
	bcF = *(*int32)(unsafe.Add(a, uint32(du)))
	bcG = int32(*(*uint8)(unsafe.Add(a, uint32(bcF)+4)))
	if bcG&16 == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	bcH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bcI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ag5 = bcI << 3
	btE = *(*int64)(unsafe.Add(a, uint32(q+ag5)))
	btF = *(*int64)(unsafe.Add(a, uint32(ag5+e)))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = btE | btF
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	z3 = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bcJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z4 = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(z4-8))) = 4294967296
	ag6 = 12
	j0 = z4 - ag6
	*(*int32)(unsafe.Add(a, uint32(j0))) = bcJ + 48
	*(*int32)(unsafe.Add(a, uint32(z3))) = j0
	ag7 = z4 - 16
	*(*int32)(unsafe.Add(a, uint32(ag7))) = ag6
	bcK = *(*int32)(unsafe.Add(a, uint32(s)+132))
	*(*int32)(unsafe.Add(a, uint32(bcK)+36)) = j0
	ag8 = *(*int32)(unsafe.Add(a, uint32(s)+112))
	ag9 = *(*int32)(unsafe.Add(a, uint32(ag8)+60))
	*(*int32)(unsafe.Add(a, uint32(ag8)+60)) = ag7
	if bcH != 0 {
		goto oC
	}
	bL = 0
	bd3 = m.G0
	aig = 16
	cu = bd3 - aig
	m.G0 = cu
	AG = d + aig
	bD = *(*int64)(unsafe.Add(a, uint32(AG)))
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = 2
	at7 = bD & -4294967296
	if at7 != -489626271744 {
		goto oD
	}
	AH = base.I32_wrap_i64(bD)
	aih = *(*int32)(unsafe.Add(a, uint32(AH)))
	if aih&8 == 0 {
		goto oE
	}
	j7 = aih
	gM = AH
oF:
	if j7&512 == 0 {
		A = gM
		goto aV
	}
	if j7&2048 != 0 {
		by = bL
		goto j
	}
	bd5 = *(*int32)(unsafe.Add(a, uint32(gM)+8))
	if j7&64 != 0 {
		goto oG
	}
	er = bd5
oH:
	pJ = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	if j7&1024 == 0 {
		goto oI
	}
	if uint32(pJ) < 2 {
		by = bL
		goto j
	}
	bd6 = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	aii = (bd6 - 48) & 255
	AJ = er + 1
oJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bd7 = int32(*(*uint8)(unsafe.Add(a, uint32(AJ))))
	aij = aii*10 + (bd7-48)&255
	aik = AJ + 1
	if uint32(aik) < uint32(er+pJ) {
		aii = aij
		AJ = aik
		goto oJ
	}
	aiq = aij
oK:
	if aiq < 0 {
		A = gM
		goto aV
	}
	by = bL
j:
	m.G0 = cu + 16
	if by != 0 {
		goto dJ
	}
oL:
	bfk = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(z3))) = bfk
	bfl = *(*int32)(unsafe.Add(a, uint32(s)+112))
	*(*int32)(unsafe.Add(a, uint32(bfl)+60)) = ag9
	goto dz
jk:
	bb5 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	bb6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bb7 = *(*int32)(unsafe.Add(a, uint32(l2+bb5+bb6<<2)))
	bb8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	agN = 3
	agO = bb8 << (uint(agN) % 32)
	btB = *(*int64)(unsafe.Add(a, uint32(q+agO)))
	btC = *(*int64)(unsafe.Add(a, uint32(agO+e)))
	bb9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	btD = *(*int64)(unsafe.Add(a, uint32(e+bb9<<(uint(agN)%32))))
	bca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	bV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	agP = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bcb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z0 = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	agQ = 8
	*(*int64)(unsafe.Add(a, uint32(z0-agQ))) = 4294967296
	agR = 12
	px = z0 - agR
	*(*int32)(unsafe.Add(a, uint32(px))) = bcb + 48
	*(*int32)(unsafe.Add(a, uint32(agP))) = px
	agS = 16
	agT = z0 - agS
	*(*int32)(unsafe.Add(a, uint32(agT))) = agR
	bcc = *(*int32)(unsafe.Add(a, uint32(bV)+132))
	*(*int32)(unsafe.Add(a, uint32(bcc)+36)) = px
	agU = *(*int32)(unsafe.Add(a, uint32(bV)+112))
	bcd = *(*int32)(unsafe.Add(a, uint32(agU)+60))
	*(*int32)(unsafe.Add(a, uint32(agU)+60)) = agT
	agV = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(agV)+88)) = uint32(btD)
	agW = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(agW)+184)) = bb7
	agX = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(agX)+8)) = btB | btC
	jY = agW + 184
	py = agX + agQ
	agY = 0
	bce = m.G0
	ay = bce - 32
	m.G0 = ay
	dr = agV + 88
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	agZ = *(*int32)(unsafe.Add(a, uint32(ds)))
	bcf = int32(*(*uint8)(unsafe.Add(a, uint32(agZ)+4)))
	if bcf&agS == agY {
		dt = ds
		goto A
	}
	bcg = *(*int32)(unsafe.Add(a, uint32(agZ)))
	pz = *(*int32)(unsafe.Add(a, uint32(bcg)))
	if base.B2i32(25493792 <= uint32(pz))&base.B2i32(uint32(pz) < 25494656) != 0 {
		dt = ds
		goto A
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(pz)+8))
	if z1 != 0 {
		goto oM
	}
oN:
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+20))
	if pA != 0 {
		goto oO
	}
oP:
	z2 = 0
	*(*uint8)(unsafe.Add(a, uint32(ay)+16)) = uint8(z2)
	bcm = *(*int32)(unsafe.Add(a, uint32(jY)))
	m.StepsLeft = c - 1
	bcn = Fn4714(m, bV, dr, bcm, py, ay+16)
	a = m.M
	c = m.StepsLeft
	if bcn == z2 {
		pB = z2
		goto d3
	}
	bco = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+16)))
	if bco != 0 {
		pB = 1
		goto d3
	}
	bcp = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = bcp
A:
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = bV + 52
	bcq = *(*int32)(unsafe.Add(a, uint32(bV)+52))
	*(*int32)(unsafe.Add(a, uint32(bV)+52)) = ay + 16
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = bcq
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = base.I64_extend_i32_u(dt) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = -1
	ag0 = ay + 24
	bcr = *(*int32)(unsafe.Add(a, uint32(dr)))
	bcs = *(*int32)(unsafe.Add(a, uint32(bcr)))
	bct = *(*int32)(unsafe.Add(a, uint32(bcs)))
	bcu = *(*int32)(unsafe.Add(a, uint32(bct)))
	ag1 = *(*int32)(unsafe.Add(a, uint32(bcu)+20))
	if ag1 == 0 {
		goto d4
	}
	ag2 = *(*int32)(unsafe.Add(a, uint32(ag1)+16))
	if ag2 == 0 {
		goto d4
	}
	m.StepsLeft = c - 1
	bcv = m.T0[ag2].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, bV, dr, jY, py, ag0, ay+12)
	a = m.M
	c = m.StepsLeft
	if bcv != 0 {
		goto d5
	}
	jZ = 0
aW:
	bcz = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	bcA = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	*(*int32)(unsafe.Add(a, uint32(bcz))) = bcA
	pB = jZ
d3:
	m.G0 = ay + 32
	if pB == 0 {
		goto oQ
	}
	FV = G
oR:
	*(*int64)(unsafe.Add(a, uint32(py))) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(jY))) = 2
	ag4 = 0
	*(*int32)(unsafe.Add(a, uint32(dr))) = ag4
	bcB = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(agP))) = bcB
	bcC = *(*int32)(unsafe.Add(a, uint32(bV)+112))
	*(*int32)(unsafe.Add(a, uint32(bcC)+60)) = bcd
	if pB == ag4 {
		goto oS
	}
	if uint32(g) <= uint32(b+4) {
		n = d
		o = p
		goto c
	}
	bcD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	b = b + 6
	f = bcD
	G = FV
	goto a
jM:
	bbq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Q = *(*int32)(unsafe.Add(a, uint32(e+bbq<<3)))
	agu = Q + 24
	bbr = *(*int32)(unsafe.Add(a, uint32(agu)))
	if bbr != 0 {
		goto ax
	}
	gI = 0
	bbs = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	bbt = int32(*(*uint8)(unsafe.Add(a, uint32(bbs-16))))
	if bbt&8 != 0 {
		dp = gI
		goto B
	}
	atZ = *(*int64)(unsafe.Add(a, uint32(Q+16)))
	if atZ&-4294967296 == -515396075520 {
		dp = gI
		goto B
	}
	agv = base.I32_wrap_i64(atZ)
	if agv == 0 {
		dp = gI
		goto B
	}
	at0 = *(*int64)(unsafe.Add(a, uint32(agv+40)))
	if base.B2i32(at0&8 == 0) == 0 {
		goto oT
	}
	if at0&16 == 0 {
		dp = gI
		goto B
	}
	bbu = *(*int32)(unsafe.Add(a, uint32(Q+24)))
	if bbu != 0 {
		dp = gI
		goto B
	}
	bbv = *(*int32)(unsafe.Add(a, uint32(Q+32)))
	if bbv != 0 {
		dp = gI
		goto B
	}
	bbw = *(*int32)(unsafe.Add(a, uint32(Q+56)))
	if bbw != 0 {
		dp = 1
		goto B
	}
	bbx = *(*int32)(unsafe.Add(a, uint32(Q - -64)))
	dp = base.B2i32(bbx != 0)
B:
	agw = dp
oU:
	if agw != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	bby = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	bbz = int32(*(*uint8)(unsafe.Add(a, uint32(bby-16))))
	if bbz&8 == 0 {
		goto ax
	}
	agx = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	bbA = *(*int32)(unsafe.Add(a, uint32(agx)))
	bbB = *(*int32)(unsafe.Add(a, uint32(bbA)))
	bbC = *(*int32)(unsafe.Add(a, uint32(bbB)))
	if bbC != 25489056 {
		goto ax
	}
	bbD = *(*int32)(unsafe.Add(a, uint32(Q+48)))
	if bbD == 0 {
		goto ax
	}
	bbE = *(*int32)(unsafe.Add(a, uint32(agx+16)))
	bbF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bbE)+8))))
	bbG = *(*int32)(unsafe.Add(a, uint32(Q)))
	bbH = *(*int32)(unsafe.Add(a, uint32(bbG)))
	jV = *(*int32)(unsafe.Add(a, uint32(bbH)))
	if base.B2i32(uint32(jV) < 25493792)|base.B2i32(25494656 <= uint32(jV)) != 0 {
		goto oV
	}
	agy = 25494368
	if uint32(jV) < uint32(agy) {
		goto oW
	}
	agz = agy
oX:
	if uint32(jV) < 25494080 {
		goto oY
	}
	agA = agz
oZ:
	agB = base.I32_div_s(jV-agA, int32(24))
	if base.B2i32(14 < uint32(agB))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(agB)%32))&1 == 0) != 0 {
		goto o0
	}
ax:
	agC = *(*int32)(unsafe.Add(a, uint32(agu)))
	if agC != 0 {
		jX = agC
		goto aX
	}
	gJ = 0
	bbI = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	bbJ = int32(*(*uint8)(unsafe.Add(a, uint32(bbI-16))))
	if bbJ&8 != 0 {
		dq = gJ
		goto C
	}
	at1 = *(*int64)(unsafe.Add(a, uint32(Q+16)))
	if at1&-4294967296 == -515396075520 {
		dq = gJ
		goto C
	}
	agD = base.I32_wrap_i64(at1)
	if agD == 0 {
		dq = gJ
		goto C
	}
	at2 = *(*int64)(unsafe.Add(a, uint32(agD+40)))
	if base.B2i32(at2&8 == 0) == 0 {
		goto o1
	}
	if at2&16 == 0 {
		dq = gJ
		goto C
	}
	bbK = *(*int32)(unsafe.Add(a, uint32(Q+24)))
	if bbK != 0 {
		dq = gJ
		goto C
	}
	bbL = *(*int32)(unsafe.Add(a, uint32(Q+32)))
	if bbL != 0 {
		dq = gJ
		goto C
	}
	bbM = *(*int32)(unsafe.Add(a, uint32(Q+56)))
	if bbM != 0 {
		dq = 1
		goto C
	}
	bbN = *(*int32)(unsafe.Add(a, uint32(Q - -64)))
	dq = base.B2i32(bbN != 0)
C:
	agE = dq
o2:
	if agE != 0 {
		goto as
	}
	pw = 0
	bbO = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	bbP = int32(*(*uint8)(unsafe.Add(a, uint32(bbO-16))))
	if bbP&8 == pw {
		jX = pw
		goto aX
	}
	agF = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	bbQ = *(*int32)(unsafe.Add(a, uint32(agF)))
	bbR = *(*int32)(unsafe.Add(a, uint32(bbQ)))
	bbS = *(*int32)(unsafe.Add(a, uint32(bbR)))
	if bbS != 25489056 {
		jX = pw
		goto aX
	}
	bbT = *(*int32)(unsafe.Add(a, uint32(Q+48)))
	if bbT == 0 {
		jX = pw
		goto aX
	}
	bbU = *(*int32)(unsafe.Add(a, uint32(agF+16)))
	bbV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bbU)+8))))
	bbW = *(*int32)(unsafe.Add(a, uint32(Q+32)))
	bbX = *(*int32)(unsafe.Add(a, uint32(Q)))
	bbY = *(*int32)(unsafe.Add(a, uint32(bbX)))
	jW = *(*int32)(unsafe.Add(a, uint32(bbY)))
	if base.B2i32(uint32(jW) < 25493792)|base.B2i32(25494656 <= uint32(jW)) != 0 {
		goto o3
	}
	agG = 25494368
	if uint32(jW) < uint32(agG) {
		goto o4
	}
	agH = agG
o5:
	if uint32(jW) < 25494080 {
		goto o6
	}
	agI = agH
o7:
	zX = base.I32_div_s(jW-agI, int32(24))
	if base.B2i32(14 < uint32(zX))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(zX)%32))&1 == 0) != 0 {
		goto o8
	}
	bbZ = *(*int32)(unsafe.Add(a, uint32(zX<<2)+uint32(_consts[11])))
	agJ = bbZ
o9:
	bb0 = base.I32_div_u_s(bbV-bbW, agJ)
	jX = bb0
aX:
	bb1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	bb2 = *(*int32)(unsafe.Add(a, uint32(bb1)))
	zY = *(*int32)(unsafe.Add(a, uint32(bb2)))
	agK = 25494368
	if uint32(zY) < uint32(agK) {
		goto pa
	}
	agL = agK
pb:
	if uint32(zY) < 25494080 {
		goto pc
	}
	agM = agL
pd:
	zZ = base.I32_div_s(zY-agM, int32(24))
	if base.B2i32(14 < uint32(zZ))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(zZ)%32))&1 == 0) != 0 {
		goto nb
	}
	bb3 = *(*int32)(unsafe.Add(a, uint32(zZ<<2)+uint32(_consts[12])))
	at3 = base.I64_reinterpret_f64(base.F64_convert_i32_u(bb3 * jX))
	if uint32(g) <= uint32(b+1) {
		n = d
		o = at3
		goto c
	}
	bb4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = bb4
	p = at3
	goto a
jL:
	baL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	P = *(*int32)(unsafe.Add(a, uint32(e+baL<<3)))
	aga = P + 24
	baM = *(*int32)(unsafe.Add(a, uint32(aga)))
	if baM != 0 {
		goto ay
	}
	gG = 0
	baN = *(*int32)(unsafe.Add(a, uint32(P)+12))
	baO = int32(*(*uint8)(unsafe.Add(a, uint32(baN-16))))
	if baO&8 != 0 {
		dn = gG
		goto D
	}
	atU = *(*int64)(unsafe.Add(a, uint32(P+16)))
	if atU&-4294967296 == -515396075520 {
		dn = gG
		goto D
	}
	agb = base.I32_wrap_i64(atU)
	if agb == 0 {
		dn = gG
		goto D
	}
	atV = *(*int64)(unsafe.Add(a, uint32(agb+40)))
	if base.B2i32(atV&8 == 0) == 0 {
		goto pe
	}
	if atV&16 == 0 {
		dn = gG
		goto D
	}
	baP = *(*int32)(unsafe.Add(a, uint32(P+24)))
	if baP != 0 {
		dn = gG
		goto D
	}
	baQ = *(*int32)(unsafe.Add(a, uint32(P+32)))
	if baQ != 0 {
		dn = gG
		goto D
	}
	baR = *(*int32)(unsafe.Add(a, uint32(P+56)))
	if baR != 0 {
		dn = 1
		goto D
	}
	baS = *(*int32)(unsafe.Add(a, uint32(P - -64)))
	dn = base.B2i32(baS != 0)
D:
	agc = dn
pf:
	if agc != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	baT = *(*int32)(unsafe.Add(a, uint32(P)+12))
	baU = int32(*(*uint8)(unsafe.Add(a, uint32(baT-16))))
	if baU&8 == 0 {
		goto ay
	}
	agd = *(*int32)(unsafe.Add(a, uint32(P+16)))
	baV = *(*int32)(unsafe.Add(a, uint32(agd)))
	baW = *(*int32)(unsafe.Add(a, uint32(baV)))
	baX = *(*int32)(unsafe.Add(a, uint32(baW)))
	if baX != 25489056 {
		goto ay
	}
	baY = *(*int32)(unsafe.Add(a, uint32(P+48)))
	if baY == 0 {
		goto ay
	}
	baZ = *(*int32)(unsafe.Add(a, uint32(agd+16)))
	ba0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(baZ)+8))))
	ba1 = *(*int32)(unsafe.Add(a, uint32(P)))
	ba2 = *(*int32)(unsafe.Add(a, uint32(ba1)))
	jS = *(*int32)(unsafe.Add(a, uint32(ba2)))
	if base.B2i32(uint32(jS) < 25493792)|base.B2i32(25494656 <= uint32(jS)) != 0 {
		goto pg
	}
	age = 25494368
	if uint32(jS) < uint32(age) {
		goto ph
	}
	agf = age
pi:
	if uint32(jS) < 25494080 {
		goto pj
	}
	agg = agf
pk:
	agh = base.I32_div_s(jS-agg, int32(24))
	if base.B2i32(14 < uint32(agh))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(agh)%32))&1 == 0) != 0 {
		goto pl
	}
ay:
	agi = *(*int32)(unsafe.Add(a, uint32(aga)))
	if agi != 0 {
		jU = agi
		goto aY
	}
	gH = 0
	ba3 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ba4 = int32(*(*uint8)(unsafe.Add(a, uint32(ba3-16))))
	if ba4&8 != 0 {
		do = gH
		goto E
	}
	atW = *(*int64)(unsafe.Add(a, uint32(P+16)))
	if atW&-4294967296 == -515396075520 {
		do = gH
		goto E
	}
	agj = base.I32_wrap_i64(atW)
	if agj == 0 {
		do = gH
		goto E
	}
	atX = *(*int64)(unsafe.Add(a, uint32(agj+40)))
	if base.B2i32(atX&8 == 0) == 0 {
		goto pm
	}
	if atX&16 == 0 {
		do = gH
		goto E
	}
	ba5 = *(*int32)(unsafe.Add(a, uint32(P+24)))
	if ba5 != 0 {
		do = gH
		goto E
	}
	ba6 = *(*int32)(unsafe.Add(a, uint32(P+32)))
	if ba6 != 0 {
		do = gH
		goto E
	}
	ba7 = *(*int32)(unsafe.Add(a, uint32(P+56)))
	if ba7 != 0 {
		do = 1
		goto E
	}
	ba8 = *(*int32)(unsafe.Add(a, uint32(P - -64)))
	do = base.B2i32(ba8 != 0)
E:
	agk = do
pn:
	if agk != 0 {
		goto as
	}
	pv = 0
	ba9 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bba = int32(*(*uint8)(unsafe.Add(a, uint32(ba9-16))))
	if bba&8 == pv {
		jU = pv
		goto aY
	}
	agl = *(*int32)(unsafe.Add(a, uint32(P+16)))
	bbb = *(*int32)(unsafe.Add(a, uint32(agl)))
	bbc = *(*int32)(unsafe.Add(a, uint32(bbb)))
	bbd = *(*int32)(unsafe.Add(a, uint32(bbc)))
	if bbd != 25489056 {
		jU = pv
		goto aY
	}
	bbe = *(*int32)(unsafe.Add(a, uint32(P+48)))
	if bbe == 0 {
		jU = pv
		goto aY
	}
	bbf = *(*int32)(unsafe.Add(a, uint32(agl+16)))
	bbg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bbf)+8))))
	bbh = *(*int32)(unsafe.Add(a, uint32(P+32)))
	bbi = *(*int32)(unsafe.Add(a, uint32(P)))
	bbj = *(*int32)(unsafe.Add(a, uint32(bbi)))
	jT = *(*int32)(unsafe.Add(a, uint32(bbj)))
	if base.B2i32(uint32(jT) < 25493792)|base.B2i32(25494656 <= uint32(jT)) != 0 {
		goto po
	}
	agm = 25494368
	if uint32(jT) < uint32(agm) {
		goto pp
	}
	agn = agm
pq:
	if uint32(jT) < 25494080 {
		goto pr
	}
	ago = agn
ps:
	zU = base.I32_div_s(jT-ago, int32(24))
	if base.B2i32(14 < uint32(zU))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(zU)%32))&1 == 0) != 0 {
		goto pt
	}
	bbk = *(*int32)(unsafe.Add(a, uint32(zU<<2)+uint32(_consts[11])))
	agp = bbk
pu:
	bbl = base.I32_div_u_s(bbg-bbh, agp)
	jU = bbl
aY:
	bbm = *(*int32)(unsafe.Add(a, uint32(P)))
	bbn = *(*int32)(unsafe.Add(a, uint32(bbm)))
	zV = *(*int32)(unsafe.Add(a, uint32(bbn)))
	agq = 25494368
	if uint32(zV) < uint32(agq) {
		goto pv
	}
	agr = agq
pw:
	if uint32(zV) < 25494080 {
		goto px
	}
	ags = agr
py:
	zW = base.I32_div_s(zV-ags, int32(24))
	if base.B2i32(14 < uint32(zW))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(zW)%32))&1 == 0) != 0 {
		goto nc
	}
	bbo = *(*int32)(unsafe.Add(a, uint32(zW<<2)+uint32(_consts[12])))
	agt = bbo * jU
	if agt < 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	atY = base.I64_extend_i32_u(agt) | -541165879296
	if uint32(g) <= uint32(b+1) {
		n = d
		o = atY
		goto c
	}
	bbp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = bbp
	p = atY
	goto a
jK:
	baH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	baI = *(*int32)(unsafe.Add(a, uint32(e+baH<<3)))
	baJ = *(*int32)(unsafe.Add(a, uint32(baI+32)))
	atT = base.I64_reinterpret_f64(base.F64_convert_i32_u(baJ))
	if uint32(g) <= uint32(b+1) {
		n = d
		o = atT
		goto c
	}
	baK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = baK
	p = atT
	goto a
jJ:
	baE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	baF = *(*int32)(unsafe.Add(a, uint32(e+baE<<3)))
	atR = *(*int64)(unsafe.Add(a, uint32(baF+32)))
	if atR&2147483648 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	atS = atR&2147483647 | -541165879296
	if uint32(g) <= uint32(b+1) {
		n = d
		o = atS
		goto c
	}
	baG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = baG
	p = atS
	goto a
jI:
	atQ = -515396075520
	baz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	zT = *(*int32)(unsafe.Add(a, uint32(e+baz<<3)))
	baA = *(*int32)(unsafe.Add(a, uint32(zT)))
	baB = *(*int32)(unsafe.Add(a, uint32(baA)))
	af9 = *(*int32)(unsafe.Add(a, uint32(baB)))
	if base.B2i32(af9 != 25515568)&base.B2i32(af9 != 25515592) != 0 {
		q0 = atQ
		goto d6
	}
	baC = int32(*(*uint8)(unsafe.Add(a, uint32(zT+16))))
	if baC&96 != 0 {
		q0 = atQ
		goto d6
	}
	bv = *(*int32)(unsafe.Add(a, uint32(zT+24)))
	q0 = base.I64_extend_i32_u(base.B2i32(bv == 2789)|(base.B2i32(bv == 2778)|base.B2i32(bv == 2779)|base.B2i32(bv == 2780)|base.B2i32(bv == 2781)|base.B2i32(bv == 2782)|base.B2i32(bv == 2783)|base.B2i32(bv == 2784)|base.B2i32(bv == 2785)|base.B2i32(bv == 2786)|base.B2i32(bv == 2787)|base.B2i32(bv == 2788))) | -515396075520
d6:
	if uint32(g) <= uint32(b+1) {
		n = d
		o = q0
		goto c
	}
	baD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = baD
	p = q0
	goto a
jH:
	baf = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	zP = *(*int32)(unsafe.Add(a, uint32(e+baf<<3)))
	af0 = *(*int32)(unsafe.Add(a, uint32(zP)))
	bag = *(*int32)(unsafe.Add(a, uint32(af0)))
	af1 = *(*int32)(unsafe.Add(a, uint32(bag)))
	af2 = base.B2i32(25493792 <= uint32(af1)) & base.B2i32(uint32(af1) < 25494656)
	if af2 != 0 {
		goto pz
	}
	FU = -515396075520
pA:
	if af2 != 0 {
		hc = FU
		goto aZ
	}
	bah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bah == 0 {
		hc = FU
		goto aZ
	}
	atP = -515396075520
	bai = int32(*(*uint8)(unsafe.Add(a, uint32(af0)+4)))
	if bai&48 != 0 {
		hc = atP
		goto aZ
	}
	baj = *(*int32)(unsafe.Add(a, uint32(zP)+8))
	bak = *(*int32)(unsafe.Add(a, uint32(baj)+4))
	if bak != 25437567 {
		hc = atP
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	zQ = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bal = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	zR = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(zR-8))) = 4294967296
	pu = 12
	jP = zR - pu
	*(*int32)(unsafe.Add(a, uint32(jP))) = bal + 48
	*(*int32)(unsafe.Add(a, uint32(zQ))) = jP
	zS = 16
	af3 = zR - zS
	*(*int32)(unsafe.Add(a, uint32(af3))) = pu
	bam = *(*int32)(unsafe.Add(a, uint32(bU)+132))
	*(*int32)(unsafe.Add(a, uint32(bam)+36)) = jP
	af4 = *(*int32)(unsafe.Add(a, uint32(bU)+112))
	af5 = *(*int32)(unsafe.Add(a, uint32(af4)+60))
	*(*int32)(unsafe.Add(a, uint32(af4)+60)) = af3
	ban = m.G0
	bu = ban - zS
	m.G0 = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = zP
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = bU + pu
	bao = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = bu + 4
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = bao
	af6 = bu + pu
	m.StepsLeft = c - 1
	jQ = Fn5121(m, af6, bU)
	a = m.M
	c = m.StepsLeft
	if jQ == 0 {
		gF = jQ
		goto b6
	}
	bap = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if bap == jQ {
		gF = jQ
		goto b6
	}
	af7 = jQ
pB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = af7
	m.StepsLeft = c - 1
	jR = Fn5121(m, af6, bU)
	a = m.M
	c = m.StepsLeft
	if jR == 0 {
		gF = jR
		goto b6
	}
	baq = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if baq != jR {
		af7 = jR
		goto pB
	}
	gF = jR
b6:
	bar = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	bas = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(bar))) = bas
	if gF == 0 {
		goto pC
	}
	bat = *(*int32)(unsafe.Add(a, uint32(gF)))
	bau = *(*int32)(unsafe.Add(a, uint32(bat)))
	af8 = *(*int32)(unsafe.Add(a, uint32(bau)))
	bav = base.B2i32(25493792 <= uint32(af8)) & base.B2i32(uint32(af8) < 25494656)
	*(*uint8)(unsafe.Add(a, uint32(d+zS))) = uint8(bav)
pD:
	m.G0 = bu + 16
	if gF == 0 {
		goto nd
	}
	btA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	baw = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(zQ))) = baw
	bax = *(*int32)(unsafe.Add(a, uint32(bU)+112))
	*(*int32)(unsafe.Add(a, uint32(bax)+60)) = af5
	hc = btA | -515396075520
aZ:
	if uint32(g) <= uint32(b+2) {
		n = d
		o = hc
		goto c
	}
	bay = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = bay
	p = hc
	goto a
jG:
	FT = -515396075520
	a97 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	zO = *(*int32)(unsafe.Add(a, uint32(e+a97<<3)))
	a98 = *(*int32)(unsafe.Add(a, uint32(zO)))
	afY = *(*int32)(unsafe.Add(a, uint32(a98)))
	a99 = *(*int32)(unsafe.Add(a, uint32(afY)+4))
	baa = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bab = *(*int32)(unsafe.Add(a, uint32(baa)+88))
	if a99 == bab {
		k6 = FT
		goto b7
	}
	afZ = *(*int32)(unsafe.Add(a, uint32(afY)))
	if base.B2i32(afZ != 25515568)&base.B2i32(afZ != 25515592) != 0 {
		k6 = FT
		goto b7
	}
	bac = int32(*(*uint8)(unsafe.Add(a, uint32(zO+16))))
	if bac&96 != 0 {
		k6 = FT
		goto b7
	}
	bad = *(*int32)(unsafe.Add(a, uint32(zO+24)))
	k6 = base.I64_extend_i32_u(base.B2i32(bad == 483)) | -515396075520
b7:
	if uint32(g) <= uint32(b+1) {
		n = d
		o = k6
		goto c
	}
	bae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = bae
	p = k6
	goto a
jF:
	a9X = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	jN = *(*int32)(unsafe.Add(a, uint32(e+a9X<<3)))
	afU = *(*int32)(unsafe.Add(a, uint32(jN)))
	a9Y = *(*int32)(unsafe.Add(a, uint32(afU)))
	pt = *(*int32)(unsafe.Add(a, uint32(a9Y)))
	if base.B2i32(pt != 25515568)&base.B2i32(pt != 25515592) == 0 {
		goto pE
	}
	if pt == 25455664 {
		goto pF
	}
	a91 = int32(*(*uint8)(unsafe.Add(a, uint32(afU)+4)))
	if a91&48 == 0 {
		goto pG
	}
	afW = 0
	afX = *(*int32)(unsafe.Add(a, uint32(pt)+8))
	if afX == afW {
		jO = afW
		goto a0
	}
	a95 = *(*int32)(unsafe.Add(a, uint32(afX)+32))
	jO = base.B2i32(a95 != 0)
a0:
	atO = base.I64_extend_i32_u(jO) | -515396075520
	if uint32(g) <= uint32(b+1) {
		n = d
		o = atO
		goto c
	}
	a96 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = a96
	p = atO
	goto a
jE:
	a9R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	afS = a9R << 3
	bty = *(*int64)(unsafe.Add(a, uint32(q+afS)))
	btz = *(*int64)(unsafe.Add(a, uint32(afS+e)))
	atN = bty | btz
	if atN&-4294967296 != -498216206336 {
		k5 = -515396075520
		goto b8
	}
	a9S = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(atN))))
	a9T = *(*int32)(unsafe.Add(a, uint32(a9S)))
	ps = *(*int32)(unsafe.Add(a, uint32(a9T)))
	a9U = int32(*(*uint8)(unsafe.Add(a, uint32(ps)+6)))
	if a9U&8 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	if base.B2i32(ps == 25515568)|base.B2i32(ps == 25515592) != 0 {
		k5 = -515396075519
		goto b8
	}
	afT = *(*int32)(unsafe.Add(a, uint32(ps)+8))
	if afT == 0 {
		k5 = -515396075520
		goto b8
	}
	a9V = *(*int32)(unsafe.Add(a, uint32(afT)+28))
	k5 = base.I64_extend_i32_u(base.B2i32(a9V != 0)) | -515396075520
b8:
	if uint32(g) <= uint32(b+1) {
		n = d
		o = k5
		goto c
	}
	a9W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = a9W
	p = k5
	goto a
jB:
	a9M = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	afQ = a9M << 3
	btw = *(*int64)(unsafe.Add(a, uint32(q+afQ)))
	btx = *(*int64)(unsafe.Add(a, uint32(afQ+e)))
	atM = btw | btx
	if atM&-4294967296 == -498216206336 {
		goto pH
	}
	FS = -515396075520
pI:
	if uint32(g) <= uint32(b+1) {
		n = d
		o = FS
		goto c
	}
	a9Q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = a9Q
	p = FS
	goto a
jN:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	zK = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a9r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	zL = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(zL-8))) = 4294967296
	afF = 12
	jM = zL - afF
	*(*int32)(unsafe.Add(a, uint32(jM))) = a9r + 48
	*(*int32)(unsafe.Add(a, uint32(zK))) = jM
	afG = zL - 16
	*(*int32)(unsafe.Add(a, uint32(afG))) = afF
	a9s = *(*int32)(unsafe.Add(a, uint32(ax)+132))
	*(*int32)(unsafe.Add(a, uint32(a9s)+36)) = jM
	afH = *(*int32)(unsafe.Add(a, uint32(ax)+112))
	afI = *(*int32)(unsafe.Add(a, uint32(afH)+60))
	*(*int32)(unsafe.Add(a, uint32(afH)+60)) = afG
	a9t = m.G0
	ag = a9t - 32
	m.G0 = ag
	afJ = *(*int32)(unsafe.Add(a, uint32(ax)+88))
	a9u = *(*int32)(unsafe.Add(a, uint32(afJ)+72))
	a9v = *(*int32)(unsafe.Add(a, uint32(a9u+56)))
	afK = *(*int32)(unsafe.Add(a, uint32(a9v)+780))
	if afK != 0 {
		goto pJ
	}
	afL = afJ + 72
	a9x = *(*int32)(unsafe.Add(a, uint32(ax)+112))
	a9y = *(*int32)(unsafe.Add(a, uint32(a9x)+uint32(_consts[2])))
	m.StepsLeft = c - 1
	a9z = Fn6696(m, ax, afL, a9y+1732)
	a = m.M
	c = m.StepsLeft
	if a9z == 0 {
		goto pK
	}
	afM = ax + 12
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = afM
	afN = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = afN
	a9B = *(*int32)(unsafe.Add(a, uint32(afL)))
	a9C = *(*int32)(unsafe.Add(a, uint32(a9B+56)))
	afO = *(*int32)(unsafe.Add(a, uint32(a9C)+780))
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = afO
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ag + 20
	if afO == 0 {
		goto pL
	}
	afP = ag + 28
pM:
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = 0
	a9D = 45
	*(*uint8)(unsafe.Add(a, uint32(ag)+12)) = uint8(a9D)
	*(*int64)(unsafe.Add(a, uint32(ag)+4)) = 0
	m.StepsLeft = c - 1
	a9E = Fn6850(m, ax, 25515472, afP, ag+4)
	a = m.M
	c = m.StepsLeft
	a9F = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	a9G = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	pr = a9E
	zM = a9G
	zN = a9F
d7:
	*(*int32)(unsafe.Add(a, uint32(zN))) = zM
	m.G0 = ag + 32
	if pr == 0 {
		goto pN
	}
	a9J = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(zK))) = a9J
	a9K = *(*int32)(unsafe.Add(a, uint32(ax)+112))
	*(*int32)(unsafe.Add(a, uint32(a9K)+60)) = afI
	atL = base.I64_extend_i32_u(pr) | -498216206336
	if uint32(g) <= uint32(b+1) {
		n = d
		o = atL
		goto c
	}
	a9L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = a9L
	p = atL
	goto a
i1:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 15 < uint32(pp) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	a9i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	afu = a9i << 3
	btt = *(*int64)(unsafe.Add(a, uint32(q+afu)))
	btu = *(*int64)(unsafe.Add(a, uint32(afu+e)))
	FQ = btt | btu
	FR = FQ & -4294967296
	if FR != -541165879296 {
		goto pO
	}
	zH = base.I32_wrap_i64(FQ)
	if uint32(zH) <= 255 {
		goto pP
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	pq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	zI = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a9m = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	zJ = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(zJ-8))) = 4294967296
	afx = 12
	jL = zJ - afx
	*(*int32)(unsafe.Add(a, uint32(jL))) = a9m + 48
	*(*int32)(unsafe.Add(a, uint32(zI))) = jL
	afy = zJ - 16
	*(*int32)(unsafe.Add(a, uint32(afy))) = afx
	a9n = *(*int32)(unsafe.Add(a, uint32(pq)+132))
	*(*int32)(unsafe.Add(a, uint32(a9n)+36)) = jL
	afz = *(*int32)(unsafe.Add(a, uint32(pq)+112))
	afA = *(*int32)(unsafe.Add(a, uint32(afz)+60))
	*(*int32)(unsafe.Add(a, uint32(afz)+60)) = afy
	afB = pq + 112
	m.StepsLeft = c - 1
	afC = Fn1779(m, pq, zH)
	a = m.M
	c = m.StepsLeft
	if afC == 0 {
		goto pQ
	}
	afD = pp << 3
	*(*int64)(unsafe.Add(a, uint32(q+afD))) = 0
	*(*int64)(unsafe.Add(a, uint32(afD+e))) = base.I64_extend_i32_u(afC) | -489626271744
	a9o = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(zI))) = a9o
	a9p = *(*int32)(unsafe.Add(a, uint32(afB)))
	*(*int32)(unsafe.Add(a, uint32(a9p)+60)) = afA
d8:
	afE = b + 2
	if uint32(g) <= uint32(afE) {
		b = afE
		f = 465
		goto a
	}
	a9q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = a9q
	goto a
iR:
	afn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(afn) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	a9c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	zC = *(*int32)(unsafe.Add(a, uint32(e+a9c<<3)))
	a9d = int32(*(*uint8)(unsafe.Add(a, uint32(zC))))
	if a9d&8 != 0 {
		afr = zC
		goto d9
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	m.StepsLeft = c - 1
	afo = Fn6706(m, aw, zC)
	a = m.M
	c = m.StepsLeft
	if afo != 0 {
		afr = afo
		goto d9
	}
	a9e = *(*int32)(unsafe.Add(a, uint32(aw)+1100))
	if a9e < 2 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+1100)) = 0
	zD = aw + 1104
	a9f = *(*int32)(unsafe.Add(a, uint32(aw)+1104))
	if zD == a9f {
		goto pR
	}
pS:
	*(*int64)(unsafe.Add(a, uint32(aw)+1120)) = -523986010112
	zF = aw + 1128
	a9g = *(*int32)(unsafe.Add(a, uint32(aw)+1128))
	if zF == a9g {
		goto pT
	}
pU:
	*(*int32)(unsafe.Add(a, uint32(aw)+1140)) = 0
	k = l0
	l = l1
	h = l2
	i = l3
	j = d
	goto b
ix:
	a83 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	afd = 3
	btr = *(*int64)(unsafe.Add(a, uint32(e+a83<<(uint(afd)%32))))
	a84 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bts = *(*int64)(unsafe.Add(a, uint32(e+a84<<(uint(afd)%32))))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	jJ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	zy = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a85 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	zz = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(zz-8))) = 4294967296
	afe = 12
	jK = zz - afe
	*(*int32)(unsafe.Add(a, uint32(jK))) = a85 + 48
	*(*int32)(unsafe.Add(a, uint32(zy))) = jK
	aff = zz - 16
	*(*int32)(unsafe.Add(a, uint32(aff))) = afe
	a86 = *(*int32)(unsafe.Add(a, uint32(jJ)+132))
	*(*int32)(unsafe.Add(a, uint32(a86)+36)) = jK
	afg = *(*int32)(unsafe.Add(a, uint32(jJ)+112))
	afh = *(*int32)(unsafe.Add(a, uint32(afg)+60))
	*(*int32)(unsafe.Add(a, uint32(afg)+60)) = aff
	afi = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(afi)+124)) = uint32(bts)
	afj = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(afj)+136)) = uint32(btr)
	zA = afi + 124
	zB = afj + 136
	m.StepsLeft = c - 1
	afk = Fn2019(m, jJ, zA, zB, 2147483647)
	a = m.M
	c = m.StepsLeft
	if afk == 0 {
		goto pV
	}
	afm = 0
	*(*int32)(unsafe.Add(a, uint32(zB))) = afm
	*(*int32)(unsafe.Add(a, uint32(zA))) = afm
	a89 = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(zy))) = a89
	a9a = *(*int32)(unsafe.Add(a, uint32(jJ)+112))
	*(*int32)(unsafe.Add(a, uint32(a9a)+60)) = afh
	atK = base.I64_extend_i32_u(afk) | -498216206336
	if uint32(g) <= uint32(b+2) {
		n = d
		o = atK
		goto c
	}
	a9b = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = a9b
	p = atK
	goto a
iw:
	a8U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	zv = 3
	bto = *(*int64)(unsafe.Add(a, uint32(e+a8U<<(uint(zv)%32))))
	a8V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	btp = *(*int64)(unsafe.Add(a, uint32(e+a8V<<(uint(zv)%32))))
	a8W = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	btq = *(*int64)(unsafe.Add(a, uint32(e+a8W<<(uint(zv)%32))))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	pm = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ae3 = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a8X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	zw = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(zw-8))) = 4294967296
	ae4 = 12
	pn = zw - ae4
	*(*int32)(unsafe.Add(a, uint32(pn))) = a8X + 48
	*(*int32)(unsafe.Add(a, uint32(ae3))) = pn
	ae5 = zw - 16
	*(*int32)(unsafe.Add(a, uint32(ae5))) = ae4
	a8Y = *(*int32)(unsafe.Add(a, uint32(pm)+132))
	*(*int32)(unsafe.Add(a, uint32(a8Y)+36)) = pn
	ae6 = *(*int32)(unsafe.Add(a, uint32(pm)+112))
	a8Z = *(*int32)(unsafe.Add(a, uint32(ae6)+60))
	*(*int32)(unsafe.Add(a, uint32(ae6)+60)) = ae5
	ae7 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(ae7)+124)) = uint32(btq)
	ae8 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(ae8)+136)) = uint32(btp)
	ae9 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(ae9)+148)) = uint32(bto)
	afa = ae7 + 124
	afb = ae8 + 136
	afc = ae9 + 148
	m.StepsLeft = c - 1
	zx = Fn2013(m, pm, afa, afb, afc)
	a = m.M
	c = m.StepsLeft
	if zx == 0 {
		goto pW
	}
	FO = base.I64_extend_i32_u(zx) | -489626271744
	FP = G
pX:
	po = 0
	*(*int32)(unsafe.Add(a, uint32(afc))) = po
	*(*int32)(unsafe.Add(a, uint32(afb))) = po
	*(*int32)(unsafe.Add(a, uint32(afa))) = po
	a80 = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(ae3))) = a80
	a81 = *(*int32)(unsafe.Add(a, uint32(pm)+112))
	*(*int32)(unsafe.Add(a, uint32(a81)+60)) = a8Z
	if zx == po {
		goto pY
	}
	if uint32(g) <= uint32(b+3) {
		n = d
		o = FO
		goto c
	}
	a82 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = a82
	p = FO
	G = FP
	goto a
iv:
	a8I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	zr = 3
	a8J = *(*int32)(unsafe.Add(a, uint32(e+a8I<<(uint(zr)%32))))
	a8K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	a8L = *(*int32)(unsafe.Add(a, uint32(e+a8K<<(uint(zr)%32))))
	a8M = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	btn = *(*int64)(unsafe.Add(a, uint32(e+a8M<<(uint(zr)%32))))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	jH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	zs = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a8N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	zt = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(zt-8))) = 4294967296
	aeX = 12
	jI = zt - aeX
	*(*int32)(unsafe.Add(a, uint32(jI))) = a8N + 48
	*(*int32)(unsafe.Add(a, uint32(zs))) = jI
	aeY = zt - 16
	*(*int32)(unsafe.Add(a, uint32(aeY))) = aeX
	a8O = *(*int32)(unsafe.Add(a, uint32(jH)+132))
	*(*int32)(unsafe.Add(a, uint32(a8O)+36)) = jI
	aeZ = *(*int32)(unsafe.Add(a, uint32(jH)+112))
	ae0 = *(*int32)(unsafe.Add(a, uint32(aeZ)+60))
	*(*int32)(unsafe.Add(a, uint32(aeZ)+60)) = aeY
	ae1 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(ae1)+124)) = uint32(btn)
	zu = ae1 + 124
	m.StepsLeft = c - 1
	ae2 = Fn1998(m, jH, zu, a8L, a8J)
	a = m.M
	c = m.StepsLeft
	if ae2 == 0 {
		goto pZ
	}
	*(*int32)(unsafe.Add(a, uint32(zu))) = 0
	a8R = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(zs))) = a8R
	a8S = *(*int32)(unsafe.Add(a, uint32(jH)+112))
	*(*int32)(unsafe.Add(a, uint32(a8S)+60)) = ae0
	atJ = base.I64_extend_i32_u(ae2) | -489626271744
	if uint32(g) <= uint32(b+3) {
		n = d
		o = atJ
		goto c
	}
	a8T = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = a8T
	p = atJ
	goto a
j5:
	a8p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	pj = *(*int32)(unsafe.Add(a, uint32(e+a8p<<3)))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	gD = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	zg = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a8q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	zh = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(zh-8))) = 4294967296
	aeK = 12
	jA = zh - aeK
	*(*int32)(unsafe.Add(a, uint32(jA))) = a8q + 48
	*(*int32)(unsafe.Add(a, uint32(zg))) = jA
	aeL = 16
	aeM = zh - aeL
	*(*int32)(unsafe.Add(a, uint32(aeM))) = aeK
	a8r = *(*int32)(unsafe.Add(a, uint32(gD)+132))
	*(*int32)(unsafe.Add(a, uint32(a8r)+36)) = jA
	aeN = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	aeO = *(*int32)(unsafe.Add(a, uint32(aeN)+60))
	*(*int32)(unsafe.Add(a, uint32(aeN)+60)) = aeM
	zi = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(zi)+124)) = pj
	gE = 0
	aeP = *(*int32)(unsafe.Add(a, uint32(pj)))
	if aeP&aeL == gE {
		goto p0
	}
	jB = pj
	zk = aeP
p1:
	a8t = *(*int32)(unsafe.Add(a, uint32(jB)+8))
	if zk&64 != 0 {
		goto p2
	}
	jC = a8t
p3:
	bt = *(*int32)(unsafe.Add(a, uint32(jB)+4))
	aeQ = gE & base.B2i32(bt != 0)
	if zk&1024 != 0 {
		goto p4
	}
	if aeQ == 0 {
		cr = gE
		goto b9
	}
	pk = gE
	zn = jC
p5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(zn))))
	if uint32(jF) <= 127 {
		goto p6
	}
	if jF == 160 {
		goto ea
	}
	aeT = 6
	a8x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(jF)>>(uint(aeT)%32)))+uint32(_consts[13]))))
	a8y = int32(*(*uint8)(unsafe.Add(a, uint32(jF&63|a8x<<(uint(aeT)%32))+uint32(_consts[14]))))
	if a8y != 1 {
		cr = pk
		goto b9
	}
ea:
	aeU = pk + 1
	if bt != aeU {
		pk = aeU
		zn = zn + 2
		goto p5
	}
	cr = bt
b9:
	if 0|base.B2i32(uint32(bt) <= uint32(cr)) != 0 {
		eo = bt
		dm = cr
		goto aa
	}
	pl = bt
	zo = bt<<1 + jC - 2
p7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(zo))))
	if uint32(jG) <= 127 {
		goto p8
	}
	if jG == 160 {
		goto eb
	}
	aeV = 6
	a8A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(jG)>>(uint(aeV)%32)))+uint32(_consts[13]))))
	a8B = int32(*(*uint8)(unsafe.Add(a, uint32(jG&63|a8A<<(uint(aeV)%32))+uint32(_consts[14]))))
	if a8B != 1 {
		eo = pl
		dm = cr
		goto aa
	}
eb:
	aeW = pl - 1
	if uint32(cr) < uint32(aeW) {
		pl = aeW
		zo = zo - 2
		goto p7
	}
	zp = cr
p9:
	eo = zp
	dm = zp
aa:
	m.StepsLeft = c - 1
	a8C = Fn5972(m, gD, jB, dm, eo-dm, 0)
	a = m.M
	c = m.StepsLeft
	zq = a8C
qa:
	if zq == 0 {
		goto qb
	}
	*(*int32)(unsafe.Add(a, uint32(zi)+124)) = 0
	a8F = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(zg))) = a8F
	a8G = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	*(*int32)(unsafe.Add(a, uint32(a8G)+60)) = aeO
	atI = base.I64_extend_i32_u(zq) | -489626271744
	if uint32(g) <= uint32(b+1) {
		n = d
		o = atI
		goto c
	}
	a8H = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = a8H
	p = atI
	goto a
j4:
	a76 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	pg = *(*int32)(unsafe.Add(a, uint32(e+a76<<3)))
	aew = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = aew
	gC = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y5 = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a77 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	y6 = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(y6-8))) = 4294967296
	aex = 12
	js = y6 - aex
	*(*int32)(unsafe.Add(a, uint32(js))) = a77 + 48
	*(*int32)(unsafe.Add(a, uint32(y5))) = js
	aey = 16
	aez = y6 - aey
	*(*int32)(unsafe.Add(a, uint32(aez))) = aex
	a78 = *(*int32)(unsafe.Add(a, uint32(gC)+132))
	*(*int32)(unsafe.Add(a, uint32(a78)+36)) = js
	aeA = *(*int32)(unsafe.Add(a, uint32(gC)+112))
	aeB = *(*int32)(unsafe.Add(a, uint32(aeA)+60))
	*(*int32)(unsafe.Add(a, uint32(aeA)+60)) = aez
	y7 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(y7)+124)) = pg
	jt = 0
	aeC = *(*int32)(unsafe.Add(a, uint32(pg)))
	if aeC&aey == jt {
		goto qc
	}
	ju = pg
	y9 = aeC
qd:
	a8a = *(*int32)(unsafe.Add(a, uint32(ju)+8))
	if y9&64 != 0 {
		goto qe
	}
	jv = a8a
qf:
	bs = *(*int32)(unsafe.Add(a, uint32(ju)+4))
	aeD = aew & base.B2i32(bs != 0)
	if y9&1024 != 0 {
		goto qg
	}
	if aeD == 0 {
		cp = jt
		goto ca
	}
	ph = jt
	zc = jv
qh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(zc))))
	if uint32(jy) <= 127 {
		goto qi
	}
	if jy == 160 {
		goto ec
	}
	aeG = 6
	a8e = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(jy)>>(uint(aeG)%32)))+uint32(_consts[13]))))
	a8f = int32(*(*uint8)(unsafe.Add(a, uint32(jy&63|a8e<<(uint(aeG)%32))+uint32(_consts[14]))))
	if a8f != 1 {
		cp = ph
		goto ca
	}
ec:
	aeH = ph + 1
	if bs != aeH {
		ph = aeH
		zc = zc + 2
		goto qh
	}
	cp = bs
ca:
	if 1|base.B2i32(uint32(bs) <= uint32(cp)) != 0 {
		en = bs
		dl = cp
		goto ab
	}
	pi = bs
	zd = bs<<1 + jv - 2
qj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(zd))))
	if uint32(jz) <= 127 {
		goto qk
	}
	if jz == 160 {
		goto ed
	}
	aeI = 6
	a8h = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(jz)>>(uint(aeI)%32)))+uint32(_consts[13]))))
	a8i = int32(*(*uint8)(unsafe.Add(a, uint32(jz&63|a8h<<(uint(aeI)%32))+uint32(_consts[14]))))
	if a8i != 1 {
		en = pi
		dl = cp
		goto ab
	}
ed:
	aeJ = pi - 1
	if uint32(cp) < uint32(aeJ) {
		pi = aeJ
		zd = zd - 2
		goto qj
	}
	ze = cp
ql:
	en = ze
	dl = ze
ab:
	m.StepsLeft = c - 1
	a8j = Fn5972(m, gC, ju, dl, en-dl, 0)
	a = m.M
	c = m.StepsLeft
	zf = a8j
qm:
	if zf == 0 {
		goto qn
	}
	*(*int32)(unsafe.Add(a, uint32(y7)+124)) = 0
	a8m = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(y5))) = a8m
	a8n = *(*int32)(unsafe.Add(a, uint32(gC)+112))
	*(*int32)(unsafe.Add(a, uint32(a8n)+60)) = aeB
	atH = base.I64_extend_i32_u(zf) | -489626271744
	if uint32(g) <= uint32(b+1) {
		n = d
		o = atH
		goto c
	}
	a8o = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = a8o
	p = atH
	goto a
j3:
	a7N = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	pd = *(*int32)(unsafe.Add(a, uint32(e+a7N<<3)))
	aei = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = aei
	gB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	yU = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a7O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	yV = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(yV-8))) = 4294967296
	aej = 12
	jk = yV - aej
	*(*int32)(unsafe.Add(a, uint32(jk))) = a7O + 48
	*(*int32)(unsafe.Add(a, uint32(yU))) = jk
	aek = 16
	ael = yV - aek
	*(*int32)(unsafe.Add(a, uint32(ael))) = aej
	a7P = *(*int32)(unsafe.Add(a, uint32(gB)+132))
	*(*int32)(unsafe.Add(a, uint32(a7P)+36)) = jk
	aem = *(*int32)(unsafe.Add(a, uint32(gB)+112))
	aen = *(*int32)(unsafe.Add(a, uint32(aem)+60))
	*(*int32)(unsafe.Add(a, uint32(aem)+60)) = ael
	yW = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(yW)+124)) = pd
	jl = 0
	aeo = *(*int32)(unsafe.Add(a, uint32(pd)))
	if aeo&aek == jl {
		goto qo
	}
	jm = pd
	yY = aeo
qp:
	a7R = *(*int32)(unsafe.Add(a, uint32(jm)+8))
	if yY&64 != 0 {
		goto qq
	}
	jn = a7R
qr:
	br = *(*int32)(unsafe.Add(a, uint32(jm)+4))
	aep = aei & base.B2i32(br != 0)
	if yY&1024 != 0 {
		goto qs
	}
	if aep == 0 {
		cn = jl
		goto cb
	}
	pe = jl
	y1 = jn
qt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(y1))))
	if uint32(jq) <= 127 {
		goto qu
	}
	if jq == 160 {
		goto ee
	}
	aes = 6
	a7V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(jq)>>(uint(aes)%32)))+uint32(_consts[13]))))
	a7W = int32(*(*uint8)(unsafe.Add(a, uint32(jq&63|a7V<<(uint(aes)%32))+uint32(_consts[14]))))
	if a7W != 1 {
		cn = pe
		goto cb
	}
ee:
	aet = pe + 1
	if br != aet {
		pe = aet
		y1 = y1 + 2
		goto qt
	}
	cn = br
cb:
	if 0|base.B2i32(uint32(br) <= uint32(cn)) != 0 {
		em = br
		dk = cn
		goto ac
	}
	pf = br
	y2 = br<<1 + jn - 2
qv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(y2))))
	if uint32(jr) <= 127 {
		goto qw
	}
	if jr == 160 {
		goto ef
	}
	aeu = 6
	a7Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(jr)>>(uint(aeu)%32)))+uint32(_consts[13]))))
	a7Z = int32(*(*uint8)(unsafe.Add(a, uint32(jr&63|a7Y<<(uint(aeu)%32))+uint32(_consts[14]))))
	if a7Z != 1 {
		em = pf
		dk = cn
		goto ac
	}
ef:
	aev = pf - 1
	if uint32(cn) < uint32(aev) {
		pf = aev
		y2 = y2 - 2
		goto qv
	}
	y3 = cn
qx:
	em = y3
	dk = y3
ac:
	m.StepsLeft = c - 1
	a70 = Fn5972(m, gB, jm, dk, em-dk, 0)
	a = m.M
	c = m.StepsLeft
	y4 = a70
qy:
	if y4 == 0 {
		goto qz
	}
	*(*int32)(unsafe.Add(a, uint32(yW)+124)) = 0
	a73 = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(yU))) = a73
	a74 = *(*int32)(unsafe.Add(a, uint32(gB)+112))
	*(*int32)(unsafe.Add(a, uint32(a74)+60)) = aen
	atG = base.I64_extend_i32_u(y4) | -489626271744
	if uint32(g) <= uint32(b+1) {
		n = d
		o = atG
		goto c
	}
	a75 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = a75
	p = atG
	goto a
j2:
	a7E = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	a7F = *(*int32)(unsafe.Add(a, uint32(e+a7E<<3)))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	ji = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	yS = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a7G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	yT = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(yT-8))) = 4294967296
	aed = 12
	jj = yT - aed
	*(*int32)(unsafe.Add(a, uint32(jj))) = a7G + 48
	*(*int32)(unsafe.Add(a, uint32(yS))) = jj
	aee = yT - 16
	*(*int32)(unsafe.Add(a, uint32(aee))) = aed
	a7H = *(*int32)(unsafe.Add(a, uint32(ji)+132))
	*(*int32)(unsafe.Add(a, uint32(a7H)+36)) = jj
	aef = *(*int32)(unsafe.Add(a, uint32(ji)+112))
	aeg = *(*int32)(unsafe.Add(a, uint32(aef)+60))
	*(*int32)(unsafe.Add(a, uint32(aef)+60)) = aee
	m.StepsLeft = c - 1
	aeh = Fn2002(m, ji, a7F)
	a = m.M
	c = m.StepsLeft
	if aeh == 0 {
		goto qA
	}
	a7K = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(yS))) = a7K
	a7L = *(*int32)(unsafe.Add(a, uint32(ji)+112))
	*(*int32)(unsafe.Add(a, uint32(a7L)+60)) = aeg
	atF = base.I64_extend_i32_u(aeh) | -489626271744
	if uint32(g) <= uint32(b+1) {
		n = d
		o = atF
		goto c
	}
	a7M = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = a7M
	p = atF
	goto a
j1:
	a7v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	a7w = *(*int32)(unsafe.Add(a, uint32(e+a7v<<3)))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	jg = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	yQ = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a7x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	yR = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(yR-8))) = 4294967296
	ad8 = 12
	jh = yR - ad8
	*(*int32)(unsafe.Add(a, uint32(jh))) = a7x + 48
	*(*int32)(unsafe.Add(a, uint32(yQ))) = jh
	ad9 = yR - 16
	*(*int32)(unsafe.Add(a, uint32(ad9))) = ad8
	a7y = *(*int32)(unsafe.Add(a, uint32(jg)+132))
	*(*int32)(unsafe.Add(a, uint32(a7y)+36)) = jh
	aea = *(*int32)(unsafe.Add(a, uint32(jg)+112))
	aeb = *(*int32)(unsafe.Add(a, uint32(aea)+60))
	*(*int32)(unsafe.Add(a, uint32(aea)+60)) = ad9
	m.StepsLeft = c - 1
	aec = Fn1999(m, jg, a7w)
	a = m.M
	c = m.StepsLeft
	if aec == 0 {
		goto qB
	}
	a7B = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(yQ))) = a7B
	a7C = *(*int32)(unsafe.Add(a, uint32(jg)+112))
	*(*int32)(unsafe.Add(a, uint32(a7C)+60)) = aeb
	atE = base.I64_extend_i32_u(aec) | -489626271744
	if uint32(g) <= uint32(b+1) {
		n = d
		o = atE
		goto c
	}
	a7D = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = a7D
	p = atE
	goto a
j0:
	a7b = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	adJ = 3
	yF = *(*int32)(unsafe.Add(a, uint32(e+a7b<<(uint(adJ)%32))))
	a7c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	btm = *(*int64)(unsafe.Add(a, uint32(e+a7c<<(uint(adJ)%32))))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	gz = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	yG = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a7d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	yH = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(yH-8))) = 4294967296
	adK = 12
	jd = yH - adK
	*(*int32)(unsafe.Add(a, uint32(jd))) = a7d + 48
	*(*int32)(unsafe.Add(a, uint32(yG))) = jd
	adL = yH - 16
	*(*int32)(unsafe.Add(a, uint32(adL))) = adK
	a7e = *(*int32)(unsafe.Add(a, uint32(gz)+132))
	*(*int32)(unsafe.Add(a, uint32(a7e)+36)) = jd
	adM = *(*int32)(unsafe.Add(a, uint32(gz)+112))
	adN = *(*int32)(unsafe.Add(a, uint32(adM)+60))
	*(*int32)(unsafe.Add(a, uint32(adM)+60)) = adL
	o7 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(o7)+124)) = uint32(btm)
	o8 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(o8)+136)) = yF
	a7f = *(*int32)(unsafe.Add(a, uint32(yF)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(o7)+124))
	a7g = *(*int32)(unsafe.Add(a, uint32(o9)+4))
	if uint32(a7f) <= uint32(a7g) {
		goto qC
	}
	FN = -515396075520
qD:
	ad7 = 0
	*(*int32)(unsafe.Add(a, uint32(o8)+136)) = ad7
	*(*int32)(unsafe.Add(a, uint32(o7)+124)) = ad7
	a7s = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(yG))) = a7s
	a7t = *(*int32)(unsafe.Add(a, uint32(gz)+112))
	*(*int32)(unsafe.Add(a, uint32(a7t)+60)) = adN
	if uint32(g) <= uint32(b+2) {
		n = d
		o = FN
		goto c
	}
	a7u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = a7u
	p = FN
	goto a
jZ:
	a6T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	adl = 3
	yu = *(*int32)(unsafe.Add(a, uint32(e+a6T<<(uint(adl)%32))))
	a6U = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	btl = *(*int64)(unsafe.Add(a, uint32(e+a6U<<(uint(adl)%32))))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	gx = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	yv = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a6V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	yw = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(yw-8))) = 4294967296
	adm = 12
	jb = yw - adm
	*(*int32)(unsafe.Add(a, uint32(jb))) = a6V + 48
	*(*int32)(unsafe.Add(a, uint32(yv))) = jb
	adn = yw - 16
	*(*int32)(unsafe.Add(a, uint32(adn))) = adm
	a6W = *(*int32)(unsafe.Add(a, uint32(gx)+132))
	*(*int32)(unsafe.Add(a, uint32(a6W)+36)) = jb
	ado = *(*int32)(unsafe.Add(a, uint32(gx)+112))
	adp = *(*int32)(unsafe.Add(a, uint32(ado)+60))
	*(*int32)(unsafe.Add(a, uint32(ado)+60)) = adn
	o0 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(o0)+124)) = uint32(btl)
	o1 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(o1)+136)) = yu
	a6X = *(*int32)(unsafe.Add(a, uint32(yu)+4))
	o2 = *(*int32)(unsafe.Add(a, uint32(o0)+124))
	a6Y = *(*int32)(unsafe.Add(a, uint32(o2)+4))
	if uint32(a6X) <= uint32(a6Y) {
		goto qE
	}
	FM = -515396075520
qF:
	adI = 0
	*(*int32)(unsafe.Add(a, uint32(o1)+136)) = adI
	*(*int32)(unsafe.Add(a, uint32(o0)+124)) = adI
	a68 = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(yv))) = a68
	a69 = *(*int32)(unsafe.Add(a, uint32(gx)+112))
	*(*int32)(unsafe.Add(a, uint32(a69)+60)) = adp
	if uint32(g) <= uint32(b+2) {
		n = d
		o = FM
		goto c
	}
	a7a = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = a7a
	p = FM
	goto a
jY:
	a6r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	acU = 3
	oM = *(*int32)(unsafe.Add(a, uint32(e+a6r<<(uint(acU)%32))))
	a6s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	btk = *(*int64)(unsafe.Add(a, uint32(e+a6s<<(uint(acU)%32))))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	gw = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	yn = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a6t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	yo = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(yo-8))) = 4294967296
	acV = 12
	i5 = yo - acV
	*(*int32)(unsafe.Add(a, uint32(i5))) = a6t + 48
	*(*int32)(unsafe.Add(a, uint32(yn))) = i5
	acW = yo - 16
	*(*int32)(unsafe.Add(a, uint32(acW))) = acV
	a6u = *(*int32)(unsafe.Add(a, uint32(gw)+132))
	*(*int32)(unsafe.Add(a, uint32(a6u)+36)) = i5
	acX = *(*int32)(unsafe.Add(a, uint32(gw)+112))
	acY = *(*int32)(unsafe.Add(a, uint32(acX)+60))
	*(*int32)(unsafe.Add(a, uint32(acX)+60)) = acW
	oN = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(oN)+124)) = uint32(btk)
	oO = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(oO)+136)) = oM
	i6 = *(*int32)(unsafe.Add(a, uint32(oN)+124))
	if oM == i6 {
		oZ = 0
		goto cc
	}
	acZ = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	yp = *(*int32)(unsafe.Add(a, uint32(oM)+4))
	if uint32(acZ) < uint32(yp) {
		oZ = -1
		goto cc
	}
	i7 = acZ - yp
	if yp == 0 {
		oZ = i7
		goto cc
	}
	a6v = int32(*(*uint8)(unsafe.Add(a, uint32(i6))))
	if a6v&16 == 0 {
		goto qG
	}
	oP = oM
	oQ = i6
qH:
	a6x = int32(*(*uint8)(unsafe.Add(a, uint32(oP))))
	if a6x&16 == 0 {
		goto qI
	}
	i8 = oP
qJ:
	a6y = *(*int32)(unsafe.Add(a, uint32(i8)+8))
	ac2 = *(*int32)(unsafe.Add(a, uint32(i8)))
	if ac2&64 != 0 {
		goto qK
	}
	be = a6y
qL:
	a6z = *(*int32)(unsafe.Add(a, uint32(oQ)+8))
	ac3 = *(*int32)(unsafe.Add(a, uint32(oQ)))
	if ac3&64 != 0 {
		goto qM
	}
	bq = a6z
qN:
	ac4 = 1024
	ac5 = ac2 & ac4
	oR = *(*int32)(unsafe.Add(a, uint32(i8)+4))
	if ac3&ac4 != 0 {
		goto qO
	}
	if ac5 != 0 {
		goto qP
	}
	adg = 1
	a6M = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	ja = bq + i7<<(uint(adg)%32)
qQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a6N = int32(*(*uint16)(unsafe.Add(a, uint32(ja))))
	if a6M == a6N {
		goto qR
	}
qS:
	adi = ja - 2
	if uint32(bq) <= uint32(adi) {
		ja = adi
		goto qQ
	}
cd:
	oY = -1
ce:
	oZ = oY
cc:
	adk = 0
	*(*int32)(unsafe.Add(a, uint32(oO)+136)) = adk
	*(*int32)(unsafe.Add(a, uint32(oN)+124)) = adk
	a6Q = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(yn))) = a6Q
	a6R = *(*int32)(unsafe.Add(a, uint32(gw)+112))
	*(*int32)(unsafe.Add(a, uint32(a6R)+60)) = acY
	atD = base.I64_extend_i32_u(oZ) | -541165879296
	if uint32(g) <= uint32(b+2) {
		n = d
		o = atD
		goto c
	}
	a6S = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = a6S
	p = atD
	goto a
jX:
	a6g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	acK = 3
	yk = *(*int32)(unsafe.Add(a, uint32(e+a6g<<(uint(acK)%32))))
	a6h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	btj = *(*int64)(unsafe.Add(a, uint32(e+a6h<<(uint(acK)%32))))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	gv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	yl = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a6i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ym = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(ym-8))) = 4294967296
	acL = 12
	i4 = ym - acL
	*(*int32)(unsafe.Add(a, uint32(i4))) = a6i + 48
	*(*int32)(unsafe.Add(a, uint32(yl))) = i4
	acM = ym - 16
	*(*int32)(unsafe.Add(a, uint32(acM))) = acL
	a6j = *(*int32)(unsafe.Add(a, uint32(gv)+132))
	*(*int32)(unsafe.Add(a, uint32(a6j)+36)) = i4
	acN = *(*int32)(unsafe.Add(a, uint32(gv)+112))
	acO = *(*int32)(unsafe.Add(a, uint32(acN)+60))
	*(*int32)(unsafe.Add(a, uint32(acN)+60)) = acM
	oI = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(oI)+124)) = uint32(btj)
	oJ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(oJ)+136)) = yk
	oK = *(*int32)(unsafe.Add(a, uint32(oI)+124))
	if oK == yk {
		goto qT
	}
	a6k = int32(*(*uint8)(unsafe.Add(a, uint32(oK))))
	if a6k&16 == 0 {
		goto qU
	}
	oL = yk
	acQ = oK
qV:
	a6m = int32(*(*uint8)(unsafe.Add(a, uint32(oL))))
	if a6m&16 == 0 {
		goto qW
	}
	acS = oL
qX:
	m.StepsLeft = c - 1
	a6n = Fn2007(m, acQ, acS, 0)
	a = m.M
	c = m.StepsLeft
	FL = base.I64_extend_i32_u(a6n) | -541165879296
qY:
	acT = 0
	*(*int32)(unsafe.Add(a, uint32(oJ)+136)) = acT
	*(*int32)(unsafe.Add(a, uint32(oI)+124)) = acT
	a6o = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(yl))) = a6o
	a6p = *(*int32)(unsafe.Add(a, uint32(gv)+112))
	*(*int32)(unsafe.Add(a, uint32(a6p)+60)) = acO
	if uint32(g) <= uint32(b+2) {
		n = d
		o = FL
		goto c
	}
	a6q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = a6q
	p = FL
	goto a
jW:
	a53 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	acy = 3
	acz = *(*int32)(unsafe.Add(a, uint32(e+a53<<(uint(acy)%32))))
	a54 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bti = *(*int64)(unsafe.Add(a, uint32(e+a54<<(uint(acy)%32))))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	gu = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	yg = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a55 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	yh = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(yh-8))) = 4294967296
	acA = 12
	i3 = yh - acA
	*(*int32)(unsafe.Add(a, uint32(i3))) = a55 + 48
	*(*int32)(unsafe.Add(a, uint32(yg))) = i3
	acB = 16
	acC = yh - acB
	*(*int32)(unsafe.Add(a, uint32(acC))) = acA
	a56 = *(*int32)(unsafe.Add(a, uint32(gu)+132))
	*(*int32)(unsafe.Add(a, uint32(a56)+36)) = i3
	acD = *(*int32)(unsafe.Add(a, uint32(gu)+112))
	acE = *(*int32)(unsafe.Add(a, uint32(acD)+60))
	*(*int32)(unsafe.Add(a, uint32(acD)+60)) = acC
	oF = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(oF)+124)) = uint32(bti)
	oG = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(oG)+136)) = acz
	yi = *(*int32)(unsafe.Add(a, uint32(oF)+124))
	a57 = int32(*(*uint8)(unsafe.Add(a, uint32(yi))))
	if a57&acB == 0 {
		goto qZ
	}
	oH = acz
	acG = yi
q0:
	a59 = int32(*(*uint8)(unsafe.Add(a, uint32(oH))))
	if a59&16 != 0 {
		acJ = oH
		goto eg
	}
	m.StepsLeft = c - 1
	acH = Fn5955(m, oH, gu)
	a = m.M
	c = m.StepsLeft
	if acH != 0 {
		acJ = acH
		goto eg
	}
q1:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	acI = 0
	*(*int32)(unsafe.Add(a, uint32(oG)+136)) = acI
	*(*int32)(unsafe.Add(a, uint32(oF)+124)) = acI
	a6a = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(yg))) = a6a
	a6b = *(*int32)(unsafe.Add(a, uint32(gu)+112))
	*(*int32)(unsafe.Add(a, uint32(a6b)+60)) = acE
	n = d
	o = -506806140916
	goto c
jV:
	a5C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	atA = *(*int64)(unsafe.Add(a, uint32(e+a5C<<3)))
	dh = base.I32_wrap_i64(atA)
	if 1114111 < uint32(dh) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	if atA&65280 == 0 {
		goto q2
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ya = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a5H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	yb = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(yb-8))) = 4294967296
	acm = 12
	iY = yb - acm
	*(*int32)(unsafe.Add(a, uint32(iY))) = a5H + 48
	*(*int32)(unsafe.Add(a, uint32(ya))) = iY
	acn = yb - 16
	*(*int32)(unsafe.Add(a, uint32(acn))) = acm
	a5I = *(*int32)(unsafe.Add(a, uint32(bp)+132))
	*(*int32)(unsafe.Add(a, uint32(a5I)+36)) = iY
	aco = *(*int32)(unsafe.Add(a, uint32(bp)+112))
	acp = *(*int32)(unsafe.Add(a, uint32(aco)+60))
	*(*int32)(unsafe.Add(a, uint32(aco)+60)) = acn
	acq = bp + 112
	if 1048576 <= uint32(dh-65536) {
		goto q3
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bp)+84))
	a5T = int32(*(*uint8)(unsafe.Add(a, uint32(i1)+1312)))
	if a5T != 0 {
		goto q4
	}
	m.StepsLeft = c - 1
	a5Y = Fn3396(m, bp, 44)
	a = m.M
	c = m.StepsLeft
	dj = a5Y
cf:
	if dj == 0 {
		goto q5
	}
	a5Z = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dj))), uint32(a5Z))
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = int32(uint32(dh)>>10) + 55232 | dh<<16&67043328 | -603979776
	gt = dj
a1:
	if gt == 0 {
		qs = ya
		qt = iY
		qu = acp
		qv = acq
		goto aT
	}
	a50 = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(ya))) = a50
	a51 = *(*int32)(unsafe.Add(a, uint32(acq)))
	*(*int32)(unsafe.Add(a, uint32(a51)+60)) = acp
	acx = gt
q6:
	atB = base.I64_extend_i32_u(acx) | -489626271744
	if uint32(g) <= uint32(b+1) {
		n = d
		o = atB
		goto c
	}
	a52 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = a52
	p = atB
	goto a
jU:
	a5i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	FK = *(*int64)(unsafe.Add(a, uint32(e+a5i<<3)))
	if FK&65280 == 0 {
		goto q7
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	df = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	x5 = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a5n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x6 = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(x6-8))) = 4294967296
	acd = 12
	iV = x6 - acd
	*(*int32)(unsafe.Add(a, uint32(iV))) = a5n + 48
	*(*int32)(unsafe.Add(a, uint32(x5))) = iV
	ace = x6 - 16
	*(*int32)(unsafe.Add(a, uint32(ace))) = acd
	a5o = *(*int32)(unsafe.Add(a, uint32(df)+132))
	*(*int32)(unsafe.Add(a, uint32(a5o)+36)) = iV
	acf = *(*int32)(unsafe.Add(a, uint32(df)+112))
	acg = *(*int32)(unsafe.Add(a, uint32(acf)+60))
	*(*int32)(unsafe.Add(a, uint32(acf)+60)) = ace
	ach = df + 112
	x7 = base.I32_wrap_i64(FK)
	if uint32(x7&65535) <= 255 {
		goto q8
	}
	iW = *(*int32)(unsafe.Add(a, uint32(df)+84))
	a5s = int32(*(*uint8)(unsafe.Add(a, uint32(iW)+1312)))
	if a5s != 0 {
		goto q9
	}
	m.StepsLeft = c - 1
	a5x = Fn3396(m, df, 44)
	a = m.M
	c = m.StepsLeft
	dg = a5x
cg:
	if dg == 0 {
		goto ra
	}
	a5y = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dg))), uint32(a5y))
	*(*uint16)(unsafe.Add(a, uint32(dg)+8)) = uint16(x7)
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = 1
	oE = dg
eh:
	if oE == 0 {
		qs = x5
		qt = iV
		qu = acg
		qv = ach
		goto aT
	}
	a5z = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(x5))) = a5z
	a5A = *(*int32)(unsafe.Add(a, uint32(ach)))
	*(*int32)(unsafe.Add(a, uint32(a5A)+60)) = acg
	acl = oE
rb:
	atz = base.I64_extend_i32_u(acl) | -489626271744
	if uint32(g) <= uint32(b+1) {
		n = d
		o = atz
		goto c
	}
	a5B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = a5B
	p = atz
	goto a
lo:
	aca = b + 2
	a5b = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	acb = a5b << 3
	btg = *(*int64)(unsafe.Add(a, uint32(q+acb)))
	bth = *(*int64)(unsafe.Add(a, uint32(acb+e)))
	aty = btg | bth
	if aty&-4294967296 != -498216206336 {
		goto rc
	}
	a5d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	a5e = *(*int32)(unsafe.Add(a, uint32(e+a5d<<3)))
	acc = base.I32_wrap_i64(aty)
rd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a5f = *(*int32)(unsafe.Add(a, uint32(acc)))
	a5g = *(*int32)(unsafe.Add(a, uint32(a5f)))
	x4 = *(*int32)(unsafe.Add(a, uint32(a5g)+8))
	switch x4 {
	case 0:
		FJ = -515396075520
		goto re
	case 1:
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	default:
	}
	if x4 != a5e {
		acc = x4
		goto rd
	}
	FJ = -515396075519
re:
	if uint32(g) <= uint32(aca) {
		n = d
		o = FJ
		goto c
	}
	a5h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = a5h
	p = FJ
	goto a
kA:
	a4O = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	a4P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	a4Q = *(*int32)(unsafe.Add(a, uint32(l2+a4O+a4P<<2)))
	a4R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ab2 = 3
	ab3 = a4R << (uint(ab2) % 32)
	bta = *(*int64)(unsafe.Add(a, uint32(q+ab3)))
	btb = *(*int64)(unsafe.Add(a, uint32(ab3+e)))
	a4S = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	btc = *(*int64)(unsafe.Add(a, uint32(e+a4S<<(uint(ab2)%32))))
	xX = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = xX
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ab4 = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a4T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	xY = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(xY-8))) = 4294967296
	ab5 = 12
	oC = xY - ab5
	*(*int32)(unsafe.Add(a, uint32(oC))) = a4T + 48
	*(*int32)(unsafe.Add(a, uint32(ab4))) = oC
	ab6 = xY - 16
	*(*int32)(unsafe.Add(a, uint32(ab6))) = ab5
	a4U = *(*int32)(unsafe.Add(a, uint32(bd)+132))
	*(*int32)(unsafe.Add(a, uint32(a4U)+36)) = oC
	ab7 = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	a4V = *(*int32)(unsafe.Add(a, uint32(ab7)+60))
	*(*int32)(unsafe.Add(a, uint32(ab7)+60)) = ab6
	iU = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(iU)+208)) = a4Q
	xZ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(xZ)+88)) = uint32(btc)
	x0 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(x0)+24)) = bta | btb
	x1 = *(*int32)(unsafe.Add(a, uint32(bd)+88))
	a4W = *(*int32)(unsafe.Add(a, uint32(iU)+208))
	a4X = *(*int32)(unsafe.Add(a, uint32(a4W)))
	a4Y = *(*int32)(unsafe.Add(a, uint32(a4X)))
	oD = *(*int32)(unsafe.Add(a, uint32(a4Y)+4))
	a4Z = *(*int32)(unsafe.Add(a, uint32(oD)+792))
	*(*int32)(unsafe.Add(a, uint32(oD)+792)) = a4Z + xX
	*(*int32)(unsafe.Add(a, uint32(bd)+88)) = oD
	a40 = *(*int32)(unsafe.Add(a, uint32(oD)+4))
	*(*int32)(unsafe.Add(a, uint32(bd)+84)) = a40
	a41 = *(*int32)(unsafe.Add(a, uint32(iU)+208))
	a42 = *(*int32)(unsafe.Add(a, uint32(a41+24)))
	a43 = *(*int32)(unsafe.Add(a, uint32(bd)+56))
	*(*int32)(unsafe.Add(a, uint32(bd)+56)) = lq
	btd = int64(*(*uint32)(unsafe.Add(a, uint32(xZ)+88)))
	atx = -498216206336
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = btd | atx
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bd + 56
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a43
	bte = int64(*(*uint32)(unsafe.Add(a, uint32(iU)+208)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bte | atx
	btf = *(*int64)(unsafe.Add(a, uint32(x0)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = btf
	m.StepsLeft = c - 1
	ab8 = m.T0[a42].(func(*base.Module, int32, int32, int32) int32)(m, bd, xX, lr)
	a = m.M
	c = m.StepsLeft
	a44 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a45 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(a44))) = a45
	x2 = *(*int32)(unsafe.Add(a, uint32(bd)+88))
	*(*int32)(unsafe.Add(a, uint32(bd)+88)) = x1
	if x1 != 0 {
		goto rf
	}
	ab9 = 0
rg:
	*(*int32)(unsafe.Add(a, uint32(bd)+84)) = ab9
	if x2 != 0 {
		goto rh
	}
ri:
	if ab8 == 0 {
		goto rj
	}
	FI = G
rk:
	*(*int64)(unsafe.Add(a, uint32(x0)+24)) = -523986010112
	x3 = 0
	*(*int32)(unsafe.Add(a, uint32(xZ)+88)) = x3
	*(*int32)(unsafe.Add(a, uint32(iU)+208)) = x3
	a48 = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(ab4))) = a48
	a49 = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	*(*int32)(unsafe.Add(a, uint32(a49)+60)) = a4V
	if ab8 == x3 {
		goto rl
	}
	if uint32(g) <= uint32(b+5) {
		n = d
		o = p
		goto c
	}
	a5a = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	b = b + 7
	f = a5a
	G = FI
	goto a
lf:
	a4s = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	a4t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	a4u = *(*int32)(unsafe.Add(a, uint32(l2+a4s+a4t<<2)))
	a4v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	abU = a4v << 3
	bs4 = *(*int64)(unsafe.Add(a, uint32(q+abU)))
	bs5 = *(*int64)(unsafe.Add(a, uint32(abU+e)))
	abV = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = abV
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	abW = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a4w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	xS = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(xS-8))) = 4294967296
	abX = 12
	oz = xS - abX
	*(*int32)(unsafe.Add(a, uint32(oz))) = a4w + 48
	*(*int32)(unsafe.Add(a, uint32(abW))) = oz
	abY = xS - 16
	*(*int32)(unsafe.Add(a, uint32(abY))) = abX
	a4x = *(*int32)(unsafe.Add(a, uint32(bc)+132))
	*(*int32)(unsafe.Add(a, uint32(a4x)+36)) = oz
	abZ = *(*int32)(unsafe.Add(a, uint32(bc)+112))
	a4y = *(*int32)(unsafe.Add(a, uint32(abZ)+60))
	*(*int32)(unsafe.Add(a, uint32(abZ)+60)) = abY
	iT = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(iT)+208)) = a4u
	xT = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(xT)+8)) = bs4 | bs5
	oA = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(oA)+24)) = -523986010112
	xU = *(*int32)(unsafe.Add(a, uint32(bc)+88))
	a4z = *(*int32)(unsafe.Add(a, uint32(iT)+208))
	a4A = *(*int32)(unsafe.Add(a, uint32(a4z)))
	a4B = *(*int32)(unsafe.Add(a, uint32(a4A)))
	oB = *(*int32)(unsafe.Add(a, uint32(a4B)+4))
	a4C = *(*int32)(unsafe.Add(a, uint32(oB)+792))
	*(*int32)(unsafe.Add(a, uint32(oB)+792)) = a4C + abV
	*(*int32)(unsafe.Add(a, uint32(bc)+88)) = oB
	a4D = *(*int32)(unsafe.Add(a, uint32(oB)+4))
	*(*int32)(unsafe.Add(a, uint32(bc)+84)) = a4D
	a4E = *(*int32)(unsafe.Add(a, uint32(iT)+208))
	a4F = *(*int32)(unsafe.Add(a, uint32(a4E+24)))
	a4G = *(*int32)(unsafe.Add(a, uint32(bc)+56))
	*(*int32)(unsafe.Add(a, uint32(bc)+56)) = lq
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a4G
	bs6 = int64(*(*uint32)(unsafe.Add(a, uint32(iT)+208)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bs6 | -498216206336
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bc + 56
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25362008
	bs7 = *(*int64)(unsafe.Add(a, uint32(xT)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bs7
	m.StepsLeft = c - 1
	xV = m.T0[a4F].(func(*base.Module, int32, int32, int32) int32)(m, bc, 0, lr)
	a = m.M
	c = m.StepsLeft
	if xV != 0 {
		goto rm
	}
rn:
	a4H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a4I = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(a4H))) = a4I
	xW = *(*int32)(unsafe.Add(a, uint32(bc)+88))
	*(*int32)(unsafe.Add(a, uint32(bc)+88)) = xU
	if xU != 0 {
		goto ro
	}
	ab0 = 0
rp:
	*(*int32)(unsafe.Add(a, uint32(bc)+84)) = ab0
	if xW != 0 {
		goto rq
	}
rr:
	if xV == 0 {
		goto rs
	}
	bs9 = *(*int64)(unsafe.Add(a, uint32(oA)+24))
	FG = bs9
	FH = G
rt:
	atw = -523986010112
	*(*int64)(unsafe.Add(a, uint32(oA)+24)) = atw
	*(*int64)(unsafe.Add(a, uint32(xT)+8)) = atw
	ab1 = 0
	*(*int32)(unsafe.Add(a, uint32(iT)+208)) = ab1
	a4L = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(abW))) = a4L
	a4M = *(*int32)(unsafe.Add(a, uint32(bc)+112))
	*(*int32)(unsafe.Add(a, uint32(a4M)+60)) = a4y
	if xV == ab1 {
		goto ru
	}
	if uint32(g) <= uint32(b+4) {
		n = d
		o = FG
		goto c
	}
	a4N = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	b = b + 6
	f = a4N
	p = FG
	G = FH
	goto a
ky:
	a4l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	a4m = *(*int32)(unsafe.Add(a, uint32(e+a4l<<3)))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	oy = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	xQ = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a4n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	xR = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(xR-8))) = 4294967296
	abO = 12
	iS = xR - abO
	*(*int32)(unsafe.Add(a, uint32(iS))) = a4n + 48
	*(*int32)(unsafe.Add(a, uint32(xQ))) = iS
	abP = xR - 16
	*(*int32)(unsafe.Add(a, uint32(abP))) = abO
	a4o = *(*int32)(unsafe.Add(a, uint32(oy)+132))
	*(*int32)(unsafe.Add(a, uint32(a4o)+36)) = iS
	abQ = *(*int32)(unsafe.Add(a, uint32(oy)+112))
	abR = *(*int32)(unsafe.Add(a, uint32(abQ)+60))
	*(*int32)(unsafe.Add(a, uint32(abQ)+60)) = abP
	abS = oy + 112
	m.StepsLeft = c - 1
	abT = Fn1822(m, oy, a4m)
	a = m.M
	c = m.StepsLeft
	if abT == 0 {
		qs = xQ
		qt = iS
		qu = abR
		qv = abS
		goto aT
	}
	a4p = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(xQ))) = a4p
	a4q = *(*int32)(unsafe.Add(a, uint32(abS)))
	*(*int32)(unsafe.Add(a, uint32(a4q)+60)) = abR
	atv = base.I64_extend_i32_u(abT) | -489626271744
	if uint32(g) <= uint32(b+1) {
		n = d
		o = atv
		goto c
	}
	a4r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = a4r
	p = atv
	goto a
jT:
	a3U = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	a3V = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	a3W = *(*int32)(unsafe.Add(a, uint32(l2+a3U+a3V<<2)))
	a3X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bs3 = *(*int64)(unsafe.Add(a, uint32(e+a3X<<3)))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	xM = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a3Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	xN = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(xN-8))) = 4294967296
	abD = 12
	iR = xN - abD
	*(*int32)(unsafe.Add(a, uint32(iR))) = a3Y + 48
	*(*int32)(unsafe.Add(a, uint32(xM))) = iR
	abE = xN - 16
	*(*int32)(unsafe.Add(a, uint32(abE))) = abD
	a3Z = *(*int32)(unsafe.Add(a, uint32(aN)+132))
	*(*int32)(unsafe.Add(a, uint32(a3Z)+36)) = iR
	abF = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	abG = *(*int32)(unsafe.Add(a, uint32(abF)+60))
	*(*int32)(unsafe.Add(a, uint32(abF)+60)) = abE
	abH = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(abH)+88)) = a3W
	abI = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(abI)+100)) = uint32(bs3)
	a9 = abI + 100
	xO = abH + 88
	a30 = *(*int32)(unsafe.Add(a, uint32(xO)))
	a31 = *(*int32)(unsafe.Add(a, uint32(a30)))
	a32 = *(*int32)(unsafe.Add(a, uint32(a31)))
	xP = *(*int32)(unsafe.Add(a, uint32(a32)))
	abJ = 25494368
	if uint32(xP) < uint32(abJ) {
		goto rv
	}
	abK = abJ
rw:
	if uint32(xP) < 25494080 {
		goto rx
	}
	abL = abK
ry:
	a33 = base.I32_div_s(xP-abL, int32(24))
	switch a33 {
	case 0:
		goto rz
	case 1:
		goto rA
	case 2:
		goto rB
	case 3:
		goto rC
	case 4:
		goto rD
	case 5:
		goto rE
	case 6:
		goto rF
	case 7:
		goto rG
	case 8:
		goto rH
	case 9:
		goto rI
	case 10:
		goto rJ
	case 11:
		goto rK
	default:
		goto bV
	}
jS:
	aZL = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	aZM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aZN = *(*int32)(unsafe.Add(a, uint32(l2+aZL+aZM<<2)))
	aZO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	w8 = 3
	Zg = aZO << (uint(w8) % 32)
	bsM = *(*int64)(unsafe.Add(a, uint32(q+Zg)))
	bsN = *(*int64)(unsafe.Add(a, uint32(Zg+e)))
	aZP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	Zh = aZP << (uint(w8) % 32)
	bsO = *(*int64)(unsafe.Add(a, uint32(q+Zh)))
	bsP = *(*int64)(unsafe.Add(a, uint32(Zh+e)))
	aZQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bsQ = *(*int64)(unsafe.Add(a, uint32(e+aZQ<<(uint(w8)%32))))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Zi = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aZR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w9 = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	Zj = 8
	*(*int64)(unsafe.Add(a, uint32(w9-Zj))) = 4294967296
	Zk = 12
	nL = w9 - Zk
	*(*int32)(unsafe.Add(a, uint32(nL))) = aZR + 48
	*(*int32)(unsafe.Add(a, uint32(Zi))) = nL
	Zl = w9 - 16
	*(*int32)(unsafe.Add(a, uint32(Zl))) = Zk
	aZS = *(*int32)(unsafe.Add(a, uint32(r)+132))
	*(*int32)(unsafe.Add(a, uint32(aZS)+36)) = nL
	Zm = *(*int32)(unsafe.Add(a, uint32(r)+112))
	aZT = *(*int32)(unsafe.Add(a, uint32(Zm)+60))
	*(*int32)(unsafe.Add(a, uint32(Zm)+60)) = Zl
	Zn = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(Zn)+88)) = aZN
	Zo = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(Zo)+100)) = uint32(bsQ)
	Zp = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(Zp)+8)) = bsO | bsP
	Zq = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(Zq)+24)) = bsM | bsN
	u = Zo + 100
	N = Zp + Zj
	C = Zq + 24
	cI = 0
	aZU = m.G0
	t = aZU - 144
	m.G0 = t
	Zr = Zn + 88
	aZV = *(*int32)(unsafe.Add(a, uint32(Zr)))
	aZW = *(*int32)(unsafe.Add(a, uint32(aZV)))
	aZX = *(*int32)(unsafe.Add(a, uint32(aZW)))
	xa = *(*int32)(unsafe.Add(a, uint32(aZX)))
	Zs = 25494368
	if uint32(xa) < uint32(Zs) {
		goto rL
	}
	Zt = Zs
rM:
	if uint32(xa) < 25494080 {
		goto rN
	}
	Zu = Zt
rO:
	aZY = base.I32_div_s(xa-Zu, int32(24))
	switch aZY {
	case 0:
		goto rP
	case 1:
		goto rQ
	case 2:
		goto rR
	case 3:
		goto rS
	case 4:
		goto rT
	case 5:
		goto rU
	case 6:
		goto rV
	case 7:
		goto rW
	case 8:
		goto rX
	case 9:
		goto rY
	case 10:
		goto rZ
	case 11:
		goto r0
	default:
	}
	goto bV
jR:
	aZz = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	aZA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aZB = *(*int32)(unsafe.Add(a, uint32(l2+aZz+aZA<<2)))
	aZC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aZD = *(*int32)(unsafe.Add(a, uint32(e+aZC<<3)))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	iP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	w5 = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aZE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w6 = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(w6-8))) = 4294967296
	Za = 12
	iQ = w6 - Za
	*(*int32)(unsafe.Add(a, uint32(iQ))) = aZE + 48
	*(*int32)(unsafe.Add(a, uint32(w5))) = iQ
	Zb = w6 - 16
	*(*int32)(unsafe.Add(a, uint32(Zb))) = Za
	aZF = *(*int32)(unsafe.Add(a, uint32(iP)+132))
	*(*int32)(unsafe.Add(a, uint32(aZF)+36)) = iQ
	Zc = *(*int32)(unsafe.Add(a, uint32(iP)+112))
	Zd = *(*int32)(unsafe.Add(a, uint32(Zc)+60))
	*(*int32)(unsafe.Add(a, uint32(Zc)+60)) = Zb
	Ze = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(Ze)+88)) = aZB
	w7 = Ze + 88
	m.StepsLeft = c - 1
	Zf = Fn6056(m, iP, w7, aZD)
	a = m.M
	c = m.StepsLeft
	if Zf == 0 {
		goto r1
	}
	*(*int32)(unsafe.Add(a, uint32(w7))) = 0
	aZI = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(w5))) = aZI
	aZJ = *(*int32)(unsafe.Add(a, uint32(iP)+112))
	*(*int32)(unsafe.Add(a, uint32(aZJ)+60)) = Zd
	as4 = base.I64_extend_i32_u(Zf) | -498216206336
	if uint32(g) <= uint32(b+2) {
		n = d
		o = as4
		goto c
	}
	aZK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aZK
	p = as4
	goto a
jQ:
	aZd = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	Y0 = l2 + aZd
	aZe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	Y1 = 2
	aZf = *(*int32)(unsafe.Add(a, uint32(Y0+aZe<<(uint(Y1)%32))))
	aZg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Y2 = *(*int32)(unsafe.Add(a, uint32(Y0+aZg<<(uint(Y1)%32))))
	aZh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Y3 = *(*int32)(unsafe.Add(a, uint32(e+aZh<<3)))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Y4 = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aZi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w2 = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(w2-8))) = 4294967296
	w3 = 12
	nI = w2 - w3
	*(*int32)(unsafe.Add(a, uint32(nI))) = aZi + 48
	*(*int32)(unsafe.Add(a, uint32(Y4))) = nI
	Y5 = 16
	Y6 = w2 - Y5
	*(*int32)(unsafe.Add(a, uint32(Y6))) = w3
	aZj = *(*int32)(unsafe.Add(a, uint32(bo)+132))
	*(*int32)(unsafe.Add(a, uint32(aZj)+36)) = nI
	Y7 = *(*int32)(unsafe.Add(a, uint32(bo)+112))
	aZk = *(*int32)(unsafe.Add(a, uint32(Y7)+60))
	*(*int32)(unsafe.Add(a, uint32(Y7)+60)) = Y6
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bo + w3
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y2
	aZl = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = d + Y5
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aZl
	gs = *(*int32)(unsafe.Add(a, uint32(bo)+88))
	aZm = *(*int32)(unsafe.Add(a, uint32(Y2)))
	aZn = *(*int32)(unsafe.Add(a, uint32(aZm)))
	el = *(*int32)(unsafe.Add(a, uint32(aZn)+4))
	aZo = base.B2i32(gs == el)
	if gs == el {
		goto r2
	}
	aZp = *(*int32)(unsafe.Add(a, uint32(el)+792))
	*(*int32)(unsafe.Add(a, uint32(el)+792)) = aZp + 1
	*(*int32)(unsafe.Add(a, uint32(bo)+88)) = el
	aZq = *(*int32)(unsafe.Add(a, uint32(el)+4))
	*(*int32)(unsafe.Add(a, uint32(bo)+84)) = aZq
	nJ = bo
r3:
	if Y3 < 0 {
		goto r4
	}
	m.StepsLeft = c - 1
	aZr = Fn1183(m, bo, Y3, aZf)
	a = m.M
	c = m.StepsLeft
	nK = aZr
r5:
	if gs == el {
		goto ei
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(nJ)+88))
	*(*int32)(unsafe.Add(a, uint32(nJ)+88)) = gs
	if gs != 0 {
		goto r6
	}
	Y9 = 0
r7:
	*(*int32)(unsafe.Add(a, uint32(nJ)+84)) = Y9
	if w4 == 0 {
		goto ei
	}
	aZt = *(*int32)(unsafe.Add(a, uint32(w4)+792))
	*(*int32)(unsafe.Add(a, uint32(w4)+792)) = aZt - 1
ei:
	if nK == 0 {
		goto r8
	}
	EH = base.I64_extend_i32_u(nK) | -498216206336
	EI = G
r9:
	aZu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(aZu))) = aZv
	aZw = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(Y4))) = aZw
	aZx = *(*int32)(unsafe.Add(a, uint32(bo)+112))
	*(*int32)(unsafe.Add(a, uint32(aZx)+60)) = aZk
	if nK == 0 {
		goto sa
	}
	if uint32(g) <= uint32(b+3) {
		n = d
		o = EH
		goto c
	}
	aZy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aZy
	p = EH
	G = EI
	goto a
lR:
	aY2 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	aY3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	YT = *(*int32)(unsafe.Add(a, uint32(l2+aY2+aY3<<2)))
	aY4 = *(*int32)(unsafe.Add(a, uint32(b)))
	YU = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = YU
	iN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	w0 = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aY5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w1 = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(w1-8))) = 4294967296
	YV = 12
	iO = w1 - YV
	*(*int32)(unsafe.Add(a, uint32(iO))) = aY5 + 48
	*(*int32)(unsafe.Add(a, uint32(w0))) = iO
	YW = w1 - 16
	*(*int32)(unsafe.Add(a, uint32(YW))) = YV
	aY6 = *(*int32)(unsafe.Add(a, uint32(iN)+132))
	*(*int32)(unsafe.Add(a, uint32(aY6)+36)) = iO
	YX = *(*int32)(unsafe.Add(a, uint32(iN)+112))
	YY = *(*int32)(unsafe.Add(a, uint32(YX)+60))
	*(*int32)(unsafe.Add(a, uint32(YX)+60)) = YW
	aY7 = *(*int32)(unsafe.Add(a, uint32(YT)+4))
	m.StepsLeft = c - 1
	YZ = Fn1181(m, iN, aY4, aY7&YU, YT)
	a = m.M
	c = m.StepsLeft
	if YZ == 0 {
		goto sb
	}
	aZa = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(w0))) = aZa
	aZb = *(*int32)(unsafe.Add(a, uint32(iN)+112))
	*(*int32)(unsafe.Add(a, uint32(aZb)+60)) = YY
	as3 = base.I64_extend_i32_u(YZ) | -498216206336
	if uint32(g) <= uint32(b+6) {
		n = d
		o = as3
		goto c
	}
	aZc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	b = b + 8
	f = aZc
	p = as3
	goto a
lQ:
	aYI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	YH = l2 + aYI
	aYJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	YI = 2
	nF = *(*int32)(unsafe.Add(a, uint32(YH+aYJ<<(uint(YI)%32))))
	aYK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	YJ = *(*int32)(unsafe.Add(a, uint32(YH+aYK<<(uint(YI)%32))))
	YK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	YL = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aYL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	wY = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(wY-8))) = 4294967296
	YM = 12
	nG = wY - YM
	*(*int32)(unsafe.Add(a, uint32(nG))) = aYL + 48
	*(*int32)(unsafe.Add(a, uint32(YL))) = nG
	YN = 16
	YO = wY - YN
	*(*int32)(unsafe.Add(a, uint32(YO))) = YM
	aYM = *(*int32)(unsafe.Add(a, uint32(aW)+132))
	*(*int32)(unsafe.Add(a, uint32(aYM)+36)) = nG
	YP = *(*int32)(unsafe.Add(a, uint32(aW)+112))
	aYN = *(*int32)(unsafe.Add(a, uint32(YP)+60))
	*(*int32)(unsafe.Add(a, uint32(YP)+60)) = YO
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aW + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = YJ
	aYO = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = d + YN
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aYO
	nH = *(*int32)(unsafe.Add(a, uint32(aW)+88))
	aYP = *(*int32)(unsafe.Add(a, uint32(YJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(aYP)+4))
	if nH == iL {
		goto sc
	}
	aYS = *(*int32)(unsafe.Add(a, uint32(iL)+792))
	YQ = 1
	*(*int32)(unsafe.Add(a, uint32(iL)+792)) = aYS + YQ
	*(*int32)(unsafe.Add(a, uint32(aW)+88)) = iL
	aYT = *(*int32)(unsafe.Add(a, uint32(iL)+4))
	*(*int32)(unsafe.Add(a, uint32(aW)+84)) = aYT
	aYU = *(*int32)(unsafe.Add(a, uint32(nF)+4))
	m.StepsLeft = c - 1
	YR = Fn1633(m, aW, YK, aYU&YQ, J, nF)
	a = m.M
	c = m.StepsLeft
	wZ = *(*int32)(unsafe.Add(a, uint32(aW)+88))
	*(*int32)(unsafe.Add(a, uint32(aW)+88)) = nH
	if nH != 0 {
		goto sd
	}
	YS = 0
se:
	*(*int32)(unsafe.Add(a, uint32(aW)+84)) = YS
	if wZ == 0 {
		iM = YR
		goto ej
	}
	aYW = *(*int32)(unsafe.Add(a, uint32(wZ)+792))
	*(*int32)(unsafe.Add(a, uint32(wZ)+792)) = aYW - 1
	iM = YR
ej:
	if iM == 0 {
		goto sf
	}
	EF = base.I64_extend_i32_u(iM) | -498216206336
	EG = G
sg:
	aYX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aYY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(aYX))) = aYY
	aYZ = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(YL))) = aYZ
	aY0 = *(*int32)(unsafe.Add(a, uint32(aW)+112))
	*(*int32)(unsafe.Add(a, uint32(aY0)+60)) = aYN
	if iM == 0 {
		goto sh
	}
	if uint32(g) <= uint32(b+11) {
		n = d
		o = EF
		goto c
	}
	aY1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+11)))
	b = b + 13
	f = aY1
	p = EF
	G = EG
	goto a
lm:
	YD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(YD) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aYF = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	aYG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	YE = 2
	bsL = int64(*(*uint32)(unsafe.Add(a, uint32(l2+aYF+aYG<<(uint(YE)%32)))))
	YF = YD << 3
	*(*int64)(unsafe.Add(a, uint32(q+YF))) = -489626271744
	*(*int64)(unsafe.Add(a, uint32(YF+e))) = bsL
	YG = b + YE
	if uint32(g) <= uint32(YG) {
		b = YG
		f = 465
		goto a
	}
	aYH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aYH
	goto a
ll:
	YA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 15 < uint32(YA) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	YB = YA << 3
	*(*int64)(unsafe.Add(a, uint32(q+YB))) = 0
	*(*int64)(unsafe.Add(a, uint32(YB+e))) = -523986010112
	YC = b + 1
	if uint32(g) <= uint32(YC) {
		b = YC
		f = 465
		goto a
	}
	aYE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aYE
	goto a
lk:
	Yx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(Yx) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aYC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Yy = Yx << 3
	*(*int64)(unsafe.Add(a, uint32(q+Yy))) = -515396075520
	*(*int64)(unsafe.Add(a, uint32(Yy+e))) = base.I64_extend_i32_u(base.B2i32(aYC != 0))
	Yz = b + 2
	if uint32(g) <= uint32(Yz) {
		b = Yz
		f = 465
		goto a
	}
	aYD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aYD
	goto a
lj:
	Yt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(Yt) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aYz = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	aYA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Yu = 2
	bsK = *(*int64)(unsafe.Add(a, uint32(l2+aYz+aYA<<(uint(Yu)%32))))
	Yv = Yt << 3
	*(*int64)(unsafe.Add(a, uint32(q+Yv))) = 0
	*(*int64)(unsafe.Add(a, uint32(Yv+e))) = bsK
	Yw = b + Yu
	if uint32(g) <= uint32(Yw) {
		b = Yw
		f = 465
		goto a
	}
	aYB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aYB
	goto a
lg:
	if uint32(g) <= uint32(b) {
		goto si
	}
	aYy = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	b = b + 2
	f = aYy
	p = -523986010112
	goto a
jn:
	aYq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bsJ = *(*int64)(unsafe.Add(a, uint32(e+aYq<<3)))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	iJ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	wV = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aYr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	wW = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(wW-8))) = 4294967296
	Yn = 12
	iK = wW - Yn
	*(*int32)(unsafe.Add(a, uint32(iK))) = aYr + 48
	*(*int32)(unsafe.Add(a, uint32(wV))) = iK
	Yo = wW - 16
	*(*int32)(unsafe.Add(a, uint32(Yo))) = Yn
	aYs = *(*int32)(unsafe.Add(a, uint32(iJ)+132))
	*(*int32)(unsafe.Add(a, uint32(aYs)+36)) = iK
	Yp = *(*int32)(unsafe.Add(a, uint32(iJ)+112))
	Yq = *(*int32)(unsafe.Add(a, uint32(Yp)+60))
	*(*int32)(unsafe.Add(a, uint32(Yp)+60)) = Yo
	Yr = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(Yr)+88)) = uint32(bsJ)
	wX = Yr + 88
	m.StepsLeft = c - 1
	Ys = Fn6686(m, iJ, wX)
	a = m.M
	c = m.StepsLeft
	if Ys == 0 {
		goto sj
	}
	*(*int32)(unsafe.Add(a, uint32(wX))) = 0
	aYv = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = aYv
	aYw = *(*int32)(unsafe.Add(a, uint32(iJ)+112))
	*(*int32)(unsafe.Add(a, uint32(aYw)+60)) = Yq
	as2 = base.I64_extend_i32_u(Ys) | -498216206336
	if uint32(g) <= uint32(b+2) {
		n = d
		o = as2
		goto c
	}
	aYx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aYx
	p = as2
	goto a
kY:
	Yk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(Yk) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aYn = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aYo = *(*int32)(unsafe.Add(a, uint32(e+aYn<<3)))
	as1 = *(*int64)(unsafe.Add(a, uint32(aYo+16)))
	if base.I32_wrap_i64(as1)&1 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Yl = Yk << 3
	*(*int64)(unsafe.Add(a, uint32(q+Yl))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(Yl+e))) = int64(uint64(as1)>>5) & 134217727
	Ym = b + 2
	if uint32(g) <= uint32(Ym) {
		b = Ym
		f = 465
		goto a
	}
	aYp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aYp
	goto a
kX:
	aYk = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aYl = *(*int32)(unsafe.Add(a, uint32(e+aYk<<3)))
	asZ = *(*int64)(unsafe.Add(a, uint32(aYl+16)))
	if base.I32_wrap_i64(asZ)&1 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	as0 = int64(uint64(asZ)>>5)&134217727 | -541165879296
	if uint32(g) <= uint32(b+1) {
		n = d
		o = as0
		goto c
	}
	aYm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aYm
	p = as0
	goto a
jD:
	wT = b + 1
	aX9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Yj = *(*int32)(unsafe.Add(a, uint32(e+aX9<<3)))
	aYa = *(*int32)(unsafe.Add(a, uint32(Yj)))
	aYb = *(*int32)(unsafe.Add(a, uint32(aYa)))
	aYc = *(*int32)(unsafe.Add(a, uint32(aYb)))
	if aYc != 25358736 {
		goto sk
	}
	aYe = *(*int32)(unsafe.Add(a, uint32(Yj)+12))
	wU = aYe - 16
	aYf = *(*int32)(unsafe.Add(a, uint32(wU)+12))
	aYg = *(*int32)(unsafe.Add(a, uint32(wU)+4))
	if aYf != aYg {
		goto sl
	}
	aYi = int32(*(*uint8)(unsafe.Add(a, uint32(wU))))
	asY = base.I64_extend_i32_u(base.B2i32(aYi&128 == 0)) | -515396075520
	if uint32(g) <= uint32(wT) {
		n = d
		o = asY
		goto c
	}
	aYj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aYj
	p = asY
	goto a
jA:
	aWV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	XF = *(*int32)(unsafe.Add(a, uint32(e+aWV<<3)))
	aWW = *(*int32)(unsafe.Add(a, uint32(XF)+12))
	aWX = int32(*(*uint8)(unsafe.Add(a, uint32(aWW-16))))
	if aWX&128 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aWY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	XG = 3
	iB = *(*int32)(unsafe.Add(a, uint32(e+aWY<<(uint(XG)%32))))
	aWZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	iC = *(*int32)(unsafe.Add(a, uint32(e+aWZ<<(uint(XG)%32))))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	wF = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aW0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	wG = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(wG-8))) = 4294967296
	XH = 12
	iD = wG - XH
	*(*int32)(unsafe.Add(a, uint32(iD))) = aW0 + 48
	*(*int32)(unsafe.Add(a, uint32(wF))) = iD
	XI = wG - 16
	*(*int32)(unsafe.Add(a, uint32(XI))) = XH
	aW1 = *(*int32)(unsafe.Add(a, uint32(aa)+132))
	*(*int32)(unsafe.Add(a, uint32(aW1)+36)) = iD
	XJ = *(*int32)(unsafe.Add(a, uint32(aa)+112))
	XK = *(*int32)(unsafe.Add(a, uint32(XJ)+60))
	*(*int32)(unsafe.Add(a, uint32(XJ)+60)) = XI
	XL = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(XL)+88)) = XF
	gn = XL + 88
	gp = m.G0
	aM = gp + -64
	m.G0 = aM
	aW2 = *(*int32)(unsafe.Add(a, _consts[15]))
	if aW2 == 0 {
		goto l
	}
	gq = *(*int32)(unsafe.Add(a, uint32(gn)))
	wH = *(*int32)(unsafe.Add(a, uint32(gq)))
	XM = *(*int32)(unsafe.Add(a, uint32(wH)))
	XN = *(*int32)(unsafe.Add(a, uint32(XM)))
	aW3 = int32(*(*uint8)(unsafe.Add(a, uint32(wH)+4)))
	if aW3&48 != 0 {
		goto sm
	}
	aXK = int32(*(*uint8)(unsafe.Add(a, uint32(XN)+4)))
	if aXK&16 == 0 {
		goto l
	}
ad:
	X3 = *(*int32)(unsafe.Add(a, uint32(gn)))
	aXL = *(*int32)(unsafe.Add(a, uint32(X3)+12))
	X4 = aXL - 16
	gr = *(*int32)(unsafe.Add(a, uint32(X4)+12))
	if 0 <= iB {
		goto sn
	}
	X6 = iB + gr
	X7 = 0
	if X7 < X6 {
		goto so
	}
	X8 = X7
sp:
	wR = X8
sq:
	ck = *(*int32)(unsafe.Add(a, _consts[15]))
	if 0 <= iC {
		goto sr
	}
	Ya = gr + iC
	Yb = 0
	if Yb < Ya {
		goto ss
	}
	Yc = Yb
st:
	nA = Yc
su:
	if uint32(wR) < uint32(nA) {
		goto sv
	}
	iH = nA
sw:
	nB = nA - iH
	Yd = *(*int32)(unsafe.Add(a, uint32(X4)+4))
	if uint32(Yd) <= uint32(iH) {
		goto ek
	}
	Ye = Yd - iH
	if uint32(nB) < uint32(Ye) {
		goto sx
	}
	iI = Ye
sy:
	if iI == 0 {
		goto ek
	}
	aXM = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	Yf = *(*int32)(unsafe.Add(a, uint32(aXM-8)))
	if uint32(Yf) < uint32(iI) {
		goto sz
	}
sA:
	m.StepsLeft = c - 1
	Fn1182(m, ck, X3, iH, iI)
	a = m.M
	c = m.StepsLeft
ek:
	if nB < 0 {
		goto sB
	}
sC:
	aXX = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	*(*int32)(unsafe.Add(a, uint32(aXX-4))) = nB
	aXY = *(*int32)(unsafe.Add(a, _consts[15]))
	nE = aXY
el:
	m.G0 = aM - -64
	if nE == 0 {
		goto sD
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = 0
	aX6 = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(wF))) = aX6
	aX7 = *(*int32)(unsafe.Add(a, uint32(aa)+112))
	*(*int32)(unsafe.Add(a, uint32(aX7)+60)) = XK
	asX = base.I64_extend_i32_u(nE) | -498216206336
	if uint32(g) <= uint32(b+4) {
		n = d
		o = asX
		goto c
	}
	aX8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	b = b + 6
	f = aX8
	p = asX
	goto a
jz:
	aWn = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bJ = *(*int32)(unsafe.Add(a, uint32(e+aWn<<3)))
	Xq = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	wy = Xq - 16
	aWo = int32(*(*uint16)(unsafe.Add(a, uint32(wy))))
	if aWo&402 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Xr = *(*int32)(unsafe.Add(a, uint32(wy)+12))
	aWp = *(*int32)(unsafe.Add(a, uint32(wy)+4))
	if Xr != aWp {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	if Xr == 0 {
		goto sE
	}
	bsD = *(*int64)(unsafe.Add(a, uint32(Xq)))
	Xs = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	wz = Xs - 16
	ns = *(*int32)(unsafe.Add(a, uint32(wz)+4))
	if ns == 1 {
		goto em
	}
	Xt = *(*int32)(unsafe.Add(a, uint32(wz)))
	if Xt&2 != 0 {
		goto em
	}
	if 4292870144 <= uint32(Xt) {
		goto sF
	}
	cj = wz
	Xv = Xs
sG:
	asP = *(*int64)(unsafe.Add(a, uint32(Xv)))
	if uint64(asP) < 18446743571198377984 {
		goto az
	}
	iz = base.I32_wrap_i64(asP)
	nt = iz & -1048576
	aWq = *(*int32)(unsafe.Add(a, uint32(nt)))
	if aWq != 0 {
		goto az
	}
	wA = *(*int32)(unsafe.Add(a, uint32(nt)+32))
	aWr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(wA)+8))))
	if aWr == 0 {
		goto az
	}
	aWs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nt+int32(uint32(iz)>>6)&16380-192)))))
	if int32(uint32(aWs)>>(uint(int32(uint32(iz)>>3))%32))&1 != 0 {
		goto az
	}
	aWt = int32(*(*uint8)(unsafe.Add(a, uint32(wA)+16)))
	if aWt == 1 {
		goto sH
	}
sI:
	aWy = *(*int32)(unsafe.Add(a, uint32(wA)+4))
	aWz = int32(*(*uint8)(unsafe.Add(a, uint32(iz&-4096)+4)))
	aWA = *(*int32)(unsafe.Add(a, uint32(aWz<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, aWy, iz, aWA)
	a = m.M
	c = m.StepsLeft
az:
	aWB = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aWB + 2097152
	aWC = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	Xw = 1
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = aWC - Xw
	aWD = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = aWD - Xw
	wB = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	Xx = 8
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = wB + Xx
	bsE = *(*int64)(unsafe.Add(a, uint32(cj)))
	bsF = *(*int64)(unsafe.Add(a, uint32(cj)+8))
	*(*int64)(unsafe.Add(a, uint32(wB))) = bsF
	*(*int64)(unsafe.Add(a, uint32(wB-Xx))) = bsE
sJ:
	aWS = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	XE = aWS - 16
	aWT = *(*int32)(unsafe.Add(a, uint32(XE)+4))
	*(*int32)(unsafe.Add(a, uint32(XE)+12)) = aWT
	EE = bsD
sK:
	if uint32(g) <= uint32(b+1) {
		n = d
		o = EE
		goto c
	}
	aWU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aWU
	p = EE
	goto a
jy:
	aV3 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ix = *(*int32)(unsafe.Add(a, uint32(e+aV3<<3)))
	Xj = *(*int32)(unsafe.Add(a, uint32(ix)+12))
	wv = Xj - 16
	aV4 = int32(*(*uint16)(unsafe.Add(a, uint32(wv))))
	if aV4&402 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	np = *(*int32)(unsafe.Add(a, uint32(wv)+12))
	aV5 = *(*int32)(unsafe.Add(a, uint32(wv)+4))
	if np != aV5 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	if np == 0 {
		goto sL
	}
	bsC = *(*int64)(unsafe.Add(a, uint32(Xj+np<<3-8)))
	nq = np - 1
	aV6 = *(*int32)(unsafe.Add(a, uint32(ix)+12))
	Xk = aV6 - 16
	Xl = *(*int32)(unsafe.Add(a, uint32(Xk)+4))
	if uint32(nq) < uint32(Xl) {
		goto sM
	}
	Xo = Xk
sN:
	*(*int32)(unsafe.Add(a, uint32(Xo)+4)) = nq
	aWk = *(*int32)(unsafe.Add(a, uint32(ix)+12))
	Xp = aWk - 16
	aWl = *(*int32)(unsafe.Add(a, uint32(Xp)+4))
	*(*int32)(unsafe.Add(a, uint32(Xp)+12)) = aWl
	ED = bsC
sO:
	if uint32(g) <= uint32(b+1) {
		n = d
		o = ED
		goto c
	}
	aWm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aWm
	p = ED
	goto a
lp:
	aVT = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aVU = *(*int32)(unsafe.Add(a, uint32(e+aVT<<3)))
	aVV = *(*int32)(unsafe.Add(a, uint32(aVU)))
	aVW = *(*int32)(unsafe.Add(a, uint32(aVV)))
	wt = *(*int32)(unsafe.Add(a, uint32(aVW)))
	Xh = *(*int32)(unsafe.Add(a, uint32(wt)+4))
	if Xh&524288 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	if base.B2i32(wt != 25515568)&base.B2i32(wt != 25515592) == 0 {
		goto sP
	}
	aV0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aV1 = *(*int32)(unsafe.Add(a, uint32(aV0)+112))
	Xi = *(*int32)(unsafe.Add(a, uint32(aV1)+uint32(_consts[2])))
	if Xh&64 != 0 {
		wu = Xi + 2112
		goto en
	}
	wu = Xi + 2116
en:
	bsB = int64(*(*uint32)(unsafe.Add(a, uint32(wu))))
	asN = bsB | -489626271744
	if uint32(g) <= uint32(b+1) {
		n = d
		o = asN
		goto c
	}
	aV2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aV2
	p = asN
	goto a
id:
	Xc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 15 < uint32(Xc) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aVR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Xd = aVR << 3
	bsz = *(*int64)(unsafe.Add(a, uint32(q+Xd)))
	bsA = *(*int64)(unsafe.Add(a, uint32(Xd+e)))
	EC = bsz | bsA
	if uint64(EC) < 18446743528248705024 {
		goto sQ
	}
	ht = base.F64_convert_i32_s(base.I32_wrap_i64(EC))
sR:
	if base.F64_lt(ht, float64(0))|base.F64_ge(ht, float64(4.294967296e+09))|base.F64_ne(ht, base.F64_trunc(ht)) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Xe = 3
	Xf = Xc << (uint(Xe) % 32)
	*(*int64)(unsafe.Add(a, uint32(q+Xf))) = -498216206336
	*(*int64)(unsafe.Add(a, uint32(Xf+e))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ht))
	Xg = b + Xe
	if uint32(g) <= uint32(Xg) {
		b = Xg
		f = 465
		goto a
	}
	aVS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aVS
	goto a
iW:
	aVO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	W7 = 3
	W8 = *(*int32)(unsafe.Add(a, uint32(e+aVO<<(uint(W7)%32))))
	aVP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	W9 = *(*int32)(unsafe.Add(a, uint32(e+aVP<<(uint(W7)%32))))
	Xa = -125
	if base.B2i32(W8 == W9)|base.B2i32(uint32(W8) < uint32(Xa))|base.B2i32(uint32(W9) < uint32(Xa)) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Xb = b + 2
	if uint32(g) <= uint32(Xb) {
		b = Xb
		f = 465
		goto a
	}
	aVQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aVQ
	goto a
kx:
	aVM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	W6 = aVM << 3
	bsx = *(*int64)(unsafe.Add(a, uint32(q+W6)))
	bsy = *(*int64)(unsafe.Add(a, uint32(W6+e)))
	EB = bsx | bsy
	if uint64(EB) < 18446743528248705024 {
		goto sS
	}
	hs = base.F64_convert_i32_s(base.I32_wrap_i64(EB))
sT:
	if base.F64_ne(hs, hs)|base.F64_ne(hs, base.F64_trunc(hs)) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	asM = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(hs)) | -541165879296
	if uint32(g) <= uint32(b+1) {
		n = d
		o = asM
		goto c
	}
	aVN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aVN
	p = asM
	goto a
kw:
	aVB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	WY = 3
	aVC = *(*int32)(unsafe.Add(a, uint32(e+aVB<<(uint(WY)%32))))
	aVD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bsw = *(*int64)(unsafe.Add(a, uint32(e+aVD<<(uint(WY)%32))))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	iv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	wq = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aVE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	wr = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	WZ = 8
	*(*int64)(unsafe.Add(a, uint32(wr-WZ))) = 4294967296
	W0 = 12
	iw = wr - W0
	*(*int32)(unsafe.Add(a, uint32(iw))) = aVE + 48
	*(*int32)(unsafe.Add(a, uint32(wq))) = iw
	W1 = wr - 16
	*(*int32)(unsafe.Add(a, uint32(W1))) = W0
	aVF = *(*int32)(unsafe.Add(a, uint32(iv)+132))
	*(*int32)(unsafe.Add(a, uint32(aVF)+36)) = iw
	W2 = *(*int32)(unsafe.Add(a, uint32(iv)+112))
	W3 = *(*int32)(unsafe.Add(a, uint32(W2)+60))
	*(*int32)(unsafe.Add(a, uint32(W2)+60)) = W1
	W4 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(W4)+124)) = uint32(bsw)
	W5 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(W5)+8)) = -523986010112
	ws = W4 + 124
	no = W5 + WZ
	m.StepsLeft = c - 1
	aVG = Fn1777(m, iv, ws, aVC, no)
	a = m.M
	c = m.StepsLeft
	if aVG == 0 {
		goto sU
	}
	asL = *(*int64)(unsafe.Add(a, uint32(no)))
	*(*int64)(unsafe.Add(a, uint32(no))) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(ws))) = 0
	aVJ = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = aVJ
	aVK = *(*int32)(unsafe.Add(a, uint32(iv)+112))
	*(*int32)(unsafe.Add(a, uint32(aVK)+60)) = W3
	if uint32(g) <= uint32(b+2) {
		n = d
		o = asL
		goto c
	}
	aVL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aVL
	p = asL
	goto a
kv:
	WW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 26 <= uint32(WW) {
		goto ne
	}
	aVy = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	WX = aVy << 3
	bsu = *(*int64)(unsafe.Add(a, uint32(q+WX)))
	bsv = *(*int64)(unsafe.Add(a, uint32(WX+e)))
	EA = bsu | bsv
	if uint64(EA) < 18446743528248705024 {
		goto sV
	}
	awd = base.F64_convert_i32_s(base.I32_wrap_i64(EA))
sW:
	aVz = *(*int32)(unsafe.Add(a, uint32(WW<<2)+uint32(_consts[16])))
	m.StepsLeft = c - 1
	GJ = m.T0[aVz].(func(*base.Module, float64) float64)(m, awd)
	a = m.M
	c = m.StepsLeft
	if base.F64_ne(GJ, GJ) != 0 {
		goto sX
	}
	awe = GJ
sY:
	asK = base.I64_reinterpret_f64(awe)
	if uint32(g) <= uint32(b+2) {
		n = d
		o = asK
		goto c
	}
	aVA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aVA
	p = asK
	goto a
ku:
	aVv = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aVw = *(*int32)(unsafe.Add(a, uint32(e+aVv<<3)))
	wn = *(*int32)(unsafe.Add(a, uint32(aVw)+12))
	wo = *(*int32)(unsafe.Add(a, uint32(wn-12)))
	if wo == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	qY = *(*int64)(unsafe.Add(a, uint32(wn)))
	if 18446743536838639615 < uint64(qY) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	if uint64(qY) < 18446743528248705024 {
		goto sZ
	}
	GI = base.F64_convert_i32_s(base.I32_wrap_i64(qY))
s0:
	if wo != 1 {
		goto s1
	}
	rp = GI
s2:
	if base.F64_ne(rp, rp) != 0 {
		goto s3
	}
	awc = rp
s4:
	asJ = base.I64_reinterpret_f64(awc)
	if uint32(g) <= uint32(b+2) {
		n = d
		o = asJ
		goto c
	}
	aVx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aVx
	p = asJ
	goto a
kt:
	aVr = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aVs = *(*int32)(unsafe.Add(a, uint32(e+aVr<<3)))
	wj = *(*int32)(unsafe.Add(a, uint32(aVs)+12))
	wk = *(*int32)(unsafe.Add(a, uint32(wj-12)))
	if wk == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	asE = *(*int64)(unsafe.Add(a, uint32(wj)))
	if asE&-4294967296 != -541165879296 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	WM = base.I32_wrap_i64(asE)
	if wk != 1 {
		goto s5
	}
	WR = WM
s6:
	asG = base.I64_extend_i32_u(WR) | -541165879296
	if uint32(g) <= uint32(b+2) {
		n = d
		o = asG
		goto c
	}
	aVu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aVu
	p = asG
	goto a
ks:
	WF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if 15 < uint32(WF) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	WG = b + 4
	aVo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	WH = aVo << 3
	bsq = *(*int64)(unsafe.Add(a, uint32(q+WH)))
	bsr = *(*int64)(unsafe.Add(a, uint32(WH+e)))
	Ey = bsq | bsr
	if uint64(Ey) < 18446743528248705024 {
		goto s7
	}
	cL = base.F64_convert_i32_s(base.I32_wrap_i64(Ey))
s8:
	aVp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	WI = aVp << 3
	bss = *(*int64)(unsafe.Add(a, uint32(q+WI)))
	bst = *(*int64)(unsafe.Add(a, uint32(WI+e)))
	Ez = bss | bst
	if uint64(Ez) < 18446743528248705024 {
		goto s9
	}
	cM = base.F64_convert_i32_s(base.I32_wrap_i64(Ez))
ta:
	if base.F64_ne(cL, cL)|base.F64_ne(cM, cM) == 0 {
		goto tb
	}
tc:
	GH = math.Float64frombits(uint64(0x7ff8000000000000))
eo:
	WL = WF << 3
	*(*int64)(unsafe.Add(a, uint32(q+WL))) = 0
	*(*float64)(unsafe.Add(a, uint32(WL+e))) = GH
	if uint32(g) <= uint32(WG) {
		b = WG
		f = 465
		goto a
	}
	aVq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	b = b + 6
	f = aVq
	goto a
kq:
	aVm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	WE = aVm << 3
	bso = *(*int64)(unsafe.Add(a, uint32(q+WE)))
	bsp = *(*int64)(unsafe.Add(a, uint32(WE+e)))
	Ex = bso | bsp
	if uint64(Ex) < 18446743528248705024 {
		goto td
	}
	hr = base.F64_convert_i32_s(base.I32_wrap_i64(Ex))
te:
	if base.F64_eq(hr, float64(0))&base.B2i32(base.I64_reinterpret_f64(hr) < 0)|base.F64_ne(hr, base.F64_trunc(hr)) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	asB = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(hr)) | -541165879296
	if uint32(g) <= uint32(b+1) {
		n = d
		o = asB
		goto c
	}
	aVn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aVn
	p = asB
	goto a
kp:
	aVk = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	WD = aVk << 3
	bsm = *(*int64)(unsafe.Add(a, uint32(q+WD)))
	bsn = *(*int64)(unsafe.Add(a, uint32(WD+e)))
	Ew = bsm | bsn
	if uint64(Ew) < 18446743528248705024 {
		goto tf
	}
	rm = base.F64_convert_i32_s(base.I32_wrap_i64(Ew))
tg:
	if base.F64_eq(rm, float64(0))&base.B2i32(base.I64_reinterpret_f64(rm) < 0) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	GG = base.F64_trunc(rm)
	if base.F64_ne(GG, GG) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	asA = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(GG)) | -541165879296
	if uint32(g) <= uint32(b+1) {
		n = d
		o = asA
		goto c
	}
	aVl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aVl
	p = asA
	goto a
ko:
	aVi = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	WC = aVi << 3
	bsk = *(*int64)(unsafe.Add(a, uint32(q+WC)))
	bsl = *(*int64)(unsafe.Add(a, uint32(WC+e)))
	Ev = bsk | bsl
	if uint64(Ev) < 18446743528248705024 {
		goto th
	}
	rl = base.F64_convert_i32_s(base.I32_wrap_i64(Ev))
ti:
	if base.F64_gt(rl, float64(-1))&base.B2i32(base.I64_reinterpret_f64(rl) < 0) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	GF = base.F64_ceil(rl)
	if base.F64_ne(GF, GF) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	asz = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(GF)) | -541165879296
	if uint32(g) <= uint32(b+1) {
		n = d
		o = asz
		goto c
	}
	aVj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aVj
	p = asz
	goto a
kn:
	aVg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	WB = aVg << 3
	bsi = *(*int64)(unsafe.Add(a, uint32(q+WB)))
	bsj = *(*int64)(unsafe.Add(a, uint32(WB+e)))
	Eu = bsi | bsj
	if uint64(Eu) < 18446743528248705024 {
		goto tj
	}
	rk = base.F64_convert_i32_s(base.I32_wrap_i64(Eu))
tk:
	if base.F64_eq(rk, float64(0))&base.B2i32(base.I64_reinterpret_f64(rk) < 0) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	GE = base.F64_floor(rk)
	if base.F64_ne(GE, GE) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	asy = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(GE)) | -541165879296
	if uint32(g) <= uint32(b+1) {
		n = d
		o = asy
		goto c
	}
	aVh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aVh
	p = asy
	goto a
km:
	aVe = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	WA = aVe << 3
	bsg = *(*int64)(unsafe.Add(a, uint32(q+WA)))
	bsh = *(*int64)(unsafe.Add(a, uint32(WA+e)))
	Et = bsg | bsh
	if uint64(Et) < 18446743528248705024 {
		goto tl
	}
	rj = base.F64_convert_i32_s(base.I32_wrap_i64(Et))
tm:
	if base.F64_ne(rj, rj) != 0 {
		goto tn
	}
	av2 = rj
to:
	asx = base.I64_reinterpret_f64(av2)
	if uint32(g) <= uint32(b+1) {
		n = d
		o = asx
		goto c
	}
	aVf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aVf
	p = asx
	goto a
kl:
	aVc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Wz = aVc << 3
	bse = *(*int64)(unsafe.Add(a, uint32(q+Wz)))
	bsf = *(*int64)(unsafe.Add(a, uint32(Wz+e)))
	Es = bse | bsf
	if uint64(Es) < 18446743528248705024 {
		goto tp
	}
	ri = base.F64_convert_i32_s(base.I32_wrap_i64(Es))
tq:
	if base.F64_ne(ri, ri) != 0 {
		goto tr
	}
	av1 = ri
ts:
	asw = base.I64_reinterpret_f64(av1)
	if uint32(g) <= uint32(b+1) {
		n = d
		o = asw
		goto c
	}
	aVd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aVd
	p = asw
	goto a
kk:
	aVa = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Wy = aVa << 3
	bsc = *(*int64)(unsafe.Add(a, uint32(q+Wy)))
	bsd = *(*int64)(unsafe.Add(a, uint32(Wy+e)))
	Er = bsc | bsd
	if uint64(Er) < 18446743528248705024 {
		goto tt
	}
	rh = base.F64_convert_i32_s(base.I32_wrap_i64(Er))
tu:
	if base.F64_ne(rh, rh) != 0 {
		goto tv
	}
	av0 = rh
tw:
	asv = base.I64_reinterpret_f64(av0)
	if uint32(g) <= uint32(b+1) {
		n = d
		o = asv
		goto c
	}
	aVb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aVb
	p = asv
	goto a
kj:
	aU7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Ww = aU7 << 3
	br8 = *(*int64)(unsafe.Add(a, uint32(q+Ww)))
	br9 = *(*int64)(unsafe.Add(a, uint32(Ww+e)))
	Ep = br8 | br9
	if uint64(Ep) < 18446743528248705024 {
		goto tx
	}
	avX = base.F64_convert_i32_s(base.I32_wrap_i64(Ep))
ty:
	aU8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Wx = aU8 << 3
	bsa = *(*int64)(unsafe.Add(a, uint32(q+Wx)))
	bsb = *(*int64)(unsafe.Add(a, uint32(Wx+e)))
	Eq = bsa | bsb
	if uint64(Eq) < 18446743528248705024 {
		goto tz
	}
	avY = base.F64_convert_i32_s(base.I32_wrap_i64(Eq))
tA:
	m.StepsLeft = c - 1
	GD = Fn10830(m, avX, avY)
	a = m.M
	c = m.StepsLeft
	if base.F64_ne(GD, GD) != 0 {
		goto tB
	}
	avZ = GD
tC:
	asu = base.I64_reinterpret_f64(avZ)
	if uint32(g) <= uint32(b+2) {
		n = d
		o = asu
		goto c
	}
	aU9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aU9
	p = asu
	goto a
ki:
	aU2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Ws = aU2 << 3
	br0 = *(*int64)(unsafe.Add(a, uint32(q+Ws)))
	br1 = *(*int64)(unsafe.Add(a, uint32(Ws+e)))
	El = br0 | br1
	if uint64(El) < 18446743528248705024 {
		goto tD
	}
	hl = base.F64_convert_i32_s(base.I32_wrap_i64(El))
tE:
	aU3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	Wt = aU3 << 3
	br2 = *(*int64)(unsafe.Add(a, uint32(q+Wt)))
	br3 = *(*int64)(unsafe.Add(a, uint32(Wt+e)))
	Em = br2 | br3
	if uint64(Em) < 18446743528248705024 {
		goto tF
	}
	hm = base.F64_convert_i32_s(base.I32_wrap_i64(Em))
tG:
	aU4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	Wu = aU4 << 3
	br4 = *(*int64)(unsafe.Add(a, uint32(q+Wu)))
	br5 = *(*int64)(unsafe.Add(a, uint32(Wu+e)))
	En = br4 | br5
	if uint64(En) < 18446743528248705024 {
		goto tH
	}
	hn = base.F64_convert_i32_s(base.I32_wrap_i64(En))
tI:
	aU5 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Wv = aU5 << 3
	br6 = *(*int64)(unsafe.Add(a, uint32(q+Wv)))
	br7 = *(*int64)(unsafe.Add(a, uint32(Wv+e)))
	Eo = br6 | br7
	if uint64(Eo) < 18446743528248705024 {
		goto tJ
	}
	ho = base.F64_convert_i32_s(base.I32_wrap_i64(Eo))
tK:
	hp = base.F64_abs(ho)
	if base.F64_eq(hp, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		dK = math.Float64frombits(uint64(0x7ff0000000000000))
		goto aA
	}
	avC = math.Float64frombits(uint64(0x7ff0000000000000))
	lk = base.F64_abs(hl)
	if base.F64_eq(lk, avC) != 0 {
		dK = avC
		goto aA
	}
	avD = math.Float64frombits(uint64(0x7ff0000000000000))
	ll = base.F64_abs(hm)
	if base.F64_eq(ll, avD) != 0 {
		dK = avD
		goto aA
	}
	avE = math.Float64frombits(uint64(0x7ff0000000000000))
	lm = base.F64_abs(hn)
	if base.F64_eq(lm, avE) != 0 {
		dK = avE
		goto aA
	}
	if base.F64_ne(ho, ho)|base.F64_ne(hl, hl)|(base.F64_ne(hn, hn)|base.F64_ne(hm, hm)) != 0 {
		dK = math.Float64frombits(uint64(0x7ff8000000000000))
		goto aA
	}
	avF = float64(0)
	if base.F64_lt(ho, avF)|base.F64_gt(ho, avF) != 0 {
		goto tL
	}
	avI = float64(0)
	if base.F64_lt(hl, avI)|base.F64_gt(hl, avI) == 0 {
		goto tM
	}
	avJ = float64(0)
	avK = float64(1)
tN:
	avL = base.F64_div(avJ, lk)
	hq = lk
	rc = base.F64_add(base.F64_mul(avL, base.F64_mul(avK, avL)), float64(1))
tO:
	if base.F64_gt(ll, hq) != 0 {
		avP = hq
		avQ = rc
		goto ep
	}
	if base.F64_ne(hq, float64(0)) != 0 {
		goto tP
	}
	avO = rc
tQ:
	eU = hq
	rd = avO
tR:
	if base.F64_lt(eU, lm) != 0 {
		avT = eU
		avU = rd
		goto eq
	}
	if base.F64_eq(eU, float64(0)) != 0 {
		rf = eU
		rg = rd
		goto ch
	}
	avS = base.F64_div(lm, eU)
	rf = eU
	rg = base.F64_add(rd, base.F64_mul(avS, avS))
ch:
	dK = base.F64_mul(rf, base.F64_sqrt(rg))
aA:
	if base.F64_ne(dK, dK) != 0 {
		goto tS
	}
	avW = dK
tT:
	ast = base.I64_reinterpret_f64(avW)
	if uint32(g) <= uint32(b+4) {
		n = d
		o = ast
		goto c
	}
	aU6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	b = b + 6
	f = aU6
	p = ast
	goto a
kh:
	Gx = math.Float64frombits(uint64(0x7ff0000000000000))
	Wo = 3
	aUY = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Wp = aUY << (uint(Wo) % 32)
	brU = *(*int64)(unsafe.Add(a, uint32(q+Wp)))
	brV = *(*int64)(unsafe.Add(a, uint32(Wp+e)))
	Ei = brU | brV
	if uint64(Ei) < 18446743528248705024 {
		goto tU
	}
	hg = base.F64_convert_i32_s(base.I32_wrap_i64(Ei))
tV:
	hh = base.F64_abs(hg)
	if base.F64_eq(hh, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		lj = Gx
		goto a2
	}
	aUZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Wq = aUZ << 3
	brW = *(*int64)(unsafe.Add(a, uint32(q+Wq)))
	brX = *(*int64)(unsafe.Add(a, uint32(Wq+e)))
	Ej = brW | brX
	if uint64(Ej) < 18446743528248705024 {
		goto tW
	}
	hi = base.F64_convert_i32_s(base.I32_wrap_i64(Ej))
tX:
	lh = base.F64_abs(hi)
	if base.F64_eq(lh, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		lj = Gx
		goto a2
	}
	aU0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	Wr = aU0 << 3
	brY = *(*int64)(unsafe.Add(a, uint32(q+Wr)))
	brZ = *(*int64)(unsafe.Add(a, uint32(Wr+e)))
	Ek = brY | brZ
	if uint64(Ek) < 18446743528248705024 {
		goto tY
	}
	hj = base.F64_convert_i32_s(base.I32_wrap_i64(Ek))
tZ:
	li = base.F64_abs(hj)
	if base.F64_eq(li, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		lj = Gx
		goto a2
	}
	if base.F64_ne(hg, hg)|base.F64_ne(hi, hi)|base.F64_ne(hj, hj) == 0 {
		goto t0
	}
t1:
	lj = math.Float64frombits(uint64(0x7ff8000000000000))
a2:
	ass = base.I64_reinterpret_f64(lj)
	if uint32(g) <= uint32(b+Wo) {
		n = d
		o = ass
		goto c
	}
	aU1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aU1
	p = ass
	goto a
kg:
	aUU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Wd = aUU << 3
	brQ = *(*int64)(unsafe.Add(a, uint32(q+Wd)))
	brR = *(*int64)(unsafe.Add(a, uint32(Wd+e)))
	Eg = brQ | brR
	if uint64(Eg) < 18446743528248705024 {
		goto t2
	}
	la = base.F64_convert_i32_s(base.I32_wrap_i64(Eg))
t3:
	aUV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	We = aUV << 3
	brS = *(*int64)(unsafe.Add(a, uint32(q+We)))
	brT = *(*int64)(unsafe.Add(a, uint32(We+e)))
	Eh = brS | brT
	if uint64(Eh) < 18446743528248705024 {
		goto t4
	}
	lb = base.F64_convert_i32_s(base.I32_wrap_i64(Eh))
t5:
	asl = 32
	Wf = 2147483647
	db = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(lb))>>(uint(asl)%64))) & Wf
	dc = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(la))>>(uint(asl)%64))) & Wf
	aUW = base.B2i32(uint32(dc) < uint32(db))
	if uint32(dc) < uint32(db) {
		goto t6
	}
	avc = lb
t7:
	lc = base.F64_abs(avc)
	if uint32(dc) < uint32(db) {
		goto t8
	}
	avd = la
t9:
	ld = base.F64_abs(avd)
	Wg = db - dc
	Wh = Wg >> 31
	if 62914561 <= Wg^Wh-Wh {
		goto ua
	}
	if uint32(db) < uint32(dc) {
		goto ub
	}
	ni = dc
uc:
	if uint32(dc) < uint32(db) {
		goto ud
	}
	gm = dc
ue:
	if 1596981249 <= uint32(gm) {
		goto uf
	}
	le = ld
	lf = lc
	nj = gm
	ek = ni
	nk = 0
ug:
	if 548405247 < ek {
		eT = le
		dJ = lf
		nl = nj
		wi = ek
		nm = nk
		goto er
	}
	if ek <= 1048575 {
		goto uh
	}
	aso = 4294967295
	Wl = 629145600
	Wm = ek + Wl
	asp = 32
	Wn = nj + Wl
	eT = base.F64_reinterpret_i64(base.I64_reinterpret_f64(le)&aso | base.I64_extend_i32_u(Wn)<<(uint(asp)%64))
	dJ = base.F64_reinterpret_i64(base.I64_reinterpret_f64(lf)&aso | base.I64_extend_i32_u(Wm)<<(uint(asp)%64))
	nl = Wn
	wi = Wm
	nm = nk - 600
er:
	Gu = base.F64_sub(eT, dJ)
	if base.F64_lt(dJ, Gu) != 0 {
		goto ui
	}
	asq = 32
	avh = base.F64_reinterpret_i64(base.I64_extend_i32_u(wi) << (uint(asq) % 64))
	Gv = base.F64_reinterpret_i64(base.I64_extend_i32_u(nl - -1048576) << (uint(asq) % 64))
	avi = base.F64_sub(base.F64_mul(avh, Gv), base.F64_sub(base.F64_mul(Gu, base.F64_neg(Gu)), base.F64_add(base.F64_mul(base.F64_sub(dJ, avh), Gv), base.F64_mul(dJ, base.F64_sub(base.F64_add(eT, eT), Gv)))))
uj:
	avj = base.F64_sqrt(avi)
	if nm == 0 {
		Gw = avj
		goto es
	}
	Gw = base.F64_mul(avj, base.F64_reinterpret_i64(base.I64_extend_i32_u(nm<<20+1072693248)<<32))
es:
	lg = Gw
et:
	if base.F64_ne(lg, lg) != 0 {
		goto uk
	}
	avk = lg
ul:
	asr = base.I64_reinterpret_f64(avk)
	if uint32(g) <= uint32(b+2) {
		n = d
		o = asr
		goto c
	}
	aUX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aUX
	p = asr
	goto a
kf:
	aUR = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	aUS = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	nh = *(*int32)(unsafe.Add(a, uint32(l2+aUR+aUS<<2)))
	ash = *(*int64)(unsafe.Add(a, uint32(nh)))
	qX = *(*int64)(unsafe.Add(a, uint32(nh)+8))
	*(*int64)(unsafe.Add(a, uint32(nh))) = qX
	asi = ash ^ ash<<23
	asj = qX ^ (int64(uint64(qX)>>26) ^ int64(uint64(asi)>>17)) ^ asi
	*(*int64)(unsafe.Add(a, uint32(nh)+8)) = asj
	ask = base.I64_reinterpret_f64(base.F64_mul(base.F64_convert_i64_u((qX+asj)&9007199254740991), float64(1.1102230246251565e-16)))
	if uint32(g) <= uint32(b+1) {
		n = d
		o = ask
		goto c
	}
	aUT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aUT
	p = ask
	goto a
ke:
	aUP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Wc = aUP << 3
	brO = *(*int64)(unsafe.Add(a, uint32(q+Wc)))
	brP = *(*int64)(unsafe.Add(a, uint32(Wc+e)))
	Ef = brO | brP
	if uint64(Ef) < 18446743528248705024 {
		goto um
	}
	ava = base.F64_convert_i32_s(base.I32_wrap_i64(Ef))
un:
	GM = base.F32_demote_f64(ava)
	if base.F32_eq(GM, GM) != 0 {
		goto uo
	}
	avb = math.Float64frombits(uint64(0x7ff8000000000000))
up:
	asg = base.I64_reinterpret_f64(avb)
	if uint32(g) <= uint32(b+1) {
		n = d
		o = asg
		goto c
	}
	aUQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aUQ
	p = asg
	goto a
kc:
	aUM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Wb = 3
	brM = *(*int64)(unsafe.Add(a, uint32(e+aUM<<(uint(Wb)%32))))
	aUN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	brN = *(*int64)(unsafe.Add(a, uint32(e+aUN<<(uint(Wb)%32))))
	asf = brM*brN&4294967295 | -541165879296
	if uint32(g) <= uint32(b+2) {
		n = d
		o = asf
		goto c
	}
	aUO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aUO
	p = asf
	goto a
kb:
	aUK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Wa = aUK << 3
	brK = *(*int64)(unsafe.Add(a, uint32(q+Wa)))
	brL = *(*int64)(unsafe.Add(a, uint32(Wa+e)))
	Ed = brK | brL
	if uint64(Ed) < 18446743528248705024 {
		goto uq
	}
	hf = base.F64_convert_i32_s(base.I32_wrap_i64(Ed))
ur:
	if base.F64_ne(hf, hf) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	if base.F64_eq(hf, float64(0)) != 0 {
		goto us
	}
	if base.F64_gt(hf, float64(0)) != 0 {
		goto ut
	}
	ase = -536870912001
uu:
	Ee = ase
uv:
	if uint32(g) <= uint32(b+1) {
		n = d
		o = Ee
		goto c
	}
	aUL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aUL
	p = Ee
	goto a
ka:
	aUI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	V9 = aUI << 3
	brI = *(*int64)(unsafe.Add(a, uint32(q+V9)))
	brJ = *(*int64)(unsafe.Add(a, uint32(V9+e)))
	Ec = brI | brJ
	if uint64(Ec) < 18446743528248705024 {
		goto uw
	}
	he = base.F64_convert_i32_s(base.I32_wrap_i64(Ec))
ux:
	if base.F64_ne(he, he) != 0 {
		Gt = math.Float64frombits(uint64(0x7ff8000000000000))
		goto eu
	}
	au8 = float64(0)
	if base.F64_eq(he, au8) != 0 {
		Gt = base.F64_copysign(au8, he)
		goto eu
	}
	if base.F64_gt(he, float64(0)) != 0 {
		goto uy
	}
	au9 = float64(-1)
uz:
	Gt = au9
eu:
	asd = base.I64_reinterpret_f64(Gt)
	if uint32(g) <= uint32(b+1) {
		n = d
		o = asd
		goto c
	}
	aUJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aUJ
	p = asd
	goto a
j9:
	aUG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	V8 = *(*int32)(unsafe.Add(a, uint32(e+aUG<<3)))
	if V8 <= 0 {
		goto uA
	}
	asc = -541165879295
uB:
	if V8 != 0 {
		goto uC
	}
	Eb = -541165879296
uD:
	if uint32(g) <= uint32(b+1) {
		n = d
		o = Eb
		goto c
	}
	aUH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aUH
	p = Eb
	goto a
j8:
	aUD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aUE = *(*int32)(unsafe.Add(a, uint32(e+aUD<<3)))
	asb = base.I64_extend_i32_u(base.I32_clz(aUE)) | -541165879296
	if uint32(g) <= uint32(b+1) {
		n = d
		o = asb
		goto c
	}
	aUF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aUF
	p = asb
	goto a
j7:
	aUB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	V7 = aUB << 3
	brG = *(*int64)(unsafe.Add(a, uint32(q+V7)))
	brH = *(*int64)(unsafe.Add(a, uint32(V7+e)))
	Ea = brG | brH
	if uint64(Ea) < 18446743528248705024 {
		goto uE
	}
	q7 = base.F64_convert_i32_s(base.I32_wrap_i64(Ea))
uF:
	if base.F64_eq(q7, q7) != 0 {
		goto uG
	}
	au7 = math.Float64frombits(uint64(0x7ff8000000000000))
uH:
	asa = base.I64_reinterpret_f64(au7)
	if uint32(g) <= uint32(b+1) {
		n = d
		o = asa
		goto c
	}
	aUC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aUC
	p = asa
	goto a
j6:
	aUz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	wh = *(*int32)(unsafe.Add(a, uint32(e+aUz<<3)))
	if wh == -2147483648 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	V6 = wh >> 31
	ar9 = base.I64_extend_i32_u(wh^V6-V6) | -541165879296
	if uint32(g) <= uint32(b+1) {
		n = d
		o = ar9
		goto c
	}
	aUA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aUA
	p = ar9
	goto a
kd:
	aUx = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	V5 = aUx << 3
	brE = *(*int64)(unsafe.Add(a, uint32(q+V5)))
	brF = *(*int64)(unsafe.Add(a, uint32(V5+e)))
	D7 = brE | brF
	if uint64(D7) < 18446743528248705024 {
		goto uI
	}
	Gs = base.F64_convert_i32_s(base.I32_wrap_i64(D7))
uJ:
	eS = base.F64_sqrt(Gs)
	D8 = base.I64_reinterpret_f64(eS)
	ar8 = 9218868437227405312
	wg = 0
	if base.B2i32(D8 == int64(-9223372036854775807-1))|base.B2i32(D8 == ar8)|base.B2i32(uint64(ar8) < uint64(D8&9223372036854775807))|base.B2i32(base.F64_ge(eS, float64(-2.147483648e+09)) == wg)|(base.B2i32(base.F64_le(eS, float64(2.147483647e+09)) == wg)|base.F64_ne(eS, base.F64_trunc(eS))) == wg {
		goto uK
	}
	if base.F64_ge(Gs, float64(0)) != 0 {
		goto uL
	}
	au6 = math.Float64frombits(uint64(0x7ff8000000000000))
uM:
	D9 = base.I64_reinterpret_f64(au6)
uN:
	if uint32(g) <= uint32(b+1) {
		n = d
		o = D9
		goto c
	}
	aUy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aUy
	p = D9
	goto a
l0:
	V4 = b + 3
	if uint32(g) <= uint32(V4) {
		b = V4
		f = 465
		goto a
	}
	aUw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aUw
	goto a
lV:
	aUs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	V0 = 3
	V1 = *(*int32)(unsafe.Add(a, uint32(e+aUs<<(uint(V0)%32))))
	aUt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	V2 = *(*int32)(unsafe.Add(a, uint32(e+aUt<<(uint(V0)%32))))
	aUu = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aUu - 25 {
	case 0, 2:
		goto uO
	case 1, 3:
		goto uP
	default:
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
lU:
	aUo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	VW = 3
	VX = *(*int32)(unsafe.Add(a, uint32(e+aUo<<(uint(VW)%32))))
	aUp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	VY = *(*int32)(unsafe.Add(a, uint32(e+aUp<<(uint(VW)%32))))
	aUq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aUq - 25 {
	case 0, 2:
		goto uQ
	case 1, 3:
		goto uR
	default:
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
lY:
	VU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aT9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aUa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	VV = aUa << 3
	brC = *(*int64)(unsafe.Add(a, uint32(q+VV)))
	brD = *(*int64)(unsafe.Add(a, uint32(VV+e)))
	qW = brC | brD
	dH = qW & -4294967296
	if dH == -498216206336 {
		goto uS
	}
uT:
	switch aT9 - 25 {
	case 0:
		goto uU
	case 1:
		goto uV
	case 2:
		goto uW
	case 3:
		goto uX
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8602628
	base.Wasm_trap_unreachable()
	for {
	}
lX:
	aT5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	VS = aT5 << 3
	bry = *(*int64)(unsafe.Add(a, uint32(q+VS)))
	brz = *(*int64)(unsafe.Add(a, uint32(VS+e)))
	D5 = bry | brz
	if uint64(D5) < 18446743528248705024 {
		goto uY
	}
	eQ = base.F64_convert_i32_s(base.I32_wrap_i64(D5))
uZ:
	aT6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	VT = aT6 << 3
	brA = *(*int64)(unsafe.Add(a, uint32(q+VT)))
	brB = *(*int64)(unsafe.Add(a, uint32(VT+e)))
	D6 = brA | brB
	if uint64(D6) < 18446743528248705024 {
		goto u0
	}
	eR = base.F64_convert_i32_s(base.I32_wrap_i64(D6))
u1:
	aT7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aT7 - 25 {
	case 0, 2:
		goto u2
	case 1, 3:
		goto u3
	default:
	case 6:
		goto u4
	case 7:
		goto u5
	case 8:
		goto u6
	case 9:
		goto u7
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8602599
	base.Wasm_trap_unreachable()
	for {
	}
lW:
	aT1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	VR = 3
	g7 = int64(*(*int32)(unsafe.Add(a, uint32(e+aT1<<(uint(VR)%32)))))
	aT2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	g8 = int64(*(*int32)(unsafe.Add(a, uint32(e+aT2<<(uint(VR)%32)))))
	aT3 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aT3 - 25 {
	case 0, 2:
		goto u8
	case 1, 3:
		goto u9
	default:
	case 6:
		goto va
	case 7:
		goto vb
	case 8:
		goto vc
	case 9:
		goto vd
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8602599
	base.Wasm_trap_unreachable()
	for {
	}
lT:
	vO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aS9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aTa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	vP = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aTb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	vQ = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(vQ-8))) = 4294967296
	UN = 12
	io = vQ - UN
	*(*int32)(unsafe.Add(a, uint32(io))) = aTb + 48
	*(*int32)(unsafe.Add(a, uint32(vP))) = io
	UO = vQ - 16
	*(*int32)(unsafe.Add(a, uint32(UO))) = UN
	aTc = *(*int32)(unsafe.Add(a, uint32(aL)+132))
	*(*int32)(unsafe.Add(a, uint32(aTc)+36)) = io
	UP = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	UQ = *(*int32)(unsafe.Add(a, uint32(UP)+60))
	*(*int32)(unsafe.Add(a, uint32(UP)+60)) = UO
	vR = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	UR = 3
	brx = *(*int64)(unsafe.Add(a, uint32(e+aTa<<(uint(UR)%32))))
	*(*uint32)(unsafe.Add(a, uint32(vR)+124)) = uint32(brx)
	US = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(e+aS9<<(uint(UR)%32))))
	*(*int32)(unsafe.Add(a, uint32(US)+136)) = gh
	c9 = vR + 124
	da = US + 136
	ip = *(*int32)(unsafe.Add(a, uint32(vR)+124))
	if ip == gh {
		goto ve
	}
	switch vO - 25 {
	case 0, 2:
		goto vf
	case 1, 3:
		goto vg
	default:
	case 6:
		goto vh
	case 7:
		goto vi
	case 8:
		goto vj
	case 9:
		goto vk
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8602628
	base.Wasm_trap_unreachable()
	for {
	}
lS:
	aSZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aS0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	vK = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aS1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	vL = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(vL-8))) = 4294967296
	UD = 12
	in = vL - UD
	*(*int32)(unsafe.Add(a, uint32(in))) = aS1 + 48
	*(*int32)(unsafe.Add(a, uint32(vK))) = in
	UE = vL - 16
	*(*int32)(unsafe.Add(a, uint32(UE))) = UD
	aS2 = *(*int32)(unsafe.Add(a, uint32(m4)+132))
	*(*int32)(unsafe.Add(a, uint32(aS2)+36)) = in
	UF = *(*int32)(unsafe.Add(a, uint32(m4)+112))
	UG = *(*int32)(unsafe.Add(a, uint32(UF)+60))
	*(*int32)(unsafe.Add(a, uint32(UF)+60)) = UE
	UH = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	UI = 3
	brv = *(*int64)(unsafe.Add(a, uint32(e+aS0<<(uint(UI)%32))))
	*(*uint32)(unsafe.Add(a, uint32(UH)+124)) = uint32(brv)
	UJ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	brw = *(*int64)(unsafe.Add(a, uint32(e+aSZ<<(uint(UI)%32))))
	*(*uint32)(unsafe.Add(a, uint32(UJ)+136)) = uint32(brw)
	aS3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	vM = UH + 124
	vN = UJ + 136
	m.StepsLeft = c - 1
	UK = Fn5956(m, aS3, vM, vN)
	a = m.M
	c = m.StepsLeft
	if UK == 0 {
		goto vl
	}
	UM = 0
	*(*int32)(unsafe.Add(a, uint32(vN))) = UM
	*(*int32)(unsafe.Add(a, uint32(vM))) = UM
	aS6 = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(vK))) = aS6
	aS7 = *(*int32)(unsafe.Add(a, uint32(m4)+112))
	*(*int32)(unsafe.Add(a, uint32(aS7)+60)) = UG
	ar1 = base.I64_extend_i32_u(UK) | -489626271744
	if uint32(g) <= uint32(b+2) {
		n = d
		o = ar1
		goto c
	}
	aS8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aS8
	p = ar1
	goto a
lP:
	aSX = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ar0 = *(*int64)(unsafe.Add(a, uint32(e+aSX<<3)))
	if uint32(g) <= uint32(b+1) {
		n = d
		o = ar0
		goto c
	}
	aSY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aSY
	p = ar0
	goto a
lO:
	aSU = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	aSV = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	arZ = *(*int64)(unsafe.Add(a, uint32(l2+aSU+aSV<<2)))
	if uint32(g) <= uint32(b+1) {
		n = d
		o = arZ
		goto c
	}
	aSW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aSW
	p = arZ
	goto a
lN:
	aSO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aSP = *(*int32)(unsafe.Add(a, uint32(e+aSO<<3)))
	aSQ = *(*int32)(unsafe.Add(a, uint32(aSP)))
	aSR = *(*int32)(unsafe.Add(a, uint32(aSQ)))
	aSS = *(*int32)(unsafe.Add(a, uint32(aSR)))
	UC = *(*int32)(unsafe.Add(a, uint32(aSS)+4))
	if UC&524288 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	arY = base.I64_extend_i32_u(base.B2i32(UC&64 == 0)) | -515396075520
	if uint32(g) <= uint32(b+1) {
		n = d
		o = arY
		goto c
	}
	aST = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aST
	p = arY
	goto a
lM:
	aSK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aSL = *(*int32)(unsafe.Add(a, uint32(e+aSK<<3)))
	aSM = *(*int32)(unsafe.Add(a, uint32(aSL)+4))
	arX = base.I64_extend_i32_u(base.B2i32(aSM != 0)) | -515396075520
	if uint32(g) <= uint32(b+1) {
		n = d
		o = arX
		goto c
	}
	aSN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aSN
	p = arX
	goto a
lL:
	aSI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	UB = aSI << 3
	brt = *(*int64)(unsafe.Add(a, uint32(q+UB)))
	bru = *(*int64)(unsafe.Add(a, uint32(UB+e)))
	D4 = brt | bru
	if uint64(D4) < 18446743528248705024 {
		goto vm
	}
	Gr = base.F64_convert_i32_s(base.I32_wrap_i64(D4))
vn:
	au5 = float64(0)
	arW = base.I64_extend_i32_u(base.F64_gt(Gr, au5)|base.F64_lt(Gr, au5)) | -515396075520
	if uint32(g) <= uint32(b+1) {
		n = d
		o = arW
		goto c
	}
	aSJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aSJ
	p = arW
	goto a
lK:
	aSF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aSG = *(*int32)(unsafe.Add(a, uint32(e+aSF<<3)))
	arV = base.I64_extend_i32_u(base.B2i32(aSG != 0)) | -515396075520
	if uint32(g) <= uint32(b+1) {
		n = d
		o = arV
		goto c
	}
	aSH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aSH
	p = arV
	goto a
lI:
	aSD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	brs = int64(*(*uint32)(unsafe.Add(a, uint32(e+aSD<<3))))
	arU = brs ^ -536870912001
	if uint32(g) <= uint32(b+1) {
		n = d
		o = arU
		goto c
	}
	aSE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aSE
	p = arU
	goto a
lH:
	aSy = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	UA = 3
	aSz = *(*int32)(unsafe.Add(a, uint32(e+aSy<<(uint(UA)%32))))
	aSA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aSB = *(*int32)(unsafe.Add(a, uint32(e+aSA<<(uint(UA)%32))))
	vJ = int32(uint32(aSz) >> (uint(aSB) % 32))
	if vJ < 0 {
		goto vo
	}
	D3 = base.I64_extend_i32_u(vJ) | -541165879296
vp:
	if uint32(g) <= uint32(b+3) {
		n = d
		o = D3
		goto c
	}
	aSC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aSC
	p = D3
	goto a
lG:
	aSt = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Uz = 3
	aSu = *(*int32)(unsafe.Add(a, uint32(e+aSt<<(uint(Uz)%32))))
	aSv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aSw = *(*int32)(unsafe.Add(a, uint32(e+aSv<<(uint(Uz)%32))))
	arT = base.I64_extend_i32_u(aSu>>(uint(aSw)%32)) | -541165879296
	if uint32(g) <= uint32(b+2) {
		n = d
		o = arT
		goto c
	}
	aSx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aSx
	p = arT
	goto a
lF:
	aSo = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Uy = 3
	aSp = *(*int32)(unsafe.Add(a, uint32(e+aSo<<(uint(Uy)%32))))
	aSq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aSr = *(*int32)(unsafe.Add(a, uint32(e+aSq<<(uint(Uy)%32))))
	arS = base.I64_extend_i32_u(aSp<<(uint(aSr)%32)) | -541165879296
	if uint32(g) <= uint32(b+2) {
		n = d
		o = arS
		goto c
	}
	aSs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aSs
	p = arS
	goto a
lJ:
	aSm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	arQ = *(*int64)(unsafe.Add(a, uint32(e+aSm<<3)))
	if base.I32_wrap_i64(arQ) == 2147483647 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	arR = (arQ+1)&4294967295 | -541165879296
	if uint32(g) <= uint32(b+1) {
		n = d
		o = arR
		goto c
	}
	aSn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aSn
	p = arR
	goto a
lB:
	aSj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	brr = *(*int64)(unsafe.Add(a, uint32(e+aSj<<3)))
	arL = brr << 32
	if arL != 4294967296 {
		goto vq
	}
	D2 = -541165879295
vr:
	if uint32(g) <= uint32(b+2) {
		n = d
		o = D2
		goto c
	}
	aSl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aSl
	p = D2
	goto a
lE:
	aSg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Ux = 3
	brp = int64(*(*uint32)(unsafe.Add(a, uint32(e+aSg<<(uint(Ux)%32)))))
	aSh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	brq = int64(*(*uint32)(unsafe.Add(a, uint32(e+aSh<<(uint(Ux)%32)))))
	arK = brp&brq | -541165879296
	if uint32(g) <= uint32(b+2) {
		n = d
		o = arK
		goto c
	}
	aSi = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aSi
	p = arK
	goto a
lD:
	aSd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Uw = 3
	brn = int64(*(*uint32)(unsafe.Add(a, uint32(e+aSd<<(uint(Uw)%32)))))
	aSe = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bro = int64(*(*uint32)(unsafe.Add(a, uint32(e+aSe<<(uint(Uw)%32)))))
	arJ = brn ^ bro | -541165879296
	if uint32(g) <= uint32(b+2) {
		n = d
		o = arJ
		goto c
	}
	aSf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aSf
	p = arJ
	goto a
lC:
	aSa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Uv = 3
	brl = int64(*(*uint32)(unsafe.Add(a, uint32(e+aSa<<(uint(Uv)%32)))))
	aSb = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	brm = int64(*(*uint32)(unsafe.Add(a, uint32(e+aSb<<(uint(Uv)%32)))))
	arI = brl | brm | -541165879296
	if uint32(g) <= uint32(b+2) {
		n = d
		o = arI
		goto c
	}
	aSc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aSc
	p = arI
	goto a
lA:
	aR7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	arB = *(*int64)(unsafe.Add(a, uint32(e+aR7<<3)))
	arC = arB << 32
	if arC == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aR8 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	arD = *(*int64)(unsafe.Add(a, uint32(e+aR8<<3)))
	if base.B2i32(arD<<32 == int64(-9223372036854775807-1))&base.B2i32(arC == -4294967296) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	arE = base.I64_extend32_s(arD)
	arF = base.I64_rem_s(arE, base.I64_extend32_s(arB))
	arG = 0
	if base.B2i32(arF == arG)&base.B2i32(arE < arG) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	arH = arF&4294967295 | -541165879296
	if uint32(g) <= uint32(b+2) {
		n = d
		o = arH
		goto c
	}
	aR9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aR9
	p = arH
	goto a
lz:
	aR4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aru = *(*int64)(unsafe.Add(a, uint32(e+aR4<<3)))
	arv = aru << 32
	if arv == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aR5 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	arw = *(*int64)(unsafe.Add(a, uint32(e+aR5<<3)))
	arx = arw << 32
	if base.B2i32(arx == int64(-9223372036854775807-1))&base.B2i32(arv == -4294967296) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	ary = 0
	DZ = base.I64_extend32_s(aru)
	if base.B2i32(arx == ary)&base.B2i32(DZ < ary) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	arz = base.I64_extend32_s(arw)
	D0 = base.I64_div_s(arz, DZ)
	if base.B2i32(arz != DZ*D0)|base.B2i32(2147483647 < D0) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	arA = D0&4294967295 | -541165879296
	if uint32(g) <= uint32(b+2) {
		n = d
		o = arA
		goto c
	}
	aR6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aR6
	p = arA
	goto a
ly:
	aR1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Uu = 3
	arq = int64(*(*int32)(unsafe.Add(a, uint32(e+aR1<<(uint(Uu)%32)))))
	aR2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	arr = int64(*(*int32)(unsafe.Add(a, uint32(e+aR2<<(uint(Uu)%32)))))
	DY = arq * arr
	ars = 0
	if base.B2i32(DY == ars)&base.B2i32(arq^arr < ars)|base.B2i32(uint64(DY-2147483648) < 18446744069414584320) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	art = DY&4294967295 | -541165879296
	if uint32(g) <= uint32(b+2) {
		n = d
		o = art
		goto c
	}
	aR3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aR3
	p = art
	goto a
lx:
	aRY = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Ut = 3
	brj = int64(*(*int32)(unsafe.Add(a, uint32(e+aRY<<(uint(Ut)%32)))))
	aRZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	brk = int64(*(*int32)(unsafe.Add(a, uint32(e+aRZ<<(uint(Ut)%32)))))
	aro = brj - brk
	if uint64(aro-2147483648) < 18446744069414584320 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	arp = aro&4294967295 | -541165879296
	if uint32(g) <= uint32(b+2) {
		n = d
		o = arp
		goto c
	}
	aR0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aR0
	p = arp
	goto a
lw:
	aRV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Us = 3
	brh = int64(*(*int32)(unsafe.Add(a, uint32(e+aRV<<(uint(Us)%32)))))
	aRW = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bri = int64(*(*int32)(unsafe.Add(a, uint32(e+aRW<<(uint(Us)%32)))))
	arm = brh + bri
	if uint64(arm-2147483648) < 18446744069414584320 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	arn = arm&4294967295 | -541165879296
	if uint32(g) <= uint32(b+2) {
		n = d
		o = arn
		goto c
	}
	aRX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aRX
	p = arn
	goto a
lv:
	aRS = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Uq = aRS << 3
	brd = *(*int64)(unsafe.Add(a, uint32(q+Uq)))
	bre = *(*int64)(unsafe.Add(a, uint32(Uq+e)))
	DW = brd | bre
	if uint64(DW) < 18446743528248705024 {
		goto vs
	}
	au2 = base.F64_convert_i32_s(base.I32_wrap_i64(DW))
vt:
	aRT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Ur = aRT << 3
	brf = *(*int64)(unsafe.Add(a, uint32(q+Ur)))
	brg = *(*int64)(unsafe.Add(a, uint32(Ur+e)))
	DX = brf | brg
	if uint64(DX) < 18446743528248705024 {
		goto vu
	}
	au3 = base.F64_convert_i32_s(base.I32_wrap_i64(DX))
vv:
	m.StepsLeft = c - 1
	Gq = Fn1677(m, au2, au3)
	a = m.M
	c = m.StepsLeft
	if base.F64_ne(Gq, Gq) != 0 {
		goto vw
	}
	au4 = Gq
vx:
	arl = base.I64_reinterpret_f64(au4)
	if uint32(g) <= uint32(b+2) {
		n = d
		o = arl
		goto c
	}
	aRU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aRU
	p = arl
	goto a
lu:
	aRP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Uo = aRP << 3
	bq9 = *(*int64)(unsafe.Add(a, uint32(q+Uo)))
	bra = *(*int64)(unsafe.Add(a, uint32(Uo+e)))
	DU = bq9 | bra
	if uint64(DU) < 18446743528248705024 {
		goto vy
	}
	cJ = base.F64_convert_i32_s(base.I32_wrap_i64(DU))
vz:
	if base.F64_ne(cJ, float64(0)) != 0 {
		goto vA
	}
vB:
	q6 = math.Float64frombits(uint64(0x7ff8000000000000))
ci:
	ark = base.I64_reinterpret_f64(q6)
	if uint32(g) <= uint32(b+2) {
		n = d
		o = ark
		goto c
	}
	aRR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aRR
	p = ark
	goto a
lt:
	aRM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Um = aRM << 3
	bq5 = *(*int64)(unsafe.Add(a, uint32(q+Um)))
	bq6 = *(*int64)(unsafe.Add(a, uint32(Um+e)))
	DS = bq5 | bq6
	if uint64(DS) < 18446743528248705024 {
		goto vC
	}
	k9 = base.F64_convert_i32_s(base.I32_wrap_i64(DS))
vD:
	aRN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Un = aRN << 3
	bq7 = *(*int64)(unsafe.Add(a, uint32(q+Un)))
	bq8 = *(*int64)(unsafe.Add(a, uint32(Un+e)))
	DT = bq7 | bq8
	if uint64(DT) < 18446743528248705024 {
		goto vE
	}
	q5 = base.F64_convert_i32_s(base.I32_wrap_i64(DT))
vF:
	if base.F64_eq(q5, float64(0)) != 0 {
		goto vG
	}
	Gn = base.F64_div(k9, q5)
	if base.F64_eq(Gn, Gn) != 0 {
		Go = Gn
		goto ev
	}
vH:
	Go = math.Float64frombits(uint64(0x7ff8000000000000))
ev:
	arf = base.I64_reinterpret_f64(Go)
	if uint32(g) <= uint32(b+2) {
		n = d
		o = arf
		goto c
	}
	aRO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aRO
	p = arf
	goto a
ls:
	aRJ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Uk = aRJ << 3
	bq1 = *(*int64)(unsafe.Add(a, uint32(q+Uk)))
	bq2 = *(*int64)(unsafe.Add(a, uint32(Uk+e)))
	DQ = bq1 | bq2
	if uint64(DQ) < 18446743528248705024 {
		goto vI
	}
	auV = base.F64_convert_i32_s(base.I32_wrap_i64(DQ))
vJ:
	aRK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Ul = aRK << 3
	bq3 = *(*int64)(unsafe.Add(a, uint32(q+Ul)))
	bq4 = *(*int64)(unsafe.Add(a, uint32(Ul+e)))
	DR = bq3 | bq4
	if uint64(DR) < 18446743528248705024 {
		goto vK
	}
	auW = base.F64_convert_i32_s(base.I32_wrap_i64(DR))
vL:
	Gm = base.F64_mul(auV, auW)
	if base.F64_ne(Gm, Gm) != 0 {
		goto vM
	}
	auX = Gm
vN:
	are = base.I64_reinterpret_f64(auX)
	if uint32(g) <= uint32(b+2) {
		n = d
		o = are
		goto c
	}
	aRL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aRL
	p = are
	goto a
lr:
	aRG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Ui = aRG << 3
	bqX = *(*int64)(unsafe.Add(a, uint32(q+Ui)))
	bqY = *(*int64)(unsafe.Add(a, uint32(Ui+e)))
	DO = bqX | bqY
	if uint64(DO) < 18446743528248705024 {
		goto vO
	}
	auS = base.F64_convert_i32_s(base.I32_wrap_i64(DO))
vP:
	aRH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Uj = aRH << 3
	bqZ = *(*int64)(unsafe.Add(a, uint32(q+Uj)))
	bq0 = *(*int64)(unsafe.Add(a, uint32(Uj+e)))
	DP = bqZ | bq0
	if uint64(DP) < 18446743528248705024 {
		goto vQ
	}
	auT = base.F64_convert_i32_s(base.I32_wrap_i64(DP))
vR:
	Gl = base.F64_sub(auS, auT)
	if base.F64_ne(Gl, Gl) != 0 {
		goto vS
	}
	auU = Gl
vT:
	ard = base.I64_reinterpret_f64(auU)
	if uint32(g) <= uint32(b+2) {
		n = d
		o = ard
		goto c
	}
	aRI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aRI
	p = ard
	goto a
lq:
	aRD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Ug = aRD << 3
	bqT = *(*int64)(unsafe.Add(a, uint32(q+Ug)))
	bqU = *(*int64)(unsafe.Add(a, uint32(Ug+e)))
	DM = bqT | bqU
	if uint64(DM) < 18446743528248705024 {
		goto vU
	}
	auP = base.F64_convert_i32_s(base.I32_wrap_i64(DM))
vV:
	aRE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Uh = aRE << 3
	bqV = *(*int64)(unsafe.Add(a, uint32(q+Uh)))
	bqW = *(*int64)(unsafe.Add(a, uint32(Uh+e)))
	DN = bqV | bqW
	if uint64(DN) < 18446743528248705024 {
		goto vW
	}
	auQ = base.F64_convert_i32_s(base.I32_wrap_i64(DN))
vX:
	Gk = base.F64_add(auP, auQ)
	if base.F64_ne(Gk, Gk) != 0 {
		goto vY
	}
	auR = Gk
vZ:
	arc = base.I64_reinterpret_f64(auR)
	if uint32(g) <= uint32(b+2) {
		n = d
		o = arc
		goto c
	}
	aRF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aRF
	p = arc
	goto a
ln:
	aRA = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	aRB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bqS = int64(*(*uint32)(unsafe.Add(a, uint32(l2+aRA+aRB<<2))))
	arb = bqS | -489626271744
	if uint32(g) <= uint32(b+1) {
		n = d
		o = arb
		goto c
	}
	aRC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aRC
	p = arb
	goto a
li:
	Uc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(Uc) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aRx = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	aRy = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Ud = 2
	bqR = int64(*(*uint32)(unsafe.Add(a, uint32(l2+aRx+aRy<<(uint(Ud)%32)))))
	Ue = Uc << 3
	*(*int64)(unsafe.Add(a, uint32(q+Ue))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(Ue+e))) = bqR
	Uf = b + Ud
	if uint32(g) <= uint32(Uf) {
		b = Uf
		f = 465
		goto a
	}
	aRz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aRz
	goto a
lh:
	aRv = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ara = base.I64_extend_i32_u(base.B2i32(aRv != 0)) | -515396075520
	if uint32(g) <= uint32(b+1) {
		n = d
		o = ara
		goto c
	}
	aRw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aRw
	p = ara
	goto a
le:
	aRt = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bqQ = int64(*(*uint32)(unsafe.Add(a, uint32(e+aRt<<3))))
	aq9 = bqQ | -493921239040
	if uint32(g) <= uint32(b+1) {
		n = d
		o = aq9
		goto c
	}
	aRu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aRu
	p = aq9
	goto a
ld:
	aRr = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Ub = aRr << 3
	bqO = *(*int64)(unsafe.Add(a, uint32(q+Ub)))
	bqP = *(*int64)(unsafe.Add(a, uint32(Ub+e)))
	DK = bqO | bqP
	if DK&-4294967296 == -541165879296 {
		goto v0
	}
	DL = DK
v1:
	if uint32(g) <= uint32(b+1) {
		n = d
		o = DL
		goto c
	}
	aRs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aRs
	p = DL
	goto a
lc:
	aRp = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bqN = int64(*(*uint32)(unsafe.Add(a, uint32(e+aRp<<3))))
	aq8 = bqN | -541165879296
	if uint32(g) <= uint32(b+1) {
		n = d
		o = aq8
		goto c
	}
	aRq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aRq
	p = aq8
	goto a
lb:
	aRn = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bqM = int64(*(*uint32)(unsafe.Add(a, uint32(e+aRn<<3))))
	aq7 = bqM | -485331304448
	if uint32(g) <= uint32(b+1) {
		n = d
		o = aq7
		goto c
	}
	aRo = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aRo
	p = aq7
	goto a
la:
	aRl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bqL = int64(*(*uint32)(unsafe.Add(a, uint32(e+aRl<<3))))
	aq6 = bqL | -489626271744
	if uint32(g) <= uint32(b+1) {
		n = d
		o = aq6
		goto c
	}
	aRm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aRm
	p = aq6
	goto a
k9:
	aRj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bqK = int64(*(*uint32)(unsafe.Add(a, uint32(e+aRj<<3))))
	aq5 = bqK | -498216206336
	if uint32(g) <= uint32(b+1) {
		n = d
		o = aq5
		goto c
	}
	aRk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aRk
	p = aq5
	goto a
k8:
	aRg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aRh = *(*int32)(unsafe.Add(a, uint32(e+aRg<<3)))
	Ua = *(*int32)(unsafe.Add(a, uint32(aRh)+4))
	if Ua < 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aq4 = base.I64_extend_i32_u(Ua) | -541165879296
	if uint32(g) <= uint32(b+1) {
		n = d
		o = aq4
		goto c
	}
	aRi = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aRi
	p = aq4
	goto a
ew:
	if uint32(g) <= uint32(ec+3) {
		n = d
		o = DJ
		goto c
	}
	aRf = int32(*(*uint16)(unsafe.Add(a, uint32(ec)+3)))
	b = ec + 5
	f = aRf
	ls = T9
	p = DJ
	goto a
v2:
	aQ1 = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if aQ1&16 != 0 {
		eh = cf
		m1 = ed
		goto ex
	}
	T1 = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	T2 = *(*int32)(unsafe.Add(a, uint32(T1)+4))
	if uint32(ed) < uint32(T2) {
		eh = T1
		m1 = ed
		goto ex
	}
	aQ2 = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	eh = aQ2
	m1 = ed - T2
ex:
	T3 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if T3&16 == 0 {
		goto v3
	}
	vD = T3
v4:
	aQ5 = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	if vD&64 != 0 {
		goto v5
	}
	vE = aQ5
v6:
	if vD&1024 != 0 {
		goto v7
	}
	aQ7 = int32(*(*uint16)(unsafe.Add(a, uint32(vE+m1<<1))))
	vF = aQ7
v8:
	m2 = vF & 65535
	if vF&64512 != 55296 {
		goto v9
	}
	il = ed + 1
	if TE == il {
		goto wa
	}
	aQ8 = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if aQ8&16 != 0 {
		ei = cf
		m3 = il
		goto ey
	}
	T5 = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	T6 = *(*int32)(unsafe.Add(a, uint32(T5)+4))
	if uint32(il) < uint32(T6) {
		goto wb
	}
	aQ9 = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	ei = aQ9
	m3 = il - T6
ey:
	T7 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if T7&16 == 0 {
		goto wc
	}
	vG = T7
wd:
	aRc = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	if vG&64 != 0 {
		goto we
	}
	vH = aRc
wf:
	if vG&1024 != 0 {
		goto wg
	}
	aRe = int32(*(*uint16)(unsafe.Add(a, uint32(vH+m3<<1))))
	vI = aRe
wh:
	if vI&64512 != 56320 {
		goto wi
	}
	ej = vI&65535 + m2<<10 - 56613888
aB:
	T9 = ej
	DJ = base.I64_extend_i32_u(ej) | -541165879296
	goto ew
k7:
	aQP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aQQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	gg = *(*int32)(unsafe.Add(a, uint32(e+aQQ<<3)))
	if 0 <= gg {
		goto wj
	}
wk:
	if aQP != 0 {
		TZ = rq
		DI = 9221120237041090560
		goto ez
	}
	k = l0
	l = l1
	h = l2
	i = l3
	j = d
	goto b
cj:
	if uint32(g) <= uint32(eb+3) {
		n = d
		o = qT
		goto c
	}
	aQO = int32(*(*uint16)(unsafe.Add(a, uint32(eb)+3)))
	b = eb + 5
	f = aQO
	lt = vA
	p = qT
	goto a
wl:
	aQp = int32(*(*uint8)(unsafe.Add(a, uint32(ie))))
	if aQp&16 != 0 {
		ee = ie
		mX = gf
		goto eA
	}
	TH = *(*int32)(unsafe.Add(a, uint32(ie)+8))
	TI = *(*int32)(unsafe.Add(a, uint32(TH)+4))
	if uint32(gf) < uint32(TI) {
		goto wm
	}
	aQq = *(*int32)(unsafe.Add(a, uint32(ie)+12))
	ee = aQq
	mX = gf - TI
eA:
	TJ = *(*int32)(unsafe.Add(a, uint32(ee)))
	if TJ&16 == 0 {
		goto wn
	}
	vs = TJ
wo:
	aQt = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	if vs&64 != 0 {
		goto wp
	}
	vt = aQt
wq:
	if vs&1024 != 0 {
		goto wr
	}
	aQw = int32(*(*uint16)(unsafe.Add(a, uint32(vt+mX<<1))))
	ef = aQw
ws:
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	vu = c7 + 112
	if 255 < uint32(ef) {
		goto wt
	}
	TL = vu
	vv = ef
wu:
	aQx = *(*int32)(unsafe.Add(a, uint32(TL)))
	aQy = *(*int32)(unsafe.Add(a, uint32(aQx)+uint32(_consts[17])))
	aQz = *(*int32)(unsafe.Add(a, uint32(aQy+vv<<2)+uint32(_consts[18])))
	TT = aQz
	TU = vv
wv:
	vA = TU
	qT = base.I64_extend_i32_u(TT) | -489626271744
	goto cj
ww:
	mW = b + 3
	aQo = base.B2i32(uint32(mW) < uint32(g))
	if uint32(mW) < uint32(g) {
		goto wx
	}
	TF = mW
wy:
	if uint32(mW) < uint32(g) {
		goto wz
	}
	TG = 465
wA:
	b = TF
	f = TG
	goto a
dy:
	aQl = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+2)))
	aQm = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+1)))
	ed = *(*int32)(unsafe.Add(a, uint32(e+aQm<<3)))
	if 0 <= ed {
		goto wB
	}
wC:
	if aQl != 0 {
		T9 = ls
		DJ = -523986010112
		goto ew
	}
	k = l0
	l = l1
	h = l2
	i = l3
	j = d
	goto b
k6:
	Tq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 15 < uint32(Tq) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aQe = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Tr = 3
	aq3 = *(*int64)(unsafe.Add(a, uint32(e+aQe<<(uint(Tr)%32))))
	Ts = Tq << (uint(Tr) % 32)
	Tt = q + Ts
	*(*int64)(unsafe.Add(a, uint32(Tt))) = -489626271744
	Tu = Ts + e
	*(*int64)(unsafe.Add(a, uint32(Tu))) = aq3 & 4294967295
	mU = base.I32_wrap_i64(aq3)
	aQf = int32(*(*uint8)(unsafe.Add(a, uint32(mU))))
	if aQf&16 == 0 {
		goto wD
	}
wE:
	TD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	if TD != 298 {
		goto ww
	}
	ec = b + 5
	goto dy
wF:
	mT = b + 3
	aQd = base.B2i32(uint32(mT) < uint32(g))
	if uint32(mT) < uint32(g) {
		goto wG
	}
	To = mT
wH:
	if uint32(mT) < uint32(g) {
		goto wI
	}
	Tp = 465
wJ:
	b = To
	f = Tp
	goto a
dx:
	aP6 = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+2)))
	aP7 = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+1)))
	gf = *(*int32)(unsafe.Add(a, uint32(e+aP7<<3)))
	if 0 <= gf {
		goto wK
	}
wL:
	if aP6 == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	if Tn&65535 != 295 {
		vA = lt
		qT = -523986010112
		goto cj
	}
	aQa = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aQb = *(*int32)(unsafe.Add(a, uint32(aQa)+112))
	aQc = *(*int32)(unsafe.Add(a, uint32(aQb)+uint32(_consts[2])))
	bqJ = int64(*(*uint32)(unsafe.Add(a, uint32(aQc)+448)))
	vA = lt
	qT = bqJ | -489626271744
	goto cj
k5:
	S8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 15 < uint32(S8) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aPZ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	S9 = 3
	aq2 = *(*int64)(unsafe.Add(a, uint32(e+aPZ<<(uint(S9)%32))))
	Ta = S8 << (uint(S9) % 32)
	Tb = q + Ta
	*(*int64)(unsafe.Add(a, uint32(Tb))) = -489626271744
	Tc = Ta + e
	*(*int64)(unsafe.Add(a, uint32(Tc))) = aq2 & 4294967295
	mR = base.I32_wrap_i64(aq2)
	aP0 = int32(*(*uint8)(unsafe.Add(a, uint32(mR))))
	if aP0&16 == 0 {
		goto wM
	}
wN:
	Tl = 295
	Tm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	if Tm != Tl {
		goto wF
	}
	Tn = Tl
	eb = b + 5
	goto dx
kW:
	aPV = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	S4 = *(*int32)(unsafe.Add(a, uint32(e+aPV<<3)))
	aq1 = *(*int64)(unsafe.Add(a, uint32(S4+16)))
	if aq1&4 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aPW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	S5 = *(*int32)(unsafe.Add(a, uint32(e+aPW<<3)))
	if uint32(int32(uint32(base.I32_wrap_i64(aq1))>>5)) <= uint32(S5) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aPX = *(*int32)(unsafe.Add(a, uint32(S4+24)))
	qS = *(*int64)(unsafe.Add(a, uint32(aPX+S5<<3)+16))
	S6 = base.B2i32(qS&-4294967296 != -506806140928)
	if base.B2i32(S6 == 0)&base.B2i32(14 < uint32(base.I32_wrap_i64(qS))) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	if S6 == 0 {
		goto nf
	}
	S7 = b + 2
	if uint32(g) <= uint32(S7) {
		b = S7
		f = 465
		p = qS
		goto a
	}
	aPY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aPY
	p = qS
	goto a
k4:
	aPR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aPS = *(*int32)(unsafe.Add(a, uint32(e+aPR<<3)))
	aPT = *(*int32)(unsafe.Add(a, uint32(aPS+24)))
	aq0 = base.I64_reinterpret_f64(base.F64_convert_i32_u(aPT))
	if uint32(g) <= uint32(b+1) {
		n = d
		o = aq0
		goto c
	}
	aPU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aPU
	p = aq0
	goto a
k3:
	aPO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aPP = *(*int32)(unsafe.Add(a, uint32(e+aPO<<3)))
	aqY = *(*int64)(unsafe.Add(a, uint32(aPP+24)))
	if aqY&2147483648 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aqZ = aqY&2147483647 | -541165879296
	if uint32(g) <= uint32(b+1) {
		n = d
		o = aqZ
		goto c
	}
	aPQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aPQ
	p = aqZ
	goto a
k2:
	aPK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aPL = *(*int32)(unsafe.Add(a, uint32(e+aPK<<3)))
	aPM = *(*int32)(unsafe.Add(a, uint32(aPL+24)))
	aqX = base.I64_reinterpret_f64(base.F64_convert_i32_u(aPM))
	if uint32(g) <= uint32(b+1) {
		n = d
		o = aqX
		goto c
	}
	aPN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aPN
	p = aqX
	goto a
k1:
	aPH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aPI = *(*int32)(unsafe.Add(a, uint32(e+aPH<<3)))
	aqV = *(*int64)(unsafe.Add(a, uint32(aPI+24)))
	if aqV&2147483648 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aqW = aqV&2147483647 | -541165879296
	if uint32(g) <= uint32(b+1) {
		n = d
		o = aqW
		goto c
	}
	aPJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aPJ
	p = aqW
	goto a
kV:
	S0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(S0) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aPD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aPE = *(*int32)(unsafe.Add(a, uint32(e+aPD<<3)))
	aPF = *(*int32)(unsafe.Add(a, uint32(aPE)+12))
	S1 = *(*int32)(unsafe.Add(a, uint32(aPF-4)))
	if S1 < 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	S2 = S0 << 3
	*(*int64)(unsafe.Add(a, uint32(q+S2))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(S2+e))) = base.I64_extend_i32_u(S1)
	S3 = b + 2
	if uint32(g) <= uint32(S3) {
		b = S3
		f = 465
		goto a
	}
	aPG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aPG
	goto a
kU:
	aPz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aPA = *(*int32)(unsafe.Add(a, uint32(e+aPz<<3)))
	aPB = *(*int32)(unsafe.Add(a, uint32(aPA)+12))
	SZ = *(*int32)(unsafe.Add(a, uint32(aPB-4)))
	if SZ < 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aqU = base.I64_extend_i32_u(SZ) | -541165879296
	if uint32(g) <= uint32(b+1) {
		n = d
		o = aqU
		goto c
	}
	aPC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aPC
	p = aqU
	goto a
iV:
	aPu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	vn = *(*int32)(unsafe.Add(a, uint32(e+aPu<<3)))
	if vn < 0 {
		goto eB
	}
	aPv = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aPw = *(*int32)(unsafe.Add(a, uint32(e+aPv<<3)))
	SX = *(*int32)(unsafe.Add(a, uint32(aPw)+12))
	aPx = *(*int32)(unsafe.Add(a, uint32(SX-12)))
	if uint32(aPx) <= uint32(vn) {
		goto eB
	}
	bqI = int64(*(*uint32)(unsafe.Add(a, uint32(SX+vn<<3)+4)))
	if bqI<<32 != -506806140928 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
eB:
	SY = b + 2
	if uint32(g) <= uint32(SY) {
		b = SY
		f = 465
		goto a
	}
	aPy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aPy
	goto a
kS:
	aqT = -515396075520
	aPp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	vm = *(*int32)(unsafe.Add(a, uint32(e+aPp<<3)))
	if vm < 0 {
		qR = aqT
		goto eC
	}
	aPq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aPr = *(*int32)(unsafe.Add(a, uint32(e+aPq<<3)))
	SW = *(*int32)(unsafe.Add(a, uint32(aPr)+12))
	aPs = *(*int32)(unsafe.Add(a, uint32(SW-12)))
	if uint32(aPs) <= uint32(vm) {
		qR = aqT
		goto eC
	}
	bqH = int64(*(*uint32)(unsafe.Add(a, uint32(SW+vm<<3)+4)))
	qR = base.I64_extend_i32_u(base.B2i32(bqH<<32 != -506806140928)) | -515396075520
eC:
	if uint32(g) <= uint32(b+2) {
		n = d
		o = qR
		goto c
	}
	aPt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aPt
	p = qR
	goto a
kQ:
	aPk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	vl = *(*int32)(unsafe.Add(a, uint32(e+aPk<<3)))
	if vl < 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aPl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aPm = *(*int32)(unsafe.Add(a, uint32(e+aPl<<3)))
	SV = *(*int32)(unsafe.Add(a, uint32(aPm)+12))
	aPn = *(*int32)(unsafe.Add(a, uint32(SV-12)))
	if uint32(aPn) <= uint32(vl) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	bqG = int64(*(*uint32)(unsafe.Add(a, uint32(SV+vl<<3)+4)))
	if bqG<<32 == -506806140928 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	if uint32(g) <= uint32(b+2) {
		goto wO
	}
	aPo = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aPo
	p = -515396075519
	goto a
kO:
	aPf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	vk = *(*int32)(unsafe.Add(a, uint32(e+aPf<<3)))
	if vk < 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aPg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aPh = *(*int32)(unsafe.Add(a, uint32(e+aPg<<3)))
	SU = *(*int32)(unsafe.Add(a, uint32(aPh)+12))
	aPi = *(*int32)(unsafe.Add(a, uint32(SU-12)))
	if uint32(aPi) <= uint32(vk) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aqS = *(*int64)(unsafe.Add(a, uint32(SU+vk<<3)))
	if aqS&-4294967296 == -506806140928 {
		goto wP
	}
	DH = aqS
wQ:
	if uint32(g) <= uint32(b+2) {
		n = d
		o = DH
		goto c
	}
	aPj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aPj
	p = DH
	goto a
kN:
	aO8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	mQ = *(*int32)(unsafe.Add(a, uint32(e+aO8<<3)))
	if mQ < 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aO9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aPa = *(*int32)(unsafe.Add(a, uint32(e+aO9<<3)))
	vj = *(*int32)(unsafe.Add(a, uint32(aPa)+12))
	ST = vj - 16
	aPb = *(*int32)(unsafe.Add(a, uint32(ST)+4))
	if uint32(aPb) <= uint32(mQ) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aPc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aPc != 0 {
		goto wR
	}
	aqR = *(*int64)(unsafe.Add(a, uint32(vj+mQ<<3)))
	if aqR&-4294967296 == -506806140928 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	DG = aqR
wS:
	if uint32(g) <= uint32(b+3) {
		n = d
		o = DG
		goto c
	}
	aPe = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aPe
	p = DG
	goto a
kM:
	aO1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aO2 = *(*int32)(unsafe.Add(a, uint32(e+aO1<<3)))
	aO3 = *(*int32)(unsafe.Add(a, uint32(aO2)+8))
	aO4 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	aO5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	SS = 2
	aO6 = *(*int32)(unsafe.Add(a, uint32(l2+aO4+aO5<<(uint(SS)%32))))
	aqQ = *(*int64)(unsafe.Add(a, uint32(aO3+aO6&-8)))
	if uint32(g) <= uint32(b+SS) {
		n = d
		o = aqQ
		goto c
	}
	aO7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aO7
	p = aqQ
	goto a
kL:
	aOV = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	aOW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	SP = 2
	aOX = *(*int32)(unsafe.Add(a, uint32(l2+aOV+aOW<<(uint(SP)%32))))
	aOY = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	SQ = 3
	aOZ = *(*int32)(unsafe.Add(a, uint32(e+aOY<<(uint(SQ)%32))))
	aqP = *(*int64)(unsafe.Add(a, uint32(aOX+aOZ)))
	if f&65535 == 262 {
		goto wT
	}
	SR = SP
wU:
	vi = b + SR
	if uint32(g) <= uint32(vi) {
		n = d
		o = aqP
		goto c
	}
	aO0 = int32(*(*uint16)(unsafe.Add(a, uint32(vi))))
	b = vi + 2
	f = aO0
	p = aqP
	goto a
wV:
	mP = b + 11
	aOU = base.B2i32(uint32(mP) < uint32(g))
	if uint32(mP) < uint32(g) {
		goto wW
	}
	SN = mP
wX:
	if uint32(mP) < uint32(g) {
		goto wY
	}
	SO = 465
wZ:
	b = SN
	f = SO
	goto a
eD:
	mO = SM + b
	aOR = int32(*(*uint8)(unsafe.Add(a, uint32(mO)+2)))
	aOS = int32(*(*uint8)(unsafe.Add(a, uint32(mO)+1)))
	aOT = int32(*(*uint8)(unsafe.Add(a, uint32(mO))))
	aoE = aOT
	aoF = aOR
	aoG = aOS
	aoH = mO + 7
	goto dH
kJ:
	SL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+11)))
	if SL != 247 {
		goto wV
	}
	SM = 13
	goto eD
kI:
	aOG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Sp = *(*int32)(unsafe.Add(a, uint32(e+aOG<<3)))
	Sq = 16
	h9 = Sp + Sq
	mJ = *(*int32)(unsafe.Add(a, uint32(h9)))
	aqO = *(*int64)(unsafe.Add(a, uint32(mJ+Sq)))
	if aqO&32 == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Sr = *(*int32)(unsafe.Add(a, uint32(mJ+32)))
	aOH = *(*int32)(unsafe.Add(a, uint32(Sr)+52))
	if aOH == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aOI = int32(*(*uint8)(unsafe.Add(a, uint32(Sr)+4)))
	if aOI&3 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aOJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aOJ&111 != 65 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Ss = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	St = Ss << 24
	Su = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	Sv = 16
	Sw = Su << (uint(Sv) % 32)
	Sx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	Sy = Sx << 8
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	Sz = St | (Sw | (Sy | u9))
	aOK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ia = *(*int32)(unsafe.Add(a, uint32(e+aOK<<3)))
	va = Sz + ia
	if uint32(va) < uint32(int32(uint32(base.I32_wrap_i64(aqO))>>(uint(Sv)%32))) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	mK = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aOL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(ib-8))) = 4294967296
	SA = 12
	ge = ib - SA
	*(*int32)(unsafe.Add(a, uint32(ge))) = aOL + 48
	*(*int32)(unsafe.Add(a, uint32(mL))) = ge
	c6 = ib - 16
	*(*int32)(unsafe.Add(a, uint32(c6))) = SA
	aOM = *(*int32)(unsafe.Add(a, uint32(mK)+132))
	*(*int32)(unsafe.Add(a, uint32(aOM)+36)) = ge
	SB = *(*int32)(unsafe.Add(a, uint32(mK)+112))
	vb = *(*int32)(unsafe.Add(a, uint32(SB)+60))
	*(*int32)(unsafe.Add(a, uint32(SB)+60)) = c6
	vc = mK + 112
	aON = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aOO = *(*int32)(unsafe.Add(a, uint32(aON)+4))
	if uint32(c6) < uint32(aOO+va<<3+1072) {
		goto w0
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = l2
	if ia == 0 {
		qy = c6
		goto bX
	}
	SE = ia & 3
	if uint32(ia) < 4 {
		aon = c6
		aoo = 0
		goto dI
	}
	ve = 0
	SF = ve
	vf = ve
	vg = -32
w1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mM = c6 + vg
	SG = 24
	mN = vf + ib
	bqB = *(*int64)(unsafe.Add(a, uint32(mN)))
	*(*int64)(unsafe.Add(a, uint32(mM+SG))) = bqB
	SH = 16
	SI = 8
	bqC = *(*int64)(unsafe.Add(a, uint32(mN+SI)))
	*(*int64)(unsafe.Add(a, uint32(mM+SH))) = bqC
	bqD = *(*int64)(unsafe.Add(a, uint32(mN+SH)))
	*(*int64)(unsafe.Add(a, uint32(mM+SI))) = bqD
	bqE = *(*int64)(unsafe.Add(a, uint32(mN+SG)))
	*(*int64)(unsafe.Add(a, uint32(mM))) = bqE
	SJ = 32
	SK = vf + SJ
	vh = SF - 4
	if ve-ia&-4 != vh {
		SF = vh
		vf = SK
		vg = vg - SJ
		goto w1
	}
	goto mv
kB:
	R7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aOp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	R8 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f&65535 != 236 {
		goto w2
	}
	aOq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aOq == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Sa = 3
	Sb = R7 << (uint(Sa) % 32)
	bqy = *(*int64)(unsafe.Add(a, uint32(q+Sb)))
	bqz = *(*int64)(unsafe.Add(a, uint32(Sb+e)))
	bqA = int64(*(*uint32)(unsafe.Add(a, uint32(e+R8<<(uint(Sa)%32)))))
	aqK = bqy | bqz
	aqL = bqA | -498216206336
	mE = b + 5
w3:
	mF = *(*int32)(unsafe.Add(a, uint32(e+aOp<<3)))
	aqM = *(*int64)(unsafe.Add(a, uint32(mF+16)))
	if aqM&32 == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Sc = *(*int32)(unsafe.Add(a, uint32(mF+32)))
	aOr = *(*int32)(unsafe.Add(a, uint32(Sc)+52))
	if aOr == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aOs = int32(*(*uint8)(unsafe.Add(a, uint32(Sc)+4)))
	if aOs&3|base.B2i32(int32(uint32(base.I32_wrap_i64(aqM))>>16) != base.B2i32(f&65535 == 236)) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	mG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aOt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u5 = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(u5-8))) = 4294967296
	Sd = 12
	gc = u5 - Sd
	*(*int32)(unsafe.Add(a, uint32(gc))) = aOt + 48
	*(*int32)(unsafe.Add(a, uint32(mH))) = gc
	gd = u5 - 16
	*(*int32)(unsafe.Add(a, uint32(gd))) = Sd
	aOu = *(*int32)(unsafe.Add(a, uint32(mG)+132))
	*(*int32)(unsafe.Add(a, uint32(aOu)+36)) = gc
	Se = *(*int32)(unsafe.Add(a, uint32(mG)+112))
	u6 = *(*int32)(unsafe.Add(a, uint32(Se)+60))
	*(*int32)(unsafe.Add(a, uint32(Se)+60)) = gd
	u7 = mG + 112
	aOv = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aOw = *(*int32)(unsafe.Add(a, uint32(aOv)+4))
	if uint32(gd) < uint32(aOw+1088) {
		goto w4
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = l2
	if f&65535 != 236 {
		goto w5
	}
	Sh = gd - 8
	*(*int64)(unsafe.Add(a, uint32(Sh))) = aqK
	mI = Sh
	Si = 130
w6:
	*(*int32)(unsafe.Add(a, uint32(mI-12))) = mF
	*(*int64)(unsafe.Add(a, uint32(mI-8))) = aqL
	Sj = mI - 16
	*(*int32)(unsafe.Add(a, uint32(Sj))) = Si
	aOz = *(*int32)(unsafe.Add(a, uint32(mF+32)))
	Sk = *(*int32)(unsafe.Add(a, uint32(aOz)+52))
	if Sk == 0 {
		goto w7
	}
	Sl = *(*int32)(unsafe.Add(a, uint32(Sk)+8))
	Sm = Sl
	Sn = Sl + 33
w8:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	aOB = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aOC = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	m.StepsLeft = c - 1
	So = Fn5212(m, mG, aOB, aOC, Sj, 0, d+16, Sn, Sm)
	a = m.M
	c = m.StepsLeft
	if So != 0 {
		goto w9
	}
	aqN = *(*int64)(unsafe.Add(a, uint32(d)+16))
	aOD = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = aOD
	aOE = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(aOE)+60)) = u6
	if uint32(g) <= uint32(mE) {
		n = d
		o = aqN
		goto c
	}
	aOF = int32(*(*uint16)(unsafe.Add(a, uint32(mE))))
	b = mE + 2
	f = aOF
	p = aqN
	goto a
kH:
	R4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	R5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	R6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f&65535 == 252 {
		goto ng
	}
	aoE = R6
	aoF = R4
	aoG = R5
	aoH = b + 7
	goto dH
kD:
	R0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(R0) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aOl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aOm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aOn = *(*int32)(unsafe.Add(a, uint32(e+aOm<<3)))
	m.StepsLeft = c - 1
	R1 = Fn1779(m, aOl, aOn)
	a = m.M
	c = m.StepsLeft
	if R1 == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	R2 = R0 << 3
	*(*int64)(unsafe.Add(a, uint32(q+R2))) = -489626271744
	*(*int64)(unsafe.Add(a, uint32(R2+e))) = base.I64_extend_i32_u(R1)
	R3 = b + 2
	if uint32(g) <= uint32(R3) {
		b = R3
		f = 465
		goto a
	}
	aOo = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aOo
	goto a
kT:
	aNv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Rv = 3
	bH = *(*int32)(unsafe.Add(a, uint32(e+aNv<<(uint(Rv)%32))))
	aNw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	F = *(*int32)(unsafe.Add(a, uint32(e+aNw<<(uint(Rv)%32))))
	Rw = F + 24
	aNx = *(*int32)(unsafe.Add(a, uint32(Rw)))
	if aNx != 0 {
		goto aC
	}
	f9 = 0
	aNy = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aNz = int32(*(*uint8)(unsafe.Add(a, uint32(aNy-16))))
	if aNz&8 != 0 {
		c4 = f9
		goto F
	}
	aqC = *(*int64)(unsafe.Add(a, uint32(F+16)))
	if aqC&-4294967296 == -515396075520 {
		c4 = f9
		goto F
	}
	Rx = base.I32_wrap_i64(aqC)
	if Rx == 0 {
		c4 = f9
		goto F
	}
	aqD = *(*int64)(unsafe.Add(a, uint32(Rx+40)))
	if base.B2i32(aqD&8 == 0) == 0 {
		goto xa
	}
	if aqD&16 == 0 {
		c4 = f9
		goto F
	}
	aNA = *(*int32)(unsafe.Add(a, uint32(F+24)))
	if aNA != 0 {
		c4 = f9
		goto F
	}
	aNB = *(*int32)(unsafe.Add(a, uint32(F+32)))
	if aNB != 0 {
		c4 = f9
		goto F
	}
	aNC = *(*int32)(unsafe.Add(a, uint32(F+56)))
	if aNC != 0 {
		c4 = 1
		goto F
	}
	aND = *(*int32)(unsafe.Add(a, uint32(F - -64)))
	c4 = base.B2i32(aND != 0)
F:
	Ry = c4
xb:
	if Ry != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aNE = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aNF = int32(*(*uint8)(unsafe.Add(a, uint32(aNE-16))))
	if aNF&8 == 0 {
		goto aC
	}
	Rz = *(*int32)(unsafe.Add(a, uint32(F+16)))
	aNG = *(*int32)(unsafe.Add(a, uint32(Rz)))
	aNH = *(*int32)(unsafe.Add(a, uint32(aNG)))
	aNI = *(*int32)(unsafe.Add(a, uint32(aNH)))
	if aNI != 25489056 {
		goto aC
	}
	aNJ = *(*int32)(unsafe.Add(a, uint32(F+48)))
	if aNJ == 0 {
		goto aC
	}
	aNK = *(*int32)(unsafe.Add(a, uint32(Rz+16)))
	aNL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aNK)+8))))
	aNM = *(*int32)(unsafe.Add(a, uint32(F)))
	aNN = *(*int32)(unsafe.Add(a, uint32(aNM)))
	h6 = *(*int32)(unsafe.Add(a, uint32(aNN)))
	if base.B2i32(uint32(h6) < 25493792)|base.B2i32(25494656 <= uint32(h6)) != 0 {
		goto xc
	}
	RA = 25494368
	if uint32(h6) < uint32(RA) {
		goto xd
	}
	RB = RA
xe:
	if uint32(h6) < 25494080 {
		goto xf
	}
	RC = RB
xg:
	RD = base.I32_div_s(h6-RC, int32(24))
	if base.B2i32(14 < uint32(RD))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(RD)%32))&1 == 0) != 0 {
		goto xh
	}
aC:
	RE = *(*int32)(unsafe.Add(a, uint32(Rw)))
	if RE != 0 {
		goto xi
	}
	ga = 0
	aNO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aNP = int32(*(*uint8)(unsafe.Add(a, uint32(aNO-16))))
	if aNP&8 != 0 {
		c5 = ga
		goto G
	}
	aqE = *(*int64)(unsafe.Add(a, uint32(F+16)))
	if aqE&-4294967296 == -515396075520 {
		c5 = ga
		goto G
	}
	RF = base.I32_wrap_i64(aqE)
	if RF == 0 {
		c5 = ga
		goto G
	}
	aqF = *(*int64)(unsafe.Add(a, uint32(RF+40)))
	if base.B2i32(aqF&8 == 0) == 0 {
		goto xj
	}
	if aqF&16 == 0 {
		c5 = ga
		goto G
	}
	aNQ = *(*int32)(unsafe.Add(a, uint32(F+24)))
	if aNQ != 0 {
		c5 = ga
		goto G
	}
	aNR = *(*int32)(unsafe.Add(a, uint32(F+32)))
	if aNR != 0 {
		c5 = ga
		goto G
	}
	aNS = *(*int32)(unsafe.Add(a, uint32(F+56)))
	if aNS != 0 {
		c5 = 1
		goto G
	}
	aNT = *(*int32)(unsafe.Add(a, uint32(F - -64)))
	c5 = base.B2i32(aNT != 0)
G:
	RG = c5
xk:
	if RG != 0 {
		goto as
	}
	aNU = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aNV = int32(*(*uint8)(unsafe.Add(a, uint32(aNU-16))))
	if aNV&8 == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	RH = *(*int32)(unsafe.Add(a, uint32(F+16)))
	aNW = *(*int32)(unsafe.Add(a, uint32(RH)))
	aNX = *(*int32)(unsafe.Add(a, uint32(aNW)))
	aNY = *(*int32)(unsafe.Add(a, uint32(aNX)))
	if aNY != 25489056 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aNZ = *(*int32)(unsafe.Add(a, uint32(F+48)))
	if aNZ == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aN0 = *(*int32)(unsafe.Add(a, uint32(RH+16)))
	aN1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN0)+8))))
	aN2 = *(*int32)(unsafe.Add(a, uint32(F+32)))
	aN3 = *(*int32)(unsafe.Add(a, uint32(F)))
	aN4 = *(*int32)(unsafe.Add(a, uint32(aN3)))
	h7 = *(*int32)(unsafe.Add(a, uint32(aN4)))
	if base.B2i32(uint32(h7) < 25493792)|base.B2i32(25494656 <= uint32(h7)) != 0 {
		goto xl
	}
	RI = 25494368
	if uint32(h7) < uint32(RI) {
		goto xm
	}
	RJ = RI
xn:
	if uint32(h7) < 25494080 {
		goto xo
	}
	RK = RJ
xp:
	u1 = base.I32_div_s(h7-RK, int32(24))
	if base.B2i32(14 < uint32(u1))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(u1)%32))&1 == 0) != 0 {
		goto xq
	}
	aN5 = *(*int32)(unsafe.Add(a, uint32(u1<<2)+uint32(_consts[11])))
	RL = aN5
xr:
	aN6 = base.I32_div_u_s(aN1-aN2, RL)
	RM = aN6
xs:
	if uint32(RM) <= uint32(bH) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	bI = d + 16
	aN7 = *(*int32)(unsafe.Add(a, uint32(F)))
	aN8 = *(*int32)(unsafe.Add(a, uint32(aN7)))
	u2 = *(*int32)(unsafe.Add(a, uint32(aN8)))
	RN = 25494368
	if uint32(u2) < uint32(RN) {
		goto xt
	}
	RO = RN
xu:
	if uint32(u2) < 25494080 {
		goto xv
	}
	RP = RO
xw:
	aN9 = base.I32_div_s(u2-RP, int32(24))
	switch aN9 {
	case 0:
		goto xx
	case 1:
		goto xy
	case 2:
		goto xz
	case 3:
		goto xA
	case 4:
		goto xB
	case 5:
		goto xC
	case 6:
		goto xD
	case 7:
		goto xE
	case 8:
		goto xF
	case 9, 10:
		RZ = 0
		goto eE
	case 11:
		goto xG
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599220
	base.Wasm_trap_unreachable()
	for {
	}
kR:
	aMS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Rd = 3
	bqp = *(*int64)(unsafe.Add(a, uint32(e+aMS<<(uint(Rd)%32))))
	aMT = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	V = *(*int32)(unsafe.Add(a, uint32(e+aMT<<(uint(Rd)%32))))
	Re = V + 24
	aMU = *(*int32)(unsafe.Add(a, uint32(Re)))
	if aMU != 0 {
		goto aD
	}
	f7 = 0
	aMV = *(*int32)(unsafe.Add(a, uint32(V)+12))
	aMW = int32(*(*uint8)(unsafe.Add(a, uint32(aMV-16))))
	if aMW&8 != 0 {
		c2 = f7
		goto H
	}
	aqx = *(*int64)(unsafe.Add(a, uint32(V+16)))
	if aqx&-4294967296 == -515396075520 {
		c2 = f7
		goto H
	}
	Rf = base.I32_wrap_i64(aqx)
	if Rf == 0 {
		c2 = f7
		goto H
	}
	aqy = *(*int64)(unsafe.Add(a, uint32(Rf+40)))
	if base.B2i32(aqy&8 == 0) == 0 {
		goto xH
	}
	if aqy&16 == 0 {
		c2 = f7
		goto H
	}
	aMX = *(*int32)(unsafe.Add(a, uint32(V+24)))
	if aMX != 0 {
		c2 = f7
		goto H
	}
	aMY = *(*int32)(unsafe.Add(a, uint32(V+32)))
	if aMY != 0 {
		c2 = f7
		goto H
	}
	aMZ = *(*int32)(unsafe.Add(a, uint32(V+56)))
	if aMZ != 0 {
		c2 = 1
		goto H
	}
	aM0 = *(*int32)(unsafe.Add(a, uint32(V - -64)))
	c2 = base.B2i32(aM0 != 0)
H:
	Rg = c2
xI:
	if Rg != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aM1 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	aM2 = int32(*(*uint8)(unsafe.Add(a, uint32(aM1-16))))
	if aM2&8 == 0 {
		goto aD
	}
	Rh = *(*int32)(unsafe.Add(a, uint32(V+16)))
	aM3 = *(*int32)(unsafe.Add(a, uint32(Rh)))
	aM4 = *(*int32)(unsafe.Add(a, uint32(aM3)))
	aM5 = *(*int32)(unsafe.Add(a, uint32(aM4)))
	if aM5 != 25489056 {
		goto aD
	}
	aM6 = *(*int32)(unsafe.Add(a, uint32(V+48)))
	if aM6 == 0 {
		goto aD
	}
	aM7 = *(*int32)(unsafe.Add(a, uint32(Rh+16)))
	aM8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM7)+8))))
	aM9 = *(*int32)(unsafe.Add(a, uint32(V)))
	aNa = *(*int32)(unsafe.Add(a, uint32(aM9)))
	h3 = *(*int32)(unsafe.Add(a, uint32(aNa)))
	if base.B2i32(uint32(h3) < 25493792)|base.B2i32(25494656 <= uint32(h3)) != 0 {
		goto xJ
	}
	Ri = 25494368
	if uint32(h3) < uint32(Ri) {
		goto xK
	}
	Rj = Ri
xL:
	if uint32(h3) < 25494080 {
		goto xM
	}
	Rk = Rj
xN:
	Rl = base.I32_div_s(h3-Rk, int32(24))
	if base.B2i32(14 < uint32(Rl))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(Rl)%32))&1 == 0) != 0 {
		goto xO
	}
aD:
	Rm = *(*int32)(unsafe.Add(a, uint32(Re)))
	if Rm != 0 {
		h5 = Rm
		goto a3
	}
	f8 = 0
	aNb = *(*int32)(unsafe.Add(a, uint32(V)+12))
	aNc = int32(*(*uint8)(unsafe.Add(a, uint32(aNb-16))))
	if aNc&8 != 0 {
		c3 = f8
		goto I
	}
	aqz = *(*int64)(unsafe.Add(a, uint32(V+16)))
	if aqz&-4294967296 == -515396075520 {
		c3 = f8
		goto I
	}
	Rn = base.I32_wrap_i64(aqz)
	if Rn == 0 {
		c3 = f8
		goto I
	}
	aqA = *(*int64)(unsafe.Add(a, uint32(Rn+40)))
	if base.B2i32(aqA&8 == 0) == 0 {
		goto xP
	}
	if aqA&16 == 0 {
		c3 = f8
		goto I
	}
	aNd = *(*int32)(unsafe.Add(a, uint32(V+24)))
	if aNd != 0 {
		c3 = f8
		goto I
	}
	aNe = *(*int32)(unsafe.Add(a, uint32(V+32)))
	if aNe != 0 {
		c3 = f8
		goto I
	}
	aNf = *(*int32)(unsafe.Add(a, uint32(V+56)))
	if aNf != 0 {
		c3 = 1
		goto I
	}
	aNg = *(*int32)(unsafe.Add(a, uint32(V - -64)))
	c3 = base.B2i32(aNg != 0)
I:
	Ro = c3
xQ:
	if Ro != 0 {
		goto as
	}
	mD = 0
	aNh = *(*int32)(unsafe.Add(a, uint32(V)+12))
	aNi = int32(*(*uint8)(unsafe.Add(a, uint32(aNh-16))))
	if aNi&8 == mD {
		h5 = mD
		goto a3
	}
	Rp = *(*int32)(unsafe.Add(a, uint32(V+16)))
	aNj = *(*int32)(unsafe.Add(a, uint32(Rp)))
	aNk = *(*int32)(unsafe.Add(a, uint32(aNj)))
	aNl = *(*int32)(unsafe.Add(a, uint32(aNk)))
	if aNl != 25489056 {
		h5 = mD
		goto a3
	}
	aNm = *(*int32)(unsafe.Add(a, uint32(V+48)))
	if aNm == 0 {
		h5 = mD
		goto a3
	}
	aNn = *(*int32)(unsafe.Add(a, uint32(Rp+16)))
	aNo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aNn)+8))))
	aNp = *(*int32)(unsafe.Add(a, uint32(V+32)))
	aNq = *(*int32)(unsafe.Add(a, uint32(V)))
	aNr = *(*int32)(unsafe.Add(a, uint32(aNq)))
	h4 = *(*int32)(unsafe.Add(a, uint32(aNr)))
	if base.B2i32(uint32(h4) < 25493792)|base.B2i32(25494656 <= uint32(h4)) != 0 {
		goto xR
	}
	Rq = 25494368
	if uint32(h4) < uint32(Rq) {
		goto xS
	}
	Rr = Rq
xT:
	if uint32(h4) < 25494080 {
		goto xU
	}
	Rs = Rr
xV:
	u0 = base.I32_div_s(h4-Rs, int32(24))
	if base.B2i32(14 < uint32(u0))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(u0)%32))&1 == 0) != 0 {
		goto xW
	}
	aNs = *(*int32)(unsafe.Add(a, uint32(u0<<2)+uint32(_consts[11])))
	Rt = aNs
xX:
	aNt = base.I32_div_u_s(aNo-aNp, Rt)
	h5 = aNt
a3:
	aqB = base.I64_extend_i32_u(base.B2i32(uint32(base.I32_wrap_i64(bqp)) < uint32(h5))) | -515396075520
	Ru = b + 3
	if uint32(g) <= uint32(Ru) {
		b = Ru
		f = 465
		p = aqB
		goto a
	}
	aNu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aNu
	p = aqB
	goto a
kz:
	aMa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	uY = 3
	DF = *(*int64)(unsafe.Add(a, uint32(e+aMa<<(uint(uY)%32))))
	aMb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aqs = int64(*(*uint32)(unsafe.Add(a, uint32(e+aMb<<(uint(uY)%32)))))
	aMc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aMd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aMe = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	O = *(*int32)(unsafe.Add(a, uint32(e+aMe<<(uint(uY)%32))))
	QV = O + 24
	aMf = *(*int32)(unsafe.Add(a, uint32(QV)))
	if aMf != 0 {
		goto aE
	}
	f5 = 0
	aMg = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aMh = int32(*(*uint8)(unsafe.Add(a, uint32(aMg-16))))
	if aMh&8 != 0 {
		c0 = f5
		goto J
	}
	aqt = *(*int64)(unsafe.Add(a, uint32(O+16)))
	if aqt&-4294967296 == -515396075520 {
		c0 = f5
		goto J
	}
	QW = base.I32_wrap_i64(aqt)
	if QW == 0 {
		c0 = f5
		goto J
	}
	aqu = *(*int64)(unsafe.Add(a, uint32(QW+40)))
	if base.B2i32(aqu&8 == 0) == 0 {
		goto xY
	}
	if aqu&16 == 0 {
		c0 = f5
		goto J
	}
	aMi = *(*int32)(unsafe.Add(a, uint32(O+24)))
	if aMi != 0 {
		c0 = f5
		goto J
	}
	aMj = *(*int32)(unsafe.Add(a, uint32(O+32)))
	if aMj != 0 {
		c0 = f5
		goto J
	}
	aMk = *(*int32)(unsafe.Add(a, uint32(O+56)))
	if aMk != 0 {
		c0 = 1
		goto J
	}
	aMl = *(*int32)(unsafe.Add(a, uint32(O - -64)))
	c0 = base.B2i32(aMl != 0)
J:
	QX = c0
xZ:
	if QX != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aMm = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aMn = int32(*(*uint8)(unsafe.Add(a, uint32(aMm-16))))
	if aMn&8 == 0 {
		goto aE
	}
	QY = *(*int32)(unsafe.Add(a, uint32(O+16)))
	aMo = *(*int32)(unsafe.Add(a, uint32(QY)))
	aMp = *(*int32)(unsafe.Add(a, uint32(aMo)))
	aMq = *(*int32)(unsafe.Add(a, uint32(aMp)))
	if aMq != 25489056 {
		goto aE
	}
	aMr = *(*int32)(unsafe.Add(a, uint32(O+48)))
	if aMr == 0 {
		goto aE
	}
	aMs = *(*int32)(unsafe.Add(a, uint32(QY+16)))
	aMt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aMs)+8))))
	aMu = *(*int32)(unsafe.Add(a, uint32(O)))
	aMv = *(*int32)(unsafe.Add(a, uint32(aMu)))
	h1 = *(*int32)(unsafe.Add(a, uint32(aMv)))
	if base.B2i32(uint32(h1) < 25493792)|base.B2i32(25494656 <= uint32(h1)) != 0 {
		goto x0
	}
	QZ = 25494368
	if uint32(h1) < uint32(QZ) {
		goto x1
	}
	Q0 = QZ
x2:
	if uint32(h1) < 25494080 {
		goto x3
	}
	Q1 = Q0
x4:
	Q2 = base.I32_div_s(h1-Q1, int32(24))
	if base.B2i32(14 < uint32(Q2))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(Q2)%32))&1 == 0) != 0 {
		goto x5
	}
aE:
	Q3 = *(*int32)(unsafe.Add(a, uint32(QV)))
	if Q3 != 0 {
		goto x6
	}
	f6 = 0
	aMw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aMx = int32(*(*uint8)(unsafe.Add(a, uint32(aMw-16))))
	if aMx&8 != 0 {
		c1 = f6
		goto K
	}
	aqv = *(*int64)(unsafe.Add(a, uint32(O+16)))
	if aqv&-4294967296 == -515396075520 {
		c1 = f6
		goto K
	}
	Q4 = base.I32_wrap_i64(aqv)
	if Q4 == 0 {
		c1 = f6
		goto K
	}
	aqw = *(*int64)(unsafe.Add(a, uint32(Q4+40)))
	if base.B2i32(aqw&8 == 0) == 0 {
		goto x7
	}
	if aqw&16 == 0 {
		c1 = f6
		goto K
	}
	aMy = *(*int32)(unsafe.Add(a, uint32(O+24)))
	if aMy != 0 {
		c1 = f6
		goto K
	}
	aMz = *(*int32)(unsafe.Add(a, uint32(O+32)))
	if aMz != 0 {
		c1 = f6
		goto K
	}
	aMA = *(*int32)(unsafe.Add(a, uint32(O+56)))
	if aMA != 0 {
		c1 = 1
		goto K
	}
	aMB = *(*int32)(unsafe.Add(a, uint32(O - -64)))
	c1 = base.B2i32(aMB != 0)
K:
	Q5 = c1
x8:
	if Q5 != 0 {
		goto as
	}
	aMC = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aMD = int32(*(*uint8)(unsafe.Add(a, uint32(aMC-16))))
	if aMD&8 == 0 {
		goto ck
	}
	Q6 = *(*int32)(unsafe.Add(a, uint32(O+16)))
	aME = *(*int32)(unsafe.Add(a, uint32(Q6)))
	aMF = *(*int32)(unsafe.Add(a, uint32(aME)))
	aMG = *(*int32)(unsafe.Add(a, uint32(aMF)))
	if aMG != 25489056 {
		goto ck
	}
	aMH = *(*int32)(unsafe.Add(a, uint32(O+48)))
	if aMH == 0 {
		goto ck
	}
	aMI = *(*int32)(unsafe.Add(a, uint32(Q6+16)))
	aMJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aMI)+8))))
	aMK = *(*int32)(unsafe.Add(a, uint32(O+32)))
	aML = *(*int32)(unsafe.Add(a, uint32(O)))
	aMM = *(*int32)(unsafe.Add(a, uint32(aML)))
	h2 = *(*int32)(unsafe.Add(a, uint32(aMM)))
	if base.B2i32(uint32(h2) < 25493792)|base.B2i32(25494656 <= uint32(h2)) != 0 {
		goto x9
	}
	Q7 = 25494368
	if uint32(h2) < uint32(Q7) {
		goto ya
	}
	Q8 = Q7
yb:
	if uint32(h2) < 25494080 {
		goto yc
	}
	Q9 = Q8
yd:
	uZ = base.I32_div_s(h2-Q9, int32(24))
	if base.B2i32(14 < uint32(uZ))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(uZ)%32))&1 == 0) != 0 {
		goto ye
	}
	aMN = *(*int32)(unsafe.Add(a, uint32(uZ<<2)+uint32(_consts[11])))
	Ra = aMN
yf:
	aMO = base.I32_div_u_s(aMJ-aMK, Ra)
	Rb = aMO
yg:
	if uint32(base.I32_wrap_i64(aqs)) < uint32(Rb) {
		goto yh
	}
ck:
	if aMc != 0 {
		goto eF
	}
	k = l0
	l = l1
	h = l2
	i = l3
	j = d
	goto b
kr:
	QS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if 15 < uint32(QS) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aL6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	uX = 3
	aqp = *(*int64)(unsafe.Add(a, uint32(e+aL6<<(uint(uX)%32))))
	aL7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aqq = *(*int64)(unsafe.Add(a, uint32(e+aL7<<(uint(uX)%32))))
	aL8 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	QT = QS << (uint(uX) % 32)
	*(*int64)(unsafe.Add(a, uint32(q+QT))) = -541165879296
	if base.B2i32(aL8 != 0)^base.B2i32(base.I32_wrap_i64(aqq) < base.I32_wrap_i64(aqp)) != 0 {
		goto yi
	}
	aqr = aqp
yj:
	*(*int64)(unsafe.Add(a, uint32(QT+e))) = base.I64_extend32_s(aqr)
	QU = b + 4
	if uint32(g) <= uint32(QU) {
		b = QU
		f = 465
		goto a
	}
	aL9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	b = b + 6
	f = aL9
	goto a
jC:
	aL4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	QR = aL4 << 3
	bqn = *(*int64)(unsafe.Add(a, uint32(q+QR)))
	bqo = *(*int64)(unsafe.Add(a, uint32(QR+e)))
	aqo = base.I64_extend_i32_u(base.B2i32((bqn|bqo)&-4294967296 == -498216206336)) | -515396075520
	if uint32(g) <= uint32(b+1) {
		n = d
		o = aqo
		goto c
	}
	aL5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aL5
	p = aqo
	goto a
jv:
	aLp = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bn = *(*int32)(unsafe.Add(a, uint32(e+aLp<<3)))
	aLq = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	my = aLq - 16
	aLr = *(*int32)(unsafe.Add(a, uint32(my)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(my)+4))
	if aLr != cZ {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aLs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	QB = aLs << 3
	bql = *(*int64)(unsafe.Add(a, uint32(e+QB)))
	bqm = *(*int64)(unsafe.Add(a, uint32(QB+q)))
	uJ = *(*int32)(unsafe.Add(a, uint32(my)+8))
	if uint32(uJ) <= uint32(cZ) {
		goto yk
	}
	uP = cZ
	QG = my
yl:
	uQ = cZ + 1
	if uint32(uQ) < uint32(uP) {
		goto ym
	}
	QJ = QG
yn:
	*(*int32)(unsafe.Add(a, uint32(QJ)+4)) = uQ
	aLT = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	QK = 16
	QL = aLT - QK
	aLU = *(*int32)(unsafe.Add(a, uint32(QL)+4))
	*(*int32)(unsafe.Add(a, uint32(QL)+12)) = aLU
	QM = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	aLV = *(*int32)(unsafe.Add(a, uint32(QM-QK)))
	DE = bql | bqm
	*(*int64)(unsafe.Add(a, uint32(QM+cZ<<3))) = DE
	if uint64(DE) < 18446743571198377984 {
		goto cl
	}
	aK = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(DE)&-1048576)))
	if aK == 0 {
		goto cl
	}
	mC = 1
	ea = int32(uint32(aLV)>>21) + cZ
	QN = *(*int32)(unsafe.Add(a, uint32(aK)+188))
	uT = bn | mC
	if QN != uT {
		goto cm
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aK)+192))
	if uint32(ea) < uint32(f4) {
		goto yo
	}
	aLX = *(*int32)(unsafe.Add(a, uint32(aK)+196))
	QP = aLX + f4
	if uint32(QP) < uint32(ea) {
		goto cm
	}
	uU = ea + mC
	uV = QP
yp:
	if uint32(ea) < uint32(f4) {
		goto yq
	}
	uW = f4
yr:
	*(*int32)(unsafe.Add(a, uint32(aK)+192)) = uW
	if uint32(uU) < uint32(uV) {
		goto ys
	}
	QQ = uU
yt:
	*(*int32)(unsafe.Add(a, uint32(aK)+196)) = QQ - uW
cl:
	aqn = base.I64_extend_i32_u(uQ) | -541165879296
	if uint32(g) <= uint32(b+2) {
		n = d
		o = aqn
		goto c
	}
	aL3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aL3
	p = aqn
	goto a
ju:
	aKk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	uq = 3
	P7 = aKk << (uint(uq) % 32)
	bqj = *(*int64)(unsafe.Add(a, uint32(q+P7)))
	bqk = *(*int64)(unsafe.Add(a, uint32(P7+e)))
	g6 = bqj | bqk
	aKl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aH = *(*int32)(unsafe.Add(a, uint32(e+aKl<<(uint(uq)%32))))
	P8 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	mr = P8 - 16
	f0 = *(*int32)(unsafe.Add(a, uint32(mr)+4))
	aKm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	cY = *(*int32)(unsafe.Add(a, uint32(e+aKm<<(uint(uq)%32))))
	if uint32(cY) < uint32(f0) {
		goto yu
	}
	if uint32(f0) < uint32(cY) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aKH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aKH == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aKI = *(*int32)(unsafe.Add(a, uint32(mr)+8))
	if uint32(aKI) <= uint32(cY) {
		goto yv
	}
	Qn = mr
	uB = f0
yw:
	Qo = f0 + 1
	if uint32(Qo) < uint32(uB) {
		goto yx
	}
	Qr = Qn
yy:
	*(*int32)(unsafe.Add(a, uint32(Qr)+4)) = Qo
	uE = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aLa = *(*int32)(unsafe.Add(a, uint32(aH)))
	aLb = *(*int32)(unsafe.Add(a, uint32(aLa)))
	aLc = *(*int32)(unsafe.Add(a, uint32(aLb)))
	if aLc != 25358736 {
		mw = uE
		goto eG
	}
	Qs = uE - 16
	Qt = *(*int32)(unsafe.Add(a, uint32(Qs)+12))
	if uint32(cY) < uint32(Qt) {
		mw = uE
		goto eG
	}
	Qu = Qt + 1
	if Qu < 0 {
		goto yz
	}
	Qw = Qs
yA:
	*(*int32)(unsafe.Add(a, uint32(Qw)+12)) = Qu
	aLf = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	mw = aLf
eG:
	aLg = *(*int32)(unsafe.Add(a, uint32(mw-16)))
	*(*int64)(unsafe.Add(a, uint32(mw+cY<<3))) = g6
	if uint64(g6) < 18446743571198377984 {
		goto ae
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g6)&-1048576)))
	if aJ == 0 {
		goto ae
	}
	mx = 1
	d9 = int32(uint32(aLg)>>21) + cY
	Qx = *(*int32)(unsafe.Add(a, uint32(aJ)+188))
	uF = aH | mx
	if Qx != uF {
		goto cn
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aJ)+192))
	if uint32(d9) < uint32(f3) {
		goto yB
	}
	aLi = *(*int32)(unsafe.Add(a, uint32(aJ)+196))
	Qz = aLi + f3
	if uint32(Qz) < uint32(d9) {
		goto cn
	}
	uG = d9 + mx
	uH = Qz
yC:
	if uint32(d9) < uint32(f3) {
		goto yD
	}
	uI = f3
yE:
	*(*int32)(unsafe.Add(a, uint32(aJ)+192)) = uI
	if uint32(uG) < uint32(uH) {
		goto yF
	}
	QA = uG
yG:
	*(*int32)(unsafe.Add(a, uint32(aJ)+196)) = QA - uI
ae:
	if uint32(g) <= uint32(b+4) {
		n = d
		o = p
		goto c
	}
	aLo = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	b = b + 6
	f = aLo
	goto a
jt:
	aJW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	hX = *(*int32)(unsafe.Add(a, uint32(e+aJW<<3)))
	if hX < 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aJX = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	PW = *(*int32)(unsafe.Add(a, uint32(e+aJX<<3)))
	uj = *(*int32)(unsafe.Add(a, uint32(PW)+12))
	uk = uj - 16
	aJY = *(*int32)(unsafe.Add(a, uint32(uk)+4))
	if uint32(aJY) <= uint32(hX) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aJZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aJ0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aJ0 != 0 {
		goto yH
	}
	PZ = uj + hX<<3
	aqj = *(*int64)(unsafe.Add(a, uint32(PZ)))
	if aqj&-4294967296 == -506806140928 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aJ1 = *(*int32)(unsafe.Add(a, uint32(uk)))
	P0 = aJ1
	P1 = PZ
	DC = aqj
yI:
	P2 = aJZ << 3
	bqh = *(*int64)(unsafe.Add(a, uint32(q+P2)))
	bqi = *(*int64)(unsafe.Add(a, uint32(P2+e)))
	DD = bqh | bqi
	if uint64(DC) < 18446743571198377984 {
		goto aF
	}
	hY = base.I32_wrap_i64(DC)
	mp = hY & -1048576
	aJ2 = *(*int32)(unsafe.Add(a, uint32(mp)))
	if aJ2 != 0 {
		goto aF
	}
	ul = *(*int32)(unsafe.Add(a, uint32(mp)+32))
	aJ3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ul)+8))))
	if aJ3 == 0 {
		goto aF
	}
	aJ4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mp+int32(uint32(hY)>>6)&16380-192)))))
	if int32(uint32(aJ4)>>(uint(int32(uint32(hY)>>3))%32))&1 != 0 {
		goto aF
	}
	aJ5 = int32(*(*uint8)(unsafe.Add(a, uint32(ul)+16)))
	if aJ5 == 1 {
		goto yJ
	}
yK:
	aJ9 = *(*int32)(unsafe.Add(a, uint32(ul)+4))
	aKa = int32(*(*uint8)(unsafe.Add(a, uint32(hY&-4096)+4)))
	aKb = *(*int32)(unsafe.Add(a, uint32(aKa<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, aJ9, hY, aKb)
	a = m.M
	c = m.StepsLeft
aF:
	*(*int64)(unsafe.Add(a, uint32(P1))) = DD
	if uint64(DD) < 18446743571198377984 {
		goto co
	}
	aG = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(DD)&-1048576)))
	if aG == 0 {
		goto co
	}
	mq = 1
	d7 = int32(uint32(P0)>>21) + hX
	P3 = *(*int32)(unsafe.Add(a, uint32(aG)+188))
	um = PW | mq
	if P3 != um {
		goto cp
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aG)+192))
	if uint32(d7) < uint32(fZ) {
		goto yL
	}
	aKd = *(*int32)(unsafe.Add(a, uint32(aG)+196))
	P5 = aKd + fZ
	if uint32(P5) < uint32(d7) {
		goto cp
	}
	un = d7 + mq
	uo = P5
yM:
	if uint32(d7) < uint32(fZ) {
		goto yN
	}
	up = fZ
yO:
	*(*int32)(unsafe.Add(a, uint32(aG)+192)) = up
	if uint32(un) < uint32(uo) {
		goto yP
	}
	P6 = un
yQ:
	*(*int32)(unsafe.Add(a, uint32(aG)+196)) = P6 - up
co:
	if uint32(g) <= uint32(b+4) {
		n = d
		o = p
		goto c
	}
	aKj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	b = b + 6
	f = aKj
	goto a
js:
	aJi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aJj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aJk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aJl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d4 = *(*int32)(unsafe.Add(a, uint32(e+aJl<<3)))
	aJm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aJn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if aJn != 0 {
		goto yR
	}
yS:
	PL = aJm << 3
	bqe = *(*int64)(unsafe.Add(a, uint32(e+PL)))
	bqf = *(*int64)(unsafe.Add(a, uint32(PL+q)))
	aJs = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	t8 = l2 + aJs
	t9 = 2
	PM = *(*int32)(unsafe.Add(a, uint32(t8+aJj<<(uint(t9)%32))))
	PN = *(*int32)(unsafe.Add(a, uint32(t8+aJk<<(uint(t9)%32))))
	at = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aJt = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	aJu = *(*int32)(unsafe.Add(a, uint32(aJt-16)))
	aJv = *(*int32)(unsafe.Add(a, uint32(t8+aJi<<(uint(t9)%32))))
	m.StepsLeft = c - 1
	aJw = Fn6987(m, d4, at, aJu, aJv)
	a = m.M
	c = m.StepsLeft
	if aJw == 0 {
		goto yT
	}
	DB = bqe | bqf
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if d5 == 0 {
		goto a4
	}
	hW = d5 & -1048576
	aJA = *(*int32)(unsafe.Add(a, uint32(hW)))
	if aJA == 0 {
		goto yU
	}
	aJB = *(*int32)(unsafe.Add(a, uint32(d5-8)))
	PQ = aJB & -4
yV:
	aJC = *(*int32)(unsafe.Add(a, uint32(PQ)))
	aJD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJC)+8))))
	if aJD == 0 {
		goto a4
	}
	aJE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hW+int32(uint32(d5)>>6)&16380-192)))))
	if int32(uint32(aJE)>>(uint(int32(uint32(d5)>>3))%32))&1 != 0 {
		goto a4
	}
	PR = *(*int32)(unsafe.Add(a, uint32(hW)+32))
	aJF = int32(*(*uint8)(unsafe.Add(a, uint32(PR)+16)))
	if aJF == 1 {
		goto yW
	}
yX:
	aJJ = *(*int32)(unsafe.Add(a, uint32(PR)+4))
	aJK = int32(*(*uint8)(unsafe.Add(a, uint32(d5&-4096)+4)))
	aJL = *(*int32)(unsafe.Add(a, uint32(aJK<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, aJJ, d5, aJL)
	a = m.M
	c = m.StepsLeft
a4:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d4))), uint32(PM))
	aJM = *(*int32)(unsafe.Add(a, uint32(PM)+4))
	aJN = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	*(*int64)(unsafe.Add(a, uint32(aJN+PN&-8))) = DB
	if uint64(DB) < 18446743571198377984 {
		goto cq
	}
	aF = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(DB)&-1048576)))
	if aF == 0 {
		goto cq
	}
	d6 = int32(uint32(aJM)>>6)&31 + int32(uint32(PN)>>3)
	ue = 1
	PS = *(*int32)(unsafe.Add(a, uint32(aF)+188))
	uf = d4 | 0
	if PS != uf {
		goto cr
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aF)+192))
	if uint32(d6) < uint32(fY) {
		goto yY
	}
	aJP = *(*int32)(unsafe.Add(a, uint32(aF)+196))
	PU = aJP + fY
	if uint32(PU) < uint32(d6) {
		goto cr
	}
	ug = d6 + ue
	uh = PU
yZ:
	if uint32(d6) < uint32(fY) {
		goto y0
	}
	ui = fY
y1:
	*(*int32)(unsafe.Add(a, uint32(aF)+192)) = ui
	if uint32(ug) < uint32(uh) {
		goto y2
	}
	PV = ug
y3:
	*(*int32)(unsafe.Add(a, uint32(aF)+196)) = PV - ui
cq:
	if uint32(g) <= uint32(b+6) {
		n = d
		o = p
		goto c
	}
	aJV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	b = b + 8
	f = aJV
	goto a
jr:
	aIz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aIA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aIB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d1 = *(*int32)(unsafe.Add(a, uint32(e+aIB<<3)))
	aIC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aID = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aID != 0 {
		goto y4
	}
y5:
	Pt = aIC << 3
	bqc = *(*int64)(unsafe.Add(a, uint32(q+Pt)))
	bqd = *(*int64)(unsafe.Add(a, uint32(Pt+e)))
	DA = bqc | bqd
	aII = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	Pu = l2 + aII
	Pv = 2
	Pw = *(*int32)(unsafe.Add(a, uint32(Pu+aIz<<(uint(Pv)%32))))
	Px = *(*int32)(unsafe.Add(a, uint32(Pu+aIA<<(uint(Pv)%32))))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if d2 == 0 {
		goto a5
	}
	hV = d2 & -1048576
	aIJ = *(*int32)(unsafe.Add(a, uint32(hV)))
	if aIJ == 0 {
		goto y6
	}
	aIK = *(*int32)(unsafe.Add(a, uint32(d2-8)))
	Py = aIK & -4
y7:
	aIL = *(*int32)(unsafe.Add(a, uint32(Py)))
	aIM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aIL)+8))))
	if aIM == 0 {
		goto a5
	}
	aIN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hV+int32(uint32(d2)>>6)&16380-192)))))
	if int32(uint32(aIN)>>(uint(int32(uint32(d2)>>3))%32))&1 != 0 {
		goto a5
	}
	Pz = *(*int32)(unsafe.Add(a, uint32(hV)+32))
	aIO = int32(*(*uint8)(unsafe.Add(a, uint32(Pz)+16)))
	if aIO == 1 {
		goto y8
	}
y9:
	aIS = *(*int32)(unsafe.Add(a, uint32(Pz)+4))
	aIT = int32(*(*uint8)(unsafe.Add(a, uint32(d2&-4096)+4)))
	aIU = *(*int32)(unsafe.Add(a, uint32(aIT<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, aIS, d2, aIU)
	a = m.M
	c = m.StepsLeft
a5:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d1))), uint32(Pw))
	aIV = *(*int32)(unsafe.Add(a, uint32(Pw)+4))
	aIW = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	*(*int64)(unsafe.Add(a, uint32(aIW+Px&-8))) = DA
	if uint64(DA) < 18446743571198377984 {
		goto af
	}
	af = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(DA)&-1048576)))
	if af == 0 {
		goto af
	}
	d3 = int32(uint32(aIV)>>6)&31 + int32(uint32(Px)>>3)
	PA = *(*int32)(unsafe.Add(a, uint32(af)+188))
	if PA != d1 {
		goto cs
	}
	fX = *(*int32)(unsafe.Add(a, uint32(af)+192))
	if uint32(d3) < uint32(fX) {
		goto za
	}
	aIY = *(*int32)(unsafe.Add(a, uint32(af)+196))
	PC = aIY + fX
	if uint32(PC) < uint32(d3) {
		goto cs
	}
	tZ = d3 + 1
	t0 = PC
zb:
	if uint32(d3) < uint32(fX) {
		goto zc
	}
	t1 = fX
zd:
	*(*int32)(unsafe.Add(a, uint32(af)+192)) = t1
	if uint32(tZ) < uint32(t0) {
		goto ze
	}
	PD = tZ
zf:
	*(*int32)(unsafe.Add(a, uint32(af)+196)) = PD - t1
af:
	if uint32(g) <= uint32(b+5) {
		n = d
		o = p
		goto c
	}
	aJh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	b = b + 7
	f = aJh
	goto a
jq:
	aH0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aH1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aH2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	mn = *(*int32)(unsafe.Add(a, uint32(e+aH2<<3)))
	aH3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aH4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aH4 != 0 {
		goto zg
	}
zh:
	O9 = aH3 << 3
	bqa = *(*int64)(unsafe.Add(a, uint32(q+O9)))
	bqb = *(*int64)(unsafe.Add(a, uint32(O9+e)))
	Dz = bqa | bqb
	aH9 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	Pa = l2 + aH9
	Pb = 2
	aIa = *(*int32)(unsafe.Add(a, uint32(Pa+aH0<<(uint(Pb)%32))))
	aIb = *(*int32)(unsafe.Add(a, uint32(Pa+aH1<<(uint(Pb)%32))))
	d0 = *(*int32)(unsafe.Add(a, uint32(mn)))
	if d0 == 0 {
		goto a6
	}
	hU = d0 & -1048576
	aIc = *(*int32)(unsafe.Add(a, uint32(hU)))
	if aIc == 0 {
		goto zi
	}
	aId = *(*int32)(unsafe.Add(a, uint32(d0-8)))
	Pc = aId & -4
zj:
	aIe = *(*int32)(unsafe.Add(a, uint32(Pc)))
	aIf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aIe)+8))))
	if aIf == 0 {
		goto a6
	}
	aIg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hU+int32(uint32(d0)>>6)&16380-192)))))
	if int32(uint32(aIg)>>(uint(int32(uint32(d0)>>3))%32))&1 != 0 {
		goto a6
	}
	Pd = *(*int32)(unsafe.Add(a, uint32(hU)+32))
	aIh = int32(*(*uint8)(unsafe.Add(a, uint32(Pd)+16)))
	if aIh == 1 {
		goto zk
	}
zl:
	aIl = *(*int32)(unsafe.Add(a, uint32(Pd)+4))
	aIm = int32(*(*uint8)(unsafe.Add(a, uint32(d0&-4096)+4)))
	aIn = *(*int32)(unsafe.Add(a, uint32(aIm<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, aIl, d0, aIn)
	a = m.M
	c = m.StepsLeft
a6:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(mn))), uint32(aIa))
	Pe = mn + aIb
	*(*int64)(unsafe.Add(a, uint32(Pe))) = Dz
	if uint64(Dz) < 18446743571198377984 {
		goto ag
	}
	bG = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Dz)&-1048576)))
	if bG == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Pe
	Pf = d + 16
	aIo = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+273)))
	if aIo != 1 {
		goto ag
	}
	Pg = *(*int32)(unsafe.Add(a, uint32(Pf)))
	mo = *(*int32)(unsafe.Add(a, uint32(bG)+256))
	Ph = *(*int32)(unsafe.Add(a, uint32(mo)+12))
	if Ph != 0 {
		goto zm
	}
zn:
	Pl = *(*int32)(unsafe.Add(a, uint32(mo)+84))
	if Pl != 0 {
		goto zo
	}
zp:
	aIt = *(*int32)(unsafe.Add(a, uint32(bG)+28))
	if aIt != 0 {
		goto zq
	}
zr:
	*(*int32)(unsafe.Add(a, uint32(bG)+28)) = 0
	aIv = *(*int32)(unsafe.Add(a, uint32(Pf)))
	*(*int32)(unsafe.Add(a, uint32(bG)+28)) = aIv
	aIw = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aIx = *(*int32)(unsafe.Add(a, uint32(bG)+24))
	if uint32(aIw) < uint32(aIx) {
		goto ag
	}
	m.StepsLeft = c - 1
	Fn3388(m, bG, 19)
	a = m.M
	c = m.StepsLeft
ag:
	if uint32(g) <= uint32(b+5) {
		n = d
		o = p
		goto c
	}
	aIy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	b = b + 7
	f = aIy
	goto a
jp:
	aHm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	OS = 3
	OT = aHm << (uint(OS) % 32)
	bp8 = *(*int64)(unsafe.Add(a, uint32(q+OT)))
	bp9 = *(*int64)(unsafe.Add(a, uint32(OT+e)))
	Dy = bp8 | bp9
	aHn = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	hT = *(*int32)(unsafe.Add(a, uint32(e+aHn<<(uint(OS)%32))))
	aHo = *(*int32)(unsafe.Add(a, uint32(hT)))
	aHp = *(*int32)(unsafe.Add(a, uint32(aHo)+4))
	aHq = *(*int32)(unsafe.Add(a, uint32(hT)+8))
	aHr = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	aHs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	OU = *(*int32)(unsafe.Add(a, uint32(l2+aHr+aHs<<2)))
	OV = aHq + OU&-8
	aqi = *(*int64)(unsafe.Add(a, uint32(OV)))
	if uint64(aqi) < 18446743571198377984 {
		goto aG
	}
	fV = base.I32_wrap_i64(aqi)
	OW = fV & -1048576
	aHt = *(*int32)(unsafe.Add(a, uint32(OW)))
	if aHt != 0 {
		goto aG
	}
	aHu = *(*int32)(unsafe.Add(a, uint32(OW)+32))
	aHv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aHu)+8))))
	if aHv == 0 {
		goto aG
	}
	tJ = fV & -1048576
	aHw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(tJ|int32(uint32(fV)>>6)&16380-192)))))
	if int32(uint32(aHw)>>(uint(int32(uint32(fV)>>3))%32))&1 != 0 {
		goto aG
	}
	OX = *(*int32)(unsafe.Add(a, uint32(tJ)+32))
	aHx = int32(*(*uint8)(unsafe.Add(a, uint32(OX)+16)))
	if aHx == 1 {
		goto zs
	}
zt:
	aHC = *(*int32)(unsafe.Add(a, uint32(OX)+4))
	aHD = int32(*(*uint8)(unsafe.Add(a, uint32(fV&-4096)+4)))
	aHE = *(*int32)(unsafe.Add(a, uint32(aHD<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, aHC, fV, aHE)
	a = m.M
	c = m.StepsLeft
aG:
	*(*int64)(unsafe.Add(a, uint32(OV))) = Dy
	if uint64(Dy) < 18446743571198377984 {
		goto ah
	}
	ae = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Dy)&-1048576)))
	if ae == 0 {
		goto ah
	}
	dZ = int32(uint32(aHp)>>6)&31 + int32(uint32(OU)>>3)
	OY = *(*int32)(unsafe.Add(a, uint32(ae)+188))
	if OY != hT {
		goto ct
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ae)+192))
	if uint32(dZ) < uint32(fW) {
		goto zu
	}
	aHG = *(*int32)(unsafe.Add(a, uint32(ae)+196))
	O0 = aHG + fW
	if uint32(O0) < uint32(dZ) {
		goto ct
	}
	tK = dZ + 1
	tL = O0
zv:
	if uint32(dZ) < uint32(fW) {
		goto zw
	}
	tM = fW
zx:
	*(*int32)(unsafe.Add(a, uint32(ae)+192)) = tM
	if uint32(tK) < uint32(tL) {
		goto zy
	}
	O1 = tK
zz:
	*(*int32)(unsafe.Add(a, uint32(ae)+196)) = O1 - tM
ah:
	if uint32(g) <= uint32(b+3) {
		n = d
		o = p
		goto c
	}
	aHZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aHZ
	goto a
jo:
	aG0 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	aG1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aG2 = *(*int32)(unsafe.Add(a, uint32(l2+aG0+aG1<<2)))
	aG3 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	OP = 3
	aG4 = *(*int32)(unsafe.Add(a, uint32(e+aG3<<(uint(OP)%32))))
	aG5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	OQ = aG5 << (uint(OP) % 32)
	bp6 = *(*int64)(unsafe.Add(a, uint32(q+OQ)))
	bp7 = *(*int64)(unsafe.Add(a, uint32(OQ+e)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bp6 | bp7
	hQ = aG2 + aG4
	OR = 16
	aG6 = m.G0
	fU = aG6 - OR
	m.G0 = fU
	g5 = *(*int64)(unsafe.Add(a, uint32(hQ)))
	if uint64(g5) < 18446743571198377984 {
		goto aH
	}
	hR = base.I32_wrap_i64(g5)
	mm = hR & -1048576
	aG7 = *(*int32)(unsafe.Add(a, uint32(mm)))
	if aG7 != 0 {
		goto aH
	}
	tH = *(*int32)(unsafe.Add(a, uint32(mm)+32))
	aG8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(tH)+8))))
	if aG8 == 0 {
		goto aH
	}
	aG9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mm+int32(uint32(hR)>>6)&16380-192)))))
	if int32(uint32(aG9)>>(uint(int32(uint32(hR)>>3))%32))&1 != 0 {
		goto aH
	}
	aHa = int32(*(*uint8)(unsafe.Add(a, uint32(tH)+16)))
	if aHa == 1 {
		goto zA
	}
zB:
	aHf = *(*int32)(unsafe.Add(a, uint32(tH)+4))
	aHg = int32(*(*uint8)(unsafe.Add(a, uint32(hR&-4096)+4)))
	aHh = *(*int32)(unsafe.Add(a, uint32(aHg<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, aHf, hR, aHh)
	a = m.M
	c = m.StepsLeft
aH:
	Dx = *(*int64)(unsafe.Add(a, uint32(d+OR)))
	*(*int64)(unsafe.Add(a, uint32(hQ))) = Dx
	if uint64(Dx) < 18446743571198377984 {
		goto eH
	}
	tI = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Dx)&-1048576)))
	if tI == 0 {
		goto eH
	}
	if 18446743571198377984 <= uint64(g5) {
		goto zC
	}
zD:
	*(*int32)(unsafe.Add(a, uint32(fU)+8)) = hQ
	m.StepsLeft = c - 1
	Fn1422(m, tI, tI, fU+8, 19)
	a = m.M
	c = m.StepsLeft
ai:
	m.G0 = fU + 16
	if uint32(g) <= uint32(b+3) {
		n = d
		o = p
		goto c
	}
	aHl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aHl
	goto a
jl:
	aGg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	to = 3
	Og = aGg << (uint(to) % 32)
	bp1 = *(*int64)(unsafe.Add(a, uint32(q+Og)))
	bp2 = *(*int64)(unsafe.Add(a, uint32(Og+e)))
	aGh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Oh = aGh << (uint(to) % 32)
	bp3 = *(*int64)(unsafe.Add(a, uint32(q+Oh)))
	bp4 = *(*int64)(unsafe.Add(a, uint32(Oh+e)))
	aGi = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bp5 = *(*int64)(unsafe.Add(a, uint32(e+aGi<<(uint(to)%32))))
	aGj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	y = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Oi = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aGk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	tp = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	Oj = 8
	*(*int64)(unsafe.Add(a, uint32(tp-Oj))) = 4294967296
	Ok = 12
	md = tp - Ok
	*(*int32)(unsafe.Add(a, uint32(md))) = aGk + 48
	*(*int32)(unsafe.Add(a, uint32(Oi))) = md
	Ol = 16
	Om = tp - Ol
	*(*int32)(unsafe.Add(a, uint32(Om))) = Ok
	aGl = *(*int32)(unsafe.Add(a, uint32(y)+132))
	*(*int32)(unsafe.Add(a, uint32(aGl)+36)) = md
	On = *(*int32)(unsafe.Add(a, uint32(y)+112))
	aGm = *(*int32)(unsafe.Add(a, uint32(On)+60))
	*(*int32)(unsafe.Add(a, uint32(On)+60)) = Om
	Oo = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(Oo)+88)) = uint32(bp5)
	Op = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(Op)+8)) = bp3 | bp4
	Oq = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(Oq)+24)) = bp1 | bp2
	tq = Op + Oj
	tr = Oq + 24
	Or = 0
	aGn = m.G0
	aR = aGn - 32
	m.G0 = aR
	hO = Oo + 88
	cT = *(*int32)(unsafe.Add(a, uint32(hO)))
	Os = *(*int32)(unsafe.Add(a, uint32(cT)))
	aGo = int32(*(*uint8)(unsafe.Add(a, uint32(Os)+4)))
	if aGo&Ol == Or {
		cU = cT
		goto L
	}
	aGp = *(*int32)(unsafe.Add(a, uint32(Os)))
	me = *(*int32)(unsafe.Add(a, uint32(aGp)))
	if base.B2i32(25493792 <= uint32(me))&base.B2i32(uint32(me) < 25494656) != 0 {
		cU = cT
		goto L
	}
	ts = *(*int32)(unsafe.Add(a, uint32(me)+8))
	if ts != 0 {
		goto zE
	}
zF:
	mf = *(*int32)(unsafe.Add(a, uint32(me)+20))
	if mf != 0 {
		goto zG
	}
zH:
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 2
	bB = *(*int64)(unsafe.Add(a, uint32(tq)))
	aqf = bB & -4294967296
	if aqf != -489626271744 {
		goto zI
	}
	tt = base.I32_wrap_i64(bB)
	Ot = *(*int32)(unsafe.Add(a, uint32(tt)))
	if Ot&8 == 0 {
		goto zJ
	}
	dX = tt
	tv = Ot
zK:
	if tv&512 == 0 {
		mk = dX
		goto a7
	}
	if tv&2048 != 0 {
		goto a8
	}
	aGw = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	Ou = *(*int32)(unsafe.Add(a, uint32(dX)))
	if Ou&64 != 0 {
		goto zL
	}
	dY = aGw
zM:
	mg = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	if Ou&1024 != 0 {
		goto zN
	}
	aGz = int32(*(*uint16)(unsafe.Add(a, uint32(dY))))
	Oz = (aGz + 208) & 255
	if uint32(mg) < 2 {
		mh = Oz
		goto cu
	}
	OA = Oz
	tx = dY + 2
zO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aGA = int32(*(*uint16)(unsafe.Add(a, uint32(tx))))
	OB = OA*10 + (aGA+208)&255
	OC = tx + 2
	if uint32(OC) < uint32(dY+mg<<1) {
		OA = OB
		tx = OC
		goto zO
	}
	mh = OB
cu:
	if mh < 0 {
		mk = dX
		goto a7
	}
a8:
	aGS = *(*int32)(unsafe.Add(a, uint32(hO)))
	cU = aGS
L:
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = y + 52
	aGT = *(*int32)(unsafe.Add(a, uint32(y)+52))
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = aR + 8
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = aGT
	*(*int64)(unsafe.Add(a, uint32(aR)+16)) = base.I64_extend_i32_u(cU) | -498216206336
	m.StepsLeft = c - 1
	aGU = Fn5191(m, y, hO, tq, tr, aR+16, base.B2i32(aGj != Or))
	a = m.M
	c = m.StepsLeft
	aGV = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	aGW = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(aGV))) = aGW
	ml = aGU
eI:
	m.G0 = aR + 32
	if ml == 0 {
		goto zP
	}
	qP = G
zQ:
	aqh = -523986010112
	*(*int64)(unsafe.Add(a, uint32(tr))) = aqh
	*(*int64)(unsafe.Add(a, uint32(tq))) = aqh
	ON = 0
	*(*int32)(unsafe.Add(a, uint32(hO))) = ON
	aGX = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(Oi))) = aGX
	aGY = *(*int32)(unsafe.Add(a, uint32(y)+112))
	*(*int32)(unsafe.Add(a, uint32(aGY)+60)) = aGm
	if ml == ON {
		goto zR
	}
	OO = b + 4
	if uint32(g) <= uint32(OO) {
		b = OO
		f = 465
		G = qP
		goto a
	}
	aGZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	b = b + 6
	f = aGZ
	G = qP
	goto a
jj:
	aEz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	fQ = *(*int32)(unsafe.Add(a, uint32(e+aEz<<3)))
	aEA = *(*int32)(unsafe.Add(a, uint32(fQ)))
	aEB = int32(*(*uint8)(unsafe.Add(a, uint32(aEA)+4)))
	if aEB&16 == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aEC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	MK = aEC << 3
	bpV = *(*int64)(unsafe.Add(a, uint32(q+MK)))
	bpW = *(*int64)(unsafe.Add(a, uint32(MK+e)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bpV | bpW
	v = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fR = 0
	aED = m.G0
	ML = 16
	b9 = aED - ML
	m.G0 = b9
	hH = d + ML
	bA = *(*int64)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = 2
	aqc = bA & -4294967296
	if aqc != -489626271744 {
		goto zS
	}
	sK = base.I32_wrap_i64(bA)
	MM = *(*int32)(unsafe.Add(a, uint32(sK)))
	if MM&8 == 0 {
		goto zT
	}
	hI = MM
	fS = sK
zU:
	if hI&512 == 0 {
		z = fS
		goto a9
	}
	if hI&2048 != 0 {
		ba = fR
		goto f
	}
	aEF = *(*int32)(unsafe.Add(a, uint32(fS)+8))
	if hI&64 != 0 {
		goto zV
	}
	dU = aEF
zW:
	lX = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	if hI&1024 == 0 {
		goto zX
	}
	if uint32(lX) < 2 {
		ba = fR
		goto f
	}
	aEG = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	MN = (aEG - 48) & 255
	sM = dU + 1
zY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aEH = int32(*(*uint8)(unsafe.Add(a, uint32(sM))))
	MO = MN*10 + (aEH-48)&255
	MP = sM + 1
	if uint32(MP) < uint32(dU+lX) {
		MN = MO
		sM = MP
		goto zY
	}
	MV = MO
zZ:
	if MV < 0 {
		z = fS
		goto a9
	}
	ba = fR
f:
	m.G0 = b9 + 16
	if ba == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Od = b + 2
	if uint32(Od) < uint32(g) {
		goto z0
	}
	Oe = Od
	Of = 465
z1:
	bp0 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	b = Oe
	f = Of
	p = bp0
	goto a
ji:
	aDd = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	fN = *(*int32)(unsafe.Add(a, uint32(e+aDd<<3)))
	aDe = *(*int32)(unsafe.Add(a, uint32(fN)))
	aDf = int32(*(*uint8)(unsafe.Add(a, uint32(aDe)+4)))
	if aDf&16 == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aDg = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	aDh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	B = *(*int32)(unsafe.Add(a, uint32(l2+aDg+aDh<<2)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Lp = 0
	aDi = m.G0
	Lq = 16
	fO = aDi - Lq
	m.G0 = fO
	lO = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	dR = *(*int32)(unsafe.Add(a, uint32(fN)))
	if B&7 == Lp {
		goto z2
	}
	Lt = B ^ 4 + 8
z3:
	aDk = *(*int32)(unsafe.Add(a, uint32(Lt)))
	aP = lO + 7536 + (aDk+int32(uint32(dR)>>3)^int32(uint32(dR)>>13))&1023<<4
	aDl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if dR != aDl {
		goto ba
	}
	aDm = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if aDm != B {
		goto ba
	}
	aDn = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+12)))
	aDo = int32(*(*uint16)(unsafe.Add(a, uint32(lO)+uint32(_consts[19]))))
	if aDn != aDo {
		goto ba
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+14)))
	if dS == 255 {
		goto ba
	}
	Lu = 0
	if Lu <= base.I32_extend8_s(dS) {
		goto z4
	}
	if dS == 254 {
		g4 = -523986010112
		goto aj
	}
	dT = Lu
ak:
	m.G0 = fO + 16
	if dT == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	MH = b + 2
	if uint32(MH) < uint32(g) {
		goto z5
	}
	MI = MH
	MJ = 465
z6:
	bpU = *(*int64)(unsafe.Add(a, uint32(d)+16))
	b = MI
	f = MJ
	p = bpU
	goto a
jh:
	Lg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(Lg) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Lh = b + 2
	aDb = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Li = aDb << 3
	bpN = *(*int64)(unsafe.Add(a, uint32(q+Li)))
	bpO = *(*int64)(unsafe.Add(a, uint32(Li+e)))
	Dw = bpN | bpO
	if uint64(Dw) < 18446743528248705024 {
		goto z7
	}
	kI = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(Dw)))
z8:
	hC = base.I32_wrap_i64(int64(uint64(kI)>>52)) & 2047
	if base.B2i32(uint32(hC) < 1023)|base.B2i32(1106 < uint32(hC)) == 0 {
		goto z9
	}
	aqa = 0
Aa:
	Lo = Lg << 3
	*(*int64)(unsafe.Add(a, uint32(q+Lo))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(Lo+e))) = aqa
	if uint32(g) <= uint32(Lh) {
		b = Lh
		f = 465
		goto a
	}
	aDc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aDc
	goto a
jg:
	Ld = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 15 < uint32(Ld) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aC6 = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	aC7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	hB = 3
	aC8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aC9 = *(*int32)(unsafe.Add(a, uint32(e+aC8<<(uint(hB)%32))))
	bpM = *(*int64)(unsafe.Add(a, uint32(aC6+aC7<<(uint(hB)%32)+aC9<<(uint(hB)%32))))
	Le = Ld << (uint(hB) % 32)
	*(*int64)(unsafe.Add(a, uint32(q+Le))) = 0
	*(*int64)(unsafe.Add(a, uint32(Le+e))) = bpM
	Lf = b + hB
	if uint32(g) <= uint32(Lf) {
		b = Lf
		f = 465
		goto a
	}
	aDa = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aDa
	goto a
jf:
	K8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(K8) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aC4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	K9 = 3
	La = aC4 << (uint(K9) % 32)
	bpK = *(*int64)(unsafe.Add(a, uint32(q+La)))
	bpL = *(*int64)(unsafe.Add(a, uint32(La+e)))
	Lb = K8 << (uint(K9) % 32)
	*(*int64)(unsafe.Add(a, uint32(q+Lb))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(Lb+e))) = int64(uint64(bpK|bpL) >> 32)
	Lc = b + 2
	if uint32(g) <= uint32(Lc) {
		b = Lc
		f = 465
		goto a
	}
	aC5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aC5
	goto a
je:
	K3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(K3) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aC0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aC1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aC2 = *(*int32)(unsafe.Add(a, uint32(e+aC1<<3)))
	ap8 = int64(*(*uint32)(unsafe.Add(a, uint32(aC2+16))))
	if ap8 == 0 {
		goto Ab
	}
	K4 = 0
Ac:
	if K4 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	K5 = 3
	K6 = K3 << (uint(K5) % 32)
	*(*int64)(unsafe.Add(a, uint32(q+K6))) = -498216206336
	*(*int64)(unsafe.Add(a, uint32(K6+e))) = ap8
	K7 = b + K5
	if uint32(g) <= uint32(K7) {
		b = K7
		f = 465
		goto a
	}
	aC3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aC3
	goto a
jd:
	KZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(KZ) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aCX = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	K0 = 3
	aCY = *(*int32)(unsafe.Add(a, uint32(e+aCX<<(uint(K0)%32))))
	bpJ = int64(*(*uint32)(unsafe.Add(a, uint32(aCY+16))))
	K1 = KZ << (uint(K0) % 32)
	*(*int64)(unsafe.Add(a, uint32(q+K1))) = -498216206336
	*(*int64)(unsafe.Add(a, uint32(K1+e))) = bpJ
	K2 = b + 2
	if uint32(g) <= uint32(K2) {
		b = K2
		f = 465
		goto a
	}
	aCZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aCZ
	goto a
jc:
	KU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 15 < uint32(KU) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aCU = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	aCV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bpI = int64(*(*int32)(unsafe.Add(a, uint32(l2+aCU+aCV<<2))))
	KV = KU << 3
	*(*int64)(unsafe.Add(a, uint32(q+KV))) = -498216206336
	*(*int64)(unsafe.Add(a, uint32(KV+e))) = bpI
	KW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	if KW == 20 {
		goto Ad
	}
	lN = b + 3
	aCW = base.B2i32(uint32(lN) < uint32(g))
	if uint32(lN) < uint32(g) {
		goto Ae
	}
	KX = lN
Af:
	if uint32(lN) < uint32(g) {
		goto Ag
	}
	KY = 465
Ah:
	b = KX
	f = KY
	goto a
jb:
	KP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 15 < uint32(KP) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aCR = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	aCS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bpH = int64(*(*int32)(unsafe.Add(a, uint32(l2+aCR+aCS<<2))))
	KQ = KP << 3
	*(*int64)(unsafe.Add(a, uint32(q+KQ))) = -498216206336
	*(*int64)(unsafe.Add(a, uint32(KQ+e))) = bpH
	KR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if KR == 20 {
		goto Ai
	}
	lM = b + 2
	aCT = base.B2i32(uint32(lM) < uint32(g))
	if uint32(lM) < uint32(g) {
		goto Aj
	}
	KS = lM
Ak:
	if uint32(lM) < uint32(g) {
		goto Al
	}
	KT = 465
Am:
	b = KS
	f = KT
	goto a
ja:
	aCM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aCN = *(*int32)(unsafe.Add(a, uint32(e+aCM<<3)))
	aCO = *(*int32)(unsafe.Add(a, uint32(aCN+16)))
	aCP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aCO&aCP != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	KO = b + 2
	if uint32(g) <= uint32(KO) {
		b = KO
		f = 465
		goto a
	}
	aCQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aCQ
	goto a
i9:
	aCD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	KM = *(*int32)(unsafe.Add(a, uint32(e+aCD<<3)))
	aCE = *(*int32)(unsafe.Add(a, uint32(KM)))
	aCF = *(*int32)(unsafe.Add(a, uint32(aCE)))
	aCG = *(*int32)(unsafe.Add(a, uint32(aCF)))
	if aCG != 25358736 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aCH = *(*int32)(unsafe.Add(a, uint32(KM)+12))
	sf = aCH - 16
	aCI = *(*int32)(unsafe.Add(a, uint32(sf)+4))
	aCJ = *(*int32)(unsafe.Add(a, uint32(sf)+12))
	if aCI != aCJ {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aCK = int32(*(*uint8)(unsafe.Add(a, uint32(sf))))
	if aCK&128 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	KN = b + 1
	if uint32(g) <= uint32(KN) {
		b = KN
		f = 465
		goto a
	}
	aCL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aCL
	goto a
i8:
	aCA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aCB = *(*int32)(unsafe.Add(a, uint32(e+aCA<<3)))
	bpG = *(*int64)(unsafe.Add(a, uint32(aCB+16)))
	if bpG&7 == 3 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	KL = b + 1
	if uint32(g) <= uint32(KL) {
		b = KL
		f = 465
		goto a
	}
	aCC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aCC
	goto a
i7:
	aCw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aCx = *(*int32)(unsafe.Add(a, uint32(e+aCw<<3)))
	aCy = int32(*(*uint8)(unsafe.Add(a, uint32(aCx+17))))
	if aCy&1 == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	KK = b + 1
	if uint32(g) <= uint32(KK) {
		b = KK
		f = 465
		goto a
	}
	aCz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aCz
	goto a
i6:
	aCt = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aCu = *(*int32)(unsafe.Add(a, uint32(e+aCt<<3)))
	bpF = *(*int64)(unsafe.Add(a, uint32(aCu+16)))
	if bpF&304 != 288 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	KJ = b + 1
	if uint32(g) <= uint32(KJ) {
		b = KJ
		f = 465
		goto a
	}
	aCv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aCv
	goto a
i5:
	aCp = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aCq = *(*int32)(unsafe.Add(a, uint32(e+aCp<<3)))
	aCr = int32(*(*uint8)(unsafe.Add(a, uint32(aCq+16))))
	if aCr&224 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	KI = b + 1
	if uint32(g) <= uint32(KI) {
		b = KI
		f = 465
		goto a
	}
	aCs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aCs
	goto a
i4:
	aCm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aCn = *(*int32)(unsafe.Add(a, uint32(e+aCm<<3)))
	ap7 = *(*int64)(unsafe.Add(a, uint32(aCn+16)))
	if base.B2i32(ap7&224 == 0)|base.B2i32(24641535 < uint32(base.I32_wrap_i64(ap7))) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	KH = b + 1
	if uint32(g) <= uint32(KH) {
		b = KH
		f = 465
		goto a
	}
	aCo = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aCo
	goto a
l1:
	KG = b + 1
	if uint32(g) <= uint32(KG) {
		b = KG
		f = 465
		goto a
	}
	aCl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aCl
	goto a
i3:
	KD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 15 < uint32(KD) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aCe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	lL = 3
	aCf = *(*int32)(unsafe.Add(a, uint32(e+aCe<<(uint(lL)%32))))
	aCg = *(*int32)(unsafe.Add(a, uint32(aCf)+8))
	aCh = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	aCi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aCj = *(*int32)(unsafe.Add(a, uint32(l2+aCh+aCi<<2)))
	bpE = *(*int64)(unsafe.Add(a, uint32(aCg+aCj<<(uint(lL)%32))))
	KE = KD << (uint(lL) % 32)
	*(*int64)(unsafe.Add(a, uint32(q+KE))) = 0
	*(*int64)(unsafe.Add(a, uint32(KE+e))) = bpE
	KF = b + lL
	if uint32(g) <= uint32(KF) {
		b = KF
		f = 465
		goto a
	}
	aCk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aCk
	goto a
i2:
	KA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 15 < uint32(KA) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aB8 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	aB9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aCa = *(*int32)(unsafe.Add(a, uint32(l2+aB8+aB9<<2)))
	aCb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	se = 3
	aCc = *(*int32)(unsafe.Add(a, uint32(e+aCb<<(uint(se)%32))))
	bpD = *(*int64)(unsafe.Add(a, uint32(aCa+aCc)))
	KB = KA << (uint(se) % 32)
	*(*int64)(unsafe.Add(a, uint32(q+KB))) = 0
	*(*int64)(unsafe.Add(a, uint32(KB+e))) = bpD
	KC = b + se
	if uint32(g) <= uint32(KC) {
		b = KC
		f = 465
		goto a
	}
	aCd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aCd
	goto a
i0:
	aB0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aB1 = *(*int32)(unsafe.Add(a, uint32(e+aB0<<3)))
	aB2 = *(*int32)(unsafe.Add(a, uint32(aB1)+8))
	aB3 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	Kx = l2 + aB3
	aB4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Ky = 2
	aB5 = *(*int32)(unsafe.Add(a, uint32(Kx+aB4<<(uint(Ky)%32))))
	bpB = *(*int64)(unsafe.Add(a, uint32(aB2+aB5&-8)))
	aB6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bpC = *(*int64)(unsafe.Add(a, uint32(Kx+aB6<<(uint(Ky)%32))))
	if bpB != bpC {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Kz = b + 3
	if uint32(g) <= uint32(Kz) {
		b = Kz
		f = 465
		goto a
	}
	aB7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aB7
	goto a
iZ:
	aBT = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	Ku = l2 + aBT
	aBU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Kv = 2
	aBV = *(*int32)(unsafe.Add(a, uint32(Ku+aBU<<(uint(Kv)%32))))
	aBW = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aBX = *(*int32)(unsafe.Add(a, uint32(e+aBW<<3)))
	bpz = *(*int64)(unsafe.Add(a, uint32(aBV+aBX)))
	aBY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bpA = *(*int64)(unsafe.Add(a, uint32(Ku+aBY<<(uint(Kv)%32))))
	if bpz != bpA {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Kw = b + 3
	if uint32(g) <= uint32(Kw) {
		b = Kw
		f = 465
		goto a
	}
	aBZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aBZ
	goto a
iY:
	aBM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Ks = 3
	aBN = *(*int32)(unsafe.Add(a, uint32(e+aBM<<(uint(Ks)%32))))
	aBO = *(*int32)(unsafe.Add(a, uint32(aBN)+8))
	aBP = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	aBQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aBR = *(*int32)(unsafe.Add(a, uint32(l2+aBP+aBQ<<2)))
	bpy = int64(*(*uint32)(unsafe.Add(a, uint32(aBO+aBR<<(uint(Ks)%32))+4)))
	if bpy<<32 == -498216206336 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Kt = b + 2
	if uint32(g) <= uint32(Kt) {
		b = Kt
		f = 465
		goto a
	}
	aBS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aBS
	goto a
iX:
	aBE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	sd = 3
	aBF = *(*int32)(unsafe.Add(a, uint32(e+aBE<<(uint(sd)%32))))
	aBG = *(*int32)(unsafe.Add(a, uint32(aBF)+8))
	aBH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	aBI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aBJ = *(*int32)(unsafe.Add(a, uint32(l2+aBH+aBI<<2)))
	bpw = *(*int64)(unsafe.Add(a, uint32(aBG+aBJ<<(uint(sd)%32))))
	aBK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bpx = int64(*(*uint32)(unsafe.Add(a, uint32(e+aBK<<(uint(sd)%32)))))
	if bpw != bpx|-498216206336 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Kr = b + 3
	if uint32(g) <= uint32(Kr) {
		b = Kr
		f = 465
		goto a
	}
	aBL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aBL
	goto a
iU:
	aBB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aBC = int32(*(*uint8)(unsafe.Add(a, uint32(e+aBB<<3)+3)))
	if aBC&128 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Kq = b + 1
	if uint32(g) <= uint32(Kq) {
		b = Kq
		f = 465
		goto a
	}
	aBD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aBD
	goto a
iT:
	al = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aAA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	rM = *(*int32)(unsafe.Add(a, uint32(e+aAA<<3)))
	aAB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	Jx = l2 + aAB
	aAC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Jy = 2
	H = *(*int32)(unsafe.Add(a, uint32(Jx+aAC<<(uint(Jy)%32))))
	aAD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	rN = *(*int32)(unsafe.Add(a, uint32(Jx+aAD<<(uint(Jy)%32))))
	b2 = 0
	aAE = m.G0
	Jz = 16
	fM = aAE - Jz
	m.G0 = fM
	rO = *(*int32)(unsafe.Add(a, uint32(rM)))
	JA = *(*int32)(unsafe.Add(a, uint32(rO)+4))
	if JA&Jz == b2 {
		bQ = b2
		goto m
	}
	aAF = *(*int32)(unsafe.Add(a, uint32(rO)))
	aAG = *(*int32)(unsafe.Add(a, uint32(aAF)))
	aAH = int32(*(*uint8)(unsafe.Add(a, uint32(aAG)+6)))
	if aAH&2 != 0 {
		goto An
	}
Ao:
	JB = JA
	JC = rO
	dQ = rM
Ap:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b3 = JB & 15
	if b3 == 0 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(JC)+16))
	aAK = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aAK&64 != 0 {
		goto Aq
	}
Ar:
	Kb = 0
	aA2 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aA2 == H {
		b4 = S
		b5 = Kb
		goto s
	}
	if b3 == 1 {
		goto N
	}
	aA3 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if aA3 == H {
		Ki = S
		goto eJ
	}
	if uint32(b3) < 3 {
		goto N
	}
	aA4 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if aA4 == H {
		Kh = S
		goto eK
	}
	if b3 == 3 {
		goto N
	}
	aA5 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if aA5 == H {
		Kg = S
		goto eL
	}
	if uint32(b3) < 5 {
		goto N
	}
	aA6 = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aA6 == H {
		Kf = S
		goto eM
	}
	if b3 == 5 {
		goto N
	}
	aA7 = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if aA7 == H {
		Ke = S
		goto eN
	}
	if uint32(b3) < 7 {
		goto N
	}
	aA8 = *(*int32)(unsafe.Add(a, uint32(S)+28))
	if aA8 == H {
		Kd = S
		goto eO
	}
	if b3 == 7 {
		goto N
	}
	aA9 = *(*int32)(unsafe.Add(a, uint32(S)+32))
	if aA9 == H {
		Kc = S
		goto As
	}
N:
	r6 = S
At:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aBa = int32(*(*uint8)(unsafe.Add(a, uint32(r6))))
	if aBa&16 == 0 {
		goto M
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r6)+36))
	aBb = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if aBb == H {
		b4 = aq
		b5 = Kb
		goto s
	}
	aBc = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if aBc == H {
		Ki = aq
		goto eJ
	}
	aBd = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if aBd == H {
		Kh = aq
		goto eK
	}
	aBe = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if aBe == H {
		Kg = aq
		goto eL
	}
	aBf = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if aBf == H {
		Kf = aq
		goto eM
	}
	aBg = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	if aBg == H {
		Ke = aq
		goto eN
	}
	aBh = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	if aBh == H {
		Kd = aq
		goto eO
	}
	aBi = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	if aBi != H {
		r6 = aq
		goto At
	}
	Kc = aq
As:
	b4 = Kc
	b5 = 7
s:
	lI = b4
	r7 = b5
Au:
	aBj = int32(*(*uint8)(unsafe.Add(a, uint32(lI))))
	if aBj&8 != 0 {
		goto Av
	}
	aBl = *(*int32)(unsafe.Add(a, uint32(lI+r7<<2)+44))
	r8 = aBl
Aw:
	if r8&8 == 0 {
		bQ = b2
		goto m
	}
	r9 = int32(uint32(r8) >> 8)
	aBm = *(*int32)(unsafe.Add(a, uint32(dQ)))
	aBn = *(*int32)(unsafe.Add(a, uint32(aBm)+4))
	Kj = int32(uint32(aBn)>>6) & 31
	if uint32(r9) < uint32(Kj) {
		goto Ax
	}
	aBo = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	Kk = aBo + (r9-Kj)<<3
Ay:
	sa = *(*int32)(unsafe.Add(a, uint32(Kk)))
	if sa == rN {
		goto Az
	}
	aBp = *(*int32)(unsafe.Add(a, uint32(sa)))
	aBq = *(*int32)(unsafe.Add(a, uint32(rN)))
	if aBp != aBq {
		bQ = b2
		goto m
	}
	aBr = *(*int32)(unsafe.Add(a, uint32(sa)+4))
	aBs = *(*int32)(unsafe.Add(a, uint32(rN)+4))
	bQ = base.B2i32(aBr == aBs)
m:
	m.G0 = fM + 16
	if bQ == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Kp = b + 3
	if uint32(g) <= uint32(Kp) {
		b = Kp
		f = 465
		goto a
	}
	aBA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aBA
	goto a
iS:
	Jt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(Jt) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aAy = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Ju = 3
	bpu = int64(*(*uint32)(unsafe.Add(a, uint32(e+aAy<<(uint(Ju)%32)))))
	Jv = Jt << (uint(Ju) % 32)
	*(*int64)(unsafe.Add(a, uint32(q+Jv))) = 0
	*(*int64)(unsafe.Add(a, uint32(Jv+e))) = bpu | -541165879296
	Jw = b + 2
	if uint32(g) <= uint32(Jw) {
		b = Jw
		f = 465
		goto a
	}
	aAz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aAz
	goto a
iQ:
	Jj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(Jj) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aAr = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	lF = *(*int32)(unsafe.Add(a, uint32(e+aAr<<3)))
	Jk = *(*int32)(unsafe.Add(a, uint32(lF)))
	if Jk&2048 != 0 {
		goto AA
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Jl = 16
	Jm = *(*int32)(unsafe.Add(a, uint32(lF)))
	if Jm&Jl == 0 {
		goto AB
	}
	lG = lF
	hx = Jm
AC:
	if hx&2048 != 0 {
		Gh = base.F64_convert_i32_u(int32(uint32(hx) >> 16))
		goto eP
	}
	aAt = *(*int32)(unsafe.Add(a, uint32(lG)+8))
	if hx&64 != 0 {
		goto AD
	}
	rH = aAt
AE:
	Jn = *(*int32)(unsafe.Add(a, uint32(lG)+4))
	if hx&1024 != 0 {
		goto AF
	}
	m.StepsLeft = c - 1
	buJ = Fn1803(m, rH, Jn)
	a = m.M
	c = m.StepsLeft
	Gh = buJ
eP:
	*(*float64)(unsafe.Add(a, uint32(d+Jl))) = Gh
	Jq = 1
AG:
	if Jq == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Gi = *(*float64)(unsafe.Add(a, uint32(d)+16))
	if base.F64_ne(Gi, Gi) != 0 {
		goto AH
	}
	auK = Gi
AI:
	ap5 = base.I64_reinterpret_f64(auK)
AJ:
	Jr = Jj << 3
	*(*int64)(unsafe.Add(a, uint32(q+Jr))) = 0
	*(*int64)(unsafe.Add(a, uint32(Jr+e))) = ap5
	Js = b + 2
	if uint32(g) <= uint32(Js) {
		b = Js
		f = 465
		goto a
	}
	aAx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aAx
	goto a
iP:
	I7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(I7) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aAk = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	lD = *(*int32)(unsafe.Add(a, uint32(e+aAk<<3)))
	I8 = *(*int32)(unsafe.Add(a, uint32(lD)))
	if I8&2048 != 0 {
		goto AK
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	I9 = 16
	Ja = *(*int32)(unsafe.Add(a, uint32(lD)))
	if Ja&I9 == 0 {
		goto AL
	}
	lE = lD
	hw = Ja
AM:
	if hw&2048 != 0 {
		Gg = base.F64_convert_i32_u(int32(uint32(hw) >> 16))
		goto eQ
	}
	aAm = *(*int32)(unsafe.Add(a, uint32(lE)+8))
	if hw&64 != 0 {
		goto AN
	}
	rB = aAm
AO:
	Jb = *(*int32)(unsafe.Add(a, uint32(lE)+4))
	if hw&1024 != 0 {
		goto AP
	}
	m.StepsLeft = c - 1
	buH = Fn1803(m, rB, Jb)
	a = m.M
	c = m.StepsLeft
	Gg = buH
eQ:
	*(*float64)(unsafe.Add(a, uint32(d+I9))) = Gg
	Je = 1
AQ:
	if Je == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	hd = *(*float64)(unsafe.Add(a, uint32(d)+16))
	ap2 = base.I64_reinterpret_f64(hd)
	ap3 = ap2 & 9223372036854775807
	ap4 = 9218868437227405312
	Jf = 0
	if base.B2i32(ap2 == int64(-9223372036854775807-1))|base.B2i32(ap3 == ap4)|base.B2i32(uint64(ap4) < uint64(ap3))|base.B2i32(base.F64_ge(hd, float64(-2.147483648e+09)) == Jf)|(base.B2i32(base.F64_le(hd, float64(2.147483647e+09)) == Jf)|base.F64_ne(hd, base.F64_trunc(hd))) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Jg = base.I32_trunc_sat_f64_s(hd)
AR:
	Jh = I7 << 3
	*(*int64)(unsafe.Add(a, uint32(q+Jh))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(Jh+e))) = base.I64_extend_i32_s(Jg)
	Ji = b + 2
	if uint32(g) <= uint32(Ji) {
		b = Ji
		f = 465
		goto a
	}
	aAq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aAq
	goto a
iO:
	IO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(IO) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	az7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cQ = *(*int32)(unsafe.Add(a, uint32(e+az7<<3)))
	IP = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if IP&2048 != 0 {
		goto AS
	}
	az8 = m.G0
	IQ = 16
	dM = az8 - IQ
	m.G0 = dM
	dN = -1
	bE = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if bE&IQ == 0 {
		bF = dN
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = -1
	if bE&8 != 0 {
		goto AT
	}
	if bE&2048 != 0 {
		goto AU
	}
	rz = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if uint32(rz-11) < 4294967286 {
		bF = dN
		goto n
	}
	aAe = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if bE&64 != 0 {
		goto AV
	}
	hv = aAe
AW:
	if bE&1024 != 0 {
		goto AX
	}
	aAh = int32(*(*uint16)(unsafe.Add(a, uint32(hv))))
	if 10 <= uint32((aAh-48)&65535) {
		bF = dN
		goto n
	}
	m.StepsLeft = c - 1
	aAi = Fn5966(m, hv, rz, dM+12)
	a = m.M
	c = m.StepsLeft
	if aAi == 0 {
		bF = dN
		goto n
	}
	I1 = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	if I1 < 0 {
		goto AY
	}
	I2 = I1
AZ:
	bF = I2
n:
	m.G0 = dM + 16
	if bF < 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	I4 = bF
A0:
	I5 = IO << 3
	*(*int64)(unsafe.Add(a, uint32(q+I5))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(I5+e))) = base.I64_extend_i32_u(I4)
	I6 = b + 2
	if uint32(g) <= uint32(I6) {
		b = I6
		f = 465
		goto a
	}
	aAj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = aAj
	goto a
iN:
	az2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	az3 = *(*int32)(unsafe.Add(a, uint32(e+az2<<3)))
	az4 = *(*int32)(unsafe.Add(a, uint32(az3)+12))
	az5 = *(*int32)(unsafe.Add(a, uint32(az4-12)))
	if az5 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	IN = b + 1
	if uint32(g) <= uint32(IN) {
		b = IN
		f = 465
		goto a
	}
	az6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = az6
	goto a
iM:
	azY = *(*int32)(unsafe.Add(a, uint32(b)+1))
	azZ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	az0 = *(*int32)(unsafe.Add(a, uint32(e+azZ<<3)))
	if azY != az0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	IM = b + 5
	if uint32(g) <= uint32(IM) {
		b = IM
		f = 465
		goto a
	}
	az1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	b = b + 7
	f = az1
	goto a
iL:
	azU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bps = *(*int64)(unsafe.Add(a, uint32(e+azU<<3)))
	azV = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	azW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bpt = int64(*(*uint32)(unsafe.Add(a, uint32(l2+azV+azW<<2))))
	if bps != bpt {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	IL = b + 2
	if uint32(g) <= uint32(IL) {
		b = IL
		f = 465
		goto a
	}
	azX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = azX
	goto a
iK:
	azN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	IH = *(*int32)(unsafe.Add(a, uint32(e+azN<<3)))
	azO = int32(*(*uint8)(unsafe.Add(a, uint32(IH+16))))
	if azO&32 == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	azP = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	azQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	azR = *(*int32)(unsafe.Add(a, uint32(l2+azP+azQ<<2)))
	azS = *(*int32)(unsafe.Add(a, uint32(IH+32)))
	if azR != azS {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	II = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	if II == 247 {
		SM = 5
		goto eD
	}
	lB = b + 3
	azT = base.B2i32(uint32(lB) < uint32(g))
	if uint32(lB) < uint32(g) {
		goto A1
	}
	IJ = lB
A2:
	if uint32(lB) < uint32(g) {
		goto A3
	}
	IK = 465
A4:
	b = IJ
	f = IK
	goto a
A5:
	lA = dL + 3
	azM = base.B2i32(uint32(lA) < uint32(g))
	if uint32(lA) < uint32(g) {
		goto A6
	}
	IF = lA
A7:
	if uint32(lA) < uint32(g) {
		goto A8
	}
	IG = 465
A9:
	b = IF
	f = IG
	goto a
dw:
	IB = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	if 15 < uint32(IB) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	azJ = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	azK = int32(*(*uint8)(unsafe.Add(a, uint32(fL)+1)))
	IC = 3
	bpr = *(*int64)(unsafe.Add(a, uint32(azJ+azK<<(uint(IC)%32))))
	ID = IB << (uint(IC) % 32)
	*(*int64)(unsafe.Add(a, uint32(q+ID))) = 0
	*(*int64)(unsafe.Add(a, uint32(ID+e))) = bpr
	IE = fL + 2
	if uint32(g) <= uint32(IE) {
		b = IE
		f = 465
		goto a
	}
	azL = int32(*(*uint16)(unsafe.Add(a, uint32(fL)+2)))
	b = fL + 4
	f = azL
	goto a
dt:
	azG = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	bpp = *(*int64)(unsafe.Add(a, uint32(e+azG<<3)))
	azH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	azI = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+1)))
	bpq = int64(*(*uint32)(unsafe.Add(a, uint32(l2+azH+azI<<2))))
	if bpp != bpq {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	IA = int32(*(*uint16)(unsafe.Add(a, uint32(dL)+3)))
	if IA != 107 {
		goto A5
	}
	fL = dL + 5
	goto dw
Ba:
	dL = b + 3
	goto dt
iJ:
	azB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Iy = 3
	azC = *(*int32)(unsafe.Add(a, uint32(e+azB<<(uint(Iy)%32))))
	azD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	azE = *(*int32)(unsafe.Add(a, uint32(e+azD<<(uint(Iy)%32))))
	if azC != azE {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Iz = b + 2
	if uint32(g) <= uint32(Iz) {
		b = Iz
		f = 465
		goto a
	}
	azF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = azF
	goto a
iI:
	azv = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	azw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	azx = *(*int32)(unsafe.Add(a, uint32(l2+azv+azw<<2)))
	azy = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	azz = *(*int32)(unsafe.Add(a, uint32(e+azy<<3)))
	if azx != azz {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Ix = b + 2
	if uint32(g) <= uint32(Ix) {
		b = Ix
		f = 465
		goto a
	}
	azA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = azA
	goto a
iH:
	azq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	azr = *(*int32)(unsafe.Add(a, uint32(e+azq<<3)))
	azs = *(*int32)(unsafe.Add(a, uint32(azr)+8))
	azt = *(*int32)(unsafe.Add(a, uint32(azs)+4))
	if azt == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Iw = b + 1
	if uint32(g) <= uint32(Iw) {
		b = Iw
		f = 465
		goto a
	}
	azu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = azu
	goto a
iG:
	azj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	azk = *(*int32)(unsafe.Add(a, uint32(e+azj<<3)))
	azl = *(*int32)(unsafe.Add(a, uint32(azk)+8))
	azm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	azn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	azo = *(*int32)(unsafe.Add(a, uint32(l2+azm+azn<<2)))
	if azl != azo {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Iv = b + 2
	if uint32(g) <= uint32(Iv) {
		b = Iv
		f = 465
		goto a
	}
	azp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = azp
	goto a
iF:
	aze = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	azf = *(*int32)(unsafe.Add(a, uint32(e+aze<<3)))
	azg = *(*int32)(unsafe.Add(a, uint32(azf)))
	azh = *(*int32)(unsafe.Add(a, uint32(azg)))
	rw = *(*int32)(unsafe.Add(a, uint32(azh)))
	Is = base.B2i32(uint32(rw) < 25494080)
	if base.B2i32(25494368 <= uint32(rw))|Is != 0 {
		goto Bb
	}
	It = 1
Bc:
	if It == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Iu = b + 1
	if uint32(g) <= uint32(Iu) {
		b = Iu
		f = 465
		goto a
	}
	azi = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = azi
	goto a
iE:
	ay9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aza = *(*int32)(unsafe.Add(a, uint32(e+ay9<<3)))
	azb = *(*int32)(unsafe.Add(a, uint32(aza)))
	azc = *(*int32)(unsafe.Add(a, uint32(azb)))
	hu = *(*int32)(unsafe.Add(a, uint32(azc)))
	if base.B2i32(hu == 25454080)|base.B2i32(hu == 25489056)|(base.B2i32(hu == 25454056)|base.B2i32(hu == 25454032))|base.B2i32(hu == 25489032) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Ir = b + 1
	if uint32(g) <= uint32(Ir) {
		b = Ir
		f = 465
		goto a
	}
	azd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = azd
	goto a
iD:
	ay4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ay5 = *(*int32)(unsafe.Add(a, uint32(e+ay4<<3)))
	ay6 = *(*int32)(unsafe.Add(a, uint32(ay5)))
	ay7 = int32(*(*uint8)(unsafe.Add(a, uint32(ay6)+4)))
	if ay7&48 == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Iq = b + 1
	if uint32(g) <= uint32(Iq) {
		b = Iq
		f = 465
		goto a
	}
	ay8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = ay8
	goto a
iC:
	ayZ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ay0 = *(*int32)(unsafe.Add(a, uint32(e+ayZ<<3)))
	ay1 = *(*int32)(unsafe.Add(a, uint32(ay0)))
	ay2 = int32(*(*uint8)(unsafe.Add(a, uint32(ay1)+4)))
	if ay2&48 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Ip = b + 1
	if uint32(g) <= uint32(Ip) {
		b = Ip
		f = 465
		goto a
	}
	ay3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = ay3
	goto a
iB:
	ayU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ayV = *(*int32)(unsafe.Add(a, uint32(e+ayU<<3)))
	ayW = *(*int32)(unsafe.Add(a, uint32(ayV)))
	ayX = int32(*(*uint8)(unsafe.Add(a, uint32(ayW)+4)))
	if ayX&16 == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Io = b + 1
	if uint32(g) <= uint32(Io) {
		b = Io
		f = 465
		goto a
	}
	ayY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = ayY
	goto a
iA:
	ayP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ayQ = *(*int32)(unsafe.Add(a, uint32(e+ayP<<3)))
	ayR = *(*int32)(unsafe.Add(a, uint32(ayQ)))
	ayS = int32(*(*uint8)(unsafe.Add(a, uint32(ayR)+8)))
	if ayS&2 == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	In = b + 1
	if uint32(g) <= uint32(In) {
		b = In
		f = 465
		goto a
	}
	ayT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = ayT
	goto a
iz:
	ayB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ayC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	Ik = l2 + ayC
	ayD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Il = *(*int32)(unsafe.Add(a, uint32(Ik+ayD<<2)))
	ayE = *(*int32)(unsafe.Add(a, uint32(Il)))
	ayF = int32(*(*uint8)(unsafe.Add(a, uint32(ayE)+4)))
	if ayF&48 == 0 {
		goto Bd
	}
Be:
	ayH = *(*int32)(unsafe.Add(a, uint32(e+ayB<<3)))
	ayI = *(*int32)(unsafe.Add(a, uint32(ayH)))
	ayJ = *(*int32)(unsafe.Add(a, uint32(ayI)))
	ayK = *(*int32)(unsafe.Add(a, uint32(ayJ)+4))
	ayL = *(*int32)(unsafe.Add(a, uint32(ayK)))
	ayM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ayN = *(*int32)(unsafe.Add(a, uint32(Ik+ayM<<2)))
	if ayL != ayN {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Im = b + 3
	if uint32(g) <= uint32(Im) {
		b = Im
		f = 465
		goto a
	}
	ayO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = ayO
	goto a
io:
	ays = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ayt = *(*int32)(unsafe.Add(a, uint32(e+ays<<3)))
	ayu = *(*int32)(unsafe.Add(a, uint32(ayt)))
	ayv = *(*int32)(unsafe.Add(a, uint32(ayu)))
	ayw = *(*int32)(unsafe.Add(a, uint32(ayv)))
	ayx = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	ayy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Ij = 2
	ayz = *(*int32)(unsafe.Add(a, uint32(l2+ayx+ayy<<(uint(Ij)%32))))
	ap1 = base.I64_extend_i32_u(base.B2i32(ayw == ayz)) | -515396075520
	if uint32(g) <= uint32(b+Ij) {
		n = d
		o = ap1
		goto c
	}
	ayA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = ayA
	p = ap1
	goto a
in:
	ayl = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	Ig = l2 + ayl
	aym = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Ih = 2
	ayn = *(*int32)(unsafe.Add(a, uint32(Ig+aym<<(uint(Ih)%32))))
	ayo = *(*int32)(unsafe.Add(a, uint32(ayn)))
	ayp = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ayq = *(*int32)(unsafe.Add(a, uint32(Ig+ayp<<(uint(Ih)%32))))
	if ayo != ayq {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Ii = b + 2
	if uint32(g) <= uint32(Ii) {
		b = Ii
		f = 465
		goto a
	}
	ayr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = ayr
	goto a
im:
	ayc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ayd = *(*int32)(unsafe.Add(a, uint32(e+ayc<<3)))
	aye = *(*int32)(unsafe.Add(a, uint32(ayd)))
	ayf = *(*int32)(unsafe.Add(a, uint32(aye)))
	ayg = *(*int32)(unsafe.Add(a, uint32(ayf)))
	ayh = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	ayi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ayj = *(*int32)(unsafe.Add(a, uint32(l2+ayh+ayi<<2)))
	if ayg != ayj {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	If = b + 2
	if uint32(g) <= uint32(If) {
		b = If
		f = 465
		goto a
	}
	ayk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = ayk
	goto a
ij:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 24 < uint32(fK) {
		goto aI
	}
	axY = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	rv = *(*int32)(unsafe.Add(a, uint32(e+axY<<3)))
	if int32(1)<<(uint(fK)%32)&33542143 == 0 {
		goto Bf
	}
	if base.B2i32(int32(base.Ui32(int32(33542143))>>(uint(fK)%32))&1 == 0)|base.B2i32(24 < uint32(fK)) != 0 {
		goto nh
	}
	ax5 = *(*int32)(unsafe.Add(a, uint32(fK<<2)+uint32(_consts[20])))
	ax6 = *(*int32)(unsafe.Add(a, uint32(rv)))
	ax7 = *(*int32)(unsafe.Add(a, uint32(ax6)))
	ax8 = *(*int32)(unsafe.Add(a, uint32(ax7)))
	if ax5 == ax8 {
		goto aI
	}
	k = l0
	l = l1
	h = l2
	i = l3
	j = d
	goto b
ii:
	axS = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	axT = *(*int32)(unsafe.Add(a, uint32(e+axS<<3)))
	axU = *(*int32)(unsafe.Add(a, uint32(axT)))
	axV = *(*int32)(unsafe.Add(a, uint32(axU)))
	axW = *(*int32)(unsafe.Add(a, uint32(axV)+8))
	if axW != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Ic = b + 1
	if uint32(g) <= uint32(Ic) {
		b = Ic
		f = 465
		goto a
	}
	axX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = axX
	goto a
Bg:
	lz = b + 2
	axR = base.B2i32(uint32(lz) < uint32(g))
	if uint32(lz) < uint32(g) {
		goto Bh
	}
	Ia = lz
Bi:
	if uint32(lz) < uint32(g) {
		goto Bj
	}
	Ib = 465
Bk:
	b = Ia
	f = Ib
	goto a
dv:
	H6 = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+1)))
	if 15 < uint32(H6) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	axM = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	H7 = 3
	axN = *(*int32)(unsafe.Add(a, uint32(e+axM<<(uint(H7)%32))))
	axO = *(*int32)(unsafe.Add(a, uint32(axN)))
	axP = *(*int32)(unsafe.Add(a, uint32(axO)))
	bpo = int64(*(*uint32)(unsafe.Add(a, uint32(axP)+8)))
	H8 = H6 << (uint(H7) % 32)
	*(*int64)(unsafe.Add(a, uint32(q+H8))) = -498216206336
	*(*int64)(unsafe.Add(a, uint32(H8+e))) = bpo
	H9 = fJ + 2
	if uint32(g) <= uint32(H9) {
		b = H9
		f = 465
		goto a
	}
	axQ = int32(*(*uint16)(unsafe.Add(a, uint32(fJ)+2)))
	b = fJ + 4
	f = axQ
	goto a
ih:
	axE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	axF = *(*int32)(unsafe.Add(a, uint32(e+axE<<3)))
	axG = *(*int32)(unsafe.Add(a, uint32(axF)))
	axH = *(*int32)(unsafe.Add(a, uint32(axG)))
	axI = *(*int32)(unsafe.Add(a, uint32(axH)+8))
	axJ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	axK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	axL = *(*int32)(unsafe.Add(a, uint32(l2+axJ+axK<<2)))
	if axI != axL {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	H5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if H5 != 103 {
		goto Bg
	}
	fJ = b + 4
	goto dv
il:
	axt = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	ly = l2 + axt
	axu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	HZ = *(*int32)(unsafe.Add(a, uint32(ly+axu<<2)))
	if HZ == -1 {
		goto ni
	}
	axv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ru = *(*int32)(unsafe.Add(a, uint32(ly+axv<<2)))
	axw = *(*int32)(unsafe.Add(a, uint32(ru)+12))
	if HZ != axw {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	axx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	H0 = 2
	axy = *(*int32)(unsafe.Add(a, uint32(ly+axx<<(uint(H0)%32))))
	axz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	H1 = *(*int32)(unsafe.Add(a, uint32(ly+axz<<(uint(H0)%32))))
	H2 = (axy + base.B2i32(H1 == 0)) & 268435455
	axA = *(*int32)(unsafe.Add(a, uint32(ru)+4))
	if uint32(H2) < uint32(axA) {
		goto Bl
	}
Bm:
	H4 = b + 7
	if uint32(g) <= uint32(H4) {
		b = H4
		f = 465
		goto a
	}
	axD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+7)))
	b = b + 9
	f = axD
	goto a
ik:
	axp = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	K = *(*int32)(unsafe.Add(a, uint32(axp)+88))
	axq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch axq {
	case 0:
		L = K + 964
		goto e
	case 1:
		goto Bn
	case 2:
		goto Bo
	case 3:
		goto Bp
	case 4:
		goto Bq
	case 5:
		goto Br
	case 6:
		goto Bs
	case 7:
		goto Bt
	case 8:
		goto Bu
	case 9:
		goto Bv
	case 10:
		goto Bw
	case 11:
		goto Bx
	case 12:
		goto By
	case 13:
		goto Bz
	case 14:
		goto BA
	case 15:
		goto BB
	case 16:
		goto BC
	case 17:
		goto BD
	case 18:
		goto BE
	case 19:
		goto BF
	case 20:
		goto BG
	case 21:
		goto BH
	case 22:
		goto BI
	case 23:
		goto BJ
	case 24:
		goto BK
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8603998
	base.Wasm_trap_unreachable()
	for {
	}
ig:
	axm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	HW = axm << 3
	bpm = *(*int64)(unsafe.Add(a, uint32(q+HW)))
	bpn = *(*int64)(unsafe.Add(a, uint32(HW+e)))
	eD = bpm | bpn
	axn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch axn - 2 {
	case 0:
		goto BL
	default:
	case 2:
		goto BM
	case 4:
		goto BN
	case 6:
		goto BO
	case 11:
		goto BP
	case 12:
		goto BQ
	case 13:
		goto BR
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599886
	base.Wasm_trap_unreachable()
	for {
	}
ie:
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(rt) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	lx = b + 2
	axj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	HT = axj << 3
	bpk = *(*int64)(unsafe.Add(a, uint32(q+HT)))
	bpl = *(*int64)(unsafe.Add(a, uint32(HT+e)))
	qM = bpk | bpl
	if qM&-4294967296 == -541165879296 {
		goto BS
	}
	if 18446743528248705023 < uint64(qM) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	auJ = base.F64_reinterpret_i64(qM)
	if base.F64_le(base.F64_abs(auJ), float64(9.223372036854776e+18)) == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	HV = rt << 3
	*(*int64)(unsafe.Add(a, uint32(q+HV))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(HV+e))) = base.I64_trunc_sat_f64_s(auJ)
	if uint32(g) <= uint32(lx) {
		b = lx
		f = 465
		goto a
	}
	axl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = axl
	goto a
ic:
	HP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(HP) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	axh = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	HQ = 3
	bpj = int64(*(*int32)(unsafe.Add(a, uint32(e+axh<<(uint(HQ)%32)))))
	HR = HP << (uint(HQ) % 32)
	*(*int64)(unsafe.Add(a, uint32(q+HR))) = -498216206336
	*(*int64)(unsafe.Add(a, uint32(HR+e))) = bpj
	HS = b + 2
	if uint32(g) <= uint32(HS) {
		b = HS
		f = 465
		goto a
	}
	axi = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = axi
	goto a
ib:
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(rs) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	lw = b + 2
	axe = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	HM = axe << 3
	bph = *(*int64)(unsafe.Add(a, uint32(q+HM)))
	bpi = *(*int64)(unsafe.Add(a, uint32(HM+e)))
	qL = bph | bpi
	if qL&-4294967296 == -541165879296 {
		goto BT
	}
	if 18446743528248705023 < uint64(qL) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Gf = base.F64_reinterpret_i64(qL)
	if base.F64_ne(Gf, base.F64_trunc(Gf)) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	HO = rs << 3
	*(*int64)(unsafe.Add(a, uint32(q+HO))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(HO+e))) = base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(Gf))
	if uint32(g) <= uint32(lw) {
		b = lw
		f = 465
		goto a
	}
	axg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = axg
	goto a
ia:
	HI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 15 < uint32(HI) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	axc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	HJ = axc << 3
	bpf = *(*int64)(unsafe.Add(a, uint32(q+HJ)))
	bpg = *(*int64)(unsafe.Add(a, uint32(HJ+e)))
	ap0 = bpf | bpg
	if ap0&-4294967296 != -515396075520 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	HK = HI << 3
	*(*int64)(unsafe.Add(a, uint32(q+HK))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(HK+e))) = base.I64_extend_i32_u(base.B2i32(base.I32_wrap_i64(ap0) != 0))
	HL = b + 2
	if uint32(g) <= uint32(HL) {
		b = HL
		f = 465
		goto a
	}
	axd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = axd
	goto a
h9:
	axa = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	HG = axa << 3
	bpd = *(*int64)(unsafe.Add(a, uint32(q+HG)))
	bpe = *(*int64)(unsafe.Add(a, uint32(HG+e)))
	if 18446743571198377983 < uint64(bpd|bpe) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	HH = b + 1
	if uint32(g) <= uint32(HH) {
		b = HH
		f = 465
		goto a
	}
	axb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = axb
	goto a
BU:
	b1 = b + 1
BV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	HB = int32(*(*uint16)(unsafe.Add(a, uint32(b1))))
	if HB == 11 {
		goto BW
	}
	aw9 = base.B2i32(uint32(b1) < uint32(g))
	if uint32(b1) < uint32(g) {
		goto BX
	}
	HE = b1
BY:
	if uint32(b1) < uint32(g) {
		goto BZ
	}
	HF = 465
B0:
	b = HE
	f = HF
	goto a
h7:
	aw6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Hz = aw6 << 3
	bo9 = *(*int64)(unsafe.Add(a, uint32(q+Hz)))
	bpa = *(*int64)(unsafe.Add(a, uint32(Hz+e)))
	if 18446743536838639615 < uint64(bo9|bpa) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	HA = b + 1
	if uint32(g) <= uint32(HA) {
		b = HA
		f = 465
		goto a
	}
	aw7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aw7
	goto a
h6:
	aw4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Hv = aw4 << 3
	Hw = q + Hv
	bo7 = *(*int64)(unsafe.Add(a, uint32(Hw)))
	Hx = Hv + e
	bo8 = *(*int64)(unsafe.Add(a, uint32(Hx)))
	apZ = bo7 | bo8
	if apZ&-4294967296 != -493921239040 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(Hw))) = -493921239040
	*(*int64)(unsafe.Add(a, uint32(Hx))) = apZ & 4294967295
	Hy = b + 1
	if uint32(g) <= uint32(Hy) {
		b = Hy
		f = 465
		goto a
	}
	aw5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = aw5
	goto a
B1:
	lv = b + 1
	aw3 = base.B2i32(uint32(lv) < uint32(g))
	if uint32(lv) < uint32(g) {
		goto B2
	}
	Ht = lv
B3:
	if uint32(lv) < uint32(g) {
		goto B4
	}
	Hu = 465
B5:
	b = Ht
	f = Hu
	goto a
du:
	awZ = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	bo5 = *(*int64)(unsafe.Add(a, uint32(e+awZ<<3)))
	aw0 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	aw1 = int32(*(*uint8)(unsafe.Add(a, uint32(fI)+1)))
	bo6 = int64(*(*uint32)(unsafe.Add(a, uint32(l2+aw0+aw1<<2))))
	if bo5 != bo6 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Hs = fI + 2
	if uint32(g) <= uint32(Hs) {
		b = Hs
		f = 465
		goto a
	}
	aw2 = int32(*(*uint16)(unsafe.Add(a, uint32(fI)+2)))
	b = fI + 4
	f = aw2
	goto a
h5:
	awY = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Ho = awY << 3
	Hp = q + Ho
	bo3 = *(*int64)(unsafe.Add(a, uint32(Hp)))
	Hq = Ho + e
	bo4 = *(*int64)(unsafe.Add(a, uint32(Hq)))
	apY = bo3 | bo4
	if apY&-4294967296 != -485331304448 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(Hp))) = -485331304448
	*(*int64)(unsafe.Add(a, uint32(Hq))) = apY & 4294967295
	Hr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	if Hr != 61 {
		goto B1
	}
	fI = b + 3
	goto du
B6:
	Hf = GV
	Hg = GU
	b0 = b + 1
	apW = apT
B7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(Hg))) = -489626271744
	*(*int64)(unsafe.Add(a, uint32(Hf))) = apW & 4294967295
	Hh = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	if Hh != 7 {
		goto B8
	}
	Hi = 3
	awW = int32(*(*uint8)(unsafe.Add(a, uint32(b0+2))))
	Hj = awW << (uint(Hi) % 32)
	Hk = q + Hj
	bo1 = *(*int64)(unsafe.Add(a, uint32(Hk)))
	Hl = Hj + e
	bo2 = *(*int64)(unsafe.Add(a, uint32(Hl)))
	apX = bo1 | bo2
	if apX&-4294967296 == -489626271744 {
		Hf = Hl
		Hg = Hk
		b0 = b0 + Hi
		apW = apX
		goto B7
	}
	k = l0
	l = l1
	h = l2
	i = l3
	j = d
	goto b
h3:
	awU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Hb = awU << 3
	Hc = q + Hb
	boZ = *(*int64)(unsafe.Add(a, uint32(Hc)))
	Hd = Hb + e
	bo0 = *(*int64)(unsafe.Add(a, uint32(Hd)))
	apV = boZ | bo0
	if apV&-4294967296 != -515396075520 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(Hc))) = -515396075520
	*(*int64)(unsafe.Add(a, uint32(Hd))) = base.I64_extend_i32_u(base.B2i32(base.I32_wrap_i64(apV) != 0))
	He = b + 1
	if uint32(g) <= uint32(He) {
		b = He
		f = 465
		goto a
	}
	awV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = awV
	goto a
h2:
	awS = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	G9 = awS << 3
	boX = *(*int64)(unsafe.Add(a, uint32(q+G9)))
	boY = *(*int64)(unsafe.Add(a, uint32(G9+e)))
	if boX|boY == -506806140928 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	Ha = b + 1
	if uint32(g) <= uint32(Ha) {
		b = Ha
		f = 465
		goto a
	}
	awT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = awT
	goto a
h1:
	awQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	G7 = awQ << 3
	boV = *(*int64)(unsafe.Add(a, uint32(q+G7)))
	boW = *(*int64)(unsafe.Add(a, uint32(G7+e)))
	if (boV|boW)&-4294967296 != -523986010112 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	G8 = b + 1
	if uint32(g) <= uint32(G8) {
		b = G8
		f = 465
		goto a
	}
	awR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = awR
	goto a
h0:
	awO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	G5 = awO << 3
	boT = *(*int64)(unsafe.Add(a, uint32(q+G5)))
	boU = *(*int64)(unsafe.Add(a, uint32(G5+e)))
	if (boT|boU)&-4294967296 != -532575944704 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	G6 = b + 1
	if uint32(g) <= uint32(G6) {
		b = G6
		f = 465
		goto a
	}
	awP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = awP
	goto a
hZ:
	awM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	G3 = awM << 3
	boR = *(*int64)(unsafe.Add(a, uint32(q+G3)))
	boS = *(*int64)(unsafe.Add(a, uint32(G3+e)))
	if (boR|boS)&-17179869184 != -532575944704 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	G4 = b + 1
	if uint32(g) <= uint32(G4) {
		b = G4
		f = 465
		goto a
	}
	awN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = awN
	goto a
hY:
	awK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	GW = awK << 3
	GX = q + GW
	boP = *(*int64)(unsafe.Add(a, uint32(GX)))
	GY = GW + e
	boQ = *(*int64)(unsafe.Add(a, uint32(GY)))
	apU = boP | boQ
	if apU&-4294967296 != -498216206336 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(GX))) = -498216206336
	*(*int64)(unsafe.Add(a, uint32(GY))) = apU & 4294967295
	rr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	if rr == 58 {
		goto Ba
	}
	if rr == 20 {
		goto B9
	}
	lu = b + 1
	awL = base.B2i32(uint32(lu) < uint32(g))
	if uint32(lu) < uint32(g) {
		goto Ca
	}
	GZ = lu
Cb:
	if uint32(lu) < uint32(g) {
		goto Cc
	}
	G2 = 465
Cd:
	b = GZ
	f = G2
	goto a
h4:
	awJ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	GT = awJ << 3
	GU = q + GT
	boN = *(*int64)(unsafe.Add(a, uint32(GU)))
	GV = GT + e
	boO = *(*int64)(unsafe.Add(a, uint32(GV)))
	apT = boN | boO
	if apT&-4294967296 != -489626271744 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	goto B6
h8:
	awI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	GS = awI << 3
	boL = *(*int64)(unsafe.Add(a, uint32(q+GS)))
	boM = *(*int64)(unsafe.Add(a, uint32(GS+e)))
	if (boL|boM)&-4294967296 != -541165879296 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	goto BU
B9:
	dF = b + 3
	goto aS
Ca:
	GZ = b + 3
	goto Cb
Cc:
	G2 = rr
	goto Cd
B8:
	awX = base.B2i32(uint32(b0) < uint32(g))
	if uint32(b0) < uint32(g) {
		goto Ce
	}
	Hm = b0
Cf:
	if uint32(b0) < uint32(g) {
		goto Cg
	}
	Hn = 465
Ch:
	b = Hm
	f = Hn
	goto a
Ce:
	Hm = b0 + 2
	goto Cf
Cg:
	Hn = Hh
	goto Ch
B2:
	Ht = b + 3
	goto B3
B4:
	Hu = Hr
	goto B5
BW:
	HC = 3
	aw8 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+2))))
	HD = aw8 << (uint(HC) % 32)
	bpb = *(*int64)(unsafe.Add(a, uint32(q+HD)))
	bpc = *(*int64)(unsafe.Add(a, uint32(HD+e)))
	if (bpb|bpc)&-4294967296 == -541165879296 {
		b1 = b1 + HC
		goto BV
	}
	k = l0
	l = l1
	h = l2
	i = l3
	j = d
	goto b
BX:
	HE = b1 + 2
	goto BY
BZ:
	HF = HB
	goto B0
BT:
	HN = rs << 3
	*(*int64)(unsafe.Add(a, uint32(q+HN))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(HN+e))) = base.I64_extend32_s(qL)
	if uint32(g) <= uint32(lw) {
		b = lw
		f = 465
		goto a
	}
	axf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = axf
	goto a
BS:
	HU = rt << 3
	*(*int64)(unsafe.Add(a, uint32(q+HU))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(HU+e))) = base.I64_extend32_s(qM)
	if uint32(g) <= uint32(lx) {
		b = lx
		f = 465
		goto a
	}
	axk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = axk
	goto a
O:
	HX = b + 2
	if uint32(g) <= uint32(HX) {
		b = HX
		f = 465
		goto a
	}
	axo = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = axo
	goto a
BQ:
	if eD&-4294967296 != -489626271744 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	goto O
BM:
	if eD&-4294967296 == -532575944704 {
		goto O
	}
	k = l0
	l = l1
	h = l2
	i = l3
	j = d
	goto b
BN:
	if eD&-4294967296 == -523986010112 {
		goto O
	}
	k = l0
	l = l1
	h = l2
	i = l3
	j = d
	goto b
BO:
	if eD&-4294967296 == -515396075520 {
		goto O
	}
	k = l0
	l = l1
	h = l2
	i = l3
	j = d
	goto b
BL:
	if eD&-4294967296 == -541165879296 {
		goto O
	}
	k = l0
	l = l1
	h = l2
	i = l3
	j = d
	goto b
BP:
	if eD&-4294967296 == -493921239040 {
		goto O
	}
	k = l0
	l = l1
	h = l2
	i = l3
	j = d
	goto b
BR:
	if eD&-4294967296 == -485331304448 {
		goto O
	}
	k = l0
	l = l1
	h = l2
	i = l3
	j = d
	goto b
e:
	axr = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if axr != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	HY = b + 1
	if uint32(g) <= uint32(HY) {
		b = HY
		f = 465
		goto a
	}
	axs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	b = b + 3
	f = axs
	goto a
Bn:
	L = K + 972
	goto e
BK:
	L = K + 1156
	goto e
BJ:
	L = K + 1148
	goto e
BI:
	L = K + 1140
	goto e
BH:
	L = K + 1132
	goto e
BG:
	L = K + 1124
	goto e
BF:
	L = K + 1116
	goto e
BE:
	L = K + 1108
	goto e
BD:
	L = K + 1100
	goto e
BC:
	L = K + 1092
	goto e
BB:
	L = K + 1084
	goto e
BA:
	L = K + 1076
	goto e
Bz:
	L = K + 1068
	goto e
By:
	L = K + 1060
	goto e
Bx:
	L = K + 1052
	goto e
Bw:
	L = K + 1044
	goto e
Bv:
	L = K + 1036
	goto e
Bu:
	L = K + 1028
	goto e
Bt:
	L = K + 1020
	goto e
Bs:
	L = K + 1012
	goto e
Br:
	L = K + 1004
	goto e
Bq:
	L = K + 996
	goto e
Bp:
	L = K + 988
	goto e
Bo:
	L = K + 980
	goto e
Bl:
	axB = *(*int32)(unsafe.Add(a, uint32(ru)))
	H3 = 2
	axC = *(*int32)(unsafe.Add(a, uint32(axB+H2<<(uint(H3)%32))))
	if int32(uint32(axC)>>(uint(base.I32_ctz(H1)&30)%32))&3 == H3 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	goto Bm
Bh:
	Ia = b + 4
	goto Bi
Bj:
	Ib = H5
	goto Bk
aI:
	Ie = b + 2
	if uint32(g) <= uint32(Ie) {
		b = Ie
		f = 465
		goto a
	}
	ayb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = ayb
	goto a
Ci:
	ax9 = *(*int32)(unsafe.Add(a, uint32(rv)))
	aya = *(*int32)(unsafe.Add(a, uint32(ax9)))
	Id = *(*int32)(unsafe.Add(a, uint32(aya)))
	if Id == 25515568 {
		goto aI
	}
	if Id != 25515592 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	goto aI
Bf:
	if fK != 12 {
		goto Ci
	}
	axZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ax0 = *(*int32)(unsafe.Add(a, uint32(axZ)+112))
	ax1 = *(*int32)(unsafe.Add(a, uint32(ax0)+672))
	ax2 = *(*int32)(unsafe.Add(a, uint32(rv)))
	ax3 = *(*int32)(unsafe.Add(a, uint32(ax2)))
	ax4 = *(*int32)(unsafe.Add(a, uint32(ax3)))
	if ax1 == ax4 {
		goto aI
	}
	k = l0
	l = l1
	h = l2
	i = l3
	j = d
	goto b
Bd:
	ayG = *(*int32)(unsafe.Add(a, uint32(Il)+8))
	if ayG == 25436536 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	goto Be
Bb:
	It = base.B2i32(25493792 <= uint32(rw)) & Is
	goto Bc
A6:
	IF = dL + 5
	goto A7
A8:
	IG = IA
	goto A9
A1:
	IJ = b + 5
	goto A2
A3:
	IK = II
	goto A4
AS:
	I4 = int32(uint32(IP) >> 16)
	goto A0
al:
	if dP < 0 {
		goto Cj
	}
	I3 = dP
Ck:
	bF = I3
	goto n
AT:
	if bE&512 == 0 {
		bF = dN
		goto n
	}
	if bE&2048 != 0 {
		goto Cl
	}
	az9 = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if bE&64 != 0 {
		goto Cm
	}
	dO = az9
Cn:
	lC = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if bE&1024 != 0 {
		goto Co
	}
	aAc = int32(*(*uint16)(unsafe.Add(a, uint32(dO))))
	IV = (aAc + 208) & 255
	if uint32(lC) < 2 {
		dP = IV
		goto al
	}
	ry = dO + 2
	IW = IV
Cp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aAd = int32(*(*uint16)(unsafe.Add(a, uint32(ry))))
	IX = IW*10 + (aAd+208)&255
	IY = ry + 2
	if uint32(IY) < uint32(dO+lC<<1) {
		ry = IY
		IW = IX
		goto Cp
	}
	dP = IX
	goto al
Cl:
	dP = int32(uint32(bE) >> 16)
	goto al
Cm:
	dO = cQ + 8
	goto Cn
Co:
	aAa = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	IR = (aAa - 48) & 255
	if uint32(lC) < 2 {
		dP = IR
		goto al
	}
	rx = dO + 1
	IS = IR
Cq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aAb = int32(*(*uint8)(unsafe.Add(a, uint32(rx))))
	IT = IS*10 + (aAb-48)&255
	IU = rx + 1
	if uint32(IU) < uint32(lC+dO) {
		rx = IU
		IS = IT
		goto Cq
	}
	dP = IT
	goto al
AU:
	dP = int32(uint32(bE) >> 16)
	goto al
AV:
	hv = cQ + 8
	goto AW
AX:
	aAf = int32(*(*uint8)(unsafe.Add(a, uint32(hv))))
	if 9 < uint32((aAf-48)&255) {
		bF = dN
		goto n
	}
	m.StepsLeft = c - 1
	aAg = Fn5965(m, hv, rz, dM+12)
	a = m.M
	c = m.StepsLeft
	if aAg == 0 {
		bF = dN
		goto n
	}
	IZ = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	if IZ < 0 {
		goto Cr
	}
	I0 = IZ
Cs:
	bF = I0
	goto n
Cr:
	I0 = -1
	goto Cs
AY:
	I2 = -1
	goto AZ
Cj:
	I3 = -1
	goto Ck
AK:
	Jg = int32(uint32(I8) >> 16)
	goto AR
Ct:
	aAn = *(*int32)(unsafe.Add(a, uint32(ao)+1100))
	if 2 <= aAn {
		goto Cu
	}
Cv:
	Je = 0
	goto AQ
AL:
	m.StepsLeft = c - 1
	rA = Fn5955(m, lD, ao)
	a = m.M
	c = m.StepsLeft
	if rA == 0 {
		goto Ct
	}
	aAl = *(*int32)(unsafe.Add(a, uint32(rA)))
	lE = rA
	hw = aAl
	goto AM
AN:
	rB = lE + 8
	goto AO
AP:
	m.StepsLeft = c - 1
	buG = Fn1801(m, rB, Jb)
	a = m.M
	c = m.StepsLeft
	Gg = buG
	goto eQ
Cu:
	*(*int32)(unsafe.Add(a, uint32(ao)+1100)) = 0
	rC = ao + 1104
	aAo = *(*int32)(unsafe.Add(a, uint32(ao)+1104))
	if rC == aAo {
		goto Cw
	}
Cx:
	*(*int64)(unsafe.Add(a, uint32(ao)+1120)) = -523986010112
	rE = ao + 1128
	aAp = *(*int32)(unsafe.Add(a, uint32(ao)+1128))
	if rE == aAp {
		goto Cy
	}
Cz:
	*(*int32)(unsafe.Add(a, uint32(ao)+1140)) = 0
	goto Cv
Cw:
	*(*int64)(unsafe.Add(a, uint32(ao)+1120)) = -523986010112
	rD = *(*int32)(unsafe.Add(a, uint32(ao)+112))
	*(*int32)(unsafe.Add(a, uint32(ao)+1104)) = rD + 3936
	Jc = *(*int32)(unsafe.Add(a, uint32(rD)+3940))
	*(*int32)(unsafe.Add(a, uint32(ao)+1108)) = Jc
	*(*int32)(unsafe.Add(a, uint32(Jc))) = rC
	*(*int32)(unsafe.Add(a, uint32(rD)+3940)) = rC
	goto Cx
Cy:
	*(*int32)(unsafe.Add(a, uint32(ao)+1140)) = 0
	rF = *(*int32)(unsafe.Add(a, uint32(ao)+112))
	*(*int32)(unsafe.Add(a, uint32(ao)+1128)) = rF + 3816
	Jd = *(*int32)(unsafe.Add(a, uint32(rF)+3820))
	*(*int32)(unsafe.Add(a, uint32(ao)+1132)) = Jd
	*(*int32)(unsafe.Add(a, uint32(Jd))) = rE
	*(*int32)(unsafe.Add(a, uint32(rF)+3820)) = rE
	goto Cz
AA:
	ap5 = base.I64_extend_i32_u(int32(uint32(Jk)>>16)) | -541165879296
	goto AJ
CA:
	aAu = *(*int32)(unsafe.Add(a, uint32(ap)+1100))
	if 2 <= aAu {
		goto CB
	}
CC:
	Jq = 0
	goto AG
AB:
	m.StepsLeft = c - 1
	rG = Fn5955(m, lF, ap)
	a = m.M
	c = m.StepsLeft
	if rG == 0 {
		goto CA
	}
	aAs = *(*int32)(unsafe.Add(a, uint32(rG)))
	lG = rG
	hx = aAs
	goto AC
AD:
	rH = lG + 8
	goto AE
AF:
	m.StepsLeft = c - 1
	buI = Fn1801(m, rH, Jn)
	a = m.M
	c = m.StepsLeft
	Gh = buI
	goto eP
CB:
	*(*int32)(unsafe.Add(a, uint32(ap)+1100)) = 0
	rI = ap + 1104
	aAv = *(*int32)(unsafe.Add(a, uint32(ap)+1104))
	if rI == aAv {
		goto CD
	}
CE:
	*(*int64)(unsafe.Add(a, uint32(ap)+1120)) = -523986010112
	rK = ap + 1128
	aAw = *(*int32)(unsafe.Add(a, uint32(ap)+1128))
	if rK == aAw {
		goto CF
	}
CG:
	*(*int32)(unsafe.Add(a, uint32(ap)+1140)) = 0
	goto CC
CD:
	*(*int64)(unsafe.Add(a, uint32(ap)+1120)) = -523986010112
	rJ = *(*int32)(unsafe.Add(a, uint32(ap)+112))
	*(*int32)(unsafe.Add(a, uint32(ap)+1104)) = rJ + 3936
	Jo = *(*int32)(unsafe.Add(a, uint32(rJ)+3940))
	*(*int32)(unsafe.Add(a, uint32(ap)+1108)) = Jo
	*(*int32)(unsafe.Add(a, uint32(Jo))) = rI
	*(*int32)(unsafe.Add(a, uint32(rJ)+3940)) = rI
	goto CE
CF:
	*(*int32)(unsafe.Add(a, uint32(ap)+1140)) = 0
	rL = *(*int32)(unsafe.Add(a, uint32(ap)+112))
	*(*int32)(unsafe.Add(a, uint32(ap)+1128)) = rL + 3816
	Jp = *(*int32)(unsafe.Add(a, uint32(rL)+3820))
	*(*int32)(unsafe.Add(a, uint32(ap)+1132)) = Jp
	*(*int32)(unsafe.Add(a, uint32(Jp))) = rK
	*(*int32)(unsafe.Add(a, uint32(rL)+3820)) = rK
	goto CG
AH:
	auK = math.Float64frombits(uint64(0x7ff8000000000000))
	goto AI
An:
	aAI = *(*int32)(unsafe.Add(a, uint32(rM+56)))
	aAJ = *(*int32)(unsafe.Add(a, uint32(aAI)+840))
	if aAJ != 0 {
		bQ = b2
		goto m
	}
	goto Ao
CH:
	bQ = b2
	goto m
M:
	aBt = *(*int32)(unsafe.Add(a, uint32(dQ)))
	lJ = *(*int32)(unsafe.Add(a, uint32(aBt)))
	Kl = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if Kl == 25377512 {
		lK = lJ
		goto cv
	}
	sb = *(*int32)(unsafe.Add(a, uint32(Kl)+8))
	if sb == 0 {
		lK = lJ
		goto cv
	}
	aBu = *(*int32)(unsafe.Add(a, uint32(sb)+16))
	if aBu == 0 {
		lK = lJ
		goto cv
	}
	Km = *(*int32)(unsafe.Add(a, uint32(sb)+20))
	if Km == 0 {
		bQ = b2
		goto m
	}
	aBv = *(*int32)(unsafe.Add(a, uint32(al)+112))
	aBw = *(*int32)(unsafe.Add(a, uint32(aBv)+uint32(_consts[2])))
	m.StepsLeft = c - 1
	aBx = m.T0[Km].(func(*base.Module, int32, int32, int32) int32)(m, aBw, H, dQ)
	a = m.M
	c = m.StepsLeft
	if aBx != 0 {
		bQ = b2
		goto m
	}
	aBy = *(*int32)(unsafe.Add(a, uint32(dQ)))
	aBz = *(*int32)(unsafe.Add(a, uint32(aBy)))
	lK = aBz
cv:
	sc = *(*int32)(unsafe.Add(a, uint32(lK)+8))
	if sc == 0 {
		bQ = b2
		goto m
	}
	Kn = *(*int32)(unsafe.Add(a, uint32(sc)))
	Ko = *(*int32)(unsafe.Add(a, uint32(Kn)+4))
	if Ko&16 != 0 {
		JB = Ko
		JC = Kn
		dQ = sc
		goto Ap
	}
	goto CH
Aq:
	JD = *(*int32)(unsafe.Add(a, uint32(S)+40))
	if JD == 0 {
		goto CI
	}
	bk = JD
CJ:
	aAM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if H != aAM {
		goto CK
	}
	JF = bk
CL:
	JG = *(*int32)(unsafe.Add(a, uint32(JF)+4))
	if JG != 0 {
		r0 = JG
		goto eR
	}
	goto M
eS:
	aAZ = *(*int32)(unsafe.Add(a, uint32(al)+1100))
	if 2 <= aAZ {
		goto CM
	}
CN:
	goto Ar
CI:
	m.StepsLeft = c - 1
	aAL = Fn5470(m, S, al)
	a = m.M
	c = m.StepsLeft
	if aAL == 0 {
		goto eS
	}
	JE = *(*int32)(unsafe.Add(a, uint32(S)+40))
	if JE == 0 {
		goto eS
	}
	bk = JE
	goto CJ
eR:
	r1 = r0 & -8
	if r1 == 0 {
		goto M
	}
	J8 = r0 & 7
	if base.B2i32(S == r1)&base.B2i32(uint32(b3) <= uint32(J8)) != 0 {
		goto M
	}
	lI = r1
	r7 = J8
	goto Au
CO:
	rP = fM + 8
	aAO = *(*int32)(unsafe.Add(a, uint32(bk)+28))
	if aAO == 0 {
		goto CP
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bk)+24))
	JH = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+16)))
	JI = 32 - JH
	if hy != 0 {
		goto CQ
	}
	JJ = 0
CR:
	rQ = hy + JJ<<2
	JK = H & 7
	if JK != 0 {
		goto CS
	}
	aAQ = *(*int32)(unsafe.Add(a, uint32(H)))
	JL = 192
	if aAQ&JL == JL {
		goto CT
	}
	JM = 20
CU:
	aAR = *(*int32)(unsafe.Add(a, uint32(H+JM)))
	rR = aAR
eT:
	JN = rR * -1640531527
	if uint32(JN) <= 1 {
		goto CV
	}
	lH = JN & -2
CW:
	JO = int32(uint32(lH) >> (uint(JH) % 32))
	JP = JO << 2
	rS = rQ + JP
	rT = JP + hy
	JQ = *(*int32)(unsafe.Add(a, uint32(rT)))
	if JQ == 0 {
		hz = rS
		hA = rT
		goto bb
	}
	if lH == JQ&-2 {
		goto CX
	}
CY:
	JS = -1
	JT = int32(int64(JS<<(uint(JI)%32)) ^ int64(JS))
	JU = JT & (JO + 1)
	JV = JU << 2
	JW = rQ + JV
	rU = JV + hy
	JX = *(*int32)(unsafe.Add(a, uint32(rU)))
	if JX == 0 {
		hz = JW
		hA = rU
		goto bb
	}
	rV = 2
	rW = JW
	JY = JX
	JZ = rU
	J0 = JU
CZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if lH == JY&-2 {
		goto C0
	}
C1:
	J2 = (rV + J0) & JT
	J3 = J2 << 2
	J4 = rQ + J3
	rX = J3 + hy
	J5 = *(*int32)(unsafe.Add(a, uint32(rX)))
	if J5 != 0 {
		rV = rV + 1
		rW = J4
		JY = J5
		JZ = rX
		J0 = J2
		goto CZ
	}
	hz = J4
	hA = rX
bb:
	*(*int32)(unsafe.Add(a, uint32(rP)+4)) = hA
	*(*int32)(unsafe.Add(a, uint32(rP))) = hz
C2:
	bpv = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = bpv
	ap6 = *(*int64)(unsafe.Add(a, uint32(fM)+8))
	*(*int32)(unsafe.Add(a, uint32(bk))) = H
	rY = 0
	J6 = base.I32_wrap_i64(ap6)
	if J6 == rY {
		rZ = rY
		goto eU
	}
	aAU = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap6)>>32)))))
	if uint32(aAU) < 2 {
		rZ = rY
		goto eU
	}
	aAV = *(*int32)(unsafe.Add(a, uint32(J6)))
	rZ = aAV
eU:
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = rZ
	J7 = *(*int32)(unsafe.Add(a, uint32(fM)+8))
	if J7 == 0 {
		goto M
	}
	aAW = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	aAX = *(*int32)(unsafe.Add(a, uint32(aAW)))
	if uint32(aAX) < 2 {
		goto M
	}
	aAY = *(*int32)(unsafe.Add(a, uint32(J7)))
	r0 = aAY
	goto eR
CK:
	aAN = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if aAN != H {
		goto CO
	}
	JF = bk + 8
	goto CL
CP:
	*(*int64)(unsafe.Add(a, uint32(rP))) = 0
	goto C2
CQ:
	JJ = int32(1) << (uint(JI) % 32)
	goto CR
CS:
	if JK != 4 {
		rR = H * -1640531527
		goto eT
	}
	aAP = *(*int32)(unsafe.Add(a, uint32(H^4)+8))
	rR = aAP
	goto eT
CT:
	JM = 28
	goto CU
CV:
	lH = -2
	goto CW
CX:
	JR = *(*int32)(unsafe.Add(a, uint32(rS)))
	aAS = *(*int32)(unsafe.Add(a, uint32(JR&-8+JR&7<<2)+4))
	if aAS == H {
		hz = rS
		hA = rT
		goto bb
	}
	goto CY
C0:
	J1 = *(*int32)(unsafe.Add(a, uint32(rW)))
	aAT = *(*int32)(unsafe.Add(a, uint32(J1&-8+J1&7<<2)+4))
	if aAT == H {
		hz = rW
		hA = JZ
		goto bb
	}
	goto C1
CM:
	*(*int32)(unsafe.Add(a, uint32(al)+1100)) = 0
	r2 = al + 1104
	aA0 = *(*int32)(unsafe.Add(a, uint32(al)+1104))
	if r2 == aA0 {
		goto C3
	}
C4:
	*(*int64)(unsafe.Add(a, uint32(al)+1120)) = -523986010112
	r4 = al + 1128
	aA1 = *(*int32)(unsafe.Add(a, uint32(al)+1128))
	if r4 == aA1 {
		goto C5
	}
C6:
	*(*int32)(unsafe.Add(a, uint32(al)+1140)) = 0
	goto CN
C3:
	*(*int64)(unsafe.Add(a, uint32(al)+1120)) = -523986010112
	r3 = *(*int32)(unsafe.Add(a, uint32(al)+112))
	*(*int32)(unsafe.Add(a, uint32(al)+1104)) = r3 + 3936
	J9 = *(*int32)(unsafe.Add(a, uint32(r3)+3940))
	*(*int32)(unsafe.Add(a, uint32(al)+1108)) = J9
	*(*int32)(unsafe.Add(a, uint32(J9))) = r2
	*(*int32)(unsafe.Add(a, uint32(r3)+3940)) = r2
	goto C4
C5:
	*(*int32)(unsafe.Add(a, uint32(al)+1140)) = 0
	r5 = *(*int32)(unsafe.Add(a, uint32(al)+112))
	*(*int32)(unsafe.Add(a, uint32(al)+1128)) = r5 + 3816
	Ka = *(*int32)(unsafe.Add(a, uint32(r5)+3820))
	*(*int32)(unsafe.Add(a, uint32(al)+1132)) = Ka
	*(*int32)(unsafe.Add(a, uint32(Ka))) = r4
	*(*int32)(unsafe.Add(a, uint32(r5)+3820)) = r4
	goto C6
eJ:
	b4 = Ki
	b5 = 1
	goto s
eK:
	b4 = Kh
	b5 = 2
	goto s
eL:
	b4 = Kg
	b5 = 3
	goto s
eM:
	b4 = Kf
	b5 = 4
	goto s
eN:
	b4 = Ke
	b5 = 5
	goto s
eO:
	b4 = Kd
	b5 = 6
	goto s
Av:
	aBk = int32(*(*uint16)(unsafe.Add(a, uint32(lI+r7<<1)+36)))
	r8 = aBk
	goto Aw
Ax:
	Kk = dQ + r9<<3 + 16
	goto Ay
Az:
	bQ = 1
	goto m
Ai:
	dF = b + 4
	goto aS
Aj:
	KS = b + 4
	goto Ak
Al:
	KT = KR
	goto Am
Ad:
	dF = b + 5
	goto aS
Ae:
	KX = b + 5
	goto Af
Ag:
	KY = KW
	goto Ah
Ab:
	K4 = aC0
	goto Ac
z7:
	kI = Dw
	goto z8
z9:
	sg = (hC - 1023) & 65535
	Lj = 52
	if 1076 <= uint32(hC) {
		goto C7
	}
	ap9 = int64(uint64(kI) >> (uint(base.I64_extend_i32_u(Lj-sg)) % 64))
C8:
	Lk = base.I32_wrap_i64(ap9)
	Ll = 1
	Lm = Ll << (uint(sg) % 32)
	if uint32(hC) < 1055 {
		goto C9
	}
	sh = Lk
Da:
	if kI < 0 {
		goto Db
	}
	Ln = sh
Dc:
	aqa = base.I64_extend_i32_s(Ln)
	goto Aa
C7:
	ap9 = kI << (uint(base.I64_extend_i32_u(sg-Lj)) % 64)
	goto C8
C9:
	sh = int32(int64(Lk&(Lm-Ll)) + int64(Lm))
	goto Da
Db:
	Ln = 0 - sh
	goto Dc
aj:
	*(*int64)(unsafe.Add(a, uint32(d+Lq))) = g4
	dT = 1
	goto ak
Dd:
	aEx = *(*int32)(unsafe.Add(a, uint32(lP)+8))
	bpT = *(*int64)(unsafe.Add(a, uint32(aEx+int32(uint32(sj)>>1)&2147483640)))
	g4 = bpT
	goto aj
ba:
	aDC = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	LF = dR
	LG = aDC
	cR = fN
	lQ = Lp
De:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b6 = LG & 15
	if b6 == 0 {
		goto P
	}
	T = *(*int32)(unsafe.Add(a, uint32(LF)+16))
	aDD = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aDD&64 != 0 {
		goto Df
	}
Dg:
	Mm = 0
	aDV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aDV == B {
		b7 = T
		b8 = Mm
		goto t
	}
	if b6 == 1 {
		goto Q
	}
	aDW = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if aDW == B {
		Mt = T
		goto eV
	}
	if uint32(b6) < 3 {
		goto Q
	}
	aDX = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if aDX == B {
		Ms = T
		goto eW
	}
	if b6 == 3 {
		goto Q
	}
	aDY = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if aDY == B {
		Mr = T
		goto eX
	}
	if uint32(b6) < 5 {
		goto Q
	}
	aDZ = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if aDZ == B {
		Mq = T
		goto eY
	}
	if b6 == 5 {
		goto Q
	}
	aD0 = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if aD0 == B {
		Mp = T
		goto eZ
	}
	if uint32(b6) < 7 {
		goto Q
	}
	aD1 = *(*int32)(unsafe.Add(a, uint32(T)+28))
	if aD1 == B {
		Mo = T
		goto e0
	}
	if b6 == 7 {
		goto Q
	}
	aD2 = *(*int32)(unsafe.Add(a, uint32(T)+32))
	if aD2 == B {
		Mn = T
		goto Dh
	}
Q:
	sB = T
Di:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aD3 = int32(*(*uint8)(unsafe.Add(a, uint32(sB))))
	if aD3&16 == 0 {
		goto P
	}
	ar = *(*int32)(unsafe.Add(a, uint32(sB)+36))
	aD4 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if aD4 == B {
		b7 = ar
		b8 = Mm
		goto t
	}
	aD5 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if aD5 == B {
		Mt = ar
		goto eV
	}
	aD6 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if aD6 == B {
		Ms = ar
		goto eW
	}
	aD7 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if aD7 == B {
		Mr = ar
		goto eX
	}
	aD8 = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if aD8 == B {
		Mq = ar
		goto eY
	}
	aD9 = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	if aD9 == B {
		Mp = ar
		goto eZ
	}
	aEa = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	if aEa == B {
		Mo = ar
		goto e0
	}
	aEb = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	if aEb != B {
		sB = ar
		goto Di
	}
	Mn = ar
Dh:
	b7 = Mn
	b8 = 7
t:
	lS = b7
	sC = b8
Dj:
	aEc = int32(*(*uint8)(unsafe.Add(a, uint32(lS))))
	if aEc&8 != 0 {
		goto Dk
	}
	aEe = *(*int32)(unsafe.Add(a, uint32(lS+sC<<2)+44))
	sD = aEe
Dl:
	if sD&24 != 0 {
		goto Dm
	}
	Mu = *(*int32)(unsafe.Add(a, uint32(cR)))
	fP = int32(uint32(sD) >> 8)
	if uint32(lQ) <= 127 {
		goto Dn
	}
	My = Mu
Do:
	aEi = *(*int32)(unsafe.Add(a, uint32(My)+4))
	Mz = int32(uint32(aEi)>>6) & 31
	if uint32(fP) < uint32(Mz) {
		goto Dp
	}
	aEj = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	bpS = *(*int64)(unsafe.Add(a, uint32(aEj+(fP-Mz)<<3)))
	g4 = bpS
	goto aj
z2:
	aDj = *(*int32)(unsafe.Add(a, uint32(B)))
	Lr = 192
	if aDj&Lr == Lr {
		goto Dq
	}
	Ls = 20
Dr:
	Lt = B + Ls
	goto z3
Dq:
	Ls = 28
	goto Dr
z4:
	if dS == 0 {
		lP = fN
		goto e1
	}
	Lv = dS & 3
	if 4 <= uint32(dS) {
		goto Ds
	}
	Lz = fN
Dt:
	LA = Lv
	LB = Lz
Du:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aDA = *(*int32)(unsafe.Add(a, uint32(LB)))
	aDB = *(*int32)(unsafe.Add(a, uint32(aDA)))
	LC = *(*int32)(unsafe.Add(a, uint32(aDB)+8))
	LD = LA - 1
	if LD != 0 {
		LA = LD
		LB = LC
		goto Du
	}
	lP = LC
e1:
	sj = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if sj&1 == 0 {
		goto Dd
	}
	LE = 16
	bpP = *(*int64)(unsafe.Add(a, uint32(lP+(int32(uint32(sj)>>1)-LE)&-8+LE)))
	g4 = bpP
	goto aj
Ds:
	Lw = dS & 124
	Lx = fN
Dv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aDp = *(*int32)(unsafe.Add(a, uint32(Lx)))
	aDq = *(*int32)(unsafe.Add(a, uint32(aDp)))
	aDr = *(*int32)(unsafe.Add(a, uint32(aDq)+8))
	aDs = *(*int32)(unsafe.Add(a, uint32(aDr)))
	aDt = *(*int32)(unsafe.Add(a, uint32(aDs)))
	aDu = *(*int32)(unsafe.Add(a, uint32(aDt)+8))
	aDv = *(*int32)(unsafe.Add(a, uint32(aDu)))
	aDw = *(*int32)(unsafe.Add(a, uint32(aDv)))
	aDx = *(*int32)(unsafe.Add(a, uint32(aDw)+8))
	aDy = *(*int32)(unsafe.Add(a, uint32(aDx)))
	aDz = *(*int32)(unsafe.Add(a, uint32(aDy)))
	si = *(*int32)(unsafe.Add(a, uint32(aDz)+8))
	Ly = Lw - 4
	if Ly != 0 {
		Lw = Ly
		Lx = si
		goto Dv
	}
	if Lv == 0 {
		lP = si
		goto e1
	}
	Lz = si
	goto Dt
P:
	aEk = *(*int32)(unsafe.Add(a, uint32(cR)))
	lT = *(*int32)(unsafe.Add(a, uint32(aEk)))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	if lU == 25377512 {
		sI = lT
		goto cw
	}
	sE = *(*int32)(unsafe.Add(a, uint32(lU)+8))
	if sE == 0 {
		lV = lU
		lW = lT
		goto e2
	}
	aEl = *(*int32)(unsafe.Add(a, uint32(sE)+16))
	if aEl == 0 {
		lV = lU
		lW = lT
		goto e2
	}
	sF = 0
	MA = *(*int32)(unsafe.Add(a, uint32(sE)+20))
	if MA == sF {
		dT = sF
		goto ak
	}
	aEm = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	aEn = *(*int32)(unsafe.Add(a, uint32(aEm)+uint32(_consts[2])))
	m.StepsLeft = c - 1
	aEo = m.T0[MA].(func(*base.Module, int32, int32, int32) int32)(m, aEn, B, cR)
	a = m.M
	c = m.StepsLeft
	if aEo != 0 {
		dT = sF
		goto ak
	}
	aEp = *(*int32)(unsafe.Add(a, uint32(cR)))
	MB = *(*int32)(unsafe.Add(a, uint32(aEp)))
	aEq = *(*int32)(unsafe.Add(a, uint32(MB)))
	lV = aEq
	lW = MB
e2:
	if base.B2i32(uint32(lV) < 25493792)|base.B2i32(25494656 <= uint32(lV)) != 0 {
		sI = lW
		goto cw
	}
	MC = 0
	if B&7 != 0 {
		hG = MC
		goto bc
	}
	aEr = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if aEr == 0 {
		hG = MC
		goto bc
	}
	aEs = *(*int32)(unsafe.Add(a, uint32(B)+8))
	MD = *(*int32)(unsafe.Add(a, uint32(B)))
	if MD&64 != 0 {
		goto Dw
	}
	sG = aEs
Dx:
	if MD&1024 != 0 {
		goto Dy
	}
	aEu = int32(*(*uint16)(unsafe.Add(a, uint32(sG))))
	sH = aEu
Dz:
	if uint32((sH-48)&65535) < 10 {
		hG = 1
		goto bc
	}
	ME = sH - 45
	if 33 < uint32(ME&65535) {
		hG = 0
		goto bc
	}
	hG = base.I32_wrap_i64(int64(base.Ui64(int64(8858370049)) >> (uint(base.I64_extend_i32_u(ME)) % 64)))
bc:
	if hG&1 == 0 {
		sI = lW
		goto cw
	}
	dT = 0
	goto ak
Df:
	LH = *(*int32)(unsafe.Add(a, uint32(T)+40))
	if LH == 0 {
		goto DA
	}
	bl = LH
DB:
	aDF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if B != aDF {
		goto DC
	}
	LJ = bl
DD:
	LK = *(*int32)(unsafe.Add(a, uint32(LJ)+4))
	if LK != 0 {
		sv = LK
		goto e3
	}
	goto P
e4:
	aDS = *(*int32)(unsafe.Add(a, uint32(ad)+1100))
	if 2 <= aDS {
		goto DE
	}
DF:
	goto Dg
DA:
	m.StepsLeft = c - 1
	aDE = Fn5470(m, T, ad)
	a = m.M
	c = m.StepsLeft
	if aDE == 0 {
		goto e4
	}
	LI = *(*int32)(unsafe.Add(a, uint32(T)+40))
	if LI == 0 {
		goto e4
	}
	bl = LI
	goto DB
e3:
	sw = sv & -8
	if sw == 0 {
		goto P
	}
	Mj = sv & 7
	if base.B2i32(sw == T)&base.B2i32(uint32(b6) <= uint32(Mj)) != 0 {
		goto P
	}
	lS = sw
	sC = Mj
	goto Dj
DG:
	sk = fO + 8
	aDH = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	if aDH == 0 {
		goto DH
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bl)+24))
	LL = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+16)))
	LM = 32 - LL
	if hD != 0 {
		goto DI
	}
	LN = 0
DJ:
	sl = hD + LN<<2
	LO = B & 7
	if LO != 0 {
		goto DK
	}
	aDJ = *(*int32)(unsafe.Add(a, uint32(B)))
	LP = 192
	if aDJ&LP == LP {
		goto DL
	}
	LQ = 20
DM:
	aDK = *(*int32)(unsafe.Add(a, uint32(B+LQ)))
	sm = aDK
e5:
	LR = sm * -1640531527
	if uint32(LR) <= 1 {
		goto DN
	}
	lR = LR & -2
DO:
	LS = int32(uint32(lR) >> (uint(LL) % 32))
	LT = LS << 2
	sn = sl + LT
	so = LT + hD
	LU = *(*int32)(unsafe.Add(a, uint32(so)))
	if LU == 0 {
		hE = sn
		hF = so
		goto bd
	}
	if lR == LU&-2 {
		goto DP
	}
DQ:
	LW = -1
	LX = int32(int64(LW<<(uint(LM)%32)) ^ int64(LW))
	LY = LX & (LS + 1)
	LZ = LY << 2
	L0 = sl + LZ
	sp = LZ + hD
	L3 = *(*int32)(unsafe.Add(a, uint32(sp)))
	if L3 == 0 {
		hE = L0
		hF = sp
		goto bd
	}
	sq = 2
	sr = L0
	L4 = L3
	Ma = sp
	Mb = LY
DR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if lR == L4&-2 {
		goto DS
	}
DT:
	Md = (sq + Mb) & LX
	Me = Md << 2
	Mf = sl + Me
	ss = Me + hD
	Mg = *(*int32)(unsafe.Add(a, uint32(ss)))
	if Mg != 0 {
		sq = sq + 1
		sr = Mf
		L4 = Mg
		Ma = ss
		Mb = Md
		goto DR
	}
	hE = Mf
	hF = ss
bd:
	*(*int32)(unsafe.Add(a, uint32(sk)+4)) = hF
	*(*int32)(unsafe.Add(a, uint32(sk))) = hE
DU:
	bpQ = *(*int64)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = bpQ
	aqb = *(*int64)(unsafe.Add(a, uint32(fO)+8))
	*(*int32)(unsafe.Add(a, uint32(bl))) = B
	st = 0
	Mh = base.I32_wrap_i64(aqb)
	if Mh == st {
		su = st
		goto e6
	}
	aDN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aqb)>>32)))))
	if uint32(aDN) < 2 {
		su = st
		goto e6
	}
	aDO = *(*int32)(unsafe.Add(a, uint32(Mh)))
	su = aDO
e6:
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = su
	Mi = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	if Mi == 0 {
		goto P
	}
	aDP = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	aDQ = *(*int32)(unsafe.Add(a, uint32(aDP)))
	if uint32(aDQ) < 2 {
		goto P
	}
	aDR = *(*int32)(unsafe.Add(a, uint32(Mi)))
	sv = aDR
	goto e3
DC:
	aDG = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if aDG != B {
		goto DG
	}
	LJ = bl + 8
	goto DD
DH:
	*(*int64)(unsafe.Add(a, uint32(sk))) = 0
	goto DU
DI:
	LN = int32(1) << (uint(LM) % 32)
	goto DJ
DK:
	if LO != 4 {
		sm = B * -1640531527
		goto e5
	}
	aDI = *(*int32)(unsafe.Add(a, uint32(B^4)+8))
	sm = aDI
	goto e5
DL:
	LQ = 28
	goto DM
DN:
	lR = -2
	goto DO
DP:
	LV = *(*int32)(unsafe.Add(a, uint32(sn)))
	aDL = *(*int32)(unsafe.Add(a, uint32(LV&-8+LV&7<<2)+4))
	if aDL == B {
		hE = sn
		hF = so
		goto bd
	}
	goto DQ
DS:
	Mc = *(*int32)(unsafe.Add(a, uint32(sr)))
	aDM = *(*int32)(unsafe.Add(a, uint32(Mc&-8+Mc&7<<2)+4))
	if aDM == B {
		hE = sr
		hF = Ma
		goto bd
	}
	goto DT
DE:
	*(*int32)(unsafe.Add(a, uint32(ad)+1100)) = 0
	sx = ad + 1104
	aDT = *(*int32)(unsafe.Add(a, uint32(ad)+1104))
	if sx == aDT {
		goto DV
	}
DW:
	*(*int64)(unsafe.Add(a, uint32(ad)+1120)) = -523986010112
	sz = ad + 1128
	aDU = *(*int32)(unsafe.Add(a, uint32(ad)+1128))
	if sz == aDU {
		goto DX
	}
DY:
	*(*int32)(unsafe.Add(a, uint32(ad)+1140)) = 0
	goto DF
DV:
	*(*int64)(unsafe.Add(a, uint32(ad)+1120)) = -523986010112
	sy = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	*(*int32)(unsafe.Add(a, uint32(ad)+1104)) = sy + 3936
	Mk = *(*int32)(unsafe.Add(a, uint32(sy)+3940))
	*(*int32)(unsafe.Add(a, uint32(ad)+1108)) = Mk
	*(*int32)(unsafe.Add(a, uint32(Mk))) = sx
	*(*int32)(unsafe.Add(a, uint32(sy)+3940)) = sx
	goto DW
DX:
	*(*int32)(unsafe.Add(a, uint32(ad)+1140)) = 0
	sA = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	*(*int32)(unsafe.Add(a, uint32(ad)+1128)) = sA + 3816
	Ml = *(*int32)(unsafe.Add(a, uint32(sA)+3820))
	*(*int32)(unsafe.Add(a, uint32(ad)+1132)) = Ml
	*(*int32)(unsafe.Add(a, uint32(Ml))) = sz
	*(*int32)(unsafe.Add(a, uint32(sA)+3820)) = sz
	goto DY
eV:
	b7 = Mt
	b8 = 1
	goto t
eW:
	b7 = Ms
	b8 = 2
	goto t
eX:
	b7 = Mr
	b8 = 3
	goto t
eY:
	b7 = Mq
	b8 = 4
	goto t
eZ:
	b7 = Mp
	b8 = 5
	goto t
e0:
	b7 = Mo
	b8 = 6
	goto t
Dk:
	aEd = int32(*(*uint16)(unsafe.Add(a, uint32(lS+sC<<1)+36)))
	sD = aEd
	goto Dl
Dm:
	dT = 0
	goto ak
Dn:
	aEf = *(*int32)(unsafe.Add(a, uint32(Mu)+4))
	*(*uint8)(unsafe.Add(a, uint32(aP)+14)) = uint8(lQ)
	aEg = int32(*(*uint16)(unsafe.Add(a, uint32(lO)+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(aP)+12)) = uint16(aEg)
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(aP))) = dR
	Mv = 4
	Mw = int32(uint32(aEf)>>6) & 31
	if uint32(fP) < uint32(Mw) {
		goto DZ
	}
	Mx = (fP - Mw) << (uint(Mv) % 32)
D0:
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = Mx
	aEh = *(*int32)(unsafe.Add(a, uint32(cR)))
	My = aEh
	goto Do
DZ:
	Mx = fP<<(uint(Mv)%32) + 33
	goto D0
Dp:
	bpR = *(*int64)(unsafe.Add(a, uint32(cR+fP<<3+16)))
	g4 = bpR
	goto aj
cw:
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+8))
	if sJ == 0 {
		goto D1
	}
	MF = *(*int32)(unsafe.Add(a, uint32(sJ)))
	MG = *(*int32)(unsafe.Add(a, uint32(MF)+4))
	if MG&16 != 0 {
		goto D2
	}
	dT = 0
	goto ak
Dw:
	sG = B + 8
	goto Dx
Dy:
	aEt = int32(*(*uint8)(unsafe.Add(a, uint32(sG))))
	sH = aEt
	goto Dz
D1:
	aEv = 254
	*(*uint8)(unsafe.Add(a, uint32(aP)+14)) = uint8(aEv)
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(aP))) = dR
	aEw = int32(*(*uint16)(unsafe.Add(a, uint32(lO)+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(aP)+12)) = uint16(aEw)
	g4 = -523986010112
	goto aj
D2:
	LF = MF
	LG = MG
	cR = sJ
	lQ = lQ + 1
	goto De
z5:
	aEy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	MI = b + 4
	MJ = aEy
	goto z6
aJ:
	ba = 0
	goto f
a9:
	l4 = *(*int32)(unsafe.Add(a, uint32(v)+112))
	dV = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if z&7 == 0 {
		goto D3
	}
	M5 = z ^ 4 + 8
D4:
	aE1 = *(*int32)(unsafe.Add(a, uint32(M5)))
	aQ = l4 + 7536 + (aE1+int32(uint32(dV)>>3)^int32(uint32(dV)>>13))&1023<<4
	aE2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if dV != aE2 {
		goto be
	}
	aE3 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if aE3 != z {
		goto be
	}
	aE4 = int32(*(*uint16)(unsafe.Add(a, uint32(aQ)+12)))
	aE5 = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+uint32(_consts[19]))))
	if aE4 != aE5 {
		goto be
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+14)))
	if dW == 255 {
		goto be
	}
	if 0 <= base.I32_extend8_s(dW) {
		goto D5
	}
	if dW != 254 {
		ba = fR
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(hH)+8)) = -523986010112
	ba = 1
	goto f
D6:
	lY = b9 + 4
	lZ = 0
	qN = bA & -4294967296
	if qN != -515396075520 {
		goto D7
	}
	aET = *(*int32)(unsafe.Add(a, uint32(v)+112))
	aEU = *(*int32)(unsafe.Add(a, uint32(aET)+uint32(_consts[2])))
	if base.I32_wrap_i64(bA) != 0 {
		goto D8
	}
	MW = 544
D9:
	aEV = *(*int32)(unsafe.Add(a, uint32(aEU+MW)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = aEV
cx:
	hJ = 1
bf:
	M2 = hJ
Ea:
	if M2 == 0 {
		goto aJ
	}
	aEZ = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	z = aEZ
	goto a9
zS:
	if aqc != -485331304448 {
		goto D6
	}
	z = base.I32_wrap_i64(bA) | 4
	goto a9
zX:
	if uint32(lX) < 2 {
		ba = fR
		goto f
	}
	aEL = int32(*(*uint16)(unsafe.Add(a, uint32(dU))))
	MS = (aEL + 208) & 255
	sR = dU + 2
Eb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aEM = int32(*(*uint16)(unsafe.Add(a, uint32(sR))))
	MT = MS*10 + (aEM+208)&255
	MU = sR + 2
	if uint32(MU) < uint32(dU+lX<<1) {
		MS = MT
		sR = MU
		goto Eb
	}
	MV = MT
	goto zZ
Ec:
	aEI = *(*int32)(unsafe.Add(a, uint32(v)+1100))
	if aEI < 2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(v)+1100)) = 0
	sN = v + 1104
	aEJ = *(*int32)(unsafe.Add(a, uint32(v)+1104))
	if sN == aEJ {
		goto Ed
	}
Ee:
	*(*int64)(unsafe.Add(a, uint32(v)+1120)) = -523986010112
	sP = v + 1128
	aEK = *(*int32)(unsafe.Add(a, uint32(v)+1128))
	if sP == aEK {
		goto Ef
	}
Eg:
	*(*int32)(unsafe.Add(a, uint32(v)+1140)) = 0
	ba = fR
	goto f
zT:
	m.StepsLeft = c - 1
	sL = Fn6706(m, v, sK)
	a = m.M
	c = m.StepsLeft
	if sL == 0 {
		goto Ec
	}
	aEE = *(*int32)(unsafe.Add(a, uint32(sL)))
	hI = aEE
	fS = sL
	goto zU
zV:
	dU = fS + 8
	goto zW
Ed:
	*(*int64)(unsafe.Add(a, uint32(v)+1120)) = -523986010112
	sO = *(*int32)(unsafe.Add(a, uint32(v)+112))
	*(*int32)(unsafe.Add(a, uint32(v)+1104)) = sO + 3936
	MQ = *(*int32)(unsafe.Add(a, uint32(sO)+3940))
	*(*int32)(unsafe.Add(a, uint32(v)+1108)) = MQ
	*(*int32)(unsafe.Add(a, uint32(MQ))) = sN
	*(*int32)(unsafe.Add(a, uint32(sO)+3940)) = sN
	goto Ee
Ef:
	*(*int32)(unsafe.Add(a, uint32(v)+1140)) = 0
	sQ = *(*int32)(unsafe.Add(a, uint32(v)+112))
	*(*int32)(unsafe.Add(a, uint32(v)+1128)) = sQ + 3816
	MR = *(*int32)(unsafe.Add(a, uint32(sQ)+3820))
	*(*int32)(unsafe.Add(a, uint32(v)+1132)) = MR
	*(*int32)(unsafe.Add(a, uint32(MR))) = sP
	*(*int32)(unsafe.Add(a, uint32(sQ)+3820)) = sP
	goto Eg
Eh:
	if 18446743536838639615 < uint64(bA) {
		hJ = lZ
		goto bf
	}
	k7 = base.F64_reinterpret_i64(bA)
	if qN == -541165879296 {
		goto Ei
	}
	MX = 0
	if base.B2i32(18446743528248705023 < uint64(bA))|base.B2i32(9218868437227405311 < uint64(bA&9223372036854775807))|(base.B2i32(base.F64_ge(k7, float64(-9.223372036854776e+18)) == MX)|base.B2i32(base.F64_le(k7, float64(9.223372036854775e+18)) == MX)) != 0 {
		goto cy
	}
	aqd = base.I64_trunc_sat_f64_s(k7)
	if 4294967294 < uint64(aqd) {
		goto cy
	}
	if base.F64_eq(k7, base.F64_convert_i64_s(aqd)) != 0 {
		hJ = lZ
		goto bf
	}
cy:
	if uint64(bA) < 18446743528248705024 {
		goto Ej
	}
	auL = base.F64_convert_i32_s(base.I32_wrap_i64(bA))
Ek:
	m.StepsLeft = c - 1
	MY = Fn1794(m, v, auL)
	a = m.M
	c = m.StepsLeft
	if MY == 0 {
		goto El
	}
	*(*int32)(unsafe.Add(a, uint32(lY))) = MY
	goto cx
D7:
	if qN == -523986010112 {
		aEQ = *(*int32)(unsafe.Add(a, uint32(v)+112))
		aER = *(*int32)(unsafe.Add(a, uint32(aEQ)+uint32(_consts[2])))
		aES = *(*int32)(unsafe.Add(a, uint32(aER)+2112))
		*(*int32)(unsafe.Add(a, uint32(lY))) = aES
		goto cx
	}
	if qN != -532575944704 {
		goto Eh
	}
	aEN = *(*int32)(unsafe.Add(a, uint32(v)+112))
	aEO = *(*int32)(unsafe.Add(a, uint32(aEN)+uint32(_consts[2])))
	aEP = *(*int32)(unsafe.Add(a, uint32(aEO)+1300))
	*(*int32)(unsafe.Add(a, uint32(lY))) = aEP
	goto cx
D8:
	MW = 1876
	goto D9
Ei:
	if base.B2i32(bA&2147483648 == 0) == 0 {
		goto cy
	}
	hJ = lZ
	goto bf
Ej:
	auL = k7
	goto Ek
El:
	aEW = *(*int32)(unsafe.Add(a, uint32(v)+1100))
	if aEW < 2 {
		hJ = lZ
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(v)+1100)) = 0
	sS = v + 1104
	aEX = *(*int32)(unsafe.Add(a, uint32(v)+1104))
	if sS == aEX {
		goto Em
	}
En:
	*(*int64)(unsafe.Add(a, uint32(v)+1120)) = -523986010112
	sU = v + 1128
	aEY = *(*int32)(unsafe.Add(a, uint32(v)+1128))
	if sU == aEY {
		goto Eo
	}
Ep:
	M1 = 0
	*(*int32)(unsafe.Add(a, uint32(v)+1140)) = M1
	M2 = M1
	goto Ea
Em:
	*(*int64)(unsafe.Add(a, uint32(v)+1120)) = -523986010112
	sT = *(*int32)(unsafe.Add(a, uint32(v)+112))
	*(*int32)(unsafe.Add(a, uint32(v)+1104)) = sT + 3936
	MZ = *(*int32)(unsafe.Add(a, uint32(sT)+3940))
	*(*int32)(unsafe.Add(a, uint32(v)+1108)) = MZ
	*(*int32)(unsafe.Add(a, uint32(MZ))) = sS
	*(*int32)(unsafe.Add(a, uint32(sT)+3940)) = sS
	goto En
Eo:
	*(*int32)(unsafe.Add(a, uint32(v)+1140)) = 0
	sV = *(*int32)(unsafe.Add(a, uint32(v)+112))
	*(*int32)(unsafe.Add(a, uint32(v)+1128)) = sV + 3816
	M0 = *(*int32)(unsafe.Add(a, uint32(sV)+3820))
	*(*int32)(unsafe.Add(a, uint32(v)+1132)) = M0
	*(*int32)(unsafe.Add(a, uint32(M0))) = sU
	*(*int32)(unsafe.Add(a, uint32(sV)+3820)) = sU
	goto Ep
be:
	aFk = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	Nh = dV
	Ni = aFk
	cS = fQ
	l6 = 0
Eq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ca = Ni & 15
	if ca == 0 {
		goto R
	}
	U = *(*int32)(unsafe.Add(a, uint32(Nh)+16))
	aFl = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aFl&64 != 0 {
		goto Er
	}
Es:
	NR = 0
	aFD = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if aFD == z {
		cb = U
		cc = NR
		goto u
	}
	if ca == 1 {
		goto S
	}
	aFE = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aFE == z {
		NY = U
		goto e7
	}
	if uint32(ca) < 3 {
		goto S
	}
	aFF = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if aFF == z {
		NX = U
		goto e8
	}
	if ca == 3 {
		goto S
	}
	aFG = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if aFG == z {
		NW = U
		goto e9
	}
	if uint32(ca) < 5 {
		goto S
	}
	aFH = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aFH == z {
		NV = U
		goto fa
	}
	if ca == 5 {
		goto S
	}
	aFI = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if aFI == z {
		NU = U
		goto fb
	}
	if uint32(ca) < 7 {
		goto S
	}
	aFJ = *(*int32)(unsafe.Add(a, uint32(U)+28))
	if aFJ == z {
		NT = U
		goto fc
	}
	if ca == 7 {
		goto S
	}
	aFK = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if aFK == z {
		NS = U
		goto Et
	}
S:
	tf = U
Eu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aFL = int32(*(*uint8)(unsafe.Add(a, uint32(tf))))
	if aFL&16 == 0 {
		goto R
	}
	as = *(*int32)(unsafe.Add(a, uint32(tf)+36))
	aFM = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if aFM == z {
		cb = as
		cc = NR
		goto u
	}
	aFN = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if aFN == z {
		NY = as
		goto e7
	}
	aFO = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if aFO == z {
		NX = as
		goto e8
	}
	aFP = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if aFP == z {
		NW = as
		goto e9
	}
	aFQ = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if aFQ == z {
		NV = as
		goto fa
	}
	aFR = *(*int32)(unsafe.Add(a, uint32(as)+24))
	if aFR == z {
		NU = as
		goto fb
	}
	aFS = *(*int32)(unsafe.Add(a, uint32(as)+28))
	if aFS == z {
		NT = as
		goto fc
	}
	aFT = *(*int32)(unsafe.Add(a, uint32(as)+32))
	if aFT != z {
		tf = as
		goto Eu
	}
	NS = as
Et:
	cb = NS
	cc = 7
u:
	l8 = cb
	tg = cc
Ev:
	aFU = int32(*(*uint8)(unsafe.Add(a, uint32(l8))))
	if aFU&8 != 0 {
		goto Ew
	}
	aFW = *(*int32)(unsafe.Add(a, uint32(l8+tg<<2)+44))
	th = aFW
Ex:
	if th&24 != 0 {
		goto aJ
	}
	NZ = *(*int32)(unsafe.Add(a, uint32(cS)))
	fT = int32(uint32(th) >> 8)
	if uint32(l6) <= 127 {
		goto Ey
	}
	N3 = NZ
Ez:
	aF0 = *(*int32)(unsafe.Add(a, uint32(N3)+4))
	N4 = int32(uint32(aF0)>>6) & 31
	if uint32(fT) < uint32(N4) {
		goto EA
	}
	aF1 = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	N5 = aF1 + (fT-N4)<<3
EB:
	bpZ = *(*int64)(unsafe.Add(a, uint32(N5)))
	*(*int64)(unsafe.Add(a, uint32(hH)+8)) = bpZ
	ba = 1
	goto f
D3:
	aE0 = *(*int32)(unsafe.Add(a, uint32(z)))
	M3 = 192
	if aE0&M3 == M3 {
		goto EC
	}
	M4 = 20
ED:
	M5 = z + M4
	goto D4
EC:
	M4 = 28
	goto ED
fd:
	bpX = *(*int64)(unsafe.Add(a, uint32(Ng)))
	*(*int64)(unsafe.Add(a, uint32(hH)+8)) = bpX
	ba = 1
	goto f
EE:
	aFj = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	Ng = aFj + int32(uint32(sX)>>1)&2147483640
	goto fd
D5:
	if dW == 0 {
		l5 = fQ
		goto fe
	}
	M6 = dW & 3
	if 4 <= uint32(dW) {
		goto EF
	}
	Na = fQ
EG:
	Nb = M6
	Nc = Na
EH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aFh = *(*int32)(unsafe.Add(a, uint32(Nc)))
	aFi = *(*int32)(unsafe.Add(a, uint32(aFh)))
	Nd = *(*int32)(unsafe.Add(a, uint32(aFi)+8))
	Ne = Nb - 1
	if Ne != 0 {
		Nb = Ne
		Nc = Nd
		goto EH
	}
	l5 = Nd
fe:
	sX = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if sX&1 == 0 {
		goto EE
	}
	Nf = 16
	Ng = l5 + (int32(uint32(sX)>>1)-Nf)&-8 + Nf
	goto fd
EF:
	M7 = fQ
	M8 = dW & 124
EI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aE6 = *(*int32)(unsafe.Add(a, uint32(M7)))
	aE7 = *(*int32)(unsafe.Add(a, uint32(aE6)))
	aE8 = *(*int32)(unsafe.Add(a, uint32(aE7)+8))
	aE9 = *(*int32)(unsafe.Add(a, uint32(aE8)))
	aFa = *(*int32)(unsafe.Add(a, uint32(aE9)))
	aFb = *(*int32)(unsafe.Add(a, uint32(aFa)+8))
	aFc = *(*int32)(unsafe.Add(a, uint32(aFb)))
	aFd = *(*int32)(unsafe.Add(a, uint32(aFc)))
	aFe = *(*int32)(unsafe.Add(a, uint32(aFd)+8))
	aFf = *(*int32)(unsafe.Add(a, uint32(aFe)))
	aFg = *(*int32)(unsafe.Add(a, uint32(aFf)))
	sW = *(*int32)(unsafe.Add(a, uint32(aFg)+8))
	M9 = M8 - 4
	if M9 != 0 {
		M7 = sW
		M8 = M9
		goto EI
	}
	if M6 == 0 {
		l5 = sW
		goto fe
	}
	Na = sW
	goto EG
R:
	aF2 = *(*int32)(unsafe.Add(a, uint32(cS)))
	l9 = *(*int32)(unsafe.Add(a, uint32(aF2)))
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	if ma == 25377512 {
		tm = l9
		goto ff
	}
	ti = *(*int32)(unsafe.Add(a, uint32(ma)+8))
	if ti == 0 {
		mb = ma
		mc = l9
		goto fg
	}
	aF3 = *(*int32)(unsafe.Add(a, uint32(ti)+16))
	if aF3 == 0 {
		mb = ma
		mc = l9
		goto fg
	}
	tj = 0
	N6 = *(*int32)(unsafe.Add(a, uint32(ti)+20))
	if N6 == tj {
		ba = tj
		goto f
	}
	aF4 = *(*int32)(unsafe.Add(a, uint32(v)+112))
	aF5 = *(*int32)(unsafe.Add(a, uint32(aF4)+uint32(_consts[2])))
	m.StepsLeft = c - 1
	aF6 = m.T0[N6].(func(*base.Module, int32, int32, int32) int32)(m, aF5, z, cS)
	a = m.M
	c = m.StepsLeft
	if aF6 != 0 {
		ba = tj
		goto f
	}
	aF7 = *(*int32)(unsafe.Add(a, uint32(cS)))
	N7 = *(*int32)(unsafe.Add(a, uint32(aF7)))
	aF8 = *(*int32)(unsafe.Add(a, uint32(N7)))
	mb = aF8
	mc = N7
fg:
	if base.B2i32(uint32(mb) < 25493792)|base.B2i32(25494656 <= uint32(mb)) != 0 {
		tm = mc
		goto ff
	}
	N8 = 0
	if z&7 != 0 {
		hN = N8
		goto bg
	}
	aF9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aF9 == 0 {
		hN = N8
		goto bg
	}
	aGa = *(*int32)(unsafe.Add(a, uint32(z)+8))
	N9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if N9&64 != 0 {
		goto EJ
	}
	tk = aGa
EK:
	if N9&1024 != 0 {
		goto EL
	}
	aGc = int32(*(*uint16)(unsafe.Add(a, uint32(tk))))
	tl = aGc
EM:
	if uint32((tl-48)&65535) < 10 {
		hN = 1
		goto bg
	}
	Oa = tl - 45
	if 33 < uint32(Oa&65535) {
		hN = 0
		goto bg
	}
	hN = base.I32_wrap_i64(int64(base.Ui64(int64(8858370049)) >> (uint(base.I64_extend_i32_u(Oa)) % 64)))
bg:
	if hN&1 != 0 {
		goto aJ
	}
	tm = mc
ff:
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+8))
	if tn == 0 {
		goto EN
	}
	Ob = *(*int32)(unsafe.Add(a, uint32(tn)))
	Oc = *(*int32)(unsafe.Add(a, uint32(Ob)+4))
	if Oc&16 == 0 {
		goto aJ
	}
	Nh = Ob
	Ni = Oc
	cS = tn
	l6 = l6 + 1
	goto Eq
Er:
	Nj = *(*int32)(unsafe.Add(a, uint32(U)+40))
	if Nj == 0 {
		goto EO
	}
	bm = Nj
EP:
	aFn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if z != aFn {
		goto EQ
	}
	Nl = bm
ER:
	Nm = *(*int32)(unsafe.Add(a, uint32(Nl)+4))
	if Nm != 0 {
		s9 = Nm
		goto fh
	}
	goto R
fi:
	aFA = *(*int32)(unsafe.Add(a, uint32(v)+1100))
	if 2 <= aFA {
		goto ES
	}
ET:
	goto Es
EO:
	m.StepsLeft = c - 1
	aFm = Fn5470(m, U, v)
	a = m.M
	c = m.StepsLeft
	if aFm == 0 {
		goto fi
	}
	Nk = *(*int32)(unsafe.Add(a, uint32(U)+40))
	if Nk == 0 {
		goto fi
	}
	bm = Nk
	goto EP
fh:
	ta = s9 & -8
	if ta == 0 {
		goto R
	}
	NO = s9 & 7
	if base.B2i32(ta == U)&base.B2i32(uint32(ca) <= uint32(NO)) != 0 {
		goto R
	}
	l8 = ta
	tg = NO
	goto Ev
EU:
	sY = b9 + 8
	aFp = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	if aFp == 0 {
		goto EV
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bm)+24))
	Nn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+16)))
	No = 32 - Nn
	if hK != 0 {
		goto EW
	}
	Np = 0
EX:
	sZ = hK + Np<<2
	Nq = z & 7
	if Nq != 0 {
		goto EY
	}
	aFr = *(*int32)(unsafe.Add(a, uint32(z)))
	Nr = 192
	if aFr&Nr == Nr {
		goto EZ
	}
	Ns = 20
E0:
	aFs = *(*int32)(unsafe.Add(a, uint32(z+Ns)))
	s0 = aFs
fj:
	Nt = s0 * -1640531527
	if uint32(Nt) <= 1 {
		goto E1
	}
	l7 = Nt & -2
E2:
	Nu = int32(uint32(l7) >> (uint(Nn) % 32))
	Nv = Nu << 2
	s1 = sZ + Nv
	s2 = Nv + hK
	Nw = *(*int32)(unsafe.Add(a, uint32(s2)))
	if Nw == 0 {
		hL = s1
		hM = s2
		goto bh
	}
	if l7 == Nw&-2 {
		goto E3
	}
E4:
	Ny = -1
	Nz = int32(int64(Ny<<(uint(No)%32)) ^ int64(Ny))
	NA = Nz & (Nu + 1)
	NB = NA << 2
	NC = sZ + NB
	s3 = NB + hK
	ND = *(*int32)(unsafe.Add(a, uint32(s3)))
	if ND == 0 {
		hL = NC
		hM = s3
		goto bh
	}
	s4 = 2
	s5 = NC
	NE = ND
	NF = s3
	NG = NA
E5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if l7 == NE&-2 {
		goto E6
	}
E7:
	NI = (s4 + NG) & Nz
	NJ = NI << 2
	NK = sZ + NJ
	s6 = NJ + hK
	NL = *(*int32)(unsafe.Add(a, uint32(s6)))
	if NL != 0 {
		s4 = s4 + 1
		s5 = NK
		NE = NL
		NF = s6
		NG = NI
		goto E5
	}
	hL = NK
	hM = s6
bh:
	*(*int32)(unsafe.Add(a, uint32(sY)+4)) = hM
	*(*int32)(unsafe.Add(a, uint32(sY))) = hL
E8:
	bpY = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = bpY
	aqe = *(*int64)(unsafe.Add(a, uint32(b9)+8))
	*(*int32)(unsafe.Add(a, uint32(bm))) = z
	s7 = 0
	NM = base.I32_wrap_i64(aqe)
	if NM == s7 {
		s8 = s7
		goto fk
	}
	aFv = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aqe)>>32)))))
	if uint32(aFv) < 2 {
		s8 = s7
		goto fk
	}
	aFw = *(*int32)(unsafe.Add(a, uint32(NM)))
	s8 = aFw
fk:
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = s8
	NN = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	if NN == 0 {
		goto R
	}
	aFx = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aFy = *(*int32)(unsafe.Add(a, uint32(aFx)))
	if uint32(aFy) < 2 {
		goto R
	}
	aFz = *(*int32)(unsafe.Add(a, uint32(NN)))
	s9 = aFz
	goto fh
EQ:
	aFo = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if aFo != z {
		goto EU
	}
	Nl = bm + 8
	goto ER
EV:
	*(*int64)(unsafe.Add(a, uint32(sY))) = 0
	goto E8
EW:
	Np = int32(1) << (uint(No) % 32)
	goto EX
EY:
	if Nq != 4 {
		s0 = z * -1640531527
		goto fj
	}
	aFq = *(*int32)(unsafe.Add(a, uint32(z^4)+8))
	s0 = aFq
	goto fj
EZ:
	Ns = 28
	goto E0
E1:
	l7 = -2
	goto E2
E3:
	Nx = *(*int32)(unsafe.Add(a, uint32(s1)))
	aFt = *(*int32)(unsafe.Add(a, uint32(Nx&-8+Nx&7<<2)+4))
	if aFt == z {
		hL = s1
		hM = s2
		goto bh
	}
	goto E4
E6:
	NH = *(*int32)(unsafe.Add(a, uint32(s5)))
	aFu = *(*int32)(unsafe.Add(a, uint32(NH&-8+NH&7<<2)+4))
	if aFu == z {
		hL = s5
		hM = NF
		goto bh
	}
	goto E7
ES:
	*(*int32)(unsafe.Add(a, uint32(v)+1100)) = 0
	tb = v + 1104
	aFB = *(*int32)(unsafe.Add(a, uint32(v)+1104))
	if tb == aFB {
		goto E9
	}
Fa:
	*(*int64)(unsafe.Add(a, uint32(v)+1120)) = -523986010112
	td = v + 1128
	aFC = *(*int32)(unsafe.Add(a, uint32(v)+1128))
	if td == aFC {
		goto Fb
	}
Fc:
	*(*int32)(unsafe.Add(a, uint32(v)+1140)) = 0
	goto ET
E9:
	*(*int64)(unsafe.Add(a, uint32(v)+1120)) = -523986010112
	tc = *(*int32)(unsafe.Add(a, uint32(v)+112))
	*(*int32)(unsafe.Add(a, uint32(v)+1104)) = tc + 3936
	NP = *(*int32)(unsafe.Add(a, uint32(tc)+3940))
	*(*int32)(unsafe.Add(a, uint32(v)+1108)) = NP
	*(*int32)(unsafe.Add(a, uint32(NP))) = tb
	*(*int32)(unsafe.Add(a, uint32(tc)+3940)) = tb
	goto Fa
Fb:
	*(*int32)(unsafe.Add(a, uint32(v)+1140)) = 0
	te = *(*int32)(unsafe.Add(a, uint32(v)+112))
	*(*int32)(unsafe.Add(a, uint32(v)+1128)) = te + 3816
	NQ = *(*int32)(unsafe.Add(a, uint32(te)+3820))
	*(*int32)(unsafe.Add(a, uint32(v)+1132)) = NQ
	*(*int32)(unsafe.Add(a, uint32(NQ))) = td
	*(*int32)(unsafe.Add(a, uint32(te)+3820)) = td
	goto Fc
e7:
	cb = NY
	cc = 1
	goto u
e8:
	cb = NX
	cc = 2
	goto u
e9:
	cb = NW
	cc = 3
	goto u
fa:
	cb = NV
	cc = 4
	goto u
fb:
	cb = NU
	cc = 5
	goto u
fc:
	cb = NT
	cc = 6
	goto u
Ew:
	aFV = int32(*(*uint16)(unsafe.Add(a, uint32(l8+tg<<1)+36)))
	th = aFV
	goto Ex
Ey:
	aFX = *(*int32)(unsafe.Add(a, uint32(NZ)+4))
	aFY = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(aQ)+14)) = uint8(l6)
	*(*uint16)(unsafe.Add(a, uint32(aQ)+12)) = uint16(aFY)
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dV
	N0 = 4
	N1 = int32(uint32(aFX)>>6) & 31
	if uint32(fT) < uint32(N1) {
		goto Fd
	}
	N2 = (fT - N1) << (uint(N0) % 32)
Fe:
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = N2
	aFZ = *(*int32)(unsafe.Add(a, uint32(cS)))
	N3 = aFZ
	goto Ez
Fd:
	N2 = fT<<(uint(N0)%32) + 33
	goto Fe
EA:
	N5 = cS + fT<<3 + 16
	goto EB
EJ:
	tk = z + 8
	goto EK
EL:
	aGb = int32(*(*uint8)(unsafe.Add(a, uint32(tk))))
	tl = aGb
	goto EM
EN:
	aGd = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+uint32(_consts[19]))))
	aGe = 254
	*(*uint8)(unsafe.Add(a, uint32(aQ)+14)) = uint8(aGe)
	*(*uint16)(unsafe.Add(a, uint32(aQ)+12)) = uint16(aGd)
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dV
	*(*int64)(unsafe.Add(a, uint32(hH)+8)) = -523986010112
	ba = 1
	goto f
z0:
	aGf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	Oe = b + 4
	Of = aGf
	goto z1
zE:
	aGq = *(*int32)(unsafe.Add(a, uint32(ts)))
	if aGq != 0 {
		cU = cT
		goto L
	}
	aGr = *(*int32)(unsafe.Add(a, uint32(ts)+16))
	if aGr != 0 {
		cU = cT
		goto L
	}
	goto zF
zG:
	aGs = *(*int32)(unsafe.Add(a, uint32(mf)+4))
	if aGs != 0 {
		cU = cT
		goto L
	}
	aGt = *(*int32)(unsafe.Add(a, uint32(mf)))
	if aGt != 0 {
		cU = cT
		goto L
	}
	aGu = *(*int32)(unsafe.Add(a, uint32(mf)+16))
	if aGu != 0 {
		cU = cT
		goto L
	}
	goto zH
Ff:
	aGP = *(*int32)(unsafe.Add(a, uint32(y)+1100))
	if 2 <= aGP {
		goto Fg
	}
Fh:
	goto a8
a7:
	OK = 0
	*(*uint8)(unsafe.Add(a, uint32(aR)+31)) = uint8(OK)
	m.StepsLeft = c - 1
	tC = Fn4714(m, y, hO, mk, tr, aR+31)
	a = m.M
	c = m.StepsLeft
	if tC == OK {
		ml = tC
		goto eI
	}
	aGO = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+31)))
	if aGO != 0 {
		ml = tC
		goto eI
	}
	goto a8
Fi:
	mi = aR + 8
	mj = 0
	qO = bB & -4294967296
	if qO != -515396075520 {
		goto Fj
	}
	aGH = *(*int32)(unsafe.Add(a, uint32(y)+112))
	aGI = *(*int32)(unsafe.Add(a, uint32(aGH)+uint32(_consts[2])))
	if base.I32_wrap_i64(bB) != 0 {
		goto Fk
	}
	OD = 544
Fl:
	aGJ = *(*int32)(unsafe.Add(a, uint32(aGI+OD)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = aGJ
cz:
	hP = 1
bi:
	OJ = hP
Fm:
	if OJ == 0 {
		goto a8
	}
	aGN = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	mk = aGN
	goto a7
zI:
	if aqf != -485331304448 {
		goto Fi
	}
	mk = base.I32_wrap_i64(bB) | 4
	goto a7
zJ:
	m.StepsLeft = c - 1
	tu = Fn6706(m, y, tt)
	a = m.M
	c = m.StepsLeft
	if tu == 0 {
		goto Ff
	}
	aGv = *(*int32)(unsafe.Add(a, uint32(tu)))
	dX = tu
	tv = aGv
	goto zK
zL:
	dY = dX + 8
	goto zM
zN:
	aGx = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	Ov = (aGx - 48) & 255
	if uint32(mg) < 2 {
		mh = Ov
		goto cu
	}
	Ow = Ov
	tw = dY + 1
Fn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aGy = int32(*(*uint8)(unsafe.Add(a, uint32(tw))))
	Ox = Ow*10 + (aGy-48)&255
	Oy = tw + 1
	if uint32(Oy) < uint32(dY+mg) {
		Ow = Ox
		tw = Oy
		goto Fn
	}
	mh = Ox
	goto cu
Fo:
	if 18446743536838639615 < uint64(bB) {
		hP = mj
		goto bi
	}
	k8 = base.F64_reinterpret_i64(bB)
	if qO == -541165879296 {
		goto Fp
	}
	OE = 0
	if base.B2i32(18446743528248705023 < uint64(bB))|base.B2i32(9218868437227405311 < uint64(bB&9223372036854775807))|(base.B2i32(base.F64_ge(k8, float64(-9.223372036854776e+18)) == OE)|base.B2i32(base.F64_le(k8, float64(9.223372036854775e+18)) == OE)) != 0 {
		goto cA
	}
	aqg = base.I64_trunc_sat_f64_s(k8)
	if 4294967294 < uint64(aqg) {
		goto cA
	}
	if base.F64_eq(k8, base.F64_convert_i64_s(aqg)) != 0 {
		hP = mj
		goto bi
	}
cA:
	if uint64(bB) < 18446743528248705024 {
		goto Fq
	}
	auM = base.F64_convert_i32_s(base.I32_wrap_i64(bB))
Fr:
	m.StepsLeft = c - 1
	OF = Fn1794(m, y, auM)
	a = m.M
	c = m.StepsLeft
	if OF == 0 {
		goto Fs
	}
	*(*int32)(unsafe.Add(a, uint32(mi))) = OF
	goto cz
Fj:
	if qO == -523986010112 {
		aGE = *(*int32)(unsafe.Add(a, uint32(y)+112))
		aGF = *(*int32)(unsafe.Add(a, uint32(aGE)+uint32(_consts[2])))
		aGG = *(*int32)(unsafe.Add(a, uint32(aGF)+2112))
		*(*int32)(unsafe.Add(a, uint32(mi))) = aGG
		goto cz
	}
	if qO != -532575944704 {
		goto Fo
	}
	aGB = *(*int32)(unsafe.Add(a, uint32(y)+112))
	aGC = *(*int32)(unsafe.Add(a, uint32(aGB)+uint32(_consts[2])))
	aGD = *(*int32)(unsafe.Add(a, uint32(aGC)+1300))
	*(*int32)(unsafe.Add(a, uint32(mi))) = aGD
	goto cz
Fk:
	OD = 1876
	goto Fl
Fp:
	if base.B2i32(bB&2147483648 == 0) == 0 {
		goto cA
	}
	hP = mj
	goto bi
Fq:
	auM = k8
	goto Fr
Fs:
	aGK = *(*int32)(unsafe.Add(a, uint32(y)+1100))
	if aGK < 2 {
		hP = mj
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(y)+1100)) = 0
	ty = y + 1104
	aGL = *(*int32)(unsafe.Add(a, uint32(y)+1104))
	if ty == aGL {
		goto Ft
	}
Fu:
	*(*int64)(unsafe.Add(a, uint32(y)+1120)) = -523986010112
	tA = y + 1128
	aGM = *(*int32)(unsafe.Add(a, uint32(y)+1128))
	if tA == aGM {
		goto Fv
	}
Fw:
	OI = 0
	*(*int32)(unsafe.Add(a, uint32(y)+1140)) = OI
	OJ = OI
	goto Fm
Ft:
	*(*int64)(unsafe.Add(a, uint32(y)+1120)) = -523986010112
	tz = *(*int32)(unsafe.Add(a, uint32(y)+112))
	*(*int32)(unsafe.Add(a, uint32(y)+1104)) = tz + 3936
	OG = *(*int32)(unsafe.Add(a, uint32(tz)+3940))
	*(*int32)(unsafe.Add(a, uint32(y)+1108)) = OG
	*(*int32)(unsafe.Add(a, uint32(OG))) = ty
	*(*int32)(unsafe.Add(a, uint32(tz)+3940)) = ty
	goto Fu
Fv:
	*(*int32)(unsafe.Add(a, uint32(y)+1140)) = 0
	tB = *(*int32)(unsafe.Add(a, uint32(y)+112))
	*(*int32)(unsafe.Add(a, uint32(y)+1128)) = tB + 3816
	OH = *(*int32)(unsafe.Add(a, uint32(tB)+3820))
	*(*int32)(unsafe.Add(a, uint32(y)+1132)) = OH
	*(*int32)(unsafe.Add(a, uint32(OH))) = tA
	*(*int32)(unsafe.Add(a, uint32(tB)+3820)) = tA
	goto Fw
Fg:
	*(*int32)(unsafe.Add(a, uint32(y)+1100)) = 0
	tD = y + 1104
	aGQ = *(*int32)(unsafe.Add(a, uint32(y)+1104))
	if tD == aGQ {
		goto Fx
	}
Fy:
	*(*int64)(unsafe.Add(a, uint32(y)+1120)) = -523986010112
	tF = y + 1128
	aGR = *(*int32)(unsafe.Add(a, uint32(y)+1128))
	if tF == aGR {
		goto Fz
	}
FA:
	*(*int32)(unsafe.Add(a, uint32(y)+1140)) = 0
	goto Fh
Fx:
	*(*int64)(unsafe.Add(a, uint32(y)+1120)) = -523986010112
	tE = *(*int32)(unsafe.Add(a, uint32(y)+112))
	*(*int32)(unsafe.Add(a, uint32(y)+1104)) = tE + 3936
	OL = *(*int32)(unsafe.Add(a, uint32(tE)+3940))
	*(*int32)(unsafe.Add(a, uint32(y)+1108)) = OL
	*(*int32)(unsafe.Add(a, uint32(OL))) = tD
	*(*int32)(unsafe.Add(a, uint32(tE)+3940)) = tD
	goto Fy
Fz:
	*(*int32)(unsafe.Add(a, uint32(y)+1140)) = 0
	tG = *(*int32)(unsafe.Add(a, uint32(y)+112))
	*(*int32)(unsafe.Add(a, uint32(y)+1128)) = tG + 3816
	OM = *(*int32)(unsafe.Add(a, uint32(tG)+3820))
	*(*int32)(unsafe.Add(a, uint32(y)+1132)) = OM
	*(*int32)(unsafe.Add(a, uint32(OM))) = tF
	*(*int32)(unsafe.Add(a, uint32(tG)+3820)) = tF
	goto FA
zP:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	qP = -506806140916
	goto zQ
zR:
	n = d
	o = qP
	goto c
zA:
	aHb = *(*int32)(unsafe.Add(a, uint32(mm)+4))
	aHc = *(*int32)(unsafe.Add(a, uint32(aHb)+68))
	aHd = m.G1
	aHe = *(*int32)(unsafe.Add(a, uint32(aHd+172)))
	if aHc != aHe {
		goto aH
	}
	goto zB
eH:
	if uint64(g5) < 18446743571198377984 {
		goto ai
	}
	hS = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g5)&-1048576)))
	if hS == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(fU)+12)) = hQ
	aHj = int32(*(*uint8)(unsafe.Add(a, uint32(hS)+273)))
	if aHj != 1 {
		goto ai
	}
	aHk = *(*int32)(unsafe.Add(a, uint32(hS)+28))
	if hQ == aHk {
		goto FB
	}
	m.StepsLeft = c - 1
	Fn1413(m, hS, fU+12)
	a = m.M
	c = m.StepsLeft
	goto ai
zC:
	aHi = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g5)&-1048576)))
	if aHi != 0 {
		goto ai
	}
	goto zD
FB:
	*(*int32)(unsafe.Add(a, uint32(hS)+28)) = 0
	goto ai
zs:
	aHy = *(*int32)(unsafe.Add(a, uint32(tJ)+4))
	aHz = *(*int32)(unsafe.Add(a, uint32(aHy)+68))
	aHA = m.G1
	aHB = *(*int32)(unsafe.Add(a, uint32(aHA+172)))
	if aHz != aHB {
		goto aG
	}
	goto zt
ct:
	aHH = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+273)))
	if aHH != 1 {
		goto ah
	}
	aHI = *(*int32)(unsafe.Add(a, uint32(hT&-1048576)))
	if aHI != 0 {
		goto ah
	}
	if OY != 0 {
		goto FC
	}
FD:
	*(*int32)(unsafe.Add(a, uint32(ae)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(ae)+192)) = dZ
	*(*int32)(unsafe.Add(a, uint32(ae)+188)) = hT
	aHK = *(*int32)(unsafe.Add(a, uint32(ae)+172))
	aHL = *(*int32)(unsafe.Add(a, uint32(ae)+184))
	if uint32(aHK) < uint32(aHL) {
		goto ah
	}
	aHM = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+272)))
	if aHM == 0 {
		goto FE
	}
FF:
	cd = *(*int32)(unsafe.Add(a, uint32(ae)+256))
	O3 = *(*int32)(unsafe.Add(a, uint32(cd)+144))
	aHP = *(*int32)(unsafe.Add(a, uint32(O3)))
	aHQ = *(*int32)(unsafe.Add(a, uint32(aHP)+968))
	if aHQ == 3 {
		goto fl
	}
	aHR = *(*int32)(unsafe.Add(a, uint32(cd)+204))
	if aHR != 99 {
		goto fl
	}
	aHS = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd)+208)) = aHS
	aHT = *(*int32)(unsafe.Add(a, uint32(cd)+20))
	tN = aHT - 1
	O4 = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	if uint32(O4) <= uint32(tN) {
		goto FG
	}
	aHU = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	aHV = *(*int32)(unsafe.Add(a, uint32(aHU+tN<<2)))
	*(*int32)(unsafe.Add(a, uint32(cd)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(cd))) = aHV - -1048576
	aHW = *(*int32)(unsafe.Add(a, uint32(O3)))
	tO = *(*int32)(unsafe.Add(a, uint32(aHW)+68))
	aHX = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(tO)+1260)), base.Ui32(int32(1))))
	aHY = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(tO)+1276)), uint32(aHY))
	m.StepsLeft = c - 1
	Fn7353(m, tO)
	a = m.M
	c = m.StepsLeft
fl:
	goto ah
zu:
	OZ = dZ + 1
	if uint32(OZ) < uint32(fW) {
		goto ct
	}
	aHF = *(*int32)(unsafe.Add(a, uint32(ae)+196))
	tK = OZ
	tL = aHF + fW
	goto zv
zw:
	tM = dZ
	goto zx
zy:
	O1 = tL
	goto zz
FC:
	m.StepsLeft = c - 1
	aHJ = Fn1126(m, ae+160, ae+188)
	a = m.M
	c = m.StepsLeft
	if aHJ == 0 {
		goto ar
	}
	goto FD
FE:
	O2 = 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+272)) = uint8(O2)
	aHN = *(*int32)(unsafe.Add(a, uint32(ae)+252))
	aHO = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aHN)+2284)), base.Ui32(O2)))
	goto FF
FG:
	m.StepsLeft = c - 1
	Fn10874(m, tN, O4)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
zg:
	aH5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(aH5)+84))
	O5 = *(*int32)(unsafe.Add(a, uint32(cV)+2328))
	O6 = *(*int32)(unsafe.Add(a, uint32(cV)+2332))
	if uint32(O5) < uint32(O6) {
		goto FH
	}
	tP = O6 << 1
	if 8192 < uint32(tP) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aH7 = *(*int32)(unsafe.Add(a, uint32(cV)+2324))
	O7 = 8
	if uint32(tP) <= uint32(O7) {
		goto FI
	}
	tQ = tP
FJ:
	m.StepsLeft = c - 1
	tR = Fn1064(m, aH7, tQ<<2)
	a = m.M
	c = m.StepsLeft
	if tR == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cV)+2324)) = tR
	*(*int32)(unsafe.Add(a, uint32(cV)+2332)) = tQ
	aH8 = *(*int32)(unsafe.Add(a, uint32(cV)+2328))
	tS = aH8
	O8 = tR
FK:
	*(*int32)(unsafe.Add(a, uint32(cV)+2328)) = tS + 1
	*(*int32)(unsafe.Add(a, uint32(O8+tS<<2))) = mn
	goto zh
FH:
	aH6 = *(*int32)(unsafe.Add(a, uint32(cV)+2324))
	tS = O5
	O8 = aH6
	goto FK
FI:
	tQ = O7
	goto FJ
zi:
	Pc = hU + 32
	goto zj
zk:
	aIi = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	aIj = *(*int32)(unsafe.Add(a, uint32(aIi)+68))
	aIk = *(*int32)(unsafe.Add(a, uint32(fH)))
	if aIj != aIk {
		goto a6
	}
	goto zl
FL:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
zm:
	aIp = *(*int32)(unsafe.Add(a, uint32(mo)+8))
	tT = aIp
	Pi = Ph << 2
FM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aIq = *(*int32)(unsafe.Add(a, uint32(tT)))
	if uint32(Pg-aIq) <= 1048575 {
		goto ag
	}
	Pj = 4
	Pk = Pi - Pj
	if Pk != 0 {
		tT = tT + Pj
		Pi = Pk
		goto FM
	}
	goto zn
zo:
	aIr = *(*int32)(unsafe.Add(a, uint32(mo)+80))
	tU = aIr
	Pm = Pl << 2
FN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aIs = *(*int32)(unsafe.Add(a, uint32(tU)))
	if uint32(Pg-aIs) <= 1048575 {
		goto ag
	}
	Pn = 4
	Po = Pm - Pn
	if Po != 0 {
		tU = tU + Pn
		Pm = Po
		goto FN
	}
	goto zp
zq:
	m.StepsLeft = c - 1
	aIu = Fn1535(m, bG, bG+28)
	a = m.M
	c = m.StepsLeft
	if aIu == 0 {
		goto FL
	}
	goto zr
y4:
	aIE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(aIE)+84))
	Pp = *(*int32)(unsafe.Add(a, uint32(cW)+2328))
	Pq = *(*int32)(unsafe.Add(a, uint32(cW)+2332))
	if uint32(Pp) < uint32(Pq) {
		goto FO
	}
	tV = Pq << 1
	if 8192 < uint32(tV) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aIG = *(*int32)(unsafe.Add(a, uint32(cW)+2324))
	Pr = 8
	if uint32(tV) <= uint32(Pr) {
		goto FP
	}
	tW = tV
FQ:
	m.StepsLeft = c - 1
	tX = Fn1064(m, aIG, tW<<2)
	a = m.M
	c = m.StepsLeft
	if tX == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cW)+2324)) = tX
	*(*int32)(unsafe.Add(a, uint32(cW)+2332)) = tW
	aIH = *(*int32)(unsafe.Add(a, uint32(cW)+2328))
	tY = aIH
	Ps = tX
FR:
	*(*int32)(unsafe.Add(a, uint32(cW)+2328)) = tY + 1
	*(*int32)(unsafe.Add(a, uint32(Ps+tY<<2))) = d1
	goto y5
FO:
	aIF = *(*int32)(unsafe.Add(a, uint32(cW)+2324))
	tY = Pp
	Ps = aIF
	goto FR
FP:
	tW = Pr
	goto FQ
y6:
	Py = hV + 32
	goto y7
y8:
	aIP = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	aIQ = *(*int32)(unsafe.Add(a, uint32(aIP)+68))
	aIR = *(*int32)(unsafe.Add(a, uint32(fH)))
	if aIQ != aIR {
		goto a5
	}
	goto y9
cs:
	aIZ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+273)))
	if aIZ != 1 {
		goto af
	}
	aI0 = *(*int32)(unsafe.Add(a, uint32(d1&-1048576)))
	if aI0 != 0 {
		goto af
	}
	if PA != 0 {
		goto FS
	}
FT:
	*(*int32)(unsafe.Add(a, uint32(af)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(af)+192)) = d3
	*(*int32)(unsafe.Add(a, uint32(af)+188)) = d1
	aI2 = *(*int32)(unsafe.Add(a, uint32(af)+172))
	aI3 = *(*int32)(unsafe.Add(a, uint32(af)+184))
	if uint32(aI2) < uint32(aI3) {
		goto af
	}
	aI4 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+272)))
	if aI4 == 0 {
		goto FU
	}
FV:
	ce = *(*int32)(unsafe.Add(a, uint32(af)+256))
	PF = *(*int32)(unsafe.Add(a, uint32(ce)+144))
	aI7 = *(*int32)(unsafe.Add(a, uint32(PF)))
	aI8 = *(*int32)(unsafe.Add(a, uint32(aI7)+968))
	if aI8 == 3 {
		goto fm
	}
	aI9 = *(*int32)(unsafe.Add(a, uint32(ce)+204))
	if aI9 != 99 {
		goto fm
	}
	aJa = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce)+208)) = aJa
	aJb = *(*int32)(unsafe.Add(a, uint32(ce)+20))
	t2 = aJb - 1
	PG = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if uint32(PG) <= uint32(t2) {
		goto FW
	}
	aJc = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	aJd = *(*int32)(unsafe.Add(a, uint32(aJc+t2<<2)))
	*(*int32)(unsafe.Add(a, uint32(ce)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(ce))) = aJd - -1048576
	aJe = *(*int32)(unsafe.Add(a, uint32(PF)))
	t3 = *(*int32)(unsafe.Add(a, uint32(aJe)+68))
	aJf = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(t3)+1260)), base.Ui32(int32(1))))
	aJg = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t3)+1276)), uint32(aJg))
	m.StepsLeft = c - 1
	Fn7353(m, t3)
	a = m.M
	c = m.StepsLeft
fm:
	goto af
za:
	PB = d3 + 1
	if uint32(PB) < uint32(fX) {
		goto cs
	}
	aIX = *(*int32)(unsafe.Add(a, uint32(af)+196))
	tZ = PB
	t0 = aIX + fX
	goto zb
zc:
	t1 = d3
	goto zd
ze:
	PD = t0
	goto zf
FS:
	m.StepsLeft = c - 1
	aI1 = Fn1126(m, af+160, af+188)
	a = m.M
	c = m.StepsLeft
	if aI1 == 0 {
		goto ar
	}
	goto FT
FU:
	PE = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+272)) = uint8(PE)
	aI5 = *(*int32)(unsafe.Add(a, uint32(af)+252))
	aI6 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aI5)+2284)), base.Ui32(PE)))
	goto FV
FW:
	m.StepsLeft = c - 1
	Fn10874(m, t2, PG)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yR:
	aJo = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(aJo)+84))
	PH = *(*int32)(unsafe.Add(a, uint32(cX)+2328))
	PI = *(*int32)(unsafe.Add(a, uint32(cX)+2332))
	if uint32(PH) < uint32(PI) {
		goto FX
	}
	t4 = PI << 1
	if 8192 < uint32(t4) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aJq = *(*int32)(unsafe.Add(a, uint32(cX)+2324))
	PJ = 8
	if uint32(t4) <= uint32(PJ) {
		goto FY
	}
	t5 = t4
FZ:
	m.StepsLeft = c - 1
	t6 = Fn1064(m, aJq, t5<<2)
	a = m.M
	c = m.StepsLeft
	if t6 == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cX)+2324)) = t6
	*(*int32)(unsafe.Add(a, uint32(cX)+2332)) = t5
	aJr = *(*int32)(unsafe.Add(a, uint32(cX)+2328))
	t7 = aJr
	PK = t6
F0:
	*(*int32)(unsafe.Add(a, uint32(cX)+2328)) = t7 + 1
	*(*int32)(unsafe.Add(a, uint32(PK+t7<<2))) = d4
	goto yS
FX:
	aJp = *(*int32)(unsafe.Add(a, uint32(cX)+2324))
	t7 = PH
	PK = aJp
	goto F0
FY:
	t5 = PJ
	goto FZ
yT:
	aJx = *(*int32)(unsafe.Add(a, uint32(at)+1100))
	if aJx < 2 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(at)+1100)) = 0
	ua = at + 1104
	aJy = *(*int32)(unsafe.Add(a, uint32(at)+1104))
	if ua == aJy {
		goto F1
	}
F2:
	*(*int64)(unsafe.Add(a, uint32(at)+1120)) = -523986010112
	uc = at + 1128
	aJz = *(*int32)(unsafe.Add(a, uint32(at)+1128))
	if uc == aJz {
		goto F3
	}
F4:
	*(*int32)(unsafe.Add(a, uint32(at)+1140)) = 0
	k = l0
	l = l1
	h = l2
	i = l3
	j = d
	goto b
F1:
	*(*int64)(unsafe.Add(a, uint32(at)+1120)) = -523986010112
	ub = *(*int32)(unsafe.Add(a, uint32(at)+112))
	*(*int32)(unsafe.Add(a, uint32(at)+1104)) = ub + 3936
	PO = *(*int32)(unsafe.Add(a, uint32(ub)+3940))
	*(*int32)(unsafe.Add(a, uint32(at)+1108)) = PO
	*(*int32)(unsafe.Add(a, uint32(PO))) = ua
	*(*int32)(unsafe.Add(a, uint32(ub)+3940)) = ua
	goto F2
F3:
	*(*int32)(unsafe.Add(a, uint32(at)+1140)) = 0
	ud = *(*int32)(unsafe.Add(a, uint32(at)+112))
	*(*int32)(unsafe.Add(a, uint32(at)+1128)) = ud + 3816
	PP = *(*int32)(unsafe.Add(a, uint32(ud)+3820))
	*(*int32)(unsafe.Add(a, uint32(at)+1132)) = PP
	*(*int32)(unsafe.Add(a, uint32(PP))) = uc
	*(*int32)(unsafe.Add(a, uint32(ud)+3820)) = uc
	goto F4
yU:
	PQ = hW + 32
	goto yV
yW:
	aJG = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	aJH = *(*int32)(unsafe.Add(a, uint32(aJG)+68))
	aJI = *(*int32)(unsafe.Add(a, uint32(fH)))
	if aJH != aJI {
		goto a4
	}
	goto yX
cr:
	aJQ = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+273)))
	if aJQ != 1 {
		goto cB
	}
	aJR = *(*int32)(unsafe.Add(a, uint32(uf&-1048576)))
	if aJR != 0 {
		goto cB
	}
	if PS != 0 {
		goto F5
	}
F6:
	*(*int32)(unsafe.Add(a, uint32(aF)+196)) = ue
	*(*int32)(unsafe.Add(a, uint32(aF)+192)) = d6
	*(*int32)(unsafe.Add(a, uint32(aF)+188)) = uf
	aJT = *(*int32)(unsafe.Add(a, uint32(aF)+172))
	aJU = *(*int32)(unsafe.Add(a, uint32(aF)+184))
	if uint32(aJT) < uint32(aJU) {
		goto cB
	}
	m.StepsLeft = c - 1
	Fn3388(m, aF, 21)
	a = m.M
	c = m.StepsLeft
cB:
	goto cq
yY:
	PT = d6 + ue
	if uint32(PT) < uint32(fY) {
		goto cr
	}
	aJO = *(*int32)(unsafe.Add(a, uint32(aF)+196))
	ug = PT
	uh = aJO + fY
	goto yZ
y0:
	ui = d6
	goto y1
y2:
	PV = uh
	goto y3
F7:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F5:
	m.StepsLeft = c - 1
	aJS = Fn1126(m, aF+160, aF+188)
	a = m.M
	c = m.StepsLeft
	if aJS == 0 {
		goto F7
	}
	goto F6
yH:
	PX = *(*int32)(unsafe.Add(a, uint32(uk)))
	if PX&128 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	PY = uj + hX<<3
	bqg = *(*int64)(unsafe.Add(a, uint32(PY)))
	P0 = PX
	P1 = PY
	DC = bqg
	goto yI
yJ:
	aJ6 = *(*int32)(unsafe.Add(a, uint32(mp)+4))
	aJ7 = *(*int32)(unsafe.Add(a, uint32(aJ6)+68))
	aJ8 = *(*int32)(unsafe.Add(a, uint32(fH)))
	if aJ7 != aJ8 {
		goto aF
	}
	goto yK
cp:
	aKe = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+273)))
	if aKe != 1 {
		goto cC
	}
	aKf = *(*int32)(unsafe.Add(a, uint32(um&-1048576)))
	if aKf != 0 {
		goto cC
	}
	if P3 != 0 {
		goto F8
	}
F9:
	*(*int32)(unsafe.Add(a, uint32(aG)+196)) = mq
	*(*int32)(unsafe.Add(a, uint32(aG)+192)) = d7
	*(*int32)(unsafe.Add(a, uint32(aG)+188)) = um
	aKh = *(*int32)(unsafe.Add(a, uint32(aG)+172))
	aKi = *(*int32)(unsafe.Add(a, uint32(aG)+184))
	if uint32(aKh) < uint32(aKi) {
		goto cC
	}
	m.StepsLeft = c - 1
	Fn3388(m, aG, 21)
	a = m.M
	c = m.StepsLeft
cC:
	goto co
yL:
	P4 = d7 + mq
	if uint32(P4) < uint32(fZ) {
		goto cp
	}
	aKc = *(*int32)(unsafe.Add(a, uint32(aG)+196))
	un = P4
	uo = aKc + fZ
	goto yM
yN:
	up = d7
	goto yO
yP:
	P6 = uo
	goto yQ
Ga:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F8:
	m.StepsLeft = c - 1
	aKg = Fn1126(m, aG+160, aG+188)
	a = m.M
	c = m.StepsLeft
	if aKg == 0 {
		goto Ga
	}
	goto F9
yu:
	aKn = *(*int32)(unsafe.Add(a, uint32(mr)))
	P9 = P8 + cY<<3
	aqk = *(*int64)(unsafe.Add(a, uint32(P9)))
	if uint64(aqk) < 18446743571198377984 {
		goto aK
	}
	f1 = base.I32_wrap_i64(aqk)
	Qa = f1 & -1048576
	aKo = *(*int32)(unsafe.Add(a, uint32(Qa)))
	if aKo != 0 {
		goto aK
	}
	aKp = *(*int32)(unsafe.Add(a, uint32(Qa)+32))
	aKq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aKp)+8))))
	if aKq == 0 {
		goto aK
	}
	ur = f1 & -1048576
	aKr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ur|int32(uint32(f1)>>6)&16380-192)))))
	if int32(uint32(aKr)>>(uint(int32(uint32(f1)>>3))%32))&1 != 0 {
		goto aK
	}
	Qb = *(*int32)(unsafe.Add(a, uint32(ur)+32))
	aKs = int32(*(*uint8)(unsafe.Add(a, uint32(Qb)+16)))
	if aKs == 1 {
		goto Gb
	}
Gc:
	aKx = *(*int32)(unsafe.Add(a, uint32(Qb)+4))
	aKy = int32(*(*uint8)(unsafe.Add(a, uint32(f1&-4096)+4)))
	aKz = *(*int32)(unsafe.Add(a, uint32(aKy<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, aKx, f1, aKz)
	a = m.M
	c = m.StepsLeft
aK:
	*(*int64)(unsafe.Add(a, uint32(P9))) = g6
	if uint64(g6) < 18446743571198377984 {
		goto ae
	}
	aI = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g6)&-1048576)))
	if aI == 0 {
		goto ae
	}
	ms = 1
	d8 = int32(uint32(aKn)>>21) + cY
	Qc = *(*int32)(unsafe.Add(a, uint32(aI)+188))
	us = aH | ms
	if Qc != us {
		goto cD
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aI)+192))
	if uint32(d8) < uint32(f2) {
		goto Gd
	}
	aKB = *(*int32)(unsafe.Add(a, uint32(aI)+196))
	Qe = aKB + f2
	if uint32(Qe) < uint32(d8) {
		goto cD
	}
	ut = d8 + ms
	uu = Qe
Ge:
	if uint32(d8) < uint32(f2) {
		goto Gf
	}
	uv = f2
Gg:
	*(*int32)(unsafe.Add(a, uint32(aI)+192)) = uv
	if uint32(ut) < uint32(uu) {
		goto Gh
	}
	Qf = ut
Gi:
	*(*int32)(unsafe.Add(a, uint32(aI)+196)) = Qf - uv
Gj:
	goto ae
Gb:
	aKt = *(*int32)(unsafe.Add(a, uint32(ur)+4))
	aKu = *(*int32)(unsafe.Add(a, uint32(aKt)+68))
	aKv = m.G1
	aKw = *(*int32)(unsafe.Add(a, uint32(aKv+172)))
	if aKu != aKw {
		goto aK
	}
	goto Gc
cD:
	aKC = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+273)))
	if aKC != 1 {
		goto cE
	}
	aKD = *(*int32)(unsafe.Add(a, uint32(us&-1048576)))
	if aKD != 0 {
		goto cE
	}
	if Qc != 0 {
		goto Gk
	}
Gl:
	*(*int32)(unsafe.Add(a, uint32(aI)+196)) = ms
	*(*int32)(unsafe.Add(a, uint32(aI)+192)) = d8
	*(*int32)(unsafe.Add(a, uint32(aI)+188)) = us
	aKF = *(*int32)(unsafe.Add(a, uint32(aI)+172))
	aKG = *(*int32)(unsafe.Add(a, uint32(aI)+184))
	if uint32(aKF) < uint32(aKG) {
		goto cE
	}
	m.StepsLeft = c - 1
	Fn3388(m, aI, 21)
	a = m.M
	c = m.StepsLeft
cE:
	goto Gj
Gd:
	Qd = d8 + ms
	if uint32(Qd) < uint32(f2) {
		goto cD
	}
	aKA = *(*int32)(unsafe.Add(a, uint32(aI)+196))
	ut = Qd
	uu = aKA + f2
	goto Ge
Gf:
	uv = d8
	goto Gg
Gh:
	Qf = uu
	goto Gi
Gm:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Gk:
	m.StepsLeft = c - 1
	aKE = Fn1126(m, aI+160, aI+188)
	a = m.M
	c = m.StepsLeft
	if aKE == 0 {
		goto Gm
	}
	goto Gl
yv:
	au = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aKJ = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	Qg = *(*int32)(unsafe.Add(a, uint32(aKJ-8)))
	if Qg != 0 {
		goto cF
	}
	Qh = *(*int32)(unsafe.Add(a, uint32(aH)))
	aKK = int32(*(*uint8)(unsafe.Add(a, uint32(Qh)+9)))
	if aKK&64 == 0 {
		goto cF
	}
	aKL = *(*int32)(unsafe.Add(a, uint32(Qh)))
	mt = *(*int32)(unsafe.Add(a, uint32(aKL)+4))
	aKM = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	mu = *(*int32)(unsafe.Add(a, uint32(aKM+56)))
	aKN = *(*int32)(unsafe.Add(a, uint32(mu)+12))
	if aKN != aH {
		goto Gn
	}
	uw = mt + 1140
fn:
	aKR = *(*int32)(unsafe.Add(a, uint32(uw)+4))
	if aKR == 0 {
		goto fo
	}
cF:
	Qi = 1
	m.StepsLeft = c - 1
	aKS = Fn6989(m, aH, au, Qg+Qi)
	a = m.M
	c = m.StepsLeft
	if aKS != 0 {
		Ql = Qi
		goto Go
	}
	aKT = *(*int32)(unsafe.Add(a, uint32(au)+1100))
	if 2 <= aKT {
		goto Gp
	}
fo:
	Ql = 0
Go:
	if Ql == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	aKW = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	Qm = aKW - 16
	aKX = *(*int32)(unsafe.Add(a, uint32(Qm)+4))
	Qn = Qm
	uB = aKX
	goto yw
Gq:
	uw = mt + 1148
	goto fn
Gn:
	aKO = *(*int32)(unsafe.Add(a, uint32(mu)+32))
	if aKO != 0 {
		goto Gr
	}
Gs:
	aKQ = *(*int32)(unsafe.Add(a, uint32(mu)+84))
	if aH != aKQ {
		goto cF
	}
	uw = mt + 1156
	goto fn
Gr:
	aKP = *(*int32)(unsafe.Add(a, uint32(mu)+36))
	if aH == aKP {
		goto Gq
	}
	goto Gs
Gp:
	*(*int32)(unsafe.Add(a, uint32(au)+1100)) = 0
	ux = au + 1104
	aKU = *(*int32)(unsafe.Add(a, uint32(au)+1104))
	if ux == aKU {
		goto Gt
	}
Gu:
	*(*int64)(unsafe.Add(a, uint32(au)+1120)) = -523986010112
	uz = au + 1128
	aKV = *(*int32)(unsafe.Add(a, uint32(au)+1128))
	if uz == aKV {
		goto Gv
	}
Gw:
	*(*int32)(unsafe.Add(a, uint32(au)+1140)) = 0
	goto fo
Gt:
	*(*int64)(unsafe.Add(a, uint32(au)+1120)) = -523986010112
	uy = *(*int32)(unsafe.Add(a, uint32(au)+112))
	*(*int32)(unsafe.Add(a, uint32(au)+1104)) = uy + 3936
	Qj = *(*int32)(unsafe.Add(a, uint32(uy)+3940))
	*(*int32)(unsafe.Add(a, uint32(au)+1108)) = Qj
	*(*int32)(unsafe.Add(a, uint32(Qj))) = ux
	*(*int32)(unsafe.Add(a, uint32(uy)+3940)) = ux
	goto Gu
Gv:
	*(*int32)(unsafe.Add(a, uint32(au)+1140)) = 0
	uA = *(*int32)(unsafe.Add(a, uint32(au)+112))
	*(*int32)(unsafe.Add(a, uint32(au)+1128)) = uA + 3816
	Qk = *(*int32)(unsafe.Add(a, uint32(uA)+3820))
	*(*int32)(unsafe.Add(a, uint32(au)+1132)) = Qk
	*(*int32)(unsafe.Add(a, uint32(Qk))) = uz
	*(*int32)(unsafe.Add(a, uint32(uA)+3820)) = uz
	goto Gw
yx:
	Qp = f0 ^ -1 + uB
	uC = f0<<3 + 8
Gx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aKY = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aql = *(*int64)(unsafe.Add(a, uint32(aKY+uC)))
	if uint64(aql) < 18446743571198377984 {
		goto aL
	}
	hZ = base.I32_wrap_i64(aql)
	mv = hZ & -1048576
	aKZ = *(*int32)(unsafe.Add(a, uint32(mv)))
	if aKZ != 0 {
		goto aL
	}
	uD = *(*int32)(unsafe.Add(a, uint32(mv)+32))
	aK0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(uD)+8))))
	if aK0 == 0 {
		goto aL
	}
	aK1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mv+int32(uint32(hZ)>>6)&16380-192)))))
	if int32(uint32(aK1)>>(uint(int32(uint32(hZ)>>3))%32))&1 != 0 {
		goto aL
	}
	aK2 = int32(*(*uint8)(unsafe.Add(a, uint32(uD)+16)))
	if aK2 == 1 {
		goto Gy
	}
Gz:
	aK6 = *(*int32)(unsafe.Add(a, uint32(uD)+4))
	aK7 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ&-4096)+4)))
	aK8 = *(*int32)(unsafe.Add(a, uint32(aK7<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, aK6, hZ, aK8)
	a = m.M
	c = m.StepsLeft
aL:
	Qq = Qp - 1
	if Qq != 0 {
		Qp = Qq
		uC = uC + 8
		goto Gx
	}
	aK9 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	Qr = aK9 - 16
	goto yy
Gy:
	aK3 = *(*int32)(unsafe.Add(a, uint32(mv)+4))
	aK4 = *(*int32)(unsafe.Add(a, uint32(aK3)+68))
	aK5 = *(*int32)(unsafe.Add(a, uint32(fH)))
	if aK4 != aK5 {
		goto aL
	}
	goto Gz
yz:
	Qv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aLd = *(*int32)(unsafe.Add(a, uint32(Qv)+112))
	m.StepsLeft = c - 1
	Fn6676(m, aLd+24248, Qv)
	a = m.M
	c = m.StepsLeft
	aLe = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	Qw = aLe - 16
	goto yA
cn:
	aLj = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+273)))
	if aLj != 1 {
		goto cG
	}
	aLk = *(*int32)(unsafe.Add(a, uint32(uF&-1048576)))
	if aLk != 0 {
		goto cG
	}
	if Qx != 0 {
		goto GA
	}
GB:
	*(*int32)(unsafe.Add(a, uint32(aJ)+196)) = mx
	*(*int32)(unsafe.Add(a, uint32(aJ)+192)) = d9
	*(*int32)(unsafe.Add(a, uint32(aJ)+188)) = uF
	aLm = *(*int32)(unsafe.Add(a, uint32(aJ)+172))
	aLn = *(*int32)(unsafe.Add(a, uint32(aJ)+184))
	if uint32(aLm) < uint32(aLn) {
		goto cG
	}
	m.StepsLeft = c - 1
	Fn3388(m, aJ, 21)
	a = m.M
	c = m.StepsLeft
cG:
	goto ae
yB:
	Qy = d9 + mx
	if uint32(Qy) < uint32(f3) {
		goto cn
	}
	aLh = *(*int32)(unsafe.Add(a, uint32(aJ)+196))
	uG = Qy
	uH = aLh + f3
	goto yC
yD:
	uI = d9
	goto yE
yF:
	QA = uH
	goto yG
GC:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
GA:
	m.StepsLeft = c - 1
	aLl = Fn1126(m, aJ+160, aJ+188)
	a = m.M
	c = m.StepsLeft
	if aLl == 0 {
		goto GC
	}
	goto GB
yk:
	av = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if uJ != 0 {
		goto cH
	}
	QC = *(*int32)(unsafe.Add(a, uint32(bn)))
	aLt = int32(*(*uint8)(unsafe.Add(a, uint32(QC)+9)))
	if aLt&64 == 0 {
		goto cH
	}
	aLu = *(*int32)(unsafe.Add(a, uint32(QC)))
	mz = *(*int32)(unsafe.Add(a, uint32(aLu)+4))
	aLv = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	mA = *(*int32)(unsafe.Add(a, uint32(aLv+56)))
	aLw = *(*int32)(unsafe.Add(a, uint32(mA)+12))
	if bn != aLw {
		goto GD
	}
	uK = mz + 1140
fp:
	aLA = *(*int32)(unsafe.Add(a, uint32(uK)+4))
	if aLA == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
cH:
	m.StepsLeft = c - 1
	aLB = Fn6989(m, bn, av, uJ+1)
	a = m.M
	c = m.StepsLeft
	if aLB == 0 {
		goto GE
	}
	aLF = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	QF = aLF - 16
	aLG = *(*int32)(unsafe.Add(a, uint32(QF)+4))
	uP = aLG
	QG = QF
	goto yl
GF:
	uK = mz + 1148
	goto fp
GD:
	aLx = *(*int32)(unsafe.Add(a, uint32(mA)+32))
	if aLx != 0 {
		goto GG
	}
GH:
	aLz = *(*int32)(unsafe.Add(a, uint32(mA)+84))
	if aLz != bn {
		goto cH
	}
	uK = mz + 1156
	goto fp
GG:
	aLy = *(*int32)(unsafe.Add(a, uint32(mA)+36))
	if aLy == bn {
		goto GF
	}
	goto GH
GE:
	aLC = *(*int32)(unsafe.Add(a, uint32(av)+1100))
	if 2 <= aLC {
		goto GI
	}
GJ:
	k = l0
	l = l1
	h = l2
	i = l3
	j = d
	goto b
GI:
	*(*int32)(unsafe.Add(a, uint32(av)+1100)) = 0
	uL = av + 1104
	aLD = *(*int32)(unsafe.Add(a, uint32(av)+1104))
	if uL == aLD {
		goto GK
	}
GL:
	*(*int64)(unsafe.Add(a, uint32(av)+1120)) = -523986010112
	uN = av + 1128
	aLE = *(*int32)(unsafe.Add(a, uint32(av)+1128))
	if uN == aLE {
		goto GM
	}
GN:
	*(*int32)(unsafe.Add(a, uint32(av)+1140)) = 0
	goto GJ
GK:
	*(*int64)(unsafe.Add(a, uint32(av)+1120)) = -523986010112
	uM = *(*int32)(unsafe.Add(a, uint32(av)+112))
	*(*int32)(unsafe.Add(a, uint32(av)+1104)) = uM + 3936
	QD = *(*int32)(unsafe.Add(a, uint32(uM)+3940))
	*(*int32)(unsafe.Add(a, uint32(av)+1108)) = QD
	*(*int32)(unsafe.Add(a, uint32(QD))) = uL
	*(*int32)(unsafe.Add(a, uint32(uM)+3940)) = uL
	goto GL
GM:
	*(*int32)(unsafe.Add(a, uint32(av)+1140)) = 0
	uO = *(*int32)(unsafe.Add(a, uint32(av)+112))
	*(*int32)(unsafe.Add(a, uint32(av)+1128)) = uO + 3816
	QE = *(*int32)(unsafe.Add(a, uint32(uO)+3820))
	*(*int32)(unsafe.Add(a, uint32(av)+1132)) = QE
	*(*int32)(unsafe.Add(a, uint32(QE))) = uN
	*(*int32)(unsafe.Add(a, uint32(uO)+3820)) = uN
	goto GN
ym:
	QH = cZ ^ -1 + uP
	uR = cZ<<3 + 8
GO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aLH = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	aqm = *(*int64)(unsafe.Add(a, uint32(aLH+uR)))
	if uint64(aqm) < 18446743571198377984 {
		goto aM
	}
	h0 = base.I32_wrap_i64(aqm)
	mB = h0 & -1048576
	aLI = *(*int32)(unsafe.Add(a, uint32(mB)))
	if aLI != 0 {
		goto aM
	}
	uS = *(*int32)(unsafe.Add(a, uint32(mB)+32))
	aLJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(uS)+8))))
	if aLJ == 0 {
		goto aM
	}
	aLK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mB+int32(uint32(h0)>>6)&16380-192)))))
	if int32(uint32(aLK)>>(uint(int32(uint32(h0)>>3))%32))&1 != 0 {
		goto aM
	}
	aLL = int32(*(*uint8)(unsafe.Add(a, uint32(uS)+16)))
	if aLL == 1 {
		goto GP
	}
GQ:
	aLP = *(*int32)(unsafe.Add(a, uint32(uS)+4))
	aLQ = int32(*(*uint8)(unsafe.Add(a, uint32(h0&-4096)+4)))
	aLR = *(*int32)(unsafe.Add(a, uint32(aLQ<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, aLP, h0, aLR)
	a = m.M
	c = m.StepsLeft
aM:
	QI = QH - 1
	if QI != 0 {
		QH = QI
		uR = uR + 8
		goto GO
	}
	aLS = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	QJ = aLS - 16
	goto yn
GP:
	aLM = *(*int32)(unsafe.Add(a, uint32(mB)+4))
	aLN = *(*int32)(unsafe.Add(a, uint32(aLM)+68))
	aLO = *(*int32)(unsafe.Add(a, uint32(fH)))
	if aLN != aLO {
		goto aM
	}
	goto GQ
cm:
	aLY = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+273)))
	if aLY != 1 {
		goto cI
	}
	aLZ = *(*int32)(unsafe.Add(a, uint32(uT&-1048576)))
	if aLZ != 0 {
		goto cI
	}
	if QN != 0 {
		goto GR
	}
GS:
	*(*int32)(unsafe.Add(a, uint32(aK)+196)) = mC
	*(*int32)(unsafe.Add(a, uint32(aK)+192)) = ea
	*(*int32)(unsafe.Add(a, uint32(aK)+188)) = uT
	aL1 = *(*int32)(unsafe.Add(a, uint32(aK)+172))
	aL2 = *(*int32)(unsafe.Add(a, uint32(aK)+184))
	if uint32(aL1) < uint32(aL2) {
		goto cI
	}
	m.StepsLeft = c - 1
	Fn3388(m, aK, 21)
	a = m.M
	c = m.StepsLeft
cI:
	goto cl
yo:
	QO = ea + mC
	if uint32(QO) < uint32(f4) {
		goto cm
	}
	aLW = *(*int32)(unsafe.Add(a, uint32(aK)+196))
	uU = QO
	uV = aLW + f4
	goto yp
yq:
	uW = ea
	goto yr
ys:
	QQ = uV
	goto yt
GT:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
GR:
	m.StepsLeft = c - 1
	aL0 = Fn1126(m, aK+160, aK+188)
	a = m.M
	c = m.StepsLeft
	if aL0 == 0 {
		goto GT
	}
	goto GS
yi:
	aqr = aqq
	goto yj
xY:
	QX = 1
	goto xZ
x5:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
x0:
	goto aE
x1:
	Q0 = 25494080
	goto x2
x3:
	Q1 = 25493792
	goto x4
eF:
	Rc = b + 6
	if uint32(g) <= uint32(Rc) {
		b = Rc
		f = 465
		goto a
	}
	aMR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	b = b + 8
	f = aMR
	goto a
yh:
	switch aMd {
	case 0, 1, 2, 3, 4, 5, 8:
		goto GU
	case 6, 7, 11:
		goto GV
	case 9, 10:
		goto GW
	case 12, 13, 14:
		goto bV
	default:
		qQ = -523986010112
	}
cJ:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = qQ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	aMP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	m.StepsLeft = c - 1
	aMQ = Fn6197(m, aMP, d+68, aqs, d+16, d+4)
	a = m.M
	c = m.StepsLeft
	goto eF
x6:
	Rb = Q3
	goto yg
x7:
	Q5 = 1
	goto x8
ye:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
x9:
	Ra = 1
	goto yf
ya:
	Q8 = 25494080
	goto yb
yc:
	Q9 = 25493792
	goto yd
GU:
	qQ = DF&4294967295 | -541165879296
	goto cJ
GW:
	qQ = DF&4294967295 | -493921239040
	goto cJ
GV:
	qQ = DF
	goto cJ
xH:
	Rg = 1
	goto xI
xO:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
xJ:
	goto aD
xK:
	Rj = 25494080
	goto xL
xM:
	Rk = 25493792
	goto xN
xP:
	Ro = 1
	goto xQ
xW:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
xR:
	Rt = 1
	goto xX
xS:
	Rr = 25494080
	goto xT
xU:
	Rs = 25493792
	goto xV
xa:
	Ry = 1
	goto xb
xh:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
xc:
	goto aC
xd:
	RB = 25494080
	goto xe
xf:
	RC = 25493792
	goto xg
xi:
	RM = RE
	goto xs
xj:
	RG = 1
	goto xk
xq:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
xl:
	RL = 1
	goto xr
xm:
	RJ = 25494080
	goto xn
xo:
	RK = 25493792
	goto xp
cK:
	if u4 == 0 {
		goto dz
	}
	aqJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if uint32(g) <= uint32(b+6) {
		Gc = l0
		Gd = l1
		Ds = l2
		Dt = l3
		qK = d
		Ge = aqJ
		Du = 1
		goto bW
	}
	aOk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	b = b + 8
	f = aOk
	p = aqJ
	goto a
eE:
	u4 = RZ
	goto cK
o:
	RZ = 1
	goto eE
xx:
	aOj = *(*int32)(unsafe.Add(a, uint32(F+40)))
	bqv = int64(*(*int8)(unsafe.Add(a, uint32(aOj+bH))))
	*(*int64)(unsafe.Add(a, uint32(bI))) = bqv&4294967295 | -541165879296
	goto o
xG:
	aOi = *(*int32)(unsafe.Add(a, uint32(F+40)))
	RS = int32(*(*uint16)(unsafe.Add(a, uint32(aOi+bH<<1))))
	RT = RS << 16 & -2147483648
	gb = RS & 32767
	if gb != 0 {
		goto GX
	}
	RY = RT
GY:
	aqH = base.I64_extend_i32_u(RY) << 32
	auO = base.F64_reinterpret_i64(aqH)
	if base.F64_ne(auO, auO) != 0 {
		goto GZ
	}
	aqI = aqH
G0:
	*(*int64)(unsafe.Add(a, uint32(bI))) = aqI
	goto o
xF:
	aOh = *(*int32)(unsafe.Add(a, uint32(F+40)))
	bqu = int64(*(*uint8)(unsafe.Add(a, uint32(aOh+bH))))
	*(*int64)(unsafe.Add(a, uint32(bI))) = bqu | -541165879296
	goto o
xE:
	aOg = *(*int32)(unsafe.Add(a, uint32(F+40)))
	Gj = *(*float64)(unsafe.Add(a, uint32(aOg+bH<<3)))
	if base.F64_ne(Gj, Gj) != 0 {
		goto G1
	}
	auN = Gj
G2:
	*(*float64)(unsafe.Add(a, uint32(bI))) = auN
	goto o
xD:
	aOf = *(*int32)(unsafe.Add(a, uint32(F+40)))
	GL = *(*float32)(unsafe.Add(a, uint32(aOf+bH<<2)))
	if base.F32_eq(GL, GL) != 0 {
		goto G3
	}
	*(*float64)(unsafe.Add(a, uint32(bI))) = math.Float64frombits(uint64(0x7ff8000000000000))
	goto o
xC:
	aOe = *(*int32)(unsafe.Add(a, uint32(F+40)))
	u3 = *(*int32)(unsafe.Add(a, uint32(aOe+bH<<2)))
	if u3 < 0 {
		goto G4
	}
	aqG = base.I64_extend_i32_u(u3) | -541165879296
G5:
	*(*int64)(unsafe.Add(a, uint32(bI))) = aqG
	goto o
xB:
	aOd = *(*int32)(unsafe.Add(a, uint32(F+40)))
	bqt = int64(*(*uint32)(unsafe.Add(a, uint32(aOd+bH<<2))))
	*(*int64)(unsafe.Add(a, uint32(bI))) = bqt | -541165879296
	goto o
xA:
	aOc = *(*int32)(unsafe.Add(a, uint32(F+40)))
	RR = 1
	bqs = int64(*(*uint16)(unsafe.Add(a, uint32(aOc+bH<<(uint(RR)%32)))))
	*(*int64)(unsafe.Add(a, uint32(bI))) = bqs | -541165879296
	u4 = RR
	goto cK
xz:
	aOb = *(*int32)(unsafe.Add(a, uint32(F+40)))
	RQ = 1
	bqr = int64(*(*int16)(unsafe.Add(a, uint32(aOb+bH<<(uint(RQ)%32)))))
	*(*int64)(unsafe.Add(a, uint32(bI))) = bqr&4294967295 | -541165879296
	u4 = RQ
	goto cK
xy:
	aOa = *(*int32)(unsafe.Add(a, uint32(F+40)))
	bqq = int64(*(*uint8)(unsafe.Add(a, uint32(aOa+bH))))
	*(*int64)(unsafe.Add(a, uint32(bI))) = bqq | -541165879296
	goto o
xt:
	RO = 25494080
	goto xu
xv:
	RP = 25493792
	goto xw
G4:
	aqG = base.I64_reinterpret_f64(base.F64_convert_i32_u(u3))
	goto G5
G3:
	*(*float64)(unsafe.Add(a, uint32(bI))) = base.F64_promote_f32(GL)
	goto o
G1:
	auN = math.Float64frombits(uint64(0x7ff8000000000000))
	goto G2
GX:
	RU = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(gb)))%32)) | int64(RT))
	if uint32(gb) <= 1023 {
		goto G6
	}
	RW = RU
	RX = gb
G7:
	RY = RW + RX<<10
	goto GY
G6:
	RV = base.I32_clz(gb) - 21
	RW = RU - RV<<20
	RX = gb << (uint(RV) % 32)
	goto G7
GZ:
	aqI = 9221120237041090560
	goto G0
w2:
	if R7 == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	R9 = R8 << 3
	bqw = *(*int64)(unsafe.Add(a, uint32(q+R9)))
	bqx = *(*int64)(unsafe.Add(a, uint32(R9+e)))
	aqK = -523986010112
	aqL = bqw | bqx
	mE = b + 4
	goto w3
w4:
	h8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if h8 != 0 {
		goto G8
	}
G9:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	bM = gc
	bN = mH
	bO = u7
	bP = u6
	goto h
G8:
	Sf = 0
	u8 = *(*int32)(unsafe.Add(a, uint32(h8)+84))
	aOx = int32(*(*uint8)(unsafe.Add(a, uint32(u8)+1304)))
	aOy = 1
	*(*uint8)(unsafe.Add(a, uint32(u8)+1304)) = uint8(aOy)
	m.StepsLeft = c - 1
	Fn1069(m, h8, 135, Sf)
	a = m.M
	c = m.StepsLeft
	Sg = *(*int32)(unsafe.Add(a, uint32(h8)+1100))
	if base.B2i32(Sg < 2)|base.B2i32(Sg == 3) == Sf {
		goto Ha
	}
Hb:
	*(*uint8)(unsafe.Add(a, uint32(u8)+1304)) = uint8(aOx)
	goto G9
Ha:
	*(*int32)(unsafe.Add(a, uint32(h8)+1100)) = 4
	goto Hb
w5:
	mI = gd
	Si = 2
	goto w6
w7:
	aOA = *(*int32)(unsafe.Add(a, 8))
	Sm = aOA
	Sn = 0
	goto w8
w9:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = So
	bM = gc
	bN = mH
	bO = u7
	bP = u6
	goto h
w0:
	ic = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ic != 0 {
		goto Hc
	}
Hd:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	bM = ge
	bN = mL
	bO = vc
	bP = vb
	goto h
Hc:
	SC = 0
	vd = *(*int32)(unsafe.Add(a, uint32(ic)+84))
	aOP = int32(*(*uint8)(unsafe.Add(a, uint32(vd)+1304)))
	aOQ = 1
	*(*uint8)(unsafe.Add(a, uint32(vd)+1304)) = uint8(aOQ)
	m.StepsLeft = c - 1
	Fn1069(m, ic, 135, SC)
	a = m.M
	c = m.StepsLeft
	SD = *(*int32)(unsafe.Add(a, uint32(ic)+1100))
	if base.B2i32(SD < 2)|base.B2i32(SD == 3) == SC {
		goto He
	}
Hf:
	*(*uint8)(unsafe.Add(a, uint32(vd)+1304)) = uint8(aOP)
	goto Hd
He:
	*(*int32)(unsafe.Add(a, uint32(ic)+1100)) = 4
	goto Hf
wW:
	SN = b + 13
	goto wX
wY:
	SO = SL
	goto wZ
wT:
	SR = SQ
	goto wU
wR:
	aPd = int32(*(*uint8)(unsafe.Add(a, uint32(ST))))
	if aPd&128 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	bqF = *(*int64)(unsafe.Add(a, uint32(vj+mQ<<3)))
	DG = bqF
	goto wS
wP:
	DH = -523986010112
	goto wQ
wO:
	n = d
	o = -515396075519
	goto c
wM:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	mS = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	vo = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aP1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	vp = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(vp-8))) = 4294967296
	Td = 12
	id = vp - Td
	*(*int32)(unsafe.Add(a, uint32(id))) = aP1 + 48
	*(*int32)(unsafe.Add(a, uint32(vo))) = id
	Te = 16
	Tf = vp - Te
	*(*int32)(unsafe.Add(a, uint32(Tf))) = Td
	aP2 = *(*int32)(unsafe.Add(a, uint32(mS)+132))
	*(*int32)(unsafe.Add(a, uint32(aP2)+36)) = id
	Tg = *(*int32)(unsafe.Add(a, uint32(mS)+112))
	Th = *(*int32)(unsafe.Add(a, uint32(Tg)+60))
	*(*int32)(unsafe.Add(a, uint32(Tg)+60)) = Tf
	Ti = mS + 112
	aP3 = int32(*(*uint8)(unsafe.Add(a, uint32(mR))))
	if aP3&Te != 0 {
		Tk = mR
		goto fq
	}
	m.StepsLeft = c - 1
	Tj = Fn5955(m, mR, mS)
	a = m.M
	c = m.StepsLeft
	if Tj != 0 {
		Tk = Tj
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	bM = id
	bN = vo
	bO = Ti
	bP = Th
	goto h
fq:
	*(*int64)(unsafe.Add(a, uint32(Tb))) = -489626271744
	*(*int64)(unsafe.Add(a, uint32(Tc))) = base.I64_extend_i32_u(Tk)
	aP4 = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = aP4
	aP5 = *(*int32)(unsafe.Add(a, uint32(Ti)))
	*(*int32)(unsafe.Add(a, uint32(aP5)+60)) = Th
	goto wN
wK:
	aP8 = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	ie = *(*int32)(unsafe.Add(a, uint32(e+aP8<<3)))
	aP9 = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	if uint32(gf) < uint32(aP9) {
		goto wl
	}
	goto wL
wG:
	To = b + 5
	goto wH
wI:
	Tp = Tm
	goto wJ
wD:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	mV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	vq = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aQg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	vr = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(vr-8))) = 4294967296
	Tv = 12
	ig = vr - Tv
	*(*int32)(unsafe.Add(a, uint32(ig))) = aQg + 48
	*(*int32)(unsafe.Add(a, uint32(vq))) = ig
	Tw = 16
	Tx = vr - Tw
	*(*int32)(unsafe.Add(a, uint32(Tx))) = Tv
	aQh = *(*int32)(unsafe.Add(a, uint32(mV)+132))
	*(*int32)(unsafe.Add(a, uint32(aQh)+36)) = ig
	Ty = *(*int32)(unsafe.Add(a, uint32(mV)+112))
	Tz = *(*int32)(unsafe.Add(a, uint32(Ty)+60))
	*(*int32)(unsafe.Add(a, uint32(Ty)+60)) = Tx
	TA = mV + 112
	aQi = int32(*(*uint8)(unsafe.Add(a, uint32(mU))))
	if aQi&Tw != 0 {
		TC = mU
		goto fr
	}
	m.StepsLeft = c - 1
	TB = Fn5955(m, mU, mV)
	a = m.M
	c = m.StepsLeft
	if TB != 0 {
		TC = TB
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	bM = ig
	bN = vq
	bO = TA
	bP = Tz
	goto h
fr:
	*(*int64)(unsafe.Add(a, uint32(Tt))) = -489626271744
	*(*int64)(unsafe.Add(a, uint32(Tu))) = base.I64_extend_i32_u(TC)
	aQj = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(vq))) = aQj
	aQk = *(*int32)(unsafe.Add(a, uint32(TA)))
	*(*int32)(unsafe.Add(a, uint32(aQk)+60)) = Tz
	goto wE
wB:
	aQn = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	cf = *(*int32)(unsafe.Add(a, uint32(e+aQn<<3)))
	TE = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if uint32(ed) < uint32(TE) {
		goto v2
	}
	goto wC
wx:
	TF = b + 5
	goto wy
wz:
	TG = TD
	goto wA
wm:
	ee = TH
	mX = gf
	goto eA
wt:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	vw = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aQA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	vx = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(vx-8))) = 4294967296
	TM = 12
	ih = vx - TM
	*(*int32)(unsafe.Add(a, uint32(ih))) = aQA + 48
	*(*int32)(unsafe.Add(a, uint32(vw))) = ih
	TN = vx - 16
	*(*int32)(unsafe.Add(a, uint32(TN))) = TM
	aQB = *(*int32)(unsafe.Add(a, uint32(c7)+132))
	*(*int32)(unsafe.Add(a, uint32(aQB)+36)) = ih
	TO = *(*int32)(unsafe.Add(a, uint32(c7)+112))
	TP = *(*int32)(unsafe.Add(a, uint32(TO)+60))
	*(*int32)(unsafe.Add(a, uint32(TO)+60)) = TN
	if uint32(ef&65535) <= 255 {
		goto Hg
	}
	ii = *(*int32)(unsafe.Add(a, uint32(c7)+84))
	aQF = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+1312)))
	if aQF != 0 {
		goto Hh
	}
	m.StepsLeft = c - 1
	aQK = Fn3396(m, c7, 44)
	a = m.M
	c = m.StepsLeft
	c8 = aQK
cL:
	if c8 == 0 {
		goto Hi
	}
	aQL = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c8))), uint32(aQL))
	*(*uint16)(unsafe.Add(a, uint32(c8)+8)) = uint16(ef)
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = 1
	mY = c8
fs:
	if mY == 0 {
		goto Hj
	}
	aQM = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(vw))) = aQM
	aQN = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(aQN)+60)) = TP
	TT = mY
	TU = ef
	goto wv
wn:
	TK = 0
	m.StepsLeft = c - 1
	aQr = Fn5955(m, ee, TK)
	a = m.M
	c = m.StepsLeft
	if aQr == TK {
		ef = lt
		goto ws
	}
	aQs = *(*int32)(unsafe.Add(a, uint32(ee)))
	vs = aQs
	goto wo
wp:
	vt = ee + 8
	goto wq
wr:
	aQu = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aQv = int32(*(*uint8)(unsafe.Add(a, uint32(vt+mX))))
	TL = aQu + 112
	vv = aQv
	goto wu
Hg:
	aQC = *(*int32)(unsafe.Add(a, uint32(c7)+112))
	aQD = *(*int32)(unsafe.Add(a, uint32(aQC)+uint32(_consts[17])))
	aQE = *(*int32)(unsafe.Add(a, uint32(aQD+ef&255<<2)+uint32(_consts[18])))
	mY = aQE
	goto fs
Hh:
	vy = ii + 1448
	ij = *(*int32)(unsafe.Add(a, uint32(c7)+80))
	aQG = *(*int32)(unsafe.Add(a, uint32(ij)+4))
	vz = *(*int32)(unsafe.Add(a, uint32(ij)))
	TQ = vz + 24
	if !(uint32(TQ) <= uint32(aQG)) {
		m.StepsLeft = c - 1
		aQJ = Fn3395(m, c7, 2, 44, 16, vy)
		a = m.M
		c = m.StepsLeft
		c8 = aQJ
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = TQ
	*(*int32)(unsafe.Add(a, uint32(vz))) = vy | 2
	aQH = *(*int32)(unsafe.Add(a, uint32(ii)+1464))
	TR = aQH + 1
	*(*int32)(unsafe.Add(a, uint32(ii)+1464)) = TR
	TS = vz + 8
	if TR != 200 {
		c8 = TS
		goto cL
	}
	aQI = *(*int32)(unsafe.Add(a, uint32(ij)+156))
	*(*int32)(unsafe.Add(a, uint32(ii)+1456)) = aQI
	*(*int32)(unsafe.Add(a, uint32(ij)+156)) = vy
	c8 = TS
	goto cL
Hi:
	mY = 0
	goto fs
Hj:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	bM = ih
	bN = vw
	bO = vu
	bP = TP
	goto h
ez:
	if uint32(g) <= uint32(b+3) {
		n = d
		o = DI
		goto c
	}
	aQ0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aQ0
	rq = TZ
	p = DI
	goto a
Hk:
	aQT = int32(*(*uint8)(unsafe.Add(a, uint32(ik))))
	if aQT&16 != 0 {
		mZ = gg
		eg = ik
		goto ft
	}
	TV = *(*int32)(unsafe.Add(a, uint32(ik)+8))
	TW = *(*int32)(unsafe.Add(a, uint32(TV)+4))
	if uint32(gg) < uint32(TW) {
		goto Hl
	}
	aQU = *(*int32)(unsafe.Add(a, uint32(ik)+12))
	mZ = gg - TW
	eg = aQU
ft:
	TX = *(*int32)(unsafe.Add(a, uint32(eg)))
	if TX&16 == 0 {
		goto Hm
	}
	vB = TX
Hn:
	aQX = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	if vB&64 != 0 {
		goto Ho
	}
	vC = aQX
Hp:
	if vB&1024 != 0 {
		goto Hq
	}
	aQZ = int32(*(*uint16)(unsafe.Add(a, uint32(vC+mZ<<1))))
	m0 = aQZ
fu:
	TZ = m0
	DI = base.I64_extend_i32_u(m0)&65535 | -541165879296
	goto ez
wj:
	aQR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ik = *(*int32)(unsafe.Add(a, uint32(e+aQR<<3)))
	aQS = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	if uint32(gg) < uint32(aQS) {
		goto Hk
	}
	goto wk
Hl:
	mZ = gg
	eg = TV
	goto ft
Hm:
	TY = 0
	m.StepsLeft = c - 1
	aQV = Fn5955(m, eg, TY)
	a = m.M
	c = m.StepsLeft
	if aQV == TY {
		m0 = rq
		goto fu
	}
	aQW = *(*int32)(unsafe.Add(a, uint32(eg)))
	vB = aQW
	goto Hn
Ho:
	vC = eg + 8
	goto Hp
Hq:
	aQY = int32(*(*uint8)(unsafe.Add(a, uint32(mZ+vC))))
	m0 = aQY
	goto fu
v3:
	T4 = 0
	m.StepsLeft = c - 1
	aQ3 = Fn5955(m, eh, T4)
	a = m.M
	c = m.StepsLeft
	if aQ3 == T4 {
		ej = ls
		goto aB
	}
	aQ4 = *(*int32)(unsafe.Add(a, uint32(eh)))
	vD = aQ4
	goto v4
v5:
	vE = eh + 8
	goto v6
v7:
	aQ6 = int32(*(*uint8)(unsafe.Add(a, uint32(vE+m1))))
	vF = aQ6
	goto v8
v9:
	ej = m2
	goto aB
wa:
	ej = m2
	goto aB
wb:
	ei = T5
	m3 = il
	goto ey
wc:
	T8 = 0
	m.StepsLeft = c - 1
	aRa = Fn5955(m, ei, T8)
	a = m.M
	c = m.StepsLeft
	if aRa == T8 {
		ej = ls
		goto aB
	}
	aRb = *(*int32)(unsafe.Add(a, uint32(ei)))
	vG = aRb
	goto wd
we:
	vH = ei + 8
	goto wf
wg:
	aRd = int32(*(*uint8)(unsafe.Add(a, uint32(vH+m3))))
	vI = aRd
	goto wh
wi:
	ej = m2
	goto aB
v0:
	DL = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(DK)))
	goto v1
vU:
	auP = base.F64_reinterpret_i64(DM)
	goto vV
vW:
	auQ = base.F64_reinterpret_i64(DN)
	goto vX
vY:
	auR = math.Float64frombits(uint64(0x7ff8000000000000))
	goto vZ
vO:
	auS = base.F64_reinterpret_i64(DO)
	goto vP
vQ:
	auT = base.F64_reinterpret_i64(DP)
	goto vR
vS:
	auU = math.Float64frombits(uint64(0x7ff8000000000000))
	goto vT
vI:
	auV = base.F64_reinterpret_i64(DQ)
	goto vJ
vK:
	auW = base.F64_reinterpret_i64(DR)
	goto vL
vM:
	auX = math.Float64frombits(uint64(0x7ff8000000000000))
	goto vN
vC:
	k9 = base.F64_reinterpret_i64(DS)
	goto vD
vE:
	q5 = base.F64_reinterpret_i64(DT)
	goto vF
vG:
	auY = float64(0)
	if base.F64_lt(k9, auY)|base.F64_gt(k9, auY) == 0 {
		goto vH
	}
	if base.I64_reinterpret_f64(q5)^base.I64_reinterpret_f64(k9) < 0 {
		goto Hr
	}
	auZ = math.Float64frombits(uint64(0x7ff0000000000000))
Hs:
	Go = auZ
	goto ev
Hr:
	auZ = math.Float64frombits(uint64(0xfff0000000000000))
	goto Hs
vy:
	cJ = base.F64_reinterpret_i64(DU)
	goto vz
vA:
	aRQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Up = aRQ << 3
	brb = *(*int64)(unsafe.Add(a, uint32(q+Up)))
	brc = *(*int64)(unsafe.Add(a, uint32(Up+e)))
	DV = brb | brc
	if uint64(DV) < 18446743528248705024 {
		goto Ht
	}
	cK = base.F64_convert_i32_s(base.I32_wrap_i64(DV))
Hu:
	arg = 9223372036854775807
	arh = 9218868437227405311
	au0 = float64(-9.223372036854776e+18)
	im = 0
	au1 = float64(9.223372036854775e+18)
	if base.B2i32(uint64(arh) < uint64(base.I64_reinterpret_f64(cK)&arg))|base.B2i32(base.F64_ge(cK, au0) == im)|(base.B2i32(base.F64_le(cK, au1) == im)|base.F64_ne(cK, base.F64_trunc(cK)))|(base.B2i32(base.F64_ge(cJ, au0) == im)|base.B2i32(uint64(arh) < uint64(base.I64_reinterpret_f64(cJ)&arg))|(base.B2i32(base.F64_le(cJ, au1) == im)|base.F64_ne(cJ, base.F64_trunc(cJ)))) == im {
		goto Hv
	}
	m.StepsLeft = c - 1
	Gp = Fn578(m, cK, cJ)
	a = m.M
	c = m.StepsLeft
	if base.F64_eq(Gp, Gp) != 0 {
		q6 = Gp
		goto ci
	}
	goto vB
Ht:
	cK = base.F64_reinterpret_i64(DV)
	goto Hu
Hv:
	ari = base.I64_trunc_sat_f64_s(cJ)
	if ari == -1 {
		goto Hw
	}
	arj = base.I64_rem_s(base.I64_trunc_sat_f64_s(cK), ari)
	if arj != 0 {
		q6 = base.F64_convert_i64_s(arj)
		goto ci
	}
Hw:
	q6 = base.F64_copysign(float64(0), cK)
	goto ci
vs:
	au2 = base.F64_reinterpret_i64(DW)
	goto vt
vu:
	au3 = base.F64_reinterpret_i64(DX)
	goto vv
vw:
	au4 = math.Float64frombits(uint64(0x7ff8000000000000))
	goto vx
vq:
	aSk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	arM = int64(*(*int32)(unsafe.Add(a, uint32(e+aSk<<3))))
	if arM < 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	kJ = arM
	qU = 1
	qV = arL >> 32
Hx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if kJ == 0 {
		arP = qU
		goto fv
	}
	if base.B2i32(kJ&1 == 0) == 0 {
		goto Hy
	}
	D1 = qU
Hz:
	if kJ == 1 {
		arP = D1
		goto fv
	}
	arO = qV * qV
	if uint64(arO) <= 2147483647 {
		kJ = int64(uint64(kJ) >> 1)
		qU = D1
		qV = arO
		goto Hx
	}
	k = l0
	l = l1
	h = l2
	i = l3
	j = d
	goto b
HA:
	D2 = arP&4294967295 | -541165879296
	goto vr
fv:
	goto HA
Hy:
	arN = qU * qV
	if 2147483647 < arN {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	D1 = arN
	goto Hz
vo:
	D3 = base.I64_reinterpret_f64(base.F64_convert_i32_u(vJ))
	goto vp
vm:
	Gr = base.F64_reinterpret_i64(D4)
	goto vn
vl:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	UL = 0
	*(*int32)(unsafe.Add(a, uint32(vN))) = UL
	*(*int32)(unsafe.Add(a, uint32(vM))) = UL
	aS4 = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(vK))) = aS4
	aS5 = *(*int32)(unsafe.Add(a, uint32(m4)+112))
	*(*int32)(unsafe.Add(a, uint32(aS5)+60)) = UG
	n = d
	o = -506806140916
	goto c
ve:
	aTd = base.I32_wrap_i64(int64(base.Ui64(int64(25937575936))>>(uint(base.I64_extend_i32_u(vO))%64))) & base.B2i32(uint32(vO) < 35)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aTd)
	goto i
am:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	VQ = 0
	*(*int32)(unsafe.Add(a, uint32(da))) = VQ
	*(*int32)(unsafe.Add(a, uint32(c9))) = VQ
	aTZ = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(vP))) = aTZ
	aT0 = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	*(*int32)(unsafe.Add(a, uint32(aT0)+60)) = UQ
	n = d
	o = -506806140916
	goto c
HB:
	Vx = 16
	v6 = *(*int32)(unsafe.Add(a, uint32(c9)))
	aTO = int32(*(*uint8)(unsafe.Add(a, uint32(v6))))
	if aTO&Vx != 0 {
		ch = v6
		goto fw
	}
	m.StepsLeft = c - 1
	Vy = Fn5955(m, v6, aL)
	a = m.M
	c = m.StepsLeft
	if Vy != 0 {
		ch = Vy
		goto fw
	}
	wf = 0
fx:
	if wf != 0 {
		goto i
	}
	goto am
vi:
	nd = *(*int32)(unsafe.Add(a, uint32(da)))
	ne = *(*int32)(unsafe.Add(a, uint32(c9)))
	if nd == ne {
		goto HC
	}
	aTL = int32(*(*uint8)(unsafe.Add(a, uint32(nd))))
	if aTL&16 != 0 {
		Vt = nd
		goto fy
	}
	m.StepsLeft = c - 1
	Vs = Fn5955(m, nd, aL)
	a = m.M
	c = m.StepsLeft
	if Vs != 0 {
		Vt = Vs
		goto fy
	}
	v5 = 0
fz:
	if v5 == 0 {
		goto am
	}
	goto i
vj:
	nb = *(*int32)(unsafe.Add(a, uint32(da)))
	nc = *(*int32)(unsafe.Add(a, uint32(c9)))
	if nb != nc {
		goto HD
	}
	Vr = 1
HE:
	*(*uint8)(unsafe.Add(a, uint32(d+16))) = uint8(Vr)
	v4 = 1
fA:
	if v4 != 0 {
		goto i
	}
	goto am
vk:
	m9 = *(*int32)(unsafe.Add(a, uint32(c9)))
	na = *(*int32)(unsafe.Add(a, uint32(da)))
	if m9 != na {
		goto HF
	}
	Vm = 1
HG:
	*(*uint8)(unsafe.Add(a, uint32(d+16))) = uint8(Vm)
	v3 = 1
fB:
	if v3 != 0 {
		goto i
	}
	goto am
vh:
	m7 = *(*int32)(unsafe.Add(a, uint32(c9)))
	m8 = *(*int32)(unsafe.Add(a, uint32(da)))
	if m7 == m8 {
		goto HH
	}
	aTC = int32(*(*uint8)(unsafe.Add(a, uint32(m7))))
	if aTC&16 != 0 {
		Ve = m7
		goto fC
	}
	m.StepsLeft = c - 1
	Vd = Fn5955(m, m7, aL)
	a = m.M
	c = m.StepsLeft
	if Vd != 0 {
		Ve = Vd
		goto fC
	}
	v2 = 0
fD:
	if v2 != 0 {
		goto i
	}
	goto am
vg:
	aTk = int32(*(*uint8)(unsafe.Add(a, uint32(ip))))
	if aTk&8 == 0 {
		goto fE
	}
	aTl = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	if aTl&8 == 0 {
		goto fE
	}
	aTm = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aTm)
	goto i
vf:
	aTe = int32(*(*uint8)(unsafe.Add(a, uint32(ip))))
	if aTe&8 == 0 {
		goto HI
	}
	aTf = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	if aTf&8 != 0 {
		aTg = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aTg)
		goto i
	}
HI:
	aTh = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	aTi = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	if aTh == aTi {
		goto HB
	}
	aTj = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aTj)
	goto i
fE:
	aTn = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	aTo = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	if aTn != aTo {
		goto HJ
	}
	UT = 16
	vS = *(*int32)(unsafe.Add(a, uint32(c9)))
	aTq = int32(*(*uint8)(unsafe.Add(a, uint32(vS))))
	if aTq&UT != 0 {
		cg = vS
		goto fF
	}
	m.StepsLeft = c - 1
	UU = Fn5955(m, vS, aL)
	a = m.M
	c = m.StepsLeft
	if UU != 0 {
		cg = UU
		goto fF
	}
	v1 = 0
fG:
	if v1 != 0 {
		goto i
	}
	goto am
HJ:
	aTp = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aTp)
	goto i
fF:
	vT = *(*int32)(unsafe.Add(a, uint32(da)))
	aTr = int32(*(*uint8)(unsafe.Add(a, uint32(vT))))
	if aTr&16 != 0 {
		bR = vT
		goto fH
	}
	m.StepsLeft = c - 1
	UV = Fn5955(m, vT, aL)
	a = m.M
	c = m.StepsLeft
	if UV != 0 {
		bR = UV
		goto fH
	}
	v1 = 0
	goto fG
fH:
	iq = *(*int32)(unsafe.Add(a, uint32(bR)))
	UW = 1024
	UX = iq & UW
	gi = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if m5&UW == 0 {
		goto HK
	}
	aTx = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if m5&64 != 0 {
		goto HL
	}
	vX = aTx
HM:
	if UX != 0 {
		goto HN
	}
	if gi == 0 {
		goto HO
	}
	aTA = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if iq&64 != 0 {
		goto HP
	}
	U7 = aTA
HQ:
	vY = U7
	vZ = gi - 1
	v0 = vX
HR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	U8 = int32(*(*uint16)(unsafe.Add(a, uint32(vY))))
	U9 = int32(*(*uint8)(unsafe.Add(a, uint32(v0))))
	Va = base.B2i32(U8 == U9)
	if U8 != U9 {
		m6 = Va
		goto cM
	}
	Vb = 1
	if vZ != 0 {
		vY = vY + 2
		vZ = vZ - Vb
		v0 = v0 + Vb
		goto HR
	}
	m6 = Va
cM:
	ir = m6
bj:
	Vc = 1
	aTB = ir ^ Vc
	*(*uint8)(unsafe.Add(a, uint32(d+UT))) = uint8(aTB)
	v1 = Vc
	goto fG
HK:
	if UX == 0 {
		goto HS
	}
	if gi == 0 {
		goto HT
	}
	aTv = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if iq&64 != 0 {
		goto HU
	}
	U0 = aTv
HV:
	aTw = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if m5&64 != 0 {
		goto HW
	}
	U1 = aTw
HX:
	vU = U1
	vV = gi - 1
	vW = U0
HY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	U2 = int32(*(*uint16)(unsafe.Add(a, uint32(vU))))
	U3 = int32(*(*uint8)(unsafe.Add(a, uint32(vW))))
	U4 = base.B2i32(U2 == U3)
	if U2 != U3 {
		m6 = U4
		goto cM
	}
	U5 = 1
	if vV != 0 {
		vU = vU + 2
		vV = vV - U5
		vW = vW + U5
		goto HY
	}
	m6 = U4
	goto cM
HS:
	aTs = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if m5&64 != 0 {
		goto HZ
	}
	UY = aTs
H0:
	aTt = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if iq&64 != 0 {
		goto H1
	}
	UZ = aTt
H2:
	m.StepsLeft = c - 1
	aTu = Fn1011(m, UY, UZ, gi<<1)
	a = m.M
	c = m.StepsLeft
	ir = base.B2i32(aTu == 0)
	goto bj
HZ:
	UY = cg + 8
	goto H0
H1:
	UZ = bR + 8
	goto H2
HT:
	ir = 1
	goto bj
HU:
	U0 = bR + 8
	goto HV
HW:
	U1 = cg + 8
	goto HX
HL:
	vX = cg + 8
	goto HM
HN:
	aTy = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if iq&64 != 0 {
		goto H3
	}
	U6 = aTy
H4:
	m.StepsLeft = c - 1
	aTz = Fn1011(m, vX, U6, gi)
	a = m.M
	c = m.StepsLeft
	ir = base.B2i32(aTz == 0)
	goto bj
H3:
	U6 = bR + 8
	goto H4
HO:
	ir = 1
	goto bj
HP:
	U7 = bR + 8
	goto HQ
HH:
	Vh = 0
H5:
	*(*uint8)(unsafe.Add(a, uint32(d+16))) = uint8(Vh)
	v2 = 1
	goto fD
fC:
	aTD = int32(*(*uint8)(unsafe.Add(a, uint32(m8))))
	if aTD&16 != 0 {
		Vg = m8
		goto fI
	}
	m.StepsLeft = c - 1
	Vf = Fn5955(m, m8, aL)
	a = m.M
	c = m.StepsLeft
	if Vf != 0 {
		Vg = Vf
		goto fI
	}
	v2 = 0
	goto fD
fI:
	m.StepsLeft = c - 1
	aTE = Fn5962(m, Ve, Vg)
	a = m.M
	c = m.StepsLeft
	Vh = int32(uint32(aTE) >> 31)
	goto H5
HF:
	aTF = int32(*(*uint8)(unsafe.Add(a, uint32(m9))))
	if aTF&16 != 0 {
		Vj = m9
		goto fJ
	}
	m.StepsLeft = c - 1
	Vi = Fn5955(m, m9, aL)
	a = m.M
	c = m.StepsLeft
	if Vi != 0 {
		Vj = Vi
		goto fJ
	}
	v3 = 0
	goto fB
fJ:
	aTG = int32(*(*uint8)(unsafe.Add(a, uint32(na))))
	if aTG&16 != 0 {
		Vl = na
		goto fK
	}
	m.StepsLeft = c - 1
	Vk = Fn5955(m, na, aL)
	a = m.M
	c = m.StepsLeft
	if Vk != 0 {
		Vl = Vk
		goto fK
	}
	v3 = 0
	goto fB
fK:
	m.StepsLeft = c - 1
	aTH = Fn5962(m, Vj, Vl)
	a = m.M
	c = m.StepsLeft
	Vm = base.B2i32(0 <= aTH)
	goto HG
HD:
	aTI = int32(*(*uint8)(unsafe.Add(a, uint32(nb))))
	if aTI&16 != 0 {
		Vo = nb
		goto fL
	}
	m.StepsLeft = c - 1
	Vn = Fn5955(m, nb, aL)
	a = m.M
	c = m.StepsLeft
	if Vn != 0 {
		Vo = Vn
		goto fL
	}
	v4 = 0
	goto fA
fL:
	aTJ = int32(*(*uint8)(unsafe.Add(a, uint32(nc))))
	if aTJ&16 != 0 {
		Vq = nc
		goto fM
	}
	m.StepsLeft = c - 1
	Vp = Fn5955(m, nc, aL)
	a = m.M
	c = m.StepsLeft
	if Vp != 0 {
		Vq = Vp
		goto fM
	}
	v4 = 0
	goto fA
fM:
	m.StepsLeft = c - 1
	aTK = Fn5962(m, Vo, Vq)
	a = m.M
	c = m.StepsLeft
	Vr = base.B2i32(0 <= aTK)
	goto HE
HC:
	Vw = 0
H6:
	*(*uint8)(unsafe.Add(a, uint32(d+16))) = uint8(Vw)
	v5 = 1
	goto fz
fy:
	aTM = int32(*(*uint8)(unsafe.Add(a, uint32(ne))))
	if aTM&16 != 0 {
		Vv = ne
		goto fN
	}
	m.StepsLeft = c - 1
	Vu = Fn5955(m, ne, aL)
	a = m.M
	c = m.StepsLeft
	if Vu != 0 {
		Vv = Vu
		goto fN
	}
	v5 = 0
	goto fz
fN:
	m.StepsLeft = c - 1
	aTN = Fn5962(m, Vt, Vv)
	a = m.M
	c = m.StepsLeft
	Vw = int32(uint32(aTN) >> 31)
	goto H6
fw:
	v7 = *(*int32)(unsafe.Add(a, uint32(da)))
	aTP = int32(*(*uint8)(unsafe.Add(a, uint32(v7))))
	if aTP&16 != 0 {
		bS = v7
		goto fO
	}
	m.StepsLeft = c - 1
	Vz = Fn5955(m, v7, aL)
	a = m.M
	c = m.StepsLeft
	if Vz != 0 {
		bS = Vz
		goto fO
	}
	wf = 0
	goto fx
fO:
	is = *(*int32)(unsafe.Add(a, uint32(bS)))
	VA = 1024
	VB = is & VA
	gj = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	nf = *(*int32)(unsafe.Add(a, uint32(ch)))
	if nf&VA == 0 {
		goto H7
	}
	aTV = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	if nf&64 != 0 {
		goto H8
	}
	wb = aTV
H9:
	if VB != 0 {
		goto Ia
	}
	if gj == 0 {
		goto Ib
	}
	aTY = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if is&64 != 0 {
		goto Ic
	}
	VL = aTY
Id:
	wc = VL
	wd = gj - 1
	we = wb
Ie:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	VM = int32(*(*uint16)(unsafe.Add(a, uint32(wc))))
	VN = int32(*(*uint8)(unsafe.Add(a, uint32(we))))
	VO = base.B2i32(VM == VN)
	if VM != VN {
		ng = VO
		goto cN
	}
	VP = 1
	if wd != 0 {
		wc = wc + 2
		wd = wd - VP
		we = we + VP
		goto Ie
	}
	ng = VO
cN:
	it = ng
bk:
	*(*uint8)(unsafe.Add(a, uint32(d+Vx))) = uint8(it)
	wf = 1
	goto fx
H7:
	if VB == 0 {
		goto If
	}
	if gj == 0 {
		goto Ig
	}
	aTT = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if is&64 != 0 {
		goto Ih
	}
	VE = aTT
Ii:
	aTU = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	if nf&64 != 0 {
		goto Ij
	}
	VF = aTU
Ik:
	v8 = VF
	v9 = gj - 1
	wa = VE
Il:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	VG = int32(*(*uint16)(unsafe.Add(a, uint32(v8))))
	VH = int32(*(*uint8)(unsafe.Add(a, uint32(wa))))
	VI = base.B2i32(VG == VH)
	if VG != VH {
		ng = VI
		goto cN
	}
	VJ = 1
	if v9 != 0 {
		v8 = v8 + 2
		v9 = v9 - VJ
		wa = wa + VJ
		goto Il
	}
	ng = VI
	goto cN
If:
	aTQ = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	if nf&64 != 0 {
		goto Im
	}
	VC = aTQ
In:
	aTR = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if is&64 != 0 {
		goto Io
	}
	VD = aTR
Ip:
	m.StepsLeft = c - 1
	aTS = Fn1011(m, VC, VD, gj<<1)
	a = m.M
	c = m.StepsLeft
	it = base.B2i32(aTS == 0)
	goto bk
Im:
	VC = ch + 8
	goto In
Io:
	VD = bS + 8
	goto Ip
Ig:
	it = 1
	goto bk
Ih:
	VE = bS + 8
	goto Ii
Ij:
	VF = ch + 8
	goto Ik
H8:
	wb = ch + 8
	goto H9
Ia:
	aTW = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if is&64 != 0 {
		goto Iq
	}
	VK = aTW
Ir:
	m.StepsLeft = c - 1
	aTX = Fn1011(m, wb, VK, gj)
	a = m.M
	c = m.StepsLeft
	it = base.B2i32(aTX == 0)
	goto bk
Iq:
	VK = bS + 8
	goto Ir
Ib:
	it = 1
	goto bk
Ic:
	VL = bS + 8
	goto Id
an:
	ar2 = base.I64_extend_i32_u(gk) | -515396075520
	if uint32(g) <= uint32(b+3) {
		n = d
		o = ar2
		goto c
	}
	aT4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aT4
	p = ar2
	goto a
u8:
	gk = base.B2i32(g7 == g8)
	goto an
vd:
	gk = base.B2i32(g7 <= g8)
	goto an
vb:
	gk = base.B2i32(g7 < g8)
	goto an
vc:
	gk = base.B2i32(g8 <= g7)
	goto an
va:
	gk = base.B2i32(g8 < g7)
	goto an
u9:
	gk = base.B2i32(g7 != g8)
	goto an
uY:
	eQ = base.F64_reinterpret_i64(D5)
	goto uZ
u0:
	eR = base.F64_reinterpret_i64(D6)
	goto u1
ao:
	ar3 = base.I64_extend_i32_u(gl) | -515396075520
	if uint32(g) <= uint32(b+3) {
		n = d
		o = ar3
		goto c
	}
	aT8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aT8
	p = ar3
	goto a
u2:
	gl = base.F64_eq(eQ, eR)
	goto ao
u7:
	gl = base.F64_le(eQ, eR)
	goto ao
u5:
	gl = base.F64_lt(eQ, eR)
	goto ao
u6:
	gl = base.F64_ge(eQ, eR)
	goto ao
u4:
	gl = base.F64_gt(eQ, eR)
	goto ao
u3:
	gl = base.F64_ne(eQ, eR)
	goto ao
uS:
	aUb = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(qW))))
	aUc = *(*int32)(unsafe.Add(a, uint32(aUb)))
	aUd = *(*int32)(unsafe.Add(a, uint32(aUc)))
	aUe = int32(*(*uint8)(unsafe.Add(a, uint32(aUd)+6)))
	if aUe&8 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	goto uT
p:
	ar5 = base.I64_extend_i32_u(ci) | -515396075520
	if uint32(g) <= uint32(b+3) {
		n = d
		o = ar5
		goto c
	}
	aUn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aUn
	p = ar5
	goto a
Is:
	aUj = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(qW))))
	aUk = *(*int32)(unsafe.Add(a, uint32(aUj)))
	aUl = *(*int32)(unsafe.Add(a, uint32(aUk)))
	aUm = int32(*(*uint8)(unsafe.Add(a, uint32(aUl)+4)))
	ci = int32(uint32(aUm&64) >> 6)
	goto p
uX:
	if VU != 0 {
		goto It
	}
	ar4 = -532575944704
Iu:
	ci = base.B2i32(dH != ar4)
	goto p
uW:
	if VU != 0 {
		ci = base.B2i32(dH == -523986010112)
		goto p
	}
	ci = base.B2i32(dH == -532575944704)
	goto p
uV:
	if dH|8589934592 == -523986010112 {
		ci = 0
		goto p
	}
	if dH != -498216206336 {
		ci = 1
		goto p
	}
	aUf = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(qW))))
	aUg = *(*int32)(unsafe.Add(a, uint32(aUf)))
	aUh = *(*int32)(unsafe.Add(a, uint32(aUg)))
	aUi = int32(*(*uint8)(unsafe.Add(a, uint32(aUh)+4)))
	ci = base.B2i32(aUi&64 == 0)
	goto p
uU:
	if dH|8589934592 == -523986010112 {
		ci = 1
		goto p
	}
	if dH == -498216206336 {
		goto Is
	}
	ci = 0
	goto p
It:
	ar4 = -523986010112
	goto Iu
fP:
	ar6 = base.I64_extend_i32_u(VZ) | -515396075520
	if uint32(g) <= uint32(b+3) {
		n = d
		o = ar6
		goto c
	}
	aUr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aUr
	p = ar6
	goto a
uR:
	VZ = base.B2i32(VX != VY)
	goto fP
uQ:
	VZ = base.B2i32(VX == VY)
	goto fP
fQ:
	ar7 = base.I64_extend_i32_u(V3) | -515396075520
	if uint32(g) <= uint32(b+3) {
		n = d
		o = ar7
		goto c
	}
	aUv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	b = b + 5
	f = aUv
	p = ar7
	goto a
uP:
	V3 = base.B2i32(V1 != V2)
	goto fQ
uO:
	V3 = base.B2i32(V1 == V2)
	goto fQ
uI:
	Gs = base.F64_reinterpret_i64(D7)
	goto uJ
uK:
	D9 = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(eS)) | -541165879296
	goto uN
uL:
	au6 = eS
	goto uM
uE:
	q7 = base.F64_reinterpret_i64(Ea)
	goto uF
uG:
	au7 = base.F64_abs(q7)
	goto uH
uA:
	asc = -536870912001
	goto uB
uC:
	Eb = asc
	goto uD
uw:
	he = base.F64_reinterpret_i64(Ec)
	goto ux
uy:
	au9 = float64(1)
	goto uz
uq:
	hf = base.F64_reinterpret_i64(Ed)
	goto ur
us:
	if 0 <= base.I64_reinterpret_f64(hf) {
		Ee = -541165879296
		goto uv
	}
	k = l0
	l = l1
	h = l2
	i = l3
	j = d
	goto b
ut:
	ase = -541165879295
	goto uu
um:
	ava = base.F64_reinterpret_i64(Ef)
	goto un
uo:
	avb = base.F64_promote_f32(GM)
	goto up
t2:
	la = base.F64_reinterpret_i64(Eg)
	goto t3
t4:
	lb = base.F64_reinterpret_i64(Eh)
	goto t5
t6:
	avc = la
	goto t7
t8:
	avd = lb
	goto t9
ua:
	lg = base.F64_add(ld, lc)
	goto et
ub:
	ni = db
	goto uc
ud:
	gm = db
	goto ue
uf:
	if !(2146435072 <= uint32(gm)) {
		asm = 4294967295
		Wi = 629145600
		Wj = ni - Wi
		asn = 32
		Wk = gm - Wi
		le = base.F64_reinterpret_i64(base.I64_reinterpret_f64(ld)&asm | base.I64_extend_i32_u(Wk)<<(uint(asn)%64))
		lf = base.F64_reinterpret_i64(base.I64_reinterpret_f64(lc)&asm | base.I64_extend_i32_u(Wj)<<(uint(asn)%64))
		nj = Wk
		ek = Wj
		nk = 600
		goto ug
	}
	if base.I32_wrap_i64(base.I64_reinterpret_f64(ld))|gm&1048575 != 0 {
		goto Iv
	}
	ave = ld
Iw:
	if base.I32_wrap_i64(base.I64_reinterpret_f64(lc))|(ni^2146435072) != 0 {
		goto Ix
	}
	avf = lc
Iy:
	lg = avf
	goto et
Iv:
	ave = base.F64_sub(base.F64_abs(la), base.F64_abs(lb))
	goto Iw
Ix:
	avf = ave
	goto Iy
uh:
	if ek|base.I32_wrap_i64(base.I64_reinterpret_f64(lf)) == 0 {
		Gw = le
		goto es
	}
	avg = float64(4.49423283715579e+307)
	eT = base.F64_mul(le, avg)
	dJ = base.F64_mul(lf, avg)
	nl = nj
	wi = ek
	nm = nk | -1022
	goto er
ui:
	q8 = base.F64_reinterpret_i64(base.I64_extend_i32_u(nl) << 32)
	avi = base.F64_add(base.F64_mul(q8, q8), base.F64_add(base.F64_mul(dJ, dJ), base.F64_mul(base.F64_sub(eT, q8), base.F64_add(eT, q8))))
	goto uj
uk:
	avk = math.Float64frombits(uint64(0x7ff8000000000000))
	goto ul
tU:
	hg = base.F64_reinterpret_i64(Ei)
	goto tV
tW:
	hi = base.F64_reinterpret_i64(Ej)
	goto tX
tY:
	hj = base.F64_reinterpret_i64(Ek)
	goto tZ
t0:
	Gy = float64(0)
	if base.F64_lt(hg, Gy)|base.F64_gt(hg, Gy) != 0 {
		goto Iz
	}
	avn = float64(0)
	if base.F64_lt(hi, avn)|base.F64_gt(hi, avn) == 0 {
		goto IA
	}
	avo = Gy
	avp = float64(1)
IB:
	avq = base.F64_div(avo, lh)
	hk = lh
	q9 = base.F64_add(base.F64_mul(avq, base.F64_mul(avp, avq)), float64(1))
IC:
	if base.F64_lt(hk, li) != 0 {
		avv = hk
		avw = q9
		goto fR
	}
	if base.F64_ne(hk, float64(0)) != 0 {
		goto ID
	}
	avt = q9
IE:
	Gz = avt
	rb = hk
IF:
	if base.F64_ne(rb, float64(0)) != 0 {
		goto IG
	}
	avz = Gz
IH:
	avA = avz
	avB = rb
II:
	GA = base.F64_mul(avB, base.F64_sqrt(avA))
	if base.F64_eq(GA, GA) != 0 {
		lj = GA
		goto a2
	}
	goto t1
fR:
	avx = base.F64_div(avv, li)
	Gz = base.F64_add(base.F64_mul(avx, base.F64_mul(avw, avx)), float64(1))
	rb = li
	goto IF
IA:
	avu = float64(1)
	ra = float64(0)
	if base.F64_lt(hj, ra)|base.F64_gt(hj, ra) == 0 {
		avA = avu
		avB = ra
		goto II
	}
	avv = ra
	avw = avu
	goto fR
IJ:
	avr = base.F64_div(lh, hh)
	hk = hh
	q9 = base.F64_add(avm, base.F64_mul(avr, avr))
	goto IC
Iz:
	avl = base.F64_div(float64(0), hh)
	avm = base.F64_add(base.F64_mul(avl, avl), float64(1))
	if base.F64_gt(lh, hh) == 0 {
		goto IJ
	}
	avo = hh
	avp = avm
	goto IB
ID:
	avs = base.F64_div(li, hk)
	avt = base.F64_add(q9, base.F64_mul(avs, avs))
	goto IE
IG:
	avy = base.F64_div(float64(0), rb)
	avz = base.F64_add(Gz, base.F64_mul(avy, avy))
	goto IH
tD:
	hl = base.F64_reinterpret_i64(El)
	goto tE
tF:
	hm = base.F64_reinterpret_i64(Em)
	goto tG
tH:
	hn = base.F64_reinterpret_i64(En)
	goto tI
tJ:
	ho = base.F64_reinterpret_i64(Eo)
	goto tK
eq:
	avV = base.F64_div(avT, lm)
	rf = lm
	rg = base.F64_add(base.F64_mul(avV, base.F64_mul(avU, avV)), float64(1))
	goto ch
IK:
	re = float64(0)
	if base.F64_lt(hn, re)|base.F64_gt(hn, re) == 0 {
		rf = re
		rg = GC
		goto ch
	}
	avT = re
	avU = GC
	goto eq
ep:
	avR = base.F64_div(avP, ll)
	eU = ll
	rd = base.F64_add(base.F64_mul(avR, base.F64_mul(avQ, avR)), float64(1))
	goto tR
tM:
	GB = float64(0)
	GC = float64(1)
	if base.F64_lt(hm, GB)|base.F64_gt(hm, GB) == 0 {
		goto IK
	}
	avP = GB
	avQ = GC
	goto ep
IL:
	avM = base.F64_div(lk, hp)
	hq = hp
	rc = base.F64_add(base.F64_mul(avM, avM), avH)
	goto tO
tL:
	avG = base.F64_div(float64(0), hp)
	avH = base.F64_add(base.F64_mul(avG, avG), float64(1))
	if base.F64_gt(lk, hp) == 0 {
		goto IL
	}
	avJ = hp
	avK = avH
	goto tN
tP:
	avN = base.F64_div(ll, hq)
	avO = base.F64_add(rc, base.F64_mul(avN, avN))
	goto tQ
tS:
	avW = math.Float64frombits(uint64(0x7ff8000000000000))
	goto tT
tx:
	avX = base.F64_reinterpret_i64(Ep)
	goto ty
tz:
	avY = base.F64_reinterpret_i64(Eq)
	goto tA
tB:
	avZ = math.Float64frombits(uint64(0x7ff8000000000000))
	goto tC
tt:
	rh = base.F64_floor(base.F64_reinterpret_i64(Er))
	goto tu
tv:
	av0 = math.Float64frombits(uint64(0x7ff8000000000000))
	goto tw
tp:
	ri = base.F64_ceil(base.F64_reinterpret_i64(Es))
	goto tq
tr:
	av1 = math.Float64frombits(uint64(0x7ff8000000000000))
	goto ts
tl:
	rj = base.F64_trunc(base.F64_reinterpret_i64(Et))
	goto tm
tn:
	av2 = math.Float64frombits(uint64(0x7ff8000000000000))
	goto to
tj:
	rk = base.F64_reinterpret_i64(Eu)
	goto tk
th:
	rl = base.F64_reinterpret_i64(Ev)
	goto ti
tf:
	rm = base.F64_reinterpret_i64(Ew)
	goto tg
td:
	hr = base.F64_reinterpret_i64(Ex)
	goto te
s7:
	cL = base.F64_reinterpret_i64(Ey)
	goto s8
s9:
	cM = base.F64_reinterpret_i64(Ez)
	goto ta
tb:
	WJ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	av3 = float64(0)
	if base.F64_ne(cL, av3)|base.F64_ne(cM, av3) == 0 {
		goto IM
	}
	if base.F64_ge(cL, cM) != 0 {
		goto IN
	}
	av5 = cM
IO:
	if base.F64_le(cL, cM) != 0 {
		goto IP
	}
	av6 = cM
IQ:
	if WJ != 0 {
		goto IR
	}
	rn = av6
IS:
	if base.F64_eq(rn, rn) != 0 {
		GH = rn
		goto eo
	}
	goto tc
IM:
	asC = base.I64_reinterpret_f64(cM)
	asD = base.I64_reinterpret_f64(cL)
	if WJ != 0 {
		goto IT
	}
	WK = base.B2i32(asC|asD == 0)
IU:
	if WK != 0 {
		goto IV
	}
	av4 = math.Float64frombits(uint64(0x8000000000000000))
IW:
	GH = av4
	goto eo
IT:
	WK = base.B2i32(asC&asD != int64(-9223372036854775807-1))
	goto IU
IV:
	av4 = float64(0)
	goto IW
IN:
	av5 = cL
	goto IO
IP:
	av6 = cL
	goto IQ
IR:
	rn = av5
	goto IS
s5:
	aVt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	iu = WM
	wl = wj + 8
	WN = wk - 1
IX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	asF = *(*int64)(unsafe.Add(a, uint32(wl)))
	if asF&-4294967296 != -541165879296 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	nn = base.I32_wrap_i64(asF)
	if iu < nn {
		goto IY
	}
	WO = iu
IZ:
	if nn < iu {
		goto I0
	}
	WP = iu
I1:
	if aVt != 0 {
		goto I2
	}
	wm = WP
I3:
	WQ = WN - 1
	if WQ != 0 {
		iu = wm
		wl = wl + 8
		WN = WQ
		goto IX
	}
	WR = wm
	goto s6
IY:
	WO = nn
	goto IZ
I0:
	WP = nn
	goto I1
I2:
	wm = WO
	goto I3
sZ:
	GI = base.F64_reinterpret_i64(qY)
	goto s0
s1:
	WS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	WT = wo - 1
	wp = wn + 8
	cN = GI
I4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	qZ = *(*int64)(unsafe.Add(a, uint32(wp)))
	if 18446743536838639615 < uint64(qZ) {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	if uint64(qZ) < 18446743528248705024 {
		goto I5
	}
	cO = base.F64_convert_i32_s(base.I32_wrap_i64(qZ))
I6:
	if base.F64_ne(cN, cN)|base.F64_ne(cO, cO) != 0 {
		ro = math.Float64frombits(uint64(0x7ff8000000000000))
		goto fS
	}
	av7 = float64(0)
	if base.F64_ne(cN, av7)|base.F64_ne(cO, av7) == 0 {
		goto I7
	}
	if base.F64_le(cO, cN) != 0 {
		goto I8
	}
	av9 = cO
I9:
	if base.F64_ge(cO, cN) != 0 {
		goto Ja
	}
	awa = cO
Jb:
	if WS != 0 {
		goto Jc
	}
	awb = awa
Jd:
	ro = awb
fS:
	WV = WT - 1
	if WV != 0 {
		WT = WV
		wp = wp + 8
		cN = ro
		goto I4
	}
	rp = ro
	goto s2
I5:
	cO = base.F64_reinterpret_i64(qZ)
	goto I6
I7:
	asH = base.I64_reinterpret_f64(cO)
	asI = base.I64_reinterpret_f64(cN)
	if WS != 0 {
		goto Je
	}
	WU = base.B2i32(asH|asI == 0)
Jf:
	if WU != 0 {
		goto Jg
	}
	av8 = math.Float64frombits(uint64(0x8000000000000000))
Jh:
	ro = av8
	goto fS
Je:
	WU = base.B2i32(asH&asI != int64(-9223372036854775807-1))
	goto Jf
Jg:
	av8 = float64(0)
	goto Jh
I8:
	av9 = cN
	goto I9
Ja:
	awa = cN
	goto Jb
Jc:
	awb = av9
	goto Jd
s3:
	awc = math.Float64frombits(uint64(0x7ff8000000000000))
	goto s4
sV:
	awd = base.F64_reinterpret_i64(EA)
	goto sW
sX:
	awe = math.Float64frombits(uint64(0x7ff8000000000000))
	goto sY
sU:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	*(*int64)(unsafe.Add(a, uint32(no))) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(ws))) = 0
	aVH = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = aVH
	aVI = *(*int32)(unsafe.Add(a, uint32(iv)+112))
	*(*int32)(unsafe.Add(a, uint32(aVI)+60)) = W3
	n = d
	o = -506806140916
	goto c
sS:
	hs = base.F64_reinterpret_i64(EB)
	goto sT
sQ:
	ht = base.F64_reinterpret_i64(EC)
	goto sR
sP:
	aVX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aVY = *(*int32)(unsafe.Add(a, uint32(aVX)+112))
	aVZ = *(*int32)(unsafe.Add(a, uint32(aVY)+uint32(_consts[2])))
	wu = aVZ + 2120
	goto en
sL:
	ED = -523986010112
	goto sO
sM:
	aV7 = m.G1
	ww = nq << 3
	Xm = Xl - nq
Ji:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aV8 = *(*int32)(unsafe.Add(a, uint32(ix)+12))
	asO = *(*int64)(unsafe.Add(a, uint32(aV8+ww)))
	if uint64(asO) < 18446743571198377984 {
		goto aN
	}
	iy = base.I32_wrap_i64(asO)
	nr = iy & -1048576
	aV9 = *(*int32)(unsafe.Add(a, uint32(nr)))
	if aV9 != 0 {
		goto aN
	}
	wx = *(*int32)(unsafe.Add(a, uint32(nr)+32))
	aWa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(wx)+8))))
	if aWa == 0 {
		goto aN
	}
	aWb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nr+int32(uint32(iy)>>6)&16380-192)))))
	if int32(uint32(aWb)>>(uint(int32(uint32(iy)>>3))%32))&1 != 0 {
		goto aN
	}
	aWc = int32(*(*uint8)(unsafe.Add(a, uint32(wx)+16)))
	if aWc == 1 {
		goto Jj
	}
Jk:
	aWg = *(*int32)(unsafe.Add(a, uint32(wx)+4))
	aWh = int32(*(*uint8)(unsafe.Add(a, uint32(iy&-4096)+4)))
	aWi = *(*int32)(unsafe.Add(a, uint32(aWh<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, aWg, iy, aWi)
	a = m.M
	c = m.StepsLeft
aN:
	Xn = Xm - 1
	if Xn != 0 {
		ww = ww + 8
		Xm = Xn
		goto Ji
	}
	aWj = *(*int32)(unsafe.Add(a, uint32(ix)+12))
	Xo = aWj - 16
	goto sN
Jj:
	aWd = *(*int32)(unsafe.Add(a, uint32(nr)+4))
	aWe = *(*int32)(unsafe.Add(a, uint32(aWd)+68))
	aWf = *(*int32)(unsafe.Add(a, uint32(aV7+172)))
	if aWe != aWf {
		goto aN
	}
	goto Jk
sE:
	EE = -523986010112
	goto sK
em:
	Xy = 1
	wC = ns - Xy
	m.StepsLeft = c - 1
	Fn1177(m, bJ, 0, Xy, wC)
	a = m.M
	c = m.StepsLeft
	aWE = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	Xz = aWE - 16
	XA = *(*int32)(unsafe.Add(a, uint32(Xz)+4))
	if uint32(wC) < uint32(XA) {
		goto Jl
	}
	XD = Xz
Jm:
	*(*int32)(unsafe.Add(a, uint32(XD)+4)) = wC
	goto sJ
sF:
	m.StepsLeft = c - 1
	Fn6982(m, bJ)
	a = m.M
	c = m.StepsLeft
	Xu = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	cj = Xu - 16
	Xv = Xu
	goto sG
sH:
	aWu = *(*int32)(unsafe.Add(a, uint32(nt)+4))
	aWv = *(*int32)(unsafe.Add(a, uint32(aWu)+68))
	aWw = m.G1
	aWx = *(*int32)(unsafe.Add(a, uint32(aWw+172)))
	if aWv != aWx {
		goto az
	}
	goto sI
Jl:
	aWF = m.G1
	wD = ns<<3 - 8
	XB = XA - ns + 1
Jn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aWG = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	asQ = *(*int64)(unsafe.Add(a, uint32(aWG+wD)))
	if uint64(asQ) < 18446743571198377984 {
		goto aO
	}
	iA = base.I32_wrap_i64(asQ)
	nu = iA & -1048576
	aWH = *(*int32)(unsafe.Add(a, uint32(nu)))
	if aWH != 0 {
		goto aO
	}
	wE = *(*int32)(unsafe.Add(a, uint32(nu)+32))
	aWI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(wE)+8))))
	if aWI == 0 {
		goto aO
	}
	aWJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nu+int32(uint32(iA)>>6)&16380-192)))))
	if int32(uint32(aWJ)>>(uint(int32(uint32(iA)>>3))%32))&1 != 0 {
		goto aO
	}
	aWK = int32(*(*uint8)(unsafe.Add(a, uint32(wE)+16)))
	if aWK == 1 {
		goto Jo
	}
Jp:
	aWO = *(*int32)(unsafe.Add(a, uint32(wE)+4))
	aWP = int32(*(*uint8)(unsafe.Add(a, uint32(iA&-4096)+4)))
	aWQ = *(*int32)(unsafe.Add(a, uint32(aWP<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, aWO, iA, aWQ)
	a = m.M
	c = m.StepsLeft
aO:
	XC = XB - 1
	if XC != 0 {
		wD = wD + 8
		XB = XC
		goto Jn
	}
	aWR = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	XD = aWR - 16
	goto Jm
Jo:
	aWL = *(*int32)(unsafe.Add(a, uint32(nu)+4))
	aWM = *(*int32)(unsafe.Add(a, uint32(aWL)+68))
	aWN = *(*int32)(unsafe.Add(a, uint32(aWF+172)))
	if aWM != aWN {
		goto aO
	}
	goto Jp
l:
	aXZ = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = gp + -56 | 4
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 25358400
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aa + 56
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = aXZ
	asW = -541165879296
	*(*int64)(unsafe.Add(a, uint32(aM)+48)) = base.I64_extend_i32_u(iC) | asW
	*(*int64)(unsafe.Add(a, uint32(aM)+40)) = base.I64_extend_i32_u(iB) | asW
	bsI = int64(*(*uint32)(unsafe.Add(a, uint32(gn))))
	*(*int64)(unsafe.Add(a, uint32(aM)+32)) = bsI | -498216206336
	m.StepsLeft = c - 1
	aX0 = Fn1180(m, aa, 2, gp+-40)
	a = m.M
	c = m.StepsLeft
	aX1 = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	aX2 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aX3 = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	*(*int32)(unsafe.Add(a, uint32(aX2))) = aX3
	if aX0 != 0 {
		goto Jq
	}
	Yi = 0
Jr:
	nE = Yi
	goto el
sm:
	if XN != 25358736 {
		goto ad
	}
	XO = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	aW4 = *(*int32)(unsafe.Add(a, uint32(XO)+1048))
	if aW4 != 0 {
		iE = gq
		goto bl
	}
	aW5 = *(*int32)(unsafe.Add(a, uint32(XO)+72))
	wI = *(*int32)(unsafe.Add(a, uint32(aW5+56)))
	aW6 = *(*int32)(unsafe.Add(a, uint32(wI)+872))
	if wH == aW6 {
		goto ad
	}
	aW7 = *(*int32)(unsafe.Add(a, uint32(wI)+32))
	if aW7 == 0 {
		iE = gq
		goto bl
	}
	XP = *(*int32)(unsafe.Add(a, uint32(wI)+36))
	if XP == 0 {
		iE = gq
		goto bl
	}
	aW8 = *(*int32)(unsafe.Add(a, uint32(XM)+8))
	if aW8 != XP {
		iE = gq
		goto bl
	}
	aW9 = *(*int32)(unsafe.Add(a, uint32(aa)+112))
	aXa = *(*int32)(unsafe.Add(a, uint32(aW9)+uint32(_consts[2])))
	aXb = *(*int32)(unsafe.Add(a, uint32(aXa)+236))
	m.StepsLeft = c - 1
	Fn6986(m, gp+-56, gq, aXb)
	a = m.M
	c = m.StepsLeft
	aXc = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+12)))
	if aXc == 0 {
		goto ad
	}
	aXd = *(*int32)(unsafe.Add(a, uint32(gn)))
	iE = aXd
bl:
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = -523986010112
	aXe = *(*int32)(unsafe.Add(a, uint32(aa)+112))
	aXf = *(*int32)(unsafe.Add(a, uint32(aXe)+uint32(_consts[2])))
	aXg = *(*int32)(unsafe.Add(a, uint32(aXf)+236))
	nv = gp + -56
	nw = 0
	aXh = m.G0
	dd = aXh - 16
	m.G0 = dd
	*(*uint16)(unsafe.Add(a, uint32(dd)+4)) = uint16(nw)
	m.StepsLeft = c - 1
	aXi = Fn6859(m, aa, iE, aXg, dd+12, dd)
	a = m.M
	c = m.StepsLeft
	if aXi == nw {
		ny = nw
		goto cO
	}
	aXj = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+4)))
	if aXj == 0 {
		goto Js
	}
	asR = *(*int64)(unsafe.Add(a, uint32(dd)))
	nx = base.I32_wrap_i64(asR)
	iF = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	switch base.I32_wrap_i64(int64(uint64(asR)>>32))&255 - 3 {
	case 0:
		goto Jt
	case 1:
		goto Ju
	default:
	}
	if nx&24 != 0 {
		ny = nw
		goto cO
	}
	wJ = int32(uint32(nx) >> 8)
	aXm = *(*int32)(unsafe.Add(a, uint32(iF)))
	aXn = *(*int32)(unsafe.Add(a, uint32(aXm)+4))
	XQ = int32(uint32(aXn)>>6) & 31
	if uint32(wJ) < uint32(XQ) {
		goto Jv
	}
	aXo = *(*int32)(unsafe.Add(a, uint32(iF)+8))
	XR = aXo + (wJ-XQ)<<3
Jw:
	bsH = *(*int64)(unsafe.Add(a, uint32(XR)))
	*(*int64)(unsafe.Add(a, uint32(nv))) = bsH
fT:
	ny = 1
cO:
	m.G0 = dd + 16
	if ny == 0 {
		goto l
	}
	asS = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	asT = asS & -4294967296
	if asT == -498216206336 {
		goto Jx
	}
	if asT == -523986010112 {
		goto ad
	}
	goto l
Js:
	*(*int64)(unsafe.Add(a, uint32(nv))) = -523986010112
	goto fT
Ju:
	m.StepsLeft = c - 1
	aXl = Fn6155(m, iF, nx, nv)
	a = m.M
	c = m.StepsLeft
	ny = aXl
	goto cO
Jt:
	aXk = *(*int32)(unsafe.Add(a, uint32(iF)+12))
	bsG = *(*int64)(unsafe.Add(a, uint32(aXk+nx<<3)))
	*(*int64)(unsafe.Add(a, uint32(nv))) = bsG
	goto fT
Jv:
	XR = iF + wJ<<3 + 16
	goto Jw
Jx:
	nz = base.I32_wrap_i64(asS)
	aXp = *(*int32)(unsafe.Add(a, uint32(nz)))
	XS = *(*int32)(unsafe.Add(a, uint32(aXp)))
	XT = *(*int32)(unsafe.Add(a, uint32(XS)))
	if base.B2i32(XT != 25515568)&base.B2i32(XT != 25515592) != 0 {
		goto l
	}
	aXq = int32(*(*uint8)(unsafe.Add(a, uint32(nz+16))))
	if aXq&96 != 0 {
		goto l
	}
	aXr = *(*int32)(unsafe.Add(a, uint32(nz+24)))
	if aXr != 483 {
		goto l
	}
	aXs = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	aXt = *(*int32)(unsafe.Add(a, uint32(XS)+4))
	if aXs != aXt {
		goto ad
	}
	aXu = *(*int32)(unsafe.Add(a, uint32(aa)+112))
	aXv = *(*int32)(unsafe.Add(a, uint32(aXu)+uint32(_consts[21])))
	aXw = *(*int32)(unsafe.Add(a, uint32(aXv)+20))
	iG = 0
	aXx = m.G0
	de = aXx - 16
	m.G0 = de
	*(*uint16)(unsafe.Add(a, uint32(de)+4)) = uint16(iG)
	m.StepsLeft = c - 1
	aXy = Fn6859(m, aa, nz, aXw|4, de+12, de)
	a = m.M
	c = m.StepsLeft
	if aXy == iG {
		wO = iG
		goto fU
	}
	aXz = int32(*(*uint8)(unsafe.Add(a, uint32(de)+4)))
	switch aXz {
	case 0:
		wN = iG
		goto cP
	case 1:
		goto Jy
	default:
		wO = iG
	}
fU:
	m.G0 = de + 16
	if wO == 0 {
		goto l
	}
	wP = *(*int32)(unsafe.Add(a, uint32(aM)+60))
	if wP == 0 {
		goto l
	}
	aXH = *(*int32)(unsafe.Add(a, uint32(aa)+112))
	aXI = *(*int32)(unsafe.Add(a, uint32(aXH)+uint32(_consts[2])))
	aXJ = *(*int32)(unsafe.Add(a, uint32(aXI)+368))
	XZ = 0
	asU = *(*int64)(unsafe.Add(a, uint32(wP+16)))
	if asU&8 == 0 {
		wQ = XZ
		goto fV
	}
	X0 = base.I32_wrap_i64(asU)
	X1 = 0
	if base.B2i32(X0&16 == X1)|base.B2i32(X0&96 == X1) != 0 {
		wQ = XZ
		goto fV
	}
	asV = *(*int64)(unsafe.Add(a, uint32(wP+48)))
	if asV&-4294967296 == -489626271744 {
		goto Jz
	}
	X2 = 0
JA:
	wQ = base.B2i32(X2 == aXJ)
fV:
	if wQ == 0 {
		goto l
	}
	goto ad
cP:
	*(*int32)(unsafe.Add(a, uint32(gp+-4))) = wN
	wO = 1
	goto fU
Jy:
	XU = *(*int32)(unsafe.Add(a, uint32(de)))
	if XU&8 == 0 {
		goto cQ
	}
	wK = int32(uint32(XU) >> 8)
	wL = *(*int32)(unsafe.Add(a, uint32(de)+12))
	aXA = *(*int32)(unsafe.Add(a, uint32(wL)))
	aXB = *(*int32)(unsafe.Add(a, uint32(aXA)+4))
	XV = int32(uint32(aXB)>>6) & 31
	if uint32(wK) < uint32(XV) {
		goto JB
	}
	aXD = *(*int32)(unsafe.Add(a, uint32(wL)+8))
	aXE = *(*int32)(unsafe.Add(a, uint32(aXD+(wK-XV)<<3)))
	XX = *(*int32)(unsafe.Add(a, uint32(aXE)))
	if XX == 0 {
		goto cQ
	}
	wM = XX
JC:
	aXF = *(*int32)(unsafe.Add(a, uint32(wM)))
	aXG = *(*int32)(unsafe.Add(a, uint32(aXF)))
	XY = *(*int32)(unsafe.Add(a, uint32(aXG)))
	if base.B2i32(XY == 25515568)|base.B2i32(XY == 25515592) != 0 {
		wN = wM
		goto cP
	}
cQ:
	wN = 0
	goto cP
JB:
	aXC = *(*int32)(unsafe.Add(a, uint32(wL+wK<<3+16)))
	XW = *(*int32)(unsafe.Add(a, uint32(aXC)))
	if XW != 0 {
		wM = XW
		goto JC
	}
	goto cQ
Jz:
	X2 = base.I32_wrap_i64(asV)
	goto JA
sn:
	if uint32(gr) < uint32(iB) {
		goto JD
	}
	X5 = iB
JE:
	wR = X5
	goto sq
JD:
	X5 = gr
	goto JE
so:
	X8 = X6
	goto sp
sr:
	if uint32(gr) < uint32(iC) {
		goto JF
	}
	X9 = iC
JG:
	nA = X9
	goto su
JF:
	X9 = gr
	goto JG
ss:
	Yc = Ya
	goto st
sv:
	iH = wR
	goto sw
sx:
	iI = nB
	goto sy
sz:
	if Yf != 0 {
		goto bm
	}
	Yg = *(*int32)(unsafe.Add(a, uint32(ck)))
	aXN = int32(*(*uint8)(unsafe.Add(a, uint32(Yg)+9)))
	if aXN&64 == 0 {
		goto bm
	}
	aXO = *(*int32)(unsafe.Add(a, uint32(Yg)))
	nC = *(*int32)(unsafe.Add(a, uint32(aXO)+4))
	aXP = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	nD = *(*int32)(unsafe.Add(a, uint32(aXP+56)))
	aXQ = *(*int32)(unsafe.Add(a, uint32(nD)+12))
	if aXQ != ck {
		goto JH
	}
	wS = nC + 1140
fW:
	aXU = *(*int32)(unsafe.Add(a, uint32(wS)+4))
	if aXU != 0 {
		goto bm
	}
	m.StepsLeft = c - 1
	Fn6407(m, aa, ck)
	a = m.M
	c = m.StepsLeft
bm:
	Yh = 0
	m.StepsLeft = c - 1
	aXV = Fn6989(m, ck, aa, iI)
	a = m.M
	c = m.StepsLeft
	if aXV == Yh {
		nE = Yh
		goto el
	}
	goto sA
JI:
	wS = nC + 1148
	goto fW
JH:
	aXR = *(*int32)(unsafe.Add(a, uint32(nD)+32))
	if aXR != 0 {
		goto JJ
	}
JK:
	aXT = *(*int32)(unsafe.Add(a, uint32(nD)+84))
	if ck != aXT {
		goto bm
	}
	wS = nC + 1156
	goto fW
JJ:
	aXS = *(*int32)(unsafe.Add(a, uint32(nD)+36))
	if ck == aXS {
		goto JI
	}
	goto JK
sB:
	aXW = *(*int32)(unsafe.Add(a, uint32(aa)+112))
	m.StepsLeft = c - 1
	Fn6676(m, aXW+24248, aa)
	a = m.M
	c = m.StepsLeft
	goto sC
Jq:
	Yi = aX1
	goto Jr
sD:
	*(*int32)(unsafe.Add(a, uint32(gn))) = 0
	aX4 = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(wF))) = aX4
	aX5 = *(*int32)(unsafe.Add(a, uint32(aa)+112))
	*(*int32)(unsafe.Add(a, uint32(aX5)+60)) = XK
	k = l0
	l = l1
	h = l2
	i = l3
	j = d
	goto b
sk:
	if !(uint32(g) <= uint32(wT)) {
		aYd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
		b = b + 3
		f = aYd
		p = -515396075520
		goto a
	}
	n = d
	o = -515396075520
	goto c
sl:
	if !(uint32(g) <= uint32(wT)) {
		aYh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
		b = b + 3
		f = aYh
		p = -515396075520
		goto a
	}
	n = d
	o = -515396075520
	goto c
sj:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	*(*int32)(unsafe.Add(a, uint32(wX))) = 0
	aYt = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = aYt
	aYu = *(*int32)(unsafe.Add(a, uint32(iJ)+112))
	*(*int32)(unsafe.Add(a, uint32(aYu)+60)) = Yq
	n = d
	o = -506806140916
	goto c
si:
	n = d
	o = -523986010112
	goto c
sc:
	aYQ = *(*int32)(unsafe.Add(a, uint32(nF)+4))
	m.StepsLeft = c - 1
	aYR = Fn1633(m, aW, YK, aYQ&1, J, nF)
	a = m.M
	c = m.StepsLeft
	iM = aYR
	goto ej
sd:
	aYV = *(*int32)(unsafe.Add(a, uint32(nH)+4))
	YS = aYV
	goto se
sf:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	EF = p
	EG = -506806140916
	goto sg
sh:
	n = d
	o = EG
	goto c
sb:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	aY8 = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(w0))) = aY8
	aY9 = *(*int32)(unsafe.Add(a, uint32(iN)+112))
	*(*int32)(unsafe.Add(a, uint32(aY9)+60)) = YY
	n = d
	o = -506806140916
	goto c
r2:
	nJ = 0
	goto r3
r4:
	Y8 = 0
	m.StepsLeft = c - 1
	Fn11038(m, bo, 33, Y8, 1)
	a = m.M
	c = m.StepsLeft
	nK = Y8
	goto r5
r6:
	aZs = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	Y9 = aZs
	goto r7
r8:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	EH = p
	EI = -506806140916
	goto r9
sa:
	n = d
	o = EI
	goto c
r1:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	*(*int32)(unsafe.Add(a, uint32(w7))) = 0
	aZG = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(w5))) = aZG
	aZH = *(*int32)(unsafe.Add(a, uint32(iP)+112))
	*(*int32)(unsafe.Add(a, uint32(aZH)+60)) = Zd
	n = d
	o = -506806140916
	goto c
fX:
	att = -523986010112
	*(*int64)(unsafe.Add(a, uint32(C))) = att
	*(*int64)(unsafe.Add(a, uint32(N))) = att
	xL = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = xL
	*(*int32)(unsafe.Add(a, uint32(Zr))) = xL
	a3R = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(Zi))) = a3R
	a3S = *(*int32)(unsafe.Add(a, uint32(r)+112))
	*(*int32)(unsafe.Add(a, uint32(a3S)+60)) = aZT
	if x == xL {
		goto JL
	}
	if uint32(g) <= uint32(b+4) {
		n = d
		o = FE
		goto c
	}
	a3T = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	b = b + 6
	f = a3T
	p = FE
	G = FF
	goto a
JM:
	if x == 0 {
		goto JN
	}
	FE = base.I64_extend_i32_u(x) | -498216206336
	FF = G
	goto fX
d:
	m.G0 = t + 144
	goto JM
r0:
	eP = *(*int64)(unsafe.Add(a, uint32(N)))
	Fz = eP & -4294967296
	if Fz == -523986010112 {
		k3 = cI
		goto fY
	}
	if eP&-2147483648 == -541165879296 {
		goto JO
	}
	if Fz == -541165879296 {
		fE = base.F64_convert_i32_s(base.I32_wrap_i64(eP))
		goto bn
	}
	if uint64(eP) < 18446743528248705024 {
		goto JP
	}
	if Fz != -489626271744 {
		goto fZ
	}
	abs = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eP))))
	if abs&2048 == 0 {
		goto fZ
	}
	fE = base.F64_convert_i32_u(int32(uint32(abs) >> 16))
bn:
	if base.F64_lt(fE, float64(0))|base.F64_ge(fE, float64(9.007199254740992e+15)) == 0 {
		goto JQ
	}
	m.StepsLeft = c - 1
	Fn11038(m, r, 596, 0, 1)
	a = m.M
	c = m.StepsLeft
JR:
	x = 0
	goto d
rZ:
	eO = *(*int64)(unsafe.Add(a, uint32(N)))
	Fu = eO & -4294967296
	if Fu == -523986010112 {
		k1 = cI
		goto f0
	}
	if eO&-2147483648 == -541165879296 {
		goto JS
	}
	if Fu == -541165879296 {
		fA = base.F64_convert_i32_s(base.I32_wrap_i64(eO))
		goto bo
	}
	if uint64(eO) < 18446743528248705024 {
		goto JT
	}
	if Fu != -489626271744 {
		goto f1
	}
	abh = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eO))))
	if abh&2048 == 0 {
		goto f1
	}
	fA = base.F64_convert_i32_u(int32(uint32(abh) >> 16))
bo:
	if base.F64_lt(fA, float64(0))|base.F64_ge(fA, float64(9.007199254740992e+15)) == 0 {
		goto JU
	}
	m.StepsLeft = c - 1
	Fn11038(m, r, 596, 0, 1)
	a = m.M
	c = m.StepsLeft
JV:
	x = 0
	goto d
rY:
	eN = *(*int64)(unsafe.Add(a, uint32(N)))
	Fp = eN & -4294967296
	if Fp == -523986010112 {
		kZ = cI
		goto f2
	}
	if eN&-2147483648 == -541165879296 {
		goto JW
	}
	if Fp == -541165879296 {
		fw = base.F64_convert_i32_s(base.I32_wrap_i64(eN))
		goto bp
	}
	if uint64(eN) < 18446743528248705024 {
		goto JX
	}
	if Fp != -489626271744 {
		goto f3
	}
	aa6 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eN))))
	if aa6&2048 == 0 {
		goto f3
	}
	fw = base.F64_convert_i32_u(int32(uint32(aa6) >> 16))
bp:
	if base.F64_lt(fw, float64(0))|base.F64_ge(fw, float64(9.007199254740992e+15)) == 0 {
		goto JY
	}
	m.StepsLeft = c - 1
	Fn11038(m, r, 596, 0, 1)
	a = m.M
	c = m.StepsLeft
JZ:
	x = 0
	goto d
rX:
	eM = *(*int64)(unsafe.Add(a, uint32(N)))
	Fl = eM & -4294967296
	if Fl == -523986010112 {
		hb = 0
		goto cR
	}
	if eM&-2147483648 == -541165879296 {
		hb = eM & 2147483647
		goto cR
	}
	if Fl == -541165879296 {
		fs = base.F64_convert_i32_s(base.I32_wrap_i64(eM))
		goto bq
	}
	if uint64(eM) < 18446743528248705024 {
		goto J0
	}
	if Fl != -489626271744 {
		goto f4
	}
	aaV = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eM))))
	if aaV&2048 == 0 {
		goto f4
	}
	fs = base.F64_convert_i32_u(int32(uint32(aaV) >> 16))
bq:
	if base.F64_lt(fs, float64(0))|base.F64_ge(fs, float64(9.007199254740992e+15)) == 0 {
		goto J1
	}
	m.StepsLeft = c - 1
	Fn11038(m, r, 596, 0, 1)
	a = m.M
	c = m.StepsLeft
J2:
	x = 0
	goto d
rW:
	eL = *(*int64)(unsafe.Add(a, uint32(N)))
	Fg = eL & -4294967296
	if Fg == -523986010112 {
		kW = cI
		goto f5
	}
	if eL&-2147483648 == -541165879296 {
		goto J3
	}
	if Fg == -541165879296 {
		fo = base.F64_convert_i32_s(base.I32_wrap_i64(eL))
		goto br
	}
	if uint64(eL) < 18446743528248705024 {
		goto J4
	}
	if Fg != -489626271744 {
		goto f6
	}
	aaK = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eL))))
	if aaK&2048 == 0 {
		goto f6
	}
	fo = base.F64_convert_i32_u(int32(uint32(aaK) >> 16))
br:
	if base.F64_lt(fo, float64(0))|base.F64_ge(fo, float64(9.007199254740992e+15)) == 0 {
		goto J5
	}
	m.StepsLeft = c - 1
	Fn11038(m, r, 596, 0, 1)
	a = m.M
	c = m.StepsLeft
J6:
	x = 0
	goto d
rV:
	eK = *(*int64)(unsafe.Add(a, uint32(N)))
	Fb = eK & -4294967296
	if Fb == -523986010112 {
		kU = cI
		goto f7
	}
	if eK&-2147483648 == -541165879296 {
		goto J7
	}
	if Fb == -541165879296 {
		fk = base.F64_convert_i32_s(base.I32_wrap_i64(eK))
		goto bs
	}
	if uint64(eK) < 18446743528248705024 {
		goto J8
	}
	if Fb != -489626271744 {
		goto f8
	}
	aaz = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eK))))
	if aaz&2048 == 0 {
		goto f8
	}
	fk = base.F64_convert_i32_u(int32(uint32(aaz) >> 16))
bs:
	if base.F64_lt(fk, float64(0))|base.F64_ge(fk, float64(9.007199254740992e+15)) == 0 {
		goto J9
	}
	m.StepsLeft = c - 1
	Fn11038(m, r, 596, 0, 1)
	a = m.M
	c = m.StepsLeft
Ka:
	x = 0
	goto d
rU:
	eJ = *(*int64)(unsafe.Add(a, uint32(N)))
	E6 = eJ & -4294967296
	if E6 == -523986010112 {
		kS = cI
		goto f9
	}
	if eJ&-2147483648 == -541165879296 {
		goto Kb
	}
	if E6 == -541165879296 {
		fg = base.F64_convert_i32_s(base.I32_wrap_i64(eJ))
		goto bt
	}
	if uint64(eJ) < 18446743528248705024 {
		goto Kc
	}
	if E6 != -489626271744 {
		goto ga
	}
	aao = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eJ))))
	if aao&2048 == 0 {
		goto ga
	}
	fg = base.F64_convert_i32_u(int32(uint32(aao) >> 16))
bt:
	if base.F64_lt(fg, float64(0))|base.F64_ge(fg, float64(9.007199254740992e+15)) == 0 {
		goto Kd
	}
	m.StepsLeft = c - 1
	Fn11038(m, r, 596, 0, 1)
	a = m.M
	c = m.StepsLeft
Ke:
	x = 0
	goto d
rT:
	eI = *(*int64)(unsafe.Add(a, uint32(N)))
	E1 = eI & -4294967296
	if E1 == -523986010112 {
		kQ = cI
		goto gb
	}
	if eI&-2147483648 == -541165879296 {
		goto Kf
	}
	if E1 == -541165879296 {
		fc = base.F64_convert_i32_s(base.I32_wrap_i64(eI))
		goto bu
	}
	if uint64(eI) < 18446743528248705024 {
		goto Kg
	}
	if E1 != -489626271744 {
		goto gc
	}
	aad = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eI))))
	if aad&2048 == 0 {
		goto gc
	}
	fc = base.F64_convert_i32_u(int32(uint32(aad) >> 16))
bu:
	if base.F64_lt(fc, float64(0))|base.F64_ge(fc, float64(9.007199254740992e+15)) == 0 {
		goto Kh
	}
	m.StepsLeft = c - 1
	Fn11038(m, r, 596, 0, 1)
	a = m.M
	c = m.StepsLeft
Ki:
	x = 0
	goto d
rS:
	eH = *(*int64)(unsafe.Add(a, uint32(N)))
	EW = eH & -4294967296
	if EW == -523986010112 {
		kO = cI
		goto gd
	}
	if eH&-2147483648 == -541165879296 {
		goto Kj
	}
	if EW == -541165879296 {
		e8 = base.F64_convert_i32_s(base.I32_wrap_i64(eH))
		goto bv
	}
	if uint64(eH) < 18446743528248705024 {
		goto Kk
	}
	if EW != -489626271744 {
		goto ge
	}
	Z2 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eH))))
	if Z2&2048 == 0 {
		goto ge
	}
	e8 = base.F64_convert_i32_u(int32(uint32(Z2) >> 16))
bv:
	if base.F64_lt(e8, float64(0))|base.F64_ge(e8, float64(9.007199254740992e+15)) == 0 {
		goto Kl
	}
	m.StepsLeft = c - 1
	Fn11038(m, r, 596, 0, 1)
	a = m.M
	c = m.StepsLeft
Km:
	x = 0
	goto d
rR:
	eG = *(*int64)(unsafe.Add(a, uint32(N)))
	ER = eG & -4294967296
	if ER == -523986010112 {
		kM = cI
		goto gf
	}
	if eG&-2147483648 == -541165879296 {
		goto Kn
	}
	if ER == -541165879296 {
		e4 = base.F64_convert_i32_s(base.I32_wrap_i64(eG))
		goto bw
	}
	if uint64(eG) < 18446743528248705024 {
		goto Ko
	}
	if ER != -489626271744 {
		goto gg
	}
	ZR = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eG))))
	if ZR&2048 == 0 {
		goto gg
	}
	e4 = base.F64_convert_i32_u(int32(uint32(ZR) >> 16))
bw:
	if base.F64_lt(e4, float64(0))|base.F64_ge(e4, float64(9.007199254740992e+15)) == 0 {
		goto Kp
	}
	m.StepsLeft = c - 1
	Fn11038(m, r, 596, 0, 1)
	a = m.M
	c = m.StepsLeft
Kq:
	x = 0
	goto d
rQ:
	eF = *(*int64)(unsafe.Add(a, uint32(N)))
	EN = eF & -4294967296
	if EN == -523986010112 {
		ha = 0
		goto cS
	}
	if eF&-2147483648 == -541165879296 {
		ha = eF & 2147483647
		goto cS
	}
	if EN == -541165879296 {
		e0 = base.F64_convert_i32_s(base.I32_wrap_i64(eF))
		goto bx
	}
	if uint64(eF) < 18446743528248705024 {
		goto Kr
	}
	if EN != -489626271744 {
		goto gh
	}
	ZG = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eF))))
	if ZG&2048 == 0 {
		goto gh
	}
	e0 = base.F64_convert_i32_u(int32(uint32(ZG) >> 16))
bx:
	if base.F64_lt(e0, float64(0))|base.F64_ge(e0, float64(9.007199254740992e+15)) == 0 {
		goto Ks
	}
	m.StepsLeft = c - 1
	Fn11038(m, r, 596, 0, 1)
	a = m.M
	c = m.StepsLeft
Kt:
	x = 0
	goto d
rP:
	eE = *(*int64)(unsafe.Add(a, uint32(N)))
	EJ = eE & -4294967296
	if EJ == -523986010112 {
		g9 = 0
		goto cT
	}
	if eE&-2147483648 == -541165879296 {
		g9 = eE & 2147483647
		goto cT
	}
	if EJ == -541165879296 {
		eW = base.F64_convert_i32_s(base.I32_wrap_i64(eE))
		goto by
	}
	if uint64(eE) < 18446743528248705024 {
		goto Ku
	}
	if EJ != -489626271744 {
		goto gi
	}
	Zv = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eE))))
	if Zv&2048 == 0 {
		goto gi
	}
	eW = base.F64_convert_i32_u(int32(uint32(Zv) >> 16))
by:
	if base.F64_lt(eW, float64(0))|base.F64_ge(eW, float64(9.007199254740992e+15)) == 0 {
		goto Kv
	}
	m.StepsLeft = c - 1
	Fn11038(m, r, 596, 0, 1)
	a = m.M
	c = m.StepsLeft
Kw:
	x = 0
	goto d
rL:
	Zt = 25494080
	goto rM
rN:
	Zu = 25493792
	goto rO
cT:
	as5 = -1
	*(*int64)(unsafe.Add(a, uint32(t)+136)) = as5
	EK = *(*int64)(unsafe.Add(a, uint32(C)))
	if EK&-4294967296 == -523986010112 {
		EM = as5
		goto gj
	}
	if EK&-2147483648 == -541165879296 {
		EM = EK & 2147483647
		goto gj
	}
	Zw = t + 136
	aZ0 = m.G0
	nM = aZ0 - 16
	m.G0 = nM
	kK = *(*int64)(unsafe.Add(a, uint32(C)))
	EL = kK & -4294967296
	if EL == -523986010112 {
		goto Kx
	}
	if EL == -541165879296 {
		eY = base.F64_convert_i32_s(base.I32_wrap_i64(kK))
		goto bz
	}
	if uint64(kK) < 18446743528248705024 {
		goto Ky
	}
	if EL != -489626271744 {
		goto gk
	}
	Zx = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(kK))))
	if Zx&2048 == 0 {
		goto gk
	}
	eY = base.F64_convert_i32_u(int32(uint32(Zx) >> 16))
bz:
	if base.F64_lt(eY, float64(0))|base.F64_ge(eY, float64(9.007199254740992e+15)) != 0 {
		goto Kz
	}
	*(*int64)(unsafe.Add(a, uint32(Zw))) = base.I64_trunc_sat_f64_u(eY)
KA:
	xb = 1
gl:
	m.G0 = nM + 16
	if xb == 0 {
		x = 0
		goto d
	}
	bsR = *(*int64)(unsafe.Add(a, uint32(t)+136))
	EM = bsR
gj:
	xc = 8637760
	aZ2 = m.G0
	aX = aZ2 - 32
	m.G0 = aX
	aZ3 = *(*int32)(unsafe.Add(a, uint32(r)+112))
	aZ4 = *(*int32)(unsafe.Add(a, uint32(aZ3)+968))
	if aZ4&-2 == 2 {
		goto cU
	}
	ZA = *(*int32)(unsafe.Add(a, uint32(u)))
	if ZA == 0 {
		goto cU
	}
	aZ5 = *(*int32)(unsafe.Add(a, uint32(ZA)))
	aZ6 = *(*int32)(unsafe.Add(a, uint32(aZ5)))
	aZ7 = *(*int32)(unsafe.Add(a, uint32(aZ6)+4))
	xd = *(*int32)(unsafe.Add(a, uint32(aZ7)))
	if xd == 0 {
		goto cU
	}
	ZB = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if ZB == 0 {
		ZF = 0
		goto gm
	}
	ZC = *(*int32)(unsafe.Add(a, uint32(ZB)))
	if xd != ZC {
		ZF = ZC
		goto gm
	}
cU:
	nN = 0
	*(*int32)(unsafe.Add(a, uint32(aX)+28)) = nN
	*(*uint8)(unsafe.Add(a, uint32(aX)+27)) = uint8(nN)
	m.StepsLeft = c - 1
	aZ8 = Fn6265(m, r, u, g9, EM, aX+28, aX+27)
	a = m.M
	c = m.StepsLeft
	if aZ8 == nN {
		nP = nN
		goto cV
	}
	ZD = *(*int32)(unsafe.Add(a, uint32(u)))
	aZ9 = *(*int32)(unsafe.Add(a, uint32(ZD)))
	a0a = *(*int32)(unsafe.Add(a, uint32(aZ9)))
	nO = *(*int32)(unsafe.Add(a, uint32(a0a)))
	ZE = 0
	if base.B2i32(base.B2i32(nO == 25454080)|base.B2i32(nO == 25454032) == ZE)&base.B2i32(nO != 25454056) == ZE {
		goto KB
	}
	if nO != 25489056 {
		goto gn
	}
KC:
	a0d = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	a0e = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+27)))
	m.StepsLeft = c - 1
	a0f = Fn6267(m, r, u, base.I32_wrap_i64(g9), a0d, a0e, xc)
	a = m.M
	c = m.StepsLeft
	nP = a0f
cV:
	m.G0 = aX + 32
	x = nP
	goto d
Kv:
	g9 = base.I64_trunc_sat_f64_u(eW)
	goto cT
Ku:
	eV = base.F64_reinterpret_i64(eE)
KD:
	if base.F64_eq(eV, float64(0)) != 0 {
		eW = float64(0)
		goto by
	}
	if base.F64_eq(eV, eV) != 0 {
		goto KE
	}
	awf = float64(0)
KF:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(eV)&9223372036854775807) {
		eW = awf
		goto by
	}
	eW = base.F64_add(base.F64_trunc(eV), float64(0))
	goto by
gi:
	m.StepsLeft = c - 1
	aZZ = Fn1672(m, r, N, t+136)
	a = m.M
	c = m.StepsLeft
	if aZZ == 0 {
		goto Kw
	}
	buK = *(*float64)(unsafe.Add(a, uint32(t)+136))
	eV = buK
	goto KD
KE:
	awf = eV
	goto KF
Kx:
	*(*int64)(unsafe.Add(a, uint32(Zw))) = 0
	goto KA
Ky:
	eX = base.F64_reinterpret_i64(kK)
KG:
	if base.F64_eq(eX, float64(0)) != 0 {
		eY = float64(0)
		goto bz
	}
	if base.F64_eq(eX, eX) != 0 {
		goto KH
	}
	awg = float64(0)
KI:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(eX)&9223372036854775807) {
		eY = awg
		goto bz
	}
	eY = base.F64_add(base.F64_trunc(eX), float64(0))
	goto bz
gk:
	Zy = 0
	m.StepsLeft = c - 1
	aZ1 = Fn1672(m, r, C, nM+8)
	a = m.M
	c = m.StepsLeft
	if aZ1 == Zy {
		xb = Zy
		goto gl
	}
	buL = *(*float64)(unsafe.Add(a, uint32(nM)+8))
	eX = buL
	goto KG
KH:
	awg = eX
	goto KI
Kz:
	Zz = 0
	m.StepsLeft = c - 1
	Fn1069(m, r, 596, Zz)
	a = m.M
	c = m.StepsLeft
	xb = Zz
	goto gl
gm:
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = xd
	*(*int32)(unsafe.Add(a, uint32(aX))) = ZF
	m.StepsLeft = c - 1
	a0i = Fn10873(m, 8532912, aX)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = a0i
	base.Wasm_trap_unreachable()
	for {
	}
gn:
	a0g = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	m.StepsLeft = c - 1
	a0h = Fn6168(m, r, u, base.I32_wrap_i64(g9), a0g, xc)
	a = m.M
	c = m.StepsLeft
	nP = a0h
	goto cV
KB:
	as6 = *(*int64)(unsafe.Add(a, uint32(ZD+40)))
	if base.B2i32(as6&16 == 0) == 0 {
		goto KC
	}
	if as6&128 == 0 {
		goto gn
	}
	a0b = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	m.StepsLeft = c - 1
	a0c = Fn6266(m, r, u, base.I32_wrap_i64(g9), a0b, xc)
	a = m.M
	c = m.StepsLeft
	nP = a0c
	goto cV
cS:
	as7 = -1
	*(*int64)(unsafe.Add(a, uint32(t)+136)) = as7
	EO = *(*int64)(unsafe.Add(a, uint32(C)))
	if EO&-4294967296 == -523986010112 {
		EQ = as7
		goto gp
	}
	if EO&-2147483648 == -541165879296 {
		EQ = EO & 2147483647
		goto gp
	}
	ZH = t + 136
	a0k = m.G0
	nQ = a0k - 16
	m.G0 = nQ
	kL = *(*int64)(unsafe.Add(a, uint32(C)))
	EP = kL & -4294967296
	if EP == -523986010112 {
		goto KJ
	}
	if EP == -541165879296 {
		e2 = base.F64_convert_i32_s(base.I32_wrap_i64(kL))
		goto bA
	}
	if uint64(kL) < 18446743528248705024 {
		goto KK
	}
	if EP != -489626271744 {
		goto gq
	}
	ZI = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(kL))))
	if ZI&2048 == 0 {
		goto gq
	}
	e2 = base.F64_convert_i32_u(int32(uint32(ZI) >> 16))
bA:
	if base.F64_lt(e2, float64(0))|base.F64_ge(e2, float64(9.007199254740992e+15)) != 0 {
		goto KL
	}
	*(*int64)(unsafe.Add(a, uint32(ZH))) = base.I64_trunc_sat_f64_u(e2)
KM:
	xe = 1
gr:
	m.G0 = nQ + 16
	if xe == 0 {
		x = 0
		goto d
	}
	bsS = *(*int64)(unsafe.Add(a, uint32(t)+136))
	EQ = bsS
gp:
	xf = 8637760
	a0m = m.G0
	aY = a0m - 32
	m.G0 = aY
	a0n = *(*int32)(unsafe.Add(a, uint32(r)+112))
	a0o = *(*int32)(unsafe.Add(a, uint32(a0n)+968))
	if a0o&-2 == 2 {
		goto cW
	}
	ZL = *(*int32)(unsafe.Add(a, uint32(u)))
	if ZL == 0 {
		goto cW
	}
	a0p = *(*int32)(unsafe.Add(a, uint32(ZL)))
	a0q = *(*int32)(unsafe.Add(a, uint32(a0p)))
	a0r = *(*int32)(unsafe.Add(a, uint32(a0q)+4))
	xg = *(*int32)(unsafe.Add(a, uint32(a0r)))
	if xg == 0 {
		goto cW
	}
	ZM = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if ZM == 0 {
		ZQ = 0
		goto gs
	}
	ZN = *(*int32)(unsafe.Add(a, uint32(ZM)))
	if xg != ZN {
		ZQ = ZN
		goto gs
	}
cW:
	nR = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+28)) = nR
	*(*uint8)(unsafe.Add(a, uint32(aY)+27)) = uint8(nR)
	m.StepsLeft = c - 1
	a0s = Fn6300(m, r, u, ha, EQ, aY+28, aY+27)
	a = m.M
	c = m.StepsLeft
	if a0s == nR {
		nT = nR
		goto cX
	}
	ZO = *(*int32)(unsafe.Add(a, uint32(u)))
	a0t = *(*int32)(unsafe.Add(a, uint32(ZO)))
	a0u = *(*int32)(unsafe.Add(a, uint32(a0t)))
	nS = *(*int32)(unsafe.Add(a, uint32(a0u)))
	ZP = 0
	if base.B2i32(base.B2i32(nS == 25454080)|base.B2i32(nS == 25454032) == ZP)&base.B2i32(nS != 25454056) == ZP {
		goto KN
	}
	if nS != 25489056 {
		goto gt
	}
KO:
	a0x = *(*int32)(unsafe.Add(a, uint32(aY)+28))
	a0y = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+27)))
	m.StepsLeft = c - 1
	a0z = Fn6302(m, r, u, base.I32_wrap_i64(ha), a0x, a0y, xf)
	a = m.M
	c = m.StepsLeft
	nT = a0z
cX:
	m.G0 = aY + 32
	x = nT
	goto d
Ks:
	ha = base.I64_trunc_sat_f64_u(e0)
	goto cS
Kr:
	eZ = base.F64_reinterpret_i64(eF)
KP:
	if base.F64_eq(eZ, float64(0)) != 0 {
		e0 = float64(0)
		goto bx
	}
	if base.F64_eq(eZ, eZ) != 0 {
		goto KQ
	}
	awh = float64(0)
KR:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(eZ)&9223372036854775807) {
		e0 = awh
		goto bx
	}
	e0 = base.F64_add(base.F64_trunc(eZ), float64(0))
	goto bx
gh:
	m.StepsLeft = c - 1
	a0j = Fn1672(m, r, N, t+136)
	a = m.M
	c = m.StepsLeft
	if a0j == 0 {
		goto Kt
	}
	buM = *(*float64)(unsafe.Add(a, uint32(t)+136))
	eZ = buM
	goto KP
KQ:
	awh = eZ
	goto KR
KJ:
	*(*int64)(unsafe.Add(a, uint32(ZH))) = 0
	goto KM
KK:
	e1 = base.F64_reinterpret_i64(kL)
KS:
	if base.F64_eq(e1, float64(0)) != 0 {
		e2 = float64(0)
		goto bA
	}
	if base.F64_eq(e1, e1) != 0 {
		goto KT
	}
	awi = float64(0)
KU:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(e1)&9223372036854775807) {
		e2 = awi
		goto bA
	}
	e2 = base.F64_add(base.F64_trunc(e1), float64(0))
	goto bA
gq:
	ZJ = 0
	m.StepsLeft = c - 1
	a0l = Fn1672(m, r, C, nQ+8)
	a = m.M
	c = m.StepsLeft
	if a0l == ZJ {
		xe = ZJ
		goto gr
	}
	buN = *(*float64)(unsafe.Add(a, uint32(nQ)+8))
	e1 = buN
	goto KS
KT:
	awi = e1
	goto KU
KL:
	ZK = 0
	m.StepsLeft = c - 1
	Fn1069(m, r, 596, ZK)
	a = m.M
	c = m.StepsLeft
	xe = ZK
	goto gr
gs:
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = xg
	*(*int32)(unsafe.Add(a, uint32(aY))) = ZQ
	m.StepsLeft = c - 1
	a0C = Fn10873(m, 8532912, aY)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = a0C
	base.Wasm_trap_unreachable()
	for {
	}
gt:
	a0A = *(*int32)(unsafe.Add(a, uint32(aY)+28))
	m.StepsLeft = c - 1
	a0B = Fn6170(m, r, u, base.I32_wrap_i64(ha), a0A, xf)
	a = m.M
	c = m.StepsLeft
	nT = a0B
	goto cX
KN:
	as8 = *(*int64)(unsafe.Add(a, uint32(ZO+40)))
	if base.B2i32(as8&16 == 0) == 0 {
		goto KO
	}
	if as8&128 == 0 {
		goto gt
	}
	a0v = *(*int32)(unsafe.Add(a, uint32(aY)+28))
	m.StepsLeft = c - 1
	a0w = Fn6301(m, r, u, base.I32_wrap_i64(ha), a0v, xf)
	a = m.M
	c = m.StepsLeft
	nT = a0w
	goto cX
gf:
	as9 = -1
	*(*int64)(unsafe.Add(a, uint32(t)+136)) = as9
	ET = *(*int64)(unsafe.Add(a, uint32(C)))
	if ET&-4294967296 == -523986010112 {
		EV = as9
		goto gu
	}
	if ET&-2147483648 == -541165879296 {
		EV = ET & 2147483647
		goto gu
	}
	ZS = t + 136
	a0E = m.G0
	nU = a0E - 16
	m.G0 = nU
	kN = *(*int64)(unsafe.Add(a, uint32(C)))
	EU = kN & -4294967296
	if EU == -523986010112 {
		goto KV
	}
	if EU == -541165879296 {
		e6 = base.F64_convert_i32_s(base.I32_wrap_i64(kN))
		goto bB
	}
	if uint64(kN) < 18446743528248705024 {
		goto KW
	}
	if EU != -489626271744 {
		goto gv
	}
	ZT = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(kN))))
	if ZT&2048 == 0 {
		goto gv
	}
	e6 = base.F64_convert_i32_u(int32(uint32(ZT) >> 16))
bB:
	if base.F64_lt(e6, float64(0))|base.F64_ge(e6, float64(9.007199254740992e+15)) != 0 {
		goto KX
	}
	*(*int64)(unsafe.Add(a, uint32(ZS))) = base.I64_trunc_sat_f64_u(e6)
KY:
	xh = 1
gw:
	m.G0 = nU + 16
	if xh == 0 {
		x = 0
		goto d
	}
	bsT = *(*int64)(unsafe.Add(a, uint32(t)+136))
	EV = bsT
gu:
	xi = 8637760
	a0G = m.G0
	aZ = a0G - 32
	m.G0 = aZ
	a0H = *(*int32)(unsafe.Add(a, uint32(r)+112))
	a0I = *(*int32)(unsafe.Add(a, uint32(a0H)+968))
	if a0I&-2 == 2 {
		goto cY
	}
	ZW = *(*int32)(unsafe.Add(a, uint32(u)))
	if ZW == 0 {
		goto cY
	}
	a0J = *(*int32)(unsafe.Add(a, uint32(ZW)))
	a0K = *(*int32)(unsafe.Add(a, uint32(a0J)))
	a0L = *(*int32)(unsafe.Add(a, uint32(a0K)+4))
	xj = *(*int32)(unsafe.Add(a, uint32(a0L)))
	if xj == 0 {
		goto cY
	}
	ZX = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if ZX == 0 {
		Z1 = 0
		goto gx
	}
	ZY = *(*int32)(unsafe.Add(a, uint32(ZX)))
	if xj != ZY {
		Z1 = ZY
		goto gx
	}
cY:
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(aZ)+28)) = nV
	*(*uint8)(unsafe.Add(a, uint32(aZ)+27)) = uint8(nV)
	m.StepsLeft = c - 1
	a0M = Fn6268(m, r, u, kM, EV, aZ+28, aZ+27)
	a = m.M
	c = m.StepsLeft
	if a0M == nV {
		nX = nV
		goto cZ
	}
	ZZ = *(*int32)(unsafe.Add(a, uint32(u)))
	a0N = *(*int32)(unsafe.Add(a, uint32(ZZ)))
	a0O = *(*int32)(unsafe.Add(a, uint32(a0N)))
	nW = *(*int32)(unsafe.Add(a, uint32(a0O)))
	Z0 = 0
	if base.B2i32(base.B2i32(nW == 25454080)|base.B2i32(nW == 25454032) == Z0)&base.B2i32(nW != 25454056) == Z0 {
		goto KZ
	}
	if nW != 25489056 {
		goto gy
	}
K0:
	a0R = *(*int32)(unsafe.Add(a, uint32(aZ)+28))
	a0S = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+27)))
	m.StepsLeft = c - 1
	a0T = Fn6270(m, r, u, base.I32_wrap_i64(kM), a0R, a0S, xi)
	a = m.M
	c = m.StepsLeft
	nX = a0T
cZ:
	m.G0 = aZ + 32
	x = nX
	goto d
Kn:
	ES = eG & 2147483647
K1:
	if ES&1 == 0 {
		kM = ES
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 8578224
	*(*int32)(unsafe.Add(a, uint32(t))) = 8574734
	m.StepsLeft = c - 1
	Fn11038(m, r, 606, t, 1)
	a = m.M
	c = m.StepsLeft
	x = 0
	goto d
Kp:
	ES = base.I64_trunc_sat_f64_u(e4)
	goto K1
Ko:
	e3 = base.F64_reinterpret_i64(eG)
K2:
	if base.F64_eq(e3, float64(0)) != 0 {
		e4 = float64(0)
		goto bw
	}
	if base.F64_eq(e3, e3) != 0 {
		goto K3
	}
	awj = float64(0)
K4:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(e3)&9223372036854775807) {
		e4 = awj
		goto bw
	}
	e4 = base.F64_add(base.F64_trunc(e3), float64(0))
	goto bw
gg:
	m.StepsLeft = c - 1
	a0D = Fn1672(m, r, N, t+136)
	a = m.M
	c = m.StepsLeft
	if a0D == 0 {
		goto Kq
	}
	buO = *(*float64)(unsafe.Add(a, uint32(t)+136))
	e3 = buO
	goto K2
K3:
	awj = e3
	goto K4
KV:
	*(*int64)(unsafe.Add(a, uint32(ZS))) = 0
	goto KY
KW:
	e5 = base.F64_reinterpret_i64(kN)
K5:
	if base.F64_eq(e5, float64(0)) != 0 {
		e6 = float64(0)
		goto bB
	}
	if base.F64_eq(e5, e5) != 0 {
		goto K6
	}
	awk = float64(0)
K7:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(e5)&9223372036854775807) {
		e6 = awk
		goto bB
	}
	e6 = base.F64_add(base.F64_trunc(e5), float64(0))
	goto bB
gv:
	ZU = 0
	m.StepsLeft = c - 1
	a0F = Fn1672(m, r, C, nU+8)
	a = m.M
	c = m.StepsLeft
	if a0F == ZU {
		xh = ZU
		goto gw
	}
	buP = *(*float64)(unsafe.Add(a, uint32(nU)+8))
	e5 = buP
	goto K5
K6:
	awk = e5
	goto K7
KX:
	ZV = 0
	m.StepsLeft = c - 1
	Fn1069(m, r, 596, ZV)
	a = m.M
	c = m.StepsLeft
	xh = ZV
	goto gw
gx:
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = xj
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Z1
	m.StepsLeft = c - 1
	a0W = Fn10873(m, 8532912, aZ)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = a0W
	base.Wasm_trap_unreachable()
	for {
	}
gy:
	a0U = *(*int32)(unsafe.Add(a, uint32(aZ)+28))
	m.StepsLeft = c - 1
	a0V = Fn6172(m, r, u, base.I32_wrap_i64(kM), a0U, xi)
	a = m.M
	c = m.StepsLeft
	nX = a0V
	goto cZ
KZ:
	ata = *(*int64)(unsafe.Add(a, uint32(ZZ+40)))
	if base.B2i32(ata&16 == 0) == 0 {
		goto K0
	}
	if ata&128 == 0 {
		goto gy
	}
	a0P = *(*int32)(unsafe.Add(a, uint32(aZ)+28))
	m.StepsLeft = c - 1
	a0Q = Fn6269(m, r, u, base.I32_wrap_i64(kM), a0P, xi)
	a = m.M
	c = m.StepsLeft
	nX = a0Q
	goto cZ
gd:
	atb = -1
	*(*int64)(unsafe.Add(a, uint32(t)+136)) = atb
	EY = *(*int64)(unsafe.Add(a, uint32(C)))
	if EY&-4294967296 == -523986010112 {
		E0 = atb
		goto gz
	}
	if EY&-2147483648 == -541165879296 {
		E0 = EY & 2147483647
		goto gz
	}
	Z3 = t + 136
	a0Y = m.G0
	nY = a0Y - 16
	m.G0 = nY
	kP = *(*int64)(unsafe.Add(a, uint32(C)))
	EZ = kP & -4294967296
	if EZ == -523986010112 {
		goto K8
	}
	if EZ == -541165879296 {
		fa = base.F64_convert_i32_s(base.I32_wrap_i64(kP))
		goto bC
	}
	if uint64(kP) < 18446743528248705024 {
		goto K9
	}
	if EZ != -489626271744 {
		goto gA
	}
	Z4 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(kP))))
	if Z4&2048 == 0 {
		goto gA
	}
	fa = base.F64_convert_i32_u(int32(uint32(Z4) >> 16))
bC:
	if base.F64_lt(fa, float64(0))|base.F64_ge(fa, float64(9.007199254740992e+15)) != 0 {
		goto La
	}
	*(*int64)(unsafe.Add(a, uint32(Z3))) = base.I64_trunc_sat_f64_u(fa)
Lb:
	xk = 1
gB:
	m.G0 = nY + 16
	if xk == 0 {
		x = 0
		goto d
	}
	bsU = *(*int64)(unsafe.Add(a, uint32(t)+136))
	E0 = bsU
gz:
	xl = 8637760
	a00 = m.G0
	a0 = a00 - 32
	m.G0 = a0
	a01 = *(*int32)(unsafe.Add(a, uint32(r)+112))
	a02 = *(*int32)(unsafe.Add(a, uint32(a01)+968))
	if a02&-2 == 2 {
		goto c0
	}
	Z7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if Z7 == 0 {
		goto c0
	}
	a03 = *(*int32)(unsafe.Add(a, uint32(Z7)))
	a04 = *(*int32)(unsafe.Add(a, uint32(a03)))
	a05 = *(*int32)(unsafe.Add(a, uint32(a04)+4))
	xm = *(*int32)(unsafe.Add(a, uint32(a05)))
	if xm == 0 {
		goto c0
	}
	Z8 = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if Z8 == 0 {
		aac = 0
		goto gC
	}
	Z9 = *(*int32)(unsafe.Add(a, uint32(Z8)))
	if xm != Z9 {
		aac = Z9
		goto gC
	}
c0:
	nZ = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+28)) = nZ
	*(*uint8)(unsafe.Add(a, uint32(a0)+27)) = uint8(nZ)
	m.StepsLeft = c - 1
	a06 = Fn6271(m, r, u, kO, E0, a0+28, a0+27)
	a = m.M
	c = m.StepsLeft
	if a06 == nZ {
		n1 = nZ
		goto c1
	}
	aaa = *(*int32)(unsafe.Add(a, uint32(u)))
	a07 = *(*int32)(unsafe.Add(a, uint32(aaa)))
	a08 = *(*int32)(unsafe.Add(a, uint32(a07)))
	n0 = *(*int32)(unsafe.Add(a, uint32(a08)))
	aab = 0
	if base.B2i32(base.B2i32(n0 == 25454080)|base.B2i32(n0 == 25454032) == aab)&base.B2i32(n0 != 25454056) == aab {
		goto Lc
	}
	if n0 != 25489056 {
		goto gD
	}
Ld:
	a1b = *(*int32)(unsafe.Add(a, uint32(a0)+28))
	a1c = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+27)))
	m.StepsLeft = c - 1
	a1d = Fn6273(m, r, u, base.I32_wrap_i64(kO), a1b, a1c, xl)
	a = m.M
	c = m.StepsLeft
	n1 = a1d
c1:
	m.G0 = a0 + 32
	x = n1
	goto d
Kj:
	EX = eH & 2147483647
Le:
	if EX&1 == 0 {
		kO = EX
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 8578224
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 8574681
	m.StepsLeft = c - 1
	Fn11038(m, r, 606, t+16, 1)
	a = m.M
	c = m.StepsLeft
	x = 0
	goto d
Kl:
	EX = base.I64_trunc_sat_f64_u(e8)
	goto Le
Kk:
	e7 = base.F64_reinterpret_i64(eH)
Lf:
	if base.F64_eq(e7, float64(0)) != 0 {
		e8 = float64(0)
		goto bv
	}
	if base.F64_eq(e7, e7) != 0 {
		goto Lg
	}
	awl = float64(0)
Lh:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(e7)&9223372036854775807) {
		e8 = awl
		goto bv
	}
	e8 = base.F64_add(base.F64_trunc(e7), float64(0))
	goto bv
ge:
	m.StepsLeft = c - 1
	a0X = Fn1672(m, r, N, t+136)
	a = m.M
	c = m.StepsLeft
	if a0X == 0 {
		goto Km
	}
	buQ = *(*float64)(unsafe.Add(a, uint32(t)+136))
	e7 = buQ
	goto Lf
Lg:
	awl = e7
	goto Lh
K8:
	*(*int64)(unsafe.Add(a, uint32(Z3))) = 0
	goto Lb
K9:
	e9 = base.F64_reinterpret_i64(kP)
Li:
	if base.F64_eq(e9, float64(0)) != 0 {
		fa = float64(0)
		goto bC
	}
	if base.F64_eq(e9, e9) != 0 {
		goto Lj
	}
	awm = float64(0)
Lk:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(e9)&9223372036854775807) {
		fa = awm
		goto bC
	}
	fa = base.F64_add(base.F64_trunc(e9), float64(0))
	goto bC
gA:
	Z5 = 0
	m.StepsLeft = c - 1
	a0Z = Fn1672(m, r, C, nY+8)
	a = m.M
	c = m.StepsLeft
	if a0Z == Z5 {
		xk = Z5
		goto gB
	}
	buR = *(*float64)(unsafe.Add(a, uint32(nY)+8))
	e9 = buR
	goto Li
Lj:
	awm = e9
	goto Lk
La:
	Z6 = 0
	m.StepsLeft = c - 1
	Fn1069(m, r, 596, Z6)
	a = m.M
	c = m.StepsLeft
	xk = Z6
	goto gB
gC:
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = xm
	*(*int32)(unsafe.Add(a, uint32(a0))) = aac
	m.StepsLeft = c - 1
	a1g = Fn10873(m, 8532912, a0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = a1g
	base.Wasm_trap_unreachable()
	for {
	}
gD:
	a1e = *(*int32)(unsafe.Add(a, uint32(a0)+28))
	m.StepsLeft = c - 1
	a1f = Fn6174(m, r, u, base.I32_wrap_i64(kO), a1e, xl)
	a = m.M
	c = m.StepsLeft
	n1 = a1f
	goto c1
Lc:
	atc = *(*int64)(unsafe.Add(a, uint32(aaa+40)))
	if base.B2i32(atc&16 == 0) == 0 {
		goto Ld
	}
	if atc&128 == 0 {
		goto gD
	}
	a09 = *(*int32)(unsafe.Add(a, uint32(a0)+28))
	m.StepsLeft = c - 1
	a1a = Fn6272(m, r, u, base.I32_wrap_i64(kO), a09, xl)
	a = m.M
	c = m.StepsLeft
	n1 = a1a
	goto c1
gb:
	atd = -1
	*(*int64)(unsafe.Add(a, uint32(t)+136)) = atd
	E3 = *(*int64)(unsafe.Add(a, uint32(C)))
	if E3&-4294967296 == -523986010112 {
		E5 = atd
		goto gE
	}
	if E3&-2147483648 == -541165879296 {
		E5 = E3 & 2147483647
		goto gE
	}
	aae = t + 136
	a1i = m.G0
	n2 = a1i - 16
	m.G0 = n2
	kR = *(*int64)(unsafe.Add(a, uint32(C)))
	E4 = kR & -4294967296
	if E4 == -523986010112 {
		goto Ll
	}
	if E4 == -541165879296 {
		fe = base.F64_convert_i32_s(base.I32_wrap_i64(kR))
		goto bD
	}
	if uint64(kR) < 18446743528248705024 {
		goto Lm
	}
	if E4 != -489626271744 {
		goto gF
	}
	aaf = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(kR))))
	if aaf&2048 == 0 {
		goto gF
	}
	fe = base.F64_convert_i32_u(int32(uint32(aaf) >> 16))
bD:
	if base.F64_lt(fe, float64(0))|base.F64_ge(fe, float64(9.007199254740992e+15)) != 0 {
		goto Ln
	}
	*(*int64)(unsafe.Add(a, uint32(aae))) = base.I64_trunc_sat_f64_u(fe)
Lo:
	xn = 1
gG:
	m.G0 = n2 + 16
	if xn == 0 {
		x = 0
		goto d
	}
	bsV = *(*int64)(unsafe.Add(a, uint32(t)+136))
	E5 = bsV
gE:
	xo = 8637760
	a1k = m.G0
	a1 = a1k - 32
	m.G0 = a1
	a1l = *(*int32)(unsafe.Add(a, uint32(r)+112))
	a1m = *(*int32)(unsafe.Add(a, uint32(a1l)+968))
	if a1m&-2 == 2 {
		goto c2
	}
	aai = *(*int32)(unsafe.Add(a, uint32(u)))
	if aai == 0 {
		goto c2
	}
	a1n = *(*int32)(unsafe.Add(a, uint32(aai)))
	a1o = *(*int32)(unsafe.Add(a, uint32(a1n)))
	a1p = *(*int32)(unsafe.Add(a, uint32(a1o)+4))
	xp = *(*int32)(unsafe.Add(a, uint32(a1p)))
	if xp == 0 {
		goto c2
	}
	aaj = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if aaj == 0 {
		aan = 0
		goto gH
	}
	aak = *(*int32)(unsafe.Add(a, uint32(aaj)))
	if xp != aak {
		aan = aak
		goto gH
	}
c2:
	n3 = 0
	*(*int32)(unsafe.Add(a, uint32(a1)+28)) = n3
	*(*uint8)(unsafe.Add(a, uint32(a1)+27)) = uint8(n3)
	m.StepsLeft = c - 1
	a1q = Fn6274(m, r, u, kQ, E5, a1+28, a1+27)
	a = m.M
	c = m.StepsLeft
	if a1q == n3 {
		n5 = n3
		goto c3
	}
	aal = *(*int32)(unsafe.Add(a, uint32(u)))
	a1r = *(*int32)(unsafe.Add(a, uint32(aal)))
	a1s = *(*int32)(unsafe.Add(a, uint32(a1r)))
	n4 = *(*int32)(unsafe.Add(a, uint32(a1s)))
	aam = 0
	if base.B2i32(base.B2i32(n4 == 25454080)|base.B2i32(n4 == 25454032) == aam)&base.B2i32(n4 != 25454056) == aam {
		goto Lp
	}
	if n4 != 25489056 {
		goto gI
	}
Lq:
	a1v = *(*int32)(unsafe.Add(a, uint32(a1)+28))
	a1w = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+27)))
	m.StepsLeft = c - 1
	a1x = Fn6276(m, r, u, base.I32_wrap_i64(kQ), a1v, a1w, xo)
	a = m.M
	c = m.StepsLeft
	n5 = a1x
c3:
	m.G0 = a1 + 32
	x = n5
	goto d
Kf:
	E2 = eI & 2147483647
Lr:
	if E2&3 == 0 {
		kQ = E2
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = 8576576
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = 8577728
	m.StepsLeft = c - 1
	Fn11038(m, r, 606, t+32, 1)
	a = m.M
	c = m.StepsLeft
	x = 0
	goto d
Kh:
	E2 = base.I64_trunc_sat_f64_u(fc)
	goto Lr
Kg:
	fb = base.F64_reinterpret_i64(eI)
Ls:
	if base.F64_eq(fb, float64(0)) != 0 {
		fc = float64(0)
		goto bu
	}
	if base.F64_eq(fb, fb) != 0 {
		goto Lt
	}
	awn = float64(0)
Lu:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(fb)&9223372036854775807) {
		fc = awn
		goto bu
	}
	fc = base.F64_add(base.F64_trunc(fb), float64(0))
	goto bu
gc:
	m.StepsLeft = c - 1
	a1h = Fn1672(m, r, N, t+136)
	a = m.M
	c = m.StepsLeft
	if a1h == 0 {
		goto Ki
	}
	buS = *(*float64)(unsafe.Add(a, uint32(t)+136))
	fb = buS
	goto Ls
Lt:
	awn = fb
	goto Lu
Ll:
	*(*int64)(unsafe.Add(a, uint32(aae))) = 0
	goto Lo
Lm:
	fd = base.F64_reinterpret_i64(kR)
Lv:
	if base.F64_eq(fd, float64(0)) != 0 {
		fe = float64(0)
		goto bD
	}
	if base.F64_eq(fd, fd) != 0 {
		goto Lw
	}
	awo = float64(0)
Lx:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(fd)&9223372036854775807) {
		fe = awo
		goto bD
	}
	fe = base.F64_add(base.F64_trunc(fd), float64(0))
	goto bD
gF:
	aag = 0
	m.StepsLeft = c - 1
	a1j = Fn1672(m, r, C, n2+8)
	a = m.M
	c = m.StepsLeft
	if a1j == aag {
		xn = aag
		goto gG
	}
	buT = *(*float64)(unsafe.Add(a, uint32(n2)+8))
	fd = buT
	goto Lv
Lw:
	awo = fd
	goto Lx
Ln:
	aah = 0
	m.StepsLeft = c - 1
	Fn1069(m, r, 596, aah)
	a = m.M
	c = m.StepsLeft
	xn = aah
	goto gG
gH:
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = xp
	*(*int32)(unsafe.Add(a, uint32(a1))) = aan
	m.StepsLeft = c - 1
	a1A = Fn10873(m, 8532912, a1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = a1A
	base.Wasm_trap_unreachable()
	for {
	}
gI:
	a1y = *(*int32)(unsafe.Add(a, uint32(a1)+28))
	m.StepsLeft = c - 1
	a1z = Fn6176(m, r, u, base.I32_wrap_i64(kQ), a1y, xo)
	a = m.M
	c = m.StepsLeft
	n5 = a1z
	goto c3
Lp:
	ate = *(*int64)(unsafe.Add(a, uint32(aal+40)))
	if base.B2i32(ate&16 == 0) == 0 {
		goto Lq
	}
	if ate&128 == 0 {
		goto gI
	}
	a1t = *(*int32)(unsafe.Add(a, uint32(a1)+28))
	m.StepsLeft = c - 1
	a1u = Fn6275(m, r, u, base.I32_wrap_i64(kQ), a1t, xo)
	a = m.M
	c = m.StepsLeft
	n5 = a1u
	goto c3
f9:
	atf = -1
	*(*int64)(unsafe.Add(a, uint32(t)+136)) = atf
	E8 = *(*int64)(unsafe.Add(a, uint32(C)))
	if E8&-4294967296 == -523986010112 {
		Fa = atf
		goto gJ
	}
	if E8&-2147483648 == -541165879296 {
		Fa = E8 & 2147483647
		goto gJ
	}
	aap = t + 136
	a1C = m.G0
	n6 = a1C - 16
	m.G0 = n6
	kT = *(*int64)(unsafe.Add(a, uint32(C)))
	E9 = kT & -4294967296
	if E9 == -523986010112 {
		goto Ly
	}
	if E9 == -541165879296 {
		fi = base.F64_convert_i32_s(base.I32_wrap_i64(kT))
		goto bE
	}
	if uint64(kT) < 18446743528248705024 {
		goto Lz
	}
	if E9 != -489626271744 {
		goto gK
	}
	aaq = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(kT))))
	if aaq&2048 == 0 {
		goto gK
	}
	fi = base.F64_convert_i32_u(int32(uint32(aaq) >> 16))
bE:
	if base.F64_lt(fi, float64(0))|base.F64_ge(fi, float64(9.007199254740992e+15)) != 0 {
		goto LA
	}
	*(*int64)(unsafe.Add(a, uint32(aap))) = base.I64_trunc_sat_f64_u(fi)
LB:
	xq = 1
gL:
	m.G0 = n6 + 16
	if xq == 0 {
		x = 0
		goto d
	}
	bsW = *(*int64)(unsafe.Add(a, uint32(t)+136))
	Fa = bsW
gJ:
	xr = 8637760
	a1E = m.G0
	a2 = a1E - 32
	m.G0 = a2
	a1F = *(*int32)(unsafe.Add(a, uint32(r)+112))
	a1G = *(*int32)(unsafe.Add(a, uint32(a1F)+968))
	if a1G&-2 == 2 {
		goto c4
	}
	aat = *(*int32)(unsafe.Add(a, uint32(u)))
	if aat == 0 {
		goto c4
	}
	a1H = *(*int32)(unsafe.Add(a, uint32(aat)))
	a1I = *(*int32)(unsafe.Add(a, uint32(a1H)))
	a1J = *(*int32)(unsafe.Add(a, uint32(a1I)+4))
	xs = *(*int32)(unsafe.Add(a, uint32(a1J)))
	if xs == 0 {
		goto c4
	}
	aau = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if aau == 0 {
		aay = 0
		goto gM
	}
	aav = *(*int32)(unsafe.Add(a, uint32(aau)))
	if xs != aav {
		aay = aav
		goto gM
	}
c4:
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(a2)+28)) = n7
	*(*uint8)(unsafe.Add(a, uint32(a2)+27)) = uint8(n7)
	m.StepsLeft = c - 1
	a1K = Fn6277(m, r, u, kS, Fa, a2+28, a2+27)
	a = m.M
	c = m.StepsLeft
	if a1K == n7 {
		n9 = n7
		goto c5
	}
	aaw = *(*int32)(unsafe.Add(a, uint32(u)))
	a1L = *(*int32)(unsafe.Add(a, uint32(aaw)))
	a1M = *(*int32)(unsafe.Add(a, uint32(a1L)))
	n8 = *(*int32)(unsafe.Add(a, uint32(a1M)))
	aax = 0
	if base.B2i32(base.B2i32(n8 == 25454080)|base.B2i32(n8 == 25454032) == aax)&base.B2i32(n8 != 25454056) == aax {
		goto LC
	}
	if n8 != 25489056 {
		goto gN
	}
LD:
	a1P = *(*int32)(unsafe.Add(a, uint32(a2)+28))
	a1Q = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+27)))
	m.StepsLeft = c - 1
	a1R = Fn6279(m, r, u, base.I32_wrap_i64(kS), a1P, a1Q, xr)
	a = m.M
	c = m.StepsLeft
	n9 = a1R
c5:
	m.G0 = a2 + 32
	x = n9
	goto d
Kb:
	E7 = eJ & 2147483647
LE:
	if E7&3 == 0 {
		kS = E7
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = 8576576
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = 8577243
	m.StepsLeft = c - 1
	Fn11038(m, r, 606, t+48, 1)
	a = m.M
	c = m.StepsLeft
	x = 0
	goto d
Kd:
	E7 = base.I64_trunc_sat_f64_u(fg)
	goto LE
Kc:
	ff = base.F64_reinterpret_i64(eJ)
LF:
	if base.F64_eq(ff, float64(0)) != 0 {
		fg = float64(0)
		goto bt
	}
	if base.F64_eq(ff, ff) != 0 {
		goto LG
	}
	awp = float64(0)
LH:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(ff)&9223372036854775807) {
		fg = awp
		goto bt
	}
	fg = base.F64_add(base.F64_trunc(ff), float64(0))
	goto bt
ga:
	m.StepsLeft = c - 1
	a1B = Fn1672(m, r, N, t+136)
	a = m.M
	c = m.StepsLeft
	if a1B == 0 {
		goto Ke
	}
	buU = *(*float64)(unsafe.Add(a, uint32(t)+136))
	ff = buU
	goto LF
LG:
	awp = ff
	goto LH
Ly:
	*(*int64)(unsafe.Add(a, uint32(aap))) = 0
	goto LB
Lz:
	fh = base.F64_reinterpret_i64(kT)
LI:
	if base.F64_eq(fh, float64(0)) != 0 {
		fi = float64(0)
		goto bE
	}
	if base.F64_eq(fh, fh) != 0 {
		goto LJ
	}
	awq = float64(0)
LK:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(fh)&9223372036854775807) {
		fi = awq
		goto bE
	}
	fi = base.F64_add(base.F64_trunc(fh), float64(0))
	goto bE
gK:
	aar = 0
	m.StepsLeft = c - 1
	a1D = Fn1672(m, r, C, n6+8)
	a = m.M
	c = m.StepsLeft
	if a1D == aar {
		xq = aar
		goto gL
	}
	buV = *(*float64)(unsafe.Add(a, uint32(n6)+8))
	fh = buV
	goto LI
LJ:
	awq = fh
	goto LK
LA:
	aas = 0
	m.StepsLeft = c - 1
	Fn1069(m, r, 596, aas)
	a = m.M
	c = m.StepsLeft
	xq = aas
	goto gL
gM:
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = xs
	*(*int32)(unsafe.Add(a, uint32(a2))) = aay
	m.StepsLeft = c - 1
	a1U = Fn10873(m, 8532912, a2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = a1U
	base.Wasm_trap_unreachable()
	for {
	}
gN:
	a1S = *(*int32)(unsafe.Add(a, uint32(a2)+28))
	m.StepsLeft = c - 1
	a1T = Fn6178(m, r, u, base.I32_wrap_i64(kS), a1S, xr)
	a = m.M
	c = m.StepsLeft
	n9 = a1T
	goto c5
LC:
	atg = *(*int64)(unsafe.Add(a, uint32(aaw+40)))
	if base.B2i32(atg&16 == 0) == 0 {
		goto LD
	}
	if atg&128 == 0 {
		goto gN
	}
	a1N = *(*int32)(unsafe.Add(a, uint32(a2)+28))
	m.StepsLeft = c - 1
	a1O = Fn6278(m, r, u, base.I32_wrap_i64(kS), a1N, xr)
	a = m.M
	c = m.StepsLeft
	n9 = a1O
	goto c5
f7:
	ath = -1
	*(*int64)(unsafe.Add(a, uint32(t)+136)) = ath
	Fd = *(*int64)(unsafe.Add(a, uint32(C)))
	if Fd&-4294967296 == -523986010112 {
		Ff = ath
		goto gO
	}
	if Fd&-2147483648 == -541165879296 {
		Ff = Fd & 2147483647
		goto gO
	}
	aaA = t + 136
	a1W = m.G0
	oa = a1W - 16
	m.G0 = oa
	kV = *(*int64)(unsafe.Add(a, uint32(C)))
	Fe = kV & -4294967296
	if Fe == -523986010112 {
		goto LL
	}
	if Fe == -541165879296 {
		fm = base.F64_convert_i32_s(base.I32_wrap_i64(kV))
		goto bF
	}
	if uint64(kV) < 18446743528248705024 {
		goto LM
	}
	if Fe != -489626271744 {
		goto gP
	}
	aaB = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(kV))))
	if aaB&2048 == 0 {
		goto gP
	}
	fm = base.F64_convert_i32_u(int32(uint32(aaB) >> 16))
bF:
	if base.F64_lt(fm, float64(0))|base.F64_ge(fm, float64(9.007199254740992e+15)) != 0 {
		goto LN
	}
	*(*int64)(unsafe.Add(a, uint32(aaA))) = base.I64_trunc_sat_f64_u(fm)
LO:
	xt = 1
gQ:
	m.G0 = oa + 16
	if xt == 0 {
		x = 0
		goto d
	}
	bsX = *(*int64)(unsafe.Add(a, uint32(t)+136))
	Ff = bsX
gO:
	xu = 8637760
	a1Y = m.G0
	a3 = a1Y - 32
	m.G0 = a3
	a1Z = *(*int32)(unsafe.Add(a, uint32(r)+112))
	a10 = *(*int32)(unsafe.Add(a, uint32(a1Z)+968))
	if a10&-2 == 2 {
		goto c6
	}
	aaE = *(*int32)(unsafe.Add(a, uint32(u)))
	if aaE == 0 {
		goto c6
	}
	a11 = *(*int32)(unsafe.Add(a, uint32(aaE)))
	a12 = *(*int32)(unsafe.Add(a, uint32(a11)))
	a13 = *(*int32)(unsafe.Add(a, uint32(a12)+4))
	xv = *(*int32)(unsafe.Add(a, uint32(a13)))
	if xv == 0 {
		goto c6
	}
	aaF = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if aaF == 0 {
		aaJ = 0
		goto gR
	}
	aaG = *(*int32)(unsafe.Add(a, uint32(aaF)))
	if xv != aaG {
		aaJ = aaG
		goto gR
	}
c6:
	ob = 0
	*(*int32)(unsafe.Add(a, uint32(a3)+28)) = ob
	*(*uint8)(unsafe.Add(a, uint32(a3)+27)) = uint8(ob)
	m.StepsLeft = c - 1
	a14 = Fn6280(m, r, u, kU, Ff, a3+28, a3+27)
	a = m.M
	c = m.StepsLeft
	if a14 == ob {
		od = ob
		goto c7
	}
	aaH = *(*int32)(unsafe.Add(a, uint32(u)))
	a15 = *(*int32)(unsafe.Add(a, uint32(aaH)))
	a16 = *(*int32)(unsafe.Add(a, uint32(a15)))
	oc = *(*int32)(unsafe.Add(a, uint32(a16)))
	aaI = 0
	if base.B2i32(base.B2i32(oc == 25454080)|base.B2i32(oc == 25454032) == aaI)&base.B2i32(oc != 25454056) == aaI {
		goto LP
	}
	if oc != 25489056 {
		goto gS
	}
LQ:
	a19 = *(*int32)(unsafe.Add(a, uint32(a3)+28))
	a2a = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+27)))
	m.StepsLeft = c - 1
	a2b = Fn6282(m, r, u, base.I32_wrap_i64(kU), a19, a2a, xu)
	a = m.M
	c = m.StepsLeft
	od = a2b
c7:
	m.G0 = a3 + 32
	x = od
	goto d
J7:
	Fc = eK & 2147483647
LR:
	if Fc&3 == 0 {
		kU = Fc
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(t)+68)) = 8576576
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = 8577910
	m.StepsLeft = c - 1
	Fn11038(m, r, 606, t - -64, 1)
	a = m.M
	c = m.StepsLeft
	x = 0
	goto d
J9:
	Fc = base.I64_trunc_sat_f64_u(fk)
	goto LR
J8:
	fj = base.F64_reinterpret_i64(eK)
LS:
	if base.F64_eq(fj, float64(0)) != 0 {
		fk = float64(0)
		goto bs
	}
	if base.F64_eq(fj, fj) != 0 {
		goto LT
	}
	awr = float64(0)
LU:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(fj)&9223372036854775807) {
		fk = awr
		goto bs
	}
	fk = base.F64_add(base.F64_trunc(fj), float64(0))
	goto bs
f8:
	m.StepsLeft = c - 1
	a1V = Fn1672(m, r, N, t+136)
	a = m.M
	c = m.StepsLeft
	if a1V == 0 {
		goto Ka
	}
	buW = *(*float64)(unsafe.Add(a, uint32(t)+136))
	fj = buW
	goto LS
LT:
	awr = fj
	goto LU
LL:
	*(*int64)(unsafe.Add(a, uint32(aaA))) = 0
	goto LO
LM:
	fl = base.F64_reinterpret_i64(kV)
LV:
	if base.F64_eq(fl, float64(0)) != 0 {
		fm = float64(0)
		goto bF
	}
	if base.F64_eq(fl, fl) != 0 {
		goto LW
	}
	aws = float64(0)
LX:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(fl)&9223372036854775807) {
		fm = aws
		goto bF
	}
	fm = base.F64_add(base.F64_trunc(fl), float64(0))
	goto bF
gP:
	aaC = 0
	m.StepsLeft = c - 1
	a1X = Fn1672(m, r, C, oa+8)
	a = m.M
	c = m.StepsLeft
	if a1X == aaC {
		xt = aaC
		goto gQ
	}
	buX = *(*float64)(unsafe.Add(a, uint32(oa)+8))
	fl = buX
	goto LV
LW:
	aws = fl
	goto LX
LN:
	aaD = 0
	m.StepsLeft = c - 1
	Fn1069(m, r, 596, aaD)
	a = m.M
	c = m.StepsLeft
	xt = aaD
	goto gQ
gR:
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = xv
	*(*int32)(unsafe.Add(a, uint32(a3))) = aaJ
	m.StepsLeft = c - 1
	a2e = Fn10873(m, 8532912, a3)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = a2e
	base.Wasm_trap_unreachable()
	for {
	}
gS:
	a2c = *(*int32)(unsafe.Add(a, uint32(a3)+28))
	m.StepsLeft = c - 1
	a2d = Fn6180(m, r, u, base.I32_wrap_i64(kU), a2c, xu)
	a = m.M
	c = m.StepsLeft
	od = a2d
	goto c7
LP:
	ati = *(*int64)(unsafe.Add(a, uint32(aaH+40)))
	if base.B2i32(ati&16 == 0) == 0 {
		goto LQ
	}
	if ati&128 == 0 {
		goto gS
	}
	a17 = *(*int32)(unsafe.Add(a, uint32(a3)+28))
	m.StepsLeft = c - 1
	a18 = Fn6281(m, r, u, base.I32_wrap_i64(kU), a17, xu)
	a = m.M
	c = m.StepsLeft
	od = a18
	goto c7
f5:
	atj = -1
	*(*int64)(unsafe.Add(a, uint32(t)+136)) = atj
	Fi = *(*int64)(unsafe.Add(a, uint32(C)))
	if Fi&-4294967296 == -523986010112 {
		Fk = atj
		goto gT
	}
	if Fi&-2147483648 == -541165879296 {
		Fk = Fi & 2147483647
		goto gT
	}
	aaL = t + 136
	a2g = m.G0
	oe = a2g - 16
	m.G0 = oe
	kX = *(*int64)(unsafe.Add(a, uint32(C)))
	Fj = kX & -4294967296
	if Fj == -523986010112 {
		goto LY
	}
	if Fj == -541165879296 {
		fq = base.F64_convert_i32_s(base.I32_wrap_i64(kX))
		goto bG
	}
	if uint64(kX) < 18446743528248705024 {
		goto LZ
	}
	if Fj != -489626271744 {
		goto gU
	}
	aaM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(kX))))
	if aaM&2048 == 0 {
		goto gU
	}
	fq = base.F64_convert_i32_u(int32(uint32(aaM) >> 16))
bG:
	if base.F64_lt(fq, float64(0))|base.F64_ge(fq, float64(9.007199254740992e+15)) != 0 {
		goto L0
	}
	*(*int64)(unsafe.Add(a, uint32(aaL))) = base.I64_trunc_sat_f64_u(fq)
L1:
	xw = 1
gV:
	m.G0 = oe + 16
	if xw == 0 {
		x = 0
		goto d
	}
	bsY = *(*int64)(unsafe.Add(a, uint32(t)+136))
	Fk = bsY
gT:
	xx = 8637760
	a2i = m.G0
	a4 = a2i - 32
	m.G0 = a4
	a2j = *(*int32)(unsafe.Add(a, uint32(r)+112))
	a2k = *(*int32)(unsafe.Add(a, uint32(a2j)+968))
	if a2k&-2 == 2 {
		goto c8
	}
	aaP = *(*int32)(unsafe.Add(a, uint32(u)))
	if aaP == 0 {
		goto c8
	}
	a2l = *(*int32)(unsafe.Add(a, uint32(aaP)))
	a2m = *(*int32)(unsafe.Add(a, uint32(a2l)))
	a2n = *(*int32)(unsafe.Add(a, uint32(a2m)+4))
	xy = *(*int32)(unsafe.Add(a, uint32(a2n)))
	if xy == 0 {
		goto c8
	}
	aaQ = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if aaQ == 0 {
		aaU = 0
		goto gW
	}
	aaR = *(*int32)(unsafe.Add(a, uint32(aaQ)))
	if xy != aaR {
		aaU = aaR
		goto gW
	}
c8:
	of = 0
	*(*int32)(unsafe.Add(a, uint32(a4)+28)) = of
	*(*uint8)(unsafe.Add(a, uint32(a4)+27)) = uint8(of)
	m.StepsLeft = c - 1
	a2o = Fn6283(m, r, u, kW, Fk, a4+28, a4+27)
	a = m.M
	c = m.StepsLeft
	if a2o == of {
		oh = of
		goto c9
	}
	aaS = *(*int32)(unsafe.Add(a, uint32(u)))
	a2p = *(*int32)(unsafe.Add(a, uint32(aaS)))
	a2q = *(*int32)(unsafe.Add(a, uint32(a2p)))
	og = *(*int32)(unsafe.Add(a, uint32(a2q)))
	aaT = 0
	if base.B2i32(base.B2i32(og == 25454080)|base.B2i32(og == 25454032) == aaT)&base.B2i32(og != 25454056) == aaT {
		goto L2
	}
	if og != 25489056 {
		goto gX
	}
L3:
	a2t = *(*int32)(unsafe.Add(a, uint32(a4)+28))
	a2u = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+27)))
	m.StepsLeft = c - 1
	a2v = Fn6285(m, r, u, base.I32_wrap_i64(kW), a2t, a2u, xx)
	a = m.M
	c = m.StepsLeft
	oh = a2v
c9:
	m.G0 = a4 + 32
	x = oh
	goto d
J3:
	Fh = eL & 2147483647
L4:
	if Fh&7 == 0 {
		kW = Fh
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(t)+84)) = 8574436
	*(*int32)(unsafe.Add(a, uint32(t)+80)) = 8575704
	m.StepsLeft = c - 1
	Fn11038(m, r, 606, t+80, 1)
	a = m.M
	c = m.StepsLeft
	x = 0
	goto d
J5:
	Fh = base.I64_trunc_sat_f64_u(fo)
	goto L4
J4:
	fn = base.F64_reinterpret_i64(eL)
L5:
	if base.F64_eq(fn, float64(0)) != 0 {
		fo = float64(0)
		goto br
	}
	if base.F64_eq(fn, fn) != 0 {
		goto L6
	}
	awt = float64(0)
L7:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(fn)&9223372036854775807) {
		fo = awt
		goto br
	}
	fo = base.F64_add(base.F64_trunc(fn), float64(0))
	goto br
f6:
	m.StepsLeft = c - 1
	a2f = Fn1672(m, r, N, t+136)
	a = m.M
	c = m.StepsLeft
	if a2f == 0 {
		goto J6
	}
	buY = *(*float64)(unsafe.Add(a, uint32(t)+136))
	fn = buY
	goto L5
L6:
	awt = fn
	goto L7
LY:
	*(*int64)(unsafe.Add(a, uint32(aaL))) = 0
	goto L1
LZ:
	fp = base.F64_reinterpret_i64(kX)
L8:
	if base.F64_eq(fp, float64(0)) != 0 {
		fq = float64(0)
		goto bG
	}
	if base.F64_eq(fp, fp) != 0 {
		goto L9
	}
	awu = float64(0)
Ma:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(fp)&9223372036854775807) {
		fq = awu
		goto bG
	}
	fq = base.F64_add(base.F64_trunc(fp), float64(0))
	goto bG
gU:
	aaN = 0
	m.StepsLeft = c - 1
	a2h = Fn1672(m, r, C, oe+8)
	a = m.M
	c = m.StepsLeft
	if a2h == aaN {
		xw = aaN
		goto gV
	}
	buZ = *(*float64)(unsafe.Add(a, uint32(oe)+8))
	fp = buZ
	goto L8
L9:
	awu = fp
	goto Ma
L0:
	aaO = 0
	m.StepsLeft = c - 1
	Fn1069(m, r, 596, aaO)
	a = m.M
	c = m.StepsLeft
	xw = aaO
	goto gV
gW:
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = xy
	*(*int32)(unsafe.Add(a, uint32(a4))) = aaU
	m.StepsLeft = c - 1
	a2y = Fn10873(m, 8532912, a4)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = a2y
	base.Wasm_trap_unreachable()
	for {
	}
gX:
	a2w = *(*int32)(unsafe.Add(a, uint32(a4)+28))
	m.StepsLeft = c - 1
	a2x = Fn6182(m, r, u, base.I32_wrap_i64(kW), a2w, xx)
	a = m.M
	c = m.StepsLeft
	oh = a2x
	goto c9
L2:
	atk = *(*int64)(unsafe.Add(a, uint32(aaS+40)))
	if base.B2i32(atk&16 == 0) == 0 {
		goto L3
	}
	if atk&128 == 0 {
		goto gX
	}
	a2r = *(*int32)(unsafe.Add(a, uint32(a4)+28))
	m.StepsLeft = c - 1
	a2s = Fn6284(m, r, u, base.I32_wrap_i64(kW), a2r, xx)
	a = m.M
	c = m.StepsLeft
	oh = a2s
	goto c9
cR:
	atl = -1
	*(*int64)(unsafe.Add(a, uint32(t)+136)) = atl
	Fm = *(*int64)(unsafe.Add(a, uint32(C)))
	if Fm&-4294967296 == -523986010112 {
		Fo = atl
		goto gY
	}
	if Fm&-2147483648 == -541165879296 {
		Fo = Fm & 2147483647
		goto gY
	}
	aaW = t + 136
	a2A = m.G0
	oi = a2A - 16
	m.G0 = oi
	kY = *(*int64)(unsafe.Add(a, uint32(C)))
	Fn = kY & -4294967296
	if Fn == -523986010112 {
		goto Mb
	}
	if Fn == -541165879296 {
		fu = base.F64_convert_i32_s(base.I32_wrap_i64(kY))
		goto bH
	}
	if uint64(kY) < 18446743528248705024 {
		goto Mc
	}
	if Fn != -489626271744 {
		goto gZ
	}
	aaX = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(kY))))
	if aaX&2048 == 0 {
		goto gZ
	}
	fu = base.F64_convert_i32_u(int32(uint32(aaX) >> 16))
bH:
	if base.F64_lt(fu, float64(0))|base.F64_ge(fu, float64(9.007199254740992e+15)) != 0 {
		goto Md
	}
	*(*int64)(unsafe.Add(a, uint32(aaW))) = base.I64_trunc_sat_f64_u(fu)
Me:
	xz = 1
g0:
	m.G0 = oi + 16
	if xz == 0 {
		x = 0
		goto d
	}
	bsZ = *(*int64)(unsafe.Add(a, uint32(t)+136))
	Fo = bsZ
gY:
	xA = 8637760
	a2C = m.G0
	a5 = a2C - 32
	m.G0 = a5
	a2D = *(*int32)(unsafe.Add(a, uint32(r)+112))
	a2E = *(*int32)(unsafe.Add(a, uint32(a2D)+968))
	if a2E&-2 == 2 {
		goto da
	}
	aa0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa0 == 0 {
		goto da
	}
	a2F = *(*int32)(unsafe.Add(a, uint32(aa0)))
	a2G = *(*int32)(unsafe.Add(a, uint32(a2F)))
	a2H = *(*int32)(unsafe.Add(a, uint32(a2G)+4))
	xB = *(*int32)(unsafe.Add(a, uint32(a2H)))
	if xB == 0 {
		goto da
	}
	aa1 = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if aa1 == 0 {
		aa5 = 0
		goto g1
	}
	aa2 = *(*int32)(unsafe.Add(a, uint32(aa1)))
	if xB != aa2 {
		aa5 = aa2
		goto g1
	}
da:
	oj = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+28)) = oj
	*(*uint8)(unsafe.Add(a, uint32(a5)+27)) = uint8(oj)
	m.StepsLeft = c - 1
	a2I = Fn6286(m, r, u, hb, Fo, a5+28, a5+27)
	a = m.M
	c = m.StepsLeft
	if a2I == oj {
		ol = oj
		goto db
	}
	aa3 = *(*int32)(unsafe.Add(a, uint32(u)))
	a2J = *(*int32)(unsafe.Add(a, uint32(aa3)))
	a2K = *(*int32)(unsafe.Add(a, uint32(a2J)))
	ok = *(*int32)(unsafe.Add(a, uint32(a2K)))
	aa4 = 0
	if base.B2i32(base.B2i32(ok == 25454080)|base.B2i32(ok == 25454032) == aa4)&base.B2i32(ok != 25454056) == aa4 {
		goto Mf
	}
	if ok != 25489056 {
		goto g2
	}
Mg:
	a2N = *(*int32)(unsafe.Add(a, uint32(a5)+28))
	a2O = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+27)))
	m.StepsLeft = c - 1
	a2P = Fn6288(m, r, u, base.I32_wrap_i64(hb), a2N, a2O, xA)
	a = m.M
	c = m.StepsLeft
	ol = a2P
db:
	m.G0 = a5 + 32
	x = ol
	goto d
J1:
	hb = base.I64_trunc_sat_f64_u(fs)
	goto cR
J0:
	fr = base.F64_reinterpret_i64(eM)
Mh:
	if base.F64_eq(fr, float64(0)) != 0 {
		fs = float64(0)
		goto bq
	}
	if base.F64_eq(fr, fr) != 0 {
		goto Mi
	}
	awv = float64(0)
Mj:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(fr)&9223372036854775807) {
		fs = awv
		goto bq
	}
	fs = base.F64_add(base.F64_trunc(fr), float64(0))
	goto bq
f4:
	m.StepsLeft = c - 1
	a2z = Fn1672(m, r, N, t+136)
	a = m.M
	c = m.StepsLeft
	if a2z == 0 {
		goto J2
	}
	bu0 = *(*float64)(unsafe.Add(a, uint32(t)+136))
	fr = bu0
	goto Mh
Mi:
	awv = fr
	goto Mj
Mb:
	*(*int64)(unsafe.Add(a, uint32(aaW))) = 0
	goto Me
Mc:
	ft = base.F64_reinterpret_i64(kY)
Mk:
	if base.F64_eq(ft, float64(0)) != 0 {
		fu = float64(0)
		goto bH
	}
	if base.F64_eq(ft, ft) != 0 {
		goto Ml
	}
	aww = float64(0)
Mm:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(ft)&9223372036854775807) {
		fu = aww
		goto bH
	}
	fu = base.F64_add(base.F64_trunc(ft), float64(0))
	goto bH
gZ:
	aaY = 0
	m.StepsLeft = c - 1
	a2B = Fn1672(m, r, C, oi+8)
	a = m.M
	c = m.StepsLeft
	if a2B == aaY {
		xz = aaY
		goto g0
	}
	bu1 = *(*float64)(unsafe.Add(a, uint32(oi)+8))
	ft = bu1
	goto Mk
Ml:
	aww = ft
	goto Mm
Md:
	aaZ = 0
	m.StepsLeft = c - 1
	Fn1069(m, r, 596, aaZ)
	a = m.M
	c = m.StepsLeft
	xz = aaZ
	goto g0
g1:
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = xB
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa5
	m.StepsLeft = c - 1
	a2S = Fn10873(m, 8532912, a5)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = a2S
	base.Wasm_trap_unreachable()
	for {
	}
g2:
	a2Q = *(*int32)(unsafe.Add(a, uint32(a5)+28))
	m.StepsLeft = c - 1
	a2R = Fn6184(m, r, u, base.I32_wrap_i64(hb), a2Q, xA)
	a = m.M
	c = m.StepsLeft
	ol = a2R
	goto db
Mf:
	atm = *(*int64)(unsafe.Add(a, uint32(aa3+40)))
	if base.B2i32(atm&16 == 0) == 0 {
		goto Mg
	}
	if atm&128 == 0 {
		goto g2
	}
	a2L = *(*int32)(unsafe.Add(a, uint32(a5)+28))
	m.StepsLeft = c - 1
	a2M = Fn6287(m, r, u, base.I32_wrap_i64(hb), a2L, xA)
	a = m.M
	c = m.StepsLeft
	ol = a2M
	goto db
f2:
	atn = -1
	*(*int64)(unsafe.Add(a, uint32(t)+136)) = atn
	Fr = *(*int64)(unsafe.Add(a, uint32(C)))
	if Fr&-4294967296 == -523986010112 {
		Ft = atn
		goto g3
	}
	if Fr&-2147483648 == -541165879296 {
		Ft = Fr & 2147483647
		goto g3
	}
	aa7 = t + 136
	a2U = m.G0
	om = a2U - 16
	m.G0 = om
	k0 = *(*int64)(unsafe.Add(a, uint32(C)))
	Fs = k0 & -4294967296
	if Fs == -523986010112 {
		goto Mn
	}
	if Fs == -541165879296 {
		fy = base.F64_convert_i32_s(base.I32_wrap_i64(k0))
		goto bI
	}
	if uint64(k0) < 18446743528248705024 {
		goto Mo
	}
	if Fs != -489626271744 {
		goto g4
	}
	aa8 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k0))))
	if aa8&2048 == 0 {
		goto g4
	}
	fy = base.F64_convert_i32_u(int32(uint32(aa8) >> 16))
bI:
	if base.F64_lt(fy, float64(0))|base.F64_ge(fy, float64(9.007199254740992e+15)) != 0 {
		goto Mp
	}
	*(*int64)(unsafe.Add(a, uint32(aa7))) = base.I64_trunc_sat_f64_u(fy)
Mq:
	xC = 1
g5:
	m.G0 = om + 16
	if xC == 0 {
		x = 0
		goto d
	}
	bs0 = *(*int64)(unsafe.Add(a, uint32(t)+136))
	Ft = bs0
g3:
	xD = 8637760
	a2W = m.G0
	a6 = a2W - 32
	m.G0 = a6
	a2X = *(*int32)(unsafe.Add(a, uint32(r)+112))
	a2Y = *(*int32)(unsafe.Add(a, uint32(a2X)+968))
	if a2Y&-2 == 2 {
		goto dc
	}
	abb = *(*int32)(unsafe.Add(a, uint32(u)))
	if abb == 0 {
		goto dc
	}
	a2Z = *(*int32)(unsafe.Add(a, uint32(abb)))
	a20 = *(*int32)(unsafe.Add(a, uint32(a2Z)))
	a21 = *(*int32)(unsafe.Add(a, uint32(a20)+4))
	xE = *(*int32)(unsafe.Add(a, uint32(a21)))
	if xE == 0 {
		goto dc
	}
	abc = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if abc == 0 {
		abg = 0
		goto g6
	}
	abd = *(*int32)(unsafe.Add(a, uint32(abc)))
	if xE != abd {
		abg = abd
		goto g6
	}
dc:
	on = 0
	*(*int32)(unsafe.Add(a, uint32(a6)+28)) = on
	*(*uint8)(unsafe.Add(a, uint32(a6)+27)) = uint8(on)
	m.StepsLeft = c - 1
	a22 = Fn6289(m, r, u, kZ, Ft, a6+28, a6+27)
	a = m.M
	c = m.StepsLeft
	if a22 == on {
		op = on
		goto dd
	}
	abe = *(*int32)(unsafe.Add(a, uint32(u)))
	a23 = *(*int32)(unsafe.Add(a, uint32(abe)))
	a24 = *(*int32)(unsafe.Add(a, uint32(a23)))
	oo = *(*int32)(unsafe.Add(a, uint32(a24)))
	abf = 0
	if base.B2i32(base.B2i32(oo == 25454080)|base.B2i32(oo == 25454032) == abf)&base.B2i32(oo != 25454056) == abf {
		goto Mr
	}
	if oo != 25489056 {
		goto g7
	}
Ms:
	a27 = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	a28 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+27)))
	m.StepsLeft = c - 1
	a29 = Fn6291(m, r, u, base.I32_wrap_i64(kZ), a27, a28, xD)
	a = m.M
	c = m.StepsLeft
	op = a29
dd:
	m.G0 = a6 + 32
	x = op
	goto d
JW:
	Fq = eN & 2147483647
Mt:
	if Fq&7 == 0 {
		kZ = Fq
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(t)+100)) = 8574436
	*(*int32)(unsafe.Add(a, uint32(t)+96)) = 8575465
	m.StepsLeft = c - 1
	Fn11038(m, r, 606, t+96, 1)
	a = m.M
	c = m.StepsLeft
	x = 0
	goto d
JY:
	Fq = base.I64_trunc_sat_f64_u(fw)
	goto Mt
JX:
	fv = base.F64_reinterpret_i64(eN)
Mu:
	if base.F64_eq(fv, float64(0)) != 0 {
		fw = float64(0)
		goto bp
	}
	if base.F64_eq(fv, fv) != 0 {
		goto Mv
	}
	awx = float64(0)
Mw:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(fv)&9223372036854775807) {
		fw = awx
		goto bp
	}
	fw = base.F64_add(base.F64_trunc(fv), float64(0))
	goto bp
f3:
	m.StepsLeft = c - 1
	a2T = Fn1672(m, r, N, t+136)
	a = m.M
	c = m.StepsLeft
	if a2T == 0 {
		goto JZ
	}
	bu2 = *(*float64)(unsafe.Add(a, uint32(t)+136))
	fv = bu2
	goto Mu
Mv:
	awx = fv
	goto Mw
Mn:
	*(*int64)(unsafe.Add(a, uint32(aa7))) = 0
	goto Mq
Mo:
	fx = base.F64_reinterpret_i64(k0)
Mx:
	if base.F64_eq(fx, float64(0)) != 0 {
		fy = float64(0)
		goto bI
	}
	if base.F64_eq(fx, fx) != 0 {
		goto My
	}
	awy = float64(0)
Mz:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(fx)&9223372036854775807) {
		fy = awy
		goto bI
	}
	fy = base.F64_add(base.F64_trunc(fx), float64(0))
	goto bI
g4:
	aa9 = 0
	m.StepsLeft = c - 1
	a2V = Fn1672(m, r, C, om+8)
	a = m.M
	c = m.StepsLeft
	if a2V == aa9 {
		xC = aa9
		goto g5
	}
	bu3 = *(*float64)(unsafe.Add(a, uint32(om)+8))
	fx = bu3
	goto Mx
My:
	awy = fx
	goto Mz
Mp:
	aba = 0
	m.StepsLeft = c - 1
	Fn1069(m, r, 596, aba)
	a = m.M
	c = m.StepsLeft
	xC = aba
	goto g5
g6:
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = xE
	*(*int32)(unsafe.Add(a, uint32(a6))) = abg
	m.StepsLeft = c - 1
	a3c = Fn10873(m, 8532912, a6)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = a3c
	base.Wasm_trap_unreachable()
	for {
	}
g7:
	a3a = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	m.StepsLeft = c - 1
	a3b = Fn6186(m, r, u, base.I32_wrap_i64(kZ), a3a, xD)
	a = m.M
	c = m.StepsLeft
	op = a3b
	goto dd
Mr:
	ato = *(*int64)(unsafe.Add(a, uint32(abe+40)))
	if base.B2i32(ato&16 == 0) == 0 {
		goto Ms
	}
	if ato&128 == 0 {
		goto g7
	}
	a25 = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	m.StepsLeft = c - 1
	a26 = Fn6290(m, r, u, base.I32_wrap_i64(kZ), a25, xD)
	a = m.M
	c = m.StepsLeft
	op = a26
	goto dd
f0:
	atp = -1
	*(*int64)(unsafe.Add(a, uint32(t)+136)) = atp
	Fw = *(*int64)(unsafe.Add(a, uint32(C)))
	if Fw&-4294967296 == -523986010112 {
		Fy = atp
		goto g8
	}
	if Fw&-2147483648 == -541165879296 {
		Fy = Fw & 2147483647
		goto g8
	}
	abi = t + 136
	a3e = m.G0
	oq = a3e - 16
	m.G0 = oq
	k2 = *(*int64)(unsafe.Add(a, uint32(C)))
	Fx = k2 & -4294967296
	if Fx == -523986010112 {
		goto MA
	}
	if Fx == -541165879296 {
		fC = base.F64_convert_i32_s(base.I32_wrap_i64(k2))
		goto bJ
	}
	if uint64(k2) < 18446743528248705024 {
		goto MB
	}
	if Fx != -489626271744 {
		goto g9
	}
	abj = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k2))))
	if abj&2048 == 0 {
		goto g9
	}
	fC = base.F64_convert_i32_u(int32(uint32(abj) >> 16))
bJ:
	if base.F64_lt(fC, float64(0))|base.F64_ge(fC, float64(9.007199254740992e+15)) != 0 {
		goto MC
	}
	*(*int64)(unsafe.Add(a, uint32(abi))) = base.I64_trunc_sat_f64_u(fC)
MD:
	xF = 1
ha:
	m.G0 = oq + 16
	if xF == 0 {
		x = 0
		goto d
	}
	bs1 = *(*int64)(unsafe.Add(a, uint32(t)+136))
	Fy = bs1
g8:
	xG = 8637760
	a3g = m.G0
	a7 = a3g - 32
	m.G0 = a7
	a3h = *(*int32)(unsafe.Add(a, uint32(r)+112))
	a3i = *(*int32)(unsafe.Add(a, uint32(a3h)+968))
	if a3i&-2 == 2 {
		goto de
	}
	abm = *(*int32)(unsafe.Add(a, uint32(u)))
	if abm == 0 {
		goto de
	}
	a3j = *(*int32)(unsafe.Add(a, uint32(abm)))
	a3k = *(*int32)(unsafe.Add(a, uint32(a3j)))
	a3l = *(*int32)(unsafe.Add(a, uint32(a3k)+4))
	xH = *(*int32)(unsafe.Add(a, uint32(a3l)))
	if xH == 0 {
		goto de
	}
	abn = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if abn == 0 {
		abr = 0
		goto hb
	}
	abo = *(*int32)(unsafe.Add(a, uint32(abn)))
	if xH != abo {
		abr = abo
		goto hb
	}
de:
	or = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+28)) = or
	*(*uint8)(unsafe.Add(a, uint32(a7)+27)) = uint8(or)
	m.StepsLeft = c - 1
	a3m = Fn6292(m, r, u, k1, Fy, a7+28, a7+27)
	a = m.M
	c = m.StepsLeft
	if a3m == or {
		ot = or
		goto df
	}
	abp = *(*int32)(unsafe.Add(a, uint32(u)))
	a3n = *(*int32)(unsafe.Add(a, uint32(abp)))
	a3o = *(*int32)(unsafe.Add(a, uint32(a3n)))
	os = *(*int32)(unsafe.Add(a, uint32(a3o)))
	abq = 0
	if base.B2i32(base.B2i32(os == 25454080)|base.B2i32(os == 25454032) == abq)&base.B2i32(os != 25454056) == abq {
		goto ME
	}
	if os != 25489056 {
		goto hc
	}
MF:
	a3r = *(*int32)(unsafe.Add(a, uint32(a7)+28))
	a3s = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+27)))
	m.StepsLeft = c - 1
	a3t = Fn6294(m, r, u, base.I32_wrap_i64(k1), a3r, a3s, xG)
	a = m.M
	c = m.StepsLeft
	ot = a3t
df:
	m.G0 = a7 + 32
	x = ot
	goto d
JS:
	Fv = eO & 2147483647
MG:
	if Fv&7 == 0 {
		k1 = Fv
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(t)+116)) = 8574436
	*(*int32)(unsafe.Add(a, uint32(t)+112)) = 8575125
	m.StepsLeft = c - 1
	Fn11038(m, r, 606, t+112, 1)
	a = m.M
	c = m.StepsLeft
	x = 0
	goto d
JU:
	Fv = base.I64_trunc_sat_f64_u(fA)
	goto MG
JT:
	fz = base.F64_reinterpret_i64(eO)
MH:
	if base.F64_eq(fz, float64(0)) != 0 {
		fA = float64(0)
		goto bo
	}
	if base.F64_eq(fz, fz) != 0 {
		goto MI
	}
	awz = float64(0)
MJ:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(fz)&9223372036854775807) {
		fA = awz
		goto bo
	}
	fA = base.F64_add(base.F64_trunc(fz), float64(0))
	goto bo
f1:
	m.StepsLeft = c - 1
	a3d = Fn1672(m, r, N, t+136)
	a = m.M
	c = m.StepsLeft
	if a3d == 0 {
		goto JV
	}
	bu4 = *(*float64)(unsafe.Add(a, uint32(t)+136))
	fz = bu4
	goto MH
MI:
	awz = fz
	goto MJ
MA:
	*(*int64)(unsafe.Add(a, uint32(abi))) = 0
	goto MD
MB:
	fB = base.F64_reinterpret_i64(k2)
MK:
	if base.F64_eq(fB, float64(0)) != 0 {
		fC = float64(0)
		goto bJ
	}
	if base.F64_eq(fB, fB) != 0 {
		goto ML
	}
	awA = float64(0)
MM:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(fB)&9223372036854775807) {
		fC = awA
		goto bJ
	}
	fC = base.F64_add(base.F64_trunc(fB), float64(0))
	goto bJ
g9:
	abk = 0
	m.StepsLeft = c - 1
	a3f = Fn1672(m, r, C, oq+8)
	a = m.M
	c = m.StepsLeft
	if a3f == abk {
		xF = abk
		goto ha
	}
	bu5 = *(*float64)(unsafe.Add(a, uint32(oq)+8))
	fB = bu5
	goto MK
ML:
	awA = fB
	goto MM
MC:
	abl = 0
	m.StepsLeft = c - 1
	Fn1069(m, r, 596, abl)
	a = m.M
	c = m.StepsLeft
	xF = abl
	goto ha
hb:
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = xH
	*(*int32)(unsafe.Add(a, uint32(a7))) = abr
	m.StepsLeft = c - 1
	a3w = Fn10873(m, 8532912, a7)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = a3w
	base.Wasm_trap_unreachable()
	for {
	}
hc:
	a3u = *(*int32)(unsafe.Add(a, uint32(a7)+28))
	m.StepsLeft = c - 1
	a3v = Fn6188(m, r, u, base.I32_wrap_i64(k1), a3u, xG)
	a = m.M
	c = m.StepsLeft
	ot = a3v
	goto df
ME:
	atq = *(*int64)(unsafe.Add(a, uint32(abp+40)))
	if base.B2i32(atq&16 == 0) == 0 {
		goto MF
	}
	if atq&128 == 0 {
		goto hc
	}
	a3p = *(*int32)(unsafe.Add(a, uint32(a7)+28))
	m.StepsLeft = c - 1
	a3q = Fn6293(m, r, u, base.I32_wrap_i64(k1), a3p, xG)
	a = m.M
	c = m.StepsLeft
	ot = a3q
	goto df
fY:
	atr = -1
	*(*int64)(unsafe.Add(a, uint32(t)+136)) = atr
	FB = *(*int64)(unsafe.Add(a, uint32(C)))
	if FB&-4294967296 == -523986010112 {
		FD = atr
		goto hd
	}
	if FB&-2147483648 == -541165879296 {
		FD = FB & 2147483647
		goto hd
	}
	abt = t + 136
	a3y = m.G0
	ou = a3y - 16
	m.G0 = ou
	k4 = *(*int64)(unsafe.Add(a, uint32(C)))
	FC = k4 & -4294967296
	if FC == -523986010112 {
		goto MN
	}
	if FC == -541165879296 {
		fG = base.F64_convert_i32_s(base.I32_wrap_i64(k4))
		goto bK
	}
	if uint64(k4) < 18446743528248705024 {
		goto MO
	}
	if FC != -489626271744 {
		goto he
	}
	abu = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k4))))
	if abu&2048 == 0 {
		goto he
	}
	fG = base.F64_convert_i32_u(int32(uint32(abu) >> 16))
bK:
	if base.F64_lt(fG, float64(0))|base.F64_ge(fG, float64(9.007199254740992e+15)) != 0 {
		goto MP
	}
	*(*int64)(unsafe.Add(a, uint32(abt))) = base.I64_trunc_sat_f64_u(fG)
MQ:
	xI = 1
hf:
	m.G0 = ou + 16
	if xI == 0 {
		x = 0
		goto d
	}
	bs2 = *(*int64)(unsafe.Add(a, uint32(t)+136))
	FD = bs2
hd:
	xJ = 8637760
	a3A = m.G0
	a8 = a3A - 32
	m.G0 = a8
	a3B = *(*int32)(unsafe.Add(a, uint32(r)+112))
	a3C = *(*int32)(unsafe.Add(a, uint32(a3B)+968))
	if a3C&-2 == 2 {
		goto dg
	}
	abx = *(*int32)(unsafe.Add(a, uint32(u)))
	if abx == 0 {
		goto dg
	}
	a3D = *(*int32)(unsafe.Add(a, uint32(abx)))
	a3E = *(*int32)(unsafe.Add(a, uint32(a3D)))
	a3F = *(*int32)(unsafe.Add(a, uint32(a3E)+4))
	xK = *(*int32)(unsafe.Add(a, uint32(a3F)))
	if xK == 0 {
		goto dg
	}
	aby = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if aby == 0 {
		abC = 0
		goto hg
	}
	abz = *(*int32)(unsafe.Add(a, uint32(aby)))
	if xK != abz {
		abC = abz
		goto hg
	}
dg:
	ov = 0
	*(*int32)(unsafe.Add(a, uint32(a8)+28)) = ov
	*(*uint8)(unsafe.Add(a, uint32(a8)+27)) = uint8(ov)
	m.StepsLeft = c - 1
	a3G = Fn6295(m, r, u, k3, FD, a8+28, a8+27)
	a = m.M
	c = m.StepsLeft
	if a3G == ov {
		ox = ov
		goto dh
	}
	abA = *(*int32)(unsafe.Add(a, uint32(u)))
	a3H = *(*int32)(unsafe.Add(a, uint32(abA)))
	a3I = *(*int32)(unsafe.Add(a, uint32(a3H)))
	ow = *(*int32)(unsafe.Add(a, uint32(a3I)))
	abB = 0
	if base.B2i32(base.B2i32(ow == 25454080)|base.B2i32(ow == 25454032) == abB)&base.B2i32(ow != 25454056) == abB {
		goto MR
	}
	if ow != 25489056 {
		goto hh
	}
MS:
	a3L = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	a3M = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+27)))
	m.StepsLeft = c - 1
	a3N = Fn6297(m, r, u, base.I32_wrap_i64(k3), a3L, a3M, xJ)
	a = m.M
	c = m.StepsLeft
	ox = a3N
dh:
	m.G0 = a8 + 32
	x = ox
	goto d
JO:
	FA = eP & 2147483647
MT:
	if FA&1 == 0 {
		k3 = FA
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(t)+132)) = 8578224
	*(*int32)(unsafe.Add(a, uint32(t)+128)) = 8574863
	m.StepsLeft = c - 1
	Fn11038(m, r, 606, t+128, 1)
	a = m.M
	c = m.StepsLeft
	x = 0
	goto d
JQ:
	FA = base.I64_trunc_sat_f64_u(fE)
	goto MT
JP:
	fD = base.F64_reinterpret_i64(eP)
MU:
	if base.F64_eq(fD, float64(0)) != 0 {
		fE = float64(0)
		goto bn
	}
	if base.F64_eq(fD, fD) != 0 {
		goto MV
	}
	awB = float64(0)
MW:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(fD)&9223372036854775807) {
		fE = awB
		goto bn
	}
	fE = base.F64_add(base.F64_trunc(fD), float64(0))
	goto bn
fZ:
	m.StepsLeft = c - 1
	a3x = Fn1672(m, r, N, t+136)
	a = m.M
	c = m.StepsLeft
	if a3x == 0 {
		goto JR
	}
	bu6 = *(*float64)(unsafe.Add(a, uint32(t)+136))
	fD = bu6
	goto MU
MV:
	awB = fD
	goto MW
MN:
	*(*int64)(unsafe.Add(a, uint32(abt))) = 0
	goto MQ
MO:
	fF = base.F64_reinterpret_i64(k4)
MX:
	if base.F64_eq(fF, float64(0)) != 0 {
		fG = float64(0)
		goto bK
	}
	if base.F64_eq(fF, fF) != 0 {
		goto MY
	}
	awC = float64(0)
MZ:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(fF)&9223372036854775807) {
		fG = awC
		goto bK
	}
	fG = base.F64_add(base.F64_trunc(fF), float64(0))
	goto bK
he:
	abv = 0
	m.StepsLeft = c - 1
	a3z = Fn1672(m, r, C, ou+8)
	a = m.M
	c = m.StepsLeft
	if a3z == abv {
		xI = abv
		goto hf
	}
	bu7 = *(*float64)(unsafe.Add(a, uint32(ou)+8))
	fF = bu7
	goto MX
MY:
	awC = fF
	goto MZ
MP:
	abw = 0
	m.StepsLeft = c - 1
	Fn1069(m, r, 596, abw)
	a = m.M
	c = m.StepsLeft
	xI = abw
	goto hf
hg:
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = xK
	*(*int32)(unsafe.Add(a, uint32(a8))) = abC
	m.StepsLeft = c - 1
	a3Q = Fn10873(m, 8532912, a8)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = a3Q
	base.Wasm_trap_unreachable()
	for {
	}
hh:
	a3O = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	m.StepsLeft = c - 1
	a3P = Fn6190(m, r, u, base.I32_wrap_i64(k3), a3O, xJ)
	a = m.M
	c = m.StepsLeft
	ox = a3P
	goto dh
MR:
	ats = *(*int64)(unsafe.Add(a, uint32(abA+40)))
	if base.B2i32(ats&16 == 0) == 0 {
		goto MS
	}
	if ats&128 == 0 {
		goto hh
	}
	a3J = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	m.StepsLeft = c - 1
	a3K = Fn6296(m, r, u, base.I32_wrap_i64(k3), a3J, xJ)
	a = m.M
	c = m.StepsLeft
	ox = a3K
	goto dh
JN:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	FE = p
	FF = -506806140916
	goto fX
JL:
	n = d
	o = FF
	goto c
g:
	if bb == 0 {
		goto M0
	}
	abN = 0
	*(*int32)(unsafe.Add(a, uint32(a9))) = abN
	*(*int32)(unsafe.Add(a, uint32(xO))) = abN
	a4i = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(xM))) = a4i
	a4j = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	*(*int32)(unsafe.Add(a, uint32(a4j)+60)) = abG
	atu = base.I64_extend_i32_u(bb) | -498216206336
	if uint32(g) <= uint32(b+2) {
		n = d
		o = atu
		goto c
	}
	a4k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = a4k
	p = atu
	goto a
rz:
	m.StepsLeft = c - 1
	a4f = Fn6068(m, aN, a9, 8637760)
	a = m.M
	c = m.StepsLeft
	bb = a4f
	goto g
rK:
	m.StepsLeft = c - 1
	a4e = Fn6067(m, aN, a9, 8637760)
	a = m.M
	c = m.StepsLeft
	bb = a4e
	goto g
rJ:
	m.StepsLeft = c - 1
	a4d = Fn6066(m, aN, a9, 8637760)
	a = m.M
	c = m.StepsLeft
	bb = a4d
	goto g
rI:
	m.StepsLeft = c - 1
	a4c = Fn6065(m, aN, a9, 8637760)
	a = m.M
	c = m.StepsLeft
	bb = a4c
	goto g
rH:
	m.StepsLeft = c - 1
	a4b = Fn6064(m, aN, a9, 8637760)
	a = m.M
	c = m.StepsLeft
	bb = a4b
	goto g
rG:
	m.StepsLeft = c - 1
	a4a = Fn6063(m, aN, a9, 8637760)
	a = m.M
	c = m.StepsLeft
	bb = a4a
	goto g
rF:
	m.StepsLeft = c - 1
	a39 = Fn6062(m, aN, a9, 8637760)
	a = m.M
	c = m.StepsLeft
	bb = a39
	goto g
rE:
	m.StepsLeft = c - 1
	a38 = Fn6061(m, aN, a9, 8637760)
	a = m.M
	c = m.StepsLeft
	bb = a38
	goto g
rD:
	m.StepsLeft = c - 1
	a37 = Fn6060(m, aN, a9, 8637760)
	a = m.M
	c = m.StepsLeft
	bb = a37
	goto g
rC:
	m.StepsLeft = c - 1
	a36 = Fn6059(m, aN, a9, 8637760)
	a = m.M
	c = m.StepsLeft
	bb = a36
	goto g
rB:
	m.StepsLeft = c - 1
	a35 = Fn6058(m, aN, a9, 8637760)
	a = m.M
	c = m.StepsLeft
	bb = a35
	goto g
rA:
	m.StepsLeft = c - 1
	a34 = Fn6057(m, aN, a9, 8637760)
	a = m.M
	c = m.StepsLeft
	bb = a34
	goto g
rv:
	abK = 25494080
	goto rw
rx:
	abL = 25493792
	goto ry
M0:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	abM = 0
	*(*int32)(unsafe.Add(a, uint32(a9))) = abM
	*(*int32)(unsafe.Add(a, uint32(xO))) = abM
	a4g = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(xM))) = a4g
	a4h = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	*(*int32)(unsafe.Add(a, uint32(a4h)+60)) = abG
	n = d
	o = -506806140916
	goto c
rm:
	bs8 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(oA)+24)) = bs8
	goto rn
ro:
	a4J = *(*int32)(unsafe.Add(a, uint32(xU)+4))
	ab0 = a4J
	goto rp
rq:
	a4K = *(*int32)(unsafe.Add(a, uint32(xW)+792))
	*(*int32)(unsafe.Add(a, uint32(xW)+792)) = a4K - 1
	goto rr
rs:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	FG = p
	FH = -506806140916
	goto rt
ru:
	n = d
	o = FH
	goto c
rf:
	a46 = *(*int32)(unsafe.Add(a, uint32(x1)+4))
	ab9 = a46
	goto rg
rh:
	a47 = *(*int32)(unsafe.Add(a, uint32(x2)+792))
	*(*int32)(unsafe.Add(a, uint32(x2)+792)) = a47 - 1
	goto ri
rj:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	FI = -506806140916
	goto rk
rl:
	n = d
	o = FI
	goto c
rc:
	if !(uint32(g) <= uint32(aca)) {
		a5c = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
		b = b + 4
		f = a5c
		p = -515396075520
		goto a
	}
	n = d
	o = -515396075520
	goto c
q7:
	a5j = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a5k = *(*int32)(unsafe.Add(a, uint32(a5j)+112))
	a5l = *(*int32)(unsafe.Add(a, uint32(a5k)+uint32(_consts[17])))
	a5m = *(*int32)(unsafe.Add(a, uint32(a5l+base.I32_wrap_i64(FK)&255<<2)+uint32(_consts[18])))
	acl = a5m
	goto rb
q8:
	a5p = *(*int32)(unsafe.Add(a, uint32(df)+112))
	a5q = *(*int32)(unsafe.Add(a, uint32(a5p)+uint32(_consts[17])))
	a5r = *(*int32)(unsafe.Add(a, uint32(a5q+x7&255<<2)+uint32(_consts[18])))
	oE = a5r
	goto eh
q9:
	x8 = iW + 1448
	iX = *(*int32)(unsafe.Add(a, uint32(df)+80))
	a5t = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	x9 = *(*int32)(unsafe.Add(a, uint32(iX)))
	aci = x9 + 24
	if !(uint32(aci) <= uint32(a5t)) {
		m.StepsLeft = c - 1
		a5w = Fn3395(m, df, 2, 44, 16, x8)
		a = m.M
		c = m.StepsLeft
		dg = a5w
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(iX))) = aci
	*(*int32)(unsafe.Add(a, uint32(x9))) = x8 | 2
	a5u = *(*int32)(unsafe.Add(a, uint32(iW)+1464))
	acj = a5u + 1
	*(*int32)(unsafe.Add(a, uint32(iW)+1464)) = acj
	ack = x9 + 8
	if acj != 200 {
		dg = ack
		goto cg
	}
	a5v = *(*int32)(unsafe.Add(a, uint32(iX)+156))
	*(*int32)(unsafe.Add(a, uint32(iW)+1456)) = a5v
	*(*int32)(unsafe.Add(a, uint32(iX)+156)) = x8
	dg = ack
	goto cg
ra:
	oE = 0
	goto eh
q2:
	a5D = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a5E = *(*int32)(unsafe.Add(a, uint32(a5D)+112))
	a5F = *(*int32)(unsafe.Add(a, uint32(a5E)+uint32(_consts[17])))
	a5G = *(*int32)(unsafe.Add(a, uint32(a5F+dh&255<<2)+uint32(_consts[18])))
	acx = a5G
	goto q6
q3:
	if uint32(dh&65535) <= 255 {
		goto M1
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bp)+84))
	a5M = int32(*(*uint8)(unsafe.Add(a, uint32(iZ)+1312)))
	if a5M != 0 {
		goto M2
	}
	m.StepsLeft = c - 1
	a5R = Fn3396(m, bp, 44)
	a = m.M
	c = m.StepsLeft
	di = a5R
di:
	if di == 0 {
		goto M3
	}
	a5S = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(di))), uint32(a5S))
	*(*uint16)(unsafe.Add(a, uint32(di)+8)) = uint16(dh)
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = 1
	gt = di
	goto a1
M1:
	a5J = *(*int32)(unsafe.Add(a, uint32(bp)+112))
	a5K = *(*int32)(unsafe.Add(a, uint32(a5J)+uint32(_consts[17])))
	a5L = *(*int32)(unsafe.Add(a, uint32(a5K+dh&255<<2)+uint32(_consts[18])))
	gt = a5L
	goto a1
M2:
	yc = iZ + 1448
	i0 = *(*int32)(unsafe.Add(a, uint32(bp)+80))
	a5N = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	yd = *(*int32)(unsafe.Add(a, uint32(i0)))
	acr = yd + 24
	if !(uint32(acr) <= uint32(a5N)) {
		m.StepsLeft = c - 1
		a5Q = Fn3395(m, bp, 2, 44, 16, yc)
		a = m.M
		c = m.StepsLeft
		di = a5Q
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = acr
	*(*int32)(unsafe.Add(a, uint32(yd))) = yc | 2
	a5O = *(*int32)(unsafe.Add(a, uint32(iZ)+1464))
	acs = a5O + 1
	*(*int32)(unsafe.Add(a, uint32(iZ)+1464)) = acs
	act = yd + 8
	if acs != 200 {
		di = act
		goto di
	}
	a5P = *(*int32)(unsafe.Add(a, uint32(i0)+156))
	*(*int32)(unsafe.Add(a, uint32(iZ)+1456)) = a5P
	*(*int32)(unsafe.Add(a, uint32(i0)+156)) = yc
	di = act
	goto di
M3:
	gt = 0
	goto a1
q4:
	ye = i1 + 1448
	i2 = *(*int32)(unsafe.Add(a, uint32(bp)+80))
	a5U = *(*int32)(unsafe.Add(a, uint32(i2)+4))
	yf = *(*int32)(unsafe.Add(a, uint32(i2)))
	acu = yf + 24
	if !(uint32(acu) <= uint32(a5U)) {
		m.StepsLeft = c - 1
		a5X = Fn3395(m, bp, 2, 44, 16, ye)
		a = m.M
		c = m.StepsLeft
		dj = a5X
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = acu
	*(*int32)(unsafe.Add(a, uint32(yf))) = ye | 2
	a5V = *(*int32)(unsafe.Add(a, uint32(i1)+1464))
	acv = a5V + 1
	*(*int32)(unsafe.Add(a, uint32(i1)+1464)) = acv
	acw = yf + 8
	if acv != 200 {
		dj = acw
		goto cf
	}
	a5W = *(*int32)(unsafe.Add(a, uint32(i2)+156))
	*(*int32)(unsafe.Add(a, uint32(i1)+1456)) = a5W
	*(*int32)(unsafe.Add(a, uint32(i2)+156)) = ye
	dj = acw
	goto cf
q5:
	gt = 0
	goto a1
eg:
	yj = 0
	m.StepsLeft = c - 1
	a6c = Fn2007(m, acG, acJ, yj)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(oG)+136)) = yj
	*(*int32)(unsafe.Add(a, uint32(oF)+124)) = yj
	a6d = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(yg))) = a6d
	a6e = *(*int32)(unsafe.Add(a, uint32(gu)+112))
	*(*int32)(unsafe.Add(a, uint32(a6e)+60)) = acE
	atC = base.I64_extend_i32_u(base.B2i32(a6c != -1)) | -515396075520
	if uint32(g) <= uint32(b+2) {
		n = d
		o = atC
		goto c
	}
	a6f = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = a6f
	p = atC
	goto a
qZ:
	m.StepsLeft = c - 1
	acF = Fn5955(m, yi, gu)
	a = m.M
	c = m.StepsLeft
	if acF == 0 {
		goto q1
	}
	a58 = *(*int32)(unsafe.Add(a, uint32(oG)+136))
	oH = a58
	acG = acF
	goto q0
qT:
	FL = -541165879296
	goto qY
qU:
	m.StepsLeft = c - 1
	acP = Fn5955(m, oK, gv)
	a = m.M
	c = m.StepsLeft
	if acP == 0 {
		goto dQ
	}
	a6l = *(*int32)(unsafe.Add(a, uint32(oJ)+136))
	oL = a6l
	acQ = acP
	goto qV
qW:
	m.StepsLeft = c - 1
	acR = Fn5955(m, oL, gv)
	a = m.M
	c = m.StepsLeft
	if acR == 0 {
		goto dQ
	}
	acS = acR
	goto qX
qG:
	m.StepsLeft = c - 1
	ac0 = Fn5955(m, i6, gw)
	a = m.M
	c = m.StepsLeft
	if ac0 == 0 {
		goto dP
	}
	a6w = *(*int32)(unsafe.Add(a, uint32(oO)+136))
	oP = a6w
	oQ = ac0
	goto qH
qI:
	m.StepsLeft = c - 1
	ac1 = Fn5955(m, oP, gw)
	a = m.M
	c = m.StepsLeft
	if ac1 == 0 {
		goto dP
	}
	i8 = ac1
	goto qJ
qK:
	be = i8 + 8
	goto qL
qM:
	bq = oQ + 8
	goto qN
hi:
	oY = (adj - bq) >> 1
	goto ce
qO:
	ac6 = i7 + bq
	if ac5 != 0 {
		goto M4
	}
	ac9 = 1
	a6E = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	yq = i7 + bq + ac9
	oT = ac6
M5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a6F = int32(*(*uint8)(unsafe.Add(a, uint32(oT))))
	if a6F == a6E {
		goto M6
	}
M7:
	ada = 1
	adb = oT - ada
	if uint32(bq) <= uint32(adb) {
		yq = yq - ada
		oT = adb
		goto M5
	}
	goto cd
M4:
	a6A = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	i9 = ac6
M8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a6B = int32(*(*uint8)(unsafe.Add(a, uint32(i9))))
	if a6A == a6B {
		goto M9
	}
Na:
	ac8 = i9 - 1
	if uint32(bq) <= uint32(ac8) {
		i9 = ac8
		goto M8
	}
	goto cd
M9:
	oS = 1
Nb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac7 = oS + be
	if uint32(oR+be) <= uint32(ac7) {
		goto Nc
	}
	a6C = int32(*(*uint8)(unsafe.Add(a, uint32(oS+i9))))
	a6D = int32(*(*uint8)(unsafe.Add(a, uint32(ac7))))
	if a6C == a6D {
		oS = oS + 1
		goto Nb
	}
	goto Na
Nc:
	oY = i9 - bq
	goto ce
M6:
	oU = be + 2
	yr = yq
Nd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(be+oR<<(uint(ac9)%32)) <= uint32(oU) {
		goto Ne
	}
	a6G = int32(*(*uint8)(unsafe.Add(a, uint32(yr))))
	a6H = int32(*(*uint16)(unsafe.Add(a, uint32(oU))))
	if a6G == a6H {
		oU = oU + 2
		yr = yr + 1
		goto Nd
	}
	goto M7
Ne:
	oY = oT - bq
	goto ce
qP:
	adc = 1
	add = bq + i7<<(uint(adc)%32)
	a6I = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	ys = add + 2
	oV = add
Nf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a6J = int32(*(*uint16)(unsafe.Add(a, uint32(oV))))
	if a6I == a6J {
		goto Ng
	}
Nh:
	ade = 2
	adf = oV - ade
	if uint32(bq) <= uint32(adf) {
		ys = ys - ade
		oV = adf
		goto Nf
	}
	goto cd
Ng:
	oW = be + adc
	yt = ys
Ni:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(oR+be) <= uint32(oW) {
		adj = oV
		goto hi
	}
	a6K = int32(*(*uint8)(unsafe.Add(a, uint32(oW))))
	a6L = int32(*(*uint16)(unsafe.Add(a, uint32(yt))))
	if a6K == a6L {
		oW = oW + 1
		yt = yt + 2
		goto Ni
	}
	goto Nh
qR:
	oX = 2
Nj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	adh = oX + be
	if uint32(be+oR<<(uint(adg)%32)) <= uint32(adh) {
		adj = ja
		goto hi
	}
	a6O = int32(*(*uint16)(unsafe.Add(a, uint32(oX+ja))))
	a6P = int32(*(*uint16)(unsafe.Add(a, uint32(adh))))
	if a6O == a6P {
		oX = oX + 2
		goto Nj
	}
	goto qS
qE:
	a6Z = int32(*(*uint8)(unsafe.Add(a, uint32(o2))))
	if a6Z&16 == 0 {
		goto Nk
	}
	o3 = yu
	o4 = o2
Nl:
	a61 = int32(*(*uint8)(unsafe.Add(a, uint32(o3))))
	if a61&16 == 0 {
		goto Nm
	}
	cl = o3
Nn:
	a62 = *(*int32)(unsafe.Add(a, uint32(o4)+8))
	ads = *(*int32)(unsafe.Add(a, uint32(o4)))
	if ads&64 != 0 {
		goto No
	}
	yx = a62
Np:
	o5 = *(*int32)(unsafe.Add(a, uint32(cl)))
	adt = 1024
	adu = o5 & adt
	gy = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if ads&adt != 0 {
		goto Nq
	}
	a66 = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if o5&64 != 0 {
		goto Nr
	}
	yB = a66
Ns:
	adC = 0
	adD = yx + adC
	if adu == adC {
		goto Nt
	}
	if gy == 0 {
		jc = 1
		goto bL
	}
	yC = yB
	yD = adD
	yE = gy - 1
Nu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	adE = int32(*(*uint16)(unsafe.Add(a, uint32(yD))))
	adF = int32(*(*uint8)(unsafe.Add(a, uint32(yC))))
	adG = base.B2i32(adE == adF)
	if adE != adF {
		jc = adG
		goto bL
	}
	adH = 1
	if yE != 0 {
		yC = yC + adH
		yD = yD + 2
		yE = yE - adH
		goto Nu
	}
	jc = adG
bL:
	o6 = jc
dj:
	FM = base.I64_extend_i32_u(o6) | -515396075520
	goto qF
Nk:
	m.StepsLeft = c - 1
	adq = Fn5955(m, o2, gx)
	a = m.M
	c = m.StepsLeft
	if adq == 0 {
		goto dO
	}
	a60 = *(*int32)(unsafe.Add(a, uint32(o1)+136))
	o3 = a60
	o4 = adq
	goto Nl
Nm:
	m.StepsLeft = c - 1
	adr = Fn5955(m, o3, gx)
	a = m.M
	c = m.StepsLeft
	if adr == 0 {
		goto dO
	}
	cl = adr
	goto Nn
No:
	yx = o4 + 8
	goto Np
Nq:
	adv = 0 + yx
	if adu != 0 {
		goto Nv
	}
	if gy == 0 {
		goto Nw
	}
	a65 = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if o5&64 != 0 {
		goto Nx
	}
	adx = a65
Ny:
	yy = adv
	yz = adx
	yA = gy - 1
Nz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ady = int32(*(*uint16)(unsafe.Add(a, uint32(yz))))
	adz = int32(*(*uint8)(unsafe.Add(a, uint32(yy))))
	adA = base.B2i32(ady == adz)
	if ady != adz {
		jc = adA
		goto bL
	}
	adB = 1
	if yA != 0 {
		yy = yy + adB
		yz = yz + 2
		yA = yA - adB
		goto Nz
	}
	jc = adA
	goto bL
Nv:
	a63 = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if o5&64 != 0 {
		goto NA
	}
	adw = a63
NB:
	m.StepsLeft = c - 1
	a64 = Fn1011(m, adv, adw, gy)
	a = m.M
	c = m.StepsLeft
	o6 = base.B2i32(a64 == 0)
	goto dj
NA:
	adw = cl + 8
	goto NB
Nw:
	o6 = 1
	goto dj
Nx:
	adx = cl + 8
	goto Ny
Nr:
	yB = cl + 8
	goto Ns
Nt:
	m.StepsLeft = c - 1
	a67 = Fn1011(m, adD, yB, gy<<1)
	a = m.M
	c = m.StepsLeft
	o6 = base.B2i32(a67 == 0)
	goto dj
qC:
	a7h = int32(*(*uint8)(unsafe.Add(a, uint32(o9))))
	if a7h&16 == 0 {
		goto NC
	}
	pa = yF
	je = o9
ND:
	a7j = int32(*(*uint8)(unsafe.Add(a, uint32(pa))))
	if a7j&16 == 0 {
		goto NE
	}
	bT = pa
NF:
	a7k = *(*int32)(unsafe.Add(a, uint32(je)+4))
	a7l = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	adQ = a7k - a7l
	a7m = *(*int32)(unsafe.Add(a, uint32(je)+8))
	adR = *(*int32)(unsafe.Add(a, uint32(je)))
	if adR&64 != 0 {
		goto NG
	}
	yI = a7m
NH:
	pb = *(*int32)(unsafe.Add(a, uint32(bT)))
	adS = 1024
	adT = pb & adS
	gA = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if adR&adS != 0 {
		goto NI
	}
	a7q = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if pb&64 != 0 {
		goto NJ
	}
	yM = a7q
NK:
	ad1 = 1
	ad2 = yI + adQ<<(uint(ad1)%32)
	if adT == 0 {
		goto NL
	}
	if gA == 0 {
		jf = ad1
		goto bM
	}
	yN = yM
	yO = ad2
	yP = gA - 1
NM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ad3 = int32(*(*uint16)(unsafe.Add(a, uint32(yO))))
	ad4 = int32(*(*uint8)(unsafe.Add(a, uint32(yN))))
	ad5 = base.B2i32(ad3 == ad4)
	if ad3 != ad4 {
		jf = ad5
		goto bM
	}
	ad6 = 1
	if yP != 0 {
		yN = yN + ad6
		yO = yO + 2
		yP = yP - ad6
		goto NM
	}
	jf = ad5
bM:
	pc = jf
dk:
	FN = base.I64_extend_i32_u(pc) | -515396075520
	goto qD
NC:
	m.StepsLeft = c - 1
	adO = Fn5955(m, o9, gz)
	a = m.M
	c = m.StepsLeft
	if adO == 0 {
		goto dN
	}
	a7i = *(*int32)(unsafe.Add(a, uint32(o8)+136))
	pa = a7i
	je = adO
	goto ND
NE:
	m.StepsLeft = c - 1
	adP = Fn5955(m, pa, gz)
	a = m.M
	c = m.StepsLeft
	if adP == 0 {
		goto dN
	}
	bT = adP
	goto NF
NG:
	yI = je + 8
	goto NH
NI:
	adU = adQ + yI
	if adT != 0 {
		goto NN
	}
	if gA == 0 {
		goto NO
	}
	a7p = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if pb&64 != 0 {
		goto NP
	}
	adW = a7p
NQ:
	yJ = adU
	yK = adW
	yL = gA - 1
NR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	adX = int32(*(*uint16)(unsafe.Add(a, uint32(yK))))
	adY = int32(*(*uint8)(unsafe.Add(a, uint32(yJ))))
	adZ = base.B2i32(adX == adY)
	if adX != adY {
		jf = adZ
		goto bM
	}
	ad0 = 1
	if yL != 0 {
		yJ = yJ + ad0
		yK = yK + 2
		yL = yL - ad0
		goto NR
	}
	jf = adZ
	goto bM
NN:
	a7n = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if pb&64 != 0 {
		goto NS
	}
	adV = a7n
NT:
	m.StepsLeft = c - 1
	a7o = Fn1011(m, adU, adV, gA)
	a = m.M
	c = m.StepsLeft
	pc = base.B2i32(a7o == 0)
	goto dk
NS:
	adV = bT + 8
	goto NT
NO:
	pc = 1
	goto dk
NP:
	adW = bT + 8
	goto NQ
NJ:
	yM = bT + 8
	goto NK
NL:
	m.StepsLeft = c - 1
	a7r = Fn1011(m, ad2, yM, gA<<1)
	a = m.M
	c = m.StepsLeft
	pc = base.B2i32(a7r == 0)
	goto dk
qB:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	a7z = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(yQ))) = a7z
	a7A = *(*int32)(unsafe.Add(a, uint32(jg)+112))
	*(*int32)(unsafe.Add(a, uint32(a7A)+60)) = aeb
	n = d
	o = -506806140916
	goto c
qA:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	a7I = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(yS))) = a7I
	a7J = *(*int32)(unsafe.Add(a, uint32(ji)+112))
	*(*int32)(unsafe.Add(a, uint32(a7J)+60)) = aeg
	n = d
	o = -506806140916
	goto c
qo:
	m.StepsLeft = c - 1
	yX = Fn5955(m, pd, gB)
	a = m.M
	c = m.StepsLeft
	if yX != 0 {
		a7Q = *(*int32)(unsafe.Add(a, uint32(yX)))
		jm = yX
		yY = a7Q
		goto qp
	}
	y4 = 0
	goto qy
qq:
	jn = jm + 8
	goto qr
qs:
	if aep == 0 {
		cm = jl
		goto dl
	}
	jo = jl
NU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yZ = int32(*(*int8)(unsafe.Add(a, uint32(jo+jn))))
	if 0 <= yZ {
		goto NV
	}
	if yZ != -96 {
		cm = jo
		goto dl
	}
NW:
	aeq = jo + 1
	if br != aeq {
		jo = aeq
		goto NU
	}
	cm = br
dl:
	if 0|base.B2i32(uint32(br) <= uint32(cm)) != 0 {
		em = br
		dk = cm
		goto ac
	}
	jp = br
NX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y0 = int32(*(*int8)(unsafe.Add(a, uint32(jn-1+jp))))
	if 0 <= y0 {
		goto NY
	}
	if y0 != -96 {
		em = jp
		dk = cm
		goto ac
	}
NZ:
	aer = jp - 1
	if uint32(cm) < uint32(aer) {
		jp = aer
		goto NX
	}
	y3 = cm
	goto qx
NV:
	a7S = int32(*(*uint8)(unsafe.Add(a, uint32(yZ)+uint32(_consts[22]))))
	if a7S != 0 {
		goto NW
	}
	cm = jo
	goto dl
NY:
	a7T = int32(*(*uint8)(unsafe.Add(a, uint32(y0)+uint32(_consts[22]))))
	if a7T != 0 {
		goto NZ
	}
	em = jp
	dk = cm
	goto ac
qu:
	a7U = int32(*(*uint8)(unsafe.Add(a, uint32(jq)+uint32(_consts[22]))))
	if a7U != 0 {
		goto ee
	}
	cn = pe
	goto cb
qw:
	a7X = int32(*(*uint8)(unsafe.Add(a, uint32(jr)+uint32(_consts[22]))))
	if a7X != 0 {
		goto ef
	}
	em = pf
	dk = cn
	goto ac
qz:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	*(*int32)(unsafe.Add(a, uint32(yW)+124)) = 0
	a71 = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(yU))) = a71
	a72 = *(*int32)(unsafe.Add(a, uint32(gB)+112))
	*(*int32)(unsafe.Add(a, uint32(a72)+60)) = aen
	n = d
	o = -506806140916
	goto c
qc:
	m.StepsLeft = c - 1
	y8 = Fn5955(m, pg, gC)
	a = m.M
	c = m.StepsLeft
	if y8 != 0 {
		a79 = *(*int32)(unsafe.Add(a, uint32(y8)))
		ju = y8
		y9 = a79
		goto qd
	}
	zf = 0
	goto qm
qe:
	jv = ju + 8
	goto qf
qg:
	if aeD == 0 {
		co = jt
		goto dm
	}
	jw = jt
N0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	za = int32(*(*int8)(unsafe.Add(a, uint32(jw+jv))))
	if 0 <= za {
		goto N1
	}
	if za != -96 {
		co = jw
		goto dm
	}
N2:
	aeE = jw + 1
	if bs != aeE {
		jw = aeE
		goto N0
	}
	co = bs
dm:
	if 1|base.B2i32(uint32(bs) <= uint32(co)) != 0 {
		en = bs
		dl = co
		goto ab
	}
	jx = bs
N3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	zb = int32(*(*int8)(unsafe.Add(a, uint32(jv-1+jx))))
	if 0 <= zb {
		goto N4
	}
	if zb != -96 {
		en = jx
		dl = co
		goto ab
	}
N5:
	aeF = jx - 1
	if uint32(co) < uint32(aeF) {
		jx = aeF
		goto N3
	}
	ze = co
	goto ql
N1:
	a8b = int32(*(*uint8)(unsafe.Add(a, uint32(za)+uint32(_consts[22]))))
	if a8b != 0 {
		goto N2
	}
	co = jw
	goto dm
N4:
	a8c = int32(*(*uint8)(unsafe.Add(a, uint32(zb)+uint32(_consts[22]))))
	if a8c != 0 {
		goto N5
	}
	en = jx
	dl = co
	goto ab
qi:
	a8d = int32(*(*uint8)(unsafe.Add(a, uint32(jy)+uint32(_consts[22]))))
	if a8d != 0 {
		goto ec
	}
	cp = ph
	goto ca
qk:
	a8g = int32(*(*uint8)(unsafe.Add(a, uint32(jz)+uint32(_consts[22]))))
	if a8g != 0 {
		goto ed
	}
	en = pi
	dl = cp
	goto ab
qn:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	*(*int32)(unsafe.Add(a, uint32(y7)+124)) = 0
	a8k = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(y5))) = a8k
	a8l = *(*int32)(unsafe.Add(a, uint32(gC)+112))
	*(*int32)(unsafe.Add(a, uint32(a8l)+60)) = aeB
	n = d
	o = -506806140916
	goto c
p0:
	m.StepsLeft = c - 1
	zj = Fn5955(m, pj, gD)
	a = m.M
	c = m.StepsLeft
	if zj != 0 {
		a8s = *(*int32)(unsafe.Add(a, uint32(zj)))
		jB = zj
		zk = a8s
		goto p1
	}
	zq = 0
	goto qa
p2:
	jC = jB + 8
	goto p3
p4:
	if aeQ == 0 {
		cq = gE
		goto dn
	}
	jD = gE
N6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	zl = int32(*(*int8)(unsafe.Add(a, uint32(jD+jC))))
	if 0 <= zl {
		goto N7
	}
	if zl != -96 {
		cq = jD
		goto dn
	}
N8:
	aeR = jD + 1
	if bt != aeR {
		jD = aeR
		goto N6
	}
	cq = bt
dn:
	if 0|base.B2i32(uint32(bt) <= uint32(cq)) != 0 {
		eo = bt
		dm = cq
		goto aa
	}
	jE = bt
N9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	zm = int32(*(*int8)(unsafe.Add(a, uint32(jC-1+jE))))
	if 0 <= zm {
		goto Oa
	}
	if zm != -96 {
		eo = jE
		dm = cq
		goto aa
	}
Ob:
	aeS = jE - 1
	if uint32(cq) < uint32(aeS) {
		jE = aeS
		goto N9
	}
	zp = cq
	goto p9
N7:
	a8u = int32(*(*uint8)(unsafe.Add(a, uint32(zl)+uint32(_consts[22]))))
	if a8u != 0 {
		goto N8
	}
	cq = jD
	goto dn
Oa:
	a8v = int32(*(*uint8)(unsafe.Add(a, uint32(zm)+uint32(_consts[22]))))
	if a8v != 0 {
		goto Ob
	}
	eo = jE
	dm = cq
	goto aa
p6:
	a8w = int32(*(*uint8)(unsafe.Add(a, uint32(jF)+uint32(_consts[22]))))
	if a8w != 0 {
		goto ea
	}
	cr = pk
	goto b9
p8:
	a8z = int32(*(*uint8)(unsafe.Add(a, uint32(jG)+uint32(_consts[22]))))
	if a8z != 0 {
		goto eb
	}
	eo = pl
	dm = cr
	goto aa
qb:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	*(*int32)(unsafe.Add(a, uint32(zi)+124)) = 0
	a8D = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(zg))) = a8D
	a8E = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	*(*int32)(unsafe.Add(a, uint32(a8E)+60)) = aeO
	n = d
	o = -506806140916
	goto c
pZ:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	*(*int32)(unsafe.Add(a, uint32(zu))) = 0
	a8P = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(zs))) = a8P
	a8Q = *(*int32)(unsafe.Add(a, uint32(jH)+112))
	*(*int32)(unsafe.Add(a, uint32(a8Q)+60)) = ae0
	n = d
	o = -506806140916
	goto c
pW:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	FO = p
	FP = -506806140916
	goto pX
pY:
	n = d
	o = FP
	goto c
pV:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	afl = 0
	*(*int32)(unsafe.Add(a, uint32(zB))) = afl
	*(*int32)(unsafe.Add(a, uint32(zA))) = afl
	a87 = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(zy))) = a87
	a88 = *(*int32)(unsafe.Add(a, uint32(jJ)+112))
	*(*int32)(unsafe.Add(a, uint32(a88)+60)) = afh
	n = d
	o = -506806140916
	goto c
d9:
	afs = afn << 3
	*(*int64)(unsafe.Add(a, uint32(q+afs))) = -489626271744
	*(*int64)(unsafe.Add(a, uint32(afs+e))) = base.I64_extend_i32_u(afr)
	aft = b + 2
	if uint32(g) <= uint32(aft) {
		b = aft
		f = 465
		goto a
	}
	a9h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b = b + 4
	f = a9h
	goto a
pR:
	*(*int64)(unsafe.Add(a, uint32(aw)+1120)) = -523986010112
	zE = *(*int32)(unsafe.Add(a, uint32(aw)+112))
	*(*int32)(unsafe.Add(a, uint32(aw)+1104)) = zE + 3936
	afp = *(*int32)(unsafe.Add(a, uint32(zE)+3940))
	*(*int32)(unsafe.Add(a, uint32(aw)+1108)) = afp
	*(*int32)(unsafe.Add(a, uint32(afp))) = zD
	*(*int32)(unsafe.Add(a, uint32(zE)+3940)) = zD
	goto pS
pT:
	*(*int32)(unsafe.Add(a, uint32(aw)+1140)) = 0
	zG = *(*int32)(unsafe.Add(a, uint32(aw)+112))
	*(*int32)(unsafe.Add(a, uint32(aw)+1128)) = zG + 3816
	afq = *(*int32)(unsafe.Add(a, uint32(zG)+3820))
	*(*int32)(unsafe.Add(a, uint32(aw)+1132)) = afq
	*(*int32)(unsafe.Add(a, uint32(afq))) = zF
	*(*int32)(unsafe.Add(a, uint32(zG)+3820)) = zF
	goto pU
pO:
	if base.B2i32(FR != -485331304448)&base.B2i32(FR != -489626271744) != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	afv = pp << 3
	*(*int64)(unsafe.Add(a, uint32(q+afv))) = 0
	*(*int64)(unsafe.Add(a, uint32(afv+e))) = FQ
	goto d8
pP:
	a9j = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a9k = *(*int32)(unsafe.Add(a, uint32(a9j)+112))
	a9l = *(*int32)(unsafe.Add(a, uint32(a9k)+uint32(_consts[17])))
	btv = int64(*(*uint32)(unsafe.Add(a, uint32(a9l+zH<<2)+uint32(_consts[23]))))
	afw = pp << 3
	*(*int64)(unsafe.Add(a, uint32(q+afw))) = 0
	*(*int64)(unsafe.Add(a, uint32(afw+e))) = btv | -489626271744
	goto d8
pQ:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	bM = jL
	bN = zI
	bO = afB
	bP = afA
	goto h
pL:
	pr = 0
	zM = afN
	zN = afM
	goto d7
pJ:
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = afK
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = ax + 12
	a9w = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ag + 20
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = a9w
	afP = ag + 28
	goto pM
pK:
	a9A = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ag + 20
	pr = 0
	zM = a9A
	zN = ax + 12
	goto d7
pN:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	a9H = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(zK))) = a9H
	a9I = *(*int32)(unsafe.Add(a, uint32(ax)+112))
	*(*int32)(unsafe.Add(a, uint32(a9I)+60)) = afI
	n = d
	o = -506806140916
	goto c
pH:
	a9N = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(atM))))
	a9O = *(*int32)(unsafe.Add(a, uint32(a9N)))
	afR = *(*int32)(unsafe.Add(a, uint32(a9O)))
	a9P = int32(*(*uint8)(unsafe.Add(a, uint32(afR)+6)))
	if a9P&8 != 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	FS = base.I64_extend_i32_u(base.B2i32(afR == 25358736)) | -515396075520
	goto pI
pE:
	a9Z = int32(*(*uint8)(unsafe.Add(a, uint32(jN+17))))
	jO = a9Z & 1
	goto a0
pF:
	a90 = int32(*(*uint8)(unsafe.Add(a, uint32(jN+24))))
	jO = a90 & 1
	goto a0
pG:
	afV = *(*int32)(unsafe.Add(a, uint32(jN)+8))
	a92 = *(*int32)(unsafe.Add(a, uint32(afV)))
	a93 = *(*int32)(unsafe.Add(a, uint32(a92)+136))
	m.StepsLeft = c - 1
	a94 = m.T0[a93].(func(*base.Module, int32, int32) int32)(m, afV, jN)
	a = m.M
	c = m.StepsLeft
	jO = a94
	goto a0
pz:
	FU = -515396075519
	goto pA
pC:
	m.StepsLeft = c - 1
	Fn11038(m, bU, 124, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto pD
pe:
	agc = 1
	goto pf
pl:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
pg:
	goto ay
ph:
	agf = 25494080
	goto pi
pj:
	agg = 25493792
	goto pk
pm:
	agk = 1
	goto pn
pt:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
po:
	agp = 1
	goto pu
pp:
	agn = 25494080
	goto pq
pr:
	ago = 25493792
	goto ps
pv:
	agr = 25494080
	goto pw
px:
	ags = 25493792
	goto py
oT:
	agw = 1
	goto oU
o0:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
oV:
	goto ax
oW:
	agz = 25494080
	goto oX
oY:
	agA = 25493792
	goto oZ
o1:
	agE = 1
	goto o2
o8:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
o3:
	agJ = 1
	goto o9
o4:
	agH = 25494080
	goto o5
o6:
	agI = 25493792
	goto o7
pa:
	agL = 25494080
	goto pb
pc:
	agM = 25493792
	goto pd
oM:
	bch = *(*int32)(unsafe.Add(a, uint32(z1)))
	if bch != 0 {
		dt = ds
		goto A
	}
	bci = *(*int32)(unsafe.Add(a, uint32(z1)+16))
	if bci != 0 {
		dt = ds
		goto A
	}
	goto oN
oO:
	bcj = *(*int32)(unsafe.Add(a, uint32(pA)+4))
	if bcj != 0 {
		dt = ds
		goto A
	}
	bck = *(*int32)(unsafe.Add(a, uint32(pA)))
	if bck != 0 {
		dt = ds
		goto A
	}
	bcl = *(*int32)(unsafe.Add(a, uint32(pA)+16))
	if bcl != 0 {
		dt = ds
		goto A
	}
	goto oP
d5:
	ag3 = 1
	if base.B2i32(bca != agY) == 0 {
		jZ = ag3
		goto aW
	}
	bcx = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if bcx == 0 {
		jZ = ag3
		goto aW
	}
	m.StepsLeft = c - 1
	bcy = Fn1070(m, ay+12, bV, dr, jY)
	a = m.M
	c = m.StepsLeft
	jZ = bcy
	goto aW
d4:
	m.StepsLeft = c - 1
	bcw = Fn7013(m, bV, dr, jY, py, ag0, ay+12)
	a = m.M
	c = m.StepsLeft
	if bcw != 0 {
		goto d5
	}
	jZ = 0
	goto aW
oQ:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	FV = -506806140916
	goto oR
oS:
	n = d
	o = FV
	goto c
oC:
	bK = 0
	bcL = m.G0
	aha = 16
	cs = bcL - aha
	m.G0 = cs
	z5 = d + aha
	bC = *(*int64)(unsafe.Add(a, uint32(z5)))
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = 2
	at4 = bC & -4294967296
	if at4 != -489626271744 {
		goto Oc
	}
	z6 = base.I32_wrap_i64(bC)
	ahb = *(*int32)(unsafe.Add(a, uint32(z6)))
	if ahb&8 == 0 {
		goto Od
	}
	j1 = ahb
	gK = z6
Oe:
	if j1&512 == 0 {
		Ai = gK
		goto do
	}
	if j1&2048 != 0 {
		bw = bK
		goto k
	}
	bcN = *(*int32)(unsafe.Add(a, uint32(gK)+8))
	if j1&64 != 0 {
		goto Of
	}
	ep = bcN
Og:
	pC = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	if j1&1024 == 0 {
		goto Oh
	}
	if uint32(pC) < 2 {
		bw = bK
		goto k
	}
	bcO = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	ahc = (bcO - 48) & 255
	z8 = ep + 1
Oi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bcP = int32(*(*uint8)(unsafe.Add(a, uint32(z8))))
	ahd = ahc*10 + (bcP-48)&255
	ahe = z8 + 1
	if uint32(ahe) < uint32(pC+ep) {
		ahc = ahd
		z8 = ahe
		goto Oi
	}
	ahk = ahd
Oj:
	if ahk < 0 {
		Ai = gK
		goto do
	}
	bw = bK
k:
	m.G0 = cs + 16
	if bw == 0 {
		goto oL
	}
	goto dJ
hj:
	gL = *(*int32)(unsafe.Add(a, uint32(du)))
	Aj = *(*int32)(unsafe.Add(a, uint32(s)+112))
	pF = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if pF&7 == 0 {
		goto Ok
	}
	ahu = pF ^ 4 + 8
Ol:
	bc8 = *(*int32)(unsafe.Add(a, uint32(ahu)))
	bW = Aj + 7536 + (bc8+int32(uint32(gL)>>3)^int32(uint32(gL)>>13))&1023<<4
	ahv = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	if ahv&16 == 0 {
		bw = bK
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = ahv & 15
	if ct == 0 {
		goto T
	}
	W = *(*int32)(unsafe.Add(a, uint32(gL)+16))
	bc9 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bc9&64 != 0 {
		goto Om
	}
On:
	ah4 = 0
	bdq = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if bdq == E {
		dv = W
		dw = ah4
		goto v
	}
	if ct == 1 {
		goto w
	}
	bdr = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if bdr == E {
		ah8 = W
		goto hk
	}
	if uint32(ct) < 3 {
		goto w
	}
	bds = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if bds == E {
		ah7 = W
		goto hl
	}
	if ct == 3 {
		goto w
	}
	bdt = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if E == bdt {
		goto Oo
	}
	if uint32(ct) < 5 {
		goto w
	}
	bdu = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if bdu == E {
		ah6 = W
		goto hm
	}
	if ct == 5 {
		goto w
	}
	bdv = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if E == bdv {
		goto Op
	}
	if uint32(ct) < 7 {
		goto w
	}
	bdw = *(*int32)(unsafe.Add(a, uint32(W)+28))
	if bdw == E {
		ah5 = W
		goto hn
	}
	if ct == 7 {
		goto w
	}
	bdx = *(*int32)(unsafe.Add(a, uint32(W)+32))
	if bdx != E {
		goto w
	}
	dx = W
	eq = 7
aP:
	bdH = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if bdH&8 != 0 {
		goto Oq
	}
	bdJ = *(*int32)(unsafe.Add(a, uint32(dx+eq<<2)+44))
	AB = bdJ
Or:
	if AB&24 == 0 {
		goto Os
	}
Ot:
	*(*int64)(unsafe.Add(a, uint32(z5)+8)) = -515396075519
Ou:
	bw = 1
	goto k
do:
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = Ai
	goto hj
Ov:
	pD = cs + 4
	pE = 0
	q1 = bC & -4294967296
	if q1 != -515396075520 {
		goto Ow
	}
	bc1 = *(*int32)(unsafe.Add(a, uint32(s)+112))
	bc2 = *(*int32)(unsafe.Add(a, uint32(bc1)+uint32(_consts[2])))
	if base.I32_wrap_i64(bC) != 0 {
		goto Ox
	}
	ahl = 544
Oy:
	bc3 = *(*int32)(unsafe.Add(a, uint32(bc2+ahl)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = bc3
dp:
	j2 = 1
bN:
	ahr = j2
Oz:
	if ahr != 0 {
		goto hj
	}
	bw = bK
	goto k
Oc:
	if at4 != -485331304448 {
		goto Ov
	}
	Ai = base.I32_wrap_i64(bC) | 4
	goto do
Oh:
	if uint32(pC) < 2 {
		bw = bK
		goto k
	}
	bcT = int32(*(*uint16)(unsafe.Add(a, uint32(ep))))
	ahh = (bcT + 208) & 255
	Ad = ep + 2
OA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bcU = int32(*(*uint16)(unsafe.Add(a, uint32(Ad))))
	ahi = ahh*10 + (bcU+208)&255
	ahj = Ad + 2
	if uint32(ahj) < uint32(ep+pC<<1) {
		ahh = ahi
		Ad = ahj
		goto OA
	}
	ahk = ahi
	goto Oj
OB:
	bcQ = *(*int32)(unsafe.Add(a, uint32(s)+1100))
	if bcQ < 2 {
		bw = bK
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s)+1100)) = 0
	z9 = s + 1104
	bcR = *(*int32)(unsafe.Add(a, uint32(s)+1104))
	if z9 == bcR {
		goto OC
	}
OD:
	*(*int64)(unsafe.Add(a, uint32(s)+1120)) = -523986010112
	Ab = s + 1128
	bcS = *(*int32)(unsafe.Add(a, uint32(s)+1128))
	if Ab == bcS {
		goto OE
	}
OF:
	*(*int32)(unsafe.Add(a, uint32(s)+1140)) = 0
	bw = bK
	goto k
Od:
	m.StepsLeft = c - 1
	z7 = Fn6706(m, s, z6)
	a = m.M
	c = m.StepsLeft
	if z7 == 0 {
		goto OB
	}
	bcM = *(*int32)(unsafe.Add(a, uint32(z7)))
	j1 = bcM
	gK = z7
	goto Oe
Of:
	ep = gK + 8
	goto Og
OC:
	*(*int64)(unsafe.Add(a, uint32(s)+1120)) = -523986010112
	Aa = *(*int32)(unsafe.Add(a, uint32(s)+112))
	*(*int32)(unsafe.Add(a, uint32(s)+1104)) = Aa + 3936
	ahf = *(*int32)(unsafe.Add(a, uint32(Aa)+3940))
	*(*int32)(unsafe.Add(a, uint32(s)+1108)) = ahf
	*(*int32)(unsafe.Add(a, uint32(ahf))) = z9
	*(*int32)(unsafe.Add(a, uint32(Aa)+3940)) = z9
	goto OD
OE:
	*(*int32)(unsafe.Add(a, uint32(s)+1140)) = 0
	Ac = *(*int32)(unsafe.Add(a, uint32(s)+112))
	*(*int32)(unsafe.Add(a, uint32(s)+1128)) = Ac + 3816
	ahg = *(*int32)(unsafe.Add(a, uint32(Ac)+3820))
	*(*int32)(unsafe.Add(a, uint32(s)+1132)) = ahg
	*(*int32)(unsafe.Add(a, uint32(ahg))) = Ab
	*(*int32)(unsafe.Add(a, uint32(Ac)+3820)) = Ab
	goto OF
OG:
	if 18446743536838639615 < uint64(bC) {
		j2 = pE
		goto bN
	}
	ln = base.F64_reinterpret_i64(bC)
	if q1 == -541165879296 {
		goto OH
	}
	ahm = 0
	if base.B2i32(18446743528248705023 < uint64(bC))|base.B2i32(9218868437227405311 < uint64(bC&9223372036854775807))|(base.B2i32(base.F64_ge(ln, float64(-9.223372036854776e+18)) == ahm)|base.B2i32(base.F64_le(ln, float64(9.223372036854775e+18)) == ahm)) != 0 {
		goto dq
	}
	at5 = base.I64_trunc_sat_f64_s(ln)
	if 4294967294 < uint64(at5) {
		goto dq
	}
	if base.F64_eq(ln, base.F64_convert_i64_s(at5)) != 0 {
		j2 = pE
		goto bN
	}
dq:
	if uint64(bC) < 18446743528248705024 {
		goto OI
	}
	awD = base.F64_convert_i32_s(base.I32_wrap_i64(bC))
OJ:
	m.StepsLeft = c - 1
	ahn = Fn1794(m, s, awD)
	a = m.M
	c = m.StepsLeft
	if ahn == 0 {
		goto OK
	}
	*(*int32)(unsafe.Add(a, uint32(pD))) = ahn
	goto dp
Ow:
	if q1 == -523986010112 {
		bcY = *(*int32)(unsafe.Add(a, uint32(s)+112))
		bcZ = *(*int32)(unsafe.Add(a, uint32(bcY)+uint32(_consts[2])))
		bc0 = *(*int32)(unsafe.Add(a, uint32(bcZ)+2112))
		*(*int32)(unsafe.Add(a, uint32(pD))) = bc0
		goto dp
	}
	if q1 != -532575944704 {
		goto OG
	}
	bcV = *(*int32)(unsafe.Add(a, uint32(s)+112))
	bcW = *(*int32)(unsafe.Add(a, uint32(bcV)+uint32(_consts[2])))
	bcX = *(*int32)(unsafe.Add(a, uint32(bcW)+1300))
	*(*int32)(unsafe.Add(a, uint32(pD))) = bcX
	goto dp
Ox:
	ahl = 1876
	goto Oy
OH:
	if base.B2i32(bC&2147483648 == 0) == 0 {
		goto dq
	}
	j2 = pE
	goto bN
OI:
	awD = ln
	goto OJ
OK:
	bc4 = *(*int32)(unsafe.Add(a, uint32(s)+1100))
	if bc4 < 2 {
		j2 = pE
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(s)+1100)) = 0
	Ae = s + 1104
	bc5 = *(*int32)(unsafe.Add(a, uint32(s)+1104))
	if Ae == bc5 {
		goto OL
	}
OM:
	*(*int64)(unsafe.Add(a, uint32(s)+1120)) = -523986010112
	Ag = s + 1128
	bc6 = *(*int32)(unsafe.Add(a, uint32(s)+1128))
	if Ag == bc6 {
		goto ON
	}
OO:
	ahq = 0
	*(*int32)(unsafe.Add(a, uint32(s)+1140)) = ahq
	ahr = ahq
	goto Oz
OL:
	*(*int64)(unsafe.Add(a, uint32(s)+1120)) = -523986010112
	Af = *(*int32)(unsafe.Add(a, uint32(s)+112))
	*(*int32)(unsafe.Add(a, uint32(s)+1104)) = Af + 3936
	aho = *(*int32)(unsafe.Add(a, uint32(Af)+3940))
	*(*int32)(unsafe.Add(a, uint32(s)+1108)) = aho
	*(*int32)(unsafe.Add(a, uint32(aho))) = Ae
	*(*int32)(unsafe.Add(a, uint32(Af)+3940)) = Ae
	goto OM
ON:
	*(*int32)(unsafe.Add(a, uint32(s)+1140)) = 0
	Ah = *(*int32)(unsafe.Add(a, uint32(s)+112))
	*(*int32)(unsafe.Add(a, uint32(s)+1128)) = Ah + 3816
	ahp = *(*int32)(unsafe.Add(a, uint32(Ah)+3820))
	*(*int32)(unsafe.Add(a, uint32(s)+1132)) = ahp
	*(*int32)(unsafe.Add(a, uint32(ahp))) = Ag
	*(*int32)(unsafe.Add(a, uint32(Ah)+3820)) = Ag
	goto OO
Ok:
	bc7 = *(*int32)(unsafe.Add(a, uint32(pF)))
	ahs = 192
	if bc7&ahs == ahs {
		goto OP
	}
	aht = 20
OQ:
	ahu = pF + aht
	goto Ol
OP:
	aht = 28
	goto OQ
T:
	bdO = *(*int32)(unsafe.Add(a, uint32(du)))
	bdP = *(*int32)(unsafe.Add(a, uint32(bdO)))
	pH = *(*int32)(unsafe.Add(a, uint32(bdP)))
	if pH == 25377512 {
		goto ho
	}
	AD = *(*int32)(unsafe.Add(a, uint32(pH)+8))
	if AD == 0 {
		pI = pH
		goto hp
	}
	bdQ = *(*int32)(unsafe.Add(a, uint32(AD)+16))
	if bdQ == 0 {
		pI = pH
		goto hp
	}
	aic = *(*int32)(unsafe.Add(a, uint32(AD)+20))
	if aic == 0 {
		bw = bK
		goto k
	}
	bdR = *(*int32)(unsafe.Add(a, uint32(s)+112))
	bdS = *(*int32)(unsafe.Add(a, uint32(bdR)+uint32(_consts[2])))
	m.StepsLeft = c - 1
	bdT = m.T0[aic].(func(*base.Module, int32, int32, int32) int32)(m, bdS, E, du)
	a = m.M
	c = m.StepsLeft
	if bdT != 0 {
		bw = bK
		goto k
	}
	bdU = *(*int32)(unsafe.Add(a, uint32(du)))
	bdV = *(*int32)(unsafe.Add(a, uint32(bdU)))
	bdW = *(*int32)(unsafe.Add(a, uint32(bdV)))
	pI = bdW
hp:
	if base.B2i32(uint32(pI) < 25493792)|base.B2i32(25494656 <= uint32(pI)) != 0 {
		goto ho
	}
	aid = 0
	if E&7 != 0 {
		j6 = aid
		goto bO
	}
	bdX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if bdX == 0 {
		j6 = aid
		goto bO
	}
	bdY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aie = *(*int32)(unsafe.Add(a, uint32(E)))
	if aie&64 != 0 {
		goto OR
	}
	AE = bdY
OS:
	if aie&1024 != 0 {
		goto OT
	}
	bd0 = int32(*(*uint16)(unsafe.Add(a, uint32(AE))))
	AF = bd0
OU:
	if uint32((AF-48)&65535) < 10 {
		j6 = 1
		goto bO
	}
	aif = AF - 45
	if 33 < uint32(aif&65535) {
		j6 = 0
		goto bO
	}
	j6 = base.I32_wrap_i64(int64(base.Ui64(int64(8858370049)) >> (uint(base.I64_extend_i32_u(aif)) % 64)))
bO:
	if j6&1 != 0 {
		bw = bK
		goto k
	}
ho:
	bd1 = int32(*(*uint16)(unsafe.Add(a, uint32(Aj)+uint32(_consts[19]))))
	bd2 = 255
	*(*uint8)(unsafe.Add(a, uint32(bW)+14)) = uint8(bd2)
	*(*uint16)(unsafe.Add(a, uint32(bW)+12)) = uint16(bd1)
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(bW))) = gL
	*(*int64)(unsafe.Add(a, uint32(z5)+8)) = -515396075520
	goto Ou
Om:
	ahw = *(*int32)(unsafe.Add(a, uint32(W)+40))
	if ahw == 0 {
		goto OV
	}
	bf = ahw
OW:
	bdb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if E != bdb {
		goto OX
	}
	ahy = bf
OY:
	ahz = *(*int32)(unsafe.Add(a, uint32(ahy)+4))
	if ahz != 0 {
		Au = ahz
		goto hq
	}
	goto T
hr:
	bdn = *(*int32)(unsafe.Add(a, uint32(s)+1100))
	if 2 <= bdn {
		goto OZ
	}
O0:
	goto On
OV:
	m.StepsLeft = c - 1
	bda = Fn5470(m, W, s)
	a = m.M
	c = m.StepsLeft
	if bda == 0 {
		goto hr
	}
	ahx = *(*int32)(unsafe.Add(a, uint32(W)+40))
	if ahx == 0 {
		goto hr
	}
	bf = ahx
	goto OW
O1:
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = 0
	goto T
hq:
	Av = Au & -8
	if Av == 0 {
		goto T
	}
	ah1 = Au & 7
	if base.B2i32(W == Av)&base.B2i32(uint32(ct) <= uint32(ah1)) != 0 {
		goto T
	}
	dx = Av
	eq = ah1
	goto aP
O2:
	Ak = cs + 8
	bdd = *(*int32)(unsafe.Add(a, uint32(bf)+28))
	if bdd == 0 {
		goto O3
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(bf)+24))
	ahA = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+16)))
	ahB = 32 - ahA
	if j3 != 0 {
		goto O4
	}
	ahC = 0
O5:
	Al = j3 + ahC<<2
	ahD = E & 7
	if ahD != 0 {
		goto O6
	}
	bdf = *(*int32)(unsafe.Add(a, uint32(E)))
	ahE = 192
	if bdf&ahE == ahE {
		goto O7
	}
	ahF = 20
O8:
	bdg = *(*int32)(unsafe.Add(a, uint32(E+ahF)))
	Am = bdg
hs:
	ahG = Am * -1640531527
	if uint32(ahG) <= 1 {
		goto O9
	}
	pG = ahG & -2
Pa:
	ahH = int32(uint32(pG) >> (uint(ahA) % 32))
	ahI = ahH << 2
	An = Al + ahI
	Ao = ahI + j3
	ahJ = *(*int32)(unsafe.Add(a, uint32(Ao)))
	if ahJ == 0 {
		j4 = An
		j5 = Ao
		goto bP
	}
	if pG == ahJ&-2 {
		goto Pb
	}
Pc:
	ahL = -1
	ahM = int32(int64(ahL<<(uint(ahB)%32)) ^ int64(ahL))
	ahN = ahM & (ahH + 1)
	ahO = ahN << 2
	ahP = Al + ahO
	Ap = ahO + j3
	ahQ = *(*int32)(unsafe.Add(a, uint32(Ap)))
	if ahQ == 0 {
		j4 = ahP
		j5 = Ap
		goto bP
	}
	Aq = 2
	Ar = ahP
	ahR = ahQ
	ahS = Ap
	ahT = ahN
Pd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if pG == ahR&-2 {
		goto Pe
	}
Pf:
	ahV = (Aq + ahT) & ahM
	ahW = ahV << 2
	ahX = Al + ahW
	As = ahW + j3
	ahY = *(*int32)(unsafe.Add(a, uint32(As)))
	if ahY != 0 {
		Aq = Aq + 1
		Ar = ahX
		ahR = ahY
		ahS = As
		ahT = ahV
		goto Pd
	}
	j4 = ahX
	j5 = As
bP:
	*(*int32)(unsafe.Add(a, uint32(Ak)+4)) = j5
	*(*int32)(unsafe.Add(a, uint32(Ak))) = j4
Pg:
	btG = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = btG
	at6 = *(*int64)(unsafe.Add(a, uint32(cs)+8))
	*(*int32)(unsafe.Add(a, uint32(bf))) = E
	At = base.I32_wrap_i64(at6)
	if At == 0 {
		goto O1
	}
	ahZ = base.I32_wrap_i64(int64(uint64(at6) >> 32))
	bdj = *(*int32)(unsafe.Add(a, uint32(ahZ)))
	if 2 <= uint32(bdj) {
		goto Ph
	}
	ah0 = 0
Pi:
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = ah0
	bdl = *(*int32)(unsafe.Add(a, uint32(ahZ)))
	if uint32(bdl) < 2 {
		goto T
	}
	bdm = *(*int32)(unsafe.Add(a, uint32(At)))
	Au = bdm
	goto hq
OX:
	bdc = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if bdc != E {
		goto O2
	}
	ahy = bf + 8
	goto OY
O3:
	*(*int64)(unsafe.Add(a, uint32(Ak))) = 0
	goto Pg
O4:
	ahC = int32(1) << (uint(ahB) % 32)
	goto O5
O6:
	if ahD != 4 {
		Am = E * -1640531527
		goto hs
	}
	bde = *(*int32)(unsafe.Add(a, uint32(E^4)+8))
	Am = bde
	goto hs
O7:
	ahF = 28
	goto O8
O9:
	pG = -2
	goto Pa
Pb:
	ahK = *(*int32)(unsafe.Add(a, uint32(An)))
	bdh = *(*int32)(unsafe.Add(a, uint32(ahK&-8+ahK&7<<2)+4))
	if bdh == E {
		j4 = An
		j5 = Ao
		goto bP
	}
	goto Pc
Pe:
	ahU = *(*int32)(unsafe.Add(a, uint32(Ar)))
	bdi = *(*int32)(unsafe.Add(a, uint32(ahU&-8+ahU&7<<2)+4))
	if bdi == E {
		j4 = Ar
		j5 = ahS
		goto bP
	}
	goto Pf
Ph:
	bdk = *(*int32)(unsafe.Add(a, uint32(At)))
	ah0 = bdk
	goto Pi
OZ:
	*(*int32)(unsafe.Add(a, uint32(s)+1100)) = 0
	Aw = s + 1104
	bdo = *(*int32)(unsafe.Add(a, uint32(s)+1104))
	if Aw == bdo {
		goto Pj
	}
Pk:
	*(*int64)(unsafe.Add(a, uint32(s)+1120)) = -523986010112
	Ay = s + 1128
	bdp = *(*int32)(unsafe.Add(a, uint32(s)+1128))
	if Ay == bdp {
		goto Pl
	}
Pm:
	*(*int32)(unsafe.Add(a, uint32(s)+1140)) = 0
	goto O0
Pj:
	*(*int64)(unsafe.Add(a, uint32(s)+1120)) = -523986010112
	Ax = *(*int32)(unsafe.Add(a, uint32(s)+112))
	*(*int32)(unsafe.Add(a, uint32(s)+1104)) = Ax + 3936
	ah2 = *(*int32)(unsafe.Add(a, uint32(Ax)+3940))
	*(*int32)(unsafe.Add(a, uint32(s)+1108)) = ah2
	*(*int32)(unsafe.Add(a, uint32(ah2))) = Aw
	*(*int32)(unsafe.Add(a, uint32(Ax)+3940)) = Aw
	goto Pk
Pl:
	*(*int32)(unsafe.Add(a, uint32(s)+1140)) = 0
	Az = *(*int32)(unsafe.Add(a, uint32(s)+112))
	*(*int32)(unsafe.Add(a, uint32(s)+1128)) = Az + 3816
	ah3 = *(*int32)(unsafe.Add(a, uint32(Az)+3820))
	*(*int32)(unsafe.Add(a, uint32(s)+1132)) = ah3
	*(*int32)(unsafe.Add(a, uint32(ah3))) = Ay
	*(*int32)(unsafe.Add(a, uint32(Az)+3820)) = Ay
	goto Pm
hk:
	dx = ah8
	eq = 1
	goto aP
v:
	dx = dv
	eq = dw
	goto aP
hl:
	dv = ah7
	dw = 2
	goto v
hm:
	dv = ah6
	dw = 4
	goto v
hn:
	dv = ah5
	dw = 6
	goto v
w:
	AA = W
Pn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bdy = int32(*(*uint8)(unsafe.Add(a, uint32(AA))))
	if bdy&16 == 0 {
		goto T
	}
	az = *(*int32)(unsafe.Add(a, uint32(AA)+36))
	bdz = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if bdz == E {
		dv = az
		dw = ah4
		goto v
	}
	bdA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if bdA == E {
		ah8 = az
		goto hk
	}
	bdB = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if bdB == E {
		ah7 = az
		goto hl
	}
	bdC = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if E == bdC {
		goto Po
	}
	bdD = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if bdD == E {
		ah6 = az
		goto hm
	}
	bdE = *(*int32)(unsafe.Add(a, uint32(az)+24))
	if E == bdE {
		goto Pp
	}
	bdF = *(*int32)(unsafe.Add(a, uint32(az)+28))
	if bdF == E {
		ah5 = az
		goto hn
	}
	bdG = *(*int32)(unsafe.Add(a, uint32(az)+32))
	if bdG != E {
		AA = az
		goto Pn
	}
	dv = az
	dw = 7
	goto v
Oo:
	dx = W
	eq = 3
	goto aP
Op:
	dx = W
	eq = 5
	goto aP
Po:
	dv = az
	dw = 3
	goto v
Pp:
	dv = az
	dw = 5
	goto v
Oq:
	bdI = int32(*(*uint16)(unsafe.Add(a, uint32(dx+eq<<1)+36)))
	AB = bdI
	goto Or
Os:
	bdK = *(*int32)(unsafe.Add(a, uint32(du)))
	bdL = *(*int32)(unsafe.Add(a, uint32(bdK)+4))
	bdM = int32(*(*uint16)(unsafe.Add(a, uint32(Aj)+uint32(_consts[19]))))
	bdN = 0
	*(*uint8)(unsafe.Add(a, uint32(bW)+14)) = uint8(bdN)
	*(*uint16)(unsafe.Add(a, uint32(bW)+12)) = uint16(bdM)
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(bW))) = gL
	AC = int32(uint32(AB) >> 8)
	ah9 = 4
	aia = int32(uint32(bdL)>>6) & 31
	if uint32(AC) < uint32(aia) {
		goto Pq
	}
	aib = (AC - aia) << (uint(ah9) % 32)
Pr:
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = aib
	goto Ot
Pq:
	aib = AC<<(uint(ah9)%32) + 33
	goto Pr
OR:
	AE = E + 8
	goto OS
OT:
	bdZ = int32(*(*uint8)(unsafe.Add(a, uint32(AE))))
	AF = bdZ
	goto OU
aV:
	pM = *(*int32)(unsafe.Add(a, uint32(du)))
	AT = *(*int32)(unsafe.Add(a, uint32(s)+112))
	if A&7 == 0 {
		goto Ps
	}
	aiA = A ^ 4 + 8
Pt:
	ber = *(*int32)(unsafe.Add(a, uint32(aiA)))
	bX = AT + 7536 + (ber+int32(uint32(pM)>>3)^int32(uint32(pM)>>13))&1023<<4
	gN = du
	pN = 0
Pu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aiB = *(*int32)(unsafe.Add(a, uint32(gN)))
	aiC = *(*int32)(unsafe.Add(a, uint32(aiB)+4))
	if aiC&16 == 0 {
		by = bL
		goto j
	}
	cv = aiC & 15
	if cv == 0 {
		goto U
	}
	X = *(*int32)(unsafe.Add(a, uint32(aiB)+16))
	bes = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bes&64 != 0 {
		goto Pv
	}
Pw:
	ajb = 0
	beK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if beK == A {
		cw = X
		cx = ajb
		goto x
	}
	if cv == 1 {
		goto V
	}
	beL = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if beL == A {
		aji = X
		goto ht
	}
	if uint32(cv) < 3 {
		goto V
	}
	beM = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if beM == A {
		ajh = X
		goto hu
	}
	if cv == 3 {
		goto V
	}
	beN = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if beN == A {
		ajg = X
		goto hv
	}
	if uint32(cv) < 5 {
		goto V
	}
	beO = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if beO == A {
		ajf = X
		goto hw
	}
	if cv == 5 {
		goto V
	}
	beP = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if beP == A {
		aje = X
		goto hx
	}
	if uint32(cv) < 7 {
		goto V
	}
	beQ = *(*int32)(unsafe.Add(a, uint32(X)+28))
	if beQ == A {
		ajd = X
		goto hy
	}
	if cv == 7 {
		goto V
	}
	beR = *(*int32)(unsafe.Add(a, uint32(X)+32))
	if beR == A {
		ajc = X
		goto Px
	}
V:
	Bb = X
Py:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	beS = int32(*(*uint8)(unsafe.Add(a, uint32(Bb))))
	if beS&16 == 0 {
		goto U
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Bb)+36))
	beT = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if beT == A {
		cw = aA
		cx = ajb
		goto x
	}
	beU = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if beU == A {
		aji = aA
		goto ht
	}
	beV = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if beV == A {
		ajh = aA
		goto hu
	}
	beW = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if beW == A {
		ajg = aA
		goto hv
	}
	beX = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if beX == A {
		ajf = aA
		goto hw
	}
	beY = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	if beY == A {
		aje = aA
		goto hx
	}
	beZ = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	if beZ == A {
		ajd = aA
		goto hy
	}
	be0 = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	if be0 != A {
		Bb = aA
		goto Py
	}
	ajc = aA
Px:
	cw = ajc
	cx = 7
x:
	pP = cw
	Bc = cx
Pz:
	be1 = int32(*(*uint8)(unsafe.Add(a, uint32(pP))))
	if be1&8 != 0 {
		goto PA
	}
	be3 = *(*int32)(unsafe.Add(a, uint32(pP+Bc<<2)+44))
	Bd = be3
PB:
	if Bd&24|base.B2i32(127 < uint32(pN)) == 0 {
		goto PC
	}
PD:
	*(*int64)(unsafe.Add(a, uint32(AG)+8)) = -515396075519
PE:
	by = 1
	goto j
PF:
	pK = cu + 4
	pL = 0
	q2 = bD & -4294967296
	if q2 != -515396075520 {
		goto PG
	}
	bej = *(*int32)(unsafe.Add(a, uint32(s)+112))
	bek = *(*int32)(unsafe.Add(a, uint32(bej)+uint32(_consts[2])))
	if base.I32_wrap_i64(bD) != 0 {
		goto PH
	}
	air = 544
PI:
	bel = *(*int32)(unsafe.Add(a, uint32(bek+air)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = bel
dr:
	j8 = 1
bQ:
	aix = j8
PJ:
	if aix == 0 {
		by = bL
		goto j
	}
	bep = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	A = bep
	goto aV
oD:
	if at7 != -485331304448 {
		goto PF
	}
	A = base.I32_wrap_i64(bD) | 4
	goto aV
oI:
	if uint32(pJ) < 2 {
		by = bL
		goto j
	}
	beb = int32(*(*uint16)(unsafe.Add(a, uint32(er))))
	ain = (beb + 208) & 255
	AO = er + 2
PK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bec = int32(*(*uint16)(unsafe.Add(a, uint32(AO))))
	aio = ain*10 + (bec+208)&255
	aip = AO + 2
	if uint32(aip) < uint32(er+pJ<<1) {
		ain = aio
		AO = aip
		goto PK
	}
	aiq = aio
	goto oK
PL:
	bd8 = *(*int32)(unsafe.Add(a, uint32(s)+1100))
	if bd8 < 2 {
		by = bL
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s)+1100)) = 0
	AK = s + 1104
	bd9 = *(*int32)(unsafe.Add(a, uint32(s)+1104))
	if AK == bd9 {
		goto PM
	}
PN:
	*(*int64)(unsafe.Add(a, uint32(s)+1120)) = -523986010112
	AM = s + 1128
	bea = *(*int32)(unsafe.Add(a, uint32(s)+1128))
	if AM == bea {
		goto PO
	}
PP:
	*(*int32)(unsafe.Add(a, uint32(s)+1140)) = 0
	by = bL
	goto j
oE:
	m.StepsLeft = c - 1
	AI = Fn6706(m, s, AH)
	a = m.M
	c = m.StepsLeft
	if AI == 0 {
		goto PL
	}
	bd4 = *(*int32)(unsafe.Add(a, uint32(AI)))
	j7 = bd4
	gM = AI
	goto oF
oG:
	er = gM + 8
	goto oH
PM:
	*(*int64)(unsafe.Add(a, uint32(s)+1120)) = -523986010112
	AL = *(*int32)(unsafe.Add(a, uint32(s)+112))
	*(*int32)(unsafe.Add(a, uint32(s)+1104)) = AL + 3936
	ail = *(*int32)(unsafe.Add(a, uint32(AL)+3940))
	*(*int32)(unsafe.Add(a, uint32(s)+1108)) = ail
	*(*int32)(unsafe.Add(a, uint32(ail))) = AK
	*(*int32)(unsafe.Add(a, uint32(AL)+3940)) = AK
	goto PN
PO:
	*(*int32)(unsafe.Add(a, uint32(s)+1140)) = 0
	AN = *(*int32)(unsafe.Add(a, uint32(s)+112))
	*(*int32)(unsafe.Add(a, uint32(s)+1128)) = AN + 3816
	aim = *(*int32)(unsafe.Add(a, uint32(AN)+3820))
	*(*int32)(unsafe.Add(a, uint32(s)+1132)) = aim
	*(*int32)(unsafe.Add(a, uint32(aim))) = AM
	*(*int32)(unsafe.Add(a, uint32(AN)+3820)) = AM
	goto PP
PQ:
	if 18446743536838639615 < uint64(bD) {
		j8 = pL
		goto bQ
	}
	lo = base.F64_reinterpret_i64(bD)
	if q2 == -541165879296 {
		goto PR
	}
	ais = 0
	if base.B2i32(18446743528248705023 < uint64(bD))|base.B2i32(9218868437227405311 < uint64(bD&9223372036854775807))|(base.B2i32(base.F64_ge(lo, float64(-9.223372036854776e+18)) == ais)|base.B2i32(base.F64_le(lo, float64(9.223372036854775e+18)) == ais)) != 0 {
		goto ds
	}
	at8 = base.I64_trunc_sat_f64_s(lo)
	if 4294967294 < uint64(at8) {
		goto ds
	}
	if base.F64_eq(lo, base.F64_convert_i64_s(at8)) != 0 {
		j8 = pL
		goto bQ
	}
ds:
	if uint64(bD) < 18446743528248705024 {
		goto PS
	}
	awE = base.F64_convert_i32_s(base.I32_wrap_i64(bD))
PT:
	m.StepsLeft = c - 1
	ait = Fn1794(m, s, awE)
	a = m.M
	c = m.StepsLeft
	if ait == 0 {
		goto PU
	}
	*(*int32)(unsafe.Add(a, uint32(pK))) = ait
	goto dr
PG:
	if q2 == -523986010112 {
		beg = *(*int32)(unsafe.Add(a, uint32(s)+112))
		beh = *(*int32)(unsafe.Add(a, uint32(beg)+uint32(_consts[2])))
		bei = *(*int32)(unsafe.Add(a, uint32(beh)+2112))
		*(*int32)(unsafe.Add(a, uint32(pK))) = bei
		goto dr
	}
	if q2 != -532575944704 {
		goto PQ
	}
	bed = *(*int32)(unsafe.Add(a, uint32(s)+112))
	bee = *(*int32)(unsafe.Add(a, uint32(bed)+uint32(_consts[2])))
	bef = *(*int32)(unsafe.Add(a, uint32(bee)+1300))
	*(*int32)(unsafe.Add(a, uint32(pK))) = bef
	goto dr
PH:
	air = 1876
	goto PI
PR:
	if base.B2i32(bD&2147483648 == 0) == 0 {
		goto ds
	}
	j8 = pL
	goto bQ
PS:
	awE = lo
	goto PT
PU:
	bem = *(*int32)(unsafe.Add(a, uint32(s)+1100))
	if bem < 2 {
		j8 = pL
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(s)+1100)) = 0
	AP = s + 1104
	ben = *(*int32)(unsafe.Add(a, uint32(s)+1104))
	if AP == ben {
		goto PV
	}
PW:
	*(*int64)(unsafe.Add(a, uint32(s)+1120)) = -523986010112
	AR = s + 1128
	beo = *(*int32)(unsafe.Add(a, uint32(s)+1128))
	if AR == beo {
		goto PX
	}
PY:
	aiw = 0
	*(*int32)(unsafe.Add(a, uint32(s)+1140)) = aiw
	aix = aiw
	goto PJ
PV:
	*(*int64)(unsafe.Add(a, uint32(s)+1120)) = -523986010112
	AQ = *(*int32)(unsafe.Add(a, uint32(s)+112))
	*(*int32)(unsafe.Add(a, uint32(s)+1104)) = AQ + 3936
	aiu = *(*int32)(unsafe.Add(a, uint32(AQ)+3940))
	*(*int32)(unsafe.Add(a, uint32(s)+1108)) = aiu
	*(*int32)(unsafe.Add(a, uint32(aiu))) = AP
	*(*int32)(unsafe.Add(a, uint32(AQ)+3940)) = AP
	goto PW
PX:
	*(*int32)(unsafe.Add(a, uint32(s)+1140)) = 0
	AS = *(*int32)(unsafe.Add(a, uint32(s)+112))
	*(*int32)(unsafe.Add(a, uint32(s)+1128)) = AS + 3816
	aiv = *(*int32)(unsafe.Add(a, uint32(AS)+3820))
	*(*int32)(unsafe.Add(a, uint32(s)+1132)) = aiv
	*(*int32)(unsafe.Add(a, uint32(aiv))) = AR
	*(*int32)(unsafe.Add(a, uint32(AS)+3820)) = AR
	goto PY
Ps:
	beq = *(*int32)(unsafe.Add(a, uint32(A)))
	aiy = 192
	if beq&aiy == aiy {
		goto PZ
	}
	aiz = 20
P0:
	aiA = A + aiz
	goto Pt
PZ:
	aiz = 28
	goto P0
P1:
	bfi = int32(*(*uint16)(unsafe.Add(a, uint32(AT)+uint32(_consts[19]))))
	bfj = 254
	*(*uint8)(unsafe.Add(a, uint32(bX)+14)) = uint8(bfj)
	*(*uint16)(unsafe.Add(a, uint32(bX)+12)) = uint16(bfi)
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(bX))) = pM
	*(*int64)(unsafe.Add(a, uint32(AG)+8)) = -515396075520
	goto PE
U:
	be7 = *(*int32)(unsafe.Add(a, uint32(gN)))
	pQ = *(*int32)(unsafe.Add(a, uint32(be7)))
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	if pR == 25377512 {
		Bi = pQ
		goto hz
	}
	Bf = *(*int32)(unsafe.Add(a, uint32(pR)+8))
	if Bf == 0 {
		pS = pQ
		pT = pR
		goto hA
	}
	be8 = *(*int32)(unsafe.Add(a, uint32(Bf)+16))
	if be8 == 0 {
		pS = pQ
		pT = pR
		goto hA
	}
	ajm = *(*int32)(unsafe.Add(a, uint32(Bf)+20))
	if ajm == 0 {
		by = bL
		goto j
	}
	be9 = *(*int32)(unsafe.Add(a, uint32(s)+112))
	bfa = *(*int32)(unsafe.Add(a, uint32(be9)+uint32(_consts[2])))
	m.StepsLeft = c - 1
	bfb = m.T0[ajm].(func(*base.Module, int32, int32, int32) int32)(m, bfa, A, gN)
	a = m.M
	c = m.StepsLeft
	if bfb != 0 {
		by = bL
		goto j
	}
	bfc = *(*int32)(unsafe.Add(a, uint32(gN)))
	ajn = *(*int32)(unsafe.Add(a, uint32(bfc)))
	bfd = *(*int32)(unsafe.Add(a, uint32(ajn)))
	pS = ajn
	pT = bfd
hA:
	if base.B2i32(uint32(pT) < 25493792)|base.B2i32(25494656 <= uint32(pT)) != 0 {
		Bi = pS
		goto hz
	}
	ajo = 0
	if A&7 != 0 {
		kc = ajo
		goto bR
	}
	bfe = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if bfe == 0 {
		kc = ajo
		goto bR
	}
	bff = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ajp = *(*int32)(unsafe.Add(a, uint32(A)))
	if ajp&64 != 0 {
		goto P2
	}
	Bg = bff
P3:
	if ajp&1024 != 0 {
		goto P4
	}
	bfh = int32(*(*uint16)(unsafe.Add(a, uint32(Bg))))
	Bh = bfh
P5:
	if uint32((Bh-48)&65535) < 10 {
		kc = 1
		goto bR
	}
	ajq = Bh - 45
	if 33 < uint32(ajq&65535) {
		kc = 0
		goto bR
	}
	kc = base.I32_wrap_i64(int64(base.Ui64(int64(8858370049)) >> (uint(base.I64_extend_i32_u(ajq)) % 64)))
bR:
	if kc&1 != 0 {
		by = bL
		goto j
	}
	Bi = pS
hz:
	ajr = *(*int32)(unsafe.Add(a, uint32(Bi)+8))
	if ajr != 0 {
		gN = ajr
		pN = pN + 1
		goto Pu
	}
	goto P1
Pv:
	aiD = *(*int32)(unsafe.Add(a, uint32(X)+40))
	if aiD == 0 {
		goto P6
	}
	bx = aiD
P7:
	beu = *(*int32)(unsafe.Add(a, uint32(bx)))
	if A != beu {
		goto P8
	}
	aiF = bx
P9:
	aiG = *(*int32)(unsafe.Add(a, uint32(aiF)+4))
	if aiG != 0 {
		A5 = aiG
		goto hB
	}
	goto U
hC:
	beH = *(*int32)(unsafe.Add(a, uint32(s)+1100))
	if 2 <= beH {
		goto Qa
	}
Qb:
	goto Pw
P6:
	m.StepsLeft = c - 1
	bet = Fn5470(m, X, s)
	a = m.M
	c = m.StepsLeft
	if bet == 0 {
		goto hC
	}
	aiE = *(*int32)(unsafe.Add(a, uint32(X)+40))
	if aiE == 0 {
		goto hC
	}
	bx = aiE
	goto P7
hB:
	A6 = A5 & -8
	if A6 == 0 {
		goto U
	}
	ai8 = A5 & 7
	if base.B2i32(X == A6)&base.B2i32(uint32(cv) <= uint32(ai8)) != 0 {
		goto U
	}
	pP = A6
	Bc = ai8
	goto Pz
Qc:
	AU = cu + 8
	bew = *(*int32)(unsafe.Add(a, uint32(bx)+28))
	if bew == 0 {
		goto Qd
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(bx)+24))
	aiH = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+16)))
	aiI = 32 - aiH
	if j9 != 0 {
		goto Qe
	}
	aiJ = 0
Qf:
	AV = j9 + aiJ<<2
	aiK = A & 7
	if aiK != 0 {
		goto Qg
	}
	bey = *(*int32)(unsafe.Add(a, uint32(A)))
	aiL = 192
	if bey&aiL == aiL {
		goto Qh
	}
	aiM = 20
Qi:
	bez = *(*int32)(unsafe.Add(a, uint32(A+aiM)))
	AW = bez
hD:
	aiN = AW * -1640531527
	if uint32(aiN) <= 1 {
		goto Qj
	}
	pO = aiN & -2
Qk:
	aiO = int32(uint32(pO) >> (uint(aiH) % 32))
	aiP = aiO << 2
	AX = AV + aiP
	AY = aiP + j9
	aiQ = *(*int32)(unsafe.Add(a, uint32(AY)))
	if aiQ == 0 {
		ka = AX
		kb = AY
		goto bS
	}
	if pO == aiQ&-2 {
		goto Ql
	}
Qm:
	aiS = -1
	aiT = int32(int64(aiS<<(uint(aiI)%32)) ^ int64(aiS))
	aiU = aiT & (aiO + 1)
	aiV = aiU << 2
	aiW = AV + aiV
	AZ = aiV + j9
	aiX = *(*int32)(unsafe.Add(a, uint32(AZ)))
	if aiX == 0 {
		ka = aiW
		kb = AZ
		goto bS
	}
	A0 = 2
	A1 = aiW
	aiY = aiX
	aiZ = AZ
	ai0 = aiU
Qn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if pO == aiY&-2 {
		goto Qo
	}
Qp:
	ai2 = (A0 + ai0) & aiT
	ai3 = ai2 << 2
	ai4 = AV + ai3
	A2 = ai3 + j9
	ai5 = *(*int32)(unsafe.Add(a, uint32(A2)))
	if ai5 != 0 {
		A0 = A0 + 1
		A1 = ai4
		aiY = ai5
		aiZ = A2
		ai0 = ai2
		goto Qn
	}
	ka = ai4
	kb = A2
bS:
	*(*int32)(unsafe.Add(a, uint32(AU)+4)) = kb
	*(*int32)(unsafe.Add(a, uint32(AU))) = ka
Qq:
	btH = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = btH
	at9 = *(*int64)(unsafe.Add(a, uint32(cu)+8))
	*(*int32)(unsafe.Add(a, uint32(bx))) = A
	A3 = 0
	ai6 = base.I32_wrap_i64(at9)
	if ai6 == A3 {
		A4 = A3
		goto hE
	}
	beC = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at9)>>32)))))
	if uint32(beC) < 2 {
		A4 = A3
		goto hE
	}
	beD = *(*int32)(unsafe.Add(a, uint32(ai6)))
	A4 = beD
hE:
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = A4
	ai7 = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	if ai7 == 0 {
		goto U
	}
	beE = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	beF = *(*int32)(unsafe.Add(a, uint32(beE)))
	if uint32(beF) < 2 {
		goto U
	}
	beG = *(*int32)(unsafe.Add(a, uint32(ai7)))
	A5 = beG
	goto hB
P8:
	bev = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if bev != A {
		goto Qc
	}
	aiF = bx + 8
	goto P9
Qd:
	*(*int64)(unsafe.Add(a, uint32(AU))) = 0
	goto Qq
Qe:
	aiJ = int32(1) << (uint(aiI) % 32)
	goto Qf
Qg:
	if aiK != 4 {
		AW = A * -1640531527
		goto hD
	}
	bex = *(*int32)(unsafe.Add(a, uint32(A^4)+8))
	AW = bex
	goto hD
Qh:
	aiM = 28
	goto Qi
Qj:
	pO = -2
	goto Qk
Ql:
	aiR = *(*int32)(unsafe.Add(a, uint32(AX)))
	beA = *(*int32)(unsafe.Add(a, uint32(aiR&-8+aiR&7<<2)+4))
	if beA == A {
		ka = AX
		kb = AY
		goto bS
	}
	goto Qm
Qo:
	ai1 = *(*int32)(unsafe.Add(a, uint32(A1)))
	beB = *(*int32)(unsafe.Add(a, uint32(ai1&-8+ai1&7<<2)+4))
	if beB == A {
		ka = A1
		kb = aiZ
		goto bS
	}
	goto Qp
Qa:
	*(*int32)(unsafe.Add(a, uint32(s)+1100)) = 0
	A7 = s + 1104
	beI = *(*int32)(unsafe.Add(a, uint32(s)+1104))
	if A7 == beI {
		goto Qr
	}
Qs:
	*(*int64)(unsafe.Add(a, uint32(s)+1120)) = -523986010112
	A9 = s + 1128
	beJ = *(*int32)(unsafe.Add(a, uint32(s)+1128))
	if A9 == beJ {
		goto Qt
	}
Qu:
	*(*int32)(unsafe.Add(a, uint32(s)+1140)) = 0
	goto Qb
Qr:
	*(*int64)(unsafe.Add(a, uint32(s)+1120)) = -523986010112
	A8 = *(*int32)(unsafe.Add(a, uint32(s)+112))
	*(*int32)(unsafe.Add(a, uint32(s)+1104)) = A8 + 3936
	ai9 = *(*int32)(unsafe.Add(a, uint32(A8)+3940))
	*(*int32)(unsafe.Add(a, uint32(s)+1108)) = ai9
	*(*int32)(unsafe.Add(a, uint32(ai9))) = A7
	*(*int32)(unsafe.Add(a, uint32(A8)+3940)) = A7
	goto Qs
Qt:
	*(*int32)(unsafe.Add(a, uint32(s)+1140)) = 0
	Ba = *(*int32)(unsafe.Add(a, uint32(s)+112))
	*(*int32)(unsafe.Add(a, uint32(s)+1128)) = Ba + 3816
	aja = *(*int32)(unsafe.Add(a, uint32(Ba)+3820))
	*(*int32)(unsafe.Add(a, uint32(s)+1132)) = aja
	*(*int32)(unsafe.Add(a, uint32(aja))) = A9
	*(*int32)(unsafe.Add(a, uint32(Ba)+3820)) = A9
	goto Qu
ht:
	cw = aji
	cx = 1
	goto x
hu:
	cw = ajh
	cx = 2
	goto x
hv:
	cw = ajg
	cx = 3
	goto x
hw:
	cw = ajf
	cx = 4
	goto x
hx:
	cw = aje
	cx = 5
	goto x
hy:
	cw = ajd
	cx = 6
	goto x
PA:
	be2 = int32(*(*uint16)(unsafe.Add(a, uint32(pP+Bc<<1)+36)))
	Bd = be2
	goto PB
PC:
	be4 = *(*int32)(unsafe.Add(a, uint32(gN)))
	be5 = *(*int32)(unsafe.Add(a, uint32(be4)+4))
	be6 = int32(*(*uint16)(unsafe.Add(a, uint32(AT)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(bX)+14)) = uint8(pN)
	*(*uint16)(unsafe.Add(a, uint32(bX)+12)) = uint16(be6)
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(bX))) = pM
	Be = int32(uint32(Bd) >> 8)
	ajj = 4
	ajk = int32(uint32(be5)>>6) & 31
	if uint32(Be) < uint32(ajk) {
		goto Qv
	}
	ajl = (Be - ajk) << (uint(ajj) % 32)
Qw:
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = ajl
	goto PD
Qv:
	ajl = Be<<(uint(ajj)%32) + 33
	goto Qw
P2:
	Bg = A + 8
	goto P3
P4:
	bfg = int32(*(*uint8)(unsafe.Add(a, uint32(Bg))))
	Bh = bfg
	goto P5
oz:
	ajy = bfr
	goto oA
oB:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	ajz = 0
	*(*int32)(unsafe.Add(a, uint32(pV)+124)) = ajz
	*(*int32)(unsafe.Add(a, uint32(pU)+88)) = ajz
	bfu = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(Bj))) = bfu
	bfv = *(*int32)(unsafe.Add(a, uint32(dy)+112))
	*(*int32)(unsafe.Add(a, uint32(bfv)+60)) = ajx
	n = d
	o = -506806140916
	goto c
ot:
	ajL = d + 68
	bfH = m.G0
	bz = bfH - 48
	m.G0 = bz
	q3 = *(*int64)(unsafe.Add(a, uint32(Bo)))
	if q3&-4294967296 != -541165879296 {
		goto ap
	}
	gO = base.I32_wrap_i64(q3)
	if gO < 0 {
		goto ap
	}
	es = *(*int32)(unsafe.Add(a, uint32(kf)))
	bfI = *(*int32)(unsafe.Add(a, uint32(es)+12))
	pW = bfI - 16
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	if pX&2 != 0 {
		goto ap
	}
	btP = int64(*(*uint32)(unsafe.Add(a, uint32(pW)+12)))
	if uint64(btP) <= uint64(q3&2147483647) {
		goto bT
	}
	ajM = *(*int32)(unsafe.Add(a, uint32(es)))
	bfJ = int32(*(*uint8)(unsafe.Add(a, uint32(ajM)+8)))
	if bfJ&4 != 0 {
		goto ap
	}
	if pX&256 == 0 {
		goto hF
	}
	bfK = *(*int32)(unsafe.Add(a, uint32(ajM)))
	bfL = *(*int32)(unsafe.Add(a, uint32(bfK)+4))
	ajN = *(*int32)(unsafe.Add(a, uint32(bfL)))
	Bp = *(*int32)(unsafe.Add(a, uint32(ajN)+96))
	ajO = ajN + 92
	if Bp == ajO {
		goto hF
	}
	bfM = *(*int32)(unsafe.Add(a, uint32(Bp)+4))
	if pX&32|base.B2i32(bfM != ajO) != 0 {
		goto ap
	}
	bfN = *(*int32)(unsafe.Add(a, uint32(Bp)+8))
	if bfN != es {
		goto hG
	}
ap:
	bfT = *(*int32)(unsafe.Add(a, uint32(aS)+56))
	*(*int32)(unsafe.Add(a, uint32(aS)+56)) = bz + 8 | 4
	*(*int64)(unsafe.Add(a, uint32(bz)+40)) = q3
	*(*int64)(unsafe.Add(a, uint32(bz)+28)) = 0
	bfU = 117
	*(*uint16)(unsafe.Add(a, uint32(bz)+24)) = uint16(bfU)
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = aS + 56
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = bfT
	m.StepsLeft = c - 1
	bfV = Fn1148(m, aS, kf, bz+24, ajL)
	a = m.M
	c = m.StepsLeft
	bfW = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bfX = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	*(*int32)(unsafe.Add(a, uint32(bfW))) = bfX
	ajP = bfV
Qx:
	m.G0 = bz + 48
	if ajP == 0 {
		goto oy
	}
	bfY = *(*int32)(unsafe.Add(a, uint32(d)+68))
	ajQ = base.B2i32(bfY != 0)
	goto ou
bT:
	bfS = *(*int32)(unsafe.Add(a, uint32(es)+12))
	*(*int32)(unsafe.Add(a, uint32(bfS-4))) = gO
	*(*int32)(unsafe.Add(a, uint32(ajL))) = 0
	ajP = 1
	goto Qx
hG:
	bfO = *(*int32)(unsafe.Add(a, uint32(pW)+8))
	bfP = *(*int32)(unsafe.Add(a, uint32(pW)+4))
	if uint32(gO) < uint32(bfP) {
		goto Qy
	}
Qz:
	if uint32(bfO) <= uint32(gO) {
		goto bT
	}
	bfQ = *(*int32)(unsafe.Add(a, uint32(es)))
	bfR = int32(*(*uint8)(unsafe.Add(a, uint32(bfQ)+8)))
	if bfR&2 != 0 {
		goto bT
	}
	m.StepsLeft = c - 1
	Fn6983(m, es, aS, gO)
	a = m.M
	c = m.StepsLeft
	goto bT
hF:
	if pX&32 != 0 {
		goto ap
	}
	goto hG
Qy:
	m.StepsLeft = c - 1
	Fn1147(m, es, aS, gO)
	a = m.M
	c = m.StepsLeft
	goto Qz
ov:
	ajT = bfB
	goto ow
ox:
	*(*int32)(unsafe.Add(a, uint32(ajR))) = ajS
	goto dK
oq:
	ajZ = bgb
	goto or
os:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	*(*int32)(unsafe.Add(a, uint32(pY)+88)) = 0
	bge = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(Bq))) = bge
	bgf = *(*int32)(unsafe.Add(a, uint32(dz)+112))
	*(*int32)(unsafe.Add(a, uint32(bgf)+60)) = ajY
	n = d
	o = -506806140916
	goto c
QA:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	aj7 = int32(*(*uint8)(unsafe.Add(a, uint32(Bv)+8)))
	if aj7 == 45 {
		goto QB
	}
	kh = aj7
QC:
	if base.B2i32(28 <= uint32(kh))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(kh)%32))&1 == 0) != 0 {
		goto QA
	}
	aj8 = 0
	bgz = *(*int32)(unsafe.Add(a, uint32(aT)+88))
	bgA = *(*int32)(unsafe.Add(a, uint32(kh<<2)+uint32(_consts[24])))
	m.StepsLeft = c - 1
	aj9 = Fn5881(m, aT, 25377512, bgz, Bw, bgA, aj8)
	a = m.M
	c = m.StepsLeft
	aka = aT + 20
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = aka
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = aj9
	akb = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = cy + 4
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = akb
	if aj9 != 0 {
		goto QD
	}
	akd = aj8
	ake = akb
	akf = aka
QE:
	*(*int32)(unsafe.Add(a, uint32(akf))) = ake
	p0 = akd
	goto om
QB:
	kh = 2
	goto QC
QD:
	bgB = *(*int32)(unsafe.Add(a, uint32(Bv)))
	akc = 0
	m.StepsLeft = c - 1
	bgC = Fn1633(m, aT, kh, base.B2i32(bgB != akc), cy+12, akc)
	a = m.M
	c = m.StepsLeft
	bgD = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	bgE = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	akd = bgC
	ake = bgE
	akf = bgD
	goto QE
on:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	FW = p
	FX = -506806140916
	goto oo
op:
	n = d
	o = FX
	goto c
oj:
	bZ = base.F64_reinterpret_i64(FY)
	goto ok
ol:
	m.StepsLeft = c - 1
	bgQ = Fn1793(m, gP, base.I32_trunc_sat_f64_s(bZ))
	a = m.M
	c = m.StepsLeft
	kj = bgQ
	goto b5
oi:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	bM = kk
	bN = BB
	bO = akx
	bP = akw
	goto h
og:
	akC = 544
	goto oh
n9:
	m.StepsLeft = c - 1
	BG = Fn5955(m, BD, kl)
	a = m.M
	c = m.StepsLeft
	if BG == 0 {
		goto na
	}
	bhh = *(*int32)(unsafe.Add(a, uint32(BG)))
	p2 = BG
	BH = bhh
	goto oa
ob:
	BI = p2 + 8
	goto oc
od:
	akK = -1
	if p3 == 0 {
		gR = akK
		goto aw
	}
	p4 = 0
QF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bhj = int32(*(*uint8)(unsafe.Add(a, uint32(p4+BI))))
	if bhj == 36 {
		goto QG
	}
	akL = p4 + 1
	if p3 != akL {
		p4 = akL
		goto QF
	}
	gR = akK
	goto aw
QG:
	gR = p4
	goto aw
of:
	gR = p5 >> 1
	goto aw
n5:
	bhz = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	bhA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	bhB = *(*int32)(unsafe.Add(a, uint32(l2+bhz+bhA<<2)))
	akZ = bhB
	goto n6
n7:
	anF = gS
	anG = 0
	goto dM
hH:
	aly = 0
	*(*int32)(unsafe.Add(a, uint32(kr))) = aly
	*(*int32)(unsafe.Add(a, uint32(kq))) = aly
	bh1 = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(BQ))) = bh1
	bh2 = *(*int32)(unsafe.Add(a, uint32(R)+112))
	*(*int32)(unsafe.Add(a, uint32(bh2)+60)) = alg
	n = d
	o = -506806140916
	goto c
n3:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	goto hH
nW:
	alj = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(alj)+8)) = -523986010112
	ks = alj + 8
	alk = 0
	bhK = m.G0
	aO = bhK - 112
	m.G0 = aO
	bhL = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1144)))
	if bhL == 1 {
		goto QH
	}
	*(*int64)(unsafe.Add(a, uint32(aO)+24)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(aO)+12)) = 0
	alo = aO + 32
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = alo
	m.StepsLeft = c - 1
	bhN = Fn2319(m, R, kq, kr, alc, aO+12)
	a = m.M
	c = m.StepsLeft
	switch bhN + 1 {
	case 0:
		p8 = alk
		goto hI
	case 1:
		goto QI
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = R + 36
	bhO = *(*int32)(unsafe.Add(a, uint32(R)+36))
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = bhO
	bhP = *(*int32)(unsafe.Add(a, uint32(kq)))
	bt4 = *(*int64)(unsafe.Add(a, uint32(bhP+40)))
	*(*uint32)(unsafe.Add(a, uint32(aO)+8)) = uint32(bt4)
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = aO
	m.StepsLeft = c - 1
	bhQ = Fn2278(m, R, aO+8, kr, aO+12, ks)
	a = m.M
	c = m.StepsLeft
	bhR = *(*int32)(unsafe.Add(a, uint32(aO)))
	bhS = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	*(*int32)(unsafe.Add(a, uint32(bhR))) = bhS
	p8 = bhQ
hI:
	alp = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if alo == alp {
		BT = p8
		goto hJ
	}
	m.StepsLeft = c - 1
	Fn1062(m, alp)
	a = m.M
	c = m.StepsLeft
	BT = p8
hJ:
	m.G0 = aO + 112
	if BT != 0 {
		goto QJ
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	*(*int64)(unsafe.Add(a, uint32(ks))) = -523986010112
	goto hH
QH:
	all = 0
	*(*uint8)(unsafe.Add(a, uint32(R)+1144)) = uint8(all)
	BS = *(*int32)(unsafe.Add(a, uint32(R)+84))
	bhM = int32(*(*uint8)(unsafe.Add(a, uint32(BS)+1304)))
	alm = 1
	*(*uint8)(unsafe.Add(a, uint32(BS)+1304)) = uint8(alm)
	m.StepsLeft = c - 1
	Fn11038(m, R, 135, all, alm)
	a = m.M
	c = m.StepsLeft
	aln = *(*int32)(unsafe.Add(a, uint32(R)+1100))
	if base.B2i32(aln < 2)|base.B2i32(aln == 3) == 0 {
		goto QK
	}
QL:
	*(*uint8)(unsafe.Add(a, uint32(BS)+1304)) = uint8(bhM)
	BT = alk
	goto hJ
QK:
	*(*int32)(unsafe.Add(a, uint32(R)+1100)) = 4
	goto QL
QI:
	*(*int64)(unsafe.Add(a, uint32(ks))) = -532575944704
	p8 = 1
	goto hI
QJ:
	bt5 = *(*int64)(unsafe.Add(a, uint32(ks)))
	*(*int64)(unsafe.Add(a, uint32(ks))) = -523986010112
	FZ = bt5
	goto n4
nX:
	BU = 0
	*(*uint8)(unsafe.Add(a, uint32(R)+1144)) = uint8(BU)
	BV = *(*int32)(unsafe.Add(a, uint32(R)+84))
	bhV = int32(*(*uint8)(unsafe.Add(a, uint32(BV)+1304)))
	alq = 1
	*(*uint8)(unsafe.Add(a, uint32(BV)+1304)) = uint8(alq)
	m.StepsLeft = c - 1
	Fn11038(m, R, 135, BU, alq)
	a = m.M
	c = m.StepsLeft
	alr = *(*int32)(unsafe.Add(a, uint32(R)+1100))
	if base.B2i32(alr < 2)|base.B2i32(alr == 3) == 0 {
		goto QM
	}
QN:
	*(*uint8)(unsafe.Add(a, uint32(BV)+1304)) = uint8(bhV)
	alw = BU
	goto n2
QM:
	*(*int32)(unsafe.Add(a, uint32(R)+1100)) = 4
	goto QN
nY:
	if BW != 0 {
		goto QO
	}
	alu = -1
QP:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = alu
	goto nZ
QO:
	alt = *(*int32)(unsafe.Add(a, uint32(cz)+16))
	bhW = *(*int32)(unsafe.Add(a, uint32(alt)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+176)) = bhW
	bhX = *(*int32)(unsafe.Add(a, uint32(alt)))
	alu = bhX
	goto QP
n0:
	m.StepsLeft = c - 1
	Fn1062(m, alv)
	a = m.M
	c = m.StepsLeft
	goto n1
nT:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	F0 = p
	F1 = -506806140916
	goto nU
nV:
	n = d
	o = F1
	goto c
nN:
	B1 = 0
	*(*uint8)(unsafe.Add(a, uint32(aB)+1144)) = uint8(B1)
	B2 = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	bio = int32(*(*uint8)(unsafe.Add(a, uint32(B2)+1304)))
	alT = 1
	*(*uint8)(unsafe.Add(a, uint32(B2)+1304)) = uint8(alT)
	m.StepsLeft = c - 1
	Fn11038(m, aB, 135, B1, alT)
	a = m.M
	c = m.StepsLeft
	alU = *(*int32)(unsafe.Add(a, uint32(aB)+1100))
	if base.B2i32(alU < 2)|base.B2i32(alU == 3) == 0 {
		goto QQ
	}
QR:
	*(*uint8)(unsafe.Add(a, uint32(B2)+1304)) = uint8(bio)
	gT = B1
	goto aU
QQ:
	*(*int32)(unsafe.Add(a, uint32(aB)+1100)) = 4
	goto QR
dZ:
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(aC)+12)) = 0
	alZ = aC + 32
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = alZ
	B4 = 0
	m.StepsLeft = c - 1
	biD = Fn2319(m, aB, J, qb, alY, aC+12)
	a = m.M
	c = m.StepsLeft
	switch biD + 1 {
	case 0:
		B5 = alS
		B6 = B4
		goto hK
	case 1:
		goto QS
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 36
	biE = *(*int32)(unsafe.Add(a, uint32(aB)+36))
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = biE
	biF = *(*int32)(unsafe.Add(a, uint32(J)))
	bud = *(*int64)(unsafe.Add(a, uint32(biF+40)))
	*(*uint32)(unsafe.Add(a, uint32(aC)+8)) = uint32(bud)
	*(*int32)(unsafe.Add(a, uint32(aB)+36)) = aC
	m.StepsLeft = c - 1
	al0 = Fn2278(m, aB, aC+8, qb, aC+12, kt)
	a = m.M
	c = m.StepsLeft
	if al0 != 0 {
		goto QT
	}
	al1 = B4
QU:
	biI = *(*int32)(unsafe.Add(a, uint32(aC)))
	biJ = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(biI))) = biJ
	B5 = al0
	B6 = al1
hK:
	al2 = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if alZ != al2 {
		goto QV
	}
QW:
	al3 = 0
	if B5 == al3 {
		gT = al3
		goto aU
	}
	al4 = 1
	al5 = *(*int32)(unsafe.Add(a, uint32(J)))
	biK = int32(*(*uint8)(unsafe.Add(a, uint32(al5+32))))
	if biK&10 == 0 {
		gT = al4
		goto aU
	}
	al6 = al5 + 16
	auk = *(*int64)(unsafe.Add(a, uint32(al6)))
	if uint64(auk) < 18446743571198377984 {
		goto aQ
	}
	kv = base.I32_wrap_i64(auk)
	qd = kv & -1048576
	biL = *(*int32)(unsafe.Add(a, uint32(qd)))
	if biL != 0 {
		goto aQ
	}
	B7 = *(*int32)(unsafe.Add(a, uint32(qd)+32))
	biM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B7)+8))))
	if biM == 0 {
		goto aQ
	}
	biN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qd+int32(uint32(kv)>>6)&16380-192)))))
	if int32(uint32(biN)>>(uint(int32(uint32(kv)>>3))%32))&1 != 0 {
		goto aQ
	}
	biO = int32(*(*uint8)(unsafe.Add(a, uint32(B7)+16)))
	if biO == 1 {
		goto QX
	}
QY:
	biT = *(*int32)(unsafe.Add(a, uint32(B7)+4))
	biU = int32(*(*uint8)(unsafe.Add(a, uint32(kv&-4096)+4)))
	biV = *(*int32)(unsafe.Add(a, uint32(biU<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, biT, kv, biV)
	a = m.M
	c = m.StepsLeft
aQ:
	*(*int64)(unsafe.Add(a, uint32(al6))) = base.I64_extend_i32_u(B6) | -541165879296
	gT = al4
	goto aU
nO:
	biw = *(*int32)(unsafe.Add(a, uint32(qc)+4))
	bix = *(*int32)(unsafe.Add(a, uint32(biw)+68))
	biy = m.G1
	biz = *(*int32)(unsafe.Add(a, uint32(biy+172)))
	if bix != biz {
		goto av
	}
	goto nP
QS:
	*(*int64)(unsafe.Add(a, uint32(kt))) = -532575944704
	B5 = 1
	B6 = B4
	goto hK
QT:
	biG = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	biH = *(*int32)(unsafe.Add(a, uint32(biG)+4))
	al1 = biH
	goto QU
QV:
	m.StepsLeft = c - 1
	Fn1062(m, al2)
	a = m.M
	c = m.StepsLeft
	goto QW
QX:
	biP = *(*int32)(unsafe.Add(a, uint32(qd)+4))
	biQ = *(*int32)(unsafe.Add(a, uint32(biP)+68))
	biR = m.G1
	biS = *(*int32)(unsafe.Add(a, uint32(biR+172)))
	if biQ != biS {
		goto aQ
	}
	goto QY
nQ:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	F2 = p
	F3 = -506806140916
	goto nR
nS:
	n = d
	o = F3
	goto c
nG:
	Cb = 0
	*(*uint8)(unsafe.Add(a, uint32(bh)+1144)) = uint8(Cb)
	Cc = *(*int32)(unsafe.Add(a, uint32(bh)+84))
	bja = int32(*(*uint8)(unsafe.Add(a, uint32(Cc)+1304)))
	amg = 1
	*(*uint8)(unsafe.Add(a, uint32(Cc)+1304)) = uint8(amg)
	m.StepsLeft = c - 1
	Fn11038(m, bh, 135, Cb, amg)
	a = m.M
	c = m.StepsLeft
	amh = *(*int32)(unsafe.Add(a, uint32(bh)+1100))
	if base.B2i32(amh < 2)|base.B2i32(amh == 3) == 0 {
		goto QZ
	}
Q0:
	*(*uint8)(unsafe.Add(a, uint32(Cc)+1304)) = uint8(bja)
	qi = Cb
	goto dY
QZ:
	*(*int32)(unsafe.Add(a, uint32(bh)+1100)) = 4
	goto Q0
dX:
	*(*int64)(unsafe.Add(a, uint32(cA)+24)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(cA)+12)) = 0
	amm = cA + 32
	*(*int32)(unsafe.Add(a, uint32(cA)+20)) = amm
	m.StepsLeft = c - 1
	qg = Fn2319(m, bh, J, Ca, aml, cA+12)
	a = m.M
	c = m.StepsLeft
	if qg == -1 {
		goto hL
	}
	bjq = base.B2i32(qg == 1)
	*(*uint8)(unsafe.Add(a, uint32(amf))) = uint8(bjq)
	amn = *(*int32)(unsafe.Add(a, uint32(J)))
	bjr = int32(*(*uint8)(unsafe.Add(a, uint32(amn+32))))
	if bjr&10 == 0 {
		goto hL
	}
	if qg == 1 {
		goto Q1
	}
	aum = -541165879296
Q2:
	amo = amn + 16
	aun = *(*int64)(unsafe.Add(a, uint32(amo)))
	if uint64(aun) < 18446743571198377984 {
		goto aR
	}
	kx = base.I32_wrap_i64(aun)
	qh = kx & -1048576
	bjt = *(*int32)(unsafe.Add(a, uint32(qh)))
	if bjt != 0 {
		goto aR
	}
	Ce = *(*int32)(unsafe.Add(a, uint32(qh)+32))
	bju = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Ce)+8))))
	if bju == 0 {
		goto aR
	}
	bjv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qh+int32(uint32(kx)>>6)&16380-192)))))
	if int32(uint32(bjv)>>(uint(int32(uint32(kx)>>3))%32))&1 != 0 {
		goto aR
	}
	bjw = int32(*(*uint8)(unsafe.Add(a, uint32(Ce)+16)))
	if bjw == 1 {
		goto Q3
	}
Q4:
	bjB = *(*int32)(unsafe.Add(a, uint32(Ce)+4))
	bjC = int32(*(*uint8)(unsafe.Add(a, uint32(kx&-4096)+4)))
	bjD = *(*int32)(unsafe.Add(a, uint32(bjC<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, bjB, kx, bjD)
	a = m.M
	c = m.StepsLeft
aR:
	*(*int64)(unsafe.Add(a, uint32(amo))) = aum
hL:
	amp = *(*int32)(unsafe.Add(a, uint32(cA)+20))
	if amm != amp {
		goto Q5
	}
Q6:
	qi = base.B2i32(qg != -1)
	goto dY
nH:
	aml = 0
	goto dX
nI:
	bjj = *(*int32)(unsafe.Add(a, uint32(qf)+4))
	bjk = *(*int32)(unsafe.Add(a, uint32(bjj)+68))
	bjl = m.G1
	bjm = *(*int32)(unsafe.Add(a, uint32(bjl+172)))
	if bjk != bjm {
		goto au
	}
	goto nJ
Q1:
	bjs = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	buh = int64(*(*uint32)(unsafe.Add(a, uint32(bjs)+4)))
	aum = buh | -541165879296
	goto Q2
Q3:
	bjx = *(*int32)(unsafe.Add(a, uint32(qh)+4))
	bjy = *(*int32)(unsafe.Add(a, uint32(bjx)+68))
	bjz = m.G1
	bjA = *(*int32)(unsafe.Add(a, uint32(bjz+172)))
	if bjy != bjA {
		goto aR
	}
	goto Q4
Q5:
	m.StepsLeft = c - 1
	Fn1062(m, amp)
	a = m.M
	c = m.StepsLeft
	goto Q6
nK:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	F4 = p
	F5 = -506806140916
	goto nL
nM:
	n = d
	o = F5
	goto c
nD:
	qj = 0
	Ch = amz
	Ci = amy
	goto dW
nB:
	*(*int32)(unsafe.Add(a, uint32(ah)+28)) = amw
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = aD + 12
	bjT = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = ah + 20
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = bjT
	amB = ah + 28
	goto nE
nC:
	bjX = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = ah + 20
	qj = 0
	Ch = bjX
	Ci = aD + 12
	goto dW
nF:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	bj4 = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(Cf))) = bj4
	bj5 = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	*(*int32)(unsafe.Add(a, uint32(bj5)+60)) = amu
	n = d
	o = -506806140916
	goto c
z:
	*(*int64)(unsafe.Add(a, uint32(cB))) = -523986010112
	CK = ev
	goto nx
nj:
	amL = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	if amL == 0 {
		goto Q7
	}
	bi = amL
Q8:
	bkm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if I != bkm {
		goto Q9
	}
	amN = bi
Ra:
	amO = *(*int32)(unsafe.Add(a, uint32(amN)+4))
	if amO != 0 {
		Cu = amO
		goto hM
	}
	goto z
hN:
	bky = *(*int32)(unsafe.Add(a, uint32(D)+1100))
	if 2 <= bky {
		goto Rb
	}
Rc:
	goto nk
Q7:
	m.StepsLeft = c - 1
	bkl = Fn5470(m, Y, D)
	a = m.M
	c = m.StepsLeft
	if bkl == 0 {
		goto hN
	}
	amM = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	if amM == 0 {
		goto hN
	}
	bi = amM
	goto Q8
Rd:
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = 0
	goto z
hM:
	Cv = Cu & -8
	if Cv == 0 {
		goto z
	}
	ang = Cu & 7
	if base.B2i32(Y == Cv)&base.B2i32(uint32(cC) <= uint32(ang)) != 0 {
		goto z
	}
	dC = Cv
	ew = ang
	goto at
Re:
	bko = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	if bko == 0 {
		goto Rf
	}
	kz = *(*int32)(unsafe.Add(a, uint32(bi)+24))
	amP = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+16)))
	amQ = 32 - amP
	if kz != 0 {
		goto Rg
	}
	amR = 0
Rh:
	Cl = kz + amR<<2
	amS = I & 7
	if amS != 0 {
		goto Ri
	}
	bkq = *(*int32)(unsafe.Add(a, uint32(I)))
	amT = 192
	if bkq&amT == amT {
		goto Rj
	}
	amU = 20
Rk:
	bkr = *(*int32)(unsafe.Add(a, uint32(I+amU)))
	Cm = bkr
hO:
	amV = Cm * -1640531527
	if uint32(amV) <= 1 {
		goto Rl
	}
	ql = amV & -2
Rm:
	amW = int32(uint32(ql) >> (uint(amP) % 32))
	amX = amW << 2
	Cn = Cl + amX
	Co = amX + kz
	amY = *(*int32)(unsafe.Add(a, uint32(Co)))
	if amY == 0 {
		kA = Cn
		kB = Co
		goto bU
	}
	if ql == amY&-2 {
		goto Rn
	}
Ro:
	am0 = -1
	am1 = int32(int64(am0<<(uint(amQ)%32)) ^ int64(am0))
	am2 = am1 & (amW + 1)
	am3 = am2 << 2
	am4 = Cl + am3
	Cp = am3 + kz
	am5 = *(*int32)(unsafe.Add(a, uint32(Cp)))
	if am5 == 0 {
		kA = am4
		kB = Cp
		goto bU
	}
	Cq = 2
	Cr = am4
	am6 = am5
	am7 = Cp
	am8 = am2
Rp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ql == am6&-2 {
		goto Rq
	}
Rr:
	ana = (Cq + am8) & am1
	anb = ana << 2
	anc = Cl + anb
	Cs = anb + kz
	and = *(*int32)(unsafe.Add(a, uint32(Cs)))
	if and != 0 {
		Cq = Cq + 1
		Cr = anc
		am6 = and
		am7 = Cs
		am8 = ana
		goto Rp
	}
	kA = anc
	kB = Cs
bU:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = kB
	*(*int32)(unsafe.Add(a, uint32(ab))) = kA
Rs:
	buk = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = buk
	auq = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = I
	Ct = base.I32_wrap_i64(auq)
	if Ct == 0 {
		goto Rd
	}
	ane = base.I32_wrap_i64(int64(uint64(auq) >> 32))
	bku = *(*int32)(unsafe.Add(a, uint32(ane)))
	if 2 <= uint32(bku) {
		goto Rt
	}
	anf = 0
Ru:
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = anf
	bkw = *(*int32)(unsafe.Add(a, uint32(ane)))
	if uint32(bkw) < 2 {
		goto z
	}
	bkx = *(*int32)(unsafe.Add(a, uint32(Ct)))
	Cu = bkx
	goto hM
Q9:
	bkn = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if bkn != I {
		goto Re
	}
	amN = bi + 8
	goto Ra
Rf:
	*(*int64)(unsafe.Add(a, uint32(ab))) = 0
	goto Rs
Rg:
	amR = int32(1) << (uint(amQ) % 32)
	goto Rh
Ri:
	if amS != 4 {
		Cm = I * -1640531527
		goto hO
	}
	bkp = *(*int32)(unsafe.Add(a, uint32(I^4)+8))
	Cm = bkp
	goto hO
Rj:
	amU = 28
	goto Rk
Rl:
	ql = -2
	goto Rm
Rn:
	amZ = *(*int32)(unsafe.Add(a, uint32(Cn)))
	bks = *(*int32)(unsafe.Add(a, uint32(amZ&-8+amZ&7<<2)+4))
	if bks == I {
		kA = Cn
		kB = Co
		goto bU
	}
	goto Ro
Rq:
	am9 = *(*int32)(unsafe.Add(a, uint32(Cr)))
	bkt = *(*int32)(unsafe.Add(a, uint32(am9&-8+am9&7<<2)+4))
	if bkt == I {
		kA = Cr
		kB = am7
		goto bU
	}
	goto Rr
Rt:
	bkv = *(*int32)(unsafe.Add(a, uint32(Ct)))
	anf = bkv
	goto Ru
Rb:
	*(*int32)(unsafe.Add(a, uint32(D)+1100)) = 0
	Cw = D + 1104
	bkz = *(*int32)(unsafe.Add(a, uint32(D)+1104))
	if Cw == bkz {
		goto Rv
	}
Rw:
	*(*int64)(unsafe.Add(a, uint32(D)+1120)) = -523986010112
	Cy = D + 1128
	bkA = *(*int32)(unsafe.Add(a, uint32(D)+1128))
	if Cy == bkA {
		goto Rx
	}
Ry:
	*(*int32)(unsafe.Add(a, uint32(D)+1140)) = 0
	goto Rc
Rv:
	*(*int64)(unsafe.Add(a, uint32(D)+1120)) = -523986010112
	Cx = *(*int32)(unsafe.Add(a, uint32(D)+112))
	*(*int32)(unsafe.Add(a, uint32(D)+1104)) = Cx + 3936
	anh = *(*int32)(unsafe.Add(a, uint32(Cx)+3940))
	*(*int32)(unsafe.Add(a, uint32(D)+1108)) = anh
	*(*int32)(unsafe.Add(a, uint32(anh))) = Cw
	*(*int32)(unsafe.Add(a, uint32(Cx)+3940)) = Cw
	goto Rw
Rx:
	*(*int32)(unsafe.Add(a, uint32(D)+1140)) = 0
	Cz = *(*int32)(unsafe.Add(a, uint32(D)+112))
	*(*int32)(unsafe.Add(a, uint32(D)+1128)) = Cz + 3816
	ani = *(*int32)(unsafe.Add(a, uint32(Cz)+3820))
	*(*int32)(unsafe.Add(a, uint32(D)+1132)) = ani
	*(*int32)(unsafe.Add(a, uint32(ani))) = Cy
	*(*int32)(unsafe.Add(a, uint32(Cz)+3820)) = Cy
	goto Ry
dR:
	dC = ann
	ew = 1
	goto at
q:
	dC = dA
	ew = dB
	goto at
dS:
	dA = anm
	dB = 2
	goto q
dT:
	dA = anl
	dB = 4
	goto q
dU:
	dA = ank
	dB = 6
	goto q
r:
	CA = Y
Rz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bkJ = int32(*(*uint8)(unsafe.Add(a, uint32(CA))))
	if bkJ&16 == 0 {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(CA)+36))
	bkK = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if bkK == I {
		dA = aE
		dB = anj
		goto q
	}
	bkL = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if bkL == I {
		ann = aE
		goto dR
	}
	bkM = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if bkM == I {
		anm = aE
		goto dS
	}
	bkN = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if I == bkN {
		goto RA
	}
	bkO = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if bkO == I {
		anl = aE
		goto dT
	}
	bkP = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	if I == bkP {
		goto RB
	}
	bkQ = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	if bkQ == I {
		ank = aE
		goto dU
	}
	bkR = *(*int32)(unsafe.Add(a, uint32(aE)+32))
	if bkR != I {
		CA = aE
		goto Rz
	}
	dA = aE
	dB = 7
	goto q
nl:
	dC = Y
	ew = 3
	goto at
nm:
	dC = Y
	ew = 5
	goto at
RA:
	dA = aE
	dB = 3
	goto q
RB:
	dA = aE
	dB = 5
	goto q
nn:
	bkT = int32(*(*uint16)(unsafe.Add(a, uint32(dC+ew<<1)+36)))
	dD = bkT
	goto no
np:
	CB = int32(uint32(dD) >> 8)
	CC = *(*int32)(unsafe.Add(a, uint32(J)))
	bkV = *(*int32)(unsafe.Add(a, uint32(CC)))
	bkW = *(*int32)(unsafe.Add(a, uint32(bkV)+4))
	ano = int32(uint32(bkW)>>6) & 31
	if uint32(CB) < uint32(ano) {
		goto RC
	}
	bkX = *(*int32)(unsafe.Add(a, uint32(CC)+8))
	anp = bkX + (CB-ano)<<3
RD:
	bum = *(*int64)(unsafe.Add(a, uint32(anp)))
	*(*int64)(unsafe.Add(a, uint32(cB))) = bum
	qp = qn
	qq = qm
	qr = ev
	goto b4
RC:
	anp = CC + CB<<3 + 16
	goto RD
nq:
	if dD&8 == 0 {
		qp = qn
		qq = qm
		qr = ev
		goto b4
	}
	CD = int32(uint32(dD) >> 8)
	CE = *(*int32)(unsafe.Add(a, uint32(J)))
	bkY = *(*int32)(unsafe.Add(a, uint32(CE)))
	bkZ = *(*int32)(unsafe.Add(a, uint32(bkY)+4))
	anq = int32(uint32(bkZ)>>6) & 31
	if uint32(CD) < uint32(anq) {
		goto RE
	}
	bk0 = *(*int32)(unsafe.Add(a, uint32(CE)+8))
	anr = bk0 + (CD-anq)<<3
RF:
	bk1 = *(*int32)(unsafe.Add(a, uint32(anr)))
	bk2 = *(*int32)(unsafe.Add(a, uint32(bk1)))
	if bk2 == 0 {
		qp = qn
		qq = qm
		qr = ev
		goto b4
	}
	goto nr
RE:
	anr = CE + CD<<3 + 16
	goto RF
ns:
	CF = int32(uint32(dD) >> 8)
	CG = *(*int32)(unsafe.Add(a, uint32(J)))
	bk3 = *(*int32)(unsafe.Add(a, uint32(CG)))
	bk4 = *(*int32)(unsafe.Add(a, uint32(bk3)+4))
	anu = int32(uint32(bk4)>>6) & 31
	if uint32(CF) < uint32(anu) {
		goto RG
	}
	bk5 = *(*int32)(unsafe.Add(a, uint32(CG)+8))
	anv = bk5 + (CF-anu)<<3
RH:
	bk6 = *(*int32)(unsafe.Add(a, uint32(anv)))
	aur = int64(*(*uint32)(unsafe.Add(a, uint32(bk6))))
	*(*int32)(unsafe.Add(a, uint32(ai))) = D + 52
	bk7 = *(*int32)(unsafe.Add(a, uint32(D)+52))
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bk7
	if aur == 0 {
		goto RI
	}
	aus = aur | -498216206336
RJ:
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = aus
	bk8 = *(*int32)(unsafe.Add(a, uint32(D)+56))
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = qo + -28
	aut = -523986010112
	*(*int64)(unsafe.Add(a, uint32(ai)+56)) = aut
	*(*int64)(unsafe.Add(a, uint32(ai)+48)) = aut
	*(*int32)(unsafe.Add(a, uint32(ai)+32)) = 25362008
	*(*int32)(unsafe.Add(a, uint32(ai)+36)) = D + 56
	anw = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+24)) = uint8(anw)
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = anw
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = ai - -64
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = bk8
	m.StepsLeft = c - 1
	bk9 = Fn5157(m, D, qo+-56, ab+ans, qo+-48, cB, 3)
	a = m.M
	c = m.StepsLeft
	bla = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	blb = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	*(*int32)(unsafe.Add(a, uint32(bla))) = blb
	blc = *(*int32)(unsafe.Add(a, uint32(ai)))
	bld = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(blc))) = bld
	CJ = bk9
	goto dV
RG:
	anv = CG + CF<<3 + 16
	goto RH
RI:
	aus = -523986010112
	goto RJ
b3:
	CJ = 1
	goto dV
nt:
	blg = *(*int32)(unsafe.Add(a, uint32(anx)+12))
	CI = *(*int32)(unsafe.Add(a, uint32(blg-4)))
	if CI < 0 {
		goto RK
	}
	auu = base.I64_extend_i32_u(CI) | -541165879296
RL:
	*(*int64)(unsafe.Add(a, uint32(cB))) = auu
	goto b3
RK:
	auu = base.I64_reinterpret_f64(base.F64_convert_i32_u(CI))
	goto RL
nv:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607029
	base.Wasm_trap_unreachable()
	for {
	}
nu:
	m.StepsLeft = c - 1
	blh = Fn5259(m, D, J, ant, cB)
	a = m.M
	c = m.StepsLeft
	if blh != 0 {
		goto b3
	}
	goto nw
ny:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	F6 = p
	F7 = -506806140916
	goto nz
nA:
	n = d
	o = F7
	goto c
mw:
	m.StepsLeft = c - 1
	blI = Fn5400(m, aU, qw, gU, et)
	a = m.M
	c = m.StepsLeft
	C3 = blI
	goto m6
mx:
	blP = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	blQ = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	*(*int32)(unsafe.Add(a, uint32(blP))) = blQ
	goto b0
my:
	*(*int64)(unsafe.Add(a, uint32(ac - -64))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(cP)) | -541165879296
	goto dL
mz:
	GK = math.Float64frombits(uint64(0x7ff8000000000000))
	goto mA
RM:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	goto dL
bZ:
	blW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+273)))
	if blW != 1 {
		goto X
	}
	blX = *(*int32)(unsafe.Add(a, uint32(ac&-1048576)))
	if blX != 0 {
		goto X
	}
	if anO != 0 {
		goto RN
	}
RO:
	*(*int64)(unsafe.Add(a, uint32(aV)+192)) = 4294967302
	*(*int32)(unsafe.Add(a, uint32(aV)+188)) = ac
	blZ = *(*int32)(unsafe.Add(a, uint32(aV)+172))
	bl0 = *(*int32)(unsafe.Add(a, uint32(aV)+184))
	if uint32(blZ) < uint32(bl0) {
		goto X
	}
	m.StepsLeft = c - 1
	Fn3388(m, aV, 21)
	a = m.M
	c = m.StepsLeft
	goto X
mB:
	if kC != 7 {
		goto bZ
	}
	blU = *(*int32)(unsafe.Add(a, uint32(aV)+196))
	CP = blU + 7
	goto mC
mD:
	CQ = anQ
	goto mE
mF:
	anS = anR
	goto mG
RN:
	m.StepsLeft = c - 1
	blY = Fn1126(m, aV+160, aV+188)
	a = m.M
	c = m.StepsLeft
	if blY == 0 {
		goto RM
	}
	goto RO
hP:
	*(*int32)(unsafe.Add(a, uint32(am)+192)) = 0
	anW = 1
	if uint32(CS) <= uint32(anW) {
		goto RP
	}
	anX = CS
RQ:
	*(*int32)(unsafe.Add(a, uint32(am)+196)) = anX
	goto y
mI:
	bl7 = *(*int32)(unsafe.Add(a, uint32(am)+196))
	CS = bl7
	goto hP
mJ:
	bl6 = *(*int32)(unsafe.Add(a, uint32(am)+196))
	CS = bl6 + 1
	goto hP
RP:
	anX = anW
	goto RQ
mK:
	m.StepsLeft = c - 1
	bma = Fn1126(m, am+160, am+188)
	a = m.M
	c = m.StepsLeft
	if bma == 0 {
		goto ar
	}
	goto mL
mM:
	anY = 1
	*(*uint8)(unsafe.Add(a, uint32(am)+272)) = uint8(anY)
	bme = *(*int32)(unsafe.Add(a, uint32(am)+252))
	bmf = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bme)+2284)), base.Ui32(anY)))
	goto mN
mO:
	m.StepsLeft = c - 1
	Fn10874(m, CT, an0)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	bms = int32(*(*uint8)(unsafe.Add(a, uint32(an)+273)))
	if bms != 1 {
		goto Y
	}
	bmt = *(*int32)(unsafe.Add(a, uint32(ac&-1048576)))
	if bmt != 0 {
		goto Y
	}
	if an1 != 0 {
		goto RR
	}
RS:
	*(*int64)(unsafe.Add(a, uint32(an)+192)) = 4294967298
	*(*int32)(unsafe.Add(a, uint32(an)+188)) = ac
	bmv = *(*int32)(unsafe.Add(a, uint32(an)+172))
	bmw = *(*int32)(unsafe.Add(a, uint32(an)+184))
	if uint32(bmv) < uint32(bmw) {
		goto Y
	}
	bmx = int32(*(*uint8)(unsafe.Add(a, uint32(an)+272)))
	if bmx == 0 {
		goto RT
	}
RU:
	cE = *(*int32)(unsafe.Add(a, uint32(an)+256))
	an7 = *(*int32)(unsafe.Add(a, uint32(cE)+144))
	bmA = *(*int32)(unsafe.Add(a, uint32(an7)))
	bmB = *(*int32)(unsafe.Add(a, uint32(bmA)+968))
	if bmB == 3 {
		goto hQ
	}
	bmC = *(*int32)(unsafe.Add(a, uint32(cE)+204))
	if bmC != 99 {
		goto hQ
	}
	bmD = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE)+208)) = bmD
	bmE = *(*int32)(unsafe.Add(a, uint32(cE)+20))
	CX = bmE - 1
	an8 = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	if uint32(an8) <= uint32(CX) {
		goto RV
	}
	bmF = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	bmG = *(*int32)(unsafe.Add(a, uint32(bmF+CX<<2)))
	*(*int32)(unsafe.Add(a, uint32(cE)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(cE))) = bmG - -1048576
	bmH = *(*int32)(unsafe.Add(a, uint32(an7)))
	CY = *(*int32)(unsafe.Add(a, uint32(bmH)+68))
	bmI = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(CY)+1260)), base.Ui32(int32(1))))
	bmJ = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(CY)+1276)), uint32(bmJ))
	m.StepsLeft = c - 1
	Fn7353(m, CY)
	a = m.M
	c = m.StepsLeft
hQ:
	goto Y
mP:
	if kD != 3 {
		goto b1
	}
	bmq = *(*int32)(unsafe.Add(a, uint32(an)+196))
	CV = bmq + 3
	goto mQ
mR:
	CW = an3
	goto mS
mT:
	an5 = an4
	goto mU
RR:
	m.StepsLeft = c - 1
	bmu = Fn1126(m, an+160, an+188)
	a = m.M
	c = m.StepsLeft
	if bmu == 0 {
		goto ar
	}
	goto RS
RT:
	an6 = 1
	*(*uint8)(unsafe.Add(a, uint32(an)+272)) = uint8(an6)
	bmy = *(*int32)(unsafe.Add(a, uint32(an)+252))
	bmz = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bmy)+2284)), base.Ui32(an6)))
	goto RU
RV:
	m.StepsLeft = c - 1
	Fn10874(m, CX, an8)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mV:
	aob = an9
	goto mW
mY:
	aoc = CR + ex<<3
	goto mZ
b2:
	bmN = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+273)))
	if bmN != 1 {
		goto Z
	}
	bmO = *(*int32)(unsafe.Add(a, uint32(ac&-1048576)))
	if bmO != 0 {
		goto Z
	}
	if aod != 0 {
		goto RW
	}
RX:
	*(*int32)(unsafe.Add(a, uint32(ak)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(ak)+192)) = ex
	*(*int32)(unsafe.Add(a, uint32(ak)+188)) = ac
	bmQ = *(*int32)(unsafe.Add(a, uint32(ak)+172))
	bmR = *(*int32)(unsafe.Add(a, uint32(ak)+184))
	if uint32(bmQ) < uint32(bmR) {
		goto Z
	}
	bmS = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+272)))
	if bmS == 0 {
		goto RY
	}
RZ:
	cF = *(*int32)(unsafe.Add(a, uint32(ak)+256))
	aoi = *(*int32)(unsafe.Add(a, uint32(cF)+144))
	bmV = *(*int32)(unsafe.Add(a, uint32(aoi)))
	bmW = *(*int32)(unsafe.Add(a, uint32(bmV)+968))
	if bmW == 3 {
		goto hR
	}
	bmX = *(*int32)(unsafe.Add(a, uint32(cF)+204))
	if bmX != 99 {
		goto hR
	}
	bmY = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF)+208)) = bmY
	bmZ = *(*int32)(unsafe.Add(a, uint32(cF)+20))
	C1 = bmZ - 1
	aoj = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	if uint32(aoj) <= uint32(C1) {
		goto R0
	}
	bm0 = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	bm1 = *(*int32)(unsafe.Add(a, uint32(bm0+C1<<2)))
	*(*int32)(unsafe.Add(a, uint32(cF)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(cF))) = bm1 - -1048576
	bm2 = *(*int32)(unsafe.Add(a, uint32(aoi)))
	C2 = *(*int32)(unsafe.Add(a, uint32(bm2)+68))
	bm3 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(C2)+1260)), base.Ui32(int32(1))))
	bm4 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C2)+1276)), uint32(bm4))
	m.StepsLeft = c - 1
	Fn7353(m, C2)
	a = m.M
	c = m.StepsLeft
hR:
	goto Z
m0:
	if uint32(kE+4) < uint32(gV) {
		goto b2
	}
	bmL = *(*int32)(unsafe.Add(a, uint32(ak)+196))
	CZ = bmL + gV
	goto m1
m2:
	C0 = ex
	goto m3
m4:
	aog = CZ
	goto m5
RW:
	m.StepsLeft = c - 1
	bmP = Fn1126(m, ak+160, ak+188)
	a = m.M
	c = m.StepsLeft
	if bmP == 0 {
		goto ar
	}
	goto RX
RY:
	aoh = 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+272)) = uint8(aoh)
	bmT = *(*int32)(unsafe.Add(a, uint32(ak)+252))
	bmU = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bmT)+2284)), base.Ui32(aoh)))
	goto RZ
R0:
	m.StepsLeft = c - 1
	Fn10874(m, C1, aoj)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m7:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	*(*int32)(unsafe.Add(a, uint32(qw))) = 0
	bm9 = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(BK))) = bm9
	bna = *(*int32)(unsafe.Add(a, uint32(aU)+112))
	*(*int32)(unsafe.Add(a, uint32(bna)+60)) = ak2
	n = d
	o = -506806140916
	goto c
mm:
	qz = qy
	goto mq
mo:
	bno = *(*int32)(unsafe.Add(a, uint32(Sp)+8))
	if uint32(C7) < 16 {
		goto R1
	}
	aot = bno + C6 + kF - 112
R2:
	aou = aot
	goto mp
R1:
	aot = kF + (h9 + C6 + 16)
	goto R2
mr:
	bns = *(*int32)(unsafe.Add(a, 8))
	aoB = bns
	aoC = 0
	goto ms
mt:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = aoD
	bM = ge
	bN = mL
	bO = vc
	bP = vb
	goto h
l2:
	bnB = int32(*(*uint8)(unsafe.Add(a, uint32(ey+17))))
	if bnB&1 == 0 {
		k = l0
		l = l1
		h = l2
		i = l3
		j = d
		goto b
	}
	goto l3
l4:
	aoM = int32(*(*uint16)(unsafe.Add(a, uint32(ey+18))))
	aoN = aoM - gX
	if uint32(aoN) <= uint32(aoM) {
		goto R3
	}
	aoO = 0
R4:
	gY = aoO
	goto l5
R3:
	aoO = aoN
	goto R4
l6:
	aoS = 2
	goto l7
l8:
	kG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if kG != 0 {
		goto R5
	}
R6:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	bM = gZ
	bN = qC
	bO = Da
	bP = C9
	goto h
R5:
	aoT = 0
	Db = *(*int32)(unsafe.Add(a, uint32(kG)+84))
	bnG = int32(*(*uint8)(unsafe.Add(a, uint32(Db)+1304)))
	bnH = 1
	*(*uint8)(unsafe.Add(a, uint32(Db)+1304)) = uint8(bnH)
	m.StepsLeft = c - 1
	Fn1069(m, kG, 135, aoT)
	a = m.M
	c = m.StepsLeft
	aoU = *(*int32)(unsafe.Add(a, uint32(kG)+1100))
	if base.B2i32(aoU < 2)|base.B2i32(aoU == 3) == aoT {
		goto R7
	}
R8:
	*(*uint8)(unsafe.Add(a, uint32(Db)+1304)) = uint8(bnG)
	goto R6
R7:
	*(*int32)(unsafe.Add(a, uint32(kG)+1100)) = 4
	goto R8
R9:
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = apQ
	goto dG
hS:
	*(*uint8)(unsafe.Add(a, uint32(qD)+160)) = uint8(aoV)
	bov = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = bov
	bow = *(*int32)(unsafe.Add(a, uint32(Da)))
	*(*int32)(unsafe.Add(a, uint32(bow)+60)) = C9
	if uint32(g) <= uint32(qB) {
		n = d
		o = Gb
		goto c
	}
	box = int32(*(*uint16)(unsafe.Add(a, uint32(qB))))
	b = qB + 2
	f = box
	p = Gb
	goto a
dF:
	buE = *(*int64)(unsafe.Add(a, uint32(bj)))
	Gb = buE
	goto hS
dE:
	apL = bj - 8
	*(*int32)(unsafe.Add(a, uint32(apL))) = gX<<7 | 2
	*(*int32)(unsafe.Add(a, uint32(bj-4))) = g2 | int32(uint32(ez)>>5)
	bor = *(*int32)(unsafe.Add(a, uint32(g2+32)))
	apM = *(*int32)(unsafe.Add(a, uint32(bor)+52))
	if apM == 0 {
		goto Sa
	}
	apN = *(*int32)(unsafe.Add(a, uint32(apM)+8))
	apO = apN
	apP = apN + 33
Sb:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	bot = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bou = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	m.StepsLeft = c - 1
	apQ = Fn5212(m, Z, bot, bou, apL, 0, d+16, apP, apO)
	a = m.M
	c = m.StepsLeft
	if apQ != 0 {
		goto R9
	}
	auI = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(ez == 0)|base.B2i32(auI&-4294967296 == -498216206336) != 0 {
		Gb = auI
		goto hS
	}
	goto dF
hT:
	*(*int32)(unsafe.Add(a, uint32(apI))) = apJ
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	*(*int64)(unsafe.Add(a, uint32(g0)+8)) = -523986010112
	apK = 0
	*(*int32)(unsafe.Add(a, uint32(Dd))) = apK
	*(*int32)(unsafe.Add(a, uint32(eB))) = apK
	goto dG
l9:
	if base.I32_extend8_s(qA) < 0 {
		goto Sc
	}
	Dc = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(Dc)+88)) = ey
	aoY = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	buw = *(*int64)(unsafe.Add(a, uint32(eA)))
	*(*uint32)(unsafe.Add(a, uint32(aoY)+100)) = uint32(buw)
	g0 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(g0)+8)) = -506806140923
	eB = Dc + 88
	Dd = aoY + 100
	aoZ = *(*int32)(unsafe.Add(a, uint32(Dc)+88))
	bnK = int32(*(*uint8)(unsafe.Add(a, uint32(aoZ+16))))
	if bnK&32 == 0 {
		goto hU
	}
	bnL = *(*int32)(unsafe.Add(a, uint32(aoZ+32)))
	bnM = int32(*(*uint8)(unsafe.Add(a, uint32(bnL)+42)))
	if bnM&8 == 0 {
		goto hU
	}
	auE = -506806140928
	*(*int64)(unsafe.Add(a, uint32(g0)+8)) = auE
	auF = auE
Sd:
	boc = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int64)(unsafe.Add(a, uint32(g0)+8)) = -523986010112
	ape = 0
	*(*int32)(unsafe.Add(a, uint32(Dd))) = ape
	*(*int32)(unsafe.Add(a, uint32(eB))) = ape
	*(*int32)(unsafe.Add(a, uint32(dE))) = l2
	Dj = boc
	Ga = auF
	goto dB
Sc:
	*(*int32)(unsafe.Add(a, uint32(dE))) = l2
	Dj = ey
	Ga = -506806140928
	goto dB
hU:
	g1 = 0
	bnN = m.G0
	bY = bnN - 16
	m.G0 = bY
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = g1
	ao0 = 12
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = Z + ao0
	bnO = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bY + 4
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = bnO
	m.StepsLeft = c - 1
	bnP = Fn6852(m, Z, Dd, 1, bY+ao0)
	a = m.M
	c = m.StepsLeft
	if bnP == g1 {
		cG = g1
		goto aq
	}
	ao1 = *(*int32)(unsafe.Add(a, uint32(eB)))
	bnQ = int32(*(*uint8)(unsafe.Add(a, uint32(ao1+16))))
	if bnQ&64 != 0 {
		goto Se
	}
	ao2 = *(*int32)(unsafe.Add(a, uint32(ao1+32)))
	bnS = *(*int32)(unsafe.Add(a, uint32(ao2)+52))
	if bnS != 0 {
		De = ao2
		goto Sf
	}
	m.StepsLeft = c - 1
	bnT = Fn6760(m, Z, eB)
	a = m.M
	c = m.StepsLeft
	if bnT == 0 {
		cG = g1
		goto aq
	}
Sg:
	bnU = *(*int32)(unsafe.Add(a, uint32(eB)))
	bnV = *(*int32)(unsafe.Add(a, uint32(bnU+32)))
	De = bnV
Sf:
	if De == 0 {
		cG = g1
		goto aq
	}
	bnW = *(*int32)(unsafe.Add(a, uint32(De)+52))
	bnX = *(*int32)(unsafe.Add(a, uint32(bnW)+8))
	Df = int32(*(*uint16)(unsafe.Add(a, uint32(bnX)+30)))
	if uint32(Df) <= 16 {
		goto Sh
	}
	qE = 25
Si:
	Dg = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if Dg == 0 {
		goto hV
	}
	ao5 = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	bnZ = *(*int32)(unsafe.Add(a, uint32(ao5)+72))
	bn0 = *(*int32)(unsafe.Add(a, uint32(bnZ+56)))
	bn1 = *(*int32)(unsafe.Add(a, uint32(bn0)+12))
	if Dg == bn1 {
		goto hV
	}
	Dh = qE & 255
	if base.B2i32(28 <= uint32(Dh))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(Dh)%32))&1 == 0) != 0 {
		goto Sj
	}
	bn2 = *(*int32)(unsafe.Add(a, uint32(Dh<<2)+uint32(_consts[24])))
	m.StepsLeft = c - 1
	bn3 = Fn5881(m, Z, 25377512, ao5, Dg, bn2, 0)
	a = m.M
	c = m.StepsLeft
	cG = bn3
aq:
	bn8 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	bn9 = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	*(*int32)(unsafe.Add(a, uint32(bn8))) = bn9
	m.G0 = bY + 16
	ao7 = Z + 20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ao7
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cG
	ao8 = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ao8
	if cG == 0 {
		apI = ao7
		apJ = ao8
		goto hT
	}
	boa = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	ao9 = int32(uint32(boa)>>6) & 31
	if uint32(ao9) <= 16 {
		goto Sk
	}
	apa = 25
Sl:
	Di = 0
	m.StepsLeft = c - 1
	apb = Fn1633(m, Z, apa&255, Di, J, Di)
	a = m.M
	c = m.StepsLeft
	apc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	apd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if apb == Di {
		apI = apc
		apJ = apd
		goto hT
	}
	*(*int64)(unsafe.Add(a, uint32(g0)+8)) = base.I64_extend_i32_u(apb) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(apc))) = apd
	bux = *(*int64)(unsafe.Add(a, uint32(g0)+8))
	auF = bux
	goto Sd
Sj:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
Se:
	m.StepsLeft = c - 1
	bnR = Fn6762(m, Z, eB)
	a = m.M
	c = m.StepsLeft
	if bnR != 0 {
		goto Sg
	}
	cG = g1
	goto aq
Sh:
	ao3 = 4
	if uint32(Df) <= uint32(ao3) {
		goto Sm
	}
	ao4 = Df
Sn:
	bnY = int32(*(*uint8)(unsafe.Add(a, uint32(ao4)+uint32(_consts[25]))))
	qE = bnY
	goto Si
Sm:
	ao4 = ao3
	goto Sn
hV:
	switch qE&255 - 2 {
	case 0:
		eC = 0
		goto W
	default:
	case 3:
		goto So
	case 7:
		goto Sp
	case 11:
		goto Sq
	case 15:
		goto Sr
	case 19:
		goto Ss
	case 23:
		goto St
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bn4 = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	bn5 = *(*int32)(unsafe.Add(a, uint32(bn4)+72))
	bn6 = *(*int32)(unsafe.Add(a, uint32(bn5+56)))
	ao6 = *(*int32)(unsafe.Add(a, uint32(bn6+eC<<2)+876))
	if ao6 != 0 {
		cG = ao6
		goto aq
	}
	m.StepsLeft = c - 1
	bn7 = Fn5434(m, Z, qE&255)
	a = m.M
	c = m.StepsLeft
	cG = bn7
	goto aq
So:
	eC = 1
	goto W
St:
	eC = 6
	goto W
Ss:
	eC = 5
	goto W
Sr:
	eC = 4
	goto W
Sq:
	eC = 3
	goto W
Sp:
	eC = 2
	goto W
Sk:
	bob = int32(*(*uint8)(unsafe.Add(a, uint32(ao9)+uint32(_consts[25]))))
	apa = bob
	goto Sl
mb:
	api = gY & -8
	cH = qF
Su:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dI = -523986010112
	*(*int64)(unsafe.Add(a, uint32(cH-16))) = dI
	apj = 8
	*(*int64)(unsafe.Add(a, uint32(cH-apj))) = dI
	*(*int64)(unsafe.Add(a, uint32(cH-24))) = dI
	*(*int64)(unsafe.Add(a, uint32(cH-32))) = dI
	*(*int64)(unsafe.Add(a, uint32(cH-40))) = dI
	*(*int64)(unsafe.Add(a, uint32(cH-48))) = dI
	*(*int64)(unsafe.Add(a, uint32(cH-56))) = dI
	qG = cH + -64
	*(*int64)(unsafe.Add(a, uint32(qG))) = dI
	apk = api - apj
	if apk != 0 {
		api = apk
		cH = qG
		goto Su
	}
	if aph == 0 {
		g3 = qG
		goto dC
	}
	apl = qG
	goto mc
me:
	app = 2
	goto mf
mg:
	Dm = 0
	aps = Dm
	Dn = Dm
	Do = -32
Sv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	qI = g3 + Do
	apt = 24
	qJ = Dn + Dk
	buz = *(*int64)(unsafe.Add(a, uint32(qJ)))
	*(*int64)(unsafe.Add(a, uint32(qI+apt))) = buz
	apu = 16
	apv = 8
	buA = *(*int64)(unsafe.Add(a, uint32(qJ+apv)))
	*(*int64)(unsafe.Add(a, uint32(qI+apu))) = buA
	buB = *(*int64)(unsafe.Add(a, uint32(qJ+apu)))
	*(*int64)(unsafe.Add(a, uint32(qI+apv))) = buB
	buC = *(*int64)(unsafe.Add(a, uint32(qJ+apt)))
	*(*int64)(unsafe.Add(a, uint32(qI))) = buC
	apw = 32
	apx = Dn + apw
	Dp = aps - 4
	if Dm-qH&-4 != Dp {
		aps = Dp
		Dn = apx
		Do = Do - apw
		goto Sv
	}
	apy = g3 - apx
	if apr == 0 {
		bj = apy
		goto dD
	}
	apz = apy
	apA = 0 - Dp
	goto mh
mj:
	*(*int64)(unsafe.Add(a, uint32(bj))) = auH
	goto dE
mk:
	bom = *(*int32)(unsafe.Add(a, uint32(g2+32)))
	bon = *(*int32)(unsafe.Add(a, uint32(bom)))
	apH = bon
	goto ml
Sa:
	bos = *(*int32)(unsafe.Add(a, 8))
	apO = bos
	apP = 0
	goto Sb
}
