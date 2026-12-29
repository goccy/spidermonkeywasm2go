//go:build !arm64 && !amd64

package p5

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p4"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn5154(m *base.Module, l0 int32, l1 int32) int32 {
	var py uint32
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ft, avs, ao, avt, FG, FH, kf, avu, FI, avv, FJ, avw, FK, avx, pz, avy int32
	var pA, avz, FL, FM, FN, avA, pB, avB, avC, fu, aX, FO, FP, FQ, hk, avD int32
	var avE, bz, kg, avF, FR, avG, avH, avI, avJ, avK, FS, avL, FT, FU, FV, avM int32
	var avN, FW, avO, FX, FY, pC, pD, avP, b2, avQ, FZ, pE, F0, F1, F2, pF int32
	var avR, avS, F3, avT, avU, F4, avV, avW, avX, avY, F5, pG, avZ, av0, av1, F6 int32
	var kh, av2, bh, F7, pH, pI, F8, av3, b3, ki, F9, av4, av5, av6, av7, av8 int32
	var Ga, av9, Gb, Gc, Gd, awa, awb, Ge, awc, Gf, Gg, pJ, awd, Gh, hl, awe int32
	var awf, Gi, hm, awg, Gj, awh, pK, awi, awj, awk, awl, kj, awm, Gk, awn, awo int32
	var Gl, awp, Gm, Gn, awq, Go, Gp, Gq, pL, awr, aws, b4, Gr, pM, awt, Gs int32
	var Gt, Gu, Gv, awu, Gw, pN, awv, pO, pP, aww, Gx, awx, kk, bi, kl, pQ int32
	var awy, awz, Gy, km, Gz, awA, pR, hn, GA, kn, dV, GB, GC, ko, GD, dW int32
	var awB, c6, pS, awC, awD, GE, awE, awF, awG, awH, awI, awJ, awK, awL, awM, awN int32
	var awO, GF, awP, GG, awQ, awR, kp, awS, awT, awU, awV, awW, awX, awY, bj, GH int32
	var awZ, pT, aw0, aw1, aw2, aw3, GI, aw4, aw5, GJ, kq, GK, aw6, pU, ho, GL int32
	var kr, dX, GM, GN, ks, GO, dY, aw7, c7, pV, aw8, aw9, GP, axa, axb, axc int32
	var axd, axe, axf, axg, axh, axi, axj, axk, GQ, axl, GR, axm, axn, dZ, axo, axp int32
	var GS, axq, GT, GU, axr, axs, axt, axu, axv, d0, d1, GV, GW, pW, axw, kt int32
	var axx, GX, axy, axz, axA, axB, GY, axC, pX, pY, GZ, axD, G2, axE, axF, axG int32
	var axH, axI, G3, axJ, G4, axK, G5, G6, axL, G7, axM, pZ, axN, p0, axO, G8 int32
	var G9, Ha, Hb, axP, ac, axQ, aw, b5, p1, axR, as, fv, axS, p2, axT, p3 int32
	var axU, axV, hp, Hc, axW, Hd, axX, axY, axZ, He, Hf, ax0, ax1, d2, ax2, ax3 int32
	var ax4, ax5, ax6, ax7, Hg, ku, ax8, ax9, kv, p4, p5, p6, aya, ayb, p7, Hh int32
	var ayc, ayd, aye, ayf, ayg, ayh, Hi, Hj, kw, ayi, ayj, kx, p8, p9, qa, ayk int32
	var ayl, qb, d3, aym, ky, Hk, ayn, Hl, Hm, Hn, Ho, b6, Hp, Hq, qc, Hr int32
	var Hs, qd, Ht, Hu, Hv, ayo, ayp, Hw, aB, Hx, ayq, ayr, kz, Hy, Hz, ays int32
	var ayt, ayu, ayv, ayw, HA, ayx, ayy, ayz, kA, HB, HC, HD, qe, c8, HE, qf int32
	var HF, qg, HG, HH, HI, qh, ayA, ayB, HJ, fw, ayC, ayD, ayE, ayF, ayG, ayH int32
	var ayI, ayJ, ayK, ayL, ayM, HK, ayN, ayO, qi, HL, ayP, ayQ, ayR, HM, ayS, ayT int32
	var ayU, bk, ayV, HN, aY, ayW, kB, ayX, fx, ayY, qj, ayZ, qk, ay0, ay1, ay2 int32
	var ay3, ay4, ay5, HO, HP, ql, ay6, ay7, HQ, ay8, HR, HS, hq, ay9, aza, azb int32
	var azc, kC, azd, aze, kD, qm, qn, qo, azf, azg, qp, c9, azh, HT, HU, HV int32
	var b7, HW, HX, qq, HY, qr, HZ, H0, qs, bl, azi, kE, H1, azj, azk, azl int32
	var azm, azn, azo, H2, azp, azq, kF, H3, H4, bA, H5, qt, H6, H7, qu, H8 int32
	var H9, azr, qv, azs, azt, Ia, azu, azv, azw, azx, ax, Ib, azy, Ic, hr, azz int32
	var azA, Id, Ie, fy, azB, qw, If, azC, qx, azD, azE, qy, Ig, qz, Ih, Ii int32
	var azF, qA, azG, Ij, azH, azI, azJ, Ik, Il, azK, azL, Im, azM, azN, azO, azP int32
	var azQ, azR, azS, azT, azU, azV, azW, In, b8, azX, kG, Io, azY, azZ, az0, az1 int32
	var az2, az3, Ip, az4, az5, az6, az7, az8, az9, aAa, aAb, aAc, aAd, aAe, kH, aAf int32
	var aAg, kI, aAh, aAi, aAj, aAk, aAl, kJ, aAm, aAn, aAo, aAp, aAq, aAr, b9, Iq int32
	var aAs, Ir, Is, It, aAt, Iu, aAu, Iv, Iw, aAv, aAw, Ix, hs, Iy, Iz, IA int32
	var IB, qB, qC, qD, qE, IC, aAx, ID, IE, qF, IF, IG, IH, qG, qH, II int32
	var aAy, qI, IJ, IK, ht, IL, IM, aAz, IN, kK, qJ, qK, qL, qM, qN, IO int32
	var qO, aAA, qP, qQ, kL, aAB, IP, qR, aAC, qS, qT, d, kM, b, e, z int32
	var f, o, g, s, t, i, k, j, l, n, A, h, y, p, u, v int32
	var q, r, w, kN, bB, hu, hv, kO, qU, qV, aAD, aAE, aAF, qW, aAG, aAH int32
	var kP, aAI, aAJ, IQ, aAK, qX, aAL, kQ, aAM, IR, aAN, qY, aAO, aAP, IS, aAQ int32
	var aAR, aAS, aAT, aAU, aAV, aAW, aAX, hw, hx, hy, aAY, a9, fz, aAZ, IT, qZ int32
	var aA0, aA1, IU, aA2, aA3, q0, aA4, aA5, IV, q1, IW, aA6, aA7, aA8, IX, IY int32
	var IZ, aA9, aBa, aBb, I0, aBc, kR, aBd, q2, aBe, aBf, aBg, kS, aBh, I1, aBi int32
	var aBj, ag, aBk, q3, ad, hz, ap, kT, aBl, aBm, ab, ah, I2, aBn, I3, aBo int32
	var aBp, q4, aBq, aBr, d4, aBs, kU, aBt, aBu, aBv, aBw, aBx, I4, I5, I6, aBy int32
	var I7, da, I8, aBz, I9, aBA, Ja, Jb, Jc, Jd, Je, Jf, Jg, Jh, q5, Ji int32
	var q6, hA, Jj, Jk, aBB, fA, Jl, aBC, aBD, aBE, aBF, Jm, Jn, q7, Jo, kV int32
	var Jp, aG, aBG, Jq, aBH, aBI, aBJ, aBK, Jr, aBL, Js, Jt, aBM, hB, q8, aBN int32
	var aBO, aBP, Ju, aBQ, fB, Jv, aBR, aBS, aBT, aBU, aBV, aBW, bm, q9, aBX, Jw int32
	var aBY, Jx, ra, aBZ, aB0, Jy, Jz, aB1, aB2, JA, aB3, JB, JC, aB4, aB5, JD int32
	var aB6, kW, aB7, rb, aB8, aB9, aCa, aCb, aCc, aCd, aCe, aZ, aCf, aCg, aCh, aCi int32
	var rc, aCj, rd, JE, re, aCk, rf, JF, aCl, rg, aCm, rh, JG, ri, aCn, rj int32
	var JH, aCo, ca, aCp, rk, rl, aCq, rm, JI, JJ, d5, aCr, rn, ro, JK, aCs int32
	var aCt, aCu, aCv, aCw, aCx, aCy, aCz, aCA, aCB, JL, aCC, JM, aCD, JN, aCE, rp int32
	var aCF, JO, aCG, JP, aCH, aCI, aCJ, aCK, aCL, JQ, aCM, aCN, aCO, aCP, aCQ, aCR int32
	var aCS, aCT, JR, aCU, aCV, aCW, aCX, JS, aCY, JT, aCZ, kX, aC0, aC1, aC2, hC int32
	var a0, aC3, aC4, JU, aC5, rq, aC6, aC7, JV, aC8, JW, kY, aC9, JX, aDa, aDb int32
	var JY, aDc, aDd, kZ, rr, JZ, aDe, fC, aDf, aDg, aDh, aDi, J0, aDj, aDk, aDl int32
	var aDm, J1, k0, k1, aDn, aDo, J2, J3, hD, J4, k2, rs, rt, aDp, aDq, aDr int32
	var ru, aDs, aDt, k3, aDu, aDv, J5, aDw, rv, aDx, k4, aDy, J6, aDz, rw, aDA int32
	var aDB, J7, aDC, aDD, aDE, aDF, aDG, aa, J8, aDH, aDI, J9, k5, rx, aDJ, aDK int32
	var aDL, aDM, Ka, aDN, cb, ry, Kb, Kc, aDO, aDP, aDQ, aDR, aDS, Kd, aDT, aDU int32
	var Ke, Kf, Kg, aDV, Kh, aDW, Ki, Kj, Kk, aDX, Kl, hE, Km, Kn, Ko, rz int32
	var Kp, Kq, k6, rA, rB, Kr, aDY, Ks, Kt, rC, Ku, Kv, rD, Kw, rE, Kx int32
	var aDZ, rF, Ky, Kz, hF, aD0, aD1, aD2, rG, aD3, rH, cc, aD4, KA, aD5, KB int32
	var KC, aD6, KD, aD7, KE, KF, KG, aD8, aD9, KH, aEa, KI, KJ, hG, KK, KL int32
	var KM, rI, KN, KO, k7, rJ, rK, KP, aEb, KQ, KR, rL, KS, KT, rM, KU int32
	var rN, KV, aEc, rO, KW, KX, hH, aEd, aEe, aEf, rP, aEg, KY, fD, aEh, aEi int32
	var KZ, hI, K0, K1, K2, K3, rQ, rR, rS, rT, K4, aEj, K5, K6, rU, K7 int32
	var K8, K9, rV, rW, La, aEk, rX, Lb, Lc, hJ, Ld, Le, aEl, Lf, k8, rY int32
	var rZ, r0, r1, r2, Lg, r3, aEm, r4, r5, k9, aEn, Lh, r6, aEo, r7, aEp int32
	var aEq, Li, fE, aEr, aEs, Lj, hK, Lk, Ll, Lm, Ln, r8, r9, sa, sb, Lo int32
	var aEt, Lp, Lq, sc, Lr, Ls, Lt, sd, se, Lu, aEu, sf, Lv, Lw, hL, Lx int32
	var Ly, aEv, Lz, la, sg, sh, si, sj, sk, LA, sl, aEw, sm, sn, lb, aEx int32
	var LB, so, aEy, sp, aEz, aEA, LC, aEB, aEC, LD, LE, aED, aEE, aEF, LF, aEG int32
	var aEH, sq, aEI, LG, aEJ, aEK, aEL, aEM, aEN, sr, LH, LI, aEO, aEP, aEQ, LJ int32
	var ss, aER, LK, aES, aET, st, aEU, LL, LM, aEV, aEW, aEX, LN, aEY, su, aEZ int32
	var LO, aE0, LP, sv, LQ, aE1, aE2, aE3, LR, LS, aE4, aE5, LT, aE6, LU, aE7 int32
	var aE8, aE9, aFa, sw, LV, LW, aFb, LX, sx, aFc, aFd, aFe, aFf, aFg, LY, aFh int32
	var aFi, aFj, LZ, sy, L0, hM, lc, aFk, sz, aFl, aFm, aFn, aFo, aFp, aFq, aFr int32
	var aFs, aFt, L5, aFu, aFv, L7, Ma, Mb, Mc, Md, Me, aFw, aFx, aFy, Mf, sA int32
	var aFz, sB, aFA, Mg, aFB, aFC, sC, Mh, aFD, aFE, aFF, sD, Mi, aFG, aFH, sE int32
	var db, aFI, hN, sF, aFJ, aFK, aFL, Mj, aFM, fF, Mk, aFN, aFO, aFP, aFQ, aFR int32
	var aFS, bn, sG, aFT, Ml, aFU, Mm, sH, aFV, aFW, Mn, Mo, aFX, aFY, Mp, aFZ int32
	var Mq, Mr, aF0, aF1, Ms, aF2, ld, aF3, aF4, sI, sJ, aF5, aF6, aF7, aF8, sK int32
	var Mt, aF9, aGa, aGb, sL, Mu, aGc, aGd, Mv, aGe, aGf, sM, dc, aGg, hO, sN int32
	var aGh, aGi, aGj, Mw, aGk, fG, Mx, aGl, aGm, aGn, aGo, aGp, aGq, bo, sO, aGr int32
	var My, aGs, Mz, sP, aGt, aGu, MA, MB, aGv, aGw, MC, aGx, MD, ME, aGy, aGz int32
	var MF, aGA, le, aGB, aGC, sQ, sR, aGD, aGE, aGF, aGG, sS, MG, aGH, aGI, aGJ int32
	var sT, MH, aGK, aGL, MI, aGM, aGN, aGO, aGP, hP, sU, aGQ, aGR, aGS, MJ, aGT int32
	var fH, MK, aGU, aGV, aGW, aGX, aGY, aGZ, bp, sV, aG0, ML, aG1, MM, sW, aG2 int32
	var aG3, MN, MO, aG4, aG5, MP, aG6, MQ, MR, aG7, aG8, MS, aG9, lf, aHa, sX int32
	var aHb, aHc, aHd, aHe, MT, aHf, MU, aHg, aHh, MV, aHi, aHj, lg, aHk, aHl, MW int32
	var aHm, aHn, aHo, aHp, aHq, aHr, hQ, sY, aHs, aHt, aHu, MX, aHv, fI, MY, aHw int32
	var aHx, aHy, aHz, aHA, aHB, bq, sZ, aHC, MZ, aHD, M0, s0, aHE, aHF, M1, M2 int32
	var aHG, aHH, M3, aHI, M4, M5, aHJ, aHK, M6, aHL, lh, aHM, s1, aHN, aHO, aHP int32
	var aHQ, M7, aHR, M8, aHS, aHT, M9, aHU, aHV, s2, s3, Na, aHW, d6, s4, s5 int32
	var Nb, aHX, aHY, aHZ, aH0, cd, s6, s7, aH1, bC, aH2, Nc, aH3, s8, Nd, s9 int32
	var aH4, fJ, fK, aH5, d7, li, aH6, Ne, Nf, ta, aH7, Ng, Nh, aH8, Ni, Nj int32
	var tb, aH9, Nk, Nl, tc, lj, Nm, td, Nn, te, aIa, fL, aIb, aIc, tf, No int32
	var tg, aId, fM, fN, aIe, d8, lk, aIf, Np, Nq, th, aIg, Nr, Ns, aIh, Nt int32
	var Nu, ti, aIi, Nv, Nw, tj, ll, Nx, Ny, Nz, aIj, hR, aIk, aIl, aIm, aIn int32
	var NA, NB, aIo, aIp, tk, hS, aIq, NC, aIr, tl, ND, aIs, aIt, aIu, tm, NE int32
	var aIv, aIw, aIx, aIy, NF, aIz, aIA, NG, aIB, NH, NI, aIC, aID, aIE, NJ, tn int32
	var hT, NK, NL, NM, aIF, d9, to, tp, NN, aIG, aIH, aII, aIJ, ce, aIK, NO int32
	var aIL, aIM, NP, aIN, NQ, NR, aIO, aIP, aIQ, tq, aIR, NS, aIS, NT, tr, NU int32
	var aIT, lm, aIU, an, aIV, ln, aIW, NV, ea, aIX, NW, aIY, aIZ, ts, NX, NY int32
	var aI0, aI1, aI2, eb, aI3, aI4, NZ, N0, N1, aI5, aI6, aI7, N2, N3, N4, tt int32
	var aI8, aI9, N5, N6, N7, aJa, aJb, tu, N8, N9, aJc, aJd, aJe, aJf, Oa, hU int32
	var a1, aJg, aJh, aJi, Ob, aJj, Oc, hV, hW, tv, aJk, aJl, aJm, aJn, Od, tw int32
	var aJo, aJp, Oe, aJq, aJr, aJs, aJt, tx, Of, aJu, ty, aJv, aJw, aJx, Og, aJy int32
	var aJz, aJA, aJB, aJC, aJD, Oh, lo, Oi, tz, tA, aJE, Oj, Ok, Ol, Om, On int32
	var aJF, aJG, tB, Oo, Op, aJH, aJI, aJJ, Oq, Or, aJK, lp, aJL, aJM, aJN, hX int32
	var a2, aJO, aJP, Os, aJQ, tC, aJR, aJS, Ot, aJT, Ou, lq, aJU, Ov, aJV, aJW int32
	var Ow, aJX, aJY, Ox, aJZ, aJ0, aJ1, aJ2, aJ3, aJ4, aJ5, Oy, aJ6, aJ7, aJ8, tD int32
	var Oz, tE, aJ9, aKa, tF, aKb, aKc, aKd, OA, aKe, aKf, tG, aKg, aKh, OB, aKi int32
	var aKj, aKk, aKl, aKm, aKn, aKo, aKp, OC, aKq, aKr, tH, OD, OE, aKs, aKt, lr int32
	var tI, OF, OG, aKu, aKv, OH, OI, OJ, OK, aKw, aKx, OL, aKy, OM, ON, OO int32
	var tJ, aKz, OP, aKA, aKB, tK, aKC, OQ, OR, OS, tL, aKD, OT, aKE, aKF, OU int32
	var aKG, OV, aKH, aKI, aKJ, aKK, aKL, aKM, aKN, OW, aKO, aKP, tM, OX, aKQ, OY int32
	var tN, OZ, aKR, O0, O1, O2, O3, O4, aKS, aKT, aKU, tO, aKV, O5, aKW, aKX int32
	var O6, tP, O7, aKY, O8, O9, Pa, aKZ, aK0, aK1, aK2, br, ls, aK3, Pb, aK4 int32
	var Pc, tQ, tR, aK5, aK6, lt, aK7, Pd, bD, Pe, aK8, aK9, aLa, aLb, aLc, aLd int32
	var Pf, Pg, aLe, aLf, Ph, hY, aLg, lu, aLh, aLi, Pi, Pj, aLj, aLk, aLl, aLm int32
	var aLn, Pk, aLo, aLp, aLq, aLr, aLs, aLt, Pl, hZ, aLu, lv, aLv, aLw, Pm, Pn int32
	var aLx, aLy, aLz, aLA, aLB, Po, aLC, aLD, aLE, aLF, aLG, aLH, Pp, h0, aLI, lw int32
	var aLJ, aLK, Pq, Pr, aLL, aLM, aLN, aLO, aLP, Ps, aLQ, aLR, aLS, aLT, aLU, aLV int32
	var Pt, aLW, Pu, Pv, aLX, aLY, Pw, aLZ, Px, Py, aL0, aL1, Pz, h1, fO, PA int32
	var aL2, aL3, PB, aL4, PC, PD, aL5, PE, PF, aL6, h2, h3, PG, fP, aL7, aL8 int32
	var aL9, aMa, aMb, tS, PH, aMc, tT, PI, tU, tV, tW, PJ, PK, PL, PM, aT int32
	var tX, PN, PO, aMd, aMe, PP, h4, fQ, PQ, aMf, aMg, PR, aMh, PS, PT, aMi int32
	var PU, PV, aMj, h5, h6, PW, fR, aMk, aMl, aMm, aMn, aMo, tY, PX, aMp, tZ int32
	var PY, t0, t1, t2, PZ, P0, P1, P2, aU, t3, P3, P4, aMq, aMr, aMs, P5 int32
	var h7, aMt, t4, h8, P6, aMu, aMv, aMw, P7, h9, aMx, t5, ia, P8, aMy, aMz int32
	var P9, Qa, aMA, t6, Qb, aMB, aMC, aMD, t7, Qc, aME, aMF, Qd, aMG, aMH, t8 int32
	var a3, ba, aMI, aMJ, aMK, lx, ly, aML, Qe, ib, aMM, Qf, ic, aMN, Qg, id int32
	var aMO, Qh, ie, t9, ua, cf, Qi, Qj, Qk, ub, uc, aMP, aMQ, Ql, ud, Qm int32
	var Qn, ue, uf, aMR, aMS, Qo, Qp, Qq, Qr, ug, uh, aMT, aMU, Qs, Qt, Qu int32
	var Qv, ui, uj, aMV, aMW, Qw, Qx, Qy, ig, aMX, aMY, uk, aMZ, ul, aM0, aM1 int32
	var um, aM2, lz, un, a4, bb, aM3, aM4, aM5, lA, lB, aM6, Qz, ih, aM7, QA int32
	var ii, aM8, QB, ij, aM9, QC, ik, uo, up, cg, QD, QE, QF, uq, ur, aNa int32
	var aNb, QG, us, QH, QI, ut, uu, aNc, aNd, QJ, QK, QL, QM, uv, uw, aNe int32
	var aNf, QN, QO, QP, QQ, ux, uy, aNg, aNh, QR, QS, QT, il, aNi, aNj, uz int32
	var aNk, uA, aNl, aNm, uB, aNn, lC, uC, a5, bc, aNo, aNp, aNq, lD, lE, aNr int32
	var QU, im, aNs, QV, in, aNt, QW, io, aNu, QX, ip, uD, uE, ch, QY, QZ int32
	var Q0, uF, uG, aNv, aNw, Q1, uH, Q2, Q3, uI, uJ, aNx, aNy, Q4, Q5, Q6 int32
	var Q7, uK, uL, aNz, aNA, Q8, Q9, Ra, Rb, uM, uN, aNB, aNC, Rc, Rd, Re int32
	var iq, aND, aNE, uO, aNF, uP, aNG, aNH, uQ, aNI, lF, uR, a6, bd, aNJ, aNK int32
	var aNL, lG, lH, aNM, Rf, ir, aNN, Rg, is, aNO, Rh, it, aNP, Ri, iu, uS int32
	var uT, ci, Rj, Rk, Rl, uU, uV, aNQ, aNR, Rm, uW, Rn, Ro, uX, uY, aNS int32
	var aNT, Rp, Rq, Rr, Rs, uZ, u0, aNU, aNV, Rt, Ru, Rv, Rw, u1, u2, aNW int32
	var aNX, Rx, Ry, Rz, iv, aNY, aNZ, u3, aN0, u4, aN1, aN2, u5, aN3, lI, RA int32
	var fS, aN4, iw, aN5, aN6, aH, RB, RC, aN7, RD, RE, RF, RG, RH, aN8, aN9 int32
	var aOa, lJ, aOb, aOc, aOd, aOe, RI, aOf, RJ, aOg, aOh, RK, fT, aOi, ix, aOj int32
	var aOk, aI, RL, RM, aOl, RN, RO, RP, RQ, RR, aOm, aOn, aOo, lK, aOp, aOq int32
	var aOr, aOs, RS, aOt, RT, aOu, aOv, RU, cj, aOw, aOx, u6, ec, aOy, aOz, u7 int32
	var aOA, iy, u8, RV, RW, RX, RY, u9, RZ, R0, R1, aOB, iz, va, R2, R3 int32
	var R4, R5, vb, R6, vc, vd, aOC, R7, aOD, aOE, R8, a7, aJ, R9, Sa, Sb int32
	var Sc, aOF, Sd, aOG, Se, aOH, at, aOI, aOJ, aOK, aOL, aOM, aON, aOO, aOP, Sf int32
	var aOQ, Sg, aOR, aOS, aOT, aOU, aOV, aOW, aOX, aOY, aOZ, aO0, aO1, aO2, bs, Sh int32
	var aO3, au, aO4, aO5, aO6, aO7, aO8, aO9, aPa, aPb, Si, aPc, Sj, aPd, aPe, aPf int32
	var aPg, aPh, aPi, aPj, aPk, aPl, aPm, aPn, aPo, ck, ve, Sk, Sl, Sm, aPp, aPq int32
	var aPr, Sn, aPs, aPt, aPu, aPv, So, aPw, aPx, vf, aPy, aPz, vg, Sp, aPA, Sq int32
	var lL, aPB, Sr, lM, lN, aPC, aPD, ed, Ss, St, aPE, aPF, vh, Su, aPG, vi int32
	var Sv, vj, Sw, vk, Sx, Sy, Sz, SA, aPH, iA, aPI, vl, iB, aPJ, vm, SB int32
	var SC, aPK, SD, SE, aPL, aPM, aPN, dd, SF, aPO, fU, aPP, aPQ, aPR, aPS, aPT int32
	var SG, aPU, aPV, aPW, aPX, aPY, aPZ, SH, lO, aP0, aP1, vn, aP2, SI, aP3, vo int32
	var SJ, aP4, lP, aP5, SK, lQ, SL, lR, aP6, aP7, ee, SM, SN, aP8, aP9, vp int32
	var SO, aQa, vq, SP, vr, SQ, vs, SR, SS, ST, SU, aQb, iC, aQc, vt, iD int32
	var aQd, vu, SV, SW, aQe, SX, SY, aQf, aQg, aQh, de, SZ, aQi, fV, aQj, aQk int32
	var aQl, aQm, aQn, aQo, aQp, aQq, aQr, S0, aQs, aQt, S1, lS, aQu, aQv, vv, aQw int32
	var S2, aQx, vw, S3, aQy, S4, aQz, aQA, aQB, aQC, aQD, aQE, aQF, aQG, aQH, S5 int32
	var aQI, aQJ, S6, lT, aQK, aQL, vx, aQM, S7, aQN, vy, S8, aQO, S9, aQP, aQQ int32
	var aQR, aQS, aQT, aQU, aQV, aQW, aQX, Ta, aQY, aQZ, Tb, lU, Tc, Td, aQ0, aQ1 int32
	var aQ2, vz, aQ3, Te, aQ4, vA, iE, Tf, aQ5, Tg, aQ6, aQ7, aQ8, aQ9, aRa, Th int32
	var aRb, aRc, aRd, aRe, aRf, aRg, Ti, lV, aRh, aRi, vB, aRj, Tj, aRk, vC, Tk int32
	var aRl, Tl, aRm, aRn, aRo, aRp, aRq, aRr, aRs, aRt, aRu, Tm, aRv, aRw, bE, Tn int32
	var aRx, aRy, iF, vD, aRz, aRA, aRB, To, aRC, fW, Tp, aRD, aRE, aRF, aRG, aRH int32
	var aRI, bt, vE, aRJ, Tq, aRK, Tr, vF, aRL, aRM, Ts, Tt, aRN, aRO, Tu, aRP int32
	var Tv, Tw, aRQ, aRR, Tx, aRS, lW, aRT, aRU, vG, vH, aRV, aRW, aRX, df, dg int32
	var Ty, Tz, aRY, aRZ, aR0, iG, aR1, aR2, TA, aR3, aR4, aR5, vI, aR6, aR7, aR8 int32
	var aR9, TB, aSa, aSb, aSc, ef, aSd, aSe, vJ, vK, aSf, aSg, TC, TD, iH, aSh int32
	var vL, iI, aSi, vM, TE, TF, aSj, TG, TH, aSk, aSl, aSm, dh, TI, aSn, TJ int32
	var iJ, TK, vN, lX, TL, aSo, vO, TM, aSp, vP, TN, eg, aSq, aSr, TO, aSs int32
	var aSt, aSu, aSv, vQ, TP, aSw, aSx, aSy, lY, aSz, vR, TQ, aSA, aSB, aSC, vS int32
	var aSD, TR, aSE, TS, vT, TT, aSF, TU, TV, aSG, aSH, aSI, TW, TX, aSJ, aSK int32
	var aSL, vU, TY, TZ, aSM, aSN, T1, T2, aSO, T3, vV, T4, aSP, aSQ, aSR, aSS int32
	var aST, T5, aSU, aSV, aSW, T6, T7, T8, aSX, aSY, aSZ, aS0, aS1, T9, aS2, aS3 int32
	var aS4, aS5, vW, aS6, vX, aS7, bF, aS8, Ua, aS9, vY, Ub, vZ, aTa, fX, fY int32
	var aTb, eh, lZ, aTc, Uc, Ud, v0, aTd, Ue, Uf, aTe, Ug, Uh, v1, aTf, Ui int32
	var Uj, v2, l2, Uk, v3, Ul, v4, aTg, fZ, aTh, aTi, v5, Um, v6, aTj, f0 int32
	var f1, aTk, ei, l3, aTl, Un, Uo, v7, aTm, Up, Uq, aTn, Ur, Us, v8, aTo int32
	var Ut, Uu, v9, l4, Uv, l5, aTp, iK, Uw, Ux, aTq, aTr, Uy, aTs, aTt, aTu int32
	var aTv, aTw, aTx, Uz, aTy, aTz, UA, aTA, aTB, aTC, UB, aTD, UC, aTE, aTF, UD int32
	var aTG, aTH, aTI, UE, aTJ, aTK, UF, UG, aTL, aTM, aTN, UH, aTO, aTP, UI, aTQ int32
	var aTR, aTS, aTT, UJ, aTU, aTV, UK, UL, aTW, aTX, aTY, aV, l6, wa, aK, aTZ int32
	var aT0, UM, UN, aT1, aT2, aT3, aT4, aT5, aT6, UO, aT7, aT8, UP, UQ, wb, aT9 int32
	var aUa, aUb, aUc, aUd, aUe, aUf, UR, aUg, aUh, wc, aUi, aUj, aUk, di, aUl, aUm int32
	var aUn, aUo, US, UT, aUp, aUq, aUr, UU, UV, aUs, aUt, aUu, UW, UX, aUv, wd int32
	var iL, we, aUw, l7, wf, UY, UZ, l8, U0, aUx, aUy, aUz, U1, aUA, wg, aUB int32
	var U2, aUC, U3, wh, U4, aUD, aUE, U5, U6, aUF, aUG, U7, wi, aUH, wj, aUI int32
	var U8, aUJ, U9, wk, Va, aUK, Vb, wl, aUL, aUM, aUN, aUO, l9, aUP, aUQ, aUR int32
	var aUS, aUT, Vc, Vd, aUU, aUV, Ve, aUW, aUX, Vf, aUY, Vg, aUZ, aU0, Vh, aU1 int32
	var Vi, aU2, wm, aU3, Vj, aU4, Vk, wn, Vl, aU5, aU6, Vm, Vn, aU7, aU8, aU9 int32
	var wo, aVa, Vo, aVb, aVc, Vp, wp, Vq, aVd, aVe, aVf, aVg, aVh, aVi, Vr, aVj int32
	var aVk, Vs, aVl, aVm, aVn, Vt, Vu, Vv, aVo, aVp, aVq, aVr, wq, Vw, Vx, aVs int32
	var Vy, Vz, wr, VA, aVt, aVu, iM, aVv, ma, VB, aVw, aVx, aVy, VC, VD, aVz int32
	var aVA, aVB, aVC, VE, VF, VG, aVD, aVE, aVF, aVG, ws, VH, VI, aVH, wt, VJ int32
	var wu, VK, aVI, aVJ, wv, aVK, mb, VL, VM, aVL, aVM, aVN, VN, VO, aVO, aVP int32
	var aVQ, aVR, VP, VQ, aVS, aVT, aVU, VR, aL, bG, VS, VT, ww, VU, ej, iN int32
	var aVV, iO, aVW, VV, aVX, aVY, aVZ, VW, VX, aV0, ek, mc, VY, aV1, aV2, wx int32
	var aV3, wy, wz, iP, aV4, wA, iQ, aV5, wB, VZ, aV6, V0, V1, aV7, aV8, V2 int32
	var aV9, aWa, aWb, dj, aWc, iR, V3, wC, wD, md, me, aWd, aWe, aWf, V4, aWg int32
	var V5, V6, V7, aWh, aWi, V8, V9, aWj, aWk, aWl, aWm, Wa, Wb, aWn, aWo, aWp int32
	var wE, aWq, f2, iS, aWr, el, mf, aWs, Wc, Wd, wF, aWt, We, Wf, aWu, Wg int32
	var Wh, wG, aWv, Wi, Wj, em, Wk, aWw, aWx, aWy, Wl, aWz, Wm, aWA, Wn, aWB int32
	var aWC, aWD, Wo, aWE, aWF, aWG, wH, aWH, bH, aWI, Wp, aWJ, wI, Wq, wJ, aWK int32
	var f3, f4, aWL, en, mg, aWM, Wr, Ws, wK, aWN, Wt, Wu, aWO, Wv, Ww, wL int32
	var aWP, Wx, Wy, wM, mh, Wz, wN, WA, wO, aWQ, f5, aWR, aWS, wP, WB, wQ int32
	var aWT, f6, f7, aWU, eo, mi, aWV, WC, WD, wR, aWW, WE, WF, aWX, WG, WH int32
	var wS, aWY, WI, WJ, wT, mj, WK, WL, WM, aWZ, iT, aW0, aW1, aW2, aW3, WN int32
	var WO, aW4, aW5, aW6, aW7, aW8, aW9, aXa, aXb, aXc, aXd, aXe, mk, aXf, WP, WQ int32
	var wU, wV, ml, mm, aXg, aXh, aXi, WR, aXj, WS, WT, WU, aXk, aXl, WV, WW int32
	var aXm, aXn, aXo, aXp, WX, WY, aXq, aXr, aXs, wW, aXt, f8, iU, aXu, ep, mn int32
	var aXv, WZ, W0, wX, aXw, W1, W2, aXx, W3, W4, wY, aXy, W5, W6, eq, W7 int32
	var aXz, aXA, aXB, W8, aXC, W9, aXD, Xa, aXE, aXF, aXG, Xb, aXH, aXI, aXJ, wZ int32
	var aXK, bI, aXL, Xc, aXM, w0, Xd, w1, aXN, f9, ga, aXO, er, mo, aXP, Xe int32
	var Xf, w2, aXQ, Xg, Xh, aXR, Xi, Xj, w3, aXS, Xk, Xl, w4, mp, Xm, w5 int32
	var Xn, w6, aXT, gb, aXU, aXV, w7, Xo, w8, aXW, gc, gd, aXX, es, mq, aXY int32
	var Xp, Xq, w9, aXZ, Xr, Xs, aX0, Xt, Xu, xa, aX1, Xv, Xw, xb, mr, Xx int32
	var Xy, Xz, iV, aX2, aX3, aX4, aX5, aX6, XA, XB, aX7, aX8, aX9, aYa, aYb, aYc int32
	var aYd, aYe, aYf, aYg, aYh, aYi, aYj, aYk, XC, aYl, aYm, aYn, aYo, xc, dk, iW int32
	var XD, aYp, ge, XE, XF, xd, xe, ms, mt, aYq, aYr, aYs, XG, aYt, XH, XI int32
	var XJ, aYu, aYv, XK, XL, aYw, aYx, aYy, aYz, XM, XN, aYA, aYB, aYC, xf, aYD int32
	var gf, iX, aYE, et, mu, aYF, XO, XP, xg, aYG, XQ, XR, aYH, XS, XT, xh int32
	var aYI, XU, XV, eu, XW, aYJ, aYK, aYL, XX, aYM, XY, aYN, XZ, aYO, aYP, aYQ int32
	var X0, aYR, aYS, aYT, xi, aYU, bJ, aYV, X1, aYW, xj, X2, xk, aYX, gg, gh int32
	var aYY, ev, mv, aYZ, X3, X4, xl, aY0, X5, X6, aY1, X7, X8, xm, aY2, X9 int32
	var Ya, xn, mw, Yb, xo, Yc, xp, aY3, gi, aY4, aY5, xq, Yd, xr, aY6, gj int32
	var gk, aY7, ew, mx, aY8, Ye, Yf, xs, aY9, Yg, Yh, aZa, Yi, Yj, xt, aZb int32
	var Yk, Yl, xu, my, Ym, Yn, Yo, iY, aZc, aZd, aZe, aZf, aZg, Yp, Yq, aZh int32
	var aZi, aZj, aZk, aZl, aZm, aZn, aZo, aZp, aZq, aZr, aZs, Yr, aZt, aZu, xv, mz int32
	var aZv, xw, aZw, xx, xy, aZx, bK, aZy, Ys, aZz, xz, Yt, xA, aZA, gl, gm int32
	var aZB, ex, mA, aZC, Yu, Yv, xB, aZD, Yw, Yx, aZE, Yy, Yz, xC, aZF, YA int32
	var YB, xD, mB, YC, xE, YD, xF, aZG, gn, aZH, aZI, xG, YE, xH, aZJ, gp int32
	var gq, aZK, ey, mC, aZL, YF, YG, xI, aZM, YH, YI, aZN, YJ, YK, xJ, aZO int32
	var YL, YM, xK, mD, YN, YO, YP, aZP, iZ, xL, aZQ, aZR, aZS, aZT, aZU, aZV int32
	var YQ, YR, aZW, aZX, aZY, aZZ, aZ0, aZ1, YS, aZ2, aZ3, mE, YT, aZ4, xM, aZ5 int32
	var xN, xO, aZ6, bL, aZ7, YU, aZ8, xP, YV, xQ, aZ9, gr, gs, a0a, ez, mF int32
	var a0b, YW, YX, xR, a0c, YY, YZ, a0d, Y0, Y1, xS, a0e, Y2, Y3, xT, mG int32
	var Y4, xU, Y5, xV, a0f, gt, a0g, a0h, xW, Y6, xX, a0i, gu, gv, a0j, eA int32
	var mH, a0k, Y7, Y8, xY, a0l, Y9, Za, a0m, Zb, Zc, xZ, a0n, Zd, Ze, x0 int32
	var mI, Zf, Zg, Zh, a0o, i0, x1, Zi, a0p, a0q, a0r, a0s, a0t, a0u, Zj, Zk int32
	var a0v, a0w, a0x, a0y, a0z, a0A, Zl, a0B, a0C, a0D, x2, a0E, a0F, a0G, x3, Zm int32
	var a0H, a0I, a0J, a0K, Zn, a0L, x4, a0M, a0N, Zo, a0O, a0P, a0Q, a0R, a0S, a0T int32
	var Zp, a0U, a0V, Zq, Zr, a0W, x5, a0X, Zs, x6, a0Y, Zt, a0Z, a00, x7, Zu int32
	var a01, Zv, Zw, eB, Zx, a02, x8, Zy, Zz, ZA, a03, ZB, a04, a05, a06, a07 int32
	var a08, a09, a1a, ZC, a1b, a1c, ZD, ZE, a1d, x9, a1e, ZF, ya, a1f, ZG, a1g int32
	var a1h, yb, ZH, a1i, ZI, ZJ, ZK, gw, ZL, a1j, eC, gx, ZM, a1k, a1l, yc int32
	var ZN, dl, ZO, a1m, mJ, a1n, a1o, ZP, yd, a1p, a1q, ZQ, a1r, a1s, a1t, ZR int32
	var a1u, a1v, ye, ZS, a1w, a1x, ZT, a1y, a1z, a1A, a1B, aQ, yf, a1C, a1D, a1E int32
	var mK, a1F, a1G, ZU, a1H, a1I, ZV, yg, ZW, a1J, a1K, ZX, a1L, a1M, ZY, a1N int32
	var yh, a1O, a1P, a1Q, a1R, yi, yj, yk, yl, a1S, ZZ, a1T, Z0, a1U, a1V, a1W int32
	var a1X, mL, a1Y, a1Z, a10, gy, Z1, a11, a12, a13, a14, a15, a16, mM, a17, Z2 int32
	var a18, a19, a2a, Z3, a2b, ym, Z4, Z5, a2c, a2d, a2e, Z6, a2f, a2g, a2h, a2i int32
	var mN, mO, a2j, a2k, a2l, a2m, a2n, aC, aq, a2o, a2p, a2q, a2r, a2s, gz, a2t int32
	var yn, a2u, yo, a2v, a2w, a2x, a2y, Z7, mP, yp, a2z, a2A, eD, a2B, a2C, a2D int32
	var a2E, a2F, a2G, Z8, Z9, yq, a2H, a2I, aaa, mQ, a2J, a2K, mR, yr, ys, yt int32
	var a2L, a2M, yu, a2N, a2O, a2P, a2Q, a2R, a2S, aab, aac, yv, a2T, a2U, aad, aae int32
	var mS, a2V, a2W, mT, yw, yx, yy, a2X, a2Y, yz, a2Z, eE, aaf, a20, mU, aag int32
	var aah, aai, aaj, aak, cl, aal, aam, yA, aan, aao, yB, aap, aaq, aar, a21, a22 int32
	var aas, a23, aD, yC, a24, mV, a25, a26, a27, a28, a29, a3a, aat, a3b, a3c, a3d int32
	var mW, aau, aav, cm, aaw, aax, yD, aay, yE, aaz, aaA, a3e, yF, a3f, aaB, a3g int32
	var a3h, a3i, a3j, aaC, eF, aaD, a3k, a3l, aaE, cn, a3m, mX, aaF, a3n, a3o, a3p int32
	var a3q, a3r, a3s, aaG, a3t, a3u, a3v, a3w, a3x, a3y, a3z, a3A, a3B, a3C, a3D, mY int32
	var a3E, a3F, aaH, a3G, a3H, mZ, m0, yG, a3I, a3J, a3K, a3L, yH, a3M, aaI, a3N int32
	var gA, eG, aaJ, yI, m1, a3O, a3P, a3Q, a3R, a3S, m2, a3T, a3U, a3V, a3W, a3X int32
	var a3Y, co, aaK, a3Z, aaL, aaM, aaN, a30, aaO, a31, aaP, aaQ, a32, a33, aaR, i1 int32
	var aaS, aaT, aaU, aaV, yJ, yK, yL, yM, aaW, a34, aaX, aaY, yN, aaZ, aa0, aa1 int32
	var yO, yP, aa2, a35, yQ, aa3, aa4, i2, aa5, aa6, a36, aa7, m3, yR, yS, yT int32
	var yU, yV, aa8, yW, a37, yX, yY, m4, a38, aa9, yZ, a39, a4a, a4b, a4c, aba int32
	var a4d, abb, a4e, a4f, a4g, abc, a4h, a4i, abd, abe, abf, a4j, abg, a4k, m5, abh int32
	var abi, a4l, a4m, abj, abk, a4n, abl, a4o, abm, a4p, a4q, a4r, a4s, a4t, a4u, a4v int32
	var y0, abn, abo, a4w, abp, y1, abq, a4x, a4y, m6, a4z, al, a4A, a4B, a4C, abr int32
	var y2, y3, a4D, a4E, abs, a4F, abt, y4, abu, abv, a4G, abw, abx, aby, a4H, a4I int32
	var abz, a4J, a4K, a4L, a4M, abA, a4N, abB, abC, abD, a4O, a4P, a4Q, y5, abE, abF int32
	var a4R, abG, y6, abH, a4S, a4T, y7, a4U, m7, a4V, am, a4W, a4X, a4Y, abI, y8 int32
	var y9, a4Z, a40, abJ, a41, abK, za, abL, abM, a42, abN, abO, abP, a43, a44, abQ int32
	var a45, a46, a47, a48, abR, a49, abS, abT, a5a, a5b, abU, abV, a5c, abW, a5d, a5e int32
	var abX, a5f, ai, abY, a5g, a5h, zb, abZ, a5i, ab0, zc, ab1, a5j, a5k, a5l, ab2 int32
	var ab3, ab4, ab5, a5m, a5n, a5o, a5p, a5q, a5r, a5s, a5t, ab6, a5u, a5v, a5w, zd int32
	var a5x, ab7, a5y, ab8, ze, ab9, a5z, a5A, aca, acb, a5B, a5C, m8, a5D, a5E, zf int32
	var a5F, a5G, acc, a5H, acd, a5I, a5J, a5K, a5L, a5M, ace, acf, a5N, a5O, acg, a5P int32
	var ach, a5Q, a5R, aci, acj, a5S, a5T, ack, a5U, a5V, acl, a5W, acm, a5X, a5Y, acn int32
	var a5Z, aco, a50, a51, a52, acp, acq, a53, a54, acr, a55, zg, a56, acs, a57, act int32
	var zh, acu, acv, a58, a59, a6a, zi, a6b, av, a6c, a6d, a6e, a6f, a6g, a6h, a6i int32
	var a6j, acw, a6k, acx, a6l, a6m, a6n, a6o, a6p, a6q, a6r, a6s, a6t, a6u, a6v, a6w int32
	var bM, acy, a6x, a6y, acz, a6z, a6A, a6B, a6C, acA, acB, a6D, a6E, acC, a6F, zj int32
	var a6G, acD, a6H, acE, zk, acF, acG, a6I, a6J, a6K, zl, a6L, acH, a6M, acI, zm int32
	var acJ, acK, acL, a6N, a6O, a6P, zn, a6Q, acM, a6R, acN, zo, acO, a6S, acP, a6T int32
	var a6U, a6V, acQ, acR, acS, a6W, a6X, acT, acU, a6Y, a6Z, acV, acW, a60, a61, acX int32
	var acY, a62, a63, acZ, ac0, a64, a65, ac1, ac2, a66, a67, eH, ac3, a68, ac4, ac5 int32
	var ac6, ac7, ac8, a69, a7a, ac9, a7b, a7c, i3, ada, zp, a7d, adb, adc, a7e, zq int32
	var add, a7f, ade, adf, a7g, a7h, dm, a7i, aj, cp, a7j, adg, a7k, a7l, zr, adh int32
	var a7m, a7n, a7o, adi, a7p, adj, a7q, a7r, adk, a7s, zs, a7t, gB, a7u, a7v, adl int32
	var adm, a7w, a7x, adn, ado, adp, a7y, a7z, adq, adr, ads, adt, adu, adv, adw, a7A int32
	var a7B, adx, a7C, zt, a7D, zu, i4, ady, adz, adA, adB, adC, adD, adE, adF, zv int32
	var adG, adH, adI, dn, a7E, a7F, a7G, a7H, a7I, a7J, a7K, adJ, adK, i5, a7L, a7M int32
	var adL, a7N, adM, adN, adO, a7O, a7P, adP, a7Q, a7R, adQ, adR, adS, a7S, bN, a7T int32
	var zw, i6, adT, adU, adV, adW, adX, adY, adZ, ad0, zx, ad1, ad2, ad3, do, a7U int32
	var a7V, a7W, a7X, a7Y, a7Z, a70, ad4, ad5, dp, a71, a72, a73, ad6, a74, zy, i7 int32
	var m9, a75, zz, a76, a77, a78, a79, a8a, a8b, a8c, a8d, a8e, a8f, aM, ad7, gC int32
	var ad8, a8g, a8h, ad9, zA, zB, zC, aea, a8i, a8j, a8k, a8l, a8m, aeb, a8n, a8o int32
	var na, a8p, ay, a8q, a8r, zD, a8s, a8t, a8u, zE, aec, a8v, aed, zF, aee, a8w int32
	var nb, a8x, zG, a8y, a8z, a8A, a8B, a8C, a8D, aef, gD, a8E, az, a8F, a8G, zH int32
	var a8H, a8I, a8J, zI, aeg, a8K, aeh, zJ, aei, a8L, nc, a8M, zK, a8N, a8O, a8P int32
	var a8Q, a8R, a8S, a8T, a8U, aej, gE, a8V, aA, a8W, a8X, zL, a8Y, a8Z, a80, zM int32
	var aek, a81, ael, zN, aem, a82, nd, a83, zO, a84, a85, a86, a87, a88, a89, a9a int32
	var a9b, a9c, a9d, aen, a9e, a9f, aeo, a9g, bO, a9h, zP, i8, aep, aeq, aer, aes int32
	var aet, aeu, aev, aew, zQ, aex, aey, aez, dq, a9i, a9j, a9k, a9l, a9m, a9n, a9o int32
	var aeA, aeB, dr, a9p, a9q, a9r, aeC, a9s, zR, i9, ne, a9t, zS, a9u, a9v, a9w int32
	var a9x, a9y, a9z, a9A, a9B, a9C, a9D, aN, aeD, gF, aeE, a9E, a9F, aeF, zT, zU int32
	var zV, aeG, a9G, a9H, a9I, a9J, a9K, aeH, a9L, a9M, aeI, a9N, a9O, a9P, cq, zW int32
	var aeJ, bu, a9Q, aeK, a9R, a9S, a9T, a9U, a9V, a9W, a9X, a9Y, a9Z, a90, a91, aeL int32
	var a92, a93, aeM, a94, a95, aeN, aeO, a96, a97, a98, aeP, aeQ, a99, baa, aeR, bab int32
	var bac, aeS, aeT, aeU, bad, aeV, bae, baf, bag, bah, aeW, bai, baj, aeX, aeY, bak int32
	var bal, bam, aeZ, ban, bao, ae0, bap, ae1, baq, ae2, bar, zX, gG, bas, ja, nf int32
	var bat, zY, bau, bav, baw, bax, bay, baz, baA, baB, baC, baD, gH, jb, ng, baE int32
	var zZ, baF, baG, baH, baI, baJ, baK, baL, baM, baN, baO, z0, baP, jc, baQ, baR int32
	var baS, baT, baU, ae3, baV, baW, baX, baY, ae4, baZ, ae5, ba0, ba1, ba2, ba3, ba4 int32
	var ba5, ae6, ba6, ba7, ae7, ba8, ae8, ba9, bba, bbb, ae9, bbc, bbd, bbe, afa, bbf int32
	var bbg, bbh, bbi, bbj, bbk, afb, bbl, bbm, bbn, z1, bbo, afc, bbp, afd, z2, afe int32
	var bbq, z3, bbr, bbs, aff, bbt, bbu, bbv, bbw, bbx, bby, aE, afg, bbz, bbA, bbB int32
	var bbC, bbD, afh, afi, bbE, afj, bbF, bbG, bbH, afk, afl, afm, afn, gI, afo, z4 int32
	var bbI, bbJ, bbK, bbL, bbM, afp, bbN, bbO, bbP, z5, bbQ, bbR, afq, afr, bbS, bbT int32
	var afs, aft, afu, afv, bbU, bbV, bbW, afw, bbX, bbY, ds, bbZ, nh, bb0, bb1, afx int32
	var bb2, bb3, bb4, bb5, ni, bb6, bb7, bb8, bb9, bca, bcb, afy, bcc, bcd, afz, afA int32
	var bce, z6, afB, bcf, bcg, bch, afC, afD, bci, bcj, bck, nj, bcl, bcm, bcn, bco int32
	var z7, afE, bcp, bcq, afF, afG, afH, bcr, bcs, bct, afI, bcu, bcv, afJ, afK, afL int32
	var afM, bcw, bcx, afN, z8, bcy, bv, bcz, bcA, afO, bcB, bcC, bcD, z9, bcE, Aa int32
	var afP, Ab, bcF, Ac, afQ, bcG, bcH, bcI, afR, Ad, bcJ, bcK, afS, afT, bcL, bcM int32
	var Ae, afU, bcN, ar, afV, bcO, bcP, afW, Af, bcQ, bcR, bcS, Ag, gJ, bcT, bcU int32
	var bcV, afX, Ah, bcW, afY, bcX, bcY, bcZ, Ai, bc0, Aj, afZ, Ak, bc1, Al, af0 int32
	var bc2, bc3, bc4, af1, Am, bc5, bc6, bc7, bc8, af2, af3, bc9, bda, bdb, An, af4 int32
	var af5, bdc, nk, bdd, bde, bdf, Ao, bdg, nl, af6, af7, Ap, bdh, af8, bdi, bdj int32
	var af9, bdk, bdl, aga, bdm, bdn, agb, bdo, Aq, agc, agd, bdp, age, Ar, agf, bdq int32
	var agg, bdr, agh, agi, bds, As, bdt, bdu, agj, bdv, bdw, bdx, agk, bdy, bdz, At int32
	var bdA, bdB, bdC, agl, bdD, bdE, agm, agn, bdF, bdG, Au, bdH, aR, bdI, bdJ, Av int32
	var ago, bdK, agp, Aw, agq, bdL, bdM, agr, bdN, ags, bdO, agt, agu, bdP, bdQ, bdR int32
	var Ax, bdS, agv, bdT, bdU, Ay, agw, agx, bdV, bdW, bdX, bdY, Az, agy, agz, agA int32
	var bdZ, bd0, AA, bd1, aS, bd2, bd3, AB, agB, bd4, agC, AC, agD, bd5, bd6, agE int32
	var bd7, agF, bd8, agG, agH, bd9, bea, beb, AD, bec, agI, bed, bee, AE, agJ, agK int32
	var bef, beg, AF, beh, agL, bei, agM, agN, bej, bek, agO, bel, AG, agP, agQ, bem int32
	var agR, AH, agS, ben, agT, beo, agU, bep, beq, ber, bes, bet, agV, agW, beu, agX int32
	var bev, bew, AI, bex, bey, AJ, AK, bez, bP, beA, agY, beB, AL, agZ, AM, beC int32
	var gK, gL, beD, eI, nm, beE, ag0, ag1, AN, beF, ag2, ag3, beG, ag4, ag5, AO int32
	var beH, ag6, ag7, AP, nn, ag8, AQ, ag9, AR, beI, gM, beJ, beK, AS, aha, AT int32
	var beL, gN, gO, beM, eJ, no, beN, ahb, ahc, AU, beO, ahd, ahe, beP, ahf, ahg int32
	var AV, beQ, ahh, ahi, AW, np, ahj, ahk, ahl, jd, beR, beS, ahm, beT, beU, beV int32
	var beW, beX, beY, beZ, ahn, be0, be1, aho, ahp, nq, be2, gP, ahq, be3, ahr, ahs int32
	var AX, aht, be4, je, nr, be5, AY, be6, be7, be8, be9, bfa, bfb, bfc, bfd, bfe int32
	var ahu, bff, ahv, bfg, ahw, AZ, A0, ahx, bfh, bfi, bfj, aO, ns, eK, ahy, A1 int32
	var gQ, ahz, bfk, bfl, ahA, A2, A3, A4, ahB, bfm, bfn, bfo, bfp, bfq, bfr, ahC int32
	var bfs, bft, A5, ak, ahD, bfu, bfv, bfw, ahE, ae, bfx, bfy, ahF, A6, bfz, bfA int32
	var bfB, ahG, bfC, bfD, A7, bfE, ahH, ahI, ahJ, ahK, bfF, bfG, A8, bfH, ahL, ahM int32
	var ahN, ahO, bfI, bfJ, A9, bfK, ahP, ahQ, ahR, Ba, bfL, ahS, ahT, ahU, ahV, bfM int32
	var bfN, nt, bfO, ahW, ahX, ahY, bfP, ahZ, ah0, ah1, ah2, bfQ, bfR, Bb, bfS, ah3 int32
	var ah4, ah5, nu, bfT, ah6, ah7, ah8, bfU, ah9, aia, aib, aic, bfV, bfW, jf, bfX int32
	var aid, aie, aif, bfY, aig, aih, aii, bfZ, aij, aik, ail, aim, bf0, bf1, bQ, ain int32
	var bf2, bf3, bf4, bf5, bf6, aio, bf7, bf8, bf9, bga, aip, aiq, bgb, Bc, bgc, cr int32
	var bgd, bge, gR, bgf, Bd, air, bgg, Be, bgh, Bf, ais, bgi, Bg, ait, aiu, bgj int32
	var bgk, Bh, bgl, bgm, aiv, bgn, bgo, bgp, aiw, aix, bgq, Bi, bgr, cs, bgs, bgt int32
	var gS, bgu, Bj, aiy, bgv, Bk, bgw, Bl, aiz, bgx, Bm, aiA, aiB, bgy, bgz, Bn int32
	var bgA, bgB, aiC, aiD, bgC, bgD, bgE, bgF, aiE, bgG, bgH, bgI, bgJ, bgK, aiF, bgL int32
	var bgM, aiG, aiH, aiI, Bo, bgN, bgO, bgP, ct, aiJ, bgQ, aiK, bgR, bgS, bgT, bgU int32
	var bgV, bgW, a8, Bp, bgX, aiL, bgY, aiM, aiN, bgZ, bg0, aiO, aiP, bg1, bg2, eL int32
	var bR, aiQ, bg3, bg4, bg5, aiR, nv, bg6, Bq, bg7, Br, aiS, bg8, aiT, Bs, bg9 int32
	var Bt, aiU, bha, bhb, aiV, Bu, aiW, bhc, aiX, aiY, bhd, bhe, bhf, bhg, bhh, bhi int32
	var aiZ, bhj, bhk, bhl, Bv, bhm, ai0, bhn, ai1, Bw, ai2, bho, ai3, bhp, bhq, Bx int32
	var ai4, bhr, bhs, ai5, bht, bhu, ai6, bhv, bhw, bhx, bhy, By, bhz, bhA, jg, bhB int32
	var bhC, bhD, bhE, bhF, Bz, bhG, ai7, bhH, bhI, ai8, bhJ, bhK, bhL, bhM, BA, bhN int32
	var bhO, jh, bhP, bhQ, bhR, bhS, bhT, BB, bhU, bhV, bhW, BC, bhX, bhY, BD, bhZ int32
	var bh0, bh1, bh2, BE, bh3, bh4, ji, bh5, bh6, bh7, bh8, bh9, bia, bib, ai9, bic int32
	var bid, aja, bie, bif, BF, big, bih, af, BG, ajb, BH, bii, ajc, ajd, bij, aje int32
	var ajf, nw, bik, bil, bim, bin, bio, bip, biq, bir, BI, bis, bit, jj, biu, biv int32
	var biw, bix, biy, biz, biA, ajg, biB, biC, ajh, biD, biE, biF, BJ, biG, aji, biH int32
	var ajj, BK, ajk, biI, ajl, biJ, biK, ajm, biL, biM, ajn, biN, biO, biP, BL, biQ int32
	var ajo, biR, ajp, BM, ajq, biS, biT, biU, ajr, ajs, biV, biW, biX, ajt, aju, ajv int32
	var biY, biZ, bi0, BN, BO, bi1, bi2, bi3, bi4, bi5, bi6, bi7, bi8, ajw, ajx, BP int32
	var bi9, bja, bjb, bjc, bjd, bje, bjf, bjg, bjh, ajy, bji, bjj, ajz, ajA, BQ, bjk int32
	var bjl, ajB, ajC, bjm, bjn, BR, ajD, jk, bjo, ajE, BS, ajF, BT, bjp, bjq, bjr int32
	var ajG, bjs, ajH, ajI, BU, bjt, bju, gT, bjv, bjw, bjx, ajJ, bjy, ajK, ajL, ajM int32
	var bjz, ajN, bw, bx, bjA, bjB, bjC, gU, bjD, BV, bjE, BW, bjF, bjG, bjH, bjI int32
	var bjJ, bjK, ajO, ajP, BX, bjL, bjM, ajQ, bjN, ajR, ajS, jl, bjO, bjP, bjQ, bjR int32
	var nx, bjS, bjT, ny, BY, BZ, B0, bjU, bjV, B1, bjW, bjX, dt, bjY, ajT, ajU int32
	var ajV, ajW, cu, ajX, ajY, B2, ajZ, B3, aj0, aj1, B4, aW, bjZ, nz, aj2, bj0 int32
	var bj1, bj2, bj3, bj4, bj5, aj3, bj6, bj7, nA, aj4, aj5, bS, aj6, B5, aj7, aj8 int32
	var B6, aj9, aka, bj8, bj9, bka, bkb, B7, bkc, akb, bkd, bke, B8, nB, bkf, bkg int32
	var bkh, jm, bki, bkj, bkk, bkl, bkm, bkn, bko, bkp, bkq, bkr, bks, bkt, bku, bkv int32
	var bkw, bkx, bky, akc, bkz, nC, akd, bkA, bkB, bkC, bkD, B9, ake, gV, bkE, bkF int32
	var akf, jn, akg, akh, aki, akj, Ca, Cb, Cc, Cd, akk, bkG, akl, akm, Ce, akn int32
	var ako, akp, Cf, Cg, akq, bkH, Ch, akr, aks, jo, akt, aku, bkI, akv, nD, Ci int32
	var Cj, Ck, Cl, Cm, akw, Cn, bkJ, Co, Cp, nE, bkK, akx, Cq, aky, bkL, Cr int32
	var Cs, akz, bkM, bkN, bkO, bkP, bkQ, akA, Ct, nF, bkR, bkS, bkT, akB, bkU, bkV int32
	var akC, nG, akD, bkW, bkX, bkY, akE, akF, akG, bkZ, bk0, akH, bk1, bk2, bk3, bk4 int32
	var Cu, akI, bk5, akJ, akK, bk6, akL, bk7, bk8, bk9, akM, bla, du, akN, blb, blc int32
	var akO, akP, bld, ble, blf, blg, akQ, jp, akR, akS, blh, bli, blj, blk, Cv, bll int32
	var akT, blm, akU, Cw, akV, bln, akW, blo, blp, akX, blq, blr, aF, akY, bls, blt int32
	var blu, blv, blw, akZ, ak0, blx, ak1, bly, blz, blA, ak2, ak3, ak4, ak5, gW, ak6 int32
	var Cx, blB, blC, blD, blE, blF, ak7, blG, blH, blI, Cy, blJ, ak8, blK, blL, blM int32
	var ak9, Cz, blN, ala, blO, CA, blP, cv, CB, blQ, blR, blS, blT, blU, alb, jq int32
	var alc, blV, blW, ald, ale, alf, blX, alg, blY, blZ, bl0, alh, ali, alj, CC, bl1 int32
	var bl2, bl3, alk, bl4, bl5, all, nH, jr, alm, js, nI, bl6, CD, bl7, bl8, bl9 int32
	var bma, bmb, bmc, bmd, bme, bmf, bmg, aP, aln, gX, alo, bmh, bmi, alp, CE, CF int32
	var CG, alq, bmj, bmk, bml, bmm, bmn, bmo, alr, bmp, bmq, bmr, als, bms, bmt, bmu int32
	var bmv, alt, bmw, bmx, CH, bmy, alu, bmz, alv, alw, alx, aly, alz, bmA, bmB, alA int32
	var CI, bmC, bmD, alB, bmE, alC, CJ, alD, bmF, alE, nJ, bmG, alF, bmH, bmI, bmJ int32
	var alG, bmK, bmL, alH, alI, bmM, bmN, alJ, bmO, bmP, alK, alL, alM, alN, bmQ, bmR int32
	var bmS, CK, bmT, nK, alO, alP, alQ, dv, bmU, bmV, bmW, bmX, bmY, bmZ, bm0, CL int32
	var alR, alS, alT, alU, alV, alW, CM, alX, alY, bm1, bm2, bm3, alZ, bm4, bm5, bm6 int32
	var al0, bm7, bm8, bm9, bna, eM, gY, bnb, bnc, al1, al2, bnd, bne, al3, bnf, bng int32
	var al4, al5, bnh, bni, bnj, nL, al6, bnk, al7, bnl, jt, bnm, CN, ju, bnn, CO int32
	var al8, al9, bno, ama, amb, bnp, bnq, bnr, dw, bns, bnt, bnu, bnv, jv, bnw, bnx int32
	var amc, bny, bnz, bnA, bnB, bnC, nM, amd, bnD, ame, bnE, jw, bnF, CP, jx, bnG int32
	var CQ, amf, amg, bnH, amh, ami, bnI, bnJ, bnK, dx, bnL, bnM, bnN, bnO, jy, bnP int32
	var bnQ, amj, bnR, bnS, bnT, bnU, bnV, gZ, bnW, bnX, CR, amk, bnY, bnZ, aml, bn0 int32
	var CS, bn1, amm, bn2, amn, CT, amo, amp, bn3, bn4, bn5, bn6, bn7, cw, amq, CU int32
	var bn8, amr, ams, amt, bn9, amu, boa, bob, amv, boc, bod, CV, amw, cx, boe, bof int32
	var cy, amx, amy, amz, amA, amB, amC, amD, amE, amF, amG, amH, bog, boh, boi, boj int32
	var bok, bol, amI, CW, amJ, jz, bom, amK, CX, amL, bon, boo, bop, CY, amM, boq int32
	var bor, bos, bot, bou, amN, bov, bow, box, boy, boz, boA, amO, CZ, amP, jA, boB int32
	var amQ, C0, amR, boC, boD, boE, C1, amS, boF, boG, boH, boI, boJ, amT, boK, boL int32
	var boM, boN, boO, boP, amU, C2, amV, jB, boQ, amW, C3, amX, boR, boS, boT, C4 int32
	var amY, boU, boV, boW, boX, boY, amZ, boZ, bo0, bo1, bo2, bo3, bo4, am0, C5, am1 int32
	var jC, bo5, am2, C6, am3, bo6, bo7, bo8, C7, am4, bo9, bpa, bpb, bpc, bpd, am5 int32
	var bpe, bpf, bpg, bph, bpi, bpj, bpk, bpl, nN, am6, bpm, cz, am7, bpn, C8, am8 int32
	var C9, bpo, am9, bpp, ana, anb, anc, bpq, bpr, bps, bpt, bpu, jD, bpv, bpw, bpx int32
	var bpy, bpz, bpA, nO, bpB, bpC, bpD, bpE, and, ane, be, bpF, anf, Da, bpG, bpH int32
	var ang, bpI, anh, Db, ani, bpJ, bpK, bpL, anj, bpM, Dc, bpN, ank, bpO, anl, bpP int32
	var bpQ, bpR, anm, bpS, ann, ano, nP, bpT, Dd, bpU, bT, bpV, bpW, bpX, De, bpY int32
	var Df, anp, bpZ, anq, bp0, bp1, nQ, jE, Dg, anr, bp2, dy, dz, nR, ans, Dh int32
	var bp3, bp4, bp5, bp6, bp7, bp8, bp9, bqa, bqb, ant, Di, anu, jF, bqc, bqd, bqe int32
	var bqf, Dj, bqg, anv, anw, anx, bqh, anz, dA, anA, anB, bqi, anC, anD, anE, anF int32
	var anG, anH, anI, anJ, Dk, anK, Dl, jG, anL, Dm, bqj, g0, anM, bqk, bql, bqm int32
	var bqn, anN, anO, Dn, anP, nS, anQ, g1, nT, bqo, anR, bqp, bqq, bqr, bqs, anS int32
	var bqt, anT, bqu, bqv, bqw, nU, bqx, nV, bqy, anU, bqz, anV, bqA, bqB, nW, eN int32
	var nX, anW, bqC, g2, bqD, bqE, bqF, bqG, anX, bqH, bqI, bqJ, bqK, anY, nY, nZ int32
	var bqL, bqM, anZ, an0, bqN, eO, eP, jH, bqO, n0, Do, Dp, bqP, bqQ, bqR, Dq int32
	var bqS, bqT, n1, bqU, bqV, an1, bqW, Dr, bqX, n2, bqY, an2, bqZ, Ds, bq0, bq1 int32
	var an3, bq2, bq3, bq4, bq5, bq6, bq7, bq8, g3, jI, bq9, bra, brb, brc, brd, bre int32
	var brf, brg, brh, bri, brj, an4, brk, an5, brl, an6, brm, brn, bro, brp, brq, brr int32
	var brs, an7, brt, an8, bru, an9, aoa, Dt, aob, brv, brw, brx, bry, aoc, brz, brA int32
	var brB, aod, brC, brD, brE, brF, cA, brG, brH, eQ, brI, brJ, brK, aoe, brL, Du int32
	var aof, aog, brM, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, brN, brO, brP, aoh, Dv, aoi int32
	var aoj, Dw, brQ, Dx, aok, Dy, brR, Dz, aol, brS, aom, brT, brU, DA, DB, DC int32
	var DD, DE, DF, DG, aon, DH, DI, DJ, DK, DL, DM, DN, DO, aoo, DP, DQ int32
	var DR, DS, DT, DU, DV, g4, DW, DX, DY, DZ, D0, D1, D2, D3, D4, D5 int32
	var D6, D7, D8, D9, Ea, Eb, Ec, Ed, Ee, Ef, brV, aop, aoq, aor, n3, n4 int32
	var n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok int32
	var ol, om, on, oo, op, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, aos, aot, aou, aov int32
	var aow, aox, oq, aoy, aoz, aoA, aoB, brW, fe, jJ, bU, or, os, aoC, aoD, Eg int32
	var brX, ot, brY, aoE, brZ, aoF, aoG, aoH, br0, br1, aoI, br2, br3, aoJ, br4, br5 int32
	var jK, ou, ov, br6 int32
	var aoK, aoL, aoM, Eh, br7, br8, aoN, Ei, br9, aoO, aoP, aoQ, bsa, bsb, bsc, dB int64
	var aoR, dC, bsd, bse, bsf, bsg, dD, bsh, aoS, aoT, bsi, aoU, bsj, dE, bsk, bsl int64
	var aoV, bsm, dF, bsn, aoW, aoX, bso, x, bsp, aoY, aoZ, bsq, bsr, bss, by, Ej int64
	var ao0, bst, bsu, bsv, ao1, bsw, bsx, bsy, bsz, bsA, bsB, bsC, jL, ao2, bsD, bsE int64
	var ao3, ao4, ao5, bsF, bsG, ao6, ao7, bsH, bV, ao8, ao9, bW, apa, apb, bX, apc int64
	var apd, bsI, bY, ape, apf, apg, bsJ, aph, ow, ox, jM, bsK, oy, Ek, bsL, bsM int64
	var bsN, bsO, api, oz, apj, apk, bsP, bsQ, El, jN, apl, apm, bsR, bsS, Em, apn int64
	var apo, app, apq, apr, bsT, cB, aps, bZ, bsU, bsV, bsW, bsX, bsY, bsZ, bs0, bs1 int64
	var bs2, apt, apu, apv, En, bs3, bs4, bs5, apw, apx, apy, Eo, bs6, bs7, bs8, apz int64
	var apA, apB, Ep, bs9, bta, btb, cC, bf, apC, apD, apE, btc, cD, bg, apF, apG int64
	var apH, btd, oA, bte, btf, btg, oB, bth, bti, btj, apI, apJ, apK, btk, oC, oD int64
	var apL, apM, apN, btl, apO, Eq, apP, apQ, apR, oE, apS, Er, apT, apU, apV, Es int64
	var ff, oF, apW, apX, apY, apZ, ap0, ap1, btm, jO, oG, ap2, ap3, ap4, btn, ap5 int64
	var Et, ap6, ap7, ap8, oH, ap9, Eu, aqa, aqb, aqc, Ev, fg, oI, aqd, aqe, aqf int64
	var aqg, aqh, aqi, bto, jP, oJ, aqj, aqk, aql, btp, aqm, Ew, aqn, aqo, aqp, oK int64
	var aqq, Ex, aqr, aqs, aqt, Ey, fh, oL, aqu, aqv, aqw, aqx, aqy, btq, oM, oN int64
	var aqz, aqA, aqB, btr, aqC, Ez, aqD, aqE, aqF, oO, aqG, EA, aqH, aqI, aqJ, EB int64
	var fi, oP, aqK, aqL, bts, btt, aqM, aqN, aqO, btu, btv, btw, aqP, aqQ, aqR, btx int64
	var aqS, aqT, aqU, aqV, aqW, aqX, oQ, aqY, EC, aqZ, aq0, aq1, ED, jQ, oR, aq2 int64
	var aq3, aq4, bty, jR, btz, aq5, jS, btA, jT, aq6, aq7, aq8, aq9, ara, arb, arc int64
	var ard, are, oS, arf, EE, oT, EF, btB, dG, fj, arg, arh, EG, btC, dH, fk int64
	var btD, ari, arj, ark, arl, arm, jU, arn, aro, arp, EH, arq, arr, ars, art, EI int64
	var g5, aru, arv, jV, EJ, arw, arx, ary, btE, EK, EL, arz, arA, arB, arC, arD int64
	var btF, fl, arE, arF, EM, arG, arH, arI, EN, dI, arJ, arK, jW, EO, arL, arM int64
	var arN, arO, EP, EQ, arP, arQ, arR, arS, arT, btG, fm, arU, arV, ER, arW, arX int64
	var arY, ES, dJ, arZ, ar0, jX, ET, ar1, ar2, ar3, ar4, EU, EV, ar5, ar6, ar7 int64
	var ar8, ar9, btH, fn, asa, asb, EW, asc, asd, ase, EX, dK, asf, asg, jY, EY int64
	var ash, asi, asj, ask, oU, fo, EZ, asl, asm, asn, aso, btI, fp, asp, asq, E0 int64
	var asr, ass, ast, E1, b0, asu, asv, jZ, asw, asx, asy, asz, E2, asA, asB, asC int64
	var asD, asE, E3, E4, asF, asG, asH, asI, asJ, btJ, fq, asK, asL, E5, asM, asN int64
	var asO, E6, dL, asP, asQ, j0, E7, asR, asS, asT, asU, b1, asV, asW, asX, btK int64
	var oV, g6, E8, E9, asY, asZ, as0, Fa, dM, as1, as2, as3, Fb, btL, as4, as5 int64
	var as6, btM, btN, j1, oW, btO, oX, Fc, oY, btP, btQ, btR, oZ, as7, as8, btS int64
	var as9, ata, Fd, atb, atc, btT, btU, Fe, btV, btW, btX, Ff, btY, Fg, btZ, o0 int64
	var atd, g7, ate, g8, atf, o1, j2, bt0, o2, Fh, g9, atg, o3, j3, bt1, o4 int64
	var Fi, bt2, ath, ha, ati, o5, j4, bt3, o6, Fj, atj, o7, j5, bt4, o8, Fk int64
	var bt5, atk, o9, j6, bt6, pa, Fl, bt7, atl, bt8, atm, atn, pb, ato, atp, bt9 int64
	var bua, atq, dN, bub, buc, bud, bue, dO, buf, bug, pc, buh, j7, atr, ats, bui int64
	var att, atu, buj, buk, bul, bum, bun, buo, bup, buq, bur, Fm, bus, dP, fr, but int64
	var buu, buv, j8, buw, bux, atv, Fn, pd, pe, buy, atw, Fo, buz, buA, buB, buC int64
	var Fp, hb, buD, hc, hd, Fq, buE, buF, buG, buH, buI, buJ, atx, buK, aty, buL int64
	var atz, atA, buM, atB, atC, buN, buO, buP, atD, buQ, atE, atF, pf, buR, Fr, buS int64
	var buT, buU, buV, buW, buX, buY, atG, atH, atI, buZ, bu0, Fs, atJ, bu1, bu2, bu3 int64
	var bu4, bu5, bu6, bu7, atK, bu8, bu9, bva, bvb, pg, j9, bvc, ph, Ft, atL, ka int64
	var bvd, Fu, Fv, atM, atN, bve, atO, bvf, atP, Fw, bvg, bvh, atQ, Fx, bvi, bvj int64
	var bvk, bvl, bvm, bvn, bvo, bvp, bvq, bvr, atR, atS, bvs, bvt, atT, bvu, dQ, bvv int64
	var bvw, bvx, dR, bvy, bvz, bvA, atU, bvB, atV, bvC, atW, atX, bvD, atY, atZ, at0 int64
	var bvE, at1, Fy, at2, at3, bvF, at4, bvG, bvH, at5, at6, bvI, at7, at8, at9, bvJ int64
	var dS, Fz, FA, dT, FB, FC, aua, aub, auc, aud, aue, auf, bvK, bvL, bvM, bvN int64
	var bvO, bvP, aug, auh, bvQ, bvR, bvS, bvT, aui, fs, FD, bvU, auj, bvV, auk, FE int64
	var FF, pi, Z, aul, aum, kb, aun, auo, aup, bvW, bvX, auq, bvY, bvZ, aur, pj int64
	var aus, aut, auu int64
	var auv, auw, aux, auy, auz, auA, auB, auC, auD, auE, auF, auG, auH, auI, auJ, auK float64
	var auL, auM, cE, auN, cF, auO, pk, pl, cG, auP, cH, auQ, pm, pn, cI, auR float64
	var cJ, auS, po, pp, cK, auT, cL, auU, pq, pr, cM, auV, cN, auW, cO, auX float64
	var cP, auY, auZ, au0, he, cQ, au1, cR, au2, au3, au4, hf, cS, au5, cT, au6 float64
	var au7, au8, hg, cU, au9, cV, ava, kc, ps, avb, avc, dU, cW, avd, cX, ave float64
	var cY, cZ, avf, avg, bv0, c0, c1, avh, c2, avi, avj, avk, hh, avl, avm, c3 float64
	var avn, kd, pt, c4, avo, pu, pv, pw, px, ke, avp, hi, avq, hj, c5, avr float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = avZ, awp, awt, awE, awG, awI, awK, awL, awN, awP, awQ, awV, axa, axc, axe, axg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = axh, axj, axl, axm, axt, axE, aAA, aAQ, aDC, aEm, aEw, aMb, aMo, aPF, aP9, aUo
	_, _, _, _, _, _, _, _, _, _, _ = a2c, a37, a5m, a8D, a8U, bkJ, bn8, bq2, brI, brJ, br0
	ft = 0
	aoK = 0
	avs = m.G0
	ao = avs - 32
	m.G0 = ao
	avt = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	FG = avt + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = FG
	FH = l0 + 92
	kf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	avu = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	FI = base.B2i32(uint32(avu) <= uint32(FG))
	if FI == ft {
		goto hw
	}
hx:
	if kf != 0 {
		goto hy
	}
hz:
	pz = 1
dJ:
	if FI == 0 {
		goto hA
	}
hB:
	pA = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	avz = int32(*(*uint8)(unsafe.Add(a, uint32(pA)+1304)))
	FL = 1
	*(*uint8)(unsafe.Add(a, uint32(pA)+1304)) = uint8(FL)
	FM = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 135, FM, FL)
	a = m.M
	c = m.StepsLeft
	FN = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(FN < 2)|base.B2i32(FN == 3) == 0 {
		goto hC
	}
hD:
	*(*uint8)(unsafe.Add(a, uint32(pA)+1304)) = uint8(avz)
	jK = l0
	ou = FM
	ov = ao
bU:
	br6 = *(*int32)(unsafe.Add(a, uint32(jK)+104))
	*(*int32)(unsafe.Add(a, uint32(jK)+104)) = br6 - 1
	m.G0 = ov + 32
	m.StepsLeft = c
	return ou
hE:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8615728
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	avA = int32(*(*uint8)(unsafe.Add(a, uint32(kf)+838)))
	if avA == 1 {
		goto hE
	}
	pB = l1 + 12
	avB = int32(*(*uint8)(unsafe.Add(a, uint32(kf)+832)))
	if avB&1 == 0 {
		goto dL
	}
	avC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if avC == 0 {
		goto dL
	}
	fu = m.G0
	aX = fu + -64
	m.G0 = aX
	FO = 1
	FP = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if FP != 0 {
		goto hF
	}
hG:
	hm = 0
hH:
	if hm == 0 {
		kk = FO
		goto bV
	}
	awg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	Gj = awg & 2048
	if Gj == 0 {
		goto hI
	}
hJ:
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	awi = *(*int32)(unsafe.Add(a, uint32(hm)))
	awj = *(*int32)(unsafe.Add(a, uint32(awi)+12))
	awk = *(*int32)(unsafe.Add(a, uint32(awj)))
	awl = *(*int32)(unsafe.Add(a, uint32(awk)))
	kj = *(*int32)(unsafe.Add(a, uint32(awl)+4))
	awm = *(*int32)(unsafe.Add(a, uint32(kj)+792))
	Gk = 1
	*(*int32)(unsafe.Add(a, uint32(kj)+792)) = awm + Gk
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = kj
	awn = *(*int32)(unsafe.Add(a, uint32(kj)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = awn
	*(*uint8)(unsafe.Add(a, uint32(hm)+16)) = uint8(Gk)
	awo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	if awo&16 != 0 {
		goto hK
	}
hL:
	Gn = *(*int32)(unsafe.Add(a, uint32(pB)))
	awq = *(*int32)(unsafe.Add(a, uint32(Gn)+12))
	aoL = *(*int64)(unsafe.Add(a, uint32(awq+24)))
	if aoL&-4294967296 == -523986010112 {
		goto hM
	}
	Go = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aoL))+60))
	if Go != 0 {
		goto hN
	}
	pL = 8600173
hO:
	awr = *(*int32)(unsafe.Add(a, uint32(Gn)+32))
	*(*int32)(unsafe.Add(a, uint32(aX)+32)) = awr
	aws = m.G0
	b4 = aws - 32
	m.G0 = b4
	Gr = fu + -32
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = Gr
	*(*int32)(unsafe.Add(a, uint32(b4)+28)) = 15
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(b4)+20)) = 0
	pM = fu + -16
	*(*int32)(unsafe.Add(a, uint32(b4)+24)) = pM
	m.StepsLeft = c - 1
	awt = Fn10906(m, b4+16, 8406691, Gr)
	a = m.M
	c = m.StepsLeft
	Gs = 14
	Gt = *(*int32)(unsafe.Add(a, uint32(b4)+20))
	if uint32(Gs) <= uint32(Gt) {
		goto hP
	}
	Gu = Gt
hQ:
	Gv = 0
	*(*uint8)(unsafe.Add(a, uint32(pM+Gu))) = uint8(Gv)
	m.G0 = b4 + 32
	if Gj == Gv {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = pL
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = fu + -16
	m.StepsLeft = c - 1
	Fn11038(m, l0, 509, fu+-48, 3)
	a = m.M
	c = m.StepsLeft
	pO = 0
hS:
	pP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = pK
	if pK != 0 {
		goto hT
	}
	Gx = 0
hU:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = Gx
	if pP == 0 {
		kk = pO
		goto bV
	}
	awx = *(*int32)(unsafe.Add(a, uint32(pP)+792))
	*(*int32)(unsafe.Add(a, uint32(pP)+792)) = awx - 1
	kk = pO
bV:
	m.G0 = aX - -64
	if kk == 0 {
		jK = l0
		ou = 0
		ov = ao
		goto bU
	}
dL:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = l0 + 72
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bi == 0 {
		goto hV
	}
	kl = *(*int32)(unsafe.Add(a, uint32(pB)))
	pQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)+8))))
	awy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if uint32(awy) <= uint32(pQ) {
		goto hW
	}
hX:
	awQ = 4
	awR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)+4))))
	kp = awR + pQ*40
	awS = 8637602
	awT = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(kp))), uint32(awS))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(kp)+4)), uint32(awT))
	awU = ao + 12
	awV = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(kp)+8)), uint32(awU))
	awW = 65538
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(kp)+32)), uint32(awW))
	awX = pQ + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bi)+8)), uint32(awX))
	awY = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(awY)))
	GH = *(*int32)(unsafe.Add(a, uint32(kl)+52))
	if GH != 0 {
		goto hY
	}
	pT = 0
hZ:
	aw0 = *(*int32)(unsafe.Add(a, uint32(kl)+12))
	aw1 = *(*int32)(unsafe.Add(a, uint32(aw0)))
	aw2 = *(*int32)(unsafe.Add(a, uint32(aw1)))
	aw3 = *(*int32)(unsafe.Add(a, uint32(aw2)+4))
	br8 = *(*int64)(unsafe.Add(a, uint32(aw3)+32))
	GI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)+8))))
	aw4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if uint32(aw4) <= uint32(GI) {
		goto h0
	}
h1:
	axm = 4
	axn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)+4))))
	dZ = axn + GI*40
	axo = 8409709
	axp = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dZ))), uint32(axo))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dZ)+4)), uint32(axp))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dZ)+8)), uint32(kl))
	if pT != 0 {
		goto h2
	}
	GU = -1
h3:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dZ)+28)), uint32(GU))
	atomic.StoreUint64((*uint64)(unsafe.Add(a, uint32(dZ)+16)), uint64(br8))
	axr = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dZ)+24)), uint32(axr))
	axs = 1114116
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dZ)+32)), uint32(axs))
	axt = 8
	axu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)+8))))
	axv = axu + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bj)+8)), uint32(axv))
h4:
	d0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+120))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	if d0 != 0 {
		dB = aoK
		goto dM
	}
	GV = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+120)), uint32(GV))
	if d1&GV == 0 {
		dB = aoK
		goto dM
	}
	GW = 16
	pW = ao + GW
	axw = m.G0
	kt = axw - GW
	m.G0 = kt
	axx = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = c - 1
	GX = Fn918(m, axx, 1, kt+8)
	a = m.M
	c = m.StepsLeft
	if GX != 0 {
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(pW)+12)) = 0
	aoO = *(*int64)(unsafe.Add(a, uint32(kt)+8))
	aoP = 1000000000
	aoQ = base.I64_div_u_s(aoO, aoP)
	*(*int64)(unsafe.Add(a, uint32(pW))) = aoQ
	bsa = aoO - aoQ*aoP
	*(*uint32)(unsafe.Add(a, uint32(pW)+8)) = uint32(bsa)
h6:
	m.G0 = kt + 16
	bsb = int64(*(*int32)(unsafe.Add(a, uint32(ao)+24)))
	bsc = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	dB = bsb + bsc*1000000000
dM:
	axz = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if axz != 1 {
		goto ah
	}
	axA = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	axB = *(*int32)(unsafe.Add(a, uint32(axA)+832))
	GY = 17
	if axB&GY == GY {
		goto ah
	}
	axC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if axC == 2 {
		goto ah
	}
	pX = *(*int32)(unsafe.Add(a, uint32(pB)))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+4))
	GZ = pY & 3
	axD = *(*int32)(unsafe.Add(a, uint32(pX)))
	if GZ != 0 {
		goto h7
	}
	G2 = axD
h8:
	if G2 != 0 {
		goto dN
	}
	if GZ != 3 {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(pX)+4)) = pY + 4
	axF = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if axF != 1 {
		goto ah
	}
ia:
	m.StepsLeft = c - 1
	axG = Fn5248(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	switch axG {
	case 0:
		fe = l0
		jJ = 0
		bU = ao
		or = d0
		os = d1
		kb = dB
		goto bW
	default:
	case 3:
		goto dN
	}
ah:
	axI = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	G3 = axI + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = G3
	axJ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	G4 = base.B2i32(uint32(axJ) <= uint32(G3))
	if G4 == 0 {
		goto ib
	}
ic:
	G5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if G5 != 0 {
		goto id
	}
ie:
	pZ = 1
dO:
	if G4 == 0 {
		goto ig
	}
ih:
	p0 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	axO = int32(*(*uint8)(unsafe.Add(a, uint32(p0)+1304)))
	G8 = 1
	*(*uint8)(unsafe.Add(a, uint32(p0)+1304)) = uint8(G8)
	G9 = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 135, G9, G8)
	a = m.M
	c = m.StepsLeft
	Ha = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(Ha < 2)|base.B2i32(Ha == 3) == 0 {
		goto ii
	}
ij:
	*(*uint8)(unsafe.Add(a, uint32(p0)+1304)) = uint8(axO)
	oq = l0
	aoy = G9
	aoz = ao
	aoA = d0
	aoB = d1
	aum = dB
ik:
	brW = *(*int32)(unsafe.Add(a, uint32(oq)+104))
	*(*int32)(unsafe.Add(a, uint32(oq)+104)) = brW - 1
	fe = oq
	jJ = aoy
	bU = aoz
	or = aoA
	os = aoB
	kb = aum
bW:
	if or != 0 {
		goto dP
	}
	aoC = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fe)+120)), uint32(aoC))
	if os&1 == aoC {
		goto dP
	}
	aoD = 16
	Eg = bU + aoD
	brX = m.G0
	ot = brX - aoD
	m.G0 = ot
	brY = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = c - 1
	aoE = Fn918(m, brY, 1, ot+8)
	a = m.M
	c = m.StepsLeft
	if aoE != 0 {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(Eg)+12)) = 0
	aun = *(*int64)(unsafe.Add(a, uint32(ot)+8))
	auo = 1000000000
	aup = base.I64_div_u_s(aun, auo)
	*(*int64)(unsafe.Add(a, uint32(Eg))) = aup
	bvW = aun - aup*auo
	*(*uint32)(unsafe.Add(a, uint32(Eg)+8)) = uint32(bvW)
im:
	m.G0 = ot + 16
	aoF = *(*int32)(unsafe.Add(a, uint32(fe)+88))
	bvX = *(*int64)(unsafe.Add(a, uint32(aoF)+800))
	auq = 9223372036854775807
	bvY = int64(*(*int32)(unsafe.Add(a, uint32(bU)+24)))
	bvZ = *(*int64)(unsafe.Add(a, uint32(bU)+16))
	aur = bvY + bvZ*1000000000
	pj = aur - kb
	if uint64(auq) <= uint64(pj) {
		goto in
	}
	aus = pj
io:
	if 0 < pj {
		goto ip
	}
	aut = pj
iq:
	if uint64(kb) < uint64(aur) {
		goto ir
	}
	auu = aut
is:
	*(*int64)(unsafe.Add(a, uint32(aoF)+800)) = bvX + auu
dP:
	aoG = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	if aoG == 0 {
		jK = fe
		ou = jJ
		ov = bU
		goto bU
	}
	aoH = *(*int32)(unsafe.Add(a, uint32(aoG)))
	br0 = 8
	br1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aoH)+8))))
	aoI = 1
	br2 = br1 - aoI
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aoH)+8)), uint32(br2))
	br3 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aoJ = *(*int32)(unsafe.Add(a, uint32(br3)))
	br4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aoJ)+8))))
	br5 = br4 - aoI
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aoJ)+8)), uint32(br5))
	jK = fe
	ou = jJ
	ov = bU
	goto bU
hw:
	avv = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(avv) < uint32(ao) {
		goto dK
	}
	goto hx
hy:
	FJ = 2
	avw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	FK = *(*int32)(unsafe.Add(a, uint32(avw)+568))
	if FK == 0 {
		pz = FJ
		goto dJ
	}
	avx = *(*int32)(unsafe.Add(a, uint32(kf)+296))
	if avx != FK {
		pz = FJ
		goto dJ
	}
	goto hz
hA:
	avy = *(*int32)(unsafe.Add(a, uint32(FH+pz<<2)))
	if uint32(avy) < uint32(ao) {
		goto dK
	}
	goto hB
hC:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto hD
hM:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
hF:
	FQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	hk = FP
it:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	avD = *(*int32)(unsafe.Add(a, uint32(hk)+12))
	if avD != 0 {
		goto iu
	}
	avE = *(*int32)(unsafe.Add(a, uint32(hk)))
	bz = *(*int32)(unsafe.Add(a, uint32(FQ)+72))
	if bz == 0 {
		goto F
	}
	kg = bz & -1048576
	avF = *(*int32)(unsafe.Add(a, uint32(kg)))
	if avF != 0 {
		goto F
	}
	FR = *(*int32)(unsafe.Add(a, uint32(kg)+32))
	avG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(FR)+8))))
	if avG != 0 {
		goto iv
	}
	FS = kg - -64
	avL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(FS+int32(uint32(bz)>>6)&16380-256)))))
	FT = int32(uint32(bz) >> 3)
	if int32(uint32(avL)>>(uint(FT)%32))&1 != 0 {
		goto F
	}
	FU = 1
	FV = FT&131071 + FU
	avM = 0
	avN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(FS+int32(uint32(FV)>>3)&32764-256)))))
	if int32(uint32(avN)>>(uint(FV)%32))&FU == avM {
		goto F
	}
	FW = 7
	avO = int32(*(*uint8)(unsafe.Add(a, uint32(bz&-4096)+4)))
	FX = *(*int32)(unsafe.Add(a, uint32(avO<<2)+uint32(_consts[3])))
	if uint32(FW) <= uint32(FX) {
		goto iw
	}
	FY = FX
ix:
	pC = bz | FY
	pD = 0
	avP = m.G0
	b2 = avP - 16
	m.G0 = b2
	*(*uint8)(unsafe.Add(a, uint32(b2)+12)) = uint8(pD)
	*(*uint8)(unsafe.Add(a, uint32(b2)+8)) = uint8(pD)
	avQ = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(avQ+172)))
	if FZ != 0 {
		goto iy
	}
	F2 = pD
iz:
	pF = pC & -1048576
	avR = *(*int32)(unsafe.Add(a, uint32(pF)))
	if avR == 0 {
		goto iA
	}
	avS = *(*int32)(unsafe.Add(a, uint32(pC&-8-8)))
	F3 = avS & -4
iB:
	avT = *(*int32)(unsafe.Add(a, uint32(F3)))
	avU = *(*int32)(unsafe.Add(a, uint32(avT)+12))
	if avU != 1 {
		goto iC
	}
	F5 = F2
iD:
	if F5 == 0 {
		goto dQ
	}
	pG = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if pG == 0 {
		goto dQ
	}
	avZ = 8
	av0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(pG)+8))))
	av1 = av0 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(pG)+8)), uint32(av1))
dQ:
	m.G0 = b2 + 16
F:
	kh = *(*int32)(unsafe.Add(a, uint32(FQ)+72))
	av2 = m.G0
	bh = av2 - 16
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = kh
	if kh == 0 {
		goto o
	}
	F7 = kh & -1048576
	pH = *(*int32)(unsafe.Add(a, uint32(F7)))
	if pH != 0 {
		goto iE
	}
	b3 = kh
	ki = F7
iF:
	F9 = *(*int32)(unsafe.Add(a, uint32(ki)+32))
	av4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F9)+8))))
	if av4 != 0 {
		goto iG
	}
	Ga = ki - -64
	av9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Ga+int32(uint32(b3)>>6)&16380-256)))))
	Gb = int32(uint32(b3) >> 3)
	if int32(uint32(av9)>>(uint(Gb)%32))&1 != 0 {
		goto o
	}
	Gc = 1
	Gd = Gb&131071 + Gc
	awa = 0
	awb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Ga+int32(uint32(Gd)>>3)&32764-256)))))
	if int32(uint32(awb)>>(uint(Gd)%32))&Gc == awa {
		goto o
	}
	Ge = 7
	awc = int32(*(*uint8)(unsafe.Add(a, uint32(b3&-4096)+4)))
	Gf = *(*int32)(unsafe.Add(a, uint32(awc<<2)+uint32(_consts[3])))
	if uint32(Ge) <= uint32(Gf) {
		goto iH
	}
	Gg = Gf
iI:
	m.StepsLeft = c - 1
	Fn3593(m, b3|Gg)
	a = m.M
	c = m.StepsLeft
o:
	pJ = bh + 4
	m.StepsLeft = c - 1
	awd = Fn2477(m, avE+16, pJ)
	a = m.M
	c = m.StepsLeft
	Gh = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if Gh == 0 {
		goto aQ
	}
	hl = *(*int32)(unsafe.Add(a, uint32(Gh&-1048576)))
	if hl == 0 {
		goto aQ
	}
	awe = int32(*(*uint8)(unsafe.Add(a, uint32(hl)+273)))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = pJ
	if awe != 1 {
		goto aQ
	}
	awf = *(*int32)(unsafe.Add(a, uint32(hl)+156))
	if pJ == awf {
		goto iJ
	}
	m.StepsLeft = c - 1
	Fn1413(m, hl+128, bh+12)
	a = m.M
	c = m.StepsLeft
aQ:
	m.G0 = bh + 16
	if awd != 0 {
		hm = hk
		goto hH
	}
iu:
	Gi = *(*int32)(unsafe.Add(a, uint32(hk)+8))
	if Gi != 0 {
		hk = Gi
		goto it
	}
	goto hG
iv:
	avH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kg+int32(uint32(bz)>>6)&16380-192)))))
	if int32(uint32(avH)>>(uint(int32(uint32(bz)>>3))%32))&1 != 0 {
		goto F
	}
	avI = *(*int32)(unsafe.Add(a, uint32(FR)+4))
	avJ = int32(*(*uint8)(unsafe.Add(a, uint32(bz&-4096)+4)))
	avK = *(*int32)(unsafe.Add(a, uint32(avJ<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, avI, bz, avK)
	a = m.M
	c = m.StepsLeft
	goto F
iw:
	FY = FW
	goto ix
iy:
	pE = *(*int32)(unsafe.Add(a, uint32(FZ)+76))
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = pE
	if pE != 0 {
		goto iK
	}
iL:
	F1 = 1
	*(*uint8)(unsafe.Add(a, uint32(b2)+12)) = uint8(F1)
	F2 = F1
	goto iz
iK:
	F0 = 0
	m.StepsLeft = c - 1
	Fn1154(m, pE, 8495374, F0, b2+8, 31, F0)
	a = m.M
	c = m.StepsLeft
	goto iL
iM:
	F6 = 0
	m.StepsLeft = c - 1
	Fn10874(m, F6, F6)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iA:
	F3 = pF + 32
	goto iB
iC:
	F4 = *(*int32)(unsafe.Add(a, uint32(pF)+4))
	avV = *(*int32)(unsafe.Add(a, uint32(F4)+3444))
	if avV == 0 {
		goto iM
	}
	avW = *(*int32)(unsafe.Add(a, uint32(F4)+3440))
	avX = *(*int32)(unsafe.Add(a, uint32(avW)))
	m.StepsLeft = c - 1
	Fn3524(m, avX, pC)
	a = m.M
	c = m.StepsLeft
	avY = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+12)))
	F5 = avY
	goto iD
iE:
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = bh + 4
	m.StepsLeft = c - 1
	Fn1422(m, pH, pH+128, bh+8, 20)
	a = m.M
	c = m.StepsLeft
	pI = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if pI == 0 {
		goto o
	}
	F8 = pI & -1048576
	av3 = *(*int32)(unsafe.Add(a, uint32(F8)))
	if av3 != 0 {
		goto o
	}
	b3 = pI
	ki = F8
	goto iF
iG:
	av5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ki+int32(uint32(b3)>>6)&16380-192)))))
	if int32(uint32(av5)>>(uint(int32(uint32(b3)>>3))%32))&1 != 0 {
		goto o
	}
	av6 = *(*int32)(unsafe.Add(a, uint32(F9)+4))
	av7 = int32(*(*uint8)(unsafe.Add(a, uint32(b3&-4096)+4)))
	av8 = *(*int32)(unsafe.Add(a, uint32(av7<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, av6, b3, av8)
	a = m.M
	c = m.StepsLeft
	goto o
iH:
	Gg = Ge
	goto iI
iJ:
	*(*int32)(unsafe.Add(a, uint32(hl)+156)) = 0
	goto aQ
hI:
	awh = int32(*(*uint8)(unsafe.Add(a, uint32(hm)+16)))
	if awh != 0 {
		kk = FO
		goto bV
	}
	goto hJ
hK:
	Gl = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = c - 1
	awp = Fn985(m, 8634368, 36, 1, Gl)
	a = m.M
	c = m.StepsLeft
	Gm = 0
	*(*uint8)(unsafe.Add(a, uint32(aX)+60)) = uint8(Gm)
	*(*int32)(unsafe.Add(a, uint32(aX)+56)) = Gl
	*(*int32)(unsafe.Add(a, uint32(aX)+48)) = 25456220
	*(*uint8)(unsafe.Add(a, uint32(aX)+52)) = uint8(Gm)
	m.StepsLeft = c - 1
	Fn6876(m, l0, fu+-16)
	a = m.M
	c = m.StepsLeft
	goto hL
hN:
	Gp = *(*int32)(unsafe.Add(a, uint32(Go)))
	if Gp != 0 {
		goto iN
	}
	Gq = 8600173
iO:
	pL = Gq
	goto hO
iN:
	Gq = Gp
	goto iO
hP:
	Gu = Gs
	goto hQ
hR:
	*(*int32)(unsafe.Add(a, uint32(aX))) = pL
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = pM
	awu = m.G0
	Gw = 16
	pN = awu - Gw
	m.G0 = pN
	*(*int32)(unsafe.Add(a, uint32(pN)+12)) = aX
	m.StepsLeft = c - 1
	awv = Fn6547(m, l0, 1, 509, 3, aX)
	a = m.M
	c = m.StepsLeft
	m.G0 = pN + Gw
	pO = awv
	goto hS
hT:
	aww = *(*int32)(unsafe.Add(a, uint32(pK)+4))
	Gx = aww
	goto hU
hV:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 0
	goto h4
hW:
	awz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)+8))))
	Gy = awz + 1
	km = *(*int32)(unsafe.Add(a, uint32(bi)))
	if km != 0 {
		goto iP
	}
	pR = 102
iQ:
	if uint32(pR) < uint32(Gy) {
		goto iR
	}
	hn = pR
iS:
	aoM = base.I64_extend_i32_u(hn) * 40
	if base.I32_wrap_i64(int64(uint64(aoM)>>32)) != 0 {
		goto iT
	}
	GA = base.I32_wrap_i64(aoM)
iU:
	m.StepsLeft = c - 1
	kn = Fn909(m, GA)
	a = m.M
	c = m.StepsLeft
	if hn != 0 {
		goto iV
	}
iW:
	if km != 0 {
		goto iX
	}
iY:
	awP = 4
	GG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)+4))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bi)+4)), uint32(kn))
	*(*int32)(unsafe.Add(a, uint32(bi))) = hn
	if GG != 0 {
		goto iZ
	}
i0:
	goto hX
iP:
	Gz = 1
	awA = base.I32_div_u_s(Gz<<(uint(0-base.I32_clz(km*80-Gz))%32), int32(40))
	pR = awA
	goto iQ
iR:
	hn = Gy
	goto iS
iT:
	GA = -1
	goto iU
iV:
	dV = kn
i1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Eh = 0
	*(*int64)(unsafe.Add(a, uint32(dV))) = Eh
	*(*int64)(unsafe.Add(a, uint32(dV+16))) = Eh
	GB = 0
	*(*int32)(unsafe.Add(a, uint32(dV+8))) = GB
	*(*int64)(unsafe.Add(a, uint32(dV+24))) = Eh
	*(*int32)(unsafe.Add(a, uint32(dV+32))) = GB
	GC = dV + 40
	if GC != kn+hn*40 {
		dV = GC
		goto i1
	}
	goto iW
iX:
	ko = 0
	GD = km
i2:
	py++
	if py&4095 == 0 {
		base.SpinRelax()
	}
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dW = ko + kn
	awB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)+4))))
	c6 = awB + ko
	pS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c6)+32))))
	if pS&256 != 0 {
		goto i3
	}
	awD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c6)))))
	GE = awD
i4:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dW))), uint32(GE))
	awE = 4
	awF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c6)+4))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dW)+4)), uint32(awF))
	awG = 8
	awH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c6)+8))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dW)+8)), uint32(awH))
	awI = 28
	awJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c6)+28))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dW)+28)), uint32(awJ))
	awK = 16
	br7 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, uint32(c6)+16))))
	atomic.StoreUint64((*uint64)(unsafe.Add(a, uint32(dW)+16)), uint64(br7))
	awL = 24
	awM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c6)+24))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dW)+24)), uint32(awM))
	awN = 32
	awO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c6)+32))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dW)+32)), uint32(awO))
	GF = GD - 1
	if GF != 0 {
		ko = ko + 40
		GD = GF
		goto i2
	}
	goto iY
i5:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613916
	base.Wasm_trap_unreachable()
	for {
	}
i3:
	if 4784128 <= uint32(pS) {
		goto i5
	}
	awC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(pS)>>16)*12)+uint32(_consts[5])))
	GE = awC
	goto i4
iZ:
	m.StepsLeft = c - 1
	Fn1062(m, GG)
	a = m.M
	c = m.StepsLeft
	goto i0
hY:
	awZ = *(*int32)(unsafe.Add(a, uint32(GH)+8))
	pT = awZ + 33
	goto hZ
h0:
	aw5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)+8))))
	GJ = aw5 + 1
	kq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if kq != 0 {
		goto i6
	}
	pU = 102
i7:
	if uint32(pU) < uint32(GJ) {
		goto i8
	}
	ho = pU
i9:
	aoN = base.I64_extend_i32_u(ho) * 40
	if base.I32_wrap_i64(int64(uint64(aoN)>>32)) != 0 {
		goto ja
	}
	GL = base.I32_wrap_i64(aoN)
jb:
	m.StepsLeft = c - 1
	kr = Fn909(m, GL)
	a = m.M
	c = m.StepsLeft
	if ho != 0 {
		goto jc
	}
jd:
	if kq != 0 {
		goto je
	}
jf:
	axl = 4
	GR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)+4))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bj)+4)), uint32(kr))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ho
	if GR != 0 {
		goto jg
	}
jh:
	goto h1
i6:
	GK = 1
	aw6 = base.I32_div_u_s(GK<<(uint(0-base.I32_clz(kq*80-GK))%32), int32(40))
	pU = aw6
	goto i7
i8:
	ho = GJ
	goto i9
ja:
	GL = -1
	goto jb
jc:
	dX = kr
ji:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Ei = 0
	*(*int64)(unsafe.Add(a, uint32(dX))) = Ei
	*(*int64)(unsafe.Add(a, uint32(dX+16))) = Ei
	GM = 0
	*(*int32)(unsafe.Add(a, uint32(dX+8))) = GM
	*(*int64)(unsafe.Add(a, uint32(dX+24))) = Ei
	*(*int32)(unsafe.Add(a, uint32(dX+32))) = GM
	GN = dX + 40
	if GN != kr+ho*40 {
		dX = GN
		goto ji
	}
	goto jd
je:
	ks = 0
	GO = kq
jj:
	py++
	if py&4095 == 0 {
		base.SpinRelax()
	}
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dY = ks + kr
	aw7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)+4))))
	c7 = aw7 + ks
	pV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c7)+32))))
	if pV&256 != 0 {
		goto jk
	}
	aw9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c7)))))
	GP = aw9
jl:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dY))), uint32(GP))
	axa = 4
	axb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c7)+4))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dY)+4)), uint32(axb))
	axc = 8
	axd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c7)+8))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dY)+8)), uint32(axd))
	axe = 28
	axf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c7)+28))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dY)+28)), uint32(axf))
	axg = 16
	br9 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, uint32(c7)+16))))
	atomic.StoreUint64((*uint64)(unsafe.Add(a, uint32(dY)+16)), uint64(br9))
	axh = 24
	axi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c7)+24))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dY)+24)), uint32(axi))
	axj = 32
	axk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c7)+32))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dY)+32)), uint32(axk))
	GQ = GO - 1
	if GQ != 0 {
		ks = ks + 40
		GO = GQ
		goto jj
	}
	goto jf
jm:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613916
	base.Wasm_trap_unreachable()
	for {
	}
jk:
	if 4784128 <= uint32(pV) {
		goto jm
	}
	aw8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(pV)>>16)*12)+uint32(_consts[5])))
	GP = aw8
	goto jl
jg:
	m.StepsLeft = c - 1
	Fn1062(m, GR)
	a = m.M
	c = m.StepsLeft
	goto jh
h2:
	GS = *(*int32)(unsafe.Add(a, uint32(kl)+52))
	if GS != 0 {
		goto jn
	}
	GT = 0
jo:
	GU = pT - GT
	goto h3
jn:
	axq = *(*int32)(unsafe.Add(a, uint32(GS)+8))
	GT = axq + 33
	goto jo
h5:
	axy = m.G1
	*(*int32)(unsafe.Add(a, uint32(axy+40))) = GX
	goto h6
dN:
	m.StepsLeft = c - 1
	axH = Fn4939(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	switch axH {
	case 0:
		fe = l0
		jJ = 0
		bU = ao
		or = d0
		os = d1
		kb = dB
		goto bW
	case 1:
		goto jp
	default:
		goto ah
	}
h7:
	G2 = 0
	goto h8
h9:
	axE = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(pY&-4)+124)), base.Ui32(int32(1))))
	goto ia
jp:
	fe = l0
	jJ = 1
	bU = ao
	or = d0
	os = d1
	kb = dB
	goto bW
dR:
	Hb = 0
	axP = m.G0
	ac = axP - 560
	m.G0 = ac
	axQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch axQ {
	case 0:
		goto jq
	case 1:
		goto jr
	default:
	}
	ayK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ayL = *(*int32)(unsafe.Add(a, uint32(ayK)))
	bsh = *(*int64)(unsafe.Add(a, uint32(ayL+24)))
	ayM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac + 520
	HK = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(ac)+520)) = HK
	*(*int32)(unsafe.Add(a, uint32(ac)+524)) = ayM
	*(*uint32)(unsafe.Add(a, uint32(ac)+528)) = uint32(bsh)
	ayN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ayO = *(*int32)(unsafe.Add(a, uint32(ayN)))
	aoS = *(*int64)(unsafe.Add(a, uint32(ayO+16)))
	qi = base.I32_wrap_i64(aoS)
	HL = ac + 528
	if aoS&-4294967296 != -498216206336 {
		goto dS
	}
	ayP = *(*int32)(unsafe.Add(a, uint32(qi)))
	ayQ = *(*int32)(unsafe.Add(a, uint32(ayP)))
	ayR = *(*int32)(unsafe.Add(a, uint32(ayQ)))
	if ayR != 25377344 {
		goto dS
	}
	aoT = *(*int64)(unsafe.Add(a, uint32(qi+16)))
	if aoT&-4294967296 == -523986010112 {
		goto dT
	}
	HM = base.I32_wrap_i64(aoT)
	if HM == 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+436)) = HM
	*(*int32)(unsafe.Add(a, uint32(ac)+428)) = l0 + 16
	ayS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac + 428
	*(*int32)(unsafe.Add(a, uint32(ac)+432)) = ayS
	ayT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = c - 1
	ayU = Fn5952(m, ayT, l0, ac+436, HL, 0, 1)
	a = m.M
	c = m.StepsLeft
	Ia = ayU
js:
	azu = *(*int32)(unsafe.Add(a, uint32(ac)+428))
	azv = *(*int32)(unsafe.Add(a, uint32(ac)+432))
	*(*int32)(unsafe.Add(a, uint32(azu))) = azv
	azw = *(*int32)(unsafe.Add(a, uint32(ac)+520))
	azx = *(*int32)(unsafe.Add(a, uint32(ac)+524))
	*(*int32)(unsafe.Add(a, uint32(azw))) = azx
	ax = Ia
dU:
	if ax == 0 {
		goto jt
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+372)) = l0
	Ib = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if Ib != 0 {
		goto ju
	}
	Ic = 0
jv:
	*(*int32)(unsafe.Add(a, uint32(ac)+376)) = Ic
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(ac)+380)) = hr
	if hr != 0 {
		goto jw
	}
	Ie = 0
jx:
	*(*int64)(unsafe.Add(a, uint32(ac)+388)) = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+384)) = Ie
	fy = l0 + 1212
	azB = *(*int32)(unsafe.Add(a, uint32(l0)+1212))
	if fy == azB {
		goto jy
	}
	qx = 0
jz:
	azD = 0
	*(*uint16)(unsafe.Add(a, uint32(ac)+405)) = uint16(azD)
	bsn = *(*int64)(unsafe.Add(a, uint32(l0)+1224))
	*(*int64)(unsafe.Add(a, uint32(ac)+396)) = bsn
	azE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1232)))
	*(*uint8)(unsafe.Add(a, uint32(ac)+404)) = uint8(azE)
	qy = l0 + 1224
	if qx != 0 {
		goto jA
	}
jB:
	Ii = 0
	*(*uint8)(unsafe.Add(a, uint32(qy)+8)) = uint8(Ii)
	*(*int64)(unsafe.Add(a, uint32(qy))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = ac + 372
	*(*int32)(unsafe.Add(a, uint32(ac)+424)) = Ii
	*(*int32)(unsafe.Add(a, uint32(ac)+420)) = ax
	azF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	qA = *(*int32)(unsafe.Add(a, uint32(azF)+52))
	if qA != 0 {
		goto jC
	}
	Ij = 0
jD:
	*(*int32)(unsafe.Add(a, uint32(ac)+412)) = Ij
	azH = *(*int32)(unsafe.Add(a, uint32(qA)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+368)) = 0
	azI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	azJ = *(*int32)(unsafe.Add(a, uint32(azH)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac + 360
	*(*int32)(unsafe.Add(a, uint32(ac)+416)) = ax
	*(*int32)(unsafe.Add(a, uint32(ac)+408)) = ax + azJ<<3 - -64
	Ik = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(ac)+360)) = Ik
	*(*int32)(unsafe.Add(a, uint32(ac)+364)) = azI
	Il = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+368)) = Il
	azK = int32(*(*uint8)(unsafe.Add(a, uint32(Il)+45)))
	if azK&12 != 0 {
		goto jE
	}
jF:
	azL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ac + 296 | 4
	*(*int32)(unsafe.Add(a, uint32(ac)+296)) = 25452840
	aoW = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+328)) = aoW
	aoX = -523986010112
	*(*int64)(unsafe.Add(a, uint32(ac)+320)) = aoX
	*(*int64)(unsafe.Add(a, uint32(ac)+312)) = aoX
	*(*int64)(unsafe.Add(a, uint32(ac)+336)) = aoW
	Im = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+344)) = Im
	*(*int32)(unsafe.Add(a, uint32(ac)+356)) = Im
	*(*int64)(unsafe.Add(a, uint32(ac)+348)) = 2
	*(*int32)(unsafe.Add(a, uint32(ac)+300)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(ac)+304)) = azL
	azM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if azM == 2 {
		goto jG
	}
	azW = m.G0
	In = 16
	b8 = azW - In
	m.G0 = b8
	azX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kG = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	Io = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b8 + Io
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = kG
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = l0 + In
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = azX
	azY = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	azZ = int32(*(*uint8)(unsafe.Add(a, uint32(azY)+40)))
	if azZ&Io == 0 {
		goto jH
	}
	az3 = *(*int32)(unsafe.Add(a, uint32(kG)+4))
	if az3&3 != 2 {
		goto jI
	}
jJ:
	az5 = *(*int32)(unsafe.Add(a, uint32(ax)+44))
	az6 = *(*int32)(unsafe.Add(a, uint32(az5-16)))
	az7 = *(*int32)(unsafe.Add(a, uint32(az6+32)))
	az8 = int32(*(*uint8)(unsafe.Add(a, uint32(az7)+42)))
	if az8&128 == 0 {
		goto dV
	}
	m.StepsLeft = c - 1
	az9 = Fn6518(m, l0, ax)
	a = m.M
	c = m.StepsLeft
	if az9 != 0 {
		goto dV
	}
	kH = 0
bX:
	aAf = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	aAg = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	*(*int32)(unsafe.Add(a, uint32(aAf))) = aAg
	m.G0 = b8 + 16
	if kH == 0 {
		goto jK
	}
	kI = ax & -4
	switch ax&3 - 1 {
	case 0:
		goto jL
	case 1:
		goto jM
	case 2:
		goto jN
	default:
	}
	aAh = int32(*(*uint8)(unsafe.Add(a, uint32(kI))))
	if aAh&64 != 0 {
		goto aR
	}
G:
	kJ = *(*int32)(unsafe.Add(a, uint32(ac)+368))
	aAm = int32(*(*uint8)(unsafe.Add(a, uint32(kJ)+45)))
	if aAm&4 != 0 {
		b9 = kJ
		goto dW
	}
	aAn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aAo = int32(*(*uint8)(unsafe.Add(a, uint32(aAn)+832)))
	if aAo&4 == 0 {
		goto jO
	}
jP:
	m.StepsLeft = c - 1
	aAq = Fn6885(m, kJ, l0)
	a = m.M
	c = m.StepsLeft
	if aAq == 0 {
		goto bY
	}
	aAr = *(*int32)(unsafe.Add(a, uint32(ac)+368))
	b9 = aAr
dW:
	Iq = *(*int32)(unsafe.Add(a, uint32(b9)+52))
	if Iq == 0 {
		goto jQ
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)+8))
	Is = Ir
	It = Ir + 33
jR:
	aAt = *(*int32)(unsafe.Add(a, uint32(Is)+8))
	Iu = It + aAt
	aAu = int32(*(*uint8)(unsafe.Add(a, uint32(Iu))))
	Iv = aAu - 140
	if int32(1)<<(uint(Iv)%32)&6145 != 0 {
		goto jS
	}
	Iw = 0
jT:
	if Iw != 0 {
		goto dX
	}
	aAv = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+45)))
	if aAv&4 == 0 {
		goto dX
	}
	aAw = *(*int32)(unsafe.Add(a, uint32(b9&-1048576)+32))
	Ix = *(*int32)(unsafe.Add(a, uint32(aAw)+1316))
	hs = *(*int32)(unsafe.Add(a, uint32(Ix)+24))
	Iy = int32(*(*uint8)(unsafe.Add(a, uint32(Ix)+16)))
	Iz = 32 - Iy
	if hs != 0 {
		goto jU
	}
	IA = 0
jV:
	IB = 2
	qB = hs + IA<<(uint(IB)%32)
	qC = b9 * -480352335
	qD = int32(uint32(qC) >> (uint(Iy) % 32))
	qE = qB + qD<<3
	IC = *(*int32)(unsafe.Add(a, uint32(hs+qD<<(uint(IB)%32))))
	if IC == 0 {
		ht = qE
		goto aS
	}
	if qC == IC&-2 {
		goto jW
	}
jX:
	ID = -1
	IE = int32(int64(ID<<(uint(Iz)%32)) ^ int64(ID))
	qF = IE & (qD + 1)
	IF = qB + qF<<3
	IG = *(*int32)(unsafe.Add(a, uint32(hs+qF<<2)))
	if IG == 0 {
		ht = IF
		goto aS
	}
	IH = qF
	qG = 2
	qH = IF
	II = IG
jY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if qC == II&-2 {
		goto jZ
	}
j0:
	qI = (IH + qG) & IE
	IJ = qB + qI<<3
	IK = *(*int32)(unsafe.Add(a, uint32(hs+qI<<2)))
	if IK != 0 {
		IH = qI
		qG = qG + 1
		qH = IJ
		II = IK
		goto jY
	}
	ht = IJ
aS:
	IL = *(*int32)(unsafe.Add(a, uint32(ht)+4))
	IM = *(*int32)(unsafe.Add(a, uint32(b9)+52))
	if IM != 0 {
		goto j1
	}
	IN = 0
j2:
	kK = Iu - IN
	qJ = *(*int32)(unsafe.Add(a, uint32(IL)))
	qK = *(*int32)(unsafe.Add(a, uint32(IL)+4))
	if qK != 0 {
		goto j3
	}
	kL = qJ
j4:
	if kL == qJ+qK<<4 {
		goto j5
	}
	aAB = *(*int32)(unsafe.Add(a, uint32(kL)))
	if aAB == kK {
		goto j6
	}
	IP = 0
j7:
	qR = IP
j8:
	bso = *(*int64)(unsafe.Add(a, uint32(qR)+8))
	*(*int64)(unsafe.Add(a, uint32(qR)+8)) = bso + 1
dX:
	aAC = *(*int32)(unsafe.Add(a, uint32(ac)+412))
	qS = aAC
	qT = 1
dY:
	d = l0
	kM = qT
	b = ac
	e = ac + 312
	z = Hb
	f = ac + 328
	o = l1
	g = ac + 348
	s = Hb
	t = ao
	i = ac + 320
	k = Ik
	j = ac + 344
	l = ac + 332
	n = ac + 368
	A = ft
	h = ac + 336
	y = qS
	p = ac + 356
	u = d0
	v = d1
	q = ac + 408
	r = ac + 392
	w = ac + 340
	x = dB
bZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch kM {
	case 0:
		goto j9
	case 1:
		goto ka
	default:
	}
	aBn = *(*int32)(unsafe.Add(a, uint32(b)+416))
	I3 = *(*int32)(unsafe.Add(a, uint32(aBn)+8))
	aBo = int32(*(*uint8)(unsafe.Add(a, uint32(I3)+45)))
	if aBo&4 == 0 {
		goto dZ
	}
	aBp = *(*int32)(unsafe.Add(a, uint32(b)+412))
	m.StepsLeft = c - 1
	q4 = Fn6888(m, I3, aBp)
	a = m.M
	c = m.StepsLeft
	if q4 == 0 {
		goto dZ
	}
	bss = *(*int64)(unsafe.Add(a, uint32(q4)+8))
	*(*int64)(unsafe.Add(a, uint32(q4)+8)) = bss + 1
dZ:
	aBq = *(*int32)(unsafe.Add(a, uint32(b)+416))
	aBr = *(*int32)(unsafe.Add(a, uint32(b)+412))
	m.StepsLeft = c - 1
	d4 = Fn6497(m, b+428, d, aBq, aBr)
	a = m.M
	c = m.StepsLeft
	aBs = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	if aBs < 2 {
		goto b0
	}
	kU = d + 52
kb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aBt = *(*int32)(unsafe.Add(a, uint32(d)+88))
	aBu = int32(*(*uint8)(unsafe.Add(a, uint32(aBt)+832)))
	if aBu&1 == 0 {
		goto d0
	}
	aBv = *(*int32)(unsafe.Add(a, uint32(b)+416))
	m.StepsLeft = c - 1
	aBw = Fn2495(m, d, aBv)
	a = m.M
	c = m.StepsLeft
	if aBw != 0 {
		goto d0
	}
	aBx = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	if aBx <= 1 {
		goto b0
	}
d0:
	I4 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	I5 = *(*int32)(unsafe.Add(a, uint32(I4)+8))
	I6 = *(*int32)(unsafe.Add(a, uint32(I5)+52))
	if I6 == 0 {
		goto kc
	}
	I7 = *(*int32)(unsafe.Add(a, uint32(I6)+8))
	da = I7
	I8 = I7 + 33
kd:
	aBz = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = q
	I9 = aBz - I8
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = I9
	aBA = *(*int32)(unsafe.Add(a, uint32(da)))
	Ja = aBA + da
	Jb = int32(*(*uint8)(unsafe.Add(a, uint32(da+32))))
	Jc = int32(uint32(Jb)>>4) & 3
	if Jc != 0 {
		goto ke
	}
	Jd = da
kf:
	Je = *(*int32)(unsafe.Add(a, uint32(Jd)))
	Jf = 2
	Jg = int32(uint32(Jb)>>(uint(Jf)%32)) & 3
	if Jg != 0 {
		goto kg
	}
	Jh = da
kh:
	q5 = *(*int32)(unsafe.Add(a, uint32(Jh)))
	Ji = q5 + da
	if Ji != 0 {
		goto ki
	}
	q6 = 4
kj:
	if q6 != 0 {
		goto kk
	}
	hA = 4
kl:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hA
	Jj = Je - q5
	Jk = hA + Jj
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = Jk
	if Je == q5 {
		kV = hA
		goto d1
	}
	aBB = *(*int32)(unsafe.Add(a, uint32(b)+408))
	fA = hA
	Jl = Jj
km:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aBC = *(*int32)(unsafe.Add(a, uint32(fA+12)))
	aBD = *(*int32)(unsafe.Add(a, uint32(fA+8)))
	if uint32(I9-aBD) < uint32(aBC) {
		goto kn
	}
ko:
	Jn = 16
	q7 = fA + Jn
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = q7
	Jo = Jl - Jn
	if Jo != 0 {
		fA = q7
		Jl = Jo
		goto km
	}
	kV = q7
d1:
	Jp = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b + 504
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = I5
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = Jp
	if kV == Jk {
		J2 = Jp
		J3 = k
		goto d2
	}
	aG = kV
kp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aBG = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	switch aBG {
	case 0:
		goto kq
	case 1:
		goto kr
	case 2:
		goto ks
	case 3:
		goto kt
	case 4, 5:
		goto ai
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8598149
	base.Wasm_trap_unreachable()
	for {
	}
ib:
	axK = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(axK) < uint32(ao) {
		goto dR
	}
	goto ic
id:
	G6 = 2
	axL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	G7 = *(*int32)(unsafe.Add(a, uint32(axL)+568))
	if G7 == 0 {
		pZ = G6
		goto dO
	}
	axM = *(*int32)(unsafe.Add(a, uint32(G5)+296))
	if axM != G7 {
		pZ = G6
		goto dO
	}
	goto ie
ig:
	axN = *(*int32)(unsafe.Add(a, uint32(FH+pZ<<2)))
	if uint32(axN) < uint32(ao) {
		goto dR
	}
	goto ih
ii:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto ij
ku:
	oq = aos
	aoy = aou
	aoz = aov
	aoA = aow
	aoB = aox
	aum = aul
	goto ik
b1:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	m.G0 = aot + 560
	goto ku
bY:
	qS = ft
	qT = 2
	goto dY
jK:
	qS = ft
	qT = 0
	goto dY
kv:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8615648
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8590670
	base.Wasm_trap_unreachable()
	for {
	}
jq:
	ayG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ayH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ayI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = c - 1
	ayJ = Fn5952(m, ayG, l0, l1+12, ayH, ayI, 0)
	a = m.M
	c = m.StepsLeft
	ax = ayJ
	goto dU
jr:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p1 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	axR = m.G0
	as = axR - 48
	m.G0 = as
	fv = as + 32
	aoR = 0
	*(*int64)(unsafe.Add(a, uint32(fv))) = aoR
	*(*int64)(unsafe.Add(a, uint32(fv)+8)) = aoR
	axS = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	*(*int32)(unsafe.Add(a, uint32(aw)+24)) = axS + 1
	p2 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if p2 != 0 {
		goto kw
	}
kx:
	p3 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if p3 != 0 {
		goto ky
	}
kz:
	axV = *(*int32)(unsafe.Add(a, uint32(b5)))
	hp = 16
	Hc = *(*int32)(unsafe.Add(a, uint32(axV-hp)))
	*(*int32)(unsafe.Add(a, uint32(as)+28)) = Hc
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = l0 + 12
	axW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as + 20
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = axW
	Hd = *(*int32)(unsafe.Add(a, uint32(Hc+32)))
	axX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = as + 8
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = l0 + hp
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = Hd
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = axX
	axY = *(*int32)(unsafe.Add(a, uint32(Hd)+52))
	axZ = *(*int32)(unsafe.Add(a, uint32(axY)+8))
	He = *(*int32)(unsafe.Add(a, uint32(axZ)+16))
	Hf = *(*int32)(unsafe.Add(a, uint32(b5)))
	ax0 = *(*int32)(unsafe.Add(a, uint32(Hf-hp)))
	ax1 = *(*int32)(unsafe.Add(a, uint32(ax0+hp)))
	d2 = int32(uint32(ax1) >> (uint(hp) % 32))
	ax2 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if uint32(d2) <= uint32(ax2) {
		goto kA
	}
	ayd = *(*int32)(unsafe.Add(a, uint32(aw)+52))
	aye = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ayf = *(*int32)(unsafe.Add(a, uint32(aye)+296))
	ayg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ayh = *(*int32)(unsafe.Add(a, uint32(ayg)+568))
	if ayf == ayh {
		goto kB
	}
	Hi = 50000
kC:
	if uint32(Hi) <= uint32(ayd) {
		goto d4
	}
	Hj = p1 + 2
	kw = (d2+Hj+He)<<3 - -64
	ayi = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	if uint32(ayi) < uint32(kw) {
		goto kD
	}
	kx = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if kx == 0 {
		goto d5
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(kx)+4))
	p9 = (0-p8)&7 + p8
	qa = p9 + kw
	ayk = *(*int32)(unsafe.Add(a, uint32(kx)+8))
	if base.B2i32(uint32(ayk) < uint32(qa))|base.B2i32(uint32(qa) < uint32(p8)) != 0 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(kx)+4)) = qa
	if p9 != 0 {
		d3 = p9
		goto kE
	}
d5:
	m.StepsLeft = c - 1
	ayl = Fn2611(m, aw, kw)
	a = m.M
	c = m.StepsLeft
	qb = ayl
kF:
	if qb == 0 {
		goto d6
	}
	d3 = qb
kE:
	aym = *(*int32)(unsafe.Add(a, uint32(aw)+52))
	*(*int32)(unsafe.Add(a, uint32(aw)+52)) = aym + 1
	ky = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	Hk = ky<<3 + 16
	if Hk != 0 {
		goto kG
	}
kH:
	if ky == d2 {
		goto d7
	}
	Hl = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	Hm = d2 - ky
	Hn = Hm & 7
	Ho = 0
	if uint32(ky-d2) <= 4294967288 {
		goto kI
	}
	Hr = Ho
kJ:
	Hs = 3
	qd = Hr<<(uint(Hs)%32) + Hl<<(uint(Hs)%32) + d3 + 16
	Ht = Hn
kK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(qd))) = -523986010112
	Hu = Ht - 1
	if Hu != 0 {
		qd = qd + 8
		Ht = Hu
		goto kK
	}
d7:
	if p1 != 0 {
		goto kL
	}
kM:
	Hw = 3
	aB = d3 + Hj<<(uint(Hw)%32) + d2<<(uint(Hw)%32)
	Hx = d3 + 16
kN:
	if aB == 0 {
		goto kO
	}
	bse = *(*int64)(unsafe.Add(a, uint32(as)+40))
	*(*int64)(unsafe.Add(a, uint32(aB)+56)) = bse
	bsf = *(*int64)(unsafe.Add(a, uint32(as)+32))
	*(*int64)(unsafe.Add(a, uint32(aB)+48)) = bsf
	ayq = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	ayr = *(*int32)(unsafe.Add(a, uint32(as)+28))
	kz = *(*int32)(unsafe.Add(a, uint32(as)+16))
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = kz
	Hy = 0
	Hz = base.B2i32(p1 != Hy)
	*(*int32)(unsafe.Add(a, uint32(aB))) = Hz
	*(*int32)(unsafe.Add(a, uint32(aB)+44)) = Hx
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ayq
	bsg = *(*int64)(unsafe.Add(a, uint32(ayr+24)))
	*(*int32)(unsafe.Add(a, uint32(aB)+36)) = Hy
	*(*int64)(unsafe.Add(a, uint32(aB)+28)) = 0
	*(*uint32)(unsafe.Add(a, uint32(aB)+12)) = uint32(bsg)
	ays = *(*int32)(unsafe.Add(a, uint32(kz)+12))
	ayt = *(*int32)(unsafe.Add(a, uint32(ays)))
	ayu = *(*int32)(unsafe.Add(a, uint32(ayt)))
	ayv = *(*int32)(unsafe.Add(a, uint32(ayu)+4))
	ayw = *(*int32)(unsafe.Add(a, uint32(ayv)+832))
	HA = 3
	if ayw&HA != HA {
		goto kP
	}
kQ:
	*(*int32)(unsafe.Add(a, uint32(aB))) = Hz | 64
kR:
	ayy = *(*int32)(unsafe.Add(a, uint32(kz)+52))
	ayz = *(*int32)(unsafe.Add(a, uint32(ayy)+8))
	kA = *(*int32)(unsafe.Add(a, uint32(ayz)+12))
	if kA == 0 {
		fw = aB
		goto aj
	}
	HB = kA & 7
	HC = 0
	if 8 <= uint32(kA) {
		goto kS
	}
	HF = HC
kT:
	qg = HF<<3 + aB - -64
	HG = HB
kU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(qg))) = -523986010112
	HH = HG - 1
	if HH != 0 {
		qg = qg + 8
		HG = HH
		goto kU
	}
	fw = aB
aj:
	ayC = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ayD = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(ayC))) = ayD
	ayE = *(*int32)(unsafe.Add(a, uint32(as)+20))
	ayF = *(*int32)(unsafe.Add(a, uint32(as)+24))
	*(*int32)(unsafe.Add(a, uint32(ayE))) = ayF
	m.G0 = as + 48
	ax = fw
	goto dU
kw:
	*(*int32)(unsafe.Add(a, uint32(fv))) = p2
	axT = *(*int32)(unsafe.Add(a, uint32(p2)+4))
	*(*int32)(unsafe.Add(a, uint32(fv)+4)) = axT
	goto kx
ky:
	*(*int32)(unsafe.Add(a, uint32(fv)+8)) = p3
	axU = *(*int32)(unsafe.Add(a, uint32(p3)+4))
	*(*int32)(unsafe.Add(a, uint32(fv)+12)) = axU
	goto kz
d4:
	HI = 0
	qh = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ayA = int32(*(*uint8)(unsafe.Add(a, uint32(qh)+1304)))
	ayB = 1
	*(*uint8)(unsafe.Add(a, uint32(qh)+1304)) = uint8(ayB)
	m.StepsLeft = c - 1
	Fn1069(m, l0, 135, HI)
	a = m.M
	c = m.StepsLeft
	HJ = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(HJ < 2)|base.B2i32(HJ == 3) == HI {
		goto kV
	}
kW:
	*(*uint8)(unsafe.Add(a, uint32(qh)+1304)) = uint8(ayA)
	fw = 0
	goto aj
d6:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	fw = 0
	goto aj
kA:
	ax3 = *(*int32)(unsafe.Add(a, uint32(aw)+52))
	ax4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ax5 = *(*int32)(unsafe.Add(a, uint32(ax4)+296))
	ax6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ax7 = *(*int32)(unsafe.Add(a, uint32(ax6)+568))
	if ax5 == ax7 {
		goto kX
	}
	Hg = 50000
kY:
	if uint32(Hg) <= uint32(ax3) {
		goto d4
	}
	ku = He<<3 - -64
	ax8 = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	if uint32(ax8) < uint32(ku) {
		goto kZ
	}
	kv = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if kv == 0 {
		goto d8
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(kv)+4))
	p5 = (0-p4)&7 + p4
	p6 = p5 + ku
	aya = *(*int32)(unsafe.Add(a, uint32(kv)+8))
	if base.B2i32(uint32(aya) < uint32(p6))|base.B2i32(uint32(p6) < uint32(p4)) != 0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(kv)+4)) = p6
	if p5 != 0 {
		Hh = p5
		goto k0
	}
d8:
	m.StepsLeft = c - 1
	ayb = Fn2611(m, aw, ku)
	a = m.M
	c = m.StepsLeft
	p7 = ayb
k1:
	if p7 == 0 {
		goto d6
	}
	Hh = p7
k0:
	ayc = *(*int32)(unsafe.Add(a, uint32(aw)+52))
	*(*int32)(unsafe.Add(a, uint32(aw)+52)) = ayc + 1
	aB = Hh
	Hx = Hf
	goto kN
kX:
	Hg = 51000
	goto kY
kZ:
	m.StepsLeft = c - 1
	ax9 = Fn2612(m, aw, ku)
	a = m.M
	c = m.StepsLeft
	p7 = ax9
	goto k1
kB:
	Hi = 51000
	goto kC
kD:
	m.StepsLeft = c - 1
	ayj = Fn2612(m, aw, kw)
	a = m.M
	c = m.StepsLeft
	qb = ayj
	goto kF
kG:
	ayn = *(*int32)(unsafe.Add(a, uint32(b5)))
	base.MemoryCopy(m, d3, ayn-16, Hk)
	goto kH
kI:
	b6 = d3 + Hl<<3
	Hp = Ho
k2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dC = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b6+72))) = dC
	Hq = b6 - -64
	*(*int64)(unsafe.Add(a, uint32(Hq))) = dC
	*(*int64)(unsafe.Add(a, uint32(b6+56))) = dC
	*(*int64)(unsafe.Add(a, uint32(b6+48))) = dC
	*(*int64)(unsafe.Add(a, uint32(b6+40))) = dC
	*(*int64)(unsafe.Add(a, uint32(b6+32))) = dC
	*(*int64)(unsafe.Add(a, uint32(b6+24))) = dC
	*(*int64)(unsafe.Add(a, uint32(b6+16))) = dC
	qc = Hp + 8
	if Hm&-8 != qc {
		b6 = Hq
		Hp = qc
		goto k2
	}
	if Hn == 0 {
		goto d7
	}
	Hr = qc
	goto kJ
kL:
	Hv = 3
	ayo = *(*int32)(unsafe.Add(a, uint32(b5)))
	ayp = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	bsd = *(*int64)(unsafe.Add(a, uint32(ayo+ayp<<(uint(Hv)%32))))
	*(*int64)(unsafe.Add(a, uint32(d3+d2<<(uint(Hv)%32)+16))) = bsd
	goto kM
kO:
	fw = 0
	goto aj
kP:
	ayx = *(*int32)(unsafe.Add(a, uint32(kz)+44))
	if ayx&2048 == 0 {
		goto kR
	}
	goto kQ
kS:
	HD = HC
	qe = 0
k3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c8 = aB + qe
	dD = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c8+120))) = dD
	*(*int64)(unsafe.Add(a, uint32(c8+112))) = dD
	*(*int64)(unsafe.Add(a, uint32(c8+104))) = dD
	*(*int64)(unsafe.Add(a, uint32(c8+96))) = dD
	*(*int64)(unsafe.Add(a, uint32(c8+88))) = dD
	*(*int64)(unsafe.Add(a, uint32(c8+80))) = dD
	*(*int64)(unsafe.Add(a, uint32(c8+72))) = dD
	HE = -64
	*(*int64)(unsafe.Add(a, uint32(c8-HE))) = dD
	qf = HD + 8
	if kA&-8 != qf {
		HD = qf
		qe = qe - HE
		goto k3
	}
	if HB == 0 {
		fw = aB
		goto aj
	}
	HF = qf
	goto kT
kV:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto kW
dS:
	*(*int32)(unsafe.Add(a, uint32(ac)+428)) = HK
	*(*int32)(unsafe.Add(a, uint32(ac)+436)) = qi
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac + 428
	*(*int32)(unsafe.Add(a, uint32(ac)+432)) = ac + 520
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ayV = m.G0
	HN = 32
	aY = ayV - HN
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = l0 + 16
	ayW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aY)+24)) = ayW
	kB = ac + 436
	ayX = *(*int32)(unsafe.Add(a, uint32(kB)))
	bsi = *(*int64)(unsafe.Add(a, uint32(ayX+HN)))
	*(*uint32)(unsafe.Add(a, uint32(aY)+28)) = uint32(bsi)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aY + 20
	fx = aY + 4
	aoU = 0
	*(*int64)(unsafe.Add(a, uint32(fx))) = aoU
	*(*int64)(unsafe.Add(a, uint32(fx)+8)) = aoU
	ayY = *(*int32)(unsafe.Add(a, uint32(bk)+24))
	*(*int32)(unsafe.Add(a, uint32(bk)+24)) = ayY + 1
	qj = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if qj != 0 {
		goto k4
	}
k5:
	qk = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if qk != 0 {
		goto k6
	}
k7:
	ay1 = *(*int32)(unsafe.Add(a, uint32(bk)+52))
	ay2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ay3 = *(*int32)(unsafe.Add(a, uint32(ay2)+296))
	ay4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ay5 = *(*int32)(unsafe.Add(a, uint32(ay4)+568))
	if ay3 == ay5 {
		goto k8
	}
	HO = 50000
k9:
	if uint32(HO) <= uint32(ay1) {
		goto la
	}
	ay8 = *(*int32)(unsafe.Add(a, uint32(kB)))
	HR = 16
	HS = *(*int32)(unsafe.Add(a, uint32(ay8+HR)))
	hq = int32(uint32(HS) >> (uint(HR) % 32))
	ay9 = *(*int32)(unsafe.Add(a, uint32(aY)+28))
	aza = *(*int32)(unsafe.Add(a, uint32(ay9)+52))
	azb = *(*int32)(unsafe.Add(a, uint32(aza)+8))
	azc = *(*int32)(unsafe.Add(a, uint32(azb)+16))
	kC = (hq+azc)<<3 + 112
	azd = *(*int32)(unsafe.Add(a, uint32(bk)+32))
	if uint32(azd) < uint32(kC) {
		goto lb
	}
	kD = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if kD == 0 {
		goto d9
	}
	qm = *(*int32)(unsafe.Add(a, uint32(kD)+4))
	qn = (0-qm)&7 + qm
	qo = qn + kC
	azf = *(*int32)(unsafe.Add(a, uint32(kD)+8))
	if base.B2i32(uint32(azf) < uint32(qo))|base.B2i32(uint32(qo) < uint32(qm)) != 0 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(kD)+4)) = qo
	if qn != 0 {
		c9 = qn
		goto ea
	}
d9:
	m.StepsLeft = c - 1
	azg = Fn2611(m, bk, kC)
	a = m.M
	c = m.StepsLeft
	qp = azg
lc:
	if qp != 0 {
		c9 = qp
		goto ea
	}
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	qv = 0
eb:
	azs = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	azt = *(*int32)(unsafe.Add(a, uint32(aY)+24))
	*(*int32)(unsafe.Add(a, uint32(azs))) = azt
	m.G0 = aY + 32
	Ia = qv
	goto js
k4:
	*(*int32)(unsafe.Add(a, uint32(fx))) = qj
	ayZ = *(*int32)(unsafe.Add(a, uint32(qj)+4))
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = ayZ
	goto k5
k6:
	*(*int32)(unsafe.Add(a, uint32(fx)+8)) = qk
	ay0 = *(*int32)(unsafe.Add(a, uint32(qk)+4))
	*(*int32)(unsafe.Add(a, uint32(fx)+12)) = ay0
	goto k7
k8:
	HO = 51000
	goto k9
la:
	HP = 0
	ql = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ay6 = int32(*(*uint8)(unsafe.Add(a, uint32(ql)+1304)))
	ay7 = 1
	*(*uint8)(unsafe.Add(a, uint32(ql)+1304)) = uint8(ay7)
	m.StepsLeft = c - 1
	Fn1069(m, l0, 135, HP)
	a = m.M
	c = m.StepsLeft
	HQ = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(HQ < 2)|base.B2i32(HQ == 3) == HP {
		goto ld
	}
le:
	*(*uint8)(unsafe.Add(a, uint32(ql)+1304)) = uint8(ay6)
	qv = 0
	goto eb
ld:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto le
ea:
	azh = *(*int32)(unsafe.Add(a, uint32(bk)+52))
	*(*int32)(unsafe.Add(a, uint32(bk)+52)) = azh + 1
	bsj = int64(*(*uint32)(unsafe.Add(a, uint32(kB))))
	*(*int64)(unsafe.Add(a, uint32(c9)+8)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c9))) = bsj | -498216206336
	HT = c9 + 16
	HU = hq + 4
	HV = HU & 7
	if 262144 <= uint32(HS) {
		goto lf
	}
	HY = ft
lg:
	qr = HY<<3 + c9 + 16
	HZ = HV
lh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(qr))) = -523986010112
	H0 = HZ - 1
	if H0 != 0 {
		qr = qr + 8
		HZ = H0
		goto lh
	}
li:
	qs = 3
	bl = HT + hq<<(uint(qs)%32)
	bsk = *(*int64)(unsafe.Add(a, uint32(aY)+12))
	*(*int64)(unsafe.Add(a, uint32(bl)+88)) = bsk
	bsl = *(*int64)(unsafe.Add(a, uint32(aY)+4))
	*(*int64)(unsafe.Add(a, uint32(bl)+80)) = bsl
	azi = *(*int32)(unsafe.Add(a, uint32(kB)))
	kE = *(*int32)(unsafe.Add(a, uint32(aY)+28))
	*(*int32)(unsafe.Add(a, uint32(bl)+76)) = HT
	aoV = 0
	*(*int64)(unsafe.Add(a, uint32(bl)+32)) = aoV
	*(*int32)(unsafe.Add(a, uint32(bl)+40)) = kE
	bsm = *(*int64)(unsafe.Add(a, uint32(azi+24)))
	*(*int32)(unsafe.Add(a, uint32(bl)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(bl)+60)) = aoV
	*(*uint32)(unsafe.Add(a, uint32(bl)+44)) = uint32(bsm)
	H1 = bl + 32
	azj = *(*int32)(unsafe.Add(a, uint32(kE)+12))
	azk = *(*int32)(unsafe.Add(a, uint32(azj)))
	azl = *(*int32)(unsafe.Add(a, uint32(azk)))
	azm = *(*int32)(unsafe.Add(a, uint32(azl)+4))
	azn = *(*int32)(unsafe.Add(a, uint32(azm)+832))
	if azn&qs != qs {
		goto lj
	}
lk:
	*(*int32)(unsafe.Add(a, uint32(H1))) = 64
	H2 = 68
ll:
	azp = *(*int32)(unsafe.Add(a, uint32(kE)+52))
	azq = *(*int32)(unsafe.Add(a, uint32(azp)+8))
	kF = *(*int32)(unsafe.Add(a, uint32(azq)+12))
	if kF == 0 {
		goto ec
	}
	H3 = kF & 7
	H4 = 0
	if 8 <= uint32(kF) {
		goto lm
	}
	H6 = H4
ln:
	H7 = 3
	qu = H6<<(uint(H7)%32) + hq<<(uint(H7)%32) + c9 + 112
	H8 = H3
lo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(qu))) = -523986010112
	H9 = H8 - 1
	if H9 != 0 {
		qu = qu + 8
		H8 = H9
		goto lo
	}
ec:
	azr = *(*int32)(unsafe.Add(a, uint32(HL)))
	*(*int32)(unsafe.Add(a, uint32(bl)+44)) = azr
	*(*int32)(unsafe.Add(a, uint32(bl)+32)) = H2
	qv = H1
	goto eb
lb:
	m.StepsLeft = c - 1
	aze = Fn2612(m, bk, kC)
	a = m.M
	c = m.StepsLeft
	qp = aze
	goto lc
lf:
	b7 = c9
	HW = ft
lp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dE = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b7+72))) = dE
	HX = b7 - -64
	*(*int64)(unsafe.Add(a, uint32(HX))) = dE
	*(*int64)(unsafe.Add(a, uint32(b7+56))) = dE
	*(*int64)(unsafe.Add(a, uint32(b7+48))) = dE
	*(*int64)(unsafe.Add(a, uint32(b7+40))) = dE
	*(*int64)(unsafe.Add(a, uint32(b7+32))) = dE
	*(*int64)(unsafe.Add(a, uint32(b7+24))) = dE
	*(*int64)(unsafe.Add(a, uint32(b7+16))) = dE
	qq = HW + 8
	if HU&131064 != qq {
		b7 = HX
		HW = qq
		goto lp
	}
	if HV == 0 {
		goto li
	}
	HY = qq
	goto lg
lj:
	azo = *(*int32)(unsafe.Add(a, uint32(kE)+44))
	if azo&2048 == 0 {
		H2 = 4
		goto ll
	}
	goto lk
lm:
	bA = c9 + hq<<3
	H5 = H4
lq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dF = -523986010112
	*(*int64)(unsafe.Add(a, uint32(bA+168))) = dF
	*(*int64)(unsafe.Add(a, uint32(bA+160))) = dF
	*(*int64)(unsafe.Add(a, uint32(bA+152))) = dF
	*(*int64)(unsafe.Add(a, uint32(bA+144))) = dF
	*(*int64)(unsafe.Add(a, uint32(bA+136))) = dF
	*(*int64)(unsafe.Add(a, uint32(bA+128))) = dF
	*(*int64)(unsafe.Add(a, uint32(bA+120))) = dF
	*(*int64)(unsafe.Add(a, uint32(bA+112))) = dF
	qt = H5 + 8
	if kF&-8 != qt {
		bA = bA - -64
		H5 = qt
		goto lq
	}
	if H3 == 0 {
		goto ec
	}
	H6 = qt
	goto ln
jt:
	aos = l0
	aot = ac
	aou = 0
	aov = ao
	aow = d0
	aox = d1
	aul = dB
	goto d3
ju:
	azy = *(*int32)(unsafe.Add(a, uint32(Ib)))
	Ic = azy
	goto jv
jw:
	azz = *(*int32)(unsafe.Add(a, uint32(hr)+12))
	azA = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+34)))
	if azA != 0 {
		goto lr
	}
	Id = azz
ls:
	Ie = Id
	goto jx
lr:
	Id = hr
	goto ls
jy:
	*(*int32)(unsafe.Add(a, uint32(l0)+1224)) = 0
	qw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1212)) = qw + 3816
	If = *(*int32)(unsafe.Add(a, uint32(qw)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1216)) = If
	*(*int32)(unsafe.Add(a, uint32(If))) = fy
	*(*int32)(unsafe.Add(a, uint32(qw)+3820)) = fy
	azC = *(*int32)(unsafe.Add(a, uint32(l0)+1212))
	qx = base.B2i32(azC == fy)
	goto jz
jA:
	Ig = 0
	*(*int32)(unsafe.Add(a, uint32(qy))) = Ig
	if qx == Ig {
		goto kv
	}
	qz = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1212)) = qz + 3816
	Ih = *(*int32)(unsafe.Add(a, uint32(qz)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1216)) = Ih
	*(*int32)(unsafe.Add(a, uint32(Ih))) = fy
	*(*int32)(unsafe.Add(a, uint32(qz)+3820)) = fy
	goto jB
jC:
	azG = *(*int32)(unsafe.Add(a, uint32(qA)+8))
	Ij = azG + 33
	goto jD
jE:
	*(*int32)(unsafe.Add(a, uint32(ac)+424)) = 255
	goto jF
jG:
	azN = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+405)) = uint8(azN)
	azO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	azP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	azQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	m.StepsLeft = c - 1
	Fn6615(m, ac+372, azO, azP, azQ)
	a = m.M
	c = m.StepsLeft
	azR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	azS = *(*int32)(unsafe.Add(a, uint32(azR)+548))
	if azS == 0 {
		goto G
	}
	azT = *(*int32)(unsafe.Add(a, uint32(ac)+368))
	m.StepsLeft = c - 1
	azU = Fn6609(m, l0+72, l0, azT)
	a = m.M
	c = m.StepsLeft
	if azU == 0 {
		goto bY
	}
	azV = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = azV | 128
	goto G
ed:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	kH = 1
	goto bX
ee:
	aAe = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aAe | 128
	goto b2
jH:
	az0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	az1 = *(*int32)(unsafe.Add(a, uint32(az0)+548))
	if az1 == 0 {
		goto b2
	}
	m.StepsLeft = c - 1
	az2 = Fn6609(m, l0+72, l0, kG)
	a = m.M
	c = m.StepsLeft
	if az2 != 0 {
		goto ee
	}
	kH = 0
	goto bX
jI:
	Ip = *(*int32)(unsafe.Add(a, uint32(kG)+48))
	if Ip == 0 {
		goto ed
	}
	az4 = *(*int32)(unsafe.Add(a, uint32(Ip)))
	if az4 == 0 {
		goto ed
	}
	goto jJ
dV:
	aAa = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aAb = *(*int32)(unsafe.Add(a, uint32(aAa)+548))
	if aAb == 0 {
		goto b2
	}
	aAc = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	m.StepsLeft = c - 1
	aAd = Fn6609(m, l0+72, l0, aAc)
	a = m.M
	c = m.StepsLeft
	if aAd != 0 {
		goto ee
	}
	kH = 0
	goto bX
aR:
	m.StepsLeft = c - 1
	aAl = Fn2475(m, l0, ax)
	a = m.M
	c = m.StepsLeft
	if aAl == 0 {
		goto bY
	}
	goto G
jM:
	aAk = int32(*(*uint8)(unsafe.Add(a, uint32(kI)+1)))
	if aAk != 1 {
		goto G
	}
	goto aR
jN:
	aAj = int32(*(*uint8)(unsafe.Add(a, uint32(kI)+24)))
	if aAj&2 != 0 {
		goto aR
	}
	goto G
jL:
	aAi = int32(*(*uint8)(unsafe.Add(a, uint32(kI)+32)))
	if aAi&64 != 0 {
		goto aR
	}
	goto G
jO:
	aAp = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if aAp&1 == 0 {
		b9 = kJ
		goto dW
	}
	goto jP
jQ:
	aAs = *(*int32)(unsafe.Add(a, 8))
	Is = aAs
	It = 0
	goto jR
jS:
	Iw = base.B2i32(uint32(Iv) <= 12)
	goto jT
jU:
	IA = int32(1) << (uint(Iz) % 32)
	goto jV
jW:
	aAx = *(*int32)(unsafe.Add(a, uint32(qE)))
	if aAx == b9 {
		ht = qE
		goto aS
	}
	goto jX
jZ:
	aAy = *(*int32)(unsafe.Add(a, uint32(qH)))
	if aAy == b9 {
		ht = qH
		goto aS
	}
	goto j0
j1:
	aAz = *(*int32)(unsafe.Add(a, uint32(IM)+8))
	IN = aAz + 33
	goto j2
j3:
	qL = qJ
	qM = qK
lt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	qN = int32(uint32(qM) >> 1)
	IO = qL + qN<<4
	qO = *(*int32)(unsafe.Add(a, uint32(IO)))
	aAA = base.B2i32(uint32(qO) < uint32(kK))
	if uint32(qO) < uint32(kK) {
		goto lu
	}
	qP = qL
lv:
	if uint32(qO) < uint32(kK) {
		goto lw
	}
	qQ = qN
lx:
	if qQ != 0 {
		qL = qP
		qM = qQ
		goto lt
	}
	kL = qP
	goto j4
lu:
	qP = IO + 16
	goto lv
lw:
	qQ = qM + (qN ^ -1)
	goto lx
j5:
	qR = 0
	goto j8
j6:
	IP = kL
	goto j7
a:
	d = B
	kM = 2
	b = C
	e = D
	z = E
	f = F
	o = G
	g = H
	s = I
	t = J
	i = K
	k = L
	j = N
	l = O
	n = P
	A = Q
	h = R
	y = S
	p = T
	u = U
	v = V
	q = W
	r = X
	w = Y
	x = Z
	goto bZ
aT:
	d = n3
	kM = 1
	b = n4
	e = n5
	z = n6
	f = n7
	o = n8
	g = n9
	s = oa
	t = ob
	i = oc
	k = od
	j = oe
	l = of
	n = og
	A = oh
	h = oi
	y = oj
	p = ok
	u = ol
	v = om
	q = on
	r = oo
	w = op
	x = pi
	goto bZ
ef:
	Ef = *(*int32)(unsafe.Add(a, uint32(g4)+412))
	brV = int32(*(*uint8)(unsafe.Add(a, uint32(Ef))))
	if brV == 150 {
		goto ly
	}
	aor = Ef + 3
	*(*int32)(unsafe.Add(a, uint32(g4)+412)) = aor
	n3 = DV
	n4 = g4
	n5 = DW
	n6 = DX
	n7 = DY
	n8 = DZ
	n9 = D0
	oa = 1
	ob = D1
	oc = D2
	od = D3
	oe = D4
	of = D5
	og = D6
	oh = D7
	oi = D8
	oj = aor
	ok = D9
	ol = Ea
	om = Eb
	on = Ec
	oo = Ed
	op = Ee
	pi = FF
	goto aT
eg:
	if aon&1 != 0 {
		DV = DA
		g4 = DB
		DW = DC
		DX = DD
		DY = DE
		DZ = DF
		D0 = DG
		D1 = DH
		D2 = DI
		D3 = DJ
		D4 = DK
		D5 = DL
		D6 = DM
		D7 = DN
		D8 = DO
		D9 = DP
		Ea = DQ
		Eb = DR
		Ec = DS
		Ed = DT
		Ee = DU
		FF = FE
		goto ef
	}
	B = DA
	C = DB
	D = DC
	E = DD
	F = DE
	G = DF
	H = DG
	I = 0
	J = DH
	K = DI
	L = DJ
	N = DK
	O = DL
	P = DM
	Q = DN
	R = DO
	S = aoo
	T = DP
	U = DQ
	V = DR
	W = DS
	X = DT
	Y = DU
	Z = FE
	goto a
b3:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
ak:
	brT = *(*int32)(unsafe.Add(a, uint32(b)+428))
	brU = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(brT))) = brU
	goto b3
q:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
eh:
	aom = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aom
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aom
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
ei:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
lz:
	FD = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = FD
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = FD
	m.StepsLeft = c - 1
	brO = Fn6741(m, d, e)
	a = m.M
	c = m.StepsLeft
	if brO == 0 {
		goto ej
	}
	m.StepsLeft = c - 1
	brP = Fn6749(m, d, i)
	a = m.M
	c = m.StepsLeft
	if brP == 0 {
		goto ej
	}
	bvU = *(*int64)(unsafe.Add(a, uint32(b)+312))
	auj = bvU
lA:
	aoh = *(*int32)(unsafe.Add(a, uint32(b)+408))
	Dv = 8
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aoh + Dv
	*(*int64)(unsafe.Add(a, uint32(aoh))) = auj
	aoi = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aoi + Dv
	bvV = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(aoi))) = bvV
	aoj = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aoj + Dv
	*(*int64)(unsafe.Add(a, uint32(aoj))) = -515396075519
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = 0
	Dw = d + 1104
	brQ = *(*int32)(unsafe.Add(a, uint32(d)+1104))
	if Dw == brQ {
		goto lB
	}
lC:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	Dy = d + 1128
	brR = *(*int32)(unsafe.Add(a, uint32(d)+1128))
	if Dy == brR {
		goto lD
	}
lE:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = 0
	auk = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = auk
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = auk
	brS = *(*int32)(unsafe.Add(a, uint32(b)+412))
	n3 = d
	n4 = b
	n5 = e
	n6 = cA
	n7 = f
	n8 = o
	n9 = g
	oa = s
	ob = t
	oc = i
	od = k
	oe = j
	of = l
	og = n
	oh = cA
	oi = h
	oj = brS
	ok = p
	ol = u
	om = v
	on = q
	oo = r
	op = w
	pi = x
	goto aT
lF:
	brN = *(*int32)(unsafe.Add(a, uint32(b)+412))
	n3 = d
	n4 = b
	n5 = e
	n6 = cA
	n7 = f
	n8 = o
	n9 = g
	oa = s
	ob = t
	oc = i
	od = k
	oe = j
	of = l
	og = n
	oh = cA
	oi = h
	oj = brN
	ok = p
	ol = u
	om = v
	on = q
	oo = r
	op = w
	pi = x
	goto aT
r:
	d = eR
	kM = 0
	b = eS
	e = eT
	z = eU
	f = eV
	o = eW
	g = eX
	s = eY
	t = eZ
	i = e0
	k = e1
	j = e2
	l = e3
	n = e4
	A = e5
	h = e6
	y = e7
	p = e8
	u = e9
	v = fa
	q = fb
	r = fc
	w = fd
	x = fs
	goto bZ
ek:
	brC = *(*int32)(unsafe.Add(a, uint32(d4)+16))
	brD = *(*int32)(unsafe.Add(a, uint32(d4)+20))
	*(*int32)(unsafe.Add(a, uint32(brC))) = brD
	brE = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	brF = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	*(*int32)(unsafe.Add(a, uint32(brE))) = brF
	cA = 1
	switch aod - cA {
	case 0:
		goto lG
	case 1:
		goto lF
	case 2:
		goto lz
	default:
		eR = d
		eS = b
		eT = e
		eU = cA
		eV = f
		eW = o
		eX = g
		eY = s
		eZ = t
		e0 = i
		e1 = k
		e2 = j
		e3 = l
		e4 = n
		e5 = cA
		e6 = h
		e7 = y
		e8 = p
		e9 = u
		fa = v
		fb = q
		fc = r
		fd = w
		fs = x
		goto r
	}
el:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aoa
	brv = *(*int32)(unsafe.Add(a, uint32(Dt)+8))
	brw = *(*int32)(unsafe.Add(a, uint32(brv)+52))
	brx = *(*int32)(unsafe.Add(a, uint32(brw)+8))
	bry = *(*int32)(unsafe.Add(a, uint32(brx)+12))
	aoc = 3
	brz = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = Dt + bry<<(uint(aoc)%32) + brz<<(uint(aoc)%32) - -64
	brA = *(*int32)(unsafe.Add(a, uint32(b)+504))
	brB = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(brA))) = brB
	aod = aob
	goto ek
kq:
	brm = *(*int32)(unsafe.Add(a, uint32(b)+416))
	brn = *(*int32)(unsafe.Add(a, uint32(brm)+8))
	bro = *(*int32)(unsafe.Add(a, uint32(brn)+52))
	brp = *(*int32)(unsafe.Add(a, uint32(bro)+8))
	brq = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	m.StepsLeft = c - 1
	Fn5165(m, d, d4, brp+brq+32)
	a = m.M
	c = m.StepsLeft
	brr = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	brs = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	an7 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	brt = *(*int32)(unsafe.Add(a, uint32(an7)+8))
	an8 = *(*int32)(unsafe.Add(a, uint32(brt)+52))
	if an8 != 0 {
		goto lH
	}
	an9 = 0
lI:
	aoa = brs + (an9 + brr)
	Dt = an7
	aob = 2
	goto el
kr:
	brd = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bre = *(*int32)(unsafe.Add(a, uint32(brd)+8))
	brf = *(*int32)(unsafe.Add(a, uint32(bre)+52))
	brg = *(*int32)(unsafe.Add(a, uint32(brf)+8))
	brh = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	m.StepsLeft = c - 1
	Fn5165(m, d, d4, brg+brh+32)
	a = m.M
	c = m.StepsLeft
	bri = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	brj = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	an4 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	brk = *(*int32)(unsafe.Add(a, uint32(an4)+8))
	an5 = *(*int32)(unsafe.Add(a, uint32(brk)+52))
	if an5 != 0 {
		goto lJ
	}
	an6 = 0
lK:
	aoa = brj + (an6 + bri)
	Dt = an4
	aob = 3
	goto el
b4:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+416))
	jH = eP & -4
	bqO = *(*int32)(unsafe.Add(a, uint32(b)+412))
	switch eP&3 - 1 {
	case 0:
		goto lL
	case 1:
		goto lM
	case 2:
		goto lN
	default:
	}
	bq4 = int32(*(*uint8)(unsafe.Add(a, uint32(jH))))
	if bq4&64 != 0 {
		goto aU
	}
	g3 = eP
	jI = eO
aV:
	bq9 = *(*int32)(unsafe.Add(a, uint32(g3)+8))
	bra = *(*int32)(unsafe.Add(a, uint32(bq9)+52))
	brb = *(*int32)(unsafe.Add(a, uint32(bra)+8))
	brc = *(*int32)(unsafe.Add(a, uint32(brb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = g3 + brc<<3 - -64
	aod = jI ^ 1
	goto ek
b0:
	bqg = *(*int32)(unsafe.Add(a, uint32(b)+412))
	anv = *(*int32)(unsafe.Add(a, uint32(b)+416))
	anw = *(*int32)(unsafe.Add(a, uint32(anv)+8))
	anx = *(*int32)(unsafe.Add(a, uint32(anw)+52))
	if anx == 0 {
		goto lO
	}
	anz = *(*int32)(unsafe.Add(a, uint32(anx)+8))
	dA = anz
	anA = anz + 33
lP:
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = q
	anB = bqg - anA
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = anB
	bqi = *(*int32)(unsafe.Add(a, uint32(dA)))
	anC = bqi + dA
	anD = int32(*(*uint8)(unsafe.Add(a, uint32(dA+32))))
	anE = int32(uint32(anD)>>4) & 3
	if anE != 0 {
		goto lQ
	}
	anF = dA
lR:
	anG = *(*int32)(unsafe.Add(a, uint32(anF)))
	anH = 2
	anI = int32(uint32(anD)>>(uint(anH)%32)) & 3
	if anI != 0 {
		goto lS
	}
	anJ = dA
lT:
	Dk = *(*int32)(unsafe.Add(a, uint32(anJ)))
	anK = Dk + dA
	if anK != 0 {
		goto lU
	}
	Dl = 4
lV:
	if Dl != 0 {
		goto lW
	}
	jG = 4
lX:
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jG
	anL = anG - Dk
	Dm = jG + anL
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = Dm
	if anG == Dk {
		nS = jG
		goto em
	}
	bqj = *(*int32)(unsafe.Add(a, uint32(b)+408))
	g0 = jG
	anM = anL
lY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bqk = *(*int32)(unsafe.Add(a, uint32(g0+12)))
	bql = *(*int32)(unsafe.Add(a, uint32(g0+8)))
	if uint32(anB-bql) < uint32(bqk) {
		goto lZ
	}
l0:
	anO = 16
	Dn = g0 + anO
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = Dn
	anP = anM - anO
	if anP != 0 {
		g0 = Dn
		anM = anP
		goto lY
	}
	nS = Dn
em:
	anQ = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b + 536
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = anw
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = anQ
	if nS != Dm {
		goto l1
	}
	anZ = anQ
	an0 = k
l2:
	*(*int32)(unsafe.Add(a, uint32(an0))) = anZ
	bqN = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	if bqN != 1 {
		eO = 0
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = 0
	eO = 1
	goto b4
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 25452840
	bpB = *(*int32)(unsafe.Add(a, uint32(b)+300))
	bpC = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(bpB))) = bpC
	bpD = *(*int32)(unsafe.Add(a, uint32(b)+360))
	bpE = *(*int32)(unsafe.Add(a, uint32(b)+364))
	*(*int32)(unsafe.Add(a, uint32(bpD))) = bpE
	and = *(*int32)(unsafe.Add(a, uint32(b)+416))
	ane = *(*int32)(unsafe.Add(a, uint32(b)+420))
	if and != ane {
		goto l3
	}
	nP = ane
l4:
	if nP != 0 {
		goto l5
	}
l6:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+372))
	bpV = *(*int32)(unsafe.Add(a, uint32(b)+380))
	*(*int32)(unsafe.Add(a, uint32(bT)+132)) = bpV
	bpW = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(bT)+1228)) = bpW
	bpX = *(*int32)(unsafe.Add(a, uint32(b)+396))
	De = bT + 1212
	bpY = *(*int32)(unsafe.Add(a, uint32(bT)+1212))
	if De == bpY {
		goto l7
	}
	anq = bT
l8:
	*(*int32)(unsafe.Add(a, uint32(bT)+1224)) = bpX
	bp0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+404)))
	*(*uint8)(unsafe.Add(a, uint32(anq)+1232)) = uint8(bp0)
	bp1 = m.G0
	nQ = bp1 - 16
	m.G0 = nQ
	jE = *(*int32)(unsafe.Add(a, uint32(r)))
	if jE != 0 {
		goto l9
	}
ma:
	m.G0 = nQ + 16
	aos = d
	aot = b
	aou = nO
	aov = t
	aow = u
	aox = v
	aul = x
	goto d3
b5:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+420))
	bpv = int32(*(*uint8)(unsafe.Add(a, uint32(jD))))
	if bpv&16 == 0 {
		goto mb
	}
mc:
	bpw = *(*int32)(unsafe.Add(a, uint32(o)))
	switch bpw {
	case 0:
		goto md
	case 1:
		goto me
	default:
	}
	bpA = *(*int32)(unsafe.Add(a, uint32(o)+28))
	bvO = *(*int64)(unsafe.Add(a, uint32(jD)+16))
	*(*int64)(unsafe.Add(a, uint32(bpA))) = bvO
en:
	nO = 1
	goto aW
aX:
	m.StepsLeft = c - 1
	bps = Fn2489(m, d, kN, J4, z)
	a = m.M
	c = m.StepsLeft
	bpt = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bpu = *(*int32)(unsafe.Add(a, uint32(b)+412))
	m.StepsLeft = c - 1
	Fn5951(m, bpt, d, bpu)
	a = m.M
	c = m.StepsLeft
	if bps != 0 {
		goto b5
	}
	nO = 0
	goto aW
mf:
	aa = aBl | aBm
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	J8 = 2
	aDH = *(*int32)(unsafe.Add(a, uint32(aa<<(uint(J8)%32))+uint32(_consts[7])))
	switch aDH - J8 {
	case 0:
		goto mg
	case 1:
		goto mh
	case 2:
		goto mi
	case 3:
		goto mj
	case 4:
		goto mk
	case 5:
		goto ml
	case 6:
		goto mm
	case 7:
		goto mn
	case 8:
		goto mo
	case 9:
		goto mp
	case 10:
		goto mq
	case 11:
		goto mr
	case 12:
		goto ms
	case 13:
		goto mt
	case 14:
		goto mu
	case 15:
		goto mv
	case 16:
		goto eo
	case 17:
		goto mw
	case 18:
		goto ep
	case 19:
		goto mx
	case 20:
		goto my
	case 21:
		goto mz
	case 22:
		goto mA
	case 23:
		goto mB
	case 24:
		goto mC
	case 25:
		goto mD
	case 26:
		goto mE
	case 27:
		goto mF
	case 28:
		goto mG
	case 29:
		goto mH
	case 30:
		goto mI
	case 31:
		goto mJ
	case 32:
		goto mK
	case 33:
		goto mL
	case 34:
		goto mM
	case 35:
		goto mN
	case 36:
		goto mO
	case 37:
		goto mP
	case 38:
		goto mQ
	case 39:
		goto mR
	case 40:
		goto mS
	case 41:
		goto mT
	case 42:
		goto mU
	case 43:
		goto mV
	case 44:
		goto mW
	case 45:
		goto mX
	case 46:
		goto mY
	case 47:
		goto mZ
	case 48:
		goto m0
	case 49:
		goto m1
	case 50:
		goto m2
	case 51:
		goto m3
	case 52:
		goto m4
	case 53:
		goto m5
	case 54:
		goto m6
	case 55:
		goto m7
	case 56:
		goto m8
	case 57:
		goto m9
	case 58:
		goto na
	case 59:
		goto nb
	case 60:
		goto nc
	case 61:
		goto nd
	case 62:
		goto ne
	case 63:
		goto nf
	case 64:
		goto ng
	case 65:
		goto nh
	case 66:
		goto ni
	case 67:
		goto nj
	case 68:
		goto nk
	case 69:
		goto nl
	case 70:
		goto nm
	case 71:
		goto nn
	case 72:
		goto no
	case 73:
		goto np
	case 74:
		goto nq
	case 75:
		goto nr
	case 76:
		goto ns
	case 77:
		goto nt
	case 78:
		goto nu
	case 79:
		goto nv
	case 80:
		goto nw
	case 81:
		goto nx
	case 82:
		goto ny
	case 83:
		goto nz
	case 84:
		goto nA
	case 85:
		goto nB
	case 86:
		goto nC
	case 87:
		goto nD
	case 88:
		goto nE
	case 89:
		goto nF
	case 90:
		goto nG
	case 91:
		goto nH
	case 92:
		goto nI
	case 93:
		goto nJ
	case 94:
		goto nK
	case 95:
		goto nL
	case 96:
		goto nM
	case 97:
		goto al
	case 98:
		goto nN
	case 99:
		goto nO
	case 100:
		goto nP
	case 101:
		goto nQ
	case 102:
		goto nR
	case 103:
		goto nS
	case 104:
		goto nT
	case 105:
		goto nU
	case 106:
		goto nV
	case 107:
		goto nW
	case 108:
		goto nX
	case 109:
		goto nY
	case 110:
		goto nZ
	case 111:
		goto n0
	case 112:
		goto n1
	case 113:
		goto n2
	case 114:
		goto n3
	case 115:
		goto n4
	case 116:
		goto n5
	case 117:
		goto n6
	case 118:
		goto n7
	case 119:
		goto n8
	case 120:
		goto n9
	case 121:
		goto oa
	case 122:
		goto ob
	case 123:
		goto oc
	case 124:
		goto od
	case 125:
		goto oe
	case 126:
		goto of
	case 127:
		goto og
	case 128:
		goto oh
	case 129:
		goto oi
	case 130:
		goto oj
	case 131:
		goto ok
	case 132:
		goto ol
	case 133:
		goto om
	case 134:
		goto on
	case 135:
		goto oo
	case 136:
		goto op
	case 137:
		goto oq
	case 138:
		goto or
	case 139:
		goto os
	case 140:
		goto ot
	case 141:
		goto ou
	case 142:
		goto ov
	case 143:
		goto ow
	case 144:
		goto ox
	case 145:
		goto oy
	case 146:
		goto oz
	case 147:
		goto oA
	case 148:
		goto oB
	case 149:
		goto oC
	case 150:
		goto oD
	case 151:
		goto oE
	case 152:
		goto oF
	case 153:
		goto oG
	case 154:
		goto oH
	case 155:
		goto oI
	case 156:
		goto oJ
	case 157:
		goto oK
	case 158:
		goto oL
	case 159:
		goto oM
	case 160:
		goto oN
	case 161:
		goto oO
	case 162:
		goto oP
	case 163:
		goto oQ
	case 164:
		goto oR
	case 165:
		goto oS
	case 166:
		goto oT
	case 167:
		goto oU
	case 168:
		goto oV
	case 169:
		goto oW
	case 170:
		goto oX
	case 171:
		goto oY
	case 172:
		goto oZ
	case 173:
		goto o0
	case 174:
		goto o1
	case 175:
		goto o2
	case 176:
		goto o3
	case 177:
		goto o4
	case 178:
		goto o5
	case 179:
		goto o6
	case 180:
		goto o7
	case 181:
		goto o8
	case 182:
		goto o9
	case 183:
		goto pa
	case 184:
		goto pb
	case 185:
		goto pc
	case 186:
		goto pd
	case 187:
		goto pe
	case 188:
		goto pf
	case 189:
		goto pg
	case 190:
		goto ph
	case 191:
		goto pi
	case 192:
		goto pj
	case 193:
		goto pk
	case 194:
		goto pl
	case 195:
		goto pm
	case 196:
		goto pn
	case 197:
		goto po
	case 198:
		goto pp
	case 199:
		goto pq
	case 200:
		goto pr
	case 201:
		goto ps
	case 202:
		goto pt
	default:
	}
	aDI = *(*int32)(unsafe.Add(a, uint32(b)+412))
	J9 = int32(*(*uint8)(unsafe.Add(a, uint32(aDI))))
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	rx = *(*int32)(unsafe.Add(a, uint32(k5)+44))
	if rx&1024 != 0 {
		cb = k5
		ry = rx
		goto eq
	}
	aDJ = *(*int32)(unsafe.Add(a, uint32(d)+88))
	aDK = int32(*(*uint8)(unsafe.Add(a, uint32(aDJ)+832)))
	if aDK&4 == 0 {
		goto pu
	}
pv:
	m.StepsLeft = c - 1
	aDM = Fn6885(m, k5, d)
	a = m.M
	c = m.StepsLeft
	if aDM == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	Ka = *(*int32)(unsafe.Add(a, uint32(b)+368))
	aDN = *(*int32)(unsafe.Add(a, uint32(Ka)+44))
	cb = Ka
	ry = aDN
eq:
	Kb = ry & 2048
	Kc = 0
	aDO = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aDP = *(*int32)(unsafe.Add(a, uint32(aDO)))
	aDQ = *(*int32)(unsafe.Add(a, uint32(aDP)))
	aDR = *(*int32)(unsafe.Add(a, uint32(aDQ)+4))
	aDS = *(*int32)(unsafe.Add(a, uint32(aDR)+832))
	Kd = 3
	if base.B2i32(Kb == Kc)&base.B2i32(aDS&Kd != Kd) == Kc {
		goto pw
	}
px:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 0
	aa = J9
	goto b
py:
	if A != 0 {
		goto pz
	}
	if z != 0 {
		goto b5
	}
	nO = 0
	goto aW
ka:
	ag = d + 32
	aBk = m.G1
	q3 = aBk + 172
	ad = d + 48
	hz = d + 72
	ap = d + 12
	kT = d + 24
	aBl = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aBm = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ab = b + 528
	ah = b + 436
	I2 = b + 216
	goto mf
j9:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+420))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if kN == bB {
		goto py
	}
	if A != 0 {
		goto pA
	}
	a9 = bB
	fz = z
pB:
	aAZ = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aAZ
	IT = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	qZ = *(*int32)(unsafe.Add(a, uint32(IT)+48))
	if qZ == 0 {
		goto c
	}
	aA0 = *(*int32)(unsafe.Add(a, uint32(IT)+52))
	aA1 = *(*int32)(unsafe.Add(a, uint32(aA0)+8))
	IU = *(*int32)(unsafe.Add(a, uint32(aA1)+20))
	aA2 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	if uint32(aA2) <= uint32(IU) {
		goto c
	}
	aA3 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	q0 = *(*int32)(unsafe.Add(a, uint32(aA3)+112))
	aA4 = *(*int32)(unsafe.Add(a, uint32(a9)))
	aA5 = *(*int32)(unsafe.Add(a, uint32(a9)+36))
	IV = qZ + 8
	if IV != 0 {
		goto pC
	}
	q1 = 4
pD:
	if q1 != 0 {
		goto pE
	}
	IW = 4
pF:
	aA6 = *(*int32)(unsafe.Add(a, uint32(IU<<2+IW)))
	aA7 = int32(*(*uint8)(unsafe.Add(a, uint32(aA6&-8)+4)))
	if aA7 != 14 {
		goto pG
	}
	IX = 0
pH:
	IY = 3
	IZ = aA5 - IX<<(uint(IY)%32) - aA4&1<<(uint(IY)%32) - 8
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = IZ
	aA9 = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = aA9
	aBa = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if aBa&16 != 0 {
		goto pI
	}
	aoY = -523986010112
	*(*int64)(unsafe.Add(a, uint32(a9)+16)) = aoY
	aBb = *(*int32)(unsafe.Add(a, uint32(b)+408))
	I0 = aBb
	aoZ = aoY
pJ:
	*(*int64)(unsafe.Add(a, uint32(I0-8))) = aoZ
	aBc = *(*int32)(unsafe.Add(a, uint32(q0)+52))
	*(*int32)(unsafe.Add(a, uint32(q0)+52)) = aBc - 1
	bsq = *(*int64)(unsafe.Add(a, uint32(a9)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bsq
	bsr = *(*int64)(unsafe.Add(a, uint32(a9)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bsr
	m.StepsLeft = c - 1
	Fn2614(m, q0, b+32)
	a = m.M
	c = m.StepsLeft
	kR = *(*int32)(unsafe.Add(a, uint32(d)+88))
	aBd = *(*int32)(unsafe.Add(a, uint32(b)+416))
	q2 = *(*int32)(unsafe.Add(a, uint32(aBd)+8))
	aBe = *(*int32)(unsafe.Add(a, uint32(q2)+12))
	aBf = *(*int32)(unsafe.Add(a, uint32(aBe)))
	aBg = *(*int32)(unsafe.Add(a, uint32(aBf)))
	kS = *(*int32)(unsafe.Add(a, uint32(aBg)+4))
	if kR == kS {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = kS
	if kS != 0 {
		goto pK
	}
	I1 = 0
pL:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = I1
	if kR == 0 {
		goto er
	}
	aBi = *(*int32)(unsafe.Add(a, uint32(kR)+792))
	*(*int32)(unsafe.Add(a, uint32(kR)+792)) = aBi - 1
er:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = q2
	aBj = int32(*(*uint8)(unsafe.Add(a, uint32(q2)+45)))
	if aBj&12 == 0 {
		goto pM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 255
	if fz != 0 {
		DV = d
		g4 = b
		DW = e
		DX = fz
		DY = f
		DZ = o
		D0 = g
		D1 = t
		D2 = i
		D3 = k
		D4 = j
		D5 = l
		D6 = n
		D7 = A
		D8 = h
		D9 = p
		Ea = u
		Eb = v
		Ec = q
		Ed = r
		Ee = w
		FF = x
		goto ef
	}
	B = d
	C = b
	D = e
	E = fz
	F = f
	G = o
	H = g
	I = 0
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
pA:
	hu = bB & -4
	hv = *(*int32)(unsafe.Add(a, uint32(b)+412))
	switch bB&3 - 1 {
	case 0:
		goto pN
	case 1:
		goto pO
	case 2:
		goto pP
	default:
	}
	aAS = int32(*(*uint8)(unsafe.Add(a, uint32(hu))))
	if aAS&64 != 0 {
		goto aY
	}
	hw = bB
	hx = hv
	hy = z
aZ:
	m.StepsLeft = c - 1
	Fn5951(m, hw, d, hx)
	a = m.M
	c = m.StepsLeft
	aAY = *(*int32)(unsafe.Add(a, uint32(b)+416))
	a9 = aAY
	fz = hy
	goto pB
aY:
	m.StepsLeft = c - 1
	aAV = Fn2489(m, d, bB, hv, z)
	a = m.M
	c = m.StepsLeft
	aAW = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aAX = *(*int32)(unsafe.Add(a, uint32(b)+416))
	hw = aAX
	hx = aAW
	hy = aAV
	goto aZ
pO:
	aAU = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+1)))
	if aAU != 1 {
		hw = bB
		hx = hv
		hy = z
		goto aZ
	}
	goto aY
pP:
	aAT = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+24)))
	if aAT&2 != 0 {
		goto aY
	}
	hw = bB
	hx = hv
	hy = z
	goto aZ
pN:
	kO = *(*int32)(unsafe.Add(a, uint32(hu)+60))
	qU = kO & 3
	if 2 <= uint32(qU) {
		goto pQ
	}
	qW = kO & -4
	aAG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qW)))))
	if aAG&1 != 0 {
		goto pR
	}
	kP = qW
pS:
	aAI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kP)))))
	if aAI&1 != 0 {
		goto pT
	}
	IQ = kP
pU:
	aAK = *(*int32)(unsafe.Add(a, uint32(IQ+32)))
	qX = aAK
es:
	aAL = int32(*(*uint8)(unsafe.Add(a, uint32(qX)+40)))
	if aAL&1 == 0 {
		goto b6
	}
	kQ = kO & -4
	aAM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kQ)))))
	IR = aAM & 1
	if qU == 2 {
		goto pV
	}
	if IR != 0 {
		goto pW
	}
	qY = kQ
pX:
	aAO = 0
	aAP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qY)))))
	if aAP&1 == aAO {
		goto b6
	}
	IS = qY
pY:
	aAQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(IS)))))
b6:
	aAR = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+32)))
	if aAR&64 != 0 {
		goto aY
	}
	hw = bB
	hx = hv
	hy = z
	goto aZ
pQ:
	if qU == 3 {
		goto b1
	}
	qV = kO & -4
	aAD = 0
	aAE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qV)))))
	if aAE&1 == aAD {
		qX = qV
		goto es
	}
	aAF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qV)))))
	qX = aAF & -8
	goto es
pR:
	aAH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qW)))))
	kP = aAH & -8
	goto pS
pT:
	aAJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kP)))))
	IQ = aAJ & -8
	goto pU
pV:
	if IR != 0 {
		IS = kQ
		goto pY
	}
	goto b6
pW:
	aAN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kQ)))))
	qY = aAN & -8
	goto pX
pC:
	q1 = IV
	goto pD
pE:
	IW = q1
	goto pF
pG:
	aA8 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	IX = aA8
	goto pH
pI:
	bsp = *(*int64)(unsafe.Add(a, uint32(a9)+16))
	I0 = IZ
	aoZ = bsp
	goto pJ
pK:
	aBh = *(*int32)(unsafe.Add(a, uint32(kS)+4))
	I1 = aBh
	goto pL
pM:
	DA = d
	DB = b
	DC = e
	DD = fz
	DE = f
	DF = o
	DG = g
	aon = fz
	DH = t
	DI = i
	DJ = k
	DK = j
	DL = l
	DM = n
	DN = A
	DO = h
	aoo = y
	DP = p
	DQ = u
	DR = v
	DS = q
	DT = r
	DU = w
	FE = x
	goto eg
d2:
	*(*int32)(unsafe.Add(a, uint32(J3))) = J2
	eO = 0
	goto b4
pZ:
	aDn = *(*int32)(unsafe.Add(a, uint32(b)+508))
	aDo = *(*int32)(unsafe.Add(a, uint32(b)+504))
	J2 = aDn
	J3 = aDo
	goto d2
kc:
	aBy = *(*int32)(unsafe.Add(a, 8))
	da = aBy
	I8 = 0
	goto kd
ke:
	Jd = Ja - Jc<<2
	goto kf
kg:
	Jh = Ja - Jg<<(uint(Jf)%32)
	goto kh
ki:
	q6 = Ji
	goto kj
kk:
	hA = q6
	goto kl
kn:
	aBE = *(*int32)(unsafe.Add(a, uint32(fA+4)))
	aBF = *(*int32)(unsafe.Add(a, uint32(da)+12))
	Jm = 3
	if uint32(aBE) <= uint32((aBB-(I4 - -64 + aBF<<(uint(Jm)%32)))>>(uint(Jm)%32)) {
		kV = fA
		goto d1
	}
	goto ko
ai:
	aDd = *(*int32)(unsafe.Add(a, uint32(b)+496))
	kZ = aDd + 16
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kZ
	rr = *(*int32)(unsafe.Add(a, uint32(b)+500))
	if kZ == rr {
		k1 = kZ
		goto et
	}
	JZ = *(*int32)(unsafe.Add(a, uint32(b)+492))
	aDe = *(*int32)(unsafe.Add(a, uint32(b)+488))
	fC = kZ
p0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aDf = *(*int32)(unsafe.Add(a, uint32(fC+12)))
	aDg = *(*int32)(unsafe.Add(a, uint32(fC+8)))
	if uint32(aDe-aDg) < uint32(aDf) {
		goto p1
	}
p2:
	k0 = fC + 16
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = k0
	if k0 != rr {
		fC = k0
		goto p0
	}
	k1 = k0
et:
	if k1 != rr {
		aG = k1
		goto kp
	}
	goto pZ
ks:
	JR = *(*int32)(unsafe.Add(a, uint32(b)+416))
	aCU = *(*int32)(unsafe.Add(a, uint32(JR)+8))
	aCV = *(*int32)(unsafe.Add(a, uint32(aCU)+52))
	aCW = *(*int32)(unsafe.Add(a, uint32(aCV)+8))
	aCX = *(*int32)(unsafe.Add(a, uint32(aCW)+12))
	JS = 3
	aCY = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	JT = *(*int32)(unsafe.Add(a, uint32(JR+aCX<<(uint(JS)%32)+aCY<<(uint(JS)%32))+56))
	aCZ = m.G0
	kX = aCZ - 16
	m.G0 = kX
	aC0 = *(*int32)(unsafe.Add(a, uint32(JT)))
	aC1 = *(*int32)(unsafe.Add(a, uint32(aC0)))
	aC2 = *(*int32)(unsafe.Add(a, uint32(aC1)))
	if aC2 != 25515544 {
		goto eu
	}
	ao1 = *(*int64)(unsafe.Add(a, uint32(JT+16)))
	hC = base.I32_wrap_i64(ao1)
	if ao1&-4294967296 != -523986010112 {
		goto p3
	}
	a0 = 0
p4:
	aC3 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+38)))
	if aC3&8 != 0 {
		goto eu
	}
	aC4 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	JU = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(aC4))) = JU
	aC5 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	*(*int32)(unsafe.Add(a, uint32(JU)+4)) = aC5
	rq = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = rq
	*(*int32)(unsafe.Add(a, uint32(hC))) = rq
	aC6 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+38)))
	aC7 = aC6 & 253
	*(*uint8)(unsafe.Add(a, uint32(a0)+38)) = uint8(aC7)
	*(*int32)(unsafe.Add(a, uint32(kX)+12)) = rq
	m.StepsLeft = c - 1
	Fn1585(m, hC+8, kX+12)
	a = m.M
	c = m.StepsLeft
	JV = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+38)))
	if JV&4 != 0 {
		goto p5
	}
p6:
	*(*int32)(unsafe.Add(a, uint32(hC)+24)) = 0
eu:
	m.G0 = kX + 16
	goto ai
kt:
	Jq = *(*int32)(unsafe.Add(a, uint32(b)+416))
	aBH = *(*int32)(unsafe.Add(a, uint32(Jq)+8))
	aBI = *(*int32)(unsafe.Add(a, uint32(aBH)+52))
	aBJ = *(*int32)(unsafe.Add(a, uint32(aBI)+8))
	aBK = *(*int32)(unsafe.Add(a, uint32(aBJ)+12))
	Jr = 3
	aBL = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	Js = Jq + aBK<<(uint(Jr)%32) + aBL<<(uint(Jr)%32)
	by = *(*int64)(unsafe.Add(a, uint32(Js+56)))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = kU
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = by
	Jt = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = b + 472
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = Jt
	Ej = by & -4294967296
	if Ej != -515396075520 {
		goto p7
	}
	if base.I32_wrap_i64(by) != 0 {
		goto I
	}
J:
	bst = *(*int64)(unsafe.Add(a, uint32(Js+48)))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = d + 12
	*(*uint32)(unsafe.Add(a, uint32(b)+468)) = uint32(bst)
	aCe = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 460
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aCe
	aZ = b + 520
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d
	aCf = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aCf
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = d + 52
	aCg = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = aCg
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = b + 528
	*(*int32)(unsafe.Add(a, uint32(aZ)+24)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(aZ)+32)) = 0
	aCh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aZ)+28)) = aCh
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 544
	aCi = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if 2 <= aCi {
		goto p8
	}
p9:
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = 0
	rg = d + 1104
	aCm = *(*int32)(unsafe.Add(a, uint32(d)+1104))
	if rg == aCm {
		goto qa
	}
qb:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	ri = d + 1128
	aCn = *(*int32)(unsafe.Add(a, uint32(d)+1128))
	if ri == aCn {
		goto qc
	}
qd:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = 0
	m.StepsLeft = c - 1
	aCo = Fn5173(m, d, b+468, 2)
	a = m.M
	c = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, uint32(aZ)))
	aCp = *(*int32)(unsafe.Add(a, uint32(ca)+1100))
	if 1 < aCp {
		goto a0
	}
	rk = *(*int32)(unsafe.Add(a, uint32(b)+524))
	if rk == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ca)+1100)) = rk
	if rk < 2 {
		goto a0
	}
	rl = ca + 1104
	aCq = *(*int32)(unsafe.Add(a, uint32(ca)+1104))
	if rl == aCq {
		goto qe
	}
qf:
	bsv = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(ca)+1120)) = bsv
	JJ = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if JJ == 0 {
		goto a0
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	aCr = *(*int32)(unsafe.Add(a, uint32(d5)+1128))
	rn = d5 + 1128
	if aCr == rn {
		goto qg
	}
qh:
	*(*int32)(unsafe.Add(a, uint32(d5)+1140)) = JJ
a0:
	aCs = *(*int32)(unsafe.Add(a, uint32(b)+544))
	aCt = *(*int32)(unsafe.Add(a, uint32(b)+548))
	*(*int32)(unsafe.Add(a, uint32(aCs))) = aCt
	aCu = *(*int32)(unsafe.Add(a, uint32(b)+528))
	aCv = *(*int32)(unsafe.Add(a, uint32(b)+532))
	*(*int32)(unsafe.Add(a, uint32(aCu))) = aCv
	if aCo != 0 {
		goto qi
	}
	aCA = *(*int32)(unsafe.Add(a, uint32(b)+416))
	aCB = *(*int32)(unsafe.Add(a, uint32(aCA)+8))
	JL = *(*int32)(unsafe.Add(a, uint32(aCB)+52))
	if JL != 0 {
		goto qj
	}
	JM = 0
qk:
	aCD = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	JN = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	m.StepsLeft = c - 1
	Fn5165(m, d, d4, JM+aCD-(base.B2i32(uint32(JN) < 2)|base.B2i32(JN == 3)))
	a = m.M
	c = m.StepsLeft
	aCE = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	rp = *(*int32)(unsafe.Add(a, uint32(b)+416))
	aCF = *(*int32)(unsafe.Add(a, uint32(rp)+8))
	JO = *(*int32)(unsafe.Add(a, uint32(aCF)+52))
	if JO != 0 {
		goto ql
	}
	JP = 0
qm:
	aCH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aCE + (JP + aCH)
	aCI = *(*int32)(unsafe.Add(a, uint32(rp)+8))
	aCJ = *(*int32)(unsafe.Add(a, uint32(aCI)+52))
	aCK = *(*int32)(unsafe.Add(a, uint32(aCJ)+8))
	aCL = *(*int32)(unsafe.Add(a, uint32(aCK)+12))
	JQ = 3
	aCM = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = rp + aCL<<(uint(JQ)%32) + aCM<<(uint(JQ)%32) - -64
	aCN = *(*int32)(unsafe.Add(a, uint32(b)+460))
	aCO = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(aCN))) = aCO
	aCP = *(*int32)(unsafe.Add(a, uint32(b)+472))
	aCQ = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(aCP))) = aCQ
	aCR = *(*int32)(unsafe.Add(a, uint32(b)+504))
	aCS = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(aCR))) = aCS
	aCT = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	if 1 < aCT {
		goto kb
	}
	goto b0
I:
	*(*int32)(unsafe.Add(a, uint32(kU))) = Jt
	goto ai
p7:
	if Ej != -541165879296 {
		goto qn
	}
	if base.I32_wrap_i64(by) == 0 {
		goto J
	}
	goto I
qo:
	if by&-17179869184 == -532575944704 {
		goto J
	}
	if uint64(by) <= 18446743528248705023 {
		goto qp
	}
	ao0 = int64(uint64(by+498216206336) >> 32)
	if uint64(ao0) <= 3 {
		goto qq
	}
	goto H
qn:
	if Ej != -506806140928 {
		goto qo
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8621217
	base.Wasm_trap_unreachable()
	for {
	}
qp:
	auv = base.F64_reinterpret_i64(by)
	auw = float64(0)
	if base.F64_gt(auv, auw)|base.F64_lt(auv, auw) == 0 {
		goto J
	}
	goto I
qr:
	aCd = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(by))+4))
	if aCd != 0 {
		goto I
	}
	goto J
qs:
	hB = base.I32_wrap_i64(by)
	q8 = *(*int32)(unsafe.Add(a, uint32(hB)))
	aBN = int32(*(*uint8)(unsafe.Add(a, uint32(q8)+4)))
	if aBN&48 != 0 {
		rb = q8
		goto ev
	}
	aBO = *(*int32)(unsafe.Add(a, uint32(hB)+8))
	aBP = *(*int32)(unsafe.Add(a, uint32(aBO)+4))
	if aBP != 25437567 {
		rb = q8
		goto ev
	}
	Ju = *(*int32)(unsafe.Add(a, uint32(hB)))
	aBQ = int32(*(*uint8)(unsafe.Add(a, uint32(Ju)+4)))
	if aBQ&48 != 0 {
		kW = hB
		goto b7
	}
	fB = hB
	Jv = Ju
qt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aBR = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	aBS = *(*int32)(unsafe.Add(a, uint32(aBR)+4))
	if aBS != 25437567 {
		kW = fB
		goto b7
	}
	aBT = *(*int32)(unsafe.Add(a, uint32(fB&-1048576)+4))
	aBU = *(*int32)(unsafe.Add(a, uint32(aBT)+672))
	aBV = *(*int32)(unsafe.Add(a, uint32(Jv)))
	aBW = *(*int32)(unsafe.Add(a, uint32(aBV)))
	if aBU == aBW {
		kW = fB
		goto b7
	}
	bm = *(*int32)(unsafe.Add(a, uint32(fB+16)))
	if bm == 0 {
		goto K
	}
	q9 = bm & -1048576
	aBX = *(*int32)(unsafe.Add(a, uint32(q9)))
	if aBX != 0 {
		goto K
	}
	Jw = q9 - -64
	aBY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Jw+int32(uint32(bm)>>6)&16380-256)))))
	Jx = int32(uint32(bm) >> 3)
	if int32(uint32(aBY)>>(uint(Jx)%32))&1 != 0 {
		goto K
	}
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+32))
	aBZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ra)+8))))
	if aBZ != 0 {
		goto qu
	}
	aB3 = *(*int32)(unsafe.Add(a, uint32(ra)+12))
	if aB3 == 1 {
		goto K
	}
	JB = 1
	JC = Jx&131071 + JB
	aB4 = 0
	aB5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Jw+int32(uint32(JC)>>3)&32764-256)))))
	if int32(uint32(aB5)>>(uint(JC)%32))&JB == aB4 {
		goto K
	}
	m.StepsLeft = c - 1
	Fn3593(m, bm)
	a = m.M
	c = m.StepsLeft
K:
	JD = *(*int32)(unsafe.Add(a, uint32(bm)))
	aB6 = int32(*(*uint8)(unsafe.Add(a, uint32(JD)+4)))
	if aB6&48 == 0 {
		fB = bm
		Jv = JD
		goto qt
	}
	kW = bm
b7:
	aB7 = *(*int32)(unsafe.Add(a, uint32(kW)))
	rb = aB7
ev:
	aB8 = *(*int32)(unsafe.Add(a, uint32(rb)))
	aB9 = *(*int32)(unsafe.Add(a, uint32(aB8)))
	aCa = int32(*(*uint8)(unsafe.Add(a, uint32(aB9)+4)))
	if aCa&64 != 0 {
		goto J
	}
	aCb = *(*int32)(unsafe.Add(a, uint32(b)+472))
	aCc = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(aCb))) = aCc
	goto ai
qq:
	switch base.I32_wrap_i64(ao0) - 1 {
	case 0:
		goto qr
	case 1:
	case 2:
		goto I
	default:
		goto qs
	}
	aBM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(by))+4))
	if aBM == 0 {
		goto J
	}
	goto I
qu:
	aB0 = *(*int32)(unsafe.Add(a, uint32(ra)+4))
	Jy = 7
	Jz = bm & Jy
	if Jz == Jy {
		goto qv
	}
	JA = Jz
qw:
	m.StepsLeft = c - 1
	Fn3508(m, aB0, bm&-8, JA)
	a = m.M
	c = m.StepsLeft
	goto K
qv:
	aB1 = int32(*(*uint8)(unsafe.Add(a, uint32(bm&-4096)+4)))
	aB2 = *(*int32)(unsafe.Add(a, uint32(aB1<<2)+uint32(_consts[3])))
	JA = aB2
	goto qw
p8:
	rc = d + 1104
	aCj = *(*int32)(unsafe.Add(a, uint32(d)+1104))
	if rc == aCj {
		goto qx
	}
qy:
	bsu = *(*int64)(unsafe.Add(a, uint32(d)+1120))
	*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = bsu
	re = d + 1128
	aCk = *(*int32)(unsafe.Add(a, uint32(d)+1128))
	if re == aCk {
		goto qz
	}
qA:
	aCl = *(*int32)(unsafe.Add(a, uint32(d)+1140))
	*(*int32)(unsafe.Add(a, uint32(aZ)+32)) = aCl
	goto p9
qx:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	rd = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1104)) = rd + 3936
	JE = *(*int32)(unsafe.Add(a, uint32(rd)+3940))
	*(*int32)(unsafe.Add(a, uint32(d)+1108)) = JE
	*(*int32)(unsafe.Add(a, uint32(JE))) = rc
	*(*int32)(unsafe.Add(a, uint32(rd)+3940)) = rc
	goto qy
qz:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = 0
	rf = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1128)) = rf + 3816
	JF = *(*int32)(unsafe.Add(a, uint32(rf)+3820))
	*(*int32)(unsafe.Add(a, uint32(d)+1132)) = JF
	*(*int32)(unsafe.Add(a, uint32(JF))) = re
	*(*int32)(unsafe.Add(a, uint32(rf)+3820)) = re
	goto qA
qa:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	rh = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1104)) = rh + 3936
	JG = *(*int32)(unsafe.Add(a, uint32(rh)+3940))
	*(*int32)(unsafe.Add(a, uint32(d)+1108)) = JG
	*(*int32)(unsafe.Add(a, uint32(JG))) = rg
	*(*int32)(unsafe.Add(a, uint32(rh)+3940)) = rg
	goto qb
qc:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = 0
	rj = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1128)) = rj + 3816
	JH = *(*int32)(unsafe.Add(a, uint32(rj)+3820))
	*(*int32)(unsafe.Add(a, uint32(d)+1132)) = JH
	*(*int32)(unsafe.Add(a, uint32(JH))) = ri
	*(*int32)(unsafe.Add(a, uint32(rj)+3820)) = ri
	goto qd
qe:
	*(*int64)(unsafe.Add(a, uint32(ca)+1120)) = -523986010112
	rm = *(*int32)(unsafe.Add(a, uint32(ca)+112))
	*(*int32)(unsafe.Add(a, uint32(ca)+1104)) = rm + 3936
	JI = *(*int32)(unsafe.Add(a, uint32(rm)+3940))
	*(*int32)(unsafe.Add(a, uint32(ca)+1108)) = JI
	*(*int32)(unsafe.Add(a, uint32(JI))) = rl
	*(*int32)(unsafe.Add(a, uint32(rm)+3940)) = rl
	goto qf
qg:
	*(*int32)(unsafe.Add(a, uint32(d5)+1140)) = 0
	ro = *(*int32)(unsafe.Add(a, uint32(d5)+112))
	*(*int32)(unsafe.Add(a, uint32(d5)+1128)) = ro + 3816
	JK = *(*int32)(unsafe.Add(a, uint32(ro)+3820))
	*(*int32)(unsafe.Add(a, uint32(d5)+1132)) = JK
	*(*int32)(unsafe.Add(a, uint32(JK))) = rn
	*(*int32)(unsafe.Add(a, uint32(ro)+3820)) = rn
	goto qh
qi:
	aCw = *(*int32)(unsafe.Add(a, uint32(b)+460))
	aCx = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(aCw))) = aCx
	aCy = *(*int32)(unsafe.Add(a, uint32(b)+472))
	aCz = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(aCy))) = aCz
	goto ai
qj:
	aCC = *(*int32)(unsafe.Add(a, uint32(JL)+8))
	JM = aCC + 33
	goto qk
ql:
	aCG = *(*int32)(unsafe.Add(a, uint32(JO)+8))
	JP = aCG + 33
	goto qm
p3:
	a0 = hC
	goto p4
p5:
	aC8 = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	if aC8 != 0 {
		goto qB
	}
	JY = JV
qC:
	aDc = JY & 251
	*(*uint8)(unsafe.Add(a, uint32(a0)+38)) = uint8(aDc)
	goto p6
qB:
	JW = a0 + 40
	kY = JW
qD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aC9 = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = aC9 & -2
	JX = kY + 4
	aDa = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	if uint32(JX) < uint32(JW+aDa<<2) {
		kY = JX
		goto qD
	}
	aDb = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+38)))
	JY = aDb
	goto qC
p1:
	aDh = *(*int32)(unsafe.Add(a, uint32(fC+4)))
	aDi = *(*int32)(unsafe.Add(a, uint32(JZ)))
	J0 = *(*int32)(unsafe.Add(a, uint32(JZ)+8))
	aDj = *(*int32)(unsafe.Add(a, uint32(J0)+8))
	aDk = *(*int32)(unsafe.Add(a, uint32(aDj)+52))
	aDl = *(*int32)(unsafe.Add(a, uint32(aDk)+8))
	aDm = *(*int32)(unsafe.Add(a, uint32(aDl)+12))
	J1 = 3
	if uint32(aDh) <= uint32((aDi-(J0+aDm<<(uint(J1)%32))+-64)>>(uint(J1)%32)) {
		k1 = fC
		goto et
	}
	goto p2
pz:
	hD = kN & -4
	J4 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	switch kN&3 - 1 {
	case 0:
		goto qE
	case 1:
		goto qF
	case 2:
		goto qG
	default:
	}
	aDG = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	if aDG&64 != 0 {
		goto aX
	}
b8:
	m.StepsLeft = c - 1
	Fn5951(m, bB, d, J4)
	a = m.M
	c = m.StepsLeft
	if z != 0 {
		goto b5
	}
	nO = 0
	goto aW
qF:
	aDF = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+1)))
	if aDF != 1 {
		goto b8
	}
	goto aX
qG:
	aDE = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+24)))
	if aDE&2 != 0 {
		goto aX
	}
	goto b8
qE:
	k2 = *(*int32)(unsafe.Add(a, uint32(hD)+60))
	rs = k2 & 3
	if 2 <= uint32(rs) {
		goto qH
	}
	ru = k2 & -4
	aDs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ru)))))
	if aDs&1 != 0 {
		goto qI
	}
	k3 = ru
qJ:
	aDu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k3)))))
	if aDu&1 != 0 {
		goto qK
	}
	J5 = k3
qL:
	aDw = *(*int32)(unsafe.Add(a, uint32(J5+32)))
	rv = aDw
ew:
	aDx = int32(*(*uint8)(unsafe.Add(a, uint32(rv)+40)))
	if aDx&1 == 0 {
		goto b9
	}
	k4 = k2 & -4
	aDy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k4)))))
	J6 = aDy & 1
	if rs == 2 {
		goto qM
	}
	if J6 != 0 {
		goto qN
	}
	rw = k4
qO:
	aDA = 0
	aDB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(rw)))))
	if aDB&1 == aDA {
		goto b9
	}
	J7 = rw
qP:
	aDC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J7)))))
b9:
	aDD = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+32)))
	if aDD&64 != 0 {
		goto aX
	}
	goto b8
qH:
	if rs == 3 {
		goto b1
	}
	rt = k2 & -4
	aDp = 0
	aDq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(rt)))))
	if aDq&1 == aDp {
		rv = rt
		goto ew
	}
	aDr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(rt)))))
	rv = aDr & -8
	goto ew
qI:
	aDt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ru)))))
	k3 = aDt & -8
	goto qJ
qK:
	aDv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k3)))))
	J5 = aDv & -8
	goto qL
qM:
	if J6 != 0 {
		J7 = k4
		goto qP
	}
	goto b9
qN:
	aDz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k4)))))
	rw = aDz & -8
	goto qO
ex:
	am6 = *(*int32)(unsafe.Add(a, uint32(nN)))
	bpm = *(*int32)(unsafe.Add(a, uint32(am6)))
	cz = *(*int32)(unsafe.Add(a, uint32(bpm)))
	if base.B2i32(cz == 25511560)|base.B2i32(cz == 25511672)|(base.B2i32(cz == 25511648)|base.B2i32(cz == 25511608))|(base.B2i32(cz == 25511536)|base.B2i32(cz == 25511512)|(base.B2i32(cz == 25511488)|base.B2i32(cz == 25511584)))|base.B2i32(cz == 25511464) == 0 {
		goto qQ
	}
	C8 = nN
	am8 = am6
qR:
	C9 = int32(uint32(a7Q) >> 8)
	bpo = *(*int32)(unsafe.Add(a, uint32(am8)+4))
	am9 = int32(uint32(bpo)>>6) & 31
	if uint32(C9) < uint32(am9) {
		goto qS
	}
	bpp = *(*int32)(unsafe.Add(a, uint32(C8)+8))
	ana = bpp + (C9-am9)<<3
qT:
	bvL = *(*int64)(unsafe.Add(a, uint32(ana)))
	anb = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = anb + 8
	*(*int64)(unsafe.Add(a, uint32(anb))) = bvL
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	anc = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = anc + 6
	bpq = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bpr = int32(*(*uint8)(unsafe.Add(a, uint32(anc)+6)))
	aa = bpq | bpr
	goto b
ey:
	bpg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bph = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(bpg))) = bph
	bpi = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bpj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(bpi))) = bpj
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	bpk = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bpl = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(bpk))) = bpl
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
ez:
	am1 = am0 - 16
	jC = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bo5 = int32(*(*uint8)(unsafe.Add(a, uint32(jC)+1)))
	am2 = bo5 - 154
	if uint32(am2) <= 1 {
		goto qU
	}
	*(*int64)(unsafe.Add(a, uint32(am1))) = base.I64_extend_i32_u(C5) | -515396075520
	bpd = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bpd - 8
	am5 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = am5 + 1
	bpe = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bpf = int32(*(*uint8)(unsafe.Add(a, uint32(am5)+1)))
	aa = bpe | bpf
	goto b
a1:
	bo2 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bo3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+428)))
	bo4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+429)))
	am0 = bo2
	C5 = (bo3 ^ 1) & base.B2i32(bo4 != 0)
	goto ez
qV:
	m.StepsLeft = c - 1
	bo1 = Fn5389(m, d, bd, a6, b+428)
	a = m.M
	c = m.StepsLeft
	if bo1 == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto a1
eA:
	amV = amU - 16
	jB = *(*int32)(unsafe.Add(a, uint32(b)+412))
	boQ = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+1)))
	amW = boQ - 154
	if uint32(amW) <= 1 {
		goto qW
	}
	*(*int64)(unsafe.Add(a, uint32(amV))) = base.I64_extend_i32_u(C2) | -515396075520
	boY = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = boY - 8
	amZ = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = amZ + 1
	boZ = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bo0 = int32(*(*uint8)(unsafe.Add(a, uint32(amZ)+1)))
	aa = boZ | bo0
	goto b
a2:
	boN = *(*int32)(unsafe.Add(a, uint32(b)+408))
	boO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+428)))
	boP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+429)))
	amU = boN
	C2 = boO & base.B2i32(boP != 0)
	goto eA
qX:
	m.StepsLeft = c - 1
	boM = Fn5389(m, d, a5, bc, b+428)
	a = m.M
	c = m.StepsLeft
	if boM == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto a2
eB:
	amP = amO - 16
	jA = *(*int32)(unsafe.Add(a, uint32(b)+412))
	boB = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+1)))
	amQ = boB - 154
	if uint32(amQ) <= 1 {
		goto qY
	}
	*(*int64)(unsafe.Add(a, uint32(amP))) = base.I64_extend_i32_u(CZ) | -515396075520
	boJ = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = boJ - 8
	amT = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = amT + 1
	boK = *(*int32)(unsafe.Add(a, uint32(b)+424))
	boL = int32(*(*uint8)(unsafe.Add(a, uint32(amT)+1)))
	aa = boK | boL
	goto b
a3:
	boy = *(*int32)(unsafe.Add(a, uint32(b)+408))
	boz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+428)))
	boA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+429)))
	amO = boy
	CZ = (boz ^ 1) & base.B2i32(boA != 0)
	goto eB
qZ:
	m.StepsLeft = c - 1
	box = Fn5389(m, d, a4, bb, b+428)
	a = m.M
	c = m.StepsLeft
	if box == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto a3
eC:
	amJ = amI - 16
	jz = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bom = int32(*(*uint8)(unsafe.Add(a, uint32(jz)+1)))
	amK = bom - 154
	if uint32(amK) <= 1 {
		goto q0
	}
	*(*int64)(unsafe.Add(a, uint32(amJ))) = base.I64_extend_i32_u(CW) | -515396075520
	bou = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bou - 8
	amN = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = amN + 1
	bov = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bow = int32(*(*uint8)(unsafe.Add(a, uint32(amN)+1)))
	aa = bov | bow
	goto b
a4:
	boj = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bok = int32(*(*uint8)(unsafe.Add(a, uint32(b)+428)))
	bol = int32(*(*uint8)(unsafe.Add(a, uint32(b)+429)))
	amI = boj
	CW = bok & base.B2i32(bol != 0)
	goto eC
q1:
	m.StepsLeft = c - 1
	boi = Fn5389(m, d, ba, a3, b+428)
	a = m.M
	c = m.StepsLeft
	if boi == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto a4
q2:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8592872
	base.Wasm_trap_unreachable()
	for {
	}
q3:
	bog = *(*int32)(unsafe.Add(a, uint32(b)+520))
	boh = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(bog))) = boh
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
q4:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591783
	base.Wasm_trap_unreachable()
	for {
	}
q5:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8592872
	base.Wasm_trap_unreachable()
	for {
	}
q6:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8621032
	base.Wasm_trap_unreachable()
	for {
	}
q7:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8621258
	base.Wasm_trap_unreachable()
	for {
	}
q8:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8621032
	base.Wasm_trap_unreachable()
	for {
	}
q9:
	CV = adQ
	amw = adR
ra:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cx = 16
	boe = *(*int32)(unsafe.Add(a, uint32(CV)))
	bof = *(*int32)(unsafe.Add(a, uint32(boe)))
	cy = *(*int32)(unsafe.Add(a, uint32(bof)))
	if cy == 25511464 {
		goto rb
	}
	amx = 24
rc:
	if cy == 25511584 {
		goto rd
	}
	amy = amx
re:
	if cy == 25511488 {
		goto rf
	}
	amz = amy
rg:
	if cy == 25511512 {
		goto rh
	}
	amA = amz
ri:
	if cy == 25511536 {
		goto rj
	}
	amB = amA
rk:
	if cy == 25511608 {
		goto rl
	}
	amC = amB
rm:
	if cy == 25511648 {
		goto rn
	}
	amD = amC
ro:
	if cy == 25511672 {
		goto rp
	}
	amE = amD
rq:
	if cy == 25511560 {
		goto rr
	}
	amF = amE
rs:
	amG = *(*int32)(unsafe.Add(a, uint32(CV+amF)))
	amH = amw - 1
	if amH != 0 {
		CV = amG
		amw = amH
		goto ra
	}
	nN = amG
	goto ex
eD:
	amv = eH + ac3
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = amv
	boc = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bod = int32(*(*uint8)(unsafe.Add(a, uint32(amv))))
	aa = boc | bod
	goto b
rt:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587013
	base.Wasm_trap_unreachable()
	for {
	}
ru:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604583
	base.Wasm_trap_unreachable()
	for {
	}
rv:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604583
	base.Wasm_trap_unreachable()
	for {
	}
mg:
	amu = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = amu + 1
	boa = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bob = int32(*(*uint8)(unsafe.Add(a, uint32(amu)+1)))
	aa = boa | bob
	goto b
pt:
	bn5 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bn6 = int32(*(*uint8)(unsafe.Add(a, uint32(bn5))))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn6
	bn7 = m.G0
	cw = bn7 - 32
	m.G0 = cw
	amq = b + 128
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = amq
	*(*int32)(unsafe.Add(a, uint32(cw)+28)) = 12
	*(*int32)(unsafe.Add(a, uint32(cw)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(cw)+20)) = 0
	CU = b + 140
	*(*int32)(unsafe.Add(a, uint32(cw)+24)) = CU
	m.StepsLeft = c - 1
	bn8 = Fn10906(m, cw+16, 8533049, amq)
	a = m.M
	c = m.StepsLeft
	amr = 11
	ams = *(*int32)(unsafe.Add(a, uint32(cw)+20))
	if uint32(amr) <= uint32(ams) {
		goto rw
	}
	amt = ams
rx:
	bn9 = 0
	*(*uint8)(unsafe.Add(a, uint32(CU+amt))) = uint8(bn9)
	m.G0 = cw + 32
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = CU
	m.StepsLeft = c - 1
	Fn11038(m, d, 130, b+112, 1)
	a = m.M
	c = m.StepsLeft
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
ps:
	aml = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aml + 8
	bn0 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	CS = *(*int32)(unsafe.Add(a, uint32(bn0)+48))
	if CS == 0 {
		goto c
	}
	bn1 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	amm = *(*int32)(unsafe.Add(a, uint32(bn1)+1))
	bn2 = *(*int32)(unsafe.Add(a, uint32(CS)))
	if uint32(bn2) <= uint32(amm) {
		goto c
	}
	amn = CS + 8
	if amn != 0 {
		goto ry
	}
	CT = 4
rz:
	if CT != 0 {
		goto rA
	}
	amo = 4
rB:
	bvK = int64(*(*uint32)(unsafe.Add(a, uint32(amm<<2+amo))))
	*(*int64)(unsafe.Add(a, uint32(aml))) = bvK&4294967288 | -493921239040
	amp = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = amp + 5
	bn3 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bn4 = int32(*(*uint8)(unsafe.Add(a, uint32(amp)+5)))
	aa = bn3 | bn4
	goto b
pr:
	bnV = *(*int32)(unsafe.Add(a, uint32(b)+408))
	gZ = bnV - 8
	aua = *(*int64)(unsafe.Add(a, uint32(gZ)))
	if uint64(aua) < 18446743536838639616 {
		goto a5
	}
	aub = aua & -4294967296
	if aub == -493921239040 {
		goto a5
	}
	if aub == -498216206336 {
		goto rC
	}
rD:
	m.StepsLeft = c - 1
	bnX = Fn1672(m, d, gZ, b+520)
	a = m.M
	c = m.StepsLeft
	if bnX == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+520))
	aud = base.I64_reinterpret_f64(c5)
	aue = aud & 9223372036854775807
	auf = 9218868437227405312
	CR = 0
	if base.B2i32(aud == int64(-9223372036854775807-1))|base.B2i32(aue == auf)|base.B2i32(uint64(auf) < uint64(aue))|base.B2i32(base.F64_ge(c5, float64(-2.147483648e+09)) == CR)|(base.B2i32(base.F64_le(c5, float64(2.147483647e+09)) == CR)|base.F64_ne(c5, base.F64_trunc(c5))) == CR {
		goto rE
	}
	if base.F64_ne(c5, c5) != 0 {
		goto rF
	}
	avr = c5
rG:
	*(*float64)(unsafe.Add(a, uint32(gZ))) = avr
a5:
	amk = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = amk + 1
	bnY = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bnZ = int32(*(*uint8)(unsafe.Add(a, uint32(amk)+1)))
	aa = bnY | bnZ
	goto b
pq:
	bnC = *(*int32)(unsafe.Add(a, uint32(b)+408))
	nM = bnC - 8
	dT = *(*int64)(unsafe.Add(a, uint32(nM)))
	if dT&-4294967296 == -541165879296 {
		goto rH
	}
	if 18446743536838639615 < uint64(dT) {
		goto rI
	}
rJ:
	if uint64(dT) < 18446743528248705024 {
		goto rK
	}
	avq = base.F64_convert_i32_s(base.I32_wrap_i64(dT))
rL:
	hj = base.F64_add(avq, float64(-1))
	FB = base.I64_reinterpret_f64(hj)
	amd = 0
	if base.B2i32(9218868437227405311 < uint64(FB&9223372036854775807))|base.B2i32(base.F64_ge(hj, float64(-2.147483648e+09)) == amd)|base.B2i32(base.F64_le(hj, float64(2.147483647e+09)) == amd) != 0 {
		FC = FB
		goto eE
	}
	if base.F64_eq(hj, base.F64_trunc(hj)) != 0 {
		goto rM
	}
	FC = FB
eE:
	*(*int64)(unsafe.Add(a, uint32(nM))) = FC
eF:
	amj = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = amj + 1
	bnR = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bnS = int32(*(*uint8)(unsafe.Add(a, uint32(amj)+1)))
	aa = bnR | bnS
	goto b
pp:
	bnj = *(*int32)(unsafe.Add(a, uint32(b)+408))
	nL = bnj - 8
	dS = *(*int64)(unsafe.Add(a, uint32(nL)))
	if dS&-4294967296 == -541165879296 {
		goto rN
	}
	if 18446743536838639615 < uint64(dS) {
		goto rO
	}
rP:
	if uint64(dS) < 18446743528248705024 {
		goto rQ
	}
	avp = base.F64_convert_i32_s(base.I32_wrap_i64(dS))
rR:
	hi = base.F64_add(avp, float64(1))
	Fz = base.I64_reinterpret_f64(hi)
	al6 = 0
	if base.B2i32(9218868437227405311 < uint64(Fz&9223372036854775807))|base.B2i32(base.F64_ge(hi, float64(-2.147483648e+09)) == al6)|base.B2i32(base.F64_le(hi, float64(2.147483647e+09)) == al6) != 0 {
		FA = Fz
		goto eG
	}
	if base.F64_eq(hi, base.F64_trunc(hi)) != 0 {
		goto rS
	}
	FA = Fz
eG:
	*(*int64)(unsafe.Add(a, uint32(nL))) = FA
eH:
	amc = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = amc + 1
	bny = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bnz = int32(*(*uint8)(unsafe.Add(a, uint32(amc)+1)))
	aa = bny | bnz
	goto b
po:
	al4 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = al4 + 8
	*(*int64)(unsafe.Add(a, uint32(al4))) = -506806140923
	al5 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = al5 + 1
	bnh = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bni = int32(*(*uint8)(unsafe.Add(a, uint32(al5)+1)))
	aa = bnh | bni
	goto b
pn:
	al3 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = al3 + 1
	bnf = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bng = int32(*(*uint8)(unsafe.Add(a, uint32(al3)+1)))
	aa = bnf | bng
	goto b
pm:
	bm9 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	at9 = *(*int64)(unsafe.Add(a, uint32(bm9-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at9
	if at9&-17179869184 == -532575944704 {
		goto rT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	al2 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = al2 + 1
	bnd = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bne = int32(*(*uint8)(unsafe.Add(a, uint32(al2)+1)))
	aa = bnd | bne
	goto b
pl:
	bm3 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	alZ = bm3 - 8
	bm4 = *(*int32)(unsafe.Add(a, uint32(alZ)))
	bm5 = *(*int32)(unsafe.Add(a, uint32(bm4)))
	bm6 = *(*int32)(unsafe.Add(a, uint32(bm5)))
	at7 = int64(*(*uint32)(unsafe.Add(a, uint32(bm6)+8)))
	if at7 == 0 {
		goto rU
	}
	at8 = at7 | -498216206336
rV:
	*(*int64)(unsafe.Add(a, uint32(alZ))) = at8
	al0 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = al0 + 1
	bm7 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bm8 = int32(*(*uint8)(unsafe.Add(a, uint32(al0)+1)))
	aa = bm7 | bm8
	goto b
pk:
	bmS = *(*int32)(unsafe.Add(a, uint32(b)+416))
	CK = *(*int32)(unsafe.Add(a, uint32(bmS)+12))
	bmT = *(*int32)(unsafe.Add(a, uint32(b)+412))
	nK = int32(*(*uint16)(unsafe.Add(a, uint32(bmT)+1)))
	if nK == 0 {
		CM = CK
		goto eI
	}
	alO = nK & 7
	if 8 <= uint32(nK) {
		goto rW
	}
	alS = CK
rX:
	alT = alS
	alU = alO
rY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	alV = *(*int32)(unsafe.Add(a, uint32(alT+16)))
	alW = alU - 1
	if alW != 0 {
		alT = alV
		alU = alW
		goto rY
	}
	CM = alV
eI:
	alX = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = alX + 8
	bvI = int64(*(*uint32)(unsafe.Add(a, uint32(CM+24))))
	*(*int64)(unsafe.Add(a, uint32(alX))) = bvI | -498216206336
	alY = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = alY + 3
	bm1 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bm2 = int32(*(*uint8)(unsafe.Add(a, uint32(alY)+3)))
	aa = bm1 | bm2
	goto b
pj:
	alJ = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bvG = *(*int64)(unsafe.Add(a, uint32(alJ-8)))
	bmO = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bmP = int32(*(*uint8)(unsafe.Add(a, uint32(bmO)+1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bvG
	alK = alJ - 16
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = alK
	bvH = *(*int64)(unsafe.Add(a, uint32(alK)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bvH
	m.StepsLeft = c - 1
	alL = Fn6977(m, d, n, i, e, bmP)
	a = m.M
	c = m.StepsLeft
	if alL == 0 {
		goto rZ
	}
	alM = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = alM + 8
	*(*int64)(unsafe.Add(a, uint32(alM))) = base.I64_extend_i32_u(alL) | -498216206336
	at6 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at6
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at6
	alN = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = alN + 2
	bmQ = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bmR = int32(*(*uint8)(unsafe.Add(a, uint32(alN)+2)))
	aa = bmQ | bmR
	goto b
pi:
	alA = *(*int32)(unsafe.Add(a, uint32(b)+368))
	CI = *(*int32)(unsafe.Add(a, uint32(alA)+48))
	if CI == 0 {
		goto c
	}
	bmC = *(*int32)(unsafe.Add(a, uint32(alA)+52))
	bmD = *(*int32)(unsafe.Add(a, uint32(bmC)+8))
	alB = *(*int32)(unsafe.Add(a, uint32(bmD)+20))
	bmE = *(*int32)(unsafe.Add(a, uint32(CI)))
	if uint32(bmE) <= uint32(alB) {
		goto c
	}
	alC = CI + 8
	if alC != 0 {
		goto r0
	}
	CJ = 4
r1:
	if CJ != 0 {
		goto r2
	}
	alD = 4
r3:
	bmF = *(*int32)(unsafe.Add(a, uint32(alB<<2+alD)))
	alE = bmF & -8
	if alE != 0 {
		goto r4
	}
r5:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8585153
	base.Wasm_trap_unreachable()
	for {
	}
ph:
	CH = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bmy = int32(*(*uint8)(unsafe.Add(a, uint32(CH))))
	if bmy&1 != 0 {
		goto r6
	}
	at4 = -523986010112
r7:
	aly = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aly + 8
	*(*int64)(unsafe.Add(a, uint32(aly))) = at4
	alz = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = alz + 1
	bmA = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bmB = int32(*(*uint8)(unsafe.Add(a, uint32(alz)+1)))
	aa = bmA | bmB
	goto b
pg:
	bmr = *(*int32)(unsafe.Add(a, uint32(b)+408))
	als = bmr - 8
	bms = *(*int32)(unsafe.Add(a, uint32(als)))
	bmt = *(*int32)(unsafe.Add(a, uint32(bms+48)))
	bmu = *(*int32)(unsafe.Add(a, uint32(bmt)))
	bmv = *(*int32)(unsafe.Add(a, uint32(bmu)))
	at2 = int64(*(*uint32)(unsafe.Add(a, uint32(bmv)+8)))
	if at2 == 0 {
		goto r8
	}
	at3 = at2 | -498216206336
r9:
	*(*int64)(unsafe.Add(a, uint32(als))) = at3
	alt = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = alt + 1
	bmw = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bmx = int32(*(*uint8)(unsafe.Add(a, uint32(alt)+1)))
	aa = bmw | bmx
	goto b
pf:
	all = *(*int32)(unsafe.Add(a, uint32(b)+408))
	nH = *(*int32)(unsafe.Add(a, uint32(all-16)))
	bvE = int64(*(*uint32)(unsafe.Add(a, uint32(all-8))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bvE | -498216206336
	jr = 4
	alm = nH + 48
	at1 = *(*int64)(unsafe.Add(a, uint32(alm)))
	if uint64(at1) < 18446743571198377984 {
		goto am
	}
	js = base.I32_wrap_i64(at1)
	nI = js & -1048576
	bl6 = *(*int32)(unsafe.Add(a, uint32(nI)))
	if bl6 != 0 {
		goto am
	}
	CD = *(*int32)(unsafe.Add(a, uint32(nI)+32))
	bl7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(CD)+8))))
	if bl7 == 0 {
		goto am
	}
	bl8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nI+int32(uint32(js)>>6)&16380-192)))))
	if int32(uint32(bl8)>>(uint(int32(uint32(js)>>3))%32))&1 != 0 {
		goto am
	}
	bl9 = int32(*(*uint8)(unsafe.Add(a, uint32(CD)+16)))
	if bl9 == 1 {
		goto sa
	}
sb:
	bme = *(*int32)(unsafe.Add(a, uint32(CD)+4))
	bmf = int32(*(*uint8)(unsafe.Add(a, uint32(js&-4096)+4)))
	bmg = *(*int32)(unsafe.Add(a, uint32(bmf<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, bme, js, bmg)
	a = m.M
	c = m.StepsLeft
am:
	Fy = *(*int64)(unsafe.Add(a, uint32(b+520)))
	*(*int64)(unsafe.Add(a, uint32(alm))) = Fy
	if uint64(Fy) < 18446743571198377984 {
		goto L
	}
	aP = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Fy)&-1048576)))
	if aP == 0 {
		goto L
	}
	aln = *(*int32)(unsafe.Add(a, uint32(aP)+188))
	if aln != nH {
		goto ca
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aP)+192))
	if uint32(jr) < uint32(gX) {
		goto sc
	}
	bmi = *(*int32)(unsafe.Add(a, uint32(aP)+196))
	alp = bmi + gX
	if uint32(alp) < uint32(jr) {
		goto ca
	}
	CE = 5
	CF = alp
sd:
	if uint32(jr) < uint32(gX) {
		goto se
	}
	CG = gX
sf:
	*(*int32)(unsafe.Add(a, uint32(aP)+192)) = CG
	if uint32(CE) < uint32(CF) {
		goto sg
	}
	alq = CE
sh:
	*(*int32)(unsafe.Add(a, uint32(aP)+196)) = alq - CG
si:
	bmo = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bmo - 8
	alr = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = alr + 1
	bmp = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bmq = int32(*(*uint8)(unsafe.Add(a, uint32(alr)+1)))
	aa = bmp | bmq
	goto b
pe:
	blM = *(*int32)(unsafe.Add(a, uint32(b)+408))
	ak9 = blM - 8
	at0 = *(*int64)(unsafe.Add(a, uint32(ak9)))
	if at0&-38654705664 != -532575944704 {
		goto sj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ap
	*(*uint32)(unsafe.Add(a, uint32(b)+436)) = uint32(at0)
	blN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 428
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = blN
	ala = 0
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ala
	blO = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+528)) = uint8(blO)
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 0
	CA = b + 520
	blP = m.G0
	cv = blP - 16
	m.G0 = cv
	CB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if CB == ala {
		goto eJ
	}
	blQ = *(*int32)(unsafe.Add(a, uint32(d)+88))
	blR = *(*int32)(unsafe.Add(a, uint32(blQ)+72))
	blS = *(*int32)(unsafe.Add(a, uint32(blR+56)))
	blT = *(*int32)(unsafe.Add(a, uint32(blS)+12))
	if CB != blT {
		goto eJ
	}
	m.StepsLeft = c - 1
	blU = Fn5435(m, d, CA)
	a = m.M
	c = m.StepsLeft
	CC = blU
sk:
	m.G0 = cv + 16
	bl1 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	bl2 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(bl1))) = bl2
	if CC == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	bl3 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(bl3-8))) = base.I64_extend_i32_u(CC) | -498216206336
	alk = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = alk + 1
	bl4 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bl5 = int32(*(*uint8)(unsafe.Add(a, uint32(alk)+1)))
	aa = bl4 | bl5
	goto b
pd:
	blj = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bvz = *(*int64)(unsafe.Add(a, uint32(blj-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+332)) = uint32(bvz)
	blk = *(*int32)(unsafe.Add(a, uint32(b)+368))
	Cv = *(*int32)(unsafe.Add(a, uint32(blk)+48))
	if Cv == 0 {
		goto c
	}
	bll = *(*int32)(unsafe.Add(a, uint32(b)+412))
	akT = *(*int32)(unsafe.Add(a, uint32(bll)+1))
	blm = *(*int32)(unsafe.Add(a, uint32(Cv)))
	if uint32(blm) <= uint32(akT) {
		goto c
	}
	akU = Cv + 8
	if akU != 0 {
		goto sl
	}
	Cw = 4
sm:
	if Cw != 0 {
		goto sn
	}
	akV = 4
so:
	bln = *(*int32)(unsafe.Add(a, uint32(akT<<2+akV)))
	akW = bln & -8
	blo = *(*int32)(unsafe.Add(a, uint32(akW)))
	blp = *(*int32)(unsafe.Add(a, uint32(blo)))
	akX = *(*int32)(unsafe.Add(a, uint32(blp)))
	if base.B2i32(akX != 25515568)&base.B2i32(akX != 25515592) != 0 {
		goto q2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = akW
	blq = *(*int32)(unsafe.Add(a, uint32(b)+416))
	blr = m.G0
	aF = blr - 32
	m.G0 = aF
	akY = *(*int32)(unsafe.Add(a, uint32(h)))
	bls = int32(*(*uint8)(unsafe.Add(a, uint32(akY+16))))
	blt = *(*int32)(unsafe.Add(a, uint32(akY)))
	blu = *(*int32)(unsafe.Add(a, uint32(blt)))
	blv = *(*int32)(unsafe.Add(a, uint32(blu)))
	blw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aF + 8
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = blw
	akZ = int32(uint32(bls)>>3) & 1
	ak0 = *(*int32)(unsafe.Add(a, uint32(l)))
	blx = *(*int32)(unsafe.Add(a, uint32(h)))
	ak1 = *(*int32)(unsafe.Add(a, uint32(blx)))
	bly = *(*int32)(unsafe.Add(a, uint32(ak1)))
	blz = *(*int32)(unsafe.Add(a, uint32(bly)+8))
	if ak0 == blz {
		goto sp
	}
	blA = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if akZ != 0 {
		goto sq
	}
	ak2 = 4
sr:
	ak3 = 0
	m.StepsLeft = c - 1
	ak4 = Fn5881(m, d, blv, blA, ak0, ak2, ak3)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = ak4
	if ak4 == ak3 {
		goto eK
	}
ss:
	ak5 = 0
	m.StepsLeft = c - 1
	gW = Fn3237(m, d, akZ, ak5, aF+16)
	a = m.M
	c = m.StepsLeft
	if gW == ak5 {
		goto eK
	}
	ak6 = 16
	Cx = gW + ak6
	blB = *(*int32)(unsafe.Add(a, uint32(h)))
	bvA = int64(*(*uint16)(unsafe.Add(a, uint32(blB+18))))
	atU = bvA << 16
	bvB = int64(*(*uint16)(unsafe.Add(a, uint32(Cx))))
	atV = -541165879296
	*(*int64)(unsafe.Add(a, uint32(Cx))) = atU | bvB | atV
	blC = *(*int32)(unsafe.Add(a, uint32(h)))
	bvC = int64(*(*uint16)(unsafe.Add(a, uint32(blC+ak6))))
	*(*int64)(unsafe.Add(a, uint32(Cx))) = atU | bvC | atV
	blD = *(*int32)(unsafe.Add(a, uint32(h)))
	atW = *(*int64)(unsafe.Add(a, uint32(blD+40)))
	if atW&-4294967296 == -523986010112 {
		goto eL
	}
	atX = atW & 4294967295
	if atX == 0 {
		goto eL
	}
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = atX | -489626271744
	m.StepsLeft = c - 1
	Fn1206(m, gW, 3, aF+24)
	a = m.M
	c = m.StepsLeft
eL:
	blE = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	blF = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(blE))) = blF
	ak7 = 32
	blG = *(*int32)(unsafe.Add(a, uint32(h)))
	bvD = int64(*(*uint32)(unsafe.Add(a, uint32(blG+ak7))))
	*(*int64)(unsafe.Add(a, uint32(gW+ak7))) = bvD
	atY = int64(*(*uint32)(unsafe.Add(a, uint32(blq+12))))
	if atY == 0 {
		goto st
	}
	atZ = atY | -498216206336
su:
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = atZ
	m.StepsLeft = c - 1
	Fn1206(m, gW, 1, aF+8)
	a = m.M
	c = m.StepsLeft
	Cy = gW
sv:
	m.G0 = aF + 32
	if Cy == 0 {
		goto sw
	}
	blJ = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(blJ-8))) = base.I64_extend_i32_u(Cy) | -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = 0
	ak8 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ak8 + 5
	blK = *(*int32)(unsafe.Add(a, uint32(b)+424))
	blL = int32(*(*uint8)(unsafe.Add(a, uint32(ak8)+5)))
	aa = blK | blL
	goto b
pc:
	bk3 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bk4 = int32(*(*uint8)(unsafe.Add(a, uint32(bk3)+1)))
	switch bk4 {
	case 0:
		du = 4
		goto M
	case 1:
		goto sx
	case 2:
		goto sy
	case 3:
		goto sz
	case 4:
		goto sA
	case 5:
		goto sB
	case 6:
		Cu = 2
		goto eM
	case 7:
		goto sC
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604121
	base.Wasm_trap_unreachable()
	for {
	}
pb:
	bkZ = *(*int32)(unsafe.Add(a, uint32(b)+408))
	m.StepsLeft = c - 1
	bk0 = Fn5162(m, d, bkZ-8)
	a = m.M
	c = m.StepsLeft
	if bk0 == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	akH = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = akH + 1
	bk1 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bk2 = int32(*(*uint8)(unsafe.Add(a, uint32(akH)+1)))
	aa = bk1 | bk2
	goto b
cb:
	akG = 1
	eR = d
	eS = b
	eT = e
	eU = akG
	eV = f
	eW = o
	eX = g
	eY = s
	eZ = t
	e0 = i
	e1 = k
	e2 = j
	e3 = l
	e4 = n
	e5 = akG
	e6 = h
	e7 = y
	e8 = p
	e9 = u
	fa = v
	fb = q
	fc = r
	fd = w
	fs = x
	goto r
pa:
	bkY = *(*int32)(unsafe.Add(a, uint32(b)+408))
	akE = bkY - 8
	akF = *(*int32)(unsafe.Add(a, uint32(akE)))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = akF
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = akE
	m.StepsLeft = c - 1
	Fn6612(m, akF, d)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	goto cb
o9:
	akc = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bkz = *(*int32)(unsafe.Add(a, uint32(akc)))
	*(*int32)(unsafe.Add(a, uint32(akc))) = bkz & -3
	nC = *(*int32)(unsafe.Add(a, uint32(b)+368))
	akd = *(*int32)(unsafe.Add(a, uint32(nC)+44))
	if akd&1024 == 0 {
		goto sD
	}
	gV = nC
sE:
	bkE = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bkF = *(*int32)(unsafe.Add(a, uint32(gV&-1048576)+32))
	akf = *(*int32)(unsafe.Add(a, uint32(bkF)+1316))
	jn = *(*int32)(unsafe.Add(a, uint32(akf)+24))
	akg = int32(*(*uint8)(unsafe.Add(a, uint32(akf)+16)))
	akh = 32 - akg
	if jn != 0 {
		goto sF
	}
	aki = 0
sG:
	akj = 2
	Ca = jn + aki<<(uint(akj)%32)
	Cb = gV * -480352335
	Cc = int32(uint32(Cb) >> (uint(akg) % 32))
	Cd = Ca + Cc<<3
	akk = *(*int32)(unsafe.Add(a, uint32(jn+Cc<<(uint(akj)%32))))
	if akk == 0 {
		jo = Cd
		goto a6
	}
	if Cb == akk&-2 {
		goto sH
	}
sI:
	akl = -1
	akm = int32(int64(akl<<(uint(akh)%32)) ^ int64(akl))
	Ce = akm & (Cc + 1)
	akn = Ca + Ce<<3
	ako = *(*int32)(unsafe.Add(a, uint32(jn+Ce<<2)))
	if ako == 0 {
		jo = akn
		goto a6
	}
	akp = Ce
	Cf = 2
	Cg = akn
	akq = ako
sJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if Cb == akq&-2 {
		goto sK
	}
sL:
	Ch = (akp + Cf) & akm
	akr = Ca + Ch<<3
	aks = *(*int32)(unsafe.Add(a, uint32(jn+Ch<<2)))
	if aks != 0 {
		akp = Ch
		Cf = Cf + 1
		Cg = akr
		akq = aks
		goto sJ
	}
	jo = akr
a6:
	akt = *(*int32)(unsafe.Add(a, uint32(jo)+4))
	aku = *(*int32)(unsafe.Add(a, uint32(gV)+52))
	if aku != 0 {
		goto sM
	}
	akv = 0
sN:
	nD = bkE - akv
	Ci = *(*int32)(unsafe.Add(a, uint32(akt)))
	Cj = *(*int32)(unsafe.Add(a, uint32(akt)+4))
	if Cj != 0 {
		goto sO
	}
	nE = Ci
sP:
	if nE == Ci+Cj<<4 {
		goto sQ
	}
	bkK = *(*int32)(unsafe.Add(a, uint32(nE)))
	if bkK == nD {
		goto sR
	}
	akx = 0
sS:
	Cq = akx
sT:
	bvy = *(*int64)(unsafe.Add(a, uint32(Cq)+8))
	*(*int64)(unsafe.Add(a, uint32(Cq)+8)) = bvy + 1
	aky = *(*int32)(unsafe.Add(a, uint32(b)+368))
	bkL = *(*int32)(unsafe.Add(a, uint32(aky)+44))
	Cr = aky
	Cs = bkL
eN:
	akz = 0
	bkM = *(*int32)(unsafe.Add(a, uint32(Cr)+12))
	bkN = *(*int32)(unsafe.Add(a, uint32(bkM)))
	bkO = *(*int32)(unsafe.Add(a, uint32(bkN)))
	bkP = *(*int32)(unsafe.Add(a, uint32(bkO)+4))
	bkQ = *(*int32)(unsafe.Add(a, uint32(bkP)+832))
	akA = 3
	if base.B2i32(Cs&2048 == akz)&base.B2i32(bkQ&akA != akA) == akz {
		goto sU
	}
sV:
	akD = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = akD + 5
	bkW = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bkX = int32(*(*uint8)(unsafe.Add(a, uint32(akD)+5)))
	aa = bkW | bkX
	goto b
o8:
	BR = *(*int32)(unsafe.Add(a, uint32(b)+408))
	ajD = BR - 24
	jk = *(*int32)(unsafe.Add(a, uint32(ajD)))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = jk
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ap
	bjo = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bjo
	ajE = 16
	bvr = *(*int64)(unsafe.Add(a, uint32(BR-ajE)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bvr
	BS = BR - 8
	ajF = int32(*(*uint8)(unsafe.Add(a, uint32(BS))))
	atR = *(*int64)(unsafe.Add(a, uint32(jk+ajE)))
	BT = base.I32_wrap_i64(atR)
	if atR&-4294967296 != -498216206336 {
		goto eO
	}
	bjp = *(*int32)(unsafe.Add(a, uint32(BT)))
	bjq = *(*int32)(unsafe.Add(a, uint32(bjp)))
	bjr = *(*int32)(unsafe.Add(a, uint32(bjq)))
	if bjr != 25377344 {
		goto eO
	}
	atS = *(*int64)(unsafe.Add(a, uint32(BT+16)))
	if atS&-4294967296 != -523986010112 {
		goto sW
	}
sX:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8590670
	base.Wasm_trap_unreachable()
	for {
	}
o7:
	bjl = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bvq = int64(*(*uint8)(unsafe.Add(a, uint32(bjl)+1)))
	ajB = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ajB + 8
	*(*int64)(unsafe.Add(a, uint32(ajB))) = bvq | -541165879296
	ajC = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ajC + 2
	bjm = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bjn = int32(*(*uint8)(unsafe.Add(a, uint32(ajC)+2)))
	aa = bjm | bjn
	goto b
o6:
	ajx = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bvo = *(*int64)(unsafe.Add(a, uint32(ajx-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+328)) = uint32(bvo)
	BP = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bi9 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bja = *(*int32)(unsafe.Add(a, uint32(b)+368))
	bjb = *(*int32)(unsafe.Add(a, uint32(bja)+52))
	bjc = *(*int32)(unsafe.Add(a, uint32(bjb)+8))
	bjd = *(*int32)(unsafe.Add(a, uint32(bjc)+12))
	bje = *(*int32)(unsafe.Add(a, uint32(BP)+8))
	bjf = *(*int32)(unsafe.Add(a, uint32(bje)+52))
	bjg = *(*int32)(unsafe.Add(a, uint32(bjf)+8))
	bjh = *(*int32)(unsafe.Add(a, uint32(bjg)+12))
	ajy = 3
	m.StepsLeft = c - 1
	bji = Fn6611(m, d, f, BP, bi9, bjd+(ajx-(BP+bjh<<(uint(ajy)%32))+-64)>>(uint(ajy)%32)-2)
	a = m.M
	c = m.StepsLeft
	if bji != 0 {
		goto sY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
o5:
	bi0 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	BN = bi0 - 8
	bvm = *(*int64)(unsafe.Add(a, uint32(BN)))
	*(*uint32)(unsafe.Add(a, uint32(b)+328)) = uint32(bvm)
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = BN
	bvn = *(*int64)(unsafe.Add(a, uint32(BN)))
	BO = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bi1 = *(*int32)(unsafe.Add(a, uint32(BO)))
	*(*int32)(unsafe.Add(a, uint32(BO))) = bi1 | 16
	*(*int64)(unsafe.Add(a, uint32(BO)+16)) = bvn
	bi2 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bi3 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bi4 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	bi5 = *(*int32)(unsafe.Add(a, uint32(bi4)+52))
	bi6 = *(*int32)(unsafe.Add(a, uint32(bi5)+8))
	bi7 = *(*int32)(unsafe.Add(a, uint32(bi6)+12))
	m.StepsLeft = c - 1
	bi8 = Fn6611(m, d, f, bi2, bi3, bi7)
	a = m.M
	c = m.StepsLeft
	ajw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ajw
	if bi8 == ajw {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto cb
o4:
	biX = *(*int32)(unsafe.Add(a, uint32(b)+416))
	m.StepsLeft = c - 1
	ajt = Fn6610(m, d, biX)
	a = m.M
	c = m.StepsLeft
	if ajt == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	aju = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aju + 8
	*(*int64)(unsafe.Add(a, uint32(aju))) = base.I64_extend_i32_u(ajt) | -498216206336
	ajv = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ajv + 1
	biY = *(*int32)(unsafe.Add(a, uint32(b)+424))
	biZ = int32(*(*uint8)(unsafe.Add(a, uint32(ajv)+1)))
	aa = biY | biZ
	goto b
o3:
	biP = *(*int32)(unsafe.Add(a, uint32(b)+368))
	BL = *(*int32)(unsafe.Add(a, uint32(biP)+48))
	if BL == 0 {
		goto c
	}
	biQ = *(*int32)(unsafe.Add(a, uint32(b)+412))
	ajo = *(*int32)(unsafe.Add(a, uint32(biQ)+1))
	biR = *(*int32)(unsafe.Add(a, uint32(BL)))
	if uint32(biR) <= uint32(ajo) {
		goto c
	}
	ajp = BL + 8
	if ajp != 0 {
		goto sZ
	}
	BM = 4
s0:
	if BM != 0 {
		goto s1
	}
	ajq = 4
s2:
	biS = *(*int32)(unsafe.Add(a, uint32(ajo<<2+ajq)))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = biS & -8
	biT = *(*int32)(unsafe.Add(a, uint32(b)+416))
	m.StepsLeft = c - 1
	biU = Fn6520(m, d, p, biT)
	a = m.M
	c = m.StepsLeft
	ajr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ajr
	if biU == ajr {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	ajs = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ajs + 5
	biV = *(*int32)(unsafe.Add(a, uint32(b)+424))
	biW = int32(*(*uint8)(unsafe.Add(a, uint32(ajs)+5)))
	aa = biV | biW
	goto b
o2:
	biF = *(*int32)(unsafe.Add(a, uint32(b)+368))
	BJ = *(*int32)(unsafe.Add(a, uint32(biF)+48))
	if BJ == 0 {
		goto c
	}
	biG = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aji = *(*int32)(unsafe.Add(a, uint32(biG)+1))
	biH = *(*int32)(unsafe.Add(a, uint32(BJ)))
	if uint32(biH) <= uint32(aji) {
		goto c
	}
	ajj = BJ + 8
	if ajj != 0 {
		goto s3
	}
	BK = 4
s4:
	if BK != 0 {
		goto s5
	}
	ajk = 4
s6:
	biI = *(*int32)(unsafe.Add(a, uint32(aji<<2+ajk)))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = biI & -8
	ajl = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ap
	biJ = *(*int32)(unsafe.Add(a, uint32(ajl)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = biJ
	biK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = biK
	m.StepsLeft = c - 1
	ajm = Fn6495(m, d, p, ab)
	a = m.M
	c = m.StepsLeft
	biL = *(*int32)(unsafe.Add(a, uint32(b)+520))
	biM = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(biL))) = biM
	if ajm == 0 {
		goto s7
	}
	*(*int32)(unsafe.Add(a, uint32(ajl)+12)) = ajm
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	ajn = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ajn + 5
	biN = *(*int32)(unsafe.Add(a, uint32(b)+424))
	biO = int32(*(*uint8)(unsafe.Add(a, uint32(ajn)+5)))
	aa = biN | biO
	goto b
o1:
	BF = *(*int32)(unsafe.Add(a, uint32(b)+416))
	big = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bih = m.G0
	af = bih - 48
	m.G0 = af
	BG = *(*int32)(unsafe.Add(a, uint32(BF)+12))
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = BG
	ajb = 12
	BH = d + ajb
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = BH
	bii = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ajc = af + ajb
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ajc
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = bii
	*(*int32)(unsafe.Add(a, uint32(af)+36)) = d + 8
	ajd = 32
	bvk = *(*int64)(unsafe.Add(a, uint32(BG+ajd)))
	*(*uint32)(unsafe.Add(a, uint32(af)+44)) = uint32(bvk)
	bij = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aje = af + 36
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aje
	*(*int32)(unsafe.Add(a, uint32(af)+40)) = bij
	bvl = *(*int64)(unsafe.Add(a, uint32(BG+16)))
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = BH
	*(*uint32)(unsafe.Add(a, uint32(af)+32)) = uint32(bvl)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = af + 24
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = ajc
	ajf = 0
	m.StepsLeft = c - 1
	nw = Fn6491(m, d, af+44, af+ajd, ajf, ajf)
	a = m.M
	c = m.StepsLeft
	bik = *(*int32)(unsafe.Add(a, uint32(af)+24))
	bil = *(*int32)(unsafe.Add(a, uint32(af)+28))
	*(*int32)(unsafe.Add(a, uint32(bik))) = bil
	bim = *(*int32)(unsafe.Add(a, uint32(af)+36))
	bin = *(*int32)(unsafe.Add(a, uint32(af)+40))
	*(*int32)(unsafe.Add(a, uint32(bim))) = bin
	if nw != 0 {
		goto s8
	}
s9:
	biB = *(*int32)(unsafe.Add(a, uint32(af)+12))
	biC = *(*int32)(unsafe.Add(a, uint32(af)+16))
	*(*int32)(unsafe.Add(a, uint32(biB))) = biC
	m.G0 = af + 48
	if nw == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	ajh = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ajh + 5
	biD = *(*int32)(unsafe.Add(a, uint32(b)+424))
	biE = int32(*(*uint8)(unsafe.Add(a, uint32(ajh)+5)))
	aa = biD | biE
	goto b
o0:
	bhW = *(*int32)(unsafe.Add(a, uint32(b)+412))
	BC = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ap
	bhX = *(*int32)(unsafe.Add(a, uint32(BC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bhX
	bhY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = bhY
	m.StepsLeft = c - 1
	BD = Fn6493(m, d, ab)
	a = m.M
	c = m.StepsLeft
	if BD == 0 {
		goto q3
	}
	bhZ = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bh0 = int32(*(*uint8)(unsafe.Add(a, uint32(bhZ)+832)))
	if bh0&1 != 0 {
		goto ta
	}
	ai9 = BD
tb:
	*(*int32)(unsafe.Add(a, uint32(BC)+12)) = ai9
	bic = *(*int32)(unsafe.Add(a, uint32(b)+520))
	bid = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(bic))) = bid
	aja = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aja + 5
	bie = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bif = int32(*(*uint8)(unsafe.Add(a, uint32(aja)+5)))
	aa = bie | bif
	goto b
oZ:
	ai8 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bhJ = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bhK = int32(*(*uint8)(unsafe.Add(a, uint32(bhJ)+832)))
	if bhK&1 != 0 {
		goto tc
	}
	BB = ai8
td:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = BB + 1
	bhU = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bhV = int32(*(*uint8)(unsafe.Add(a, uint32(BB)+1)))
	aa = bhU | bhV
	goto b
oY:
	ai6 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bhv = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bhw = int32(*(*uint8)(unsafe.Add(a, uint32(bhv)+832)))
	if bhw&1 != 0 {
		goto te
	}
	Bz = ai6
tf:
	bhG = *(*int32)(unsafe.Add(a, uint32(Bz)+12))
	bvj = *(*int64)(unsafe.Add(a, uint32(bhG+16)))
	*(*uint32)(unsafe.Add(a, uint32(Bz)+12)) = uint32(bvj)
	ai7 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ai7 + 1
	bhH = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bhI = int32(*(*uint8)(unsafe.Add(a, uint32(ai7)+1)))
	aa = bhH | bhI
	goto b
oX:
	bhl = *(*int32)(unsafe.Add(a, uint32(b)+368))
	Bv = *(*int32)(unsafe.Add(a, uint32(bhl)+48))
	if Bv == 0 {
		goto c
	}
	bhm = *(*int32)(unsafe.Add(a, uint32(b)+412))
	ai0 = *(*int32)(unsafe.Add(a, uint32(bhm)+1))
	bhn = *(*int32)(unsafe.Add(a, uint32(Bv)))
	if uint32(bhn) <= uint32(ai0) {
		goto c
	}
	ai1 = Bv + 8
	if ai1 != 0 {
		goto tg
	}
	Bw = 4
th:
	if Bw != 0 {
		goto ti
	}
	ai2 = 4
tj:
	bho = *(*int32)(unsafe.Add(a, uint32(ai0<<2+ai2)))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bho & -8
	ai3 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ap
	bhp = *(*int32)(unsafe.Add(a, uint32(ai3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bhp
	bhq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = bhq
	Bx = 0
	m.StepsLeft = c - 1
	ai4 = Fn6491(m, d, p, ab, Bx, Bx)
	a = m.M
	c = m.StepsLeft
	bhr = *(*int32)(unsafe.Add(a, uint32(b)+520))
	bhs = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(bhr))) = bhs
	if ai4 == Bx {
		goto tk
	}
	*(*int32)(unsafe.Add(a, uint32(ai3)+12)) = ai4
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	ai5 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ai5 + 5
	bht = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bhu = int32(*(*uint8)(unsafe.Add(a, uint32(ai5)+5)))
	aa = bht | bhu
	goto b
oW:
	bhf = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bhg = int32(*(*uint8)(unsafe.Add(a, uint32(bhf)+832)))
	if bhg&1 != 0 {
		goto tl
	}
tm:
	aiZ = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aiZ + 1
	bhj = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bhk = int32(*(*uint8)(unsafe.Add(a, uint32(aiZ)+1)))
	aa = bhj | bhk
	goto b
oV:
	aiV = *(*int32)(unsafe.Add(a, uint32(b)+408))
	Fx = *(*int64)(unsafe.Add(a, uint32(aiV-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Fx
	if Fx&-4294967296 != -498216206336 {
		goto tn
	}
	aiW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+222)) = uint8(aiW)
	*(*uint32)(unsafe.Add(a, uint32(b)+328)) = uint32(Fx)
	m.StepsLeft = c - 1
	bhc = Fn5160(m, d, f, aiV-16, b+222)
	a = m.M
	c = m.StepsLeft
	if bhc == aiW {
		goto to
	}
	aiX = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aiX - 8
	bvi = int64(*(*uint8)(unsafe.Add(a, uint32(b)+222)))
	*(*int64)(unsafe.Add(a, uint32(aiX-16))) = bvi | -515396075520
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	aiY = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aiY + 1
	bhd = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bhe = int32(*(*uint8)(unsafe.Add(a, uint32(aiY)+1)))
	aa = bhd | bhe
	goto b
oU:
	bgL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+1260))))
	if bgL != 0 {
		goto tp
	}
tq:
	atP = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = atP
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = atP
	aiG = *(*int32)(unsafe.Add(a, uint32(b)+408))
	aiH = aiG - 8
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aiH
	Fw = *(*int64)(unsafe.Add(a, uint32(aiH)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Fw
	aiI = aiG - 16
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aiI
	bvg = *(*int64)(unsafe.Add(a, uint32(aiI)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bvg
	if Fw&-4294967296 != -498216206336 {
		goto tr
	}
	Bo = base.I32_wrap_i64(Fw)
	bgN = *(*int32)(unsafe.Add(a, uint32(Bo)))
	bgO = *(*int32)(unsafe.Add(a, uint32(bgN)))
	bgP = *(*int32)(unsafe.Add(a, uint32(bgO)))
	if bgP == 25488168 {
		nv = Bo
		goto eP
	}
	ct = Bo
ts:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aiJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	bgQ = int32(*(*uint8)(unsafe.Add(a, uint32(aiJ)+4)))
	if bgQ&48 != 0 {
		goto tt
	}
	aiK = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	bgR = *(*int32)(unsafe.Add(a, uint32(aiK)+4))
	if bgR != 25437567 {
		goto tu
	}
	bgS = *(*int32)(unsafe.Add(a, uint32(ct&-1048576)+4))
	bgT = *(*int32)(unsafe.Add(a, uint32(bgS)+672))
	bgU = *(*int32)(unsafe.Add(a, uint32(aiJ)))
	bgV = *(*int32)(unsafe.Add(a, uint32(bgU)))
	if bgT == bgV {
		goto tv
	}
	bgW = int32(*(*uint8)(unsafe.Add(a, uint32(aiK)+9)))
	if bgW != 0 {
		eL = 0
		goto N
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ct+16)))
	if a8 == 0 {
		eL = a8
		goto N
	}
	Bp = a8 & -1048576
	bgX = *(*int32)(unsafe.Add(a, uint32(Bp)))
	if bgX != 0 {
		eL = a8
		goto N
	}
	aiL = Bp - -64
	bgY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aiL+int32(uint32(a8)>>6)&16380-256)))))
	aiM = int32(uint32(a8) >> 3)
	if int32(uint32(bgY)>>(uint(aiM)%32))&1 != 0 {
		eL = a8
		goto N
	}
	aiN = *(*int32)(unsafe.Add(a, uint32(Bp)+32))
	bgZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aiN)+8))))
	if bgZ != 0 {
		goto tw
	}
	bg0 = *(*int32)(unsafe.Add(a, uint32(aiN)+12))
	if bg0 == 1 {
		eL = a8
		goto N
	}
	aiO = 1
	aiP = aiM&131071 + aiO
	bg1 = 0
	bg2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aiL+int32(uint32(aiP)>>3)&32764-256)))))
	if int32(uint32(bg2)>>(uint(aiP)%32))&aiO == bg1 {
		eL = a8
		goto N
	}
	m.StepsLeft = c - 1
	Fn3593(m, a8)
	a = m.M
	c = m.StepsLeft
	eL = a8
N:
	bR = eL
a7:
	if bR != 0 {
		goto tx
	}
ty:
	aiQ = 0
	if bR == aiQ {
		nv = aiQ
		goto eP
	}
	bg3 = *(*int32)(unsafe.Add(a, uint32(bR)))
	bg4 = *(*int32)(unsafe.Add(a, uint32(bg3)))
	bg5 = *(*int32)(unsafe.Add(a, uint32(bg4)))
	if bg5 == 25488168 {
		goto tz
	}
	aiR = 0
tA:
	nv = aiR
eP:
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nv
	bg6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = bg6
	Bq = d + 1104
	bg7 = *(*int32)(unsafe.Add(a, uint32(d)+1104))
	if Bq == bg7 {
		goto tB
	}
	aiT = nv
tC:
	bvh = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = bvh
	Bs = d + 1128
	bg9 = *(*int32)(unsafe.Add(a, uint32(d)+1128))
	if Bs == bg9 {
		goto tD
	}
tE:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = aiT
	bha = *(*int32)(unsafe.Add(a, uint32(b)+520))
	bhb = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(bha))) = bhb
tF:
	atQ = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = atQ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = atQ
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
oT:
	bgI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+1260))))
	if bgI != 0 {
		goto tG
	}
tH:
	atO = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = atO
	bgK = *(*int32)(unsafe.Add(a, uint32(b)+408))
	aiF = bgK - 8
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aiF
	bvf = *(*int64)(unsafe.Add(a, uint32(aiF)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bvf
	m.StepsLeft = c - 1
	Fn6748(m, d, e, 0)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = atO
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
oS:
	bgE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+1260))))
	if bgE != 0 {
		goto tI
	}
tJ:
	aiE = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aiE + 1
	bgG = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bgH = int32(*(*uint8)(unsafe.Add(a, uint32(aiE)+1)))
	aa = bgG | bgH
	goto b
oR:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	m.StepsLeft = c - 1
	bgp = Fn6749(m, d, e)
	a = m.M
	c = m.StepsLeft
	if bgp != 0 {
		goto tK
	}
tL:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
oQ:
	aip = *(*int32)(unsafe.Add(a, uint32(b)+408))
	aiq = 8
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aip + aiq
	*(*int64)(unsafe.Add(a, uint32(aip))) = -532575944704
	bgb = *(*int32)(unsafe.Add(a, uint32(b)+408))
	Bc = 0
	bgc = m.G0
	cr = bgc - 16
	m.G0 = cr
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = Bc
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = d + 12
	bgd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cr + 4
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = bgd
	m.StepsLeft = c - 1
	bge = Fn6741(m, d, bgb-aiq)
	a = m.M
	c = m.StepsLeft
	if bge == Bc {
		Bh = Bc
		goto eQ
	}
	gR = d + 1128
	bgf = *(*int32)(unsafe.Add(a, uint32(d)+1128))
	if gR == bgf {
		goto tM
	}
tN:
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = 0
	bgg = *(*int32)(unsafe.Add(a, uint32(d)+1140))
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = bgg
	Be = d + 1104
	bgh = *(*int32)(unsafe.Add(a, uint32(d)+1104))
	if Be == bgh {
		goto tO
	}
tP:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	bgi = *(*int32)(unsafe.Add(a, uint32(d)+1128))
	if gR == bgi {
		goto tQ
	}
tR:
	aiu = 0
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = aiu
	bgj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+1260))))
	if bgj == aiu {
		Bh = 1
		goto eQ
	}
	m.StepsLeft = c - 1
	bgk = Fn5615(m, d)
	a = m.M
	c = m.StepsLeft
	Bh = bgk
eQ:
	bgl = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	bgm = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	*(*int32)(unsafe.Add(a, uint32(bgl))) = bgm
	m.G0 = cr + 16
	if Bh == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	aiv = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aiv + 1
	bgn = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bgo = int32(*(*uint8)(unsafe.Add(a, uint32(aiv)+1)))
	aa = bgn | bgo
	goto b
oP:
	A5 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bvd = *(*int64)(unsafe.Add(a, uint32(A5-24)))
	*(*uint32)(unsafe.Add(a, uint32(b)+328)) = uint32(bvd)
	Fu = *(*int64)(unsafe.Add(a, uint32(A5-16)))
	ak = base.I32_wrap_i64(Fu)
	if ak == 2147483647 {
		goto tS
	}
	ahD = A5 - 8
	Fv = *(*int64)(unsafe.Add(a, uint32(ahD)))
	bfu = base.B2i32(Fv&-4294967296 == -506806140928)
	if bfu&base.B2i32(base.I32_wrap_i64(Fv) != 1) != 0 {
		goto p
	}
	if Fv&-4294967296 == -506806140928 {
		goto tT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 2
	bfw = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = bfw
	if 0 <= ak {
		goto tU
	}
	ae = b + 428
	if uint32(ak) <= 999999 {
		goto tV
	}
	if uint32(ak) <= 99999999 {
		goto tW
	}
	Bb = base.I32_div_u_s(ak, int32(100000000))
	if uint32(ak) <= 999999999 {
		goto tX
	}
	jf = 1
	bfX = int32(*(*uint16)(unsafe.Add(a, uint32(Bb<<(uint(jf)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(bfX)
	aid = ak - Bb*100000000
	aie = 1000000
	aif = base.I32_div_u_s(aid, aie)
	bfY = int32(*(*uint16)(unsafe.Add(a, uint32(aif<<(uint(jf)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(ae)+2)) = uint16(bfY)
	aig = aid - aif*aie
	aih = 10000
	aii = base.I32_div_u_s(aig, aih)
	bfZ = int32(*(*uint16)(unsafe.Add(a, uint32(aii<<(uint(jf)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(ae)+4)) = uint16(bfZ)
	aij = aig - aii*aih
	aik = 65535
	ail = 100
	aim = base.I32_div_u_s(aij&aik, ail)
	bf0 = int32(*(*uint16)(unsafe.Add(a, uint32(aim<<(uint(jf)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(ae)+6)) = uint16(bf0)
	bf1 = int32(*(*uint16)(unsafe.Add(a, uint32((aij-aim*ail)&aik<<(uint(jf)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(ae)+8)) = uint16(bf1)
	bQ = b + 438
f:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 0
	m.StepsLeft = c - 1
	ain = Fn6707(m, d, ae, bQ-ae, b+488)
	a = m.M
	c = m.StepsLeft
	if ain == 0 {
		goto tY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ain
tZ:
	m.StepsLeft = c - 1
	bf2 = Fn6838(m, d, f, ab, ahD, 1)
	a = m.M
	c = m.StepsLeft
	bf3 = *(*int32)(unsafe.Add(a, uint32(b)+520))
	bf4 = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(bf3))) = bf4
	if bf2 == 0 {
		goto a8
	}
	atN = (Fu + 1) & 4294967295
t0:
	bf5 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(bf5-16))) = atN | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	bf6 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bf6 - 8
	aio = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aio + 1
	bf7 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bf8 = int32(*(*uint8)(unsafe.Add(a, uint32(aio)+1)))
	aa = bf7 | bf8
	goto b
oO:
	aho = *(*int32)(unsafe.Add(a, uint32(b)+408))
	ahp = 16
	nq = *(*int32)(unsafe.Add(a, uint32(aho-ahp)))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = nq
	be2 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	gP = *(*int32)(unsafe.Add(a, uint32(be2)+1))
	ahq = gP + 1
	be3 = *(*int32)(unsafe.Add(a, uint32(nq)+12))
	ahr = be3 - ahp
	ahs = *(*int32)(unsafe.Add(a, uint32(ahr)+4))
	if uint32(ahq) < uint32(ahs) {
		goto t1
	}
	ahv = ahr
t2:
	*(*int32)(unsafe.Add(a, uint32(ahv)+4)) = ahq
	ka = *(*int64)(unsafe.Add(a, uint32(aho-8)))
	bfg = base.B2i32(ka&-4294967296 == -506806140928)
	ahw = base.I32_wrap_i64(ka)
	if bfg&base.B2i32(ahw != 1) != 0 {
		goto p
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)+12))
	if ka&-4294967296 == -506806140928 {
		goto t3
	}
	bfj = *(*int32)(unsafe.Add(a, uint32(A0-16)))
	*(*int64)(unsafe.Add(a, uint32(A0+gP<<3))) = ka
	if uint64(ka) < 18446743571198377984 {
		goto a9
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ahw&-1048576)))
	if aO == 0 {
		goto a9
	}
	ns = 1
	eK = int32(uint32(bfj)>>21) + gP
	ahy = *(*int32)(unsafe.Add(a, uint32(aO)+188))
	A1 = AZ | ns
	if ahy != A1 {
		goto cc
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aO)+192))
	if uint32(eK) < uint32(gQ) {
		goto t4
	}
	bfl = *(*int32)(unsafe.Add(a, uint32(aO)+196))
	ahA = bfl + gQ
	if uint32(ahA) < uint32(eK) {
		goto cc
	}
	A2 = eK + ns
	A3 = ahA
t5:
	if uint32(eK) < uint32(gQ) {
		goto t6
	}
	A4 = gQ
t7:
	*(*int32)(unsafe.Add(a, uint32(aO)+192)) = A4
	if uint32(A2) < uint32(A3) {
		goto t8
	}
	ahB = A2
t9:
	*(*int32)(unsafe.Add(a, uint32(aO)+196)) = ahB - A4
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	bfr = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bfr - 8
	ahC = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ahC + 5
	bfs = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bft = int32(*(*uint8)(unsafe.Add(a, uint32(ahC)+5)))
	aa = bfs | bft
	goto b
oN:
	AI = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bvb = *(*int64)(unsafe.Add(a, uint32(AI-24)))
	*(*uint32)(unsafe.Add(a, uint32(b)+328)) = uint32(bvb)
	bex = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 2
	bey = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = bey
	AJ = AI - 16
	pg = *(*int64)(unsafe.Add(a, uint32(AJ)))
	j9 = pg & -4294967296
	if j9 <= -489626271745 {
		goto ua
	}
	if j9 == -485331304448 {
		goto ub
	}
	if j9 != -489626271744 {
		goto cd
	}
	AS = base.I32_wrap_i64(pg)
	aha = *(*int32)(unsafe.Add(a, uint32(AS)))
	if aha&8 == 0 {
		goto uc
	}
	gN = aha
	gO = AS
ud:
	if gN&512 == 0 {
		jd = gO
		goto ba
	}
	if gN&2048 != 0 {
		goto ue
	}
	beM = *(*int32)(unsafe.Add(a, uint32(gO)+8))
	if gN&64 != 0 {
		goto uf
	}
	eJ = beM
ug:
	no = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	if gN&1024 != 0 {
		goto uh
	}
	beP = int32(*(*uint16)(unsafe.Add(a, uint32(eJ))))
	ahf = (beP + 208) & 255
	if uint32(no) < 2 {
		np = ahf
		goto ce
	}
	ahg = ahf
	AV = eJ + 2
ui:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	beQ = int32(*(*uint16)(unsafe.Add(a, uint32(AV))))
	ahh = ahg*10 + (beQ+208)&255
	ahi = AV + 2
	if uint32(ahi) < uint32(eJ+no<<1) {
		ahg = ahh
		AV = ahi
		goto ui
	}
	AW = ahh
uj:
	if AW < 0 {
		jd = gO
		goto ba
	}
	np = AW
ce:
	ahj = 1
	jd = np<<(uint(ahj)%32) | ahj
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jd
eR:
	beS = int32(*(*uint8)(unsafe.Add(a, uint32(bex))))
	ahm = (beS - 62) & 255
	if uint32(ahm) < 6 {
		goto uk
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591783
	base.Wasm_trap_unreachable()
	for {
	}
oM:
	agO = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bu9 = *(*int64)(unsafe.Add(a, uint32(agO-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bu9
	bva = *(*int64)(unsafe.Add(a, uint32(agO-16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+328)) = uint32(bva)
	bel = *(*int32)(unsafe.Add(a, uint32(b)+368))
	AG = *(*int32)(unsafe.Add(a, uint32(bel)+48))
	if AG == 0 {
		goto c
	}
	agP = *(*int32)(unsafe.Add(a, uint32(b)+412))
	agQ = *(*int32)(unsafe.Add(a, uint32(agP)+1))
	bem = *(*int32)(unsafe.Add(a, uint32(AG)))
	if uint32(bem) <= uint32(agQ) {
		goto c
	}
	agR = AG + 8
	if agR != 0 {
		goto ul
	}
	AH = 4
um:
	if AH != 0 {
		goto un
	}
	agS = 4
uo:
	ben = *(*int32)(unsafe.Add(a, uint32(agQ<<2+agS)))
	agT = ben & -8
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = agT
	beo = int32(*(*uint8)(unsafe.Add(a, uint32(agP))))
	agU = (beo - 62) & 255
	if 6 <= uint32(agU) {
		goto q4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = agT
	bep = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = bep
	beq = *(*int32)(unsafe.Add(a, uint32(agU<<2)+uint32(_consts[9])))
	m.StepsLeft = c - 1
	ber = Fn6838(m, d, f, ab, e, beq)
	a = m.M
	c = m.StepsLeft
	bes = *(*int32)(unsafe.Add(a, uint32(b)+520))
	bet = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(bes))) = bet
	if ber == 0 {
		goto up
	}
	agW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = agW
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = agW
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	beu = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = beu - 8
	agX = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = agX + 5
	bev = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bew = int32(*(*uint8)(unsafe.Add(a, uint32(agX)+5)))
	aa = bev | bew
	goto b
oL:
	AF = *(*int32)(unsafe.Add(a, uint32(b)+408))
	atK = *(*int64)(unsafe.Add(a, uint32(AF-8)))
	if atK&-38654705664 == -532575944704 {
		goto uq
	}
	agM = AF
ur:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = agM - 8
	agN = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = agN + 1
	bej = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bek = int32(*(*uint8)(unsafe.Add(a, uint32(agN)+1)))
	aa = bej | bek
	goto b
oK:
	AA = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bd1 = m.G0
	aS = bd1 - 16
	m.G0 = aS
	bd2 = int32(*(*uint8)(unsafe.Add(a, uint32(AA))))
	if bd2 == 59 {
		goto us
	}
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(AA)+1)))
	if AD != 0 {
		goto ut
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = 0
	bed = 45
	*(*uint8)(unsafe.Add(a, uint32(aS)+8)) = uint8(bed)
uu:
	*(*int64)(unsafe.Add(a, uint32(aS))) = 0
	m.StepsLeft = c - 1
	bee = Fn5435(m, d, aS)
	a = m.M
	c = m.StepsLeft
	AE = bee
uv:
	m.G0 = aS + 16
	if AE == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	agJ = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = agJ + 8
	*(*int64)(unsafe.Add(a, uint32(agJ))) = base.I64_extend_i32_u(AE) | -498216206336
	agK = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = agK + 5
	bef = *(*int32)(unsafe.Add(a, uint32(b)+424))
	beg = int32(*(*uint8)(unsafe.Add(a, uint32(agK)+5)))
	aa = bef | beg
	goto b
oJ:
	bdX = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bdY = *(*int32)(unsafe.Add(a, uint32(bdX)+1))
	Az = 0
	m.StepsLeft = c - 1
	agy = Fn1181(m, d, bdY, Az, Az)
	a = m.M
	c = m.StepsLeft
	if agy == Az {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	agz = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = agz + 8
	*(*int64)(unsafe.Add(a, uint32(agz))) = base.I64_extend_i32_u(agy) | -498216206336
	agA = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = agA + 5
	bdZ = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bd0 = int32(*(*uint8)(unsafe.Add(a, uint32(agA)+5)))
	aa = bdZ | bd0
	goto b
oI:
	Au = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bdH = m.G0
	aR = bdH - 16
	m.G0 = aR
	bdI = int32(*(*uint8)(unsafe.Add(a, uint32(Au))))
	if bdI == 59 {
		goto uw
	}
	Ax = int32(*(*uint8)(unsafe.Add(a, uint32(Au)+1)))
	if Ax != 0 {
		goto ux
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = 0
	bdT = 45
	*(*uint8)(unsafe.Add(a, uint32(aR)+8)) = uint8(bdT)
uy:
	*(*int64)(unsafe.Add(a, uint32(aR))) = 0
	m.StepsLeft = c - 1
	bdU = Fn5435(m, d, aR)
	a = m.M
	c = m.StepsLeft
	Ay = bdU
uz:
	m.G0 = aR + 16
	if Ay == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	agw = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = agw + 8
	*(*int64)(unsafe.Add(a, uint32(agw))) = base.I64_extend_i32_u(Ay) | -498216206336
	agx = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = agx + 2
	bdV = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bdW = int32(*(*uint8)(unsafe.Add(a, uint32(agx)+2)))
	aa = bdV | bdW
	goto b
oH:
	agm = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = agm + 8
	*(*int64)(unsafe.Add(a, uint32(agm))) = -506806140927
	agn = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = agn + 1
	bdF = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bdG = int32(*(*uint8)(unsafe.Add(a, uint32(agn)+1)))
	aa = bdF | bdG
	goto b
oG:
	At = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bu5 = *(*int64)(unsafe.Add(a, uint32(At-24)))
	*(*uint32)(unsafe.Add(a, uint32(b)+328)) = uint32(bu5)
	bu6 = *(*int64)(unsafe.Add(a, uint32(At-16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bu6
	bu7 = *(*int64)(unsafe.Add(a, uint32(At-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+332)) = uint32(bu7)
	bdA = *(*int32)(unsafe.Add(a, uint32(b)+412))
	m.StepsLeft = c - 1
	bdB = Fn5185(m, d, bdA, f, e, l)
	a = m.M
	c = m.StepsLeft
	if bdB == 0 {
		goto uA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	bdC = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bdC - 16
	agl = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = agl + 1
	bdD = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bdE = int32(*(*uint8)(unsafe.Add(a, uint32(agl)+1)))
	aa = bdD | bdE
	goto b
oF:
	agb = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bu3 = *(*int64)(unsafe.Add(a, uint32(agb-16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+328)) = uint32(bu3)
	bdo = *(*int32)(unsafe.Add(a, uint32(b)+368))
	Aq = *(*int32)(unsafe.Add(a, uint32(bdo)+48))
	if Aq == 0 {
		goto c
	}
	agc = *(*int32)(unsafe.Add(a, uint32(b)+412))
	agd = *(*int32)(unsafe.Add(a, uint32(agc)+1))
	bdp = *(*int32)(unsafe.Add(a, uint32(Aq)))
	if uint32(bdp) <= uint32(agd) {
		goto c
	}
	age = Aq + 8
	if age != 0 {
		goto uB
	}
	Ar = 4
uC:
	if Ar != 0 {
		goto uD
	}
	agf = 4
uE:
	bdq = *(*int32)(unsafe.Add(a, uint32(agd<<2+agf)))
	agg = bdq & -8
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = agg
	bu4 = *(*int64)(unsafe.Add(a, uint32(agb-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+332)) = uint32(bu4)
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = agg
	bdr = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = bdr
	agh = int32(*(*uint8)(unsafe.Add(a, uint32(agc))))
	agi = (agh - 63) & 255
	if uint32(agi) <= 12 {
		goto uF
	}
	As = 1
uG:
	if agh&252 == 68 {
		goto uH
	}
	m.StepsLeft = c - 1
	bdu = Fn6865(m, d, f, ab, 8637760, l, As)
	a = m.M
	c = m.StepsLeft
	agj = bdu
uI:
	bdv = *(*int32)(unsafe.Add(a, uint32(b)+520))
	bdw = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(bdv))) = bdw
	if agj != 0 {
		goto uJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
oE:
	af9 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = af9 + 8
	bdk = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bdl = *(*int32)(unsafe.Add(a, uint32(bdk)+44))
	bu2 = *(*int64)(unsafe.Add(a, uint32(bdl-16)))
	*(*int64)(unsafe.Add(a, uint32(af9))) = bu2
	aga = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aga + 1
	bdm = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bdn = int32(*(*uint8)(unsafe.Add(a, uint32(aga)+1)))
	aa = bdm | bdn
	goto b
oD:
	bdb = *(*int32)(unsafe.Add(a, uint32(b)+412))
	An = int32(*(*uint8)(unsafe.Add(a, uint32(bdb)+1)))
	af4 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	buZ = *(*int64)(unsafe.Add(a, uint32(af4-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = buZ
	af5 = 16
	bu0 = *(*int64)(unsafe.Add(a, uint32(af4-af5)))
	*(*uint32)(unsafe.Add(a, uint32(b)+336)) = uint32(bu0)
	bdc = m.G0
	nk = bdc - af5
	m.G0 = nk
	Fs = *(*int64)(unsafe.Add(a, uint32(e)))
	atJ = Fs & -4294967296
	if atJ == -485331304448 {
		goto uK
	}
	if An == 0 {
		goto uL
	}
	if atJ == -489626271744 {
		goto uM
	}
	m.StepsLeft = c - 1
	bdf = Fn5996(m, d, e)
	a = m.M
	c = m.StepsLeft
	Ao = bdf
uN:
	if Ao == 0 {
		Ap = 0
		goto eS
	}
	m.StepsLeft = c - 1
	bdg = Fn6753(m, d, Ao, An)
	a = m.M
	c = m.StepsLeft
	nl = bdg
eT:
	if nl == 0 {
		Ap = 0
		goto eS
	}
	af6 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(nk)+8)) = base.I64_extend_i32_u(nl) | -489626271744
	m.StepsLeft = c - 1
	Fn1121(m, af6, 3, nk+8)
	a = m.M
	c = m.StepsLeft
	af7 = af6 + 16
	bu1 = *(*int64)(unsafe.Add(a, uint32(af7)))
	*(*int64)(unsafe.Add(a, uint32(af7))) = bu1&4294965247 | -541165877248
	Ap = 1
eS:
	m.G0 = nk + 16
	if Ap == 0 {
		goto uO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	bdh = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bdh - 8
	af8 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = af8 + 2
	bdi = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bdj = int32(*(*uint8)(unsafe.Add(a, uint32(af8)+2)))
	aa = bdi | bdj
	goto b
oC:
	Ae = *(*int32)(unsafe.Add(a, uint32(b)+408))
	afU = 8
	buW = *(*int64)(unsafe.Add(a, uint32(Ae-afU)))
	*(*uint32)(unsafe.Add(a, uint32(b)+332)) = uint32(buW)
	buX = *(*int64)(unsafe.Add(a, uint32(Ae-16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = buX
	buY = *(*int64)(unsafe.Add(a, uint32(Ae-24)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = buY
	bcN = m.G0
	ar = bcN - 32
	m.G0 = ar
	afV = d + 12
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = afV
	bcO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = bcO
	bcP = *(*int32)(unsafe.Add(a, uint32(l)))
	afW = *(*int32)(unsafe.Add(a, uint32(bcP+56)))
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = afW
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar + afU
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = afV
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = 0
	atG = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ar + 20
	if atG&-4294967296 == -498216206336 {
		goto uP
	}
	afY = afW
uQ:
	bcX = int32(*(*uint8)(unsafe.Add(a, uint32(afY+16))))
	if bcX&1 != 0 {
		goto uR
	}
	m.StepsLeft = c - 1
	bc3 = Fn1950(m, d, ar+28, i, 2, ar+16)
	a = m.M
	c = m.StepsLeft
	bc4 = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	if bc3 != 0 {
		goto uS
	}
	af1 = 0
uT:
	Am = af1
uU:
	bc5 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	bc6 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(bc5))) = bc6
	bc7 = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	bc8 = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	*(*int32)(unsafe.Add(a, uint32(bc7))) = bc8
	m.G0 = ar + 32
	if Am == 0 {
		goto uV
	}
	af2 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = af2 - 16
	*(*int64)(unsafe.Add(a, uint32(af2-24))) = base.I64_extend_i32_u(Am) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	atI = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = atI
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = atI
	af3 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = af3 + 1
	bc9 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bda = int32(*(*uint8)(unsafe.Add(a, uint32(af3)+1)))
	aa = bc9 | bda
	goto b
oB:
	afN = *(*int32)(unsafe.Add(a, uint32(b)+408))
	buU = *(*int64)(unsafe.Add(a, uint32(afN-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+332)) = uint32(buU)
	z8 = 16
	buV = *(*int64)(unsafe.Add(a, uint32(afN-z8)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = buV
	bcy = m.G0
	bv = bcy - z8
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = d + 12
	bcz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bcz
	bcA = *(*int32)(unsafe.Add(a, uint32(l)))
	afO = *(*int32)(unsafe.Add(a, uint32(bcA+56)))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = afO
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bv + 4
	bcB = int32(*(*uint8)(unsafe.Add(a, uint32(afO+z8))))
	if bcB&1 != 0 {
		goto uW
	}
	m.StepsLeft = c - 1
	bcH = Fn1951(m, d, bv+12, e)
	a = m.M
	c = m.StepsLeft
	bcI = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if bcH != 0 {
		goto uX
	}
	afR = 0
uY:
	Ad = afR
uZ:
	bcJ = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bcK = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	*(*int32)(unsafe.Add(a, uint32(bcJ))) = bcK
	m.G0 = bv + 16
	if Ad == 0 {
		goto u0
	}
	afS = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = afS - 8
	*(*int64)(unsafe.Add(a, uint32(afS-16))) = base.I64_extend_i32_u(Ad) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	afT = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = afT + 1
	bcL = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bcM = int32(*(*uint8)(unsafe.Add(a, uint32(afT)+1)))
	aa = bcL | bcM
	goto b
oA:
	afJ = *(*int32)(unsafe.Add(a, uint32(b)+408))
	buS = *(*int64)(unsafe.Add(a, uint32(afJ-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+332)) = uint32(buS)
	buT = *(*int64)(unsafe.Add(a, uint32(afJ-16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = buT
	m.StepsLeft = c - 1
	afK = Fn1983(m, d, l, e)
	a = m.M
	c = m.StepsLeft
	if afK == 0 {
		goto u1
	}
	afL = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = afL - 8
	*(*int64)(unsafe.Add(a, uint32(afL-16))) = base.I64_extend_i32_u(afK) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	afM = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = afM + 1
	bcw = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bcx = int32(*(*uint8)(unsafe.Add(a, uint32(afM)+1)))
	aa = bcw | bcx
	goto b
oz:
	afF = *(*int32)(unsafe.Add(a, uint32(b)+408))
	atF = *(*int64)(unsafe.Add(a, uint32(afF-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = atF
	if base.I32_wrap_i64(atF) != 0 {
		goto u2
	}
u3:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	afI = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = afI + 1
	bcu = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bcv = int32(*(*uint8)(unsafe.Add(a, uint32(afI)+1)))
	aa = bcu | bcv
	goto b
oy:
	bbW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(bbW)
	afw = *(*int32)(unsafe.Add(a, uint32(b)+408))
	buP = *(*int64)(unsafe.Add(a, uint32(afw-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = buP
	bbX = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bbY = *(*int32)(unsafe.Add(a, uint32(b)+420))
	if bbX == bbY {
		goto u4
	}
	z7 = afw
	atE = -515396075520
u5:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = z7 + 8
	*(*int64)(unsafe.Add(a, uint32(z7))) = atE
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	afE = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = afE + 1
	bcp = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bcq = int32(*(*uint8)(unsafe.Add(a, uint32(afE)+1)))
	aa = bcp | bcq
	goto b
ox:
	afs = *(*int32)(unsafe.Add(a, uint32(b)+408))
	buN = *(*int64)(unsafe.Add(a, uint32(afs-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = buN
	buO = *(*int64)(unsafe.Add(a, uint32(afs-16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+332)) = uint32(buO)
	m.StepsLeft = c - 1
	aft = Fn5348(m, d, l, e)
	a = m.M
	c = m.StepsLeft
	if aft == 0 {
		goto u6
	}
	afu = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = afu - 8
	*(*int64)(unsafe.Add(a, uint32(afu-16))) = base.I64_extend_i32_u(aft) | -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	afv = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = afv + 1
	bbU = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bbV = int32(*(*uint8)(unsafe.Add(a, uint32(afv)+1)))
	aa = bbU | bbV
	goto b
ow:
	bbn = *(*int32)(unsafe.Add(a, uint32(b)+368))
	z1 = *(*int32)(unsafe.Add(a, uint32(bbn)+48))
	if z1 == 0 {
		goto c
	}
	bbo = *(*int32)(unsafe.Add(a, uint32(b)+412))
	afc = *(*int32)(unsafe.Add(a, uint32(bbo)+1))
	bbp = *(*int32)(unsafe.Add(a, uint32(z1)))
	if uint32(bbp) <= uint32(afc) {
		goto c
	}
	afd = z1 + 8
	if afd != 0 {
		goto u7
	}
	z2 = 4
u8:
	if z2 != 0 {
		goto u9
	}
	afe = 4
va:
	bbq = *(*int32)(unsafe.Add(a, uint32(afc<<2+afe)))
	z3 = bbq & -8
	bbr = *(*int32)(unsafe.Add(a, uint32(z3)))
	bbs = *(*int32)(unsafe.Add(a, uint32(bbr)))
	aff = *(*int32)(unsafe.Add(a, uint32(bbs)))
	if base.B2i32(aff != 25515568)&base.B2i32(aff != 25515592) != 0 {
		goto q5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = z3
	bbt = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bbu = *(*int32)(unsafe.Add(a, uint32(z3)))
	bbv = *(*int32)(unsafe.Add(a, uint32(bbu)))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ap
	bbw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = bbw
	bbx = *(*int32)(unsafe.Add(a, uint32(bbv)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bbx
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 520
	bby = m.G0
	aE = bby - 32
	m.G0 = aE
	afg = *(*int32)(unsafe.Add(a, uint32(h)))
	bbz = int32(*(*uint8)(unsafe.Add(a, uint32(afg+16))))
	bbA = *(*int32)(unsafe.Add(a, uint32(afg)))
	bbB = *(*int32)(unsafe.Add(a, uint32(bbA)))
	bbC = *(*int32)(unsafe.Add(a, uint32(bbB)))
	bbD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE + 8
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bbD
	afh = int32(uint32(bbz)>>3) & 1
	afi = *(*int32)(unsafe.Add(a, uint32(ab)))
	bbE = *(*int32)(unsafe.Add(a, uint32(h)))
	afj = *(*int32)(unsafe.Add(a, uint32(bbE)))
	bbF = *(*int32)(unsafe.Add(a, uint32(afj)))
	bbG = *(*int32)(unsafe.Add(a, uint32(bbF)+8))
	if afi == bbG {
		goto vb
	}
	bbH = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if afh != 0 {
		goto vc
	}
	afk = 4
vd:
	afl = 0
	m.StepsLeft = c - 1
	afm = Fn5881(m, d, bbC, bbH, afi, afk, afl)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = afm
	if afm == afl {
		goto eU
	}
ve:
	afn = 0
	m.StepsLeft = c - 1
	gI = Fn3237(m, d, afh, afn, aE+16)
	a = m.M
	c = m.StepsLeft
	if gI == afn {
		goto eU
	}
	afo = 16
	z4 = gI + afo
	bbI = *(*int32)(unsafe.Add(a, uint32(h)))
	buJ = int64(*(*uint16)(unsafe.Add(a, uint32(bbI+18))))
	atx = buJ << 16
	buK = int64(*(*uint16)(unsafe.Add(a, uint32(z4))))
	aty = -541165879296
	*(*int64)(unsafe.Add(a, uint32(z4))) = atx | buK | aty
	bbJ = *(*int32)(unsafe.Add(a, uint32(h)))
	buL = int64(*(*uint16)(unsafe.Add(a, uint32(bbJ+afo))))
	*(*int64)(unsafe.Add(a, uint32(z4))) = atx | buL | aty
	bbK = *(*int32)(unsafe.Add(a, uint32(h)))
	atz = *(*int64)(unsafe.Add(a, uint32(bbK+40)))
	if atz&-4294967296 == -523986010112 {
		goto eV
	}
	atA = atz & 4294967295
	if atA == 0 {
		goto eV
	}
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = atA | -489626271744
	m.StepsLeft = c - 1
	Fn1206(m, gI, 3, aE+24)
	a = m.M
	c = m.StepsLeft
eV:
	bbL = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	bbM = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(bbL))) = bbM
	afp = 32
	bbN = *(*int32)(unsafe.Add(a, uint32(h)))
	buM = int64(*(*uint32)(unsafe.Add(a, uint32(bbN+afp))))
	*(*int64)(unsafe.Add(a, uint32(gI+afp))) = buM
	atB = int64(*(*uint32)(unsafe.Add(a, uint32(bbt+12))))
	if atB == 0 {
		goto vf
	}
	atC = atB | -498216206336
vg:
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = atC
	m.StepsLeft = c - 1
	Fn1206(m, gI, 1, aE+8)
	a = m.M
	c = m.StepsLeft
	z5 = gI
vh:
	m.G0 = aE + 32
	bbQ = *(*int32)(unsafe.Add(a, uint32(b)+520))
	bbR = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(bbQ))) = bbR
	if z5 == 0 {
		goto vi
	}
	afq = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = afq + 8
	*(*int64)(unsafe.Add(a, uint32(afq))) = base.I64_extend_i32_u(z5) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 0
	afr = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = afr + 5
	bbS = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bbT = int32(*(*uint8)(unsafe.Add(a, uint32(afr)+5)))
	aa = bbS | bbT
	goto b
ov:
	bbh = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bbi = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bbj = *(*int32)(unsafe.Add(a, uint32(bbi)+1))
	m.StepsLeft = c - 1
	bbk = Fn6515(m, d, bbh+12, n, bbj)
	a = m.M
	c = m.StepsLeft
	if bbk == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	afb = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = afb + 5
	bbl = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bbm = int32(*(*uint8)(unsafe.Add(a, uint32(afb)+5)))
	aa = bbl | bbm
	goto b
ou:
	bbb = *(*int32)(unsafe.Add(a, uint32(b)+408))
	ae9 = bbb - 8
	bbc = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bbd = *(*int32)(unsafe.Add(a, uint32(bbc)+44))
	bbe = *(*int32)(unsafe.Add(a, uint32(ae9)))
	buI = *(*int64)(unsafe.Add(a, uint32(bbd+bbe<<3)))
	*(*int64)(unsafe.Add(a, uint32(ae9))) = buI
	afa = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = afa + 1
	bbf = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bbg = int32(*(*uint8)(unsafe.Add(a, uint32(afa)+1)))
	aa = bbf | bbg
	goto b
ot:
	ae7 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ae7 + 8
	ba8 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	buH = int64(*(*uint32)(unsafe.Add(a, uint32(ba8)+4)))
	*(*int64)(unsafe.Add(a, uint32(ae7))) = buH | -541165879296
	ae8 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ae8 + 1
	ba9 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bba = int32(*(*uint8)(unsafe.Add(a, uint32(ae8)+1)))
	aa = ba9 | bba
	goto b
os:
	ba2 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	ba3 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	ba4 = *(*int32)(unsafe.Add(a, uint32(ba3)))
	ba5 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	buG = *(*int64)(unsafe.Add(a, uint32(ba5-8)))
	*(*int64)(unsafe.Add(a, uint32(ba2+int32(uint32(ba4)>>5)&134217720)+64)) = buG
	ae6 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ae6 + 4
	ba6 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	ba7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae6)+4)))
	aa = ba6 | ba7
	goto b
or:
	baX = *(*int32)(unsafe.Add(a, uint32(b)+412))
	baY = *(*int32)(unsafe.Add(a, uint32(baX)))
	ae4 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ae4 + 8
	baZ = *(*int32)(unsafe.Add(a, uint32(b)+416))
	buF = *(*int64)(unsafe.Add(a, uint32(baZ+int32(uint32(baY)>>5)&134217720)+64))
	*(*int64)(unsafe.Add(a, uint32(ae4))) = buF
	ae5 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ae5 + 4
	ba0 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	ba1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae5)+4)))
	aa = ba0 | ba1
	goto b
oq:
	bam = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aeZ = int32(*(*uint16)(unsafe.Add(a, uint32(bam)+1)))
	ban = *(*int32)(unsafe.Add(a, uint32(b)+368))
	bao = *(*int32)(unsafe.Add(a, uint32(ban)+40))
	ae0 = 201326592
	if bao&ae0 == ae0 {
		goto vj
	}
	baS = *(*int32)(unsafe.Add(a, uint32(b)+416))
	baT = *(*int32)(unsafe.Add(a, uint32(baS)+44))
	baU = *(*int32)(unsafe.Add(a, uint32(b)+408))
	buE = *(*int64)(unsafe.Add(a, uint32(baU-8)))
	*(*int64)(unsafe.Add(a, uint32(baT+aeZ<<3))) = buE
eW:
	ae3 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ae3 + 3
	baV = *(*int32)(unsafe.Add(a, uint32(b)+424))
	baW = int32(*(*uint8)(unsafe.Add(a, uint32(ae3)+3)))
	aa = baV | baW
	goto b
op:
	bag = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bah = int32(*(*uint16)(unsafe.Add(a, uint32(bag)+1)))
	aeW = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aeW + 8
	bai = *(*int32)(unsafe.Add(a, uint32(b)+416))
	baj = *(*int32)(unsafe.Add(a, uint32(bai)+44))
	aeX = 3
	buC = *(*int64)(unsafe.Add(a, uint32(baj+bah<<(uint(aeX)%32))))
	*(*int64)(unsafe.Add(a, uint32(aeW))) = buC
	aeY = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aeY + aeX
	bak = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bal = int32(*(*uint8)(unsafe.Add(a, uint32(aeY)+3)))
	aa = bak | bal
	goto b
oo:
	a98 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aeP = int32(*(*uint16)(unsafe.Add(a, uint32(a98)+1)))
	aeQ = *(*int32)(unsafe.Add(a, uint32(b)+416))
	a99 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	baa = *(*int32)(unsafe.Add(a, uint32(a99)+40))
	aeR = 201326592
	if baa&aeR == aeR {
		goto vk
	}
	aeU = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aeU + 8
	bad = *(*int32)(unsafe.Add(a, uint32(aeQ)+44))
	buB = *(*int64)(unsafe.Add(a, uint32(bad+aeP<<3)))
	*(*int64)(unsafe.Add(a, uint32(aeU))) = buB
vl:
	aeV = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aeV + 3
	bae = *(*int32)(unsafe.Add(a, uint32(b)+424))
	baf = int32(*(*uint8)(unsafe.Add(a, uint32(aeV)+3)))
	aa = bae | baf
	goto b
on:
	aeN = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aeN + 8
	*(*int64)(unsafe.Add(a, uint32(aeN))) = -506806140928
	aeO = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aeO + 1
	a96 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a97 = int32(*(*uint8)(unsafe.Add(a, uint32(aeO)+1)))
	aa = a96 | a97
	goto b
om:
	aeI = *(*int32)(unsafe.Add(a, uint32(b)+368))
	a9N = int32(*(*uint8)(unsafe.Add(a, uint32(aeI)+40)))
	if a9N&32 != 0 {
		goto vm
	}
	a9Y = *(*int32)(unsafe.Add(a, uint32(d)+88))
	a9Z = *(*int32)(unsafe.Add(a, uint32(a9Y)+72))
	a90 = *(*int32)(unsafe.Add(a, uint32(a9Z+56)))
	a91 = *(*int32)(unsafe.Add(a, uint32(a90)+836))
	aeL = a91
vn:
	a92 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	a93 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	m.StepsLeft = c - 1
	Fn4332(m, d, aeL, aeI, a92, a93-8)
	a = m.M
	c = m.StepsLeft
	aeM = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aeM + 5
	a94 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a95 = int32(*(*uint8)(unsafe.Add(a, uint32(aeM)+5)))
	aa = a94 | a95
	goto b
ol:
	aeo = *(*int32)(unsafe.Add(a, uint32(b)+412))
	a9g = *(*int32)(unsafe.Add(a, uint32(aeo)+2))
	bO = int32(uint32(a9g) >> 8)
	a9h = *(*int32)(unsafe.Add(a, uint32(b)+416))
	zP = *(*int32)(unsafe.Add(a, uint32(a9h)+12))
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(aeo)+1)))
	if i8 == 0 {
		dr = zP
		goto eX
	}
	aep = i8 & 7
	if aep != 0 {
		goto vo
	}
	zQ = zP
	aex = i8
vp:
	if uint32(i8) < 8 {
		dr = zQ
		goto eX
	}
	aey = zQ
	aez = aex
vq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dq = 16
	a9i = *(*int32)(unsafe.Add(a, uint32(aey+dq)))
	a9j = *(*int32)(unsafe.Add(a, uint32(a9i+dq)))
	a9k = *(*int32)(unsafe.Add(a, uint32(a9j+dq)))
	a9l = *(*int32)(unsafe.Add(a, uint32(a9k+dq)))
	a9m = *(*int32)(unsafe.Add(a, uint32(a9l+dq)))
	a9n = *(*int32)(unsafe.Add(a, uint32(a9m+dq)))
	a9o = *(*int32)(unsafe.Add(a, uint32(a9n+dq)))
	aeA = *(*int32)(unsafe.Add(a, uint32(a9o+dq)))
	aeB = aez - 8
	if aeB != 0 {
		aey = aeA
		aez = aeB
		goto vq
	}
	dr = aeA
eX:
	a9p = *(*int32)(unsafe.Add(a, uint32(b)+408))
	a9q = *(*int32)(unsafe.Add(a, uint32(dr)))
	a9r = *(*int32)(unsafe.Add(a, uint32(a9q)+4))
	aeC = int32(uint32(a9r)>>6) & 31
	if uint32(bO) < uint32(aeC) {
		goto vr
	}
	a9s = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	zR = a9s + (bO-aeC)<<3
vs:
	atw = *(*int64)(unsafe.Add(a, uint32(zR)))
	if uint64(atw) < 18446743571198377984 {
		goto an
	}
	i9 = base.I32_wrap_i64(atw)
	ne = i9 & -1048576
	a9t = *(*int32)(unsafe.Add(a, uint32(ne)))
	if a9t != 0 {
		goto an
	}
	zS = *(*int32)(unsafe.Add(a, uint32(ne)+32))
	a9u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(zS)+8))))
	if a9u == 0 {
		goto an
	}
	a9v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ne+int32(uint32(i9)>>6)&16380-192)))))
	if int32(uint32(a9v)>>(uint(int32(uint32(i9)>>3))%32))&1 != 0 {
		goto an
	}
	a9w = int32(*(*uint8)(unsafe.Add(a, uint32(zS)+16)))
	if a9w == 1 {
		goto vt
	}
vu:
	a9B = *(*int32)(unsafe.Add(a, uint32(zS)+4))
	a9C = int32(*(*uint8)(unsafe.Add(a, uint32(i9&-4096)+4)))
	a9D = *(*int32)(unsafe.Add(a, uint32(a9C<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, a9B, i9, a9D)
	a = m.M
	c = m.StepsLeft
an:
	Fo = *(*int64)(unsafe.Add(a, uint32(a9p-8)))
	*(*int64)(unsafe.Add(a, uint32(zR))) = Fo
	if uint64(Fo) < 18446743571198377984 {
		goto O
	}
	aN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Fo)&-1048576)))
	if aN == 0 {
		goto O
	}
	aeD = *(*int32)(unsafe.Add(a, uint32(aN)+188))
	if aeD != dr {
		goto cf
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aN)+192))
	if uint32(bO) < uint32(gF) {
		goto vv
	}
	a9F = *(*int32)(unsafe.Add(a, uint32(aN)+196))
	aeF = a9F + gF
	if uint32(aeF) < uint32(bO) {
		goto cf
	}
	zT = bO + 1
	zU = aeF
vw:
	if uint32(bO) < uint32(gF) {
		goto vx
	}
	zV = gF
vy:
	*(*int32)(unsafe.Add(a, uint32(aN)+192)) = zV
	if uint32(zT) < uint32(zU) {
		goto vz
	}
	aeG = zT
vA:
	*(*int32)(unsafe.Add(a, uint32(aN)+196)) = aeG - zV
vB:
	aeH = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aeH + 6
	a9L = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a9M = int32(*(*uint8)(unsafe.Add(a, uint32(aeH)+6)))
	aa = a9L | a9M
	goto b
ok:
	a9a = *(*int32)(unsafe.Add(a, uint32(b)+416))
	a9b = *(*int32)(unsafe.Add(a, uint32(b)+412))
	a9c = *(*int32)(unsafe.Add(a, uint32(a9b)))
	a9d = *(*int32)(unsafe.Add(a, uint32(b)+408))
	buy = *(*int64)(unsafe.Add(a, uint32(a9d-8)))
	*(*int64)(unsafe.Add(a, uint32(a9a+int32(uint32(a9c)>>5)&134217720)+64)) = buy
	aen = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aen + 4
	a9e = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a9f = int32(*(*uint8)(unsafe.Add(a, uint32(aen)+4)))
	aa = a9e | a9f
	goto b
oj:
	a8T = *(*int32)(unsafe.Add(a, uint32(b)+408))
	pe = *(*int64)(unsafe.Add(a, uint32(a8T-8)))
	a8U = base.B2i32(pe&-4294967296 == -506806140928)
	if pe&-4294967296 == -506806140928 {
		goto vC
	}
	aej = 0
vD:
	if aej != 0 {
		goto p
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)+412))
	if pe&-4294967296 == -506806140928 {
		goto vE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = gE + 6
	a88 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a89 = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+6)))
	aa = a88 | a89
	goto b
oi:
	a8C = *(*int32)(unsafe.Add(a, uint32(b)+408))
	pd = *(*int64)(unsafe.Add(a, uint32(a8C-8)))
	a8D = base.B2i32(pd&-4294967296 == -506806140928)
	if pd&-4294967296 == -506806140928 {
		goto vF
	}
	aef = 0
vG:
	if aef != 0 {
		goto p
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+412))
	if pd&-4294967296 == -506806140928 {
		goto vH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = gD + 4
	a8R = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a8S = int32(*(*uint8)(unsafe.Add(a, uint32(gD)+4)))
	aa = a8R | a8S
	goto b
oh:
	na = *(*int32)(unsafe.Add(a, uint32(b)+412))
	a8p = m.G0
	ay = a8p - 32
	m.G0 = ay
	a8q = int32(*(*uint8)(unsafe.Add(a, uint32(na))))
	a8r = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ay + 8
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = a8r
	zD = *(*int32)(unsafe.Add(a, uint32(n)))
	a8s = int32(*(*uint8)(unsafe.Add(a, uint32(a8q<<3)+uint32(_consts[10]))))
	switch a8s - 9 {
	case 0:
		goto vI
	default:
	case 3:
		goto vJ
	}
	zE = *(*int32)(unsafe.Add(a, uint32(zD)+48))
	if zE == 0 {
		goto eY
	}
	aec = *(*int32)(unsafe.Add(a, uint32(na)+1))
	a8v = *(*int32)(unsafe.Add(a, uint32(zE)))
	if uint32(a8v) <= uint32(aec) {
		goto eY
	}
	aed = zE + 8
	if aed != 0 {
		goto vK
	}
	zF = 4
vL:
	if zF != 0 {
		goto vM
	}
	aee = 4
vN:
	a8w = *(*int32)(unsafe.Add(a, uint32(aec<<2+aee)))
	nb = a8w & -8
eZ:
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = nb
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = d + 48
	*(*int32)(unsafe.Add(a, uint32(ay)+28)) = nb
	a8x = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ay + 20
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = a8x
	m.StepsLeft = c - 1
	zG = Fn5995(m, d, ay+28, 0)
	a = m.M
	c = m.StepsLeft
	if zG != 0 {
		goto vO
	}
vP:
	a8y = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	a8z = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	*(*int32)(unsafe.Add(a, uint32(a8y))) = a8z
	a8A = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	a8B = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(a8A))) = a8B
	m.G0 = ay + 32
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
og:
	adS = *(*int32)(unsafe.Add(a, uint32(b)+412))
	a7S = *(*int32)(unsafe.Add(a, uint32(adS)+2))
	bN = int32(uint32(a7S) >> 8)
	a7T = *(*int32)(unsafe.Add(a, uint32(b)+416))
	zw = *(*int32)(unsafe.Add(a, uint32(a7T)+12))
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(adS)+1)))
	if i6 == 0 {
		dp = zw
		goto e0
	}
	adT = i6 & 7
	if adT != 0 {
		goto vQ
	}
	zx = zw
	ad1 = i6
vR:
	if uint32(i6) < 8 {
		dp = zx
		goto e0
	}
	ad2 = zx
	ad3 = ad1
vS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	do = 16
	a7U = *(*int32)(unsafe.Add(a, uint32(ad2+do)))
	a7V = *(*int32)(unsafe.Add(a, uint32(a7U+do)))
	a7W = *(*int32)(unsafe.Add(a, uint32(a7V+do)))
	a7X = *(*int32)(unsafe.Add(a, uint32(a7W+do)))
	a7Y = *(*int32)(unsafe.Add(a, uint32(a7X+do)))
	a7Z = *(*int32)(unsafe.Add(a, uint32(a7Y+do)))
	a70 = *(*int32)(unsafe.Add(a, uint32(a7Z+do)))
	ad4 = *(*int32)(unsafe.Add(a, uint32(a70+do)))
	ad5 = ad3 - 8
	if ad5 != 0 {
		ad2 = ad4
		ad3 = ad5
		goto vS
	}
	dp = ad4
e0:
	a71 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	a72 = *(*int32)(unsafe.Add(a, uint32(dp)))
	a73 = *(*int32)(unsafe.Add(a, uint32(a72)+4))
	ad6 = int32(uint32(a73)>>6) & 31
	if uint32(bN) < uint32(ad6) {
		goto vT
	}
	a74 = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	zy = a74 + (bN-ad6)<<3
vU:
	atv = *(*int64)(unsafe.Add(a, uint32(zy)))
	if uint64(atv) < 18446743571198377984 {
		goto ao
	}
	i7 = base.I32_wrap_i64(atv)
	m9 = i7 & -1048576
	a75 = *(*int32)(unsafe.Add(a, uint32(m9)))
	if a75 != 0 {
		goto ao
	}
	zz = *(*int32)(unsafe.Add(a, uint32(m9)+32))
	a76 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(zz)+8))))
	if a76 == 0 {
		goto ao
	}
	a77 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(m9+int32(uint32(i7)>>6)&16380-192)))))
	if int32(uint32(a77)>>(uint(int32(uint32(i7)>>3))%32))&1 != 0 {
		goto ao
	}
	a78 = int32(*(*uint8)(unsafe.Add(a, uint32(zz)+16)))
	if a78 == 1 {
		goto vV
	}
vW:
	a8d = *(*int32)(unsafe.Add(a, uint32(zz)+4))
	a8e = int32(*(*uint8)(unsafe.Add(a, uint32(i7&-4096)+4)))
	a8f = *(*int32)(unsafe.Add(a, uint32(a8e<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, a8d, i7, a8f)
	a = m.M
	c = m.StepsLeft
ao:
	Fn = *(*int64)(unsafe.Add(a, uint32(a71-8)))
	*(*int64)(unsafe.Add(a, uint32(zy))) = Fn
	if uint64(Fn) < 18446743571198377984 {
		goto P
	}
	aM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Fn)&-1048576)))
	if aM == 0 {
		goto P
	}
	ad7 = *(*int32)(unsafe.Add(a, uint32(aM)+188))
	if ad7 != dp {
		goto cg
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aM)+192))
	if uint32(bN) < uint32(gC) {
		goto vX
	}
	a8h = *(*int32)(unsafe.Add(a, uint32(aM)+196))
	ad9 = a8h + gC
	if uint32(ad9) < uint32(bN) {
		goto cg
	}
	zA = bN + 1
	zB = ad9
vY:
	if uint32(bN) < uint32(gC) {
		goto vZ
	}
	zC = gC
v0:
	*(*int32)(unsafe.Add(a, uint32(aM)+192)) = zC
	if uint32(zA) < uint32(zB) {
		goto v1
	}
	aea = zA
v2:
	*(*int32)(unsafe.Add(a, uint32(aM)+196)) = aea - zC
v3:
	aeb = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aeb + 6
	a8n = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a8o = int32(*(*uint8)(unsafe.Add(a, uint32(aeb)+6)))
	aa = a8n | a8o
	goto b
of:
	adP = *(*int32)(unsafe.Add(a, uint32(b)+412))
	a7Q = *(*int32)(unsafe.Add(a, uint32(adP)+2))
	a7R = *(*int32)(unsafe.Add(a, uint32(b)+416))
	adQ = *(*int32)(unsafe.Add(a, uint32(a7R)+12))
	adR = int32(*(*uint16)(unsafe.Add(a, uint32(adP)+1)))
	if adR != 0 {
		goto q9
	}
	nN = adQ
	goto ex
oe:
	adx = *(*int32)(unsafe.Add(a, uint32(b)+412))
	a7C = *(*int32)(unsafe.Add(a, uint32(adx)+2))
	zt = int32(uint32(a7C) >> 8)
	a7D = *(*int32)(unsafe.Add(a, uint32(b)+416))
	zu = *(*int32)(unsafe.Add(a, uint32(a7D)+12))
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(adx)+1)))
	if i4 == 0 {
		i5 = zu
		goto e1
	}
	ady = i4 & 7
	if ady != 0 {
		goto v4
	}
	zv = zu
	adG = i4
v5:
	if uint32(i4) < 8 {
		i5 = zv
		goto e1
	}
	adH = zv
	adI = adG
v6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dn = 16
	a7E = *(*int32)(unsafe.Add(a, uint32(adH+dn)))
	a7F = *(*int32)(unsafe.Add(a, uint32(a7E+dn)))
	a7G = *(*int32)(unsafe.Add(a, uint32(a7F+dn)))
	a7H = *(*int32)(unsafe.Add(a, uint32(a7G+dn)))
	a7I = *(*int32)(unsafe.Add(a, uint32(a7H+dn)))
	a7J = *(*int32)(unsafe.Add(a, uint32(a7I+dn)))
	a7K = *(*int32)(unsafe.Add(a, uint32(a7J+dn)))
	adJ = *(*int32)(unsafe.Add(a, uint32(a7K+dn)))
	adK = adI - 8
	if adK != 0 {
		adH = adJ
		adI = adK
		goto v6
	}
	i5 = adJ
e1:
	a7L = *(*int32)(unsafe.Add(a, uint32(i5)))
	a7M = *(*int32)(unsafe.Add(a, uint32(a7L)+4))
	adL = int32(uint32(a7M)>>6) & 31
	if uint32(zt) < uint32(adL) {
		goto v7
	}
	a7N = *(*int32)(unsafe.Add(a, uint32(i5)+8))
	adM = a7N + (zt-adL)<<3
v8:
	bux = *(*int64)(unsafe.Add(a, uint32(adM)))
	adN = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = adN + 8
	*(*int64)(unsafe.Add(a, uint32(adN))) = bux
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	adO = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = adO + 6
	a7O = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a7P = int32(*(*uint8)(unsafe.Add(a, uint32(adO)+6)))
	aa = a7O | a7P
	goto b
od:
	adn = *(*int32)(unsafe.Add(a, uint32(b)+416))
	ado = *(*int32)(unsafe.Add(a, uint32(adn)+4))
	adp = *(*int32)(unsafe.Add(a, uint32(adn)+44))
	a7y = *(*int32)(unsafe.Add(a, uint32(adp-16)))
	a7z = int32(*(*uint16)(unsafe.Add(a, uint32(a7y+18))))
	adq = a7z - 1
	adr = ado - adq
	if uint32(adr) <= uint32(ado) {
		goto v9
	}
	ads = 0
wa:
	adt = 0
	m.StepsLeft = c - 1
	adu = Fn1191(m, d, ads, adp+adq<<3, adt)
	a = m.M
	c = m.StepsLeft
	if adu == adt {
		goto wb
	}
	adv = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = adv + 8
	*(*int64)(unsafe.Add(a, uint32(adv))) = base.I64_extend_i32_u(adu) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	adw = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = adw + 1
	a7A = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a7B = int32(*(*uint8)(unsafe.Add(a, uint32(adw)+1)))
	aa = a7A | a7B
	goto b
oc:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+416))
	a7i = m.G0
	aj = a7i - 16
	m.G0 = aj
	cp = dm & -4
	switch dm & 3 {
	case 0:
		goto wc
	case 1:
		goto wd
	default:
	}
	a7p = *(*int32)(unsafe.Add(a, uint32(cp)+32))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = a7p
	adj = 12
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = d + adj
	a7q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj + 4
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = a7q
	*(*int32)(unsafe.Add(a, uint32(aj))) = dm
	a7r = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	m.StepsLeft = c - 1
	adk = Fn5256(m, d, aj+adj, a7r, aj)
	a = m.M
	c = m.StepsLeft
	if adk != 0 {
		zs = adk
		goto e2
	}
	gB = 0
bb:
	a7u = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	a7v = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	*(*int32)(unsafe.Add(a, uint32(a7u))) = a7v
	m.G0 = aj + 16
	if gB == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	adl = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = adl + 8
	*(*int64)(unsafe.Add(a, uint32(adl))) = base.I64_extend_i32_u(gB) | -498216206336
	adm = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = adm + 1
	a7w = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a7x = int32(*(*uint8)(unsafe.Add(a, uint32(adm)+1)))
	aa = a7w | a7x
	goto b
ob:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+412))
	ac3 = *(*int32)(unsafe.Add(a, uint32(eH)+1))
	a68 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	ac4 = a68 - 8
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ac4
	j8 = *(*int64)(unsafe.Add(a, uint32(ac4)))
	if j8&-4294967296 == -541165879296 {
		goto we
	}
	if 18446743528248705023 < uint64(j8) {
		goto eD
	}
	ke = base.F64_reinterpret_i64(j8)
	ac5 = 0
	if base.B2i32(base.F64_ge(ke, float64(-2.147483648e+09)) == ac5)|base.B2i32(9218868437227405311 < uint64(j8&9223372036854775807))|(base.B2i32(base.F64_le(ke, float64(2.147483647e+09)) == ac5)|base.F64_ne(ke, base.F64_trunc(ke))) != 0 {
		goto eD
	}
	ac6 = base.I32_trunc_sat_f64_s(ke)
wf:
	ac7 = *(*int32)(unsafe.Add(a, uint32(eH)+5))
	ac8 = ac6 - ac7
	a69 = *(*int32)(unsafe.Add(a, uint32(eH)+9))
	if uint32(ac8) < uint32(a69-ac7+1) {
		goto wg
	}
	ade = ac3
wh:
	adf = ade + eH
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = adf
	a7g = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a7h = int32(*(*uint8)(unsafe.Add(a, uint32(adf))))
	aa = a7g | a7h
	goto b
oa:
	ac1 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ac1 + 8
	*(*int64)(unsafe.Add(a, uint32(ac1))) = -515396075519
	ac2 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ac2 + 1
	a66 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a67 = int32(*(*uint8)(unsafe.Add(a, uint32(ac2)+1)))
	aa = a66 | a67
	goto b
n9:
	acZ = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = acZ + 8
	*(*int64)(unsafe.Add(a, uint32(acZ))) = -515396075520
	ac0 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ac0 + 1
	a64 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a65 = int32(*(*uint8)(unsafe.Add(a, uint32(ac0)+1)))
	aa = a64 | a65
	goto b
n8:
	acX = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = acX + 8
	*(*int64)(unsafe.Add(a, uint32(acX))) = -532575944704
	acY = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = acY + 1
	a62 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a63 = int32(*(*uint8)(unsafe.Add(a, uint32(acY)+1)))
	aa = a62 | a63
	goto b
n7:
	acV = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = acV + 8
	*(*int64)(unsafe.Add(a, uint32(acV))) = -541165879295
	acW = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = acW + 1
	a60 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a61 = int32(*(*uint8)(unsafe.Add(a, uint32(acW)+1)))
	aa = a60 | a61
	goto b
n6:
	acT = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = acT + 8
	*(*int64)(unsafe.Add(a, uint32(acT))) = -541165879296
	acU = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = acU + 1
	a6Y = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a6Z = int32(*(*uint8)(unsafe.Add(a, uint32(acU)+1)))
	aa = a6Y | a6Z
	goto b
n5:
	a6P = *(*int32)(unsafe.Add(a, uint32(b)+368))
	zn = *(*int32)(unsafe.Add(a, uint32(a6P)+48))
	if zn == 0 {
		goto c
	}
	a6Q = *(*int32)(unsafe.Add(a, uint32(b)+412))
	acM = *(*int32)(unsafe.Add(a, uint32(a6Q)+1))
	a6R = *(*int32)(unsafe.Add(a, uint32(zn)))
	if uint32(a6R) <= uint32(acM) {
		goto c
	}
	acN = zn + 8
	if acN != 0 {
		goto wi
	}
	zo = 4
wj:
	if zo != 0 {
		goto wk
	}
	acO = 4
wl:
	a6S = *(*int32)(unsafe.Add(a, uint32(acM<<2+acO)))
	acP = a6S & -8
	a6T = *(*int32)(unsafe.Add(a, uint32(acP)))
	a6U = *(*int32)(unsafe.Add(a, uint32(a6T)))
	a6V = *(*int32)(unsafe.Add(a, uint32(a6U)))
	if a6V != 25457472 {
		goto rt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = acP
	m.StepsLeft = c - 1
	acQ = Fn5555(m, d, f)
	a = m.M
	c = m.StepsLeft
	if acQ == 0 {
		goto wm
	}
	acR = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = acR + 8
	*(*int64)(unsafe.Add(a, uint32(acR))) = base.I64_extend_i32_u(acQ) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	acS = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = acS + 5
	a6W = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a6X = int32(*(*uint8)(unsafe.Add(a, uint32(acS)+5)))
	aa = a6W | a6X
	goto b
n4:
	a6K = *(*int32)(unsafe.Add(a, uint32(b)+368))
	zl = *(*int32)(unsafe.Add(a, uint32(a6K)+48))
	if zl == 0 {
		goto c
	}
	a6L = *(*int32)(unsafe.Add(a, uint32(b)+412))
	acH = *(*int32)(unsafe.Add(a, uint32(a6L)+1))
	a6M = *(*int32)(unsafe.Add(a, uint32(zl)))
	if uint32(a6M) <= uint32(acH) {
		goto c
	}
	acI = zl + 8
	if acI != 0 {
		goto wn
	}
	zm = 4
wo:
	if zm != 0 {
		goto wp
	}
	acJ = 4
wq:
	buv = int64(*(*uint32)(unsafe.Add(a, uint32(acH<<2+acJ))))
	acK = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = acK + 8
	*(*int64)(unsafe.Add(a, uint32(acK))) = buv&4294967288 | -498216206336
	acL = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = acL + 5
	a6N = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a6O = int32(*(*uint8)(unsafe.Add(a, uint32(acL)+5)))
	aa = a6N | a6O
	goto b
n3:
	acC = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = acC + 8
	a6F = *(*int32)(unsafe.Add(a, uint32(b)+368))
	zj = *(*int32)(unsafe.Add(a, uint32(a6F)+48))
	if zj == 0 {
		goto c
	}
	a6G = *(*int32)(unsafe.Add(a, uint32(b)+412))
	acD = *(*int32)(unsafe.Add(a, uint32(a6G)+1))
	a6H = *(*int32)(unsafe.Add(a, uint32(zj)))
	if uint32(a6H) <= uint32(acD) {
		goto c
	}
	acE = zj + 8
	if acE != 0 {
		goto wr
	}
	zk = 4
ws:
	if zk != 0 {
		goto wt
	}
	acF = 4
wu:
	buu = int64(*(*uint32)(unsafe.Add(a, uint32(acD<<2+acF))))
	*(*int64)(unsafe.Add(a, uint32(acC))) = buu&4294967288 | -498216206336
	acG = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = acG + 5
	a6I = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a6J = int32(*(*uint8)(unsafe.Add(a, uint32(acG)+5)))
	aa = a6I | a6J
	goto b
n2:
	acz = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = acz + 8
	a6z = *(*int32)(unsafe.Add(a, uint32(d)+112))
	a6A = *(*int32)(unsafe.Add(a, uint32(a6z)+uint32(_consts[11])))
	a6B = *(*int32)(unsafe.Add(a, uint32(b)+412))
	a6C = int32(*(*uint8)(unsafe.Add(a, uint32(a6B)+1)))
	acA = 2
	but = int64(*(*uint32)(unsafe.Add(a, uint32(a6A+a6C<<(uint(acA)%32)))))
	*(*int64)(unsafe.Add(a, uint32(acz))) = but | -485331304448
	acB = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = acB + acA
	a6D = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a6E = int32(*(*uint8)(unsafe.Add(a, uint32(acB)+2)))
	aa = a6D | a6E
	goto b
n1:
	a6a = *(*int32)(unsafe.Add(a, uint32(b)+408))
	zi = a6a - 8
	bur = int64(*(*uint32)(unsafe.Add(a, uint32(zi)+4)))
	if bur<<32 != -489626271744 {
		goto wv
	}
ww:
	acy = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = acy + 1
	a6x = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a6y = int32(*(*uint8)(unsafe.Add(a, uint32(acy)+1)))
	aa = a6x | a6y
	goto b
n0:
	acr = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = acr + 8
	a55 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	zg = *(*int32)(unsafe.Add(a, uint32(a55)+48))
	if zg == 0 {
		goto c
	}
	a56 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	acs = *(*int32)(unsafe.Add(a, uint32(a56)+1))
	a57 = *(*int32)(unsafe.Add(a, uint32(zg)))
	if uint32(a57) <= uint32(acs) {
		goto c
	}
	act = zg + 8
	if act != 0 {
		goto wx
	}
	zh = 4
wy:
	if zh != 0 {
		goto wz
	}
	acu = 4
wA:
	buq = int64(*(*uint32)(unsafe.Add(a, uint32(acs<<2+acu))))
	*(*int64)(unsafe.Add(a, uint32(acr))) = buq&4294967288 | -489626271744
	acv = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = acv + 5
	a58 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a59 = int32(*(*uint8)(unsafe.Add(a, uint32(acv)+5)))
	aa = a58 | a59
	goto b
nZ:
	a52 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bup = *(*int64)(unsafe.Add(a, uint32(a52)+1))
	acp = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = acp + 8
	*(*int64)(unsafe.Add(a, uint32(acp))) = bup
	acq = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = acq + 9
	a53 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a54 = int32(*(*uint8)(unsafe.Add(a, uint32(acq)+9)))
	aa = a53 | a54
	goto b
nY:
	acn = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = acn + 8
	a5Z = *(*int32)(unsafe.Add(a, uint32(b)+412))
	buo = int64(*(*uint32)(unsafe.Add(a, uint32(a5Z)+1)))
	*(*int64)(unsafe.Add(a, uint32(acn))) = buo | -541165879296
	aco = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aco + 5
	a50 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a51 = int32(*(*uint8)(unsafe.Add(a, uint32(aco)+5)))
	aa = a50 | a51
	goto b
nX:
	acl = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = acl + 8
	a5W = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bun = int64(*(*int8)(unsafe.Add(a, uint32(a5W)+1)))
	*(*int64)(unsafe.Add(a, uint32(acl))) = bun&4294967295 | -541165879296
	acm = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = acm + 2
	a5X = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a5Y = int32(*(*uint8)(unsafe.Add(a, uint32(acm)+2)))
	aa = a5X | a5Y
	goto b
nW:
	aci = *(*int32)(unsafe.Add(a, uint32(b)+408))
	acj = 8
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aci + acj
	a5S = *(*int32)(unsafe.Add(a, uint32(b)+412))
	a5T = *(*int32)(unsafe.Add(a, uint32(a5S)))
	*(*int64)(unsafe.Add(a, uint32(aci))) = base.I64_extend_i32_u(int32(uint32(a5T)>>(uint(acj)%32))) | -541165879296
	ack = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ack + 4
	a5U = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a5V = int32(*(*uint8)(unsafe.Add(a, uint32(ack)+4)))
	aa = a5U | a5V
	goto b
nV:
	acg = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = acg + 8
	a5P = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bum = int64(*(*uint16)(unsafe.Add(a, uint32(a5P)+1)))
	*(*int64)(unsafe.Add(a, uint32(acg))) = bum | -541165879296
	ach = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ach + 3
	a5Q = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a5R = int32(*(*uint8)(unsafe.Add(a, uint32(ach)+3)))
	aa = a5Q | a5R
	goto b
nU:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	a5w = *(*int32)(unsafe.Add(a, uint32(b)+368))
	zd = *(*int32)(unsafe.Add(a, uint32(a5w)+48))
	if zd == 0 {
		goto c
	}
	a5x = *(*int32)(unsafe.Add(a, uint32(b)+412))
	ab7 = *(*int32)(unsafe.Add(a, uint32(a5x)+1))
	a5y = *(*int32)(unsafe.Add(a, uint32(zd)))
	if uint32(a5y) <= uint32(ab7) {
		goto c
	}
	ab8 = zd + 8
	if ab8 != 0 {
		goto wB
	}
	ze = 4
wC:
	if ze != 0 {
		goto wD
	}
	ab9 = 4
wE:
	a5z = *(*int32)(unsafe.Add(a, uint32(ab7<<2+ab9)))
	a5A = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = kT
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = a5A
	aca = a5z & -8
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = aca
	acb = *(*int32)(unsafe.Add(a, uint32(d)+88))
	a5B = *(*int32)(unsafe.Add(a, uint32(acb)+72))
	a5C = *(*int32)(unsafe.Add(a, uint32(a5B+56)))
	m8 = *(*int32)(unsafe.Add(a, uint32(a5C)+844))
	m.StepsLeft = c - 1
	Fn6985(m, b+428, m8, d, aca)
	a = m.M
	c = m.StepsLeft
	a5D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+432)))
	if a5D != 0 {
		goto wF
	}
	m.StepsLeft = c - 1
	a5K = Fn6640(m, d, acb+72, ab, e)
	a = m.M
	c = m.StepsLeft
	a5L = *(*int32)(unsafe.Add(a, uint32(b)+520))
	a5M = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(a5L))) = a5M
	if a5K == 0 {
		goto wG
	}
wH:
	ace = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ace + 8
	bul = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(ace))) = bul
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	acf = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = acf + 5
	a5N = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a5O = int32(*(*uint8)(unsafe.Add(a, uint32(acf)+5)))
	aa = a5N | a5O
	goto b
nT:
	abU = *(*int32)(unsafe.Add(a, uint32(b)+408))
	abV = 8
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = abU + abV
	*(*int64)(unsafe.Add(a, uint32(abU))) = -532575944704
	a5c = *(*int32)(unsafe.Add(a, uint32(b)+416))
	abW = 12
	a5d = *(*int32)(unsafe.Add(a, uint32(b)+412))
	a5e = *(*int32)(unsafe.Add(a, uint32(b)+408))
	abX = 0
	a5f = m.G0
	ai = a5f - 48
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+44)) = abX
	abY = d + abW
	*(*int32)(unsafe.Add(a, uint32(ai)+36)) = abY
	a5g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = a5g
	*(*int32)(unsafe.Add(a, uint32(ai)+24)) = abY
	*(*int32)(unsafe.Add(a, uint32(ai)+32)) = abX
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai + 24
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = ai + 36
	a5h = *(*int32)(unsafe.Add(a, uint32(n)))
	zb = *(*int32)(unsafe.Add(a, uint32(a5h)+48))
	if zb != 0 {
		goto wI
	}
wJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
nS:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	a4Q = *(*int32)(unsafe.Add(a, uint32(b)+368))
	y5 = *(*int32)(unsafe.Add(a, uint32(a4Q)+48))
	if y5 == 0 {
		goto c
	}
	abE = *(*int32)(unsafe.Add(a, uint32(b)+412))
	abF = *(*int32)(unsafe.Add(a, uint32(abE)+1))
	a4R = *(*int32)(unsafe.Add(a, uint32(y5)))
	if uint32(a4R) <= uint32(abF) {
		goto c
	}
	abG = y5 + 8
	if abG != 0 {
		goto wK
	}
	y6 = 4
wL:
	if y6 != 0 {
		goto wM
	}
	abH = 4
wN:
	a4S = *(*int32)(unsafe.Add(a, uint32(abF<<2+abH)))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = a4S & -8
	a4T = *(*int32)(unsafe.Add(a, uint32(b)+416))
	y7 = a4T + 12
	a4U = int32(*(*uint8)(unsafe.Add(a, uint32(abE)+5)))
	switch a4U - 15 {
	case 0, 2:
		goto wO
	default:
	}
	m7 = 0
	a4V = m.G0
	am = a4V - 48
	m.G0 = am
	*(*uint16)(unsafe.Add(a, uint32(am)+28)) = uint16(m7)
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = m7
	a4W = *(*int32)(unsafe.Add(a, uint32(j)))
	a4X = *(*int32)(unsafe.Add(a, uint32(y7)))
	m.StepsLeft = c - 1
	a4Y = Fn6855(m, d, a4W, a4X, am+12, am+24)
	a = m.M
	c = m.StepsLeft
	if a4Y == m7 {
		goto bc
	}
	att = *(*int64)(unsafe.Add(a, uint32(am)+24))
	if att&1095216660480 == 0 {
		goto bc
	}
	abI = base.I32_wrap_i64(att)
	if abI&24 != 0 {
		goto bc
	}
	y8 = int32(uint32(abI) >> 8)
	y9 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	a4Z = *(*int32)(unsafe.Add(a, uint32(y9)))
	a40 = *(*int32)(unsafe.Add(a, uint32(a4Z)+4))
	abJ = int32(uint32(a40)>>6) & 31
	if uint32(y8) < uint32(abJ) {
		goto wP
	}
	a41 = *(*int32)(unsafe.Add(a, uint32(y9)+8))
	abK = a41 + (y8-abJ)<<3
wQ:
	atu = *(*int64)(unsafe.Add(a, uint32(abK)))
	*(*int64)(unsafe.Add(a, uint32(e))) = atu
	if atu == -506806140928 {
		goto bc
	}
	abR = 1
wR:
	m.G0 = am + 48
	if abR != 0 {
		goto e3
	}
	goto ei
nR:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	a4r = *(*int32)(unsafe.Add(a, uint32(d)+88))
	a4s = *(*int32)(unsafe.Add(a, uint32(a4r)+72))
	a4t = *(*int32)(unsafe.Add(a, uint32(a4s+56)))
	a4u = *(*int32)(unsafe.Add(a, uint32(a4t)+836))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = a4u
	a4v = *(*int32)(unsafe.Add(a, uint32(b)+368))
	y0 = *(*int32)(unsafe.Add(a, uint32(a4v)+48))
	if y0 == 0 {
		goto c
	}
	abn = *(*int32)(unsafe.Add(a, uint32(b)+412))
	abo = *(*int32)(unsafe.Add(a, uint32(abn)+1))
	a4w = *(*int32)(unsafe.Add(a, uint32(y0)))
	if uint32(a4w) <= uint32(abo) {
		goto c
	}
	abp = y0 + 8
	if abp != 0 {
		goto wS
	}
	y1 = 4
wT:
	if y1 != 0 {
		goto wU
	}
	abq = 4
wV:
	a4x = *(*int32)(unsafe.Add(a, uint32(abo<<2+abq)))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = a4x & -8
	a4y = int32(*(*uint8)(unsafe.Add(a, uint32(abn)+5)))
	switch a4y - 15 {
	case 0, 2:
		goto wW
	default:
	}
	m6 = 0
	a4z = m.G0
	al = a4z - 48
	m.G0 = al
	*(*uint16)(unsafe.Add(a, uint32(al)+28)) = uint16(m6)
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = m6
	a4A = *(*int32)(unsafe.Add(a, uint32(j)))
	a4B = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = c - 1
	a4C = Fn6855(m, d, a4A, a4B, al+12, al+24)
	a = m.M
	c = m.StepsLeft
	if a4C == m6 {
		goto bd
	}
	atr = *(*int64)(unsafe.Add(a, uint32(al)+24))
	if atr&1095216660480 == 0 {
		goto bd
	}
	abr = base.I32_wrap_i64(atr)
	if abr&24 != 0 {
		goto bd
	}
	y2 = int32(uint32(abr) >> 8)
	y3 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	a4D = *(*int32)(unsafe.Add(a, uint32(y3)))
	a4E = *(*int32)(unsafe.Add(a, uint32(a4D)+4))
	abs = int32(uint32(a4E)>>6) & 31
	if uint32(y2) < uint32(abs) {
		goto wX
	}
	a4F = *(*int32)(unsafe.Add(a, uint32(y3)+8))
	abt = a4F + (y2-abs)<<3
wY:
	ats = *(*int64)(unsafe.Add(a, uint32(abt)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ats
	if ats == -506806140928 {
		goto bd
	}
	abA = 1
wZ:
	m.G0 = al + 48
	if abA != 0 {
		goto e4
	}
	goto eh
nQ:
	pc = -523986010112
	a4i = *(*int32)(unsafe.Add(a, uint32(b)+408))
	abd = a4i - 8
	abe = *(*int32)(unsafe.Add(a, uint32(abd)))
	abf = *(*int32)(unsafe.Add(a, uint32(abe)))
	a4j = *(*int32)(unsafe.Add(a, uint32(abf)))
	abg = *(*int32)(unsafe.Add(a, uint32(a4j)))
	a4k = int32(*(*uint8)(unsafe.Add(a, uint32(abg)+6)))
	if a4k&2 != 0 {
		j7 = pc
		goto be
	}
	m5 = abe
	abh = abg
	abi = abf
w0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if abh == 25511648 {
		goto w1
	}
	a4l = int32(*(*uint8)(unsafe.Add(a, uint32(abi)+4)))
	if a4l&48 != 0 {
		j7 = pc
		goto be
	}
	a4m = *(*int32)(unsafe.Add(a, uint32(m5)+8))
	if a4m != 25500332 {
		j7 = pc
		goto be
	}
	abj = *(*int32)(unsafe.Add(a, uint32(m5+16)))
	abk = *(*int32)(unsafe.Add(a, uint32(abj)))
	a4n = *(*int32)(unsafe.Add(a, uint32(abk)))
	abl = *(*int32)(unsafe.Add(a, uint32(a4n)))
	a4o = int32(*(*uint8)(unsafe.Add(a, uint32(abl)+6)))
	if a4o&2 == 0 {
		m5 = abj
		abh = abl
		abi = abk
		goto w0
	}
	j7 = pc
be:
	*(*int64)(unsafe.Add(a, uint32(abd))) = j7
	abm = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = abm + 1
	a4p = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a4q = int32(*(*uint8)(unsafe.Add(a, uint32(abm)+1)))
	aa = a4p | a4q
	goto b
nP:
	a4g = *(*int32)(unsafe.Add(a, uint32(b)+412))
	abc = int32(*(*uint8)(unsafe.Add(a, uint32(a4g)+1)))
	if 10 <= uint32(abc) {
		goto ru
	}
	a4h = *(*int32)(unsafe.Add(a, uint32(abc<<2)+uint32(_consts[12])))
	m.StepsLeft = c - 1
	Fn11038(m, d, a4h, 0, 1)
	a = m.M
	c = m.StepsLeft
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
nO:
	a4c = *(*int32)(unsafe.Add(a, uint32(b)+408))
	aba = a4c - 8
	bug = *(*int64)(unsafe.Add(a, uint32(aba)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bug
	m.StepsLeft = c - 1
	a4d = Fn5183(m, d, e, aba)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	if a4d == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	abb = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = abb + 1
	a4e = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a4f = int32(*(*uint8)(unsafe.Add(a, uint32(abb)+1)))
	aa = a4e | a4f
	goto b
nN:
	a07 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	a08 = int32(*(*uint8)(unsafe.Add(a, uint32(a07))))
	if a08&128 == 0 {
		goto ch
	}
	a09 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	a1a = *(*int32)(unsafe.Add(a, uint32(a09)+548))
	if a1a == 0 {
		goto ch
	}
	ZC = *(*int32)(unsafe.Add(a, uint32(b)+412))
	a1b = *(*int32)(unsafe.Add(a, uint32(hz)))
	a1c = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1b)+8))))
	ZD = a1c - 1
	ZE = *(*int32)(unsafe.Add(a, uint32(hz)))
	a1d = *(*int32)(unsafe.Add(a, uint32(ZE)))
	if uint32(a1d) <= uint32(ZD) {
		goto ch
	}
	x9 = 0
	a1e = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ZE)+4))))
	ZF = a1e + ZD*40
	ya = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ZF)+8))))
	if ya == x9 {
		yb = x9
		goto e5
	}
	a1f = *(*int32)(unsafe.Add(a, uint32(ya&-1048576)+4))
	ZG = *(*int32)(unsafe.Add(a, uint32(a1f)+68))
	a1g = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ZG)+1028))))
	if a1g != 0 {
		goto w2
	}
w3:
	yb = ya
e5:
	if ZC != 0 {
		goto w4
	}
	ZJ = -1
w5:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ZF)+28)), uint32(ZJ))
ch:
	ZK = *(*int32)(unsafe.Add(a, uint32(b)+412))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(ZK))))
	ZL = int32(*(*uint16)(unsafe.Add(a, uint32(ZK)+1)))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ZL
	a1j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+256)))
	eC = gw + 125
	gx = base.B2i32(uint32(eC&255) < 3)
	if gw == 121 {
		goto w6
	}
	ZM = 0
w7:
	a1k = a1j&252 | (gx | ZM)
	*(*uint8)(unsafe.Add(a, uint32(b)+256)) = uint8(a1k)
	a1l = *(*int32)(unsafe.Add(a, uint32(b)+408))
	yc = a1l - (ZL+gx)<<3
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = yc
	ZN = yc - 16
	atn = *(*int64)(unsafe.Add(a, uint32(ZN)))
	if atn&-4294967296 == -498216206336 {
		goto w8
	}
	if uint32(eC&255) < 3 {
		goto s
	}
	if 1 < uint32((gw-119)&255) {
		goto bf
	}
	m.StepsLeft = c - 1
	yd = Fn6416(m, d, -1, yc-8, 25355324)
	a = m.M
	c = m.StepsLeft
	if yd == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = yd
	m.StepsLeft = c - 1
	Fn11038(m, d, 70, b - -64, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, yd)
	a = m.M
	c = m.StepsLeft
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
al:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+408))
	Zx = *(*int32)(unsafe.Add(a, uint32(b)+412))
	a02 = int32(*(*uint8)(unsafe.Add(a, uint32(Zx))))
	if a02&254 == 134 {
		goto w9
	}
	x8 = eB - 24
	Zy = eB - 8
	Zz = eB - 16
	atm = -532575944704
	ZA = -2
xa:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = atm
	m.StepsLeft = c - 1
	a03 = Fn5182(m, d, Zx, Zz, x8, Zy, e, x8)
	a = m.M
	c = m.StepsLeft
	if a03 == 0 {
		goto xb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	ZB = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ZB + 1
	a04 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = a04 + ZA<<3
	a05 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a06 = int32(*(*uint8)(unsafe.Add(a, uint32(ZB)+1)))
	aa = a05 | a06
	goto b
nM:
	a0Q = *(*int32)(unsafe.Add(a, uint32(b)+416))
	a0R = int32(*(*uint8)(unsafe.Add(a, uint32(a0Q))))
	if a0R&128 == 0 {
		goto al
	}
	a0S = *(*int32)(unsafe.Add(a, uint32(d)+112))
	a0T = *(*int32)(unsafe.Add(a, uint32(a0S)+548))
	if a0T == 0 {
		goto al
	}
	Zp = *(*int32)(unsafe.Add(a, uint32(b)+412))
	a0U = *(*int32)(unsafe.Add(a, uint32(hz)))
	a0V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a0U)+8))))
	Zq = a0V - 1
	Zr = *(*int32)(unsafe.Add(a, uint32(hz)))
	a0W = *(*int32)(unsafe.Add(a, uint32(Zr)))
	if uint32(a0W) <= uint32(Zq) {
		goto al
	}
	x5 = 0
	a0X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Zr)+4))))
	Zs = a0X + Zq*40
	x6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Zs)+8))))
	if x6 == x5 {
		x7 = x5
		goto e6
	}
	a0Y = *(*int32)(unsafe.Add(a, uint32(x6&-1048576)+4))
	Zt = *(*int32)(unsafe.Add(a, uint32(a0Y)+68))
	a0Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Zt)+1028))))
	if a0Z != 0 {
		goto xc
	}
xd:
	x7 = x6
e6:
	if Zp != 0 {
		goto xe
	}
	Zw = -1
xf:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Zs)+28)), uint32(Zw))
	goto al
nL:
	a0D = *(*int32)(unsafe.Add(a, uint32(b)+412))
	x2 = int32(*(*uint16)(unsafe.Add(a, uint32(a0D)+1)))
	a0E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+268)))
	a0F = a0E & 252
	*(*uint8)(unsafe.Add(a, uint32(b)+268)) = uint8(a0F)
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = x2
	a0G = *(*int32)(unsafe.Add(a, uint32(b)+408))
	x3 = a0G - x2<<3
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = x3
	Zm = x3 - 16
	atl = *(*int64)(unsafe.Add(a, uint32(Zm)))
	if atl&-4294967296 != -498216206336 {
		goto e7
	}
	a0H = *(*int32)(unsafe.Add(a, uint32(d)+88))
	a0I = *(*int32)(unsafe.Add(a, uint32(a0H)+72))
	a0J = *(*int32)(unsafe.Add(a, uint32(a0I+56)))
	a0K = *(*int32)(unsafe.Add(a, uint32(a0J)+864))
	if a0K != base.I32_wrap_i64(atl) {
		goto e7
	}
	if x2 != 0 {
		goto xg
	}
	Zn = 8637704
xh:
	m.StepsLeft = c - 1
	a0L = Fn1410(m, d, Zn, Zm)
	a = m.M
	c = m.StepsLeft
	if a0L != 0 {
		goto e8
	}
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
nK:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	mE = *(*int32)(unsafe.Add(a, uint32(b)+408))
	YT = mE - 16
	atk = *(*int64)(unsafe.Add(a, uint32(YT)))
	if atk&-4294967296 == -498216206336 {
		goto xi
	}
	m.StepsLeft = c - 1
	aZ4 = Fn6873(m, d, YT, -2, mE-24)
	a = m.M
	c = m.StepsLeft
	xM = aZ4
xj:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = xM
	if xM == 0 {
		goto xk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 2
	aZ5 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	xN = aZ5 - 24
	o9 = *(*int64)(unsafe.Add(a, uint32(xN)))
	j6 = o9 & -4294967296
	if j6 <= -489626271745 {
		goto xl
	}
	if j6 == -485331304448 {
		goto xm
	}
	if j6 != -489626271744 {
		goto ci
	}
	xW = base.I32_wrap_i64(o9)
	Y6 = *(*int32)(unsafe.Add(a, uint32(xW)))
	if Y6&8 == 0 {
		goto xn
	}
	gu = Y6
	gv = xW
xo:
	if gu&512 == 0 {
		i0 = gv
		goto bg
	}
	if gu&2048 != 0 {
		goto xp
	}
	a0j = *(*int32)(unsafe.Add(a, uint32(gv)+8))
	if gu&64 != 0 {
		goto xq
	}
	eA = a0j
xr:
	mH = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	if gu&1024 != 0 {
		goto xs
	}
	a0m = int32(*(*uint16)(unsafe.Add(a, uint32(eA))))
	Zb = (a0m + 208) & 255
	if uint32(mH) < 2 {
		mI = Zb
		goto cj
	}
	Zc = Zb
	xZ = eA + 2
xt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a0n = int32(*(*uint16)(unsafe.Add(a, uint32(xZ))))
	Zd = Zc*10 + (a0n+208)&255
	Ze = xZ + 2
	if uint32(Ze) < uint32(eA+mH<<1) {
		Zc = Zd
		xZ = Ze
		goto xt
	}
	x0 = Zd
xu:
	if x0 < 0 {
		i0 = gv
		goto bg
	}
	mI = x0
cj:
	Zf = 1
	i0 = mI<<(uint(Zf)%32) | Zf
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = i0
e9:
	x1 = mE - 8
	Zi = mE - 32
	a0p = *(*int32)(unsafe.Add(a, uint32(b)+412))
	a0q = int32(*(*uint8)(unsafe.Add(a, uint32(a0p))))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = -1
	a0r = *(*int32)(unsafe.Add(a, uint32(b)+328))
	a0s = *(*int32)(unsafe.Add(a, uint32(a0r)))
	a0t = *(*int32)(unsafe.Add(a, uint32(a0s)))
	a0u = *(*int32)(unsafe.Add(a, uint32(a0t)))
	Zj = *(*int32)(unsafe.Add(a, uint32(a0u)+20))
	if Zj == 0 {
		goto fa
	}
	Zk = *(*int32)(unsafe.Add(a, uint32(Zj)+16))
	if Zk == 0 {
		goto fa
	}
	m.StepsLeft = c - 1
	a0v = m.T0[Zk].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, d, f, g, x1, Zi, b+520)
	a = m.M
	c = m.StepsLeft
	if a0v != 0 {
		goto fb
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 2
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
nJ:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	xv = *(*int32)(unsafe.Add(a, uint32(b)+408))
	mz = xv - 24
	atj = *(*int64)(unsafe.Add(a, uint32(mz)))
	if atj&-4294967296 == -498216206336 {
		goto xv
	}
	m.StepsLeft = c - 1
	aZv = Fn6873(m, d, mz, -3, xv-16)
	a = m.M
	c = m.StepsLeft
	xw = aZv
xw:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = xw
	if xw == 0 {
		goto xx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 2
	aZw = *(*int32)(unsafe.Add(a, uint32(b)+408))
	xx = aZw - 16
	o7 = *(*int64)(unsafe.Add(a, uint32(xx)))
	j5 = o7 & -4294967296
	if j5 <= -489626271745 {
		goto xy
	}
	if j5 == -485331304448 {
		goto xz
	}
	if j5 != -489626271744 {
		goto ck
	}
	xG = base.I32_wrap_i64(o7)
	YE = *(*int32)(unsafe.Add(a, uint32(xG)))
	if YE&8 == 0 {
		goto xA
	}
	gp = YE
	gq = xG
xB:
	if gp&512 == 0 {
		iZ = gq
		goto bh
	}
	if gp&2048 != 0 {
		goto xC
	}
	aZK = *(*int32)(unsafe.Add(a, uint32(gq)+8))
	if gp&64 != 0 {
		goto xD
	}
	ey = aZK
xE:
	mC = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	if gp&1024 != 0 {
		goto xF
	}
	aZN = int32(*(*uint16)(unsafe.Add(a, uint32(ey))))
	YJ = (aZN + 208) & 255
	if uint32(mC) < 2 {
		mD = YJ
		goto cl
	}
	YK = YJ
	xJ = ey + 2
xG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aZO = int32(*(*uint16)(unsafe.Add(a, uint32(xJ))))
	YL = YK*10 + (aZO+208)&255
	YM = xJ + 2
	if uint32(YM) < uint32(ey+mC<<1) {
		YK = YL
		xJ = YM
		goto xG
	}
	xK = YL
xH:
	if xK < 0 {
		iZ = gq
		goto bh
	}
	mD = xK
cl:
	YN = 1
	iZ = mD<<(uint(YN)%32) | YN
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = iZ
fc:
	xL = xv - 8
	aZQ = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aZR = int32(*(*uint8)(unsafe.Add(a, uint32(aZQ))))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = -1
	aZS = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aZT = *(*int32)(unsafe.Add(a, uint32(aZS)))
	aZU = *(*int32)(unsafe.Add(a, uint32(aZT)))
	aZV = *(*int32)(unsafe.Add(a, uint32(aZU)))
	YQ = *(*int32)(unsafe.Add(a, uint32(aZV)+20))
	if YQ == 0 {
		goto fd
	}
	YR = *(*int32)(unsafe.Add(a, uint32(YQ)+16))
	if YR == 0 {
		goto fd
	}
	m.StepsLeft = c - 1
	aZW = m.T0[YR].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, d, f, g, xL, mz, b+520)
	a = m.M
	c = m.StepsLeft
	if aZW != 0 {
		goto fe
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 2
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
nI:
	xc = *(*int32)(unsafe.Add(a, uint32(b)+408))
	dk = xc - 24
	bt2 = *(*int64)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bt2
	iW = xc - 16
	XD = xc - 8
	ath = *(*int64)(unsafe.Add(a, uint32(XD)))
	if ath&-4294967296 == -498216206336 {
		goto xI
	}
	m.StepsLeft = c - 1
	aYp = Fn6873(m, d, XD, -1, iW)
	a = m.M
	c = m.StepsLeft
	ge = aYp
xJ:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ge
	if ge == 0 {
		goto q
	}
	ha = *(*int64)(unsafe.Add(a, uint32(iW)))
	ati = ha & -4294967296
	if ati == -541165879296 {
		goto xK
	}
	if 18446743528248705023 < uint64(ha) {
		goto cm
	}
	px = base.F64_reinterpret_i64(ha)
	XF = 0
	if base.B2i32(base.F64_ge(px, float64(-2.147483648e+09)) == XF)|base.B2i32(9218868437227405311 < uint64(ha&9223372036854775807))|base.B2i32(base.F64_le(px, float64(2.147483647e+09)) == XF) != 0 {
		goto cm
	}
	xd = base.I32_trunc_sat_f64_s(px)
	if xd < 0 {
		goto cm
	}
	if base.F64_eq(px, base.F64_convert_i32_s(xd)) != 0 {
		mt = xd
		goto ff
	}
cm:
	if ati != -489626271744 {
		goto j
	}
	xe = base.I32_wrap_i64(ha)
	ms = *(*int32)(unsafe.Add(a, uint32(xe)))
	if ms&2048 == 0 {
		goto xL
	}
	mt = int32(uint32(ms) >> 16)
ff:
	aYq = *(*int32)(unsafe.Add(a, uint32(ge)))
	aYr = *(*int32)(unsafe.Add(a, uint32(aYq)))
	aYs = *(*int32)(unsafe.Add(a, uint32(aYr)))
	XG = *(*int32)(unsafe.Add(a, uint32(aYs)+20))
	if XG == 0 {
		goto fg
	}
	aYt = *(*int32)(unsafe.Add(a, uint32(XG)+12))
	if aYt == 0 {
		goto fg
	}
	XH = 1
	XK = ge
	XL = mt<<(uint(XH)%32) | XH
xM:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = XL
	aYw = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aYw
	aYx = *(*int32)(unsafe.Add(a, uint32(XK)))
	aYy = *(*int32)(unsafe.Add(a, uint32(aYx)))
	aYz = *(*int32)(unsafe.Add(a, uint32(aYy)))
	XM = *(*int32)(unsafe.Add(a, uint32(aYz)+20))
	if XM != 0 {
		goto xN
	}
xO:
	m.StepsLeft = c - 1
	aYA = Fn6978(m, d, f, e, ab, dk)
	a = m.M
	c = m.StepsLeft
	aYB = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aYC = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aYB))) = aYC
	if aYA == 0 {
		goto q
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	aZs = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aZs - 16
	Yr = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Yr + 1
	aZt = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aZu = int32(*(*uint8)(unsafe.Add(a, uint32(Yr)+1)))
	aa = aZt | aZu
	goto b
nH:
	VR = *(*int32)(unsafe.Add(a, uint32(b)+408))
	aL = VR - 16
	o0 = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o0
	bG = VR - 8
	atd = o0 & -4294967296
	if atd != -498216206336 {
		goto xP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ap
	mk = base.I32_wrap_i64(o0)
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = mk
	aXf = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = b + 428
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = aXf
	g9 = *(*int64)(unsafe.Add(a, uint32(bG)))
	atg = g9 & -4294967296
	if atg == -541165879296 {
		goto xQ
	}
	if 18446743528248705023 < uint64(g9) {
		goto cn
	}
	pw = base.F64_reinterpret_i64(g9)
	WQ = 0
	if base.B2i32(base.F64_ge(pw, float64(-2.147483648e+09)) == WQ)|base.B2i32(9218868437227405311 < uint64(g9&9223372036854775807))|base.B2i32(base.F64_le(pw, float64(2.147483647e+09)) == WQ) != 0 {
		goto cn
	}
	wU = base.I32_trunc_sat_f64_s(pw)
	if wU < 0 {
		goto cn
	}
	if base.F64_eq(pw, base.F64_convert_i32_s(wU)) != 0 {
		mm = wU
		goto fh
	}
cn:
	if atg != -489626271744 {
		goto k
	}
	wV = base.I32_wrap_i64(g9)
	ml = *(*int32)(unsafe.Add(a, uint32(wV)))
	if ml&2048 == 0 {
		goto xR
	}
	mm = int32(uint32(ml) >> 16)
fh:
	aXg = *(*int32)(unsafe.Add(a, uint32(mk)))
	aXh = *(*int32)(unsafe.Add(a, uint32(aXg)))
	aXi = *(*int32)(unsafe.Add(a, uint32(aXh)))
	WR = *(*int32)(unsafe.Add(a, uint32(aXi)+20))
	if WR == 0 {
		goto fi
	}
	aXj = *(*int32)(unsafe.Add(a, uint32(WR)+12))
	if aXj == 0 {
		goto fi
	}
	WS = 1
	WV = mm<<(uint(WS)%32) | WS
	WW = mk
xS:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = WV
	aXm = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aXm
	aXn = *(*int32)(unsafe.Add(a, uint32(WW)))
	aXo = *(*int32)(unsafe.Add(a, uint32(aXn)))
	aXp = *(*int32)(unsafe.Add(a, uint32(aXo)))
	WX = *(*int32)(unsafe.Add(a, uint32(aXp)+20))
	if WX != 0 {
		goto xT
	}
xU:
	m.StepsLeft = c - 1
	aXq = Fn6978(m, d, ah, e, ab, aL)
	a = m.M
	c = m.StepsLeft
	aXr = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aXs = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aXr))) = aXs
	if aXq != 0 {
		goto t
	}
ar:
	aYn = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aYo = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aYn))) = aYo
	goto b3
nG:
	aVG = *(*int32)(unsafe.Add(a, uint32(b)+368))
	ws = *(*int32)(unsafe.Add(a, uint32(aVG)+48))
	if ws == 0 {
		goto c
	}
	VH = *(*int32)(unsafe.Add(a, uint32(b)+412))
	VI = *(*int32)(unsafe.Add(a, uint32(VH)+1))
	aVH = *(*int32)(unsafe.Add(a, uint32(ws)))
	if uint32(aVH) <= uint32(VI) {
		goto c
	}
	wt = *(*int32)(unsafe.Add(a, uint32(b)+408))
	VJ = ws + 8
	if VJ != 0 {
		goto xV
	}
	wu = 4
xW:
	if wu != 0 {
		goto xX
	}
	VK = 4
xY:
	aVI = *(*int32)(unsafe.Add(a, uint32(VI<<2+VK)))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aVI & -8
	aVJ = int32(*(*uint8)(unsafe.Add(a, uint32(VH))))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	wv = wt - 16
	Fg = *(*int64)(unsafe.Add(a, uint32(wv)))
	if Fg&-4294967296 == -498216206336 {
		goto xZ
	}
	if Fg&-17179869184 == -532575944704 {
		goto x0
	}
	m.StepsLeft = c - 1
	aVK = Fn6871(m, d, wv)
	a = m.M
	c = m.StepsLeft
	mb = aVK
x1:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mb
	if mb == 0 {
		goto bi
	}
	VL = wt - 8
	VM = wt - 24
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = -1
	aVL = *(*int32)(unsafe.Add(a, uint32(mb)))
	aVM = *(*int32)(unsafe.Add(a, uint32(aVL)))
	aVN = *(*int32)(unsafe.Add(a, uint32(aVM)))
	VN = *(*int32)(unsafe.Add(a, uint32(aVN)+20))
	if VN == 0 {
		goto fj
	}
	VO = *(*int32)(unsafe.Add(a, uint32(VN)+16))
	if VO == 0 {
		goto fj
	}
	m.StepsLeft = c - 1
	aVO = m.T0[VO].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, d, f, g, VL, VM, b+520)
	a = m.M
	c = m.StepsLeft
	if aVO != 0 {
		goto fk
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
nF:
	aVr = *(*int32)(unsafe.Add(a, uint32(b)+368))
	wq = *(*int32)(unsafe.Add(a, uint32(aVr)+48))
	if wq == 0 {
		goto c
	}
	Vw = *(*int32)(unsafe.Add(a, uint32(b)+412))
	Vx = *(*int32)(unsafe.Add(a, uint32(Vw)+1))
	aVs = *(*int32)(unsafe.Add(a, uint32(wq)))
	if uint32(aVs) <= uint32(Vx) {
		goto c
	}
	Vy = *(*int32)(unsafe.Add(a, uint32(b)+408))
	Vz = wq + 8
	if Vz != 0 {
		goto x2
	}
	wr = 4
x3:
	if wr != 0 {
		goto x4
	}
	VA = 4
x5:
	aVt = *(*int32)(unsafe.Add(a, uint32(Vx<<2+VA)))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aVt & -8
	aVu = int32(*(*uint8)(unsafe.Add(a, uint32(Vw))))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	iM = Vy - 16
	Ff = *(*int64)(unsafe.Add(a, uint32(iM)))
	if Ff&-4294967296 == -498216206336 {
		goto x6
	}
	if Ff&-17179869184 == -532575944704 {
		goto x7
	}
	m.StepsLeft = c - 1
	aVv = Fn6871(m, d, iM)
	a = m.M
	c = m.StepsLeft
	ma = aVv
x8:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ma
	if ma == 0 {
		goto bj
	}
	VB = Vy - 8
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = -1
	aVw = *(*int32)(unsafe.Add(a, uint32(ma)))
	aVx = *(*int32)(unsafe.Add(a, uint32(aVw)))
	aVy = *(*int32)(unsafe.Add(a, uint32(aVx)))
	VC = *(*int32)(unsafe.Add(a, uint32(aVy)+20))
	if VC == 0 {
		goto fl
	}
	VD = *(*int32)(unsafe.Add(a, uint32(VC)+16))
	if VD == 0 {
		goto fl
	}
	m.StepsLeft = c - 1
	aVz = m.T0[VD].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, d, f, g, VB, iM, b+520)
	a = m.M
	c = m.StepsLeft
	if aVz != 0 {
		goto fm
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
nE:
	Vs = *(*int32)(unsafe.Add(a, uint32(b)+408))
	btW = *(*int64)(unsafe.Add(a, uint32(Vs-16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+328)) = uint32(btW)
	aVl = *(*int32)(unsafe.Add(a, uint32(b)+368))
	aVm = *(*int32)(unsafe.Add(a, uint32(b)+412))
	m.StepsLeft = c - 1
	aVn = Fn4331(m, d, aVl, aVm, f, Vs-8)
	a = m.M
	c = m.StepsLeft
	if aVn == 0 {
		goto x9
	}
	Vt = *(*int32)(unsafe.Add(a, uint32(b)+408))
	Vu = 8
	btX = *(*int64)(unsafe.Add(a, uint32(Vt-Vu)))
	*(*int64)(unsafe.Add(a, uint32(Vt-16))) = btX
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	Vv = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Vv + 5
	aVo = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aVo - Vu
	aVp = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aVq = int32(*(*uint8)(unsafe.Add(a, uint32(Vv)+5)))
	aa = aVp | aVq
	goto b
nD:
	aU9 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	wo = *(*int32)(unsafe.Add(a, uint32(aU9)+48))
	if wo == 0 {
		goto c
	}
	aVa = *(*int32)(unsafe.Add(a, uint32(b)+412))
	Vo = *(*int32)(unsafe.Add(a, uint32(aVa)+1))
	aVb = *(*int32)(unsafe.Add(a, uint32(wo)))
	if uint32(aVb) <= uint32(Vo) {
		goto c
	}
	aVc = *(*int32)(unsafe.Add(a, uint32(b)+408))
	Vp = wo + 8
	if Vp != 0 {
		goto ya
	}
	wp = 4
yb:
	if wp != 0 {
		goto yc
	}
	Vq = 4
yd:
	aVd = *(*int32)(unsafe.Add(a, uint32(Vo<<2+Vq)))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = kT
	aVe = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aVe
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = aVd & -8
	aVf = *(*int32)(unsafe.Add(a, uint32(d)+88))
	m.StepsLeft = c - 1
	aVg = Fn4722(m, d, aVf+72, ab, aVc-8)
	a = m.M
	c = m.StepsLeft
	aVh = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aVi = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aVh))) = aVi
	if aVg == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	Vr = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Vr + 5
	aVj = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aVk = int32(*(*uint8)(unsafe.Add(a, uint32(Vr)+5)))
	aa = aVj | aVk
	goto b
nC:
	aU1 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	Vi = aU1 - 8
	btV = *(*int64)(unsafe.Add(a, uint32(Vi)))
	*(*uint32)(unsafe.Add(a, uint32(b)+328)) = uint32(btV)
	aU2 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	wm = *(*int32)(unsafe.Add(a, uint32(aU2)+48))
	if wm == 0 {
		goto c
	}
	aU3 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	Vj = *(*int32)(unsafe.Add(a, uint32(aU3)+1))
	aU4 = *(*int32)(unsafe.Add(a, uint32(wm)))
	if uint32(aU4) <= uint32(Vj) {
		goto c
	}
	Vk = wm + 8
	if Vk != 0 {
		goto ye
	}
	wn = 4
yf:
	if wn != 0 {
		goto yg
	}
	Vl = 4
yh:
	aU5 = *(*int32)(unsafe.Add(a, uint32(Vj<<2+Vl)))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aU5 & -8
	m.StepsLeft = c - 1
	aU6 = Fn7012(m, d, f, g, Vi)
	a = m.M
	c = m.StepsLeft
	Vm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Vm
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 2
	if aU6 == Vm {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	Vn = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Vn + 5
	aU7 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aU8 = int32(*(*uint8)(unsafe.Add(a, uint32(Vn)+5)))
	aa = aU7 | aU8
	goto b
nB:
	U7 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	wi = U7 - 16
	btU = *(*int64)(unsafe.Add(a, uint32(wi)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = btU
	aUH = *(*int32)(unsafe.Add(a, uint32(b)+368))
	wj = *(*int32)(unsafe.Add(a, uint32(aUH)+48))
	if wj == 0 {
		goto c
	}
	aUI = *(*int32)(unsafe.Add(a, uint32(b)+412))
	U8 = *(*int32)(unsafe.Add(a, uint32(aUI)+1))
	aUJ = *(*int32)(unsafe.Add(a, uint32(wj)))
	if uint32(aUJ) <= uint32(U8) {
		goto c
	}
	U9 = wj + 8
	if U9 != 0 {
		goto yi
	}
	wk = 4
yj:
	if wk != 0 {
		goto yk
	}
	Va = 4
yl:
	aUK = *(*int32)(unsafe.Add(a, uint32(U8<<2+Va)))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	Vb = aUK & -8
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = Vb
	wl = U7 - 8
	Fe = *(*int64)(unsafe.Add(a, uint32(wl)))
	if Fe&-4294967296 == -498216206336 {
		goto ym
	}
	if Fe&-17179869184 == -532575944704 {
		goto yn
	}
	m.StepsLeft = c - 1
	aUO = Fn6871(m, d, wl)
	a = m.M
	c = m.StepsLeft
	l9 = aUO
yo:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l9
	if l9 == 0 {
		goto co
	}
	aUP = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = aUP
	aUQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aUQ
	aUR = *(*int32)(unsafe.Add(a, uint32(l9)))
	aUS = *(*int32)(unsafe.Add(a, uint32(aUR)))
	aUT = *(*int32)(unsafe.Add(a, uint32(aUS)))
	Vc = *(*int32)(unsafe.Add(a, uint32(aUT)+20))
	if Vc != 0 {
		goto yp
	}
yq:
	m.StepsLeft = c - 1
	aUU = Fn6978(m, d, f, e, ab, wi)
	a = m.M
	c = m.StepsLeft
	Ve = aUU
yr:
	aUW = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aUX = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aUW))) = aUX
	if Ve == 0 {
		goto co
	}
	Vf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = Vf
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Vf
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	aUY = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aUY - 8
	Vg = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Vg + 5
	aUZ = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aU0 = int32(*(*uint8)(unsafe.Add(a, uint32(Vg)+5)))
	aa = aUZ | aU0
	goto b
nA:
	aUz = *(*int32)(unsafe.Add(a, uint32(b)+408))
	U1 = aUz - 8
	btT = *(*int64)(unsafe.Add(a, uint32(U1)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = btT
	aUA = *(*int32)(unsafe.Add(a, uint32(b)+368))
	wg = *(*int32)(unsafe.Add(a, uint32(aUA)+48))
	if wg == 0 {
		goto c
	}
	aUB = *(*int32)(unsafe.Add(a, uint32(b)+412))
	U2 = *(*int32)(unsafe.Add(a, uint32(aUB)+1))
	aUC = *(*int32)(unsafe.Add(a, uint32(wg)))
	if uint32(aUC) <= uint32(U2) {
		goto c
	}
	U3 = wg + 8
	if U3 != 0 {
		goto ys
	}
	wh = 4
yt:
	if wh != 0 {
		goto yu
	}
	U4 = 4
yv:
	aUD = *(*int32)(unsafe.Add(a, uint32(U2<<2+U4)))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aUD & -8
	m.StepsLeft = c - 1
	aUE = Fn5181(m, d, e, j, U1)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	U5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = U5
	if aUE == U5 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	U6 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = U6 + 5
	aUF = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aUG = int32(*(*uint8)(unsafe.Add(a, uint32(U6)+5)))
	aa = aUF | aUG
	goto b
nz:
	aUu = *(*int32)(unsafe.Add(a, uint32(b)+408))
	UW = aUu - 8
	btS = *(*int64)(unsafe.Add(a, uint32(UW)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = btS
	UX = *(*int32)(unsafe.Add(a, uint32(b)+416))
	aUv = m.G0
	wd = 16
	iL = aUv - wd
	m.G0 = iL
	we = UX + wd
	aUw = int32(*(*uint8)(unsafe.Add(a, uint32(UX))))
	if aUw&wd == 0 {
		goto yw
	}
	as9 = *(*int64)(unsafe.Add(a, uint32(we)))
	ata = as9 & -4294967296
	if ata == -523986010112 {
		goto fn
	}
	if ata == -498216206336 {
		atc = as9
		goto fo
	}
	l7 = 0
	m.StepsLeft = c - 1
	wf = Fn6416(m, d, l7, we, 25355324)
	a = m.M
	c = m.StepsLeft
	if wf == l7 {
		l8 = l7
		goto cp
	}
	*(*int64)(unsafe.Add(a, uint32(iL)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(iL))) = wf
	m.StepsLeft = c - 1
	Fn11038(m, d, 81, iL, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, wf)
	a = m.M
	c = m.StepsLeft
	l8 = l7
cp:
	m.G0 = iL + 16
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	if l8 == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	U0 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = U0 + 1
	aUx = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aUy = int32(*(*uint8)(unsafe.Add(a, uint32(U0)+1)))
	aa = aUx | aUy
	goto b
ny:
	aUr = *(*int32)(unsafe.Add(a, uint32(b)+408))
	as7 = *(*int64)(unsafe.Add(a, uint32(aUr-8)))
	as8 = as7 & -4294967296
	if as8 == -506806140928 {
		goto yx
	}
	UU = 0
yy:
	if UU != 0 {
		goto p
	}
	if as8 != -506806140928 {
		goto yz
	}
	UV = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = UV + 1
	aUs = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aUt = int32(*(*uint8)(unsafe.Add(a, uint32(UV)+1)))
	aa = aUs | aUt
	goto b
nx:
	aUn = *(*int32)(unsafe.Add(a, uint32(b)+408))
	oZ = *(*int64)(unsafe.Add(a, uint32(aUn-8)))
	aUo = base.B2i32(oZ&-4294967296 == -506806140928)
	if oZ&-4294967296 == -506806140928 {
		goto yA
	}
	US = 0
yB:
	if US != 0 {
		goto p
	}
	if oZ&-4294967296 == -506806140928 {
		goto yC
	}
	UT = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = UT + 1
	aUp = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aUq = int32(*(*uint8)(unsafe.Add(a, uint32(UT)+1)))
	aa = aUp | aUq
	goto b
nw:
	wc = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aUi = *(*int32)(unsafe.Add(a, uint32(b)+408))
	btR = int64(*(*uint32)(unsafe.Add(a, uint32(aUi-4))))
	if btR<<32 != -498216206336 {
		goto yD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = wc + 2
	aUl = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aUm = int32(*(*uint8)(unsafe.Add(a, uint32(wc)+2)))
	aa = aUl | aUm
	goto b
nv:
	UK = *(*int32)(unsafe.Add(a, uint32(b)+408))
	UL = 8
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = UK + UL
	*(*int64)(unsafe.Add(a, uint32(UK))) = -532575944704
	aTW = *(*int32)(unsafe.Add(a, uint32(b)+416))
	aTX = *(*int32)(unsafe.Add(a, uint32(b)+408))
	aTY = *(*int32)(unsafe.Add(a, uint32(aTW+12)))
	aV = aTY
bk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	wa = *(*int32)(unsafe.Add(a, uint32(l6)))
	aK = *(*int32)(unsafe.Add(a, uint32(wa)))
	if aK != 25511608 {
		goto fp
	}
	aTZ = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+8)))
	if aTZ&2 != 0 {
		goto fp
	}
	aT0 = *(*int32)(unsafe.Add(a, uint32(aV+32)))
	wb = aT0
fq:
	*(*int64)(unsafe.Add(a, uint32(aTX-UL))) = base.I64_extend_i32_u(wb) | -498216206336
	UR = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = UR + 1
	aUg = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aUh = int32(*(*uint8)(unsafe.Add(a, uint32(UR)+1)))
	aa = aUg | aUh
	goto b
nu:
	UI = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = UI + 8
	aTQ = *(*int32)(unsafe.Add(a, uint32(d)+88))
	aTR = *(*int32)(unsafe.Add(a, uint32(aTQ)+72))
	aTS = *(*int32)(unsafe.Add(a, uint32(aTR+56)))
	aTT = *(*int32)(unsafe.Add(a, uint32(aTS)+836))
	btQ = int64(*(*uint32)(unsafe.Add(a, uint32(aTT+32))))
	*(*int64)(unsafe.Add(a, uint32(UI))) = btQ | -498216206336
	UJ = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = UJ + 1
	aTU = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aTV = int32(*(*uint8)(unsafe.Add(a, uint32(UJ)+1)))
	aa = aTU | aTV
	goto b
nt:
	UF = *(*int32)(unsafe.Add(a, uint32(b)+408))
	UG = 8
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = UF + UG
	*(*int64)(unsafe.Add(a, uint32(UF))) = -532575944704
	aTL = *(*int32)(unsafe.Add(a, uint32(b)+416))
	aTM = *(*int32)(unsafe.Add(a, uint32(b)+408))
	m.StepsLeft = c - 1
	aTN = Fn5150(m, d, aTL, aTM-UG)
	a = m.M
	c = m.StepsLeft
	if aTN == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	UH = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = UH + 1
	aTO = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aTP = int32(*(*uint8)(unsafe.Add(a, uint32(UH)+1)))
	aa = aTO | aTP
	goto b
ns:
	aTI = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(aTI-8))) = -523986010112
	UE = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = UE + 1
	aTJ = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aTK = int32(*(*uint8)(unsafe.Add(a, uint32(UE)+1)))
	aa = aTJ | aTK
	goto b
nr:
	aTC = *(*int32)(unsafe.Add(a, uint32(b)+412))
	UB = int32(*(*int8)(unsafe.Add(a, uint32(aTC)+1)))
	aTD = *(*int32)(unsafe.Add(a, uint32(b)+408))
	UC = 8
	m.StepsLeft = c - 1
	aTE = Fn5161(m, aTD-UC)
	a = m.M
	c = m.StepsLeft
	aTF = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(aTF-UC))) = base.I64_extend_i32_u(base.B2i32(aTE == UB&15)^base.B2i32(UB < 0)) | -515396075520
	UD = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = UD + 2
	aTG = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aTH = int32(*(*uint8)(unsafe.Add(a, uint32(UD)+2)))
	aa = aTG | aTH
	goto b
nq:
	aTw = *(*int32)(unsafe.Add(a, uint32(d)+112))
	aTx = *(*int32)(unsafe.Add(a, uint32(b)+408))
	Uz = aTx - 8
	m.StepsLeft = c - 1
	aTy = Fn5161(m, Uz)
	a = m.M
	c = m.StepsLeft
	aTz = *(*int32)(unsafe.Add(a, uint32(aTw)+uint32(_consts[13])))
	btP = int64(*(*uint32)(unsafe.Add(a, uint32(aTz+aTy<<2)+2112)))
	*(*int64)(unsafe.Add(a, uint32(Uz))) = btP | -489626271744
	UA = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = UA + 1
	aTA = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aTB = int32(*(*uint8)(unsafe.Add(a, uint32(UA)+1)))
	aa = aTA | aTB
	goto b
np:
	aS5 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	vW = aS5 - 8
	j1 = *(*int64)(unsafe.Add(a, uint32(vW)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j1
	oW = j1 & -4294967296
	if oW == -541165879296 {
		goto yE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 2
	aS6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aS6
	if oW != -489626271744 {
		goto yF
	}
	v5 = base.I32_wrap_i64(j1)
	Um = *(*int32)(unsafe.Add(a, uint32(v5)))
	if Um&8 == 0 {
		goto yG
	}
	f0 = Um
	f1 = v5
yH:
	if f0&512 == 0 {
		l5 = f1
		goto cq
	}
	if f0&2048 != 0 {
		goto yI
	}
	aTk = *(*int32)(unsafe.Add(a, uint32(f1)+8))
	if f0&64 != 0 {
		goto yJ
	}
	ei = aTk
yK:
	l3 = *(*int32)(unsafe.Add(a, uint32(f1)+4))
	if f0&1024 != 0 {
		goto yL
	}
	aTn = int32(*(*uint16)(unsafe.Add(a, uint32(ei))))
	Ur = (aTn + 208) & 255
	if uint32(l3) < 2 {
		l4 = Ur
		goto cr
	}
	Us = Ur
	v8 = ei + 2
yM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aTo = int32(*(*uint16)(unsafe.Add(a, uint32(v8))))
	Ut = Us*10 + (aTo+208)&255
	Uu = v8 + 2
	if uint32(Uu) < uint32(ei+l3<<1) {
		Us = Ut
		v8 = Uu
		goto yM
	}
	v9 = Ut
yN:
	if v9 < 0 {
		l5 = f1
		goto cq
	}
	l4 = v9
cr:
	Uv = 1
	l5 = l4<<(uint(Uv)%32) | Uv
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = l5
fr:
	iK = *(*int32)(unsafe.Add(a, uint32(b)+528))
	Uw = iK & 7
	if Uw == 0 {
		goto yO
	}
	Ux = 1
	if iK&Ux != 0 {
		oY = base.I64_extend_i32_u(int32(uint32(iK)>>(uint(Ux)%32))) | -541165879296
		goto cs
	}
	if Uw != 4 {
		oY = -523986010112
		goto cs
	}
	oY = base.I64_extend_i32_u(iK&-8) | -485331304448
cs:
	*(*int64)(unsafe.Add(a, uint32(vW))) = oY
	aTq = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aTr = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aTq))) = aTr
yP:
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = -523986010112
	Uy = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Uy + 1
	aTs = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aTt = int32(*(*uint8)(unsafe.Add(a, uint32(Uy)+1)))
	aa = aTs | aTt
	goto b
no:
	aSW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+273)) = uint8(aSW)
	T6 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	T7 = T6 - 8
	T8 = T6 - 16
	aSX = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aSY = int32(*(*uint8)(unsafe.Add(a, uint32(aSX))))
	if aSY == 85 {
		goto yQ
	}
	m.StepsLeft = c - 1
	aS0 = Fn5179(m, d, T8, T7, b+273)
	a = m.M
	c = m.StepsLeft
	if aS0 == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
yR:
	aS1 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	btN = int64(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	*(*int64)(unsafe.Add(a, uint32(aS1-16))) = btN | -515396075520
	T9 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = T9 + 1
	aS2 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aS2 - 8
	aS3 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aS4 = int32(*(*uint8)(unsafe.Add(a, uint32(T9)+1)))
	aa = aS3 | aS4
	goto b
nn:
	aSL = *(*int32)(unsafe.Add(a, uint32(b)+368))
	vU = *(*int32)(unsafe.Add(a, uint32(aSL)+48))
	if vU == 0 {
		goto c
	}
	TY = *(*int32)(unsafe.Add(a, uint32(b)+412))
	TZ = *(*int32)(unsafe.Add(a, uint32(TY)+1))
	aSM = *(*int32)(unsafe.Add(a, uint32(vU)))
	if uint32(aSM) <= uint32(TZ) {
		goto c
	}
	aSN = *(*int32)(unsafe.Add(a, uint32(b)+408))
	T1 = 8
	T2 = aSN - T1
	aSO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+274)) = uint8(aSO)
	T3 = vU + T1
	if T3 != 0 {
		goto yS
	}
	vV = 4
yT:
	if vV != 0 {
		goto yU
	}
	T4 = 4
yV:
	aSP = *(*int32)(unsafe.Add(a, uint32(TZ<<2+T4)))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aSP & -8
	aSQ = int32(*(*uint8)(unsafe.Add(a, uint32(TY))))
	if aSQ == 83 {
		goto yW
	}
	m.StepsLeft = c - 1
	aSS = Fn5177(m, d, T2, j, b+274)
	a = m.M
	c = m.StepsLeft
	if aSS == 0 {
		goto fs
	}
yX:
	aST = *(*int32)(unsafe.Add(a, uint32(b)+408))
	btM = int64(*(*uint8)(unsafe.Add(a, uint32(b)+274)))
	*(*int64)(unsafe.Add(a, uint32(aST-8))) = btM | -515396075520
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	T5 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = T5 + 5
	aSU = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aSV = int32(*(*uint8)(unsafe.Add(a, uint32(T5)+5)))
	aa = aSU | aSV
	goto b
nm:
	aSC = *(*int32)(unsafe.Add(a, uint32(b)+368))
	vS = *(*int32)(unsafe.Add(a, uint32(aSC)+48))
	if vS == 0 {
		goto c
	}
	aSD = *(*int32)(unsafe.Add(a, uint32(b)+412))
	TR = *(*int32)(unsafe.Add(a, uint32(aSD)+1))
	aSE = *(*int32)(unsafe.Add(a, uint32(vS)))
	if uint32(aSE) <= uint32(TR) {
		goto c
	}
	TS = vS + 8
	if TS != 0 {
		goto yY
	}
	vT = 4
yZ:
	if vT != 0 {
		goto y0
	}
	TT = 4
y1:
	aSF = *(*int32)(unsafe.Add(a, uint32(TR<<2+TT)))
	TU = *(*int32)(unsafe.Add(a, uint32(b)+408))
	TV = 8
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = TU + TV
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aSF & -8
	aSG = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(TU))) = -515396075519
	aSH = *(*int32)(unsafe.Add(a, uint32(b)+408))
	m.StepsLeft = c - 1
	aSI = Fn5175(m, d, j, aSG+12, aSH-TV)
	a = m.M
	c = m.StepsLeft
	TW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = TW
	if aSI == TW {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	TX = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = TX + 5
	aSJ = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aSK = int32(*(*uint8)(unsafe.Add(a, uint32(TX)+5)))
	aa = aSJ | aSK
	goto b
nl:
	aSy = *(*int32)(unsafe.Add(a, uint32(b)+408))
	lY = aSy - 8
	btL = *(*int64)(unsafe.Add(a, uint32(lY)))
	if uint64(btL) < 18446743536838639616 {
		goto ft
	}
	m.StepsLeft = c - 1
	aSz = Fn1672(m, d, lY, b+520)
	a = m.M
	c = m.StepsLeft
	if aSz == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+520))
	as4 = base.I64_reinterpret_f64(c4)
	as5 = as4 & 9223372036854775807
	as6 = 9218868437227405312
	vR = 0
	if base.B2i32(as4 == int64(-9223372036854775807-1))|base.B2i32(as5 == as6)|base.B2i32(uint64(as6) < uint64(as5))|base.B2i32(base.F64_ge(c4, float64(-2.147483648e+09)) == vR)|(base.B2i32(base.F64_le(c4, float64(2.147483647e+09)) == vR)|base.F64_ne(c4, base.F64_trunc(c4))) == vR {
		goto y2
	}
	if base.F64_ne(c4, c4) != 0 {
		goto y3
	}
	avo = c4
y4:
	*(*float64)(unsafe.Add(a, uint32(lY))) = avo
ft:
	TQ = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = TQ + 1
	aSA = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aSB = int32(*(*uint8)(unsafe.Add(a, uint32(TQ)+1)))
	aa = aSA | aSB
	goto b
nk:
	aSc = *(*int32)(unsafe.Add(a, uint32(b)+408))
	ef = aSc - 8
	g6 = *(*int64)(unsafe.Add(a, uint32(ef)))
	E8 = g6 & -4294967296
	if E8 == -541165879296 {
		goto y5
	}
	if base.B2i32(E8 == -493921239040)|base.B2i32(uint64(g6) < 18446743536838639616) != 0 {
		dM = g6
		goto ct
	}
	if E8 == -498216206336 {
		goto y6
	}
y7:
	m.StepsLeft = c - 1
	aSe = Fn1672(m, d, ef, b+520)
	a = m.M
	c = m.StepsLeft
	if aSe == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+520))
	asY = base.I64_reinterpret_f64(c3)
	asZ = asY & 9223372036854775807
	as0 = 9218868437227405312
	vJ = 0
	if base.B2i32(asY == int64(-9223372036854775807-1))|base.B2i32(asZ == as0)|base.B2i32(uint64(as0) < uint64(asZ))|base.B2i32(base.F64_ge(c3, float64(-2.147483648e+09)) == vJ)|(base.B2i32(base.F64_le(c3, float64(2.147483647e+09)) == vJ)|base.F64_ne(c3, base.F64_trunc(c3))) == vJ {
		goto y8
	}
	if base.F64_ne(c3, c3) != 0 {
		goto y9
	}
	avn = c3
za:
	Fa = base.I64_reinterpret_f64(avn)
zb:
	*(*int64)(unsafe.Add(a, uint32(ef))) = Fa
	dM = Fa
ct:
	if dM&-4294967296 == -493921239040 {
		goto zc
	}
	if uint64(dM) < 18446743528248705024 {
		goto zd
	}
	kd = base.F64_convert_i32_s(base.I32_wrap_i64(dM))
ze:
	pt = base.F64_neg(kd)
	vQ = 0
	as1 = base.I64_reinterpret_f64(kd)
	as2 = as1 & 9223372036854775807
	as3 = 9218868437227405312
	if base.B2i32(base.F64_le(kd, float64(2.147483648e+09)) == vQ)|(base.B2i32(as1 == 0)|base.B2i32(as2 == as3)|base.B2i32(uint64(as3) < uint64(as2)))|(base.B2i32(base.F64_ge(kd, float64(-2.147483647e+09)) == vQ)|base.F64_ne(pt, base.F64_trunc(pt))) == vQ {
		Fb = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(pt)) | -541165879296
		goto fu
	}
	Fb = base.I64_reinterpret_f64(pt)
fu:
	*(*int64)(unsafe.Add(a, uint32(ef))) = Fb
zf:
	TP = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = TP + 1
	aSw = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aSx = int32(*(*uint8)(unsafe.Add(a, uint32(TP)+1)))
	aa = aSw | aSx
	goto b
nj:
	aR0 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	iG = aR0 - 8
	asX = *(*int64)(unsafe.Add(a, uint32(iG)))
	if asX&-4294967296 != -541165879296 {
		goto zg
	}
	oV = asX
zh:
	if oV&-4294967296 == -493921239040 {
		goto zi
	}
	*(*int64)(unsafe.Add(a, uint32(iG))) = oV&4294967295 ^ -536870912001
zj:
	TB = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = TB + 1
	aSa = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aSb = int32(*(*uint8)(unsafe.Add(a, uint32(TB)+1)))
	aa = aSa | aSb
	goto b
ni:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+408))
	b1 = *(*int64)(unsafe.Add(a, uint32(bE-8)))
	asV = b1 & -4294967296
	if asV != -541165879296 {
		goto zk
	}
	df = base.B2i32(base.I32_wrap_i64(b1) != 0)
	dg = bE
u:
	Ty = 1
	*(*int64)(unsafe.Add(a, uint32(dg-8))) = base.I64_extend_i32_u(df^Ty) | -515396075520
	Tz = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Tz + Ty
	aRY = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aRZ = int32(*(*uint8)(unsafe.Add(a, uint32(Tz)+1)))
	aa = aRY | aRZ
	goto b
nh:
	Ti = *(*int32)(unsafe.Add(a, uint32(b)+408))
	lV = Ti - 16
	E3 = *(*int64)(unsafe.Add(a, uint32(lV)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E3
	E4 = *(*int64)(unsafe.Add(a, uint32(Ti-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = E4
	if uint64(E3) < 18446743536838639616 {
		fq = E4
		goto fv
	}
	asF = E3 & -4294967296
	if asF == -493921239040 {
		fq = E4
		goto fv
	}
	if asF == -498216206336 {
		goto zl
	}
zm:
	m.StepsLeft = c - 1
	aRi = Fn1672(m, d, e, b+520)
	a = m.M
	c = m.StepsLeft
	if aRi == 0 {
		goto as
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+520))
	asH = base.I64_reinterpret_f64(c1)
	asI = asH & 9223372036854775807
	asJ = 9218868437227405312
	vB = 0
	if base.B2i32(asH == int64(-9223372036854775807-1))|base.B2i32(asI == asJ)|base.B2i32(uint64(asJ) < uint64(asI))|base.B2i32(base.F64_ge(c1, float64(-2.147483648e+09)) == vB)|(base.B2i32(base.F64_le(c1, float64(2.147483647e+09)) == vB)|base.F64_ne(c1, base.F64_trunc(c1))) == vB {
		goto zn
	}
	if base.F64_ne(c1, c1) != 0 {
		goto zo
	}
	avh = c1
zp:
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = avh
fw:
	btJ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	fq = btJ
fv:
	if uint64(fq) < 18446743536838639616 {
		dL = fq
		goto cu
	}
	asK = fq & -4294967296
	if asK == -493921239040 {
		dL = fq
		goto cu
	}
	if asK == -498216206336 {
		goto zq
	}
	Tj = 0
	E5 = fq
zr:
	if Tj|base.B2i32(uint64(E5) < 18446743536838639616) != 0 {
		dL = E5
		goto cu
	}
	m.StepsLeft = c - 1
	aRk = Fn1672(m, d, i, b+520)
	a = m.M
	c = m.StepsLeft
	if aRk == 0 {
		goto as
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+520))
	asM = base.I64_reinterpret_f64(c2)
	asN = asM & 9223372036854775807
	asO = 9218868437227405312
	vC = 0
	if base.B2i32(asM == int64(-9223372036854775807-1))|base.B2i32(asN == asO)|base.B2i32(uint64(asO) < uint64(asN))|base.B2i32(base.F64_ge(c2, float64(-2.147483648e+09)) == vC)|(base.B2i32(base.F64_le(c2, float64(2.147483647e+09)) == vC)|base.F64_ne(c2, base.F64_trunc(c2))) == vC {
		goto zs
	}
	if base.F64_ne(c2, c2) != 0 {
		goto zt
	}
	avi = c2
zu:
	E6 = base.I64_reinterpret_f64(avi)
zv:
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = E6
	dL = E6
cu:
	asP = -4294967296
	asQ = dL & asP
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if j0&asP != -493921239040 {
		goto zw
	}
	if asQ == -493921239040 {
		goto zx
	}
zy:
	m.StepsLeft = c - 1
	Fn11038(m, d, 693, 0, 1)
	a = m.M
	c = m.StepsLeft
as:
	asT = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = asT
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = asT
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
ng:
	Tb = *(*int32)(unsafe.Add(a, uint32(b)+408))
	lU = Tb - 16
	oU = *(*int64)(unsafe.Add(a, uint32(lU)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = oU
	fo = *(*int64)(unsafe.Add(a, uint32(Tb-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fo
	EZ = oU & -4294967296
	if EZ == -541165879296 {
		goto zz
	}
	if base.B2i32(EZ == -493921239040)|base.B2i32(uint64(oU) < 18446743536838639616) != 0 {
		fp = fo
		goto fx
	}
	if EZ == -498216206336 {
		goto zA
	}
zB:
	m.StepsLeft = c - 1
	aQ2 = Fn1672(m, d, e, b+520)
	a = m.M
	c = m.StepsLeft
	if aQ2 == 0 {
		goto at
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+520))
	asm = base.I64_reinterpret_f64(cW)
	asn = asm & 9223372036854775807
	aso = 9218868437227405312
	vz = 0
	if base.B2i32(asm == int64(-9223372036854775807-1))|base.B2i32(asn == aso)|base.B2i32(uint64(aso) < uint64(asn))|base.B2i32(base.F64_ge(cW, float64(-2.147483648e+09)) == vz)|(base.B2i32(base.F64_le(cW, float64(2.147483647e+09)) == vz)|base.F64_ne(cW, base.F64_trunc(cW))) == vz {
		goto zC
	}
	if base.F64_ne(cW, cW) != 0 {
		goto zD
	}
	avd = cW
zE:
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = avd
fy:
	btI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	fp = btI
fx:
	if uint64(fp) < 18446743536838639616 {
		b0 = fp
		goto au
	}
	asp = fp & -4294967296
	if asp == -493921239040 {
		b0 = fp
		goto au
	}
	if asp == -498216206336 {
		goto zF
	}
	Te = 0
	E0 = fp
zG:
	if Te|base.B2i32(uint64(E0) < 18446743536838639616) != 0 {
		b0 = E0
		goto au
	}
	m.StepsLeft = c - 1
	aQ4 = Fn1672(m, d, i, b+520)
	a = m.M
	c = m.StepsLeft
	if aQ4 == 0 {
		goto at
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+520))
	asr = base.I64_reinterpret_f64(cX)
	ass = asr & 9223372036854775807
	ast = 9218868437227405312
	vA = 0
	if base.B2i32(asr == int64(-9223372036854775807-1))|base.B2i32(ass == ast)|base.B2i32(uint64(ast) < uint64(ass))|base.B2i32(base.F64_ge(cX, float64(-2.147483648e+09)) == vA)|(base.B2i32(base.F64_le(cX, float64(2.147483647e+09)) == vA)|base.F64_ne(cX, base.F64_trunc(cX))) == vA {
		goto zH
	}
	if base.F64_ne(cX, cX) != 0 {
		goto zI
	}
	ave = cX
zJ:
	E1 = base.I64_reinterpret_f64(ave)
zK:
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = E1
	b0 = E1
au:
	asu = -4294967296
	asv = b0 & asu
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if jZ&asu != -493921239040 {
		goto zL
	}
	if asv == -493921239040 {
		goto zM
	}
zN:
	m.StepsLeft = c - 1
	Fn11038(m, d, 693, 0, 1)
	a = m.M
	c = m.StepsLeft
at:
	asE = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = asE
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = asE
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
nf:
	S6 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	lT = S6 - 16
	EU = *(*int64)(unsafe.Add(a, uint32(lT)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = EU
	EV = *(*int64)(unsafe.Add(a, uint32(S6-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = EV
	if uint64(EU) < 18446743536838639616 {
		fn = EV
		goto fz
	}
	ar5 = EU & -4294967296
	if ar5 == -493921239040 {
		fn = EV
		goto fz
	}
	if ar5 == -498216206336 {
		goto zO
	}
zP:
	m.StepsLeft = c - 1
	aQL = Fn1672(m, d, e, b+520)
	a = m.M
	c = m.StepsLeft
	if aQL == 0 {
		goto av
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+520))
	ar7 = base.I64_reinterpret_f64(cU)
	ar8 = ar7 & 9223372036854775807
	ar9 = 9218868437227405312
	vx = 0
	if base.B2i32(ar7 == int64(-9223372036854775807-1))|base.B2i32(ar8 == ar9)|base.B2i32(uint64(ar9) < uint64(ar8))|base.B2i32(base.F64_ge(cU, float64(-2.147483648e+09)) == vx)|(base.B2i32(base.F64_le(cU, float64(2.147483647e+09)) == vx)|base.F64_ne(cU, base.F64_trunc(cU))) == vx {
		goto zQ
	}
	if base.F64_ne(cU, cU) != 0 {
		goto zR
	}
	au9 = cU
zS:
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = au9
fA:
	btH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	fn = btH
fz:
	if uint64(fn) < 18446743536838639616 {
		dK = fn
		goto cv
	}
	asa = fn & -4294967296
	if asa == -493921239040 {
		dK = fn
		goto cv
	}
	if asa == -498216206336 {
		goto zT
	}
	S7 = 0
	EW = fn
zU:
	if S7|base.B2i32(uint64(EW) < 18446743536838639616) != 0 {
		dK = EW
		goto cv
	}
	m.StepsLeft = c - 1
	aQN = Fn1672(m, d, i, b+520)
	a = m.M
	c = m.StepsLeft
	if aQN == 0 {
		goto av
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+520))
	asc = base.I64_reinterpret_f64(cV)
	asd = asc & 9223372036854775807
	ase = 9218868437227405312
	vy = 0
	if base.B2i32(asc == int64(-9223372036854775807-1))|base.B2i32(asd == ase)|base.B2i32(uint64(ase) < uint64(asd))|base.B2i32(base.F64_ge(cV, float64(-2.147483648e+09)) == vy)|(base.B2i32(base.F64_le(cV, float64(2.147483647e+09)) == vy)|base.F64_ne(cV, base.F64_trunc(cV))) == vy {
		goto zV
	}
	if base.F64_ne(cV, cV) != 0 {
		goto zW
	}
	ava = cV
zX:
	EX = base.I64_reinterpret_f64(ava)
zY:
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = EX
	dK = EX
cv:
	asf = -4294967296
	asg = dK & asf
	jY = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if jY&asf != -493921239040 {
		goto zZ
	}
	if asg == -493921239040 {
		goto z0
	}
z1:
	m.StepsLeft = c - 1
	Fn11038(m, d, 693, 0, 1)
	a = m.M
	c = m.StepsLeft
av:
	asj = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = asj
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = asj
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
ne:
	S1 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	lS = S1 - 16
	EP = *(*int64)(unsafe.Add(a, uint32(lS)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = EP
	EQ = *(*int64)(unsafe.Add(a, uint32(S1-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = EQ
	if uint64(EP) < 18446743536838639616 {
		fm = EQ
		goto fB
	}
	arP = EP & -4294967296
	if arP == -493921239040 {
		fm = EQ
		goto fB
	}
	if arP == -498216206336 {
		goto z2
	}
z3:
	m.StepsLeft = c - 1
	aQv = Fn1672(m, d, e, b+520)
	a = m.M
	c = m.StepsLeft
	if aQv == 0 {
		goto aw
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+520))
	arR = base.I64_reinterpret_f64(cS)
	arS = arR & 9223372036854775807
	arT = 9218868437227405312
	vv = 0
	if base.B2i32(arR == int64(-9223372036854775807-1))|base.B2i32(arS == arT)|base.B2i32(uint64(arT) < uint64(arS))|base.B2i32(base.F64_ge(cS, float64(-2.147483648e+09)) == vv)|(base.B2i32(base.F64_le(cS, float64(2.147483647e+09)) == vv)|base.F64_ne(cS, base.F64_trunc(cS))) == vv {
		goto z4
	}
	if base.F64_ne(cS, cS) != 0 {
		goto z5
	}
	au5 = cS
z6:
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = au5
fC:
	btG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	fm = btG
fB:
	if uint64(fm) < 18446743536838639616 {
		dJ = fm
		goto cw
	}
	arU = fm & -4294967296
	if arU == -493921239040 {
		dJ = fm
		goto cw
	}
	if arU == -498216206336 {
		goto z7
	}
	S2 = 0
	ER = fm
z8:
	if S2|base.B2i32(uint64(ER) < 18446743536838639616) != 0 {
		dJ = ER
		goto cw
	}
	m.StepsLeft = c - 1
	aQx = Fn1672(m, d, i, b+520)
	a = m.M
	c = m.StepsLeft
	if aQx == 0 {
		goto aw
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+520))
	arW = base.I64_reinterpret_f64(cT)
	arX = arW & 9223372036854775807
	arY = 9218868437227405312
	vw = 0
	if base.B2i32(arW == int64(-9223372036854775807-1))|base.B2i32(arX == arY)|base.B2i32(uint64(arY) < uint64(arX))|base.B2i32(base.F64_ge(cT, float64(-2.147483648e+09)) == vw)|(base.B2i32(base.F64_le(cT, float64(2.147483647e+09)) == vw)|base.F64_ne(cT, base.F64_trunc(cT))) == vw {
		goto z9
	}
	if base.F64_ne(cT, cT) != 0 {
		goto Aa
	}
	au6 = cT
Ab:
	ES = base.I64_reinterpret_f64(au6)
Ac:
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ES
	dJ = ES
cw:
	arZ = -4294967296
	ar0 = dJ & arZ
	jX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if jX&arZ != -493921239040 {
		goto Ad
	}
	if ar0 == -493921239040 {
		goto Ae
	}
Af:
	m.StepsLeft = c - 1
	Fn11038(m, d, 693, 0, 1)
	a = m.M
	c = m.StepsLeft
aw:
	ar3 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar3
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar3
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
nd:
	SH = *(*int32)(unsafe.Add(a, uint32(b)+408))
	lO = SH - 16
	EK = *(*int64)(unsafe.Add(a, uint32(lO)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = EK
	EL = *(*int64)(unsafe.Add(a, uint32(SH-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = EL
	if uint64(EK) < 18446743536838639616 {
		fl = EL
		goto fD
	}
	arz = EK & -4294967296
	if arz == -493921239040 {
		fl = EL
		goto fD
	}
	if arz == -498216206336 {
		goto Ag
	}
Ah:
	m.StepsLeft = c - 1
	aP1 = Fn1672(m, d, e, b+520)
	a = m.M
	c = m.StepsLeft
	if aP1 == 0 {
		goto ax
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+520))
	arB = base.I64_reinterpret_f64(cQ)
	arC = arB & 9223372036854775807
	arD = 9218868437227405312
	vn = 0
	if base.B2i32(arB == int64(-9223372036854775807-1))|base.B2i32(arC == arD)|base.B2i32(uint64(arD) < uint64(arC))|base.B2i32(base.F64_ge(cQ, float64(-2.147483648e+09)) == vn)|(base.B2i32(base.F64_le(cQ, float64(2.147483647e+09)) == vn)|base.F64_ne(cQ, base.F64_trunc(cQ))) == vn {
		goto Ai
	}
	if base.F64_ne(cQ, cQ) != 0 {
		goto Aj
	}
	au1 = cQ
Ak:
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = au1
fE:
	btF = *(*int64)(unsafe.Add(a, uint32(b)+320))
	fl = btF
fD:
	if uint64(fl) < 18446743536838639616 {
		dI = fl
		goto cx
	}
	arE = fl & -4294967296
	if arE == -493921239040 {
		dI = fl
		goto cx
	}
	if arE == -498216206336 {
		goto Al
	}
	SI = 0
	EM = fl
Am:
	if SI|base.B2i32(uint64(EM) < 18446743536838639616) != 0 {
		dI = EM
		goto cx
	}
	m.StepsLeft = c - 1
	aP3 = Fn1672(m, d, i, b+520)
	a = m.M
	c = m.StepsLeft
	if aP3 == 0 {
		goto ax
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+520))
	arG = base.I64_reinterpret_f64(cR)
	arH = arG & 9223372036854775807
	arI = 9218868437227405312
	vo = 0
	if base.B2i32(arG == int64(-9223372036854775807-1))|base.B2i32(arH == arI)|base.B2i32(uint64(arI) < uint64(arH))|base.B2i32(base.F64_ge(cR, float64(-2.147483648e+09)) == vo)|(base.B2i32(base.F64_le(cR, float64(2.147483647e+09)) == vo)|base.F64_ne(cR, base.F64_trunc(cR))) == vo {
		goto An
	}
	if base.F64_ne(cR, cR) != 0 {
		goto Ao
	}
	au2 = cR
Ap:
	EN = base.I64_reinterpret_f64(au2)
Aq:
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = EN
	dI = EN
cx:
	arJ = -4294967296
	arK = dI & arJ
	jW = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if jW&arJ != -493921239040 {
		goto Ar
	}
	if arK == -493921239040 {
		goto As
	}
At:
	m.StepsLeft = c - 1
	Fn11038(m, d, 693, 0, 1)
	a = m.M
	c = m.StepsLeft
ax:
	arN = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = arN
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = arN
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
nc:
	R8 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	a7 = R8 - 8
	aJ = R8 - 16
	aq8 = *(*int64)(unsafe.Add(a, uint32(aJ)))
	aq9 = aq8 & -4294967296
	if aq9 != -498216206336 {
		goto Au
	}
	Sc = 0
	m.StepsLeft = c - 1
	aOF = Fn6869(m, d, Sc, aJ)
	a = m.M
	c = m.StepsLeft
	if aOF == Sc {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
cy:
	arb = *(*int64)(unsafe.Add(a, uint32(a7)))
	arc = arb & -4294967296
	if arc == -498216206336 {
		goto Av
	}
	are = arb
	oS = arc
Aw:
	arf = -489626271744
	EE = *(*int64)(unsafe.Add(a, uint32(aJ)))
	oT = EE & -4294967296
	if base.B2i32(oS != arf)&base.B2i32(oT != arf) == 0 {
		goto Ax
	}
	if base.B2i32(oT == -493921239040)|base.B2i32(uint64(EE) < 18446743536838639616) != 0 {
		goto Ay
	}
	if oT == -498216206336 {
		goto Az
	}
AA:
	m.StepsLeft = c - 1
	aPx = Fn1672(m, d, aJ, b+520)
	a = m.M
	c = m.StepsLeft
	if aPx == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+520))
	arj = base.I64_reinterpret_f64(cO)
	ark = arj & 9223372036854775807
	arl = 9218868437227405312
	vf = 0
	if base.B2i32(arj == int64(-9223372036854775807-1))|base.B2i32(ark == arl)|base.B2i32(uint64(arl) < uint64(ark))|base.B2i32(base.F64_ge(cO, float64(-2.147483648e+09)) == vf)|(base.B2i32(base.F64_le(cO, float64(2.147483647e+09)) == vf)|base.F64_ne(cO, base.F64_trunc(cO))) == vf {
		goto AB
	}
	if base.F64_ne(cO, cO) != 0 {
		goto AC
	}
	auX = cO
AD:
	*(*float64)(unsafe.Add(a, uint32(aJ))) = auX
fF:
	arm = *(*int64)(unsafe.Add(a, uint32(a7)))
	jU = arm
	arn = arm & -4294967296
AE:
	if base.B2i32(arn == -493921239040)|base.B2i32(uint64(jU) < 18446743536838639616) != 0 {
		g5 = jU
		goto fG
	}
	aro = jU & -4294967296
	if aro == -498216206336 {
		goto AF
	}
	EH = jU
	arq = aro
AG:
	if base.B2i32(arq == -493921239040)|base.B2i32(uint64(EH) < 18446743536838639616) != 0 {
		g5 = EH
		goto fG
	}
	m.StepsLeft = c - 1
	aPz = Fn1672(m, d, a7, b+520)
	a = m.M
	c = m.StepsLeft
	if aPz == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+520))
	arr = base.I64_reinterpret_f64(cP)
	ars = arr & 9223372036854775807
	art = 9218868437227405312
	vg = 0
	if base.B2i32(arr == int64(-9223372036854775807-1))|base.B2i32(ars == art)|base.B2i32(uint64(art) < uint64(ars))|base.B2i32(base.F64_ge(cP, float64(-2.147483648e+09)) == vg)|(base.B2i32(base.F64_le(cP, float64(2.147483647e+09)) == vg)|base.F64_ne(cP, base.F64_trunc(cP))) == vg {
		goto AH
	}
	if base.F64_ne(cP, cP) != 0 {
		goto AI
	}
	auY = cP
AJ:
	EI = base.I64_reinterpret_f64(auY)
AK:
	*(*int64)(unsafe.Add(a, uint32(a7))) = EI
	g5 = EI
fG:
	aru = -4294967296
	arv = g5 & aru
	jV = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if jV&aru != -493921239040 {
		goto AL
	}
	if arv == -493921239040 {
		goto AM
	}
AN:
	m.StepsLeft = c - 1
	Fn11038(m, d, 693, 0, 1)
	a = m.M
	c = m.StepsLeft
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
nb:
	RU = *(*int32)(unsafe.Add(a, uint32(b)+408))
	cj = RU - 16
	aqS = *(*int64)(unsafe.Add(a, uint32(cj)))
	if uint64(aqS) < 18446743536838639616 {
		goto bl
	}
	aqT = aqS & -4294967296
	if aqT == -493921239040 {
		goto bl
	}
	if aqT == -498216206336 {
		goto AO
	}
AP:
	m.StepsLeft = c - 1
	aOx = Fn1672(m, d, cj, b+520)
	a = m.M
	c = m.StepsLeft
	if aOx == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+520))
	aqV = base.I64_reinterpret_f64(cM)
	aqW = aqV & 9223372036854775807
	aqX = 9218868437227405312
	u6 = 0
	if base.B2i32(aqV == int64(-9223372036854775807-1))|base.B2i32(aqW == aqX)|base.B2i32(uint64(aqX) < uint64(aqW))|base.B2i32(base.F64_ge(cM, float64(-2.147483648e+09)) == u6)|(base.B2i32(base.F64_le(cM, float64(2.147483647e+09)) == u6)|base.F64_ne(cM, base.F64_trunc(cM))) == u6 {
		goto AQ
	}
	if base.F64_ne(cM, cM) != 0 {
		goto AR
	}
	auV = cM
AS:
	*(*float64)(unsafe.Add(a, uint32(cj))) = auV
bl:
	ec = RU - 8
	oQ = *(*int64)(unsafe.Add(a, uint32(ec)))
	if uint64(oQ) < 18446743536838639616 {
		jQ = oQ
		goto cz
	}
	aqY = oQ & -4294967296
	if aqY == -493921239040 {
		jQ = oQ
		goto cz
	}
	if aqY == -498216206336 {
		goto AT
	}
AU:
	m.StepsLeft = c - 1
	aOz = Fn1672(m, d, ec, b+520)
	a = m.M
	c = m.StepsLeft
	if aOz == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+520))
	aqZ = base.I64_reinterpret_f64(cN)
	aq0 = aqZ & 9223372036854775807
	aq1 = 9218868437227405312
	u7 = 0
	if base.B2i32(aqZ == int64(-9223372036854775807-1))|base.B2i32(aq0 == aq1)|base.B2i32(uint64(aq1) < uint64(aq0))|base.B2i32(base.F64_ge(cN, float64(-2.147483648e+09)) == u7)|(base.B2i32(base.F64_le(cN, float64(2.147483647e+09)) == u7)|base.F64_ne(cN, base.F64_trunc(cN))) == u7 {
		goto AV
	}
	if base.F64_ne(cN, cN) != 0 {
		goto AW
	}
	auW = cN
AX:
	ED = base.I64_reinterpret_f64(auW)
AY:
	*(*int64)(unsafe.Add(a, uint32(ec))) = ED
	jQ = ED
cz:
	oR = *(*int64)(unsafe.Add(a, uint32(cj)))
	aq2 = -4294967296
	aq3 = oR & aq2
	aq4 = -493921239040
	if base.B2i32(aq3 != aq4)&base.B2i32(jQ&aq2 != aq4) == 0 {
		goto AZ
	}
	if aq3 == -541165879296 {
		goto A0
	}
	if 18446743528248705024 <= uint64(oR) {
		goto A1
	}
	jR = oR
A2:
	btz = *(*int64)(unsafe.Add(a, uint32(ec)))
	iy = base.I32_wrap_i64(int64(uint64(jR)>>52)) & 2047
	if base.B2i32(uint32(iy) < 1023)|base.B2i32(1106 < uint32(iy)) != 0 {
		goto A3
	}
	u8 = (iy - 1023) & 65535
	RV = 52
	if 1076 <= uint32(iy) {
		goto A4
	}
	aq5 = int64(uint64(jR) >> (uint(base.I64_extend_i32_u(RV-u8)) % 64))
A5:
	RW = base.I32_wrap_i64(aq5)
	RX = 1
	RY = RX << (uint(u8) % 32)
	if uint32(iy) < 1055 {
		goto A6
	}
	u9 = RW
A7:
	if jR < 0 {
		goto A8
	}
	RZ = u9
A9:
	R0 = RZ
Ba:
	jS = btz
	R1 = R0
Bb:
	if jS&-4294967296 == -541165879296 {
		vc = base.I32_wrap_i64(jS)
		goto fH
	}
	if 18446743528248705024 <= uint64(jS) {
		goto Bc
	}
	jT = jS
Bd:
	iz = base.I32_wrap_i64(int64(uint64(jT)>>52)) & 2047
	if base.B2i32(uint32(iz) < 1023)|base.B2i32(1106 < uint32(iz)) != 0 {
		vc = 0
		goto fH
	}
	va = (iz - 1023) & 65535
	R2 = 52
	if 1076 <= uint32(iz) {
		goto Be
	}
	aq6 = int64(uint64(jT) >> (uint(base.I64_extend_i32_u(R2-va)) % 64))
Bf:
	R3 = base.I32_wrap_i64(aq6)
	R4 = 1
	R5 = R4 << (uint(va) % 32)
	if uint32(iz) < 1055 {
		goto Bg
	}
	vb = R3
Bh:
	if jT < 0 {
		goto Bi
	}
	R6 = vb
Bj:
	vc = R6
fH:
	vd = int32(uint32(R1) >> (uint(vc) % 32))
	if vd < 0 {
		goto Bk
	}
	aq7 = base.I64_extend_i32_u(vd) | -541165879296
Bl:
	*(*int64)(unsafe.Add(a, uint32(cj))) = aq7
	aOC = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aOC - 8
	R7 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = R7 + 1
	aOD = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aOE = int32(*(*uint8)(unsafe.Add(a, uint32(R7)+1)))
	aa = aOD | aOE
	goto b
na:
	RK = *(*int32)(unsafe.Add(a, uint32(b)+408))
	fT = RK - 16
	btv = int64(*(*uint32)(unsafe.Add(a, uint32(fT)+4)))
	if btv<<32 != -541165879296 {
		goto Bm
	}
Bn:
	ix = RK - 8
	btw = int64(*(*uint32)(unsafe.Add(a, uint32(ix)+4)))
	if btw<<32 != -541165879296 {
		goto Bo
	}
Bp:
	aqP = *(*int64)(unsafe.Add(a, uint32(fT)))
	if aqP&-4294967296 != -493921239040 {
		goto Bq
	}
Br:
	aOk = m.G0
	aI = aOk - 32
	m.G0 = aI
	aqR = *(*int64)(unsafe.Add(a, uint32(fT)))
	if aqR&-4294967296 == -493921239040 {
		goto Bs
	}
Bt:
	RL = 0
	m.StepsLeft = c - 1
	Fn1069(m, d, 693, RL)
	a = m.M
	c = m.StepsLeft
	RS = RL
Bu:
	m.G0 = aI + 32
	if RS != 0 {
		goto fI
	}
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
m9:
	RA = *(*int32)(unsafe.Add(a, uint32(b)+408))
	fS = RA - 16
	bts = int64(*(*uint32)(unsafe.Add(a, uint32(fS)+4)))
	if bts<<32 != -541165879296 {
		goto Bv
	}
Bw:
	iw = RA - 8
	btt = int64(*(*uint32)(unsafe.Add(a, uint32(iw)+4)))
	if btt<<32 != -541165879296 {
		goto Bx
	}
By:
	aqM = *(*int64)(unsafe.Add(a, uint32(fS)))
	if aqM&-4294967296 != -493921239040 {
		goto Bz
	}
BA:
	aN6 = m.G0
	aH = aN6 - 32
	m.G0 = aH
	aqO = *(*int64)(unsafe.Add(a, uint32(fS)))
	if aqO&-4294967296 == -493921239040 {
		goto BB
	}
BC:
	RB = 0
	m.StepsLeft = c - 1
	Fn1069(m, d, 693, RB)
	a = m.M
	c = m.StepsLeft
	RI = RB
BD:
	m.G0 = aH + 32
	if RI != 0 {
		goto fJ
	}
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
m8:
	uR = *(*int32)(unsafe.Add(a, uint32(b)+408))
	a6 = uR - 8
	bd = uR - 16
	aqw = *(*int64)(unsafe.Add(a, uint32(bd)))
	aqx = aqw & -4294967296
	if aqx != -498216206336 {
		goto BE
	}
	m.StepsLeft = c - 1
	aNJ = Fn6869(m, d, 4, bd)
	a = m.M
	c = m.StepsLeft
	if aNJ == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
fK:
	btq = int64(*(*uint32)(unsafe.Add(a, uint32(a6)+4)))
	if btq<<32 == -498216206336 {
		goto BF
	}
BG:
	aNL = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+428)) = uint16(aNL)
	oM = *(*int64)(unsafe.Add(a, uint32(bd)))
	oN = oM & -4294967296
	if oN != -493921239040 {
		goto BH
	}
	btr = int64(*(*uint32)(unsafe.Add(a, uint32(a6)+4)))
	if btr<<32 != -489626271744 {
		goto R
	}
	m.StepsLeft = c - 1
	aNY = Fn5389(m, d, bd, a6, b+428)
	a = m.M
	c = m.StepsLeft
	if aNY != 0 {
		goto a1
	}
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
m7:
	uC = *(*int32)(unsafe.Add(a, uint32(b)+408))
	a5 = uC - 8
	bc = uC - 16
	aqf = *(*int64)(unsafe.Add(a, uint32(bc)))
	aqg = aqf & -4294967296
	if aqg != -498216206336 {
		goto BI
	}
	m.StepsLeft = c - 1
	aNo = Fn6869(m, d, 4, bc)
	a = m.M
	c = m.StepsLeft
	if aNo == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
fL:
	aqi = *(*int64)(unsafe.Add(a, uint32(a5)))
	if aqi&-4294967296 == -498216206336 {
		goto BJ
	}
	jP = aqi
BK:
	aNq = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+428)) = uint16(aNq)
	oJ = jP & -4294967296
	if oJ != -493921239040 {
		goto BL
	}
	btp = int64(*(*uint32)(unsafe.Add(a, uint32(bc)+4)))
	if btp<<32 != -489626271744 {
		goto S
	}
	m.StepsLeft = c - 1
	aND = Fn5389(m, d, a5, bc, b+428)
	a = m.M
	c = m.StepsLeft
	if aND != 0 {
		goto a2
	}
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
m6:
	un = *(*int32)(unsafe.Add(a, uint32(b)+408))
	a4 = un - 8
	bb = un - 16
	apY = *(*int64)(unsafe.Add(a, uint32(bb)))
	apZ = apY & -4294967296
	if apZ != -498216206336 {
		goto BM
	}
	m.StepsLeft = c - 1
	aM3 = Fn6869(m, d, 4, bb)
	a = m.M
	c = m.StepsLeft
	if aM3 == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
fM:
	ap1 = *(*int64)(unsafe.Add(a, uint32(a4)))
	if ap1&-4294967296 == -498216206336 {
		goto BN
	}
	jO = ap1
BO:
	aM5 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+428)) = uint16(aM5)
	oG = jO & -4294967296
	if oG != -493921239040 {
		goto BP
	}
	btn = int64(*(*uint32)(unsafe.Add(a, uint32(bb)+4)))
	if btn<<32 != -489626271744 {
		goto T
	}
	m.StepsLeft = c - 1
	aNi = Fn5389(m, d, a4, bb, b+428)
	a = m.M
	c = m.StepsLeft
	if aNi != 0 {
		goto a3
	}
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
m5:
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	a3 = t8 - 8
	ba = t8 - 16
	apI = *(*int64)(unsafe.Add(a, uint32(ba)))
	apJ = apI & -4294967296
	if apJ != -498216206336 {
		goto BQ
	}
	m.StepsLeft = c - 1
	aMI = Fn6869(m, d, 4, ba)
	a = m.M
	c = m.StepsLeft
	if aMI == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
fN:
	btk = int64(*(*uint32)(unsafe.Add(a, uint32(a3)+4)))
	if btk<<32 == -498216206336 {
		goto BR
	}
BS:
	aMK = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+428)) = uint16(aMK)
	oC = *(*int64)(unsafe.Add(a, uint32(ba)))
	oD = oC & -4294967296
	if oD != -493921239040 {
		goto BT
	}
	btl = int64(*(*uint32)(unsafe.Add(a, uint32(a3)+4)))
	if btl<<32 != -489626271744 {
		goto U
	}
	m.StepsLeft = c - 1
	aMX = Fn5389(m, d, ba, a3, b+428)
	a = m.M
	c = m.StepsLeft
	if aMX != 0 {
		goto a4
	}
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
m4:
	P9 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	Qa = P9 - 8
	aMA = *(*int32)(unsafe.Add(a, uint32(Qa)))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = Qa
	if aMA != 0 {
		goto BU
	}
	Qd = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Qd + 5
	aMG = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aMH = int32(*(*uint8)(unsafe.Add(a, uint32(Qd)+5)))
	aa = aMG | aMH
	goto b
m3:
	aMw = *(*int32)(unsafe.Add(a, uint32(b)+408))
	P7 = 8
	h9 = aMw - P7
	aMx = *(*int32)(unsafe.Add(a, uint32(b)+412))
	t5 = int32(*(*uint16)(unsafe.Add(a, uint32(aMx)+1)))
	switch int32(uint32(t5)>>(uint(P7)%32)) - 2 {
	case 0:
		goto BV
	default:
	case 2:
		goto BW
	case 4:
		goto BX
	case 6:
		goto BY
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599786
	base.Wasm_trap_unreachable()
	for {
	}
m2:
	aMs = *(*int32)(unsafe.Add(a, uint32(b)+408))
	P5 = 8
	h7 = aMs - P5
	aMt = *(*int32)(unsafe.Add(a, uint32(b)+412))
	t4 = int32(*(*uint16)(unsafe.Add(a, uint32(aMt)+1)))
	switch int32(uint32(t4)>>(uint(P5)%32)) - 2 {
	case 0:
		goto BZ
	default:
	case 2:
		goto B0
	case 4:
		goto B1
	case 6:
		goto B2
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599786
	base.Wasm_trap_unreachable()
	for {
	}
m1:
	PP = *(*int32)(unsafe.Add(a, uint32(b)+408))
	cD = *(*int64)(unsafe.Add(a, uint32(PP-8)))
	auI = base.F64_reinterpret_i64(cD)
	bg = *(*int64)(unsafe.Add(a, uint32(PP-16)))
	apF = -549755813889
	if base.B2i32(4294967296 <= uint64(cD^bg))&(base.B2i32(uint64(apF) < uint64(bg))|base.B2i32(uint64(apF) < uint64(cD))) == 0 {
		goto B3
	}
	apH = -536870912001
	if base.B2i32(uint64(apH) < uint64(bg))|base.B2i32(uint64(apH) < uint64(cD)) != 0 {
		aU = 0
		goto d
	}
	if uint64(bg) < 18446743528248705024 {
		goto B4
	}
	auJ = base.F64_convert_i32_s(base.I32_wrap_i64(bg))
B5:
	if uint64(cD) < 18446743528248705024 {
		goto B6
	}
	auK = base.F64_convert_i32_s(base.I32_wrap_i64(cD))
B7:
	aU = base.F64_eq(auJ, auK)
d:
	*(*uint8)(unsafe.Add(a, uint32(b+275))) = uint8(aU)
	t3 = 1
fO:
	if t3 == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	P3 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = P3 - 8
	btd = int64(*(*uint8)(unsafe.Add(a, uint32(b)+275)))
	*(*int64)(unsafe.Add(a, uint32(P3-16))) = btd ^ 1 | -515396075520
	P4 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = P4 + 1
	aMq = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aMr = int32(*(*uint8)(unsafe.Add(a, uint32(P4)+1)))
	aa = aMq | aMr
	goto b
m0:
	Pz = *(*int32)(unsafe.Add(a, uint32(b)+408))
	cC = *(*int64)(unsafe.Add(a, uint32(Pz-8)))
	auF = base.F64_reinterpret_i64(cC)
	bf = *(*int64)(unsafe.Add(a, uint32(Pz-16)))
	apC = -549755813889
	if base.B2i32(4294967296 <= uint64(cC^bf))&(base.B2i32(uint64(apC) < uint64(bf))|base.B2i32(uint64(apC) < uint64(cC))) == 0 {
		goto B8
	}
	apE = -536870912001
	if base.B2i32(uint64(apE) < uint64(bf))|base.B2i32(uint64(apE) < uint64(cC)) != 0 {
		aT = 0
		goto e
	}
	if uint64(bf) < 18446743528248705024 {
		goto B9
	}
	auG = base.F64_convert_i32_s(base.I32_wrap_i64(bf))
Ca:
	if uint64(cC) < 18446743528248705024 {
		goto Cb
	}
	auH = base.F64_convert_i32_s(base.I32_wrap_i64(cC))
Cc:
	aT = base.F64_eq(auG, auH)
e:
	*(*uint8)(unsafe.Add(a, uint32(b+276))) = uint8(aT)
	tX = 1
fP:
	if tX == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	PN = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = PN - 8
	btc = int64(*(*uint8)(unsafe.Add(a, uint32(b)+276)))
	*(*int64)(unsafe.Add(a, uint32(PN-16))) = btc | -515396075520
	PO = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = PO + 1
	aMd = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aMe = int32(*(*uint8)(unsafe.Add(a, uint32(PO)+1)))
	aa = aMd | aMe
	goto b
mZ:
	Pw = *(*int32)(unsafe.Add(a, uint32(b)+408))
	m.StepsLeft = c - 1
	aLZ = Fn6521(m, d, Pw-16, Pw-8, b+520)
	a = m.M
	c = m.StepsLeft
	if aLZ == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	Px = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = Px - 8
	btb = int64(*(*uint8)(unsafe.Add(a, uint32(b)+520)))
	*(*int64)(unsafe.Add(a, uint32(Px-16))) = btb ^ 1 | -515396075520
	Py = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Py + 1
	aL0 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aL1 = int32(*(*uint8)(unsafe.Add(a, uint32(Py)+1)))
	aa = aL0 | aL1
	goto b
mY:
	Pt = *(*int32)(unsafe.Add(a, uint32(b)+408))
	m.StepsLeft = c - 1
	aLW = Fn6521(m, d, Pt-16, Pt-8, b+520)
	a = m.M
	c = m.StepsLeft
	if aLW == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	Pu = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = Pu - 8
	bta = int64(*(*uint8)(unsafe.Add(a, uint32(b)+520)))
	*(*int64)(unsafe.Add(a, uint32(Pu-16))) = bta | -515396075520
	Pv = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Pv + 1
	aLX = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aLY = int32(*(*uint8)(unsafe.Add(a, uint32(Pv)+1)))
	aa = aLX | aLY
	goto b
mX:
	Pp = *(*int32)(unsafe.Add(a, uint32(b)+408))
	h0 = Pp - 16
	bs7 = int64(*(*uint32)(unsafe.Add(a, uint32(h0)+4)))
	if bs7<<32 != -541165879296 {
		goto Cd
	}
Ce:
	lw = Pp - 8
	bs8 = int64(*(*uint32)(unsafe.Add(a, uint32(lw)+4)))
	if bs8<<32 != -541165879296 {
		goto Cf
	}
Cg:
	apz = *(*int64)(unsafe.Add(a, uint32(lw)))
	apA = -4294967296
	apB = apz & apA
	Ep = *(*int64)(unsafe.Add(a, uint32(h0)))
	if Ep&apA != -493921239040 {
		goto Ch
	}
	if apB == -493921239040 {
		goto Ci
	}
Cj:
	m.StepsLeft = c - 1
	Fn11038(m, d, 693, 0, 1)
	a = m.M
	c = m.StepsLeft
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
mW:
	Pl = *(*int32)(unsafe.Add(a, uint32(b)+408))
	hZ = Pl - 16
	bs4 = int64(*(*uint32)(unsafe.Add(a, uint32(hZ)+4)))
	if bs4<<32 != -541165879296 {
		goto Ck
	}
Cl:
	lv = Pl - 8
	bs5 = int64(*(*uint32)(unsafe.Add(a, uint32(lv)+4)))
	if bs5<<32 != -541165879296 {
		goto Cm
	}
Cn:
	apw = *(*int64)(unsafe.Add(a, uint32(lv)))
	apx = -4294967296
	apy = apw & apx
	Eo = *(*int64)(unsafe.Add(a, uint32(hZ)))
	if Eo&apx != -493921239040 {
		goto Co
	}
	if apy == -493921239040 {
		goto Cp
	}
Cq:
	m.StepsLeft = c - 1
	Fn11038(m, d, 693, 0, 1)
	a = m.M
	c = m.StepsLeft
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
mV:
	Ph = *(*int32)(unsafe.Add(a, uint32(b)+408))
	hY = Ph - 16
	bs1 = int64(*(*uint32)(unsafe.Add(a, uint32(hY)+4)))
	if bs1<<32 != -541165879296 {
		goto Cr
	}
Cs:
	lu = Ph - 8
	bs2 = int64(*(*uint32)(unsafe.Add(a, uint32(lu)+4)))
	if bs2<<32 != -541165879296 {
		goto Ct
	}
Cu:
	apt = *(*int64)(unsafe.Add(a, uint32(lu)))
	apu = -4294967296
	apv = apt & apu
	En = *(*int64)(unsafe.Add(a, uint32(hY)))
	if En&apu != -493921239040 {
		goto Cv
	}
	if apv == -493921239040 {
		goto Cw
	}
Cx:
	m.StepsLeft = c - 1
	Fn11038(m, d, 693, 0, 1)
	a = m.M
	c = m.StepsLeft
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
mU:
	aK1 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	aK2 = *(*int32)(unsafe.Add(a, uint32(aK1)+12))
	br = aK2
bm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ls = *(*int32)(unsafe.Add(a, uint32(br)))
	aK3 = *(*int32)(unsafe.Add(a, uint32(ls)+4))
	Pb = aK3 & 48
	if Pb != 0 {
		lt = ls
		goto cA
	}
	aK4 = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if aK4 != 25500332 {
		lt = ls
		goto cA
	}
	Pc = br + 8
Cy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(Pc+8)))
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	aK5 = int32(*(*uint8)(unsafe.Add(a, uint32(tR)+4)))
	if aK5&48 != 0 {
		lt = tR
		goto cA
	}
	aK6 = *(*int32)(unsafe.Add(a, uint32(tQ)+8))
	if aK6 == 25500332 {
		Pc = tQ + 8
		goto Cy
	}
	lt = tR
cA:
	aK7 = int32(*(*uint8)(unsafe.Add(a, uint32(lt)+9)))
	if aK7&1 == 0 {
		goto Cz
	}
	Pf = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = Pf + 8
	*(*int64)(unsafe.Add(a, uint32(Pf))) = base.I64_extend_i32_u(br) | -498216206336
	Pg = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Pg + 1
	aLe = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aLf = int32(*(*uint8)(unsafe.Add(a, uint32(Pg)+1)))
	aa = aLe | aLf
	goto b
mT:
	aKU = *(*int32)(unsafe.Add(a, uint32(b)+368))
	tO = *(*int32)(unsafe.Add(a, uint32(aKU)+48))
	if tO == 0 {
		goto c
	}
	aKV = *(*int32)(unsafe.Add(a, uint32(b)+412))
	O5 = *(*int32)(unsafe.Add(a, uint32(aKV)+1))
	aKW = *(*int32)(unsafe.Add(a, uint32(tO)))
	if uint32(aKW) <= uint32(O5) {
		goto c
	}
	aKX = *(*int32)(unsafe.Add(a, uint32(b)+416))
	O6 = tO + 8
	if O6 != 0 {
		goto CA
	}
	tP = 4
CB:
	if tP != 0 {
		goto CC
	}
	O7 = 4
CD:
	aKY = *(*int32)(unsafe.Add(a, uint32(O5<<2+O7)))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aKY & -8
	m.StepsLeft = c - 1
	O8 = Fn6856(m, d, j, aKX+12)
	a = m.M
	c = m.StepsLeft
	if O8 == 0 {
		goto CE
	}
	O9 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = O9 + 8
	*(*int64)(unsafe.Add(a, uint32(O9))) = base.I64_extend_i32_u(O8) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	Pa = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Pa + 5
	aKZ = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aK0 = int32(*(*uint8)(unsafe.Add(a, uint32(Pa)+5)))
	aa = aKZ | aK0
	goto b
mS:
	OU = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aKG = int32(*(*uint8)(unsafe.Add(a, uint32(OU))))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	OV = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if aKG == 185 {
		goto CF
	}
	aKH = *(*int32)(unsafe.Add(a, uint32(OV)+8))
	aKI = *(*int32)(unsafe.Add(a, uint32(aKH)+12))
	aKJ = *(*int32)(unsafe.Add(a, uint32(aKI)))
	aKK = *(*int32)(unsafe.Add(a, uint32(aKJ)))
	aKL = *(*int32)(unsafe.Add(a, uint32(aKK)+4))
	aKM = *(*int32)(unsafe.Add(a, uint32(aKL)+72))
	aKN = *(*int32)(unsafe.Add(a, uint32(aKM+56)))
	OW = aKN + 836
CG:
	aKO = *(*int32)(unsafe.Add(a, uint32(OW)))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aKO
	aKP = *(*int32)(unsafe.Add(a, uint32(b)+368))
	tM = *(*int32)(unsafe.Add(a, uint32(aKP)+48))
	if tM == 0 {
		goto c
	}
	OX = *(*int32)(unsafe.Add(a, uint32(OU)+1))
	aKQ = *(*int32)(unsafe.Add(a, uint32(tM)))
	if uint32(aKQ) <= uint32(OX) {
		goto c
	}
	OY = tM + 8
	if OY != 0 {
		goto CH
	}
	tN = 4
CI:
	if tN != 0 {
		goto CJ
	}
	OZ = 4
CK:
	aKR = *(*int32)(unsafe.Add(a, uint32(OX<<2+OZ)))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aKR & -8
	m.StepsLeft = c - 1
	O0 = Fn6858(m, d, j, f)
	a = m.M
	c = m.StepsLeft
	if O0 == 0 {
		goto CL
	}
	O2 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = O2 + 8
	*(*int64)(unsafe.Add(a, uint32(O2))) = base.I64_extend_i32_u(O0) | -498216206336
	O3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = O3
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = O3
	O4 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = O4 + 5
	aKS = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aKT = int32(*(*uint8)(unsafe.Add(a, uint32(O4)+5)))
	aa = aKS | aKT
	goto b
mR:
	tK = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bs0 = *(*int64)(unsafe.Add(a, uint32(tK-8)))
	aKC = *(*int32)(unsafe.Add(a, uint32(b)+412))
	OQ = int32(*(*uint8)(unsafe.Add(a, uint32(aKC)+1)))
	OR = 3
	OS = (OQ ^ -1) << (uint(OR) % 32)
	tL = OQ << (uint(OR) % 32)
	if tL != 0 {
		goto CM
	}
CN:
	aKD = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(aKD+OS))) = bs0
	OT = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = OT + 2
	aKE = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aKF = int32(*(*uint8)(unsafe.Add(a, uint32(OT)+2)))
	aa = aKE | aKF
	goto b
mQ:
	OL = *(*int32)(unsafe.Add(a, uint32(b)+408))
	aKy = *(*int32)(unsafe.Add(a, uint32(b)+412))
	OM = int32(*(*uint8)(unsafe.Add(a, uint32(aKy)+1)))
	ON = 3
	OO = OL + (OM^-1)<<(uint(ON)%32)
	bsZ = *(*int64)(unsafe.Add(a, uint32(OO)))
	tJ = OM << (uint(ON) % 32)
	if tJ != 0 {
		goto CO
	}
CP:
	aKz = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(aKz-8))) = bsZ
	OP = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = OP + 2
	aKA = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aKB = int32(*(*uint8)(unsafe.Add(a, uint32(OP)+2)))
	aa = aKA | aKB
	goto b
mP:
	OH = *(*int32)(unsafe.Add(a, uint32(b)+408))
	OI = OH - 8
	bsX = *(*int64)(unsafe.Add(a, uint32(OI)))
	OJ = OH - 16
	bsY = *(*int64)(unsafe.Add(a, uint32(OJ)))
	*(*int64)(unsafe.Add(a, uint32(OI))) = bsY
	*(*int64)(unsafe.Add(a, uint32(OJ))) = bsX
	OK = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = OK + 1
	aKw = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aKx = int32(*(*uint8)(unsafe.Add(a, uint32(OK)+1)))
	aa = aKw | aKx
	goto b
mO:
	lr = *(*int32)(unsafe.Add(a, uint32(b)+408))
	tI = 8
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = lr + tI
	bsV = *(*int64)(unsafe.Add(a, uint32(lr-16)))
	*(*int64)(unsafe.Add(a, uint32(lr))) = bsV
	OF = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = OF + tI
	bsW = *(*int64)(unsafe.Add(a, uint32(lr-tI)))
	*(*int64)(unsafe.Add(a, uint32(OF))) = bsW
	OG = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = OG + 1
	aKu = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aKv = int32(*(*uint8)(unsafe.Add(a, uint32(OG)+1)))
	aa = aKu | aKv
	goto b
mN:
	tH = *(*int32)(unsafe.Add(a, uint32(b)+408))
	OD = 8
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = tH + OD
	bsU = *(*int64)(unsafe.Add(a, uint32(tH-OD)))
	*(*int64)(unsafe.Add(a, uint32(tH))) = bsU
	OE = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = OE + 1
	aKs = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aKt = int32(*(*uint8)(unsafe.Add(a, uint32(OE)+1)))
	aa = aKs | aKt
	goto b
mM:
	cB = -515396075520
	aJ8 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	aps = *(*int64)(unsafe.Add(a, uint32(aJ8-8)))
	if aps&-4294967296 != -498216206336 {
		bZ = cB
		goto g
	}
	tD = base.I32_wrap_i64(aps)
	Oz = *(*int32)(unsafe.Add(a, uint32(tD)))
	tE = *(*int32)(unsafe.Add(a, uint32(Oz)))
	aJ9 = *(*int32)(unsafe.Add(a, uint32(tE)))
	if aJ9 != 25358736 {
		bZ = cB
		goto g
	}
	aKa = *(*int32)(unsafe.Add(a, uint32(tD)+12))
	tF = aKa - 16
	aKb = *(*int32)(unsafe.Add(a, uint32(tF)+4))
	aKc = *(*int32)(unsafe.Add(a, uint32(tF)+12))
	if aKb != aKc {
		bZ = cB
		goto g
	}
	aKd = int32(*(*uint8)(unsafe.Add(a, uint32(tF))))
	if aKd&128 != 0 {
		bZ = cB
		goto g
	}
	OA = *(*int32)(unsafe.Add(a, uint32(tE)+4))
	aKe = *(*int32)(unsafe.Add(a, uint32(OA)+968))
	if aKe != 0 {
		bZ = cB
		goto g
	}
	aKf = *(*int32)(unsafe.Add(a, uint32(OA)+72))
	tG = *(*int32)(unsafe.Add(a, uint32(aKf+56)))
	aKg = *(*int32)(unsafe.Add(a, uint32(tG)+872))
	if Oz != aKg {
		goto CQ
	}
CR:
	aKn = *(*int32)(unsafe.Add(a, uint32(d)+88))
	aKo = *(*int32)(unsafe.Add(a, uint32(aKn)+976))
	bZ = base.I64_extend_i32_u(base.B2i32(aKo == 0)) | -515396075520
g:
	aKp = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(aKp-8))) = bZ
	OC = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = OC + 1
	aKq = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aKr = int32(*(*uint8)(unsafe.Add(a, uint32(OC)+1)))
	aa = aKq | aKr
	goto b
mL:
	aJ1 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bsT = *(*int64)(unsafe.Add(a, uint32(aJ1-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+328)) = uint32(bsT)
	aJ2 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aJ3 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ2)+1)))
	m.StepsLeft = c - 1
	aJ4 = Fn5173(m, d, f, aJ3)
	a = m.M
	c = m.StepsLeft
	if aJ4 == 0 {
		goto CS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	aJ5 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aJ5 - 8
	Oy = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Oy + 2
	aJ6 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aJ7 = int32(*(*uint8)(unsafe.Add(a, uint32(Oy)+2)))
	aa = aJ6 | aJ7
	goto b
mK:
	aJJ = *(*int32)(unsafe.Add(a, uint32(b)+408))
	Oq = 16
	Or = *(*int32)(unsafe.Add(a, uint32(aJJ-Oq)))
	aJK = m.G0
	lp = aJK - Oq
	m.G0 = lp
	aJL = *(*int32)(unsafe.Add(a, uint32(Or)))
	aJM = *(*int32)(unsafe.Add(a, uint32(aJL)))
	aJN = *(*int32)(unsafe.Add(a, uint32(aJM)))
	if aJN != 25515544 {
		goto fQ
	}
	apr = *(*int64)(unsafe.Add(a, uint32(Or+16)))
	hX = base.I32_wrap_i64(apr)
	if apr&-4294967296 != -523986010112 {
		goto CT
	}
	a2 = 0
CU:
	aJO = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+38)))
	if aJO&8 != 0 {
		goto fQ
	}
	aJP = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	Os = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(aJP))) = Os
	aJQ = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	*(*int32)(unsafe.Add(a, uint32(Os)+4)) = aJQ
	tC = 0
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = tC
	*(*int32)(unsafe.Add(a, uint32(hX))) = tC
	aJR = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+38)))
	aJS = aJR & 253
	*(*uint8)(unsafe.Add(a, uint32(a2)+38)) = uint8(aJS)
	*(*int32)(unsafe.Add(a, uint32(lp)+12)) = tC
	m.StepsLeft = c - 1
	Fn1585(m, hX+8, lp+12)
	a = m.M
	c = m.StepsLeft
	Ot = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+38)))
	if Ot&4 != 0 {
		goto CV
	}
CW:
	*(*int32)(unsafe.Add(a, uint32(hX)+24)) = 0
fQ:
	m.G0 = lp + 16
	aJY = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aJY - 16
	Ox = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Ox + 1
	aJZ = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aJ0 = int32(*(*uint8)(unsafe.Add(a, uint32(Ox)+1)))
	aa = aJZ | aJ0
	goto b
mJ:
	tB = *(*int32)(unsafe.Add(a, uint32(b)+408))
	apq = *(*int64)(unsafe.Add(a, uint32(tB-8)))
	Oo = base.B2i32(apq&-4294967296 == -506806140928)
	if Oo&base.B2i32(base.I32_wrap_i64(apq) != 2) != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = tB + 8
	*(*int64)(unsafe.Add(a, uint32(tB))) = base.I64_extend_i32_u(Oo) | -515396075520
	Op = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Op + 1
	aJH = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aJI = int32(*(*uint8)(unsafe.Add(a, uint32(Op)+1)))
	aa = aJH | aJI
	goto b
mI:
	aJC = *(*int32)(unsafe.Add(a, uint32(b)+408))
	aJD = *(*int32)(unsafe.Add(a, uint32(aJC-8)))
	apo = *(*int64)(unsafe.Add(a, uint32(aJD+16)))
	Oh = base.I32_wrap_i64(apo)
	if apo&-4294967296 != -523986010112 {
		goto CX
	}
	lo = 0
CY:
	Oi = *(*int32)(unsafe.Add(a, uint32(lo)+24))
	tz = Oi
	tA = lo + Oi<<2 + 40
CZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aJE = *(*int32)(unsafe.Add(a, uint32(Oh)+20))
	if uint32(aJE) <= uint32(tz) {
		app = -506806140926
		goto C0
	}
	Oj = 1
	Ok = tz + Oj
	*(*int32)(unsafe.Add(a, uint32(lo)+24)) = Ok
	Ol = *(*int32)(unsafe.Add(a, uint32(tA)))
	if Ol&Oj != 0 {
		tz = Ok
		tA = tA + 4
		goto CZ
	}
	app = base.I64_extend_i32_u(Ol) | -489626271744
C0:
	Om = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = Om + 8
	*(*int64)(unsafe.Add(a, uint32(Om))) = app
	On = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = On + 1
	aJF = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aJG = int32(*(*uint8)(unsafe.Add(a, uint32(On)+1)))
	aa = aJF | aJG
	goto b
mH:
	aJe = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 0
	aJf = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aJf
	Oa = aJe - 8
	Em = *(*int64)(unsafe.Add(a, uint32(Oa)))
	if Em&-4294967296 == -498216206336 {
		goto C1
	}
	if Em&-17179869184 == -532575944704 {
		goto C2
	}
	m.StepsLeft = c - 1
	Of = Fn6871(m, d, Oa)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = Of
	if Of == 0 {
		goto C3
	}
C4:
	m.StepsLeft = c - 1
	aJu = Fn6686(m, d, ab)
	a = m.M
	c = m.StepsLeft
	ty = aJu
C5:
	aJv = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aJw = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aJv))) = aJw
	if ty == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	aJx = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(aJx-8))) = base.I64_extend_i32_u(ty) | -498216206336
	Og = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Og + 1
	aJy = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aJz = int32(*(*uint8)(unsafe.Add(a, uint32(Og)+1)))
	aa = aJy | aJz
	goto b
mG:
	tu = *(*int32)(unsafe.Add(a, uint32(b)+408))
	N8 = 8
	bsS = *(*int64)(unsafe.Add(a, uint32(tu-N8)))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = tu + N8
	*(*int64)(unsafe.Add(a, uint32(tu))) = base.I64_extend_i32_u(base.B2i32(bsS&-17179869184 == -532575944704)) | -515396075520
	N9 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = N9 + 1
	aJc = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aJd = int32(*(*uint8)(unsafe.Add(a, uint32(N9)+1)))
	aa = aJc | aJd
	goto b
mF:
	aIQ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	tq = *(*int32)(unsafe.Add(a, uint32(aIQ)+48))
	if tq == 0 {
		goto c
	}
	aIR = *(*int32)(unsafe.Add(a, uint32(b)+412))
	NS = *(*int32)(unsafe.Add(a, uint32(aIR)+1))
	aIS = *(*int32)(unsafe.Add(a, uint32(tq)))
	if uint32(aIS) <= uint32(NS) {
		goto c
	}
	NT = tq + 8
	if NT != 0 {
		goto C6
	}
	tr = 4
C7:
	if tr != 0 {
		goto C8
	}
	NU = 4
C9:
	aIT = *(*int32)(unsafe.Add(a, uint32(NS<<2+NU)))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aIT & -8
	lm = 0
	aIU = m.G0
	an = aIU - 32
	m.G0 = an
	aIV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = an + 4
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = lm
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aIV
	ln = *(*int32)(unsafe.Add(a, uint32(w)))
	if ln == lm {
		goto cB
	}
	aIW = int32(*(*uint8)(unsafe.Add(a, uint32(ln))))
	if aIW&8 != 0 {
		goto Da
	}
	m.StepsLeft = c - 1
	NV = Fn6706(m, d, ln)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = NV
	if NV != 0 {
		goto cB
	}
	tt = lm
Db:
	aI8 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	aI9 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(aI8))) = aI9
	m.G0 = an + 32
	if tt == 0 {
		goto Dc
	}
	N6 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = N6 + 8
	*(*int64)(unsafe.Add(a, uint32(N6))) = base.I64_extend_i32_u(tt) | -485331304448
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 0
	N7 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = N7 + 5
	aJa = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aJb = int32(*(*uint8)(unsafe.Add(a, uint32(N7)+5)))
	aa = aJa | aJb
	goto b
mE:
	aIE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+277)) = uint8(aIE)
	NJ = *(*int32)(unsafe.Add(a, uint32(b)+408))
	tn = NJ - 8
	hT = NJ - 16
	NK = *(*int32)(unsafe.Add(a, uint32(b)+412))
	NL = int32(*(*uint8)(unsafe.Add(a, uint32(NK)+2)))
	NM = int32(*(*uint8)(unsafe.Add(a, uint32(NK)+1)))
	switch NM {
	case 0:
		goto Dd
	default:
	case 2:
		goto De
	}
cC:
	m.StepsLeft = c - 1
	aIM = Fn4326(m, d, hT, tn, b+277)
	a = m.M
	c = m.StepsLeft
	if aIM == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	NP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+277)))
	if NM == (NP^-1)&1 {
		goto Df
	}
	NQ = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = NQ + 8
	*(*int64)(unsafe.Add(a, uint32(NQ))) = base.I64_extend_i32_u(NP)&1 | -515396075520
	NR = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = NR + 3
	aIO = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aIP = int32(*(*uint8)(unsafe.Add(a, uint32(NR)+3)))
	aa = aIO | aIP
	goto b
mD:
	NG = *(*int32)(unsafe.Add(a, uint32(b)+408))
	m.StepsLeft = c - 1
	aIB = Fn4326(m, d, NG-8, NG-16, b+278)
	a = m.M
	c = m.StepsLeft
	if aIB == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	NH = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = NH - 8
	bsM = int64(*(*uint8)(unsafe.Add(a, uint32(b)+278)))
	*(*int64)(unsafe.Add(a, uint32(NH-16))) = bsM | -515396075520
	NI = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = NI + 1
	aIC = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aID = int32(*(*uint8)(unsafe.Add(a, uint32(NI)+1)))
	aa = aIC | aID
	goto b
mC:
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	s3 = s2 - 8
	apg = *(*int64)(unsafe.Add(a, uint32(s3)))
	if apg&-4294967296 != -498216206336 {
		goto Dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 2
	*(*uint32)(unsafe.Add(a, uint32(b)+328)) = uint32(apg)
	s6 = s2 - 16
	ox = *(*int64)(unsafe.Add(a, uint32(s6)))
	jM = ox & -4294967296
	if jM <= -489626271745 {
		goto Dh
	}
	if jM == -485331304448 {
		goto Di
	}
	if jM != -489626271744 {
		goto cD
	}
	tf = base.I32_wrap_i64(ox)
	No = *(*int32)(unsafe.Add(a, uint32(tf)))
	if No&8 == 0 {
		goto Dj
	}
	fM = No
	fN = tf
Dk:
	if fM&512 == 0 {
		hR = fN
		goto bn
	}
	if fM&2048 != 0 {
		goto Dl
	}
	aIe = *(*int32)(unsafe.Add(a, uint32(fN)+8))
	if fM&64 != 0 {
		goto Dm
	}
	d8 = aIe
Dn:
	lk = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	if fM&1024 != 0 {
		goto Do
	}
	aIh = int32(*(*uint16)(unsafe.Add(a, uint32(d8))))
	Nt = (aIh + 208) & 255
	if uint32(lk) < 2 {
		ll = Nt
		goto cE
	}
	Nu = Nt
	ti = d8 + 2
Dp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aIi = int32(*(*uint16)(unsafe.Add(a, uint32(ti))))
	Nv = Nu*10 + (aIi+208)&255
	Nw = ti + 2
	if uint32(Nw) < uint32(d8+lk<<1) {
		Nu = Nv
		ti = Nw
		goto Dp
	}
	tj = Nv
Dq:
	if tj < 0 {
		hR = fN
		goto bn
	}
	ll = tj
cE:
	Nx = 1
	hR = ll<<(uint(Nx)%32) | Nx
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = hR
fR:
	aIk = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aIl = *(*int32)(unsafe.Add(a, uint32(aIk)))
	aIm = *(*int32)(unsafe.Add(a, uint32(aIl)))
	aIn = *(*int32)(unsafe.Add(a, uint32(aIm)))
	NA = *(*int32)(unsafe.Add(a, uint32(aIn)+20))
	if NA != 0 {
		goto Dr
	}
Ds:
	m.StepsLeft = c - 1
	aIo = Fn7006(m, d, f, g, b+279)
	a = m.M
	c = m.StepsLeft
	if aIo == 0 {
		goto ay
	}
Dt:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 2
	tk = *(*int32)(unsafe.Add(a, uint32(b)+408))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aIq = int32(*(*uint8)(unsafe.Add(a, uint32(hS)+1)))
	NC = aIq - 154
	if 1 < uint32(NC) {
		goto Du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = tk - 16
	aIr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+279)))
	if NC != aIr {
		goto Dv
	}
	tl = hS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = tl
	ND = *(*int32)(unsafe.Add(a, uint32(hS)+2))
	if 0 < ND {
		tm = tl
		goto fS
	}
	aIs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+1260))))
	if aIs == 0 {
		tm = tl
		goto fS
	}
	m.StepsLeft = c - 1
	aIt = Fn5615(m, d)
	a = m.M
	c = m.StepsLeft
	if aIt == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	aIu = *(*int32)(unsafe.Add(a, uint32(b)+412))
	tm = aIu
fS:
	NE = tm + ND
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = NE
	aIv = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aIw = int32(*(*uint8)(unsafe.Add(a, uint32(NE))))
	aa = aIv | aIw
	goto b
mB:
	aHq = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bY = *(*int64)(unsafe.Add(a, uint32(aHq-8)))
	ape = bY & -4294967296
	if ape != -541165879296 {
		goto Dw
	}
	if base.I32_wrap_i64(bY) != 0 {
		goto v
	}
V:
	M7 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aHR = *(*int32)(unsafe.Add(a, uint32(M7)+1))
	M8 = M7 + aHR
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = M8
	aHS = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aHT = int32(*(*uint8)(unsafe.Add(a, uint32(M8))))
	aa = aHS | aHT
	goto b
mA:
	lg = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aHk = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bsI = *(*int64)(unsafe.Add(a, uint32(aHk-8)))
	if bsI&-17179869184 != -532575944704 {
		goto Dx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = lg + 5
	aHo = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aHp = int32(*(*uint8)(unsafe.Add(a, uint32(lg)+5)))
	aa = aHo | aHp
	goto b
mz:
	aGO = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bX = *(*int64)(unsafe.Add(a, uint32(aGO-8)))
	apc = bX & -4294967296
	if apc != -541165879296 {
		goto Dy
	}
	if base.I32_wrap_i64(bX) == 0 {
		goto w
	}
W:
	MT = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aHf = *(*int32)(unsafe.Add(a, uint32(MT)+1))
	MU = MT + aHf
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = MU
	aHg = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aHh = int32(*(*uint8)(unsafe.Add(a, uint32(MU))))
	aa = aHg | aHh
	goto b
my:
	sM = *(*int32)(unsafe.Add(a, uint32(b)+408))
	dc = sM - 8
	bW = *(*int64)(unsafe.Add(a, uint32(dc)))
	apa = bW & -4294967296
	if apa != -541165879296 {
		goto Dz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dc
	if base.I32_wrap_i64(bW) == 0 {
		goto x
	}
X:
	sS = *(*int32)(unsafe.Add(a, uint32(b)+412))
	MG = *(*int32)(unsafe.Add(a, uint32(sS)+1))
	if 0 < MG {
		sT = sS
		goto fT
	}
	aGH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+1260))))
	if aGH == 0 {
		sT = sS
		goto fT
	}
	m.StepsLeft = c - 1
	aGI = Fn5615(m, d)
	a = m.M
	c = m.StepsLeft
	if aGI == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	aGJ = *(*int32)(unsafe.Add(a, uint32(b)+412))
	sT = aGJ
fT:
	MH = sT + MG
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = MH
	aGK = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aGL = int32(*(*uint8)(unsafe.Add(a, uint32(MH))))
	aa = aGK | aGL
	goto b
mx:
	sE = *(*int32)(unsafe.Add(a, uint32(b)+408))
	db = sE - 8
	bV = *(*int64)(unsafe.Add(a, uint32(db)))
	ao8 = bV & -4294967296
	if ao8 != -541165879296 {
		goto DA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = db
	if base.I32_wrap_i64(bV) != 0 {
		goto y
	}
Y:
	sK = *(*int32)(unsafe.Add(a, uint32(b)+412))
	Mt = *(*int32)(unsafe.Add(a, uint32(sK)+1))
	if 0 < Mt {
		sL = sK
		goto fU
	}
	aF9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+1260))))
	if aF9 == 0 {
		sL = sK
		goto fU
	}
	m.StepsLeft = c - 1
	aGa = Fn5615(m, d)
	a = m.M
	c = m.StepsLeft
	if aGa == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	aGb = *(*int32)(unsafe.Add(a, uint32(b)+412))
	sL = aGb
fU:
	Mu = sL + Mt
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Mu
	aGc = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aGd = int32(*(*uint8)(unsafe.Add(a, uint32(Mu))))
	aa = aGc | aGd
	goto b
ep:
	sC = *(*int32)(unsafe.Add(a, uint32(b)+412))
	Mh = *(*int32)(unsafe.Add(a, uint32(sC)+1))
	if 0 < Mh {
		sD = sC
		goto fV
	}
	aFD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+1260))))
	if aFD == 0 {
		sD = sC
		goto fV
	}
	m.StepsLeft = c - 1
	aFE = Fn5615(m, d)
	a = m.M
	c = m.StepsLeft
	if aFE == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	aFF = *(*int32)(unsafe.Add(a, uint32(b)+412))
	sD = aFF
fV:
	Mi = sD + Mh
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Mi
	aFG = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aFH = int32(*(*uint8)(unsafe.Add(a, uint32(Mi))))
	aa = aFG | aFH
	goto b
mw:
	aFC = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aFC - 8
	goto ep
eo:
	sB = 1
	aFA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+1260))))
	if aFA == 0 {
		goto DB
	}
	Mg = 1
	m.StepsLeft = c - 1
	aFB = Fn5615(m, d)
	a = m.M
	c = m.StepsLeft
	if aFB == 0 {
		B = d
		C = b
		D = e
		E = Mg
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = sB
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	eR = d
	eS = b
	eT = e
	eU = Mg
	eV = f
	eW = o
	eX = g
	eY = s
	eZ = t
	e0 = i
	e1 = k
	e2 = j
	e3 = l
	e4 = n
	e5 = sB
	e6 = h
	e7 = y
	e8 = p
	e9 = u
	fa = v
	fb = q
	fc = r
	fd = w
	fs = x
	goto r
mv:
	aFy = *(*int32)(unsafe.Add(a, uint32(b)+408))
	Mf = aFy - 8
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = Mf
	sA = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bsH = *(*int64)(unsafe.Add(a, uint32(Mf)))
	*(*int64)(unsafe.Add(a, uint32(sA)+16)) = bsH
	aFz = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = aFz | 16
	goto eo
mu:
	ao5 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ao5
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao5
	L7 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	Ma = L7 - 8
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = Ma
	bsF = *(*int64)(unsafe.Add(a, uint32(Ma)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bsF
	Mb = L7 - 16
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = Mb
	bsG = *(*int64)(unsafe.Add(a, uint32(Mb)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bsG
	m.StepsLeft = c - 1
	Mc = Fn5171(m, d, e, i)
	a = m.M
	c = m.StepsLeft
	if Mc == 0 {
		goto DC
	}
	Md = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = Md + 8
	*(*int64)(unsafe.Add(a, uint32(Md))) = base.I64_extend_i32_u(Mc) | -498216206336
	ao7 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao7
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ao7
	Me = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Me + 1
	aFw = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aFx = int32(*(*uint8)(unsafe.Add(a, uint32(Me)+1)))
	aa = aFw | aFx
	goto b
mt:
	aFj = *(*int32)(unsafe.Add(a, uint32(b)+416))
	LZ = *(*int32)(unsafe.Add(a, uint32(aFj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = LZ
	ao3 = *(*int64)(unsafe.Add(a, uint32(LZ+24)))
	sy = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = sy + 8
	if ao3&-4294967296 == -523986010112 {
		goto DD
	}
	*(*int64)(unsafe.Add(a, uint32(sy))) = ao3&4294967295 | -498216206336
	L0 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ao4 = *(*int64)(unsafe.Add(a, uint32(L0+24)))
	if uint64(ao4) < 18446743571198377984 {
		goto az
	}
	hM = base.I32_wrap_i64(ao4)
	lc = hM & -1048576
	aFk = *(*int32)(unsafe.Add(a, uint32(lc)))
	if aFk != 0 {
		goto az
	}
	sz = *(*int32)(unsafe.Add(a, uint32(lc)+32))
	aFl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(sz)+8))))
	if aFl == 0 {
		goto az
	}
	aFm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(lc+int32(uint32(hM)>>6)&16380-192)))))
	if int32(uint32(aFm)>>(uint(int32(uint32(hM)>>3))%32))&1 != 0 {
		goto az
	}
	aFn = int32(*(*uint8)(unsafe.Add(a, uint32(sz)+16)))
	if aFn == 1 {
		goto DE
	}
DF:
	aFr = *(*int32)(unsafe.Add(a, uint32(sz)+4))
	aFs = int32(*(*uint8)(unsafe.Add(a, uint32(hM&-4096)+4)))
	aFt = *(*int32)(unsafe.Add(a, uint32(aFs<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, aFr, hM, aFt)
	a = m.M
	c = m.StepsLeft
az:
	*(*int64)(unsafe.Add(a, uint32(L0+24))) = -523986010112
DG:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	L5 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = L5 + 1
	aFu = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aFv = int32(*(*uint8)(unsafe.Add(a, uint32(L5)+1)))
	aa = aFu | aFv
	goto b
ms:
	aE9 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	aFa = *(*int32)(unsafe.Add(a, uint32(aE9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aFa
	jL = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jL
	sw = *(*int32)(unsafe.Add(a, uint32(b)+408))
	LV = sw - 8
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = LV
	ao2 = *(*int64)(unsafe.Add(a, uint32(LV)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao2
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jL
	LW = sw - 16
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = LW
	bsD = *(*int64)(unsafe.Add(a, uint32(LW)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bsD
	aFb = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aFb
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d + 52
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = b + 280
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jL
	LX = sw - 24
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = LX
	bsE = *(*int64)(unsafe.Add(a, uint32(LX)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bsE
	sx = 0
	aFc = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aFd = int32(*(*uint8)(unsafe.Add(a, uint32(aFc)+1)))
	m.StepsLeft = c - 1
	aFe = Fn5172(m, d, f, b+288, i, base.B2i32(base.I32_wrap_i64(ao2) != sx), aFd)
	a = m.M
	c = m.StepsLeft
	aFf = *(*int32)(unsafe.Add(a, uint32(b)+280))
	aFg = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(aFf))) = aFg
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = sx
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jL
	if aFe == sx {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	LY = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = LY + 2
	aFh = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aFi = int32(*(*uint8)(unsafe.Add(a, uint32(LY)+2)))
	aa = aFh | aFi
	goto b
mr:
	LT = *(*int32)(unsafe.Add(a, uint32(b)+416))
	aE6 = *(*int32)(unsafe.Add(a, uint32(LT)+12))
	bsC = *(*int64)(unsafe.Add(a, uint32(aE6+16)))
	*(*uint32)(unsafe.Add(a, uint32(LT)+12)) = uint32(bsC)
	LU = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = LU + 1
	aE7 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aE8 = int32(*(*uint8)(unsafe.Add(a, uint32(LU)+1)))
	aa = aE7 | aE8
	goto b
mq:
	aEX = *(*int32)(unsafe.Add(a, uint32(b)+408))
	LN = aEX - 8
	bsB = *(*int64)(unsafe.Add(a, uint32(LN)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bsB
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = LN
	aEY = *(*int32)(unsafe.Add(a, uint32(b)+368))
	su = *(*int32)(unsafe.Add(a, uint32(aEY)+48))
	if su == 0 {
		goto c
	}
	aEZ = *(*int32)(unsafe.Add(a, uint32(b)+412))
	LO = *(*int32)(unsafe.Add(a, uint32(aEZ)+1))
	aE0 = *(*int32)(unsafe.Add(a, uint32(su)))
	if uint32(aE0) <= uint32(LO) {
		goto c
	}
	LP = su + 8
	if LP != 0 {
		goto DH
	}
	sv = 4
DI:
	if sv != 0 {
		goto DJ
	}
	LQ = 4
DK:
	aE1 = *(*int32)(unsafe.Add(a, uint32(LO<<2+LQ)))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = aE1 & -8
	aE2 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	m.StepsLeft = c - 1
	aE3 = Fn5164(m, d, aE2, e, p)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	LR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = LR
	if aE3 == LR {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	LS = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = LS + 5
	aE4 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aE5 = int32(*(*uint8)(unsafe.Add(a, uint32(LS)+5)))
	aa = aE4 | aE5
	goto b
mp:
	st = *(*int32)(unsafe.Add(a, uint32(b)+416))
	aEU = int32(*(*uint8)(unsafe.Add(a, uint32(st))))
	if aEU&16 == 0 {
		goto DL
	}
DM:
	LL = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = LL + 8
	bsA = *(*int64)(unsafe.Add(a, uint32(st)+16))
	*(*int64)(unsafe.Add(a, uint32(LL))) = bsA
	LM = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = LM + 1
	aEV = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aEW = int32(*(*uint8)(unsafe.Add(a, uint32(LM)+1)))
	aa = aEV | aEW
	goto b
mo:
	aEQ = *(*int32)(unsafe.Add(a, uint32(b)+408))
	LJ = aEQ - 8
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = LJ
	ss = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bsz = *(*int64)(unsafe.Add(a, uint32(LJ)))
	*(*int64)(unsafe.Add(a, uint32(ss)+16)) = bsz
	aER = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = aER | 16
	LK = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = LK + 1
	aES = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aET = int32(*(*uint8)(unsafe.Add(a, uint32(LK)+1)))
	aa = aES | aET
	goto b
mn:
	aEM = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aEN = *(*int32)(unsafe.Add(a, uint32(aEM)))
	sr = *(*int32)(unsafe.Add(a, uint32(b)+408))
	LH = 8
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = sr + LH
	bsy = *(*int64)(unsafe.Add(a, uint32(sr+(int32(uint32(aEN)>>(uint(LH)%32))^-1)<<3)))
	*(*int64)(unsafe.Add(a, uint32(sr))) = bsy
	LI = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = LI + 4
	aEO = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aEP = int32(*(*uint8)(unsafe.Add(a, uint32(LI)+4)))
	aa = aEO | aEP
	goto b
mm:
	sq = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aEI = int32(*(*uint16)(unsafe.Add(a, uint32(sq)+1)))
	LG = 3
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = sq + LG
	aEJ = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aEJ - aEI<<(uint(LG)%32)
	aEK = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aEL = int32(*(*uint8)(unsafe.Add(a, uint32(sq)+3)))
	aa = aEK | aEL
	goto b
ml:
	aEF = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aEF - 8
	LF = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = LF + 1
	aEG = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aEH = int32(*(*uint8)(unsafe.Add(a, uint32(LF)+1)))
	aa = aEG | aEH
	goto b
mk:
	LD = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = LD + 8
	*(*int64)(unsafe.Add(a, uint32(LD))) = -523986010112
	LE = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = LE + 1
	aED = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aEE = int32(*(*uint8)(unsafe.Add(a, uint32(LE)+1)))
	aa = aED | aEE
	goto b
mj:
	LC = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = LC + 5
	aEB = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aEC = int32(*(*uint8)(unsafe.Add(a, uint32(LC)+5)))
	aa = aEB | aEC
	goto b
mi:
	Li = *(*int32)(unsafe.Add(a, uint32(b)+412))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+368))
	aEr = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+45)))
	if aEr&4 != 0 {
		goto DN
	}
	sp = Li
DO:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = sp + 6
	aEz = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aEA = int32(*(*uint8)(unsafe.Add(a, uint32(sp)+6)))
	aa = aEz | aEA
	goto b
mh:
	KY = *(*int32)(unsafe.Add(a, uint32(b)+412))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+368))
	aEh = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+45)))
	if aEh&4 != 0 {
		goto DP
	}
	r7 = KY
DQ:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = r7 + 5
	aEp = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aEq = int32(*(*uint8)(unsafe.Add(a, uint32(r7)+5)))
	aa = aEp | aEq
	goto b
pu:
	aDL = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if aDL&1 == 0 {
		cb = k5
		ry = rx
		goto eq
	}
	goto pv
pw:
	aDT = *(*int32)(unsafe.Add(a, uint32(b)+416))
	aDU = *(*int32)(unsafe.Add(a, uint32(aDT)))
	Ke = aDU & 2
	if Kb == 0 {
		goto DR
	}
	Kf = cb & -1048576
	Kg = *(*int32)(unsafe.Add(a, uint32(Kf)+32))
	aDV = *(*int32)(unsafe.Add(a, uint32(Kg)+12))
	if aDV != 4 {
		goto cF
	}
	Kh = Kf - -64
	aDW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Kh+int32(uint32(cb)>>6)&16380-256)))))
	Ki = int32(uint32(cb) >> 3)
	if int32(uint32(aDW)>>(uint(Ki)%32))&1 != 0 {
		goto cF
	}
	Kj = 1
	Kk = Ki&131071 + Kj
	aDX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Kh+int32(uint32(Kk)>>3)&32764-256)))))
	if int32(uint32(aDX)>>(uint(Kk)%32))&Kj != 0 {
		goto cF
	}
	rG = 0
DS:
	if Ke|base.B2i32(rG == 0) != 0 {
		rH = rG
		goto fW
	}
	m.StepsLeft = c - 1
	aD3 = Fn2483(m, d)
	a = m.M
	c = m.StepsLeft
	if aD3 == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	rH = 1
fW:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+368))
	aD4 = *(*int32)(unsafe.Add(a, uint32(cc)+44))
	KA = aD4 & 2048
	if KA == 0 {
		goto fX
	}
	aD5 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	KB = cc & -1048576
	KC = *(*int32)(unsafe.Add(a, uint32(KB)+32))
	aD6 = *(*int32)(unsafe.Add(a, uint32(KC)+12))
	if aD6 != 4 {
		goto cG
	}
	KD = KB - -64
	aD7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(KD+int32(uint32(cc)>>6)&16380-256)))))
	KE = int32(uint32(cc) >> 3)
	if int32(uint32(aD7)>>(uint(KE)%32))&1 != 0 {
		goto cG
	}
	KF = 1
	KG = KE&131071 + KF
	aD8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(KD+int32(uint32(KG)>>3)&32764-256)))))
	if int32(uint32(aD8)>>(uint(KG)%32))&KF != 0 {
		goto cG
	}
	rP = 0
fY:
	if Ke|base.B2i32(rP == 0) != 0 {
		goto fX
	}
	m.StepsLeft = c - 1
	aEg = Fn2484(m, d)
	a = m.M
	c = m.StepsLeft
	if aEg == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
fX:
	if rH|int32(uint32(KA)>>11) != 0 {
		aa = J9
		goto b
	}
	goto px
DR:
	rH = 0
	goto fW
cF:
	Kl = *(*int32)(unsafe.Add(a, uint32(Kg)+1324))
	hE = *(*int32)(unsafe.Add(a, uint32(Kl)+48))
	Km = int32(*(*uint8)(unsafe.Add(a, uint32(Kl)+40)))
	Kn = 32 - Km
	if hE != 0 {
		goto DT
	}
	Ko = 0
DU:
	rz = hE + Ko<<2
	Kp = -2
	Kq = cb * -480352335
	if uint32(Kq) <= 1 {
		goto DV
	}
	k6 = Kq & Kp
DW:
	rA = int32(uint32(k6) >> (uint(Km) % 32))
	rB = rz + rA<<3
	Kr = *(*int32)(unsafe.Add(a, uint32(hE+rA<<2)))
	if Kr == 0 {
		hF = rB
		goto bo
	}
	if k6 == Kr&-2 {
		goto DX
	}
DY:
	Ks = -1
	Kt = int32(int64(Ks<<(uint(Kn)%32)) ^ int64(Ks))
	rC = Kt & (rA + 1)
	Ku = rz + rC<<3
	Kv = *(*int32)(unsafe.Add(a, uint32(hE+rC<<2)))
	if Kv == 0 {
		hF = Ku
		goto bo
	}
	rD = Ku
	Kw = rC
	rE = 2
	Kx = Kv
DZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if k6 == Kx&-2 {
		goto D0
	}
D1:
	rF = (Kw + rE) & Kt
	Ky = rz + rF<<3
	Kz = *(*int32)(unsafe.Add(a, uint32(hE+rF<<2)))
	if Kz != 0 {
		rD = Ky
		Kw = rF
		rE = rE + 1
		Kx = Kz
		goto DZ
	}
	hF = Ky
bo:
	aD0 = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	aD1 = *(*int32)(unsafe.Add(a, uint32(aD0+16)))
	aD2 = *(*int32)(unsafe.Add(a, uint32(aD1)+4))
	rG = base.B2i32(aD2 != 0)
	goto DS
DT:
	Ko = int32(1) << (uint(Kn) % 32)
	goto DU
DV:
	k6 = Kp
	goto DW
DX:
	aDY = *(*int32)(unsafe.Add(a, uint32(rB)))
	if aDY == cb {
		hF = rB
		goto bo
	}
	goto DY
D0:
	aDZ = *(*int32)(unsafe.Add(a, uint32(rD)))
	if aDZ == cb {
		hF = rD
		goto bo
	}
	goto D1
cG:
	aD9 = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+45)))
	if aD9&8 == 0 {
		goto D2
	}
	KH = *(*int32)(unsafe.Add(a, uint32(cc)+52))
	if KH != 0 {
		goto D3
	}
	KI = 0
D4:
	KJ = *(*int32)(unsafe.Add(a, uint32(KC)+1324))
	hG = *(*int32)(unsafe.Add(a, uint32(KJ)+48))
	KK = int32(*(*uint8)(unsafe.Add(a, uint32(KJ)+40)))
	KL = 32 - KK
	if hG != 0 {
		goto D5
	}
	KM = 0
D6:
	rI = hG + KM<<2
	KN = -2
	KO = cc * -480352335
	if uint32(KO) <= 1 {
		goto D7
	}
	k7 = KO & KN
D8:
	rJ = int32(uint32(k7) >> (uint(KK) % 32))
	rK = rI + rJ<<3
	KP = *(*int32)(unsafe.Add(a, uint32(hG+rJ<<2)))
	if KP == 0 {
		hH = rK
		goto bp
	}
	if k7 == KP&-2 {
		goto D9
	}
Ea:
	KQ = -1
	KR = int32(int64(KQ<<(uint(KL)%32)) ^ int64(KQ))
	rL = KR & (rJ + 1)
	KS = rI + rL<<3
	KT = *(*int32)(unsafe.Add(a, uint32(hG+rL<<2)))
	if KT == 0 {
		hH = KS
		goto bp
	}
	rM = 2
	KU = rL
	rN = KS
	KV = KT
Eb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if k7 == KV&-2 {
		goto Ec
	}
Ed:
	rO = (rM + KU) & KR
	KW = rI + rO<<3
	KX = *(*int32)(unsafe.Add(a, uint32(hG+rO<<2)))
	if KX != 0 {
		rM = rM + 1
		KU = rO
		rN = KW
		KV = KX
		goto Eb
	}
	hH = KW
bp:
	aEd = *(*int32)(unsafe.Add(a, uint32(hH)+4))
	aEe = *(*int32)(unsafe.Add(a, uint32(aEd+16)))
	aEf = *(*int32)(unsafe.Add(a, uint32(aEe+(aD5-KI)<<2)+16))
	rP = base.B2i32(aEf != 0)
	goto fY
D2:
	rP = 0
	goto fY
D3:
	aEa = *(*int32)(unsafe.Add(a, uint32(KH)+8))
	KI = aEa + 33
	goto D4
D5:
	KM = int32(1) << (uint(KL) % 32)
	goto D6
D7:
	k7 = KN
	goto D8
D9:
	aEb = *(*int32)(unsafe.Add(a, uint32(rK)))
	if aEb == cc {
		hH = rK
		goto bp
	}
	goto Ea
Ec:
	aEc = *(*int32)(unsafe.Add(a, uint32(rN)))
	if aEc == cc {
		hH = rN
		goto bp
	}
	goto Ed
DP:
	aEi = *(*int32)(unsafe.Add(a, uint32(fD&-1048576)+32))
	KZ = *(*int32)(unsafe.Add(a, uint32(aEi)+1316))
	hI = *(*int32)(unsafe.Add(a, uint32(KZ)+24))
	K0 = int32(*(*uint8)(unsafe.Add(a, uint32(KZ)+16)))
	K1 = 32 - K0
	if hI != 0 {
		goto Ee
	}
	K2 = 0
Ef:
	K3 = 2
	rQ = hI + K2<<(uint(K3)%32)
	rR = fD * -480352335
	rS = int32(uint32(rR) >> (uint(K0) % 32))
	rT = rQ + rS<<3
	K4 = *(*int32)(unsafe.Add(a, uint32(hI+rS<<(uint(K3)%32))))
	if K4 == 0 {
		hJ = rT
		goto bq
	}
	if rR == K4&-2 {
		goto Eg
	}
Eh:
	K5 = -1
	K6 = int32(int64(K5<<(uint(K1)%32)) ^ int64(K5))
	rU = K6 & (rS + 1)
	K7 = rQ + rU<<3
	K8 = *(*int32)(unsafe.Add(a, uint32(hI+rU<<2)))
	if K8 == 0 {
		hJ = K7
		goto bq
	}
	K9 = rU
	rV = 2
	rW = K7
	La = K8
Ei:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if rR == La&-2 {
		goto Ej
	}
Ek:
	rX = (K9 + rV) & K6
	Lb = rQ + rX<<3
	Lc = *(*int32)(unsafe.Add(a, uint32(hI+rX<<2)))
	if Lc != 0 {
		K9 = rX
		rV = rV + 1
		rW = Lb
		La = Lc
		goto Ei
	}
	hJ = Lb
bq:
	Ld = *(*int32)(unsafe.Add(a, uint32(hJ)+4))
	Le = *(*int32)(unsafe.Add(a, uint32(fD)+52))
	if Le != 0 {
		goto El
	}
	Lf = 0
Em:
	k8 = KY - Lf
	rY = *(*int32)(unsafe.Add(a, uint32(Ld)))
	rZ = *(*int32)(unsafe.Add(a, uint32(Ld)+4))
	if rZ != 0 {
		goto En
	}
	k9 = rY
Eo:
	if k9 == rY+rZ<<4 {
		goto Ep
	}
	aEn = *(*int32)(unsafe.Add(a, uint32(k9)))
	if aEn == k8 {
		goto Eq
	}
	Lh = 0
Er:
	r6 = Lh
Es:
	bsw = *(*int64)(unsafe.Add(a, uint32(r6)+8))
	*(*int64)(unsafe.Add(a, uint32(r6)+8)) = bsw + 1
	aEo = *(*int32)(unsafe.Add(a, uint32(b)+412))
	r7 = aEo
	goto DQ
Ee:
	K2 = int32(1) << (uint(K1) % 32)
	goto Ef
Eg:
	aEj = *(*int32)(unsafe.Add(a, uint32(rT)))
	if aEj == fD {
		hJ = rT
		goto bq
	}
	goto Eh
Ej:
	aEk = *(*int32)(unsafe.Add(a, uint32(rW)))
	if aEk == fD {
		hJ = rW
		goto bq
	}
	goto Ek
El:
	aEl = *(*int32)(unsafe.Add(a, uint32(Le)+8))
	Lf = aEl + 33
	goto Em
En:
	r0 = rY
	r1 = rZ
Et:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r2 = int32(uint32(r1) >> 1)
	Lg = r0 + r2<<4
	r3 = *(*int32)(unsafe.Add(a, uint32(Lg)))
	aEm = base.B2i32(uint32(r3) < uint32(k8))
	if uint32(r3) < uint32(k8) {
		goto Eu
	}
	r4 = r0
Ev:
	if uint32(r3) < uint32(k8) {
		goto Ew
	}
	r5 = r2
Ex:
	if r5 != 0 {
		r0 = r4
		r1 = r5
		goto Et
	}
	k9 = r4
	goto Eo
Eu:
	r4 = Lg + 16
	goto Ev
Ew:
	r5 = r1 + (r2 ^ -1)
	goto Ex
Ep:
	r6 = 0
	goto Es
Eq:
	Lh = k9
	goto Er
DN:
	aEs = *(*int32)(unsafe.Add(a, uint32(fE&-1048576)+32))
	Lj = *(*int32)(unsafe.Add(a, uint32(aEs)+1316))
	hK = *(*int32)(unsafe.Add(a, uint32(Lj)+24))
	Lk = int32(*(*uint8)(unsafe.Add(a, uint32(Lj)+16)))
	Ll = 32 - Lk
	if hK != 0 {
		goto Ey
	}
	Lm = 0
Ez:
	Ln = 2
	r8 = hK + Lm<<(uint(Ln)%32)
	r9 = fE * -480352335
	sa = int32(uint32(r9) >> (uint(Lk) % 32))
	sb = r8 + sa<<3
	Lo = *(*int32)(unsafe.Add(a, uint32(hK+sa<<(uint(Ln)%32))))
	if Lo == 0 {
		hL = sb
		goto br
	}
	if r9 == Lo&-2 {
		goto EA
	}
EB:
	Lp = -1
	Lq = int32(int64(Lp<<(uint(Ll)%32)) ^ int64(Lp))
	sc = Lq & (sa + 1)
	Lr = r8 + sc<<3
	Ls = *(*int32)(unsafe.Add(a, uint32(hK+sc<<2)))
	if Ls == 0 {
		hL = Lr
		goto br
	}
	Lt = sc
	sd = 2
	se = Lr
	Lu = Ls
EC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if r9 == Lu&-2 {
		goto ED
	}
EE:
	sf = (Lt + sd) & Lq
	Lv = r8 + sf<<3
	Lw = *(*int32)(unsafe.Add(a, uint32(hK+sf<<2)))
	if Lw != 0 {
		Lt = sf
		sd = sd + 1
		se = Lv
		Lu = Lw
		goto EC
	}
	hL = Lv
br:
	Lx = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	Ly = *(*int32)(unsafe.Add(a, uint32(fE)+52))
	if Ly != 0 {
		goto EF
	}
	Lz = 0
EG:
	la = Li - Lz
	sg = *(*int32)(unsafe.Add(a, uint32(Lx)))
	sh = *(*int32)(unsafe.Add(a, uint32(Lx)+4))
	if sh != 0 {
		goto EH
	}
	lb = sg
EI:
	if lb == sg+sh<<4 {
		goto EJ
	}
	aEx = *(*int32)(unsafe.Add(a, uint32(lb)))
	if aEx == la {
		goto EK
	}
	LB = 0
EL:
	so = LB
EM:
	bsx = *(*int64)(unsafe.Add(a, uint32(so)+8))
	*(*int64)(unsafe.Add(a, uint32(so)+8)) = bsx + 1
	aEy = *(*int32)(unsafe.Add(a, uint32(b)+412))
	sp = aEy
	goto DO
Ey:
	Lm = int32(1) << (uint(Ll) % 32)
	goto Ez
EA:
	aEt = *(*int32)(unsafe.Add(a, uint32(sb)))
	if aEt == fE {
		hL = sb
		goto br
	}
	goto EB
ED:
	aEu = *(*int32)(unsafe.Add(a, uint32(se)))
	if aEu == fE {
		hL = se
		goto br
	}
	goto EE
EF:
	aEv = *(*int32)(unsafe.Add(a, uint32(Ly)+8))
	Lz = aEv + 33
	goto EG
EH:
	si = sg
	sj = sh
EN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	sk = int32(uint32(sj) >> 1)
	LA = si + sk<<4
	sl = *(*int32)(unsafe.Add(a, uint32(LA)))
	aEw = base.B2i32(uint32(sl) < uint32(la))
	if uint32(sl) < uint32(la) {
		goto EO
	}
	sm = si
EP:
	if uint32(sl) < uint32(la) {
		goto EQ
	}
	sn = sk
ER:
	if sn != 0 {
		si = sm
		sj = sn
		goto EN
	}
	lb = sm
	goto EI
EO:
	sm = LA + 16
	goto EP
EQ:
	sn = sj + (sk ^ -1)
	goto ER
EJ:
	so = 0
	goto EM
EK:
	LB = lb
	goto EL
DL:
	*(*int64)(unsafe.Add(a, uint32(st)+16)) = -523986010112
	goto DM
DH:
	sv = LP
	goto DI
DJ:
	LQ = sv
	goto DK
DD:
	*(*int64)(unsafe.Add(a, uint32(sy))) = -523986010112
	goto DG
DE:
	aFo = *(*int32)(unsafe.Add(a, uint32(lc)+4))
	aFp = *(*int32)(unsafe.Add(a, uint32(aFo)+68))
	aFq = *(*int32)(unsafe.Add(a, uint32(q3)))
	if aFp != aFq {
		goto az
	}
	goto DF
DC:
	ao6 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao6
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ao6
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
DB:
	eR = d
	eS = b
	eT = e
	eU = 1
	eV = f
	eW = o
	eX = g
	eY = s
	eZ = t
	e0 = i
	e1 = k
	e2 = j
	e3 = l
	e4 = n
	e5 = sB
	e6 = h
	e7 = y
	e8 = p
	e9 = u
	fa = v
	fb = q
	fc = r
	fd = w
	fs = x
	goto r
y:
	Mv = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Mv + 5
	aGe = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aGf = int32(*(*uint8)(unsafe.Add(a, uint32(Mv)+5)))
	aa = aGe | aGf
	goto b
DA:
	if ao8 == -515396075520 {
		goto ES
	}
	if bV&-17179869184 == -532575944704 {
		goto ET
	}
	if uint64(bV) <= 18446743528248705023 {
		goto EU
	}
	ao9 = int64(uint64(bV+498216206336) >> 32)
	if uint64(ao9) <= 3 {
		goto EV
	}
	goto H
ES:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = db
	if base.I32_wrap_i64(bV) == 0 {
		goto Y
	}
	goto y
ET:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = db
	goto Y
EU:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = db
	aux = base.F64_reinterpret_i64(bV)
	auy = float64(0)
	if base.F64_gt(aux, auy)|base.F64_lt(aux, auy) == 0 {
		goto Y
	}
	goto y
EW:
	aF8 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bV))+4))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = db
	if aF8 != 0 {
		goto y
	}
	goto Y
EX:
	hN = base.I32_wrap_i64(bV)
	sF = *(*int32)(unsafe.Add(a, uint32(hN)))
	aFJ = int32(*(*uint8)(unsafe.Add(a, uint32(sF)+4)))
	if aFJ&48 != 0 {
		sI = sF
		sJ = sE
		goto fZ
	}
	aFK = *(*int32)(unsafe.Add(a, uint32(hN)+8))
	aFL = *(*int32)(unsafe.Add(a, uint32(aFK)+4))
	if aFL != 25437567 {
		sI = sF
		sJ = sE
		goto fZ
	}
	Mj = *(*int32)(unsafe.Add(a, uint32(hN)))
	aFM = int32(*(*uint8)(unsafe.Add(a, uint32(Mj)+4)))
	if aFM&48 != 0 {
		ld = hN
		goto cH
	}
	fF = hN
	Mk = Mj
EY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aFN = *(*int32)(unsafe.Add(a, uint32(fF)+8))
	aFO = *(*int32)(unsafe.Add(a, uint32(aFN)+4))
	if aFO != 25437567 {
		ld = fF
		goto cH
	}
	aFP = *(*int32)(unsafe.Add(a, uint32(fF&-1048576)+4))
	aFQ = *(*int32)(unsafe.Add(a, uint32(aFP)+672))
	aFR = *(*int32)(unsafe.Add(a, uint32(Mk)))
	aFS = *(*int32)(unsafe.Add(a, uint32(aFR)))
	if aFQ == aFS {
		ld = fF
		goto cH
	}
	bn = *(*int32)(unsafe.Add(a, uint32(fF+16)))
	if bn == 0 {
		goto Z
	}
	sG = bn & -1048576
	aFT = *(*int32)(unsafe.Add(a, uint32(sG)))
	if aFT != 0 {
		goto Z
	}
	Ml = sG - -64
	aFU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Ml+int32(uint32(bn)>>6)&16380-256)))))
	Mm = int32(uint32(bn) >> 3)
	if int32(uint32(aFU)>>(uint(Mm)%32))&1 != 0 {
		goto Z
	}
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+32))
	aFV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(sH)+8))))
	if aFV != 0 {
		goto EZ
	}
	aFZ = *(*int32)(unsafe.Add(a, uint32(sH)+12))
	if aFZ == 1 {
		goto Z
	}
	Mq = 1
	Mr = Mm&131071 + Mq
	aF0 = 0
	aF1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Ml+int32(uint32(Mr)>>3)&32764-256)))))
	if int32(uint32(aF1)>>(uint(Mr)%32))&Mq == aF0 {
		goto Z
	}
	m.StepsLeft = c - 1
	Fn3593(m, bn)
	a = m.M
	c = m.StepsLeft
Z:
	Ms = *(*int32)(unsafe.Add(a, uint32(bn)))
	aF2 = int32(*(*uint8)(unsafe.Add(a, uint32(Ms)+4)))
	if aF2&48 == 0 {
		fF = bn
		Mk = Ms
		goto EY
	}
	ld = bn
cH:
	aF3 = *(*int32)(unsafe.Add(a, uint32(ld)))
	aF4 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	sI = aF3
	sJ = aF4
fZ:
	aF5 = *(*int32)(unsafe.Add(a, uint32(sI)))
	aF6 = *(*int32)(unsafe.Add(a, uint32(aF5)))
	aF7 = *(*int32)(unsafe.Add(a, uint32(aF6)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = sJ - 8
	if aF7&64 != 0 {
		goto Y
	}
	goto y
EV:
	switch base.I32_wrap_i64(ao9) - 1 {
	case 0:
		goto EW
	case 1:
	case 2:
		goto E0
	default:
		goto EX
	}
	aFI = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bV))+4))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = db
	if aFI == 0 {
		goto Y
	}
	goto y
E0:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = db
	goto y
EZ:
	aFW = *(*int32)(unsafe.Add(a, uint32(sH)+4))
	Mn = 7
	Mo = bn & Mn
	if Mo == Mn {
		goto E1
	}
	Mp = Mo
E2:
	m.StepsLeft = c - 1
	Fn3508(m, aFW, bn&-8, Mp)
	a = m.M
	c = m.StepsLeft
	goto Z
E1:
	aFX = int32(*(*uint8)(unsafe.Add(a, uint32(bn&-4096)+4)))
	aFY = *(*int32)(unsafe.Add(a, uint32(aFX<<2)+uint32(_consts[3])))
	Mp = aFY
	goto E2
x:
	MI = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = MI + 5
	aGM = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aGN = int32(*(*uint8)(unsafe.Add(a, uint32(MI)+5)))
	aa = aGM | aGN
	goto b
Dz:
	if apa == -515396075520 {
		goto E3
	}
	if bW&-17179869184 == -532575944704 {
		goto E4
	}
	if uint64(bW) <= 18446743528248705023 {
		goto E5
	}
	apb = int64(uint64(bW+498216206336) >> 32)
	if uint64(apb) <= 3 {
		goto E6
	}
	goto H
E3:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dc
	if base.I32_wrap_i64(bW) != 0 {
		goto X
	}
	goto x
E4:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dc
	goto x
E5:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dc
	auz = base.F64_reinterpret_i64(bW)
	auA = float64(0)
	if base.F64_gt(auz, auA)|base.F64_lt(auz, auA) != 0 {
		goto X
	}
	goto x
E7:
	aGG = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bW))+4))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dc
	if aGG == 0 {
		goto x
	}
	goto X
E8:
	hO = base.I32_wrap_i64(bW)
	sN = *(*int32)(unsafe.Add(a, uint32(hO)))
	aGh = int32(*(*uint8)(unsafe.Add(a, uint32(sN)+4)))
	if aGh&48 != 0 {
		sQ = sN
		sR = sM
		goto f0
	}
	aGi = *(*int32)(unsafe.Add(a, uint32(hO)+8))
	aGj = *(*int32)(unsafe.Add(a, uint32(aGi)+4))
	if aGj != 25437567 {
		sQ = sN
		sR = sM
		goto f0
	}
	Mw = *(*int32)(unsafe.Add(a, uint32(hO)))
	aGk = int32(*(*uint8)(unsafe.Add(a, uint32(Mw)+4)))
	if aGk&48 != 0 {
		le = hO
		goto cI
	}
	fG = hO
	Mx = Mw
E9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aGl = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	aGm = *(*int32)(unsafe.Add(a, uint32(aGl)+4))
	if aGm != 25437567 {
		le = fG
		goto cI
	}
	aGn = *(*int32)(unsafe.Add(a, uint32(fG&-1048576)+4))
	aGo = *(*int32)(unsafe.Add(a, uint32(aGn)+672))
	aGp = *(*int32)(unsafe.Add(a, uint32(Mx)))
	aGq = *(*int32)(unsafe.Add(a, uint32(aGp)))
	if aGo == aGq {
		le = fG
		goto cI
	}
	bo = *(*int32)(unsafe.Add(a, uint32(fG+16)))
	if bo == 0 {
		goto aa
	}
	sO = bo & -1048576
	aGr = *(*int32)(unsafe.Add(a, uint32(sO)))
	if aGr != 0 {
		goto aa
	}
	My = sO - -64
	aGs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(My+int32(uint32(bo)>>6)&16380-256)))))
	Mz = int32(uint32(bo) >> 3)
	if int32(uint32(aGs)>>(uint(Mz)%32))&1 != 0 {
		goto aa
	}
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+32))
	aGt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(sP)+8))))
	if aGt != 0 {
		goto Fa
	}
	aGx = *(*int32)(unsafe.Add(a, uint32(sP)+12))
	if aGx == 1 {
		goto aa
	}
	MD = 1
	ME = Mz&131071 + MD
	aGy = 0
	aGz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(My+int32(uint32(ME)>>3)&32764-256)))))
	if int32(uint32(aGz)>>(uint(ME)%32))&MD == aGy {
		goto aa
	}
	m.StepsLeft = c - 1
	Fn3593(m, bo)
	a = m.M
	c = m.StepsLeft
aa:
	MF = *(*int32)(unsafe.Add(a, uint32(bo)))
	aGA = int32(*(*uint8)(unsafe.Add(a, uint32(MF)+4)))
	if aGA&48 == 0 {
		fG = bo
		Mx = MF
		goto E9
	}
	le = bo
cI:
	aGB = *(*int32)(unsafe.Add(a, uint32(le)))
	aGC = *(*int32)(unsafe.Add(a, uint32(b)+408))
	sQ = aGB
	sR = aGC
f0:
	aGD = *(*int32)(unsafe.Add(a, uint32(sQ)))
	aGE = *(*int32)(unsafe.Add(a, uint32(aGD)))
	aGF = *(*int32)(unsafe.Add(a, uint32(aGE)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = sR - 8
	if aGF&64 == 0 {
		goto X
	}
	goto x
E6:
	switch base.I32_wrap_i64(apb) - 1 {
	case 0:
		goto E7
	case 1:
	case 2:
		goto Fb
	default:
		goto E8
	}
	aGg = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bW))+4))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dc
	if aGg != 0 {
		goto X
	}
	goto x
Fb:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dc
	goto X
Fa:
	aGu = *(*int32)(unsafe.Add(a, uint32(sP)+4))
	MA = 7
	MB = bo & MA
	if MB == MA {
		goto Fc
	}
	MC = MB
Fd:
	m.StepsLeft = c - 1
	Fn3508(m, aGu, bo&-8, MC)
	a = m.M
	c = m.StepsLeft
	goto aa
Fc:
	aGv = int32(*(*uint8)(unsafe.Add(a, uint32(bo&-4096)+4)))
	aGw = *(*int32)(unsafe.Add(a, uint32(aGv<<2)+uint32(_consts[3])))
	MC = aGw
	goto Fd
w:
	MV = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = MV + 5
	aHi = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aHj = int32(*(*uint8)(unsafe.Add(a, uint32(MV)+5)))
	aa = aHi | aHj
	goto b
Dy:
	if apc == -515396075520 {
		goto Fe
	}
	if bX&-17179869184 == -532575944704 {
		goto w
	}
	if uint64(bX) <= 18446743528248705023 {
		goto Ff
	}
	apd = int64(uint64(bX+498216206336) >> 32)
	if uint64(apd) <= 3 {
		goto Fg
	}
	goto H
Fe:
	if base.I32_wrap_i64(bX) != 0 {
		goto W
	}
	goto w
Ff:
	auB = base.F64_reinterpret_i64(bX)
	auC = float64(0)
	if base.F64_gt(auB, auC)|base.F64_lt(auB, auC) != 0 {
		goto W
	}
	goto w
Fh:
	aHe = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bX))+4))
	if aHe == 0 {
		goto w
	}
	goto W
Fi:
	hP = base.I32_wrap_i64(bX)
	sU = *(*int32)(unsafe.Add(a, uint32(hP)))
	aGQ = int32(*(*uint8)(unsafe.Add(a, uint32(sU)+4)))
	if aGQ&48 != 0 {
		sX = sU
		goto f1
	}
	aGR = *(*int32)(unsafe.Add(a, uint32(hP)+8))
	aGS = *(*int32)(unsafe.Add(a, uint32(aGR)+4))
	if aGS != 25437567 {
		sX = sU
		goto f1
	}
	MJ = *(*int32)(unsafe.Add(a, uint32(hP)))
	aGT = int32(*(*uint8)(unsafe.Add(a, uint32(MJ)+4)))
	if aGT&48 != 0 {
		lf = hP
		goto cJ
	}
	fH = hP
	MK = MJ
Fj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aGU = *(*int32)(unsafe.Add(a, uint32(fH)+8))
	aGV = *(*int32)(unsafe.Add(a, uint32(aGU)+4))
	if aGV != 25437567 {
		lf = fH
		goto cJ
	}
	aGW = *(*int32)(unsafe.Add(a, uint32(fH&-1048576)+4))
	aGX = *(*int32)(unsafe.Add(a, uint32(aGW)+672))
	aGY = *(*int32)(unsafe.Add(a, uint32(MK)))
	aGZ = *(*int32)(unsafe.Add(a, uint32(aGY)))
	if aGX == aGZ {
		lf = fH
		goto cJ
	}
	bp = *(*int32)(unsafe.Add(a, uint32(fH+16)))
	if bp == 0 {
		goto ab
	}
	sV = bp & -1048576
	aG0 = *(*int32)(unsafe.Add(a, uint32(sV)))
	if aG0 != 0 {
		goto ab
	}
	ML = sV - -64
	aG1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ML+int32(uint32(bp)>>6)&16380-256)))))
	MM = int32(uint32(bp) >> 3)
	if int32(uint32(aG1)>>(uint(MM)%32))&1 != 0 {
		goto ab
	}
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+32))
	aG2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(sW)+8))))
	if aG2 != 0 {
		goto Fk
	}
	aG6 = *(*int32)(unsafe.Add(a, uint32(sW)+12))
	if aG6 == 1 {
		goto ab
	}
	MQ = 1
	MR = MM&131071 + MQ
	aG7 = 0
	aG8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ML+int32(uint32(MR)>>3)&32764-256)))))
	if int32(uint32(aG8)>>(uint(MR)%32))&MQ == aG7 {
		goto ab
	}
	m.StepsLeft = c - 1
	Fn3593(m, bp)
	a = m.M
	c = m.StepsLeft
ab:
	MS = *(*int32)(unsafe.Add(a, uint32(bp)))
	aG9 = int32(*(*uint8)(unsafe.Add(a, uint32(MS)+4)))
	if aG9&48 == 0 {
		fH = bp
		MK = MS
		goto Fj
	}
	lf = bp
cJ:
	aHa = *(*int32)(unsafe.Add(a, uint32(lf)))
	sX = aHa
f1:
	aHb = *(*int32)(unsafe.Add(a, uint32(sX)))
	aHc = *(*int32)(unsafe.Add(a, uint32(aHb)))
	aHd = int32(*(*uint8)(unsafe.Add(a, uint32(aHc)+4)))
	if aHd&64 == 0 {
		goto W
	}
	goto w
Fg:
	switch base.I32_wrap_i64(apd) - 1 {
	case 0:
		goto Fh
	case 1:
	case 2:
		goto W
	default:
		goto Fi
	}
	aGP = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bX))+4))
	if aGP != 0 {
		goto W
	}
	goto w
Fk:
	aG3 = *(*int32)(unsafe.Add(a, uint32(sW)+4))
	MN = 7
	MO = bp & MN
	if MO == MN {
		goto Fl
	}
	MP = MO
Fm:
	m.StepsLeft = c - 1
	Fn3508(m, aG3, bp&-8, MP)
	a = m.M
	c = m.StepsLeft
	goto ab
Fl:
	aG4 = int32(*(*uint8)(unsafe.Add(a, uint32(bp&-4096)+4)))
	aG5 = *(*int32)(unsafe.Add(a, uint32(aG4<<2)+uint32(_consts[3])))
	MP = aG5
	goto Fm
Dx:
	aHl = *(*int32)(unsafe.Add(a, uint32(lg)+1))
	MW = lg + aHl
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = MW
	aHm = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aHn = int32(*(*uint8)(unsafe.Add(a, uint32(MW))))
	aa = aHm | aHn
	goto b
v:
	M9 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = M9 + 5
	aHU = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aHV = int32(*(*uint8)(unsafe.Add(a, uint32(M9)+5)))
	aa = aHU | aHV
	goto b
Dw:
	if ape == -515396075520 {
		goto Fn
	}
	if bY&-17179869184 == -532575944704 {
		goto V
	}
	if uint64(bY) <= 18446743528248705023 {
		goto Fo
	}
	apf = int64(uint64(bY+498216206336) >> 32)
	if uint64(apf) <= 3 {
		goto Fp
	}
	goto H
Fn:
	if base.I32_wrap_i64(bY) == 0 {
		goto V
	}
	goto v
Fo:
	auD = base.F64_reinterpret_i64(bY)
	auE = float64(0)
	if base.F64_gt(auD, auE)|base.F64_lt(auD, auE) == 0 {
		goto V
	}
	goto v
Fq:
	aHQ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bY))+4))
	if aHQ != 0 {
		goto v
	}
	goto V
Fr:
	hQ = base.I32_wrap_i64(bY)
	sY = *(*int32)(unsafe.Add(a, uint32(hQ)))
	aHs = int32(*(*uint8)(unsafe.Add(a, uint32(sY)+4)))
	if aHs&48 != 0 {
		s1 = sY
		goto f2
	}
	aHt = *(*int32)(unsafe.Add(a, uint32(hQ)+8))
	aHu = *(*int32)(unsafe.Add(a, uint32(aHt)+4))
	if aHu != 25437567 {
		s1 = sY
		goto f2
	}
	MX = *(*int32)(unsafe.Add(a, uint32(hQ)))
	aHv = int32(*(*uint8)(unsafe.Add(a, uint32(MX)+4)))
	if aHv&48 != 0 {
		lh = hQ
		goto cK
	}
	fI = hQ
	MY = MX
Fs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aHw = *(*int32)(unsafe.Add(a, uint32(fI)+8))
	aHx = *(*int32)(unsafe.Add(a, uint32(aHw)+4))
	if aHx != 25437567 {
		lh = fI
		goto cK
	}
	aHy = *(*int32)(unsafe.Add(a, uint32(fI&-1048576)+4))
	aHz = *(*int32)(unsafe.Add(a, uint32(aHy)+672))
	aHA = *(*int32)(unsafe.Add(a, uint32(MY)))
	aHB = *(*int32)(unsafe.Add(a, uint32(aHA)))
	if aHz == aHB {
		lh = fI
		goto cK
	}
	bq = *(*int32)(unsafe.Add(a, uint32(fI+16)))
	if bq == 0 {
		goto ac
	}
	sZ = bq & -1048576
	aHC = *(*int32)(unsafe.Add(a, uint32(sZ)))
	if aHC != 0 {
		goto ac
	}
	MZ = sZ - -64
	aHD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(MZ+int32(uint32(bq)>>6)&16380-256)))))
	M0 = int32(uint32(bq) >> 3)
	if int32(uint32(aHD)>>(uint(M0)%32))&1 != 0 {
		goto ac
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+32))
	aHE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s0)+8))))
	if aHE != 0 {
		goto Ft
	}
	aHI = *(*int32)(unsafe.Add(a, uint32(s0)+12))
	if aHI == 1 {
		goto ac
	}
	M4 = 1
	M5 = M0&131071 + M4
	aHJ = 0
	aHK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(MZ+int32(uint32(M5)>>3)&32764-256)))))
	if int32(uint32(aHK)>>(uint(M5)%32))&M4 == aHJ {
		goto ac
	}
	m.StepsLeft = c - 1
	Fn3593(m, bq)
	a = m.M
	c = m.StepsLeft
ac:
	M6 = *(*int32)(unsafe.Add(a, uint32(bq)))
	aHL = int32(*(*uint8)(unsafe.Add(a, uint32(M6)+4)))
	if aHL&48 == 0 {
		fI = bq
		MY = M6
		goto Fs
	}
	lh = bq
cK:
	aHM = *(*int32)(unsafe.Add(a, uint32(lh)))
	s1 = aHM
f2:
	aHN = *(*int32)(unsafe.Add(a, uint32(s1)))
	aHO = *(*int32)(unsafe.Add(a, uint32(aHN)))
	aHP = int32(*(*uint8)(unsafe.Add(a, uint32(aHO)+4)))
	if aHP&64 != 0 {
		goto V
	}
	goto v
Fp:
	switch base.I32_wrap_i64(apf) - 1 {
	case 0:
		goto Fq
	case 1:
	case 2:
		goto v
	default:
		goto Fr
	}
	aHr = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bY))+4))
	if aHr == 0 {
		goto V
	}
	goto v
Ft:
	aHF = *(*int32)(unsafe.Add(a, uint32(s0)+4))
	M1 = 7
	M2 = bq & M1
	if M2 == M1 {
		goto Fu
	}
	M3 = M2
Fv:
	m.StepsLeft = c - 1
	Fn3508(m, aHF, bq&-8, M3)
	a = m.M
	c = m.StepsLeft
	goto ac
Fu:
	aHG = int32(*(*uint8)(unsafe.Add(a, uint32(bq&-4096)+4)))
	aHH = *(*int32)(unsafe.Add(a, uint32(aHG<<2)+uint32(_consts[3])))
	M3 = aHH
	goto Fv
Dg:
	Na = s2 - 16
	aHW = m.G0
	d6 = aHW - 32
	m.G0 = d6
	bsJ = int64(*(*uint32)(unsafe.Add(a, uint32(Na)+4)))
	aph = -489626271744
	ow = *(*int64)(unsafe.Add(a, uint32(s3)))
	if base.B2i32(bsJ<<32 != aph)|base.B2i32(ow&-4294967296 != aph) == 0 {
		goto Fw
	}
	if 18446743528248705024 <= uint64(ow) {
		goto Fx
	}
	Nb = 0
Fy:
	switch Nb {
	case 0, 2:
		cd = 8463970
		goto h
	default:
	case 4:
		goto Fz
	case 6:
		goto FA
	case 8:
		goto FB
	case 10:
		goto FC
	case 12:
		goto FD
	case 13:
		goto FE
	case 14:
		goto FF
	case 15:
		goto FG
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
FH:
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
cL:
	m.G0 = d6 + 32
	goto FH
Fw:
	m.StepsLeft = c - 1
	s4 = Fn5169(m, d, Na)
	a = m.M
	c = m.StepsLeft
	if s4 == 0 {
		goto cL
	}
	m.StepsLeft = c - 1
	s5 = Fn5169(m, d, s3)
	a = m.M
	c = m.StepsLeft
	if s5 != 0 {
		goto FI
	}
FJ:
	m.StepsLeft = c - 1
	Fn1062(m, s4)
	a = m.M
	c = m.StepsLeft
	goto cL
FI:
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = s5
	*(*int32)(unsafe.Add(a, uint32(d6))) = s4
	m.StepsLeft = c - 1
	Fn1071(m, d, 97, d6)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, s5)
	a = m.M
	c = m.StepsLeft
	goto FJ
h:
	*(*int32)(unsafe.Add(a, uint32(d6)+16)) = cd
	m.StepsLeft = c - 1
	Fn1069(m, d, 96, d6+16)
	a = m.M
	c = m.StepsLeft
	goto cL
FB:
	cd = 8477382
	goto h
FC:
	cd = 8534366
	goto h
FD:
	aHX = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ow))))
	aHY = *(*int32)(unsafe.Add(a, uint32(aHX)))
	aHZ = *(*int32)(unsafe.Add(a, uint32(aHY)))
	aH0 = *(*int32)(unsafe.Add(a, uint32(aHZ)))
	cd = aH0
	goto h
FE:
	cd = 8411591
	goto h
FG:
	cd = 8479425
	goto h
FF:
	cd = 8493787
	goto h
Fz:
	cd = 8480040
	goto h
FA:
	cd = 8529440
	goto h
Fx:
	Nb = base.I32_wrap_i64(int64(uint64(ow)>>32)) & 15
	goto Fy
Du:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = tk - 8
	bsL = int64(*(*uint8)(unsafe.Add(a, uint32(b)+279)))
	*(*int64)(unsafe.Add(a, uint32(tk-16))) = bsL | -515396075520
	NF = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = NF + 1
	aIz = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aIA = int32(*(*uint8)(unsafe.Add(a, uint32(NF)+1)))
	aa = aIz | aIA
	goto b
Dv:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = hS + 6
	aIx = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aIy = int32(*(*uint8)(unsafe.Add(a, uint32(hS)+6)))
	aa = aIx | aIy
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 2
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
Di:
	hR = base.I32_wrap_i64(ox) | 4
	goto bn
cD:
	m.StepsLeft = c - 1
	aIj = Fn6727(m, d, s6, g)
	a = m.M
	c = m.StepsLeft
	if aIj != 0 {
		goto fR
	}
	goto ay
FK:
	Ny = base.I32_wrap_i64(ox)
	if Ny < 0 {
		goto cD
	}
	Nz = 1
	hR = Ny<<(uint(Nz)%32) | Nz
	goto bn
Dh:
	if jM == -541165879296 {
		goto FK
	}
	if jM != -498216206336 {
		goto cD
	}
	s7 = 0
	aH1 = m.G0
	bC = aH1 - 16
	m.G0 = bC
	bsK = *(*int64)(unsafe.Add(a, uint32(s6)))
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = bsK
	*(*int32)(unsafe.Add(a, uint32(bC))) = d + 52
	aH2 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aH2
	Nc = bC + 8
	m.StepsLeft = c - 1
	aH3 = Fn6869(m, d, 3, Nc)
	a = m.M
	c = m.StepsLeft
	if aH3 == s7 {
		fL = s7
		goto aA
	}
	oy = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	Ek = oy & -4294967296
	if Ek != -541165879296 {
		goto FL
	}
	Nn = base.I32_wrap_i64(oy)
	if Nn < 0 {
		goto f3
	}
	te = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Nn<<(uint(te)%32) | te
	fL = te
aA:
	aIb = *(*int32)(unsafe.Add(a, uint32(bC)))
	aIc = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	*(*int32)(unsafe.Add(a, uint32(aIb))) = aIc
	m.G0 = bC + 16
	if fL != 0 {
		goto fR
	}
	goto ay
f3:
	m.StepsLeft = c - 1
	aIa = Fn6727(m, d, Nc, g)
	a = m.M
	c = m.StepsLeft
	fL = aIa
	goto aA
FM:
	*(*int32)(unsafe.Add(a, uint32(g))) = base.I32_wrap_i64(oy) | 4
	fL = 1
	goto aA
FL:
	if Ek == -485331304448 {
		goto FM
	}
	if Ek != -489626271744 {
		goto f3
	}
	s8 = base.I32_wrap_i64(oy)
	Nd = *(*int32)(unsafe.Add(a, uint32(s8)))
	if Nd&8 == 0 {
		goto FN
	}
	fJ = Nd
	fK = s8
FO:
	if fJ&512 == 0 {
		td = fK
		goto f4
	}
	if fJ&2048 != 0 {
		goto FP
	}
	aH5 = *(*int32)(unsafe.Add(a, uint32(fK)+8))
	if fJ&64 != 0 {
		goto FQ
	}
	d7 = aH5
FR:
	li = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	if fJ&1024 != 0 {
		goto FS
	}
	aH8 = int32(*(*uint16)(unsafe.Add(a, uint32(d7))))
	Ni = (aH8 + 208) & 255
	if uint32(li) < 2 {
		lj = Ni
		goto cM
	}
	Nj = Ni
	tb = d7 + 2
FT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aH9 = int32(*(*uint16)(unsafe.Add(a, uint32(tb))))
	Nk = Nj*10 + (aH9+208)&255
	Nl = tb + 2
	if uint32(Nl) < uint32(d7+li<<1) {
		Nj = Nk
		tb = Nl
		goto FT
	}
	tc = Nk
FU:
	if tc < 0 {
		td = fK
		goto f4
	}
	lj = tc
cM:
	Nm = 1
	td = lj<<(uint(Nm)%32) | Nm
f4:
	*(*int32)(unsafe.Add(a, uint32(g))) = td
	fL = 1
	goto aA
FN:
	m.StepsLeft = c - 1
	s9 = Fn6706(m, d, s8)
	a = m.M
	c = m.StepsLeft
	if s9 == 0 {
		fL = s7
		goto aA
	}
	aH4 = *(*int32)(unsafe.Add(a, uint32(s9)))
	fJ = aH4
	fK = s9
	goto FO
FP:
	lj = int32(uint32(fJ) >> 16)
	goto cM
FQ:
	d7 = fK + 8
	goto FR
FS:
	aH6 = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	Ne = (aH6 - 48) & 255
	if uint32(li) < 2 {
		lj = Ne
		goto cM
	}
	Nf = Ne
	ta = d7 + 1
FV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aH7 = int32(*(*uint8)(unsafe.Add(a, uint32(ta))))
	Ng = Nf*10 + (aH7-48)&255
	Nh = ta + 1
	if uint32(Nh) < uint32(d7+li) {
		Nf = Ng
		ta = Nh
		goto FV
	}
	tc = Ng
	goto FU
Dj:
	m.StepsLeft = c - 1
	tg = Fn6706(m, d, tf)
	a = m.M
	c = m.StepsLeft
	if tg == 0 {
		goto ay
	}
	aId = *(*int32)(unsafe.Add(a, uint32(tg)))
	fM = aId
	fN = tg
	goto Dk
Dl:
	ll = int32(uint32(fM) >> 16)
	goto cE
Dm:
	d8 = fN + 8
	goto Dn
Do:
	aIf = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	Np = (aIf - 48) & 255
	if uint32(lk) < 2 {
		ll = Np
		goto cE
	}
	Nq = Np
	th = d8 + 1
FW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aIg = int32(*(*uint8)(unsafe.Add(a, uint32(th))))
	Nr = Nq*10 + (aIg-48)&255
	Ns = th + 1
	if uint32(Ns) < uint32(d8+lk) {
		Nq = Nr
		th = Ns
		goto FW
	}
	tj = Nr
	goto Dq
FX:
	m.StepsLeft = c - 1
	aIp = m.T0[NB].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, f, g, b+279)
	a = m.M
	c = m.StepsLeft
	if aIp == 0 {
		goto ay
	}
	goto Dt
Dr:
	NB = *(*int32)(unsafe.Add(a, uint32(NA)+8))
	if NB != 0 {
		goto FX
	}
	goto Ds
Dd:
	aIK = *(*int32)(unsafe.Add(a, uint32(d)+112))
	NO = *(*int32)(unsafe.Add(a, uint32(aIK)+356))
	if NO == 0 {
		goto cC
	}
	m.StepsLeft = c - 1
	aIL = m.T0[NO].(func(*base.Module, int32, int32) int32)(m, d, hT)
	a = m.M
	c = m.StepsLeft
	if aIL == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto cC
De:
	bsN = int64(*(*uint32)(unsafe.Add(a, uint32(hT)+4)))
	if bsN<<32 == -498216206336 {
		goto cC
	}
	aIF = m.G0
	d9 = aIF - 32
	m.G0 = d9
	bsO = int64(*(*uint32)(unsafe.Add(a, uint32(tn)+4)))
	api = -489626271744
	oz = *(*int64)(unsafe.Add(a, uint32(hT)))
	if base.B2i32(bsO<<32 != api)|base.B2i32(oz&-4294967296 != api) == 0 {
		goto FY
	}
	if 18446743528248705024 <= uint64(oz) {
		goto FZ
	}
	NN = 0
F0:
	switch NN {
	case 0, 2:
		ce = 8463970
		goto i
	default:
	case 4:
		goto F1
	case 6:
		goto F2
	case 8:
		goto F3
	case 10:
		goto F4
	case 12:
		goto F5
	case 13:
		goto F6
	case 14:
		goto F7
	case 15:
		goto F8
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
F9:
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
cN:
	m.G0 = d9 + 32
	goto F9
FY:
	m.StepsLeft = c - 1
	to = Fn5169(m, d, tn)
	a = m.M
	c = m.StepsLeft
	if to == 0 {
		goto cN
	}
	m.StepsLeft = c - 1
	tp = Fn5169(m, d, hT)
	a = m.M
	c = m.StepsLeft
	if tp != 0 {
		goto Ga
	}
Gb:
	m.StepsLeft = c - 1
	Fn1062(m, to)
	a = m.M
	c = m.StepsLeft
	goto cN
Ga:
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = tp
	*(*int32)(unsafe.Add(a, uint32(d9))) = to
	m.StepsLeft = c - 1
	Fn1071(m, d, 97, d9)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, tp)
	a = m.M
	c = m.StepsLeft
	goto Gb
i:
	*(*int32)(unsafe.Add(a, uint32(d9)+16)) = ce
	m.StepsLeft = c - 1
	Fn1069(m, d, 96, d9+16)
	a = m.M
	c = m.StepsLeft
	goto cN
F3:
	ce = 8477382
	goto i
F4:
	ce = 8534366
	goto i
F5:
	aIG = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(oz))))
	aIH = *(*int32)(unsafe.Add(a, uint32(aIG)))
	aII = *(*int32)(unsafe.Add(a, uint32(aIH)))
	aIJ = *(*int32)(unsafe.Add(a, uint32(aII)))
	ce = aIJ
	goto i
F6:
	ce = 8411591
	goto i
F8:
	ce = 8479425
	goto i
F7:
	ce = 8493787
	goto i
F1:
	ce = 8480040
	goto i
F2:
	ce = 8529440
	goto i
FZ:
	NN = base.I32_wrap_i64(int64(uint64(oz)>>32)) & 15
	goto F0
Df:
	if 10 <= uint32(NL) {
		goto rv
	}
	aIN = *(*int32)(unsafe.Add(a, uint32(NL<<2)+uint32(_consts[12])))
	m.StepsLeft = c - 1
	Fn11038(m, d, aIN, 0, 1)
	a = m.M
	c = m.StepsLeft
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
C6:
	tr = NT
	goto C7
C8:
	NU = tr
	goto C9
Gc:
	N5 = 0
	m.StepsLeft = c - 1
	Fn10874(m, N5, N5)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Gd:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	ea = *(*int32)(unsafe.Add(a, uint32(d)+112))
	aIX = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+824)))
	if aIX == 0 {
		goto f5
	}
	bsP = *(*int64)(unsafe.Add(a, uint32(ea)+816))
	bsQ = *(*int64)(unsafe.Add(a, uint32(ea)+808))
	El = bsQ
	jN = bsP
Ge:
	*(*int64)(unsafe.Add(a, uint32(ea)+808)) = jN
	apl = El<<23 ^ El
	apm = int64(uint64(jN)>>26) ^ int64(uint64(apl)>>17) ^ jN ^ apl
	*(*int64)(unsafe.Add(a, uint32(ea)+816)) = apm
	ts = *(*int32)(unsafe.Add(a, uint32(d)+88))
	NX = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = NX
	NY = *(*int32)(unsafe.Add(a, uint32(d)+112))
	aI0 = *(*int32)(unsafe.Add(a, uint32(NY)+944))
	if aI0 == NX {
		goto Gc
	}
	aI1 = *(*int32)(unsafe.Add(a, uint32(NY)+940))
	aI2 = *(*int32)(unsafe.Add(a, uint32(aI1)))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = aI2
	m.StepsLeft = c - 1
	eb = Fn3396(m, d, 38)
	a = m.M
	c = m.StepsLeft
	if eb != 0 {
		goto Gf
	}
Gg:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ts
	if ts != 0 {
		goto Gh
	}
	NZ = 0
Gi:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = NZ
	*(*int32)(unsafe.Add(a, uint32(an)+24)) = eb
	N0 = d + 28
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = N0
	N1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = an + 16
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = N1
	if eb != 0 {
		goto Gj
	}
	N2 = N1
	N3 = lm
	N4 = N0
Gk:
	*(*int32)(unsafe.Add(a, uint32(N4))) = N2
	tt = N3
	goto Db
Da:
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ln
	goto cB
f5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	NW = an + 16
	m.StepsLeft = c - 1
	Fn943(m, NW)
	a = m.M
	c = m.StepsLeft
	apj = *(*int64)(unsafe.Add(a, uint32(an)+16))
	m.StepsLeft = c - 1
	Fn943(m, NW)
	a = m.M
	c = m.StepsLeft
	apk = *(*int64)(unsafe.Add(a, uint32(an)+16))
	if apj|apk == 0 {
		goto f5
	}
	aIY = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+824)))
	if aIY != 0 {
		goto Gd
	}
	aIZ = 1
	*(*uint8)(unsafe.Add(a, uint32(ea)+824)) = uint8(aIZ)
	El = apj
	jN = apk
	goto Ge
Gf:
	aI3 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(eb))), uint32(aI3))
	bsR = apm + jN
	*(*uint32)(unsafe.Add(a, uint32(eb)+8)) = uint32(bsR)
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = -3
	goto Gg
Gh:
	aI4 = *(*int32)(unsafe.Add(a, uint32(ts)+4))
	NZ = aI4
	goto Gi
Gj:
	m.StepsLeft = c - 1
	Fn3403(m, d, eb)
	a = m.M
	c = m.StepsLeft
	aI5 = *(*int32)(unsafe.Add(a, uint32(an)+24))
	aI6 = *(*int32)(unsafe.Add(a, uint32(an)+20))
	aI7 = *(*int32)(unsafe.Add(a, uint32(an)+16))
	N2 = aI6
	N3 = aI5
	N4 = aI7
	goto Gk
Dc:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
C3:
	aJA = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aJB = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aJA))) = aJB
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
C1:
	*(*uint32)(unsafe.Add(a, uint32(b)+528)) = uint32(Em)
	goto C4
C2:
	hU = m.G0
	a1 = hU + -64
	m.G0 = a1
	aJg = *(*int32)(unsafe.Add(a, uint32(d)+88))
	aJh = *(*int32)(unsafe.Add(a, uint32(aJg)+72))
	aJi = *(*int32)(unsafe.Add(a, uint32(aJh+56)))
	Ob = *(*int32)(unsafe.Add(a, uint32(aJi)+868))
	if Ob != 0 {
		tx = Ob
		goto f6
	}
	aJj = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = hU + -60
	*(*int64)(unsafe.Add(a, uint32(a1)+20)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(a1))) = 25358704
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = d | 1
	Oc = hU + -36
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = Oc
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = d + 56
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = aJj
	hV = 0
	m.StepsLeft = c - 1
	hW = Fn6688(m, d, 8637760, hU+-52, hV, hV, hV, hV)
	a = m.M
	c = m.StepsLeft
	if hW == hV {
		goto f7
	}
	apn = *(*int64)(unsafe.Add(a, uint32(hW+16)))
	if apn&-4294967296 != -523986010112 {
		goto Gl
	}
	tv = 0
Gm:
	aJk = int32(*(*uint8)(unsafe.Add(a, uint32(tv)+38)))
	aJl = aJk | 8
	*(*uint8)(unsafe.Add(a, uint32(tv)+38)) = uint8(aJl)
	aJm = *(*int32)(unsafe.Add(a, uint32(d)+88))
	aJn = *(*int32)(unsafe.Add(a, uint32(aJm)+72))
	Od = *(*int32)(unsafe.Add(a, uint32(aJn+56)))
	*(*int32)(unsafe.Add(a, uint32(Od)+868)) = hW
	tw = *(*int32)(unsafe.Add(a, uint32(hW&-1048576)))
	if tw == 0 {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+60)) = Od + 868
	m.StepsLeft = c - 1
	Fn1422(m, tw, tw+128, hU+-4, 20)
	a = m.M
	c = m.StepsLeft
f7:
	*(*int32)(unsafe.Add(a, uint32(a1))) = 25358724
	aJo = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	aJp = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(aJo))) = aJp
	Oe = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if Oc != Oe {
		goto Gn
	}
Go:
	if hW == 0 {
		goto Gp
	}
	aJq = *(*int32)(unsafe.Add(a, uint32(d)+88))
	aJr = *(*int32)(unsafe.Add(a, uint32(aJq)+72))
	aJs = *(*int32)(unsafe.Add(a, uint32(aJr+56)))
	aJt = *(*int32)(unsafe.Add(a, uint32(aJs)+868))
	tx = aJt
f6:
	m.G0 = a1 - -64
	ty = tx
	goto C5
Gl:
	tv = base.I32_wrap_i64(apn)
	goto Gm
Gn:
	m.StepsLeft = c - 1
	Fn1062(m, Oe)
	a = m.M
	c = m.StepsLeft
	goto Go
Gp:
	tx = 0
	goto f6
CX:
	lo = Oh
	goto CY
CT:
	a2 = hX
	goto CU
CV:
	aJT = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if aJT != 0 {
		goto Gq
	}
	Ow = Ot
Gr:
	aJX = Ow & 251
	*(*uint8)(unsafe.Add(a, uint32(a2)+38)) = uint8(aJX)
	goto CW
Gq:
	Ou = a2 + 40
	lq = Ou
Gs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aJU = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = aJU & -2
	Ov = lq + 4
	aJV = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if uint32(Ov) < uint32(Ou+aJV<<2) {
		lq = Ov
		goto Gs
	}
	aJW = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+38)))
	Ow = aJW
	goto Gr
CS:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
CQ:
	aKh = *(*int32)(unsafe.Add(a, uint32(tG)+32))
	if aKh == 0 {
		bZ = cB
		goto g
	}
	OB = *(*int32)(unsafe.Add(a, uint32(tG)+36))
	if OB == 0 {
		bZ = cB
		goto g
	}
	aKi = *(*int32)(unsafe.Add(a, uint32(tE)+8))
	if aKi != OB {
		bZ = cB
		goto g
	}
	aKj = *(*int32)(unsafe.Add(a, uint32(d)+112))
	aKk = *(*int32)(unsafe.Add(a, uint32(aKj)+uint32(_consts[11])))
	aKl = *(*int32)(unsafe.Add(a, uint32(aKk)+4))
	m.StepsLeft = c - 1
	Fn6986(m, b+520, tD, aKl|4)
	a = m.M
	c = m.StepsLeft
	aKm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+524)))
	if aKm != 0 {
		bZ = cB
		goto g
	}
	goto CR
CO:
	base.MemoryCopy(m, OO, OL-tJ, tJ)
	goto CP
CM:
	base.MemoryCopy(m, tK-tL, tK+OS, tL)
	goto CN
CF:
	OW = OV + 12
	goto CG
CH:
	tN = OY
	goto CI
CJ:
	OZ = tN
	goto CK
CL:
	O1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = O1
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = O1
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
CA:
	tP = O6
	goto CB
CC:
	O7 = tP
	goto CD
CE:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
Cz:
	Pd = *(*int32)(unsafe.Add(a, uint32(ls)))
	bD = *(*int32)(unsafe.Add(a, uint32(Pd)))
	Pe = 0
	if base.B2i32(base.B2i32(bD == 25511560)|base.B2i32(bD == 25511672)|(base.B2i32(bD == 25511648)|base.B2i32(bD == 25511608))|(base.B2i32(bD == 25511536)|base.B2i32(bD == 25511512)|(base.B2i32(bD == 25511488)|base.B2i32(bD == 25511584))) == Pe)&base.B2i32(bD != 25511464) == Pe {
		goto Gt
	}
	if Pb != 0 {
		goto f8
	}
	aK9 = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if aK9 != 25500332 {
		goto f8
	}
	aLa = *(*int32)(unsafe.Add(a, uint32(br+24)))
	br = aLa
	goto bm
Gt:
	aK8 = *(*int32)(unsafe.Add(a, uint32(br+16)))
	br = aK8
	goto bm
f8:
	aLb = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+6)))
	if aLb&2 != 0 {
		br = 0
		goto bm
	}
	aLc = *(*int32)(unsafe.Add(a, uint32(Pd)+4))
	aLd = *(*int32)(unsafe.Add(a, uint32(aLc)+72))
	br = aLd
	goto bm
Cr:
	m.StepsLeft = c - 1
	aLg = Fn1810(m, d, hY)
	a = m.M
	c = m.StepsLeft
	if aLg == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto Cs
Ct:
	m.StepsLeft = c - 1
	aLh = Fn1810(m, d, lu)
	a = m.M
	c = m.StepsLeft
	if aLh == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto Cu
Gu:
	aLq = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aLr = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aLq))) = aLr
	aLs = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aLt = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aLs))) = aLt
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
f9:
	aLn = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aLn - 8
	Pk = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Pk + 1
	aLo = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aLp = int32(*(*uint8)(unsafe.Add(a, uint32(Pk)+1)))
	aa = aLo | aLp
	goto b
Cw:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ag
	*(*uint32)(unsafe.Add(a, uint32(b)+528)) = uint32(En)
	aLi = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Pi = b + 520
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Pi
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aLi
	bs3 = *(*int64)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ag
	*(*uint32)(unsafe.Add(a, uint32(b)+436)) = uint32(bs3)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b + 428
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = Pi
	m.StepsLeft = c - 1
	Pj = Fn5378(m, d, ab, ah)
	a = m.M
	c = m.StepsLeft
	if Pj == 0 {
		goto Gu
	}
	*(*int64)(unsafe.Add(a, uint32(hY))) = base.I64_extend_i32_u(Pj) | -493921239040
	aLj = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aLk = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aLj))) = aLk
	aLl = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aLm = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aLl))) = aLm
	goto f9
Cv:
	if apv == -493921239040 {
		goto Cx
	}
	*(*int64)(unsafe.Add(a, uint32(hY))) = (En|apt)&4294967295 | -541165879296
	goto f9
Ck:
	m.StepsLeft = c - 1
	aLu = Fn1810(m, d, hZ)
	a = m.M
	c = m.StepsLeft
	if aLu == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto Cl
Cm:
	m.StepsLeft = c - 1
	aLv = Fn1810(m, d, lv)
	a = m.M
	c = m.StepsLeft
	if aLv == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto Cn
Gv:
	aLE = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aLF = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aLE))) = aLF
	aLG = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aLH = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aLG))) = aLH
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
ga:
	aLB = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aLB - 8
	Po = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Po + 1
	aLC = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aLD = int32(*(*uint8)(unsafe.Add(a, uint32(Po)+1)))
	aa = aLC | aLD
	goto b
Cp:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ag
	*(*uint32)(unsafe.Add(a, uint32(b)+528)) = uint32(Eo)
	aLw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Pm = b + 520
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Pm
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aLw
	bs6 = *(*int64)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ag
	*(*uint32)(unsafe.Add(a, uint32(b)+436)) = uint32(bs6)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b + 428
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = Pm
	m.StepsLeft = c - 1
	Pn = Fn5377(m, d, ab, ah)
	a = m.M
	c = m.StepsLeft
	if Pn == 0 {
		goto Gv
	}
	*(*int64)(unsafe.Add(a, uint32(hZ))) = base.I64_extend_i32_u(Pn) | -493921239040
	aLx = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aLy = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aLx))) = aLy
	aLz = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aLA = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aLz))) = aLA
	goto ga
Co:
	if apy == -493921239040 {
		goto Cq
	}
	*(*int64)(unsafe.Add(a, uint32(hZ))) = (Eo^apw)&4294967295 | -541165879296
	goto ga
Cd:
	m.StepsLeft = c - 1
	aLI = Fn1810(m, d, h0)
	a = m.M
	c = m.StepsLeft
	if aLI == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto Ce
Cf:
	m.StepsLeft = c - 1
	aLJ = Fn1810(m, d, lw)
	a = m.M
	c = m.StepsLeft
	if aLJ == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto Cg
Gw:
	aLS = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aLT = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aLS))) = aLT
	aLU = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aLV = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aLU))) = aLV
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
gb:
	aLP = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aLP - 8
	Ps = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Ps + 1
	aLQ = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aLR = int32(*(*uint8)(unsafe.Add(a, uint32(Ps)+1)))
	aa = aLQ | aLR
	goto b
Ci:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ag
	*(*uint32)(unsafe.Add(a, uint32(b)+528)) = uint32(Ep)
	aLK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Pq = b + 520
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Pq
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aLK
	bs9 = *(*int64)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ag
	*(*uint32)(unsafe.Add(a, uint32(b)+436)) = uint32(bs9)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b + 428
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = Pq
	m.StepsLeft = c - 1
	Pr = Fn5376(m, d, ab, ah)
	a = m.M
	c = m.StepsLeft
	if Pr == 0 {
		goto Gw
	}
	*(*int64)(unsafe.Add(a, uint32(h0))) = base.I64_extend_i32_u(Pr) | -493921239040
	aLL = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aLM = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aLL))) = aLM
	aLN = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aLO = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aLN))) = aLO
	goto gb
Ch:
	if apB == -493921239040 {
		goto Cj
	}
	*(*int64)(unsafe.Add(a, uint32(h0))) = Ep&apz&4294967295 | -541165879296
	goto gb
B8:
	apD = bf & -4294967296
	if apD == -489626271744 {
		goto Gx
	}
	if uint64(bf) <= 18446743528248705023 {
		goto Gy
	}
	if apD == -493921239040 {
		goto Gz
	}
	aT = base.B2i32(bf == cC)
	goto e
Gx:
	h1 = base.I32_wrap_i64(bf)
	fO = base.I32_wrap_i64(cC)
	if h1 == fO {
		aT = 1
		goto e
	}
	PA = 0
	aL2 = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	aL3 = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	if aL2 != aL3 {
		aT = PA
		goto e
	}
	PB = *(*int32)(unsafe.Add(a, uint32(h1)))
	if PB&8 != 0 {
		goto GA
	}
GB:
	if PB&16 != 0 {
		PD = h1
		goto gc
	}
	m.StepsLeft = c - 1
	PC = Fn5955(m, h1, d)
	a = m.M
	c = m.StepsLeft
	if PC != 0 {
		PD = PC
		goto gc
	}
	tX = 0
	goto fP
GA:
	aL4 = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	if aL4&8 != 0 {
		aT = PA
		goto e
	}
	goto GB
gc:
	aL5 = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	if aL5&16 != 0 {
		PF = fO
		goto gd
	}
	m.StepsLeft = c - 1
	PE = Fn5955(m, fO, d)
	a = m.M
	c = m.StepsLeft
	if PE != 0 {
		PF = PE
		goto gd
	}
	tX = 0
	goto fP
gd:
	m.StepsLeft = c - 1
	aL6 = Fn5958(m, PD, PF)
	a = m.M
	c = m.StepsLeft
	aT = aL6
	goto e
Gy:
	aT = base.F64_eq(auF, base.F64_reinterpret_i64(bf))
	goto e
Gz:
	h2 = base.I32_wrap_i64(bf)
	h3 = base.I32_wrap_i64(cC)
	if h2 == h3 {
		aT = 1
		goto e
	}
	PG = 0
	fP = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	aL7 = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	if fP != aL7 {
		aT = PG
		goto e
	}
	aL8 = *(*int32)(unsafe.Add(a, uint32(h3)))
	aL9 = *(*int32)(unsafe.Add(a, uint32(h2)))
	if (aL8^aL9)&8 != 0 {
		aT = PG
		goto e
	}
	if fP == 0 {
		aT = 1
		goto e
	}
	aMa = *(*int32)(unsafe.Add(a, uint32(h3)+8))
	aMb = base.B2i32(uint32(fP) < 3)
	if uint32(fP) < 3 {
		goto GC
	}
	tS = aMa
GD:
	if tS != 0 {
		goto GE
	}
	PH = 4
GF:
	aMc = *(*int32)(unsafe.Add(a, uint32(h2)+8))
	if uint32(fP) < 3 {
		goto GG
	}
	tT = aMc
GH:
	if tT != 0 {
		goto GI
	}
	PI = 4
GJ:
	tU = PI
	tV = PH
	tW = fP - 1
GK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	PJ = *(*int32)(unsafe.Add(a, uint32(tU)))
	PK = *(*int32)(unsafe.Add(a, uint32(tV)))
	PL = base.B2i32(PJ == PK)
	if PJ != PK {
		aT = PL
		goto e
	}
	PM = 4
	if tW != 0 {
		tU = tU + PM
		tV = tV + PM
		tW = tW - 1
		goto GK
	}
	aT = PL
	goto e
GC:
	tS = h3 + 8
	goto GD
GE:
	PH = tS
	goto GF
GG:
	tT = h2 + 8
	goto GH
GI:
	PI = tT
	goto GJ
B9:
	auG = base.F64_reinterpret_i64(bf)
	goto Ca
Cb:
	auH = auF
	goto Cc
B3:
	apG = bg & -4294967296
	if apG == -489626271744 {
		goto GL
	}
	if uint64(bg) <= 18446743528248705023 {
		goto GM
	}
	if apG == -493921239040 {
		goto GN
	}
	aU = base.B2i32(bg == cD)
	goto d
GL:
	h4 = base.I32_wrap_i64(bg)
	fQ = base.I32_wrap_i64(cD)
	if h4 == fQ {
		aU = 1
		goto d
	}
	PQ = 0
	aMf = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	aMg = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	if aMf != aMg {
		aU = PQ
		goto d
	}
	PR = *(*int32)(unsafe.Add(a, uint32(h4)))
	if PR&8 != 0 {
		goto GO
	}
GP:
	if PR&16 != 0 {
		PT = h4
		goto ge
	}
	m.StepsLeft = c - 1
	PS = Fn5955(m, h4, d)
	a = m.M
	c = m.StepsLeft
	if PS != 0 {
		PT = PS
		goto ge
	}
	t3 = 0
	goto fO
GO:
	aMh = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	if aMh&8 != 0 {
		aU = PQ
		goto d
	}
	goto GP
ge:
	aMi = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	if aMi&16 != 0 {
		PV = fQ
		goto gf
	}
	m.StepsLeft = c - 1
	PU = Fn5955(m, fQ, d)
	a = m.M
	c = m.StepsLeft
	if PU != 0 {
		PV = PU
		goto gf
	}
	t3 = 0
	goto fO
gf:
	m.StepsLeft = c - 1
	aMj = Fn5958(m, PT, PV)
	a = m.M
	c = m.StepsLeft
	aU = aMj
	goto d
GM:
	aU = base.F64_eq(auI, base.F64_reinterpret_i64(bg))
	goto d
GN:
	h5 = base.I32_wrap_i64(bg)
	h6 = base.I32_wrap_i64(cD)
	if h5 == h6 {
		aU = 1
		goto d
	}
	PW = 0
	fR = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	aMk = *(*int32)(unsafe.Add(a, uint32(h6)+4))
	if fR != aMk {
		aU = PW
		goto d
	}
	aMl = *(*int32)(unsafe.Add(a, uint32(h6)))
	aMm = *(*int32)(unsafe.Add(a, uint32(h5)))
	if (aMl^aMm)&8 != 0 {
		aU = PW
		goto d
	}
	if fR == 0 {
		aU = 1
		goto d
	}
	aMn = *(*int32)(unsafe.Add(a, uint32(h6)+8))
	aMo = base.B2i32(uint32(fR) < 3)
	if uint32(fR) < 3 {
		goto GQ
	}
	tY = aMn
GR:
	if tY != 0 {
		goto GS
	}
	PX = 4
GT:
	aMp = *(*int32)(unsafe.Add(a, uint32(h5)+8))
	if uint32(fR) < 3 {
		goto GU
	}
	tZ = aMp
GV:
	if tZ != 0 {
		goto GW
	}
	PY = 4
GX:
	t0 = PY
	t1 = PX
	t2 = fR - 1
GY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	PZ = *(*int32)(unsafe.Add(a, uint32(t0)))
	P0 = *(*int32)(unsafe.Add(a, uint32(t1)))
	P1 = base.B2i32(PZ == P0)
	if PZ != P0 {
		aU = P1
		goto d
	}
	P2 = 4
	if t2 != 0 {
		t0 = t0 + P2
		t1 = t1 + P2
		t2 = t2 - 1
		goto GY
	}
	aU = P1
	goto d
GQ:
	tY = h6 + 8
	goto GR
GS:
	PX = tY
	goto GT
GU:
	tZ = h5 + 8
	goto GV
GW:
	PY = tZ
	goto GX
B4:
	auJ = base.F64_reinterpret_i64(bg)
	goto B5
B6:
	auK = auI
	goto B7
aB:
	*(*int64)(unsafe.Add(a, uint32(h7))) = base.I64_extend_i32_u(h8) | -515396075520
	P6 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = P6 + 3
	aMu = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aMv = int32(*(*uint8)(unsafe.Add(a, uint32(P6)+3)))
	aa = aMu | aMv
	goto b
B2:
	btg = *(*int64)(unsafe.Add(a, uint32(h7)))
	h8 = base.B2i32(btg == base.I64_extend_i32_u(base.B2i32(t4&255 != 0))|-515396075520)
	goto aB
B0:
	btf = int64(*(*uint32)(unsafe.Add(a, uint32(h7)+4)))
	h8 = base.B2i32(btf<<32 == -532575944704)
	goto aB
B1:
	bte = int64(*(*uint32)(unsafe.Add(a, uint32(h7)+4)))
	h8 = base.B2i32(bte<<32 == -523986010112)
	goto aB
BZ:
	oA = *(*int64)(unsafe.Add(a, uint32(h7)))
	if 18446743536838639615 < uint64(oA) {
		h8 = 0
		goto aB
	}
	if uint64(oA) < 18446743528248705024 {
		goto GZ
	}
	auL = base.F64_convert_i32_s(base.I32_wrap_i64(oA))
G0:
	h8 = base.F64_eq(base.F64_convert_i32_s(base.I32_extend8_s(t4)), auL)
	goto aB
GZ:
	auL = base.F64_reinterpret_i64(oA)
	goto G0
aC:
	*(*int64)(unsafe.Add(a, uint32(h9))) = base.I64_extend_i32_u(ia^1) | -515396075520
	P8 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = P8 + 3
	aMy = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aMz = int32(*(*uint8)(unsafe.Add(a, uint32(P8)+3)))
	aa = aMy | aMz
	goto b
BY:
	btj = *(*int64)(unsafe.Add(a, uint32(h9)))
	ia = base.B2i32(btj == base.I64_extend_i32_u(base.B2i32(t5&255 != 0))|-515396075520)
	goto aC
BW:
	bti = int64(*(*uint32)(unsafe.Add(a, uint32(h9)+4)))
	ia = base.B2i32(bti<<32 == -532575944704)
	goto aC
BX:
	bth = int64(*(*uint32)(unsafe.Add(a, uint32(h9)+4)))
	ia = base.B2i32(bth<<32 == -523986010112)
	goto aC
BV:
	oB = *(*int64)(unsafe.Add(a, uint32(h9)))
	if 18446743536838639615 < uint64(oB) {
		ia = 0
		goto aC
	}
	if uint64(oB) < 18446743528248705024 {
		goto G1
	}
	auM = base.F64_convert_i32_s(base.I32_wrap_i64(oB))
G2:
	ia = base.F64_eq(base.F64_convert_i32_s(base.I32_extend8_s(t5)), auM)
	goto aC
G1:
	auM = base.F64_reinterpret_i64(oB)
	goto G2
BU:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = P9 - 16
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	Qb = *(*int32)(unsafe.Add(a, uint32(t6)+1))
	if 0 < Qb {
		t7 = t6
		goto gg
	}
	aMB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+1260))))
	if aMB == 0 {
		t7 = t6
		goto gg
	}
	m.StepsLeft = c - 1
	aMC = Fn5615(m, d)
	a = m.M
	c = m.StepsLeft
	if aMC == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	aMD = *(*int32)(unsafe.Add(a, uint32(b)+412))
	t7 = aMD
gg:
	Qc = t7 + Qb
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Qc
	aME = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aMF = int32(*(*uint8)(unsafe.Add(a, uint32(Qc))))
	aa = aME | aMF
	goto b
BQ:
	if apJ != -541165879296 {
		goto fN
	}
	apK = *(*int64)(unsafe.Add(a, uint32(a3)))
	if apK&-4294967296 != -541165879296 {
		goto fN
	}
	amI = t8
	CW = base.B2i32(base.I32_wrap_i64(apI) < base.I32_wrap_i64(apK))
	goto eC
BR:
	m.StepsLeft = c - 1
	aMJ = Fn6869(m, d, 4, a3)
	a = m.M
	c = m.StepsLeft
	if aMJ == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto BS
bs:
	*(*uint16)(unsafe.Add(a, uint32(b)+428)) = uint16(lz)
	goto a4
U:
	oE = *(*int64)(unsafe.Add(a, uint32(a3)))
	if uint64(oE) < 18446743536838639616 {
		ff = oE
		goto cO
	}
	apS = oE & -4294967296
	if apS == -493921239040 {
		ff = oE
		goto cO
	}
	if apS == -498216206336 {
		goto G3
	}
G4:
	m.StepsLeft = c - 1
	aM1 = Fn1672(m, d, a3, b+520)
	a = m.M
	c = m.StepsLeft
	if aM1 == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+520))
	apT = base.I64_reinterpret_f64(cF)
	apU = apT & 9223372036854775807
	apV = 9218868437227405312
	um = 0
	if base.B2i32(apT == int64(-9223372036854775807-1))|base.B2i32(apU == apV)|base.B2i32(uint64(apV) < uint64(apU))|base.B2i32(base.F64_ge(cF, float64(-2.147483648e+09)) == um)|(base.B2i32(base.F64_le(cF, float64(2.147483647e+09)) == um)|base.F64_ne(cF, base.F64_trunc(cF))) == um {
		goto G5
	}
	if base.F64_ne(cF, cF) != 0 {
		goto G6
	}
	auO = cF
G7:
	Es = base.I64_reinterpret_f64(auO)
G8:
	*(*int64)(unsafe.Add(a, uint32(a3))) = Es
	ff = Es
cO:
	oF = *(*int64)(unsafe.Add(a, uint32(ba)))
	apW = -4294967296
	apX = -493921239040
	if base.B2i32(oF&apW == apX)|base.B2i32(ff&apW == apX) == 0 {
		goto G9
	}
	m.StepsLeft = c - 1
	aM2 = Fn5389(m, d, ba, a3, b+428)
	a = m.M
	c = m.StepsLeft
	if aM2 != 0 {
		goto a4
	}
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
cP:
	if base.B2i32(Eq == -493921239040)|uk != 0 {
		goto U
	}
	m.StepsLeft = c - 1
	aMZ = Fn1672(m, d, ba, b+520)
	a = m.M
	c = m.StepsLeft
	if aMZ == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+520))
	apP = base.I64_reinterpret_f64(cE)
	apQ = apP & 9223372036854775807
	apR = 9218868437227405312
	ul = 0
	if base.B2i32(apP == int64(-9223372036854775807-1))|base.B2i32(apQ == apR)|base.B2i32(uint64(apR) < uint64(apQ))|base.B2i32(base.F64_ge(cE, float64(-2.147483648e+09)) == ul)|(base.B2i32(base.F64_le(cE, float64(2.147483647e+09)) == ul)|base.F64_ne(cE, base.F64_trunc(cE))) == ul {
		goto Ha
	}
	if base.F64_ne(cE, cE) != 0 {
		goto Hb
	}
	auN = cE
Hc:
	*(*float64)(unsafe.Add(a, uint32(ba))) = auN
	goto U
Hd:
	if uint64(oC) < 18446743536838639616 {
		goto U
	}
	if oD != -498216206336 {
		goto He
	}
	m.StepsLeft = c - 1
	aMY = Fn6869(m, d, 4, ba)
	a = m.M
	c = m.StepsLeft
	if aMY == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	apO = *(*int64)(unsafe.Add(a, uint32(ba)))
	uk = base.B2i32(uint64(apO) < 18446743536838639616)
	Eq = apO & -4294967296
	goto cP
Hf:
	if uint64(oC) < 18446743536838639616 {
		goto U
	}
	uk = 0
	Eq = apN
	goto cP
BT:
	if oD != -489626271744 {
		goto Hd
	}
	apL = *(*int64)(unsafe.Add(a, uint32(a3)))
	apM = apL & -4294967296
	if apM == -493921239040 {
		goto q1
	}
	apN = -489626271744
	if apM != apN {
		goto Hf
	}
	lx = base.I32_wrap_i64(oC)
	ly = base.I32_wrap_i64(apL)
	if lx == ly {
		lz = 256
		goto bs
	}
	aML = int32(*(*uint8)(unsafe.Add(a, uint32(lx))))
	if aML&16 == 0 {
		goto Hg
	}
	ib = lx
Hh:
	aMM = int32(*(*uint8)(unsafe.Add(a, uint32(ly))))
	if aMM&16 == 0 {
		goto Hi
	}
	ic = ly
Hj:
	aMN = *(*int32)(unsafe.Add(a, uint32(ic)+8))
	Qg = *(*int32)(unsafe.Add(a, uint32(ic)))
	if Qg&64 != 0 {
		goto Hk
	}
	id = aMN
Hl:
	aMO = *(*int32)(unsafe.Add(a, uint32(ib)+8))
	Qh = *(*int32)(unsafe.Add(a, uint32(ib)))
	if Qh&64 != 0 {
		goto Hm
	}
	ie = aMO
Hn:
	t9 = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	ua = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	if uint32(t9) < uint32(ua) {
		goto Ho
	}
	cf = ua
Hp:
	Qi = 1024
	Qj = Qg & Qi
	if Qh&Qi != 0 {
		goto Hq
	}
	if Qj != 0 {
		goto Hr
	}
	if cf == 0 {
		goto z
	}
	Qv = cf
	ui = id
	uj = ie
Hs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aMV = int32(*(*uint16)(unsafe.Add(a, uint32(uj))))
	aMW = int32(*(*uint16)(unsafe.Add(a, uint32(ui))))
	Qw = aMV - aMW
	if Qw != 0 {
		ig = Qw
		goto bt
	}
	Qx = 2
	Qy = Qv - 1
	if Qy != 0 {
		Qv = Qy
		ui = ui + Qx
		uj = uj + Qx
		goto Hs
	}
z:
	ig = ua - t9
bt:
	lz = int32(uint32(ig)>>31) | 256
	goto bs
Hg:
	m.StepsLeft = c - 1
	Qe = Fn5955(m, lx, d)
	a = m.M
	c = m.StepsLeft
	if Qe == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	ib = Qe
	goto Hh
Hi:
	m.StepsLeft = c - 1
	Qf = Fn5955(m, ly, d)
	a = m.M
	c = m.StepsLeft
	if Qf == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	ic = Qf
	goto Hj
Hk:
	id = ic + 8
	goto Hl
Hm:
	ie = ib + 8
	goto Hn
Ho:
	cf = t9
	goto Hp
Hq:
	if Qj != 0 {
		goto Ht
	}
	if cf == 0 {
		goto z
	}
	Qn = cf
	ue = id
	uf = ie
Hu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aMR = int32(*(*uint8)(unsafe.Add(a, uint32(uf))))
	aMS = int32(*(*uint16)(unsafe.Add(a, uint32(ue))))
	Qo = aMR - aMS
	if Qo != 0 {
		ig = Qo
		goto bt
	}
	Qp = 1
	Qq = Qn - Qp
	if Qq != 0 {
		Qn = Qq
		ue = ue + 2
		uf = uf + Qp
		goto Hu
	}
	goto z
Ht:
	if cf == 0 {
		goto z
	}
	Qk = cf
	ub = id
	uc = ie
Hv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aMP = int32(*(*uint8)(unsafe.Add(a, uint32(uc))))
	aMQ = int32(*(*uint8)(unsafe.Add(a, uint32(ub))))
	Ql = aMP - aMQ
	if Ql != 0 {
		ig = Ql
		goto bt
	}
	ud = 1
	Qm = Qk - ud
	if Qm != 0 {
		Qk = Qm
		ub = ub + ud
		uc = uc + ud
		goto Hv
	}
	goto z
Hr:
	if cf == 0 {
		goto z
	}
	Qr = cf
	ug = id
	uh = ie
Hw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aMT = int32(*(*uint16)(unsafe.Add(a, uint32(uh))))
	aMU = int32(*(*uint8)(unsafe.Add(a, uint32(ug))))
	Qs = aMT - aMU
	if Qs != 0 {
		ig = Qs
		goto bt
	}
	Qt = 1
	Qu = Qr - Qt
	if Qu != 0 {
		Qr = Qu
		ug = ug + Qt
		uh = uh + 2
		goto Hw
	}
	goto z
He:
	uk = 0
	Eq = oD
	goto cP
Ha:
	*(*int64)(unsafe.Add(a, uint32(ba))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(cE)) | -541165879296
	goto U
Hb:
	auN = math.Float64frombits(uint64(0x7ff8000000000000))
	goto Hc
G3:
	m.StepsLeft = c - 1
	aM0 = Fn6869(m, d, 4, a3)
	a = m.M
	c = m.StepsLeft
	if aM0 == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	Er = *(*int64)(unsafe.Add(a, uint32(a3)))
	if base.B2i32(uint64(Er) < 18446743536838639616)|base.B2i32(Er&-4294967296 == -493921239040) != 0 {
		ff = Er
		goto cO
	}
	goto G4
G5:
	Es = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(cF)) | -541165879296
	goto G8
G6:
	auO = math.Float64frombits(uint64(0x7ff8000000000000))
	goto G7
Hx:
	lz = base.F64_lt(pk, pl) | 256
	goto bs
G9:
	if uint64(oF) < 18446743528248705024 {
		goto Hy
	}
	pk = base.F64_convert_i32_s(base.I32_wrap_i64(oF))
Hz:
	if uint64(ff) < 18446743528248705024 {
		goto HA
	}
	pl = base.F64_convert_i32_s(base.I32_wrap_i64(ff))
HB:
	if base.F64_ne(pk, pk)|base.F64_ne(pl, pl) == 0 {
		goto Hx
	}
	lz = 0
	goto bs
Hy:
	pk = base.F64_reinterpret_i64(oF)
	goto Hz
HA:
	pl = base.F64_reinterpret_i64(ff)
	goto HB
BM:
	if apZ != -541165879296 {
		goto fM
	}
	ap0 = *(*int64)(unsafe.Add(a, uint32(a4)))
	if ap0&-4294967296 != -541165879296 {
		goto fM
	}
	amO = un
	CZ = base.B2i32(base.I32_wrap_i64(apY) <= base.I32_wrap_i64(ap0))
	goto eB
BN:
	m.StepsLeft = c - 1
	aM4 = Fn6869(m, d, 4, a4)
	a = m.M
	c = m.StepsLeft
	if aM4 == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	btm = *(*int64)(unsafe.Add(a, uint32(a4)))
	jO = btm
	goto BO
bu:
	*(*uint16)(unsafe.Add(a, uint32(b)+428)) = uint16(lC)
	goto a3
T:
	oH = *(*int64)(unsafe.Add(a, uint32(bb)))
	if uint64(oH) < 18446743536838639616 {
		fg = oH
		goto cQ
	}
	ap9 = oH & -4294967296
	if ap9 == -493921239040 {
		fg = oH
		goto cQ
	}
	if ap9 == -498216206336 {
		goto HC
	}
HD:
	m.StepsLeft = c - 1
	aNm = Fn1672(m, d, bb, b+520)
	a = m.M
	c = m.StepsLeft
	if aNm == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+520))
	aqa = base.I64_reinterpret_f64(cH)
	aqb = aqa & 9223372036854775807
	aqc = 9218868437227405312
	uB = 0
	if base.B2i32(aqa == int64(-9223372036854775807-1))|base.B2i32(aqb == aqc)|base.B2i32(uint64(aqc) < uint64(aqb))|base.B2i32(base.F64_ge(cH, float64(-2.147483648e+09)) == uB)|(base.B2i32(base.F64_le(cH, float64(2.147483647e+09)) == uB)|base.F64_ne(cH, base.F64_trunc(cH))) == uB {
		goto HE
	}
	if base.F64_ne(cH, cH) != 0 {
		goto HF
	}
	auQ = cH
HG:
	Ev = base.I64_reinterpret_f64(auQ)
HH:
	*(*int64)(unsafe.Add(a, uint32(bb))) = Ev
	fg = Ev
cQ:
	oI = *(*int64)(unsafe.Add(a, uint32(a4)))
	aqd = -4294967296
	aqe = -493921239040
	if base.B2i32(oI&aqd == aqe)|base.B2i32(fg&aqd == aqe) == 0 {
		goto HI
	}
	m.StepsLeft = c - 1
	aNn = Fn5389(m, d, a4, bb, b+428)
	a = m.M
	c = m.StepsLeft
	if aNn != 0 {
		goto a3
	}
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
cR:
	if base.B2i32(Et == -493921239040)|uz != 0 {
		goto T
	}
	m.StepsLeft = c - 1
	aNk = Fn1672(m, d, a4, b+520)
	a = m.M
	c = m.StepsLeft
	if aNk == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+520))
	ap6 = base.I64_reinterpret_f64(cG)
	ap7 = ap6 & 9223372036854775807
	ap8 = 9218868437227405312
	uA = 0
	if base.B2i32(ap6 == int64(-9223372036854775807-1))|base.B2i32(ap7 == ap8)|base.B2i32(uint64(ap8) < uint64(ap7))|base.B2i32(base.F64_ge(cG, float64(-2.147483648e+09)) == uA)|(base.B2i32(base.F64_le(cG, float64(2.147483647e+09)) == uA)|base.F64_ne(cG, base.F64_trunc(cG))) == uA {
		goto HJ
	}
	if base.F64_ne(cG, cG) != 0 {
		goto HK
	}
	auP = cG
HL:
	*(*float64)(unsafe.Add(a, uint32(a4))) = auP
	goto T
HM:
	if uint64(jO) < 18446743536838639616 {
		goto T
	}
	if oG != -498216206336 {
		goto HN
	}
	m.StepsLeft = c - 1
	aNj = Fn6869(m, d, 4, a4)
	a = m.M
	c = m.StepsLeft
	if aNj == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	ap5 = *(*int64)(unsafe.Add(a, uint32(a4)))
	uz = base.B2i32(uint64(ap5) < 18446743536838639616)
	Et = ap5 & -4294967296
	goto cR
HO:
	if uint64(jO) < 18446743536838639616 {
		goto T
	}
	uz = 0
	Et = ap4
	goto cR
BP:
	if oG != -489626271744 {
		goto HM
	}
	ap2 = *(*int64)(unsafe.Add(a, uint32(bb)))
	ap3 = ap2 & -4294967296
	if ap3 == -493921239040 {
		goto qZ
	}
	ap4 = -489626271744
	if ap3 != ap4 {
		goto HO
	}
	lA = base.I32_wrap_i64(jO)
	lB = base.I32_wrap_i64(ap2)
	if lA == lB {
		lC = 256
		goto bu
	}
	aM6 = int32(*(*uint8)(unsafe.Add(a, uint32(lA))))
	if aM6&16 == 0 {
		goto HP
	}
	ih = lA
HQ:
	aM7 = int32(*(*uint8)(unsafe.Add(a, uint32(lB))))
	if aM7&16 == 0 {
		goto HR
	}
	ii = lB
HS:
	aM8 = *(*int32)(unsafe.Add(a, uint32(ii)+8))
	QB = *(*int32)(unsafe.Add(a, uint32(ii)))
	if QB&64 != 0 {
		goto HT
	}
	ij = aM8
HU:
	aM9 = *(*int32)(unsafe.Add(a, uint32(ih)+8))
	QC = *(*int32)(unsafe.Add(a, uint32(ih)))
	if QC&64 != 0 {
		goto HV
	}
	ik = aM9
HW:
	uo = *(*int32)(unsafe.Add(a, uint32(ii)+4))
	up = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	if uint32(uo) < uint32(up) {
		goto HX
	}
	cg = up
HY:
	QD = 1024
	QE = QB & QD
	if QC&QD != 0 {
		goto HZ
	}
	if QE != 0 {
		goto H0
	}
	if cg == 0 {
		goto A
	}
	QQ = cg
	ux = ij
	uy = ik
H1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aNg = int32(*(*uint16)(unsafe.Add(a, uint32(uy))))
	aNh = int32(*(*uint16)(unsafe.Add(a, uint32(ux))))
	QR = aNg - aNh
	if QR != 0 {
		il = QR
		goto bv
	}
	QS = 2
	QT = QQ - 1
	if QT != 0 {
		QQ = QT
		ux = ux + QS
		uy = uy + QS
		goto H1
	}
A:
	il = up - uo
bv:
	lC = int32(uint32(il)>>31) | 256
	goto bu
HP:
	m.StepsLeft = c - 1
	Qz = Fn5955(m, lA, d)
	a = m.M
	c = m.StepsLeft
	if Qz == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	ih = Qz
	goto HQ
HR:
	m.StepsLeft = c - 1
	QA = Fn5955(m, lB, d)
	a = m.M
	c = m.StepsLeft
	if QA == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	ii = QA
	goto HS
HT:
	ij = ii + 8
	goto HU
HV:
	ik = ih + 8
	goto HW
HX:
	cg = uo
	goto HY
HZ:
	if QE != 0 {
		goto H2
	}
	if cg == 0 {
		goto A
	}
	QI = cg
	ut = ij
	uu = ik
H3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aNc = int32(*(*uint8)(unsafe.Add(a, uint32(uu))))
	aNd = int32(*(*uint16)(unsafe.Add(a, uint32(ut))))
	QJ = aNc - aNd
	if QJ != 0 {
		il = QJ
		goto bv
	}
	QK = 1
	QL = QI - QK
	if QL != 0 {
		QI = QL
		ut = ut + 2
		uu = uu + QK
		goto H3
	}
	goto A
H2:
	if cg == 0 {
		goto A
	}
	QF = cg
	uq = ij
	ur = ik
H4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aNa = int32(*(*uint8)(unsafe.Add(a, uint32(ur))))
	aNb = int32(*(*uint8)(unsafe.Add(a, uint32(uq))))
	QG = aNa - aNb
	if QG != 0 {
		il = QG
		goto bv
	}
	us = 1
	QH = QF - us
	if QH != 0 {
		QF = QH
		uq = uq + us
		ur = ur + us
		goto H4
	}
	goto A
H0:
	if cg == 0 {
		goto A
	}
	QM = cg
	uv = ij
	uw = ik
H5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aNe = int32(*(*uint16)(unsafe.Add(a, uint32(uw))))
	aNf = int32(*(*uint8)(unsafe.Add(a, uint32(uv))))
	QN = aNe - aNf
	if QN != 0 {
		il = QN
		goto bv
	}
	QO = 1
	QP = QM - QO
	if QP != 0 {
		QM = QP
		uv = uv + QO
		uw = uw + 2
		goto H5
	}
	goto A
HN:
	uz = 0
	Et = oG
	goto cR
HJ:
	*(*int64)(unsafe.Add(a, uint32(a4))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(cG)) | -541165879296
	goto T
HK:
	auP = math.Float64frombits(uint64(0x7ff8000000000000))
	goto HL
HC:
	m.StepsLeft = c - 1
	aNl = Fn6869(m, d, 4, bb)
	a = m.M
	c = m.StepsLeft
	if aNl == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	Eu = *(*int64)(unsafe.Add(a, uint32(bb)))
	if base.B2i32(uint64(Eu) < 18446743536838639616)|base.B2i32(Eu&-4294967296 == -493921239040) != 0 {
		fg = Eu
		goto cQ
	}
	goto HD
HE:
	Ev = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(cH)) | -541165879296
	goto HH
HF:
	auQ = math.Float64frombits(uint64(0x7ff8000000000000))
	goto HG
H6:
	lC = base.F64_lt(pm, pn) | 256
	goto bu
HI:
	if uint64(oI) < 18446743528248705024 {
		goto H7
	}
	pm = base.F64_convert_i32_s(base.I32_wrap_i64(oI))
H8:
	if uint64(fg) < 18446743528248705024 {
		goto H9
	}
	pn = base.F64_convert_i32_s(base.I32_wrap_i64(fg))
Ia:
	if base.F64_ne(pm, pm)|base.F64_ne(pn, pn) == 0 {
		goto H6
	}
	lC = 0
	goto bu
H7:
	pm = base.F64_reinterpret_i64(oI)
	goto H8
H9:
	pn = base.F64_reinterpret_i64(fg)
	goto Ia
BI:
	if aqg != -541165879296 {
		goto fL
	}
	aqh = *(*int64)(unsafe.Add(a, uint32(a5)))
	if aqh&-4294967296 != -541165879296 {
		goto fL
	}
	amU = uC
	C2 = base.B2i32(base.I32_wrap_i64(aqh) < base.I32_wrap_i64(aqf))
	goto eA
BJ:
	m.StepsLeft = c - 1
	aNp = Fn6869(m, d, 4, a5)
	a = m.M
	c = m.StepsLeft
	if aNp == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	bto = *(*int64)(unsafe.Add(a, uint32(a5)))
	jP = bto
	goto BK
bw:
	*(*uint16)(unsafe.Add(a, uint32(b)+428)) = uint16(lF)
	goto a2
S:
	oK = *(*int64)(unsafe.Add(a, uint32(bc)))
	if uint64(oK) < 18446743536838639616 {
		fh = oK
		goto cS
	}
	aqq = oK & -4294967296
	if aqq == -493921239040 {
		fh = oK
		goto cS
	}
	if aqq == -498216206336 {
		goto Ib
	}
Ic:
	m.StepsLeft = c - 1
	aNH = Fn1672(m, d, bc, b+520)
	a = m.M
	c = m.StepsLeft
	if aNH == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+520))
	aqr = base.I64_reinterpret_f64(cJ)
	aqs = aqr & 9223372036854775807
	aqt = 9218868437227405312
	uQ = 0
	if base.B2i32(aqr == int64(-9223372036854775807-1))|base.B2i32(aqs == aqt)|base.B2i32(uint64(aqt) < uint64(aqs))|base.B2i32(base.F64_ge(cJ, float64(-2.147483648e+09)) == uQ)|(base.B2i32(base.F64_le(cJ, float64(2.147483647e+09)) == uQ)|base.F64_ne(cJ, base.F64_trunc(cJ))) == uQ {
		goto Id
	}
	if base.F64_ne(cJ, cJ) != 0 {
		goto Ie
	}
	auS = cJ
If:
	Ey = base.I64_reinterpret_f64(auS)
Ig:
	*(*int64)(unsafe.Add(a, uint32(bc))) = Ey
	fh = Ey
cS:
	oL = *(*int64)(unsafe.Add(a, uint32(a5)))
	aqu = -4294967296
	aqv = -493921239040
	if base.B2i32(oL&aqu == aqv)|base.B2i32(fh&aqu == aqv) == 0 {
		goto Ih
	}
	m.StepsLeft = c - 1
	aNI = Fn5389(m, d, a5, bc, b+428)
	a = m.M
	c = m.StepsLeft
	if aNI != 0 {
		goto a2
	}
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
cT:
	if base.B2i32(Ew == -493921239040)|uO != 0 {
		goto S
	}
	m.StepsLeft = c - 1
	aNF = Fn1672(m, d, a5, b+520)
	a = m.M
	c = m.StepsLeft
	if aNF == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+520))
	aqn = base.I64_reinterpret_f64(cI)
	aqo = aqn & 9223372036854775807
	aqp = 9218868437227405312
	uP = 0
	if base.B2i32(aqn == int64(-9223372036854775807-1))|base.B2i32(aqo == aqp)|base.B2i32(uint64(aqp) < uint64(aqo))|base.B2i32(base.F64_ge(cI, float64(-2.147483648e+09)) == uP)|(base.B2i32(base.F64_le(cI, float64(2.147483647e+09)) == uP)|base.F64_ne(cI, base.F64_trunc(cI))) == uP {
		goto Ii
	}
	if base.F64_ne(cI, cI) != 0 {
		goto Ij
	}
	auR = cI
Ik:
	*(*float64)(unsafe.Add(a, uint32(a5))) = auR
	goto S
Il:
	if uint64(jP) < 18446743536838639616 {
		goto S
	}
	if oJ != -498216206336 {
		goto Im
	}
	m.StepsLeft = c - 1
	aNE = Fn6869(m, d, 4, a5)
	a = m.M
	c = m.StepsLeft
	if aNE == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	aqm = *(*int64)(unsafe.Add(a, uint32(a5)))
	uO = base.B2i32(uint64(aqm) < 18446743536838639616)
	Ew = aqm & -4294967296
	goto cT
In:
	if uint64(jP) < 18446743536838639616 {
		goto S
	}
	uO = 0
	Ew = aql
	goto cT
BL:
	if oJ != -489626271744 {
		goto Il
	}
	aqj = *(*int64)(unsafe.Add(a, uint32(bc)))
	aqk = aqj & -4294967296
	if aqk == -493921239040 {
		goto qX
	}
	aql = -489626271744
	if aqk != aql {
		goto In
	}
	lD = base.I32_wrap_i64(jP)
	lE = base.I32_wrap_i64(aqj)
	if lD == lE {
		lF = 256
		goto bw
	}
	aNr = int32(*(*uint8)(unsafe.Add(a, uint32(lD))))
	if aNr&16 == 0 {
		goto Io
	}
	im = lD
Ip:
	aNs = int32(*(*uint8)(unsafe.Add(a, uint32(lE))))
	if aNs&16 == 0 {
		goto Iq
	}
	in = lE
Ir:
	aNt = *(*int32)(unsafe.Add(a, uint32(in)+8))
	QW = *(*int32)(unsafe.Add(a, uint32(in)))
	if QW&64 != 0 {
		goto Is
	}
	io = aNt
It:
	aNu = *(*int32)(unsafe.Add(a, uint32(im)+8))
	QX = *(*int32)(unsafe.Add(a, uint32(im)))
	if QX&64 != 0 {
		goto Iu
	}
	ip = aNu
Iv:
	uD = *(*int32)(unsafe.Add(a, uint32(in)+4))
	uE = *(*int32)(unsafe.Add(a, uint32(im)+4))
	if uint32(uD) < uint32(uE) {
		goto Iw
	}
	ch = uE
Ix:
	QY = 1024
	QZ = QW & QY
	if QX&QY != 0 {
		goto Iy
	}
	if QZ != 0 {
		goto Iz
	}
	if ch == 0 {
		goto B
	}
	Rb = ch
	uM = io
	uN = ip
IA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aNB = int32(*(*uint16)(unsafe.Add(a, uint32(uN))))
	aNC = int32(*(*uint16)(unsafe.Add(a, uint32(uM))))
	Rc = aNB - aNC
	if Rc != 0 {
		iq = Rc
		goto bx
	}
	Rd = 2
	Re = Rb - 1
	if Re != 0 {
		Rb = Re
		uM = uM + Rd
		uN = uN + Rd
		goto IA
	}
B:
	iq = uE - uD
bx:
	lF = int32(uint32(iq)>>31) | 256
	goto bw
Io:
	m.StepsLeft = c - 1
	QU = Fn5955(m, lD, d)
	a = m.M
	c = m.StepsLeft
	if QU == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	im = QU
	goto Ip
Iq:
	m.StepsLeft = c - 1
	QV = Fn5955(m, lE, d)
	a = m.M
	c = m.StepsLeft
	if QV == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	in = QV
	goto Ir
Is:
	io = in + 8
	goto It
Iu:
	ip = im + 8
	goto Iv
Iw:
	ch = uD
	goto Ix
Iy:
	if QZ != 0 {
		goto IB
	}
	if ch == 0 {
		goto B
	}
	Q3 = ch
	uI = io
	uJ = ip
IC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aNx = int32(*(*uint8)(unsafe.Add(a, uint32(uJ))))
	aNy = int32(*(*uint16)(unsafe.Add(a, uint32(uI))))
	Q4 = aNx - aNy
	if Q4 != 0 {
		iq = Q4
		goto bx
	}
	Q5 = 1
	Q6 = Q3 - Q5
	if Q6 != 0 {
		Q3 = Q6
		uI = uI + 2
		uJ = uJ + Q5
		goto IC
	}
	goto B
IB:
	if ch == 0 {
		goto B
	}
	Q0 = ch
	uF = io
	uG = ip
ID:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aNv = int32(*(*uint8)(unsafe.Add(a, uint32(uG))))
	aNw = int32(*(*uint8)(unsafe.Add(a, uint32(uF))))
	Q1 = aNv - aNw
	if Q1 != 0 {
		iq = Q1
		goto bx
	}
	uH = 1
	Q2 = Q0 - uH
	if Q2 != 0 {
		Q0 = Q2
		uF = uF + uH
		uG = uG + uH
		goto ID
	}
	goto B
Iz:
	if ch == 0 {
		goto B
	}
	Q7 = ch
	uK = io
	uL = ip
IE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aNz = int32(*(*uint16)(unsafe.Add(a, uint32(uL))))
	aNA = int32(*(*uint8)(unsafe.Add(a, uint32(uK))))
	Q8 = aNz - aNA
	if Q8 != 0 {
		iq = Q8
		goto bx
	}
	Q9 = 1
	Ra = Q7 - Q9
	if Ra != 0 {
		Q7 = Ra
		uK = uK + Q9
		uL = uL + 2
		goto IE
	}
	goto B
Im:
	uO = 0
	Ew = oJ
	goto cT
Ii:
	*(*int64)(unsafe.Add(a, uint32(a5))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(cI)) | -541165879296
	goto S
Ij:
	auR = math.Float64frombits(uint64(0x7ff8000000000000))
	goto Ik
Ib:
	m.StepsLeft = c - 1
	aNG = Fn6869(m, d, 4, bc)
	a = m.M
	c = m.StepsLeft
	if aNG == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	Ex = *(*int64)(unsafe.Add(a, uint32(bc)))
	if base.B2i32(uint64(Ex) < 18446743536838639616)|base.B2i32(Ex&-4294967296 == -493921239040) != 0 {
		fh = Ex
		goto cS
	}
	goto Ic
Id:
	Ey = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(cJ)) | -541165879296
	goto Ig
Ie:
	auS = math.Float64frombits(uint64(0x7ff8000000000000))
	goto If
IF:
	lF = base.F64_lt(po, pp) | 256
	goto bw
Ih:
	if uint64(oL) < 18446743528248705024 {
		goto IG
	}
	po = base.F64_convert_i32_s(base.I32_wrap_i64(oL))
IH:
	if uint64(fh) < 18446743528248705024 {
		goto II
	}
	pp = base.F64_convert_i32_s(base.I32_wrap_i64(fh))
IJ:
	if base.F64_ne(po, po)|base.F64_ne(pp, pp) == 0 {
		goto IF
	}
	lF = 0
	goto bw
IG:
	po = base.F64_reinterpret_i64(oL)
	goto IH
II:
	pp = base.F64_reinterpret_i64(fh)
	goto IJ
BE:
	if aqx != -541165879296 {
		goto fK
	}
	aqy = *(*int64)(unsafe.Add(a, uint32(a6)))
	if aqy&-4294967296 != -541165879296 {
		goto fK
	}
	am0 = uR
	C5 = base.B2i32(base.I32_wrap_i64(aqy) <= base.I32_wrap_i64(aqw))
	goto ez
BF:
	m.StepsLeft = c - 1
	aNK = Fn6869(m, d, 4, a6)
	a = m.M
	c = m.StepsLeft
	if aNK == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto BG
by:
	*(*uint16)(unsafe.Add(a, uint32(b)+428)) = uint16(lI)
	goto a1
R:
	oO = *(*int64)(unsafe.Add(a, uint32(a6)))
	if uint64(oO) < 18446743536838639616 {
		fi = oO
		goto cU
	}
	aqG = oO & -4294967296
	if aqG == -493921239040 {
		fi = oO
		goto cU
	}
	if aqG == -498216206336 {
		goto IK
	}
IL:
	m.StepsLeft = c - 1
	aN2 = Fn1672(m, d, a6, b+520)
	a = m.M
	c = m.StepsLeft
	if aN2 == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+520))
	aqH = base.I64_reinterpret_f64(cL)
	aqI = aqH & 9223372036854775807
	aqJ = 9218868437227405312
	u5 = 0
	if base.B2i32(aqH == int64(-9223372036854775807-1))|base.B2i32(aqI == aqJ)|base.B2i32(uint64(aqJ) < uint64(aqI))|base.B2i32(base.F64_ge(cL, float64(-2.147483648e+09)) == u5)|(base.B2i32(base.F64_le(cL, float64(2.147483647e+09)) == u5)|base.F64_ne(cL, base.F64_trunc(cL))) == u5 {
		goto IM
	}
	if base.F64_ne(cL, cL) != 0 {
		goto IN
	}
	auU = cL
IO:
	EB = base.I64_reinterpret_f64(auU)
IP:
	*(*int64)(unsafe.Add(a, uint32(a6))) = EB
	fi = EB
cU:
	oP = *(*int64)(unsafe.Add(a, uint32(bd)))
	aqK = -4294967296
	aqL = -493921239040
	if base.B2i32(oP&aqK == aqL)|base.B2i32(fi&aqK == aqL) == 0 {
		goto IQ
	}
	m.StepsLeft = c - 1
	aN3 = Fn5389(m, d, bd, a6, b+428)
	a = m.M
	c = m.StepsLeft
	if aN3 != 0 {
		goto a1
	}
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
cV:
	if base.B2i32(Ez == -493921239040)|u3 != 0 {
		goto R
	}
	m.StepsLeft = c - 1
	aN0 = Fn1672(m, d, bd, b+520)
	a = m.M
	c = m.StepsLeft
	if aN0 == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+520))
	aqD = base.I64_reinterpret_f64(cK)
	aqE = aqD & 9223372036854775807
	aqF = 9218868437227405312
	u4 = 0
	if base.B2i32(aqD == int64(-9223372036854775807-1))|base.B2i32(aqE == aqF)|base.B2i32(uint64(aqF) < uint64(aqE))|base.B2i32(base.F64_ge(cK, float64(-2.147483648e+09)) == u4)|(base.B2i32(base.F64_le(cK, float64(2.147483647e+09)) == u4)|base.F64_ne(cK, base.F64_trunc(cK))) == u4 {
		goto IR
	}
	if base.F64_ne(cK, cK) != 0 {
		goto IS
	}
	auT = cK
IT:
	*(*float64)(unsafe.Add(a, uint32(bd))) = auT
	goto R
IU:
	if uint64(oM) < 18446743536838639616 {
		goto R
	}
	if oN != -498216206336 {
		goto IV
	}
	m.StepsLeft = c - 1
	aNZ = Fn6869(m, d, 4, bd)
	a = m.M
	c = m.StepsLeft
	if aNZ == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	aqC = *(*int64)(unsafe.Add(a, uint32(bd)))
	u3 = base.B2i32(uint64(aqC) < 18446743536838639616)
	Ez = aqC & -4294967296
	goto cV
IW:
	if uint64(oM) < 18446743536838639616 {
		goto R
	}
	u3 = 0
	Ez = aqB
	goto cV
BH:
	if oN != -489626271744 {
		goto IU
	}
	aqz = *(*int64)(unsafe.Add(a, uint32(a6)))
	aqA = aqz & -4294967296
	if aqA == -493921239040 {
		goto qV
	}
	aqB = -489626271744
	if aqA != aqB {
		goto IW
	}
	lG = base.I32_wrap_i64(oM)
	lH = base.I32_wrap_i64(aqz)
	if lG == lH {
		lI = 256
		goto by
	}
	aNM = int32(*(*uint8)(unsafe.Add(a, uint32(lG))))
	if aNM&16 == 0 {
		goto IX
	}
	ir = lG
IY:
	aNN = int32(*(*uint8)(unsafe.Add(a, uint32(lH))))
	if aNN&16 == 0 {
		goto IZ
	}
	is = lH
I0:
	aNO = *(*int32)(unsafe.Add(a, uint32(is)+8))
	Rh = *(*int32)(unsafe.Add(a, uint32(is)))
	if Rh&64 != 0 {
		goto I1
	}
	it = aNO
I2:
	aNP = *(*int32)(unsafe.Add(a, uint32(ir)+8))
	Ri = *(*int32)(unsafe.Add(a, uint32(ir)))
	if Ri&64 != 0 {
		goto I3
	}
	iu = aNP
I4:
	uS = *(*int32)(unsafe.Add(a, uint32(is)+4))
	uT = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	if uint32(uS) < uint32(uT) {
		goto I5
	}
	ci = uT
I6:
	Rj = 1024
	Rk = Rh & Rj
	if Ri&Rj != 0 {
		goto I7
	}
	if Rk != 0 {
		goto I8
	}
	if ci == 0 {
		goto C
	}
	Rw = ci
	u1 = it
	u2 = iu
I9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aNW = int32(*(*uint16)(unsafe.Add(a, uint32(u2))))
	aNX = int32(*(*uint16)(unsafe.Add(a, uint32(u1))))
	Rx = aNW - aNX
	if Rx != 0 {
		iv = Rx
		goto bz
	}
	Ry = 2
	Rz = Rw - 1
	if Rz != 0 {
		Rw = Rz
		u1 = u1 + Ry
		u2 = u2 + Ry
		goto I9
	}
C:
	iv = uT - uS
bz:
	lI = int32(uint32(iv)>>31) | 256
	goto by
IX:
	m.StepsLeft = c - 1
	Rf = Fn5955(m, lG, d)
	a = m.M
	c = m.StepsLeft
	if Rf == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	ir = Rf
	goto IY
IZ:
	m.StepsLeft = c - 1
	Rg = Fn5955(m, lH, d)
	a = m.M
	c = m.StepsLeft
	if Rg == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	is = Rg
	goto I0
I1:
	it = is + 8
	goto I2
I3:
	iu = ir + 8
	goto I4
I5:
	ci = uS
	goto I6
I7:
	if Rk != 0 {
		goto Ja
	}
	if ci == 0 {
		goto C
	}
	Ro = ci
	uX = it
	uY = iu
Jb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aNS = int32(*(*uint8)(unsafe.Add(a, uint32(uY))))
	aNT = int32(*(*uint16)(unsafe.Add(a, uint32(uX))))
	Rp = aNS - aNT
	if Rp != 0 {
		iv = Rp
		goto bz
	}
	Rq = 1
	Rr = Ro - Rq
	if Rr != 0 {
		Ro = Rr
		uX = uX + 2
		uY = uY + Rq
		goto Jb
	}
	goto C
Ja:
	if ci == 0 {
		goto C
	}
	Rl = ci
	uU = it
	uV = iu
Jc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aNQ = int32(*(*uint8)(unsafe.Add(a, uint32(uV))))
	aNR = int32(*(*uint8)(unsafe.Add(a, uint32(uU))))
	Rm = aNQ - aNR
	if Rm != 0 {
		iv = Rm
		goto bz
	}
	uW = 1
	Rn = Rl - uW
	if Rn != 0 {
		Rl = Rn
		uU = uU + uW
		uV = uV + uW
		goto Jc
	}
	goto C
I8:
	if ci == 0 {
		goto C
	}
	Rs = ci
	uZ = it
	u0 = iu
Jd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aNU = int32(*(*uint16)(unsafe.Add(a, uint32(u0))))
	aNV = int32(*(*uint8)(unsafe.Add(a, uint32(uZ))))
	Rt = aNU - aNV
	if Rt != 0 {
		iv = Rt
		goto bz
	}
	Ru = 1
	Rv = Rs - Ru
	if Rv != 0 {
		Rs = Rv
		uZ = uZ + Ru
		u0 = u0 + 2
		goto Jd
	}
	goto C
IV:
	u3 = 0
	Ez = oN
	goto cV
IR:
	*(*int64)(unsafe.Add(a, uint32(bd))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(cK)) | -541165879296
	goto R
IS:
	auT = math.Float64frombits(uint64(0x7ff8000000000000))
	goto IT
IK:
	m.StepsLeft = c - 1
	aN1 = Fn6869(m, d, 4, a6)
	a = m.M
	c = m.StepsLeft
	if aN1 == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	EA = *(*int64)(unsafe.Add(a, uint32(a6)))
	if base.B2i32(uint64(EA) < 18446743536838639616)|base.B2i32(EA&-4294967296 == -493921239040) != 0 {
		fi = EA
		goto cU
	}
	goto IL
IM:
	EB = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(cL)) | -541165879296
	goto IP
IN:
	auU = math.Float64frombits(uint64(0x7ff8000000000000))
	goto IO
Je:
	lI = base.F64_lt(pq, pr) | 256
	goto by
IQ:
	if uint64(oP) < 18446743528248705024 {
		goto Jf
	}
	pq = base.F64_convert_i32_s(base.I32_wrap_i64(oP))
Jg:
	if uint64(fi) < 18446743528248705024 {
		goto Jh
	}
	pr = base.F64_convert_i32_s(base.I32_wrap_i64(fi))
Ji:
	if base.F64_ne(pq, pq)|base.F64_ne(pr, pr) == 0 {
		goto Je
	}
	lI = 0
	goto by
Jf:
	pq = base.F64_reinterpret_i64(oP)
	goto Jg
Jh:
	pr = base.F64_reinterpret_i64(fi)
	goto Ji
Bv:
	m.StepsLeft = c - 1
	aN4 = Fn1810(m, d, fS)
	a = m.M
	c = m.StepsLeft
	if aN4 == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto Bw
Bx:
	m.StepsLeft = c - 1
	aN5 = Fn1810(m, d, iw)
	a = m.M
	c = m.StepsLeft
	if aN5 == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto By
fJ:
	aOf = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aOf - 8
	RJ = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = RJ + 1
	aOg = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aOh = int32(*(*uint8)(unsafe.Add(a, uint32(RJ)+1)))
	aa = aOg | aOh
	goto b
Jj:
	*(*int64)(unsafe.Add(a, uint32(fS))) = base.I64_extend_i32_u(base.I32_wrap_i64(aqM)<<(uint(base.I32_wrap_i64(aqN))%32)) | -541165879296
	goto fJ
Bz:
	aqN = *(*int64)(unsafe.Add(a, uint32(iw)))
	if aqN&-4294967296 != -493921239040 {
		goto Jj
	}
	goto BA
Jk:
	*(*uint32)(unsafe.Add(a, uint32(aH)+28)) = uint32(aqO)
	RC = d + 32
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = RC
	aN7 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	RD = aH + 20
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = RD
	*(*int32)(unsafe.Add(a, uint32(aH)+24)) = aN7
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = RC
	RE = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = RE
	RF = 8
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aH + RF
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = RD
	RG = aH + 16
	RH = aH + 28
	aN8 = int32(*(*uint8)(unsafe.Add(a, uint32(RE))))
	if aN8&RF != 0 {
		goto Jl
	}
	m.StepsLeft = c - 1
	aOa = Fn5374(m, d, RH, RG)
	a = m.M
	c = m.StepsLeft
	lJ = aOa
Jm:
	if lJ != 0 {
		goto Jn
	}
Jo:
	aOb = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aOc = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(aOb))) = aOc
	aOd = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	aOe = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	*(*int32)(unsafe.Add(a, uint32(aOd))) = aOe
	RI = base.B2i32(lJ != 0)
	goto BD
BB:
	btu = int64(*(*uint32)(unsafe.Add(a, uint32(iw)+4)))
	if btu<<32 == -493921239040 {
		goto Jk
	}
	goto BC
Jl:
	m.StepsLeft = c - 1
	aN9 = Fn5375(m, d, RH, RG)
	a = m.M
	c = m.StepsLeft
	lJ = aN9
	goto Jm
Jn:
	*(*int64)(unsafe.Add(a, uint32(fS))) = base.I64_extend_i32_u(lJ) | -493921239040
	goto Jo
Bm:
	m.StepsLeft = c - 1
	aOi = Fn1810(m, d, fT)
	a = m.M
	c = m.StepsLeft
	if aOi == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto Bn
Bo:
	m.StepsLeft = c - 1
	aOj = Fn1810(m, d, ix)
	a = m.M
	c = m.StepsLeft
	if aOj == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto Bp
fI:
	aOt = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aOt - 8
	RT = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = RT + 1
	aOu = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aOv = int32(*(*uint8)(unsafe.Add(a, uint32(RT)+1)))
	aa = aOu | aOv
	goto b
Jp:
	*(*int64)(unsafe.Add(a, uint32(fT))) = base.I64_extend_i32_u(base.I32_wrap_i64(aqP)>>(uint(base.I32_wrap_i64(aqQ))%32)) | -541165879296
	goto fI
Bq:
	aqQ = *(*int64)(unsafe.Add(a, uint32(ix)))
	if aqQ&-4294967296 != -493921239040 {
		goto Jp
	}
	goto Br
Jq:
	*(*uint32)(unsafe.Add(a, uint32(aI)+28)) = uint32(aqR)
	RM = d + 32
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = RM
	aOl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	RN = aI + 20
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = RN
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = aOl
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = RM
	RO = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = RO
	RP = 8
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aI + RP
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = RN
	RQ = aI + 16
	RR = aI + 28
	aOm = int32(*(*uint8)(unsafe.Add(a, uint32(RO))))
	if aOm&RP != 0 {
		goto Jr
	}
	m.StepsLeft = c - 1
	aOo = Fn5375(m, d, RR, RQ)
	a = m.M
	c = m.StepsLeft
	lK = aOo
Js:
	if lK != 0 {
		goto Jt
	}
Ju:
	aOp = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aOq = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(aOp))) = aOq
	aOr = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	aOs = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	*(*int32)(unsafe.Add(a, uint32(aOr))) = aOs
	RS = base.B2i32(lK != 0)
	goto Bu
Bs:
	btx = int64(*(*uint32)(unsafe.Add(a, uint32(ix)+4)))
	if btx<<32 == -493921239040 {
		goto Jq
	}
	goto Bt
Jr:
	m.StepsLeft = c - 1
	aOn = Fn5374(m, d, RR, RQ)
	a = m.M
	c = m.StepsLeft
	lK = aOn
	goto Js
Jt:
	*(*int64)(unsafe.Add(a, uint32(fT))) = base.I64_extend_i32_u(lK) | -493921239040
	goto Ju
AO:
	m.StepsLeft = c - 1
	aOw = Fn6869(m, d, 4, cj)
	a = m.M
	c = m.StepsLeft
	if aOw == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	aqU = *(*int64)(unsafe.Add(a, uint32(cj)))
	if base.B2i32(uint64(aqU) < 18446743536838639616)|base.B2i32(aqU&-4294967296 == -493921239040) != 0 {
		goto bl
	}
	goto AP
AQ:
	*(*int64)(unsafe.Add(a, uint32(cj))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(cM)) | -541165879296
	goto bl
AR:
	auV = math.Float64frombits(uint64(0x7ff8000000000000))
	goto AS
AT:
	m.StepsLeft = c - 1
	aOy = Fn6869(m, d, 4, ec)
	a = m.M
	c = m.StepsLeft
	if aOy == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	EC = *(*int64)(unsafe.Add(a, uint32(ec)))
	if base.B2i32(uint64(EC) < 18446743536838639616)|base.B2i32(EC&-4294967296 == -493921239040) != 0 {
		jQ = EC
		goto cz
	}
	goto AU
AV:
	ED = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(cN)) | -541165879296
	goto AY
AW:
	auW = math.Float64frombits(uint64(0x7ff8000000000000))
	goto AX
AZ:
	m.StepsLeft = c - 1
	Fn11038(m, d, 693, 0, 1)
	a = m.M
	c = m.StepsLeft
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
A0:
	jS = jQ
	R1 = base.I32_wrap_i64(oR)
	goto Bb
A1:
	m.StepsLeft = c - 1
	aOA = Fn1672(m, d, cj, b+520)
	a = m.M
	c = m.StepsLeft
	if aOA == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	bty = *(*int64)(unsafe.Add(a, uint32(b)+520))
	jR = bty
	goto A2
A3:
	R0 = 0
	goto Ba
A4:
	aq5 = jR << (uint(base.I64_extend_i32_u(u8-RV)) % 64)
	goto A5
A6:
	u9 = int32(int64(RW&(RY-RX)) + int64(RY))
	goto A7
A8:
	RZ = 0 - u9
	goto A9
Bc:
	m.StepsLeft = c - 1
	aOB = Fn1672(m, d, ec, b+520)
	a = m.M
	c = m.StepsLeft
	if aOB == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	btA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	jT = btA
	goto Bd
Be:
	aq6 = jT << (uint(base.I64_extend_i32_u(va-R2)) % 64)
	goto Bf
Bg:
	vb = int32(int64(R3&(R5-R4)) + int64(R5))
	goto Bh
Bi:
	R6 = 0 - vb
	goto Bj
Bk:
	aq7 = base.I64_reinterpret_f64(base.F64_convert_i32_u(vd))
	goto Bl
Jv:
	aPW = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aPX = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aPW))) = aPX
	aPY = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aPZ = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aPY))) = aPZ
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
bA:
	aPT = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aPT - 8
	SG = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = SG + 1
	aPU = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aPV = int32(*(*uint8)(unsafe.Add(a, uint32(SG)+1)))
	aa = aPU | aPV
	goto b
Au:
	if aq9 != -541165879296 {
		goto cy
	}
	ara = *(*int64)(unsafe.Add(a, uint32(a7)))
	if ara&-4294967296 != -541165879296 {
		goto cy
	}
	R9 = base.I32_wrap_i64(ara)
	Sa = base.I32_wrap_i64(aq8)
	Sb = R9 + Sa
	if base.B2i32(R9 < 0)^base.B2i32(Sb < Sa) != 0 {
		goto cy
	}
	*(*int64)(unsafe.Add(a, uint32(aJ))) = base.I64_extend_i32_u(Sb) | -541165879296
	goto bA
Av:
	Sd = 0
	m.StepsLeft = c - 1
	aOG = Fn6869(m, d, Sd, a7)
	a = m.M
	c = m.StepsLeft
	if aOG == Sd {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	ard = *(*int64)(unsafe.Add(a, uint32(a7)))
	are = ard
	oS = ard & -4294967296
	goto Aw
Ax:
	if oT == -489626271744 {
		goto Jw
	}
	aOH = m.G0
	at = aOH - 16
	m.G0 = at
	EF = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if EF&-4294967296 == -498216206336 {
		goto Jx
	}
	dG = EF
Jy:
	fj = dG & -4294967296
	if fj != -541165879296 {
		goto Jz
	}
	m.StepsLeft = c - 1
	aOM = Fn1778(m, d, base.I32_wrap_i64(dG), 0)
	a = m.M
	c = m.StepsLeft
	bs = aOM
l:
	m.G0 = at + 16
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bs
	if bs == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	Sh = bs
JA:
	if oS == -489626271744 {
		goto JB
	}
	arg = -489626271744
	*(*int64)(unsafe.Add(a, uint32(aJ))) = base.I64_extend_i32_u(Sh) | arg
	arh = *(*int64)(unsafe.Add(a, uint32(a7)))
	if arh&-4294967296 == arg {
		goto JC
	}
	aO3 = m.G0
	au = aO3 - 16
	m.G0 = au
	EG = *(*int64)(unsafe.Add(a, uint32(a7)))
	if EG&-4294967296 == -498216206336 {
		goto JD
	}
	dH = EG
JE:
	fk = dH & -4294967296
	if fk != -541165879296 {
		goto JF
	}
	m.StepsLeft = c - 1
	aO8 = Fn1778(m, d, base.I32_wrap_i64(dH), 0)
	a = m.M
	c = m.StepsLeft
	ck = aO8
m:
	m.G0 = au + 16
	ve = ck
JG:
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = ve
	if ve == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	Sk = aJ
	Sl = b + 488
JH:
	btD = *(*int64)(unsafe.Add(a, uint32(Sk)))
	*(*uint32)(unsafe.Add(a, uint32(Sl))) = uint32(btD)
	m.StepsLeft = c - 1
	Sm = Fn5957(m, d, b+488, b+472)
	a = m.M
	c = m.StepsLeft
	if Sm == 0 {
		goto JI
	}
	So = Sm
JJ:
	*(*int64)(unsafe.Add(a, uint32(aJ))) = base.I64_extend_i32_u(So) | -489626271744
	goto bA
Jw:
	Se = base.I32_wrap_i64(EE)
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = Se
	Sh = Se
	goto JA
JK:
	aO0 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	aO1 = *(*int32)(unsafe.Add(a, uint32(aO0)+uint32(_consts[13])))
	aO2 = *(*int32)(unsafe.Add(a, uint32(aO1)+1300))
	bs = aO2
	goto l
JL:
	aOY = *(*int32)(unsafe.Add(a, uint32(at)))
	aOZ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	*(*int32)(unsafe.Add(a, uint32(aOY))) = aOZ
	bs = 0
	goto l
Jx:
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = EF
	*(*int32)(unsafe.Add(a, uint32(at))) = d + 52
	aOI = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = at
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = aOI
	m.StepsLeft = c - 1
	aOJ = Fn6869(m, d, 3, at+8)
	a = m.M
	c = m.StepsLeft
	if aOJ == 0 {
		goto JL
	}
	btB = *(*int64)(unsafe.Add(a, uint32(at)+8))
	aOK = *(*int32)(unsafe.Add(a, uint32(at)))
	aOL = *(*int32)(unsafe.Add(a, uint32(at)+4))
	*(*int32)(unsafe.Add(a, uint32(aOK))) = aOL
	dG = btB
	goto Jy
JM:
	if uint64(dG) <= 18446743528248705023 {
		goto JN
	}
	if fj <= -493921239041 {
		goto JO
	}
	if fj != -493921239040 {
		goto JP
	}
	*(*uint32)(unsafe.Add(a, uint32(at)+8)) = uint32(dG)
	*(*int32)(unsafe.Add(a, uint32(at))) = d + 32
	aOR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = aOR
	m.StepsLeft = c - 1
	aOS = Fn5390(m, d, at+8, 10)
	a = m.M
	c = m.StepsLeft
	aOT = *(*int32)(unsafe.Add(a, uint32(at)))
	aOU = *(*int32)(unsafe.Add(a, uint32(at)+4))
	*(*int32)(unsafe.Add(a, uint32(aOT))) = aOU
	bs = aOS
	goto l
Jz:
	if fj != -489626271744 {
		goto JM
	}
	bs = base.I32_wrap_i64(dG)
	goto l
JN:
	m.StepsLeft = c - 1
	aON = Fn1790(m, d, base.F64_reinterpret_i64(dG), 10)
	a = m.M
	c = m.StepsLeft
	bs = aON
	goto l
gh:
	aOV = *(*int32)(unsafe.Add(a, uint32(d)+112))
	aOW = *(*int32)(unsafe.Add(a, uint32(aOV)+uint32(_consts[13])))
	aOX = *(*int32)(unsafe.Add(a, uint32(aOW)+2112))
	bs = aOX
	goto l
JO:
	if fj == -532575944704 {
		goto JK
	}
	if fj != -515396075520 {
		goto gh
	}
	aOO = *(*int32)(unsafe.Add(a, uint32(d)+112))
	aOP = *(*int32)(unsafe.Add(a, uint32(aOO)+uint32(_consts[13])))
	if base.I32_wrap_i64(dG) != 0 {
		goto JQ
	}
	Sf = 544
JR:
	aOQ = *(*int32)(unsafe.Add(a, uint32(aOP+Sf)))
	bs = aOQ
	goto l
JQ:
	Sf = 1876
	goto JR
JP:
	if fj != -485331304448 {
		goto gh
	}
	Sg = 0
	m.StepsLeft = c - 1
	Fn1069(m, d, 634, Sg)
	a = m.M
	c = m.StepsLeft
	bs = Sg
	goto l
JB:
	Sk = a7
	Sl = b + 472
	goto JH
JC:
	ve = base.I32_wrap_i64(arh)
	goto JG
JS:
	aPm = *(*int32)(unsafe.Add(a, uint32(d)+112))
	aPn = *(*int32)(unsafe.Add(a, uint32(aPm)+uint32(_consts[13])))
	aPo = *(*int32)(unsafe.Add(a, uint32(aPn)+1300))
	ck = aPo
	goto m
JT:
	aPk = *(*int32)(unsafe.Add(a, uint32(au)))
	aPl = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(aPk))) = aPl
	ck = 0
	goto m
JD:
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = EG
	*(*int32)(unsafe.Add(a, uint32(au))) = d + 52
	aO4 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = au
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aO4
	m.StepsLeft = c - 1
	aO5 = Fn6869(m, d, 3, au+8)
	a = m.M
	c = m.StepsLeft
	if aO5 == 0 {
		goto JT
	}
	btC = *(*int64)(unsafe.Add(a, uint32(au)+8))
	aO6 = *(*int32)(unsafe.Add(a, uint32(au)))
	aO7 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(aO6))) = aO7
	dH = btC
	goto JE
JU:
	if uint64(dH) <= 18446743528248705023 {
		goto JV
	}
	if fk <= -493921239041 {
		goto JW
	}
	if fk != -493921239040 {
		goto JX
	}
	*(*uint32)(unsafe.Add(a, uint32(au)+8)) = uint32(dH)
	*(*int32)(unsafe.Add(a, uint32(au))) = d + 32
	aPd = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aPd
	m.StepsLeft = c - 1
	aPe = Fn5390(m, d, au+8, 10)
	a = m.M
	c = m.StepsLeft
	aPf = *(*int32)(unsafe.Add(a, uint32(au)))
	aPg = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(aPf))) = aPg
	ck = aPe
	goto m
JF:
	if fk != -489626271744 {
		goto JU
	}
	ck = base.I32_wrap_i64(dH)
	goto m
JV:
	m.StepsLeft = c - 1
	aO9 = Fn1790(m, d, base.F64_reinterpret_i64(dH), 10)
	a = m.M
	c = m.StepsLeft
	ck = aO9
	goto m
gi:
	aPh = *(*int32)(unsafe.Add(a, uint32(d)+112))
	aPi = *(*int32)(unsafe.Add(a, uint32(aPh)+uint32(_consts[13])))
	aPj = *(*int32)(unsafe.Add(a, uint32(aPi)+2112))
	ck = aPj
	goto m
JW:
	if fk == -532575944704 {
		goto JS
	}
	if fk != -515396075520 {
		goto gi
	}
	aPa = *(*int32)(unsafe.Add(a, uint32(d)+112))
	aPb = *(*int32)(unsafe.Add(a, uint32(aPa)+uint32(_consts[13])))
	if base.I32_wrap_i64(dH) != 0 {
		goto JY
	}
	Si = 544
JZ:
	aPc = *(*int32)(unsafe.Add(a, uint32(aPb+Si)))
	ck = aPc
	goto m
JY:
	Si = 1876
	goto JZ
JX:
	if fk != -485331304448 {
		goto gi
	}
	Sj = 0
	m.StepsLeft = c - 1
	Fn1069(m, d, 634, Sj)
	a = m.M
	c = m.StepsLeft
	ck = Sj
	goto m
JI:
	aPp = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = aPp
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = kT
	aPq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aPq
	aPr = *(*int32)(unsafe.Add(a, uint32(b)+472))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = aPr
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = kT
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b + 428
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 520
	m.StepsLeft = c - 1
	Sn = Fn5956(m, d, ab, ah)
	a = m.M
	c = m.StepsLeft
	aPs = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aPt = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aPs))) = aPt
	aPu = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aPv = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aPu))) = aPv
	if Sn == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	So = Sn
	goto JJ
Ay:
	jU = are
	arn = oS
	goto AE
Az:
	m.StepsLeft = c - 1
	aPw = Fn6869(m, d, 4, aJ)
	a = m.M
	c = m.StepsLeft
	if aPw == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	ari = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if base.B2i32(uint64(ari) < 18446743536838639616)|base.B2i32(ari&-4294967296 == -493921239040) != 0 {
		goto fF
	}
	goto AA
AB:
	*(*int64)(unsafe.Add(a, uint32(aJ))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(cO)) | -541165879296
	goto fF
AC:
	auX = math.Float64frombits(uint64(0x7ff8000000000000))
	goto AD
AF:
	m.StepsLeft = c - 1
	aPy = Fn6869(m, d, 4, a7)
	a = m.M
	c = m.StepsLeft
	if aPy == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	arp = *(*int64)(unsafe.Add(a, uint32(a7)))
	EH = arp
	arq = arp & -4294967296
	goto AG
AH:
	EI = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(cP)) | -541165879296
	goto AK
AI:
	auY = math.Float64frombits(uint64(0x7ff8000000000000))
	goto AJ
AM:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ag
	*(*uint32)(unsafe.Add(a, uint32(b)+528)) = uint32(jV)
	aPA = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Sq = b + 520
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Sq
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aPA
	btE = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ag
	*(*uint32)(unsafe.Add(a, uint32(b)+436)) = uint32(btE)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b + 428
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = Sq
	lL = *(*int32)(unsafe.Add(a, uint32(ab)))
	aPB = *(*int32)(unsafe.Add(a, uint32(lL)))
	Sr = 8
	lM = aPB & Sr
	lN = *(*int32)(unsafe.Add(a, uint32(ah)))
	aPC = int32(*(*uint8)(unsafe.Add(a, uint32(lN))))
	if int32(uint32(lM^aPC&Sr)>>3) == 0 {
		goto J0
	}
	ed = *(*int32)(unsafe.Add(a, uint32(lL)+4))
	Ss = *(*int32)(unsafe.Add(a, uint32(lN)+4))
	if ed != Ss {
		goto J1
	}
	St = ed<<2 - 4
	aPE = *(*int32)(unsafe.Add(a, uint32(lL)+8))
	aPF = base.B2i32(uint32(ed) < 3)
	if uint32(ed) < 3 {
		goto J2
	}
	vh = aPE
J3:
	if vh != 0 {
		goto J4
	}
	Su = 4
J5:
	aPG = *(*int32)(unsafe.Add(a, uint32(lN)+8))
	if uint32(ed) < 3 {
		goto J6
	}
	vi = aPG
J7:
	if vi != 0 {
		goto J8
	}
	Sv = 4
J9:
	vj = St + Su
	Sw = ed + 1
	vk = Sv + St
Ka:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Sx = Sw - 1
	if Sx == 0 {
		goto Kb
	}
	Sy = *(*int32)(unsafe.Add(a, uint32(vk)))
	Sz = *(*int32)(unsafe.Add(a, uint32(vj)))
	SA = 4
	if Sy == Sz {
		vj = vj - SA
		Sw = Sx
		vk = vk - SA
		goto Ka
	}
	if uint32(Sy) < uint32(Sz) {
		goto gj
	}
Kc:
	m.StepsLeft = c - 1
	aPH = Fn5356(m, d, ah, ab, base.B2i32(lM == 0))
	a = m.M
	c = m.StepsLeft
	fU = aPH
bB:
	if fU == 0 {
		goto Jv
	}
	*(*int64)(unsafe.Add(a, uint32(aJ))) = base.I64_extend_i32_u(fU) | -493921239040
	aPP = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aPQ = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aPP))) = aPQ
	aPR = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aPS = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aPR))) = aPS
	goto bA
AL:
	if arv == -493921239040 {
		goto AN
	}
	if uint64(jV) < 18446743528248705024 {
		goto Kd
	}
	auZ = base.F64_convert_i32_s(base.I32_wrap_i64(jV))
Ke:
	if uint64(g5) < 18446743528248705024 {
		goto Kf
	}
	au0 = base.F64_convert_i32_s(base.I32_wrap_i64(g5))
Kg:
	he = base.F64_add(auZ, au0)
	EJ = base.I64_reinterpret_f64(he)
	arw = EJ & 9223372036854775807
	arx = 9218868437227405312
	Sp = 0
	if base.B2i32(EJ == int64(-9223372036854775807-1))|base.B2i32(arw == arx)|base.B2i32(uint64(arx) < uint64(arw))|base.B2i32(base.F64_ge(he, float64(-2.147483648e+09)) == Sp)|(base.B2i32(base.F64_le(he, float64(2.147483647e+09)) == Sp)|base.F64_ne(he, base.F64_trunc(he))) != 0 {
		goto Kh
	}
	ary = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(he)) | -541165879296
Ki:
	*(*int64)(unsafe.Add(a, uint32(aJ))) = ary
	goto bA
Kd:
	auZ = base.F64_reinterpret_i64(jV)
	goto Ke
Kf:
	au0 = base.F64_reinterpret_i64(g5)
	goto Kg
Kh:
	ary = EJ
	goto Ki
J0:
	m.StepsLeft = c - 1
	aPD = Fn5354(m, d, ab, ah, base.B2i32(lM != 0))
	a = m.M
	c = m.StepsLeft
	fU = aPD
	goto bB
gj:
	m.StepsLeft = c - 1
	aPO = Fn5356(m, d, ab, ah, base.B2i32(lM != 0))
	a = m.M
	c = m.StepsLeft
	fU = aPO
	goto bB
Kb:
	iA = *(*int32)(unsafe.Add(a, uint32(d)+84))
	aPI = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+1313)))
	if aPI != 0 {
		goto Kj
	}
	m.StepsLeft = c - 1
	aPN = Fn3396(m, d, 42)
	a = m.M
	c = m.StepsLeft
	dd = aPN
cW:
	if dd == 0 {
		goto Kk
	}
	*(*int64)(unsafe.Add(a, uint32(dd)+8)) = 0
	SF = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dd))), uint32(SF))
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = SF
	fU = dd
	goto bB
J1:
	if ed-Ss < 0 {
		goto Kc
	}
	goto gj
J2:
	vh = lL + 8
	goto J3
J4:
	Su = vh
	goto J5
J6:
	vi = lN + 8
	goto J7
J8:
	Sv = vi
	goto J9
Kj:
	vl = iA + 1424
	iB = *(*int32)(unsafe.Add(a, uint32(d)+80))
	aPJ = *(*int32)(unsafe.Add(a, uint32(iB)+4))
	vm = *(*int32)(unsafe.Add(a, uint32(iB)))
	SB = vm + 24
	if !(uint32(SB) <= uint32(aPJ)) {
		m.StepsLeft = c - 1
		aPM = Fn3395(m, d, 1, 42, 16, vl)
		a = m.M
		c = m.StepsLeft
		dd = aPM
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(iB))) = SB
	SC = 1
	*(*int32)(unsafe.Add(a, uint32(vm))) = vl | SC
	aPK = *(*int32)(unsafe.Add(a, uint32(iA)+1440))
	SD = aPK + SC
	*(*int32)(unsafe.Add(a, uint32(iA)+1440)) = SD
	SE = vm + 8
	if SD != 200 {
		dd = SE
		goto cW
	}
	aPL = *(*int32)(unsafe.Add(a, uint32(iB)+156))
	*(*int32)(unsafe.Add(a, uint32(iA)+1432)) = aPL
	*(*int32)(unsafe.Add(a, uint32(iB)+156)) = vl
	dd = SE
	goto cW
Kk:
	fU = 0
	goto bB
cX:
	arO = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = arO
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = arO
	aQr = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aQr - 8
	S0 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = S0 + 1
	aQs = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aQt = int32(*(*uint8)(unsafe.Add(a, uint32(S0)+1)))
	aa = aQs | aQt
	goto b
Kl:
	*(*int64)(unsafe.Add(a, uint32(lO))) = EO
	goto cX
Ag:
	m.StepsLeft = c - 1
	aP0 = Fn6869(m, d, 4, e)
	a = m.M
	c = m.StepsLeft
	if aP0 == 0 {
		goto ax
	}
	arA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.B2i32(uint64(arA) < 18446743536838639616)|base.B2i32(arA&-4294967296 == -493921239040) != 0 {
		goto fE
	}
	goto Ah
Ai:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(cQ)) | -541165879296
	goto fE
Aj:
	au1 = math.Float64frombits(uint64(0x7ff8000000000000))
	goto Ak
Al:
	m.StepsLeft = c - 1
	aP2 = Fn6869(m, d, 4, i)
	a = m.M
	c = m.StepsLeft
	if aP2 == 0 {
		goto ax
	}
	arF = *(*int64)(unsafe.Add(a, uint32(b)+320))
	SI = base.B2i32(arF&-4294967296 == -493921239040)
	EM = arF
	goto Am
An:
	EN = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(cR)) | -541165879296
	goto Aq
Ao:
	au2 = math.Float64frombits(uint64(0x7ff8000000000000))
	goto Ap
As:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ag
	*(*uint32)(unsafe.Add(a, uint32(b)+528)) = uint32(jW)
	aP4 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aP4
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ag
	*(*uint32)(unsafe.Add(a, uint32(b)+436)) = uint32(dI)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b + 428
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 520
	lP = *(*int32)(unsafe.Add(a, uint32(ab)))
	aP5 = *(*int32)(unsafe.Add(a, uint32(lP)))
	SK = 8
	lQ = aP5 & SK
	SL = 3
	lR = *(*int32)(unsafe.Add(a, uint32(ah)))
	aP6 = int32(*(*uint8)(unsafe.Add(a, uint32(lR))))
	if int32(uint32(lQ)>>(uint(SL)%32)) != int32(uint32(aP6&SK)>>(uint(SL)%32)) {
		goto Km
	}
	ee = *(*int32)(unsafe.Add(a, uint32(lP)+4))
	SM = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	if ee != SM {
		goto Kn
	}
	SN = ee<<2 - 4
	aP8 = *(*int32)(unsafe.Add(a, uint32(lP)+8))
	aP9 = base.B2i32(uint32(ee) < 3)
	if uint32(ee) < 3 {
		goto Ko
	}
	vp = aP8
Kp:
	if vp != 0 {
		goto Kq
	}
	SO = 4
Kr:
	aQa = *(*int32)(unsafe.Add(a, uint32(lR)+8))
	if uint32(ee) < 3 {
		goto Ks
	}
	vq = aQa
Kt:
	if vq != 0 {
		goto Ku
	}
	SP = 4
Kv:
	vr = SN + SO
	SQ = ee + 1
	vs = SP + SN
Kw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	SR = SQ - 1
	if SR == 0 {
		goto Kx
	}
	SS = *(*int32)(unsafe.Add(a, uint32(vs)))
	ST = *(*int32)(unsafe.Add(a, uint32(vr)))
	SU = 4
	if SS == ST {
		vr = vr - SU
		SQ = SR
		vs = vs - SU
		goto Kw
	}
	if uint32(SS) < uint32(ST) {
		goto gk
	}
Ky:
	m.StepsLeft = c - 1
	aQb = Fn5356(m, d, ah, ab, base.B2i32(lQ == 0))
	a = m.M
	c = m.StepsLeft
	fV = aQb
bC:
	if fV != 0 {
		goto Kz
	}
	aQn = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aQo = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aQn))) = aQo
	aQp = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aQq = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aQp))) = aQq
	goto ax
Ar:
	if arK == -493921239040 {
		goto At
	}
	if uint64(jW) < 18446743528248705024 {
		goto KA
	}
	au3 = base.F64_convert_i32_s(base.I32_wrap_i64(jW))
KB:
	if uint64(dI) < 18446743528248705024 {
		goto KC
	}
	au4 = base.F64_convert_i32_s(base.I32_wrap_i64(dI))
KD:
	hf = base.F64_sub(au3, au4)
	EO = base.I64_reinterpret_f64(hf)
	arL = EO & 9223372036854775807
	arM = 9218868437227405312
	SJ = 0
	if base.B2i32(EO == int64(-9223372036854775807-1))|base.B2i32(arL == arM)|base.B2i32(uint64(arM) < uint64(arL))|base.B2i32(base.F64_ge(hf, float64(-2.147483648e+09)) == SJ)|(base.B2i32(base.F64_le(hf, float64(2.147483647e+09)) == SJ)|base.F64_ne(hf, base.F64_trunc(hf))) != 0 {
		goto Kl
	}
	*(*int64)(unsafe.Add(a, uint32(lO))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(hf)) | -541165879296
	goto cX
KA:
	au3 = base.F64_reinterpret_i64(jW)
	goto KB
KC:
	au4 = base.F64_reinterpret_i64(dI)
	goto KD
Km:
	m.StepsLeft = c - 1
	aP7 = Fn5354(m, d, ab, ah, base.B2i32(lQ != 0))
	a = m.M
	c = m.StepsLeft
	fV = aP7
	goto bC
gk:
	m.StepsLeft = c - 1
	aQi = Fn5356(m, d, ab, ah, base.B2i32(lQ != 0))
	a = m.M
	c = m.StepsLeft
	fV = aQi
	goto bC
Kx:
	iC = *(*int32)(unsafe.Add(a, uint32(d)+84))
	aQc = int32(*(*uint8)(unsafe.Add(a, uint32(iC)+1313)))
	if aQc != 0 {
		goto KE
	}
	m.StepsLeft = c - 1
	aQh = Fn3396(m, d, 42)
	a = m.M
	c = m.StepsLeft
	de = aQh
cY:
	if de == 0 {
		goto KF
	}
	*(*int64)(unsafe.Add(a, uint32(de)+8)) = 0
	SZ = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(de))), uint32(SZ))
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = SZ
	fV = de
	goto bC
Kn:
	if ee-SM < 0 {
		goto Ky
	}
	goto gk
Ko:
	vp = lP + 8
	goto Kp
Kq:
	SO = vp
	goto Kr
Ks:
	vq = lR + 8
	goto Kt
Ku:
	SP = vq
	goto Kv
KE:
	vt = iC + 1424
	iD = *(*int32)(unsafe.Add(a, uint32(d)+80))
	aQd = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	vu = *(*int32)(unsafe.Add(a, uint32(iD)))
	SV = vu + 24
	if !(uint32(SV) <= uint32(aQd)) {
		m.StepsLeft = c - 1
		aQg = Fn3395(m, d, 1, 42, 16, vt)
		a = m.M
		c = m.StepsLeft
		de = aQg
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(iD))) = SV
	SW = 1
	*(*int32)(unsafe.Add(a, uint32(vu))) = vt | SW
	aQe = *(*int32)(unsafe.Add(a, uint32(iC)+1440))
	SX = aQe + SW
	*(*int32)(unsafe.Add(a, uint32(iC)+1440)) = SX
	SY = vu + 8
	if SX != 200 {
		de = SY
		goto cY
	}
	aQf = *(*int32)(unsafe.Add(a, uint32(iD)+156))
	*(*int32)(unsafe.Add(a, uint32(iC)+1432)) = aQf
	*(*int32)(unsafe.Add(a, uint32(iD)+156)) = vt
	de = SY
	goto cY
KF:
	fV = 0
	goto bC
Kz:
	*(*int64)(unsafe.Add(a, uint32(lO))) = base.I64_extend_i32_u(fV) | -493921239040
	aQj = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aQk = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aQj))) = aQk
	aQl = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aQm = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aQl))) = aQm
	goto cX
cZ:
	ar4 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar4
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar4
	aQH = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aQH - 8
	S5 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = S5 + 1
	aQI = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aQJ = int32(*(*uint8)(unsafe.Add(a, uint32(S5)+1)))
	aa = aQI | aQJ
	goto b
KG:
	*(*int64)(unsafe.Add(a, uint32(lS))) = ET
	goto cZ
z2:
	m.StepsLeft = c - 1
	aQu = Fn6869(m, d, 4, e)
	a = m.M
	c = m.StepsLeft
	if aQu == 0 {
		goto aw
	}
	arQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.B2i32(uint64(arQ) < 18446743536838639616)|base.B2i32(arQ&-4294967296 == -493921239040) != 0 {
		goto fC
	}
	goto z3
z4:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(cS)) | -541165879296
	goto fC
z5:
	au5 = math.Float64frombits(uint64(0x7ff8000000000000))
	goto z6
z7:
	m.StepsLeft = c - 1
	aQw = Fn6869(m, d, 4, i)
	a = m.M
	c = m.StepsLeft
	if aQw == 0 {
		goto aw
	}
	arV = *(*int64)(unsafe.Add(a, uint32(b)+320))
	S2 = base.B2i32(arV&-4294967296 == -493921239040)
	ER = arV
	goto z8
z9:
	ES = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(cT)) | -541165879296
	goto Ac
Aa:
	au6 = math.Float64frombits(uint64(0x7ff8000000000000))
	goto Ab
Ae:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ag
	*(*uint32)(unsafe.Add(a, uint32(b)+528)) = uint32(jX)
	aQy = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aQy
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ag
	*(*uint32)(unsafe.Add(a, uint32(b)+436)) = uint32(dJ)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b + 428
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 520
	m.StepsLeft = c - 1
	S4 = Fn5370(m, d, ab, ah)
	a = m.M
	c = m.StepsLeft
	if S4 != 0 {
		goto KH
	}
	aQD = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aQE = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aQD))) = aQE
	aQF = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aQG = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aQF))) = aQG
	goto aw
Ad:
	if ar0 == -493921239040 {
		goto Af
	}
	if uint64(jX) < 18446743528248705024 {
		goto KI
	}
	au7 = base.F64_convert_i32_s(base.I32_wrap_i64(jX))
KJ:
	if uint64(dJ) < 18446743528248705024 {
		goto KK
	}
	au8 = base.F64_convert_i32_s(base.I32_wrap_i64(dJ))
KL:
	hg = base.F64_mul(au7, au8)
	ET = base.I64_reinterpret_f64(hg)
	ar1 = ET & 9223372036854775807
	ar2 = 9218868437227405312
	S3 = 0
	if base.B2i32(ET == int64(-9223372036854775807-1))|base.B2i32(ar1 == ar2)|base.B2i32(uint64(ar2) < uint64(ar1))|base.B2i32(base.F64_ge(hg, float64(-2.147483648e+09)) == S3)|(base.B2i32(base.F64_le(hg, float64(2.147483647e+09)) == S3)|base.F64_ne(hg, base.F64_trunc(hg))) != 0 {
		goto KG
	}
	*(*int64)(unsafe.Add(a, uint32(lS))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(hg)) | -541165879296
	goto cZ
KI:
	au7 = base.F64_reinterpret_i64(jX)
	goto KJ
KK:
	au8 = base.F64_reinterpret_i64(dJ)
	goto KL
KH:
	*(*int64)(unsafe.Add(a, uint32(lS))) = base.I64_extend_i32_u(S4) | -493921239040
	aQz = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aQA = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aQz))) = aQA
	aQB = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aQC = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aQB))) = aQC
	goto cZ
c0:
	ask = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ask
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ask
	aQX = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aQX - 8
	Ta = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Ta + 1
	aQY = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aQZ = int32(*(*uint8)(unsafe.Add(a, uint32(Ta)+1)))
	aa = aQY | aQZ
	goto b
KM:
	*(*int64)(unsafe.Add(a, uint32(lT))) = EY
	goto c0
zO:
	m.StepsLeft = c - 1
	aQK = Fn6869(m, d, 4, e)
	a = m.M
	c = m.StepsLeft
	if aQK == 0 {
		goto av
	}
	ar6 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.B2i32(uint64(ar6) < 18446743536838639616)|base.B2i32(ar6&-4294967296 == -493921239040) != 0 {
		goto fA
	}
	goto zP
zQ:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(cU)) | -541165879296
	goto fA
zR:
	au9 = math.Float64frombits(uint64(0x7ff8000000000000))
	goto zS
zT:
	m.StepsLeft = c - 1
	aQM = Fn6869(m, d, 4, i)
	a = m.M
	c = m.StepsLeft
	if aQM == 0 {
		goto av
	}
	asb = *(*int64)(unsafe.Add(a, uint32(b)+320))
	S7 = base.B2i32(asb&-4294967296 == -493921239040)
	EW = asb
	goto zU
zV:
	EX = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(cV)) | -541165879296
	goto zY
zW:
	ava = math.Float64frombits(uint64(0x7ff8000000000000))
	goto zX
z0:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ag
	*(*uint32)(unsafe.Add(a, uint32(b)+528)) = uint32(jY)
	aQO = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aQO
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ag
	*(*uint32)(unsafe.Add(a, uint32(b)+436)) = uint32(dK)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b + 428
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 520
	m.StepsLeft = c - 1
	S9 = Fn5371(m, d, ab, ah)
	a = m.M
	c = m.StepsLeft
	if S9 != 0 {
		goto KN
	}
	aQT = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aQU = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aQT))) = aQU
	aQV = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aQW = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aQV))) = aQW
	goto av
zZ:
	if asg == -493921239040 {
		goto z1
	}
	if uint64(jY) < 18446743528248705024 {
		goto KO
	}
	kc = base.F64_convert_i32_s(base.I32_wrap_i64(jY))
KP:
	if uint64(dK) < 18446743528248705024 {
		goto KQ
	}
	ps = base.F64_convert_i32_s(base.I32_wrap_i64(dK))
KR:
	if base.F64_eq(ps, float64(0)) != 0 {
		goto KS
	}
	dU = base.F64_div(kc, ps)
gl:
	S8 = 0
	EY = base.I64_reinterpret_f64(dU)
	ash = EY & 9223372036854775807
	asi = 9218868437227405312
	if base.B2i32(base.F64_ge(dU, float64(-2.147483648e+09)) == S8)|(base.B2i32(EY == int64(-9223372036854775807-1))|base.B2i32(ash == asi)|base.B2i32(uint64(asi) < uint64(ash)))|(base.B2i32(base.F64_le(dU, float64(2.147483647e+09)) == S8)|base.F64_ne(dU, base.F64_trunc(dU))) != 0 {
		goto KM
	}
	*(*int64)(unsafe.Add(a, uint32(lT))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(dU)) | -541165879296
	goto c0
KO:
	kc = base.F64_reinterpret_i64(jY)
	goto KP
KQ:
	ps = base.F64_reinterpret_i64(dK)
	goto KR
KS:
	avb = float64(0)
	if base.F64_lt(kc, avb)|base.F64_gt(kc, avb) == 0 {
		dU = math.Float64frombits(uint64(0x7ff8000000000000))
		goto gl
	}
	if base.I64_reinterpret_f64(ps)^base.I64_reinterpret_f64(kc) < 0 {
		goto KT
	}
	avc = math.Float64frombits(uint64(0x7ff0000000000000))
KU:
	dU = avc
	goto gl
KT:
	avc = math.Float64frombits(uint64(0xfff0000000000000))
	goto KU
KN:
	*(*int64)(unsafe.Add(a, uint32(lT))) = base.I64_extend_i32_u(S9) | -493921239040
	aQP = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aQQ = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aQP))) = aQQ
	aQR = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aQS = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aQR))) = aQS
	goto c0
KV:
	aRd = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aRe = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aRd))) = aRe
	aRf = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aRg = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aRf))) = aRg
	goto at
c1:
	asD = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = asD
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = asD
	aRa = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aRa - 8
	Th = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Th + 1
	aRb = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aRc = int32(*(*uint8)(unsafe.Add(a, uint32(Th)+1)))
	aa = aRb | aRc
	goto b
zz:
	if fo&-4294967296 != -541165879296 {
		fp = fo
		goto fx
	}
	Tc = base.I32_wrap_i64(oU)
	if Tc < 0 {
		b0 = fo
		goto au
	}
	Td = base.I32_wrap_i64(fo)
	if Td <= 0 {
		b0 = fo
		goto au
	}
	aQ0 = base.I32_rem_u_s(Tc, Td)
	*(*int64)(unsafe.Add(a, uint32(lU))) = base.I64_extend_i32_u(aQ0) | -541165879296
	goto c1
zA:
	m.StepsLeft = c - 1
	aQ1 = Fn6869(m, d, 4, e)
	a = m.M
	c = m.StepsLeft
	if aQ1 == 0 {
		goto at
	}
	asl = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.B2i32(uint64(asl) < 18446743536838639616)|base.B2i32(asl&-4294967296 == -493921239040) != 0 {
		goto fy
	}
	goto zB
zC:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(cW)) | -541165879296
	goto fy
zD:
	avd = math.Float64frombits(uint64(0x7ff8000000000000))
	goto zE
zF:
	m.StepsLeft = c - 1
	aQ3 = Fn6869(m, d, 4, i)
	a = m.M
	c = m.StepsLeft
	if aQ3 == 0 {
		goto at
	}
	asq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	Te = base.B2i32(asq&-4294967296 == -493921239040)
	E0 = asq
	goto zG
zH:
	E1 = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(cX)) | -541165879296
	goto zK
zI:
	ave = math.Float64frombits(uint64(0x7ff8000000000000))
	goto zJ
zM:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ag
	*(*uint32)(unsafe.Add(a, uint32(b)+528)) = uint32(jZ)
	aQ5 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aQ5
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ag
	*(*uint32)(unsafe.Add(a, uint32(b)+436)) = uint32(b0)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b + 428
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 520
	m.StepsLeft = c - 1
	Tg = Fn5372(m, d, ab, ah)
	a = m.M
	c = m.StepsLeft
	if Tg == 0 {
		goto KV
	}
	*(*int64)(unsafe.Add(a, uint32(lU))) = base.I64_extend_i32_u(Tg) | -493921239040
	aQ6 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aQ7 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aQ6))) = aQ7
	aQ8 = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aQ9 = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aQ8))) = aQ9
	goto c1
zL:
	if asv == -493921239040 {
		goto zN
	}
	if uint64(b0) < 18446743528248705024 {
		goto KW
	}
	cY = base.F64_convert_i32_s(base.I32_wrap_i64(b0))
KX:
	if base.F64_eq(cY, float64(0)) != 0 {
		c0 = math.Float64frombits(uint64(0x7ff8000000000000))
		goto c2
	}
	if uint64(jZ) < 18446743528248705024 {
		goto KY
	}
	cZ = base.F64_convert_i32_s(base.I32_wrap_i64(jZ))
KZ:
	asw = 9223372036854775807
	asx = 9218868437227405311
	avf = float64(-9.223372036854776e+18)
	iE = 0
	avg = float64(9.223372036854775e+18)
	if base.B2i32(uint64(asx) < uint64(base.I64_reinterpret_f64(cZ)&asw))|base.B2i32(base.F64_ge(cZ, avf) == iE)|(base.B2i32(base.F64_le(cZ, avg) == iE)|base.F64_ne(cZ, base.F64_trunc(cZ)))|(base.B2i32(base.F64_ge(cY, avf) == iE)|base.B2i32(uint64(asx) < uint64(base.I64_reinterpret_f64(cY)&asw))|(base.B2i32(base.F64_le(cY, avg) == iE)|base.F64_ne(cY, base.F64_trunc(cY)))) == iE {
		goto K0
	}
	m.StepsLeft = c - 1
	bv0 = Fn578(m, cZ, cY)
	a = m.M
	c = m.StepsLeft
	c0 = bv0
c2:
	Tf = 0
	E2 = base.I64_reinterpret_f64(c0)
	asA = E2 & 9223372036854775807
	asB = 9218868437227405312
	if base.B2i32(base.F64_ge(c0, float64(-2.147483648e+09)) == Tf)|(base.B2i32(E2 == int64(-9223372036854775807-1))|base.B2i32(asA == asB)|base.B2i32(uint64(asB) < uint64(asA)))|(base.B2i32(base.F64_le(c0, float64(2.147483647e+09)) == Tf)|base.F64_ne(c0, base.F64_trunc(c0))) != 0 {
		goto K1
	}
	asC = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(c0)) | -541165879296
K2:
	*(*int64)(unsafe.Add(a, uint32(lU))) = asC
	goto c1
KW:
	cY = base.F64_reinterpret_i64(b0)
	goto KX
KY:
	cZ = base.F64_reinterpret_i64(jZ)
	goto KZ
K0:
	asy = base.I64_trunc_sat_f64_s(cY)
	if asy == -1 {
		goto K3
	}
	asz = base.I64_rem_s(base.I64_trunc_sat_f64_s(cZ), asy)
	if asz != 0 {
		c0 = base.F64_convert_i64_s(asz)
		goto c2
	}
K3:
	c0 = base.F64_copysign(float64(0), cZ)
	goto c2
K1:
	asC = E2
	goto K2
c3:
	asU = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = asU
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = asU
	aRu = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aRu - 8
	Tm = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Tm + 1
	aRv = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aRw = int32(*(*uint8)(unsafe.Add(a, uint32(Tm)+1)))
	aa = aRv | aRw
	goto b
K4:
	*(*int64)(unsafe.Add(a, uint32(lV))) = E7
	goto c3
zl:
	m.StepsLeft = c - 1
	aRh = Fn6869(m, d, 4, e)
	a = m.M
	c = m.StepsLeft
	if aRh == 0 {
		goto as
	}
	asG = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.B2i32(uint64(asG) < 18446743536838639616)|base.B2i32(asG&-4294967296 == -493921239040) != 0 {
		goto fw
	}
	goto zm
zn:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(c1)) | -541165879296
	goto fw
zo:
	avh = math.Float64frombits(uint64(0x7ff8000000000000))
	goto zp
zq:
	m.StepsLeft = c - 1
	aRj = Fn6869(m, d, 4, i)
	a = m.M
	c = m.StepsLeft
	if aRj == 0 {
		goto as
	}
	asL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	Tj = base.B2i32(asL&-4294967296 == -493921239040)
	E5 = asL
	goto zr
zs:
	E6 = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(c2)) | -541165879296
	goto zv
zt:
	avi = math.Float64frombits(uint64(0x7ff8000000000000))
	goto zu
zx:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ag
	*(*uint32)(unsafe.Add(a, uint32(b)+528)) = uint32(j0)
	aRl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aRl
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ag
	*(*uint32)(unsafe.Add(a, uint32(b)+436)) = uint32(dL)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b + 428
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 520
	m.StepsLeft = c - 1
	Tl = Fn5373(m, d, ab, ah)
	a = m.M
	c = m.StepsLeft
	if Tl != 0 {
		goto K5
	}
	aRq = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aRr = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aRq))) = aRr
	aRs = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aRt = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aRs))) = aRt
	goto as
zw:
	if asQ == -493921239040 {
		goto zy
	}
	if uint64(j0) < 18446743528248705024 {
		goto K6
	}
	avj = base.F64_convert_i32_s(base.I32_wrap_i64(j0))
K7:
	if uint64(dL) < 18446743528248705024 {
		goto K8
	}
	avk = base.F64_convert_i32_s(base.I32_wrap_i64(dL))
K9:
	m.StepsLeft = c - 1
	hh = Fn1677(m, avj, avk)
	a = m.M
	c = m.StepsLeft
	E7 = base.I64_reinterpret_f64(hh)
	asR = E7 & 9223372036854775807
	asS = 9218868437227405312
	Tk = 0
	if base.B2i32(E7 == int64(-9223372036854775807-1))|base.B2i32(asR == asS)|base.B2i32(uint64(asS) < uint64(asR))|base.B2i32(base.F64_ge(hh, float64(-2.147483648e+09)) == Tk)|(base.B2i32(base.F64_le(hh, float64(2.147483647e+09)) == Tk)|base.F64_ne(hh, base.F64_trunc(hh))) != 0 {
		goto K4
	}
	*(*int64)(unsafe.Add(a, uint32(lV))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(hh)) | -541165879296
	goto c3
K6:
	avj = base.F64_reinterpret_i64(j0)
	goto K7
K8:
	avk = base.F64_reinterpret_i64(dL)
	goto K9
K5:
	*(*int64)(unsafe.Add(a, uint32(lV))) = base.I64_extend_i32_u(Tl) | -493921239040
	aRm = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aRn = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aRm))) = aRn
	aRo = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aRp = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aRo))) = aRp
	goto c3
La:
	if b1&-17179869184 == -532575944704 {
		goto Lb
	}
	if uint64(b1) <= 18446743528248705023 {
		goto Lc
	}
	asW = int64(uint64(b1+498216206336) >> 32)
	if uint64(asW) <= 3 {
		goto Ld
	}
	goto H
zk:
	if asV != -515396075520 {
		goto La
	}
	df = base.B2i32(base.I32_wrap_i64(b1) != 0)
	dg = bE
	goto u
Lb:
	df = 0
	dg = bE
	goto u
Lc:
	avl = base.F64_reinterpret_i64(b1)
	avm = float64(0)
	df = base.F64_gt(avl, avm) | base.F64_lt(avl, avm)
	dg = bE
	goto u
Le:
	iF = base.I32_wrap_i64(b1)
	vD = *(*int32)(unsafe.Add(a, uint32(iF)))
	aRz = int32(*(*uint8)(unsafe.Add(a, uint32(vD)+4)))
	if aRz&48 != 0 {
		vG = vD
		vH = bE
		goto gm
	}
	aRA = *(*int32)(unsafe.Add(a, uint32(iF)+8))
	aRB = *(*int32)(unsafe.Add(a, uint32(aRA)+4))
	if aRB != 25437567 {
		vG = vD
		vH = bE
		goto gm
	}
	To = *(*int32)(unsafe.Add(a, uint32(iF)))
	aRC = int32(*(*uint8)(unsafe.Add(a, uint32(To)+4)))
	if aRC&48 != 0 {
		lW = iF
		goto c4
	}
	fW = iF
	Tp = To
Lf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aRD = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	aRE = *(*int32)(unsafe.Add(a, uint32(aRD)+4))
	if aRE != 25437567 {
		lW = fW
		goto c4
	}
	aRF = *(*int32)(unsafe.Add(a, uint32(fW&-1048576)+4))
	aRG = *(*int32)(unsafe.Add(a, uint32(aRF)+672))
	aRH = *(*int32)(unsafe.Add(a, uint32(Tp)))
	aRI = *(*int32)(unsafe.Add(a, uint32(aRH)))
	if aRG == aRI {
		lW = fW
		goto c4
	}
	bt = *(*int32)(unsafe.Add(a, uint32(fW+16)))
	if bt == 0 {
		goto ad
	}
	vE = bt & -1048576
	aRJ = *(*int32)(unsafe.Add(a, uint32(vE)))
	if aRJ != 0 {
		goto ad
	}
	Tq = vE - -64
	aRK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Tq+int32(uint32(bt)>>6)&16380-256)))))
	Tr = int32(uint32(bt) >> 3)
	if int32(uint32(aRK)>>(uint(Tr)%32))&1 != 0 {
		goto ad
	}
	vF = *(*int32)(unsafe.Add(a, uint32(vE)+32))
	aRL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(vF)+8))))
	if aRL != 0 {
		goto Lg
	}
	aRP = *(*int32)(unsafe.Add(a, uint32(vF)+12))
	if aRP == 1 {
		goto ad
	}
	Tv = 1
	Tw = Tr&131071 + Tv
	aRQ = 0
	aRR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Tq+int32(uint32(Tw)>>3)&32764-256)))))
	if int32(uint32(aRR)>>(uint(Tw)%32))&Tv == aRQ {
		goto ad
	}
	m.StepsLeft = c - 1
	Fn3593(m, bt)
	a = m.M
	c = m.StepsLeft
ad:
	Tx = *(*int32)(unsafe.Add(a, uint32(bt)))
	aRS = int32(*(*uint8)(unsafe.Add(a, uint32(Tx)+4)))
	if aRS&48 == 0 {
		fW = bt
		Tp = Tx
		goto Lf
	}
	lW = bt
c4:
	aRT = *(*int32)(unsafe.Add(a, uint32(lW)))
	aRU = *(*int32)(unsafe.Add(a, uint32(b)+408))
	vG = aRT
	vH = aRU
gm:
	aRV = *(*int32)(unsafe.Add(a, uint32(vG)))
	aRW = *(*int32)(unsafe.Add(a, uint32(aRV)))
	aRX = int32(*(*uint8)(unsafe.Add(a, uint32(aRW)+4)))
	df = base.B2i32(aRX&64 == 0)
	dg = vH
	goto u
Ld:
	Tn = 1
	switch base.I32_wrap_i64(asW) - Tn {
	case 0:
	case 1:
		goto Lh
	case 2:
		df = Tn
		dg = bE
		goto u
	default:
		goto Le
	}
	aRy = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b1))+4))
	df = base.B2i32(aRy != 0)
	dg = bE
	goto u
Lh:
	aRx = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b1))+4))
	df = base.B2i32(aRx != 0)
	dg = bE
	goto u
Lg:
	aRM = *(*int32)(unsafe.Add(a, uint32(vF)+4))
	Ts = 7
	Tt = bt & Ts
	if Tt == Ts {
		goto Li
	}
	Tu = Tt
Lj:
	m.StepsLeft = c - 1
	Fn3508(m, aRM, bt&-8, Tu)
	a = m.M
	c = m.StepsLeft
	goto ad
Li:
	aRN = int32(*(*uint8)(unsafe.Add(a, uint32(bt&-4096)+4)))
	aRO = *(*int32)(unsafe.Add(a, uint32(aRN<<2)+uint32(_consts[3])))
	Tu = aRO
	goto Lj
zg:
	m.StepsLeft = c - 1
	aR1 = Fn1810(m, d, iG)
	a = m.M
	c = m.StepsLeft
	if aR1 == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	btK = *(*int64)(unsafe.Add(a, uint32(iG)))
	oV = btK
	goto zh
zi:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ag
	aR2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aR2
	TA = base.I32_wrap_i64(oV)
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = TA
	aR3 = int32(*(*uint8)(unsafe.Add(a, uint32(TA))))
	if aR3&8 != 0 {
		goto Lk
	}
	m.StepsLeft = c - 1
	aR5 = Fn5362(m, d, ab, 1)
	a = m.M
	c = m.StepsLeft
	vI = aR5
Ll:
	if vI != 0 {
		goto Lm
	}
	aR8 = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aR9 = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aR8))) = aR9
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
Lk:
	m.StepsLeft = c - 1
	aR4 = Fn5363(m, d, ab, 0)
	a = m.M
	c = m.StepsLeft
	vI = aR4
	goto Ll
Lm:
	*(*int64)(unsafe.Add(a, uint32(iG))) = base.I64_extend_i32_u(vI) | -493921239040
	aR6 = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aR7 = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aR6))) = aR7
	goto zj
y5:
	if g6&2147483647 == 0 {
		dM = g6
		goto ct
	}
	Fb = (0-g6)&4294967295 | -541165879296
	goto fu
y6:
	m.StepsLeft = c - 1
	aSd = Fn6869(m, d, 4, ef)
	a = m.M
	c = m.StepsLeft
	if aSd == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	E9 = *(*int64)(unsafe.Add(a, uint32(ef)))
	if base.B2i32(uint64(E9) < 18446743536838639616)|base.B2i32(E9&-4294967296 == -493921239040) != 0 {
		dM = E9
		goto ct
	}
	goto y7
y8:
	Fa = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(c3)) | -541165879296
	goto zb
y9:
	avn = math.Float64frombits(uint64(0x7ff8000000000000))
	goto za
zc:
	vK = base.I32_wrap_i64(dM)
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = vK
	aSf = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aSf
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ag
	aSg = *(*int32)(unsafe.Add(a, uint32(vK)+4))
	if aSg != 0 {
		goto Ln
	}
	TO = vK
Lo:
	*(*int64)(unsafe.Add(a, uint32(ef))) = base.I64_extend_i32_u(TO) | -493921239040
	aSs = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aSt = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aSs))) = aSt
	goto zf
Lp:
	aSu = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aSv = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aSu))) = aSv
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
Ln:
	TC = *(*int32)(unsafe.Add(a, uint32(ab)))
	TD = *(*int32)(unsafe.Add(a, uint32(TC)+4))
	if TD == 0 {
		goto Lq
	}
	aSn = *(*int32)(unsafe.Add(a, uint32(TC)))
	TJ = 0
	m.StepsLeft = c - 1
	iJ = Fn5350(m, d, TD, int32(uint32(aSn&8)>>3), TJ)
	a = m.M
	c = m.StepsLeft
	if iJ == TJ {
		goto Lr
	}
	TK = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	vN = *(*int32)(unsafe.Add(a, uint32(ab)))
	lX = *(*int32)(unsafe.Add(a, uint32(vN)+4))
	if TK == lX {
		goto Ls
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	if eg == 0 {
		goto Lp
	}
	aSq = *(*int32)(unsafe.Add(a, uint32(eg)))
	aSr = aSq ^ 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(eg))), uint32(aSr))
	TO = eg
	goto Lo
Lq:
	iH = *(*int32)(unsafe.Add(a, uint32(d)+84))
	aSh = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+1313)))
	if aSh != 0 {
		goto Lt
	}
	m.StepsLeft = c - 1
	aSm = Fn3396(m, d, 42)
	a = m.M
	c = m.StepsLeft
	dh = aSm
c5:
	if dh == 0 {
		goto Lu
	}
	*(*int64)(unsafe.Add(a, uint32(dh)+8)) = 0
	TI = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dh))), uint32(TI))
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = TI
	eg = dh
	goto bD
Lt:
	vL = iH + 1424
	iI = *(*int32)(unsafe.Add(a, uint32(d)+80))
	aSi = *(*int32)(unsafe.Add(a, uint32(iI)+4))
	vM = *(*int32)(unsafe.Add(a, uint32(iI)))
	TE = vM + 24
	if !(uint32(TE) <= uint32(aSi)) {
		m.StepsLeft = c - 1
		aSl = Fn3395(m, d, 1, 42, 16, vL)
		a = m.M
		c = m.StepsLeft
		dh = aSl
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(iI))) = TE
	TF = 1
	*(*int32)(unsafe.Add(a, uint32(vM))) = vL | TF
	aSj = *(*int32)(unsafe.Add(a, uint32(iH)+1440))
	TG = aSj + TF
	*(*int32)(unsafe.Add(a, uint32(iH)+1440)) = TG
	TH = vM + 8
	if TG != 200 {
		dh = TH
		goto c5
	}
	aSk = *(*int32)(unsafe.Add(a, uint32(iI)+156))
	*(*int32)(unsafe.Add(a, uint32(iH)+1432)) = aSk
	*(*int32)(unsafe.Add(a, uint32(iI)+156)) = vL
	dh = TH
	goto c5
Lu:
	eg = 0
	goto bD
Lr:
	eg = 0
	goto bD
Ls:
	if lX == 0 {
		goto gn
	}
	TL = lX << 2
	if TL == 0 {
		goto gn
	}
	aSo = *(*int32)(unsafe.Add(a, uint32(iJ)+8))
	if uint32(TK) < 3 {
		goto Lv
	}
	vO = aSo
Lw:
	if vO != 0 {
		goto Lx
	}
	TM = 4
Ly:
	aSp = *(*int32)(unsafe.Add(a, uint32(vN)+8))
	if uint32(lX) < 3 {
		goto Lz
	}
	vP = aSp
LA:
	if vP != 0 {
		goto LB
	}
	TN = 4
LC:
	base.MemoryCopy(m, TM, TN, TL)
gn:
	eg = iJ
	goto bD
Lv:
	vO = iJ + 8
	goto Lw
Lx:
	TM = vO
	goto Ly
Lz:
	vP = vN + 8
	goto LA
LB:
	TN = vP
	goto LC
zd:
	kd = base.F64_reinterpret_i64(dM)
	goto ze
y2:
	*(*int64)(unsafe.Add(a, uint32(lY))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(c4)) | -541165879296
	goto ft
y3:
	avo = math.Float64frombits(uint64(0x7ff8000000000000))
	goto y4
yY:
	vT = TS
	goto yZ
y0:
	TT = vT
	goto y1
yS:
	vV = T3
	goto yT
yU:
	T4 = vV
	goto yV
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
yW:
	m.StepsLeft = c - 1
	aSR = Fn5176(m, d, T2, j, b+274)
	a = m.M
	c = m.StepsLeft
	if aSR == 0 {
		goto fs
	}
	goto yX
yQ:
	m.StepsLeft = c - 1
	aSZ = Fn5178(m, d, T8, T7, b+273)
	a = m.M
	c = m.StepsLeft
	if aSZ != 0 {
		goto yR
	}
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
c6:
	aTu = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aTv = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aTu))) = aTv
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = -523986010112
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
yE:
	*(*int64)(unsafe.Add(a, uint32(vW))) = j1
	goto yP
LD:
	m.StepsLeft = c - 1
	aTp = Fn6727(m, d, i, ab)
	a = m.M
	c = m.StepsLeft
	if aTp == 0 {
		goto c6
	}
	goto fr
LE:
	l5 = base.I32_wrap_i64(j1) | 4
	goto cq
yF:
	if oW == -485331304448 {
		goto LE
	}
	if oW != -498216206336 {
		goto LD
	}
	vX = 0
	aS7 = m.G0
	bF = aS7 - 16
	m.G0 = bF
	btO = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = btO
	*(*int32)(unsafe.Add(a, uint32(bF))) = d + 52
	aS8 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = aS8
	Ua = bF + 8
	m.StepsLeft = c - 1
	aS9 = Fn6869(m, d, 3, Ua)
	a = m.M
	c = m.StepsLeft
	if aS9 == vX {
		fZ = vX
		goto aD
	}
	oX = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	Fc = oX & -4294967296
	if Fc != -541165879296 {
		goto LF
	}
	Ul = base.I32_wrap_i64(oX)
	if Ul < 0 {
		goto gp
	}
	v4 = 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = Ul<<(uint(v4)%32) | v4
	fZ = v4
aD:
	aTh = *(*int32)(unsafe.Add(a, uint32(bF)))
	aTi = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	*(*int32)(unsafe.Add(a, uint32(aTh))) = aTi
	m.G0 = bF + 16
	if fZ != 0 {
		goto fr
	}
	goto c6
gp:
	m.StepsLeft = c - 1
	aTg = Fn6727(m, d, Ua, ab)
	a = m.M
	c = m.StepsLeft
	fZ = aTg
	goto aD
LG:
	*(*int32)(unsafe.Add(a, uint32(ab))) = base.I32_wrap_i64(oX) | 4
	fZ = 1
	goto aD
LF:
	if Fc == -485331304448 {
		goto LG
	}
	if Fc != -489626271744 {
		goto gp
	}
	vY = base.I32_wrap_i64(oX)
	Ub = *(*int32)(unsafe.Add(a, uint32(vY)))
	if Ub&8 == 0 {
		goto LH
	}
	fX = Ub
	fY = vY
LI:
	if fX&512 == 0 {
		v3 = fY
		goto gq
	}
	if fX&2048 != 0 {
		goto LJ
	}
	aTb = *(*int32)(unsafe.Add(a, uint32(fY)+8))
	if fX&64 != 0 {
		goto LK
	}
	eh = aTb
LL:
	lZ = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	if fX&1024 != 0 {
		goto LM
	}
	aTe = int32(*(*uint16)(unsafe.Add(a, uint32(eh))))
	Ug = (aTe + 208) & 255
	if uint32(lZ) < 2 {
		l2 = Ug
		goto c7
	}
	Uh = Ug
	v1 = eh + 2
LN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aTf = int32(*(*uint16)(unsafe.Add(a, uint32(v1))))
	Ui = Uh*10 + (aTf+208)&255
	Uj = v1 + 2
	if uint32(Uj) < uint32(eh+lZ<<1) {
		Uh = Ui
		v1 = Uj
		goto LN
	}
	v2 = Ui
LO:
	if v2 < 0 {
		v3 = fY
		goto gq
	}
	l2 = v2
c7:
	Uk = 1
	v3 = l2<<(uint(Uk)%32) | Uk
gq:
	*(*int32)(unsafe.Add(a, uint32(ab))) = v3
	fZ = 1
	goto aD
LH:
	m.StepsLeft = c - 1
	vZ = Fn6706(m, d, vY)
	a = m.M
	c = m.StepsLeft
	if vZ == 0 {
		fZ = vX
		goto aD
	}
	aTa = *(*int32)(unsafe.Add(a, uint32(vZ)))
	fX = aTa
	fY = vZ
	goto LI
LJ:
	l2 = int32(uint32(fX) >> 16)
	goto c7
LK:
	eh = fY + 8
	goto LL
LM:
	aTc = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	Uc = (aTc - 48) & 255
	if uint32(lZ) < 2 {
		l2 = Uc
		goto c7
	}
	Ud = Uc
	v0 = eh + 1
LP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aTd = int32(*(*uint8)(unsafe.Add(a, uint32(v0))))
	Ue = Ud*10 + (aTd-48)&255
	Uf = v0 + 1
	if uint32(Uf) < uint32(eh+lZ) {
		Ud = Ue
		v0 = Uf
		goto LP
	}
	v2 = Ue
	goto LO
yG:
	m.StepsLeft = c - 1
	v6 = Fn6706(m, d, v5)
	a = m.M
	c = m.StepsLeft
	if v6 == 0 {
		goto c6
	}
	aTj = *(*int32)(unsafe.Add(a, uint32(v6)))
	f0 = aTj
	f1 = v6
	goto yH
yI:
	l4 = int32(uint32(f0) >> 16)
	goto cr
yJ:
	ei = f1 + 8
	goto yK
yL:
	aTl = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	Un = (aTl - 48) & 255
	if uint32(l3) < 2 {
		l4 = Un
		goto cr
	}
	Uo = Un
	v7 = ei + 1
LQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aTm = int32(*(*uint8)(unsafe.Add(a, uint32(v7))))
	Up = Uo*10 + (aTm-48)&255
	Uq = v7 + 1
	if uint32(Uq) < uint32(ei+l3) {
		Uo = Up
		v7 = Uq
		goto LQ
	}
	v9 = Up
	goto yN
yO:
	oY = base.I64_extend_i32_u(iK) | -489626271744
	goto cs
gr:
	if base.B2i32(aK == 25511560)|base.B2i32(aK == 25511672)|base.B2i32(aK == 25511648)|(UM|UN) != 0 {
		goto LR
	}
	aUa = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+4)))
	if aUa&48 != 0 {
		goto gs
	}
	aUb = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if aUb != 25500332 {
		goto gs
	}
	aUc = *(*int32)(unsafe.Add(a, uint32(aV+24)))
	aV = aUc
	goto bk
fp:
	UM = base.B2i32(aK == 25511584) | base.B2i32(aK == 25511464) | base.B2i32(aK == 25511488) | base.B2i32(aK == 25511512) | base.B2i32(aK == 25511536)
	UN = base.B2i32(aK == 25511608)
	if UM|(UN|base.B2i32(aK == 25511560)|(base.B2i32(aK == 25511672)|base.B2i32(aK == 25511648))) != 0 {
		goto LS
	}
	aT2 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+4)))
	if aT2&48 == 0 {
		goto LT
	}
LU:
	aT4 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+6)))
	if aT4&2 != 0 {
		goto LV
	}
	aT5 = *(*int32)(unsafe.Add(a, uint32(wa)+4))
	aT6 = *(*int32)(unsafe.Add(a, uint32(aT5)+72))
	UO = aT6
LW:
	if UO != 0 {
		goto gr
	}
LV:
	aT7 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+6)))
	if aT7&2 == 0 {
		wb = aV
		goto fq
	}
	aT8 = *(*int32)(unsafe.Add(a, uint32(aV+56)))
	UP = *(*int32)(unsafe.Add(a, uint32(aT8)+840))
	if UP != 0 {
		goto LX
	}
	UQ = aV
LY:
	wb = UQ
	goto fq
LS:
	aT1 = *(*int32)(unsafe.Add(a, uint32(aV+16)))
	UO = aT1
	goto LW
LT:
	aT3 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if aT3 == 25500332 {
		goto gr
	}
	goto LU
LX:
	UQ = UP
	goto LY
LR:
	aT9 = *(*int32)(unsafe.Add(a, uint32(aV+16)))
	aV = aT9
	goto bk
gs:
	aUd = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+6)))
	if aUd&2 != 0 {
		aV = 0
		goto bk
	}
	aUe = *(*int32)(unsafe.Add(a, uint32(wa)+4))
	aUf = *(*int32)(unsafe.Add(a, uint32(aUe)+72))
	aV = aUf
	goto bk
yD:
	aUj = int32(*(*uint8)(unsafe.Add(a, uint32(wc)+1)))
	aUk = m.G0
	di = aUk - 48
	m.G0 = di
	switch aUj {
	case 0:
		goto LZ
	case 1:
		goto L0
	case 2:
		goto L1
	case 3:
		goto L2
	case 4:
		goto L3
	case 5:
		goto L4
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604345
	base.Wasm_trap_unreachable()
	for {
	}
L5:
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
ae:
	m.G0 = di + 48
	goto L5
LZ:
	*(*int32)(unsafe.Add(a, uint32(di))) = 8407075
	m.StepsLeft = c - 1
	Fn1069(m, d, 73, di)
	a = m.M
	c = m.StepsLeft
	goto ae
L4:
	m.StepsLeft = c - 1
	Fn1069(m, d, 86, 0)
	a = m.M
	c = m.StepsLeft
	goto ae
L3:
	m.StepsLeft = c - 1
	Fn1069(m, d, 685, 0)
	a = m.M
	c = m.StepsLeft
	goto ae
L2:
	m.StepsLeft = c - 1
	Fn1069(m, d, 72, 0)
	a = m.M
	c = m.StepsLeft
	goto ae
L1:
	*(*int32)(unsafe.Add(a, uint32(di)+32)) = 8401871
	m.StepsLeft = c - 1
	Fn1069(m, d, 73, di+32)
	a = m.M
	c = m.StepsLeft
	goto ae
L0:
	*(*int32)(unsafe.Add(a, uint32(di)+16)) = 8469615
	m.StepsLeft = c - 1
	Fn1069(m, d, 73, di+16)
	a = m.M
	c = m.StepsLeft
	goto ae
yA:
	US = base.I32_wrap_i64(oZ)
	goto yB
yC:
	m.StepsLeft = c - 1
	Fn11038(m, d, 80, 0, 1)
	a = m.M
	c = m.StepsLeft
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
yx:
	UU = base.I32_wrap_i64(as7)
	goto yy
yz:
	m.StepsLeft = c - 1
	Fn11038(m, d, 650, 0, 1)
	a = m.M
	c = m.StepsLeft
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
fo:
	*(*int64)(unsafe.Add(a, uint32(UW))) = atc
	l8 = 1
	goto cp
fn:
	Fd = *(*int64)(unsafe.Add(a, uint32(e)))
	atb = Fd & -4294967296
	UY = 0
	if base.B2i32(base.I32_wrap_i64(Fd) == UY)|base.B2i32(atb != -506806140928) == UY {
		goto L6
	}
	if atb == -506806140928 {
		goto L7
	}
	atc = Fd
	goto fo
yw:
	*(*int64)(unsafe.Add(a, uint32(we))) = -523986010112
	goto fn
L6:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	UZ = 0
	m.StepsLeft = c - 1
	Fn11038(m, d, 80, UZ, 1)
	a = m.M
	c = m.StepsLeft
	l8 = UZ
	goto cp
ys:
	wh = U3
	goto yt
yu:
	U4 = wh
	goto yv
yi:
	wk = U9
	goto yj
yk:
	Va = wk
	goto yl
co:
	Vh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = Vh
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Vh
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
ym:
	l9 = base.I32_wrap_i64(Fe)
	goto yo
yn:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = Vb
	aUL = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aUL
	m.StepsLeft = c - 1
	Fn6735(m, d, wl, -1, b+528)
	a = m.M
	c = m.StepsLeft
	aUM = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aUN = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aUM))) = aUN
	goto co
L8:
	m.StepsLeft = c - 1
	aUV = m.T0[Vd].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, f, e, ab, wi)
	a = m.M
	c = m.StepsLeft
	Ve = aUV
	goto yr
yp:
	Vd = *(*int32)(unsafe.Add(a, uint32(Vc)+12))
	if Vd != 0 {
		goto L8
	}
	goto yq
ye:
	wn = Vk
	goto yf
yg:
	Vl = wn
	goto yh
ya:
	wp = Vp
	goto yb
yc:
	Vq = wp
	goto yd
x9:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
x2:
	wr = Vz
	goto x3
x4:
	VA = wr
	goto x5
c8:
	VE = *(*int32)(unsafe.Add(a, uint32(b)+408))
	VF = 8
	btY = *(*int64)(unsafe.Add(a, uint32(VE-VF)))
	*(*int64)(unsafe.Add(a, uint32(VE-16))) = btY
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	VG = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = VG + 5
	aVD = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aVD - VF
	aVE = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aVF = int32(*(*uint8)(unsafe.Add(a, uint32(VG)+5)))
	aa = aVE | aVF
	goto b
x6:
	ma = base.I32_wrap_i64(Ff)
	goto x8
x7:
	m.StepsLeft = c - 1
	Fn6735(m, d, iM, -2, g)
	a = m.M
	c = m.StepsLeft
	goto bj
fm:
	if aVu != 79 {
		goto c8
	}
	aVB = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if aVB == 0 {
		goto c8
	}
	m.StepsLeft = c - 1
	aVC = Fn1070(m, b+520, d, f, g)
	a = m.M
	c = m.StepsLeft
	if aVC != 0 {
		goto c8
	}
	goto bj
fl:
	m.StepsLeft = c - 1
	aVA = Fn7013(m, d, f, g, VB, iM, b+520)
	a = m.M
	c = m.StepsLeft
	if aVA == 0 {
		goto bj
	}
	goto fm
xV:
	wu = VJ
	goto xW
xX:
	VK = wu
	goto xY
c9:
	VP = *(*int32)(unsafe.Add(a, uint32(b)+408))
	btZ = *(*int64)(unsafe.Add(a, uint32(VP-8)))
	*(*int64)(unsafe.Add(a, uint32(VP-24))) = btZ
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	VQ = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = VQ + 5
	aVS = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aVS - 16
	aVT = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aVU = int32(*(*uint8)(unsafe.Add(a, uint32(VQ)+5)))
	aa = aVT | aVU
	goto b
xZ:
	mb = base.I32_wrap_i64(Fg)
	goto x1
x0:
	m.StepsLeft = c - 1
	Fn6735(m, d, wv, -2, g)
	a = m.M
	c = m.StepsLeft
	goto bi
fk:
	if aVJ != 93 {
		goto c9
	}
	aVQ = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if aVQ == 0 {
		goto c9
	}
	m.StepsLeft = c - 1
	aVR = Fn1070(m, b+520, d, f, g)
	a = m.M
	c = m.StepsLeft
	if aVR != 0 {
		goto c9
	}
	goto bi
fj:
	m.StepsLeft = c - 1
	aVP = Fn7013(m, d, f, g, VL, VM, b+520)
	a = m.M
	c = m.StepsLeft
	if aVP == 0 {
		goto bi
	}
	goto fk
da:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	aYk = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aYk - 8
	XC = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = XC + 1
	aYl = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aYm = int32(*(*uint8)(unsafe.Add(a, uint32(XC)+1)))
	aa = aYl | aYm
	goto b
xP:
	if atd != -489626271744 {
		goto bE
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(bG)))
	ate = g7 & -4294967296
	if ate == -541165879296 {
		goto L9
	}
	if 18446743528248705023 < uint64(g7) {
		goto db
	}
	pu = base.F64_reinterpret_i64(g7)
	VT = 0
	if base.B2i32(base.F64_ge(pu, float64(-2.147483648e+09)) == VT)|base.B2i32(9218868437227405311 < uint64(g7&9223372036854775807))|base.B2i32(base.F64_le(pu, float64(2.147483647e+09)) == VT) != 0 {
		goto db
	}
	ww = base.I32_trunc_sat_f64_s(pu)
	if ww < 0 {
		goto db
	}
	if base.F64_eq(pu, base.F64_convert_i32_s(ww)) != 0 {
		ej = ww
		goto gt
	}
db:
	if ate != -489626271744 {
		goto bE
	}
	VU = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g7))))
	if VU&2048 == 0 {
		goto bE
	}
	ej = int32(uint32(VU) >> 16)
gt:
	iN = base.I32_wrap_i64(o0)
	aVV = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	if uint32(ej) < uint32(aVV) {
		goto Ma
	}
bE:
	m.StepsLeft = c - 1
	iO = Fn6873(m, d, e, -2, bG)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = iO
	aVW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 428
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = aVW
	if iO == 0 {
		goto ak
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(bG)))
	atf = g8 & -4294967296
	if atf != -541165879296 {
		goto Mb
	}
	VV = base.I32_wrap_i64(g8)
	if 0 <= VV {
		me = VV
		goto dc
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 2
	aWG = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aWG
	o1 = *(*int64)(unsafe.Add(a, uint32(bG)))
	j2 = o1 & -4294967296
	if j2 <= -489626271745 {
		goto Mc
	}
	if j2 == -485331304448 {
		goto Md
	}
	if j2 != -489626271744 {
		goto dd
	}
	wP = base.I32_wrap_i64(o1)
	WB = *(*int32)(unsafe.Add(a, uint32(wP)))
	if WB&8 == 0 {
		goto Me
	}
	f6 = WB
	f7 = wP
Mf:
	if f6&512 == 0 {
		iT = f7
		goto bF
	}
	if f6&2048 != 0 {
		goto Mg
	}
	aWU = *(*int32)(unsafe.Add(a, uint32(f7)+8))
	if f6&64 != 0 {
		goto Mh
	}
	eo = aWU
Mi:
	mi = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	if f6&1024 != 0 {
		goto Mj
	}
	aWX = int32(*(*uint16)(unsafe.Add(a, uint32(eo))))
	WG = (aWX + 208) & 255
	if uint32(mi) < 2 {
		mj = WG
		goto de
	}
	WH = WG
	wS = eo + 2
Mk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aWY = int32(*(*uint16)(unsafe.Add(a, uint32(wS))))
	WI = WH*10 + (aWY+208)&255
	WJ = wS + 2
	if uint32(WJ) < uint32(eo+mi<<1) {
		WH = WI
		wS = WJ
		goto Mk
	}
	wT = WI
Ml:
	if wT < 0 {
		iT = f7
		goto bF
	}
	mj = wT
de:
	WK = 1
	iT = mj<<(uint(WK)%32) | WK
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iT
gu:
	aW0 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	aW1 = *(*int32)(unsafe.Add(a, uint32(aW0)))
	aW2 = *(*int32)(unsafe.Add(a, uint32(aW1)))
	aW3 = *(*int32)(unsafe.Add(a, uint32(aW2)))
	WN = *(*int32)(unsafe.Add(a, uint32(aW3)+20))
	if WN != 0 {
		goto Mm
	}
Mn:
	m.StepsLeft = c - 1
	aW4 = Fn6978(m, d, ah, e, ab, aL)
	a = m.M
	c = m.StepsLeft
	if aW4 == 0 {
		goto aE
	}
Mo:
	aW6 = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aW7 = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aW6))) = aW7
aF:
	aXd = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aXe = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aXd))) = aXe
	goto da
Mp:
	m.StepsLeft = c - 1
	aXa = m.T0[Wb].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, ah, e, ab, aL)
	a = m.M
	c = m.StepsLeft
	aXb = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aXc = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aXb))) = aXc
	if aXa == 0 {
		goto ak
	}
	goto aF
Mq:
	if md&8 == 0 {
		goto Mr
	}
	f2 = md
	iS = wD
Ms:
	if f2&512 != 0 {
		goto Mt
	}
	Wn = *(*int32)(unsafe.Add(a, uint32(b)+436))
	aWB = *(*int32)(unsafe.Add(a, uint32(Wn)))
	aWC = *(*int32)(unsafe.Add(a, uint32(aWB)))
	aWD = *(*int32)(unsafe.Add(a, uint32(aWC)))
	Wo = *(*int32)(unsafe.Add(a, uint32(aWD)+20))
	if Wo != 0 {
		goto Mu
	}
Mv:
	m.StepsLeft = c - 1
	aWF = Fn7011(m, d, Wn, iS, aL)
	a = m.M
	c = m.StepsLeft
	if aWF != 0 {
		goto aF
	}
	goto D
dc:
	aWd = *(*int32)(unsafe.Add(a, uint32(iO)))
	aWe = *(*int32)(unsafe.Add(a, uint32(aWd)))
	aWf = *(*int32)(unsafe.Add(a, uint32(aWe)))
	V4 = *(*int32)(unsafe.Add(a, uint32(aWf)+20))
	if V4 == 0 {
		goto gv
	}
	aWg = *(*int32)(unsafe.Add(a, uint32(V4)+12))
	if aWg == 0 {
		goto gv
	}
	V5 = 1
	V8 = me<<(uint(V5)%32) | V5
	V9 = iO
Mw:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = V8
	aWj = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aWj
	aWk = *(*int32)(unsafe.Add(a, uint32(V9)))
	aWl = *(*int32)(unsafe.Add(a, uint32(aWk)))
	aWm = *(*int32)(unsafe.Add(a, uint32(aWl)))
	Wa = *(*int32)(unsafe.Add(a, uint32(aWm)+20))
	if Wa != 0 {
		goto Mx
	}
My:
	m.StepsLeft = c - 1
	aWn = Fn6978(m, d, ah, e, ab, aL)
	a = m.M
	c = m.StepsLeft
	aWo = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aWp = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aWo))) = aWp
	if aWn == 0 {
		goto ak
	}
	goto aF
Mb:
	if 18446743528248705023 < uint64(g8) {
		goto df
	}
	pv = base.F64_reinterpret_i64(g8)
	V3 = 0
	if base.B2i32(base.F64_ge(pv, float64(-2.147483648e+09)) == V3)|base.B2i32(9218868437227405311 < uint64(g8&9223372036854775807))|base.B2i32(base.F64_le(pv, float64(2.147483647e+09)) == V3) != 0 {
		goto df
	}
	wC = base.I32_trunc_sat_f64_s(pv)
	if wC < 0 {
		goto df
	}
	if base.F64_eq(pv, base.F64_convert_i32_s(wC)) != 0 {
		me = wC
		goto dc
	}
df:
	if atf != -489626271744 {
		goto D
	}
	wD = base.I32_wrap_i64(g8)
	md = *(*int32)(unsafe.Add(a, uint32(wD)))
	if md&2048 == 0 {
		goto Mq
	}
	me = int32(uint32(md) >> 16)
	goto dc
Ma:
	aVX = *(*int32)(unsafe.Add(a, uint32(d)+112))
	aVY = *(*int32)(unsafe.Add(a, uint32(aVX)+uint32(_consts[14])))
	aVZ = int32(*(*uint8)(unsafe.Add(a, uint32(iN))))
	if aVZ&16 != 0 {
		ek = iN
		mc = ej
		goto gw
	}
	VW = *(*int32)(unsafe.Add(a, uint32(iN)+8))
	VX = *(*int32)(unsafe.Add(a, uint32(VW)+4))
	if uint32(ej) < uint32(VX) {
		goto Mz
	}
	aV0 = *(*int32)(unsafe.Add(a, uint32(iN)+12))
	ek = aV0
	mc = ej - VX
gw:
	VY = *(*int32)(unsafe.Add(a, uint32(ek)))
	if VY&16 == 0 {
		goto MA
	}
	wx = VY
MB:
	aV3 = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	if wx&64 != 0 {
		goto MC
	}
	wy = aV3
MD:
	if wx&1024 == 0 {
		goto ME
	}
	aV8 = int32(*(*uint8)(unsafe.Add(a, uint32(wy+mc))))
	V2 = aV8
MF:
	aV9 = *(*int32)(unsafe.Add(a, uint32(aVY+V2<<2)+uint32(_consts[15])))
	iR = aV9
dg:
	if iR == 0 {
		goto b3
	}
	*(*int64)(unsafe.Add(a, uint32(aL))) = base.I64_extend_i32_u(iR) | -489626271744
	goto da
L9:
	VS = base.I32_wrap_i64(g7)
	if 0 <= VS {
		ej = VS
		goto gt
	}
	goto bE
Mz:
	ek = VW
	mc = ej
	goto gw
MA:
	m.StepsLeft = c - 1
	aV1 = Fn5955(m, ek, d)
	a = m.M
	c = m.StepsLeft
	if aV1 != 0 {
		aV2 = *(*int32)(unsafe.Add(a, uint32(ek)))
		wx = aV2
		goto MB
	}
	iR = 0
	goto dg
MC:
	wy = ek + 8
	goto MD
bG:
	if dj == 0 {
		goto MG
	}
	aWc = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dj))), uint32(aWc))
	*(*uint16)(unsafe.Add(a, uint32(dj)+8)) = uint16(wz)
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = 1
	iR = dj
	goto dg
MH:
	m.StepsLeft = c - 1
	aWb = Fn3396(m, d, 44)
	a = m.M
	c = m.StepsLeft
	dj = aWb
	goto bG
MI:
	m.StepsLeft = c - 1
	aWa = Fn3395(m, d, 2, 44, 16, wA)
	a = m.M
	c = m.StepsLeft
	dj = aWa
	goto bG
ME:
	wz = int32(*(*uint16)(unsafe.Add(a, uint32(wy+mc<<1))))
	if uint32(wz) < 256 {
		V2 = wz
		goto MF
	}
	iP = *(*int32)(unsafe.Add(a, uint32(d)+84))
	aV4 = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+1312)))
	if aV4 == 0 {
		goto MH
	}
	wA = iP + 1448
	iQ = *(*int32)(unsafe.Add(a, uint32(d)+80))
	aV5 = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	wB = *(*int32)(unsafe.Add(a, uint32(iQ)))
	VZ = wB + 24
	if uint32(aV5) < uint32(VZ) {
		goto MI
	}
	*(*int32)(unsafe.Add(a, uint32(iQ))) = VZ
	*(*int32)(unsafe.Add(a, uint32(wB))) = wA | 2
	aV6 = *(*int32)(unsafe.Add(a, uint32(iP)+1464))
	V0 = aV6 + 1
	*(*int32)(unsafe.Add(a, uint32(iP)+1464)) = V0
	V1 = wB + 8
	if V0 != 200 {
		dj = V1
		goto bG
	}
	aV7 = *(*int32)(unsafe.Add(a, uint32(iQ)+156))
	*(*int32)(unsafe.Add(a, uint32(iP)+1456)) = aV7
	*(*int32)(unsafe.Add(a, uint32(iQ)+156)) = wA
	dj = V1
	goto bG
MG:
	iR = 0
	goto dg
gv:
	V6 = 1
	V7 = me<<(uint(V6)%32) | V6
	m.StepsLeft = c - 1
	aWh = Fn7011(m, d, iO, V7, aL)
	a = m.M
	c = m.StepsLeft
	if aWh != 0 {
		goto aF
	}
	aWi = *(*int32)(unsafe.Add(a, uint32(b)+436))
	V8 = V7
	V9 = aWi
	goto Mw
Mx:
	Wb = *(*int32)(unsafe.Add(a, uint32(Wa)+12))
	if Wb != 0 {
		goto Mp
	}
	goto My
Mr:
	m.StepsLeft = c - 1
	wE = Fn6706(m, d, wD)
	a = m.M
	c = m.StepsLeft
	if wE == 0 {
		goto ak
	}
	aWq = *(*int32)(unsafe.Add(a, uint32(wE)))
	f2 = aWq
	iS = wE
	goto Ms
Mt:
	if f2&2048 != 0 {
		goto MJ
	}
	aWr = *(*int32)(unsafe.Add(a, uint32(iS)+8))
	if f2&64 != 0 {
		goto MK
	}
	el = aWr
ML:
	mf = *(*int32)(unsafe.Add(a, uint32(iS)+4))
	if f2&1024 != 0 {
		goto MM
	}
	aWu = int32(*(*uint16)(unsafe.Add(a, uint32(el))))
	Wg = (aWu + 208) & 255
	if uint32(mf) < 2 {
		em = Wg
		goto bH
	}
	Wh = Wg
	wG = el + 2
MN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aWv = int32(*(*uint16)(unsafe.Add(a, uint32(wG))))
	Wi = Wh*10 + (aWv+208)&255
	Wj = wG + 2
	if uint32(Wj) < uint32(el+mf<<1) {
		Wh = Wi
		wG = Wj
		goto MN
	}
	em = Wi
bH:
	Wk = *(*int32)(unsafe.Add(a, uint32(b)+436))
	aWw = *(*int32)(unsafe.Add(a, uint32(Wk)))
	aWx = *(*int32)(unsafe.Add(a, uint32(aWw)))
	aWy = *(*int32)(unsafe.Add(a, uint32(aWx)))
	Wl = *(*int32)(unsafe.Add(a, uint32(aWy)+20))
	if Wl == 0 {
		goto MO
	}
	if em < 0 {
		goto D
	}
	aWz = *(*int32)(unsafe.Add(a, uint32(Wl)+12))
	if aWz != 0 {
		goto D
	}
MP:
	Wm = 1
	m.StepsLeft = c - 1
	aWA = Fn7011(m, d, Wk, em<<(uint(Wm)%32)|Wm, aL)
	a = m.M
	c = m.StepsLeft
	if aWA == 0 {
		goto D
	}
	goto aF
MJ:
	em = int32(uint32(f2) >> 16)
	goto bH
MK:
	el = iS + 8
	goto ML
MM:
	aWs = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	Wc = (aWs - 48) & 255
	if uint32(mf) < 2 {
		em = Wc
		goto bH
	}
	Wd = Wc
	wF = el + 1
MQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aWt = int32(*(*uint8)(unsafe.Add(a, uint32(wF))))
	We = Wd*10 + (aWt-48)&255
	Wf = wF + 1
	if uint32(Wf) < uint32(mf+el) {
		Wd = We
		wF = Wf
		goto MQ
	}
	em = We
	goto bH
MO:
	if 0 <= em {
		goto MP
	}
	goto D
Mu:
	aWE = *(*int32)(unsafe.Add(a, uint32(Wo)+12))
	if aWE != 0 {
		goto D
	}
	goto Mv
aE:
	aW8 = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aW9 = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aW8))) = aW9
	goto ak
Md:
	iT = base.I32_wrap_i64(o1) | 4
	goto bF
dd:
	m.StepsLeft = c - 1
	aWZ = Fn6727(m, d, bG, ab)
	a = m.M
	c = m.StepsLeft
	if aWZ != 0 {
		goto gu
	}
	goto aE
MR:
	WL = base.I32_wrap_i64(o1)
	if WL < 0 {
		goto dd
	}
	WM = 1
	iT = WL<<(uint(WM)%32) | WM
	goto bF
Mc:
	if j2 == -541165879296 {
		goto MR
	}
	if j2 != -498216206336 {
		goto dd
	}
	wH = 0
	aWH = m.G0
	bH = aWH - 16
	m.G0 = bH
	bt0 = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(bH)+8)) = bt0
	*(*int32)(unsafe.Add(a, uint32(bH))) = d + 52
	aWI = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aWI
	Wp = bH + 8
	m.StepsLeft = c - 1
	aWJ = Fn6869(m, d, 3, Wp)
	a = m.M
	c = m.StepsLeft
	if aWJ == wH {
		f5 = wH
		goto aG
	}
	o2 = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	Fh = o2 & -4294967296
	if Fh != -541165879296 {
		goto MS
	}
	WA = base.I32_wrap_i64(o2)
	if WA < 0 {
		goto gx
	}
	wO = 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = WA<<(uint(wO)%32) | wO
	f5 = wO
aG:
	aWR = *(*int32)(unsafe.Add(a, uint32(bH)))
	aWS = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	*(*int32)(unsafe.Add(a, uint32(aWR))) = aWS
	m.G0 = bH + 16
	if f5 != 0 {
		goto gu
	}
	goto aE
gx:
	m.StepsLeft = c - 1
	aWQ = Fn6727(m, d, Wp, ab)
	a = m.M
	c = m.StepsLeft
	f5 = aWQ
	goto aG
MT:
	*(*int32)(unsafe.Add(a, uint32(ab))) = base.I32_wrap_i64(o2) | 4
	f5 = 1
	goto aG
MS:
	if Fh == -485331304448 {
		goto MT
	}
	if Fh != -489626271744 {
		goto gx
	}
	wI = base.I32_wrap_i64(o2)
	Wq = *(*int32)(unsafe.Add(a, uint32(wI)))
	if Wq&8 == 0 {
		goto MU
	}
	f3 = Wq
	f4 = wI
MV:
	if f3&512 == 0 {
		wN = f4
		goto gy
	}
	if f3&2048 != 0 {
		goto MW
	}
	aWL = *(*int32)(unsafe.Add(a, uint32(f4)+8))
	if f3&64 != 0 {
		goto MX
	}
	en = aWL
MY:
	mg = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	if f3&1024 != 0 {
		goto MZ
	}
	aWO = int32(*(*uint16)(unsafe.Add(a, uint32(en))))
	Wv = (aWO + 208) & 255
	if uint32(mg) < 2 {
		mh = Wv
		goto dh
	}
	Ww = Wv
	wL = en + 2
M0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aWP = int32(*(*uint16)(unsafe.Add(a, uint32(wL))))
	Wx = Ww*10 + (aWP+208)&255
	Wy = wL + 2
	if uint32(Wy) < uint32(en+mg<<1) {
		Ww = Wx
		wL = Wy
		goto M0
	}
	wM = Wx
M1:
	if wM < 0 {
		wN = f4
		goto gy
	}
	mh = wM
dh:
	Wz = 1
	wN = mh<<(uint(Wz)%32) | Wz
gy:
	*(*int32)(unsafe.Add(a, uint32(ab))) = wN
	f5 = 1
	goto aG
MU:
	m.StepsLeft = c - 1
	wJ = Fn6706(m, d, wI)
	a = m.M
	c = m.StepsLeft
	if wJ == 0 {
		f5 = wH
		goto aG
	}
	aWK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	f3 = aWK
	f4 = wJ
	goto MV
MW:
	mh = int32(uint32(f3) >> 16)
	goto dh
MX:
	en = f4 + 8
	goto MY
MZ:
	aWM = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	Wr = (aWM - 48) & 255
	if uint32(mg) < 2 {
		mh = Wr
		goto dh
	}
	Ws = Wr
	wK = en + 1
M2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aWN = int32(*(*uint8)(unsafe.Add(a, uint32(wK))))
	Wt = Ws*10 + (aWN-48)&255
	Wu = wK + 1
	if uint32(Wu) < uint32(en+mg) {
		Ws = Wt
		wK = Wu
		goto M2
	}
	wM = Wt
	goto M1
Me:
	m.StepsLeft = c - 1
	wQ = Fn6706(m, d, wP)
	a = m.M
	c = m.StepsLeft
	if wQ == 0 {
		goto aE
	}
	aWT = *(*int32)(unsafe.Add(a, uint32(wQ)))
	f6 = aWT
	f7 = wQ
	goto Mf
Mg:
	mj = int32(uint32(f6) >> 16)
	goto de
Mh:
	eo = f7 + 8
	goto Mi
Mj:
	aWV = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	WC = (aWV - 48) & 255
	if uint32(mi) < 2 {
		mj = WC
		goto de
	}
	WD = WC
	wR = eo + 1
M3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aWW = int32(*(*uint8)(unsafe.Add(a, uint32(wR))))
	WE = WD*10 + (aWW-48)&255
	WF = wR + 1
	if uint32(WF) < uint32(eo+mi) {
		WD = WE
		wR = WF
		goto M3
	}
	wT = WE
	goto Ml
M4:
	m.StepsLeft = c - 1
	aW5 = m.T0[WO].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, ah, e, ab, aL)
	a = m.M
	c = m.StepsLeft
	if aW5 == 0 {
		goto aE
	}
	goto Mo
Mm:
	WO = *(*int32)(unsafe.Add(a, uint32(WN)+12))
	if WO != 0 {
		goto M4
	}
	goto Mn
t:
	aYi = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aYj = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(aYi))) = aYj
	goto da
M5:
	m.StepsLeft = c - 1
	aYf = m.T0[WY].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, ah, e, ab, aL)
	a = m.M
	c = m.StepsLeft
	aYg = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aYh = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aYg))) = aYh
	if aYf == 0 {
		goto ar
	}
	goto t
k:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 2
	aXJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aXJ
	o3 = *(*int64)(unsafe.Add(a, uint32(bG)))
	j3 = o3 & -4294967296
	if j3 <= -489626271745 {
		goto M6
	}
	if j3 == -485331304448 {
		goto M7
	}
	if j3 != -489626271744 {
		goto di
	}
	w7 = base.I32_wrap_i64(o3)
	Xo = *(*int32)(unsafe.Add(a, uint32(w7)))
	if Xo&8 == 0 {
		goto M8
	}
	gc = Xo
	gd = w7
M9:
	if gc&512 == 0 {
		iV = gd
		goto bI
	}
	if gc&2048 != 0 {
		goto Na
	}
	aXX = *(*int32)(unsafe.Add(a, uint32(gd)+8))
	if gc&64 != 0 {
		goto Nb
	}
	es = aXX
Nc:
	mq = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	if gc&1024 != 0 {
		goto Nd
	}
	aX0 = int32(*(*uint16)(unsafe.Add(a, uint32(es))))
	Xt = (aX0 + 208) & 255
	if uint32(mq) < 2 {
		mr = Xt
		goto dj
	}
	Xu = Xt
	xa = es + 2
Ne:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aX1 = int32(*(*uint16)(unsafe.Add(a, uint32(xa))))
	Xv = Xu*10 + (aX1+208)&255
	Xw = xa + 2
	if uint32(Xw) < uint32(es+mq<<1) {
		Xu = Xv
		xa = Xw
		goto Ne
	}
	xb = Xv
Nf:
	if xb < 0 {
		iV = gd
		goto bI
	}
	mr = xb
dj:
	Xx = 1
	iV = mr<<(uint(Xx)%32) | Xx
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iV
gz:
	aX3 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	aX4 = *(*int32)(unsafe.Add(a, uint32(aX3)))
	aX5 = *(*int32)(unsafe.Add(a, uint32(aX4)))
	aX6 = *(*int32)(unsafe.Add(a, uint32(aX5)))
	XA = *(*int32)(unsafe.Add(a, uint32(aX6)+20))
	if XA != 0 {
		goto Ng
	}
Nh:
	m.StepsLeft = c - 1
	aX7 = Fn6978(m, d, ah, e, ab, aL)
	a = m.M
	c = m.StepsLeft
	aX8 = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aX9 = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aX8))) = aX9
	if aX7 != 0 {
		goto t
	}
	goto ar
xR:
	if ml&8 == 0 {
		goto Ni
	}
	f8 = ml
	iU = wV
Nj:
	if f8&512 != 0 {
		goto Nk
	}
	Xa = *(*int32)(unsafe.Add(a, uint32(b)+436))
	aXE = *(*int32)(unsafe.Add(a, uint32(Xa)))
	aXF = *(*int32)(unsafe.Add(a, uint32(aXE)))
	aXG = *(*int32)(unsafe.Add(a, uint32(aXF)))
	Xb = *(*int32)(unsafe.Add(a, uint32(aXG)+20))
	if Xb != 0 {
		goto Nl
	}
Nm:
	m.StepsLeft = c - 1
	aXI = Fn7011(m, d, Xa, iU, aL)
	a = m.M
	c = m.StepsLeft
	if aXI != 0 {
		goto t
	}
	goto k
xQ:
	WP = base.I32_wrap_i64(g9)
	if 0 <= WP {
		mm = WP
		goto fh
	}
	goto k
fi:
	WT = 1
	WU = mm<<(uint(WT)%32) | WT
	m.StepsLeft = c - 1
	aXk = Fn7011(m, d, mk, WU, aL)
	a = m.M
	c = m.StepsLeft
	if aXk != 0 {
		goto t
	}
	aXl = *(*int32)(unsafe.Add(a, uint32(b)+436))
	WV = WU
	WW = aXl
	goto xS
xT:
	WY = *(*int32)(unsafe.Add(a, uint32(WX)+12))
	if WY != 0 {
		goto M5
	}
	goto xU
Ni:
	m.StepsLeft = c - 1
	wW = Fn6706(m, d, wV)
	a = m.M
	c = m.StepsLeft
	if wW == 0 {
		goto ar
	}
	aXt = *(*int32)(unsafe.Add(a, uint32(wW)))
	f8 = aXt
	iU = wW
	goto Nj
Nk:
	if f8&2048 != 0 {
		goto Nn
	}
	aXu = *(*int32)(unsafe.Add(a, uint32(iU)+8))
	if f8&64 != 0 {
		goto No
	}
	ep = aXu
Np:
	mn = *(*int32)(unsafe.Add(a, uint32(iU)+4))
	if f8&1024 != 0 {
		goto Nq
	}
	aXx = int32(*(*uint16)(unsafe.Add(a, uint32(ep))))
	W3 = (aXx + 208) & 255
	if uint32(mn) < 2 {
		eq = W3
		goto bJ
	}
	W4 = W3
	wY = ep + 2
Nr:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aXy = int32(*(*uint16)(unsafe.Add(a, uint32(wY))))
	W5 = W4*10 + (aXy+208)&255
	W6 = wY + 2
	if uint32(W6) < uint32(ep+mn<<1) {
		W4 = W5
		wY = W6
		goto Nr
	}
	eq = W5
bJ:
	W7 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	aXz = *(*int32)(unsafe.Add(a, uint32(W7)))
	aXA = *(*int32)(unsafe.Add(a, uint32(aXz)))
	aXB = *(*int32)(unsafe.Add(a, uint32(aXA)))
	W8 = *(*int32)(unsafe.Add(a, uint32(aXB)+20))
	if W8 == 0 {
		goto Ns
	}
	if eq < 0 {
		goto k
	}
	aXC = *(*int32)(unsafe.Add(a, uint32(W8)+12))
	if aXC != 0 {
		goto k
	}
Nt:
	W9 = 1
	m.StepsLeft = c - 1
	aXD = Fn7011(m, d, W7, eq<<(uint(W9)%32)|W9, aL)
	a = m.M
	c = m.StepsLeft
	if aXD == 0 {
		goto k
	}
	goto t
Nn:
	eq = int32(uint32(f8) >> 16)
	goto bJ
No:
	ep = iU + 8
	goto Np
Nq:
	aXv = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	WZ = (aXv - 48) & 255
	if uint32(mn) < 2 {
		eq = WZ
		goto bJ
	}
	W0 = WZ
	wX = ep + 1
Nu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aXw = int32(*(*uint8)(unsafe.Add(a, uint32(wX))))
	W1 = W0*10 + (aXw-48)&255
	W2 = wX + 1
	if uint32(W2) < uint32(mn+ep) {
		W0 = W1
		wX = W2
		goto Nu
	}
	eq = W1
	goto bJ
Ns:
	if 0 <= eq {
		goto Nt
	}
	goto k
Nl:
	aXH = *(*int32)(unsafe.Add(a, uint32(Xb)+12))
	if aXH != 0 {
		goto k
	}
	goto Nm
Nv:
	m.StepsLeft = c - 1
	aYc = m.T0[XB].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, ah, e, ab, aL)
	a = m.M
	c = m.StepsLeft
	aYd = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aYe = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aYd))) = aYe
	if aYc == 0 {
		goto ar
	}
	goto t
dk:
	aYa = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aYb = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aYa))) = aYb
	goto ar
di:
	m.StepsLeft = c - 1
	aX2 = Fn6727(m, d, bG, ab)
	a = m.M
	c = m.StepsLeft
	if aX2 == 0 {
		goto dk
	}
	goto gz
M7:
	iV = base.I32_wrap_i64(o3) | 4
	goto bI
Nw:
	Xy = base.I32_wrap_i64(o3)
	if Xy < 0 {
		goto di
	}
	Xz = 1
	iV = Xy<<(uint(Xz)%32) | Xz
	goto bI
M6:
	if j3 == -541165879296 {
		goto Nw
	}
	if j3 != -498216206336 {
		goto di
	}
	wZ = 0
	aXK = m.G0
	bI = aXK - 16
	m.G0 = bI
	bt1 = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = bt1
	*(*int32)(unsafe.Add(a, uint32(bI))) = d + 52
	aXL = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bI
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aXL
	Xc = bI + 8
	m.StepsLeft = c - 1
	aXM = Fn6869(m, d, 3, Xc)
	a = m.M
	c = m.StepsLeft
	if aXM == wZ {
		gb = wZ
		goto aH
	}
	o4 = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	Fi = o4 & -4294967296
	if Fi != -541165879296 {
		goto Nx
	}
	Xn = base.I32_wrap_i64(o4)
	if Xn < 0 {
		goto gA
	}
	w6 = 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = Xn<<(uint(w6)%32) | w6
	gb = w6
aH:
	aXU = *(*int32)(unsafe.Add(a, uint32(bI)))
	aXV = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	*(*int32)(unsafe.Add(a, uint32(aXU))) = aXV
	m.G0 = bI + 16
	if gb != 0 {
		goto gz
	}
	goto dk
gA:
	m.StepsLeft = c - 1
	aXT = Fn6727(m, d, Xc, ab)
	a = m.M
	c = m.StepsLeft
	gb = aXT
	goto aH
Ny:
	*(*int32)(unsafe.Add(a, uint32(ab))) = base.I32_wrap_i64(o4) | 4
	gb = 1
	goto aH
Nx:
	if Fi == -485331304448 {
		goto Ny
	}
	if Fi != -489626271744 {
		goto gA
	}
	w0 = base.I32_wrap_i64(o4)
	Xd = *(*int32)(unsafe.Add(a, uint32(w0)))
	if Xd&8 == 0 {
		goto Nz
	}
	f9 = Xd
	ga = w0
NA:
	if f9&512 == 0 {
		w5 = ga
		goto gB
	}
	if f9&2048 != 0 {
		goto NB
	}
	aXO = *(*int32)(unsafe.Add(a, uint32(ga)+8))
	if f9&64 != 0 {
		goto NC
	}
	er = aXO
ND:
	mo = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	if f9&1024 != 0 {
		goto NE
	}
	aXR = int32(*(*uint16)(unsafe.Add(a, uint32(er))))
	Xi = (aXR + 208) & 255
	if uint32(mo) < 2 {
		mp = Xi
		goto dl
	}
	Xj = Xi
	w3 = er + 2
NF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aXS = int32(*(*uint16)(unsafe.Add(a, uint32(w3))))
	Xk = Xj*10 + (aXS+208)&255
	Xl = w3 + 2
	if uint32(Xl) < uint32(er+mo<<1) {
		Xj = Xk
		w3 = Xl
		goto NF
	}
	w4 = Xk
NG:
	if w4 < 0 {
		w5 = ga
		goto gB
	}
	mp = w4
dl:
	Xm = 1
	w5 = mp<<(uint(Xm)%32) | Xm
gB:
	*(*int32)(unsafe.Add(a, uint32(ab))) = w5
	gb = 1
	goto aH
Nz:
	m.StepsLeft = c - 1
	w1 = Fn6706(m, d, w0)
	a = m.M
	c = m.StepsLeft
	if w1 == 0 {
		gb = wZ
		goto aH
	}
	aXN = *(*int32)(unsafe.Add(a, uint32(w1)))
	f9 = aXN
	ga = w1
	goto NA
NB:
	mp = int32(uint32(f9) >> 16)
	goto dl
NC:
	er = ga + 8
	goto ND
NE:
	aXP = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	Xe = (aXP - 48) & 255
	if uint32(mo) < 2 {
		mp = Xe
		goto dl
	}
	Xf = Xe
	w2 = er + 1
NH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aXQ = int32(*(*uint8)(unsafe.Add(a, uint32(w2))))
	Xg = Xf*10 + (aXQ-48)&255
	Xh = w2 + 1
	if uint32(Xh) < uint32(er+mo) {
		Xf = Xg
		w2 = Xh
		goto NH
	}
	w4 = Xg
	goto NG
M8:
	m.StepsLeft = c - 1
	w8 = Fn6706(m, d, w7)
	a = m.M
	c = m.StepsLeft
	if w8 == 0 {
		goto dk
	}
	aXW = *(*int32)(unsafe.Add(a, uint32(w8)))
	gc = aXW
	gd = w8
	goto M9
Na:
	mr = int32(uint32(gc) >> 16)
	goto dj
Nb:
	es = gd + 8
	goto Nc
Nd:
	aXY = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	Xp = (aXY - 48) & 255
	if uint32(mq) < 2 {
		mr = Xp
		goto dj
	}
	Xq = Xp
	w9 = es + 1
NI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aXZ = int32(*(*uint8)(unsafe.Add(a, uint32(w9))))
	Xr = Xq*10 + (aXZ-48)&255
	Xs = w9 + 1
	if uint32(Xs) < uint32(es+mq) {
		Xq = Xr
		w9 = Xs
		goto NI
	}
	xb = Xr
	goto Nf
Ng:
	XB = *(*int32)(unsafe.Add(a, uint32(XA)+12))
	if XB != 0 {
		goto Nv
	}
	goto Nh
xI:
	ge = base.I32_wrap_i64(ath)
	goto xJ
NJ:
	m.StepsLeft = c - 1
	aZp = m.T0[XN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, f, e, ab, dk)
	a = m.M
	c = m.StepsLeft
	aZq = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aZr = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aZq))) = aZr
	if aZp == 0 {
		goto q
	}
	goto Q
j:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 2
	aYT = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aYT
	o5 = *(*int64)(unsafe.Add(a, uint32(iW)))
	j4 = o5 & -4294967296
	if j4 <= -489626271745 {
		goto NK
	}
	if j4 == -485331304448 {
		goto NL
	}
	if j4 != -489626271744 {
		goto dm
	}
	xq = base.I32_wrap_i64(o5)
	Yd = *(*int32)(unsafe.Add(a, uint32(xq)))
	if Yd&8 == 0 {
		goto NM
	}
	gj = Yd
	gk = xq
NN:
	if gj&512 == 0 {
		iY = gk
		goto bK
	}
	if gj&2048 != 0 {
		goto NO
	}
	aY7 = *(*int32)(unsafe.Add(a, uint32(gk)+8))
	if gj&64 != 0 {
		goto NP
	}
	ew = aY7
NQ:
	mx = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	if gj&1024 != 0 {
		goto NR
	}
	aZa = int32(*(*uint16)(unsafe.Add(a, uint32(ew))))
	Yi = (aZa + 208) & 255
	if uint32(mx) < 2 {
		my = Yi
		goto dn
	}
	Yj = Yi
	xt = ew + 2
NS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aZb = int32(*(*uint16)(unsafe.Add(a, uint32(xt))))
	Yk = Yj*10 + (aZb+208)&255
	Yl = xt + 2
	if uint32(Yl) < uint32(ew+mx<<1) {
		Yj = Yk
		xt = Yl
		goto NS
	}
	xu = Yk
NT:
	if xu < 0 {
		iY = gk
		goto bK
	}
	my = xu
dn:
	Ym = 1
	iY = my<<(uint(Ym)%32) | Ym
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iY
gC:
	aZd = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aZe = *(*int32)(unsafe.Add(a, uint32(aZd)))
	aZf = *(*int32)(unsafe.Add(a, uint32(aZe)))
	aZg = *(*int32)(unsafe.Add(a, uint32(aZf)))
	Yp = *(*int32)(unsafe.Add(a, uint32(aZg)+20))
	if Yp != 0 {
		goto NU
	}
NV:
	m.StepsLeft = c - 1
	aZh = Fn6978(m, d, f, e, ab, dk)
	a = m.M
	c = m.StepsLeft
	aZi = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aZj = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aZi))) = aZj
	if aZh == 0 {
		goto q
	}
	goto Q
xL:
	if ms&8 == 0 {
		goto NW
	}
	gf = ms
	iX = xe
NX:
	if gf&512 != 0 {
		goto NY
	}
	XZ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aYO = *(*int32)(unsafe.Add(a, uint32(XZ)))
	aYP = *(*int32)(unsafe.Add(a, uint32(aYO)))
	aYQ = *(*int32)(unsafe.Add(a, uint32(aYP)))
	X0 = *(*int32)(unsafe.Add(a, uint32(aYQ)+20))
	if X0 != 0 {
		goto NZ
	}
N0:
	m.StepsLeft = c - 1
	aYS = Fn7011(m, d, XZ, iX, dk)
	a = m.M
	c = m.StepsLeft
	if aYS != 0 {
		goto Q
	}
	goto j
xK:
	XE = base.I32_wrap_i64(ha)
	if 0 <= XE {
		mt = XE
		goto ff
	}
	goto j
fg:
	XI = 1
	XJ = mt<<(uint(XI)%32) | XI
	m.StepsLeft = c - 1
	aYu = Fn7011(m, d, ge, XJ, dk)
	a = m.M
	c = m.StepsLeft
	if aYu != 0 {
		goto Q
	}
	aYv = *(*int32)(unsafe.Add(a, uint32(b)+328))
	XK = aYv
	XL = XJ
	goto xM
xN:
	XN = *(*int32)(unsafe.Add(a, uint32(XM)+12))
	if XN != 0 {
		goto NJ
	}
	goto xO
NW:
	m.StepsLeft = c - 1
	xf = Fn6706(m, d, xe)
	a = m.M
	c = m.StepsLeft
	if xf == 0 {
		goto q
	}
	aYD = *(*int32)(unsafe.Add(a, uint32(xf)))
	gf = aYD
	iX = xf
	goto NX
NY:
	if gf&2048 != 0 {
		goto N1
	}
	aYE = *(*int32)(unsafe.Add(a, uint32(iX)+8))
	if gf&64 != 0 {
		goto N2
	}
	et = aYE
N3:
	mu = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	if gf&1024 != 0 {
		goto N4
	}
	aYH = int32(*(*uint16)(unsafe.Add(a, uint32(et))))
	XS = (aYH + 208) & 255
	if uint32(mu) < 2 {
		eu = XS
		goto bL
	}
	XT = XS
	xh = et + 2
N5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aYI = int32(*(*uint16)(unsafe.Add(a, uint32(xh))))
	XU = XT*10 + (aYI+208)&255
	XV = xh + 2
	if uint32(XV) < uint32(et+mu<<1) {
		XT = XU
		xh = XV
		goto N5
	}
	eu = XU
bL:
	XW = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aYJ = *(*int32)(unsafe.Add(a, uint32(XW)))
	aYK = *(*int32)(unsafe.Add(a, uint32(aYJ)))
	aYL = *(*int32)(unsafe.Add(a, uint32(aYK)))
	XX = *(*int32)(unsafe.Add(a, uint32(aYL)+20))
	if XX == 0 {
		goto N6
	}
	if eu < 0 {
		goto j
	}
	aYM = *(*int32)(unsafe.Add(a, uint32(XX)+12))
	if aYM != 0 {
		goto j
	}
N7:
	XY = 1
	m.StepsLeft = c - 1
	aYN = Fn7011(m, d, XW, eu<<(uint(XY)%32)|XY, dk)
	a = m.M
	c = m.StepsLeft
	if aYN == 0 {
		goto j
	}
	goto Q
N1:
	eu = int32(uint32(gf) >> 16)
	goto bL
N2:
	et = iX + 8
	goto N3
N4:
	aYF = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	XO = (aYF - 48) & 255
	if uint32(mu) < 2 {
		eu = XO
		goto bL
	}
	XP = XO
	xg = et + 1
N8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aYG = int32(*(*uint8)(unsafe.Add(a, uint32(xg))))
	XQ = XP*10 + (aYG-48)&255
	XR = xg + 1
	if uint32(XR) < uint32(et+mu) {
		XP = XQ
		xg = XR
		goto N8
	}
	eu = XQ
	goto bL
N6:
	if 0 <= eu {
		goto N7
	}
	goto j
NZ:
	aYR = *(*int32)(unsafe.Add(a, uint32(X0)+12))
	if aYR != 0 {
		goto j
	}
	goto N0
N9:
	m.StepsLeft = c - 1
	aZm = m.T0[Yq].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, f, e, ab, dk)
	a = m.M
	c = m.StepsLeft
	aZn = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aZo = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aZn))) = aZo
	if aZm != 0 {
		goto Q
	}
	goto q
do:
	aZk = *(*int32)(unsafe.Add(a, uint32(b)+520))
	aZl = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(aZk))) = aZl
	goto q
dm:
	m.StepsLeft = c - 1
	aZc = Fn6727(m, d, iW, ab)
	a = m.M
	c = m.StepsLeft
	if aZc == 0 {
		goto do
	}
	goto gC
NL:
	iY = base.I32_wrap_i64(o5) | 4
	goto bK
Oa:
	Yn = base.I32_wrap_i64(o5)
	if Yn < 0 {
		goto dm
	}
	Yo = 1
	iY = Yn<<(uint(Yo)%32) | Yo
	goto bK
NK:
	if j4 == -541165879296 {
		goto Oa
	}
	if j4 != -498216206336 {
		goto dm
	}
	xi = 0
	aYU = m.G0
	bJ = aYU - 16
	m.G0 = bJ
	bt3 = *(*int64)(unsafe.Add(a, uint32(iW)))
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = bt3
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d + 52
	aYV = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aYV
	X1 = bJ + 8
	m.StepsLeft = c - 1
	aYW = Fn6869(m, d, 3, X1)
	a = m.M
	c = m.StepsLeft
	if aYW == xi {
		gi = xi
		goto aI
	}
	o6 = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	Fj = o6 & -4294967296
	if Fj != -541165879296 {
		goto Ob
	}
	Yc = base.I32_wrap_i64(o6)
	if Yc < 0 {
		goto gD
	}
	xp = 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = Yc<<(uint(xp)%32) | xp
	gi = xp
aI:
	aY4 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aY5 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	*(*int32)(unsafe.Add(a, uint32(aY4))) = aY5
	m.G0 = bJ + 16
	if gi != 0 {
		goto gC
	}
	goto do
gD:
	m.StepsLeft = c - 1
	aY3 = Fn6727(m, d, X1, ab)
	a = m.M
	c = m.StepsLeft
	gi = aY3
	goto aI
Oc:
	*(*int32)(unsafe.Add(a, uint32(ab))) = base.I32_wrap_i64(o6) | 4
	gi = 1
	goto aI
Ob:
	if Fj == -485331304448 {
		goto Oc
	}
	if Fj != -489626271744 {
		goto gD
	}
	xj = base.I32_wrap_i64(o6)
	X2 = *(*int32)(unsafe.Add(a, uint32(xj)))
	if X2&8 == 0 {
		goto Od
	}
	gg = X2
	gh = xj
Oe:
	if gg&512 == 0 {
		xo = gh
		goto gE
	}
	if gg&2048 != 0 {
		goto Of
	}
	aYY = *(*int32)(unsafe.Add(a, uint32(gh)+8))
	if gg&64 != 0 {
		goto Og
	}
	ev = aYY
Oh:
	mv = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	if gg&1024 != 0 {
		goto Oi
	}
	aY1 = int32(*(*uint16)(unsafe.Add(a, uint32(ev))))
	X7 = (aY1 + 208) & 255
	if uint32(mv) < 2 {
		mw = X7
		goto dp
	}
	X8 = X7
	xm = ev + 2
Oj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aY2 = int32(*(*uint16)(unsafe.Add(a, uint32(xm))))
	X9 = X8*10 + (aY2+208)&255
	Ya = xm + 2
	if uint32(Ya) < uint32(ev+mv<<1) {
		X8 = X9
		xm = Ya
		goto Oj
	}
	xn = X9
Ok:
	if xn < 0 {
		xo = gh
		goto gE
	}
	mw = xn
dp:
	Yb = 1
	xo = mw<<(uint(Yb)%32) | Yb
gE:
	*(*int32)(unsafe.Add(a, uint32(ab))) = xo
	gi = 1
	goto aI
Od:
	m.StepsLeft = c - 1
	xk = Fn6706(m, d, xj)
	a = m.M
	c = m.StepsLeft
	if xk == 0 {
		gi = xi
		goto aI
	}
	aYX = *(*int32)(unsafe.Add(a, uint32(xk)))
	gg = aYX
	gh = xk
	goto Oe
Of:
	mw = int32(uint32(gg) >> 16)
	goto dp
Og:
	ev = gh + 8
	goto Oh
Oi:
	aYZ = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	X3 = (aYZ - 48) & 255
	if uint32(mv) < 2 {
		mw = X3
		goto dp
	}
	X4 = X3
	xl = ev + 1
Ol:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aY0 = int32(*(*uint8)(unsafe.Add(a, uint32(xl))))
	X5 = X4*10 + (aY0-48)&255
	X6 = xl + 1
	if uint32(X6) < uint32(ev+mv) {
		X4 = X5
		xl = X6
		goto Ol
	}
	xn = X5
	goto Ok
NM:
	m.StepsLeft = c - 1
	xr = Fn6706(m, d, xq)
	a = m.M
	c = m.StepsLeft
	if xr == 0 {
		goto do
	}
	aY6 = *(*int32)(unsafe.Add(a, uint32(xr)))
	gj = aY6
	gk = xr
	goto NN
NO:
	my = int32(uint32(gj) >> 16)
	goto dn
NP:
	ew = gk + 8
	goto NQ
NR:
	aY8 = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	Ye = (aY8 - 48) & 255
	if uint32(mx) < 2 {
		my = Ye
		goto dn
	}
	Yf = Ye
	xs = ew + 1
Om:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aY9 = int32(*(*uint8)(unsafe.Add(a, uint32(xs))))
	Yg = Yf*10 + (aY9-48)&255
	Yh = xs + 1
	if uint32(Yh) < uint32(ew+mx) {
		Yf = Yg
		xs = Yh
		goto Om
	}
	xu = Yg
	goto NT
NU:
	Yq = *(*int32)(unsafe.Add(a, uint32(Yp)+12))
	if Yq != 0 {
		goto N9
	}
	goto NV
xv:
	xw = base.I32_wrap_i64(atj)
	goto xw
xx:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
dq:
	aZ0 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bt5 = *(*int64)(unsafe.Add(a, uint32(xL)))
	*(*int64)(unsafe.Add(a, uint32(aZ0-24))) = bt5
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	aZ1 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aZ1 - 16
	YS = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = YS + 1
	aZ2 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aZ3 = int32(*(*uint8)(unsafe.Add(a, uint32(YS)+1)))
	aa = aZ2 | aZ3
	goto b
xz:
	iZ = base.I32_wrap_i64(o7) | 4
	goto bh
ck:
	m.StepsLeft = c - 1
	aZP = Fn6727(m, d, xx, g)
	a = m.M
	c = m.StepsLeft
	if aZP != 0 {
		goto fc
	}
	goto aq
On:
	YO = base.I32_wrap_i64(o7)
	if YO < 0 {
		goto ck
	}
	YP = 1
	iZ = YO<<(uint(YP)%32) | YP
	goto bh
xy:
	if j5 == -541165879296 {
		goto On
	}
	if j5 != -498216206336 {
		goto ck
	}
	xy = 0
	aZx = m.G0
	bK = aZx - 16
	m.G0 = bK
	bt4 = *(*int64)(unsafe.Add(a, uint32(xx)))
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = bt4
	*(*int32)(unsafe.Add(a, uint32(bK))) = d + 52
	aZy = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bK
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = aZy
	Ys = bK + 8
	m.StepsLeft = c - 1
	aZz = Fn6869(m, d, 3, Ys)
	a = m.M
	c = m.StepsLeft
	if aZz == xy {
		gn = xy
		goto aJ
	}
	o8 = *(*int64)(unsafe.Add(a, uint32(bK)+8))
	Fk = o8 & -4294967296
	if Fk != -541165879296 {
		goto Oo
	}
	YD = base.I32_wrap_i64(o8)
	if YD < 0 {
		goto gF
	}
	xF = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = YD<<(uint(xF)%32) | xF
	gn = xF
aJ:
	aZH = *(*int32)(unsafe.Add(a, uint32(bK)))
	aZI = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(aZH))) = aZI
	m.G0 = bK + 16
	if gn != 0 {
		goto fc
	}
	goto aq
gF:
	m.StepsLeft = c - 1
	aZG = Fn6727(m, d, Ys, g)
	a = m.M
	c = m.StepsLeft
	gn = aZG
	goto aJ
Op:
	*(*int32)(unsafe.Add(a, uint32(g))) = base.I32_wrap_i64(o8) | 4
	gn = 1
	goto aJ
Oo:
	if Fk == -485331304448 {
		goto Op
	}
	if Fk != -489626271744 {
		goto gF
	}
	xz = base.I32_wrap_i64(o8)
	Yt = *(*int32)(unsafe.Add(a, uint32(xz)))
	if Yt&8 == 0 {
		goto Oq
	}
	gl = Yt
	gm = xz
Or:
	if gl&512 == 0 {
		xE = gm
		goto gG
	}
	if gl&2048 != 0 {
		goto Os
	}
	aZB = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	if gl&64 != 0 {
		goto Ot
	}
	ex = aZB
Ou:
	mA = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	if gl&1024 != 0 {
		goto Ov
	}
	aZE = int32(*(*uint16)(unsafe.Add(a, uint32(ex))))
	Yy = (aZE + 208) & 255
	if uint32(mA) < 2 {
		mB = Yy
		goto dr
	}
	Yz = Yy
	xC = ex + 2
Ow:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aZF = int32(*(*uint16)(unsafe.Add(a, uint32(xC))))
	YA = Yz*10 + (aZF+208)&255
	YB = xC + 2
	if uint32(YB) < uint32(ex+mA<<1) {
		Yz = YA
		xC = YB
		goto Ow
	}
	xD = YA
Ox:
	if xD < 0 {
		xE = gm
		goto gG
	}
	mB = xD
dr:
	YC = 1
	xE = mB<<(uint(YC)%32) | YC
gG:
	*(*int32)(unsafe.Add(a, uint32(g))) = xE
	gn = 1
	goto aJ
Oq:
	m.StepsLeft = c - 1
	xA = Fn6706(m, d, xz)
	a = m.M
	c = m.StepsLeft
	if xA == 0 {
		gn = xy
		goto aJ
	}
	aZA = *(*int32)(unsafe.Add(a, uint32(xA)))
	gl = aZA
	gm = xA
	goto Or
Os:
	mB = int32(uint32(gl) >> 16)
	goto dr
Ot:
	ex = gm + 8
	goto Ou
Ov:
	aZC = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	Yu = (aZC - 48) & 255
	if uint32(mA) < 2 {
		mB = Yu
		goto dr
	}
	Yv = Yu
	xB = ex + 1
Oy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aZD = int32(*(*uint8)(unsafe.Add(a, uint32(xB))))
	Yw = Yv*10 + (aZD-48)&255
	Yx = xB + 1
	if uint32(Yx) < uint32(ex+mA) {
		Yv = Yw
		xB = Yx
		goto Oy
	}
	xD = Yw
	goto Ox
xA:
	m.StepsLeft = c - 1
	xH = Fn6706(m, d, xG)
	a = m.M
	c = m.StepsLeft
	if xH == 0 {
		goto aq
	}
	aZJ = *(*int32)(unsafe.Add(a, uint32(xH)))
	gp = aZJ
	gq = xH
	goto xB
xC:
	mD = int32(uint32(gp) >> 16)
	goto cl
xD:
	ey = gq + 8
	goto xE
xF:
	aZL = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	YF = (aZL - 48) & 255
	if uint32(mC) < 2 {
		mD = YF
		goto cl
	}
	YG = YF
	xI = ey + 1
Oz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aZM = int32(*(*uint8)(unsafe.Add(a, uint32(xI))))
	YH = YG*10 + (aZM-48)&255
	YI = xI + 1
	if uint32(YI) < uint32(ey+mC) {
		YG = YH
		xI = YI
		goto Oz
	}
	xK = YH
	goto xH
fe:
	if aZR != 81 {
		goto dq
	}
	aZY = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if aZY == 0 {
		goto dq
	}
	m.StepsLeft = c - 1
	aZZ = Fn1070(m, b+520, d, f, g)
	a = m.M
	c = m.StepsLeft
	if aZZ != 0 {
		goto dq
	}
	goto aq
fd:
	m.StepsLeft = c - 1
	aZX = Fn7013(m, d, f, g, xL, mz, b+520)
	a = m.M
	c = m.StepsLeft
	if aZX == 0 {
		goto aq
	}
	goto fe
xi:
	xM = base.I32_wrap_i64(atk)
	goto xj
xk:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
ds:
	a0z = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bt7 = *(*int64)(unsafe.Add(a, uint32(x1)))
	*(*int64)(unsafe.Add(a, uint32(a0z-32))) = bt7
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	a0A = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = a0A - 24
	Zl = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Zl + 1
	a0B = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a0C = int32(*(*uint8)(unsafe.Add(a, uint32(Zl)+1)))
	aa = a0B | a0C
	goto b
xm:
	i0 = base.I32_wrap_i64(o9) | 4
	goto bg
ci:
	m.StepsLeft = c - 1
	a0o = Fn6727(m, d, xN, g)
	a = m.M
	c = m.StepsLeft
	if a0o != 0 {
		goto e9
	}
	goto ap
OA:
	Zg = base.I32_wrap_i64(o9)
	if Zg < 0 {
		goto ci
	}
	Zh = 1
	i0 = Zg<<(uint(Zh)%32) | Zh
	goto bg
xl:
	if j6 == -541165879296 {
		goto OA
	}
	if j6 != -498216206336 {
		goto ci
	}
	xO = 0
	aZ6 = m.G0
	bL = aZ6 - 16
	m.G0 = bL
	bt6 = *(*int64)(unsafe.Add(a, uint32(xN)))
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = bt6
	*(*int32)(unsafe.Add(a, uint32(bL))) = d + 52
	aZ7 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bL
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aZ7
	YU = bL + 8
	m.StepsLeft = c - 1
	aZ8 = Fn6869(m, d, 3, YU)
	a = m.M
	c = m.StepsLeft
	if aZ8 == xO {
		gt = xO
		goto aK
	}
	pa = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	Fl = pa & -4294967296
	if Fl != -541165879296 {
		goto OB
	}
	Y5 = base.I32_wrap_i64(pa)
	if Y5 < 0 {
		goto gH
	}
	xV = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y5<<(uint(xV)%32) | xV
	gt = xV
aK:
	a0g = *(*int32)(unsafe.Add(a, uint32(bL)))
	a0h = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	*(*int32)(unsafe.Add(a, uint32(a0g))) = a0h
	m.G0 = bL + 16
	if gt != 0 {
		goto e9
	}
	goto ap
gH:
	m.StepsLeft = c - 1
	a0f = Fn6727(m, d, YU, g)
	a = m.M
	c = m.StepsLeft
	gt = a0f
	goto aK
OC:
	*(*int32)(unsafe.Add(a, uint32(g))) = base.I32_wrap_i64(pa) | 4
	gt = 1
	goto aK
OB:
	if Fl == -485331304448 {
		goto OC
	}
	if Fl != -489626271744 {
		goto gH
	}
	xP = base.I32_wrap_i64(pa)
	YV = *(*int32)(unsafe.Add(a, uint32(xP)))
	if YV&8 == 0 {
		goto OD
	}
	gr = YV
	gs = xP
OE:
	if gr&512 == 0 {
		xU = gs
		goto gI
	}
	if gr&2048 != 0 {
		goto OF
	}
	a0a = *(*int32)(unsafe.Add(a, uint32(gs)+8))
	if gr&64 != 0 {
		goto OG
	}
	ez = a0a
OH:
	mF = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	if gr&1024 != 0 {
		goto OI
	}
	a0d = int32(*(*uint16)(unsafe.Add(a, uint32(ez))))
	Y0 = (a0d + 208) & 255
	if uint32(mF) < 2 {
		mG = Y0
		goto dt
	}
	Y1 = Y0
	xS = ez + 2
OJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a0e = int32(*(*uint16)(unsafe.Add(a, uint32(xS))))
	Y2 = Y1*10 + (a0e+208)&255
	Y3 = xS + 2
	if uint32(Y3) < uint32(ez+mF<<1) {
		Y1 = Y2
		xS = Y3
		goto OJ
	}
	xT = Y2
OK:
	if xT < 0 {
		xU = gs
		goto gI
	}
	mG = xT
dt:
	Y4 = 1
	xU = mG<<(uint(Y4)%32) | Y4
gI:
	*(*int32)(unsafe.Add(a, uint32(g))) = xU
	gt = 1
	goto aK
OD:
	m.StepsLeft = c - 1
	xQ = Fn6706(m, d, xP)
	a = m.M
	c = m.StepsLeft
	if xQ == 0 {
		gt = xO
		goto aK
	}
	aZ9 = *(*int32)(unsafe.Add(a, uint32(xQ)))
	gr = aZ9
	gs = xQ
	goto OE
OF:
	mG = int32(uint32(gr) >> 16)
	goto dt
OG:
	ez = gs + 8
	goto OH
OI:
	a0b = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	YW = (a0b - 48) & 255
	if uint32(mF) < 2 {
		mG = YW
		goto dt
	}
	YX = YW
	xR = ez + 1
OL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a0c = int32(*(*uint8)(unsafe.Add(a, uint32(xR))))
	YY = YX*10 + (a0c-48)&255
	YZ = xR + 1
	if uint32(YZ) < uint32(ez+mF) {
		YX = YY
		xR = YZ
		goto OL
	}
	xT = YY
	goto OK
xn:
	m.StepsLeft = c - 1
	xX = Fn6706(m, d, xW)
	a = m.M
	c = m.StepsLeft
	if xX == 0 {
		goto ap
	}
	a0i = *(*int32)(unsafe.Add(a, uint32(xX)))
	gu = a0i
	gv = xX
	goto xo
xp:
	mI = int32(uint32(gu) >> 16)
	goto cj
xq:
	eA = gv + 8
	goto xr
xs:
	a0k = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	Y7 = (a0k - 48) & 255
	if uint32(mH) < 2 {
		mI = Y7
		goto cj
	}
	Y8 = Y7
	xY = eA + 1
OM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a0l = int32(*(*uint8)(unsafe.Add(a, uint32(xY))))
	Y9 = Y8*10 + (a0l-48)&255
	Za = xY + 1
	if uint32(Za) < uint32(eA+mH) {
		Y8 = Y9
		xY = Za
		goto OM
	}
	x0 = Y9
	goto xu
fb:
	if a0q != 95 {
		goto ds
	}
	a0x = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if a0x == 0 {
		goto ds
	}
	m.StepsLeft = c - 1
	a0y = Fn1070(m, b+520, d, f, g)
	a = m.M
	c = m.StepsLeft
	if a0y != 0 {
		goto ds
	}
	goto ap
fa:
	m.StepsLeft = c - 1
	a0w = Fn7013(m, d, f, g, x1, Zi, b+520)
	a = m.M
	c = m.StepsLeft
	if a0w == 0 {
		goto ap
	}
	goto fb
e8:
	a0N = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = a0N - 8
	Zo = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Zo + 3
	a0O = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a0P = int32(*(*uint8)(unsafe.Add(a, uint32(Zo)+3)))
	aa = a0O | a0P
	goto b
e7:
	x4 = 0
	m.StepsLeft = c - 1
	a0M = Fn5155(m, d, b+260, x4, x4)
	a = m.M
	c = m.StepsLeft
	if a0M == x4 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto e8
xg:
	Zn = x3
	goto xh
xc:
	a00 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Zt)+1032))))
	if a00 == 0 {
		x7 = x5
		goto e6
	}
	goto xd
xe:
	Zu = *(*int32)(unsafe.Add(a, uint32(x7)+52))
	if Zu != 0 {
		goto ON
	}
	Zv = 0
OO:
	Zw = Zp - Zv
	goto xf
ON:
	a01 = *(*int32)(unsafe.Add(a, uint32(Zu)+8))
	Zv = a01 + 33
	goto OO
w9:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	bt8 = *(*int64)(unsafe.Add(a, uint32(eB-8)))
	x8 = eB - 32
	Zy = eB - 16
	Zz = eB - 24
	atm = bt8
	ZA = -3
	goto xa
xb:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
w2:
	a1h = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ZG)+1032))))
	if a1h == 0 {
		yb = x9
		goto e5
	}
	goto w3
w4:
	ZH = *(*int32)(unsafe.Add(a, uint32(yb)+52))
	if ZH != 0 {
		goto OP
	}
	ZI = 0
OQ:
	ZJ = ZC - ZI
	goto w5
OP:
	a1i = *(*int32)(unsafe.Add(a, uint32(ZH)+8))
	ZI = a1i + 33
	goto OQ
w6:
	ZM = 2
	goto w7
OR:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dl
	a1A = int32(*(*uint8)(unsafe.Add(a, uint32(dl+16))))
	if a1A&64 != 0 {
		goto OS
	}
	Z0 = *(*int32)(unsafe.Add(a, uint32(dl+32)))
	a1U = *(*int32)(unsafe.Add(a, uint32(Z0)+52))
	if a1U != 0 {
		mL = Z0
		goto gJ
	}
	m.StepsLeft = c - 1
	a1V = Fn6760(m, d, h)
	a = m.M
	c = m.StepsLeft
	if a1V != 0 {
		goto gK
	}
	gA = 247
	eG = s
aL:
	aaJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aaJ
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aaJ
	if gA != 247 {
		DA = d
		DB = b
		DC = e
		DD = z
		DE = f
		DF = o
		DG = g
		aon = eG
		DH = t
		DI = i
		DJ = k
		DK = j
		DL = l
		DM = n
		DN = A
		DO = h
		aoo = y
		DP = p
		DQ = u
		DR = v
		DS = q
		DT = r
		DU = w
		FE = x
		goto eg
	}
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = eG
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
gL:
	a1x = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = a1x - 8
	ZT = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ZT + 3
	a1y = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a1z = int32(*(*uint8)(unsafe.Add(a, uint32(ZT)+3)))
	aa = a1y | a1z
	goto b
bf:
	ZS = 0
	m.StepsLeft = c - 1
	a1w = Fn5155(m, d, b+248, ZS, base.B2i32(gw == 118)|base.B2i32(gw == 120))
	a = m.M
	c = m.StepsLeft
	if a1w == ZS {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto gL
s:
	m.StepsLeft = c - 1
	ye = Fn6416(m, d, 1, ZN, 25355324)
	a = m.M
	c = m.StepsLeft
	if ye == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ye
	m.StepsLeft = c - 1
	Fn11038(m, d, 14, b+48, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, ye)
	a = m.M
	c = m.StepsLeft
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
bM:
	m.StepsLeft = c - 1
	a1v = Fn5158(m, d, b+248, base.B2i32(gw == 132))
	a = m.M
	c = m.StepsLeft
	if a1v != 0 {
		goto gL
	}
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
OT:
	if 3 <= uint32(eC&255) {
		goto bf
	}
	if mJ == 25455664 {
		goto OU
	}
	a1q = int32(*(*uint8)(unsafe.Add(a, uint32(ZO)+4)))
	if a1q&48 == 0 {
		goto OV
	}
	ZR = *(*int32)(unsafe.Add(a, uint32(mJ)+8))
	if ZR == 0 {
		goto s
	}
	a1u = *(*int32)(unsafe.Add(a, uint32(ZR)+32))
	if a1u == 0 {
		goto s
	}
	goto bM
w8:
	dl = base.I32_wrap_i64(atn)
	ZO = *(*int32)(unsafe.Add(a, uint32(dl)))
	a1m = *(*int32)(unsafe.Add(a, uint32(ZO)))
	mJ = *(*int32)(unsafe.Add(a, uint32(a1m)))
	if base.B2i32(mJ != 25515568)&base.B2i32(mJ != 25515592) != 0 {
		goto OT
	}
	pb = *(*int64)(unsafe.Add(a, uint32(dl+16)))
	if base.B2i32(pb&96 == 0) == 0 {
		goto OW
	}
OX:
	if 3 <= uint32(eC&255) {
		goto bf
	}
	if base.B2i32(pb&256 == 0) == 0 {
		goto bM
	}
	goto s
OW:
	if uint32(eC&255) <= 2 {
		goto OY
	}
	if pb&7 == 3 {
		goto bf
	}
OZ:
	a1n = *(*int32)(unsafe.Add(a, uint32(d)+88))
	a1o = *(*int32)(unsafe.Add(a, uint32(a1n)+832))
	ZP = 17
	if a1o&ZP != ZP {
		goto OR
	}
	goto OX
OY:
	if base.B2i32(pb&256 == 0) == 0 {
		goto OZ
	}
	goto s
OU:
	a1p = int32(*(*uint8)(unsafe.Add(a, uint32(dl+24))))
	if a1p&1 != 0 {
		goto bM
	}
	goto s
OV:
	ZQ = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	a1r = *(*int32)(unsafe.Add(a, uint32(ZQ)))
	a1s = *(*int32)(unsafe.Add(a, uint32(a1r)+136))
	m.StepsLeft = c - 1
	a1t = m.T0[a1s].(func(*base.Module, int32, int32) int32)(m, ZQ, dl)
	a = m.M
	c = m.StepsLeft
	if a1t != 0 {
		goto bM
	}
	goto s
O0:
	yI = *(*int32)(unsafe.Add(a, uint32(b)+416))
	m1 = yI & -4
	switch yI&3 - 1 {
	case 0:
		goto O1
	case 1:
		goto O2
	case 2:
		goto O3
	default:
	}
	a3R = int32(*(*uint8)(unsafe.Add(a, uint32(m1))))
	if a3R&64 == 0 {
		goto bN
	}
du:
	m.StepsLeft = c - 1
	a3S = Fn2475(m, d, yI)
	a = m.M
	c = m.StepsLeft
	if a3S == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
bN:
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	a3T = int32(*(*uint8)(unsafe.Add(a, uint32(m2)+45)))
	if a3T&4 != 0 {
		co = m2
		goto gM
	}
	a3U = *(*int32)(unsafe.Add(a, uint32(d)+88))
	a3V = int32(*(*uint8)(unsafe.Add(a, uint32(a3U)+832)))
	if a3V&4 == 0 {
		goto O4
	}
O5:
	m.StepsLeft = c - 1
	a3X = Fn6885(m, m2, d)
	a = m.M
	c = m.StepsLeft
	if a3X == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	a3Y = *(*int32)(unsafe.Add(a, uint32(b)+368))
	co = a3Y
gM:
	aaK = *(*int32)(unsafe.Add(a, uint32(co)+52))
	if aaK == 0 {
		goto O6
	}
	aaL = *(*int32)(unsafe.Add(a, uint32(aaK)+8))
	aaM = aaL
	aaN = aaL + 33
O7:
	a30 = *(*int32)(unsafe.Add(a, uint32(aaM)+8))
	aaO = aaN + a30
	a31 = int32(*(*uint8)(unsafe.Add(a, uint32(aaO))))
	aaP = a31 - 140
	if int32(1)<<(uint(aaP)%32)&6145 != 0 {
		goto O8
	}
	aaQ = 0
O9:
	if aaQ != 0 {
		goto gN
	}
	a32 = int32(*(*uint8)(unsafe.Add(a, uint32(co)+45)))
	if a32&4 == 0 {
		goto gN
	}
	a33 = *(*int32)(unsafe.Add(a, uint32(co&-1048576)+32))
	aaR = *(*int32)(unsafe.Add(a, uint32(a33)+1316))
	i1 = *(*int32)(unsafe.Add(a, uint32(aaR)+24))
	aaS = int32(*(*uint8)(unsafe.Add(a, uint32(aaR)+16)))
	aaT = 32 - aaS
	if i1 != 0 {
		goto Pa
	}
	aaU = 0
Pb:
	aaV = 2
	yJ = i1 + aaU<<(uint(aaV)%32)
	yK = co * -480352335
	yL = int32(uint32(yK) >> (uint(aaS) % 32))
	yM = yJ + yL<<3
	aaW = *(*int32)(unsafe.Add(a, uint32(i1+yL<<(uint(aaV)%32))))
	if aaW == 0 {
		i2 = yM
		goto bO
	}
	if yK == aaW&-2 {
		goto Pc
	}
Pd:
	aaX = -1
	aaY = int32(int64(aaX<<(uint(aaT)%32)) ^ int64(aaX))
	yN = aaY & (yL + 1)
	aaZ = yJ + yN<<3
	aa0 = *(*int32)(unsafe.Add(a, uint32(i1+yN<<2)))
	if aa0 == 0 {
		i2 = aaZ
		goto bO
	}
	aa1 = yN
	yO = 2
	yP = aaZ
	aa2 = aa0
Pe:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if yK == aa2&-2 {
		goto Pf
	}
Pg:
	yQ = (aa1 + yO) & aaY
	aa3 = yJ + yQ<<3
	aa4 = *(*int32)(unsafe.Add(a, uint32(i1+yQ<<2)))
	if aa4 != 0 {
		aa1 = yQ
		yO = yO + 1
		yP = aa3
		aa2 = aa4
		goto Pe
	}
	i2 = aa3
bO:
	aa5 = *(*int32)(unsafe.Add(a, uint32(i2)+4))
	aa6 = *(*int32)(unsafe.Add(a, uint32(co)+52))
	if aa6 != 0 {
		goto Ph
	}
	aa7 = 0
Pi:
	m3 = aaO - aa7
	yR = *(*int32)(unsafe.Add(a, uint32(aa5)))
	yS = *(*int32)(unsafe.Add(a, uint32(aa5)+4))
	if yS != 0 {
		goto Pj
	}
	m4 = yR
Pk:
	if m4 == yR+yS<<4 {
		goto Pl
	}
	a38 = *(*int32)(unsafe.Add(a, uint32(m4)))
	if a38 == m3 {
		goto Pm
	}
	aa9 = 0
Pn:
	yZ = aa9
Po:
	buf = *(*int64)(unsafe.Add(a, uint32(yZ)+8))
	*(*int64)(unsafe.Add(a, uint32(yZ)+8)) = buf + 1
gN:
	a39 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a4a = *(*int32)(unsafe.Add(a, uint32(b)+412))
	a4b = int32(*(*uint8)(unsafe.Add(a, uint32(a4a))))
	aa = a39 | a4b
	goto b
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = mL
	if mL == 0 {
		goto Pp
	}
	a1Y = *(*int32)(unsafe.Add(a, uint32(mL)+12))
	a1Z = *(*int32)(unsafe.Add(a, uint32(a1Y)))
	a10 = *(*int32)(unsafe.Add(a, uint32(a1Z)))
	gy = *(*int32)(unsafe.Add(a, uint32(a10)+4))
	Z1 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	a11 = base.B2i32(gy == Z1)
	if a11 == 0 {
		goto Pq
	}
Pr:
	if uint32(eC&255) <= 2 {
		goto Ps
	}
Pt:
	a15 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	a16 = *(*int32)(unsafe.Add(a, uint32(a15-16)))
	mM = *(*int32)(unsafe.Add(a, uint32(a16+32)))
	a17 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b + 228
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a17
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mM
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gx
	Z2 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Z2
	a18 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 248
	if a18 != Z2 {
		goto bP
	}
	a19 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	a2a = *(*int32)(unsafe.Add(a, uint32(a19)+832))
	Z3 = 17
	if a2a&Z3 == Z3 {
		goto bP
	}
	a2b = *(*int32)(unsafe.Add(a, uint32(mM)))
	ym = *(*int32)(unsafe.Add(a, uint32(mM)+4))
	Z4 = ym & 3
	if Z4 != 0 {
		goto Pu
	}
	Z5 = a2b
Pv:
	if Z5 != 0 {
		goto gO
	}
	if Z4 != 3 {
		goto Pw
	}
	*(*int32)(unsafe.Add(a, uint32(mM)+4)) = ym + 4
	a2d = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if a2d != 1 {
		goto bP
	}
Px:
	m.StepsLeft = c - 1
	a2e = Fn5248(m, d, b+224)
	a = m.M
	c = m.StepsLeft
	switch a2e {
	case 0:
		mN = 247
		mO = s
		goto bQ
	default:
	case 3:
		goto gO
	}
bP:
	a2l = *(*int32)(unsafe.Add(a, uint32(b)+228))
	a2m = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(a2l))) = a2m
	a2n = *(*int32)(unsafe.Add(a, uint32(b)+336))
	bt9 = *(*int64)(unsafe.Add(a, uint32(a2n+32)))
	*(*uint32)(unsafe.Add(a, uint32(b)+352)) = uint32(bt9)
	aC = *(*int32)(unsafe.Add(a, uint32(b)+372))
	aq = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	a2o = *(*int32)(unsafe.Add(a, uint32(b)+248))
	bua = *(*int64)(unsafe.Add(a, uint32(a2o-16)))
	a2p = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = b + 428
	*(*uint32)(unsafe.Add(a, uint32(b)+436)) = uint32(bua)
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = aC + 12
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = a2p
	a2q = *(*int32)(unsafe.Add(a, uint32(b)+408))
	a2r = *(*int32)(unsafe.Add(a, uint32(b)+412))
	a2s = *(*int32)(unsafe.Add(a, uint32(b)+416))
	gz = b + 520
	atq = 0
	*(*int64)(unsafe.Add(a, uint32(gz))) = atq
	*(*int64)(unsafe.Add(a, uint32(gz)+8)) = atq
	a2t = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = a2t + 1
	yn = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if yn != 0 {
		goto Py
	}
Pz:
	yo = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if yo != 0 {
		goto PA
	}
PB:
	a2w = *(*int32)(unsafe.Add(a, uint32(b)+352))
	a2x = *(*int32)(unsafe.Add(a, uint32(a2w)+52))
	a2y = *(*int32)(unsafe.Add(a, uint32(a2x)+8))
	Z7 = *(*int32)(unsafe.Add(a, uint32(a2y)+16))
	mP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	yp = 16
	a2z = *(*int32)(unsafe.Add(a, uint32(mP-yp)))
	a2A = *(*int32)(unsafe.Add(a, uint32(a2z+yp)))
	eD = int32(uint32(a2A) >> (uint(yp) % 32))
	a2B = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if uint32(eD) <= uint32(a2B) {
		goto PC
	}
	a2O = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	a2P = *(*int32)(unsafe.Add(a, uint32(aC)+88))
	a2Q = *(*int32)(unsafe.Add(a, uint32(a2P)+296))
	a2R = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	a2S = *(*int32)(unsafe.Add(a, uint32(a2R)+568))
	if a2Q == a2S {
		goto PD
	}
	aab = 50000
PE:
	if uint32(aab) <= uint32(a2O) {
		goto PF
	}
	aae = gx | 2
	mS = (eD+aae+Z7)<<3 - -64
	a2V = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	if uint32(a2V) < uint32(mS) {
		goto PG
	}
	mT = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if mT == 0 {
		goto gP
	}
	yw = *(*int32)(unsafe.Add(a, uint32(mT)+4))
	yx = (0-yw)&7 + yw
	yy = yx + mS
	a2X = *(*int32)(unsafe.Add(a, uint32(mT)+8))
	if base.B2i32(uint32(a2X) < uint32(yy))|base.B2i32(uint32(yy) < uint32(yw)) != 0 {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(mT)+4)) = yy
	if yx != 0 {
		eE = yx
		aaf = mP
		goto PH
	}
gP:
	m.StepsLeft = c - 1
	a2Y = Fn2611(m, aq, mS)
	a = m.M
	c = m.StepsLeft
	yz = a2Y
PI:
	if yz == 0 {
		goto gQ
	}
	a2Z = *(*int32)(unsafe.Add(a, uint32(b)+248))
	eE = yz
	aaf = a2Z
PH:
	a20 = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	*(*int32)(unsafe.Add(a, uint32(aq)+52)) = a20 + 1
	mU = *(*int32)(unsafe.Add(a, uint32(b)+252))
	aag = mU<<3 + 16
	if aag != 0 {
		goto PJ
	}
PK:
	if mU == eD {
		goto gR
	}
	aah = *(*int32)(unsafe.Add(a, uint32(b)+252))
	aai = eD - mU
	aaj = aai & 7
	aak = 0
	if uint32(mU-eD) <= 4294967288 {
		goto PL
	}
	aan = aak
PM:
	aao = 3
	yB = eE + (aan<<(uint(aao)%32) + aah<<(uint(aao)%32)) + 16
	aap = aaj
PN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(yB))) = -523986010112
	aaq = aap - 1
	if aaq != 0 {
		yB = yB + 8
		aap = aaq
		goto PN
	}
gR:
	if uint32(eC&255) <= 2 {
		goto PO
	}
PP:
	aas = 3
	aD = eE + aae<<(uint(aas)%32) + eD<<(uint(aas)%32)
	yC = eE + 16
gS:
	buc = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(aD)+56)) = buc
	bud = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(aD)+48)) = bud
	a24 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	mV = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = mV
	a25 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = a25
	*(*int32)(unsafe.Add(a, uint32(aD))) = gx
	*(*int32)(unsafe.Add(a, uint32(aD)+44)) = yC
	bue = *(*int64)(unsafe.Add(a, uint32(a24+24)))
	*(*int32)(unsafe.Add(a, uint32(aD)+36)) = a2q
	*(*int32)(unsafe.Add(a, uint32(aD)+32)) = a2r
	*(*int32)(unsafe.Add(a, uint32(aD)+28)) = a2s
	*(*uint32)(unsafe.Add(a, uint32(aD)+12)) = uint32(bue)
	a26 = *(*int32)(unsafe.Add(a, uint32(mV)+12))
	a27 = *(*int32)(unsafe.Add(a, uint32(a26)))
	a28 = *(*int32)(unsafe.Add(a, uint32(a27)))
	a29 = *(*int32)(unsafe.Add(a, uint32(a28)+4))
	a3a = *(*int32)(unsafe.Add(a, uint32(a29)+832))
	aat = 3
	if a3a&aat != aat {
		goto PQ
	}
PR:
	*(*int32)(unsafe.Add(a, uint32(aD))) = gx | 64
PS:
	a3c = *(*int32)(unsafe.Add(a, uint32(mV)+52))
	a3d = *(*int32)(unsafe.Add(a, uint32(a3c)+8))
	mW = *(*int32)(unsafe.Add(a, uint32(a3d)+12))
	if mW == 0 {
		goto gT
	}
	aau = mW & 7
	aav = 0
	if 8 <= uint32(mW) {
		goto PT
	}
	aay = aav
PU:
	yE = aD + aay<<3 - -64
	aaz = aau
PV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(yE))) = -523986010112
	aaA = aaz - 1
	if aaA != 0 {
		yE = yE + 8
		aaz = aaA
		goto PV
	}
gT:
	a3e = *(*int32)(unsafe.Add(a, uint32(b)+352))
	yF = *(*int32)(unsafe.Add(a, uint32(a3e)+52))
	if yF != 0 {
		goto PW
	}
	aaB = 0
PX:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aaB
	a3g = *(*int32)(unsafe.Add(a, uint32(yF)+8))
	a3h = *(*int32)(unsafe.Add(a, uint32(a3g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aD - -64 + a3h<<3
	a3i = *(*int32)(unsafe.Add(a, uint32(b)+428))
	a3j = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(a3i))) = a3j
	aaC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aaC
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aaC
	eF = *(*int32)(unsafe.Add(a, uint32(b)+416))
	aaD = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = aaD
	a3k = int32(*(*uint8)(unsafe.Add(a, uint32(aaD)+45)))
	if a3k&12 != 0 {
		goto PY
	}
PZ:
	a3l = m.G0
	aaE = 16
	cn = a3l - aaE
	m.G0 = cn
	a3m = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mX = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	aaF = 4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cn + aaF
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = mX
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = d + aaE
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = a3m
	a3n = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	a3o = int32(*(*uint8)(unsafe.Add(a, uint32(a3n)+40)))
	if a3o&aaF == 0 {
		goto P0
	}
	a3s = *(*int32)(unsafe.Add(a, uint32(mX)+4))
	if a3s&3 != 2 {
		goto P1
	}
P2:
	a3u = *(*int32)(unsafe.Add(a, uint32(eF)+44))
	a3v = *(*int32)(unsafe.Add(a, uint32(a3u-16)))
	a3w = *(*int32)(unsafe.Add(a, uint32(a3v+32)))
	a3x = int32(*(*uint8)(unsafe.Add(a, uint32(a3w)+42)))
	if a3x&128 == 0 {
		goto gU
	}
	m.StepsLeft = c - 1
	a3y = Fn6518(m, d, eF)
	a = m.M
	c = m.StepsLeft
	if a3y != 0 {
		goto gU
	}
	mY = 0
dv:
	a3E = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	a3F = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	*(*int32)(unsafe.Add(a, uint32(a3E))) = a3F
	m.G0 = cn + 16
	if mY != 0 {
		goto O0
	}
	aaH = 0
	eR = d
	eS = b
	eT = e
	eU = aaH
	eV = f
	eW = o
	eX = g
	eY = s
	eZ = t
	e0 = i
	e1 = k
	e2 = j
	e3 = l
	e4 = n
	e5 = aaH
	e6 = h
	e7 = y
	e8 = p
	e9 = u
	fa = v
	fb = q
	fc = r
	fd = w
	fs = x
	goto r
gK:
	a1W = *(*int32)(unsafe.Add(a, uint32(b)+336))
	a1X = *(*int32)(unsafe.Add(a, uint32(a1W+32)))
	mL = a1X
	goto gJ
OS:
	a1B = m.G0
	aQ = a1B - 48
	m.G0 = aQ
	yf = *(*int32)(unsafe.Add(a, uint32(d)+88))
	a1C = *(*int32)(unsafe.Add(a, uint32(h)))
	a1D = *(*int32)(unsafe.Add(a, uint32(a1C)))
	a1E = *(*int32)(unsafe.Add(a, uint32(a1D)))
	mK = *(*int32)(unsafe.Add(a, uint32(a1E)+4))
	a1F = *(*int32)(unsafe.Add(a, uint32(mK)+792))
	*(*int32)(unsafe.Add(a, uint32(mK)+792)) = a1F + 1
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = mK
	a1G = *(*int32)(unsafe.Add(a, uint32(mK)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = a1G
	ZU = *(*int32)(unsafe.Add(a, uint32(h)))
	a1H = int32(*(*uint8)(unsafe.Add(a, uint32(ZU+16))))
	if a1H&8 != 0 {
		goto P3
	}
P4:
	a1I = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aQ + 12
	yi = a1I
	yj = d + 24
	yk = 0
gV:
	*(*int32)(unsafe.Add(a, uint32(yj))) = yi
	yl = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = yf
	if yf != 0 {
		goto P5
	}
	ZZ = 0
P6:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ZZ
	if yl != 0 {
		goto P7
	}
P8:
	m.G0 = aQ + 48
	if yk != 0 {
		goto gK
	}
	gA = 247
	eG = s
	goto aL
P9:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
Qa:
	ZV = d + 24
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = ZV
	yg = base.I32_wrap_i64(ato)
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = yg
	ZW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aQ + 12
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = ZW
	if yg == 0 {
		goto Qb
	}
	a1J = *(*int32)(unsafe.Add(a, uint32(d)+112))
	m.StepsLeft = c - 1
	Fn5688(m, aQ+32, a1J, yg)
	a = m.M
	c = m.StepsLeft
	a1K = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+40)))
	if a1K == 0 {
		goto P9
	}
	atp = *(*int64)(unsafe.Add(a, uint32(aQ)+32))
	*(*int64)(unsafe.Add(a, uint32(aQ)+24)) = atp
	ZX = *(*int32)(unsafe.Add(a, uint32(d)+112))
	a1L = *(*int32)(unsafe.Add(a, uint32(ZX)+376))
	a1M = *(*int32)(unsafe.Add(a, uint32(ZX)+372))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = atp
	m.StepsLeft = c - 1
	ZY = Fn3242(m, a1L, d, a1M+8, aQ, h)
	a = m.M
	c = m.StepsLeft
	if ZY == 0 {
		goto gW
	}
	a1N = *(*int32)(unsafe.Add(a, uint32(h)))
	yh = *(*int32)(unsafe.Add(a, uint32(a1N+32)))
	a1O = int32(*(*uint8)(unsafe.Add(a, uint32(yh)+41)))
	if a1O&236 != 0 {
		goto gW
	}
	a1P = *(*int32)(unsafe.Add(a, uint32(yh)+44))
	*(*int32)(unsafe.Add(a, uint32(yh)+44)) = a1P | 16384
gW:
	a1Q = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	a1R = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	yi = a1R
	yj = a1Q
	yk = ZY
	goto gV
P3:
	ato = *(*int64)(unsafe.Add(a, uint32(ZU+48)))
	if ato&-4294967296 == -489626271744 {
		goto Qa
	}
	goto P4
Qb:
	yi = ZW
	yj = ZV
	yk = 0
	goto gV
P5:
	a1S = *(*int32)(unsafe.Add(a, uint32(yf)+4))
	ZZ = a1S
	goto P6
P7:
	a1T = *(*int32)(unsafe.Add(a, uint32(yl)+792))
	*(*int32)(unsafe.Add(a, uint32(yl)+792)) = a1T - 1
	goto P8
Pp:
	gA = 247
	eG = s
	goto aL
Pq:
	a12 = *(*int32)(unsafe.Add(a, uint32(gy)+792))
	*(*int32)(unsafe.Add(a, uint32(gy)+792)) = a12 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = gy
	a13 = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = a13
	goto Pr
gX:
	if gy == Z1 {
		gA = mZ
		eG = m0
		goto aL
	}
	yG = *(*int32)(unsafe.Add(a, uint32(d)+88))
	a3I = *(*int32)(unsafe.Add(a, uint32(b)+368))
	a3J = *(*int32)(unsafe.Add(a, uint32(a3I)+12))
	a3K = *(*int32)(unsafe.Add(a, uint32(a3J)))
	a3L = *(*int32)(unsafe.Add(a, uint32(a3K)))
	yH = *(*int32)(unsafe.Add(a, uint32(a3L)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = yH
	if yH != 0 {
		goto Qc
	}
	aaI = 0
Qd:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = aaI
	if yG == 0 {
		gA = mZ
		eG = m0
		goto aL
	}
	a3N = *(*int32)(unsafe.Add(a, uint32(yG)+792))
	*(*int32)(unsafe.Add(a, uint32(yG)+792)) = a3N - 1
	gA = mZ
	eG = m0
	goto aL
gY:
	mZ = 247
	m0 = s
	goto gX
Ps:
	m.StepsLeft = c - 1
	a14 = Fn5156(m, d, b+248)
	a = m.M
	c = m.StepsLeft
	if a14 == 0 {
		goto gY
	}
	goto Pt
bQ:
	a2j = *(*int32)(unsafe.Add(a, uint32(b)+228))
	a2k = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(a2j))) = a2k
	mZ = mN
	m0 = mO
	goto gX
gO:
	Z6 = 247
	m.StepsLeft = c - 1
	a2f = Fn4939(m, d, b+224)
	a = m.M
	c = m.StepsLeft
	switch a2f {
	case 0:
		mN = Z6
		mO = s
		goto bQ
	case 1:
		goto Qe
	default:
		goto bP
	}
Pu:
	Z5 = 0
	goto Pv
Pw:
	a2c = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ym&-4)+124)), base.Ui32(int32(1))))
	goto Px
Qe:
	a2g = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+1260))))
	if a2g != 0 {
		goto Qf
	}
Qg:
	a2i = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = a2i - 8
	mN = 368
	mO = 1
	goto bQ
Qf:
	m.StepsLeft = c - 1
	a2h = Fn5615(m, d)
	a = m.M
	c = m.StepsLeft
	if a2h == 0 {
		mN = Z6
		mO = 1
		goto bQ
	}
	goto Qg
Py:
	*(*int32)(unsafe.Add(a, uint32(gz))) = yn
	a2u = *(*int32)(unsafe.Add(a, uint32(yn)+4))
	*(*int32)(unsafe.Add(a, uint32(gz)+4)) = a2u
	goto Pz
PA:
	*(*int32)(unsafe.Add(a, uint32(gz)+8)) = yo
	a2v = *(*int32)(unsafe.Add(a, uint32(yo)+4))
	*(*int32)(unsafe.Add(a, uint32(gz)+12)) = a2v
	goto PB
dw:
	a3G = *(*int32)(unsafe.Add(a, uint32(b)+428))
	a3H = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(a3G))) = a3H
	goto gY
gQ:
	m.StepsLeft = c - 1
	Fn6684(m, aC)
	a = m.M
	c = m.StepsLeft
	goto dw
Qh:
	a23 = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	*(*int32)(unsafe.Add(a, uint32(aq)+52)) = a23 + 1
	aD = ys
	yC = mP
	goto gS
PC:
	a2C = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	a2D = *(*int32)(unsafe.Add(a, uint32(aC)+88))
	a2E = *(*int32)(unsafe.Add(a, uint32(a2D)+296))
	a2F = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	a2G = *(*int32)(unsafe.Add(a, uint32(a2F)+568))
	if a2E == a2G {
		goto Qi
	}
	Z8 = 50000
Qj:
	if uint32(Z8) <= uint32(a2C) {
		goto Qk
	}
	mQ = Z7<<3 - -64
	a2J = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	if uint32(a2J) < uint32(mQ) {
		goto Ql
	}
	mR = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if mR == 0 {
		goto gZ
	}
	yr = *(*int32)(unsafe.Add(a, uint32(mR)+4))
	ys = (0-yr)&7 + yr
	yt = ys + mQ
	a2L = *(*int32)(unsafe.Add(a, uint32(mR)+8))
	if base.B2i32(uint32(a2L) < uint32(yt))|base.B2i32(uint32(yt) < uint32(yr)) != 0 {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(mR)+4)) = yt
	if ys != 0 {
		goto Qh
	}
gZ:
	m.StepsLeft = c - 1
	a2M = Fn2611(m, aq, mQ)
	a = m.M
	c = m.StepsLeft
	yu = a2M
Qm:
	if yu == 0 {
		goto gQ
	}
	a2N = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	*(*int32)(unsafe.Add(a, uint32(aq)+52)) = a2N + 1
	aD = yu
	yC = mP
	goto gS
Qi:
	Z8 = 51000
	goto Qj
Qk:
	Z9 = 0
	yq = *(*int32)(unsafe.Add(a, uint32(aC)+84))
	a2H = int32(*(*uint8)(unsafe.Add(a, uint32(yq)+1304)))
	a2I = 1
	*(*uint8)(unsafe.Add(a, uint32(yq)+1304)) = uint8(a2I)
	m.StepsLeft = c - 1
	Fn1069(m, aC, 135, Z9)
	a = m.M
	c = m.StepsLeft
	aaa = *(*int32)(unsafe.Add(a, uint32(aC)+1100))
	if base.B2i32(aaa < 2)|base.B2i32(aaa == 3) == Z9 {
		goto Qn
	}
Qo:
	*(*uint8)(unsafe.Add(a, uint32(yq)+1304)) = uint8(a2H)
	goto dw
Qn:
	*(*int32)(unsafe.Add(a, uint32(aC)+1100)) = 4
	goto Qo
Ql:
	m.StepsLeft = c - 1
	a2K = Fn2612(m, aq, mQ)
	a = m.M
	c = m.StepsLeft
	yu = a2K
	goto Qm
PD:
	aab = 51000
	goto PE
PF:
	aac = 0
	yv = *(*int32)(unsafe.Add(a, uint32(aC)+84))
	a2T = int32(*(*uint8)(unsafe.Add(a, uint32(yv)+1304)))
	a2U = 1
	*(*uint8)(unsafe.Add(a, uint32(yv)+1304)) = uint8(a2U)
	m.StepsLeft = c - 1
	Fn1069(m, aC, 135, aac)
	a = m.M
	c = m.StepsLeft
	aad = *(*int32)(unsafe.Add(a, uint32(aC)+1100))
	if base.B2i32(aad < 2)|base.B2i32(aad == 3) == aac {
		goto Qp
	}
Qq:
	*(*uint8)(unsafe.Add(a, uint32(yv)+1304)) = uint8(a2T)
	goto dw
Qp:
	*(*int32)(unsafe.Add(a, uint32(aC)+1100)) = 4
	goto Qq
PG:
	m.StepsLeft = c - 1
	a2W = Fn2612(m, aq, mS)
	a = m.M
	c = m.StepsLeft
	yz = a2W
	goto PI
PJ:
	base.MemoryCopy(m, eE, aaf-16, aag)
	goto PK
PL:
	cl = eE + aah<<3
	aal = aak
Qr:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dN = -523986010112
	*(*int64)(unsafe.Add(a, uint32(cl+72))) = dN
	aam = cl - -64
	*(*int64)(unsafe.Add(a, uint32(aam))) = dN
	*(*int64)(unsafe.Add(a, uint32(cl+56))) = dN
	*(*int64)(unsafe.Add(a, uint32(cl+48))) = dN
	*(*int64)(unsafe.Add(a, uint32(cl+40))) = dN
	*(*int64)(unsafe.Add(a, uint32(cl+32))) = dN
	*(*int64)(unsafe.Add(a, uint32(cl+24))) = dN
	*(*int64)(unsafe.Add(a, uint32(cl+16))) = dN
	yA = aal + 8
	if aai&-8 != yA {
		cl = aam
		aal = yA
		goto Qr
	}
	if aaj == 0 {
		goto gR
	}
	aan = yA
	goto PM
PO:
	aar = 3
	a21 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	a22 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	bub = *(*int64)(unsafe.Add(a, uint32(a21+a22<<(uint(aar)%32))))
	*(*int64)(unsafe.Add(a, uint32(eE+eD<<(uint(aar)%32)+16))) = bub
	goto PP
PQ:
	a3b = *(*int32)(unsafe.Add(a, uint32(mV)+44))
	if a3b&2048 == 0 {
		goto PS
	}
	goto PR
PT:
	cm = aD
	aaw = aav
Qs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dO = -523986010112
	*(*int64)(unsafe.Add(a, uint32(cm+120))) = dO
	*(*int64)(unsafe.Add(a, uint32(cm+112))) = dO
	*(*int64)(unsafe.Add(a, uint32(cm+104))) = dO
	*(*int64)(unsafe.Add(a, uint32(cm+96))) = dO
	*(*int64)(unsafe.Add(a, uint32(cm+88))) = dO
	*(*int64)(unsafe.Add(a, uint32(cm+80))) = dO
	*(*int64)(unsafe.Add(a, uint32(cm+72))) = dO
	aax = cm - -64
	*(*int64)(unsafe.Add(a, uint32(aax))) = dO
	yD = aaw + 8
	if mW&-8 != yD {
		cm = aax
		aaw = yD
		goto Qs
	}
	if aau == 0 {
		goto gT
	}
	aay = yD
	goto PU
PW:
	a3f = *(*int32)(unsafe.Add(a, uint32(yF)+8))
	aaB = a3f + 33
	goto PX
PY:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 255
	goto PZ
g0:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	mY = 1
	goto dv
g1:
	a3D = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = a3D | 128
	goto dx
P0:
	a3p = *(*int32)(unsafe.Add(a, uint32(d)+112))
	a3q = *(*int32)(unsafe.Add(a, uint32(a3p)+548))
	if a3q == 0 {
		goto dx
	}
	m.StepsLeft = c - 1
	a3r = Fn6609(m, d+72, d, mX)
	a = m.M
	c = m.StepsLeft
	if a3r != 0 {
		goto g1
	}
	mY = 0
	goto dv
P1:
	aaG = *(*int32)(unsafe.Add(a, uint32(mX)+48))
	if aaG == 0 {
		goto g0
	}
	a3t = *(*int32)(unsafe.Add(a, uint32(aaG)))
	if a3t == 0 {
		goto g0
	}
	goto P2
gU:
	a3z = *(*int32)(unsafe.Add(a, uint32(d)+112))
	a3A = *(*int32)(unsafe.Add(a, uint32(a3z)+548))
	if a3A == 0 {
		goto dx
	}
	a3B = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	m.StepsLeft = c - 1
	a3C = Fn6609(m, d+72, d, a3B)
	a = m.M
	c = m.StepsLeft
	if a3C != 0 {
		goto g1
	}
	mY = 0
	goto dv
Qc:
	a3M = *(*int32)(unsafe.Add(a, uint32(yH)+4))
	aaI = a3M
	goto Qd
O2:
	a3Q = int32(*(*uint8)(unsafe.Add(a, uint32(m1)+1)))
	if a3Q != 1 {
		goto bN
	}
	goto du
O3:
	a3P = int32(*(*uint8)(unsafe.Add(a, uint32(m1)+24)))
	if a3P&2 != 0 {
		goto du
	}
	goto bN
O1:
	a3O = int32(*(*uint8)(unsafe.Add(a, uint32(m1)+32)))
	if a3O&64 != 0 {
		goto du
	}
	goto bN
O4:
	a3W = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if a3W&1 == 0 {
		co = m2
		goto gM
	}
	goto O5
O6:
	a3Z = *(*int32)(unsafe.Add(a, 8))
	aaM = a3Z
	aaN = 0
	goto O7
O8:
	aaQ = base.B2i32(uint32(aaP) <= 12)
	goto O9
Pa:
	aaU = int32(1) << (uint(aaT) % 32)
	goto Pb
Pc:
	a34 = *(*int32)(unsafe.Add(a, uint32(yM)))
	if a34 == co {
		i2 = yM
		goto bO
	}
	goto Pd
Pf:
	a35 = *(*int32)(unsafe.Add(a, uint32(yP)))
	if a35 == co {
		i2 = yP
		goto bO
	}
	goto Pg
Ph:
	a36 = *(*int32)(unsafe.Add(a, uint32(aa6)+8))
	aa7 = a36 + 33
	goto Pi
Pj:
	yT = yR
	yU = yS
Qt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yV = int32(uint32(yU) >> 1)
	aa8 = yT + yV<<4
	yW = *(*int32)(unsafe.Add(a, uint32(aa8)))
	a37 = base.B2i32(uint32(yW) < uint32(m3))
	if uint32(yW) < uint32(m3) {
		goto Qu
	}
	yX = yT
Qv:
	if uint32(yW) < uint32(m3) {
		goto Qw
	}
	yY = yV
Qx:
	if yY != 0 {
		yT = yX
		yU = yY
		goto Qt
	}
	m4 = yX
	goto Pk
Qu:
	yX = aa8 + 16
	goto Qv
Qw:
	yY = yU + (yV ^ -1)
	goto Qx
Pl:
	yZ = 0
	goto Po
Pm:
	aa9 = m4
	goto Pn
w1:
	buh = int64(*(*uint32)(unsafe.Add(a, uint32(m5+32))))
	j7 = buh | -498216206336
	goto be
wS:
	y1 = abp
	goto wT
wU:
	abq = y1
	goto wV
e4:
	abB = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = abB + 8
	bui = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(abB))) = bui
	abC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = abC
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = abC
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	abD = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = abD + 5
	a4O = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a4P = int32(*(*uint8)(unsafe.Add(a, uint32(abD)+5)))
	aa = a4O | a4P
	goto b
wW:
	m.StepsLeft = c - 1
	a4N = Fn4327(m, d, f, j, e)
	a = m.M
	c = m.StepsLeft
	if a4N == 0 {
		goto eh
	}
	goto e4
bd:
	y4 = 0
	*(*uint16)(unsafe.Add(a, uint32(al)+44)) = uint16(y4)
	abu = 12
	abv = d + abu
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = abv
	*(*int32)(unsafe.Add(a, uint32(al)+32)) = y4
	a4G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = a4G
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = abv
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = y4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = al + abu
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = al + 24
	abw = al + 32
	abx = al + 20
	aby = al + 40
	m.StepsLeft = c - 1
	a4H = Fn6854(m, d, j, f, abw, abx, aby)
	a = m.M
	c = m.StepsLeft
	if a4H != 0 {
		goto Qy
	}
	abz = m6
Qz:
	a4J = *(*int32)(unsafe.Add(a, uint32(al)+12))
	a4K = *(*int32)(unsafe.Add(a, uint32(al)+16))
	*(*int32)(unsafe.Add(a, uint32(a4J))) = a4K
	a4L = *(*int32)(unsafe.Add(a, uint32(al)+24))
	a4M = *(*int32)(unsafe.Add(a, uint32(al)+28))
	*(*int32)(unsafe.Add(a, uint32(a4L))) = a4M
	abA = abz
	goto wZ
wX:
	abt = y3 + y2<<3 + 16
	goto wY
Qy:
	m.StepsLeft = c - 1
	a4I = Fn4329(m, d, abw, abx, j, aby, e)
	a = m.M
	c = m.StepsLeft
	abz = a4I
	goto Qz
wK:
	y6 = abG
	goto wL
wM:
	abH = y6
	goto wN
e3:
	abS = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = abS + 8
	buj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(abS))) = buj
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	abT = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = abT + 5
	a5a = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a5b = int32(*(*uint8)(unsafe.Add(a, uint32(abT)+5)))
	aa = a5a | a5b
	goto b
wO:
	m.StepsLeft = c - 1
	a49 = Fn4327(m, d, y7, j, e)
	a = m.M
	c = m.StepsLeft
	if a49 == 0 {
		goto ei
	}
	goto e3
bc:
	za = 0
	*(*uint16)(unsafe.Add(a, uint32(am)+44)) = uint16(za)
	abL = 12
	abM = d + abL
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = abM
	*(*int32)(unsafe.Add(a, uint32(am)+32)) = za
	a42 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(am)+28)) = a42
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = abM
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = za
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = am + abL
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = am + 24
	abN = am + 32
	abO = am + 20
	abP = am + 40
	m.StepsLeft = c - 1
	a43 = Fn6854(m, d, j, y7, abN, abO, abP)
	a = m.M
	c = m.StepsLeft
	if a43 != 0 {
		goto QA
	}
	abQ = m7
QB:
	a45 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	a46 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	*(*int32)(unsafe.Add(a, uint32(a45))) = a46
	a47 = *(*int32)(unsafe.Add(a, uint32(am)+24))
	a48 = *(*int32)(unsafe.Add(a, uint32(am)+28))
	*(*int32)(unsafe.Add(a, uint32(a47))) = a48
	abR = abQ
	goto wR
wP:
	abK = y9 + y8<<3 + 16
	goto wQ
QA:
	m.StepsLeft = c - 1
	a44 = Fn4329(m, d, abN, abO, j, abP, e)
	a = m.M
	c = m.StepsLeft
	abQ = a44
	goto QB
QC:
	if a5n == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	ab6 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ab6 + 5
	a5u = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a5v = int32(*(*uint8)(unsafe.Add(a, uint32(ab6)+5)))
	aa = a5u | a5v
	goto b
QD:
	ab0 = zb + 8
	if ab0 != 0 {
		goto QE
	}
	zc = 4
QF:
	if zc != 0 {
		goto QG
	}
	ab1 = 4
QH:
	a5j = *(*int32)(unsafe.Add(a, uint32(abZ<<2+ab1)))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = d + 24
	a5k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ai + 12
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = a5k
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = a5j & -8
	a5l = 0
	*(*uint16)(unsafe.Add(a, uint32(ai)+8)) = uint16(a5l)
	ab2 = ai + 20
	ab3 = ai + 44
	ab4 = ai + 32
	ab5 = ai + 4
	m.StepsLeft = c - 1
	a5m = Fn6854(m, d, ab2, a5c+abW, ab3, ab4, ab5)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	a5n = Fn4329(m, d, ab3, ab4, ab2, ab5, a5e-abV)
	a = m.M
	c = m.StepsLeft
	a5o = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	a5p = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	*(*int32)(unsafe.Add(a, uint32(a5o))) = a5p
	a5q = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	a5r = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	*(*int32)(unsafe.Add(a, uint32(a5q))) = a5r
	a5s = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	a5t = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	*(*int32)(unsafe.Add(a, uint32(a5s))) = a5t
	m.G0 = ai + 48
	goto QC
wI:
	abZ = *(*int32)(unsafe.Add(a, uint32(a5d)+1))
	a5i = *(*int32)(unsafe.Add(a, uint32(zb)))
	if uint32(abZ) < uint32(a5i) {
		goto QD
	}
	goto wJ
QE:
	zc = ab0
	goto QF
QG:
	ab1 = zc
	goto QH
wB:
	ze = ab8
	goto wC
wD:
	ab9 = ze
	goto wE
wG:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
wF:
	a5E = *(*int32)(unsafe.Add(a, uint32(b)+428))
	zf = int32(uint32(a5E) >> 8)
	a5F = *(*int32)(unsafe.Add(a, uint32(m8)))
	a5G = *(*int32)(unsafe.Add(a, uint32(a5F)+4))
	acc = int32(uint32(a5G)>>6) & 31
	if uint32(zf) < uint32(acc) {
		goto QI
	}
	a5H = *(*int32)(unsafe.Add(a, uint32(m8)+8))
	acd = a5H + (zf-acc)<<3
QJ:
	buk = *(*int64)(unsafe.Add(a, uint32(acd)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = buk
	a5I = *(*int32)(unsafe.Add(a, uint32(b)+520))
	a5J = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(a5I))) = a5J
	goto wH
QI:
	acd = m8 + zf<<3 + 16
	goto QJ
wx:
	zh = act
	goto wy
wz:
	acu = zh
	goto wA
wv:
	a6b = m.G0
	av = a6b - 16
	m.G0 = av
	Fm = *(*int64)(unsafe.Add(a, uint32(zi)))
	if Fm&-4294967296 == -498216206336 {
		goto QK
	}
	dP = Fm
QL:
	fr = dP & -4294967296
	if fr != -541165879296 {
		goto QM
	}
	m.StepsLeft = c - 1
	a6g = Fn1778(m, d, base.I32_wrap_i64(dP), 0)
	a = m.M
	c = m.StepsLeft
	bM = a6g
n:
	m.G0 = av + 16
	if bM == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(zi))) = base.I64_extend_i32_u(bM) | -489626271744
	goto ww
QN:
	a6u = *(*int32)(unsafe.Add(a, uint32(d)+112))
	a6v = *(*int32)(unsafe.Add(a, uint32(a6u)+uint32(_consts[13])))
	a6w = *(*int32)(unsafe.Add(a, uint32(a6v)+1300))
	bM = a6w
	goto n
QO:
	a6s = *(*int32)(unsafe.Add(a, uint32(av)))
	a6t = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(a6s))) = a6t
	bM = 0
	goto n
QK:
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = Fm
	*(*int32)(unsafe.Add(a, uint32(av))) = d + 52
	a6c = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = a6c
	m.StepsLeft = c - 1
	a6d = Fn6869(m, d, 3, av+8)
	a = m.M
	c = m.StepsLeft
	if a6d == 0 {
		goto QO
	}
	bus = *(*int64)(unsafe.Add(a, uint32(av)+8))
	a6e = *(*int32)(unsafe.Add(a, uint32(av)))
	a6f = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(a6e))) = a6f
	dP = bus
	goto QL
QP:
	if uint64(dP) <= 18446743528248705023 {
		goto QQ
	}
	if fr <= -493921239041 {
		goto QR
	}
	if fr != -493921239040 {
		goto QS
	}
	*(*uint32)(unsafe.Add(a, uint32(av)+8)) = uint32(dP)
	*(*int32)(unsafe.Add(a, uint32(av))) = d + 32
	a6l = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = a6l
	m.StepsLeft = c - 1
	a6m = Fn5390(m, d, av+8, 10)
	a = m.M
	c = m.StepsLeft
	a6n = *(*int32)(unsafe.Add(a, uint32(av)))
	a6o = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(a6n))) = a6o
	bM = a6m
	goto n
QM:
	if fr != -489626271744 {
		goto QP
	}
	bM = base.I32_wrap_i64(dP)
	goto n
QQ:
	m.StepsLeft = c - 1
	a6h = Fn1790(m, d, base.F64_reinterpret_i64(dP), 10)
	a = m.M
	c = m.StepsLeft
	bM = a6h
	goto n
g2:
	a6p = *(*int32)(unsafe.Add(a, uint32(d)+112))
	a6q = *(*int32)(unsafe.Add(a, uint32(a6p)+uint32(_consts[13])))
	a6r = *(*int32)(unsafe.Add(a, uint32(a6q)+2112))
	bM = a6r
	goto n
QR:
	if fr == -532575944704 {
		goto QN
	}
	if fr != -515396075520 {
		goto g2
	}
	a6i = *(*int32)(unsafe.Add(a, uint32(d)+112))
	a6j = *(*int32)(unsafe.Add(a, uint32(a6i)+uint32(_consts[13])))
	if base.I32_wrap_i64(dP) != 0 {
		goto QT
	}
	acw = 544
QU:
	a6k = *(*int32)(unsafe.Add(a, uint32(a6j+acw)))
	bM = a6k
	goto n
QT:
	acw = 1876
	goto QU
QS:
	if fr != -485331304448 {
		goto g2
	}
	acx = 0
	m.StepsLeft = c - 1
	Fn1069(m, d, 634, acx)
	a = m.M
	c = m.StepsLeft
	bM = acx
	goto n
wr:
	zk = acE
	goto ws
wt:
	acF = zk
	goto wu
wn:
	zm = acI
	goto wo
wp:
	acJ = zm
	goto wq
wi:
	zo = acN
	goto wj
wk:
	acO = zo
	goto wl
wm:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
we:
	ac6 = base.I32_wrap_i64(j8)
	goto wf
wg:
	a7a = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	ac9 = int32(uint32(a7a)>>8) + ac8
	a7b = *(*int32)(unsafe.Add(a, uint32(b)+368))
	a7c = *(*int32)(unsafe.Add(a, uint32(a7b)+52))
	i3 = *(*int32)(unsafe.Add(a, uint32(a7c)+8))
	ada = *(*int32)(unsafe.Add(a, uint32(i3)))
	zp = ada + i3
	a7d = int32(*(*uint8)(unsafe.Add(a, uint32(i3+32))))
	adb = a7d & 3
	if adb != 0 {
		goto QV
	}
	adc = i3
QW:
	a7e = *(*int32)(unsafe.Add(a, uint32(adc)))
	if uint32((a7e-ada)>>2) <= uint32(ac9) {
		goto c
	}
	if zp != 0 {
		goto QX
	}
	zq = 4
QY:
	if zq != 0 {
		goto QZ
	}
	add = 4
Q0:
	a7f = *(*int32)(unsafe.Add(a, uint32(ac9<<2+add)))
	ade = a7f + (i3 - eH) + 33
	goto wh
QV:
	adc = zp - adb<<2
	goto QW
QX:
	zq = zp
	goto QY
QZ:
	add = zq
	goto Q0
e2:
	*(*int32)(unsafe.Add(a, uint32(cp)+20)) = zs
	a7t = *(*int32)(unsafe.Add(a, uint32(cp)+32))
	*(*int32)(unsafe.Add(a, uint32(cp)+32)) = a7t | 16
	gB = zs
	goto bb
Q1:
	*(*int32)(unsafe.Add(a, uint32(dm)+24)) = zr
	a7s = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = a7s | 8
	gB = zr
	goto bb
wd:
	adh = 12
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = d + adh
	a7m = *(*int32)(unsafe.Add(a, uint32(cp)+60))
	a7n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj + 4
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = a7n
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = a7m & -4
	*(*int32)(unsafe.Add(a, uint32(aj))) = dm
	a7o = *(*int32)(unsafe.Add(a, uint32(cp)+56))
	m.StepsLeft = c - 1
	adi = Fn5256(m, d, aj+adh, int32(uint32(a7o)>>7), aj)
	a = m.M
	c = m.StepsLeft
	if adi != 0 {
		zs = adi
		goto e2
	}
	gB = 0
	goto bb
wc:
	a7j = *(*int32)(unsafe.Add(a, uint32(cp)+44))
	buw = *(*int64)(unsafe.Add(a, uint32(a7j-16)))
	*(*uint32)(unsafe.Add(a, uint32(aj)+12)) = uint32(buw)
	adg = 12
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = d + adg
	a7k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj + 4
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = a7k
	*(*int32)(unsafe.Add(a, uint32(aj))) = dm
	a7l = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	m.StepsLeft = c - 1
	zr = Fn5256(m, d, aj+adg, a7l, aj)
	a = m.M
	c = m.StepsLeft
	if zr != 0 {
		goto Q1
	}
	gB = 0
	goto bb
v9:
	ads = adr
	goto wa
wb:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
v4:
	adz = zu
	adA = i4
	adB = ady
Q2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	adC = 1
	adD = adA - adC
	adE = *(*int32)(unsafe.Add(a, uint32(adz+16)))
	adF = adB - adC
	if adF != 0 {
		adz = adE
		adA = adD
		adB = adF
		goto Q2
	}
	zv = adE
	adG = adD
	goto v5
v7:
	adM = i5 + zt<<3 + 16
	goto v8
vQ:
	adU = zw
	adV = i6
	adW = adT
Q3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	adX = 1
	adY = adV - adX
	adZ = *(*int32)(unsafe.Add(a, uint32(adU+16)))
	ad0 = adW - adX
	if ad0 != 0 {
		adU = adZ
		adV = adY
		adW = ad0
		goto Q3
	}
	zx = adZ
	ad1 = adY
	goto vR
vT:
	zy = dp + bN<<3 + 16
	goto vU
vV:
	a79 = *(*int32)(unsafe.Add(a, uint32(m9)+4))
	a8a = *(*int32)(unsafe.Add(a, uint32(a79)+68))
	a8b = m.G1
	a8c = *(*int32)(unsafe.Add(a, uint32(a8b+172)))
	if a8a != a8c {
		goto ao
	}
	goto vW
Q4:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	goto v3
cg:
	a8i = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+273)))
	if a8i != 1 {
		goto P
	}
	a8j = *(*int32)(unsafe.Add(a, uint32(dp&-1048576)))
	if a8j != 0 {
		goto P
	}
	if ad7 != 0 {
		goto Q5
	}
Q6:
	*(*int32)(unsafe.Add(a, uint32(aM)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(aM)+192)) = bN
	*(*int32)(unsafe.Add(a, uint32(aM)+188)) = dp
	a8l = *(*int32)(unsafe.Add(a, uint32(aM)+172))
	a8m = *(*int32)(unsafe.Add(a, uint32(aM)+184))
	if uint32(a8l) < uint32(a8m) {
		goto P
	}
	m.StepsLeft = c - 1
	Fn3388(m, aM, 21)
	a = m.M
	c = m.StepsLeft
	goto P
vX:
	ad8 = bN + 1
	if uint32(ad8) < uint32(gC) {
		goto cg
	}
	a8g = *(*int32)(unsafe.Add(a, uint32(aM)+196))
	zA = ad8
	zB = a8g + gC
	goto vY
vZ:
	zC = bN
	goto v0
v1:
	aea = zB
	goto v2
Q5:
	m.StepsLeft = c - 1
	a8k = Fn1126(m, aM+160, aM+188)
	a = m.M
	c = m.StepsLeft
	if a8k == 0 {
		goto Q4
	}
	goto Q6
eY:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
vI:
	m.StepsLeft = c - 1
	a8u = Fn6480(m, zD, na)
	a = m.M
	c = m.StepsLeft
	nb = a8u
	goto eZ
vJ:
	m.StepsLeft = c - 1
	a8t = Fn5670(m, zD, na)
	a = m.M
	c = m.StepsLeft
	nb = a8t
	goto eZ
vK:
	zF = aed
	goto vL
vM:
	aee = zF
	goto vN
vO:
	*(*int32)(unsafe.Add(a, uint32(ay))) = zG
	m.StepsLeft = c - 1
	Fn1071(m, d, 101, ay)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, zG)
	a = m.M
	c = m.StepsLeft
	goto vP
vF:
	aef = base.I32_wrap_i64(pd)
	goto vG
vH:
	a8E = m.G0
	az = a8E - 32
	m.G0 = az
	a8F = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	a8G = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = az + 8
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = a8G
	zH = *(*int32)(unsafe.Add(a, uint32(n)))
	a8H = int32(*(*uint8)(unsafe.Add(a, uint32(a8F<<3)+uint32(_consts[10]))))
	switch a8H - 9 {
	case 0:
		goto Q7
	default:
	case 3:
		goto Q8
	}
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+48))
	if zI == 0 {
		goto g3
	}
	aeg = *(*int32)(unsafe.Add(a, uint32(gD)+1))
	a8K = *(*int32)(unsafe.Add(a, uint32(zI)))
	if uint32(a8K) <= uint32(aeg) {
		goto g3
	}
	aeh = zI + 8
	if aeh != 0 {
		goto Q9
	}
	zJ = 4
Ra:
	if zJ != 0 {
		goto Rb
	}
	aei = 4
Rc:
	a8L = *(*int32)(unsafe.Add(a, uint32(aeg<<2+aei)))
	nc = a8L & -8
g4:
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = nc
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = d + 48
	*(*int32)(unsafe.Add(a, uint32(az)+28)) = nc
	a8M = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = az + 20
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = a8M
	m.StepsLeft = c - 1
	zK = Fn5995(m, d, az+28, 0)
	a = m.M
	c = m.StepsLeft
	if zK != 0 {
		goto Rd
	}
Re:
	a8N = *(*int32)(unsafe.Add(a, uint32(az)+20))
	a8O = *(*int32)(unsafe.Add(a, uint32(az)+24))
	*(*int32)(unsafe.Add(a, uint32(a8N))) = a8O
	a8P = *(*int32)(unsafe.Add(a, uint32(az)+8))
	a8Q = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(a8P))) = a8Q
	m.G0 = az + 32
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
g3:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
Q7:
	m.StepsLeft = c - 1
	a8J = Fn6480(m, zH, gD)
	a = m.M
	c = m.StepsLeft
	nc = a8J
	goto g4
Q8:
	m.StepsLeft = c - 1
	a8I = Fn5670(m, zH, gD)
	a = m.M
	c = m.StepsLeft
	nc = a8I
	goto g4
Q9:
	zJ = aeh
	goto Ra
Rb:
	aei = zJ
	goto Rc
Rd:
	*(*int32)(unsafe.Add(a, uint32(az))) = zK
	m.StepsLeft = c - 1
	Fn1071(m, d, 100, az)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, zK)
	a = m.M
	c = m.StepsLeft
	goto Re
vC:
	aej = base.I32_wrap_i64(pe)
	goto vD
vE:
	a8V = m.G0
	aA = a8V - 32
	m.G0 = aA
	a8W = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	a8X = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aA + 8
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = a8X
	zL = *(*int32)(unsafe.Add(a, uint32(n)))
	a8Y = int32(*(*uint8)(unsafe.Add(a, uint32(a8W<<3)+uint32(_consts[10]))))
	switch a8Y - 9 {
	case 0:
		goto Rf
	default:
	case 3:
		goto Rg
	}
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+48))
	if zM == 0 {
		goto g5
	}
	aek = *(*int32)(unsafe.Add(a, uint32(gE)+1))
	a81 = *(*int32)(unsafe.Add(a, uint32(zM)))
	if uint32(a81) <= uint32(aek) {
		goto g5
	}
	ael = zM + 8
	if ael != 0 {
		goto Rh
	}
	zN = 4
Ri:
	if zN != 0 {
		goto Rj
	}
	aem = 4
Rk:
	a82 = *(*int32)(unsafe.Add(a, uint32(aek<<2+aem)))
	nd = a82 & -8
g6:
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = nd
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = d + 48
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = nd
	a83 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aA + 20
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = a83
	m.StepsLeft = c - 1
	zO = Fn5995(m, d, aA+28, 0)
	a = m.M
	c = m.StepsLeft
	if zO != 0 {
		goto Rl
	}
Rm:
	a84 = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	a85 = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	*(*int32)(unsafe.Add(a, uint32(a84))) = a85
	a86 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	a87 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(a86))) = a87
	m.G0 = aA + 32
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
g5:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
Rf:
	m.StepsLeft = c - 1
	a80 = Fn6480(m, zL, gE)
	a = m.M
	c = m.StepsLeft
	nd = a80
	goto g6
Rg:
	m.StepsLeft = c - 1
	a8Z = Fn5670(m, zL, gE)
	a = m.M
	c = m.StepsLeft
	nd = a8Z
	goto g6
Rh:
	zN = ael
	goto Ri
Rj:
	aem = zN
	goto Rk
Rl:
	*(*int32)(unsafe.Add(a, uint32(aA))) = zO
	m.StepsLeft = c - 1
	Fn1071(m, d, 100, aA)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, zO)
	a = m.M
	c = m.StepsLeft
	goto Rm
vo:
	aeq = zP
	aer = i8
	aes = aep
Rn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aet = 1
	aeu = aer - aet
	aev = *(*int32)(unsafe.Add(a, uint32(aeq+16)))
	aew = aes - aet
	if aew != 0 {
		aeq = aev
		aer = aeu
		aes = aew
		goto Rn
	}
	zQ = aev
	aex = aeu
	goto vp
vr:
	zR = dr + bO<<3 + 16
	goto vs
vt:
	a9x = *(*int32)(unsafe.Add(a, uint32(ne)+4))
	a9y = *(*int32)(unsafe.Add(a, uint32(a9x)+68))
	a9z = m.G1
	a9A = *(*int32)(unsafe.Add(a, uint32(a9z+172)))
	if a9y != a9A {
		goto an
	}
	goto vu
Ro:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	goto vB
cf:
	a9G = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+273)))
	if a9G != 1 {
		goto O
	}
	a9H = *(*int32)(unsafe.Add(a, uint32(dr&-1048576)))
	if a9H != 0 {
		goto O
	}
	if aeD != 0 {
		goto Rp
	}
Rq:
	*(*int32)(unsafe.Add(a, uint32(aN)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(aN)+192)) = bO
	*(*int32)(unsafe.Add(a, uint32(aN)+188)) = dr
	a9J = *(*int32)(unsafe.Add(a, uint32(aN)+172))
	a9K = *(*int32)(unsafe.Add(a, uint32(aN)+184))
	if uint32(a9J) < uint32(a9K) {
		goto O
	}
	m.StepsLeft = c - 1
	Fn3388(m, aN, 21)
	a = m.M
	c = m.StepsLeft
	goto O
vv:
	aeE = bO + 1
	if uint32(aeE) < uint32(gF) {
		goto cf
	}
	a9E = *(*int32)(unsafe.Add(a, uint32(aN)+196))
	zT = aeE
	zU = a9E + gF
	goto vw
vx:
	zV = bO
	goto vy
vz:
	aeG = zU
	goto vA
Rp:
	m.StepsLeft = c - 1
	a9I = Fn1126(m, aN+160, aN+188)
	a = m.M
	c = m.StepsLeft
	if a9I == 0 {
		goto Ro
	}
	goto Rq
vm:
	a9O = *(*int32)(unsafe.Add(a, uint32(b)+416))
	a9P = *(*int32)(unsafe.Add(a, uint32(a9O)+12))
	cq = a9P
bR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	zW = *(*int32)(unsafe.Add(a, uint32(cq)))
	aeJ = *(*int32)(unsafe.Add(a, uint32(zW)))
	bu = *(*int32)(unsafe.Add(a, uint32(aeJ)))
	if bu == 25511608 {
		goto Rr
	}
Rs:
	aeK = 0
	if base.B2i32(base.B2i32(bu == 25511608)|base.B2i32(bu == 25511560)|(base.B2i32(bu == 25511672)|base.B2i32(bu == 25511648))|(base.B2i32(bu == 25511536)|base.B2i32(bu == 25511512)|(base.B2i32(bu == 25511488)|base.B2i32(bu == 25511584))) == aeK)&base.B2i32(bu != 25511464) == aeK {
		goto Rt
	}
	a9S = int32(*(*uint8)(unsafe.Add(a, uint32(zW)+4)))
	if a9S&48 != 0 {
		goto g7
	}
	a9T = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	if a9T != 25500332 {
		goto g7
	}
	a9U = *(*int32)(unsafe.Add(a, uint32(cq+24)))
	cq = a9U
	goto bR
Rr:
	a9Q = int32(*(*uint8)(unsafe.Add(a, uint32(zW)+8)))
	if a9Q&2 == 0 {
		aeL = cq
		goto vn
	}
	goto Rs
Rt:
	a9R = *(*int32)(unsafe.Add(a, uint32(cq+16)))
	cq = a9R
	goto bR
g7:
	a9V = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+6)))
	if a9V&2 != 0 {
		cq = 0
		goto bR
	}
	a9W = *(*int32)(unsafe.Add(a, uint32(aeJ)+4))
	a9X = *(*int32)(unsafe.Add(a, uint32(a9W)+72))
	cq = a9X
	goto bR
vk:
	bab = *(*int32)(unsafe.Add(a, uint32(aeQ)+24))
	bac = *(*int32)(unsafe.Add(a, uint32(bab+24)))
	aeS = bac + aeP<<3
	buz = int64(*(*uint32)(unsafe.Add(a, uint32(aeS)+20)))
	if buz<<32 == -506806140928 {
		goto q8
	}
	aeT = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aeT + 8
	buA = *(*int64)(unsafe.Add(a, uint32(aeS+16)))
	*(*int64)(unsafe.Add(a, uint32(aeT))) = buA
	goto vl
vj:
	bap = *(*int32)(unsafe.Add(a, uint32(b)+416))
	ae1 = *(*int32)(unsafe.Add(a, uint32(bap)+24))
	baq = *(*int32)(unsafe.Add(a, uint32(ae1+24)))
	ae2 = baq + aeZ<<3
	Fp = *(*int64)(unsafe.Add(a, uint32(ae2)+16))
	if Fp&-4294967296 == -506806140928 {
		goto q7
	}
	bar = *(*int32)(unsafe.Add(a, uint32(b)+408))
	zX = bar - 8
	hb = *(*int64)(unsafe.Add(a, uint32(zX)))
	if hb&-4294967296 == -506806140928 {
		goto q6
	}
	gG = ae2 + 16
	bas = *(*int32)(unsafe.Add(a, uint32(ae1&-1048576)))
	if bas != 0 {
		goto Ru
	}
	baD = m.G0
	gH = baD - 16
	m.G0 = gH
	hd = *(*int64)(unsafe.Add(a, uint32(gG)))
	if uint64(hd) < 18446743571198377984 {
		goto aM
	}
	jb = base.I32_wrap_i64(hd)
	ng = jb & -1048576
	baE = *(*int32)(unsafe.Add(a, uint32(ng)))
	if baE != 0 {
		goto aM
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(ng)+32))
	baF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(zZ)+8))))
	if baF == 0 {
		goto aM
	}
	baG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ng+int32(uint32(jb)>>6)&16380-192)))))
	if int32(uint32(baG)>>(uint(int32(uint32(jb)>>3))%32))&1 != 0 {
		goto aM
	}
	baH = int32(*(*uint8)(unsafe.Add(a, uint32(zZ)+16)))
	if baH == 1 {
		goto Rv
	}
Rw:
	baM = *(*int32)(unsafe.Add(a, uint32(zZ)+4))
	baN = int32(*(*uint8)(unsafe.Add(a, uint32(jb&-4096)+4)))
	baO = *(*int32)(unsafe.Add(a, uint32(baN<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, baM, jb, baO)
	a = m.M
	c = m.StepsLeft
aM:
	Fq = *(*int64)(unsafe.Add(a, uint32(zX)))
	*(*int64)(unsafe.Add(a, uint32(gG))) = Fq
	if uint64(Fq) < 18446743571198377984 {
		goto g8
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Fq)&-1048576)))
	if z0 == 0 {
		goto g8
	}
	if 18446743571198377984 <= uint64(hd) {
		goto Rx
	}
Ry:
	*(*int32)(unsafe.Add(a, uint32(gH)+8)) = gG
	m.StepsLeft = c - 1
	Fn1422(m, z0, z0, gH+8, 19)
	a = m.M
	c = m.StepsLeft
af:
	m.G0 = gH + 16
	goto eW
Ru:
	if uint64(Fp) < 18446743571198377984 {
		hc = hb
		goto aN
	}
	ja = base.I32_wrap_i64(Fp)
	nf = ja & -1048576
	bat = *(*int32)(unsafe.Add(a, uint32(nf)))
	if bat != 0 {
		hc = hb
		goto aN
	}
	zY = *(*int32)(unsafe.Add(a, uint32(nf)+32))
	bau = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(zY)+8))))
	if bau == 0 {
		hc = hb
		goto aN
	}
	bav = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nf+int32(uint32(ja)>>6)&16380-192)))))
	if int32(uint32(bav)>>(uint(int32(uint32(ja)>>3))%32))&1 != 0 {
		hc = hb
		goto aN
	}
	baw = int32(*(*uint8)(unsafe.Add(a, uint32(zY)+16)))
	if baw == 1 {
		goto Rz
	}
RA:
	baA = *(*int32)(unsafe.Add(a, uint32(zY)+4))
	baB = int32(*(*uint8)(unsafe.Add(a, uint32(ja&-4096)+4)))
	baC = *(*int32)(unsafe.Add(a, uint32(baB<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, baA, ja, baC)
	a = m.M
	c = m.StepsLeft
	buD = *(*int64)(unsafe.Add(a, uint32(zX)))
	hc = buD
aN:
	*(*int64)(unsafe.Add(a, uint32(gG))) = hc
	goto eW
Rz:
	bax = *(*int32)(unsafe.Add(a, uint32(nf)+4))
	bay = *(*int32)(unsafe.Add(a, uint32(bax)+68))
	baz = *(*int32)(unsafe.Add(a, uint32(q3)))
	if bay != baz {
		hc = hb
		goto aN
	}
	goto RA
Rv:
	baI = *(*int32)(unsafe.Add(a, uint32(ng)+4))
	baJ = *(*int32)(unsafe.Add(a, uint32(baI)+68))
	baK = m.G1
	baL = *(*int32)(unsafe.Add(a, uint32(baK+172)))
	if baJ != baL {
		goto aM
	}
	goto Rw
g8:
	if uint64(hd) < 18446743571198377984 {
		goto af
	}
	jc = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(hd)&-1048576)))
	if jc == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(gH)+12)) = gG
	baQ = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+273)))
	if baQ != 1 {
		goto af
	}
	baR = *(*int32)(unsafe.Add(a, uint32(jc)+28))
	if gG == baR {
		goto RB
	}
	m.StepsLeft = c - 1
	Fn1413(m, jc, gH+12)
	a = m.M
	c = m.StepsLeft
	goto af
Rx:
	baP = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(hd)&-1048576)))
	if baP != 0 {
		goto af
	}
	goto Ry
RB:
	*(*int32)(unsafe.Add(a, uint32(jc)+28)) = 0
	goto af
u7:
	z2 = afd
	goto u8
u9:
	afe = z2
	goto va
eU:
	bbO = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	bbP = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(bbO))) = bbP
	z5 = 0
	goto vh
vb:
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = afj
	goto ve
vc:
	afk = 7
	goto vd
vf:
	atC = -532575944704
	goto vg
vi:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
u6:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
u4:
	ds = b + 223
	bbZ = m.G0
	nh = bbZ - 16
	m.G0 = nh
	bb0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1292)))
	if bb0 == 0 {
		goto RC
	}
	afx = *(*int32)(unsafe.Add(a, uint32(d)+132))
	bb2 = int32(*(*uint8)(unsafe.Add(a, uint32(afx)+33)))
	if bb2 == 1 {
		goto RD
	}
RE:
	bb4 = 0
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(bb4)
E:
	m.G0 = nh + 16
	buQ = int64(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	bco = *(*int32)(unsafe.Add(a, uint32(b)+408))
	z7 = bco
	atE = buQ | -515396075520
	goto u5
RC:
	bb1 = 0
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(bb1)
	goto E
RF:
	atD = *(*int64)(unsafe.Add(a, uint32(e)))
	if atD&-4294967296 != -498216206336 {
		goto RG
	}
	ni = base.I32_wrap_i64(atD)
	bb6 = *(*int32)(unsafe.Add(a, uint32(ni)))
	bb7 = *(*int32)(unsafe.Add(a, uint32(bb6)))
	bb8 = *(*int32)(unsafe.Add(a, uint32(bb7)))
	if bb8 != 25380976 {
		goto RH
	}
	afA = *(*int32)(unsafe.Add(a, uint32(ni+16)))
	if afA&1 == 0 {
		goto RI
	}
	z6 = 0
	afB = *(*int32)(unsafe.Add(a, uint32(d+88)))
	bcf = *(*int32)(unsafe.Add(a, uint32(afB+1080)))
	if bcf != 0 {
		nj = z6
		goto dy
	}
	bcg = *(*int32)(unsafe.Add(a, uint32(afB)+72))
	bch = *(*int32)(unsafe.Add(a, uint32(bcg+56)))
	afC = *(*int32)(unsafe.Add(a, uint32(bch)+516))
	if afC == 0 {
		nj = z6
		goto dy
	}
	afD = *(*int32)(unsafe.Add(a, uint32(ni)))
	bci = *(*int32)(unsafe.Add(a, uint32(afD)))
	bcj = *(*int32)(unsafe.Add(a, uint32(bci)+8))
	if afC != bcj {
		nj = z6
		goto dy
	}
	bck = int32(*(*uint8)(unsafe.Add(a, uint32(afD)+4)))
	nj = base.B2i32(bck&15 == 0)
dy:
	if nj == 0 {
		goto RJ
	}
	if afA&2 == 0 {
		goto RK
	}
	bcn = 1
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(bcn)
	goto E
RD:
	bb3 = *(*int32)(unsafe.Add(a, uint32(afx)+8))
	if bb3 == 0 {
		goto RF
	}
	goto RE
RG:
	bb5 = 1
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(bb5)
	goto E
RH:
	*(*int64)(unsafe.Add(a, uint32(nh)+8)) = -523986010112
	bb9 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	bca = *(*int32)(unsafe.Add(a, uint32(bb9)+uint32(_consts[13])))
	bcb = *(*int32)(unsafe.Add(a, uint32(bca)+1772))
	afy = nh + 8
	m.StepsLeft = c - 1
	bcc = Fn6861(m, d, ni, bcb, afy)
	a = m.M
	c = m.StepsLeft
	if bcc != 0 {
		goto RL
	}
	afz = 0
RM:
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(afz)
	goto E
RL:
	m.StepsLeft = c - 1
	bcd = Fn1956(m, afy)
	a = m.M
	c = m.StepsLeft
	afz = bcd ^ 1
	goto RM
RI:
	bce = 0
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(bce)
	goto E
RJ:
	bcl = 0
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(bcl)
	goto E
RK:
	bcm = 0
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(bcm)
	goto E
u2:
	afG = afF - 16
	pf = *(*int64)(unsafe.Add(a, uint32(afG)))
	if pf&-4294967296 != -498216206336 {
		Fr = pf
		goto g9
	}
	afH = base.I32_wrap_i64(pf)
	bcr = *(*int32)(unsafe.Add(a, uint32(afH)))
	bcs = *(*int32)(unsafe.Add(a, uint32(bcr)))
	bct = *(*int32)(unsafe.Add(a, uint32(bcs)))
	if bct != 25380976 {
		Fr = pf
		goto g9
	}
	buR = *(*int64)(unsafe.Add(a, uint32(afH+24)))
	Fr = buR
g9:
	*(*int64)(unsafe.Add(a, uint32(afG))) = Fr
	goto u3
u1:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
uW:
	m.StepsLeft = c - 1
	bcC = Fn6404(m, d, 682, 0)
	a = m.M
	c = m.StepsLeft
	if bcC != 0 {
		goto ha
	}
	bcD = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	if bcD < 2 {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = 0
	z9 = d + 1104
	bcE = *(*int32)(unsafe.Add(a, uint32(d)+1104))
	if z9 == bcE {
		goto RN
	}
RO:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	Ab = d + 1128
	bcF = *(*int32)(unsafe.Add(a, uint32(d)+1128))
	if Ab == bcF {
		goto RP
	}
RQ:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = 0
ha:
	bcG = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	Ad = bcG
	goto uZ
RN:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	Aa = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1104)) = Aa + 3936
	afP = *(*int32)(unsafe.Add(a, uint32(Aa)+3940))
	*(*int32)(unsafe.Add(a, uint32(d)+1108)) = afP
	*(*int32)(unsafe.Add(a, uint32(afP))) = z9
	*(*int32)(unsafe.Add(a, uint32(Aa)+3940)) = z9
	goto RO
RP:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = 0
	Ac = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1128)) = Ac + 3816
	afQ = *(*int32)(unsafe.Add(a, uint32(Ac)+3820))
	*(*int32)(unsafe.Add(a, uint32(d)+1132)) = afQ
	*(*int32)(unsafe.Add(a, uint32(afQ))) = Ab
	*(*int32)(unsafe.Add(a, uint32(Ac)+3820)) = Ab
	goto RQ
uX:
	afR = bcI
	goto uY
u0:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
uP:
	Af = base.I32_wrap_i64(atG)
	bcQ = *(*int32)(unsafe.Add(a, uint32(Af)))
	bcR = *(*int32)(unsafe.Add(a, uint32(bcQ)))
	bcS = *(*int32)(unsafe.Add(a, uint32(bcR)))
	if bcS == 25488168 {
		Ah = Af
		goto hb
	}
	Ag = Af
RR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	gJ = Fn5120(m, Ag)
	a = m.M
	c = m.StepsLeft
	if gJ != 0 {
		goto RS
	}
RT:
	if gJ == 0 {
		goto RU
	}
	bcT = *(*int32)(unsafe.Add(a, uint32(gJ)))
	bcU = *(*int32)(unsafe.Add(a, uint32(bcT)))
	bcV = *(*int32)(unsafe.Add(a, uint32(bcU)))
	if bcV == 25488168 {
		goto RV
	}
	afX = 0
RW:
	Ah = afX
hb:
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = Ah
	bcW = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	afY = bcW
	goto uQ
RS:
	if Ag != gJ {
		Ag = gJ
		goto RR
	}
	goto RT
RU:
	Ah = 0
	goto hb
RV:
	afX = gJ
	goto RW
uR:
	m.StepsLeft = c - 1
	bcY = Fn6404(m, d, 681, 0)
	a = m.M
	c = m.StepsLeft
	if bcY != 0 {
		goto hc
	}
	bcZ = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	if bcZ < 2 {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = 0
	Ai = d + 1104
	bc0 = *(*int32)(unsafe.Add(a, uint32(d)+1104))
	if Ai == bc0 {
		goto RX
	}
RY:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	Ak = d + 1128
	bc1 = *(*int32)(unsafe.Add(a, uint32(d)+1128))
	if Ak == bc1 {
		goto RZ
	}
R0:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = 0
hc:
	bc2 = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	Am = bc2
	goto uU
RX:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	Aj = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1104)) = Aj + 3936
	afZ = *(*int32)(unsafe.Add(a, uint32(Aj)+3940))
	*(*int32)(unsafe.Add(a, uint32(d)+1108)) = afZ
	*(*int32)(unsafe.Add(a, uint32(afZ))) = Ai
	*(*int32)(unsafe.Add(a, uint32(Aj)+3940)) = Ai
	goto RY
RZ:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = 0
	Al = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1128)) = Al + 3816
	af0 = *(*int32)(unsafe.Add(a, uint32(Al)+3820))
	*(*int32)(unsafe.Add(a, uint32(d)+1132)) = af0
	*(*int32)(unsafe.Add(a, uint32(af0))) = Ak
	*(*int32)(unsafe.Add(a, uint32(Al)+3820)) = Ak
	goto R0
uS:
	af1 = bc4
	goto uT
uV:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	atH = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = atH
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = atH
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
uK:
	m.StepsLeft = c - 1
	bdd = Fn6772(m, d, base.I32_wrap_i64(Fs), An)
	a = m.M
	c = m.StepsLeft
	nl = bdd
	goto eT
uL:
	m.StepsLeft = c - 1
	bde = Fn6726(m, d, e)
	a = m.M
	c = m.StepsLeft
	nl = bde
	goto eT
uM:
	Ao = base.I32_wrap_i64(Fs)
	goto uN
uO:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
uB:
	Ar = age
	goto uC
uD:
	agf = Ar
	goto uE
uF:
	bds = *(*int32)(unsafe.Add(a, uint32(agi<<2)+uint32(_consts[16])))
	As = bds
	goto uG
uH:
	m.StepsLeft = c - 1
	bdt = Fn6865(m, d, f, ab, l, 8637760, As)
	a = m.M
	c = m.StepsLeft
	agj = bdt
	goto uI
uJ:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 0
	bdx = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bdx - 8
	agk = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = agk + 5
	bdy = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bdz = int32(*(*uint8)(unsafe.Add(a, uint32(agk)+5)))
	aa = bdy | bdz
	goto b
uA:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
hd:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
uw:
	bdJ = *(*int32)(unsafe.Add(a, uint32(n)))
	Av = *(*int32)(unsafe.Add(a, uint32(bdJ)+48))
	if Av == 0 {
		goto hd
	}
	ago = *(*int32)(unsafe.Add(a, uint32(Au)+1))
	bdK = *(*int32)(unsafe.Add(a, uint32(Av)))
	if uint32(bdK) <= uint32(ago) {
		goto hd
	}
	agp = Av + 8
	if agp != 0 {
		goto R1
	}
	Aw = 4
R2:
	if Aw != 0 {
		goto R3
	}
	agq = 4
R4:
	bdL = *(*int32)(unsafe.Add(a, uint32(ago<<2+agq)))
	bdM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bdM
	*(*int32)(unsafe.Add(a, uint32(aR))) = d + 20
	agr = bdL & -8
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = agr
	bdN = *(*int32)(unsafe.Add(a, uint32(agr)+4))
	ags = int32(uint32(bdN)>>6) & 31
	if uint32(ags) <= 16 {
		goto R5
	}
	agt = 25
R6:
	agu = 0
	m.StepsLeft = c - 1
	bdP = Fn1633(m, d, agt&255, agu, aR+8, agu)
	a = m.M
	c = m.StepsLeft
	bdQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	bdR = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*int32)(unsafe.Add(a, uint32(bdQ))) = bdR
	Ay = bdP
	goto uz
R1:
	Aw = agp
	goto R2
R3:
	agq = Aw
	goto R4
R5:
	bdO = int32(*(*uint8)(unsafe.Add(a, uint32(ags)+uint32(_consts[17]))))
	agt = bdO
	goto R6
ux:
	if uint32(Ax) <= 16 {
		goto R7
	}
	agv = 25
R8:
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aR)+8)) = uint8(agv)
	goto uy
R7:
	bdS = int32(*(*uint8)(unsafe.Add(a, uint32(Ax)+uint32(_consts[17]))))
	agv = bdS
	goto R8
he:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
us:
	bd3 = *(*int32)(unsafe.Add(a, uint32(n)))
	AB = *(*int32)(unsafe.Add(a, uint32(bd3)+48))
	if AB == 0 {
		goto he
	}
	agB = *(*int32)(unsafe.Add(a, uint32(AA)+1))
	bd4 = *(*int32)(unsafe.Add(a, uint32(AB)))
	if uint32(bd4) <= uint32(agB) {
		goto he
	}
	agC = AB + 8
	if agC != 0 {
		goto R9
	}
	AC = 4
Sa:
	if AC != 0 {
		goto Sb
	}
	agD = 4
Sc:
	bd5 = *(*int32)(unsafe.Add(a, uint32(agB<<2+agD)))
	bd6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bd6
	*(*int32)(unsafe.Add(a, uint32(aS))) = d + 20
	agE = bd5 & -8
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = agE
	bd7 = *(*int32)(unsafe.Add(a, uint32(agE)+4))
	agF = int32(uint32(bd7)>>6) & 31
	if uint32(agF) <= 16 {
		goto Sd
	}
	agG = 25
Se:
	agH = 0
	m.StepsLeft = c - 1
	bd9 = Fn1633(m, d, agG&255, agH, aS+8, agH)
	a = m.M
	c = m.StepsLeft
	bea = *(*int32)(unsafe.Add(a, uint32(aS)))
	beb = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	*(*int32)(unsafe.Add(a, uint32(bea))) = beb
	AE = bd9
	goto uv
R9:
	AC = agC
	goto Sa
Sb:
	agD = AC
	goto Sc
Sd:
	bd8 = int32(*(*uint8)(unsafe.Add(a, uint32(agF)+uint32(_consts[17]))))
	agG = bd8
	goto Se
ut:
	if uint32(AD) <= 16 {
		goto Sf
	}
	agI = 25
Sg:
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aS)+8)) = uint8(agI)
	goto uu
Sf:
	bec = int32(*(*uint8)(unsafe.Add(a, uint32(AD)+uint32(_consts[17]))))
	agI = bec
	goto Sg
uq:
	*(*uint32)(unsafe.Add(a, uint32(b)+332)) = uint32(atK)
	bu8 = *(*int64)(unsafe.Add(a, uint32(AF-16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+328)) = uint32(bu8)
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = -1
	m.StepsLeft = c - 1
	beh = Fn6863(m, d, f, l, b+520)
	a = m.M
	c = m.StepsLeft
	if beh != 0 {
		goto Sh
	}
Si:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
Sj:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 0
	bei = *(*int32)(unsafe.Add(a, uint32(b)+408))
	agM = bei
	goto ur
Sh:
	agL = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if agL == 0 {
		goto Sj
	}
	m.StepsLeft = c - 1
	Fn11038(m, d, agL, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto Si
ul:
	AH = agR
	goto um
un:
	agS = AH
	goto uo
up:
	agV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = agV
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = agV
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
Sk:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	beZ = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = beZ - 16
	ahn = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ahn + 1
	be0 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	be1 = int32(*(*uint8)(unsafe.Add(a, uint32(ahn)+1)))
	aa = be0 | be1
	goto b
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
uk:
	beV = *(*int32)(unsafe.Add(a, uint32(ahm<<2)+uint32(_consts[9])))
	m.StepsLeft = c - 1
	beW = Fn6838(m, d, f, ab, AI-8, beV)
	a = m.M
	c = m.StepsLeft
	beX = *(*int32)(unsafe.Add(a, uint32(b)+520))
	beY = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(beX))) = beY
	if beW != 0 {
		goto Sk
	}
	goto hf
dz:
	beT = *(*int32)(unsafe.Add(a, uint32(b)+520))
	beU = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(beT))) = beU
	goto hf
cd:
	m.StepsLeft = c - 1
	beR = Fn6727(m, d, AJ, ab)
	a = m.M
	c = m.StepsLeft
	if beR == 0 {
		goto dz
	}
	goto eR
ub:
	jd = base.I32_wrap_i64(pg) | 4
	goto ba
Sl:
	ahk = base.I32_wrap_i64(pg)
	if ahk < 0 {
		goto cd
	}
	ahl = 1
	jd = ahk<<(uint(ahl)%32) | ahl
	goto ba
ua:
	if j9 == -541165879296 {
		goto Sl
	}
	if j9 != -498216206336 {
		goto cd
	}
	AK = 0
	bez = m.G0
	bP = bez - 16
	m.G0 = bP
	bvc = *(*int64)(unsafe.Add(a, uint32(AJ)))
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = bvc
	*(*int32)(unsafe.Add(a, uint32(bP))) = d + 52
	beA = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bP
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = beA
	agY = bP + 8
	m.StepsLeft = c - 1
	beB = Fn6869(m, d, 3, agY)
	a = m.M
	c = m.StepsLeft
	if beB == AK {
		gM = AK
		goto aO
	}
	ph = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	Ft = ph & -4294967296
	if Ft != -541165879296 {
		goto Sm
	}
	ag9 = base.I32_wrap_i64(ph)
	if ag9 < 0 {
		goto hg
	}
	AR = 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ag9<<(uint(AR)%32) | AR
	gM = AR
aO:
	beJ = *(*int32)(unsafe.Add(a, uint32(bP)))
	beK = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	*(*int32)(unsafe.Add(a, uint32(beJ))) = beK
	m.G0 = bP + 16
	if gM != 0 {
		goto eR
	}
	goto dz
hg:
	m.StepsLeft = c - 1
	beI = Fn6727(m, d, agY, ab)
	a = m.M
	c = m.StepsLeft
	gM = beI
	goto aO
Sn:
	*(*int32)(unsafe.Add(a, uint32(ab))) = base.I32_wrap_i64(ph) | 4
	gM = 1
	goto aO
Sm:
	if Ft == -485331304448 {
		goto Sn
	}
	if Ft != -489626271744 {
		goto hg
	}
	AL = base.I32_wrap_i64(ph)
	agZ = *(*int32)(unsafe.Add(a, uint32(AL)))
	if agZ&8 == 0 {
		goto So
	}
	gK = agZ
	gL = AL
Sp:
	if gK&512 == 0 {
		AQ = gL
		goto hh
	}
	if gK&2048 != 0 {
		goto Sq
	}
	beD = *(*int32)(unsafe.Add(a, uint32(gL)+8))
	if gK&64 != 0 {
		goto Sr
	}
	eI = beD
Ss:
	nm = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	if gK&1024 != 0 {
		goto St
	}
	beG = int32(*(*uint16)(unsafe.Add(a, uint32(eI))))
	ag4 = (beG + 208) & 255
	if uint32(nm) < 2 {
		nn = ag4
		goto dA
	}
	ag5 = ag4
	AO = eI + 2
Su:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	beH = int32(*(*uint16)(unsafe.Add(a, uint32(AO))))
	ag6 = ag5*10 + (beH+208)&255
	ag7 = AO + 2
	if uint32(ag7) < uint32(eI+nm<<1) {
		ag5 = ag6
		AO = ag7
		goto Su
	}
	AP = ag6
Sv:
	if AP < 0 {
		AQ = gL
		goto hh
	}
	nn = AP
dA:
	ag8 = 1
	AQ = nn<<(uint(ag8)%32) | ag8
hh:
	*(*int32)(unsafe.Add(a, uint32(ab))) = AQ
	gM = 1
	goto aO
So:
	m.StepsLeft = c - 1
	AM = Fn6706(m, d, AL)
	a = m.M
	c = m.StepsLeft
	if AM == 0 {
		gM = AK
		goto aO
	}
	beC = *(*int32)(unsafe.Add(a, uint32(AM)))
	gK = beC
	gL = AM
	goto Sp
Sq:
	nn = int32(uint32(gK) >> 16)
	goto dA
Sr:
	eI = gL + 8
	goto Ss
St:
	beE = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	ag0 = (beE - 48) & 255
	if uint32(nm) < 2 {
		nn = ag0
		goto dA
	}
	ag1 = ag0
	AN = eI + 1
Sw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	beF = int32(*(*uint8)(unsafe.Add(a, uint32(AN))))
	ag2 = ag1*10 + (beF-48)&255
	ag3 = AN + 1
	if uint32(ag3) < uint32(eI+nm) {
		ag1 = ag2
		AN = ag3
		goto Sw
	}
	AP = ag2
	goto Sv
uc:
	m.StepsLeft = c - 1
	AT = Fn6706(m, d, AS)
	a = m.M
	c = m.StepsLeft
	if AT == 0 {
		goto dz
	}
	beL = *(*int32)(unsafe.Add(a, uint32(AT)))
	gN = beL
	gO = AT
	goto ud
ue:
	np = int32(uint32(gN) >> 16)
	goto ce
uf:
	eJ = gO + 8
	goto ug
uh:
	beN = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	ahb = (beN - 48) & 255
	if uint32(no) < 2 {
		np = ahb
		goto ce
	}
	ahc = ahb
	AU = eJ + 1
Sx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	beO = int32(*(*uint8)(unsafe.Add(a, uint32(AU))))
	ahd = ahc*10 + (beO-48)&255
	ahe = AU + 1
	if uint32(ahe) < uint32(eJ+no) {
		ahc = ahd
		AU = ahe
		goto Sx
	}
	AW = ahd
	goto uj
t1:
	AX = gP<<3 + 8
	aht = gP ^ -1 + ahs
Sy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	be4 = *(*int32)(unsafe.Add(a, uint32(nq)+12))
	atL = *(*int64)(unsafe.Add(a, uint32(be4+AX)))
	if uint64(atL) < 18446743571198377984 {
		goto aP
	}
	je = base.I32_wrap_i64(atL)
	nr = je & -1048576
	be5 = *(*int32)(unsafe.Add(a, uint32(nr)))
	if be5 != 0 {
		goto aP
	}
	AY = *(*int32)(unsafe.Add(a, uint32(nr)+32))
	be6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(AY)+8))))
	if be6 == 0 {
		goto aP
	}
	be7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nr+int32(uint32(je)>>6)&16380-192)))))
	if int32(uint32(be7)>>(uint(int32(uint32(je)>>3))%32))&1 != 0 {
		goto aP
	}
	be8 = int32(*(*uint8)(unsafe.Add(a, uint32(AY)+16)))
	if be8 == 1 {
		goto Sz
	}
SA:
	bfc = *(*int32)(unsafe.Add(a, uint32(AY)+4))
	bfd = int32(*(*uint8)(unsafe.Add(a, uint32(je&-4096)+4)))
	bfe = *(*int32)(unsafe.Add(a, uint32(bfd<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, bfc, je, bfe)
	a = m.M
	c = m.StepsLeft
aP:
	ahu = aht - 1
	if ahu != 0 {
		AX = AX + 8
		aht = ahu
		goto Sy
	}
	bff = *(*int32)(unsafe.Add(a, uint32(nq)+12))
	ahv = bff - 16
	goto t2
Sz:
	be9 = *(*int32)(unsafe.Add(a, uint32(nr)+4))
	bfa = *(*int32)(unsafe.Add(a, uint32(be9)+68))
	bfb = *(*int32)(unsafe.Add(a, uint32(q3)))
	if bfa != bfb {
		goto aP
	}
	goto SA
t3:
	ahx = A0 - 16
	bfh = *(*int32)(unsafe.Add(a, uint32(ahx)))
	*(*int32)(unsafe.Add(a, uint32(ahx))) = bfh | 128
	bfi = *(*int32)(unsafe.Add(a, uint32(AZ)+12))
	*(*int64)(unsafe.Add(a, uint32(bfi+gP<<3))) = -506806140927
	goto a9
cc:
	bfm = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+273)))
	if bfm != 1 {
		goto dB
	}
	bfn = *(*int32)(unsafe.Add(a, uint32(A1&-1048576)))
	if bfn != 0 {
		goto dB
	}
	if ahy != 0 {
		goto SB
	}
SC:
	*(*int32)(unsafe.Add(a, uint32(aO)+196)) = ns
	*(*int32)(unsafe.Add(a, uint32(aO)+192)) = eK
	*(*int32)(unsafe.Add(a, uint32(aO)+188)) = A1
	bfp = *(*int32)(unsafe.Add(a, uint32(aO)+172))
	bfq = *(*int32)(unsafe.Add(a, uint32(aO)+184))
	if uint32(bfp) < uint32(bfq) {
		goto dB
	}
	m.StepsLeft = c - 1
	Fn3388(m, aO, 21)
	a = m.M
	c = m.StepsLeft
dB:
	goto a9
t4:
	ahz = eK + ns
	if uint32(ahz) < uint32(gQ) {
		goto cc
	}
	bfk = *(*int32)(unsafe.Add(a, uint32(aO)+196))
	A2 = ahz
	A3 = bfk + gQ
	goto t5
t6:
	A4 = eK
	goto t7
t8:
	ahB = A3
	goto t9
SD:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
SB:
	m.StepsLeft = c - 1
	bfo = Fn1126(m, aO+160, aO+188)
	a = m.M
	c = m.StepsLeft
	if bfo == 0 {
		goto SD
	}
	goto SC
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
tS:
	m.StepsLeft = c - 1
	Fn11038(m, d, 27, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto a8
tY:
	bf9 = *(*int32)(unsafe.Add(a, uint32(b)+520))
	bga = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(bf9))) = bga
	goto a8
tT:
	atM = (Fu + 1) & 4294967295
	m.StepsLeft = c - 1
	bfv = Fn1146(m, d, f, atM)
	a = m.M
	c = m.StepsLeft
	if bfv != 0 {
		atN = atM
		goto t0
	}
	goto a8
tU:
	ahE = 1
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ak<<(uint(ahE)%32) | ahE
	goto tZ
tV:
	if uint32(ak) <= 9999 {
		goto SE
	}
	A7 = base.I32_div_u_s(ak, int32(10000))
	if uint32(ak) <= 99999 {
		goto SF
	}
	A8 = 1
	bfH = int32(*(*uint16)(unsafe.Add(a, uint32(A7<<(uint(A8)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(bfH)
	ahL = ak - A7*10000
	ahM = 65535
	ahN = 100
	ahO = base.I32_div_u_s(ahL&ahM, ahN)
	bfI = int32(*(*uint16)(unsafe.Add(a, uint32(ahO<<(uint(A8)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(ae)+2)) = uint16(bfI)
	bfJ = int32(*(*uint16)(unsafe.Add(a, uint32((ahL-ahO*ahN)&ahM<<(uint(A8)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(ae)+4)) = uint16(bfJ)
	bQ = b + 434
	goto f
SE:
	if uint32(ak) <= 99 {
		goto SG
	}
	ahF = ak & 65535
	A6 = base.I32_div_u_s(ahF, int32(100))
	if uint32(ak) <= 999 {
		goto SH
	}
	ahG = 1
	bfC = int32(*(*uint16)(unsafe.Add(a, uint32(A6<<(uint(ahG)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(bfC)
	bfD = int32(*(*uint16)(unsafe.Add(a, uint32((ak-A6*100)&65535<<(uint(ahG)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(ae)+2)) = uint16(bfD)
	bQ = b + 432
	goto f
SG:
	if !(uint32(ak) <= 9) {
		bfy = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[8]))))
		*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(bfy)
		bQ = b + 430
		goto f
	}
	bfx = ak | 48
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bfx)
	bQ = b + 429
	goto f
SH:
	bfz = A6 | 48
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bfz)
	bfA = base.I32_rem_u_s(ahF, int32(100))
	bfB = int32(*(*uint16)(unsafe.Add(a, uint32(bfA<<1)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(ae)+1)) = uint16(bfB)
	bQ = b + 431
	goto f
SF:
	bfE = A7 | 48
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bfE)
	ahH = base.I32_rem_u_s(ak, int32(10000))
	ahI = 100
	ahJ = base.I32_div_u_s(ahH, ahI)
	ahK = 1
	bfF = int32(*(*uint16)(unsafe.Add(a, uint32(ahJ<<(uint(ahK)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(ae)+1)) = uint16(bfF)
	bfG = int32(*(*uint16)(unsafe.Add(a, uint32((ahH-ahJ*ahI)&65535<<(uint(ahK)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(ae)+3)) = uint16(bfG)
	bQ = b + 433
	goto f
tW:
	A9 = base.I32_div_u_s(ak, int32(1000000))
	if !(uint32(ak) <= 9999999) {
		nt = 1
		bfO = int32(*(*uint16)(unsafe.Add(a, uint32(A9<<(uint(nt)%32))+uint32(_consts[8]))))
		*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(bfO)
		ahW = ak - A9*1000000
		ahX = 10000
		ahY = base.I32_div_u_s(ahW, ahX)
		bfP = int32(*(*uint16)(unsafe.Add(a, uint32(ahY<<(uint(nt)%32))+uint32(_consts[8]))))
		*(*uint16)(unsafe.Add(a, uint32(ae)+2)) = uint16(bfP)
		ahZ = ahW - ahY*ahX
		ah0 = 65535
		ah1 = 100
		ah2 = base.I32_div_u_s(ahZ&ah0, ah1)
		bfQ = int32(*(*uint16)(unsafe.Add(a, uint32(ah2<<(uint(nt)%32))+uint32(_consts[8]))))
		*(*uint16)(unsafe.Add(a, uint32(ae)+4)) = uint16(bfQ)
		bfR = int32(*(*uint16)(unsafe.Add(a, uint32((ahZ-ah2*ah1)&ah0<<(uint(nt)%32))+uint32(_consts[8]))))
		*(*uint16)(unsafe.Add(a, uint32(ae)+6)) = uint16(bfR)
		bQ = b + 436
		goto f
	}
	bfK = A9 + 48
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bfK)
	ahP = base.I32_rem_u_s(ak, int32(1000000))
	ahQ = 10000
	ahR = base.I32_div_u_s(ahP, ahQ)
	Ba = 1
	bfL = int32(*(*uint16)(unsafe.Add(a, uint32(ahR<<(uint(Ba)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(ae)+1)) = uint16(bfL)
	ahS = ahP - ahR*ahQ
	ahT = 65535
	ahU = 100
	ahV = base.I32_div_u_s(ahS&ahT, ahU)
	bfM = int32(*(*uint16)(unsafe.Add(a, uint32(ahV<<(uint(Ba)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(ae)+3)) = uint16(bfM)
	bfN = int32(*(*uint16)(unsafe.Add(a, uint32((ahS-ahV*ahU)&ahT<<(uint(Ba)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(ae)+5)) = uint16(bfN)
	bQ = b + 435
	goto f
tX:
	bfS = Bb | 48
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bfS)
	ah3 = base.I32_rem_u_s(ak, int32(100000000))
	ah4 = 1000000
	ah5 = base.I32_div_u_s(ah3, ah4)
	nu = 1
	bfT = int32(*(*uint16)(unsafe.Add(a, uint32(ah5<<(uint(nu)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(ae)+1)) = uint16(bfT)
	ah6 = ah3 - ah5*ah4
	ah7 = 10000
	ah8 = base.I32_div_u_s(ah6, ah7)
	bfU = int32(*(*uint16)(unsafe.Add(a, uint32(ah8<<(uint(nu)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(ae)+3)) = uint16(bfU)
	ah9 = ah6 - ah8*ah7
	aia = 65535
	aib = 100
	aic = base.I32_div_u_s(ah9&aia, aib)
	bfV = int32(*(*uint16)(unsafe.Add(a, uint32(aic<<(uint(nu)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(ae)+5)) = uint16(bfV)
	bfW = int32(*(*uint16)(unsafe.Add(a, uint32((ah9-aic*aib)&aia<<(uint(nu)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(ae)+7)) = uint16(bfW)
	bQ = b + 437
	goto f
tM:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = 0
	Bd = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1128)) = Bd + 3816
	air = *(*int32)(unsafe.Add(a, uint32(Bd)+3820))
	*(*int32)(unsafe.Add(a, uint32(d)+1132)) = air
	*(*int32)(unsafe.Add(a, uint32(air))) = gR
	*(*int32)(unsafe.Add(a, uint32(Bd)+3820)) = gR
	goto tN
tO:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	Bf = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1104)) = Bf + 3936
	ais = *(*int32)(unsafe.Add(a, uint32(Bf)+3940))
	*(*int32)(unsafe.Add(a, uint32(d)+1108)) = ais
	*(*int32)(unsafe.Add(a, uint32(ais))) = Be
	*(*int32)(unsafe.Add(a, uint32(Bf)+3940)) = Be
	goto tP
tQ:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = 0
	Bg = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1128)) = Bg + 3816
	ait = *(*int32)(unsafe.Add(a, uint32(Bg)+3820))
	*(*int32)(unsafe.Add(a, uint32(d)+1132)) = ait
	*(*int32)(unsafe.Add(a, uint32(ait))) = gR
	*(*int32)(unsafe.Add(a, uint32(Bg)+3820)) = gR
	goto tR
SI:
	aiC = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aiC + 8
	bve = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(aiC))) = bve
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	aiD = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aiD + 1
	bgC = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bgD = int32(*(*uint8)(unsafe.Add(a, uint32(aiD)+1)))
	aa = bgC | bgD
	goto b
tK:
	aiw = *(*int32)(unsafe.Add(a, uint32(b)+408))
	aix = 8
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aiw + aix
	*(*int64)(unsafe.Add(a, uint32(aiw))) = -532575944704
	bgq = *(*int32)(unsafe.Add(a, uint32(b)+408))
	Bi = 0
	bgr = m.G0
	cs = bgr - 16
	m.G0 = cs
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = Bi
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = d + 12
	bgs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cs + 4
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = bgs
	m.StepsLeft = c - 1
	bgt = Fn6741(m, d, bgq-aix)
	a = m.M
	c = m.StepsLeft
	if bgt == Bi {
		Bn = Bi
		goto hi
	}
	gS = d + 1128
	bgu = *(*int32)(unsafe.Add(a, uint32(d)+1128))
	if gS == bgu {
		goto SJ
	}
SK:
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = 0
	bgv = *(*int32)(unsafe.Add(a, uint32(d)+1140))
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = bgv
	Bk = d + 1104
	bgw = *(*int32)(unsafe.Add(a, uint32(d)+1104))
	if Bk == bgw {
		goto SL
	}
SM:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	bgx = *(*int32)(unsafe.Add(a, uint32(d)+1128))
	if gS == bgx {
		goto SN
	}
SO:
	aiB = 0
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = aiB
	bgy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+1260))))
	if bgy == aiB {
		Bn = 1
		goto hi
	}
	m.StepsLeft = c - 1
	bgz = Fn5615(m, d)
	a = m.M
	c = m.StepsLeft
	Bn = bgz
hi:
	bgA = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	bgB = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	*(*int32)(unsafe.Add(a, uint32(bgA))) = bgB
	m.G0 = cs + 16
	if Bn != 0 {
		goto SI
	}
	goto tL
SJ:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = 0
	Bj = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1128)) = Bj + 3816
	aiy = *(*int32)(unsafe.Add(a, uint32(Bj)+3820))
	*(*int32)(unsafe.Add(a, uint32(d)+1132)) = aiy
	*(*int32)(unsafe.Add(a, uint32(aiy))) = gS
	*(*int32)(unsafe.Add(a, uint32(Bj)+3820)) = gS
	goto SK
SL:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	Bl = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1104)) = Bl + 3936
	aiz = *(*int32)(unsafe.Add(a, uint32(Bl)+3940))
	*(*int32)(unsafe.Add(a, uint32(d)+1108)) = aiz
	*(*int32)(unsafe.Add(a, uint32(aiz))) = Bk
	*(*int32)(unsafe.Add(a, uint32(Bl)+3940)) = Bk
	goto SM
SN:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = 0
	Bm = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1128)) = Bm + 3816
	aiA = *(*int32)(unsafe.Add(a, uint32(Bm)+3820))
	*(*int32)(unsafe.Add(a, uint32(d)+1132)) = aiA
	*(*int32)(unsafe.Add(a, uint32(aiA))) = gS
	*(*int32)(unsafe.Add(a, uint32(Bm)+3820)) = gS
	goto SO
tI:
	m.StepsLeft = c - 1
	bgF = Fn5615(m, d)
	a = m.M
	c = m.StepsLeft
	if bgF == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto tJ
tG:
	m.StepsLeft = c - 1
	bgJ = Fn5615(m, d)
	a = m.M
	c = m.StepsLeft
	if bgJ == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto tH
tp:
	m.StepsLeft = c - 1
	bgM = Fn5615(m, d)
	a = m.M
	c = m.StepsLeft
	if bgM == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto tq
tr:
	m.StepsLeft = c - 1
	Fn6748(m, d, e, 0)
	a = m.M
	c = m.StepsLeft
	goto tF
tt:
	bR = ct
	goto a7
tu:
	bR = ct
	goto a7
tv:
	bR = ct
	goto a7
tw:
	m.StepsLeft = c - 1
	Fn3537(m, a8)
	a = m.M
	c = m.StepsLeft
	bR = a8
	goto a7
tx:
	if ct != bR {
		ct = bR
		goto ts
	}
	goto ty
tz:
	aiR = bR
	goto tA
tB:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	Br = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1104)) = Br + 3936
	aiS = *(*int32)(unsafe.Add(a, uint32(Br)+3940))
	*(*int32)(unsafe.Add(a, uint32(d)+1108)) = aiS
	*(*int32)(unsafe.Add(a, uint32(aiS))) = Bq
	*(*int32)(unsafe.Add(a, uint32(Br)+3940)) = Bq
	bg8 = *(*int32)(unsafe.Add(a, uint32(b)+528))
	aiT = bg8
	goto tC
tD:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = 0
	Bt = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1128)) = Bt + 3816
	aiU = *(*int32)(unsafe.Add(a, uint32(Bt)+3820))
	*(*int32)(unsafe.Add(a, uint32(d)+1132)) = aiU
	*(*int32)(unsafe.Add(a, uint32(aiU))) = Bs
	*(*int32)(unsafe.Add(a, uint32(Bt)+3820)) = Bs
	goto tE
tn:
	m.StepsLeft = c - 1
	Bu = Fn6416(m, d, -1, e, 25355324)
	a = m.M
	c = m.StepsLeft
	if Bu != 0 {
		goto SP
	}
SQ:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
SP:
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Bu
	m.StepsLeft = c - 1
	Fn11038(m, d, 94, b+80, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, Bu)
	a = m.M
	c = m.StepsLeft
	goto SQ
to:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
tl:
	bhh = *(*int32)(unsafe.Add(a, uint32(b)+416))
	m.StepsLeft = c - 1
	bhi = Fn2494(m, d, bhh)
	a = m.M
	c = m.StepsLeft
	if bhi == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto tm
tg:
	Bw = ai1
	goto th
ti:
	ai2 = Bw
	goto tj
tk:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
te:
	bhx = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bhy = m.G0
	By = bhy - 32
	m.G0 = By
	bhz = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bhA = *(*int32)(unsafe.Add(a, uint32(bhz)+656))
	if bhA != 0 {
		goto SR
	}
SS:
	m.G0 = By + 32
	bhF = *(*int32)(unsafe.Add(a, uint32(b)+416))
	Bz = bhF
	goto tf
SR:
	m.StepsLeft = c - 1
	jg = Fn6497(m, By, d, ai6, bhx)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn6512(m, d, jg)
	a = m.M
	c = m.StepsLeft
	bhB = *(*int32)(unsafe.Add(a, uint32(jg)+16))
	bhC = *(*int32)(unsafe.Add(a, uint32(jg)+20))
	*(*int32)(unsafe.Add(a, uint32(bhB))) = bhC
	bhD = *(*int32)(unsafe.Add(a, uint32(jg)+4))
	bhE = *(*int32)(unsafe.Add(a, uint32(jg)+8))
	*(*int32)(unsafe.Add(a, uint32(bhD))) = bhE
	goto SS
tc:
	bhL = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bhM = m.G0
	BA = bhM - 32
	m.G0 = BA
	bhN = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bhO = *(*int32)(unsafe.Add(a, uint32(bhN)+656))
	if bhO != 0 {
		goto ST
	}
SU:
	m.G0 = BA + 32
	bhT = *(*int32)(unsafe.Add(a, uint32(b)+412))
	BB = bhT
	goto td
ST:
	m.StepsLeft = c - 1
	jh = Fn6497(m, BA, d, bhL, ai8)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn6512(m, d, jh)
	a = m.M
	c = m.StepsLeft
	bhP = *(*int32)(unsafe.Add(a, uint32(jh)+16))
	bhQ = *(*int32)(unsafe.Add(a, uint32(jh)+20))
	*(*int32)(unsafe.Add(a, uint32(bhP))) = bhQ
	bhR = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	bhS = *(*int32)(unsafe.Add(a, uint32(jh)+8))
	*(*int32)(unsafe.Add(a, uint32(bhR))) = bhS
	goto SU
ta:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = BD
	bh1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 428
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bh1
	bh2 = m.G0
	BE = bh2 - 32
	m.G0 = BE
	bh3 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bh4 = *(*int32)(unsafe.Add(a, uint32(bh3)+656))
	if bh4 != 0 {
		goto SV
	}
SW:
	m.G0 = BE + 32
	bh9 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	bia = *(*int32)(unsafe.Add(a, uint32(b)+428))
	bib = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(bia))) = bib
	ai9 = bh9
	goto tb
SV:
	m.StepsLeft = c - 1
	ji = Fn6497(m, BE, d, BC, bhW)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn6512(m, d, ji)
	a = m.M
	c = m.StepsLeft
	bh5 = *(*int32)(unsafe.Add(a, uint32(ji)+16))
	bh6 = *(*int32)(unsafe.Add(a, uint32(ji)+20))
	*(*int32)(unsafe.Add(a, uint32(bh5))) = bh6
	bh7 = *(*int32)(unsafe.Add(a, uint32(ji)+4))
	bh8 = *(*int32)(unsafe.Add(a, uint32(ji)+8))
	*(*int32)(unsafe.Add(a, uint32(bh7))) = bh8
	goto SW
s8:
	bio = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bip = int32(*(*uint8)(unsafe.Add(a, uint32(bio)+832)))
	if bip&1 != 0 {
		goto SX
	}
	ajg = nw
SY:
	*(*int32)(unsafe.Add(a, uint32(BF)+12)) = ajg
	goto s9
SX:
	*(*int32)(unsafe.Add(a, uint32(af)+36)) = BH
	*(*int32)(unsafe.Add(a, uint32(af)+44)) = nw
	biq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aje
	*(*int32)(unsafe.Add(a, uint32(af)+40)) = biq
	bir = m.G0
	BI = bir - 32
	m.G0 = BI
	bis = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bit = *(*int32)(unsafe.Add(a, uint32(bis)+656))
	if bit != 0 {
		goto SZ
	}
S0:
	m.G0 = BI + 32
	biy = *(*int32)(unsafe.Add(a, uint32(af)+44))
	biz = *(*int32)(unsafe.Add(a, uint32(af)+36))
	biA = *(*int32)(unsafe.Add(a, uint32(af)+40))
	*(*int32)(unsafe.Add(a, uint32(biz))) = biA
	ajg = biy
	goto SY
SZ:
	m.StepsLeft = c - 1
	jj = Fn6497(m, BI, d, BF, big)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn6512(m, d, jj)
	a = m.M
	c = m.StepsLeft
	biu = *(*int32)(unsafe.Add(a, uint32(jj)+16))
	biv = *(*int32)(unsafe.Add(a, uint32(jj)+20))
	*(*int32)(unsafe.Add(a, uint32(biu))) = biv
	biw = *(*int32)(unsafe.Add(a, uint32(jj)+4))
	bix = *(*int32)(unsafe.Add(a, uint32(jj)+8))
	*(*int32)(unsafe.Add(a, uint32(biw))) = bix
	goto S0
s3:
	BK = ajj
	goto s4
s5:
	ajk = BK
	goto s6
s7:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
sZ:
	BM = ajp
	goto s0
s1:
	ajq = BM
	goto s2
sY:
	bjj = *(*int32)(unsafe.Add(a, uint32(b)+408))
	ajz = 16
	ajA = bjj - ajz
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ajA
	BQ = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bvp = *(*int64)(unsafe.Add(a, uint32(ajA)))
	*(*int64)(unsafe.Add(a, uint32(BQ)+16)) = bvp
	bjk = *(*int32)(unsafe.Add(a, uint32(BQ)))
	*(*int32)(unsafe.Add(a, uint32(BQ))) = bjk | ajz
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	goto cb
hj:
	ajI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ajH
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ajD
	*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(ajF)
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = I2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ajI
	BU = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bjt = *(*int32)(unsafe.Add(a, uint32(jk)))
	bju = *(*int32)(unsafe.Add(a, uint32(bjt)))
	gT = *(*int32)(unsafe.Add(a, uint32(bju)+4))
	bjv = *(*int32)(unsafe.Add(a, uint32(gT)+792))
	*(*int32)(unsafe.Add(a, uint32(gT)+792)) = bjv + 1
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = gT
	bjw = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = BU
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bjw
	if BU != 0 {
		goto S1
	}
	ajJ = 0
S2:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ajJ
	bjy = *(*int32)(unsafe.Add(a, uint32(gT)+792))
	ajK = 1
	*(*int32)(unsafe.Add(a, uint32(gT)+792)) = bjy - ajK
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ajI
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = BS
	ajL = 16
	ajM = *(*int32)(unsafe.Add(a, uint32(jk+ajL)))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ajM
	bjz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ajN = b + 164
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ajN
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bjz
	bvs = *(*int64)(unsafe.Add(a, uint32(jk+24)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 152
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ap
	*(*uint32)(unsafe.Add(a, uint32(b)+160)) = uint32(bvs)
	bw = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ajN
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+112))
	bjA = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bjB = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bw + ajL
	bvt = *(*int64)(unsafe.Add(a, uint32(ajM+32)))
	*(*uint32)(unsafe.Add(a, uint32(b)+436)) = uint32(bvt)
	bjC = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = b + 428
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bjC
	gU = b + 520
	atT = 0
	*(*int64)(unsafe.Add(a, uint32(gU))) = atT
	*(*int64)(unsafe.Add(a, uint32(gU)+8)) = atT
	bjD = *(*int32)(unsafe.Add(a, uint32(bx)+24))
	*(*int32)(unsafe.Add(a, uint32(bx)+24)) = bjD + ajK
	BV = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if BV != 0 {
		goto S3
	}
S4:
	BW = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if BW != 0 {
		goto S5
	}
S6:
	bjG = *(*int32)(unsafe.Add(a, uint32(bx)+52))
	bjH = *(*int32)(unsafe.Add(a, uint32(bw)+88))
	bjI = *(*int32)(unsafe.Add(a, uint32(bjH)+296))
	bjJ = *(*int32)(unsafe.Add(a, uint32(bw)+112))
	bjK = *(*int32)(unsafe.Add(a, uint32(bjJ)+568))
	if bjI == bjK {
		goto S7
	}
	ajO = 50000
S8:
	if uint32(ajO) <= uint32(bjG) {
		goto S9
	}
	bjN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ajR = 16
	ajS = *(*int32)(unsafe.Add(a, uint32(bjN+ajR)))
	jl = int32(uint32(ajS) >> (uint(ajR) % 32))
	bjO = *(*int32)(unsafe.Add(a, uint32(b)+436))
	bjP = *(*int32)(unsafe.Add(a, uint32(bjO)+52))
	bjQ = *(*int32)(unsafe.Add(a, uint32(bjP)+8))
	bjR = *(*int32)(unsafe.Add(a, uint32(bjQ)+16))
	nx = (jl+bjR)<<3 + 112
	bjS = *(*int32)(unsafe.Add(a, uint32(bx)+32))
	if uint32(bjS) < uint32(nx) {
		goto Ta
	}
	ny = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if ny == 0 {
		goto hk
	}
	BY = *(*int32)(unsafe.Add(a, uint32(ny)+4))
	BZ = (0-BY)&7 + BY
	B0 = BZ + nx
	bjU = *(*int32)(unsafe.Add(a, uint32(ny)+8))
	if base.B2i32(uint32(bjU) < uint32(B0))|base.B2i32(uint32(B0) < uint32(BY)) != 0 {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(ny)+4)) = B0
	if BZ != 0 {
		dt = BZ
		goto hl
	}
hk:
	m.StepsLeft = c - 1
	bjV = Fn2611(m, bx, nx)
	a = m.M
	c = m.StepsLeft
	B1 = bjV
Tb:
	if B1 != 0 {
		dt = B1
		goto hl
	}
	m.StepsLeft = c - 1
	Fn6684(m, bw)
	a = m.M
	c = m.StepsLeft
Tc:
	bjW = *(*int32)(unsafe.Add(a, uint32(b)+428))
	bjX = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(bjW))) = bjX
	goto ey
eO:
	bjs = *(*int32)(unsafe.Add(a, uint32(BT+32)))
	ajH = bjs
	goto hj
sW:
	ajG = base.I32_wrap_i64(atS)
	if ajG != 0 {
		ajH = ajG
		goto hj
	}
	goto sX
S1:
	bjx = *(*int32)(unsafe.Add(a, uint32(BU)+4))
	ajJ = bjx
	goto S2
S3:
	*(*int32)(unsafe.Add(a, uint32(gU))) = BV
	bjE = *(*int32)(unsafe.Add(a, uint32(BV)+4))
	*(*int32)(unsafe.Add(a, uint32(gU)+4)) = bjE
	goto S4
S5:
	*(*int32)(unsafe.Add(a, uint32(gU)+8)) = BW
	bjF = *(*int32)(unsafe.Add(a, uint32(BW)+4))
	*(*int32)(unsafe.Add(a, uint32(gU)+12)) = bjF
	goto S6
hl:
	bjY = *(*int32)(unsafe.Add(a, uint32(bx)+52))
	*(*int32)(unsafe.Add(a, uint32(bx)+52)) = bjY + 1
	bvu = int64(*(*uint32)(unsafe.Add(a, uint32(b)+172)))
	*(*int64)(unsafe.Add(a, uint32(dt)+8)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(dt))) = bvu | -498216206336
	ajT = dt + 16
	ajU = jl + 4
	ajV = ajU & 7
	ajW = 0
	if 262144 <= uint32(ajS) {
		goto Td
	}
	ajZ = ajW
Te:
	B3 = dt + ajZ<<3 + 16
	aj0 = ajV
Tf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(B3))) = -523986010112
	aj1 = aj0 - 1
	if aj1 != 0 {
		B3 = B3 + 8
		aj0 = aj1
		goto Tf
	}
Tg:
	B4 = 3
	aW = ajT + jl<<(uint(B4)%32)
	bvv = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(aW)+80)) = bvv
	bvw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(aW)+88)) = bvw
	bjZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	nz = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = ajT
	*(*int32)(unsafe.Add(a, uint32(aW)+40)) = nz
	*(*int64)(unsafe.Add(a, uint32(aW)+32)) = 0
	bvx = *(*int64)(unsafe.Add(a, uint32(bjZ+24)))
	*(*int32)(unsafe.Add(a, uint32(aW)+68)) = BS
	*(*int32)(unsafe.Add(a, uint32(aW)+64)) = bjB
	*(*int32)(unsafe.Add(a, uint32(aW)+60)) = bjA
	*(*uint32)(unsafe.Add(a, uint32(aW)+44)) = uint32(bvx)
	aj2 = aW + 32
	bj0 = *(*int32)(unsafe.Add(a, uint32(nz)+12))
	bj1 = *(*int32)(unsafe.Add(a, uint32(bj0)))
	bj2 = *(*int32)(unsafe.Add(a, uint32(bj1)))
	bj3 = *(*int32)(unsafe.Add(a, uint32(bj2)+4))
	bj4 = *(*int32)(unsafe.Add(a, uint32(bj3)+832))
	if bj4&B4 != B4 {
		goto Th
	}
Ti:
	*(*int32)(unsafe.Add(a, uint32(aj2))) = 64
	aj3 = 68
Tj:
	bj6 = *(*int32)(unsafe.Add(a, uint32(nz)+52))
	bj7 = *(*int32)(unsafe.Add(a, uint32(bj6)+8))
	nA = *(*int32)(unsafe.Add(a, uint32(bj7)+12))
	if nA == 0 {
		goto hm
	}
	aj4 = nA & 7
	aj5 = 0
	if 8 <= uint32(nA) {
		goto Tk
	}
	aj7 = aj5
Tl:
	aj8 = 3
	B6 = dt + (aj7<<(uint(aj8)%32) + jl<<(uint(aj8)%32)) + 112
	aj9 = aj4
Tm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(B6))) = -523986010112
	aka = aj9 - 1
	if aka != 0 {
		B6 = B6 + 8
		aj9 = aka
		goto Tm
	}
hm:
	bj8 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(aW)+44)) = bj8
	*(*int32)(unsafe.Add(a, uint32(aW)+32)) = aj3
	bj9 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	bka = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(bj9))) = bka
	bkb = *(*int32)(unsafe.Add(a, uint32(aW)+40))
	B7 = *(*int32)(unsafe.Add(a, uint32(bkb)+52))
	if B7 != 0 {
		goto Tn
	}
	akb = 0
To:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = akb
	bkd = *(*int32)(unsafe.Add(a, uint32(B7)+8))
	bke = *(*int32)(unsafe.Add(a, uint32(bkd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = aj2
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aW + 96 + bke<<3
	m.StepsLeft = c - 1
	Fn6615(m, b+372, I2, e, ajF)
	a = m.M
	c = m.StepsLeft
	B8 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	nB = *(*int32)(unsafe.Add(a, uint32(B8)+8))
	bkf = *(*int32)(unsafe.Add(a, uint32(nB)+12))
	bkg = *(*int32)(unsafe.Add(a, uint32(bkf)))
	bkh = *(*int32)(unsafe.Add(a, uint32(bkg)))
	jm = *(*int32)(unsafe.Add(a, uint32(bkh)+4))
	bki = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if jm != bki {
		goto Tp
	}
Tq:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = nB
	bkl = int32(*(*uint8)(unsafe.Add(a, uint32(nB)+45)))
	if bkl&12 != 0 {
		goto Tr
	}
Ts:
	bkm = *(*int32)(unsafe.Add(a, uint32(d)+112))
	bkn = *(*int32)(unsafe.Add(a, uint32(bkm)+548))
	if bkn != 0 {
		goto Tt
	}
Tu:
	bkq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bkr = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(bkq))) = bkr
	bks = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bkt = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(bks))) = bkt
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	bku = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bkv = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(bku))) = bkv
	bkw = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bkx = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bky = int32(*(*uint8)(unsafe.Add(a, uint32(bkx))))
	aa = bkw | bky
	goto b
S7:
	ajO = 51000
	goto S8
S9:
	ajP = 0
	BX = *(*int32)(unsafe.Add(a, uint32(bw)+84))
	bjL = int32(*(*uint8)(unsafe.Add(a, uint32(BX)+1304)))
	bjM = 1
	*(*uint8)(unsafe.Add(a, uint32(BX)+1304)) = uint8(bjM)
	m.StepsLeft = c - 1
	Fn1069(m, bw, 135, ajP)
	a = m.M
	c = m.StepsLeft
	ajQ = *(*int32)(unsafe.Add(a, uint32(bw)+1100))
	if base.B2i32(ajQ < 2)|base.B2i32(ajQ == 3) == ajP {
		goto Tv
	}
Tw:
	*(*uint8)(unsafe.Add(a, uint32(BX)+1304)) = uint8(bjL)
	goto Tc
Tv:
	*(*int32)(unsafe.Add(a, uint32(bw)+1100)) = 4
	goto Tw
Ta:
	m.StepsLeft = c - 1
	bjT = Fn2612(m, bx, nx)
	a = m.M
	c = m.StepsLeft
	B1 = bjT
	goto Tb
Td:
	cu = dt
	ajX = ajW
Tx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dQ = -523986010112
	*(*int64)(unsafe.Add(a, uint32(cu+72))) = dQ
	ajY = cu - -64
	*(*int64)(unsafe.Add(a, uint32(ajY))) = dQ
	*(*int64)(unsafe.Add(a, uint32(cu+56))) = dQ
	*(*int64)(unsafe.Add(a, uint32(cu+48))) = dQ
	*(*int64)(unsafe.Add(a, uint32(cu+40))) = dQ
	*(*int64)(unsafe.Add(a, uint32(cu+32))) = dQ
	*(*int64)(unsafe.Add(a, uint32(cu+24))) = dQ
	*(*int64)(unsafe.Add(a, uint32(cu+16))) = dQ
	B2 = ajX + 8
	if ajU&131064 != B2 {
		cu = ajY
		ajX = B2
		goto Tx
	}
	if ajV == 0 {
		goto Tg
	}
	ajZ = B2
	goto Te
Th:
	bj5 = *(*int32)(unsafe.Add(a, uint32(nz)+44))
	if bj5&2048 == 0 {
		aj3 = 4
		goto Tj
	}
	goto Ti
Tk:
	bS = dt + jl<<3
	aj6 = aj5
Ty:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dR = -523986010112
	*(*int64)(unsafe.Add(a, uint32(bS+168))) = dR
	*(*int64)(unsafe.Add(a, uint32(bS+160))) = dR
	*(*int64)(unsafe.Add(a, uint32(bS+152))) = dR
	*(*int64)(unsafe.Add(a, uint32(bS+144))) = dR
	*(*int64)(unsafe.Add(a, uint32(bS+136))) = dR
	*(*int64)(unsafe.Add(a, uint32(bS+128))) = dR
	*(*int64)(unsafe.Add(a, uint32(bS+120))) = dR
	*(*int64)(unsafe.Add(a, uint32(bS+112))) = dR
	B5 = aj6 + 8
	if nA&-8 != B5 {
		bS = bS - -64
		aj6 = B5
		goto Ty
	}
	if aj4 == 0 {
		goto hm
	}
	aj7 = B5
	goto Tl
Tn:
	bkc = *(*int32)(unsafe.Add(a, uint32(B7)+8))
	akb = bkc + 33
	goto To
Tp:
	bkj = *(*int32)(unsafe.Add(a, uint32(jm)+792))
	*(*int32)(unsafe.Add(a, uint32(jm)+792)) = bkj + 1
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = jm
	bkk = *(*int32)(unsafe.Add(a, uint32(jm)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bkk
	goto Tq
Tr:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 255
	goto Ts
Tt:
	m.StepsLeft = c - 1
	bko = Fn6609(m, hz, d, nB)
	a = m.M
	c = m.StepsLeft
	if bko == 0 {
		goto ey
	}
	bkp = *(*int32)(unsafe.Add(a, uint32(B8)))
	*(*int32)(unsafe.Add(a, uint32(B8))) = bkp | 128
	goto Tu
sD:
	bkA = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bkB = int32(*(*uint8)(unsafe.Add(a, uint32(bkA)+832)))
	if bkB&4 == 0 {
		goto Tz
	}
TA:
	m.StepsLeft = c - 1
	bkD = Fn6885(m, nC, d)
	a = m.M
	c = m.StepsLeft
	if bkD == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	ake = *(*int32)(unsafe.Add(a, uint32(B9)+44))
	if ake&1024 == 0 {
		Cr = B9
		Cs = ake
		goto eN
	}
	gV = B9
	goto sE
Tz:
	bkC = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if bkC&1 == 0 {
		Cr = nC
		Cs = akd
		goto eN
	}
	goto TA
sF:
	aki = int32(1) << (uint(akh) % 32)
	goto sG
sH:
	bkG = *(*int32)(unsafe.Add(a, uint32(Cd)))
	if bkG == gV {
		jo = Cd
		goto a6
	}
	goto sI
sK:
	bkH = *(*int32)(unsafe.Add(a, uint32(Cg)))
	if bkH == gV {
		jo = Cg
		goto a6
	}
	goto sL
sM:
	bkI = *(*int32)(unsafe.Add(a, uint32(aku)+8))
	akv = bkI + 33
	goto sN
sO:
	Ck = Ci
	Cl = Cj
TB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Cm = int32(uint32(Cl) >> 1)
	akw = Ck + Cm<<4
	Cn = *(*int32)(unsafe.Add(a, uint32(akw)))
	bkJ = base.B2i32(uint32(Cn) < uint32(nD))
	if uint32(Cn) < uint32(nD) {
		goto TC
	}
	Co = Ck
TD:
	if uint32(Cn) < uint32(nD) {
		goto TE
	}
	Cp = Cm
TF:
	if Cp != 0 {
		Ck = Co
		Cl = Cp
		goto TB
	}
	nE = Co
	goto sP
TC:
	Co = akw + 16
	goto TD
TE:
	Cp = Cl + (Cm ^ -1)
	goto TF
sQ:
	Cq = 0
	goto sT
sR:
	akx = nE
	goto sS
sU:
	Ct = *(*int32)(unsafe.Add(a, uint32(b)+416))
	nF = Ct & -4
	switch Ct&3 - 1 {
	case 0:
		goto TG
	case 1:
		goto TH
	case 2:
		goto TI
	default:
	}
	bkR = int32(*(*uint8)(unsafe.Add(a, uint32(nF))))
	if bkR&64 != 0 {
		goto bS
	}
	nG = 1
dC:
	if nG == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	goto sV
hn:
	nG = akC
	goto dC
bS:
	m.StepsLeft = c - 1
	bkV = Fn2482(m, d, Ct)
	a = m.M
	c = m.StepsLeft
	akC = bkV
	goto hn
TH:
	akB = 1
	bkU = int32(*(*uint8)(unsafe.Add(a, uint32(nF)+1)))
	if bkU != akB {
		akC = akB
		goto hn
	}
	goto bS
TI:
	bkT = int32(*(*uint8)(unsafe.Add(a, uint32(nF)+24)))
	if bkT&2 != 0 {
		goto bS
	}
	nG = 1
	goto dC
TG:
	bkS = int32(*(*uint8)(unsafe.Add(a, uint32(nF)+32)))
	if bkS&64 != 0 {
		goto bS
	}
	nG = 1
	goto dC
bT:
	if jp == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	akR = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = akR + 8
	*(*int64)(unsafe.Add(a, uint32(akR))) = base.I64_extend_i32_u(jp) | -498216206336
	akS = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = akS + 2
	blh = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bli = int32(*(*uint8)(unsafe.Add(a, uint32(akS)+2)))
	aa = blh | bli
	goto b
M:
	akN = *(*int32)(unsafe.Add(a, uint32(d)+88))
	blb = *(*int32)(unsafe.Add(a, uint32(akN)+72))
	blc = *(*int32)(unsafe.Add(a, uint32(blb+56)))
	akO = *(*int32)(unsafe.Add(a, uint32(blc+du<<3)))
	if akO != 0 {
		goto TJ
	}
	akP = akN + 72
	m.StepsLeft = c - 1
	bld = Fn6632(m, d, akP, du, 1)
	a = m.M
	c = m.StepsLeft
	if bld == 0 {
		goto TK
	}
	ble = *(*int32)(unsafe.Add(a, uint32(akP)))
	blf = *(*int32)(unsafe.Add(a, uint32(ble+56)))
	blg = *(*int32)(unsafe.Add(a, uint32(blf+du<<3)))
	akQ = blg
TL:
	jp = akQ
	goto bT
sx:
	du = 43
	goto M
eM:
	akI = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bk5 = *(*int32)(unsafe.Add(a, uint32(akI)+72))
	akJ = *(*int32)(unsafe.Add(a, uint32(bk5+56)))
	akK = Cu << 3
	bk6 = *(*int32)(unsafe.Add(a, uint32(akJ+akK)))
	if bk6 != 0 {
		goto TM
	}
	akL = akI + 72
	m.StepsLeft = c - 1
	bk7 = Fn6632(m, d, akL, Cu, 1)
	a = m.M
	c = m.StepsLeft
	if bk7 == 0 {
		goto TN
	}
	bk8 = *(*int32)(unsafe.Add(a, uint32(akL)))
	bk9 = *(*int32)(unsafe.Add(a, uint32(bk8+56)))
	akM = bk9
TO:
	bla = *(*int32)(unsafe.Add(a, uint32(akM+akK)+4))
	jp = bla
	goto bT
sC:
	Cu = 82
	goto eM
sB:
	du = 46
	goto M
sA:
	du = 44
	goto M
sz:
	du = 11
	goto M
sy:
	du = 64
	goto M
TM:
	akM = akJ
	goto TO
TN:
	jp = 0
	goto bT
TJ:
	akQ = akO
	goto TL
TK:
	jp = 0
	goto bT
sl:
	Cw = akU
	goto sm
sn:
	akV = Cw
	goto so
eK:
	blH = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	blI = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(blH))) = blI
	Cy = 0
	goto sv
sp:
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = ak1
	goto ss
sq:
	ak2 = 7
	goto sr
st:
	atZ = -532575944704
	goto su
sw:
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = 0
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
sj:
	m.StepsLeft = c - 1
	Cz = Fn6416(m, d, -1, ak9, 25355324)
	a = m.M
	c = m.StepsLeft
	if Cz == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Cz
	m.StepsLeft = c - 1
	Fn11038(m, d, 83, b+96, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, Cz)
	a = m.M
	c = m.StepsLeft
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
TP:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	alb = int32(*(*uint8)(unsafe.Add(a, uint32(CA)+8)))
	if alb == 45 {
		goto TQ
	}
	jq = alb
TR:
	if base.B2i32(28 <= uint32(jq))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(jq)%32))&1 == 0) != 0 {
		goto TP
	}
	alc = 0
	blV = *(*int32)(unsafe.Add(a, uint32(d)+88))
	blW = *(*int32)(unsafe.Add(a, uint32(jq<<2)+uint32(_consts[18])))
	m.StepsLeft = c - 1
	ald = Fn5881(m, d, 25377512, blV, CB, blW, alc)
	a = m.M
	c = m.StepsLeft
	ale = d + 20
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = ale
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = ald
	alf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cv + 4
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = alf
	if ald != 0 {
		goto TS
	}
	alh = alc
	ali = alf
	alj = ale
TT:
	*(*int32)(unsafe.Add(a, uint32(alj))) = ali
	CC = alh
	goto sk
TQ:
	jq = 2
	goto TR
TS:
	blX = *(*int32)(unsafe.Add(a, uint32(CA)))
	alg = 0
	m.StepsLeft = c - 1
	blY = Fn1633(m, d, jq, base.B2i32(blX != alg), cv+12, alg)
	a = m.M
	c = m.StepsLeft
	blZ = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	bl0 = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	alh = blY
	ali = bl0
	alj = blZ
	goto TT
sa:
	bma = *(*int32)(unsafe.Add(a, uint32(nI)+4))
	bmb = *(*int32)(unsafe.Add(a, uint32(bma)+68))
	bmc = m.G1
	bmd = *(*int32)(unsafe.Add(a, uint32(bmc+172)))
	if bmb != bmd {
		goto am
	}
	goto sb
TU:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	goto si
ca:
	bmj = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+273)))
	if bmj != 1 {
		goto L
	}
	bmk = *(*int32)(unsafe.Add(a, uint32(nH&-1048576)))
	if bmk != 0 {
		goto L
	}
	if aln != 0 {
		goto TV
	}
TW:
	*(*int32)(unsafe.Add(a, uint32(aP)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(aP)+192)) = jr
	*(*int32)(unsafe.Add(a, uint32(aP)+188)) = nH
	bmm = *(*int32)(unsafe.Add(a, uint32(aP)+172))
	bmn = *(*int32)(unsafe.Add(a, uint32(aP)+184))
	if uint32(bmm) < uint32(bmn) {
		goto L
	}
	m.StepsLeft = c - 1
	Fn3388(m, aP, 21)
	a = m.M
	c = m.StepsLeft
	goto L
sc:
	alo = 5
	if uint32(alo) < uint32(gX) {
		goto ca
	}
	bmh = *(*int32)(unsafe.Add(a, uint32(aP)+196))
	CE = alo
	CF = bmh + gX
	goto sd
se:
	CG = jr
	goto sf
sg:
	alq = CF
	goto sh
TV:
	m.StepsLeft = c - 1
	bml = Fn1126(m, aP+160, aP+188)
	a = m.M
	c = m.StepsLeft
	if bml == 0 {
		goto TU
	}
	goto TW
r8:
	at3 = -532575944704
	goto r9
r6:
	alu = *(*int32)(unsafe.Add(a, uint32(CH)+44))
	bmz = *(*int32)(unsafe.Add(a, uint32(alu-16)))
	alv = int32(*(*uint16)(unsafe.Add(a, uint32(bmz+18))))
	alw = *(*int32)(unsafe.Add(a, uint32(CH)+4))
	if uint32(alw) < uint32(alv) {
		goto TX
	}
	alx = alw
TY:
	bvF = *(*int64)(unsafe.Add(a, uint32(alu+alx<<3)))
	at4 = bvF
	goto r7
TX:
	alx = alv
	goto TY
TZ:
	bmH = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ap
	bmI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = bmI
	bmJ = *(*int32)(unsafe.Add(a, uint32(bmH)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bmJ
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 520
	m.StepsLeft = c - 1
	alG = Fn1767(m, d, ab)
	a = m.M
	c = m.StepsLeft
	bmK = *(*int32)(unsafe.Add(a, uint32(b)+520))
	bmL = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(bmK))) = bmL
	if alG == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	alH = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = alH + 8
	*(*int64)(unsafe.Add(a, uint32(alH))) = base.I64_extend_i32_u(alG) | -498216206336
	alI = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = alI + 1
	bmM = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bmN = int32(*(*uint8)(unsafe.Add(a, uint32(alI)+1)))
	aa = bmM | bmN
	goto b
r0:
	CJ = alC
	goto r1
r2:
	alD = CJ
	goto r3
r4:
	nJ = alE
T0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bmG = int32(*(*uint8)(unsafe.Add(a, uint32(nJ)+4)))
	if bmG == 14 {
		goto TZ
	}
	alF = *(*int32)(unsafe.Add(a, uint32(nJ)+12))
	if alF != 0 {
		nJ = alF
		goto T0
	}
	goto r5
rZ:
	at5 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at5
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at5
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
rW:
	alP = CK
	alQ = nK & 65528
T1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dv = 16
	bmU = *(*int32)(unsafe.Add(a, uint32(alP+dv)))
	bmV = *(*int32)(unsafe.Add(a, uint32(bmU+dv)))
	bmW = *(*int32)(unsafe.Add(a, uint32(bmV+dv)))
	bmX = *(*int32)(unsafe.Add(a, uint32(bmW+dv)))
	bmY = *(*int32)(unsafe.Add(a, uint32(bmX+dv)))
	bmZ = *(*int32)(unsafe.Add(a, uint32(bmY+dv)))
	bm0 = *(*int32)(unsafe.Add(a, uint32(bmZ+dv)))
	CL = *(*int32)(unsafe.Add(a, uint32(bm0+dv)))
	alR = alQ - 8
	if alR != 0 {
		alP = CL
		alQ = alR
		goto T1
	}
	if alO == 0 {
		CM = CL
		goto eI
	}
	alS = CL
	goto rX
rU:
	at8 = -532575944704
	goto rV
rT:
	bna = m.G0
	eM = bna - 48
	m.G0 = eM
	m.StepsLeft = c - 1
	gY = Fn6416(m, d, 1, e, 25355324)
	a = m.M
	c = m.StepsLeft
	if gY == 0 {
		goto T2
	}
	m.StepsLeft = c - 1
	bnb = Fn1015(m, gY, 8529440)
	a = m.M
	c = m.StepsLeft
	if bnb != 0 {
		goto T3
	}
T4:
	*(*int32)(unsafe.Add(a, uint32(eM)+16)) = gY
	m.StepsLeft = c - 1
	Fn1071(m, d, 19, eM+16)
	a = m.M
	c = m.StepsLeft
T5:
	m.StepsLeft = c - 1
	Fn1062(m, gY)
	a = m.M
	c = m.StepsLeft
T2:
	m.G0 = eM + 48
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
T6:
	bvJ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	*(*int32)(unsafe.Add(a, uint32(eM)+32)) = gY
	if bvJ<<32 == -532575944704 {
		goto T7
	}
	al1 = 8529440
T8:
	*(*int32)(unsafe.Add(a, uint32(eM)+36)) = al1
	m.StepsLeft = c - 1
	Fn1071(m, d, 53, eM+32)
	a = m.M
	c = m.StepsLeft
	goto T5
T3:
	m.StepsLeft = c - 1
	bnc = Fn1015(m, gY, 8480040)
	a = m.M
	c = m.StepsLeft
	if bnc != 0 {
		goto T6
	}
	goto T4
T7:
	al1 = 8480040
	goto T8
T9:
	bnA = *(*int32)(unsafe.Add(a, uint32(b)+520))
	bnB = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(bnA))) = bnB
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
rO:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ag
	*(*uint32)(unsafe.Add(a, uint32(b)+528)) = uint32(dS)
	bnk = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = bnk
	al7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	bnl = *(*int32)(unsafe.Add(a, uint32(al7)+4))
	if bnl == 0 {
		goto Ua
	}
	bnt = int32(*(*uint8)(unsafe.Add(a, uint32(al7))))
	if bnt&8 != 0 {
		goto Ub
	}
	m.StepsLeft = c - 1
	bnv = Fn5362(m, d, ab, 0)
	a = m.M
	c = m.StepsLeft
	jv = bnv
dD:
	if jv == 0 {
		goto T9
	}
	*(*int64)(unsafe.Add(a, uint32(nL))) = base.I64_extend_i32_u(jv) | -493921239040
	bnw = *(*int32)(unsafe.Add(a, uint32(b)+520))
	bnx = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(bnw))) = bnx
	goto eH
rS:
	*(*int64)(unsafe.Add(a, uint32(nL))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(hi)) | -541165879296
	goto eH
rN:
	if base.I32_wrap_i64(dS) == 2147483647 {
		goto rP
	}
	FA = (dS + 1) & -536870912001
	goto eG
rQ:
	avp = base.F64_reinterpret_i64(dS)
	goto rR
Ua:
	jt = *(*int32)(unsafe.Add(a, uint32(d)+84))
	bnm = int32(*(*uint8)(unsafe.Add(a, uint32(jt)+1313)))
	if bnm != 0 {
		goto Uc
	}
	m.StepsLeft = c - 1
	bnr = Fn3396(m, d, 42)
	a = m.M
	c = m.StepsLeft
	dw = bnr
dE:
	if dw == 0 {
		goto Ud
	}
	*(*int64)(unsafe.Add(a, uint32(dw)+8)) = 0
	bns = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dw))), uint32(bns))
	*(*int64)(unsafe.Add(a, uint32(dw)+4)) = 4294967297
	jv = dw
	goto dD
Uc:
	CN = jt + 1424
	ju = *(*int32)(unsafe.Add(a, uint32(d)+80))
	bnn = *(*int32)(unsafe.Add(a, uint32(ju)+4))
	CO = *(*int32)(unsafe.Add(a, uint32(ju)))
	al8 = CO + 24
	if !(uint32(al8) <= uint32(bnn)) {
		m.StepsLeft = c - 1
		bnq = Fn3395(m, d, 1, 42, 16, CN)
		a = m.M
		c = m.StepsLeft
		dw = bnq
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = al8
	al9 = 1
	*(*int32)(unsafe.Add(a, uint32(CO))) = CN | al9
	bno = *(*int32)(unsafe.Add(a, uint32(jt)+1440))
	ama = bno + al9
	*(*int32)(unsafe.Add(a, uint32(jt)+1440)) = ama
	amb = CO + 8
	if ama != 200 {
		dw = amb
		goto dE
	}
	bnp = *(*int32)(unsafe.Add(a, uint32(ju)+156))
	*(*int32)(unsafe.Add(a, uint32(jt)+1432)) = bnp
	*(*int32)(unsafe.Add(a, uint32(ju)+156)) = CN
	dw = amb
	goto dE
Ud:
	jv = 0
	goto dD
Ub:
	m.StepsLeft = c - 1
	bnu = Fn5363(m, d, ab, 1)
	a = m.M
	c = m.StepsLeft
	jv = bnu
	goto dD
Ue:
	bnT = *(*int32)(unsafe.Add(a, uint32(b)+520))
	bnU = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(bnT))) = bnU
	B = d
	C = b
	D = e
	E = z
	F = f
	G = o
	H = g
	I = s
	J = t
	K = i
	L = k
	N = j
	O = l
	P = n
	Q = A
	R = h
	S = y
	T = p
	U = u
	V = v
	W = q
	X = r
	Y = w
	Z = x
	goto a
rI:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ag
	*(*uint32)(unsafe.Add(a, uint32(b)+528)) = uint32(dT)
	bnD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = bnD
	ame = *(*int32)(unsafe.Add(a, uint32(ab)))
	bnE = *(*int32)(unsafe.Add(a, uint32(ame)+4))
	if bnE == 0 {
		goto Uf
	}
	bnM = int32(*(*uint8)(unsafe.Add(a, uint32(ame))))
	if bnM&8 != 0 {
		goto Ug
	}
	m.StepsLeft = c - 1
	bnO = Fn5363(m, d, ab, 0)
	a = m.M
	c = m.StepsLeft
	jy = bnO
dF:
	if jy == 0 {
		goto Ue
	}
	*(*int64)(unsafe.Add(a, uint32(nM))) = base.I64_extend_i32_u(jy) | -493921239040
	bnP = *(*int32)(unsafe.Add(a, uint32(b)+520))
	bnQ = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(bnP))) = bnQ
	goto eF
rM:
	*(*int64)(unsafe.Add(a, uint32(nM))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(hj)) | -541165879296
	goto eF
rH:
	if base.I32_wrap_i64(dT) == -2147483648 {
		goto rJ
	}
	FC = (dT + 4294967295) & -536870912001
	goto eE
rK:
	avq = base.F64_reinterpret_i64(dT)
	goto rL
Uf:
	jw = *(*int32)(unsafe.Add(a, uint32(d)+84))
	bnF = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+1313)))
	if bnF != 0 {
		goto Uh
	}
	m.StepsLeft = c - 1
	bnK = Fn3396(m, d, 42)
	a = m.M
	c = m.StepsLeft
	dx = bnK
dG:
	if dx == 0 {
		goto Ui
	}
	*(*int64)(unsafe.Add(a, uint32(dx)+8)) = 0
	bnL = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dx))), uint32(bnL))
	*(*int64)(unsafe.Add(a, uint32(dx)+4)) = 4294967297
	jy = dx
	goto dF
Uh:
	CP = jw + 1424
	jx = *(*int32)(unsafe.Add(a, uint32(d)+80))
	bnG = *(*int32)(unsafe.Add(a, uint32(jx)+4))
	CQ = *(*int32)(unsafe.Add(a, uint32(jx)))
	amf = CQ + 24
	if !(uint32(amf) <= uint32(bnG)) {
		m.StepsLeft = c - 1
		bnJ = Fn3395(m, d, 1, 42, 16, CP)
		a = m.M
		c = m.StepsLeft
		dx = bnJ
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(jx))) = amf
	amg = 1
	*(*int32)(unsafe.Add(a, uint32(CQ))) = CP | amg
	bnH = *(*int32)(unsafe.Add(a, uint32(jw)+1440))
	amh = bnH + amg
	*(*int32)(unsafe.Add(a, uint32(jw)+1440)) = amh
	ami = CQ + 8
	if amh != 200 {
		dx = ami
		goto dG
	}
	bnI = *(*int32)(unsafe.Add(a, uint32(jx)+156))
	*(*int32)(unsafe.Add(a, uint32(jw)+1432)) = bnI
	*(*int32)(unsafe.Add(a, uint32(jx)+156)) = CP
	dx = ami
	goto dG
Ui:
	jy = 0
	goto dF
Ug:
	m.StepsLeft = c - 1
	bnN = Fn5362(m, d, ab, 1)
	a = m.M
	c = m.StepsLeft
	jy = bnN
	goto dF
rC:
	m.StepsLeft = c - 1
	bnW = Fn6869(m, d, 4, gZ)
	a = m.M
	c = m.StepsLeft
	if bnW == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	auc = *(*int64)(unsafe.Add(a, uint32(gZ)))
	if base.B2i32(uint64(auc) < 18446743536838639616)|base.B2i32(auc&-4294967296 == -493921239040) != 0 {
		goto a5
	}
	goto rD
rE:
	*(*int64)(unsafe.Add(a, uint32(gZ))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(c5)) | -541165879296
	goto a5
rF:
	avr = math.Float64frombits(uint64(0x7ff8000000000000))
	goto rG
ry:
	CT = amn
	goto rz
rA:
	amo = CT
	goto rB
rw:
	amt = amr
	goto rx
rb:
	amx = cx
	goto rc
rd:
	amy = cx
	goto re
rf:
	amz = cx
	goto rg
rh:
	amA = cx
	goto ri
rj:
	amB = cx
	goto rk
rl:
	amC = cx
	goto rm
rn:
	amD = cx
	goto ro
rp:
	amE = cx
	goto rq
rr:
	amF = cx
	goto rs
q0:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = amJ
	if CW != amK {
		*(*int32)(unsafe.Add(a, uint32(b)+412)) = jz + 6
		bos = *(*int32)(unsafe.Add(a, uint32(b)+424))
		bot = int32(*(*uint8)(unsafe.Add(a, uint32(jz)+6)))
		aa = bos | bot
		goto b
	}
	CX = jz + 1
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = CX
	amL = *(*int32)(unsafe.Add(a, uint32(jz)+2))
	if 0 < amL {
		CY = CX
		goto ho
	}
	bon = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+1260))))
	if bon == 0 {
		CY = CX
		goto ho
	}
	m.StepsLeft = c - 1
	boo = Fn5615(m, d)
	a = m.M
	c = m.StepsLeft
	if boo == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	bop = *(*int32)(unsafe.Add(a, uint32(b)+412))
	CY = bop
ho:
	amM = CY + amL
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = amM
	boq = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bor = int32(*(*uint8)(unsafe.Add(a, uint32(amM))))
	aa = boq | bor
	goto b
qY:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = amP
	if CZ != amQ {
		*(*int32)(unsafe.Add(a, uint32(b)+412)) = jA + 6
		boH = *(*int32)(unsafe.Add(a, uint32(b)+424))
		boI = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+6)))
		aa = boH | boI
		goto b
	}
	C0 = jA + 1
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = C0
	amR = *(*int32)(unsafe.Add(a, uint32(jA)+2))
	if 0 < amR {
		C1 = C0
		goto hp
	}
	boC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+1260))))
	if boC == 0 {
		C1 = C0
		goto hp
	}
	m.StepsLeft = c - 1
	boD = Fn5615(m, d)
	a = m.M
	c = m.StepsLeft
	if boD == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	boE = *(*int32)(unsafe.Add(a, uint32(b)+412))
	C1 = boE
hp:
	amS = C1 + amR
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = amS
	boF = *(*int32)(unsafe.Add(a, uint32(b)+424))
	boG = int32(*(*uint8)(unsafe.Add(a, uint32(amS))))
	aa = boF | boG
	goto b
qW:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = amV
	if C2 != amW {
		*(*int32)(unsafe.Add(a, uint32(b)+412)) = jB + 6
		boW = *(*int32)(unsafe.Add(a, uint32(b)+424))
		boX = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+6)))
		aa = boW | boX
		goto b
	}
	C3 = jB + 1
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = C3
	amX = *(*int32)(unsafe.Add(a, uint32(jB)+2))
	if 0 < amX {
		C4 = C3
		goto hq
	}
	boR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+1260))))
	if boR == 0 {
		C4 = C3
		goto hq
	}
	m.StepsLeft = c - 1
	boS = Fn5615(m, d)
	a = m.M
	c = m.StepsLeft
	if boS == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	boT = *(*int32)(unsafe.Add(a, uint32(b)+412))
	C4 = boT
hq:
	amY = C4 + amX
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = amY
	boU = *(*int32)(unsafe.Add(a, uint32(b)+424))
	boV = int32(*(*uint8)(unsafe.Add(a, uint32(amY))))
	aa = boU | boV
	goto b
qU:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = am1
	if C5 != am2 {
		*(*int32)(unsafe.Add(a, uint32(b)+412)) = jC + 6
		bpb = *(*int32)(unsafe.Add(a, uint32(b)+424))
		bpc = int32(*(*uint8)(unsafe.Add(a, uint32(jC)+6)))
		aa = bpb | bpc
		goto b
	}
	C6 = jC + 1
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = C6
	am3 = *(*int32)(unsafe.Add(a, uint32(jC)+2))
	if 0 < am3 {
		C7 = C6
		goto hr
	}
	bo6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+1260))))
	if bo6 == 0 {
		C7 = C6
		goto hr
	}
	m.StepsLeft = c - 1
	bo7 = Fn5615(m, d)
	a = m.M
	c = m.StepsLeft
	if bo7 == 0 {
		B = d
		C = b
		D = e
		E = z
		F = f
		G = o
		H = g
		I = s
		J = t
		K = i
		L = k
		N = j
		O = l
		P = n
		Q = A
		R = h
		S = y
		T = p
		U = u
		V = v
		W = q
		X = r
		Y = w
		Z = x
		goto a
	}
	bo8 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	C7 = bo8
hr:
	am4 = C7 + am3
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = am4
	bo9 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bpa = int32(*(*uint8)(unsafe.Add(a, uint32(am4))))
	aa = bo9 | bpa
	goto b
qQ:
	am7 = *(*int32)(unsafe.Add(a, uint32(nN+16)))
	bpn = *(*int32)(unsafe.Add(a, uint32(am7)))
	C8 = am7
	am8 = bpn
	goto qR
qS:
	ana = C8 + C9<<3 + 16
	goto qT
mb:
	*(*int64)(unsafe.Add(a, uint32(jD)+16)) = -523986010112
	goto mc
md:
	bpz = *(*int32)(unsafe.Add(a, uint32(o)+24))
	bvN = *(*int64)(unsafe.Add(a, uint32(jD)+16))
	*(*int64)(unsafe.Add(a, uint32(bpz))) = bvN
	goto en
me:
	bpx = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bpy = *(*int32)(unsafe.Add(a, uint32(bpx)))
	bvM = *(*int64)(unsafe.Add(a, uint32(jD)+16))
	*(*int64)(unsafe.Add(a, uint32(bpy-16))) = bvM
	goto en
hs:
	goto c
l3:
	be = and
Uj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bpF = *(*int32)(unsafe.Add(a, uint32(be)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = bpF
	anf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	Da = *(*int32)(unsafe.Add(a, uint32(anf)+48))
	if Da == 0 {
		goto hs
	}
	bpG = *(*int32)(unsafe.Add(a, uint32(anf)+52))
	bpH = *(*int32)(unsafe.Add(a, uint32(bpG)+8))
	ang = *(*int32)(unsafe.Add(a, uint32(bpH)+20))
	bpI = *(*int32)(unsafe.Add(a, uint32(Da)))
	if uint32(bpI) <= uint32(ang) {
		goto hs
	}
	anh = Da + 8
	if anh != 0 {
		goto Uk
	}
	Db = 4
Ul:
	if Db != 0 {
		goto Um
	}
	ani = 4
Un:
	bpJ = *(*int32)(unsafe.Add(a, uint32(ang<<2+ani)))
	bpK = int32(*(*uint8)(unsafe.Add(a, uint32(bpJ&-8)+4)))
	if bpK != 14 {
		goto Uo
	}
	anj = 0
Up:
	bpM = *(*int32)(unsafe.Add(a, uint32(b)+372))
	Dc = *(*int32)(unsafe.Add(a, uint32(bpM)+112))
	bpN = *(*int32)(unsafe.Add(a, uint32(be)+36))
	ank = 3
	bpO = *(*int32)(unsafe.Add(a, uint32(be)))
	anl = bpN - anj<<(uint(ank)%32) - bpO&1<<(uint(ank)%32) - 8
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = anl
	bpP = *(*int32)(unsafe.Add(a, uint32(be)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bpP
	bpQ = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if bpQ&16 != 0 {
		goto Uq
	}
	aug = -523986010112
	*(*int64)(unsafe.Add(a, uint32(be)+16)) = aug
	bpR = *(*int32)(unsafe.Add(a, uint32(b)+408))
	anm = bpR
	auh = aug
Ur:
	*(*int64)(unsafe.Add(a, uint32(anm-8))) = auh
	bpS = *(*int32)(unsafe.Add(a, uint32(Dc)+52))
	*(*int32)(unsafe.Add(a, uint32(Dc)+52)) = bpS - 1
	bvQ = *(*int64)(unsafe.Add(a, uint32(be)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bvQ
	bvR = *(*int64)(unsafe.Add(a, uint32(be)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bvR
	m.StepsLeft = c - 1
	Fn2614(m, Dc, b+16)
	a = m.M
	c = m.StepsLeft
	ann = *(*int32)(unsafe.Add(a, uint32(b)+416))
	ano = *(*int32)(unsafe.Add(a, uint32(b)+420))
	if ann != ano {
		be = ann
		goto Uj
	}
	nP = ano
	goto l4
Uk:
	Db = anh
	goto Ul
Um:
	ani = Db
	goto Un
Uo:
	bpL = *(*int32)(unsafe.Add(a, uint32(be)+4))
	anj = bpL
	goto Up
Uq:
	bvP = *(*int64)(unsafe.Add(a, uint32(be)+16))
	anm = anl
	auh = bvP
	goto Ur
l5:
	bpT = *(*int32)(unsafe.Add(a, uint32(b)+372))
	Dd = *(*int32)(unsafe.Add(a, uint32(bpT)+112))
	bpU = *(*int32)(unsafe.Add(a, uint32(Dd)+52))
	*(*int32)(unsafe.Add(a, uint32(Dd)+52)) = bpU - 1
	bvS = *(*int64)(unsafe.Add(a, uint32(nP)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bvS
	bvT = *(*int64)(unsafe.Add(a, uint32(nP)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = bvT
	m.StepsLeft = c - 1
	Fn2614(m, Dd, b)
	a = m.M
	c = m.StepsLeft
	goto l6
l7:
	*(*int32)(unsafe.Add(a, uint32(bT)+1224)) = 0
	Df = *(*int32)(unsafe.Add(a, uint32(bT)+112))
	*(*int32)(unsafe.Add(a, uint32(bT)+1212)) = Df + 3816
	anp = *(*int32)(unsafe.Add(a, uint32(Df)+3820))
	*(*int32)(unsafe.Add(a, uint32(bT)+1216)) = anp
	*(*int32)(unsafe.Add(a, uint32(anp))) = De
	*(*int32)(unsafe.Add(a, uint32(Df)+3820)) = De
	bpZ = *(*int32)(unsafe.Add(a, uint32(b)+372))
	anq = bpZ
	goto l8
l9:
	Dg = *(*int32)(unsafe.Add(a, uint32(jE)))
	anr = *(*int32)(unsafe.Add(a, uint32(jE)+4))
	if anr != 0 {
		goto Us
	}
	Dj = Dg
Ut:
	if Dj != 16 {
		goto Uu
	}
Uv:
	m.StepsLeft = c - 1
	Fn1062(m, jE)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	goto ma
Us:
	bp2 = m.G1
	dy = Dg + 12
Uw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if dz == 0 {
		goto ag
	}
	nR = dz & -1048576
	ans = *(*int32)(unsafe.Add(a, uint32(nR)))
	if ans == 0 {
		goto Ux
	}
	jF = ans
Uy:
	*(*int32)(unsafe.Add(a, uint32(nQ)+12)) = dy
	bqc = int32(*(*uint8)(unsafe.Add(a, uint32(jF)+273)))
	if bqc != 1 {
		goto ag
	}
	bqd = *(*int32)(unsafe.Add(a, uint32(jF)+156))
	if bqd == dy {
		goto Uz
	}
	m.StepsLeft = c - 1
	Fn1413(m, jF+128, nQ+12)
	a = m.M
	c = m.StepsLeft
ag:
	bqe = int32(*(*uint8)(unsafe.Add(a, uint32(dy-8))))
	if uint32(bqe) < 4 {
		goto UA
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
UB:
	bqf = *(*int32)(unsafe.Add(a, uint32(jE)))
	Dj = bqf
	goto Ut
Ux:
	Dh = *(*int32)(unsafe.Add(a, uint32(nR)+32))
	bp3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Dh)+8))))
	if bp3 == 0 {
		goto ag
	}
	bp4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nR+int32(uint32(dz)>>6)&16380-192)))))
	if int32(uint32(bp4)>>(uint(int32(uint32(dz)>>3))%32))&1 != 0 {
		Di = dz
		goto ht
	}
	bp5 = int32(*(*uint8)(unsafe.Add(a, uint32(Dh)+16)))
	if bp5 == 1 {
		goto UC
	}
UD:
	bp9 = *(*int32)(unsafe.Add(a, uint32(Dh)+4))
	bqa = int32(*(*uint8)(unsafe.Add(a, uint32(dz&-4096)+4)))
	bqb = *(*int32)(unsafe.Add(a, uint32(bqa<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, bp9, dz, bqb)
	a = m.M
	c = m.StepsLeft
	ant = *(*int32)(unsafe.Add(a, uint32(dy)))
	if ant == 0 {
		goto ag
	}
	Di = ant
ht:
	anu = *(*int32)(unsafe.Add(a, uint32(Di&-1048576)))
	if anu == 0 {
		goto ag
	}
	jF = anu
	goto Uy
UC:
	bp6 = *(*int32)(unsafe.Add(a, uint32(nR)+4))
	bp7 = *(*int32)(unsafe.Add(a, uint32(bp6)+68))
	bp8 = *(*int32)(unsafe.Add(a, uint32(bp2+172)))
	if bp7 != bp8 {
		Di = dz
		goto ht
	}
	goto UD
Uz:
	*(*int32)(unsafe.Add(a, uint32(jF)+156)) = 0
	goto ag
UA:
	if uint32(Dg+anr<<4) <= uint32(dy+4) {
		goto UB
	}
	dy = dy + 16
	goto Uw
Uu:
	m.StepsLeft = c - 1
	Fn1062(m, Dj)
	a = m.M
	c = m.StepsLeft
	goto Uv
lO:
	bqh = *(*int32)(unsafe.Add(a, 8))
	dA = bqh
	anA = 0
	goto lP
lQ:
	anF = anC - anE<<2
	goto lR
lS:
	anJ = anC - anI<<(uint(anH)%32)
	goto lT
lU:
	Dl = anK
	goto lV
lW:
	jG = Dl
	goto lX
lZ:
	bqm = *(*int32)(unsafe.Add(a, uint32(g0+4)))
	bqn = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	anN = 3
	if uint32(bqm) <= uint32((bqj-(anv - -64 + bqn<<(uint(anN)%32)))>>(uint(anN)%32)) {
		nS = g0
		goto em
	}
	goto l0
l1:
	g1 = nS
	nT = Dm
UE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bqo = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	if bqo != 2 {
		nW = g1
		eN = nT
		goto dH
	}
	anR = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bqp = *(*int32)(unsafe.Add(a, uint32(anR)+8))
	bqq = *(*int32)(unsafe.Add(a, uint32(bqp)+52))
	bqr = *(*int32)(unsafe.Add(a, uint32(bqq)+8))
	bqs = *(*int32)(unsafe.Add(a, uint32(bqr)+12))
	anS = 3
	bqt = *(*int32)(unsafe.Add(a, uint32(g1)+4))
	anT = *(*int32)(unsafe.Add(a, uint32(anR+bqs<<(uint(anS)%32)+bqt<<(uint(anS)%32))+56))
	bqu = *(*int32)(unsafe.Add(a, uint32(anT)))
	bqv = *(*int32)(unsafe.Add(a, uint32(bqu)))
	bqw = *(*int32)(unsafe.Add(a, uint32(bqv)))
	if bqw != 25515544 {
		nW = g1
		eN = nT
		goto dH
	}
	aui = *(*int64)(unsafe.Add(a, uint32(anT+16)))
	nU = base.I32_wrap_i64(aui)
	bqx = int32(*(*uint8)(unsafe.Add(a, uint32(nU)+38)))
	if bqx&8 != 0 {
		nW = g1
		eN = nT
		goto dH
	}
	if aui&-4294967296 != -523986010112 {
		goto UF
	}
	nV = 0
UG:
	bqy = *(*int32)(unsafe.Add(a, uint32(nV)+4))
	anU = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(bqy))) = anU
	bqz = *(*int32)(unsafe.Add(a, uint32(nV)+4))
	*(*int32)(unsafe.Add(a, uint32(anU)+4)) = bqz
	anV = 0
	*(*int32)(unsafe.Add(a, uint32(nV)+4)) = anV
	*(*int32)(unsafe.Add(a, uint32(nU))) = anV
	bqA = *(*int32)(unsafe.Add(a, uint32(b)+532))
	bqB = *(*int32)(unsafe.Add(a, uint32(b)+528))
	nW = bqB
	eN = bqA
dH:
	nX = nW + 16
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nX
	if nX == eN {
		nZ = nX
		goto hu
	}
	anW = *(*int32)(unsafe.Add(a, uint32(b)+524))
	bqC = *(*int32)(unsafe.Add(a, uint32(b)+520))
	g2 = nX
UH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bqD = *(*int32)(unsafe.Add(a, uint32(g2+12)))
	bqE = *(*int32)(unsafe.Add(a, uint32(g2+8)))
	if uint32(bqC-bqE) < uint32(bqD) {
		goto UI
	}
UJ:
	nY = g2 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nY
	if nY != eN {
		g2 = nY
		goto UH
	}
	nZ = nY
hu:
	if nZ != eN {
		g1 = nZ
		nT = eN
		goto UE
	}
	bqL = *(*int32)(unsafe.Add(a, uint32(b)+540))
	bqM = *(*int32)(unsafe.Add(a, uint32(b)+536))
	anZ = bqL
	an0 = bqM
	goto l2
UF:
	nV = nU
	goto UG
UI:
	bqF = *(*int32)(unsafe.Add(a, uint32(g2+4)))
	bqG = *(*int32)(unsafe.Add(a, uint32(anW)))
	anX = *(*int32)(unsafe.Add(a, uint32(anW)+8))
	bqH = *(*int32)(unsafe.Add(a, uint32(anX)+8))
	bqI = *(*int32)(unsafe.Add(a, uint32(bqH)+52))
	bqJ = *(*int32)(unsafe.Add(a, uint32(bqI)+8))
	bqK = *(*int32)(unsafe.Add(a, uint32(bqJ)+12))
	anY = 3
	if uint32(bqF) <= uint32((bqG-(anX+bqK<<(uint(anY)%32))+-64)>>(uint(anY)%32)) {
		nZ = g2
		goto hu
	}
	goto UJ
aU:
	m.StepsLeft = c - 1
	bq7 = Fn2489(m, d, eP, bqO, eO)
	a = m.M
	c = m.StepsLeft
	bq8 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	g3 = bq8
	jI = bq7
	goto aV
lM:
	bq6 = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+1)))
	if bq6 != 1 {
		g3 = eP
		jI = eO
		goto aV
	}
	goto aU
lN:
	bq5 = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+24)))
	if bq5&2 != 0 {
		goto aU
	}
	g3 = eP
	jI = eO
	goto aV
lL:
	n0 = *(*int32)(unsafe.Add(a, uint32(jH)+60))
	Do = n0 & 3
	if 2 <= uint32(Do) {
		goto UK
	}
	Dq = n0 & -4
	bqS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Dq)))))
	if bqS&1 != 0 {
		goto UL
	}
	n1 = Dq
UM:
	bqU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n1)))))
	if bqU&1 != 0 {
		goto UN
	}
	an1 = n1
UO:
	bqW = *(*int32)(unsafe.Add(a, uint32(an1+32)))
	Dr = bqW
hv:
	bqX = int32(*(*uint8)(unsafe.Add(a, uint32(Dr)+40)))
	if bqX&1 == 0 {
		goto dI
	}
	n2 = n0 & -4
	bqY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n2)))))
	an2 = bqY & 1
	if Do == 2 {
		goto UP
	}
	if an2 != 0 {
		goto UQ
	}
	Ds = n2
UR:
	bq0 = 0
	bq1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Ds)))))
	if bq1&1 == bq0 {
		goto dI
	}
	an3 = Ds
US:
	bq2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an3)))))
dI:
	bq3 = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+32)))
	if bq3&64 != 0 {
		goto aU
	}
	g3 = eP
	jI = eO
	goto aV
UK:
	if Do == 3 {
		goto b1
	}
	Dp = n0 & -4
	bqP = 0
	bqQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Dp)))))
	if bqQ&1 == bqP {
		Dr = Dp
		goto hv
	}
	bqR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Dp)))))
	Dr = bqR & -8
	goto hv
UL:
	bqT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Dq)))))
	n1 = bqT & -8
	goto UM
UN:
	bqV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n1)))))
	an1 = bqV & -8
	goto UO
UP:
	if an2 != 0 {
		an3 = n2
		goto US
	}
	goto dI
UQ:
	bqZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n2)))))
	Ds = bqZ & -8
	goto UR
lJ:
	brl = *(*int32)(unsafe.Add(a, uint32(an5)+8))
	an6 = brl + 33
	goto lK
lH:
	bru = *(*int32)(unsafe.Add(a, uint32(an8)+8))
	an9 = bru + 33
	goto lI
lG:
	brG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+1260))))
	if brG&32 == 0 {
		goto UT
	}
	brH = m.G0
	eQ = brH - 16
	m.G0 = eQ
	brI = 1260
	brJ = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(d)+1260)), base.Ui32(int32(-33))))
	brK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+1260))))
	if brK == 0 {
		goto UU
	}
UV:
	brL = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+1308)) = uint8(brL)
	Du = *(*int32)(unsafe.Add(a, uint32(d)+1304))
	if Du != 0 {
		goto UW
	}
UX:
	m.G0 = eQ + 16
	eR = d
	eS = b
	eT = e
	eU = 0
	eV = f
	eW = o
	eX = g
	eY = s
	eZ = t
	e0 = i
	e1 = k
	e2 = j
	e3 = l
	e4 = n
	e5 = cA
	e6 = h
	e7 = y
	e8 = p
	e9 = u
	fa = v
	fb = q
	fc = r
	fd = w
	fs = x
	goto r
UT:
	eR = d
	eS = b
	eT = e
	eU = 0
	eV = f
	eW = o
	eX = g
	eY = s
	eZ = t
	e0 = i
	e1 = k
	e2 = j
	e3 = l
	e4 = n
	e5 = cA
	e6 = h
	e7 = y
	e8 = p
	e9 = u
	fa = v
	fb = q
	fc = r
	fd = w
	fs = x
	goto r
UU:
	aoe = *(*int32)(unsafe.Add(a, uint32(d)+100))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+1276)), uint32(aoe))
	*(*int32)(unsafe.Add(a, uint32(d)+1280)) = aoe
	goto UV
UW:
	aof = 4096
	*(*int32)(unsafe.Add(a, uint32(eQ)+12)) = aof
	*(*int32)(unsafe.Add(a, uint32(eQ)+8)) = Du
	*(*int32)(unsafe.Add(a, uint32(eQ))) = 25456160
	aog = 0
	*(*uint8)(unsafe.Add(a, uint32(eQ)+4)) = uint8(aog)
	base.MemoryFill(m, Du, aog, aof)
	m.StepsLeft = c - 1
	Fn6876(m, d, eQ)
	a = m.M
	c = m.StepsLeft
	brM = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1308)) = uint8(brM)
	goto UX
ej:
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = -532575944704
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	auj = FD
	goto lA
lB:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	Dx = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1104)) = Dx + 3936
	aok = *(*int32)(unsafe.Add(a, uint32(Dx)+3940))
	*(*int32)(unsafe.Add(a, uint32(d)+1108)) = aok
	*(*int32)(unsafe.Add(a, uint32(aok))) = Dw
	*(*int32)(unsafe.Add(a, uint32(Dx)+3940)) = Dw
	goto lC
lD:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = 0
	Dz = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1128)) = Dz + 3816
	aol = *(*int32)(unsafe.Add(a, uint32(Dz)+3820))
	*(*int32)(unsafe.Add(a, uint32(d)+1132)) = aol
	*(*int32)(unsafe.Add(a, uint32(aol))) = Dy
	*(*int32)(unsafe.Add(a, uint32(Dz)+3820)) = Dy
	goto lE
ly:
	aop = 1
	aoq = Ef + aop
	*(*int32)(unsafe.Add(a, uint32(g4)+412)) = aoq
	n3 = DV
	n4 = g4
	n5 = DW
	n6 = DX
	n7 = DY
	n8 = DZ
	n9 = D0
	oa = aop
	ob = D1
	oc = D2
	od = D3
	oe = D4
	of = D5
	og = D6
	oh = D7
	oi = D8
	oj = aoq
	ok = D9
	ol = Ea
	om = Eb
	on = Ec
	oo = Ed
	op = Ee
	pi = FF
	goto aT
il:
	brZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(brZ+40))) = aoE
	goto im
in:
	aus = auq
	goto io
ip:
	aut = int64(-9223372036854775807 - 1)
	goto iq
ir:
	auu = aus
	goto is
}
