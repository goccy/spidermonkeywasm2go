//go:build !arm64 && !amd64

package p3

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p2"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn3488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var q uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var afI, bk7, aP, afJ, afK, bk8, afL, bk9, bla, blb, blc, bld, ble, blf, blg, blh int32
	var afM, bli, blj, afN, y, afO, blk, bll, blm, Ea, afP, bln, Eb, afQ, blo, blp int32
	var blq, blr, bls, Ec, blt, p6, blu, afR, blv, blw, afS, blx, afT, ae, afU, p7 int32
	var bu, bly, blz, blA, afV, blB, blC, afW, blD, blE, dm, f2, p8, afX, afY, blF int32
	var blG, blH, blI, blJ, afZ, af0, blK, blL, blM, blN, af1, blO, blP, Ed, af2, p9 int32
	var is, blQ, blR, blS, blT, af3, af4, Ee, blU, blV, Ef, af5, af6, af7, blW, c int32
	var aw, ak, af, aE, aF, aG, af8, blX, l, blY, af9, aga, agb, qa, blZ, cH int32
	var qb, agc, bl0, agd, age, qc, bl1, agf, agg, agh, agi, Eg, Eh, Ei, Ej, Ek int32
	var bl2, El, qd, bl3, Em, En, bl4, agj, Eo, bl5, bl6, bl7, bl8, agk, bl9, agl int32
	var Ep, bma, qe, bmb, agm, bmc, agn, bmd, bme, bmf, bmg, bmh, ago, Eq, bmi, agp int32
	var agq, agr, bmj, ags, agt, Er, bmk, qf, bml, agu, bmm, bmn, bmo, bmp, bmq, agv int32
	var bmr, agw, Es, qg, eW, bms, bmt, agx, bmu, agy, agz, Et, bmv, agA, bmw, agB int32
	var agC, f3, agD, agE, bmx, qh, agF, agG, bmy, bmz, Eu, bmA, qi, bmB, agH, bmC int32
	var bmD, bmE, bmF, bmG, bmH, it, qj, bmI, agI, bmJ, agJ, eX, bmK, iu, bmL, bmM int32
	var bmN, bmO, bmP, bmQ, agK, bmR, bmS, bmT, Ev, bmU, bmV, bmW, iv, bmX, bmY, bmZ int32
	var bm0, cI, bm1, bm2, bm3, bm4, bm5, bm6, bm7, bm8, agL, agM, agN, bm9, bna, bnb int32
	var agO, agP, agQ, agR, bnc, bnd, bne, bnf, agS, Ew, agT, agU, agV, Ex, Ey, agW int32
	var Ez, EA, qk, bng, bnh, agX, agY, EB, agZ, ag0, ag1, ag2, ag3, ag4, bni, bnj int32
	var ag5, ql, bnk, aj, G, qm, bnl, ag6, EC, bnm, qn, bnn, ag7, bno, ag8, ag9 int32
	var qo, aha, ED, bnp, ahb, ahc, ahd, qp, ahe, qq, bnq, ahf, bnr, bns, ahg, bnt int32
	var bnu, bnv, bnw, bv, bnx, bny, ahh, bnz, ahi, iw, ix, ahj, EE, ahk, ahl, bw int32
	var cJ, bnA, ahm, ahn, EF, EG, bnB, bnC, EH, bnD, bnE, bnF, aho, ahp, EI, bnG int32
	var ahq, ahr, ahs, EJ, aht, ahu, ahv, EK, ahw, qr, ahx, cK, cL, bnH, ahy, ahz int32
	var ahA, EL, EM, ahB, bnI, ahC, bnJ, ahD, EN, bnK, ahE, bnL, bnM, bnN, bnO, iy int32
	var qs, ahF, ahG, ahH, ahI, EO, bnP, ahJ, ahK, ahL, ahM, ahN, iz, bnQ, ahO, EP int32
	var bnR, ahP, cf, ahQ, bnS, ahR, EQ, ER, bnT, bnU, ahS, bnV, ahT, ahU, bnW, ahV int32
	var ahW, bnX, ahX, ahY, bnY, ES, ahZ, bnZ, ah0, bn0, bn1, ah1, bn2, bn3, ah2, bn4 int32
	var bn5, bn6, ah3, bn7, bn8, bn9, ah4, ah5, boa, dn, ah6, bob, boc, bod, ah7, boe int32
	var bof, ah8, bog, cg, boh, ah9, boi, boj, bok, aia, bol, bom, bon, boo, aib, bop int32
	var aic, aid, iA, do, ET, boq, bor, bos, bot, aie, bou, bov, bow, aif, box, boy int32
	var EU, aig, aih, iB, iC, boz, boA, boB, boC, aii, boD, boE, boF, aij, boG, boH int32
	var EV, aik, ail, iD, iE, boI, boJ, boK, boL, aim, boM, boN, boO, ain, boP, boQ int32
	var EW, aio, aip, iF, qt, boR, boS, boT, aiq, boU, boV, boW, air, ais, boX, aQ int32
	var ait, boY, w, aiu, boZ, bo0, bo1, bo2, dp, bo3, bo4, bo5, aiv, bo6, bo7, bo8 int32
	var iG, bo9, bpa, bpb, bpc, bpd, bpe, aiw, bpf, bpg, aix, aiy, aiz, bph, cM, EX int32
	var qu, aiA, bpi, aiB, aiC, qv, bpj, aiD, aiE, aiF, aiG, EY, EZ, E0, E1, E2 int32
	var bpk, E3, qw, bpl, E4, E5, bpm, aiH, E6, bpn, bpo, bpp, bpq, aiI, bpr, aiJ int32
	var bps, bpt, bpu, aiK, aiL, iH, bpv, bpw, aiM, E7, aiN, E8, bpx, bpy, iI, aiO int32
	var bpz, iJ, E9, Fa, Fb, Fc, K, L, bpA, Fd, aiP, Fe, Ff, aiQ, Fg, bpB int32
	var bpC, bpD, aiR, qx, aiS, aiT, bpE, aiU, aiV, aiW, aiX, bpF, bpG, bpH, bpI, aiY int32
	var bpJ, cN, Fh, qy, aiZ, bpK, ai0, ai1, qz, bpL, ai2, ai3, ai4, ai5, Fi, Fj int32
	var Fk, Fl, Fm, bpM, Fn, qA, bpN, Fo, Fp, bpO, ai6, Fq, bpP, bpQ, bpR, bpS int32
	var ai7, bpT, ai8, ai9, bpU, aja, Fr, am, ajb, ajc, ajd, bpV, Fs, bpW, bpX, Ft int32
	var aje, ajf, Fu, Fv, ajg, ajh, bpY, bpZ, aji, ajj, ajk, ajl, ajm, bp0, ajn, ajo int32
	var ajp, Fw, ajq, ajr, ajs, a5, ajt, aju, Fx, ajv, Fy, ajw, ajx, ajy, ajz, bp1 int32
	var ajA, Fz, FA, ajB, ajC, a6, ajD, ajE, FB, ajF, FC, ajG, ajH, ajI, bp2, ajJ int32
	var FD, FE, ajK, ajL, eY, bp3, ajM, ajN, iK, bp4, bp5, ajO, FF, ajP, FG, bp6 int32
	var bp7, f4, qB, ajQ, bp8, FH, iL, FI, bp9, bqa, ajR, FJ, bqb, bqc, qC, FK int32
	var FL, ajS, ajT, ajU, eZ, bqd, f5, iM, qD, bqe, FM, bqf, bqg, bqh, bqi, bqj int32
	var bqk, bql, bqm, bqn, bqo, FN, bqp, iN, bqq, bqr, ajV, FO, ajW, bqs, FP, qE int32
	var ajX, FQ, ajY, bqt, bqu, iO, FR, bqv, bqw, ajZ, FS, bqx, aj0, bqy, bqz, aj1 int32
	var FT, aj2, aj3, bqA, e0, bqB, aj4, aj5, FU, qF, aj6, bqC, bqD, aj7, aj8, iP int32
	var f6, aj9, bqE, aka, qG, akb, bqF, akc, bqG, akd, FV, bqH, bqI, FW, FX, qH int32
	var bqJ, bqK, FY, ake, bqL, FZ, akf, bqM, akg, qI, akh, bqN, aki, F0, akj, bqO int32
	var F1, bqP, bqQ, bqR, bqS, bqT, akk, bqU, bqV, bqW, bqX, bqY, akl, bqZ, akm, akn int32
	var iQ, bq0, bq1, ako, F2, akp, F3, bq2, bq3, iR, akq, bq4, e1, F4, F5, F6 int32
	var F7, bq5, F8, qJ, bq6, F9, bq7, bq8, Ga, Gb, akr, qK, aks, akt, aku, bq9 int32
	var bra, akv, akw, akx, brb, aky, akz, brc, brd, akA, akB, Gc, akC, bre, Gd, akD int32
	var Ge, Gf, akE, Gg, brf, brg, brh, akF, f7, akG, bri, akH, brj, akI, brk, a3 int32
	var Gh, brl, akJ, qL, qM, akK, brm, akL, akM, brn, akN, Gi, akO, Gj, bro, akP int32
	var akQ, akR, Gk, brp, akS, akT, akU, Gl, brq, akV, akW, iS, akX, brr, Gm, Gn int32
	var Go, brs, akY, qN, akZ, ak0, brt, bru, Gp, qO, ak1, brv, ak2, ak3, qP, brw int32
	var ak4, ak5, ak6, ak7, Gq, Gr, Gs, ak8, Gt, brx, Gu, qQ, bry, Gv, Gw, Gx int32
	var ak9, ala, alb, alc, at, brz, iT, brA, iU, ald, ale, alf, brB, alg, brC, brD int32
	var brE, brF, iV, iW, alh, ali, alj, brG, alk, brH, brI, brJ, brK, iX, iY, all int32
	var alm, aln, brL, alo, brM, brN, brO, cO, Gy, qR, alp, brP, alq, alr, qS, brQ int32
	var als, alt, alu, alv, Gz, GA, GB, GC, GD, brR, GE, qT, brS, GF, GG, brT int32
	var alw, alx, GH, brU, brV, brW, brX, aly, brY, alz, brZ, br0, br1, alA, br2, br3 int32
	var br4, br5, GI, br6, br7, br8, iZ, alB, br9, alC, bsa, alD, bsb, alE, bsc, bsd int32
	var alF, a7, aK, bse, h, aL, a4, bsf, bsg, bsh, bsi, dq, bsj, bsk, bsl, alG int32
	var bsm, bsn, bso, i0, bsp, bsq, bsr, bss, bst, alH, be, alI, alJ, alK, bsu, bsv int32
	var bsw, bsx, bM, bsy, bsz, GJ, bsA, bsB, bsC, bsD, bsE, alL, alM, GK, bsF, qU int32
	var bsG, alN, bsH, bsI, bsJ, GL, bsK, f8, bsL, bsM, GM, alO, bsN, bsO, GN, GO int32
	var bsP, bsQ, alP, bsR, alQ, bsS, dr, bsT, bsU, bsV, bsW, bsX, bsY, f9, GP, B int32
	var GQ, bsZ, bs0, alR, bs1, bs2, bs3, alS, e2, bs4, bs5, i1, bs6, alT, bs7, alU int32
	var alV, alW, bs8, alX, alY, alZ, al0, al1, bs9, bta, btb, btc, btd, i2, al2, bte int32
	var btf, al3, btg, i3, al4, bth, al5, bti, al6, al7, btj, i4, btk, GR, btl, btm int32
	var ga, btn, ds, al8, bto, btp, btq, btr, bts, al9, i5, btt, GS, btu, qV, btv int32
	var btw, ama, amb, btx, amc, amd, ame, amf, dt, gb, bty, GT, btz, qW, btA, btB int32
	var amg, btC, amh, ami, amj, N, O, btD, GU, qX, amk, btE, aml, btF, amm, amn int32
	var amo, amp, btG, btH, btI, amq, amr, btJ, ams, btK, btL, amt, amu, amv, btM, i6 int32
	var btN, btO, btP, btQ, GV, btR, du, GW, amw, btS, btT, bf, btU, amx, btV, qY int32
	var amy, btW, amz, btX, cP, GX, qZ, amA, btY, amB, amC, q0, btZ, amD, amE, amF int32
	var amG, GY, GZ, G2, G3, G4, bt0, G5, q1, bt1, G6, G7, bt2, amH, G8, amI int32
	var bt3, bt4, bt5, bt6, amJ, bt7, amK, bt8, G9, amL, bt9, dv, e3, bua, S, amM int32
	var Ha, Hb, amN, amO, q2, q3, amP, bub, amQ, amR, gc, amS, gd, i7, buc, amT int32
	var bud, amU, bg, amV, bue, buf, bug, buh, bui, amW, buj, amX, amY, buk, bul, Hc int32
	var amZ, q4, bum, am0, am1, Hd, am2, am3, am4, He, bh, am5, bun, buo, bup, buq int32
	var bur, am6, bus, am7, am8, but, buu, am9, buv, ana, i8, buw, anb, anc, bux, and int32
	var ane, anf, ang, anh, bx, q5, e4, ani, buy, q6, i9, Hf, anj, ank, Hg, Hh int32
	var Hi, Hj, q7, buz, anl, anm, ann, buA, ano, anp, anq, buB, Hk, anr, ans, Hl int32
	var q8, buC, ant, anu, buD, buE, Hm, anv, q9, buF, anw, buG, buH, Hn, anx, ra int32
	var buI, bi, anz, buJ, buK, buL, buM, buN, anA, buO, anB, anC, buP, buQ, anD, buR int32
	var Ho, anE, cQ, Hp, rb, anF, buS, anG, anH, rc, buT, anI, anJ, anK, anL, Hq int32
	var Hr, Hs, Ht, Hu, buU, Hv, rd, buV, Hw, Hx, buW, anM, anN, Hy, buX, buY int32
	var buZ, bu0, anO, bu1, anP, bu2, anQ, Hz, anR, re, ge, HA, anS, rf, bu3, bj int32
	var anT, bu4, bu5, bu6, bu7, bu8, anU, bu9, anV, anW, bva, anX, bvb, HB, anY, bvc int32
	var anZ, bvd, ja, an0, bve, bvf, an1, gf, bvg, jb, bvh, an2, bvi, an3, an4, an5 int32
	var bvj, an6, an7, an8, an9, bvk, aoa, bvl, bvm, bvn, bN, aob, HC, HD, bvo, HE int32
	var bvp, aoc, bvq, bvr, bvs, bvt, bvu, jc, bvv, HF, bvw, rg, bvx, bvy, bvz, aod int32
	var aoe, aof, bvA, bvB, bvC, bvD, gg, rh, aog, e5, bvE, aoh, aoi, HG, aoj, ri int32
	var bvF, bvG, aok, aol, jd, gh, aom, bvH, aon, rj, aoo, bvI, aop, bvJ, HH, aoq int32
	var bvK, bvL, HI, ch, HJ, bvM, HK, bvN, bvO, HL, bvP, bvQ, bvR, rk, aor, je int32
	var aos, bvS, aot, bvT, bvU, bvV, bvW, bvX, bvY, bvZ, bv0, bv1, aou, aov, HM, aow int32
	var bv2, HN, aox, bv3, aoy, rl, aoz, bv4, aoA, aoB, HO, bv5, aoC, bv6, bv7, bv8 int32
	var e, HP, bv9, bwa, aoD, bwb, bwc, bwd, aoE, e6, bwe, bwf, jf, bwg, aoF, bwh int32
	var aoG, aoH, aoI, bwi, aoJ, aoK, aoL, aoM, aoN, bwj, bwk, bwl, bwm, bwn, jg, aoO int32
	var bwo, bwp, aoP, bwq, jh, aoQ, bwr, aoR, bws, aoS, aoT, bwt, ji, bwu, HQ, bwv int32
	var bww, gi, bwx, dw, aoU, bwy, bwz, bwA, bwB, bwC, aoV, jj, bwD, HR, bwE, rm int32
	var bwF, bwG, aoW, bwH, rn, bwI, ro, bwJ, aoX, bwK, HS, bwL, bwM, bwN, bwO, aoY int32
	var aoZ, bwP, ao0, ao1, jk, bwQ, bwR, HT, ao2, ao3, HU, bwS, bwT, rp, ao4, ao5 int32
	var ao6, dx, ao7, HV, bwU, bwV, ao8, bwW, bwX, bwY, ao9, e7, bwZ, bw0, jl, bw1 int32
	var apa, bw2, apb, apc, apd, bw3, ape, apf, apg, aph, api, bw4, bw5, bw6, bw7, bw8 int32
	var jm, apj, bw9, bxa, apk, bxb, jn, apl, bxc, apm, bxd, apn, apo, bxe, jo, bxf int32
	var HW, bxg, bxh, gj, bxi, dy, app, bxj, bxk, bxl, bxm, bxn, apq, jp, bxo, HX int32
	var bxp, rq, bxq, bxr, apr, bxs, bxt, ci, gk, aps, rr, apt, bxu, HY, apu, rs int32
	var bxv, HZ, rt, bxw, bxx, bxy, bxz, bxA, H0, bxB, gl, bxC, bxD, H1, apv, bxE int32
	var bxF, H2, H3, bxG, bxH, apw, bxI, apx, bxJ, dz, bxK, bxL, bxM, bxN, bxO, bxP int32
	var bxQ, bxR, H4, bxS, gm, bxT, bxU, H5, apy, bxV, bxW, H6, H7, bxX, bxY, apz int32
	var bxZ, apA, bx0, dA, bx1, bx2, bx3, bx4, bx5, bx6, bx7, bx8, H8, apB, bx9, H9 int32
	var e8, bya, apC, ru, apD, byb, Ia, dB, byc, byd, apE, jq, bye, byf, byg, apF int32
	var Ib, jr, byh, byi, byj, byk, js, apG, rv, apH, byl, Ic, apI, rw, bym, Id int32
	var apJ, byn, byo, Ie, apK, byp, If, Ig, byq, apL, rx, apM, byr, Ih, ry, apN int32
	var Ii, apO, apP, apQ, bys, byt, rz, apR, Ij, rA, apS, byu, Ik, apT, rB, byv int32
	var Il, byw, apU, gn, byx, apV, Im, In, rC, byy, gp, Io, byz, rD, jt, apW int32
	var Ip, Iq, byA, byB, byC, apX, Ir, apY, byD, Is, apZ, ap0, It, ap1, ap2, ju int32
	var rE, ap3, byE, Iu, ap4, byF, Iv, Iw, byG, ap5, rF, ap6, byH, Ix, byI, byJ int32
	var byK, byL, rG, ap7, Iy, rH, ap8, byM, Iz, ap9, rI, byN, IA, byO, byP, IB int32
	var aqa, byQ, IC, ID, byR, aqb, rJ, aqc, byS, IE, aqd, byT, byU, aqe, gq, byV int32
	var jv, byW, aqf, byX, aqg, aqh, aqi, byY, aqj, aqk, aql, aqm, byZ, aqn, by0, by1 int32
	var by2, bO, aqo, IF, IG, by3, IH, by4, aqp, by5, by6, by7, by8, by9, jw, bza int32
	var II, bzb, rK, bzc, bzd, bze, aqq, aqr, aqs, aqt, aqu, rL, bzf, aqv, bzg, aqw int32
	var IJ, IK, bzh, bzi, bzj, aqx, bzk, aqy, IL, bzl, bzm, aqz, bzn, aqA, IM, bzo int32
	var IN, bzp, bzq, aqB, bzr, bzs, bzt, aqC, e9, bzu, bzv, jx, bzw, aqD, bzx, aqE int32
	var aqF, aqG, bzy, aqH, aqI, aqJ, aqK, aqL, bzz, bzA, bzB, bzC, bzD, jy, aqM, bzE int32
	var bzF, aqN, bzG, jz, aqO, bzH, aqP, bzI, aqQ, aqR, bzJ, jA, bzK, IO, bzL, bzM int32
	var gr, bzN, dC, aqS, bzO, bzP, bzQ, bzR, bzS, aqT, jB, bzT, IP, bzU, rM, bzV int32
	var bzW, aqU, fa, bzX, aqV, aqW, jC, bzY, bzZ, IQ, aqX, aqY, IR, bz0, bz1, jD int32
	var rN, bz2, rO, IS, aqZ, IT, rP, IU, bz3, IV, rQ, aq0, aq1, bz4, bz5, bz6 int32
	var rR, IW, aq2, IX, rS, by, aq3, aq4, aq5, bz7, aq6, bP, aq7, aq8, bz8, bz9 int32
	var bAa, aq9, ara, arb, bAb, IY, bAc, bAd, bAe, IZ, arc, bAf, I0, I1, bAg, ard int32
	var rT, are, bAh, I2, rU, arf, arg, bAi, rV, I3, arh, I4, rW, ari, bAj, I5 int32
	var rX, arj, ark, bAk, arl, arm, arn, I6, bAl, bAm, I7, bAn, bAo, bAp, bAq, aro int32
	var arp, jE, bAr, bAs, I8, arq, arr, I9, bAt, bAu, jF, ars, bAv, fb, gs, art int32
	var aru, Ja, rY, arv, bAw, Jb, arw, rZ, bAx, Jc, bAy, Jd, arx, bAz, Je, Jf int32
	var bAA, ary, r0, arz, bAB, Jg, r1, arA, dD, arB, bAC, arC, bAD, arD, arE, bAE int32
	var gt, bAF, arF, arG, Jh, arH, Ji, bAG, bAH, r2, arI, Jj, arJ, arK, bAI, arL int32
	var bAJ, bAK, bAL, arM, arN, bAM, Jk, r3, arO, arP, bAN, bAO, bAP, fc, arQ, arR int32
	var arS, gu, fd, arT, r4, r5, arU, bAQ, arV, arW, Jl, bAR, Jm, arX, arY, arZ int32
	var bAS, bAT, Jn, bAU, bAV, cR, Jo, r6, ar0, bAW, ar1, ar2, r7, bAX, ar3, ar4 int32
	var ar5, ar6, Jp, Jq, Jr, Js, Jt, bAY, Ju, r8, bAZ, Jv, Jw, bA0, ar7, Jx int32
	var ar8, bA1, bA2, bA3, bA4, ar9, bA5, asa, dE, fe, asb, asc, asd, ase, r9, sa int32
	var asf, bA6, asg, ash, Jy, bA7, Jz, asi, asj, bA8, bA9, JA, bBa, bBb, cS, JB int32
	var sb, ask, bBc, asl, asm, sc, bBd, asn, aso, asp, asq, JC, JD, JE, JF, JG int32
	var bBe, JH, sd, bBf, JI, JJ, bBg, asr, JK, ass, bBh, bBi, bBj, bBk, ast, bBl int32
	var asu, ap, bBm, asv, asw, JL, asx, se, asy, asz, asA, bBn, JM, asB, asC, asD int32
	var asE, asF, JN, asG, sf, asH, asI, asJ, bBo, JO, asK, asL, asM, gv, jG, ff int32
	var bBp, sg, JP, sh, bBq, jH, jI, bBr, jJ, si, asN, gw, cj, asO, asP, bBs int32
	var bBt, bBu, bBv, bBw, asQ, asR, asS, sj, jK, sk, bBx, bBy, gx, asT, sl, bBz int32
	var asU, JQ, asV, sm, bBA, asW, asX, asY, bBB, bBC, sn, asZ, as0, bBD, bBE, as1 int32
	var gy, bBF, jL, bBG, as2, bBH, as3, as4, as5, bBI, as6, as7, as8, as9, ata, JR int32
	var atb, bBJ, bBK, bBL, bQ, atc, JS, JT, bBM, JU, bBN, atd, bBO, bBP, bBQ, bBR int32
	var bBS, jM, bBT, JV, bBU, so, bBV, bBW, bBX, ate, atf, atg, ath, ati, bBY, bBZ int32
	var sp, gz, bB0, jN, bB1, atj, bB2, atk, atl, atm, bB3, atn, ato, atp, atq, bB4 int32
	var atr, bB5, bB6, bB7, bR, ats, JW, JX, bB8, JY, bB9, att, bCa, bCb, bCc, bCd int32
	var bCe, jO, bCf, JZ, bCg, sq, bCh, bCi, bCj, atu, atv, atw, bCk, bCl, J0, bCm int32
	var bCn, atx, bCo, bCp, bCq, aty, fg, bCr, bCs, jP, bCt, atz, bCu, atA, atB, atC int32
	var bCv, atD, atE, atF, atG, atH, bCw, bCx, bCy, bCz, bCA, jQ, atI, bCB, bCC, atJ int32
	var bCD, jR, atK, bCE, atL, bCF, atM, atN, bCG, jS, bCH, J1, bCI, bCJ, gA, bCK int32
	var dF, atO, bCL, bCM, bCN, bCO, bCP, atP, jT, bCQ, J2, bCR, sr, bCS, bCT, atQ int32
	var bCU, atR, J3, bCV, bCW, atS, bCX, bCY, bCZ, atT, fh, bC0, bC1, jU, bC2, atU int32
	var bC3, atV, atW, atX, bC4, atY, atZ, at0, at1, at2, bC5, bC6, bC7, bC8, bC9, jV int32
	var at3, bDa, bDb, at4, bDc, jW, at5, bDd, at6, bDe, at7, at8, bDf, jX, bDg, J4 int32
	var bDh, bDi, gB, bDj, dG, at9, bDk, bDl, bDm, bDn, bDo, aua, jY, bDp, J5, bDq int32
	var ss, bDr, bDs, aub, bDt, auc, aud, jZ, bDu, bDv, aue, J6, auf, J7, bDw, bDx int32
	var j0, aug, bDy, J8, auh, bDz, st, aui, auj, bDA, bDB, bDC, auk, bDD, bDE, aul int32
	var gC, bDF, j1, bDG, aum, bDH, aun, auo, aup, bDI, auq, aur, aus, aut, auu, auv int32
	var bDJ, bDK, bDL, bS, auw, J9, Ka, bDM, Kb, bDN, aux, bDO, bDP, bDQ, bDR, bDS int32
	var j2, bDT, Kc, bDU, su, bDV, bDW, bDX, auy, auz, auA, auB, Kd, bDY, bDZ, auC int32
	var bD0, bD1, bD2, auD, fi, bD3, bD4, j3, bD5, auE, bD6, auF, auG, auH, bD7, auI int32
	var auJ, auK, auL, auM, bD8, bD9, bEa, bEb, auN, bEc, j4, auO, bEd, bEe, auP, bEf int32
	var j5, auQ, bEg, auR, bEh, auS, auT, bEi, j6, bEj, Ke, bEk, bEl, gD, bEm, dH int32
	var auU, bEn, bEo, bEp, bEq, bEr, auV, j7, bEs, Kf, bEt, sv, bEu, bEv, auW, bEw int32
	var auX, auY, j8, bEx, bEy, Kg, auZ, au0, Kh, bEz, bEA, j9, au1, bEB, au2, au3 int32
	var au4, dI, bEC, au5, fj, Ki, bED, bEE, au6, au7, bEF, bEG, bEH, bEI, bEJ, bEK int32
	var sw, bEL, fk, bEM, bEN, au8, au9, Kj, sx, bEO, dJ, Kk, ava, Kl, avb, bEP int32
	var avc, Km, Kn, avd, Ko, bEQ, bER, bES, bET, ave, avf, avg, Kp, avh, bEU, aR int32
	var avi, avj, avk, sy, bEV, sz, sA, avl, avm, Kq, Kr, bEW, avn, avo, bEX, bEY int32
	var bEZ, avp, bE0, bE1, avq, avr, sB, Ks, ka, Kt, bE2, Ku, bE3, bE4, bE5, sC int32
	var sD, bE6, Kv, Kw, bE7, avs, avt, bE8, avu, bE9, bFa, bFb, bFc, kb, bFd, avv int32
	var bFe, sE, avw, bFf, avx, avy, bFg, bFh, Kx, bFi, Ky, Kz, avz, bFj, bFk, avA int32
	var avB, sF, KA, kc, KB, avC, KC, sG, kd, bFl, avD, avE, sH, KD, bFm, avF int32
	var KE, bFn, bFo, avG, KF, avH, bFp, bFq, avI, avJ, sI, KG, ke, KH, avK, KI int32
	var KJ, bFr, sJ, KK, bFs, avL, KL, avM, bFt, avN, avO, avP, sK, sL, KM, KN int32
	var sM, bFu, KO, sN, bFv, sO, avQ, avR, KP, avS, avT, sP, bFw, KQ, KR, sQ int32
	var avU, avV, bFx, bFy, bFz, bFA, bFB, bFC, sR, bFD, fl, bFE, bFF, avW, avX, KS int32
	var sS, bFG, dK, KT, avY, KU, avZ, bFH, av0, KV, KW, av1, KX, bFI, bFJ, bFK int32
	var bFL, av2, av3, av4, KY, av5, bFM, aS, av6, av7, av8, sT, bFN, sU, sV, av9 int32
	var awa, KZ, K0, bFO, awb, awc, bFP, bFQ, bFR, awd, bFS, bFT, awe, awf, sW, K1 int32
	var kf, K2, bFU, K3, bFV, bFW, bFX, sX, sY, bFY, K4, K5, bFZ, awg, awh, bF0 int32
	var awi, bF1, bF2, bF3, bF4, kg, bF5, awj, bF6, sZ, awk, bF7, awl, awm, bF8, bF9 int32
	var K6, bGa, K7, K8, awn, bGb, bGc, awo, awp, s0, K9, kh, La, awq, Lb, s1 int32
	var ki, bGd, awr, aws, s2, Lc, bGe, awt, Ld, bGf, bGg, awu, Le, awv, bGh, bGi int32
	var aww, awx, s3, Lf, kj, Lg, awy, Lh, Li, bGj, s4, Lj, bGk, awz, Lk, awA int32
	var bGl, awB, awC, awD, s5, s6, Ll, Lm, s7, bGm, Ln, s8, bGn, s9, awE, awF int32
	var Lo, awG, awH, ta, bGo, Lp, Lq, tb, awI, awJ, bGp, C, Lr, Ls, Lt, Lu int32
	var Lv, i, Lw, Lx, Ly, Lz, LA, LB, LC, LD, LE, LF, LG, LH, bGq, awK int32
	var bGr, bGs, awL, gE, bGt, kk, bGu, awM, bGv, awN, awO, awP, bGw, awQ, awR, awS int32
	var awT, awU, awV, bGx, bGy, bGz, bT, awW, LI, LJ, bGA, LK, bGB, awX, bGC, bGD int32
	var bGE, bGF, bGG, kl, bGH, LL, bGI, tc, bGJ, bGK, bGL, awY, awZ, aw0, aw1, LM int32
	var bGM, bGN, aw2, bGO, bGP, bGQ, aw3, fm, bGR, bGS, km, bGT, aw4, bGU, aw5, aw6 int32
	var aw7, bGV, aw8, aw9, axa, axb, axc, bGW, bGX, bGY, bGZ, bG0, kn, axd, bG1, bG2 int32
	var axe, bG3, ko, axf, bG4, axg, bG5, axh, axi, bG6, kp, bG7, LN, bG8, bG9, gF int32
	var bHa, dL, axj, bHb, bHc, bHd, bHe, bHf, axk, kq, bHg, LO, bHh, td, bHi, bHj int32
	var axl, bHk, axm, axn, kr, bHl, bHm, LP, axo, axp, LQ, bHn, bHo, ks, axq, bHp int32
	var bHq, axr, kt, bHr, axs, axt, axu, te, bHs, LR, axv, tf, axw, bHt, bHu, axx int32
	var axy, gG, ku, kv, bHv, LS, bHw, bHx, bHy, bHz, bHA, bHB, bHC, bHD, bHE, axz int32
	var a8, bHF, bHG, bHH, kw, axA, axB, tg, axC, axD, axE, axF, LT, axG, axH, axI int32
	var bHI, axJ, axK, axL, axM, axN, LU, LV, LW, axO, bHJ, axP, axQ, axR, LX, LY int32
	var axS, bHK, bHL, axT, axU, bHM, bHN, th, bHO, axV, axW, axX, axY, ti, axZ, ax0 int32
	var bHP, bHQ, ax1, bHR, bHS, ax2, gH, bHT, kx, bHU, ax3, bHV, ax4, ax5, ax6, bHW int32
	var ax7, ax8, ax9, aya, bHX, ayb, bHY, bHZ, bH0, bU, ayc, LZ, L0, bH1, Ma, bH2 int32
	var ayd, bH3, bH4, bH5, bH6, bH7, ky, bH8, Mb, bH9, tj, bIa, bIb, bIc, aye, ayf int32
	var ayg, bId, ayh, bIe, Mc, bIf, bIg, ayi, bIh, bIi, bIj, ayj, fn, bIk, bIl, kz int32
	var bIm, ayk, bIn, ayl, aym, ayn, bIo, ayo, ayp, ayq, ayr, ays, bIp, bIq, bIr, bIs int32
	var bIt, kA, ayt, bIu, bIv, ayu, bIw, kB, ayv, bIx, ayw, bIy, ayx, ayy, bIz, kC int32
	var bIA, Md, bIB, bIC, gI, bID, dM, ayz, bIE, bIF, bIG, bIH, bII, ayA, kD, bIJ int32
	var Me, bIK, tk, bIL, bIM, ayB, bIN, ayC, ayD, kE, bIO, bIP, ayE, Mf, ayF, Mg int32
	var bIQ, bIR, kF, ayG, ayH, bIS, ayI, tl, bIT, ayJ, tm, Mh, ayK, bIU, bIV, bIW int32
	var ayL, bIX, bIY, ayM, gJ, bIZ, kG, bI0, ayN, bI1, ayO, ayP, ayQ, bI2, ayR, ayS int32
	var ayT, ayU, bI3, ayV, bI4, bI5, bI6, bV, ayW, Mi, Mj, bI7, Mk, bI8, ayX, bI9 int32
	var bJa, bJb, bJc, bJd, kH, bJe, Ml, bJf, tn, bJg, bJh, bJi, ayY, ayZ, ay0, bJj int32
	var bJk, o, dN, dO, dP, ay1, an, dQ, z, dR, dS, dT, ay2, dU, dV, ay3 int32
	var dW, dX, dY, dZ, d0, bJl, ay4, ay5, kI, bJm, bJn, ay6, Mm, ay7, Mn, bJo int32
	var bJp, kJ, ay8, bJq, ay9, Mo, gK, aza, bJr, to, d1, bJs, azb, tp, Mp, tq int32
	var bJt, kK, kL, bJu, tr, kM, bJv, ts, azc, tt, azd, aze, azf, azg, Mq, Mr int32
	var fo, azh, kN, tu, bJw, Ms, bJx, bJy, bJz, bJA, bJB, bJC, bJD, bJE, bJF, aI int32
	var azi, tv, bJG, bJH, azj, Mt, azk, azl, azm, bJI, bJJ, bJK, bJL, bJM, bJN, azn int32
	var bJO, bJP, cT, azo, bJQ, bJR, bJS, bJT, bJU, Mu, azp, bJV, bJW, bJX, Mv, bJY int32
	var bJZ, gL, azq, kO, tw, bJ0, Mw, bJ1, bJ2, bJ3, bJ4, bJ5, bJ6, bJ7, bJ8, bJ9 int32
	var aJ, azr, bKa, bKb, bKc, Mx, azs, azt, bKd, bKe, bKf, bKg, bKh, bKi, azu, bKj int32
	var bKk, cU, azv, bKl, bKm, bKn, bKo, bKp, My, azw, bKq, bKr, bKs, Mz, bKt, bKu int32
	var kP, tx, bKv, MA, bKw, bKx, bKy, bKz, bKA, bKB, bKC, bKD, bKE, kQ, ty, bKF int32
	var MB, bKG, bKH, bKI, bKJ, bKK, bKL, bKM, bKN, bKO, azx, azy, bKP, d2, MC, bKQ int32
	var bKR, d3, MD, bKS, kR, tz, bKT, bKU, bKV, tA, ME, bKW, tB, gM, azz, bKX int32
	var kS, gN, azA, MF, bKY, bKZ, bK0, bK1, bK2, bK3, bK4, bK5, bK6, MG, azB, a9 int32
	var bK7, bK8, bK9, kT, azC, MH, azD, tC, azE, azF, azG, azH, MI, azI, azJ, azK int32
	var bLa, azL, azM, azN, azO, azP, MJ, MK, ML, azQ, bLb, azR, azS, azT, MM, MN int32
	var azU, bLc, bLd, azV, azW, bLe, bLf, tD, bLg, azX, MO, bLh, tE, MP, bLi, bLj int32
	var azY, gO, tF, azZ, bLk, kU, tG, az0, MQ, bLl, bLm, bLn, bLo, bLp, bLq, bLr int32
	var bLs, bLt, az1, kV, bLu, bLv, az2, tH, az3, az4, bLw, bLx, az5, bLy, bLz, az6 int32
	var gP, bLA, kW, bLB, az7, bLC, az8, az9, aAa, bLD, aAb, aAc, aAd, aAe, bLE, aAf int32
	var bLF, bLG, bLH, bW, aAg, MR, MS, bLI, MT, bLJ, aAh, bLK, bLL, bLM, bLN, bLO int32
	var kX, bLP, MU, bLQ, tI, bLR, bLS, bLT, aAi, aAj, aAk, bLU, aAl, bLV, MV, bLW int32
	var bLX, aAm, bLY, bLZ, bL0, aAn, fp, bL1, bL2, kY, bL3, aAo, bL4, aAp, aAq, aAr int32
	var bL5, aAs, aAt, aAu, aAv, aAw, bL6, bL7, bL8, bL9, bMa, kZ, aAx, bMb, bMc, aAy int32
	var bMd, k0, aAz, bMe, aAA, bMf, aAB, aAC, bMg, k1, bMh, MW, bMi, bMj, gQ, bMk int32
	var d4, aAD, bMl, bMm, bMn, bMo, bMp, aAE, k2, bMq, MX, bMr, tJ, bMs, bMt, aAF int32
	var tK, bMu, aAG, aAH, k3, bMv, bMw, MY, aAI, aAJ, MZ, bMx, bMy, k4, aAK, bMz int32
	var I, fq, P, M0, bMA, aAL, bMB, bMC, M1, aAM, M2, M3, aAN, M4, bMD, bME int32
	var bMF, aAO, bMG, M5, tL, aAP, bMH, aAQ, bMI, aAR, aAS, aAT, M6, M7, al, bMJ int32
	var bMK, bML, bMM, aAU, aAV, bMN, aAW, aAX, bMO, bMP, tM, aAY, M8, tN, aAZ, aA0 int32
	var M9, bMQ, bMR, aA1, bMS, bMT, tO, aA2, Na, k5, tP, aA3, k6, bMU, Nb, Nc int32
	var Nd, bMV, aA4, aA5, k7, aA6, aA7, d5, aA8, bMW, Ne, Nf, Ng, bMX, aA9, bMY int32
	var bMZ, bM0, bM1, tQ, aBa, Nh, tR, aBb, bM2, Ni, aBc, tS, bM3, Nj, bM4, bM5 int32
	var Nk, aBd, bM6, Nl, Nm, bM7, aBe, tT, aBf, bM8, Nn, tU, aBg, aBh, bM9, bNa int32
	var bNb, cV, No, tV, aBi, bNc, aBj, aBk, tW, bNd, aBl, aBm, aBn, aBo, Np, Nq int32
	var Nr, Ns, Nt, bNe, Nu, tX, bNf, Nv, Nw, aBp, bNg, aBq, aBr, k8, bNh, bNi int32
	var aBs, Nx, aBt, Ny, bNj, bNk, k9, aBu, bNl, aBv, bX, aBw, aBx, aBy, tY, aBz int32
	var aBA, bNm, aBB, bNn, bNo, la, bNp, bNq, aBC, lb, aBD, aBE, aBF, aBG, bNr, bNs int32
	var aBH, aBI, bNt, bNu, bNv, aBJ, aBK, lc, aBL, bNw, bNx, aBM, aBN, bNy, bNz, bNA int32
	var aBO, bNB, bNC, aBP, aBQ, bND, bNE, bNF, aBR, bNG, bNH, bNI, bNJ, tZ, bNK, aBS int32
	var aBT, aBU, Nz, bNL, bNM, NA, aBV, bNN, cW, NB, t0, aBW, bNO, aBX, aBY, t1 int32
	var bNP, aBZ, aB0, aB1, aB2, NC, ND, NE, NF, NG, bNQ, NH, t2, bNR, NI, NJ int32
	var bNS, aB3, NK, aB4, bNT, bNU, bNV, bNW, aB5, bNX, aB6, bNY, aB7, NL, aB8, bNZ int32
	var ck, aB9, bN0, NM, NN, aCa, aCb, aCc, aCd, aCe, aCf, bN1, bN2, bN3, bN4, bN5 int32
	var bN6, aCg, aCh, bN7, bN8, aCi, bN9, NO, aCj, bk, aCk, bOa, bOb, aCl, aCm, aCn int32
	var aCo, aCp, bOc, aCq, aCr, bOd, bOe, aCs, fr, bOf, aCt, aCu, ld, bOg, bOh, aCv int32
	var NP, aCw, NQ, bOi, bOj, gR, t3, aCx, bOk, NR, le, NS, bOl, bOm, aCy, NT int32
	var bOn, bOo, NU, NV, t4, bOp, bOq, NW, aCz, bOr, t5, NX, aCA, NY, aCB, bOs int32
	var bOt, lf, NZ, bOu, bOv, aCC, N0, bOw, bOx, aCD, bOy, bOz, bOA, bOB, bOC, bl int32
	var bOD, bOE, bOF, bOG, bOH, bOI, aCE, N1, bOJ, bOK, aCF, bOL, bOM, bON, bm, bOO int32
	var bOP, bOQ, bOR, bOS, bOT, t6, bOU, bOV, bOW, bOX, bOY, bOZ, aCG, aCH, N2, t7 int32
	var aCI, bO0, bO1, aCJ, aCK, N3, aCL, N4, bO2, bO3, aCM, bO4, bO5, ba, aM, lg int32
	var aCN, bO6, aCO, bO7, bO8, N5, aCP, aCQ, aCR, N6, aCS, aCT, aCU, aCV, bO9, aCW int32
	var bPa, aCX, aCY, N7, aCZ, t8, bPb, bPc, aC0, aC1, bPd, aC2, aC3, N8, t9, aC4 int32
	var bPe, bPf, aC5, aC6, N9, aC7, Oa, lh, bPg, bPh, bPi, bPj, aC8, Ob, aC9, Oc int32
	var bPk, Od, Oe, aDa, aDb, aDc, aDd, aDe, aDf, ua, ub, Of, li, bPl, lj, aDg int32
	var aDh, Og, aDi, uc, aDj, ud, Oh, aDk, aDl, Oi, bPm, aDm, aDn, aDo, aDp, ue int32
	var Oj, Ok, bPn, aDq, aDr, aDs, aDt, aDu, aT, aDv, aU, aV, bPo, bPp, bPq, bPr int32
	var bPs, bPt, bPu, bPv, bPw, bPx, bPy, bPz, bPA, bPB, bPC, bPD, bPE, bPF, bPG, bPH int32
	var bPI, bPJ, bPK, bPL, bPM, bPN, bPO, bPP, bPQ, bPR, bPS, bPT, bPU, bPV, aDw, aDx int32
	var uf, Ol, Om, lk, bPW, On, bPX, ug, bPY, aDy, bPZ, uh, bP0, bP1, ui, bP2 int32
	var aDz, aDA, Oo, aDB, Op, Oq, bP3, bP4, aDC, fs, bP5, uj, Or, uk, bP6, ll int32
	var lm, bP7, ul, ln, aDD, um, bP8, aDE, aDF, Os, bP9, aDG, aDH, Ot, un, aDI int32
	var Ou, aDJ, bQa, uo, bQb, bQc, aDK, bQd, bQe, aDL, aDM, aDN, up, lo, bQf, aDO int32
	var uq, Ov, Ow, Ox, Oy, Oz, OA, OB, OC, OD, OE, OF, OG, OH, OI, OJ int32
	var OK, OL, bQg, aDP, bQh, lp, OM, ON, OO, aDQ, aDR, OP, OQ, OR, OS, OT int32
	var OU, OV, OW, OX, OY, OZ, O0, O1, O2, aDS, bQi, ur, us, ut, uu, uv int32
	var uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG, uH, bQj, ft, bQk, aDT int32
	var aDU, lq, bQl, bQm, aDV, O3, aDW, O4, bQn, bQo, gS, uI, aDX, bQp, O5, lr int32
	var O6, bQq, bQr, aDY, O7, bQs, bQt, O8, O9, uJ, aDZ, bQu, bQv, Pa, aD0, bQw int32
	var uK, Pb, aD1, Pc, aD2, bQx, bQy, ls, Pd, bQz, bQA, aD3, Pe, bQB, bQC, aD4 int32
	var bQD, bQE, bQF, d6, aD5, aD6, aD7, aD8, aD9, Y, aEa, aEb, aEc, aEd, aEe, aEf int32
	var aEg, aEh, aEi, aEj, aEk, bQG, bQH, aEl, gT, bQI, lt, bQJ, aEm, bQK, aEn, aEo int32
	var aEp, bQL, aEq, aEr, aEs, aEt, bQM, aEu, bQN, bQO, bQP, bY, aEv, Pf, Pg, bQQ int32
	var Ph, bQR, aEw, bQS, bQT, bQU, bQV, bQW, lu, bQX, Pi, bQY, uL, bQZ, bQ0, bQ1 int32
	var aEx, aEy, aEz, x, cX, cY, cZ, ad, c0, c1, c2, fu, c3, bn, fv, c4 int32
	var c5, c6, c7, D, Pj, bQ2, bQ3, aEA, bQ4, bQ5, bQ6, aEB, fw, bQ7, bQ8, lv int32
	var bQ9, aEC, bRa, aED, aEE, aEF, bRb, aEG, aEH, aEI, aEJ, aEK, bRc, bRd, bRe, bRf int32
	var bRg, lw, aEL, bRh, bRi, aEM, bRj, lx, aEN, bRk, aEO, bRl, aEP, aEQ, bRm, ly int32
	var bRn, Pk, bRo, bRp, gU, bRq, d7, aER, bRr, bRs, bRt, bRu, bRv, aES, lz, bRw int32
	var Pl, bRx, uM, bRy, bRz, aET, bRA, aEU, lA, aEV, bRB, aEW, Pm, aEX, bRC, aEY int32
	var bRD, aEZ, aE0, bRE, Pn, bRF, bRG, bRH, bRI, aE1, bRJ, bRK, bRL, bRM, bRN, uN int32
	var bRO, bRP, aE2, bRQ, bRR, aE3, gV, bRS, lB, bRT, aE4, bRU, aE5, aE6, aE7, bRV int32
	var aE8, aE9, aFa, aFb, bRW, aFc, bRX, bRY, bRZ, bZ, aFd, Po, Pp, bR0, Pq, bR1 int32
	var aFe, bR2, bR3, bR4, bR5, bR6, lC, bR7, Pr, bR8, uO, bR9, bSa, bSb, aFf, aFg int32
	var aFh, bSc, bSd, bSe, bSf, bSg, aFi, Z, Ps, bSh, bSi, aFj, bSj, bSk, bSl, aFk int32
	var fx, bSm, bSn, lD, bSo, aFl, bSp, aFm, aFn, aFo, bSq, aFp, aFq, aFr, aFs, aFt int32
	var bSr, bSs, bSt, bSu, bSv, lE, aFu, bSw, bSx, aFv, bSy, lF, aFw, bSz, aFx, bSA int32
	var aFy, aFz, bSB, lG, bSC, Pt, bSD, bSE, gW, bSF, d8, aFA, bSG, bSH, bSI, bSJ int32
	var bSK, aFB, lH, bSL, Pu, bSM, uP, bSN, bSO, aFC, bSP, aFD, uQ, aFE, aFF, aFG int32
	var uR, aFH, bSQ, aFI, aFJ, uS, uT, aFK, bSR, aFL, aFM, uU, aFN, bSS, aFO, aFP int32
	var aFQ, bST, bSU, X, bSV, bSW, bSX, bSY, bSZ, aFR, aFS, uV, aFT, bS0, Pv, aFU int32
	var aFV, Pw, aFW, bS1, aFX, aFY, cl, bo, aFZ, bS2, c8, bS3, lI, Px, bS4, ax int32
	var aF0, aF1, aF2, gX, Py, aF3, aF4, aF5, uW, aF6, aF7, Pz, bS5, aF8, aF9, aGa int32
	var PA, PB, PC, aGb, aGc, aGd, bS6, PD, lJ, PE, aGe, uX, aGf, aGg, PF, bS7 int32
	var bS8, aGh, aGi, bS9, bTa, aGj, aGk, lK, uY, bTb, uZ, fy, bTc, PG, aGl, PH int32
	var cm, bTd, lL, lM, bTe, u0, lN, u1, PI, lO, bTf, u2, lP, bTg, lQ, aGm int32
	var PJ, aGn, lR, bTh, bTi, lS, aGo, aGp, u3, aGq, aGr, aGs, PK, aGt, aGu, aGv int32
	var bTj, aGw, aGx, aGy, aGz, PL, PM, PN, bTk, aGA, aGB, aGC, aGD, bTl, bTm, aGE int32
	var bTn, bTo, aGF, aGG, bTp, bTq, aGH, gY, aGI, bTr, bTs, aGJ, aGK, bTt, PO, aGL int32
	var aGM, bTu, bTv, u4, bTw, aGN, aGO, bTx, PP, bTy, bTz, bTA, bTB, PQ, PR, aGP int32
	var bTC, bTD, bTE, bTF, aGQ, u5, lT, bTG, PS, bTH, ay, aGR, aGS, aGT, gZ, PT int32
	var aGU, aGV, aGW, u6, aGX, aGY, PU, bTI, aGZ, aG0, aG1, PV, PW, PX, aG2, aG3 int32
	var aG4, bTJ, PY, lU, PZ, aG5, u7, aG6, aG7, P0, bTK, bTL, aG8, aG9, bTM, bTN int32
	var aHa, bTO, bTP, aHb, g0, aHc, bTQ, bTR, aHd, aHe, bTS, P1, aHf, aHg, bTT, bTU int32
	var u8, bTV, aHh, aHi, bTW, P2, bTX, bTY, bTZ, lV, g1, bT0, P3, u9, bT1, lW int32
	var g2, bT2, P4, va, bT3, lX, aHj, bT4, bT5, lY, P5, bT6, az, aHk, aHl, aHm int32
	var g3, P6, aHn, aHo, aHp, vb, aHq, aHr, P7, bT7, aHs, aHt, aHu, P8, P9, Qa int32
	var aHv, aHw, aHx, bT8, Qb, lZ, Qc, aHy, vc, aHz, aHA, Qd, bT9, bUa, aHB, aHC int32
	var bUb, bUc, aHD, bUd, bUe, l4, Qe, bUf, aA, aHE, aHF, aHG, g4, Qf, aHH, aHI int32
	var aHJ, vd, aHK, aHL, Qg, bUg, aHM, aHN, aHO, Qh, Qi, Qj, aHP, aHQ, aHR, bUh int32
	var Qk, l5, Ql, aHS, ve, aHT, aHU, Qm, bUi, bUj, aHV, aHW, bUk, bUl, aHX, aHY int32
	var vf, bUm, bUn, bUo, aHZ, aH0, bUp, aH1, vg, bUq, bUr, bUs, aH2, aH3, aH4, vh int32
	var bUt, bUu, bUv, aH5, aH6, vi, aH7, aH8, bUw, bUx, bUy, bUz, aH9, bUA, ag, aIa int32
	var aIb, l6, bUB, bUC, g5, bUD, g6, bUE, aIc, Qn, Qo, vj, bUF, g7, Qp, bUG int32
	var vk, l7, aId, aIe, Qq, l8, bUH, aIf, aIg, g8, Qr, aIh, aIi, aIj, vl, aIk int32
	var aIl, Qs, bUI, aIm, aIn, aIo, Qt, Qu, Qv, aIp, aIq, aIr, bUJ, l9, Qw, Qx int32
	var aIs, vm, aIt, aIu, Qy, bUK, bUL, aIv, bUM, bUN, ma, Qz, bUO, aB, aIw, aIx int32
	var aIy, g9, QA, aIz, aIA, aIB, vn, aIC, aID, QB, bUP, aIE, aIF, aIG, QC, QD int32
	var QE, aIH, aII, aIJ, bUQ, QF, mb, QG, aIK, vo, aIL, aIM, QH, bUR, bUS, aIN int32
	var aIO, bUT, bUU, aIP, aIQ, mc, vp, aIR, bUV, aIS, aIT, aIU, aIV, aIW, aIX, aIY int32
	var aIZ, aI0, aI1, aI2, aI3, aI4, aI5, aI6, aI7, aI8, aI9, aJa, aJb, vq, vr, vs int32
	var vt, vu, QI, vv, vw, vx, vy, vz, vA, vB, vC, vD, vE, vF, vG, vH int32
	var QJ, QK, QL, QM, QN, vI, QO, QP, QQ, QR, QS, QT, QU, QV, QW, QX int32
	var QY, QZ, Q0, bUW, aC, aJc, aJd, aJe, c9, aJf, aJg, aa, aJh, aJi, aJj, aJk int32
	var aJl, aJm, aJn, aJo, aJp, aJq, bUX, aJr, aJs, md, bUY, bUZ, Q1, aJt, aJu, Q2 int32
	var bU0, bU1, me, aJv, bU2, Q3, aJw, bU3, vJ, aJx, aJy, bU4, aJz, bU5, vK, bU6 int32
	var aJA, aJB, Q4, ha, Q5, aJC, aJD, bU7, mf, Q6, aJE, aJF, bU8, aJG, aJH, mg int32
	var bU9, bVa, Q7, aJI, aJJ, Q8, bVb, bVc, mh, aJK, bVd, vL, aJL, aJM, bVe, aJN int32
	var vM, aJO, aJP, bVf, bVg, aJQ, bVh, bVi, aJR, bVj, bVk, aJS, hb, bVl, mi, bVm int32
	var aJT, bVn, aJU, aJV, aJW, bVo, aJX, aJY, aJZ, aJ0, bVp, aJ1, bVq, bVr, bVs, b0 int32
	var aJ2, Q9, Ra, bVt, Rb, bVu, aJ3, bVv, bVw, bVx, bVy, bVz, mj, bVA, Rc, bVB int32
	var vN, bVC, bVD, bVE, aJ4, aJ5, aJ6, f, mk, ml, mm, mn, mo, mp, mq, vO int32
	var mr, aN, vP, ms, mt, mu, mv, bVF, Q, bVG, bVH, bVI, Rd, Re, d9, aJ7 int32
	var bVJ, aJ8, bVK, bVL, bVM, mw, bVN, bVO, aJ9, bVP, bVQ, bVR, n, Rf, bVS, bVT int32
	var aKa, bVU, bVV, bVW, aKb, fz, bVX, bVY, mx, bVZ, aKc, bV0, aKd, aKe, aKf, bV1 int32
	var aKg, aKh, aKi, aKj, aKk, bV2, bV3, bV4, bV5, bV6, my, aKl, bV7, bV8, aKm, bV9 int32
	var mz, aKn, bWa, aKo, bWb, aKp, aKq, bWc, mA, bWd, Rg, bWe, bWf, hc, bWg, ea int32
	var aKr, bWh, bWi, bWj, bWk, bWl, aKs, mB, bWm, Rh, bWn, vQ, bWo, bWp, aKt, bWq int32
	var aKu, bWr, bWs, bWt, cn, bWu, bWv, bWw, bWx, bWy, bWz, bWA, aKv, bWB, bWC, bWD int32
	var bWE, bWF, aKw, aKx, aKy, bWG, bWH, bWI, Ri, aKz, bWJ, vR, bWK, bWL, da, vS int32
	var aKA, bWM, aKB, aKC, vT, bWN, aKD, aKE, aKF, aKG, Rj, Rk, Rl, Rm, Rn, bWO int32
	var Ro, vU, bWP, Rp, Rq, bWQ, aKH, Rr, aKI, bWR, bWS, bWT, bWU, aKJ, bWV, aKK int32
	var Rs, bWW, bWX, aKL, bWY, bWZ, bW0, aKM, fA, bW1, bW2, mC, bW3, aKN, bW4, aKO int32
	var aKP, aKQ, bW5, aKR, aKS, aKT, aKU, aKV, bW6, bW7, bW8, bW9, bXa, mD, aKW, bXb int32
	var bXc, aKX, bXd, mE, aKY, bXe, aKZ, bXf, aK0, aK1, bXg, mF, bXh, Rt, bXi, bXj int32
	var hd, bXk, eb, aK2, bXl, bXm, bXn, bXo, bXp, aK3, mG, bXq, Ru, bXr, vV, bXs int32
	var bXt, aK4, bXu, aK5, Rv, aK6, vW, Rw, bXv, bXw, bXx, bXy, bXz, aK7, bXA, bXB int32
	var bXC, bXD, bXE, vX, bXF, bXG, aK8, bXH, bXI, aK9, he, bXJ, mH, bXK, aLa, bXL int32
	var aLb, aLc, aLd, bXM, aLe, aLf, aLg, aLh, bXN, aLi, bXO, bXP, bXQ, b1, aLj, Rx int32
	var Ry, bXR, Rz, bXS, aLk, bXT, bXU, bXV, bXW, bXX, mI, bXY, RA, bXZ, vY, bX0 int32
	var bX1, bX2, aLl, aLm, aLn, bX3, bX4, aLo, aLp, mJ, bX5, bX6, aLq, RB, aLr, RC int32
	var bX7, bX8, mK, aLs, aLt, bX9, aLu, aLv, aLw, bYa, vZ, aLx, aLy, aLz, bYb, aLA int32
	var bYc, bYd, bYe, bYf, aLB, aLC, aLD, bYg, bYh, fB, mL, RD, bYi, bYj, aLE, bYk int32
	var bYl, bYm, aLF, aLG, bYn, aLH, bYo, bYp, bYq, bYr, bYs, bYt, aLI, bYu, bYv, aLJ int32
	var bYw, aLK, bYx, bYy, db, RE, v0, aLL, bYz, aLM, aLN, v1, bYA, aLO, aLP, aLQ int32
	var aLR, RF, RG, RH, RI, RJ, bYB, RK, v2, bYC, RL, RM, bYD, aLS, RN, aLT int32
	var bYE, bYF, bYG, bYH, aLU, bYI, aLV, aLW, aLX, bYJ, bYK, aLY, aLZ, mM, bYL, bYM int32
	var aL0, RO, aL1, RP, bYN, bYO, mN, aL2, aL3, bYP, aL4, aL5, aL6, bYQ, v3, aL7 int32
	var aL8, aL9, bYR, aMa, bYS, aMb, mO, aMc, v4, RQ, v5, bYT, RR, RS, aMd, aMe int32
	var bYU, bYV, v6, aMf, aMg, aMh, RT, bYW, hf, RU, aMi, aMj, bYX, RV, bYY, aMk int32
	var aMl, aMm, RW, aMn, bYZ, v7, bY0, RX, bY1, aMo, aMp, aMq, RY, aMr, aMs, bY2 int32
	var aMt, aMu, aMv, bY3, bY4, aMw, hg, bY5, mP, bY6, aMx, bY7, aMy, aMz, aMA, bY8 int32
	var aMB, aMC, aMD, aME, bY9, aMF, bZa, bZb, bZc, b2, aMG, RZ, R0, bZd, R1, bZe int32
	var aMH, bZf, bZg, bZh, bZi, bZj, mQ, bZk, R2, bZl, v8, bZm, bZn, bZo, aMI, aMJ int32
	var aMK, R3, bZp, bZq, bZr, aML, aMM, bZs, bZt, j, R4, bZu, bZv, aMN, bZw, bZx int32
	var bZy, aMO, fC, bZz, bZA, mR, bZB, aMP, bZC, aMQ, aMR, aMS, bZD, aMT, aMU, aMV int32
	var aMW, aMX, bZE, bZF, bZG, bZH, bZI, mS, aMY, bZJ, bZK, aMZ, bZL, mT, aM0, bZM int32
	var aM1, bZN, aM2, aM3, bZO, mU, bZP, R5, bZQ, bZR, hh, bZS, ec, aM4, bZT, bZU int32
	var bZV, bZW, bZX, aM5, mV, bZY, R6, bZZ, v9, bZ0, bZ1, aM6, bZ2, bZ3, bZ4, bz int32
	var bZ5, aM7, aM8, aM9, R7, bZ6, bZ7, aNa, bZ8, dc, R8, wa, aNb, bZ9, aNc, aNd int32
	var wb, b0a, aNe, aNf, aNg, aNh, R9, Sa, Sb, Sc, Sd, b0b, Se, wc, b0c, Sf int32
	var Sg, b0d, aNi, Sh, aNj, b0e, b0f, b0g, b0h, aNk, b0i, aNl, b0j, Si, b0k, b0l int32
	var aNm, b0m, b0n, b0o, aNn, fD, b0p, b0q, mW, b0r, aNo, b0s, aNp, aNq, aNr, b0t int32
	var aNs, aNt, aNu, aNv, aNw, b0u, b0v, b0w, b0x, b0y, mX, aNx, b0z, b0A, aNy, b0B int32
	var mY, aNz, b0C, aNA, b0D, aNB, aNC, b0E, mZ, b0F, Sj, b0G, b0H, hi, b0I, ed int32
	var aND, b0J, b0K, b0L, b0M, b0N, aNE, m0, b0O, Sk, b0P, wd, b0Q, b0R, aNF, co int32
	var aNG, hj, b0S, aNH, Sl, Sm, we, b0T, hk, Sn, b0U, wf, m1, m2, So, aNI int32
	var hl, b0V, aNJ, b0W, b0X, b0Y, b0Z, aNK, b00, aNL, b01, b02, aNM, Sp, aNN, m3 int32
	var wg, aNO, b03, b04, aNP, aNQ, b05, Sq, b06, b07, b08, aNR, b09, aNS, hm, b1a int32
	var aNT, Sr, Ss, wh, b1b, hn, St, b1c, wi, m4, m5, Su, aNU, ho, b1d, aNV int32
	var b1e, b1f, b1g, b1h, aNW, b1i, aNX, b1j, b1k, aNY, Sv, aNZ, m6, wj, aN0, b1l int32
	var b1m, aN1, aN2, b1n, Sw, b1o, b1p, b1q, b1r, Sx, wk, aN3, b1s, aN4, aN5, wl int32
	var b1t, aN6, aN7, aN8, aN9, Sy, Sz, SA, b1u, SB, b1v, SC, wm, b1w, SD, SE int32
	var b1x, b1y, aOa, b1z, b1A, aOb, hp, b1B, m7, b1C, aOc, b1D, aOd, aOe, aOf, b1E int32
	var aOg, aOh, aOi, aOj, aOk, aOl, b1F, b1G, b1H, b3, aOm, SF, SG, b1I, SH, b1J int32
	var aOn, b1K, b1L, b1M, b1N, b1O, m8, b1P, SI, b1Q, wn, b1R, b1S, b1T, aOo, aOp int32
	var aOq, aOr, SJ, b1U, b1V, aOs, b1W, b1X, b1Y, aOt, fE, b1Z, b10, m9, b11, aOu int32
	var b12, aOv, aOw, aOx, b13, aOy, aOz, aOA, aOB, aOC, b14, b15, b16, b17, b18, na int32
	var aOD, b19, b2a, aOE, b2b, nb, aOF, b2c, aOG, b2d, aOH, aOI, b2e, nc, b2f, SK int32
	var b2g, b2h, hq, b2i, ee, aOJ, b2j, b2k, b2l, b2m, b2n, aOK, nd, b2o, SL, b2p int32
	var wo, b2q, b2r, aOL, b4, aOM, aON, b2s, ne, SM, aOO, SN, aOP, aOQ, wp, aOR int32
	var b2t, b2u, aOS, aOT, aOU, cp, wq, b2v, b2w, b2x, b2y, b2z, b2A, b2B, b2C, aOV int32
	var b2D, b2E, b2F, b2G, aOW, aOX, SO, SP, b2H, b2I, SQ, hr, b2J, b2K, b2L, b2M int32
	var b2N, b2O, aOY, b2P, aOZ, b2Q, b2R, SR, wr, aO0, b2S, aO1, aO2, ws, b2T, aO3 int32
	var aO4, aO5, aO6, SS, ST, SU, aO7, SV, b2U, SW, wt, b2V, SX, SY, aO8, b2W int32
	var b2X, aO9, hs, b2Y, nf, b2Z, aPa, b20, aPb, aPc, aPd, b21, aPe, aPf, aPg, aPh int32
	var b22, aPi, b23, b24, b25, b5, aPj, SZ, S0, b26, S1, b27, aPk, b28, b29, b3a int32
	var b3b, b3c, ng, b3d, S2, b3e, wu, b3f, b3g, b3h, aPl, aPm, aPn, b3i, b3j, aD int32
	var E, S3, b3k, b3l, aPo, b3m, b3n, b3o, aPp, fF, b3p, b3q, nh, b3r, aPq, b3s int32
	var aPr, aPs, aPt, b3t, aPu, aPv, aPw, aPx, aPy, b3u, b3v, b3w, b3x, b3y, ni, aPz int32
	var b3z, b3A, aPA, b3B, nj, aPB, b3C, aPC, b3D, aPD, aPE, b3E, nk, b3F, S4, b3G int32
	var b3H, ht, b3I, ef, aPF, b3J, b3K, b3L, b3M, b3N, aPG, nl, b3O, S5, b3P, wv int32
	var b3Q, b3R, aPH, aPI, ww, b3S, b3T, nm, aPJ, aPK, S6, aPL, wx, b3U, b3V, aPM int32
	var aPN, nn, hu, aPO, b3W, aPP, wy, aPQ, b3X, aPR, S7, aPS, b3Y, b3Z, no, S8 int32
	var S9, aPT, b30, aPU, b31, aPV, fG, aPW, wz, Ta, b32, aPX, aPY, Tb, aPZ, aP0 int32
	var Tc, aP1, np, b33, b34, aP2, Td, b35, Te, aP3, b36, Tf, aP4, b37, aP5, wA int32
	var aP6, b38, aP7, aP8, Tg, b39, b4a, aP9, b4b, b4c, b4d, aQa, b4e, hv, Th, aQb int32
	var aQc, nq, fH, b4f, Ti, aQd, Tj, cq, b4g, nr, ns, b4h, wB, nt, Tk, nu int32
	var b4i, nv, wC, b4j, aQe, wD, Tl, wE, aQf, b4k, b4l, b4m, aQg, fI, aQh, wF int32
	var Tm, b4n, aQi, aQj, Tn, aQk, aQl, To, aQm, nw, b4o, b4p, Tp, aQn, b4q, b4r int32
	var aQo, Tq, Tr, hw, nx, b4s, Ts, wG, b4t, hx, ny, b4u, Tt, wH, wI, nz int32
	var wJ, b4v, b4w, nA, aQp, aQq, nB, b4x, b4y, aQr, Tu, aQs, Tv, b4z, b4A, hy int32
	var wK, aQt, b4B, Tw, nC, Tx, b4C, b4D, aQu, Ty, b4E, b4F, Tz, wL, TA, aQv int32
	var b4G, b4H, TB, aQw, b4I, wM, TC, aQx, TD, aQy, b4J, b4K, nD, TE, b4L, b4M int32
	var aQz, TF, b4N, b4O, nE, aQA, b4P, b4Q, b4R, fJ, aQB, aQC, aQD, aQE, aQF, aQG int32
	var aQH, aQI, aQJ, aQK, aQL, aQM, aQN, aQO, aQP, aQQ, aQR, aQS, b4S, b4T, aQT, hz int32
	var b4U, nF, b4V, aQU, b4W, aQV, aQW, aQX, b4X, aQY, aQZ, aQ0, aQ1, b4Y, aQ2, b4Z int32
	var b40, b41, b6, aQ3, TG, TH, b42, TI, b43, aQ4, b44, b45, b46, b47, b48, nG int32
	var b49, TJ, b5a, wN, b5b, b5c, b5d, aQ5, aQ6, aQ7, eg, aQ8, aQ9, aRa, ab, aRb int32
	var aRc, aRd, aRe, aRf, aRg, aRh, aRi, aRj, aRk, aRl, aRm, aRn, b5e, b5f, aRo, hA int32
	var b5g, nH, b5h, aRp, b5i, aRq, aRr, aRs, b5j, aRt, aRu, aRv, aRw, b5k, aRx, b5l int32
	var b5m, b5n, b7, aRy, TK, TL, b5o, TM, b5p, aRz, b5q, b5r, b5s, b5t, b5u, nI int32
	var b5v, TN, b5w, wO, b5x, b5y, b5z, aRA, aRB, aRC, v, nJ, nK, nL, nM, nN int32
	var nO, nP, aRD, nQ, nR, nS, nT, nU, nV, nW, b5A, b5B, aRE, aRF, nX, b5C int32
	var b5D, TO, aRG, aRH, TP, b5E, b5F, nY, aRI, b5G, wP, aRJ, eh, TQ, aRK, TR int32
	var aRL, b5H, aRM, TS, TT, aRN, TU, b5I, b5J, b5K, b5L, aRO, aRP, aRQ, TV, wQ int32
	var aRR, aRS, b5M, b5N, aRT, b5O, aRU, aRV, nZ, b5P, b5Q, aRW, TW, aRX, TX, b5R int32
	var b5S, n0, aRY, b5T, aRZ, fK, aR0, b5U, aR1, b5V, aR2, b5W, wR, aR3, aR4, b5X int32
	var b5Y, TY, wS, aR5, b5Z, aR6, aR7, wT, b50, aR8, aR9, aSa, aSb, TZ, T1, T2 int32
	var aSc, T3, b51, T4, wU, b52, T5, T6, aq, b53, aSd, aSe, aSf, T7, b54, aSg int32
	var aSh, aSi, aSj, b55, b56, wV, b57, b58, aSk, aSl, b59, b6a, aSm, b6b, b6c, aSn int32
	var wW, b6d, aSo, b6e, T8, aSp, cr, V, aW, aSq, aSr, T9, aSs, aSt, aSu, aSv int32
	var aSw, b6f, b6g, b6h, b6i, b6j, b6k, b6l, b6m, b6n, b6o, b6p, b6q, b6r, b6s, b6t int32
	var wX, aSx, b6u, b6v, aSy, aSz, Ua, b6w, Ub, b6x, Uc, b6y, aSA, aSB, b6z, Ud int32
	var wY, aSC, b6A, aSD, aSE, wZ, b6B, aSF, aSG, aSH, aSI, Ue, Uf, Ug, aSJ, Uh int32
	var b6C, Ui, w0, b6D, Uj, Uk, H, Ul, b6E, b6F, aSK, b6G, b6H, b6I, aSL, fL int32
	var b6J, b6K, n1, b6L, aSM, b6M, aSN, aSO, aSP, b6N, aSQ, aSR, aSS, aST, aSU, b6O int32
	var b6P, b6Q, b6R, b6S, n2, aSV, b6T, b6U, aSW, b6V, n3, aSX, b6W, aSY, b6X, aSZ int32
	var aS0, b6Y, n4, b6Z, Um, b60, b61, hB, b62, ei, aS1, b63, b64, b65, b66, b67 int32
	var aS2, n5, b68, Un, b69, w1, b7a, b7b, aS3, Uo, b7c, b7d, aS4, b7e, b7f, b7g int32
	var aS5, fM, b7h, b7i, n6, b7j, aS6, b7k, aS7, aS8, aS9, b7l, aTa, aTb, aTc, aTd int32
	var aTe, b7m, b7n, b7o, b7p, b7q, n7, aTf, b7r, b7s, aTg, b7t, n8, aTh, b7u, aTi int32
	var b7v, aTj, aTk, b7w, n9, b7x, Up, b7y, b7z, hC, b7A, ej, aTl, b7B, b7C, b7D int32
	var b7E, b7F, aTm, oa, b7G, Uq, b7H, w2, b7I, b7J, aTn, b7K, b7L, b7M, Ur, aTo int32
	var Us, Ut, aTp, b7N, aTq, b7O, b7P, b7Q, Uu, w3, b7R, b7S, b7T, ek, b7U, b7V int32
	var aTr, b7W, b7X, b7Y, b7Z, b70, b71, b72, b73, b74, b75, au, b76, w4, aTs, Uv int32
	var hD, b77, b78, b79, b8a, b8b, b8c, aTt, b8d, b8e, b8f, b8g, b8h, b8i, fN, Uw int32
	var hE, w5, Ux, b8j, Uy, aTu, Uz, b8k, b8l, aTv, UA, aTw, w6, aTx, b8m, UB int32
	var aTy, b8n, UC, w7, UD, b8o, UE, b8p, aTz, UF, aTA, UG, b8q, b8r, fO, ob int32
	var aTB, UH, w8, bp, b8s, UI, aTC, UJ, aTD, b8t, b8u, b8v, w9, b8w, aTE, aTF int32
	var UK, aTG, UL, b8x, hF, aTH, b8y, b8z, b8A, aTI, b8B, b8C, b8D, aTJ, b8E, b8F int32
	var b8G, UM, aTK, b8H, aTL, aTM, UN, aTN, b8I, b8J, aTO, UO, aTP, UP, UQ, UR int32
	var xa, bq, b8K, US, aTQ, UT, aTR, b8L, b8M, b8N, xb, b8O, aTS, aTT, UU, aTU int32
	var UV, b8P, hG, aTV, b8Q, b8R, b8S, aTW, b8T, b8U, b8V, aTX, b8W, b8X, b8Y, aTY int32
	var UW, aTZ, aT0, b8Z, UX, aT1, b80, UY, aT2, aT3, aT4, aT5, aT6, aT7, aT8, aT9 int32
	var aUa, aUb, cs, aUc, aUd, aUe, aUf, aUg, aUh, aUi, UZ, xc, aUj, b81, aUk, aUl int32
	var xd, b82, aUm, aUn, aUo, aUp, U0, U1, U2, U3, U4, b83, U5, xe, b84, U6 int32
	var U7, aX, xf, xg, xh, xi, xj, A, xk, xl, xm, xn, U8, xo, xp, xq int32
	var xr, aUq, b85, b86, aUr, hH, b87, oc, b88, aUs, b89, aUt, aUu, aUv, b9a, aUw int32
	var aUx, aUy, aUz, aUA, U9, aUB, b9b, b9c, b9d, b8, aUC, Va, Vb, b9e, Vc, b9f int32
	var aUD, b9g, b9h, b9i, b9j, b9k, od, b9l, Vd, b9m, xs, b9n, b9o, b9p, aUE, aUF int32
	var aUG, aUH, aUI, b9q, b9r, xt, hI, b9s, oe, b9t, aUJ, b9u, aUK, aUL, aUM, b9v int32
	var aUN, aUO, aUP, aUQ, b9w, aUR, b9x, b9y, b9z, b9, aUS, Ve, Vf, b9A, Vg, b9B int32
	var aUT, b9C, b9D, b9E, b9F, b9G, of, b9H, Vh, b9I, xu, b9J, b9K, b9L, aUU, aUV int32
	var aUW, aUX, b9M, b9N, u, Vi, Vj, Vk, el, Vl, Vm, Vn, Vo, Vp, Vq, Vr int32
	var Vs, Vt, Vu, b9O, b9P, b9Q, b9R, b9S, av, b9T, b9U, b9V, b9W, b9X, b9Y, b9Z int32
	var b90, b91, b92, b93, b94, b95, b96, b97, b98, xv, xw, b99, caa, cab, xx, xy int32
	var cac, cad, cae, ar, aUY, caf, cag, cah, F, Vv, cai, caj, aUZ, cak, cal, cam int32
	var aU0, fP, can, cao, og, caq, aU1, car, aU2, aU3, aU4, cas, aU5, aU6, aU7, aU8 int32
	var aU9, cat, cau, cav, caw, cax, oh, aVa, cay, caz, aVb, caA, oi, aVc, caB, aVd int32
	var caC, aVe, aVf, caD, oj, caE, Vw, caF, caG, hJ, caH, em, aVg, caI, caJ, caK int32
	var caL, caM, aVh, ok, caN, Vx, caO, xz, caP, caQ, aVi, caR, aVj, aVk, ol, caS int32
	var caT, Vy, aVl, aVm, Vz, caU, caV, om, aVn, caW, fQ, aVo, caX, caY, caZ, ca0 int32
	var xA, aVp, aVq, ca1, aVr, ca2, aVs, ca3, ca4, aVt, hK, ca5, on, ca6, aVu, ca7 int32
	var aVv, aVw, aVx, ca8, aVy, aVz, aVA, aVB, ca9, aVC, cba, cbb, cbc, ca, aVD, VA int32
	var VB, cbd, VC, cbe, aVE, cbf, cbg, cbh, cbi, cbj, oo, cbk, VD, cbl, xB, cbm int32
	var cbn, cbo, aVF, aVG, aVH, cbp, cbq, VE, cbr, hL, cbs, cbt, cbu, VF, VG, en int32
	var aVI, cbv, aVJ, cbw, cbx, cby, op, cbz, cbA, aVK, cbB, cbC, cbD, ah, VH, cbE int32
	var cbF, aVL, cbG, cbH, cbI, aVM, fR, cbJ, cbK, oq, cbL, aVN, cbM, aVO, aVP, aVQ int32
	var cbN, aVR, aVS, aVT, aVU, aVV, cbO, cbP, cbQ, cbR, cbS, or, aVW, cbT, cbU, aVX int32
	var cbV, os, aVY, cbW, aVZ, cbX, aV0, aV1, cbY, ot, cbZ, VI, cb0, cb1, hM, cb2 int32
	var eo, aV2, cb3, cb4, cb5, cb6, cb7, aV3, ou, cb8, VJ, cb9, xC, cca, ccb, aV4 int32
	var ccc, hN, VK, aV5, ccd, cce, aV6, p, aV7, aV8, aV9, r, xD, xE, aWa, aWb int32
	var s, aWc, aWd, VL, k, aWe, br, aWf, aWg, aWh, aWi, aWj, aWk, aWl, aWm, aWn int32
	var aWo, aWp, VM, ccf, ccg, aWq, cch, cci, ccj, aWr, fS, cck, ccl, ov, ccm, aWs int32
	var ccn, aWt, aWu, aWv, cco, aWw, aWx, aWy, aWz, aWA, ccp, ccq, ccr, ccs, cct, ow int32
	var aWB, ccu, ccv, aWC, ccw, ox, aWD, ccx, aWE, ccy, aWF, aWG, ccz, oy, ccA, VN int32
	var ccB, ccC, hO, ccD, ep, aWH, ccE, ccF, ccG, ccH, ccI, aWI, oz, ccJ, VO, ccK int32
	var xF, ccL, ccM, aWJ, VP, ccN, ccO, ccP, ccQ, ccR, aWK, VQ, R, aWL, ccS, VR int32
	var eq, aWM, VS, aWN, VT, ccT, aWO, aWP, ccU, aWQ, aWR, aWS, aWT, VU, xG, aWU int32
	var dd, xH, xI, xJ, xK, oA, aWV, VV, aWW, aWX, er, aWY, aWZ, aW0, aW1, ccV int32
	var ccW, aW2, aW3, aW4, aW5, ccX, aW6, aW7, aW8, xL, VW, xM, aW9, VX, xN, aXa int32
	var VY, ccY, ct, aXb, aXc, aXd, aXe, aXf, ccZ, cc0, aXg, aXh, aXi, aXj, cc1, aXk int32
	var aXl, aXm, VZ, cc2, aXn, V0, aXo, aXp, V1, oB, aXq, aXr, V2, oC, xO, V3 int32
	var aXs, cc3, aXt, aXu, aXv, V4, cc4, xP, cc5, V5, aXw, cc6, V6, es, V7, xQ int32
	var aXx, xR, cc7, V8, cc8, aXy, cc9, cda, V9, cdb, aXz, aXA, aXB, Wa, aXC, oD int32
	var aXD, aXE, cdc, cdd, aXF, hP, cde, oE, cdf, aXG, cdg, aXH, aXI, aXJ, cdh, aXK int32
	var aXL, aXM, aXN, cdi, aXO, cdj, cdk, cdl, cb, aXP, Wb, Wc, cdm, Wd, cdn, aXQ int32
	var cdo, cdp, cdq, cdr, cds, oF, cdt, We, cdu, xS, cdv, cdw, cdx, aXR, aXS, aXT int32
	var Wf, cdy, cdz, aXU, cdA, cdB, cdC, aXV, fT, cdD, cdE, oG, cdF, aXW, cdG, aXX int32
	var aXY, aXZ, cdH, aX0, aX1, aX2, aX3, aX4, cdI, cdJ, cdK, cdL, cdM, oH, aX5, cdN int32
	var cdO, aX6, cdP, oI, aX7, cdQ, aX8, cdR, aX9, aYa, cdS, oJ, cdT, Wg, cdU, cdV int32
	var hQ, cdW, et, aYb, cdX, cdY, cdZ, cd0, cd1, aYc, oK, cd2, Wh, cd3, xT, cd4 int32
	var cd5, aYd, aYe, cd6, cd7, cd8, cd9, ao, aH, hR, cea, aYf, Wi, Wj, aYg, Wk int32
	var ceb, oL, aYh, cec, aYi, aYj, Wl, aYk, Wm, ced, cee, hS, xU, cef, ceg, ceh int32
	var Wn, Wo, cei, cej, aYl, aYm, cek, xV, cel, aYn, cem, cen, aYo, aYp, aYq, aYr int32
	var aYs, xW, xX, aYt, xY, aYu, aYv, xZ, Wp, aYw, aYx, aYy, aYz, Wq, aYA, Wr int32
	var aYB, aYC, aYD, Ws, Wt, ceo, aYE, aYF, aYG, cep, aYH, aYI, aYJ, ceq, aYK, x0 int32
	var hT, aYL, cer, aYM, aYN, x1, ces, x2, aYO, x3, aYP, cet, bb, ceu, x4, aYQ int32
	var oM, aYR, cev, aYS, cc, aYT, aYU, cew, cex, cey, aYV, aYW, aYX, cez, Wu, ceA int32
	var ceB, ceC, x5, ceD, ceE, oN, ceF, ceG, ceH, ceI, aYY, aYZ, oO, ceJ, ceK, cu int32
	var ceL, oP, aY0, Wv, aY1, x6, aY2, aY3, aY4, aY5, Ww, aY6, aY7, aY8, ceM, aY9 int32
	var aZa, aZb, aZc, aZd, Wx, Wy, Wz, aZe, ceN, aZf, aZg, aZh, WA, WB, aZi, ceO int32
	var ceP, aZj, aZk, ceQ, ceR, x7, ceS, ceT, aZl, de, x8, ceU, WC, ceV, ceW, ceX int32
	var ceY, ceZ, ce0, ce1, ce2, ce3, ce4, aZm, ce5, aZn, ce6, aZo, ce7, ce8, ce9, aZp int32
	var aZq, aZr, aZs, cfa, cfb, aZt, aZu, WD, aZv, WE, cfc, cfd, x9, aZw, WF, aZx int32
	var aZy, cfe, aZz, cff, cfg, cfh, aZA, aZB, cfi, WG, df, aZC, cfj, aZD, cfk, aZE int32
	var ya, aZF, yb, cfl, cfm, aZG, aZH, aZI, yc, cfn, cfo, aZJ, aZK, aZL, yd, cfp int32
	var cfq, aZM, aZN, ye, aZO, fU, oQ, cfr, cfs, cft, cfu, cfv, cfw, aZP, aZQ, cfx int32
	var cfy, cfz, cfA, cfB, cfC, WH, WI, cfD, aZR, aZS, aZT, aZU, WJ, aZV, aZW, aZX int32
	var WK, aZY, cfE, cfF, cfG, aZZ, aZ0, aZ1, WL, oR, cfH, WM, aZ2, aZ3, fV, aZ4 int32
	var aZ5, cfI, cfJ, cfK, cfL, cfM, cfN, cfO, aZ6, cfP, cfQ, yf, aZ7, hU, aZ8, cfR int32
	var aZ9, a0a, WN, cfS, yg, cfT, oS, cfU, cfV, cfW, cfX, a0b, a0c, oT, cfY, cfZ int32
	var cv, cf0, oU, a0d, WO, a0e, yh, a0f, a0g, a0h, a0i, WP, a0j, a0k, a0l, cf1 int32
	var a0m, a0n, a0o, a0p, a0q, WQ, WR, WS, a0r, cf2, a0s, a0t, a0u, WT, WU, a0v int32
	var cf3, cf4, a0w, a0x, cf5, cf6, yi, cf7, cf8, a0y, dg, yj, cf9, WV, cga, cgb int32
	var cgc, cgd, cge, cgf, cgg, cgh, cgi, cgj, a0z, cgk, a0A, cgl, a0B, cgm, cgn, cgo int32
	var cgp, a0C, a0D, a0E, a0F, WW, WX, WY, yk, cgq, a0G, oV, WZ, a0H, W0, a0I int32
	var a0J, yl, a0K, a0L, cgr, cgs, a0M, a0N, a0O, cw, a0P, ym, cgt, cgu, cgv, cgw int32
	var cgx, cgy, cgz, cgA, a0Q, cgB, W1, a0R, a0S, cgC, cgD, a0T, hV, cgE, oW, cgF int32
	var a0U, cgG, a0V, a0W, a0X, cgH, a0Y, a0Z, a00, a01, cgI, a02, cgJ, cgK, cgL, cd int32
	var a03, W2, W3, cgM, W4, cgN, a04, cgO, cgP, cgQ, cgR, cgS, oX, cgT, W5, cgU int32
	var yn, cgV, cgW, cgX, a05, a06, a07, cgY, a08, cgZ, yo, a09, cg0, a1a, a1b, cg1 int32
	var cg2, cg3, cg4, a1c, W6, cg5, yp, cg6, a1d, cg7, cg8, a1e, W7, cg9, cha, a1f int32
	var chb, chc, chd, a1g, fW, che, chf, oY, chg, a1h, chh, a1i, a1j, a1k, chi, a1l int32
	var a1m, a1n, a1o, a1p, chj, chk, chl, chm, chn, cho, chp, oZ, chq, chr, a1q, a1r int32
	var yq, chs, W8, a1s, yr, a1t, cht, a1u, a1v, a1w, a1x, a1y, chu, a1z, chv, dh int32
	var chw, a1A, ys, chx, a1B, W9, chy, chz, chA, chB, a1C, yt, chC, chD, chE, Xa int32
	var chF, chG, a1D, chH, chI, chJ, a1E, a1F, chK, a1G, chL, chM, chN, chO, chP, a1H int32
	var a1I, a1J, Xb, a1K, a1L, a1M, chQ, a1N, chR, chS, chT, a1O, chU, chV, a1P, chW int32
	var a1Q, chX, chY, a1R, a1S, a1T, a1U, a1V, Xc, a1W, chZ, ch0, ch1, a1X, a1Y, a1Z int32
	var a10, ch2, a11, ch3, a12, Xd, a13, ch4, ch5, ch6, ch7, a14, ch8, a15, a16, Xe int32
	var a17, Xf, a18, a19, yu, a2a, ch9, cia, a2b, a2c, a2d, cx, yv, cib, cic, cid int32
	var cie, cif, cig, cih, cii, a2e, a2f, cij, cik, a2g, cil, a2h, cim, cin, o0, a2i int32
	var cio, Xg, a2j, aY, a2k, Xh, aZ, aO, a2l, cip, ciq, a2m, Xi, cir, cis, a2n int32
	var cit, ciu, a2o, o1, civ, a2p, ciw, cix, Xj, Xk, Xl, Xm, ciy, ciz, ciA, ciB int32
	var ciC, a2q, a2r, a2s, a2t, a2u, a2v, a2w, a2x, a2y, a2z, a2A, a2B, a2C, a2D, a2E int32
	var a2F, a2G, a2H, a2I, a2J, a2K, a2L, a2M, bs, Xn, Xo, Xp, a2N, o2, a2O, Xq int32
	var Xr, eu, Xs, Xt, Xu, Xv, a2P, Xw, a2Q, Xx, a2R, Xy, Xz, XA, a2S, a2T int32
	var a2U, ciD, yw, a2V, ciE, ciF, a2W, a2X, ciG, ciH, ciI, ciJ, a2Y, ciK, ciL, a2Z int32
	var ciM, a20, ciN, ciO, XB, ciP, ciQ, ciR, a21, ciS, a22, ciT, ciU, ac, XC, XD int32
	var XE, bc, XF, XG, XH, XI, XJ, XK, XL, XM, XN, XO, o3, XP, ciV, ciW int32
	var a23, ciX, ciY, ciZ, a24, a25, ci0, a26, ci1, ci2, ci3, ci4, ci5, ci6, ci7, ci8 int32
	var XQ, a27, o4, ci9, a28, cja, XR, a29, cjb, cjc, a3a, a3b, cjd, cje, cjf, cjg int32
	var cjh, a3c, a3d, cji, a3e, cjj, a3f, a3g, a3h, cjk, a3i, cjl, a3j, XS, a3k, cjm int32
	var cjn, cjo, cjp, a3l, cjq, a3m, a3n, cjr, cjs, a3o, cjt, a3p, cju, cjv, hW, XT int32
	var XU, XV, XW, XX, XY, XZ, X0, a3q, a3r, X1, X2, X3, X4, cjw, W, yx int32
	var yy, yz, ai, yA, yB, yC, yD, yE, yF, yG, yH, cjx, X5, X6, cjy, cjz int32
	var cy, a3s, a3t, cjA, X7, X8, a3u, a3v, cjB, cjC, X9, Ya, a3w, a3x, hX, a3y int32
	var cjD, a3z, cjE, Yb, cjF, Yc, Yd, a3A, cjG, Ye, Yf, cjH, cjI, yI, cjJ, hY int32
	var a3B, cjK, a3C, cjL, Yg, Yh, a3D, cjM, Yi, cjN, a3E, a3F, o5, cjO, cjP, a3G int32
	var Yj, a3H, Yk, cjQ, cjR, o6, a3I, cjS, o7, hZ, a3J, cjT, cjU, a3K, cjV, h0 int32
	var a3L, cjW, cjX, a3M, cjY, h1, a3N, cjZ, cj0, a3O, cj1, o8, a3P, cj2, cj3, a3Q int32
	var yJ, a3R, a3S, cj4, a3T, cj5, cj6, cj7, a3U, a3V, o9, cj8, cj9, a3W, Yl, a3X int32
	var Ym, cka, ckb, pa, a3Y, ckc, a3Z, ev, yK, yL, yM, ckd, a30, fX, cke, Yn int32
	var ckf, ckg, a31, ckh, a32, cki, pb, yN, Yo, ckj, fY, ckk, Yp, ckl, ckm, a33 int32
	var ckn, cko, a34, a35, a36, Yq, yO, a37, a38, ckp, a39, Yr, Ys, ckq, ckr, a4a int32
	var cks, ckt, a4b, cku, a4c, a4d, pc, ckv, ckw, a4e, Yt, a4f, Yu, ckx, cky, fZ int32
	var Yv, yP, yQ, ckz, yR, cz, ckA, ckB, a4g, ckC, ckD, ckE, yS, Yw, ew, ckF int32
	var ckG, yT, a4h, a4i, ckH, ckI, Yx, yU, Yy, ex, ckJ, ckK, yV, a4j, a4k, ckL int32
	var a4l, ckM, ckN, ckO, a4m, a4n, pd, ckP, ckQ, a4o, Yz, a4p, YA, ckR, ckS, pe int32
	var a4q, ckT, pf, pg, ph, pi, h2, YB, pj, pk, pl, pm, pn, po, pp, pq int32
	var pr, ps, YC, yW, ckU, pt, a4r, YD, ckV, yX, a4s, ckW, YE, yY, yZ, y0 int32
	var y1, y2, y3, a4t, y4, y5, y6, y7, h3, y8, a4u, y9, ckX, za, zb, zc int32
	var zd, ckY, YF, ckZ, a4v, ck0, ck1, a4w, a4x, ck2, YG, YH, ck3, ck4, a0, a4y int32
	var YI, a4z, bd, as, ze, a4A, YJ, a4B, YK, a4C, a4D, YL, ck5, a4E, YM, a4F int32
	var a4G, YN, YO, a4H, ck6, YP, h4, YQ, YR, YS, a4I, a4J, YT, a4K, zf, zg int32
	var a4L, ck7, YU, ck8, ck9, a4M, a4N, YV, YW, a4O, YX, a4P, a4Q, a4R, a4S, a4T int32
	var a4U, YY, YZ, a4V, Y0, Y1, a4W, cla, clb, clc, a4X, a4Y, cld, cle, Y2, a4Z int32
	var a40, a41, clf, a42, a43, Y3, Y4, a44, Y5, a45, a46, a47, a48, a49, a5a, Y6 int32
	var Y7, a5b, Y8, Y9, a5c, clg, h5, h6, h7, a5d, clh, h8, a5e, Za, a5f, cli int32
	var Zb, Zc, clj, a5g, zh, a5h, clk, Zd, ey, ez, eA, eB, di, eC, eD, eE int32
	var eF, f0, eG, eH, eI, eJ, eK, eL, cll, a5i, clm, zi, a5j, a5k, cln, eM int32
	var Ze, Zf, Zg, Zh, Zi, Zj, Zk, Zl, Zm, Zn, Zo, Zp, clo, Zq, a5l, bA int32
	var bB, bC, bD, a1, bE, bF, bG, bH, bI, bJ, bK, bL, clp, clq, clr, Zr int32
	var cls, clt, clu, a5m, clv, cA, clw, h9, clx, zj, cly, zk, clz, zl, clA, Zs int32
	var clB, T, zm, zn, zo, g, zp, Zt, J, f1, pu, Zu, clC, d, clD, Zv int32
	var a5n, a5o, clE, eN, Zw, clF, clG, clH, clI, eO, a5p, clJ, a5q, clK, clL, clM int32
	var a5r, clN, clO, clP, clQ, a5s, clR, clS, a5t, clT, Zx, Zy, zq, pv, a5u, a5v int32
	var clU, a5w, clV, a5x, clW, a5y, Zz, clX, clY, a5z, a5A, ZA, a5B, clZ, a5C, zr int32
	var a5D, a5E, zs, zt, a5F, cl0, a5G, cl1, zu, a5H, pw, a5I, cl2, a5J, cl3, zv int32
	var zw, a5K, cl4, a5L, cl5, ZB, a5M, a5N, cl6, a5O, cl7, eP, a5P, a5Q, cl8, cl9 int32
	var zx, a5R, cma, cmb, a5S, a5T, a5U, a5V, a5W, a5X, a5Y, a5Z, ia, a50, a51, a52 int32
	var a53, a54, ZC, a55, a56, cmc, cmd, cme, cmf, cmg, zy, cmh, a57, cmi, cmj, cmk int32
	var cml, cmm, cmn, cmo, cmp, cmq, cmr, cms, cmt, cmu, cmv, cmw, cmx, a58, ZD, zz int32
	var ib, cmy, a59, cmz, cmA, cmB, a6a, cmC, cmD, cmE, ZE, px, zA, cmF, ce, eQ int32
	var ZF, cmG, cB, ZG, cmH, cmI, ZH, cmJ, cmK, a6b, cmL, a6c, cmM, a6d, cmN, a6e int32
	var cmO, ZI, cmP, cmQ, cmR, cmS, dj, a6f, cmT, a6g, a6h, a6i, cmU, cmV, cmW, zB int32
	var cmX, a6j, a6k, a6l, cmY, a6m, cmZ, cm0, cm1, cm2, cm3, a6n, ZJ, zC, ic, cm4 int32
	var a6o, cm5, cm6, cm7, a6p, cm8, cm9, a6q, cna, ZK, a6r, cnb, cnc, cnd, a6s, cne int32
	var cnf, a6t, a6u, ZL, a6v, zD, a6w, cng, ZM, ZN, a6x, a6y, a6z, id, a6A, a6B int32
	var ZO, ZP, zE, ie, cnh, a6C, cni, cnj, cnk, a6D, cnl, cnm, ZQ, a6E, cnn, ZR int32
	var cno, cnp, ZS, a6F, cnq, cnr, cns, bt, ZT, a6G, zF, a6H, a6I, cnt, ZU, a6J int32
	var cnu, cnv, cnw, cnx, cny, cnz, cnA, cnB, a6K, cnC, cnD, cnE, a6L, cnF, cnG, cnH int32
	var ZV, cnI, cnJ, cnK, cnL, cnM, cnN, py, cnO, cnP, a6M, ZW, a6N, a6O, ZX, a6P int32
	var a6Q, ZY, a6R, cnQ, cnR, ZZ, a6S, a6T, a6U, a6V, a6W, ig, cnS, cnT, cnU, a6X int32
	var cnV, cnW, a6Y, cnX, cnY, a6Z, cnZ, cn0, a60, a61, a62, cn1, a63, U, cn2, cn3 int32
	var a64, a65, zG, cn4, a66, cn5, cn6, cn7, a67, cn8, cn9, a68, coa, a69, cob, coc int32
	var cod, coe, cof, a7a, cog, coh, Z0, coi, coj, cok, a7b, col, com, a7c, con, coo int32
	var pz, a7d, cop, coq, cor, cos, cot, pA, cou, zH, cov, a7e, cow, cox, a7f, coy int32
	var coz, a7g, a7h, Z1, Z2, coA, coB, coC, zI, Z3, coD, a7i, coE, a7j, coF, Z4 int32
	var coG, a7k, a7l, coH, a7m, coI, a7n, coJ, a7o, a7p, zJ, a7q, coK, a7r, a7s, a7t int32
	var ih, a7u, a7v, Z5, coL, a7w, a7x, coM, a7y, coN, coO, coP, a7z, coQ, coR, coS int32
	var a7A, coT, coU, coV, coW, a7B, coX, coY, coZ, co0, a7C, a7D, a7E, a7F, a7G, a7H int32
	var a7I, a7J, Z6, ii, a7K, a7L, co1, co2, Z7, a7M, co3, co4, Z8, a7N, co5, co6 int32
	var Z9, a7O, co7, co8, zK, a7P, a7Q, a7R, a7S, aaa, aab, a7T, a7U, co9, cpa, aac int32
	var a7V, zL, a7W, cpb, cpc, a7X, cpd, cpe, cpf, cpg, a7Y, cph, aad, cpi, cpj, a7Z int32
	var cpk, aae, a70, cpl, cpm, a71, cpn, a72, a73, cpo, a74, aaf, aag, cpp, zM, aah int32
	var zN, cC, a75, a76, a77, a78, aai, a79, a8a, a8b, a8c, cD, a8d, a8e, a8f, a8g int32
	var aaj, a8h, a8i, cpq, a8j, cpr, cps, aak, cpt, cpu, cpv, aal, a8k, cpw, pB, a8l int32
	var a8m, cpx, cpy, a8n, cpz, cpA, cpB, cpC, cpD, cpE, a8o, cpF, a8p, cpG, a8q, cpH int32
	var cpI, cpJ, a8r, cpK, t, a8s, zO, cpL, eR, a8t, cpM, aam, a8u, zP, cpN, cpO int32
	var cpP, cpQ, pC, cpR, cpS, a8v, a8w, a8x, a8y, a8z, a8A, a8B, cE, a8C, a8D, cpT int32
	var cpU, cpV, cpW, cpX, a8E, cpY, cpZ, cp0, cp1, cp2, cp3, cp4, cp5, cp6, cp7, cp8 int32
	var cp9, aan, a8F, a8G, a8H, a8I, aao, a8J, a8K, cqa, cqb, a8L, a8M, a8N, a8O, cqc int32
	var cqd, cqe, cqf, a8P, dk, ij, cqg, cqh, cqi, cqj, a8Q, cqk, a8R, cql, a8S, a8T int32
	var a8U, aap, cqm, cqn, cqo, a8V, cqp, a8W, cqq, aaq, a8X, cqr, cqs, cqt, a8Y, a8Z int32
	var a80, cqu, a81, cqv, cqw, cqx, cqy, cqz, a82, cqA, dl, a83, cqB, a84, cqC, a85 int32
	var cqD, cqE, cqF, cqG, cqH, cqI, a86, cqJ, cqK, cqL, cqM, cqN, cqO, cqP, a87, cqQ int32
	var a88, zQ, cqR, cqS, a89, aar, a9a, aas, a9b, aat, a9c, cqT, a9d, a9e, a9f, a9g int32
	var cF, cqU, eS, cqV, cqW, cqX, cqY, cqZ, cq0, cq1, a9h, cq2, cq3, zR, cq4, cq5 int32
	var ik, a9i, a9j, aau, zS, a9k, cq6, cq7, a9l, a9m, pD, il, a9n, cq8, a9o, zT int32
	var a9p, cq9, a9q, a9r, aav, a9s, cra, crb, crc, crd, a9t, zU, zV, aaw, a9u, cre int32
	var aax, aay, crf, crg, a9v, zW, aaz, crh, a9w, cri, zX, aaA, aaB, crj, crk, a9x int32
	var crl, crm, crn, cro, a9y, crp, crq, crr, pE, a9z, crs, zY, a9A, a9B, aaC, zZ int32
	var a9C, crt, cru, a9D, a9E, a9F, a9G, aaD, a9H, aaE, aaF, a9I, z0, crv, z1, aaG int32
	var crw, crx, cry, crz, crA, aaH, crB, aaI, crC, crD, a9J, pF, a9K, crE, crF, crG int32
	var z2, a9L, crH, a9M, crI, a9N, a9O, a9P, crJ, crK, pG, a9Q, crL, aaJ, crM, a9R int32
	var crN, crO, crP, crQ, a9S, crR, crS, crT, crU, crV, a9T, a9U, crW, crX, crY, z3 int32
	var crZ, a9V, aaK, a9W, aaL, a9X, aaM, a9Y, cr0, cr1, a9Z, a90, a91, cG, cr2, eT int32
	var cr3, cr4, cr5, cr6, cr7, cr8, cr9, a92, csa, a93, a94, a95, csb, csc, a96, csd int32
	var a97, aaN, a98, cse, csf, csg, csh, a99, csi, baa, csj, bab, csk, aaO, aaP, bac int32
	var a2, csl, csm, aaQ, csn, z4, bad, aaR, bae, baf, cso, aaS, csp, z5, bag, aaT int32
	var bah, bai, csq, aaU, csr, z6, baj, aaV, bak, bal, bam, ban, css, bao, bap, cst int32
	var csu, csv, im, z7, csw, csx, csy, csz, csA, z8, baq, z9, csB, aaW int32
	var bar, bas, bat, csC, bau, csD, csE, aaX, bav, Aa, baw, bax, aaY, bay, aaZ, csF int64
	var csG, csH, csI, aa0, csJ, baz, baA, aa1, baB, csK, baC, baD, aa2, baE, baF, baG int64
	var baH, csL, csM, csN, pH, csO, baI, baJ, Ab, baK, baL, baM, csP, csQ, csR, csS int64
	var aa3, baN, baO, Ac, baP, baQ, Ad, baR, baS, baT, csT, csU, csV, aa4, baU, aa5 int64
	var csW, aa6, baV, baW, baX, csX, csY, csZ, aa7, baY, aa8, aa9, cs0, cs1, cs2, baZ int64
	var ba0, ba1, cs3, cs4, cs5, pI, cs6, cs7, aba, ba2, Ae, ba3, ba4, ba5, abb, ba6 int64
	var ba7, Af, ba8, ba9, bba, cs8, cs9, cta, ctb, ctc, ctd, cte, ctf, ctg, cth, cti int64
	var ctj, ctk, ctl, ctm, ctn, bbb, cto, ctp, Ag, Ah, ctq, ctr, bbc, in, abc, Ai int64
	var cts, ctt, bbd, ctu, bbe, bbf, bbg, ctv, ctw, ctx, abd, bbh, bbi, cty, ctz, bbj int64
	var abe, Aj, ctA, abf, bbk, Ak, bbl, bbm, abg, ctB, ctC, ctD, ctE, ctF, ctG, abh int64
	var bbn, Al, ctH, ctI, ctJ, bbo, ctK, ctL, ctM, ctN, ctO, bbp, abi, Am, ctP, abj int64
	var bbq, An, bbr, bbs, abk, ctQ, ctR, bbt, ctS, bbu, ctT, ctU, bbv, Ao, bbw, bbx int64
	var bby, ctV, ctW, ctX, ctY, abl, bbz, Ap, ctZ, ct0, bbA, abm, Aq, ct1, abn, bbB int64
	var Ar, bbC, bbD, abo, ct2, ct3, ct4, ct5, ct6, ct7, abp, bbE, As, bbF, bbG, bbH int64
	var ct8, ct9, cua, bbI, cub, cuc, bbJ, abq, At, cud, abr, bbK, Au, bbL, bbM, abs int64
	var cue, cuf, cug, cuh, cui, cuj, abt, bbN, Av, abu, bbO, bbP, abv, bbQ, bbR, cuk int64
	var cul, bbS, abw, Aw, cum, abx, bbT, Ax, bbU, bbV, aby, cun, cuo, bbW, cup, bbX int64
	var cuq, cur, bbY, Ay, bbZ, bb0, bb1, cus, cut, cuu, cuv, abz, bb2, Az, cuw, cux int64
	var bb3, abA, AA, cuy, abB, bb4, AB, bb5, bb6, abC, cuz, cuA, cuB, cuC, cuD, cuE int64
	var abD, bb7, AC, pJ, cuF, io, cuG, cuH, cuI, bb8, abE, AD, cuJ, abF, bb9, AE int64
	var bca, bcb, abG, cuK, cuL, bcc, cuM, bcd, cuN, cuO, bce, AF, bcf, bcg, bch, cuP int64
	var cuQ, cuR, cuS, abH, bci, AG, cuT, cuU, bcj, abI, AH, cuV, abJ, bck, AI, bcl int64
	var bcm, abK, cuW, cuX, bcn, cuY, bco, cuZ, cu0, bcp, AJ, bcq, bcr, bcs, cu1, cu2 int64
	var cu3, cu4, abL, bct, AK, cu5, cu6, cu7, bcu, abM, AL, cu8, abN, bcv, AM, bcw int64
	var bcx, abO, cu9, cva, cvb, cvc, cvd, cve, abP, bcy, AN, cvf, cvg, bcz, abQ, AO int64
	var cvh, abR, bcA, AP, bcB, bcC, abS, cvi, cvj, cvk, cvl, cvm, cvn, abT, bcD, AQ int64
	var cvo, cvp, bcE, abU, AR, cvq, abV, bcF, AS, bcG, bcH, abW, cvr, cvs, bcI, cvt int64
	var bcJ, cvu, cvv, bcK, AT, bcL, bcM, bcN, cvw, cvx, cvy, cvz, abX, bcO, AU, cvA int64
	var cvB, bcP, abY, AV, cvC, abZ, bcQ, AW, bcR, bcS, ab0, cvD, cvE, cvF, cvG, cvH int64
	var cvI, ab1, bcT, AX, AY, bcU, bcV, AZ, A0, bcW, bcX, A1, cvJ, cvK, bcY, ab2 int64
	var A2, cvL, ab3, bcZ, A3, bc0, bc1, ab4, cvM, cvN, bc2, cvO, bc3, cvP, cvQ, bc4 int64
	var A4, bc5, bc6, bc7, cvR, cvS, cvT, cvU, ab5, bc8, A5, cvV, cvW, bc9, ab6, A6 int64
	var cvX, ab7, bda, A7, bdb, bdc, ab8, cvY, cvZ, cv0, cv1, cv2, cv3, ab9, bdd, A8 int64
	var cv4, cv5, bde, aca, A9, cv6, acb, bdf, Ba, bdg, bdh, acc, cv7, cv8, bdi, cv9 int64
	var bdj, cwa, cwb, bdk, Bb, bdl, bdm, bdn, cwc, cwd, cwe, cwf, acd, bdo, Bc, cwg int64
	var cwh, bdp, ace, Bd, cwi, acf, bdq, Be, bdr, bds, acg, cwj, cwk, cwl, cwm, cwn int64
	var cwo, ach, bdt, Bf, cwp, cwq, bdu, aci, Bg, cwr, acj, bdv, Bh, bdw, bdx, ack int64
	var cws, cwt, bdy, cwu, bdz, cwv, cww, bdA, Bi, bdB, bdC, bdD, cwx, cwy, cwz, cwA int64
	var acl, bdE, Bj, Bk, bdF, bdG, Bl, pK, pL, bdH, bdI, bdJ, bdK, bdL, bdM, Bm int64
	var bdN, acm, cwB, cwC, bdO, acn, Bn, cwD, aco, bdP, Bo, bdQ, bdR, acp, cwE, cwF int64
	var bdS, cwG, bdT, cwH, cwI, bdU, Bp, bdV, bdW, bdX, cwJ, cwK, cwL, cwM, acq, bdY int64
	var Bq, cwN, cwO, bdZ, acr, Br, cwP, acs, bd0, Bs, bd1, bd2, act, cwQ, cwR, cwS int64
	var cwT, cwU, cwV, acu, bd3, Bt, cwW, cwX, cwY, cwZ, cw0, cw1, cw2, bd4, acv, Bu int64
	var cw3, acw, bd5, Bv, bd6, bd7, acx, cw4, cw5, bd8, cw6, bd9, cw7, cw8, bea, Bw int64
	var beb, bec, bed, cw9, cxa, cxb, cxc, acy, bee, Bx, cxd, cxe, bef, acz, By, cxf int64
	var acA, beg, Bz, beh, bei, acB, cxg, cxh, cxi, cxj, cxk, cxl, acC, bej, BA, bek int64
	var cxm, cxn, cxo, cxp, cxq, cxr, cxs, cxt, cxu, cxv, bel, acD, BB, cxw, acE, bem int64
	var BC, ben, beo, acF, cxx, cxy, bep, cxz, beq, cxA, cxB, ber, BD, bes, bet, beu int64
	var cxC, cxD, cxE, cxF, acG, bev, BE, cxG, cxH, bew, acH, BF, cxI, acI, bex, BG int64
	var bey, bez, acJ, cxJ, cxK, cxL, cxM, cxN, cxO, acK, beA, BH, beB, cxP, cxQ, cxR int64
	var acL, acM, cxS, cxT, BI, BJ, cxU, pM, cxV, beC, cxW, cxX, cxY, acN, acO, cxZ int64
	var cx0, BK, BL, cx1, pN, cx2, beD, cx3, cx4, cx5, acP, acQ, cx6, cx7, BM, BN int64
	var cx8, pO, beE, cx9, cya, cyb, acR, acS, cyc, cyd, BO, BP, cye, pP, beF, cyf int64
	var cyg, cyh, acT, acU, cyi, cyj, BQ, BR, cyk, pQ, beG, cyl, cym, cyn, acV, acW int64
	var cyo, cyp, BS, BT, cyq, pR, cyr, cys, beH, acX, BU, cyt, acY, beI, BV, beJ int64
	var beK, acZ, cyu, cyv, beL, cyw, beM, cyx, cyy, beN, BW, beO, beP, beQ, cyz, cyA int64
	var cyB, cyC, ac0, beR, BX, cyD, cyE, beS, ac1, BY, cyF, ac2, beT, BZ, beU, beV int64
	var ac3, cyG, cyH, cyI, cyJ, cyK, cyL, ac4, beW, B0, cyM, cyN, cyO, cyP, cyQ, cyR int64
	var beX, ac5, B1, cyS, ac6, beY, B2, beZ, be0, ac7, cyT, cyU, cyV, cyW, cyX, cyY int64
	var ac8, be1, B3, cyZ, cy0, cy1, cy2, be2, cy3, cy4, be3, ac9, B4, cy5, ada, be4 int64
	var B5, be5, be6, adb, cy6, cy7, be7, cy8, be8, cy9, cza, be9, B6, bfa, bfb, bfc int64
	var czb, czc, czd, cze, adc, bfd, B7, B8, czf, czg, bfe, add, B9, czh, ade, bff int64
	var Ca, bfg, bfh, adf, czi, czj, bfi, czk, bfj, czl, czm, bfk, Cb, bfl, bfm, bfn int64
	var czn, czo, czp, czq, adg, bfo, Cc, czr, czs, bfp, adh, Cd, czt, adi, bfq, Ce int64
	var bfr, bfs, adj, czu, czv, czw, czx, czy, czz, adk, bft, Cf, czA, czB, bfu, adl int64
	var Cg, czC, adm, bfv, Ch, bfw, bfx, adn, czD, czE, czF, czG, czH, czI, ado, bfy int64
	var Ci, czJ, czK, bfz, adp, Cj, czL, adq, bfA, Ck, bfB, bfC, adr, czM, czN, bfD int64
	var czO, bfE, czP, czQ, bfF, Cl, bfG, bfH, bfI, czR, czS, czT, czU, ads, bfJ, Cm int64
	var czV, czW, bfK, adt, Cn, czX, adu, bfL, Co, bfM, bfN, adv, czY, czZ, cz0, cz1 int64
	var cz2, cz3, adw, bfO, Cp, cz4, cz5, bfP, adx, Cq, cz6, ady, bfQ, Cr, bfR, bfS int64
	var adz, cz7, cz8, bfT, cz9, bfU, cAa, cAb, bfV, Cs, bfW, bfX, bfY, cAc, cAd, cAe int64
	var cAf, adA, bfZ, Ct, cAg, cAh, bf0, adB, Cu, cAi, adC, bf1, Cv, bf2, bf3, adD int64
	var cAj, cAk, cAl, cAm, cAn, cAo, adE, bf4, Cw, cAp, cAq, bf5, adF, Cx, cAr, adG int64
	var bf6, Cy, bf7, bf8, adH, cAs, cAt, bf9, cAu, bga, cAv, cAw, bgb, Cz, bgc, bgd int64
	var bge, cAx, cAy, cAz, cAA, adI, bgf, CA, cAB, cAC, bgg, adJ, CB, cAD, adK, bgh int64
	var CC, bgi, bgj, adL, cAE, cAF, bgk, cAG, bgl, cAH, cAI, bgm, CD, bgn, bgo, bgp int64
	var cAJ, cAK, cAL, cAM, adM, bgq, CE, bgr, bgs, CF, cAN, CG, cAO, cAP, bgt, adN int64
	var CH, cAQ, adO, bgu, CI, bgv, bgw, adP, cAR, cAS, cAT, cAU, cAV, cAW, adQ, bgx int64
	var CJ, cAX, cAY, bgy, adR, CK, cAZ, adS, bgz, CL, bgA, bgB, adT, cA0, cA1, cA2 int64
	var cA3, cA4, cA5, adU, bgC, CM, cA6, cA7, bgD, adV, CN, cA8, adW, bgE, CO, bgF int64
	var bgG, adX, cA9, cBa, bgH, cBb, bgI, cBc, cBd, bgJ, CP, bgK, bgL, bgM, cBe, cBf int64
	var cBg, cBh, adY, bgN, CQ, cBi, cBj, bgO, adZ, CR, cBk, ad0, bgP, CS, bgQ, bgR int64
	var ad1, cBl, cBm, bgS, cBn, bgT, cBo, cBp, bgU, CT, bgV, bgW, bgX, cBq, cBr, cBs int64
	var cBt, ad2, bgY, CU, cBu, cBv, bgZ, ad3, CV, cBw, ad4, bg0, CW, bg1, bg2, ad5 int64
	var cBx, cBy, cBz, cBA, cBB, cBC, ad6, bg3, CX, cBD, cBE, bg4, ad7, CY, cBF, ad8 int64
	var bg5, CZ, bg6, bg7, ad9, cBG, cBH, bg8, cBI, bg9, cBJ, cBK, bha, C0, bhb, bhc int64
	var bhd, cBL, cBM, cBN, cBO, aea, bhe, C1, C2, cBP, cBQ, bhf, aeb, C3, cBR, aec int64
	var bhg, C4, bhh, bhi, aed, cBS, cBT, cBU, cBV, cBW, cBX, aee, bhj, C5, cBY, cBZ int64
	var bhk, aef, C6, cB0, aeg, bhl, C7, bhm, bhn, aeh, cB1, cB2, cB3, cB4, cB5, cB6 int64
	var aei, bho, C8, bhp, bhq, C9, bhr, bhs, Da, bht, bhu, Db, cB7, cB8, bhv, aej int64
	var Dc, cB9, aek, bhw, Dd, bhx, bhy, ael, cCa, cCb, bhz, cCc, bhA, cCd, cCe, bhB int64
	var De, bhC, bhD, bhE, cCf, cCg, cCh, cCi, aem, bhF, Df, cCj, cCk, bhG, aen, Dg int64
	var cCl, aeo, bhH, Dh, bhI, bhJ, aep, cCm, cCn, cCo, cCp, cCq, cCr, aeq, bhK, Di int64
	var cCs, cCt, bhL, pS, cCu, bhM, ip, cCv, bhN, cCw, cCx, bhO, aer, Dj, cCy, aes int64
	var bhP, Dk, bhQ, bhR, aet, cCz, cCA, bhS, cCB, bhT, cCC, cCD, bhU, Dl, bhV, bhW int64
	var bhX, cCE, cCF, cCG, cCH, aeu, bhY, Dm, cCI, bhZ, bh0, bh1, cCJ, cCK, cCL, cCM int64
	var cCN, cCO, bh2, aev, Dn, cCP, aew, bh3, Do, bh4, bh5, aex, cCQ, cCR, Dp, aey int64
	var aez, aeA, aeB, cCS, cCT, cCU, cCV, cCW, cCX, cCY, cCZ, pT, pU, Dq, Dr, cC0 int64
	var bh6, bh7, cC1, cC2, cC3, cC4, aeC, aeD, cC5, cC6, Ds, Dt, cC7, cC8, cC9, Du int64
	var cDa, eU, eV, aeE, aeF, cDb, cDc, aeG, bh8, bh9, Dv, bia, bib, pV, Dw, aeH int64
	var bic, bid, cDd, aeI, cDe, Dx, Dy, aeJ, bie, cDf, bif, pW, Dz, DA, pX, big int64
	var pY, DB, DC, pZ, bih, cDg, cDh, bii, bij, bik, DD, bil, bim, bin, bio, bip int64
	var aeK, biq, aeL, aeM, aeN, aeO, aeP, aeQ, aeR, DE, aeS, bir, bis, aeT, bit, aeU int64
	var aeV, biu, DF, p0, cDi, aeW, biv, biw, bix, DG, DH, biy, biz, DI, biA, biB int64
	var DJ, biC, biD, DK, biE, biF, biG, aeX, biH, biI, biJ, DL, biK, biL, DM, biM int64
	var biN, biO, DN, biP, biQ, DO, aeY, DP, aeZ, biR, ae0, biS, biT, biU, DQ, biV int64
	var biW, DR, biX, biY, p1, iq, cDj, biZ, bi0, ae1, bi1, bi2, DS, bi3, bi4, DT int64
	var cDk, cDl, cDm, cDn, cDo, cDp, cDq, cDr, cDs, cDt, cDu, cDv, cDw, cDx, cDy, cDz int64
	var cDA, cDB, cDC, cDD, DU, bi5, bi6, bi7, bi8, bi9, cDE, cDF, bja, bjb, bjc, bjd int64
	var ae2, bje, bjf, bjg, DV, bjh, bji, DW, bjj, bjk, bjl, DX, bjm, bjn, DY, ae3 int64
	var DZ, ae4, bjo, ae5, bjp, bjq, bjr, D0, bjs, bjt, D1, bju, ir, p2, cDG, bjv int64
	var bjw, bjx, cDH, cDI, bjy, bjz, cDJ, cDK, cDL, cDM, cDN, cDO, cDP, cDQ, ae6, bjA int64
	var bjB, cDR, bjC, D2, ae7, bjD, bjE, cDS, cDT, cDU, cDV, cDW, cDX, cDY, cDZ, ae8 int64
	var bjF, bjG, cD0, bjH, bjI, bjJ, cD1, cD2, bjK, bjL, bjM, D3, bjN, bjO, bjP, bjQ int64
	var bjR, bjS, D4, bjT, bjU, ae9, cD3, cD4, cD5, cD6, cD7, cD8, cD9, cEa, cEb, cEc int64
	var cEd, cEe, cEf, cEg, cEh, cEi, cEj, cEk, cEl, cEm, cEn, cEo, cEp, cEq, cEr, cEs int64
	var cEt, cEu, cEv, cEw, cEx, cEy, cEz, cEA, cEB, cEC, cED, cEE, cEF, cEG, cEH, cEI int64
	var cEJ, cEK, cEL, cEM, cEN, cEO, cEP, cEQ, cER, cES, cET, cEU, cEV, cEW, cEX, cEY int64
	var cEZ, cE0, cE1, cE2, cE3, cE4, cE5, cE6, bjV, bjW, cE7, cE8, bjX, cE9, cFa, cFb int64
	var cFc, cFd, cFe, cFf, cFg, cFh, bjY, cFi, cFj, bjZ, bj0, bj1, bj2, cFk, cFl, cFm int64
	var cFn, cFo, cFp, cFq, cFr, cFs, cFt, bj3, bj4, bj5, bj6, D5, bj7, bj8, D6, cFu int64
	var afa, cFv, bj9, bka, bkb, D7, bkc, bkd, bke, cFw, bkf, bkg, bkh, cFx, bki, bkj int64
	var bkk, cFy, bkl, bkm, bkn int64
	var afb, bko, bkp, cFz, bkq, cFA, cFB, afc, afd, afe, bkr, bks, p3, bkt, cFC, bku float64
	var bkv, bkw, D8, bkx, cFD, cFE, bky, cFF, bkz, bkA, bkB, bkC, bkD, bkE, aff, bkF float64
	var bkG, cFG, bkH, bkI, D9, afg, afh, bkJ, bkK, afi, cFH, cFI, afj, afk, afl, bkL float64
	var bkM, p4, afm, afn, afo, bkN, bkO, afp, afq, p5, cFJ, afr, cFK, afs, aft, bkP float64
	var afu, afv, cFL, bkQ, bkR, bkS, bkT, afw, bkU, bkV, cFM, cFN, bkW, afx, bkX, afy float64
	var bkY, afz, afA, bkZ, afB, afC, bk0, cFO, bk1, afD, bk2, bk3, afE, afF, bk4, bk5 float64
	var afG, afH float64
	var bk6 float32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = blo, blp, blq, blw, blW, bl3, bmq, bmx, bmH, bmI, bm9, bna, bnb, bni, boo, bop
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = boU, boX, bo7, bpa, bph, bpl, bpt, bpu, bpH, bpI, bpJ, bpN, bp3, bqc, bqy, bqB
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bqG, bqI, bqP, bqQ, bqR, bqT, bqU, bqV, bqW, bqY, bqZ, bq9, bru, bry, brS, br6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bsn, bsq, bsO, bs6, bto, bts, btx, btG, btJ, btN, btP, bt1, buf, bug, buh, bui
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = buj, buk, buo, bup, buq, bur, bus, but, buI, buK, buL, buM, buN, buO, buP, buV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bu3, bu5, bu6, bu7, bu8, bu9, bva, bvd, bvh, bvp, bvq, bvu, bvE, bvJ, bvL, bv6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bv7, bv8, bwg, bwy, bwC, bwP, bw1, bxj, bxn, bxF, bxW, byW, by4, by5, by9, bzh
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bzl, bzo, bzw, bzO, bzS, bzX, bz6, bAa, bAe, bAm, bAn, bAo, bAp, bAq, bAK, bAL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bAO, bAZ, bBf, bBG, bBN, bBO, bBS, bB1, bB9, bCa, bCe, bCt, bCL, bCP, bC2, bDk
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bDo, bDt, bDC, bDG, bDN, bDO, bDS, bD5, bEn, bEr, bEw, bEM, bEN, bET, bEU, bFa
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bFb, bFE, bFF, bFL, bFM, bF2, bF3, bGq, bGu, bGB, bGC, bGG, bGT, bHb, bHf, bHk
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bHO, bHQ, bHU, bH2, bH3, bH7, bIm, bIE, bII, bIN, bIW, bI0, bI8, bI9, bJd, bJl
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bJP, bJY, bKk, bKt, bLg, bLx, bLB, bLJ, bLK, bLO, bL3, bMl, bMp, bMu, bNa, bNf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bNg, bNn, bNo, bNq, bNG, bNR, bOf, bOo, bOx, bOy, bOz, bOA, bOI, bOT, bOZ, bO4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bPa, bPd, bPp, bPr, bPt, bPv, bPx, bPz, bPB, bPD, bPF, bPH, bPJ, bPL, bPN, bPP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bPR, bPT, bQg, bQh, bQi, bQk, bQt, bQC, bQD, bQE, bQF, bQJ, bQR, bQS, bQW, bQ9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bRr, bRv, bRT, bR1, bR2, bR6, bSo, bSG, bSK, bSP, bST, bSZ, bTA, bTZ, bUy, bUz
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bUX, bU5, bU8, bVg, bVm, bVu, bVv, bVz, bVL, bVO, bVZ, bWh, bWl, bWL, bWP, bW3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bXl, bXp, bXK, bXS, bXT, bXX, bX4, bYb, bYt, bYC, bYK, bYR, bY6, bZe, bZf, bZj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bZp, bZB, bZT, bZX, b0c, b0r, b0J, b0N, b08, b1q, b1r, b1w, b1C, b1J, b1K, b1O
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b11, b2j, b2n, b2F, b2G, b2P, b2Q, b2V, b2Z, b27, b28, b3c, b3r, b3J, b3N, b3T
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b3Z, b4a, b4b, b4c, b4d, b4w, b4F, b4O, b4P, b4Q, b4R, b4V, b43, b44, b48, b5h
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b5p, b5q, b5u, b5B, b5L, b5N, b5O, b5Y, b52, b6d, b6z, b6D, b6L, b63, b67, b7j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b7B, b7F, b8v, b8A, b8D, b8F, b8N, b8S, b8V, b8X, b84, b88, b9f, b9g, b9k, b9t
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b9B, b9C, b9G, caq, caI, caM, caR, ca2, ca6, cbe, cbf, cbj, cbq, cbx, cbA, cbL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cb3, cb7, ccm, ccE, ccI, ccU, cc3, cdb, cdf, cdn, cdo, cds, cdF, cdX, cd1, cey
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ceC, ceS, ce8, ce9, cfg, cfh, cfG, cf7, cgn, cgo, cgF, cgN, cgO, cgS, chg, chr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = chu, chS, ch1, ciw, cix, ciy, ciz, ciA, ciP, ci9, cjd, cje, cjN, cj5, cj6, cj7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ckq, cks, ckt, cku, ckM, ckN, ckO, clo, cls, clE, clX, clY, cl0, cl1, cl4, cl5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cmb, cmr, cmt, cmH, cmJ, cmO, cmT, cnv, cnA, cnE, cnP, cnT, cn1, co0, cpb, cpF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cpS, cpU, cqc, cqs, cqS, cq2, cq5, crb, crl, crm, crn, cro, crp, crq, crr, crs
	_, _, _, _, _, _, _, _ = crC, crN, crO, crQ, crZ, csa, csj, css
	afI = 0
	bk7 = m.G0
	aP = bk7 - 96
	m.G0 = aP
	afJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	afK = *(*int32)(unsafe.Add(a, uint32(afJ)+68))
	bk8 = m.G1
	afL = *(*int32)(unsafe.Add(a, uint32(bk8+172)))
	if afK == afL {
		goto ma
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612407
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.StepsLeft = b - 1
	Fn10874(m, aaW, 45)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	csB = m.G1
	*(*int32)(unsafe.Add(a, uint32(csB+40))) = z9
	goto r
k:
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
c:
	baq = 0
	m.StepsLeft = b - 1
	Fn10874(m, baq, baq)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597746
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	Fn10874(m, z8, 3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8592572
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
mb:
	csA = m.G1
	*(*int32)(unsafe.Add(a, uint32(csA+40))) = a96
	goto r
mc:
	csz = m.G1
	*(*int32)(unsafe.Add(a, uint32(csz+40))) = a95
	goto k
an:
	csw = *(*int32)(unsafe.Add(a, uint32(im)+3260))
	if csw != 0 {
		goto fq
	}
	csx = int32(*(*uint8)(unsafe.Add(a, uint32(im)+3248)))
	if csx == 0 {
		goto fq
	}
	csy = 0
	*(*uint8)(unsafe.Add(a, uint32(im)+3248)) = uint8(csy)
fq:
	m.G0 = z7 + 96
	m.StepsLeft = b
	return
s:
	if zo != 8 {
		goto ao
	}
	pE = *(*int32)(unsafe.Add(a, uint32(T)))
	a9z = pE + 832
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = a9z
	crs = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(pE)+4020)), base.Ui32(int32(1))))
	zY = *(*int32)(unsafe.Add(a, uint32(pE)+940))
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = zY
	a9A = *(*int32)(unsafe.Add(a, uint32(pE)+944))
	a9B = a9A << 2
	aaC = zY + a9B
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = aaC
	if a9A == 0 {
		aaD = zY
		goto fr
	}
	zZ = zY
	a9C = a9B
md:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	crt = *(*int32)(unsafe.Add(a, uint32(zZ)))
	cru = int32(*(*uint8)(unsafe.Add(a, uint32(crt)+16)))
	if cru != 1 {
		aaD = zZ
		goto fr
	}
	a9D = 4
	a9E = zZ + a9D
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = a9E
	a9F = a9C - a9D
	if a9F != 0 {
		zZ = a9E
		a9C = a9F
		goto md
	}
	a9G = 0
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = a9G
	*(*uint8)(unsafe.Add(a, uint32(J)+68)) = uint8(a9G)
be:
	*(*int32)(unsafe.Add(a, uint32(J)+92)) = a9z
	crC = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(pE)+4020)), base.Ui32(int32(1))))
	crD = int32(*(*uint8)(unsafe.Add(a, uint32(J)+88)))
	if crD == 0 {
		goto me
	}
	a9J = 0
	pF = a9J
	a9K = a9J
mf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	crE = int32(*(*uint8)(unsafe.Add(a, uint32(J)+84)))
	if crE != 0 {
		goto mg
	}
	goto e
ap:
	a9y = 1
	crp = 0
	crq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ik))), base.Ui32(a9y)))
	crr = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ik))), base.Ui32(a9y)))
	goto s
aq:
	cro = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ik))), base.Ui32(int32(1))))
	goto ap
mh:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8615565
	base.Wasm_trap_unreachable()
	for {
	}
ma:
	bk9 = *(*int32)(unsafe.Add(a, uint32(afL)+112))
	bla = *(*int32)(unsafe.Add(a, uint32(bk9)+968))
	if bla != 0 {
		goto mh
	}
	blb = *(*int32)(unsafe.Add(a, uint32(afK)+160))
	if blb != 0 {
		im = l0
		z7 = aP
		goto an
	}
	blc = int32(*(*uint8)(unsafe.Add(a, uint32(afJ)+uint32(_consts[1]))))
	if blc == 1 {
		goto mi
	}
mj:
	blf = *(*int32)(unsafe.Add(a, _consts[2]))
	if blf == 0 {
		goto C
	}
	blg = *(*int32)(unsafe.Add(a, _consts[3]))
	if blg == 0 {
		goto C
	}
	blh = *(*int32)(unsafe.Add(a, _consts[4]))
	if blh == 0 {
		goto C
	}
	afM = *(*int32)(unsafe.Add(a, _consts[5]))
	if afM == 0 {
		goto C
	}
	bli = *(*int32)(unsafe.Add(a, _consts[6]))
	blj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bli)))))
	if blj < 3 {
		goto C
	}
	switch l3 {
	case 0:
		afN = 8558707
		goto fs
	case 1:
		goto mk
	case 2:
		goto ml
	case 3:
		goto mm
	case 4:
		goto mn
	case 5:
		goto mo
	case 6:
		goto mp
	case 7:
		goto mq
	case 8:
		goto mr
	case 9:
		goto ms
	case 10:
		goto mt
	case 11:
		goto mu
	case 12:
		goto mv
	case 13:
		goto mw
	case 14:
		goto mx
	case 15:
		goto my
	case 16:
		goto mz
	case 17:
		goto mA
	case 18:
		goto mB
	case 19:
		goto mC
	case 20:
		goto mD
	case 21:
		goto mE
	case 22:
		goto mF
	case 23:
		goto mG
	case 24:
		goto mH
	case 25:
		goto mI
	case 26:
		goto mJ
	case 27:
		goto mK
	case 28:
		goto mL
	case 29:
		goto mM
	case 30:
		goto mN
	case 31:
		goto mO
	case 32:
		goto mP
	case 33:
		goto mQ
	case 34:
		goto mR
	case 35:
		goto mS
	case 36:
		goto mT
	case 37:
		goto mU
	case 38:
		goto mV
	case 39:
		goto mW
	case 40:
		goto mX
	case 41:
		goto mY
	case 42:
		goto mZ
	case 43:
		goto m0
	case 44:
		goto m1
	case 45:
		goto m2
	case 46:
		goto m3
	case 47:
		goto m4
	case 48:
		goto m5
	case 49:
		goto m6
	case 50:
		goto m7
	case 51:
		goto m8
	case 52:
		goto m9
	case 53:
		goto na
	case 54:
		goto nb
	case 55:
		goto nc
	case 56:
		goto nd
	case 57:
		goto ne
	default:
	case 90:
		goto nf
	case 91:
		goto ng
	case 92:
		goto nh
	case 93:
		goto ni
	case 94:
		goto nj
	case 95:
		goto nk
	case 96:
		goto nl
	case 97:
		goto nm
	case 98:
		goto nn
	case 99:
		goto no
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8592603
	base.Wasm_trap_unreachable()
	for {
	}
mi:
	bld = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3248)))
	if bld == 0 {
		goto e
	}
	ble = *(*int32)(unsafe.Add(a, uint32(l0)+3244))
	if ble != 2 {
		im = l0
		z7 = aP
		goto an
	}
	goto mj
C:
	bll = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3248)))
	if bll == 0 {
		goto e
	}
	blm = *(*int32)(unsafe.Add(a, uint32(l0)))
	Ea = *(*int32)(unsafe.Add(a, uint32(blm)+68))
	afP = *(*int32)(unsafe.Add(a, uint32(Ea)+84))
	if afP == 0 {
		Eb = afI
		goto ft
	}
	bln = int32(*(*uint8)(unsafe.Add(a, uint32(afP)+16)))
	if bln != 1 {
		Eb = afI
		goto ft
	}
	*(*int64)(unsafe.Add(a, uint32(Ea)+84)) = 0
	Eb = 1
ft:
	afQ = 1
	blo = 3188
	blp = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(afQ)))
	blq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(afQ)))
	blr = *(*int32)(unsafe.Add(a, uint32(l0)+3260))
	if blr != 0 {
		goto bf
	}
	bls = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2776)))
	if bls&1 == 0 {
		goto bf
	}
	Ec = aP + 56
	blt = m.G0
	p6 = blt - 16
	m.G0 = p6
	blu = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	afR = Fn918(m, blu, 1, p6+8)
	a = m.M
	b = m.StepsLeft
	if afR != 0 {
		goto np
	}
	*(*int32)(unsafe.Add(a, uint32(Ec)+12)) = 0
	bar = *(*int64)(unsafe.Add(a, uint32(p6)+8))
	bas = 1000000000
	bat = base.I64_div_u_s(bar, bas)
	*(*int64)(unsafe.Add(a, uint32(Ec))) = bat
	csC = bar - bat*bas
	*(*uint32)(unsafe.Add(a, uint32(Ec)+8)) = uint32(csC)
nq:
	m.G0 = p6 + 16
	bau = 9223372036854775807
	csD = int64(*(*int32)(unsafe.Add(a, uint32(aP)+64)))
	csE = *(*int64)(unsafe.Add(a, uint32(aP)+56))
	aaX = csD + csE*1000000000
	bav = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	Aa = aaX - bav
	if uint64(bau) <= uint64(Aa) {
		goto nr
	}
	baw = Aa
ns:
	if 0 < Aa {
		goto nt
	}
	bax = Aa
nu:
	if uint64(bav) < uint64(aaX) {
		goto nv
	}
	aaY = bax
nw:
	bay = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if aaY <= bay {
		goto bf
	}
	blw = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
	afS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if afS != 0 {
		goto nx
	}
ny:
	blW = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))) = aaX
bf:
	c = l0
	aw = l1
	ak = l2
	af = l3
	aE = aP
	aF = Ea
	aG = Eb
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af8 = 0
	blX = m.G0
	l = blX - 176
	m.G0 = l
	blY = *(*int32)(unsafe.Add(a, uint32(c)+3260))
	af9 = 25954296
	*(*int32)(unsafe.Add(a, uint32(l)+144)) = af9
	aga = l + 140
	*(*int32)(unsafe.Add(a, uint32(l)+128)) = aga
	*(*int64)(unsafe.Add(a, uint32(l)+132)) = 4294967296
	m.StepsLeft = b - 1
	agb = Fn1044(m, af9)
	a = m.M
	b = m.StepsLeft
	if agb == af8 {
		goto nz
	}
	bmF = m.G1
	*(*int32)(unsafe.Add(a, uint32(bmF+40))) = agb
	goto k
a:
	afO = *(*int32)(unsafe.Add(a, uint32(l0)+3260))
	if 9 <= uint32(afO) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+48)) = y
	blk = *(*int32)(unsafe.Add(a, uint32(afO<<2)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(aP)+52)) = blk
	m.StepsLeft = b - 1
	Fn2034(m, 25927184, afM, 3, 8451882, aP+48)
	a = m.M
	b = m.StepsLeft
	goto C
fs:
	y = afN
	goto a
mk:
	afN = 8551017
	goto fs
no:
	y = 8554448
	goto a
nn:
	y = 8573525
	goto a
nm:
	y = 8573890
	goto a
nl:
	y = 8574451
	goto a
nk:
	y = 8574536
	goto a
nj:
	y = 8574929
	goto a
ni:
	y = 8575021
	goto a
nh:
	y = 8576659
	goto a
ng:
	y = 8577080
	goto a
nf:
	y = 8578319
	goto a
ne:
	y = 8571456
	goto a
nd:
	y = 8547444
	goto a
nc:
	y = 8550595
	goto a
nb:
	y = 8556769
	goto a
na:
	y = 8554054
	goto a
m9:
	y = 8561813
	goto a
m8:
	y = 8577090
	goto a
m7:
	y = 8572254
	goto a
m6:
	y = 8550688
	goto a
m5:
	y = 8578329
	goto a
m4:
	y = 8572094
	goto a
m3:
	y = 8550714
	goto a
m2:
	y = 8571628
	goto a
m1:
	y = 8547434
	goto a
m0:
	y = 8556755
	goto a
mZ:
	y = 8554073
	goto a
mY:
	y = 8540642
	goto a
mX:
	y = 8567414
	goto a
mW:
	y = 8576669
	goto a
mV:
	y = 8568598
	goto a
mU:
	y = 8571387
	goto a
mT:
	y = 8571263
	goto a
mS:
	y = 8563541
	goto a
mR:
	y = 8547418
	goto a
mQ:
	y = 8547401
	goto a
mP:
	y = 8546990
	goto a
mO:
	y = 8575031
	goto a
mN:
	y = 8551271
	goto a
mM:
	y = 8567152
	goto a
mL:
	y = 8551299
	goto a
mK:
	y = 8551434
	goto a
mJ:
	y = 8560556
	goto a
mI:
	y = 8572075
	goto a
mH:
	y = 8572051
	goto a
mG:
	y = 8540498
	goto a
mF:
	y = 8551476
	goto a
mE:
	y = 8551254
	goto a
mD:
	y = 8551382
	goto a
mC:
	y = 8551458
	goto a
mB:
	y = 8551494
	goto a
mA:
	y = 8551359
	goto a
mz:
	y = 8572006
	goto a
my:
	y = 8571246
	goto a
mx:
	y = 8554846
	goto a
mw:
	y = 8544895
	goto a
mv:
	y = 8551324
	goto a
mu:
	y = 8540580
	goto a
mt:
	y = 8540594
	goto a
ms:
	y = 8545171
	goto a
mr:
	y = 8569575
	goto a
mq:
	y = 8572085
	goto a
mp:
	y = 8551023
	goto a
mo:
	y = 8571636
	goto a
mn:
	y = 8559442
	goto a
mm:
	y = 8569528
	goto a
ml:
	y = 8564671
	goto a
np:
	blv = m.G1
	*(*int32)(unsafe.Add(a, uint32(blv+40))) = afR
	goto nq
nr:
	baw = bau
	goto ns
nt:
	bax = int64(-9223372036854775807 - 1)
	goto nu
nv:
	aaY = baw
	goto nw
nx:
	blx = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	afT = l0 + 2832
	ae = l0 + 2672
	aaZ = aaY - bay
	afU = afS << 2
	p7 = blx
nA:
	q++
	if q&1023 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p7)))
	bly = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bu)+32))))
	blz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bu)+20))))
	blA = *(*int32)(unsafe.Add(a, uint32(bu)+160))
	afV = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+153)) = afV
	*(*int32)(unsafe.Add(a, uint32(bu)+156)) = afV
	blB = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+152)))
	blC = 1
	*(*uint8)(unsafe.Add(a, uint32(bu)+152)) = uint8(blC)
	if aaZ == 9223372036854775807 {
		afb = math.Float64frombits(uint64(0x7ff0000000000000))
		goto fu
	}
	if aaZ == int64(-9223372036854775807-1) {
		afb = math.Float64frombits(uint64(0xfff0000000000000))
		goto fu
	}
	afb = base.F64_mul(base.F64_div(base.F64_convert_i64_s(aaZ), float64(1e+09)), float64(1.048576e+06))
fu:
	bko = base.F64_div(base.F64_convert_i32_u(bly+blz-blA), afb)
	bkp = float64(0.5)
	cFz = *(*float64)(unsafe.Add(a, uint32(bu)+144))
	if blB != 0 {
		goto nB
	}
	bkq = bko
nC:
	*(*float64)(unsafe.Add(a, uint32(bu)+144)) = bkq
	afW = 0
	blD = 32
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bu)+32)), uint32(afW))
	blE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bu)+20))))
	*(*int32)(unsafe.Add(a, uint32(bu)+160)) = blE
	dm = *(*int32)(unsafe.Add(a, uint32(p7)))
	f2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dm)+28))))
	csF = *(*int64)(unsafe.Add(a, uint32(dm)+152))
	*(*int64)(unsafe.Add(a, uint32(aP)+40)) = csF
	csG = *(*int64)(unsafe.Add(a, uint32(dm)+144))
	*(*int64)(unsafe.Add(a, uint32(aP)+32)) = csG
	csH = *(*int64)(unsafe.Add(a, uint32(dm)+120))
	*(*int64)(unsafe.Add(a, uint32(aP)+16)) = csH
	csI = *(*int64)(unsafe.Add(a, uint32(dm)+128))
	*(*int64)(unsafe.Add(a, uint32(aP)+24)) = csI
	p8 = dm + 36
	afX = aP + blD
	afY = aP + 16
	blF = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+104)))
	if blF == afW {
		goto nD
	}
	bkw = base.F64_convert_i32_u(f2)
	D8 = base.F64_mul(bkw, float64(9.5367431640625e-07))
	bkx = base.F64_mul(D8, float64(3))
	cFD = *(*float64)(unsafe.Add(a, uint32(ae)+112))
	cFE = *(*float64)(unsafe.Add(a, uint32(afX)))
	blL = int32(*(*uint8)(unsafe.Add(a, uint32(afX)+8)))
	if blL != 0 {
		goto nE
	}
	bky = float64(0)
nF:
	cFF = *(*float64)(unsafe.Add(a, uint32(afY)))
	blM = int32(*(*uint8)(unsafe.Add(a, uint32(afY)+8)))
	if blM != 0 {
		goto nG
	}
	bkz = float64(200)
nH:
	bkA = base.F64_mul(cFD, base.F64_sqrt(base.F64_mul(base.F64_add(D8, float64(5)), base.F64_div(bky, bkz))))
	if base.F64_lt(bkx, bkA) != 0 {
		goto nI
	}
	bkB = bkA
nJ:
	bkC = base.F64_add(D8, bkB)
	bkD = base.F64_add(D8, float64(3))
	bkE = float64(10)
	if base.F64_gt(bkD, bkE) != 0 {
		goto nK
	}
	aff = bkE
nL:
	if base.F64_lt(aff, bkC) != 0 {
		goto nM
	}
	bkF = aff
nN:
	bkG = base.F64_mul(bkF, float64(1.048576e+06))
	blN = *(*int32)(unsafe.Add(a, uint32(ae)))
	cFG = *(*float64)(unsafe.Add(a, uint32(ae)+32))
	bkH = base.F64_div(base.F64_convert_i32_u(blN), cFG)
	if base.F64_lt(bkG, bkH) != 0 {
		goto nO
	}
	bkI = bkH
nP:
	D9 = bkw
	aa0 = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bkI))
nQ:
	af1 = base.I32_wrap_i64(aa0)
	*(*int32)(unsafe.Add(a, uint32(p8))) = af1
	csJ = int64(*(*uint32)(unsafe.Add(a, uint32(ae)+8)))
	baz = aa0 + csJ
	afg = *(*float64)(unsafe.Add(a, uint32(ae)+24))
	blO = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	afh = base.F64_convert_i32_u(blO)
	if base.F64_lt(D9, afh) != 0 {
		afi = afg
		goto fv
	}
	bkJ = *(*float64)(unsafe.Add(a, uint32(ae)+32))
	blP = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	bkK = base.F64_convert_i32_u(blP)
	if base.F64_lt(D9, bkK) == 0 {
		afi = bkJ
		goto fv
	}
	afi = base.F64_add(afg, base.F64_mul(base.F64_sub(bkJ, afg), base.F64_div(base.F64_sub(D9, afh), base.F64_sub(bkK, afh))))
fv:
	baA = base.I64_trunc_sat_f64_u(base.F64_mul(afi, base.F64_convert_i32_u(af1)))
	if uint64(baA) < uint64(baz) {
		goto nR
	}
	aa1 = baA
nS:
	if 4294967295 <= uint64(aa1) {
		goto nT
	}
	baB = aa1
nU:
	Ed = base.I32_wrap_i64(baB)
	*(*int32)(unsafe.Add(a, uint32(p8)+4)) = Ed
	af2 = *(*int32)(unsafe.Add(a, uint32(p8)+8))
	if base.B2i32(af2 == -1)|base.B2i32(uint32(af2) <= uint32(Ed)) == 0 {
		goto nV
	}
nW:
	p9 = dm + 60
	is = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dm)+56))))
	if uint32(is) <= 1048575 {
		goto nX
	}
	blQ = 0
	blR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(afT)))))
	if blR == blQ {
		goto nY
	}
	afj = *(*float64)(unsafe.Add(a, uint32(ae)+56))
	afk = base.F64_convert_i32_u(is)
	blS = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	afl = base.F64_convert_i32_u(blS)
	if base.F64_lt(afk, afl) != 0 {
		p4 = afj
		goto ar
	}
	bkL = *(*float64)(unsafe.Add(a, uint32(ae)+64))
	blT = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	bkM = base.F64_convert_i32_u(blT)
	if base.F64_lt(afk, bkM) == 0 {
		p4 = bkL
		goto ar
	}
	p4 = base.F64_add(afj, base.F64_mul(base.F64_sub(bkL, afj), base.F64_div(base.F64_sub(afk, afl), base.F64_sub(bkM, afl))))
ar:
	af3 = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if uint32(af3) < uint32(is) {
		goto nZ
	}
	af4 = af3
n0:
	Ee = base.I32_trunc_sat_f64_u(base.F64_mul(p4, base.F64_convert_i32_u(af4)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = Ee
	csK = int64(*(*uint32)(unsafe.Add(a, uint32(ae)+8)))
	baC = csK + base.I64_extend_i32_u(Ee)
	afm = *(*float64)(unsafe.Add(a, uint32(ae)+24))
	afn = base.F64_convert_i32_u(is)
	blU = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	afo = base.F64_convert_i32_u(blU)
	if base.F64_lt(afn, afo) != 0 {
		afp = afm
		goto fw
	}
	bkN = *(*float64)(unsafe.Add(a, uint32(ae)+32))
	blV = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	bkO = base.F64_convert_i32_u(blV)
	if base.F64_lt(afn, bkO) == 0 {
		afp = bkN
		goto fw
	}
	afp = base.F64_add(afm, base.F64_mul(base.F64_sub(bkN, afm), base.F64_div(base.F64_sub(afn, afo), base.F64_sub(bkO, afo))))
fw:
	baD = base.I64_trunc_sat_f64_u(base.F64_mul(afp, base.F64_convert_i32_u(Ee)))
	if uint64(baD) < uint64(baC) {
		goto n1
	}
	aa2 = baD
n2:
	if 4294967295 <= uint64(aa2) {
		goto n3
	}
	baE = aa2
n4:
	Ef = base.I32_wrap_i64(baE)
	*(*int32)(unsafe.Add(a, uint32(p9)+4)) = Ef
	af5 = *(*int32)(unsafe.Add(a, uint32(p9)+8))
	if base.B2i32(af5 == -1)|base.B2i32(uint32(af5) <= uint32(Ef)) == 0 {
		goto n5
	}
n6:
	af6 = 4
	af7 = afU - af6
	if af7 != 0 {
		afU = af7
		p7 = p7 + af6
		goto nA
	}
	goto ny
nB:
	bkq = base.F64_add(base.F64_mul(bko, bkp), base.F64_mul(cFz, bkp))
	goto nC
nD:
	if uint32(f2) <= 1048575 {
		goto n7
	}
	blG = 0
	blH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(afT)))))
	if blH == blG {
		goto n8
	}
	afc = *(*float64)(unsafe.Add(a, uint32(ae)+56))
	afd = base.F64_convert_i32_u(f2)
	blI = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	afe = base.F64_convert_i32_u(blI)
	if base.F64_lt(afd, afe) != 0 {
		p3 = afc
		goto as
	}
	bkr = *(*float64)(unsafe.Add(a, uint32(ae)+64))
	blJ = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	bks = base.F64_convert_i32_u(blJ)
	if base.F64_lt(afd, bks) == 0 {
		p3 = bkr
		goto as
	}
	p3 = base.F64_add(afc, base.F64_mul(base.F64_sub(bkr, afc), base.F64_div(base.F64_sub(afd, afe), base.F64_sub(bks, afe))))
as:
	afZ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if uint32(afZ) < uint32(f2) {
		goto n9
	}
	af0 = afZ
oa:
	bkt = base.F64_mul(p3, base.F64_convert_i32_u(af0))
	blK = *(*int32)(unsafe.Add(a, uint32(ae)))
	cFC = *(*float64)(unsafe.Add(a, uint32(ae)+32))
	bku = base.F64_div(base.F64_convert_i32_u(blK), cFC)
	if base.F64_gt(bku, bkt) != 0 {
		goto ob
	}
	bkv = bku
oc:
	D9 = base.F64_convert_i32_u(f2)
	aa0 = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bkv))
	goto nQ
n7:
	cFA = *(*float64)(unsafe.Add(a, uint32(ae)+48))
	p3 = cFA
	goto as
n8:
	cFB = *(*float64)(unsafe.Add(a, uint32(ae)+48))
	p3 = cFB
	goto as
n9:
	af0 = f2
	goto oa
ob:
	bkv = bkt
	goto oc
nE:
	bky = cFE
	goto nF
nG:
	bkz = cFF
	goto nH
nI:
	bkB = bkx
	goto nJ
nK:
	aff = bkD
	goto nL
nM:
	bkF = bkC
	goto nN
nO:
	bkI = bkG
	goto nP
nR:
	aa1 = baz
	goto nS
nT:
	baB = 4294967295
	goto nU
nV:
	*(*int32)(unsafe.Add(a, uint32(p8)+8)) = Ed
	goto nW
nX:
	cFH = *(*float64)(unsafe.Add(a, uint32(ae)+48))
	p4 = cFH
	goto ar
nY:
	cFI = *(*float64)(unsafe.Add(a, uint32(ae)+48))
	p4 = cFI
	goto ar
nZ:
	af4 = is
	goto n0
n1:
	aa2 = baC
	goto n2
n3:
	baE = 4294967295
	goto n4
n5:
	*(*int32)(unsafe.Add(a, uint32(p9)+8)) = Ef
	goto n6
od:
	if Zt == 1 {
		goto oe
	}
	cqL = *(*int32)(unsafe.Add(a, uint32(T)+3260))
	if cqL != 0 {
		goto s
	}
	if Zt == 0 {
		c = T
		aw = zm
		ak = zn
		af = zo
		aE = J
		aF = f1
		aG = pu
		goto bg
	}
	cqM = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[11]))))
	if cqM != 1 {
		goto fx
	}
	cqN = int32(*(*uint8)(unsafe.Add(a, uint32(T)+3248)))
	if cqN == 0 {
		goto e
	}
	cqO = *(*int32)(unsafe.Add(a, uint32(T)+3244))
	if cqO != 2 {
		goto fx
	}
	cqP = *(*int32)(unsafe.Add(a, uint32(T)))
	a87 = *(*int32)(unsafe.Add(a, uint32(cqP)+68))
	cqQ = *(*int32)(unsafe.Add(a, uint32(a87)+112))
	a88 = 1
	*(*uint8)(unsafe.Add(a, uint32(cqQ)+3668)) = uint8(a88)
	zQ = *(*int32)(unsafe.Add(a, uint32(a87)+112))
	cqR = 4020
	cqS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(zQ)+4020)), base.Ui32(a88)))
	a89 = *(*int32)(unsafe.Add(a, uint32(zQ)+944))
	if a89 == 0 {
		goto fy
	}
	aar = *(*int32)(unsafe.Add(a, uint32(zQ)+940))
	a9a = a89 << 2
	aas = a9a - 4
	a9b = 28
	if aas&a9b != a9b {
		goto of
	}
	a9g = aar
og:
	if uint32(aas) < 28 {
		goto fy
	}
	cF = a9g
oh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cqU = *(*int32)(unsafe.Add(a, uint32(cF)))
	eS = 1
	*(*uint8)(unsafe.Add(a, uint32(cqU)+2316)) = uint8(eS)
	cqV = *(*int32)(unsafe.Add(a, uint32(cF+4)))
	*(*uint8)(unsafe.Add(a, uint32(cqV)+2316)) = uint8(eS)
	cqW = *(*int32)(unsafe.Add(a, uint32(cF+8)))
	*(*uint8)(unsafe.Add(a, uint32(cqW)+2316)) = uint8(eS)
	cqX = *(*int32)(unsafe.Add(a, uint32(cF+12)))
	*(*uint8)(unsafe.Add(a, uint32(cqX)+2316)) = uint8(eS)
	cqY = *(*int32)(unsafe.Add(a, uint32(cF+16)))
	*(*uint8)(unsafe.Add(a, uint32(cqY)+2316)) = uint8(eS)
	cqZ = *(*int32)(unsafe.Add(a, uint32(cF+20)))
	*(*uint8)(unsafe.Add(a, uint32(cqZ)+2316)) = uint8(eS)
	cq0 = *(*int32)(unsafe.Add(a, uint32(cF+24)))
	*(*uint8)(unsafe.Add(a, uint32(cq0)+2316)) = uint8(eS)
	cq1 = *(*int32)(unsafe.Add(a, uint32(cF+28)))
	*(*uint8)(unsafe.Add(a, uint32(cq1)+2316)) = uint8(eS)
	a9h = cF + 32
	if a9h != a9a+aar {
		cF = a9h
		goto oh
	}
fy:
	cq2 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(zQ+cqR))), base.Ui32(int32(1))))
	c = T
	aw = zm
	ak = zn
	af = 3
	aE = J
	aF = f1
	aG = pu
	goto bg
at:
	goto e
bh:
	bmI = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(int32(1))))
	agI = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if agI != 0 {
		goto oi
	}
oj:
	agN = 1
	bm9 = 3188
	bna = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(agN)))
	*(*int32)(unsafe.Add(a, uint32(l)+120)) = 0
	aa9 = 0
	*(*int64)(unsafe.Add(a, uint32(l)+112)) = aa9
	*(*int64)(unsafe.Add(a, uint32(l)+104)) = aa9
	*(*int64)(unsafe.Add(a, uint32(l)+96)) = aa9
	bnb = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(agN)))
	agO = *(*int32)(unsafe.Add(a, uint32(l)+96))
	agP = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if agP != 0 {
		goto ok
	}
	ag4 = agO
ol:
	*(*int32)(unsafe.Add(a, uint32(l)+96)) = ag4
	bni = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(int32(1))))
	bnj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3248)))
	if bnj != 0 {
		goto om
	}
	goto at
Q:
	qj = base.B2i32(agt == 0) | it
	goto bh
on:
	bmH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(int32(1))))
	it = 0
	goto Q
oo:
	bmG = m.G1
	*(*int32)(unsafe.Add(a, uint32(bmG+40))) = En
	goto r
nz:
	qa = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+3292)) = uint8(qa)
	blZ = 99
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+3196)), uint32(blZ))
	cH = *(*int32)(unsafe.Add(a, uint32(l)+144))
	qb = *(*int32)(unsafe.Add(a, uint32(cH)))
	agc = qb & 128
	bl0 = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	agd = qb & 15
	if agd == qa {
		Eh = qa
		Ei = qa
		goto bi
	}
	age = m.G1
	qc = age + 52
	bl1 = *(*int32)(unsafe.Add(a, uint32(qc)+20))
	agf = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if bl1 != agf&1073741823 {
		Em = 63
		goto bj
	}
	if qb&3 != 1 {
		goto fz
	}
	agg = *(*int32)(unsafe.Add(a, uint32(cH)+20))
	if agg == 0 {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(cH)+20)) = agg - 1
	En = 0
op:
	if En != 0 {
		goto oo
	}
	bl4 = *(*int32)(unsafe.Add(a, uint32(l)+132))
	if bl4 != 0 {
		goto oq
	}
or:
	*(*int32)(unsafe.Add(a, uint32(l)+132)) = 0
	agl = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if aga != agl {
		goto os
	}
ot:
	m.StepsLeft = b - 1
	Fn3510(m, c, 0, af)
	a = m.M
	b = m.StepsLeft
	Ep = l + 128
	bma = m.G0
	qe = bma - 16
	m.G0 = qe
	bmb = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	agm = Fn918(m, bmb, 1, qe+8)
	a = m.M
	b = m.StepsLeft
	if agm != 0 {
		goto ou
	}
	*(*int32)(unsafe.Add(a, uint32(Ep)+12)) = 0
	baF = *(*int64)(unsafe.Add(a, uint32(qe)+8))
	baG = 1000000000
	baH = base.I64_div_u_s(baF, baG)
	*(*int64)(unsafe.Add(a, uint32(Ep))) = baH
	csL = baF - baH*baG
	*(*uint32)(unsafe.Add(a, uint32(Ep)+8)) = uint32(csL)
ov:
	m.G0 = qe + 16
	csM = int64(*(*int32)(unsafe.Add(a, uint32(l)+136)))
	csN = *(*int64)(unsafe.Add(a, uint32(l)+128))
	pH = csM + csN*1000000000
	agn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3248)))
	if blY == 0 {
		goto ow
	}
	if agn == 0 {
		goto at
	}
ox:
	if 1 < uint32(af-5) {
		goto fA
	}
	bmf = *(*int32)(unsafe.Add(a, uint32(c)+3244))
	if bmf != 0 {
		goto fA
	}
	bmg = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+2832)), uint32(bmg))
fA:
	bmh = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+136)) = bmh
	csP = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(l)+128)) = csP
	ago = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+32)))
	*(*uint8)(unsafe.Add(a, uint32(l)+160)) = uint8(ago)
	Eq = ak + 16
	switch ago {
	case 0:
		goto oy
	case 1:
		goto oz
	case 2:
		goto fB
	default:
		goto b
	}
bj:
	En = Em
	goto op
bi:
	Ej = cH + 4
oA:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)))
	bl2 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(Ej))), base.Ui32(Ek), base.Ui32(Eh)))
	if Ek != bl2 {
		goto oA
	}
	El = 0
	if base.B2i32(agd == El)|base.B2i32(agc == El) == El {
		goto oB
	}
oC:
	qd = 0
	if base.B2i32(bl0 == qd)&base.B2i32(qd <= Ek) != 0 {
		Em = qd
		goto bj
	}
	bl3 = base.AtomicNotify(m, Ej, int32(0), int32(1))
	Em = qd
	goto bj
fz:
	if agc != 0 {
		goto oD
	}
oE:
	agh = agf << 1 & (qb << 29) >> 31 & 2147483647
	agi = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	Eg = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	*(*int32)(unsafe.Add(a, uint32(agi))) = Eg
	if Eg == age+124 {
		Eh = agh
		Ei = qc
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(Eg-4))) = agi
	Eh = agh
	Ei = qc
	goto bi
oD:
	*(*int32)(unsafe.Add(a, uint32(qc)+80)) = cH + 16
	goto oE
oB:
	*(*int32)(unsafe.Add(a, uint32(Ei)+80)) = 0
	goto oC
oq:
	agj = af8
	Eo = 0
oF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl5 = *(*int32)(unsafe.Add(a, uint32(l)+128))
	bl6 = *(*int32)(unsafe.Add(a, uint32(bl5+Eo)))
	bl7 = *(*int32)(unsafe.Add(a, _consts[12]))
	bl8 = *(*int32)(unsafe.Add(a, uint32(bl7)+324))
	m.StepsLeft = b - 1
	m.T0[bl8].(func(*base.Module, int32))(m, bl6)
	a = m.M
	b = m.StepsLeft
	agk = agj + 1
	bl9 = *(*int32)(unsafe.Add(a, uint32(l)+132))
	if uint32(agk) < uint32(bl9) {
		agj = agk
		Eo = Eo + 4
		goto oF
	}
	goto or
os:
	m.StepsLeft = b - 1
	Fn1062(m, agl)
	a = m.M
	b = m.StepsLeft
	goto ot
ou:
	bmc = m.G1
	*(*int32)(unsafe.Add(a, uint32(bmc+40))) = agm
	goto ov
ow:
	if agn == 0 {
		goto at
	}
	bmd = *(*int32)(unsafe.Add(a, uint32(c)+3244))
	csO = *(*int64)(unsafe.Add(a, uint32(c)+2712))
	baI = 9223372036854775807
	baJ = *(*int64)(unsafe.Add(a, uint32(c)+3168))
	Ab = pH - baJ
	if uint64(baI) <= uint64(Ab) {
		goto oG
	}
	baK = Ab
oH:
	if 0 < Ab {
		goto oI
	}
	baL = Ab
oJ:
	if uint64(baJ) < uint64(pH) {
		goto oK
	}
	baM = baL
oL:
	bme = base.B2i32(bmd == 0) & base.B2i32(baM < csO)
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+2832)), uint32(bme))
	*(*int64)(unsafe.Add(a, uint32(c)+3168)) = pH
	goto ox
oG:
	baK = baI
	goto oH
oI:
	baL = int64(-9223372036854775807 - 1)
	goto oJ
oK:
	baM = baK
	goto oL
oy:
	agp = l + 144
	csR = *(*int64)(unsafe.Add(a, uint32(Eq)+8))
	*(*int64)(unsafe.Add(a, uint32(agp)+8)) = csR
	csS = *(*int64)(unsafe.Add(a, uint32(Eq)))
	*(*int64)(unsafe.Add(a, uint32(agp))) = csS
	agq = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+168)) = agq
	agr = 0
	bmj = *(*int32)(unsafe.Add(a, uint32(c)+3260))
	if bmj == agr {
		qj = agr
		goto bh
	}
	aa3 = *(*int64)(unsafe.Add(a, uint32(l)+144))
	baN = 9223372036854775807
	baO = *(*int64)(unsafe.Add(a, uint32(c)+3168))
	Ac = pH - baO
	if uint64(baN) <= uint64(Ac) {
		goto oM
	}
	baP = Ac
oN:
	if 0 < Ac {
		goto oO
	}
	baQ = Ac
oP:
	if uint64(baO) < uint64(pH) {
		goto oQ
	}
	Ad = baQ
oR:
	if Ad == 9223372036854775807 {
		p5 = float64(100)
		goto au
	}
	if Ad == int64(-9223372036854775807-1) {
		p5 = float64(0)
		goto au
	}
	afq = base.F64_mul(base.F64_div(base.F64_convert_i64_s(Ad), float64(1e+09)), float64(1000))
	if base.F64_lt(afq, float64(1500)) != 0 {
		p5 = float64(0)
		goto au
	}
	if base.F64_lt(afq, float64(2500)) == 0 {
		p5 = float64(100)
		goto au
	}
	p5 = base.F64_add(base.F64_mul(base.F64_div(base.F64_add(afq, float64(-1500)), float64(1000)), float64(100)), float64(0))
au:
	m.StepsLeft = b - 1
	cFJ = Fn3469(m, p5)
	a = m.M
	b = m.StepsLeft
	ags = base.I32_trunc_sat_f64_s(cFJ)
	if aa3 == 9223372036854775807 {
		afr = math.Float64frombits(uint64(0x7ff0000000000000))
		goto fC
	}
	if aa3 == int64(-9223372036854775807-1) {
		afr = math.Float64frombits(uint64(0xfff0000000000000))
		goto fC
	}
	afr = base.F64_mul(base.F64_div(base.F64_convert_i64_s(aa3), float64(1e+09)), float64(1000))
fC:
	agt = base.F64_ge(afr, base.F64_convert_i32_s(ags))
	if agt == 0 {
		goto oS
	}
oT:
	bmq = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(int32(1))))
	agv = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if agv == 0 {
		goto on
	}
	bmr = *(*int32)(unsafe.Add(a, uint32(c)+108))
	agw = agv << 2
	Es = bmr
	qg = -1
oU:
	q++
	if q&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = *(*int32)(unsafe.Add(a, uint32(Es)))
	bms = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	if bms == 0 {
		f3 = qg
		goto fD
	}
	bmt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eW)+20))))
	agx = *(*int32)(unsafe.Add(a, uint32(eW)+40))
	if uint32(bmt) < uint32(agx) {
		goto oV
	}
	Et = 0
oW:
	bmv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eW)+48))))
	agA = *(*int32)(unsafe.Add(a, uint32(eW)+64))
	if uint32(agA) <= uint32(bmv) {
		f3 = 0
		goto fD
	}
	bmw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eW)+48))))
	agB = agA - bmw
	if uint32(agB) < uint32(Et) {
		goto oX
	}
	agC = Et
oY:
	f3 = agC
fD:
	agD = 4
	agE = agw - agD
	if agE != 0 {
		agw = agE
		Es = Es + agD
		qg = f3
		goto oU
	}
	bmx = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(int32(1))))
	qh = 0
	if f3 == qh {
		it = qh
		goto Q
	}
	agF = *(*int32)(unsafe.Add(a, uint32(c)+2752))
	if uint32(agF) <= uint32(f3) {
		it = qh
		goto Q
	}
	csW = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	cFK = Fn3469(m, base.F64_div(base.F64_convert_i64_s(csW), base.F64_div(base.F64_convert_i32_u(f3), base.F64_convert_i32_u(agF))))
	a = m.M
	b = m.StepsLeft
	agG = base.I32_trunc_sat_f64_s(cFK)
	bmy = int32(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	if bmy != 0 {
		goto bc
	}
	aa6 = *(*int64)(unsafe.Add(a, uint32(l)+144))
	if aa6 == 9223372036854775807 {
		afs = math.Float64frombits(uint64(0x7ff0000000000000))
		goto fE
	}
	if aa6 == int64(-9223372036854775807-1) {
		afs = math.Float64frombits(uint64(0xfff0000000000000))
		goto fE
	}
	afs = base.F64_mul(base.F64_div(base.F64_convert_i64_s(aa6), float64(1e+09)), float64(1000))
fE:
	if base.F64_ge(afs, base.F64_convert_i32_s(agG)) != 0 {
		it = qh
		goto Q
	}
	bmz = int32(*(*uint8)(unsafe.Add(a, uint32(l)+169)))
	Eu = l + 96
	bmA = m.G0
	qi = bmA - 16
	m.G0 = qi
	bmB = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	agH = Fn918(m, bmB, 1, qi+8)
	a = m.M
	b = m.StepsLeft
	if agH != 0 {
		goto oZ
	}
	*(*int32)(unsafe.Add(a, uint32(Eu)+12)) = 0
	baV = *(*int64)(unsafe.Add(a, uint32(qi)+8))
	baW = 1000000000
	baX = base.I64_div_u_s(baV, baW)
	*(*int64)(unsafe.Add(a, uint32(Eu))) = baX
	csX = baV - baX*baW
	*(*uint32)(unsafe.Add(a, uint32(Eu)+8)) = uint32(csX)
o0:
	m.G0 = qi + 16
	*(*int32)(unsafe.Add(a, uint32(l)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+128)) = 1000
	bmD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	if 3 <= uint32(bmD) {
		goto b
	}
	csY = int64(*(*int32)(unsafe.Add(a, uint32(l)+104)))
	csZ = *(*int64)(unsafe.Add(a, uint32(l)+96))
	*(*int32)(unsafe.Add(a, uint32(l)+168)) = 65536
	bmE = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+160)) = uint8(bmE)
	*(*uint8)(unsafe.Add(a, uint32(l)+169)) = uint8(bmz)
	aa7 = 1000000
	baY = base.I64_extend_i32_s(agG) * aa7
	if baY <= aa7 {
		goto o1
	}
	aa8 = baY
o2:
	*(*int64)(unsafe.Add(a, uint32(l)+144)) = aa8
	*(*int64)(unsafe.Add(a, uint32(l)+152)) = csY + (csZ*1000000000 + aa8)
	it = 1
	goto Q
fB:
	bmi = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+168)) = bmi
	qj = 0
	goto bh
oz:
	csQ = *(*int64)(unsafe.Add(a, uint32(Eq)))
	*(*int64)(unsafe.Add(a, uint32(l)+144)) = csQ
	goto fB
oM:
	baP = baN
	goto oN
oO:
	baQ = int64(-9223372036854775807 - 1)
	goto oP
oQ:
	Ad = baP
	goto oR
oS:
	Er = l + 96
	bmk = m.G0
	qf = bmk - 16
	m.G0 = qf
	bml = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	agu = Fn918(m, bml, 1, qf+8)
	a = m.M
	b = m.StepsLeft
	if agu != 0 {
		goto o3
	}
	*(*int32)(unsafe.Add(a, uint32(Er)+12)) = 0
	baR = *(*int64)(unsafe.Add(a, uint32(qf)+8))
	baS = 1000000000
	baT = base.I64_div_u_s(baR, baS)
	*(*int64)(unsafe.Add(a, uint32(Er))) = baT
	csT = baR - baT*baS
	*(*uint32)(unsafe.Add(a, uint32(Er)+8)) = uint32(csT)
o4:
	m.G0 = qf + 16
	*(*int32)(unsafe.Add(a, uint32(l)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+128)) = 1000
	bmn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	if 3 <= uint32(bmn) {
		goto b
	}
	csU = int64(*(*int32)(unsafe.Add(a, uint32(l)+104)))
	csV = *(*int64)(unsafe.Add(a, uint32(l)+96))
	*(*int32)(unsafe.Add(a, uint32(l)+168)) = 65536
	bmo = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+160)) = uint8(bmo)
	bmp = int32(uint32(agq) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l)+169)) = uint8(bmp)
	aa4 = 1000000
	baU = base.I64_extend_i32_s(ags) * aa4
	if baU <= aa4 {
		goto o5
	}
	aa5 = baU
o6:
	*(*int64)(unsafe.Add(a, uint32(l)+144)) = aa5
	*(*int64)(unsafe.Add(a, uint32(l)+152)) = csU + (csV*1000000000 + aa5)
	goto oT
o3:
	bmm = m.G1
	*(*int32)(unsafe.Add(a, uint32(bmm+40))) = agu
	goto o4
o5:
	aa5 = aa4
	goto o6
oV:
	bmu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eW)+20))))
	agy = agx - bmu
	if uint32(agy) < uint32(qg) {
		goto o7
	}
	agz = qg
o8:
	Et = agz
	goto oW
o7:
	agz = agy
	goto o8
oX:
	agC = agB
	goto oY
oZ:
	bmC = m.G1
	*(*int32)(unsafe.Add(a, uint32(bmC+40))) = agH
	goto o0
o1:
	aa8 = aa7
	goto o2
oi:
	bmJ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	agJ = agI << 2
	eX = bmJ
o9:
	q++
	if q&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bmK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2776)))
	if bmK != 1 {
		goto av
	}
	iu = *(*int32)(unsafe.Add(a, uint32(eX)))
	bmL = int32(*(*uint8)(unsafe.Add(a, uint32(iu)+2316)))
	if base.B2i32(bmL != 1)|base.B2i32(af != 6) != 0 {
		goto av
	}
	bmM = int32(*(*uint8)(unsafe.Add(a, uint32(iu)+128)))
	if bmM != 0 {
		goto av
	}
	bmN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iu)+20))))
	bmO = *(*int32)(unsafe.Add(a, uint32(iu)+36))
	if uint32(bmO) <= uint32(bmN) {
		goto av
	}
	bmP = 0
	*(*uint8)(unsafe.Add(a, uint32(iu)+2316)) = uint8(bmP)
av:
	bmQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3248)))
	if bmQ == 0 {
		goto at
	}
	agK = *(*int32)(unsafe.Add(a, uint32(eX)))
	bmR = *(*int32)(unsafe.Add(a, uint32(c)+3244))
	if bmR == 2 {
		goto pa
	}
	Ev = agK
pb:
	bmU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3186)))
	if bmU == 0 {
		goto pc
	}
	iv = Ev
pd:
	bmX = *(*int32)(unsafe.Add(a, uint32(c)+3260))
	if bmX == 0 {
		cI = iv
		goto fF
	}
	bmY = *(*int32)(unsafe.Add(a, uint32(iv)+12))
	if bmY == 0 {
		cI = iv
		goto fF
	}
	bmZ = 1
	*(*uint8)(unsafe.Add(a, uint32(iv)+2316)) = uint8(bmZ)
	bm0 = *(*int32)(unsafe.Add(a, uint32(eX)))
	cI = bm0
fF:
	bm1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+2832))))
	bm2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cI)+20))))
	if bm1 != 0 {
		goto pe
	}
	aft = float64(0.9)
pf:
	bm3 = *(*int32)(unsafe.Add(a, uint32(cI)+36))
	if uint32(base.I32_trunc_sat_f64_u(base.F64_mul(aft, base.F64_convert_i32_u(bm3)))) <= uint32(bm2) {
		goto fG
	}
	bm4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cI)+48))))
	bm5 = *(*int32)(unsafe.Add(a, uint32(cI)+60))
	if uint32(base.I32_trunc_sat_f64_u(base.F64_mul(aft, base.F64_convert_i32_u(bm5)))) <= uint32(bm4) {
		goto fG
	}
	bm6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cI)+72))))
	bm7 = *(*int32)(unsafe.Add(a, uint32(cI)+84))
	if uint32(bm6) < uint32(bm7) {
		goto pg
	}
fG:
	bm8 = 1
	*(*uint8)(unsafe.Add(a, uint32(cI)+2316)) = uint8(bm8)
pg:
	agL = 4
	agM = agJ - agL
	if agM != 0 {
		agJ = agM
		eX = eX + agL
		goto o9
	}
	goto oj
pa:
	bmS = 1
	*(*uint8)(unsafe.Add(a, uint32(agK)+2316)) = uint8(bmS)
	bmT = *(*int32)(unsafe.Add(a, uint32(eX)))
	Ev = bmT
	goto pb
pc:
	bmV = 1
	*(*uint8)(unsafe.Add(a, uint32(Ev)+2316)) = uint8(bmV)
	bmW = *(*int32)(unsafe.Add(a, uint32(eX)))
	iv = bmW
	goto pd
pe:
	aft = float64(0.85)
	goto pf
ok:
	agQ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	agR = agP << 2
	bnc = *(*int32)(unsafe.Add(a, uint32(l)+108))
	bnd = *(*int32)(unsafe.Add(a, uint32(l)+120))
	bne = *(*int32)(unsafe.Add(a, uint32(l)+112))
	bnf = *(*int32)(unsafe.Add(a, uint32(l)+100))
	agS = bnd
	Ew = agQ
	agT = bne
	agU = agO
	agV = bnc
ph:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ex = *(*int32)(unsafe.Add(a, uint32(Ew)))
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)+1756))
	agW = Ey + agT
	Ez = *(*int32)(unsafe.Add(a, uint32(Ex)+1752))
	EA = agS
	qk = Ez
pi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qk) < uint32(Ez+Ey<<2) {
		goto pj
	}
	EB = EA
pk:
	agZ = int32(*(*uint8)(unsafe.Add(a, uint32(Ex)+2316)))
	if agZ != 0 {
		goto pl
	}
	ag0 = 0
pm:
	ag1 = ag0 + agV
	ag2 = agZ + agU
	ag3 = Ew + 4
	if ag3 != agQ+agR {
		agS = EB
		Ew = ag3
		agT = agW
		agU = ag2
		agV = ag1
		goto ph
	}
	*(*int32)(unsafe.Add(a, uint32(l)+120)) = EB
	*(*int32)(unsafe.Add(a, uint32(l)+112)) = agW
	*(*int32)(unsafe.Add(a, uint32(l)+108)) = ag1
	*(*int32)(unsafe.Add(a, uint32(l)+100)) = int32(uint32(agR-4)>>2) + bnf + 1
	ag4 = ag2
	goto ol
pj:
	bng = *(*int32)(unsafe.Add(a, uint32(qk)))
	bnh = *(*int32)(unsafe.Add(a, uint32(bng)+64))
	agX = bnh + EA
	agY = qk + 4
	if uint32(Ez) <= uint32(agY) {
		EA = agX
		qk = agY
		goto pi
	}
	EB = agX
	goto pk
pl:
	ag0 = Ey
	goto pm
fH:
	Zu = 0
	clC = m.G0
	d = clC - 2208
	m.G0 = d
	clD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2308)))
	if clD == Zu {
		goto pn
	}
po:
	cl9 = *(*int32)(unsafe.Add(a, uint32(g)))
	zx = *(*int32)(unsafe.Add(a, uint32(cl9)+3260))
	if zx != 0 {
		goto aw
	}
	a5R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a5R == 0 {
		goto pp
	}
	cma = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2308)))
	if cma == 1 {
		goto pq
	}
	*(*int64)(unsafe.Add(a, uint32(d)+1032)) = 34359738368
	a5S = d + 1040
	*(*int32)(unsafe.Add(a, uint32(d)+1028)) = a5S
	a5T = *(*int32)(unsafe.Add(a, uint32(g)+2284))
	if a5T == 0 {
		goto pr
	}
	a5U = *(*int32)(unsafe.Add(a, uint32(g)+2280))
	a5V = 1
	a5W = (a5T - a5V) & 536870911
	a5X = a5W + a5V
	a5Y = 3
	a5Z = a5X & a5Y
	bip = 0
	if uint32(a5W) < uint32(a5Y) {
		goto ps
	}
	ia = a5U
	a50 = a5X & 1073741820
	aeK = 0
	biq = bip
pt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aeL = *(*int64)(unsafe.Add(a, uint32(ia)))
	if aeL < aeK {
		goto pu
	}
	aeM = aeL
pv:
	aeN = *(*int64)(unsafe.Add(a, uint32(ia+8)))
	if aeN < aeM {
		goto pw
	}
	aeO = aeN
px:
	aeP = *(*int64)(unsafe.Add(a, uint32(ia+16)))
	if aeP < aeO {
		goto py
	}
	aeQ = aeP
pz:
	aeR = *(*int64)(unsafe.Add(a, uint32(ia+24)))
	if aeR < aeQ {
		goto pA
	}
	DE = aeR
pB:
	aeS = aeR + (aeP + (aeN + (biq + aeL)))
	a51 = ia + 32
	a52 = a50 - 4
	if a52 != 0 {
		ia = a51
		a50 = a52
		aeK = DE
		biq = aeS
		goto pt
	}
	if a5Z == 0 {
		DF = DE
		p0 = aeS
		goto fI
	}
	a53 = a51
	bir = DE
	bis = aeS
pC:
	a54 = a5Z
	ZC = a53
	aeT = bir
	bit = bis
pD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aeU = *(*int64)(unsafe.Add(a, uint32(ZC)))
	if aeU < aeT {
		goto pE
	}
	aeV = aeU
pF:
	biu = bit + aeU
	a55 = a54 - 1
	if a55 != 0 {
		a54 = a55
		ZC = ZC + 8
		aeT = aeV
		bit = biu
		goto pD
	}
	DF = aeV
	p0 = biu
fI:
	m.StepsLeft = b - 1
	cFM = Fn3722(m, g, 20000000)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cFN = Fn3722(m, g, 50000000)
	a = m.M
	b = m.StepsLeft
	a56 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if 3 <= uint32(a56) {
		goto pG
	}
	cmc = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if cmc == 0 {
		goto c
	}
	cmd = *(*int32)(unsafe.Add(a, uint32(a56<<2)+uint32(_consts[14])))
	cme = *(*int32)(unsafe.Add(a, uint32(g)+48))
	cmf = *(*int32)(unsafe.Add(a, uint32(cme)+48))
	m.StepsLeft = b - 1
	cmg = Fn3717(m, cmf)
	a = m.M
	b = m.StepsLeft
	zy = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if zy != 0 {
		goto pH
	}
	a57 = 8637602
pI:
	cmi = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cmj = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cmk = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cml = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cmm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cmn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cmo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+2136))))
	cmp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+2140))))
	cmq = *(*int32)(unsafe.Add(a, uint32(g)+2176))
	cmr = 2128
	cms = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+2128))))
	cmt = 2132
	cmu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+2132))))
	cmv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+2128))))
	cmw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+2132))))
	cmx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+2144))))
	*(*int32)(unsafe.Add(a, uint32(d+428))) = cmw + cmv
	*(*int32)(unsafe.Add(a, uint32(d+424))) = cms - cmu
	*(*float64)(unsafe.Add(a, uint32(d+416))) = base.F64_mul(base.F64_convert_i32_u(cmq), float64(9.5367431640625e-07))
	if DF != 9223372036854775807 {
		goto pJ
	}
	bkW = math.Float64frombits(uint64(0x7ff0000000000000))
pK:
	*(*float64)(unsafe.Add(a, uint32(d+408))) = bkW
	if p0 == 9223372036854775807 {
		afx = math.Float64frombits(uint64(0x7ff0000000000000))
		goto fJ
	}
	if p0 == int64(-9223372036854775807-1) {
		afx = math.Float64frombits(uint64(0xfff0000000000000))
		goto fJ
	}
	afx = base.F64_mul(base.F64_div(base.F64_convert_i64_s(p0), float64(1e+09)), float64(1000))
fJ:
	*(*float64)(unsafe.Add(a, uint32(d+400))) = afx
	bkX = float64(100)
	*(*float64)(unsafe.Add(a, uint32(d+392))) = base.F64_mul(cFN, bkX)
	*(*float64)(unsafe.Add(a, uint32(d+384))) = base.F64_mul(cFM, bkX)
	*(*int32)(unsafe.Add(a, uint32(d+380))) = cmp
	*(*int32)(unsafe.Add(a, uint32(d+376))) = cmo
	*(*int32)(unsafe.Add(a, uint32(d+372))) = cmi
	*(*int32)(unsafe.Add(a, uint32(d+368))) = cmj
	*(*int32)(unsafe.Add(a, uint32(d+364))) = cmk
	*(*int32)(unsafe.Add(a, uint32(d+360))) = cml
	*(*int32)(unsafe.Add(a, uint32(d+356))) = cmm
	*(*int32)(unsafe.Add(a, uint32(d+352))) = cmn
	*(*float64)(unsafe.Add(a, uint32(d+432))) = base.F64_mul(base.F64_convert_i32_u(cmx<<12), float64(9.5367431640625e-07))
	*(*int32)(unsafe.Add(a, uint32(d)+348)) = a57
	if zy != 0 {
		goto pL
	}
	a58 = 8444136
pM:
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = a58
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = cmg
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = cmd
	ZD = d + 1184
	m.StepsLeft = b - 1
	Fn3720(m, ZD, 8632243, d+336)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zz = Fn1018(m, ZD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ib = Fn1061(m, zz+1)
	a = m.M
	b = m.StepsLeft
	if ib != 0 {
		goto pN
	}
pO:
	a59 = *(*int32)(unsafe.Add(a, uint32(d)+1032))
	cmz = *(*int32)(unsafe.Add(a, uint32(d)+1036))
	if a59 == cmz {
		goto pP
	}
	a6a = a59
pQ:
	cmC = *(*int32)(unsafe.Add(a, uint32(d)+1028))
	*(*int32)(unsafe.Add(a, uint32(cmC+a6a<<2))) = ib
	cmD = *(*int32)(unsafe.Add(a, uint32(d)+1032))
	*(*int32)(unsafe.Add(a, uint32(d)+1032)) = cmD + 1
	cmE = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if cmE != 0 {
		goto pR
	}
pS:
	biY = 0
	p1 = biY
	iq = biY
fK:
	cDj = *(*int64)(unsafe.Add(a, uint32(g)+2232))
	if cDj < iq {
		goto pT
	}
pU:
	if iq != 9223372036854775807 {
		goto pV
	}
	bkZ = math.Float64frombits(uint64(0x7ff0000000000000))
pW:
	*(*float64)(unsafe.Add(a, uint32(d)+248)) = bkZ
	if p1 == 9223372036854775807 {
		afB = math.Float64frombits(uint64(0x7ff0000000000000))
		goto fL
	}
	if p1 == int64(-9223372036854775807-1) {
		afB = math.Float64frombits(uint64(0xfff0000000000000))
		goto fL
	}
	afB = base.F64_mul(base.F64_div(base.F64_convert_i64_s(p1), float64(1e+09)), float64(1000))
fL:
	*(*float64)(unsafe.Add(a, uint32(d)+240)) = afB
	ZP = d + 1184
	m.StepsLeft = b - 1
	Fn3720(m, ZP, 8630216, d+240)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zE = Fn1018(m, ZP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ie = Fn1061(m, zE+1)
	a = m.M
	b = m.StepsLeft
	if ie != 0 {
		goto pX
	}
pY:
	a6C = *(*int32)(unsafe.Add(a, uint32(d)+1032))
	cni = *(*int32)(unsafe.Add(a, uint32(d)+1036))
	if a6C == cni {
		goto pZ
	}
	a6D = a6C
p0:
	cnl = *(*int32)(unsafe.Add(a, uint32(d)+1028))
	*(*int32)(unsafe.Add(a, uint32(cnl+a6D<<2))) = ie
	cnm = *(*int32)(unsafe.Add(a, uint32(d)+1032))
	*(*int32)(unsafe.Add(a, uint32(d)+1032)) = cnm + 1
	m.StepsLeft = b - 1
	ZQ = Fn3724(m, g+1104)
	a = m.M
	b = m.StepsLeft
	a6E = *(*int32)(unsafe.Add(a, uint32(d)+1032))
	cnn = *(*int32)(unsafe.Add(a, uint32(d)+1036))
	if a6E == cnn {
		goto p1
	}
	a6F = a6E
p2:
	cnq = *(*int32)(unsafe.Add(a, uint32(d)+1028))
	*(*int32)(unsafe.Add(a, uint32(cnq+a6F<<2))) = ZQ
	cnr = *(*int32)(unsafe.Add(a, uint32(d)+1032))
	*(*int32)(unsafe.Add(a, uint32(d)+1032)) = cnr + 1
	m.StepsLeft = b - 1
	cns = Fn3721(m, d+1028)
	a = m.M
	b = m.StepsLeft
	bt = cns
n:
	ZT = *(*int32)(unsafe.Add(a, uint32(d)+1028))
	a6G = *(*int32)(unsafe.Add(a, uint32(d)+1032))
	if a6G != 0 {
		goto p3
	}
	ZU = ZT
p4:
	if ZU != a5S {
		goto p5
	}
p6:
	if bt == 0 {
		goto fM
	}
	biZ = *(*int64)(unsafe.Add(a, _consts[15]))
	if biZ == 0 {
		goto p7
	}
	ae1 = biZ
p8:
	cnw = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if cnw == 0 {
		goto c
	}
	bi1 = 9223372036854775807
	cnx = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bi2 = *(*int64)(unsafe.Add(a, uint32(cnx)+80))
	DS = bi2 - ae1
	if uint64(bi1) <= uint64(DS) {
		goto p9
	}
	bi3 = DS
qa:
	if 0 < DS {
		goto qb
	}
	bi4 = DS
qc:
	if uint64(ae1) < uint64(bi2) {
		goto qd
	}
	DT = bi4
qe:
	if DT == 9223372036854775807 {
		afC = math.Float64frombits(uint64(0x7ff0000000000000))
		goto fN
	}
	if DT == int64(-9223372036854775807-1) {
		afC = math.Float64frombits(uint64(0xfff0000000000000))
		goto fN
	}
	afC = base.F64_div(base.F64_convert_i64_s(DT), float64(1e+09))
fN:
	cny = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = bt
	*(*float64)(unsafe.Add(a, uint32(d)+224)) = afC
	m.StepsLeft = b - 1
	Fn973(m, cny, 8630909, d+224)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bt)
	a = m.M
	b = m.StepsLeft
fM:
	cnz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	cnA = Fn965(m, cnz)
	a = m.M
	b = m.StepsLeft
pp:
	cnB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2311)))
	if cnB != 1 {
		goto fO
	}
	a6K = *(*int32)(unsafe.Add(a, uint32(g)))
	cnC = *(*int32)(unsafe.Add(a, uint32(a6K)))
	cnD = *(*int32)(unsafe.Add(a, uint32(cnC)+64))
	if cnD != 0 {
		goto fO
	}
	cnE = 25953036
	a6L = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = a6L + 1
	cnF = base.I32_rem_s(a6L, int32(200))
	if cnF != 0 {
		goto fP
	}
	cnG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2309)))
	if cnG == 1 {
		goto qf
	}
	ZV = a6K
qg:
	cnI = int32(*(*uint8)(unsafe.Add(a, uint32(ZV)+uint32(_consts[17]))))
	if cnI == 1 {
		goto qh
	}
qi:
	cnJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2311)))
	if cnJ != 1 {
		goto fP
	}
	cnK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn3435(m, cnK)
	a = m.M
	b = m.StepsLeft
fP:
	cnL = *(*int32)(unsafe.Add(a, uint32(g)))
	cDk = *(*int64)(unsafe.Add(a, uint32(g)+1080))
	cnM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn3436(m, cnL, cDk, 1, cnM)
	a = m.M
	b = m.StepsLeft
fO:
	cnN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2308)))
	if cnN != 0 {
		goto aw
	}
	py = *(*int32)(unsafe.Add(a, uint32(g)))
	cnO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(py)+2660))))
	*(*int32)(unsafe.Add(a, uint32(g)+2180)) = cnO
	cnP = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(py)+3188)), base.Ui32(int32(1))))
	a6M = *(*int32)(unsafe.Add(a, uint32(py)+112))
	if a6M == 0 {
		goto fQ
	}
	ZW = *(*int32)(unsafe.Add(a, uint32(py)+108))
	a6N = *(*int32)(unsafe.Add(a, uint32(g)+2192))
	a6O = a6M << 2
	ZX = a6O - 4
	a6P = 12
	if ZX&a6P == a6P {
		goto qj
	}
	a6Q = a6N
	ZY = ZW
	a6R = 0 - (int32(uint32(ZX)>>2)+1)&3
qk:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cnQ = *(*int32)(unsafe.Add(a, uint32(ZY)))
	cnR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cnQ)+48))))
	ZZ = cnR + a6Q
	*(*int32)(unsafe.Add(a, uint32(g)+2192)) = ZZ
	a6S = ZY + 4
	a6T = a6R + 1
	if a6T != 0 {
		a6Q = ZZ
		ZY = a6S
		a6R = a6T
		goto qk
	}
	a6U = ZZ
	a6V = a6S
ql:
	if uint32(ZX) < 12 {
		goto fQ
	}
	a6W = a6U
	ig = a6V
qm:
	q++
	if q&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cnS = *(*int32)(unsafe.Add(a, uint32(ig)))
	cnT = 48
	cnU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cnS)+48))))
	a6X = cnU + a6W
	*(*int32)(unsafe.Add(a, uint32(g)+2192)) = a6X
	cnV = *(*int32)(unsafe.Add(a, uint32(ig+4)))
	cnW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cnV)+48))))
	a6Y = cnW + a6X
	*(*int32)(unsafe.Add(a, uint32(g)+2192)) = a6Y
	cnX = *(*int32)(unsafe.Add(a, uint32(ig+8)))
	cnY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cnX)+48))))
	a6Z = cnY + a6Y
	*(*int32)(unsafe.Add(a, uint32(g)+2192)) = a6Z
	cnZ = *(*int32)(unsafe.Add(a, uint32(ig+12)))
	cn0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cnZ)+48))))
	a60 = cn0 + a6Z
	*(*int32)(unsafe.Add(a, uint32(g)+2192)) = a60
	a61 = ig + 16
	if a61 != ZW+a6O {
		a6W = a60
		ig = a61
		goto qm
	}
fQ:
	a62 = 1
	cn1 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(py)+3188)), base.Ui32(a62)))
	a63 = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(a63)))
	cn2 = int32(*(*uint8)(unsafe.Add(a, uint32(a63)+2836)))
	cn3 = cn2 ^ a62
	*(*uint8)(unsafe.Add(a, uint32(d)+1184)) = uint8(cn3)
	a64 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(a64)
	a65 = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if a65 == a64 {
		goto ax
	}
	zG = d + 1184
	m.StepsLeft = b - 1
	m.T0[a65].(func(*base.Module, int32, int32))(m, 1, zG)
	a = m.M
	b = m.StepsLeft
	cn4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(cn4) {
		goto b
	}
	a66 = *(*int32)(unsafe.Add(a, uint32(U)+80))
	cn5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+1184)) = cn5
	cn6 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(cn6)
	if a66 == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	m.T0[a66].(func(*base.Module, int32, int32))(m, 2, zG)
	a = m.M
	b = m.StepsLeft
	cn7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(cn7) {
		goto b
	}
	a67 = *(*int32)(unsafe.Add(a, uint32(U)+80))
	cn8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+1184)) = cn8
	cn9 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(cn9)
	if a67 == 0 {
		goto ax
	}
	a68 = 3
	m.StepsLeft = b - 1
	m.T0[a67].(func(*base.Module, int32, int32))(m, a68, zG)
	a = m.M
	b = m.StepsLeft
	coa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if uint32(a68) <= uint32(coa) {
		goto b
	}
	a69 = *(*int32)(unsafe.Add(a, uint32(U)+80))
	cob = *(*int32)(unsafe.Add(a, uint32(g)+2168))
	*(*int32)(unsafe.Add(a, uint32(d)+1184)) = cob << 2
	coc = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(coc)
	if a69 == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	m.T0[a69].(func(*base.Module, int32, int32))(m, 4, zG)
	a = m.M
	b = m.StepsLeft
	cod = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(cod) {
		goto b
	}
ax:
	cDl = *(*int64)(unsafe.Add(a, uint32(g)+2080))
	cDm = *(*int64)(unsafe.Add(a, uint32(g)+1144))
	cDn = *(*int64)(unsafe.Add(a, uint32(g)+1304))
	cDo = *(*int64)(unsafe.Add(a, uint32(g)+1456))
	cDp = *(*int64)(unsafe.Add(a, uint32(g)+1624))
	cDq = *(*int64)(unsafe.Add(a, uint32(g)+1888))
	cDr = *(*int64)(unsafe.Add(a, uint32(g)+1976))
	cDs = *(*int64)(unsafe.Add(a, uint32(g)+2032))
	cDt = *(*int64)(unsafe.Add(a, uint32(g)+1520))
	cDu = *(*int64)(unsafe.Add(a, uint32(g)+1368))
	cDv = *(*int64)(unsafe.Add(a, uint32(g)+1528))
	cDw = *(*int64)(unsafe.Add(a, uint32(g)+1376))
	cDx = *(*int64)(unsafe.Add(a, uint32(g)+1536))
	cDy = *(*int64)(unsafe.Add(a, uint32(g)+1384))
	cDz = *(*int64)(unsafe.Add(a, uint32(g)+1440))
	cDA = *(*int64)(unsafe.Add(a, uint32(g)+1288))
	cDB = *(*int64)(unsafe.Add(a, uint32(g)+1504))
	cDC = *(*int64)(unsafe.Add(a, uint32(g)+1352))
	cDD = *(*int64)(unsafe.Add(a, uint32(g)+1208))
	coe = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+2148))))
	*(*int64)(unsafe.Add(a, uint32(d)+1184)) = cDD
	cof = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(cof)
	a7a = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if a7a != 0 {
		goto qn
	}
	Z0 = 0
qo:
	coi = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(coi)
	DU = cDz + cDA
	bi5 = cDB + cDC
	bi6 = cDx + cDy + cDw + cDv
	bi7 = DU - (bi5 + bi6)
	bi8 = 0
	if bi8 < bi7 {
		goto qp
	}
	bi9 = bi8
qq:
	*(*int64)(unsafe.Add(a, uint32(d)+1184)) = bi9
	if Z0 != 0 {
		goto qr
	}
qs:
	if DU < 1000 {
		goto fR
	}
	cok = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(cok)
	if DU != 9223372036854775807 {
		goto qt
	}
	bk0 = math.Float64frombits(uint64(0x7ff0000000000000))
qu:
	*(*int32)(unsafe.Add(a, uint32(d)+1184)) = base.I32_trunc_sat_f64_u(base.F64_div(base.F64_convert_i32_u(coe), bk0))
	a7b = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if a7b == 0 {
		goto fR
	}
	m.StepsLeft = b - 1
	m.T0[a7b].(func(*base.Module, int32, int32))(m, 34, d+1184)
	a = m.M
	b = m.StepsLeft
	col = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(col) {
		goto b
	}
fR:
	cDE = *(*int64)(unsafe.Add(a, uint32(g)+1432))
	*(*int64)(unsafe.Add(a, uint32(d)+1184)) = cDE
	com = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(com)
	a7c = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if a7c != 0 {
		goto qv
	}
	pz = 0
qw:
	a7d = *(*int32)(unsafe.Add(a, uint32(g)))
	cop = int32(*(*uint8)(unsafe.Add(a, uint32(a7d)+3238)))
	if cop != 1 {
		pA = pz
		goto bk
	}
	coq = *(*int32)(unsafe.Add(a, uint32(a7d)+uint32(_consts[18])))
	if coq == 0 {
		pA = pz
		goto bk
	}
	cDF = *(*int64)(unsafe.Add(a, uint32(g)+1864))
	*(*int64)(unsafe.Add(a, uint32(d)+1184)) = cDF
	cor = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(cor)
	if pz == 0 {
		goto qx
	}
	m.StepsLeft = b - 1
	m.T0[pz].(func(*base.Module, int32, int32))(m, 15, d+1184)
	a = m.M
	b = m.StepsLeft
	cos = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 2 < uint32(cos) {
		goto b
	}
	cot = *(*int32)(unsafe.Add(a, uint32(U)+80))
	pA = cot
bk:
	*(*int64)(unsafe.Add(a, uint32(d)+1184)) = cDr + cDs + cDq + cDp + cDo + cDn + cDm + cDl
	cou = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(cou)
	if pA == 0 {
		goto bl
	}
	zH = d + 1184
	m.StepsLeft = b - 1
	m.T0[pA].(func(*base.Module, int32, int32))(m, 16, zH)
	a = m.M
	b = m.StepsLeft
	cov = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(cov) {
		goto b
	}
	a7e = *(*int32)(unsafe.Add(a, uint32(U)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+1184)) = bi6 + cDu + cDt
	cow = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(cow)
	if a7e == 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	m.T0[a7e].(func(*base.Module, int32, int32))(m, 17, zH)
	a = m.M
	b = m.StepsLeft
	cox = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(cox) {
		goto b
	}
	a7f = *(*int32)(unsafe.Add(a, uint32(U)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+1184)) = bi5
	coy = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(coy)
	if a7f == 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	m.T0[a7f].(func(*base.Module, int32, int32))(m, 18, zH)
	a = m.M
	b = m.StepsLeft
	coz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(coz) {
		goto b
	}
	a7g = *(*int32)(unsafe.Add(a, uint32(U)+80))
	a7h = *(*int32)(unsafe.Add(a, uint32(g)+44))
	Z1 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(Z1)
	*(*uint8)(unsafe.Add(a, uint32(d)+1184)) = uint8(base.B2i32(a7h != Z1))
	Z2 = g + 44
	if a7g == Z1 {
		zI = a7h
		Z3 = Z2
		goto bm
	}
	m.StepsLeft = b - 1
	m.T0[a7g].(func(*base.Module, int32, int32))(m, 25, zH)
	a = m.M
	b = m.StepsLeft
	coA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if uint32(coA) <= 2 {
		goto qy
	}
	goto b
bn:
	ctt = *(*int64)(unsafe.Add(a, uint32(c)+3216))
	bbd = 1
	*(*int64)(unsafe.Add(a, uint32(c)+3216)) = ctt + bbd
	ctu = *(*int64)(unsafe.Add(a, uint32(c)+3224))
	*(*int64)(unsafe.Add(a, uint32(c)+3224)) = ctu + bbd
	bse = m.G0
	h = bse - 800
	m.G0 = h
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aL)+856))
	*(*int32)(unsafe.Add(a, uint32(aL)+856)) = 1
	bsf = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+152)) = c
	bsg = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+164)) = uint8(bsg)
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = bsf
	bsh = *(*int32)(unsafe.Add(a, uint32(c)))
	bsi = *(*int32)(unsafe.Add(a, uint32(bsh)+68))
	dq = *(*int32)(unsafe.Add(a, uint32(bsi)+76))
	*(*int32)(unsafe.Add(a, uint32(h)+160)) = dq
	if dq != 0 {
		goto qz
	}
qA:
	*(*int32)(unsafe.Add(a, uint32(c)+3256)) = a7
	alH = *(*int32)(unsafe.Add(a, uint32(c)+3260))
	*(*int32)(unsafe.Add(a, uint32(c)+3264)) = alH
	be = l + 128
	alI = int32(*(*uint8)(unsafe.Add(a, uint32(be)+32)))
	alJ = 2
	alK = base.B2i32(alI != alJ)
	*(*uint8)(unsafe.Add(a, uint32(c)+3236)) = uint8(alK)
	bsu = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	bsv = alK & bsu
	*(*uint8)(unsafe.Add(a, uint32(c)+3272)) = uint8(bsv)
	bsw = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+164)) = uint8(bsw)
	bsx = int32(*(*uint8)(unsafe.Add(a, uint32(be)+32)))
	bM = qj & (base.B2i32(bsx == 0) & base.B2i32(uint32(a7-5) < uint32(alJ)))
	switch alH {
	case 0:
		goto qB
	case 1:
		goto fS
	case 2:
		goto ay
	case 3:
		x = c
		cX = aw
		cY = ak
		cZ = af
		ad = h
		c0 = G
		c1 = l
		c2 = aK
		fu = a7
		c3 = aE
		bn = be
		fv = bM
		c4 = aF
		c5 = aL
		c6 = aG
		c7 = a4
		goto fT
	case 4:
		f = c
		mk = aw
		ml = ak
		mm = af
		mn = h
		mo = G
		mp = l
		mq = aK
		vO = a7
		mr = aE
		aN = be
		vP = bM
		ms = aF
		mt = aL
		mu = aG
		mv = a4
		goto fU
	case 5:
		v = c
		nJ = aw
		nK = ak
		nL = af
		nM = h
		nN = G
		nO = l
		nP = aK
		aRD = a7
		nQ = aE
		nR = be
		nS = bM
		nT = aF
		nU = aL
		nV = aG
		nW = a4
		goto fV
	case 6:
		goto qC
	case 7:
		hW = c
		XT = aw
		XU = ak
		XV = af
		XW = h
		XX = G
		XY = l
		XZ = aK
		X0 = aE
		a3q = be
		a3r = bM
		X1 = aF
		X2 = aL
		X3 = aG
		X4 = a4
		goto fW
	case 8:
		W = c
		yx = aw
		yy = ak
		yz = af
		ai = h
		yA = G
		yB = l
		yC = aK
		yD = aE
		yE = aF
		yF = aL
		yG = aG
		yH = a4
		goto fX
	default:
		bA = c
		bB = aw
		bC = ak
		bD = af
		a1 = h
		bE = G
		bF = l
		bG = aK
		bH = aE
		bI = aF
		bJ = aL
		bK = aG
		bL = a4
	}
l:
	clp = *(*int32)(unsafe.Add(a, uint32(a1)+152))
	clq = *(*int32)(unsafe.Add(a, uint32(a1)+156))
	*(*int32)(unsafe.Add(a, uint32(clp)+136)) = clq
	clr = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+164)))
	if clr == 0 {
		goto fY
	}
	Zr = *(*int32)(unsafe.Add(a, uint32(a1)+160))
	if Zr == 0 {
		goto fY
	}
	cls = 8
	clt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Zr)+8))))
	clu = clt - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Zr)+8)), uint32(clu))
fY:
	*(*int32)(unsafe.Add(a, uint32(bJ)+856)) = bL
	m.G0 = a1 + 800
	T = bA
	zm = bB
	zn = bC
	zo = bD
	g = bE
	zp = bF
	Zt = bG
	J = bH
	f1 = bI
	pu = bK
	goto fH
fZ:
	a7 = af
	aK = 2
	goto bn
om:
	ag5 = *(*int32)(unsafe.Add(a, uint32(c)+3244))
	ql = l + 128
	bnk = m.G0
	aj = bnk - 32
	m.G0 = aj
	G = c + 144
	qm = l + 96
	bnl = *(*int32)(unsafe.Add(a, uint32(qm)+24))
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = bnl
	cs0 = *(*int64)(unsafe.Add(a, uint32(qm)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+28)) = cs0
	cs1 = *(*int64)(unsafe.Add(a, uint32(qm)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+20)) = cs1
	cs2 = *(*int64)(unsafe.Add(a, uint32(qm)))
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = cs2
	ag6 = 16
	EC = aj + ag6
	bnm = m.G0
	qn = bnm - ag6
	m.G0 = qn
	bnn = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	ag7 = Fn918(m, bnn, 1, qn+8)
	a = m.M
	b = m.StepsLeft
	if ag7 != 0 {
		goto qD
	}
	*(*int32)(unsafe.Add(a, uint32(EC)+12)) = 0
	baZ = *(*int64)(unsafe.Add(a, uint32(qn)+8))
	ba0 = 1000000000
	ba1 = base.I64_div_u_s(baZ, ba0)
	*(*int64)(unsafe.Add(a, uint32(EC))) = ba1
	cs3 = baZ - ba1*ba0
	*(*uint32)(unsafe.Add(a, uint32(EC)+8)) = uint32(cs3)
qE:
	m.G0 = qn + 16
	cs4 = int64(*(*int32)(unsafe.Add(a, uint32(aj)+24)))
	cs5 = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	pI = cs4 + cs5*1000000000
	ag8 = *(*int32)(unsafe.Add(a, uint32(G)))
	ag9 = *(*int32)(unsafe.Add(a, uint32(ag8)+3260))
	if ag9 == 0 {
		goto qF
	}
	ahe = ag8
qG:
	qq = *(*int32)(unsafe.Add(a, uint32(ahe)))
	bnq = *(*int32)(unsafe.Add(a, uint32(qq)+64))
	if bnq != 0 {
		goto bo
	}
	ahf = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if ahf == 0 {
		goto bo
	}
	bnr = *(*int32)(unsafe.Add(a, uint32(G)+48))
	ba6 = *(*int64)(unsafe.Add(a, uint32(bnr+ahf*2176-2088)))
	bns = 2
	*(*uint8)(unsafe.Add(a, uint32(aj)+24)) = uint8(bns)
	ba7 = 9223372036854775807
	Af = pI - ba6
	if uint64(ba7) <= uint64(Af) {
		goto qH
	}
	ba8 = Af
qI:
	if 0 < Af {
		goto qJ
	}
	ba9 = Af
qK:
	if uint64(ba6) < uint64(pI) {
		goto qL
	}
	bba = ba9
qM:
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = bba
	ahg = *(*int32)(unsafe.Add(a, uint32(qq)+80))
	if ahg == 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	m.T0[ahg].(func(*base.Module, int32, int32))(m, 36, aj+16)
	a = m.M
	b = m.StepsLeft
	bnt = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+24)))
	if 3 <= uint32(bnt) {
		goto b
	}
bo:
	bnu = *(*int32)(unsafe.Add(a, uint32(G)+2204))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bnu
	cs8 = *(*int64)(unsafe.Add(a, uint32(G)+2196))
	*(*int64)(unsafe.Add(a, uint32(aj))) = cs8
	bnv = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2204)))
	if bnv != 0 {
		goto qN
	}
qO:
	bv = c + 192
	bnx = *(*int32)(unsafe.Add(a, uint32(G)))
	bny = *(*int32)(unsafe.Add(a, uint32(bnx)+3260))
	ahh = *(*int32)(unsafe.Add(a, uint32(G)+52))
	bnz = *(*int32)(unsafe.Add(a, uint32(G)+56))
	if ahh == bnz {
		goto qP
	}
	ahO = ahh
qQ:
	EP = ahO + 1
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = EP
	if EP == 0 {
		goto c
	}
	bnR = *(*int32)(unsafe.Add(a, uint32(bv)))
	ahP = 2176
	cf = bnR + EP*ahP
	ahQ = cf - ahP
	bnS = *(*int32)(unsafe.Add(a, uint32(ql)+8))
	*(*int32)(unsafe.Add(a, uint32(ahQ)+8)) = bnS
	ctj = *(*int64)(unsafe.Add(a, uint32(ql)))
	*(*int64)(unsafe.Add(a, uint32(ahQ))) = ctj
	ahR = int32(*(*uint8)(unsafe.Add(a, uint32(ql)+32)))
	*(*uint8)(unsafe.Add(a, uint32(cf-2144))) = uint8(ahR)
	EQ = l + 144
	ER = cf - 2160
	switch ahR {
	case 0:
		goto qR
	case 1:
		goto qS
	case 2:
		goto bp
	default:
	}
	goto b
qD:
	bno = m.G1
	*(*int32)(unsafe.Add(a, uint32(bno+40))) = ag7
	goto qE
qF:
	qo = *(*int32)(unsafe.Add(a, uint32(G)+48))
	aha = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if aha == 0 {
		goto f0
	}
	ED = qo
qT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bnp = int32(*(*uint8)(unsafe.Add(a, uint32(ED+32))))
	if uint32(bnp) < 3 {
		goto qU
	}
	goto b
f0:
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = 0
	if qo != 2176 {
		goto qV
	}
qW:
	*(*int32)(unsafe.Add(a, uint32(G)+2284)) = 0
	ahc = *(*int32)(unsafe.Add(a, uint32(G)+2280))
	if ahc != 8 {
		goto qX
	}
qY:
	ahd = 0
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = ahd
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = ag5
	qp = *(*int32)(unsafe.Add(a, uint32(G)))
	cs6 = *(*int64)(unsafe.Add(a, uint32(qp)+3208))
	*(*int64)(unsafe.Add(a, uint32(G)+2216)) = cs6
	cs7 = *(*int64)(unsafe.Add(a, uint32(qp)+3216))
	*(*int64)(unsafe.Add(a, uint32(G)+2224)) = cs7
	aba = *(*int64)(unsafe.Add(a, uint32(qp)+3176))
	if base.B2i32(aba == 0) == ahd {
		goto qZ
	}
q0:
	abb = 0
	*(*int64)(unsafe.Add(a, uint32(G)+2176)) = abb
	*(*int64)(unsafe.Add(a, uint32(G)+2120)) = abb
	*(*int64)(unsafe.Add(a, uint32(G)+2184)) = abb
	*(*int32)(unsafe.Add(a, uint32(G)+2192)) = 0
	ahe = qp
	goto qG
qU:
	ahb = ED + 2176
	if uint32(ahb) < uint32(qo+aha*2176) {
		ED = ahb
		goto qT
	}
	goto f0
qV:
	m.StepsLeft = b - 1
	Fn1062(m, qo)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = 2176
	goto qW
qX:
	m.StepsLeft = b - 1
	Fn1062(m, ahc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+2288)) = 0
	*(*int32)(unsafe.Add(a, uint32(G)+2280)) = 8
	goto qY
qZ:
	ba2 = 9223372036854775807
	Ae = pI - aba
	if uint64(ba2) <= uint64(Ae) {
		goto q1
	}
	ba3 = Ae
q2:
	if 0 < Ae {
		goto q3
	}
	ba4 = Ae
q4:
	if uint64(aba) < uint64(pI) {
		goto q5
	}
	ba5 = ba4
q6:
	*(*int64)(unsafe.Add(a, uint32(G)+2296)) = ba5
	goto q0
q1:
	ba3 = ba2
	goto q2
q3:
	ba4 = int64(-9223372036854775807 - 1)
	goto q4
q5:
	ba5 = ba3
	goto q6
qH:
	ba8 = ba7
	goto qI
qJ:
	ba9 = int64(-9223372036854775807 - 1)
	goto qK
qL:
	bba = ba8
	goto qM
qN:
	bnw = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+2204)) = uint8(bnw)
	goto qO
bq:
	m.G0 = aj + 32
	if aw != 0 {
		goto q7
	}
	if af == 16 {
		goto q8
	}
	ah8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	if ah8 == 2 {
		goto f1
	}
	if af == 8 {
		goto q9
	}
	bog = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3185)))
	if bog != 0 {
		goto f1
	}
	cg = 5
ra:
	*(*int32)(unsafe.Add(a, uint32(l)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+128)) = 9223372036854775807
	if 3 <= uint32(ah8) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = cg
	boh = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+160)) = uint8(boh)
	ah9 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+168)) = ah9
	boi = *(*int32)(unsafe.Add(a, _consts[2]))
	if boi == ah9 {
		aQ = cg
		goto g
	}
	boj = *(*int32)(unsafe.Add(a, _consts[3]))
	if boj == 0 {
		aQ = cg
		goto g
	}
	bok = *(*int32)(unsafe.Add(a, _consts[4]))
	if bok == 0 {
		aQ = cg
		goto g
	}
	aia = *(*int32)(unsafe.Add(a, _consts[5]))
	if aia == 0 {
		aQ = cg
		goto g
	}
	bol = *(*int32)(unsafe.Add(a, _consts[6]))
	bom = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bol)))))
	if bom < 3 {
		aQ = cg
		goto g
	}
	if 12 <= uint32(cg) {
		goto bd
	}
	bon = *(*int32)(unsafe.Add(a, uint32(cg<<2)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = bon
	m.StepsLeft = b - 1
	Fn2034(m, 25927184, aia, 3, 8451765, l+80)
	a = m.M
	b = m.StepsLeft
	aQ = cg
g:
	ait = 0
	boY = m.G0
	w = boY - 144
	m.G0 = w
	aiu = *(*int32)(unsafe.Add(a, uint32(c)+3260))
	if aiu != 0 {
		goto rb
	}
	iZ = 2
rc:
	m.G0 = w + 144
	if iZ != 2 {
		goto rd
	}
re:
	if iZ != 0 {
		goto rf
	}
	alF = 9
rg:
	a7 = alF
	aK = iZ
	goto bn
bp:
	bnU = *(*int32)(unsafe.Add(a, uint32(ql)+40))
	*(*int32)(unsafe.Add(a, uint32(cf-2128))) = af
	*(*int32)(unsafe.Add(a, uint32(cf-2136))) = bnU
	ahS = cf - 2124
	ctn = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(ahS))) = ctn
	bnV = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	*(*int32)(unsafe.Add(a, uint32(ahS)+8)) = bnV
	*(*int64)(unsafe.Add(a, uint32(cf-2096))) = pI
	*(*int64)(unsafe.Add(a, uint32(cf-2108))) = 0
	*(*int32)(unsafe.Add(a, uint32(cf-2112))) = bny
	ahT = 2088
	ahU = 0
	base.MemoryFill(m, cf-ahT, ahU, ahT)
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = af
	bnW = 1
	*(*uint8)(unsafe.Add(a, uint32(aj)+24)) = uint8(bnW)
	ahV = *(*int32)(unsafe.Add(a, uint32(qq)+80))
	if ahV == ahU {
		goto f2
	}
	ahW = aj + 16
	m.StepsLeft = b - 1
	m.T0[ahV].(func(*base.Module, int32, int32))(m, 0, ahW)
	a = m.M
	b = m.StepsLeft
	bnX = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+24)))
	if 3 <= uint32(bnX) {
		goto b
	}
	ahX = *(*int32)(unsafe.Add(a, uint32(qq)+80))
	*(*uint8)(unsafe.Add(a, uint32(aj)+16)) = uint8(qj)
	ahY = 0
	*(*uint8)(unsafe.Add(a, uint32(aj)+24)) = uint8(ahY)
	if ahX == ahY {
		goto f2
	}
	m.StepsLeft = b - 1
	m.T0[ahX].(func(*base.Module, int32, int32))(m, 7, ahW)
	a = m.M
	b = m.StepsLeft
	bnY = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+24)))
	if 3 <= uint32(bnY) {
		goto b
	}
f2:
	ES = *(*int32)(unsafe.Add(a, uint32(G)+2304))
	if ES == 0 {
		goto bq
	}
	ahZ = *(*int32)(unsafe.Add(a, uint32(G)))
	bnZ = *(*int32)(unsafe.Add(a, uint32(ahZ)))
	ah0 = *(*int32)(unsafe.Add(a, uint32(bnZ)+68))
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = ag5
	bn0 = 0
	*(*uint8)(unsafe.Add(a, uint32(aj)+17)) = uint8(bn0)
	bn1 = int32(*(*uint8)(unsafe.Add(a, uint32(ahZ)+2836)))
	ah1 = 1
	bn2 = bn1 ^ ah1
	*(*uint8)(unsafe.Add(a, uint32(aj)+16)) = uint8(bn2)
	if ag9 != 0 {
		goto rh
	}
	m.StepsLeft = b - 1
	m.T0[ES].(func(*base.Module, int32, int32, int32))(m, ah0, 0, aj+16)
	a = m.M
	b = m.StepsLeft
	bn3 = *(*int32)(unsafe.Add(a, uint32(G)+2304))
	ah2 = bn3
ri:
	m.StepsLeft = b - 1
	m.T0[ah2].(func(*base.Module, int32, int32, int32))(m, ah0, ah1, aj+16)
	a = m.M
	b = m.StepsLeft
	goto bq
qR:
	ctl = *(*int64)(unsafe.Add(a, uint32(EQ)+8))
	*(*int64)(unsafe.Add(a, uint32(ER)+8)) = ctl
	ctm = *(*int64)(unsafe.Add(a, uint32(EQ)))
	*(*int64)(unsafe.Add(a, uint32(ER))) = ctm
	goto bp
rj:
	bnT = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+2308)) = uint8(bnT)
	goto bq
qP:
	ahi = 0
	iw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if iw != 2176 {
		goto rk
	}
	ahj = 0
	m.StepsLeft = b - 1
	EE = Fn1061(m, 2176)
	a = m.M
	b = m.StepsLeft
	if EE == ahj {
		iz = ahj
		goto R
	}
	ahk = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if ahk == 0 {
		goto br
	}
	ahl = 2176
	bw = ahi
rl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = bw + EE
	bnA = *(*int32)(unsafe.Add(a, uint32(bw+2184)))
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = bnA
	ahm = bw + 2176
	cs9 = *(*int64)(unsafe.Add(a, uint32(ahm)))
	*(*int64)(unsafe.Add(a, uint32(cJ))) = cs9
	ahn = int32(*(*uint8)(unsafe.Add(a, uint32(bw+2208))))
	*(*uint8)(unsafe.Add(a, uint32(cJ+32))) = uint8(ahn)
	EF = bw + 2192
	EG = cJ + 16
	switch ahn {
	case 0:
		goto rm
	case 1:
		goto rn
	case 2:
		goto bs
	default:
	}
bt:
	goto b
R:
	if iz == 0 {
		goto rj
	}
	bnQ = *(*int32)(unsafe.Add(a, uint32(G)+52))
	ahO = bnQ
	goto qQ
f3:
	iz = ahN
	goto R
f4:
	m.StepsLeft = b - 1
	Fn1062(m, ahK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = ahL
	*(*int32)(unsafe.Add(a, uint32(bv))) = ahM
	ahN = 1
	goto f3
ro:
	EJ = 1
	aht = 0
	ahu = ix * 4352
	ahv = ix<<(uint(EJ)%32) | base.B2i32(2175 < uint32(EJ<<(uint(aht-base.I32_clz(ahu-EJ))%32)-ahu))
	m.StepsLeft = b - 1
	EK = Fn1061(m, ahv*2176)
	a = m.M
	b = m.StepsLeft
	if EK == aht {
		ahN = ahi
		goto f3
	}
	ahw = iw
	qr = 0
	ahx = ix
rp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = qr + EK
	cL = iw + qr
	bnH = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = bnH
	cte = *(*int64)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(cK))) = cte
	ahy = 32
	ahz = int32(*(*uint8)(unsafe.Add(a, uint32(cL+ahy))))
	*(*uint8)(unsafe.Add(a, uint32(cK+ahy))) = uint8(ahz)
	ahA = 16
	EL = cL + ahA
	EM = cK + ahA
	switch ahz {
	case 0:
		goto rq
	case 1:
		goto rr
	case 2:
		goto bu
	default:
		goto bt
	}
rs:
	m.StepsLeft = b - 1
	ahs = Fn1061(m, 2176)
	a = m.M
	b = m.StepsLeft
	if ahs != 0 {
		ahK = iw
		ahL = 1
		ahM = ahs
		goto f4
	}
	iz = 0
	goto R
rk:
	ix = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if ix == 0 {
		goto rs
	}
	if uint32(ix) < 493448 {
		goto ro
	}
	iz = 0
	goto R
br:
	ahr = 1
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = ahr
	*(*int32)(unsafe.Add(a, uint32(bv))) = EE
	iz = ahr
	goto R
rt:
	aho = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if aho == 0 {
		goto br
	}
	ahp = *(*int32)(unsafe.Add(a, uint32(bv)))
	EI = ahp
ru:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bnG = int32(*(*uint8)(unsafe.Add(a, uint32(EI+32))))
	if uint32(bnG) < 3 {
		goto rv
	}
	goto bt
bs:
	bnB = *(*int32)(unsafe.Add(a, uint32(bw+2216)))
	*(*int32)(unsafe.Add(a, uint32(cJ+40))) = bnB
	bnC = *(*int32)(unsafe.Add(a, uint32(bw+2224)))
	*(*int32)(unsafe.Add(a, uint32(cJ+48))) = bnC
	EH = bw + 2236
	bnD = *(*int32)(unsafe.Add(a, uint32(EH)))
	*(*int32)(unsafe.Add(a, uint32(cJ+60))) = bnD
	ctd = *(*int64)(unsafe.Add(a, uint32(bw+2228)))
	*(*int64)(unsafe.Add(a, uint32(cJ+52))) = ctd
	bnE = int32(*(*uint8)(unsafe.Add(a, uint32(EH))))
	if bnE != 0 {
		goto rw
	}
rx:
	base.MemoryCopy(m, cJ - -64, bw+2240, int32(2112))
	if uint32(bw+4352) < uint32(ahk*ahl+ahl) {
		bw = ahm
		goto rl
	}
	goto rt
rm:
	ctb = *(*int64)(unsafe.Add(a, uint32(EF)+8))
	*(*int64)(unsafe.Add(a, uint32(EG)+8)) = ctb
	ctc = *(*int64)(unsafe.Add(a, uint32(EF)))
	*(*int64)(unsafe.Add(a, uint32(EG))) = ctc
	goto bs
rn:
	cta = *(*int64)(unsafe.Add(a, uint32(EF)))
	*(*int64)(unsafe.Add(a, uint32(EG))) = cta
	goto bs
rw:
	bnF = 0
	*(*uint8)(unsafe.Add(a, uint32(EH))) = uint8(bnF)
	goto rx
rv:
	ahq = EI + 2176
	if uint32(ahq) < uint32(ahp+aho*2176) {
		EI = ahq
		goto ru
	}
	goto br
ry:
	if qs == 0 {
		goto f5
	}
	EO = iy
rz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bnP = int32(*(*uint8)(unsafe.Add(a, uint32(EO+32))))
	if uint32(bnP) < 3 {
		goto rA
	}
	goto bt
bu:
	ahB = 40
	bnI = *(*int32)(unsafe.Add(a, uint32(cL+ahB)))
	*(*int32)(unsafe.Add(a, uint32(cK+ahB))) = bnI
	ahC = 48
	bnJ = *(*int32)(unsafe.Add(a, uint32(cL+ahC)))
	*(*int32)(unsafe.Add(a, uint32(cK+ahC))) = bnJ
	ahD = 60
	EN = cL + ahD
	bnK = *(*int32)(unsafe.Add(a, uint32(EN)))
	*(*int32)(unsafe.Add(a, uint32(cK+ahD))) = bnK
	ahE = 52
	cti = *(*int64)(unsafe.Add(a, uint32(cL+ahE)))
	*(*int64)(unsafe.Add(a, uint32(cK+ahE))) = cti
	bnL = int32(*(*uint8)(unsafe.Add(a, uint32(EN))))
	if bnL != 0 {
		goto rB
	}
	iy = ahw
	qs = ahx
rC:
	ahF = -64
	base.MemoryCopy(m, cK-ahF, cL-ahF, int32(2112))
	ahG = 2176
	ahH = iy + qs*ahG
	ahI = qr + ahG
	if uint32(iw+ahI) < uint32(ahH) {
		ahw = iy
		qr = ahI
		ahx = qs
		goto rp
	}
	goto ry
rq:
	ctg = *(*int64)(unsafe.Add(a, uint32(EL)+8))
	*(*int64)(unsafe.Add(a, uint32(EM)+8)) = ctg
	cth = *(*int64)(unsafe.Add(a, uint32(EL)))
	*(*int64)(unsafe.Add(a, uint32(EM))) = cth
	goto bu
rr:
	ctf = *(*int64)(unsafe.Add(a, uint32(EL)))
	*(*int64)(unsafe.Add(a, uint32(EM))) = ctf
	goto bu
rB:
	bnM = 0
	*(*uint8)(unsafe.Add(a, uint32(EN))) = uint8(bnM)
	bnN = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bnO = *(*int32)(unsafe.Add(a, uint32(bv)))
	iy = bnO
	qs = bnN
	goto rC
f5:
	ahK = iy
	ahL = ahv
	ahM = EK
	goto f4
rA:
	ahJ = EO + 2176
	if uint32(ahJ) < uint32(ahH) {
		EO = ahJ
		goto rz
	}
	goto f5
qS:
	ctk = *(*int64)(unsafe.Add(a, uint32(EQ)))
	*(*int64)(unsafe.Add(a, uint32(ER))) = ctk
	goto bp
rh:
	ah2 = ES
	goto ri
q7:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = 1
	bn4 = *(*int32)(unsafe.Add(a, _consts[2]))
	if bn4 == 0 {
		goto S
	}
	bn5 = *(*int32)(unsafe.Add(a, _consts[3]))
	if bn5 == 0 {
		goto S
	}
	bn6 = *(*int32)(unsafe.Add(a, _consts[4]))
	if bn6 == 0 {
		goto S
	}
	ah3 = *(*int32)(unsafe.Add(a, _consts[5]))
	if ah3 == 0 {
		goto S
	}
	bn7 = *(*int32)(unsafe.Add(a, _consts[6]))
	bn8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bn7)))))
	if bn8 < 3 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 8526532
	m.StepsLeft = b - 1
	Fn2034(m, 25927184, ah3, 3, 8451765, l)
	a = m.M
	b = m.StepsLeft
S:
	*(*int32)(unsafe.Add(a, uint32(l)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+128)) = 9223372036854775807
	bn9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	if 3 <= uint32(bn9) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+168)) = 0
	ah4 = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+160)) = uint8(ah4)
	ah5 = 6
	if af != ah5 {
		aQ = 1
		goto g
	}
	a7 = ah5
	aK = ah4
	goto bn
q8:
	*(*int32)(unsafe.Add(a, uint32(l)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+128)) = 9223372036854775807
	boa = int32(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	if 3 <= uint32(boa) {
		goto b
	}
	dn = 2
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = dn
	*(*uint8)(unsafe.Add(a, uint32(l)+160)) = uint8(dn)
	ah6 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+168)) = ah6
	bob = *(*int32)(unsafe.Add(a, _consts[2]))
	if bob == ah6 {
		aQ = dn
		goto g
	}
	boc = *(*int32)(unsafe.Add(a, _consts[3]))
	if boc == 0 {
		aQ = dn
		goto g
	}
	bod = *(*int32)(unsafe.Add(a, _consts[4]))
	if bod == 0 {
		aQ = dn
		goto g
	}
	ah7 = *(*int32)(unsafe.Add(a, _consts[5]))
	if ah7 == 0 {
		aQ = dn
		goto g
	}
	boe = *(*int32)(unsafe.Add(a, _consts[6]))
	bof = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(boe)))))
	if bof < 3 {
		aQ = dn
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 8526517
	m.StepsLeft = b - 1
	Fn2034(m, 25927184, ah7, 3, 8451765, l+16)
	a = m.M
	b = m.StepsLeft
	aQ = dn
	goto g
f1:
	boo = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(int32(1))))
	aib = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aib == 0 {
		goto rD
	}
	aic = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aid = aic + aib<<2
	iA = 0
	do = aic
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ET = *(*int32)(unsafe.Add(a, uint32(do)))
	boq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ET)+20))))
	bor = *(*int32)(unsafe.Add(a, uint32(ET)+40))
	if uint32(boq) < uint32(bor) {
		iB = iA
		iC = ET
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(l)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+128)) = 9223372036854775807
	bos = int32(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	if 3 <= uint32(bos) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = 7
	bot = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+160)) = uint8(bot)
	aie = 0
	*(*int32)(unsafe.Add(a, uint32(l)+168)) = aie
	bou = *(*int32)(unsafe.Add(a, _consts[2]))
	if bou == aie {
		goto T
	}
	bov = *(*int32)(unsafe.Add(a, _consts[3]))
	if bov == 0 {
		goto T
	}
	bow = *(*int32)(unsafe.Add(a, _consts[4]))
	if bow == 0 {
		goto T
	}
	aif = *(*int32)(unsafe.Add(a, _consts[5]))
	if aif == 0 {
		goto T
	}
	box = *(*int32)(unsafe.Add(a, _consts[6]))
	boy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(box)))))
	if boy < 3 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = 8461620
	m.StepsLeft = b - 1
	Fn2034(m, 25927184, aif, 3, 8451765, l - -64)
	a = m.M
	b = m.StepsLeft
T:
	EU = *(*int32)(unsafe.Add(a, uint32(do)))
	aig = *(*int32)(unsafe.Add(a, uint32(EU)+12))
	if aig == 0 {
		iB = iA
		iC = EU
		goto f7
	}
	if 4 < uint32(aig) {
		goto rE
	}
	aih = iA
rF:
	iB = aih
	iC = EU
f7:
	boz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iC)+48))))
	boA = *(*int32)(unsafe.Add(a, uint32(iC)+64))
	if uint32(boz) < uint32(boA) {
		iD = iB
		iE = iC
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(l)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+128)) = 9223372036854775807
	boB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	if 3 <= uint32(boB) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = 6
	boC = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+160)) = uint8(boC)
	aii = 0
	*(*int32)(unsafe.Add(a, uint32(l)+168)) = aii
	boD = *(*int32)(unsafe.Add(a, _consts[2]))
	if boD == aii {
		goto U
	}
	boE = *(*int32)(unsafe.Add(a, _consts[3]))
	if boE == 0 {
		goto U
	}
	boF = *(*int32)(unsafe.Add(a, _consts[4]))
	if boF == 0 {
		goto U
	}
	aij = *(*int32)(unsafe.Add(a, _consts[5]))
	if aij == 0 {
		goto U
	}
	boG = *(*int32)(unsafe.Add(a, _consts[6]))
	boH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(boG)))))
	if boH < 3 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = 8461601
	m.StepsLeft = b - 1
	Fn2034(m, 25927184, aij, 3, 8451765, l+48)
	a = m.M
	b = m.StepsLeft
U:
	EV = *(*int32)(unsafe.Add(a, uint32(do)))
	aik = *(*int32)(unsafe.Add(a, uint32(EV)+12))
	if aik == 0 {
		iD = iB
		iE = EV
		goto f8
	}
	if 4 < uint32(aik) {
		goto rG
	}
	ail = iB
rH:
	iD = ail
	iE = EV
f8:
	boI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iE)+72))))
	boJ = *(*int32)(unsafe.Add(a, uint32(iE)+88))
	if uint32(boI) < uint32(boJ) {
		iF = iD
		qt = iE
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(l)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+128)) = 9223372036854775807
	boK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	if 3 <= uint32(boK) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = 11
	boL = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+160)) = uint8(boL)
	aim = 0
	*(*int32)(unsafe.Add(a, uint32(l)+168)) = aim
	boM = *(*int32)(unsafe.Add(a, _consts[2]))
	if boM == aim {
		goto V
	}
	boN = *(*int32)(unsafe.Add(a, _consts[3]))
	if boN == 0 {
		goto V
	}
	boO = *(*int32)(unsafe.Add(a, _consts[4]))
	if boO == 0 {
		goto V
	}
	ain = *(*int32)(unsafe.Add(a, _consts[5]))
	if ain == 0 {
		goto V
	}
	boP = *(*int32)(unsafe.Add(a, _consts[6]))
	boQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(boP)))))
	if boQ < 3 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 8461581
	m.StepsLeft = b - 1
	Fn2034(m, 25927184, ain, 3, 8451765, l+32)
	a = m.M
	b = m.StepsLeft
V:
	EW = *(*int32)(unsafe.Add(a, uint32(do)))
	aio = *(*int32)(unsafe.Add(a, uint32(EW)+12))
	if aio == 0 {
		iF = iD
		qt = EW
		goto f9
	}
	if 4 < uint32(aio) {
		goto rI
	}
	aip = iD
rJ:
	iF = aip
	qt = EW
f9:
	boR = *(*int32)(unsafe.Add(a, uint32(c)+3260))
	if boR != 0 {
		goto rK
	}
rL:
	aiq = do + 4
	if aiq != aid {
		iA = iF
		do = aiq
		goto f6
	}
	boU = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(int32(1))))
	if iF != 0 {
		aQ = iF
		goto g
	}
	goto fZ
q9:
	cg = 9
	goto ra
rD:
	bop = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(int32(1))))
	goto fZ
rM:
	boX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(int32(1))))
	aQ = air
	goto g
rE:
	aih = 7
	goto rF
rG:
	ail = 6
	goto rH
rI:
	aip = 11
	goto rJ
rN:
	*(*int32)(unsafe.Add(a, uint32(l)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+128)) = 9223372036854775807
	boV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	if 3 <= uint32(boV) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+168)) = 0
	boW = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+160)) = uint8(boW)
	air = 8
	ais = do + 4
	if ais != aid {
		iA = air
		do = ais
		goto f6
	}
	goto rM
rK:
	boS = int32(*(*uint8)(unsafe.Add(a, uint32(qt)+2316)))
	boT = *(*int32)(unsafe.Add(a, uint32(qt)+12))
	if boS != base.B2i32(boT != 0) {
		goto rN
	}
	goto rL
ga:
	goto k
gb:
	bsc = m.G1
	*(*int32)(unsafe.Add(a, uint32(bsc+40))) = alE
	goto ga
gc:
	bsb = m.G1
	*(*int32)(unsafe.Add(a, uint32(bsb+40))) = alD
	goto r
gd:
	bsa = m.G1
	*(*int32)(unsafe.Add(a, uint32(bsa+40))) = alC
	goto ga
ge:
	br9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(br9+40))) = alB
	goto r
rb:
	boZ = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = c
	bo0 = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+100)) = uint8(bo0)
	*(*int32)(unsafe.Add(a, uint32(w)+92)) = boZ
	bo1 = *(*int32)(unsafe.Add(a, uint32(c)))
	bo2 = *(*int32)(unsafe.Add(a, uint32(bo1)+68))
	dp = *(*int32)(unsafe.Add(a, uint32(bo2)+76))
	*(*int32)(unsafe.Add(a, uint32(w)+96)) = dp
	if dp != 0 {
		goto rO
	}
	aiw = aiu
rP:
	bpf = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+100)) = uint8(bpf)
	switch aiw {
	case 0, 8:
		goto rQ
	case 1:
		goto rR
	case 2:
		goto gf
	case 3:
		goto rS
	case 4:
		goto rT
	case 5:
		goto rU
	case 6:
		goto rV
	default:
	}
D:
	br1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2452)))
	if br1 == 0 {
		goto rW
	}
rX:
	br3 = *(*int32)(unsafe.Add(a, uint32(w)+88))
	br4 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	*(*int32)(unsafe.Add(a, uint32(br3)+136)) = br4
	br5 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+100)))
	if br5 == 0 {
		goto gg
	}
	GI = *(*int32)(unsafe.Add(a, uint32(w)+96))
	if GI == 0 {
		goto gg
	}
	br6 = 8
	br7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(GI)+8))))
	br8 = br7 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(GI)+8)), uint32(br8))
gg:
	iZ = base.B2i32(aQ == 2)
	goto rc
rO:
	bo3 = 8572163
	bo4 = 0
	bo5 = w + 96
	aiv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dp)+8))))
	bo6 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if uint32(bo6) <= uint32(aiv) {
		goto rY
	}
rZ:
	bo7 = 4
	bo8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dp)+4))))
	iG = bo8 + aiv*40
	bo9 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(iG))), uint32(bo3))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(iG)+4)), uint32(bo4))
	bpa = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(iG)+8)), uint32(bo5))
	bpb = 1769601
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(iG)+32)), uint32(bpb))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(iG)+24)), uint32(bo9))
	bpc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dp)+8))))
	bpd = bpc + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dp)+8)), uint32(bpd))
	bpe = *(*int32)(unsafe.Add(a, uint32(c)+3260))
	aiw = bpe
	goto rP
rY:
	m.StepsLeft = b - 1
	Fn5250(m, dp)
	a = m.M
	b = m.StepsLeft
	goto rZ
bv:
	akk = 1
	bqU = 4020
	bqV = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(eY)+4020)), base.Ui32(akk)))
	bqW = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(eY)+4020)), base.Ui32(akk)))
	Ai = 0
	*(*int64)(unsafe.Add(a, uint32(w)+120)) = Ai
	*(*int64)(unsafe.Add(a, uint32(w)+128)) = Ai
	bqX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = Ai
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = Ai
	m.StepsLeft = b - 1
	bqY = Fn3480(m, bqX, w+24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	akl = Fn1044(m, c+6328)
	a = m.M
	b = m.StepsLeft
	if akl == 0 {
		goto r0
	}
	alC = akl
	goto gd
bw:
	bqT = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(eY)+4020)), base.Ui32(int32(1))))
	goto bv
rT:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	bqB = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e0)+4020)), base.Ui32(int32(1))))
	aj4 = *(*int32)(unsafe.Add(a, uint32(e0)+944))
	aj5 = aj4 << 2
	FU = *(*int32)(unsafe.Add(a, uint32(e0)+940))
	if aj4 == 0 {
		iP = FU
		goto gh
	}
	qF = FU
	aj6 = aj5
r1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bqC = *(*int32)(unsafe.Add(a, uint32(qF)))
	bqD = int32(*(*uint8)(unsafe.Add(a, uint32(bqC)+16)))
	if bqD != 1 {
		iP = qF
		goto gh
	}
	aj7 = 4
	aj8 = aj6 - aj7
	if aj8 != 0 {
		qF = qF + aj7
		aj6 = aj8
		goto r1
	}
bx:
	bqG = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e0)+4020)), base.Ui32(int32(1))))
by:
	F1 = 1
	bqP = 4020
	bqQ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e0)+4020)), base.Ui32(F1)))
	bqR = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e0)+4020)), base.Ui32(F1)))
	bqS = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+3238)) = uint8(bqS)
	*(*uint8)(unsafe.Add(a, uint32(c)+3608)) = uint8(F1)
	goto D
rU:
	bqA = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+3238)) = uint8(bqA)
	goto D
rV:
	bqz = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = uint8(bqz)
	aj1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if aj1 == 0 {
		goto D
	}
	FT = aj1
r2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj2 = *(*int32)(unsafe.Add(a, uint32(FT)+2336))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = aj2
	if aj2 == 0 {
		goto r3
	}
r4:
	*(*int32)(unsafe.Add(a, uint32(FT)+2336)) = 1
	aj3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if aj3 != 0 {
		FT = aj3
		goto r2
	}
	goto D
bz:
	aj0 = 1
	bqy = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(aj0)))
	*(*int32)(unsafe.Add(a, uint32(c)+3260)) = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+3192)), uint32(aj0))
	goto D
rS:
	aiU = 25954296
	*(*int32)(unsafe.Add(a, uint32(w)+136)) = aiU
	*(*int64)(unsafe.Add(a, uint32(w)+124)) = 4294967296
	aiV = w + 132
	*(*int32)(unsafe.Add(a, uint32(w)+120)) = aiV
	m.StepsLeft = b - 1
	aiW = Fn1044(m, aiU)
	a = m.M
	b = m.StepsLeft
	if aiW == 0 {
		goto r5
	}
	alC = aiW
	goto gd
gf:
	bpu = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(int32(1))))
	aiK = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aiL = aiK << 2
	iH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if aiK == 0 {
		iI = iH
		goto gi
	}
	bpv = *(*int32)(unsafe.Add(a, uint32(iH)))
	bpw = *(*int32)(unsafe.Add(a, uint32(bpv)+12))
	if bpw != 0 {
		iI = iH
		goto gi
	}
	aiM = iH
	E7 = aiL - 4
r6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E7 == 0 {
		goto bz
	}
	aiN = 4
	E8 = aiM + aiN
	bpx = *(*int32)(unsafe.Add(a, uint32(E8)))
	bpy = *(*int32)(unsafe.Add(a, uint32(bpx)+12))
	if bpy == 0 {
		aiM = E8
		E7 = E7 - aiN
		goto r6
	}
	iI = E8
gi:
	aiO = aiL + iH
	if iI == aiO {
		goto bz
	}
	bpz = *(*int32)(unsafe.Add(a, uint32(iI)))
	iJ = iI
	E9 = bpz
r7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fa = 0
	*(*int32)(unsafe.Add(a, uint32(E9)+12)) = Fa
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(E9)+8)), uint32(Fa))
	Fb = *(*int32)(unsafe.Add(a, uint32(iJ)))
	Fc = -1
	*(*int32)(unsafe.Add(a, uint32(Fb)+92)) = Fc
	*(*int32)(unsafe.Add(a, uint32(Fb)+68)) = Fc
	*(*int32)(unsafe.Add(a, uint32(Fb)+44)) = Fc
	K = *(*int32)(unsafe.Add(a, uint32(iJ)))
	L = 25953020
	*(*int32)(unsafe.Add(a, uint32(K)+568)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+564)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+560)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+556)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+552)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+548)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+544)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+540)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+536)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+532)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+528)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+524)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+520)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+516)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+512)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+508)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+504)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+500)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+496)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+492)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+488)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+484)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+480)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+476)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+472)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+468)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+464)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+460)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+456)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+452)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+448)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+444)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+440)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+436)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+432)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+428)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+424)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+420)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+416)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+412)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+408)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+404)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+400)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+396)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+392)) = L
	bpA = *(*int32)(unsafe.Add(a, uint32(iJ)))
	Fd = Fa
r8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aiP = Fd + bpA
	Fe = aiP + 752
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)))
	if Ff != 0 {
		goto r9
	}
sa:
	aiR = Fd + 4
	if aiR != 180 {
		Fd = aiR
		goto r8
	}
	qx = iJ + 4
sb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if qx == aiO {
		goto bz
	}
	aiS = *(*int32)(unsafe.Add(a, uint32(qx)))
	aiT = qx + 4
	bpE = *(*int32)(unsafe.Add(a, uint32(aiS)+12))
	if bpE == 0 {
		qx = aiT
		goto sb
	}
	iJ = aiT - 4
	E9 = aiS
	goto r7
rR:
	bpg = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))), uint32(bpg))
	bbb = 0
	*(*int64)(unsafe.Add(a, uint32(w)+112)) = bbb
	*(*int64)(unsafe.Add(a, uint32(w)+104)) = bbb
	aix = 25954296
	*(*int32)(unsafe.Add(a, uint32(w)+136)) = aix
	aiy = w + 132
	*(*int32)(unsafe.Add(a, uint32(w)+120)) = aiy
	*(*int64)(unsafe.Add(a, uint32(w)+124)) = 4294967296
	m.StepsLeft = b - 1
	aiz = Fn1044(m, aix)
	a = m.M
	b = m.StepsLeft
	if aiz != 0 {
		alE = aiz
		goto gb
	}
	cto = *(*int64)(unsafe.Add(a, uint32(w)+112))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cto
	ctp = *(*int64)(unsafe.Add(a, uint32(w)+104))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ctp
	m.StepsLeft = b - 1
	bph = Fn3478(m, c+4616, w+120, w+8)
	a = m.M
	b = m.StepsLeft
	cM = *(*int32)(unsafe.Add(a, uint32(w)+136))
	EX = 0
	qu = *(*int32)(unsafe.Add(a, uint32(cM)))
	aiA = qu & 128
	bpi = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	aiB = qu & 15
	if aiB == EX {
		EZ = EX
		E0 = EX
		goto bA
	}
	aiC = m.G1
	qv = aiC + 52
	bpj = *(*int32)(unsafe.Add(a, uint32(qv)+20))
	aiD = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	if bpj != aiD&1073741823 {
		E4 = 63
		goto bB
	}
	if qu&3 != 1 {
		goto gj
	}
	aiE = *(*int32)(unsafe.Add(a, uint32(cM)+20))
	if aiE == 0 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(cM)+20)) = aiE - 1
	E5 = 0
sc:
	if E5 != 0 {
		alD = E5
		goto gc
	}
	bpm = *(*int32)(unsafe.Add(a, uint32(w)+124))
	if bpm != 0 {
		goto sd
	}
se:
	*(*int32)(unsafe.Add(a, uint32(w)+124)) = 0
	aiJ = *(*int32)(unsafe.Add(a, uint32(w)+120))
	if aiy != aiJ {
		goto sf
	}
sg:
	bps = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))), uint32(bps))
	bpt = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(c)+3196)), base.Ui32(int32(15)), base.Ui32(int32(99))))
	goto gf
rQ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608135
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	E5 = E4
	goto sc
bA:
	E1 = cM + 4
sh:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)))
	bpk = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(E1))), base.Ui32(E2), base.Ui32(EZ)))
	if E2 != bpk {
		goto sh
	}
	E3 = 0
	if base.B2i32(aiB == E3)|base.B2i32(aiA == E3) == E3 {
		goto si
	}
sj:
	qw = 0
	if base.B2i32(bpi == qw)&base.B2i32(qw <= E2) != 0 {
		E4 = qw
		goto bB
	}
	bpl = base.AtomicNotify(m, E1, int32(0), int32(1))
	E4 = qw
	goto bB
gj:
	if aiA != 0 {
		goto sk
	}
sl:
	aiF = aiD << 1 & (qu << 29) >> 31 & 2147483647
	aiG = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	EY = *(*int32)(unsafe.Add(a, uint32(cM)+16))
	*(*int32)(unsafe.Add(a, uint32(aiG))) = EY
	if EY == aiC+124 {
		EZ = aiF
		E0 = qv
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(EY-4))) = aiG
	EZ = aiF
	E0 = qv
	goto bA
sk:
	*(*int32)(unsafe.Add(a, uint32(qv)+80)) = cM + 16
	goto sl
si:
	*(*int32)(unsafe.Add(a, uint32(E0)+80)) = 0
	goto sj
sd:
	aiH = ait
	E6 = 0
sm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bpn = *(*int32)(unsafe.Add(a, uint32(w)+120))
	bpo = *(*int32)(unsafe.Add(a, uint32(bpn+E6)))
	bpp = *(*int32)(unsafe.Add(a, _consts[12]))
	bpq = *(*int32)(unsafe.Add(a, uint32(bpp)+324))
	m.StepsLeft = b - 1
	m.T0[bpq].(func(*base.Module, int32))(m, bpo)
	a = m.M
	b = m.StepsLeft
	aiI = aiH + 1
	bpr = *(*int32)(unsafe.Add(a, uint32(w)+124))
	if uint32(aiI) < uint32(bpr) {
		aiH = aiI
		E6 = E6 + 4
		goto sm
	}
	goto se
sf:
	m.StepsLeft = b - 1
	Fn1062(m, aiJ)
	a = m.M
	b = m.StepsLeft
	goto sg
r9:
	aiQ = aiP + 572
	Fg = *(*int32)(unsafe.Add(a, uint32(aiQ)))
	if Fg == 0 {
		goto sn
	}
	bpB = *(*int32)(unsafe.Add(a, uint32(Fg)+8))
	bpC = *(*int32)(unsafe.Add(a, uint32(Ff)+8))
	*(*int32)(unsafe.Add(a, uint32(Fg)+8)) = bpC
	bpD = *(*int32)(unsafe.Add(a, uint32(Fe)))
	*(*int32)(unsafe.Add(a, uint32(bpD)+8)) = bpB
so:
	*(*int32)(unsafe.Add(a, uint32(Fe))) = 0
	goto sa
sn:
	*(*int32)(unsafe.Add(a, uint32(aiQ))) = Ff
	goto so
r5:
	aiX = c + 4680
	bpF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	if bpF&-2 == 2 {
		goto sp
	}
	Ah = 0
	*(*int64)(unsafe.Add(a, uint32(w)+80)) = Ah
	*(*int64)(unsafe.Add(a, uint32(w)+72)) = Ah
	*(*int64)(unsafe.Add(a, uint32(w)+56)) = Ah
	*(*int64)(unsafe.Add(a, uint32(w)+64)) = Ah
	m.StepsLeft = b - 1
	bpJ = Fn3478(m, aiX, w+120, w+56)
	a = m.M
	b = m.StepsLeft
sq:
	cN = *(*int32)(unsafe.Add(a, uint32(w)+136))
	Fh = 0
	qy = *(*int32)(unsafe.Add(a, uint32(cN)))
	aiZ = qy & 128
	bpK = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	ai0 = qy & 15
	if ai0 == Fh {
		Fj = Fh
		Fk = Fh
		goto bC
	}
	ai1 = m.G1
	qz = ai1 + 52
	bpL = *(*int32)(unsafe.Add(a, uint32(qz)+20))
	ai2 = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if bpL != ai2&1073741823 {
		Fo = 63
		goto bD
	}
	if qy&3 != 1 {
		goto gk
	}
	ai3 = *(*int32)(unsafe.Add(a, uint32(cN)+20))
	if ai3 == 0 {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(cN)+20)) = ai3 - 1
	Fp = 0
sr:
	if Fp == 0 {
		goto ss
	}
	alB = Fp
	goto ge
sp:
	bpG = 1
	bpH = 4792
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))), uint32(bpG))
	Ag = 0
	*(*int64)(unsafe.Add(a, uint32(w)+80)) = Ag
	*(*int64)(unsafe.Add(a, uint32(w)+72)) = Ag
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = Ag
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = Ag
	m.StepsLeft = b - 1
	bpI = Fn3478(m, aiX, w+120, w+40)
	a = m.M
	b = m.StepsLeft
	aiY = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))), uint32(aiY))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = uint8(aiY)
	goto sq
bD:
	Fp = Fo
	goto sr
bC:
	Fl = cN + 4
st:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)))
	bpM = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(Fl))), base.Ui32(Fm), base.Ui32(Fj)))
	if Fm != bpM {
		goto st
	}
	Fn = 0
	if base.B2i32(ai0 == Fn)|base.B2i32(aiZ == Fn) == Fn {
		goto su
	}
sv:
	qA = 0
	if base.B2i32(bpK == qA)&base.B2i32(qA <= Fm) != 0 {
		Fo = qA
		goto bD
	}
	bpN = base.AtomicNotify(m, Fl, int32(0), int32(1))
	Fo = qA
	goto bD
gk:
	if aiZ != 0 {
		goto sw
	}
sx:
	ai4 = ai2 << 1 & (qy << 29) >> 31 & 2147483647
	ai5 = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	Fi = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	*(*int32)(unsafe.Add(a, uint32(ai5))) = Fi
	if Fi == ai1+124 {
		Fj = ai4
		Fk = qz
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(Fi-4))) = ai5
	Fj = ai4
	Fk = qz
	goto bC
sw:
	*(*int32)(unsafe.Add(a, uint32(qz)+80)) = cN + 16
	goto sx
su:
	*(*int32)(unsafe.Add(a, uint32(Fk)+80)) = 0
	goto sv
ss:
	bpO = *(*int32)(unsafe.Add(a, uint32(w)+124))
	if bpO != 0 {
		goto sy
	}
sz:
	*(*int32)(unsafe.Add(a, uint32(w)+124)) = 0
	ai8 = *(*int32)(unsafe.Add(a, uint32(w)+120))
	if aiV != ai8 {
		goto sA
	}
sB:
	ai9 = *(*int32)(unsafe.Add(a, uint32(c)+2612))
	if ai9 != 0 {
		goto sC
	}
sD:
	ajp = *(*int32)(unsafe.Add(a, uint32(c)+2624))
	if ajp != 0 {
		goto sE
	}
sF:
	*(*int32)(unsafe.Add(a, uint32(c)+2624)) = 0
	ajs = *(*int32)(unsafe.Add(a, uint32(c)+3540))
	if ajs != 0 {
		goto sG
	}
sH:
	ajC = *(*int32)(unsafe.Add(a, uint32(c)+3544))
	if ajC != 0 {
		goto sI
	}
sJ:
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	bp3 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(eY)+4020)), base.Ui32(int32(1))))
	ajM = *(*int32)(unsafe.Add(a, uint32(eY)+944))
	ajN = ajM << 2
	iK = *(*int32)(unsafe.Add(a, uint32(eY)+940))
	if ajM == 0 {
		f4 = iK
		goto gl
	}
	bp4 = *(*int32)(unsafe.Add(a, uint32(iK)))
	bp5 = *(*int32)(unsafe.Add(a, uint32(bp4)+12))
	if bp5 != 0 {
		f4 = iK
		goto gl
	}
	ajO = iK
	FF = ajN - 4
sK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if FF == 0 {
		goto bw
	}
	ajP = 4
	FG = ajO + ajP
	bp6 = *(*int32)(unsafe.Add(a, uint32(FG)))
	bp7 = *(*int32)(unsafe.Add(a, uint32(bp6)+12))
	if bp7 == 0 {
		ajO = FG
		FF = FF - ajP
		goto sK
	}
	f4 = FG
gl:
	qB = ajN + iK
	if f4 == qB {
		goto bw
	}
	ajQ = *(*int32)(unsafe.Add(a, uint32(f4)))
	bp8 = *(*int32)(unsafe.Add(a, uint32(ajQ)+1756))
	if bp8 == 0 {
		goto sL
	}
	ajR = f4
	FJ = ajQ
sM:
	bqb = *(*int32)(unsafe.Add(a, uint32(FJ)+1752))
	bqc = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(eY)+4020)), base.Ui32(int32(1))))
	qC = bqb
	FK = ajR
	FL = FJ
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ajS = *(*int32)(unsafe.Add(a, uint32(qC)))
	ajT = *(*int32)(unsafe.Add(a, uint32(ajS)+76))
	if ajT != 0 {
		goto sN
	}
sO:
	*(*int32)(unsafe.Add(a, uint32(ajS)+76)) = 0
	FO = qC + 4
	ajW = *(*int32)(unsafe.Add(a, uint32(FL)+1752))
	if uint32(ajW) <= uint32(FO) {
		goto sP
	}
sQ:
	FP = FK + 8
	qE = FK + 4
sR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if qE == qB {
		goto bv
	}
	ajX = 4
	FQ = *(*int32)(unsafe.Add(a, uint32(qE)))
	ajY = qE + ajX
	bqt = *(*int32)(unsafe.Add(a, uint32(FQ)+12))
	if bqt == 0 {
		FP = FP + ajX
		qE = ajY
		goto sR
	}
	bqu = *(*int32)(unsafe.Add(a, uint32(FQ)+1756))
	if bqu != 0 {
		goto sS
	}
	iO = FP
sT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iO == qB {
		goto bv
	}
	FR = *(*int32)(unsafe.Add(a, uint32(iO)))
	bqv = *(*int32)(unsafe.Add(a, uint32(FR)+12))
	if bqv != 0 {
		goto sU
	}
sV:
	iO = iO + 4
	goto sT
sy:
	ai6 = ait
	Fq = 0
sW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bpP = *(*int32)(unsafe.Add(a, uint32(w)+120))
	bpQ = *(*int32)(unsafe.Add(a, uint32(bpP+Fq)))
	bpR = *(*int32)(unsafe.Add(a, _consts[12]))
	bpS = *(*int32)(unsafe.Add(a, uint32(bpR)+324))
	m.StepsLeft = b - 1
	m.T0[bpS].(func(*base.Module, int32))(m, bpQ)
	a = m.M
	b = m.StepsLeft
	ai7 = ai6 + 1
	bpT = *(*int32)(unsafe.Add(a, uint32(w)+124))
	if uint32(ai7) < uint32(bpT) {
		ai6 = ai7
		Fq = Fq + 4
		goto sW
	}
	goto sz
sA:
	m.StepsLeft = b - 1
	Fn1062(m, ai8)
	a = m.M
	b = m.StepsLeft
	goto sB
sC:
	bpU = *(*int32)(unsafe.Add(a, uint32(c)+2608))
	aja = ai9 << 2
	Fr = bpU
sX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(Fr)))
	ajb = 0
	*(*int32)(unsafe.Add(a, uint32(am)+48)) = ajb
	*(*uint8)(unsafe.Add(a, uint32(am)+84)) = uint8(ajb)
	ajc = *(*int32)(unsafe.Add(a, uint32(am)+36))
	ajd = 4096
	bpV = *(*int32)(unsafe.Add(a, uint32(am)+40))
	if bpV == ajd {
		Fu = ajc
		Fv = ajd
		goto gn
	}
	m.StepsLeft = b - 1
	Fs = Fn1064(m, ajc, 16384)
	a = m.M
	b = m.StepsLeft
	if Fs == 0 {
		goto sY
	}
	Ft = 4096
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = Ft
	*(*int32)(unsafe.Add(a, uint32(am)+36)) = Fs
	aje = *(*int32)(unsafe.Add(a, uint32(am)+44))
	if uint32(aje) <= uint32(Ft) {
		goto sZ
	}
	ajf = aje
s0:
	*(*int32)(unsafe.Add(a, uint32(am)+44)) = ajf
	Fu = Fs
	Fv = 4096
gn:
	ajg = *(*int32)(unsafe.Add(a, uint32(am)+48))
	ajh = Fv - ajg
	if ajh != 0 {
		goto s1
	}
s2:
	bpY = int32(*(*uint8)(unsafe.Add(a, uint32(am)+69)))
	if bpY == 2 {
		goto gp
	}
	bpZ = 2
	*(*uint8)(unsafe.Add(a, uint32(am)+69)) = uint8(bpZ)
	aji = int32(*(*uint8)(unsafe.Add(a, uint32(am)+68)))
	ajj = *(*int32)(unsafe.Add(a, uint32(am)+48))
	ajk = *(*int32)(unsafe.Add(a, uint32(am)+64))
	if ajj|ajk != 0 {
		goto s3
	}
	ajl = 0
	if aji&1 == ajl {
		goto gp
	}
	ajm = ajl
s4:
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = ajj
	*(*int32)(unsafe.Add(a, uint32(am)+48)) = ajk
	ctq = *(*int64)(unsafe.Add(a, uint32(am)+36))
	ctr = *(*int64)(unsafe.Add(a, uint32(am)+52))
	*(*int64)(unsafe.Add(a, uint32(am)+36)) = ctr
	*(*int64)(unsafe.Add(a, uint32(am)+52)) = ctq
	bp0 = ajm & 1
	*(*uint8)(unsafe.Add(a, uint32(am)+68)) = uint8(bp0)
gp:
	m.StepsLeft = b - 1
	Fn3505(m, am)
	a = m.M
	b = m.StepsLeft
	ajn = 4
	ajo = aja - ajn
	if ajo != 0 {
		aja = ajo
		Fr = Fr + ajn
		goto sX
	}
	goto sD
sY:
	bpW = *(*int32)(unsafe.Add(a, uint32(am)+36))
	bpX = *(*int32)(unsafe.Add(a, uint32(am)+40))
	Fu = bpW
	Fv = bpX
	goto gn
sZ:
	ajf = Ft
	goto s0
s1:
	base.MemoryFill(m, Fu+ajg<<2, int32(159), ajh)
	goto s2
s3:
	ajm = aji ^ 1
	goto s4
sE:
	Fw = ajp
s5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ajq = *(*int32)(unsafe.Add(a, uint32(Fw)+12))
	*(*int32)(unsafe.Add(a, uint32(Fw)+12)) = ajq & 1
	ajr = ajq << 8 & -4096
	if ajr != 0 {
		Fw = ajr
		goto s5
	}
	goto sF
sG:
	a5 = ajs
s6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ajt = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if ajt&1 != 0 {
		goto s7
	}
	aju = ajt & -2
s8:
	*(*int32)(unsafe.Add(a, uint32(c)+3540)) = aju
	Fx = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	ajv = -2
	Fy = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ajw = 1
	*(*int32)(unsafe.Add(a, uint32(Fx&ajv)+4)) = Fy | Fx&ajw
	*(*int32)(unsafe.Add(a, uint32(Fy&ajv)+8)) = Fx | Fy&ajw
	*(*int64)(unsafe.Add(a, uint32(a5)+4)) = 0
	ajx = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	ajy = *(*int32)(unsafe.Add(a, uint32(ajx)+1748))
	if ajy == 0 {
		goto s9
	}
	bp1 = *(*int32)(unsafe.Add(a, uint32(ajy)+8))
	ajA = -2
	Fz = bp1 & ajA
	FA = *(*int32)(unsafe.Add(a, uint32(Fz)+4))
	*(*int32)(unsafe.Add(a, uint32(Fz)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = FA
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = Fz
	*(*int32)(unsafe.Add(a, uint32(FA&ajA)+8)) = FA&1 | a5
ta:
	ajB = *(*int32)(unsafe.Add(a, uint32(c)+3540))
	if ajB != 0 {
		a5 = ajB
		goto s6
	}
	goto sH
s7:
	aju = 0
	goto s8
s9:
	ajz = a5 | 1
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = ajz
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ajz
	*(*int32)(unsafe.Add(a, uint32(ajx)+1748)) = a5
	goto ta
sI:
	a6 = ajC
tb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ajD = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if ajD&1 != 0 {
		goto tc
	}
	ajE = ajD & -2
td:
	*(*int32)(unsafe.Add(a, uint32(c)+3544)) = ajE
	FB = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	ajF = -2
	FC = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	ajG = 1
	*(*int32)(unsafe.Add(a, uint32(FB&ajF)+4)) = FC | FB&ajG
	*(*int32)(unsafe.Add(a, uint32(FC&ajF)+8)) = FB | FC&ajG
	*(*int64)(unsafe.Add(a, uint32(a6)+4)) = 0
	ajH = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	ajI = *(*int32)(unsafe.Add(a, uint32(ajH)+1748))
	if ajI != 0 {
		goto te
	}
	ajK = a6 | 1
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = ajK
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = ajK
	*(*int32)(unsafe.Add(a, uint32(ajH)+1748)) = a6
tf:
	ajL = *(*int32)(unsafe.Add(a, uint32(c)+3544))
	if ajL != 0 {
		a6 = ajL
		goto tb
	}
	goto sJ
tc:
	ajE = 0
	goto td
te:
	bp2 = *(*int32)(unsafe.Add(a, uint32(ajI)+8))
	ajJ = -2
	FD = bp2 & ajJ
	FE = *(*int32)(unsafe.Add(a, uint32(FD)+4))
	*(*int32)(unsafe.Add(a, uint32(FD)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = FE
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = FD
	*(*int32)(unsafe.Add(a, uint32(FE&ajJ)+8)) = FE&1 | a6
	goto tf
sL:
	FH = f4
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iL = FH + 4
	if iL == qB {
		goto bw
	}
	FI = *(*int32)(unsafe.Add(a, uint32(iL)))
	bp9 = *(*int32)(unsafe.Add(a, uint32(FI)+12))
	if bp9 == 0 {
		FH = iL
		goto gq
	}
	bqa = *(*int32)(unsafe.Add(a, uint32(FI)+1756))
	if bqa == 0 {
		FH = iL
		goto gq
	}
	ajR = iL
	FJ = FI
	goto sM
sN:
	ajU = ajT
tg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = ajU + 32
	bbc = *(*int64)(unsafe.Add(a, uint32(eZ)))
	*(*int64)(unsafe.Add(a, uint32(w)+120)) = -523986010112
	if 18446743571198377984 <= uint64(bbc) {
		goto th
	}
	*(*int64)(unsafe.Add(a, uint32(eZ))) = -523986010112
ti:
	ajV = base.I32_wrap_i64(bbc)
	if ajV != 0 {
		ajU = ajV
		goto tg
	}
	goto sO
th:
	bqd = m.G0
	f5 = bqd - 16
	m.G0 = f5
	in = *(*int64)(unsafe.Add(a, uint32(eZ)))
	if uint64(in) < 18446743571198377984 {
		goto W
	}
	iM = base.I32_wrap_i64(in)
	qD = iM & -1048576
	bqe = *(*int32)(unsafe.Add(a, uint32(qD)))
	if bqe != 0 {
		goto W
	}
	FM = *(*int32)(unsafe.Add(a, uint32(qD)+32))
	bqf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(FM)+8))))
	if bqf == 0 {
		goto W
	}
	bqg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qD+int32(uint32(iM)>>6)&16380-192)))))
	if int32(uint32(bqg)>>(uint(int32(uint32(iM)>>3))%32))&1 != 0 {
		goto W
	}
	bqh = int32(*(*uint8)(unsafe.Add(a, uint32(FM)+16)))
	if bqh == 1 {
		goto tj
	}
tk:
	bqm = *(*int32)(unsafe.Add(a, uint32(FM)+4))
	bqn = int32(*(*uint8)(unsafe.Add(a, uint32(iM&-4096)+4)))
	bqo = *(*int32)(unsafe.Add(a, uint32(bqn<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, bqm, iM, bqo)
	a = m.M
	b = m.StepsLeft
W:
	abc = *(*int64)(unsafe.Add(a, uint32(w+120)))
	*(*int64)(unsafe.Add(a, uint32(eZ))) = abc
	if uint64(abc) < 18446743571198377984 {
		goto gr
	}
	FN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(abc)&-1048576)))
	if FN == 0 {
		goto gr
	}
	if 18446743571198377984 <= uint64(in) {
		goto tl
	}
tm:
	*(*int32)(unsafe.Add(a, uint32(f5)+8)) = eZ
	m.StepsLeft = b - 1
	Fn1422(m, FN, FN, f5+8, 19)
	a = m.M
	b = m.StepsLeft
E:
	m.G0 = f5 + 16
	goto ti
tj:
	bqi = *(*int32)(unsafe.Add(a, uint32(qD)+4))
	bqj = *(*int32)(unsafe.Add(a, uint32(bqi)+68))
	bqk = m.G1
	bql = *(*int32)(unsafe.Add(a, uint32(bqk+172)))
	if bqj != bql {
		goto W
	}
	goto tk
gr:
	if uint64(in) < 18446743571198377984 {
		goto E
	}
	iN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(in)&-1048576)))
	if iN == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f5)+12)) = eZ
	bqq = int32(*(*uint8)(unsafe.Add(a, uint32(iN)+273)))
	if bqq != 1 {
		goto E
	}
	bqr = *(*int32)(unsafe.Add(a, uint32(iN)+28))
	if eZ == bqr {
		goto tn
	}
	m.StepsLeft = b - 1
	Fn1413(m, iN, f5+12)
	a = m.M
	b = m.StepsLeft
	goto E
tl:
	bqp = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(in)&-1048576)))
	if bqp != 0 {
		goto E
	}
	goto tm
tn:
	*(*int32)(unsafe.Add(a, uint32(iN)+28)) = 0
	goto E
sP:
	bqs = *(*int32)(unsafe.Add(a, uint32(FL)+1756))
	if uint32(FO) < uint32(ajW+bqs<<2) {
		qC = FO
		goto gm
	}
	goto sQ
gs:
	bqx = *(*int32)(unsafe.Add(a, uint32(FS)+1752))
	qC = bqx
	FK = ajZ
	FL = FS
	goto gm
sS:
	ajZ = ajY - 4
	FS = FQ
	goto gs
sU:
	bqw = *(*int32)(unsafe.Add(a, uint32(FR)+1756))
	if bqw != 0 {
		ajZ = iO
		FS = FR
		goto gs
	}
	goto sV
r3:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = 0
	goto r4
gt:
	bqH = *(*int32)(unsafe.Add(a, uint32(FV)+1752))
	bqI = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e0)+4020)), base.Ui32(int32(1))))
	FW = akd
	FX = FV
	qH = bqH
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bqJ = *(*int32)(unsafe.Add(a, uint32(qH)))
	bqK = 0
	*(*uint8)(unsafe.Add(a, uint32(bqJ)+84)) = uint8(bqK)
	FY = qH + 4
	ake = *(*int32)(unsafe.Add(a, uint32(FX)+1752))
	if uint32(ake) <= uint32(FY) {
		goto to
	}
tp:
	FZ = FW + 4
	if FZ == f6 {
		goto by
	}
	akf = *(*int32)(unsafe.Add(a, uint32(FZ)))
	bqM = *(*int32)(unsafe.Add(a, uint32(akf)+1756))
	if bqM != 0 {
		F0 = akf
		akj = FZ
		goto gv
	}
	akg = FW + 8
	if akg == f6 {
		goto by
	}
	qI = akg
tq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	akh = *(*int32)(unsafe.Add(a, uint32(qI)))
	bqN = *(*int32)(unsafe.Add(a, uint32(akh)+1756))
	if bqN != 0 {
		F0 = akh
		akj = qI
		goto gv
	}
	aki = qI + 4
	if f6 != aki {
		qI = aki
		goto tq
	}
	goto by
gh:
	f6 = aj5 + FU
	if iP == f6 {
		goto bx
	}
	aj9 = *(*int32)(unsafe.Add(a, uint32(iP)))
	bqE = *(*int32)(unsafe.Add(a, uint32(aj9)+1756))
	if bqE != 0 {
		akd = iP
		FV = aj9
		goto gt
	}
	aka = iP + 4
	if aka == f6 {
		goto bx
	}
	qG = aka
tr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	akb = *(*int32)(unsafe.Add(a, uint32(qG)))
	bqF = *(*int32)(unsafe.Add(a, uint32(akb)+1756))
	if bqF != 0 {
		akd = qG
		FV = akb
		goto gt
	}
	akc = qG + 4
	if akc != f6 {
		qG = akc
		goto tr
	}
	goto bx
to:
	bqL = *(*int32)(unsafe.Add(a, uint32(FX)+1756))
	if uint32(FY) < uint32(ake+bqL<<2) {
		qH = FY
		goto gu
	}
	goto tp
gv:
	bqO = *(*int32)(unsafe.Add(a, uint32(F0)+1752))
	FW = akj
	FX = F0
	qH = bqO
	goto gu
bE:
	bru = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(int32(1))))
	Gp = 0
	qO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	ak1 = qO & 128
	brv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	ak2 = qO & 15
	if ak2 == Gp {
		Gr = Gp
		Gs = Gp
		goto bF
	}
	ak3 = m.G1
	qP = ak3 + 52
	brw = *(*int32)(unsafe.Add(a, uint32(qP)+20))
	ak4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if brw != ak4&1073741823 {
		Gv = 63
		goto bG
	}
	if qO&3 != 1 {
		goto gw
	}
	ak5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	if ak5 == 0 {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = ak5 - 1
	Gw = 0
ts:
	if Gw != 0 {
		alB = Gw
		goto ge
	}
	Gx = *(*int32)(unsafe.Add(a, uint32(c)+2920))
	*(*int32)(unsafe.Add(a, uint32(c)+2920)) = 0
	if Gx != 0 {
		goto tt
	}
tu:
	ala = 25954296
	*(*int32)(unsafe.Add(a, uint32(w)+136)) = ala
	*(*int64)(unsafe.Add(a, uint32(w)+124)) = 4294967296
	alb = w + 132
	*(*int32)(unsafe.Add(a, uint32(w)+120)) = alb
	m.StepsLeft = b - 1
	alc = Fn1044(m, ala)
	a = m.M
	b = m.StepsLeft
	if alc != 0 {
		alE = alc
		goto gb
	}
	at = c + 3296
	brz = m.G0
	iT = brz - 16
	m.G0 = iT
	*(*int32)(unsafe.Add(a, uint32(at)+44)) = 0
	brA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if brA != 0 {
		goto gx
	}
tv:
	brF = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if brF != 0 {
		goto tw
	}
tx:
	brK = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if brK != 0 {
		goto ty
	}
tz:
	m.G0 = iT + 16
	cO = *(*int32)(unsafe.Add(a, uint32(w)+136))
	Gy = 0
	qR = *(*int32)(unsafe.Add(a, uint32(cO)))
	alp = qR & 128
	brP = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	alq = qR & 15
	if alq == Gy {
		GA = Gy
		GB = Gy
		goto bH
	}
	alr = m.G1
	qS = alr + 52
	brQ = *(*int32)(unsafe.Add(a, uint32(qS)+20))
	als = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if brQ != als&1073741823 {
		GF = 63
		goto bI
	}
	if qR&3 != 1 {
		goto gy
	}
	alt = *(*int32)(unsafe.Add(a, uint32(cO)+20))
	if alt == 0 {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(cO)+20)) = alt - 1
	GG = 0
tA:
	if GG != 0 {
		alD = GG
		goto gc
	}
	brT = *(*int32)(unsafe.Add(a, uint32(w)+124))
	if brT != 0 {
		goto tB
	}
tC:
	*(*int32)(unsafe.Add(a, uint32(w)+124)) = 0
	alz = *(*int32)(unsafe.Add(a, uint32(w)+120))
	if alb != alz {
		goto tD
	}
tE:
	*(*int32)(unsafe.Add(a, uint32(c)+3260)) = 8
	brZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+3269)) = uint8(brZ)
	br0 = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+3192)), uint32(br0))
	goto D
r0:
	bqZ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(int32(1))))
	akm = *(*int32)(unsafe.Add(a, uint32(c)+112))
	akn = akm << 2
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if akm == 0 {
		iR = iQ
		goto gz
	}
	bq0 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	bq1 = *(*int32)(unsafe.Add(a, uint32(bq0)+12))
	if bq1 != 0 {
		iR = iQ
		goto gz
	}
	ako = iQ
	F2 = akn - 4
tF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F2 == 0 {
		goto bE
	}
	akp = 4
	F3 = ako + akp
	bq2 = *(*int32)(unsafe.Add(a, uint32(F3)))
	bq3 = *(*int32)(unsafe.Add(a, uint32(bq2)+12))
	if bq3 == 0 {
		ako = F3
		F2 = F2 - akp
		goto tF
	}
	iR = F3
gz:
	akq = akn + iQ
	if iR == akq {
		goto bE
	}
	bq4 = *(*int32)(unsafe.Add(a, uint32(iR)))
	e1 = iR
	F4 = bq4
tG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F5 = 0
	*(*int32)(unsafe.Add(a, uint32(F4)+12)) = F5
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(F4)+8)), uint32(F5))
	F6 = *(*int32)(unsafe.Add(a, uint32(e1)))
	F7 = -1
	*(*int32)(unsafe.Add(a, uint32(F6)+92)) = F7
	*(*int32)(unsafe.Add(a, uint32(F6)+68)) = F7
	*(*int32)(unsafe.Add(a, uint32(F6)+44)) = F7
	bq5 = *(*int32)(unsafe.Add(a, uint32(e1)))
	F8 = F5
tH:
	q++
	if q&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(bq5+392+F8<<2)))
	bq6 = int32(*(*uint16)(unsafe.Add(a, uint32(qJ))))
	if bq6 == 0 {
		goto gA
	}
	F9 = *(*int32)(unsafe.Add(a, uint32(qJ)))
	if F9&65535 == 0 {
		goto gA
	}
	bq7 = int32(*(*uint8)(unsafe.Add(a, uint32(qJ)+4)))
	bq8 = int32(*(*uint8)(unsafe.Add(a, uint32(bq7)+uint32(_consts[34]))))
	Ga = F9
	Gb = F9
tI:
	q++
	if q&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	akr = Gb & 65535
	qK = akr + qJ
	aks = qK&-1048576 | 64
	akt = 256
	aku = aks + int32(uint32(qK)>>6)&16380 - akt
	bq9 = 0
	bra = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aku)))))
	akv = -2
	akw = 3
	akx = int32(uint32(qK) >> (uint(akw) % 32))
	brb = bra & base.I32_rotl(akv, akx)
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aku))), uint32(brb))
	aky = akx&131071 + 1
	akz = aks + int32(uint32(aky)>>(uint(akw)%32))&32764 - akt
	brc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(akz)))))
	brd = brc & base.I32_rotl(akv, aky)
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(akz))), uint32(brd))
	if int32(uint32(Ga)>>16) == akr {
		goto tJ
	}
	akB = Ga
	Gc = Gb + bq8
tK:
	if Gc&65535 != 0 {
		Ga = akB
		Gb = Gc
		goto tI
	}
gA:
	akC = F8 + 1
	if akC != 45 {
		F8 = akC
		goto tH
	}
	bre = *(*int32)(unsafe.Add(a, uint32(e1)))
	Gd = 0
tL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	akD = Gd + bre
	Ge = akD + 752
	Gf = *(*int32)(unsafe.Add(a, uint32(Ge)))
	if Gf != 0 {
		goto tM
	}
tN:
	akF = Gd + 4
	if akF != 180 {
		Gd = akF
		goto tL
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(e1)))
	akG = f7 + 996
	bri = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+1288)))
	if bri != 2 {
		goto tO
	}
tP:
	m.StepsLeft = b - 1
	Fn3413(m, akG)
	a = m.M
	b = m.StepsLeft
	brj = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+1289)))
	akI = brj
tQ:
	if akI&255 == 1 {
		goto tR
	}
tS:
	brk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f7)+1260))))
	*(*uint8)(unsafe.Add(a, uint32(f7)+1295)) = uint8(base.B2i32(uint32(brk) < 5))
	a3 = *(*int32)(unsafe.Add(a, uint32(e1)))
	Gh = *(*int32)(unsafe.Add(a, uint32(a3)+1840))
	if Gh != 0 {
		goto tT
	}
	akN = 0
tU:
	*(*int64)(unsafe.Add(a, uint32(a3)+1844)) = 0
	m.StepsLeft = b - 1
	Fn1062(m, akN)
	a = m.M
	b = m.StepsLeft
	Gi = 0
	*(*int32)(unsafe.Add(a, uint32(a3)+1848)) = Gi
	*(*int32)(unsafe.Add(a, uint32(a3)+1840)) = Gi
	cts = *(*int64)(unsafe.Add(a, uint32(a3)+1832))
	*(*int64)(unsafe.Add(a, uint32(a3)+1832)) = cts&-256 + 286
	akO = *(*int32)(unsafe.Add(a, uint32(a3)+1740))
	if akO == Gi {
		goto gB
	}
	Gj = akO
tV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bro = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Gj)+20)), uint32(bro))
	akP = *(*int32)(unsafe.Add(a, uint32(Gj)+4))
	if akP&1 != 0 {
		goto gB
	}
	akQ = akP & -2
	if akQ != 0 {
		Gj = akQ
		goto tV
	}
gB:
	akR = *(*int32)(unsafe.Add(a, uint32(a3)+1744))
	if akR == 0 {
		goto gC
	}
	Gk = akR
tW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	brp = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Gk)+20)), uint32(brp))
	akS = *(*int32)(unsafe.Add(a, uint32(Gk)+4))
	if akS&1 != 0 {
		goto gC
	}
	akT = akS & -2
	if akT != 0 {
		Gk = akT
		goto tW
	}
gC:
	akU = *(*int32)(unsafe.Add(a, uint32(a3)+1748))
	if akU == 0 {
		goto gD
	}
	Gl = akU
tX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	brq = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Gl)+20)), uint32(brq))
	akV = *(*int32)(unsafe.Add(a, uint32(Gl)+4))
	if akV&1 != 0 {
		goto tY
	}
	akW = akV & -2
	if akW != 0 {
		Gl = akW
		goto tX
	}
tY:
	iS = *(*int32)(unsafe.Add(a, uint32(a3)+1748))
	if iS == 0 {
		goto gD
	}
	akX = *(*int32)(unsafe.Add(a, uint32(a3)+1744))
	if akX == 0 {
		goto tZ
	}
	brr = *(*int32)(unsafe.Add(a, uint32(akX)+8))
	Gm = -2
	Gn = brr & Gm
	Go = *(*int32)(unsafe.Add(a, uint32(Gn)+4))
	brs = *(*int32)(unsafe.Add(a, uint32(iS)+8))
	*(*int32)(unsafe.Add(a, uint32(Gn)+4)) = iS
	*(*int32)(unsafe.Add(a, uint32(iS)+8)) = Gn
	akY = brs & Gm
	*(*int32)(unsafe.Add(a, uint32(akY)+4)) = Go
	*(*int32)(unsafe.Add(a, uint32(Go&Gm)+8)) = Go&1 | akY
t0:
	*(*int32)(unsafe.Add(a, uint32(a3)+1748)) = 0
gD:
	qN = e1 + 4
t1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if qN == akq {
		goto bE
	}
	akZ = *(*int32)(unsafe.Add(a, uint32(qN)))
	ak0 = qN + 4
	brt = *(*int32)(unsafe.Add(a, uint32(akZ)+12))
	if brt == 0 {
		qN = ak0
		goto t1
	}
	e1 = ak0 - 4
	F4 = akZ
	goto tG
tJ:
	akA = *(*int32)(unsafe.Add(a, uint32(qK)))
	akB = akA
	Gc = akA
	goto tK
tM:
	akE = akD + 572
	Gg = *(*int32)(unsafe.Add(a, uint32(akE)))
	if Gg == 0 {
		goto t2
	}
	brf = *(*int32)(unsafe.Add(a, uint32(Gg)+8))
	brg = *(*int32)(unsafe.Add(a, uint32(Gf)+8))
	*(*int32)(unsafe.Add(a, uint32(Gg)+8)) = brg
	brh = *(*int32)(unsafe.Add(a, uint32(Ge)))
	*(*int32)(unsafe.Add(a, uint32(brh)+8)) = brf
t3:
	*(*int32)(unsafe.Add(a, uint32(Ge))) = 0
	goto tN
t2:
	*(*int32)(unsafe.Add(a, uint32(akE))) = Gf
	goto t3
tO:
	akH = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+1289)))
	if akH != 2 {
		akI = akH
		goto tQ
	}
	goto tP
tR:
	m.StepsLeft = b - 1
	Fn3425(m, akG)
	a = m.M
	b = m.StepsLeft
	goto tS
tT:
	brl = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+1832)))
	akJ = int32(1) << (uint(32-brl) % 32)
	qL = Gh
	qM = akJ<<2 + Gh + 16
	akK = akJ
t4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	brm = *(*int32)(unsafe.Add(a, uint32(qL)))
	if uint32(brm) < 2 {
		goto gE
	}
	akL = *(*int32)(unsafe.Add(a, uint32(qM-12)))
	if qM == akL {
		goto gE
	}
	m.StepsLeft = b - 1
	Fn1062(m, akL)
	a = m.M
	b = m.StepsLeft
gE:
	*(*int32)(unsafe.Add(a, uint32(qL))) = 0
	akM = akK - 1
	if akM != 0 {
		qL = qL + 4
		qM = qM + 24
		akK = akM
		goto t4
	}
	brn = *(*int32)(unsafe.Add(a, uint32(a3)+1840))
	akN = brn
	goto tU
tZ:
	*(*int32)(unsafe.Add(a, uint32(a3)+1744)) = iS
	goto t0
bG:
	Gw = Gv
	goto ts
bF:
	ak8 = c + 6332
t5:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	brx = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ak8))), base.Ui32(Gt), base.Ui32(Gr)))
	if Gt != brx {
		goto t5
	}
	Gu = 0
	if base.B2i32(ak2 == Gu)|base.B2i32(ak1 == Gu) == Gu {
		goto t6
	}
t7:
	qQ = 0
	if base.B2i32(brv == qQ)&base.B2i32(qQ <= Gt) != 0 {
		Gv = qQ
		goto bG
	}
	bry = base.AtomicNotify(m, ak8, int32(0), int32(1))
	Gv = qQ
	goto bG
gw:
	if ak1 != 0 {
		goto t8
	}
t9:
	ak6 = ak4 << 1 & (qO << 29) >> 31 & 2147483647
	ak7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	Gq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(ak7))) = Gq
	if Gq == ak3+124 {
		Gr = ak6
		Gs = qP
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(Gq-4))) = ak7
	Gr = ak6
	Gs = qP
	goto bF
t8:
	*(*int32)(unsafe.Add(a, uint32(qP)+80)) = c + 6344
	goto t9
t6:
	*(*int32)(unsafe.Add(a, uint32(Gs)+80)) = 0
	goto t7
tt:
	ak9 = *(*int32)(unsafe.Add(a, uint32(Gx)))
	if ak9 != 4 {
		goto ua
	}
ub:
	m.StepsLeft = b - 1
	Fn1062(m, Gx)
	a = m.M
	b = m.StepsLeft
	goto tu
ua:
	m.StepsLeft = b - 1
	Fn1062(m, ak9)
	a = m.M
	b = m.StepsLeft
	goto ub
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = *(*int32)(unsafe.Add(a, uint32(at)))
	ald = 0
	*(*int32)(unsafe.Add(a, uint32(at))) = ald
	ale = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = ald
	alf = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = ale
	if alf != 0 {
		goto uc
	}
	alg = ale
ud:
	if alg == 0 {
		goto ue
	}
uf:
	brC = *(*int32)(unsafe.Add(a, uint32(at)+36))
	brD = *(*int32)(unsafe.Add(a, uint32(iU)+8))
	*(*int32)(unsafe.Add(a, uint32(at)+36)) = brC + (iU - brD)
	*(*int32)(unsafe.Add(a, uint32(iT)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, iU)
	a = m.M
	b = m.StepsLeft
	brE = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if brE != 0 {
		goto gx
	}
	goto tv
uc:
	m.StepsLeft = b - 1
	Fn2133(m, alf)
	a = m.M
	b = m.StepsLeft
	brB = *(*int32)(unsafe.Add(a, uint32(at)))
	alg = brB
	goto ud
ue:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 0
	goto uf
tw:
	iV = c + 3304
ug:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	alh = 0
	*(*int32)(unsafe.Add(a, uint32(iV))) = alh
	ali = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = alh
	alj = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = ali
	if alj != 0 {
		goto uh
	}
	alk = ali
ui:
	if alk == 0 {
		goto uj
	}
uk:
	brH = *(*int32)(unsafe.Add(a, uint32(at)+36))
	brI = *(*int32)(unsafe.Add(a, uint32(iW)+8))
	*(*int32)(unsafe.Add(a, uint32(at)+36)) = brH + (iW - brI)
	*(*int32)(unsafe.Add(a, uint32(iT)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, iW)
	a = m.M
	b = m.StepsLeft
	brJ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if brJ != 0 {
		goto ug
	}
	goto tx
uh:
	m.StepsLeft = b - 1
	Fn2133(m, alj)
	a = m.M
	b = m.StepsLeft
	brG = *(*int32)(unsafe.Add(a, uint32(iV)))
	alk = brG
	goto ui
uj:
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = 0
	goto uk
ty:
	iX = c + 3312
ul:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	all = 0
	*(*int32)(unsafe.Add(a, uint32(iX))) = all
	alm = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = all
	aln = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = alm
	if aln != 0 {
		goto um
	}
	alo = alm
un:
	if alo == 0 {
		goto uo
	}
up:
	brM = *(*int32)(unsafe.Add(a, uint32(at)+36))
	brN = *(*int32)(unsafe.Add(a, uint32(iY)+8))
	*(*int32)(unsafe.Add(a, uint32(at)+36)) = brM + (iY - brN)
	*(*int32)(unsafe.Add(a, uint32(iT)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, iY)
	a = m.M
	b = m.StepsLeft
	brO = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if brO != 0 {
		goto ul
	}
	goto tz
um:
	m.StepsLeft = b - 1
	Fn2133(m, aln)
	a = m.M
	b = m.StepsLeft
	brL = *(*int32)(unsafe.Add(a, uint32(iX)))
	alo = brL
	goto un
uo:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = 0
	goto up
bI:
	GG = GF
	goto tA
bH:
	GC = cO + 4
uq:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GD = *(*int32)(unsafe.Add(a, uint32(GC)))
	brR = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(GC))), base.Ui32(GD), base.Ui32(GA)))
	if GD != brR {
		goto uq
	}
	GE = 0
	if base.B2i32(alq == GE)|base.B2i32(alp == GE) == GE {
		goto ur
	}
us:
	qT = 0
	if base.B2i32(brP == qT)&base.B2i32(qT <= GD) != 0 {
		GF = qT
		goto bI
	}
	brS = base.AtomicNotify(m, GC, int32(0), int32(1))
	GF = qT
	goto bI
gy:
	if alp != 0 {
		goto ut
	}
uu:
	alu = als << 1 & (qR << 29) >> 31 & 2147483647
	alv = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	Gz = *(*int32)(unsafe.Add(a, uint32(cO)+16))
	*(*int32)(unsafe.Add(a, uint32(alv))) = Gz
	if Gz == alr+124 {
		GA = alu
		GB = qS
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(Gz-4))) = alv
	GA = alu
	GB = qS
	goto bH
ut:
	*(*int32)(unsafe.Add(a, uint32(qS)+80)) = cO + 16
	goto uu
ur:
	*(*int32)(unsafe.Add(a, uint32(GB)+80)) = 0
	goto us
tB:
	alw = 0
	alx = alw
	GH = alw
uv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	brU = *(*int32)(unsafe.Add(a, uint32(w)+120))
	brV = *(*int32)(unsafe.Add(a, uint32(brU+GH)))
	brW = *(*int32)(unsafe.Add(a, _consts[12]))
	brX = *(*int32)(unsafe.Add(a, uint32(brW)+324))
	m.StepsLeft = b - 1
	m.T0[brX].(func(*base.Module, int32))(m, brV)
	a = m.M
	b = m.StepsLeft
	aly = alx + 1
	brY = *(*int32)(unsafe.Add(a, uint32(w)+124))
	if uint32(aly) < uint32(brY) {
		alx = aly
		GH = GH + 4
		goto uv
	}
	goto tC
tD:
	m.StepsLeft = b - 1
	Fn1062(m, alz)
	a = m.M
	b = m.StepsLeft
	goto tE
rW:
	alA = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if alA == 0 {
		goto c
	}
	br2 = *(*int32)(unsafe.Add(a, uint32(c)+192))
	*(*int32)(unsafe.Add(a, uint32(br2+alA*2176-2104))) = aQ
	goto rX
rd:
	bsd = *(*int32)(unsafe.Add(a, uint32(c)+3260))
	if bsd == 0 {
		T = c
		zm = aw
		zn = ak
		zo = af
		g = G
		zp = l
		Zt = iZ
		J = aE
		f1 = aF
		pu = aG
		goto fH
	}
	goto re
rf:
	alF = af
	goto rg
qz:
	bsj = 8572163
	bsk = 0
	bsl = h + 160
	alG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dq)+8))))
	bsm = *(*int32)(unsafe.Add(a, uint32(dq)))
	if uint32(bsm) <= uint32(alG) {
		goto uw
	}
ux:
	bsn = 4
	bso = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dq)+4))))
	i0 = bso + alG*40
	bsp = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i0))), uint32(bsj))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i0)+4)), uint32(bsk))
	bsq = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i0)+8)), uint32(bsl))
	bsr = 1769601
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i0)+32)), uint32(bsr))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i0)+24)), uint32(bsp))
	bss = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dq)+8))))
	bst = bss + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dq)+8)), uint32(bst))
	goto qA
uw:
	m.StepsLeft = b - 1
	Fn5250(m, dq)
	a = m.M
	b = m.StepsLeft
	goto ux
bJ:
	clB = m.G1
	*(*int32)(unsafe.Add(a, uint32(clB+40))) = Zs
	goto r
az:
	clA = m.G1
	*(*int32)(unsafe.Add(a, uint32(clA+40))) = zl
	goto k
aA:
	cly = m.G0
	zk = cly - 16
	m.G0 = zk
	*(*int32)(unsafe.Add(a, uint32(zk)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(zk))) = zj
	m.StepsLeft = b - 1
	clz = Fn10873(m, 8584077, zk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = clz
	base.Wasm_trap_unreachable()
	for {
	}
F:
	clx = m.G1
	*(*int32)(unsafe.Add(a, uint32(clx+40))) = h9
	goto k
o:
	clw = m.G1
	*(*int32)(unsafe.Add(a, uint32(clw+40))) = cA
	goto r
gF:
	clv = m.G1
	*(*int32)(unsafe.Add(a, uint32(clv+40))) = a5m
	goto k
fX:
	cjx = *(*int32)(unsafe.Add(a, uint32(W)+2612))
	if cjx == 0 {
		goto uy
	}
	X5 = *(*int32)(unsafe.Add(a, uint32(W)+2608))
	X6 = *(*int32)(unsafe.Add(a, uint32(X5)))
	cjy = int32(*(*uint8)(unsafe.Add(a, uint32(X6)+84)))
	if cjy != 0 {
		goto uz
	}
	cy = X6
uA:
	a3s = *(*int32)(unsafe.Add(a, uint32(cy)+36))
	a3t = 4096
	cjA = *(*int32)(unsafe.Add(a, uint32(cy)+40))
	if cjA == a3t {
		X9 = a3s
		Ya = a3t
		goto gG
	}
	m.StepsLeft = b - 1
	X7 = Fn1064(m, a3s, 16384)
	a = m.M
	b = m.StepsLeft
	if X7 != 0 {
		goto uB
	}
	cjB = *(*int32)(unsafe.Add(a, uint32(cy)+36))
	cjC = *(*int32)(unsafe.Add(a, uint32(cy)+40))
	X9 = cjB
	Ya = cjC
gG:
	a3w = *(*int32)(unsafe.Add(a, uint32(cy)+48))
	a3x = Ya - a3w
	if a3x != 0 {
		goto uC
	}
uD:
	hX = *(*int32)(unsafe.Add(a, uint32(X5)))
	a3y = *(*int32)(unsafe.Add(a, uint32(hX)+44))
	cjD = *(*int32)(unsafe.Add(a, uint32(hX)+40))
	*(*int32)(unsafe.Add(a, uint32(hX)+44)) = cjD
	a3z = *(*int32)(unsafe.Add(a, uint32(hX)+60))
	cjE = *(*int32)(unsafe.Add(a, uint32(hX)+56))
	*(*int32)(unsafe.Add(a, uint32(hX)+60)) = cjE
	if uint32(a3z) < uint32(a3y) {
		goto uE
	}
	Yb = a3z
uF:
	cjF = *(*int32)(unsafe.Add(a, uint32(W)+2612))
	if uint32(cjF) < 2 {
		Yi = Yb
		goto gH
	}
	Yc = Yb
	Yd = 4
	a3A = 1
uG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cjG = *(*int32)(unsafe.Add(a, uint32(W)+2608))
	Ye = cjG + Yd
	Yf = *(*int32)(unsafe.Add(a, uint32(Ye)))
	cjH = int32(*(*uint8)(unsafe.Add(a, uint32(Yf)+84)))
	if cjH != 0 {
		goto uH
	}
	yI = Yf
uI:
	cjJ = *(*int32)(unsafe.Add(a, uint32(yI)+36))
	m.StepsLeft = b - 1
	Fn1062(m, cjJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(yI)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(yI)+36)) = 0
	hY = *(*int32)(unsafe.Add(a, uint32(Ye)))
	a3B = *(*int32)(unsafe.Add(a, uint32(hY)+60))
	cjK = *(*int32)(unsafe.Add(a, uint32(hY)+56))
	*(*int32)(unsafe.Add(a, uint32(hY)+60)) = cjK
	a3C = *(*int32)(unsafe.Add(a, uint32(hY)+44))
	cjL = *(*int32)(unsafe.Add(a, uint32(hY)+40))
	*(*int32)(unsafe.Add(a, uint32(hY)+44)) = cjL
	if uint32(a3B) < uint32(a3C) {
		goto uJ
	}
	Yg = a3B
uK:
	if uint32(Yg) < uint32(Yc) {
		goto uL
	}
	Yh = Yg
uM:
	a3D = a3A + 1
	cjM = *(*int32)(unsafe.Add(a, uint32(W)+2612))
	if uint32(a3D) < uint32(cjM) {
		Yc = Yh
		Yd = Yd + 4
		a3A = a3D
		goto uG
	}
	Yi = Yh
gH:
	*(*int32)(unsafe.Add(a, uint32(W)+2312)) = Yi
	cjN = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(W)+3188)), base.Ui32(int32(1))))
	a3E = *(*int32)(unsafe.Add(a, uint32(W)+112))
	a3F = a3E << 2
	o5 = *(*int32)(unsafe.Add(a, uint32(W)+108))
	if a3E == 0 {
		o6 = o5
		goto gI
	}
	cjO = *(*int32)(unsafe.Add(a, uint32(o5)))
	cjP = *(*int32)(unsafe.Add(a, uint32(cjO)+12))
	if cjP != 0 {
		o6 = o5
		goto gI
	}
	a3G = o5
	Yj = a3F - 4
uN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Yj == 0 {
		goto bK
	}
	a3H = 4
	Yk = a3G + a3H
	cjQ = *(*int32)(unsafe.Add(a, uint32(Yk)))
	cjR = *(*int32)(unsafe.Add(a, uint32(cjQ)+12))
	if cjR == 0 {
		a3G = Yk
		Yj = Yj - a3H
		goto uN
	}
	o6 = Yk
gI:
	a3I = a3F + o5
	if o6 == a3I {
		goto bK
	}
	cjS = *(*int32)(unsafe.Add(a, uint32(o6)))
	o7 = o6
	hZ = cjS
uO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3J = *(*int32)(unsafe.Add(a, uint32(hZ)+1640))
	if 99 < uint32(a3J) {
		goto uP
	}
	h0 = hZ
uQ:
	a3L = *(*int32)(unsafe.Add(a, uint32(h0)+1648))
	if 100 <= uint32(a3L) {
		goto uR
	}
	h1 = h0
uS:
	a3N = *(*int32)(unsafe.Add(a, uint32(h1)+1656))
	if 100 <= uint32(a3N) {
		goto uT
	}
	o8 = h1
uU:
	a3P = *(*int32)(unsafe.Add(a, uint32(o8)+1664))
	if 99 < uint32(a3P) {
		goto uV
	}
uW:
	yJ = o7 + 4
uX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3I == yJ {
		goto bK
	}
	a3R = *(*int32)(unsafe.Add(a, uint32(yJ)))
	a3S = yJ + 4
	cj4 = *(*int32)(unsafe.Add(a, uint32(a3R)+12))
	if cj4 == 0 {
		yJ = a3S
		goto uX
	}
	o7 = a3S - 4
	hZ = a3R
	goto uO
fW:
	m.StepsLeft = b - 1
	cjw = Fn3506(m, hW, hW+4928, a3q, a3r)
	a = m.M
	b = m.StepsLeft
	if cjw == 0 {
		bA = hW
		bB = XT
		bC = XU
		bD = XV
		a1 = XW
		bE = XX
		bF = XY
		bG = XZ
		bH = X0
		bI = X1
		bJ = X2
		bK = X3
		bL = X4
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(hW)+3260)) = 8
	W = hW
	yx = XT
	yy = XU
	yz = XV
	ai = XW
	yA = XX
	yB = XY
	yC = XZ
	yD = X0
	yE = X1
	yF = X2
	yG = X3
	yH = X4
	goto fX
bL:
	o3 = ac + 144
	XP = *(*int32)(unsafe.Add(a, uint32(ac)+2388))
	if XP == 0 {
		goto gJ
	}
	ciV = *(*int32)(unsafe.Add(a, uint32(ac)+2384))
	ciW = int32(*(*uint8)(unsafe.Add(a, uint32(ciV+XP-1))))
	if ciW != 0 {
		goto gJ
	}
	a23 = XP
uY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ciX = *(*int32)(unsafe.Add(a, uint32(ac)+2400))
	ciY = *(*int32)(unsafe.Add(a, uint32(ac)+2404))
	ciZ = *(*int32)(unsafe.Add(a, uint32(ac)+2384))
	a24 = 1
	a25 = int32(*(*uint8)(unsafe.Add(a, uint32(ciZ+a23-a24))))
	*(*uint8)(unsafe.Add(a, uint32(ciX+ciY))) = uint8(a25)
	ci0 = *(*int32)(unsafe.Add(a, uint32(ac)+2404))
	*(*int32)(unsafe.Add(a, uint32(ac)+2404)) = ci0 + a24
	m.StepsLeft = b - 1
	Fn3729(m, o3, a25)
	a = m.M
	b = m.StepsLeft
	a26 = *(*int32)(unsafe.Add(a, uint32(ac)+2388))
	if a26 != 0 {
		a23 = a26
		goto uY
	}
	ci1 = *(*int32)(unsafe.Add(a, uint32(ac)+2400))
	ci2 = *(*int32)(unsafe.Add(a, uint32(ac)+2404))
	ci3 = 128
	*(*uint8)(unsafe.Add(a, uint32(ci1+ci2))) = uint8(ci3)
	ci4 = *(*int32)(unsafe.Add(a, uint32(ac)+2404))
	*(*int32)(unsafe.Add(a, uint32(ac)+2404)) = ci4 + 1
gJ:
	m.StepsLeft = b - 1
	ci5 = Fn3718(m, o3, 61)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3730(m, o3, ci5)
	a = m.M
	b = m.StepsLeft
	ci6 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3248)))
	if ci6 == 0 {
		goto e
	}
	ci7 = *(*int32)(unsafe.Add(a, uint32(ac)+3244))
	switch ci7 {
	case 0:
		goto uZ
	case 1:
		goto gK
	case 2:
		goto G
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597637
	base.Wasm_trap_unreachable()
	for {
	}
gL:
	b9O = *(*int32)(unsafe.Add(a, uint32(u)+136))
	*(*int32)(unsafe.Add(a, uint32(u)+136)) = 0
	b9P = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5620(m, b9P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+136)) = b9O
	b9Q = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[37])))
	if b9Q != 0 {
		goto u0
	}
u1:
	av = 0
	b9T = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[38])))
	if b9T != 0 {
		ar = av
		goto d
	}
	b9U = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[39])))
	if b9U != 0 {
		ar = av
		goto d
	}
	b9V = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	if b9V != 0 {
		ar = av
		goto d
	}
	b9W = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[41])))
	if b9W != 0 {
		ar = av
		goto d
	}
	b9X = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[42])))
	if b9X != 0 {
		ar = av
		goto d
	}
	b9Y = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[43])))
	if b9Y != 0 {
		ar = av
		goto d
	}
	b9Z = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	if b9Z != 0 {
		ar = av
		goto d
	}
	b90 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[45])))
	if b90 != 0 {
		ar = av
		goto d
	}
	b91 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[46])))
	if b91 != 0 {
		ar = av
		goto d
	}
	b92 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[47])))
	if b92 != 0 {
		ar = av
		goto d
	}
	b93 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[48])))
	if b93 != 0 {
		ar = av
		goto d
	}
	b94 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49])))
	if b94 != 0 {
		ar = av
		goto d
	}
	b95 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50])))
	if b95 != 0 {
		ar = av
		goto d
	}
	b96 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[51])))
	if b96 != 0 {
		ar = av
		goto d
	}
	b97 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[52])))
	if b97 != 0 {
		ar = av
		goto d
	}
	b98 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[53])))
	if b98 != 0 {
		ar = av
		goto d
	}
	xv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[54])))
	if xv != 0 {
		goto u2
	}
u3:
	xx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[55])))
	if xx == 0 {
		aUY = 1
		goto u4
	}
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+4))
	if xy != 0 {
		goto u5
	}
u6:
	cae = *(*int32)(unsafe.Add(a, uint32(xx)+12))
	ar = base.B2i32(cae == 0)
d:
	aUY = ar
u4:
	if aUY != 0 {
		goto u7
	}
u8:
	caf = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3248)))
	if caf == 0 {
		goto e
	}
	cag = *(*int32)(unsafe.Add(a, uint32(u)+3244))
	m.StepsLeft = b - 1
	Fn3484(m, u, cag, 11, 8)
	a = m.M
	b = m.StepsLeft
u7:
	cah = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[22]))))
	if cah == 0 {
		goto u9
	}
va:
	C2 = 0
	*(*int64)(unsafe.Add(a, uint32(el)+168)) = C2
	*(*int64)(unsafe.Add(a, uint32(el)+176)) = C2
	cbp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(el)+112)) = C2
	*(*int64)(unsafe.Add(a, uint32(el)+120)) = C2
	m.StepsLeft = b - 1
	cbq = Fn3480(m, cbp, el+112)
	a = m.M
	b = m.StepsLeft
	VE = 0
	cbr = m.G0
	hL = cbr - 400
	m.G0 = hL
	cbs = *(*int32)(unsafe.Add(a, uint32(u)))
	cbt = *(*int32)(unsafe.Add(a, uint32(cbs)+68))
	cbu = *(*int32)(unsafe.Add(a, uint32(u)+3260))
	switch cbu - 3 {
	case 0:
		goto vb
	case 1:
		VF = 29
		VG = 8505312
		goto bM
	default:
	case 3:
		goto vc
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8600757
	base.Wasm_trap_unreachable()
	for {
	}
fV:
	m.StepsLeft = b - 1
	b5A = Fn3506(m, v, v+4800, nR, nS)
	a = m.M
	b = m.StepsLeft
	if b5A == 0 {
		bA = v
		bB = nJ
		bC = nK
		bD = nL
		a1 = nM
		bE = nN
		bF = nO
		bG = nP
		bH = nQ
		bI = nT
		bJ = nU
		bK = nV
		bL = nW
		goto l
	}
	b5B = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(v)+3188)), base.Ui32(int32(1))))
	aRE = *(*int32)(unsafe.Add(a, uint32(v)+112))
	aRF = aRE << 2
	nX = *(*int32)(unsafe.Add(a, uint32(v)+108))
	if aRE == 0 {
		nY = nX
		goto gM
	}
	b5C = *(*int32)(unsafe.Add(a, uint32(nX)))
	b5D = *(*int32)(unsafe.Add(a, uint32(b5C)+12))
	if b5D != 0 {
		nY = nX
		goto gM
	}
	TO = aRF - 4
	aRG = nX
vd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if TO == 0 {
		goto bN
	}
	aRH = 4
	TP = aRG + aRH
	b5E = *(*int32)(unsafe.Add(a, uint32(TP)))
	b5F = *(*int32)(unsafe.Add(a, uint32(b5E)+12))
	if b5F == 0 {
		TO = TO - aRH
		aRG = TP
		goto vd
	}
	nY = TP
gM:
	aRI = aRF + nX
	if nY == aRI {
		goto bN
	}
	b5G = *(*int32)(unsafe.Add(a, uint32(nY)))
	wP = b5G
	aRJ = nY
ve:
	q++
	if q&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = 0
vf:
	q++
	if q&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	TQ = eh & 255
	if 45 <= uint32(TQ) {
		goto vg
	}
	aRK = 2
	TR = TQ << (uint(aRK) % 32)
	aRL = wP + 212 + TR
	b5H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aRL)))))
	if b5H != aRK {
		goto gN
	}
	aRM = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aRL))), uint32(aRM))
	TS = TR + (wP + 752)
	TT = *(*int32)(unsafe.Add(a, uint32(TS)))
	if TT == aRM {
		goto gN
	}
	aRN = TR + (wP + 572)
	TU = *(*int32)(unsafe.Add(a, uint32(aRN)))
	if TU == 0 {
		goto vh
	}
	b5I = *(*int32)(unsafe.Add(a, uint32(TU)+8))
	b5J = *(*int32)(unsafe.Add(a, uint32(TT)+8))
	*(*int32)(unsafe.Add(a, uint32(TU)+8)) = b5J
	b5K = *(*int32)(unsafe.Add(a, uint32(TS)))
	*(*int32)(unsafe.Add(a, uint32(b5K)+8)) = b5I
vi:
	*(*int32)(unsafe.Add(a, uint32(TS))) = 0
gN:
	bgr = base.I64_extend_i32_u(eh)
	b5L = base.B2i32(63 < uint32(eh))
	if 63 < uint32(eh) {
		goto vj
	}
	bgs = 63
vk:
	if 63 < uint32(eh) {
		goto vl
	}
	aRO = 63
vm:
	aRP = eh
	CF = bgr
vn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if CF == bgs {
		goto vo
	}
	aRQ = aRP + 1
	if int64(2)<<(uint(CF)%64)&34634276256694 == 0 {
		aRP = aRQ
		CF = CF + 1
		goto vn
	}
	TV = aRQ
vp:
	if TV != 64 {
		eh = TV
		goto vf
	}
	wQ = aRJ + 4
vq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if wQ == aRI {
		goto bN
	}
	aRR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	aRS = wQ + 4
	b5M = *(*int32)(unsafe.Add(a, uint32(aRR)+12))
	if b5M == 0 {
		wQ = aRS
		goto vq
	}
	wP = aRR
	aRJ = aRS - 4
	goto ve
fU:
	bVF = m.G0
	Q = bVF - 112
	m.G0 = Q
	bVG = *(*int32)(unsafe.Add(a, uint32(f)))
	bVH = *(*int32)(unsafe.Add(a, uint32(bVG)+68))
	bVI = *(*int32)(unsafe.Add(a, uint32(f)+3260))
	switch bVI - 3 {
	case 0:
		goto vr
	case 1:
		Rd = 8505312
		Re = 29
		goto bO
	default:
	case 3:
		goto vs
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8600757
	base.Wasm_trap_unreachable()
	for {
	}
fT:
	D = x + 144
	Pj = *(*int32)(unsafe.Add(a, uint32(x)+2388))
	if Pj == 0 {
		goto bP
	}
	bQ2 = *(*int32)(unsafe.Add(a, uint32(x)+2384))
	bQ3 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ2+Pj-1))))
	if bQ3 != 0 {
		goto bP
	}
	aEA = Pj
vt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ4 = *(*int32)(unsafe.Add(a, uint32(x)+2400))
	bQ5 = *(*int32)(unsafe.Add(a, uint32(x)+2404))
	bQ6 = *(*int32)(unsafe.Add(a, uint32(x)+2384))
	aEB = 1
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bQ6+aEA-aEB))))
	*(*uint8)(unsafe.Add(a, uint32(bQ4+bQ5))) = uint8(fw)
	bQ7 = *(*int32)(unsafe.Add(a, uint32(x)+2404))
	*(*int32)(unsafe.Add(a, uint32(x)+2404)) = bQ7 + aEB
	bQ8 = m.G0
	lv = bQ8 - 16
	m.G0 = lv
	m.StepsLeft = b - 1
	bQ9 = Fn914(m, 25349928, lv)
	a = m.M
	b = m.StepsLeft
	if uint32(fw) < 127 {
		goto vu
	}
	m.StepsLeft = b - 1
	Fn10874(m, fw, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bvD = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(bvD+160)))
	rh = *(*int32)(unsafe.Add(a, uint32(gg)+16))
	aog = 2
	*(*int32)(unsafe.Add(a, uint32(gg)+16)) = aog
	e5 = *(*int32)(unsafe.Add(a, uint32(c)))
	bvE = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e5)+4020)), base.Ui32(int32(1))))
	aoh = *(*int32)(unsafe.Add(a, uint32(e5)+944))
	aoi = aoh << (uint(aog) % 32)
	HG = *(*int32)(unsafe.Add(a, uint32(e5)+940))
	if aoh == 0 {
		jd = HG
		goto gO
	}
	aoj = aoi
	ri = HG
vv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bvF = *(*int32)(unsafe.Add(a, uint32(ri)))
	bvG = int32(*(*uint8)(unsafe.Add(a, uint32(bvF)+16)))
	if bvG != 1 {
		jd = ri
		goto gO
	}
	aok = 4
	aol = aoj - aok
	if aol != 0 {
		aoj = aol
		ri = ri + aok
		goto vv
	}
bQ:
	bvJ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e5)+4020)), base.Ui32(int32(1))))
bR:
	aoC = 1
	bv6 = 4020
	bv7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e5)+4020)), base.Ui32(aoC)))
	bv8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e5)+4020)), base.Ui32(aoC)))
	e = c + 144
	HP = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if HP == 0 {
		goto bS
	}
	bv9 = *(*int32)(unsafe.Add(a, uint32(c)+2384))
	bwa = int32(*(*uint8)(unsafe.Add(a, uint32(bv9+HP-1))))
	if bwa != 0 {
		goto bS
	}
	aoD = HP
vw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bwb = *(*int32)(unsafe.Add(a, uint32(c)+2400))
	bwc = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	bwd = *(*int32)(unsafe.Add(a, uint32(c)+2384))
	aoE = 1
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bwd+aoD-aoE))))
	*(*uint8)(unsafe.Add(a, uint32(bwb+bwc))) = uint8(e6)
	bwe = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	*(*int32)(unsafe.Add(a, uint32(c)+2404)) = bwe + aoE
	bwf = m.G0
	jf = bwf - 16
	m.G0 = jf
	m.StepsLeft = b - 1
	bwg = Fn914(m, 25349928, jf)
	a = m.M
	b = m.StepsLeft
	if uint32(e6) < 127 {
		goto vx
	}
	m.StepsLeft = b - 1
	Fn10874(m, e6, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fS:
	m.StepsLeft = b - 1
	bvA = Fn3506(m, c, c+4616, be, bM)
	a = m.M
	b = m.StepsLeft
	if bvA == 0 {
		bA = c
		bB = aw
		bC = ak
		bD = af
		a1 = h
		bE = G
		bF = l
		bG = aK
		bH = aE
		bI = aF
		bJ = aL
		bK = aG
		bL = a4
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+3260)) = 2
	if a7 != 15 {
		goto ay
	}
	bvB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3236)))
	if bvB&1 == 0 {
		goto ay
	}
	bvC = *(*int32)(unsafe.Add(a, uint32(c)+3264))
	if bvC == 1 {
		bA = c
		bB = aw
		bC = ak
		bD = af
		a1 = h
		bE = G
		bF = l
		bG = aK
		bH = aE
		bI = aF
		bJ = aL
		bK = aG
		bL = a4
		goto l
	}
	goto ay
qB:
	*(*int32)(unsafe.Add(a, uint32(c)+3252)) = a7
	bsz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3248)))
	if bsz != 0 {
		goto vy
	}
	goto e
qC:
	bsy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3238)))
	if bsy == 0 {
		ac = c
		XC = aw
		XD = ak
		XE = af
		bc = h
		XF = G
		XG = l
		XH = aK
		XI = aE
		XJ = be
		XK = bM
		XL = aF
		XM = aL
		XN = aG
		XO = a4
		goto bL
	}
	u = c
	Vi = aw
	Vj = ak
	Vk = af
	el = h
	Vl = G
	Vm = l
	Vn = aK
	Vo = aE
	Vp = be
	Vq = bM
	Vr = aF
	Vs = aL
	Vt = aG
	Vu = a4
	goto gL
X:
	an0 = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if an0 != 0 {
		goto vz
	}
	an1 = 127
vA:
	gf = an1 & 255
	bvg = m.G0
	jb = bvg - 16
	m.G0 = jb
	m.StepsLeft = b - 1
	bvh = Fn914(m, 25349928, jb)
	a = m.M
	b = m.StepsLeft
	if uint32(gf) < 127 {
		goto vB
	}
	m.StepsLeft = b - 1
	Fn10874(m, gf, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vC:
	bvd = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(int32(1))))
	ja = 0
	goto X
vy:
	GJ = 0
	bsA = *(*int32)(unsafe.Add(a, uint32(c)+3244))
	if bsA != 1 {
		f9 = GJ
		goto H
	}
	bsB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))))
	if bsB&1 == 0 {
		f9 = GJ
		goto H
	}
	bsC = *(*int32)(unsafe.Add(a, uint32(c)))
	bsD = *(*int32)(unsafe.Add(a, uint32(bsC)+68))
	bsE = *(*int32)(unsafe.Add(a, uint32(bsD)+172))
	if bsE != 0 {
		f9 = GJ
		goto H
	}
	alL = 1
	alM = a7 - 35
	if base.B2i32(alM == 0)|base.B2i32(alM == 17)|base.B2i32(alI == 2) != 0 {
		f9 = alL
		goto H
	}
	GK = h + 168
	bsF = m.G0
	qU = bsF - 16
	m.G0 = qU
	bsG = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	alN = Fn918(m, bsG, 1, qU+8)
	a = m.M
	b = m.StepsLeft
	if alN != 0 {
		goto vD
	}
	*(*int32)(unsafe.Add(a, uint32(GK)+12)) = 0
	bbe = *(*int64)(unsafe.Add(a, uint32(qU)+8))
	bbf = 1000000000
	bbg = base.I64_div_u_s(bbe, bbf)
	*(*int64)(unsafe.Add(a, uint32(GK))) = bbg
	ctv = bbe - bbg*bbf
	*(*uint32)(unsafe.Add(a, uint32(GK)+8)) = uint32(ctv)
vE:
	m.G0 = qU + 16
	ctw = *(*int64)(unsafe.Add(a, uint32(h)+168))
	ctx = int64(*(*int32)(unsafe.Add(a, uint32(h)+176)))
	bsI = base.AtomicLoad32_8u(m, int32(25953000), int32(0))
	if bsI&1 != 0 {
		goto bT
	}
	bsJ = 25953000
	GL = 0
	bsK = m.G0
	f8 = bsK - 32
	m.G0 = f8
	bsL = base.AtomicLoad32_8u(m, bsJ, GL)
	if bsL == GL {
		goto vF
	}
	alP = GL
vG:
	m.G0 = f8 + 32
	if alP == 0 {
		goto bT
	}
	*(*int64)(unsafe.Add(a, _consts[57])) = 1000000000
	bsR = 25953000
	alQ = 0
	bsS = m.G0
	dr = bsS - 48
	m.G0 = dr
	bsT = 1
	base.AtomicStore32_8(m, bsR, alQ, bsT)
	m.StepsLeft = b - 1
	bsU = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bsU == alQ {
		goto vH
	}
	*(*int32)(unsafe.Add(a, uint32(dr)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, dr+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	GP = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = uint8(GP)
	*(*uint8)(unsafe.Add(a, uint32(c)+3238)) = uint8(f9)
	*(*int32)(unsafe.Add(a, uint32(c)+3536)) = GP
	*(*int32)(unsafe.Add(a, uint32(c)+3260)) = 1
	B = c + 144
	GQ = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if GQ == GP {
		goto bU
	}
	bsZ = *(*int32)(unsafe.Add(a, uint32(c)+2384))
	bs0 = int32(*(*uint8)(unsafe.Add(a, uint32(bsZ+GQ-1))))
	if bs0 != 0 {
		goto bU
	}
	alR = GQ
vI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs1 = *(*int32)(unsafe.Add(a, uint32(c)+2400))
	bs2 = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	bs3 = *(*int32)(unsafe.Add(a, uint32(c)+2384))
	alS = 1
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(bs3+alR-alS))))
	*(*uint8)(unsafe.Add(a, uint32(bs1+bs2))) = uint8(e2)
	bs4 = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	*(*int32)(unsafe.Add(a, uint32(c)+2404)) = bs4 + alS
	bs5 = m.G0
	i1 = bs5 - 16
	m.G0 = i1
	m.StepsLeft = b - 1
	bs6 = Fn914(m, 25349928, i1)
	a = m.M
	b = m.StepsLeft
	if uint32(e2) < 127 {
		goto vJ
	}
	m.StepsLeft = b - 1
	Fn10874(m, e2, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vD:
	bsH = m.G1
	*(*int32)(unsafe.Add(a, uint32(bsH+40))) = alN
	goto vE
bT:
	abd = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	if abd == 0 {
		f9 = alL
		goto H
	}
	bbh = *(*int64)(unsafe.Add(a, _consts[57]))
	bbi = abd + bbh
	f9 = base.B2i32(bbh < 0)&base.B2i32(uint64(abd) < uint64(bbi)) | base.B2i32(uint64(bbi) <= uint64(ctw*1000000000+ctx))
	goto H
vK:
	*(*int32)(unsafe.Add(a, uint32(f8))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, f8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vL:
	*(*int32)(unsafe.Add(a, uint32(f8)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, f8+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vF:
	m.StepsLeft = b - 1
	bsM = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bsM != 0 {
		goto vL
	}
	GM = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if GM&2 != 0 {
		goto vM
	}
	GO = GM
vN:
	if GO != 1 {
		goto vO
	}
vP:
	m.StepsLeft = b - 1
	bsQ = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bsQ != 0 {
		goto vK
	}
	alP = base.B2i32(GO != 1)
	goto vG
vM:
	alO = GM
vQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bsN = alO | 4
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(bsN)
	m.StepsLeft = b - 1
	bsO = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	GN = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if GN&2 != 0 {
		alO = GN
		goto vQ
	}
	GO = GN
	goto vN
vO:
	bsP = 2
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(bsP)
	goto vP
vR:
	*(*int32)(unsafe.Add(a, uint32(dr))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, dr)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vS:
	*(*int32)(unsafe.Add(a, uint32(dr)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, dr+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vH:
	bsV = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	bsW = 1
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(bsW)
	m.StepsLeft = b - 1
	bsX = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bsX != 0 {
		goto vS
	}
	if bsV&4 != 0 {
		goto vT
	}
vU:
	m.G0 = dr + 48
	goto bT
vT:
	m.StepsLeft = b - 1
	bsY = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if bsY != 0 {
		goto vR
	}
	goto vU
bU:
	btd = m.G0
	i2 = btd - 16
	m.G0 = i2
	switch int32(-46) {
	case 0:
		goto vV
	case 1:
		ga = 128
		goto bV
	default:
	}
	al2 = *(*int32)(unsafe.Add(a, uint32(B)+2244))
	if al2 != 0 {
		goto vW
	}
	al3 = 127
vX:
	btg = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	i3 = btg
vY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(i3) {
		goto vZ
	}
	al4 = i3 << 4
	bth = int32(*(*uint8)(unsafe.Add(a, uint32(al4)+uint32(_consts[61]))))
	if bth == al3 {
		ga = i3
		goto bV
	}
	al5 = int32(*(*uint8)(unsafe.Add(a, uint32(al4)+uint32(_consts[62]))))
	if al5 != 127 {
		i3 = al5
		goto vY
	}
	m.StepsLeft = b - 1
	bti = Fn3719(m, 20)
	a = m.M
	b = m.StepsLeft
	al6 = 66
	al7 = *(*int32)(unsafe.Add(a, uint32(B)+2244))
	if al7 == 0 {
		GR = al6
		goto gP
	}
	btj = *(*int32)(unsafe.Add(a, uint32(B)+2240))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(btj+al7-1))))
	if base.B2i32(i4 == 0)|base.B2i32(i4 == 127) != 0 {
		GR = al6
		goto gP
	}
	if 127 <= uint32(i4) {
		goto v0
	}
	btk = int32(*(*uint8)(unsafe.Add(a, uint32(i4<<4)+uint32(_consts[63]))))
	GR = btk
gP:
	m.StepsLeft = b - 1
	btl = Fn3719(m, GR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i2)+4)) = btl
	*(*int32)(unsafe.Add(a, uint32(i2))) = bti
	m.StepsLeft = b - 1
	btm = Fn10873(m, 8451942, i2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = btm
	base.Wasm_trap_unreachable()
	for {
	}
v1:
	bs9 = *(*int32)(unsafe.Add(a, uint32(c)+2400))
	bta = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	btb = 128
	*(*uint8)(unsafe.Add(a, uint32(bs9+bta))) = uint8(btb)
	btc = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	*(*int32)(unsafe.Add(a, uint32(c)+2404)) = btc + 1
	goto bU
v2:
	al1 = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if al1 != 0 {
		alR = al1
		goto vI
	}
	goto v1
v3:
	al0 = 0
	m.StepsLeft = b - 1
	Fn10874(m, al0, al0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v4:
	alZ = 0
	m.StepsLeft = b - 1
	Fn10874(m, alZ, alZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vJ:
	cty = int64(*(*int32)(unsafe.Add(a, uint32(i1)+8)))
	ctz = *(*int64)(unsafe.Add(a, uint32(i1)))
	bbj = cty + ctz*1000000000
	alT = B - -64 + e2<<3
	abe = *(*int64)(unsafe.Add(a, uint32(alT)))
	if uint64(bbj) < uint64(abe) {
		goto v5
	}
	Aj = bbj
v6:
	if e2 != 0 {
		goto v7
	}
	*(*int64)(unsafe.Add(a, uint32(B)+1088)) = Aj
	alV = *(*int32)(unsafe.Add(a, uint32(B)+2244))
	if alV == 0 {
		goto v3
	}
	*(*int32)(unsafe.Add(a, uint32(B)+2244)) = alV - 1
	ctA = *(*int64)(unsafe.Add(a, uint32(B)+64))
	abf = ctA
v8:
	bbk = 9223372036854775807
	Ak = Aj - abf
	if uint64(bbk) <= uint64(Ak) {
		goto v9
	}
	bbl = Ak
wa:
	if 0 < Ak {
		goto wb
	}
	bbm = Ak
wc:
	if uint64(abf) < uint64(Aj) {
		goto wd
	}
	abg = bbm
we:
	alW = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if alW != 0 {
		goto wf
	}
wg:
	*(*int64)(unsafe.Add(a, uint32(alT))) = 0
	alY = B + e2<<3
	ctC = *(*int64)(unsafe.Add(a, uint32(alY)+1104))
	*(*int64)(unsafe.Add(a, uint32(alY)+1104)) = ctC + abg
	m.G0 = i1 + 16
	goto v2
v5:
	bs7 = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+2308)) = uint8(bs7)
	Aj = abe
	goto v6
v7:
	alU = *(*int32)(unsafe.Add(a, uint32(B)+2244))
	if alU == 0 {
		goto v4
	}
	*(*int32)(unsafe.Add(a, uint32(B)+2244)) = alU - 1
	abf = abe
	goto v8
v9:
	bbl = bbk
	goto wa
wb:
	bbm = int64(-9223372036854775807 - 1)
	goto wc
wd:
	abg = bbl
	goto we
wf:
	bs8 = *(*int32)(unsafe.Add(a, uint32(B)+48))
	alX = bs8 + alW*2176 + e2<<3 - 2072
	ctB = *(*int64)(unsafe.Add(a, uint32(alX)))
	*(*int64)(unsafe.Add(a, uint32(alX))) = ctB + abg
	goto wg
wh:
	btn = m.G0
	ds = btn - 16
	m.G0 = ds
	al8 = *(*int32)(unsafe.Add(a, uint32(B)+2244))
	if al8 == 0 {
		goto wi
	}
	btq = *(*int32)(unsafe.Add(a, uint32(B)+2240))
	btr = int32(*(*uint8)(unsafe.Add(a, uint32(btq+al8-1))))
	m.StepsLeft = b - 1
	bts = Fn914(m, 25349928, ds)
	a = m.M
	b = m.StepsLeft
	ctF = int64(*(*int32)(unsafe.Add(a, uint32(ds)+8)))
	ctG = *(*int64)(unsafe.Add(a, uint32(ds)))
	abh = ctF + ctG*1000000000
	al9 = 127
	i5 = *(*int32)(unsafe.Add(a, uint32(B)+2244))
	if btr == al9 {
		goto wj
	}
	if i5 == 0 {
		ama = al9
		goto gQ
	}
	btt = *(*int32)(unsafe.Add(a, uint32(B)+2240))
	GS = int32(*(*uint8)(unsafe.Add(a, uint32(btt+i5-1))))
	if 127 <= uint32(GS) {
		ama = GS
		goto gQ
	}
	bbn = *(*int64)(unsafe.Add(a, uint32(B - -64 + GS<<3)))
	if uint64(bbn) <= uint64(abh) {
		goto wk
	}
	btu = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+2308)) = uint8(btu)
	qV = i5
	Al = bbn
bW:
	btv = *(*int32)(unsafe.Add(a, uint32(B)+2240))
	*(*uint8)(unsafe.Add(a, uint32(btv+qV))) = uint8(ga)
	btw = *(*int32)(unsafe.Add(a, uint32(B)+2244))
	*(*int32)(unsafe.Add(a, uint32(B)+2244)) = btw + 1
	if 127 <= uint32(ga) {
		goto wl
	}
	*(*int64)(unsafe.Add(a, uint32(B+ga<<3)+64)) = Al
	m.G0 = ds + 16
	amb = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3237)) = uint8(amb)
	btx = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(amb)))
	amc = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if amc == 0 {
		goto vC
	}
	amd = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ame = amd + amc<<2
	amf = 0
	dt = amd
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = *(*int32)(unsafe.Add(a, uint32(dt)))
	bty = *(*int32)(unsafe.Add(a, uint32(c)+3256))
	if bty == 8 {
		goto wm
	}
	amh = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+2316)))
	*(*uint8)(unsafe.Add(a, uint32(gb)+2319)) = uint8(amh)
	if amh != 1 {
		goto gS
	}
wn:
	ami = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ami)+12)) = 1
	amj = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ami)+8)), uint32(amj))
	N = *(*int32)(unsafe.Add(a, uint32(dt)))
	O = 25953020
	*(*int32)(unsafe.Add(a, uint32(N)+568)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+564)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+560)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+556)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+552)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+548)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+544)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+540)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+536)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+532)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+528)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+524)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+520)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+516)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+512)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+508)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+504)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+500)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+496)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+492)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+488)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+484)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+480)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+476)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+472)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+468)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+464)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+460)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+456)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+452)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+448)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+444)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+440)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+436)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+432)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+428)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+424)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+420)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+416)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+412)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+408)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+404)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+400)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+396)) = O
	*(*int32)(unsafe.Add(a, uint32(N)+392)) = O
	btD = *(*int32)(unsafe.Add(a, uint32(dt)))
	GU = amj
wo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qX = GU + btD
	amk = qX + 752
	btE = *(*int32)(unsafe.Add(a, uint32(amk)))
	aml = qX + 572
	btF = *(*int32)(unsafe.Add(a, uint32(aml)))
	*(*int32)(unsafe.Add(a, uint32(amk))) = btF
	*(*int32)(unsafe.Add(a, uint32(aml))) = btE
	amm = qX + 756
	ctH = *(*int64)(unsafe.Add(a, uint32(amm)))
	amn = qX + 576
	ctI = *(*int64)(unsafe.Add(a, uint32(amn)))
	*(*int64)(unsafe.Add(a, uint32(amm))) = ctI
	*(*int64)(unsafe.Add(a, uint32(amn))) = ctH
	amo = GU + 12
	if amo != 180 {
		GU = amo
		goto wo
	}
	amp = dt + 4
	if amp != ame {
		amf = 1
		dt = amp
		goto gR
	}
	btG = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(int32(1))))
wp:
	btK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3272)))
	if btK != 1 {
		goto gT
	}
	btL = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if btL == 0 {
		goto gT
	}
	amt = 25954296
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = amt
	*(*int64)(unsafe.Add(a, uint32(h)+172)) = 4294967296
	amu = h + 180
	*(*int32)(unsafe.Add(a, uint32(h)+168)) = amu
	m.StepsLeft = b - 1
	amv = Fn1044(m, amt)
	a = m.M
	b = m.StepsLeft
	if amv != 0 {
		a5m = amv
		goto gF
	}
	btM = m.G0
	i6 = btM - 16
	m.G0 = i6
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = 0
	btN = 25950264
	ctJ = *(*int64)(unsafe.Add(a, _consts[65]))
	bbo = ctJ*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[65])) = bbo
	btO = base.I32_rem_u_s(base.I32_wrap_i64(int64(uint64(bbo)>>33)), int32(100))
	if btO == 0 {
		goto wq
	}
wr:
	btQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = uint8(btQ)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = 1
	GV = c + 4620
	btR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	if GV == btR {
		goto ws
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8615648
	base.Wasm_trap_unreachable()
	for {
	}
vZ:
	m.StepsLeft = b - 1
	Fn10874(m, i3, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	m.G0 = i2 + 16
	goto wh
vV:
	ga = 127
	goto bV
vW:
	bte = *(*int32)(unsafe.Add(a, uint32(B)+2240))
	btf = int32(*(*uint8)(unsafe.Add(a, uint32(bte+al2-1))))
	al3 = btf
	goto vX
v0:
	m.StepsLeft = b - 1
	Fn10874(m, i4, 127)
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
gQ:
	m.StepsLeft = b - 1
	Fn10874(m, ama, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
wi:
	m.StepsLeft = b - 1
	bto = Fn914(m, 25349928, ds)
	a = m.M
	b = m.StepsLeft
	ctD = int64(*(*int32)(unsafe.Add(a, uint32(ds)+8)))
	ctE = *(*int64)(unsafe.Add(a, uint32(ds)))
	btp = *(*int32)(unsafe.Add(a, uint32(B)+2244))
	qV = btp
	Al = ctD + ctE*1000000000
	goto bW
wj:
	qV = i5
	Al = abh
	goto bW
wk:
	qV = i5
	Al = abh
	goto bW
wt:
	amr = 1
	btJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(amr)))
	ams = 0
	if amf&amr == ams {
		ja = ams
		goto X
	}
	goto wp
gS:
	btI = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+3237)) = uint8(btI)
	amq = dt + 4
	if amq != ame {
		dt = amq
		goto gR
	}
	goto wt
gU:
	btH = 0
	*(*uint8)(unsafe.Add(a, uint32(gb)+2319)) = uint8(btH)
	goto gS
wm:
	GT = *(*int32)(unsafe.Add(a, uint32(gb)+1752))
	btz = *(*int32)(unsafe.Add(a, uint32(gb)+1756))
	qW = GT
wu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(GT+btz<<2) <= uint32(qW) {
		goto gU
	}
	btA = *(*int32)(unsafe.Add(a, uint32(qW)))
	btB = int32(*(*uint8)(unsafe.Add(a, uint32(btA)+84)))
	if btB == 1 {
		btC = 1
		*(*uint8)(unsafe.Add(a, uint32(gb)+2319)) = uint8(btC)
		goto wn
	}
	amg = qW + 4
	if uint32(amg) < uint32(GT) {
		goto gU
	}
	qW = amg
	goto wu
bX:
	bt8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3248)))
	if bt8 == 0 {
		goto e
	}
	G9 = 1
	amL = *(*int32)(unsafe.Add(a, uint32(c)+3244))
	if amL == 2 {
		ja = G9
		goto X
	}
	bt9 = *(*int32)(unsafe.Add(a, uint32(c)+3256))
	if bt9 == 53 {
		ja = G9
		goto X
	}
	dv = *(*int32)(unsafe.Add(a, _consts[12]))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	bua = m.G0
	S = bua - 96
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = e3
	*(*int32)(unsafe.Add(a, uint32(S)+68)) = base.B2i32(amL == 1)
	amM = S + 32
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = amM
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = 34359738368
	Ha = 0
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = Ha
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Ha
	Hb = *(*int32)(unsafe.Add(a, uint32(e3)+592))
	amN = *(*int32)(unsafe.Add(a, uint32(e3)+596))
	amO = amN << 4
	q2 = Hb + amO
	*(*int32)(unsafe.Add(a, uint32(S)+88)) = S + 20
	*(*int32)(unsafe.Add(a, uint32(S)+84)) = S + 12
	*(*int32)(unsafe.Add(a, uint32(S)+80)) = S + 16
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = S - -64
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = S + 68
	if amN == Ha {
		gc = Hb
		goto gV
	}
	q3 = Hb
	amP = amO
wv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bub = Fn6663(m, S+72, q3)
	a = m.M
	b = m.StepsLeft
	if bub != 0 {
		gc = q3
		goto gV
	}
	amQ = 16
	amR = amP - amQ
	if amR != 0 {
		q3 = q3 + amQ
		amP = amR
		goto wv
	}
	q4 = q2
bY:
	bum = *(*int32)(unsafe.Add(a, uint32(e3)+592))
	am0 = *(*int32)(unsafe.Add(a, uint32(e3)+596))
	am1 = 4
	Hd = bum + am0<<(uint(am1)%32)
	am2 = Hd - q4
	am3 = 0
	am4 = am3 - am2
	if am4 < am3 {
		goto ww
	}
	ana = am0
wx:
	*(*int32)(unsafe.Add(a, uint32(e3)+596)) = ana - am2>>(uint(am1)%32)
	i8 = *(*int32)(unsafe.Add(a, uint32(S)+64))
	buw = *(*int32)(unsafe.Add(a, uint32(i8)+596))
	if buw != 0 {
		goto gW
	}
	anb = *(*int32)(unsafe.Add(a, uint32(i8)+592))
	anc = i8 + 608
	if anb == anc {
		goto gW
	}
	m.StepsLeft = b - 1
	Fn1062(m, anb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i8)+600)) = 4
	*(*int32)(unsafe.Add(a, uint32(i8)+592)) = anc
gW:
	bux = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if bux != 0 {
		goto wy
	}
	anQ = 0
wz:
	Hz = *(*int32)(unsafe.Add(a, uint32(S)+20))
	anR = Hz + anQ<<2
	if uint32(Hz) < uint32(anR) {
		goto wA
	}
wB:
	anZ = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if amM != anZ {
		goto wC
	}
wD:
	m.G0 = S + 96
	ja = G9
	goto X
gT:
	m.StepsLeft = b - 1
	Fn3489(m, c+4616)
	a = m.M
	b = m.StepsLeft
	goto bX
wE:
	cP = *(*int32)(unsafe.Add(a, uint32(h)+184))
	GX = 0
	qZ = *(*int32)(unsafe.Add(a, uint32(cP)))
	amA = qZ & 128
	btY = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	amB = qZ & 15
	if amB == GX {
		GZ = GX
		G2 = GX
		goto bZ
	}
	amC = m.G1
	q0 = amC + 52
	btZ = *(*int32)(unsafe.Add(a, uint32(q0)+20))
	amD = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if btZ != amD&1073741823 {
		G6 = 63
		goto b0
	}
	if qZ&3 != 1 {
		goto gX
	}
	amE = *(*int32)(unsafe.Add(a, uint32(cP)+20))
	if amE == 0 {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(cP)+20)) = amE - 1
	G7 = 0
wF:
	if G7 != 0 {
		cA = G7
		goto o
	}
	bt2 = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if bt2 != 0 {
		goto wG
	}
wH:
	*(*int32)(unsafe.Add(a, uint32(h)+172)) = 0
	amK = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if amK == amu {
		goto bX
	}
	m.StepsLeft = b - 1
	Fn1062(m, amK)
	a = m.M
	b = m.StepsLeft
	goto bX
wq:
	m.StepsLeft = b - 1
	btP = Fn914(m, 25349928, i6)
	a = m.M
	b = m.StepsLeft
	ctK = int64(*(*int32)(unsafe.Add(a, uint32(i6)+8)))
	ctL = *(*int64)(unsafe.Add(a, uint32(i6)))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = ctK + ctL*1000000000
	goto wr
ws:
	du = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	GW = du + 2872
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = GW
	amw = *(*int32)(unsafe.Add(a, uint32(du)+2876))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = amw
	*(*int32)(unsafe.Add(a, uint32(amw))) = GV
	*(*int32)(unsafe.Add(a, uint32(du)+2876)) = GV
	btS = *(*int32)(unsafe.Add(a, uint32(du)+2868))
	btT = *(*int32)(unsafe.Add(a, uint32(du)+2864))
	if uint32(btT) <= uint32(btS) {
		goto gY
	}
wI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(GW)))
	if bf == GW {
		goto gY
	}
	btU = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	amx = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(btU))) = amx
	btV = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	*(*int32)(unsafe.Add(a, uint32(amx)+4)) = btV
	*(*int32)(unsafe.Add(a, uint32(bf)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(bf))) = bf
	qY = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(bf))) = qY + 300
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bf
	amy = *(*int32)(unsafe.Add(a, uint32(qY)+304))
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = amy
	*(*int32)(unsafe.Add(a, uint32(amy))) = bf
	*(*int32)(unsafe.Add(a, uint32(qY)+304)) = bf
	m.StepsLeft = b - 1
	Fn6647(m, qY, h+168)
	a = m.M
	b = m.StepsLeft
	btW = *(*int32)(unsafe.Add(a, uint32(du)+2868))
	amz = btW + 1
	*(*int32)(unsafe.Add(a, uint32(du)+2868)) = amz
	btX = *(*int32)(unsafe.Add(a, uint32(du)+2864))
	if uint32(amz) < uint32(btX) {
		goto wI
	}
gY:
	m.G0 = i6 + 16
	goto wE
b0:
	G7 = G6
	goto wF
bZ:
	G3 = cP + 4
wJ:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G4 = *(*int32)(unsafe.Add(a, uint32(G3)))
	bt0 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(G3))), base.Ui32(G4), base.Ui32(GZ)))
	if G4 != bt0 {
		goto wJ
	}
	G5 = 0
	if base.B2i32(amB == G5)|base.B2i32(amA == G5) == G5 {
		goto wK
	}
wL:
	q1 = 0
	if base.B2i32(btY == q1)&base.B2i32(q1 <= G4) != 0 {
		G6 = q1
		goto b0
	}
	bt1 = base.AtomicNotify(m, G3, int32(0), int32(1))
	G6 = q1
	goto b0
gX:
	if amA != 0 {
		goto wM
	}
wN:
	amF = amD << 1 & (qZ << 29) >> 31 & 2147483647
	amG = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	GY = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	*(*int32)(unsafe.Add(a, uint32(amG))) = GY
	if GY == amC+124 {
		GZ = amF
		G2 = q0
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(GY-4))) = amG
	GZ = amF
	G2 = q0
	goto bZ
wM:
	*(*int32)(unsafe.Add(a, uint32(q0)+80)) = cP + 16
	goto wN
wK:
	*(*int32)(unsafe.Add(a, uint32(G2)+80)) = 0
	goto wL
wG:
	amH = 0
	G8 = amH
	amI = amH
wO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt3 = *(*int32)(unsafe.Add(a, uint32(h)+168))
	bt4 = *(*int32)(unsafe.Add(a, uint32(bt3+G8)))
	bt5 = *(*int32)(unsafe.Add(a, _consts[12]))
	bt6 = *(*int32)(unsafe.Add(a, uint32(bt5)+324))
	m.StepsLeft = b - 1
	m.T0[bt6].(func(*base.Module, int32))(m, bt4)
	a = m.M
	b = m.StepsLeft
	amJ = amI + 1
	bt7 = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if uint32(amJ) < uint32(bt7) {
		G8 = G8 + 4
		amI = amJ
		goto wO
	}
	goto wH
gV:
	if gc == q2 {
		q4 = gc
		goto bY
	}
	amS = gc + 16
	if amS == q2 {
		q4 = gc
		goto bY
	}
	gd = gc
	i7 = amS
wP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	buc = Fn6663(m, S+72, i7)
	a = m.M
	b = m.StepsLeft
	if buc == 0 {
		goto wQ
	}
	Hc = gd
wR:
	amZ = i7 + 16
	if amZ != q2 {
		gd = Hc
		i7 = amZ
		goto wP
	}
	q4 = Hc
	goto bY
wQ:
	ctM = *(*int64)(unsafe.Add(a, uint32(i7)))
	*(*int64)(unsafe.Add(a, uint32(gd))) = ctM
	amT = i7 + 8
	bud = *(*int32)(unsafe.Add(a, uint32(amT)))
	amU = 0
	*(*int32)(unsafe.Add(a, uint32(amT))) = amU
	bg = *(*int32)(unsafe.Add(a, uint32(gd)+8))
	*(*int32)(unsafe.Add(a, uint32(gd)+8)) = bud
	if bg == amU {
		goto b1
	}
	amV = 1
	bue = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bg))), base.Ui32(amV)))
	if bue != amV {
		goto b1
	}
	m.StepsLeft = b - 1
	buf = Fn5928(m, bg+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bug = Fn5928(m, bg+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	buh = Fn5928(m, bg+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bui = Fn5928(m, bg+60)
	a = m.M
	b = m.StepsLeft
	amW = *(*int32)(unsafe.Add(a, uint32(bg)+56))
	if amW != 0 {
		goto wS
	}
wT:
	m.StepsLeft = b - 1
	amX = Fn932(m, bg+20)
	a = m.M
	b = m.StepsLeft
	if amX == 0 {
		goto wU
	}
	bul = m.G1
	*(*int32)(unsafe.Add(a, uint32(bul+40))) = amX
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	Hc = gd + 16
	goto wR
wV:
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
	goto b1
wS:
	if uint32(amW) <= 2 {
		goto wW
	}
wX:
	*(*int32)(unsafe.Add(a, uint32(bg)+56)) = 0
	goto wT
wW:
	m.StepsLeft = b - 1
	buj = Fn5928(m, bg+48)
	a = m.M
	b = m.StepsLeft
	goto wX
wU:
	amY = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+16)))
	if 8 <= uint32(amY) {
		goto wY
	}
	m.StepsLeft = b - 1
	buk = Fn5928(m, bg+8)
	a = m.M
	b = m.StepsLeft
wZ:
	goto wV
wY:
	if uint32(amY) < 11 {
		goto wZ
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
ww:
	He = am4 + Hd
w0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(He+8)))
	if bh == 0 {
		goto b2
	}
	am5 = 1
	bun = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bh))), base.Ui32(am5)))
	if bun != am5 {
		goto b2
	}
	m.StepsLeft = b - 1
	buo = Fn5928(m, bh+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bup = Fn5928(m, bh+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	buq = Fn5928(m, bh+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bur = Fn5928(m, bh+60)
	a = m.M
	b = m.StepsLeft
	am6 = *(*int32)(unsafe.Add(a, uint32(bh)+56))
	if am6 != 0 {
		goto w1
	}
w2:
	m.StepsLeft = b - 1
	am7 = Fn932(m, bh+20)
	a = m.M
	b = m.StepsLeft
	if am7 == 0 {
		goto w3
	}
	buu = m.G1
	*(*int32)(unsafe.Add(a, uint32(buu+40))) = am7
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
w4:
	buv = *(*int32)(unsafe.Add(a, uint32(e3)+596))
	ana = buv
	goto wx
b2:
	am9 = He + 16
	if uint32(am9) < uint32(Hd) {
		He = am9
		goto w0
	}
	goto w4
w5:
	m.StepsLeft = b - 1
	Fn1062(m, bh)
	a = m.M
	b = m.StepsLeft
	goto b2
w1:
	if uint32(am6) <= 2 {
		goto w6
	}
w7:
	*(*int32)(unsafe.Add(a, uint32(bh)+56)) = 0
	goto w2
w6:
	m.StepsLeft = b - 1
	bus = Fn5928(m, bh+48)
	a = m.M
	b = m.StepsLeft
	goto w7
w3:
	am8 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+16)))
	if 8 <= uint32(am8) {
		goto w8
	}
	m.StepsLeft = b - 1
	but = Fn5928(m, bh+8)
	a = m.M
	b = m.StepsLeft
w9:
	goto w5
w8:
	if uint32(am8) < 11 {
		goto w9
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
wy:
	and = 25954296
	*(*int32)(unsafe.Add(a, uint32(S)+88)) = and
	*(*int64)(unsafe.Add(a, uint32(S)+76)) = 4294967296
	ane = S + 84
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = ane
	m.StepsLeft = b - 1
	anf = Fn1044(m, and)
	a = m.M
	b = m.StepsLeft
	if anf == 0 {
		goto xa
	}
	zl = anf
	goto az
gZ:
	cQ = *(*int32)(unsafe.Add(a, uint32(S)+88))
	Hp = 0
	rb = *(*int32)(unsafe.Add(a, uint32(cQ)))
	anF = rb & 128
	buS = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	anG = rb & 15
	if anG == Hp {
		Hr = Hp
		Hs = Hp
		goto b3
	}
	anH = m.G1
	rc = anH + 52
	buT = *(*int32)(unsafe.Add(a, uint32(rc)+20))
	anI = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if buT != anI&1073741823 {
		Hw = 63
		goto b4
	}
	if rb&3 != 1 {
		goto g0
	}
	anJ = *(*int32)(unsafe.Add(a, uint32(cQ)+20))
	if anJ == 0 {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(cQ)+20)) = anJ - 1
	Hx = 0
xb:
	if Hx != 0 {
		Zs = Hx
		goto bJ
	}
	buW = *(*int32)(unsafe.Add(a, uint32(S)+76))
	if buW != 0 {
		goto xc
	}
xd:
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = 0
	anP = *(*int32)(unsafe.Add(a, uint32(S)+72))
	if ane != anP {
		goto xe
	}
xf:
	bu2 = *(*int32)(unsafe.Add(a, uint32(S)+24))
	anQ = bu2
	goto wz
xa:
	ang = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if ang == 0 {
		goto gZ
	}
	anh = *(*int32)(unsafe.Add(a, uint32(S)+20))
	bx = dv + 276
	q5 = anh
xg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = 0
	ani = *(*int32)(unsafe.Add(a, uint32(dv)+280))
	buy = *(*int32)(unsafe.Add(a, uint32(dv)+284))
	if ani == buy {
		goto xh
	}
	anw = ani
xi:
	buG = *(*int32)(unsafe.Add(a, uint32(dv)+276))
	*(*int32)(unsafe.Add(a, uint32(buG+anw<<2))) = e4
	buH = *(*int32)(unsafe.Add(a, uint32(dv)+280))
	*(*int32)(unsafe.Add(a, uint32(dv)+280)) = buH + 1
	m.StepsLeft = b - 1
	Fn6647(m, dv, S+72)
	a = m.M
	b = m.StepsLeft
g1:
	anE = q5 + 4
	if anE != anh+ang<<2 {
		q5 = anE
		goto xg
	}
	goto gZ
xj:
	if e4 == 0 {
		goto g1
	}
	Hn = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	anx = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	if anx != 0 {
		goto xk
	}
	Ho = Hn
xl:
	if e4+20 != Ho {
		goto xm
	}
xn:
	m.StepsLeft = b - 1
	Fn1062(m, e4)
	a = m.M
	b = m.StepsLeft
	goto g1
xh:
	q6 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if q6 != 4 {
		goto xo
	}
	m.StepsLeft = b - 1
	Hk = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if Hk == 0 {
		goto xp
	}
	anr = 4
	ans = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if ans != 0 {
		goto xq
	}
	Hm = anr
	anv = 0
xr:
	m.StepsLeft = b - 1
	Fn6665(m, Hm, Hm+anv<<2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = Hk
xs:
	q9 = 1
b5:
	if q9 == 0 {
		goto xj
	}
	buF = *(*int32)(unsafe.Add(a, uint32(dv)+280))
	anw = buF
	goto xi
xo:
	i9 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if i9 == 0 {
		goto xt
	}
	if 268435455 < uint32(i9) {
		goto xu
	}
	Hf = 1
	anj = 3
	ank = i9 << (uint(anj) % 32)
	Hg = i9
	Hh = i9<<(uint(Hf)%32) | base.B2i32(uint32(anj) < uint32(Hf<<(uint(0-base.I32_clz(ank-Hf))%32)-ank))
xv:
	m.StepsLeft = b - 1
	Hi = Fn1061(m, Hh<<2)
	a = m.M
	b = m.StepsLeft
	if Hi == 0 {
		goto xw
	}
	if Hg == 0 {
		goto xx
	}
	Hj = Hi
	q7 = q6
xy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	buz = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = 0
	*(*int32)(unsafe.Add(a, uint32(Hj))) = buz
	anl = 4
	anm = q7 + anl
	ann = *(*int32)(unsafe.Add(a, uint32(bx)))
	buA = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ano = ann + buA<<2
	if uint32(anm) < uint32(ano) {
		Hj = Hj + anl
		q7 = anm
		goto xy
	}
	anp = ann
	anq = ano
xz:
	m.StepsLeft = b - 1
	Fn6665(m, anp, anq)
	a = m.M
	b = m.StepsLeft
	buB = *(*int32)(unsafe.Add(a, uint32(bx)))
	m.StepsLeft = b - 1
	Fn1062(m, buB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = Hh
	*(*int32)(unsafe.Add(a, uint32(bx))) = Hi
	goto xs
xt:
	Hg = 0
	Hh = 1
	goto xv
xu:
	q9 = 0
	goto b5
xw:
	q9 = 0
	goto b5
xx:
	anp = q6
	anq = q6 + Hg<<2
	goto xz
xp:
	q9 = 0
	goto b5
xq:
	Hl = Hk
	q8 = anr
xA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	buC = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = 0
	*(*int32)(unsafe.Add(a, uint32(Hl))) = buC
	ant = 4
	anu = q8 + ant
	if uint32(anu) < uint32(ans<<2+4) {
		Hl = Hl + ant
		q8 = anu
		goto xA
	}
	buD = *(*int32)(unsafe.Add(a, uint32(bx)))
	buE = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	Hm = buD
	anv = buE
	goto xr
xk:
	ra = Hn
xB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	buI = Fn5928(m, ra+4)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(ra)))
	if bi == 0 {
		goto b6
	}
	anz = 1
	buJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bi))), base.Ui32(anz)))
	if buJ != anz {
		goto b6
	}
	m.StepsLeft = b - 1
	buK = Fn5928(m, bi+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	buL = Fn5928(m, bi+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	buM = Fn5928(m, bi+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	buN = Fn5928(m, bi+60)
	a = m.M
	b = m.StepsLeft
	anA = *(*int32)(unsafe.Add(a, uint32(bi)+56))
	if anA != 0 {
		goto xC
	}
xD:
	m.StepsLeft = b - 1
	anB = Fn932(m, bi+20)
	a = m.M
	b = m.StepsLeft
	if anB == 0 {
		goto xE
	}
	buQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(buQ+40))) = anB
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
xF:
	buR = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	Ho = buR
	goto xl
b6:
	anD = ra + 8
	if uint32(anD) < uint32(Hn+anx<<3) {
		ra = anD
		goto xB
	}
	goto xF
xG:
	m.StepsLeft = b - 1
	Fn1062(m, bi)
	a = m.M
	b = m.StepsLeft
	goto b6
xC:
	if uint32(anA) <= 2 {
		goto xH
	}
xI:
	*(*int32)(unsafe.Add(a, uint32(bi)+56)) = 0
	goto xD
xH:
	m.StepsLeft = b - 1
	buO = Fn5928(m, bi+48)
	a = m.M
	b = m.StepsLeft
	goto xI
xE:
	anC = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+16)))
	if 8 <= uint32(anC) {
		goto xJ
	}
	m.StepsLeft = b - 1
	buP = Fn5928(m, bi+8)
	a = m.M
	b = m.StepsLeft
xK:
	goto xG
xJ:
	if uint32(anC) < 11 {
		goto xK
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
xm:
	m.StepsLeft = b - 1
	Fn1062(m, Ho)
	a = m.M
	b = m.StepsLeft
	goto xn
b4:
	Hx = Hw
	goto xb
b3:
	Ht = cQ + 4
xL:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hu = *(*int32)(unsafe.Add(a, uint32(Ht)))
	buU = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(Ht))), base.Ui32(Hu), base.Ui32(Hr)))
	if Hu != buU {
		goto xL
	}
	Hv = 0
	if base.B2i32(anG == Hv)|base.B2i32(anF == Hv) == Hv {
		goto xM
	}
xN:
	rd = 0
	if base.B2i32(buS == rd)&base.B2i32(rd <= Hu) != 0 {
		Hw = rd
		goto b4
	}
	buV = base.AtomicNotify(m, Ht, int32(0), int32(1))
	Hw = rd
	goto b4
g0:
	if anF != 0 {
		goto xO
	}
xP:
	anK = anI << 1 & (rb << 29) >> 31 & 2147483647
	anL = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	Hq = *(*int32)(unsafe.Add(a, uint32(cQ)+16))
	*(*int32)(unsafe.Add(a, uint32(anL))) = Hq
	if Hq == anH+124 {
		Hr = anK
		Hs = rc
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(Hq-4))) = anL
	Hr = anK
	Hs = rc
	goto b3
xO:
	*(*int32)(unsafe.Add(a, uint32(rc)+80)) = cQ + 16
	goto xP
xM:
	*(*int32)(unsafe.Add(a, uint32(Hs)+80)) = 0
	goto xN
xc:
	anM = 0
	anN = anM
	Hy = anM
xQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	buX = *(*int32)(unsafe.Add(a, uint32(S)+72))
	buY = *(*int32)(unsafe.Add(a, uint32(buX+Hy)))
	buZ = *(*int32)(unsafe.Add(a, _consts[12]))
	bu0 = *(*int32)(unsafe.Add(a, uint32(buZ)+324))
	m.StepsLeft = b - 1
	m.T0[bu0].(func(*base.Module, int32))(m, buY)
	a = m.M
	b = m.StepsLeft
	anO = anN + 1
	bu1 = *(*int32)(unsafe.Add(a, uint32(S)+76))
	if uint32(anO) < uint32(bu1) {
		anN = anO
		Hy = Hy + 4
		goto xQ
	}
	goto xd
xe:
	m.StepsLeft = b - 1
	Fn1062(m, anP)
	a = m.M
	b = m.StepsLeft
	goto xf
xR:
	bvc = m.G1
	*(*int32)(unsafe.Add(a, uint32(bvc+40))) = anV
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
wA:
	re = Hz
xS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(re))) = 0
	if ge != 0 {
		goto xT
	}
xU:
	anY = re + 4
	if uint32(anY) < uint32(anR) {
		re = anY
		goto xS
	}
	goto wB
xT:
	HA = *(*int32)(unsafe.Add(a, uint32(ge)+8))
	anS = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	if anS != 0 {
		goto xV
	}
	HB = HA
xW:
	if ge+20 != HB {
		goto xX
	}
xY:
	m.StepsLeft = b - 1
	Fn1062(m, ge)
	a = m.M
	b = m.StepsLeft
	goto xU
xV:
	rf = HA
xZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bu3 = Fn5928(m, rf+4)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(rf)))
	if bj == 0 {
		goto g2
	}
	anT = 1
	bu4 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bj))), base.Ui32(anT)))
	if bu4 != anT {
		goto g2
	}
	m.StepsLeft = b - 1
	bu5 = Fn5928(m, bj+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bu6 = Fn5928(m, bj+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bu7 = Fn5928(m, bj+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bu8 = Fn5928(m, bj+60)
	a = m.M
	b = m.StepsLeft
	anU = *(*int32)(unsafe.Add(a, uint32(bj)+56))
	if anU != 0 {
		goto x0
	}
x1:
	m.StepsLeft = b - 1
	anV = Fn932(m, bj+20)
	a = m.M
	b = m.StepsLeft
	if anV != 0 {
		goto xR
	}
	anW = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+16)))
	if 8 <= uint32(anW) {
		goto x2
	}
	m.StepsLeft = b - 1
	bva = Fn5928(m, bj+8)
	a = m.M
	b = m.StepsLeft
x3:
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
g2:
	anX = rf + 8
	if uint32(anX) < uint32(HA+anS<<3) {
		rf = anX
		goto xZ
	}
	bvb = *(*int32)(unsafe.Add(a, uint32(ge)+8))
	HB = bvb
	goto xW
x0:
	if uint32(anU) <= 2 {
		goto x4
	}
x5:
	*(*int32)(unsafe.Add(a, uint32(bj)+56)) = 0
	goto x1
x4:
	m.StepsLeft = b - 1
	bu9 = Fn5928(m, bj+48)
	a = m.M
	b = m.StepsLeft
	goto x5
x2:
	if uint32(anW) < 11 {
		goto x3
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
xX:
	m.StepsLeft = b - 1
	Fn1062(m, HB)
	a = m.M
	b = m.StepsLeft
	goto xY
wC:
	m.StepsLeft = b - 1
	Fn1062(m, anZ)
	a = m.M
	b = m.StepsLeft
	goto wD
vz:
	bve = *(*int32)(unsafe.Add(a, uint32(c)+2384))
	bvf = int32(*(*uint8)(unsafe.Add(a, uint32(bve+an0-1))))
	an1 = bvf
	goto vA
x6:
	bvk = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if bvk != 0 {
		goto aB
	}
	aoa = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	if aoa == 0 {
		goto aB
	}
	bvl = *(*int32)(unsafe.Add(a, uint32(c)+2400))
	bvm = int32(*(*uint8)(unsafe.Add(a, uint32(bvl+aoa-1))))
	if bvm != 128 {
		goto aB
	}
	bvn = m.G0
	bN = bvn - 16
	m.G0 = bN
	aob = *(*int32)(unsafe.Add(a, uint32(B)+2260))
	if aob != 0 {
		goto x7
	}
	aoe = 0
	m.StepsLeft = b - 1
	Fn10874(m, aoe, aoe)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x8:
	an9 = 0
	m.StepsLeft = b - 1
	Fn10874(m, an9, an9)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x9:
	an8 = 0
	m.StepsLeft = b - 1
	Fn10874(m, an8, an8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vB:
	ctN = int64(*(*int32)(unsafe.Add(a, uint32(jb)+8)))
	ctO = *(*int64)(unsafe.Add(a, uint32(jb)))
	bbp = ctN + ctO*1000000000
	an2 = B - -64 + gf<<3
	abi = *(*int64)(unsafe.Add(a, uint32(an2)))
	if uint64(bbp) < uint64(abi) {
		goto ya
	}
	Am = bbp
yb:
	if gf != 0 {
		goto yc
	}
	*(*int64)(unsafe.Add(a, uint32(B)+1088)) = Am
	an4 = *(*int32)(unsafe.Add(a, uint32(B)+2244))
	if an4 == 0 {
		goto x8
	}
	*(*int32)(unsafe.Add(a, uint32(B)+2244)) = an4 - 1
	ctP = *(*int64)(unsafe.Add(a, uint32(B)+64))
	abj = ctP
yd:
	bbq = 9223372036854775807
	An = Am - abj
	if uint64(bbq) <= uint64(An) {
		goto ye
	}
	bbr = An
yf:
	if 0 < An {
		goto yg
	}
	bbs = An
yh:
	if uint64(abj) < uint64(Am) {
		goto yi
	}
	abk = bbs
yj:
	an5 = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if an5 != 0 {
		goto yk
	}
yl:
	*(*int64)(unsafe.Add(a, uint32(an2))) = 0
	an7 = B + gf<<3
	ctR = *(*int64)(unsafe.Add(a, uint32(an7)+1104))
	*(*int64)(unsafe.Add(a, uint32(an7)+1104)) = ctR + abk
	m.G0 = jb + 16
	goto x6
ya:
	bvi = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+2308)) = uint8(bvi)
	Am = abi
	goto yb
yc:
	an3 = *(*int32)(unsafe.Add(a, uint32(B)+2244))
	if an3 == 0 {
		goto x9
	}
	*(*int32)(unsafe.Add(a, uint32(B)+2244)) = an3 - 1
	abj = abi
	goto yd
ye:
	bbr = bbq
	goto yf
yg:
	bbs = int64(-9223372036854775807 - 1)
	goto yh
yi:
	abk = bbr
	goto yj
yk:
	bvj = *(*int32)(unsafe.Add(a, uint32(B)+48))
	an6 = bvj + an5*2176 + gf<<3 - 2072
	ctQ = *(*int64)(unsafe.Add(a, uint32(an6)))
	*(*int64)(unsafe.Add(a, uint32(an6))) = ctQ + abk
	goto yl
aB:
	if ja != 0 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+3260)) = 0
	bA = c
	bB = aw
	bC = ak
	bD = af
	a1 = h
	bE = G
	bF = l
	bG = aK
	bH = aE
	bI = aF
	bJ = aL
	bK = aG
	bL = a4
	goto l
g3:
	m.StepsLeft = b - 1
	Fn10874(m, aof, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x7:
	HC = aob - 1
	*(*int32)(unsafe.Add(a, uint32(B)+2260)) = HC
	if HC == 0 {
		goto g4
	}
	HD = HC
ym:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bvo = *(*int32)(unsafe.Add(a, uint32(B)+2256))
	HE = int32(*(*uint8)(unsafe.Add(a, uint32(bvo+HD-1))))
	if uint32((HE-127)&255) < 2 {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(B)+2260)) = HD - 1
	if HE != 0 {
		goto yn
	}
	bbt = *(*int64)(unsafe.Add(a, uint32(B)+1088))
	m.StepsLeft = b - 1
	bvp = Fn914(m, 25349928, bN)
	a = m.M
	b = m.StepsLeft
	ctS = *(*int64)(unsafe.Add(a, uint32(B)+1096))
	bbu = 9223372036854775807
	ctT = int64(*(*int32)(unsafe.Add(a, uint32(bN)+8)))
	ctU = *(*int64)(unsafe.Add(a, uint32(bN)))
	bbv = ctT + ctU*1000000000
	Ao = bbv - bbt
	if uint64(bbu) <= uint64(Ao) {
		goto yo
	}
	bbw = Ao
yp:
	if 0 < Ao {
		goto yq
	}
	bbx = Ao
yr:
	if uint64(bbt) < uint64(bbv) {
		goto ys
	}
	bby = bbx
yt:
	*(*int64)(unsafe.Add(a, uint32(B)+1096)) = ctS + bby
	aoc = *(*int32)(unsafe.Add(a, uint32(B)+2244))
	if aoc == 0 {
		goto yu
	}
	bvs = *(*int32)(unsafe.Add(a, uint32(B)+2240))
	bvt = int32(*(*uint8)(unsafe.Add(a, uint32(bvs+aoc-1))))
	m.StepsLeft = b - 1
	bvu = Fn914(m, 25349928, bN)
	a = m.M
	b = m.StepsLeft
	ctX = int64(*(*int32)(unsafe.Add(a, uint32(bN)+8)))
	ctY = *(*int64)(unsafe.Add(a, uint32(bN)))
	abl = ctX + ctY*1000000000
	jc = *(*int32)(unsafe.Add(a, uint32(B)+2244))
	if bvt == 127 {
		goto yv
	}
	if jc == 0 {
		goto yw
	}
	bvv = *(*int32)(unsafe.Add(a, uint32(B)+2240))
	HF = int32(*(*uint8)(unsafe.Add(a, uint32(bvv+jc-1))))
	if 127 <= uint32(HF) {
		aof = HF
		goto g3
	}
	bbz = *(*int64)(unsafe.Add(a, uint32(B - -64 + HF<<3)))
	if uint64(bbz) <= uint64(abl) {
		goto yx
	}
	bvw = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+2308)) = uint8(bvw)
	rg = jc
	Ap = bbz
b7:
	bvx = *(*int32)(unsafe.Add(a, uint32(B)+2240))
	bvy = 0
	*(*uint8)(unsafe.Add(a, uint32(bvx+rg))) = uint8(bvy)
	*(*int64)(unsafe.Add(a, uint32(B)+64)) = Ap
	bvz = *(*int32)(unsafe.Add(a, uint32(B)+2244))
	*(*int32)(unsafe.Add(a, uint32(B)+2244)) = bvz + 1
yy:
	aod = *(*int32)(unsafe.Add(a, uint32(B)+2260))
	if aod != 0 {
		HD = aod
		goto ym
	}
g4:
	m.G0 = bN + 16
	goto aB
yn:
	m.StepsLeft = b - 1
	Fn3730(m, B, HE)
	a = m.M
	b = m.StepsLeft
	goto yy
yo:
	bbw = bbu
	goto yp
yq:
	bbx = int64(-9223372036854775807 - 1)
	goto yr
ys:
	bby = bbw
	goto yt
yu:
	m.StepsLeft = b - 1
	bvq = Fn914(m, 25349928, bN)
	a = m.M
	b = m.StepsLeft
	ctV = int64(*(*int32)(unsafe.Add(a, uint32(bN)+8)))
	ctW = *(*int64)(unsafe.Add(a, uint32(bN)))
	bvr = *(*int32)(unsafe.Add(a, uint32(B)+2244))
	rg = bvr
	Ap = ctV + ctW*1000000000
	goto b7
yv:
	rg = jc
	Ap = abl
	goto b7
yw:
	aof = 127
	goto g3
yx:
	rg = jc
	Ap = abl
	goto b7
g5:
	bvK = *(*int32)(unsafe.Add(a, uint32(HH)+1752))
	bvL = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e5)+4020)), base.Ui32(int32(1))))
	HI = HH
	ch = bvK
	HJ = aoq
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bvM = *(*int32)(unsafe.Add(a, uint32(ch)))
	HK = 0
	*(*uint8)(unsafe.Add(a, uint32(bvM)+84)) = uint8(HK)
	bvN = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*uint8)(unsafe.Add(a, uint32(bvN)+86)) = uint8(HK)
	bvO = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*uint8)(unsafe.Add(a, uint32(bvO)+87)) = uint8(HK)
	HL = *(*int32)(unsafe.Add(a, uint32(ch)))
	bvP = int32(*(*uint8)(unsafe.Add(a, uint32(HL)+8)))
	if bvP == 1 {
		goto yz
	}
	rk = HL
yA:
	aor = *(*int32)(unsafe.Add(a, uint32(rk)+60))
	je = aor
	aos = aor
yB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bvS = *(*int32)(unsafe.Add(a, uint32(rk)+64))
	if uint32(je) < uint32(aos+bvS<<2) {
		goto yC
	}
yD:
	HM = ch + 4
	aow = *(*int32)(unsafe.Add(a, uint32(HI)+1752))
	if uint32(aow) <= uint32(HM) {
		goto yE
	}
yF:
	HN = HJ + 4
	if HN == gh {
		goto bR
	}
	aox = *(*int32)(unsafe.Add(a, uint32(HN)))
	bv3 = *(*int32)(unsafe.Add(a, uint32(aox)+1756))
	if bv3 != 0 {
		aoB = HN
		HO = aox
		goto g7
	}
	aoy = HJ + 8
	if aoy == gh {
		goto bR
	}
	rl = aoy
yG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aoz = *(*int32)(unsafe.Add(a, uint32(rl)))
	bv4 = *(*int32)(unsafe.Add(a, uint32(aoz)+1756))
	if bv4 != 0 {
		aoB = rl
		HO = aoz
		goto g7
	}
	aoA = rl + 4
	if gh != aoA {
		rl = aoA
		goto yG
	}
	goto bR
gO:
	gh = aoi + HG
	if jd == gh {
		goto bQ
	}
	aom = *(*int32)(unsafe.Add(a, uint32(jd)))
	bvH = *(*int32)(unsafe.Add(a, uint32(aom)+1756))
	if bvH != 0 {
		HH = aom
		aoq = jd
		goto g5
	}
	aon = jd + 4
	if aon == gh {
		goto bQ
	}
	rj = aon
yH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aoo = *(*int32)(unsafe.Add(a, uint32(rj)))
	bvI = *(*int32)(unsafe.Add(a, uint32(aoo)+1756))
	if bvI != 0 {
		HH = aoo
		aoq = rj
		goto g5
	}
	aop = rj + 4
	if aop != gh {
		rj = aop
		goto yH
	}
	goto bQ
yz:
	bvQ = 1
	*(*uint8)(unsafe.Add(a, uint32(HL)+86)) = uint8(bvQ)
	bvR = *(*int32)(unsafe.Add(a, uint32(ch)))
	rk = bvR
	goto yA
yC:
	aot = *(*int32)(unsafe.Add(a, uint32(je)))
	bvT = *(*int32)(unsafe.Add(a, uint32(aot)+792))
	if bvT == 0 {
		goto yI
	}
yJ:
	bvW = *(*int32)(unsafe.Add(a, uint32(ch)))
	bvX = 1
	*(*uint8)(unsafe.Add(a, uint32(bvW)+86)) = uint8(bvX)
	bvY = *(*int32)(unsafe.Add(a, uint32(je)))
	bvZ = *(*int32)(unsafe.Add(a, uint32(bvY)+792))
	if bvZ == 0 {
		goto g8
	}
	bv0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	bv1 = 1
	*(*uint8)(unsafe.Add(a, uint32(bv0)+87)) = uint8(bv1)
g8:
	aou = je + 4
	aov = *(*int32)(unsafe.Add(a, uint32(rk)+60))
	if uint32(aov) <= uint32(aou) {
		je = aou
		aos = aov
		goto yB
	}
	goto yD
yI:
	bvU = *(*int32)(unsafe.Add(a, uint32(aot)+4))
	bvV = int32(*(*uint8)(unsafe.Add(a, uint32(bvU)+2316)))
	if bvV != 0 {
		goto g8
	}
	goto yJ
yE:
	bv2 = *(*int32)(unsafe.Add(a, uint32(HI)+1756))
	if uint32(HM) < uint32(aow+bv2<<2) {
		ch = HM
		goto g6
	}
	goto yF
g7:
	bv5 = *(*int32)(unsafe.Add(a, uint32(HO)+1752))
	HI = HO
	ch = bv5
	HJ = aoB
	goto g6
bS:
	bwn = m.G0
	jg = bwn - 16
	m.G0 = jg
	switch int32(-46) {
	case 0:
		goto yK
	case 1:
		gi = 128
		goto b8
	default:
	}
	aoO = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if aoO != 0 {
		goto yL
	}
	aoP = 127
yM:
	bwq = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	jh = bwq
yN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(jh) {
		goto yO
	}
	aoQ = jh << 4
	bwr = int32(*(*uint8)(unsafe.Add(a, uint32(aoQ)+uint32(_consts[61]))))
	if bwr == aoP {
		gi = jh
		goto b8
	}
	aoR = int32(*(*uint8)(unsafe.Add(a, uint32(aoQ)+uint32(_consts[62]))))
	if aoR != 127 {
		jh = aoR
		goto yN
	}
	m.StepsLeft = b - 1
	bws = Fn3719(m, 20)
	a = m.M
	b = m.StepsLeft
	aoS = 66
	aoT = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if aoT == 0 {
		HQ = aoS
		goto g9
	}
	bwt = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(bwt+aoT-1))))
	if base.B2i32(ji == 0)|base.B2i32(ji == 127) != 0 {
		HQ = aoS
		goto g9
	}
	if 127 <= uint32(ji) {
		goto yP
	}
	bwu = int32(*(*uint8)(unsafe.Add(a, uint32(ji<<4)+uint32(_consts[63]))))
	HQ = bwu
g9:
	m.StepsLeft = b - 1
	bwv = Fn3719(m, HQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(jg)+4)) = bwv
	*(*int32)(unsafe.Add(a, uint32(jg))) = bws
	m.StepsLeft = b - 1
	bww = Fn10873(m, 8451942, jg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bww
	base.Wasm_trap_unreachable()
	for {
	}
yQ:
	bwj = *(*int32)(unsafe.Add(a, uint32(c)+2400))
	bwk = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	bwl = 128
	*(*uint8)(unsafe.Add(a, uint32(bwj+bwk))) = uint8(bwl)
	bwm = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	*(*int32)(unsafe.Add(a, uint32(c)+2404)) = bwm + 1
	goto bS
yR:
	aoN = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if aoN != 0 {
		aoD = aoN
		goto vw
	}
	goto yQ
yS:
	aoM = 0
	m.StepsLeft = b - 1
	Fn10874(m, aoM, aoM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yT:
	aoL = 0
	m.StepsLeft = b - 1
	Fn10874(m, aoL, aoL)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vx:
	ctZ = int64(*(*int32)(unsafe.Add(a, uint32(jf)+8)))
	ct0 = *(*int64)(unsafe.Add(a, uint32(jf)))
	bbA = ctZ + ct0*1000000000
	aoF = e - -64 + e6<<3
	abm = *(*int64)(unsafe.Add(a, uint32(aoF)))
	if uint64(bbA) < uint64(abm) {
		goto yU
	}
	Aq = bbA
yV:
	if e6 != 0 {
		goto yW
	}
	*(*int64)(unsafe.Add(a, uint32(e)+1088)) = Aq
	aoH = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if aoH == 0 {
		goto yS
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = aoH - 1
	ct1 = *(*int64)(unsafe.Add(a, uint32(e)+64))
	abn = ct1
yX:
	bbB = 9223372036854775807
	Ar = Aq - abn
	if uint64(bbB) <= uint64(Ar) {
		goto yY
	}
	bbC = Ar
yZ:
	if 0 < Ar {
		goto y0
	}
	bbD = Ar
y1:
	if uint64(abn) < uint64(Aq) {
		goto y2
	}
	abo = bbD
y3:
	aoI = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if aoI != 0 {
		goto y4
	}
y5:
	*(*int64)(unsafe.Add(a, uint32(aoF))) = 0
	aoK = e + e6<<3
	ct3 = *(*int64)(unsafe.Add(a, uint32(aoK)+1104))
	*(*int64)(unsafe.Add(a, uint32(aoK)+1104)) = ct3 + abo
	m.G0 = jf + 16
	goto yR
yU:
	bwh = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(bwh)
	Aq = abm
	goto yV
yW:
	aoG = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if aoG == 0 {
		goto yT
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = aoG - 1
	abn = abm
	goto yX
yY:
	bbC = bbB
	goto yZ
y0:
	bbD = int64(-9223372036854775807 - 1)
	goto y1
y2:
	abo = bbC
	goto y3
y4:
	bwi = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aoJ = bwi + aoI*2176 + e6<<3 - 2072
	ct2 = *(*int64)(unsafe.Add(a, uint32(aoJ)))
	*(*int64)(unsafe.Add(a, uint32(aoJ))) = ct2 + abo
	goto y5
y6:
	bwx = m.G0
	dw = bwx - 16
	m.G0 = dw
	aoU = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if aoU == 0 {
		goto y7
	}
	bwA = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	bwB = int32(*(*uint8)(unsafe.Add(a, uint32(bwA+aoU-1))))
	m.StepsLeft = b - 1
	bwC = Fn914(m, 25349928, dw)
	a = m.M
	b = m.StepsLeft
	ct6 = int64(*(*int32)(unsafe.Add(a, uint32(dw)+8)))
	ct7 = *(*int64)(unsafe.Add(a, uint32(dw)))
	abp = ct6 + ct7*1000000000
	aoV = 127
	jj = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if bwB == aoV {
		goto y8
	}
	if jj == 0 {
		aoW = aoV
		goto ha
	}
	bwD = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	HR = int32(*(*uint8)(unsafe.Add(a, uint32(bwD+jj-1))))
	if 127 <= uint32(HR) {
		aoW = HR
		goto ha
	}
	bbE = *(*int64)(unsafe.Add(a, uint32(e - -64 + HR<<3)))
	if uint64(bbE) <= uint64(abp) {
		goto y9
	}
	bwE = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(bwE)
	rm = jj
	As = bbE
b9:
	bwF = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	*(*uint8)(unsafe.Add(a, uint32(bwF+rm))) = uint8(gi)
	bwG = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = bwG + 1
	if 127 <= uint32(gi) {
		goto za
	}
	*(*int64)(unsafe.Add(a, uint32(e+gi<<3)+64)) = As
	m.G0 = dw + 16
	bwH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[71]))))
	rn = h + 168
	bwI = m.G0
	ro = bwI - 16
	m.G0 = ro
	bwJ = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	aoX = Fn918(m, bwJ, 1, ro+8)
	a = m.M
	b = m.StepsLeft
	if aoX != 0 {
		goto zb
	}
	*(*int32)(unsafe.Add(a, uint32(rn)+12)) = 0
	bbF = *(*int64)(unsafe.Add(a, uint32(ro)+8))
	bbG = 1000000000
	bbH = base.I64_div_u_s(bbF, bbG)
	*(*int64)(unsafe.Add(a, uint32(rn))) = bbH
	ct8 = bbF - bbH*bbG
	*(*uint32)(unsafe.Add(a, uint32(rn)+8)) = uint32(ct8)
zc:
	m.G0 = ro + 16
	ct9 = int64(*(*int32)(unsafe.Add(a, uint32(h)+176)))
	cua = *(*int64)(unsafe.Add(a, uint32(h)+168))
	HS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(h)+172)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+168)) = HS
	bwL = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+176)) = uint8(bwL)
	bwM = *(*int32)(unsafe.Add(a, uint32(HS+776)))
	if bwM == 0 {
		goto hb
	}
	bwN = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if bwN&1 != 0 {
		goto hb
	}
	bwO = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	Fn6654(m, bwO, rn)
	a = m.M
	b = m.StepsLeft
hb:
	aoY = 1
	*(*int32)(unsafe.Add(a, uint32(h)+172)) = aoY
	*(*int32)(unsafe.Add(a, uint32(h)+168)) = HS
	aoZ = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+176)) = uint8(aoZ)
	m.StepsLeft = b - 1
	Fn6653(m, h+168)
	a = m.M
	b = m.StepsLeft
	bwP = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(aoY)))
	ao0 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ao1 = ao0 << (uint(aoZ) % 32)
	jk = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if ao0 == 0 {
		rp = jk
		goto hc
	}
	bwQ = *(*int32)(unsafe.Add(a, uint32(jk)))
	bwR = *(*int32)(unsafe.Add(a, uint32(bwQ)+12))
	if bwR != 0 {
		rp = jk
		goto hc
	}
	HT = ao1 - 4
	ao2 = jk
zd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if HT == 0 {
		goto hd
	}
	ao3 = 4
	HU = ao2 + ao3
	bwS = *(*int32)(unsafe.Add(a, uint32(HU)))
	bwT = *(*int32)(unsafe.Add(a, uint32(bwS)+12))
	if bwT == 0 {
		HT = HT - ao3
		ao2 = HU
		goto zd
	}
	rp = HU
hc:
	ao4 = ao1 + jk
	if rp == ao4 {
		goto hd
	}
	bbI = cua*1000000000 + ct9
	ao5 = 0
	ao6 = ao5
	dx = rp
	ao7 = ao5
ze:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HV = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if HV == 0 {
		goto ca
	}
	bwU = *(*int32)(unsafe.Add(a, uint32(c)+2384))
	bwV = int32(*(*uint8)(unsafe.Add(a, uint32(bwU+HV-1))))
	if bwV != 0 {
		goto ca
	}
	ao8 = HV
zf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bwW = *(*int32)(unsafe.Add(a, uint32(c)+2400))
	bwX = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	bwY = *(*int32)(unsafe.Add(a, uint32(c)+2384))
	ao9 = 1
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bwY+ao8-ao9))))
	*(*uint8)(unsafe.Add(a, uint32(bwW+bwX))) = uint8(e7)
	bwZ = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	*(*int32)(unsafe.Add(a, uint32(c)+2404)) = bwZ + ao9
	bw0 = m.G0
	jl = bw0 - 16
	m.G0 = jl
	m.StepsLeft = b - 1
	bw1 = Fn914(m, 25349928, jl)
	a = m.M
	b = m.StepsLeft
	if uint32(e7) < 127 {
		goto zg
	}
	m.StepsLeft = b - 1
	Fn10874(m, e7, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
yO:
	m.StepsLeft = b - 1
	Fn10874(m, jh, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	m.G0 = jg + 16
	goto y6
yK:
	gi = 127
	goto b8
yL:
	bwo = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	bwp = int32(*(*uint8)(unsafe.Add(a, uint32(bwo+aoO-1))))
	aoP = bwp
	goto yM
yP:
	m.StepsLeft = b - 1
	Fn10874(m, ji, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
za:
	m.StepsLeft = b - 1
	Fn10874(m, gi, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ha:
	m.StepsLeft = b - 1
	Fn10874(m, aoW, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y7:
	m.StepsLeft = b - 1
	bwy = Fn914(m, 25349928, dw)
	a = m.M
	b = m.StepsLeft
	ct4 = int64(*(*int32)(unsafe.Add(a, uint32(dw)+8)))
	ct5 = *(*int64)(unsafe.Add(a, uint32(dw)))
	bwz = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	rm = bwz
	As = ct4 + ct5*1000000000
	goto b9
y8:
	rm = jj
	As = abp
	goto b9
y9:
	rm = jj
	As = abp
	goto b9
zb:
	bwK = m.G1
	*(*int32)(unsafe.Add(a, uint32(bwK+40))) = aoX
	goto zc
he:
	bzh = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(int32(1))))
	bzi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))))
	if bzi == 0 {
		goto zh
	}
	if IK != 0 {
		goto zi
	}
zj:
	if IJ != 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+128)) = IJ
		bzm = *(*int32)(unsafe.Add(a, _consts[74]))
		aqz = h + 128
		bzn = m.G0
		aqA = 16
		IM = bzn - aqA
		m.G0 = IM
		*(*int32)(unsafe.Add(a, uint32(IM)+12)) = aqz
		m.StepsLeft = b - 1
		bzo = Fn1052(m, bzm, 8630644, aqz)
		a = m.M
		b = m.StepsLeft
		m.G0 = IM + aqA
	}
zh:
	IN = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if IN == 0 {
		goto cb
	}
	bzp = *(*int32)(unsafe.Add(a, uint32(c)+2384))
	bzq = int32(*(*uint8)(unsafe.Add(a, uint32(bzp+IN-1))))
	if bzq != 0 {
		goto cb
	}
	aqB = IN
zk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bzr = *(*int32)(unsafe.Add(a, uint32(c)+2400))
	bzs = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	bzt = *(*int32)(unsafe.Add(a, uint32(c)+2384))
	aqC = 1
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bzt+aqB-aqC))))
	*(*uint8)(unsafe.Add(a, uint32(bzr+bzs))) = uint8(e9)
	bzu = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	*(*int32)(unsafe.Add(a, uint32(c)+2404)) = bzu + aqC
	bzv = m.G0
	jx = bzv - 16
	m.G0 = jx
	m.StepsLeft = b - 1
	bzw = Fn914(m, 25349928, jx)
	a = m.M
	b = m.StepsLeft
	if uint32(e9) < 127 {
		goto zl
	}
	m.StepsLeft = b - 1
	Fn10874(m, e9, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hd:
	aqw = 0
	IJ = aqw
	IK = aqw
	goto he
ca:
	bw8 = m.G0
	jm = bw8 - 16
	m.G0 = jm
	switch int32(-53) {
	case 0:
		goto zm
	case 1:
		gj = 128
		goto cc
	default:
	}
	apj = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if apj != 0 {
		goto zn
	}
	apk = 127
zo:
	bxb = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	jn = bxb
zp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(jn) {
		goto zq
	}
	apl = jn << 4
	bxc = int32(*(*uint8)(unsafe.Add(a, uint32(apl)+uint32(_consts[61]))))
	if bxc == apk {
		gj = jn
		goto cc
	}
	apm = int32(*(*uint8)(unsafe.Add(a, uint32(apl)+uint32(_consts[62]))))
	if apm != 127 {
		jn = apm
		goto zp
	}
	m.StepsLeft = b - 1
	bxd = Fn3719(m, 13)
	a = m.M
	b = m.StepsLeft
	apn = 66
	apo = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if apo == 0 {
		HW = apn
		goto hf
	}
	bxe = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(bxe+apo-1))))
	if base.B2i32(jo == 0)|base.B2i32(jo == 127) != 0 {
		HW = apn
		goto hf
	}
	if 127 <= uint32(jo) {
		goto zr
	}
	bxf = int32(*(*uint8)(unsafe.Add(a, uint32(jo<<4)+uint32(_consts[63]))))
	HW = bxf
hf:
	m.StepsLeft = b - 1
	bxg = Fn3719(m, HW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(jm)+4)) = bxg
	*(*int32)(unsafe.Add(a, uint32(jm))) = bxd
	m.StepsLeft = b - 1
	bxh = Fn10873(m, 8451942, jm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bxh
	base.Wasm_trap_unreachable()
	for {
	}
zs:
	bw4 = *(*int32)(unsafe.Add(a, uint32(c)+2400))
	bw5 = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	bw6 = 128
	*(*uint8)(unsafe.Add(a, uint32(bw4+bw5))) = uint8(bw6)
	bw7 = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	*(*int32)(unsafe.Add(a, uint32(c)+2404)) = bw7 + 1
	goto ca
zt:
	api = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if api != 0 {
		ao8 = api
		goto zf
	}
	goto zs
zu:
	aph = 0
	m.StepsLeft = b - 1
	Fn10874(m, aph, aph)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
zv:
	apg = 0
	m.StepsLeft = b - 1
	Fn10874(m, apg, apg)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
zg:
	cub = int64(*(*int32)(unsafe.Add(a, uint32(jl)+8)))
	cuc = *(*int64)(unsafe.Add(a, uint32(jl)))
	bbJ = cub + cuc*1000000000
	apa = e - -64 + e7<<3
	abq = *(*int64)(unsafe.Add(a, uint32(apa)))
	if uint64(bbJ) < uint64(abq) {
		goto zw
	}
	At = bbJ
zx:
	if e7 != 0 {
		goto zy
	}
	*(*int64)(unsafe.Add(a, uint32(e)+1088)) = At
	apc = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if apc == 0 {
		goto zu
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = apc - 1
	cud = *(*int64)(unsafe.Add(a, uint32(e)+64))
	abr = cud
zz:
	bbK = 9223372036854775807
	Au = At - abr
	if uint64(bbK) <= uint64(Au) {
		goto zA
	}
	bbL = Au
zB:
	if 0 < Au {
		goto zC
	}
	bbM = Au
zD:
	if uint64(abr) < uint64(At) {
		goto zE
	}
	abs = bbM
zF:
	apd = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if apd != 0 {
		goto zG
	}
zH:
	*(*int64)(unsafe.Add(a, uint32(apa))) = 0
	apf = e + e7<<3
	cuf = *(*int64)(unsafe.Add(a, uint32(apf)+1104))
	*(*int64)(unsafe.Add(a, uint32(apf)+1104)) = cuf + abs
	m.G0 = jl + 16
	goto zt
zw:
	bw2 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(bw2)
	At = abq
	goto zx
zy:
	apb = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if apb == 0 {
		goto zv
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = apb - 1
	abr = abq
	goto zz
zA:
	bbL = bbK
	goto zB
zC:
	bbM = int64(-9223372036854775807 - 1)
	goto zD
zE:
	abs = bbL
	goto zF
zG:
	bw3 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ape = bw3 + apd*2176 + e7<<3 - 2072
	cue = *(*int64)(unsafe.Add(a, uint32(ape)))
	*(*int64)(unsafe.Add(a, uint32(ape))) = cue + abs
	goto zH
zI:
	bxi = m.G0
	dy = bxi - 16
	m.G0 = dy
	app = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if app == 0 {
		goto zJ
	}
	bxl = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	bxm = int32(*(*uint8)(unsafe.Add(a, uint32(bxl+app-1))))
	m.StepsLeft = b - 1
	bxn = Fn914(m, 25349928, dy)
	a = m.M
	b = m.StepsLeft
	cui = int64(*(*int32)(unsafe.Add(a, uint32(dy)+8)))
	cuj = *(*int64)(unsafe.Add(a, uint32(dy)))
	abt = cui + cuj*1000000000
	apq = 127
	jp = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if bxm == apq {
		goto zK
	}
	if jp == 0 {
		apr = apq
		goto hg
	}
	bxo = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	HX = int32(*(*uint8)(unsafe.Add(a, uint32(bxo+jp-1))))
	if 127 <= uint32(HX) {
		apr = HX
		goto hg
	}
	bbN = *(*int64)(unsafe.Add(a, uint32(e - -64 + HX<<3)))
	if uint64(bbN) <= uint64(abt) {
		goto zL
	}
	bxp = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(bxp)
	rq = jp
	Av = bbN
cd:
	bxq = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	*(*uint8)(unsafe.Add(a, uint32(bxq+rq))) = uint8(gj)
	bxr = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = bxr + 1
	if 127 <= uint32(gj) {
		goto zM
	}
	*(*int64)(unsafe.Add(a, uint32(e+gj<<3)+64)) = Av
	m.G0 = dy + 16
	bxs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3248)))
	if bxs != 0 {
		goto zN
	}
	goto e
zq:
	m.StepsLeft = b - 1
	Fn10874(m, jn, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	m.G0 = jm + 16
	goto zI
zm:
	gj = 127
	goto cc
zn:
	bw9 = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	bxa = int32(*(*uint8)(unsafe.Add(a, uint32(bw9+apj-1))))
	apk = bxa
	goto zo
zr:
	m.StepsLeft = b - 1
	Fn10874(m, jo, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
zM:
	m.StepsLeft = b - 1
	Fn10874(m, gj, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hg:
	m.StepsLeft = b - 1
	Fn10874(m, apr, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
zJ:
	m.StepsLeft = b - 1
	bxj = Fn914(m, 25349928, dy)
	a = m.M
	b = m.StepsLeft
	cug = int64(*(*int32)(unsafe.Add(a, uint32(dy)+8)))
	cuh = *(*int64)(unsafe.Add(a, uint32(dy)))
	bxk = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	rq = bxk
	Av = cug + cuh*1000000000
	goto cd
zK:
	rq = jp
	Av = abt
	goto cd
zL:
	rq = jp
	Av = abt
	goto cd
i:
	ry = *(*int32)(unsafe.Add(a, uint32(dx)))
	apN = *(*int32)(unsafe.Add(a, uint32(ry)+1688))
	if 2 <= uint32(apN) {
		goto zO
	}
zP:
	Ii = base.B2i32(1 < uint32(apN))
	apO = *(*int32)(unsafe.Add(a, uint32(ry)+1672))
	if 2 <= uint32(apO) {
		goto zQ
	}
	byI = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+170)) = uint8(byI)
	*(*uint8)(unsafe.Add(a, uint32(h)+169)) = uint8(Ii)
	byJ = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+168)) = uint8(byJ)
	byK = *(*int32)(unsafe.Add(a, uint32(dx)))
	byL = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn3841(m, byK, byL+840, h+168)
	a = m.M
	b = m.StepsLeft
t:
	rG = *(*int32)(unsafe.Add(a, uint32(dx)))
	ap7 = *(*int32)(unsafe.Add(a, uint32(rG)+1756))
	if ap7 == 0 {
		goto I
	}
	Iy = *(*int32)(unsafe.Add(a, uint32(rG)+1752))
	rH = Iy
zR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap8 = *(*int32)(unsafe.Add(a, uint32(rH)))
	byM = *(*int32)(unsafe.Add(a, uint32(ap8)+64))
	if byM == 0 {
		goto zS
	}
	ap9 = rH
	rI = ap8
zT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	byN = *(*int32)(unsafe.Add(a, uint32(rI)+60))
	IA = byN
zU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	byO = *(*int32)(unsafe.Add(a, uint32(IA)))
	byP = 0
	*(*uint8)(unsafe.Add(a, uint32(byO)+648)) = uint8(byP)
	IB = IA + 4
	aqa = *(*int32)(unsafe.Add(a, uint32(rI)+60))
	if uint32(IB) < uint32(aqa) {
		goto zV
	}
	byQ = *(*int32)(unsafe.Add(a, uint32(rI)+64))
	if uint32(IB) < uint32(aqa+byQ<<2) {
		IA = IB
		goto zU
	}
zV:
	IC = ap9 + 4
	ID = *(*int32)(unsafe.Add(a, uint32(rG)+1752))
	if uint32(IC) < uint32(ID) {
		goto I
	}
	byR = *(*int32)(unsafe.Add(a, uint32(rG)+1756))
	aqb = ID + byR<<2
	if uint32(aqb) <= uint32(IC) {
		goto I
	}
	rJ = IC
zW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aqc = *(*int32)(unsafe.Add(a, uint32(rJ)))
	byS = *(*int32)(unsafe.Add(a, uint32(aqc)+64))
	if byS != 0 {
		ap9 = rJ
		rI = aqc
		goto zT
	}
	IE = rJ + 4
	if uint32(IE) < uint32(ID) {
		goto I
	}
	if uint32(IE) < uint32(aqb) {
		rJ = IE
		goto zW
	}
I:
	aqd = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if aqd != 0 {
		goto zX
	}
	aqe = 127
zY:
	gq = aqe & 255
	byV = m.G0
	jv = byV - 16
	m.G0 = jv
	m.StepsLeft = b - 1
	byW = Fn914(m, 25349928, jv)
	a = m.M
	b = m.StepsLeft
	if uint32(gq) < 127 {
		goto zZ
	}
	m.StepsLeft = b - 1
	Fn10874(m, gq, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	apG = *(*int32)(unsafe.Add(a, uint32(ci)+1756))
	if apG == 0 {
		goto i
	}
	rv = js
z0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	apH = *(*int32)(unsafe.Add(a, uint32(rv)))
	byl = *(*int32)(unsafe.Add(a, uint32(apH)+64))
	if byl == 0 {
		goto z1
	}
	apI = rv
	rw = apH
z2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bym = *(*int32)(unsafe.Add(a, uint32(rw)+60))
	Id = bym
z3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	apJ = *(*int32)(unsafe.Add(a, uint32(Id)))
	byn = int32(*(*uint8)(unsafe.Add(a, uint32(apJ)+841)))
	if byn == 0 {
		goto z4
	}
z5:
	Ie = Id + 4
	apK = *(*int32)(unsafe.Add(a, uint32(rw)+60))
	if uint32(apK) <= uint32(Ie) {
		goto z6
	}
z7:
	If = apI + 4
	Ig = *(*int32)(unsafe.Add(a, uint32(ci)+1752))
	if uint32(If) < uint32(Ig) {
		goto i
	}
	byq = *(*int32)(unsafe.Add(a, uint32(ci)+1756))
	apL = Ig + byq<<2
	if uint32(apL) <= uint32(If) {
		goto i
	}
	rx = If
z8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	apM = *(*int32)(unsafe.Add(a, uint32(rx)))
	byr = *(*int32)(unsafe.Add(a, uint32(apM)+64))
	if byr != 0 {
		apI = rx
		rw = apM
		goto z2
	}
	Ih = rx + 4
	if uint32(Ih) < uint32(Ig) {
		goto i
	}
	if uint32(Ih) < uint32(apL) {
		rx = Ih
		goto z8
	}
	goto i
Y:
	byk = *(*int32)(unsafe.Add(a, uint32(ci)+1752))
	js = byk
	goto ce
zN:
	if 146800640 < uint32(bwH<<16+8388608) {
		goto i
	}
	bxt = *(*int32)(unsafe.Add(a, uint32(c)+3244))
	if 4294967293 < uint32(bxt-3) {
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(dx)))
	gk = *(*int32)(unsafe.Add(a, uint32(ci)+1752))
	aps = *(*int32)(unsafe.Add(a, uint32(ci)+1756))
	if aps == 0 {
		dB = gk
		goto u
	}
	rr = gk
z9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	apt = *(*int32)(unsafe.Add(a, uint32(rr)))
	bxu = *(*int32)(unsafe.Add(a, uint32(apt)+64))
	if bxu == 0 {
		goto Aa
	}
	apu = rr
	rs = apt
Ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bxv = *(*int32)(unsafe.Add(a, uint32(rs)+60))
	HZ = bxv
Ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rt = *(*int32)(unsafe.Add(a, uint32(HZ)))
	bxw = int32(*(*uint8)(unsafe.Add(a, uint32(rt)+841)))
	if bxw != 0 {
		goto cf
	}
	bxx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))))
	if bxx != 0 {
		goto Y
	}
	bxy = int32(*(*uint8)(unsafe.Add(a, uint32(rt)+41)))
	if bxy != 0 {
		goto Y
	}
	bxz = base.AtomicLoad32_8u(m, int32(25953000), int32(0))
	if bxz&1 != 0 {
		goto cg
	}
	bxA = 25953000
	H0 = 0
	bxB = m.G0
	gl = bxB - 32
	m.G0 = gl
	bxC = base.AtomicLoad32_8u(m, bxA, H0)
	if bxC == H0 {
		goto Ad
	}
	apw = H0
Ae:
	m.G0 = gl + 32
	if apw == 0 {
		goto cg
	}
	*(*int64)(unsafe.Add(a, _consts[57])) = 1000000000
	bxI = 25953000
	apx = 0
	bxJ = m.G0
	dz = bxJ - 48
	m.G0 = dz
	bxK = 1
	base.AtomicStore32_8(m, bxI, apx, bxK)
	m.StepsLeft = b - 1
	bxL = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bxL == apx {
		goto Af
	}
	*(*int32)(unsafe.Add(a, uint32(dz)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, dz+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	byc = *(*int32)(unsafe.Add(a, uint32(c)))
	byd = *(*int32)(unsafe.Add(a, uint32(byc)+68))
	apE = *(*int32)(unsafe.Add(a, uint32(byd)+132))
	if apE == 0 {
		goto i
	}
	jq = apE
Ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bye = int32(*(*uint8)(unsafe.Add(a, uint32(jq)+34)))
	if bye == 1 {
		goto Ah
	}
	apF = *(*int32)(unsafe.Add(a, uint32(jq)+8))
	if apF != 0 {
		jq = apF
		goto Ag
	}
	goto i
Aa:
	HY = rr + 4
	if uint32(HY) < uint32(gk) {
		dB = gk
		goto u
	}
	if uint32(HY) < uint32(gk+aps<<2) {
		rr = HY
		goto z9
	}
	dB = gk
	goto u
Ai:
	dB = e8
	goto u
Aj:
	H9 = apu + 4
	e8 = *(*int32)(unsafe.Add(a, uint32(ci)+1752))
	if uint32(H9) < uint32(e8) {
		dB = e8
		goto u
	}
	bya = *(*int32)(unsafe.Add(a, uint32(ci)+1756))
	apC = e8 + bya<<2
	if uint32(apC) <= uint32(H9) {
		dB = e8
		goto u
	}
	ru = H9
Ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	apD = *(*int32)(unsafe.Add(a, uint32(ru)))
	byb = *(*int32)(unsafe.Add(a, uint32(apD)+64))
	if byb != 0 {
		apu = ru
		rs = apD
		goto Ab
	}
	Ia = ru + 4
	if uint32(Ia) < uint32(e8) {
		dB = e8
		goto u
	}
	if uint32(Ia) < uint32(apC) {
		ru = Ia
		goto Ak
	}
	goto Ai
cf:
	H8 = HZ + 4
	apB = *(*int32)(unsafe.Add(a, uint32(rs)+60))
	if uint32(apB) <= uint32(H8) {
		goto Al
	}
Am:
	goto Aj
cg:
	abu = *(*int64)(unsafe.Add(a, uint32(rt)+944))
	if abu == 0 {
		goto ch
	}
	bbO = *(*int64)(unsafe.Add(a, _consts[57]))
	bbP = abu + bbO
	if base.B2i32(bbO < 0)&base.B2i32(uint64(abu) < uint64(bbP))|base.B2i32(uint64(bbP) <= uint64(bbI)) != 0 {
		goto ch
	}
	abv = *(*int64)(unsafe.Add(a, uint32(rt)+640))
	bxQ = base.AtomicLoad32_8u(m, int32(25953016), int32(0))
	if bxQ&1 != 0 {
		goto ci
	}
	bxR = 25953016
	H4 = 0
	bxS = m.G0
	gm = bxS - 32
	m.G0 = gm
	bxT = base.AtomicLoad32_8u(m, bxR, H4)
	if bxT == H4 {
		goto An
	}
	apz = H4
Ao:
	m.G0 = gm + 32
	if apz == 0 {
		goto ci
	}
	*(*int64)(unsafe.Add(a, _consts[77])) = 30000000000
	bxZ = 25953016
	apA = 0
	bx0 = m.G0
	dA = bx0 - 48
	m.G0 = dA
	bx1 = 1
	base.AtomicStore32_8(m, bxZ, apA, bx1)
	m.StepsLeft = b - 1
	bx2 = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bx2 == apA {
		goto Ap
	}
	*(*int32)(unsafe.Add(a, uint32(dA)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, dA+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Aq:
	*(*int32)(unsafe.Add(a, uint32(gl))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, gl)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ar:
	*(*int32)(unsafe.Add(a, uint32(gl)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, gl+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ad:
	m.StepsLeft = b - 1
	bxD = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bxD != 0 {
		goto Ar
	}
	H1 = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if H1&2 != 0 {
		goto As
	}
	H3 = H1
At:
	if H3 != 1 {
		goto Au
	}
Av:
	m.StepsLeft = b - 1
	bxH = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bxH != 0 {
		goto Aq
	}
	apw = base.B2i32(H3 != 1)
	goto Ae
As:
	apv = H1
Aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bxE = apv | 4
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(bxE)
	m.StepsLeft = b - 1
	bxF = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	H2 = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if H2&2 != 0 {
		apv = H2
		goto Aw
	}
	H3 = H2
	goto At
Au:
	bxG = 2
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(bxG)
	goto Av
Ax:
	*(*int32)(unsafe.Add(a, uint32(dz))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, dz)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ay:
	*(*int32)(unsafe.Add(a, uint32(dz)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, dz+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Af:
	bxM = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	bxN = 1
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(bxN)
	m.StepsLeft = b - 1
	bxO = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bxO != 0 {
		goto Ay
	}
	if bxM&4 != 0 {
		goto Az
	}
AA:
	m.G0 = dz + 48
	goto cg
Az:
	m.StepsLeft = b - 1
	bxP = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if bxP != 0 {
		goto Ax
	}
	goto AA
ch:
	bx8 = *(*int32)(unsafe.Add(a, uint32(c)+3256))
	if bx8 == 7 {
		goto Y
	}
	goto cf
ci:
	if abv == 0 {
		goto ch
	}
	bbQ = *(*int64)(unsafe.Add(a, _consts[77]))
	bbR = abv + bbQ
	if (base.B2i32(0 <= bbQ)|base.B2i32(uint64(bbR) <= uint64(abv)))&base.B2i32(uint64(bbI) < uint64(bbR)) != 0 {
		goto Y
	}
	bx7 = *(*int32)(unsafe.Add(a, uint32(c)+3256))
	if bx7 != 7 {
		goto cf
	}
	goto Y
AB:
	*(*int32)(unsafe.Add(a, uint32(gm))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, gm)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
AC:
	*(*int32)(unsafe.Add(a, uint32(gm)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, gm+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
An:
	m.StepsLeft = b - 1
	bxU = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bxU != 0 {
		goto AC
	}
	H5 = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if H5&2 != 0 {
		goto AD
	}
	H7 = H5
AE:
	if H7 != 1 {
		goto AF
	}
AG:
	m.StepsLeft = b - 1
	bxY = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bxY != 0 {
		goto AB
	}
	apz = base.B2i32(H7 != 1)
	goto Ao
AD:
	apy = H5
AH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bxV = apy | 4
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(bxV)
	m.StepsLeft = b - 1
	bxW = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	H6 = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if H6&2 != 0 {
		apy = H6
		goto AH
	}
	H7 = H6
	goto AE
AF:
	bxX = 2
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(bxX)
	goto AG
AI:
	*(*int32)(unsafe.Add(a, uint32(dA))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, dA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
AJ:
	*(*int32)(unsafe.Add(a, uint32(dA)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, dA+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ap:
	bx3 = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	bx4 = 1
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(bx4)
	m.StepsLeft = b - 1
	bx5 = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bx5 != 0 {
		goto AJ
	}
	if bx3&4 != 0 {
		goto AK
	}
AL:
	m.G0 = dA + 48
	goto ci
AK:
	m.StepsLeft = b - 1
	bx6 = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if bx6 != 0 {
		goto AI
	}
	goto AL
Al:
	bx9 = *(*int32)(unsafe.Add(a, uint32(rs)+64))
	if uint32(H8) < uint32(apB+bx9<<2) {
		HZ = H8
		goto Ac
	}
	goto Am
AM:
	Ib = jq
hh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = *(*int32)(unsafe.Add(a, uint32(Ib)+8))
	if jr == 0 {
		goto i
	}
	byh = int32(*(*uint8)(unsafe.Add(a, uint32(jr)+34)))
	if byh == 0 {
		Ib = jr
		goto hh
	}
	byi = *(*int32)(unsafe.Add(a, uint32(jr)+4))
	byj = *(*int32)(unsafe.Add(a, uint32(byi)))
	if ci != byj {
		Ib = jr
		goto hh
	}
	js = dB
	goto ce
Ah:
	byf = *(*int32)(unsafe.Add(a, uint32(jq)+4))
	byg = *(*int32)(unsafe.Add(a, uint32(byf)))
	if byg == ci {
		js = dB
		goto ce
	}
	goto AM
z1:
	Ic = rv + 4
	if uint32(Ic) < uint32(js) {
		goto i
	}
	if uint32(Ic) < uint32(js+apG<<2) {
		rv = Ic
		goto z0
	}
	goto i
z4:
	byo = 1
	*(*uint8)(unsafe.Add(a, uint32(apJ)+648)) = uint8(byo)
	goto z5
z6:
	byp = *(*int32)(unsafe.Add(a, uint32(rw)+64))
	if uint32(Ie) < uint32(apK+byp<<2) {
		Id = Ie
		goto z3
	}
	goto z7
zO:
	*(*int32)(unsafe.Add(a, uint32(ry)+1688)) = 0
	goto zP
zQ:
	apP = 0
	*(*int32)(unsafe.Add(a, uint32(ry)+1672)) = apP
	apQ = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+170)) = uint8(apQ)
	*(*uint8)(unsafe.Add(a, uint32(h)+169)) = uint8(Ii)
	*(*uint8)(unsafe.Add(a, uint32(h)+168)) = uint8(apQ)
	bys = *(*int32)(unsafe.Add(a, uint32(dx)))
	byt = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn3841(m, bys, byt+840, h+168)
	a = m.M
	b = m.StepsLeft
	rz = *(*int32)(unsafe.Add(a, uint32(dx)))
	apR = *(*int32)(unsafe.Add(a, uint32(rz)+1756))
	if apR == apP {
		goto t
	}
	Ij = *(*int32)(unsafe.Add(a, uint32(rz)+1752))
	rA = Ij
AN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	apS = *(*int32)(unsafe.Add(a, uint32(rA)))
	byu = *(*int32)(unsafe.Add(a, uint32(apS)+64))
	if byu == 0 {
		goto AO
	}
	apT = rA
	rB = apS
AP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	byv = *(*int32)(unsafe.Add(a, uint32(rB)+60))
	Il = byv
AQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	byw = *(*int32)(unsafe.Add(a, uint32(Il)))
	apU = byw + 848
	gn = *(*int32)(unsafe.Add(a, uint32(apU)+16))
	byx = int32(*(*uint8)(unsafe.Add(a, uint32(apU)+8)))
	if gn != 0 {
		goto AR
	}
	apV = 0
AS:
	Im = apV << 2
	In = gn + Im
	rC = In + Im
	if gn == 0 {
		goto AT
	}
	byy = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1 < uint32(byy) {
		rD = gn
		jt = In
		goto cj
	}
	gp = gn + 4
AU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Io = gp + Im
	if uint32(rC) <= uint32(Io) {
		rD = gp
		jt = Io
		goto cj
	}
	byz = *(*int32)(unsafe.Add(a, uint32(gp)))
	if uint32(byz) < 2 {
		gp = gp + 4
		goto AU
	}
	rD = gp
	jt = Io
cj:
	if jt != rC {
		goto AV
	}
AW:
	Iu = Il + 4
	ap4 = *(*int32)(unsafe.Add(a, uint32(rB)+60))
	if uint32(Iu) < uint32(ap4) {
		goto AX
	}
	byF = *(*int32)(unsafe.Add(a, uint32(rB)+64))
	if uint32(Iu) < uint32(ap4+byF<<2) {
		Il = Iu
		goto AQ
	}
AX:
	Iv = apT + 4
	Iw = *(*int32)(unsafe.Add(a, uint32(rz)+1752))
	if uint32(Iv) < uint32(Iw) {
		goto t
	}
	byG = *(*int32)(unsafe.Add(a, uint32(rz)+1756))
	ap5 = Iw + byG<<2
	if uint32(ap5) <= uint32(Iv) {
		goto t
	}
	rF = Iv
AY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap6 = *(*int32)(unsafe.Add(a, uint32(rF)))
	byH = *(*int32)(unsafe.Add(a, uint32(ap6)+64))
	if byH != 0 {
		apT = rF
		rB = ap6
		goto AP
	}
	Ix = rF + 4
	if uint32(Ix) < uint32(Iw) {
		goto t
	}
	if uint32(Ix) < uint32(ap5) {
		rF = Ix
		goto AY
	}
	goto t
AO:
	Ik = rA + 4
	if uint32(Ik) < uint32(Ij) {
		goto t
	}
	if uint32(Ik) < uint32(Ij+apR<<2) {
		rA = Ik
		goto AN
	}
	goto t
AR:
	apV = int32(1) << (uint(32-byx) % 32)
	goto AS
AT:
	rD = 0
	jt = In
	goto cj
AV:
	apW = rD
	Ip = jt
AZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)))
	byA = *(*int32)(unsafe.Add(a, uint32(Iq)+36))
	if byA == 0 {
		goto hi
	}
	byB = *(*int32)(unsafe.Add(a, uint32(Iq)+96))
	byC = *(*int32)(unsafe.Add(a, uint32(byB)+292))
	apX = *(*int32)(unsafe.Add(a, uint32(byC)+156))
	if apX == 0 {
		goto hi
	}
	Ir = 20
	apY = apX
A0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	byD = *(*int32)(unsafe.Add(a, uint32(Iq)+36))
	Is = byD + Ir
	apZ = Is - 16
	ap0 = *(*int32)(unsafe.Add(a, uint32(apZ)))
	if ap0&1 == 0 {
		goto hj
	}
	It = *(*int32)(unsafe.Add(a, uint32(Is)))
	if It&251658240 == 83886080 {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(apZ))) = ap0 & -4
	*(*int32)(unsafe.Add(a, uint32(Is))) = (It+16777216)&251658240 | It&-251658241
hj:
	ap1 = apY - 1
	if ap1 != 0 {
		Ir = Ir + 24
		apY = ap1
		goto A0
	}
hi:
	ap2 = 4
	ju = Ip + ap2
	rE = apW + ap2
A1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(rC) <= uint32(ju) {
		goto A2
	}
	ap3 = 4
	byE = *(*int32)(unsafe.Add(a, uint32(rE)))
	if uint32(byE) < 2 {
		ju = ju + ap3
		rE = rE + ap3
		goto A1
	}
A2:
	if ju != rC {
		apW = rE
		Ip = ju
		goto AZ
	}
	goto AW
zS:
	Iz = rH + 4
	if uint32(Iz) < uint32(Iy) {
		goto I
	}
	if uint32(Iz) < uint32(Iy+ap7<<2) {
		rH = Iz
		goto zR
	}
	goto I
zX:
	byT = *(*int32)(unsafe.Add(a, uint32(c)+2384))
	byU = int32(*(*uint8)(unsafe.Add(a, uint32(byT+aqd-1))))
	aqe = byU
	goto zY
A3:
	byZ = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if byZ != 0 {
		goto aC
	}
	aqn = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	if aqn == 0 {
		goto aC
	}
	by0 = *(*int32)(unsafe.Add(a, uint32(c)+2400))
	by1 = int32(*(*uint8)(unsafe.Add(a, uint32(by0+aqn-1))))
	if by1 != 128 {
		goto aC
	}
	by2 = m.G0
	bO = by2 - 16
	m.G0 = bO
	aqo = *(*int32)(unsafe.Add(a, uint32(e)+2260))
	if aqo != 0 {
		goto A4
	}
	aqr = 0
	m.StepsLeft = b - 1
	Fn10874(m, aqr, aqr)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A5:
	aqm = 0
	m.StepsLeft = b - 1
	Fn10874(m, aqm, aqm)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A6:
	aql = 0
	m.StepsLeft = b - 1
	Fn10874(m, aql, aql)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
zZ:
	cuk = int64(*(*int32)(unsafe.Add(a, uint32(jv)+8)))
	cul = *(*int64)(unsafe.Add(a, uint32(jv)))
	bbS = cuk + cul*1000000000
	aqf = e - -64 + gq<<3
	abw = *(*int64)(unsafe.Add(a, uint32(aqf)))
	if uint64(bbS) < uint64(abw) {
		goto A7
	}
	Aw = bbS
A8:
	if gq != 0 {
		goto A9
	}
	*(*int64)(unsafe.Add(a, uint32(e)+1088)) = Aw
	aqh = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if aqh == 0 {
		goto A5
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = aqh - 1
	cum = *(*int64)(unsafe.Add(a, uint32(e)+64))
	abx = cum
Ba:
	bbT = 9223372036854775807
	Ax = Aw - abx
	if uint64(bbT) <= uint64(Ax) {
		goto Bb
	}
	bbU = Ax
Bc:
	if 0 < Ax {
		goto Bd
	}
	bbV = Ax
Be:
	if uint64(abx) < uint64(Aw) {
		goto Bf
	}
	aby = bbV
Bg:
	aqi = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if aqi != 0 {
		goto Bh
	}
Bi:
	*(*int64)(unsafe.Add(a, uint32(aqf))) = 0
	aqk = e + gq<<3
	cuo = *(*int64)(unsafe.Add(a, uint32(aqk)+1104))
	*(*int64)(unsafe.Add(a, uint32(aqk)+1104)) = cuo + aby
	m.G0 = jv + 16
	goto A3
A7:
	byX = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(byX)
	Aw = abw
	goto A8
A9:
	aqg = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if aqg == 0 {
		goto A6
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = aqg - 1
	abx = abw
	goto Ba
Bb:
	bbU = bbT
	goto Bc
Bd:
	bbV = int64(-9223372036854775807 - 1)
	goto Be
Bf:
	aby = bbU
	goto Bg
Bh:
	byY = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aqj = byY + aqi*2176 + gq<<3 - 2072
	cun = *(*int64)(unsafe.Add(a, uint32(aqj)))
	*(*int64)(unsafe.Add(a, uint32(aqj))) = cun + aby
	goto Bi
aC:
	aqt = base.B2i32(1 < uint32(apO)) + ao6
	aqu = ao7 + Ii
	rL = dx + 4
Bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if rL == ao4 {
		IJ = aqt
		IK = aqu
		goto he
	}
	bzf = *(*int32)(unsafe.Add(a, uint32(rL)))
	aqv = rL + 4
	bzg = *(*int32)(unsafe.Add(a, uint32(bzf)+12))
	if bzg == 0 {
		rL = aqv
		goto Bj
	}
	ao6 = aqt
	dx = aqv - 4
	ao7 = aqu
	goto ze
hk:
	m.StepsLeft = b - 1
	Fn10874(m, aqs, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A4:
	IF = aqo - 1
	*(*int32)(unsafe.Add(a, uint32(e)+2260)) = IF
	if IF == 0 {
		goto hl
	}
	IG = IF
Bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by3 = *(*int32)(unsafe.Add(a, uint32(e)+2256))
	IH = int32(*(*uint8)(unsafe.Add(a, uint32(by3+IG-1))))
	if uint32((IH-127)&255) < 2 {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2260)) = IG - 1
	if IH != 0 {
		goto Bl
	}
	bbW = *(*int64)(unsafe.Add(a, uint32(e)+1088))
	m.StepsLeft = b - 1
	by4 = Fn914(m, 25349928, bO)
	a = m.M
	b = m.StepsLeft
	cup = *(*int64)(unsafe.Add(a, uint32(e)+1096))
	bbX = 9223372036854775807
	cuq = int64(*(*int32)(unsafe.Add(a, uint32(bO)+8)))
	cur = *(*int64)(unsafe.Add(a, uint32(bO)))
	bbY = cuq + cur*1000000000
	Ay = bbY - bbW
	if uint64(bbX) <= uint64(Ay) {
		goto Bm
	}
	bbZ = Ay
Bn:
	if 0 < Ay {
		goto Bo
	}
	bb0 = Ay
Bp:
	if uint64(bbW) < uint64(bbY) {
		goto Bq
	}
	bb1 = bb0
Br:
	*(*int64)(unsafe.Add(a, uint32(e)+1096)) = cup + bb1
	aqp = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if aqp == 0 {
		goto Bs
	}
	by7 = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	by8 = int32(*(*uint8)(unsafe.Add(a, uint32(by7+aqp-1))))
	m.StepsLeft = b - 1
	by9 = Fn914(m, 25349928, bO)
	a = m.M
	b = m.StepsLeft
	cuu = int64(*(*int32)(unsafe.Add(a, uint32(bO)+8)))
	cuv = *(*int64)(unsafe.Add(a, uint32(bO)))
	abz = cuu + cuv*1000000000
	jw = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if by8 == 127 {
		goto Bt
	}
	if jw == 0 {
		goto Bu
	}
	bza = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	II = int32(*(*uint8)(unsafe.Add(a, uint32(bza+jw-1))))
	if 127 <= uint32(II) {
		aqs = II
		goto hk
	}
	bb2 = *(*int64)(unsafe.Add(a, uint32(e - -64 + II<<3)))
	if uint64(bb2) <= uint64(abz) {
		goto Bv
	}
	bzb = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(bzb)
	rK = jw
	Az = bb2
ck:
	bzc = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	bzd = 0
	*(*uint8)(unsafe.Add(a, uint32(bzc+rK))) = uint8(bzd)
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = Az
	bze = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = bze + 1
Bw:
	aqq = *(*int32)(unsafe.Add(a, uint32(e)+2260))
	if aqq != 0 {
		IG = aqq
		goto Bk
	}
hl:
	m.G0 = bO + 16
	goto aC
Bl:
	m.StepsLeft = b - 1
	Fn3730(m, e, IH)
	a = m.M
	b = m.StepsLeft
	goto Bw
Bm:
	bbZ = bbX
	goto Bn
Bo:
	bb0 = int64(-9223372036854775807 - 1)
	goto Bp
Bq:
	bb1 = bbZ
	goto Br
Bs:
	m.StepsLeft = b - 1
	by5 = Fn914(m, 25349928, bO)
	a = m.M
	b = m.StepsLeft
	cus = int64(*(*int32)(unsafe.Add(a, uint32(bO)+8)))
	cut = *(*int64)(unsafe.Add(a, uint32(bO)))
	by6 = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	rK = by6
	Az = cus + cut*1000000000
	goto ck
Bt:
	rK = jw
	Az = abz
	goto ck
Bu:
	aqs = 127
	goto hk
Bv:
	rK = jw
	Az = abz
	goto ck
zi:
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = IK
	bzj = *(*int32)(unsafe.Add(a, _consts[74]))
	aqx = h + 144
	bzk = m.G0
	aqy = 16
	IL = bzk - aqy
	m.G0 = IL
	*(*int32)(unsafe.Add(a, uint32(IL)+12)) = aqx
	m.StepsLeft = b - 1
	bzl = Fn1052(m, bzj, 8630580, aqx)
	a = m.M
	b = m.StepsLeft
	m.G0 = IL + aqy
	goto zj
cb:
	bzD = m.G0
	jy = bzD - 16
	m.G0 = jy
	switch int32(-51) {
	case 0:
		goto Bx
	case 1:
		gr = 128
		goto cl
	default:
	}
	aqM = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if aqM != 0 {
		goto By
	}
	aqN = 127
Bz:
	bzG = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	jz = bzG
BA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(jz) {
		goto BB
	}
	aqO = jz << 4
	bzH = int32(*(*uint8)(unsafe.Add(a, uint32(aqO)+uint32(_consts[61]))))
	if bzH == aqN {
		gr = jz
		goto cl
	}
	aqP = int32(*(*uint8)(unsafe.Add(a, uint32(aqO)+uint32(_consts[62]))))
	if aqP != 127 {
		jz = aqP
		goto BA
	}
	m.StepsLeft = b - 1
	bzI = Fn3719(m, 15)
	a = m.M
	b = m.StepsLeft
	aqQ = 66
	aqR = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if aqR == 0 {
		IO = aqQ
		goto hm
	}
	bzJ = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(bzJ+aqR-1))))
	if base.B2i32(jA == 0)|base.B2i32(jA == 127) != 0 {
		IO = aqQ
		goto hm
	}
	if 127 <= uint32(jA) {
		goto BC
	}
	bzK = int32(*(*uint8)(unsafe.Add(a, uint32(jA<<4)+uint32(_consts[63]))))
	IO = bzK
hm:
	m.StepsLeft = b - 1
	bzL = Fn3719(m, IO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(jy)+4)) = bzL
	*(*int32)(unsafe.Add(a, uint32(jy))) = bzI
	m.StepsLeft = b - 1
	bzM = Fn10873(m, 8451942, jy)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bzM
	base.Wasm_trap_unreachable()
	for {
	}
BD:
	bzz = *(*int32)(unsafe.Add(a, uint32(c)+2400))
	bzA = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	bzB = 128
	*(*uint8)(unsafe.Add(a, uint32(bzz+bzA))) = uint8(bzB)
	bzC = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	*(*int32)(unsafe.Add(a, uint32(c)+2404)) = bzC + 1
	goto cb
BE:
	aqL = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if aqL != 0 {
		aqB = aqL
		goto zk
	}
	goto BD
BF:
	aqK = 0
	m.StepsLeft = b - 1
	Fn10874(m, aqK, aqK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
BG:
	aqJ = 0
	m.StepsLeft = b - 1
	Fn10874(m, aqJ, aqJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
zl:
	cuw = int64(*(*int32)(unsafe.Add(a, uint32(jx)+8)))
	cux = *(*int64)(unsafe.Add(a, uint32(jx)))
	bb3 = cuw + cux*1000000000
	aqD = e - -64 + e9<<3
	abA = *(*int64)(unsafe.Add(a, uint32(aqD)))
	if uint64(bb3) < uint64(abA) {
		goto BH
	}
	AA = bb3
BI:
	if e9 != 0 {
		goto BJ
	}
	*(*int64)(unsafe.Add(a, uint32(e)+1088)) = AA
	aqF = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if aqF == 0 {
		goto BF
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = aqF - 1
	cuy = *(*int64)(unsafe.Add(a, uint32(e)+64))
	abB = cuy
BK:
	bb4 = 9223372036854775807
	AB = AA - abB
	if uint64(bb4) <= uint64(AB) {
		goto BL
	}
	bb5 = AB
BM:
	if 0 < AB {
		goto BN
	}
	bb6 = AB
BO:
	if uint64(abB) < uint64(AA) {
		goto BP
	}
	abC = bb6
BQ:
	aqG = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if aqG != 0 {
		goto BR
	}
BS:
	*(*int64)(unsafe.Add(a, uint32(aqD))) = 0
	aqI = e + e9<<3
	cuA = *(*int64)(unsafe.Add(a, uint32(aqI)+1104))
	*(*int64)(unsafe.Add(a, uint32(aqI)+1104)) = cuA + abC
	m.G0 = jx + 16
	goto BE
BH:
	bzx = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(bzx)
	AA = abA
	goto BI
BJ:
	aqE = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if aqE == 0 {
		goto BG
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = aqE - 1
	abB = abA
	goto BK
BL:
	bb5 = bb4
	goto BM
BN:
	bb6 = int64(-9223372036854775807 - 1)
	goto BO
BP:
	abC = bb5
	goto BQ
BR:
	bzy = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aqH = bzy + aqG*2176 + e9<<3 - 2072
	cuz = *(*int64)(unsafe.Add(a, uint32(aqH)))
	*(*int64)(unsafe.Add(a, uint32(aqH))) = cuz + abC
	goto BS
BT:
	bzN = m.G0
	dC = bzN - 16
	m.G0 = dC
	aqS = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if aqS == 0 {
		goto BU
	}
	bzQ = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	bzR = int32(*(*uint8)(unsafe.Add(a, uint32(bzQ+aqS-1))))
	m.StepsLeft = b - 1
	bzS = Fn914(m, 25349928, dC)
	a = m.M
	b = m.StepsLeft
	cuD = int64(*(*int32)(unsafe.Add(a, uint32(dC)+8)))
	cuE = *(*int64)(unsafe.Add(a, uint32(dC)))
	abD = cuD + cuE*1000000000
	aqT = 127
	jB = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if bzR == aqT {
		goto BV
	}
	if jB == 0 {
		aqU = aqT
		goto hn
	}
	bzT = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	IP = int32(*(*uint8)(unsafe.Add(a, uint32(bzT+jB-1))))
	if 127 <= uint32(IP) {
		aqU = IP
		goto hn
	}
	bb7 = *(*int64)(unsafe.Add(a, uint32(e - -64 + IP<<3)))
	if uint64(bb7) <= uint64(abD) {
		goto BW
	}
	bzU = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(bzU)
	rM = jB
	AC = bb7
cm:
	bzV = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	*(*uint8)(unsafe.Add(a, uint32(bzV+rM))) = uint8(gr)
	bzW = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = bzW + 1
	if 127 <= uint32(gr) {
		goto BX
	}
	*(*int64)(unsafe.Add(a, uint32(e+gr<<3)+64)) = AC
	m.G0 = dC + 16
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	bzX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(fa)+4020)), base.Ui32(int32(1))))
	aqV = *(*int32)(unsafe.Add(a, uint32(fa)+944))
	aqW = aqV << 2
	jC = *(*int32)(unsafe.Add(a, uint32(fa)+940))
	if aqV == 0 {
		jD = jC
		goto ho
	}
	bzY = *(*int32)(unsafe.Add(a, uint32(jC)))
	bzZ = *(*int32)(unsafe.Add(a, uint32(bzY)+12))
	if bzZ != 0 {
		jD = jC
		goto ho
	}
	IQ = aqW - 4
	aqX = jC
BY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if IQ == 0 {
		goto cn
	}
	aqY = 4
	IR = aqX + aqY
	bz0 = *(*int32)(unsafe.Add(a, uint32(IR)))
	bz1 = *(*int32)(unsafe.Add(a, uint32(bz0)+12))
	if bz1 == 0 {
		IQ = IQ - aqY
		aqX = IR
		goto BY
	}
	jD = IR
ho:
	rN = aqW + jC
	if jD == rN {
		goto cn
	}
	bz2 = *(*int32)(unsafe.Add(a, uint32(jD)))
	rO = bz2
	IS = jD
BZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aqZ = *(*int32)(unsafe.Add(a, uint32(rO)+1756))
	if aqZ == 0 {
		goto hp
	}
	IT = *(*int32)(unsafe.Add(a, uint32(rO)+1752))
	rP = IT
B0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IU = *(*int32)(unsafe.Add(a, uint32(rP)))
	bz3 = *(*int32)(unsafe.Add(a, uint32(IU)+64))
	if bz3 != 0 {
		goto B1
	}
	IV = rP + 4
	if uint32(IV) < uint32(IT) {
		goto hp
	}
	if uint32(IV) < uint32(IT+aqZ<<2) {
		rP = IV
		goto B0
	}
hp:
	rQ = IS + 4
B2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if rQ == rN {
		goto cn
	}
	aq0 = *(*int32)(unsafe.Add(a, uint32(rQ)))
	aq1 = rQ + 4
	bz4 = *(*int32)(unsafe.Add(a, uint32(aq0)+12))
	if bz4 == 0 {
		rQ = aq1
		goto B2
	}
	rO = aq0
	IS = aq1 - 4
	goto BZ
BB:
	m.StepsLeft = b - 1
	Fn10874(m, jz, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	m.G0 = jy + 16
	goto BT
Bx:
	gr = 127
	goto cl
By:
	bzE = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	bzF = int32(*(*uint8)(unsafe.Add(a, uint32(bzE+aqM-1))))
	aqN = bzF
	goto Bz
BC:
	m.StepsLeft = b - 1
	Fn10874(m, jA, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
BX:
	m.StepsLeft = b - 1
	Fn10874(m, gr, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hn:
	m.StepsLeft = b - 1
	Fn10874(m, aqU, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
BU:
	m.StepsLeft = b - 1
	bzO = Fn914(m, 25349928, dC)
	a = m.M
	b = m.StepsLeft
	cuB = int64(*(*int32)(unsafe.Add(a, uint32(dC)+8)))
	cuC = *(*int64)(unsafe.Add(a, uint32(dC)))
	bzP = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	rM = bzP
	AC = cuB + cuC*1000000000
	goto cm
BV:
	rM = jB
	AC = abD
	goto cm
BW:
	rM = jB
	AC = abD
	goto cm
co:
	I7 = 1
	bAn = 4020
	bAo = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(fa)+4020)), base.Ui32(I7)))
	bAp = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(fa)+4020)), base.Ui32(I7)))
	bAq = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(I7)))
	aro = *(*int32)(unsafe.Add(a, uint32(c)+112))
	arp = aro << 2
	jE = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if aro == 0 {
		jF = jE
		goto hq
	}
	bAr = *(*int32)(unsafe.Add(a, uint32(jE)))
	bAs = *(*int32)(unsafe.Add(a, uint32(bAr)+12))
	if bAs != 0 {
		jF = jE
		goto hq
	}
	I8 = arp - 4
	arq = jE
B3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I8 == 0 {
		goto cp
	}
	arr = 4
	I9 = arq + arr
	bAt = *(*int32)(unsafe.Add(a, uint32(I9)))
	bAu = *(*int32)(unsafe.Add(a, uint32(bAt)+12))
	if bAu == 0 {
		I8 = I8 - arr
		arq = I9
		goto B3
	}
	jF = I9
hq:
	ars = arp + jE
	if jF == ars {
		goto cp
	}
	bAv = *(*int32)(unsafe.Add(a, uint32(jF)))
	fb = bAv
	gs = jF
B4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	art = *(*int32)(unsafe.Add(a, uint32(fb)+1888))
	*(*int32)(unsafe.Add(a, uint32(fb)+1888)) = 0
	if art != 0 {
		goto B5
	}
B6:
	aru = *(*int32)(unsafe.Add(a, uint32(fb)+1756))
	if aru == 0 {
		goto J
	}
	Ja = *(*int32)(unsafe.Add(a, uint32(fb)+1752))
	rY = Ja
B7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	arv = *(*int32)(unsafe.Add(a, uint32(rY)))
	bAw = *(*int32)(unsafe.Add(a, uint32(arv)+64))
	if bAw == 0 {
		goto B8
	}
	arw = rY
	rZ = arv
B9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bAx = *(*int32)(unsafe.Add(a, uint32(rZ)+60))
	Jc = bAx
Ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bAy = *(*int32)(unsafe.Add(a, uint32(Jc)))
	*(*int32)(unsafe.Add(a, uint32(bAy)+892)) = 0
	Jd = Jc + 4
	arx = *(*int32)(unsafe.Add(a, uint32(rZ)+60))
	if uint32(Jd) < uint32(arx) {
		goto Cb
	}
	bAz = *(*int32)(unsafe.Add(a, uint32(rZ)+64))
	if uint32(Jd) < uint32(arx+bAz<<2) {
		Jc = Jd
		goto Ca
	}
Cb:
	Je = arw + 4
	Jf = *(*int32)(unsafe.Add(a, uint32(fb)+1752))
	if uint32(Je) < uint32(Jf) {
		goto J
	}
	bAA = *(*int32)(unsafe.Add(a, uint32(fb)+1756))
	ary = Jf + bAA<<2
	if uint32(ary) <= uint32(Je) {
		goto J
	}
	r0 = Je
Cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	arz = *(*int32)(unsafe.Add(a, uint32(r0)))
	bAB = *(*int32)(unsafe.Add(a, uint32(arz)+64))
	if bAB != 0 {
		arw = r0
		rZ = arz
		goto B9
	}
	Jg = r0 + 4
	if uint32(Jg) < uint32(Jf) {
		goto J
	}
	if uint32(Jg) < uint32(ary) {
		r0 = Jg
		goto Cc
	}
J:
	r1 = *(*int32)(unsafe.Add(a, uint32(gs)))
	io = 0
	*(*int64)(unsafe.Add(a, uint32(r1)+1952)) = io
	*(*int64)(unsafe.Add(a, uint32(r1)+1944)) = io
	*(*int64)(unsafe.Add(a, uint32(r1)+1936)) = io
	*(*int64)(unsafe.Add(a, uint32(r1)+1928)) = io
	arA = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int64)(unsafe.Add(a, uint32(arA)+1968)) = io
	*(*int64)(unsafe.Add(a, uint32(arA)+1960)) = io
	dD = *(*int32)(unsafe.Add(a, uint32(gs)))
	arB = *(*int32)(unsafe.Add(a, uint32(dD)+1984))
	if arB != 0 {
		goto Cd
	}
	arD = 0
Ce:
	*(*int64)(unsafe.Add(a, uint32(dD)+1988)) = 0
	m.StepsLeft = b - 1
	Fn1062(m, arD)
	a = m.M
	b = m.StepsLeft
	arE = 0
	*(*int32)(unsafe.Add(a, uint32(dD)+1992)) = arE
	*(*int32)(unsafe.Add(a, uint32(dD)+1984)) = arE
	cuG = *(*int64)(unsafe.Add(a, uint32(dD)+1976))
	*(*int64)(unsafe.Add(a, uint32(dD)+1976)) = cuG&-256 + 286
	bAE = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = bAE + 2000
	bAF = *(*int32)(unsafe.Add(a, uint32(c)))
	arF = *(*int32)(unsafe.Add(a, uint32(gt)+288))
	arG = *(*int32)(unsafe.Add(a, uint32(gt)+292))
	if arG != 0 {
		goto Cf
	}
	Jk = arF
Cg:
	*(*int32)(unsafe.Add(a, uint32(gt)+292)) = 0
	if Jk != 4 {
		goto Ch
	}
Ci:
	r3 = gs + 4
Cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r3 == ars {
		goto cp
	}
	arO = *(*int32)(unsafe.Add(a, uint32(r3)))
	arP = r3 + 4
	bAN = *(*int32)(unsafe.Add(a, uint32(arO)+12))
	if bAN == 0 {
		r3 = arP
		goto Cj
	}
	fb = arO
	gs = arP - 4
	goto B4
cn:
	bAm = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(fa)+4020)), base.Ui32(int32(1))))
	goto co
B1:
	bz5 = *(*int32)(unsafe.Add(a, uint32(IU)+60))
	bz6 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(fa)+4020)), base.Ui32(int32(1))))
	rR = rO
	IW = IS
	aq2 = rP
	IX = IU
	rS = bz5
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(rS)))
	aq3 = 0
	*(*int32)(unsafe.Add(a, uint32(by)+892)) = aq3
	aq4 = *(*int32)(unsafe.Add(a, uint32(by)+896))
	*(*int32)(unsafe.Add(a, uint32(by)+896)) = aq3
	if aq4 != 0 {
		goto Ck
	}
Cl:
	pJ = 0
	*(*int64)(unsafe.Add(a, uint32(by)+932)) = pJ
	*(*int64)(unsafe.Add(a, uint32(by)+924)) = pJ
	*(*int64)(unsafe.Add(a, uint32(by)+916)) = pJ
	*(*int64)(unsafe.Add(a, uint32(by)+908)) = pJ
	*(*int64)(unsafe.Add(a, uint32(by)+900)) = pJ
	aq5 = *(*int32)(unsafe.Add(a, uint32(by)+232))
	if aq5 == 0 {
		goto hs
	}
	bz7 = int32(*(*uint8)(unsafe.Add(a, uint32(by)+224)))
	aq6 = int32(4) << (uint(32-bz7) % 32)
	if aq6 == 0 {
		goto hs
	}
	base.MemoryFill(m, aq5, int32(0), aq6)
hs:
	*(*int64)(unsafe.Add(a, uint32(by)+236)) = 0
	bP = by + 216
	aq7 = *(*int32)(unsafe.Add(a, uint32(bP)+20))
	if aq7 == 0 {
		goto Cm
	}
	ara = aq7 << 2
	if 12 <= uint32(ara) {
		goto Cn
	}
	IY = 4
Co:
	bAc = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	if bAc == 0 {
		goto cq
	}
	bAd = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+8)))
	if int32(uint32(IY)>>(uint(32-bAd)%32)) != 0 {
		goto cq
	}
	m.StepsLeft = b - 1
	bAe = Fn5600(m, bP, IY, 0)
	a = m.M
	b = m.StepsLeft
cq:
	IZ = rS + 4
	arc = *(*int32)(unsafe.Add(a, uint32(IX)+60))
	if uint32(arc) <= uint32(IZ) {
		goto Cp
	}
Cq:
	I0 = aq2 + 4
	I1 = *(*int32)(unsafe.Add(a, uint32(rR)+1752))
	if uint32(I0) < uint32(I1) {
		goto cr
	}
	bAg = *(*int32)(unsafe.Add(a, uint32(rR)+1756))
	ard = I1 + bAg<<2
	if uint32(ard) <= uint32(I0) {
		goto cr
	}
	rT = I0
Cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	are = *(*int32)(unsafe.Add(a, uint32(rT)))
	bAh = *(*int32)(unsafe.Add(a, uint32(are)+64))
	if bAh != 0 {
		arl = rR
		arm = IW
		arn = rT
		I6 = are
		goto ht
	}
	I2 = rT + 4
	if uint32(I2) < uint32(I1) {
		goto cr
	}
	if uint32(I2) < uint32(ard) {
		rT = I2
		goto Cr
	}
cr:
	rU = IW + 4
Cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if rU == rN {
		goto co
	}
	arf = *(*int32)(unsafe.Add(a, uint32(rU)))
	arg = rU + 4
	bAi = *(*int32)(unsafe.Add(a, uint32(arf)+12))
	if bAi == 0 {
		rU = arg
		goto Cs
	}
	rV = arf
	I3 = arg - 4
Ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	arh = *(*int32)(unsafe.Add(a, uint32(rV)+1756))
	if arh == 0 {
		goto hu
	}
	I4 = *(*int32)(unsafe.Add(a, uint32(rV)+1752))
	rW = I4
Cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ari = *(*int32)(unsafe.Add(a, uint32(rW)))
	bAj = *(*int32)(unsafe.Add(a, uint32(ari)+64))
	if bAj != 0 {
		arl = rV
		arm = I3
		arn = rW
		I6 = ari
		goto ht
	}
	I5 = rW + 4
	if uint32(I5) < uint32(I4) {
		goto hu
	}
	if uint32(I5) < uint32(I4+arh<<2) {
		rW = I5
		goto Cu
	}
hu:
	rX = I3 + 4
Cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if rX == rN {
		goto co
	}
	arj = *(*int32)(unsafe.Add(a, uint32(rX)))
	ark = rX + 4
	bAk = *(*int32)(unsafe.Add(a, uint32(arj)+12))
	if bAk == 0 {
		rX = ark
		goto Cv
	}
	rV = arj
	I3 = ark - 4
	goto Ct
Ck:
	m.StepsLeft = b - 1
	Fn1062(m, aq4)
	a = m.M
	b = m.StepsLeft
	goto Cl
Cm:
	aq8 = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	if aq8 != 0 {
		goto Cw
	}
Cx:
	aq9 = 0
	*(*int32)(unsafe.Add(a, uint32(bP)+24)) = aq9
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = aq9
	cuF = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = cuF&-256 + 286
	goto cq
Cw:
	bz8 = *(*int32)(unsafe.Add(a, uint32(bP)))
	bz9 = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+8)))
	bAa = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bz8)+48)), base.Ui32(int32(8)<<(uint(32-bz9)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, aq8)
	a = m.M
	b = m.StepsLeft
	goto Cx
Cn:
	arb = 1
	bAb = base.I32_div_u_s(ara|2, int32(3))
	IY = arb << (uint(0-base.I32_clz(bAb-arb)) % 32)
	goto Co
Cp:
	bAf = *(*int32)(unsafe.Add(a, uint32(IX)+64))
	if uint32(IZ) < uint32(arc+bAf<<2) {
		rS = IZ
		goto hr
	}
	goto Cq
ht:
	bAl = *(*int32)(unsafe.Add(a, uint32(I6)+60))
	rR = arl
	IW = arm
	aq2 = arn
	IX = I6
	rS = bAl
	goto hr
cp:
	bAO = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(int32(1))))
	bAP = *(*int32)(unsafe.Add(a, uint32(c)))
	fc = *(*int32)(unsafe.Add(a, uint32(bAP)+68))
	arQ = 25954296
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = arQ
	arR = h + 180
	*(*int32)(unsafe.Add(a, uint32(h)+168)) = arR
	*(*int64)(unsafe.Add(a, uint32(h)+172)) = 4294967296
	m.StepsLeft = b - 1
	arS = Fn1044(m, arQ)
	a = m.M
	b = m.StepsLeft
	if arS == 0 {
		goto Cy
	}
	h9 = arS
	goto F
B5:
	m.StepsLeft = b - 1
	Fn1062(m, art)
	a = m.M
	b = m.StepsLeft
	goto B6
B8:
	Jb = rY + 4
	if uint32(Jb) < uint32(Ja) {
		goto J
	}
	if uint32(Jb) < uint32(Ja+aru<<2) {
		rY = Jb
		goto B7
	}
	goto J
Cd:
	bAC = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+1976)))
	arC = int32(4) << (uint(32-bAC) % 32)
	if arC != 0 {
		goto Cz
	}
CA:
	bAD = *(*int32)(unsafe.Add(a, uint32(dD)+1984))
	arD = bAD
	goto Ce
Cz:
	base.MemoryFill(m, arB, int32(0), arC)
	goto CA
Cf:
	Jh = arF
	arH = arG << 2
CB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ji = *(*int32)(unsafe.Add(a, uint32(Jh)))
	bAG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Ji)))))
	if bAG&1 != 0 {
		goto CC
	}
	r2 = Ji
CD:
	arI = *(*int32)(unsafe.Add(a, uint32(r2)+12))
	if arI&3 != 1 {
		goto hv
	}
	Jj = arI & -4
	if Jj == 0 {
		goto hv
	}
	arJ = *(*int32)(unsafe.Add(a, uint32(Jj)+8))
	if arJ != 0 {
		goto CE
	}
CF:
	arK = r2 & -1048576
	bAI = *(*int32)(unsafe.Add(a, uint32(arK)))
	if bAI == 0 {
		goto CG
	}
CH:
	m.StepsLeft = b - 1
	Fn1062(m, Jj)
	a = m.M
	b = m.StepsLeft
hv:
	*(*int32)(unsafe.Add(a, uint32(r2)+12)) = 0
	arM = 4
	arN = arH - arM
	if arN != 0 {
		Jh = Jh + arM
		arH = arN
		goto CB
	}
	bAM = *(*int32)(unsafe.Add(a, uint32(gt)+288))
	Jk = bAM
	goto Cg
CC:
	bAH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Ji)))))
	r2 = bAH & -8
	goto CD
CE:
	m.StepsLeft = b - 1
	Fn1062(m, arJ)
	a = m.M
	b = m.StepsLeft
	goto CF
CG:
	arL = *(*int32)(unsafe.Add(a, uint32(arK)+32))
	bAJ = *(*int32)(unsafe.Add(a, uint32(bAF+840)+16))
	if bAJ == 5 {
		goto CI
	}
CJ:
	bAL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(arL)+48)), base.Ui32(int32(24))))
	goto CH
CI:
	bAK = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(arL)+56)), base.Ui32(int32(24))))
	goto CJ
Ch:
	m.StepsLeft = b - 1
	Fn1062(m, Jk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gt)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(gt)+288)) = 4
	goto Ci
hw:
	if ay1 == 2 {
		goto CK
	}
CL:
	az5 = *(*int32)(unsafe.Add(a, uint32(o)+2388))
	if az5 != 0 {
		goto CM
	}
	az6 = 127
CN:
	gP = az6 & 255
	bLA = m.G0
	kW = bLA - 16
	m.G0 = kW
	m.StepsLeft = b - 1
	bLB = Fn914(m, 25349928, kW)
	a = m.M
	b = m.StepsLeft
	if uint32(gP) < 127 {
		goto CO
	}
	m.StepsLeft = b - 1
	Fn10874(m, gP, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	bDC = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(int32(1))))
	auk = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if auk != 0 {
		goto CP
	}
	aul = 127
CQ:
	gC = aul & 255
	bDF = m.G0
	j1 = bDF - 16
	m.G0 = j1
	m.StepsLeft = b - 1
	bDG = Fn914(m, 25349928, j1)
	a = m.M
	b = m.StepsLeft
	if uint32(gC) < 127 {
		goto CR
	}
	m.StepsLeft = b - 1
	Fn10874(m, gC, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
CS:
	bDB = m.G1
	*(*int32)(unsafe.Add(a, uint32(bDB+40))) = asd
	goto k
Cy:
	gu = c + 3296
	fd = fc + 1044
	arT = 0
	r4 = *(*int32)(unsafe.Add(a, uint32(fd)+16))
	if r4 != 0 {
		goto CT
	}
	Jl = arT
CU:
	bAR = *(*int32)(unsafe.Add(a, uint32(fd)+20))
	if bAR != 0 {
		goto CV
	}
CW:
	bAT = *(*int32)(unsafe.Add(a, uint32(gu)+36))
	Jn = bAT + Jl
	*(*int32)(unsafe.Add(a, uint32(gu)+36)) = Jn
	bAU = *(*int32)(unsafe.Add(a, uint32(gu)+40))
	if uint32(bAU) < uint32(Jn) {
		goto CX
	}
CY:
	bAV = *(*int32)(unsafe.Add(a, uint32(fd)+36))
	*(*int32)(unsafe.Add(a, uint32(fd)+36)) = bAV - Jl
	cR = *(*int32)(unsafe.Add(a, uint32(h)+184))
	Jo = 0
	r6 = *(*int32)(unsafe.Add(a, uint32(cR)))
	ar0 = r6 & 128
	bAW = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	ar1 = r6 & 15
	if ar1 == Jo {
		Jq = Jo
		Jr = Jo
		goto ct
	}
	ar2 = m.G1
	r7 = ar2 + 52
	bAX = *(*int32)(unsafe.Add(a, uint32(r7)+20))
	ar3 = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if bAX != ar3&1073741823 {
		Jv = 63
		goto cu
	}
	if r6&3 != 1 {
		goto hx
	}
	ar4 = *(*int32)(unsafe.Add(a, uint32(cR)+20))
	if ar4 == 0 {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(cR)+20)) = ar4 - 1
	Jw = 0
CZ:
	if Jw != 0 {
		cA = Jw
		goto o
	}
	bA0 = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if bA0 != 0 {
		goto C0
	}
C1:
	*(*int32)(unsafe.Add(a, uint32(h)+172)) = 0
	asa = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if arR != asa {
		goto C2
	}
C3:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	fe = *(*int32)(unsafe.Add(a, uint32(fc)+112))
	asb = 25954296
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = asb
	asc = h + 180
	*(*int32)(unsafe.Add(a, uint32(h)+168)) = asc
	*(*int64)(unsafe.Add(a, uint32(h)+172)) = 4294967296
	m.StepsLeft = b - 1
	asd = Fn1044(m, asb)
	a = m.M
	b = m.StepsLeft
	if asd != 0 {
		goto CS
	}
	ase = 0
	r9 = *(*int32)(unsafe.Add(a, uint32(fe)+16))
	if r9 != 0 {
		goto C4
	}
	Jy = ase
C5:
	bA7 = *(*int32)(unsafe.Add(a, uint32(fe)+20))
	if bA7 != 0 {
		goto C6
	}
C7:
	bA9 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[18])))
	JA = bA9 + Jy
	*(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[18]))) = JA
	bBa = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[13])))
	if uint32(bBa) < uint32(JA) {
		goto C8
	}
C9:
	bBb = *(*int32)(unsafe.Add(a, uint32(fe)+36))
	*(*int32)(unsafe.Add(a, uint32(fe)+36)) = bBb - Jy
	cS = *(*int32)(unsafe.Add(a, uint32(h)+184))
	JB = 0
	sb = *(*int32)(unsafe.Add(a, uint32(cS)))
	ask = sb & 128
	bBc = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	asl = sb & 15
	if asl == JB {
		JD = JB
		JE = JB
		goto cv
	}
	asm = m.G1
	sc = asm + 52
	bBd = *(*int32)(unsafe.Add(a, uint32(sc)+20))
	asn = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if bBd != asn&1073741823 {
		JI = 63
		goto cw
	}
	if sb&3 != 1 {
		goto hy
	}
	aso = *(*int32)(unsafe.Add(a, uint32(cS)+20))
	if aso == 0 {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(cS)+20)) = aso - 1
	JJ = 0
Da:
	if JJ != 0 {
		cA = JJ
		goto o
	}
	bBg = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if bBg != 0 {
		goto Db
	}
Dc:
	*(*int32)(unsafe.Add(a, uint32(h)+172)) = 0
	asu = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if asc != asu {
		goto Dd
	}
De:
	ap = fc + 184
	bBm = *(*int32)(unsafe.Add(a, uint32(ap)+840))
	if bBm != 0 {
		goto hz
	}
	m.StepsLeft = b - 1
	Fn3109(m, ap)
	a = m.M
	b = m.StepsLeft
	asv = *(*int32)(unsafe.Add(a, uint32(ap)+280))
	asw = *(*int32)(unsafe.Add(a, uint32(ap)+284))
	if asw != 0 {
		goto Df
	}
	JM = asv
Dg:
	*(*int32)(unsafe.Add(a, uint32(ap)+284)) = 0
	asB = fc + 476
	if asB != JM {
		goto Dh
	}
Di:
	*(*int32)(unsafe.Add(a, uint32(ap)+424)) = 0
	asC = *(*int32)(unsafe.Add(a, uint32(ap)+420))
	asD = fc + 616
	if asC != asD {
		goto Dj
	}
Dk:
	asE = *(*int32)(unsafe.Add(a, uint32(ap)+560))
	asF = *(*int32)(unsafe.Add(a, uint32(ap)+564))
	if asF != 0 {
		goto Dl
	}
	JO = asE
Dm:
	*(*int32)(unsafe.Add(a, uint32(ap)+564)) = 0
	asK = fc + 756
	if asK != JO {
		goto Dn
	}
Do:
	*(*int32)(unsafe.Add(a, uint32(ap)+704)) = 0
	asL = *(*int32)(unsafe.Add(a, uint32(ap)+700))
	asM = fc + 896
	if asL == asM {
		goto hz
	}
	m.StepsLeft = b - 1
	Fn1062(m, asL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+708)) = 32
	*(*int32)(unsafe.Add(a, uint32(ap)+700)) = asM
hz:
	gv = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn3443(m, gv+7536)
	a = m.M
	b = m.StepsLeft
	jG = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[80])))
	if jG == 0 {
		goto hA
	}
	ff = *(*int32)(unsafe.Add(a, uint32(jG)+8))
	bBp = int32(*(*uint8)(unsafe.Add(a, uint32(jG))))
	if ff != 0 {
		goto Dp
	}
	sg = 0
Dq:
	JP = ff + sg<<2
	sh = JP + sg*12
	if ff == 0 {
		goto Dr
	}
	bBq = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1 < uint32(bBq) {
		jJ = JP
		si = ff
		goto cx
	}
	jH = ff + 4
	jI = sg<<2 + ff + 12
Ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(sh) <= uint32(jI) {
		jJ = jI
		si = jH
		goto cx
	}
	bBr = *(*int32)(unsafe.Add(a, uint32(jH)))
	if uint32(bBr) < 2 {
		jH = jH + 4
		jI = jI + 12
		goto Ds
	}
	jJ = jI
	si = jH
cx:
	if jJ == sh {
		gx = jG
		goto hB
	}
	asN = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[81])))
	if asN == 0 {
		gx = jG
		goto hB
	}
	gw = jJ
	cj = asN
	asO = si
Dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	asP = 0
	if cj == asP {
		sj = asP
		goto cy
	}
	bBs = *(*int32)(unsafe.Add(a, uint32(gw)))
	bBt = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if bBs != bBt {
		sj = cj
		goto cy
	}
	bBu = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	bBv = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	if bBu != bBv {
		sj = cj
		goto cy
	}
	bBw = *(*int32)(unsafe.Add(a, uint32(gw)+8))
	asQ = 0
	*(*int32)(unsafe.Add(a, uint32(gw)+8)) = asQ
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = asQ
	*(*int64)(unsafe.Add(a, uint32(cj))) = 0
	asR = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = bBw
	if asR != 0 {
		goto Du
	}
Dv:
	asS = 0
	*(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[81]))) = asS
	sj = asS
cy:
	jK = gw + 12
	sk = asO + 4
Dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(sh) <= uint32(jK) {
		goto Dx
	}
	bBx = *(*int32)(unsafe.Add(a, uint32(sk)))
	if uint32(bBx) < 2 {
		jK = jK + 12
		sk = sk + 4
		goto Dw
	}
Dx:
	if jK != sh {
		gw = jK
		cj = sj
		asO = sk
		goto Dt
	}
	bBy = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[80])))
	gx = bBy
hB:
	asT = 0
	*(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[80]))) = asT
	if gx == asT {
		goto hA
	}
	sl = *(*int32)(unsafe.Add(a, uint32(gx)+8))
	if sl != 0 {
		goto Dy
	}
Dz:
	m.StepsLeft = b - 1
	Fn1062(m, gx)
	a = m.M
	b = m.StepsLeft
hA:
	bBB = *(*int32)(unsafe.Add(a, uint32(c)+2612))
	if bBB == 0 {
		goto c
	}
	bBC = *(*int32)(unsafe.Add(a, uint32(c)+2608))
	sn = *(*int32)(unsafe.Add(a, uint32(bBC)))
	*(*int32)(unsafe.Add(a, uint32(sn)+76)) = 0
	asZ = *(*int32)(unsafe.Add(a, uint32(sn)+72))
	if asZ != 4 {
		goto DA
	}
DB:
	as0 = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if as0 != 0 {
		goto DC
	}
	as1 = 127
DD:
	gy = as1 & 255
	bBF = m.G0
	jL = bBF - 16
	m.G0 = jL
	m.StepsLeft = b - 1
	bBG = Fn914(m, 25349928, jL)
	a = m.M
	b = m.StepsLeft
	if uint32(gy) < 127 {
		goto DE
	}
	m.StepsLeft = b - 1
	Fn10874(m, gy, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
CT:
	r5 = r4
	arU = arT
DF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bAQ = *(*int32)(unsafe.Add(a, uint32(r5)+8))
	arV = bAQ + (arU - r5)
	arW = *(*int32)(unsafe.Add(a, uint32(r5)))
	if arW != 0 {
		r5 = arW
		arU = arV
		goto DF
	}
	Jl = arV
	goto CU
CV:
	Jm = *(*int32)(unsafe.Add(a, uint32(gu)+20))
	*(*int32)(unsafe.Add(a, uint32(fd)+16)) = 0
	if Jm != 0 {
		goto DG
	}
	arY = c + 3312
	arZ = *(*int32)(unsafe.Add(a, uint32(arY)))
	*(*int32)(unsafe.Add(a, uint32(arY))) = r4
	if arZ == 0 {
		goto cz
	}
	m.StepsLeft = b - 1
	Fn2133(m, arZ)
	a = m.M
	b = m.StepsLeft
cz:
	bAS = *(*int32)(unsafe.Add(a, uint32(fd)+20))
	*(*int32)(unsafe.Add(a, uint32(gu)+20)) = bAS
	*(*int32)(unsafe.Add(a, uint32(fd)+20)) = 0
	goto CW
DG:
	arX = *(*int32)(unsafe.Add(a, uint32(Jm)))
	*(*int32)(unsafe.Add(a, uint32(Jm))) = r4
	if arX == 0 {
		goto cz
	}
	m.StepsLeft = b - 1
	Fn2133(m, arX)
	a = m.M
	b = m.StepsLeft
	goto cz
CX:
	*(*int32)(unsafe.Add(a, uint32(gu)+40)) = Jn
	goto CY
cu:
	Jw = Jv
	goto CZ
ct:
	Js = cR + 4
DH:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Jt = *(*int32)(unsafe.Add(a, uint32(Js)))
	bAY = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(Js))), base.Ui32(Jt), base.Ui32(Jq)))
	if Jt != bAY {
		goto DH
	}
	Ju = 0
	if base.B2i32(ar1 == Ju)|base.B2i32(ar0 == Ju) == Ju {
		goto DI
	}
DJ:
	r8 = 0
	if base.B2i32(bAW == r8)&base.B2i32(r8 <= Jt) != 0 {
		Jv = r8
		goto cu
	}
	bAZ = base.AtomicNotify(m, Js, int32(0), int32(1))
	Jv = r8
	goto cu
hx:
	if ar0 != 0 {
		goto DK
	}
DL:
	ar5 = ar3 << 1 & (r6 << 29) >> 31 & 2147483647
	ar6 = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	Jp = *(*int32)(unsafe.Add(a, uint32(cR)+16))
	*(*int32)(unsafe.Add(a, uint32(ar6))) = Jp
	if Jp == ar2+124 {
		Jq = ar5
		Jr = r7
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(Jp-4))) = ar6
	Jq = ar5
	Jr = r7
	goto ct
DK:
	*(*int32)(unsafe.Add(a, uint32(r7)+80)) = cR + 16
	goto DL
DI:
	*(*int32)(unsafe.Add(a, uint32(Jr)+80)) = 0
	goto DJ
C0:
	ar7 = 0
	Jx = ar7
	ar8 = ar7
DM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA1 = *(*int32)(unsafe.Add(a, uint32(h)+168))
	bA2 = *(*int32)(unsafe.Add(a, uint32(bA1+Jx)))
	bA3 = *(*int32)(unsafe.Add(a, _consts[12]))
	bA4 = *(*int32)(unsafe.Add(a, uint32(bA3)+324))
	m.StepsLeft = b - 1
	m.T0[bA4].(func(*base.Module, int32))(m, bA2)
	a = m.M
	b = m.StepsLeft
	ar9 = ar8 + 1
	bA5 = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if uint32(ar9) < uint32(bA5) {
		Jx = Jx + 4
		ar8 = ar9
		goto DM
	}
	goto C1
C2:
	m.StepsLeft = b - 1
	Fn1062(m, asa)
	a = m.M
	b = m.StepsLeft
	goto C3
C4:
	sa = r9
	asf = ase
DN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA6 = *(*int32)(unsafe.Add(a, uint32(sa)+8))
	asg = bA6 + (asf - sa)
	ash = *(*int32)(unsafe.Add(a, uint32(sa)))
	if ash != 0 {
		sa = ash
		asf = asg
		goto DN
	}
	Jy = asg
	goto C5
C6:
	Jz = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(fe)+16)) = 0
	if Jz != 0 {
		goto DO
	}
	asj = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[83]))) = r9
	if asj == 0 {
		goto cA
	}
	m.StepsLeft = b - 1
	Fn2133(m, asj)
	a = m.M
	b = m.StepsLeft
cA:
	bA8 = *(*int32)(unsafe.Add(a, uint32(fe)+20))
	*(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[82]))) = bA8
	*(*int32)(unsafe.Add(a, uint32(fe)+20)) = 0
	goto C7
DO:
	asi = *(*int32)(unsafe.Add(a, uint32(Jz)))
	*(*int32)(unsafe.Add(a, uint32(Jz))) = r9
	if asi == 0 {
		goto cA
	}
	m.StepsLeft = b - 1
	Fn2133(m, asi)
	a = m.M
	b = m.StepsLeft
	goto cA
C8:
	*(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[13]))) = JA
	goto C9
cw:
	JJ = JI
	goto Da
cv:
	JF = cS + 4
DP:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JG = *(*int32)(unsafe.Add(a, uint32(JF)))
	bBe = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(JF))), base.Ui32(JG), base.Ui32(JD)))
	if JG != bBe {
		goto DP
	}
	JH = 0
	if base.B2i32(asl == JH)|base.B2i32(ask == JH) == JH {
		goto DQ
	}
DR:
	sd = 0
	if base.B2i32(bBc == sd)&base.B2i32(sd <= JG) != 0 {
		JI = sd
		goto cw
	}
	bBf = base.AtomicNotify(m, JF, int32(0), int32(1))
	JI = sd
	goto cw
hy:
	if ask != 0 {
		goto DS
	}
DT:
	asp = asn << 1 & (sb << 29) >> 31 & 2147483647
	asq = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	JC = *(*int32)(unsafe.Add(a, uint32(cS)+16))
	*(*int32)(unsafe.Add(a, uint32(asq))) = JC
	if JC == asm+124 {
		JD = asp
		JE = sc
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(JC-4))) = asq
	JD = asp
	JE = sc
	goto cv
DS:
	*(*int32)(unsafe.Add(a, uint32(sc)+80)) = cS + 16
	goto DT
DQ:
	*(*int32)(unsafe.Add(a, uint32(JE)+80)) = 0
	goto DR
Db:
	asr = 0
	JK = asr
	ass = asr
DU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bBh = *(*int32)(unsafe.Add(a, uint32(h)+168))
	bBi = *(*int32)(unsafe.Add(a, uint32(bBh+JK)))
	bBj = *(*int32)(unsafe.Add(a, _consts[12]))
	bBk = *(*int32)(unsafe.Add(a, uint32(bBj)+324))
	m.StepsLeft = b - 1
	m.T0[bBk].(func(*base.Module, int32))(m, bBi)
	a = m.M
	b = m.StepsLeft
	ast = ass + 1
	bBl = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if uint32(ast) < uint32(bBl) {
		JK = JK + 4
		ass = ast
		goto DU
	}
	goto Dc
Dd:
	m.StepsLeft = b - 1
	Fn1062(m, asu)
	a = m.M
	b = m.StepsLeft
	goto De
Df:
	JL = asv
	asx = asw << 2
DV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	se = *(*int32)(unsafe.Add(a, uint32(JL)))
	if se != 0 {
		goto DW
	}
DX:
	asz = 4
	asA = asx - asz
	if asA != 0 {
		JL = JL + asz
		asx = asA
		goto DV
	}
	bBn = *(*int32)(unsafe.Add(a, uint32(ap)+280))
	JM = bBn
	goto Dg
DW:
	asy = *(*int32)(unsafe.Add(a, uint32(se)))
	if asy != se+12 {
		goto DY
	}
DZ:
	m.StepsLeft = b - 1
	Fn1062(m, se)
	a = m.M
	b = m.StepsLeft
	goto DX
DY:
	m.StepsLeft = b - 1
	Fn1062(m, asy)
	a = m.M
	b = m.StepsLeft
	goto DZ
Dh:
	m.StepsLeft = b - 1
	Fn1062(m, JM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+288)) = 32
	*(*int32)(unsafe.Add(a, uint32(ap)+280)) = asB
	goto Di
Dj:
	m.StepsLeft = b - 1
	Fn1062(m, asC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+428)) = 32
	*(*int32)(unsafe.Add(a, uint32(ap)+420)) = asD
	goto Dk
Dl:
	JN = asE
	asG = asF << 2
D0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sf = *(*int32)(unsafe.Add(a, uint32(JN)))
	if sf != 0 {
		goto D1
	}
D2:
	asI = 4
	asJ = asG - asI
	if asJ != 0 {
		JN = JN + asI
		asG = asJ
		goto D0
	}
	bBo = *(*int32)(unsafe.Add(a, uint32(ap)+560))
	JO = bBo
	goto Dm
D1:
	asH = *(*int32)(unsafe.Add(a, uint32(sf)))
	if asH != sf+12 {
		goto D3
	}
D4:
	m.StepsLeft = b - 1
	Fn1062(m, sf)
	a = m.M
	b = m.StepsLeft
	goto D2
D3:
	m.StepsLeft = b - 1
	Fn1062(m, asH)
	a = m.M
	b = m.StepsLeft
	goto D4
Dn:
	m.StepsLeft = b - 1
	Fn1062(m, JO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+568)) = 32
	*(*int32)(unsafe.Add(a, uint32(ap)+560)) = asK
	goto Do
Dp:
	sg = int32(1) << (uint(32-bBp) % 32)
	goto Dq
Dr:
	jJ = JP
	si = 0
	goto cx
Du:
	m.StepsLeft = b - 1
	Fn1062(m, asR)
	a = m.M
	b = m.StepsLeft
	goto Dv
Dy:
	bBz = int32(*(*uint8)(unsafe.Add(a, uint32(gx))))
	asU = int32(1) << (uint(32-bBz) % 32)
	JQ = sl
	asV = asU
	sm = asU<<2 + sl + 8
D5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bBA = *(*int32)(unsafe.Add(a, uint32(JQ)))
	if uint32(bBA) < 2 {
		goto hC
	}
	asW = *(*int32)(unsafe.Add(a, uint32(sm)))
	asX = 0
	*(*int32)(unsafe.Add(a, uint32(sm))) = asX
	if asW == asX {
		goto hC
	}
	m.StepsLeft = b - 1
	Fn1062(m, asW)
	a = m.M
	b = m.StepsLeft
hC:
	asY = asV - 1
	if asY != 0 {
		JQ = JQ + 4
		asV = asY
		sm = sm + 12
		goto D5
	}
	m.StepsLeft = b - 1
	Fn1062(m, sl)
	a = m.M
	b = m.StepsLeft
	goto Dz
DA:
	m.StepsLeft = b - 1
	Fn1062(m, asZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(sn)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(sn)+72)) = 4
	goto DB
DC:
	bBD = *(*int32)(unsafe.Add(a, uint32(c)+2384))
	bBE = int32(*(*uint8)(unsafe.Add(a, uint32(bBD+as0-1))))
	as1 = bBE
	goto DD
D6:
	ata = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if ata == 0 {
		goto D7
	}
	ati = ata
D8:
	bBY = *(*int32)(unsafe.Add(a, uint32(c)+2384))
	bBZ = int32(*(*uint8)(unsafe.Add(a, uint32(bBY+ati-1))))
	sp = bBZ
cB:
	gz = sp & 255
	bB0 = m.G0
	jN = bB0 - 16
	m.G0 = jN
	m.StepsLeft = b - 1
	bB1 = Fn914(m, 25349928, jN)
	a = m.M
	b = m.StepsLeft
	if uint32(gz) < 127 {
		goto D9
	}
	m.StepsLeft = b - 1
	Fn10874(m, gz, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ea:
	as9 = 0
	m.StepsLeft = b - 1
	Fn10874(m, as9, as9)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Eb:
	as8 = 0
	m.StepsLeft = b - 1
	Fn10874(m, as8, as8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
DE:
	cuH = int64(*(*int32)(unsafe.Add(a, uint32(jL)+8)))
	cuI = *(*int64)(unsafe.Add(a, uint32(jL)))
	bb8 = cuH + cuI*1000000000
	as2 = e - -64 + gy<<3
	abE = *(*int64)(unsafe.Add(a, uint32(as2)))
	if uint64(bb8) < uint64(abE) {
		goto Ec
	}
	AD = bb8
Ed:
	if gy != 0 {
		goto Ee
	}
	*(*int64)(unsafe.Add(a, uint32(e)+1088)) = AD
	as4 = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if as4 == 0 {
		goto Ea
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = as4 - 1
	cuJ = *(*int64)(unsafe.Add(a, uint32(e)+64))
	abF = cuJ
Ef:
	bb9 = 9223372036854775807
	AE = AD - abF
	if uint64(bb9) <= uint64(AE) {
		goto Eg
	}
	bca = AE
Eh:
	if 0 < AE {
		goto Ei
	}
	bcb = AE
Ej:
	if uint64(abF) < uint64(AD) {
		goto Ek
	}
	abG = bcb
El:
	as5 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if as5 != 0 {
		goto Em
	}
En:
	*(*int64)(unsafe.Add(a, uint32(as2))) = 0
	as7 = e + gy<<3
	cuL = *(*int64)(unsafe.Add(a, uint32(as7)+1104))
	*(*int64)(unsafe.Add(a, uint32(as7)+1104)) = cuL + abG
	m.G0 = jL + 16
	goto D6
Ec:
	bBH = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(bBH)
	AD = abE
	goto Ed
Ee:
	as3 = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if as3 == 0 {
		goto Eb
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = as3 - 1
	abF = abE
	goto Ef
Eg:
	bca = bb9
	goto Eh
Ei:
	bcb = int64(-9223372036854775807 - 1)
	goto Ej
Ek:
	abG = bca
	goto El
Em:
	bBI = *(*int32)(unsafe.Add(a, uint32(e)+48))
	as6 = bBI + as5*2176 + gy<<3 - 2072
	cuK = *(*int64)(unsafe.Add(a, uint32(as6)))
	*(*int64)(unsafe.Add(a, uint32(as6))) = cuK + abG
	goto En
D7:
	JR = 127
	atb = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	if atb == 0 {
		sp = JR
		goto cB
	}
	bBJ = *(*int32)(unsafe.Add(a, uint32(c)+2400))
	bBK = int32(*(*uint8)(unsafe.Add(a, uint32(bBJ+atb-1))))
	if bBK != 128 {
		sp = JR
		goto cB
	}
	bBL = m.G0
	bQ = bBL - 16
	m.G0 = bQ
	atc = *(*int32)(unsafe.Add(a, uint32(e)+2260))
	if atc != 0 {
		goto Eo
	}
	atf = 0
	m.StepsLeft = b - 1
	Fn10874(m, atf, atf)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ep:
	ath = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if ath == 0 {
		sp = JR
		goto cB
	}
	ati = ath
	goto D8
hD:
	m.StepsLeft = b - 1
	Fn10874(m, atg, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Eo:
	JS = atc - 1
	*(*int32)(unsafe.Add(a, uint32(e)+2260)) = JS
	if JS == 0 {
		goto hE
	}
	JT = JS
Eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bBM = *(*int32)(unsafe.Add(a, uint32(e)+2256))
	JU = int32(*(*uint8)(unsafe.Add(a, uint32(bBM+JT-1))))
	if uint32((JU-127)&255) < 2 {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2260)) = JT - 1
	if JU != 0 {
		goto Er
	}
	bcc = *(*int64)(unsafe.Add(a, uint32(e)+1088))
	m.StepsLeft = b - 1
	bBN = Fn914(m, 25349928, bQ)
	a = m.M
	b = m.StepsLeft
	cuM = *(*int64)(unsafe.Add(a, uint32(e)+1096))
	bcd = 9223372036854775807
	cuN = int64(*(*int32)(unsafe.Add(a, uint32(bQ)+8)))
	cuO = *(*int64)(unsafe.Add(a, uint32(bQ)))
	bce = cuN + cuO*1000000000
	AF = bce - bcc
	if uint64(bcd) <= uint64(AF) {
		goto Es
	}
	bcf = AF
Et:
	if 0 < AF {
		goto Eu
	}
	bcg = AF
Ev:
	if uint64(bcc) < uint64(bce) {
		goto Ew
	}
	bch = bcg
Ex:
	*(*int64)(unsafe.Add(a, uint32(e)+1096)) = cuM + bch
	atd = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if atd == 0 {
		goto Ey
	}
	bBQ = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	bBR = int32(*(*uint8)(unsafe.Add(a, uint32(bBQ+atd-1))))
	m.StepsLeft = b - 1
	bBS = Fn914(m, 25349928, bQ)
	a = m.M
	b = m.StepsLeft
	cuR = int64(*(*int32)(unsafe.Add(a, uint32(bQ)+8)))
	cuS = *(*int64)(unsafe.Add(a, uint32(bQ)))
	abH = cuR + cuS*1000000000
	jM = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if bBR == 127 {
		goto Ez
	}
	if jM == 0 {
		goto EA
	}
	bBT = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	JV = int32(*(*uint8)(unsafe.Add(a, uint32(bBT+jM-1))))
	if 127 <= uint32(JV) {
		atg = JV
		goto hD
	}
	bci = *(*int64)(unsafe.Add(a, uint32(e - -64 + JV<<3)))
	if uint64(bci) <= uint64(abH) {
		goto EB
	}
	bBU = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(bBU)
	so = jM
	AG = bci
cC:
	bBV = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	bBW = 0
	*(*uint8)(unsafe.Add(a, uint32(bBV+so))) = uint8(bBW)
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = AG
	bBX = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = bBX + 1
EC:
	ate = *(*int32)(unsafe.Add(a, uint32(e)+2260))
	if ate != 0 {
		JT = ate
		goto Eq
	}
hE:
	m.G0 = bQ + 16
	goto Ep
Er:
	m.StepsLeft = b - 1
	Fn3730(m, e, JU)
	a = m.M
	b = m.StepsLeft
	goto EC
Es:
	bcf = bcd
	goto Et
Eu:
	bcg = int64(-9223372036854775807 - 1)
	goto Ev
Ew:
	bch = bcf
	goto Ex
Ey:
	m.StepsLeft = b - 1
	bBO = Fn914(m, 25349928, bQ)
	a = m.M
	b = m.StepsLeft
	cuP = int64(*(*int32)(unsafe.Add(a, uint32(bQ)+8)))
	cuQ = *(*int64)(unsafe.Add(a, uint32(bQ)))
	bBP = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	so = bBP
	AG = cuP + cuQ*1000000000
	goto cC
Ez:
	so = jM
	AG = abH
	goto cC
EA:
	atg = 127
	goto hD
EB:
	so = jM
	AG = abH
	goto cC
ED:
	bB4 = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if bB4 != 0 {
		goto aD
	}
	atr = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	if atr == 0 {
		goto aD
	}
	bB5 = *(*int32)(unsafe.Add(a, uint32(c)+2400))
	bB6 = int32(*(*uint8)(unsafe.Add(a, uint32(bB5+atr-1))))
	if bB6 != 128 {
		goto aD
	}
	bB7 = m.G0
	bR = bB7 - 16
	m.G0 = bR
	ats = *(*int32)(unsafe.Add(a, uint32(e)+2260))
	if ats != 0 {
		goto EE
	}
	atv = 0
	m.StepsLeft = b - 1
	Fn10874(m, atv, atv)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
EF:
	atq = 0
	m.StepsLeft = b - 1
	Fn10874(m, atq, atq)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
EG:
	atp = 0
	m.StepsLeft = b - 1
	Fn10874(m, atp, atp)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D9:
	cuT = int64(*(*int32)(unsafe.Add(a, uint32(jN)+8)))
	cuU = *(*int64)(unsafe.Add(a, uint32(jN)))
	bcj = cuT + cuU*1000000000
	atj = e - -64 + gz<<3
	abI = *(*int64)(unsafe.Add(a, uint32(atj)))
	if uint64(bcj) < uint64(abI) {
		goto EH
	}
	AH = bcj
EI:
	if gz != 0 {
		goto EJ
	}
	*(*int64)(unsafe.Add(a, uint32(e)+1088)) = AH
	atl = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if atl == 0 {
		goto EF
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = atl - 1
	cuV = *(*int64)(unsafe.Add(a, uint32(e)+64))
	abJ = cuV
EK:
	bck = 9223372036854775807
	AI = AH - abJ
	if uint64(bck) <= uint64(AI) {
		goto EL
	}
	bcl = AI
EM:
	if 0 < AI {
		goto EN
	}
	bcm = AI
EO:
	if uint64(abJ) < uint64(AH) {
		goto EP
	}
	abK = bcm
EQ:
	atm = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if atm != 0 {
		goto ER
	}
ES:
	*(*int64)(unsafe.Add(a, uint32(atj))) = 0
	ato = e + gz<<3
	cuX = *(*int64)(unsafe.Add(a, uint32(ato)+1104))
	*(*int64)(unsafe.Add(a, uint32(ato)+1104)) = cuX + abK
	m.G0 = jN + 16
	goto ED
EH:
	bB2 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(bB2)
	AH = abI
	goto EI
EJ:
	atk = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if atk == 0 {
		goto EG
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = atk - 1
	abJ = abI
	goto EK
EL:
	bcl = bck
	goto EM
EN:
	bcm = int64(-9223372036854775807 - 1)
	goto EO
EP:
	abK = bcl
	goto EQ
ER:
	bB3 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	atn = bB3 + atm*2176 + gz<<3 - 2072
	cuW = *(*int64)(unsafe.Add(a, uint32(atn)))
	*(*int64)(unsafe.Add(a, uint32(atn))) = cuW + abK
	goto ES
aD:
	bCk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3248)))
	if bCk == 0 {
		goto e
	}
	bCl = *(*int32)(unsafe.Add(a, uint32(c)+3244))
	m.StepsLeft = b - 1
	Fn3484(m, c, bCl, 11, 8)
	a = m.M
	b = m.StepsLeft
	cu5 = *(*int64)(unsafe.Add(a, uint32(c)+3200))
	*(*int64)(unsafe.Add(a, uint32(c)+3528)) = cu5
	J0 = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if J0 == 0 {
		goto cD
	}
	bCm = *(*int32)(unsafe.Add(a, uint32(c)+2384))
	bCn = int32(*(*uint8)(unsafe.Add(a, uint32(bCm+J0-1))))
	if bCn != 0 {
		goto cD
	}
	atx = J0
ET:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bCo = *(*int32)(unsafe.Add(a, uint32(c)+2400))
	bCp = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	bCq = *(*int32)(unsafe.Add(a, uint32(c)+2384))
	aty = 1
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bCq+atx-aty))))
	*(*uint8)(unsafe.Add(a, uint32(bCo+bCp))) = uint8(fg)
	bCr = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	*(*int32)(unsafe.Add(a, uint32(c)+2404)) = bCr + aty
	bCs = m.G0
	jP = bCs - 16
	m.G0 = jP
	m.StepsLeft = b - 1
	bCt = Fn914(m, 25349928, jP)
	a = m.M
	b = m.StepsLeft
	if uint32(fg) < 127 {
		goto EU
	}
	m.StepsLeft = b - 1
	Fn10874(m, fg, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
EV:
	goto aD
hF:
	m.StepsLeft = b - 1
	Fn10874(m, atw, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
EE:
	JW = ats - 1
	*(*int32)(unsafe.Add(a, uint32(e)+2260)) = JW
	if JW == 0 {
		goto hG
	}
	JX = JW
EW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB8 = *(*int32)(unsafe.Add(a, uint32(e)+2256))
	JY = int32(*(*uint8)(unsafe.Add(a, uint32(bB8+JX-1))))
	if uint32((JY-127)&255) < 2 {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2260)) = JX - 1
	if JY != 0 {
		goto EX
	}
	bcn = *(*int64)(unsafe.Add(a, uint32(e)+1088))
	m.StepsLeft = b - 1
	bB9 = Fn914(m, 25349928, bR)
	a = m.M
	b = m.StepsLeft
	cuY = *(*int64)(unsafe.Add(a, uint32(e)+1096))
	bco = 9223372036854775807
	cuZ = int64(*(*int32)(unsafe.Add(a, uint32(bR)+8)))
	cu0 = *(*int64)(unsafe.Add(a, uint32(bR)))
	bcp = cuZ + cu0*1000000000
	AJ = bcp - bcn
	if uint64(bco) <= uint64(AJ) {
		goto EY
	}
	bcq = AJ
EZ:
	if 0 < AJ {
		goto E0
	}
	bcr = AJ
E1:
	if uint64(bcn) < uint64(bcp) {
		goto E2
	}
	bcs = bcr
E3:
	*(*int64)(unsafe.Add(a, uint32(e)+1096)) = cuY + bcs
	att = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if att == 0 {
		goto E4
	}
	bCc = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	bCd = int32(*(*uint8)(unsafe.Add(a, uint32(bCc+att-1))))
	m.StepsLeft = b - 1
	bCe = Fn914(m, 25349928, bR)
	a = m.M
	b = m.StepsLeft
	cu3 = int64(*(*int32)(unsafe.Add(a, uint32(bR)+8)))
	cu4 = *(*int64)(unsafe.Add(a, uint32(bR)))
	abL = cu3 + cu4*1000000000
	jO = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if bCd == 127 {
		goto E5
	}
	if jO == 0 {
		goto E6
	}
	bCf = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	JZ = int32(*(*uint8)(unsafe.Add(a, uint32(bCf+jO-1))))
	if 127 <= uint32(JZ) {
		atw = JZ
		goto hF
	}
	bct = *(*int64)(unsafe.Add(a, uint32(e - -64 + JZ<<3)))
	if uint64(bct) <= uint64(abL) {
		goto E7
	}
	bCg = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(bCg)
	sq = jO
	AK = bct
cE:
	bCh = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	bCi = 0
	*(*uint8)(unsafe.Add(a, uint32(bCh+sq))) = uint8(bCi)
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = AK
	bCj = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = bCj + 1
E8:
	atu = *(*int32)(unsafe.Add(a, uint32(e)+2260))
	if atu != 0 {
		JX = atu
		goto EW
	}
hG:
	m.G0 = bR + 16
	goto EV
EX:
	m.StepsLeft = b - 1
	Fn3730(m, e, JY)
	a = m.M
	b = m.StepsLeft
	goto E8
EY:
	bcq = bco
	goto EZ
E0:
	bcr = int64(-9223372036854775807 - 1)
	goto E1
E2:
	bcs = bcq
	goto E3
E4:
	m.StepsLeft = b - 1
	bCa = Fn914(m, 25349928, bR)
	a = m.M
	b = m.StepsLeft
	cu1 = int64(*(*int32)(unsafe.Add(a, uint32(bR)+8)))
	cu2 = *(*int64)(unsafe.Add(a, uint32(bR)))
	bCb = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	sq = bCb
	AK = cu1 + cu2*1000000000
	goto cE
E5:
	sq = jO
	AK = abL
	goto cE
E6:
	atw = 127
	goto hF
E7:
	sq = jO
	AK = abL
	goto cE
cD:
	bCA = m.G0
	jQ = bCA - 16
	m.G0 = jQ
	switch int32(-46) {
	case 0:
		goto E9
	case 1:
		gA = 128
		goto cF
	default:
	}
	atI = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if atI != 0 {
		goto Fa
	}
	atJ = 127
Fb:
	bCD = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	jR = bCD
Fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(jR) {
		goto Fd
	}
	atK = jR << 4
	bCE = int32(*(*uint8)(unsafe.Add(a, uint32(atK)+uint32(_consts[61]))))
	if bCE == atJ {
		gA = jR
		goto cF
	}
	atL = int32(*(*uint8)(unsafe.Add(a, uint32(atK)+uint32(_consts[62]))))
	if atL != 127 {
		jR = atL
		goto Fc
	}
	m.StepsLeft = b - 1
	bCF = Fn3719(m, 20)
	a = m.M
	b = m.StepsLeft
	atM = 66
	atN = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if atN == 0 {
		J1 = atM
		goto hH
	}
	bCG = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(bCG+atN-1))))
	if base.B2i32(jS == 0)|base.B2i32(jS == 127) != 0 {
		J1 = atM
		goto hH
	}
	if 127 <= uint32(jS) {
		goto Fe
	}
	bCH = int32(*(*uint8)(unsafe.Add(a, uint32(jS<<4)+uint32(_consts[63]))))
	J1 = bCH
hH:
	m.StepsLeft = b - 1
	bCI = Fn3719(m, J1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(jQ)+4)) = bCI
	*(*int32)(unsafe.Add(a, uint32(jQ))) = bCF
	m.StepsLeft = b - 1
	bCJ = Fn10873(m, 8451942, jQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bCJ
	base.Wasm_trap_unreachable()
	for {
	}
Ff:
	bCw = *(*int32)(unsafe.Add(a, uint32(c)+2400))
	bCx = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	bCy = 128
	*(*uint8)(unsafe.Add(a, uint32(bCw+bCx))) = uint8(bCy)
	bCz = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	*(*int32)(unsafe.Add(a, uint32(c)+2404)) = bCz + 1
	goto cD
Fg:
	atH = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if atH != 0 {
		atx = atH
		goto ET
	}
	goto Ff
Fh:
	atG = 0
	m.StepsLeft = b - 1
	Fn10874(m, atG, atG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Fi:
	atF = 0
	m.StepsLeft = b - 1
	Fn10874(m, atF, atF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
EU:
	cu6 = int64(*(*int32)(unsafe.Add(a, uint32(jP)+8)))
	cu7 = *(*int64)(unsafe.Add(a, uint32(jP)))
	bcu = cu6 + cu7*1000000000
	atz = e - -64 + fg<<3
	abM = *(*int64)(unsafe.Add(a, uint32(atz)))
	if uint64(bcu) < uint64(abM) {
		goto Fj
	}
	AL = bcu
Fk:
	if fg != 0 {
		goto Fl
	}
	*(*int64)(unsafe.Add(a, uint32(e)+1088)) = AL
	atB = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if atB == 0 {
		goto Fh
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = atB - 1
	cu8 = *(*int64)(unsafe.Add(a, uint32(e)+64))
	abN = cu8
Fm:
	bcv = 9223372036854775807
	AM = AL - abN
	if uint64(bcv) <= uint64(AM) {
		goto Fn
	}
	bcw = AM
Fo:
	if 0 < AM {
		goto Fp
	}
	bcx = AM
Fq:
	if uint64(abN) < uint64(AL) {
		goto Fr
	}
	abO = bcx
Fs:
	atC = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if atC != 0 {
		goto Ft
	}
Fu:
	*(*int64)(unsafe.Add(a, uint32(atz))) = 0
	atE = e + fg<<3
	cva = *(*int64)(unsafe.Add(a, uint32(atE)+1104))
	*(*int64)(unsafe.Add(a, uint32(atE)+1104)) = cva + abO
	m.G0 = jP + 16
	goto Fg
Fj:
	bCu = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(bCu)
	AL = abM
	goto Fk
Fl:
	atA = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if atA == 0 {
		goto Fi
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = atA - 1
	abN = abM
	goto Fm
Fn:
	bcw = bcv
	goto Fo
Fp:
	bcx = int64(-9223372036854775807 - 1)
	goto Fq
Fr:
	abO = bcw
	goto Fs
Ft:
	bCv = *(*int32)(unsafe.Add(a, uint32(e)+48))
	atD = bCv + atC*2176 + fg<<3 - 2072
	cu9 = *(*int64)(unsafe.Add(a, uint32(atD)))
	*(*int64)(unsafe.Add(a, uint32(atD))) = cu9 + abO
	goto Fu
Fv:
	bCK = m.G0
	dF = bCK - 16
	m.G0 = dF
	atO = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if atO == 0 {
		goto Fw
	}
	bCN = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	bCO = int32(*(*uint8)(unsafe.Add(a, uint32(bCN+atO-1))))
	m.StepsLeft = b - 1
	bCP = Fn914(m, 25349928, dF)
	a = m.M
	b = m.StepsLeft
	cvd = int64(*(*int32)(unsafe.Add(a, uint32(dF)+8)))
	cve = *(*int64)(unsafe.Add(a, uint32(dF)))
	abP = cvd + cve*1000000000
	atP = 127
	jT = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if bCO == atP {
		goto Fx
	}
	if jT == 0 {
		atQ = atP
		goto hI
	}
	bCQ = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	J2 = int32(*(*uint8)(unsafe.Add(a, uint32(bCQ+jT-1))))
	if 127 <= uint32(J2) {
		atQ = J2
		goto hI
	}
	bcy = *(*int64)(unsafe.Add(a, uint32(e - -64 + J2<<3)))
	if uint64(bcy) <= uint64(abP) {
		goto Fy
	}
	bCR = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(bCR)
	sr = jT
	AN = bcy
cG:
	bCS = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	*(*uint8)(unsafe.Add(a, uint32(bCS+sr))) = uint8(gA)
	bCT = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = bCT + 1
	if 127 <= uint32(gA) {
		goto Fz
	}
	*(*int64)(unsafe.Add(a, uint32(e+gA<<3)+64)) = AN
	m.G0 = dF + 16
	bCU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3248)))
	if bCU == 0 {
		goto e
	}
	atR = *(*int32)(unsafe.Add(a, uint32(c)+3244))
	if atR != 1 {
		o = c
		dN = aw
		dO = ak
		dP = af
		ay1 = atR
		an = h
		dQ = G
		z = e
		dR = l
		dS = aK
		dT = a7
		ay2 = gg
		dU = aE
		dV = be
		ay3 = rh
		dW = bM
		dX = aF
		dY = aL
		dZ = aG
		d0 = a4
		goto hw
	}
	J3 = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if J3 == 0 {
		goto cH
	}
	bCV = *(*int32)(unsafe.Add(a, uint32(c)+2384))
	bCW = int32(*(*uint8)(unsafe.Add(a, uint32(bCV+J3-1))))
	if bCW != 0 {
		goto cH
	}
	atS = J3
FA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bCX = *(*int32)(unsafe.Add(a, uint32(c)+2400))
	bCY = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	bCZ = *(*int32)(unsafe.Add(a, uint32(c)+2384))
	atT = 1
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(bCZ+atS-atT))))
	*(*uint8)(unsafe.Add(a, uint32(bCX+bCY))) = uint8(fh)
	bC0 = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	*(*int32)(unsafe.Add(a, uint32(c)+2404)) = bC0 + atT
	bC1 = m.G0
	jU = bC1 - 16
	m.G0 = jU
	m.StepsLeft = b - 1
	bC2 = Fn914(m, 25349928, jU)
	a = m.M
	b = m.StepsLeft
	if uint32(fh) < 127 {
		goto FB
	}
	m.StepsLeft = b - 1
	Fn10874(m, fh, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Fd:
	m.StepsLeft = b - 1
	Fn10874(m, jR, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	m.G0 = jQ + 16
	goto Fv
E9:
	gA = 127
	goto cF
Fa:
	bCB = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	bCC = int32(*(*uint8)(unsafe.Add(a, uint32(bCB+atI-1))))
	atJ = bCC
	goto Fb
Fe:
	m.StepsLeft = b - 1
	Fn10874(m, jS, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Fz:
	m.StepsLeft = b - 1
	Fn10874(m, gA, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hI:
	m.StepsLeft = b - 1
	Fn10874(m, atQ, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Fw:
	m.StepsLeft = b - 1
	bCL = Fn914(m, 25349928, dF)
	a = m.M
	b = m.StepsLeft
	cvb = int64(*(*int32)(unsafe.Add(a, uint32(dF)+8)))
	cvc = *(*int64)(unsafe.Add(a, uint32(dF)))
	bCM = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	sr = bCM
	AN = cvb + cvc*1000000000
	goto cG
Fx:
	sr = jT
	AN = abP
	goto cG
Fy:
	sr = jT
	AN = abP
	goto cG
cH:
	bC9 = m.G0
	jV = bC9 - 16
	m.G0 = jV
	switch int32(-52) {
	case 0:
		goto FC
	case 1:
		gB = 128
		goto cI
	default:
	}
	at3 = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if at3 != 0 {
		goto FD
	}
	at4 = 127
FE:
	bDc = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	jW = bDc
FF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(jW) {
		goto FG
	}
	at5 = jW << 4
	bDd = int32(*(*uint8)(unsafe.Add(a, uint32(at5)+uint32(_consts[61]))))
	if bDd == at4 {
		gB = jW
		goto cI
	}
	at6 = int32(*(*uint8)(unsafe.Add(a, uint32(at5)+uint32(_consts[62]))))
	if at6 != 127 {
		jW = at6
		goto FF
	}
	m.StepsLeft = b - 1
	bDe = Fn3719(m, 14)
	a = m.M
	b = m.StepsLeft
	at7 = 66
	at8 = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if at8 == 0 {
		J4 = at7
		goto hJ
	}
	bDf = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(bDf+at8-1))))
	if base.B2i32(jX == 0)|base.B2i32(jX == 127) != 0 {
		J4 = at7
		goto hJ
	}
	if 127 <= uint32(jX) {
		goto FH
	}
	bDg = int32(*(*uint8)(unsafe.Add(a, uint32(jX<<4)+uint32(_consts[63]))))
	J4 = bDg
hJ:
	m.StepsLeft = b - 1
	bDh = Fn3719(m, J4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(jV)+4)) = bDh
	*(*int32)(unsafe.Add(a, uint32(jV))) = bDe
	m.StepsLeft = b - 1
	bDi = Fn10873(m, 8451942, jV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bDi
	base.Wasm_trap_unreachable()
	for {
	}
FI:
	bC5 = *(*int32)(unsafe.Add(a, uint32(c)+2400))
	bC6 = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	bC7 = 128
	*(*uint8)(unsafe.Add(a, uint32(bC5+bC6))) = uint8(bC7)
	bC8 = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	*(*int32)(unsafe.Add(a, uint32(c)+2404)) = bC8 + 1
	goto cH
FJ:
	at2 = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if at2 != 0 {
		atS = at2
		goto FA
	}
	goto FI
FK:
	at1 = 0
	m.StepsLeft = b - 1
	Fn10874(m, at1, at1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
FL:
	at0 = 0
	m.StepsLeft = b - 1
	Fn10874(m, at0, at0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
FB:
	cvf = int64(*(*int32)(unsafe.Add(a, uint32(jU)+8)))
	cvg = *(*int64)(unsafe.Add(a, uint32(jU)))
	bcz = cvf + cvg*1000000000
	atU = e - -64 + fh<<3
	abQ = *(*int64)(unsafe.Add(a, uint32(atU)))
	if uint64(bcz) < uint64(abQ) {
		goto FM
	}
	AO = bcz
FN:
	if fh != 0 {
		goto FO
	}
	*(*int64)(unsafe.Add(a, uint32(e)+1088)) = AO
	atW = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if atW == 0 {
		goto FK
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = atW - 1
	cvh = *(*int64)(unsafe.Add(a, uint32(e)+64))
	abR = cvh
FP:
	bcA = 9223372036854775807
	AP = AO - abR
	if uint64(bcA) <= uint64(AP) {
		goto FQ
	}
	bcB = AP
FR:
	if 0 < AP {
		goto FS
	}
	bcC = AP
FT:
	if uint64(abR) < uint64(AO) {
		goto FU
	}
	abS = bcC
FV:
	atX = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if atX != 0 {
		goto FW
	}
FX:
	*(*int64)(unsafe.Add(a, uint32(atU))) = 0
	atZ = e + fh<<3
	cvj = *(*int64)(unsafe.Add(a, uint32(atZ)+1104))
	*(*int64)(unsafe.Add(a, uint32(atZ)+1104)) = cvj + abS
	m.G0 = jU + 16
	goto FJ
FM:
	bC3 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(bC3)
	AO = abQ
	goto FN
FO:
	atV = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if atV == 0 {
		goto FL
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = atV - 1
	abR = abQ
	goto FP
FQ:
	bcB = bcA
	goto FR
FS:
	bcC = int64(-9223372036854775807 - 1)
	goto FT
FU:
	abS = bcB
	goto FV
FW:
	bC4 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	atY = bC4 + atX*2176 + fh<<3 - 2072
	cvi = *(*int64)(unsafe.Add(a, uint32(atY)))
	*(*int64)(unsafe.Add(a, uint32(atY))) = cvi + abS
	goto FX
FY:
	bDj = m.G0
	dG = bDj - 16
	m.G0 = dG
	at9 = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if at9 == 0 {
		goto FZ
	}
	bDm = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	bDn = int32(*(*uint8)(unsafe.Add(a, uint32(bDm+at9-1))))
	m.StepsLeft = b - 1
	bDo = Fn914(m, 25349928, dG)
	a = m.M
	b = m.StepsLeft
	cvm = int64(*(*int32)(unsafe.Add(a, uint32(dG)+8)))
	cvn = *(*int64)(unsafe.Add(a, uint32(dG)))
	abT = cvm + cvn*1000000000
	aua = 127
	jY = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if bDn == aua {
		goto F0
	}
	if jY == 0 {
		aub = aua
		goto hK
	}
	bDp = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	J5 = int32(*(*uint8)(unsafe.Add(a, uint32(bDp+jY-1))))
	if 127 <= uint32(J5) {
		aub = J5
		goto hK
	}
	bcD = *(*int64)(unsafe.Add(a, uint32(e - -64 + J5<<3)))
	if uint64(bcD) <= uint64(abT) {
		goto F1
	}
	bDq = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(bDq)
	ss = jY
	AQ = bcD
cJ:
	bDr = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	*(*uint8)(unsafe.Add(a, uint32(bDr+ss))) = uint8(gB)
	bDs = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = bDs + 1
	if 127 <= uint32(gB) {
		goto F2
	}
	*(*int64)(unsafe.Add(a, uint32(e+gB<<3)+64)) = AQ
	m.G0 = dG + 16
	bDt = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(int32(1))))
	auc = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aud = auc << 2
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if auc == 0 {
		j0 = jZ
		goto hL
	}
	bDu = *(*int32)(unsafe.Add(a, uint32(jZ)))
	bDv = *(*int32)(unsafe.Add(a, uint32(bDu)+12))
	if bDv != 0 {
		j0 = jZ
		goto hL
	}
	aue = jZ
	J6 = aud - 4
F3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J6 == 0 {
		goto cs
	}
	auf = 4
	J7 = aue + auf
	bDw = *(*int32)(unsafe.Add(a, uint32(J7)))
	bDx = *(*int32)(unsafe.Add(a, uint32(bDw)+12))
	if bDx == 0 {
		aue = J7
		J6 = J6 - auf
		goto F3
	}
	j0 = J7
hL:
	aug = jZ + aud
	if j0 == aug {
		goto cs
	}
	bDy = *(*int32)(unsafe.Add(a, uint32(j0)))
	J8 = j0
	auh = bDy
F4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3497(m, auh, 0)
	a = m.M
	b = m.StepsLeft
	bDz = *(*int32)(unsafe.Add(a, uint32(J8)))
	m.StepsLeft = b - 1
	Fn3497(m, bDz, 1)
	a = m.M
	b = m.StepsLeft
	st = J8 + 4
F5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if st == aug {
		goto cs
	}
	aui = *(*int32)(unsafe.Add(a, uint32(st)))
	auj = st + 4
	bDA = *(*int32)(unsafe.Add(a, uint32(aui)+12))
	if bDA == 0 {
		st = auj
		goto F5
	}
	J8 = auj - 4
	auh = aui
	goto F4
FG:
	m.StepsLeft = b - 1
	Fn10874(m, jW, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	m.G0 = jV + 16
	goto FY
FC:
	gB = 127
	goto cI
FD:
	bDa = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	bDb = int32(*(*uint8)(unsafe.Add(a, uint32(bDa+at3-1))))
	at4 = bDb
	goto FE
FH:
	m.StepsLeft = b - 1
	Fn10874(m, jX, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F2:
	m.StepsLeft = b - 1
	Fn10874(m, gB, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hK:
	m.StepsLeft = b - 1
	Fn10874(m, aub, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
FZ:
	m.StepsLeft = b - 1
	bDk = Fn914(m, 25349928, dG)
	a = m.M
	b = m.StepsLeft
	cvk = int64(*(*int32)(unsafe.Add(a, uint32(dG)+8)))
	cvl = *(*int64)(unsafe.Add(a, uint32(dG)))
	bDl = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	ss = bDl
	AQ = cvk + cvl*1000000000
	goto cJ
F0:
	ss = jY
	AQ = abT
	goto cJ
F1:
	ss = jY
	AQ = abT
	goto cJ
CP:
	bDD = *(*int32)(unsafe.Add(a, uint32(c)+2384))
	bDE = int32(*(*uint8)(unsafe.Add(a, uint32(bDD+auk-1))))
	aul = bDE
	goto CQ
F6:
	auu = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if auu == 0 {
		goto F7
	}
	Kd = auu
F8:
	bDY = *(*int32)(unsafe.Add(a, uint32(c)+2384))
	bDZ = int32(*(*uint8)(unsafe.Add(a, uint32(bDY+Kd-1))))
	if bDZ != 0 {
		goto Z
	}
	auC = Kd
F9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD0 = *(*int32)(unsafe.Add(a, uint32(c)+2400))
	bD1 = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	bD2 = *(*int32)(unsafe.Add(a, uint32(c)+2384))
	auD = 1
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(bD2+auC-auD))))
	*(*uint8)(unsafe.Add(a, uint32(bD0+bD1))) = uint8(fi)
	bD3 = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	*(*int32)(unsafe.Add(a, uint32(c)+2404)) = bD3 + auD
	bD4 = m.G0
	j3 = bD4 - 16
	m.G0 = j3
	m.StepsLeft = b - 1
	bD5 = Fn914(m, 25349928, j3)
	a = m.M
	b = m.StepsLeft
	if uint32(fi) < 127 {
		goto Ga
	}
	m.StepsLeft = b - 1
	Fn10874(m, fi, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Gb:
	aut = 0
	m.StepsLeft = b - 1
	Fn10874(m, aut, aut)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Gc:
	aus = 0
	m.StepsLeft = b - 1
	Fn10874(m, aus, aus)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
CR:
	cvo = int64(*(*int32)(unsafe.Add(a, uint32(j1)+8)))
	cvp = *(*int64)(unsafe.Add(a, uint32(j1)))
	bcE = cvo + cvp*1000000000
	aum = e - -64 + gC<<3
	abU = *(*int64)(unsafe.Add(a, uint32(aum)))
	if uint64(bcE) < uint64(abU) {
		goto Gd
	}
	AR = bcE
Ge:
	if gC != 0 {
		goto Gf
	}
	*(*int64)(unsafe.Add(a, uint32(e)+1088)) = AR
	auo = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if auo == 0 {
		goto Gb
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = auo - 1
	cvq = *(*int64)(unsafe.Add(a, uint32(e)+64))
	abV = cvq
Gg:
	bcF = 9223372036854775807
	AS = AR - abV
	if uint64(bcF) <= uint64(AS) {
		goto Gh
	}
	bcG = AS
Gi:
	if 0 < AS {
		goto Gj
	}
	bcH = AS
Gk:
	if uint64(abV) < uint64(AR) {
		goto Gl
	}
	abW = bcH
Gm:
	aup = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if aup != 0 {
		goto Gn
	}
Go:
	*(*int64)(unsafe.Add(a, uint32(aum))) = 0
	aur = e + gC<<3
	cvs = *(*int64)(unsafe.Add(a, uint32(aur)+1104))
	*(*int64)(unsafe.Add(a, uint32(aur)+1104)) = cvs + abW
	m.G0 = j1 + 16
	goto F6
Gd:
	bDH = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(bDH)
	AR = abU
	goto Ge
Gf:
	aun = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if aun == 0 {
		goto Gc
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = aun - 1
	abV = abU
	goto Gg
Gh:
	bcG = bcF
	goto Gi
Gj:
	bcH = int64(-9223372036854775807 - 1)
	goto Gk
Gl:
	abW = bcG
	goto Gm
Gn:
	bDI = *(*int32)(unsafe.Add(a, uint32(e)+48))
	auq = bDI + aup*2176 + gC<<3 - 2072
	cvr = *(*int64)(unsafe.Add(a, uint32(auq)))
	*(*int64)(unsafe.Add(a, uint32(auq))) = cvr + abW
	goto Go
Z:
	auN = 16
	bEc = m.G0
	j4 = bEc - auN
	m.G0 = j4
	switch int32(-50) {
	case 0:
		goto Gp
	case 1:
		gD = 128
		goto cK
	default:
	}
	auO = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if auO != 0 {
		goto Gq
	}
	auP = 127
Gr:
	bEf = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	j5 = bEf
Gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(j5) {
		goto Gt
	}
	auQ = j5 << 4
	bEg = int32(*(*uint8)(unsafe.Add(a, uint32(auQ)+uint32(_consts[61]))))
	if bEg == auP {
		gD = j5
		goto cK
	}
	auR = int32(*(*uint8)(unsafe.Add(a, uint32(auQ)+uint32(_consts[62]))))
	if auR != 127 {
		j5 = auR
		goto Gs
	}
	m.StepsLeft = b - 1
	bEh = Fn3719(m, auN)
	a = m.M
	b = m.StepsLeft
	auS = 66
	auT = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if auT == 0 {
		Ke = auS
		goto hM
	}
	bEi = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(bEi+auT-1))))
	if base.B2i32(j6 == 0)|base.B2i32(j6 == 127) != 0 {
		Ke = auS
		goto hM
	}
	if 127 <= uint32(j6) {
		goto Gu
	}
	bEj = int32(*(*uint8)(unsafe.Add(a, uint32(j6<<4)+uint32(_consts[63]))))
	Ke = bEj
hM:
	m.StepsLeft = b - 1
	bEk = Fn3719(m, Ke)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j4)+4)) = bEk
	*(*int32)(unsafe.Add(a, uint32(j4))) = bEh
	m.StepsLeft = b - 1
	bEl = Fn10873(m, 8451942, j4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bEl
	base.Wasm_trap_unreachable()
	for {
	}
F7:
	auv = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	if auv == 0 {
		goto Z
	}
	bDJ = *(*int32)(unsafe.Add(a, uint32(c)+2400))
	bDK = int32(*(*uint8)(unsafe.Add(a, uint32(bDJ+auv-1))))
	if bDK != 128 {
		goto Z
	}
	bDL = m.G0
	bS = bDL - 16
	m.G0 = bS
	auw = *(*int32)(unsafe.Add(a, uint32(e)+2260))
	if auw != 0 {
		goto Gv
	}
	auz = 0
	m.StepsLeft = b - 1
	Fn10874(m, auz, auz)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Gw:
	auB = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if auB == 0 {
		goto Z
	}
	Kd = auB
	goto F8
hN:
	m.StepsLeft = b - 1
	Fn10874(m, auA, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Gv:
	J9 = auw - 1
	*(*int32)(unsafe.Add(a, uint32(e)+2260)) = J9
	if J9 == 0 {
		goto hO
	}
	Ka = J9
Gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bDM = *(*int32)(unsafe.Add(a, uint32(e)+2256))
	Kb = int32(*(*uint8)(unsafe.Add(a, uint32(bDM+Ka-1))))
	if uint32((Kb-127)&255) < 2 {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2260)) = Ka - 1
	if Kb != 0 {
		goto Gy
	}
	bcI = *(*int64)(unsafe.Add(a, uint32(e)+1088))
	m.StepsLeft = b - 1
	bDN = Fn914(m, 25349928, bS)
	a = m.M
	b = m.StepsLeft
	cvt = *(*int64)(unsafe.Add(a, uint32(e)+1096))
	bcJ = 9223372036854775807
	cvu = int64(*(*int32)(unsafe.Add(a, uint32(bS)+8)))
	cvv = *(*int64)(unsafe.Add(a, uint32(bS)))
	bcK = cvu + cvv*1000000000
	AT = bcK - bcI
	if uint64(bcJ) <= uint64(AT) {
		goto Gz
	}
	bcL = AT
GA:
	if 0 < AT {
		goto GB
	}
	bcM = AT
GC:
	if uint64(bcI) < uint64(bcK) {
		goto GD
	}
	bcN = bcM
GE:
	*(*int64)(unsafe.Add(a, uint32(e)+1096)) = cvt + bcN
	aux = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if aux == 0 {
		goto GF
	}
	bDQ = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	bDR = int32(*(*uint8)(unsafe.Add(a, uint32(bDQ+aux-1))))
	m.StepsLeft = b - 1
	bDS = Fn914(m, 25349928, bS)
	a = m.M
	b = m.StepsLeft
	cvy = int64(*(*int32)(unsafe.Add(a, uint32(bS)+8)))
	cvz = *(*int64)(unsafe.Add(a, uint32(bS)))
	abX = cvy + cvz*1000000000
	j2 = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if bDR == 127 {
		goto GG
	}
	if j2 == 0 {
		goto GH
	}
	bDT = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	Kc = int32(*(*uint8)(unsafe.Add(a, uint32(bDT+j2-1))))
	if 127 <= uint32(Kc) {
		auA = Kc
		goto hN
	}
	bcO = *(*int64)(unsafe.Add(a, uint32(e - -64 + Kc<<3)))
	if uint64(bcO) <= uint64(abX) {
		goto GI
	}
	bDU = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(bDU)
	su = j2
	AU = bcO
cL:
	bDV = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	bDW = 0
	*(*uint8)(unsafe.Add(a, uint32(bDV+su))) = uint8(bDW)
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = AU
	bDX = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = bDX + 1
GJ:
	auy = *(*int32)(unsafe.Add(a, uint32(e)+2260))
	if auy != 0 {
		Ka = auy
		goto Gx
	}
hO:
	m.G0 = bS + 16
	goto Gw
Gy:
	m.StepsLeft = b - 1
	Fn3730(m, e, Kb)
	a = m.M
	b = m.StepsLeft
	goto GJ
Gz:
	bcL = bcJ
	goto GA
GB:
	bcM = int64(-9223372036854775807 - 1)
	goto GC
GD:
	bcN = bcL
	goto GE
GF:
	m.StepsLeft = b - 1
	bDO = Fn914(m, 25349928, bS)
	a = m.M
	b = m.StepsLeft
	cvw = int64(*(*int32)(unsafe.Add(a, uint32(bS)+8)))
	cvx = *(*int64)(unsafe.Add(a, uint32(bS)))
	bDP = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	su = bDP
	AU = cvw + cvx*1000000000
	goto cL
GG:
	su = j2
	AU = abX
	goto cL
GH:
	auA = 127
	goto hN
GI:
	su = j2
	AU = abX
	goto cL
GK:
	bD8 = *(*int32)(unsafe.Add(a, uint32(c)+2400))
	bD9 = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	bEa = 128
	*(*uint8)(unsafe.Add(a, uint32(bD8+bD9))) = uint8(bEa)
	bEb = *(*int32)(unsafe.Add(a, uint32(c)+2404))
	*(*int32)(unsafe.Add(a, uint32(c)+2404)) = bEb + 1
	goto Z
GL:
	auM = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if auM != 0 {
		auC = auM
		goto F9
	}
	goto GK
GM:
	auL = 0
	m.StepsLeft = b - 1
	Fn10874(m, auL, auL)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
GN:
	auK = 0
	m.StepsLeft = b - 1
	Fn10874(m, auK, auK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ga:
	cvA = int64(*(*int32)(unsafe.Add(a, uint32(j3)+8)))
	cvB = *(*int64)(unsafe.Add(a, uint32(j3)))
	bcP = cvA + cvB*1000000000
	auE = e - -64 + fi<<3
	abY = *(*int64)(unsafe.Add(a, uint32(auE)))
	if uint64(bcP) < uint64(abY) {
		goto GO
	}
	AV = bcP
GP:
	if fi != 0 {
		goto GQ
	}
	*(*int64)(unsafe.Add(a, uint32(e)+1088)) = AV
	auG = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if auG == 0 {
		goto GM
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = auG - 1
	cvC = *(*int64)(unsafe.Add(a, uint32(e)+64))
	abZ = cvC
GR:
	bcQ = 9223372036854775807
	AW = AV - abZ
	if uint64(bcQ) <= uint64(AW) {
		goto GS
	}
	bcR = AW
GT:
	if 0 < AW {
		goto GU
	}
	bcS = AW
GV:
	if uint64(abZ) < uint64(AV) {
		goto GW
	}
	ab0 = bcS
GX:
	auH = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if auH != 0 {
		goto GY
	}
GZ:
	*(*int64)(unsafe.Add(a, uint32(auE))) = 0
	auJ = e + fi<<3
	cvE = *(*int64)(unsafe.Add(a, uint32(auJ)+1104))
	*(*int64)(unsafe.Add(a, uint32(auJ)+1104)) = cvE + ab0
	m.G0 = j3 + 16
	goto GL
GO:
	bD6 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(bD6)
	AV = abY
	goto GP
GQ:
	auF = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if auF == 0 {
		goto GN
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = auF - 1
	abZ = abY
	goto GR
GS:
	bcR = bcQ
	goto GT
GU:
	bcS = int64(-9223372036854775807 - 1)
	goto GV
GW:
	ab0 = bcR
	goto GX
GY:
	bD7 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	auI = bD7 + auH*2176 + fi<<3 - 2072
	cvD = *(*int64)(unsafe.Add(a, uint32(auI)))
	*(*int64)(unsafe.Add(a, uint32(auI))) = cvD + ab0
	goto GZ
G0:
	bEm = m.G0
	dH = bEm - 16
	m.G0 = dH
	auU = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if auU == 0 {
		goto G1
	}
	bEp = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	bEq = int32(*(*uint8)(unsafe.Add(a, uint32(bEp+auU-1))))
	m.StepsLeft = b - 1
	bEr = Fn914(m, 25349928, dH)
	a = m.M
	b = m.StepsLeft
	cvH = int64(*(*int32)(unsafe.Add(a, uint32(dH)+8)))
	cvI = *(*int64)(unsafe.Add(a, uint32(dH)))
	ab1 = cvH + cvI*1000000000
	auV = 127
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if bEq == auV {
		goto G2
	}
	if j7 == 0 {
		auW = auV
		goto hP
	}
	bEs = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	Kf = int32(*(*uint8)(unsafe.Add(a, uint32(bEs+j7-1))))
	if 127 <= uint32(Kf) {
		auW = Kf
		goto hP
	}
	bcT = *(*int64)(unsafe.Add(a, uint32(e - -64 + Kf<<3)))
	if uint64(bcT) <= uint64(ab1) {
		goto G3
	}
	bEt = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(bEt)
	sv = j7
	AX = bcT
cM:
	bEu = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	*(*uint8)(unsafe.Add(a, uint32(bEu+sv))) = uint8(gD)
	bEv = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = bEv + 1
	if 127 <= uint32(gD) {
		goto G4
	}
	*(*int64)(unsafe.Add(a, uint32(e+gD<<3)+64)) = AX
	m.G0 = dH + 16
	bEw = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c)+3188)), base.Ui32(int32(1))))
	auX = *(*int32)(unsafe.Add(a, uint32(c)+112))
	auY = auX << 2
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if auX == 0 {
		j9 = j8
		goto hQ
	}
	bEx = *(*int32)(unsafe.Add(a, uint32(j8)))
	bEy = *(*int32)(unsafe.Add(a, uint32(bEx)+12))
	if bEy != 0 {
		j9 = j8
		goto hQ
	}
	Kg = auY - 4
	auZ = j8
G5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Kg == 0 {
		C = c
		Lr = aw
		Ls = ak
		Lt = af
		Lu = h
		Lv = G
		i = e
		Lw = l
		Lx = aK
		Ly = a7
		Lz = gg
		LA = aE
		LB = be
		LC = rh
		LD = bM
		LE = aF
		LF = aL
		LG = aG
		LH = a4
		goto cN
	}
	au0 = 4
	Kh = auZ + au0
	bEz = *(*int32)(unsafe.Add(a, uint32(Kh)))
	bEA = *(*int32)(unsafe.Add(a, uint32(bEz)+12))
	if bEA == 0 {
		Kg = Kg - au0
		auZ = Kh
		goto G5
	}
	j9 = Kh
hQ:
	au1 = auY + j8
	if j9 == au1 {
		C = c
		Lr = aw
		Ls = ak
		Lt = af
		Lu = h
		Lv = G
		i = e
		Lw = l
		Lx = aK
		Ly = a7
		Lz = gg
		LA = aE
		LB = be
		LC = rh
		LD = bM
		LE = aF
		LF = aL
		LG = aG
		LH = a4
		goto cN
	}
	bEB = m.G1
	au2 = 172
	au3 = bEB + au2
	au4 = h + 180
	dI = h + 692
	bEC = *(*int32)(unsafe.Add(a, uint32(j9)))
	au5 = h + au2
	fj = bEC
	Ki = j9
G6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bED = int32(*(*uint8)(unsafe.Add(a, uint32(fj)+16)))
	if bED == 1 {
		goto aa
	}
	bEE = int32(*(*uint8)(unsafe.Add(a, uint32(fj)+2318)))
	if bEE != 0 {
		goto aa
	}
	au6 = 0
	base.MemoryFill(m, h+168, au6, int32(582))
	au7 = *(*int32)(unsafe.Add(a, uint32(fj)))
	bEF = *(*int32)(unsafe.Add(a, uint32(au3)))
	bEG = *(*int32)(unsafe.Add(a, uint32(bEF)+112))
	bEH = *(*int32)(unsafe.Add(a, uint32(bEG)+968))
	if bEH == au6 {
		goto G7
	}
G8:
	bEJ = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	if bEJ != 5 {
		goto hR
	}
	bEK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fj)+344))))
	if bEK == 0 {
		goto hR
	}
	sw = au7 + 832
	AY = 0
	bEL = m.G0
	fk = bEL - 32
	m.G0 = fk
	*(*int64)(unsafe.Add(a, uint32(fk)+24)) = AY
	*(*int64)(unsafe.Add(a, uint32(fk)+16)) = AY
	*(*int64)(unsafe.Add(a, uint32(fk))) = AY
	*(*int64)(unsafe.Add(a, uint32(fk)+8)) = AY
	m.StepsLeft = b - 1
	bEM = Fn3480(m, au7+5632, fk)
	a = m.M
	b = m.StepsLeft
	bEN = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(sw)+3188)), base.Ui32(int32(1))))
	au8 = *(*int32)(unsafe.Add(a, uint32(sw)+112))
	if au8 != 0 {
		goto G9
	}
Ha:
	bEU = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(sw)+3188)), base.Ui32(int32(1))))
	m.G0 = fk + 32
hR:
	m.StepsLeft = b - 1
	aR = Fn3507(m, h+168, fj, 33)
	a = m.M
	b = m.StepsLeft
	avi = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+740)) = uint8(avi)
	*(*uint8)(unsafe.Add(a, uint32(h)+720)) = uint8(avi)
	avj = *(*int32)(unsafe.Add(a, uint32(aR)+548))
	if avj == 3 {
		goto aE
	}
	avk = aR + 524
	sy = avj
Hb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 3 <= uint32(sy) {
		goto Hc
	}
	bEV = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+572)))
	if bEV != 0 {
		goto Hd
	}
	sz = avk + sy<<3
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	avl = int32(*(*uint8)(unsafe.Add(a, uint32(sA)+4)))
	*(*int32)(unsafe.Add(a, uint32(aR)+560)) = sA
	avm = int32(*(*uint8)(unsafe.Add(a, uint32(avl)+uint32(_consts[34]))))
	*(*int32)(unsafe.Add(a, uint32(aR)+556)) = avm
	Kq = int32(*(*uint8)(unsafe.Add(a, uint32(avl)+uint32(_consts[86]))))
	*(*int32)(unsafe.Add(a, uint32(aR)+552)) = Kq
	Kr = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*uint16)(unsafe.Add(a, uint32(aR)+568)) = uint16(Kq)
	*(*int32)(unsafe.Add(a, uint32(aR)+564)) = Kr
	if Kr&65535 != Kq {
		goto He
	}
	avn = int32(uint32(Kr) >> 16)
	avo = avn + avm
	*(*uint16)(unsafe.Add(a, uint32(aR)+568)) = uint16(avo)
	bEX = *(*int32)(unsafe.Add(a, uint32(sA+avn)))
	bEY = 1
	*(*uint8)(unsafe.Add(a, uint32(aR)+572)) = uint8(bEY)
	*(*int32)(unsafe.Add(a, uint32(aR)+564)) = bEX
	if avo&65535 != 4096 {
		goto aE
	}
	bEZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aR)+572)) = uint8(bEZ)
	avp = *(*int32)(unsafe.Add(a, uint32(sz)))
	bE0 = *(*int32)(unsafe.Add(a, uint32(sz)+4))
	if avp != bE0 {
		goto Hf
	}
	avq = 0
Hg:
	*(*int32)(unsafe.Add(a, uint32(sz))) = avq
	avr = 3
	sB = *(*int32)(unsafe.Add(a, uint32(aR)+548))
	if uint32(sB) <= uint32(avr) {
		goto Hh
	}
	Ks = sB
Hi:
	ka = sB
	Kt = avk + sB<<3
Hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ka == Ks {
		goto Hk
	}
	bE2 = *(*int32)(unsafe.Add(a, uint32(Kt)))
	if bE2 == 0 {
		goto Hl
	}
	if ka != 3 {
		sy = ka
		goto Hb
	}
aE:
	bE3 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+744)) = uint8(bE3)
	bE4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+740)))
	if bE4 == 0 {
		goto hS
	}
	bE5 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+736)))
	sC = bE5
	sD = 1
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE6 = *(*int32)(unsafe.Add(a, uint32(h)+728))
	Kv = bE6 + sC&65535
	Kw = *(*int32)(unsafe.Add(a, uint32(Kv)+40))
	if Kw != 0 {
		goto Hm
	}
	kb = sD
Hn:
	if kb&255 != 0 {
		goto Ho
	}
	goto e
Gt:
	m.StepsLeft = b - 1
	Fn10874(m, j5, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	m.G0 = j4 + 16
	goto G0
Gp:
	gD = 127
	goto cK
Gq:
	bEd = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	bEe = int32(*(*uint8)(unsafe.Add(a, uint32(bEd+auO-1))))
	auP = bEe
	goto Gr
Gu:
	m.StepsLeft = b - 1
	Fn10874(m, j6, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G4:
	m.StepsLeft = b - 1
	Fn10874(m, gD, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hP:
	m.StepsLeft = b - 1
	Fn10874(m, auW, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G1:
	m.StepsLeft = b - 1
	bEn = Fn914(m, 25349928, dH)
	a = m.M
	b = m.StepsLeft
	cvF = int64(*(*int32)(unsafe.Add(a, uint32(dH)+8)))
	cvG = *(*int64)(unsafe.Add(a, uint32(dH)))
	bEo = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	sv = bEo
	AX = cvF + cvG*1000000000
	goto cM
G2:
	sv = j7
	AX = ab1
	goto cM
G3:
	sv = j7
	AX = ab1
	goto cM
cN:
	bGq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(C)+3188)), base.Ui32(int32(1))))
	awK = *(*int32)(unsafe.Add(a, uint32(C)+2388))
	if awK != 0 {
		goto Hp
	}
	awL = 127
Hq:
	gE = awL & 255
	bGt = m.G0
	kk = bGt - 16
	m.G0 = kk
	m.StepsLeft = b - 1
	bGu = Fn914(m, 25349928, kk)
	a = m.M
	b = m.StepsLeft
	if uint32(gE) < 127 {
		goto Hr
	}
	m.StepsLeft = b - 1
	Fn10874(m, gE, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	tb = Ki + 4
Hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tb == au1 {
		C = c
		Lr = aw
		Ls = ak
		Lt = af
		Lu = h
		Lv = G
		i = e
		Lw = l
		Lx = aK
		Ly = a7
		Lz = gg
		LA = aE
		LB = be
		LC = rh
		LD = bM
		LE = aF
		LF = aL
		LG = aG
		LH = a4
		goto cN
	}
	awI = *(*int32)(unsafe.Add(a, uint32(tb)))
	awJ = tb + 4
	bGp = *(*int32)(unsafe.Add(a, uint32(awI)+12))
	if bGp == 0 {
		tb = awJ
		goto Hs
	}
	fj = awI
	Ki = awJ - 4
	goto G6
G7:
	bEI = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+749)) = uint8(bEI)
	goto G8
Ht:
	m.StepsLeft = b - 1
	Fn10874(m, Kk, 45)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G9:
	au9 = *(*int32)(unsafe.Add(a, uint32(sw)+108))
	Kj = au9
Hu:
	q++
	if q&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sx = *(*int32)(unsafe.Add(a, uint32(Kj)))
	bEO = *(*int32)(unsafe.Add(a, uint32(sx)+12))
	if bEO == 5 {
		goto Hv
	}
Hw:
	avh = Kj + 4
	if avh != au9+au8<<2 {
		Kj = avh
		goto Hu
	}
	goto Ha
Hv:
	dJ = 0
Hx:
	q++
	if q&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kk = dJ & 255
	if 45 <= uint32(Kk) {
		goto Ht
	}
	ava = 2
	Kl = Kk << (uint(ava) % 32)
	avb = sx + 212 + Kl
	bEP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(avb)))))
	if bEP != ava {
		goto hT
	}
	avc = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(avb))), uint32(avc))
	Km = Kl + (sx + 752)
	Kn = *(*int32)(unsafe.Add(a, uint32(Km)))
	if Kn == avc {
		goto hT
	}
	avd = Kl + (sx + 572)
	Ko = *(*int32)(unsafe.Add(a, uint32(avd)))
	if Ko == 0 {
		goto Hy
	}
	bEQ = *(*int32)(unsafe.Add(a, uint32(Ko)+8))
	bER = *(*int32)(unsafe.Add(a, uint32(Kn)+8))
	*(*int32)(unsafe.Add(a, uint32(Ko)+8)) = bER
	bES = *(*int32)(unsafe.Add(a, uint32(Km)))
	*(*int32)(unsafe.Add(a, uint32(bES)+8)) = bEQ
Hz:
	*(*int32)(unsafe.Add(a, uint32(Km))) = 0
hT:
	bcU = base.I64_extend_i32_u(dJ)
	bET = base.B2i32(63 < uint32(dJ))
	if 63 < uint32(dJ) {
		goto HA
	}
	bcV = 63
HB:
	if 63 < uint32(dJ) {
		goto HC
	}
	ave = 63
HD:
	avf = dJ
	AZ = bcU
HE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if AZ == bcV {
		goto HF
	}
	avg = avf + 1
	if int64(2)<<(uint(AZ)%64)&34634276256694 == 0 {
		avf = avg
		AZ = AZ + 1
		goto HE
	}
	Kp = avg
HG:
	if Kp != 64 {
		dJ = Kp
		goto Hx
	}
	goto Hw
Hy:
	*(*int32)(unsafe.Add(a, uint32(avd))) = Kn
	goto Hz
HA:
	bcV = bcU
	goto HB
HC:
	ave = dJ
	goto HD
HF:
	Kp = ave + 1
	goto HG
Hk:
	m.StepsLeft = b - 1
	Fn10874(m, Ks, 3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Hd:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
Hc:
	m.StepsLeft = b - 1
	Fn10874(m, sy, 3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
He:
	bEW = 1
	*(*uint8)(unsafe.Add(a, uint32(aR)+572)) = uint8(bEW)
	goto aE
Hf:
	bE1 = *(*int32)(unsafe.Add(a, uint32(avp)+8))
	avq = bE1
	goto Hg
Hh:
	Ks = avr
	goto Hi
Hl:
	Ku = ka + 1
	*(*int32)(unsafe.Add(a, uint32(aR)+548)) = Ku
	if Ku != 3 {
		ka = Ku
		Kt = Kt + 8
		goto Hj
	}
	goto aE
hS:
	sJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if sJ == 0 {
		goto hU
	}
	KK = *(*int32)(unsafe.Add(a, uint32(h)+688))
	if KK == 0 {
		goto HH
	}
	bFs = *(*int32)(unsafe.Add(a, uint32(KK)+8))
	avL = 0
	*(*int32)(unsafe.Add(a, uint32(KK)+8)) = avL
	*(*int32)(unsafe.Add(a, uint32(h)+688)) = avL
	KL = bFs
HI:
	avM = sJ + 4
	bFt = *(*int32)(unsafe.Add(a, uint32(sJ)))
	avN = int32(uint32(bFt) >> 1)
	if avN != 0 {
		goto HJ
	}
	KP = KL
	avS = 1
HK:
	avT = avS << 2
	sP = *(*int32)(unsafe.Add(a, uint32(au5+avT)))
	if sP == 0 {
		goto HL
	}
	bFw = *(*int32)(unsafe.Add(a, uint32(sP)+8))
	*(*int32)(unsafe.Add(a, uint32(sP)+8)) = KP
	*(*int32)(unsafe.Add(a, uint32(avT+avM))) = sP
	KQ = bFw
hV:
	KR = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if KR == 0 {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(KR)+8)) = KQ
	*(*int32)(unsafe.Add(a, uint32(avM))) = KR
hU:
	sQ = *(*int32)(unsafe.Add(a, uint32(Ki)))
	avU = 0
	base.MemoryFill(m, h+168, avU, int32(582))
	avV = *(*int32)(unsafe.Add(a, uint32(sQ)))
	bFx = *(*int32)(unsafe.Add(a, uint32(au3)))
	bFy = *(*int32)(unsafe.Add(a, uint32(bFx)+112))
	bFz = *(*int32)(unsafe.Add(a, uint32(bFy)+968))
	if bFz == avU {
		goto HM
	}
HN:
	bFB = *(*int32)(unsafe.Add(a, uint32(sQ)+12))
	if bFB != 5 {
		goto hW
	}
	bFC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(sQ)+348))))
	if bFC == 0 {
		goto hW
	}
	sR = avV + 832
	A0 = 0
	bFD = m.G0
	fl = bFD - 32
	m.G0 = fl
	*(*int64)(unsafe.Add(a, uint32(fl)+24)) = A0
	*(*int64)(unsafe.Add(a, uint32(fl)+16)) = A0
	*(*int64)(unsafe.Add(a, uint32(fl))) = A0
	*(*int64)(unsafe.Add(a, uint32(fl)+8)) = A0
	m.StepsLeft = b - 1
	bFE = Fn3480(m, avV+5632, fl)
	a = m.M
	b = m.StepsLeft
	bFF = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(sR)+3188)), base.Ui32(int32(1))))
	avW = *(*int32)(unsafe.Add(a, uint32(sR)+112))
	if avW != 0 {
		goto HO
	}
HP:
	bFM = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(sR)+3188)), base.Ui32(int32(1))))
	m.G0 = fl + 32
hW:
	m.StepsLeft = b - 1
	aS = Fn3507(m, h+168, sQ, 34)
	a = m.M
	b = m.StepsLeft
	av6 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+740)) = uint8(av6)
	*(*uint8)(unsafe.Add(a, uint32(h)+720)) = uint8(av6)
	av7 = *(*int32)(unsafe.Add(a, uint32(aS)+548))
	if av7 == 3 {
		goto aF
	}
	av8 = aS + 524
	sT = av7
HQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 3 <= uint32(sT) {
		goto HR
	}
	bFN = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+572)))
	if bFN != 0 {
		goto HS
	}
	sU = av8 + sT<<3
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	av9 = int32(*(*uint8)(unsafe.Add(a, uint32(sV)+4)))
	*(*int32)(unsafe.Add(a, uint32(aS)+560)) = sV
	awa = int32(*(*uint8)(unsafe.Add(a, uint32(av9)+uint32(_consts[34]))))
	*(*int32)(unsafe.Add(a, uint32(aS)+556)) = awa
	KZ = int32(*(*uint8)(unsafe.Add(a, uint32(av9)+uint32(_consts[86]))))
	*(*int32)(unsafe.Add(a, uint32(aS)+552)) = KZ
	K0 = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*uint16)(unsafe.Add(a, uint32(aS)+568)) = uint16(KZ)
	*(*int32)(unsafe.Add(a, uint32(aS)+564)) = K0
	if K0&65535 != KZ {
		goto HT
	}
	awb = int32(uint32(K0) >> 16)
	awc = awb + awa
	*(*uint16)(unsafe.Add(a, uint32(aS)+568)) = uint16(awc)
	bFP = *(*int32)(unsafe.Add(a, uint32(sV+awb)))
	bFQ = 1
	*(*uint8)(unsafe.Add(a, uint32(aS)+572)) = uint8(bFQ)
	*(*int32)(unsafe.Add(a, uint32(aS)+564)) = bFP
	if awc&65535 != 4096 {
		goto aF
	}
	bFR = 0
	*(*uint8)(unsafe.Add(a, uint32(aS)+572)) = uint8(bFR)
	awd = *(*int32)(unsafe.Add(a, uint32(sU)))
	bFS = *(*int32)(unsafe.Add(a, uint32(sU)+4))
	if awd != bFS {
		goto HU
	}
	awe = 0
HV:
	*(*int32)(unsafe.Add(a, uint32(sU))) = awe
	awf = 3
	sW = *(*int32)(unsafe.Add(a, uint32(aS)+548))
	if uint32(sW) <= uint32(awf) {
		goto HW
	}
	K1 = sW
HX:
	kf = sW
	K2 = av8 + sW<<3
HY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kf == K1 {
		goto HZ
	}
	bFU = *(*int32)(unsafe.Add(a, uint32(K2)))
	if bFU == 0 {
		goto H0
	}
	if kf != 3 {
		sT = kf
		goto HQ
	}
aF:
	bFV = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+744)) = uint8(bFV)
	bFW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+740)))
	if bFW == 0 {
		goto hX
	}
	bFX = int32(*(*uint16)(unsafe.Add(a, uint32(h)+736)))
	sX = bFX
	sY = 1
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bFY = *(*int32)(unsafe.Add(a, uint32(h)+728))
	K4 = bFY + sX&65535
	K5 = *(*int32)(unsafe.Add(a, uint32(K4)+40))
	if K5 != 0 {
		goto H1
	}
	kg = sY
H2:
	if kg&255 != 0 {
		goto H3
	}
	goto e
H4:
	zj = KG
	goto aA
H5:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
Hm:
	bE7 = *(*int32)(unsafe.Add(a, uint32(c)))
	avs = *(*int32)(unsafe.Add(a, uint32(Kw)+24))
	if avs != 0 {
		goto H6
	}
H7:
	avt = Kv & -1048576
	bE8 = *(*int32)(unsafe.Add(a, uint32(avt)))
	if bE8 == 0 {
		goto H8
	}
H9:
	m.StepsLeft = b - 1
	Fn1062(m, Kw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Kv)+40)) = 0
	bFc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+744)))
	kb = bFc
	goto Hn
H6:
	m.StepsLeft = b - 1
	Fn1062(m, avs)
	a = m.M
	b = m.StepsLeft
	goto H7
H8:
	avu = *(*int32)(unsafe.Add(a, uint32(avt)+32))
	bE9 = *(*int32)(unsafe.Add(a, uint32(bE7)+856))
	if bE9 == 5 {
		goto Ia
	}
Ib:
	bFb = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(avu)+48)), base.Ui32(int32(40))))
	goto H9
Ia:
	bFa = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(avu)+56)), base.Ui32(int32(40))))
	goto Ib
Ho:
	bFd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+740)))
	if bFd == 0 {
		goto e
	}
	avv = *(*int32)(unsafe.Add(a, uint32(h)+724))
	bFe = int32(*(*uint16)(unsafe.Add(a, uint32(h)+736)))
	sE = avv + bFe
	*(*uint16)(unsafe.Add(a, uint32(h)+736)) = uint16(sE)
	avw = sE & 65535
	if uint32(avw) <= 4095 {
		goto Ic
	}
	Kx = sE
Id:
	if Kx&65535 != 4096 {
		KJ = Kx
		goto hY
	}
	bFi = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+740)) = uint8(bFi)
	Ky = *(*int32)(unsafe.Add(a, uint32(h)+716))
	if 3 <= uint32(Ky) {
		z8 = Ky
		goto am
	}
	Kz = dI + Ky<<3
	avz = *(*int32)(unsafe.Add(a, uint32(Kz)))
	bFj = *(*int32)(unsafe.Add(a, uint32(Kz)+4))
	if avz == bFj {
		goto Ie
	}
	bFk = *(*int32)(unsafe.Add(a, uint32(avz)+8))
	avA = bFk
If:
	*(*int32)(unsafe.Add(a, uint32(Kz))) = avA
	avB = 3
	sF = *(*int32)(unsafe.Add(a, uint32(h)+716))
	if uint32(sF) <= uint32(avB) {
		goto Ig
	}
	KA = sF
Ih:
	kc = sF
	KB = dI + sF<<3
Ii:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kc == KA {
		zj = KA
		goto aA
	}
	avC = *(*int32)(unsafe.Add(a, uint32(KB)))
	if avC == 0 {
		goto Ij
	}
	if kc == 3 {
		goto cQ
	}
	sG = kc
	kd = avC
Ik:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 3 <= uint32(sG) {
		z8 = sG
		goto am
	}
	bFl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+740)))
	if bFl != 0 {
		goto H5
	}
	avD = int32(*(*uint8)(unsafe.Add(a, uint32(kd)+4)))
	*(*int32)(unsafe.Add(a, uint32(h)+728)) = kd
	avE = int32(*(*uint8)(unsafe.Add(a, uint32(avD)+uint32(_consts[34]))))
	*(*int32)(unsafe.Add(a, uint32(h)+724)) = avE
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(avD)+uint32(_consts[86]))))
	*(*int32)(unsafe.Add(a, uint32(h)+720)) = sH
	KD = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*uint16)(unsafe.Add(a, uint32(h)+736)) = uint16(sH)
	*(*int32)(unsafe.Add(a, uint32(h)+732)) = KD
	if KD&65535 != sH {
		goto Il
	}
	avF = int32(uint32(KD) >> 16)
	KE = avE + avF
	*(*uint16)(unsafe.Add(a, uint32(h)+736)) = uint16(KE)
	bFn = *(*int32)(unsafe.Add(a, uint32(avF+kd)))
	bFo = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+740)) = uint8(bFo)
	*(*int32)(unsafe.Add(a, uint32(h)+732)) = bFn
	if KE&65535 != 4096 {
		sC = KE
		sD = kb
		goto cO
	}
	avG = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+740)) = uint8(avG)
	KF = dI + sG<<3
	avH = *(*int32)(unsafe.Add(a, uint32(KF)))
	bFp = *(*int32)(unsafe.Add(a, uint32(KF)+4))
	if avH != bFp {
		goto Im
	}
	avI = avG
In:
	*(*int32)(unsafe.Add(a, uint32(KF))) = avI
	avJ = 3
	sI = *(*int32)(unsafe.Add(a, uint32(h)+716))
	if uint32(sI) <= uint32(avJ) {
		goto Io
	}
	KG = sI
Ip:
	ke = sI
	KH = dI + sI<<3
Iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ke == KG {
		goto H4
	}
	avK = *(*int32)(unsafe.Add(a, uint32(KH)))
	if avK == 0 {
		goto Ir
	}
	if ke != 3 {
		sG = ke
		kd = avK
		goto Ik
	}
cQ:
	KJ = 4096
hY:
	bFr = int32(*(*uint8)(unsafe.Add(a, uint32(h)+740)))
	if bFr != 0 {
		sC = KJ
		sD = kb
		goto cO
	}
	goto hS
Ic:
	bFf = int32(*(*uint16)(unsafe.Add(a, uint32(h)+732)))
	if avw != bFf {
		KJ = sE
		goto hY
	}
	avx = int32(*(*uint16)(unsafe.Add(a, uint32(h)+734)))
	avy = avv + avx
	*(*uint16)(unsafe.Add(a, uint32(h)+736)) = uint16(avy)
	bFg = *(*int32)(unsafe.Add(a, uint32(h)+728))
	bFh = *(*int32)(unsafe.Add(a, uint32(avx+bFg)))
	*(*int32)(unsafe.Add(a, uint32(h)+732)) = bFh
	Kx = avy
	goto Id
Ie:
	avA = 0
	goto If
Ig:
	KA = avB
	goto Ih
Ij:
	KC = kc + 1
	*(*int32)(unsafe.Add(a, uint32(h)+716)) = KC
	if KC != 3 {
		kc = KC
		KB = KB + 8
		goto Ii
	}
	goto cQ
Il:
	bFm = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+740)) = uint8(bFm)
	sC = sH
	sD = kb
	goto cO
Im:
	bFq = *(*int32)(unsafe.Add(a, uint32(avH)+8))
	avI = bFq
	goto In
Io:
	KG = avJ
	goto Ip
Ir:
	KI = ke + 1
	*(*int32)(unsafe.Add(a, uint32(h)+716)) = KI
	if KI != 3 {
		ke = KI
		KH = KH + 8
		goto Iq
	}
	goto cQ
HH:
	KL = 0
	goto HI
HJ:
	avO = 1
	avP = avN + avO
	sK = au4
	sL = sJ + 12
	KM = KL
	KN = 0
Is:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sM = *(*int32)(unsafe.Add(a, uint32(sK-4)))
	if sM == 0 {
		goto It
	}
	bFu = *(*int32)(unsafe.Add(a, uint32(sM)+8))
	*(*int32)(unsafe.Add(a, uint32(sM)+8)) = KM
	*(*int32)(unsafe.Add(a, uint32(sL-4))) = sM
	KO = bFu
Iu:
	sN = *(*int32)(unsafe.Add(a, uint32(sK)))
	if sN == 0 {
		goto Iv
	}
	bFv = *(*int32)(unsafe.Add(a, uint32(sN)+8))
	*(*int32)(unsafe.Add(a, uint32(sN)+8)) = KO
	*(*int32)(unsafe.Add(a, uint32(sL))) = sN
	sO = bFv
Iw:
	avQ = 8
	avR = KN + 2
	if avP&-2 != avR {
		sK = sK + avQ
		sL = sL + avQ
		KM = sO
		KN = avR
		goto Is
	}
	if avP&avO == 0 {
		goto Ix
	}
	KP = sO
	avS = KN + 3
	goto HK
It:
	KO = KM
	goto Iu
Iv:
	sO = KO
	goto Iw
Ix:
	KQ = sO
	goto hV
HL:
	KQ = KP
	goto hV
HM:
	bFA = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+749)) = uint8(bFA)
	goto HN
Iy:
	m.StepsLeft = b - 1
	Fn10874(m, KT, 45)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
HO:
	avX = *(*int32)(unsafe.Add(a, uint32(sR)+108))
	KS = avX
Iz:
	q++
	if q&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sS = *(*int32)(unsafe.Add(a, uint32(KS)))
	bFG = *(*int32)(unsafe.Add(a, uint32(sS)+12))
	if bFG == 5 {
		goto IA
	}
IB:
	av5 = KS + 4
	if av5 != avX+avW<<2 {
		KS = av5
		goto Iz
	}
	goto HP
IA:
	dK = 0
IC:
	q++
	if q&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KT = dK & 255
	if 45 <= uint32(KT) {
		goto Iy
	}
	avY = 2
	KU = KT << (uint(avY) % 32)
	avZ = sS + 212 + KU
	bFH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(avZ)))))
	if bFH != avY {
		goto hZ
	}
	av0 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(avZ))), uint32(av0))
	KV = KU + (sS + 752)
	KW = *(*int32)(unsafe.Add(a, uint32(KV)))
	if KW == av0 {
		goto hZ
	}
	av1 = KU + (sS + 572)
	KX = *(*int32)(unsafe.Add(a, uint32(av1)))
	if KX == 0 {
		goto ID
	}
	bFI = *(*int32)(unsafe.Add(a, uint32(KX)+8))
	bFJ = *(*int32)(unsafe.Add(a, uint32(KW)+8))
	*(*int32)(unsafe.Add(a, uint32(KX)+8)) = bFJ
	bFK = *(*int32)(unsafe.Add(a, uint32(KV)))
	*(*int32)(unsafe.Add(a, uint32(bFK)+8)) = bFI
IE:
	*(*int32)(unsafe.Add(a, uint32(KV))) = 0
hZ:
	bcW = base.I64_extend_i32_u(dK)
	bFL = base.B2i32(63 < uint32(dK))
	if 63 < uint32(dK) {
		goto IF
	}
	bcX = 63
IG:
	if 63 < uint32(dK) {
		goto IH
	}
	av2 = 63
II:
	av3 = dK
	A1 = bcW
IJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A1 == bcX {
		goto IK
	}
	av4 = av3 + 1
	if int64(2)<<(uint(A1)%64)&34634276256694 == 0 {
		av3 = av4
		A1 = A1 + 1
		goto IJ
	}
	KY = av4
IL:
	if KY != 64 {
		dK = KY
		goto IC
	}
	goto IB
ID:
	*(*int32)(unsafe.Add(a, uint32(av1))) = KW
	goto IE
IF:
	bcX = bcW
	goto IG
IH:
	av2 = dK
	goto II
IK:
	KY = av2 + 1
	goto IL
HZ:
	m.StepsLeft = b - 1
	Fn10874(m, K1, 3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
HS:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
HR:
	m.StepsLeft = b - 1
	Fn10874(m, sT, 3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
HT:
	bFO = 1
	*(*uint8)(unsafe.Add(a, uint32(aS)+572)) = uint8(bFO)
	goto aF
HU:
	bFT = *(*int32)(unsafe.Add(a, uint32(awd)+8))
	awe = bFT
	goto HV
HW:
	K1 = awf
	goto HX
H0:
	K3 = kf + 1
	*(*int32)(unsafe.Add(a, uint32(aS)+548)) = K3
	if K3 != 3 {
		kf = K3
		K2 = K2 + 8
		goto HY
	}
	goto aF
hX:
	s4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if s4 == 0 {
		goto aa
	}
	Lj = *(*int32)(unsafe.Add(a, uint32(h)+688))
	if Lj == 0 {
		goto IM
	}
	bGk = *(*int32)(unsafe.Add(a, uint32(Lj)+8))
	awz = 0
	*(*int32)(unsafe.Add(a, uint32(Lj)+8)) = awz
	*(*int32)(unsafe.Add(a, uint32(h)+688)) = awz
	Lk = bGk
IN:
	awA = s4 + 4
	bGl = *(*int32)(unsafe.Add(a, uint32(s4)))
	awB = int32(uint32(bGl) >> 1)
	if awB != 0 {
		goto IO
	}
	Lo = Lk
	awG = 1
IP:
	awH = awG << 2
	ta = *(*int32)(unsafe.Add(a, uint32(au5+awH)))
	if ta == 0 {
		goto IQ
	}
	bGo = *(*int32)(unsafe.Add(a, uint32(ta)+8))
	*(*int32)(unsafe.Add(a, uint32(ta)+8)) = Lo
	*(*int32)(unsafe.Add(a, uint32(awH+awA))) = ta
	Lp = bGo
h0:
	Lq = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if Lq == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Lq)+8)) = Lp
	*(*int32)(unsafe.Add(a, uint32(awA))) = Lq
	goto aa
IR:
	zj = Lf
	goto aA
IS:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
H1:
	bFZ = *(*int32)(unsafe.Add(a, uint32(c)))
	awg = *(*int32)(unsafe.Add(a, uint32(K5)+24))
	if awg != 0 {
		goto IT
	}
IU:
	awh = K4 & -1048576
	bF0 = *(*int32)(unsafe.Add(a, uint32(awh)))
	if bF0 == 0 {
		goto IV
	}
IW:
	m.StepsLeft = b - 1
	Fn1062(m, K5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K4)+40)) = 0
	bF4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+744)))
	kg = bF4
	goto H2
IT:
	m.StepsLeft = b - 1
	Fn1062(m, awg)
	a = m.M
	b = m.StepsLeft
	goto IU
IV:
	awi = *(*int32)(unsafe.Add(a, uint32(awh)+32))
	bF1 = *(*int32)(unsafe.Add(a, uint32(bFZ)+856))
	if bF1 == 5 {
		goto IX
	}
IY:
	bF3 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(awi)+48)), base.Ui32(int32(40))))
	goto IW
IX:
	bF2 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(awi)+56)), base.Ui32(int32(40))))
	goto IY
H3:
	bF5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+740)))
	if bF5 == 0 {
		goto e
	}
	awj = *(*int32)(unsafe.Add(a, uint32(h)+724))
	bF6 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+736)))
	sZ = awj + bF6
	*(*uint16)(unsafe.Add(a, uint32(h)+736)) = uint16(sZ)
	awk = sZ & 65535
	if uint32(awk) <= 4095 {
		goto IZ
	}
	K6 = sZ
I0:
	if K6&65535 != 4096 {
		Li = K6
		goto h1
	}
	bGa = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+740)) = uint8(bGa)
	K7 = *(*int32)(unsafe.Add(a, uint32(h)+716))
	if 3 <= uint32(K7) {
		z8 = K7
		goto am
	}
	K8 = dI + K7<<3
	awn = *(*int32)(unsafe.Add(a, uint32(K8)))
	bGb = *(*int32)(unsafe.Add(a, uint32(K8)+4))
	if awn == bGb {
		goto I1
	}
	bGc = *(*int32)(unsafe.Add(a, uint32(awn)+8))
	awo = bGc
I2:
	*(*int32)(unsafe.Add(a, uint32(K8))) = awo
	awp = 3
	s0 = *(*int32)(unsafe.Add(a, uint32(h)+716))
	if uint32(s0) <= uint32(awp) {
		goto I3
	}
	K9 = s0
I4:
	kh = s0
	La = dI + s0<<3
I5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kh == K9 {
		zj = K9
		goto aA
	}
	awq = *(*int32)(unsafe.Add(a, uint32(La)))
	if awq == 0 {
		goto I6
	}
	if kh == 3 {
		goto cR
	}
	s1 = kh
	ki = awq
I7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 3 <= uint32(s1) {
		z8 = s1
		goto am
	}
	bGd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+740)))
	if bGd != 0 {
		goto IS
	}
	awr = int32(*(*uint8)(unsafe.Add(a, uint32(ki)+4)))
	*(*int32)(unsafe.Add(a, uint32(h)+728)) = ki
	aws = int32(*(*uint8)(unsafe.Add(a, uint32(awr)+uint32(_consts[34]))))
	*(*int32)(unsafe.Add(a, uint32(h)+724)) = aws
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(awr)+uint32(_consts[86]))))
	*(*int32)(unsafe.Add(a, uint32(h)+720)) = s2
	Lc = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*uint16)(unsafe.Add(a, uint32(h)+736)) = uint16(s2)
	*(*int32)(unsafe.Add(a, uint32(h)+732)) = Lc
	if Lc&65535 != s2 {
		goto I8
	}
	awt = int32(uint32(Lc) >> 16)
	Ld = aws + awt
	*(*uint16)(unsafe.Add(a, uint32(h)+736)) = uint16(Ld)
	bGf = *(*int32)(unsafe.Add(a, uint32(awt+ki)))
	bGg = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+740)) = uint8(bGg)
	*(*int32)(unsafe.Add(a, uint32(h)+732)) = bGf
	if Ld&65535 != 4096 {
		sX = Ld
		sY = kg
		goto cP
	}
	awu = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+740)) = uint8(awu)
	Le = dI + s1<<3
	awv = *(*int32)(unsafe.Add(a, uint32(Le)))
	bGh = *(*int32)(unsafe.Add(a, uint32(Le)+4))
	if awv != bGh {
		goto I9
	}
	aww = awu
Ja:
	*(*int32)(unsafe.Add(a, uint32(Le))) = aww
	awx = 3
	s3 = *(*int32)(unsafe.Add(a, uint32(h)+716))
	if uint32(s3) <= uint32(awx) {
		goto Jb
	}
	Lf = s3
Jc:
	kj = s3
	Lg = dI + s3<<3
Jd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kj == Lf {
		goto IR
	}
	awy = *(*int32)(unsafe.Add(a, uint32(Lg)))
	if awy == 0 {
		goto Je
	}
	if kj != 3 {
		s1 = kj
		ki = awy
		goto I7
	}
cR:
	Li = 4096
h1:
	bGj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+740)))
	if bGj != 0 {
		sX = Li
		sY = kg
		goto cP
	}
	goto hX
IZ:
	bF7 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+732)))
	if awk != bF7 {
		Li = sZ
		goto h1
	}
	awl = int32(*(*uint16)(unsafe.Add(a, uint32(h)+734)))
	awm = awj + awl
	*(*uint16)(unsafe.Add(a, uint32(h)+736)) = uint16(awm)
	bF8 = *(*int32)(unsafe.Add(a, uint32(h)+728))
	bF9 = *(*int32)(unsafe.Add(a, uint32(awl+bF8)))
	*(*int32)(unsafe.Add(a, uint32(h)+732)) = bF9
	K6 = awm
	goto I0
I1:
	awo = 0
	goto I2
I3:
	K9 = awp
	goto I4
I6:
	Lb = kh + 1
	*(*int32)(unsafe.Add(a, uint32(h)+716)) = Lb
	if Lb != 3 {
		kh = Lb
		La = La + 8
		goto I5
	}
	goto cR
I8:
	bGe = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+740)) = uint8(bGe)
	sX = s2
	sY = kg
	goto cP
I9:
	bGi = *(*int32)(unsafe.Add(a, uint32(awv)+8))
	aww = bGi
	goto Ja
Jb:
	Lf = awx
	goto Jc
Je:
	Lh = kj + 1
	*(*int32)(unsafe.Add(a, uint32(h)+716)) = Lh
	if Lh != 3 {
		kj = Lh
		Lg = Lg + 8
		goto Jd
	}
	goto cR
IM:
	Lk = 0
	goto IN
IO:
	awC = 1
	awD = awB + awC
	s5 = au4
	s6 = s4 + 12
	Ll = Lk
	Lm = 0
Jf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(s5-4)))
	if s7 == 0 {
		goto Jg
	}
	bGm = *(*int32)(unsafe.Add(a, uint32(s7)+8))
	*(*int32)(unsafe.Add(a, uint32(s7)+8)) = Ll
	*(*int32)(unsafe.Add(a, uint32(s6-4))) = s7
	Ln = bGm
Jh:
	s8 = *(*int32)(unsafe.Add(a, uint32(s5)))
	if s8 == 0 {
		goto Ji
	}
	bGn = *(*int32)(unsafe.Add(a, uint32(s8)+8))
	*(*int32)(unsafe.Add(a, uint32(s8)+8)) = Ln
	*(*int32)(unsafe.Add(a, uint32(s6))) = s8
	s9 = bGn
Jj:
	awE = 8
	awF = Lm + 2
	if awD&-2 != awF {
		s5 = s5 + awE
		s6 = s6 + awE
		Ll = s9
		Lm = awF
		goto Jf
	}
	if awD&awC == 0 {
		goto Jk
	}
	Lo = s9
	awG = Lm + 3
	goto IP
Jg:
	Ln = Ll
	goto Jh
Ji:
	s9 = Ln
	goto Jj
Jk:
	Lp = s9
	goto h0
IQ:
	Lp = Lo
	goto h0
Hp:
	bGr = *(*int32)(unsafe.Add(a, uint32(C)+2384))
	bGs = int32(*(*uint8)(unsafe.Add(a, uint32(bGr+awK-1))))
	awL = bGs
	goto Hq
Jl:
	awU = *(*int32)(unsafe.Add(a, uint32(C)+2388))
	if awU == 0 {
		goto Jm
	}
	LM = awU
Jn:
	bGM = *(*int32)(unsafe.Add(a, uint32(C)+2384))
	bGN = int32(*(*uint8)(unsafe.Add(a, uint32(bGM+LM-1))))
	if bGN != 0 {
		goto ab
	}
	aw2 = LM
Jo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bGO = *(*int32)(unsafe.Add(a, uint32(C)+2400))
	bGP = *(*int32)(unsafe.Add(a, uint32(C)+2404))
	bGQ = *(*int32)(unsafe.Add(a, uint32(C)+2384))
	aw3 = 1
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(bGQ+aw2-aw3))))
	*(*uint8)(unsafe.Add(a, uint32(bGO+bGP))) = uint8(fm)
	bGR = *(*int32)(unsafe.Add(a, uint32(C)+2404))
	*(*int32)(unsafe.Add(a, uint32(C)+2404)) = bGR + aw3
	bGS = m.G0
	km = bGS - 16
	m.G0 = km
	m.StepsLeft = b - 1
	bGT = Fn914(m, 25349928, km)
	a = m.M
	b = m.StepsLeft
	if uint32(fm) < 127 {
		goto Jp
	}
	m.StepsLeft = b - 1
	Fn10874(m, fm, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Jq:
	awT = 0
	m.StepsLeft = b - 1
	Fn10874(m, awT, awT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Jr:
	awS = 0
	m.StepsLeft = b - 1
	Fn10874(m, awS, awS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Hr:
	cvJ = int64(*(*int32)(unsafe.Add(a, uint32(kk)+8)))
	cvK = *(*int64)(unsafe.Add(a, uint32(kk)))
	bcY = cvJ + cvK*1000000000
	awM = i - -64 + gE<<3
	ab2 = *(*int64)(unsafe.Add(a, uint32(awM)))
	if uint64(bcY) < uint64(ab2) {
		goto Js
	}
	A2 = bcY
Jt:
	if gE != 0 {
		goto Ju
	}
	*(*int64)(unsafe.Add(a, uint32(i)+1088)) = A2
	awO = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if awO == 0 {
		goto Jq
	}
	*(*int32)(unsafe.Add(a, uint32(i)+2244)) = awO - 1
	cvL = *(*int64)(unsafe.Add(a, uint32(i)+64))
	ab3 = cvL
Jv:
	bcZ = 9223372036854775807
	A3 = A2 - ab3
	if uint64(bcZ) <= uint64(A3) {
		goto Jw
	}
	bc0 = A3
Jx:
	if 0 < A3 {
		goto Jy
	}
	bc1 = A3
Jz:
	if uint64(ab3) < uint64(A2) {
		goto JA
	}
	ab4 = bc1
JB:
	awP = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if awP != 0 {
		goto JC
	}
JD:
	*(*int64)(unsafe.Add(a, uint32(awM))) = 0
	awR = i + gE<<3
	cvN = *(*int64)(unsafe.Add(a, uint32(awR)+1104))
	*(*int64)(unsafe.Add(a, uint32(awR)+1104)) = cvN + ab4
	m.G0 = kk + 16
	goto Jl
Js:
	bGv = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2308)) = uint8(bGv)
	A2 = ab2
	goto Jt
Ju:
	awN = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if awN == 0 {
		goto Jr
	}
	*(*int32)(unsafe.Add(a, uint32(i)+2244)) = awN - 1
	ab3 = ab2
	goto Jv
Jw:
	bc0 = bcZ
	goto Jx
Jy:
	bc1 = int64(-9223372036854775807 - 1)
	goto Jz
JA:
	ab4 = bc0
	goto JB
JC:
	bGw = *(*int32)(unsafe.Add(a, uint32(i)+48))
	awQ = bGw + awP*2176 + gE<<3 - 2072
	cvM = *(*int64)(unsafe.Add(a, uint32(awQ)))
	*(*int64)(unsafe.Add(a, uint32(awQ))) = cvM + ab4
	goto JD
ab:
	bG0 = m.G0
	kn = bG0 - 16
	m.G0 = kn
	switch int32(-49) {
	case 0:
		goto JE
	case 1:
		gF = 128
		goto cS
	default:
	}
	axd = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if axd != 0 {
		goto JF
	}
	axe = 127
JG:
	bG3 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	ko = bG3
JH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(ko) {
		goto JI
	}
	axf = ko << 4
	bG4 = int32(*(*uint8)(unsafe.Add(a, uint32(axf)+uint32(_consts[61]))))
	if bG4 == axe {
		gF = ko
		goto cS
	}
	axg = int32(*(*uint8)(unsafe.Add(a, uint32(axf)+uint32(_consts[62]))))
	if axg != 127 {
		ko = axg
		goto JH
	}
	m.StepsLeft = b - 1
	bG5 = Fn3719(m, 17)
	a = m.M
	b = m.StepsLeft
	axh = 66
	axi = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if axi == 0 {
		LN = axh
		goto h2
	}
	bG6 = *(*int32)(unsafe.Add(a, uint32(i)+2240))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(bG6+axi-1))))
	if base.B2i32(kp == 0)|base.B2i32(kp == 127) != 0 {
		LN = axh
		goto h2
	}
	if 127 <= uint32(kp) {
		goto JJ
	}
	bG7 = int32(*(*uint8)(unsafe.Add(a, uint32(kp<<4)+uint32(_consts[63]))))
	LN = bG7
h2:
	m.StepsLeft = b - 1
	bG8 = Fn3719(m, LN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(kn)+4)) = bG8
	*(*int32)(unsafe.Add(a, uint32(kn))) = bG5
	m.StepsLeft = b - 1
	bG9 = Fn10873(m, 8451942, kn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bG9
	base.Wasm_trap_unreachable()
	for {
	}
Jm:
	awV = *(*int32)(unsafe.Add(a, uint32(C)+2404))
	if awV == 0 {
		goto ab
	}
	bGx = *(*int32)(unsafe.Add(a, uint32(C)+2400))
	bGy = int32(*(*uint8)(unsafe.Add(a, uint32(bGx+awV-1))))
	if bGy != 128 {
		goto ab
	}
	bGz = m.G0
	bT = bGz - 16
	m.G0 = bT
	awW = *(*int32)(unsafe.Add(a, uint32(i)+2260))
	if awW != 0 {
		goto JK
	}
	awZ = 0
	m.StepsLeft = b - 1
	Fn10874(m, awZ, awZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
JL:
	aw1 = *(*int32)(unsafe.Add(a, uint32(C)+2388))
	if aw1 == 0 {
		goto ab
	}
	LM = aw1
	goto Jn
h3:
	m.StepsLeft = b - 1
	Fn10874(m, aw0, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
JK:
	LI = awW - 1
	*(*int32)(unsafe.Add(a, uint32(i)+2260)) = LI
	if LI == 0 {
		goto h4
	}
	LJ = LI
JM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bGA = *(*int32)(unsafe.Add(a, uint32(i)+2256))
	LK = int32(*(*uint8)(unsafe.Add(a, uint32(bGA+LJ-1))))
	if uint32((LK-127)&255) < 2 {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(i)+2260)) = LJ - 1
	if LK != 0 {
		goto JN
	}
	bc2 = *(*int64)(unsafe.Add(a, uint32(i)+1088))
	m.StepsLeft = b - 1
	bGB = Fn914(m, 25349928, bT)
	a = m.M
	b = m.StepsLeft
	cvO = *(*int64)(unsafe.Add(a, uint32(i)+1096))
	bc3 = 9223372036854775807
	cvP = int64(*(*int32)(unsafe.Add(a, uint32(bT)+8)))
	cvQ = *(*int64)(unsafe.Add(a, uint32(bT)))
	bc4 = cvP + cvQ*1000000000
	A4 = bc4 - bc2
	if uint64(bc3) <= uint64(A4) {
		goto JO
	}
	bc5 = A4
JP:
	if 0 < A4 {
		goto JQ
	}
	bc6 = A4
JR:
	if uint64(bc2) < uint64(bc4) {
		goto JS
	}
	bc7 = bc6
JT:
	*(*int64)(unsafe.Add(a, uint32(i)+1096)) = cvO + bc7
	awX = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if awX == 0 {
		goto JU
	}
	bGE = *(*int32)(unsafe.Add(a, uint32(i)+2240))
	bGF = int32(*(*uint8)(unsafe.Add(a, uint32(bGE+awX-1))))
	m.StepsLeft = b - 1
	bGG = Fn914(m, 25349928, bT)
	a = m.M
	b = m.StepsLeft
	cvT = int64(*(*int32)(unsafe.Add(a, uint32(bT)+8)))
	cvU = *(*int64)(unsafe.Add(a, uint32(bT)))
	ab5 = cvT + cvU*1000000000
	kl = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if bGF == 127 {
		goto JV
	}
	if kl == 0 {
		goto JW
	}
	bGH = *(*int32)(unsafe.Add(a, uint32(i)+2240))
	LL = int32(*(*uint8)(unsafe.Add(a, uint32(bGH+kl-1))))
	if 127 <= uint32(LL) {
		aw0 = LL
		goto h3
	}
	bc8 = *(*int64)(unsafe.Add(a, uint32(i - -64 + LL<<3)))
	if uint64(bc8) <= uint64(ab5) {
		goto JX
	}
	bGI = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2308)) = uint8(bGI)
	tc = kl
	A5 = bc8
cT:
	bGJ = *(*int32)(unsafe.Add(a, uint32(i)+2240))
	bGK = 0
	*(*uint8)(unsafe.Add(a, uint32(bGJ+tc))) = uint8(bGK)
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = A5
	bGL = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	*(*int32)(unsafe.Add(a, uint32(i)+2244)) = bGL + 1
JY:
	awY = *(*int32)(unsafe.Add(a, uint32(i)+2260))
	if awY != 0 {
		LJ = awY
		goto JM
	}
h4:
	m.G0 = bT + 16
	goto JL
JN:
	m.StepsLeft = b - 1
	Fn3730(m, i, LK)
	a = m.M
	b = m.StepsLeft
	goto JY
JO:
	bc5 = bc3
	goto JP
JQ:
	bc6 = int64(-9223372036854775807 - 1)
	goto JR
JS:
	bc7 = bc5
	goto JT
JU:
	m.StepsLeft = b - 1
	bGC = Fn914(m, 25349928, bT)
	a = m.M
	b = m.StepsLeft
	cvR = int64(*(*int32)(unsafe.Add(a, uint32(bT)+8)))
	cvS = *(*int64)(unsafe.Add(a, uint32(bT)))
	bGD = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	tc = bGD
	A5 = cvR + cvS*1000000000
	goto cT
JV:
	tc = kl
	A5 = ab5
	goto cT
JW:
	aw0 = 127
	goto h3
JX:
	tc = kl
	A5 = ab5
	goto cT
JZ:
	bGW = *(*int32)(unsafe.Add(a, uint32(C)+2400))
	bGX = *(*int32)(unsafe.Add(a, uint32(C)+2404))
	bGY = 128
	*(*uint8)(unsafe.Add(a, uint32(bGW+bGX))) = uint8(bGY)
	bGZ = *(*int32)(unsafe.Add(a, uint32(C)+2404))
	*(*int32)(unsafe.Add(a, uint32(C)+2404)) = bGZ + 1
	goto ab
J0:
	axc = *(*int32)(unsafe.Add(a, uint32(C)+2388))
	if axc != 0 {
		aw2 = axc
		goto Jo
	}
	goto JZ
J1:
	axb = 0
	m.StepsLeft = b - 1
	Fn10874(m, axb, axb)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J2:
	axa = 0
	m.StepsLeft = b - 1
	Fn10874(m, axa, axa)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Jp:
	cvV = int64(*(*int32)(unsafe.Add(a, uint32(km)+8)))
	cvW = *(*int64)(unsafe.Add(a, uint32(km)))
	bc9 = cvV + cvW*1000000000
	aw4 = i - -64 + fm<<3
	ab6 = *(*int64)(unsafe.Add(a, uint32(aw4)))
	if uint64(bc9) < uint64(ab6) {
		goto J3
	}
	A6 = bc9
J4:
	if fm != 0 {
		goto J5
	}
	*(*int64)(unsafe.Add(a, uint32(i)+1088)) = A6
	aw6 = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if aw6 == 0 {
		goto J1
	}
	*(*int32)(unsafe.Add(a, uint32(i)+2244)) = aw6 - 1
	cvX = *(*int64)(unsafe.Add(a, uint32(i)+64))
	ab7 = cvX
J6:
	bda = 9223372036854775807
	A7 = A6 - ab7
	if uint64(bda) <= uint64(A7) {
		goto J7
	}
	bdb = A7
J8:
	if 0 < A7 {
		goto J9
	}
	bdc = A7
Ka:
	if uint64(ab7) < uint64(A6) {
		goto Kb
	}
	ab8 = bdc
Kc:
	aw7 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if aw7 != 0 {
		goto Kd
	}
Ke:
	*(*int64)(unsafe.Add(a, uint32(aw4))) = 0
	aw9 = i + fm<<3
	cvZ = *(*int64)(unsafe.Add(a, uint32(aw9)+1104))
	*(*int64)(unsafe.Add(a, uint32(aw9)+1104)) = cvZ + ab8
	m.G0 = km + 16
	goto J0
J3:
	bGU = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2308)) = uint8(bGU)
	A6 = ab6
	goto J4
J5:
	aw5 = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if aw5 == 0 {
		goto J2
	}
	*(*int32)(unsafe.Add(a, uint32(i)+2244)) = aw5 - 1
	ab7 = ab6
	goto J6
J7:
	bdb = bda
	goto J8
J9:
	bdc = int64(-9223372036854775807 - 1)
	goto Ka
Kb:
	ab8 = bdb
	goto Kc
Kd:
	bGV = *(*int32)(unsafe.Add(a, uint32(i)+48))
	aw8 = bGV + aw7*2176 + fm<<3 - 2072
	cvY = *(*int64)(unsafe.Add(a, uint32(aw8)))
	*(*int64)(unsafe.Add(a, uint32(aw8))) = cvY + ab8
	goto Ke
Kf:
	bHa = m.G0
	dL = bHa - 16
	m.G0 = dL
	axj = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if axj == 0 {
		goto Kg
	}
	bHd = *(*int32)(unsafe.Add(a, uint32(i)+2240))
	bHe = int32(*(*uint8)(unsafe.Add(a, uint32(bHd+axj-1))))
	m.StepsLeft = b - 1
	bHf = Fn914(m, 25349928, dL)
	a = m.M
	b = m.StepsLeft
	cv2 = int64(*(*int32)(unsafe.Add(a, uint32(dL)+8)))
	cv3 = *(*int64)(unsafe.Add(a, uint32(dL)))
	ab9 = cv2 + cv3*1000000000
	axk = 127
	kq = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if bHe == axk {
		goto Kh
	}
	if kq == 0 {
		axl = axk
		goto h5
	}
	bHg = *(*int32)(unsafe.Add(a, uint32(i)+2240))
	LO = int32(*(*uint8)(unsafe.Add(a, uint32(bHg+kq-1))))
	if 127 <= uint32(LO) {
		axl = LO
		goto h5
	}
	bdd = *(*int64)(unsafe.Add(a, uint32(i - -64 + LO<<3)))
	if uint64(bdd) <= uint64(ab9) {
		goto Ki
	}
	bHh = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2308)) = uint8(bHh)
	td = kq
	A8 = bdd
cU:
	bHi = *(*int32)(unsafe.Add(a, uint32(i)+2240))
	*(*uint8)(unsafe.Add(a, uint32(bHi+td))) = uint8(gF)
	bHj = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	*(*int32)(unsafe.Add(a, uint32(i)+2244)) = bHj + 1
	if 127 <= uint32(gF) {
		goto Kj
	}
	*(*int64)(unsafe.Add(a, uint32(i+gF<<3)+64)) = A8
	m.G0 = dL + 16
	bHk = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(C)+3188)), base.Ui32(int32(1))))
	axm = *(*int32)(unsafe.Add(a, uint32(C)+112))
	axn = axm << 2
	kr = *(*int32)(unsafe.Add(a, uint32(C)+108))
	if axm == 0 {
		ks = kr
		goto h6
	}
	bHl = *(*int32)(unsafe.Add(a, uint32(kr)))
	bHm = *(*int32)(unsafe.Add(a, uint32(bHl)+12))
	if bHm != 0 {
		ks = kr
		goto h6
	}
	LP = axn - 4
	axo = kr
Kk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if LP == 0 {
		goto cV
	}
	axp = 4
	LQ = axo + axp
	bHn = *(*int32)(unsafe.Add(a, uint32(LQ)))
	bHo = *(*int32)(unsafe.Add(a, uint32(bHn)+12))
	if bHo == 0 {
		LP = LP - axp
		axo = LQ
		goto Kk
	}
	ks = LQ
h6:
	axq = kr + axn
	if ks == axq {
		goto cV
	}
	bHp = m.G1
	bHq = *(*int32)(unsafe.Add(a, uint32(ks)))
	axr = ks
	kt = bHq
Kl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bHr = int32(*(*uint8)(unsafe.Add(a, uint32(kt)+16)))
	axs = 1
	if uint32((bHr-axs)&255) <= uint32(axs) {
		goto h7
	}
	axt = *(*int32)(unsafe.Add(a, uint32(kt)+1752))
	axu = axt
	te = axt
Km:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bHs = *(*int32)(unsafe.Add(a, uint32(kt)+1756))
	if uint32(axu+bHs<<2) <= uint32(te) {
		goto h7
	}
	LR = *(*int32)(unsafe.Add(a, uint32(te)))
	axv = *(*int32)(unsafe.Add(a, uint32(LR)+60))
	tf = axv
	axw = axv
Kn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bHt = *(*int32)(unsafe.Add(a, uint32(LR)+64))
	if uint32(tf) < uint32(axw+bHt<<2) {
		goto Ko
	}
Kp:
	axX = te + 4
	axY = *(*int32)(unsafe.Add(a, uint32(kt)+1752))
	if uint32(axY) <= uint32(axX) {
		axu = axY
		te = axX
		goto Km
	}
h7:
	ti = axr + 4
Kq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ti == axq {
		goto cV
	}
	axZ = *(*int32)(unsafe.Add(a, uint32(ti)))
	ax0 = ti + 4
	bHP = *(*int32)(unsafe.Add(a, uint32(axZ)+12))
	if bHP == 0 {
		ti = ax0
		goto Kq
	}
	axr = ax0 - 4
	kt = axZ
	goto Kl
JI:
	m.StepsLeft = b - 1
	Fn10874(m, ko, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	m.G0 = kn + 16
	goto Kf
JE:
	gF = 127
	goto cS
JF:
	bG1 = *(*int32)(unsafe.Add(a, uint32(i)+2240))
	bG2 = int32(*(*uint8)(unsafe.Add(a, uint32(bG1+axd-1))))
	axe = bG2
	goto JG
JJ:
	m.StepsLeft = b - 1
	Fn10874(m, kp, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Kj:
	m.StepsLeft = b - 1
	Fn10874(m, gF, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h5:
	m.StepsLeft = b - 1
	Fn10874(m, axl, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Kg:
	m.StepsLeft = b - 1
	bHb = Fn914(m, 25349928, dL)
	a = m.M
	b = m.StepsLeft
	cv0 = int64(*(*int32)(unsafe.Add(a, uint32(dL)+8)))
	cv1 = *(*int64)(unsafe.Add(a, uint32(dL)))
	bHc = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	td = bHc
	A8 = cv0 + cv1*1000000000
	goto cU
Kh:
	td = kq
	A8 = ab9
	goto cU
Ki:
	td = kq
	A8 = ab9
	goto cU
cV:
	bHQ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(C)+3188)), base.Ui32(int32(1))))
	ax1 = *(*int32)(unsafe.Add(a, uint32(C)+2388))
	if ax1 != 0 {
		goto Kr
	}
	ax2 = 127
Ks:
	gH = ax2 & 255
	bHT = m.G0
	kx = bHT - 16
	m.G0 = kx
	m.StepsLeft = b - 1
	bHU = Fn914(m, 25349928, kx)
	a = m.M
	b = m.StepsLeft
	if uint32(gH) < 127 {
		goto Kt
	}
	m.StepsLeft = b - 1
	Fn10874(m, gH, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ko:
	bHu = *(*int32)(unsafe.Add(a, uint32(tf)))
	axx = *(*int32)(unsafe.Add(a, uint32(bHu)+72))
	if axx == 0 {
		goto m
	}
	axy = *(*int32)(unsafe.Add(a, uint32(axx+56)))
	gG = *(*int32)(unsafe.Add(a, uint32(axy)+852))
	if gG == 0 {
		goto m
	}
	ku = axy + 852
	kv = gG & -1048576
	bHv = *(*int32)(unsafe.Add(a, uint32(kv)))
	if bHv != 0 {
		goto aG
	}
	LS = *(*int32)(unsafe.Add(a, uint32(kv)+32))
	bHw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(LS)+8))))
	if bHw == 0 {
		goto aG
	}
	bHx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kv+int32(uint32(gG)>>6)&16380-192)))))
	if int32(uint32(bHx)>>(uint(int32(uint32(gG)>>3))%32))&1 != 0 {
		goto aG
	}
	bHy = int32(*(*uint8)(unsafe.Add(a, uint32(LS)+16)))
	if bHy == 1 {
		goto Ku
	}
Kv:
	bHC = *(*int32)(unsafe.Add(a, uint32(LS)+4))
	bHD = int32(*(*uint8)(unsafe.Add(a, uint32(gG&-4096)+4)))
	bHE = *(*int32)(unsafe.Add(a, uint32(bHD<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, bHC, gG, bHE)
	a = m.M
	b = m.StepsLeft
aG:
	axz = 0
	*(*int32)(unsafe.Add(a, uint32(ku))) = axz
	a8 = *(*int32)(unsafe.Add(a, uint32(kv)))
	if a8 == axz {
		goto m
	}
	bHF = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+273)))
	if bHF != 1 {
		goto m
	}
	bHG = *(*int32)(unsafe.Add(a, uint32(a8)+156))
	if ku == bHG {
		goto Kw
	}
	bHH = *(*int32)(unsafe.Add(a, uint32(a8)+140))
	if bHH == 0 {
		goto m
	}
	kw = *(*int32)(unsafe.Add(a, uint32(a8)+136))
	axA = -2
	axB = ku * -480352335
	if uint32(axB) <= 1 {
		goto Kx
	}
	tg = axB & axA
Ky:
	axC = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+128)))
	axD = int32(uint32(tg) >> (uint(axC) % 32))
	axE = axD << 2
	axF = kw + axE
	LT = *(*int32)(unsafe.Add(a, uint32(axF)))
	if LT == 0 {
		goto m
	}
	axG = 32 - axC
	if kw != 0 {
		goto Kz
	}
	axH = 0
KA:
	axI = kw + axH<<2
	if tg == LT&-2 {
		goto KB
	}
KC:
	axJ = -1
	axK = int32(int64(axJ<<(uint(axG)%32)) ^ int64(axJ))
	axL = axK & (axD + 1)
	axM = kw + axL<<2
	axN = *(*int32)(unsafe.Add(a, uint32(axM)))
	if axN == 0 {
		goto m
	}
	LU = axN
	LV = axL
	LW = 2
	axO = axM
KD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tg == LU&-2 {
		goto KE
	}
KF:
	axP = (LV + LW) & axK
	axQ = kw + axP<<2
	axR = *(*int32)(unsafe.Add(a, uint32(axQ)))
	if axR != 0 {
		LU = axR
		LV = axP
		LW = LW + 1
		axO = axQ
		goto KD
	}
m:
	axV = tf + 4
	axW = *(*int32)(unsafe.Add(a, uint32(LR)+60))
	if uint32(axW) <= uint32(axV) {
		tf = axV
		axw = axW
		goto Kn
	}
	goto Kp
Ku:
	bHz = *(*int32)(unsafe.Add(a, uint32(kv)+4))
	bHA = *(*int32)(unsafe.Add(a, uint32(bHz)+68))
	bHB = *(*int32)(unsafe.Add(a, uint32(bHp+172)))
	if bHA != bHB {
		goto aG
	}
	goto Kv
Kw:
	*(*int32)(unsafe.Add(a, uint32(a8)+156)) = 0
	goto m
Kx:
	tg = axA
	goto Ky
Kz:
	axH = int32(1) << (uint(axG) % 32)
	goto KA
h8:
	if uint32(LX) < 2 {
		goto m
	}
	if LX&1 != 0 {
		goto KG
	}
	*(*int32)(unsafe.Add(a, uint32(LY))) = 0
KH:
	bHL = *(*int32)(unsafe.Add(a, uint32(a8)+140))
	axT = 1
	axU = bHL - axT
	*(*int32)(unsafe.Add(a, uint32(a8)+140)) = axU
	bHM = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+128)))
	bHN = *(*int32)(unsafe.Add(a, uint32(a8)+136))
	if bHN != 0 {
		goto KI
	}
	th = 0
KJ:
	if base.B2i32(uint32(th) < 5)|base.B2i32(uint32(int32(uint32(th)>>2)) < uint32(axU)) != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	bHO = Fn1135(m, a8+128, int32(uint32(th)>>1))
	a = m.M
	b = m.StepsLeft
	goto m
KB:
	bHI = *(*int32)(unsafe.Add(a, uint32(axI+axE)))
	if bHI == ku {
		LX = LT
		LY = axF
		goto h8
	}
	goto KC
KE:
	bHJ = *(*int32)(unsafe.Add(a, uint32(axI+LV<<2)))
	if bHJ == ku {
		LX = LU
		LY = axO
		goto h8
	}
	goto KF
KG:
	axS = 1
	*(*int32)(unsafe.Add(a, uint32(LY))) = axS
	bHK = *(*int32)(unsafe.Add(a, uint32(a8)+144))
	*(*int32)(unsafe.Add(a, uint32(a8)+144)) = bHK + axS
	goto KH
KI:
	th = axT << (uint(32-bHM) % 32)
	goto KJ
Kr:
	bHR = *(*int32)(unsafe.Add(a, uint32(C)+2384))
	bHS = int32(*(*uint8)(unsafe.Add(a, uint32(bHR+ax1-1))))
	ax2 = bHS
	goto Ks
KK:
	bHX = *(*int32)(unsafe.Add(a, uint32(C)+2388))
	if bHX != 0 {
		goto aH
	}
	ayb = *(*int32)(unsafe.Add(a, uint32(C)+2404))
	if ayb == 0 {
		goto aH
	}
	bHY = *(*int32)(unsafe.Add(a, uint32(C)+2400))
	bHZ = int32(*(*uint8)(unsafe.Add(a, uint32(bHY+ayb-1))))
	if bHZ != 128 {
		goto aH
	}
	bH0 = m.G0
	bU = bH0 - 16
	m.G0 = bU
	ayc = *(*int32)(unsafe.Add(a, uint32(i)+2260))
	if ayc != 0 {
		goto KL
	}
	ayf = 0
	m.StepsLeft = b - 1
	Fn10874(m, ayf, ayf)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
KM:
	aya = 0
	m.StepsLeft = b - 1
	Fn10874(m, aya, aya)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
KN:
	ax9 = 0
	m.StepsLeft = b - 1
	Fn10874(m, ax9, ax9)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Kt:
	cv4 = int64(*(*int32)(unsafe.Add(a, uint32(kx)+8)))
	cv5 = *(*int64)(unsafe.Add(a, uint32(kx)))
	bde = cv4 + cv5*1000000000
	ax3 = i - -64 + gH<<3
	aca = *(*int64)(unsafe.Add(a, uint32(ax3)))
	if uint64(bde) < uint64(aca) {
		goto KO
	}
	A9 = bde
KP:
	if gH != 0 {
		goto KQ
	}
	*(*int64)(unsafe.Add(a, uint32(i)+1088)) = A9
	ax5 = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if ax5 == 0 {
		goto KM
	}
	*(*int32)(unsafe.Add(a, uint32(i)+2244)) = ax5 - 1
	cv6 = *(*int64)(unsafe.Add(a, uint32(i)+64))
	acb = cv6
KR:
	bdf = 9223372036854775807
	Ba = A9 - acb
	if uint64(bdf) <= uint64(Ba) {
		goto KS
	}
	bdg = Ba
KT:
	if 0 < Ba {
		goto KU
	}
	bdh = Ba
KV:
	if uint64(acb) < uint64(A9) {
		goto KW
	}
	acc = bdh
KX:
	ax6 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if ax6 != 0 {
		goto KY
	}
KZ:
	*(*int64)(unsafe.Add(a, uint32(ax3))) = 0
	ax8 = i + gH<<3
	cv8 = *(*int64)(unsafe.Add(a, uint32(ax8)+1104))
	*(*int64)(unsafe.Add(a, uint32(ax8)+1104)) = cv8 + acc
	m.G0 = kx + 16
	goto KK
KO:
	bHV = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2308)) = uint8(bHV)
	A9 = aca
	goto KP
KQ:
	ax4 = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if ax4 == 0 {
		goto KN
	}
	*(*int32)(unsafe.Add(a, uint32(i)+2244)) = ax4 - 1
	acb = aca
	goto KR
KS:
	bdg = bdf
	goto KT
KU:
	bdh = int64(-9223372036854775807 - 1)
	goto KV
KW:
	acc = bdg
	goto KX
KY:
	bHW = *(*int32)(unsafe.Add(a, uint32(i)+48))
	ax7 = bHW + ax6*2176 + gH<<3 - 2072
	cv7 = *(*int64)(unsafe.Add(a, uint32(ax7)))
	*(*int64)(unsafe.Add(a, uint32(ax7))) = cv7 + acc
	goto KZ
aH:
	bId = *(*int32)(unsafe.Add(a, uint32(C)+136))
	ayh = 0
	*(*int32)(unsafe.Add(a, uint32(C)+136)) = ayh
	bIe = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn5620(m, bIe)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+136)) = bId
	Mc = *(*int32)(unsafe.Add(a, uint32(C)+2388))
	if Mc == ayh {
		goto cW
	}
	bIf = *(*int32)(unsafe.Add(a, uint32(C)+2384))
	bIg = int32(*(*uint8)(unsafe.Add(a, uint32(bIf+Mc-1))))
	if bIg != 0 {
		goto cW
	}
	ayi = Mc
K0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bIh = *(*int32)(unsafe.Add(a, uint32(C)+2400))
	bIi = *(*int32)(unsafe.Add(a, uint32(C)+2404))
	bIj = *(*int32)(unsafe.Add(a, uint32(C)+2384))
	ayj = 1
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(bIj+ayi-ayj))))
	*(*uint8)(unsafe.Add(a, uint32(bIh+bIi))) = uint8(fn)
	bIk = *(*int32)(unsafe.Add(a, uint32(C)+2404))
	*(*int32)(unsafe.Add(a, uint32(C)+2404)) = bIk + ayj
	bIl = m.G0
	kz = bIl - 16
	m.G0 = kz
	m.StepsLeft = b - 1
	bIm = Fn914(m, 25349928, kz)
	a = m.M
	b = m.StepsLeft
	if uint32(fn) < 127 {
		goto K1
	}
	m.StepsLeft = b - 1
	Fn10874(m, fn, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K2:
	goto aH
h9:
	m.StepsLeft = b - 1
	Fn10874(m, ayg, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
KL:
	LZ = ayc - 1
	*(*int32)(unsafe.Add(a, uint32(i)+2260)) = LZ
	if LZ == 0 {
		goto ia
	}
	L0 = LZ
K3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH1 = *(*int32)(unsafe.Add(a, uint32(i)+2256))
	Ma = int32(*(*uint8)(unsafe.Add(a, uint32(bH1+L0-1))))
	if uint32((Ma-127)&255) < 2 {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(i)+2260)) = L0 - 1
	if Ma != 0 {
		goto K4
	}
	bdi = *(*int64)(unsafe.Add(a, uint32(i)+1088))
	m.StepsLeft = b - 1
	bH2 = Fn914(m, 25349928, bU)
	a = m.M
	b = m.StepsLeft
	cv9 = *(*int64)(unsafe.Add(a, uint32(i)+1096))
	bdj = 9223372036854775807
	cwa = int64(*(*int32)(unsafe.Add(a, uint32(bU)+8)))
	cwb = *(*int64)(unsafe.Add(a, uint32(bU)))
	bdk = cwa + cwb*1000000000
	Bb = bdk - bdi
	if uint64(bdj) <= uint64(Bb) {
		goto K5
	}
	bdl = Bb
K6:
	if 0 < Bb {
		goto K7
	}
	bdm = Bb
K8:
	if uint64(bdi) < uint64(bdk) {
		goto K9
	}
	bdn = bdm
La:
	*(*int64)(unsafe.Add(a, uint32(i)+1096)) = cv9 + bdn
	ayd = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if ayd == 0 {
		goto Lb
	}
	bH5 = *(*int32)(unsafe.Add(a, uint32(i)+2240))
	bH6 = int32(*(*uint8)(unsafe.Add(a, uint32(bH5+ayd-1))))
	m.StepsLeft = b - 1
	bH7 = Fn914(m, 25349928, bU)
	a = m.M
	b = m.StepsLeft
	cwe = int64(*(*int32)(unsafe.Add(a, uint32(bU)+8)))
	cwf = *(*int64)(unsafe.Add(a, uint32(bU)))
	acd = cwe + cwf*1000000000
	ky = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if bH6 == 127 {
		goto Lc
	}
	if ky == 0 {
		goto Ld
	}
	bH8 = *(*int32)(unsafe.Add(a, uint32(i)+2240))
	Mb = int32(*(*uint8)(unsafe.Add(a, uint32(bH8+ky-1))))
	if 127 <= uint32(Mb) {
		ayg = Mb
		goto h9
	}
	bdo = *(*int64)(unsafe.Add(a, uint32(i - -64 + Mb<<3)))
	if uint64(bdo) <= uint64(acd) {
		goto Le
	}
	bH9 = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2308)) = uint8(bH9)
	tj = ky
	Bc = bdo
cX:
	bIa = *(*int32)(unsafe.Add(a, uint32(i)+2240))
	bIb = 0
	*(*uint8)(unsafe.Add(a, uint32(bIa+tj))) = uint8(bIb)
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = Bc
	bIc = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	*(*int32)(unsafe.Add(a, uint32(i)+2244)) = bIc + 1
Lf:
	aye = *(*int32)(unsafe.Add(a, uint32(i)+2260))
	if aye != 0 {
		L0 = aye
		goto K3
	}
ia:
	m.G0 = bU + 16
	goto K2
K4:
	m.StepsLeft = b - 1
	Fn3730(m, i, Ma)
	a = m.M
	b = m.StepsLeft
	goto Lf
K5:
	bdl = bdj
	goto K6
K7:
	bdm = int64(-9223372036854775807 - 1)
	goto K8
K9:
	bdn = bdl
	goto La
Lb:
	m.StepsLeft = b - 1
	bH3 = Fn914(m, 25349928, bU)
	a = m.M
	b = m.StepsLeft
	cwc = int64(*(*int32)(unsafe.Add(a, uint32(bU)+8)))
	cwd = *(*int64)(unsafe.Add(a, uint32(bU)))
	bH4 = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	tj = bH4
	Bc = cwc + cwd*1000000000
	goto cX
Lc:
	tj = ky
	Bc = acd
	goto cX
Ld:
	ayg = 127
	goto h9
Le:
	tj = ky
	Bc = acd
	goto cX
cW:
	bIt = m.G0
	kA = bIt - 16
	m.G0 = kA
	switch int32(-48) {
	case 0:
		goto Lg
	case 1:
		gI = 128
		goto cY
	default:
	}
	ayt = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if ayt != 0 {
		goto Lh
	}
	ayu = 127
Li:
	bIw = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	kB = bIw
Lj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(kB) {
		goto Lk
	}
	ayv = kB << 4
	bIx = int32(*(*uint8)(unsafe.Add(a, uint32(ayv)+uint32(_consts[61]))))
	if bIx == ayu {
		gI = kB
		goto cY
	}
	ayw = int32(*(*uint8)(unsafe.Add(a, uint32(ayv)+uint32(_consts[62]))))
	if ayw != 127 {
		kB = ayw
		goto Lj
	}
	m.StepsLeft = b - 1
	bIy = Fn3719(m, 18)
	a = m.M
	b = m.StepsLeft
	ayx = 66
	ayy = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if ayy == 0 {
		Md = ayx
		goto ib
	}
	bIz = *(*int32)(unsafe.Add(a, uint32(i)+2240))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(bIz+ayy-1))))
	if base.B2i32(kC == 0)|base.B2i32(kC == 127) != 0 {
		Md = ayx
		goto ib
	}
	if 127 <= uint32(kC) {
		goto Ll
	}
	bIA = int32(*(*uint8)(unsafe.Add(a, uint32(kC<<4)+uint32(_consts[63]))))
	Md = bIA
ib:
	m.StepsLeft = b - 1
	bIB = Fn3719(m, Md)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(kA)+4)) = bIB
	*(*int32)(unsafe.Add(a, uint32(kA))) = bIy
	m.StepsLeft = b - 1
	bIC = Fn10873(m, 8451942, kA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bIC
	base.Wasm_trap_unreachable()
	for {
	}
Lm:
	bIp = *(*int32)(unsafe.Add(a, uint32(C)+2400))
	bIq = *(*int32)(unsafe.Add(a, uint32(C)+2404))
	bIr = 128
	*(*uint8)(unsafe.Add(a, uint32(bIp+bIq))) = uint8(bIr)
	bIs = *(*int32)(unsafe.Add(a, uint32(C)+2404))
	*(*int32)(unsafe.Add(a, uint32(C)+2404)) = bIs + 1
	goto cW
Ln:
	ays = *(*int32)(unsafe.Add(a, uint32(C)+2388))
	if ays != 0 {
		ayi = ays
		goto K0
	}
	goto Lm
Lo:
	ayr = 0
	m.StepsLeft = b - 1
	Fn10874(m, ayr, ayr)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Lp:
	ayq = 0
	m.StepsLeft = b - 1
	Fn10874(m, ayq, ayq)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K1:
	cwg = int64(*(*int32)(unsafe.Add(a, uint32(kz)+8)))
	cwh = *(*int64)(unsafe.Add(a, uint32(kz)))
	bdp = cwg + cwh*1000000000
	ayk = i - -64 + fn<<3
	ace = *(*int64)(unsafe.Add(a, uint32(ayk)))
	if uint64(bdp) < uint64(ace) {
		goto Lq
	}
	Bd = bdp
Lr:
	if fn != 0 {
		goto Ls
	}
	*(*int64)(unsafe.Add(a, uint32(i)+1088)) = Bd
	aym = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if aym == 0 {
		goto Lo
	}
	*(*int32)(unsafe.Add(a, uint32(i)+2244)) = aym - 1
	cwi = *(*int64)(unsafe.Add(a, uint32(i)+64))
	acf = cwi
Lt:
	bdq = 9223372036854775807
	Be = Bd - acf
	if uint64(bdq) <= uint64(Be) {
		goto Lu
	}
	bdr = Be
Lv:
	if 0 < Be {
		goto Lw
	}
	bds = Be
Lx:
	if uint64(acf) < uint64(Bd) {
		goto Ly
	}
	acg = bds
Lz:
	ayn = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if ayn != 0 {
		goto LA
	}
LB:
	*(*int64)(unsafe.Add(a, uint32(ayk))) = 0
	ayp = i + fn<<3
	cwk = *(*int64)(unsafe.Add(a, uint32(ayp)+1104))
	*(*int64)(unsafe.Add(a, uint32(ayp)+1104)) = cwk + acg
	m.G0 = kz + 16
	goto Ln
Lq:
	bIn = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2308)) = uint8(bIn)
	Bd = ace
	goto Lr
Ls:
	ayl = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if ayl == 0 {
		goto Lp
	}
	*(*int32)(unsafe.Add(a, uint32(i)+2244)) = ayl - 1
	acf = ace
	goto Lt
Lu:
	bdr = bdq
	goto Lv
Lw:
	bds = int64(-9223372036854775807 - 1)
	goto Lx
Ly:
	acg = bdr
	goto Lz
LA:
	bIo = *(*int32)(unsafe.Add(a, uint32(i)+48))
	ayo = bIo + ayn*2176 + fn<<3 - 2072
	cwj = *(*int64)(unsafe.Add(a, uint32(ayo)))
	*(*int64)(unsafe.Add(a, uint32(ayo))) = cwj + acg
	goto LB
LC:
	bID = m.G0
	dM = bID - 16
	m.G0 = dM
	ayz = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if ayz == 0 {
		goto LD
	}
	bIG = *(*int32)(unsafe.Add(a, uint32(i)+2240))
	bIH = int32(*(*uint8)(unsafe.Add(a, uint32(bIG+ayz-1))))
	m.StepsLeft = b - 1
	bII = Fn914(m, 25349928, dM)
	a = m.M
	b = m.StepsLeft
	cwn = int64(*(*int32)(unsafe.Add(a, uint32(dM)+8)))
	cwo = *(*int64)(unsafe.Add(a, uint32(dM)))
	ach = cwn + cwo*1000000000
	ayA = 127
	kD = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if bIH == ayA {
		goto LE
	}
	if kD == 0 {
		ayB = ayA
		goto ic
	}
	bIJ = *(*int32)(unsafe.Add(a, uint32(i)+2240))
	Me = int32(*(*uint8)(unsafe.Add(a, uint32(bIJ+kD-1))))
	if 127 <= uint32(Me) {
		ayB = Me
		goto ic
	}
	bdt = *(*int64)(unsafe.Add(a, uint32(i - -64 + Me<<3)))
	if uint64(bdt) <= uint64(ach) {
		goto LF
	}
	bIK = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2308)) = uint8(bIK)
	tk = kD
	Bf = bdt
cZ:
	bIL = *(*int32)(unsafe.Add(a, uint32(i)+2240))
	*(*uint8)(unsafe.Add(a, uint32(bIL+tk))) = uint8(gI)
	bIM = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	*(*int32)(unsafe.Add(a, uint32(i)+2244)) = bIM + 1
	if 127 <= uint32(gI) {
		goto LG
	}
	*(*int64)(unsafe.Add(a, uint32(i+gI<<3)+64)) = Bf
	m.G0 = dM + 16
	bIN = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(C)+3188)), base.Ui32(int32(1))))
	ayC = *(*int32)(unsafe.Add(a, uint32(C)+112))
	ayD = ayC << 2
	kE = *(*int32)(unsafe.Add(a, uint32(C)+108))
	if ayC == 0 {
		kF = kE
		goto id
	}
	bIO = *(*int32)(unsafe.Add(a, uint32(kE)))
	bIP = *(*int32)(unsafe.Add(a, uint32(bIO)+12))
	if bIP != 0 {
		kF = kE
		goto id
	}
	ayE = kE
	Mf = ayD - 4
LH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Mf == 0 {
		goto c0
	}
	ayF = 4
	Mg = ayE + ayF
	bIQ = *(*int32)(unsafe.Add(a, uint32(Mg)))
	bIR = *(*int32)(unsafe.Add(a, uint32(bIQ)+12))
	if bIR == 0 {
		ayE = Mg
		Mf = Mf - ayF
		goto LH
	}
	kF = Mg
id:
	ayG = kE + ayD
	if kF == ayG {
		goto c0
	}
	ayH = *(*int32)(unsafe.Add(a, uint32(kF)))
	bIS = *(*int32)(unsafe.Add(a, uint32(ayH)+2328))
	if bIS == 0 {
		goto LI
	}
LJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609998
	base.Wasm_trap_unreachable()
	for {
	}
Lk:
	m.StepsLeft = b - 1
	Fn10874(m, kB, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	m.G0 = kA + 16
	goto LC
Lg:
	gI = 127
	goto cY
Lh:
	bIu = *(*int32)(unsafe.Add(a, uint32(i)+2240))
	bIv = int32(*(*uint8)(unsafe.Add(a, uint32(bIu+ayt-1))))
	ayu = bIv
	goto Li
Ll:
	m.StepsLeft = b - 1
	Fn10874(m, kC, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
LG:
	m.StepsLeft = b - 1
	Fn10874(m, gI, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ic:
	m.StepsLeft = b - 1
	Fn10874(m, ayB, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
LD:
	m.StepsLeft = b - 1
	bIE = Fn914(m, 25349928, dM)
	a = m.M
	b = m.StepsLeft
	cwl = int64(*(*int32)(unsafe.Add(a, uint32(dM)+8)))
	cwm = *(*int64)(unsafe.Add(a, uint32(dM)))
	bIF = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	tk = bIF
	Bf = cwl + cwm*1000000000
	goto cZ
LE:
	tk = kD
	Bf = ach
	goto cZ
LF:
	tk = kD
	Bf = ach
	goto cZ
c0:
	bIW = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(C)+3188)), base.Ui32(int32(1))))
	ayL = *(*int32)(unsafe.Add(a, uint32(C)+2388))
	if ayL != 0 {
		goto LK
	}
	ayM = 127
LL:
	gJ = ayM & 255
	bIZ = m.G0
	kG = bIZ - 16
	m.G0 = kG
	m.StepsLeft = b - 1
	bI0 = Fn914(m, 25349928, kG)
	a = m.M
	b = m.StepsLeft
	if uint32(gJ) < 127 {
		goto LM
	}
	m.StepsLeft = b - 1
	Fn10874(m, gJ, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
LI:
	ayI = kF
	tl = ayH
LN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bIT = *(*int32)(unsafe.Add(a, uint32(tl)+2324))
	m.StepsLeft = b - 1
	Fn1062(m, bIT)
	a = m.M
	b = m.StepsLeft
	ayJ = 0
	*(*int32)(unsafe.Add(a, uint32(tl)+2332)) = ayJ
	*(*int32)(unsafe.Add(a, uint32(tl)+2324)) = ayJ
	tm = ayI + 4
LO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tm == ayG {
		goto c0
	}
	Mh = *(*int32)(unsafe.Add(a, uint32(tm)))
	ayK = tm + 4
	bIU = *(*int32)(unsafe.Add(a, uint32(Mh)+12))
	if bIU == 0 {
		tm = ayK
		goto LO
	}
	bIV = *(*int32)(unsafe.Add(a, uint32(Mh)+2328))
	if bIV == 0 {
		ayI = ayK - 4
		tl = Mh
		goto LN
	}
	goto LJ
LK:
	bIX = *(*int32)(unsafe.Add(a, uint32(C)+2384))
	bIY = int32(*(*uint8)(unsafe.Add(a, uint32(bIX+ayL-1))))
	ayM = bIY
	goto LL
LP:
	bI3 = *(*int32)(unsafe.Add(a, uint32(C)+2388))
	if bI3 != 0 {
		goto aI
	}
	ayV = *(*int32)(unsafe.Add(a, uint32(C)+2404))
	if ayV == 0 {
		goto aI
	}
	bI4 = *(*int32)(unsafe.Add(a, uint32(C)+2400))
	bI5 = int32(*(*uint8)(unsafe.Add(a, uint32(bI4+ayV-1))))
	if bI5 != 128 {
		goto aI
	}
	bI6 = m.G0
	bV = bI6 - 16
	m.G0 = bV
	ayW = *(*int32)(unsafe.Add(a, uint32(i)+2260))
	if ayW != 0 {
		goto LQ
	}
	ayZ = 0
	m.StepsLeft = b - 1
	Fn10874(m, ayZ, ayZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
LR:
	ayU = 0
	m.StepsLeft = b - 1
	Fn10874(m, ayU, ayU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
LS:
	ayT = 0
	m.StepsLeft = b - 1
	Fn10874(m, ayT, ayT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
LM:
	cwp = int64(*(*int32)(unsafe.Add(a, uint32(kG)+8)))
	cwq = *(*int64)(unsafe.Add(a, uint32(kG)))
	bdu = cwp + cwq*1000000000
	ayN = i - -64 + gJ<<3
	aci = *(*int64)(unsafe.Add(a, uint32(ayN)))
	if uint64(bdu) < uint64(aci) {
		goto LT
	}
	Bg = bdu
LU:
	if gJ != 0 {
		goto LV
	}
	*(*int64)(unsafe.Add(a, uint32(i)+1088)) = Bg
	ayP = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if ayP == 0 {
		goto LR
	}
	*(*int32)(unsafe.Add(a, uint32(i)+2244)) = ayP - 1
	cwr = *(*int64)(unsafe.Add(a, uint32(i)+64))
	acj = cwr
LW:
	bdv = 9223372036854775807
	Bh = Bg - acj
	if uint64(bdv) <= uint64(Bh) {
		goto LX
	}
	bdw = Bh
LY:
	if 0 < Bh {
		goto LZ
	}
	bdx = Bh
L0:
	if uint64(acj) < uint64(Bg) {
		goto L1
	}
	ack = bdx
L2:
	ayQ = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if ayQ != 0 {
		goto L3
	}
L4:
	*(*int64)(unsafe.Add(a, uint32(ayN))) = 0
	ayS = i + gJ<<3
	cwt = *(*int64)(unsafe.Add(a, uint32(ayS)+1104))
	*(*int64)(unsafe.Add(a, uint32(ayS)+1104)) = cwt + ack
	m.G0 = kG + 16
	goto LP
LT:
	bI1 = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2308)) = uint8(bI1)
	Bg = aci
	goto LU
LV:
	ayO = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if ayO == 0 {
		goto LS
	}
	*(*int32)(unsafe.Add(a, uint32(i)+2244)) = ayO - 1
	acj = aci
	goto LW
LX:
	bdw = bdv
	goto LY
LZ:
	bdx = int64(-9223372036854775807 - 1)
	goto L0
L1:
	ack = bdw
	goto L2
L3:
	bI2 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	ayR = bI2 + ayQ*2176 + gJ<<3 - 2072
	cws = *(*int64)(unsafe.Add(a, uint32(ayR)))
	*(*int64)(unsafe.Add(a, uint32(ayR))) = cws + ack
	goto L4
aI:
	bJj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3248)))
	if bJj == 0 {
		goto e
	}
	bJk = *(*int32)(unsafe.Add(a, uint32(C)+3244))
	o = C
	dN = Lr
	dO = Ls
	dP = Lt
	ay1 = bJk
	an = Lu
	dQ = Lv
	z = i
	dR = Lw
	dS = Lx
	dT = Ly
	ay2 = Lz
	dU = LA
	dV = LB
	ay3 = LC
	dW = LD
	dX = LE
	dY = LF
	dZ = LG
	d0 = LH
	goto hw
ie:
	m.StepsLeft = b - 1
	Fn10874(m, ay0, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
LQ:
	Mi = ayW - 1
	*(*int32)(unsafe.Add(a, uint32(i)+2260)) = Mi
	if Mi == 0 {
		goto ig
	}
	Mj = Mi
L5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI7 = *(*int32)(unsafe.Add(a, uint32(i)+2256))
	Mk = int32(*(*uint8)(unsafe.Add(a, uint32(bI7+Mj-1))))
	if uint32((Mk-127)&255) < 2 {
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(i)+2260)) = Mj - 1
	if Mk != 0 {
		goto L6
	}
	bdy = *(*int64)(unsafe.Add(a, uint32(i)+1088))
	m.StepsLeft = b - 1
	bI8 = Fn914(m, 25349928, bV)
	a = m.M
	b = m.StepsLeft
	cwu = *(*int64)(unsafe.Add(a, uint32(i)+1096))
	bdz = 9223372036854775807
	cwv = int64(*(*int32)(unsafe.Add(a, uint32(bV)+8)))
	cww = *(*int64)(unsafe.Add(a, uint32(bV)))
	bdA = cwv + cww*1000000000
	Bi = bdA - bdy
	if uint64(bdz) <= uint64(Bi) {
		goto L7
	}
	bdB = Bi
L8:
	if 0 < Bi {
		goto L9
	}
	bdC = Bi
Ma:
	if uint64(bdy) < uint64(bdA) {
		goto Mb
	}
	bdD = bdC
Mc:
	*(*int64)(unsafe.Add(a, uint32(i)+1096)) = cwu + bdD
	ayX = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if ayX == 0 {
		goto Md
	}
	bJb = *(*int32)(unsafe.Add(a, uint32(i)+2240))
	bJc = int32(*(*uint8)(unsafe.Add(a, uint32(bJb+ayX-1))))
	m.StepsLeft = b - 1
	bJd = Fn914(m, 25349928, bV)
	a = m.M
	b = m.StepsLeft
	cwz = int64(*(*int32)(unsafe.Add(a, uint32(bV)+8)))
	cwA = *(*int64)(unsafe.Add(a, uint32(bV)))
	acl = cwz + cwA*1000000000
	kH = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	if bJc == 127 {
		goto Me
	}
	if kH == 0 {
		goto Mf
	}
	bJe = *(*int32)(unsafe.Add(a, uint32(i)+2240))
	Ml = int32(*(*uint8)(unsafe.Add(a, uint32(bJe+kH-1))))
	if 127 <= uint32(Ml) {
		ay0 = Ml
		goto ie
	}
	bdE = *(*int64)(unsafe.Add(a, uint32(i - -64 + Ml<<3)))
	if uint64(bdE) <= uint64(acl) {
		goto Mg
	}
	bJf = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2308)) = uint8(bJf)
	tn = kH
	Bj = bdE
c1:
	bJg = *(*int32)(unsafe.Add(a, uint32(i)+2240))
	bJh = 0
	*(*uint8)(unsafe.Add(a, uint32(bJg+tn))) = uint8(bJh)
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = Bj
	bJi = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	*(*int32)(unsafe.Add(a, uint32(i)+2244)) = bJi + 1
Mh:
	ayY = *(*int32)(unsafe.Add(a, uint32(i)+2260))
	if ayY != 0 {
		Mj = ayY
		goto L5
	}
ig:
	m.G0 = bV + 16
	goto aI
L6:
	m.StepsLeft = b - 1
	Fn3730(m, i, Mk)
	a = m.M
	b = m.StepsLeft
	goto Mh
L7:
	bdB = bdz
	goto L8
L9:
	bdC = int64(-9223372036854775807 - 1)
	goto Ma
Mb:
	bdD = bdB
	goto Mc
Md:
	m.StepsLeft = b - 1
	bI9 = Fn914(m, 25349928, bV)
	a = m.M
	b = m.StepsLeft
	cwx = int64(*(*int32)(unsafe.Add(a, uint32(bV)+8)))
	cwy = *(*int64)(unsafe.Add(a, uint32(bV)))
	bJa = *(*int32)(unsafe.Add(a, uint32(i)+2244))
	tn = bJa
	Bj = cwx + cwy*1000000000
	goto c1
Me:
	tn = kH
	Bj = acl
	goto c1
Mf:
	ay0 = 127
	goto ie
Mg:
	tn = kH
	Bj = acl
	goto c1
CK:
	bJl = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o)+3188)), base.Ui32(int32(1))))
	ay4 = *(*int32)(unsafe.Add(a, uint32(o)+112))
	ay5 = ay4 << 2
	kI = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if ay4 == 0 {
		kJ = kI
		goto ih
	}
	bJm = *(*int32)(unsafe.Add(a, uint32(kI)))
	bJn = *(*int32)(unsafe.Add(a, uint32(bJm)+12))
	if bJn != 0 {
		kJ = kI
		goto ih
	}
	ay6 = kI
	Mm = ay5 - 4
Mi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Mm == 0 {
		goto c2
	}
	ay7 = 4
	Mn = ay6 + ay7
	bJo = *(*int32)(unsafe.Add(a, uint32(Mn)))
	bJp = *(*int32)(unsafe.Add(a, uint32(bJo)+12))
	if bJp == 0 {
		ay6 = Mn
		Mm = Mm - ay7
		goto Mi
	}
	kJ = Mn
ih:
	ay8 = kI + ay5
	if kJ == ay8 {
		goto c2
	}
	bJq = *(*int32)(unsafe.Add(a, uint32(kJ)))
	ay9 = kJ
	Mo = bJq
Mj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = *(*int32)(unsafe.Add(a, uint32(Mo)+2304))
	if gK != 0 {
		goto Mk
	}
Ml:
	MO = Mo + 2344
	bLh = m.G0
	tE = bLh - 16
	m.G0 = tE
	MP = *(*int32)(unsafe.Add(a, uint32(MO)+16))
	if MP != 0 {
		goto Mm
	}
Mn:
	*(*int64)(unsafe.Add(a, uint32(MO)+20)) = 0
	m.G0 = tE + 16
	tH = ay9 + 4
Mo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tH == ay8 {
		goto c2
	}
	az3 = *(*int32)(unsafe.Add(a, uint32(tH)))
	az4 = tH + 4
	bLw = *(*int32)(unsafe.Add(a, uint32(az3)+12))
	if bLw == 0 {
		tH = az4
		goto Mo
	}
	ay9 = az4 - 4
	Mo = az3
	goto Mj
c2:
	bLx = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+3188)), base.Ui32(int32(1))))
	goto CL
Mk:
	aza = 0
	bJr = m.G0
	to = bJr - 16
	m.G0 = to
	d1 = *(*int32)(unsafe.Add(a, uint32(gK)+48))
	bJs = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+40)))
	azb = int32(1) << (uint(32-bJs) % 32)
	if d1 != 0 {
		goto Mp
	}
	tp = aza
Mq:
	Mp = d1 + tp<<2
	tq = Mp + tp*24
	if d1 == 0 {
		tr = aza
		kM = Mp
		goto c3
	}
	bJt = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1 < uint32(bJt) {
		tr = d1
		kM = Mp
		goto c3
	}
	kK = d1 + 4
	kL = tp<<2 + d1 + 24
Mr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(tq) <= uint32(kL) {
		tr = kK
		kM = kL
		goto c3
	}
	bJu = *(*int32)(unsafe.Add(a, uint32(kK)))
	if uint32(bJu) < 2 {
		kK = kK + 4
		kL = kL + 24
		goto Mr
	}
	tr = kK
	kM = kL
c3:
	if kM != tq {
		goto Ms
	}
	tA = d1
	ME = azb
Mt:
	if tA != 0 {
		goto Mu
	}
Mv:
	*(*int64)(unsafe.Add(a, uint32(gK)+52)) = 0
	m.G0 = to + 16
	goto Ml
Mp:
	tp = azb
	goto Mq
Ms:
	bJv = m.G1
	ts = bJv + 172
	azc = tr
	tt = kM
Mw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bk = *(*int64)(unsafe.Add(a, uint32(tt)+8))
	bdF = base.I64_extend_i32_u(tt + 9)
	if Bk == bdF {
		goto Mx
	}
	azd = base.I32_wrap_i64(Bk)
	if Bk&1 == 0 {
		goto My
	}
	aze = azd & -2
Mz:
	azf = aze
	bdG = Bk
MA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bl = *(*int64)(unsafe.Add(a, uint32(azf)))
	azg = base.I32_wrap_i64(bdG) & -2
	Mq = azg + 16
	pK = *(*int64)(unsafe.Add(a, uint32(Mq)))
	if pK&-4294967296 != -523986010112 {
		goto MB
	}
MC:
	azx = base.I32_wrap_i64(Bl)
	if Bl&1 == 0 {
		goto MD
	}
	azy = azx & -2
ME:
	if Bl != bdF {
		azf = azy
		bdG = Bl
		goto MA
	}
Mx:
	kR = tt + 24
	tz = azc + 4
MF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(tq) <= uint32(kR) {
		goto MG
	}
	bKT = *(*int32)(unsafe.Add(a, uint32(tz)))
	if uint32(bKT) < 2 {
		kR = kR + 24
		tz = tz + 4
		goto MF
	}
MG:
	if kR != tq {
		azc = tz
		tt = kR
		goto Mw
	}
	bKU = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+40)))
	bKV = *(*int32)(unsafe.Add(a, uint32(gK)+48))
	tA = bKV
	ME = int32(1) << (uint(32-bKU) % 32)
	goto Mt
My:
	aze = azd + 16
	goto Mz
MH:
	bKR = m.G0
	d3 = bKR - 1056
	m.G0 = d3
	*(*int32)(unsafe.Add(a, uint32(d3)+16)) = 8579281
	MD = d3 + 32
	m.StepsLeft = b - 1
	Fn3720(m, MD, 8452071, d3+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d3)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d3))) = MD
	bKS = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = b - 1
	Fn973(m, bKS, 8631474, d3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = MD
	base.Wasm_trap_unreachable()
	for {
	}
MI:
	bKP = m.G0
	d2 = bKP - 1056
	m.G0 = d2
	*(*int32)(unsafe.Add(a, uint32(d2)+16)) = 8579281
	MC = d2 + 32
	m.StepsLeft = b - 1
	Fn3720(m, MC, 8452071, d2+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d2)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d2))) = MC
	bKQ = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = b - 1
	Fn973(m, bKQ, 8631474, d2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = MC
	base.Wasm_trap_unreachable()
	for {
	}
MJ:
	goto MI
MB:
	Mr = azg + 24
	pL = *(*int64)(unsafe.Add(a, uint32(Mr)))
	fo = base.I32_wrap_i64(pK)
	if fo&1 == 0 {
		goto MK
	}
	*(*int64)(unsafe.Add(a, uint32(fo&-2)+8)) = pL
v:
	gL = base.I32_wrap_i64(pL)
	if gL&1 == 0 {
		goto ML
	}
	*(*int64)(unsafe.Add(a, uint32(gL&-2))) = pK
w:
	bdJ = *(*int64)(unsafe.Add(a, uint32(Mq)))
	if uint64(bdJ) < 18446743571198377984 {
		goto ac
	}
	kP = base.I32_wrap_i64(bdJ)
	tx = kP & -1048576
	bKv = *(*int32)(unsafe.Add(a, uint32(tx)))
	if bKv != 0 {
		goto ac
	}
	MA = *(*int32)(unsafe.Add(a, uint32(tx)+32))
	bKw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(MA)+8))))
	if bKw == 0 {
		goto ac
	}
	bKx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(tx+int32(uint32(kP)>>6)&16380-192)))))
	if int32(uint32(bKx)>>(uint(int32(uint32(kP)>>3))%32))&1 != 0 {
		goto ac
	}
	bKy = int32(*(*uint8)(unsafe.Add(a, uint32(MA)+16)))
	if bKy == 1 {
		goto MM
	}
MN:
	bKC = *(*int32)(unsafe.Add(a, uint32(MA)+4))
	bKD = int32(*(*uint8)(unsafe.Add(a, uint32(kP&-4096)+4)))
	bKE = *(*int32)(unsafe.Add(a, uint32(bKD<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, bKC, kP, bKE)
	a = m.M
	b = m.StepsLeft
ac:
	*(*int64)(unsafe.Add(a, uint32(Mq))) = -523986010112
	bdK = *(*int64)(unsafe.Add(a, uint32(Mr)))
	if uint64(bdK) < 18446743571198377984 {
		goto ad
	}
	kQ = base.I32_wrap_i64(bdK)
	ty = kQ & -1048576
	bKF = *(*int32)(unsafe.Add(a, uint32(ty)))
	if bKF != 0 {
		goto ad
	}
	MB = *(*int32)(unsafe.Add(a, uint32(ty)+32))
	bKG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(MB)+8))))
	if bKG == 0 {
		goto ad
	}
	bKH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ty+int32(uint32(kQ)>>6)&16380-192)))))
	if int32(uint32(bKH)>>(uint(int32(uint32(kQ)>>3))%32))&1 != 0 {
		goto ad
	}
	bKI = int32(*(*uint8)(unsafe.Add(a, uint32(MB)+16)))
	if bKI == 1 {
		goto MO
	}
MP:
	bKM = *(*int32)(unsafe.Add(a, uint32(MB)+4))
	bKN = int32(*(*uint8)(unsafe.Add(a, uint32(kQ&-4096)+4)))
	bKO = *(*int32)(unsafe.Add(a, uint32(bKN<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, bKM, kQ, bKO)
	a = m.M
	b = m.StepsLeft
ad:
	*(*int64)(unsafe.Add(a, uint32(Mr))) = -523986010112
	goto MC
MK:
	azh = fo + 24
	bdH = *(*int64)(unsafe.Add(a, uint32(azh)))
	if uint64(bdH) < 18446743571198377984 {
		goto ae
	}
	kN = base.I32_wrap_i64(bdH)
	tu = kN & -1048576
	bJw = *(*int32)(unsafe.Add(a, uint32(tu)))
	if bJw != 0 {
		goto ae
	}
	Ms = *(*int32)(unsafe.Add(a, uint32(tu)+32))
	bJx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Ms)+8))))
	if bJx == 0 {
		goto ae
	}
	bJy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(tu+int32(uint32(kN)>>6)&16380-192)))))
	if int32(uint32(bJy)>>(uint(int32(uint32(kN)>>3))%32))&1 != 0 {
		goto ae
	}
	bJz = int32(*(*uint8)(unsafe.Add(a, uint32(Ms)+16)))
	if bJz == 1 {
		goto MQ
	}
MR:
	bJD = *(*int32)(unsafe.Add(a, uint32(Ms)+4))
	bJE = int32(*(*uint8)(unsafe.Add(a, uint32(kN&-4096)+4)))
	bJF = *(*int32)(unsafe.Add(a, uint32(bJE<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, bJD, kN, bJF)
	a = m.M
	b = m.StepsLeft
ae:
	*(*int64)(unsafe.Add(a, uint32(azh))) = pL
	if uint64(pL) < 18446743571198377984 {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(pL)&-1048576)))
	if aI == 0 {
		goto v
	}
	azi = *(*int32)(unsafe.Add(a, uint32(aI)+188))
	if azi != fo {
		goto c4
	}
	tv = *(*int32)(unsafe.Add(a, uint32(aI)+192))
	if 2 <= uint32(tv) {
		goto MS
	}
	bJH = *(*int32)(unsafe.Add(a, uint32(aI)+196))
	azj = bJH + tv
	if azj == 0 {
		goto c4
	}
	Mt = azj
MT:
	azk = base.B2i32(tv != 0)
	*(*int32)(unsafe.Add(a, uint32(aI)+192)) = azk
	azl = 2
	if uint32(Mt) <= uint32(azl) {
		goto MU
	}
	azm = Mt
MV:
	*(*int32)(unsafe.Add(a, uint32(aI)+196)) = azm - azk
	goto v
MQ:
	bJA = *(*int32)(unsafe.Add(a, uint32(tu)+4))
	bJB = *(*int32)(unsafe.Add(a, uint32(bJA)+68))
	bJC = *(*int32)(unsafe.Add(a, uint32(ts)))
	if bJB != bJC {
		goto ae
	}
	goto MR
c4:
	bJI = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+273)))
	if bJI != 1 {
		goto v
	}
	bJJ = *(*int32)(unsafe.Add(a, uint32(fo&-1048576)))
	if bJJ != 0 {
		goto v
	}
	if azi != 0 {
		goto MW
	}
MX:
	*(*int64)(unsafe.Add(a, uint32(aI)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(aI)+188)) = fo
	bJL = *(*int32)(unsafe.Add(a, uint32(aI)+172))
	bJM = *(*int32)(unsafe.Add(a, uint32(aI)+184))
	if uint32(bJL) < uint32(bJM) {
		goto v
	}
	bJN = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+272)))
	if bJN == 0 {
		goto MY
	}
MZ:
	cT = *(*int32)(unsafe.Add(a, uint32(aI)+256))
	azo = *(*int32)(unsafe.Add(a, uint32(cT)+144))
	bJQ = *(*int32)(unsafe.Add(a, uint32(azo)))
	bJR = *(*int32)(unsafe.Add(a, uint32(bJQ)+968))
	if bJR == 3 {
		goto ii
	}
	bJS = *(*int32)(unsafe.Add(a, uint32(cT)+204))
	if bJS != 99 {
		goto ii
	}
	bJT = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT)+208)) = bJT
	bJU = *(*int32)(unsafe.Add(a, uint32(cT)+20))
	Mu = bJU - 1
	azp = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	if uint32(azp) <= uint32(Mu) {
		goto M0
	}
	bJV = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	bJW = *(*int32)(unsafe.Add(a, uint32(bJV+Mu<<2)))
	*(*int32)(unsafe.Add(a, uint32(cT)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(cT))) = bJW - -1048576
	bJX = *(*int32)(unsafe.Add(a, uint32(azo)))
	Mv = *(*int32)(unsafe.Add(a, uint32(bJX)+68))
	bJY = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(Mv)+1260)), base.Ui32(int32(1))))
	bJZ = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Mv)+1276)), uint32(bJZ))
	m.StepsLeft = b - 1
	Fn7353(m, Mv)
	a = m.M
	b = m.StepsLeft
ii:
	goto v
MS:
	if tv != 2 {
		goto c4
	}
	bJG = *(*int32)(unsafe.Add(a, uint32(aI)+196))
	Mt = bJG + 2
	goto MT
MU:
	azm = azl
	goto MV
MW:
	m.StepsLeft = b - 1
	bJK = Fn1126(m, aI+160, aI+188)
	a = m.M
	b = m.StepsLeft
	if bJK == 0 {
		goto MJ
	}
	goto MX
MY:
	azn = 1
	*(*uint8)(unsafe.Add(a, uint32(aI)+272)) = uint8(azn)
	bJO = *(*int32)(unsafe.Add(a, uint32(aI)+252))
	bJP = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bJO)+2284)), base.Ui32(azn)))
	goto MZ
M0:
	m.StepsLeft = b - 1
	Fn10874(m, Mu, azp)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ML:
	azq = gL + 16
	bdI = *(*int64)(unsafe.Add(a, uint32(azq)))
	if uint64(bdI) < 18446743571198377984 {
		goto af
	}
	kO = base.I32_wrap_i64(bdI)
	tw = kO & -1048576
	bJ0 = *(*int32)(unsafe.Add(a, uint32(tw)))
	if bJ0 != 0 {
		goto af
	}
	Mw = *(*int32)(unsafe.Add(a, uint32(tw)+32))
	bJ1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Mw)+8))))
	if bJ1 == 0 {
		goto af
	}
	bJ2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(tw+int32(uint32(kO)>>6)&16380-192)))))
	if int32(uint32(bJ2)>>(uint(int32(uint32(kO)>>3))%32))&1 != 0 {
		goto af
	}
	bJ3 = int32(*(*uint8)(unsafe.Add(a, uint32(Mw)+16)))
	if bJ3 == 1 {
		goto M1
	}
M2:
	bJ7 = *(*int32)(unsafe.Add(a, uint32(Mw)+4))
	bJ8 = int32(*(*uint8)(unsafe.Add(a, uint32(kO&-4096)+4)))
	bJ9 = *(*int32)(unsafe.Add(a, uint32(bJ8<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, bJ7, kO, bJ9)
	a = m.M
	b = m.StepsLeft
af:
	*(*int64)(unsafe.Add(a, uint32(azq))) = pK
	if uint64(pK) < 18446743571198377984 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(fo&-1048576)))
	if aJ == 0 {
		goto w
	}
	azr = *(*int32)(unsafe.Add(a, uint32(aJ)+188))
	if azr != gL {
		goto M3
	}
	bKa = *(*int32)(unsafe.Add(a, uint32(aJ)+192))
	switch bKa {
	case 0:
		goto M4
	case 1:
		goto M5
	default:
	}
M3:
	bKd = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+273)))
	if bKd != 1 {
		goto w
	}
	bKe = *(*int32)(unsafe.Add(a, uint32(gL&-1048576)))
	if bKe != 0 {
		goto w
	}
	if azr != 0 {
		goto M6
	}
M7:
	*(*int64)(unsafe.Add(a, uint32(aJ)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(aJ)+188)) = gL
	bKg = *(*int32)(unsafe.Add(a, uint32(aJ)+172))
	bKh = *(*int32)(unsafe.Add(a, uint32(aJ)+184))
	if uint32(bKg) < uint32(bKh) {
		goto w
	}
	bKi = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+272)))
	if bKi == 0 {
		goto M8
	}
M9:
	cU = *(*int32)(unsafe.Add(a, uint32(aJ)+256))
	azv = *(*int32)(unsafe.Add(a, uint32(cU)+144))
	bKl = *(*int32)(unsafe.Add(a, uint32(azv)))
	bKm = *(*int32)(unsafe.Add(a, uint32(bKl)+968))
	if bKm == 3 {
		goto ij
	}
	bKn = *(*int32)(unsafe.Add(a, uint32(cU)+204))
	if bKn != 99 {
		goto ij
	}
	bKo = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU)+208)) = bKo
	bKp = *(*int32)(unsafe.Add(a, uint32(cU)+20))
	My = bKp - 1
	azw = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	if uint32(azw) <= uint32(My) {
		goto Na
	}
	bKq = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	bKr = *(*int32)(unsafe.Add(a, uint32(bKq+My<<2)))
	*(*int32)(unsafe.Add(a, uint32(cU)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(cU))) = bKr - -1048576
	bKs = *(*int32)(unsafe.Add(a, uint32(azv)))
	Mz = *(*int32)(unsafe.Add(a, uint32(bKs)+68))
	bKt = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(Mz)+1260)), base.Ui32(int32(1))))
	bKu = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Mz)+1276)), uint32(bKu))
	m.StepsLeft = b - 1
	Fn7353(m, Mz)
	a = m.M
	b = m.StepsLeft
ij:
	goto w
M1:
	bJ4 = *(*int32)(unsafe.Add(a, uint32(tw)+4))
	bJ5 = *(*int32)(unsafe.Add(a, uint32(bJ4)+68))
	bJ6 = *(*int32)(unsafe.Add(a, uint32(ts)))
	if bJ5 != bJ6 {
		goto af
	}
	goto M2
ik:
	*(*int32)(unsafe.Add(a, uint32(aJ)+192)) = 0
	azs = 1
	if uint32(Mx) <= uint32(azs) {
		goto Nb
	}
	azt = Mx
Nc:
	*(*int32)(unsafe.Add(a, uint32(aJ)+196)) = azt
	goto w
M4:
	bKc = *(*int32)(unsafe.Add(a, uint32(aJ)+196))
	Mx = bKc
	goto ik
M5:
	bKb = *(*int32)(unsafe.Add(a, uint32(aJ)+196))
	Mx = bKb + 1
	goto ik
Nb:
	azt = azs
	goto Nc
M6:
	m.StepsLeft = b - 1
	bKf = Fn1126(m, aJ+160, aJ+188)
	a = m.M
	b = m.StepsLeft
	if bKf == 0 {
		goto MH
	}
	goto M7
M8:
	azu = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ)+272)) = uint8(azu)
	bKj = *(*int32)(unsafe.Add(a, uint32(aJ)+252))
	bKk = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bKj)+2284)), base.Ui32(azu)))
	goto M9
Na:
	m.StepsLeft = b - 1
	Fn10874(m, My, azw)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
MM:
	bKz = *(*int32)(unsafe.Add(a, uint32(tx)+4))
	bKA = *(*int32)(unsafe.Add(a, uint32(bKz)+68))
	bKB = *(*int32)(unsafe.Add(a, uint32(ts)))
	if bKA != bKB {
		goto ac
	}
	goto MN
MO:
	bKJ = *(*int32)(unsafe.Add(a, uint32(ty)+4))
	bKK = *(*int32)(unsafe.Add(a, uint32(bKJ)+68))
	bKL = *(*int32)(unsafe.Add(a, uint32(ts)))
	if bKK != bKL {
		goto ad
	}
	goto MP
MD:
	azy = azx + 16
	goto ME
Mu:
	bKW = m.G1
	tB = tA
	gM = tA + ME<<2
	azz = ME
Nd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bKX = *(*int32)(unsafe.Add(a, uint32(tB)))
	if uint32(bKX) < 2 {
		goto h
	}
	bdL = *(*int64)(unsafe.Add(a, uint32(gM)))
	if uint64(bdL) < 18446743571198377984 {
		goto h
	}
	kS = base.I32_wrap_i64(bdL)
	gN = kS & -1048576
	azA = *(*int32)(unsafe.Add(a, uint32(gN)))
	if azA == 0 {
		goto Ne
	}
	a9 = azA
Nf:
	*(*int32)(unsafe.Add(a, uint32(to)+12)) = gM
	bK7 = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+273)))
	if bK7 != 1 {
		goto h
	}
	bK8 = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	if bK8 == gM {
		goto Ng
	}
	bK9 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if bK9 == 0 {
		goto h
	}
	kT = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	azC = -2
	MH = *(*int32)(unsafe.Add(a, uint32(to+12)))
	azD = MH * -480352335
	if uint32(azD) <= 1 {
		goto Nh
	}
	tC = azD & azC
Ni:
	azE = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	azF = int32(uint32(tC) >> (uint(azE) % 32))
	azG = azF << 2
	azH = kT + azG
	MI = *(*int32)(unsafe.Add(a, uint32(azH)))
	if MI == 0 {
		goto h
	}
	azI = 32 - azE
	if kT != 0 {
		goto Nj
	}
	azJ = 0
Nk:
	azK = kT + azJ<<2
	if tC == MI&-2 {
		goto Nl
	}
Nm:
	azL = -1
	azM = int32(int64(azL<<(uint(azI)%32)) ^ int64(azL))
	azN = azM & (azF + 1)
	azO = kT + azN<<2
	azP = *(*int32)(unsafe.Add(a, uint32(azO)))
	if azP == 0 {
		goto h
	}
	MJ = 2
	MK = azP
	ML = azN
	azQ = azO
Nn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tC == MK&-2 {
		goto No
	}
Np:
	azR = (MJ + ML) & azM
	azS = kT + azR<<2
	azT = *(*int32)(unsafe.Add(a, uint32(azS)))
	if azT != 0 {
		MJ = MJ + 1
		MK = azT
		ML = azR
		azQ = azS
		goto Nn
	}
h:
	*(*int32)(unsafe.Add(a, uint32(tB))) = 0
	azX = azz - 1
	if azX != 0 {
		tB = tB + 4
		gM = gM + 24
		azz = azX
		goto Nd
	}
	goto Mv
Ne:
	MF = *(*int32)(unsafe.Add(a, uint32(gN)+32))
	bKY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(MF)+8))))
	if bKY == 0 {
		goto h
	}
	bKZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gN+int32(uint32(kS)>>6)&16380-192)))))
	if int32(uint32(bKZ)>>(uint(int32(uint32(kS)>>3))%32))&1 != 0 {
		MG = gN
		goto il
	}
	bK0 = int32(*(*uint8)(unsafe.Add(a, uint32(MF)+16)))
	if bK0 == 1 {
		goto Nq
	}
Nr:
	bK4 = *(*int32)(unsafe.Add(a, uint32(MF)+4))
	bK5 = int32(*(*uint8)(unsafe.Add(a, uint32(kS&-4096)+4)))
	bK6 = *(*int32)(unsafe.Add(a, uint32(bK5<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, bK4, kS, bK6)
	a = m.M
	b = m.StepsLeft
	bdM = *(*int64)(unsafe.Add(a, uint32(gM)))
	if uint64(bdM) < 18446743571198377984 {
		goto h
	}
	MG = base.I32_wrap_i64(bdM) & -1048576
il:
	azB = *(*int32)(unsafe.Add(a, uint32(MG)))
	if azB == 0 {
		goto h
	}
	a9 = azB
	goto Nf
Nq:
	bK1 = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	bK2 = *(*int32)(unsafe.Add(a, uint32(bK1)+68))
	bK3 = *(*int32)(unsafe.Add(a, uint32(bKW+172)))
	if bK2 != bK3 {
		MG = gN
		goto il
	}
	goto Nr
Ng:
	*(*int32)(unsafe.Add(a, uint32(a9)+28)) = 0
	goto h
Nh:
	tC = azC
	goto Ni
Nj:
	azJ = int32(1) << (uint(azI) % 32)
	goto Nk
im:
	if uint32(MM) < 2 {
		goto h
	}
	if MM&1 != 0 {
		goto Ns
	}
	*(*int32)(unsafe.Add(a, uint32(MN))) = 0
Nt:
	bLd = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	azV = 1
	azW = bLd - azV
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = azW
	bLe = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	bLf = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if bLf != 0 {
		goto Nu
	}
	tD = 0
Nv:
	if base.B2i32(uint32(tD) < 5)|base.B2i32(uint32(int32(uint32(tD)>>2)) < uint32(azW)) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	bLg = Fn1135(m, a9, int32(uint32(tD)>>1))
	a = m.M
	b = m.StepsLeft
	goto h
Nl:
	bLa = *(*int32)(unsafe.Add(a, uint32(azG+azK)))
	if bLa == MH {
		MM = MI
		MN = azH
		goto im
	}
	goto Nm
No:
	bLb = *(*int32)(unsafe.Add(a, uint32(azK+ML<<2)))
	if bLb == MH {
		MM = MK
		MN = azQ
		goto im
	}
	goto Np
Ns:
	azU = 1
	*(*int32)(unsafe.Add(a, uint32(MN))) = azU
	bLc = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = bLc + azU
	goto Nt
Nu:
	tD = azV << (uint(32-bLe) % 32)
	goto Nv
Mm:
	bLi = m.G1
	bLj = int32(*(*uint8)(unsafe.Add(a, uint32(MO)+8)))
	azY = int32(1) << (uint(32-bLj) % 32)
	gO = MP + azY<<2
	tF = MP
	azZ = azY
Nw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bLk = *(*int32)(unsafe.Add(a, uint32(tF)))
	if uint32(bLk) < 2 {
		goto x
	}
	Bm = *(*int64)(unsafe.Add(a, uint32(gO)))
	if uint64(Bm) < 18446743571198377984 {
		goto x
	}
	kU = base.I32_wrap_i64(Bm)
	tG = kU & -1048576
	az0 = *(*int32)(unsafe.Add(a, uint32(tG)))
	if az0 == 0 {
		goto Nx
	}
	kV = az0
Ny:
	*(*int32)(unsafe.Add(a, uint32(tE)+12)) = gO
	bLu = int32(*(*uint8)(unsafe.Add(a, uint32(kV)+273)))
	if bLu != 1 {
		goto x
	}
	bLv = *(*int32)(unsafe.Add(a, uint32(kV)+28))
	if bLv == gO {
		goto Nz
	}
	m.StepsLeft = b - 1
	Fn1413(m, kV, tE+12)
	a = m.M
	b = m.StepsLeft
x:
	*(*int32)(unsafe.Add(a, uint32(tF))) = 0
	az2 = azZ - 1
	if az2 != 0 {
		gO = gO + 8
		tF = tF + 4
		azZ = az2
		goto Nw
	}
	goto Mn
Nx:
	MQ = *(*int32)(unsafe.Add(a, uint32(tG)+32))
	bLl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(MQ)+8))))
	if bLl == 0 {
		goto x
	}
	bLm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(tG+int32(uint32(kU)>>6)&16380-192)))))
	if int32(uint32(bLm)>>(uint(int32(uint32(kU)>>3))%32))&1 != 0 {
		acm = Bm
		goto in
	}
	bLn = int32(*(*uint8)(unsafe.Add(a, uint32(MQ)+16)))
	if bLn == 1 {
		goto NA
	}
NB:
	bLr = *(*int32)(unsafe.Add(a, uint32(MQ)+4))
	bLs = int32(*(*uint8)(unsafe.Add(a, uint32(kU&-4096)+4)))
	bLt = *(*int32)(unsafe.Add(a, uint32(bLs<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, bLr, kU, bLt)
	a = m.M
	b = m.StepsLeft
	bdN = *(*int64)(unsafe.Add(a, uint32(gO)))
	if uint64(bdN) < 18446743571198377984 {
		goto x
	}
	acm = bdN
in:
	az1 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(acm)&-1048576)))
	if az1 == 0 {
		goto x
	}
	kV = az1
	goto Ny
NA:
	bLo = *(*int32)(unsafe.Add(a, uint32(tG)+4))
	bLp = *(*int32)(unsafe.Add(a, uint32(bLo)+68))
	bLq = *(*int32)(unsafe.Add(a, uint32(bLi+172)))
	if bLp != bLq {
		acm = Bm
		goto in
	}
	goto NB
Nz:
	*(*int32)(unsafe.Add(a, uint32(kV)+28)) = 0
	goto x
CM:
	bLy = *(*int32)(unsafe.Add(a, uint32(o)+2384))
	bLz = int32(*(*uint8)(unsafe.Add(a, uint32(bLy+az5-1))))
	az6 = bLz
	goto CN
NC:
	bLE = *(*int32)(unsafe.Add(a, uint32(o)+2388))
	if bLE != 0 {
		goto aJ
	}
	aAf = *(*int32)(unsafe.Add(a, uint32(o)+2404))
	if aAf == 0 {
		goto aJ
	}
	bLF = *(*int32)(unsafe.Add(a, uint32(o)+2400))
	bLG = int32(*(*uint8)(unsafe.Add(a, uint32(bLF+aAf-1))))
	if bLG != 128 {
		goto aJ
	}
	bLH = m.G0
	bW = bLH - 16
	m.G0 = bW
	aAg = *(*int32)(unsafe.Add(a, uint32(z)+2260))
	if aAg != 0 {
		goto ND
	}
	aAj = 0
	m.StepsLeft = b - 1
	Fn10874(m, aAj, aAj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
NE:
	aAe = 0
	m.StepsLeft = b - 1
	Fn10874(m, aAe, aAe)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
NF:
	aAd = 0
	m.StepsLeft = b - 1
	Fn10874(m, aAd, aAd)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
CO:
	cwB = int64(*(*int32)(unsafe.Add(a, uint32(kW)+8)))
	cwC = *(*int64)(unsafe.Add(a, uint32(kW)))
	bdO = cwB + cwC*1000000000
	az7 = z - -64 + gP<<3
	acn = *(*int64)(unsafe.Add(a, uint32(az7)))
	if uint64(bdO) < uint64(acn) {
		goto NG
	}
	Bn = bdO
NH:
	if gP != 0 {
		goto NI
	}
	*(*int64)(unsafe.Add(a, uint32(z)+1088)) = Bn
	az9 = *(*int32)(unsafe.Add(a, uint32(z)+2244))
	if az9 == 0 {
		goto NE
	}
	*(*int32)(unsafe.Add(a, uint32(z)+2244)) = az9 - 1
	cwD = *(*int64)(unsafe.Add(a, uint32(z)+64))
	aco = cwD
NJ:
	bdP = 9223372036854775807
	Bo = Bn - aco
	if uint64(bdP) <= uint64(Bo) {
		goto NK
	}
	bdQ = Bo
NL:
	if 0 < Bo {
		goto NM
	}
	bdR = Bo
NN:
	if uint64(aco) < uint64(Bn) {
		goto NO
	}
	acp = bdR
NP:
	aAa = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if aAa != 0 {
		goto NQ
	}
NR:
	*(*int64)(unsafe.Add(a, uint32(az7))) = 0
	aAc = z + gP<<3
	cwF = *(*int64)(unsafe.Add(a, uint32(aAc)+1104))
	*(*int64)(unsafe.Add(a, uint32(aAc)+1104)) = cwF + acp
	m.G0 = kW + 16
	goto NC
NG:
	bLC = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+2308)) = uint8(bLC)
	Bn = acn
	goto NH
NI:
	az8 = *(*int32)(unsafe.Add(a, uint32(z)+2244))
	if az8 == 0 {
		goto NF
	}
	*(*int32)(unsafe.Add(a, uint32(z)+2244)) = az8 - 1
	aco = acn
	goto NJ
NK:
	bdQ = bdP
	goto NL
NM:
	bdR = int64(-9223372036854775807 - 1)
	goto NN
NO:
	acp = bdQ
	goto NP
NQ:
	bLD = *(*int32)(unsafe.Add(a, uint32(z)+48))
	aAb = bLD + aAa*2176 + gP<<3 - 2072
	cwE = *(*int64)(unsafe.Add(a, uint32(aAb)))
	*(*int64)(unsafe.Add(a, uint32(aAb))) = cwE + acp
	goto NR
aJ:
	*(*int32)(unsafe.Add(a, uint32(ay2)+16)) = ay3
	bLU = *(*int32)(unsafe.Add(a, uint32(o)+136))
	aAl = 0
	*(*int32)(unsafe.Add(a, uint32(o)+136)) = aAl
	bLV = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5620(m, bLV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+136)) = bLU
	MV = *(*int32)(unsafe.Add(a, uint32(o)+2388))
	if MV == aAl {
		goto c5
	}
	bLW = *(*int32)(unsafe.Add(a, uint32(o)+2384))
	bLX = int32(*(*uint8)(unsafe.Add(a, uint32(bLW+MV-1))))
	if bLX != 0 {
		goto c5
	}
	aAm = MV
NS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bLY = *(*int32)(unsafe.Add(a, uint32(o)+2400))
	bLZ = *(*int32)(unsafe.Add(a, uint32(o)+2404))
	bL0 = *(*int32)(unsafe.Add(a, uint32(o)+2384))
	aAn = 1
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(bL0+aAm-aAn))))
	*(*uint8)(unsafe.Add(a, uint32(bLY+bLZ))) = uint8(fp)
	bL1 = *(*int32)(unsafe.Add(a, uint32(o)+2404))
	*(*int32)(unsafe.Add(a, uint32(o)+2404)) = bL1 + aAn
	bL2 = m.G0
	kY = bL2 - 16
	m.G0 = kY
	m.StepsLeft = b - 1
	bL3 = Fn914(m, 25349928, kY)
	a = m.M
	b = m.StepsLeft
	if uint32(fp) < 127 {
		goto NT
	}
	m.StepsLeft = b - 1
	Fn10874(m, fp, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
NU:
	goto aJ
io:
	m.StepsLeft = b - 1
	Fn10874(m, aAk, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ND:
	MR = aAg - 1
	*(*int32)(unsafe.Add(a, uint32(z)+2260)) = MR
	if MR == 0 {
		goto ip
	}
	MS = MR
NV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bLI = *(*int32)(unsafe.Add(a, uint32(z)+2256))
	MT = int32(*(*uint8)(unsafe.Add(a, uint32(bLI+MS-1))))
	if uint32((MT-127)&255) < 2 {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(z)+2260)) = MS - 1
	if MT != 0 {
		goto NW
	}
	bdS = *(*int64)(unsafe.Add(a, uint32(z)+1088))
	m.StepsLeft = b - 1
	bLJ = Fn914(m, 25349928, bW)
	a = m.M
	b = m.StepsLeft
	cwG = *(*int64)(unsafe.Add(a, uint32(z)+1096))
	bdT = 9223372036854775807
	cwH = int64(*(*int32)(unsafe.Add(a, uint32(bW)+8)))
	cwI = *(*int64)(unsafe.Add(a, uint32(bW)))
	bdU = cwH + cwI*1000000000
	Bp = bdU - bdS
	if uint64(bdT) <= uint64(Bp) {
		goto NX
	}
	bdV = Bp
NY:
	if 0 < Bp {
		goto NZ
	}
	bdW = Bp
N0:
	if uint64(bdS) < uint64(bdU) {
		goto N1
	}
	bdX = bdW
N2:
	*(*int64)(unsafe.Add(a, uint32(z)+1096)) = cwG + bdX
	aAh = *(*int32)(unsafe.Add(a, uint32(z)+2244))
	if aAh == 0 {
		goto N3
	}
	bLM = *(*int32)(unsafe.Add(a, uint32(z)+2240))
	bLN = int32(*(*uint8)(unsafe.Add(a, uint32(bLM+aAh-1))))
	m.StepsLeft = b - 1
	bLO = Fn914(m, 25349928, bW)
	a = m.M
	b = m.StepsLeft
	cwL = int64(*(*int32)(unsafe.Add(a, uint32(bW)+8)))
	cwM = *(*int64)(unsafe.Add(a, uint32(bW)))
	acq = cwL + cwM*1000000000
	kX = *(*int32)(unsafe.Add(a, uint32(z)+2244))
	if bLN == 127 {
		goto N4
	}
	if kX == 0 {
		goto N5
	}
	bLP = *(*int32)(unsafe.Add(a, uint32(z)+2240))
	MU = int32(*(*uint8)(unsafe.Add(a, uint32(bLP+kX-1))))
	if 127 <= uint32(MU) {
		aAk = MU
		goto io
	}
	bdY = *(*int64)(unsafe.Add(a, uint32(z - -64 + MU<<3)))
	if uint64(bdY) <= uint64(acq) {
		goto N6
	}
	bLQ = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+2308)) = uint8(bLQ)
	tI = kX
	Bq = bdY
c6:
	bLR = *(*int32)(unsafe.Add(a, uint32(z)+2240))
	bLS = 0
	*(*uint8)(unsafe.Add(a, uint32(bLR+tI))) = uint8(bLS)
	*(*int64)(unsafe.Add(a, uint32(z)+64)) = Bq
	bLT = *(*int32)(unsafe.Add(a, uint32(z)+2244))
	*(*int32)(unsafe.Add(a, uint32(z)+2244)) = bLT + 1
N7:
	aAi = *(*int32)(unsafe.Add(a, uint32(z)+2260))
	if aAi != 0 {
		MS = aAi
		goto NV
	}
ip:
	m.G0 = bW + 16
	goto NU
NW:
	m.StepsLeft = b - 1
	Fn3730(m, z, MT)
	a = m.M
	b = m.StepsLeft
	goto N7
NX:
	bdV = bdT
	goto NY
NZ:
	bdW = int64(-9223372036854775807 - 1)
	goto N0
N1:
	bdX = bdV
	goto N2
N3:
	m.StepsLeft = b - 1
	bLK = Fn914(m, 25349928, bW)
	a = m.M
	b = m.StepsLeft
	cwJ = int64(*(*int32)(unsafe.Add(a, uint32(bW)+8)))
	cwK = *(*int64)(unsafe.Add(a, uint32(bW)))
	bLL = *(*int32)(unsafe.Add(a, uint32(z)+2244))
	tI = bLL
	Bq = cwJ + cwK*1000000000
	goto c6
N4:
	tI = kX
	Bq = acq
	goto c6
N5:
	aAk = 127
	goto io
N6:
	tI = kX
	Bq = acq
	goto c6
c5:
	bMa = m.G0
	kZ = bMa - 16
	m.G0 = kZ
	switch int32(-36) {
	case 0:
		goto N8
	case 1:
		gQ = 128
		goto c7
	default:
	}
	aAx = *(*int32)(unsafe.Add(a, uint32(z)+2244))
	if aAx != 0 {
		goto N9
	}
	aAy = 127
Oa:
	bMd = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	k0 = bMd
Ob:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(k0) {
		goto Oc
	}
	aAz = k0 << 4
	bMe = int32(*(*uint8)(unsafe.Add(a, uint32(aAz)+uint32(_consts[61]))))
	if bMe == aAy {
		gQ = k0
		goto c7
	}
	aAA = int32(*(*uint8)(unsafe.Add(a, uint32(aAz)+uint32(_consts[62]))))
	if aAA != 127 {
		k0 = aAA
		goto Ob
	}
	m.StepsLeft = b - 1
	bMf = Fn3719(m, 30)
	a = m.M
	b = m.StepsLeft
	aAB = 66
	aAC = *(*int32)(unsafe.Add(a, uint32(z)+2244))
	if aAC == 0 {
		MW = aAB
		goto iq
	}
	bMg = *(*int32)(unsafe.Add(a, uint32(z)+2240))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(bMg+aAC-1))))
	if base.B2i32(k1 == 0)|base.B2i32(k1 == 127) != 0 {
		MW = aAB
		goto iq
	}
	if 127 <= uint32(k1) {
		goto Od
	}
	bMh = int32(*(*uint8)(unsafe.Add(a, uint32(k1<<4)+uint32(_consts[63]))))
	MW = bMh
iq:
	m.StepsLeft = b - 1
	bMi = Fn3719(m, MW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(kZ)+4)) = bMi
	*(*int32)(unsafe.Add(a, uint32(kZ))) = bMf
	m.StepsLeft = b - 1
	bMj = Fn10873(m, 8451942, kZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bMj
	base.Wasm_trap_unreachable()
	for {
	}
Oe:
	bL6 = *(*int32)(unsafe.Add(a, uint32(o)+2400))
	bL7 = *(*int32)(unsafe.Add(a, uint32(o)+2404))
	bL8 = 128
	*(*uint8)(unsafe.Add(a, uint32(bL6+bL7))) = uint8(bL8)
	bL9 = *(*int32)(unsafe.Add(a, uint32(o)+2404))
	*(*int32)(unsafe.Add(a, uint32(o)+2404)) = bL9 + 1
	goto c5
Of:
	aAw = *(*int32)(unsafe.Add(a, uint32(o)+2388))
	if aAw != 0 {
		aAm = aAw
		goto NS
	}
	goto Oe
Og:
	aAv = 0
	m.StepsLeft = b - 1
	Fn10874(m, aAv, aAv)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Oh:
	aAu = 0
	m.StepsLeft = b - 1
	Fn10874(m, aAu, aAu)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
NT:
	cwN = int64(*(*int32)(unsafe.Add(a, uint32(kY)+8)))
	cwO = *(*int64)(unsafe.Add(a, uint32(kY)))
	bdZ = cwN + cwO*1000000000
	aAo = z - -64 + fp<<3
	acr = *(*int64)(unsafe.Add(a, uint32(aAo)))
	if uint64(bdZ) < uint64(acr) {
		goto Oi
	}
	Br = bdZ
Oj:
	if fp != 0 {
		goto Ok
	}
	*(*int64)(unsafe.Add(a, uint32(z)+1088)) = Br
	aAq = *(*int32)(unsafe.Add(a, uint32(z)+2244))
	if aAq == 0 {
		goto Og
	}
	*(*int32)(unsafe.Add(a, uint32(z)+2244)) = aAq - 1
	cwP = *(*int64)(unsafe.Add(a, uint32(z)+64))
	acs = cwP
Ol:
	bd0 = 9223372036854775807
	Bs = Br - acs
	if uint64(bd0) <= uint64(Bs) {
		goto Om
	}
	bd1 = Bs
On:
	if 0 < Bs {
		goto Oo
	}
	bd2 = Bs
Op:
	if uint64(acs) < uint64(Br) {
		goto Oq
	}
	act = bd2
Or:
	aAr = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if aAr != 0 {
		goto Os
	}
Ot:
	*(*int64)(unsafe.Add(a, uint32(aAo))) = 0
	aAt = z + fp<<3
	cwR = *(*int64)(unsafe.Add(a, uint32(aAt)+1104))
	*(*int64)(unsafe.Add(a, uint32(aAt)+1104)) = cwR + act
	m.G0 = kY + 16
	goto Of
Oi:
	bL4 = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+2308)) = uint8(bL4)
	Br = acr
	goto Oj
Ok:
	aAp = *(*int32)(unsafe.Add(a, uint32(z)+2244))
	if aAp == 0 {
		goto Oh
	}
	*(*int32)(unsafe.Add(a, uint32(z)+2244)) = aAp - 1
	acs = acr
	goto Ol
Om:
	bd1 = bd0
	goto On
Oo:
	bd2 = int64(-9223372036854775807 - 1)
	goto Op
Oq:
	act = bd1
	goto Or
Os:
	bL5 = *(*int32)(unsafe.Add(a, uint32(z)+48))
	aAs = bL5 + aAr*2176 + fp<<3 - 2072
	cwQ = *(*int64)(unsafe.Add(a, uint32(aAs)))
	*(*int64)(unsafe.Add(a, uint32(aAs))) = cwQ + act
	goto Ot
Ou:
	bMk = m.G0
	d4 = bMk - 16
	m.G0 = d4
	aAD = *(*int32)(unsafe.Add(a, uint32(z)+2244))
	if aAD == 0 {
		goto Ov
	}
	bMn = *(*int32)(unsafe.Add(a, uint32(z)+2240))
	bMo = int32(*(*uint8)(unsafe.Add(a, uint32(bMn+aAD-1))))
	m.StepsLeft = b - 1
	bMp = Fn914(m, 25349928, d4)
	a = m.M
	b = m.StepsLeft
	cwU = int64(*(*int32)(unsafe.Add(a, uint32(d4)+8)))
	cwV = *(*int64)(unsafe.Add(a, uint32(d4)))
	acu = cwU + cwV*1000000000
	aAE = 127
	k2 = *(*int32)(unsafe.Add(a, uint32(z)+2244))
	if bMo == aAE {
		goto Ow
	}
	if k2 == 0 {
		aAF = aAE
		goto ir
	}
	bMq = *(*int32)(unsafe.Add(a, uint32(z)+2240))
	MX = int32(*(*uint8)(unsafe.Add(a, uint32(bMq+k2-1))))
	if 127 <= uint32(MX) {
		aAF = MX
		goto ir
	}
	bd3 = *(*int64)(unsafe.Add(a, uint32(z - -64 + MX<<3)))
	if uint64(bd3) <= uint64(acu) {
		goto Ox
	}
	bMr = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+2308)) = uint8(bMr)
	tJ = k2
	Bt = bd3
c8:
	bMs = *(*int32)(unsafe.Add(a, uint32(z)+2240))
	*(*uint8)(unsafe.Add(a, uint32(bMs+tJ))) = uint8(gQ)
	bMt = *(*int32)(unsafe.Add(a, uint32(z)+2244))
	*(*int32)(unsafe.Add(a, uint32(z)+2244)) = bMt + 1
	if 127 <= uint32(gQ) {
		goto Oy
	}
	*(*int64)(unsafe.Add(a, uint32(z+gQ<<3)+64)) = Bt
	m.G0 = d4 + 16
	tK = 0
	*(*int32)(unsafe.Add(a, uint32(o)+3276)) = tK
	cwW = *(*int64)(unsafe.Add(a, uint32(o)+3208))
	*(*int64)(unsafe.Add(a, uint32(o)+3208)) = cwW + 1
	*(*uint8)(unsafe.Add(a, uint32(an)+172)) = uint8(tK)
	*(*uint8)(unsafe.Add(a, uint32(an)+168)) = uint8(tK)
	bMu = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o)+3188)), base.Ui32(int32(1))))
	aAG = *(*int32)(unsafe.Add(a, uint32(o)+112))
	aAH = aAG << 2
	k3 = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if aAG == tK {
		k4 = k3
		goto is
	}
	bMv = *(*int32)(unsafe.Add(a, uint32(k3)))
	bMw = *(*int32)(unsafe.Add(a, uint32(bMv)+12))
	if bMw != 0 {
		k4 = k3
		goto is
	}
	MY = aAH - 4
	aAI = k3
Oz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if MY == 0 {
		goto c9
	}
	aAJ = 4
	MZ = aAI + aAJ
	bMx = *(*int32)(unsafe.Add(a, uint32(MZ)))
	bMy = *(*int32)(unsafe.Add(a, uint32(bMx)+12))
	if bMy == 0 {
		MY = MY - aAJ
		aAI = MZ
		goto Oz
	}
	k4 = MZ
is:
	aAK = aAH + k3
	if k4 == aAK {
		goto c9
	}
	bMz = *(*int32)(unsafe.Add(a, uint32(k4)))
	I = bMz
	fq = k4
OA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 25953020
	*(*int32)(unsafe.Add(a, uint32(I)+568)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+564)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+560)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+556)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+552)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+548)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+544)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+540)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+536)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+532)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+528)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+524)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+520)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+516)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+512)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+508)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+504)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+500)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+496)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+492)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+488)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+484)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+480)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+476)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+472)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+468)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+464)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+460)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+456)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+452)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+448)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+444)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+440)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+436)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+432)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+428)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+424)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+420)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+416)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+412)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+408)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+404)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+400)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+396)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+392)) = P
	M0 = *(*int32)(unsafe.Add(a, uint32(fq)))
	bMA = int32(*(*uint8)(unsafe.Add(a, uint32(M0)+16)))
	if bMA == 1 {
		goto OB
	}
	aAL = 2
OC:
	*(*int32)(unsafe.Add(a, uint32(M0)+12)) = aAL
	bMB = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(M0)+8)), uint32(bMB))
	bMC = *(*int32)(unsafe.Add(a, uint32(fq)))
	M1 = 0
OD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aAM = M1 + bMC
	M2 = aAM + 752
	M3 = *(*int32)(unsafe.Add(a, uint32(M2)))
	if M3 != 0 {
		goto OE
	}
OF:
	aAO = M1 + 4
	if aAO != 180 {
		M1 = aAO
		goto OD
	}
	bMG = *(*int32)(unsafe.Add(a, uint32(fq)))
	M5 = 0
OG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tL = M5 + bMG
	aAP = tL + 752
	bMH = *(*int32)(unsafe.Add(a, uint32(aAP)))
	aAQ = tL + 572
	bMI = *(*int32)(unsafe.Add(a, uint32(aAQ)))
	*(*int32)(unsafe.Add(a, uint32(aAP))) = bMI
	*(*int32)(unsafe.Add(a, uint32(aAQ))) = bMH
	aAR = tL + 756
	cwX = *(*int64)(unsafe.Add(a, uint32(aAR)))
	aAS = tL + 576
	cwY = *(*int64)(unsafe.Add(a, uint32(aAS)))
	*(*int64)(unsafe.Add(a, uint32(aAR))) = cwY
	*(*int64)(unsafe.Add(a, uint32(aAS))) = cwX
	aAT = M5 + 12
	if aAT != 180 {
		M5 = aAT
		goto OG
	}
	M6 = an + 168
	M7 = *(*int32)(unsafe.Add(a, uint32(fq)))
	al = M7 + 996
	bMJ = int32(*(*uint8)(unsafe.Add(a, uint32(al)+292)))
	if bMJ != 2 {
		goto OH
	}
OI:
	bML = int32(*(*uint8)(unsafe.Add(a, uint32(M6)+4)))
	if bML == 0 {
		goto OJ
	}
OK:
	m.StepsLeft = b - 1
	Fn3413(m, al)
	a = m.M
	b = m.StepsLeft
OL:
	aAW = *(*int32)(unsafe.Add(a, uint32(al)+8))
	aAX = 0
	*(*int32)(unsafe.Add(a, uint32(aAW)+uint32(_consts[90]))) = aAX
	*(*int64)(unsafe.Add(a, uint32(aAW)+uint32(_consts[91]))) = 0
	bMO = *(*int32)(unsafe.Add(a, uint32(al)+280))
	bMP = *(*int32)(unsafe.Add(a, uint32(al)+272))
	*(*int32)(unsafe.Add(a, uint32(al)+280)) = bMP
	*(*int32)(unsafe.Add(a, uint32(al)+272)) = bMO
	tM = *(*int32)(unsafe.Add(a, uint32(al)+164))
	if tM != 0 {
		goto OM
	}
	aAY = -1
ON:
	if tM&1 != 0 {
		goto OO
	}
	M8 = aAY
OP:
	if 16 < uint32(M8) {
		goto da
	}
	tN = M8
OQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(M7+1092+tN<<2))) = 0
	if tN == 16 {
		goto da
	}
	aAZ = int32(-2) << (uint(tN) % 32) & tM
	if aAZ == 0 {
		goto da
	}
	aA0 = base.I32_ctz(aAZ)
	if uint32(aA0) < 17 {
		tN = aA0
		goto OQ
	}
da:
	M9 = 0
	*(*int32)(unsafe.Add(a, uint32(al)+164)) = M9
	bMQ = *(*int32)(unsafe.Add(a, uint32(al)+172))
	bMR = *(*int32)(unsafe.Add(a, uint32(al)+20))
	*(*int32)(unsafe.Add(a, uint32(al)+172)) = bMR
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = bMQ
	aA1 = *(*int32)(unsafe.Add(a, uint32(al)+252))
	*(*int32)(unsafe.Add(a, uint32(al)+252)) = M9
	bMS = *(*int32)(unsafe.Add(a, uint32(al)+260))
	bMT = *(*int32)(unsafe.Add(a, uint32(al)+256))
	tO = bMS | bMT
	if tO != 0 {
		goto OR
	}
	aA2 = -1
OS:
	if tO&1 != 0 {
		goto OT
	}
	Na = aA2
OU:
	if 17 < uint32(Na) {
		d5 = aA1
		goto db
	}
	k5 = aA1
	tP = Na
OV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA3 = M7 + 1180 + tP<<2
	k6 = *(*int32)(unsafe.Add(a, uint32(aA3)))
	if k6 != 0 {
		goto OW
	}
	k7 = k5
OX:
	if tP == 17 {
		d5 = k7
		goto db
	}
	aA6 = int32(-2) << (uint(tP) % 32) & tO
	if aA6 == 0 {
		d5 = k7
		goto db
	}
	aA7 = base.I32_ctz(aA6)
	if uint32(aA7) < 18 {
		k5 = k7
		tP = aA7
		goto OV
	}
	d5 = k7
db:
	*(*int64)(unsafe.Add(a, uint32(al)+256)) = 0
	if d5 == 0 {
		goto it
	}
	aA8 = *(*int32)(unsafe.Add(a, uint32(al)+172))
	if aA8 == 0 {
		goto OY
	}
	bMW = *(*int32)(unsafe.Add(a, uint32(aA8)+16))
	Ne = -2
	Nf = bMW & Ne
	Ng = *(*int32)(unsafe.Add(a, uint32(Nf)+12))
	bMX = *(*int32)(unsafe.Add(a, uint32(d5)+16))
	*(*int32)(unsafe.Add(a, uint32(Nf)+12)) = d5
	*(*int32)(unsafe.Add(a, uint32(d5)+16)) = Nf
	aA9 = bMX & Ne
	*(*int32)(unsafe.Add(a, uint32(aA9)+12)) = Ng
	*(*int32)(unsafe.Add(a, uint32(Ng&Ne)+16)) = Ng&1 | aA9
it:
	bMY = int32(*(*uint8)(unsafe.Add(a, uint32(al)+292)))
	if bMY == 2 {
		goto OZ
	}
O0:
	bM0 = 1
	*(*uint8)(unsafe.Add(a, uint32(al)+293)) = uint8(bM0)
	tQ = *(*int32)(unsafe.Add(a, uint32(fq)))
	aBa = *(*int32)(unsafe.Add(a, uint32(tQ)+1756))
	if aBa == 0 {
		goto K
	}
	Nh = *(*int32)(unsafe.Add(a, uint32(tQ)+1752))
	tR = Nh
O1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aBb = *(*int32)(unsafe.Add(a, uint32(tR)))
	bM2 = *(*int32)(unsafe.Add(a, uint32(aBb)+64))
	if bM2 == 0 {
		goto O2
	}
	aBc = tR
	tS = aBb
O3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM3 = *(*int32)(unsafe.Add(a, uint32(tS)+60))
	Nj = bM3
O4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM4 = *(*int32)(unsafe.Add(a, uint32(Nj)))
	bM5 = 0
	*(*uint8)(unsafe.Add(a, uint32(bM4)+837)) = uint8(bM5)
	Nk = Nj + 4
	aBd = *(*int32)(unsafe.Add(a, uint32(tS)+60))
	if uint32(Nk) < uint32(aBd) {
		goto O5
	}
	bM6 = *(*int32)(unsafe.Add(a, uint32(tS)+64))
	if uint32(Nk) < uint32(aBd+bM6<<2) {
		Nj = Nk
		goto O4
	}
O5:
	Nl = aBc + 4
	Nm = *(*int32)(unsafe.Add(a, uint32(tQ)+1752))
	if uint32(Nl) < uint32(Nm) {
		goto K
	}
	bM7 = *(*int32)(unsafe.Add(a, uint32(tQ)+1756))
	aBe = Nm + bM7<<2
	if uint32(aBe) <= uint32(Nl) {
		goto K
	}
	tT = Nl
O6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aBf = *(*int32)(unsafe.Add(a, uint32(tT)))
	bM8 = *(*int32)(unsafe.Add(a, uint32(aBf)+64))
	if bM8 != 0 {
		aBc = tT
		tS = aBf
		goto O3
	}
	Nn = tT + 4
	if uint32(Nn) < uint32(Nm) {
		goto K
	}
	if uint32(Nn) < uint32(aBe) {
		tT = Nn
		goto O6
	}
K:
	tU = fq + 4
O7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tU == aAK {
		goto c9
	}
	aBg = *(*int32)(unsafe.Add(a, uint32(tU)))
	aBh = tU + 4
	bM9 = *(*int32)(unsafe.Add(a, uint32(aBg)+12))
	if bM9 == 0 {
		tU = aBh
		goto O7
	}
	I = aBg
	fq = aBh - 4
	goto OA
Oc:
	m.StepsLeft = b - 1
	Fn10874(m, k0, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	m.G0 = kZ + 16
	goto Ou
N8:
	gQ = 127
	goto c7
N9:
	bMb = *(*int32)(unsafe.Add(a, uint32(z)+2240))
	bMc = int32(*(*uint8)(unsafe.Add(a, uint32(bMb+aAx-1))))
	aAy = bMc
	goto Oa
Od:
	m.StepsLeft = b - 1
	Fn10874(m, k1, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Oy:
	m.StepsLeft = b - 1
	Fn10874(m, gQ, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ir:
	m.StepsLeft = b - 1
	Fn10874(m, aAF, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ov:
	m.StepsLeft = b - 1
	bMl = Fn914(m, 25349928, d4)
	a = m.M
	b = m.StepsLeft
	cwS = int64(*(*int32)(unsafe.Add(a, uint32(d4)+8)))
	cwT = *(*int64)(unsafe.Add(a, uint32(d4)))
	bMm = *(*int32)(unsafe.Add(a, uint32(z)+2244))
	tJ = bMm
	Bt = cwS + cwT*1000000000
	goto c8
Ow:
	tJ = k2
	Bt = acu
	goto c8
Ox:
	tJ = k2
	Bt = acu
	goto c8
c9:
	bNa = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+3188)), base.Ui32(int32(1))))
	bNb = int32(*(*uint8)(unsafe.Add(a, uint32(an)+172)))
	if bNb != 0 {
		goto O8
	}
O9:
	aBp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+2660))))
	*(*int32)(unsafe.Add(a, uint32(o)+2664)) = aBp
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+2668)), uint32(aBp))
	bNg = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o)+3188)), base.Ui32(int32(1))))
	aBq = *(*int32)(unsafe.Add(a, uint32(o)+112))
	aBr = aBq << 2
	k8 = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if aBq == 0 {
		k9 = k8
		goto iu
	}
	bNh = *(*int32)(unsafe.Add(a, uint32(k8)))
	bNi = *(*int32)(unsafe.Add(a, uint32(bNh)+12))
	if bNi != 0 {
		k9 = k8
		goto iu
	}
	aBs = k8
	Nx = aBr - 4
Pa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Nx == 0 {
		goto dc
	}
	aBt = 4
	Ny = aBs + aBt
	bNj = *(*int32)(unsafe.Add(a, uint32(Ny)))
	bNk = *(*int32)(unsafe.Add(a, uint32(bNj)+12))
	if bNk == 0 {
		aBs = Ny
		Nx = Nx - aBt
		goto Pa
	}
	k9 = Ny
iu:
	aBu = k8 + aBr
	if k9 == aBu {
		goto dc
	}
	bNl = *(*int32)(unsafe.Add(a, uint32(k9)))
	aBv = k9
	bX = bNl
Pb:
	q++
	if q&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aBw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bX)+20))))
	*(*int32)(unsafe.Add(a, uint32(bX)+24)) = aBw
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bX)+28)), uint32(aBw))
	aBx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bX)+48))))
	*(*int32)(unsafe.Add(a, uint32(bX)+52)) = aBx
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bX)+56)), uint32(aBx))
	aBy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bX)+72))))
	*(*int32)(unsafe.Add(a, uint32(bX)+76)) = aBy
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bX)+80)), uint32(aBy))
	*(*int64)(unsafe.Add(a, uint32(bX)+136)) = 0
	tY = aBv + 4
Pc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tY == aBu {
		goto dc
	}
	aBz = *(*int32)(unsafe.Add(a, uint32(tY)))
	aBA = tY + 4
	bNm = *(*int32)(unsafe.Add(a, uint32(aBz)+12))
	if bNm == 0 {
		tY = aBA
		goto Pc
	}
	aBv = aBA - 4
	bX = aBz
	goto Pb
OB:
	aAL = 3
	goto OC
OE:
	aAN = aAM + 572
	M4 = *(*int32)(unsafe.Add(a, uint32(aAN)))
	if M4 == 0 {
		goto Pd
	}
	bMD = *(*int32)(unsafe.Add(a, uint32(M4)+8))
	bME = *(*int32)(unsafe.Add(a, uint32(M3)+8))
	*(*int32)(unsafe.Add(a, uint32(M4)+8)) = bME
	bMF = *(*int32)(unsafe.Add(a, uint32(M2)))
	*(*int32)(unsafe.Add(a, uint32(bMF)+8)) = bMD
Pe:
	*(*int32)(unsafe.Add(a, uint32(M2))) = 0
	goto OF
Pd:
	*(*int32)(unsafe.Add(a, uint32(aAN))) = M3
	goto Pe
Pf:
	bM1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(bM1+40))) = aAV
	goto k
OH:
	bMK = int32(*(*uint8)(unsafe.Add(a, uint32(al)+293)))
	if bMK != 2 {
		goto OL
	}
	goto OI
OJ:
	bMM = *(*int32)(unsafe.Add(a, uint32(al)+8))
	aAU = bMM + 6328
	*(*int32)(unsafe.Add(a, uint32(M6))) = aAU
	m.StepsLeft = b - 1
	aAV = Fn1044(m, aAU)
	a = m.M
	b = m.StepsLeft
	if aAV != 0 {
		goto Pf
	}
	bMN = 1
	*(*uint8)(unsafe.Add(a, uint32(M6)+4)) = uint8(bMN)
	goto OK
OM:
	aAY = base.I32_ctz(tM)
	goto ON
OO:
	M8 = aAX
	goto OP
OR:
	aA2 = base.I32_ctz(tO)
	goto OS
OT:
	Na = M9
	goto OU
OW:
	if k5 == 0 {
		goto Pg
	}
	bMU = *(*int32)(unsafe.Add(a, uint32(k5)+16))
	Nb = -2
	Nc = bMU & Nb
	Nd = *(*int32)(unsafe.Add(a, uint32(Nc)+12))
	bMV = *(*int32)(unsafe.Add(a, uint32(k6)+16))
	*(*int32)(unsafe.Add(a, uint32(Nc)+12)) = k6
	*(*int32)(unsafe.Add(a, uint32(k6)+16)) = Nc
	aA4 = bMV & Nb
	*(*int32)(unsafe.Add(a, uint32(aA4)+12)) = Nd
	*(*int32)(unsafe.Add(a, uint32(Nd&Nb)+16)) = Nd&1 | aA4
	aA5 = k5
Ph:
	*(*int32)(unsafe.Add(a, uint32(aA3))) = 0
	k7 = aA5
	goto OX
Pg:
	aA5 = k6
	goto Ph
OY:
	*(*int32)(unsafe.Add(a, uint32(al)+172)) = d5
	goto it
OZ:
	bMZ = 1
	*(*uint8)(unsafe.Add(a, uint32(al)+296)) = uint8(bMZ)
	goto O0
O2:
	Ni = tR + 4
	if uint32(Ni) < uint32(Nh) {
		goto K
	}
	if uint32(Ni) < uint32(Nh+aBa<<2) {
		tR = Ni
		goto O1
	}
	goto K
O8:
	cV = *(*int32)(unsafe.Add(a, uint32(an)+168))
	No = 0
	tV = *(*int32)(unsafe.Add(a, uint32(cV)))
	aBi = tV & 128
	bNc = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	aBj = tV & 15
	if aBj == No {
		Nq = No
		Nr = No
		goto dd
	}
	aBk = m.G1
	tW = aBk + 52
	bNd = *(*int32)(unsafe.Add(a, uint32(tW)+20))
	aBl = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if bNd != aBl&1073741823 {
		Nv = 63
		goto de
	}
	if tV&3 != 1 {
		goto iv
	}
	aBm = *(*int32)(unsafe.Add(a, uint32(cV)+20))
	if aBm == 0 {
		goto iv
	}
	*(*int32)(unsafe.Add(a, uint32(cV)+20)) = aBm - 1
	Nw = 0
Pi:
	if Nw != 0 {
		cA = Nw
		goto o
	}
	goto O9
de:
	Nw = Nv
	goto Pi
dd:
	Ns = cV + 4
Pj:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nt = *(*int32)(unsafe.Add(a, uint32(Ns)))
	bNe = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(Ns))), base.Ui32(Nt), base.Ui32(Nq)))
	if Nt != bNe {
		goto Pj
	}
	Nu = 0
	if base.B2i32(aBj == Nu)|base.B2i32(aBi == Nu) == Nu {
		goto Pk
	}
Pl:
	tX = 0
	if base.B2i32(bNc == tX)&base.B2i32(tX <= Nt) != 0 {
		Nv = tX
		goto de
	}
	bNf = base.AtomicNotify(m, Ns, int32(0), int32(1))
	Nv = tX
	goto de
iv:
	if aBi != 0 {
		goto Pm
	}
Pn:
	aBn = aBl << 1 & (tV << 29) >> 31 & 2147483647
	aBo = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	Np = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	*(*int32)(unsafe.Add(a, uint32(aBo))) = Np
	if Np == aBk+124 {
		Nq = aBn
		Nr = tW
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(Np-4))) = aBo
	Nq = aBn
	Nr = tW
	goto dd
Pm:
	*(*int32)(unsafe.Add(a, uint32(tW)+80)) = cV + 16
	goto Pn
Pk:
	*(*int32)(unsafe.Add(a, uint32(Nr)+80)) = 0
	goto Pl
dc:
	aBB = 1
	bNn = 3188
	bNo = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+3188)), base.Ui32(aBB)))
	la = *(*int32)(unsafe.Add(a, uint32(o)+144))
	bNp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(la)+2660))))
	*(*int32)(unsafe.Add(a, uint32(o)+2320)) = bNp
	bNq = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(la)+3188)), base.Ui32(aBB)))
	aBC = *(*int32)(unsafe.Add(a, uint32(la)+112))
	if aBC == 0 {
		goto iw
	}
	lb = *(*int32)(unsafe.Add(a, uint32(la)+108))
	aBD = *(*int32)(unsafe.Add(a, uint32(o)+2332))
	aBE = aBC << 2
	aBF = 4
	aBG = aBE - aBF
	if aBG&aBF != 0 {
		goto Po
	}
	bNr = *(*int32)(unsafe.Add(a, uint32(lb)))
	bNs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bNr)+48))))
	aBH = bNs + aBD
	*(*int32)(unsafe.Add(a, uint32(o)+2332)) = aBH
	aBI = *(*int32)(unsafe.Add(a, uint32(lb)))
	bNt = *(*int32)(unsafe.Add(a, uint32(aBI)+12))
	if bNt != 0 {
		goto Pp
	}
Pq:
	aBJ = aBH
	aBK = lb + 4
Pr:
	if aBG == 0 {
		goto iw
	}
	lc = aBK
	aBL = aBJ
Ps:
	q++
	if q&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bNw = *(*int32)(unsafe.Add(a, uint32(lc)))
	bNx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bNw)+48))))
	aBM = bNx + aBL
	*(*int32)(unsafe.Add(a, uint32(o)+2332)) = aBM
	aBN = *(*int32)(unsafe.Add(a, uint32(lc)))
	bNy = *(*int32)(unsafe.Add(a, uint32(aBN)+12))
	if bNy != 0 {
		goto Pt
	}
Pu:
	aBO = lc + 4
	bNB = *(*int32)(unsafe.Add(a, uint32(aBO)))
	bNC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bNB)+48))))
	aBP = bNC + aBM
	*(*int32)(unsafe.Add(a, uint32(o)+2332)) = aBP
	aBQ = *(*int32)(unsafe.Add(a, uint32(aBO)))
	bND = *(*int32)(unsafe.Add(a, uint32(aBQ)+12))
	if bND != 0 {
		goto Pv
	}
Pw:
	aBR = lc + 8
	if aBR != lb+aBE {
		lc = aBR
		aBL = aBP
		goto Ps
	}
iw:
	bNG = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(la)+3188)), base.Ui32(int32(1))))
	bNH = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+3239)) = uint16(bNH)
	bNI = *(*int32)(unsafe.Add(a, uint32(o)))
	bNJ = *(*int32)(unsafe.Add(a, uint32(bNI)+64))
	if bNJ != 0 {
		goto Px
	}
Py:
	bNY = *(*int32)(unsafe.Add(a, uint32(o)+2612))
	aB7 = bNY
Pz:
	if 2 <= uint32(aB7) {
		goto PA
	}
PB:
	bN2 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[92]))))
	if bN2 != 1 {
		goto ag
	}
	bN3 = *(*int32)(unsafe.Add(a, uint32(o)+2328))
	bN4 = *(*int32)(unsafe.Add(a, uint32(o)+2800))
	if uint32(bN3) < uint32(bN4) {
		goto ag
	}
	bN5 = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+3239)) = uint8(bN5)
ag:
	bN8 = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+3280)), uint32(bN8))
	aCi = *(*int32)(unsafe.Add(a, uint32(o)+2612))
	if aCi != 0 {
		goto PC
	}
PD:
	bOd = *(*int32)(unsafe.Add(a, uint32(o)))
	bOe = int32(*(*uint8)(unsafe.Add(a, uint32(bOd)+uint32(_consts[1]))))
	if bOe == 0 {
		goto PE
	}
	d6 = o
	aD5 = dN
	aD6 = dO
	aD7 = dP
	aD8 = an
	aD9 = dQ
	Y = z
	aEa = dR
	aEb = dS
	aEc = dT
	aEd = dU
	aEe = dV
	aEf = dW
	aEg = dX
	aEh = dY
	aEi = dZ
	aEj = d0
PF:
	aEk = *(*int32)(unsafe.Add(a, uint32(d6)+2388))
	if aEk != 0 {
		goto PG
	}
	aEl = 127
PH:
	gT = aEl & 255
	bQI = m.G0
	lt = bQI - 16
	m.G0 = lt
	m.StepsLeft = b - 1
	bQJ = Fn914(m, 25349928, lt)
	a = m.M
	b = m.StepsLeft
	if uint32(gT) < 127 {
		goto PI
	}
	m.StepsLeft = b - 1
	Fn10874(m, gT, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Po:
	aBJ = aBD
	aBK = lb
	goto Pr
Pp:
	bNu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aBI)+20))))
	bNv = *(*int32)(unsafe.Add(a, uint32(o)+2328))
	*(*int32)(unsafe.Add(a, uint32(o)+2328)) = bNu + bNv
	goto Pq
Pt:
	bNz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aBN)+20))))
	bNA = *(*int32)(unsafe.Add(a, uint32(o)+2328))
	*(*int32)(unsafe.Add(a, uint32(o)+2328)) = bNz + bNA
	goto Pu
Pv:
	bNE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aBQ)+20))))
	bNF = *(*int32)(unsafe.Add(a, uint32(o)+2328))
	*(*int32)(unsafe.Add(a, uint32(o)+2328)) = bNE + bNF
	goto Pw
Px:
	tZ = *(*int32)(unsafe.Add(a, uint32(o)+2612))
	bNK = *(*int32)(unsafe.Add(a, uint32(o)+3232))
	if tZ == bNK {
		aB7 = tZ
		goto Pz
	}
	aBS = 25954296
	*(*int32)(unsafe.Add(a, uint32(an)+184)) = aBS
	*(*int64)(unsafe.Add(a, uint32(an)+172)) = 4294967296
	aBT = an + 180
	*(*int32)(unsafe.Add(a, uint32(an)+168)) = aBT
	m.StepsLeft = b - 1
	aBU = Fn1044(m, aBS)
	a = m.M
	b = m.StepsLeft
	if aBU != 0 {
		h9 = aBU
		goto F
	}
	Nz = *(*int32)(unsafe.Add(a, _consts[12]))
	bNL = *(*int32)(unsafe.Add(a, uint32(Nz)+88))
	bNM = *(*int32)(unsafe.Add(a, uint32(o)+3232))
	NA = bNL - bNM + tZ
	aBV = *(*int32)(unsafe.Add(a, uint32(Nz)+4))
	bNN = base.B2i32(uint32(aBV) < uint32(NA))
	if bNN == 0 {
		goto PJ
	}
PK:
	cW = *(*int32)(unsafe.Add(a, uint32(an)+184))
	NB = 0
	t0 = *(*int32)(unsafe.Add(a, uint32(cW)))
	aBW = t0 & 128
	bNO = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	aBX = t0 & 15
	if aBX == NB {
		ND = NB
		NE = NB
		goto df
	}
	aBY = m.G1
	t1 = aBY + 52
	bNP = *(*int32)(unsafe.Add(a, uint32(t1)+20))
	aBZ = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if bNP != aBZ&1073741823 {
		NI = 63
		goto dg
	}
	if t0&3 != 1 {
		goto ix
	}
	aB0 = *(*int32)(unsafe.Add(a, uint32(cW)+20))
	if aB0 == 0 {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(cW)+20)) = aB0 - 1
	NJ = 0
PL:
	if NJ != 0 {
		cA = NJ
		goto o
	}
	bNS = *(*int32)(unsafe.Add(a, uint32(an)+172))
	if bNS != 0 {
		goto PM
	}
PN:
	*(*int32)(unsafe.Add(a, uint32(an)+172)) = 0
	aB6 = *(*int32)(unsafe.Add(a, uint32(an)+168))
	if aBT != aB6 {
		goto PO
	}
PP:
	if uint32(aBV) < uint32(NA) {
		goto ag
	}
	goto Py
PJ:
	*(*int32)(unsafe.Add(a, uint32(Nz)+88)) = NA
	*(*int32)(unsafe.Add(a, uint32(o)+3232)) = tZ
	goto PK
dg:
	NJ = NI
	goto PL
df:
	NF = cW + 4
PQ:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	NG = *(*int32)(unsafe.Add(a, uint32(NF)))
	bNQ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(NF))), base.Ui32(NG), base.Ui32(ND)))
	if NG != bNQ {
		goto PQ
	}
	NH = 0
	if base.B2i32(aBX == NH)|base.B2i32(aBW == NH) == NH {
		goto PR
	}
PS:
	t2 = 0
	if base.B2i32(bNO == t2)&base.B2i32(t2 <= NG) != 0 {
		NI = t2
		goto dg
	}
	bNR = base.AtomicNotify(m, NF, int32(0), int32(1))
	NI = t2
	goto dg
ix:
	if aBW != 0 {
		goto PT
	}
PU:
	aB1 = aBZ << 1 & (t0 << 29) >> 31 & 2147483647
	aB2 = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	NC = *(*int32)(unsafe.Add(a, uint32(cW)+16))
	*(*int32)(unsafe.Add(a, uint32(aB2))) = NC
	if NC == aBY+124 {
		ND = aB1
		NE = t1
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(NC-4))) = aB2
	ND = aB1
	NE = t1
	goto df
PT:
	*(*int32)(unsafe.Add(a, uint32(t1)+80)) = cW + 16
	goto PU
PR:
	*(*int32)(unsafe.Add(a, uint32(NE)+80)) = 0
	goto PS
PM:
	aB3 = 0
	NK = aB3
	aB4 = aB3
PV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bNT = *(*int32)(unsafe.Add(a, uint32(an)+168))
	bNU = *(*int32)(unsafe.Add(a, uint32(bNT+NK)))
	bNV = *(*int32)(unsafe.Add(a, _consts[12]))
	bNW = *(*int32)(unsafe.Add(a, uint32(bNV)+324))
	m.StepsLeft = b - 1
	m.T0[bNW].(func(*base.Module, int32))(m, bNU)
	a = m.M
	b = m.StepsLeft
	aB5 = aB4 + 1
	bNX = *(*int32)(unsafe.Add(a, uint32(an)+172))
	if uint32(aB5) < uint32(bNX) {
		NK = NK + 4
		aB4 = aB5
		goto PV
	}
	goto PN
PO:
	m.StepsLeft = b - 1
	Fn1062(m, aB6)
	a = m.M
	b = m.StepsLeft
	goto PP
PW:
	bN6 = *(*int32)(unsafe.Add(a, uint32(ck)+40))
	aCg = *(*int32)(unsafe.Add(a, uint32(ck)+48))
	aCh = bN6 - aCg
	if aCh == 0 {
		goto ag
	}
	bN7 = *(*int32)(unsafe.Add(a, uint32(ck)+36))
	base.MemoryFill(m, bN7+aCg<<2, int32(159), aCh)
	goto ag
PA:
	NL = 4
	aB8 = 1
PX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bNZ = *(*int32)(unsafe.Add(a, uint32(o)+2608))
	ck = *(*int32)(unsafe.Add(a, uint32(bNZ+NL)))
	aB9 = *(*int32)(unsafe.Add(a, uint32(ck)+36))
	bN0 = *(*int32)(unsafe.Add(a, uint32(ck)+40))
	if bN0 != 4096 {
		goto PY
	}
	aCc = aB9
PZ:
	aCd = *(*int32)(unsafe.Add(a, uint32(ck)+48))
	aCe = 4096 - aCd
	if aCe != 0 {
		goto P0
	}
P1:
	aCf = aB8 + 1
	bN1 = *(*int32)(unsafe.Add(a, uint32(o)+2612))
	if uint32(aCf) < uint32(bN1) {
		NL = NL + 4
		aB8 = aCf
		goto PX
	}
	goto PB
PY:
	m.StepsLeft = b - 1
	NM = Fn1064(m, aB9, 16384)
	a = m.M
	b = m.StepsLeft
	if NM == 0 {
		goto PW
	}
	NN = 4096
	*(*int32)(unsafe.Add(a, uint32(ck)+40)) = NN
	*(*int32)(unsafe.Add(a, uint32(ck)+36)) = NM
	aCa = *(*int32)(unsafe.Add(a, uint32(ck)+44))
	if uint32(aCa) <= uint32(NN) {
		goto P2
	}
	aCb = aCa
P3:
	*(*int32)(unsafe.Add(a, uint32(ck)+44)) = aCb
	aCc = NM
	goto PZ
P2:
	aCb = NN
	goto P3
P0:
	base.MemoryFill(m, aCc+aCd<<2, int32(159), aCe)
	goto P1
PC:
	bN9 = *(*int32)(unsafe.Add(a, uint32(o)+2608))
	NO = bN9
	aCj = aCi << 2
P4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(NO)))
	aCk = 2
	*(*uint8)(unsafe.Add(a, uint32(bk)+84)) = uint8(aCk)
	bOa = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+69)))
	if bOa == aCk {
		goto iy
	}
	bOb = 2
	*(*uint8)(unsafe.Add(a, uint32(bk)+69)) = uint8(bOb)
	aCl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+68)))
	aCm = *(*int32)(unsafe.Add(a, uint32(bk)+48))
	aCn = *(*int32)(unsafe.Add(a, uint32(bk)+64))
	if aCm|aCn != 0 {
		goto P5
	}
	aCo = 0
	if aCl&1 == aCo {
		goto iy
	}
	aCp = aCo
P6:
	*(*int32)(unsafe.Add(a, uint32(bk)+64)) = aCm
	*(*int32)(unsafe.Add(a, uint32(bk)+48)) = aCn
	cwZ = *(*int64)(unsafe.Add(a, uint32(bk)+36))
	cw0 = *(*int64)(unsafe.Add(a, uint32(bk)+52))
	*(*int64)(unsafe.Add(a, uint32(bk)+36)) = cw0
	*(*int64)(unsafe.Add(a, uint32(bk)+52)) = cwZ
	bOc = aCp & 1
	*(*uint8)(unsafe.Add(a, uint32(bk)+68)) = uint8(bOc)
iy:
	aCq = 4
	aCr = aCj - aCq
	if aCr != 0 {
		NO = NO + aCq
		aCj = aCr
		goto P4
	}
	goto PD
P5:
	aCp = aCl ^ 1
	goto P6
PE:
	aCs = an + 168
	*(*int32)(unsafe.Add(a, uint32(aCs))) = o
	fr = *(*int32)(unsafe.Add(a, uint32(o)))
	bOf = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(fr)+4020)), base.Ui32(int32(1))))
	aCt = *(*int32)(unsafe.Add(a, uint32(fr)+944))
	aCu = aCt << 2
	ld = *(*int32)(unsafe.Add(a, uint32(fr)+940))
	if aCt == 0 {
		gR = ld
		goto iz
	}
	bOg = *(*int32)(unsafe.Add(a, uint32(ld)))
	bOh = *(*int32)(unsafe.Add(a, uint32(bOg)+12))
	if bOh != 0 {
		gR = ld
		goto iz
	}
	aCv = ld
	NP = aCu - 4
P7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if NP == 0 {
		goto dh
	}
	aCw = 4
	NQ = aCv + aCw
	bOi = *(*int32)(unsafe.Add(a, uint32(NQ)))
	bOj = *(*int32)(unsafe.Add(a, uint32(bOi)+12))
	if bOj == 0 {
		aCv = NQ
		NP = NP - aCw
		goto P7
	}
	gR = NQ
iz:
	t3 = ld + aCu
	if gR == t3 {
		goto dh
	}
	aCx = *(*int32)(unsafe.Add(a, uint32(gR)))
	bOk = *(*int32)(unsafe.Add(a, uint32(aCx)+1756))
	if bOk == 0 {
		goto P8
	}
	aCy = gR
	NT = aCx
P9:
	bOn = *(*int32)(unsafe.Add(a, uint32(NT)+1752))
	bOo = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(fr)+4020)), base.Ui32(int32(1))))
	NU = aCy
	NV = NT
	t4 = bOn
iA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bOp = *(*int32)(unsafe.Add(a, uint32(t4)))
	bOq = 0
	*(*uint8)(unsafe.Add(a, uint32(bOp)+85)) = uint8(bOq)
	NW = t4 + 4
	aCz = *(*int32)(unsafe.Add(a, uint32(NV)+1752))
	if uint32(aCz) <= uint32(NW) {
		goto Qa
	}
Qb:
	t5 = NU + 4
	NX = NU + 8
Qc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t5 == t3 {
		goto di
	}
	aCA = 4
	NY = *(*int32)(unsafe.Add(a, uint32(t5)))
	aCB = t5 + aCA
	bOs = *(*int32)(unsafe.Add(a, uint32(NY)+12))
	if bOs == 0 {
		t5 = aCB
		NX = NX + aCA
		goto Qc
	}
	bOt = *(*int32)(unsafe.Add(a, uint32(NY)+1756))
	if bOt != 0 {
		goto Qd
	}
	lf = NX
Qe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lf == t3 {
		goto di
	}
	NZ = *(*int32)(unsafe.Add(a, uint32(lf)))
	bOu = *(*int32)(unsafe.Add(a, uint32(NZ)+12))
	if bOu != 0 {
		goto Qf
	}
Qg:
	lf = lf + 4
	goto Qe
Qh:
	bOB = *(*int32)(unsafe.Add(a, uint32(o)+2612))
	if bOB != 0 {
		goto Qi
	}
	goto c
di:
	aCD = 1
	bOy = 4020
	bOz = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(fr)+4020)), base.Ui32(aCD)))
	bOA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(fr)+4020)), base.Ui32(aCD)))
	goto Qh
dh:
	bOx = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(fr)+4020)), base.Ui32(int32(1))))
	goto di
P8:
	NR = gR
iB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	le = NR + 4
	if le == t3 {
		goto dh
	}
	NS = *(*int32)(unsafe.Add(a, uint32(le)))
	bOl = *(*int32)(unsafe.Add(a, uint32(NS)+12))
	if bOl == 0 {
		NR = le
		goto iB
	}
	bOm = *(*int32)(unsafe.Add(a, uint32(NS)+1756))
	if bOm == 0 {
		NR = le
		goto iB
	}
	aCy = le
	NT = NS
	goto P9
Qa:
	bOr = *(*int32)(unsafe.Add(a, uint32(NV)+1756))
	if uint32(NW) < uint32(aCz+bOr<<2) {
		t4 = NW
		goto iA
	}
	goto Qb
iC:
	bOw = *(*int32)(unsafe.Add(a, uint32(N0)+1752))
	NU = aCC
	NV = N0
	t4 = bOw
	goto iA
Qd:
	aCC = aCB - 4
	N0 = NY
	goto iC
Qf:
	bOv = *(*int32)(unsafe.Add(a, uint32(NZ)+1756))
	if bOv != 0 {
		aCC = lf
		N0 = NZ
		goto iC
	}
	goto Qg
aK:
	bQj = *(*int32)(unsafe.Add(a, uint32(aCs)))
	ft = *(*int32)(unsafe.Add(a, uint32(bQj)))
	bQk = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ft)+4020)), base.Ui32(int32(1))))
	aDT = *(*int32)(unsafe.Add(a, uint32(ft)+944))
	aDU = aDT << 2
	lq = *(*int32)(unsafe.Add(a, uint32(ft)+940))
	if aDT == 0 {
		gS = lq
		goto iD
	}
	bQl = *(*int32)(unsafe.Add(a, uint32(lq)))
	bQm = *(*int32)(unsafe.Add(a, uint32(bQl)+12))
	if bQm != 0 {
		gS = lq
		goto iD
	}
	aDV = lq
	O3 = aDU - 4
Qj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O3 == 0 {
		goto dj
	}
	aDW = 4
	O4 = aDV + aDW
	bQn = *(*int32)(unsafe.Add(a, uint32(O4)))
	bQo = *(*int32)(unsafe.Add(a, uint32(bQn)+12))
	if bQo == 0 {
		aDV = O4
		O3 = O3 - aDW
		goto Qj
	}
	gS = O4
iD:
	uI = lq + aDU
	if gS == uI {
		goto dj
	}
	aDX = *(*int32)(unsafe.Add(a, uint32(gS)))
	bQp = *(*int32)(unsafe.Add(a, uint32(aDX)+1756))
	if bQp == 0 {
		goto Qk
	}
	aDY = gS
	O7 = aDX
Ql:
	bQs = *(*int32)(unsafe.Add(a, uint32(O7)+1752))
	bQt = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ft)+4020)), base.Ui32(int32(1))))
	O8 = aDY
	O9 = O7
	uJ = bQs
iE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aDZ = *(*int32)(unsafe.Add(a, uint32(uJ)))
	bQu = int32(*(*uint8)(unsafe.Add(a, uint32(aDZ)+85)))
	if bQu == 1 {
		goto Qm
	}
Qn:
	Pa = uJ + 4
	aD0 = *(*int32)(unsafe.Add(a, uint32(O9)+1752))
	if uint32(aD0) <= uint32(Pa) {
		goto Qo
	}
Qp:
	uK = O8 + 4
	Pb = O8 + 8
Qq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uK == uI {
		goto dk
	}
	aD1 = 4
	Pc = *(*int32)(unsafe.Add(a, uint32(uK)))
	aD2 = uK + aD1
	bQx = *(*int32)(unsafe.Add(a, uint32(Pc)+12))
	if bQx == 0 {
		uK = aD2
		Pb = Pb + aD1
		goto Qq
	}
	bQy = *(*int32)(unsafe.Add(a, uint32(Pc)+1756))
	if bQy != 0 {
		goto Qr
	}
	ls = Pb
Qs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ls == uI {
		goto dk
	}
	Pd = *(*int32)(unsafe.Add(a, uint32(ls)))
	bQz = *(*int32)(unsafe.Add(a, uint32(Pd)+12))
	if bQz != 0 {
		goto Qt
	}
Qu:
	ls = ls + 4
	goto Qs
dl:
	bQi = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+3188)), base.Ui32(int32(1))))
	ur = o
	us = dN
	ut = dO
	uu = dP
	uv = an
	uw = dQ
	ux = z
	uy = dR
	uz = dS
	uA = dT
	uB = dU
	uC = dV
	uD = dW
	uE = dX
	uF = dY
	uG = dZ
	uH = d0
	goto aK
Qi:
	bOC = *(*int32)(unsafe.Add(a, uint32(o)+2608))
	bl = *(*int32)(unsafe.Add(a, uint32(bOC)))
	bOD = 1
	*(*uint8)(unsafe.Add(a, uint32(bl)+84)) = uint8(bOD)
	bOE = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+28)))
	if 5 <= uint32(bOE) {
		goto b
	}
	bOF = *(*int32)(unsafe.Add(a, uint32(bl)+32))
	bOG = *(*int32)(unsafe.Add(a, uint32(bl)))
	bOH = *(*int32)(unsafe.Add(a, uint32(bOG)+52))
	m.StepsLeft = b - 1
	bOI = m.T0[bOH].(func(*base.Module, int32) int32)(m, bl)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(bl)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bOF
	aCE = 1
	*(*uint8)(unsafe.Add(a, uint32(bl)+28)) = uint8(aCE)
	N1 = 0
	*(*uint8)(unsafe.Add(a, uint32(bl)+20)) = uint8(N1)
	*(*uint16)(unsafe.Add(a, uint32(bl)+25)) = uint16(aCE)
	*(*uint8)(unsafe.Add(a, uint32(bl)+24)) = uint8(N1)
	*(*int32)(unsafe.Add(a, uint32(bl))) = 25400748
	bOJ = *(*int32)(unsafe.Add(a, uint32(o)+2612))
	if bOJ == N1 {
		goto c
	}
	bOK = *(*int32)(unsafe.Add(a, uint32(o)+2608))
	aCF = *(*int32)(unsafe.Add(a, uint32(bOK)))
	bOL = int32(*(*uint8)(unsafe.Add(a, uint32(aCF)+28)))
	if 5 <= uint32(bOL) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3709(m, o, aCF)
	a = m.M
	b = m.StepsLeft
	bOM = *(*int32)(unsafe.Add(a, uint32(o)+2612))
	if bOM == 0 {
		goto c
	}
	bON = *(*int32)(unsafe.Add(a, uint32(o)+2608))
	bm = *(*int32)(unsafe.Add(a, uint32(bON)))
	bOO = 2
	*(*uint8)(unsafe.Add(a, uint32(bm)+84)) = uint8(bOO)
	bOP = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+28)))
	if 5 <= uint32(bOP) {
		goto b
	}
	bOQ = *(*int32)(unsafe.Add(a, uint32(bm)+32))
	bOR = *(*int32)(unsafe.Add(a, uint32(bm)))
	bOS = *(*int32)(unsafe.Add(a, uint32(bOR)+52))
	m.StepsLeft = b - 1
	bOT = m.T0[bOS].(func(*base.Module, int32) int32)(m, bm)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(bm)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = bOQ
	t6 = 0
	*(*uint8)(unsafe.Add(a, uint32(bm)+28)) = uint8(t6)
	*(*uint8)(unsafe.Add(a, uint32(bm)+20)) = uint8(t6)
	bOU = 1
	*(*uint16)(unsafe.Add(a, uint32(bm)+25)) = uint16(bOU)
	*(*uint8)(unsafe.Add(a, uint32(bm)+24)) = uint8(t6)
	*(*int32)(unsafe.Add(a, uint32(bm))) = 25400680
	bOV = *(*int32)(unsafe.Add(a, uint32(o)+112))
	if bOV == t6 {
		goto c
	}
	bOW = *(*int32)(unsafe.Add(a, uint32(o)+108))
	bOX = *(*int32)(unsafe.Add(a, uint32(bOW)))
	bOY = *(*int32)(unsafe.Add(a, uint32(bOX)+12))
	if bOY == 0 {
		ur = o
		us = dN
		ut = dO
		uu = dP
		uv = an
		uw = dQ
		ux = z
		uy = dR
		uz = dS
		uA = dT
		uB = dU
		uC = dV
		uD = dW
		uE = dX
		uF = dY
		uG = dZ
		uH = d0
		goto aK
	}
	bOZ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o)+3188)), base.Ui32(int32(1))))
	aCG = *(*int32)(unsafe.Add(a, uint32(o)+112))
	aCH = aCG << 2
	N2 = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if aCG == 0 {
		N3 = N2
		goto iF
	}
	t7 = N2
	aCI = aCH
Qv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO0 = *(*int32)(unsafe.Add(a, uint32(t7)))
	bO1 = int32(*(*uint8)(unsafe.Add(a, uint32(bO0)+16)))
	if bO1 != 1 {
		N3 = t7
		goto iF
	}
	aCJ = 4
	aCK = aCI - aCJ
	if aCK != 0 {
		t7 = t7 + aCJ
		aCI = aCK
		goto Qv
	}
	goto dl
iF:
	aCL = N2 + aCH
	if N3 == aCL {
		goto dl
	}
	N4 = N3
Qw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO2 = *(*int32)(unsafe.Add(a, uint32(N4)))
	bO3 = *(*int32)(unsafe.Add(a, uint32(bO2)+12))
	if bO3 != 0 {
		goto Qx
	}
	bO4 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+3188)), base.Ui32(int32(1))))
	bO5 = m.G0
	ba = bO5 - 32
	m.G0 = ba
	m.StepsLeft = b - 1
	aM = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = 4
	*(*int64)(unsafe.Add(a, uint32(aM)+4)) = 0
	lg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+2884)+32))))
	aCN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	bO6 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if uint32(bO6) < uint32(lg+aCN) {
		goto Qy
	}
	N5 = aCN
Qz:
	if lg != 0 {
		goto QA
	}
	aCW = N5
QB:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aCW + lg
	bPa = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o)+3188)), base.Ui32(int32(1))))
	aCX = *(*int32)(unsafe.Add(a, uint32(o)+112))
	aCY = aCX << 2
	N7 = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if aCX == 0 {
		Oo = N7
		goto iH
	}
	aCZ = aCY
	t8 = N7
QC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bPb = *(*int32)(unsafe.Add(a, uint32(t8)))
	bPc = int32(*(*uint8)(unsafe.Add(a, uint32(bPb)+16)))
	if bPc != 1 {
		Oo = t8
		goto iH
	}
	aC0 = 4
	aC1 = aCZ - aC0
	if aC1 != 0 {
		aCZ = aC1
		t8 = t8 + aC0
		goto QC
	}
iI:
	bQh = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+3188)), base.Ui32(int32(1))))
	lp = o
	OM = dN
	ON = dO
	OO = dP
	aDQ = aM
	aDR = ba
	OP = an
	OQ = dQ
	OR = z
	OS = dR
	OT = dS
	OU = dT
	OV = dU
	OW = dV
	OX = dW
	OY = dX
	OZ = dY
	O0 = dZ
	O1 = d0
QD:
	m.G0 = aDR + 32
	O2 = *(*int32)(unsafe.Add(a, uint32(lp)+2920))
	*(*int32)(unsafe.Add(a, uint32(lp)+2920)) = aDQ
	if O2 == 0 {
		ur = lp
		us = OM
		ut = ON
		uu = OO
		uv = OP
		uw = OQ
		ux = OR
		uy = OS
		uz = OT
		uA = OU
		uB = OV
		uC = OW
		uD = OX
		uE = OY
		uF = OZ
		uG = O0
		uH = O1
		goto aK
	}
	aDS = *(*int32)(unsafe.Add(a, uint32(O2)))
	if aDS != 4 {
		goto QE
	}
QF:
	m.StepsLeft = b - 1
	Fn1062(m, O2)
	a = m.M
	b = m.StepsLeft
	ur = lp
	us = OM
	ut = ON
	uu = OO
	uv = OP
	uw = OQ
	ux = OR
	uy = OS
	uz = OT
	uA = OU
	uB = OV
	uC = OW
	uD = OX
	uE = OY
	uF = OZ
	uG = O0
	uH = O1
	goto aK
Qx:
	aCM = N4 + 4
	if aCL != aCM {
		N4 = aCM
		goto Qw
	}
	goto dl
dm:
	bQg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(uq)+3188)), base.Ui32(int32(1))))
	if aM != 0 {
		goto QG
	}
QH:
	lp = uq
	OM = Ov
	ON = Ow
	OO = Ox
	aDQ = 0
	aDR = Oy
	OP = Oz
	OQ = OA
	OR = OB
	OS = OC
	OT = OD
	OU = OE
	OV = OF
	OW = OG
	OX = OH
	OY = OI
	OZ = OJ
	O0 = OK
	O1 = OL
	goto QD
iH:
	aDB = aCY + N7
	if Oo == aDB {
		goto iI
	}
	Op = Oo
QI:
	q++
	if q&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Oq = *(*int32)(unsafe.Add(a, uint32(Op)))
	bP3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Oq)+8))))
	bP4 = *(*int32)(unsafe.Add(a, uint32(Oq)+12))
	if bP3|bP4 == 0 {
		goto QJ
	}
QK:
	aDO = Op + 4
	if aDB != aDO {
		Op = aDO
		goto QI
	}
	goto iI
iG:
	bPd = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o)+3188)), base.Ui32(int32(1))))
	aC2 = *(*int32)(unsafe.Add(a, uint32(o)+112))
	aC3 = aC2 << 2
	N8 = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if aC2 == 0 {
		N9 = N8
		goto iJ
	}
	t9 = N8
	aC4 = aC3
QL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bPe = *(*int32)(unsafe.Add(a, uint32(t9)))
	bPf = int32(*(*uint8)(unsafe.Add(a, uint32(bPe)+16)))
	if bPf != 1 {
		N9 = t9
		goto iJ
	}
	aC5 = 4
	aC6 = aC4 - aC5
	if aC6 != 0 {
		t9 = t9 + aC5
		aC4 = aC6
		goto QL
	}
	uq = o
	Ov = dN
	Ow = dO
	Ox = dP
	Oy = ba
	Oz = an
	OA = dQ
	OB = z
	OC = dR
	OD = dS
	OE = dT
	OF = dU
	OG = dV
	OH = dW
	OI = dX
	OJ = dY
	OK = dZ
	OL = d0
	goto dm
Qy:
	aCO = 3
	m.StepsLeft = b - 1
	bO7 = Fn11080(m, aM, lg, 4, 2, aCO, aCO, 268435455)
	a = m.M
	b = m.StepsLeft
	if bO7 == 0 {
		goto iG
	}
	bO8 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	N5 = bO8
	goto Qz
QA:
	aCP = *(*int32)(unsafe.Add(a, uint32(aM)))
	aCQ = 2
	aCR = N5 << (uint(aCQ) % 32)
	N6 = aCR + aCP
	aCS = N6 + lg<<(uint(aCQ)%32)
	aCT = N6 + 4
	if uint32(aCT) < uint32(aCS) {
		goto QM
	}
	aCU = aCT
QN:
	aCV = (aCP^-1-aCR+aCU)&-4 + 4
	if aCV != 0 {
		goto QO
	}
QP:
	bO9 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aCW = bO9
	goto QB
QM:
	aCU = aCS
	goto QN
QO:
	base.MemoryFill(m, N6, int32(0), aCV)
	goto QP
iJ:
	aC7 = aC3 + N8
	if N9 == aC7 {
		uq = o
		Ov = dN
		Ow = dO
		Ox = dP
		Oy = ba
		Oz = an
		OA = dQ
		OB = z
		OC = dR
		OD = dS
		OE = dT
		OF = dU
		OG = dV
		OH = dW
		OI = dX
		OJ = dY
		OK = dZ
		OL = d0
		goto dm
	}
	Oa = N9
QQ:
	q++
	if q&511 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lh = *(*int32)(unsafe.Add(a, uint32(Oa)))
	bPg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(lh)+8))))
	bPh = *(*int32)(unsafe.Add(a, uint32(lh)+12))
	if bPg|bPh == 0 {
		goto QR
	}
QS:
	aDA = Oa + 4
	if aC7 != aDA {
		Oa = aDA
		goto QQ
	}
	uq = o
	Ov = dN
	Ow = dO
	Ox = dP
	Oy = ba
	Oz = an
	OA = dQ
	OB = z
	OC = dR
	OD = dS
	OE = dT
	OF = dU
	OG = dV
	OH = dW
	OI = dX
	OJ = dY
	OK = dZ
	OL = d0
	goto dm
QR:
	bPi = *(*int32)(unsafe.Add(a, uint32(o)+112))
	if bPi == 0 {
		goto c
	}
	bPj = *(*int32)(unsafe.Add(a, uint32(o)+108))
	aC8 = *(*int32)(unsafe.Add(a, uint32(bPj)))
	Ob = 0
QT:
	q++
	if q&1023 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC9 = Ob << 2
	Oc = *(*int32)(unsafe.Add(a, uint32(aC9+(aC8+572))))
	if Oc != 0 {
		goto QU
	}
	Od = 0
QV:
	Oe = *(*int32)(unsafe.Add(a, uint32(aC8+752+aC9)))
	if Oe == 0 {
		goto QW
	}
	aDb = *(*int32)(unsafe.Add(a, uint32(Oe)+8))
	if aDb != 0 {
		goto QX
	}
	aDc = 2
QY:
	aDd = Oe
	aDe = aDb
	aDf = aDc
QZ:
	*(*int32)(unsafe.Add(a, uint32(ba)+24)) = aDd
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = aDe
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = Oc
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = Od
	if Od != 0 {
		goto Q0
	}
	ua = aDf
Q1:
	*(*int32)(unsafe.Add(a, uint32(ba)+28)) = ua
	if ua == 2 {
		goto dn
	}
	ub = ua
Q2:
	q++
	if q&1023 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ub) < 2 {
		goto Q3
	}
	bPX = m.G0
	ug = bPX - 16
	m.G0 = ug
	*(*int32)(unsafe.Add(a, uint32(ug)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ug))) = ub
	m.StepsLeft = b - 1
	bPY = Fn10873(m, 8584077, ug)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bPY
	base.Wasm_trap_unreachable()
	for {
	}
Q4:
	goto QS
QU:
	bPk = *(*int32)(unsafe.Add(a, uint32(Oc)+8))
	Od = bPk
	goto QV
QW:
	aDa = 0
	aDd = aDa
	aDe = aDa
	aDf = 2
	goto QZ
QX:
	aDc = 1
	goto QY
Q0:
	ua = 0
	goto Q1
dn:
	aDz = Ob + 1
	if aDz != 45 {
		Ob = aDz
		goto QT
	}
	goto Q4
Q5:
	if lk != 2 {
		ub = lk
		goto Q2
	}
	goto dn
Q6:
	bP1 = m.G0
	ui = bP1 - 16
	m.G0 = ui
	*(*int32)(unsafe.Add(a, uint32(ui)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ui))) = Ol
	m.StepsLeft = b - 1
	bP2 = Fn10873(m, 8584077, ui)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bP2
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aDy = 1024
	bPZ = m.G0
	uh = bPZ - 16
	m.G0 = uh
	*(*int32)(unsafe.Add(a, uint32(uh)+4)) = aDy
	*(*int32)(unsafe.Add(a, uint32(uh))) = aDy
	m.StepsLeft = b - 1
	bP0 = Fn10873(m, 8584077, uh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bP0
	base.Wasm_trap_unreachable()
	for {
	}
Q3:
	Of = ba + 12 + ub<<3
	li = *(*int32)(unsafe.Add(a, uint32(Of)))
	bPl = *(*int32)(unsafe.Add(a, uint32(lh)+1876))
	if bPl == 0 {
		goto L
	}
	lj = *(*int32)(unsafe.Add(a, uint32(lh)+1872))
	aDg = -2
	aDh = *(*int32)(unsafe.Add(a, uint32(li)+16))
	Og = int32(uint32(aDh) >> 10)
	aDi = Og * -1640531527
	if uint32(aDi) <= 1 {
		goto Q7
	}
	uc = aDi & aDg
Q8:
	aDj = int32(*(*uint8)(unsafe.Add(a, uint32(lh)+1864)))
	ud = int32(uint32(uc) >> (uint(aDj) % 32))
	Oh = *(*int32)(unsafe.Add(a, uint32(lj+ud<<2)))
	if Oh == 0 {
		goto L
	}
	aDk = 32 - aDj
	if lj != 0 {
		goto Q9
	}
	aDl = 0
Ra:
	Oi = lj + aDl<<2
	if uc == Oh&-2 {
		goto Rb
	}
Rc:
	aDm = -1
	aDn = int32(int64(aDm<<(uint(aDk)%32)) ^ int64(aDm))
	aDo = aDn & (ud + 1)
	aDp = *(*int32)(unsafe.Add(a, uint32(lj+aDo<<2)))
	if aDp == 0 {
		goto L
	}
	ue = aDo
	Oj = aDp
	Ok = 2
Rd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uc == Oj&-2 {
		goto Re
	}
Rf:
	aDq = (ue + Ok) & aDn
	aDr = *(*int32)(unsafe.Add(a, uint32(lj+aDq<<2)))
	if aDr != 0 {
		ue = aDq
		Oj = aDr
		Ok = Ok + 1
		goto Rd
	}
L:
	bPU = *(*int32)(unsafe.Add(a, uint32(Of)+4))
	if bPU == li {
		goto Rg
	}
	bPV = *(*int32)(unsafe.Add(a, uint32(li)+8))
	aDw = bPV
Rh:
	*(*int32)(unsafe.Add(a, uint32(Of))) = aDw
	aDx = 2
	uf = *(*int32)(unsafe.Add(a, uint32(ba)+28))
	if uint32(uf) <= uint32(aDx) {
		goto Ri
	}
	Ol = uf
Rj:
	Om = ba + 12 + uf<<3
	lk = uf
Rk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Ol == lk {
		goto Q6
	}
	bPW = *(*int32)(unsafe.Add(a, uint32(Om)))
	if bPW != 0 {
		goto Q5
	}
	On = lk + 1
	*(*int32)(unsafe.Add(a, uint32(ba)+28)) = On
	if On != 2 {
		Om = Om + 8
		lk = On
		goto Rk
	}
	goto dn
Q7:
	uc = aDg
	goto Q8
Q9:
	aDl = int32(1) << (uint(aDk) % 32)
	goto Ra
iK:
	if uint32(aDt) < 2 {
		goto L
	}
	aDu = *(*int32)(unsafe.Add(a, uint32(Oi+aDs<<3)+4))
	if aDu == 0 {
		goto L
	}
	aT = li&-1048576 | int32(uint32(li)>>6)&16380 - 192
	aDv = 1023
	aU = aDh & aDv
	aV = aDu + aU<<2
	bPo = *(*int32)(unsafe.Add(a, uint32(aV)))
	bPp = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aT))), base.Ui32(bPo)))
	if aU == aDv {
		goto f
	}
	bPq = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	bPr = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aT)+4)), base.Ui32(bPq)))
	if aU == 1022 {
		goto f
	}
	bPs = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	bPt = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aT)+8)), base.Ui32(bPs)))
	if aU == 1021 {
		goto f
	}
	bPu = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	bPv = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aT)+12)), base.Ui32(bPu)))
	if aU == 1020 {
		goto f
	}
	bPw = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	bPx = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aT)+16)), base.Ui32(bPw)))
	if aU == 1019 {
		goto f
	}
	bPy = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	bPz = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aT)+20)), base.Ui32(bPy)))
	if aU == 1018 {
		goto f
	}
	bPA = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	bPB = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aT)+24)), base.Ui32(bPA)))
	if aU == 1017 {
		goto f
	}
	bPC = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	bPD = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aT)+28)), base.Ui32(bPC)))
	if aU == 1016 {
		goto f
	}
	bPE = *(*int32)(unsafe.Add(a, uint32(aV)+32))
	bPF = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aT)+32)), base.Ui32(bPE)))
	if aU == 1015 {
		goto f
	}
	bPG = *(*int32)(unsafe.Add(a, uint32(aV)+36))
	bPH = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aT)+36)), base.Ui32(bPG)))
	if aU == 1014 {
		goto f
	}
	bPI = *(*int32)(unsafe.Add(a, uint32(aV)+40))
	bPJ = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aT)+40)), base.Ui32(bPI)))
	if aU == 1013 {
		goto f
	}
	bPK = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	bPL = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aT)+44)), base.Ui32(bPK)))
	if aU == 1012 {
		goto f
	}
	bPM = *(*int32)(unsafe.Add(a, uint32(aV)+48))
	bPN = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aT)+48)), base.Ui32(bPM)))
	if aU == 1011 {
		goto f
	}
	bPO = *(*int32)(unsafe.Add(a, uint32(aV)+52))
	bPP = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aT)+52)), base.Ui32(bPO)))
	if aU == 1010 {
		goto f
	}
	bPQ = *(*int32)(unsafe.Add(a, uint32(aV)+56))
	bPR = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aT)+56)), base.Ui32(bPQ)))
	if aU == 1009 {
		goto f
	}
	bPS = *(*int32)(unsafe.Add(a, uint32(aV)+60))
	bPT = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aT)+60)), base.Ui32(bPS)))
	goto L
Rb:
	bPm = *(*int32)(unsafe.Add(a, uint32(Oi+ud<<3)))
	if bPm == Og {
		aDs = ud
		aDt = Oh
		goto iK
	}
	goto Rc
Re:
	bPn = *(*int32)(unsafe.Add(a, uint32(Oi+ue<<3)))
	if bPn == Og {
		aDs = ue
		aDt = Oj
		goto iK
	}
	goto Rf
Rg:
	aDw = 0
	goto Rh
Ri:
	Ol = aDx
	goto Rj
QJ:
	aDC = Oq + 1864
	fs = *(*int32)(unsafe.Add(a, uint32(aDC)+8))
	bP5 = int32(*(*uint8)(unsafe.Add(a, uint32(aDC))))
	if fs != 0 {
		goto Rl
	}
	uj = 0
Rm:
	Or = fs + uj<<2
	uk = Or + uj<<3
	if fs == 0 {
		goto Rn
	}
	bP6 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1 < uint32(bP6) {
		ul = fs
		ln = Or
		goto do
	}
	ll = uj<<2 + fs + 8
	lm = fs + 4
Ro:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(uk) <= uint32(ll) {
		ul = lm
		ln = ll
		goto do
	}
	bP7 = *(*int32)(unsafe.Add(a, uint32(lm)))
	if uint32(bP7) < 2 {
		ll = ll + 8
		lm = lm + 4
		goto Ro
	}
	ul = lm
	ln = ll
do:
	if ln != uk {
		goto Rp
	}
Rq:
	goto QK
Rl:
	uj = int32(1) << (uint(32-bP5) % 32)
	goto Rm
Rn:
	ul = 0
	ln = Or
	goto do
Rp:
	aDD = ul
	um = ln
Rr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP8 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aDE = *(*int32)(unsafe.Add(a, uint32(um)))
	aDF = aDE << 10
	Os = bP8 - aDF
	if 0 < Os {
		goto Rs
	}
Rt:
	up = aDD + 4
	lo = um + 8
Ru:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(uk) <= uint32(lo) {
		goto Rv
	}
	bQf = *(*int32)(unsafe.Add(a, uint32(up)))
	if uint32(bQf) < 2 {
		up = up + 4
		lo = lo + 8
		goto Ru
	}
Rv:
	if lo != uk {
		aDD = up
		um = lo
		goto Rr
	}
	goto Rq
Rs:
	bP9 = *(*int32)(unsafe.Add(a, uint32(um)+4))
	aDG = 1024
	if uint32(aDG) <= uint32(Os) {
		goto Rw
	}
	aDH = Os
Rx:
	Ot = bP9
	un = aDF
	aDI = aDH
	Ou = aDE << 12
Ry:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aDJ = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if uint32(aDJ) <= uint32(un) {
		goto Rz
	}
	bQc = *(*int32)(unsafe.Add(a, uint32(aM)))
	aDK = bQc + Ou
	bQd = *(*int32)(unsafe.Add(a, uint32(aDK)))
	bQe = *(*int32)(unsafe.Add(a, uint32(Ot)))
	*(*int32)(unsafe.Add(a, uint32(aDK))) = bQd | bQe
	aDL = 4
	aDM = 1
	aDN = aDI - aDM
	if aDN != 0 {
		Ot = Ot + aDL
		un = un + aDM
		aDI = aDN
		Ou = Ou + aDL
		goto Ry
	}
	goto Rt
Rw:
	aDH = aDG
	goto Rx
Rz:
	bQa = m.G0
	uo = bQa - 16
	m.G0 = uo
	*(*int32)(unsafe.Add(a, uint32(uo)+4)) = aDJ
	*(*int32)(unsafe.Add(a, uint32(uo))) = un
	m.StepsLeft = b - 1
	bQb = Fn10873(m, 8584077, uo)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bQb
	base.Wasm_trap_unreachable()
	for {
	}
QG:
	aDP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aDP != 4 {
		goto RA
	}
RB:
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	goto QH
RA:
	m.StepsLeft = b - 1
	Fn1062(m, aDP)
	a = m.M
	b = m.StepsLeft
	goto RB
QE:
	m.StepsLeft = b - 1
	Fn1062(m, aDS)
	a = m.M
	b = m.StepsLeft
	goto QF
RC:
	d6 = ur
	aD5 = us
	aD6 = ut
	aD7 = uu
	aD8 = uv
	aD9 = uw
	Y = ux
	aEa = uy
	aEb = uz
	aEc = uA
	aEd = uB
	aEe = uC
	aEf = uD
	aEg = uE
	aEh = uF
	aEi = uG
	aEj = uH
	goto PF
dk:
	aD4 = 1
	bQD = 4020
	bQE = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ft)+4020)), base.Ui32(aD4)))
	bQF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ft)+4020)), base.Ui32(aD4)))
	goto RC
dj:
	bQC = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ft)+4020)), base.Ui32(int32(1))))
	goto dk
Qk:
	O5 = gS
iL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lr = O5 + 4
	if lr == uI {
		goto dj
	}
	O6 = *(*int32)(unsafe.Add(a, uint32(lr)))
	bQq = *(*int32)(unsafe.Add(a, uint32(O6)+12))
	if bQq == 0 {
		O5 = lr
		goto iL
	}
	bQr = *(*int32)(unsafe.Add(a, uint32(O6)+1756))
	if bQr == 0 {
		O5 = lr
		goto iL
	}
	aDY = lr
	O7 = O6
	goto Ql
Qm:
	bQv = 1
	*(*uint8)(unsafe.Add(a, uint32(aDZ)+86)) = uint8(bQv)
	goto Qn
Qo:
	bQw = *(*int32)(unsafe.Add(a, uint32(O9)+1756))
	if uint32(Pa) < uint32(aD0+bQw<<2) {
		uJ = Pa
		goto iE
	}
	goto Qp
iM:
	bQB = *(*int32)(unsafe.Add(a, uint32(Pe)+1752))
	O8 = aD3
	O9 = Pe
	uJ = bQB
	goto iE
Qr:
	aD3 = aD2 - 4
	Pe = Pc
	goto iM
Qt:
	bQA = *(*int32)(unsafe.Add(a, uint32(Pd)+1756))
	if bQA != 0 {
		aD3 = ls
		Pe = Pd
		goto iM
	}
	goto Qu
PG:
	bQG = *(*int32)(unsafe.Add(a, uint32(d6)+2384))
	bQH = int32(*(*uint8)(unsafe.Add(a, uint32(bQG+aEk-1))))
	aEl = bQH
	goto PH
RD:
	bQM = *(*int32)(unsafe.Add(a, uint32(d6)+2388))
	if bQM != 0 {
		goto aL
	}
	aEu = *(*int32)(unsafe.Add(a, uint32(d6)+2404))
	if aEu == 0 {
		goto aL
	}
	bQN = *(*int32)(unsafe.Add(a, uint32(d6)+2400))
	bQO = int32(*(*uint8)(unsafe.Add(a, uint32(bQN+aEu-1))))
	if bQO != 128 {
		goto aL
	}
	bQP = m.G0
	bY = bQP - 16
	m.G0 = bY
	aEv = *(*int32)(unsafe.Add(a, uint32(Y)+2260))
	if aEv != 0 {
		goto RE
	}
	aEy = 0
	m.StepsLeft = b - 1
	Fn10874(m, aEy, aEy)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
RF:
	aEt = 0
	m.StepsLeft = b - 1
	Fn10874(m, aEt, aEt)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
RG:
	aEs = 0
	m.StepsLeft = b - 1
	Fn10874(m, aEs, aEs)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
PI:
	cw1 = int64(*(*int32)(unsafe.Add(a, uint32(lt)+8)))
	cw2 = *(*int64)(unsafe.Add(a, uint32(lt)))
	bd4 = cw1 + cw2*1000000000
	aEm = Y - -64 + gT<<3
	acv = *(*int64)(unsafe.Add(a, uint32(aEm)))
	if uint64(bd4) < uint64(acv) {
		goto RH
	}
	Bu = bd4
RI:
	if gT != 0 {
		goto RJ
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+1088)) = Bu
	aEo = *(*int32)(unsafe.Add(a, uint32(Y)+2244))
	if aEo == 0 {
		goto RF
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+2244)) = aEo - 1
	cw3 = *(*int64)(unsafe.Add(a, uint32(Y)+64))
	acw = cw3
RK:
	bd5 = 9223372036854775807
	Bv = Bu - acw
	if uint64(bd5) <= uint64(Bv) {
		goto RL
	}
	bd6 = Bv
RM:
	if 0 < Bv {
		goto RN
	}
	bd7 = Bv
RO:
	if uint64(acw) < uint64(Bu) {
		goto RP
	}
	acx = bd7
RQ:
	aEp = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	if aEp != 0 {
		goto RR
	}
RS:
	*(*int64)(unsafe.Add(a, uint32(aEm))) = 0
	aEr = Y + gT<<3
	cw5 = *(*int64)(unsafe.Add(a, uint32(aEr)+1104))
	*(*int64)(unsafe.Add(a, uint32(aEr)+1104)) = cw5 + acx
	m.G0 = lt + 16
	goto RD
RH:
	bQK = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+2308)) = uint8(bQK)
	Bu = acv
	goto RI
RJ:
	aEn = *(*int32)(unsafe.Add(a, uint32(Y)+2244))
	if aEn == 0 {
		goto RG
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+2244)) = aEn - 1
	acw = acv
	goto RK
RL:
	bd6 = bd5
	goto RM
RN:
	bd7 = int64(-9223372036854775807 - 1)
	goto RO
RP:
	acx = bd6
	goto RQ
RR:
	bQL = *(*int32)(unsafe.Add(a, uint32(Y)+48))
	aEq = bQL + aEp*2176 + gT<<3 - 2072
	cw4 = *(*int64)(unsafe.Add(a, uint32(aEq)))
	*(*int64)(unsafe.Add(a, uint32(aEq))) = cw4 + acx
	goto RS
aL:
	*(*int32)(unsafe.Add(a, uint32(d6)+3260)) = 3
	x = d6
	cX = aD5
	cY = aD6
	cZ = aD7
	ad = aD8
	c0 = aD9
	c1 = aEa
	c2 = aEb
	fu = aEc
	c3 = aEd
	bn = aEe
	fv = aEf
	c4 = aEg
	c5 = aEh
	c6 = aEi
	c7 = aEj
	goto fT
iN:
	m.StepsLeft = b - 1
	Fn10874(m, aEz, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
RE:
	Pf = aEv - 1
	*(*int32)(unsafe.Add(a, uint32(Y)+2260)) = Pf
	if Pf == 0 {
		goto iO
	}
	Pg = Pf
RT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQQ = *(*int32)(unsafe.Add(a, uint32(Y)+2256))
	Ph = int32(*(*uint8)(unsafe.Add(a, uint32(bQQ+Pg-1))))
	if uint32((Ph-127)&255) < 2 {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+2260)) = Pg - 1
	if Ph != 0 {
		goto RU
	}
	bd8 = *(*int64)(unsafe.Add(a, uint32(Y)+1088))
	m.StepsLeft = b - 1
	bQR = Fn914(m, 25349928, bY)
	a = m.M
	b = m.StepsLeft
	cw6 = *(*int64)(unsafe.Add(a, uint32(Y)+1096))
	bd9 = 9223372036854775807
	cw7 = int64(*(*int32)(unsafe.Add(a, uint32(bY)+8)))
	cw8 = *(*int64)(unsafe.Add(a, uint32(bY)))
	bea = cw7 + cw8*1000000000
	Bw = bea - bd8
	if uint64(bd9) <= uint64(Bw) {
		goto RV
	}
	beb = Bw
RW:
	if 0 < Bw {
		goto RX
	}
	bec = Bw
RY:
	if uint64(bd8) < uint64(bea) {
		goto RZ
	}
	bed = bec
R0:
	*(*int64)(unsafe.Add(a, uint32(Y)+1096)) = cw6 + bed
	aEw = *(*int32)(unsafe.Add(a, uint32(Y)+2244))
	if aEw == 0 {
		goto R1
	}
	bQU = *(*int32)(unsafe.Add(a, uint32(Y)+2240))
	bQV = int32(*(*uint8)(unsafe.Add(a, uint32(bQU+aEw-1))))
	m.StepsLeft = b - 1
	bQW = Fn914(m, 25349928, bY)
	a = m.M
	b = m.StepsLeft
	cxb = int64(*(*int32)(unsafe.Add(a, uint32(bY)+8)))
	cxc = *(*int64)(unsafe.Add(a, uint32(bY)))
	acy = cxb + cxc*1000000000
	lu = *(*int32)(unsafe.Add(a, uint32(Y)+2244))
	if bQV == 127 {
		goto R2
	}
	if lu == 0 {
		goto R3
	}
	bQX = *(*int32)(unsafe.Add(a, uint32(Y)+2240))
	Pi = int32(*(*uint8)(unsafe.Add(a, uint32(bQX+lu-1))))
	if 127 <= uint32(Pi) {
		aEz = Pi
		goto iN
	}
	bee = *(*int64)(unsafe.Add(a, uint32(Y - -64 + Pi<<3)))
	if uint64(bee) <= uint64(acy) {
		goto R4
	}
	bQY = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+2308)) = uint8(bQY)
	uL = lu
	Bx = bee
dp:
	bQZ = *(*int32)(unsafe.Add(a, uint32(Y)+2240))
	bQ0 = 0
	*(*uint8)(unsafe.Add(a, uint32(bQZ+uL))) = uint8(bQ0)
	*(*int64)(unsafe.Add(a, uint32(Y)+64)) = Bx
	bQ1 = *(*int32)(unsafe.Add(a, uint32(Y)+2244))
	*(*int32)(unsafe.Add(a, uint32(Y)+2244)) = bQ1 + 1
R5:
	aEx = *(*int32)(unsafe.Add(a, uint32(Y)+2260))
	if aEx != 0 {
		Pg = aEx
		goto RT
	}
iO:
	m.G0 = bY + 16
	goto aL
RU:
	m.StepsLeft = b - 1
	Fn3730(m, Y, Ph)
	a = m.M
	b = m.StepsLeft
	goto R5
RV:
	beb = bd9
	goto RW
RX:
	bec = int64(-9223372036854775807 - 1)
	goto RY
RZ:
	bed = beb
	goto R0
R1:
	m.StepsLeft = b - 1
	bQS = Fn914(m, 25349928, bY)
	a = m.M
	b = m.StepsLeft
	cw9 = int64(*(*int32)(unsafe.Add(a, uint32(bY)+8)))
	cxa = *(*int64)(unsafe.Add(a, uint32(bY)))
	bQT = *(*int32)(unsafe.Add(a, uint32(Y)+2244))
	uL = bQT
	Bx = cw9 + cxa*1000000000
	goto dp
R2:
	uL = lu
	Bx = acy
	goto dp
R3:
	aEz = 127
	goto iN
R4:
	uL = lu
	Bx = acy
	goto dp
bP:
	bRg = m.G0
	lw = bRg - 16
	m.G0 = lw
	switch int32(-36) {
	case 0:
		goto R6
	case 1:
		gU = 128
		goto dq
	default:
	}
	aEL = *(*int32)(unsafe.Add(a, uint32(D)+2244))
	if aEL != 0 {
		goto R7
	}
	aEM = 127
R8:
	bRj = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	lx = bRj
R9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(lx) {
		goto Sa
	}
	aEN = lx << 4
	bRk = int32(*(*uint8)(unsafe.Add(a, uint32(aEN)+uint32(_consts[61]))))
	if bRk == aEM {
		gU = lx
		goto dq
	}
	aEO = int32(*(*uint8)(unsafe.Add(a, uint32(aEN)+uint32(_consts[62]))))
	if aEO != 127 {
		lx = aEO
		goto R9
	}
	m.StepsLeft = b - 1
	bRl = Fn3719(m, 30)
	a = m.M
	b = m.StepsLeft
	aEP = 66
	aEQ = *(*int32)(unsafe.Add(a, uint32(D)+2244))
	if aEQ == 0 {
		Pk = aEP
		goto iP
	}
	bRm = *(*int32)(unsafe.Add(a, uint32(D)+2240))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(bRm+aEQ-1))))
	if base.B2i32(ly == 0)|base.B2i32(ly == 127) != 0 {
		Pk = aEP
		goto iP
	}
	if 127 <= uint32(ly) {
		goto Sb
	}
	bRn = int32(*(*uint8)(unsafe.Add(a, uint32(ly<<4)+uint32(_consts[63]))))
	Pk = bRn
iP:
	m.StepsLeft = b - 1
	bRo = Fn3719(m, Pk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(lw)+4)) = bRo
	*(*int32)(unsafe.Add(a, uint32(lw))) = bRl
	m.StepsLeft = b - 1
	bRp = Fn10873(m, 8451942, lw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bRp
	base.Wasm_trap_unreachable()
	for {
	}
Sc:
	bRc = *(*int32)(unsafe.Add(a, uint32(x)+2400))
	bRd = *(*int32)(unsafe.Add(a, uint32(x)+2404))
	bRe = 128
	*(*uint8)(unsafe.Add(a, uint32(bRc+bRd))) = uint8(bRe)
	bRf = *(*int32)(unsafe.Add(a, uint32(x)+2404))
	*(*int32)(unsafe.Add(a, uint32(x)+2404)) = bRf + 1
	goto bP
Sd:
	aEK = *(*int32)(unsafe.Add(a, uint32(x)+2388))
	if aEK != 0 {
		aEA = aEK
		goto vt
	}
	goto Sc
Se:
	aEJ = 0
	m.StepsLeft = b - 1
	Fn10874(m, aEJ, aEJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Sf:
	aEI = 0
	m.StepsLeft = b - 1
	Fn10874(m, aEI, aEI)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vu:
	cxd = int64(*(*int32)(unsafe.Add(a, uint32(lv)+8)))
	cxe = *(*int64)(unsafe.Add(a, uint32(lv)))
	bef = cxd + cxe*1000000000
	aEC = D - -64 + fw<<3
	acz = *(*int64)(unsafe.Add(a, uint32(aEC)))
	if uint64(bef) < uint64(acz) {
		goto Sg
	}
	By = bef
Sh:
	if fw != 0 {
		goto Si
	}
	*(*int64)(unsafe.Add(a, uint32(D)+1088)) = By
	aEE = *(*int32)(unsafe.Add(a, uint32(D)+2244))
	if aEE == 0 {
		goto Se
	}
	*(*int32)(unsafe.Add(a, uint32(D)+2244)) = aEE - 1
	cxf = *(*int64)(unsafe.Add(a, uint32(D)+64))
	acA = cxf
Sj:
	beg = 9223372036854775807
	Bz = By - acA
	if uint64(beg) <= uint64(Bz) {
		goto Sk
	}
	beh = Bz
Sl:
	if 0 < Bz {
		goto Sm
	}
	bei = Bz
Sn:
	if uint64(acA) < uint64(By) {
		goto So
	}
	acB = bei
Sp:
	aEF = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if aEF != 0 {
		goto Sq
	}
Sr:
	*(*int64)(unsafe.Add(a, uint32(aEC))) = 0
	aEH = D + fw<<3
	cxh = *(*int64)(unsafe.Add(a, uint32(aEH)+1104))
	*(*int64)(unsafe.Add(a, uint32(aEH)+1104)) = cxh + acB
	m.G0 = lv + 16
	goto Sd
Sg:
	bRa = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+2308)) = uint8(bRa)
	By = acz
	goto Sh
Si:
	aED = *(*int32)(unsafe.Add(a, uint32(D)+2244))
	if aED == 0 {
		goto Sf
	}
	*(*int32)(unsafe.Add(a, uint32(D)+2244)) = aED - 1
	acA = acz
	goto Sj
Sk:
	beh = beg
	goto Sl
Sm:
	bei = int64(-9223372036854775807 - 1)
	goto Sn
So:
	acB = beh
	goto Sp
Sq:
	bRb = *(*int32)(unsafe.Add(a, uint32(D)+48))
	aEG = bRb + aEF*2176 + fw<<3 - 2072
	cxg = *(*int64)(unsafe.Add(a, uint32(aEG)))
	*(*int64)(unsafe.Add(a, uint32(aEG))) = cxg + acB
	goto Sr
Ss:
	bRq = m.G0
	d7 = bRq - 16
	m.G0 = d7
	aER = *(*int32)(unsafe.Add(a, uint32(D)+2244))
	if aER == 0 {
		goto St
	}
	bRt = *(*int32)(unsafe.Add(a, uint32(D)+2240))
	bRu = int32(*(*uint8)(unsafe.Add(a, uint32(bRt+aER-1))))
	m.StepsLeft = b - 1
	bRv = Fn914(m, 25349928, d7)
	a = m.M
	b = m.StepsLeft
	cxk = int64(*(*int32)(unsafe.Add(a, uint32(d7)+8)))
	cxl = *(*int64)(unsafe.Add(a, uint32(d7)))
	acC = cxk + cxl*1000000000
	aES = 127
	lz = *(*int32)(unsafe.Add(a, uint32(D)+2244))
	if bRu == aES {
		goto Su
	}
	if lz == 0 {
		aET = aES
		goto iQ
	}
	bRw = *(*int32)(unsafe.Add(a, uint32(D)+2240))
	Pl = int32(*(*uint8)(unsafe.Add(a, uint32(bRw+lz-1))))
	if 127 <= uint32(Pl) {
		aET = Pl
		goto iQ
	}
	bej = *(*int64)(unsafe.Add(a, uint32(D - -64 + Pl<<3)))
	if uint64(bej) <= uint64(acC) {
		goto Sv
	}
	bRx = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+2308)) = uint8(bRx)
	uM = lz
	BA = bej
dr:
	bRy = *(*int32)(unsafe.Add(a, uint32(D)+2240))
	*(*uint8)(unsafe.Add(a, uint32(bRy+uM))) = uint8(gU)
	bRz = *(*int32)(unsafe.Add(a, uint32(D)+2244))
	*(*int32)(unsafe.Add(a, uint32(D)+2244)) = bRz + 1
	if 127 <= uint32(gU) {
		goto Sw
	}
	*(*int64)(unsafe.Add(a, uint32(D+gU<<3)+64)) = BA
	m.G0 = d7 + 16
	bRA = *(*int32)(unsafe.Add(a, uint32(x)+3276))
	aEU = 1
	*(*int32)(unsafe.Add(a, uint32(x)+3276)) = bRA + aEU
	lA = ad + 752
	*(*uint8)(unsafe.Add(a, uint32(lA)+32)) = uint8(aEU)
	aEV = 0
	*(*int32)(unsafe.Add(a, uint32(lA)+8)) = aEV
	bek = 0
	*(*int64)(unsafe.Add(a, uint32(lA))) = bek
	*(*int32)(unsafe.Add(a, uint32(lA)+40)) = aEV
	*(*int64)(unsafe.Add(a, uint32(lA)+16)) = bek
	bRB = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+176)) = bRB
	cxm = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(ad)+168)) = cxm
	aEW = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+32)))
	*(*uint8)(unsafe.Add(a, uint32(ad)+200)) = uint8(aEW)
	Pm = bn + 16
	switch aEW {
	case 0:
		goto Sx
	case 1:
		goto Sy
	case 2:
		goto ds
	default:
		goto b
	}
Sa:
	m.StepsLeft = b - 1
	Fn10874(m, lx, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	m.G0 = lw + 16
	goto Ss
R6:
	gU = 127
	goto dq
R7:
	bRh = *(*int32)(unsafe.Add(a, uint32(D)+2240))
	bRi = int32(*(*uint8)(unsafe.Add(a, uint32(bRh+aEL-1))))
	aEM = bRi
	goto R8
Sb:
	m.StepsLeft = b - 1
	Fn10874(m, ly, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Sw:
	m.StepsLeft = b - 1
	Fn10874(m, gU, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iQ:
	m.StepsLeft = b - 1
	Fn10874(m, aET, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
St:
	m.StepsLeft = b - 1
	bRr = Fn914(m, 25349928, d7)
	a = m.M
	b = m.StepsLeft
	cxi = int64(*(*int32)(unsafe.Add(a, uint32(d7)+8)))
	cxj = *(*int64)(unsafe.Add(a, uint32(d7)))
	bRs = *(*int32)(unsafe.Add(a, uint32(D)+2244))
	uM = bRs
	BA = cxi + cxj*1000000000
	goto dr
Su:
	uM = lz
	BA = acC
	goto dr
Sv:
	uM = lz
	BA = acC
	goto dr
ds:
	cxq = *(*int64)(unsafe.Add(a, uint32(ad)+752))
	*(*int64)(unsafe.Add(a, uint32(ad)+216)) = cxq
	bRC = *(*int32)(unsafe.Add(a, uint32(ad)+760))
	*(*int32)(unsafe.Add(a, uint32(ad)+224)) = bRC
	aEY = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+784)))
	*(*uint8)(unsafe.Add(a, uint32(ad)+248)) = uint8(aEY)
	bRD = *(*int32)(unsafe.Add(a, uint32(bn)+40))
	*(*int32)(unsafe.Add(a, uint32(ad)+208)) = bRD
	switch aEY {
	case 0:
		goto Sz
	case 1:
		goto SA
	case 2:
		goto dt
	default:
		goto b
	}
Sx:
	aEX = ad + 184
	cxo = *(*int64)(unsafe.Add(a, uint32(Pm)+8))
	*(*int64)(unsafe.Add(a, uint32(aEX)+8)) = cxo
	cxp = *(*int64)(unsafe.Add(a, uint32(Pm)))
	*(*int64)(unsafe.Add(a, uint32(aEX))) = cxp
	goto ds
Sy:
	cxn = *(*int64)(unsafe.Add(a, uint32(Pm)))
	*(*int64)(unsafe.Add(a, uint32(ad)+184)) = cxn
	goto ds
dt:
	bRE = *(*int32)(unsafe.Add(a, uint32(ad)+792))
	*(*int32)(unsafe.Add(a, uint32(ad)+256)) = bRE
	Pn = 1
	bRF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3239)))
	m.StepsLeft = b - 1
	bRG = Fn3501(m, x, ad+168, bRF)
	a = m.M
	b = m.StepsLeft
	bRH = *(*int32)(unsafe.Add(a, uint32(x)+2612))
	if bRH == 0 {
		goto c
	}
	if bRG == 0 {
		uN = Pn
		goto du
	}
	bRI = *(*int32)(unsafe.Add(a, uint32(x)+2608))
	aE1 = *(*int32)(unsafe.Add(a, uint32(bRI)))
	bRJ = *(*int32)(unsafe.Add(a, uint32(aE1)+48))
	if bRJ != 0 {
		uN = Pn
		goto du
	}
	bRK = *(*int32)(unsafe.Add(a, uint32(aE1)+64))
	if bRK != 0 {
		uN = Pn
		goto du
	}
	bRL = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+41)))
	bRM = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3236)))
	bRN = *(*int32)(unsafe.Add(a, uint32(x)+3256))
	uN = base.B2i32(bRL == 0) & (bRM & base.B2i32(bRN == 15))
du:
	bRO = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+248)))
	if 3 <= uint32(bRO) {
		goto b
	}
	bRP = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+200)))
	if 3 <= uint32(bRP) {
		goto b
	}
	aE2 = *(*int32)(unsafe.Add(a, uint32(x)+2388))
	if aE2 != 0 {
		goto SB
	}
	aE3 = 127
SC:
	gV = aE3 & 255
	bRS = m.G0
	lB = bRS - 16
	m.G0 = lB
	m.StepsLeft = b - 1
	bRT = Fn914(m, 25349928, lB)
	a = m.M
	b = m.StepsLeft
	if uint32(gV) < 127 {
		goto SD
	}
	m.StepsLeft = b - 1
	Fn10874(m, gV, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Sz:
	aEZ = ad + 232
	aE0 = ad + 768
	cxs = *(*int64)(unsafe.Add(a, uint32(aE0)+8))
	*(*int64)(unsafe.Add(a, uint32(aEZ)+8)) = cxs
	cxt = *(*int64)(unsafe.Add(a, uint32(aE0)))
	*(*int64)(unsafe.Add(a, uint32(aEZ))) = cxt
	goto dt
SA:
	cxr = *(*int64)(unsafe.Add(a, uint32(ad)+768))
	*(*int64)(unsafe.Add(a, uint32(ad)+232)) = cxr
	goto dt
SB:
	bRQ = *(*int32)(unsafe.Add(a, uint32(x)+2384))
	bRR = int32(*(*uint8)(unsafe.Add(a, uint32(bRQ+aE2-1))))
	aE3 = bRR
	goto SC
SE:
	bRW = *(*int32)(unsafe.Add(a, uint32(x)+2388))
	if bRW != 0 {
		goto aM
	}
	aFc = *(*int32)(unsafe.Add(a, uint32(x)+2404))
	if aFc == 0 {
		goto aM
	}
	bRX = *(*int32)(unsafe.Add(a, uint32(x)+2400))
	bRY = int32(*(*uint8)(unsafe.Add(a, uint32(bRX+aFc-1))))
	if bRY != 128 {
		goto aM
	}
	bRZ = m.G0
	bZ = bRZ - 16
	m.G0 = bZ
	aFd = *(*int32)(unsafe.Add(a, uint32(D)+2260))
	if aFd != 0 {
		goto SF
	}
	aFg = 0
	m.StepsLeft = b - 1
	Fn10874(m, aFg, aFg)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
SG:
	aFb = 0
	m.StepsLeft = b - 1
	Fn10874(m, aFb, aFb)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
SH:
	aFa = 0
	m.StepsLeft = b - 1
	Fn10874(m, aFa, aFa)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
SD:
	cxu = int64(*(*int32)(unsafe.Add(a, uint32(lB)+8)))
	cxv = *(*int64)(unsafe.Add(a, uint32(lB)))
	bel = cxu + cxv*1000000000
	aE4 = D - -64 + gV<<3
	acD = *(*int64)(unsafe.Add(a, uint32(aE4)))
	if uint64(bel) < uint64(acD) {
		goto SI
	}
	BB = bel
SJ:
	if gV != 0 {
		goto SK
	}
	*(*int64)(unsafe.Add(a, uint32(D)+1088)) = BB
	aE6 = *(*int32)(unsafe.Add(a, uint32(D)+2244))
	if aE6 == 0 {
		goto SG
	}
	*(*int32)(unsafe.Add(a, uint32(D)+2244)) = aE6 - 1
	cxw = *(*int64)(unsafe.Add(a, uint32(D)+64))
	acE = cxw
SL:
	bem = 9223372036854775807
	BC = BB - acE
	if uint64(bem) <= uint64(BC) {
		goto SM
	}
	ben = BC
SN:
	if 0 < BC {
		goto SO
	}
	beo = BC
SP:
	if uint64(acE) < uint64(BB) {
		goto SQ
	}
	acF = beo
SR:
	aE7 = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if aE7 != 0 {
		goto SS
	}
ST:
	*(*int64)(unsafe.Add(a, uint32(aE4))) = 0
	aE9 = D + gV<<3
	cxy = *(*int64)(unsafe.Add(a, uint32(aE9)+1104))
	*(*int64)(unsafe.Add(a, uint32(aE9)+1104)) = cxy + acF
	m.G0 = lB + 16
	goto SE
SI:
	bRU = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+2308)) = uint8(bRU)
	BB = acD
	goto SJ
SK:
	aE5 = *(*int32)(unsafe.Add(a, uint32(D)+2244))
	if aE5 == 0 {
		goto SH
	}
	*(*int32)(unsafe.Add(a, uint32(D)+2244)) = aE5 - 1
	acE = acD
	goto SL
SM:
	ben = bem
	goto SN
SO:
	beo = int64(-9223372036854775807 - 1)
	goto SP
SQ:
	acF = ben
	goto SR
SS:
	bRV = *(*int32)(unsafe.Add(a, uint32(D)+48))
	aE8 = bRV + aE7*2176 + gV<<3 - 2072
	cxx = *(*int64)(unsafe.Add(a, uint32(aE8)))
	*(*int64)(unsafe.Add(a, uint32(aE8))) = cxx + acF
	goto ST
aM:
	if uN != 0 {
		bA = x
		bB = cX
		bC = cY
		bD = cZ
		a1 = ad
		bE = c0
		bF = c1
		bG = c2
		bH = c3
		bI = c4
		bJ = c5
		bK = c6
		bL = c7
		goto l
	}
	bSc = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3236)))
	if bSc != 1 {
		goto aN
	}
	bSd = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3269)))
	if bSd&1 != 0 {
		goto aN
	}
	bSe = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3240)))
	if bSe&1 != 0 {
		goto aN
	}
	bSf = *(*int32)(unsafe.Add(a, uint32(x)+3276))
	if uint32(bSf) < 2 {
		goto aN
	}
	bSg = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+3269)) = uint8(bSg)
	bA = x
	bB = cX
	bC = cY
	bD = cZ
	a1 = ad
	bE = c0
	bF = c1
	bG = c2
	bH = c3
	bI = c4
	bJ = c5
	bK = c6
	bL = c7
	goto l
iR:
	m.StepsLeft = b - 1
	Fn10874(m, aFh, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
SF:
	Po = aFd - 1
	*(*int32)(unsafe.Add(a, uint32(D)+2260)) = Po
	if Po == 0 {
		goto iS
	}
	Pp = Po
SU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR0 = *(*int32)(unsafe.Add(a, uint32(D)+2256))
	Pq = int32(*(*uint8)(unsafe.Add(a, uint32(bR0+Pp-1))))
	if uint32((Pq-127)&255) < 2 {
		goto iS
	}
	*(*int32)(unsafe.Add(a, uint32(D)+2260)) = Pp - 1
	if Pq != 0 {
		goto SV
	}
	bep = *(*int64)(unsafe.Add(a, uint32(D)+1088))
	m.StepsLeft = b - 1
	bR1 = Fn914(m, 25349928, bZ)
	a = m.M
	b = m.StepsLeft
	cxz = *(*int64)(unsafe.Add(a, uint32(D)+1096))
	beq = 9223372036854775807
	cxA = int64(*(*int32)(unsafe.Add(a, uint32(bZ)+8)))
	cxB = *(*int64)(unsafe.Add(a, uint32(bZ)))
	ber = cxA + cxB*1000000000
	BD = ber - bep
	if uint64(beq) <= uint64(BD) {
		goto SW
	}
	bes = BD
SX:
	if 0 < BD {
		goto SY
	}
	bet = BD
SZ:
	if uint64(bep) < uint64(ber) {
		goto S0
	}
	beu = bet
S1:
	*(*int64)(unsafe.Add(a, uint32(D)+1096)) = cxz + beu
	aFe = *(*int32)(unsafe.Add(a, uint32(D)+2244))
	if aFe == 0 {
		goto S2
	}
	bR4 = *(*int32)(unsafe.Add(a, uint32(D)+2240))
	bR5 = int32(*(*uint8)(unsafe.Add(a, uint32(bR4+aFe-1))))
	m.StepsLeft = b - 1
	bR6 = Fn914(m, 25349928, bZ)
	a = m.M
	b = m.StepsLeft
	cxE = int64(*(*int32)(unsafe.Add(a, uint32(bZ)+8)))
	cxF = *(*int64)(unsafe.Add(a, uint32(bZ)))
	acG = cxE + cxF*1000000000
	lC = *(*int32)(unsafe.Add(a, uint32(D)+2244))
	if bR5 == 127 {
		goto S3
	}
	if lC == 0 {
		goto S4
	}
	bR7 = *(*int32)(unsafe.Add(a, uint32(D)+2240))
	Pr = int32(*(*uint8)(unsafe.Add(a, uint32(bR7+lC-1))))
	if 127 <= uint32(Pr) {
		aFh = Pr
		goto iR
	}
	bev = *(*int64)(unsafe.Add(a, uint32(D - -64 + Pr<<3)))
	if uint64(bev) <= uint64(acG) {
		goto S5
	}
	bR8 = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+2308)) = uint8(bR8)
	uO = lC
	BE = bev
dv:
	bR9 = *(*int32)(unsafe.Add(a, uint32(D)+2240))
	bSa = 0
	*(*uint8)(unsafe.Add(a, uint32(bR9+uO))) = uint8(bSa)
	*(*int64)(unsafe.Add(a, uint32(D)+64)) = BE
	bSb = *(*int32)(unsafe.Add(a, uint32(D)+2244))
	*(*int32)(unsafe.Add(a, uint32(D)+2244)) = bSb + 1
S6:
	aFf = *(*int32)(unsafe.Add(a, uint32(D)+2260))
	if aFf != 0 {
		Pp = aFf
		goto SU
	}
iS:
	m.G0 = bZ + 16
	goto aM
SV:
	m.StepsLeft = b - 1
	Fn3730(m, D, Pq)
	a = m.M
	b = m.StepsLeft
	goto S6
SW:
	bes = beq
	goto SX
SY:
	bet = int64(-9223372036854775807 - 1)
	goto SZ
S0:
	beu = bes
	goto S1
S2:
	m.StepsLeft = b - 1
	bR2 = Fn914(m, 25349928, bZ)
	a = m.M
	b = m.StepsLeft
	cxC = int64(*(*int32)(unsafe.Add(a, uint32(bZ)+8)))
	cxD = *(*int64)(unsafe.Add(a, uint32(bZ)))
	bR3 = *(*int32)(unsafe.Add(a, uint32(D)+2244))
	uO = bR3
	BE = cxC + cxD*1000000000
	goto dv
S3:
	uO = lC
	BE = acG
	goto dv
S4:
	aFh = 127
	goto iR
S5:
	uO = lC
	BE = acG
	goto dv
aN:
	aFi = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+3269)) = uint8(aFi)
	*(*int32)(unsafe.Add(a, uint32(x)+3260)) = 4
	Z = x + 144
	Ps = *(*int32)(unsafe.Add(a, uint32(x)+2388))
	if Ps == aFi {
		goto dw
	}
	bSh = *(*int32)(unsafe.Add(a, uint32(x)+2384))
	bSi = int32(*(*uint8)(unsafe.Add(a, uint32(bSh+Ps-1))))
	if bSi != 0 {
		goto dw
	}
	aFj = Ps
S7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bSj = *(*int32)(unsafe.Add(a, uint32(x)+2400))
	bSk = *(*int32)(unsafe.Add(a, uint32(x)+2404))
	bSl = *(*int32)(unsafe.Add(a, uint32(x)+2384))
	aFk = 1
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bSl+aFj-aFk))))
	*(*uint8)(unsafe.Add(a, uint32(bSj+bSk))) = uint8(fx)
	bSm = *(*int32)(unsafe.Add(a, uint32(x)+2404))
	*(*int32)(unsafe.Add(a, uint32(x)+2404)) = bSm + aFk
	bSn = m.G0
	lD = bSn - 16
	m.G0 = lD
	m.StepsLeft = b - 1
	bSo = Fn914(m, 25349928, lD)
	a = m.M
	b = m.StepsLeft
	if uint32(fx) < 127 {
		goto S8
	}
	m.StepsLeft = b - 1
	Fn10874(m, fx, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	bSv = m.G0
	lE = bSv - 16
	m.G0 = lE
	switch int32(-10) {
	case 0:
		goto S9
	case 1:
		gW = 128
		goto dx
	default:
	}
	aFu = *(*int32)(unsafe.Add(a, uint32(Z)+2244))
	if aFu != 0 {
		goto Ta
	}
	aFv = 127
Tb:
	bSy = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	lF = bSy
Tc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(lF) {
		goto Td
	}
	aFw = lF << 4
	bSz = int32(*(*uint8)(unsafe.Add(a, uint32(aFw)+uint32(_consts[61]))))
	if bSz == aFv {
		gW = lF
		goto dx
	}
	aFx = int32(*(*uint8)(unsafe.Add(a, uint32(aFw)+uint32(_consts[62]))))
	if aFx != 127 {
		lF = aFx
		goto Tc
	}
	m.StepsLeft = b - 1
	bSA = Fn3719(m, 56)
	a = m.M
	b = m.StepsLeft
	aFy = 66
	aFz = *(*int32)(unsafe.Add(a, uint32(Z)+2244))
	if aFz == 0 {
		Pt = aFy
		goto iT
	}
	bSB = *(*int32)(unsafe.Add(a, uint32(Z)+2240))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(bSB+aFz-1))))
	if base.B2i32(lG == 0)|base.B2i32(lG == 127) != 0 {
		Pt = aFy
		goto iT
	}
	if 127 <= uint32(lG) {
		goto Te
	}
	bSC = int32(*(*uint8)(unsafe.Add(a, uint32(lG<<4)+uint32(_consts[63]))))
	Pt = bSC
iT:
	m.StepsLeft = b - 1
	bSD = Fn3719(m, Pt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(lE)+4)) = bSD
	*(*int32)(unsafe.Add(a, uint32(lE))) = bSA
	m.StepsLeft = b - 1
	bSE = Fn10873(m, 8451942, lE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bSE
	base.Wasm_trap_unreachable()
	for {
	}
Tf:
	bSr = *(*int32)(unsafe.Add(a, uint32(x)+2400))
	bSs = *(*int32)(unsafe.Add(a, uint32(x)+2404))
	bSt = 128
	*(*uint8)(unsafe.Add(a, uint32(bSr+bSs))) = uint8(bSt)
	bSu = *(*int32)(unsafe.Add(a, uint32(x)+2404))
	*(*int32)(unsafe.Add(a, uint32(x)+2404)) = bSu + 1
	goto dw
Tg:
	aFt = *(*int32)(unsafe.Add(a, uint32(x)+2388))
	if aFt != 0 {
		aFj = aFt
		goto S7
	}
	goto Tf
Th:
	aFs = 0
	m.StepsLeft = b - 1
	Fn10874(m, aFs, aFs)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ti:
	aFr = 0
	m.StepsLeft = b - 1
	Fn10874(m, aFr, aFr)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S8:
	cxG = int64(*(*int32)(unsafe.Add(a, uint32(lD)+8)))
	cxH = *(*int64)(unsafe.Add(a, uint32(lD)))
	bew = cxG + cxH*1000000000
	aFl = Z - -64 + fx<<3
	acH = *(*int64)(unsafe.Add(a, uint32(aFl)))
	if uint64(bew) < uint64(acH) {
		goto Tj
	}
	BF = bew
Tk:
	if fx != 0 {
		goto Tl
	}
	*(*int64)(unsafe.Add(a, uint32(Z)+1088)) = BF
	aFn = *(*int32)(unsafe.Add(a, uint32(Z)+2244))
	if aFn == 0 {
		goto Th
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+2244)) = aFn - 1
	cxI = *(*int64)(unsafe.Add(a, uint32(Z)+64))
	acI = cxI
Tm:
	bex = 9223372036854775807
	BG = BF - acI
	if uint64(bex) <= uint64(BG) {
		goto Tn
	}
	bey = BG
To:
	if 0 < BG {
		goto Tp
	}
	bez = BG
Tq:
	if uint64(acI) < uint64(BF) {
		goto Tr
	}
	acJ = bez
Ts:
	aFo = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	if aFo != 0 {
		goto Tt
	}
Tu:
	*(*int64)(unsafe.Add(a, uint32(aFl))) = 0
	aFq = Z + fx<<3
	cxK = *(*int64)(unsafe.Add(a, uint32(aFq)+1104))
	*(*int64)(unsafe.Add(a, uint32(aFq)+1104)) = cxK + acJ
	m.G0 = lD + 16
	goto Tg
Tj:
	bSp = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+2308)) = uint8(bSp)
	BF = acH
	goto Tk
Tl:
	aFm = *(*int32)(unsafe.Add(a, uint32(Z)+2244))
	if aFm == 0 {
		goto Ti
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+2244)) = aFm - 1
	acI = acH
	goto Tm
Tn:
	bey = bex
	goto To
Tp:
	bez = int64(-9223372036854775807 - 1)
	goto Tq
Tr:
	acJ = bey
	goto Ts
Tt:
	bSq = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	aFp = bSq + aFo*2176 + fx<<3 - 2072
	cxJ = *(*int64)(unsafe.Add(a, uint32(aFp)))
	*(*int64)(unsafe.Add(a, uint32(aFp))) = cxJ + acJ
	goto Tu
Tv:
	bSF = m.G0
	d8 = bSF - 16
	m.G0 = d8
	aFA = *(*int32)(unsafe.Add(a, uint32(Z)+2244))
	if aFA == 0 {
		goto Tw
	}
	bSI = *(*int32)(unsafe.Add(a, uint32(Z)+2240))
	bSJ = int32(*(*uint8)(unsafe.Add(a, uint32(bSI+aFA-1))))
	m.StepsLeft = b - 1
	bSK = Fn914(m, 25349928, d8)
	a = m.M
	b = m.StepsLeft
	cxN = int64(*(*int32)(unsafe.Add(a, uint32(d8)+8)))
	cxO = *(*int64)(unsafe.Add(a, uint32(d8)))
	acK = cxN + cxO*1000000000
	aFB = 127
	lH = *(*int32)(unsafe.Add(a, uint32(Z)+2244))
	if bSJ == aFB {
		goto Tx
	}
	if lH == 0 {
		aFC = aFB
		goto iU
	}
	bSL = *(*int32)(unsafe.Add(a, uint32(Z)+2240))
	Pu = int32(*(*uint8)(unsafe.Add(a, uint32(bSL+lH-1))))
	if 127 <= uint32(Pu) {
		aFC = Pu
		goto iU
	}
	beA = *(*int64)(unsafe.Add(a, uint32(Z - -64 + Pu<<3)))
	if uint64(beA) <= uint64(acK) {
		goto Ty
	}
	bSM = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+2308)) = uint8(bSM)
	uP = lH
	BH = beA
dy:
	bSN = *(*int32)(unsafe.Add(a, uint32(Z)+2240))
	*(*uint8)(unsafe.Add(a, uint32(bSN+uP))) = uint8(gW)
	bSO = *(*int32)(unsafe.Add(a, uint32(Z)+2244))
	*(*int32)(unsafe.Add(a, uint32(Z)+2244)) = bSO + 1
	if 127 <= uint32(gW) {
		goto Tz
	}
	*(*int64)(unsafe.Add(a, uint32(Z+gW<<3)+64)) = BH
	m.G0 = d8 + 16
	bSP = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(x)+3188)), base.Ui32(int32(1))))
	aFD = *(*int32)(unsafe.Add(a, uint32(x)+112))
	if aFD == 0 {
		goto iV
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(x)+108))
	aFE = aFD << 2
	aFF = 4
	aFG = aFE - aFF
	if aFG&aFF == 0 {
		goto TA
	}
	aFJ = uQ
TB:
	if aFG == 0 {
		goto iV
	}
	uS = aFJ
TC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	aFK = *(*int32)(unsafe.Add(a, uint32(uT)+1784))
	if aFK == 0 {
		goto iW
	}
	bSR = int32(*(*uint8)(unsafe.Add(a, uint32(uT)+1776)))
	aFL = int32(4) << (uint(32-bSR) % 32)
	if aFL == 0 {
		goto iW
	}
	base.MemoryFill(m, aFK, int32(0), aFL)
iW:
	aFM = 0
	*(*int32)(unsafe.Add(a, uint32(uT)+1808)) = aFM
	*(*int64)(unsafe.Add(a, uint32(uT)+1788)) = 0
	uU = *(*int32)(unsafe.Add(a, uint32(uS+4)))
	aFN = *(*int32)(unsafe.Add(a, uint32(uU)+1784))
	if aFN == aFM {
		goto iX
	}
	bSS = int32(*(*uint8)(unsafe.Add(a, uint32(uU)+1776)))
	aFO = int32(4) << (uint(32-bSS) % 32)
	if aFO == 0 {
		goto iX
	}
	base.MemoryFill(m, aFN, int32(0), aFO)
iX:
	*(*int32)(unsafe.Add(a, uint32(uU)+1808)) = 0
	*(*int64)(unsafe.Add(a, uint32(uU)+1788)) = 0
	aFP = uS + 8
	if aFP != uQ+aFE {
		uS = aFP
		goto TC
	}
iV:
	aFQ = 1
	bST = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(x)+3188)), base.Ui32(aFQ)))
	bSU = m.G0
	X = bSU - 80
	m.G0 = X
	bSV = *(*int32)(unsafe.Add(a, uint32(x)))
	bSW = *(*int32)(unsafe.Add(a, uint32(bSV)+68))
	bSX = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+20)) = uint8(bSX)
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bSW
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(X))) = 1
	bSY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3236)))
	if bSY != aFQ {
		QK = x
		QL = cX
		QM = cY
		QN = cZ
		vI = X
		QO = ad
		QP = c0
		QQ = Z
		QR = c1
		QS = c2
		QT = fu
		QU = c3
		QV = bn
		QW = fv
		QX = c4
		QY = c5
		QZ = c6
		Q0 = c7
		goto dz
	}
	bSZ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(x)+3188)), base.Ui32(int32(1))))
	aFR = *(*int32)(unsafe.Add(a, uint32(x)+112))
	if aFR == 0 {
		goto dA
	}
	aFS = aFR << 2
	uV = *(*int32)(unsafe.Add(a, uint32(x)+108))
	aFT = *(*int32)(unsafe.Add(a, uint32(uV)))
	bS0 = *(*int32)(unsafe.Add(a, uint32(aFT)+12))
	if bS0 == 0 {
		goto TD
	}
	aFX = aFT
	aFY = uV
TE:
	cl = X + 44
	bo = aFX
	aFZ = aFY
TF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS2 = *(*int32)(unsafe.Add(a, uint32(x)+108))
	c8 = *(*int32)(unsafe.Add(a, uint32(bS2)))
	bS3 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	if bS3 != 0 {
		goto TG
	}
TH:
	aGk = *(*int32)(unsafe.Add(a, uint32(bo)+1752))
	lK = aGk
	uY = aGk
TI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bTb = *(*int32)(unsafe.Add(a, uint32(bo)+1756))
	if uint32(uY) < uint32(lK+bTb<<2) {
		goto TJ
	}
TK:
	bT4 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	if bT4 == 0 {
		goto iY
	}
	bT5 = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+2322)))
	if bT5&1 == 0 {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = bo
	lY = c8 + 168
	P5 = X + 24
	bT6 = m.G0
	az = bT6 - 32
	m.G0 = az
	aHk = -2
	aHl = *(*int32)(unsafe.Add(a, uint32(P5)))
	aHm = aHl * -480352335
	if uint32(aHm) <= 1 {
		goto TL
	}
	g3 = aHm & aHk
TM:
	P6 = *(*int32)(unsafe.Add(a, uint32(lY)+8))
	if P6 == 0 {
		goto TN
	}
	beD = *(*int64)(unsafe.Add(a, uint32(lY)))
	aHn = base.I32_wrap_i64(beD) & 255
	aHo = int32(uint32(g3) >> (uint(aHn) % 32))
	aHp = 2
	vb = P6 + aHo<<(uint(aHp)%32)
	*(*int32)(unsafe.Add(a, uint32(az)+28)) = vb
	aHq = 32 - aHn
	aHr = vb + int32(1)<<(uint(aHq)%32)<<(uint(aHp)%32)
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = aHr
	P7 = *(*int32)(unsafe.Add(a, uint32(vb)))
	if P7 == 0 {
		goto TO
	}
	if P7&-2 != g3 {
		goto iZ
	}
	bT7 = *(*int32)(unsafe.Add(a, uint32(aHr)))
	if bT7 != aHl {
		goto iZ
	}
	cx4 = *(*int64)(unsafe.Add(a, uint32(az)+24))
	pO = cx4
i0:
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = g3
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = pO
	if base.I32_wrap_i64(pO) == 0 {
		goto i1
	}
	aHC = 1
	bUb = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(pO)>>32)))))
	if uint32(aHC) < uint32(bUb) {
		aHD = aHC
		goto TP
	}
i1:
	m.StepsLeft = b - 1
	bUc = Fn1536(m, lY, az+8, P5)
	a = m.M
	b = m.StepsLeft
	aHD = bUc
TP:
	m.G0 = az + 32
	if aHD == 0 {
		goto y
	}
iY:
	bUd = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+2321)))
	if bUd != 1 {
		goto i2
	}
	bUe = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	if int32(1)<<(uint(bUe)%32)&12 == 0 {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = bo
	l4 = c8 + 168
	Qe = X + 24
	bUf = m.G0
	aA = bUf - 32
	m.G0 = aA
	aHE = -2
	aHF = *(*int32)(unsafe.Add(a, uint32(Qe)))
	aHG = aHF * -480352335
	if uint32(aHG) <= 1 {
		goto TQ
	}
	g4 = aHG & aHE
TR:
	Qf = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if Qf == 0 {
		goto TS
	}
	beE = *(*int64)(unsafe.Add(a, uint32(l4)))
	aHH = base.I32_wrap_i64(beE) & 255
	aHI = int32(uint32(g4) >> (uint(aHH) % 32))
	aHJ = 2
	vd = Qf + aHI<<(uint(aHJ)%32)
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = vd
	aHK = 32 - aHH
	aHL = vd + int32(1)<<(uint(aHK)%32)<<(uint(aHJ)%32)
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = aHL
	Qg = *(*int32)(unsafe.Add(a, uint32(vd)))
	if Qg == 0 {
		goto TT
	}
	if Qg&-2 != g4 {
		goto i3
	}
	bUg = *(*int32)(unsafe.Add(a, uint32(aHL)))
	if bUg != aHF {
		goto i3
	}
	cya = *(*int64)(unsafe.Add(a, uint32(aA)+24))
	pP = cya
i4:
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = g4
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = pP
	if base.I32_wrap_i64(pP) == 0 {
		goto i5
	}
	aHW = 1
	bUk = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(pP)>>32)))))
	if uint32(aHW) < uint32(bUk) {
		aHX = aHW
		goto TU
	}
i5:
	m.StepsLeft = b - 1
	bUl = Fn1536(m, l4, aA+8, Qe)
	a = m.M
	b = m.StepsLeft
	aHX = bUl
TU:
	m.G0 = aA + 32
	if aHX == 0 {
		goto y
	}
i2:
	aHY = *(*int32)(unsafe.Add(a, uint32(bo)+1740))
	if aHY == 0 {
		goto i6
	}
	vf = aHY
TV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bUm = *(*int32)(unsafe.Add(a, uint32(vf)))
	bUn = *(*int32)(unsafe.Add(a, uint32(bUm)+16))
	m.StepsLeft = b - 1
	bUo = m.T0[bUn].(func(*base.Module, int32, int32) int32)(m, vf, c8)
	a = m.M
	b = m.StepsLeft
	if bUo == 0 {
		goto y
	}
	aHZ = *(*int32)(unsafe.Add(a, uint32(vf)+4))
	if aHZ&1 != 0 {
		goto i6
	}
	aH0 = aHZ & -2
	if aH0 != 0 {
		vf = aH0
		goto TV
	}
i6:
	bUp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+2320)))
	if bUp != 1 {
		goto dB
	}
	aH1 = *(*int32)(unsafe.Add(a, uint32(bo)+1748))
	if aH1 == 0 {
		goto i7
	}
	vg = aH1
TW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bUq = *(*int32)(unsafe.Add(a, uint32(vg)))
	bUr = *(*int32)(unsafe.Add(a, uint32(bUq)+16))
	m.StepsLeft = b - 1
	bUs = m.T0[bUr].(func(*base.Module, int32, int32) int32)(m, vg, c8)
	a = m.M
	b = m.StepsLeft
	if bUs == 0 {
		goto y
	}
	aH2 = *(*int32)(unsafe.Add(a, uint32(vg)+4))
	if aH2&1 != 0 {
		goto i7
	}
	aH3 = aH2 & -2
	if aH3 != 0 {
		vg = aH3
		goto TW
	}
i7:
	aH4 = *(*int32)(unsafe.Add(a, uint32(bo)+1744))
	if aH4 == 0 {
		goto dB
	}
	vh = aH4
TX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bUt = *(*int32)(unsafe.Add(a, uint32(vh)))
	bUu = *(*int32)(unsafe.Add(a, uint32(bUt)+16))
	m.StepsLeft = b - 1
	bUv = m.T0[bUu].(func(*base.Module, int32, int32) int32)(m, vh, c8)
	a = m.M
	b = m.StepsLeft
	if bUv == 0 {
		goto y
	}
	aH5 = *(*int32)(unsafe.Add(a, uint32(vh)+4))
	if aH5&1 != 0 {
		goto dB
	}
	aH6 = aH5 & -2
	if aH6 != 0 {
		vh = aH6
		goto TX
	}
dB:
	vi = aFZ + 4
TY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if vi == aFS+uV {
		goto dA
	}
	aH7 = *(*int32)(unsafe.Add(a, uint32(vi)))
	aH8 = vi + 4
	bUw = *(*int32)(unsafe.Add(a, uint32(aH7)+12))
	if bUw == 0 {
		vi = aH8
		goto TY
	}
	bUx = *(*int32)(unsafe.Add(a, uint32(x)+112))
	if bUx != 0 {
		bo = aH7
		aFZ = aH8 - 4
		goto TF
	}
	goto c
Td:
	m.StepsLeft = b - 1
	Fn10874(m, lF, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	m.G0 = lE + 16
	goto Tv
S9:
	gW = 127
	goto dx
Ta:
	bSw = *(*int32)(unsafe.Add(a, uint32(Z)+2240))
	bSx = int32(*(*uint8)(unsafe.Add(a, uint32(bSw+aFu-1))))
	aFv = bSx
	goto Tb
Te:
	m.StepsLeft = b - 1
	Fn10874(m, lG, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Tz:
	m.StepsLeft = b - 1
	Fn10874(m, gW, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iU:
	m.StepsLeft = b - 1
	Fn10874(m, aFC, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Tw:
	m.StepsLeft = b - 1
	bSG = Fn914(m, 25349928, d8)
	a = m.M
	b = m.StepsLeft
	cxL = int64(*(*int32)(unsafe.Add(a, uint32(d8)+8)))
	cxM = *(*int64)(unsafe.Add(a, uint32(d8)))
	bSH = *(*int32)(unsafe.Add(a, uint32(Z)+2244))
	uP = bSH
	BH = cxL + cxM*1000000000
	goto dy
Tx:
	uP = lH
	BH = acK
	goto dy
Ty:
	uP = lH
	BH = acK
	goto dy
TA:
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	aFH = *(*int32)(unsafe.Add(a, uint32(uR)+1784))
	if aFH == 0 {
		goto i8
	}
	bSQ = int32(*(*uint8)(unsafe.Add(a, uint32(uR)+1776)))
	aFI = int32(4) << (uint(32-bSQ) % 32)
	if aFI == 0 {
		goto i8
	}
	base.MemoryFill(m, aFH, int32(0), aFI)
i8:
	*(*int32)(unsafe.Add(a, uint32(uR)+1808)) = 0
	*(*int64)(unsafe.Add(a, uint32(uR)+1788)) = 0
	aFJ = uQ + 4
	goto TB
i9:
	bUX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aC)+3188)), base.Ui32(int32(1))))
	aJr = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	aJs = aJr << 2
	md = *(*int32)(unsafe.Add(a, uint32(aC)+108))
	if aJr == 0 {
		me = md
		goto ja
	}
	bUY = *(*int32)(unsafe.Add(a, uint32(md)))
	bUZ = *(*int32)(unsafe.Add(a, uint32(bUY)+12))
	if bUZ != 0 {
		me = md
		goto ja
	}
	Q1 = aJs - 4
	aJt = md
TZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q1 == 0 {
		goto dC
	}
	aJu = 4
	Q2 = aJt + aJu
	bU0 = *(*int32)(unsafe.Add(a, uint32(Q2)))
	bU1 = *(*int32)(unsafe.Add(a, uint32(bU0)+12))
	if bU1 == 0 {
		Q1 = Q1 - aJu
		aJt = Q2
		goto TZ
	}
	me = Q2
ja:
	aJv = aJs + md
	if me == aJv {
		goto dC
	}
	bU2 = *(*int32)(unsafe.Add(a, uint32(me)))
	Q3 = bU2
	aJw = me
T0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU3 = *(*int32)(unsafe.Add(a, uint32(Q3)+200))
	if bU3 == 0 {
		goto T1
	}
T2:
	vJ = aJw + 4
T3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJv == vJ {
		goto dC
	}
	aJx = *(*int32)(unsafe.Add(a, uint32(vJ)))
	aJy = vJ + 4
	bU4 = *(*int32)(unsafe.Add(a, uint32(aJx)+12))
	if bU4 == 0 {
		vJ = aJy
		goto T3
	}
	Q3 = aJx
	aJw = aJy - 4
	goto T0
dz:
	bUW = 1
	*(*uint8)(unsafe.Add(a, uint32(vI)+20)) = uint8(bUW)
	aC = QK
	aJc = QL
	aJd = QM
	aJe = QN
	c9 = vI
	aJf = QO
	aJg = QP
	aa = QQ
	aJh = QR
	aJi = QS
	aJj = QT
	aJk = QU
	aJl = QV
	aJm = QW
	aJn = QX
	aJo = QY
	aJp = QZ
	aJq = Q0
	goto i9
dA:
	bUz = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(x)+3188)), base.Ui32(int32(1))))
	aH9 = *(*int32)(unsafe.Add(a, uint32(x)))
	bUA = m.G0
	ag = bUA - 48
	m.G0 = ag
	aIa = *(*int32)(unsafe.Add(a, uint32(aH9)+692))
	aIb = aH9 + 692
	if aIa != aIb {
		goto T4
	}
	aIT = x
	aIU = cX
	aIV = cY
	aIW = cZ
	aIX = X
	aIY = ag
	aIZ = ad
	aI0 = c0
	aI1 = Z
	aI2 = c1
	aI3 = c2
	aI4 = fu
	aI5 = c3
	aI6 = bn
	aI7 = fv
	aI8 = c4
	aI9 = c5
	aJa = c6
	aJb = c7
T5:
	vq = aIT
	vr = aIU
	vs = aIV
	vt = aIW
	vu = aIX
	QI = aIY
	vv = aIZ
	vw = aI0
	vx = aI1
	vy = aI2
	vz = aI3
	vA = aI4
	vB = aI5
	vC = aI6
	vD = aI7
	vE = aI8
	vF = aI9
	vG = aJa
	vH = aJb
	QJ = 1
jb:
	m.G0 = QI + 48
	if QJ != 0 {
		aC = vq
		aJc = vr
		aJd = vs
		aJe = vt
		c9 = vu
		aJf = vv
		aJg = vw
		aa = vx
		aJh = vy
		aJi = vz
		aJj = vA
		aJk = vB
		aJl = vC
		aJm = vD
		aJn = vE
		aJo = vF
		aJp = vG
		aJq = vH
		goto i9
	}
	QK = vq
	QL = vr
	QM = vs
	QN = vt
	vI = vu
	QO = vv
	QP = vw
	QQ = vx
	QR = vy
	QS = vz
	QT = vA
	QU = vB
	QV = vC
	QW = vD
	QX = vE
	QY = vF
	QZ = vG
	Q0 = vH
	goto dz
TD:
	Pv = aFS - 4
	aFU = uV
T6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Pv == 0 {
		goto dA
	}
	aFV = 4
	Pw = aFU + aFV
	aFW = *(*int32)(unsafe.Add(a, uint32(Pw)))
	bS1 = *(*int32)(unsafe.Add(a, uint32(aFW)+12))
	if bS1 == 0 {
		Pv = Pv - aFV
		aFU = Pw
		goto T6
	}
	aFX = aFW
	aFY = Pw
	goto TE
y:
	bUy = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(x)+3188)), base.Ui32(int32(1))))
	QK = x
	QL = cX
	QM = cY
	QN = cZ
	vI = X
	QO = ad
	QP = c0
	QQ = Z
	QR = c1
	QS = c2
	QT = fu
	QU = c3
	QV = bn
	QW = fv
	QX = c4
	QY = c5
	QZ = c6
	Q0 = c7
	goto dz
TG:
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = c8
	lI = bo + 168
	Px = X + 24
	bS4 = m.G0
	ax = bS4 - 32
	m.G0 = ax
	aF0 = -2
	aF1 = *(*int32)(unsafe.Add(a, uint32(Px)))
	aF2 = aF1 * -480352335
	if uint32(aF2) <= 1 {
		goto T7
	}
	gX = aF2 & aF0
T8:
	Py = *(*int32)(unsafe.Add(a, uint32(lI)+8))
	if Py == 0 {
		goto T9
	}
	beB = *(*int64)(unsafe.Add(a, uint32(lI)))
	aF3 = base.I32_wrap_i64(beB) & 255
	aF4 = int32(uint32(gX) >> (uint(aF3) % 32))
	aF5 = 2
	uW = Py + aF4<<(uint(aF5)%32)
	*(*int32)(unsafe.Add(a, uint32(ax)+28)) = uW
	aF6 = 32 - aF3
	aF7 = uW + int32(1)<<(uint(aF6)%32)<<(uint(aF5)%32)
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = aF7
	Pz = *(*int32)(unsafe.Add(a, uint32(uW)))
	if Pz == 0 {
		goto Ua
	}
	if Pz&-2 != gX {
		goto jc
	}
	bS5 = *(*int32)(unsafe.Add(a, uint32(aF7)))
	if bS5 != aF1 {
		goto jc
	}
	cxQ = *(*int64)(unsafe.Add(a, uint32(ax)+24))
	pM = cxQ
jd:
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = gX
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = pM
	if base.I32_wrap_i64(pM) == 0 {
		goto je
	}
	aGi = 1
	bS9 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(pM)>>32)))))
	if uint32(aGi) < uint32(bS9) {
		aGj = aGi
		goto Ub
	}
je:
	m.StepsLeft = b - 1
	bTa = Fn1536(m, lI, ax+8, Px)
	a = m.M
	b = m.StepsLeft
	aGj = bTa
Ub:
	m.G0 = ax + 32
	if aGj == 0 {
		goto y
	}
	goto TH
T7:
	gX = aF0
	goto T8
T9:
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = gX
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 0
	goto je
Ua:
	cxP = *(*int64)(unsafe.Add(a, uint32(ax)+24))
	pM = cxP
	goto jd
jc:
	aF8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ax)+8)) = uint8(aF8)
	aF9 = -1
	cxR = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	aGa = uW
	PA = Pz
	PB = 1
	PC = Py
	aGb = aF8
	aGc = aF4
	acL = beB
	acM = cxR
Uc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aGd = ax + 8
	if aGb != 0 {
		PD = aGd
		lJ = PC
		BI = acL
		BJ = acM
		PE = 1
		goto jf
	}
	if PA == 1 {
		goto Ud
	}
	*(*int32)(unsafe.Add(a, uint32(aGa))) = PA | 1
	cxT = *(*int64)(unsafe.Add(a, uint32(lI)))
	bS6 = *(*int32)(unsafe.Add(a, uint32(lI)+8))
	PD = ax + 24
	lJ = bS6
	BI = cxT
	BJ = acM
	PE = 0
jf:
	aGe = (PB + aGc) & int32(int64(aF9<<(uint(aF6)%32))^int64(aF9))
	uX = lJ + aGe<<2
	*(*int32)(unsafe.Add(a, uint32(ax)+28)) = uX
	if lJ != 0 {
		goto Ue
	}
	aGf = 0
Uf:
	aGg = uX + aGf<<2
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = aGg
	PF = *(*int32)(unsafe.Add(a, uint32(uX)))
	if PF != 0 {
		goto Ug
	}
	aGh = PD
Uh:
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = BJ
	cxU = *(*int64)(unsafe.Add(a, uint32(aGh)))
	pM = cxU
	goto jd
Ud:
	cxS = *(*int64)(unsafe.Add(a, uint32(ax)+24))
	PD = aGd
	lJ = PC
	BI = acL
	BJ = cxS
	PE = 1
	goto jf
Ue:
	aGf = int32(1) << (uint(32-base.I32_wrap_i64(BI)&255) % 32)
	goto Uf
jg:
	aGa = uX
	PA = PF
	PB = PB + 1
	PC = lJ
	aGb = PE
	aGc = aGe
	acL = BI
	acM = BJ
	goto Uc
Ug:
	if PF&-2 != gX {
		goto jg
	}
	bS7 = *(*int32)(unsafe.Add(a, uint32(aGg)))
	bS8 = *(*int32)(unsafe.Add(a, uint32(Px)))
	if bS7 != bS8 {
		goto jg
	}
	aGh = ax + 24
	goto Uh
TJ:
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	fy = *(*int32)(unsafe.Add(a, uint32(uZ)+32))
	bTc = int32(*(*uint8)(unsafe.Add(a, uint32(uZ)+24)))
	if fy != 0 {
		goto Ui
	}
	PG = 0
Uj:
	aGl = PG << 2
	PH = fy + aGl
	cm = PH + PG*56
	if fy == 0 {
		goto Uk
	}
	bTd = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1 < uint32(bTd) {
		u0 = fy
		lN = PH
		goto dD
	}
	lL = fy + aGl + 56
	lM = fy + 4
Ul:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cm) <= uint32(lL) {
		u0 = lM
		lN = lL
		goto dD
	}
	bTe = *(*int32)(unsafe.Add(a, uint32(lM)))
	if uint32(bTe) < 2 {
		lL = lL + 56
		lM = lM + 4
		goto Ul
	}
	u0 = lM
	lN = lL
dD:
	if lN == cm {
		lX = lK
		goto dE
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	PI = u0
	lO = lN
Um:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bTf = *(*int32)(unsafe.Add(a, uint32(lO)+28))
	if bTf == 0 {
		goto Un
	}
	if lO == cm {
		lX = lK
		goto dE
	}
	lQ = u1 + 168
	aGm = PI
	PJ = lO
Uo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aGn = *(*int32)(unsafe.Add(a, uint32(PJ)))
	lR = *(*int32)(unsafe.Add(a, uint32(aGn)))
	bTh = *(*int32)(unsafe.Add(a, uint32(lR)+12))
	if int32(1)<<(uint(bTh)%32)&12 == 0 {
		goto z
	}
	bTi = *(*int32)(unsafe.Add(a, uint32(u1)+180))
	if bTi == 0 {
		goto aO
	}
	lS = *(*int32)(unsafe.Add(a, uint32(u1)+176))
	aGo = -2
	aGp = lR * -480352335
	if uint32(aGp) <= 1 {
		goto Up
	}
	u3 = aGp & aGo
Uq:
	aGq = int32(*(*uint8)(unsafe.Add(a, uint32(u1)+168)))
	aGr = int32(uint32(u3) >> (uint(aGq) % 32))
	aGs = aGr << 2
	PK = *(*int32)(unsafe.Add(a, uint32(lS+aGs)))
	if PK == 0 {
		goto aO
	}
	aGt = 32 - aGq
	if lS != 0 {
		goto Ur
	}
	aGu = 0
Us:
	aGv = lS + aGu<<2
	if u3 == PK&-2 {
		goto Ut
	}
Uu:
	aGw = -1
	aGx = int32(int64(aGw<<(uint(aGt)%32)) ^ int64(aGw))
	aGy = aGx & (aGr + 1)
	aGz = *(*int32)(unsafe.Add(a, uint32(lS+aGy<<2)))
	if aGz == 0 {
		goto aO
	}
	PL = aGy
	PM = 2
	PN = aGz
Uv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u3 == PN&-2 {
		goto Uw
	}
Ux:
	aGA = (PL + PM) & aGx
	aGB = *(*int32)(unsafe.Add(a, uint32(lS+aGA<<2)))
	if aGB != 0 {
		PL = aGA
		PM = PM + 1
		PN = aGB
		goto Uv
	}
aO:
	m.StepsLeft = b - 1
	aGD = Fn3750(m, X+24, uZ+16, aGn)
	a = m.M
	b = m.StepsLeft
jh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bTl = int32(*(*uint8)(unsafe.Add(a, uint32(X)+40)))
	if bTl == 0 {
		goto Uy
	}
	aGE = int32(*(*uint8)(unsafe.Add(a, uint32(X)+68)))
	bTn = *(*int32)(unsafe.Add(a, uint32(aGD)))
	bTo = *(*int32)(unsafe.Add(a, uint32(X)+32))
	if bTn != bTo {
		goto Uz
	}
	aGF = aGE
UA:
	if aGF&255 == 0 {
		goto z
	}
	aGG = *(*int32)(unsafe.Add(a, uint32(X)+44))
	bTp = *(*int32)(unsafe.Add(a, uint32(X)+52))
	if aGG != bTp {
		PQ = aGG
		goto ji
	}
	bTq = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+20)))
	if bTq != 1 {
		goto dF
	}
	aGH = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	cxV = *(*int64)(unsafe.Add(a, uint32(aGH)+8))
	*(*int64)(unsafe.Add(a, uint32(aGH)+8)) = cxV + 256
	gY = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	aGI = *(*int32)(unsafe.Add(a, uint32(gY)+24))
	bTr = *(*int32)(unsafe.Add(a, uint32(gY)+20))
	bTs = int32(*(*uint8)(unsafe.Add(a, uint32(gY)+8)))
	aGJ = 32 - bTs
	aGK = int32(1) << (uint(aGJ) % 32)
	bTt = *(*int32)(unsafe.Add(a, uint32(gY)+16))
	if bTt != 0 {
		goto UB
	}
	PO = 0
UC:
	if uint32(aGI+bTr) < uint32(int32(uint32(PO*3)>>2)) {
		goto dF
	}
	aGL = 2
	if uint32(aGI) < uint32(int32(uint32(PO)>>(uint(aGL)%32))) {
		goto UD
	}
	aGM = aGK
UE:
	m.StepsLeft = b - 1
	bTu = Fn1130(m, gY, aGM, 0)
	a = m.M
	b = m.StepsLeft
	if bTu != 2 {
		goto dF
	}
	m.StepsLeft = b - 1
	Fn1131(m, gY)
	a = m.M
	b = m.StepsLeft
dF:
	bTv = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+21)))
	if bTv != 1 {
		goto z
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	bTw = *(*int32)(unsafe.Add(a, uint32(u4)+20))
	aGN = bTw << 2
	if 12 <= uint32(aGN) {
		goto UF
	}
	PP = 4
UG:
	bTy = *(*int32)(unsafe.Add(a, uint32(u4)+16))
	if bTy == 0 {
		goto z
	}
	bTz = int32(*(*uint8)(unsafe.Add(a, uint32(u4)+8)))
	if int32(uint32(PP)>>(uint(32-bTz)%32)) != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	bTA = Fn1130(m, u4, PP, 0)
	a = m.M
	b = m.StepsLeft
z:
	lV = aGm + 4
	g1 = PJ + 56
UH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cm) <= uint32(g1) {
		goto UI
	}
	bT0 = *(*int32)(unsafe.Add(a, uint32(lV)))
	if uint32(bT0) < 2 {
		lV = lV + 4
		g1 = g1 + 56
		goto UH
	}
UI:
	if g1 == cm {
		P4 = lV
		va = g1
		goto jj
	}
	P3 = lV
	u9 = g1
UJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT1 = *(*int32)(unsafe.Add(a, uint32(u9)+28))
	if bT1 != 0 {
		P4 = P3
		va = u9
		goto jj
	}
	lW = P3 + 4
	g2 = u9 + 56
UK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cm) <= uint32(g2) {
		goto UL
	}
	bT2 = *(*int32)(unsafe.Add(a, uint32(lW)))
	if uint32(bT2) < 2 {
		lW = lW + 4
		g2 = g2 + 56
		goto UK
	}
UL:
	if g2 != cm {
		P3 = lW
		u9 = g2
		goto UJ
	}
	P4 = lW
	va = g2
jj:
	if va != cm {
		aGm = P4
		PJ = va
		goto Uo
	}
	bT3 = *(*int32)(unsafe.Add(a, uint32(bo)+1752))
	lX = bT3
dE:
	aHj = uY + 4
	if uint32(lX) <= uint32(aHj) {
		lK = lX
		uY = aHj
		goto TI
	}
	goto TK
Ui:
	PG = int32(1) << (uint(32-bTc) % 32)
	goto Uj
Uk:
	u0 = 0
	lN = PH
	goto dD
Un:
	u2 = PI + 4
	lP = lO + 56
UM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cm) <= uint32(lP) {
		goto UN
	}
	bTg = *(*int32)(unsafe.Add(a, uint32(u2)))
	if uint32(bTg) < 2 {
		u2 = u2 + 4
		lP = lP + 56
		goto UM
	}
UN:
	if lP != cm {
		PI = u2
		lO = lP
		goto Um
	}
	lX = lK
	goto dE
UO:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
UP:
	goto UO
Up:
	u3 = aGo
	goto Uq
Ur:
	aGu = int32(1) << (uint(aGt) % 32)
	goto Us
jk:
	if 1 < uint32(aGC) {
		goto z
	}
	goto aO
Ut:
	bTj = *(*int32)(unsafe.Add(a, uint32(aGv+aGs)))
	if bTj == lR {
		aGC = PK
		goto jk
	}
	goto Uu
Uw:
	bTk = *(*int32)(unsafe.Add(a, uint32(aGv+PL<<2)))
	if bTk == lR {
		aGC = PN
		goto jk
	}
	goto Ux
UQ:
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = lR
	PS = X + 76
	bTH = m.G0
	ay = bTH - 32
	m.G0 = ay
	aGR = -2
	aGS = *(*int32)(unsafe.Add(a, uint32(PS)))
	aGT = aGS * -480352335
	if uint32(aGT) <= 1 {
		goto UR
	}
	gZ = aGT & aGR
US:
	PT = *(*int32)(unsafe.Add(a, uint32(lQ)+8))
	if PT == 0 {
		goto UT
	}
	beC = *(*int64)(unsafe.Add(a, uint32(lQ)))
	aGU = base.I32_wrap_i64(beC) & 255
	aGV = int32(uint32(gZ) >> (uint(aGU) % 32))
	aGW = 2
	u6 = PT + aGV<<(uint(aGW)%32)
	*(*int32)(unsafe.Add(a, uint32(ay)+28)) = u6
	aGX = 32 - aGU
	aGY = u6 + int32(1)<<(uint(aGX)%32)<<(uint(aGW)%32)
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = aGY
	PU = *(*int32)(unsafe.Add(a, uint32(u6)))
	if PU == 0 {
		goto UU
	}
	if PU&-2 != gZ {
		goto jl
	}
	bTI = *(*int32)(unsafe.Add(a, uint32(aGY)))
	if bTI != aGS {
		goto jl
	}
	cxX = *(*int64)(unsafe.Add(a, uint32(ay)+24))
	pN = cxX
jm:
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = gZ
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = pN
	if base.I32_wrap_i64(pN) == 0 {
		goto jn
	}
	aG9 = 1
	bTM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(pN)>>32)))))
	if uint32(aG9) < uint32(bTM) {
		aHa = aG9
		goto UV
	}
jn:
	m.StepsLeft = b - 1
	bTN = Fn1536(m, lQ, ay+8, PS)
	a = m.M
	b = m.StepsLeft
	aHa = bTN
UV:
	m.G0 = ay + 32
	bTO = int32(*(*uint8)(unsafe.Add(a, uint32(X)+68)))
	if bTO != 0 {
		goto UW
	}
UX:
	if aHa == 0 {
		goto y
	}
	goto z
ji:
	PR = *(*int32)(unsafe.Add(a, uint32(PQ)))
	aGP = PR & -1048576
	bTC = *(*int32)(unsafe.Add(a, uint32(aGP)))
	if bTC == 0 {
		goto UY
	}
UZ:
	bTF = *(*int32)(unsafe.Add(a, uint32(X)+48))
	aGQ = *(*int32)(unsafe.Add(a, uint32(X)+52))
	u5 = bTF + 4
	lT = PQ + 8
U0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = u5
	*(*int32)(unsafe.Add(a, uint32(X)+44)) = lT
	if uint32(aGQ) <= uint32(lT) {
		goto U1
	}
	bTG = *(*int32)(unsafe.Add(a, uint32(u5)))
	if uint32(bTG) < 2 {
		u5 = u5 + 4
		lT = lT + 8
		goto U0
	}
U1:
	if lT != aGQ {
		goto jh
	}
	m.StepsLeft = b - 1
	Fn1128(m, aGD)
	a = m.M
	b = m.StepsLeft
	goto jh
Uz:
	if aGE&255 == 0 {
		goto UP
	}
	bTB = *(*int32)(unsafe.Add(a, uint32(X)+44))
	PQ = bTB
	goto ji
Uy:
	bTm = int32(*(*uint8)(unsafe.Add(a, uint32(X)+68)))
	aGF = bTm
	goto UA
UB:
	PO = aGK
	goto UC
UD:
	aGM = aGL << (uint(aGJ) % 32)
	goto UE
UF:
	aGO = 1
	bTx = base.I32_div_u_s(aGN|2, int32(3))
	PP = aGO << (uint(0-base.I32_clz(bTx-aGO)) % 32)
	goto UG
UY:
	bTD = 0
	bTE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aGP+int32(uint32(PR)>>6)&16380-192)))))
	if int32(uint32(bTE)>>(uint(int32(uint32(PR)>>3))%32))&1 == bTD {
		goto UQ
	}
	goto UZ
UR:
	gZ = aGR
	goto US
UT:
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = gZ
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 0
	goto jn
UU:
	cxW = *(*int64)(unsafe.Add(a, uint32(ay)+24))
	pN = cxW
	goto jm
jl:
	aGZ = 0
	*(*uint8)(unsafe.Add(a, uint32(ay)+8)) = uint8(aGZ)
	aG0 = -1
	cxY = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	aG1 = u6
	PV = PU
	PW = 1
	PX = PT
	aG2 = aGZ
	aG3 = aGV
	acN = beC
	acO = cxY
U2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG4 = ay + 8
	if aG2 != 0 {
		PY = aG4
		lU = PX
		BK = acN
		BL = acO
		PZ = 1
		goto jo
	}
	if PV == 1 {
		goto U3
	}
	*(*int32)(unsafe.Add(a, uint32(aG1))) = PV | 1
	cx0 = *(*int64)(unsafe.Add(a, uint32(lQ)))
	bTJ = *(*int32)(unsafe.Add(a, uint32(lQ)+8))
	PY = ay + 24
	lU = bTJ
	BK = cx0
	BL = acO
	PZ = 0
jo:
	aG5 = (PW + aG3) & int32(int64(aG0<<(uint(aGX)%32))^int64(aG0))
	u7 = lU + aG5<<2
	*(*int32)(unsafe.Add(a, uint32(ay)+28)) = u7
	if lU != 0 {
		goto U4
	}
	aG6 = 0
U5:
	aG7 = u7 + aG6<<2
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = aG7
	P0 = *(*int32)(unsafe.Add(a, uint32(u7)))
	if P0 != 0 {
		goto U6
	}
	aG8 = PY
U7:
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = BL
	cx1 = *(*int64)(unsafe.Add(a, uint32(aG8)))
	pN = cx1
	goto jm
U3:
	cxZ = *(*int64)(unsafe.Add(a, uint32(ay)+24))
	PY = aG4
	lU = PX
	BK = acN
	BL = cxZ
	PZ = 1
	goto jo
U4:
	aG6 = int32(1) << (uint(32-base.I32_wrap_i64(BK)&255) % 32)
	goto U5
jp:
	aG1 = u7
	PV = P0
	PW = PW + 1
	PX = lU
	aG2 = PZ
	aG3 = aG5
	acN = BK
	acO = BL
	goto U2
U6:
	if P0&-2 != gZ {
		goto jp
	}
	bTK = *(*int32)(unsafe.Add(a, uint32(aG7)))
	bTL = *(*int32)(unsafe.Add(a, uint32(PS)))
	if bTK != bTL {
		goto jp
	}
	aG8 = ay + 24
	goto U7
UW:
	bTP = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+20)))
	if bTP != 1 {
		goto dG
	}
	aHb = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	cx2 = *(*int64)(unsafe.Add(a, uint32(aHb)+8))
	*(*int64)(unsafe.Add(a, uint32(aHb)+8)) = cx2 + 256
	g0 = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	aHc = *(*int32)(unsafe.Add(a, uint32(g0)+24))
	bTQ = *(*int32)(unsafe.Add(a, uint32(g0)+20))
	bTR = int32(*(*uint8)(unsafe.Add(a, uint32(g0)+8)))
	aHd = 32 - bTR
	aHe = int32(1) << (uint(aHd) % 32)
	bTS = *(*int32)(unsafe.Add(a, uint32(g0)+16))
	if bTS != 0 {
		goto U8
	}
	P1 = 0
U9:
	if uint32(aHc+bTQ) < uint32(int32(uint32(P1*3)>>2)) {
		goto dG
	}
	aHf = 2
	if uint32(aHc) < uint32(int32(uint32(P1)>>(uint(aHf)%32))) {
		goto Va
	}
	aHg = aHe
Vb:
	m.StepsLeft = b - 1
	bTT = Fn1130(m, g0, aHg, 0)
	a = m.M
	b = m.StepsLeft
	if bTT != 2 {
		goto dG
	}
	m.StepsLeft = b - 1
	Fn1131(m, g0)
	a = m.M
	b = m.StepsLeft
dG:
	bTU = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+21)))
	if bTU != 1 {
		goto dH
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	bTV = *(*int32)(unsafe.Add(a, uint32(u8)+20))
	aHh = bTV << 2
	if 12 <= uint32(aHh) {
		goto Vc
	}
	P2 = 4
Vd:
	bTX = *(*int32)(unsafe.Add(a, uint32(u8)+16))
	if bTX == 0 {
		goto dH
	}
	bTY = int32(*(*uint8)(unsafe.Add(a, uint32(u8)+8)))
	if int32(uint32(P2)>>(uint(32-bTY)%32)) != 0 {
		goto dH
	}
	m.StepsLeft = b - 1
	bTZ = Fn1130(m, u8, P2, 0)
	a = m.M
	b = m.StepsLeft
dH:
	goto UX
U8:
	P1 = aHe
	goto U9
Va:
	aHg = aHf << (uint(aHd) % 32)
	goto Vb
Vc:
	aHi = 1
	bTW = base.I32_div_u_s(aHh|2, int32(3))
	P2 = aHi << (uint(0-base.I32_clz(bTW-aHi)) % 32)
	goto Vd
TL:
	g3 = aHk
	goto TM
TN:
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = g3
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 0
	goto i1
TO:
	cx3 = *(*int64)(unsafe.Add(a, uint32(az)+24))
	pO = cx3
	goto i0
iZ:
	aHs = 0
	*(*uint8)(unsafe.Add(a, uint32(az)+8)) = uint8(aHs)
	aHt = -1
	cx5 = *(*int64)(unsafe.Add(a, uint32(az)+8))
	aHu = vb
	P8 = P7
	P9 = 1
	Qa = P6
	aHv = aHs
	aHw = aHo
	acP = beD
	acQ = cx5
Ve:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aHx = az + 8
	if aHv != 0 {
		Qb = aHx
		lZ = Qa
		BM = acP
		BN = acQ
		Qc = 1
		goto jq
	}
	if P8 == 1 {
		goto Vf
	}
	*(*int32)(unsafe.Add(a, uint32(aHu))) = P8 | 1
	cx7 = *(*int64)(unsafe.Add(a, uint32(lY)))
	bT8 = *(*int32)(unsafe.Add(a, uint32(lY)+8))
	Qb = az + 24
	lZ = bT8
	BM = cx7
	BN = acQ
	Qc = 0
jq:
	aHy = (P9 + aHw) & int32(int64(aHt<<(uint(aHq)%32))^int64(aHt))
	vc = lZ + aHy<<2
	*(*int32)(unsafe.Add(a, uint32(az)+28)) = vc
	if lZ != 0 {
		goto Vg
	}
	aHz = 0
Vh:
	aHA = vc + aHz<<2
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = aHA
	Qd = *(*int32)(unsafe.Add(a, uint32(vc)))
	if Qd != 0 {
		goto Vi
	}
	aHB = Qb
Vj:
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = BN
	cx8 = *(*int64)(unsafe.Add(a, uint32(aHB)))
	pO = cx8
	goto i0
Vf:
	cx6 = *(*int64)(unsafe.Add(a, uint32(az)+24))
	Qb = aHx
	lZ = Qa
	BM = acP
	BN = cx6
	Qc = 1
	goto jq
Vg:
	aHz = int32(1) << (uint(32-base.I32_wrap_i64(BM)&255) % 32)
	goto Vh
jr:
	aHu = vc
	P8 = Qd
	P9 = P9 + 1
	Qa = lZ
	aHv = Qc
	aHw = aHy
	acP = BM
	acQ = BN
	goto Ve
Vi:
	if Qd&-2 != g3 {
		goto jr
	}
	bT9 = *(*int32)(unsafe.Add(a, uint32(aHA)))
	bUa = *(*int32)(unsafe.Add(a, uint32(P5)))
	if bT9 != bUa {
		goto jr
	}
	aHB = az + 24
	goto Vj
TQ:
	g4 = aHE
	goto TR
TS:
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = g4
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 0
	goto i5
TT:
	cx9 = *(*int64)(unsafe.Add(a, uint32(aA)+24))
	pP = cx9
	goto i4
i3:
	aHM = 0
	*(*uint8)(unsafe.Add(a, uint32(aA)+8)) = uint8(aHM)
	aHN = -1
	cyb = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	aHO = vd
	Qh = Qg
	Qi = 1
	Qj = Qf
	aHP = aHM
	aHQ = aHI
	acR = beE
	acS = cyb
Vk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aHR = aA + 8
	if aHP != 0 {
		Qk = aHR
		l5 = Qj
		BO = acR
		BP = acS
		Ql = 1
		goto js
	}
	if Qh == 1 {
		goto Vl
	}
	*(*int32)(unsafe.Add(a, uint32(aHO))) = Qh | 1
	cyd = *(*int64)(unsafe.Add(a, uint32(l4)))
	bUh = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	Qk = aA + 24
	l5 = bUh
	BO = cyd
	BP = acS
	Ql = 0
js:
	aHS = (Qi + aHQ) & int32(int64(aHN<<(uint(aHK)%32))^int64(aHN))
	ve = l5 + aHS<<2
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = ve
	if l5 != 0 {
		goto Vm
	}
	aHT = 0
Vn:
	aHU = ve + aHT<<2
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = aHU
	Qm = *(*int32)(unsafe.Add(a, uint32(ve)))
	if Qm != 0 {
		goto Vo
	}
	aHV = Qk
Vp:
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = BP
	cye = *(*int64)(unsafe.Add(a, uint32(aHV)))
	pP = cye
	goto i4
Vl:
	cyc = *(*int64)(unsafe.Add(a, uint32(aA)+24))
	Qk = aHR
	l5 = Qj
	BO = acR
	BP = cyc
	Ql = 1
	goto js
Vm:
	aHT = int32(1) << (uint(32-base.I32_wrap_i64(BO)&255) % 32)
	goto Vn
jt:
	aHO = ve
	Qh = Qm
	Qi = Qi + 1
	Qj = l5
	aHP = Ql
	aHQ = aHS
	acR = BO
	acS = BP
	goto Vk
Vo:
	if Qm&-2 != g4 {
		goto jt
	}
	bUi = *(*int32)(unsafe.Add(a, uint32(aHU)))
	bUj = *(*int32)(unsafe.Add(a, uint32(Qe)))
	if bUi != bUj {
		goto jt
	}
	aHV = aA + 24
	goto Vp
T4:
	l6 = aIa
Vq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bUB = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	bUC = *(*int32)(unsafe.Add(a, uint32(bUB)))
	g5 = *(*int32)(unsafe.Add(a, uint32(bUC&-1048576)+32))
	bUD = *(*int32)(unsafe.Add(a, uint32(g5)+12))
	if int32(1)<<(uint(bUD)%32)&12 == 0 {
		goto dI
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l6)+56))
	bUE = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+48)))
	if g6 != 0 {
		goto Vr
	}
	aIc = 0
Vs:
	Qn = aIc << 2
	Qo = g6 + Qn
	vj = Qo + Qn
	if g6 == 0 {
		goto Vt
	}
	bUF = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1 < uint32(bUF) {
		vk = g6
		l7 = Qo
		goto dJ
	}
	g7 = g6 + 4
Vu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Qp = g7 + Qn
	if uint32(vj) <= uint32(Qp) {
		vk = g7
		l7 = Qp
		goto dJ
	}
	bUG = *(*int32)(unsafe.Add(a, uint32(g7)))
	if uint32(bUG) < 2 {
		g7 = g7 + 4
		goto Vu
	}
	vk = g7
	l7 = Qp
dJ:
	if l7 == vj {
		goto dI
	}
	aId = g5 + 168
	aIe = vk
	Qq = l7
Vv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(Qq)))
	bUH = *(*int32)(unsafe.Add(a, uint32(l8)+12))
	if int32(1)<<(uint(bUH)%32)&12 == 0 {
		goto ju
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = l8
	aIf = -2
	aIg = l8 * -480352335
	if uint32(aIg) <= 1 {
		goto Vw
	}
	g8 = aIg & aIf
Vx:
	Qr = *(*int32)(unsafe.Add(a, uint32(g5)+176))
	if Qr == 0 {
		goto Vy
	}
	beF = *(*int64)(unsafe.Add(a, uint32(aId)))
	aIh = base.I32_wrap_i64(beF) & 255
	aIi = int32(uint32(g8) >> (uint(aIh) % 32))
	aIj = 2
	vl = Qr + aIi<<(uint(aIj)%32)
	*(*int32)(unsafe.Add(a, uint32(ag)+44)) = vl
	aIk = 32 - aIh
	aIl = vl + int32(1)<<(uint(aIk)%32)<<(uint(aIj)%32)
	*(*int32)(unsafe.Add(a, uint32(ag)+40)) = aIl
	Qs = *(*int32)(unsafe.Add(a, uint32(vl)))
	if Qs == 0 {
		goto Vz
	}
	if Qs&-2 != g8 {
		goto jv
	}
	bUI = *(*int32)(unsafe.Add(a, uint32(aIl)))
	if bUI != l8 {
		goto jv
	}
	cyg = *(*int64)(unsafe.Add(a, uint32(ag)+40))
	pQ = cyg
jw:
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = g8
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = pQ
	if base.I32_wrap_i64(pQ) == 0 {
		goto jx
	}
	bUM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(pQ)>>32)))))
	if 2 <= uint32(bUM) {
		goto jy
	}
jx:
	m.StepsLeft = b - 1
	bUN = Fn1536(m, aId, ag+16, ag+12)
	a = m.M
	b = m.StepsLeft
	if bUN != 0 {
		goto jy
	}
	vq = x
	vr = cX
	vs = cY
	vt = cZ
	vu = X
	QI = ag
	vv = ad
	vw = c0
	vx = Z
	vy = c1
	vz = c2
	vA = fu
	vB = c3
	vC = bn
	vD = fv
	vE = c4
	vF = c5
	vG = c6
	vH = c7
	QJ = 0
	goto jb
VA:
	aIT = x
	aIU = cX
	aIV = cY
	aIW = cZ
	aIX = X
	aIY = ag
	aIZ = ad
	aI0 = c0
	aI1 = Z
	aI2 = c1
	aI3 = c2
	aI4 = fu
	aI5 = c3
	aI6 = bn
	aI7 = fv
	aI8 = c4
	aI9 = c5
	aJa = c6
	aJb = c7
	goto T5
dI:
	aIS = *(*int32)(unsafe.Add(a, uint32(l6)))
	if aIS != aIb {
		l6 = aIS
		goto Vq
	}
	goto VA
Vr:
	aIc = int32(1) << (uint(32-bUE) % 32)
	goto Vs
Vt:
	vk = 0
	l7 = Qo
	goto dJ
ju:
	aIQ = 4
	mc = Qq + aIQ
	vp = aIe + aIQ
VB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(vj) <= uint32(mc) {
		goto VC
	}
	aIR = 4
	bUV = *(*int32)(unsafe.Add(a, uint32(vp)))
	if uint32(bUV) < 2 {
		mc = mc + aIR
		vp = vp + aIR
		goto VB
	}
VC:
	if mc != vj {
		aIe = vp
		Qq = mc
		goto Vv
	}
	goto dI
Vw:
	g8 = aIf
	goto Vx
jy:
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = g5
	ma = l8 + 168
	Qz = ag + 16
	bUO = m.G0
	aB = bUO - 32
	m.G0 = aB
	aIw = -2
	aIx = *(*int32)(unsafe.Add(a, uint32(Qz)))
	aIy = aIx * -480352335
	if uint32(aIy) <= 1 {
		goto VD
	}
	g9 = aIy & aIw
VE:
	QA = *(*int32)(unsafe.Add(a, uint32(ma)+8))
	if QA == 0 {
		goto VF
	}
	beG = *(*int64)(unsafe.Add(a, uint32(ma)))
	aIz = base.I32_wrap_i64(beG) & 255
	aIA = int32(uint32(g9) >> (uint(aIz) % 32))
	aIB = 2
	vn = QA + aIA<<(uint(aIB)%32)
	*(*int32)(unsafe.Add(a, uint32(aB)+28)) = vn
	aIC = 32 - aIz
	aID = vn + int32(1)<<(uint(aIC)%32)<<(uint(aIB)%32)
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = aID
	QB = *(*int32)(unsafe.Add(a, uint32(vn)))
	if QB == 0 {
		goto VG
	}
	if QB&-2 != g9 {
		goto jz
	}
	bUP = *(*int32)(unsafe.Add(a, uint32(aID)))
	if bUP != aIx {
		goto jz
	}
	cym = *(*int64)(unsafe.Add(a, uint32(aB)+24))
	pR = cym
jA:
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = g9
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = pR
	if base.I32_wrap_i64(pR) == 0 {
		goto jB
	}
	aIO = 1
	bUT = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(pR)>>32)))))
	if uint32(aIO) < uint32(bUT) {
		aIP = aIO
		goto VH
	}
jB:
	m.StepsLeft = b - 1
	bUU = Fn1536(m, ma, aB+8, Qz)
	a = m.M
	b = m.StepsLeft
	aIP = bUU
VH:
	m.G0 = aB + 32
	if aIP != 0 {
		goto ju
	}
	vq = x
	vr = cX
	vs = cY
	vt = cZ
	vu = X
	QI = ag
	vv = ad
	vw = c0
	vx = Z
	vy = c1
	vz = c2
	vA = fu
	vB = c3
	vC = bn
	vD = fv
	vE = c4
	vF = c5
	vG = c6
	vH = c7
	QJ = 0
	goto jb
Vy:
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = g8
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = 0
	goto jx
Vz:
	cyf = *(*int64)(unsafe.Add(a, uint32(ag)+40))
	pQ = cyf
	goto jw
jv:
	aIm = 0
	*(*uint8)(unsafe.Add(a, uint32(ag)+32)) = uint8(aIm)
	aIn = -1
	cyh = *(*int64)(unsafe.Add(a, uint32(ag)+32))
	aIo = vl
	Qt = 1
	Qu = Qs
	Qv = Qr
	aIp = aIm
	aIq = aIi
	acT = beF
	acU = cyh
VI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aIr = ag + 32
	if aIp != 0 {
		l9 = Qv
		Qw = aIr
		BQ = acT
		BR = acU
		Qx = 1
		goto jC
	}
	if Qu == 1 {
		goto VJ
	}
	*(*int32)(unsafe.Add(a, uint32(aIo))) = Qu | 1
	cyj = *(*int64)(unsafe.Add(a, uint32(g5)+168))
	bUJ = *(*int32)(unsafe.Add(a, uint32(g5)+176))
	l9 = bUJ
	Qw = ag + 40
	BQ = cyj
	BR = acU
	Qx = 0
jC:
	aIs = (Qt + aIq) & int32(int64(aIn<<(uint(aIk)%32))^int64(aIn))
	vm = l9 + aIs<<2
	*(*int32)(unsafe.Add(a, uint32(ag)+44)) = vm
	if l9 != 0 {
		goto VK
	}
	aIt = 0
VL:
	aIu = vm + aIt<<2
	*(*int32)(unsafe.Add(a, uint32(ag)+40)) = aIu
	Qy = *(*int32)(unsafe.Add(a, uint32(vm)))
	if Qy != 0 {
		goto VM
	}
	aIv = Qw
VN:
	*(*int64)(unsafe.Add(a, uint32(ag)+32)) = BR
	cyk = *(*int64)(unsafe.Add(a, uint32(aIv)))
	pQ = cyk
	goto jw
VJ:
	cyi = *(*int64)(unsafe.Add(a, uint32(ag)+40))
	l9 = Qv
	Qw = aIr
	BQ = acT
	BR = cyi
	Qx = 1
	goto jC
VK:
	aIt = int32(1) << (uint(32-base.I32_wrap_i64(BQ)&255) % 32)
	goto VL
jD:
	aIo = vm
	Qt = Qt + 1
	Qu = Qy
	Qv = l9
	aIp = Qx
	aIq = aIs
	acT = BQ
	acU = BR
	goto VI
VM:
	if Qy&-2 != g8 {
		goto jD
	}
	bUK = *(*int32)(unsafe.Add(a, uint32(aIu)))
	bUL = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if bUK != bUL {
		goto jD
	}
	aIv = ag + 40
	goto VN
VD:
	g9 = aIw
	goto VE
VF:
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = g9
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 0
	goto jB
VG:
	cyl = *(*int64)(unsafe.Add(a, uint32(aB)+24))
	pR = cyl
	goto jA
jz:
	aIE = 0
	*(*uint8)(unsafe.Add(a, uint32(aB)+8)) = uint8(aIE)
	aIF = -1
	cyn = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	aIG = vn
	QC = QB
	QD = 1
	QE = QA
	aIH = aIE
	aII = aIA
	acV = beG
	acW = cyn
VO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aIJ = aB + 8
	if aIH != 0 {
		QF = aIJ
		mb = QE
		BS = acV
		BT = acW
		QG = 1
		goto jE
	}
	if QC == 1 {
		goto VP
	}
	*(*int32)(unsafe.Add(a, uint32(aIG))) = QC | 1
	cyp = *(*int64)(unsafe.Add(a, uint32(ma)))
	bUQ = *(*int32)(unsafe.Add(a, uint32(ma)+8))
	QF = aB + 24
	mb = bUQ
	BS = cyp
	BT = acW
	QG = 0
jE:
	aIK = (QD + aII) & int32(int64(aIF<<(uint(aIC)%32))^int64(aIF))
	vo = mb + aIK<<2
	*(*int32)(unsafe.Add(a, uint32(aB)+28)) = vo
	if mb != 0 {
		goto VQ
	}
	aIL = 0
VR:
	aIM = vo + aIL<<2
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = aIM
	QH = *(*int32)(unsafe.Add(a, uint32(vo)))
	if QH != 0 {
		goto VS
	}
	aIN = QF
VT:
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = BT
	cyq = *(*int64)(unsafe.Add(a, uint32(aIN)))
	pR = cyq
	goto jA
VP:
	cyo = *(*int64)(unsafe.Add(a, uint32(aB)+24))
	QF = aIJ
	mb = QE
	BS = acV
	BT = cyo
	QG = 1
	goto jE
VQ:
	aIL = int32(1) << (uint(32-base.I32_wrap_i64(BS)&255) % 32)
	goto VR
jF:
	aIG = vo
	QC = QH
	QD = QD + 1
	QE = mb
	aIH = QG
	aII = aIK
	acV = BS
	acW = BT
	goto VO
VS:
	if QH&-2 != g9 {
		goto jF
	}
	bUR = *(*int32)(unsafe.Add(a, uint32(aIM)))
	bUS = *(*int32)(unsafe.Add(a, uint32(Qz)))
	if bUR != bUS {
		goto jF
	}
	aIN = aB + 24
	goto VT
dC:
	aJz = 1
	bU5 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aC)+3188)), base.Ui32(aJz)))
	vK = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	bU6 = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+20)))
	if bU6 != aJz {
		goto VU
	}
	aJA = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if aJA == 0 {
		goto VV
	}
	Q4 = vK
	Q5 = aJA
	aJB = Q4
	ha = Q5
VW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ha)+196)) = vK
	aJC = *(*int32)(unsafe.Add(a, uint32(ha)+192))
	*(*int32)(unsafe.Add(a, uint32(ha)+192)) = aJB
	if aJC != 0 {
		Q4 = ha
		Q5 = aJC
		aJB = Q4
		ha = Q5
		goto VW
	}
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = 0
	aJD = ha
VX:
	bU7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c9)+20)) = uint8(bU7)
	mf = aJD
VY:
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = 0
	if mf != 0 {
		goto VZ
	}
V0:
	*(*int32)(unsafe.Add(a, uint32(aC)+3552)) = mf
	*(*int32)(unsafe.Add(a, uint32(aC)+3548)) = mf
	aJF = 1
	*(*int32)(unsafe.Add(a, uint32(aC)+3536)) = aJF
	bU8 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aC)+3188)), base.Ui32(aJF)))
	aJG = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	aJH = aJG << 2
	mg = *(*int32)(unsafe.Add(a, uint32(aC)+108))
	if aJG == 0 {
		mh = mg
		goto jG
	}
	bU9 = *(*int32)(unsafe.Add(a, uint32(mg)))
	bVa = *(*int32)(unsafe.Add(a, uint32(bU9)+12))
	if bVa != 0 {
		mh = mg
		goto jG
	}
	Q7 = aJH - 4
	aJI = mg
V1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q7 == 0 {
		goto dK
	}
	aJJ = 4
	Q8 = aJI + aJJ
	bVb = *(*int32)(unsafe.Add(a, uint32(Q8)))
	bVc = *(*int32)(unsafe.Add(a, uint32(bVb)+12))
	if bVc == 0 {
		Q7 = Q7 - aJJ
		aJI = Q8
		goto V1
	}
	mh = Q8
jG:
	aJK = aJH + mg
	if mh == aJK {
		goto dK
	}
	bVd = *(*int32)(unsafe.Add(a, uint32(mh)))
	vL = bVd
	aJL = mh
V2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJM = *(*int32)(unsafe.Add(a, uint32(vL)+176))
	if aJM == 0 {
		goto jH
	}
	bVe = int32(*(*uint8)(unsafe.Add(a, uint32(vL)+168)))
	aJN = int32(4) << (uint(32-bVe) % 32)
	if aJN == 0 {
		goto jH
	}
	base.MemoryFill(m, aJM, int32(0), aJN)
jH:
	*(*int64)(unsafe.Add(a, uint32(vL)+180)) = 0
	vM = aJL + 4
V3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJK == vM {
		goto dK
	}
	aJO = *(*int32)(unsafe.Add(a, uint32(vM)))
	aJP = vM + 4
	bVf = *(*int32)(unsafe.Add(a, uint32(aJO)+12))
	if bVf == 0 {
		vM = aJP
		goto V3
	}
	vL = aJO
	aJL = aJP - 4
	goto V2
T1:
	m.StepsLeft = b - 1
	Fn3751(m, c9, Q3)
	a = m.M
	b = m.StepsLeft
	goto T2
VU:
	mf = vK
	goto VY
VV:
	aJD = vK
	goto VX
VZ:
	Q6 = mf
V4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(Q6)+200)) = 0
	aJE = *(*int32)(unsafe.Add(a, uint32(Q6)+192))
	if aJE != 0 {
		Q6 = aJE
		goto V4
	}
	goto V0
dK:
	bVg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aC)+3188)), base.Ui32(int32(1))))
	m.G0 = c9 + 80
	*(*int32)(unsafe.Add(a, uint32(aC)+3276)) = 0
	aJQ = *(*int32)(unsafe.Add(a, uint32(aC)+3556))
	bVh = *(*int32)(unsafe.Add(a, uint32(aJQ)))
	bVi = *(*int32)(unsafe.Add(a, uint32(bVh)+12))
	m.StepsLeft = b - 1
	m.T0[bVi].(func(*base.Module, int32))(m, aJQ)
	a = m.M
	b = m.StepsLeft
	aJR = *(*int32)(unsafe.Add(a, uint32(aC)+2388))
	if aJR != 0 {
		goto V5
	}
	aJS = 127
V6:
	hb = aJS & 255
	bVl = m.G0
	mi = bVl - 16
	m.G0 = mi
	m.StepsLeft = b - 1
	bVm = Fn914(m, 25349928, mi)
	a = m.M
	b = m.StepsLeft
	if uint32(hb) < 127 {
		goto V7
	}
	m.StepsLeft = b - 1
	Fn10874(m, hb, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V5:
	bVj = *(*int32)(unsafe.Add(a, uint32(aC)+2384))
	bVk = int32(*(*uint8)(unsafe.Add(a, uint32(bVj+aJR-1))))
	aJS = bVk
	goto V6
V8:
	bVp = *(*int32)(unsafe.Add(a, uint32(aC)+2388))
	if bVp != 0 {
		goto aP
	}
	aJ1 = *(*int32)(unsafe.Add(a, uint32(aC)+2404))
	if aJ1 == 0 {
		goto aP
	}
	bVq = *(*int32)(unsafe.Add(a, uint32(aC)+2400))
	bVr = int32(*(*uint8)(unsafe.Add(a, uint32(bVq+aJ1-1))))
	if bVr != 128 {
		goto aP
	}
	bVs = m.G0
	b0 = bVs - 16
	m.G0 = b0
	aJ2 = *(*int32)(unsafe.Add(a, uint32(aa)+2260))
	if aJ2 != 0 {
		goto V9
	}
	aJ5 = 0
	m.StepsLeft = b - 1
	Fn10874(m, aJ5, aJ5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Wa:
	aJ0 = 0
	m.StepsLeft = b - 1
	Fn10874(m, aJ0, aJ0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Wb:
	aJZ = 0
	m.StepsLeft = b - 1
	Fn10874(m, aJZ, aJZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V7:
	cyr = int64(*(*int32)(unsafe.Add(a, uint32(mi)+8)))
	cys = *(*int64)(unsafe.Add(a, uint32(mi)))
	beH = cyr + cys*1000000000
	aJT = aa - -64 + hb<<3
	acX = *(*int64)(unsafe.Add(a, uint32(aJT)))
	if uint64(beH) < uint64(acX) {
		goto Wc
	}
	BU = beH
Wd:
	if hb != 0 {
		goto We
	}
	*(*int64)(unsafe.Add(a, uint32(aa)+1088)) = BU
	aJV = *(*int32)(unsafe.Add(a, uint32(aa)+2244))
	if aJV == 0 {
		goto Wa
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+2244)) = aJV - 1
	cyt = *(*int64)(unsafe.Add(a, uint32(aa)+64))
	acY = cyt
Wf:
	beI = 9223372036854775807
	BV = BU - acY
	if uint64(beI) <= uint64(BV) {
		goto Wg
	}
	beJ = BV
Wh:
	if 0 < BV {
		goto Wi
	}
	beK = BV
Wj:
	if uint64(acY) < uint64(BU) {
		goto Wk
	}
	acZ = beK
Wl:
	aJW = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	if aJW != 0 {
		goto Wm
	}
Wn:
	*(*int64)(unsafe.Add(a, uint32(aJT))) = 0
	aJY = aa + hb<<3
	cyv = *(*int64)(unsafe.Add(a, uint32(aJY)+1104))
	*(*int64)(unsafe.Add(a, uint32(aJY)+1104)) = cyv + acZ
	m.G0 = mi + 16
	goto V8
Wc:
	bVn = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+2308)) = uint8(bVn)
	BU = acX
	goto Wd
We:
	aJU = *(*int32)(unsafe.Add(a, uint32(aa)+2244))
	if aJU == 0 {
		goto Wb
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+2244)) = aJU - 1
	acY = acX
	goto Wf
Wg:
	beJ = beI
	goto Wh
Wi:
	beK = int64(-9223372036854775807 - 1)
	goto Wj
Wk:
	acZ = beJ
	goto Wl
Wm:
	bVo = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	aJX = bVo + aJW*2176 + hb<<3 - 2072
	cyu = *(*int64)(unsafe.Add(a, uint32(aJX)))
	*(*int64)(unsafe.Add(a, uint32(aJX))) = cyu + acZ
	goto Wn
aP:
	f = aC
	mk = aJc
	ml = aJd
	mm = aJe
	mn = aJf
	mo = aJg
	mp = aJh
	mq = aJi
	vO = aJj
	mr = aJk
	aN = aJl
	vP = aJm
	ms = aJn
	mt = aJo
	mu = aJp
	mv = aJq
	goto fU
jI:
	m.StepsLeft = b - 1
	Fn10874(m, aJ6, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V9:
	Q9 = aJ2 - 1
	*(*int32)(unsafe.Add(a, uint32(aa)+2260)) = Q9
	if Q9 == 0 {
		goto jJ
	}
	Ra = Q9
Wo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bVt = *(*int32)(unsafe.Add(a, uint32(aa)+2256))
	Rb = int32(*(*uint8)(unsafe.Add(a, uint32(bVt+Ra-1))))
	if uint32((Rb-127)&255) < 2 {
		goto jJ
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+2260)) = Ra - 1
	if Rb != 0 {
		goto Wp
	}
	beL = *(*int64)(unsafe.Add(a, uint32(aa)+1088))
	m.StepsLeft = b - 1
	bVu = Fn914(m, 25349928, b0)
	a = m.M
	b = m.StepsLeft
	cyw = *(*int64)(unsafe.Add(a, uint32(aa)+1096))
	beM = 9223372036854775807
	cyx = int64(*(*int32)(unsafe.Add(a, uint32(b0)+8)))
	cyy = *(*int64)(unsafe.Add(a, uint32(b0)))
	beN = cyx + cyy*1000000000
	BW = beN - beL
	if uint64(beM) <= uint64(BW) {
		goto Wq
	}
	beO = BW
Wr:
	if 0 < BW {
		goto Ws
	}
	beP = BW
Wt:
	if uint64(beL) < uint64(beN) {
		goto Wu
	}
	beQ = beP
Wv:
	*(*int64)(unsafe.Add(a, uint32(aa)+1096)) = cyw + beQ
	aJ3 = *(*int32)(unsafe.Add(a, uint32(aa)+2244))
	if aJ3 == 0 {
		goto Ww
	}
	bVx = *(*int32)(unsafe.Add(a, uint32(aa)+2240))
	bVy = int32(*(*uint8)(unsafe.Add(a, uint32(bVx+aJ3-1))))
	m.StepsLeft = b - 1
	bVz = Fn914(m, 25349928, b0)
	a = m.M
	b = m.StepsLeft
	cyB = int64(*(*int32)(unsafe.Add(a, uint32(b0)+8)))
	cyC = *(*int64)(unsafe.Add(a, uint32(b0)))
	ac0 = cyB + cyC*1000000000
	mj = *(*int32)(unsafe.Add(a, uint32(aa)+2244))
	if bVy == 127 {
		goto Wx
	}
	if mj == 0 {
		goto Wy
	}
	bVA = *(*int32)(unsafe.Add(a, uint32(aa)+2240))
	Rc = int32(*(*uint8)(unsafe.Add(a, uint32(bVA+mj-1))))
	if 127 <= uint32(Rc) {
		aJ6 = Rc
		goto jI
	}
	beR = *(*int64)(unsafe.Add(a, uint32(aa - -64 + Rc<<3)))
	if uint64(beR) <= uint64(ac0) {
		goto Wz
	}
	bVB = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+2308)) = uint8(bVB)
	vN = mj
	BX = beR
dL:
	bVC = *(*int32)(unsafe.Add(a, uint32(aa)+2240))
	bVD = 0
	*(*uint8)(unsafe.Add(a, uint32(bVC+vN))) = uint8(bVD)
	*(*int64)(unsafe.Add(a, uint32(aa)+64)) = BX
	bVE = *(*int32)(unsafe.Add(a, uint32(aa)+2244))
	*(*int32)(unsafe.Add(a, uint32(aa)+2244)) = bVE + 1
WA:
	aJ4 = *(*int32)(unsafe.Add(a, uint32(aa)+2260))
	if aJ4 != 0 {
		Ra = aJ4
		goto Wo
	}
jJ:
	m.G0 = b0 + 16
	goto aP
Wp:
	m.StepsLeft = b - 1
	Fn3730(m, aa, Rb)
	a = m.M
	b = m.StepsLeft
	goto WA
Wq:
	beO = beM
	goto Wr
Ws:
	beP = int64(-9223372036854775807 - 1)
	goto Wt
Wu:
	beQ = beO
	goto Wv
Ww:
	m.StepsLeft = b - 1
	bVv = Fn914(m, 25349928, b0)
	a = m.M
	b = m.StepsLeft
	cyz = int64(*(*int32)(unsafe.Add(a, uint32(b0)+8)))
	cyA = *(*int64)(unsafe.Add(a, uint32(b0)))
	bVw = *(*int32)(unsafe.Add(a, uint32(aa)+2244))
	vN = bVw
	BX = cyz + cyA*1000000000
	goto dL
Wx:
	vN = mj
	BX = ac0
	goto dL
Wy:
	aJ6 = 127
	goto jI
Wz:
	vN = mj
	BX = ac0
	goto dL
WB:
	if aMa == 0 {
		bA = f
		bB = mk
		bC = ml
		bD = mm
		a1 = mn
		bE = mo
		bF = mp
		bG = mq
		bH = mr
		bI = ms
		bJ = mt
		bK = mu
		bL = mv
		goto l
	}
	aMM = *(*int32)(unsafe.Add(a, uint32(f)+3556))
	bZs = *(*int32)(unsafe.Add(a, uint32(aMM)))
	bZt = *(*int32)(unsafe.Add(a, uint32(bZs)+12))
	m.StepsLeft = b - 1
	m.T0[bZt].(func(*base.Module, int32))(m, aMM)
	a = m.M
	b = m.StepsLeft
	j = f + 144
	R4 = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if R4 == 0 {
		goto dM
	}
	bZu = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	bZv = int32(*(*uint8)(unsafe.Add(a, uint32(bZu+R4-1))))
	if bZv != 0 {
		goto dM
	}
	aMN = R4
WC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZw = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	bZx = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	bZy = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	aMO = 1
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bZy+aMN-aMO))))
	*(*uint8)(unsafe.Add(a, uint32(bZw+bZx))) = uint8(fC)
	bZz = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	*(*int32)(unsafe.Add(a, uint32(f)+2404)) = bZz + aMO
	bZA = m.G0
	mR = bZA - 16
	m.G0 = mR
	m.StepsLeft = b - 1
	bZB = Fn914(m, 25349928, mR)
	a = m.M
	b = m.StepsLeft
	if uint32(fC) < 127 {
		goto WD
	}
	m.StepsLeft = b - 1
	Fn10874(m, fC, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	d9 = *(*int32)(unsafe.Add(a, uint32(bVH)+76))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = d9
	if d9 != 0 {
		goto WE
	}
WF:
	n = f + 144
	Rf = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if Rf == 0 {
		goto dN
	}
	bVS = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	bVT = int32(*(*uint8)(unsafe.Add(a, uint32(bVS+Rf-1))))
	if bVT != 0 {
		goto dN
	}
	aKa = Rf
WG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bVU = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	bVV = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	bVW = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	aKb = 1
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(bVW+aKa-aKb))))
	*(*uint8)(unsafe.Add(a, uint32(bVU+bVV))) = uint8(fz)
	bVX = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	*(*int32)(unsafe.Add(a, uint32(f)+2404)) = bVX + aKb
	bVY = m.G0
	mx = bVY - 16
	m.G0 = mx
	m.StepsLeft = b - 1
	bVZ = Fn914(m, 25349928, mx)
	a = m.M
	b = m.StepsLeft
	if uint32(fz) < 127 {
		goto WH
	}
	m.StepsLeft = b - 1
	Fn10874(m, fz, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vs:
	Rd = 8505284
	Re = 30
	goto bO
vr:
	Rd = 8526363
	Re = 28
	goto bO
WE:
	aJ7 = 0
	bVJ = Q + 12
	aJ8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d9)+8))))
	bVK = *(*int32)(unsafe.Add(a, uint32(d9)))
	if uint32(bVK) <= uint32(aJ8) {
		goto WI
	}
WJ:
	bVL = 4
	bVM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d9)+4))))
	mw = bVM + aJ8*40
	bVN = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(mw))), uint32(Rd))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(mw)+4)), uint32(aJ7))
	bVO = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(mw)+8)), uint32(bVJ))
	aJ9 = 1
	bVP = aJ7 | Re<<16 | aJ9
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(mw)+32)), uint32(bVP))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(mw)+24)), uint32(bVN))
	bVQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d9)+8))))
	bVR = bVQ + aJ9
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d9)+8)), uint32(bVR))
	goto WF
WI:
	m.StepsLeft = b - 1
	Fn5250(m, d9)
	a = m.M
	b = m.StepsLeft
	goto WJ
dN:
	bV6 = m.G0
	my = bV6 - 16
	m.G0 = my
	switch int32(-10) {
	case 0:
		goto WK
	case 1:
		hc = 128
		goto dO
	default:
	}
	aKl = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	if aKl != 0 {
		goto WL
	}
	aKm = 127
WM:
	bV9 = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	mz = bV9
WN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(mz) {
		goto WO
	}
	aKn = mz << 4
	bWa = int32(*(*uint8)(unsafe.Add(a, uint32(aKn)+uint32(_consts[61]))))
	if bWa == aKm {
		hc = mz
		goto dO
	}
	aKo = int32(*(*uint8)(unsafe.Add(a, uint32(aKn)+uint32(_consts[62]))))
	if aKo != 127 {
		mz = aKo
		goto WN
	}
	m.StepsLeft = b - 1
	bWb = Fn3719(m, 56)
	a = m.M
	b = m.StepsLeft
	aKp = 66
	aKq = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	if aKq == 0 {
		Rg = aKp
		goto jK
	}
	bWc = *(*int32)(unsafe.Add(a, uint32(n)+2240))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(bWc+aKq-1))))
	if base.B2i32(mA == 0)|base.B2i32(mA == 127) != 0 {
		Rg = aKp
		goto jK
	}
	if 127 <= uint32(mA) {
		goto WP
	}
	bWd = int32(*(*uint8)(unsafe.Add(a, uint32(mA<<4)+uint32(_consts[63]))))
	Rg = bWd
jK:
	m.StepsLeft = b - 1
	bWe = Fn3719(m, Rg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(my)+4)) = bWe
	*(*int32)(unsafe.Add(a, uint32(my))) = bWb
	m.StepsLeft = b - 1
	bWf = Fn10873(m, 8451942, my)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bWf
	base.Wasm_trap_unreachable()
	for {
	}
WQ:
	bV2 = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	bV3 = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	bV4 = 128
	*(*uint8)(unsafe.Add(a, uint32(bV2+bV3))) = uint8(bV4)
	bV5 = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	*(*int32)(unsafe.Add(a, uint32(f)+2404)) = bV5 + 1
	goto dN
WR:
	aKk = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if aKk != 0 {
		aKa = aKk
		goto WG
	}
	goto WQ
WS:
	aKj = 0
	m.StepsLeft = b - 1
	Fn10874(m, aKj, aKj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
WT:
	aKi = 0
	m.StepsLeft = b - 1
	Fn10874(m, aKi, aKi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
WH:
	cyD = int64(*(*int32)(unsafe.Add(a, uint32(mx)+8)))
	cyE = *(*int64)(unsafe.Add(a, uint32(mx)))
	beS = cyD + cyE*1000000000
	aKc = n - -64 + fz<<3
	ac1 = *(*int64)(unsafe.Add(a, uint32(aKc)))
	if uint64(beS) < uint64(ac1) {
		goto WU
	}
	BY = beS
WV:
	if fz != 0 {
		goto WW
	}
	*(*int64)(unsafe.Add(a, uint32(n)+1088)) = BY
	aKe = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	if aKe == 0 {
		goto WS
	}
	*(*int32)(unsafe.Add(a, uint32(n)+2244)) = aKe - 1
	cyF = *(*int64)(unsafe.Add(a, uint32(n)+64))
	ac2 = cyF
WX:
	beT = 9223372036854775807
	BZ = BY - ac2
	if uint64(beT) <= uint64(BZ) {
		goto WY
	}
	beU = BZ
WZ:
	if 0 < BZ {
		goto W0
	}
	beV = BZ
W1:
	if uint64(ac2) < uint64(BY) {
		goto W2
	}
	ac3 = beV
W3:
	aKf = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if aKf != 0 {
		goto W4
	}
W5:
	*(*int64)(unsafe.Add(a, uint32(aKc))) = 0
	aKh = n + fz<<3
	cyH = *(*int64)(unsafe.Add(a, uint32(aKh)+1104))
	*(*int64)(unsafe.Add(a, uint32(aKh)+1104)) = cyH + ac3
	m.G0 = mx + 16
	goto WR
WU:
	bV0 = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2308)) = uint8(bV0)
	BY = ac1
	goto WV
WW:
	aKd = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	if aKd == 0 {
		goto WT
	}
	*(*int32)(unsafe.Add(a, uint32(n)+2244)) = aKd - 1
	ac2 = ac1
	goto WX
WY:
	beU = beT
	goto WZ
W0:
	beV = int64(-9223372036854775807 - 1)
	goto W1
W2:
	ac3 = beU
	goto W3
W4:
	bV1 = *(*int32)(unsafe.Add(a, uint32(n)+48))
	aKg = bV1 + aKf*2176 + fz<<3 - 2072
	cyG = *(*int64)(unsafe.Add(a, uint32(aKg)))
	*(*int64)(unsafe.Add(a, uint32(aKg))) = cyG + ac3
	goto W5
W6:
	bWg = m.G0
	ea = bWg - 16
	m.G0 = ea
	aKr = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	if aKr == 0 {
		goto W7
	}
	bWj = *(*int32)(unsafe.Add(a, uint32(n)+2240))
	bWk = int32(*(*uint8)(unsafe.Add(a, uint32(bWj+aKr-1))))
	m.StepsLeft = b - 1
	bWl = Fn914(m, 25349928, ea)
	a = m.M
	b = m.StepsLeft
	cyK = int64(*(*int32)(unsafe.Add(a, uint32(ea)+8)))
	cyL = *(*int64)(unsafe.Add(a, uint32(ea)))
	ac4 = cyK + cyL*1000000000
	aKs = 127
	mB = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	if bWk == aKs {
		goto W8
	}
	if mB == 0 {
		aKt = aKs
		goto jL
	}
	bWm = *(*int32)(unsafe.Add(a, uint32(n)+2240))
	Rh = int32(*(*uint8)(unsafe.Add(a, uint32(bWm+mB-1))))
	if 127 <= uint32(Rh) {
		aKt = Rh
		goto jL
	}
	beW = *(*int64)(unsafe.Add(a, uint32(n - -64 + Rh<<3)))
	if uint64(beW) <= uint64(ac4) {
		goto W9
	}
	bWn = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2308)) = uint8(bWn)
	vQ = mB
	B0 = beW
dP:
	bWo = *(*int32)(unsafe.Add(a, uint32(n)+2240))
	*(*uint8)(unsafe.Add(a, uint32(bWo+vQ))) = uint8(hc)
	bWp = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	*(*int32)(unsafe.Add(a, uint32(n)+2244)) = bWp + 1
	if 127 <= uint32(hc) {
		goto Xa
	}
	*(*int64)(unsafe.Add(a, uint32(n+hc<<3)+64)) = B0
	m.G0 = ea + 16
	bWq = *(*int32)(unsafe.Add(a, uint32(f)+3276))
	aKu = 1
	*(*int32)(unsafe.Add(a, uint32(f)+3276)) = bWq + aKu
	bWr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[94]))))
	if bWr == aKu {
		goto Xb
	}
Xc:
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	bWu = *(*int32)(unsafe.Add(a, uint32(cn)+856))
	*(*int32)(unsafe.Add(a, uint32(cn)+856)) = 4
	bWv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3271)))
	if bWv != 1 {
		goto jM
	}
	bWw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3236)))
	if bWw != 1 {
		goto jN
	}
	bWx = *(*int32)(unsafe.Add(a, uint32(f)+3256))
	if bWx != 15 {
		goto jN
	}
	bWy = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+41)))
	if bWy&1 == 0 {
		goto jM
	}
jN:
	bWz = *(*int32)(unsafe.Add(a, uint32(f)+2612))
	if bWz == 0 {
		goto c
	}
	bWA = *(*int32)(unsafe.Add(a, uint32(f)+2608))
	aKv = *(*int32)(unsafe.Add(a, uint32(bWA)))
	bWB = *(*int32)(unsafe.Add(a, uint32(aKv)+48))
	if bWB != 0 {
		goto dQ
	}
	bWC = *(*int32)(unsafe.Add(a, uint32(aKv)+64))
	if bWC != 0 {
		goto dQ
	}
	bWD = *(*int32)(unsafe.Add(a, uint32(f)+2624))
	if bWD != 0 {
		goto dQ
	}
	bWE = *(*int32)(unsafe.Add(a, uint32(f)+3540))
	bWF = *(*int32)(unsafe.Add(a, uint32(f)+3544))
	if bWE|bWF == 0 {
		goto aQ
	}
dQ:
	aKw = 25954296
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = aKw
	*(*int64)(unsafe.Add(a, uint32(Q)+20)) = 4294967296
	aKx = Q + 28
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aKx
	m.StepsLeft = b - 1
	aKy = Fn1044(m, aKw)
	a = m.M
	b = m.StepsLeft
	if aKy != 0 {
		zl = aKy
		goto az
	}
	bWG = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[95]))) = uint8(bWG)
	cyM = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[96]))) = cyM
	bWH = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97]))) = bWH
	bWI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[98]))))
	if 3 <= uint32(bWI) {
		goto b
	}
	Ri = aN + 16
	aKz = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+32)))
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[98]))) = uint8(aKz)
	switch aKz {
	case 0:
		goto Xd
	case 1:
		goto Xe
	case 2:
		goto dR
	default:
		goto b
	}
WO:
	m.StepsLeft = b - 1
	Fn10874(m, mz, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	m.G0 = my + 16
	goto W6
WK:
	hc = 127
	goto dO
WL:
	bV7 = *(*int32)(unsafe.Add(a, uint32(n)+2240))
	bV8 = int32(*(*uint8)(unsafe.Add(a, uint32(bV7+aKl-1))))
	aKm = bV8
	goto WM
WP:
	m.StepsLeft = b - 1
	Fn10874(m, mA, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Xa:
	m.StepsLeft = b - 1
	Fn10874(m, hc, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jL:
	m.StepsLeft = b - 1
	Fn10874(m, aKt, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W7:
	m.StepsLeft = b - 1
	bWh = Fn914(m, 25349928, ea)
	a = m.M
	b = m.StepsLeft
	cyI = int64(*(*int32)(unsafe.Add(a, uint32(ea)+8)))
	cyJ = *(*int64)(unsafe.Add(a, uint32(ea)))
	bWi = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	vQ = bWi
	B0 = cyI + cyJ*1000000000
	goto dP
W8:
	vQ = mB
	B0 = ac4
	goto dP
W9:
	vQ = mB
	B0 = ac4
	goto dP
Xb:
	bWs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3248)))
	if bWs == 0 {
		goto e
	}
	bWt = *(*int32)(unsafe.Add(a, uint32(f)+3244))
	m.StepsLeft = b - 1
	Fn3484(m, f, bWt, 11, 8)
	a = m.M
	b = m.StepsLeft
	goto Xc
jO:
	Zs = aML
	goto bJ
jP:
	bYS = *(*int32)(unsafe.Add(a, uint32(cn)+848))
	if bYS == 0 {
		goto jQ
	}
	aMb = 0
	mO = cn + 844
	aMc = *(*int32)(unsafe.Add(a, uint32(mO)+4))
	if aMc == aMb {
		goto jR
	}
	v4 = aMc
	RQ = 4
	v5 = aMb
Xf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bYT = *(*int32)(unsafe.Add(a, uint32(mO)))
	RR = bYT + RQ
	RS = *(*int32)(unsafe.Add(a, uint32(RR-4)))
	aMd = *(*int32)(unsafe.Add(a, uint32(RS)+20))
	if aMd&2147483647 != 1 {
		goto Xg
	}
	v6 = v4
Xh:
	aMf = v5 + 1
	if uint32(aMf) < uint32(v6) {
		v4 = v6
		RQ = RQ + 12
		v5 = aMf
		goto Xf
	}
	if v6 == 0 {
		goto jR
	}
	aMg = 0
	aMh = aMg
	RT = aMg
Xi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bYW = *(*int32)(unsafe.Add(a, uint32(mO)))
	hf = *(*int32)(unsafe.Add(a, uint32(bYW+RT)))
	RU = *(*int32)(unsafe.Add(a, uint32(hf)+20))
	if RU < 0 {
		goto Xj
	}
	aMi = 1
	*(*int32)(unsafe.Add(a, uint32(hf)+20)) = (RU - aMi) & 2147483647
	if RU == aMi {
		goto Xk
	}
	aMj = aMh + 1
	bYX = *(*int32)(unsafe.Add(a, uint32(mO)+4))
	if uint32(aMj) < uint32(bYX) {
		aMh = aMj
		RT = RT + 12
		goto Xi
	}
jR:
	*(*int32)(unsafe.Add(a, uint32(cn)+848)) = 0
	aMu = *(*int32)(unsafe.Add(a, uint32(cn)+844))
	if aMu == 12 {
		goto jQ
	}
	m.StepsLeft = b - 1
	Fn1062(m, aMu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cn)+852)) = 0
	*(*int32)(unsafe.Add(a, uint32(cn)+844)) = 12
jQ:
	*(*int32)(unsafe.Add(a, uint32(cn)+856)) = bWu
	aMv = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if aMv != 0 {
		goto Xl
	}
	aMw = 127
Xm:
	hg = aMw & 255
	bY5 = m.G0
	mP = bY5 - 16
	m.G0 = mP
	m.StepsLeft = b - 1
	bY6 = Fn914(m, 25349928, mP)
	a = m.M
	b = m.StepsLeft
	if uint32(hg) < 127 {
		goto Xn
	}
	m.StepsLeft = b - 1
	Fn10874(m, hg, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jS:
	aMa = 0
	goto jP
aQ:
	bX3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3616)))
	if bX3 == 1 {
		goto Xo
	}
Xp:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = cn + 840
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	aLA = *(*int32)(unsafe.Add(a, uint32(f)+3556))
	bYc = *(*int32)(unsafe.Add(a, uint32(aLA)))
	bYd = *(*int32)(unsafe.Add(a, uint32(bYc)+8))
	m.StepsLeft = b - 1
	bYe = m.T0[bYd].(func(*base.Module, int32, int32) int32)(m, aLA, Q)
	a = m.M
	b = m.StepsLeft
	bYf = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))), uint32(bYf))
	aLB = 25954296
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = aLB
	aLC = Q + 28
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aLC
	*(*int64)(unsafe.Add(a, uint32(Q)+20)) = 4294967296
	m.StepsLeft = b - 1
	aLD = Fn1044(m, aLB)
	a = m.M
	b = m.StepsLeft
	if aLD != 0 {
		zl = aLD
		goto az
	}
	bYg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	if bYg != 0 {
		goto Xq
	}
Xr:
	db = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	RE = 0
	v0 = *(*int32)(unsafe.Add(a, uint32(db)))
	aLL = v0 & 128
	bYz = *(*int32)(unsafe.Add(a, uint32(db)+8))
	aLM = v0 & 15
	if aLM == RE {
		RG = RE
		RH = RE
		goto dS
	}
	aLN = m.G1
	v1 = aLN + 52
	bYA = *(*int32)(unsafe.Add(a, uint32(v1)+20))
	aLO = *(*int32)(unsafe.Add(a, uint32(db)+4))
	if bYA != aLO&1073741823 {
		RL = 63
		goto dT
	}
	if v0&3 != 1 {
		goto jT
	}
	aLP = *(*int32)(unsafe.Add(a, uint32(db)+20))
	if aLP == 0 {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(db)+20)) = aLP - 1
	RM = 0
Xs:
	if RM != 0 {
		aML = RM
		goto jO
	}
	bYD = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if bYD != 0 {
		goto Xt
	}
Xu:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = 0
	aLV = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if aLC != aLV {
		goto Xv
	}
Xw:
	aLW = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))), uint32(aLW))
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = uint8(aLW)
	aLX = 1
	bYJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3616)))
	if bYJ == aLX {
		goto Xx
	}
Xy:
	if bYe == 1 {
		aMa = aLX
		goto jP
	}
	goto jS
jM:
	Rs = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if Rs == 0 {
		goto dU
	}
	bWW = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	bWX = int32(*(*uint8)(unsafe.Add(a, uint32(bWW+Rs-1))))
	if bWX != 0 {
		goto dU
	}
	aKL = Rs
Xz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bWY = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	bWZ = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	bW0 = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	aKM = 1
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(bW0+aKL-aKM))))
	*(*uint8)(unsafe.Add(a, uint32(bWY+bWZ))) = uint8(fA)
	bW1 = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	*(*int32)(unsafe.Add(a, uint32(f)+2404)) = bW1 + aKM
	bW2 = m.G0
	mC = bW2 - 16
	m.G0 = mC
	m.StepsLeft = b - 1
	bW3 = Fn914(m, 25349928, mC)
	a = m.M
	b = m.StepsLeft
	if uint32(fA) < 127 {
		goto XA
	}
	m.StepsLeft = b - 1
	Fn10874(m, fA, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	bWJ = *(*int32)(unsafe.Add(a, uint32(aN)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = bWJ
	vR = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))), uint32(vR))
	bWK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	bWL = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bWK)+uint32(_consts[100]))), base.Ui32(int32(1))))
	m.StepsLeft = b - 1
	Fn3513(m, f+4680, Q+16)
	a = m.M
	b = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	vS = *(*int32)(unsafe.Add(a, uint32(da)))
	aKA = vS & 128
	bWM = *(*int32)(unsafe.Add(a, uint32(da)+8))
	aKB = vS & 15
	if aKB == vR {
		Rk = vR
		Rl = vR
		goto dV
	}
	aKC = m.G1
	vT = aKC + 52
	bWN = *(*int32)(unsafe.Add(a, uint32(vT)+20))
	aKD = *(*int32)(unsafe.Add(a, uint32(da)+4))
	if bWN != aKD&1073741823 {
		Rp = 63
		goto dW
	}
	if vS&3 != 1 {
		goto jU
	}
	aKE = *(*int32)(unsafe.Add(a, uint32(da)+20))
	if aKE == 0 {
		goto jU
	}
	*(*int32)(unsafe.Add(a, uint32(da)+20)) = aKE - 1
	Rq = 0
XB:
	if Rq != 0 {
		aML = Rq
		goto jO
	}
	bWQ = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if bWQ != 0 {
		goto XC
	}
XD:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = 0
	aKK = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if aKK == aKx {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn1062(m, aKK)
	a = m.M
	b = m.StepsLeft
	goto aQ
Xd:
	cyO = *(*int64)(unsafe.Add(a, uint32(Ri)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[101]))) = cyO
	cyP = *(*int64)(unsafe.Add(a, uint32(Ri)))
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[102]))) = cyP
	goto dR
Xe:
	cyN = *(*int64)(unsafe.Add(a, uint32(Ri)))
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[102]))) = cyN
	goto dR
dW:
	Rq = Rp
	goto XB
dV:
	Rm = da + 4
XE:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rn = *(*int32)(unsafe.Add(a, uint32(Rm)))
	bWO = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(Rm))), base.Ui32(Rn), base.Ui32(Rk)))
	if Rn != bWO {
		goto XE
	}
	Ro = 0
	if base.B2i32(aKB == Ro)|base.B2i32(aKA == Ro) == Ro {
		goto XF
	}
XG:
	vU = 0
	if base.B2i32(bWM == vU)&base.B2i32(vU <= Rn) != 0 {
		Rp = vU
		goto dW
	}
	bWP = base.AtomicNotify(m, Rm, int32(0), int32(1))
	Rp = vU
	goto dW
jU:
	if aKA != 0 {
		goto XH
	}
XI:
	aKF = aKD << 1 & (vS << 29) >> 31 & 2147483647
	aKG = *(*int32)(unsafe.Add(a, uint32(da)+12))
	Rj = *(*int32)(unsafe.Add(a, uint32(da)+16))
	*(*int32)(unsafe.Add(a, uint32(aKG))) = Rj
	if Rj == aKC+124 {
		Rk = aKF
		Rl = vT
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(Rj-4))) = aKG
	Rk = aKF
	Rl = vT
	goto dV
XH:
	*(*int32)(unsafe.Add(a, uint32(vT)+80)) = da + 16
	goto XI
XF:
	*(*int32)(unsafe.Add(a, uint32(Rl)+80)) = 0
	goto XG
XC:
	aKH = 0
	Rr = aKH
	aKI = aKH
XJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bWR = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	bWS = *(*int32)(unsafe.Add(a, uint32(bWR+Rr)))
	bWT = *(*int32)(unsafe.Add(a, _consts[12]))
	bWU = *(*int32)(unsafe.Add(a, uint32(bWT)+324))
	m.StepsLeft = b - 1
	m.T0[bWU].(func(*base.Module, int32))(m, bWS)
	a = m.M
	b = m.StepsLeft
	aKJ = aKI + 1
	bWV = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if uint32(aKJ) < uint32(bWV) {
		Rr = Rr + 4
		aKI = aKJ
		goto XJ
	}
	goto XD
dU:
	bXa = m.G0
	mD = bXa - 16
	m.G0 = mD
	switch int32(-36) {
	case 0:
		goto XK
	case 1:
		hd = 128
		goto dX
	default:
	}
	aKW = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	if aKW != 0 {
		goto XL
	}
	aKX = 127
XM:
	bXd = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	mE = bXd
XN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(mE) {
		goto XO
	}
	aKY = mE << 4
	bXe = int32(*(*uint8)(unsafe.Add(a, uint32(aKY)+uint32(_consts[61]))))
	if bXe == aKX {
		hd = mE
		goto dX
	}
	aKZ = int32(*(*uint8)(unsafe.Add(a, uint32(aKY)+uint32(_consts[62]))))
	if aKZ != 127 {
		mE = aKZ
		goto XN
	}
	m.StepsLeft = b - 1
	bXf = Fn3719(m, 30)
	a = m.M
	b = m.StepsLeft
	aK0 = 66
	aK1 = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	if aK1 == 0 {
		Rt = aK0
		goto jV
	}
	bXg = *(*int32)(unsafe.Add(a, uint32(n)+2240))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(bXg+aK1-1))))
	if base.B2i32(mF == 0)|base.B2i32(mF == 127) != 0 {
		Rt = aK0
		goto jV
	}
	if 127 <= uint32(mF) {
		goto XP
	}
	bXh = int32(*(*uint8)(unsafe.Add(a, uint32(mF<<4)+uint32(_consts[63]))))
	Rt = bXh
jV:
	m.StepsLeft = b - 1
	bXi = Fn3719(m, Rt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(mD)+4)) = bXi
	*(*int32)(unsafe.Add(a, uint32(mD))) = bXf
	m.StepsLeft = b - 1
	bXj = Fn10873(m, 8451942, mD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bXj
	base.Wasm_trap_unreachable()
	for {
	}
XQ:
	bW6 = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	bW7 = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	bW8 = 128
	*(*uint8)(unsafe.Add(a, uint32(bW6+bW7))) = uint8(bW8)
	bW9 = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	*(*int32)(unsafe.Add(a, uint32(f)+2404)) = bW9 + 1
	goto dU
XR:
	aKV = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if aKV != 0 {
		aKL = aKV
		goto Xz
	}
	goto XQ
XS:
	aKU = 0
	m.StepsLeft = b - 1
	Fn10874(m, aKU, aKU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
XT:
	aKT = 0
	m.StepsLeft = b - 1
	Fn10874(m, aKT, aKT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
XA:
	cyQ = int64(*(*int32)(unsafe.Add(a, uint32(mC)+8)))
	cyR = *(*int64)(unsafe.Add(a, uint32(mC)))
	beX = cyQ + cyR*1000000000
	aKN = n - -64 + fA<<3
	ac5 = *(*int64)(unsafe.Add(a, uint32(aKN)))
	if uint64(beX) < uint64(ac5) {
		goto XU
	}
	B1 = beX
XV:
	if fA != 0 {
		goto XW
	}
	*(*int64)(unsafe.Add(a, uint32(n)+1088)) = B1
	aKP = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	if aKP == 0 {
		goto XS
	}
	*(*int32)(unsafe.Add(a, uint32(n)+2244)) = aKP - 1
	cyS = *(*int64)(unsafe.Add(a, uint32(n)+64))
	ac6 = cyS
XX:
	beY = 9223372036854775807
	B2 = B1 - ac6
	if uint64(beY) <= uint64(B2) {
		goto XY
	}
	beZ = B2
XZ:
	if 0 < B2 {
		goto X0
	}
	be0 = B2
X1:
	if uint64(ac6) < uint64(B1) {
		goto X2
	}
	ac7 = be0
X3:
	aKQ = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if aKQ != 0 {
		goto X4
	}
X5:
	*(*int64)(unsafe.Add(a, uint32(aKN))) = 0
	aKS = n + fA<<3
	cyU = *(*int64)(unsafe.Add(a, uint32(aKS)+1104))
	*(*int64)(unsafe.Add(a, uint32(aKS)+1104)) = cyU + ac7
	m.G0 = mC + 16
	goto XR
XU:
	bW4 = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2308)) = uint8(bW4)
	B1 = ac5
	goto XV
XW:
	aKO = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	if aKO == 0 {
		goto XT
	}
	*(*int32)(unsafe.Add(a, uint32(n)+2244)) = aKO - 1
	ac6 = ac5
	goto XX
XY:
	beZ = beY
	goto XZ
X0:
	be0 = int64(-9223372036854775807 - 1)
	goto X1
X2:
	ac7 = beZ
	goto X3
X4:
	bW5 = *(*int32)(unsafe.Add(a, uint32(n)+48))
	aKR = bW5 + aKQ*2176 + fA<<3 - 2072
	cyT = *(*int64)(unsafe.Add(a, uint32(aKR)))
	*(*int64)(unsafe.Add(a, uint32(aKR))) = cyT + ac7
	goto X5
X6:
	bXk = m.G0
	eb = bXk - 16
	m.G0 = eb
	aK2 = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	if aK2 == 0 {
		goto X7
	}
	bXn = *(*int32)(unsafe.Add(a, uint32(n)+2240))
	bXo = int32(*(*uint8)(unsafe.Add(a, uint32(bXn+aK2-1))))
	m.StepsLeft = b - 1
	bXp = Fn914(m, 25349928, eb)
	a = m.M
	b = m.StepsLeft
	cyX = int64(*(*int32)(unsafe.Add(a, uint32(eb)+8)))
	cyY = *(*int64)(unsafe.Add(a, uint32(eb)))
	ac8 = cyX + cyY*1000000000
	aK3 = 127
	mG = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	if bXo == aK3 {
		goto X8
	}
	if mG == 0 {
		aK4 = aK3
		goto jW
	}
	bXq = *(*int32)(unsafe.Add(a, uint32(n)+2240))
	Ru = int32(*(*uint8)(unsafe.Add(a, uint32(bXq+mG-1))))
	if 127 <= uint32(Ru) {
		aK4 = Ru
		goto jW
	}
	be1 = *(*int64)(unsafe.Add(a, uint32(n - -64 + Ru<<3)))
	if uint64(be1) <= uint64(ac8) {
		goto X9
	}
	bXr = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2308)) = uint8(bXr)
	vV = mG
	B3 = be1
dY:
	bXs = *(*int32)(unsafe.Add(a, uint32(n)+2240))
	*(*uint8)(unsafe.Add(a, uint32(bXs+vV))) = uint8(hd)
	bXt = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	*(*int32)(unsafe.Add(a, uint32(n)+2244)) = bXt + 1
	if 127 <= uint32(hd) {
		goto Ya
	}
	*(*int64)(unsafe.Add(a, uint32(n+hd<<3)+64)) = B3
	m.G0 = eb + 16
	bXu = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = bXu
	cyZ = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = cyZ
	aK5 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+32)))
	*(*uint8)(unsafe.Add(a, uint32(Q)+48)) = uint8(aK5)
	Rv = aN + 16
	switch aK5 {
	case 0:
		goto Yb
	case 1:
		goto Yc
	case 2:
		goto dZ
	default:
		goto b
	}
XO:
	m.StepsLeft = b - 1
	Fn10874(m, mE, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	m.G0 = mD + 16
	goto X6
XK:
	hd = 127
	goto dX
XL:
	bXb = *(*int32)(unsafe.Add(a, uint32(n)+2240))
	bXc = int32(*(*uint8)(unsafe.Add(a, uint32(bXb+aKW-1))))
	aKX = bXc
	goto XM
XP:
	m.StepsLeft = b - 1
	Fn10874(m, mF, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Ya:
	m.StepsLeft = b - 1
	Fn10874(m, hd, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jW:
	m.StepsLeft = b - 1
	Fn10874(m, aK4, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X7:
	m.StepsLeft = b - 1
	bXl = Fn914(m, 25349928, eb)
	a = m.M
	b = m.StepsLeft
	cyV = int64(*(*int32)(unsafe.Add(a, uint32(eb)+8)))
	cyW = *(*int64)(unsafe.Add(a, uint32(eb)))
	bXm = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	vV = bXm
	B3 = cyV + cyW*1000000000
	goto dY
X8:
	vV = mG
	B3 = ac8
	goto dY
X9:
	vV = mG
	B3 = ac8
	goto dY
dZ:
	vW = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+96)) = uint8(vW)
	Rw = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+72)) = Rw
	be2 = 0
	*(*int64)(unsafe.Add(a, uint32(Q)+64)) = be2
	*(*int32)(unsafe.Add(a, uint32(Q)+104)) = Rw
	*(*int64)(unsafe.Add(a, uint32(Q)+80)) = be2
	bXv = *(*int32)(unsafe.Add(a, uint32(aN)+40))
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = bXv
	bXw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3239)))
	m.StepsLeft = b - 1
	bXx = Fn3501(m, f, Q+16, bXw)
	a = m.M
	b = m.StepsLeft
	bXy = *(*int32)(unsafe.Add(a, uint32(f)+2612))
	if bXy == Rw {
		goto c
	}
	if bXx == 0 {
		vX = vW
		goto d0
	}
	bXz = *(*int32)(unsafe.Add(a, uint32(f)+2608))
	aK7 = *(*int32)(unsafe.Add(a, uint32(bXz)))
	bXA = *(*int32)(unsafe.Add(a, uint32(aK7)+48))
	if bXA != 0 {
		vX = vW
		goto d0
	}
	bXB = *(*int32)(unsafe.Add(a, uint32(aK7)+64))
	if bXB != 0 {
		vX = vW
		goto d0
	}
	bXC = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+41)))
	bXD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3236)))
	bXE = *(*int32)(unsafe.Add(a, uint32(f)+3256))
	vX = base.B2i32(bXC == 0) & (bXD & base.B2i32(bXE == 15))
d0:
	bXF = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+96)))
	if 3 <= uint32(bXF) {
		goto b
	}
	bXG = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+48)))
	if 3 <= uint32(bXG) {
		goto b
	}
	aK8 = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if aK8 != 0 {
		goto Yd
	}
	aK9 = 127
Ye:
	he = aK9 & 255
	bXJ = m.G0
	mH = bXJ - 16
	m.G0 = mH
	m.StepsLeft = b - 1
	bXK = Fn914(m, 25349928, mH)
	a = m.M
	b = m.StepsLeft
	if uint32(he) < 127 {
		goto Yf
	}
	m.StepsLeft = b - 1
	Fn10874(m, he, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Yb:
	aK6 = Q + 32
	cy1 = *(*int64)(unsafe.Add(a, uint32(Rv)+8))
	*(*int64)(unsafe.Add(a, uint32(aK6)+8)) = cy1
	cy2 = *(*int64)(unsafe.Add(a, uint32(Rv)))
	*(*int64)(unsafe.Add(a, uint32(aK6))) = cy2
	goto dZ
Yc:
	cy0 = *(*int64)(unsafe.Add(a, uint32(Rv)))
	*(*int64)(unsafe.Add(a, uint32(Q)+32)) = cy0
	goto dZ
Yd:
	bXH = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	bXI = int32(*(*uint8)(unsafe.Add(a, uint32(bXH+aK8-1))))
	aK9 = bXI
	goto Ye
Yg:
	bXN = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if bXN != 0 {
		goto aR
	}
	aLi = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	if aLi == 0 {
		goto aR
	}
	bXO = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	bXP = int32(*(*uint8)(unsafe.Add(a, uint32(bXO+aLi-1))))
	if bXP != 128 {
		goto aR
	}
	bXQ = m.G0
	b1 = bXQ - 16
	m.G0 = b1
	aLj = *(*int32)(unsafe.Add(a, uint32(n)+2260))
	if aLj != 0 {
		goto Yh
	}
	aLm = 0
	m.StepsLeft = b - 1
	Fn10874(m, aLm, aLm)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Yi:
	aLh = 0
	m.StepsLeft = b - 1
	Fn10874(m, aLh, aLh)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Yj:
	aLg = 0
	m.StepsLeft = b - 1
	Fn10874(m, aLg, aLg)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Yf:
	cy3 = int64(*(*int32)(unsafe.Add(a, uint32(mH)+8)))
	cy4 = *(*int64)(unsafe.Add(a, uint32(mH)))
	be3 = cy3 + cy4*1000000000
	aLa = n - -64 + he<<3
	ac9 = *(*int64)(unsafe.Add(a, uint32(aLa)))
	if uint64(be3) < uint64(ac9) {
		goto Yk
	}
	B4 = be3
Yl:
	if he != 0 {
		goto Ym
	}
	*(*int64)(unsafe.Add(a, uint32(n)+1088)) = B4
	aLc = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	if aLc == 0 {
		goto Yi
	}
	*(*int32)(unsafe.Add(a, uint32(n)+2244)) = aLc - 1
	cy5 = *(*int64)(unsafe.Add(a, uint32(n)+64))
	ada = cy5
Yn:
	be4 = 9223372036854775807
	B5 = B4 - ada
	if uint64(be4) <= uint64(B5) {
		goto Yo
	}
	be5 = B5
Yp:
	if 0 < B5 {
		goto Yq
	}
	be6 = B5
Yr:
	if uint64(ada) < uint64(B4) {
		goto Ys
	}
	adb = be6
Yt:
	aLd = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if aLd != 0 {
		goto Yu
	}
Yv:
	*(*int64)(unsafe.Add(a, uint32(aLa))) = 0
	aLf = n + he<<3
	cy7 = *(*int64)(unsafe.Add(a, uint32(aLf)+1104))
	*(*int64)(unsafe.Add(a, uint32(aLf)+1104)) = cy7 + adb
	m.G0 = mH + 16
	goto Yg
Yk:
	bXL = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2308)) = uint8(bXL)
	B4 = ac9
	goto Yl
Ym:
	aLb = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	if aLb == 0 {
		goto Yj
	}
	*(*int32)(unsafe.Add(a, uint32(n)+2244)) = aLb - 1
	ada = ac9
	goto Yn
Yo:
	be5 = be4
	goto Yp
Yq:
	be6 = int64(-9223372036854775807 - 1)
	goto Yr
Ys:
	adb = be5
	goto Yt
Yu:
	bXM = *(*int32)(unsafe.Add(a, uint32(n)+48))
	aLe = bXM + aLd*2176 + he<<3 - 2072
	cy6 = *(*int64)(unsafe.Add(a, uint32(aLe)))
	*(*int64)(unsafe.Add(a, uint32(aLe))) = cy6 + adb
	goto Yv
aR:
	if vX != 0 {
		goto jS
	}
	goto aQ
jX:
	m.StepsLeft = b - 1
	Fn10874(m, aLn, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Yh:
	Rx = aLj - 1
	*(*int32)(unsafe.Add(a, uint32(n)+2260)) = Rx
	if Rx == 0 {
		goto jY
	}
	Ry = Rx
Yw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bXR = *(*int32)(unsafe.Add(a, uint32(n)+2256))
	Rz = int32(*(*uint8)(unsafe.Add(a, uint32(bXR+Ry-1))))
	if uint32((Rz-127)&255) < 2 {
		goto jY
	}
	*(*int32)(unsafe.Add(a, uint32(n)+2260)) = Ry - 1
	if Rz != 0 {
		goto Yx
	}
	be7 = *(*int64)(unsafe.Add(a, uint32(n)+1088))
	m.StepsLeft = b - 1
	bXS = Fn914(m, 25349928, b1)
	a = m.M
	b = m.StepsLeft
	cy8 = *(*int64)(unsafe.Add(a, uint32(n)+1096))
	be8 = 9223372036854775807
	cy9 = int64(*(*int32)(unsafe.Add(a, uint32(b1)+8)))
	cza = *(*int64)(unsafe.Add(a, uint32(b1)))
	be9 = cy9 + cza*1000000000
	B6 = be9 - be7
	if uint64(be8) <= uint64(B6) {
		goto Yy
	}
	bfa = B6
Yz:
	if 0 < B6 {
		goto YA
	}
	bfb = B6
YB:
	if uint64(be7) < uint64(be9) {
		goto YC
	}
	bfc = bfb
YD:
	*(*int64)(unsafe.Add(a, uint32(n)+1096)) = cy8 + bfc
	aLk = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	if aLk == 0 {
		goto YE
	}
	bXV = *(*int32)(unsafe.Add(a, uint32(n)+2240))
	bXW = int32(*(*uint8)(unsafe.Add(a, uint32(bXV+aLk-1))))
	m.StepsLeft = b - 1
	bXX = Fn914(m, 25349928, b1)
	a = m.M
	b = m.StepsLeft
	czd = int64(*(*int32)(unsafe.Add(a, uint32(b1)+8)))
	cze = *(*int64)(unsafe.Add(a, uint32(b1)))
	adc = czd + cze*1000000000
	mI = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	if bXW == 127 {
		goto YF
	}
	if mI == 0 {
		goto YG
	}
	bXY = *(*int32)(unsafe.Add(a, uint32(n)+2240))
	RA = int32(*(*uint8)(unsafe.Add(a, uint32(bXY+mI-1))))
	if 127 <= uint32(RA) {
		aLn = RA
		goto jX
	}
	bfd = *(*int64)(unsafe.Add(a, uint32(n - -64 + RA<<3)))
	if uint64(bfd) <= uint64(adc) {
		goto YH
	}
	bXZ = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2308)) = uint8(bXZ)
	vY = mI
	B7 = bfd
d1:
	bX0 = *(*int32)(unsafe.Add(a, uint32(n)+2240))
	bX1 = 0
	*(*uint8)(unsafe.Add(a, uint32(bX0+vY))) = uint8(bX1)
	*(*int64)(unsafe.Add(a, uint32(n)+64)) = B7
	bX2 = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	*(*int32)(unsafe.Add(a, uint32(n)+2244)) = bX2 + 1
YI:
	aLl = *(*int32)(unsafe.Add(a, uint32(n)+2260))
	if aLl != 0 {
		Ry = aLl
		goto Yw
	}
jY:
	m.G0 = b1 + 16
	goto aR
Yx:
	m.StepsLeft = b - 1
	Fn3730(m, n, Rz)
	a = m.M
	b = m.StepsLeft
	goto YI
Yy:
	bfa = be8
	goto Yz
YA:
	bfb = int64(-9223372036854775807 - 1)
	goto YB
YC:
	bfc = bfa
	goto YD
YE:
	m.StepsLeft = b - 1
	bXT = Fn914(m, 25349928, b1)
	a = m.M
	b = m.StepsLeft
	czb = int64(*(*int32)(unsafe.Add(a, uint32(b1)+8)))
	czc = *(*int64)(unsafe.Add(a, uint32(b1)))
	bXU = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	vY = bXU
	B7 = czb + czc*1000000000
	goto d1
YF:
	vY = mI
	B7 = adc
	goto d1
YG:
	aLn = 127
	goto jX
YH:
	vY = mI
	B7 = adc
	goto d1
Xo:
	bX4 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f)+3188)), base.Ui32(int32(1))))
	aLo = *(*int32)(unsafe.Add(a, uint32(f)+112))
	aLp = aLo << 2
	mJ = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if aLo == 0 {
		mK = mJ
		goto jZ
	}
	bX5 = *(*int32)(unsafe.Add(a, uint32(mJ)))
	bX6 = *(*int32)(unsafe.Add(a, uint32(bX5)+12))
	if bX6 != 0 {
		mK = mJ
		goto jZ
	}
	aLq = mJ
	RB = aLp - 4
YJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if RB == 0 {
		goto d2
	}
	aLr = 4
	RC = aLq + aLr
	bX7 = *(*int32)(unsafe.Add(a, uint32(RC)))
	bX8 = *(*int32)(unsafe.Add(a, uint32(bX7)+12))
	if bX8 == 0 {
		aLq = RC
		RB = RB - aLr
		goto YJ
	}
	mK = RC
jZ:
	aLs = aLp + mJ
	if mK == aLs {
		goto d2
	}
	aLt = *(*int32)(unsafe.Add(a, uint32(mK)))
	bX9 = *(*int32)(unsafe.Add(a, uint32(aLt)+12))
	aLu = mK
	aLv = aLt
	aLw = bX9
YK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if int32(1)<<(uint(aLw)%32)&12 != 0 {
		goto YL
	}
YM:
	vZ = aLu + 4
YN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if vZ == aLs {
		goto d2
	}
	aLx = *(*int32)(unsafe.Add(a, uint32(vZ)))
	aLy = vZ + 4
	aLz = *(*int32)(unsafe.Add(a, uint32(aLx)+12))
	if aLz == 0 {
		vZ = aLy
		goto YN
	}
	aLu = aLy - 4
	aLv = aLx
	aLw = aLz
	goto YK
d2:
	bYb = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f)+3188)), base.Ui32(int32(1))))
	goto Xp
YL:
	bYa = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aLv)+8)), uint32(bYa))
	goto YM
Xq:
	bYh = m.G0
	fB = bYh - 32
	m.G0 = fB
	mL = f + 144
	RD = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if RD == 0 {
		goto j0
	}
	bYi = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	bYj = int32(*(*uint8)(unsafe.Add(a, uint32(bYi+RD-1))))
	if bYj != 0 {
		goto j0
	}
	aLE = RD
YO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bYk = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	bYl = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	bYm = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	aLF = 1
	aLG = int32(*(*uint8)(unsafe.Add(a, uint32(bYm+aLE-aLF))))
	*(*uint8)(unsafe.Add(a, uint32(bYk+bYl))) = uint8(aLG)
	bYn = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	*(*int32)(unsafe.Add(a, uint32(f)+2404)) = bYn + aLF
	m.StepsLeft = b - 1
	Fn3729(m, mL, aLG)
	a = m.M
	b = m.StepsLeft
	aLH = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if aLH != 0 {
		aLE = aLH
		goto YO
	}
	bYo = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	bYp = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	bYq = 128
	*(*uint8)(unsafe.Add(a, uint32(bYo+bYp))) = uint8(bYq)
	bYr = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	*(*int32)(unsafe.Add(a, uint32(f)+2404)) = bYr + 1
j0:
	m.StepsLeft = b - 1
	bYs = Fn3718(m, mL, 19)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3730(m, mL, bYs)
	a = m.M
	b = m.StepsLeft
	B8 = 0
	*(*int64)(unsafe.Add(a, uint32(fB)+24)) = B8
	*(*int64)(unsafe.Add(a, uint32(fB)+16)) = B8
	*(*int64)(unsafe.Add(a, uint32(fB))) = B8
	*(*int64)(unsafe.Add(a, uint32(fB)+8)) = B8
	m.StepsLeft = b - 1
	bYt = Fn3478(m, f+4680, Q+16, fB)
	a = m.M
	b = m.StepsLeft
	aLI = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if aLI != 0 {
		goto YP
	}
	aLJ = 127
YQ:
	m.StepsLeft = b - 1
	Fn3729(m, mL, aLJ&255)
	a = m.M
	b = m.StepsLeft
	bYw = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if bYw != 0 {
		goto d3
	}
	aLK = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	if aLK == 0 {
		goto d3
	}
	bYx = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	bYy = int32(*(*uint8)(unsafe.Add(a, uint32(bYx+aLK-1))))
	if bYy != 128 {
		goto d3
	}
	m.StepsLeft = b - 1
	Fn3731(m, mL)
	a = m.M
	b = m.StepsLeft
d3:
	m.G0 = fB + 32
	*(*int32)(unsafe.Add(a, uint32(f)+3612)) = 1
	goto Xr
YP:
	bYu = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	bYv = int32(*(*uint8)(unsafe.Add(a, uint32(bYu+aLI-1))))
	aLJ = bYv
	goto YQ
dT:
	RM = RL
	goto Xs
dS:
	RI = db + 4
YR:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RJ = *(*int32)(unsafe.Add(a, uint32(RI)))
	bYB = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(RI))), base.Ui32(RJ), base.Ui32(RG)))
	if RJ != bYB {
		goto YR
	}
	RK = 0
	if base.B2i32(aLM == RK)|base.B2i32(aLL == RK) == RK {
		goto YS
	}
YT:
	v2 = 0
	if base.B2i32(bYz == v2)&base.B2i32(v2 <= RJ) != 0 {
		RL = v2
		goto dT
	}
	bYC = base.AtomicNotify(m, RI, int32(0), int32(1))
	RL = v2
	goto dT
jT:
	if aLL != 0 {
		goto YU
	}
YV:
	aLQ = aLO << 1 & (v0 << 29) >> 31 & 2147483647
	aLR = *(*int32)(unsafe.Add(a, uint32(db)+12))
	RF = *(*int32)(unsafe.Add(a, uint32(db)+16))
	*(*int32)(unsafe.Add(a, uint32(aLR))) = RF
	if RF == aLN+124 {
		RG = aLQ
		RH = v1
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(RF-4))) = aLR
	RG = aLQ
	RH = v1
	goto dS
YU:
	*(*int32)(unsafe.Add(a, uint32(v1)+80)) = db + 16
	goto YV
YS:
	*(*int32)(unsafe.Add(a, uint32(RH)+80)) = 0
	goto YT
Xt:
	aLS = 0
	RN = aLS
	aLT = aLS
YW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bYE = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	bYF = *(*int32)(unsafe.Add(a, uint32(bYE+RN)))
	bYG = *(*int32)(unsafe.Add(a, _consts[12]))
	bYH = *(*int32)(unsafe.Add(a, uint32(bYG)+324))
	m.StepsLeft = b - 1
	m.T0[bYH].(func(*base.Module, int32))(m, bYF)
	a = m.M
	b = m.StepsLeft
	aLU = aLT + 1
	bYI = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if uint32(aLU) < uint32(bYI) {
		RN = RN + 4
		aLT = aLU
		goto YW
	}
	goto Xu
Xv:
	m.StepsLeft = b - 1
	Fn1062(m, aLV)
	a = m.M
	b = m.StepsLeft
	goto Xw
Xx:
	bYK = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f)+3188)), base.Ui32(int32(1))))
	aLY = *(*int32)(unsafe.Add(a, uint32(f)+112))
	aLZ = aLY << 2
	mM = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if aLY == 0 {
		mN = mM
		goto j1
	}
	bYL = *(*int32)(unsafe.Add(a, uint32(mM)))
	bYM = *(*int32)(unsafe.Add(a, uint32(bYL)+12))
	if bYM != 0 {
		mN = mM
		goto j1
	}
	aL0 = mM
	RO = aLZ - 4
YX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if RO == 0 {
		goto d4
	}
	aL1 = 4
	RP = aL0 + aL1
	bYN = *(*int32)(unsafe.Add(a, uint32(RP)))
	bYO = *(*int32)(unsafe.Add(a, uint32(bYN)+12))
	if bYO == 0 {
		aL0 = RP
		RO = RO - aL1
		goto YX
	}
	mN = RP
j1:
	aL2 = aLZ + mM
	if mN == aL2 {
		goto d4
	}
	aL3 = *(*int32)(unsafe.Add(a, uint32(mN)))
	bYP = *(*int32)(unsafe.Add(a, uint32(aL3)+12))
	aL4 = mN
	aL5 = aL3
	aL6 = bYP
YY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if int32(1)<<(uint(aL6)%32)&12 != 0 {
		goto YZ
	}
Y0:
	v3 = aL4 + 4
Y1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v3 == aL2 {
		goto d4
	}
	aL7 = *(*int32)(unsafe.Add(a, uint32(v3)))
	aL8 = v3 + 4
	aL9 = *(*int32)(unsafe.Add(a, uint32(aL7)+12))
	if aL9 == 0 {
		v3 = aL8
		goto Y1
	}
	aL4 = aL8 - 4
	aL5 = aL7
	aL6 = aL9
	goto YY
d4:
	bYR = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f)+3188)), base.Ui32(int32(1))))
	goto Xy
YZ:
	bYQ = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aL5)+8)), uint32(bYQ))
	goto Y0
Xk:
	aMs = *(*int32)(unsafe.Add(a, uint32(hf)+12))
	bY2 = *(*int32)(unsafe.Add(a, uint32(hf)+16))
	aMt = *(*int32)(unsafe.Add(a, _consts[103]))
	if base.B2i32(uint32(aMt) <= uint32(aMs))&base.B2i32(uint32(aMs+bY2) <= uint32(aMt+146800640)) == 0 {
		goto Y2
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8611925
	base.Wasm_trap_unreachable()
	for {
	}
Xj:
	RX = *(*int32)(unsafe.Add(a, uint32(hf)+12))
	bY1 = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	aMo = 0
	aMp = *(*int32)(unsafe.Add(a, _consts[104]))
	aMq = aMo - aMp
	RY = aMq & RX
	aMr = *(*int32)(unsafe.Add(a, _consts[103]))
	if base.B2i32(uint32(aMr) <= uint32(RY))&base.B2i32(uint32((RX+(bY1-RX)+aMp+(RY^-1))&aMq+RY) <= uint32(aMr+146800640)) == aMo {
		goto Y3
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8611950
	base.Wasm_trap_unreachable()
	for {
	}
Y4:
	bYZ = m.G0
	v7 = bYZ - 16
	m.G0 = v7
	*(*int32)(unsafe.Add(a, uint32(v7)+4)) = v4
	*(*int32)(unsafe.Add(a, uint32(v7))) = v5
	m.StepsLeft = b - 1
	bY0 = Fn10873(m, 8584077, v7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bY0
	base.Wasm_trap_unreachable()
	for {
	}
Y5:
	RV = *(*int32)(unsafe.Add(a, uint32(RS)+12))
	bYY = *(*int32)(unsafe.Add(a, uint32(RS)+4))
	aMk = 0
	aMl = *(*int32)(unsafe.Add(a, _consts[104]))
	aMm = aMk - aMl
	RW = aMm & RV
	aMn = *(*int32)(unsafe.Add(a, _consts[103]))
	if base.B2i32(uint32(aMn) <= uint32(RW))&base.B2i32(uint32((RV+(bYY-RV)+aMl+(RW^-1))&aMm+RW) <= uint32(aMn+146800640)) == aMk {
		goto Y6
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8611950
	base.Wasm_trap_unreachable()
	for {
	}
Xg:
	if 0 <= aMd {
		goto Y5
	}
	if uint32(v4) <= uint32(v5) {
		goto Y4
	}
	aMe = *(*int32)(unsafe.Add(a, uint32(RR+4)))
	if aMe != 0 {
		goto Y7
	}
Y8:
	bYV = *(*int32)(unsafe.Add(a, uint32(mO)+4))
	v6 = bYV
	goto Xh
Y7:
	bYU = *(*int32)(unsafe.Add(a, uint32(RR)))
	base.MemoryFill(m, bYU, int32(237), aMe)
	goto Y8
Y6:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587849
	base.Wasm_trap_unreachable()
	for {
	}
Y3:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587849
	base.Wasm_trap_unreachable()
	for {
	}
Y2:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587849
	base.Wasm_trap_unreachable()
	for {
	}
Xl:
	bY3 = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	bY4 = int32(*(*uint8)(unsafe.Add(a, uint32(bY3+aMv-1))))
	aMw = bY4
	goto Xm
Y9:
	bY9 = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if bY9 != 0 {
		goto aS
	}
	aMF = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	if aMF == 0 {
		goto aS
	}
	bZa = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	bZb = int32(*(*uint8)(unsafe.Add(a, uint32(bZa+aMF-1))))
	if bZb != 128 {
		goto aS
	}
	bZc = m.G0
	b2 = bZc - 16
	m.G0 = b2
	aMG = *(*int32)(unsafe.Add(a, uint32(n)+2260))
	if aMG != 0 {
		goto Za
	}
	aMJ = 0
	m.StepsLeft = b - 1
	Fn10874(m, aMJ, aMJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Zb:
	aME = 0
	m.StepsLeft = b - 1
	Fn10874(m, aME, aME)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Zc:
	aMD = 0
	m.StepsLeft = b - 1
	Fn10874(m, aMD, aMD)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Xn:
	czf = int64(*(*int32)(unsafe.Add(a, uint32(mP)+8)))
	czg = *(*int64)(unsafe.Add(a, uint32(mP)))
	bfe = czf + czg*1000000000
	aMx = n - -64 + hg<<3
	add = *(*int64)(unsafe.Add(a, uint32(aMx)))
	if uint64(bfe) < uint64(add) {
		goto Zd
	}
	B9 = bfe
Ze:
	if hg != 0 {
		goto Zf
	}
	*(*int64)(unsafe.Add(a, uint32(n)+1088)) = B9
	aMz = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	if aMz == 0 {
		goto Zb
	}
	*(*int32)(unsafe.Add(a, uint32(n)+2244)) = aMz - 1
	czh = *(*int64)(unsafe.Add(a, uint32(n)+64))
	ade = czh
Zg:
	bff = 9223372036854775807
	Ca = B9 - ade
	if uint64(bff) <= uint64(Ca) {
		goto Zh
	}
	bfg = Ca
Zi:
	if 0 < Ca {
		goto Zj
	}
	bfh = Ca
Zk:
	if uint64(ade) < uint64(B9) {
		goto Zl
	}
	adf = bfh
Zm:
	aMA = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if aMA != 0 {
		goto Zn
	}
Zo:
	*(*int64)(unsafe.Add(a, uint32(aMx))) = 0
	aMC = n + hg<<3
	czj = *(*int64)(unsafe.Add(a, uint32(aMC)+1104))
	*(*int64)(unsafe.Add(a, uint32(aMC)+1104)) = czj + adf
	m.G0 = mP + 16
	goto Y9
Zd:
	bY7 = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2308)) = uint8(bY7)
	B9 = add
	goto Ze
Zf:
	aMy = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	if aMy == 0 {
		goto Zc
	}
	*(*int32)(unsafe.Add(a, uint32(n)+2244)) = aMy - 1
	ade = add
	goto Zg
Zh:
	bfg = bff
	goto Zi
Zj:
	bfh = int64(-9223372036854775807 - 1)
	goto Zk
Zl:
	adf = bfg
	goto Zm
Zn:
	bY8 = *(*int32)(unsafe.Add(a, uint32(n)+48))
	aMB = bY8 + aMA*2176 + hg<<3 - 2072
	czi = *(*int64)(unsafe.Add(a, uint32(aMB)))
	*(*int64)(unsafe.Add(a, uint32(aMB))) = czi + adf
	goto Zo
aS:
	R3 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if R3 != 0 {
		goto Zp
	}
Zq:
	m.G0 = Q + 112
	goto WB
j2:
	m.StepsLeft = b - 1
	Fn10874(m, aMK, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Za:
	RZ = aMG - 1
	*(*int32)(unsafe.Add(a, uint32(n)+2260)) = RZ
	if RZ == 0 {
		goto j3
	}
	R0 = RZ
Zr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZd = *(*int32)(unsafe.Add(a, uint32(n)+2256))
	R1 = int32(*(*uint8)(unsafe.Add(a, uint32(bZd+R0-1))))
	if uint32((R1-127)&255) < 2 {
		goto j3
	}
	*(*int32)(unsafe.Add(a, uint32(n)+2260)) = R0 - 1
	if R1 != 0 {
		goto Zs
	}
	bfi = *(*int64)(unsafe.Add(a, uint32(n)+1088))
	m.StepsLeft = b - 1
	bZe = Fn914(m, 25349928, b2)
	a = m.M
	b = m.StepsLeft
	czk = *(*int64)(unsafe.Add(a, uint32(n)+1096))
	bfj = 9223372036854775807
	czl = int64(*(*int32)(unsafe.Add(a, uint32(b2)+8)))
	czm = *(*int64)(unsafe.Add(a, uint32(b2)))
	bfk = czl + czm*1000000000
	Cb = bfk - bfi
	if uint64(bfj) <= uint64(Cb) {
		goto Zt
	}
	bfl = Cb
Zu:
	if 0 < Cb {
		goto Zv
	}
	bfm = Cb
Zw:
	if uint64(bfi) < uint64(bfk) {
		goto Zx
	}
	bfn = bfm
Zy:
	*(*int64)(unsafe.Add(a, uint32(n)+1096)) = czk + bfn
	aMH = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	if aMH == 0 {
		goto Zz
	}
	bZh = *(*int32)(unsafe.Add(a, uint32(n)+2240))
	bZi = int32(*(*uint8)(unsafe.Add(a, uint32(bZh+aMH-1))))
	m.StepsLeft = b - 1
	bZj = Fn914(m, 25349928, b2)
	a = m.M
	b = m.StepsLeft
	czp = int64(*(*int32)(unsafe.Add(a, uint32(b2)+8)))
	czq = *(*int64)(unsafe.Add(a, uint32(b2)))
	adg = czp + czq*1000000000
	mQ = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	if bZi == 127 {
		goto ZA
	}
	if mQ == 0 {
		goto ZB
	}
	bZk = *(*int32)(unsafe.Add(a, uint32(n)+2240))
	R2 = int32(*(*uint8)(unsafe.Add(a, uint32(bZk+mQ-1))))
	if 127 <= uint32(R2) {
		aMK = R2
		goto j2
	}
	bfo = *(*int64)(unsafe.Add(a, uint32(n - -64 + R2<<3)))
	if uint64(bfo) <= uint64(adg) {
		goto ZC
	}
	bZl = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2308)) = uint8(bZl)
	v8 = mQ
	Cc = bfo
d5:
	bZm = *(*int32)(unsafe.Add(a, uint32(n)+2240))
	bZn = 0
	*(*uint8)(unsafe.Add(a, uint32(bZm+v8))) = uint8(bZn)
	*(*int64)(unsafe.Add(a, uint32(n)+64)) = Cc
	bZo = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	*(*int32)(unsafe.Add(a, uint32(n)+2244)) = bZo + 1
ZD:
	aMI = *(*int32)(unsafe.Add(a, uint32(n)+2260))
	if aMI != 0 {
		R0 = aMI
		goto Zr
	}
j3:
	m.G0 = b2 + 16
	goto aS
Zs:
	m.StepsLeft = b - 1
	Fn3730(m, n, R1)
	a = m.M
	b = m.StepsLeft
	goto ZD
Zt:
	bfl = bfj
	goto Zu
Zv:
	bfm = int64(-9223372036854775807 - 1)
	goto Zw
Zx:
	bfn = bfl
	goto Zy
Zz:
	m.StepsLeft = b - 1
	bZf = Fn914(m, 25349928, b2)
	a = m.M
	b = m.StepsLeft
	czn = int64(*(*int32)(unsafe.Add(a, uint32(b2)+8)))
	czo = *(*int64)(unsafe.Add(a, uint32(b2)))
	bZg = *(*int32)(unsafe.Add(a, uint32(n)+2244))
	v8 = bZg
	Cc = czn + czo*1000000000
	goto d5
ZA:
	v8 = mQ
	Cc = adg
	goto d5
ZB:
	aMK = 127
	goto j2
ZC:
	v8 = mQ
	Cc = adg
	goto d5
Zp:
	bZp = 8
	bZq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R3)+8))))
	bZr = bZq - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(R3)+8)), uint32(bZr))
	goto Zq
dM:
	bZI = m.G0
	mS = bZI - 16
	m.G0 = mS
	switch int32(-10) {
	case 0:
		goto ZE
	case 1:
		hh = 128
		goto d6
	default:
	}
	aMY = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aMY != 0 {
		goto ZF
	}
	aMZ = 127
ZG:
	bZL = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	mT = bZL
ZH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(mT) {
		goto ZI
	}
	aM0 = mT << 4
	bZM = int32(*(*uint8)(unsafe.Add(a, uint32(aM0)+uint32(_consts[61]))))
	if bZM == aMZ {
		hh = mT
		goto d6
	}
	aM1 = int32(*(*uint8)(unsafe.Add(a, uint32(aM0)+uint32(_consts[62]))))
	if aM1 != 127 {
		mT = aM1
		goto ZH
	}
	m.StepsLeft = b - 1
	bZN = Fn3719(m, 56)
	a = m.M
	b = m.StepsLeft
	aM2 = 66
	aM3 = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aM3 == 0 {
		R5 = aM2
		goto j4
	}
	bZO = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(bZO+aM3-1))))
	if base.B2i32(mU == 0)|base.B2i32(mU == 127) != 0 {
		R5 = aM2
		goto j4
	}
	if 127 <= uint32(mU) {
		goto ZJ
	}
	bZP = int32(*(*uint8)(unsafe.Add(a, uint32(mU<<4)+uint32(_consts[63]))))
	R5 = bZP
j4:
	m.StepsLeft = b - 1
	bZQ = Fn3719(m, R5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(mS)+4)) = bZQ
	*(*int32)(unsafe.Add(a, uint32(mS))) = bZN
	m.StepsLeft = b - 1
	bZR = Fn10873(m, 8451942, mS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bZR
	base.Wasm_trap_unreachable()
	for {
	}
ZK:
	bZE = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	bZF = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	bZG = 128
	*(*uint8)(unsafe.Add(a, uint32(bZE+bZF))) = uint8(bZG)
	bZH = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	*(*int32)(unsafe.Add(a, uint32(f)+2404)) = bZH + 1
	goto dM
ZL:
	aMX = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if aMX != 0 {
		aMN = aMX
		goto WC
	}
	goto ZK
ZM:
	aMW = 0
	m.StepsLeft = b - 1
	Fn10874(m, aMW, aMW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ZN:
	aMV = 0
	m.StepsLeft = b - 1
	Fn10874(m, aMV, aMV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
WD:
	czr = int64(*(*int32)(unsafe.Add(a, uint32(mR)+8)))
	czs = *(*int64)(unsafe.Add(a, uint32(mR)))
	bfp = czr + czs*1000000000
	aMP = j - -64 + fC<<3
	adh = *(*int64)(unsafe.Add(a, uint32(aMP)))
	if uint64(bfp) < uint64(adh) {
		goto ZO
	}
	Cd = bfp
ZP:
	if fC != 0 {
		goto ZQ
	}
	*(*int64)(unsafe.Add(a, uint32(j)+1088)) = Cd
	aMR = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aMR == 0 {
		goto ZM
	}
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = aMR - 1
	czt = *(*int64)(unsafe.Add(a, uint32(j)+64))
	adi = czt
ZR:
	bfq = 9223372036854775807
	Ce = Cd - adi
	if uint64(bfq) <= uint64(Ce) {
		goto ZS
	}
	bfr = Ce
ZT:
	if 0 < Ce {
		goto ZU
	}
	bfs = Ce
ZV:
	if uint64(adi) < uint64(Cd) {
		goto ZW
	}
	adj = bfs
ZX:
	aMS = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if aMS != 0 {
		goto ZY
	}
ZZ:
	*(*int64)(unsafe.Add(a, uint32(aMP))) = 0
	aMU = j + fC<<3
	czv = *(*int64)(unsafe.Add(a, uint32(aMU)+1104))
	*(*int64)(unsafe.Add(a, uint32(aMU)+1104)) = czv + adj
	m.G0 = mR + 16
	goto ZL
ZO:
	bZC = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2308)) = uint8(bZC)
	Cd = adh
	goto ZP
ZQ:
	aMQ = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aMQ == 0 {
		goto ZN
	}
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = aMQ - 1
	adi = adh
	goto ZR
ZS:
	bfr = bfq
	goto ZT
ZU:
	bfs = int64(-9223372036854775807 - 1)
	goto ZV
ZW:
	adj = bfr
	goto ZX
ZY:
	bZD = *(*int32)(unsafe.Add(a, uint32(j)+48))
	aMT = bZD + aMS*2176 + fC<<3 - 2072
	czu = *(*int64)(unsafe.Add(a, uint32(aMT)))
	*(*int64)(unsafe.Add(a, uint32(aMT))) = czu + adj
	goto ZZ
Z0:
	bZS = m.G0
	ec = bZS - 16
	m.G0 = ec
	aM4 = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aM4 == 0 {
		goto Z1
	}
	bZV = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	bZW = int32(*(*uint8)(unsafe.Add(a, uint32(bZV+aM4-1))))
	m.StepsLeft = b - 1
	bZX = Fn914(m, 25349928, ec)
	a = m.M
	b = m.StepsLeft
	czy = int64(*(*int32)(unsafe.Add(a, uint32(ec)+8)))
	czz = *(*int64)(unsafe.Add(a, uint32(ec)))
	adk = czy + czz*1000000000
	aM5 = 127
	mV = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if bZW == aM5 {
		goto Z2
	}
	if mV == 0 {
		aM6 = aM5
		goto j5
	}
	bZY = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	R6 = int32(*(*uint8)(unsafe.Add(a, uint32(bZY+mV-1))))
	if 127 <= uint32(R6) {
		aM6 = R6
		goto j5
	}
	bft = *(*int64)(unsafe.Add(a, uint32(j - -64 + R6<<3)))
	if uint64(bft) <= uint64(adk) {
		goto Z3
	}
	bZZ = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2308)) = uint8(bZZ)
	v9 = mV
	Cf = bft
d7:
	bZ0 = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	*(*uint8)(unsafe.Add(a, uint32(bZ0+v9))) = uint8(hh)
	bZ1 = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = bZ1 + 1
	if 127 <= uint32(hh) {
		goto Z4
	}
	*(*int64)(unsafe.Add(a, uint32(j+hh<<3)+64)) = Cf
	m.G0 = ec + 16
	bZ2 = *(*int32)(unsafe.Add(a, uint32(f)))
	bZ3 = *(*int32)(unsafe.Add(a, uint32(bZ2)+64))
	if bZ3 != 0 {
		goto Z5
	}
Z6:
	Si = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if Si == 0 {
		goto d8
	}
	b0k = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	b0l = int32(*(*uint8)(unsafe.Add(a, uint32(b0k+Si-1))))
	if b0l != 0 {
		goto d8
	}
	aNm = Si
Z7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0m = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	b0n = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	b0o = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	aNn = 1
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(b0o+aNm-aNn))))
	*(*uint8)(unsafe.Add(a, uint32(b0m+b0n))) = uint8(fD)
	b0p = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	*(*int32)(unsafe.Add(a, uint32(f)+2404)) = b0p + aNn
	b0q = m.G0
	mW = b0q - 16
	m.G0 = mW
	m.StepsLeft = b - 1
	b0r = Fn914(m, 25349928, mW)
	a = m.M
	b = m.StepsLeft
	if uint32(fD) < 127 {
		goto Z8
	}
	m.StepsLeft = b - 1
	Fn10874(m, fD, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ZI:
	m.StepsLeft = b - 1
	Fn10874(m, mT, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	m.G0 = mS + 16
	goto Z0
ZE:
	hh = 127
	goto d6
ZF:
	bZJ = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	bZK = int32(*(*uint8)(unsafe.Add(a, uint32(bZJ+aMY-1))))
	aMZ = bZK
	goto ZG
ZJ:
	m.StepsLeft = b - 1
	Fn10874(m, mU, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z4:
	m.StepsLeft = b - 1
	Fn10874(m, hh, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j5:
	m.StepsLeft = b - 1
	Fn10874(m, aM6, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z1:
	m.StepsLeft = b - 1
	bZT = Fn914(m, 25349928, ec)
	a = m.M
	b = m.StepsLeft
	czw = int64(*(*int32)(unsafe.Add(a, uint32(ec)+8)))
	czx = *(*int64)(unsafe.Add(a, uint32(ec)))
	bZU = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	v9 = bZU
	Cf = czw + czx*1000000000
	goto d7
Z2:
	v9 = mV
	Cf = adk
	goto d7
Z3:
	v9 = mV
	Cf = adk
	goto d7
Z5:
	bZ4 = m.G0
	bz = bZ4 - 32
	m.G0 = bz
	bZ5 = *(*int32)(unsafe.Add(a, uint32(f)+3232))
	if bZ5 == 0 {
		goto j6
	}
	aM7 = 25954296
	*(*int32)(unsafe.Add(a, uint32(bz)+28)) = aM7
	*(*int64)(unsafe.Add(a, uint32(bz)+16)) = 4294967296
	aM8 = bz + 24
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = aM8
	m.StepsLeft = b - 1
	aM9 = Fn1044(m, aM7)
	a = m.M
	b = m.StepsLeft
	if aM9 != 0 {
		goto Z9
	}
	R7 = *(*int32)(unsafe.Add(a, _consts[12]))
	bZ6 = *(*int32)(unsafe.Add(a, uint32(R7)+88))
	bZ7 = *(*int32)(unsafe.Add(a, uint32(f)+3232))
	aNa = bZ6 - bZ7
	bZ8 = *(*int32)(unsafe.Add(a, uint32(R7)+4))
	if uint32(aNa) <= uint32(bZ8) {
		goto aaa
	}
aab:
	dc = *(*int32)(unsafe.Add(a, uint32(bz)+28))
	R8 = 0
	wa = *(*int32)(unsafe.Add(a, uint32(dc)))
	aNb = wa & 128
	bZ9 = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	aNc = wa & 15
	if aNc == R8 {
		Sa = R8
		Sb = R8
		goto d9
	}
	aNd = m.G1
	wb = aNd + 52
	b0a = *(*int32)(unsafe.Add(a, uint32(wb)+20))
	aNe = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if b0a != aNe&1073741823 {
		Sf = 63
		goto ea
	}
	if wa&3 != 1 {
		goto j7
	}
	aNf = *(*int32)(unsafe.Add(a, uint32(dc)+20))
	if aNf == 0 {
		goto j7
	}
	*(*int32)(unsafe.Add(a, uint32(dc)+20)) = aNf - 1
	Sg = 0
aac:
	if Sg != 0 {
		goto aad
	}
	b0d = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if b0d != 0 {
		goto aae
	}
aaf:
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = 0
	aNl = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	if aNl == aM8 {
		goto j6
	}
	m.StepsLeft = b - 1
	Fn1062(m, aNl)
	a = m.M
	b = m.StepsLeft
j6:
	m.G0 = bz + 32
	goto Z6
aad:
	z9 = Sg
	goto ak
Z9:
	b0j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b0j+40))) = aM9
	goto k
aaa:
	*(*int32)(unsafe.Add(a, uint32(R7)+88)) = aNa
	*(*int32)(unsafe.Add(a, uint32(f)+3232)) = 0
	goto aab
ea:
	Sg = Sf
	goto aac
d9:
	Sc = dc + 4
aag:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Sd = *(*int32)(unsafe.Add(a, uint32(Sc)))
	b0b = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(Sc))), base.Ui32(Sd), base.Ui32(Sa)))
	if Sd != b0b {
		goto aag
	}
	Se = 0
	if base.B2i32(aNc == Se)|base.B2i32(aNb == Se) == Se {
		goto aah
	}
aai:
	wc = 0
	if base.B2i32(bZ9 == wc)&base.B2i32(wc <= Sd) != 0 {
		Sf = wc
		goto ea
	}
	b0c = base.AtomicNotify(m, Sc, int32(0), int32(1))
	Sf = wc
	goto ea
j7:
	if aNb != 0 {
		goto aaj
	}
aak:
	aNg = aNe << 1 & (wa << 29) >> 31 & 2147483647
	aNh = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	R9 = *(*int32)(unsafe.Add(a, uint32(dc)+16))
	*(*int32)(unsafe.Add(a, uint32(aNh))) = R9
	if R9 == aNd+124 {
		Sa = aNg
		Sb = wb
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(R9-4))) = aNh
	Sa = aNg
	Sb = wb
	goto d9
aaj:
	*(*int32)(unsafe.Add(a, uint32(wb)+80)) = dc + 16
	goto aak
aah:
	*(*int32)(unsafe.Add(a, uint32(Sb)+80)) = 0
	goto aai
aae:
	aNi = 0
	Sh = aNi
	aNj = aNi
aal:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0e = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	b0f = *(*int32)(unsafe.Add(a, uint32(b0e+Sh)))
	b0g = *(*int32)(unsafe.Add(a, _consts[12]))
	b0h = *(*int32)(unsafe.Add(a, uint32(b0g)+324))
	m.StepsLeft = b - 1
	m.T0[b0h].(func(*base.Module, int32))(m, b0f)
	a = m.M
	b = m.StepsLeft
	aNk = aNj + 1
	b0i = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if uint32(aNk) < uint32(b0i) {
		Sh = Sh + 4
		aNj = aNk
		goto aal
	}
	goto aaf
d8:
	b0y = m.G0
	mX = b0y - 16
	m.G0 = mX
	switch int32(-12) {
	case 0:
		goto aam
	case 1:
		hi = 128
		goto eb
	default:
	}
	aNx = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aNx != 0 {
		goto aan
	}
	aNy = 127
aao:
	b0B = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	mY = b0B
aap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(mY) {
		goto aaq
	}
	aNz = mY << 4
	b0C = int32(*(*uint8)(unsafe.Add(a, uint32(aNz)+uint32(_consts[61]))))
	if b0C == aNy {
		hi = mY
		goto eb
	}
	aNA = int32(*(*uint8)(unsafe.Add(a, uint32(aNz)+uint32(_consts[62]))))
	if aNA != 127 {
		mY = aNA
		goto aap
	}
	m.StepsLeft = b - 1
	b0D = Fn3719(m, 54)
	a = m.M
	b = m.StepsLeft
	aNB = 66
	aNC = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aNC == 0 {
		Sj = aNB
		goto j8
	}
	b0E = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(b0E+aNC-1))))
	if base.B2i32(mZ == 0)|base.B2i32(mZ == 127) != 0 {
		Sj = aNB
		goto j8
	}
	if 127 <= uint32(mZ) {
		goto aar
	}
	b0F = int32(*(*uint8)(unsafe.Add(a, uint32(mZ<<4)+uint32(_consts[63]))))
	Sj = b0F
j8:
	m.StepsLeft = b - 1
	b0G = Fn3719(m, Sj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(mX)+4)) = b0G
	*(*int32)(unsafe.Add(a, uint32(mX))) = b0D
	m.StepsLeft = b - 1
	b0H = Fn10873(m, 8451942, mX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = b0H
	base.Wasm_trap_unreachable()
	for {
	}
aas:
	b0u = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	b0v = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	b0w = 128
	*(*uint8)(unsafe.Add(a, uint32(b0u+b0v))) = uint8(b0w)
	b0x = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	*(*int32)(unsafe.Add(a, uint32(f)+2404)) = b0x + 1
	goto d8
aat:
	aNw = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if aNw != 0 {
		aNm = aNw
		goto Z7
	}
	goto aas
aau:
	aNv = 0
	m.StepsLeft = b - 1
	Fn10874(m, aNv, aNv)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aav:
	aNu = 0
	m.StepsLeft = b - 1
	Fn10874(m, aNu, aNu)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z8:
	czA = int64(*(*int32)(unsafe.Add(a, uint32(mW)+8)))
	czB = *(*int64)(unsafe.Add(a, uint32(mW)))
	bfu = czA + czB*1000000000
	aNo = j - -64 + fD<<3
	adl = *(*int64)(unsafe.Add(a, uint32(aNo)))
	if uint64(bfu) < uint64(adl) {
		goto aaw
	}
	Cg = bfu
aax:
	if fD != 0 {
		goto aay
	}
	*(*int64)(unsafe.Add(a, uint32(j)+1088)) = Cg
	aNq = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aNq == 0 {
		goto aau
	}
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = aNq - 1
	czC = *(*int64)(unsafe.Add(a, uint32(j)+64))
	adm = czC
aaz:
	bfv = 9223372036854775807
	Ch = Cg - adm
	if uint64(bfv) <= uint64(Ch) {
		goto aaA
	}
	bfw = Ch
aaB:
	if 0 < Ch {
		goto aaC
	}
	bfx = Ch
aaD:
	if uint64(adm) < uint64(Cg) {
		goto aaE
	}
	adn = bfx
aaF:
	aNr = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if aNr != 0 {
		goto aaG
	}
aaH:
	*(*int64)(unsafe.Add(a, uint32(aNo))) = 0
	aNt = j + fD<<3
	czE = *(*int64)(unsafe.Add(a, uint32(aNt)+1104))
	*(*int64)(unsafe.Add(a, uint32(aNt)+1104)) = czE + adn
	m.G0 = mW + 16
	goto aat
aaw:
	b0s = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2308)) = uint8(b0s)
	Cg = adl
	goto aax
aay:
	aNp = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aNp == 0 {
		goto aav
	}
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = aNp - 1
	adm = adl
	goto aaz
aaA:
	bfw = bfv
	goto aaB
aaC:
	bfx = int64(-9223372036854775807 - 1)
	goto aaD
aaE:
	adn = bfw
	goto aaF
aaG:
	b0t = *(*int32)(unsafe.Add(a, uint32(j)+48))
	aNs = b0t + aNr*2176 + fD<<3 - 2072
	czD = *(*int64)(unsafe.Add(a, uint32(aNs)))
	*(*int64)(unsafe.Add(a, uint32(aNs))) = czD + adn
	goto aaH
aaI:
	b0I = m.G0
	ed = b0I - 16
	m.G0 = ed
	aND = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aND == 0 {
		goto aaJ
	}
	b0L = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	b0M = int32(*(*uint8)(unsafe.Add(a, uint32(b0L+aND-1))))
	m.StepsLeft = b - 1
	b0N = Fn914(m, 25349928, ed)
	a = m.M
	b = m.StepsLeft
	czH = int64(*(*int32)(unsafe.Add(a, uint32(ed)+8)))
	czI = *(*int64)(unsafe.Add(a, uint32(ed)))
	ado = czH + czI*1000000000
	aNE = 127
	m0 = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if b0M == aNE {
		goto aaK
	}
	if m0 == 0 {
		aNF = aNE
		goto j9
	}
	b0O = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	Sk = int32(*(*uint8)(unsafe.Add(a, uint32(b0O+m0-1))))
	if 127 <= uint32(Sk) {
		aNF = Sk
		goto j9
	}
	bfy = *(*int64)(unsafe.Add(a, uint32(j - -64 + Sk<<3)))
	if uint64(bfy) <= uint64(ado) {
		goto aaL
	}
	b0P = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2308)) = uint8(b0P)
	wd = m0
	Ci = bfy
ec:
	b0Q = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	*(*uint8)(unsafe.Add(a, uint32(b0Q+wd))) = uint8(hi)
	b0R = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = b0R + 1
	if 127 <= uint32(hi) {
		goto aaM
	}
	*(*int64)(unsafe.Add(a, uint32(j+hi<<3)+64)) = Ci
	m.G0 = ed + 16
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	aNG = 0
	hj = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[106])))
	b0S = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[107]))))
	if hj != 0 {
		goto aaN
	}
	aNH = aNG
aaO:
	Sl = aNH << 2
	Sm = hj + Sl
	we = Sm + Sl
	if hj == 0 {
		goto aaP
	}
	b0T = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1 < uint32(b0T) {
		wf = hj
		m1 = Sm
		goto ed
	}
	hk = hj + 4
aaQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Sn = hk + Sl
	if uint32(we) <= uint32(Sn) {
		wf = hk
		m1 = Sn
		goto ed
	}
	b0U = *(*int32)(unsafe.Add(a, uint32(hk)))
	if uint32(b0U) < 2 {
		hk = hk + 4
		goto aaQ
	}
	wf = hk
	m1 = Sn
ed:
	if m1 == we {
		goto aT
	}
	m2 = wf
	So = m1
	aNI = aNG
aaR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = *(*int32)(unsafe.Add(a, uint32(So)))
	b0V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hl)))))
	if b0V&2147483647 == 1 {
		goto aaS
	}
	Sp = aNI
aaT:
	aNN = 4
	m3 = So + aNN
	wg = m2 + aNN
aaU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(we) <= uint32(m3) {
		goto aaV
	}
	aNO = 4
	b03 = *(*int32)(unsafe.Add(a, uint32(wg)))
	if uint32(b03) < 2 {
		m3 = m3 + aNO
		wg = wg + aNO
		goto aaU
	}
aaV:
	if m3 != we {
		m2 = wg
		So = m3
		aNI = Sp
		goto aaR
	}
	if Sp == 0 {
		goto aT
	}
	b04 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[108])))
	aNP = b04 << 2
	if 12 <= uint32(aNP) {
		goto aaW
	}
	Sq = 4
aaX:
	b06 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[106])))
	if b06 == 0 {
		goto aT
	}
	b07 = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[107]))))
	if int32(uint32(Sq)>>(uint(32-b07)%32)) != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	b08 = Fn1135(m, co+7464, Sq)
	a = m.M
	b = m.StepsLeft
aT:
	m.StepsLeft = b - 1
	aNR = Fn1044(m, 25954216)
	a = m.M
	b = m.StepsLeft
	if aNR == 0 {
		goto aaY
	}
	b1x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b1x+40))) = aNR
	goto k
aaq:
	m.StepsLeft = b - 1
	Fn10874(m, mY, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	m.G0 = mX + 16
	goto aaI
aam:
	hi = 127
	goto eb
aan:
	b0z = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	b0A = int32(*(*uint8)(unsafe.Add(a, uint32(b0z+aNx-1))))
	aNy = b0A
	goto aao
aar:
	m.StepsLeft = b - 1
	Fn10874(m, mZ, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aaM:
	m.StepsLeft = b - 1
	Fn10874(m, hi, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j9:
	m.StepsLeft = b - 1
	Fn10874(m, aNF, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aaJ:
	m.StepsLeft = b - 1
	b0J = Fn914(m, 25349928, ed)
	a = m.M
	b = m.StepsLeft
	czF = int64(*(*int32)(unsafe.Add(a, uint32(ed)+8)))
	czG = *(*int64)(unsafe.Add(a, uint32(ed)))
	b0K = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	wd = b0K
	Ci = czF + czG*1000000000
	goto ec
aaK:
	wd = m0
	Ci = ado
	goto ec
aaL:
	wd = m0
	Ci = ado
	goto ec
aaN:
	aNH = int32(1) << (uint(32-b0S) % 32)
	goto aaO
aaP:
	wf = 0
	m1 = Sm
	goto ed
aaS:
	aNJ = 1
	b0W = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(hl))), base.Ui32(aNJ)))
	if b0W&2147483647 == aNJ {
		goto aaZ
	}
aa0:
	b00 = int32(*(*uint8)(unsafe.Add(a, uint32(m2))))
	if b00&1 != 0 {
		goto aa1
	}
	*(*int32)(unsafe.Add(a, uint32(m2))) = 0
aa2:
	b02 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[108])))
	aNM = 1
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[108]))) = b02 - aNM
	Sp = aNM
	goto aaT
aaZ:
	b0X = *(*int32)(unsafe.Add(a, uint32(hl)+8))
	if b0X == 0 {
		goto ee
	}
	b0Y = 0
	b0Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hl)))))
	if b0Z < b0Y {
		goto ee
	}
	aNK = *(*int32)(unsafe.Add(a, uint32(hl)+8))
	if aNK == 0 {
		goto ee
	}
	m.StepsLeft = b - 1
	Fn1062(m, aNK)
	a = m.M
	b = m.StepsLeft
ee:
	m.StepsLeft = b - 1
	Fn1062(m, hl)
	a = m.M
	b = m.StepsLeft
	goto aa0
aa1:
	aNL = 1
	*(*int32)(unsafe.Add(a, uint32(m2))) = aNL
	b01 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[109]))) = b01 + aNL
	goto aa2
aaW:
	aNQ = 1
	b05 = base.I32_div_u_s(aNP|2, int32(3))
	Sq = aNQ << (uint(0-base.I32_clz(b05-aNQ)) % 32)
	goto aaX
aa3:
	aOa = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if aOa != 0 {
		goto aa4
	}
	aOb = 127
aa5:
	hp = aOb & 255
	b1B = m.G0
	m7 = b1B - 16
	m.G0 = m7
	m.StepsLeft = b - 1
	b1C = Fn914(m, 25349928, m7)
	a = m.M
	b = m.StepsLeft
	if uint32(hp) < 127 {
		goto aa6
	}
	m.StepsLeft = b - 1
	Fn10874(m, hp, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa7:
	b1y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b1y+40))) = SE
	goto r
aaY:
	b09 = 25954256
	aNS = 0
	hm = *(*int32)(unsafe.Add(a, _consts[110]))
	b1a = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if hm != 0 {
		goto aa8
	}
	aNT = aNS
aa9:
	Sr = aNT << 2
	Ss = hm + Sr
	wh = Ss + Sr
	if hm == 0 {
		goto aba
	}
	b1b = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1 < uint32(b1b) {
		wi = hm
		m4 = Ss
		goto ef
	}
	hn = hm + 4
abb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	St = hn + Sr
	if uint32(wh) <= uint32(St) {
		wi = hn
		m4 = St
		goto ef
	}
	b1c = *(*int32)(unsafe.Add(a, uint32(hn)))
	if uint32(b1c) < 2 {
		hn = hn + 4
		goto abb
	}
	wi = hn
	m4 = St
ef:
	if m4 == wh {
		goto aU
	}
	m5 = wi
	Su = m4
	aNU = aNS
abc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = *(*int32)(unsafe.Add(a, uint32(Su)))
	b1d = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ho)))))
	if b1d&2147483647 == 1 {
		goto abd
	}
	Sv = aNU
abe:
	aNZ = 4
	m6 = Su + aNZ
	wj = m5 + aNZ
abf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(wh) <= uint32(m6) {
		goto abg
	}
	aN0 = 4
	b1l = *(*int32)(unsafe.Add(a, uint32(wj)))
	if uint32(b1l) < 2 {
		m6 = m6 + aN0
		wj = wj + aN0
		goto abf
	}
abg:
	if m6 != wh {
		m5 = wj
		Su = m6
		aNU = Sv
		goto abc
	}
	if Sv == 0 {
		goto aU
	}
	b1m = *(*int32)(unsafe.Add(a, _consts[112]))
	aN1 = b1m << 2
	if 12 <= uint32(aN1) {
		goto abh
	}
	Sw = 4
abi:
	b1o = *(*int32)(unsafe.Add(a, _consts[110]))
	if b1o == 0 {
		goto aU
	}
	b1p = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if int32(uint32(Sw)>>(uint(32-b1p)%32)) != 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	b1q = Fn1135(m, b09, Sw)
	a = m.M
	b = m.StepsLeft
aU:
	b1r = 25954216
	Sx = 0
	wk = *(*int32)(unsafe.Add(a, _consts[113]))
	aN3 = wk & 128
	b1s = *(*int32)(unsafe.Add(a, _consts[114]))
	aN4 = wk & 15
	if aN4 == Sx {
		Sz = Sx
		SA = Sx
		goto eg
	}
	aN5 = m.G1
	wl = aN5 + 52
	b1t = *(*int32)(unsafe.Add(a, uint32(wl)+20))
	aN6 = *(*int32)(unsafe.Add(a, _consts[115]))
	if b1t != aN6&1073741823 {
		SD = 63
		goto eh
	}
	if wk&3 != 1 {
		goto ka
	}
	aN7 = *(*int32)(unsafe.Add(a, _consts[116]))
	if aN7 == 0 {
		goto ka
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = aN7 - 1
	SE = 0
abj:
	if SE != 0 {
		goto aa7
	}
	goto aa3
aa8:
	aNT = int32(1) << (uint(32-b1a) % 32)
	goto aa9
aba:
	wi = 0
	m4 = Ss
	goto ef
abd:
	aNV = 1
	b1e = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ho))), base.Ui32(aNV)))
	if b1e&2147483647 == aNV {
		goto abk
	}
abl:
	b1i = int32(*(*uint8)(unsafe.Add(a, uint32(m5))))
	if b1i&1 != 0 {
		goto abm
	}
	*(*int32)(unsafe.Add(a, uint32(m5))) = 0
abn:
	b1k = *(*int32)(unsafe.Add(a, _consts[112]))
	aNY = 1
	*(*int32)(unsafe.Add(a, _consts[112])) = b1k - aNY
	Sv = aNY
	goto abe
abk:
	b1f = *(*int32)(unsafe.Add(a, uint32(ho)+8))
	if b1f == 0 {
		goto ei
	}
	b1g = 0
	b1h = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ho)))))
	if b1h < b1g {
		goto ei
	}
	aNW = *(*int32)(unsafe.Add(a, uint32(ho)+8))
	if aNW == 0 {
		goto ei
	}
	m.StepsLeft = b - 1
	Fn1062(m, aNW)
	a = m.M
	b = m.StepsLeft
ei:
	m.StepsLeft = b - 1
	Fn1062(m, ho)
	a = m.M
	b = m.StepsLeft
	goto abl
abm:
	aNX = 1
	*(*int32)(unsafe.Add(a, uint32(m5))) = aNX
	b1j = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = b1j + aNX
	goto abn
abh:
	aN2 = 1
	b1n = base.I32_div_u_s(aN1|2, int32(3))
	Sw = aN2 << (uint(0-base.I32_clz(b1n-aN2)) % 32)
	goto abi
eh:
	SE = SD
	goto abj
eg:
	b1u = 25954220
abo:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	SB = *(*int32)(unsafe.Add(a, _consts[115]))
	b1v = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[115])), base.Ui32(SB), base.Ui32(Sz)))
	if SB != b1v {
		goto abo
	}
	SC = 0
	if base.B2i32(aN4 == SC)|base.B2i32(aN3 == SC) == SC {
		goto abp
	}
abq:
	wm = 0
	if base.B2i32(b1s == wm)&base.B2i32(wm <= SB) != 0 {
		SD = wm
		goto eh
	}
	b1w = base.AtomicNotify(m, b1u, int32(0), int32(1))
	SD = wm
	goto eh
ka:
	if aN3 != 0 {
		goto abr
	}
abs:
	aN8 = aN6 << 1 & (wk << 29) >> 31 & 2147483647
	aN9 = *(*int32)(unsafe.Add(a, _consts[118]))
	Sy = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(aN9))) = Sy
	if Sy == aN5+124 {
		Sz = aN8
		SA = wl
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(Sy-4))) = aN9
	Sz = aN8
	SA = wl
	goto eg
abr:
	*(*int32)(unsafe.Add(a, uint32(wl)+80)) = 25954232
	goto abs
abp:
	*(*int32)(unsafe.Add(a, uint32(SA)+80)) = 0
	goto abq
aa4:
	b1z = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	b1A = int32(*(*uint8)(unsafe.Add(a, uint32(b1z+aOa-1))))
	aOb = b1A
	goto aa5
abt:
	aOk = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if aOk == 0 {
		goto abu
	}
	SJ = aOk
abv:
	b1U = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	b1V = int32(*(*uint8)(unsafe.Add(a, uint32(b1U+SJ-1))))
	if b1V != 0 {
		goto ah
	}
	aOs = SJ
abw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1W = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	b1X = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	b1Y = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	aOt = 1
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(b1Y+aOs-aOt))))
	*(*uint8)(unsafe.Add(a, uint32(b1W+b1X))) = uint8(fE)
	b1Z = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	*(*int32)(unsafe.Add(a, uint32(f)+2404)) = b1Z + aOt
	b10 = m.G0
	m9 = b10 - 16
	m.G0 = m9
	m.StepsLeft = b - 1
	b11 = Fn914(m, 25349928, m9)
	a = m.M
	b = m.StepsLeft
	if uint32(fE) < 127 {
		goto abx
	}
	m.StepsLeft = b - 1
	Fn10874(m, fE, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aby:
	aOj = 0
	m.StepsLeft = b - 1
	Fn10874(m, aOj, aOj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
abz:
	aOi = 0
	m.StepsLeft = b - 1
	Fn10874(m, aOi, aOi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa6:
	czJ = int64(*(*int32)(unsafe.Add(a, uint32(m7)+8)))
	czK = *(*int64)(unsafe.Add(a, uint32(m7)))
	bfz = czJ + czK*1000000000
	aOc = j - -64 + hp<<3
	adp = *(*int64)(unsafe.Add(a, uint32(aOc)))
	if uint64(bfz) < uint64(adp) {
		goto abA
	}
	Cj = bfz
abB:
	if hp != 0 {
		goto abC
	}
	*(*int64)(unsafe.Add(a, uint32(j)+1088)) = Cj
	aOe = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aOe == 0 {
		goto aby
	}
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = aOe - 1
	czL = *(*int64)(unsafe.Add(a, uint32(j)+64))
	adq = czL
abD:
	bfA = 9223372036854775807
	Ck = Cj - adq
	if uint64(bfA) <= uint64(Ck) {
		goto abE
	}
	bfB = Ck
abF:
	if 0 < Ck {
		goto abG
	}
	bfC = Ck
abH:
	if uint64(adq) < uint64(Cj) {
		goto abI
	}
	adr = bfC
abJ:
	aOf = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if aOf != 0 {
		goto abK
	}
abL:
	*(*int64)(unsafe.Add(a, uint32(aOc))) = 0
	aOh = j + hp<<3
	czN = *(*int64)(unsafe.Add(a, uint32(aOh)+1104))
	*(*int64)(unsafe.Add(a, uint32(aOh)+1104)) = czN + adr
	m.G0 = m7 + 16
	goto abt
abA:
	b1D = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2308)) = uint8(b1D)
	Cj = adp
	goto abB
abC:
	aOd = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aOd == 0 {
		goto abz
	}
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = aOd - 1
	adq = adp
	goto abD
abE:
	bfB = bfA
	goto abF
abG:
	bfC = int64(-9223372036854775807 - 1)
	goto abH
abI:
	adr = bfB
	goto abJ
abK:
	b1E = *(*int32)(unsafe.Add(a, uint32(j)+48))
	aOg = b1E + aOf*2176 + hp<<3 - 2072
	czM = *(*int64)(unsafe.Add(a, uint32(aOg)))
	*(*int64)(unsafe.Add(a, uint32(aOg))) = czM + adr
	goto abL
ah:
	b18 = m.G0
	na = b18 - 16
	m.G0 = na
	switch int32(-13) {
	case 0:
		goto abM
	case 1:
		hq = 128
		goto ej
	default:
	}
	aOD = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aOD != 0 {
		goto abN
	}
	aOE = 127
abO:
	b2b = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	nb = b2b
abP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(nb) {
		goto abQ
	}
	aOF = nb << 4
	b2c = int32(*(*uint8)(unsafe.Add(a, uint32(aOF)+uint32(_consts[61]))))
	if b2c == aOE {
		hq = nb
		goto ej
	}
	aOG = int32(*(*uint8)(unsafe.Add(a, uint32(aOF)+uint32(_consts[62]))))
	if aOG != 127 {
		nb = aOG
		goto abP
	}
	m.StepsLeft = b - 1
	b2d = Fn3719(m, 53)
	a = m.M
	b = m.StepsLeft
	aOH = 66
	aOI = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aOI == 0 {
		SK = aOH
		goto kb
	}
	b2e = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(b2e+aOI-1))))
	if base.B2i32(nc == 0)|base.B2i32(nc == 127) != 0 {
		SK = aOH
		goto kb
	}
	if 127 <= uint32(nc) {
		goto abR
	}
	b2f = int32(*(*uint8)(unsafe.Add(a, uint32(nc<<4)+uint32(_consts[63]))))
	SK = b2f
kb:
	m.StepsLeft = b - 1
	b2g = Fn3719(m, SK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(na)+4)) = b2g
	*(*int32)(unsafe.Add(a, uint32(na))) = b2d
	m.StepsLeft = b - 1
	b2h = Fn10873(m, 8451942, na)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = b2h
	base.Wasm_trap_unreachable()
	for {
	}
abu:
	aOl = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	if aOl == 0 {
		goto ah
	}
	b1F = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	b1G = int32(*(*uint8)(unsafe.Add(a, uint32(b1F+aOl-1))))
	if b1G != 128 {
		goto ah
	}
	b1H = m.G0
	b3 = b1H - 16
	m.G0 = b3
	aOm = *(*int32)(unsafe.Add(a, uint32(j)+2260))
	if aOm != 0 {
		goto abS
	}
	aOp = 0
	m.StepsLeft = b - 1
	Fn10874(m, aOp, aOp)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
abT:
	aOr = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if aOr == 0 {
		goto ah
	}
	SJ = aOr
	goto abv
kc:
	m.StepsLeft = b - 1
	Fn10874(m, aOq, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
abS:
	SF = aOm - 1
	*(*int32)(unsafe.Add(a, uint32(j)+2260)) = SF
	if SF == 0 {
		goto kd
	}
	SG = SF
abU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1I = *(*int32)(unsafe.Add(a, uint32(j)+2256))
	SH = int32(*(*uint8)(unsafe.Add(a, uint32(b1I+SG-1))))
	if uint32((SH-127)&255) < 2 {
		goto kd
	}
	*(*int32)(unsafe.Add(a, uint32(j)+2260)) = SG - 1
	if SH != 0 {
		goto abV
	}
	bfD = *(*int64)(unsafe.Add(a, uint32(j)+1088))
	m.StepsLeft = b - 1
	b1J = Fn914(m, 25349928, b3)
	a = m.M
	b = m.StepsLeft
	czO = *(*int64)(unsafe.Add(a, uint32(j)+1096))
	bfE = 9223372036854775807
	czP = int64(*(*int32)(unsafe.Add(a, uint32(b3)+8)))
	czQ = *(*int64)(unsafe.Add(a, uint32(b3)))
	bfF = czP + czQ*1000000000
	Cl = bfF - bfD
	if uint64(bfE) <= uint64(Cl) {
		goto abW
	}
	bfG = Cl
abX:
	if 0 < Cl {
		goto abY
	}
	bfH = Cl
abZ:
	if uint64(bfD) < uint64(bfF) {
		goto ab0
	}
	bfI = bfH
ab1:
	*(*int64)(unsafe.Add(a, uint32(j)+1096)) = czO + bfI
	aOn = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aOn == 0 {
		goto ab2
	}
	b1M = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	b1N = int32(*(*uint8)(unsafe.Add(a, uint32(b1M+aOn-1))))
	m.StepsLeft = b - 1
	b1O = Fn914(m, 25349928, b3)
	a = m.M
	b = m.StepsLeft
	czT = int64(*(*int32)(unsafe.Add(a, uint32(b3)+8)))
	czU = *(*int64)(unsafe.Add(a, uint32(b3)))
	ads = czT + czU*1000000000
	m8 = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if b1N == 127 {
		goto ab3
	}
	if m8 == 0 {
		goto ab4
	}
	b1P = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	SI = int32(*(*uint8)(unsafe.Add(a, uint32(b1P+m8-1))))
	if 127 <= uint32(SI) {
		aOq = SI
		goto kc
	}
	bfJ = *(*int64)(unsafe.Add(a, uint32(j - -64 + SI<<3)))
	if uint64(bfJ) <= uint64(ads) {
		goto ab5
	}
	b1Q = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2308)) = uint8(b1Q)
	wn = m8
	Cm = bfJ
ek:
	b1R = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	b1S = 0
	*(*uint8)(unsafe.Add(a, uint32(b1R+wn))) = uint8(b1S)
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = Cm
	b1T = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = b1T + 1
ab6:
	aOo = *(*int32)(unsafe.Add(a, uint32(j)+2260))
	if aOo != 0 {
		SG = aOo
		goto abU
	}
kd:
	m.G0 = b3 + 16
	goto abT
abV:
	m.StepsLeft = b - 1
	Fn3730(m, j, SH)
	a = m.M
	b = m.StepsLeft
	goto ab6
abW:
	bfG = bfE
	goto abX
abY:
	bfH = int64(-9223372036854775807 - 1)
	goto abZ
ab0:
	bfI = bfG
	goto ab1
ab2:
	m.StepsLeft = b - 1
	b1K = Fn914(m, 25349928, b3)
	a = m.M
	b = m.StepsLeft
	czR = int64(*(*int32)(unsafe.Add(a, uint32(b3)+8)))
	czS = *(*int64)(unsafe.Add(a, uint32(b3)))
	b1L = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	wn = b1L
	Cm = czR + czS*1000000000
	goto ek
ab3:
	wn = m8
	Cm = ads
	goto ek
ab4:
	aOq = 127
	goto kc
ab5:
	wn = m8
	Cm = ads
	goto ek
ab7:
	b14 = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	b15 = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	b16 = 128
	*(*uint8)(unsafe.Add(a, uint32(b14+b15))) = uint8(b16)
	b17 = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	*(*int32)(unsafe.Add(a, uint32(f)+2404)) = b17 + 1
	goto ah
ab8:
	aOC = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if aOC != 0 {
		aOs = aOC
		goto abw
	}
	goto ab7
ab9:
	aOB = 0
	m.StepsLeft = b - 1
	Fn10874(m, aOB, aOB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aca:
	aOA = 0
	m.StepsLeft = b - 1
	Fn10874(m, aOA, aOA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
abx:
	czV = int64(*(*int32)(unsafe.Add(a, uint32(m9)+8)))
	czW = *(*int64)(unsafe.Add(a, uint32(m9)))
	bfK = czV + czW*1000000000
	aOu = j - -64 + fE<<3
	adt = *(*int64)(unsafe.Add(a, uint32(aOu)))
	if uint64(bfK) < uint64(adt) {
		goto acb
	}
	Cn = bfK
acc:
	if fE != 0 {
		goto acd
	}
	*(*int64)(unsafe.Add(a, uint32(j)+1088)) = Cn
	aOw = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aOw == 0 {
		goto ab9
	}
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = aOw - 1
	czX = *(*int64)(unsafe.Add(a, uint32(j)+64))
	adu = czX
ace:
	bfL = 9223372036854775807
	Co = Cn - adu
	if uint64(bfL) <= uint64(Co) {
		goto acf
	}
	bfM = Co
acg:
	if 0 < Co {
		goto ach
	}
	bfN = Co
aci:
	if uint64(adu) < uint64(Cn) {
		goto acj
	}
	adv = bfN
ack:
	aOx = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if aOx != 0 {
		goto acl
	}
acm:
	*(*int64)(unsafe.Add(a, uint32(aOu))) = 0
	aOz = j + fE<<3
	czZ = *(*int64)(unsafe.Add(a, uint32(aOz)+1104))
	*(*int64)(unsafe.Add(a, uint32(aOz)+1104)) = czZ + adv
	m.G0 = m9 + 16
	goto ab8
acb:
	b12 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2308)) = uint8(b12)
	Cn = adt
	goto acc
acd:
	aOv = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aOv == 0 {
		goto aca
	}
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = aOv - 1
	adu = adt
	goto ace
acf:
	bfM = bfL
	goto acg
ach:
	bfN = int64(-9223372036854775807 - 1)
	goto aci
acj:
	adv = bfM
	goto ack
acl:
	b13 = *(*int32)(unsafe.Add(a, uint32(j)+48))
	aOy = b13 + aOx*2176 + fE<<3 - 2072
	czY = *(*int64)(unsafe.Add(a, uint32(aOy)))
	*(*int64)(unsafe.Add(a, uint32(aOy))) = czY + adv
	goto acm
acn:
	b2i = m.G0
	ee = b2i - 16
	m.G0 = ee
	aOJ = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aOJ == 0 {
		goto aco
	}
	b2l = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	b2m = int32(*(*uint8)(unsafe.Add(a, uint32(b2l+aOJ-1))))
	m.StepsLeft = b - 1
	b2n = Fn914(m, 25349928, ee)
	a = m.M
	b = m.StepsLeft
	cz2 = int64(*(*int32)(unsafe.Add(a, uint32(ee)+8)))
	cz3 = *(*int64)(unsafe.Add(a, uint32(ee)))
	adw = cz2 + cz3*1000000000
	aOK = 127
	nd = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if b2m == aOK {
		goto acp
	}
	if nd == 0 {
		aOL = aOK
		goto ke
	}
	b2o = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	SL = int32(*(*uint8)(unsafe.Add(a, uint32(b2o+nd-1))))
	if 127 <= uint32(SL) {
		aOL = SL
		goto ke
	}
	bfO = *(*int64)(unsafe.Add(a, uint32(j - -64 + SL<<3)))
	if uint64(bfO) <= uint64(adw) {
		goto acq
	}
	b2p = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2308)) = uint8(b2p)
	wo = nd
	Cp = bfO
el:
	b2q = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	*(*uint8)(unsafe.Add(a, uint32(b2q+wo))) = uint8(hq)
	b2r = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = b2r + 1
	if 127 <= uint32(hq) {
		goto acr
	}
	*(*int64)(unsafe.Add(a, uint32(j+hq<<3)+64)) = Cp
	m.G0 = ee + 16
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	aOM = Fn1044(m, b4+5328)
	a = m.M
	b = m.StepsLeft
	if aOM == 0 {
		goto acs
	}
	zl = aOM
	goto az
abQ:
	m.StepsLeft = b - 1
	Fn10874(m, nb, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	m.G0 = na + 16
	goto acn
abM:
	hq = 127
	goto ej
abN:
	b19 = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	b2a = int32(*(*uint8)(unsafe.Add(a, uint32(b19+aOD-1))))
	aOE = b2a
	goto abO
abR:
	m.StepsLeft = b - 1
	Fn10874(m, nc, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
acr:
	m.StepsLeft = b - 1
	Fn10874(m, hq, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ke:
	m.StepsLeft = b - 1
	Fn10874(m, aOL, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aco:
	m.StepsLeft = b - 1
	b2j = Fn914(m, 25349928, ee)
	a = m.M
	b = m.StepsLeft
	cz0 = int64(*(*int32)(unsafe.Add(a, uint32(ee)+8)))
	cz1 = *(*int64)(unsafe.Add(a, uint32(ee)))
	b2k = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	wo = b2k
	Cp = cz0 + cz1*1000000000
	goto el
acp:
	wo = nd
	Cp = adw
	goto el
acq:
	wo = nd
	Cp = adw
	goto el
act:
	*(*int32)(unsafe.Add(a, uint32(eg)+3260)) = 5
	v = eg
	nJ = aQ8
	nK = aQ9
	nL = aRa
	nM = aRb
	nN = aRc
	nO = aRd
	nP = aRe
	aRD = aRf
	nQ = aRg
	nR = aRh
	nS = aRi
	nT = aRj
	nU = aRk
	nV = aRl
	nW = aRm
	goto fV
acs:
	aON = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	if aON == 0 {
		goto kf
	}
	b2s = *(*int32)(unsafe.Add(a, uint32(f)))
	ne = b2s + 840
	SM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	aOO = aON << 3
	SN = aOO - 8
	aOP = 24
	if SN&aOP != aOP {
		goto acu
	}
	aOU = SM
acv:
	if uint32(SN) < 24 {
		goto kf
	}
	cp = aOU
acw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wq = 3
	b2v = *(*int32)(unsafe.Add(a, uint32(cp+4)))
	b2w = *(*int32)(unsafe.Add(a, uint32(cp)))
	m.StepsLeft = b - 1
	m.T0[b2w].(func(*base.Module, int32, int32, int32))(m, ne, wq, b2v)
	a = m.M
	b = m.StepsLeft
	b2x = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	b2y = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	m.StepsLeft = b - 1
	m.T0[b2y].(func(*base.Module, int32, int32, int32))(m, ne, wq, b2x)
	a = m.M
	b = m.StepsLeft
	b2z = *(*int32)(unsafe.Add(a, uint32(cp+20)))
	b2A = *(*int32)(unsafe.Add(a, uint32(cp+16)))
	m.StepsLeft = b - 1
	m.T0[b2A].(func(*base.Module, int32, int32, int32))(m, ne, wq, b2z)
	a = m.M
	b = m.StepsLeft
	b2B = *(*int32)(unsafe.Add(a, uint32(cp+28)))
	b2C = *(*int32)(unsafe.Add(a, uint32(cp+24)))
	m.StepsLeft = b - 1
	m.T0[b2C].(func(*base.Module, int32, int32, int32))(m, ne, wq, b2B)
	a = m.M
	b = m.StepsLeft
	aOV = cp + 32
	if aOV != SM+aOO {
		cp = aOV
		goto acw
	}
kf:
	b2D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+3192))))
	if b2D == 0 {
		goto em
	}
	b2E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+3192))))
	if b2E&2 != 0 {
		goto acx
	}
	b2G = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f)+3188)), base.Ui32(int32(1))))
	aOW = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if aOW != 0 {
		goto acy
	}
acz:
	b2Q = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f)+3188)), base.Ui32(int32(1))))
	b2R = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+3192)), uint32(b2R))
em:
	SR = 0
	wr = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[123])))
	aO0 = wr & 128
	b2S = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[124])))
	aO1 = wr & 15
	if aO1 == SR {
		ST = SR
		SU = SR
		goto en
	}
	aO2 = m.G1
	ws = aO2 + 52
	b2T = *(*int32)(unsafe.Add(a, uint32(ws)+20))
	aO3 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[125])))
	if b2T != aO3&1073741823 {
		SX = 63
		goto eo
	}
	if wr&3 != 1 {
		goto kg
	}
	aO4 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[126])))
	if aO4 == 0 {
		goto kg
	}
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[126]))) = aO4 - 1
	SY = 0
acA:
	if SY != 0 {
		Zs = SY
		goto bJ
	}
	aO8 = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if aO8 != 0 {
		goto acB
	}
	aO9 = 127
acC:
	hs = aO9 & 255
	b2Y = m.G0
	nf = b2Y - 16
	m.G0 = nf
	m.StepsLeft = b - 1
	b2Z = Fn914(m, 25349928, nf)
	a = m.M
	b = m.StepsLeft
	if uint32(hs) < 127 {
		goto acD
	}
	m.StepsLeft = b - 1
	Fn10874(m, hs, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
acu:
	aOQ = 3
	wp = SM
	aOR = 0 - (int32(uint32(SN)>>(uint(aOQ)%32))+1)&aOQ
acE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2t = *(*int32)(unsafe.Add(a, uint32(wp+4)))
	b2u = *(*int32)(unsafe.Add(a, uint32(wp)))
	m.StepsLeft = b - 1
	m.T0[b2u].(func(*base.Module, int32, int32, int32))(m, ne, 3, b2t)
	a = m.M
	b = m.StepsLeft
	aOS = wp + 8
	aOT = aOR + 1
	if aOT != 0 {
		wp = aOS
		aOR = aOT
		goto acE
	}
	aOU = aOS
	goto acv
acx:
	b2F = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(f)+3192)), base.Ui32(int32(-3))))
	goto em
acy:
	aOX = *(*int32)(unsafe.Add(a, uint32(f)+108))
	SO = aOX
acF:
	q++
	if q&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	SP = *(*int32)(unsafe.Add(a, uint32(SO)))
	b2H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(SP)+8))))
	b2I = *(*int32)(unsafe.Add(a, uint32(SP)+12))
	if b2H|b2I != 0 {
		goto acG
	}
	SQ = 0
acH:
	q++
	if q&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = SP + SQ
	b2J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hr+212)))))
	if b2J == 1 {
		goto M
	}
	b2K = *(*int32)(unsafe.Add(a, uint32(hr+572)))
	if b2K != 0 {
		goto M
	}
	b2L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hr+216)))))
	if b2L == 1 {
		goto M
	}
	b2M = *(*int32)(unsafe.Add(a, uint32(hr+576)))
	if b2M != 0 {
		goto M
	}
	b2N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hr+220)))))
	if b2N == 1 {
		goto M
	}
	b2O = *(*int32)(unsafe.Add(a, uint32(hr+580)))
	if b2O != 0 {
		goto M
	}
	aOY = SQ + 12
	if aOY != 180 {
		SQ = aOY
		goto acH
	}
acG:
	aOZ = SO + 4
	if aOZ != aOX+aOW<<2 {
		SO = aOZ
		goto acF
	}
	goto acz
acI:
	b2P = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f)+3188)), base.Ui32(int32(1))))
	goto em
M:
	goto acI
eo:
	SY = SX
	goto acA
en:
	aO7 = b4 + 5332
acJ:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	SV = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[125])))
	b2U = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aO7))), base.Ui32(SV), base.Ui32(ST)))
	if SV != b2U {
		goto acJ
	}
	SW = 0
	if base.B2i32(aO1 == SW)|base.B2i32(aO0 == SW) == SW {
		goto acK
	}
acL:
	wt = 0
	if base.B2i32(b2S == wt)&base.B2i32(wt <= SV) != 0 {
		SX = wt
		goto eo
	}
	b2V = base.AtomicNotify(m, aO7, int32(0), int32(1))
	SX = wt
	goto eo
kg:
	if aO0 != 0 {
		goto acM
	}
acN:
	aO5 = aO3 << 1 & (wr << 29) >> 31 & 2147483647
	aO6 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[127])))
	SS = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(aO6))) = SS
	if SS == aO2+124 {
		ST = aO5
		SU = ws
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(SS-4))) = aO6
	ST = aO5
	SU = ws
	goto en
acM:
	*(*int32)(unsafe.Add(a, uint32(ws)+80)) = b4 + 5344
	goto acN
acK:
	*(*int32)(unsafe.Add(a, uint32(SU)+80)) = 0
	goto acL
acB:
	b2W = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	b2X = int32(*(*uint8)(unsafe.Add(a, uint32(b2W+aO8-1))))
	aO9 = b2X
	goto acC
acO:
	b22 = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if b22 != 0 {
		goto aV
	}
	aPi = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	if aPi == 0 {
		goto aV
	}
	b23 = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	b24 = int32(*(*uint8)(unsafe.Add(a, uint32(b23+aPi-1))))
	if b24 != 128 {
		goto aV
	}
	b25 = m.G0
	b5 = b25 - 16
	m.G0 = b5
	aPj = *(*int32)(unsafe.Add(a, uint32(j)+2260))
	if aPj != 0 {
		goto acP
	}
	aPm = 0
	m.StepsLeft = b - 1
	Fn10874(m, aPm, aPm)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
acQ:
	aPh = 0
	m.StepsLeft = b - 1
	Fn10874(m, aPh, aPh)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
acR:
	aPg = 0
	m.StepsLeft = b - 1
	Fn10874(m, aPg, aPg)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
acD:
	cz4 = int64(*(*int32)(unsafe.Add(a, uint32(nf)+8)))
	cz5 = *(*int64)(unsafe.Add(a, uint32(nf)))
	bfP = cz4 + cz5*1000000000
	aPa = j - -64 + hs<<3
	adx = *(*int64)(unsafe.Add(a, uint32(aPa)))
	if uint64(bfP) < uint64(adx) {
		goto acS
	}
	Cq = bfP
acT:
	if hs != 0 {
		goto acU
	}
	*(*int64)(unsafe.Add(a, uint32(j)+1088)) = Cq
	aPc = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aPc == 0 {
		goto acQ
	}
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = aPc - 1
	cz6 = *(*int64)(unsafe.Add(a, uint32(j)+64))
	ady = cz6
acV:
	bfQ = 9223372036854775807
	Cr = Cq - ady
	if uint64(bfQ) <= uint64(Cr) {
		goto acW
	}
	bfR = Cr
acX:
	if 0 < Cr {
		goto acY
	}
	bfS = Cr
acZ:
	if uint64(ady) < uint64(Cq) {
		goto ac0
	}
	adz = bfS
ac1:
	aPd = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if aPd != 0 {
		goto ac2
	}
ac3:
	*(*int64)(unsafe.Add(a, uint32(aPa))) = 0
	aPf = j + hs<<3
	cz8 = *(*int64)(unsafe.Add(a, uint32(aPf)+1104))
	*(*int64)(unsafe.Add(a, uint32(aPf)+1104)) = cz8 + adz
	m.G0 = nf + 16
	goto acO
acS:
	b20 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2308)) = uint8(b20)
	Cq = adx
	goto acT
acU:
	aPb = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aPb == 0 {
		goto acR
	}
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = aPb - 1
	ady = adx
	goto acV
acW:
	bfR = bfQ
	goto acX
acY:
	bfS = int64(-9223372036854775807 - 1)
	goto acZ
ac0:
	adz = bfR
	goto ac1
ac2:
	b21 = *(*int32)(unsafe.Add(a, uint32(j)+48))
	aPe = b21 + aPd*2176 + hs<<3 - 2072
	cz7 = *(*int64)(unsafe.Add(a, uint32(aPe)))
	*(*int64)(unsafe.Add(a, uint32(aPe))) = cz7 + adz
	goto ac3
aV:
	b3i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3236)))
	if b3i == 1 {
		goto ac4
	}
	eg = f
	aQ8 = mk
	aQ9 = ml
	aRa = mm
	ab = j
	aRb = mn
	aRc = mo
	aRd = mp
	aRe = mq
	aRf = vO
	aRg = mr
	aRh = aN
	aRi = vP
	aRj = ms
	aRk = mt
	aRl = mu
	aRm = mv
ac5:
	aRn = *(*int32)(unsafe.Add(a, uint32(eg)+2388))
	if aRn != 0 {
		goto ac6
	}
	aRo = 127
ac7:
	hA = aRo & 255
	b5g = m.G0
	nH = b5g - 16
	m.G0 = nH
	m.StepsLeft = b - 1
	b5h = Fn914(m, 25349928, nH)
	a = m.M
	b = m.StepsLeft
	if uint32(hA) < 127 {
		goto ac8
	}
	m.StepsLeft = b - 1
	Fn10874(m, hA, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac9:
	goto aV
kh:
	m.StepsLeft = b - 1
	Fn10874(m, aPn, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
acP:
	SZ = aPj - 1
	*(*int32)(unsafe.Add(a, uint32(j)+2260)) = SZ
	if SZ == 0 {
		goto ki
	}
	S0 = SZ
ada:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b26 = *(*int32)(unsafe.Add(a, uint32(j)+2256))
	S1 = int32(*(*uint8)(unsafe.Add(a, uint32(b26+S0-1))))
	if uint32((S1-127)&255) < 2 {
		goto ki
	}
	*(*int32)(unsafe.Add(a, uint32(j)+2260)) = S0 - 1
	if S1 != 0 {
		goto adb
	}
	bfT = *(*int64)(unsafe.Add(a, uint32(j)+1088))
	m.StepsLeft = b - 1
	b27 = Fn914(m, 25349928, b5)
	a = m.M
	b = m.StepsLeft
	cz9 = *(*int64)(unsafe.Add(a, uint32(j)+1096))
	bfU = 9223372036854775807
	cAa = int64(*(*int32)(unsafe.Add(a, uint32(b5)+8)))
	cAb = *(*int64)(unsafe.Add(a, uint32(b5)))
	bfV = cAa + cAb*1000000000
	Cs = bfV - bfT
	if uint64(bfU) <= uint64(Cs) {
		goto adc
	}
	bfW = Cs
add:
	if 0 < Cs {
		goto ade
	}
	bfX = Cs
adf:
	if uint64(bfT) < uint64(bfV) {
		goto adg
	}
	bfY = bfX
adh:
	*(*int64)(unsafe.Add(a, uint32(j)+1096)) = cz9 + bfY
	aPk = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if aPk == 0 {
		goto adi
	}
	b3a = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	b3b = int32(*(*uint8)(unsafe.Add(a, uint32(b3a+aPk-1))))
	m.StepsLeft = b - 1
	b3c = Fn914(m, 25349928, b5)
	a = m.M
	b = m.StepsLeft
	cAe = int64(*(*int32)(unsafe.Add(a, uint32(b5)+8)))
	cAf = *(*int64)(unsafe.Add(a, uint32(b5)))
	adA = cAe + cAf*1000000000
	ng = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	if b3b == 127 {
		goto adj
	}
	if ng == 0 {
		goto adk
	}
	b3d = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	S2 = int32(*(*uint8)(unsafe.Add(a, uint32(b3d+ng-1))))
	if 127 <= uint32(S2) {
		aPn = S2
		goto kh
	}
	bfZ = *(*int64)(unsafe.Add(a, uint32(j - -64 + S2<<3)))
	if uint64(bfZ) <= uint64(adA) {
		goto adl
	}
	b3e = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2308)) = uint8(b3e)
	wu = ng
	Ct = bfZ
ep:
	b3f = *(*int32)(unsafe.Add(a, uint32(j)+2240))
	b3g = 0
	*(*uint8)(unsafe.Add(a, uint32(b3f+wu))) = uint8(b3g)
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = Ct
	b3h = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	*(*int32)(unsafe.Add(a, uint32(j)+2244)) = b3h + 1
adm:
	aPl = *(*int32)(unsafe.Add(a, uint32(j)+2260))
	if aPl != 0 {
		S0 = aPl
		goto ada
	}
ki:
	m.G0 = b5 + 16
	goto ac9
adb:
	m.StepsLeft = b - 1
	Fn3730(m, j, S1)
	a = m.M
	b = m.StepsLeft
	goto adm
adc:
	bfW = bfU
	goto add
ade:
	bfX = int64(-9223372036854775807 - 1)
	goto adf
adg:
	bfY = bfW
	goto adh
adi:
	m.StepsLeft = b - 1
	b28 = Fn914(m, 25349928, b5)
	a = m.M
	b = m.StepsLeft
	cAc = int64(*(*int32)(unsafe.Add(a, uint32(b5)+8)))
	cAd = *(*int64)(unsafe.Add(a, uint32(b5)))
	b29 = *(*int32)(unsafe.Add(a, uint32(j)+2244))
	wu = b29
	Ct = cAc + cAd*1000000000
	goto ep
adj:
	wu = ng
	Ct = adA
	goto ep
adk:
	aPn = 127
	goto kh
adl:
	wu = ng
	Ct = adA
	goto ep
ac4:
	b3j = m.G0
	aD = b3j - 16
	m.G0 = aD
	E = f + 144
	S3 = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if S3 == 0 {
		goto eq
	}
	b3k = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	b3l = int32(*(*uint8)(unsafe.Add(a, uint32(b3k+S3-1))))
	if b3l != 0 {
		goto eq
	}
	aPo = S3
adn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3m = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	b3n = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	b3o = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	aPp = 1
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(b3o+aPo-aPp))))
	*(*uint8)(unsafe.Add(a, uint32(b3m+b3n))) = uint8(fF)
	b3p = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	*(*int32)(unsafe.Add(a, uint32(f)+2404)) = b3p + aPp
	b3q = m.G0
	nh = b3q - 16
	m.G0 = nh
	m.StepsLeft = b - 1
	b3r = Fn914(m, 25349928, nh)
	a = m.M
	b = m.StepsLeft
	if uint32(fF) < 127 {
		goto ado
	}
	m.StepsLeft = b - 1
	Fn10874(m, fF, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	b3y = m.G0
	ni = b3y - 16
	m.G0 = ni
	switch int32(-11) {
	case 0:
		goto adp
	case 1:
		ht = 128
		goto er
	default:
	}
	aPz = *(*int32)(unsafe.Add(a, uint32(E)+2244))
	if aPz != 0 {
		goto adq
	}
	aPA = 127
adr:
	b3B = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	nj = b3B
ads:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(nj) {
		goto adt
	}
	aPB = nj << 4
	b3C = int32(*(*uint8)(unsafe.Add(a, uint32(aPB)+uint32(_consts[61]))))
	if b3C == aPA {
		ht = nj
		goto er
	}
	aPC = int32(*(*uint8)(unsafe.Add(a, uint32(aPB)+uint32(_consts[62]))))
	if aPC != 127 {
		nj = aPC
		goto ads
	}
	m.StepsLeft = b - 1
	b3D = Fn3719(m, 55)
	a = m.M
	b = m.StepsLeft
	aPD = 66
	aPE = *(*int32)(unsafe.Add(a, uint32(E)+2244))
	if aPE == 0 {
		S4 = aPD
		goto kj
	}
	b3E = *(*int32)(unsafe.Add(a, uint32(E)+2240))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(b3E+aPE-1))))
	if base.B2i32(nk == 0)|base.B2i32(nk == 127) != 0 {
		S4 = aPD
		goto kj
	}
	if 127 <= uint32(nk) {
		goto adu
	}
	b3F = int32(*(*uint8)(unsafe.Add(a, uint32(nk<<4)+uint32(_consts[63]))))
	S4 = b3F
kj:
	m.StepsLeft = b - 1
	b3G = Fn3719(m, S4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ni)+4)) = b3G
	*(*int32)(unsafe.Add(a, uint32(ni))) = b3D
	m.StepsLeft = b - 1
	b3H = Fn10873(m, 8451942, ni)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = b3H
	base.Wasm_trap_unreachable()
	for {
	}
adv:
	b3u = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	b3v = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	b3w = 128
	*(*uint8)(unsafe.Add(a, uint32(b3u+b3v))) = uint8(b3w)
	b3x = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	*(*int32)(unsafe.Add(a, uint32(f)+2404)) = b3x + 1
	goto eq
adw:
	aPy = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if aPy != 0 {
		aPo = aPy
		goto adn
	}
	goto adv
adx:
	aPx = 0
	m.StepsLeft = b - 1
	Fn10874(m, aPx, aPx)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ady:
	aPw = 0
	m.StepsLeft = b - 1
	Fn10874(m, aPw, aPw)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ado:
	cAg = int64(*(*int32)(unsafe.Add(a, uint32(nh)+8)))
	cAh = *(*int64)(unsafe.Add(a, uint32(nh)))
	bf0 = cAg + cAh*1000000000
	aPq = E - -64 + fF<<3
	adB = *(*int64)(unsafe.Add(a, uint32(aPq)))
	if uint64(bf0) < uint64(adB) {
		goto adz
	}
	Cu = bf0
adA:
	if fF != 0 {
		goto adB
	}
	*(*int64)(unsafe.Add(a, uint32(E)+1088)) = Cu
	aPs = *(*int32)(unsafe.Add(a, uint32(E)+2244))
	if aPs == 0 {
		goto adx
	}
	*(*int32)(unsafe.Add(a, uint32(E)+2244)) = aPs - 1
	cAi = *(*int64)(unsafe.Add(a, uint32(E)+64))
	adC = cAi
adC:
	bf1 = 9223372036854775807
	Cv = Cu - adC
	if uint64(bf1) <= uint64(Cv) {
		goto adD
	}
	bf2 = Cv
adE:
	if 0 < Cv {
		goto adF
	}
	bf3 = Cv
adG:
	if uint64(adC) < uint64(Cu) {
		goto adH
	}
	adD = bf3
adI:
	aPt = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if aPt != 0 {
		goto adJ
	}
adK:
	*(*int64)(unsafe.Add(a, uint32(aPq))) = 0
	aPv = E + fF<<3
	cAk = *(*int64)(unsafe.Add(a, uint32(aPv)+1104))
	*(*int64)(unsafe.Add(a, uint32(aPv)+1104)) = cAk + adD
	m.G0 = nh + 16
	goto adw
adz:
	b3s = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+2308)) = uint8(b3s)
	Cu = adB
	goto adA
adB:
	aPr = *(*int32)(unsafe.Add(a, uint32(E)+2244))
	if aPr == 0 {
		goto ady
	}
	*(*int32)(unsafe.Add(a, uint32(E)+2244)) = aPr - 1
	adC = adB
	goto adC
adD:
	bf2 = bf1
	goto adE
adF:
	bf3 = int64(-9223372036854775807 - 1)
	goto adG
adH:
	adD = bf2
	goto adI
adJ:
	b3t = *(*int32)(unsafe.Add(a, uint32(E)+48))
	aPu = b3t + aPt*2176 + fF<<3 - 2072
	cAj = *(*int64)(unsafe.Add(a, uint32(aPu)))
	*(*int64)(unsafe.Add(a, uint32(aPu))) = cAj + adD
	goto adK
adL:
	b3I = m.G0
	ef = b3I - 16
	m.G0 = ef
	aPF = *(*int32)(unsafe.Add(a, uint32(E)+2244))
	if aPF == 0 {
		goto adM
	}
	b3L = *(*int32)(unsafe.Add(a, uint32(E)+2240))
	b3M = int32(*(*uint8)(unsafe.Add(a, uint32(b3L+aPF-1))))
	m.StepsLeft = b - 1
	b3N = Fn914(m, 25349928, ef)
	a = m.M
	b = m.StepsLeft
	cAn = int64(*(*int32)(unsafe.Add(a, uint32(ef)+8)))
	cAo = *(*int64)(unsafe.Add(a, uint32(ef)))
	adE = cAn + cAo*1000000000
	aPG = 127
	nl = *(*int32)(unsafe.Add(a, uint32(E)+2244))
	if b3M == aPG {
		goto adN
	}
	if nl == 0 {
		aPH = aPG
		goto kk
	}
	b3O = *(*int32)(unsafe.Add(a, uint32(E)+2240))
	S5 = int32(*(*uint8)(unsafe.Add(a, uint32(b3O+nl-1))))
	if 127 <= uint32(S5) {
		aPH = S5
		goto kk
	}
	bf4 = *(*int64)(unsafe.Add(a, uint32(E - -64 + S5<<3)))
	if uint64(bf4) <= uint64(adE) {
		goto adO
	}
	b3P = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+2308)) = uint8(b3P)
	wv = nl
	Cw = bf4
es:
	b3Q = *(*int32)(unsafe.Add(a, uint32(E)+2240))
	*(*uint8)(unsafe.Add(a, uint32(b3Q+wv))) = uint8(ht)
	b3R = *(*int32)(unsafe.Add(a, uint32(E)+2244))
	*(*int32)(unsafe.Add(a, uint32(E)+2244)) = b3R + 1
	if 127 <= uint32(ht) {
		goto adP
	}
	*(*int64)(unsafe.Add(a, uint32(E+ht<<3)+64)) = Cw
	m.G0 = ef + 16
	aPI = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aPI
	*(*int64)(unsafe.Add(a, uint32(aD)+4)) = 4
	ww = *(*int32)(unsafe.Add(a, uint32(f)))
	b3S = 4020
	b3T = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ww)+4020)), base.Ui32(int32(1))))
	nm = ww + b3S
	aPJ = *(*int32)(unsafe.Add(a, uint32(ww)+944))
	aPK = aPJ << 2
	S6 = *(*int32)(unsafe.Add(a, uint32(ww)+940))
	if aPJ == aPI {
		nn = S6
		goto kl
	}
	aPL = aPK
	wx = S6
adQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3U = *(*int32)(unsafe.Add(a, uint32(wx)))
	b3V = int32(*(*uint8)(unsafe.Add(a, uint32(b3U)+16)))
	if b3V != 1 {
		nn = wx
		goto kl
	}
	aPM = 4
	aPN = aPL - aPM
	if aPN != 0 {
		aPL = aPN
		wx = wx + aPM
		goto adQ
	}
et:
	b4a = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(nm))), base.Ui32(int32(1))))
eu:
	aP9 = 1
	b4b = 0
	b4c = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(nm))), base.Ui32(aP9)))
	b4d = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(nm))), base.Ui32(aP9)))
	aQa = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if aQa != 0 {
		goto adR
	}
adS:
	wJ = *(*int32)(unsafe.Add(a, uint32(f)))
	b4v = 4020
	b4w = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(wJ)+4020)), base.Ui32(int32(1))))
	nA = wJ + b4v
	aQp = *(*int32)(unsafe.Add(a, uint32(wJ)+944))
	aQq = aQp << 2
	nB = *(*int32)(unsafe.Add(a, uint32(wJ)+940))
	if aQp == 0 {
		hy = nB
		goto km
	}
	b4x = *(*int32)(unsafe.Add(a, uint32(nB)))
	b4y = *(*int32)(unsafe.Add(a, uint32(b4x)+12))
	if b4y != 0 {
		hy = nB
		goto km
	}
	aQr = nB
	Tu = aQq - 4
adT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Tu == 0 {
		goto ev
	}
	aQs = 4
	Tv = aQr + aQs
	b4z = *(*int32)(unsafe.Add(a, uint32(Tv)))
	b4A = *(*int32)(unsafe.Add(a, uint32(b4z)+12))
	if b4A == 0 {
		aQr = Tv
		Tu = Tu - aQs
		goto adT
	}
	hy = Tv
km:
	wK = aQq + nB
	if hy == wK {
		goto ev
	}
	aQt = *(*int32)(unsafe.Add(a, uint32(hy)))
	b4B = *(*int32)(unsafe.Add(a, uint32(aQt)+1756))
	if b4B == 0 {
		goto adU
	}
	aQu = hy
	Ty = aQt
adV:
	b4E = *(*int32)(unsafe.Add(a, uint32(Ty)+1752))
	b4F = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(nA))), base.Ui32(int32(1))))
	Tz = aQu
	wL = b4E
	TA = Ty
kn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQv = *(*int32)(unsafe.Add(a, uint32(wL)))
	b4G = int32(*(*uint8)(unsafe.Add(a, uint32(aQv)+86)))
	if b4G == 0 {
		goto adW
	}
adX:
	TB = wL + 4
	aQw = *(*int32)(unsafe.Add(a, uint32(TA)+1752))
	if uint32(aQw) <= uint32(TB) {
		goto adY
	}
adZ:
	wM = Tz + 4
	TC = Tz + 8
ad0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if wM == wK {
		nE = nA
		goto aW
	}
	aQx = 4
	TD = *(*int32)(unsafe.Add(a, uint32(wM)))
	aQy = wM + aQx
	b4J = *(*int32)(unsafe.Add(a, uint32(TD)+12))
	if b4J == 0 {
		wM = aQy
		TC = TC + aQx
		goto ad0
	}
	b4K = *(*int32)(unsafe.Add(a, uint32(TD)+1756))
	if b4K != 0 {
		goto ad1
	}
	nD = TC
ad2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nD == wK {
		nE = nA
		goto aW
	}
	TE = *(*int32)(unsafe.Add(a, uint32(nD)))
	b4L = *(*int32)(unsafe.Add(a, uint32(TE)+12))
	if b4L != 0 {
		goto ad3
	}
ad4:
	nD = nD + 4
	goto ad2
adt:
	m.StepsLeft = b - 1
	Fn10874(m, nj, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
er:
	m.G0 = ni + 16
	goto adL
adp:
	ht = 127
	goto er
adq:
	b3z = *(*int32)(unsafe.Add(a, uint32(E)+2240))
	b3A = int32(*(*uint8)(unsafe.Add(a, uint32(b3z+aPz-1))))
	aPA = b3A
	goto adr
adu:
	m.StepsLeft = b - 1
	Fn10874(m, nk, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
adP:
	m.StepsLeft = b - 1
	Fn10874(m, ht, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kk:
	m.StepsLeft = b - 1
	Fn10874(m, aPH, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
adM:
	m.StepsLeft = b - 1
	b3J = Fn914(m, 25349928, ef)
	a = m.M
	b = m.StepsLeft
	cAl = int64(*(*int32)(unsafe.Add(a, uint32(ef)+8)))
	cAm = *(*int64)(unsafe.Add(a, uint32(ef)))
	b3K = *(*int32)(unsafe.Add(a, uint32(E)+2244))
	wv = b3K
	Cw = cAl + cAm*1000000000
	goto es
adN:
	wv = nl
	Cw = adE
	goto es
adO:
	wv = nl
	Cw = adE
	goto es
ko:
	aQR = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if aQR != 4 {
		goto ad5
	}
ad6:
	aQS = *(*int32)(unsafe.Add(a, uint32(fJ)+2388))
	if aQS != 0 {
		goto ad7
	}
	aQT = 127
ad8:
	hz = aQT & 255
	b4U = m.G0
	nF = b4U - 16
	m.G0 = nF
	m.StepsLeft = b - 1
	b4V = Fn914(m, 25349928, nF)
	a = m.M
	b = m.StepsLeft
	if uint32(hz) < 127 {
		goto ad9
	}
	m.StepsLeft = b - 1
	Fn10874(m, hz, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	aQA = 1
	b4P = 0
	b4Q = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(nE))), base.Ui32(aQA)))
	b4R = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(nE))), base.Ui32(aQA)))
	fJ = f
	aQB = mk
	aQC = ml
	aQD = mm
	aQE = j
	aQF = mn
	aQG = mo
	aQH = mp
	aQI = mq
	aQJ = vO
	aQK = mr
	aQL = aN
	aQM = vP
	aQN = ms
	aQO = mt
	aQP = mu
	aQQ = mv
	goto ko
kl:
	hu = aPK + S6
	if nn == hu {
		goto et
	}
	aPO = *(*int32)(unsafe.Add(a, uint32(nn)))
	b3W = *(*int32)(unsafe.Add(a, uint32(aPO)+1756))
	if b3W != 0 {
		S7 = aPO
		aPS = nn
		goto kp
	}
	aPP = nn + 4
	if aPP == hu {
		goto et
	}
	wy = aPP
aea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aPQ = *(*int32)(unsafe.Add(a, uint32(wy)))
	b3X = *(*int32)(unsafe.Add(a, uint32(aPQ)+1756))
	if b3X != 0 {
		S7 = aPQ
		aPS = wy
		goto kp
	}
	aPR = wy + 4
	if hu != aPR {
		wy = aPR
		goto aea
	}
	goto et
kp:
	b3Y = *(*int32)(unsafe.Add(a, uint32(S7)+1752))
	b3Z = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(nm))), base.Ui32(int32(1))))
	no = b3Y
	S8 = S7
	S9 = aPS
kq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aPT = *(*int32)(unsafe.Add(a, uint32(no)))
	b30 = int32(*(*uint8)(unsafe.Add(a, uint32(aPT)+86)))
	if b30 == 1 {
		goto aeb
	}
aec:
	Te = no + 4
	aP3 = *(*int32)(unsafe.Add(a, uint32(S8)+1752))
	if uint32(aP3) <= uint32(Te) {
		goto aed
	}
aee:
	Tf = S9 + 4
	if Tf == hu {
		goto eu
	}
	aP4 = *(*int32)(unsafe.Add(a, uint32(Tf)))
	b37 = *(*int32)(unsafe.Add(a, uint32(aP4)+1756))
	if b37 != 0 {
		aP8 = Tf
		Tg = aP4
		goto kr
	}
	aP5 = S9 + 8
	if aP5 == hu {
		goto eu
	}
	wA = aP5
aef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP6 = *(*int32)(unsafe.Add(a, uint32(wA)))
	b38 = *(*int32)(unsafe.Add(a, uint32(aP6)+1756))
	if b38 != 0 {
		aP8 = wA
		Tg = aP6
		goto kr
	}
	aP7 = wA + 4
	if aP7 != hu {
		wA = aP7
		goto aef
	}
	goto eu
aeb:
	aPU = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	b31 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if aPU == b31 {
		goto aeg
	}
	aP2 = aPT
	Td = aPU
aeh:
	b35 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(b35+Td<<2))) = aP2
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = Td + 1
	goto aec
aeg:
	aPV = 4
	fG = aD + aPV
	aPW = *(*int32)(unsafe.Add(a, uint32(fG)))
	if aPW != aPV {
		goto aei
	}
	m.StepsLeft = b - 1
	Ta = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if Ta == 0 {
		goto aej
	}
	b32 = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	aPX = b32 << 2
	if aPX != 0 {
		goto aek
	}
ael:
	aPY = 1
	*(*int32)(unsafe.Add(a, uint32(fG)+8)) = aPY
	*(*int32)(unsafe.Add(a, uint32(fG))) = Ta
	np = aPY
aX:
	if np == 0 {
		nE = nm
		goto aW
	}
	b33 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	b34 = *(*int32)(unsafe.Add(a, uint32(no)))
	aP2 = b34
	Td = b33
	goto aeh
ks:
	m.StepsLeft = b - 1
	aP1 = Fn1064(m, aPW, Tc<<2)
	a = m.M
	b = m.StepsLeft
	if aP1 == 0 {
		goto aem
	}
	*(*int32)(unsafe.Add(a, uint32(fG)+8)) = Tc
	*(*int32)(unsafe.Add(a, uint32(fG))) = aP1
	np = 1
	goto aX
aen:
	Tb = 1
	aPZ = 3
	aP0 = wz << (uint(aPZ) % 32)
	Tc = wz<<(uint(Tb)%32) | base.B2i32(uint32(aPZ) < uint32(Tb<<(uint(0-base.I32_clz(aP0-Tb))%32)-aP0))
	goto ks
aei:
	wz = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	if wz == 0 {
		Tc = 1
		goto ks
	}
	if uint32(wz) <= 268435455 {
		goto aen
	}
	np = 0
	goto aX
aej:
	np = 0
	goto aX
aek:
	base.MemoryCopy(m, Ta, int32(4), aPX)
	goto ael
aem:
	np = 0
	goto aX
aed:
	b36 = *(*int32)(unsafe.Add(a, uint32(S8)+1756))
	if uint32(Te) < uint32(aP3+b36<<2) {
		no = Te
		goto kq
	}
	goto aee
kr:
	b39 = *(*int32)(unsafe.Add(a, uint32(Tg)+1752))
	no = b39
	S8 = Tg
	S9 = aP8
	goto kq
adR:
	b4e = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	hv = b4e
	Th = aQa
aeo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQb = *(*int32)(unsafe.Add(a, uint32(hv+Th<<2-4)))
	aQc = 1
	nq = Th - aQc
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = nq
	fH = *(*int32)(unsafe.Add(a, uint32(aQb)+32))
	b4f = int32(*(*uint8)(unsafe.Add(a, uint32(aQb)+24)))
	if fH != 0 {
		goto aep
	}
	Ti = 0
aeq:
	aQd = Ti << 2
	Tj = fH + aQd
	cq = Tj + Ti*56
	if fH == 0 {
		goto aer
	}
	b4g = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1 < uint32(b4g) {
		wB = fH
		nt = Tj
		goto ew
	}
	nr = fH + 4
	ns = fH + aQd + 56
aes:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cq) <= uint32(ns) {
		wB = nr
		nt = ns
		goto ew
	}
	b4h = *(*int32)(unsafe.Add(a, uint32(nr)))
	if uint32(b4h) < 2 {
		nr = nr + 4
		ns = ns + 56
		goto aes
	}
	wB = nr
	nt = ns
ew:
	if nt == cq {
		wI = hv
		nz = nq
		goto ex
	}
	Tk = wB
	nu = nt
aet:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4i = *(*int32)(unsafe.Add(a, uint32(nu)+28))
	if b4i == 0 {
		goto aeu
	}
	if nu == cq {
		wI = hv
		nz = nq
		goto ex
	}
	aQe = Tk
	wD = nu
	Tl = hv
	wE = nq
aev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQf = *(*int32)(unsafe.Add(a, uint32(wD)))
	b4k = int32(*(*uint8)(unsafe.Add(a, uint32(aQf)+86)))
	if b4k == 0 {
		goto aew
	}
	Tq = Tl
	Tr = wE
aex:
	hw = wD + 56
	nx = aQe + 4
aey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cq) <= uint32(hw) {
		goto aez
	}
	b4s = *(*int32)(unsafe.Add(a, uint32(nx)))
	if uint32(b4s) < 2 {
		hw = hw + 56
		nx = nx + 4
		goto aey
	}
aez:
	if hw == cq {
		Tt = nx
		wH = hw
		goto kt
	}
	Ts = nx
	wG = hw
aeA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4t = *(*int32)(unsafe.Add(a, uint32(wG)+28))
	if b4t != 0 {
		Tt = Ts
		wH = wG
		goto kt
	}
	hx = wG + 56
	ny = Ts + 4
aeB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cq) <= uint32(hx) {
		goto aeC
	}
	b4u = *(*int32)(unsafe.Add(a, uint32(ny)))
	if uint32(b4u) < 2 {
		hx = hx + 56
		ny = ny + 4
		goto aeB
	}
aeC:
	if hx != cq {
		Ts = ny
		wG = hx
		goto aeA
	}
	Tt = ny
	wH = hx
kt:
	if wH != cq {
		aQe = Tt
		wD = wH
		Tl = Tq
		wE = Tr
		goto aev
	}
	wI = Tq
	nz = Tr
ex:
	if nz != 0 {
		hv = wI
		Th = nz
		goto aeo
	}
	goto adS
aep:
	Ti = aQc << (uint(32-b4f) % 32)
	goto aeq
aer:
	wB = 0
	nt = Tj
	goto ew
aeu:
	nv = nu + 56
	wC = Tk + 4
aeD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cq) <= uint32(nv) {
		goto aeE
	}
	b4j = *(*int32)(unsafe.Add(a, uint32(wC)))
	if uint32(b4j) < 2 {
		nv = nv + 56
		wC = wC + 4
		goto aeD
	}
aeE:
	if nv != cq {
		Tk = wC
		nu = nv
		goto aet
	}
	wI = hv
	nz = nq
	goto ex
aew:
	b4l = 1
	*(*uint8)(unsafe.Add(a, uint32(aQf)+86)) = uint8(b4l)
	b4m = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if b4m == wE {
		goto aeF
	}
	Tp = Tl
	aQn = wE
aeG:
	b4q = *(*int32)(unsafe.Add(a, uint32(wD)))
	*(*int32)(unsafe.Add(a, uint32(Tp+aQn<<2))) = b4q
	b4r = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aQo = b4r + 1
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aQo
	Tq = Tp
	Tr = aQo
	goto aex
aeF:
	aQg = 4
	fI = aD + aQg
	aQh = *(*int32)(unsafe.Add(a, uint32(fI)))
	if aQh != aQg {
		goto aeH
	}
	m.StepsLeft = b - 1
	Tm = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if Tm == 0 {
		goto aeI
	}
	b4n = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	aQi = b4n << 2
	if aQi != 0 {
		goto aeJ
	}
aeK:
	aQj = 1
	*(*int32)(unsafe.Add(a, uint32(fI)+8)) = aQj
	*(*int32)(unsafe.Add(a, uint32(fI))) = Tm
	nw = aQj
aY:
	if nw == 0 {
		fJ = f
		aQB = mk
		aQC = ml
		aQD = mm
		aQE = j
		aQF = mn
		aQG = mo
		aQH = mp
		aQI = mq
		aQJ = vO
		aQK = mr
		aQL = aN
		aQM = vP
		aQN = ms
		aQO = mt
		aQP = mu
		aQQ = mv
		goto ko
	}
	b4o = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	b4p = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	Tp = b4p
	aQn = b4o
	goto aeG
ku:
	m.StepsLeft = b - 1
	aQm = Fn1064(m, aQh, To<<2)
	a = m.M
	b = m.StepsLeft
	if aQm == 0 {
		goto aeL
	}
	*(*int32)(unsafe.Add(a, uint32(fI)+8)) = To
	*(*int32)(unsafe.Add(a, uint32(fI))) = aQm
	nw = 1
	goto aY
aeM:
	Tn = 1
	aQk = 3
	aQl = wF << (uint(aQk) % 32)
	To = wF<<(uint(Tn)%32) | base.B2i32(uint32(aQk) < uint32(Tn<<(uint(0-base.I32_clz(aQl-Tn))%32)-aQl))
	goto ku
aeH:
	wF = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	if wF == 0 {
		To = 1
		goto ku
	}
	if uint32(wF) <= 268435455 {
		goto aeM
	}
	nw = 0
	goto aY
aeI:
	nw = 0
	goto aY
aeJ:
	base.MemoryCopy(m, Tm, int32(4), aQi)
	goto aeK
aeL:
	nw = 0
	goto aY
ev:
	b4O = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(nA))), base.Ui32(int32(1))))
	nE = nA
	goto aW
adU:
	Tw = hy
kv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nC = Tw + 4
	if nC == wK {
		goto ev
	}
	Tx = *(*int32)(unsafe.Add(a, uint32(nC)))
	b4C = *(*int32)(unsafe.Add(a, uint32(Tx)+12))
	if b4C == 0 {
		Tw = nC
		goto kv
	}
	b4D = *(*int32)(unsafe.Add(a, uint32(Tx)+1756))
	if b4D == 0 {
		Tw = nC
		goto kv
	}
	aQu = nC
	Ty = Tx
	goto adV
adW:
	b4H = 1
	*(*uint8)(unsafe.Add(a, uint32(aQv)+84)) = uint8(b4H)
	goto adX
adY:
	b4I = *(*int32)(unsafe.Add(a, uint32(TA)+1756))
	if uint32(TB) < uint32(aQw+b4I<<2) {
		wL = TB
		goto kn
	}
	goto adZ
kw:
	b4N = *(*int32)(unsafe.Add(a, uint32(TF)+1752))
	Tz = aQz
	wL = b4N
	TA = TF
	goto kn
ad1:
	aQz = aQy - 4
	TF = TD
	goto kw
ad3:
	b4M = *(*int32)(unsafe.Add(a, uint32(TE)+1756))
	if b4M != 0 {
		aQz = nD
		TF = TE
		goto kw
	}
	goto ad4
ad5:
	m.StepsLeft = b - 1
	Fn1062(m, aQR)
	a = m.M
	b = m.StepsLeft
	goto ad6
ad7:
	b4S = *(*int32)(unsafe.Add(a, uint32(fJ)+2384))
	b4T = int32(*(*uint8)(unsafe.Add(a, uint32(b4S+aQS-1))))
	aQT = b4T
	goto ad8
aeN:
	b4Y = *(*int32)(unsafe.Add(a, uint32(fJ)+2388))
	if b4Y != 0 {
		goto aZ
	}
	aQ2 = *(*int32)(unsafe.Add(a, uint32(fJ)+2404))
	if aQ2 == 0 {
		goto aZ
	}
	b4Z = *(*int32)(unsafe.Add(a, uint32(fJ)+2400))
	b40 = int32(*(*uint8)(unsafe.Add(a, uint32(b4Z+aQ2-1))))
	if b40 != 128 {
		goto aZ
	}
	b41 = m.G0
	b6 = b41 - 16
	m.G0 = b6
	aQ3 = *(*int32)(unsafe.Add(a, uint32(E)+2260))
	if aQ3 != 0 {
		goto aeO
	}
	aQ6 = 0
	m.StepsLeft = b - 1
	Fn10874(m, aQ6, aQ6)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aeP:
	aQ1 = 0
	m.StepsLeft = b - 1
	Fn10874(m, aQ1, aQ1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aeQ:
	aQ0 = 0
	m.StepsLeft = b - 1
	Fn10874(m, aQ0, aQ0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad9:
	cAp = int64(*(*int32)(unsafe.Add(a, uint32(nF)+8)))
	cAq = *(*int64)(unsafe.Add(a, uint32(nF)))
	bf5 = cAp + cAq*1000000000
	aQU = E - -64 + hz<<3
	adF = *(*int64)(unsafe.Add(a, uint32(aQU)))
	if uint64(bf5) < uint64(adF) {
		goto aeR
	}
	Cx = bf5
aeS:
	if hz != 0 {
		goto aeT
	}
	*(*int64)(unsafe.Add(a, uint32(E)+1088)) = Cx
	aQW = *(*int32)(unsafe.Add(a, uint32(E)+2244))
	if aQW == 0 {
		goto aeP
	}
	*(*int32)(unsafe.Add(a, uint32(E)+2244)) = aQW - 1
	cAr = *(*int64)(unsafe.Add(a, uint32(E)+64))
	adG = cAr
aeU:
	bf6 = 9223372036854775807
	Cy = Cx - adG
	if uint64(bf6) <= uint64(Cy) {
		goto aeV
	}
	bf7 = Cy
aeW:
	if 0 < Cy {
		goto aeX
	}
	bf8 = Cy
aeY:
	if uint64(adG) < uint64(Cx) {
		goto aeZ
	}
	adH = bf8
ae0:
	aQX = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if aQX != 0 {
		goto ae1
	}
ae2:
	*(*int64)(unsafe.Add(a, uint32(aQU))) = 0
	aQZ = E + hz<<3
	cAt = *(*int64)(unsafe.Add(a, uint32(aQZ)+1104))
	*(*int64)(unsafe.Add(a, uint32(aQZ)+1104)) = cAt + adH
	m.G0 = nF + 16
	goto aeN
aeR:
	b4W = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+2308)) = uint8(b4W)
	Cx = adF
	goto aeS
aeT:
	aQV = *(*int32)(unsafe.Add(a, uint32(E)+2244))
	if aQV == 0 {
		goto aeQ
	}
	*(*int32)(unsafe.Add(a, uint32(E)+2244)) = aQV - 1
	adG = adF
	goto aeU
aeV:
	bf7 = bf6
	goto aeW
aeX:
	bf8 = int64(-9223372036854775807 - 1)
	goto aeY
aeZ:
	adH = bf7
	goto ae0
ae1:
	b4X = *(*int32)(unsafe.Add(a, uint32(E)+48))
	aQY = b4X + aQX*2176 + hz<<3 - 2072
	cAs = *(*int64)(unsafe.Add(a, uint32(aQY)))
	*(*int64)(unsafe.Add(a, uint32(aQY))) = cAs + adH
	goto ae2
aZ:
	m.G0 = aD + 16
	eg = fJ
	aQ8 = aQB
	aQ9 = aQC
	aRa = aQD
	ab = aQE
	aRb = aQF
	aRc = aQG
	aRd = aQH
	aRe = aQI
	aRf = aQJ
	aRg = aQK
	aRh = aQL
	aRi = aQM
	aRj = aQN
	aRk = aQO
	aRl = aQP
	aRm = aQQ
	goto ac5
kx:
	m.StepsLeft = b - 1
	Fn10874(m, aQ7, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aeO:
	TG = aQ3 - 1
	*(*int32)(unsafe.Add(a, uint32(E)+2260)) = TG
	if TG == 0 {
		goto ky
	}
	TH = TG
ae3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b42 = *(*int32)(unsafe.Add(a, uint32(E)+2256))
	TI = int32(*(*uint8)(unsafe.Add(a, uint32(b42+TH-1))))
	if uint32((TI-127)&255) < 2 {
		goto ky
	}
	*(*int32)(unsafe.Add(a, uint32(E)+2260)) = TH - 1
	if TI != 0 {
		goto ae4
	}
	bf9 = *(*int64)(unsafe.Add(a, uint32(E)+1088))
	m.StepsLeft = b - 1
	b43 = Fn914(m, 25349928, b6)
	a = m.M
	b = m.StepsLeft
	cAu = *(*int64)(unsafe.Add(a, uint32(E)+1096))
	bga = 9223372036854775807
	cAv = int64(*(*int32)(unsafe.Add(a, uint32(b6)+8)))
	cAw = *(*int64)(unsafe.Add(a, uint32(b6)))
	bgb = cAv + cAw*1000000000
	Cz = bgb - bf9
	if uint64(bga) <= uint64(Cz) {
		goto ae5
	}
	bgc = Cz
ae6:
	if 0 < Cz {
		goto ae7
	}
	bgd = Cz
ae8:
	if uint64(bf9) < uint64(bgb) {
		goto ae9
	}
	bge = bgd
afa:
	*(*int64)(unsafe.Add(a, uint32(E)+1096)) = cAu + bge
	aQ4 = *(*int32)(unsafe.Add(a, uint32(E)+2244))
	if aQ4 == 0 {
		goto afb
	}
	b46 = *(*int32)(unsafe.Add(a, uint32(E)+2240))
	b47 = int32(*(*uint8)(unsafe.Add(a, uint32(b46+aQ4-1))))
	m.StepsLeft = b - 1
	b48 = Fn914(m, 25349928, b6)
	a = m.M
	b = m.StepsLeft
	cAz = int64(*(*int32)(unsafe.Add(a, uint32(b6)+8)))
	cAA = *(*int64)(unsafe.Add(a, uint32(b6)))
	adI = cAz + cAA*1000000000
	nG = *(*int32)(unsafe.Add(a, uint32(E)+2244))
	if b47 == 127 {
		goto afc
	}
	if nG == 0 {
		goto afd
	}
	b49 = *(*int32)(unsafe.Add(a, uint32(E)+2240))
	TJ = int32(*(*uint8)(unsafe.Add(a, uint32(b49+nG-1))))
	if 127 <= uint32(TJ) {
		aQ7 = TJ
		goto kx
	}
	bgf = *(*int64)(unsafe.Add(a, uint32(E - -64 + TJ<<3)))
	if uint64(bgf) <= uint64(adI) {
		goto afe
	}
	b5a = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+2308)) = uint8(b5a)
	wN = nG
	CA = bgf
ey:
	b5b = *(*int32)(unsafe.Add(a, uint32(E)+2240))
	b5c = 0
	*(*uint8)(unsafe.Add(a, uint32(b5b+wN))) = uint8(b5c)
	*(*int64)(unsafe.Add(a, uint32(E)+64)) = CA
	b5d = *(*int32)(unsafe.Add(a, uint32(E)+2244))
	*(*int32)(unsafe.Add(a, uint32(E)+2244)) = b5d + 1
aff:
	aQ5 = *(*int32)(unsafe.Add(a, uint32(E)+2260))
	if aQ5 != 0 {
		TH = aQ5
		goto ae3
	}
ky:
	m.G0 = b6 + 16
	goto aZ
ae4:
	m.StepsLeft = b - 1
	Fn3730(m, E, TI)
	a = m.M
	b = m.StepsLeft
	goto aff
ae5:
	bgc = bga
	goto ae6
ae7:
	bgd = int64(-9223372036854775807 - 1)
	goto ae8
ae9:
	bge = bgc
	goto afa
afb:
	m.StepsLeft = b - 1
	b44 = Fn914(m, 25349928, b6)
	a = m.M
	b = m.StepsLeft
	cAx = int64(*(*int32)(unsafe.Add(a, uint32(b6)+8)))
	cAy = *(*int64)(unsafe.Add(a, uint32(b6)))
	b45 = *(*int32)(unsafe.Add(a, uint32(E)+2244))
	wN = b45
	CA = cAx + cAy*1000000000
	goto ey
afc:
	wN = nG
	CA = adI
	goto ey
afd:
	aQ7 = 127
	goto kx
afe:
	wN = nG
	CA = adI
	goto ey
ac6:
	b5e = *(*int32)(unsafe.Add(a, uint32(eg)+2384))
	b5f = int32(*(*uint8)(unsafe.Add(a, uint32(b5e+aRn-1))))
	aRo = b5f
	goto ac7
afg:
	b5k = *(*int32)(unsafe.Add(a, uint32(eg)+2388))
	if b5k != 0 {
		goto a0
	}
	aRx = *(*int32)(unsafe.Add(a, uint32(eg)+2404))
	if aRx == 0 {
		goto a0
	}
	b5l = *(*int32)(unsafe.Add(a, uint32(eg)+2400))
	b5m = int32(*(*uint8)(unsafe.Add(a, uint32(b5l+aRx-1))))
	if b5m != 128 {
		goto a0
	}
	b5n = m.G0
	b7 = b5n - 16
	m.G0 = b7
	aRy = *(*int32)(unsafe.Add(a, uint32(ab)+2260))
	if aRy != 0 {
		goto afh
	}
	aRB = 0
	m.StepsLeft = b - 1
	Fn10874(m, aRB, aRB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
afi:
	aRw = 0
	m.StepsLeft = b - 1
	Fn10874(m, aRw, aRw)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
afj:
	aRv = 0
	m.StepsLeft = b - 1
	Fn10874(m, aRv, aRv)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac8:
	cAB = int64(*(*int32)(unsafe.Add(a, uint32(nH)+8)))
	cAC = *(*int64)(unsafe.Add(a, uint32(nH)))
	bgg = cAB + cAC*1000000000
	aRp = ab - -64 + hA<<3
	adJ = *(*int64)(unsafe.Add(a, uint32(aRp)))
	if uint64(bgg) < uint64(adJ) {
		goto afk
	}
	CB = bgg
afl:
	if hA != 0 {
		goto afm
	}
	*(*int64)(unsafe.Add(a, uint32(ab)+1088)) = CB
	aRr = *(*int32)(unsafe.Add(a, uint32(ab)+2244))
	if aRr == 0 {
		goto afi
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+2244)) = aRr - 1
	cAD = *(*int64)(unsafe.Add(a, uint32(ab)+64))
	adK = cAD
afn:
	bgh = 9223372036854775807
	CC = CB - adK
	if uint64(bgh) <= uint64(CC) {
		goto afo
	}
	bgi = CC
afp:
	if 0 < CC {
		goto afq
	}
	bgj = CC
afr:
	if uint64(adK) < uint64(CB) {
		goto afs
	}
	adL = bgj
aft:
	aRs = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	if aRs != 0 {
		goto afu
	}
afv:
	*(*int64)(unsafe.Add(a, uint32(aRp))) = 0
	aRu = ab + hA<<3
	cAF = *(*int64)(unsafe.Add(a, uint32(aRu)+1104))
	*(*int64)(unsafe.Add(a, uint32(aRu)+1104)) = cAF + adL
	m.G0 = nH + 16
	goto afg
afk:
	b5i = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+2308)) = uint8(b5i)
	CB = adJ
	goto afl
afm:
	aRq = *(*int32)(unsafe.Add(a, uint32(ab)+2244))
	if aRq == 0 {
		goto afj
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+2244)) = aRq - 1
	adK = adJ
	goto afn
afo:
	bgi = bgh
	goto afp
afq:
	bgj = int64(-9223372036854775807 - 1)
	goto afr
afs:
	adL = bgi
	goto aft
afu:
	b5j = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	aRt = b5j + aRs*2176 + hA<<3 - 2072
	cAE = *(*int64)(unsafe.Add(a, uint32(aRt)))
	*(*int64)(unsafe.Add(a, uint32(aRt))) = cAE + adL
	goto afv
a0:
	goto act
kz:
	m.StepsLeft = b - 1
	Fn10874(m, aRC, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
afh:
	TK = aRy - 1
	*(*int32)(unsafe.Add(a, uint32(ab)+2260)) = TK
	if TK == 0 {
		goto kA
	}
	TL = TK
afw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5o = *(*int32)(unsafe.Add(a, uint32(ab)+2256))
	TM = int32(*(*uint8)(unsafe.Add(a, uint32(b5o+TL-1))))
	if uint32((TM-127)&255) < 2 {
		goto kA
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+2260)) = TL - 1
	if TM != 0 {
		goto afx
	}
	bgk = *(*int64)(unsafe.Add(a, uint32(ab)+1088))
	m.StepsLeft = b - 1
	b5p = Fn914(m, 25349928, b7)
	a = m.M
	b = m.StepsLeft
	cAG = *(*int64)(unsafe.Add(a, uint32(ab)+1096))
	bgl = 9223372036854775807
	cAH = int64(*(*int32)(unsafe.Add(a, uint32(b7)+8)))
	cAI = *(*int64)(unsafe.Add(a, uint32(b7)))
	bgm = cAH + cAI*1000000000
	CD = bgm - bgk
	if uint64(bgl) <= uint64(CD) {
		goto afy
	}
	bgn = CD
afz:
	if 0 < CD {
		goto afA
	}
	bgo = CD
afB:
	if uint64(bgk) < uint64(bgm) {
		goto afC
	}
	bgp = bgo
afD:
	*(*int64)(unsafe.Add(a, uint32(ab)+1096)) = cAG + bgp
	aRz = *(*int32)(unsafe.Add(a, uint32(ab)+2244))
	if aRz == 0 {
		goto afE
	}
	b5s = *(*int32)(unsafe.Add(a, uint32(ab)+2240))
	b5t = int32(*(*uint8)(unsafe.Add(a, uint32(b5s+aRz-1))))
	m.StepsLeft = b - 1
	b5u = Fn914(m, 25349928, b7)
	a = m.M
	b = m.StepsLeft
	cAL = int64(*(*int32)(unsafe.Add(a, uint32(b7)+8)))
	cAM = *(*int64)(unsafe.Add(a, uint32(b7)))
	adM = cAL + cAM*1000000000
	nI = *(*int32)(unsafe.Add(a, uint32(ab)+2244))
	if b5t == 127 {
		goto afF
	}
	if nI == 0 {
		goto afG
	}
	b5v = *(*int32)(unsafe.Add(a, uint32(ab)+2240))
	TN = int32(*(*uint8)(unsafe.Add(a, uint32(b5v+nI-1))))
	if 127 <= uint32(TN) {
		aRC = TN
		goto kz
	}
	bgq = *(*int64)(unsafe.Add(a, uint32(ab - -64 + TN<<3)))
	if uint64(bgq) <= uint64(adM) {
		goto afH
	}
	b5w = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+2308)) = uint8(b5w)
	wO = nI
	CE = bgq
ez:
	b5x = *(*int32)(unsafe.Add(a, uint32(ab)+2240))
	b5y = 0
	*(*uint8)(unsafe.Add(a, uint32(b5x+wO))) = uint8(b5y)
	*(*int64)(unsafe.Add(a, uint32(ab)+64)) = CE
	b5z = *(*int32)(unsafe.Add(a, uint32(ab)+2244))
	*(*int32)(unsafe.Add(a, uint32(ab)+2244)) = b5z + 1
afI:
	aRA = *(*int32)(unsafe.Add(a, uint32(ab)+2260))
	if aRA != 0 {
		TL = aRA
		goto afw
	}
kA:
	m.G0 = b7 + 16
	goto a0
afx:
	m.StepsLeft = b - 1
	Fn3730(m, ab, TM)
	a = m.M
	b = m.StepsLeft
	goto afI
afy:
	bgn = bgl
	goto afz
afA:
	bgo = int64(-9223372036854775807 - 1)
	goto afB
afC:
	bgp = bgn
	goto afD
afE:
	m.StepsLeft = b - 1
	b5q = Fn914(m, 25349928, b7)
	a = m.M
	b = m.StepsLeft
	cAJ = int64(*(*int32)(unsafe.Add(a, uint32(b7)+8)))
	cAK = *(*int64)(unsafe.Add(a, uint32(b7)))
	b5r = *(*int32)(unsafe.Add(a, uint32(ab)+2244))
	wO = b5r
	CE = cAJ + cAK*1000000000
	goto ez
afF:
	wO = nI
	CE = adM
	goto ez
afG:
	aRC = 127
	goto kz
afH:
	wO = nI
	CE = adM
	goto ez
bN:
	b5N = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(v)+3188)), base.Ui32(int32(1))))
	m.StepsLeft = b - 1
	aRT = Fn1044(m, v+6328)
	a = m.M
	b = m.StepsLeft
	if aRT == 0 {
		goto afJ
	}
	h9 = aRT
	goto F
vg:
	aaW = TQ
	goto bb
vh:
	*(*int32)(unsafe.Add(a, uint32(aRN))) = TT
	goto vi
vj:
	bgs = bgr
	goto vk
vl:
	aRO = eh
	goto vm
vo:
	TV = aRO + 1
	goto vp
kB:
	b6z = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(wW)+4020)), base.Ui32(int32(1))))
	Ud = 0
	wY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[130])))
	aSC = wY & 128
	b6A = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[131])))
	aSD = wY & 15
	if aSD == Ud {
		Uf = Ud
		Ug = Ud
		goto eA
	}
	aSE = m.G1
	wZ = aSE + 52
	b6B = *(*int32)(unsafe.Add(a, uint32(wZ)+20))
	aSF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[132])))
	if b6B != aSF&1073741823 {
		Uj = 63
		goto eB
	}
	if wY&3 != 1 {
		goto kC
	}
	aSG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[133])))
	if aSG == 0 {
		goto kC
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[133]))) = aSG - 1
	Uk = 0
afK:
	if Uk == 0 {
		goto afL
	}
	cA = Uk
	goto o
afJ:
	b5O = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(v)+3188)), base.Ui32(int32(1))))
	aRU = *(*int32)(unsafe.Add(a, uint32(v)+112))
	aRV = aRU << 2
	nZ = *(*int32)(unsafe.Add(a, uint32(v)+108))
	if aRU == 0 {
		n0 = nZ
		goto kD
	}
	b5P = *(*int32)(unsafe.Add(a, uint32(nZ)))
	b5Q = *(*int32)(unsafe.Add(a, uint32(b5P)+12))
	if b5Q != 0 {
		n0 = nZ
		goto kD
	}
	aRW = nZ
	TW = aRV - 4
afM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if TW == 0 {
		goto eC
	}
	aRX = 4
	TX = aRW + aRX
	b5R = *(*int32)(unsafe.Add(a, uint32(TX)))
	b5S = *(*int32)(unsafe.Add(a, uint32(b5R)+12))
	if b5S == 0 {
		aRW = TX
		TW = TW - aRX
		goto afM
	}
	n0 = TX
kD:
	aRY = nZ + aRV
	if n0 == aRY {
		goto eC
	}
	b5T = *(*int32)(unsafe.Add(a, uint32(n0)))
	aRZ = n0
	fK = b5T
afN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR0 = fK + 996
	b5U = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+1288)))
	if b5U != 2 {
		goto afO
	}
afP:
	m.StepsLeft = b - 1
	Fn3413(m, aR0)
	a = m.M
	b = m.StepsLeft
	b5V = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+1289)))
	aR2 = b5V
afQ:
	if aR2&255 == 1 {
		goto afR
	}
afS:
	b5W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fK)+1260))))
	*(*uint8)(unsafe.Add(a, uint32(fK)+1295)) = uint8(base.B2i32(uint32(b5W) < 5))
	wR = aRZ + 4
afT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if wR == aRY {
		goto eC
	}
	aR3 = *(*int32)(unsafe.Add(a, uint32(wR)))
	aR4 = wR + 4
	b5X = *(*int32)(unsafe.Add(a, uint32(aR3)+12))
	if b5X == 0 {
		wR = aR4
		goto afT
	}
	aRZ = aR4 - 4
	fK = aR3
	goto afN
eC:
	b5Y = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(v)+3188)), base.Ui32(int32(1))))
	TY = 0
	wS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[30])))
	aR5 = wS & 128
	b5Z = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[31])))
	aR6 = wS & 15
	if aR6 == TY {
		T1 = TY
		T2 = TY
		goto eD
	}
	aR7 = m.G1
	wT = aR7 + 52
	b50 = *(*int32)(unsafe.Add(a, uint32(wT)+20))
	aR8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[32])))
	if b50 != aR8&1073741823 {
		T5 = 63
		goto eE
	}
	if wS&3 != 1 {
		goto kE
	}
	aR9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[33])))
	if aR9 == 0 {
		goto kE
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[33]))) = aR9 - 1
	T6 = 0
afU:
	if T6 != 0 {
		cA = T6
		goto o
	}
	aq = v + 2884
	b53 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)+24))))
	if b53 != 0 {
		goto afV
	}
afW:
	m.StepsLeft = b - 1
	aSn = Fn1044(m, v+4472)
	a = m.M
	b = m.StepsLeft
	if aSn != 0 {
		h9 = aSn
		goto F
	}
	wW = *(*int32)(unsafe.Add(a, uint32(v)))
	b6d = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(wW)+4020)), base.Ui32(int32(1))))
	aSo = *(*int32)(unsafe.Add(a, uint32(wW)+944))
	if aSo == 0 {
		goto kB
	}
	b6e = *(*int32)(unsafe.Add(a, uint32(wW)+940))
	T8 = b6e
	aSp = aSo << 2
afX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(T8)))
	V = *(*int32)(unsafe.Add(a, uint32(cr)+960))
	if V == 0 {
		goto eF
	}
	aW = *(*int32)(unsafe.Add(a, uint32(V)+32))
	aSq = *(*int32)(unsafe.Add(a, uint32(aW)+992))
	aSr = *(*int32)(unsafe.Add(a, uint32(aW)+968))
	T9 = *(*int32)(unsafe.Add(a, uint32(aW)+964))
	aSs = *(*int32)(unsafe.Add(a, uint32(aW)+976))
	aSt = *(*int32)(unsafe.Add(a, uint32(aW)+972))
	aSu = *(*int32)(unsafe.Add(a, uint32(aW)+988))
	aSv = *(*int32)(unsafe.Add(a, uint32(aW)+984))
	aSw = *(*int32)(unsafe.Add(a, uint32(aW)+980))
	if aSq|(aSr|T9|(aSs|aSt)|(aSu|(aSv|aSw))) != 0 {
		goto afY
	}
afZ:
	aSy = 0
	*(*uint8)(unsafe.Add(a, uint32(V)+28)) = uint8(aSy)
	*(*int32)(unsafe.Add(a, uint32(cr)+960)) = aSy
	aSz = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if aSz != 252 {
		goto af0
	}
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = 0
	Ub = *(*int32)(unsafe.Add(a, uint32(v)+2936))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = Ub
	if Ub != 0 {
		goto af1
	}
af2:
	*(*int32)(unsafe.Add(a, uint32(v)+2936)) = V
	b6x = *(*int32)(unsafe.Add(a, uint32(v)+2940))
	*(*int32)(unsafe.Add(a, uint32(v)+2940)) = b6x + 1
eF:
	aSA = 4
	aSB = aSp - aSA
	if aSB != 0 {
		T8 = T8 + aSA
		aSp = aSB
		goto afX
	}
	goto kB
afO:
	aR1 = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+1289)))
	if aR1 != 2 {
		aR2 = aR1
		goto afQ
	}
	goto afP
afR:
	m.StepsLeft = b - 1
	Fn3425(m, aR0)
	a = m.M
	b = m.StepsLeft
	goto afS
eE:
	T6 = T5
	goto afU
eD:
	aSc = v + 6332
af3:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[32])))
	b51 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aSc))), base.Ui32(T3), base.Ui32(T1)))
	if T3 != b51 {
		goto af3
	}
	T4 = 0
	if base.B2i32(aR6 == T4)|base.B2i32(aR5 == T4) == T4 {
		goto af4
	}
af5:
	wU = 0
	if base.B2i32(b5Z == wU)&base.B2i32(wU <= T3) != 0 {
		T5 = wU
		goto eE
	}
	b52 = base.AtomicNotify(m, aSc, int32(0), int32(1))
	T5 = wU
	goto eE
kE:
	if aR5 != 0 {
		goto af6
	}
af7:
	aSa = aR8 << 1 & (wS << 29) >> 31 & 2147483647
	aSb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[35])))
	TZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(aSb))) = TZ
	if TZ == aR7+124 {
		T1 = aSa
		T2 = wT
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(TZ-4))) = aSb
	T1 = aSa
	T2 = wT
	goto eD
af6:
	*(*int32)(unsafe.Add(a, uint32(wT)+80)) = v + 6344
	goto af7
af4:
	*(*int32)(unsafe.Add(a, uint32(T2)+80)) = 0
	goto af5
af8:
	b6c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b6c+40))) = aSm
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
af9:
	b6b = m.G1
	*(*int32)(unsafe.Add(a, uint32(b6b+40))) = aSe
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
afV:
	aSd = v + 4472
	m.StepsLeft = b - 1
	aSe = Fn1044(m, aSd)
	a = m.M
	b = m.StepsLeft
	if aSe != 0 {
		goto af9
	}
	aSf = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aq)+24)), uint32(aSf))
	T7 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if T7 == aSf {
		goto aga
	}
	b55 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	b56 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	wV = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if uint32(b56) < uint32(wV+T7) {
		goto agb
	}
	aSk = T7
agc:
	aSl = wV << 2
	if aSl != 0 {
		goto agd
	}
age:
	b6a = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = b6a + wV
agf:
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = 0
kF:
	m.StepsLeft = b - 1
	aSm = Fn1046(m, aSd)
	a = m.M
	b = m.StepsLeft
	if aSm != 0 {
		goto af8
	}
	goto afW
aga:
	cAN = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	b54 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = b54
	*(*int64)(unsafe.Add(a, uint32(aq)+4)) = cAN
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = 0
	aSg = *(*int32)(unsafe.Add(a, uint32(aq)))
	aSh = 4
	aSi = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if aSi == aSh {
		goto agg
	}
	aSj = aSi
agh:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aSj
	if aSg == 4 {
		goto agi
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = aSg
	goto kF
agg:
	aSj = aSh
	goto agh
agi:
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 4
	goto kF
agb:
	m.StepsLeft = b - 1
	b57 = Fn1587(m, aq, wV)
	a = m.M
	b = m.StepsLeft
	if b57 == 0 {
		goto agf
	}
	b58 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	aSk = b58
	goto agc
agd:
	b59 = *(*int32)(unsafe.Add(a, uint32(aq)))
	base.MemoryCopy(m, b59+aSk<<2, b55, aSl)
	goto age
afY:
	b6f = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[134]))) = b6f | T9
	b6g = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[135])))
	b6h = *(*int32)(unsafe.Add(a, uint32(aW)+968))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[135]))) = b6g | b6h
	b6i = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[136])))
	b6j = *(*int32)(unsafe.Add(a, uint32(aW)+972))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[136]))) = b6i | b6j
	b6k = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[137])))
	b6l = *(*int32)(unsafe.Add(a, uint32(aW)+976))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[137]))) = b6k | b6l
	b6m = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[138])))
	b6n = *(*int32)(unsafe.Add(a, uint32(aW)+980))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[138]))) = b6m | b6n
	b6o = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[139])))
	b6p = *(*int32)(unsafe.Add(a, uint32(aW)+984))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[139]))) = b6o | b6p
	b6q = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[140])))
	b6r = *(*int32)(unsafe.Add(a, uint32(aW)+988))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[140]))) = b6q | b6r
	b6s = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[141])))
	b6t = *(*int32)(unsafe.Add(a, uint32(aW)+992))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[141]))) = b6s | b6t
	wX = aW + 964
	CG = 0
	*(*int64)(unsafe.Add(a, uint32(wX)+24)) = CG
	*(*int64)(unsafe.Add(a, uint32(wX)+16)) = CG
	*(*int64)(unsafe.Add(a, uint32(wX)+8)) = CG
	*(*int64)(unsafe.Add(a, uint32(wX))) = CG
	aSx = base.I32_popcnt(aSq) + (base.I32_popcnt(aSu) + (base.I32_popcnt(aSv) + (base.I32_popcnt(aSw) + (base.I32_popcnt(aSs) + (base.I32_popcnt(aSt) + (base.I32_popcnt(aSr) + base.I32_popcnt(T9)))))))
	b6u = *(*int32)(unsafe.Add(a, uint32(V)+20))
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = aSx + b6u
	b6v = *(*int32)(unsafe.Add(a, uint32(V)+24))
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = b6v + aSx
	goto afZ
agj:
	Uc = *(*int32)(unsafe.Add(a, uint32(cr)+944))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = Uc
	if Uc != 0 {
		goto agk
	}
agl:
	*(*int32)(unsafe.Add(a, uint32(cr)+944)) = V
	b6y = *(*int32)(unsafe.Add(a, uint32(cr)+948))
	*(*int32)(unsafe.Add(a, uint32(cr)+948)) = b6y + 1
	goto eF
af0:
	if aSz != 0 {
		goto agj
	}
	Ua = *(*int32)(unsafe.Add(a, uint32(cr)+952))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = Ua
	if Ua != 0 {
		goto agm
	}
agn:
	*(*int32)(unsafe.Add(a, uint32(cr)+952)) = V
	b6w = *(*int32)(unsafe.Add(a, uint32(cr)+956))
	*(*int32)(unsafe.Add(a, uint32(cr)+956)) = b6w + 1
	goto eF
agm:
	*(*int32)(unsafe.Add(a, uint32(Ua)+16)) = V
	goto agn
af1:
	*(*int32)(unsafe.Add(a, uint32(Ub)+16)) = V
	goto af2
agk:
	*(*int32)(unsafe.Add(a, uint32(Uc)+16)) = V
	goto agl
eB:
	Uk = Uj
	goto afK
eA:
	aSJ = v + 4476
ago:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Uh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[132])))
	b6C = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aSJ))), base.Ui32(Uh), base.Ui32(Uf)))
	if Uh != b6C {
		goto ago
	}
	Ui = 0
	if base.B2i32(aSD == Ui)|base.B2i32(aSC == Ui) == Ui {
		goto agp
	}
agq:
	w0 = 0
	if base.B2i32(b6A == w0)&base.B2i32(w0 <= Uh) != 0 {
		Uj = w0
		goto eB
	}
	b6D = base.AtomicNotify(m, aSJ, int32(0), int32(1))
	Uj = w0
	goto eB
kC:
	if aSC != 0 {
		goto agr
	}
ags:
	aSH = aSF << 1 & (wY << 29) >> 31 & 2147483647
	aSI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[142])))
	Ue = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(aSI))) = Ue
	if Ue == aSE+124 {
		Uf = aSH
		Ug = wZ
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(Ue-4))) = aSI
	Uf = aSH
	Ug = wZ
	goto eA
agr:
	*(*int32)(unsafe.Add(a, uint32(wZ)+80)) = v + 4488
	goto ags
agp:
	*(*int32)(unsafe.Add(a, uint32(Ug)+80)) = 0
	goto agq
afL:
	H = v + 144
	Ul = *(*int32)(unsafe.Add(a, uint32(v)+2388))
	if Ul == 0 {
		goto eG
	}
	b6E = *(*int32)(unsafe.Add(a, uint32(v)+2384))
	b6F = int32(*(*uint8)(unsafe.Add(a, uint32(b6E+Ul-1))))
	if b6F != 0 {
		goto eG
	}
	aSK = Ul
agt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6G = *(*int32)(unsafe.Add(a, uint32(v)+2400))
	b6H = *(*int32)(unsafe.Add(a, uint32(v)+2404))
	b6I = *(*int32)(unsafe.Add(a, uint32(v)+2384))
	aSL = 1
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(b6I+aSK-aSL))))
	*(*uint8)(unsafe.Add(a, uint32(b6G+b6H))) = uint8(fL)
	b6J = *(*int32)(unsafe.Add(a, uint32(v)+2404))
	*(*int32)(unsafe.Add(a, uint32(v)+2404)) = b6J + aSL
	b6K = m.G0
	n1 = b6K - 16
	m.G0 = n1
	m.StepsLeft = b - 1
	b6L = Fn914(m, 25349928, n1)
	a = m.M
	b = m.StepsLeft
	if uint32(fL) < 127 {
		goto agu
	}
	m.StepsLeft = b - 1
	Fn10874(m, fL, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	b6S = m.G0
	n2 = b6S - 16
	m.G0 = n2
	switch int32(-10) {
	case 0:
		goto agv
	case 1:
		hB = 128
		goto eH
	default:
	}
	aSV = *(*int32)(unsafe.Add(a, uint32(H)+2244))
	if aSV != 0 {
		goto agw
	}
	aSW = 127
agx:
	b6V = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	n3 = b6V
agy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(n3) {
		goto agz
	}
	aSX = n3 << 4
	b6W = int32(*(*uint8)(unsafe.Add(a, uint32(aSX)+uint32(_consts[61]))))
	if b6W == aSW {
		hB = n3
		goto eH
	}
	aSY = int32(*(*uint8)(unsafe.Add(a, uint32(aSX)+uint32(_consts[62]))))
	if aSY != 127 {
		n3 = aSY
		goto agy
	}
	m.StepsLeft = b - 1
	b6X = Fn3719(m, 56)
	a = m.M
	b = m.StepsLeft
	aSZ = 66
	aS0 = *(*int32)(unsafe.Add(a, uint32(H)+2244))
	if aS0 == 0 {
		Um = aSZ
		goto kG
	}
	b6Y = *(*int32)(unsafe.Add(a, uint32(H)+2240))
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(b6Y+aS0-1))))
	if base.B2i32(n4 == 0)|base.B2i32(n4 == 127) != 0 {
		Um = aSZ
		goto kG
	}
	if 127 <= uint32(n4) {
		goto agA
	}
	b6Z = int32(*(*uint8)(unsafe.Add(a, uint32(n4<<4)+uint32(_consts[63]))))
	Um = b6Z
kG:
	m.StepsLeft = b - 1
	b60 = Fn3719(m, Um)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n2)+4)) = b60
	*(*int32)(unsafe.Add(a, uint32(n2))) = b6X
	m.StepsLeft = b - 1
	b61 = Fn10873(m, 8451942, n2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = b61
	base.Wasm_trap_unreachable()
	for {
	}
agB:
	b6O = *(*int32)(unsafe.Add(a, uint32(v)+2400))
	b6P = *(*int32)(unsafe.Add(a, uint32(v)+2404))
	b6Q = 128
	*(*uint8)(unsafe.Add(a, uint32(b6O+b6P))) = uint8(b6Q)
	b6R = *(*int32)(unsafe.Add(a, uint32(v)+2404))
	*(*int32)(unsafe.Add(a, uint32(v)+2404)) = b6R + 1
	goto eG
agC:
	aSU = *(*int32)(unsafe.Add(a, uint32(v)+2388))
	if aSU != 0 {
		aSK = aSU
		goto agt
	}
	goto agB
agD:
	aST = 0
	m.StepsLeft = b - 1
	Fn10874(m, aST, aST)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
agE:
	aSS = 0
	m.StepsLeft = b - 1
	Fn10874(m, aSS, aSS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
agu:
	cAO = int64(*(*int32)(unsafe.Add(a, uint32(n1)+8)))
	cAP = *(*int64)(unsafe.Add(a, uint32(n1)))
	bgt = cAO + cAP*1000000000
	aSM = H - -64 + fL<<3
	adN = *(*int64)(unsafe.Add(a, uint32(aSM)))
	if uint64(bgt) < uint64(adN) {
		goto agF
	}
	CH = bgt
agG:
	if fL != 0 {
		goto agH
	}
	*(*int64)(unsafe.Add(a, uint32(H)+1088)) = CH
	aSO = *(*int32)(unsafe.Add(a, uint32(H)+2244))
	if aSO == 0 {
		goto agD
	}
	*(*int32)(unsafe.Add(a, uint32(H)+2244)) = aSO - 1
	cAQ = *(*int64)(unsafe.Add(a, uint32(H)+64))
	adO = cAQ
agI:
	bgu = 9223372036854775807
	CI = CH - adO
	if uint64(bgu) <= uint64(CI) {
		goto agJ
	}
	bgv = CI
agK:
	if 0 < CI {
		goto agL
	}
	bgw = CI
agM:
	if uint64(adO) < uint64(CH) {
		goto agN
	}
	adP = bgw
agO:
	aSP = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if aSP != 0 {
		goto agP
	}
agQ:
	*(*int64)(unsafe.Add(a, uint32(aSM))) = 0
	aSR = H + fL<<3
	cAS = *(*int64)(unsafe.Add(a, uint32(aSR)+1104))
	*(*int64)(unsafe.Add(a, uint32(aSR)+1104)) = cAS + adP
	m.G0 = n1 + 16
	goto agC
agF:
	b6M = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+2308)) = uint8(b6M)
	CH = adN
	goto agG
agH:
	aSN = *(*int32)(unsafe.Add(a, uint32(H)+2244))
	if aSN == 0 {
		goto agE
	}
	*(*int32)(unsafe.Add(a, uint32(H)+2244)) = aSN - 1
	adO = adN
	goto agI
agJ:
	bgv = bgu
	goto agK
agL:
	bgw = int64(-9223372036854775807 - 1)
	goto agM
agN:
	adP = bgv
	goto agO
agP:
	b6N = *(*int32)(unsafe.Add(a, uint32(H)+48))
	aSQ = b6N + aSP*2176 + fL<<3 - 2072
	cAR = *(*int64)(unsafe.Add(a, uint32(aSQ)))
	*(*int64)(unsafe.Add(a, uint32(aSQ))) = cAR + adP
	goto agQ
agR:
	b62 = m.G0
	ei = b62 - 16
	m.G0 = ei
	aS1 = *(*int32)(unsafe.Add(a, uint32(H)+2244))
	if aS1 == 0 {
		goto agS
	}
	b65 = *(*int32)(unsafe.Add(a, uint32(H)+2240))
	b66 = int32(*(*uint8)(unsafe.Add(a, uint32(b65+aS1-1))))
	m.StepsLeft = b - 1
	b67 = Fn914(m, 25349928, ei)
	a = m.M
	b = m.StepsLeft
	cAV = int64(*(*int32)(unsafe.Add(a, uint32(ei)+8)))
	cAW = *(*int64)(unsafe.Add(a, uint32(ei)))
	adQ = cAV + cAW*1000000000
	aS2 = 127
	n5 = *(*int32)(unsafe.Add(a, uint32(H)+2244))
	if b66 == aS2 {
		goto agT
	}
	if n5 == 0 {
		aS3 = aS2
		goto kH
	}
	b68 = *(*int32)(unsafe.Add(a, uint32(H)+2240))
	Un = int32(*(*uint8)(unsafe.Add(a, uint32(b68+n5-1))))
	if 127 <= uint32(Un) {
		aS3 = Un
		goto kH
	}
	bgx = *(*int64)(unsafe.Add(a, uint32(H - -64 + Un<<3)))
	if uint64(bgx) <= uint64(adQ) {
		goto agU
	}
	b69 = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+2308)) = uint8(b69)
	w1 = n5
	CJ = bgx
eI:
	b7a = *(*int32)(unsafe.Add(a, uint32(H)+2240))
	*(*uint8)(unsafe.Add(a, uint32(b7a+w1))) = uint8(hB)
	b7b = *(*int32)(unsafe.Add(a, uint32(H)+2244))
	*(*int32)(unsafe.Add(a, uint32(H)+2244)) = b7b + 1
	if 127 <= uint32(hB) {
		goto agV
	}
	*(*int64)(unsafe.Add(a, uint32(H+hB<<3)+64)) = CJ
	m.G0 = ei + 16
	Uo = *(*int32)(unsafe.Add(a, uint32(v)+2388))
	if Uo == 0 {
		goto eJ
	}
	b7c = *(*int32)(unsafe.Add(a, uint32(v)+2384))
	b7d = int32(*(*uint8)(unsafe.Add(a, uint32(b7c+Uo-1))))
	if b7d != 0 {
		goto eJ
	}
	aS4 = Uo
agW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7e = *(*int32)(unsafe.Add(a, uint32(v)+2400))
	b7f = *(*int32)(unsafe.Add(a, uint32(v)+2404))
	b7g = *(*int32)(unsafe.Add(a, uint32(v)+2384))
	aS5 = 1
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(b7g+aS4-aS5))))
	*(*uint8)(unsafe.Add(a, uint32(b7e+b7f))) = uint8(fM)
	b7h = *(*int32)(unsafe.Add(a, uint32(v)+2404))
	*(*int32)(unsafe.Add(a, uint32(v)+2404)) = b7h + aS5
	b7i = m.G0
	n6 = b7i - 16
	m.G0 = n6
	m.StepsLeft = b - 1
	b7j = Fn914(m, 25349928, n6)
	a = m.M
	b = m.StepsLeft
	if uint32(fM) < 127 {
		goto agX
	}
	m.StepsLeft = b - 1
	Fn10874(m, fM, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
agz:
	m.StepsLeft = b - 1
	Fn10874(m, n3, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	m.G0 = n2 + 16
	goto agR
agv:
	hB = 127
	goto eH
agw:
	b6T = *(*int32)(unsafe.Add(a, uint32(H)+2240))
	b6U = int32(*(*uint8)(unsafe.Add(a, uint32(b6T+aSV-1))))
	aSW = b6U
	goto agx
agA:
	m.StepsLeft = b - 1
	Fn10874(m, n4, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
agV:
	m.StepsLeft = b - 1
	Fn10874(m, hB, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kH:
	m.StepsLeft = b - 1
	Fn10874(m, aS3, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
agS:
	m.StepsLeft = b - 1
	b63 = Fn914(m, 25349928, ei)
	a = m.M
	b = m.StepsLeft
	cAT = int64(*(*int32)(unsafe.Add(a, uint32(ei)+8)))
	cAU = *(*int64)(unsafe.Add(a, uint32(ei)))
	b64 = *(*int32)(unsafe.Add(a, uint32(H)+2244))
	w1 = b64
	CJ = cAT + cAU*1000000000
	goto eI
agT:
	w1 = n5
	CJ = adQ
	goto eI
agU:
	w1 = n5
	CJ = adQ
	goto eI
eJ:
	b7q = m.G0
	n7 = b7q - 16
	m.G0 = n7
	switch int32(-12) {
	case 0:
		goto agY
	case 1:
		hC = 128
		goto eK
	default:
	}
	aTf = *(*int32)(unsafe.Add(a, uint32(H)+2244))
	if aTf != 0 {
		goto agZ
	}
	aTg = 127
ag0:
	b7t = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	n8 = b7t
ag1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(n8) {
		goto ag2
	}
	aTh = n8 << 4
	b7u = int32(*(*uint8)(unsafe.Add(a, uint32(aTh)+uint32(_consts[61]))))
	if b7u == aTg {
		hC = n8
		goto eK
	}
	aTi = int32(*(*uint8)(unsafe.Add(a, uint32(aTh)+uint32(_consts[62]))))
	if aTi != 127 {
		n8 = aTi
		goto ag1
	}
	m.StepsLeft = b - 1
	b7v = Fn3719(m, 54)
	a = m.M
	b = m.StepsLeft
	aTj = 66
	aTk = *(*int32)(unsafe.Add(a, uint32(H)+2244))
	if aTk == 0 {
		Up = aTj
		goto kI
	}
	b7w = *(*int32)(unsafe.Add(a, uint32(H)+2240))
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(b7w+aTk-1))))
	if base.B2i32(n9 == 0)|base.B2i32(n9 == 127) != 0 {
		Up = aTj
		goto kI
	}
	if 127 <= uint32(n9) {
		goto ag3
	}
	b7x = int32(*(*uint8)(unsafe.Add(a, uint32(n9<<4)+uint32(_consts[63]))))
	Up = b7x
kI:
	m.StepsLeft = b - 1
	b7y = Fn3719(m, Up)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n7)+4)) = b7y
	*(*int32)(unsafe.Add(a, uint32(n7))) = b7v
	m.StepsLeft = b - 1
	b7z = Fn10873(m, 8451942, n7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = b7z
	base.Wasm_trap_unreachable()
	for {
	}
ag4:
	b7m = *(*int32)(unsafe.Add(a, uint32(v)+2400))
	b7n = *(*int32)(unsafe.Add(a, uint32(v)+2404))
	b7o = 128
	*(*uint8)(unsafe.Add(a, uint32(b7m+b7n))) = uint8(b7o)
	b7p = *(*int32)(unsafe.Add(a, uint32(v)+2404))
	*(*int32)(unsafe.Add(a, uint32(v)+2404)) = b7p + 1
	goto eJ
ag5:
	aTe = *(*int32)(unsafe.Add(a, uint32(v)+2388))
	if aTe != 0 {
		aS4 = aTe
		goto agW
	}
	goto ag4
ag6:
	aTd = 0
	m.StepsLeft = b - 1
	Fn10874(m, aTd, aTd)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag7:
	aTc = 0
	m.StepsLeft = b - 1
	Fn10874(m, aTc, aTc)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
agX:
	cAX = int64(*(*int32)(unsafe.Add(a, uint32(n6)+8)))
	cAY = *(*int64)(unsafe.Add(a, uint32(n6)))
	bgy = cAX + cAY*1000000000
	aS6 = H - -64 + fM<<3
	adR = *(*int64)(unsafe.Add(a, uint32(aS6)))
	if uint64(bgy) < uint64(adR) {
		goto ag8
	}
	CK = bgy
ag9:
	if fM != 0 {
		goto aha
	}
	*(*int64)(unsafe.Add(a, uint32(H)+1088)) = CK
	aS8 = *(*int32)(unsafe.Add(a, uint32(H)+2244))
	if aS8 == 0 {
		goto ag6
	}
	*(*int32)(unsafe.Add(a, uint32(H)+2244)) = aS8 - 1
	cAZ = *(*int64)(unsafe.Add(a, uint32(H)+64))
	adS = cAZ
ahb:
	bgz = 9223372036854775807
	CL = CK - adS
	if uint64(bgz) <= uint64(CL) {
		goto ahc
	}
	bgA = CL
ahd:
	if 0 < CL {
		goto ahe
	}
	bgB = CL
ahf:
	if uint64(adS) < uint64(CK) {
		goto ahg
	}
	adT = bgB
ahh:
	aS9 = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if aS9 != 0 {
		goto ahi
	}
ahj:
	*(*int64)(unsafe.Add(a, uint32(aS6))) = 0
	aTb = H + fM<<3
	cA1 = *(*int64)(unsafe.Add(a, uint32(aTb)+1104))
	*(*int64)(unsafe.Add(a, uint32(aTb)+1104)) = cA1 + adT
	m.G0 = n6 + 16
	goto ag5
ag8:
	b7k = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+2308)) = uint8(b7k)
	CK = adR
	goto ag9
aha:
	aS7 = *(*int32)(unsafe.Add(a, uint32(H)+2244))
	if aS7 == 0 {
		goto ag7
	}
	*(*int32)(unsafe.Add(a, uint32(H)+2244)) = aS7 - 1
	adS = adR
	goto ahb
ahc:
	bgA = bgz
	goto ahd
ahe:
	bgB = int64(-9223372036854775807 - 1)
	goto ahf
ahg:
	adT = bgA
	goto ahh
ahi:
	b7l = *(*int32)(unsafe.Add(a, uint32(H)+48))
	aTa = b7l + aS9*2176 + fM<<3 - 2072
	cA0 = *(*int64)(unsafe.Add(a, uint32(aTa)))
	*(*int64)(unsafe.Add(a, uint32(aTa))) = cA0 + adT
	goto ahj
ahk:
	b7A = m.G0
	ej = b7A - 16
	m.G0 = ej
	aTl = *(*int32)(unsafe.Add(a, uint32(H)+2244))
	if aTl == 0 {
		goto ahl
	}
	b7D = *(*int32)(unsafe.Add(a, uint32(H)+2240))
	b7E = int32(*(*uint8)(unsafe.Add(a, uint32(b7D+aTl-1))))
	m.StepsLeft = b - 1
	b7F = Fn914(m, 25349928, ej)
	a = m.M
	b = m.StepsLeft
	cA4 = int64(*(*int32)(unsafe.Add(a, uint32(ej)+8)))
	cA5 = *(*int64)(unsafe.Add(a, uint32(ej)))
	adU = cA4 + cA5*1000000000
	aTm = 127
	oa = *(*int32)(unsafe.Add(a, uint32(H)+2244))
	if b7E == aTm {
		goto ahm
	}
	if oa == 0 {
		aTn = aTm
		goto kJ
	}
	b7G = *(*int32)(unsafe.Add(a, uint32(H)+2240))
	Uq = int32(*(*uint8)(unsafe.Add(a, uint32(b7G+oa-1))))
	if 127 <= uint32(Uq) {
		aTn = Uq
		goto kJ
	}
	bgC = *(*int64)(unsafe.Add(a, uint32(H - -64 + Uq<<3)))
	if uint64(bgC) <= uint64(adU) {
		goto ahn
	}
	b7H = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+2308)) = uint8(b7H)
	w2 = oa
	CM = bgC
eL:
	b7I = *(*int32)(unsafe.Add(a, uint32(H)+2240))
	*(*uint8)(unsafe.Add(a, uint32(b7I+w2))) = uint8(hC)
	b7J = *(*int32)(unsafe.Add(a, uint32(H)+2244))
	*(*int32)(unsafe.Add(a, uint32(H)+2244)) = b7J + 1
	if 127 <= uint32(hC) {
		goto aho
	}
	*(*int64)(unsafe.Add(a, uint32(H+hC<<3)+64)) = CM
	m.G0 = ej + 16
	b7K = *(*int32)(unsafe.Add(a, uint32(v)))
	b7L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+3188))))
	if b7L == 0 {
		goto ahp
	}
	aX = v
	xf = nJ
	xg = nK
	xh = nL
	xi = nM
	xj = nN
	A = H
	xk = nO
	xl = nP
	xm = nQ
	xn = nR
	U8 = nS
	xo = nT
	xp = nU
	xq = nV
	xr = nW
ahq:
	aUq = *(*int32)(unsafe.Add(a, uint32(aX)+2388))
	if aUq != 0 {
		goto ahr
	}
	aUr = 127
ahs:
	hH = aUr & 255
	b87 = m.G0
	oc = b87 - 16
	m.G0 = oc
	m.StepsLeft = b - 1
	b88 = Fn914(m, 25349928, oc)
	a = m.M
	b = m.StepsLeft
	if uint32(hH) < 127 {
		goto aht
	}
	m.StepsLeft = b - 1
	Fn10874(m, hH, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag2:
	m.StepsLeft = b - 1
	Fn10874(m, n8, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	m.G0 = n7 + 16
	goto ahk
agY:
	hC = 127
	goto eK
agZ:
	b7r = *(*int32)(unsafe.Add(a, uint32(H)+2240))
	b7s = int32(*(*uint8)(unsafe.Add(a, uint32(b7r+aTf-1))))
	aTg = b7s
	goto ag0
ag3:
	m.StepsLeft = b - 1
	Fn10874(m, n9, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aho:
	m.StepsLeft = b - 1
	Fn10874(m, hC, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kJ:
	m.StepsLeft = b - 1
	Fn10874(m, aTn, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ahl:
	m.StepsLeft = b - 1
	b7B = Fn914(m, 25349928, ej)
	a = m.M
	b = m.StepsLeft
	cA2 = int64(*(*int32)(unsafe.Add(a, uint32(ej)+8)))
	cA3 = *(*int64)(unsafe.Add(a, uint32(ej)))
	b7C = *(*int32)(unsafe.Add(a, uint32(H)+2244))
	w2 = b7C
	CM = cA2 + cA3*1000000000
	goto eL
ahm:
	w2 = oa
	CM = adU
	goto eL
ahn:
	w2 = oa
	CM = adU
	goto eL
ahu:
	h9 = aTo
	goto F
ahv:
	b9N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b9N+40))) = U7
	goto r
ahp:
	b7M = *(*int32)(unsafe.Add(a, uint32(v)))
	Ur = b7M + 5328
	m.StepsLeft = b - 1
	aTo = Fn1044(m, Ur)
	a = m.M
	b = m.StepsLeft
	if aTo != 0 {
		goto ahu
	}
	Us = *(*int32)(unsafe.Add(a, uint32(v)+108))
	Ut = Us + 4
	aTp = *(*int32)(unsafe.Add(a, uint32(v)+112))
	if 2 <= uint32(aTp) {
		goto ahw
	}
	UY = v
	aT2 = nJ
	aT3 = nK
	aT4 = nL
	aT5 = Us
	aT6 = Ut
	aT7 = nM
	aT8 = nN
	aT9 = H
	aUa = nO
	aUb = nP
	cs = Ur
	aUc = nQ
	aUd = nR
	aUe = nS
	aUf = nT
	aUg = nU
	aUh = nV
	aUi = nW
ahx:
	*(*int32)(unsafe.Add(a, uint32(UY)+112)) = (aT6 - aT5) >> 2
	UZ = 0
	xc = *(*int32)(unsafe.Add(a, uint32(cs)))
	aUj = xc & 128
	b81 = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	aUk = xc & 15
	if aUk == UZ {
		U1 = UZ
		U2 = UZ
		goto eM
	}
	aUl = m.G1
	xd = aUl + 52
	b82 = *(*int32)(unsafe.Add(a, uint32(xd)+20))
	aUm = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if b82 != aUm&1073741823 {
		U6 = 63
		goto eN
	}
	if xc&3 != 1 {
		goto kK
	}
	aUn = *(*int32)(unsafe.Add(a, uint32(cs)+20))
	if aUn == 0 {
		goto kK
	}
	*(*int32)(unsafe.Add(a, uint32(cs)+20)) = aUn - 1
	U7 = 0
ahy:
	if U7 != 0 {
		goto ahv
	}
	aX = UY
	xf = aT2
	xg = aT3
	xh = aT4
	xi = aT7
	xj = aT8
	A = aT9
	xk = aUa
	xl = aUb
	xm = aUc
	xn = aUd
	U8 = aUe
	xo = aUf
	xp = aUg
	xq = aUh
	xr = aUi
	goto ahq
ahw:
	b7N = m.G1
	aTq = v
	b7O = nJ
	b7P = nK
	b7Q = nL
	Uu = Ut
	w3 = Ut
	b7R = nM
	b7S = nN
	b7T = H
	ek = b7K + 840
	b7U = nO
	b7V = nP
	aTr = aRD
	b7W = Ur
	b7X = nQ
	b7Y = nR
	b7Z = b7N + 160
	b70 = Us + aTp<<2
	b71 = nS
	b72 = nT
	b73 = nU
	b74 = nV
	b75 = nW
ahz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(Uu)))
	b76 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if b76 != 0 {
		goto ahA
	}
ahB:
	*(*int32)(unsafe.Add(a, uint32(w3))) = au
	UX = w3 + 4
ahC:
	aT1 = Uu + 4
	if uint32(aT1) < uint32(b70) {
		Uu = aT1
		w3 = UX
		goto ahz
	}
	b80 = *(*int32)(unsafe.Add(a, uint32(aTq)+108))
	UY = aTq
	aT2 = b7O
	aT3 = b7P
	aT4 = b7Q
	aT5 = b80
	aT6 = UX
	aT7 = b7R
	aT8 = b7S
	aT9 = b7T
	aUa = b7U
	aUb = b7V
	cs = b7W
	aUc = b7X
	aUd = b7Y
	aUe = b71
	aUf = b72
	aUg = b73
	aUh = b74
	aUi = b75
	goto ahx
ahA:
	w4 = *(*int32)(unsafe.Add(a, uint32(b7Z)))
	aTs = *(*int32)(unsafe.Add(a, uint32(w4)+16))
	*(*int32)(unsafe.Add(a, uint32(w4)+16)) = 4
	Uv = 212
ahD:
	q++
	if q&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = Uv + au
	b77 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hD)))))
	if b77 == 1 {
		goto j
	}
	b78 = *(*int32)(unsafe.Add(a, uint32(hD+360)))
	if b78 != 0 {
		goto j
	}
	b79 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hD+4)))))
	if b79 == 1 {
		goto j
	}
	b8a = *(*int32)(unsafe.Add(a, uint32(hD+364)))
	if b8a != 0 {
		goto j
	}
	b8b = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hD+8)))))
	if b8b == 1 {
		goto j
	}
	b8c = *(*int32)(unsafe.Add(a, uint32(hD+368)))
	if b8c != 0 {
		goto j
	}
	aTt = Uv + 12
	if aTt != 392 {
		Uv = aTt
		goto ahD
	}
	b8d = *(*int32)(unsafe.Add(a, uint32(au)+1012))
	b8e = *(*int32)(unsafe.Add(a, uint32(au)+1016))
	if b8d|b8e != 0 {
		goto j
	}
	b8f = *(*int32)(unsafe.Add(a, uint32(au)+1252))
	if b8f != 0 {
		goto j
	}
	b8g = *(*int32)(unsafe.Add(a, uint32(au)+1256))
	if b8g != 0 {
		goto j
	}
	b8h = *(*int32)(unsafe.Add(a, uint32(au)+1264))
	if b8h != 0 {
		goto j
	}
	b8i = *(*int32)(unsafe.Add(a, uint32(au)+1268))
	if b8i != 0 {
		goto j
	}
	fN = 0
	Uw = *(*int32)(unsafe.Add(a, uint32(au)+1756))
	if Uw == fN {
		fO = fN
		goto N
	}
	hE = *(*int32)(unsafe.Add(a, uint32(au)+1752))
	w5 = hE
ahE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ux = *(*int32)(unsafe.Add(a, uint32(w5)))
	b8j = *(*int32)(unsafe.Add(a, uint32(Ux)+64))
	if b8j == 0 {
		goto ahF
	}
	aTu = *(*int32)(unsafe.Add(a, uint32(Ux)+60))
	Uz = *(*int32)(unsafe.Add(a, uint32(aTu)))
	b8k = *(*int32)(unsafe.Add(a, uint32(Uz)+72))
	if b8k != 0 {
		goto a1
	}
	b8l = *(*int32)(unsafe.Add(a, uint32(Uz)+792))
	if b8l != 0 {
		goto a1
	}
	aTv = hE + Uw<<2
	UA = w5
	aTw = aTu
	w6 = Ux
	aTx = Uz
ahG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8m = int32(*(*uint8)(unsafe.Add(a, uint32(aTx)+837)))
	if b8m != 0 {
		goto a1
	}
	UB = aTw + 4
	aTy = *(*int32)(unsafe.Add(a, uint32(w6)+60))
	if uint32(aTy) <= uint32(UB) {
		goto ahH
	}
ahI:
	UC = UA + 4
	if base.B2i32(uint32(UC) < uint32(hE))|base.B2i32(uint32(aTv) <= uint32(UC)) != 0 {
		fO = fN
		goto N
	}
	w7 = UC
ahJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	UD = *(*int32)(unsafe.Add(a, uint32(w7)))
	b8o = *(*int32)(unsafe.Add(a, uint32(UD)+64))
	if b8o == 0 {
		goto ahK
	}
	b8p = *(*int32)(unsafe.Add(a, uint32(UD)+60))
	aTz = w7
	UF = b8p
	aTA = UD
ahL:
	UG = *(*int32)(unsafe.Add(a, uint32(UF)))
	b8q = *(*int32)(unsafe.Add(a, uint32(UG)+72))
	if b8q != 0 {
		goto a1
	}
	b8r = *(*int32)(unsafe.Add(a, uint32(UG)+792))
	if b8r == 0 {
		UA = aTz
		aTw = UF
		w6 = aTA
		aTx = UG
		goto ahG
	}
a1:
	fO = 1
N:
	if fO != 0 {
		goto j
	}
	ob = *(*int32)(unsafe.Add(a, uint32(au)+1752))
	aTB = *(*int32)(unsafe.Add(a, uint32(au)+1756))
	if aTB != 0 {
		goto ahM
	}
	aTL = ob
	aTM = ob
ahN:
	*(*int32)(unsafe.Add(a, uint32(au)+1756)) = (aTL - aTM) >> 2
	UN = *(*int32)(unsafe.Add(a, uint32(ek)))
	aTN = *(*int32)(unsafe.Add(a, uint32(UN)+uint32(_consts[144])))
	if aTN != 0 {
		goto ahO
	}
ahP:
	m.StepsLeft = b - 1
	b8I = Fn3836(m, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, b8I)
	a = m.M
	b = m.StepsLeft
	b8J = *(*int32)(unsafe.Add(a, uint32(UN)+164))
	*(*int32)(unsafe.Add(a, uint32(UN)+164)) = b8J + 1
	*(*int32)(unsafe.Add(a, uint32(w4)+16)) = aTs
	UX = w3
	goto ahC
j:
	aTO = *(*int32)(unsafe.Add(a, uint32(au)+1756))
	if aTO != 0 {
		goto ahQ
	}
ahR:
	*(*int32)(unsafe.Add(a, uint32(w4)+16)) = aTs
	goto ahB
ahF:
	Uy = w5 + 4
	if uint32(Uy) < uint32(hE) {
		fO = fN
		goto N
	}
	if uint32(Uy) < uint32(hE+Uw<<2) {
		w5 = Uy
		goto ahE
	}
	fO = fN
	goto N
ahH:
	b8n = *(*int32)(unsafe.Add(a, uint32(w6)+64))
	if uint32(UB) < uint32(aTy+b8n<<2) {
		aTz = UA
		UF = UB
		aTA = w6
		goto ahL
	}
	goto ahI
ahK:
	UE = w7 + 4
	if uint32(UE) < uint32(hE) {
		fO = fN
		goto N
	}
	if uint32(UE) < uint32(aTv) {
		w7 = UE
		goto ahJ
	}
	fO = fN
	goto N
ahM:
	UH = ob
	w8 = ob
ahS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(UH)))
	m.StepsLeft = b - 1
	Fn3495(m, bp, ek, 0, base.B2i32(aTr == 2))
	a = m.M
	b = m.StepsLeft
	b8s = *(*int32)(unsafe.Add(a, uint32(bp)+64))
	if b8s != 0 {
		goto ahT
	}
	UI = *(*int32)(unsafe.Add(a, uint32(ek)))
	aTC = *(*int32)(unsafe.Add(a, uint32(UI)+uint32(_consts[145])))
	if aTC != 0 {
		goto ahU
	}
ahV:
	if bp != 0 {
		goto ahW
	}
ahX:
	b8G = *(*int32)(unsafe.Add(a, uint32(UI)+176))
	*(*int32)(unsafe.Add(a, uint32(UI)+176)) = b8G + 1
	UM = w8
ahY:
	aTK = UH + 4
	if uint32(aTK) < uint32(ob+aTB<<2) {
		UH = aTK
		w8 = UM
		goto ahS
	}
	b8H = *(*int32)(unsafe.Add(a, uint32(au)+1752))
	aTL = UM
	aTM = b8H
	goto ahN
ahT:
	*(*int32)(unsafe.Add(a, uint32(w8))) = bp
	UM = w8 + 4
	goto ahY
ahU:
	m.StepsLeft = b - 1
	m.T0[aTC].(func(*base.Module, int32, int32))(m, ek, bp)
	a = m.M
	b = m.StepsLeft
	goto ahV
ahW:
	UJ = *(*int32)(unsafe.Add(a, uint32(bp)+60))
	aTD = 0
	if base.B2i32(UJ == bp+72)|base.B2i32(UJ == aTD) == aTD {
		goto ahZ
	}
ah0:
	w9 = *(*int32)(unsafe.Add(a, uint32(bp)+32))
	if w9 != 0 {
		goto ah1
	}
ah2:
	m.StepsLeft = b - 1
	Fn1062(m, bp)
	a = m.M
	b = m.StepsLeft
	goto ahX
ahZ:
	b8t = *(*int32)(unsafe.Add(a, uint32(bp)+56))
	b8u = *(*int32)(unsafe.Add(a, uint32(bp)+68))
	b8v = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b8t)+48)), base.Ui32(b8u<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, UJ)
	a = m.M
	b = m.StepsLeft
	goto ah0
ah1:
	b8w = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+24)))
	aTE = 32 - b8w
	aTF = int32(1) << (uint(aTE) % 32)
	UK = aTF << 2
	aTG = aTF
	UL = 0
ah3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8x = *(*int32)(unsafe.Add(a, uint32(w9+UL)))
	if uint32(b8x) < 2 {
		goto kL
	}
	hF = w9 + UK
	aTH = *(*int32)(unsafe.Add(a, uint32(hF+44)))
	switch aTH {
	case 0, 4:
		goto ah4
	default:
	}
	b8y = *(*int32)(unsafe.Add(a, uint32(hF+40)))
	b8z = *(*int32)(unsafe.Add(a, uint32(hF+52)))
	b8A = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b8y)+48)), base.Ui32(b8z<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, aTH)
	a = m.M
	b = m.StepsLeft
ah4:
	aTI = *(*int32)(unsafe.Add(a, uint32(hF+24)))
	if aTI == 0 {
		goto kL
	}
	b8B = *(*int32)(unsafe.Add(a, uint32(hF+8)))
	b8C = int32(*(*uint8)(unsafe.Add(a, uint32(hF+16))))
	b8D = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b8B)+48)), base.Ui32(int32(12)<<(uint(32-b8C)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, aTI)
	a = m.M
	b = m.StepsLeft
kL:
	aTJ = aTG - 1
	if aTJ != 0 {
		UK = UK + 56
		aTG = aTJ
		UL = UL + 4
		goto ah3
	}
	b8E = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	b8F = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b8E)+48)), base.Ui32(int32(60)<<(uint(aTE)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, w9)
	a = m.M
	b = m.StepsLeft
	goto ah2
ahO:
	m.StepsLeft = b - 1
	m.T0[aTN].(func(*base.Module, int32, int32))(m, ek, au)
	a = m.M
	b = m.StepsLeft
	goto ahP
ahQ:
	UO = *(*int32)(unsafe.Add(a, uint32(au)+1752))
	aTP = aTO << 2
	UP = UO
	UQ = 1
	UR = aTP - 4
	xa = UO
ah5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(UP)))
	m.StepsLeft = b - 1
	Fn3495(m, bq, ek, base.B2i32(UR == 0)&UQ, base.B2i32(aTr == 2))
	a = m.M
	b = m.StepsLeft
	b8K = *(*int32)(unsafe.Add(a, uint32(bq)+64))
	if b8K != 0 {
		goto ah6
	}
	US = *(*int32)(unsafe.Add(a, uint32(ek)))
	aTQ = *(*int32)(unsafe.Add(a, uint32(US)+uint32(_consts[145])))
	if aTQ != 0 {
		goto ah7
	}
ah8:
	if bq != 0 {
		goto ah9
	}
aia:
	b8Y = *(*int32)(unsafe.Add(a, uint32(US)+176))
	*(*int32)(unsafe.Add(a, uint32(US)+176)) = b8Y + 1
	aTY = UQ
	UW = xa
aib:
	aTZ = 4
	aT0 = UP + aTZ
	if uint32(aT0) < uint32(UO+aTP) {
		UP = aT0
		UQ = aTY
		UR = UR - aTZ
		xa = UW
		goto ah5
	}
	b8Z = *(*int32)(unsafe.Add(a, uint32(au)+1752))
	*(*int32)(unsafe.Add(a, uint32(au)+1756)) = (UW - b8Z) >> 2
	goto ahR
ah6:
	*(*int32)(unsafe.Add(a, uint32(xa))) = bq
	aTY = 0
	UW = xa + 4
	goto aib
ah7:
	m.StepsLeft = b - 1
	m.T0[aTQ].(func(*base.Module, int32, int32))(m, ek, bq)
	a = m.M
	b = m.StepsLeft
	goto ah8
ah9:
	UT = *(*int32)(unsafe.Add(a, uint32(bq)+60))
	aTR = 0
	if base.B2i32(UT == bq+72)|base.B2i32(UT == aTR) == aTR {
		goto aic
	}
aid:
	xb = *(*int32)(unsafe.Add(a, uint32(bq)+32))
	if xb != 0 {
		goto aie
	}
aif:
	m.StepsLeft = b - 1
	Fn1062(m, bq)
	a = m.M
	b = m.StepsLeft
	goto aia
aic:
	b8L = *(*int32)(unsafe.Add(a, uint32(bq)+56))
	b8M = *(*int32)(unsafe.Add(a, uint32(bq)+68))
	b8N = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b8L)+48)), base.Ui32(b8M<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, UT)
	a = m.M
	b = m.StepsLeft
	goto aid
aie:
	b8O = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+24)))
	aTS = 32 - b8O
	aTT = int32(1) << (uint(aTS) % 32)
	UU = aTT << 2
	aTU = aTT
	UV = 0
aig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8P = *(*int32)(unsafe.Add(a, uint32(xb+UV)))
	if uint32(b8P) < 2 {
		goto kM
	}
	hG = xb + UU
	aTV = *(*int32)(unsafe.Add(a, uint32(hG+44)))
	switch aTV {
	case 0, 4:
		goto aih
	default:
	}
	b8Q = *(*int32)(unsafe.Add(a, uint32(hG+40)))
	b8R = *(*int32)(unsafe.Add(a, uint32(hG+52)))
	b8S = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b8Q)+48)), base.Ui32(b8R<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, aTV)
	a = m.M
	b = m.StepsLeft
aih:
	aTW = *(*int32)(unsafe.Add(a, uint32(hG+24)))
	if aTW == 0 {
		goto kM
	}
	b8T = *(*int32)(unsafe.Add(a, uint32(hG+8)))
	b8U = int32(*(*uint8)(unsafe.Add(a, uint32(hG+16))))
	b8V = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b8T)+48)), base.Ui32(int32(12)<<(uint(32-b8U)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, aTW)
	a = m.M
	b = m.StepsLeft
kM:
	aTX = aTU - 1
	if aTX != 0 {
		UU = UU + 56
		aTU = aTX
		UV = UV + 4
		goto aig
	}
	b8W = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	b8X = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b8W)+48)), base.Ui32(int32(60)<<(uint(aTS)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, xb)
	a = m.M
	b = m.StepsLeft
	goto aif
eN:
	U7 = U6
	goto ahy
eM:
	U3 = cs + 4
aii:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U4 = *(*int32)(unsafe.Add(a, uint32(U3)))
	b83 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(U3))), base.Ui32(U4), base.Ui32(U1)))
	if U4 != b83 {
		goto aii
	}
	U5 = 0
	if base.B2i32(aUk == U5)|base.B2i32(aUj == U5) == U5 {
		goto aij
	}
aik:
	xe = 0
	if base.B2i32(b81 == xe)&base.B2i32(xe <= U4) != 0 {
		U6 = xe
		goto eN
	}
	b84 = base.AtomicNotify(m, U3, int32(0), int32(1))
	U6 = xe
	goto eN
kK:
	if aUj != 0 {
		goto ail
	}
aim:
	aUo = aUm << 1 & (xc << 29) >> 31 & 2147483647
	aUp = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	U0 = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	*(*int32)(unsafe.Add(a, uint32(aUp))) = U0
	if U0 == aUl+124 {
		U1 = aUo
		U2 = xd
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(U0-4))) = aUp
	U1 = aUo
	U2 = xd
	goto eM
ail:
	*(*int32)(unsafe.Add(a, uint32(xd)+80)) = cs + 16
	goto aim
aij:
	*(*int32)(unsafe.Add(a, uint32(U2)+80)) = 0
	goto aik
ahr:
	b85 = *(*int32)(unsafe.Add(a, uint32(aX)+2384))
	b86 = int32(*(*uint8)(unsafe.Add(a, uint32(b85+aUq-1))))
	aUr = b86
	goto ahs
ain:
	aUA = *(*int32)(unsafe.Add(a, uint32(aX)+2388))
	if aUA == 0 {
		goto aio
	}
	aUI = aUA
aip:
	b9q = *(*int32)(unsafe.Add(a, uint32(aX)+2384))
	b9r = int32(*(*uint8)(unsafe.Add(a, uint32(b9q+aUI-1))))
	xt = b9r
eO:
	hI = xt & 255
	b9s = m.G0
	oe = b9s - 16
	m.G0 = oe
	m.StepsLeft = b - 1
	b9t = Fn914(m, 25349928, oe)
	a = m.M
	b = m.StepsLeft
	if uint32(hI) < 127 {
		goto aiq
	}
	m.StepsLeft = b - 1
	Fn10874(m, hI, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
air:
	aUz = 0
	m.StepsLeft = b - 1
	Fn10874(m, aUz, aUz)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ais:
	aUy = 0
	m.StepsLeft = b - 1
	Fn10874(m, aUy, aUy)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aht:
	cA6 = int64(*(*int32)(unsafe.Add(a, uint32(oc)+8)))
	cA7 = *(*int64)(unsafe.Add(a, uint32(oc)))
	bgD = cA6 + cA7*1000000000
	aUs = A - -64 + hH<<3
	adV = *(*int64)(unsafe.Add(a, uint32(aUs)))
	if uint64(bgD) < uint64(adV) {
		goto ait
	}
	CN = bgD
aiu:
	if hH != 0 {
		goto aiv
	}
	*(*int64)(unsafe.Add(a, uint32(A)+1088)) = CN
	aUu = *(*int32)(unsafe.Add(a, uint32(A)+2244))
	if aUu == 0 {
		goto air
	}
	*(*int32)(unsafe.Add(a, uint32(A)+2244)) = aUu - 1
	cA8 = *(*int64)(unsafe.Add(a, uint32(A)+64))
	adW = cA8
aiw:
	bgE = 9223372036854775807
	CO = CN - adW
	if uint64(bgE) <= uint64(CO) {
		goto aix
	}
	bgF = CO
aiy:
	if 0 < CO {
		goto aiz
	}
	bgG = CO
aiA:
	if uint64(adW) < uint64(CN) {
		goto aiB
	}
	adX = bgG
aiC:
	aUv = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if aUv != 0 {
		goto aiD
	}
aiE:
	*(*int64)(unsafe.Add(a, uint32(aUs))) = 0
	aUx = A + hH<<3
	cBa = *(*int64)(unsafe.Add(a, uint32(aUx)+1104))
	*(*int64)(unsafe.Add(a, uint32(aUx)+1104)) = cBa + adX
	m.G0 = oc + 16
	goto ain
ait:
	b89 = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+2308)) = uint8(b89)
	CN = adV
	goto aiu
aiv:
	aUt = *(*int32)(unsafe.Add(a, uint32(A)+2244))
	if aUt == 0 {
		goto ais
	}
	*(*int32)(unsafe.Add(a, uint32(A)+2244)) = aUt - 1
	adW = adV
	goto aiw
aix:
	bgF = bgE
	goto aiy
aiz:
	bgG = int64(-9223372036854775807 - 1)
	goto aiA
aiB:
	adX = bgF
	goto aiC
aiD:
	b9a = *(*int32)(unsafe.Add(a, uint32(A)+48))
	aUw = b9a + aUv*2176 + hH<<3 - 2072
	cA9 = *(*int64)(unsafe.Add(a, uint32(aUw)))
	*(*int64)(unsafe.Add(a, uint32(aUw))) = cA9 + adX
	goto aiE
aio:
	U9 = 127
	aUB = *(*int32)(unsafe.Add(a, uint32(aX)+2404))
	if aUB == 0 {
		xt = U9
		goto eO
	}
	b9b = *(*int32)(unsafe.Add(a, uint32(aX)+2400))
	b9c = int32(*(*uint8)(unsafe.Add(a, uint32(b9b+aUB-1))))
	if b9c != 128 {
		xt = U9
		goto eO
	}
	b9d = m.G0
	b8 = b9d - 16
	m.G0 = b8
	aUC = *(*int32)(unsafe.Add(a, uint32(A)+2260))
	if aUC != 0 {
		goto aiF
	}
	aUF = 0
	m.StepsLeft = b - 1
	Fn10874(m, aUF, aUF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aiG:
	aUH = *(*int32)(unsafe.Add(a, uint32(aX)+2388))
	if aUH == 0 {
		xt = U9
		goto eO
	}
	aUI = aUH
	goto aip
kN:
	m.StepsLeft = b - 1
	Fn10874(m, aUG, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aiF:
	Va = aUC - 1
	*(*int32)(unsafe.Add(a, uint32(A)+2260)) = Va
	if Va == 0 {
		goto kO
	}
	Vb = Va
aiH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9e = *(*int32)(unsafe.Add(a, uint32(A)+2256))
	Vc = int32(*(*uint8)(unsafe.Add(a, uint32(b9e+Vb-1))))
	if uint32((Vc-127)&255) < 2 {
		goto kO
	}
	*(*int32)(unsafe.Add(a, uint32(A)+2260)) = Vb - 1
	if Vc != 0 {
		goto aiI
	}
	bgH = *(*int64)(unsafe.Add(a, uint32(A)+1088))
	m.StepsLeft = b - 1
	b9f = Fn914(m, 25349928, b8)
	a = m.M
	b = m.StepsLeft
	cBb = *(*int64)(unsafe.Add(a, uint32(A)+1096))
	bgI = 9223372036854775807
	cBc = int64(*(*int32)(unsafe.Add(a, uint32(b8)+8)))
	cBd = *(*int64)(unsafe.Add(a, uint32(b8)))
	bgJ = cBc + cBd*1000000000
	CP = bgJ - bgH
	if uint64(bgI) <= uint64(CP) {
		goto aiJ
	}
	bgK = CP
aiK:
	if 0 < CP {
		goto aiL
	}
	bgL = CP
aiM:
	if uint64(bgH) < uint64(bgJ) {
		goto aiN
	}
	bgM = bgL
aiO:
	*(*int64)(unsafe.Add(a, uint32(A)+1096)) = cBb + bgM
	aUD = *(*int32)(unsafe.Add(a, uint32(A)+2244))
	if aUD == 0 {
		goto aiP
	}
	b9i = *(*int32)(unsafe.Add(a, uint32(A)+2240))
	b9j = int32(*(*uint8)(unsafe.Add(a, uint32(b9i+aUD-1))))
	m.StepsLeft = b - 1
	b9k = Fn914(m, 25349928, b8)
	a = m.M
	b = m.StepsLeft
	cBg = int64(*(*int32)(unsafe.Add(a, uint32(b8)+8)))
	cBh = *(*int64)(unsafe.Add(a, uint32(b8)))
	adY = cBg + cBh*1000000000
	od = *(*int32)(unsafe.Add(a, uint32(A)+2244))
	if b9j == 127 {
		goto aiQ
	}
	if od == 0 {
		goto aiR
	}
	b9l = *(*int32)(unsafe.Add(a, uint32(A)+2240))
	Vd = int32(*(*uint8)(unsafe.Add(a, uint32(b9l+od-1))))
	if 127 <= uint32(Vd) {
		aUG = Vd
		goto kN
	}
	bgN = *(*int64)(unsafe.Add(a, uint32(A - -64 + Vd<<3)))
	if uint64(bgN) <= uint64(adY) {
		goto aiS
	}
	b9m = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+2308)) = uint8(b9m)
	xs = od
	CQ = bgN
eP:
	b9n = *(*int32)(unsafe.Add(a, uint32(A)+2240))
	b9o = 0
	*(*uint8)(unsafe.Add(a, uint32(b9n+xs))) = uint8(b9o)
	*(*int64)(unsafe.Add(a, uint32(A)+64)) = CQ
	b9p = *(*int32)(unsafe.Add(a, uint32(A)+2244))
	*(*int32)(unsafe.Add(a, uint32(A)+2244)) = b9p + 1
aiT:
	aUE = *(*int32)(unsafe.Add(a, uint32(A)+2260))
	if aUE != 0 {
		Vb = aUE
		goto aiH
	}
kO:
	m.G0 = b8 + 16
	goto aiG
aiI:
	m.StepsLeft = b - 1
	Fn3730(m, A, Vc)
	a = m.M
	b = m.StepsLeft
	goto aiT
aiJ:
	bgK = bgI
	goto aiK
aiL:
	bgL = int64(-9223372036854775807 - 1)
	goto aiM
aiN:
	bgM = bgK
	goto aiO
aiP:
	m.StepsLeft = b - 1
	b9g = Fn914(m, 25349928, b8)
	a = m.M
	b = m.StepsLeft
	cBe = int64(*(*int32)(unsafe.Add(a, uint32(b8)+8)))
	cBf = *(*int64)(unsafe.Add(a, uint32(b8)))
	b9h = *(*int32)(unsafe.Add(a, uint32(A)+2244))
	xs = b9h
	CQ = cBe + cBf*1000000000
	goto eP
aiQ:
	xs = od
	CQ = adY
	goto eP
aiR:
	aUG = 127
	goto kN
aiS:
	xs = od
	CQ = adY
	goto eP
aiU:
	b9w = *(*int32)(unsafe.Add(a, uint32(aX)+2388))
	if b9w != 0 {
		goto a2
	}
	aUR = *(*int32)(unsafe.Add(a, uint32(aX)+2404))
	if aUR == 0 {
		goto a2
	}
	b9x = *(*int32)(unsafe.Add(a, uint32(aX)+2400))
	b9y = int32(*(*uint8)(unsafe.Add(a, uint32(b9x+aUR-1))))
	if b9y != 128 {
		goto a2
	}
	b9z = m.G0
	b9 = b9z - 16
	m.G0 = b9
	aUS = *(*int32)(unsafe.Add(a, uint32(A)+2260))
	if aUS != 0 {
		goto aiV
	}
	aUV = 0
	m.StepsLeft = b - 1
	Fn10874(m, aUV, aUV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aiW:
	aUQ = 0
	m.StepsLeft = b - 1
	Fn10874(m, aUQ, aUQ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aiX:
	aUP = 0
	m.StepsLeft = b - 1
	Fn10874(m, aUP, aUP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aiq:
	cBi = int64(*(*int32)(unsafe.Add(a, uint32(oe)+8)))
	cBj = *(*int64)(unsafe.Add(a, uint32(oe)))
	bgO = cBi + cBj*1000000000
	aUJ = A - -64 + hI<<3
	adZ = *(*int64)(unsafe.Add(a, uint32(aUJ)))
	if uint64(bgO) < uint64(adZ) {
		goto aiY
	}
	CR = bgO
aiZ:
	if hI != 0 {
		goto ai0
	}
	*(*int64)(unsafe.Add(a, uint32(A)+1088)) = CR
	aUL = *(*int32)(unsafe.Add(a, uint32(A)+2244))
	if aUL == 0 {
		goto aiW
	}
	*(*int32)(unsafe.Add(a, uint32(A)+2244)) = aUL - 1
	cBk = *(*int64)(unsafe.Add(a, uint32(A)+64))
	ad0 = cBk
ai1:
	bgP = 9223372036854775807
	CS = CR - ad0
	if uint64(bgP) <= uint64(CS) {
		goto ai2
	}
	bgQ = CS
ai3:
	if 0 < CS {
		goto ai4
	}
	bgR = CS
ai5:
	if uint64(ad0) < uint64(CR) {
		goto ai6
	}
	ad1 = bgR
ai7:
	aUM = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if aUM != 0 {
		goto ai8
	}
ai9:
	*(*int64)(unsafe.Add(a, uint32(aUJ))) = 0
	aUO = A + hI<<3
	cBm = *(*int64)(unsafe.Add(a, uint32(aUO)+1104))
	*(*int64)(unsafe.Add(a, uint32(aUO)+1104)) = cBm + ad1
	m.G0 = oe + 16
	goto aiU
aiY:
	b9u = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+2308)) = uint8(b9u)
	CR = adZ
	goto aiZ
ai0:
	aUK = *(*int32)(unsafe.Add(a, uint32(A)+2244))
	if aUK == 0 {
		goto aiX
	}
	*(*int32)(unsafe.Add(a, uint32(A)+2244)) = aUK - 1
	ad0 = adZ
	goto ai1
ai2:
	bgQ = bgP
	goto ai3
ai4:
	bgR = int64(-9223372036854775807 - 1)
	goto ai5
ai6:
	ad1 = bgQ
	goto ai7
ai8:
	b9v = *(*int32)(unsafe.Add(a, uint32(A)+48))
	aUN = b9v + aUM*2176 + hI<<3 - 2072
	cBl = *(*int64)(unsafe.Add(a, uint32(aUN)))
	*(*int64)(unsafe.Add(a, uint32(aUN))) = cBl + ad1
	goto ai9
a2:
	*(*int32)(unsafe.Add(a, uint32(aX)+3260)) = 6
	aUX = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+3238)))
	if aUX == 1 {
		goto aja
	}
ajb:
	if aUX != 0 {
		u = aX
		Vi = xf
		Vj = xg
		Vk = xh
		el = xi
		Vl = xj
		Vm = xk
		Vn = xl
		Vo = xm
		Vp = xn
		Vq = U8
		Vr = xo
		Vs = xp
		Vt = xq
		Vu = xr
		goto gL
	}
	ac = aX
	XC = xf
	XD = xg
	XE = xh
	bc = xi
	XF = xj
	XG = xk
	XH = xl
	XI = xm
	XJ = xn
	XK = U8
	XL = xo
	XM = xp
	XN = xq
	XO = xr
	goto bL
kP:
	m.StepsLeft = b - 1
	Fn10874(m, aUW, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aiV:
	Ve = aUS - 1
	*(*int32)(unsafe.Add(a, uint32(A)+2260)) = Ve
	if Ve == 0 {
		goto kQ
	}
	Vf = Ve
ajc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9A = *(*int32)(unsafe.Add(a, uint32(A)+2256))
	Vg = int32(*(*uint8)(unsafe.Add(a, uint32(b9A+Vf-1))))
	if uint32((Vg-127)&255) < 2 {
		goto kQ
	}
	*(*int32)(unsafe.Add(a, uint32(A)+2260)) = Vf - 1
	if Vg != 0 {
		goto ajd
	}
	bgS = *(*int64)(unsafe.Add(a, uint32(A)+1088))
	m.StepsLeft = b - 1
	b9B = Fn914(m, 25349928, b9)
	a = m.M
	b = m.StepsLeft
	cBn = *(*int64)(unsafe.Add(a, uint32(A)+1096))
	bgT = 9223372036854775807
	cBo = int64(*(*int32)(unsafe.Add(a, uint32(b9)+8)))
	cBp = *(*int64)(unsafe.Add(a, uint32(b9)))
	bgU = cBo + cBp*1000000000
	CT = bgU - bgS
	if uint64(bgT) <= uint64(CT) {
		goto aje
	}
	bgV = CT
ajf:
	if 0 < CT {
		goto ajg
	}
	bgW = CT
ajh:
	if uint64(bgS) < uint64(bgU) {
		goto aji
	}
	bgX = bgW
ajj:
	*(*int64)(unsafe.Add(a, uint32(A)+1096)) = cBn + bgX
	aUT = *(*int32)(unsafe.Add(a, uint32(A)+2244))
	if aUT == 0 {
		goto ajk
	}
	b9E = *(*int32)(unsafe.Add(a, uint32(A)+2240))
	b9F = int32(*(*uint8)(unsafe.Add(a, uint32(b9E+aUT-1))))
	m.StepsLeft = b - 1
	b9G = Fn914(m, 25349928, b9)
	a = m.M
	b = m.StepsLeft
	cBs = int64(*(*int32)(unsafe.Add(a, uint32(b9)+8)))
	cBt = *(*int64)(unsafe.Add(a, uint32(b9)))
	ad2 = cBs + cBt*1000000000
	of = *(*int32)(unsafe.Add(a, uint32(A)+2244))
	if b9F == 127 {
		goto ajl
	}
	if of == 0 {
		goto ajm
	}
	b9H = *(*int32)(unsafe.Add(a, uint32(A)+2240))
	Vh = int32(*(*uint8)(unsafe.Add(a, uint32(b9H+of-1))))
	if 127 <= uint32(Vh) {
		aUW = Vh
		goto kP
	}
	bgY = *(*int64)(unsafe.Add(a, uint32(A - -64 + Vh<<3)))
	if uint64(bgY) <= uint64(ad2) {
		goto ajn
	}
	b9I = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+2308)) = uint8(b9I)
	xu = of
	CU = bgY
eQ:
	b9J = *(*int32)(unsafe.Add(a, uint32(A)+2240))
	b9K = 0
	*(*uint8)(unsafe.Add(a, uint32(b9J+xu))) = uint8(b9K)
	*(*int64)(unsafe.Add(a, uint32(A)+64)) = CU
	b9L = *(*int32)(unsafe.Add(a, uint32(A)+2244))
	*(*int32)(unsafe.Add(a, uint32(A)+2244)) = b9L + 1
ajo:
	aUU = *(*int32)(unsafe.Add(a, uint32(A)+2260))
	if aUU != 0 {
		Vf = aUU
		goto ajc
	}
kQ:
	m.G0 = b9 + 16
	goto a2
ajd:
	m.StepsLeft = b - 1
	Fn3730(m, A, Vg)
	a = m.M
	b = m.StepsLeft
	goto ajo
aje:
	bgV = bgT
	goto ajf
ajg:
	bgW = int64(-9223372036854775807 - 1)
	goto ajh
aji:
	bgX = bgV
	goto ajj
ajk:
	m.StepsLeft = b - 1
	b9C = Fn914(m, 25349928, b9)
	a = m.M
	b = m.StepsLeft
	cBq = int64(*(*int32)(unsafe.Add(a, uint32(b9)+8)))
	cBr = *(*int64)(unsafe.Add(a, uint32(b9)))
	b9D = *(*int32)(unsafe.Add(a, uint32(A)+2244))
	xu = b9D
	CU = cBq + cBr*1000000000
	goto eQ
ajl:
	xu = of
	CU = ad2
	goto eQ
ajm:
	aUW = 127
	goto kP
ajn:
	xu = of
	CU = ad2
	goto eQ
aja:
	b9M = int32(*(*uint8)(unsafe.Add(a, uint32(xn)+32)))
	if b9M != 2 {
		bA = aX
		bB = xf
		bC = xg
		bD = xh
		a1 = xi
		bE = xj
		bF = xk
		bG = xl
		bH = xm
		bI = xo
		bJ = xp
		bK = xq
		bL = xr
		goto l
	}
	goto ajb
u0:
	b9R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[146])))
	b9S = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[147])))
	if b9R != b9S {
		goto u8
	}
	goto u1
u2:
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+4))
	if xw != 0 {
		goto ajp
	}
ajq:
	cab = *(*int32)(unsafe.Add(a, uint32(xv)+12))
	if cab != 0 {
		ar = av
		goto d
	}
	goto u3
ajp:
	b99 = *(*int32)(unsafe.Add(a, uint32(xv)))
	if b99 != xw {
		ar = av
		goto d
	}
	caa = *(*int32)(unsafe.Add(a, uint32(xw)+4))
	if caa != xw+16 {
		ar = av
		goto d
	}
	goto ajq
u5:
	cac = *(*int32)(unsafe.Add(a, uint32(xx)))
	if cac != xy {
		ar = av
		goto d
	}
	cad = *(*int32)(unsafe.Add(a, uint32(xy)+4))
	if cad != xy+16 {
		ar = av
		goto d
	}
	goto u6
u9:
	F = u + 144
	Vv = *(*int32)(unsafe.Add(a, uint32(u)+2388))
	if Vv == 0 {
		goto eR
	}
	cai = *(*int32)(unsafe.Add(a, uint32(u)+2384))
	caj = int32(*(*uint8)(unsafe.Add(a, uint32(cai+Vv-1))))
	if caj != 0 {
		goto eR
	}
	aUZ = Vv
ajr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cak = *(*int32)(unsafe.Add(a, uint32(u)+2400))
	cal = *(*int32)(unsafe.Add(a, uint32(u)+2404))
	cam = *(*int32)(unsafe.Add(a, uint32(u)+2384))
	aU0 = 1
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(cam+aUZ-aU0))))
	*(*uint8)(unsafe.Add(a, uint32(cak+cal))) = uint8(fP)
	can = *(*int32)(unsafe.Add(a, uint32(u)+2404))
	*(*int32)(unsafe.Add(a, uint32(u)+2404)) = can + aU0
	cao = m.G0
	og = cao - 16
	m.G0 = og
	m.StepsLeft = b - 1
	caq = Fn914(m, 25349928, og)
	a = m.M
	b = m.StepsLeft
	if uint32(fP) < 127 {
		goto ajs
	}
	m.StepsLeft = b - 1
	Fn10874(m, fP, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eR:
	cax = m.G0
	oh = cax - 16
	m.G0 = oh
	switch int32(-6) {
	case 0:
		goto ajt
	case 1:
		hJ = 128
		goto eS
	default:
	}
	aVa = *(*int32)(unsafe.Add(a, uint32(F)+2244))
	if aVa != 0 {
		goto aju
	}
	aVb = 127
ajv:
	caA = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	oi = caA
ajw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(oi) {
		goto ajx
	}
	aVc = oi << 4
	caB = int32(*(*uint8)(unsafe.Add(a, uint32(aVc)+uint32(_consts[61]))))
	if caB == aVb {
		hJ = oi
		goto eS
	}
	aVd = int32(*(*uint8)(unsafe.Add(a, uint32(aVc)+uint32(_consts[62]))))
	if aVd != 127 {
		oi = aVd
		goto ajw
	}
	m.StepsLeft = b - 1
	caC = Fn3719(m, 60)
	a = m.M
	b = m.StepsLeft
	aVe = 66
	aVf = *(*int32)(unsafe.Add(a, uint32(F)+2244))
	if aVf == 0 {
		Vw = aVe
		goto kR
	}
	caD = *(*int32)(unsafe.Add(a, uint32(F)+2240))
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(caD+aVf-1))))
	if base.B2i32(oj == 0)|base.B2i32(oj == 127) != 0 {
		Vw = aVe
		goto kR
	}
	if 127 <= uint32(oj) {
		goto ajy
	}
	caE = int32(*(*uint8)(unsafe.Add(a, uint32(oj<<4)+uint32(_consts[63]))))
	Vw = caE
kR:
	m.StepsLeft = b - 1
	caF = Fn3719(m, Vw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(oh)+4)) = caF
	*(*int32)(unsafe.Add(a, uint32(oh))) = caC
	m.StepsLeft = b - 1
	caG = Fn10873(m, 8451942, oh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = caG
	base.Wasm_trap_unreachable()
	for {
	}
ajz:
	cat = *(*int32)(unsafe.Add(a, uint32(u)+2400))
	cau = *(*int32)(unsafe.Add(a, uint32(u)+2404))
	cav = 128
	*(*uint8)(unsafe.Add(a, uint32(cat+cau))) = uint8(cav)
	caw = *(*int32)(unsafe.Add(a, uint32(u)+2404))
	*(*int32)(unsafe.Add(a, uint32(u)+2404)) = caw + 1
	goto eR
ajA:
	aU9 = *(*int32)(unsafe.Add(a, uint32(u)+2388))
	if aU9 != 0 {
		aUZ = aU9
		goto ajr
	}
	goto ajz
ajB:
	aU8 = 0
	m.StepsLeft = b - 1
	Fn10874(m, aU8, aU8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ajC:
	aU7 = 0
	m.StepsLeft = b - 1
	Fn10874(m, aU7, aU7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ajs:
	cBu = int64(*(*int32)(unsafe.Add(a, uint32(og)+8)))
	cBv = *(*int64)(unsafe.Add(a, uint32(og)))
	bgZ = cBu + cBv*1000000000
	aU1 = F - -64 + fP<<3
	ad3 = *(*int64)(unsafe.Add(a, uint32(aU1)))
	if uint64(bgZ) < uint64(ad3) {
		goto ajD
	}
	CV = bgZ
ajE:
	if fP != 0 {
		goto ajF
	}
	*(*int64)(unsafe.Add(a, uint32(F)+1088)) = CV
	aU3 = *(*int32)(unsafe.Add(a, uint32(F)+2244))
	if aU3 == 0 {
		goto ajB
	}
	*(*int32)(unsafe.Add(a, uint32(F)+2244)) = aU3 - 1
	cBw = *(*int64)(unsafe.Add(a, uint32(F)+64))
	ad4 = cBw
ajG:
	bg0 = 9223372036854775807
	CW = CV - ad4
	if uint64(bg0) <= uint64(CW) {
		goto ajH
	}
	bg1 = CW
ajI:
	if 0 < CW {
		goto ajJ
	}
	bg2 = CW
ajK:
	if uint64(ad4) < uint64(CV) {
		goto ajL
	}
	ad5 = bg2
ajM:
	aU4 = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if aU4 != 0 {
		goto ajN
	}
ajO:
	*(*int64)(unsafe.Add(a, uint32(aU1))) = 0
	aU6 = F + fP<<3
	cBy = *(*int64)(unsafe.Add(a, uint32(aU6)+1104))
	*(*int64)(unsafe.Add(a, uint32(aU6)+1104)) = cBy + ad5
	m.G0 = og + 16
	goto ajA
ajD:
	car = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+2308)) = uint8(car)
	CV = ad3
	goto ajE
ajF:
	aU2 = *(*int32)(unsafe.Add(a, uint32(F)+2244))
	if aU2 == 0 {
		goto ajC
	}
	*(*int32)(unsafe.Add(a, uint32(F)+2244)) = aU2 - 1
	ad4 = ad3
	goto ajG
ajH:
	bg1 = bg0
	goto ajI
ajJ:
	bg2 = int64(-9223372036854775807 - 1)
	goto ajK
ajL:
	ad5 = bg1
	goto ajM
ajN:
	cas = *(*int32)(unsafe.Add(a, uint32(F)+48))
	aU5 = cas + aU4*2176 + fP<<3 - 2072
	cBx = *(*int64)(unsafe.Add(a, uint32(aU5)))
	*(*int64)(unsafe.Add(a, uint32(aU5))) = cBx + ad5
	goto ajO
ajP:
	caH = m.G0
	em = caH - 16
	m.G0 = em
	aVg = *(*int32)(unsafe.Add(a, uint32(F)+2244))
	if aVg == 0 {
		goto ajQ
	}
	caK = *(*int32)(unsafe.Add(a, uint32(F)+2240))
	caL = int32(*(*uint8)(unsafe.Add(a, uint32(caK+aVg-1))))
	m.StepsLeft = b - 1
	caM = Fn914(m, 25349928, em)
	a = m.M
	b = m.StepsLeft
	cBB = int64(*(*int32)(unsafe.Add(a, uint32(em)+8)))
	cBC = *(*int64)(unsafe.Add(a, uint32(em)))
	ad6 = cBB + cBC*1000000000
	aVh = 127
	ok = *(*int32)(unsafe.Add(a, uint32(F)+2244))
	if caL == aVh {
		goto ajR
	}
	if ok == 0 {
		aVi = aVh
		goto kS
	}
	caN = *(*int32)(unsafe.Add(a, uint32(F)+2240))
	Vx = int32(*(*uint8)(unsafe.Add(a, uint32(caN+ok-1))))
	if 127 <= uint32(Vx) {
		aVi = Vx
		goto kS
	}
	bg3 = *(*int64)(unsafe.Add(a, uint32(F - -64 + Vx<<3)))
	if uint64(bg3) <= uint64(ad6) {
		goto ajS
	}
	caO = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+2308)) = uint8(caO)
	xz = ok
	CX = bg3
eT:
	caP = *(*int32)(unsafe.Add(a, uint32(F)+2240))
	*(*uint8)(unsafe.Add(a, uint32(caP+xz))) = uint8(hJ)
	caQ = *(*int32)(unsafe.Add(a, uint32(F)+2244))
	*(*int32)(unsafe.Add(a, uint32(F)+2244)) = caQ + 1
	if 127 <= uint32(hJ) {
		goto ajT
	}
	*(*int64)(unsafe.Add(a, uint32(F+hJ<<3)+64)) = CX
	m.G0 = em + 16
	caR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(u)+3188)), base.Ui32(int32(1))))
	aVj = *(*int32)(unsafe.Add(a, uint32(u)+112))
	aVk = aVj << 2
	ol = *(*int32)(unsafe.Add(a, uint32(u)+108))
	if aVj == 0 {
		om = ol
		goto kT
	}
	caS = *(*int32)(unsafe.Add(a, uint32(ol)))
	caT = *(*int32)(unsafe.Add(a, uint32(caS)+12))
	if caT != 0 {
		om = ol
		goto kT
	}
	Vy = aVk - 4
	aVl = ol
ajU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Vy == 0 {
		goto eU
	}
	aVm = 4
	Vz = aVl + aVm
	caU = *(*int32)(unsafe.Add(a, uint32(Vz)))
	caV = *(*int32)(unsafe.Add(a, uint32(caU)+12))
	if caV == 0 {
		Vy = Vy - aVm
		aVl = Vz
		goto ajU
	}
	om = Vz
kT:
	aVn = ol + aVk
	if om == aVn {
		goto eU
	}
	caW = *(*int32)(unsafe.Add(a, uint32(om)))
	fQ = caW
	aVo = om
ajV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	caX = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+16)))
	if caX != 1 {
		goto ajW
	}
ajX:
	xA = aVo + 4
ajY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aVn == xA {
		goto eU
	}
	aVp = *(*int32)(unsafe.Add(a, uint32(xA)))
	aVq = xA + 4
	ca1 = *(*int32)(unsafe.Add(a, uint32(aVp)+12))
	if ca1 == 0 {
		xA = aVq
		goto ajY
	}
	fQ = aVp
	aVo = aVq - 4
	goto ajV
ajx:
	m.StepsLeft = b - 1
	Fn10874(m, oi, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	m.G0 = oh + 16
	goto ajP
ajt:
	hJ = 127
	goto eS
aju:
	cay = *(*int32)(unsafe.Add(a, uint32(F)+2240))
	caz = int32(*(*uint8)(unsafe.Add(a, uint32(cay+aVa-1))))
	aVb = caz
	goto ajv
ajy:
	m.StepsLeft = b - 1
	Fn10874(m, oj, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ajT:
	m.StepsLeft = b - 1
	Fn10874(m, hJ, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kS:
	m.StepsLeft = b - 1
	Fn10874(m, aVi, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ajQ:
	m.StepsLeft = b - 1
	caI = Fn914(m, 25349928, em)
	a = m.M
	b = m.StepsLeft
	cBz = int64(*(*int32)(unsafe.Add(a, uint32(em)+8)))
	cBA = *(*int64)(unsafe.Add(a, uint32(em)))
	caJ = *(*int32)(unsafe.Add(a, uint32(F)+2244))
	xz = caJ
	CX = cBz + cBA*1000000000
	goto eT
ajR:
	xz = ok
	CX = ad6
	goto eT
ajS:
	xz = ok
	CX = ad6
	goto eT
eU:
	aVr = 1
	ca2 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(u)+3188)), base.Ui32(aVr)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18]))) = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[22]))) = uint8(aVr)
	aVs = *(*int32)(unsafe.Add(a, uint32(u)+2388))
	if aVs != 0 {
		goto ajZ
	}
	aVt = 127
aj0:
	hK = aVt & 255
	ca5 = m.G0
	on = ca5 - 16
	m.G0 = on
	m.StepsLeft = b - 1
	ca6 = Fn914(m, 25349928, on)
	a = m.M
	b = m.StepsLeft
	if uint32(hK) < 127 {
		goto aj1
	}
	m.StepsLeft = b - 1
	Fn10874(m, hK, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj2:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8615610
	base.Wasm_trap_unreachable()
	for {
	}
aj3:
	goto aj2
ajW:
	caY = *(*int32)(unsafe.Add(a, uint32(fQ)+2336))
	if caY != 1 {
		goto aj3
	}
	*(*int32)(unsafe.Add(a, uint32(fQ)+2336)) = 0
	caZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23])))
	if caZ != 0 {
		goto aj4
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23]))) = fQ
aj5:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[29]))) = fQ
	goto ajX
aj4:
	ca0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(ca0)+2336)) = fQ
	goto aj5
ajZ:
	ca3 = *(*int32)(unsafe.Add(a, uint32(u)+2384))
	ca4 = int32(*(*uint8)(unsafe.Add(a, uint32(ca3+aVs-1))))
	aVt = ca4
	goto aj0
aj6:
	ca9 = *(*int32)(unsafe.Add(a, uint32(u)+2388))
	if ca9 != 0 {
		goto a3
	}
	aVC = *(*int32)(unsafe.Add(a, uint32(u)+2404))
	if aVC == 0 {
		goto a3
	}
	cba = *(*int32)(unsafe.Add(a, uint32(u)+2400))
	cbb = int32(*(*uint8)(unsafe.Add(a, uint32(cba+aVC-1))))
	if cbb != 128 {
		goto a3
	}
	cbc = m.G0
	ca = cbc - 16
	m.G0 = ca
	aVD = *(*int32)(unsafe.Add(a, uint32(F)+2260))
	if aVD != 0 {
		goto aj7
	}
	aVG = 0
	m.StepsLeft = b - 1
	Fn10874(m, aVG, aVG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj8:
	aVB = 0
	m.StepsLeft = b - 1
	Fn10874(m, aVB, aVB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj9:
	aVA = 0
	m.StepsLeft = b - 1
	Fn10874(m, aVA, aVA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj1:
	cBD = int64(*(*int32)(unsafe.Add(a, uint32(on)+8)))
	cBE = *(*int64)(unsafe.Add(a, uint32(on)))
	bg4 = cBD + cBE*1000000000
	aVu = F - -64 + hK<<3
	ad7 = *(*int64)(unsafe.Add(a, uint32(aVu)))
	if uint64(bg4) < uint64(ad7) {
		goto aka
	}
	CY = bg4
akb:
	if hK != 0 {
		goto akc
	}
	*(*int64)(unsafe.Add(a, uint32(F)+1088)) = CY
	aVw = *(*int32)(unsafe.Add(a, uint32(F)+2244))
	if aVw == 0 {
		goto aj8
	}
	*(*int32)(unsafe.Add(a, uint32(F)+2244)) = aVw - 1
	cBF = *(*int64)(unsafe.Add(a, uint32(F)+64))
	ad8 = cBF
akd:
	bg5 = 9223372036854775807
	CZ = CY - ad8
	if uint64(bg5) <= uint64(CZ) {
		goto ake
	}
	bg6 = CZ
akf:
	if 0 < CZ {
		goto akg
	}
	bg7 = CZ
akh:
	if uint64(ad8) < uint64(CY) {
		goto aki
	}
	ad9 = bg7
akj:
	aVx = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if aVx != 0 {
		goto akk
	}
akl:
	*(*int64)(unsafe.Add(a, uint32(aVu))) = 0
	aVz = F + hK<<3
	cBH = *(*int64)(unsafe.Add(a, uint32(aVz)+1104))
	*(*int64)(unsafe.Add(a, uint32(aVz)+1104)) = cBH + ad9
	m.G0 = on + 16
	goto aj6
aka:
	ca7 = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+2308)) = uint8(ca7)
	CY = ad7
	goto akb
akc:
	aVv = *(*int32)(unsafe.Add(a, uint32(F)+2244))
	if aVv == 0 {
		goto aj9
	}
	*(*int32)(unsafe.Add(a, uint32(F)+2244)) = aVv - 1
	ad8 = ad7
	goto akd
ake:
	bg6 = bg5
	goto akf
akg:
	bg7 = int64(-9223372036854775807 - 1)
	goto akh
aki:
	ad9 = bg6
	goto akj
akk:
	ca8 = *(*int32)(unsafe.Add(a, uint32(F)+48))
	aVy = ca8 + aVx*2176 + hK<<3 - 2072
	cBG = *(*int64)(unsafe.Add(a, uint32(aVy)))
	*(*int64)(unsafe.Add(a, uint32(aVy))) = cBG + ad9
	goto akl
a3:
	goto va
kU:
	m.StepsLeft = b - 1
	Fn10874(m, aVH, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj7:
	VA = aVD - 1
	*(*int32)(unsafe.Add(a, uint32(F)+2260)) = VA
	if VA == 0 {
		goto kV
	}
	VB = VA
akm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cbd = *(*int32)(unsafe.Add(a, uint32(F)+2256))
	VC = int32(*(*uint8)(unsafe.Add(a, uint32(cbd+VB-1))))
	if uint32((VC-127)&255) < 2 {
		goto kV
	}
	*(*int32)(unsafe.Add(a, uint32(F)+2260)) = VB - 1
	if VC != 0 {
		goto akn
	}
	bg8 = *(*int64)(unsafe.Add(a, uint32(F)+1088))
	m.StepsLeft = b - 1
	cbe = Fn914(m, 25349928, ca)
	a = m.M
	b = m.StepsLeft
	cBI = *(*int64)(unsafe.Add(a, uint32(F)+1096))
	bg9 = 9223372036854775807
	cBJ = int64(*(*int32)(unsafe.Add(a, uint32(ca)+8)))
	cBK = *(*int64)(unsafe.Add(a, uint32(ca)))
	bha = cBJ + cBK*1000000000
	C0 = bha - bg8
	if uint64(bg9) <= uint64(C0) {
		goto ako
	}
	bhb = C0
akp:
	if 0 < C0 {
		goto akq
	}
	bhc = C0
akr:
	if uint64(bg8) < uint64(bha) {
		goto aks
	}
	bhd = bhc
akt:
	*(*int64)(unsafe.Add(a, uint32(F)+1096)) = cBI + bhd
	aVE = *(*int32)(unsafe.Add(a, uint32(F)+2244))
	if aVE == 0 {
		goto aku
	}
	cbh = *(*int32)(unsafe.Add(a, uint32(F)+2240))
	cbi = int32(*(*uint8)(unsafe.Add(a, uint32(cbh+aVE-1))))
	m.StepsLeft = b - 1
	cbj = Fn914(m, 25349928, ca)
	a = m.M
	b = m.StepsLeft
	cBN = int64(*(*int32)(unsafe.Add(a, uint32(ca)+8)))
	cBO = *(*int64)(unsafe.Add(a, uint32(ca)))
	aea = cBN + cBO*1000000000
	oo = *(*int32)(unsafe.Add(a, uint32(F)+2244))
	if cbi == 127 {
		goto akv
	}
	if oo == 0 {
		goto akw
	}
	cbk = *(*int32)(unsafe.Add(a, uint32(F)+2240))
	VD = int32(*(*uint8)(unsafe.Add(a, uint32(cbk+oo-1))))
	if 127 <= uint32(VD) {
		aVH = VD
		goto kU
	}
	bhe = *(*int64)(unsafe.Add(a, uint32(F - -64 + VD<<3)))
	if uint64(bhe) <= uint64(aea) {
		goto akx
	}
	cbl = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+2308)) = uint8(cbl)
	xB = oo
	C1 = bhe
eV:
	cbm = *(*int32)(unsafe.Add(a, uint32(F)+2240))
	cbn = 0
	*(*uint8)(unsafe.Add(a, uint32(cbm+xB))) = uint8(cbn)
	*(*int64)(unsafe.Add(a, uint32(F)+64)) = C1
	cbo = *(*int32)(unsafe.Add(a, uint32(F)+2244))
	*(*int32)(unsafe.Add(a, uint32(F)+2244)) = cbo + 1
aky:
	aVF = *(*int32)(unsafe.Add(a, uint32(F)+2260))
	if aVF != 0 {
		VB = aVF
		goto akm
	}
kV:
	m.G0 = ca + 16
	goto a3
akn:
	m.StepsLeft = b - 1
	Fn3730(m, F, VC)
	a = m.M
	b = m.StepsLeft
	goto aky
ako:
	bhb = bg9
	goto akp
akq:
	bhc = int64(-9223372036854775807 - 1)
	goto akr
aks:
	bhd = bhb
	goto akt
aku:
	m.StepsLeft = b - 1
	cbf = Fn914(m, 25349928, ca)
	a = m.M
	b = m.StepsLeft
	cBL = int64(*(*int32)(unsafe.Add(a, uint32(ca)+8)))
	cBM = *(*int64)(unsafe.Add(a, uint32(ca)))
	cbg = *(*int32)(unsafe.Add(a, uint32(F)+2244))
	xB = cbg
	C1 = cBL + cBM*1000000000
	goto eV
akv:
	xB = oo
	C1 = aea
	goto eV
akw:
	aVH = 127
	goto kU
akx:
	xB = oo
	C1 = aea
	goto eV
akz:
	if base.B2i32(ciH == 0) == 0 {
		bA = bs
		bB = Xn
		bC = Xo
		bD = Xp
		a1 = Xq
		bE = Xr
		bF = Xs
		bG = Xt
		bH = Xv
		bI = Xx
		bJ = Xy
		bK = Xz
		bL = XA
		goto l
	}
	ciU = 0
	*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[22]))) = uint8(ciU)
	ac = bs
	XC = Xn
	XD = Xo
	XE = Xp
	bc = Xq
	XF = Xr
	XG = Xs
	XH = Xt
	XI = Xv
	XJ = a2P
	XK = a2Q
	XL = Xx
	XM = Xy
	XN = Xz
	XO = XA
	goto bL
bM:
	en = *(*int32)(unsafe.Add(a, uint32(cbt)+76))
	*(*int32)(unsafe.Add(a, uint32(hL)+4)) = en
	if en != 0 {
		goto akA
	}
akB:
	ah = u + 144
	VH = *(*int32)(unsafe.Add(a, uint32(u)+2388))
	if VH == 0 {
		goto eW
	}
	cbE = *(*int32)(unsafe.Add(a, uint32(u)+2384))
	cbF = int32(*(*uint8)(unsafe.Add(a, uint32(cbE+VH-1))))
	if cbF != 0 {
		goto eW
	}
	aVL = VH
akC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cbG = *(*int32)(unsafe.Add(a, uint32(u)+2400))
	cbH = *(*int32)(unsafe.Add(a, uint32(u)+2404))
	cbI = *(*int32)(unsafe.Add(a, uint32(u)+2384))
	aVM = 1
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(cbI+aVL-aVM))))
	*(*uint8)(unsafe.Add(a, uint32(cbG+cbH))) = uint8(fR)
	cbJ = *(*int32)(unsafe.Add(a, uint32(u)+2404))
	*(*int32)(unsafe.Add(a, uint32(u)+2404)) = cbJ + aVM
	cbK = m.G0
	oq = cbK - 16
	m.G0 = oq
	m.StepsLeft = b - 1
	cbL = Fn914(m, 25349928, oq)
	a = m.M
	b = m.StepsLeft
	if uint32(fR) < 127 {
		goto akD
	}
	m.StepsLeft = b - 1
	Fn10874(m, fR, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
vc:
	VF = 30
	VG = 8505284
	goto bM
vb:
	VF = 28
	VG = 8526363
	goto bM
akA:
	aVI = 0
	cbv = hL + 4
	aVJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(en)+8))))
	cbw = *(*int32)(unsafe.Add(a, uint32(en)))
	if uint32(cbw) <= uint32(aVJ) {
		goto akE
	}
akF:
	cbx = 4
	cby = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(en)+4))))
	op = cby + aVJ*40
	cbz = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(op))), uint32(VG))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(op)+4)), uint32(aVI))
	cbA = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(op)+8)), uint32(cbv))
	aVK = 1
	cbB = aVI | VF<<16 | aVK
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(op)+32)), uint32(cbB))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(op)+24)), uint32(cbz))
	cbC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(en)+8))))
	cbD = cbC + aVK
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(en)+8)), uint32(cbD))
	goto akB
akE:
	m.StepsLeft = b - 1
	Fn5250(m, en)
	a = m.M
	b = m.StepsLeft
	goto akF
eW:
	cbS = m.G0
	or = cbS - 16
	m.G0 = or
	switch int32(-6) {
	case 0:
		goto akG
	case 1:
		hM = 128
		goto eX
	default:
	}
	aVW = *(*int32)(unsafe.Add(a, uint32(ah)+2244))
	if aVW != 0 {
		goto akH
	}
	aVX = 127
akI:
	cbV = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	os = cbV
akJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(os) {
		goto akK
	}
	aVY = os << 4
	cbW = int32(*(*uint8)(unsafe.Add(a, uint32(aVY)+uint32(_consts[61]))))
	if cbW == aVX {
		hM = os
		goto eX
	}
	aVZ = int32(*(*uint8)(unsafe.Add(a, uint32(aVY)+uint32(_consts[62]))))
	if aVZ != 127 {
		os = aVZ
		goto akJ
	}
	m.StepsLeft = b - 1
	cbX = Fn3719(m, 60)
	a = m.M
	b = m.StepsLeft
	aV0 = 66
	aV1 = *(*int32)(unsafe.Add(a, uint32(ah)+2244))
	if aV1 == 0 {
		VI = aV0
		goto kW
	}
	cbY = *(*int32)(unsafe.Add(a, uint32(ah)+2240))
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(cbY+aV1-1))))
	if base.B2i32(ot == 0)|base.B2i32(ot == 127) != 0 {
		VI = aV0
		goto kW
	}
	if 127 <= uint32(ot) {
		goto akL
	}
	cbZ = int32(*(*uint8)(unsafe.Add(a, uint32(ot<<4)+uint32(_consts[63]))))
	VI = cbZ
kW:
	m.StepsLeft = b - 1
	cb0 = Fn3719(m, VI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(or)+4)) = cb0
	*(*int32)(unsafe.Add(a, uint32(or))) = cbX
	m.StepsLeft = b - 1
	cb1 = Fn10873(m, 8451942, or)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = cb1
	base.Wasm_trap_unreachable()
	for {
	}
akM:
	cbO = *(*int32)(unsafe.Add(a, uint32(u)+2400))
	cbP = *(*int32)(unsafe.Add(a, uint32(u)+2404))
	cbQ = 128
	*(*uint8)(unsafe.Add(a, uint32(cbO+cbP))) = uint8(cbQ)
	cbR = *(*int32)(unsafe.Add(a, uint32(u)+2404))
	*(*int32)(unsafe.Add(a, uint32(u)+2404)) = cbR + 1
	goto eW
akN:
	aVV = *(*int32)(unsafe.Add(a, uint32(u)+2388))
	if aVV != 0 {
		aVL = aVV
		goto akC
	}
	goto akM
akO:
	aVU = 0
	m.StepsLeft = b - 1
	Fn10874(m, aVU, aVU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
akP:
	aVT = 0
	m.StepsLeft = b - 1
	Fn10874(m, aVT, aVT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
akD:
	cBP = int64(*(*int32)(unsafe.Add(a, uint32(oq)+8)))
	cBQ = *(*int64)(unsafe.Add(a, uint32(oq)))
	bhf = cBP + cBQ*1000000000
	aVN = ah - -64 + fR<<3
	aeb = *(*int64)(unsafe.Add(a, uint32(aVN)))
	if uint64(bhf) < uint64(aeb) {
		goto akQ
	}
	C3 = bhf
akR:
	if fR != 0 {
		goto akS
	}
	*(*int64)(unsafe.Add(a, uint32(ah)+1088)) = C3
	aVP = *(*int32)(unsafe.Add(a, uint32(ah)+2244))
	if aVP == 0 {
		goto akO
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+2244)) = aVP - 1
	cBR = *(*int64)(unsafe.Add(a, uint32(ah)+64))
	aec = cBR
akT:
	bhg = 9223372036854775807
	C4 = C3 - aec
	if uint64(bhg) <= uint64(C4) {
		goto akU
	}
	bhh = C4
akV:
	if 0 < C4 {
		goto akW
	}
	bhi = C4
akX:
	if uint64(aec) < uint64(C3) {
		goto akY
	}
	aed = bhi
akZ:
	aVQ = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	if aVQ != 0 {
		goto ak0
	}
ak1:
	*(*int64)(unsafe.Add(a, uint32(aVN))) = 0
	aVS = ah + fR<<3
	cBT = *(*int64)(unsafe.Add(a, uint32(aVS)+1104))
	*(*int64)(unsafe.Add(a, uint32(aVS)+1104)) = cBT + aed
	m.G0 = oq + 16
	goto akN
akQ:
	cbM = 1
	*(*uint8)(unsafe.Add(a, uint32(ah)+2308)) = uint8(cbM)
	C3 = aeb
	goto akR
akS:
	aVO = *(*int32)(unsafe.Add(a, uint32(ah)+2244))
	if aVO == 0 {
		goto akP
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+2244)) = aVO - 1
	aec = aeb
	goto akT
akU:
	bhh = bhg
	goto akV
akW:
	bhi = int64(-9223372036854775807 - 1)
	goto akX
akY:
	aed = bhh
	goto akZ
ak0:
	cbN = *(*int32)(unsafe.Add(a, uint32(ah)+48))
	aVR = cbN + aVQ*2176 + fR<<3 - 2072
	cBS = *(*int64)(unsafe.Add(a, uint32(aVR)))
	*(*int64)(unsafe.Add(a, uint32(aVR))) = cBS + aed
	goto ak1
ak2:
	cb2 = m.G0
	eo = cb2 - 16
	m.G0 = eo
	aV2 = *(*int32)(unsafe.Add(a, uint32(ah)+2244))
	if aV2 == 0 {
		goto ak3
	}
	cb5 = *(*int32)(unsafe.Add(a, uint32(ah)+2240))
	cb6 = int32(*(*uint8)(unsafe.Add(a, uint32(cb5+aV2-1))))
	m.StepsLeft = b - 1
	cb7 = Fn914(m, 25349928, eo)
	a = m.M
	b = m.StepsLeft
	cBW = int64(*(*int32)(unsafe.Add(a, uint32(eo)+8)))
	cBX = *(*int64)(unsafe.Add(a, uint32(eo)))
	aee = cBW + cBX*1000000000
	aV3 = 127
	ou = *(*int32)(unsafe.Add(a, uint32(ah)+2244))
	if cb6 == aV3 {
		goto ak4
	}
	if ou == 0 {
		aV4 = aV3
		goto kX
	}
	cb8 = *(*int32)(unsafe.Add(a, uint32(ah)+2240))
	VJ = int32(*(*uint8)(unsafe.Add(a, uint32(cb8+ou-1))))
	if 127 <= uint32(VJ) {
		aV4 = VJ
		goto kX
	}
	bhj = *(*int64)(unsafe.Add(a, uint32(ah - -64 + VJ<<3)))
	if uint64(bhj) <= uint64(aee) {
		goto ak5
	}
	cb9 = 1
	*(*uint8)(unsafe.Add(a, uint32(ah)+2308)) = uint8(cb9)
	xC = ou
	C5 = bhj
eY:
	cca = *(*int32)(unsafe.Add(a, uint32(ah)+2240))
	*(*uint8)(unsafe.Add(a, uint32(cca+xC))) = uint8(hM)
	ccb = *(*int32)(unsafe.Add(a, uint32(ah)+2244))
	*(*int32)(unsafe.Add(a, uint32(ah)+2244)) = ccb + 1
	if 127 <= uint32(hM) {
		goto ak6
	}
	*(*int64)(unsafe.Add(a, uint32(ah+hM<<3)+64)) = C5
	m.G0 = eo + 16
	ccc = *(*int32)(unsafe.Add(a, uint32(u)))
	hN = *(*int32)(unsafe.Add(a, uint32(ccc)+68))
	VK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hN)+1028))))
	aV5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hN)+1032))))
	if VK == 0 {
		goto ak7
	}
ak8:
	cce = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(hN)+1032)), uint32(cce))
	aV6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23])))
	if aV6 != 0 {
		goto ak9
	}
	a2q = u + 4472
	m.StepsLeft = b - 1
	a2r = Fn1044(m, a2q)
	a = m.M
	b = m.StepsLeft
	if a2r != 0 {
		a21 = a2r
		goto kY
	}
	a2s = u
	a2t = Vi
	a2u = Vj
	a2v = Vk
	a2w = a2q
	a2x = el
	a2y = Vl
	a2z = hL
	a2A = Vm
	a2B = Vn
	a2C = ah
	a2D = Vo
	a2E = Vp
	a2F = hN
	a2G = Vq
	a2H = Vr
	a2I = VK
	a2J = Vs
	a2K = Vt
	a2L = Vu
	a2M = aV5
ala:
	bs = a2s
	Xn = a2t
	Xo = a2u
	Xp = a2v
	a2N = 1
	o2 = a2w
	a2O = 0
	Xq = a2x
	Xr = a2y
	eu = a2z
	Xs = a2A
	Xt = a2B
	Xu = a2C
	Xv = a2D
	a2P = a2E
	Xw = a2F
	a2Q = a2G
	Xx = a2H
	a2R = a2I
	Xy = a2J
	Xz = a2K
	XA = a2L
	a2S = a2M
alb:
	m.StepsLeft = b - 1
	a2T = Fn1046(m, o2)
	a = m.M
	b = m.StepsLeft
	if a2T == 0 {
		goto alc
	}
	z9 = a2T
	goto ak
akK:
	m.StepsLeft = b - 1
	Fn10874(m, os, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eX:
	m.G0 = or + 16
	goto ak2
akG:
	hM = 127
	goto eX
akH:
	cbT = *(*int32)(unsafe.Add(a, uint32(ah)+2240))
	cbU = int32(*(*uint8)(unsafe.Add(a, uint32(cbT+aVW-1))))
	aVX = cbU
	goto akI
akL:
	m.StepsLeft = b - 1
	Fn10874(m, ot, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak6:
	m.StepsLeft = b - 1
	Fn10874(m, hM, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kX:
	m.StepsLeft = b - 1
	Fn10874(m, aV4, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak3:
	m.StepsLeft = b - 1
	cb3 = Fn914(m, 25349928, eo)
	a = m.M
	b = m.StepsLeft
	cBU = int64(*(*int32)(unsafe.Add(a, uint32(eo)+8)))
	cBV = *(*int64)(unsafe.Add(a, uint32(eo)))
	cb4 = *(*int32)(unsafe.Add(a, uint32(ah)+2244))
	xC = cb4
	C5 = cBU + cBV*1000000000
	goto eY
ak4:
	xC = ou
	C5 = aee
	goto eY
ak5:
	xC = ou
	C5 = aee
	goto eY
ak7:
	ccd = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(hN)+1028)), uint32(ccd))
	goto ak8
kZ:
	goto k
k0:
	ciT = m.G1
	*(*int32)(unsafe.Add(a, uint32(ciT+40))) = a22
	goto kZ
kY:
	ciS = m.G1
	*(*int32)(unsafe.Add(a, uint32(ciS+40))) = a21
	goto kZ
ak9:
	p = u
	aV7 = Vi
	aV8 = Vj
	aV9 = Vk
	r = aV6
	xD = VE
	xE = VE
	aWa = el
	aWb = Vl
	s = hL
	aWc = Vm
	aWd = Vn
	VL = VE
	k = ah
	aWe = Vo
	br = Vp
	aWf = hN
	aWg = Vq
	aWh = Vr
	aWi = VK
	aWj = Vs
	aWk = hL + 20
	aWl = Vt
	aWm = Vu
	aWn = aV5
ald:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aWo = *(*int32)(unsafe.Add(a, uint32(r)+2336))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[23]))) = aWo
	if aWo == 0 {
		goto ale
	}
alf:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(r)+2336)) = 1
	aWp = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+8)), uint32(aWp))
	VM = *(*int32)(unsafe.Add(a, uint32(p)+2388))
	if VM == aWp {
		goto eZ
	}
	ccf = *(*int32)(unsafe.Add(a, uint32(p)+2384))
	ccg = int32(*(*uint8)(unsafe.Add(a, uint32(ccf+VM-1))))
	if ccg != 0 {
		goto eZ
	}
	aWq = VM
alg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cch = *(*int32)(unsafe.Add(a, uint32(p)+2400))
	cci = *(*int32)(unsafe.Add(a, uint32(p)+2404))
	ccj = *(*int32)(unsafe.Add(a, uint32(p)+2384))
	aWr = 1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(ccj+aWq-aWr))))
	*(*uint8)(unsafe.Add(a, uint32(cch+cci))) = uint8(fS)
	cck = *(*int32)(unsafe.Add(a, uint32(p)+2404))
	*(*int32)(unsafe.Add(a, uint32(p)+2404)) = cck + aWr
	ccl = m.G0
	ov = ccl - 16
	m.G0 = ov
	m.StepsLeft = b - 1
	ccm = Fn914(m, 25349928, ov)
	a = m.M
	b = m.StepsLeft
	if uint32(fS) < 127 {
		goto alh
	}
	m.StepsLeft = b - 1
	Fn10874(m, fS, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ali:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8615610
	base.Wasm_trap_unreachable()
	for {
	}
alj:
	if yo != 0 {
		goto alk
	}
all:
	Xg = p + 4472
	m.StepsLeft = b - 1
	a2j = Fn1044(m, Xg)
	a = m.M
	b = m.StepsLeft
	if a2j != 0 {
		a21 = a2j
		goto kY
	}
	if oD == 0 {
		a2s = p
		a2t = aV7
		a2u = aV8
		a2v = aV9
		a2w = Xg
		a2x = aWa
		a2y = aWb
		a2z = s
		a2A = aWc
		a2B = aWd
		a2C = k
		a2D = aWe
		a2E = br
		a2F = aWf
		a2G = aWg
		a2H = aWh
		a2I = aWi
		a2J = aWj
		a2K = aWl
		a2L = aWm
		a2M = aWn
		goto ala
	}
	aY = oD
alm:
	q++
	if q&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2k = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	Xh = aY & -1048576
	aZ = Xh | int32(uint32(aY)>>6)&16320 - 192
	aO = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aZ))), uint32(aO))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aZ)+4)), uint32(aO))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aZ)+8)), uint32(aO))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aZ)+12)), uint32(aO))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aZ)+16)), uint32(aO))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aZ)+20)), uint32(aO))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aZ)+24)), uint32(aO))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aZ)+28)), uint32(aO))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aZ)+32)), uint32(aO))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aZ)+36)), uint32(aO))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aZ)+40)), uint32(aO))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aZ)+44)), uint32(aO))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aZ)+48)), uint32(aO))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aZ)+52)), uint32(aO))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aZ)+56)), uint32(aO))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aZ)+60)), uint32(aO))
	a2l = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+4)))
	cip = int32(*(*uint8)(unsafe.Add(a, uint32(a2l)+uint32(_consts[86]))))
	*(*uint16)(unsafe.Add(a, uint32(aY))) = uint16(cip)
	ciq = int32(*(*uint8)(unsafe.Add(a, uint32(a2l)+uint32(_consts[34]))))
	a2m = 4096 - ciq
	*(*uint16)(unsafe.Add(a, uint32(aY)+2)) = uint16(a2m)
	*(*int32)(unsafe.Add(a, uint32(a2m+aY))) = aO
	Xi = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+4)))
	cir = int32(*(*uint8)(unsafe.Add(a, uint32(Xi)+uint32(_consts[34]))))
	cis = int32(*(*uint8)(unsafe.Add(a, uint32(Xi)+uint32(_consts[149]))))
	a2n = cir * cis
	if a2n != 0 {
		goto aln
	}
alo:
	ciu = *(*int32)(unsafe.Add(a, uint32(p)+3256))
	if ciu == 7 {
		goto alp
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(Xh)+32))
	civ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+12)))
	if civ&1 != 0 {
		Xj = o1
		Xk = o1 + 20
		goto k1
	}
	a2p = 4096
	ciw = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o1)+28)), base.Ui32(a2p)))
	cix = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o1)+20)), base.Ui32(a2p)))
	Xj = o1
	Xk = p + 2668
k1:
	Xl = 4096
	Xm = 0
	ciy = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Xk))), base.Ui32(Xl)))
	ciz = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p)+2660)), base.Ui32(Xl)))
	ciA = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(Xj)+32)), base.Ui32(Xl)))
	ciB = 45
	*(*uint8)(unsafe.Add(a, uint32(aY)+4)) = uint8(ciB)
	*(*int32)(unsafe.Add(a, uint32(aY))) = Xm
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = Xm
	ciC = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = ciC & 1
	if a2k != 0 {
		aY = a2k
		goto alm
	}
	bs = p
	Xn = aV7
	Xo = aV8
	Xp = aV9
	a2N = Xm
	o2 = Xg
	a2O = oD
	Xq = aWa
	Xr = aWb
	eu = s
	Xs = aWc
	Xt = aWd
	Xu = k
	Xv = aWe
	a2P = br
	Xw = aWf
	a2Q = aWg
	Xx = aWh
	a2R = aWi
	Xy = aWj
	Xz = aWl
	XA = aWm
	a2S = aWn
	goto alb
ale:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29]))) = 0
	goto alf
eZ:
	cct = m.G0
	ow = cct - 16
	m.G0 = ow
	switch int32(-9) {
	case 0:
		goto alq
	case 1:
		hO = 128
		goto e0
	default:
	}
	aWB = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if aWB != 0 {
		goto alr
	}
	aWC = 127
als:
	ccw = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	ox = ccw
alt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(ox) {
		goto alu
	}
	aWD = ox << 4
	ccx = int32(*(*uint8)(unsafe.Add(a, uint32(aWD)+uint32(_consts[61]))))
	if ccx == aWC {
		hO = ox
		goto e0
	}
	aWE = int32(*(*uint8)(unsafe.Add(a, uint32(aWD)+uint32(_consts[62]))))
	if aWE != 127 {
		ox = aWE
		goto alt
	}
	m.StepsLeft = b - 1
	ccy = Fn3719(m, 57)
	a = m.M
	b = m.StepsLeft
	aWF = 66
	aWG = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if aWG == 0 {
		VN = aWF
		goto k2
	}
	ccz = *(*int32)(unsafe.Add(a, uint32(k)+2240))
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(ccz+aWG-1))))
	if base.B2i32(oy == 0)|base.B2i32(oy == 127) != 0 {
		VN = aWF
		goto k2
	}
	if 127 <= uint32(oy) {
		goto alv
	}
	ccA = int32(*(*uint8)(unsafe.Add(a, uint32(oy<<4)+uint32(_consts[63]))))
	VN = ccA
k2:
	m.StepsLeft = b - 1
	ccB = Fn3719(m, VN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ow)+4)) = ccB
	*(*int32)(unsafe.Add(a, uint32(ow))) = ccy
	m.StepsLeft = b - 1
	ccC = Fn10873(m, 8451942, ow)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = ccC
	base.Wasm_trap_unreachable()
	for {
	}
alw:
	ccp = *(*int32)(unsafe.Add(a, uint32(p)+2400))
	ccq = *(*int32)(unsafe.Add(a, uint32(p)+2404))
	ccr = 128
	*(*uint8)(unsafe.Add(a, uint32(ccp+ccq))) = uint8(ccr)
	ccs = *(*int32)(unsafe.Add(a, uint32(p)+2404))
	*(*int32)(unsafe.Add(a, uint32(p)+2404)) = ccs + 1
	goto eZ
alx:
	aWA = *(*int32)(unsafe.Add(a, uint32(p)+2388))
	if aWA != 0 {
		aWq = aWA
		goto alg
	}
	goto alw
aly:
	aWz = 0
	m.StepsLeft = b - 1
	Fn10874(m, aWz, aWz)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
alz:
	aWy = 0
	m.StepsLeft = b - 1
	Fn10874(m, aWy, aWy)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
alh:
	cBY = int64(*(*int32)(unsafe.Add(a, uint32(ov)+8)))
	cBZ = *(*int64)(unsafe.Add(a, uint32(ov)))
	bhk = cBY + cBZ*1000000000
	aWs = k - -64 + fS<<3
	aef = *(*int64)(unsafe.Add(a, uint32(aWs)))
	if uint64(bhk) < uint64(aef) {
		goto alA
	}
	C6 = bhk
alB:
	if fS != 0 {
		goto alC
	}
	*(*int64)(unsafe.Add(a, uint32(k)+1088)) = C6
	aWu = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if aWu == 0 {
		goto aly
	}
	*(*int32)(unsafe.Add(a, uint32(k)+2244)) = aWu - 1
	cB0 = *(*int64)(unsafe.Add(a, uint32(k)+64))
	aeg = cB0
alD:
	bhl = 9223372036854775807
	C7 = C6 - aeg
	if uint64(bhl) <= uint64(C7) {
		goto alE
	}
	bhm = C7
alF:
	if 0 < C7 {
		goto alG
	}
	bhn = C7
alH:
	if uint64(aeg) < uint64(C6) {
		goto alI
	}
	aeh = bhn
alJ:
	aWv = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if aWv != 0 {
		goto alK
	}
alL:
	*(*int64)(unsafe.Add(a, uint32(aWs))) = 0
	aWx = k + fS<<3
	cB2 = *(*int64)(unsafe.Add(a, uint32(aWx)+1104))
	*(*int64)(unsafe.Add(a, uint32(aWx)+1104)) = cB2 + aeh
	m.G0 = ov + 16
	goto alx
alA:
	ccn = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2308)) = uint8(ccn)
	C6 = aef
	goto alB
alC:
	aWt = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if aWt == 0 {
		goto alz
	}
	*(*int32)(unsafe.Add(a, uint32(k)+2244)) = aWt - 1
	aeg = aef
	goto alD
alE:
	bhm = bhl
	goto alF
alG:
	bhn = int64(-9223372036854775807 - 1)
	goto alH
alI:
	aeh = bhm
	goto alJ
alK:
	cco = *(*int32)(unsafe.Add(a, uint32(k)+48))
	aWw = cco + aWv*2176 + fS<<3 - 2072
	cB1 = *(*int64)(unsafe.Add(a, uint32(aWw)))
	*(*int64)(unsafe.Add(a, uint32(aWw))) = cB1 + aeh
	goto alL
alM:
	ccD = m.G0
	ep = ccD - 16
	m.G0 = ep
	aWH = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if aWH == 0 {
		goto alN
	}
	ccG = *(*int32)(unsafe.Add(a, uint32(k)+2240))
	ccH = int32(*(*uint8)(unsafe.Add(a, uint32(ccG+aWH-1))))
	m.StepsLeft = b - 1
	ccI = Fn914(m, 25349928, ep)
	a = m.M
	b = m.StepsLeft
	cB5 = int64(*(*int32)(unsafe.Add(a, uint32(ep)+8)))
	cB6 = *(*int64)(unsafe.Add(a, uint32(ep)))
	aei = cB5 + cB6*1000000000
	aWI = 127
	oz = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if ccH == aWI {
		goto alO
	}
	if oz == 0 {
		aWJ = aWI
		goto k3
	}
	ccJ = *(*int32)(unsafe.Add(a, uint32(k)+2240))
	VO = int32(*(*uint8)(unsafe.Add(a, uint32(ccJ+oz-1))))
	if 127 <= uint32(VO) {
		aWJ = VO
		goto k3
	}
	bho = *(*int64)(unsafe.Add(a, uint32(k - -64 + VO<<3)))
	if uint64(bho) <= uint64(aei) {
		goto alP
	}
	ccK = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2308)) = uint8(ccK)
	xF = oz
	C8 = bho
e1:
	ccL = *(*int32)(unsafe.Add(a, uint32(k)+2240))
	*(*uint8)(unsafe.Add(a, uint32(ccL+xF))) = uint8(hO)
	ccM = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	*(*int32)(unsafe.Add(a, uint32(k)+2244)) = ccM + 1
	if 127 <= uint32(hO) {
		goto alQ
	}
	*(*int64)(unsafe.Add(a, uint32(k+hO<<3)+64)) = C8
	m.G0 = ep + 16
	VP = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = VP
	ccN = 2
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(ccN)
	ccO = *(*int32)(unsafe.Add(a, uint32(VP+776)))
	if ccO == 0 {
		goto k4
	}
	ccP = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if ccP&1 != 0 {
		goto k4
	}
	ccQ = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	Fn6654(m, ccQ, s+8)
	a = m.M
	b = m.StepsLeft
k4:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = VP
	ccR = 2
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(ccR)
	aWK = s + 8
	m.StepsLeft = b - 1
	Fn6653(m, aWK)
	a = m.M
	b = m.StepsLeft
	VQ = *(*int32)(unsafe.Add(a, uint32(p)+3256))
	R = 25953020
	*(*int32)(unsafe.Add(a, uint32(r)+568)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+564)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+560)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+556)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+552)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+548)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+544)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+540)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+536)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+532)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+528)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+524)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+520)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+516)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+512)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+508)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+504)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+500)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+496)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+492)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+488)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+484)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+480)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+476)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+472)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+468)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+464)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+460)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+456)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+452)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+448)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+444)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+440)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+436)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+432)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+428)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+424)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+420)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+416)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+412)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+408)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+404)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+400)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+396)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+392)) = R
	if VQ == 7 {
		goto alR
	}
	xG = 0
	base.MemoryFill(m, s+8, xG, int32(360))
	aWU = r + 572
	dd = xG
	xH = xG
	xI = xG
alS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xJ = dd & 255
	if 45 <= uint32(xJ) {
		goto alT
	}
	xK = 0
	oA = *(*int32)(unsafe.Add(a, uint32(aWU+xJ<<2)))
	if oA == xK {
		V2 = xK
		oC = xH
		xO = xI
		V3 = xK
		goto k5
	}
	aWV = 0
	VV = *(*int32)(unsafe.Add(a, uint32(oA)+8))
	aWW = int32(*(*uint16)(unsafe.Add(a, uint32(VV))))
	if aWW == aWV {
		V2 = xK
		oC = xH
		xO = xI
		V3 = aWV
		goto k5
	}
	aWX = 0
	er = VV
	aWY = aWW
	aWZ = aWX
	aW0 = aWX
alU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW1 = int32(*(*uint8)(unsafe.Add(a, uint32(er)+4)))
	ccV = int32(*(*uint8)(unsafe.Add(a, uint32(aW1)+uint32(_consts[34]))))
	ccW = int32(*(*uint8)(unsafe.Add(a, uint32(aW1)+uint32(_consts[149]))))
	aW2 = 0
	aW3 = aWY
	aW4 = er
alV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW5 = int32(*(*uint16)(unsafe.Add(a, uint32(aW4)+2)))
	ccX = base.I32_div_u_s(aW5-aW3&65535, ccV)
	aW6 = aW2 + ccX + 1
	aW7 = aW5 + er
	aW8 = int32(*(*uint16)(unsafe.Add(a, uint32(aW7))))
	if aW8 != 0 {
		aW2 = aW6
		aW3 = aW8
		aW4 = aW7
		goto alV
	}
	xL = aWZ + 1
	VW = ccW + aW0 - aW6
	if er == oA {
		goto k6
	}
	xM = *(*int32)(unsafe.Add(a, uint32(er)+8))
	if xM == 0 {
		goto k6
	}
	aW9 = int32(*(*uint16)(unsafe.Add(a, uint32(xM))))
	if aW9 != 0 {
		er = xM
		aWY = aW9
		aWZ = xL
		aW0 = VW
		goto alU
	}
	VX = xM
	xN = 1
alW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if VX == oA {
		VY = xN
		goto k7
	}
	aXa = *(*int32)(unsafe.Add(a, uint32(VX)+8))
	if aXa != 0 {
		VX = aXa
		xN = xN + 1
		goto alW
	}
	VY = xN
k7:
	if VW == 0 {
		V1 = 0
		oB = xL
		goto k8
	}
	ccY = int32(*(*uint8)(unsafe.Add(a, uint32(dd&63)+uint32(_consts[149]))))
	ct = VV
	aXb = xL
	aXc = VW
	aXd = 0
alX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aXe = 0
	aXf = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	if aXf != 0 {
		goto alY
	}
	VZ = aXe
alZ:
	if ct == oA {
		goto al0
	}
	cc2 = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	aXn = cc2
al1:
	V0 = aXb - 1
	if ct == er {
		V1 = ct
		oB = V0
		goto k8
	}
	aXo = VZ + (aXc - ccY)
	aXp = VZ + aXd
	if uint32(aXp) < uint32(aXo) {
		ct = aXn
		aXb = V0
		aXc = aXo
		aXd = aXp
		goto alX
	}
	V1 = ct
	oB = V0
k8:
	if oB != 0 {
		goto al2
	}
	aXq = 0
al3:
	if oB != 0 {
		goto al4
	}
	aXr = 0
al5:
	V2 = aXq
	oC = oB + xH
	xO = xL + xI + VY
	V3 = aXr
k5:
	aXs = s + 8 + xJ<<3
	*(*int32)(unsafe.Add(a, uint32(aXs)+4)) = V2
	*(*int32)(unsafe.Add(a, uint32(aXs))) = V3
	bhr = base.I64_extend_i32_u(dd)
	cc3 = base.B2i32(63 < uint32(dd))
	if 63 < uint32(dd) {
		goto al6
	}
	bhs = 63
al7:
	if 63 < uint32(dd) {
		goto al8
	}
	aXt = 63
al9:
	aXu = dd
	Da = bhr
ama:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Da == bhs {
		goto amb
	}
	aXv = aXu + 1
	if int64(2)<<(uint(Da)%64)&34153579937790 == 0 {
		aXu = aXv
		Da = Da + 1
		goto ama
	}
	V4 = aXv
amc:
	if V4 != 64 {
		dd = V4
		xH = oC
		xI = xO
		goto alS
	}
	V5 = 0
	if base.B2i32(oC == V5)|base.B2i32(base.B2i32(VQ == 4)|base.B2i32(VQ == 35)|base.F64_ge(base.F64_mul(base.F64_div(base.F64_convert_i32_u(oC), base.F64_convert_i32_u(xO)), float64(100)), float64(2)) == V5) != 0 {
		oD = xE
		aXD = V5
		goto amd
	}
	aXw = *(*int32)(unsafe.Add(a, uint32(r)+208))
	cc6 = *(*int32)(unsafe.Add(a, uint32(aXw)))
	V6 = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+374)) = uint8(V6)
	*(*uint16)(unsafe.Add(a, uint32(s)+372)) = uint16(V6)
	m.StepsLeft = b - 1
	Fn3841(m, aXw, cc6+840, s+372)
	a = m.M
	b = m.StepsLeft
	es = V6
	V7 = xE
ame:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xQ = es & 255
	if 45 <= uint32(xQ) {
		aaW = xQ
		goto bb
	}
	aXx = s + 8 + xQ<<3
	xR = *(*int32)(unsafe.Add(a, uint32(aXx)))
	if xR != 0 {
		goto amf
	}
	V9 = V7
amg:
	bht = base.I64_extend_i32_u(es)
	cdb = base.B2i32(63 < uint32(es))
	if 63 < uint32(es) {
		goto amh
	}
	bhu = 63
ami:
	if 63 < uint32(es) {
		goto amj
	}
	aXz = 63
amk:
	aXA = es
	Db = bht
aml:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Db == bhu {
		goto amm
	}
	aXB = aXA + 1
	if int64(2)<<(uint(Db)%64)&34153579937790 == 0 {
		aXA = aXB
		Db = Db + 1
		goto aml
	}
	Wa = aXB
amn:
	if Wa != 64 {
		es = Wa
		V7 = V9
		goto ame
	}
	aXC = V9
amo:
	oD = aXC
	aXD = 1
amd:
	aXE = *(*int32)(unsafe.Add(a, uint32(p)+2388))
	if aXE != 0 {
		goto amp
	}
	aXF = 127
amq:
	hP = aXF & 255
	cde = m.G0
	oE = cde - 16
	m.G0 = oE
	m.StepsLeft = b - 1
	cdf = Fn914(m, 25349928, oE)
	a = m.M
	b = m.StepsLeft
	if uint32(hP) < 127 {
		goto amr
	}
	m.StepsLeft = b - 1
	Fn10874(m, hP, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
alu:
	m.StepsLeft = b - 1
	Fn10874(m, ox, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	m.G0 = ow + 16
	goto alM
alq:
	hO = 127
	goto e0
alr:
	ccu = *(*int32)(unsafe.Add(a, uint32(k)+2240))
	ccv = int32(*(*uint8)(unsafe.Add(a, uint32(ccu+aWB-1))))
	aWC = ccv
	goto als
alv:
	m.StepsLeft = b - 1
	Fn10874(m, oy, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
alQ:
	m.StepsLeft = b - 1
	Fn10874(m, hO, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k3:
	m.StepsLeft = b - 1
	Fn10874(m, aWJ, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
alN:
	m.StepsLeft = b - 1
	ccE = Fn914(m, 25349928, ep)
	a = m.M
	b = m.StepsLeft
	cB3 = int64(*(*int32)(unsafe.Add(a, uint32(ep)+8)))
	cB4 = *(*int64)(unsafe.Add(a, uint32(ep)))
	ccF = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	xF = ccF
	C8 = cB3 + cB4*1000000000
	goto e1
alO:
	xF = oz
	C8 = aei
	goto e1
alP:
	xF = oz
	C8 = aei
	goto e1
alR:
	aWL = *(*int32)(unsafe.Add(a, uint32(r)+208))
	ccS = *(*int32)(unsafe.Add(a, uint32(aWL)))
	VR = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+10)) = uint8(VR)
	*(*uint16)(unsafe.Add(a, uint32(s)+8)) = uint16(VR)
	m.StepsLeft = b - 1
	Fn3841(m, aWL, ccS+840, aWK)
	a = m.M
	b = m.StepsLeft
	eq = VR
	aWM = xE
ams:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	VS = eq & 255
	if 45 <= uint32(VS) {
		aaW = VS
		goto bb
	}
	aWN = r + 572 + VS<<2
	VT = *(*int32)(unsafe.Add(a, uint32(aWN)))
	if VT == 0 {
		goto amt
	}
	ccT = *(*int32)(unsafe.Add(a, uint32(VT)+8))
	aWO = 0
	*(*int32)(unsafe.Add(a, uint32(VT)+8)) = aWO
	*(*int32)(unsafe.Add(a, uint32(aWN))) = aWO
	aWP = ccT
amu:
	bhp = base.I64_extend_i32_u(eq)
	ccU = base.B2i32(63 < uint32(eq))
	if 63 < uint32(eq) {
		goto amv
	}
	bhq = 63
amw:
	if 63 < uint32(eq) {
		goto amx
	}
	aWQ = 63
amy:
	m.StepsLeft = b - 1
	aWR = Fn3439(m, aWP, aWM, br, k)
	a = m.M
	b = m.StepsLeft
	aWS = eq
	C9 = bhp
amz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C9 == bhq {
		goto amA
	}
	aWT = aWS + 1
	if int64(2)<<(uint(C9)%64)&34153579937790 == 0 {
		aWS = aWT
		C9 = C9 + 1
		goto amz
	}
	VU = aWT
amB:
	if VU != 64 {
		eq = VU
		aWM = aWR
		goto ams
	}
	aXC = aWR
	goto amo
amt:
	aWP = 0
	goto amu
amv:
	bhq = bhp
	goto amw
amx:
	aWQ = eq
	goto amy
amA:
	VU = aWQ + 1
	goto amB
alT:
	cc4 = m.G0
	xP = cc4 - 16
	m.G0 = xP
	*(*int32)(unsafe.Add(a, uint32(xP)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(xP))) = xJ
	m.StepsLeft = b - 1
	cc5 = Fn10873(m, 8584077, xP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = cc5
	base.Wasm_trap_unreachable()
	for {
	}
k6:
	VY = 0
	goto k7
alY:
	ccZ = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+4)))
	cc0 = int32(*(*uint8)(unsafe.Add(a, uint32(ccZ)+uint32(_consts[34]))))
	aXg = aXe
	aXh = aXf
	aXi = ct
amC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aXj = int32(*(*uint16)(unsafe.Add(a, uint32(aXi)+2)))
	cc1 = base.I32_div_u_s(aXj-aXh&65535, cc0)
	aXk = aXg + cc1 + 1
	aXl = aXj + ct
	aXm = int32(*(*uint16)(unsafe.Add(a, uint32(aXl))))
	if aXm != 0 {
		aXg = aXk
		aXh = aXm
		aXi = aXl
		goto amC
	}
	VZ = aXk
	goto alZ
al0:
	aXn = 0
	goto al1
al2:
	aXq = er
	goto al3
al4:
	aXr = V1
	goto al5
al6:
	bhs = bhr
	goto al7
al8:
	aXt = dd
	goto al9
amb:
	V4 = aXt + 1
	goto amc
amf:
	cc7 = *(*int32)(unsafe.Add(a, uint32(xR)+8))
	V8 = *(*int32)(unsafe.Add(a, uint32(aXx)+4))
	cc8 = *(*int32)(unsafe.Add(a, uint32(V8)+8))
	*(*int32)(unsafe.Add(a, uint32(xR)+8)) = cc8
	*(*int32)(unsafe.Add(a, uint32(V8)+8)) = 0
	aXy = aWU + xQ<<2
	cc9 = *(*int32)(unsafe.Add(a, uint32(aXy)))
	if V8 == cc9 {
		goto amD
	}
amE:
	m.StepsLeft = b - 1
	cda = Fn3439(m, cc7, V7, br, k)
	a = m.M
	b = m.StepsLeft
	V9 = cda
	goto amg
amD:
	*(*int32)(unsafe.Add(a, uint32(aXy))) = xR
	goto amE
amh:
	bhu = bht
	goto ami
amj:
	aXz = es
	goto amk
amm:
	Wa = aXz + 1
	goto amn
amp:
	cdc = *(*int32)(unsafe.Add(a, uint32(p)+2384))
	cdd = int32(*(*uint8)(unsafe.Add(a, uint32(cdc+aXE-1))))
	aXF = cdd
	goto amq
amF:
	cdi = *(*int32)(unsafe.Add(a, uint32(p)+2388))
	if cdi != 0 {
		goto a4
	}
	aXO = *(*int32)(unsafe.Add(a, uint32(p)+2404))
	if aXO == 0 {
		goto a4
	}
	cdj = *(*int32)(unsafe.Add(a, uint32(p)+2400))
	cdk = int32(*(*uint8)(unsafe.Add(a, uint32(cdj+aXO-1))))
	if cdk != 128 {
		goto a4
	}
	cdl = m.G0
	cb = cdl - 16
	m.G0 = cb
	aXP = *(*int32)(unsafe.Add(a, uint32(k)+2260))
	if aXP != 0 {
		goto amG
	}
	aXS = 0
	m.StepsLeft = b - 1
	Fn10874(m, aXS, aXS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
amH:
	aXN = 0
	m.StepsLeft = b - 1
	Fn10874(m, aXN, aXN)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
amI:
	aXM = 0
	m.StepsLeft = b - 1
	Fn10874(m, aXM, aXM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
amr:
	cB7 = int64(*(*int32)(unsafe.Add(a, uint32(oE)+8)))
	cB8 = *(*int64)(unsafe.Add(a, uint32(oE)))
	bhv = cB7 + cB8*1000000000
	aXG = k - -64 + hP<<3
	aej = *(*int64)(unsafe.Add(a, uint32(aXG)))
	if uint64(bhv) < uint64(aej) {
		goto amJ
	}
	Dc = bhv
amK:
	if hP != 0 {
		goto amL
	}
	*(*int64)(unsafe.Add(a, uint32(k)+1088)) = Dc
	aXI = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if aXI == 0 {
		goto amH
	}
	*(*int32)(unsafe.Add(a, uint32(k)+2244)) = aXI - 1
	cB9 = *(*int64)(unsafe.Add(a, uint32(k)+64))
	aek = cB9
amM:
	bhw = 9223372036854775807
	Dd = Dc - aek
	if uint64(bhw) <= uint64(Dd) {
		goto amN
	}
	bhx = Dd
amO:
	if 0 < Dd {
		goto amP
	}
	bhy = Dd
amQ:
	if uint64(aek) < uint64(Dc) {
		goto amR
	}
	ael = bhy
amS:
	aXJ = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if aXJ != 0 {
		goto amT
	}
amU:
	*(*int64)(unsafe.Add(a, uint32(aXG))) = 0
	aXL = k + hP<<3
	cCb = *(*int64)(unsafe.Add(a, uint32(aXL)+1104))
	*(*int64)(unsafe.Add(a, uint32(aXL)+1104)) = cCb + ael
	m.G0 = oE + 16
	goto amF
amJ:
	cdg = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2308)) = uint8(cdg)
	Dc = aej
	goto amK
amL:
	aXH = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if aXH == 0 {
		goto amI
	}
	*(*int32)(unsafe.Add(a, uint32(k)+2244)) = aXH - 1
	aek = aej
	goto amM
amN:
	bhx = bhw
	goto amO
amP:
	bhy = int64(-9223372036854775807 - 1)
	goto amQ
amR:
	ael = bhx
	goto amS
amT:
	cdh = *(*int32)(unsafe.Add(a, uint32(k)+48))
	aXK = cdh + aXJ*2176 + hP<<3 - 2072
	cCa = *(*int64)(unsafe.Add(a, uint32(aXK)))
	*(*int64)(unsafe.Add(a, uint32(aXK))) = cCa + ael
	goto amU
a4:
	if aXD != 0 {
		goto amV
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 5
	cfa = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+8)), uint32(cfa))
	yo = xD
	a09 = VL
amW:
	cCI = *(*int64)(unsafe.Add(a, uint32(br)))
	if 0 < cCI {
		goto k9
	}
	cg0 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+43)))
	if cg0&1 != 0 {
		goto k9
	}
	a1a = int32(*(*uint8)(unsafe.Add(a, uint32(br)+32)))
	if a1a == 1 {
		goto e2
	}
	a1b = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if a1b == 0 {
		goto la
	}
	cg1 = 0
	cg2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1b)))))
	if cg2 == cg1 {
		goto la
	}
	cg3 = 1
	*(*uint8)(unsafe.Add(a, uint32(br)+40)) = uint8(cg3)
la:
	cg4 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+40)))
	if cg4 != 0 {
		goto e2
	}
	if a1a == 0 {
		goto amX
	}
amY:
	*(*int64)(unsafe.Add(a, uint32(br))) = 1000
k9:
	a1e = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[23])))
	if a1e != 0 {
		r = a1e
		xD = yo
		xE = oD
		VL = a09
		goto ald
	}
e2:
	goto alj
lb:
	m.StepsLeft = b - 1
	Fn10874(m, aXT, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
amG:
	Wb = aXP - 1
	*(*int32)(unsafe.Add(a, uint32(k)+2260)) = Wb
	if Wb == 0 {
		goto lc
	}
	Wc = Wb
amZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cdm = *(*int32)(unsafe.Add(a, uint32(k)+2256))
	Wd = int32(*(*uint8)(unsafe.Add(a, uint32(cdm+Wc-1))))
	if uint32((Wd-127)&255) < 2 {
		goto lc
	}
	*(*int32)(unsafe.Add(a, uint32(k)+2260)) = Wc - 1
	if Wd != 0 {
		goto am0
	}
	bhz = *(*int64)(unsafe.Add(a, uint32(k)+1088))
	m.StepsLeft = b - 1
	cdn = Fn914(m, 25349928, cb)
	a = m.M
	b = m.StepsLeft
	cCc = *(*int64)(unsafe.Add(a, uint32(k)+1096))
	bhA = 9223372036854775807
	cCd = int64(*(*int32)(unsafe.Add(a, uint32(cb)+8)))
	cCe = *(*int64)(unsafe.Add(a, uint32(cb)))
	bhB = cCd + cCe*1000000000
	De = bhB - bhz
	if uint64(bhA) <= uint64(De) {
		goto am1
	}
	bhC = De
am2:
	if 0 < De {
		goto am3
	}
	bhD = De
am4:
	if uint64(bhz) < uint64(bhB) {
		goto am5
	}
	bhE = bhD
am6:
	*(*int64)(unsafe.Add(a, uint32(k)+1096)) = cCc + bhE
	aXQ = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if aXQ == 0 {
		goto am7
	}
	cdq = *(*int32)(unsafe.Add(a, uint32(k)+2240))
	cdr = int32(*(*uint8)(unsafe.Add(a, uint32(cdq+aXQ-1))))
	m.StepsLeft = b - 1
	cds = Fn914(m, 25349928, cb)
	a = m.M
	b = m.StepsLeft
	cCh = int64(*(*int32)(unsafe.Add(a, uint32(cb)+8)))
	cCi = *(*int64)(unsafe.Add(a, uint32(cb)))
	aem = cCh + cCi*1000000000
	oF = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if cdr == 127 {
		goto am8
	}
	if oF == 0 {
		goto am9
	}
	cdt = *(*int32)(unsafe.Add(a, uint32(k)+2240))
	We = int32(*(*uint8)(unsafe.Add(a, uint32(cdt+oF-1))))
	if 127 <= uint32(We) {
		aXT = We
		goto lb
	}
	bhF = *(*int64)(unsafe.Add(a, uint32(k - -64 + We<<3)))
	if uint64(bhF) <= uint64(aem) {
		goto ana
	}
	cdu = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2308)) = uint8(cdu)
	xS = oF
	Df = bhF
e3:
	cdv = *(*int32)(unsafe.Add(a, uint32(k)+2240))
	cdw = 0
	*(*uint8)(unsafe.Add(a, uint32(cdv+xS))) = uint8(cdw)
	*(*int64)(unsafe.Add(a, uint32(k)+64)) = Df
	cdx = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	*(*int32)(unsafe.Add(a, uint32(k)+2244)) = cdx + 1
anb:
	aXR = *(*int32)(unsafe.Add(a, uint32(k)+2260))
	if aXR != 0 {
		Wc = aXR
		goto amZ
	}
lc:
	m.G0 = cb + 16
	goto a4
am0:
	m.StepsLeft = b - 1
	Fn3730(m, k, Wd)
	a = m.M
	b = m.StepsLeft
	goto anb
am1:
	bhC = bhA
	goto am2
am3:
	bhD = int64(-9223372036854775807 - 1)
	goto am4
am5:
	bhE = bhC
	goto am6
am7:
	m.StepsLeft = b - 1
	cdo = Fn914(m, 25349928, cb)
	a = m.M
	b = m.StepsLeft
	cCf = int64(*(*int32)(unsafe.Add(a, uint32(cb)+8)))
	cCg = *(*int64)(unsafe.Add(a, uint32(cb)))
	cdp = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	xS = cdp
	Df = cCf + cCg*1000000000
	goto e3
am8:
	xS = oF
	Df = aem
	goto e3
am9:
	aXT = 127
	goto lb
ana:
	xS = oF
	Df = aem
	goto e3
ld:
	ip = 0
	*(*int64)(unsafe.Add(a, uint32(r)+1968)) = ip
	*(*int64)(unsafe.Add(a, uint32(r)+1960)) = ip
	*(*int64)(unsafe.Add(a, uint32(r)+1952)) = ip
	*(*int64)(unsafe.Add(a, uint32(r)+1944)) = ip
	*(*int64)(unsafe.Add(a, uint32(r)+1936)) = ip
	*(*int64)(unsafe.Add(a, uint32(r)+1928)) = ip
	cfb = *(*int32)(unsafe.Add(a, uint32(p)))
	aZt = *(*int32)(unsafe.Add(a, uint32(aH)+288))
	aZu = *(*int32)(unsafe.Add(a, uint32(aH)+292))
	if aZu != 0 {
		goto anc
	}
	WG = aZt
and:
	*(*int32)(unsafe.Add(a, uint32(aH)+292)) = 0
	if WG != 4 {
		goto ane
	}
anf:
	df = *(*int32)(unsafe.Add(a, uint32(p)))
	aZC = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[151])))
	if aZC != 0 {
		goto ang
	}
	aZE = 0
anh:
	*(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[152]))) = 0
	m.StepsLeft = b - 1
	Fn1062(m, aZE)
	a = m.M
	b = m.StepsLeft
	ya = 0
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[153]))) = ya
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[151]))) = ya
	cCv = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[154]))) = cCv&-256 + 286
	base.MemoryFill(m, df+23984, ya, int32(144))
	m.StepsLeft = b - 1
	Fn3440(m, p, r, 21474568044544)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3440(m, p, r, 268435455)
	a = m.M
	b = m.StepsLeft
	aZF = *(*int32)(unsafe.Add(a, uint32(r)+1740))
	if aZF == ya {
		goto le
	}
	yb = aZF
ani:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cfl = *(*int32)(unsafe.Add(a, uint32(yb)))
	cfm = *(*int32)(unsafe.Add(a, uint32(cfl)+12))
	m.StepsLeft = b - 1
	m.T0[cfm].(func(*base.Module, int32, int32))(m, yb, s+8)
	a = m.M
	b = m.StepsLeft
	aZG = *(*int32)(unsafe.Add(a, uint32(yb)+4))
	if aZG&1 != 0 {
		goto le
	}
	aZH = aZG & -2
	if aZH != 0 {
		yb = aZH
		goto ani
	}
le:
	aZI = *(*int32)(unsafe.Add(a, uint32(r)+1744))
	if aZI == 0 {
		goto lf
	}
	yc = aZI
anj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cfn = *(*int32)(unsafe.Add(a, uint32(yc)))
	cfo = *(*int32)(unsafe.Add(a, uint32(cfn)+12))
	m.StepsLeft = b - 1
	m.T0[cfo].(func(*base.Module, int32, int32))(m, yc, s+8)
	a = m.M
	b = m.StepsLeft
	aZJ = *(*int32)(unsafe.Add(a, uint32(yc)+4))
	if aZJ&1 != 0 {
		goto lf
	}
	aZK = aZJ & -2
	if aZK != 0 {
		yc = aZK
		goto anj
	}
lf:
	aZL = *(*int32)(unsafe.Add(a, uint32(r)+1748))
	if aZL == 0 {
		goto lg
	}
	yd = aZL
ank:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cfp = *(*int32)(unsafe.Add(a, uint32(yd)))
	cfq = *(*int32)(unsafe.Add(a, uint32(cfp)+12))
	m.StepsLeft = b - 1
	m.T0[cfq].(func(*base.Module, int32, int32))(m, yd, s+8)
	a = m.M
	b = m.StepsLeft
	aZM = *(*int32)(unsafe.Add(a, uint32(yd)+4))
	if aZM&1 != 0 {
		goto lg
	}
	aZN = aZM & -2
	if aZN != 0 {
		yd = aZN
		goto ank
	}
lg:
	ye = *(*int32)(unsafe.Add(a, uint32(r)+2376))
	aZO = *(*int32)(unsafe.Add(a, uint32(r)+2380))
	if aZO == 0 {
		goto anl
	}
	fU = ye
	oQ = ye
anm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cfr = *(*int32)(unsafe.Add(a, uint32(fU)))
	cfs = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(cfs)
	if cfr == 0 {
		goto ann
	}
	cfu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cfv = *(*int32)(unsafe.Add(a, uint32(cfu)+12))
	m.StepsLeft = b - 1
	cfw = m.T0[cfv].(func(*base.Module, int32, int32, int32) int32)(m, s+8, fU, 8435756)
	a = m.M
	b = m.StepsLeft
	aZP = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(aZP)
	if cfw == aZP {
		WH = oQ
		goto ano
	}
anp:
	aZQ = *(*int32)(unsafe.Add(a, uint32(fU)))
	cfx = *(*int32)(unsafe.Add(a, uint32(aZQ)))
	cfy = *(*int32)(unsafe.Add(a, uint32(cfx)))
	cfz = *(*int32)(unsafe.Add(a, uint32(cfy)))
	cfA = *(*int32)(unsafe.Add(a, uint32(cfz)+8))
	cfB = *(*int32)(unsafe.Add(a, uint32(cfA)+36))
	m.StepsLeft = b - 1
	m.T0[cfB].(func(*base.Module, int32, int32))(m, s+8, aZQ)
	a = m.M
	b = m.StepsLeft
	if fU != oQ {
		goto anq
	}
anr:
	WH = oQ + 4
ano:
	WI = fU + 4
	cfD = *(*int32)(unsafe.Add(a, uint32(r)+2376))
	aZR = *(*int32)(unsafe.Add(a, uint32(r)+2380))
	if WI != cfD+aZR<<2 {
		fU = WI
		oQ = WH
		goto anm
	}
	aZS = WI
	aZT = WH
	aZU = aZR
ans:
	*(*int32)(unsafe.Add(a, uint32(r)+2380)) = aZU - (aZS-aZT)>>2
	WJ = *(*int32)(unsafe.Add(a, uint32(r)+2304))
	if WJ != 0 {
		goto ant
	}
anu:
	aZW = *(*int32)(unsafe.Add(a, uint32(r)+1816))
	aZX = r + 1816
	if aZW != aZX {
		goto anv
	}
anw:
	aZ0 = *(*int32)(unsafe.Add(a, uint32(r)+2308))
	if aZ0 != 0 {
		goto anx
	}
anz:
	aZ1 = *(*int32)(unsafe.Add(a, uint32(r)+1752))
	WL = aZ1
	oR = aZ1
anA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cfH = *(*int32)(unsafe.Add(a, uint32(r)+1756))
	if uint32(oR) < uint32(WL+cfH<<2) {
		goto anB
	}
	WX = WL
anC:
	WY = WX
	yk = WX
anD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cgq = *(*int32)(unsafe.Add(a, uint32(r)+1756))
	if uint32(yk) < uint32(WY+cgq<<2) {
		goto anE
	}
anF:
	a0S = *(*int32)(unsafe.Add(a, uint32(p)+2388))
	if a0S != 0 {
		goto anG
	}
	a0T = 127
anH:
	hV = a0T & 255
	cgE = m.G0
	oW = cgE - 16
	m.G0 = oW
	m.StepsLeft = b - 1
	cgF = Fn914(m, 25349928, oW)
	a = m.M
	b = m.StepsLeft
	if uint32(hV) < 127 {
		goto anI
	}
	m.StepsLeft = b - 1
	Fn10874(m, hV, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
amV:
	Wf = *(*int32)(unsafe.Add(a, uint32(p)+2388))
	if Wf == 0 {
		goto e4
	}
	cdy = *(*int32)(unsafe.Add(a, uint32(p)+2384))
	cdz = int32(*(*uint8)(unsafe.Add(a, uint32(cdy+Wf-1))))
	if cdz != 0 {
		goto e4
	}
	aXU = Wf
anJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cdA = *(*int32)(unsafe.Add(a, uint32(p)+2400))
	cdB = *(*int32)(unsafe.Add(a, uint32(p)+2404))
	cdC = *(*int32)(unsafe.Add(a, uint32(p)+2384))
	aXV = 1
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(cdC+aXU-aXV))))
	*(*uint8)(unsafe.Add(a, uint32(cdA+cdB))) = uint8(fT)
	cdD = *(*int32)(unsafe.Add(a, uint32(p)+2404))
	*(*int32)(unsafe.Add(a, uint32(p)+2404)) = cdD + aXV
	cdE = m.G0
	oG = cdE - 16
	m.G0 = oG
	m.StepsLeft = b - 1
	cdF = Fn914(m, 25349928, oG)
	a = m.M
	b = m.StepsLeft
	if uint32(fT) < 127 {
		goto anK
	}
	m.StepsLeft = b - 1
	Fn10874(m, fT, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	cdM = m.G0
	oH = cdM - 16
	m.G0 = oH
	switch int32(-7) {
	case 0:
		goto anL
	case 1:
		hQ = 128
		goto e5
	default:
	}
	aX5 = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if aX5 != 0 {
		goto anM
	}
	aX6 = 127
anN:
	cdP = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	oI = cdP
anO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(oI) {
		goto anP
	}
	aX7 = oI << 4
	cdQ = int32(*(*uint8)(unsafe.Add(a, uint32(aX7)+uint32(_consts[61]))))
	if cdQ == aX6 {
		hQ = oI
		goto e5
	}
	aX8 = int32(*(*uint8)(unsafe.Add(a, uint32(aX7)+uint32(_consts[62]))))
	if aX8 != 127 {
		oI = aX8
		goto anO
	}
	m.StepsLeft = b - 1
	cdR = Fn3719(m, 59)
	a = m.M
	b = m.StepsLeft
	aX9 = 66
	aYa = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if aYa == 0 {
		Wg = aX9
		goto lh
	}
	cdS = *(*int32)(unsafe.Add(a, uint32(k)+2240))
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(cdS+aYa-1))))
	if base.B2i32(oJ == 0)|base.B2i32(oJ == 127) != 0 {
		Wg = aX9
		goto lh
	}
	if 127 <= uint32(oJ) {
		goto anQ
	}
	cdT = int32(*(*uint8)(unsafe.Add(a, uint32(oJ<<4)+uint32(_consts[63]))))
	Wg = cdT
lh:
	m.StepsLeft = b - 1
	cdU = Fn3719(m, Wg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(oH)+4)) = cdU
	*(*int32)(unsafe.Add(a, uint32(oH))) = cdR
	m.StepsLeft = b - 1
	cdV = Fn10873(m, 8451942, oH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = cdV
	base.Wasm_trap_unreachable()
	for {
	}
anR:
	cdI = *(*int32)(unsafe.Add(a, uint32(p)+2400))
	cdJ = *(*int32)(unsafe.Add(a, uint32(p)+2404))
	cdK = 128
	*(*uint8)(unsafe.Add(a, uint32(cdI+cdJ))) = uint8(cdK)
	cdL = *(*int32)(unsafe.Add(a, uint32(p)+2404))
	*(*int32)(unsafe.Add(a, uint32(p)+2404)) = cdL + 1
	goto e4
anS:
	aX4 = *(*int32)(unsafe.Add(a, uint32(p)+2388))
	if aX4 != 0 {
		aXU = aX4
		goto anJ
	}
	goto anR
anT:
	aX3 = 0
	m.StepsLeft = b - 1
	Fn10874(m, aX3, aX3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
anU:
	aX2 = 0
	m.StepsLeft = b - 1
	Fn10874(m, aX2, aX2)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
anK:
	cCj = int64(*(*int32)(unsafe.Add(a, uint32(oG)+8)))
	cCk = *(*int64)(unsafe.Add(a, uint32(oG)))
	bhG = cCj + cCk*1000000000
	aXW = k - -64 + fT<<3
	aen = *(*int64)(unsafe.Add(a, uint32(aXW)))
	if uint64(bhG) < uint64(aen) {
		goto anV
	}
	Dg = bhG
anW:
	if fT != 0 {
		goto anX
	}
	*(*int64)(unsafe.Add(a, uint32(k)+1088)) = Dg
	aXY = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if aXY == 0 {
		goto anT
	}
	*(*int32)(unsafe.Add(a, uint32(k)+2244)) = aXY - 1
	cCl = *(*int64)(unsafe.Add(a, uint32(k)+64))
	aeo = cCl
anY:
	bhH = 9223372036854775807
	Dh = Dg - aeo
	if uint64(bhH) <= uint64(Dh) {
		goto anZ
	}
	bhI = Dh
an0:
	if 0 < Dh {
		goto an1
	}
	bhJ = Dh
an2:
	if uint64(aeo) < uint64(Dg) {
		goto an3
	}
	aep = bhJ
an4:
	aXZ = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if aXZ != 0 {
		goto an5
	}
an6:
	*(*int64)(unsafe.Add(a, uint32(aXW))) = 0
	aX1 = k + fT<<3
	cCn = *(*int64)(unsafe.Add(a, uint32(aX1)+1104))
	*(*int64)(unsafe.Add(a, uint32(aX1)+1104)) = cCn + aep
	m.G0 = oG + 16
	goto anS
anV:
	cdG = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2308)) = uint8(cdG)
	Dg = aen
	goto anW
anX:
	aXX = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if aXX == 0 {
		goto anU
	}
	*(*int32)(unsafe.Add(a, uint32(k)+2244)) = aXX - 1
	aeo = aen
	goto anY
anZ:
	bhI = bhH
	goto an0
an1:
	bhJ = int64(-9223372036854775807 - 1)
	goto an2
an3:
	aep = bhI
	goto an4
an5:
	cdH = *(*int32)(unsafe.Add(a, uint32(k)+48))
	aX0 = cdH + aXZ*2176 + fT<<3 - 2072
	cCm = *(*int64)(unsafe.Add(a, uint32(aX0)))
	*(*int64)(unsafe.Add(a, uint32(aX0))) = cCm + aep
	goto an6
an7:
	cdW = m.G0
	et = cdW - 16
	m.G0 = et
	aYb = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if aYb == 0 {
		goto an8
	}
	cdZ = *(*int32)(unsafe.Add(a, uint32(k)+2240))
	cd0 = int32(*(*uint8)(unsafe.Add(a, uint32(cdZ+aYb-1))))
	m.StepsLeft = b - 1
	cd1 = Fn914(m, 25349928, et)
	a = m.M
	b = m.StepsLeft
	cCq = int64(*(*int32)(unsafe.Add(a, uint32(et)+8)))
	cCr = *(*int64)(unsafe.Add(a, uint32(et)))
	aeq = cCq + cCr*1000000000
	aYc = 127
	oK = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if cd0 == aYc {
		goto an9
	}
	if oK == 0 {
		aYd = aYc
		goto li
	}
	cd2 = *(*int32)(unsafe.Add(a, uint32(k)+2240))
	Wh = int32(*(*uint8)(unsafe.Add(a, uint32(cd2+oK-1))))
	if 127 <= uint32(Wh) {
		aYd = Wh
		goto li
	}
	bhK = *(*int64)(unsafe.Add(a, uint32(k - -64 + Wh<<3)))
	if uint64(bhK) <= uint64(aeq) {
		goto aoa
	}
	cd3 = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2308)) = uint8(cd3)
	xT = oK
	Di = bhK
e6:
	cd4 = *(*int32)(unsafe.Add(a, uint32(k)+2240))
	*(*uint8)(unsafe.Add(a, uint32(cd4+xT))) = uint8(hQ)
	cd5 = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	*(*int32)(unsafe.Add(a, uint32(k)+2244)) = cd5 + 1
	if 127 <= uint32(hQ) {
		goto aob
	}
	*(*int64)(unsafe.Add(a, uint32(k+hQ<<3)+64)) = Di
	m.G0 = et + 16
	*(*int64)(unsafe.Add(a, uint32(aWk))) = 0
	aYe = 0
	*(*uint8)(unsafe.Add(a, uint32(aWk)+8)) = uint8(aYe)
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = -1
	cd6 = 259
	*(*uint16)(unsafe.Add(a, uint32(s)+33)) = uint16(cd6)
	cd7 = 2
	*(*uint8)(unsafe.Add(a, uint32(s)+32)) = uint8(cd7)
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 25399660
	cd8 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = cd8
	cd9 = m.G0
	ao = cd9 - 48
	m.G0 = ao
	aH = r + 2000
	hR = *(*int32)(unsafe.Add(a, uint32(aH)+168))
	*(*int32)(unsafe.Add(a, uint32(ao)+28)) = hR
	cea = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+160)))
	if hR != 0 {
		goto aoc
	}
	aYf = aYe
aod:
	Wi = aYf << 2
	Wj = hR + Wi
	*(*int32)(unsafe.Add(a, uint32(ao)+36)) = Wj
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = Wj
	aYg = Wj + Wi
	*(*int32)(unsafe.Add(a, uint32(ao)+32)) = aYg
	Wk = r + 2160
	if hR == 0 {
		goto lj
	}
	ceb = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1 < uint32(ceb) {
		goto lj
	}
	oL = hR + 4
aoe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aYh = oL + Wi
	if uint32(aYh) < uint32(aYg) {
		goto aof
	}
aog:
	*(*int32)(unsafe.Add(a, uint32(ao)+28)) = oL
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = aYh
lj:
	*(*int32)(unsafe.Add(a, uint32(ao)+40)) = Wk
	cCs = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(ao))) = cCs
	cCt = *(*int64)(unsafe.Add(a, uint32(ao)+32))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = cCt
	aYi = 0
	*(*uint16)(unsafe.Add(a, uint32(ao)+20)) = uint16(aYi)
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = Wk
	*(*uint16)(unsafe.Add(a, uint32(ao)+44)) = uint16(aYi)
	m.StepsLeft = b - 1
	Fn5906(m, ao+24)
	a = m.M
	b = m.StepsLeft
	aYj = *(*int32)(unsafe.Add(a, uint32(ao)))
	Wl = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if aYj != Wl {
		goto aoh
	}
aoi:
	m.StepsLeft = b - 1
	Fn5906(m, ao)
	a = m.M
	b = m.StepsLeft
	m.G0 = ao + 48
	aYM = *(*int32)(unsafe.Add(a, uint32(r)+1752))
	aYN = aYM
	x1 = aYM
aoj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ces = *(*int32)(unsafe.Add(a, uint32(r)+1756))
	if uint32(aYN+ces<<2) <= uint32(x1) {
		goto ld
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	aYO = *(*int32)(unsafe.Add(a, uint32(x2)+60))
	x3 = aYO
	aYP = aYO
aok:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cet = *(*int32)(unsafe.Add(a, uint32(x2)+64))
	if uint32(x3) < uint32(aYP+cet<<2) {
		goto aol
	}
aom:
	m.StepsLeft = b - 1
	Fn6441(m, x2+16, s+8)
	a = m.M
	b = m.StepsLeft
	aZr = x1 + 4
	aZs = *(*int32)(unsafe.Add(a, uint32(r)+1752))
	if uint32(aZs) <= uint32(aZr) {
		aYN = aZs
		x1 = aZr
		goto aoj
	}
	goto ld
anP:
	m.StepsLeft = b - 1
	Fn10874(m, oI, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	m.G0 = oH + 16
	goto an7
anL:
	hQ = 127
	goto e5
anM:
	cdN = *(*int32)(unsafe.Add(a, uint32(k)+2240))
	cdO = int32(*(*uint8)(unsafe.Add(a, uint32(cdN+aX5-1))))
	aX6 = cdO
	goto anN
anQ:
	m.StepsLeft = b - 1
	Fn10874(m, oJ, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aob:
	m.StepsLeft = b - 1
	Fn10874(m, hQ, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
li:
	m.StepsLeft = b - 1
	Fn10874(m, aYd, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
an8:
	m.StepsLeft = b - 1
	cdX = Fn914(m, 25349928, et)
	a = m.M
	b = m.StepsLeft
	cCo = int64(*(*int32)(unsafe.Add(a, uint32(et)+8)))
	cCp = *(*int64)(unsafe.Add(a, uint32(et)))
	cdY = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	xT = cdY
	Di = cCo + cCp*1000000000
	goto e6
an9:
	xT = oK
	Di = aeq
	goto e6
aoa:
	xT = oK
	Di = aeq
	goto e6
aoc:
	aYf = int32(1) << (uint(32-cea) % 32)
	goto aod
aof:
	cec = *(*int32)(unsafe.Add(a, uint32(oL)))
	if uint32(cec) < 2 {
		oL = oL + 4
		goto aoe
	}
	goto aog
aoh:
	aYk = aYj
aon:
	q++
	if q&1023 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Wm = *(*int32)(unsafe.Add(a, uint32(aYk)))
	ced = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Wm)))))
	if ced&1 != 0 {
		goto aoo
	}
	hS = Wm
aop:
	xU = *(*int32)(unsafe.Add(a, uint32(hS)+16))
	if xU == 0 {
		goto aoq
	}
	cef = 0
	ceg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(xU)))))
	if ceg&1 == cef {
		Wn = xU
		goto lk
	}
	ceh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(xU)))))
	Wn = ceh & -8
lk:
	Wo = *(*int32)(unsafe.Add(a, uint32(hS)))
	cei = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Wo)))))
	if cei&1 != 0 {
		goto aor
	}
	aYl = Wo
aos:
	aYm = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	cek = *(*int32)(unsafe.Add(a, uint32(hS)+8))
	bhL = *(*int64)(unsafe.Add(a, uint32(ao)))
	xV = base.I32_wrap_i64(int64(uint64(bhL) >> 32))
	cel = int32(*(*uint8)(unsafe.Add(a, uint32(xV))))
	if cel&1 != 0 {
		goto aot
	}
	*(*int32)(unsafe.Add(a, uint32(xV))) = 0
aou:
	cen = *(*int32)(unsafe.Add(a, uint32(aH)+172))
	aYo = 1
	*(*int32)(unsafe.Add(a, uint32(aH)+172)) = cen - aYo
	aYp = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+160)))
	aYq = 32 - aYp
	aYr = *(*int32)(unsafe.Add(a, uint32(aH)+168))
	aYs = -2
	xW = -1640531527
	xX = 5
	aYt = (base.I32_rotl((base.I32_rotl((base.I32_rotl((base.I32_rotl(aYl*xW, xX)^Wn)*xW, xX)^aYm&15)*xW, xX)^int32(uint32(aYm)>>6)&31)*xW, xX) ^ cek) * -480352335
	if uint32(aYt) <= uint32(aYo) {
		goto aov
	}
	xY = aYt & aYs
aow:
	aYu = int32(uint32(xY) >> (uint(aYp) % 32))
	aYv = 2
	xZ = aYr + aYu<<(uint(aYv)%32)
	Wp = *(*int32)(unsafe.Add(a, uint32(xZ)))
	if uint32(Wp) < uint32(aYv) {
		goto aox
	}
	aYx = -1
	aYy = xZ
	aYz = Wp
	Wq = 1
	aYA = aYu
aoy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Wr = 1
	*(*int32)(unsafe.Add(a, uint32(aYy))) = aYz | Wr
	aYB = *(*int32)(unsafe.Add(a, uint32(aH)+168))
	aYC = (Wq + aYA) & int32(int64(aYx<<(uint(aYq)%32))^int64(aYx))
	aYD = aYC << 2
	Ws = aYB + aYD
	Wt = *(*int32)(unsafe.Add(a, uint32(Ws)))
	if uint32(Wr) < uint32(Wt) {
		aYy = Ws
		aYz = Wt
		Wq = Wq + Wr
		aYA = aYC
		goto aoy
	}
	ceo = int32(*(*uint8)(unsafe.Add(a, uint32(Wk))))
	aYE = Ws
	aYF = Wt
	aYG = aYB + int32(1)<<(uint(32-ceo)%32)<<2 + aYD
aoz:
	if aYF == 1 {
		goto aoA
	}
	aYI = xY
aoB:
	*(*int32)(unsafe.Add(a, uint32(aYE))) = aYI
	*(*int32)(unsafe.Add(a, uint32(aYG))) = hS
	aYJ = 1
	*(*uint8)(unsafe.Add(a, uint32(ao)+20)) = uint8(aYJ)
	ceq = *(*int32)(unsafe.Add(a, uint32(aH)+172))
	*(*int32)(unsafe.Add(a, uint32(aH)+172)) = ceq + aYJ
	aYK = 4
	x0 = xV + aYK
	hT = base.I32_wrap_i64(bhL) + aYK
aoC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Wl) <= uint32(hT) {
		goto aoD
	}
	aYL = 4
	cer = *(*int32)(unsafe.Add(a, uint32(x0)))
	if uint32(cer) < 2 {
		x0 = x0 + aYL
		hT = hT + aYL
		goto aoC
	}
aoD:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = x0
	*(*int32)(unsafe.Add(a, uint32(ao))) = hT
	if hT != Wl {
		aYk = hT
		goto aon
	}
	goto aoi
aoo:
	cee = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Wm)))))
	hS = cee & -8
	goto aop
aoq:
	Wn = 0
	goto lk
aor:
	cej = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Wo)))))
	aYl = cej & -8
	goto aos
aot:
	aYn = 1
	*(*int32)(unsafe.Add(a, uint32(xV))) = aYn
	cem = *(*int32)(unsafe.Add(a, uint32(aH)+176))
	*(*int32)(unsafe.Add(a, uint32(aH)+176)) = cem + aYn
	goto aou
aov:
	xY = aYs
	goto aow
aox:
	if aYr != 0 {
		goto aoE
	}
	aYw = 0
aoF:
	aYE = xZ
	aYF = Wp
	aYG = xZ + aYw<<2
	goto aoz
aoE:
	aYw = int32(1) << (uint(aYq) % 32)
	goto aoF
aoA:
	cep = *(*int32)(unsafe.Add(a, uint32(aH)+176))
	aYH = 1
	*(*int32)(unsafe.Add(a, uint32(aH)+176)) = cep - aYH
	aYI = xY | aYH
	goto aoB
aol:
	bb = *(*int32)(unsafe.Add(a, uint32(x3)))
	ceu = m.G0
	x4 = ceu - 16
	m.G0 = x4
	aYQ = *(*int32)(unsafe.Add(a, uint32(bb)+896))
	*(*int64)(unsafe.Add(a, uint32(bb)+892)) = 0
	if aYQ != 0 {
		goto aoG
	}
aoH:
	oM = s + 8
	pS = 0
	*(*int64)(unsafe.Add(a, uint32(bb)+932)) = pS
	*(*int64)(unsafe.Add(a, uint32(bb)+924)) = pS
	*(*int64)(unsafe.Add(a, uint32(bb)+916)) = pS
	*(*int64)(unsafe.Add(a, uint32(bb)+908)) = pS
	*(*int64)(unsafe.Add(a, uint32(bb)+900)) = pS
	aYR = *(*int32)(unsafe.Add(a, uint32(bb)+232))
	if aYR == 0 {
		goto ll
	}
	cev = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+224)))
	aYS = int32(4) << (uint(32-cev) % 32)
	if aYS == 0 {
		goto ll
	}
	base.MemoryFill(m, aYR, int32(0), aYS)
ll:
	*(*int64)(unsafe.Add(a, uint32(bb)+236)) = 0
	cc = bb + 216
	aYT = *(*int32)(unsafe.Add(a, uint32(cc)+20))
	if aYT == 0 {
		goto aoI
	}
	aYW = aYT << 2
	if 12 <= uint32(aYW) {
		goto aoJ
	}
	Wu = 4
aoK:
	ceA = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	if ceA == 0 {
		goto e7
	}
	ceB = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+8)))
	if int32(uint32(Wu)>>(uint(32-ceB)%32)) != 0 {
		goto e7
	}
	m.StepsLeft = b - 1
	ceC = Fn5600(m, cc, Wu, 0)
	a = m.M
	b = m.StepsLeft
e7:
	x5 = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	ceD = 1
	*(*uint8)(unsafe.Add(a, uint32(oM)+20)) = uint8(ceD)
	if x5 == 0 {
		goto aoL
	}
	oN = bb + 72
	ceF = *(*int32)(unsafe.Add(a, uint32(oM)))
	ceG = *(*int32)(unsafe.Add(a, uint32(ceF)+12))
	m.StepsLeft = b - 1
	ceH = m.T0[ceG].(func(*base.Module, int32, int32, int32) int32)(m, oM, oN, 8538440)
	a = m.M
	b = m.StepsLeft
	ceI = 0
	*(*uint8)(unsafe.Add(a, uint32(oM)+20)) = uint8(ceI)
	if ceH != 0 {
		goto e8
	}
	aYY = *(*int32)(unsafe.Add(a, uint32(oN)))
	aYZ = 0
	*(*int32)(unsafe.Add(a, uint32(oN))) = aYZ
	if aYY == aYZ {
		goto p
	}
	oO = *(*int32)(unsafe.Add(a, uint32(aYY&-1048576)))
	if oO == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x4)+12)) = oN
	ceJ = int32(*(*uint8)(unsafe.Add(a, uint32(oO)+273)))
	if ceJ != 1 {
		goto p
	}
	ceK = *(*int32)(unsafe.Add(a, uint32(oO)+156))
	if oN == ceK {
		goto aoM
	}
	cu = oO + 128
	ceL = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	if ceL == 0 {
		goto p
	}
	oP = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	aY0 = -2
	Wv = *(*int32)(unsafe.Add(a, uint32(x4+12)))
	aY1 = Wv * -480352335
	if uint32(aY1) <= 1 {
		goto aoN
	}
	x6 = aY1 & aY0
aoO:
	aY2 = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	aY3 = int32(uint32(x6) >> (uint(aY2) % 32))
	aY4 = aY3 << 2
	aY5 = oP + aY4
	Ww = *(*int32)(unsafe.Add(a, uint32(aY5)))
	if Ww == 0 {
		goto p
	}
	aY6 = 32 - aY2
	if oP != 0 {
		goto aoP
	}
	aY7 = 0
aoQ:
	aY8 = oP + aY7<<2
	if x6 == Ww&-2 {
		goto aoR
	}
aoS:
	aY9 = -1
	aZa = int32(int64(aY9<<(uint(aY6)%32)) ^ int64(aY9))
	aZb = aZa & (aY3 + 1)
	aZc = oP + aZb<<2
	aZd = *(*int32)(unsafe.Add(a, uint32(aZc)))
	if aZd == 0 {
		goto p
	}
	Wx = 2
	Wy = aZd
	Wz = aZb
	aZe = aZc
aoT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x6 == Wy&-2 {
		goto aoU
	}
aoV:
	aZf = (Wx + Wz) & aZa
	aZg = oP + aZf<<2
	aZh = *(*int32)(unsafe.Add(a, uint32(aZg)))
	if aZh != 0 {
		Wx = Wx + 1
		Wy = aZh
		Wz = aZf
		aZe = aZg
		goto aoT
	}
p:
	ceT = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	aZl = x5 + 56
	bhM = *(*int64)(unsafe.Add(a, uint32(aZl)))
	de = base.I32_wrap_i64(bhM)
	if uint64(bhM) < 18446743571198377984 {
		goto e9
	}
	x8 = de & -1048576
	ceU = *(*int32)(unsafe.Add(a, uint32(x8)))
	if ceU != 0 {
		goto e9
	}
	WC = *(*int32)(unsafe.Add(a, uint32(x8)+32))
	ceV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(WC)+8))))
	if ceV == 0 {
		goto e9
	}
	ceW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x8+int32(uint32(de)>>6)&16380-192)))))
	if int32(uint32(ceW)>>(uint(int32(uint32(de)>>3))%32))&1 != 0 {
		goto lm
	}
	ceX = int32(*(*uint8)(unsafe.Add(a, uint32(WC)+16)))
	if ceX == 1 {
		goto aoW
	}
aoX:
	ce2 = *(*int32)(unsafe.Add(a, uint32(WC)+4))
	ce3 = int32(*(*uint8)(unsafe.Add(a, uint32(de&-4096)+4)))
	ce4 = *(*int32)(unsafe.Add(a, uint32(ce3<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, ce2, de, ce4)
	a = m.M
	b = m.StepsLeft
lm:
	*(*int64)(unsafe.Add(a, uint32(x5+56))) = 0
aoY:
	aZm = *(*int32)(unsafe.Add(a, uint32(de)+920))
	*(*int32)(unsafe.Add(a, uint32(de)+920)) = 0
	if aZm != 0 {
		goto aoZ
	}
ao0:
	aZn = x5 & -1048576
	ce6 = *(*int32)(unsafe.Add(a, uint32(aZn)))
	if ce6 == 0 {
		goto ao1
	}
ao2:
	m.StepsLeft = b - 1
	Fn1062(m, de)
	a = m.M
	b = m.StepsLeft
e8:
	m.G0 = x4 + 16
	aZp = x3 + 4
	aZq = *(*int32)(unsafe.Add(a, uint32(x2)+60))
	if uint32(aZq) <= uint32(aZp) {
		x3 = aZp
		aYP = aZq
		goto aok
	}
	goto aom
aoG:
	m.StepsLeft = b - 1
	Fn1062(m, aYQ)
	a = m.M
	b = m.StepsLeft
	goto aoH
aoI:
	aYU = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	if aYU != 0 {
		goto ao3
	}
ao4:
	aYV = 0
	*(*int32)(unsafe.Add(a, uint32(cc)+24)) = aYV
	*(*int32)(unsafe.Add(a, uint32(cc)+16)) = aYV
	cCu = *(*int64)(unsafe.Add(a, uint32(cc)+8))
	*(*int64)(unsafe.Add(a, uint32(cc)+8)) = cCu&-256 + 286
	goto e7
ao3:
	cew = *(*int32)(unsafe.Add(a, uint32(cc)))
	cex = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+8)))
	cey = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cew)+48)), base.Ui32(int32(8)<<(uint(32-cex)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, aYU)
	a = m.M
	b = m.StepsLeft
	goto ao4
aoJ:
	aYX = 1
	cez = base.I32_div_u_s(aYW|2, int32(3))
	Wu = aYX << (uint(0-base.I32_clz(cez-aYX)) % 32)
	goto aoK
aoL:
	ceE = 0
	*(*uint8)(unsafe.Add(a, uint32(oM)+20)) = uint8(ceE)
	goto e8
aoM:
	*(*int32)(unsafe.Add(a, uint32(oO)+156)) = 0
	goto p
aoN:
	x6 = aY0
	goto aoO
aoP:
	aY7 = int32(1) << (uint(aY6) % 32)
	goto aoQ
ln:
	if uint32(WA) < 2 {
		goto p
	}
	if WA&1 != 0 {
		goto ao5
	}
	*(*int32)(unsafe.Add(a, uint32(WB))) = 0
ao6:
	ceP = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aZj = 1
	aZk = ceP - aZj
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = aZk
	ceQ = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	ceR = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	if ceR != 0 {
		goto ao7
	}
	x7 = 0
ao8:
	if base.B2i32(uint32(x7) < 5)|base.B2i32(uint32(int32(uint32(x7)>>2)) < uint32(aZk)) != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ceS = Fn1135(m, cu, int32(uint32(x7)>>1))
	a = m.M
	b = m.StepsLeft
	goto p
aoR:
	ceM = *(*int32)(unsafe.Add(a, uint32(aY4+aY8)))
	if ceM == Wv {
		WA = Ww
		WB = aY5
		goto ln
	}
	goto aoS
aoU:
	ceN = *(*int32)(unsafe.Add(a, uint32(aY8+Wz<<2)))
	if ceN == Wv {
		WA = Wy
		WB = aZe
		goto ln
	}
	goto aoV
ao5:
	aZi = 1
	*(*int32)(unsafe.Add(a, uint32(WB))) = aZi
	ceO = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	*(*int32)(unsafe.Add(a, uint32(cu)+16)) = ceO + aZi
	goto ao6
ao7:
	x7 = aZj << (uint(32-ceQ) % 32)
	goto ao8
e9:
	*(*int64)(unsafe.Add(a, uint32(aZl))) = 0
	if de == 0 {
		goto e8
	}
	goto aoY
aoW:
	ceY = *(*int32)(unsafe.Add(a, uint32(x8)+4))
	ceZ = *(*int32)(unsafe.Add(a, uint32(ceY)+68))
	ce0 = m.G1
	ce1 = *(*int32)(unsafe.Add(a, uint32(ce0+172)))
	if ceZ != ce1 {
		goto lm
	}
	goto aoX
aoZ:
	m.StepsLeft = b - 1
	ce5 = Fn6637(m, aZm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ce5)
	a = m.M
	b = m.StepsLeft
	goto ao0
ao1:
	aZo = *(*int32)(unsafe.Add(a, uint32(aZn)+32))
	ce7 = *(*int32)(unsafe.Add(a, uint32(ceT+840)+16))
	if ce7 == 5 {
		goto ao9
	}
apa:
	ce9 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aZo)+48)), base.Ui32(int32(1040))))
	goto ao2
ao9:
	ce8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aZo)+56)), base.Ui32(int32(1040))))
	goto apa
anc:
	WD = aZt
	aZv = aZu << 2
apb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	WE = *(*int32)(unsafe.Add(a, uint32(WD)))
	cfc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(WE)))))
	if cfc&1 != 0 {
		goto apc
	}
	x9 = WE
apd:
	aZw = *(*int32)(unsafe.Add(a, uint32(x9)+12))
	if aZw&3 != 1 {
		goto lo
	}
	WF = aZw & -4
	if WF == 0 {
		goto lo
	}
	aZx = *(*int32)(unsafe.Add(a, uint32(WF)+8))
	if aZx != 0 {
		goto ape
	}
apf:
	aZy = x9 & -1048576
	cfe = *(*int32)(unsafe.Add(a, uint32(aZy)))
	if cfe == 0 {
		goto apg
	}
aph:
	m.StepsLeft = b - 1
	Fn1062(m, WF)
	a = m.M
	b = m.StepsLeft
lo:
	*(*int32)(unsafe.Add(a, uint32(x9)+12)) = 0
	aZA = 4
	aZB = aZv - aZA
	if aZB != 0 {
		WD = WD + aZA
		aZv = aZB
		goto apb
	}
	cfi = *(*int32)(unsafe.Add(a, uint32(aH)+288))
	WG = cfi
	goto and
apc:
	cfd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(WE)))))
	x9 = cfd & -8
	goto apd
ape:
	m.StepsLeft = b - 1
	Fn1062(m, aZx)
	a = m.M
	b = m.StepsLeft
	goto apf
apg:
	aZz = *(*int32)(unsafe.Add(a, uint32(aZy)+32))
	cff = *(*int32)(unsafe.Add(a, uint32(cfb+840)+16))
	if cff == 5 {
		goto api
	}
apj:
	cfh = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aZz)+48)), base.Ui32(int32(24))))
	goto aph
api:
	cfg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aZz)+56)), base.Ui32(int32(24))))
	goto apj
ane:
	m.StepsLeft = b - 1
	Fn1062(m, WG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aH)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+288)) = 4
	goto anf
ang:
	cfj = int32(*(*uint8)(unsafe.Add(a, uint32(df)+uint32(_consts[154]))))
	aZD = int32(4) << (uint(32-cfj) % 32)
	if aZD != 0 {
		goto apk
	}
apl:
	cfk = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[151])))
	aZE = cfk
	goto anh
apk:
	base.MemoryFill(m, aZC, int32(0), aZD)
	goto apl
anl:
	aZS = ye + aZO<<2
	aZT = ye
	aZU = 0
	goto ans
ann:
	cft = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(cft)
	goto anp
anq:
	cfC = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = cfC
	goto anr
ant:
	aZV = s + 8
	m.StepsLeft = b - 1
	Fn3441(m, WJ, aZV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3442(m, WJ, aZV, r)
	a = m.M
	b = m.StepsLeft
	goto anu
anv:
	WK = aZW
apm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZY = WK - 4
	cfE = *(*int32)(unsafe.Add(a, uint32(aZY)))
	cfF = *(*int32)(unsafe.Add(a, uint32(cfE)+8))
	m.StepsLeft = b - 1
	cfG = m.T0[cfF].(func(*base.Module, int32, int32, int32) int32)(m, aZY, s+8, 0)
	a = m.M
	b = m.StepsLeft
	aZZ = *(*int32)(unsafe.Add(a, uint32(WK)))
	if aZZ != aZX {
		WK = aZZ
		goto apm
	}
	goto anw
anx:
	m.StepsLeft = b - 1
	Fn4920(m, aZ0, s+8)
	a = m.M
	b = m.StepsLeft
	goto anz
anB:
	WM = *(*int32)(unsafe.Add(a, uint32(oR)))
	aZ2 = *(*int32)(unsafe.Add(a, uint32(WM)+96))
	aZ3 = WM + 92
	if aZ2 != aZ3 {
		goto apn
	}
	yf = WM
apo:
	aZ7 = *(*int32)(unsafe.Add(a, uint32(yf)+60))
	hU = aZ7
	aZ8 = aZ7
app:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cfR = *(*int32)(unsafe.Add(a, uint32(yf)+64))
	if uint32(hU) < uint32(aZ8+cfR<<2) {
		goto apq
	}
apr:
	a0F = oR + 4
	WW = *(*int32)(unsafe.Add(a, uint32(r)+1752))
	if uint32(WW) <= uint32(a0F) {
		WL = WW
		oR = a0F
		goto anA
	}
	WX = WW
	goto anC
apn:
	fV = aZ2
aps:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ4 = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	aZ5 = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+372)) = aZ5
	cfI = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(cfI)
	if aZ5 == 0 {
		goto apt
	}
	cfK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cfL = *(*int32)(unsafe.Add(a, uint32(cfK)+12))
	m.StepsLeft = b - 1
	cfM = m.T0[cfL].(func(*base.Module, int32, int32, int32) int32)(m, s+8, s+372, 8538110)
	a = m.M
	b = m.StepsLeft
	cfN = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(cfN)
	if cfM != 0 {
		goto lp
	}
	cfO = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	aZ6 = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(cfO))) = aZ6
	cfP = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ6)+4)) = cfP
	*(*int64)(unsafe.Add(a, uint32(fV))) = 0
lp:
	if aZ4 != aZ3 {
		fV = aZ4
		goto aps
	}
	cfQ = *(*int32)(unsafe.Add(a, uint32(oR)))
	yf = cfQ
	goto apo
apt:
	cfJ = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(cfJ)
	goto lp
apq:
	aZ9 = *(*int32)(unsafe.Add(a, uint32(hU)))
	a0a = s + 8
	m.StepsLeft = b - 1
	Fn5653(m, aZ9+664, a0a)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5654(m, aZ9+744, a0a)
	a = m.M
	b = m.StepsLeft
	WN = *(*int32)(unsafe.Add(a, uint32(hU)))
	cfS = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(cfS)
	yg = *(*int32)(unsafe.Add(a, uint32(WN)+72))
	if yg == 0 {
		goto apu
	}
	oS = WN + 72
	cfU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cfV = *(*int32)(unsafe.Add(a, uint32(cfU)+12))
	m.StepsLeft = b - 1
	cfW = m.T0[cfV].(func(*base.Module, int32, int32, int32) int32)(m, s+8, oS, 8538440)
	a = m.M
	b = m.StepsLeft
	cfX = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(cfX)
	if cfW != 0 {
		goto fa
	}
	a0b = *(*int32)(unsafe.Add(a, uint32(oS)))
	a0c = 0
	*(*int32)(unsafe.Add(a, uint32(oS))) = a0c
	if a0b == a0c {
		goto q
	}
	oT = *(*int32)(unsafe.Add(a, uint32(a0b&-1048576)))
	if oT == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s)+372)) = oS
	cfY = int32(*(*uint8)(unsafe.Add(a, uint32(oT)+273)))
	if cfY != 1 {
		goto q
	}
	cfZ = *(*int32)(unsafe.Add(a, uint32(oT)+156))
	if oS == cfZ {
		goto apv
	}
	cv = oT + 128
	cf0 = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if cf0 == 0 {
		goto q
	}
	oU = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	a0d = -2
	WO = *(*int32)(unsafe.Add(a, uint32(s+372)))
	a0e = WO * -480352335
	if uint32(a0e) <= 1 {
		goto apw
	}
	yh = a0e & a0d
apx:
	a0f = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	a0g = int32(uint32(yh) >> (uint(a0f) % 32))
	a0h = a0g << 2
	a0i = oU + a0h
	WP = *(*int32)(unsafe.Add(a, uint32(a0i)))
	if WP == 0 {
		goto q
	}
	a0j = 32 - a0f
	if oU != 0 {
		goto apy
	}
	a0k = 0
apz:
	a0l = oU + a0k<<2
	if yh == WP&-2 {
		goto apA
	}
apB:
	a0m = -1
	a0n = int32(int64(a0m<<(uint(a0j)%32)) ^ int64(a0m))
	a0o = a0n & (a0g + 1)
	a0p = oU + a0o<<2
	a0q = *(*int32)(unsafe.Add(a, uint32(a0p)))
	if a0q == 0 {
		goto q
	}
	WQ = 2
	WR = a0q
	WS = a0o
	a0r = a0p
apC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if yh == WR&-2 {
		goto apD
	}
apE:
	a0s = (WQ + WS) & a0n
	a0t = oU + a0s<<2
	a0u = *(*int32)(unsafe.Add(a, uint32(a0t)))
	if a0u != 0 {
		WQ = WQ + 1
		WR = a0u
		WS = a0s
		a0r = a0t
		goto apC
	}
q:
	cf8 = *(*int32)(unsafe.Add(a, uint32(WN)+8))
	a0y = yg + 56
	bhN = *(*int64)(unsafe.Add(a, uint32(a0y)))
	dg = base.I32_wrap_i64(bhN)
	if uint64(bhN) < 18446743571198377984 {
		goto fb
	}
	yj = dg & -1048576
	cf9 = *(*int32)(unsafe.Add(a, uint32(yj)))
	if cf9 != 0 {
		goto fb
	}
	WV = *(*int32)(unsafe.Add(a, uint32(yj)+32))
	cga = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(WV)+8))))
	if cga == 0 {
		goto fb
	}
	cgb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(yj+int32(uint32(dg)>>6)&16380-192)))))
	if int32(uint32(cgb)>>(uint(int32(uint32(dg)>>3))%32))&1 != 0 {
		goto lq
	}
	cgc = int32(*(*uint8)(unsafe.Add(a, uint32(WV)+16)))
	if cgc == 1 {
		goto apF
	}
apG:
	cgh = *(*int32)(unsafe.Add(a, uint32(WV)+4))
	cgi = int32(*(*uint8)(unsafe.Add(a, uint32(dg&-4096)+4)))
	cgj = *(*int32)(unsafe.Add(a, uint32(cgi<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, cgh, dg, cgj)
	a = m.M
	b = m.StepsLeft
lq:
	*(*int64)(unsafe.Add(a, uint32(yg+56))) = 0
apH:
	a0z = *(*int32)(unsafe.Add(a, uint32(dg)+920))
	*(*int32)(unsafe.Add(a, uint32(dg)+920)) = 0
	if a0z != 0 {
		goto apI
	}
apJ:
	a0A = yg & -1048576
	cgl = *(*int32)(unsafe.Add(a, uint32(a0A)))
	if cgl == 0 {
		goto apK
	}
apL:
	m.StepsLeft = b - 1
	Fn1062(m, dg)
	a = m.M
	b = m.StepsLeft
fa:
	cgp = *(*int32)(unsafe.Add(a, uint32(hU)))
	a0C = *(*int32)(unsafe.Add(a, uint32(cgp)+656))
	if a0C != 0 {
		goto apM
	}
apN:
	a0D = hU + 4
	a0E = *(*int32)(unsafe.Add(a, uint32(yf)+60))
	if uint32(a0E) <= uint32(a0D) {
		hU = a0D
		aZ8 = a0E
		goto app
	}
	goto apr
apu:
	cfT = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(cfT)
	goto fa
apv:
	*(*int32)(unsafe.Add(a, uint32(oT)+156)) = 0
	goto q
apw:
	yh = a0d
	goto apx
apy:
	a0k = int32(1) << (uint(a0j) % 32)
	goto apz
lr:
	if uint32(WT) < 2 {
		goto q
	}
	if WT&1 != 0 {
		goto apO
	}
	*(*int32)(unsafe.Add(a, uint32(WU))) = 0
apP:
	cf4 = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	a0w = 1
	a0x = cf4 - a0w
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = a0x
	cf5 = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	cf6 = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	if cf6 != 0 {
		goto apQ
	}
	yi = 0
apR:
	if base.B2i32(uint32(yi) < 5)|base.B2i32(uint32(int32(uint32(yi)>>2)) < uint32(a0x)) != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	cf7 = Fn1135(m, cv, int32(uint32(yi)>>1))
	a = m.M
	b = m.StepsLeft
	goto q
apA:
	cf1 = *(*int32)(unsafe.Add(a, uint32(a0h+a0l)))
	if cf1 == WO {
		WT = WP
		WU = a0i
		goto lr
	}
	goto apB
apD:
	cf2 = *(*int32)(unsafe.Add(a, uint32(a0l+WS<<2)))
	if cf2 == WO {
		WT = WR
		WU = a0r
		goto lr
	}
	goto apE
apO:
	a0v = 1
	*(*int32)(unsafe.Add(a, uint32(WU))) = a0v
	cf3 = *(*int32)(unsafe.Add(a, uint32(cv)+16))
	*(*int32)(unsafe.Add(a, uint32(cv)+16)) = cf3 + a0v
	goto apP
apQ:
	yi = a0w << (uint(32-cf5) % 32)
	goto apR
fb:
	*(*int64)(unsafe.Add(a, uint32(a0y))) = 0
	if dg == 0 {
		goto fa
	}
	goto apH
apF:
	cgd = *(*int32)(unsafe.Add(a, uint32(yj)+4))
	cge = *(*int32)(unsafe.Add(a, uint32(cgd)+68))
	cgf = m.G1
	cgg = *(*int32)(unsafe.Add(a, uint32(cgf+172)))
	if cge != cgg {
		goto lq
	}
	goto apG
apI:
	m.StepsLeft = b - 1
	cgk = Fn6637(m, a0z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cgk)
	a = m.M
	b = m.StepsLeft
	goto apJ
apK:
	a0B = *(*int32)(unsafe.Add(a, uint32(a0A)+32))
	cgm = *(*int32)(unsafe.Add(a, uint32(cf8+840)+16))
	if cgm == 5 {
		goto apS
	}
apT:
	cgo = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(a0B)+48)), base.Ui32(int32(1040))))
	goto apL
apS:
	cgn = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(a0B)+56)), base.Ui32(int32(1040))))
	goto apT
apM:
	m.StepsLeft = b - 1
	Fn6503(m, a0C, s+8)
	a = m.M
	b = m.StepsLeft
	goto apN
anE:
	a0G = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	if a0G != 0 {
		goto apU
	}
	W1 = WY
apV:
	a0R = yk + 4
	if uint32(W1) <= uint32(a0R) {
		WY = W1
		yk = a0R
		goto anD
	}
	goto anF
apU:
	oV = *(*int32)(unsafe.Add(a, uint32(yk)))
	WZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
	a0H = a0G << 3
	W0 = a0H - 8
	a0I = 24
	if W0&a0I != a0I {
		goto apW
	}
	a0O = WZ
apX:
	if 24 <= uint32(W0) {
		goto apY
	}
apZ:
	cgB = *(*int32)(unsafe.Add(a, uint32(r)+1752))
	W1 = cgB
	goto apV
apW:
	a0J = 3
	yl = WZ
	a0K = 0 - (int32(uint32(W0)>>(uint(a0J)%32))+1)&a0J
ap0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0L = 8
	cgr = *(*int32)(unsafe.Add(a, uint32(yl+4)))
	cgs = *(*int32)(unsafe.Add(a, uint32(yl)))
	m.StepsLeft = b - 1
	m.T0[cgs].(func(*base.Module, int32, int32, int32))(m, s+a0L, oV, cgr)
	a = m.M
	b = m.StepsLeft
	a0M = yl + a0L
	a0N = a0K + 1
	if a0N != 0 {
		yl = a0M
		a0K = a0N
		goto ap0
	}
	a0O = a0M
	goto apX
apY:
	cw = a0O
ap1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0P = 8
	ym = s + a0P
	cgt = *(*int32)(unsafe.Add(a, uint32(cw+4)))
	cgu = *(*int32)(unsafe.Add(a, uint32(cw)))
	m.StepsLeft = b - 1
	m.T0[cgu].(func(*base.Module, int32, int32, int32))(m, ym, oV, cgt)
	a = m.M
	b = m.StepsLeft
	cgv = *(*int32)(unsafe.Add(a, uint32(cw+12)))
	cgw = *(*int32)(unsafe.Add(a, uint32(cw+a0P)))
	m.StepsLeft = b - 1
	m.T0[cgw].(func(*base.Module, int32, int32, int32))(m, ym, oV, cgv)
	a = m.M
	b = m.StepsLeft
	cgx = *(*int32)(unsafe.Add(a, uint32(cw+20)))
	cgy = *(*int32)(unsafe.Add(a, uint32(cw+16)))
	m.StepsLeft = b - 1
	m.T0[cgy].(func(*base.Module, int32, int32, int32))(m, ym, oV, cgx)
	a = m.M
	b = m.StepsLeft
	cgz = *(*int32)(unsafe.Add(a, uint32(cw+28)))
	cgA = *(*int32)(unsafe.Add(a, uint32(cw+24)))
	m.StepsLeft = b - 1
	m.T0[cgA].(func(*base.Module, int32, int32, int32))(m, ym, oV, cgz)
	a = m.M
	b = m.StepsLeft
	a0Q = cw + 32
	if a0Q != WZ+a0H {
		cw = a0Q
		goto ap1
	}
	goto apZ
anG:
	cgC = *(*int32)(unsafe.Add(a, uint32(p)+2384))
	cgD = int32(*(*uint8)(unsafe.Add(a, uint32(cgC+a0S-1))))
	a0T = cgD
	goto anH
ap2:
	cgI = *(*int32)(unsafe.Add(a, uint32(p)+2388))
	if cgI != 0 {
		goto a5
	}
	a02 = *(*int32)(unsafe.Add(a, uint32(p)+2404))
	if a02 == 0 {
		goto a5
	}
	cgJ = *(*int32)(unsafe.Add(a, uint32(p)+2400))
	cgK = int32(*(*uint8)(unsafe.Add(a, uint32(cgJ+a02-1))))
	if cgK != 128 {
		goto a5
	}
	cgL = m.G0
	cd = cgL - 16
	m.G0 = cd
	a03 = *(*int32)(unsafe.Add(a, uint32(k)+2260))
	if a03 != 0 {
		goto ap3
	}
	a06 = 0
	m.StepsLeft = b - 1
	Fn10874(m, a06, a06)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap4:
	a01 = 0
	m.StepsLeft = b - 1
	Fn10874(m, a01, a01)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap5:
	a00 = 0
	m.StepsLeft = b - 1
	Fn10874(m, a00, a00)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
anI:
	cCw = int64(*(*int32)(unsafe.Add(a, uint32(oW)+8)))
	cCx = *(*int64)(unsafe.Add(a, uint32(oW)))
	bhO = cCw + cCx*1000000000
	a0U = k - -64 + hV<<3
	aer = *(*int64)(unsafe.Add(a, uint32(a0U)))
	if uint64(bhO) < uint64(aer) {
		goto ap6
	}
	Dj = bhO
ap7:
	if hV != 0 {
		goto ap8
	}
	*(*int64)(unsafe.Add(a, uint32(k)+1088)) = Dj
	a0W = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if a0W == 0 {
		goto ap4
	}
	*(*int32)(unsafe.Add(a, uint32(k)+2244)) = a0W - 1
	cCy = *(*int64)(unsafe.Add(a, uint32(k)+64))
	aes = cCy
ap9:
	bhP = 9223372036854775807
	Dk = Dj - aes
	if uint64(bhP) <= uint64(Dk) {
		goto aqa
	}
	bhQ = Dk
aqb:
	if 0 < Dk {
		goto aqc
	}
	bhR = Dk
aqd:
	if uint64(aes) < uint64(Dj) {
		goto aqe
	}
	aet = bhR
aqf:
	a0X = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if a0X != 0 {
		goto aqg
	}
aqh:
	*(*int64)(unsafe.Add(a, uint32(a0U))) = 0
	a0Z = k + hV<<3
	cCA = *(*int64)(unsafe.Add(a, uint32(a0Z)+1104))
	*(*int64)(unsafe.Add(a, uint32(a0Z)+1104)) = cCA + aet
	m.G0 = oW + 16
	goto ap2
ap6:
	cgG = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2308)) = uint8(cgG)
	Dj = aer
	goto ap7
ap8:
	a0V = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if a0V == 0 {
		goto ap5
	}
	*(*int32)(unsafe.Add(a, uint32(k)+2244)) = a0V - 1
	aes = aer
	goto ap9
aqa:
	bhQ = bhP
	goto aqb
aqc:
	bhR = int64(-9223372036854775807 - 1)
	goto aqd
aqe:
	aet = bhQ
	goto aqf
aqg:
	cgH = *(*int32)(unsafe.Add(a, uint32(k)+48))
	a0Y = cgH + a0X*2176 + hV<<3 - 2072
	cCz = *(*int64)(unsafe.Add(a, uint32(a0Y)))
	*(*int64)(unsafe.Add(a, uint32(a0Y))) = cCz + aet
	goto aqh
a5:
	cgY = *(*int32)(unsafe.Add(a, uint32(r)+2336))
	if cgY != 1 {
		goto ali
	}
	*(*int32)(unsafe.Add(a, uint32(r)+2336)) = 0
	if xD != 0 {
		goto aqi
	}
	a08 = r
aqj:
	cgZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[18]))) = cgZ + 1
	yo = a08
	a09 = r
	goto amW
ls:
	m.StepsLeft = b - 1
	Fn10874(m, a07, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap3:
	W2 = a03 - 1
	*(*int32)(unsafe.Add(a, uint32(k)+2260)) = W2
	if W2 == 0 {
		goto lt
	}
	W3 = W2
aqk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cgM = *(*int32)(unsafe.Add(a, uint32(k)+2256))
	W4 = int32(*(*uint8)(unsafe.Add(a, uint32(cgM+W3-1))))
	if uint32((W4-127)&255) < 2 {
		goto lt
	}
	*(*int32)(unsafe.Add(a, uint32(k)+2260)) = W3 - 1
	if W4 != 0 {
		goto aql
	}
	bhS = *(*int64)(unsafe.Add(a, uint32(k)+1088))
	m.StepsLeft = b - 1
	cgN = Fn914(m, 25349928, cd)
	a = m.M
	b = m.StepsLeft
	cCB = *(*int64)(unsafe.Add(a, uint32(k)+1096))
	bhT = 9223372036854775807
	cCC = int64(*(*int32)(unsafe.Add(a, uint32(cd)+8)))
	cCD = *(*int64)(unsafe.Add(a, uint32(cd)))
	bhU = cCC + cCD*1000000000
	Dl = bhU - bhS
	if uint64(bhT) <= uint64(Dl) {
		goto aqm
	}
	bhV = Dl
aqn:
	if 0 < Dl {
		goto aqo
	}
	bhW = Dl
aqp:
	if uint64(bhS) < uint64(bhU) {
		goto aqq
	}
	bhX = bhW
aqr:
	*(*int64)(unsafe.Add(a, uint32(k)+1096)) = cCB + bhX
	a04 = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if a04 == 0 {
		goto aqs
	}
	cgQ = *(*int32)(unsafe.Add(a, uint32(k)+2240))
	cgR = int32(*(*uint8)(unsafe.Add(a, uint32(cgQ+a04-1))))
	m.StepsLeft = b - 1
	cgS = Fn914(m, 25349928, cd)
	a = m.M
	b = m.StepsLeft
	cCG = int64(*(*int32)(unsafe.Add(a, uint32(cd)+8)))
	cCH = *(*int64)(unsafe.Add(a, uint32(cd)))
	aeu = cCG + cCH*1000000000
	oX = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if cgR == 127 {
		goto aqt
	}
	if oX == 0 {
		goto aqu
	}
	cgT = *(*int32)(unsafe.Add(a, uint32(k)+2240))
	W5 = int32(*(*uint8)(unsafe.Add(a, uint32(cgT+oX-1))))
	if 127 <= uint32(W5) {
		a07 = W5
		goto ls
	}
	bhY = *(*int64)(unsafe.Add(a, uint32(k - -64 + W5<<3)))
	if uint64(bhY) <= uint64(aeu) {
		goto aqv
	}
	cgU = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2308)) = uint8(cgU)
	yn = oX
	Dm = bhY
fc:
	cgV = *(*int32)(unsafe.Add(a, uint32(k)+2240))
	cgW = 0
	*(*uint8)(unsafe.Add(a, uint32(cgV+yn))) = uint8(cgW)
	*(*int64)(unsafe.Add(a, uint32(k)+64)) = Dm
	cgX = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	*(*int32)(unsafe.Add(a, uint32(k)+2244)) = cgX + 1
aqw:
	a05 = *(*int32)(unsafe.Add(a, uint32(k)+2260))
	if a05 != 0 {
		W3 = a05
		goto aqk
	}
lt:
	m.G0 = cd + 16
	goto a5
aql:
	m.StepsLeft = b - 1
	Fn3730(m, k, W4)
	a = m.M
	b = m.StepsLeft
	goto aqw
aqm:
	bhV = bhT
	goto aqn
aqo:
	bhW = int64(-9223372036854775807 - 1)
	goto aqp
aqq:
	bhX = bhV
	goto aqr
aqs:
	m.StepsLeft = b - 1
	cgO = Fn914(m, 25349928, cd)
	a = m.M
	b = m.StepsLeft
	cCE = int64(*(*int32)(unsafe.Add(a, uint32(cd)+8)))
	cCF = *(*int64)(unsafe.Add(a, uint32(cd)))
	cgP = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	yn = cgP
	Dm = cCE + cCF*1000000000
	goto fc
aqt:
	yn = oX
	Dm = aeu
	goto fc
aqu:
	a07 = 127
	goto ls
aqv:
	yn = oX
	Dm = aeu
	goto fc
aqi:
	*(*int32)(unsafe.Add(a, uint32(VL)+2336)) = r
	a08 = xD
	goto aqj
amX:
	a1c = 8
	W6 = s + a1c
	cg5 = m.G0
	yp = cg5 - 16
	m.G0 = yp
	cg6 = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	a1d = Fn918(m, cg6, 1, yp+a1c)
	a = m.M
	b = m.StepsLeft
	if a1d != 0 {
		goto aqx
	}
	*(*int32)(unsafe.Add(a, uint32(W6)+12)) = 0
	bhZ = *(*int64)(unsafe.Add(a, uint32(yp)+8))
	bh0 = 1000000000
	bh1 = base.I64_div_u_s(bhZ, bh0)
	*(*int64)(unsafe.Add(a, uint32(W6))) = bh1
	cCJ = bhZ - bh1*bh0
	*(*uint32)(unsafe.Add(a, uint32(W6)+8)) = uint32(cCJ)
aqy:
	m.G0 = yp + 16
	cg8 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+32)))
	if cg8 != 0 {
		goto bc
	}
	cCK = *(*int64)(unsafe.Add(a, uint32(br)+24))
	cCL = int64(*(*int32)(unsafe.Add(a, uint32(s)+16)))
	cCM = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if uint64(cCK) <= uint64(cCL+cCM*1000000000) {
		goto e2
	}
	goto amY
aqx:
	cg7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(cg7+40))) = a1d
	goto aqy
aqz:
	z9 = a11
	goto ak
aqA:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
alk:
	W7 = *(*int32)(unsafe.Add(a, uint32(p)+2388))
	if W7 == 0 {
		goto fd
	}
	cg9 = *(*int32)(unsafe.Add(a, uint32(p)+2384))
	cha = int32(*(*uint8)(unsafe.Add(a, uint32(cg9+W7-1))))
	if cha != 0 {
		goto fd
	}
	a1f = W7
aqB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	chb = *(*int32)(unsafe.Add(a, uint32(p)+2400))
	chc = *(*int32)(unsafe.Add(a, uint32(p)+2404))
	chd = *(*int32)(unsafe.Add(a, uint32(p)+2384))
	a1g = 1
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(chd+a1f-a1g))))
	*(*uint8)(unsafe.Add(a, uint32(chb+chc))) = uint8(fW)
	che = *(*int32)(unsafe.Add(a, uint32(p)+2404))
	*(*int32)(unsafe.Add(a, uint32(p)+2404)) = che + a1g
	chf = m.G0
	oY = chf - 16
	m.G0 = oY
	m.StepsLeft = b - 1
	chg = Fn914(m, 25349928, oY)
	a = m.M
	b = m.StepsLeft
	if uint32(fW) < 127 {
		goto aqC
	}
	m.StepsLeft = b - 1
	Fn10874(m, fW, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fd:
	m.StepsLeft = b - 1
	chn = Fn3718(m, k, 59)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3730(m, k, chn)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(s)+384)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+380)) = -1
	cho = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+392)) = uint8(cho)
	chp = 259
	*(*uint16)(unsafe.Add(a, uint32(s)+397)) = uint16(chp)
	*(*int32)(unsafe.Add(a, uint32(s)+372)) = 25399660
	oZ = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(s)+376)) = oZ
	chq = 2
	*(*uint8)(unsafe.Add(a, uint32(s)+396)) = uint8(chq)
	chr = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(oZ)+4020)), base.Ui32(int32(1))))
	a1q = *(*int32)(unsafe.Add(a, uint32(oZ)+944))
	if a1q != 0 {
		goto aqD
	}
aqE:
	chu = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(oZ)+4020)), base.Ui32(int32(1))))
	m.StepsLeft = b - 1
	Fn3709(m, p, s+372)
	a = m.M
	b = m.StepsLeft
	a1z = *(*int32)(unsafe.Add(a, uint32(p)))
	chv = m.G0
	dh = chv - 80
	m.G0 = dh
	chw = *(*int32)(unsafe.Add(a, uint32(a1z)+68))
	a1A = *(*int32)(unsafe.Add(a, uint32(chw)+132))
	if a1A == 0 {
		goto fe
	}
	ys = a1A
aqF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	chx = int32(*(*uint8)(unsafe.Add(a, uint32(ys)+34)))
	if chx == 0 {
		goto aqG
	}
	W9 = ys
aqH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	chy = Fn6588(m, dh+4, W9, 0)
	a = m.M
	b = m.StepsLeft
aqI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	chz = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	switch chz {
	case 0:
		goto ff
	case 1:
		goto aqJ
	case 2:
		goto aqK
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
aqL:
	chj = *(*int32)(unsafe.Add(a, uint32(p)+2400))
	chk = *(*int32)(unsafe.Add(a, uint32(p)+2404))
	chl = 128
	*(*uint8)(unsafe.Add(a, uint32(chj+chk))) = uint8(chl)
	chm = *(*int32)(unsafe.Add(a, uint32(p)+2404))
	*(*int32)(unsafe.Add(a, uint32(p)+2404)) = chm + 1
	goto fd
aqM:
	a1p = *(*int32)(unsafe.Add(a, uint32(p)+2388))
	if a1p != 0 {
		a1f = a1p
		goto aqB
	}
	goto aqL
aqN:
	a1o = 0
	m.StepsLeft = b - 1
	Fn10874(m, a1o, a1o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aqO:
	a1n = 0
	m.StepsLeft = b - 1
	Fn10874(m, a1n, a1n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aqC:
	cCN = int64(*(*int32)(unsafe.Add(a, uint32(oY)+8)))
	cCO = *(*int64)(unsafe.Add(a, uint32(oY)))
	bh2 = cCN + cCO*1000000000
	a1h = k - -64 + fW<<3
	aev = *(*int64)(unsafe.Add(a, uint32(a1h)))
	if uint64(bh2) < uint64(aev) {
		goto aqP
	}
	Dn = bh2
aqQ:
	if fW != 0 {
		goto aqR
	}
	*(*int64)(unsafe.Add(a, uint32(k)+1088)) = Dn
	a1j = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if a1j == 0 {
		goto aqN
	}
	*(*int32)(unsafe.Add(a, uint32(k)+2244)) = a1j - 1
	cCP = *(*int64)(unsafe.Add(a, uint32(k)+64))
	aew = cCP
aqS:
	bh3 = 9223372036854775807
	Do = Dn - aew
	if uint64(bh3) <= uint64(Do) {
		goto aqT
	}
	bh4 = Do
aqU:
	if 0 < Do {
		goto aqV
	}
	bh5 = Do
aqW:
	if uint64(aew) < uint64(Dn) {
		goto aqX
	}
	aex = bh5
aqY:
	a1k = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if a1k != 0 {
		goto aqZ
	}
aq0:
	*(*int64)(unsafe.Add(a, uint32(a1h))) = 0
	a1m = k + fW<<3
	cCR = *(*int64)(unsafe.Add(a, uint32(a1m)+1104))
	*(*int64)(unsafe.Add(a, uint32(a1m)+1104)) = cCR + aex
	m.G0 = oY + 16
	goto aqM
aqP:
	chh = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2308)) = uint8(chh)
	Dn = aev
	goto aqQ
aqR:
	a1i = *(*int32)(unsafe.Add(a, uint32(k)+2244))
	if a1i == 0 {
		goto aqO
	}
	*(*int32)(unsafe.Add(a, uint32(k)+2244)) = a1i - 1
	aew = aev
	goto aqS
aqT:
	bh4 = bh3
	goto aqU
aqV:
	bh5 = int64(-9223372036854775807 - 1)
	goto aqW
aqX:
	aex = bh4
	goto aqY
aqZ:
	chi = *(*int32)(unsafe.Add(a, uint32(k)+48))
	a1l = chi + a1k*2176 + fW<<3 - 2072
	cCQ = *(*int64)(unsafe.Add(a, uint32(a1l)))
	*(*int64)(unsafe.Add(a, uint32(a1l))) = cCQ + aex
	goto aq0
aqD:
	a1r = *(*int32)(unsafe.Add(a, uint32(oZ)+940))
	yq = a1r
aq1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	chs = *(*int32)(unsafe.Add(a, uint32(yq)))
	m.StepsLeft = b - 1
	Fn3839(m, chs+1768, s+372)
	a = m.M
	b = m.StepsLeft
	W8 = *(*int32)(unsafe.Add(a, uint32(yq)))
	a1s = *(*int32)(unsafe.Add(a, uint32(W8)+1752))
	yr = a1s
	a1t = a1s
aq2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cht = *(*int32)(unsafe.Add(a, uint32(W8)+1756))
	if uint32(yr) < uint32(a1t+cht<<2) {
		goto aq3
	}
aq4:
	a1y = yq + 4
	if a1y != a1r+a1q<<2 {
		yq = a1y
		goto aq1
	}
	goto aqE
aq3:
	a1u = *(*int32)(unsafe.Add(a, uint32(yr)))
	a1v = s + 372
	m.StepsLeft = b - 1
	Fn6441(m, a1u+16, a1v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6437(m, a1u, a1v, 0)
	a = m.M
	b = m.StepsLeft
	a1w = yr + 4
	a1x = *(*int32)(unsafe.Add(a, uint32(W8)+1752))
	if uint32(a1x) <= uint32(a1w) {
		yr = a1w
		a1t = a1x
		goto aq2
	}
	goto aq4
fe:
	m.G0 = dh + 80
	Xa = *(*int32)(unsafe.Add(a, uint32(p)+2388))
	if Xa == 0 {
		goto lu
	}
	chF = *(*int32)(unsafe.Add(a, uint32(p)+2384))
	chG = int32(*(*uint8)(unsafe.Add(a, uint32(chF+Xa-1))))
	if chG != 0 {
		goto lu
	}
	a1D = Xa
aq5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	chH = *(*int32)(unsafe.Add(a, uint32(p)+2400))
	chI = *(*int32)(unsafe.Add(a, uint32(p)+2404))
	chJ = *(*int32)(unsafe.Add(a, uint32(p)+2384))
	a1E = 1
	a1F = int32(*(*uint8)(unsafe.Add(a, uint32(chJ+a1D-a1E))))
	*(*uint8)(unsafe.Add(a, uint32(chH+chI))) = uint8(a1F)
	chK = *(*int32)(unsafe.Add(a, uint32(p)+2404))
	*(*int32)(unsafe.Add(a, uint32(p)+2404)) = chK + a1E
	m.StepsLeft = b - 1
	Fn3729(m, k, a1F)
	a = m.M
	b = m.StepsLeft
	a1G = *(*int32)(unsafe.Add(a, uint32(p)+2388))
	if a1G != 0 {
		a1D = a1G
		goto aq5
	}
	chL = *(*int32)(unsafe.Add(a, uint32(p)+2400))
	chM = *(*int32)(unsafe.Add(a, uint32(p)+2404))
	chN = 128
	*(*uint8)(unsafe.Add(a, uint32(chL+chM))) = uint8(chN)
	chO = *(*int32)(unsafe.Add(a, uint32(p)+2404))
	*(*int32)(unsafe.Add(a, uint32(p)+2404)) = chO + 1
lu:
	m.StepsLeft = b - 1
	chP = Fn3718(m, k, 7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3730(m, k, chP)
	a = m.M
	b = m.StepsLeft
	a1H = *(*int32)(unsafe.Add(a, uint32(s)+376))
	a1I = *(*int32)(unsafe.Add(a, uint32(a1H)+692))
	a1J = a1H + 692
	if a1I != a1J {
		goto aq6
	}
aq7:
	a1L = s + 372
	m.StepsLeft = b - 1
	Fn2512(m, a1L)
	a = m.M
	b = m.StepsLeft
	a1M = 0
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = a1M
	chQ = 2
	*(*uint8)(unsafe.Add(a, uint32(s)+40)) = uint8(chQ)
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a1M
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 9223372036854775807
	a1N = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[158])))
	if a1N != 0 {
		goto aq8
	}
aq9:
	m.StepsLeft = b - 1
	Fn3710(m, p, s+372, 2)
	a = m.M
	b = m.StepsLeft
	a1O = *(*int32)(unsafe.Add(a, uint32(p)+2388))
	if a1O != 0 {
		goto ara
	}
	a1P = 127
arb:
	m.StepsLeft = b - 1
	Fn3729(m, k, a1P&255)
	a = m.M
	b = m.StepsLeft
	chW = *(*int32)(unsafe.Add(a, uint32(p)+2388))
	if chW != 0 {
		goto fg
	}
	a1Q = *(*int32)(unsafe.Add(a, uint32(p)+2404))
	if a1Q == 0 {
		goto fg
	}
	chX = *(*int32)(unsafe.Add(a, uint32(p)+2400))
	chY = int32(*(*uint8)(unsafe.Add(a, uint32(chX+a1Q-1))))
	if chY != 128 {
		goto fg
	}
	m.StepsLeft = b - 1
	Fn3731(m, k)
	a = m.M
	b = m.StepsLeft
fg:
	a1R = *(*int32)(unsafe.Add(a, uint32(p)))
	a1S = *(*int32)(unsafe.Add(a, uint32(a1R)+776))
	if a1S == 0 {
		goto lv
	}
	a1T = *(*int32)(unsafe.Add(a, uint32(a1S)+436))
	if a1T == 0 {
		goto lv
	}
	m.StepsLeft = b - 1
	Fn4992(m, a1T, a1R, s+372)
	a = m.M
	b = m.StepsLeft
lv:
	a1U = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[159])))
	a1V = p + 6312
	if a1U != a1V {
		goto arc
	}
ard:
	a1Y = 25954296
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = a1Y
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = 4294967296
	a1Z = s + 20
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a1Z
	m.StepsLeft = b - 1
	a10 = Fn1044(m, a1Y)
	a = m.M
	b = m.StepsLeft
	if a10 != 0 {
		a22 = a10
		goto k0
	}
	m.StepsLeft = b - 1
	Fn2610(m, p+3296)
	a = m.M
	b = m.StepsLeft
	ch2 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	m.StepsLeft = b - 1
	a11 = Fn1046(m, ch2)
	a = m.M
	b = m.StepsLeft
	if a11 != 0 {
		goto aqz
	}
	ch3 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ch3 != 0 {
		goto are
	}
arf:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	a15 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if a1Z != a15 {
		goto arg
	}
arh:
	a16 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[160])))
	if a16 == 0 {
		goto lw
	}
	Xe = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[161])))
	a17 = a16 << 3
	Xf = a17 - 8
	a18 = 24
	if Xf&a18 != a18 {
		goto ari
	}
	a2d = Xe
arj:
	if uint32(Xf) < 24 {
		goto lw
	}
	cx = a2d
ark:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yv = s + 372
	cib = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	cic = *(*int32)(unsafe.Add(a, uint32(cx)))
	m.StepsLeft = b - 1
	m.T0[cic].(func(*base.Module, int32, int32))(m, yv, cib)
	a = m.M
	b = m.StepsLeft
	cid = *(*int32)(unsafe.Add(a, uint32(cx+12)))
	cie = *(*int32)(unsafe.Add(a, uint32(cx+8)))
	m.StepsLeft = b - 1
	m.T0[cie].(func(*base.Module, int32, int32))(m, yv, cid)
	a = m.M
	b = m.StepsLeft
	cif = *(*int32)(unsafe.Add(a, uint32(cx+20)))
	cig = *(*int32)(unsafe.Add(a, uint32(cx+16)))
	m.StepsLeft = b - 1
	m.T0[cig].(func(*base.Module, int32, int32))(m, yv, cif)
	a = m.M
	b = m.StepsLeft
	cih = *(*int32)(unsafe.Add(a, uint32(cx+28)))
	cii = *(*int32)(unsafe.Add(a, uint32(cx+24)))
	m.StepsLeft = b - 1
	m.T0[cii].(func(*base.Module, int32, int32))(m, yv, cih)
	a = m.M
	b = m.StepsLeft
	a2e = cx + 32
	if a2e != Xe+a17 {
		cx = a2e
		goto ark
	}
lw:
	a2f = *(*int32)(unsafe.Add(a, uint32(p)+2388))
	if a2f != 0 {
		goto arl
	}
	a2g = 127
arm:
	m.StepsLeft = b - 1
	Fn3729(m, k, a2g&255)
	a = m.M
	b = m.StepsLeft
	cil = *(*int32)(unsafe.Add(a, uint32(p)+2388))
	if cil != 0 {
		goto fh
	}
	a2h = *(*int32)(unsafe.Add(a, uint32(p)+2404))
	if a2h == 0 {
		goto fh
	}
	cim = *(*int32)(unsafe.Add(a, uint32(p)+2400))
	cin = int32(*(*uint8)(unsafe.Add(a, uint32(cim+a2h-1))))
	if cin != 128 {
		goto fh
	}
	m.StepsLeft = b - 1
	Fn3731(m, k)
	a = m.M
	b = m.StepsLeft
fh:
	o0 = yo
arn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(o0)+12)) = 5
	a2i = *(*int32)(unsafe.Add(a, uint32(o0)+2336))
	*(*int32)(unsafe.Add(a, uint32(o0)+2336)) = 1
	cio = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o0)+8)), uint32(cio))
	if a2i != 0 {
		o0 = a2i
		goto arn
	}
	goto all
aqG:
	a1B = *(*int32)(unsafe.Add(a, uint32(ys)+8))
	if a1B != 0 {
		ys = a1B
		goto aqF
	}
	goto fe
lx:
	m.StepsLeft = b - 1
	Fn6589(m, chy)
	a = m.M
	b = m.StepsLeft
	goto aqI
aro:
	chD = *(*int32)(unsafe.Add(a, uint32(dh)+48))
	chE = *(*int32)(unsafe.Add(a, uint32(dh)+52))
	m.StepsLeft = b - 1
	Fn7175(m, chD, dh+8, chE, a1z+5824)
	a = m.M
	b = m.StepsLeft
	goto lx
ff:
	a1C = W9
arp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yt = *(*int32)(unsafe.Add(a, uint32(a1C)+8))
	if yt == 0 {
		goto fe
	}
	chC = int32(*(*uint8)(unsafe.Add(a, uint32(yt)+34)))
	if chC == 0 {
		a1C = yt
		goto arp
	}
	W9 = yt
	goto aqH
aqK:
	chB = *(*int32)(unsafe.Add(a, uint32(dh)+44))
	if chB != 0 {
		goto aro
	}
	goto ff
aqJ:
	chA = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	switch chA - 3 {
	case 0, 5:
		goto ff
	default:
		goto lx
	}
aq6:
	Xb = a1I
arq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn2519(m, Xb, s+372)
	a = m.M
	b = m.StepsLeft
	a1K = *(*int32)(unsafe.Add(a, uint32(Xb)))
	if a1K != a1J {
		Xb = a1K
		goto arq
	}
	goto aq7
aq8:
	chR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162])))
	m.StepsLeft = b - 1
	chS = m.T0[a1N].(func(*base.Module, int32, int32, int32) int32)(m, a1L, s+8, chR)
	a = m.M
	b = m.StepsLeft
	chT = int32(*(*uint8)(unsafe.Add(a, uint32(s)+40)))
	if 3 <= uint32(chT) {
		goto aqA
	}
	goto aq9
ara:
	chU = *(*int32)(unsafe.Add(a, uint32(p)+2384))
	chV = int32(*(*uint8)(unsafe.Add(a, uint32(chU+a1O-1))))
	a1P = chV
	goto arb
arc:
	Xc = a1U
arr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1W = Xc - 4
	chZ = *(*int32)(unsafe.Add(a, uint32(a1W)))
	ch0 = *(*int32)(unsafe.Add(a, uint32(chZ)+8))
	m.StepsLeft = b - 1
	ch1 = m.T0[ch0].(func(*base.Module, int32, int32, int32) int32)(m, a1W, s+372, 0)
	a = m.M
	b = m.StepsLeft
	a1X = *(*int32)(unsafe.Add(a, uint32(Xc)))
	if a1X != a1V {
		Xc = a1X
		goto arr
	}
	goto ard
are:
	a12 = 0
	Xd = a12
	a13 = a12
ars:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ch5 = *(*int32)(unsafe.Add(a, uint32(ch4+Xd)))
	ch6 = *(*int32)(unsafe.Add(a, _consts[12]))
	ch7 = *(*int32)(unsafe.Add(a, uint32(ch6)+324))
	m.StepsLeft = b - 1
	m.T0[ch7].(func(*base.Module, int32))(m, ch5)
	a = m.M
	b = m.StepsLeft
	a14 = a13 + 1
	ch8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(a14) < uint32(ch8) {
		Xd = Xd + 4
		a13 = a14
		goto ars
	}
	goto arf
arg:
	m.StepsLeft = b - 1
	Fn1062(m, a15)
	a = m.M
	b = m.StepsLeft
	goto arh
ari:
	a19 = 3
	yu = Xe
	a2a = 0 - (int32(uint32(Xf)>>(uint(a19)%32))+1)&a19
art:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch9 = *(*int32)(unsafe.Add(a, uint32(yu+4)))
	cia = *(*int32)(unsafe.Add(a, uint32(yu)))
	m.StepsLeft = b - 1
	m.T0[cia].(func(*base.Module, int32, int32))(m, s+372, ch9)
	a = m.M
	b = m.StepsLeft
	a2b = yu + 8
	a2c = a2a + 1
	if a2c != 0 {
		yu = a2b
		a2a = a2c
		goto art
	}
	a2d = a2b
	goto arj
arl:
	cij = *(*int32)(unsafe.Add(a, uint32(p)+2384))
	cik = int32(*(*uint8)(unsafe.Add(a, uint32(cij+a2f-1))))
	a2g = cik
	goto arm
aln:
	cit = int32(*(*uint8)(unsafe.Add(a, uint32(Xi)+uint32(_consts[86]))))
	base.MemoryFill(m, cit|aY, int32(73), a2n)
	goto alo
alp:
	a2o = *(*int32)(unsafe.Add(a, uint32(Xh)+32))
	Xj = a2o
	Xk = a2o + 20
	goto k1
aru:
	z9 = a2X
	goto ak
alc:
	*(*int32)(unsafe.Add(a, uint32(eu)+12)) = o2
	*(*int32)(unsafe.Add(a, uint32(eu)+8)) = bs
	m.StepsLeft = b - 1
	a2U = Fn1044(m, o2)
	a = m.M
	b = m.StepsLeft
	if a2U != 0 {
		a22 = a2U
		goto k0
	}
	ciD = 1
	*(*uint8)(unsafe.Add(a, uint32(eu)+16)) = uint8(ciD)
	if a2N != 0 {
		goto arv
	}
	yw = a2O
arw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2V = *(*int32)(unsafe.Add(a, uint32(yw)+8))
	m.StepsLeft = b - 1
	Fn3472(m, yw&-1048576, bs, yw)
	a = m.M
	b = m.StepsLeft
	if a2V != 0 {
		yw = a2V
		goto arw
	}
	ciE = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+16)))
	if ciE == 0 {
		goto arx
	}
	ciF = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	a2W = ciF
ary:
	m.StepsLeft = b - 1
	a2X = Fn1046(m, a2W)
	a = m.M
	b = m.StepsLeft
	if a2X != 0 {
		goto aru
	}
arx:
	ciG = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.StepsLeft = b - 1
	Fn3443(m, ciG+7536)
	a = m.M
	b = m.StepsLeft
	ciH = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[23])))
	if a2R == 0 {
		goto arz
	}
arA:
	ciJ = base.B2i32(a2S != 0)
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Xw)+1032)), uint32(ciJ))
	a2Y = *(*int32)(unsafe.Add(a, uint32(bs)+2388))
	if a2Y != 0 {
		goto arB
	}
	a2Z = 127
arC:
	m.StepsLeft = b - 1
	Fn3729(m, Xu, a2Z&255)
	a = m.M
	b = m.StepsLeft
	ciM = *(*int32)(unsafe.Add(a, uint32(bs)+2388))
	if ciM != 0 {
		goto fi
	}
	a20 = *(*int32)(unsafe.Add(a, uint32(bs)+2404))
	if a20 == 0 {
		goto fi
	}
	ciN = *(*int32)(unsafe.Add(a, uint32(bs)+2400))
	ciO = int32(*(*uint8)(unsafe.Add(a, uint32(ciN+a20-1))))
	if ciO != 128 {
		goto fi
	}
	m.StepsLeft = b - 1
	Fn3731(m, Xu)
	a = m.M
	b = m.StepsLeft
fi:
	XB = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	if XB != 0 {
		goto arD
	}
arE:
	m.G0 = eu + 400
	goto akz
arv:
	a2W = o2
	goto ary
arz:
	ciI = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Xw)+1028)), uint32(ciI))
	goto arA
arB:
	ciK = *(*int32)(unsafe.Add(a, uint32(bs)+2384))
	ciL = int32(*(*uint8)(unsafe.Add(a, uint32(ciK+a2Y-1))))
	a2Z = ciL
	goto arC
arD:
	ciP = 8
	ciQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(XB)+8))))
	ciR = ciQ - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(XB)+8)), uint32(ciR))
	goto arE
G:
	a3n = *(*int32)(unsafe.Add(a, uint32(ac)+2388))
	if a3n != 0 {
		goto arF
	}
	a3o = 127
arG:
	m.StepsLeft = b - 1
	Fn3729(m, o3, a3o&255)
	a = m.M
	b = m.StepsLeft
	cjt = *(*int32)(unsafe.Add(a, uint32(ac)+2388))
	if cjt != 0 {
		goto fj
	}
	a3p = *(*int32)(unsafe.Add(a, uint32(ac)+2404))
	if a3p == 0 {
		goto fj
	}
	cju = *(*int32)(unsafe.Add(a, uint32(ac)+2400))
	cjv = int32(*(*uint8)(unsafe.Add(a, uint32(cju+a3p-1))))
	if cjv != 128 {
		goto fj
	}
	m.StepsLeft = b - 1
	Fn3731(m, o3)
	a = m.M
	b = m.StepsLeft
fj:
	*(*int32)(unsafe.Add(a, uint32(ac)+3260)) = 7
	hW = ac
	XT = XC
	XU = XD
	XV = XE
	XW = bc
	XX = XF
	XY = XG
	XZ = XH
	X0 = XI
	a3q = XJ
	a3r = XK
	X1 = XL
	X2 = XM
	X3 = XN
	X4 = XO
	goto fW
gK:
	XQ = ac + 4472
	m.StepsLeft = b - 1
	a27 = Fn1044(m, XQ)
	a = m.M
	b = m.StepsLeft
	if a27 != 0 {
		h9 = a27
		goto F
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ci9 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o4)+4020)), base.Ui32(int32(1))))
	a28 = *(*int32)(unsafe.Add(a, uint32(o4)+944))
	if a28 == 0 {
		goto ly
	}
	cja = *(*int32)(unsafe.Add(a, uint32(o4)+940))
	XR = cja
	a29 = a28 << 2
arH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cjb = *(*int32)(unsafe.Add(a, uint32(XR)))
	cjc = *(*int32)(unsafe.Add(a, uint32(cjb)+944))
	if cjc == 0 {
		goto arI
	}
	cjd = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o4)+4020)), base.Ui32(int32(1))))
lz:
	m.StepsLeft = b - 1
	a3c = Fn1046(m, XQ)
	a = m.M
	b = m.StepsLeft
	if a3c != 0 {
		cA = a3c
		goto o
	}
	a3d = ac + 4928
	cji = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3272)))
	if cji != 0 {
		goto arJ
	}
arK:
	m.StepsLeft = b - 1
	Fn3489(m, a3d)
	a = m.M
	b = m.StepsLeft
	goto G
uZ:
	ci8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)+2832))))
	if ci8 != 0 {
		goto G
	}
	goto gK
arJ:
	cjj = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if cjj == 0 {
		goto arK
	}
	a3f = 25954296
	*(*int32)(unsafe.Add(a, uint32(bc)+184)) = a3f
	*(*int64)(unsafe.Add(a, uint32(bc)+172)) = 4294967296
	a3g = bc + 180
	*(*int32)(unsafe.Add(a, uint32(bc)+168)) = a3g
	m.StepsLeft = b - 1
	a3h = Fn1044(m, a3f)
	a = m.M
	b = m.StepsLeft
	if a3h != 0 {
		a5m = a3h
		goto gF
	}
	m.StepsLeft = b - 1
	Fn3490(m, a3d, bc+168)
	a = m.M
	b = m.StepsLeft
	cjk = *(*int32)(unsafe.Add(a, uint32(bc)+184))
	m.StepsLeft = b - 1
	a3i = Fn1046(m, cjk)
	a = m.M
	b = m.StepsLeft
	if a3i != 0 {
		cA = a3i
		goto o
	}
	cjl = *(*int32)(unsafe.Add(a, uint32(bc)+172))
	if cjl != 0 {
		goto arL
	}
arM:
	*(*int32)(unsafe.Add(a, uint32(bc)+172)) = 0
	a3m = *(*int32)(unsafe.Add(a, uint32(bc)+168))
	if a3m == a3g {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, a3m)
	a = m.M
	b = m.StepsLeft
	goto G
arN:
	m.StepsLeft = b - 1
	a3e = Fn1046(m, XQ)
	a = m.M
	b = m.StepsLeft
	if a3e == 0 {
		goto G
	}
	cA = a3e
	goto o
ly:
	cje = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o4)+4020)), base.Ui32(int32(1))))
	cjf = *(*int32)(unsafe.Add(a, uint32(ac)+2940))
	cjg = *(*int32)(unsafe.Add(a, uint32(ac)+2944))
	if uint32(cjg) < uint32(cjf) {
		goto lz
	}
	cjh = *(*int32)(unsafe.Add(a, uint32(ac)+2936))
	if cjh == 0 {
		goto arN
	}
	goto lz
arI:
	a3a = 4
	a3b = a29 - a3a
	if a3b != 0 {
		XR = XR + a3a
		a29 = a3b
		goto arH
	}
	goto ly
arL:
	a3j = 0
	XS = a3j
	a3k = a3j
arO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cjm = *(*int32)(unsafe.Add(a, uint32(bc)+168))
	cjn = *(*int32)(unsafe.Add(a, uint32(cjm+XS)))
	cjo = *(*int32)(unsafe.Add(a, _consts[12]))
	cjp = *(*int32)(unsafe.Add(a, uint32(cjo)+324))
	m.StepsLeft = b - 1
	m.T0[cjp].(func(*base.Module, int32))(m, cjn)
	a = m.M
	b = m.StepsLeft
	a3l = a3k + 1
	cjq = *(*int32)(unsafe.Add(a, uint32(bc)+172))
	if uint32(a3l) < uint32(cjq) {
		XS = XS + 4
		a3k = a3l
		goto arO
	}
	goto arM
arF:
	cjr = *(*int32)(unsafe.Add(a, uint32(ac)+2384))
	cjs = int32(*(*uint8)(unsafe.Add(a, uint32(cjr+a3n-1))))
	a3o = cjs
	goto arG
uy:
	Yi = 0
	goto gH
uz:
	m.StepsLeft = b - 1
	Fn3505(m, X6)
	a = m.M
	b = m.StepsLeft
	cjz = *(*int32)(unsafe.Add(a, uint32(X5)))
	cy = cjz
	goto uA
uB:
	X8 = 4096
	*(*int32)(unsafe.Add(a, uint32(cy)+40)) = X8
	*(*int32)(unsafe.Add(a, uint32(cy)+36)) = X7
	a3u = *(*int32)(unsafe.Add(a, uint32(cy)+44))
	if uint32(a3u) <= uint32(X8) {
		goto arP
	}
	a3v = a3u
arQ:
	*(*int32)(unsafe.Add(a, uint32(cy)+44)) = a3v
	X9 = X7
	Ya = 4096
	goto gG
arP:
	a3v = X8
	goto arQ
uC:
	base.MemoryFill(m, X9+a3w<<2, int32(159), a3x)
	goto uD
uE:
	Yb = a3y
	goto uF
uH:
	m.StepsLeft = b - 1
	Fn3505(m, Yf)
	a = m.M
	b = m.StepsLeft
	cjI = *(*int32)(unsafe.Add(a, uint32(Ye)))
	yI = cjI
	goto uI
uJ:
	Yg = a3C
	goto uK
uL:
	Yh = Yc
	goto uM
bK:
	a3T = 1
	cj5 = 3188
	cj6 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(W)+3188)), base.Ui32(a3T)))
	cj7 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(W)+3188)), base.Ui32(a3T)))
	a3U = *(*int32)(unsafe.Add(a, uint32(W)+112))
	a3V = a3U << 2
	o9 = *(*int32)(unsafe.Add(a, uint32(W)+108))
	if a3U == 0 {
		pa = o9
		goto lA
	}
	cj8 = *(*int32)(unsafe.Add(a, uint32(o9)))
	cj9 = *(*int32)(unsafe.Add(a, uint32(cj8)+12))
	if cj9 != 0 {
		pa = o9
		goto lA
	}
	a3W = o9
	Yl = a3V - 4
arR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Yl == 0 {
		goto lB
	}
	a3X = 4
	Ym = a3W + a3X
	cka = *(*int32)(unsafe.Add(a, uint32(Ym)))
	ckb = *(*int32)(unsafe.Add(a, uint32(cka)+12))
	if ckb == 0 {
		a3W = Ym
		Yl = Yl - a3X
		goto arR
	}
	pa = Ym
lA:
	a3Y = o9 + a3V
	if pa == a3Y {
		goto lB
	}
	ckc = *(*int32)(unsafe.Add(a, uint32(pa)))
	a3Z = 0
	ev = pa
	yK = ckc
	yL = a3Z
	yM = a3Z
arS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ckd = *(*int32)(unsafe.Add(a, uint32(yK)+1680))
	if uint32(ckd) < 2 {
		pb = yK
		yN = yM
		Yo = 0
		goto lC
	}
	a30 = 0
	*(*int32)(unsafe.Add(a, uint32(yK)+1680)) = a30
	fX = *(*int32)(unsafe.Add(a, uint32(ev)))
	cke = int32(*(*uint8)(unsafe.Add(a, uint32(fX)+1305)))
	if cke != 1 {
		pb = fX
		yN = yM
		Yo = a30
		goto lC
	}
	Yn = *(*int32)(unsafe.Add(a, uint32(fX)+1468))
	if Yn&251658240 != 83886080 {
		goto arT
	}
	a31 = fX
arU:
	ckh = 0
	*(*uint8)(unsafe.Add(a, uint32(a31)+1305)) = uint8(ckh)
	a32 = 1
	cki = *(*int32)(unsafe.Add(a, uint32(ev)))
	pb = cki
	yN = yM + a32
	Yo = a32
lC:
	ckj = *(*int32)(unsafe.Add(a, uint32(pb)+1676))
	if uint32(ckj) < 2 {
		a34 = pb
		goto lD
	}
	*(*int32)(unsafe.Add(a, uint32(pb)+1676)) = 0
	fY = *(*int32)(unsafe.Add(a, uint32(ev)))
	ckk = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+1306)))
	if ckk != 1 {
		a34 = fY
		goto lD
	}
	Yp = *(*int32)(unsafe.Add(a, uint32(fY)+1444))
	if Yp&251658240 != 83886080 {
		goto arV
	}
	a33 = fY
arW:
	ckn = 0
	*(*uint8)(unsafe.Add(a, uint32(a33)+1306)) = uint8(ckn)
	cko = *(*int32)(unsafe.Add(a, uint32(ev)))
	a35 = cko
	a36 = yL + 1
arX:
	m.StepsLeft = b - 1
	Fn3679(m, W+4992, a35)
	a = m.M
	b = m.StepsLeft
	Yq = a36
arY:
	yO = ev + 4
arZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if yO == a3Y {
		Yr = Yq
		Ys = yN
		goto lE
	}
	a37 = *(*int32)(unsafe.Add(a, uint32(yO)))
	a38 = yO + 4
	ckp = *(*int32)(unsafe.Add(a, uint32(a37)+12))
	if ckp == 0 {
		yO = a38
		goto arZ
	}
	ev = a38 - 4
	yK = a37
	yL = Yq
	yM = yN
	goto arS
uP:
	cjT = *(*int32)(unsafe.Add(a, uint32(hZ)+1644))
	if base.F64_lt(base.F64_div(base.F64_convert_i32_u(cjT), base.F64_convert_i32_u(a3J)), float64(0.05)) != 0 {
		goto ar0
	}
	a3K = 0
ar1:
	*(*int32)(unsafe.Add(a, uint32(hZ)+1672)) = a3K
	cjV = *(*int32)(unsafe.Add(a, uint32(o7)))
	h0 = cjV
	goto uQ
ar0:
	cjU = *(*int32)(unsafe.Add(a, uint32(hZ)+1672))
	a3K = cjU + 1
	goto ar1
uR:
	cjW = *(*int32)(unsafe.Add(a, uint32(h0)+1652))
	if base.F64_lt(base.F64_div(base.F64_convert_i32_u(cjW), base.F64_convert_i32_u(a3L)), float64(0.05)) != 0 {
		goto ar2
	}
	a3M = 0
ar3:
	*(*int32)(unsafe.Add(a, uint32(h0)+1676)) = a3M
	cjY = *(*int32)(unsafe.Add(a, uint32(o7)))
	h1 = cjY
	goto uS
ar2:
	cjX = *(*int32)(unsafe.Add(a, uint32(h0)+1676))
	a3M = cjX + 1
	goto ar3
uT:
	cjZ = *(*int32)(unsafe.Add(a, uint32(h1)+1660))
	if base.F64_lt(base.F64_div(base.F64_convert_i32_u(cjZ), base.F64_convert_i32_u(a3N)), float64(0.05)) != 0 {
		goto ar4
	}
	a3O = 0
ar5:
	*(*int32)(unsafe.Add(a, uint32(h1)+1680)) = a3O
	cj1 = *(*int32)(unsafe.Add(a, uint32(o7)))
	o8 = cj1
	goto uU
ar4:
	cj0 = *(*int32)(unsafe.Add(a, uint32(h1)+1680))
	a3O = cj0 + 1
	goto ar5
uV:
	cj2 = *(*int32)(unsafe.Add(a, uint32(o8)+1668))
	if base.F64_lt(base.F64_div(base.F64_convert_i32_u(cj2), base.F64_convert_i32_u(a3P)), float64(0.05)) != 0 {
		goto ar6
	}
	a3Q = 0
ar7:
	*(*int32)(unsafe.Add(a, uint32(o8)+1684)) = a3Q
	goto uW
ar6:
	cj3 = *(*int32)(unsafe.Add(a, uint32(o8)+1684))
	a3Q = cj3 + 1
	goto ar7
lE:
	ckq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(W)+3188)), base.Ui32(int32(1))))
	ckr = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[73]))))
	if ckr == 0 {
		goto lF
	}
	if Ys != 0 {
		goto ar8
	}
ar9:
	if Yr == 0 {
		goto lF
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+80)) = Yr
	m.StepsLeft = b - 1
	Fn10904(m, 8630410, ai+80)
	a = m.M
	b = m.StepsLeft
lF:
	a4a = *(*int32)(unsafe.Add(a, uint32(W)+3256))
	if base.B2i32(a4a != 4)&base.B2i32(a4a != 35) == 0 {
		goto asa
	}
asb:
	m.StepsLeft = b - 1
	ckt = Fn914(m, 25349928, ai+168)
	a = m.M
	b = m.StepsLeft
	aey = int64(*(*int32)(unsafe.Add(a, uint32(ai)+176)))
	aez = *(*int64)(unsafe.Add(a, uint32(ai)+168))
	aeA = *(*int64)(unsafe.Add(a, uint32(W)+2264))
	a4b = *(*int32)(unsafe.Add(a, uint32(W)+2328))
	cku = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(W)+3188)), base.Ui32(int32(1))))
	a4c = *(*int32)(unsafe.Add(a, uint32(W)+112))
	a4d = a4c << 2
	pc = *(*int32)(unsafe.Add(a, uint32(W)+108))
	if a4c == 0 {
		fZ = pc
		goto lG
	}
	ckv = *(*int32)(unsafe.Add(a, uint32(pc)))
	ckw = *(*int32)(unsafe.Add(a, uint32(ckv)+12))
	if ckw != 0 {
		fZ = pc
		goto lG
	}
	a4e = pc
	Yt = a4d - 4
asc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Yt == 0 {
		goto a6
	}
	a4f = 4
	Yu = a4e + a4f
	ckx = *(*int32)(unsafe.Add(a, uint32(Yu)))
	cky = *(*int32)(unsafe.Add(a, uint32(ckx)+12))
	if cky == 0 {
		a4e = Yu
		Yt = Yt - a4f
		goto asc
	}
	fZ = Yu
lG:
	Yv = pc + a4d
	if fZ == Yv {
		goto a6
	}
	yP = W + 2832
	yQ = W + 2672
	if a4b != 0 {
		goto asd
	}
	ckI = *(*int32)(unsafe.Add(a, uint32(fZ)))
	Yx = fZ
	yU = ckI
ase:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Yy = -1
	*(*int32)(unsafe.Add(a, uint32(yU)+92)) = Yy
	*(*int32)(unsafe.Add(a, uint32(yU)+68)) = Yy
	*(*int32)(unsafe.Add(a, uint32(yU)+44)) = Yy
	ex = *(*int32)(unsafe.Add(a, uint32(Yx)))
	ckJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ex)+28))))
	cCW = *(*int64)(unsafe.Add(a, uint32(ex)+152))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = cCW
	cCX = *(*int64)(unsafe.Add(a, uint32(ex)+144))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = cCX
	cCY = *(*int64)(unsafe.Add(a, uint32(ex)+120))
	*(*int64)(unsafe.Add(a, uint32(ai))) = cCY
	cCZ = *(*int64)(unsafe.Add(a, uint32(ex)+128))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = cCZ
	m.StepsLeft = b - 1
	Fn3713(m, ex+36, ckJ, ai+16, ai, yQ, yP)
	a = m.M
	b = m.StepsLeft
	ckK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ex)+56))))
	m.StepsLeft = b - 1
	Fn3714(m, ex+60, ckK, yQ, yP)
	a = m.M
	b = m.StepsLeft
	yV = Yx + 4
asf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if yV == Yv {
		goto a6
	}
	a4j = *(*int32)(unsafe.Add(a, uint32(yV)))
	a4k = yV + 4
	ckL = *(*int32)(unsafe.Add(a, uint32(a4j)+12))
	if ckL == 0 {
		yV = a4k
		goto asf
	}
	Yx = a4k - 4
	yU = a4j
	goto ase
lB:
	a39 = 0
	Yr = a39
	Ys = a39
	goto lE
arT:
	ckf = *(*int32)(unsafe.Add(a, uint32(fX)+1452))
	*(*int32)(unsafe.Add(a, uint32(fX)+1452)) = ckf & -4
	*(*int32)(unsafe.Add(a, uint32(fX)+1468)) = (Yn+16777216)&251658240 | Yn&-251658241
	ckg = *(*int32)(unsafe.Add(a, uint32(ev)))
	a31 = ckg
	goto arU
lD:
	if Yo == 0 {
		Yq = yL
		goto arY
	}
	a35 = a34
	a36 = yL
	goto arX
arV:
	ckl = *(*int32)(unsafe.Add(a, uint32(fY)+1428))
	*(*int32)(unsafe.Add(a, uint32(fY)+1428)) = ckl & -4
	*(*int32)(unsafe.Add(a, uint32(fY)+1444)) = (Yp+16777216)&251658240 | Yp&-251658241
	ckm = *(*int32)(unsafe.Add(a, uint32(ev)))
	a33 = ckm
	goto arW
ar8:
	*(*int32)(unsafe.Add(a, uint32(ai)+96)) = Ys
	m.StepsLeft = b - 1
	Fn10904(m, 8630526, ai+96)
	a = m.M
	b = m.StepsLeft
	goto ar9
asa:
	Dp = 0
	*(*int64)(unsafe.Add(a, uint32(ai)+176)) = Dp
	*(*int64)(unsafe.Add(a, uint32(ai)+168)) = Dp
	*(*int64)(unsafe.Add(a, uint32(ai)+64)) = Dp
	*(*int64)(unsafe.Add(a, uint32(ai)+72)) = Dp
	m.StepsLeft = b - 1
	cks = Fn3480(m, W+4864, ai - -64)
	a = m.M
	b = m.StepsLeft
	goto asb
a6:
	a4l = 1
	ckM = 3188
	ckN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(W)+3188)), base.Ui32(a4l)))
	ckO = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(W)+3188)), base.Ui32(a4l)))
	a4m = *(*int32)(unsafe.Add(a, uint32(W)+112))
	a4n = a4m << 2
	pd = *(*int32)(unsafe.Add(a, uint32(W)+108))
	if a4m == 0 {
		pe = pd
		goto lH
	}
	ckP = *(*int32)(unsafe.Add(a, uint32(pd)))
	ckQ = *(*int32)(unsafe.Add(a, uint32(ckP)+12))
	if ckQ != 0 {
		pe = pd
		goto lH
	}
	a4o = pd
	Yz = a4n - 4
asg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Yz == 0 {
		eM = W
		Ze = yx
		Zf = yy
		Zg = yz
		Zh = ai
		Zi = yA
		Zj = yB
		Zk = yC
		Zl = yD
		Zm = yE
		Zn = yF
		Zo = yG
		Zp = yH
		aeE = aey
		aeF = aez
		goto fk
	}
	a4p = 4
	YA = a4o + a4p
	ckR = *(*int32)(unsafe.Add(a, uint32(YA)))
	ckS = *(*int32)(unsafe.Add(a, uint32(ckR)+12))
	if ckS == 0 {
		a4o = YA
		Yz = Yz - a4p
		goto asg
	}
	pe = YA
lH:
	a4q = pd + a4n
	if pe == a4q {
		eM = W
		Ze = yx
		Zf = yy
		Zg = yz
		Zh = ai
		Zi = yA
		Zj = yB
		Zk = yC
		Zl = yD
		Zm = yE
		Zn = yF
		Zo = yG
		Zp = yH
		aeE = aey
		aeF = aez
		goto fk
	}
	ckT = *(*int32)(unsafe.Add(a, uint32(pe)))
	pf = W
	pg = yx
	ph = yy
	pi = yz
	h2 = pe
	YB = ckT
	pj = ai
	pk = yA
	pl = yB
	pm = yC
	pn = yD
	po = a4q
	pp = yE
	pq = yF
	pr = yG
	ps = yH
	pT = aey
	pU = aez
ash:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	YC = 0
	*(*int32)(unsafe.Add(a, uint32(YB)+12)) = YC
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(YB)+8)), uint32(YC))
	yW = *(*int32)(unsafe.Add(a, uint32(h2)))
	ckU = m.G0
	pt = ckU - 16
	m.G0 = pt
	a4r = *(*int32)(unsafe.Add(a, uint32(yW)+1756))
	if a4r == YC {
		ey = pf
		ez = pg
		eA = ph
		eB = pi
		di = h2
		eC = pj
		eD = pk
		eE = pl
		eF = pm
		f0 = pt
		eG = pn
		eH = po
		eI = pp
		eJ = pq
		eK = pr
		eL = ps
		eU = pT
		eV = pU
		goto O
	}
	YD = *(*int32)(unsafe.Add(a, uint32(yW)+1752))
	ckV = *(*int32)(unsafe.Add(a, uint32(yW)))
	yX = YD
asi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4s = *(*int32)(unsafe.Add(a, uint32(yX)))
	ckW = *(*int32)(unsafe.Add(a, uint32(a4s)+64))
	if ckW == 0 {
		goto asj
	}
	yY = pf
	yZ = pg
	y0 = ph
	y1 = pi
	y2 = h2
	y3 = a4s
	a4t = yX
	y4 = pj
	y5 = pk
	y6 = pl
	y7 = pm
	h3 = pt
	y8 = pn
	a4u = yW
	y9 = po
	ckX = ckV
	za = pp
	zb = pq
	zc = pr
	zd = ps
	Dq = pT
	Dr = pU
ask:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ckY = *(*int32)(unsafe.Add(a, uint32(y3)+60))
	YF = ckY
asl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ckZ = *(*int32)(unsafe.Add(a, uint32(YF)))
	a4v = *(*int32)(unsafe.Add(a, uint32(ckZ)+72))
	if a4v == 0 {
		goto fl
	}
	ck0 = *(*int32)(unsafe.Add(a, uint32(a4v)))
	ck1 = *(*int32)(unsafe.Add(a, uint32(ck0)))
	a4w = *(*int32)(unsafe.Add(a, uint32(ck1)+4))
	a4x = *(*int32)(unsafe.Add(a, uint32(a4w)+824))
	if a4x == 0 {
		goto fl
	}
	cC0 = *(*int64)(unsafe.Add(a, uint32(ckX)+4040))
	ck2 = *(*int32)(unsafe.Add(a, uint32(a4w)+820))
	YG = a4x<<3 - 8
	YH = ck2
asm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck3 = *(*int32)(unsafe.Add(a, uint32(YH)))
	*(*int64)(unsafe.Add(a, uint32(h3)+8)) = cC0
	ck4 = m.G0
	a0 = ck4 - 16
	m.G0 = a0
	a4y = -2
	YI = h3 + 8
	bh6 = *(*int64)(unsafe.Add(a, uint32(YI)))
	a4z = base.I32_wrap_i64(bh6) * -1640531527
	if uint32(a4z) <= 1 {
		goto asn
	}
	bd = a4z & a4y
aso:
	as = ck3 + 96
	ze = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if ze != 0 {
		goto asp
	}
	if bd != 0 {
		goto lI
	}
	h8 = 0
ai:
	m.G0 = a0 + 16
	if h8 == 0 {
		goto fl
	}
	a5e = 8
	if YG != 0 {
		YG = YG - a5e
		YH = YH + a5e
		goto asm
	}
fl:
	Za = YF + 4
	a5f = *(*int32)(unsafe.Add(a, uint32(y3)+60))
	if uint32(a5f) <= uint32(Za) {
		goto asq
	}
asr:
	Zb = a4t + 4
	Zc = *(*int32)(unsafe.Add(a, uint32(a4u)+1752))
	if uint32(Zb) < uint32(Zc) {
		ey = yY
		ez = yZ
		eA = y0
		eB = y1
		di = y2
		eC = y4
		eD = y5
		eE = y6
		eF = y7
		f0 = h3
		eG = y8
		eH = y9
		eI = za
		eJ = zb
		eK = zc
		eL = zd
		eU = Dq
		eV = Dr
		goto O
	}
	clj = *(*int32)(unsafe.Add(a, uint32(a4u)+1756))
	a5g = Zc + clj<<2
	if uint32(a5g) <= uint32(Zb) {
		ey = yY
		ez = yZ
		eA = y0
		eB = y1
		di = y2
		eC = y4
		eD = y5
		eE = y6
		eF = y7
		f0 = h3
		eG = y8
		eH = y9
		eI = za
		eJ = zb
		eK = zc
		eL = zd
		eU = Dq
		eV = Dr
		goto O
	}
	zh = Zb
ass:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5h = *(*int32)(unsafe.Add(a, uint32(zh)))
	clk = *(*int32)(unsafe.Add(a, uint32(a5h)+64))
	if clk != 0 {
		y3 = a5h
		a4t = zh
		goto ask
	}
	Zd = zh + 4
	if uint32(Zd) < uint32(Zc) {
		ey = yY
		ez = yZ
		eA = y0
		eB = y1
		di = y2
		eC = y4
		eD = y5
		eE = y6
		eF = y7
		f0 = h3
		eG = y8
		eH = y9
		eI = za
		eJ = zb
		eK = zc
		eL = zd
		eU = Dq
		eV = Dr
		goto O
	}
	if uint32(Zd) < uint32(a5g) {
		zh = Zd
		goto ass
	}
	ey = yY
	ez = yZ
	eA = y0
	eB = y1
	di = y2
	eC = y4
	eD = y5
	eE = y6
	eF = y7
	f0 = h3
	eG = y8
	eH = y9
	eI = za
	eJ = zb
	eK = zc
	eL = zd
	eU = Dq
	eV = Dr
O:
	m.G0 = f0 + 16
	cll = *(*int32)(unsafe.Add(a, uint32(di)))
	a5i = 0
	*(*int32)(unsafe.Add(a, uint32(cll)+192)) = a5i
	clm = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(clm)+196)) = a5i
	zi = di + 4
ast:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if zi == eH {
		eM = ey
		Ze = ez
		Zf = eA
		Zg = eB
		Zh = eC
		Zi = eD
		Zj = eE
		Zk = eF
		Zl = eG
		Zm = eI
		Zn = eJ
		Zo = eK
		Zp = eL
		aeE = eU
		aeF = eV
		goto fk
	}
	a5j = *(*int32)(unsafe.Add(a, uint32(zi)))
	a5k = zi + 4
	cln = *(*int32)(unsafe.Add(a, uint32(a5j)+12))
	if cln == 0 {
		zi = a5k
		goto ast
	}
	pf = ey
	pg = ez
	ph = eA
	pi = eB
	h2 = a5k - 4
	YB = a5j
	pj = eC
	pk = eD
	pl = eE
	pm = eF
	pn = eG
	po = eH
	pp = eI
	pq = eJ
	pr = eK
	ps = eL
	pT = eU
	pU = eV
	goto ash
asd:
	ckz = *(*int32)(unsafe.Add(a, uint32(fZ)))
	yR = fZ
	cz = ckz
asu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ckA = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2776)))
	if ckA == 1 {
		goto asv
	}
	yS = cz
asw:
	Yw = -1
	*(*int32)(unsafe.Add(a, uint32(yS)+92)) = Yw
	*(*int32)(unsafe.Add(a, uint32(yS)+68)) = Yw
	*(*int32)(unsafe.Add(a, uint32(yS)+44)) = Yw
	ew = *(*int32)(unsafe.Add(a, uint32(yR)))
	ckF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ew)+28))))
	cCS = *(*int64)(unsafe.Add(a, uint32(ew)+152))
	*(*int64)(unsafe.Add(a, uint32(ai)+56)) = cCS
	cCT = *(*int64)(unsafe.Add(a, uint32(ew)+144))
	*(*int64)(unsafe.Add(a, uint32(ai)+48)) = cCT
	cCU = *(*int64)(unsafe.Add(a, uint32(ew)+120))
	*(*int64)(unsafe.Add(a, uint32(ai)+32)) = cCU
	cCV = *(*int64)(unsafe.Add(a, uint32(ew)+128))
	*(*int64)(unsafe.Add(a, uint32(ai)+40)) = cCV
	m.StepsLeft = b - 1
	Fn3713(m, ew+36, ckF, ai+48, ai+32, yQ, yP)
	a = m.M
	b = m.StepsLeft
	ckG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ew)+56))))
	m.StepsLeft = b - 1
	Fn3714(m, ew+60, ckG, yQ, yP)
	a = m.M
	b = m.StepsLeft
	yT = yR + 4
asx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if yT == Yv {
		goto a6
	}
	a4h = *(*int32)(unsafe.Add(a, uint32(yT)))
	a4i = yT + 4
	ckH = *(*int32)(unsafe.Add(a, uint32(a4h)+12))
	if ckH == 0 {
		yT = a4i
		goto asx
	}
	yR = a4i - 4
	cz = a4h
	goto asu
asv:
	bkP = math.Float64frombits(uint64(0x7ff0000000000000))
	if aeA == 9223372036854775807 {
		afu = bkP
		goto lJ
	}
	if aeA == int64(-9223372036854775807-1) {
		afu = math.Float64frombits(uint64(0xfff0000000000000))
		goto lJ
	}
	afu = base.F64_div(base.F64_convert_i64_s(aeA), float64(1e+09))
lJ:
	aeB = *(*int64)(unsafe.Add(a, uint32(cz)+136))
	if aeB == 9223372036854775807 {
		afv = bkP
		goto lK
	}
	if aeB == int64(-9223372036854775807-1) {
		goto asy
	}
	afv = base.F64_div(base.F64_convert_i64_s(aeB), float64(1e+09))
lK:
	ckB = *(*int32)(unsafe.Add(a, uint32(cz)+24))
	a4g = 0
	*(*int32)(unsafe.Add(a, uint32(cz)+129)) = a4g
	*(*int32)(unsafe.Add(a, uint32(cz)+132)) = a4g
	ckC = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+128)))
	ckD = 1
	*(*uint8)(unsafe.Add(a, uint32(cz)+128)) = uint8(ckD)
	cFL = *(*float64)(unsafe.Add(a, uint32(cz)+120))
	bkQ = float64(0.5)
	bkR = base.F64_convert_i32_u(ckB)
	bkS = base.F64_div(bkR, base.F64_mul(base.F64_add(base.F64_mul(base.F64_div(bkR, base.F64_convert_i32_u(a4b)), afu), afv), float64(1.048576e+06)))
	if ckC != 0 {
		goto asz
	}
	bkT = bkS
asA:
	*(*float64)(unsafe.Add(a, uint32(cz)+120)) = bkT
	ckE = *(*int32)(unsafe.Add(a, uint32(yR)))
	yS = ckE
	goto asw
asy:
	afv = math.Float64frombits(uint64(0xfff0000000000000))
	goto lK
asz:
	bkT = base.F64_add(base.F64_mul(cFL, bkQ), base.F64_mul(bkS, bkQ))
	goto asA
fk:
	clo = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(eM)+3188)), base.Ui32(int32(1))))
	Zq = *(*int32)(unsafe.Add(a, uint32(eM)+2920))
	*(*int32)(unsafe.Add(a, uint32(eM)+2920)) = 0
	if Zq != 0 {
		goto asB
	}
asC:
	*(*int32)(unsafe.Add(a, uint32(eM)+3260)) = 0
	*(*int64)(unsafe.Add(a, uint32(eM)+3176)) = aeF*1000000000 + aeE
	bA = eM
	bB = Ze
	bC = Zf
	bD = Zg
	a1 = Zh
	bE = Zi
	bF = Zj
	bG = Zk
	bH = Zl
	bI = Zm
	bJ = Zn
	bK = Zo
	bL = Zp
	goto l
asj:
	YE = yX + 4
	if uint32(YE) < uint32(YD) {
		ey = pf
		ez = pg
		eA = ph
		eB = pi
		di = h2
		eC = pj
		eD = pk
		eE = pl
		eF = pm
		f0 = pt
		eG = pn
		eH = po
		eI = pp
		eJ = pq
		eK = pr
		eL = ps
		eU = pT
		eV = pU
		goto O
	}
	if uint32(YE) < uint32(YD+a4r<<2) {
		yX = YE
		goto asi
	}
	ey = pf
	ez = pg
	eA = ph
	eB = pi
	di = h2
	eC = pj
	eD = pk
	eE = pl
	eF = pm
	f0 = pt
	eG = pn
	eH = po
	eI = pp
	eJ = pq
	eK = pr
	eL = ps
	eU = pT
	eV = pU
	goto O
asn:
	bd = a4y
	goto aso
P:
	*(*int32)(unsafe.Add(a, uint32(h6))) = h7
	cDa = *(*int64)(unsafe.Add(a, uint32(YI)))
	*(*int64)(unsafe.Add(a, uint32(h5))) = cDa
	a5d = 1
	clh = *(*int32)(unsafe.Add(a, uint32(as)+20))
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = clh + a5d
	h8 = a5d
	goto ai
asD:
	clb = *(*int32)(unsafe.Add(a, uint32(zf)))
	if clb == 1 {
		goto asE
	}
	a4Y = *(*int32)(unsafe.Add(a, uint32(as)+24))
	cld = *(*int32)(unsafe.Add(a, uint32(as)+20))
	cle = int32(*(*uint8)(unsafe.Add(a, uint32(as)+8)))
	Y2 = 32 - cle
	if uint32(a4Y+cld) < uint32(int32(uint32(int32(3)<<(uint(Y2)%32))>>2)) {
		h5 = zg
		h6 = zf
		h7 = bd
		goto P
	}
	a4Z = 2
	a40 = int32(1) << (uint(Y2) % 32)
	if uint32(a4Y) < uint32(int32(uint32(a40)>>(uint(a4Z)%32))) {
		goto asF
	}
	a41 = a40
asG:
	m.StepsLeft = b - 1
	clf = Fn2585(m, as, a41)
	a = m.M
	b = m.StepsLeft
	if clf == 2 {
		h8 = YU
		goto ai
	}
	a42 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+8)))
	a43 = 32 - a42
	Y3 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	Y4 = int32(uint32(bd) >> (uint(a42) % 32))
	a44 = 2
	Y5 = Y3 + Y4<<(uint(a44)%32)
	a45 = *(*int32)(unsafe.Add(a, uint32(Y5)))
	if uint32(a45) < uint32(a44) {
		goto asH
	}
	a47 = -1
	a48 = Y4
	a49 = Y5
	a5a = a45
	Y6 = 1
asI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y7 = 1
	*(*int32)(unsafe.Add(a, uint32(a49))) = a5a | Y7
	a5b = *(*int32)(unsafe.Add(a, uint32(as)+16))
	Y8 = int32(int64(a47<<(uint(a43)%32))^int64(a47)) & (a48 + Y6)
	Y9 = a5b + Y8<<2
	a5c = *(*int32)(unsafe.Add(a, uint32(Y9)))
	if uint32(Y7) < uint32(a5c) {
		a48 = Y8
		a49 = Y9
		a5a = a5c
		Y6 = Y6 + Y7
		goto asI
	}
	clg = int32(*(*uint8)(unsafe.Add(a, uint32(as)+8)))
	h5 = a5b + int32(1)<<(uint(32-clg)%32)<<2 + Y8<<3
	h6 = Y9
	h7 = bd
	goto P
lI:
	ck8 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+8)))
	m.StepsLeft = b - 1
	ck9 = Fn2585(m, as, int32(1)<<(uint(32-ck8)%32))
	a = m.M
	b = m.StepsLeft
	if ck9 == 2 {
		goto asJ
	}
	a4M = int32(*(*uint8)(unsafe.Add(a, uint32(as)+8)))
	a4N = 32 - a4M
	YV = *(*int32)(unsafe.Add(a, uint32(as)+16))
	YW = int32(uint32(bd) >> (uint(a4M) % 32))
	a4O = 2
	YX = YV + YW<<(uint(a4O)%32)
	a4P = *(*int32)(unsafe.Add(a, uint32(YX)))
	if uint32(a4P) < uint32(a4O) {
		goto asK
	}
	a4R = -1
	a4S = YW
	a4T = YX
	a4U = a4P
	YY = 1
asL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	YZ = 1
	*(*int32)(unsafe.Add(a, uint32(a4T))) = a4U | YZ
	a4V = *(*int32)(unsafe.Add(a, uint32(as)+16))
	Y0 = int32(int64(a4R<<(uint(a4N)%32))^int64(a4R)) & (a4S + YY)
	Y1 = a4V + Y0<<2
	a4W = *(*int32)(unsafe.Add(a, uint32(Y1)))
	if uint32(YZ) < uint32(a4W) {
		a4S = Y0
		a4T = Y1
		a4U = a4W
		YY = YY + YZ
		goto asL
	}
	cla = int32(*(*uint8)(unsafe.Add(a, uint32(as)+8)))
	h5 = a4V + int32(1)<<(uint(32-cla)%32)<<2 + Y0<<3
	h6 = Y1
	h7 = bd
	goto P
fm:
	zf = base.I32_wrap_i64(int64(uint64(Du) >> 32))
	zg = base.I32_wrap_i64(Du)
	if zg != 0 {
		goto asM
	}
asN:
	YU = 0
	if bd == YU {
		h8 = YU
		goto ai
	}
	if zg != 0 {
		goto asD
	}
	goto lI
asp:
	bh7 = *(*int64)(unsafe.Add(a, uint32(as)+8))
	a4A = base.I32_wrap_i64(bh7) & 255
	YJ = int32(uint32(bd) >> (uint(a4A) % 32))
	a4B = 2
	YK = ze + YJ<<(uint(a4B)%32)
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = YK
	a4C = 32 - a4A
	a4D = ze + int32(1)<<(uint(a4C)%32)<<(uint(a4B)%32) + YJ<<3
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = a4D
	YL = *(*int32)(unsafe.Add(a, uint32(YK)))
	if YL == 0 {
		goto asO
	}
	if YL&-2 != bd {
		goto lL
	}
	cC2 = *(*int64)(unsafe.Add(a, uint32(a4D)))
	if cC2 != bh6 {
		goto lL
	}
	cC3 = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	Du = cC3
	goto fm
asO:
	cC1 = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	Du = cC1
	goto fm
lL:
	ck5 = 0
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(ck5)
	a4E = -1
	cC4 = *(*int64)(unsafe.Add(a, uint32(a0)))
	YM = 1
	a4F = YK
	a4G = YJ
	YN = YL
	YO = ze
	a4H = 0
	aeC = bh7
	aeD = cC4
asP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4H != 0 {
		YP = a0
		h4 = YO
		Ds = aeC
		Dt = aeD
		YQ = 1
		goto lM
	}
	if YN == 1 {
		goto asQ
	}
	*(*int32)(unsafe.Add(a, uint32(a4F))) = YN | 1
	cC6 = *(*int64)(unsafe.Add(a, uint32(as)+8))
	ck6 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	YP = a0 + 8
	h4 = ck6
	Ds = cC6
	Dt = aeD
	YQ = 0
lM:
	YR = (YM + a4G) & int32(int64(a4E<<(uint(a4C)%32))^int64(a4E))
	YS = h4 + YR<<2
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = YS
	if h4 != 0 {
		goto asR
	}
	a4I = 0
asS:
	a4J = h4 + a4I<<2 + YR<<3
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = a4J
	YT = *(*int32)(unsafe.Add(a, uint32(YS)))
	if YT != 0 {
		goto asT
	}
	a4K = YP
asU:
	*(*int64)(unsafe.Add(a, uint32(a0))) = Dt
	cC9 = *(*int64)(unsafe.Add(a, uint32(a4K)))
	Du = cC9
	goto fm
asQ:
	cC5 = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	YP = a0
	h4 = YO
	Ds = aeC
	Dt = cC5
	YQ = 1
	goto lM
asR:
	a4I = int32(1) << (uint(32-base.I32_wrap_i64(Ds)&255) % 32)
	goto asS
lN:
	YM = YM + 1
	a4F = YS
	a4G = YR
	YN = YT
	YO = h4
	a4H = YQ
	aeC = Ds
	aeD = Dt
	goto asP
asT:
	if YT&-2 != bd {
		goto lN
	}
	cC7 = *(*int64)(unsafe.Add(a, uint32(a4J)))
	cC8 = *(*int64)(unsafe.Add(a, uint32(YI)))
	if cC7 != cC8 {
		goto lN
	}
	a4K = a0 + 8
	goto asU
asM:
	a4L = 1
	ck7 = *(*int32)(unsafe.Add(a, uint32(zf)))
	if uint32(a4L) < uint32(ck7) {
		h8 = a4L
		goto ai
	}
	goto asN
asJ:
	h8 = 0
	goto ai
asK:
	if YV != 0 {
		goto asV
	}
	a4Q = 0
asW:
	h5 = YV + a4Q<<2 + YW<<3
	h6 = YX
	h7 = bd
	goto P
asV:
	a4Q = int32(1) << (uint(a4N) % 32)
	goto asW
asE:
	clc = *(*int32)(unsafe.Add(a, uint32(as)+24))
	a4X = 1
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = clc - a4X
	h5 = zg
	h6 = zf
	h7 = bd | a4X
	goto P
asF:
	a41 = a4Z << (uint(Y2) % 32)
	goto asG
asH:
	if Y3 != 0 {
		goto asX
	}
	a46 = 0
asY:
	h5 = Y3 + a46<<2 + Y4<<3
	h6 = Y5
	h7 = bd
	goto P
asX:
	a46 = int32(1) << (uint(a43) % 32)
	goto asY
asq:
	cli = *(*int32)(unsafe.Add(a, uint32(y3)+64))
	if uint32(Za) < uint32(a5f+cli<<2) {
		YF = Za
		goto asl
	}
	goto asr
asB:
	a5l = *(*int32)(unsafe.Add(a, uint32(Zq)))
	if a5l != 4 {
		goto asZ
	}
as0:
	m.StepsLeft = b - 1
	Fn1062(m, Zq)
	a = m.M
	b = m.StepsLeft
	goto asC
asZ:
	m.StepsLeft = b - 1
	Fn1062(m, a5l)
	a = m.M
	b = m.StepsLeft
	goto as0
aw:
	cpy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2308)))
	if cpy != 0 {
		goto fn
	}
	a8n = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if a8n == 0 {
		goto c
	}
	cpz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2309)))
	if cpz != 1 {
		goto fo
	}
	cpA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2310)))
	cpB = *(*int32)(unsafe.Add(a, uint32(g)))
	cpC = *(*int32)(unsafe.Add(a, uint32(cpB)))
	cpD = *(*int32)(unsafe.Add(a, uint32(cpC)+64))
	if (cpA^1)&base.B2i32(cpD != 0) != 0 {
		goto fo
	}
	cD2 = *(*int64)(unsafe.Add(a, uint32(g)+2312))
	bjK = 9223372036854775807
	cpE = *(*int32)(unsafe.Add(a, uint32(g)+48))
	a8o = cpE + a8n*2176
	bjL = *(*int64)(unsafe.Add(a, uint32(a8o-2088)))
	bjM = *(*int64)(unsafe.Add(a, uint32(a8o-2096)))
	D3 = bjL - bjM
	if uint64(bjK) <= uint64(D3) {
		goto as1
	}
	bjN = D3
as2:
	if 0 < D3 {
		goto as3
	}
	bjO = D3
as4:
	if uint64(bjM) < uint64(bjL) {
		goto as5
	}
	bjP = bjO
as6:
	if bjP < cD2 {
		goto fo
	}
	cpF = 25953036
	a8p = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = a8p + 1
	cpG = base.I32_rem_s(a8p, int32(200))
	if cpG != 0 {
		goto lO
	}
	m.StepsLeft = b - 1
	Fn3727(m, g)
	a = m.M
	b = m.StepsLeft
	a8q = *(*int32)(unsafe.Add(a, uint32(g)))
	cpH = int32(*(*uint8)(unsafe.Add(a, uint32(a8q)+uint32(_consts[17]))))
	if cpH == 1 {
		goto as7
	}
as8:
	cpI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2311)))
	if cpI != 1 {
		goto lO
	}
	cpJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn3435(m, cpJ)
	a = m.M
	b = m.StepsLeft
lO:
	a8r = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if a8r == 0 {
		goto c
	}
	bjQ = 9223372036854775807
	cpK = *(*int32)(unsafe.Add(a, uint32(g)+48))
	t = cpK + a8r*2176
	a8s = t - 2088
	bjR = *(*int64)(unsafe.Add(a, uint32(a8s)))
	bjS = *(*int64)(unsafe.Add(a, uint32(t-2096)))
	D4 = bjR - bjS
	if uint64(bjQ) <= uint64(D4) {
		goto as9
	}
	bjT = D4
ata:
	if 0 < D4 {
		goto atb
	}
	bjU = D4
atc:
	if uint64(bjS) < uint64(bjR) {
		goto atd
	}
	ae9 = bjU
ate:
	*(*int64)(unsafe.Add(a, uint32(d)+1184)) = ae9
	cD3 = *(*int64)(unsafe.Add(a, uint32(t-536)))
	cD4 = *(*int64)(unsafe.Add(a, uint32(t-544)))
	cD5 = *(*int64)(unsafe.Add(a, uint32(t-552)))
	cD6 = *(*int64)(unsafe.Add(a, uint32(t-560)))
	cD7 = *(*int64)(unsafe.Add(a, uint32(t-568)))
	cD8 = *(*int64)(unsafe.Add(a, uint32(t-576)))
	cD9 = *(*int64)(unsafe.Add(a, uint32(t-584)))
	cEa = *(*int64)(unsafe.Add(a, uint32(t-592)))
	cEb = *(*int64)(unsafe.Add(a, uint32(t-600)))
	cEc = *(*int64)(unsafe.Add(a, uint32(t-608)))
	cEd = *(*int64)(unsafe.Add(a, uint32(t-616)))
	cEe = *(*int64)(unsafe.Add(a, uint32(t-624)))
	cEf = *(*int64)(unsafe.Add(a, uint32(t-632)))
	cEg = *(*int64)(unsafe.Add(a, uint32(t-640)))
	cEh = *(*int64)(unsafe.Add(a, uint32(t-648)))
	cEi = *(*int64)(unsafe.Add(a, uint32(t-656)))
	cEj = *(*int64)(unsafe.Add(a, uint32(t-664)))
	cEk = *(*int64)(unsafe.Add(a, uint32(t-672)))
	cEl = *(*int64)(unsafe.Add(a, uint32(t-680)))
	cEm = *(*int64)(unsafe.Add(a, uint32(t-688)))
	cEn = *(*int64)(unsafe.Add(a, uint32(t-696)))
	cEo = *(*int64)(unsafe.Add(a, uint32(t-704)))
	cEp = *(*int64)(unsafe.Add(a, uint32(t-712)))
	cEq = *(*int64)(unsafe.Add(a, uint32(t-720)))
	cEr = *(*int64)(unsafe.Add(a, uint32(t-728)))
	cEs = *(*int64)(unsafe.Add(a, uint32(t-736)))
	cEt = *(*int64)(unsafe.Add(a, uint32(t-744)))
	cEu = *(*int64)(unsafe.Add(a, uint32(t-752)))
	cEv = *(*int64)(unsafe.Add(a, uint32(t-760)))
	cEw = *(*int64)(unsafe.Add(a, uint32(t-768)))
	cEx = *(*int64)(unsafe.Add(a, uint32(t-776)))
	cEy = *(*int64)(unsafe.Add(a, uint32(t-784)))
	cEz = *(*int64)(unsafe.Add(a, uint32(t-792)))
	cEA = *(*int64)(unsafe.Add(a, uint32(t-800)))
	cEB = *(*int64)(unsafe.Add(a, uint32(t-808)))
	cEC = *(*int64)(unsafe.Add(a, uint32(t-816)))
	cED = *(*int64)(unsafe.Add(a, uint32(t-824)))
	cEE = *(*int64)(unsafe.Add(a, uint32(t-832)))
	cEF = *(*int64)(unsafe.Add(a, uint32(t-840)))
	cEG = *(*int64)(unsafe.Add(a, uint32(t-848)))
	cEH = *(*int64)(unsafe.Add(a, uint32(t-856)))
	cEI = *(*int64)(unsafe.Add(a, uint32(t-864)))
	cEJ = *(*int64)(unsafe.Add(a, uint32(t-872)))
	cEK = *(*int64)(unsafe.Add(a, uint32(t-880)))
	cEL = *(*int64)(unsafe.Add(a, uint32(t-888)))
	cEM = *(*int64)(unsafe.Add(a, uint32(t-896)))
	cEN = *(*int64)(unsafe.Add(a, uint32(t-904)))
	cEO = *(*int64)(unsafe.Add(a, uint32(t-912)))
	cEP = *(*int64)(unsafe.Add(a, uint32(t-920)))
	cEQ = *(*int64)(unsafe.Add(a, uint32(t-928)))
	cER = *(*int64)(unsafe.Add(a, uint32(t-936)))
	cES = *(*int64)(unsafe.Add(a, uint32(t-944)))
	cET = *(*int64)(unsafe.Add(a, uint32(t-952)))
	cEU = *(*int64)(unsafe.Add(a, uint32(t-960)))
	cEV = *(*int64)(unsafe.Add(a, uint32(t-968)))
	cEW = *(*int64)(unsafe.Add(a, uint32(t-976)))
	cEX = *(*int64)(unsafe.Add(a, uint32(t-984)))
	cEY = *(*int64)(unsafe.Add(a, uint32(t-992)))
	cEZ = *(*int64)(unsafe.Add(a, uint32(t-1000)))
	cE0 = *(*int64)(unsafe.Add(a, uint32(t-1008)))
	cE1 = *(*int64)(unsafe.Add(a, uint32(t-1016)))
	cE2 = *(*int64)(unsafe.Add(a, uint32(t-1024)))
	cE3 = *(*int64)(unsafe.Add(a, uint32(t-1032)))
	cE4 = *(*int64)(unsafe.Add(a, uint32(t-1040)))
	cE5 = *(*int64)(unsafe.Add(a, uint32(t-1056)))
	cE6 = *(*int64)(unsafe.Add(a, uint32(t-1048)))
	bjV = *(*int64)(unsafe.Add(a, uint32(t-1968)))
	*(*int64)(unsafe.Add(a, uint32(d)+1216)) = bjV
	bjW = cD3 + (cD4 + (cD5 + (cD6 + (cD7 + (cD8 + (cD9 + (cEa + (cEb + (cEc + (cEd + (cEe + (cEf + (cEg + (cEh + (cEi + (cEj + (cEk + (cEl + (cEm + (cEn + (cEo + (cEp + (cEq + (cEr + (cEs + (cEt + (cEu + (cEv + (cEw + (cEx + (cEy + (cEz + (cEA + (cEB + (cEC + (cED + (cEE + (cEF + (cEG + (cEH + (cEI + (cEJ + (cEK + (cEL + (cEM + (cEN + (cEO + (cEP + (cEQ + (cER + (cES + (cET + (cEU + (cEV + (cEW + (cEX + (cEY + (cEZ + (cE0 + (cE1 + (cE2 + (cE3 + (cE4 + (cE5 + cE6))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))
	*(*int64)(unsafe.Add(a, uint32(d)+1192)) = bjW
	cE7 = *(*int64)(unsafe.Add(a, uint32(t-1568)))
	cE8 = *(*int64)(unsafe.Add(a, uint32(t-2048)))
	bjX = cE7 + cE8
	*(*int64)(unsafe.Add(a, uint32(d)+1200)) = bjX
	cE9 = *(*int64)(unsafe.Add(a, uint32(t-1152)))
	cFa = *(*int64)(unsafe.Add(a, uint32(t-2056)))
	cFb = *(*int64)(unsafe.Add(a, uint32(t-2040)))
	cFc = *(*int64)(unsafe.Add(a, uint32(t-1984)))
	cFd = *(*int64)(unsafe.Add(a, uint32(t-1880)))
	cFe = *(*int64)(unsafe.Add(a, uint32(t-1728)))
	cFf = *(*int64)(unsafe.Add(a, uint32(t-1560)))
	cFg = *(*int64)(unsafe.Add(a, uint32(t-1320)))
	cFh = *(*int64)(unsafe.Add(a, uint32(t-1208)))
	bjY = cE9 + (cFa + (cFb + (cFc + (cFd + (cFe + (cFf + (cFg + cFh)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+1208)) = bjY
	cFi = *(*int64)(unsafe.Add(a, uint32(t-1736)))
	cFj = *(*int64)(unsafe.Add(a, uint32(t-1888)))
	bjZ = cFi + cFj
	*(*int64)(unsafe.Add(a, uint32(d)+1224)) = bjZ
	bj0 = *(*int64)(unsafe.Add(a, uint32(t-1232)))
	bj1 = *(*int64)(unsafe.Add(a, uint32(t-1312)))
	bj2 = *(*int64)(unsafe.Add(a, uint32(t-1744)))
	cFk = *(*int64)(unsafe.Add(a, uint32(g)+2360))
	*(*int64)(unsafe.Add(a, uint32(g)+2360)) = cFk + bjZ
	cFl = *(*int64)(unsafe.Add(a, uint32(g)+2352))
	*(*int64)(unsafe.Add(a, uint32(g)+2352)) = bjV + cFl
	cFm = *(*int64)(unsafe.Add(a, uint32(g)+2344))
	*(*int64)(unsafe.Add(a, uint32(g)+2344)) = cFm + bjY
	cFn = *(*int64)(unsafe.Add(a, uint32(g)+2336))
	*(*int64)(unsafe.Add(a, uint32(g)+2336)) = cFn + bjX
	cFo = *(*int64)(unsafe.Add(a, uint32(g)+2328))
	*(*int64)(unsafe.Add(a, uint32(g)+2328)) = cFo + bjW
	cFp = *(*int64)(unsafe.Add(a, uint32(g)+2320))
	*(*int64)(unsafe.Add(a, uint32(g)+2320)) = cFp + ae9
	*(*int64)(unsafe.Add(a, uint32(d)+1232)) = bj2
	*(*int64)(unsafe.Add(a, uint32(d)+1240)) = bj1
	*(*int64)(unsafe.Add(a, uint32(d)+1248)) = bj0
	cFq = *(*int64)(unsafe.Add(a, uint32(g)+2368))
	*(*int64)(unsafe.Add(a, uint32(g)+2368)) = bj2 + cFq
	cFr = *(*int64)(unsafe.Add(a, uint32(g)+2376))
	*(*int64)(unsafe.Add(a, uint32(g)+2376)) = bj1 + cFr
	cFs = *(*int64)(unsafe.Add(a, uint32(g)+2384))
	*(*int64)(unsafe.Add(a, uint32(g)+2384)) = bj0 + cFs
	*(*int64)(unsafe.Add(a, uint32(d)+516)) = 0
	zO = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+508)) = uint8(zO)
	*(*int32)(unsafe.Add(a, uint32(d)+504)) = zO
	*(*uint8)(unsafe.Add(a, uint32(d)+500)) = uint8(zO)
	*(*int32)(unsafe.Add(a, uint32(d)+496)) = 25397120
	cpL = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, uint32(d)+524)) = cpL
	m.StepsLeft = b - 1
	eR = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+512)) = eR
	if eR == zO {
		goto atf
	}
	aam = 0
	*(*uint8)(unsafe.Add(a, uint32(eR))) = uint8(aam)
	*(*uint8)(unsafe.Add(a, uint32(eR)+63)) = uint8(aam)
	*(*int64)(unsafe.Add(a, uint32(d)+516)) = 34359738432
	a8u = 8573354
	if base.B2i32(uint32(eR - -64) <= uint32(a8u))|base.B2i32(uint32(a8u) < uint32(eR)) == aam {
		goto atg
	}
	bj3 = 4198277834460520781
ath:
	zP = 0
	*(*uint8)(unsafe.Add(a, uint32(eR)+8)) = uint8(zP)
	*(*int64)(unsafe.Add(a, uint32(eR))) = bj3
	cpN = *(*int32)(unsafe.Add(a, uint32(g)))
	cpO = *(*int32)(unsafe.Add(a, uint32(cpN)))
	bj4 = *(*int64)(unsafe.Add(a, uint32(a8s)))
	bj5 = *(*int64)(unsafe.Add(a, uint32(g)+1080))
	cpP = *(*int32)(unsafe.Add(a, uint32(t-2128)))
	m.StepsLeft = b - 1
	cpQ = Fn3717(m, cpP)
	a = m.M
	b = m.StepsLeft
	pC = *(*int32)(unsafe.Add(a, uint32(g)))
	cpR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(pC)+2660))))
	cpS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(pC)+3188)), base.Ui32(int32(1))))
	bj6 = 9223372036854775807
	D5 = bj4 - bj5
	if uint64(bj6) <= uint64(D5) {
		goto ati
	}
	bj7 = D5
atj:
	if 0 < D5 {
		goto atk
	}
	bj8 = D5
atl:
	if uint64(bj5) < uint64(bj4) {
		goto atm
	}
	D6 = bj8
atn:
	a8v = *(*int32)(unsafe.Add(a, uint32(pC)+112))
	if a8v != 0 {
		goto ato
	}
	a8O = zP
atp:
	cqc = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(pC)+3188)), base.Ui32(int32(1))))
	cqd = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cqe = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cqf = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = 42
	a8P = d + 496
	m.StepsLeft = b - 1
	Fn5445(m, a8P, 8403416, d+208)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = cpO
	m.StepsLeft = b - 1
	Fn5445(m, a8P, 8467525, d+192)
	a = m.M
	b = m.StepsLeft
	if D6 == 9223372036854775807 {
		afG = math.Float64frombits(uint64(0x7ff0000000000000))
		goto lP
	}
	if D6 == int64(-9223372036854775807-1) {
		afG = math.Float64frombits(uint64(0xfff0000000000000))
		goto lP
	}
	afG = base.F64_div(base.F64_convert_i64_s(D6), float64(1e+09))
lP:
	*(*float64)(unsafe.Add(a, uint32(d)+176)) = afG
	dk = d + 496
	m.StepsLeft = b - 1
	Fn5445(m, dk, 8498568, d+176)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = cpQ
	m.StepsLeft = b - 1
	Fn5445(m, dk, 8451525, d+160)
	a = m.M
	b = m.StepsLeft
	cFu = *(*int64)(unsafe.Add(a, uint32(t-2112)))
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = cFu
	ij = g + 2400
	m.StepsLeft = b - 1
	Fn11121(m, ij, 8532886, d+144, 31, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = ij
	m.StepsLeft = b - 1
	Fn5445(m, dk, 8451481, d+128)
	a = m.M
	b = m.StepsLeft
	cqg = *(*int32)(unsafe.Add(a, uint32(t-2104)))
	cqh = *(*int32)(unsafe.Add(a, uint32(g)))
	cqi = int32(*(*uint8)(unsafe.Add(a, uint32(cqh)+2836)))
	cqj = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+2404)) = uint8(cqj)
	if cqg != 0 {
		goto atq
	}
	a8Q = 32
atr:
	*(*uint8)(unsafe.Add(a, uint32(g)+2403)) = uint8(a8Q)
	cqk = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if cqk != 0 {
		goto ats
	}
	a8R = 32
att:
	*(*uint8)(unsafe.Add(a, uint32(g)+2402)) = uint8(a8R)
	cql = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if cql == 1 {
		goto atu
	}
	a8S = 32
atv:
	*(*uint8)(unsafe.Add(a, uint32(g)+2401)) = uint8(a8S)
	if cqi != 0 {
		goto atw
	}
	a8T = 32
atx:
	*(*uint8)(unsafe.Add(a, uint32(g)+2400)) = uint8(a8T)
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = ij
	m.StepsLeft = b - 1
	Fn5445(m, dk, 8451515, d+112)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = int32(uint32(cpR) >> 10)
	a8U = 8403410
	m.StepsLeft = b - 1
	Fn5445(m, dk, a8U, d+96)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = a8O
	m.StepsLeft = b - 1
	Fn5445(m, dk, a8U, d+80)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cqf
	aap = 8403428
	m.StepsLeft = b - 1
	Fn5445(m, dk, aap, d - -64)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cqe
	m.StepsLeft = b - 1
	Fn5445(m, dk, aap, d+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cqd
	m.StepsLeft = b - 1
	Fn5445(m, dk, aap, d+32)
	a = m.M
	b = m.StepsLeft
	cqm = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if cqm == 0 {
		goto aty
	}
atz:
	cqo = 0
	*(*uint8)(unsafe.Add(a, uint32(ij))) = uint8(cqo)
atA:
	*(*int32)(unsafe.Add(a, uint32(d))) = ij
	a8V = d + 496
	m.StepsLeft = b - 1
	Fn5445(m, a8V, 8451481, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3728(m, d+1184, a8V)
	a = m.M
	b = m.StepsLeft
	cqp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+500)))
	if cqp == 1 {
		goto atB
	}
	*(*int64)(unsafe.Add(a, uint32(d)+516)) = 0
	aaq = *(*int32)(unsafe.Add(a, uint32(d)+512))
	a8X = 0
	*(*int32)(unsafe.Add(a, uint32(d)+512)) = a8X
	if aaq == a8X {
		goto A
	}
	cqr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	cqs = Fn977(m, aaq, cqr)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aaq)
	a = m.M
	b = m.StepsLeft
A:
	*(*int32)(unsafe.Add(a, uint32(d)+496)) = 25455760
	cqt = *(*int32)(unsafe.Add(a, uint32(d)+512))
	m.StepsLeft = b - 1
	Fn1062(m, cqt)
	a = m.M
	b = m.StepsLeft
fo:
	a8Y = *(*int32)(unsafe.Add(a, uint32(g)+2304))
	if a8Y == 0 {
		goto fn
	}
	a8Z = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if a8Z == 0 {
		goto c
	}
	a80 = *(*int32)(unsafe.Add(a, uint32(g)))
	cqu = *(*int32)(unsafe.Add(a, uint32(a80)))
	a81 = *(*int32)(unsafe.Add(a, uint32(cqu)+68))
	cqv = *(*int32)(unsafe.Add(a, uint32(g)+48))
	cqw = *(*int32)(unsafe.Add(a, uint32(cqv+a8Z*2176-2128)))
	*(*int32)(unsafe.Add(a, uint32(d)+1192)) = cqw
	cqx = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+1188)) = cqx
	*(*uint8)(unsafe.Add(a, uint32(d)+1185)) = uint8(base.B2i32(zx == 0))
	cqy = int32(*(*uint8)(unsafe.Add(a, uint32(a80)+2836)))
	cqz = cqy ^ 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1184)) = uint8(cqz)
	a82 = d + 1184
	m.StepsLeft = b - 1
	m.T0[a8Y].(func(*base.Module, int32, int32, int32))(m, a81, 2, a82)
	a = m.M
	b = m.StepsLeft
	if zx != 0 {
		goto fn
	}
	cqA = *(*int32)(unsafe.Add(a, uint32(g)+2304))
	m.StepsLeft = b - 1
	m.T0[cqA].(func(*base.Module, int32, int32, int32))(m, a81, 3, a82)
	a = m.M
	b = m.StepsLeft
fn:
	if zx == 0 {
		goto atC
	}
atD:
	cqB = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+2308)) = uint8(cqB)
	m.G0 = d + 2208
	a84 = *(*int32)(unsafe.Add(a, uint32(T)+196))
	if a84 != 0 {
		goto atE
	}
atF:
	cqD = int32(*(*uint8)(unsafe.Add(a, uint32(zp)+160)))
	if uint32(cqD) < 3 {
		goto atG
	}
	goto b
lQ:
	biS = 9223372036854775807
	biT = *(*int64)(unsafe.Add(a, uint32(ZO)+88))
	biU = *(*int64)(unsafe.Add(a, uint32(ZO)+80))
	DQ = biT - biU
	if uint64(biS) <= uint64(DQ) {
		goto atH
	}
	biV = DQ
atI:
	if 0 < DQ {
		goto atJ
	}
	biW = DQ
atK:
	if uint64(biU) < uint64(biT) {
		goto atL
	}
	DR = biW
atM:
	if ae0 < DR {
		goto atN
	}
	biX = ae0
atO:
	p1 = biR + DR
	iq = biX
	goto fK
atP:
	if a6y&a6x == 0 {
		p1 = aeZ
		iq = DP
		goto fK
	}
	ZO = a6A
	biR = aeZ
	ae0 = DP
	goto lQ
atQ:
	m.StepsLeft = b - 1
	Fn10874(m, px, a6q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
pG:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597637
	base.Wasm_trap_unreachable()
	for {
	}
atR:
	m.StepsLeft = b - 1
	Fn10874(m, zr, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
atS:
	m.StepsLeft = b - 1
	Fn10874(m, pv, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
pn:
	Zv = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if Zv == 0 {
		goto c
	}
	a5n = *(*int32)(unsafe.Add(a, uint32(g)+48))
	a5o = d + 1184
	m.StepsLeft = b - 1
	clE = Fn914(m, 25349928, a5o)
	a = m.M
	b = m.StepsLeft
	cDb = int64(*(*int32)(unsafe.Add(a, uint32(d)+1192)))
	cDc = *(*int64)(unsafe.Add(a, uint32(d)+1184))
	eN = a5n + Zv*2176
	*(*int32)(unsafe.Add(a, uint32(eN-2076))) = 0
	Zw = eN - 2088
	aeG = cDb + cDc*1000000000
	*(*int64)(unsafe.Add(a, uint32(Zw))) = aeG
	clF = *(*int32)(unsafe.Add(a, uint32(g)))
	clG = *(*int32)(unsafe.Add(a, uint32(clF)+3260))
	*(*int32)(unsafe.Add(a, uint32(eN-2108))) = clG
	clH = int32(*(*uint8)(unsafe.Add(a, uint32(zp+128)+40)))
	*(*uint8)(unsafe.Add(a, uint32(eN-2136))) = uint8(clH)
	clI = *(*int32)(unsafe.Add(a, uint32(g)))
	eO = *(*int32)(unsafe.Add(a, uint32(clI)))
	bh8 = 9223372036854775807
	a5p = eN - 2096
	bh9 = *(*int64)(unsafe.Add(a, uint32(a5p)))
	Dv = aeG - bh9
	if uint64(bh8) <= uint64(Dv) {
		goto atT
	}
	bia = Dv
atU:
	if 0 < Dv {
		goto atV
	}
	bib = Dv
atW:
	if uint64(bh9) < uint64(aeG) {
		goto atX
	}
	pV = bib
atY:
	*(*int64)(unsafe.Add(a, uint32(d)+1184)) = pV
	clJ = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(clJ)
	a5q = *(*int32)(unsafe.Add(a, uint32(eO)+80))
	if a5q != 0 {
		goto atZ
	}
at0:
	clL = int32(*(*uint8)(unsafe.Add(a, uint32(eN-2144))))
	if clL != 0 {
		goto lR
	}
	Dw = *(*int64)(unsafe.Add(a, uint32(eN-2160)))
	*(*int64)(unsafe.Add(a, uint32(d)+1184)) = Dw
	clM = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(clM)
	a5r = *(*int32)(unsafe.Add(a, uint32(eO)+80))
	if a5r != 0 {
		goto at1
	}
at2:
	clO = base.AtomicLoad32_8u(m, int32(25953000), int32(0))
	if clO&1 != 0 {
		goto lS
	}
	m.StepsLeft = b - 1
	clP = Fn894(m, 25953000)
	a = m.M
	b = m.StepsLeft
	if clP == 0 {
		goto lS
	}
	*(*int64)(unsafe.Add(a, _consts[57])) = 1000000000
	m.StepsLeft = b - 1
	Fn895(m, 25953000)
	a = m.M
	b = m.StepsLeft
lS:
	aeH = *(*int64)(unsafe.Add(a, uint32(eO)+uint32(_consts[164])))
	if aeH == 0 {
		goto a7
	}
	bic = *(*int64)(unsafe.Add(a, _consts[57]))
	bid = aeH + bic
	if base.B2i32(bic < 0)&base.B2i32(uint64(aeH) < uint64(bid)) != 0 {
		goto a7
	}
	cDd = *(*int64)(unsafe.Add(a, uint32(Zw)))
	if uint64(bid) <= uint64(cDd) {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(d)+1184)) = pV
	clQ = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(clQ)
	a5s = *(*int32)(unsafe.Add(a, uint32(eO)+80))
	if a5s == 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	m.T0[a5s].(func(*base.Module, int32, int32))(m, 10, d+1184)
	a = m.M
	b = m.StepsLeft
	clR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(clR) {
		goto b
	}
a7:
	if pV <= Dw {
		eP = Zu
		goto B
	}
	clS = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(clS)
	aeI = pV - Dw
	*(*int64)(unsafe.Add(a, uint32(d)+1184)) = aeI
	a5t = *(*int32)(unsafe.Add(a, uint32(eO)+80))
	if a5t != 0 {
		goto at3
	}
at4:
	cDe = base.I64_div_s(Dw, int64(2))
	if base.B2i32(aeI <= 5000000)&base.B2i32(aeI <= cDe) != 0 {
		eP = Zu
		goto B
	}
	Zx = eN - 2072
	base.MemoryCopy(m, d+1184, Zx, int32(1016))
	Zy = Zx
	zq = -2032
at5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(zq)+uint32(_consts[165]))))
	if pv != 127 {
		goto at6
	}
at7:
	a5z = zq + 16
	if a5z != 0 {
		Zy = Zy + 8
		zq = a5z
		goto at5
	}
	a5A = 0
	base.MemoryFill(m, d+496, a5A, int32(528))
	ZA = a5A
at8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5B = ZA << 3
	clZ = int32(*(*uint8)(unsafe.Add(a, uint32(a5B)+uint32(_consts[166]))))
	a5C = clZ
	bie = 0
at9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zr = a5C & 255
	if 127 <= uint32(zr) {
		goto atR
	}
	cDf = *(*int64)(unsafe.Add(a, uint32(d+1184+zr<<3)))
	bif = cDf + bie
	a5D = int32(*(*uint8)(unsafe.Add(a, uint32(zr<<4)+uint32(_consts[62]))))
	if a5D != 127 {
		a5C = a5D
		bie = bif
		goto at9
	}
	*(*int64)(unsafe.Add(a, uint32(d+496+a5B))) = bif
	a5E = ZA + 1
	if a5E != 66 {
		ZA = a5E
		goto at8
	}
	zs = 2
	zt = d + 512
	a5F = 66
	pW = 0
aua:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dz = *(*int64)(unsafe.Add(a, uint32(zt-8)))
	cl0 = base.B2i32(pW < Dz)
	if pW < Dz {
		goto aub
	}
	a5G = a5F
auc:
	DA = *(*int64)(unsafe.Add(a, uint32(zt)))
	if pW < Dz {
		goto aud
	}
	pX = pW
aue:
	cl1 = base.B2i32(pX < DA)
	if pX < DA {
		goto auf
	}
	zu = a5G
aug:
	if pX < DA {
		goto auh
	}
	big = pX
aui:
	a5H = zs + 2
	if a5H != 64 {
		zs = a5H
		zt = zt + 16
		a5F = zu
		pW = big
		goto aua
	}
	pw = 1
	a5I = zu & 255
	if a5I == 66 {
		eP = pw
		goto B
	}
	cl2 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(cl2)
	*(*int32)(unsafe.Add(a, uint32(d)+1184)) = a5I
	a5J = *(*int32)(unsafe.Add(a, uint32(eO)+80))
	if a5J != 0 {
		goto auj
	}
auk:
	if zu&255 != 19 {
		eP = pw
		goto B
	}
	zv = 2
	zw = Zv*2176 + a5n - 520
	a5K = 66
	pY = 0
aul:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DB = *(*int64)(unsafe.Add(a, uint32(zw)))
	cl4 = base.B2i32(pY < DB)
	if pY < DB {
		goto aum
	}
	a5L = a5K
aun:
	DC = *(*int64)(unsafe.Add(a, uint32(zw+8)))
	if pY < DB {
		goto auo
	}
	pZ = pY
aup:
	cl5 = base.B2i32(pZ < DC)
	if pZ < DC {
		goto auq
	}
	ZB = a5L
aur:
	if pZ < DC {
		goto aus
	}
	bih = pZ
aut:
	a5M = zv + 2
	if a5M != 64 {
		zv = a5M
		zw = zw + 16
		a5K = ZB
		pY = bih
		goto aul
	}
	a5N = ZB & 255
	if a5N == 66 {
		eP = pw
		goto B
	}
	cl6 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(cl6)
	*(*int32)(unsafe.Add(a, uint32(d)+1184)) = a5N
	a5O = *(*int32)(unsafe.Add(a, uint32(eO)+80))
	if a5O == 0 {
		eP = pw
		goto B
	}
	m.StepsLeft = b - 1
	m.T0[a5O].(func(*base.Module, int32, int32))(m, 21, d+1184)
	a = m.M
	b = m.StepsLeft
	cl7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(cl7) {
		goto b
	}
	eP = pw
B:
	*(*uint8)(unsafe.Add(a, uint32(d)+1184)) = uint8(eP)
	a5P = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(a5P)
	a5Q = *(*int32)(unsafe.Add(a, uint32(eO)+80))
	if a5Q == a5P {
		goto lR
	}
	m.StepsLeft = b - 1
	m.T0[a5Q].(func(*base.Module, int32, int32))(m, 8, d+1184)
	a = m.M
	b = m.StepsLeft
	cl8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(cl8) {
		goto b
	}
lR:
	cDg = *(*int64)(unsafe.Add(a, uint32(g)+2392))
	*(*int64)(unsafe.Add(a, uint32(g)+2392)) = cDg + 1
	cDh = *(*int64)(unsafe.Add(a, uint32(g)+2120))
	bii = 9223372036854775807
	bij = *(*int64)(unsafe.Add(a, uint32(Zw)))
	bik = *(*int64)(unsafe.Add(a, uint32(a5p)))
	DD = bij - bik
	if uint64(bii) <= uint64(DD) {
		goto auu
	}
	bil = DD
auv:
	if 0 < DD {
		goto auw
	}
	bim = DD
aux:
	if uint64(bik) < uint64(bij) {
		goto auy
	}
	bin = bim
auz:
	*(*int64)(unsafe.Add(a, uint32(g)+2120)) = cDh + bin
	goto po
atT:
	bia = bh8
	goto atU
atV:
	bib = int64(-9223372036854775807 - 1)
	goto atW
atX:
	pV = bia
	goto atY
atZ:
	m.StepsLeft = b - 1
	m.T0[a5q].(func(*base.Module, int32, int32))(m, 19, a5o)
	a = m.M
	b = m.StepsLeft
	clK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(clK) {
		goto b
	}
	goto at0
at1:
	m.StepsLeft = b - 1
	m.T0[a5r].(func(*base.Module, int32, int32))(m, 6, d+1184)
	a = m.M
	b = m.StepsLeft
	clN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(clN) {
		goto b
	}
	goto at2
at3:
	m.StepsLeft = b - 1
	m.T0[a5t].(func(*base.Module, int32, int32))(m, 9, d+1184)
	a = m.M
	b = m.StepsLeft
	clT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(clT) {
		goto b
	}
	goto at4
at6:
	if 127 <= uint32(pv) {
		goto atS
	}
	a5u = pv << 3
	a5v = a5u + (d + 1184)
	Dx = *(*int64)(unsafe.Add(a, uint32(a5v)))
	Dy = *(*int64)(unsafe.Add(a, uint32(Zy)))
	if !(Dx < Dy) {
		*(*int64)(unsafe.Add(a, uint32(a5v))) = Dx - Dy
		goto at7
	}
	aeJ = *(*int64)(unsafe.Add(a, uint32(Zx+a5u)))
	if aeJ == 9223372036854775807 {
		afw = math.Float64frombits(uint64(0x7ff0000000000000))
		goto lT
	}
	if aeJ == int64(-9223372036854775807-1) {
		afw = math.Float64frombits(uint64(0xfff0000000000000))
		goto lT
	}
	afw = base.F64_mul(base.F64_div(base.F64_convert_i64_s(aeJ), float64(1e+09)), float64(1000))
lT:
	clU = *(*int32)(unsafe.Add(a, uint32(pv<<4)+uint32(_consts[167])))
	a5w = *(*int32)(unsafe.Add(a, _consts[74]))
	clV = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[168])))
	if Dy != 9223372036854775807 {
		goto auA
	}
	bkU = math.Float64frombits(uint64(0x7ff0000000000000))
auB:
	*(*float64)(unsafe.Add(a, uint32(d+480))) = bkU
	*(*int32)(unsafe.Add(a, uint32(d+472))) = clV
	if Dx != int64(-9223372036854775807-1) {
		goto auC
	}
	bkV = math.Float64frombits(uint64(0xfff0000000000000))
auD:
	*(*float64)(unsafe.Add(a, uint32(d+464))) = bkV
	*(*float64)(unsafe.Add(a, uint32(d)+456)) = afw
	*(*int32)(unsafe.Add(a, uint32(d)+448)) = clU
	a5x = d + 448
	clW = m.G0
	a5y = 16
	Zz = clW - a5y
	m.G0 = Zz
	*(*int32)(unsafe.Add(a, uint32(Zz)+12)) = a5x
	m.StepsLeft = b - 1
	clX = Fn1052(m, a5w, 8630126, a5x)
	a = m.M
	b = m.StepsLeft
	m.G0 = Zz + a5y
	m.StepsLeft = b - 1
	clY = Fn965(m, a5w)
	a = m.M
	b = m.StepsLeft
	eP = 1
	goto B
auA:
	bkU = base.F64_mul(base.F64_div(base.F64_convert_i64_s(Dy), float64(1e+09)), float64(1000))
	goto auB
auC:
	bkV = base.F64_mul(base.F64_div(base.F64_convert_i64_s(Dx), float64(1e+09)), float64(1000))
	goto auD
aub:
	a5G = zs - 1
	goto auc
aud:
	pX = Dz
	goto aue
auf:
	zu = zs
	goto aug
auh:
	big = DA
	goto aui
auj:
	m.StepsLeft = b - 1
	m.T0[a5J].(func(*base.Module, int32, int32))(m, 20, d+1184)
	a = m.M
	b = m.StepsLeft
	cl3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(cl3) {
		goto b
	}
	goto auk
aum:
	a5L = zv - 1
	goto aun
auo:
	pZ = DB
	goto aup
auq:
	ZB = zv
	goto aur
aus:
	bih = DC
	goto aut
auu:
	bil = bii
	goto auv
auw:
	bim = int64(-9223372036854775807 - 1)
	goto aux
auy:
	bin = bil
	goto auz
pq:
	m.StepsLeft = b - 1
	cmb = Fn985(m, 8636860, 76, 1, a5R)
	a = m.M
	b = m.StepsLeft
	goto fM
pr:
	bio = 0
	DF = bio
	p0 = bio
	goto fI
ps:
	a53 = a5U
	bir = 0
	bis = bip
	goto pC
pu:
	aeM = aeK
	goto pv
pw:
	aeO = aeM
	goto px
py:
	aeQ = aeO
	goto pz
pA:
	DE = aeQ
	goto pB
pE:
	aeV = aeT
	goto pF
pH:
	if 12 <= uint32(zy) {
		goto bd
	}
	cmh = *(*int32)(unsafe.Add(a, uint32(zy<<2)+uint32(_consts[169])))
	a57 = cmh
	goto pI
pJ:
	bkW = base.F64_mul(base.F64_div(base.F64_convert_i64_u(DF), float64(1e+09)), float64(1000))
	goto pK
pL:
	a58 = 8629133
	goto pM
pN:
	if zz != 0 {
		goto auE
	}
auF:
	cmy = 0
	*(*uint8)(unsafe.Add(a, uint32(ib+zz))) = uint8(cmy)
	goto pO
auE:
	base.MemoryCopy(m, ib, ZD, zz)
	goto auF
pR:
	px = 0
	zA = 104
auG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cmF = *(*int32)(unsafe.Add(a, uint32(g)+48))
	ce = cmF + zA
	eQ = ce - 104
	ZF = d + 496
	cmG = m.G0
	cB = cmG - 48
	m.G0 = cB
	ZG = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+32)))
	if ZG == 2 {
		goto auH
	}
	cmI = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+43)))
	if cmI != 0 {
		goto auI
	}
	ZH = 8637602
auJ:
	if ZG == 1 {
		goto auK
	}
	if ZG != 0 {
		goto bc
	}
	cmK = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+42)))
	if cmK != 0 {
		goto auL
	}
	a6b = 8601334
auM:
	cmL = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+41)))
	if cmL != 0 {
		goto auN
	}
	a6c = 8637602
auO:
	cmM = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+40)))
	if cmM != 0 {
		goto auP
	}
	a6d = 8628634
auQ:
	cmN = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	if cmN != 0 {
		goto auR
	}
	a6e = 8637602
auS:
	aeW = *(*int64)(unsafe.Add(a, uint32(eQ)+16))
	if aeW == 9223372036854775807 {
		afy = math.Float64frombits(uint64(0x7ff0000000000000))
		goto lU
	}
	if aeW == int64(-9223372036854775807-1) {
		afy = math.Float64frombits(uint64(0xfff0000000000000))
		goto lU
	}
	afy = base.F64_mul(base.F64_div(base.F64_convert_i64_s(aeW), float64(1e+09)), float64(1000))
lU:
	*(*int32)(unsafe.Add(a, uint32(cB+32))) = a6c
	*(*float64)(unsafe.Add(a, uint32(cB)+24)) = afy
	*(*int32)(unsafe.Add(a, uint32(cB)+20)) = a6e
	*(*int32)(unsafe.Add(a, uint32(cB)+16)) = ZH
	m.StepsLeft = b - 1
	cmO = Fn991(m, ZF, 199, 8451546, cB+16)
	a = m.M
	b = m.StepsLeft
lV:
	m.G0 = cB + 48
	ZI = d + 1072
	base.MemoryFill(m, ZI, int32(0), int32(100))
	cmP = 97
	*(*uint8)(unsafe.Add(a, uint32(d)+1074)) = uint8(cmP)
	cmQ = 12142
	*(*uint16)(unsafe.Add(a, uint32(d)+1072)) = uint16(cmQ)
	cmR = int32(*(*uint8)(unsafe.Add(a, uint32(ce-44))))
	if cmR != 0 {
		goto auT
	}
auU:
	cmV = *(*int32)(unsafe.Add(a, uint32(ce-56)))
	m.StepsLeft = b - 1
	cmW = Fn3717(m, cmV)
	a = m.M
	b = m.StepsLeft
	zB = *(*int32)(unsafe.Add(a, uint32(ce-32)))
	if zB != 0 {
		goto auV
	}
	a6j = 8637602
auW:
	a6k = *(*int32)(unsafe.Add(a, uint32(ce-40)))
	if 9 <= uint32(a6k) {
		goto al
	}
	a6l = *(*int32)(unsafe.Add(a, uint32(ce-36)))
	if 9 <= uint32(a6l) {
		goto al
	}
	biw = 9223372036854775807
	bix = *(*int64)(unsafe.Add(a, uint32(ce-16)))
	DG = *(*int64)(unsafe.Add(a, uint32(ce-24)))
	DH = bix - DG
	if uint64(biw) <= uint64(DH) {
		goto auX
	}
	biy = DH
auY:
	if 0 < DH {
		goto auZ
	}
	biz = DH
au0:
	if uint64(DG) < uint64(bix) {
		goto au1
	}
	DI = biz
au2:
	if DI == 9223372036854775807 {
		afz = math.Float64frombits(uint64(0x7ff0000000000000))
		goto lW
	}
	if DI == int64(-9223372036854775807-1) {
		afz = math.Float64frombits(uint64(0xfff0000000000000))
		goto lW
	}
	afz = base.F64_mul(base.F64_div(base.F64_convert_i64_s(DI), float64(1e+09)), float64(1000))
lW:
	cmY = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if cmY == 0 {
		goto c
	}
	a6m = 2
	cmZ = *(*int32)(unsafe.Add(a, uint32(a6k<<(uint(a6m)%32))+uint32(_consts[170])))
	cm0 = *(*int32)(unsafe.Add(a, uint32(a6l<<(uint(a6m)%32))+uint32(_consts[170])))
	cm1 = *(*int32)(unsafe.Add(a, uint32(ce-8)))
	cm2 = *(*int32)(unsafe.Add(a, uint32(ce-4)))
	biA = 9223372036854775807
	cm3 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	biB = *(*int64)(unsafe.Add(a, uint32(cm3)+80))
	DJ = DG - biB
	if uint64(biA) <= uint64(DJ) {
		goto au3
	}
	biC = DJ
au4:
	if 0 < DJ {
		goto au5
	}
	biD = DJ
au6:
	if uint64(biB) < uint64(DG) {
		goto au7
	}
	DK = biD
au8:
	if DK == 9223372036854775807 {
		afA = math.Float64frombits(uint64(0x7ff0000000000000))
		goto lX
	}
	if DK == int64(-9223372036854775807-1) {
		afA = math.Float64frombits(uint64(0xfff0000000000000))
		goto lX
	}
	afA = base.F64_mul(base.F64_div(base.F64_convert_i64_s(DK), float64(1e+09)), float64(1000))
lX:
	*(*float64)(unsafe.Add(a, uint32(d+312))) = afA
	*(*float64)(unsafe.Add(a, uint32(d+296))) = afz
	*(*int32)(unsafe.Add(a, uint32(d+280))) = cm0
	*(*int32)(unsafe.Add(a, uint32(d+276))) = cmZ
	*(*int32)(unsafe.Add(a, uint32(d+272))) = a6j
	*(*int64)(unsafe.Add(a, uint32(d+288))) = base.I64_extend_i32_u(cm2 - cm1)
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = cmW
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = px
	*(*int32)(unsafe.Add(a, uint32(d+304))) = d + 496
	if zB != 0 {
		goto au9
	}
	a6n = 8468885
ava:
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = a6n
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = d + 1072
	ZJ = d + 1184
	m.StepsLeft = b - 1
	Fn3720(m, ZJ, 8637097, d+256)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zC = Fn1018(m, ZJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ic = Fn1061(m, zC+1)
	a = m.M
	b = m.StepsLeft
	if ic != 0 {
		goto avb
	}
avc:
	a6o = *(*int32)(unsafe.Add(a, uint32(d)+1032))
	cm5 = *(*int32)(unsafe.Add(a, uint32(d)+1036))
	if a6o == cm5 {
		goto avd
	}
	a6p = a6o
ave:
	cm8 = *(*int32)(unsafe.Add(a, uint32(d)+1028))
	*(*int32)(unsafe.Add(a, uint32(cm8+a6p<<2))) = ic
	cm9 = *(*int32)(unsafe.Add(a, uint32(d)+1032))
	*(*int32)(unsafe.Add(a, uint32(d)+1032)) = cm9 + 1
	a6q = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if uint32(a6q) <= uint32(px) {
		goto atQ
	}
	cna = *(*int32)(unsafe.Add(a, uint32(g)+48))
	m.StepsLeft = b - 1
	ZK = Fn3724(m, cna+zA)
	a = m.M
	b = m.StepsLeft
	a6r = *(*int32)(unsafe.Add(a, uint32(d)+1032))
	cnb = *(*int32)(unsafe.Add(a, uint32(d)+1036))
	if a6r == cnb {
		goto avf
	}
	a6s = a6r
avg:
	cne = *(*int32)(unsafe.Add(a, uint32(d)+1028))
	*(*int32)(unsafe.Add(a, uint32(cne+a6s<<2))) = ZK
	cnf = *(*int32)(unsafe.Add(a, uint32(d)+1032))
	a6t = 1
	*(*int32)(unsafe.Add(a, uint32(d)+1032)) = cnf + a6t
	a6u = px + a6t
	ZL = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if uint32(a6u) < uint32(ZL) {
		px = a6u
		zA = zA + 2176
		goto auG
	}
	if ZL == 0 {
		goto pS
	}
	a6v = *(*int32)(unsafe.Add(a, uint32(g)+48))
	zD = 2176
	a6w = ZL*zD - zD
	cng = base.I32_div_u_s(a6w, zD)
	if uint32(zD) <= uint32(a6w) {
		goto avh
	}
	biE = 0
	ZO = a6v
	biR = biE
	ae0 = biE
	goto lQ
avi:
	ZE = 0
	if ib == ZE {
		bt = ZE
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, ib)
	a = m.M
	b = m.StepsLeft
	bt = ZE
	goto n
pP:
	m.StepsLeft = b - 1
	cmA = Fn3725(m, d+1028)
	a = m.M
	b = m.StepsLeft
	if cmA == 0 {
		goto avi
	}
	cmB = *(*int32)(unsafe.Add(a, uint32(d)+1032))
	a6a = cmB
	goto pQ
avh:
	a6x = 1
	a6y = cng + a6x
	biF = 0
	a6z = a6y & 4194302
	id = a6v
	biG = biF
	aeX = biF
avj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	biH = 9223372036854775807
	biI = *(*int64)(unsafe.Add(a, uint32(id+2264)))
	biJ = *(*int64)(unsafe.Add(a, uint32(id+2256)))
	DL = biI - biJ
	if uint64(biH) <= uint64(DL) {
		goto avk
	}
	biK = DL
avl:
	if 0 < DL {
		goto avm
	}
	biL = DL
avn:
	if uint64(biJ) < uint64(biI) {
		goto avo
	}
	DM = biL
avp:
	biM = 9223372036854775807
	biN = *(*int64)(unsafe.Add(a, uint32(id+88)))
	biO = *(*int64)(unsafe.Add(a, uint32(id+80)))
	DN = biN - biO
	if uint64(biM) <= uint64(DN) {
		goto avq
	}
	biP = DN
avr:
	if 0 < DN {
		goto avs
	}
	biQ = DN
avt:
	if uint64(biO) < uint64(biN) {
		goto avu
	}
	DO = biQ
avv:
	if aeX < DO {
		goto avw
	}
	aeY = aeX
avx:
	if aeY < DM {
		goto avy
	}
	DP = aeY
avz:
	aeZ = DM + (biG + DO)
	a6A = id + 4352
	a6B = a6z - 2
	if a6B != 0 {
		a6z = a6B
		id = a6A
		biG = aeZ
		aeX = DP
		goto avj
	}
	goto atP
avA:
	ZN = 0
	if ZK == ZN {
		bt = ZN
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, ZK)
	a = m.M
	b = m.StepsLeft
	bt = ZN
	goto n
avB:
	ZM = 0
	if ic == ZM {
		bt = ZM
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, ic)
	a = m.M
	b = m.StepsLeft
	bt = ZM
	goto n
auH:
	m.StepsLeft = b - 1
	cmH = Fn991(m, ZF, 199, 8527024, 0)
	a = m.M
	b = m.StepsLeft
	goto lV
auI:
	ZH = 8628413
	goto auJ
auK:
	cDi = *(*int64)(unsafe.Add(a, uint32(eQ)+16))
	*(*int64)(unsafe.Add(a, uint32(cB)+8)) = cDi
	*(*int32)(unsafe.Add(a, uint32(cB))) = ZH
	m.StepsLeft = b - 1
	cmJ = Fn991(m, ZF, 199, 8605481, cB)
	a = m.M
	b = m.StepsLeft
	goto lV
auL:
	a6b = 8606346
	goto auM
auN:
	a6c = a6b
	goto auO
auP:
	a6d = 8628765
	goto auQ
auR:
	a6e = a6d
	goto auS
auT:
	biv = *(*int64)(unsafe.Add(a, uint32(ce-52)))
	bkY = float64(9.5367431640625e-07)
	*(*float64)(unsafe.Add(a, uint32(d)+328)) = base.F64_mul(base.F64_convert_i64_u(int64(uint64(biv)>>32)), bkY)
	*(*float64)(unsafe.Add(a, uint32(d)+320)) = base.F64_mul(base.F64_convert_i32_u(base.I32_wrap_i64(biv)), bkY)
	cmS = m.G0
	dj = cmS - 32
	m.G0 = dj
	a6f = d + 320
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = a6f
	*(*int32)(unsafe.Add(a, uint32(dj)+28)) = 100
	*(*int32)(unsafe.Add(a, uint32(dj)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(dj)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(dj)+24)) = ZI
	m.StepsLeft = b - 1
	cmT = Fn10906(m, dj+16, 8631316, a6f)
	a = m.M
	b = m.StepsLeft
	a6g = 99
	a6h = *(*int32)(unsafe.Add(a, uint32(dj)+20))
	if uint32(a6g) <= uint32(a6h) {
		goto avC
	}
	a6i = a6h
avD:
	cmU = 0
	*(*uint8)(unsafe.Add(a, uint32(ZI+a6i))) = uint8(cmU)
	m.G0 = dj + 32
	goto auU
avC:
	a6i = a6g
	goto avD
auV:
	if 12 <= uint32(zB) {
		goto bd
	}
	cmX = *(*int32)(unsafe.Add(a, uint32(zB<<2)+uint32(_consts[169])))
	a6j = cmX
	goto auW
auX:
	biy = biw
	goto auY
auZ:
	biz = int64(-9223372036854775807 - 1)
	goto au0
au1:
	DI = biy
	goto au2
au3:
	biC = biA
	goto au4
au5:
	biD = int64(-9223372036854775807 - 1)
	goto au6
au7:
	DK = biC
	goto au8
au9:
	a6n = 8629126
	goto ava
avb:
	if zC != 0 {
		goto avE
	}
avF:
	cm4 = 0
	*(*uint8)(unsafe.Add(a, uint32(ic+zC))) = uint8(cm4)
	goto avc
avE:
	base.MemoryCopy(m, ic, ZJ, zC)
	goto avF
avd:
	m.StepsLeft = b - 1
	cm6 = Fn3725(m, d+1028)
	a = m.M
	b = m.StepsLeft
	if cm6 == 0 {
		goto avB
	}
	cm7 = *(*int32)(unsafe.Add(a, uint32(d)+1032))
	a6p = cm7
	goto ave
avf:
	m.StepsLeft = b - 1
	cnc = Fn3725(m, d+1028)
	a = m.M
	b = m.StepsLeft
	if cnc == 0 {
		goto avA
	}
	cnd = *(*int32)(unsafe.Add(a, uint32(d)+1032))
	a6s = cnd
	goto avg
avk:
	biK = biH
	goto avl
avm:
	biL = int64(-9223372036854775807 - 1)
	goto avn
avo:
	DM = biK
	goto avp
avq:
	biP = biM
	goto avr
avs:
	biQ = int64(-9223372036854775807 - 1)
	goto avt
avu:
	DO = biP
	goto avv
avw:
	aeY = DO
	goto avx
avy:
	DP = DM
	goto avz
atH:
	biV = biS
	goto atI
atJ:
	biW = int64(-9223372036854775807 - 1)
	goto atK
atL:
	DR = biV
	goto atM
atN:
	biX = DR
	goto atO
pT:
	*(*int64)(unsafe.Add(a, uint32(g)+2232)) = iq
	goto pU
pV:
	bkZ = base.F64_mul(base.F64_div(base.F64_convert_i64_u(iq), float64(1e+09)), float64(1000))
	goto pW
pX:
	if zE != 0 {
		goto avG
	}
avH:
	cnh = 0
	*(*uint8)(unsafe.Add(a, uint32(ie+zE))) = uint8(cnh)
	goto pY
avG:
	base.MemoryCopy(m, ie, ZP, zE)
	goto avH
p1:
	m.StepsLeft = b - 1
	cno = Fn3725(m, d+1028)
	a = m.M
	b = m.StepsLeft
	if cno != 0 {
		goto avI
	}
	ZS = 0
	if ZQ == ZS {
		bt = ZS
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, ZQ)
	a = m.M
	b = m.StepsLeft
	bt = ZS
	goto n
avJ:
	ZR = 0
	if ie == ZR {
		bt = ZR
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, ie)
	a = m.M
	b = m.StepsLeft
	bt = ZR
	goto n
pZ:
	m.StepsLeft = b - 1
	cnj = Fn3725(m, d+1028)
	a = m.M
	b = m.StepsLeft
	if cnj == 0 {
		goto avJ
	}
	cnk = *(*int32)(unsafe.Add(a, uint32(d)+1032))
	a6D = cnk
	goto p0
avI:
	cnp = *(*int32)(unsafe.Add(a, uint32(d)+1032))
	a6F = cnp
	goto p2
p3:
	zF = ZT
avK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6H = *(*int32)(unsafe.Add(a, uint32(zF)))
	*(*int32)(unsafe.Add(a, uint32(zF))) = 0
	if a6H != 0 {
		goto avL
	}
avM:
	a6I = zF + 4
	if uint32(a6I) < uint32(ZT+a6G<<2) {
		zF = a6I
		goto avK
	}
	cnt = *(*int32)(unsafe.Add(a, uint32(d)+1028))
	ZU = cnt
	goto p4
avL:
	m.StepsLeft = b - 1
	Fn1062(m, a6H)
	a = m.M
	b = m.StepsLeft
	goto avM
p5:
	m.StepsLeft = b - 1
	Fn1062(m, ZU)
	a = m.M
	b = m.StepsLeft
	goto p6
p7:
	m.StepsLeft = b - 1
	a6J = Fn926(m, 8543727)
	a = m.M
	b = m.StepsLeft
	if a6J != 0 {
		goto avN
	}
avO:
	m.StepsLeft = b - 1
	cnv = Fn914(m, 25349928, d+1184)
	a = m.M
	b = m.StepsLeft
avP:
	bi0 = *(*int64)(unsafe.Add(a, _consts[171]))
	*(*int64)(unsafe.Add(a, _consts[15])) = bi0
	ae1 = bi0
	goto p8
avN:
	cnu = int32(*(*uint8)(unsafe.Add(a, uint32(a6J))))
	if cnu != 0 {
		goto avP
	}
	goto avO
p9:
	bi3 = bi1
	goto qa
qb:
	bi4 = int64(-9223372036854775807 - 1)
	goto qc
qd:
	DT = bi3
	goto qe
qf:
	m.StepsLeft = b - 1
	Fn3727(m, g)
	a = m.M
	b = m.StepsLeft
	cnH = *(*int32)(unsafe.Add(a, uint32(g)))
	ZV = cnH
	goto qg
qh:
	m.StepsLeft = b - 1
	Fn3690(m, ZV+4992)
	a = m.M
	b = m.StepsLeft
	goto qi
qj:
	a6U = a6N
	a6V = ZW
	goto ql
qn:
	m.StepsLeft = b - 1
	m.T0[a7a].(func(*base.Module, int32, int32))(m, 12, d+1184)
	a = m.M
	b = m.StepsLeft
	cog = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 2 < uint32(cog) {
		goto b
	}
	coh = *(*int32)(unsafe.Add(a, uint32(U)+80))
	Z0 = coh
	goto qo
qp:
	bi9 = bi7
	goto qq
qr:
	m.StepsLeft = b - 1
	m.T0[Z0].(func(*base.Module, int32, int32))(m, 13, d+1184)
	a = m.M
	b = m.StepsLeft
	coj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(coj) {
		goto b
	}
	goto qs
qt:
	bk0 = base.F64_mul(base.F64_div(base.F64_convert_i64_u(DU), float64(1e+09)), float64(1000))
	goto qu
qv:
	m.StepsLeft = b - 1
	m.T0[a7c].(func(*base.Module, int32, int32))(m, 14, d+1184)
	a = m.M
	b = m.StepsLeft
	con = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 2 < uint32(con) {
		goto b
	}
	coo = *(*int32)(unsafe.Add(a, uint32(U)+80))
	pz = coo
	goto qw
qx:
	pA = 0
	goto bk
bm:
	if zI == 0 {
		goto lY
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1184)) = zI
	coD = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(coD)
	a7i = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if a7i == 0 {
		goto lY
	}
	m.StepsLeft = b - 1
	m.T0[a7i].(func(*base.Module, int32, int32))(m, 26, d+1184)
	a = m.M
	b = m.StepsLeft
	coE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(coE) {
		goto b
	}
lY:
	a7j = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if a7j == 0 {
		goto c
	}
	coF = *(*int32)(unsafe.Add(a, uint32(g)+48))
	Z4 = coF + a7j*2176 - 2104
	coG = *(*int32)(unsafe.Add(a, uint32(Z4)))
	a7k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(a7k)
	*(*uint8)(unsafe.Add(a, uint32(d)+1184)) = uint8(base.B2i32(coG != a7k))
	a7l = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if a7l != 0 {
		goto avQ
	}
avR:
	a7m = *(*int32)(unsafe.Add(a, uint32(Z4)))
	if a7m == 0 {
		goto lZ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1184)) = a7m
	coI = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(coI)
	a7n = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if a7n == 0 {
		goto lZ
	}
	m.StepsLeft = b - 1
	m.T0[a7n].(func(*base.Module, int32, int32))(m, 24, d+1184)
	a = m.M
	b = m.StepsLeft
	coJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(coJ) {
		goto b
	}
lZ:
	a7o = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if a7o == 0 {
		goto avS
	}
	a7p = *(*int32)(unsafe.Add(a, uint32(g)+48))
	zJ = 2176
	a7q = a7o*zJ - zJ
	coK = base.I32_div_u_s(a7q, zJ)
	if uint32(a7q) < uint32(zJ) {
		goto avT
	}
	a7r = 1
	a7s = coK + a7r
	bjc = 0
	a7t = a7s & 4194302
	ih = a7p
	bjd = bjc
	ae2 = bjc
avU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bje = 9223372036854775807
	bjf = *(*int64)(unsafe.Add(a, uint32(ih+2264)))
	bjg = *(*int64)(unsafe.Add(a, uint32(ih+2256)))
	DV = bjf - bjg
	if uint64(bje) <= uint64(DV) {
		goto avV
	}
	bjh = DV
avW:
	if 0 < DV {
		goto avX
	}
	bji = DV
avY:
	if uint64(bjg) < uint64(bjf) {
		goto avZ
	}
	DW = bji
av0:
	bjj = 9223372036854775807
	bjk = *(*int64)(unsafe.Add(a, uint32(ih+88)))
	bjl = *(*int64)(unsafe.Add(a, uint32(ih+80)))
	DX = bjk - bjl
	if uint64(bjj) <= uint64(DX) {
		goto av1
	}
	bjm = DX
av2:
	if 0 < DX {
		goto av3
	}
	bjn = DX
av4:
	if uint64(bjl) < uint64(bjk) {
		goto av5
	}
	DY = bjn
av6:
	if ae2 < DY {
		goto av7
	}
	ae3 = ae2
av8:
	if ae3 < DW {
		goto av9
	}
	DZ = ae3
awa:
	ae4 = DW + (bjd + DY)
	a7u = ih + 4352
	a7v = a7t - 2
	if a7v != 0 {
		a7t = a7v
		ih = a7u
		bjd = ae4
		ae2 = DZ
		goto avU
	}
	if a7s&a7r == 0 {
		ir = ae4
		p2 = DZ
		goto l0
	}
	Z5 = a7u
	bjo = ae4
	ae5 = DZ
awb:
	bjp = 9223372036854775807
	bjq = *(*int64)(unsafe.Add(a, uint32(Z5)+88))
	bjr = *(*int64)(unsafe.Add(a, uint32(Z5)+80))
	D0 = bjq - bjr
	if uint64(bjp) <= uint64(D0) {
		goto awc
	}
	bjs = D0
awd:
	if 0 < D0 {
		goto awe
	}
	bjt = D0
awf:
	if uint64(bjr) < uint64(bjq) {
		goto awg
	}
	D1 = bjt
awh:
	if ae5 < D1 {
		goto awi
	}
	bju = ae5
awj:
	ir = bjo + D1
	p2 = bju
l0:
	cDG = *(*int64)(unsafe.Add(a, uint32(g)+2232))
	if cDG < p2 {
		goto awk
	}
awl:
	*(*int64)(unsafe.Add(a, uint32(d)+1184)) = ir
	coL = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(coL)
	a7w = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if a7w == 0 {
		goto l1
	}
	a7x = d + 1184
	m.StepsLeft = b - 1
	m.T0[a7w].(func(*base.Module, int32, int32))(m, 5, a7x)
	a = m.M
	b = m.StepsLeft
	coM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(coM) {
		goto b
	}
	a7y = *(*int32)(unsafe.Add(a, uint32(U)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+1184)) = p2
	coN = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(coN)
	if a7y == 0 {
		goto l1
	}
	m.StepsLeft = b - 1
	m.T0[a7y].(func(*base.Module, int32, int32))(m, 11, a7x)
	a = m.M
	b = m.StepsLeft
	coO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(coO) {
		goto b
	}
l1:
	m.StepsLeft = b - 1
	cFO = Fn3722(m, g, 50000000)
	a = m.M
	b = m.StepsLeft
	coP = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(coP)
	*(*int32)(unsafe.Add(a, uint32(d)+1184)) = base.I32_trunc_sat_f64_u(base.F64_mul(cFO, float64(100)))
	a7z = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if a7z != 0 {
		goto awm
	}
awn:
	coR = *(*int32)(unsafe.Add(a, uint32(U)+64))
	if coR != 0 {
		goto a8
	}
	bjv = *(*int64)(unsafe.Add(a, uint32(g)+2296))
	if bjv == 0 {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(d)+1184)) = bjv
	coS = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(coS)
	a7A = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if a7A != 0 {
		goto awo
	}
awp:
	coU = *(*int32)(unsafe.Add(a, uint32(Z3)))
	if coU != 0 {
		goto a8
	}
	coV = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+1184)) = coV
	coW = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(coW)
	a7B = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if a7B == 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	m.T0[a7B].(func(*base.Module, int32, int32))(m, 37, d+1184)
	a = m.M
	b = m.StepsLeft
	coX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(coX) {
		goto b
	}
a8:
	coY = *(*int32)(unsafe.Add(a, uint32(Z4)))
	if coY != 0 {
		goto a9
	}
	coZ = *(*int32)(unsafe.Add(a, uint32(g)+2184))
	if coZ == 0 {
		goto a9
	}
	co0 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(U)+4020)), base.Ui32(int32(1))))
	a7C = *(*int32)(unsafe.Add(a, uint32(U)+944))
	if a7C == 0 {
		goto awq
	}
	a7D = *(*int32)(unsafe.Add(a, uint32(U)+940))
	a7E = 1
	a7F = (a7C - a7E) & 1073741823
	a7G = a7F + a7E
	a7H = 3
	a7I = a7G & a7H
	a7J = 0
	if uint32(a7H) <= uint32(a7F) {
		goto awr
	}
	a7R = a7J
	a7S = a7D
aws:
	aaa = a7R
	aab = a7S
	a7T = a7I
awt:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7U = *(*int32)(unsafe.Add(a, uint32(aab)))
	co9 = int32(*(*uint8)(unsafe.Add(a, uint32(a7U)+2319)))
	if co9 == 1 {
		goto awu
	}
	aac = aaa
awv:
	a7V = a7T - 1
	if a7V != 0 {
		aaa = aac
		aab = aab + 4
		a7T = a7V
		goto awt
	}
	zL = aac
l2:
	a7W = 1
	cpb = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(U)+4020)), base.Ui32(a7W)))
	cpc = *(*int32)(unsafe.Add(a, uint32(g)+2184))
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(a7W)
	*(*int32)(unsafe.Add(a, uint32(d)+1184)) = base.I32_trunc_sat_f64_u(base.F64_div(base.F64_mul(base.F64_convert_i32_u(zL), float64(100)), base.F64_convert_i32_u(cpc)))
	a7X = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if a7X != 0 {
		goto aww
	}
awx:
	cpe = *(*int32)(unsafe.Add(a, uint32(U)+64))
	if cpe != 0 {
		goto a9
	}
	cpf = *(*int32)(unsafe.Add(a, uint32(g)+2184))
	cpg = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(cpg)
	bjw = 1000000
	if ir <= bjw {
		goto awy
	}
	bjx = ir
awz:
	if ir != 9223372036854775807 {
		goto awA
	}
	bk1 = math.Float64frombits(uint64(0x7ff0000000000000))
awB:
	*(*int32)(unsafe.Add(a, uint32(d)+1184)) = base.I32_trunc_sat_f64_u(base.F64_div(base.F64_mul(base.F64_convert_i32_u(cpf-zL), float64(9.5367431640625e-07)), bk1))
	a7Y = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if a7Y == 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	m.T0[a7Y].(func(*base.Module, int32, int32))(m, 38, d+1184)
	a = m.M
	b = m.StepsLeft
	cph = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(cph) {
		goto b
	}
a9:
	aad = *(*int32)(unsafe.Add(a, uint32(g)))
	cpi = *(*int32)(unsafe.Add(a, uint32(aad)+uint32(_consts[90])))
	cpj = *(*int32)(unsafe.Add(a, uint32(aad)+uint32(_consts[172])))
	a7Z = *(*int32)(unsafe.Add(a, uint32(aad)+uint32(_consts[91])))
	cpk = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(cpk)
	aae = cpi + (a7Z + cpj)
	*(*int32)(unsafe.Add(a, uint32(d)+1184)) = aae
	a70 = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if a70 != 0 {
		goto awC
	}
awD:
	if uint32(aae) < 2097152 {
		goto l3
	}
	cpm = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(cpm)
	afD = float64(100)
	bk2 = base.F64_div(base.F64_mul(base.F64_convert_i32_u(a7Z), afD), base.F64_convert_i32_u(aae))
	if base.F64_gt(bk2, afD) != 0 {
		goto awE
	}
	bk3 = bk2
awF:
	*(*int32)(unsafe.Add(a, uint32(d)+1184)) = base.I32_trunc_sat_f64_u(bk3)
	a71 = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if a71 == 0 {
		goto l3
	}
	m.StepsLeft = b - 1
	m.T0[a71].(func(*base.Module, int32, int32))(m, 40, d+1184)
	a = m.M
	b = m.StepsLeft
	cpn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(cpn) {
		goto b
	}
l3:
	a72 = 0
	a73 = *(*int32)(unsafe.Add(a, uint32(g)))
	cpo = int32(*(*uint8)(unsafe.Add(a, uint32(a73)+uint32(_consts[92]))))
	if cpo != 1 {
		pB = a72
		goto ba
	}
	a74 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if a74 == 0 {
		pB = a72
		goto ba
	}
	cDH = *(*int64)(unsafe.Add(a, uint32(g)+1392))
	cDI = *(*int64)(unsafe.Add(a, uint32(g)+1544))
	aaf = 2176
	aag = a74*aaf - aaf
	cpp = base.I32_div_u_s(aag, aaf)
	zM = cpp + 1
	aah = zM & 7
	bjy = 0
	zN = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if 15232 <= uint32(aag) {
		goto awG
	}
	a78 = zN
	bjA = bjy
awH:
	aai = a78 + 1328
	a79 = aah * 2176
	bjB = bjA
awI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cDR = *(*int64)(unsafe.Add(a, uint32(aai)))
	bjC = cDR + bjB
	a8a = 2176
	a8b = a79 - a8a
	if a8b != 0 {
		aai = aai + a8a
		a79 = a8b
		bjB = bjC
		goto awI
	}
	D2 = bjC
awJ:
	ae7 = cDH + cDI
	bjD = 0
	if 15232 <= uint32(aag) {
		goto awK
	}
	a8f = zN
	bjF = bjD
awL:
	a8g = aah * 2176
	aaj = a8f + 1344
	bjG = bjF
awM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD0 = *(*int64)(unsafe.Add(a, uint32(aaj)))
	bjH = cD0 + bjG
	a8h = 2176
	a8i = a8g - a8h
	if a8i != 0 {
		a8g = a8i
		aaj = aaj + a8h
		bjG = bjH
		goto awM
	}
	bjI = bjH
awN:
	bjJ = 0
	if base.B2i32(ae7 == bjJ)|base.B2i32(D2 == bjJ) != 0 {
		pB = 0
		goto ba
	}
	cD1 = int64(*(*uint32)(unsafe.Add(a, uint32(a73)+2612)))
	cpq = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(cpq)
	*(*int32)(unsafe.Add(a, uint32(d)+1184)) = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i64_s(D2), base.F64_convert_i64_s(ae7)), float64(100)))
	a8j = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if a8j != 0 {
		goto awO
	}
	aak = 0
awP:
	cpt = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(cpt)
	afE = float64(100)
	afF = base.F64_mul(base.F64_div(base.F64_convert_i64_s(D2+bjI), base.F64_convert_i64_s(ae7*cD1)), afE)
	if base.F64_gt(afF, afE) != 0 {
		goto awQ
	}
	bk4 = afF
awR:
	if base.F64_lt(afF, float64(0)) != 0 {
		goto awS
	}
	bk5 = bk4
awT:
	*(*int32)(unsafe.Add(a, uint32(d)+1184)) = base.I32_trunc_sat_f64_u(bk5)
	if aak != 0 {
		goto awU
	}
awV:
	cpv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+2152))))
	*(*int32)(unsafe.Add(a, uint32(d)+1184)) = cpv
	aal = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(aal)
	a8k = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if a8k == 0 {
		pB = aal
		goto ba
	}
	m.StepsLeft = b - 1
	m.T0[a8k].(func(*base.Module, int32, int32))(m, 44, d+1184)
	a = m.M
	b = m.StepsLeft
	cpw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(cpw) {
		goto b
	}
	pB = aal
ba:
	*(*uint8)(unsafe.Add(a, uint32(d)+1184)) = uint8(pB)
	a8l = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+1192)) = uint8(a8l)
	a8m = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if a8m == a8l {
		goto aw
	}
	m.StepsLeft = b - 1
	m.T0[a8m].(func(*base.Module, int32, int32))(m, 41, d+1184)
	a = m.M
	b = m.StepsLeft
	cpx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(cpx) {
		goto b
	}
	goto aw
bl:
	coC = *(*int32)(unsafe.Add(a, uint32(g)+44))
	zI = coC
	Z3 = g + 44
	goto bm
qy:
	coB = *(*int32)(unsafe.Add(a, uint32(Z2)))
	zI = coB
	Z3 = Z2
	goto bm
avQ:
	m.StepsLeft = b - 1
	m.T0[a7l].(func(*base.Module, int32, int32))(m, 23, d+1184)
	a = m.M
	b = m.StepsLeft
	coH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(coH) {
		goto b
	}
	goto avR
avS:
	bja = 0
	ir = bja
	p2 = bja
	goto l0
avT:
	bjb = 0
	Z5 = a7p
	bjo = bjb
	ae5 = bjb
	goto awb
avV:
	bjh = bje
	goto avW
avX:
	bji = int64(-9223372036854775807 - 1)
	goto avY
avZ:
	DW = bjh
	goto av0
av1:
	bjm = bjj
	goto av2
av3:
	bjn = int64(-9223372036854775807 - 1)
	goto av4
av5:
	DY = bjm
	goto av6
av7:
	ae3 = DY
	goto av8
av9:
	DZ = DW
	goto awa
awc:
	bjs = bjp
	goto awd
awe:
	bjt = int64(-9223372036854775807 - 1)
	goto awf
awg:
	D1 = bjs
	goto awh
awi:
	bju = D1
	goto awj
awk:
	*(*int64)(unsafe.Add(a, uint32(g)+2232)) = p2
	goto awl
awm:
	m.StepsLeft = b - 1
	m.T0[a7z].(func(*base.Module, int32, int32))(m, 22, d+1184)
	a = m.M
	b = m.StepsLeft
	coQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(coQ) {
		goto b
	}
	goto awn
awo:
	m.StepsLeft = b - 1
	m.T0[a7A].(func(*base.Module, int32, int32))(m, 35, d+1184)
	a = m.M
	b = m.StepsLeft
	coT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(coT) {
		goto b
	}
	goto awp
awq:
	zL = 0
	goto l2
awr:
	Z6 = a7J
	ii = a7D
	a7K = a7G & 2147483644
awW:
	q++
	if q&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7L = *(*int32)(unsafe.Add(a, uint32(ii)))
	co1 = int32(*(*uint8)(unsafe.Add(a, uint32(a7L)+2319)))
	if co1 == 1 {
		goto awX
	}
	Z7 = Z6
awY:
	a7M = *(*int32)(unsafe.Add(a, uint32(ii+4)))
	co3 = int32(*(*uint8)(unsafe.Add(a, uint32(a7M)+2319)))
	if co3 == 1 {
		goto awZ
	}
	Z8 = Z7
aw0:
	a7N = *(*int32)(unsafe.Add(a, uint32(ii+8)))
	co5 = int32(*(*uint8)(unsafe.Add(a, uint32(a7N)+2319)))
	if co5 == 1 {
		goto aw1
	}
	Z9 = Z8
aw2:
	a7O = *(*int32)(unsafe.Add(a, uint32(ii+12)))
	co7 = int32(*(*uint8)(unsafe.Add(a, uint32(a7O)+2319)))
	if co7 == 1 {
		goto aw3
	}
	zK = Z9
aw4:
	a7P = ii + 16
	a7Q = a7K - 4
	if a7Q != 0 {
		Z6 = zK
		ii = a7P
		a7K = a7Q
		goto awW
	}
	if a7I == 0 {
		zL = zK
		goto l2
	}
	a7R = zK
	a7S = a7P
	goto aws
awX:
	co2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7L)+28))))
	Z7 = co2 + Z6
	goto awY
awZ:
	co4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7M)+28))))
	Z8 = co4 + Z7
	goto aw0
aw1:
	co6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7N)+28))))
	Z9 = co6 + Z8
	goto aw2
aw3:
	co8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7O)+28))))
	zK = co8 + Z9
	goto aw4
awu:
	cpa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7U)+28))))
	aac = cpa + aaa
	goto awv
aww:
	m.StepsLeft = b - 1
	m.T0[a7X].(func(*base.Module, int32, int32))(m, 33, d+1184)
	a = m.M
	b = m.StepsLeft
	cpd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(cpd) {
		goto b
	}
	goto awx
awy:
	bjx = bjw
	goto awz
awA:
	bk1 = base.F64_div(base.F64_convert_i64_u(bjx), float64(1e+09))
	goto awB
awC:
	m.StepsLeft = b - 1
	m.T0[a70].(func(*base.Module, int32, int32))(m, 39, d+1184)
	a = m.M
	b = m.StepsLeft
	cpl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(cpl) {
		goto b
	}
	goto awD
awE:
	bk3 = afD
	goto awF
awG:
	cC = zN
	a75 = zM & 4194296
	bjz = bjy
aw5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cDJ = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[173])))
	cDK = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[174])))
	cDL = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[175])))
	cDM = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[176])))
	cDN = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[177])))
	cDO = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[178])))
	cDP = *(*int64)(unsafe.Add(a, uint32(cC+3504)))
	cDQ = *(*int64)(unsafe.Add(a, uint32(cC+1328)))
	ae6 = cDJ + (cDK + (cDL + (cDM + (cDN + (cDO + (cDP + (cDQ + bjz)))))))
	a76 = cC + 17408
	a77 = a75 - 8
	if a77 != 0 {
		cC = a76
		a75 = a77
		bjz = ae6
		goto aw5
	}
	if aah == 0 {
		D2 = ae6
		goto awJ
	}
	a78 = a76
	bjA = ae6
	goto awH
awK:
	a8c = zM & 4194296
	cD = zN
	bjE = bjD
aw6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cDS = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[179])))
	cDT = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[180])))
	cDU = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[181])))
	cDV = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[182])))
	cDW = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[183])))
	cDX = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[184])))
	cDY = *(*int64)(unsafe.Add(a, uint32(cD+3520)))
	cDZ = *(*int64)(unsafe.Add(a, uint32(cD+1344)))
	ae8 = cDS + (cDT + (cDU + (cDV + (cDW + (cDX + (cDY + (cDZ + bjE)))))))
	a8d = cD + 17408
	a8e = a8c - 8
	if a8e != 0 {
		a8c = a8e
		cD = a8d
		bjE = ae8
		goto aw6
	}
	if zM&7 == 0 {
		bjI = ae8
		goto awN
	}
	a8f = a8d
	bjF = ae8
	goto awL
awO:
	m.StepsLeft = b - 1
	m.T0[a8j].(func(*base.Module, int32, int32))(m, 42, d+1184)
	a = m.M
	b = m.StepsLeft
	cpr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 2 < uint32(cpr) {
		goto b
	}
	cps = *(*int32)(unsafe.Add(a, uint32(U)+80))
	aak = cps
	goto awP
awQ:
	bk4 = afE
	goto awR
awS:
	bk5 = float64(0)
	goto awT
awU:
	m.StepsLeft = b - 1
	m.T0[aak].(func(*base.Module, int32, int32))(m, 43, d+1184)
	a = m.M
	b = m.StepsLeft
	cpu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1192)))
	if 3 <= uint32(cpu) {
		goto b
	}
	goto awV
as1:
	bjN = bjK
	goto as2
as3:
	bjO = int64(-9223372036854775807 - 1)
	goto as4
as5:
	bjP = bjN
	goto as6
as7:
	m.StepsLeft = b - 1
	Fn3690(m, a8q+4992)
	a = m.M
	b = m.StepsLeft
	goto as8
as9:
	bjT = bjQ
	goto ata
atb:
	bjU = int64(-9223372036854775807 - 1)
	goto atc
atd:
	ae9 = bjT
	goto ate
atf:
	m.StepsLeft = b - 1
	Fn5443(m, d+496)
	a = m.M
	b = m.StepsLeft
	a8t = *(*int32)(unsafe.Add(a, uint32(d)+504))
	if a8t == 0 {
		goto A
	}
	cpM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+508)))
	if cpM&1 == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn6684(m, a8t)
	a = m.M
	b = m.StepsLeft
	goto A
atg:
	cFt = *(*int64)(unsafe.Add(a, _consts[185]))
	bj3 = cFt
	goto ath
ati:
	bj7 = bj6
	goto atj
atk:
	bj8 = int64(-9223372036854775807 - 1)
	goto atl
atm:
	D6 = bj7
	goto atn
ato:
	a8w = *(*int32)(unsafe.Add(a, uint32(pC)+108))
	a8x = 1
	a8y = (a8v - a8x) & 1073741823
	a8z = a8y + a8x
	a8A = 7
	a8B = a8z & a8A
	if uint32(a8A) <= uint32(a8y) {
		goto aw7
	}
	a8H = a8w
	a8I = zP
aw8:
	aao = a8H
	a8J = a8B
	a8K = a8I
aw9:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cqa = *(*int32)(unsafe.Add(a, uint32(aao)))
	cqb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cqa)+48))))
	a8L = cqb + a8K
	a8M = a8J - 1
	if a8M != 0 {
		aao = aao + 4
		a8J = a8M
		a8K = a8L
		goto aw9
	}
	a8N = a8L
axa:
	a8O = int32(uint32(a8N) >> 10)
	goto atp
aw7:
	cE = a8w
	a8C = zP
	a8D = a8z & 2147483640
axb:
	q++
	if q&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cpT = *(*int32)(unsafe.Add(a, uint32(cE)))
	cpU = 48
	cpV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cpT)+48))))
	cpW = *(*int32)(unsafe.Add(a, uint32(cE+4)))
	cpX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cpW)+48))))
	a8E = 8
	cpY = *(*int32)(unsafe.Add(a, uint32(cE+a8E)))
	cpZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cpY)+48))))
	cp0 = *(*int32)(unsafe.Add(a, uint32(cE+12)))
	cp1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cp0)+48))))
	cp2 = *(*int32)(unsafe.Add(a, uint32(cE+16)))
	cp3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cp2)+48))))
	cp4 = *(*int32)(unsafe.Add(a, uint32(cE+20)))
	cp5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cp4)+48))))
	cp6 = *(*int32)(unsafe.Add(a, uint32(cE+24)))
	cp7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cp6)+48))))
	cp8 = *(*int32)(unsafe.Add(a, uint32(cE+28)))
	cp9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cp8)+48))))
	aan = cp9 + (cp7 + (cp5 + (cp3 + (cp1 + (cpZ + (cpX + (a8C + cpV)))))))
	a8F = cE + 32
	a8G = a8D - a8E
	if a8G != 0 {
		cE = a8F
		a8C = aan
		a8D = a8G
		goto axb
	}
	if a8B == 0 {
		a8N = aan
		goto axa
	}
	a8H = a8F
	a8I = aan
	goto aw8
atq:
	a8Q = 82
	goto atr
ats:
	a8R = 78
	goto att
atu:
	a8S = 83
	goto atv
atw:
	a8T = 70
	goto atx
axc:
	afa = *(*int64)(unsafe.Add(a, uint32(t-2160)))
	if afa == 9223372036854775807 {
		afH = math.Float64frombits(uint64(0x7ff0000000000000))
		goto l4
	}
	if afa == int64(-9223372036854775807-1) {
		afH = math.Float64frombits(uint64(0xfff0000000000000))
		goto l4
	}
	afH = base.F64_mul(base.F64_div(base.F64_convert_i64_s(afa), float64(1e+09)), float64(1000))
l4:
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = afH
	m.StepsLeft = b - 1
	Fn3691(m, ij, 8498583, d+16)
	a = m.M
	b = m.StepsLeft
	goto atA
aty:
	cqn = int32(*(*uint8)(unsafe.Add(a, uint32(t-2144))))
	if cqn == 0 {
		goto axc
	}
	goto atz
atB:
	a8W = *(*int32)(unsafe.Add(a, uint32(d)+504))
	if a8W == 0 {
		goto A
	}
	cqq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+508)))
	if cqq&1 == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn6684(m, a8W)
	a = m.M
	b = m.StepsLeft
	goto A
atC:
	dl = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+2128)), uint32(dl))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+2132)), uint32(dl))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+2136)), uint32(dl))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+2140)), uint32(dl))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+2144)), uint32(dl))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+2148)), uint32(dl))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+2152)), uint32(dl))
	a83 = 1008
	base.MemoryFill(m, g+72, dl, a83)
	base.MemoryFill(m, g+1112, dl, a83)
	goto atD
atE:
	cFv = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[9])))
	bj9 = 9223372036854775807
	cqC = *(*int32)(unsafe.Add(a, uint32(T)+192))
	a85 = cqC + a84*2176
	bka = *(*int64)(unsafe.Add(a, uint32(a85-2088)))
	bkb = *(*int64)(unsafe.Add(a, uint32(a85-2096)))
	D7 = bka - bkb
	if uint64(bj9) <= uint64(D7) {
		goto axd
	}
	bkc = D7
axe:
	if 0 < D7 {
		goto axf
	}
	bkd = D7
axg:
	if uint64(bkb) < uint64(bka) {
		goto axh
	}
	bke = bkd
axi:
	*(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[9]))) = cFv + bke
	goto atF
axd:
	bkc = bj9
	goto axe
axf:
	bkd = int64(-9223372036854775807 - 1)
	goto axg
axh:
	bke = bkc
	goto axi
atG:
	cqE = *(*int32)(unsafe.Add(a, uint32(T)+3260))
	if cqE == 0 {
		goto axj
	}
axk:
	m.StepsLeft = b - 1
	Fn3510(m, T, 1, zo)
	a = m.M
	b = m.StepsLeft
	m.G0 = zp + 176
	goto od
axj:
	cqF = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+2836)) = uint8(cqF)
	goto axk
oe:
	cqG = *(*int32)(unsafe.Add(a, _consts[2]))
	if cqG == 0 {
		goto s
	}
	cqH = *(*int32)(unsafe.Add(a, _consts[3]))
	if cqH == 0 {
		goto s
	}
	cqI = *(*int32)(unsafe.Add(a, _consts[4]))
	if cqI == 0 {
		goto s
	}
	a86 = *(*int32)(unsafe.Add(a, _consts[5]))
	if a86 == 0 {
		goto s
	}
	cqJ = *(*int32)(unsafe.Add(a, _consts[6]))
	cqK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cqJ)))))
	if cqK < 3 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn2034(m, 25927184, a86, 3, 8408294, 0)
	a = m.M
	b = m.StepsLeft
	goto s
fx:
	cq3 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+3236)))
	if cq3 != 1 {
		goto s
	}
	zR = *(*int32)(unsafe.Add(a, uint32(T)))
	cq4 = 4020
	cq5 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(zR)+4020)), base.Ui32(int32(1))))
	ik = zR + cq4
	a9i = *(*int32)(unsafe.Add(a, uint32(zR)+944))
	a9j = a9i << 2
	aau = *(*int32)(unsafe.Add(a, uint32(zR)+940))
	if a9i == 0 {
		pD = aau
		goto l5
	}
	zS = aau
	a9k = a9j
axl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq6 = *(*int32)(unsafe.Add(a, uint32(zS)))
	cq7 = int32(*(*uint8)(unsafe.Add(a, uint32(cq6)+16)))
	if cq7 != 1 {
		pD = zS
		goto l5
	}
	a9l = 4
	a9m = a9k - a9l
	if a9m != 0 {
		zS = zS + a9l
		a9k = a9m
		goto axl
	}
	goto aq
of:
	aat = aar
	a9c = 0 - (int32(uint32(aas)>>2)+1)&7
axm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cqT = *(*int32)(unsafe.Add(a, uint32(aat)))
	a9d = 1
	*(*uint8)(unsafe.Add(a, uint32(cqT)+2316)) = uint8(a9d)
	a9e = aat + 4
	a9f = a9c + a9d
	if a9f != 0 {
		aat = a9e
		a9c = a9f
		goto axm
	}
	a9g = a9e
	goto og
l5:
	il = a9j + aau
	if pD == il {
		goto aq
	}
	a9n = *(*int32)(unsafe.Add(a, uint32(pD)))
	cq8 = *(*int32)(unsafe.Add(a, uint32(a9n)+1756))
	if cq8 != 0 {
		a9r = pD
		aav = a9n
		goto l6
	}
	a9o = pD + 4
	if a9o == il {
		goto aq
	}
	zT = a9o
axn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9p = *(*int32)(unsafe.Add(a, uint32(zT)))
	cq9 = *(*int32)(unsafe.Add(a, uint32(a9p)+1756))
	if cq9 != 0 {
		a9r = zT
		aav = a9p
		goto l6
	}
	a9q = zT + 4
	if il != a9q {
		zT = a9q
		goto axn
	}
	goto aq
l6:
	a9s = *(*int32)(unsafe.Add(a, uint32(aav)+1752))
	cra = 0
	crb = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ik))), base.Ui32(int32(1))))
	crc = *(*int32)(unsafe.Add(a, uint32(a9s)))
	crd = int32(*(*uint8)(unsafe.Add(a, uint32(crc)+84)))
	if crd == cra {
		goto axo
	}
axp:
	a9x = 1
	crl = 0
	crm = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ik))), base.Ui32(a9x)))
	crn = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ik))), base.Ui32(a9x)))
	c = T
	aw = zm
	ak = zn
	af = 8
	aE = J
	aF = f1
	aG = pu
	goto bg
axo:
	a9t = a9s
	zU = a9r
	zV = aav
axq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aaw = a9t + 4
	a9u = *(*int32)(unsafe.Add(a, uint32(zV)+1752))
	if uint32(a9u) <= uint32(aaw) {
		goto axr
	}
axs:
	aax = zU + 4
	if aax == il {
		goto ap
	}
	aay = *(*int32)(unsafe.Add(a, uint32(aax)))
	crf = *(*int32)(unsafe.Add(a, uint32(aay)+1756))
	if crf != 0 {
		goto axt
	}
	a9v = zU + 8
	if a9v == il {
		goto ap
	}
	zW = a9v
axu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aaz = *(*int32)(unsafe.Add(a, uint32(zW)))
	crh = *(*int32)(unsafe.Add(a, uint32(aaz)+1756))
	if crh == 0 {
		goto axv
	}
	cri = *(*int32)(unsafe.Add(a, uint32(aaz)+1752))
	zX = cri
	aaA = zW
	aaB = aaz
l7:
	crj = *(*int32)(unsafe.Add(a, uint32(zX)))
	crk = int32(*(*uint8)(unsafe.Add(a, uint32(crj)+84)))
	if crk == 0 {
		a9t = zX
		zU = aaA
		zV = aaB
		goto axq
	}
	goto axp
axr:
	cre = *(*int32)(unsafe.Add(a, uint32(zV)+1756))
	if uint32(aaw) < uint32(a9u+cre<<2) {
		zX = aaw
		aaA = zU
		aaB = zV
		goto l7
	}
	goto axs
axt:
	crg = *(*int32)(unsafe.Add(a, uint32(aay)+1752))
	zX = crg
	aaA = aax
	aaB = aay
	goto l7
axv:
	a9w = zW + 4
	if a9w != il {
		zW = a9w
		goto axu
	}
	goto ap
ao:
	crT = *(*int32)(unsafe.Add(a, _consts[2]))
	if crT == 0 {
		goto aj
	}
	crU = *(*int32)(unsafe.Add(a, _consts[3]))
	if crU == 0 {
		goto aj
	}
	crV = *(*int32)(unsafe.Add(a, _consts[4]))
	if crV == 0 {
		goto aj
	}
	a9T = *(*int32)(unsafe.Add(a, _consts[5]))
	if a9T == 0 {
		goto aj
	}
	a9U = *(*int32)(unsafe.Add(a, uint32(T)+3260))
	crW = *(*int32)(unsafe.Add(a, _consts[6]))
	crX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(crW)))))
	if crX < 3 {
		goto aj
	}
	if 9 <= uint32(a9U) {
		goto al
	}
	crY = *(*int32)(unsafe.Add(a, uint32(a9U<<2)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(J))) = crY
	m.StepsLeft = b - 1
	Fn2034(m, 25927184, a9T, 3, 8451920, J)
	a = m.M
	b = m.StepsLeft
aj:
	z3 = *(*int32)(unsafe.Add(a, uint32(T)))
	crZ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(z3)+4020)), base.Ui32(int32(1))))
	a9V = *(*int32)(unsafe.Add(a, uint32(z3)+944))
	if a9V == 0 {
		goto l8
	}
	aaK = *(*int32)(unsafe.Add(a, uint32(z3)+940))
	a9W = a9V << 2
	aaL = a9W - 4
	a9X = 28
	if aaL&a9X != a9X {
		goto axw
	}
	a91 = aaK
axx:
	if uint32(aaL) < 28 {
		goto l8
	}
	cG = a91
axy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr2 = *(*int32)(unsafe.Add(a, uint32(cG)))
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(cr2)+2316)) = uint8(eT)
	cr3 = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	*(*uint8)(unsafe.Add(a, uint32(cr3)+2316)) = uint8(eT)
	cr4 = *(*int32)(unsafe.Add(a, uint32(cG+8)))
	*(*uint8)(unsafe.Add(a, uint32(cr4)+2316)) = uint8(eT)
	cr5 = *(*int32)(unsafe.Add(a, uint32(cG+12)))
	*(*uint8)(unsafe.Add(a, uint32(cr5)+2316)) = uint8(eT)
	cr6 = *(*int32)(unsafe.Add(a, uint32(cG+16)))
	*(*uint8)(unsafe.Add(a, uint32(cr6)+2316)) = uint8(eT)
	cr7 = *(*int32)(unsafe.Add(a, uint32(cG+20)))
	*(*uint8)(unsafe.Add(a, uint32(cr7)+2316)) = uint8(eT)
	cr8 = *(*int32)(unsafe.Add(a, uint32(cG+24)))
	*(*uint8)(unsafe.Add(a, uint32(cr8)+2316)) = uint8(eT)
	cr9 = *(*int32)(unsafe.Add(a, uint32(cG+28)))
	*(*uint8)(unsafe.Add(a, uint32(cr9)+2316)) = uint8(eT)
	a92 = cG + 32
	if a92 != aaK+a9W {
		cG = a92
		goto axy
	}
l8:
	csa = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(z3)+4020)), base.Ui32(int32(1))))
	a93 = 25954296
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = a93
	a94 = J + 68
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = a94
	*(*int64)(unsafe.Add(a, uint32(J)+60)) = 4294967296
	m.StepsLeft = b - 1
	a95 = Fn1044(m, a93)
	a = m.M
	b = m.StepsLeft
	if a95 != 0 {
		goto mc
	}
	csb = int32(*(*uint8)(unsafe.Add(a, uint32(T)+3292)))
	csc = *(*int32)(unsafe.Add(a, uint32(J)+72))
	m.StepsLeft = b - 1
	a96 = Fn1046(m, csc)
	a = m.M
	b = m.StepsLeft
	if a96 != 0 {
		goto mb
	}
	csd = *(*int32)(unsafe.Add(a, uint32(J)+60))
	if csd != 0 {
		goto axz
	}
axA:
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = 0
	baa = *(*int32)(unsafe.Add(a, uint32(J)+56))
	if a94 != baa {
		goto axB
	}
axC:
	csj = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(T)+3188)), base.Ui32(int32(1))))
	bab = *(*int32)(unsafe.Add(a, uint32(T)+112))
	if bab != 0 {
		goto axD
	}
axE:
	css = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(T)+3188)), base.Ui32(int32(1))))
	if pu == 0 {
		im = T
		z7 = J
		goto an
	}
	bao = 0
	*(*int32)(unsafe.Add(a, uint32(f1)+88)) = bao
	bap = *(*int32)(unsafe.Add(a, uint32(f1)+112))
	cst = *(*int32)(unsafe.Add(a, uint32(bap)+944))
	if cst == bao {
		goto c
	}
	csu = *(*int32)(unsafe.Add(a, uint32(bap)+940))
	csv = *(*int32)(unsafe.Add(a, uint32(csu)))
	*(*int32)(unsafe.Add(a, uint32(f1)+84)) = csv
	im = T
	z7 = J
	goto an
fr:
	a9H = 0
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = a9H
	*(*uint8)(unsafe.Add(a, uint32(J)+68)) = uint8(a9H)
	if aaD == aaC {
		goto be
	}
	aaE = aaD
axF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aaF = *(*int32)(unsafe.Add(a, uint32(aaE)))
	*(*int32)(unsafe.Add(a, uint32(J)+68)) = aaF
	a9I = 0
	*(*int32)(unsafe.Add(a, uint32(J)+84)) = a9I
	*(*uint8)(unsafe.Add(a, uint32(J)+76)) = uint8(a9I)
	z0 = *(*int32)(unsafe.Add(a, uint32(aaF)+1752))
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = z0
	crv = *(*int32)(unsafe.Add(a, uint32(aaF)+1756))
	z1 = z0
axG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z1) < uint32(z0+crv<<2) {
		goto axH
	}
axI:
	crB = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+88)) = uint8(crB)
	aaI = aaE + 4
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = aaI
	if aaI != aaC {
		aaE = aaI
		goto axF
	}
	goto be
axH:
	aaG = *(*int32)(unsafe.Add(a, uint32(z1)))
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = aaG
	crw = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+84)) = uint8(crw)
	crx = *(*int32)(unsafe.Add(a, uint32(aaG)+60))
	*(*int32)(unsafe.Add(a, uint32(J)+80)) = crx
	cry = *(*int32)(unsafe.Add(a, uint32(aaG)+64))
	if cry != 0 {
		goto axJ
	}
	crA = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+84)) = uint8(crA)
	aaH = z1 + 4
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = aaH
	if uint32(z0) <= uint32(aaH) {
		z1 = aaH
		goto axG
	}
	goto axI
axJ:
	crz = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+88)) = uint8(crz)
	goto be
l9:
	crM = *(*int32)(unsafe.Add(a, uint32(J)+92))
	a9R = 1
	crN = 3188
	crO = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(crM)+3188)), base.Ui32(a9R)))
	crP = *(*int32)(unsafe.Add(a, uint32(J)+56))
	crQ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(crP)+3188)), base.Ui32(a9R)))
	if base.B2i32(base.F32_gt(base.F32_div(base.F32_convert_i32_u(aaJ), bk6), float32(0.8)) == 0)&base.B2i32(uint32(aaJ) <= 200) != 0 {
		goto ao
	}
	a9S = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[186])))
	if a9S == 0 {
		goto ao
	}
	crR = *(*int32)(unsafe.Add(a, uint32(T)))
	crS = *(*int32)(unsafe.Add(a, uint32(crR)+68))
	m.StepsLeft = b - 1
	m.T0[a9S].(func(*base.Module, int32))(m, crS)
	a = m.M
	b = m.StepsLeft
	goto ao
me:
	aaJ = 0
	bk6 = float32(0)
	goto l9
axK:
	aaJ = pG
	bk6 = base.F32_convert_i32_u(a9Q)
	goto l9
mg:
	crF = *(*int32)(unsafe.Add(a, uint32(J)+80))
	crG = *(*int32)(unsafe.Add(a, uint32(crF)))
	z2 = *(*int32)(unsafe.Add(a, uint32(crG)+72))
	if z2 == 0 {
		pG = pF
		goto fp
	}
	a9L = z2 & -1048576
	crH = *(*int32)(unsafe.Add(a, uint32(a9L)))
	if crH != 0 {
		pG = pF
		goto fp
	}
	a9M = a9L - -64
	crI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9M+int32(uint32(z2)>>6)&16380-256)))))
	a9N = int32(uint32(z2) >> 3)
	if int32(uint32(crI)>>(uint(a9N)%32))&1 != 0 {
		pG = pF
		goto fp
	}
	a9O = 1
	a9P = a9N&131071 + a9O
	crJ = 0
	crK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9M+int32(uint32(a9P)>>3)&32764-256)))))
	pG = pF + base.B2i32(crK&(a9O<<(uint(a9P)%32)) != crJ)
fp:
	a9Q = a9K + 1
	m.StepsLeft = b - 1
	Fn2535(m, J+56)
	a = m.M
	b = m.StepsLeft
	crL = int32(*(*uint8)(unsafe.Add(a, uint32(J)+88)))
	if crL != 0 {
		pF = pG
		a9K = a9Q
		goto mf
	}
	goto axK
axw:
	aaM = aaK
	a9Y = 0 - (int32(uint32(aaL)>>2)+1)&7
axL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr0 = *(*int32)(unsafe.Add(a, uint32(aaM)))
	cr1 = 0
	*(*uint8)(unsafe.Add(a, uint32(cr0)+2316)) = uint8(cr1)
	a9Z = aaM + 4
	a90 = a9Y + 1
	if a90 != 0 {
		aaM = a9Z
		a9Y = a90
		goto axL
	}
	a91 = a9Z
	goto axx
axz:
	a97 = 0
	aaN = a97
	a98 = a97
axM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cse = *(*int32)(unsafe.Add(a, uint32(J)+56))
	csf = *(*int32)(unsafe.Add(a, uint32(cse+aaN)))
	csg = *(*int32)(unsafe.Add(a, _consts[12]))
	csh = *(*int32)(unsafe.Add(a, uint32(csg)+324))
	m.StepsLeft = b - 1
	m.T0[csh].(func(*base.Module, int32))(m, csf)
	a = m.M
	b = m.StepsLeft
	a99 = a98 + 1
	csi = *(*int32)(unsafe.Add(a, uint32(J)+60))
	if uint32(a99) < uint32(csi) {
		aaN = aaN + 4
		a98 = a99
		goto axM
	}
	goto axA
axB:
	m.StepsLeft = b - 1
	Fn1062(m, baa)
	a = m.M
	b = m.StepsLeft
	goto axC
axD:
	csk = *(*int32)(unsafe.Add(a, uint32(T)+108))
	aaO = csb & 1
	aaP = csk
	bac = bab << 2
axN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(aaP)))
	csl = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if csl != 0 {
		goto axO
	}
axP:
	bam = 4
	ban = bac - bam
	if ban != 0 {
		aaP = aaP + bam
		bac = ban
		goto axN
	}
	goto axE
axO:
	csm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)+20))))
	aaQ = *(*int32)(unsafe.Add(a, uint32(a2)+40))
	if uint32(csm) < uint32(aaQ) {
		goto axQ
	}
	z4 = 0
axR:
	bad = *(*int32)(unsafe.Add(a, uint32(T)+2748))
	aaR = *(*int32)(unsafe.Add(a, uint32(T)+2752))
	if uint32(z4) < uint32(aaR) {
		goto axS
	}
	if aaO != 0 {
		goto axT
	}
	bae = bad
axU:
	baf = bae
axV:
	cFw = base.AtomicLoad64_32u(m, a2, int32(20))
	bkf = cFw + base.I64_extend_i32_u(baf)
	bkg = base.I64_extend_i32_u(aaQ)
	if uint64(bkf) < uint64(bkg) {
		goto axW
	}
	bkh = bkg
axX:
	*(*uint32)(unsafe.Add(a, uint32(a2)+44)) = uint32(bkh)
	cso = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)+48))))
	aaS = *(*int32)(unsafe.Add(a, uint32(a2)+64))
	if uint32(cso) < uint32(aaS) {
		goto axY
	}
	z5 = 0
axZ:
	bag = *(*int32)(unsafe.Add(a, uint32(T)+2748))
	aaT = *(*int32)(unsafe.Add(a, uint32(T)+2752))
	if uint32(z5) < uint32(aaT) {
		goto ax0
	}
	if aaO != 0 {
		goto ax1
	}
	bah = bag
ax2:
	bai = bah
ax3:
	cFx = base.AtomicLoad64_32u(m, a2, int32(48))
	bki = cFx + base.I64_extend_i32_u(bai)
	bkj = base.I64_extend_i32_u(aaS)
	if uint64(bki) < uint64(bkj) {
		goto ax4
	}
	bkk = bkj
ax5:
	*(*uint32)(unsafe.Add(a, uint32(a2)+68)) = uint32(bkk)
	csq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)+72))))
	aaU = *(*int32)(unsafe.Add(a, uint32(a2)+88))
	if uint32(csq) < uint32(aaU) {
		goto ax6
	}
	z6 = 0
ax7:
	baj = *(*int32)(unsafe.Add(a, uint32(T)+2748))
	aaV = *(*int32)(unsafe.Add(a, uint32(T)+2752))
	if uint32(z6) < uint32(aaV) {
		goto ax8
	}
	if aaO != 0 {
		goto ax9
	}
	bak = baj
aya:
	bal = bak
ayb:
	cFy = base.AtomicLoad64_32u(m, a2, int32(72))
	bkl = cFy + base.I64_extend_i32_u(bal)
	bkm = base.I64_extend_i32_u(aaU)
	if uint64(bkl) < uint64(bkm) {
		goto ayc
	}
	bkn = bkm
ayd:
	*(*uint32)(unsafe.Add(a, uint32(a2)+92)) = uint32(bkn)
	goto axP
axQ:
	csn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)+20))))
	z4 = aaQ - csn
	goto axR
axS:
	baf = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(z4), base.F64_convert_i32_u(aaR)), base.F64_convert_i32_u(bad)))
	goto axV
axT:
	bae = z4 - aaR
	goto axU
axW:
	bkh = bkf
	goto axX
axY:
	csp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)+48))))
	z5 = aaS - csp
	goto axZ
ax0:
	bai = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(z5), base.F64_convert_i32_u(aaT)), base.F64_convert_i32_u(bag)))
	goto ax3
ax1:
	bah = z5 - aaT
	goto ax2
ax4:
	bkk = bki
	goto ax5
ax6:
	csr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)+72))))
	z6 = aaU - csr
	goto ax7
ax8:
	bal = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(z6), base.F64_convert_i32_u(aaV)), base.F64_convert_i32_u(baj)))
	goto ayb
ax9:
	bak = z6 - aaV
	goto aya
ayc:
	bkn = bkl
	goto ayd
}
