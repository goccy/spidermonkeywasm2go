//go:build !arm64 && !amd64

package p24

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p23"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn1458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, qI, f, bd, qJ, qK, qL, h3, qM, qN, qO, cX, qP, qQ, qR, qS int32
	var qT, h4, qU, h5, qV, a1, qW, h6, h7, qX, h8, h9, aj, W, qY, an int32
	var ia, aB, qZ, c, am, q0, ib, q1, q2, X, ao, q3, ic, dI, q4, cY int32
	var q5, id, q6, q7, q8, ie, ig, q9, ra, ih, rb, fn, fo, fp, rc, rd int32
	var ii, re, fq, ij, rf, rg, rh, ri, rj, rk, rl, ik, rm, ci, rn, fr int32
	var il, im, in, io, ro, rp, rq, fs, ft, ip, fu, rr, rs, aJ, rt, fv int32
	var iq, fw, ru, dJ, cj, rv, ir, bx, dK, rw, is, it, fx, rx, iu, iv int32
	var ry, iw, ix, fy, rz, iy, iz, cZ, iA, iB, rA, rB, rC, rD, rE, rF int32
	var ad, rG, rH, rI, rJ, iC, iD, fz, rK, rL, rM, rN, rO, iE, rP, rQ int32
	var rR, rS, rT, rU, rV, rW, dL, rX, rY, fA, rZ, r0, r1, r2, fB, r3 int32
	var iF, r4, ag, fC, r5, iG, by, dM, r6, iH, iI, fD, r7, iJ, iK, r8 int32
	var iL, iM, fE, r9, iN, iO, c0, iP, iQ, iR, iS, sa, dN, dO, ck, iT int32
	var sb, sc, iU, iV, sd, fF, iW, cl, fG, se, ap, iX, iY, iZ, dP, i0 int32
	var i1, fH, sf, sg, i2, i3, fI, fJ, fK, i4, i5, sh, fL, c1, fM, i6 int32
	var dQ, i7, i8, fN, si, sj, i9, sk, fO, ja, jb, jc, sl, jd, sm, sn int32
	var je, jf, so, fP, jg, jh, ji, sp, sq, jj, jk, jl, sr, jm, jn, dR int32
	var jo, jp, jq, jr, fQ, js, jt, fR, ju, jv, jw, fS, jx, ss, fT, jy int32
	var st, jz, su, sv, jA, jB, jC, sw, jD, jE, dS, jF, jG, jH, jI, fU int32
	var jJ, jK, fV, jL, jM, jN, fW, jO, sx, fX, jP, c2, sy, sz, jQ, sA int32
	var jR, sB, sC, sD, sE, jS, jT, sF, sG, jU, ar, sH, sI, sJ, sK, sL int32
	var sM, jV, jW, jX, fY, sN, sO, sP, sQ, fZ, sR, ae, sS, sT, sU, sV int32
	var sW, sX, sY, sZ, jY, s0, jZ, s1, s2, s3, s4, s5, s6, s7, s8, s9 int32
	var ta, tb, tc, aK, td, te, tf, ah, tg, as, aL, j0, th, ti, j1, tj int32
	var tk, dT, j2, j3, f0, j4, j5, j6, tl, j7, tm, j8, tn, to, f1, tp int32
	var j9, ka, f2, tq, kb, tr, kc, dU, f3, ts, kd, be, f4, af, ke, kf int32
	var ai, f5, tt, kg, tu, tv, kh, tw, tx, ki, ty, kj, tz, tA, tB, kk int32
	var dV, bz, tC, tD, tE, kl, f6, dW, km, kn, ko, f7, f8, tF, kp, tG int32
	var tH, tI, kq, kr, tJ, tK, bf, tL, tM, ks, kt, ku, tN, tO, tP, tQ int32
	var tR, ax, ay, dX, kv, tS, f9, tT, kw, tU, tV, tW, kx, tX, c3, ky int32
	var kz, ga, tY, aq, kA, dY, bA, tZ, t0, t1, kB, t2, kC, kD, kE, kF int32
	var t3, kG, t4, t5, t6, gb, kH, kI, t7, t8, kJ, t9, ua, ub, uc, ud int32
	var ue, uf, kK, ug, uh, ui, aC, aM, uj, dZ, uk, gc, ul, kL, um, a2 int32
	var kM, un, kN, uo, up, uq, ur, us, ut, at, gd, uu, kO, uv, kP, kQ int32
	var uw, ux, kR, kS, uy, uz, bB, aN, uA, kT, uB, d0, kU, ge, d1, uC int32
	var uD, uE, cm, uF, uG, uH, uI, uJ, uK, kV, uL, uM, uN, c4, gf, uO int32
	var kW, uP, aa, uQ, uR, kX, uS, uT, kY, ak, d2, kZ, k0, gg, cn, uU int32
	var k1, uV, uW, k2, gh, k3, bC, d3, gi, uX, gj, gk, uY, uZ, u0, u1 int32
	var u2, u3, u4, u5, d4, gl, k4, u6, gm, k5, k6, c5, d5, bg, aO, u7 int32
	var k7, k8, k9, d6, d7, u8, la, lb, lc, ld, le, lf, u9, lg, va, lh int32
	var vb, li, lj, lk, d8, vc, ll, lm, gn, vd, gp, gq, ve, vf, vg, vh int32
	var vi, vj, vk, vl, d9, gr, vm, vn, gs, gt, ln, ea, bh, aP, vo, lo int32
	var lp, lq, eb, ec, vp, lr, ls, lt, lu, lv, lw, vq, lx, vr, ly, vs int32
	var gu, gv, lz, lA, ed, vt, lB, lC, vu, gw, ee, gx, c6, c7, lD, lE int32
	var lF, vv, vw, vx, vy, lG, gy, vz, vA, vB, vC, F, d, g, G, au int32
	var a3, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, vD int32
	var gz, aQ, lH, lI, ef, vE, vF, vG, lJ, vH, vI, vJ, lK, vK, vL, gA int32
	var vM, vN, bD, gB, vO, vP, vQ, vR, vS, lL, co, gC, lM, vT, gD, vU int32
	var lN, vV, vW, vX, lO, vY, vZ, aR, lP, lQ, eg, v0, v1, v2, lR, v3 int32
	var v4, v5, v6, lS, v7, v8, v9, wa, i, lT, bE, lU, lV, wb, eh, gE int32
	var lW, lX, lY, wc, wd, gF, we, aS, gG, lZ, cp, gH, wf, cq, wg, l3 int32
	var wh, wi, c8, l4, l5, wj, wk, wl, l6, l7, wm, wn, wo, wp, l8, c9 int32
	var wq, wr, ws, l9, ma, mb, mc, gI, gJ, wt, md, me, mf, wu, wv, ww int32
	var wx, mg, gK, mh, wy, wz, wA, wB, gL, wC, mi, wD, a4, mj, wE, mk int32
	var wF, wG, wH, wI, wJ, wK, av, gM, wL, ml, wM, mm, mn, wN, wO, mo int32
	var mp, wP, wQ, bF, aT, wR, mq, wS, ei, mr, gN, ej, wT, wU, wV, cr int32
	var wW, wX, wY, wZ, w0, w1, ms, w2, w3, w4, da, gO, w5, mt, w6, ab int32
	var w7, w8, mu, a5, gP, w9, mv, xa, xb, mw, db, xc, xd, mx, xe, my int32
	var xf, xg, xh, mz, ek, bG, aD, xi, xj, xk, mA, gQ, el, mB, mC, mD int32
	var gR, gS, xl, mE, xm, xn, xo, mF, mG, xp, xq, bi, gT, xr, xs, bj int32
	var xt, mH, em, xu, mI, xv, xw, xx, gU, mJ, mK, mL, xy, xz, mM, xA int32
	var mN, xB, mO, gV, bH, mP, xC, xD, xE, xF, xG, xH, xI, bI, gW, mQ int32
	var xJ, mR, xK, xL, e, aE, mS, gX, dc, xM, bJ, gY, mT, mU, xN, mV int32
	var en, gZ, xO, mW, mX, g0, mY, mZ, g1, m0, dd, xP, xQ, xR, m1, g2 int32
	var m2, xS, eo, xT, de, xU, m3, m4, g3, xV, m5, m6, df, g4, g5, xW int32
	var dg, g6, g7, g8, g9, dh, m7, ha, m8, xX, hb, xY, m9, xZ, na, x0 int32
	var nb, x1, x2, x3, ep, bK, cs, hc, x4, nc, nd, ne, x5, x6, nf, ct int32
	var eq, hd, er, he, di, ng, hf, nh, x7, hg, x8, ni, x9, nj, ya, yb int32
	var yc, yd, nk, es, ye, yf, yg, yh, nl, yi, yj, nm, nn, yk, yl, hh int32
	var no, ym, np, dj, nq, cu, yn, yo, yp, dk, yq, yr, ys, nr, yt, ns int32
	var yu, nt, et, hi, hj, hk, eu, hl, nu, hm, nv, nw, yv, hn, yw, nx int32
	var yx, ny, bL, cv, ho, yy, nz, nA, nB, yz, yA, nC, ev, hp, ew, dl int32
	var hq, nD, hr, nE, nF, yB, hs, yC, nG, yD, nH, yE, ht, hu, yF, yG int32
	var nI, yH, nJ, nK, hv, nL, yI, hw, yJ, nM, yK, yL, yM, nN, yN, az int32
	var nO, cw, yO, yP, yQ, yR, nP, yS, yT, yU, yV, yW, yX, nQ, nR, nS int32
	var nT, yY, yZ, y0, aU, nU, nV, ex, y1, y2, y3, nW, y4, y5, y6, y7 int32
	var nX, y8, y9, za, hx, zb, nY, zc, a6, nZ, zd, n0, ze, zf, zg, zh int32
	var zi, zj, aw, hy, zk, n1, zl, n2, n3, zm, zn, n4, n5, zo, zp, bM int32
	var aV, zq, n6, zr, ey, n7, hz, ez, zs, zt, zu, cx, zv, zw, zx, zy int32
	var zz, zA, n8, zB, zC, zD, dm, hA, zE, n9, zF, ac, zG, zH, oa, a7 int32
	var hB, zI, ob, zJ, zK, oc, dn, zL, zM, od, zN, oe, zO, zP, zQ, of int32
	var eA, bN, aF, zR, zS, zT, og, hC, eB, oh, oi, oj, hD, hE, zU, ok int32
	var zV, zW, zX, ol, om, zY, zZ, bk, hF, z0, z1, bl, z2, on, eC, z3 int32
	var oo, z4, z5, z6, hG, op, oq, or, z7, z8, os, z9, ot, hH, a8, a9 int32
	var Aa, Ab, ou, eD, eE, ov, Ac, ow, Ad, Ae, Af, Ag, ox, oy, oz, bO int32
	var oA, Ah, Ai, Aj, Ak, Al, Am, An, bP, do, Ao, oB, oC, oD, bQ, Y int32
	var bR, bS, bm, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, Ap, hI, aW, oE, oF, eF, Aq, Ar, As, oG, At, Au, Av, oH, Aw int32
	var oI, Ax, hJ, oJ, oK, ba, Ay, Az, oL, eG, oM, AA, oN, oO, oP, oQ int32
	var AB, AC, AD, eH, oR, oS, AE, oT, bb, hK, AF, oU, AG, AH, oV, dp int32
	var AI, AJ, oW, AK, oX, AL, AM, AN, oY, eI, b7, aG, AO, AP, AQ, oZ int32
	var hL, eJ, o0, o1, o2, hM, hN, AR, o3, AS, AT, AU, o4, o5, AV, AW int32
	var bn, o6, n, j, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, AX, o7, cy, aX, eK, cz, cA, dq, cB, eL, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, eM, o8, eN, AY, o9, pa int32
	var AZ, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp int32
	var pq, pr, A0, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, e4, cN, aA, dr, cO, ds, dt, du, dv, cP, dw, dx, dy int32
	var dz, dA, dB, cQ, cR, cS, A1, A2, ps, A3, A4, pt, h, b8, pu, pv int32
	var e5, pw, px, py, pz, pA, Z, pB, pC, pD, A5, A6, A7, hO, pE, A8 int32
	var pF, hP, pG, A9, hQ, Ba, pH, Bb, Bc, Bd, pI, Be, Bf, Bg, bo, pJ int32
	var e6, Bh, Bi, Bj, Bk, pK, pL, pM, Bl, Bm, Bn, pN, Bo, aH, Bp, hR int32
	var Bq, pO, Br, Bs, pP, dC, Bt, Bu, pQ, Bv, pR, Bw, Bx, By, pS, e7 int32
	var b9, aI, Bz, BA, BB, pT, hS, e8, pU, pV, pW, hT, hU, BC, pX, BD int32
	var BE, BF, pY, pZ, BG, BH, bp, cT, BI, BJ, p0, BK, BL, p1, e9, p2 int32
	var p3, p4, p5, p6, p7, BM, BN, fa, bq, fb, fc, fd, fe, ff, fg, BO int32
	var BP, BQ, BR, ca, aY, cb, cc, dD, cd, ce, cf, BS, p8, p9, qa, br int32
	var al, k, bs, bc, bt, aZ, BT, BU, qb, BV, BW, BX, BY, qc, qd, dE int32
	var BZ, qe, B0, qf, B1, B2, B3, hV, fh, B4, qg, qh, qi, B5, B6, B7 int32
	var B8, B9, Ca, hW, Cb, Cc, Cd int32
	var Ce, Cf, Cg, qj, qk, ql, dF, hX, fi, qm, Ch, bu, qn, Ci, Cj, Ck int64
	var hY, hZ, Cl, Cm, fj, fk, Cn, h0, Co, fl, fm, qo, qp, qq, h1, Cp int64
	var bv, cg, Cq, bw, Cr, qr, Cs, Ct, Cu, Cv, Cw, Cx, Cy, Cz, CA, qs int64
	var qt, qu, qv, CB, CC, CD, CE, cU, dG, CF, CG, qw, qx, qy, CH, CI int64
	var CJ, CK, CL, CM, CN, CO, cV, dH, CP, CQ, CR, CS, qz, qA, qB int64
	var qC, CT, a0, qD, qE, ch, qF, qG, cW, qH, h2 float64
	_, _, _, _, _, _, _ = qN, qQ, ud, uM, w3, zC, Cb
	l = 0
	qI = m.G0
	f = qI - 176
	m.G0 = f
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+172)) = bd
	if bd != 0 {
		goto a8
	}
a9:
	h4 = l2 + 24
	qU = base.B2i32(1 < uint32(l1))
	if 1 < uint32(l1) {
		goto ba
	}
	h5 = 8637704
bb:
	Ce = int64(*(*uint32)(unsafe.Add(a, uint32(h5)+4)))
	if Ce<<32 == -498216206336 {
		goto bc
	}
	a1 = l
bd:
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = l0 + 12
	qW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 160
	*(*int32)(unsafe.Add(a, uint32(f)+164)) = qW
	h6 = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = h6
	if l1 != 0 {
		goto be
	}
	h7 = 8637704
bf:
	Cf = *(*int64)(unsafe.Add(a, uint32(h7)))
	*(*int64)(unsafe.Add(a, uint32(f)+152)) = Cf
	qX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h8 = f + 144
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h8
	*(*int32)(unsafe.Add(a, uint32(f)+148)) = qX
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = h6
	if uint32(l1) <= 2 {
		goto bg
	}
	h9 = l2 + 32
bh:
	Cg = *(*int64)(unsafe.Add(a, uint32(h9)))
	*(*int64)(unsafe.Add(a, uint32(f)+136)) = Cg
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 128
	*(*int32)(unsafe.Add(a, uint32(f)+132)) = h8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0
	*(*int64)(unsafe.Add(a, uint32(f)+116)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 25954168
	aj = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aj
	W = f + 36
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = 343597383688
	qY = 8
	*(*uint8)(unsafe.Add(a, uint32(f)+124)) = uint8(qY)
	an = f + 152
	ia = 12
	aB = f + ia
	qZ = m.G0
	c = qZ - 480
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = a1
	am = l0 + ia
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = am
	q0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 348
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = q0
	ib = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = ib
	qj = *(*int64)(unsafe.Add(a, uint32(f+136)))
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = qj
	q1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 328
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = q1
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 272
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = aj
	X = c + 296
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = X
	ao = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = 25358704
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = q2
	q3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+267)) = uint8(q3)
	if a1 != 0 {
		goto bi
	}
	jX = l
	fl = qj
bj:
	fY = c + 336
	if fl&-4294967296 == -498216206336 {
		goto bk
	}
	bw = fl
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l0
	tf = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(tf)
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 25954156
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aj
	ah = c + 168
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ah
	if uint64(bw) <= 18446743536838639615 {
		goto bm
	}
	if bw&-4294967296 != -489626271744 {
		goto A
	}
	f3 = base.I32_wrap_i64(bw)
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	if ts&16 != 0 {
		be = f3
		goto ao
	}
	m.StepsLeft = b - 1
	kd = Fn5955(m, f3, l0)
	a = m.M
	b = m.StepsLeft
	if kd != 0 {
		be = kd
		goto ao
	}
	ca = l2
	aY = c
	cb = f
	cc = 0
	dD = ah
	cd = W
	ce = X
	cf = l
P:
	BS = *(*int32)(unsafe.Add(a, uint32(aY)+248))
	switch BS - 1 {
	case 0:
		goto bn
	case 1:
		goto bo
	default:
		br = ca
		al = aY
		k = cb
		bs = cc
		bc = cd
		bt = ce
		aZ = cf
	}
f:
	*(*int32)(unsafe.Add(a, uint32(al)+268)) = 25358724
	BT = *(*int32)(unsafe.Add(a, uint32(al)+272))
	BU = *(*int32)(unsafe.Add(a, uint32(al)+276))
	*(*int32)(unsafe.Add(a, uint32(BT))) = BU
	qb = *(*int32)(unsafe.Add(a, uint32(al)+284))
	if bt != qb {
		goto bp
	}
bq:
	BV = *(*int32)(unsafe.Add(a, uint32(al)+328))
	BW = *(*int32)(unsafe.Add(a, uint32(al)+332))
	*(*int32)(unsafe.Add(a, uint32(BV))) = BW
	BX = *(*int32)(unsafe.Add(a, uint32(al)+348))
	BY = *(*int32)(unsafe.Add(a, uint32(al)+352))
	*(*int32)(unsafe.Add(a, uint32(BX))) = BY
	m.G0 = al + 480
	if bs == 0 {
		fh = aZ
		goto Q
	}
	qc = *(*int32)(unsafe.Add(a, uint32(k)+28))
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(k)+124)))
	if qc != qd {
		goto br
	}
	qB = -523986010112
bs:
	*(*int64)(unsafe.Add(a, uint32(br))) = qB
	fh = 1
Q:
	B4 = *(*int32)(unsafe.Add(a, uint32(k)+116))
	switch B4 - 1 {
	case 0:
		goto bt
	case 1:
		goto bu
	default:
	}
R:
	B5 = *(*int32)(unsafe.Add(a, uint32(k)+128))
	B6 = *(*int32)(unsafe.Add(a, uint32(k)+132))
	*(*int32)(unsafe.Add(a, uint32(B5))) = B6
	B7 = *(*int32)(unsafe.Add(a, uint32(k)+144))
	B8 = *(*int32)(unsafe.Add(a, uint32(k)+148))
	*(*int32)(unsafe.Add(a, uint32(B7))) = B8
	B9 = *(*int32)(unsafe.Add(a, uint32(k)+160))
	Ca = *(*int32)(unsafe.Add(a, uint32(k)+164))
	*(*int32)(unsafe.Add(a, uint32(B9))) = Ca
	hW = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if hW != 0 {
		goto bv
	}
bw:
	m.G0 = k + 176
	m.StepsLeft = b
	return fh
a8:
	qJ = 8554443
	qK = 8397115
	qL = f + 172
	h3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bd)+8))))
	qM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(qM) <= uint32(h3) {
		goto bx
	}
by:
	qN = 4
	qO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bd)+4))))
	cX = qO + h3*40
	qP = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cX))), uint32(qJ))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cX)+4)), uint32(qK))
	qQ = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cX)+8)), uint32(qL))
	qR = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cX)+32)), uint32(qR))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cX)+24)), uint32(qP))
	qS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bd)+8))))
	qT = qS + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bd)+8)), uint32(qT))
	goto a9
bx:
	m.StepsLeft = b - 1
	Fn5250(m, bd)
	a = m.M
	b = m.StepsLeft
	goto by
bz:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	h5 = h4
	goto bb
bc:
	if qU == 0 {
		goto bz
	}
	qV = *(*int32)(unsafe.Add(a, uint32(h4)))
	a1 = qV
	goto bd
be:
	h7 = l2 + 16
	goto bf
bg:
	h9 = 8637704
	goto bh
bA:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8589484
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	ic = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+267)) = uint8(ic)
	dI = *(*int32)(unsafe.Add(a, uint32(a1)))
	q4 = *(*int32)(unsafe.Add(a, uint32(dI)))
	cY = *(*int32)(unsafe.Add(a, uint32(q4)))
	if base.B2i32(cY == 25515568)|base.B2i32(cY == 25515592) != 0 {
		goto r
	}
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+4)))
	if q5&48 == 0 {
		goto bB
	}
	ih = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	if ih == 0 {
		fn = cY
		fo = a1
		fp = dI
		goto ap
	}
	rb = *(*int32)(unsafe.Add(a, uint32(ih)+28))
	if rb != 0 {
		goto r
	}
	fn = cY
	fo = a1
	fp = dI
ap:
	if fn != 25358736 {
		goto bC
	}
	fq = fo
bD:
	ij = c + 356
	rf = *(*int32)(unsafe.Add(a, uint32(fq)))
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	if rh == 25358736 {
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 0
	m.StepsLeft = b - 1
	rk = Fn1138(m, l0, ij, c+144)
	a = m.M
	b = m.StepsLeft
	if rk != 0 {
		goto bF
	}
bG:
	br = l2
	al = c
	k = f
	bs = 0
	bc = W
	bt = X
	aZ = l
	goto f
r:
	Co = *(*int64)(unsafe.Add(a, uint32(c)+336))
	jX = ic
	fl = Co
	goto bj
bB:
	id = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	q6 = *(*int32)(unsafe.Add(a, uint32(id)))
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+132))
	m.StepsLeft = b - 1
	q8 = m.T0[q7].(func(*base.Module, int32, int32) int32)(m, id, a1)
	a = m.M
	b = m.StepsLeft
	if q8 != 0 {
		goto r
	}
	ie = *(*int32)(unsafe.Add(a, uint32(c)+356))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	q9 = *(*int32)(unsafe.Add(a, uint32(ig)))
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	fn = ra
	fo = ie
	fp = ig
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 0
	goto r
bC:
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(fp)+4)))
	if rc&48 != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	rd = Fn5065(m, l0, c+356, c+144)
	a = m.M
	b = m.StepsLeft
	if rd != 0 {
		goto bH
	}
bI:
	br = l2
	al = c
	k = f
	bs = 0
	bc = W
	bt = X
	aZ = l
	goto f
bJ:
	if ii != 0 {
		goto aq
	}
	re = *(*int32)(unsafe.Add(a, uint32(c)+356))
	fq = re
	goto bD
bH:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if ii != 2 {
		goto bJ
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 469, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto bI
ar:
	rn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 144 | 4
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = fr
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 0
	il = 32
	if uint32(il) <= uint32(ci) {
		goto bK
	}
	im = ci
bL:
	in = 2
	io = 3
	ro = base.I32_div_u_s(im<<(uint(in)%32)|in, io)
	if uint32(ci) < uint32(io) {
		goto bM
	}
	ql = base.I64_extend_i32_u(base.I32_clz(int32(int64(int32(-1)<<(uint(fr-base.I32_clz(ro-1))%32)) ^ int64(int32(-1)))))
bN:
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = ql
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25361960
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = rn
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ib
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	rp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = rp
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = 2
	rq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 360
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = rq
	if ci == 0 {
		ar = fr
		goto b
	}
	fs = c + 368
	ft = c + 24
	ip = c + 160
	fu = l
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if rr == 0 {
		goto as
	}
	m.StepsLeft = b - 1
	rs = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if rs != 0 {
		goto as
	}
	ar = 1
b:
	sH = *(*int32)(unsafe.Add(a, uint32(c)+360))
	sI = *(*int32)(unsafe.Add(a, uint32(c)+364))
	*(*int32)(unsafe.Add(a, uint32(sH))) = sI
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	sK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sK
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25361960
	sL = *(*int32)(unsafe.Add(a, uint32(c)+148))
	sM = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(sL))) = sM
	jV = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if jV != 0 {
		goto bP
	}
bQ:
	jW = 0
	if ar == jW {
		goto r
	}
	br = l2
	al = c
	k = f
	bs = jW
	bc = W
	bt = X
	aZ = l
	goto f
bE:
	ri = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	rj = *(*int32)(unsafe.Add(a, uint32(ri-4)))
	ci = rj
	goto ar
bR:
	ci = base.I32_wrap_i64(qk)
	goto ar
bF:
	qk = *(*int64)(unsafe.Add(a, uint32(c)+144))
	if uint64(qk) < 4294967296 {
		goto bR
	}
	if l0 != 0 {
		goto bS
	}
bT:
	goto bG
bS:
	rl = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ik = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = rl + ik
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	rm = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = rm - ik
	goto bT
bK:
	im = il
	goto bL
bM:
	ql = 30
	goto bN
bU:
	ar = 0
	goto b
as:
	aJ = 1
	m.StepsLeft = b - 1
	rt = Fn1179(m, l0, ij, fu, ft)
	a = m.M
	b = m.StepsLeft
	if rt == 0 {
		ar = aJ
		goto b
	}
	dF = *(*int64)(unsafe.Add(a, uint32(c)+24))
	hX = dF & -4294967296
	if 18446743536838639616 <= uint64(dF) {
		goto bV
	}
	if hX == -541165879296 {
		goto bW
	}
bX:
	m.StepsLeft = b - 1
	sa = Fn6727(m, l0, ft, fs)
	a = m.M
	b = m.StepsLeft
	if sa == 0 {
		ar = aJ
		goto b
	}
s:
	dN = c + 416
	dO = c + 144
	ck = *(*int32)(unsafe.Add(a, uint32(fs)))
	iT = ck & 7
	if iT != 0 {
		goto bY
	}
	sc = *(*int32)(unsafe.Add(a, uint32(ck)))
	iU = 192
	if sc&iU == iU {
		goto bZ
	}
	iV = 20
b0:
	sd = *(*int32)(unsafe.Add(a, uint32(ck+iV)))
	fF = sd
at:
	iW = fF * -1640531527
	if uint32(iW) <= 1 {
		goto b1
	}
	cl = iW & -2
b2:
	fG = *(*int32)(unsafe.Add(a, uint32(dO)+32))
	if fG == 0 {
		goto b3
	}
	se = m.G0
	ap = se - 16
	qn = *(*int64)(unsafe.Add(a, uint32(dO)+24))
	iX = base.I32_wrap_i64(qn) & 255
	iY = int32(uint32(cl) >> (uint(iX) % 32))
	iZ = 2
	dP = fG + iY<<(uint(iZ)%32)
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = dP
	i0 = 32 - iX
	i1 = dP + int32(1)<<(uint(i0)%32)<<(uint(iZ)%32)
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = i1
	fH = *(*int32)(unsafe.Add(a, uint32(dP)))
	if fH == 0 {
		goto b4
	}
	if fH&-2 != cl {
		goto au
	}
	sf = *(*int32)(unsafe.Add(a, uint32(i1)))
	if sf != ck {
		goto au
	}
	Cj = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	h0 = Cj
av:
	*(*int64)(unsafe.Add(a, uint32(dN))) = h0
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = cl
b5:
	sk = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if sk != 0 {
		goto b6
	}
	st = *(*int32)(unsafe.Add(a, uint32(c)+424))
	if uint32(st) <= 1 {
		ar = aJ
		goto b
	}
	jz = 1
	su = int32(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
	m.StepsLeft = b - 1
	sv = Fn1442(m, ip, jz<<(uint(32-su)%32), jz)
	a = m.M
	b = m.StepsLeft
	if sv == 2 {
		ar = aJ
		goto b
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
	jB = 32 - jA
	jC = *(*int32)(unsafe.Add(a, uint32(c)+176))
	sw = *(*int32)(unsafe.Add(a, uint32(c)+424))
	jD = int32(uint32(sw) >> (uint(jA) % 32))
	jE = 2
	dS = jC + jD<<(uint(jE)%32)
	jF = *(*int32)(unsafe.Add(a, uint32(dS)))
	if uint32(jF) < uint32(jE) {
		goto b7
	}
	jH = -1
	jI = dS
	fU = 1
	jJ = jF
	jK = jD
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = 1
	*(*int32)(unsafe.Add(a, uint32(jI))) = jJ | fV
	jL = *(*int32)(unsafe.Add(a, uint32(c)+176))
	jM = (fU + jK) & int32(int64(jH<<(uint(jB)%32))^int64(jH))
	jN = jM << 2
	fW = jL + jN
	jO = *(*int32)(unsafe.Add(a, uint32(fW)))
	if uint32(fV) < uint32(jO) {
		jI = fW
		fU = fU + fV
		jJ = jO
		jK = jM
		goto b8
	}
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
	fX = fW
	jP = jL + int32(1)<<(uint(32-sx)%32)<<2 + jN
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = fX
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = jP
	c2 = fX
B:
	sy = *(*int32)(unsafe.Add(a, uint32(c)+424))
	*(*int32)(unsafe.Add(a, uint32(c2))) = sy
	sz = *(*int32)(unsafe.Add(a, uint32(c)+416))
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(sz))) = jQ
	sA = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = sA + 1
	jR = *(*int32)(unsafe.Add(a, uint32(c)+288))
	sB = *(*int32)(unsafe.Add(a, uint32(c)+292))
	if jR == sB {
		goto ca
	}
	jS = jR
	jT = jQ
cb:
	sF = *(*int32)(unsafe.Add(a, uint32(c)+284))
	*(*int32)(unsafe.Add(a, uint32(sF+jS<<2))) = jT
	sG = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = sG + 1
S:
	jU = fu + 1
	if jU != ci {
		fu = jU
		goto bO
	}
	goto bU
bW:
	iR = base.I32_wrap_i64(dF)
	if iR < 0 {
		goto bX
	}
	iS = 1
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = iR<<(uint(iS)%32) | iS
	goto s
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = cj
	goto s
cc:
	if hX != -498216206336 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = am
	*(*uint32)(unsafe.Add(a, uint32(c)+424)) = uint32(dF)
	rA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 416
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = rA
	m.StepsLeft = b - 1
	rB = Fn1120(m, l0, c+424, c+460)
	a = m.M
	b = m.StepsLeft
	rC = *(*int32)(unsafe.Add(a, uint32(c)+416))
	rD = *(*int32)(unsafe.Add(a, uint32(c)+420))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rD
	if rB == 0 {
		ar = aJ
		goto b
	}
	rE = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if uint32(rE-4) < 4294967294 {
		goto S
	}
	rF = m.G0
	ad = rF - 16
	m.G0 = ad
	fi = *(*int64)(unsafe.Add(a, uint32(ft)))
	qm = fi & -4294967296
	if qm != -489626271744 {
		goto cd
	}
	fB = base.I32_wrap_i64(fi)
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	if r3&8 != 0 {
		ag = fB
		goto c
	}
	iF = fB
ce:
	m.StepsLeft = b - 1
	r4 = Fn6706(m, l0, iF)
	a = m.M
	b = m.StepsLeft
	ag = r4
c:
	m.G0 = ad + 16
	if ag == 0 {
		ar = aJ
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if fC&512 == 0 {
		goto ax
	}
	if fC&2048 != 0 {
		goto cf
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	iG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if iG&64 != 0 {
		goto cg
	}
	by = r5
ch:
	dM = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if iG&1024 != 0 {
		goto ci
	}
	r8 = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	iL = (r8 + 208) & 255
	if uint32(dM) < 2 {
		c0 = iL
		goto T
	}
	iM = iL
	fE = by + 2
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r9 = int32(*(*uint16)(unsafe.Add(a, uint32(fE))))
	iN = iM*10 + (r9+208)&255
	iO = fE + 2
	if uint32(iO) < uint32(by+dM<<1) {
		iM = iN
		fE = iO
		goto cj
	}
	c0 = iN
T:
	if c0 < 0 {
		goto ax
	}
	iP = c0
ck:
	iQ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = iP<<(uint(iQ)%32) | iQ
	goto s
bV:
	if hX != -489626271744 {
		goto cc
	}
	fv = base.I32_wrap_i64(dF)
	iq = *(*int32)(unsafe.Add(a, uint32(fv)))
	if iq&8 == 0 {
		goto cl
	}
	dJ = iq
	cj = fv
cm:
	if dJ&512 == 0 {
		goto aw
	}
	if dJ&2048 != 0 {
		goto cn
	}
	rv = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ir&64 != 0 {
		goto co
	}
	bx = rv
cp:
	dK = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if ir&1024 != 0 {
		goto cq
	}
	ry = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	iw = (ry + 208) & 255
	if uint32(dK) < 2 {
		cZ = iw
		goto U
	}
	ix = iw
	fy = bx + 2
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rz = int32(*(*uint16)(unsafe.Add(a, uint32(fy))))
	iy = ix*10 + (rz+208)&255
	iz = fy + 2
	if uint32(iz) < uint32(bx+dK<<1) {
		ix = iy
		fy = iz
		goto cr
	}
	cZ = iy
U:
	if cZ < 0 {
		goto aw
	}
	iA = cZ
cs:
	iB = 1
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = iA<<(uint(iB)%32) | iB
	goto s
cl:
	m.StepsLeft = b - 1
	fw = Fn6706(m, l0, fv)
	a = m.M
	b = m.StepsLeft
	if fw == 0 {
		ar = aJ
		goto b
	}
	ru = *(*int32)(unsafe.Add(a, uint32(fw)))
	dJ = ru
	cj = fw
	goto cm
cn:
	iA = int32(uint32(dJ) >> 16)
	goto cs
co:
	bx = cj + 8
	goto cp
cq:
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	is = (rw - 48) & 255
	if uint32(dK) < 2 {
		cZ = is
		goto U
	}
	it = is
	fx = bx + 1
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	iu = it*10 + (rx-48)&255
	iv = fx + 1
	if uint32(iv) < uint32(bx+dK) {
		it = iu
		fx = iv
		goto ct
	}
	cZ = iu
	goto U
cd:
	if qm == -498216206336 {
		goto cu
	}
	bu = fi
cv:
	iC = 0
	if 18446743528248705024 <= uint64(bu) {
		goto cw
	}
	iD = iC
cx:
	switch iD {
	case 0:
		goto cy
	default:
	case 2:
		goto cz
	case 4:
		goto cA
	case 6:
		goto cB
	case 8:
		goto cC
	case 13:
		goto cD
	case 14:
		goto cE
	case 15:
		goto cF
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599886
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	r1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	r2 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r2
	ag = 0
	goto c
cu:
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = fi
	*(*int32)(unsafe.Add(a, uint32(ad))) = l0 + 52
	rG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = rG
	m.StepsLeft = b - 1
	rH = Fn6869(m, l0, 3, ad+8)
	a = m.M
	b = m.StepsLeft
	if rH == 0 {
		goto cG
	}
	Ch = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	rI = *(*int32)(unsafe.Add(a, uint32(ad)))
	rJ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(rI))) = rJ
	bu = Ch
	goto cv
cD:
	*(*uint32)(unsafe.Add(a, uint32(ad)+8)) = uint32(bu)
	*(*int32)(unsafe.Add(a, uint32(ad))) = l0 + 32
	rW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = rW
	m.StepsLeft = b - 1
	dL = Fn5390(m, l0, ad+8, 10)
	a = m.M
	b = m.StepsLeft
	if dL == 0 {
		goto cH
	}
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if rX&8 != 0 {
		fA = dL
		goto ay
	}
	m.StepsLeft = b - 1
	rY = Fn6706(m, l0, dL)
	a = m.M
	b = m.StepsLeft
	fA = rY
ay:
	rZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	r0 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = r0
	ag = fA
	goto c
cF:
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, 0)
	a = m.M
	b = m.StepsLeft
	ag = iC
	goto c
cB:
	rT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[1])))
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+2112))
	ag = rV
	goto c
cA:
	rQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[1])))
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+1300))
	ag = rS
	goto c
cC:
	rN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[1])))
	if base.I32_wrap_i64(bu) != 0 {
		goto cI
	}
	iE = 544
cJ:
	rP = *(*int32)(unsafe.Add(a, uint32(rO+iE)))
	ag = rP
	goto c
cy:
	m.StepsLeft = b - 1
	rM = Fn1794(m, l0, base.F64_reinterpret_i64(bu))
	a = m.M
	b = m.StepsLeft
	ag = rM
	goto c
cz:
	m.StepsLeft = b - 1
	rL = Fn1780(m, l0, base.I32_wrap_i64(bu))
	a = m.M
	b = m.StepsLeft
	ag = rL
	goto c
cE:
	fz = base.I32_wrap_i64(bu)
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	if rK&8 == 0 {
		iF = fz
		goto ce
	}
	ag = fz
	goto c
cw:
	iD = base.I32_wrap_i64(int64(uint64(bu)>>32)) & 15
	goto cx
cI:
	iE = 1876
	goto cJ
cH:
	fA = 0
	goto ay
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = ag
	goto s
cf:
	iP = int32(uint32(fC) >> 16)
	goto ck
cg:
	by = ag + 8
	goto ch
ci:
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	iH = (r6 - 48) & 255
	if uint32(dM) < 2 {
		c0 = iH
		goto T
	}
	iI = iH
	fD = by + 1
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	iJ = iI*10 + (r7-48)&255
	iK = fD + 1
	if uint32(iK) < uint32(by+dM) {
		iI = iJ
		fD = iK
		goto cK
	}
	c0 = iJ
	goto T
bY:
	if iT != 4 {
		fF = ck * -1640531527
		goto at
	}
	sb = *(*int32)(unsafe.Add(a, uint32(ck^4)+8))
	fF = sb
	goto at
bZ:
	iV = 28
	goto b0
b1:
	cl = -2
	goto b2
b3:
	*(*int64)(unsafe.Add(a, uint32(dN))) = 0
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = cl
	goto b5
b4:
	Ci = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	h0 = Ci
	goto av
au:
	sg = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(sg)
	i2 = -1
	Ck = *(*int64)(unsafe.Add(a, uint32(ap)))
	i3 = dP
	fI = fH
	fJ = fG
	fK = 1
	i4 = iY
	i5 = 0
	hY = qn
	hZ = Ck
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i5 != 0 {
		fL = ap
		c1 = fJ
		fj = hY
		fk = hZ
		fM = 1
		goto az
	}
	if fI == 1 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(i3))) = fI | 1
	Cm = *(*int64)(unsafe.Add(a, uint32(dO)+24))
	sh = *(*int32)(unsafe.Add(a, uint32(dO)+32))
	fL = ap + 8
	c1 = sh
	fj = Cm
	fk = hZ
	fM = 0
az:
	i6 = (fK + i4) & int32(int64(i2<<(uint(i0)%32))^int64(i2))
	dQ = c1 + i6<<2
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = dQ
	if c1 != 0 {
		goto cN
	}
	i7 = 0
cO:
	i8 = dQ + i7<<2
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = i8
	fN = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if fN != 0 {
		goto cP
	}
	i9 = fL
cQ:
	*(*int64)(unsafe.Add(a, uint32(ap))) = fk
	Cn = *(*int64)(unsafe.Add(a, uint32(i9)))
	h0 = Cn
	goto av
cM:
	Cl = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	fL = ap
	c1 = fJ
	fj = hY
	fk = Cl
	fM = 1
	goto az
cN:
	i7 = int32(1) << (uint(32-base.I32_wrap_i64(fj)&255) % 32)
	goto cO
aA:
	i3 = dQ
	fI = fN
	fJ = c1
	fK = fK + 1
	i4 = i6
	i5 = fM
	hY = fj
	hZ = fk
	goto cL
cP:
	if fN&-2 != cl {
		goto aA
	}
	si = *(*int32)(unsafe.Add(a, uint32(i8)))
	sj = *(*int32)(unsafe.Add(a, uint32(fs)))
	if si != sj {
		goto aA
	}
	i9 = ap + 8
	goto cQ
b6:
	fO = *(*int32)(unsafe.Add(a, uint32(c)+420))
	ja = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1 < uint32(ja) {
		goto S
	}
	jb = *(*int32)(unsafe.Add(a, uint32(c)+424))
	if uint32(jb) <= 1 {
		ar = aJ
		goto b
	}
	if ja == 1 {
		goto cR
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)+184))
	sm = *(*int32)(unsafe.Add(a, uint32(c)+180))
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
	je = 32 - sn
	jf = int32(1) << (uint(je) % 32)
	so = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if so != 0 {
		goto cS
	}
	fP = 0
cT:
	if uint32(jd+sm) < uint32(int32(uint32(fP*3)>>2)) {
		c2 = fO
		goto B
	}
	jg = 2
	if uint32(jd) < uint32(int32(uint32(fP)>>(uint(jg)%32))) {
		goto cU
	}
	jh = jf
cV:
	ji = 1
	m.StepsLeft = b - 1
	sp = Fn1442(m, ip, jh, ji)
	a = m.M
	b = m.StepsLeft
	switch sp - ji {
	case 0:
		goto cW
	case 1:
		ar = aJ
		goto b
	default:
	}
	sq = *(*int32)(unsafe.Add(a, uint32(c)+420))
	c2 = sq
	goto B
cR:
	jc = 1
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = jb | jc
	sl = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = sl - jc
	c2 = fO
	goto B
cS:
	fP = jf
	goto cT
cW:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
	jk = 32 - jj
	jl = *(*int32)(unsafe.Add(a, uint32(c)+176))
	sr = *(*int32)(unsafe.Add(a, uint32(c)+424))
	jm = int32(uint32(sr) >> (uint(jj) % 32))
	jn = 2
	dR = jl + jm<<(uint(jn)%32)
	jo = *(*int32)(unsafe.Add(a, uint32(dR)))
	if uint32(jo) < uint32(jn) {
		goto cX
	}
	jq = -1
	jr = dR
	fQ = 1
	js = jo
	jt = jm
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = 1
	*(*int32)(unsafe.Add(a, uint32(jr))) = js | fR
	ju = *(*int32)(unsafe.Add(a, uint32(c)+176))
	jv = (fQ + jt) & int32(int64(jq<<(uint(jk)%32))^int64(jq))
	jw = jv << 2
	fS = ju + jw
	jx = *(*int32)(unsafe.Add(a, uint32(fS)))
	if uint32(fR) < uint32(jx) {
		jr = fS
		fQ = fQ + fR
		js = jx
		jt = jv
		goto cY
	}
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
	fT = fS
	jy = ju + int32(1)<<(uint(32-ss)%32)<<2 + jw
cZ:
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = fT
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = jy
	c2 = fT
	goto B
cU:
	jh = jg << (uint(je) % 32)
	goto cV
cX:
	if jl != 0 {
		goto c0
	}
	jp = 0
c1:
	fT = dR
	jy = dR + jp<<2
	goto cZ
c0:
	jp = int32(1) << (uint(jk) % 32)
	goto c1
b7:
	if jC != 0 {
		goto c2
	}
	jG = 0
c3:
	fX = dS
	jP = dS + jG<<2
	goto b9
c2:
	jG = int32(1) << (uint(jB) % 32)
	goto c3
ca:
	m.StepsLeft = b - 1
	sC = Fn1084(m, c+280, 1)
	a = m.M
	b = m.StepsLeft
	if sC == 0 {
		ar = aJ
		goto b
	}
	sD = *(*int32)(unsafe.Add(a, uint32(c)+368))
	sE = *(*int32)(unsafe.Add(a, uint32(c)+288))
	jS = sE
	jT = sD
	goto cb
bP:
	m.StepsLeft = b - 1
	Fn1062(m, jV)
	a = m.M
	b = m.StepsLeft
	goto bQ
C:
	BO = *(*int32)(unsafe.Add(a, uint32(bq)+120))
	BP = *(*int32)(unsafe.Add(a, uint32(bq)+124))
	*(*int32)(unsafe.Add(a, uint32(BO))) = BP
	BQ = *(*int32)(unsafe.Add(a, uint32(bq)+132))
	BR = *(*int32)(unsafe.Add(a, uint32(bq)+136))
	*(*int32)(unsafe.Add(a, uint32(BQ))) = BR
	ca = fa
	aY = bq
	cb = fb
	cc = fc
	dD = fd
	cd = fe
	ce = ff
	cf = fg
	goto P
t:
	kK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = kK
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = l0 + 24
	ug = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 108
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ug
	if kt == kK {
		goto c4
	}
	pt = l2
	h = c
	b8 = l0
	pu = f
	pv = ay
	e5 = an
	pw = ah
	px = am
	py = aj
	pz = ax
	pA = ao
	Z = aB
	pB = W
	pC = X
	pD = l
c5:
	A5 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = h + 24
	A6 = *(*int32)(unsafe.Add(a, uint32(b8)+56))
	*(*int32)(unsafe.Add(a, uint32(b8)+56)) = h + 40
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Z
	A7 = *(*int32)(unsafe.Add(a, uint32(h)+356))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = A7
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = px
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = py
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = 25361060
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = pA
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(h)+100)) = hO
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = A5
	pE = h - -64
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = pE
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = A6
	*(*uint8)(unsafe.Add(a, uint32(h)+104)) = uint8(hO)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 144
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = h + 268
	m.StepsLeft = b - 1
	A8 = Fn1449(m, b8, pv, pz, e5, h+16)
	a = m.M
	b = m.StepsLeft
	if A8 == hO {
		goto c6
	}
	qz = *(*int64)(unsafe.Add(a, uint32(e5)))
	qA = int64(uint64(qz+523986010112) >> 32)
	if 9 < uint64(qA) {
		goto u
	}
	pF = 1
	switch base.I32_wrap_i64(qA) - pF {
	case 0, 1, 2, 4, 6, 7:
		goto u
	default:
		cT = pF
	case 5:
		goto c7
	}
v:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = 25361060
	BI = *(*int32)(unsafe.Add(a, uint32(h)+40))
	BJ = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(BI))) = BJ
	p0 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if pE != p0 {
		goto c8
	}
c9:
	BK = *(*int32)(unsafe.Add(a, uint32(h)+24))
	BL = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(BK))) = BL
	p1 = pt
	e9 = h
	p2 = pu
	p3 = cT
	p4 = pw
	p5 = pB
	p6 = pC
	p7 = pD
da:
	BM = *(*int32)(unsafe.Add(a, uint32(e9)+108))
	BN = *(*int32)(unsafe.Add(a, uint32(e9)+112))
	*(*int32)(unsafe.Add(a, uint32(BM))) = BN
	fa = p1
	bq = e9
	fb = p2
	fc = p3
	fd = p4
	fe = p5
	ff = p6
	fg = p7
	goto C
V:
	ue = *(*int32)(unsafe.Add(a, uint32(c)+144))
	uf = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(ue))) = uf
	br = l2
	al = c
	k = f
	bs = 0
	bc = W
	bt = X
	aZ = l
	goto f
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = am
	*(*uint32)(unsafe.Add(a, uint32(c)+152)) = uint32(fl)
	sN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 144
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = sN
	m.StepsLeft = b - 1
	sO = Fn1120(m, l0, c+152, c+416)
	a = m.M
	b = m.StepsLeft
	if sO == 0 {
		goto V
	}
	sP = *(*int32)(unsafe.Add(a, uint32(c)+416))
	switch sP - 2 {
	case 0:
		goto db
	case 1:
		goto dc
	default:
	}
W:
	td = *(*int32)(unsafe.Add(a, uint32(c)+144))
	te = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(td))) = te
	Cq = *(*int64)(unsafe.Add(a, uint32(c)+336))
	bw = Cq
	goto bl
dc:
	sR = m.G0
	ae = sR - 16
	m.G0 = ae
	h1 = *(*int64)(unsafe.Add(a, uint32(fY)))
	if h1&-4294967296 == -498216206336 {
		goto dd
	}
	bv = h1
de:
	cg = bv & -4294967296
	if cg != -541165879296 {
		goto df
	}
	m.StepsLeft = b - 1
	sW = Fn1778(m, l0, base.I32_wrap_i64(bv), 0)
	a = m.M
	b = m.StepsLeft
	aK = sW
e:
	m.G0 = ae + 16
	if aK == 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = base.I64_extend_i32_u(aK) | -489626271744
	goto W
db:
	fm = *(*int64)(unsafe.Add(a, uint32(c)+336))
	if uint64(fm) <= 18446743536838639615 {
		goto dg
	}
	m.StepsLeft = b - 1
	sQ = Fn1672(m, l0, fY, c+16)
	a = m.M
	b = m.StepsLeft
	if sQ == 0 {
		goto V
	}
	CT = *(*float64)(unsafe.Add(a, uint32(c)+16))
	a0 = CT
dh:
	fZ = 0
	qo = base.I64_reinterpret_f64(a0)
	qp = qo & 9223372036854775807
	qq = 9218868437227405312
	if base.B2i32(base.F64_ge(a0, float64(-2.147483648e+09)) == fZ)|(base.B2i32(qo == int64(-9223372036854775807-1))|base.B2i32(qp == qq)|base.B2i32(uint64(qq) < uint64(qp)))|(base.B2i32(base.F64_le(a0, float64(2.147483647e+09)) == fZ)|base.F64_ne(a0, base.F64_trunc(a0))) == fZ {
		goto di
	}
	if base.F64_ne(a0, a0) != 0 {
		goto dj
	}
	qD = a0
dk:
	*(*float64)(unsafe.Add(a, uint32(c)+336)) = qD
	goto W
dg:
	if uint64(fm) < 18446743528248705024 {
		goto dl
	}
	qC = base.F64_convert_i32_s(base.I32_wrap_i64(fm))
dm:
	a0 = qC
	goto dh
dl:
	qC = base.F64_reinterpret_i64(fm)
	goto dm
di:
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(a0)) | -541165879296
	goto W
dj:
	qD = math.Float64frombits(uint64(0x7ff8000000000000))
	goto dk
dn:
	ta = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[1])))
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+1300))
	aK = tc
	goto e
do:
	s8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	s9 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(s8))) = s9
	aK = 0
	goto e
dd:
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = h1
	*(*int32)(unsafe.Add(a, uint32(ae))) = l0 + 52
	sS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = sS
	m.StepsLeft = b - 1
	sT = Fn6869(m, l0, 3, ae+8)
	a = m.M
	b = m.StepsLeft
	if sT == 0 {
		goto do
	}
	Cp = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	sU = *(*int32)(unsafe.Add(a, uint32(ae)))
	sV = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sV
	bv = Cp
	goto de
dp:
	if uint64(bv) <= 18446743528248705023 {
		goto dq
	}
	if cg <= -493921239041 {
		goto dr
	}
	if cg != -493921239040 {
		goto ds
	}
	*(*uint32)(unsafe.Add(a, uint32(ae)+8)) = uint32(bv)
	*(*int32)(unsafe.Add(a, uint32(ae))) = l0 + 32
	s1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = s1
	m.StepsLeft = b - 1
	s2 = Fn5390(m, l0, ae+8, 10)
	a = m.M
	b = m.StepsLeft
	s3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	s4 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s4
	aK = s2
	goto e
df:
	if cg != -489626271744 {
		goto dp
	}
	aK = base.I32_wrap_i64(bv)
	goto e
dq:
	m.StepsLeft = b - 1
	sX = Fn1790(m, l0, base.F64_reinterpret_i64(bv), 10)
	a = m.M
	b = m.StepsLeft
	aK = sX
	goto e
aB:
	s5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[1])))
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)+2112))
	aK = s7
	goto e
dr:
	if cg == -532575944704 {
		goto dn
	}
	if cg != -515396075520 {
		goto aB
	}
	sY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[1])))
	if base.I32_wrap_i64(bv) != 0 {
		goto dt
	}
	jY = 544
du:
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ+jY)))
	aK = s0
	goto e
dt:
	jY = 1876
	goto du
ds:
	if cg != -485331304448 {
		goto aB
	}
	jZ = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, jZ)
	a = m.M
	b = m.StepsLeft
	aK = jZ
	goto e
A:
	tL = *(*int32)(unsafe.Add(a, uint32(c)+160))
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	if tL != tM {
		goto dv
	}
	kt = jX
dw:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = am
	ku = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ku
	tN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 132
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = tN
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = l0 + 48
	tO = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = tO
	tP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[1])))
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)+448))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = tR
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 120
	ax = c + 128
	ay = c + 140
	dX = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if dX == ku {
		goto t
	}
	kv = *(*int32)(unsafe.Add(a, uint32(dX)))
	tS = *(*int32)(unsafe.Add(a, uint32(kv)))
	f9 = *(*int32)(unsafe.Add(a, uint32(tS)))
	if base.B2i32(f9 == 25515568)|base.B2i32(f9 == 25515592) != 0 {
		goto aC
	}
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(kv)+4)))
	if tT&48 == 0 {
		goto dx
	}
	kx = *(*int32)(unsafe.Add(a, uint32(f9)+8))
	if kx == 0 {
		goto t
	}
	tX = *(*int32)(unsafe.Add(a, uint32(kx)+28))
	if tX == 0 {
		goto t
	}
aC:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c3
	ky = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ky)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	kz = 16
	ga = c + kz
	tY = m.G0
	aq = tY - kz
	m.G0 = aq
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(ga)+8)))
	if kA == ky {
		goto dy
	}
	dY = kA
dz:
	switch dY - 2 {
	case 0:
		bA = c3
		goto g
	default:
	case 3:
		goto dA
	case 7:
		goto dB
	case 11:
		goto dC
	case 15:
		goto dD
	case 19:
		goto dE
	case 23:
		goto dF
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	if 18446743532543672320 <= uint64(bw) {
		cW = base.F64_convert_i32_s(base.I32_wrap_i64(bw))
		goto D
	}
	if uint64(bw) < 18446743528248705024 {
		goto dG
	}
	m.StepsLeft = b - 1
	tg = Fn1672(m, l0, fY, c+16)
	a = m.M
	b = m.StepsLeft
	qE = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if tg == 0 {
		cW = qE
		goto D
	}
	ch = qE
dH:
	qF = float64(0)
	if base.F64_eq(ch, qF) != 0 {
		cW = qF
		goto D
	}
	if base.F64_eq(ch, ch) != 0 {
		goto dI
	}
	qG = float64(0)
dJ:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(ch)&9223372036854775807) {
		cW = qG
		goto D
	}
	cW = base.F64_add(base.F64_trunc(ch), float64(0))
D:
	qH = float64(10)
	if base.F64_lt(cW, qH) != 0 {
		goto dK
	}
	h2 = qH
dL:
	if base.F64_ge(h2, float64(1)) == 0 {
		goto A
	}
	as = c + 144
	aL = base.I32_trunc_sat_f64_u(h2)
	j0 = c + 148
	th = *(*int32)(unsafe.Add(a, uint32(as)+104))
	if th == 1 {
		goto dM
	}
	tm = *(*int32)(unsafe.Add(a, uint32(as)+20))
	j8 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if uint32(tm) < uint32(j8+aL) {
		goto dN
	}
	f1 = j8
dO:
	if aL != 0 {
		goto dP
	}
	kc = f1
dQ:
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = kc + aL
	dU = 1
X:
	if dU != 0 {
		goto A
	}
	ca = l2
	aY = c
	cb = f
	cc = 0
	dD = ah
	cd = W
	ce = X
	cf = l
	goto P
dG:
	ch = base.F64_reinterpret_i64(bw)
	goto dH
dI:
	qG = ch
	goto dJ
dK:
	h2 = cW
	goto dL
dM:
	ti = *(*int32)(unsafe.Add(a, uint32(as)+20))
	j1 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if uint32(ti) < uint32(j1+aL) {
		goto dR
	}
	dT = j1
dS:
	if aL != 0 {
		goto dT
	}
	j7 = dT
dU:
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = j7 + aL
	dU = 1
	goto X
dR:
	m.StepsLeft = b - 1
	tj = Fn1105(m, j0, aL)
	a = m.M
	b = m.StepsLeft
	if tj != 0 {
		tk = *(*int32)(unsafe.Add(a, uint32(as)+16))
		dT = tk
		goto dS
	}
	dU = 0
	goto X
dT:
	j2 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	j3 = j2 + (aL + dT)
	f0 = dT + j2
	j4 = f0 + 1
	if uint32(j4) < uint32(j3) {
		goto dV
	}
	j5 = j4
dW:
	j6 = j5 - f0
	if j6 != 0 {
		goto dX
	}
dY:
	tl = *(*int32)(unsafe.Add(a, uint32(as)+16))
	j7 = tl
	goto dU
dV:
	j5 = j3
	goto dW
dX:
	base.MemoryFill(m, f0, int32(32), j6)
	goto dY
dN:
	m.StepsLeft = b - 1
	tn = Fn1106(m, j0, aL)
	a = m.M
	b = m.StepsLeft
	if tn != 0 {
		to = *(*int32)(unsafe.Add(a, uint32(as)+16))
		f1 = to
		goto dO
	}
	dU = 0
	goto X
dP:
	tp = *(*int32)(unsafe.Add(a, uint32(as)+12))
	j9 = 1
	ka = tp + f1<<(uint(j9)%32)
	f2 = ka
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tq = 32
	*(*uint16)(unsafe.Add(a, uint32(f2))) = uint16(tq)
	kb = f2 + 2
	if uint32(kb) < uint32(ka+aL<<(uint(j9)%32)) {
		f2 = kb
		goto dZ
	}
	tr = *(*int32)(unsafe.Add(a, uint32(as)+16))
	kc = tr
	goto dQ
ao:
	f4 = 0
	af = c + 144
	ke = 10
	kf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if uint32(ke) <= uint32(kf) {
		goto d0
	}
	ai = kf
d1:
	f5 = c + 148
	tt = *(*int32)(unsafe.Add(a, uint32(af)+104))
	if tt != 1 {
		goto aD
	}
	kg = *(*int32)(unsafe.Add(a, uint32(be)))
	if kg&1024 != 0 {
		goto d2
	}
	m.StepsLeft = b - 1
	tA = Fn5134(m, af)
	a = m.M
	b = m.StepsLeft
	if tA != 0 {
		goto aD
	}
	bf = 0
h:
	if bf == 0 {
		ca = l2
		aY = c
		cb = f
		cc = f4
		dD = ah
		cd = W
		ce = X
		cf = l
		goto P
	}
	goto A
d0:
	ai = ke
	goto d1
aD:
	tB = *(*int32)(unsafe.Add(a, uint32(be)+8))
	kk = *(*int32)(unsafe.Add(a, uint32(be)))
	if kk&64 != 0 {
		goto d3
	}
	dV = tB
d4:
	bz = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if kk&1024 != 0 {
		goto d5
	}
	tG = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if uint32(tG) < uint32(ai+bz) {
		goto d6
	}
	kq = bz
d7:
	kr = ai << 1
	if kr != 0 {
		goto d8
	}
d9:
	tK = *(*int32)(unsafe.Add(a, uint32(af)+16))
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = tK + ai
ea:
	bf = 1
	goto h
d2:
	tu = *(*int32)(unsafe.Add(a, uint32(be)+8))
	tv = *(*int32)(unsafe.Add(a, uint32(af)+20))
	kh = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if uint32(tv) < uint32(kh+ai) {
		goto eb
	}
	ki = kh
ec:
	if ai != 0 {
		goto ed
	}
ee:
	tz = *(*int32)(unsafe.Add(a, uint32(af)+16))
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = tz + ai
	bf = 1
	goto h
eb:
	m.StepsLeft = b - 1
	tw = Fn1105(m, f5, ai)
	a = m.M
	b = m.StepsLeft
	if tw != 0 {
		tx = *(*int32)(unsafe.Add(a, uint32(af)+16))
		ki = tx
		goto ec
	}
	bf = 0
	goto h
ed:
	ty = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if kg&64 != 0 {
		goto ef
	}
	kj = tu
eg:
	base.MemoryCopy(m, ty+ki, kj+f4, ai)
	goto ee
ef:
	kj = be + 8
	goto eg
d3:
	dV = be + 8
	goto d4
eh:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	tC = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if uint32(tC-bz) < uint32(ai) {
		goto ei
	}
	kl = bz
ej:
	f6 = kl + ai
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = f6
	if uint32(f6) < uint32(bz) {
		goto eh
	}
	if dV != 0 {
		goto ek
	}
	dW = 1
el:
	km = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if km != 0 {
		goto em
	}
	kn = 2
en:
	ko = bz<<1 + kn
	if uint32(ai) <= 15 {
		goto eo
	}
	m.StepsLeft = b - 1
	Fn315(m, dW, ai, ko, f6-bz)
	a = m.M
	b = m.StepsLeft
	bf = 1
	goto h
ei:
	m.StepsLeft = b - 1
	tD = Fn1106(m, f5, ai)
	a = m.M
	b = m.StepsLeft
	if tD != 0 {
		tE = *(*int32)(unsafe.Add(a, uint32(af)+16))
		kl = tE
		goto ej
	}
	bf = 0
	goto h
ek:
	dW = dV + f4
	goto el
em:
	kn = km
	goto en
eo:
	if ai == 0 {
		goto ep
	}
	f7 = ko
	f8 = dW
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(f8))))
	*(*uint16)(unsafe.Add(a, uint32(f7))) = uint16(tF)
	kp = f8 + 1
	if uint32(kp) < uint32(dW+ai) {
		f7 = f7 + 2
		f8 = kp
		goto eq
	}
	goto ea
ep:
	bf = 1
	goto h
d6:
	m.StepsLeft = b - 1
	tH = Fn1106(m, f5, ai)
	a = m.M
	b = m.StepsLeft
	if tH != 0 {
		tI = *(*int32)(unsafe.Add(a, uint32(af)+16))
		kq = tI
		goto d7
	}
	bf = 0
	goto h
d8:
	tJ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	base.MemoryCopy(m, tJ+kq<<1, dV+0, kr)
	goto d9
dv:
	ks = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+267)) = uint8(ks)
	kt = ks
	goto dw
dx:
	kw = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	tU = *(*int32)(unsafe.Add(a, uint32(kw)))
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+132))
	m.StepsLeft = b - 1
	tW = m.T0[tV].(func(*base.Module, int32, int32) int32)(m, kw, dX)
	a = m.M
	b = m.StepsLeft
	if tW != 0 {
		goto aC
	}
	goto t
er:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = gb
	if gb == 0 {
		fa = l2
		bq = c
		fb = f
		fc = c3
		fd = ah
		fe = W
		ff = X
		fg = l
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = -1
	t7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Cr = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ga | 4
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	t8 = 127
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(t8)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ao
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = Cr
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t7
	kJ = c + 416
	m.StepsLeft = b - 1
	t9 = Fn7000(m, l0, ay, ax, c+32, kJ)
	a = m.M
	b = m.StepsLeft
	ua = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ub = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ua))) = ub
	if t9 == 0 {
		fa = l2
		bq = c
		fb = f
		fc = c3
		fd = ah
		fe = W
		ff = X
		fg = l
		goto C
	}
	uc = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if uc == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	ud = Fn1070(m, kJ, l0, ay, ax)
	a = m.M
	b = m.StepsLeft
	fa = l2
	bq = c
	fb = f
	fc = c3
	fd = ah
	fe = W
	ff = X
	fg = l
	goto C
g:
	tZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+72))
	t1 = *(*int32)(unsafe.Add(a, uint32(t0+56)))
	kB = *(*int32)(unsafe.Add(a, uint32(t1+bA<<2)+876))
	if kB != 0 {
		goto es
	}
	m.StepsLeft = b - 1
	kC = Fn5434(m, l0, dY)
	a = m.M
	b = m.StepsLeft
	kD = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = kD
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = kC
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq + 4
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = kE
	if kC == 0 {
		goto et
	}
	kF = aq + 12
eu:
	t3 = *(*int32)(unsafe.Add(a, uint32(ga)))
	kG = 0
	m.StepsLeft = b - 1
	t4 = Fn1633(m, l0, dY, base.B2i32(t3 != kG), kF, kG)
	a = m.M
	b = m.StepsLeft
	t5 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	t6 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	gb = t4
	kH = t6
	kI = t5
ev:
	*(*int32)(unsafe.Add(a, uint32(kI))) = kH
	m.G0 = aq + 16
	goto er
dA:
	bA = 1
	goto g
dF:
	bA = 6
	goto g
dE:
	bA = 5
	goto g
dD:
	bA = 4
	goto g
dC:
	bA = 3
	goto g
dB:
	bA = 2
	goto g
dy:
	dY = 2
	goto dz
et:
	gb = 0
	kH = kE
	kI = kD
	goto ev
es:
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = kB
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = l0 + 20
	t2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq + 4
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = t2
	kF = aq + 12
	goto eu
c4:
	uh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 24
	ui = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 40
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25361060
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ao
	*(*uint8)(unsafe.Add(a, uint32(c)+104)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = uh
	aM = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ui
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 144
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c + 268
	m.StepsLeft = b - 1
	Fn1445(m, l0, an, c+267)
	a = m.M
	b = m.StepsLeft
	qr = *(*int64)(unsafe.Add(a, uint32(an)))
	if qr&-4294967296 != -498216206336 {
		goto ew
	}
	dZ = 1
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+267)))
	if uk != 0 {
		cN = l2
		aA = c
		dr = l0
		cO = f
		ds = aC
		dt = ay
		du = dZ
		dv = an
		cP = ah
		dw = am
		dx = aj
		dy = ax
		dz = aM
		dA = ao
		dB = aB
		cQ = W
		cR = X
		cS = l
		goto E
	}
	gc = base.I32_wrap_i64(qr)
	ul = *(*int32)(unsafe.Add(a, uint32(gc)))
	kL = *(*int32)(unsafe.Add(a, uint32(ul)))
	um = *(*int32)(unsafe.Add(a, uint32(kL)))
	if um == 25380776 {
		goto ex
	}
	a2 = gc
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kM = *(*int32)(unsafe.Add(a, uint32(a2)))
	un = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+4)))
	if un&48 != 0 {
		goto ez
	}
	kN = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	uo = *(*int32)(unsafe.Add(a, uint32(kN)+4))
	if uo != 25437567 {
		goto eA
	}
	up = *(*int32)(unsafe.Add(a, uint32(a2&-1048576)+4))
	uq = *(*int32)(unsafe.Add(a, uint32(up)+672))
	ur = *(*int32)(unsafe.Add(a, uint32(kM)))
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	if uq == us {
		goto eB
	}
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(kN)+9)))
	if ut != 0 {
		bB = 0
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(a2+16)))
	if at == 0 {
		bB = at
		goto m
	}
	gd = at & -1048576
	uu = *(*int32)(unsafe.Add(a, uint32(gd)))
	if uu != 0 {
		bB = at
		goto m
	}
	kO = gd - -64
	uv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kO+int32(uint32(at)>>6)&16380-256)))))
	kP = int32(uint32(at) >> 3)
	if int32(uint32(uv)>>(uint(kP)%32))&1 != 0 {
		bB = at
		goto m
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(gd)+32))
	uw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kQ)+8))))
	if uw != 0 {
		goto eC
	}
	ux = *(*int32)(unsafe.Add(a, uint32(kQ)+12))
	if ux == 1 {
		bB = at
		goto m
	}
	kR = 1
	kS = kP&131071 + kR
	uy = 0
	uz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kO+int32(uint32(kS)>>3)&32764-256)))))
	if int32(uint32(uz)>>(uint(kS)%32))&kR == uy {
		bB = at
		goto m
	}
	m.StepsLeft = b - 1
	Fn3593(m, at)
	a = m.M
	b = m.StepsLeft
	bB = at
m:
	aN = bB
F:
	if aN != 0 {
		goto eD
	}
eE:
	if aN == 0 {
		goto Y
	}
	uA = *(*int32)(unsafe.Add(a, uint32(aN)))
	kT = *(*int32)(unsafe.Add(a, uint32(uA)))
	uB = *(*int32)(unsafe.Add(a, uint32(kT)))
	if uB != 25380776 {
		goto Y
	}
	d0 = aN
	kU = kT
eF:
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d1 = *(*int32)(unsafe.Add(a, uint32(kU)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(d1)+792))
	*(*int32)(unsafe.Add(a, uint32(d1)+792)) = uC + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = d1
	uD = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = uD
	uE = m.G0
	cm = uE - 16
	m.G0 = cm
	uF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[1])))
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+1504))
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(cm))) = base.I64_extend_i32_u(d0) | -498216206336
	uI = *(*int32)(unsafe.Add(a, uint32(d0)))
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	kV = *(*int32)(unsafe.Add(a, uint32(uK)+20))
	if kV != 0 {
		goto eG
	}
eH:
	m.StepsLeft = b - 1
	uM = Fn7011(m, l0, d0, uH, cm+8)
	a = m.M
	b = m.StepsLeft
	uN = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	c4 = uN
eI:
	m.G0 = cm + 16
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ge
	if ge != 0 {
		goto eJ
	}
	kW = 0
eK:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = kW
	if gf != 0 {
		goto eL
	}
eM:
	if c4 == 0 {
		goto Y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if uQ&16 != 0 {
		bb = c4
		goto aE
	}
	uR = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.StepsLeft = b - 1
	kX = Fn5955(m, c4, uR)
	a = m.M
	b = m.StepsLeft
	if kX != 0 {
		bb = kX
		goto aE
	}
	eO = l2
	eP = c
	eQ = l0
	eR = f
	eS = aC
	eT = ay
	eU = an
	eV = ah
	eW = am
	eX = aj
	eY = ax
	eZ = aM
	e0 = ao
	e1 = aB
	e2 = W
	e3 = X
	e4 = l
Z:
	cN = eO
	aA = eP
	dr = eQ
	cO = eR
	ds = eS
	dt = eT
	du = 0
	dv = eU
	cP = eV
	dw = eW
	dx = eX
	dy = eY
	dz = eZ
	dA = e0
	dB = e1
	cQ = e2
	cR = e3
	cS = e4
E:
	*(*int32)(unsafe.Add(a, uint32(aA)+36)) = 25361060
	A1 = *(*int32)(unsafe.Add(a, uint32(aA)+40))
	A2 = *(*int32)(unsafe.Add(a, uint32(aA)+44))
	*(*int32)(unsafe.Add(a, uint32(A1))) = A2
	ps = *(*int32)(unsafe.Add(a, uint32(aA)+52))
	if dz != ps {
		goto eN
	}
eO:
	A3 = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	A4 = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	*(*int32)(unsafe.Add(a, uint32(A3))) = A4
	if du == 0 {
		p1 = cN
		e9 = aA
		p2 = cO
		p3 = ds
		p4 = cP
		p5 = cQ
		p6 = cR
		p7 = cS
		goto da
	}
	pt = cN
	h = aA
	b8 = dr
	pu = cO
	pv = dt
	e5 = dv
	pw = cP
	px = dw
	py = dx
	pz = dy
	pA = dA
	Z = dB
	pB = cQ
	pC = cR
	pD = cS
	goto c5
ew:
	uj = 9
	*(*uint8)(unsafe.Add(a, uint32(c)+267)) = uint8(uj)
	cN = l2
	aA = c
	dr = l0
	cO = f
	ds = aC
	dt = ay
	du = 1
	dv = an
	cP = ah
	dw = am
	dx = aj
	dy = ax
	dz = aM
	dA = ao
	dB = aB
	cQ = W
	cR = X
	cS = l
	goto E
eP:
	pr = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	A0 = int32(*(*uint8)(unsafe.Add(a, uint32(pr)+112)))
	*(*int32)(unsafe.Add(a, uint32(pr)+16)) = A0
	cN = cy
	aA = aX
	dr = cz
	cO = cA
	ds = dq
	dt = cB
	du = eL
	dv = cC
	cP = cD
	dw = cE
	dx = cF
	dy = cG
	dz = cH
	dA = cI
	dB = cJ
	cQ = cK
	cR = cL
	cS = cM
	goto E
aF:
	cN = pb
	aA = pc
	dr = pd
	cO = pe
	ds = 1
	dt = pf
	du = 0
	dv = pg
	cP = ph
	dw = pi
	dx = pj
	dy = pk
	dz = pl
	dA = pm
	dB = pn
	cQ = po
	cR = pp
	cS = pq
	goto E
G:
	eM = *(*int32)(unsafe.Add(a, uint32(aX)+464))
	o8 = *(*int32)(unsafe.Add(a, uint32(aX)+468))
	if o8 != 0 {
		goto eQ
	}
eR:
	if eM != 44 {
		goto eS
	}
eT:
	if eK == 0 {
		eO = cy
		eP = aX
		eQ = cz
		eR = cA
		eS = dq
		eT = cB
		eU = cC
		eV = cD
		eW = cE
		eX = cF
		eY = cG
		eZ = cH
		e0 = cI
		e1 = cJ
		e2 = cK
		e3 = cL
		e4 = cM
		goto Z
	}
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+267)))
	if AZ != 0 {
		goto eP
	}
	pb = cy
	pc = aX
	pd = cz
	pe = cA
	pf = cB
	pg = cC
	ph = cD
	pi = cE
	pj = cF
	pk = cG
	pl = cH
	pm = cI
	pn = cJ
	po = cK
	pp = cL
	pq = cM
	goto aF
a:
	AX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+452)))
	if AX == 0 {
		cy = n
		aX = j
		eK = o
		cz = p
		cA = q
		dq = r
		cB = s
		eL = t
		cC = u
		cD = v
		cE = w
		cF = x
		cG = y
		cH = z
		cI = A
		cJ = B
		cK = C
		cL = D
		cM = E
		goto G
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(j)+432))
	if o7 == 4 {
		cy = n
		aX = j
		eK = o
		cz = p
		cA = q
		dq = r
		cB = s
		eL = t
		cC = u
		cD = v
		cE = w
		cF = x
		cG = y
		cH = z
		cI = A
		cJ = B
		cK = C
		cL = D
		cM = E
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, o7)
	a = m.M
	b = m.StepsLeft
	cy = n
	aX = j
	eK = o
	cz = p
	cA = q
	dq = r
	cB = s
	eL = t
	cC = u
	cD = v
	cE = w
	cF = x
	cG = y
	cH = z
	cI = A
	cJ = B
	cK = C
	cL = D
	cM = E
	goto G
aG:
	n = F
	j = d
	o = 0
	p = g
	q = G
	r = H
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = P
	z = Q
	A = R
	B = S
	C = T
	D = U
	E = V
	goto a
d:
	n = F
	j = d
	o = base.B2i32(nK != 0)
	p = g
	q = G
	r = H
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = P
	z = Q
	A = R
	B = S
	C = T
	D = U
	E = V
	goto a
eU:
	o6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+267)) = uint8(o6)
	n = l2
	j = c
	o = o6
	p = l0
	q = f
	r = aC
	s = ay
	t = dZ
	u = an
	v = ah
	w = am
	x = aj
	y = ax
	z = aM
	A = ao
	B = aB
	C = W
	D = X
	E = l
	goto a
aE:
	hK = aa + 4
	AF = *(*int32)(unsafe.Add(a, uint32(aa)+104))
	if AF != 1 {
		goto aH
	}
	oU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if oU&1024 != 0 {
		goto eV
	}
	m.StepsLeft = b - 1
	AM = Fn5134(m, aa)
	a = m.M
	b = m.StepsLeft
	if AM != 0 {
		goto aH
	}
	bn = 0
i:
	if bn == 0 {
		eO = l2
		eP = c
		eQ = l0
		eR = f
		eS = aC
		eT = ay
		eU = an
		eV = ah
		eW = am
		eX = aj
		eY = ax
		eZ = aM
		e0 = ao
		e1 = aB
		e2 = W
		e3 = X
		e4 = l
		goto Z
	}
	pb = l2
	pc = c
	pd = l0
	pe = f
	pf = ay
	pg = an
	ph = ah
	pi = am
	pj = aj
	pk = ax
	pl = aM
	pm = ao
	pn = aB
	po = W
	pp = X
	pq = l
	goto aF
Y:
	uS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if uS != 0 {
		goto eW
	}
eX:
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = kY
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = aj
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = 44
	ak = c + 460
	d2 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(d2) <= 24403204 {
		goto eY
	}
eZ:
	gg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if gg&1 != 0 {
		goto e0
	}
	uW = 1
	*(*uint8)(unsafe.Add(a, uint32(gg)+74)) = uint8(uW)
	c6 = 0
H:
	if c6 == 0 {
		cy = l2
		aX = c
		eK = kY
		cz = l0
		cA = f
		dq = aC
		cB = ay
		eL = dZ
		cC = an
		cD = ah
		cE = am
		cF = aj
		cG = ax
		cH = aM
		cI = ao
		cJ = aB
		cK = W
		cL = X
		cM = l
		goto G
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = c7
	lD = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	lE = lD - 16
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+4))
	vv = *(*int32)(unsafe.Add(a, uint32(c7)))
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	if vx == 25358736 {
		goto e1
	}
	lG = lF
e2:
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = lG
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = lF
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = gy
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = lD
	*(*uint8)(unsafe.Add(a, uint32(c)+452)) = uint8(gy)
	vz = *(*int32)(unsafe.Add(a, uint32(c7)))
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*uint8)(unsafe.Add(a, uint32(c)+456)) = uint8(base.B2i32(vB == 25358736))
	m.StepsLeft = b - 1
	vC = Fn1446(m, c7)
	a = m.M
	b = m.StepsLeft
	if vC == gy {
		goto eU
	}
	F = l2
	d = c
	g = l0
	G = f
	au = c + 420
	a3 = 0
	H = aC
	I = ay
	J = dZ
	K = an
	L = ah
	N = am
	O = aj
	P = ax
	Q = aM
	R = ao
	S = aB
	T = W
	U = X
	V = l
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 == 0 {
		goto e3
	}
e4:
	gA = *(*int32)(unsafe.Add(a, uint32(d)+424))
	vM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+452)))
	if vM == 0 {
		goto e5
	}
	hh = gA
	no = a3
e6:
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(d)+448)))
	if ym != 0 {
		goto I
	}
	np = *(*int32)(unsafe.Add(a, uint32(d)+428))
	if np == hh {
		goto I
	}
	dj = np
	nq = hh
	cu = no
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+1260))))
	if yn&8 == 0 {
		goto e8
	}
e9:
	yp = 12
	*(*uint8)(unsafe.Add(a, uint32(d)+267)) = uint8(yp)
	n = F
	j = d
	o = 1
	p = g
	q = G
	r = H
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = P
	z = Q
	A = R
	B = S
	C = T
	D = U
	E = V
	goto a
ex:
	d0 = gc
	kU = kL
	goto eF
ez:
	aN = a2
	goto F
eA:
	aN = a2
	goto F
eB:
	aN = a2
	goto F
eC:
	m.StepsLeft = b - 1
	Fn3537(m, at)
	a = m.M
	b = m.StepsLeft
	aN = at
	goto F
eD:
	if a2 != aN {
		a2 = aN
		goto ey
	}
	goto eE
eG:
	uL = *(*int32)(unsafe.Add(a, uint32(kV)+12))
	if uL != 0 {
		c4 = 0
		goto eI
	}
	goto eH
eJ:
	uO = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	kW = uO
	goto eK
eL:
	uP = *(*int32)(unsafe.Add(a, uint32(gf)+792))
	*(*int32)(unsafe.Add(a, uint32(gf)+792)) = uP - 1
	goto eM
eW:
	m.StepsLeft = b - 1
	uT = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if uT == 0 {
		eO = l2
		eP = c
		eQ = l0
		eR = f
		eS = aC
		eT = ay
		eU = an
		eV = ah
		eW = am
		eX = aj
		eY = ax
		eZ = aM
		e0 = ao
		e1 = aB
		e2 = W
		e3 = X
		e4 = l
		goto Z
	}
	goto eX
fa:
	k2 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gh = 44
	k3 = base.I32_div_u_s(int32(1)<<(uint(k0)%32), gh)
	bC = k3 * gh
	m.StepsLeft = b - 1
	d3 = Fn1061(m, bC)
	a = m.M
	b = m.StepsLeft
	if k2 == gh {
		goto fb
	}
	if d3 != 0 {
		goto fc
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if gn&1 == 0 {
		goto fd
	}
	gp = 0
	gq = gn & -2
	ve = *(*int32)(unsafe.Add(a, uint32(gq)+112))
	vf = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(vf+172)))
	vh = *(*int32)(unsafe.Add(a, uint32(vg)+112))
	vi = *(*int32)(unsafe.Add(a, uint32(vh)+968))
	if vi != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn3511(m, ve+832)
	a = m.M
	b = m.StepsLeft
	switch gp {
	case 0:
		goto fe
	case 1:
		goto ff
	case 2:
		goto fg
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
eY:
	kZ = d2 * 44
	k0 = (0 - base.I32_clz(kZ+835)) & 31
	if 5 < uint32(k0) {
		goto fa
	}
	goto eZ
e0:
	cn = gg & -2
	if cn != 0 {
		goto fh
	}
fi:
	c6 = 0
	goto H
fh:
	uU = *(*int32)(unsafe.Add(a, uint32(cn)+160))
	k1 = 1
	*(*int32)(unsafe.Add(a, uint32(cn)+160)) = uU + k1
	m.StepsLeft = b - 1
	Fn1069(m, cn, 129, 0)
	a = m.M
	b = m.StepsLeft
	uV = *(*int32)(unsafe.Add(a, uint32(cn)+160))
	*(*int32)(unsafe.Add(a, uint32(cn)+160)) = uV - k1
	goto fi
ab:
	c6 = gx
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = k3
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ee
	gx = 1
	goto ab
fb:
	if d3 == 0 {
		goto fj
	}
	gm = 44
	k5 = d2
	k6 = kZ
	c5 = d3
fk:
	if k5 == 0 {
		ee = c5
		goto J
	}
	d5 = 0
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = d5 + c5
	aO = gm + d5
	u7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = u7
	k7 = 36
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(aO+k7))))
	*(*uint8)(unsafe.Add(a, uint32(bg+k7))) = uint8(k8)
	k9 = 4
	d6 = aO + k9
	d7 = bg + k9
	if k8 == 0 {
		goto fm
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	*(*int32)(unsafe.Add(a, uint32(d7)+8)) = u8
	Cu = *(*int64)(unsafe.Add(a, uint32(d6)))
	*(*int64)(unsafe.Add(a, uint32(d7))) = Cu
	la = 20
	lb = aO + la
	Cv = *(*int64)(unsafe.Add(a, uint32(lb)))
	*(*int64)(unsafe.Add(a, uint32(bg+la))) = Cv
	lc = aO + 16
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	if ld != 4 {
		goto fn
	}
fo:
	*(*int32)(unsafe.Add(a, uint32(bg+16))) = ld
	lf = 28
	u9 = *(*int32)(unsafe.Add(a, uint32(aO+lf)))
	*(*int32)(unsafe.Add(a, uint32(bg+lf))) = u9
	lg = 32
	va = int32(*(*uint16)(unsafe.Add(a, uint32(aO+lg))))
	*(*uint16)(unsafe.Add(a, uint32(bg+lg))) = uint16(va)
fp:
	lh = 40
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(aO+lh))))
	*(*uint8)(unsafe.Add(a, uint32(bg+lh))) = uint8(vb)
	li = 44
	if uint32(aO+li) < uint32(gm+k6) {
		d5 = d5 + li
		goto fl
	}
	lj = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if lj == 0 {
		ee = c5
		goto J
	}
	lk = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	d8 = lk
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(d8+36))))
	if vc == 0 {
		goto aI
	}
	ll = *(*int32)(unsafe.Add(a, uint32(d8+16)))
	if ll == 4 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn1062(m, ll)
	a = m.M
	b = m.StepsLeft
aI:
	lm = d8 + 44
	if uint32(lm) < uint32(lk+lj*44) {
		d8 = lm
		goto fq
	}
	ee = c5
	goto J
fj:
	gi = *(*int32)(unsafe.Add(a, uint32(ak)))
	if gi&1 == 0 {
		goto fr
	}
	gj = 0
	gk = gi & -2
	uY = *(*int32)(unsafe.Add(a, uint32(gk)+112))
	uZ = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ+172)))
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)+112))
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)+968))
	if u2 != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn3511(m, uY+832)
	a = m.M
	b = m.StepsLeft
	switch gj {
	case 0:
		goto fs
	case 1:
		goto ft
	case 2:
		goto fu
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
fr:
	uX = 1
	*(*uint8)(unsafe.Add(a, uint32(gi)+73)) = uint8(uX)
	c6 = 0
	goto H
fv:
	if gl == 0 {
		gx = gj
		goto ab
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	u6 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gm = u6
	k5 = k4
	k6 = k4 * 44
	c5 = gl
	goto fk
aJ:
	goto fv
ac:
	gl = 0
	goto aJ
ad:
	if d4 != 0 {
		gl = d4
		goto aJ
	}
	if gk == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn6684(m, gk)
	a = m.M
	b = m.StepsLeft
	goto ac
fs:
	m.StepsLeft = b - 1
	u5 = Fn1061(m, bC)
	a = m.M
	b = m.StepsLeft
	d4 = u5
	goto ad
fu:
	m.StepsLeft = b - 1
	u4 = Fn1064(m, gj, bC)
	a = m.M
	b = m.StepsLeft
	d4 = u4
	goto ad
ft:
	m.StepsLeft = b - 1
	u3 = Fn1063(m, bC, 1)
	a = m.M
	b = m.StepsLeft
	d4 = u3
	goto ad
fm:
	Cs = *(*int64)(unsafe.Add(a, uint32(d6)+8))
	*(*int64)(unsafe.Add(a, uint32(d7)+8)) = Cs
	Ct = *(*int64)(unsafe.Add(a, uint32(d6)))
	*(*int64)(unsafe.Add(a, uint32(d7))) = Ct
	goto fp
fn:
	le = 0
	*(*int32)(unsafe.Add(a, uint32(aO+24))) = le
	*(*int32)(unsafe.Add(a, uint32(lc))) = 4
	*(*int32)(unsafe.Add(a, uint32(lb))) = le
	goto fo
ae:
	m.StepsLeft = b - 1
	Fn1062(m, gw)
	a = m.M
	b = m.StepsLeft
	ee = gt
	goto J
fc:
	gs = k2
	gt = d3
	ln = d2
fw:
	if ln == 0 {
		gw = gs
		goto ae
	}
	ea = 0
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = ea + gt
	aP = gs + ea
	vo = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = vo
	lo = 36
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(aP+lo))))
	*(*uint8)(unsafe.Add(a, uint32(bh+lo))) = uint8(lp)
	lq = 4
	eb = aP + lq
	ec = bh + lq
	if lp == 0 {
		goto fy
	}
	vp = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	*(*int32)(unsafe.Add(a, uint32(ec)+8)) = vp
	Cy = *(*int64)(unsafe.Add(a, uint32(eb)))
	*(*int64)(unsafe.Add(a, uint32(ec))) = Cy
	lr = 20
	ls = aP + lr
	Cz = *(*int64)(unsafe.Add(a, uint32(ls)))
	*(*int64)(unsafe.Add(a, uint32(bh+lr))) = Cz
	lt = aP + 16
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	if lu != 4 {
		goto fz
	}
fA:
	*(*int32)(unsafe.Add(a, uint32(bh+16))) = lu
	lw = 28
	vq = *(*int32)(unsafe.Add(a, uint32(aP+lw)))
	*(*int32)(unsafe.Add(a, uint32(bh+lw))) = vq
	lx = 32
	vr = int32(*(*uint16)(unsafe.Add(a, uint32(aP+lx))))
	*(*uint16)(unsafe.Add(a, uint32(bh+lx))) = uint16(vr)
fB:
	ly = 40
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(aP+ly))))
	*(*uint8)(unsafe.Add(a, uint32(bh+ly))) = uint8(vs)
	gu = 44
	gv = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	lA = gv + lz*gu
	if uint32(aP+gu) < uint32(lA) {
		ea = ea + gu
		goto fx
	}
	if lz == 0 {
		goto fC
	}
	ed = gv
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(ed+36))))
	if vt == 0 {
		goto aK
	}
	lB = *(*int32)(unsafe.Add(a, uint32(ed+16)))
	if lB == 4 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn1062(m, lB)
	a = m.M
	b = m.StepsLeft
aK:
	lC = ed + 44
	if uint32(lC) < uint32(lA) {
		ed = lC
		goto fD
	}
	vu = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gw = vu
	goto ae
fd:
	vd = 1
	*(*uint8)(unsafe.Add(a, uint32(gn)+73)) = uint8(vd)
	c6 = 0
	goto H
fE:
	if gr == 0 {
		gx = gp
		goto ab
	}
	vm = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	vn = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	gs = vm
	gt = gr
	ln = vn
	goto fw
aL:
	goto fE
aa:
	gr = 0
	goto aL
af:
	if d9 != 0 {
		gr = d9
		goto aL
	}
	if gq == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn6684(m, gq)
	a = m.M
	b = m.StepsLeft
	goto aa
fe:
	m.StepsLeft = b - 1
	vl = Fn1061(m, bC)
	a = m.M
	b = m.StepsLeft
	d9 = vl
	goto af
fg:
	m.StepsLeft = b - 1
	vk = Fn1064(m, gp, bC)
	a = m.M
	b = m.StepsLeft
	d9 = vk
	goto af
ff:
	m.StepsLeft = b - 1
	vj = Fn1063(m, bC, 1)
	a = m.M
	b = m.StepsLeft
	d9 = vj
	goto af
fy:
	Cw = *(*int64)(unsafe.Add(a, uint32(eb)+8))
	*(*int64)(unsafe.Add(a, uint32(ec)+8)) = Cw
	Cx = *(*int64)(unsafe.Add(a, uint32(eb)))
	*(*int64)(unsafe.Add(a, uint32(ec))) = Cx
	goto fB
fz:
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(aP+24))) = lv
	*(*int32)(unsafe.Add(a, uint32(lt))) = 4
	*(*int32)(unsafe.Add(a, uint32(ls))) = lv
	goto fA
fC:
	gw = gv
	goto ae
e1:
	vy = *(*int32)(unsafe.Add(a, uint32(lE)+12))
	lG = vy
	goto e2
fF:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
fG:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+456)))
	if vD != 0 {
		goto fH
	}
	gz = 123
fI:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	lH = aQ + 4
	lI = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	ef = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	vE = *(*int32)(unsafe.Add(a, uint32(aQ)+104))
	if vE == 1 {
		goto fJ
	}
	if ef == lI {
		goto fK
	}
	lK = ef
fL:
	vK = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	*(*uint16)(unsafe.Add(a, uint32(vK+lK<<1))) = uint16(gz)
fM:
	vL = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = vL + 1
	goto e4
fH:
	gz = 91
	goto fI
fJ:
	if ef == lI {
		goto fN
	}
	lJ = ef
fO:
	vH = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	*(*uint8)(unsafe.Add(a, uint32(lJ+vH))) = uint8(gz)
	goto fM
fN:
	m.StepsLeft = b - 1
	vF = Fn1105(m, lH, 1)
	a = m.M
	b = m.StepsLeft
	if vF != 0 {
		vG = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
		lJ = vG
		goto fO
	}
	n = F
	j = d
	o = 0
	p = g
	q = G
	r = H
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = P
	z = Q
	A = R
	B = S
	C = T
	D = U
	E = V
	goto a
fK:
	m.StepsLeft = b - 1
	vI = Fn1106(m, lH, 1)
	a = m.M
	b = m.StepsLeft
	if vI != 0 {
		vJ = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
		lK = vJ
		goto fL
	}
	n = F
	j = d
	o = 0
	p = g
	q = G
	r = H
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = P
	z = Q
	A = R
	B = S
	C = T
	D = U
	E = V
	goto a
aM:
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+456)))
	if Ap != 0 {
		goto fP
	}
	hI = 125
fQ:
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	oE = aW + 4
	oF = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	Aq = *(*int32)(unsafe.Add(a, uint32(aW)+104))
	if Aq == 1 {
		goto fR
	}
	if eF == oF {
		goto fS
	}
	oH = eF
fT:
	Aw = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*uint16)(unsafe.Add(a, uint32(Aw+oH<<1))) = uint16(hI)
fU:
	oI = 1
	Ax = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = Ax + oI
	hJ = *(*int32)(unsafe.Add(a, uint32(Y)+468))
	if hJ == 0 {
		n = bQ
		j = Y
		o = oI
		p = bR
		q = bS
		r = bT
		s = bU
		t = bV
		u = bW
		v = bX
		w = bY
		x = bZ
		y = b0
		z = b1
		A = b2
		B = b3
		C = b4
		D = b5
		E = b6
		goto a
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(Y)+464))
	oK = 44
	ba = oJ + hJ*oK
	Ay = *(*int32)(unsafe.Add(a, uint32(ba-oK)))
	*(*int32)(unsafe.Add(a, uint32(Y)+416)) = Ay
	Az = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+452)))
	if Az == 0 {
		goto aN
	}
	oL = *(*int32)(unsafe.Add(a, uint32(Y)+432))
	if oL == 4 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn1062(m, oL)
	a = m.M
	b = m.StepsLeft
aN:
	eG = ba - 40
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(ba-8))))
	*(*uint8)(unsafe.Add(a, uint32(Y)+452)) = uint8(oM)
	if oM == 0 {
		goto fV
	}
	AA = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = AA
	CR = *(*int64)(unsafe.Add(a, uint32(eG)))
	*(*int64)(unsafe.Add(a, uint32(bm))) = CR
	oN = ba - 24
	CS = *(*int64)(unsafe.Add(a, uint32(oN)))
	*(*int64)(unsafe.Add(a, uint32(Y)+436)) = CS
	oO = ba - 28
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	if oP != 4 {
		goto fW
	}
fX:
	*(*int32)(unsafe.Add(a, uint32(Y)+432)) = oP
	AB = *(*int32)(unsafe.Add(a, uint32(ba-16)))
	*(*int32)(unsafe.Add(a, uint32(Y)+444)) = AB
	AC = int32(*(*uint16)(unsafe.Add(a, uint32(ba-12))))
	*(*uint16)(unsafe.Add(a, uint32(Y)+448)) = uint16(AC)
fY:
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(ba-4))))
	*(*uint8)(unsafe.Add(a, uint32(Y)+456)) = uint8(AD)
	eH = 1
	oR = hJ - eH
	*(*int32)(unsafe.Add(a, uint32(Y)+468)) = oR
	oS = oJ + oR*44
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(oS)+36)))
	if AE == 0 {
		F = bQ
		d = Y
		g = bR
		G = bS
		au = bm
		a3 = eH
		H = bT
		I = bU
		J = bV
		K = bW
		L = bX
		N = bY
		O = bZ
		P = b0
		Q = b1
		R = b2
		S = b3
		T = b4
		U = b5
		V = b6
		goto w
	}
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+16))
	if oT == 4 {
		F = bQ
		d = Y
		g = bR
		G = bS
		au = bm
		a3 = eH
		H = bT
		I = bU
		J = bV
		K = bW
		L = bX
		N = bY
		O = bZ
		P = b0
		Q = b1
		R = b2
		S = b3
		T = b4
		U = b5
		V = b6
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, oT)
	a = m.M
	b = m.StepsLeft
	F = bQ
	d = Y
	g = bR
	G = bS
	au = bm
	a3 = eH
	H = bT
	I = bU
	J = bV
	K = bW
	L = bX
	N = bY
	O = bZ
	P = b0
	Q = b1
	R = b2
	S = b3
	T = b4
	U = b5
	V = b6
	goto w
e5:
	vN = *(*int32)(unsafe.Add(a, uint32(d)+432))
	if vN != gA {
		goto fZ
	}
	mR = a3
f0:
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+456)))
	if xK == 0 {
		goto f1
	}
f2:
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+452)))
	if yk == 0 {
		bQ = F
		Y = d
		bR = g
		bS = G
		bm = au
		bT = H
		bU = I
		bV = J
		bW = K
		bX = L
		bY = N
		bZ = O
		b0 = P
		b1 = Q
		b2 = R
		b3 = S
		b4 = T
		b5 = U
		b6 = V
		goto aM
	}
	yl = *(*int32)(unsafe.Add(a, uint32(d)+424))
	hh = yl
	no = mR
	goto e6
fZ:
	bD = gA
	gB = a3
f3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+1260))))
	if vO&8 == 0 {
		goto f4
	}
f5:
	vQ = 12
	*(*uint8)(unsafe.Add(a, uint32(d)+267)) = uint8(vQ)
	n = F
	j = d
	o = 1
	p = g
	q = G
	r = H
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = P
	z = Q
	A = R
	B = S
	C = T
	D = U
	E = V
	goto a
f6:
	mR = gW
	goto f0
f7:
	*(*int32)(unsafe.Add(a, uint32(d)+424)) = bD + 1
	vR = *(*int32)(unsafe.Add(a, uint32(d)+428))
	if uint32(bD) < uint32(vR) {
		goto f8
	}
	qs = -523986010112
f9:
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = qs
	m.StepsLeft = b - 1
	Fn1445(m, g, d+408, d+267)
	a = m.M
	b = m.StepsLeft
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+267)))
	co = base.B2i32(lL != 0)
	if lL != 0 {
		n = F
		j = d
		o = co
		p = g
		q = G
		r = H
		s = I
		t = J
		u = K
		v = L
		w = N
		x = O
		y = P
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = V
		goto a
	}
	qt = *(*int64)(unsafe.Add(a, uint32(d)+408))
	qu = int64(uint64(qt+523986010112) >> 32)
	if 9 < uint64(qu) {
		goto x
	}
	switch base.I32_wrap_i64(qu) - 1 {
	case 0, 1, 2, 4, 6, 7:
		goto x
	default:
	case 5:
		goto ga
	}
ag:
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+456)))
	if vZ != 1 {
		gW = gB
		goto gb
	}
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = -523986010112
x:
	if gB != 0 {
		goto gc
	}
gd:
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+456)))
	if wa == 0 {
		goto ge
	}
gf:
	qv = *(*int64)(unsafe.Add(a, uint32(d)+408))
	if qv&-4294967296 == -498216206336 {
		goto gg
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mP = d + 408
	cU = *(*int64)(unsafe.Add(a, uint32(mP)))
	dG = cU & -4294967296
	if dG != -532575944704 {
		goto gh
	}
	m.StepsLeft = b - 1
	xI = Fn1158(m, bH, 8480040)
	a = m.M
	b = m.StepsLeft
	bI = xI
n:
	if bI == 0 {
		n = F
		j = d
		o = co
		p = g
		q = G
		r = H
		s = I
		t = J
		u = K
		v = L
		w = N
		x = O
		y = P
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = V
		goto a
	}
gi:
	gW = 1
gb:
	mQ = *(*int32)(unsafe.Add(a, uint32(d)+424))
	xJ = *(*int32)(unsafe.Add(a, uint32(d)+432))
	if mQ != xJ {
		bD = mQ
		gB = gW
		goto f3
	}
	goto f6
f4:
	vP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+1260))))
	if vP&16 == 0 {
		goto f7
	}
	goto f5
f8:
	vS = *(*int32)(unsafe.Add(a, uint32(d)+420))
	CA = *(*int64)(unsafe.Add(a, uint32(vS+bD<<3)))
	qs = CA
	goto f9
ga:
	gC = base.I32_wrap_i64(qt)
	lM = *(*int32)(unsafe.Add(a, uint32(gC)))
	vT = *(*int32)(unsafe.Add(a, uint32(lM)))
	gD = *(*int32)(unsafe.Add(a, uint32(vT)))
	if base.B2i32(gD == 25515568)|base.B2i32(gD == 25515592) != 0 {
		goto ag
	}
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(lM)+4)))
	if vU&48 == 0 {
		goto gj
	}
	lO = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	if lO == 0 {
		goto x
	}
	vY = *(*int32)(unsafe.Add(a, uint32(lO)+28))
	if vY == 0 {
		goto x
	}
	goto ag
gj:
	lN = *(*int32)(unsafe.Add(a, uint32(gC)+8))
	vV = *(*int32)(unsafe.Add(a, uint32(lN)))
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+132))
	m.StepsLeft = b - 1
	vX = m.T0[vW].(func(*base.Module, int32, int32) int32)(m, lN, gC)
	a = m.M
	b = m.StepsLeft
	if vX != 0 {
		goto ag
	}
	goto x
gc:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	lP = aR + 4
	lQ = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	v0 = *(*int32)(unsafe.Add(a, uint32(aR)+104))
	if v0 == 1 {
		goto gk
	}
	if eg == lQ {
		goto gl
	}
	lS = eg
gm:
	v7 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	v8 = 44
	*(*uint16)(unsafe.Add(a, uint32(v7+lS<<1))) = uint16(v8)
gn:
	v9 = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = v9 + 1
	goto gd
gk:
	if eg == lQ {
		goto gp
	}
	lR = eg
gq:
	v3 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	v4 = 44
	*(*uint8)(unsafe.Add(a, uint32(lR+v3))) = uint8(v4)
	goto gn
gp:
	m.StepsLeft = b - 1
	v1 = Fn1105(m, lP, 1)
	a = m.M
	b = m.StepsLeft
	if v1 == 0 {
		n = F
		j = d
		o = co
		p = g
		q = G
		r = H
		s = I
		t = J
		u = K
		v = L
		w = N
		x = O
		y = P
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = V
		goto a
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	lR = v2
	goto gq
gl:
	m.StepsLeft = b - 1
	v5 = Fn1106(m, lP, 1)
	a = m.M
	b = m.StepsLeft
	if v5 == 0 {
		n = F
		j = d
		o = co
		p = g
		q = G
		r = H
		s = I
		t = J
		u = K
		v = L
		w = N
		x = O
		y = P
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = V
		goto a
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	lS = v6
	goto gm
ge:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = 0
	lT = 0
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = lT
	bE = d + 360
	lU = d + 476
	lV = d + 371
	if lT <= bD {
		goto gr
	}
	wb = 45
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(wb)
	eh = 0 - bD
	gE = d + 361
gs:
	lW = lV - gE
	if lW <= 9 {
		goto gt
	}
gu:
	m.StepsLeft = b - 1
	wd = Fn622(m, gE, eh)
	a = m.M
	b = m.StepsLeft
	gF = wd
gv:
	we = 0
	*(*uint8)(unsafe.Add(a, uint32(gF))) = uint8(we)
	if lU != 0 {
		goto gw
	}
gx:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+476))
	gG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+112)))
	cp = aS + (gG - lZ) + 3
	if uint32(cp) <= 1073741822 {
		goto gy
	}
gz:
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if cq != 0 {
		goto gA
	}
gB:
	n = F
	j = d
	o = 0
	p = g
	q = G
	r = H
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = P
	z = Q
	A = R
	B = S
	C = T
	D = U
	E = V
	goto a
gr:
	eh = bD
	gE = bE
	goto gs
gt:
	lX = 1
	lY = int32(uint32((32-base.I32_clz(eh|lX))*1233) >> 12)
	wc = *(*int32)(unsafe.Add(a, uint32(lY<<2)+uint32(_consts[2])))
	if lW < lY-base.B2i32(uint32(eh) < uint32(wc))+lX {
		gF = lV
		goto gv
	}
	goto gu
gw:
	*(*int32)(unsafe.Add(a, uint32(lU))) = gF - bE
	goto gx
gC:
	wi = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if uint32(wi) < uint32(cp) {
		goto gD
	}
gE:
	if uint32(gH) < uint32(cp) {
		goto gF
	}
	c8 = gH
gG:
	l4 = i + 4
	l5 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	wj = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if wj == 1 {
		goto gH
	}
	if uint32(c8) <= uint32(l5) {
		goto ah
	}
	m.StepsLeft = b - 1
	wl = Fn1106(m, l4, c8-gG)
	a = m.M
	b = m.StepsLeft
	if wl == 0 {
		goto aG
	}
ah:
	l6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	l7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	wm = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if wm == 1 {
		goto gI
	}
	wo = 34
	*(*uint16)(unsafe.Add(a, uint32(l7+l6<<1))) = uint16(wo)
gJ:
	wp = *(*int32)(unsafe.Add(a, uint32(i)+16))
	l8 = 1
	c9 = wp + l8
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c9
	wq = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if wq == l8 {
		goto gK
	}
	l9 = c9 + aS
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l9
	if uint32(l9) < uint32(c9) {
		goto fF
	}
	ma = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ma != 0 {
		goto gL
	}
	mb = 2
gM:
	mc = c9<<1 + mb
	if uint32(aS) <= 15 {
		goto gN
	}
	m.StepsLeft = b - 1
	Fn316(m, bE, aS, mc, aS)
	a = m.M
	b = m.StepsLeft
ai:
	me = *(*int32)(unsafe.Add(a, uint32(i)+16))
	mf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	wu = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if wu == 1 {
		goto gO
	}
	ww = 34
	*(*uint16)(unsafe.Add(a, uint32(mf+me<<1))) = uint16(ww)
gP:
	wx = *(*int32)(unsafe.Add(a, uint32(i)+16))
	mg = 1
	gK = wx + mg
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = gK
	mh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	wy = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if wy == mg {
		goto gQ
	}
	wA = 58
	*(*uint16)(unsafe.Add(a, uint32(mh+gK<<1))) = uint16(wA)
gR:
	wB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = wB + 1
	goto gf
gy:
	gH = cp + lZ
	wf = base.B2i32(uint32(gH) < uint32(cp))
	if wf == 0 {
		goto gC
	}
	goto gz
gA:
	wg = *(*int32)(unsafe.Add(a, uint32(cq)+160))
	l3 = 1
	*(*int32)(unsafe.Add(a, uint32(cq)+160)) = wg + l3
	m.StepsLeft = b - 1
	Fn1069(m, cq, 129, 0)
	a = m.M
	b = m.StepsLeft
	wh = *(*int32)(unsafe.Add(a, uint32(cq)+160))
	*(*int32)(unsafe.Add(a, uint32(cq)+160)) = wh - l3
	goto gB
gD:
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = cp
	goto gE
gF:
	c8 = 0
	goto gG
gH:
	if uint32(c8) <= uint32(l5) {
		goto ah
	}
	m.StepsLeft = b - 1
	wk = Fn1105(m, l4, c8-gG)
	a = m.M
	b = m.StepsLeft
	if wk != 0 {
		goto ah
	}
	goto aG
gI:
	wn = 34
	*(*uint8)(unsafe.Add(a, uint32(l6+l7))) = uint8(wn)
	goto gJ
gK:
	if aS != 0 {
		goto gS
	}
gT:
	ws = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ws + aS
	goto ai
gS:
	wr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	base.MemoryCopy(m, wr+c9, bE, aS)
	goto gT
gL:
	mb = ma
	goto gM
gN:
	if aS == 0 {
		goto ai
	}
	gI = bE
	gJ = mc
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	*(*uint16)(unsafe.Add(a, uint32(gJ))) = uint16(wt)
	md = gI + 1
	if uint32(md) < uint32(bE+aS) {
		gI = md
		gJ = gJ + 2
		goto gU
	}
	goto ai
gO:
	wv = 34
	*(*uint8)(unsafe.Add(a, uint32(me+mf))) = uint8(wv)
	goto gP
gQ:
	wz = 58
	*(*uint8)(unsafe.Add(a, uint32(gK+mh))) = uint8(wz)
	goto gR
gg:
	gL = base.I32_wrap_i64(qv)
	wC = *(*int32)(unsafe.Add(a, uint32(gL)))
	mi = *(*int32)(unsafe.Add(a, uint32(wC)))
	wD = *(*int32)(unsafe.Add(a, uint32(mi)))
	if wD == 25380776 {
		goto gV
	}
	a4 = gL
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mj = *(*int32)(unsafe.Add(a, uint32(a4)))
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(mj)+4)))
	if wE&48 != 0 {
		goto gX
	}
	mk = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	wF = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	if wF != 25437567 {
		goto gY
	}
	wG = *(*int32)(unsafe.Add(a, uint32(a4&-1048576)+4))
	wH = *(*int32)(unsafe.Add(a, uint32(wG)+672))
	wI = *(*int32)(unsafe.Add(a, uint32(mj)))
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	if wH == wJ {
		goto gZ
	}
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(mk)+9)))
	if wK != 0 {
		bF = 0
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(a4+16)))
	if av == 0 {
		bF = av
		goto o
	}
	gM = av & -1048576
	wL = *(*int32)(unsafe.Add(a, uint32(gM)))
	if wL != 0 {
		bF = av
		goto o
	}
	ml = gM - -64
	wM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ml+int32(uint32(av)>>6)&16380-256)))))
	mm = int32(uint32(av) >> 3)
	if int32(uint32(wM)>>(uint(mm)%32))&1 != 0 {
		bF = av
		goto o
	}
	mn = *(*int32)(unsafe.Add(a, uint32(gM)+32))
	wN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mn)+8))))
	if wN != 0 {
		goto g0
	}
	wO = *(*int32)(unsafe.Add(a, uint32(mn)+12))
	if wO == 1 {
		bF = av
		goto o
	}
	mo = 1
	mp = mm&131071 + mo
	wP = 0
	wQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ml+int32(uint32(mp)>>3)&32764-256)))))
	if int32(uint32(wQ)>>(uint(mp)%32))&mo == wP {
		bF = av
		goto o
	}
	m.StepsLeft = b - 1
	Fn3593(m, av)
	a = m.M
	b = m.StepsLeft
	bF = av
o:
	aT = bF
K:
	if aT != 0 {
		goto g1
	}
g2:
	if aT == 0 {
		goto aj
	}
	wR = *(*int32)(unsafe.Add(a, uint32(aT)))
	mq = *(*int32)(unsafe.Add(a, uint32(wR)))
	wS = *(*int32)(unsafe.Add(a, uint32(mq)))
	if wS != 25380776 {
		goto aj
	}
	ei = aT
	mr = mq
g3:
	gN = *(*int32)(unsafe.Add(a, uint32(g)+88))
	ej = *(*int32)(unsafe.Add(a, uint32(mr)+4))
	wT = *(*int32)(unsafe.Add(a, uint32(ej)+792))
	*(*int32)(unsafe.Add(a, uint32(ej)+792)) = wT + 1
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = ej
	wU = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = wU
	wV = m.G0
	cr = wV - 16
	m.G0 = cr
	wW = *(*int32)(unsafe.Add(a, uint32(g)+112))
	wX = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[1])))
	wY = *(*int32)(unsafe.Add(a, uint32(wX)+1504))
	*(*int64)(unsafe.Add(a, uint32(cr)+8)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(cr))) = base.I64_extend_i32_u(ei) | -498216206336
	wZ = *(*int32)(unsafe.Add(a, uint32(ei)))
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	ms = *(*int32)(unsafe.Add(a, uint32(w1)+20))
	if ms != 0 {
		goto g4
	}
g5:
	m.StepsLeft = b - 1
	w3 = Fn7011(m, g, ei, wY, cr+8)
	a = m.M
	b = m.StepsLeft
	w4 = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	da = w4
g6:
	m.G0 = cr + 16
	gO = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = gN
	if gN != 0 {
		goto g7
	}
	mt = 0
g8:
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = mt
	if gO != 0 {
		goto g9
	}
ha:
	if da == 0 {
		goto aj
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if w7&16 == 0 {
		goto hb
	}
	a5 = da
hc:
	gP = ab + 4
	w9 = *(*int32)(unsafe.Add(a, uint32(ab)+104))
	if w9 != 1 {
		goto aO
	}
	mv = *(*int32)(unsafe.Add(a, uint32(a5)))
	if mv&1024 != 0 {
		goto hd
	}
	m.StepsLeft = b - 1
	xg = Fn5134(m, ab)
	a = m.M
	b = m.StepsLeft
	if xg != 0 {
		goto aO
	}
	bi = 0
j:
	if bi != 0 {
		goto gi
	}
	n = F
	j = d
	o = co
	p = g
	q = G
	r = H
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = P
	z = Q
	A = R
	B = S
	C = T
	D = U
	E = V
	goto a
aj:
	gT = *(*int32)(unsafe.Add(a, uint32(d)+468))
	if 19 <= uint32(gT) {
		goto he
	}
	xs = *(*int32)(unsafe.Add(a, uint32(d)+464))
	bj = xs + gT*44
	xt = *(*int32)(unsafe.Add(a, uint32(d)+416))
	*(*int32)(unsafe.Add(a, uint32(bj))) = xt
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+452)))
	*(*uint8)(unsafe.Add(a, uint32(bj)+36)) = uint8(mH)
	em = bj + 4
	if mH == 0 {
		goto hf
	}
	xu = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(em)+8)) = xu
	CD = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(em))) = CD
	CE = *(*int64)(unsafe.Add(a, uint32(d)+436))
	*(*int64)(unsafe.Add(a, uint32(bj)+20)) = CE
	mI = *(*int32)(unsafe.Add(a, uint32(d)+432))
	if mI != 4 {
		goto hg
	}
hh:
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = mI
	xv = *(*int32)(unsafe.Add(a, uint32(d)+444))
	*(*int32)(unsafe.Add(a, uint32(bj)+28)) = xv
	xw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+448)))
	*(*uint16)(unsafe.Add(a, uint32(bj)+32)) = uint16(xw)
hi:
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+456)))
	*(*uint8)(unsafe.Add(a, uint32(bj)+40)) = uint8(xx)
	*(*int32)(unsafe.Add(a, uint32(d)+468)) = gT + 1
	gU = *(*int32)(unsafe.Add(a, uint32(d)+408))
	mJ = *(*int32)(unsafe.Add(a, uint32(gU)+12))
	mK = mJ - 16
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+4))
	xy = *(*int32)(unsafe.Add(a, uint32(gU)))
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	mM = *(*int32)(unsafe.Add(a, uint32(xz)))
	if mM == 25358736 {
		goto hj
	}
	mN = mL
hk:
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = gU
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+452)))
	if xB == 0 {
		goto aP
	}
	mO = *(*int32)(unsafe.Add(a, uint32(d)+432))
	if mO == 4 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn1062(m, mO)
	a = m.M
	b = m.StepsLeft
aP:
	*(*uint8)(unsafe.Add(a, uint32(d)+456)) = uint8(base.B2i32(mM == 25358736))
	*(*int32)(unsafe.Add(a, uint32(d)+432)) = mN
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = mL
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(d)+424)) = gV
	*(*int32)(unsafe.Add(a, uint32(d)+420)) = mJ
	*(*uint8)(unsafe.Add(a, uint32(d)+452)) = uint8(gV)
	a3 = gV
	goto w
gV:
	ei = gL
	mr = mi
	goto g3
gX:
	aT = a4
	goto K
gY:
	aT = a4
	goto K
gZ:
	aT = a4
	goto K
g0:
	m.StepsLeft = b - 1
	Fn3537(m, av)
	a = m.M
	b = m.StepsLeft
	aT = av
	goto K
g1:
	if a4 != aT {
		a4 = aT
		goto gW
	}
	goto g2
g4:
	w2 = *(*int32)(unsafe.Add(a, uint32(ms)+12))
	if w2 != 0 {
		da = 0
		goto g6
	}
	goto g5
g7:
	w5 = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	mt = w5
	goto g8
g9:
	w6 = *(*int32)(unsafe.Add(a, uint32(gO)+792))
	*(*int32)(unsafe.Add(a, uint32(gO)+792)) = w6 - 1
	goto ha
hb:
	w8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.StepsLeft = b - 1
	mu = Fn5955(m, da, w8)
	a = m.M
	b = m.StepsLeft
	if mu == 0 {
		n = F
		j = d
		o = co
		p = g
		q = G
		r = H
		s = I
		t = J
		u = K
		v = L
		w = N
		x = O
		y = P
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = V
		goto a
	}
	a5 = mu
	goto hc
aO:
	xh = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	mz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if mz&64 != 0 {
		goto hl
	}
	ek = xh
hm:
	bG = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if mz&1024 != 0 {
		goto hn
	}
	xm = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if uint32(xm) < uint32(aD+bG) {
		goto ho
	}
	mF = bG
hp:
	mG = aD << 1
	if mG != 0 {
		goto hq
	}
hr:
	xq = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = xq + aD
hs:
	bi = 1
	goto j
hd:
	xa = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	xb = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	mw = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	db = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if uint32(xb) < uint32(mw+db) {
		goto ht
	}
	mx = mw
hu:
	if db != 0 {
		goto hv
	}
hw:
	xf = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = xf + db
	bi = 1
	goto j
ht:
	m.StepsLeft = b - 1
	xc = Fn1105(m, gP, db)
	a = m.M
	b = m.StepsLeft
	if xc != 0 {
		xd = *(*int32)(unsafe.Add(a, uint32(ab)+16))
		mx = xd
		goto hu
	}
	bi = 0
	goto j
hv:
	xe = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if mv&64 != 0 {
		goto hx
	}
	my = xa
hy:
	base.MemoryCopy(m, xe+mx, my, db)
	goto hw
hx:
	my = a5 + 8
	goto hy
hl:
	ek = a5 + 8
	goto hm
hz:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
hn:
	xi = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if uint32(xi-bG) < uint32(aD) {
		goto hA
	}
	mA = bG
hB:
	gQ = mA + aD
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = gQ
	if uint32(gQ) < uint32(bG) {
		goto hz
	}
	if ek != 0 {
		goto hC
	}
	el = 1
hD:
	mB = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if mB != 0 {
		goto hE
	}
	mC = 2
hF:
	mD = bG<<1 + mC
	if uint32(aD) <= 15 {
		goto hG
	}
	m.StepsLeft = b - 1
	Fn315(m, el, aD, mD, gQ-bG)
	a = m.M
	b = m.StepsLeft
	bi = 1
	goto j
hA:
	m.StepsLeft = b - 1
	xj = Fn1106(m, gP, aD)
	a = m.M
	b = m.StepsLeft
	if xj != 0 {
		xk = *(*int32)(unsafe.Add(a, uint32(ab)+16))
		mA = xk
		goto hB
	}
	bi = 0
	goto j
hC:
	el = ek
	goto hD
hE:
	mC = mB
	goto hF
hG:
	if aD == 0 {
		goto hH
	}
	gR = mD
	gS = el
hI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	*(*uint16)(unsafe.Add(a, uint32(gR))) = uint16(xl)
	mE = gS + 1
	if uint32(mE) < uint32(el+aD) {
		gR = gR + 2
		gS = mE
		goto hI
	}
	goto hs
hH:
	bi = 1
	goto j
ho:
	m.StepsLeft = b - 1
	xn = Fn1106(m, gP, aD)
	a = m.M
	b = m.StepsLeft
	if xn != 0 {
		xo = *(*int32)(unsafe.Add(a, uint32(ab)+16))
		mF = xo
		goto hp
	}
	bi = 0
	goto j
hq:
	xp = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	base.MemoryCopy(m, xp+mF<<1, ek, mG)
	goto hr
he:
	xr = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+267)) = uint8(xr)
	n = F
	j = d
	o = 1
	p = g
	q = G
	r = H
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = P
	z = Q
	A = R
	B = S
	C = T
	D = U
	E = V
	goto a
hf:
	CB = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(em)+8)) = CB
	CC = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(em))) = CC
	goto hi
hg:
	*(*int32)(unsafe.Add(a, uint32(d)+440)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+432)) = 4
	goto hh
hj:
	xA = *(*int32)(unsafe.Add(a, uint32(mK)+12))
	mN = xA
	goto hk
gh:
	if dG != -515396075520 {
		goto hJ
	}
	if base.I32_wrap_i64(cU) != 0 {
		goto hK
	}
	m.StepsLeft = b - 1
	xE = Fn1159(m, bH, 8505038)
	a = m.M
	b = m.StepsLeft
	bI = xE
	goto n
hL:
	if uint64(cU) <= 18446743536838639615 {
		goto hM
	}
	if base.B2i32(dG != -506806140928)&base.B2i32(dG != -523986010112) == 0 {
		goto hN
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583396
	base.Wasm_trap_unreachable()
	for {
	}
hJ:
	if dG != -489626271744 {
		goto hL
	}
	m.StepsLeft = b - 1
	xC = Fn1448(m, g, bH, base.I32_wrap_i64(cU))
	a = m.M
	b = m.StepsLeft
	bI = xC
	goto n
hK:
	m.StepsLeft = b - 1
	xD = Fn1158(m, bH, 8500503)
	a = m.M
	b = m.StepsLeft
	bI = xD
	goto n
hM:
	if base.B2i32(uint64(cU&9223372036854775807) <= 9218868437227405311)|base.B2i32(18446743528248705023 < uint64(cU)) != 0 {
		m.StepsLeft = b - 1
		xG = Fn1798(m, mP, bH)
		a = m.M
		b = m.StepsLeft
		bI = xG
		goto n
	}
	m.StepsLeft = b - 1
	xF = Fn1158(m, bH, 8480040)
	a = m.M
	b = m.StepsLeft
	bI = xF
	goto n
hN:
	m.StepsLeft = b - 1
	xH = Fn1158(m, bH, 8480040)
	a = m.M
	b = m.StepsLeft
	bI = xH
	goto n
f1:
	xL = m.G0
	e = xL - 32
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 17179869184
	aE = d + 416
	mS = *(*int32)(unsafe.Add(a, uint32(aE)))
	gX = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = gX
	dc = *(*int32)(unsafe.Add(a, uint32(gX)+16))
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	if dc != 0 {
		goto hO
	}
hP:
	nb = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = nb
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(nb)
L:
	yb = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(yb)
	yc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	yd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	nk = yd
	es = yc
hQ:
	ye = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if es != 4 {
		goto hR
	}
hS:
	yf = int32(*(*uint16)(unsafe.Add(a, uint32(e)+28)))
	yg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+36)))
	if yh == 0 {
		goto aQ
	}
	nl = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if nl == 4 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn1062(m, nl)
	a = m.M
	b = m.StepsLeft
aQ:
	yi = 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+36)) = uint8(yi)
	CF = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(aE)+4)) = CF
	yj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = yj
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = ye
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = nk
	*(*uint16)(unsafe.Add(a, uint32(aE)+32)) = uint16(yf)
	*(*int32)(unsafe.Add(a, uint32(aE)+28)) = yg
	nm = 4
	if es == nm {
		goto hT
	}
	nn = es
hU:
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = nn
	m.G0 = e + 32
	goto f2
aR:
	ya = 4
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(ya)
	goto L
hV:
	ep = dg
	bK = g6
	cs = dh
	hc = g8
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if x4&8 == 0 {
		goto hW
	}
	ne = int32(*(*uint16)(unsafe.Add(a, uint32(bK+cs<<1)+36)))
	if ne&2 == 0 {
		goto ak
	}
	if ne&24 == 0 {
		goto aT
	}
hX:
	x5 = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(x5)
	goto L
hY:
	x3 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(x3)
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = -1
	goto aR
hZ:
	x1 = *(*int32)(unsafe.Add(a, uint32(mS)))
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(x1)+8)))
	if x2&16 != 0 {
		goto hV
	}
	goto L
hO:
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if xM&16 != 0 {
		goto h0
	}
	m4 = dc
	g3 = gX
h1:
	xV = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	m5 = 0
	m6 = m4
	df = g3
	g4 = xV & 15
h2:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	xW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dg = m5
	g6 = m6
	g7 = xW
	g8 = g4
h3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = g6 + g7<<2 + 4
	dh = g7
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dh == g8 {
		goto h5
	}
	xY = *(*int32)(unsafe.Add(a, uint32(df)+4))
	m9 = 48
	if xY&m9 != m9 {
		goto aU
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(g9)))
	if xZ != 2 {
		goto aU
	}
	na = dh + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = na
	g9 = g9 + 4
	dh = na
	goto h4
h0:
	bJ = e + 12
	gY = 0
	mT = dc
	mU = 4
h6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if xN == gY {
		goto h7
	}
	m1 = mT
	g2 = mU
	m2 = gY
h8:
	*(*int32)(unsafe.Add(a, uint32(m2<<2+g2))) = m1
	xS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eo = xS + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eo
	xT = *(*int32)(unsafe.Add(a, uint32(e)))
	de = *(*int32)(unsafe.Add(a, uint32(xT)+36))
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if xU&16 != 0 {
		gY = eo
		mT = de
		mU = g2
		goto h6
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if eo != 0 {
		m5 = eo
		m6 = de
		df = m3
		g4 = 8
		goto h2
	}
	m4 = de
	g3 = m3
	goto h1
h7:
	mV = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if mV != 4 {
		goto h9
	}
	m.StepsLeft = b - 1
	gZ = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if gZ == 0 {
		goto ia
	}
	xO = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	mW = xO << 2
	if mW != 0 {
		goto ib
	}
ic:
	mX = 1
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = mX
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gZ
	dd = mX
M:
	if dd == 0 {
		goto hY
	}
	xP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	xQ = *(*int32)(unsafe.Add(a, uint32(e)))
	xR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m1 = xQ
	g2 = xP
	m2 = xR
	goto h8
aV:
	m.StepsLeft = b - 1
	m0 = Fn1064(m, mV, g1<<2)
	a = m.M
	b = m.StepsLeft
	if m0 == 0 {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = g1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = m0
	dd = 1
	goto M
ie:
	g0 = 1
	mY = 3
	mZ = en << (uint(mY) % 32)
	g1 = en<<(uint(g0)%32) | base.B2i32(uint32(mY) < uint32(g0<<(uint(0-base.I32_clz(mZ-g0))%32)-mZ))
	goto aV
h9:
	en = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if en == 0 {
		g1 = 1
		goto aV
	}
	if uint32(en) <= 268435455 {
		goto ie
	}
	dd = 0
	goto M
ia:
	dd = 0
	goto M
ib:
	base.MemoryCopy(m, gZ, int32(4), mW)
	goto ic
id:
	dd = 0
	goto M
ig:
	x0 = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(x0)
	if dh != -1 {
		goto hZ
	}
	goto aR
h5:
	m7 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = m7
	if dg == m7 {
		goto hP
	}
	ha = dg - 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ha
	m8 = *(*int32)(unsafe.Add(a, uint32(g5-4+dg<<2)))
	*(*int32)(unsafe.Add(a, uint32(e))) = m8
	if ha == 0 {
		goto ih
	}
	hb = 8
ii:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hb
	dg = ha
	g6 = m8
	g7 = 0
	g8 = hb
	goto h3
ih:
	xX = *(*int32)(unsafe.Add(a, uint32(df)+4))
	hb = xX & 15
	goto ii
aU:
	goto ig
ak:
	nf = cs + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = nf
	ct = ep
	eq = bK
	hd = nf
	er = hc
ij:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = eq + hd<<2 + 4
	di = hd
ik:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if di == er {
		goto il
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(df)+4))
	ni = 48
	if x8&ni != ni {
		ep = ct
		bK = eq
		cs = di
		hc = er
		goto aS
	}
	x9 = *(*int32)(unsafe.Add(a, uint32(he)))
	if x9 != 2 {
		ep = ct
		bK = eq
		cs = di
		hc = er
		goto aS
	}
	nj = di + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = nj
	he = he + 4
	di = nj
	goto ik
aT:
	x6 = *(*int32)(unsafe.Add(a, uint32(bK+cs<<2)+4))
	if x6&7 != 4 {
		nk = ep
		es = g5
		goto hQ
	}
	goto ak
hW:
	nc = 2
	nd = *(*int32)(unsafe.Add(a, uint32(bK+cs<<(uint(nc)%32))+44))
	if nd&nc == 0 {
		goto ak
	}
	if nd&24 != 0 {
		goto hX
	}
	goto aT
il:
	ng = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ng
	if ct == ng {
		goto im
	}
	hf = ct - 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = hf
	nh = *(*int32)(unsafe.Add(a, uint32(g5-4+ct<<2)))
	*(*int32)(unsafe.Add(a, uint32(e))) = nh
	if hf == 0 {
		goto in
	}
	hg = 8
io:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hg
	ct = hf
	eq = nh
	hd = 0
	er = hg
	goto ij
im:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto L
in:
	x7 = *(*int32)(unsafe.Add(a, uint32(df)+4))
	hg = x7 & 15
	goto io
hR:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4
	goto hS
hT:
	nn = nm
	goto hU
I:
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+449)))
	*(*uint8)(unsafe.Add(a, uint32(d)+267)) = uint8(oD)
	if oD == 0 {
		bQ = F
		Y = d
		bR = g
		bS = G
		bm = au
		bT = H
		bU = I
		bV = J
		bW = K
		bX = L
		bY = N
		bZ = O
		b0 = P
		b1 = Q
		b2 = R
		b3 = S
		b4 = T
		b5 = U
		b6 = V
		goto aM
	}
	n = F
	j = d
	o = 1
	p = g
	q = G
	r = H
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = P
	z = Q
	A = R
	B = S
	C = T
	D = U
	E = V
	goto a
ip:
	dk = *(*int32)(unsafe.Add(a, uint32(d)+420))
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if yq&8 != 0 {
		goto iq
	}
	ys = *(*int32)(unsafe.Add(a, uint32(dk+dj<<2)+44))
	nr = ys
ir:
	yt = *(*int32)(unsafe.Add(a, uint32(dk+dj<<2)+4))
	ns = dj + 1
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = ns
	yu = *(*int32)(unsafe.Add(a, uint32(d)+432))
	nt = yu - 4
	et = *(*int32)(unsafe.Add(a, uint32(d)+444))
	hi = dk
	hj = ns
	hk = nq
is:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = hj
	hl = hi + hj<<2 + 4
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eu == hk {
		goto iu
	}
	yw = *(*int32)(unsafe.Add(a, uint32(et)+4))
	nx = 48
	if yw&nx != nx {
		goto aW
	}
	yx = *(*int32)(unsafe.Add(a, uint32(hl)))
	if yx != 2 {
		goto aW
	}
	ny = eu + 1
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = ny
	eu = ny
	hl = hl + 4
	goto it
e8:
	yo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+1260))))
	if yo&16 == 0 {
		goto ip
	}
	goto e9
iq:
	yr = int32(*(*uint16)(unsafe.Add(a, uint32(dk+dj<<1)+36)))
	nr = yr
	goto ir
aX:
	ht = int32(uint32(nr) >> 8)
	hu = *(*int32)(unsafe.Add(a, uint32(d)+416))
	yF = *(*int32)(unsafe.Add(a, uint32(hu)))
	yG = *(*int32)(unsafe.Add(a, uint32(yF)+4))
	nI = int32(uint32(yG)>>6) & 31
	if uint32(ht) < uint32(nI) {
		goto iv
	}
	yH = *(*int32)(unsafe.Add(a, uint32(hu)+8))
	nJ = yH + (ht-nI)<<3
iw:
	CG = *(*int64)(unsafe.Add(a, uint32(nJ)))
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = CG
	m.StepsLeft = b - 1
	Fn1445(m, g, d+408, d+267)
	a = m.M
	b = m.StepsLeft
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+267)))
	if nK != 0 {
		goto d
	}
	qw = *(*int64)(unsafe.Add(a, uint32(d)+408))
	qx = int64(uint64(qw+523986010112) >> 32)
	if 9 < uint64(qx) {
		goto y
	}
	switch base.I32_wrap_i64(qx) - 1 {
	case 0, 1, 2, 4, 6, 7:
		goto y
	default:
		do = cu
	case 5:
		goto ix
	}
N:
	Ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+448)))
	if Ao != 0 {
		goto I
	}
	oB = *(*int32)(unsafe.Add(a, uint32(d)+428))
	oC = *(*int32)(unsafe.Add(a, uint32(d)+424))
	if oB != oC {
		dj = oB
		nq = oC
		cu = do
		goto e7
	}
	goto I
al:
	yE = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+448)) = uint8(yE)
	goto aX
iy:
	bL = hi
	cv = eu
	ho = hk
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if yy&8 == 0 {
		goto iz
	}
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(bL+cv<<1)+36)))
	if nB&2 == 0 {
		goto am
	}
	if nB&24 == 0 {
		goto aZ
	}
iA:
	yz = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+449)) = uint8(yz)
	goto al
iu:
	nu = 0
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = nu
	hm = *(*int32)(unsafe.Add(a, uint32(d)+436))
	if hm == nu {
		goto iB
	}
	nv = *(*int32)(unsafe.Add(a, uint32(nt+hm<<2)))
	nw = hm - 1
	*(*int32)(unsafe.Add(a, uint32(d)+436)) = nw
	*(*int32)(unsafe.Add(a, uint32(d)+420)) = nv
	if nw == 0 {
		goto iC
	}
	hn = 8
iD:
	*(*int32)(unsafe.Add(a, uint32(d)+424)) = hn
	hi = nv
	hj = 0
	hk = hn
	goto is
iB:
	*(*int32)(unsafe.Add(a, uint32(d)+424)) = 0
	goto al
iC:
	yv = *(*int32)(unsafe.Add(a, uint32(et)+4))
	hn = yv & 15
	goto iD
aW:
	goto iy
am:
	nC = cv + 1
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = nC
	ev = bL
	hp = nC
	ew = ho
iE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = hp
	hq = ev + hp<<2 + 4
iF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dl == ew {
		goto iG
	}
	yC = *(*int32)(unsafe.Add(a, uint32(et)+4))
	nG = 48
	if yC&nG != nG {
		bL = ev
		cv = dl
		ho = ew
		goto aY
	}
	yD = *(*int32)(unsafe.Add(a, uint32(hq)))
	if yD != 2 {
		bL = ev
		cv = dl
		ho = ew
		goto aY
	}
	nH = dl + 1
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = nH
	dl = nH
	hq = hq + 4
	goto iF
aZ:
	yA = *(*int32)(unsafe.Add(a, uint32(bL+cv<<2)+4))
	if yA&7 != 4 {
		goto aX
	}
	goto am
iz:
	nz = 2
	nA = *(*int32)(unsafe.Add(a, uint32(bL+cv<<(uint(nz)%32))+44))
	if nA&nz == 0 {
		goto am
	}
	if nA&24 != 0 {
		goto iA
	}
	goto aZ
iG:
	nD = 0
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = nD
	hr = *(*int32)(unsafe.Add(a, uint32(d)+436))
	if hr == nD {
		goto iH
	}
	nE = *(*int32)(unsafe.Add(a, uint32(nt+hr<<2)))
	nF = hr - 1
	*(*int32)(unsafe.Add(a, uint32(d)+436)) = nF
	*(*int32)(unsafe.Add(a, uint32(d)+420)) = nE
	if nF == 0 {
		goto iI
	}
	hs = 8
iJ:
	*(*int32)(unsafe.Add(a, uint32(d)+424)) = hs
	ev = nE
	hp = 0
	ew = hs
	goto iE
iH:
	*(*int32)(unsafe.Add(a, uint32(d)+424)) = 0
	goto al
iI:
	yB = *(*int32)(unsafe.Add(a, uint32(et)+4))
	hs = yB & 15
	goto iJ
iv:
	nJ = hu + ht<<3 + 16
	goto iw
y:
	if cu == 0 {
		goto a0
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	nO = az + 4
	cw = *(*int32)(unsafe.Add(a, uint32(az)+16))
	yO = *(*int32)(unsafe.Add(a, uint32(az)+104))
	if yO == 1 {
		goto iK
	}
	yV = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if cw == yV {
		goto iL
	}
	nQ = cw
iM:
	nR = nQ + 1
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = nR
	if uint32(nR) < uint32(cw) {
		goto fG
	}
	nS = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if nS != 0 {
		goto iN
	}
	nT = 2
iO:
	yY = 44
	*(*uint16)(unsafe.Add(a, uint32(cw<<1+nT))) = uint16(yY)
a0:
	yZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	y0 = Fn1448(m, g, yZ, yt)
	a = m.M
	b = m.StepsLeft
	if y0 == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	nU = aU + 4
	nV = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	y1 = *(*int32)(unsafe.Add(a, uint32(aU)+104))
	if y1 == 1 {
		goto iP
	}
	if ex == nV {
		goto iQ
	}
	nX = ex
iR:
	y8 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	y9 = 58
	*(*uint16)(unsafe.Add(a, uint32(y8+nX<<1))) = uint16(y9)
iS:
	za = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = za + 1
	qy = *(*int64)(unsafe.Add(a, uint32(d)+408))
	if qy&-4294967296 == -498216206336 {
		goto iT
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	oA = d + 408
	cV = *(*int64)(unsafe.Add(a, uint32(oA)))
	dH = cV & -4294967296
	if dH != -532575944704 {
		goto iU
	}
	m.StepsLeft = b - 1
	An = Fn1158(m, bO, 8480040)
	a = m.M
	b = m.StepsLeft
	bP = An
p:
	if bP == 0 {
		goto d
	}
iV:
	do = 1
	goto N
ix:
	hv = base.I32_wrap_i64(qw)
	nL = *(*int32)(unsafe.Add(a, uint32(hv)))
	yI = *(*int32)(unsafe.Add(a, uint32(nL)))
	hw = *(*int32)(unsafe.Add(a, uint32(yI)))
	if base.B2i32(hw == 25515568)|base.B2i32(hw == 25515592) != 0 {
		do = cu
		goto N
	}
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(nL)+4)))
	if yJ&48 == 0 {
		goto iW
	}
	nN = *(*int32)(unsafe.Add(a, uint32(hw)+8))
	if nN == 0 {
		goto y
	}
	yN = *(*int32)(unsafe.Add(a, uint32(nN)+28))
	if yN != 0 {
		do = cu
		goto N
	}
	goto y
iW:
	nM = *(*int32)(unsafe.Add(a, uint32(hv)+8))
	yK = *(*int32)(unsafe.Add(a, uint32(nM)))
	yL = *(*int32)(unsafe.Add(a, uint32(yK)+132))
	m.StepsLeft = b - 1
	yM = m.T0[yL].(func(*base.Module, int32, int32) int32)(m, nM, hv)
	a = m.M
	b = m.StepsLeft
	if yM == 0 {
		goto y
	}
	do = cu
	goto N
iK:
	yP = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if uint32(yP) < uint32(cw+1) {
		goto iX
	}
	nP = cw
iY:
	yS = *(*int32)(unsafe.Add(a, uint32(az)+12))
	yT = 44
	*(*uint8)(unsafe.Add(a, uint32(nP+yS))) = uint8(yT)
	yU = *(*int32)(unsafe.Add(a, uint32(az)+16))
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = yU + 1
	goto a0
iX:
	m.StepsLeft = b - 1
	yQ = Fn1105(m, nO, 1)
	a = m.M
	b = m.StepsLeft
	if yQ == 0 {
		goto d
	}
	yR = *(*int32)(unsafe.Add(a, uint32(az)+16))
	nP = yR
	goto iY
iL:
	m.StepsLeft = b - 1
	yW = Fn1106(m, nO, 1)
	a = m.M
	b = m.StepsLeft
	if yW == 0 {
		goto d
	}
	yX = *(*int32)(unsafe.Add(a, uint32(az)+16))
	nQ = yX
	goto iM
iN:
	nT = nS
	goto iO
iP:
	if ex == nV {
		goto iZ
	}
	nW = ex
i0:
	y4 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	y5 = 58
	*(*uint8)(unsafe.Add(a, uint32(nW+y4))) = uint8(y5)
	goto iS
iZ:
	m.StepsLeft = b - 1
	y2 = Fn1105(m, nU, 1)
	a = m.M
	b = m.StepsLeft
	if y2 == 0 {
		goto d
	}
	y3 = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	nW = y3
	goto i0
iQ:
	m.StepsLeft = b - 1
	y6 = Fn1106(m, nU, 1)
	a = m.M
	b = m.StepsLeft
	if y6 == 0 {
		goto d
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	nX = y7
	goto iR
iT:
	hx = base.I32_wrap_i64(qy)
	zb = *(*int32)(unsafe.Add(a, uint32(hx)))
	nY = *(*int32)(unsafe.Add(a, uint32(zb)))
	zc = *(*int32)(unsafe.Add(a, uint32(nY)))
	if zc == 25380776 {
		goto i1
	}
	a6 = hx
i2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	zd = int32(*(*uint8)(unsafe.Add(a, uint32(nZ)+4)))
	if zd&48 != 0 {
		goto i3
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	ze = *(*int32)(unsafe.Add(a, uint32(n0)+4))
	if ze != 25437567 {
		goto i4
	}
	zf = *(*int32)(unsafe.Add(a, uint32(a6&-1048576)+4))
	zg = *(*int32)(unsafe.Add(a, uint32(zf)+672))
	zh = *(*int32)(unsafe.Add(a, uint32(nZ)))
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	if zg == zi {
		goto i5
	}
	zj = int32(*(*uint8)(unsafe.Add(a, uint32(n0)+9)))
	if zj != 0 {
		bM = 0
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(a6+16)))
	if aw == 0 {
		bM = aw
		goto q
	}
	hy = aw & -1048576
	zk = *(*int32)(unsafe.Add(a, uint32(hy)))
	if zk != 0 {
		bM = aw
		goto q
	}
	n1 = hy - -64
	zl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n1+int32(uint32(aw)>>6)&16380-256)))))
	n2 = int32(uint32(aw) >> 3)
	if int32(uint32(zl)>>(uint(n2)%32))&1 != 0 {
		bM = aw
		goto q
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(hy)+32))
	zm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n3)+8))))
	if zm != 0 {
		goto i6
	}
	zn = *(*int32)(unsafe.Add(a, uint32(n3)+12))
	if zn == 1 {
		bM = aw
		goto q
	}
	n4 = 1
	n5 = n2&131071 + n4
	zo = 0
	zp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n1+int32(uint32(n5)>>3)&32764-256)))))
	if int32(uint32(zp)>>(uint(n5)%32))&n4 == zo {
		bM = aw
		goto q
	}
	m.StepsLeft = b - 1
	Fn3593(m, aw)
	a = m.M
	b = m.StepsLeft
	bM = aw
q:
	aV = bM
O:
	if aV != 0 {
		goto i7
	}
i8:
	if aV == 0 {
		goto an
	}
	zq = *(*int32)(unsafe.Add(a, uint32(aV)))
	n6 = *(*int32)(unsafe.Add(a, uint32(zq)))
	zr = *(*int32)(unsafe.Add(a, uint32(n6)))
	if zr != 25380776 {
		goto an
	}
	ey = aV
	n7 = n6
i9:
	hz = *(*int32)(unsafe.Add(a, uint32(g)+88))
	ez = *(*int32)(unsafe.Add(a, uint32(n7)+4))
	zs = *(*int32)(unsafe.Add(a, uint32(ez)+792))
	*(*int32)(unsafe.Add(a, uint32(ez)+792)) = zs + 1
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = ez
	zt = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = zt
	zu = m.G0
	cx = zu - 16
	m.G0 = cx
	zv = *(*int32)(unsafe.Add(a, uint32(g)+112))
	zw = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[1])))
	zx = *(*int32)(unsafe.Add(a, uint32(zw)+1504))
	*(*int64)(unsafe.Add(a, uint32(cx)+8)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(cx))) = base.I64_extend_i32_u(ey) | -498216206336
	zy = *(*int32)(unsafe.Add(a, uint32(ey)))
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	zA = *(*int32)(unsafe.Add(a, uint32(zz)))
	n8 = *(*int32)(unsafe.Add(a, uint32(zA)+20))
	if n8 != 0 {
		goto ja
	}
jb:
	m.StepsLeft = b - 1
	zC = Fn7011(m, g, ey, zx, cx+8)
	a = m.M
	b = m.StepsLeft
	zD = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	dm = zD
jc:
	m.G0 = cx + 16
	hA = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = hz
	if hz != 0 {
		goto jd
	}
	n9 = 0
je:
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = n9
	if hA != 0 {
		goto jf
	}
jg:
	if dm == 0 {
		goto an
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if zG&16 == 0 {
		goto jh
	}
	a7 = dm
ji:
	hB = ac + 4
	zI = *(*int32)(unsafe.Add(a, uint32(ac)+104))
	if zI != 1 {
		goto a1
	}
	ob = *(*int32)(unsafe.Add(a, uint32(a7)))
	if ob&1024 != 0 {
		goto jj
	}
	m.StepsLeft = b - 1
	zP = Fn5134(m, ac)
	a = m.M
	b = m.StepsLeft
	if zP != 0 {
		goto a1
	}
	bk = 0
k:
	if bk != 0 {
		goto iV
	}
	goto d
an:
	hF = *(*int32)(unsafe.Add(a, uint32(d)+468))
	if 19 <= uint32(hF) {
		goto jk
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(d)+464))
	bl = z1 + hF*44
	z2 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	*(*int32)(unsafe.Add(a, uint32(bl))) = z2
	on = int32(*(*uint8)(unsafe.Add(a, uint32(d)+452)))
	*(*uint8)(unsafe.Add(a, uint32(bl)+36)) = uint8(on)
	eC = bl + 4
	if on == 0 {
		goto jl
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(eC)+8)) = z3
	CJ = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(eC))) = CJ
	CK = *(*int64)(unsafe.Add(a, uint32(d)+436))
	*(*int64)(unsafe.Add(a, uint32(bl)+20)) = CK
	oo = *(*int32)(unsafe.Add(a, uint32(d)+432))
	if oo != 4 {
		goto jm
	}
jn:
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = oo
	z4 = *(*int32)(unsafe.Add(a, uint32(d)+444))
	*(*int32)(unsafe.Add(a, uint32(bl)+28)) = z4
	z5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+448)))
	*(*uint16)(unsafe.Add(a, uint32(bl)+32)) = uint16(z5)
jo:
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+456)))
	*(*uint8)(unsafe.Add(a, uint32(bl)+40)) = uint8(z6)
	*(*int32)(unsafe.Add(a, uint32(d)+468)) = hF + 1
	hG = *(*int32)(unsafe.Add(a, uint32(d)+408))
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = hG
	op = *(*int32)(unsafe.Add(a, uint32(hG)+12))
	oq = op - 16
	or = *(*int32)(unsafe.Add(a, uint32(oq)+4))
	z7 = *(*int32)(unsafe.Add(a, uint32(hG)))
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)))
	os = *(*int32)(unsafe.Add(a, uint32(z8)))
	if os == 25358736 {
		goto jp
	}
	ot = or
jq:
	*(*int32)(unsafe.Add(a, uint32(d)+376)) = ot
	*(*int32)(unsafe.Add(a, uint32(d)+372)) = or
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = hH
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = op
	*(*uint8)(unsafe.Add(a, uint32(d)+396)) = uint8(hH)
	*(*uint8)(unsafe.Add(a, uint32(d)+400)) = uint8(base.B2i32(os == 25358736))
	a8 = d + 416
	a9 = d + 360
	Aa = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = Aa
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+36)))
	if Ab == hH {
		goto a2
	}
	ou = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if ou == 4 {
		goto a2
	}
	m.StepsLeft = b - 1
	Fn1062(m, ou)
	a = m.M
	b = m.StepsLeft
a2:
	eD = d + 420
	eE = d + 364
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+36)))
	*(*uint8)(unsafe.Add(a, uint32(a8)+36)) = uint8(ov)
	if ov == 0 {
		goto jr
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	*(*int32)(unsafe.Add(a, uint32(eD)+8)) = Ac
	CN = *(*int64)(unsafe.Add(a, uint32(eE)))
	*(*int64)(unsafe.Add(a, uint32(eD))) = CN
	CO = *(*int64)(unsafe.Add(a, uint32(a9)+20))
	*(*int64)(unsafe.Add(a, uint32(a8)+20)) = CO
	ow = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if ow != 4 {
		goto js
	}
jt:
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = ow
	Ad = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	*(*int32)(unsafe.Add(a, uint32(a8)+28)) = Ad
	Ae = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+32)))
	*(*uint16)(unsafe.Add(a, uint32(a8)+32)) = uint16(Ae)
ju:
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+40)))
	*(*uint8)(unsafe.Add(a, uint32(a8)+40)) = uint8(Af)
	Ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+396)))
	if Ag == 0 {
		goto a3
	}
	ox = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if ox == 4 {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn1062(m, ox)
	a = m.M
	b = m.StepsLeft
a3:
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+449)))
	*(*uint8)(unsafe.Add(a, uint32(d)+267)) = uint8(oy)
	oz = 0
	if oy == oz {
		a3 = oz
		goto w
	}
	n = F
	j = d
	o = 1
	p = g
	q = G
	r = H
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = P
	z = Q
	A = R
	B = S
	C = T
	D = U
	E = V
	goto a
i1:
	ey = hx
	n7 = nY
	goto i9
i3:
	aV = a6
	goto O
i4:
	aV = a6
	goto O
i5:
	aV = a6
	goto O
i6:
	m.StepsLeft = b - 1
	Fn3537(m, aw)
	a = m.M
	b = m.StepsLeft
	aV = aw
	goto O
i7:
	if a6 != aV {
		a6 = aV
		goto i2
	}
	goto i8
ja:
	zB = *(*int32)(unsafe.Add(a, uint32(n8)+12))
	if zB != 0 {
		dm = 0
		goto jc
	}
	goto jb
jd:
	zE = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	n9 = zE
	goto je
jf:
	zF = *(*int32)(unsafe.Add(a, uint32(hA)+792))
	*(*int32)(unsafe.Add(a, uint32(hA)+792)) = zF - 1
	goto jg
jh:
	zH = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.StepsLeft = b - 1
	oa = Fn5955(m, dm, zH)
	a = m.M
	b = m.StepsLeft
	if oa == 0 {
		goto d
	}
	a7 = oa
	goto ji
a1:
	zQ = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	of = *(*int32)(unsafe.Add(a, uint32(a7)))
	if of&64 != 0 {
		goto jv
	}
	eA = zQ
jw:
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if of&1024 != 0 {
		goto jx
	}
	zV = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if uint32(zV) < uint32(aF+bN) {
		goto jy
	}
	ol = bN
jz:
	om = aF << 1
	if om != 0 {
		goto jA
	}
jB:
	zZ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = zZ + aF
jC:
	bk = 1
	goto k
jj:
	zJ = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	zK = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	oc = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if uint32(zK) < uint32(oc+dn) {
		goto jD
	}
	od = oc
jE:
	if dn != 0 {
		goto jF
	}
jG:
	zO = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = zO + dn
	bk = 1
	goto k
jD:
	m.StepsLeft = b - 1
	zL = Fn1105(m, hB, dn)
	a = m.M
	b = m.StepsLeft
	if zL != 0 {
		zM = *(*int32)(unsafe.Add(a, uint32(ac)+16))
		od = zM
		goto jE
	}
	bk = 0
	goto k
jF:
	zN = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if ob&64 != 0 {
		goto jH
	}
	oe = zJ
jI:
	base.MemoryCopy(m, zN+od, oe, dn)
	goto jG
jH:
	oe = a7 + 8
	goto jI
jv:
	eA = a7 + 8
	goto jw
jJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
jx:
	zR = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if uint32(zR-bN) < uint32(aF) {
		goto jK
	}
	og = bN
jL:
	hC = og + aF
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = hC
	if uint32(hC) < uint32(bN) {
		goto jJ
	}
	if eA != 0 {
		goto jM
	}
	eB = 1
jN:
	oh = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if oh != 0 {
		goto jO
	}
	oi = 2
jP:
	oj = bN<<1 + oi
	if uint32(aF) <= 15 {
		goto jQ
	}
	m.StepsLeft = b - 1
	Fn315(m, eB, aF, oj, hC-bN)
	a = m.M
	b = m.StepsLeft
	bk = 1
	goto k
jK:
	m.StepsLeft = b - 1
	zS = Fn1106(m, hB, aF)
	a = m.M
	b = m.StepsLeft
	if zS != 0 {
		zT = *(*int32)(unsafe.Add(a, uint32(ac)+16))
		og = zT
		goto jL
	}
	bk = 0
	goto k
jM:
	eB = eA
	goto jN
jO:
	oi = oh
	goto jP
jQ:
	if aF == 0 {
		goto jR
	}
	hD = oj
	hE = eB
jS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(hE))))
	*(*uint16)(unsafe.Add(a, uint32(hD))) = uint16(zU)
	ok = hE + 1
	if uint32(ok) < uint32(eB+aF) {
		hD = hD + 2
		hE = ok
		goto jS
	}
	goto jC
jR:
	bk = 1
	goto k
jy:
	m.StepsLeft = b - 1
	zW = Fn1106(m, hB, aF)
	a = m.M
	b = m.StepsLeft
	if zW != 0 {
		zX = *(*int32)(unsafe.Add(a, uint32(ac)+16))
		ol = zX
		goto jz
	}
	bk = 0
	goto k
jA:
	zY = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	base.MemoryCopy(m, zY+ol<<1, eA, om)
	goto jB
jk:
	z0 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+267)) = uint8(z0)
	n = F
	j = d
	o = 1
	p = g
	q = G
	r = H
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = P
	z = Q
	A = R
	B = S
	C = T
	D = U
	E = V
	goto a
jl:
	CH = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(eC)+8)) = CH
	CI = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(eC))) = CI
	goto jo
jm:
	*(*int32)(unsafe.Add(a, uint32(d)+440)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+432)) = 4
	goto jn
jp:
	z9 = *(*int32)(unsafe.Add(a, uint32(oq)+12))
	ot = z9
	goto jq
jr:
	CL = *(*int64)(unsafe.Add(a, uint32(eE)+8))
	*(*int64)(unsafe.Add(a, uint32(eD)+8)) = CL
	CM = *(*int64)(unsafe.Add(a, uint32(eE)))
	*(*int64)(unsafe.Add(a, uint32(eD))) = CM
	goto ju
js:
	*(*int32)(unsafe.Add(a, uint32(a9)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(a9)+16)) = 4
	goto jt
iU:
	if dH != -515396075520 {
		goto jT
	}
	if base.I32_wrap_i64(cV) != 0 {
		goto jU
	}
	m.StepsLeft = b - 1
	Aj = Fn1159(m, bO, 8505038)
	a = m.M
	b = m.StepsLeft
	bP = Aj
	goto p
jV:
	if uint64(cV) <= 18446743536838639615 {
		goto jW
	}
	if base.B2i32(dH != -506806140928)&base.B2i32(dH != -523986010112) == 0 {
		goto jX
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583396
	base.Wasm_trap_unreachable()
	for {
	}
jT:
	if dH != -489626271744 {
		goto jV
	}
	m.StepsLeft = b - 1
	Ah = Fn1448(m, g, bO, base.I32_wrap_i64(cV))
	a = m.M
	b = m.StepsLeft
	bP = Ah
	goto p
jU:
	m.StepsLeft = b - 1
	Ai = Fn1158(m, bO, 8500503)
	a = m.M
	b = m.StepsLeft
	bP = Ai
	goto p
jW:
	if base.B2i32(uint64(cV&9223372036854775807) <= 9218868437227405311)|base.B2i32(18446743528248705023 < uint64(cV)) != 0 {
		m.StepsLeft = b - 1
		Al = Fn1798(m, oA, bO)
		a = m.M
		b = m.StepsLeft
		bP = Al
		goto p
	}
	m.StepsLeft = b - 1
	Ak = Fn1158(m, bO, 8480040)
	a = m.M
	b = m.StepsLeft
	bP = Ak
	goto p
jX:
	m.StepsLeft = b - 1
	Am = Fn1158(m, bO, 8480040)
	a = m.M
	b = m.StepsLeft
	bP = Am
	goto p
fP:
	hI = 93
	goto fQ
fR:
	if eF == oF {
		goto jY
	}
	oG = eF
jZ:
	At = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*uint8)(unsafe.Add(a, uint32(oG+At))) = uint8(hI)
	goto fU
jY:
	m.StepsLeft = b - 1
	Ar = Fn1105(m, oE, 1)
	a = m.M
	b = m.StepsLeft
	if Ar != 0 {
		As = *(*int32)(unsafe.Add(a, uint32(aW)+16))
		oG = As
		goto jZ
	}
	n = bQ
	j = Y
	o = 0
	p = bR
	q = bS
	r = bT
	s = bU
	t = bV
	u = bW
	v = bX
	w = bY
	x = bZ
	y = b0
	z = b1
	A = b2
	B = b3
	C = b4
	D = b5
	E = b6
	goto a
fS:
	m.StepsLeft = b - 1
	Au = Fn1106(m, oE, 1)
	a = m.M
	b = m.StepsLeft
	if Au != 0 {
		Av = *(*int32)(unsafe.Add(a, uint32(aW)+16))
		oH = Av
		goto fT
	}
	n = bQ
	j = Y
	o = 0
	p = bR
	q = bS
	r = bT
	s = bU
	t = bV
	u = bW
	v = bX
	w = bY
	x = bZ
	y = b0
	z = b1
	A = b2
	B = b3
	C = b4
	D = b5
	E = b6
	goto a
fV:
	CP = *(*int64)(unsafe.Add(a, uint32(eG)+8))
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = CP
	CQ = *(*int64)(unsafe.Add(a, uint32(eG)))
	*(*int64)(unsafe.Add(a, uint32(bm))) = CQ
	goto fY
fW:
	oQ = 0
	*(*int32)(unsafe.Add(a, uint32(ba-20))) = oQ
	*(*int32)(unsafe.Add(a, uint32(oO))) = 4
	*(*int32)(unsafe.Add(a, uint32(oN))) = oQ
	goto fX
aH:
	AN = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	oY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if oY&64 != 0 {
		goto j0
	}
	eI = AN
j1:
	b7 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if oY&1024 != 0 {
		goto j2
	}
	AS = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if uint32(AS) < uint32(aG+b7) {
		goto j3
	}
	o4 = b7
j4:
	o5 = aG << 1
	if o5 != 0 {
		goto j5
	}
j6:
	AW = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = AW + aG
j7:
	bn = 1
	goto i
eV:
	AG = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	AH = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	oV = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if uint32(AH) < uint32(oV+dp) {
		goto j8
	}
	oW = oV
j9:
	if dp != 0 {
		goto ka
	}
kb:
	AL = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = AL + dp
	bn = 1
	goto i
j8:
	m.StepsLeft = b - 1
	AI = Fn1105(m, hK, dp)
	a = m.M
	b = m.StepsLeft
	if AI != 0 {
		AJ = *(*int32)(unsafe.Add(a, uint32(aa)+16))
		oW = AJ
		goto j9
	}
	bn = 0
	goto i
ka:
	AK = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if oU&64 != 0 {
		goto kc
	}
	oX = AG
kd:
	base.MemoryCopy(m, AK+oW, oX, dp)
	goto kb
kc:
	oX = bb + 8
	goto kd
j0:
	eI = bb + 8
	goto j1
ke:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
j2:
	AO = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if uint32(AO-b7) < uint32(aG) {
		goto kf
	}
	oZ = b7
kg:
	hL = oZ + aG
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = hL
	if uint32(hL) < uint32(b7) {
		goto ke
	}
	if eI != 0 {
		goto kh
	}
	eJ = 1
ki:
	o0 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if o0 != 0 {
		goto kj
	}
	o1 = 2
kk:
	o2 = b7<<1 + o1
	if uint32(aG) <= 15 {
		goto kl
	}
	m.StepsLeft = b - 1
	Fn315(m, eJ, aG, o2, hL-b7)
	a = m.M
	b = m.StepsLeft
	bn = 1
	goto i
kf:
	m.StepsLeft = b - 1
	AP = Fn1106(m, hK, aG)
	a = m.M
	b = m.StepsLeft
	if AP != 0 {
		AQ = *(*int32)(unsafe.Add(a, uint32(aa)+16))
		oZ = AQ
		goto kg
	}
	bn = 0
	goto i
kh:
	eJ = eI
	goto ki
kj:
	o1 = o0
	goto kk
kl:
	if aG == 0 {
		goto km
	}
	hM = o2
	hN = eJ
kn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AR = int32(*(*uint8)(unsafe.Add(a, uint32(hN))))
	*(*uint16)(unsafe.Add(a, uint32(hM))) = uint16(AR)
	o3 = hN + 1
	if uint32(o3) < uint32(eJ+aG) {
		hM = hM + 2
		hN = o3
		goto kn
	}
	goto j7
km:
	bn = 1
	goto i
j3:
	m.StepsLeft = b - 1
	AT = Fn1106(m, hK, aG)
	a = m.M
	b = m.StepsLeft
	if AT != 0 {
		AU = *(*int32)(unsafe.Add(a, uint32(aa)+16))
		o4 = AU
		goto j4
	}
	bn = 0
	goto i
j5:
	AV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	base.MemoryCopy(m, AV+o4<<1, eI, o5)
	goto j6
eQ:
	eN = eM
ko:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AY = int32(*(*uint8)(unsafe.Add(a, uint32(eN+36))))
	if AY == 0 {
		goto a4
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(eN+16)))
	if o9 == 4 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn1062(m, o9)
	a = m.M
	b = m.StepsLeft
a4:
	pa = eN + 44
	if uint32(pa) < uint32(eM+o8*44) {
		eN = pa
		goto ko
	}
	goto eR
eS:
	m.StepsLeft = b - 1
	Fn1062(m, eM)
	a = m.M
	b = m.StepsLeft
	goto eT
eN:
	m.StepsLeft = b - 1
	Fn1062(m, ps)
	a = m.M
	b = m.StepsLeft
	goto eO
c6:
	cT = 0
	goto v
z:
	cT = 1
	goto v
u:
	m.StepsLeft = b - 1
	Bf = Fn1450(m, b8, e5, h+16)
	a = m.M
	b = m.StepsLeft
	if Bf == 0 {
		goto kp
	}
	Bg = *(*int32)(unsafe.Add(a, uint32(h)+116))
	if Bg == 0 {
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	pJ = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+112)))
	if pJ == e6 {
		goto kq
	}
	pK = pJ - e6
	pL = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	pM = *(*int32)(unsafe.Add(a, uint32(bo)))
	Bl = *(*int32)(unsafe.Add(a, uint32(bo)+104))
	if Bl == 1 {
		goto kr
	}
	m.StepsLeft = b - 1
	Bn = Fn6721(m, pM, pL+e6<<1, pK)
	a = m.M
	b = m.StepsLeft
	pN = Bn
ks:
	Bo = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+112)))
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = Bo
	aH = pN
kt:
	if aH == 0 {
		goto ku
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(h)+116))
	if Bp != aH {
		goto bA
	}
	hR = Z + 4
	Bq = *(*int32)(unsafe.Add(a, uint32(Z)+104))
	if Bq != 1 {
		goto a5
	}
	pO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if pO&1024 != 0 {
		goto kv
	}
	m.StepsLeft = b - 1
	Bx = Fn5134(m, Z)
	a = m.M
	b = m.StepsLeft
	if Bx != 0 {
		goto a5
	}
	bp = 0
l:
	if bp == 0 {
		cT = 0
		goto v
	}
	goto z
c7:
	hP = base.I32_wrap_i64(qz)
	pG = *(*int32)(unsafe.Add(a, uint32(hP)))
	A9 = *(*int32)(unsafe.Add(a, uint32(pG)))
	hQ = *(*int32)(unsafe.Add(a, uint32(A9)))
	if base.B2i32(hQ == 25515568)|base.B2i32(hQ == 25515592) != 0 {
		goto z
	}
	Ba = int32(*(*uint8)(unsafe.Add(a, uint32(pG)+4)))
	if Ba&48 == 0 {
		goto kw
	}
	pI = *(*int32)(unsafe.Add(a, uint32(hQ)+8))
	if pI == 0 {
		goto u
	}
	Be = *(*int32)(unsafe.Add(a, uint32(pI)+28))
	if Be != 0 {
		goto z
	}
	goto u
kw:
	pH = *(*int32)(unsafe.Add(a, uint32(hP)+8))
	Bb = *(*int32)(unsafe.Add(a, uint32(pH)))
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)+132))
	m.StepsLeft = b - 1
	Bd = m.T0[Bc].(func(*base.Module, int32, int32) int32)(m, pH, hP)
	a = m.M
	b = m.StepsLeft
	if Bd == 0 {
		goto u
	}
	goto z
kp:
	cT = 0
	goto v
kq:
	Bh = *(*int32)(unsafe.Add(a, uint32(bo)))
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh)+112))
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[1])))
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)+448))
	aH = Bk
	goto kt
kr:
	m.StepsLeft = b - 1
	Bm = Fn6720(m, pM, e6+pL, pK)
	a = m.M
	b = m.StepsLeft
	pN = Bm
	goto ks
ku:
	cT = 0
	goto v
a5:
	By = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	pS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if pS&64 != 0 {
		goto kx
	}
	e7 = By
ky:
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if pS&1024 != 0 {
		goto kz
	}
	BD = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if uint32(BD) < uint32(aI+b9) {
		goto kA
	}
	pY = b9
kB:
	pZ = aI << 1
	if pZ != 0 {
		goto kC
	}
kD:
	BH = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = BH + aI
kE:
	bp = 1
	goto l
kv:
	Br = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	Bs = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	pP = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if uint32(Bs) < uint32(pP+dC) {
		goto kF
	}
	pQ = pP
kG:
	if dC != 0 {
		goto kH
	}
kI:
	Bw = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = Bw + dC
	bp = 1
	goto l
kF:
	m.StepsLeft = b - 1
	Bt = Fn1105(m, hR, dC)
	a = m.M
	b = m.StepsLeft
	if Bt != 0 {
		Bu = *(*int32)(unsafe.Add(a, uint32(Z)+16))
		pQ = Bu
		goto kG
	}
	bp = 0
	goto l
kH:
	Bv = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if pO&64 != 0 {
		goto kJ
	}
	pR = Br
kK:
	base.MemoryCopy(m, Bv+pQ, pR, dC)
	goto kI
kJ:
	pR = aH + 8
	goto kK
kx:
	e7 = aH + 8
	goto ky
kL:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
kz:
	Bz = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if uint32(Bz-b9) < uint32(aI) {
		goto kM
	}
	pT = b9
kN:
	hS = pT + aI
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = hS
	if uint32(hS) < uint32(b9) {
		goto kL
	}
	if e7 != 0 {
		goto kO
	}
	e8 = 1
kP:
	pU = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if pU != 0 {
		goto kQ
	}
	pV = 2
kR:
	pW = b9<<1 + pV
	if uint32(aI) <= 15 {
		goto kS
	}
	m.StepsLeft = b - 1
	Fn315(m, e8, aI, pW, hS-b9)
	a = m.M
	b = m.StepsLeft
	bp = 1
	goto l
kM:
	m.StepsLeft = b - 1
	BA = Fn1106(m, hR, aI)
	a = m.M
	b = m.StepsLeft
	if BA != 0 {
		BB = *(*int32)(unsafe.Add(a, uint32(Z)+16))
		pT = BB
		goto kN
	}
	bp = 0
	goto l
kO:
	e8 = e7
	goto kP
kQ:
	pV = pU
	goto kR
kS:
	if aI == 0 {
		goto kT
	}
	hT = pW
	hU = e8
kU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(hU))))
	*(*uint16)(unsafe.Add(a, uint32(hT))) = uint16(BC)
	pX = hU + 1
	if uint32(pX) < uint32(e8+aI) {
		hT = hT + 2
		hU = pX
		goto kU
	}
	goto kE
kT:
	bp = 1
	goto l
kA:
	m.StepsLeft = b - 1
	BE = Fn1106(m, hR, aI)
	a = m.M
	b = m.StepsLeft
	if BE != 0 {
		BF = *(*int32)(unsafe.Add(a, uint32(Z)+16))
		pY = BF
		goto kB
	}
	bp = 0
	goto l
kC:
	BG = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	base.MemoryCopy(m, BG+pY<<1, e7, pZ)
	goto kD
c8:
	m.StepsLeft = b - 1
	Fn1062(m, p0)
	a = m.M
	b = m.StepsLeft
	goto c9
a6:
	m.StepsLeft = b - 1
	Fn1062(m, qa)
	a = m.M
	b = m.StepsLeft
	br = ca
	al = aY
	k = cb
	bs = cc
	bc = cd
	bt = ce
	aZ = cf
	goto f
bo:
	p9 = *(*int32)(unsafe.Add(a, uint32(aY)+156))
	if p9 == dD {
		br = ca
		al = aY
		k = cb
		bs = cc
		bc = cd
		bt = ce
		aZ = cf
		goto f
	}
	qa = p9
	goto a6
bn:
	p8 = *(*int32)(unsafe.Add(a, uint32(aY)+156))
	if p8 != dD {
		qa = p8
		goto a6
	}
	br = ca
	al = aY
	k = cb
	bs = cc
	bc = cd
	bt = ce
	aZ = cf
	goto f
bp:
	m.StepsLeft = b - 1
	Fn1062(m, qb)
	a = m.M
	b = m.StepsLeft
	goto bq
br:
	if 1073741823 <= uint32(qc-qd) {
		goto kV
	}
	qf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	B1 = *(*int32)(unsafe.Add(a, uint32(k)+116))
	if B1 == 1 {
		goto kW
	}
	m.StepsLeft = b - 1
	B3 = Fn5138(m, k+12, qf, 0)
	a = m.M
	b = m.StepsLeft
	hV = B3
kX:
	if hV == 0 {
		fh = aZ
		goto Q
	}
	qB = base.I64_extend_i32_u(hV) | -489626271744
	goto bs
kV:
	dE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	BZ = *(*int32)(unsafe.Add(a, uint32(dE)+160))
	qe = 1
	*(*int32)(unsafe.Add(a, uint32(dE)+160)) = BZ + qe
	m.StepsLeft = b - 1
	Fn11038(m, dE, 129, 0, qe)
	a = m.M
	b = m.StepsLeft
	B0 = *(*int32)(unsafe.Add(a, uint32(dE)+160))
	*(*int32)(unsafe.Add(a, uint32(dE)+160)) = B0 - 1
	fh = aZ
	goto Q
kW:
	m.StepsLeft = b - 1
	B2 = Fn5137(m, k+12, qf, 0)
	a = m.M
	b = m.StepsLeft
	hV = B2
	goto kX
a7:
	m.StepsLeft = b - 1
	Fn1062(m, qi)
	a = m.M
	b = m.StepsLeft
	goto R
bu:
	qh = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if qh == bc {
		goto R
	}
	qi = qh
	goto a7
bt:
	qg = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if qg != bc {
		qi = qg
		goto a7
	}
	goto R
bv:
	Cb = 8
	Cc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hW)+8))))
	Cd = Cc - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(hW)+8)), uint32(Cd))
	goto bw
}
func Fn2465(m *base.Module, l0 int32, l1 int32) int32 {
	var fJ uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, sF, ae, af, as, sG, fK, sH, c, j5, j6, cN, fL, fM, j7, fN int32
	var fO, j8, fP, z, cO, cP, sI, e, fQ, j9, sJ, sK, ka, kb, sL, sM int32
	var sN, sO, sP, kc, kd, sQ, sR, ke, sS, sT, kf, sU, fR, sV, kg, sW int32
	var kh, sX, ki, sY, sZ, fS, w, ag, kj, s0, s1, kk, s2, fT, kl, fU int32
	var s3, s4, s5, fV, s6, s7, cQ, s8, s9, km, ta, ah, tb, tc, td, kn int32
	var ko, te, tf, tg, kp, cR, kq, kr, fW, th, ti, ks, kt, tj, cS, ku int32
	var kv, fX, tk, kw, kx, tl, tm, cT, fY, cU, cV, cW, tn, cX, fZ, cY int32
	var to, ky, kz, tp, kA, kB, cZ, kC, tq, kD, tr, ts, kE, kF, tt, tu int32
	var tv, kG, c0, kH, kI, aN, tw, tx, kJ, kK, ty, P, tz, tA, c1, kL int32
	var tB, tC, tD, tE, kM, tF, tG, tH, kN, c2, kO, kP, f0, tI, tJ, kQ int32
	var f1, f2, tK, tL, tM, tN, tO, tP, tQ, tR, tS, aO, aP, tT, f3, tU int32
	var tV, tW, tX, kR, c3, kS, tY, tZ, t0, t1, kT, t2, f4, t3, kU, t4 int32
	var kV, t5, t6, t7, kW, kX, t8, t9, kY, ua, c4, ub, kZ, bw, c5, k0 int32
	var uc, ud, ue, uf, k1, ug, uh, ui, k2, c6, k3, k4, f5, uj, uk, k5 int32
	var c7, c8, ul, k6, x, A, k7, f6, k8, um, k9, la, lb, lc, ld, aQ int32
	var un, c9, uo, up, uq, f7, le, lf, lg, lh, li, lj, f8, ur, lk, ll int32
	var lm, bx, us, f9, ut, uu, r, ln, lo, ga, gb, lp, lq, lr, ls, lt int32
	var gc, da, db, lu, dc, gd, dd, ge, by, aR, uv, lv, lw, gf, lx, gg int32
	var ly, lz, uw, gh, at, bz, ux, uy, lA, uz, uA, uB, lB, uC, uD, uE int32
	var uF, uG, uH, uI, lC, uJ, gi, gj, lD, gk, lE, gl, bA, aS, uK, lF int32
	var lG, lH, lI, lJ, lK, uL, gm, au, bB, uM, uN, lL, uO, uP, uQ, lM int32
	var uR, uS, uT, uU, uV, uW, uX, lN, gn, de, uY, uZ, lO, df, lP, u0 int32
	var n, lQ, lR, bC, gp, u1, bD, u2, dg, lS, lT, u3, u4, u5, lU, gq int32
	var u6, lV, lW, u7, dh, u8, u9, gr, di, lX, bE, va, gs, lY, vb, lZ int32
	var l2, l3, gt, l4, l5, l6, l7, vc, vd, l8, aT, ve, l9, gu, gv, dj int32
	var vf, aU, gw, vg, bF, dk, gx, ma, vh, dl, mb, vi, o, mc, md, bG int32
	var gy, vj, bH, vk, dm, me, mf, vl, vm, vn, mg, gz, vo, mh, mi, vp int32
	var dn, vq, vr, gA, do, mj, bI, vs, gB, mk, vt, ml, mm, mn, gC, mo int32
	var mp, mq, mr, bJ, dp, ms, vu, gD, mt, aV, j, vv, vw, vx, aW, vy int32
	var mu, vz, vA, vB, vC, vD, mv, vE, mw, vF, gE, vG, vH, vI, vJ, ai int32
	var vK, vL, vM, mx, vN, vO, vP, bK, vQ, vR, vS, vT, vU, vV, vW, vX int32
	var vY, vZ, v0, v1, v2, my, v3, mz, v4, gF, v5, aX, aj, gG, v6, mA int32
	var mB, v7, mC, v8, gH, v9, wa, gI, wb, wc, wd, gJ, we, wf, wg, wh int32
	var wi, wj, wk, wl, av, bL, wm, mD, mE, wn, wo, mF, mG, mH, H, dq int32
	var dr, mI, gK, mJ, wp, wq, mK, wr, mL, ws, mM, wt, wu, ds, gL, wv int32
	var ww, wx, mN, wy, wz, wA, mO, wB, wC, wD, wE, bM, wF, k, mP, mQ int32
	var wG, mR, wH, wI, wJ, mS, wK, mT, wL, gM, aw, wM, gN, wN, mU, gO int32
	var mV, wO, gP, wP, wQ, gQ, mW, wR, mX, B, wS, wT, gR, wU, mY, gS int32
	var mZ, wV, m0, wW, wX, m1, dt, wY, wZ, w0, ax, m2, w1, m3, gT, w2 int32
	var w3, m4, w4, m5, gU, m6, w5, m7, m8, m9, w6, gV, w7, Q, na, gW int32
	var w8, w9, nb, xa, nc, gX, nd, xb, xc, ne, xd, nf, xe, ng, du, nh int32
	var xf, xg, bN, xh, aY, I, dv, xi, gY, xj, xk, xl, xm, xn, xo, xp int32
	var xq, xr, xs, gZ, g0, xt, bO, xu, xv, xw, xx, g1, xy, xz, xA, xB int32
	var g2, xC, xD, xE, xF, xG, ni, nj, xH, xI, xJ, xK, R, bP, aZ, xL int32
	var g3, xM, g4, xN, h, C, nk, ay, nl, nm, xO, dw, xP, dx, xQ, g5 int32
	var xR, nn, az, S, xS, no, np, xT, xU, nq, nr, ns, xV, bQ, nt, nu int32
	var nv, dy, nw, dz, g6, nx, ny, nz, g7, xW, nA, nB, nC, nD, g8, dA int32
	var g9, xX, nE, nF, nG, nH, D, xY, xZ, nI, x0, nJ, x1, J, x2, nK int32
	var bR, x3, bS, dB, nL, ha, x4, x5, nM, x6, nN, hb, nO, x7, nP, nQ int32
	var nR, x8, hc, x9, hd, ya, nS, he, nT, yb, hf, yc, yd, a0, nU, nV int32
	var ye, dC, dD, yf, yg, bT, a1, yh, hg, yi, hh, yj, i, E, nW, aA int32
	var nX, yk, yl, ym, hi, yn, yo, yp, yq, nY, yr, ys, yt, yu, yv, a2 int32
	var yw, hj, bU, hk, yx, aB, yy, nZ, yz, ak, yA, yB, n0, yC, yD, yE int32
	var yF, yG, yH, aC, bV, yI, yJ, n1, yK, yL, yM, n2, yN, yO, yP, yQ int32
	var yR, yS, yT, n3, n4, yU, hl, bW, yV, n5, hm, yW, n6, n7, yX, dE int32
	var yY, hn, ho, n8, yZ, n9, y0, y1, oa, y2, ob, oc, od, hp, aD, hq int32
	var y3, y4, y5, y6, y7, y8, y9, za, zb, hr, hs, oe, of, og, dF, oh int32
	var zc, oi, zd, ze, oj, zf, ht, ok, hu, zg, ol, zh, om, dG, g, on int32
	var zi, hv, zj, T, F, hw, zk, hx, hy, hz, hA, hB, zl, oo, op, zm int32
	var zn, zo, zp, zq, bX, oq, dH, f, or, zr, zs, os, ot, zt, zu, zv int32
	var zw, zx, ou, ov, zy, zz, ow, zA, zB, ox, zC, hC, zD, oy, zE, oz int32
	var zF, oA, zG, zH, hD, y, bY, oB, zI, zJ, oC, zK, hE, oD, hF, zL int32
	var zM, zN, hG, zO, zP, dI, zQ, zR, oE, zS, hH, zT, zU, zV, a3, zW int32
	var aE, zX, al, K, hI, hJ, zY, hK, aF, oF, oG, zZ, oH, dJ, a4, oI int32
	var oJ, dK, z0, oK, a5, dL, hL, dM, z1, dN, z2, dO, hM, a6, oL, oM int32
	var oN, bZ, hN, hO, oO, z3, oP, oQ, hP, hQ, oR, z4, hR, dP, hS, z5 int32
	var oS, z6, oT, oU, oV, oW, dQ, oX, oY, oZ, o0, z7, o1, z8, o2, z9 int32
	var Aa, Ab, Ac, Ad, o3, Ae, Af, o4, o5, hT, o6, hU, Ag, Ah, Ai, hV int32
	var Aj, Ak, dR, Al, Am, o7, An, dS, o8, Ao, o9, pa, pb, Ap, pc, pd int32
	var hW, pe, hX, Aq, Ar, As, hY, At, Au, dT, Av, Aw, pf, Ax, dU, pg int32
	var Ay, ph, hZ, pi, pj, dV, pk, dW, h0, dX, dY, Az, dZ, h1, h2, pl int32
	var pm, b0, AA, AB, AC, AD, pn, po, AE, pp, AF, AG, pq, AH, AI, h3 int32
	var AJ, pr, ps, AK, pt, AL, d0, pu, pv, AM, pw, AN, AO, AP, AQ, U int32
	var h4, AR, AS, AT, AU, AV, AW, px, py, pz, AX, AY, AZ, A0, pA, pB int32
	var pC, pD, pE, h5, pF, L, A1, A2, A3, A4, A5, A6, h6, A7, A8, A9 int32
	var pG, Ba, Bb, Bc, Bd, h7, Be, Bf, Bg, d1, Bh, Bi, Bj, b1, pH, Bk int32
	var h8, Bl, Bm, Bn, Bo, pI, d2, pJ, Bp, Bq, Br, Bs, pK, Bt, h9, Bu int32
	var pL, Bv, pM, Bw, Bx, By, pN, pO, Bz, BA, pP, BB, d3, BC, pQ, d4 int32
	var pR, BD, BE, BF, BG, ia, BH, pS, a7, pT, BI, d5, BJ, BK, b2, aG int32
	var d6, d7, d8, d9, ea, eb, BL, ib, b3, pU, V, pV, BM, BN, BO, aH int32
	var b4, BP, BQ, pW, BR, BS, BT, pX, BU, BV, BW, BX, BY, BZ, B0, pY int32
	var pZ, B1, ic, b5, B2, id, p0, B3, p1, p2, p3, B4, ec, B5, ie, ig int32
	var ih, ii, ij, ik, il, im, a8, aI, a9, ba, bb, bc, bd, be, p4, bf int32
	var in, d, N, ed, ee, b6, b7, p5, B6, ef, B7, B8, q, B9, Ca, Cb int32
	var bg, Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj, Ck, Cl, io, Cm, Cn, p6, am int32
	var eg, Co, b8, p7, p8, eh, p9, ip, iq, qa, qb, qc, qd, Cp, qe, qf int32
	var qg, qh, ir, is, it, qi, Cq, qj, qk, ql, iu, Cr, Cs, Ct, W, qm int32
	var b9, ei, Cu, Cv, Cw, Cx, Cy, Cz, CA, CB, CC, CD, CE, iv, CF, CG int32
	var qn, an, ej, CH, ca, qo, qp, ek, qq, iw, ix, qr, qs, qt, qu, CI int32
	var qv, qw, qx, qy, iy, iz, iA, qz, CJ, qA, qB, qC, iB, CK, CL, CM int32
	var X, qD, Y, aJ, CN, CO, CP, CQ, CR, Z, CS, CT, CU, CV, CW, CX int32
	var iC, CY, CZ, qE, ao, el, C0, cb, qF, qG, em, qH, iD, iE, qI, qJ int32
	var qK, qL, C1, qM, qN, qO, qP, iF, iG, iH, qQ, C2, qR, qS, qT, iI int32
	var C3, C4, C5, aa, qU, iJ, qV, C6, C7, C8, C9, Da, Db, Dc, iK, Dd int32
	var De, qW, ap, en, Df, cc, qX, qY, eo, qZ, iL, iM, q0, q1, q2, q3 int32
	var Dg, q4, q5, q6, q7, iN, iO, iP, q8, Dh, q9, ra, rb, iQ, Di, Dj int32
	var Dk, aq, ep, bh, Dl, p, Dm, bi, rc, eq, er, cd, Dn, rd, es, Do int32
	var iR, et, ce, cf, cg, Dp, Dq, iS, iT, eu, ev, Dr, iU, ew, ch, iV int32
	var iW, Ds, Dt, iX, iY, re, Du, Dv, rf, Dw, iZ, ci, bj, ex, Dx, Dy int32
	var Dz, rg, ey, DA, i0, ez, cj, aK, eA, DB, DC, i1, i2, DD, DE, eB int32
	var i3, ab, DF, eC, DG, i4, eD, s, eE, DH, i5, i6, ck, bk, cl, DI int32
	var cm, rh, ri, eF, rj, eG, i7, rk, rl, i8, DJ, rm, rn, ro, rp, eH int32
	var i9, ja, DK, rq, rr, rs, rt, DL, eI, DM, DN, bl, bm, ru, rv, rw int32
	var rx, DO, DP, DQ, DR, DS, DT, jb, ry, jc, bn, rz, eJ, cn, DU, rA int32
	var eK, DV, jd, eL, co, cp, cq, DW, DX, je, jf, eM, eN, DY, jg, eO int32
	var cr, jh, ji, DZ, D0, jj, jk, rB, D1, D2, rC, D3, jl, eP, rD, D4 int32
	var eQ, bo, rE, eR, cs, D5, rF, eS, D6, jm, eT, ct, cu, cv, D7, D8 int32
	var jn, jo, eU, eV, D9, jp, eW, cw, jq, jr, Ea, Eb, js, jt, rG, Ec int32
	var Ed, rH, Ee, ju, cx, bp, eX, Ef, Eg, Eh, rI, eY, Ei, jv, eZ, cy int32
	var aL, e0, Ej, Ek, jw, jx, El, Em, e1, jy, ac, En, e2, Eo, jz, e3 int32
	var t, e4, Ep, jA, jB, cz, bq, cA, Eq, cB, rJ, rK, e5, rL, e6, jC int32
	var rM, rN, jD, Er, rO, rP, rQ, rR, e7, jE, jF, Es, rS, rT, rU, rV int32
	var Et, e8, Eu, Ev, br, bs, rW, rX, rY, rZ, Ew, Ex, Ey, Ez, EA, EB int32
	var jG, r0, jH, bt, r1, e9, cC, EC, r2, fa, ED, jI, fb, cD, cE, cF int32
	var EE, EF, jJ, jK, fc, fd, EG, jL, fe, cG, jM, jN, EH, EI, jO, jP int32
	var r3, EJ, EK, r4, EL, jQ, ff, cH, r5, r6, r7, r8, EM, EN, fg, r9 int32
	var fh, sa, EO, sb, EP, sc, EQ, sd, ER, se, jR, jS, ES, sf, ET, EU int32
	var jT, EV, EW, EX, EY, EZ, E0, fi, E1, E2, fj, E3, E4, fk, E5, E6 int32
	var fl, E7, fm, E8, E9, ar, G, fn, cI, fo, fp, Fa, Fb, Fc, cJ, sg int32
	var Fd, sh, ad, si, sj, sk, bu, cK, fq, Fe, Ff, Fg, sl, fr, Fh, fs int32
	var jU, cL, aM, ft, Fi, Fj, jV, jW, Fk, Fl, fu, Fm, fv, Fn, fw, jX int32
	var bv, fx, Fo, jY, jZ, sm, sn, j0, so, sp, fy, Fp, Fq, Fr, Fs, Ft int32
	var Fu, Fv, fz, j1, Fw, Fx, Fy, fA, Fz, FA, j2, FB, sq, FC, fB, cM int32
	var fC, fD, fE, FD, FE int32
	var sr, FF, u, ss, st, FG, FH, FI, FJ, FK, FL, su, FM, sv, FN, sw int64
	var sx, FO, FP, sy, fF, fG, j3, sz, sA, sB, sC, fH, fI, j4, FQ, sD int64
	var FR, sE, FS, v, l int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sX, tn, t5, vO, vR, yg, yn, zF, z2, Az, Bw, Dn, Du, Dw, Dz, DD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = DE, DH, DU, D1, D3, D5, Ec, Ee, Eh, El, Em, Ep, EC, EJ, EL, E8
	_, _, _, _ = Fg, Fk, Fl, Fo
	O = 0
	sF = m.G0
	ae = sF - 400
	m.G0 = ae
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1028))))
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1032))))
	if af == O {
		goto bs
	}
bt:
	fK = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+1032)), uint32(fK))
	sH = m.G0
	c = sH - 2064
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = fK
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 24
	j5 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l0 | j5
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if j6 == fK {
		bf = j5
		in = c
		d = ae
		N = l0
		ed = l1
		ee = O
		b6 = af
		b7 = as
		goto aw
	}
	cN = l0 + 68
	fL = c + 416
	fM = c + 376
	j7 = c + 344
	fN = c + 304
	fO = c + 280
	j8 = c + 248
	fP = c + 208
	z = j6
	cO = O
	cP = 24
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(z)+34)))
	if sI == 1 {
		goto bv
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(z)+44))
	if kZ == 0 {
		x = cO
		A = cP
		goto l
	}
	bw = kZ
	c5 = cO
	k0 = cP
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uc = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	ud = *(*int32)(unsafe.Add(a, uint32(l1)))
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+12))
	m.StepsLeft = b - 1
	uf = m.T0[ue].(func(*base.Module, int32, int32) int32)(m, l1, uc)
	a = m.M
	b = m.StepsLeft
	if uf != 0 {
		goto bx
	}
	c7 = c5
	c8 = k0
by:
	ul = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if bw == ul {
		x = c7
		A = c8
		goto l
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bw)+28))
	if k6 != 0 {
		bw = k6
		c5 = c7
		k0 = c8
		goto bw
	}
	x = c7
	A = c8
l:
	k7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if k7 != 0 {
		z = k7
		cO = x
		cP = A
		goto bu
	}
	if x == 0 {
		ig = c
		ih = ae
		ii = l0
		ij = l1
		ik = O
		il = af
		im = as
		goto S
	}
	f6 = 24
	k8 = x*f6 - f6
	um = base.I32_div_u_s(k8, f6)
	k9 = um + 1
	la = k9 & 3
	lb = 0
	if 72 <= uint32(k8) {
		goto bz
	}
	lg = lb
	lh = A
bA:
	li = lg
	lj = la * 24
	f8 = lh + 8
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ur = *(*int32)(unsafe.Add(a, uint32(f8)))
	lk = li + base.B2i32(ur != 0)
	ll = 24
	lm = lj - ll
	if lm != 0 {
		li = lk
		lj = lm
		f8 = f8 + ll
		goto bB
	}
	bx = lk
bC:
	if bx == 0 {
		goto T
	}
	us = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	f9 = *(*int32)(unsafe.Add(a, uint32(us)+776))
	ut = *(*int32)(unsafe.Add(a, uint32(f9)+152))
	uu = *(*int32)(unsafe.Add(a, uint32(f9)+156))
	if uint32(ut+bx) <= uint32(uu) {
		goto T
	}
	r = f9 + 148
	ln = 0
	lo = 1
	if bx != lo {
		goto bD
	}
	gc = *(*int32)(unsafe.Add(a, uint32(r)))
	if gc == 20 {
		gj = lo
		goto ax
	}
	da = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if da == 0 {
		dc = gc
		gd = ln
		dd = 1
		goto ay
	}
	if 53687091 < uint32(da) {
		de = 0
		goto U
	}
	db = 1
	lu = da * 40
	dc = gc
	gd = db
	dd = da<<(uint(db)%32) | base.B2i32(19 < uint32(db<<(uint(0-base.I32_clz(lu-db))%32)-lu))
ay:
	m.StepsLeft = b - 1
	ge = Fn1061(m, dd*20)
	a = m.M
	b = m.StepsLeft
	if ge == 0 {
		de = ln
		goto U
	}
	if gd == 0 {
		gi = dc
		goto az
	}
	by = ge
	aR = dc
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uv = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	*(*int32)(unsafe.Add(a, uint32(by))) = uv
	lv = 4
	FG = *(*int64)(unsafe.Add(a, uint32(aR+lv)))
	*(*int64)(unsafe.Add(a, uint32(by+lv))) = FG
	lw = 12
	FH = *(*int64)(unsafe.Add(a, uint32(aR+lw)))
	*(*int64)(unsafe.Add(a, uint32(by+lw))) = FH
	gf = 20
	lx = aR + gf
	gg = *(*int32)(unsafe.Add(a, uint32(r)))
	ly = *(*int32)(unsafe.Add(a, uint32(r)+4))
	lz = gg + ly*gf
	if uint32(lx) < uint32(lz) {
		by = by + gf
		aR = lx
		goto bE
	}
	if ly == 0 {
		goto bF
	}
	uw = m.G1
	gh = gg
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(gh)))
	if at == 0 {
		goto y
	}
	bz = at & -1048576
	ux = *(*int32)(unsafe.Add(a, uint32(bz)))
	if ux == 0 {
		goto bH
	}
	uy = *(*int32)(unsafe.Add(a, uint32(at-8)))
	lA = uy & -4
bI:
	uz = *(*int32)(unsafe.Add(a, uint32(lA)))
	uA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(uz)+8))))
	if uA == 0 {
		goto y
	}
	uB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bz+int32(uint32(at)>>6)&16380-192)))))
	if int32(uint32(uB)>>(uint(int32(uint32(at)>>3))%32))&1 != 0 {
		goto y
	}
	lB = *(*int32)(unsafe.Add(a, uint32(bz)+32))
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(lB)+16)))
	if uC == 1 {
		goto bJ
	}
bK:
	uG = *(*int32)(unsafe.Add(a, uint32(lB)+4))
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(at&-4096)+4)))
	uI = *(*int32)(unsafe.Add(a, uint32(uH<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, uG, at, uI)
	a = m.M
	b = m.StepsLeft
y:
	lC = gh + 20
	if uint32(lC) < uint32(lz) {
		gh = lC
		goto bG
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(r)))
	gi = uJ
az:
	m.StepsLeft = b - 1
	Fn1062(m, gi)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(r))) = ge
bL:
	gn = 1
aA:
	de = gn
U:
	if de != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
h:
	a8 = 0
	aI = c
	a9 = ae
	ba = l0
	bb = l1
	bc = O
	bd = af
	be = as
z:
	p4 = *(*int32)(unsafe.Add(a, uint32(aI)+96))
	if p4 == 24 {
		bf = a8
		in = aI
		d = a9
		N = ba
		ed = bb
		ee = bc
		b6 = bd
		b7 = be
		goto aw
	}
	m.StepsLeft = b - 1
	Fn1062(m, p4)
	a = m.M
	b = m.StepsLeft
	bf = a8
	in = aI
	d = a9
	N = ba
	ed = bb
	ee = bc
	b6 = bd
	b7 = be
aw:
	m.G0 = in + 2064
	if bf == 0 {
		fB = d
		cM = N
		fC = bf
		fD = b6
		fE = b7
		goto V
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(N)+68))
	*(*int32)(unsafe.Add(a, uint32(N)+68)) = d + 132
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = q
	*(*uint8)(unsafe.Add(a, uint32(d)+120)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = q
	B9 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(B9)
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 25432296
	Ca = *(*int32)(unsafe.Add(a, uint32(N)+132))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Ca
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = N + 68
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = B8
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+224)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+232)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+256)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+328)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = q
	*(*uint8)(unsafe.Add(a, uint32(d)+396)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = 256
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+368)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+344)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = q
	m.StepsLeft = b - 1
	Fn6591(m, d+8)
	a = m.M
	b = m.StepsLeft
	Cb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if Cb != 0 {
		goto bM
	}
	ar = d
	G = N
	fn = bf
	cI = ee
	fo = b6
	fp = b7
bN:
	*(*int32)(unsafe.Add(a, uint32(ar)+128)) = 25432296
	Fa = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+396)))
	if 3 <= uint32(Fa) {
		goto A
	}
	Fb = *(*int32)(unsafe.Add(a, uint32(ar)+136))
	Fc = *(*int32)(unsafe.Add(a, uint32(ar)+132))
	*(*int32)(unsafe.Add(a, uint32(Fb))) = Fc
	if cI == 0 {
		fB = ar
		cM = G
		fC = fn
		fD = fo
		fE = fp
		goto V
	}
	cJ = cI & -4
	switch cI&3 - 1 {
	case 0:
		goto bO
	case 1:
		goto bP
	case 2:
		goto bQ
	default:
	}
	fz = cJ + 12
W:
	j1 = *(*int32)(unsafe.Add(a, uint32(G)+88))
	Fw = *(*int32)(unsafe.Add(a, uint32(fz)))
	Fx = *(*int32)(unsafe.Add(a, uint32(Fw)))
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)))
	fA = *(*int32)(unsafe.Add(a, uint32(Fy)+4))
	Fz = *(*int32)(unsafe.Add(a, uint32(fA)+792))
	*(*int32)(unsafe.Add(a, uint32(fA)+792)) = Fz + 1
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = fA
	FA = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+84)) = FA
	m.StepsLeft = b - 1
	Fn6514(m, G, cI)
	a = m.M
	b = m.StepsLeft
	j2 = *(*int32)(unsafe.Add(a, uint32(G)+88))
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = j1
	if j1 != 0 {
		goto bR
	}
	sq = 0
bS:
	*(*int32)(unsafe.Add(a, uint32(G)+84)) = sq
	if j2 == 0 {
		fB = ar
		cM = G
		fC = fn
		fD = fo
		fE = fp
		goto V
	}
	FC = *(*int32)(unsafe.Add(a, uint32(j2)+792))
	*(*int32)(unsafe.Add(a, uint32(j2)+792)) = FC - 1
	fB = ar
	cM = G
	fC = fn
	fD = fo
	fE = fp
V:
	if fD == 0 {
		goto bT
	}
bU:
	FE = base.B2i32(fE != 0)
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cM)+1032)), uint32(FE))
	m.G0 = fB + 400
	m.StepsLeft = b
	return fC
bs:
	sG = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+1028)), uint32(sG))
	goto bt
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
n:
	p5 = 0
	B6 = m.G0
	ef = B6 - 16
	m.G0 = ef
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = p5
	*(*int32)(unsafe.Add(a, uint32(ef))) = p5
	m.StepsLeft = b - 1
	B7 = Fn10873(m, 8584077, ef)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = B7
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
S:
	a8 = 1
	aI = ig
	a9 = ih
	ba = ii
	bb = ij
	bc = ik
	bd = il
	be = im
	goto z
bV:
	om = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if om != 0 {
		goto bW
	}
	b2 = c
	aG = x
	d6 = ae
	d7 = l0
	d8 = l1
	d9 = O
	ea = af
	eb = as
bX:
	if aG == 0 {
		ig = b2
		ih = d6
		ii = d7
		ij = d8
		ik = d9
		il = ea
		im = eb
		goto S
	}
	BL = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(b2)+96))
	b3 = 0
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b3) < uint32(aG) {
		goto bZ
	}
	B4 = m.G0
	ec = B4 - 16
	m.G0 = ec
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(ec))) = b3
	m.StepsLeft = b - 1
	B5 = Fn10873(m, 8584077, ec)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = B5
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8598208
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	e = c + 108
	fQ = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+72)) = uint8(fQ)
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = fQ
	j9 = c + 112
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+36)))
	if sJ&1 == fQ {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 2
	m.StepsLeft = b - 1
	sM = Fn7120(m, j9, z, 0)
	a = m.M
	b = m.StepsLeft
	sN = *(*int32)(unsafe.Add(a, uint32(e)+68))
	switch sN - 1 {
	case 0:
		goto X
	case 1:
		goto b2
	default:
	}
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if ki != 2 {
		goto b3
	}
	sY = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if sY == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn6589(m, e)
	a = m.M
	b = m.StepsLeft
	goto i
b4:
	sZ = *(*int32)(unsafe.Add(a, uint32(c)+176))
	fS = sZ
	w = cO
	ag = cP
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch fS {
	case 0:
		x = w
		A = ag
		goto l
	case 1:
		goto b5
	case 2:
		goto b6
	default:
		goto D
	}
X:
	sT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if sT != 8 {
		goto i
	}
	kf = *(*int32)(unsafe.Add(a, uint32(e)))
	sU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(sU)))
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+72)))
	if sV == 1 {
		goto b7
	}
	kh = kf
b8:
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 2
	m.StepsLeft = b - 1
	sX = Fn7120(m, j9, kh, fR)
	a = m.M
	b = m.StepsLeft
	goto i
b1:
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 1
	sK = *(*int32)(unsafe.Add(a, uint32(z)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	ka = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ka)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = sK
	kb = *(*int32)(unsafe.Add(a, uint32(z)+120))
	if kb == ka {
		goto X
	}
	sL = *(*int32)(unsafe.Add(a, uint32(kb)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = sL
	goto X
b2:
	sO = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if sO != 0 {
		goto i
	}
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	if sP&1 == 0 {
		goto i
	}
	kc = *(*int32)(unsafe.Add(a, uint32(e)))
	kd = *(*int32)(unsafe.Add(a, uint32(e)+60))
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+72)))
	if sQ == 1 {
		goto b9
	}
	ke = kc
ca:
	*(*int32)(unsafe.Add(a, uint32(sM))) = kd
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ke
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	sS = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(sS)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 6
	goto i
b9:
	*(*int32)(unsafe.Add(a, uint32(kc)+36)) = kd
	sR = *(*int32)(unsafe.Add(a, uint32(e)))
	ke = sR
	goto ca
b7:
	if fR != 0 {
		goto cb
	}
	kg = 0
cc:
	*(*int32)(unsafe.Add(a, uint32(kf)+36)) = kg
	sW = *(*int32)(unsafe.Add(a, uint32(e)))
	kh = sW
	goto b8
cb:
	kg = fR | 1
	goto cc
aB:
	goto b4
b3:
	if uint32(ki) < 2 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	switch kk {
	case 0:
		goto cd
	case 1:
		goto ce
	default:
		aO = w
		aP = ag
	}
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tT = *(*int32)(unsafe.Add(a, uint32(e)+68))
	switch tT - 1 {
	case 0:
		goto cf
	case 1:
		goto cg
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	s0 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if s0 == 0 {
		x = w
		A = ag
		goto l
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	kk = s1
	goto aD
b5:
	kj = *(*int32)(unsafe.Add(a, uint32(c)+116))
	switch kj - 3 {
	case 0, 5:
		x = w
		A = ag
		goto l
	default:
		kk = kj
		goto aD
	}
cd:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(j8))) = u
	*(*int64)(unsafe.Add(a, uint32(j8)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(j7))) = u
	*(*int64)(unsafe.Add(a, uint32(j7)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(fP))) = u
	*(*int64)(unsafe.Add(a, uint32(fP)+8)) = u
	P = 0
	*(*int32)(unsafe.Add(a, uint32(fP)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(fO))) = u
	*(*int64)(unsafe.Add(a, uint32(fO)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(fO)+16)) = P
	tz = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = c + 184 | 4
	tA = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+196)) = uint8(tA)
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = cN
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 25432296
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = tz
	*(*int32)(unsafe.Add(a, uint32(fN)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(fN)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(fN))) = u
	*(*int64)(unsafe.Add(a, uint32(fM))) = u
	*(*int64)(unsafe.Add(a, uint32(fM)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(fM)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(fL))) = u
	*(*int64)(unsafe.Add(a, uint32(fL)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(fL)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+412)) = 256
	*(*uint8)(unsafe.Add(a, uint32(c)+452)) = uint8(P)
	m.StepsLeft = b - 1
	Fn4940(m, c+184, c+112)
	a = m.M
	b = m.StepsLeft
	c1 = w
	kL = ag
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tB = *(*int32)(unsafe.Add(a, uint32(c)+424))
	tC = *(*int32)(unsafe.Add(a, uint32(l1)))
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+12))
	m.StepsLeft = b - 1
	tE = m.T0[tD].(func(*base.Module, int32, int32) int32)(m, l1, tB)
	a = m.M
	b = m.StepsLeft
	if tE != 0 {
		goto ci
	}
	f1 = c1
	f2 = kL
cj:
	tK = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if tK == 0 {
		goto aE
	}
	tL = *(*int32)(unsafe.Add(a, uint32(c)+400))
	tM = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if uint32(tM) <= uint32(tL) {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn4946(m, c+184)
	a = m.M
	b = m.StepsLeft
	c1 = f1
	kL = f2
	goto ch
ce:
	s2 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	fT = *(*int32)(unsafe.Add(a, uint32(s2)+12))
	kl = fT & 3
	if 2 <= uint32(kl) {
		goto ck
	}
	fV = fT & -4
	s6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fV)))))
	if s6&1 != 0 {
		goto cl
	}
	cQ = fV
cm:
	s8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cQ)))))
	if s8&1 != 0 {
		goto cn
	}
	km = cQ
co:
	ta = *(*int32)(unsafe.Add(a, uint32(km+32)))
	ah = ta
aF:
	tb = *(*int32)(unsafe.Add(a, uint32(l1)))
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+12))
	m.StepsLeft = b - 1
	td = m.T0[tc].(func(*base.Module, int32, int32) int32)(m, l1, ah)
	a = m.M
	b = m.StepsLeft
	if td == 0 {
		aO = w
		aP = ag
		goto o
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ko = *(*int32)(unsafe.Add(a, uint32(kn-16)))
	if ko&2 != 0 {
		goto cp
	}
	kt = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if ko&256 == 0 {
		goto cq
	}
	to = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ky = *(*int32)(unsafe.Add(a, uint32(to)+776))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+152))
	tp = *(*int32)(unsafe.Add(a, uint32(ky)+148))
	kA = 20
	kB = kz + 1
	cZ = tp + kz*kA - kA
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kC = kB - 1
	if kC == 0 {
		goto b0
	}
	tq = *(*int32)(unsafe.Add(a, uint32(cZ)))
	kD = cZ - 20
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	ts = *(*int32)(unsafe.Add(a, uint32(cZ+4)))
	if tr+ts != kt {
		kB = kC
		cZ = kD
		goto cr
	}
	kE = 0
	kF = kD + 24
cs:
	tt = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if w == tt {
		goto ct
	}
	kG = w
cu:
	c0 = kG + 1
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c0
	if c0 == 0 {
		goto n
	}
	kH = *(*int32)(unsafe.Add(a, uint32(c)+96))
	kI = 24
	aN = kH + c0*kI
	*(*int32)(unsafe.Add(a, uint32(aN-kI))) = ah
	tw = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	tx = *(*int32)(unsafe.Add(a, uint32(tw&-4)+24))
	*(*int32)(unsafe.Add(a, uint32(aN-16))) = kE
	*(*int32)(unsafe.Add(a, uint32(aN-20))) = tx
	kJ = aN - 3
	kK = 0
	*(*uint16)(unsafe.Add(a, uint32(kJ))) = uint16(kK)
	ty = 1
	*(*uint8)(unsafe.Add(a, uint32(aN-4))) = uint8(ty)
	*(*uint8)(unsafe.Add(a, uint32(kJ)+2)) = uint8(kK)
	FF = *(*int64)(unsafe.Add(a, uint32(kF)))
	*(*int64)(unsafe.Add(a, uint32(aN-12))) = FF
	aO = c0
	aP = kH
	goto o
ck:
	if kl == 3 {
		goto C
	}
	fU = fT & -4
	s3 = 0
	s4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fU)))))
	if s4&1 == s3 {
		ah = fU
		goto aF
	}
	s5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fU)))))
	ah = s5 & -8
	goto aF
cl:
	s7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fV)))))
	cQ = s7 & -8
	goto cm
cn:
	s9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cQ)))))
	km = s9 & -8
	goto co
cp:
	te = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if w == te {
		goto cv
	}
	kp = w
cw:
	cR = kp + 1
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cR
	if cR == 0 {
		goto n
	}
	kq = *(*int32)(unsafe.Add(a, uint32(c)+96))
	kr = 24
	fW = kq + cR*kr
	*(*int32)(unsafe.Add(a, uint32(fW-kr))) = ah
	th = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ti = *(*int32)(unsafe.Add(a, uint32(th&-4)+24))
	ks = fW - 16
	sr = 0
	*(*int64)(unsafe.Add(a, uint32(ks))) = sr
	*(*int64)(unsafe.Add(a, uint32(ks)+8)) = sr
	*(*int32)(unsafe.Add(a, uint32(fW-20))) = ti
	aO = cR
	aP = kq
	goto o
cv:
	m.StepsLeft = b - 1
	tf = Fn4316(m, c+92)
	a = m.M
	b = m.StepsLeft
	if tf == 0 {
		goto h
	}
	tg = *(*int32)(unsafe.Add(a, uint32(c)+100))
	kp = tg
	goto cw
cq:
	tj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(tj&-4)+24))
	ku = *(*int32)(unsafe.Add(a, uint32(cS)+28))
	kv = ku + cS
	if kv != 0 {
		goto cx
	}
	fX = 4
cy:
	tk = *(*int32)(unsafe.Add(a, uint32(cS)+32))
	kw = tk - ku
	kx = int32(uint32(kw) >> 3)
	if uint32(kw) < 8 {
		cY = 0
		goto aG
	}
	tl = *(*int32)(unsafe.Add(a, uint32(cS)))
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	cT = kt - tm
	fY = kx
	cU = 0
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int32(uint32(fY-cU)>>1) + cU
	cW = *(*int32)(unsafe.Add(a, uint32(fX+cV<<3)))
	if cW == cT {
		goto cA
	}
	tn = base.B2i32(uint32(cT) < uint32(cW))
	if uint32(cT) < uint32(cW) {
		goto cB
	}
	cX = fY
cC:
	if uint32(cT) < uint32(cW) {
		goto cD
	}
	fZ = cV + 1
cE:
	if cX != fZ {
		fY = cX
		cU = fZ
		goto cz
	}
	cY = cX
aG:
	if uint32(kx) <= uint32(cY) {
		goto a
	}
	kE = kn - 48
	kF = fX + cY<<3
	goto cs
cx:
	fX = kv
	goto cy
cA:
	cY = cV
	goto aG
cB:
	cX = cV
	goto cC
cD:
	fZ = cU
	goto cE
ct:
	m.StepsLeft = b - 1
	tu = Fn4316(m, c+92)
	a = m.M
	b = m.StepsLeft
	if tu == 0 {
		goto h
	}
	tv = *(*int32)(unsafe.Add(a, uint32(c)+100))
	kG = tv
	goto cu
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 25432296
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+452)))
	if 3 <= uint32(tQ) {
		goto A
	}
	tR = *(*int32)(unsafe.Add(a, uint32(c)+192))
	tS = *(*int32)(unsafe.Add(a, uint32(c)+188))
	*(*int32)(unsafe.Add(a, uint32(tR))) = tS
	aO = f1
	aP = f2
	goto o
cF:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 25432296
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+452)))
	if 2 < uint32(tN) {
		goto A
	}
	tO = *(*int32)(unsafe.Add(a, uint32(c)+192))
	tP = *(*int32)(unsafe.Add(a, uint32(c)+188))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tP
	goto h
ci:
	kM = *(*int32)(unsafe.Add(a, uint32(c)+424))
	tF = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if c1 == tF {
		goto cG
	}
	kN = c1
cH:
	c2 = kN + 1
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c2
	if c2 == 0 {
		goto n
	}
	kO = *(*int32)(unsafe.Add(a, uint32(c)+96))
	kP = 24
	f0 = kO + c2*kP
	*(*int32)(unsafe.Add(a, uint32(f0-kP))) = kM
	tI = *(*int32)(unsafe.Add(a, uint32(kM)+4))
	tJ = *(*int32)(unsafe.Add(a, uint32(tI&-4)+24))
	kQ = f0 - 16
	ss = 0
	*(*int64)(unsafe.Add(a, uint32(kQ))) = ss
	*(*int64)(unsafe.Add(a, uint32(kQ)+8)) = ss
	*(*int32)(unsafe.Add(a, uint32(f0-20))) = tJ
	f1 = c2
	f2 = kO
	goto cj
cG:
	m.StepsLeft = b - 1
	tG = Fn4316(m, c+92)
	a = m.M
	b = m.StepsLeft
	if tG == 0 {
		goto cF
	}
	tH = *(*int32)(unsafe.Add(a, uint32(c)+100))
	kN = tH
	goto cH
cI:
	fS = c4
	w = aO
	ag = aP
	goto aC
aH:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if c4 != 2 {
		goto cJ
	}
	ub = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if ub != 0 {
		goto o
	}
	goto cI
p:
	t0 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	switch t0 - 1 {
	case 0:
		goto cK
	case 1:
		goto cL
	default:
	}
E:
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4934(m, f3)
	a = m.M
	b = m.StepsLeft
	goto p
cg:
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, c+112, tZ)
	a = m.M
	b = m.StepsLeft
	goto p
cf:
	f3 = c + 112
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+72)))
	if tU != 1 {
		goto aI
	}
	tV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch tV {
	case 0, 1:
		kR = f3
	default:
		goto aI
	case 7:
		goto cM
	}
cN:
	c3 = *(*int32)(unsafe.Add(a, uint32(kR)))
	m.StepsLeft = b - 1
	Fn4934(m, f3)
	a = m.M
	b = m.StepsLeft
	if c3 == 0 {
		goto p
	}
	kS = *(*int32)(unsafe.Add(a, uint32(e)))
	tY = *(*int32)(unsafe.Add(a, uint32(kS)+36))
	if tY == c3 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(kS)+36)) = c3
	*(*int32)(unsafe.Add(a, uint32(c3-4))) = 9
	goto p
cM:
	tW = *(*int32)(unsafe.Add(a, uint32(e)+28))
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+120))
	kR = tX + 20
	goto cN
cL:
	t6 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if t6 != 0 {
		goto E
	}
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	if t7&1 == 0 {
		goto E
	}
	kW = *(*int32)(unsafe.Add(a, uint32(e)))
	kX = *(*int32)(unsafe.Add(a, uint32(e)+60))
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+72)))
	if t8 == 1 {
		goto cO
	}
	kY = kW
cP:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = kY
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	ua = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ua)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = kX
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 1
	goto E
cK:
	t1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if t1 != 8 {
		goto E
	}
	kT = *(*int32)(unsafe.Add(a, uint32(e)))
	t2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(t2)))
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+72)))
	if t3 == 1 {
		goto cQ
	}
	kV = kT
cR:
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 2
	m.StepsLeft = b - 1
	t5 = Fn7120(m, c+112, kV, f4)
	a = m.M
	b = m.StepsLeft
	goto aH
cQ:
	if f4 != 0 {
		goto cS
	}
	kU = 0
cT:
	*(*int32)(unsafe.Add(a, uint32(kT)+36)) = kU
	t4 = *(*int32)(unsafe.Add(a, uint32(e)))
	kV = t4
	goto cR
cS:
	kU = f4 | 1
	goto cT
cO:
	*(*int32)(unsafe.Add(a, uint32(kW)+36)) = kX
	t9 = *(*int32)(unsafe.Add(a, uint32(e)))
	kY = t9
	goto cP
cJ:
	if uint32(c4) < 2 {
		fS = c4
		w = aO
		ag = aP
		goto aC
	}
	goto D
bx:
	k1 = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	ug = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if c5 == ug {
		goto cU
	}
	k2 = c5
cV:
	c6 = k2 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c6
	if c6 == 0 {
		goto n
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	k4 = 24
	f5 = k3 + c6*k4
	*(*int32)(unsafe.Add(a, uint32(f5-k4))) = k1
	uj = *(*int32)(unsafe.Add(a, uint32(k1)+4))
	uk = *(*int32)(unsafe.Add(a, uint32(uj&-4)+24))
	k5 = f5 - 16
	st = 0
	*(*int64)(unsafe.Add(a, uint32(k5))) = st
	*(*int64)(unsafe.Add(a, uint32(k5)+8)) = st
	*(*int32)(unsafe.Add(a, uint32(f5-20))) = uk
	c7 = c6
	c8 = k3
	goto by
cU:
	m.StepsLeft = b - 1
	uh = Fn4316(m, c+92)
	a = m.M
	b = m.StepsLeft
	if uh == 0 {
		goto h
	}
	ui = *(*int32)(unsafe.Add(a, uint32(c)+100))
	k2 = ui
	goto cV
bz:
	lc = lb
	ld = k9 & 536870908
	aQ = A
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	un = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	c9 = 0
	uo = *(*int32)(unsafe.Add(a, uint32(aQ+32)))
	up = *(*int32)(unsafe.Add(a, uint32(aQ+56)))
	uq = *(*int32)(unsafe.Add(a, uint32(aQ+80)))
	f7 = lc + base.B2i32(un != c9) + base.B2i32(uo != c9) + base.B2i32(up != c9) + base.B2i32(uq != c9)
	le = aQ + 96
	lf = ld - 4
	if lf != 0 {
		lc = f7
		ld = lf
		aQ = le
		goto cW
	}
	if la == 0 {
		bx = f7
		goto bC
	}
	lg = f7
	lh = le
	goto bA
T:
	uY = *(*int32)(unsafe.Add(a, uint32(l1)))
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	m.StepsLeft = b - 1
	lO = m.T0[uZ].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	if lO != 0 {
		goto cX
	}
	l7 = 0
	vc = *(*int32)(unsafe.Add(a, uint32(l1)))
	vd = *(*int32)(unsafe.Add(a, uint32(vc)+8))
	m.StepsLeft = b - 1
	l8 = m.T0[vd].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(l8)+16))
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+8)))
	if aT != 0 {
		goto cY
	}
	l9 = l7
cZ:
	gu = l9 << 2
	gv = aT + gu
	dj = gv + gu
	if aT == 0 {
		bF = gv
		dk = l7
		goto Y
	}
	vf = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1 < uint32(vf) {
		goto c0
	}
	aU = aT + 4
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = aU + gu
	if uint32(dj) <= uint32(gw) {
		bF = gw
		dk = aU
		goto Y
	}
	vg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if uint32(vg) < 2 {
		aU = aU + 4
		goto c1
	}
	bF = gw
	dk = aU
Y:
	if bF == dj {
		goto Z
	}
	gx = bF
	ma = dk
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vh = *(*int32)(unsafe.Add(a, uint32(gx)))
	dl = c + 92
	mb = 0
	vi = m.G0
	o = vi - 48
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 4294967296
	mc = o + 24
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	if md == mb {
		goto aa
	}
	bG = mb
	gy = md
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bG) < uint32(gy) {
		goto c4
	}
	m.StepsLeft = b - 1
	Fn10874(m, bG, gy)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	lD = 0
	m.StepsLeft = b - 1
	gk = Fn1061(m, gj*20)
	a = m.M
	b = m.StepsLeft
	if gk == lD {
		de = lD
		goto U
	}
	lE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if lE == 0 {
		goto aJ
	}
	gl = 20
	bA = gk
	aS = gl
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uK = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	*(*int32)(unsafe.Add(a, uint32(bA))) = uK
	lF = 4
	FI = *(*int64)(unsafe.Add(a, uint32(aS+lF)))
	*(*int64)(unsafe.Add(a, uint32(bA+lF))) = FI
	lG = 12
	FJ = *(*int64)(unsafe.Add(a, uint32(aS+lG)))
	*(*int64)(unsafe.Add(a, uint32(bA+lG))) = FJ
	lH = 20
	lI = aS + lH
	if uint32(lI) < uint32(lE*gl+gl) {
		bA = bA + lH
		aS = lI
		goto c5
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if lJ == 0 {
		goto aJ
	}
	lK = *(*int32)(unsafe.Add(a, uint32(r)))
	uL = m.G1
	gm = lK
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(gm)))
	if au == 0 {
		goto F
	}
	bB = au & -1048576
	uM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if uM == 0 {
		goto c7
	}
	uN = *(*int32)(unsafe.Add(a, uint32(au-8)))
	lL = uN & -4
c8:
	uO = *(*int32)(unsafe.Add(a, uint32(lL)))
	uP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(uO)+8))))
	if uP == 0 {
		goto F
	}
	uQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bB+int32(uint32(au)>>6)&16380-192)))))
	if int32(uint32(uQ)>>(uint(int32(uint32(au)>>3))%32))&1 != 0 {
		goto F
	}
	lM = *(*int32)(unsafe.Add(a, uint32(bB)+32))
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(lM)+16)))
	if uR == 1 {
		goto c9
	}
da:
	uV = *(*int32)(unsafe.Add(a, uint32(lM)+4))
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(au&-4096)+4)))
	uX = *(*int32)(unsafe.Add(a, uint32(uW<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, uV, au, uX)
	a = m.M
	b = m.StepsLeft
F:
	lN = gm + 20
	if uint32(lN) < uint32(lK+lJ*20) {
		gm = lN
		goto c6
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = gj
	*(*int32)(unsafe.Add(a, uint32(r))) = gk
	goto bL
bD:
	ga = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gb = ga + bx
	if base.B2i32(uint32(gb) < uint32(ga))|base.B2i32(53687091 < uint32(gb)) != 0 {
		gn = 0
		goto aA
	}
	lp = 0
	lq = (lp - base.I32_clz(gb*20-1)) & 31
	if uint32(lq) < 5 {
		gn = lp
		goto aA
	}
	lr = 20
	ls = base.I32_div_u_s(int32(1)<<(uint(lq)%32), lr)
	lt = *(*int32)(unsafe.Add(a, uint32(r)))
	if lt != lr {
		dc = lt
		gd = ga
		dd = ls
		goto ay
	}
	gj = ls
	goto ax
bF:
	gi = gg
	goto az
bH:
	lA = bz + 32
	goto bI
bJ:
	uD = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	uE = *(*int32)(unsafe.Add(a, uint32(uD)+68))
	uF = *(*int32)(unsafe.Add(a, uint32(uw+172)))
	if uE != uF {
		goto y
	}
	goto bK
c7:
	lL = bB + 32
	goto c8
c9:
	uS = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+68))
	uU = *(*int32)(unsafe.Add(a, uint32(uL+172)))
	if uT != uU {
		goto F
	}
	goto da
Z:
	gD = A
	mt = x
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	j = *(*int32)(unsafe.Add(a, uint32(gD)))
	vv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	aW = *(*int32)(unsafe.Add(a, uint32(vx)+4))
	vy = *(*int32)(unsafe.Add(a, uint32(aW)+792))
	mu = 1
	*(*int32)(unsafe.Add(a, uint32(aW)+792)) = vy + mu
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aW
	vz = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = vz
	vA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	vB = *(*int32)(unsafe.Add(a, uint32(vA&-4)+24))
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(vB)+44)))
	if vC&mu == 0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aV
	if aV != 0 {
		goto dd
	}
	oa = 0
de:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = oa
	y2 = *(*int32)(unsafe.Add(a, uint32(aW)+792))
	ob = 1
	*(*int32)(unsafe.Add(a, uint32(aW)+792)) = y2 - ob
	oc = mt - ob
	if oc != 0 {
		gD = gD + 24
		mt = oc
		goto db
	}
	od = x
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = od - 1
	aD = A + hp*24
	hq = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	y3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)+4))
	y5 = *(*int32)(unsafe.Add(a, uint32(y4&-4)+24))
	if hq == y5 {
		goto aK
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if y6 == 0 {
		goto aK
	}
	y7 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+20)))
	if y7 == 0 {
		goto dg
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(hq)))
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	za = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	zb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hr = *(*int32)(unsafe.Add(a, uint32(zb)+776))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+152))
	oe = *(*int32)(unsafe.Add(a, uint32(hr)+148))
	of = 20
	og = hs + 1
	dF = oe + hs*of - of
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oh = og - 1
	if oh == 0 {
		goto di
	}
	zc = *(*int32)(unsafe.Add(a, uint32(dF)))
	oi = dF - 20
	zd = *(*int32)(unsafe.Add(a, uint32(zc)))
	ze = *(*int32)(unsafe.Add(a, uint32(dF+4)))
	if zd+ze != y9+za {
		og = oh
		dF = oi
		goto dh
	}
	oj = oi + 36
	zf = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = zf + 1
dj:
	ol = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	zh = *(*int32)(unsafe.Add(a, uint32(ol)+32))
	*(*int32)(unsafe.Add(a, uint32(ol)+32)) = zh | 256
aK:
	if hp != 0 {
		od = hp
		goto df
	}
	goto bV
cX:
	df = c + 92
	lP = 0
	u0 = m.G0
	n = u0 - 48
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 4294967296
	lQ = n + 24
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(df)+8))
	if lR == lP {
		goto ab
	}
	bC = lP
	gp = lR
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bC) < uint32(gp) {
		goto dl
	}
	m.StepsLeft = b - 1
	Fn10874(m, bC, gp)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	if l5 == 0 {
		goto h
	}
	goto Z
aL:
	l6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if lQ != l6 {
		goto dn
	}
do:
	m.G0 = n + 48
	goto dm
dp:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	l5 = 0
	goto aL
ab:
	l4 = 1
	m.StepsLeft = b - 1
	Fn4917(m, l0, n+12, l4, 0)
	a = m.M
	b = m.StepsLeft
	l5 = l4
	goto aL
aM:
	if gt != di {
		bC = gt
		gp = di
		goto dk
	}
	goto ab
dl:
	u1 = *(*int32)(unsafe.Add(a, uint32(df)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(u1+bC*24)))
	u2 = *(*int32)(unsafe.Add(a, uint32(bD&-1048576)+32))
	if u2 != lO {
		goto ac
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if dg&3 != 0 {
		dh = dg
		goto aN
	}
	lS = *(*int32)(unsafe.Add(a, uint32(dg)+28))
	if lS == 0 {
		dh = dg
		goto aN
	}
	FK = *(*int64)(unsafe.Add(a, uint32(lS)+88))
	lT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	u3 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if lT == u3 {
		goto dq
	}
	lU = lT
dr:
	gq = lU + 1
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = gq
	if gq == 0 {
		goto ds
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	lV = 12
	lW = u6 + gq*lV
	*(*int64)(unsafe.Add(a, uint32(lW-8))) = FK
	*(*int32)(unsafe.Add(a, uint32(lW-lV))) = bD
	u7 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	dh = u7
aN:
	if dh&3 != 0 {
		goto ac
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(dh)+24))
	if u8 == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = bD
	u9 = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+44)) = uint8(u9)
	m.StepsLeft = b - 1
	Fn6653(m, n+36)
	a = m.M
	b = m.StepsLeft
ac:
	gr = bC + 1
	di = *(*int32)(unsafe.Add(a, uint32(df)+8))
	if uint32(di) <= uint32(gr) {
		gt = gr
		goto aM
	}
	lX = *(*int32)(unsafe.Add(a, uint32(df)+4))
	bE = gr
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	va = *(*int32)(unsafe.Add(a, uint32(lX+bE*24)))
	gs = lX
	lY = 0
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vb = *(*int32)(unsafe.Add(a, uint32(gs)))
	if va != vb {
		goto dv
	}
	l2 = bE + 1
	if di != l2 {
		bE = l2
		goto dt
	}
	goto ab
ds:
	l3 = 0
	m.StepsLeft = b - 1
	Fn10874(m, l3, l3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	m.StepsLeft = b - 1
	u4 = Fn2399(m, n+12)
	a = m.M
	b = m.StepsLeft
	if u4 == 0 {
		goto dp
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	lU = u5
	goto dr
dv:
	lZ = lY + 1
	if lZ != bE {
		gs = gs + 24
		lY = lZ
		goto du
	}
	gt = bE
	goto aM
dn:
	m.StepsLeft = b - 1
	Fn1062(m, l6)
	a = m.M
	b = m.StepsLeft
	goto do
cY:
	l9 = int32(1) << (uint(32-ve) % 32)
	goto cZ
c0:
	bF = gv
	dk = aT
	goto Y
dw:
	if mp == 0 {
		goto h
	}
	mr = 4
	bJ = gx + mr
	dp = ma + mr
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dj) <= uint32(bJ) {
		goto dy
	}
	ms = 4
	vu = *(*int32)(unsafe.Add(a, uint32(dp)))
	if uint32(vu) < 2 {
		bJ = bJ + ms
		dp = dp + ms
		goto dx
	}
dy:
	if bJ != dj {
		gx = bJ
		ma = dp
		goto c2
	}
	goto Z
aO:
	mq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if mc != mq {
		goto dz
	}
dA:
	m.G0 = o + 48
	goto dw
dB:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	mp = 0
	goto aO
aa:
	mo = 1
	m.StepsLeft = b - 1
	Fn4917(m, l0, o+12, mo, 0)
	a = m.M
	b = m.StepsLeft
	mp = mo
	goto aO
aP:
	if gC != do {
		bG = gC
		gy = do
		goto c3
	}
	goto aa
c4:
	vj = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(vj+bG*24)))
	vk = *(*int32)(unsafe.Add(a, uint32(bH&-1048576)+32))
	if vk != vh {
		goto ad
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if dm&3 != 0 {
		dn = dm
		goto aQ
	}
	me = *(*int32)(unsafe.Add(a, uint32(dm)+28))
	if me == 0 {
		dn = dm
		goto aQ
	}
	FL = *(*int64)(unsafe.Add(a, uint32(me)+88))
	mf = *(*int32)(unsafe.Add(a, uint32(o)+16))
	vl = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if mf == vl {
		goto dC
	}
	mg = mf
dD:
	gz = mg + 1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = gz
	if gz == 0 {
		goto dE
	}
	vo = *(*int32)(unsafe.Add(a, uint32(o)+12))
	mh = 12
	mi = vo + gz*mh
	*(*int64)(unsafe.Add(a, uint32(mi-8))) = FL
	*(*int32)(unsafe.Add(a, uint32(mi-mh))) = bH
	vp = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	dn = vp
aQ:
	if dn&3 != 0 {
		goto ad
	}
	vq = *(*int32)(unsafe.Add(a, uint32(dn)+24))
	if vq == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = bH
	vr = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+44)) = uint8(vr)
	m.StepsLeft = b - 1
	Fn6653(m, o+36)
	a = m.M
	b = m.StepsLeft
ad:
	gA = bG + 1
	do = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	if uint32(do) <= uint32(gA) {
		gC = gA
		goto aP
	}
	mj = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	bI = gA
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vs = *(*int32)(unsafe.Add(a, uint32(mj+bI*24)))
	gB = mj
	mk = 0
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vt = *(*int32)(unsafe.Add(a, uint32(gB)))
	if vs != vt {
		goto dH
	}
	mm = bI + 1
	if do != mm {
		bI = mm
		goto dF
	}
	goto aa
dE:
	mn = 0
	m.StepsLeft = b - 1
	Fn10874(m, mn, mn)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	m.StepsLeft = b - 1
	vm = Fn2399(m, o+12)
	a = m.M
	b = m.StepsLeft
	if vm == 0 {
		goto dB
	}
	vn = *(*int32)(unsafe.Add(a, uint32(o)+16))
	mg = vn
	goto dD
dH:
	ml = mk + 1
	if ml != bI {
		gB = gB + 24
		mk = ml
		goto dG
	}
	gC = bI
	goto aP
dz:
	m.StepsLeft = b - 1
	Fn1062(m, mq)
	a = m.M
	b = m.StepsLeft
	goto dA
dc:
	vD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	su = *(*int64)(unsafe.Add(a, uint32(vD+24)))
	if su&-4294967296 == -523986010112 {
		goto m
	}
	mv = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(su))+60))
	if mv != 0 {
		goto dI
	}
	mw = 0
dJ:
	FM = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 8560413
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = FM
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = mw
	m.StepsLeft = b - 1
	Fn4977(m, 36, 8451735, c - -64)
	a = m.M
	b = m.StepsLeft
	vF = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	gE = *(*int32)(unsafe.Add(a, uint32(vF)+2308))
	vG = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+160)))
	vH = 1
	*(*uint8)(unsafe.Add(a, uint32(gE)+160)) = uint8(vH)
	vI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	vJ = Fn4980(m, vI&-4, j)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+2060)) = ai
	if ai != 0 {
		goto dK
	}
dL:
	vV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	vY = *(*int32)(unsafe.Add(a, uint32(vX)+4))
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)+832))
	v0 = *(*int32)(unsafe.Add(a, uint32(j)+44))
	v1 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = v1 + 1
	v2 = m.G1
	my = v2 + 164
	*(*int32)(unsafe.Add(a, uint32(my))) = c + 2052
	*(*int32)(unsafe.Add(a, uint32(c)+2052)) = l0
	v3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+2056)) = v3
	mz = 16
	*(*int32)(unsafe.Add(a, uint32(c)+2040)) = l0 + mz
	*(*int32)(unsafe.Add(a, uint32(c)+2048)) = j
	v4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + 2040
	*(*int32)(unsafe.Add(a, uint32(c)+2044)) = v4
	gF = 0
	v5 = m.G0
	aX = v5 - mz
	m.G0 = aX
	aj = c + 2048
	gG = *(*int32)(unsafe.Add(a, uint32(aj)))
	v6 = *(*int32)(unsafe.Add(a, uint32(gG)+12))
	sv = *(*int64)(unsafe.Add(a, uint32(v6+24)))
	if sv&-4294967296 != -523986010112 {
		goto dM
	}
	goto m
dI:
	vE = *(*int32)(unsafe.Add(a, uint32(mv)))
	mw = vE
	goto dJ
dK:
	vK = 8473888
	vL = 0
	vM = c + 2060
	mx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)+8))))
	vN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(vN) <= uint32(mx) {
		goto dN
	}
dO:
	vO = 4
	vP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)+4))))
	bK = vP + mx*40
	vQ = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bK))), uint32(vK))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bK)+4)), uint32(vL))
	vR = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bK)+8)), uint32(vM))
	vS = 983041
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bK)+32)), uint32(vS))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bK)+24)), uint32(vQ))
	vT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)+8))))
	vU = vT + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ai)+8)), uint32(vU))
	goto dL
dN:
	m.StepsLeft = b - 1
	Fn5250(m, ai)
	a = m.M
	b = m.StepsLeft
	goto dO
dP:
	if dx != 0 {
		goto dQ
	}
	yk = *(*int32)(unsafe.Add(a, uint32(c)+2040))
	yl = *(*int32)(unsafe.Add(a, uint32(c)+2044))
	*(*int32)(unsafe.Add(a, uint32(yk))) = yl
	*(*int32)(unsafe.Add(a, uint32(my))) = 0
	ym = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ym - 1
	hi = *(*int32)(unsafe.Add(a, uint32(c)+2060))
	if hi != 0 {
		goto dR
	}
dS:
	yq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	nY = yq & -4
	yr = int32(*(*uint8)(unsafe.Add(a, uint32(nY)+37)))
	if yr == 2 {
		goto dT
	}
dU:
	m.StepsLeft = b - 1
	Fn4979(m, nY, j, vJ)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(gE)+160)) = uint8(vG)
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if a2 == 0 {
		goto ae
	}
	yw = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bU = 0
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bU) < uint32(a2) {
		goto dW
	}
	yX = m.G0
	dE = yX - 16
	m.G0 = dE
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(dE))) = bU
	m.StepsLeft = b - 1
	yY = Fn10873(m, 8584077, dE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = yY
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	mA = 3
	mB = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(sv))+60))
	if mB != 0 {
		goto dX
	}
	mC = 0
dY:
	FN = *(*int64)(unsafe.Add(a, uint32(gG)+32))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = gG
	*(*int64)(unsafe.Add(a, uint32(aX)+4)) = FN
	*(*int32)(unsafe.Add(a, uint32(aX))) = mC
	m.StepsLeft = b - 1
	Fn4977(m, 30, 8592390, aX)
	a = m.M
	b = m.StepsLeft
	v8 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	gH = *(*int32)(unsafe.Add(a, uint32(v8)+2308))
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+160)))
	wa = 1
	*(*uint8)(unsafe.Add(a, uint32(gH)+160)) = uint8(wa)
	gI = *(*int32)(unsafe.Add(a, uint32(aj)))
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(gI)+4)))
	if wb&3 != 0 {
		goto dZ
	}
	gJ = gI
d0:
	we = int32(*(*uint8)(unsafe.Add(a, uint32(gJ)+45)))
	if we&4 != 0 {
		goto aR
	}
	wf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(wf)+832)))
	if wg&4 == 0 {
		goto d1
	}
d2:
	m.StepsLeft = b - 1
	wi = Fn6885(m, gJ, l0)
	a = m.M
	b = m.StepsLeft
	if wi == 0 {
		dx = gF
		goto G
	}
aR:
	wj = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if wj != 0 {
		goto af
	}
	wk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	wl = *(*int32)(unsafe.Add(a, uint32(wk)+776))
	av = *(*int32)(unsafe.Add(a, uint32(wl)+440))
	if av == 0 {
		goto af
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aj)))
	wm = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	sw = *(*int64)(unsafe.Add(a, uint32(wm+24)))
	if sw&-4294967296 != -523986010112 {
		goto d3
	}
	goto m
dX:
	v7 = *(*int32)(unsafe.Add(a, uint32(mB)))
	mC = v7
	goto dY
G:
	*(*uint8)(unsafe.Add(a, uint32(gH)+160)) = uint8(v9)
	m.G0 = aX + 16
	goto dP
dZ:
	m.StepsLeft = b - 1
	wc = Fn4972(m, gI, l0)
	a = m.M
	b = m.StepsLeft
	if wc == 0 {
		dx = gF
		goto G
	}
	wd = *(*int32)(unsafe.Add(a, uint32(aj)))
	gJ = wd
	goto d0
d1:
	wh = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if wh&1 == 0 {
		goto aR
	}
	goto d2
af:
	wD = *(*int32)(unsafe.Add(a, uint32(aj)))
	wE = *(*int32)(unsafe.Add(a, uint32(wD)+4))
	bM = wE & -4
	wF = m.G0
	k = wF - 32
	m.G0 = k
	mP = 1
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+39)))
	if mQ&4 != 0 {
		g2 = mP
		goto aS
	}
	wG = *(*int32)(unsafe.Add(a, uint32(aj)))
	mR = *(*int32)(unsafe.Add(a, uint32(wG)+8))
	if mR != 0 {
		goto d4
	}
d5:
	wJ = mQ | 4
	*(*uint8)(unsafe.Add(a, uint32(bM)+39)) = uint8(wJ)
	g2 = mP
aS:
	m.G0 = k + 32
	if g2 == 0 {
		dx = gF
		goto G
	}
	if base.B2i32(vZ&mA == mA)|base.B2i32(v0&2048|1 != 0) != 0 {
		goto d6
	}
d7:
	dx = 1
	goto G
q:
	goto af
d3:
	mD = base.I32_wrap_i64(sw)
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+64))
	if mE == 0 {
		goto q
	}
	wn = *(*int32)(unsafe.Add(a, uint32(mD)+68))
	if wn != 0 {
		goto q
	}
	wo = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	mF = 5
	mG = base.I32_rotl((wo^base.I32_rotl(mE, mF))*-1640531527, mF)
	mH = *(*int32)(unsafe.Add(a, uint32(bL)+20))
	if mG == mH {
		goto q
	}
	H = (mG ^ mH) * -1640531527
	dq = int32(1) << (uint(H&7) % 32)
	dr = av + 36
	mI = int32(uint32(H) >> 3)
	gK = dr + mI&32767
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	if dq&mJ != 0 {
		goto d8
	}
d9:
	wq = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[6])))
	mK = wq + 1
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[6]))) = mK
	if 17125 <= uint32(mK) {
		goto ea
	}
	mL = mJ
eb:
	ws = int32(int64(mL) | int64(dq))
	*(*uint8)(unsafe.Add(a, uint32(gK))) = uint8(ws)
	mM = dr + int32(uint32(H)>>17)
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(mM))))
	wu = int32(int64(wt) | int64(int32(1)<<(uint(int32(uint32(H)>>14)&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(mM))) = uint8(wu)
ec:
	ds = av + 32808
	gL = ds + mI&8191
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	if dq&wv != 0 {
		goto ed
	}
ee:
	wx = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[7])))
	mN = wx + 1
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[7]))) = mN
	if 4282 <= uint32(mN) {
		goto ef
	}
eg:
	wy = *(*int32)(unsafe.Add(a, uint32(bL)+44))
	*(*int32)(unsafe.Add(a, uint32(bL)+44)) = wy & -1048577
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	wA = int32(int64(wz) | int64(dq))
	*(*uint8)(unsafe.Add(a, uint32(gL))) = uint8(wA)
	mO = ds + int32(uint32(H)>>19)
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(mO))))
	wC = int32(int64(wB) | int64(int32(1)<<(uint(int32(uint32(H)>>16)&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(mO))) = uint8(wC)
	goto q
d8:
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(dr+int32(uint32(H)>>17)))))
	if int32(uint32(wp)>>(uint(int32(uint32(H)>>14)&7)%32))&1 != 0 {
		goto ec
	}
	goto d9
ea:
	base.MemoryFill(m, dr, int32(0), int32(32772))
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	mL = wr
	goto eb
ed:
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(H)>>19)))))
	if int32(uint32(ww)>>(uint(int32(uint32(H)>>16)&7)%32))&1 != 0 {
		goto q
	}
	goto ee
ef:
	base.MemoryFill(m, ds, int32(0), int32(8196))
	goto eg
aT:
	goto a
eh:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
	mS = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = mS
	wK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mT = k + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = mT
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = wK
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = mS
	wL = *(*int32)(unsafe.Add(a, uint32(aj)))
	gM = *(*int32)(unsafe.Add(a, uint32(wL)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = gM
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + 8
	aw = gM + 16
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = mT
	sx = *(*int64)(unsafe.Add(a, uint32(gM+40)))
	if base.B2i32(sx&-4294967296 == -523986010112)|base.B2i32(sx&4294967295 == 0) != 0 {
		ax = aw
		goto r
	}
	FO = *(*int64)(unsafe.Add(a, uint32(aw)))
	if FO&6656 != 512 {
		ax = aw
		goto r
	}
	wM = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	gN = *(*int32)(unsafe.Add(a, uint32(wM)+48))
	if gN == 0 {
		goto a
	}
	wN = *(*int32)(unsafe.Add(a, uint32(gN)))
	if wN == 0 {
		goto a
	}
	mU = gN + 8
	if mU != 0 {
		goto ei
	}
	gO = 4
ej:
	if gO != 0 {
		goto ek
	}
	mV = 4
el:
	wO = *(*int32)(unsafe.Add(a, uint32(mV)))
	gP = wO & -8
	if gP == 0 {
		ax = aw
		goto r
	}
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+4)))
	if uint32((wP-7)&255) < 254 {
		ax = aw
		goto r
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(gP)+8))
	if wQ == 0 {
		ax = aw
		goto r
	}
	gQ = 0
	mW = k + 16
	wR = m.G0
	mX = 32
	B = wR - mX
	m.G0 = B
	wS = *(*int32)(unsafe.Add(a, uint32(mW)))
	wT = *(*int32)(unsafe.Add(a, uint32(wS+mX)))
	gR = *(*int32)(unsafe.Add(a, uint32(wT)+48))
	if gR == gQ {
		goto aU
	}
	wU = *(*int32)(unsafe.Add(a, uint32(gR)))
	if wU == 0 {
		goto aU
	}
	mY = gR + 8
	if mY != 0 {
		goto em
	}
	gS = 4
en:
	if gS != 0 {
		goto eo
	}
	mZ = 4
ep:
	wV = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = l0 + 8
	m0 = wV & -8
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(m0)+4)))
	wX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B + 20
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = wX
	if uint32((wW-5)&255) < 2 {
		goto eq
	}
	m1 = 0
er:
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = m1
	m.StepsLeft = b - 1
	dt = Fn6491(m, l0, B+28, 8637760, 1, gQ)
	a = m.M
	b = m.StepsLeft
	if dt != 0 {
		goto es
	}
et:
	wY = *(*int32)(unsafe.Add(a, uint32(B)+20))
	wZ = *(*int32)(unsafe.Add(a, uint32(B)+24))
	*(*int32)(unsafe.Add(a, uint32(wY))) = wZ
	m.G0 = B + 32
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = dt
	if dt == 0 {
		g1 = gQ
		goto aV
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ax = w0 + 16
r:
	m2 = k + 28
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if w1&96 == 0 {
		goto aW
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(m3)+48))
	if gT == 0 {
		goto aT
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(m3)+52))
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)+8))
	m4 = *(*int32)(unsafe.Add(a, uint32(w3)+20))
	w4 = *(*int32)(unsafe.Add(a, uint32(gT)))
	if uint32(w4) <= uint32(m4) {
		goto aT
	}
	m5 = gT + 8
	if m5 != 0 {
		goto eu
	}
	gU = 4
ev:
	if gU != 0 {
		goto ew
	}
	m6 = 4
ex:
	w5 = *(*int32)(unsafe.Add(a, uint32(m4<<2+m6)))
	m7 = w5 & -8
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(m7)+4)))
	if int32(1)<<(uint(m8)%32)&12800 != 0 {
		goto ey
	}
	m9 = 0
ez:
	if m9 == 0 {
		goto eA
	}
eB:
	gV = 0
	w7 = m.G0
	Q = w7 - 16
	m.G0 = Q
	na = *(*int32)(unsafe.Add(a, uint32(aj)))
	gW = *(*int32)(unsafe.Add(a, uint32(na)+48))
	if gW == gV {
		goto aX
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(na)+52))
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)+8))
	nb = *(*int32)(unsafe.Add(a, uint32(w9)+20))
	xa = *(*int32)(unsafe.Add(a, uint32(gW)))
	if uint32(xa) <= uint32(nb) {
		goto aX
	}
	nc = gW + 8
	if nc != 0 {
		goto eC
	}
	gX = 4
eD:
	if gX != 0 {
		goto eE
	}
	nd = 4
eF:
	xb = *(*int32)(unsafe.Add(a, uint32(nb<<2+nd)))
	xc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = xc
	ne = *(*int32)(unsafe.Add(a, uint32(xb&-8)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ne
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q + 4
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = l0 + 20
	xd = *(*int32)(unsafe.Add(a, uint32(ne)+4))
	nf = int32(uint32(xd)>>6) & 31
	if uint32(nf) <= 16 {
		goto eG
	}
	ng = 25
eH:
	m.StepsLeft = b - 1
	du = Fn1633(m, l0, ng&255, 1, Q+12, gV)
	a = m.M
	b = m.StepsLeft
	if du == 0 {
		goto aY
	}
	nh = *(*int32)(unsafe.Add(a, uint32(m2)))
	if nh == 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn6482(m, du, nh)
	a = m.M
	b = m.StepsLeft
aY:
	xf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	xg = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(xf))) = xg
	m.G0 = Q + 16
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = du
	if du == 0 {
		g1 = gV
		goto aV
	}
aW:
	bN = bM + 20
	xh = m.G0
	aY = xh - 16
	m.G0 = aY
	I = *(*int32)(unsafe.Add(a, uint32(bN)))
	if I == 0 {
		goto s
	}
	dv = I & -1048576
	xi = *(*int32)(unsafe.Add(a, uint32(dv)))
	if xi != 0 {
		goto s
	}
	gY = *(*int32)(unsafe.Add(a, uint32(dv)+32))
	xj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gY)+8))))
	if xj == 0 {
		goto s
	}
	xk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dv+int32(uint32(I)>>6)&16380-192)))))
	if int32(uint32(xk)>>(uint(int32(uint32(I)>>3))%32))&1 != 0 {
		goto s
	}
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(gY)+16)))
	if xl == 1 {
		goto eI
	}
eJ:
	xq = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(I&-4096)+4)))
	xs = *(*int32)(unsafe.Add(a, uint32(xr<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, xq, I, xs)
	a = m.M
	b = m.StepsLeft
s:
	gZ = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = gZ
	if gZ == 0 {
		goto aZ
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ&-1048576)))
	if g0 == 0 {
		goto aZ
	}
	if I != 0 {
		goto eK
	}
eL:
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = bN
	m.StepsLeft = b - 1
	Fn1422(m, g0, g0+128, aY+8, 20)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = aY + 16
	xw = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+39)))
	xx = xw | 4
	*(*uint8)(unsafe.Add(a, uint32(bM)+39)) = uint8(xx)
	g1 = 1
aV:
	xy = *(*int32)(unsafe.Add(a, uint32(k)+8))
	xz = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(xy))) = xz
	xA = *(*int32)(unsafe.Add(a, uint32(k)+20))
	xB = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(xA))) = xB
	g2 = g1
	goto aS
d4:
	wH = *(*int32)(unsafe.Add(a, uint32(mR+32)))
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(wH)+42)))
	if wI&128 != 0 {
		goto eh
	}
	goto d5
ei:
	gO = mU
	goto ej
ek:
	mV = gO
	goto el
aU:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
em:
	gS = mY
	goto en
eo:
	mZ = gS
	goto ep
eq:
	m1 = m0
	goto er
es:
	FP = int64(*(*uint32)(unsafe.Add(a, uint32(mW))))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = FP | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, dt, 4, B+8)
	a = m.M
	b = m.StepsLeft
	goto et
eu:
	gU = m5
	goto ev
ew:
	m6 = gU
	goto ex
ey:
	m9 = base.B2i32(uint32(m8) <= 13)
	goto ez
eA:
	w6 = *(*int32)(unsafe.Add(a, uint32(m7)+8))
	if w6 == 0 {
		goto aW
	}
	goto eB
aX:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
eC:
	gX = nc
	goto eD
eE:
	nd = gX
	goto eF
eG:
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(nf)+uint32(_consts[8]))))
	ng = xe
	goto eH
eI:
	xm = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+68))
	xo = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(xo+172)))
	if xn != xp {
		goto s
	}
	goto eJ
aZ:
	if I == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(I&-1048576)))
	if bO == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bN
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+273)))
	if xu != 1 {
		goto j
	}
	xv = *(*int32)(unsafe.Add(a, uint32(bO)+156))
	if bN == xv {
		goto eM
	}
	m.StepsLeft = b - 1
	Fn1413(m, bO+128, aY+12)
	a = m.M
	b = m.StepsLeft
	goto j
eK:
	xt = *(*int32)(unsafe.Add(a, uint32(I&-1048576)))
	if xt != 0 {
		goto j
	}
	goto eL
eM:
	*(*int32)(unsafe.Add(a, uint32(bO)+156)) = 0
	goto j
d6:
	xC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	xD = *(*int32)(unsafe.Add(a, uint32(xC)+776))
	xE = *(*int32)(unsafe.Add(a, uint32(xD+4)+140))
	if xE == 0 {
		goto eN
	}
	goto d7
eO:
	nm = 0
	xO = m.G0
	dw = xO - 16
	m.G0 = dw
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = nm
	*(*int32)(unsafe.Add(a, uint32(dw))) = nm
	m.StepsLeft = b - 1
	xP = Fn10873(m, 8584077, dw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = xP
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	xF = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(xF)+16)))
	if xG != 1 {
		goto eP
	}
eQ:
	xK = m.G0
	R = xK - 1888
	m.G0 = R
	bP = l0 + 1044
	*(*int32)(unsafe.Add(a, uint32(R)+1864)) = bP
	aZ = R + 1868
	sy = 0
	*(*int64)(unsafe.Add(a, uint32(aZ))) = sy
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = sy
	xL = *(*int32)(unsafe.Add(a, uint32(bP)+24))
	*(*int32)(unsafe.Add(a, uint32(bP)+24)) = xL + 1
	g3 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if g3 != 0 {
		goto eR
	}
eS:
	g4 = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if g4 != 0 {
		goto eT
	}
eU:
	h = R + 8
	C = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(h))) = 28
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = C
	nk = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(nk)
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = C
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = C
	fF = 4
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = fF
	fG = 0
	*(*int64)(unsafe.Add(a, uint32(h)+84)) = fG
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = C
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = fG
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = 27
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = fF
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = 4
	m.StepsLeft = b - 1
	Fn4371(m, R+104)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+776)) = C
	j3 = 8
	*(*int64)(unsafe.Add(a, uint32(h)+768)) = j3
	*(*int32)(unsafe.Add(a, uint32(h)+788)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+800)) = C
	*(*int64)(unsafe.Add(a, uint32(h)+780)) = 16
	*(*int32)(unsafe.Add(a, uint32(h)+812)) = C
	*(*int64)(unsafe.Add(a, uint32(h)+792)) = j3
	*(*int32)(unsafe.Add(a, uint32(h)+824)) = C
	*(*int64)(unsafe.Add(a, uint32(h)+804)) = fF
	*(*int32)(unsafe.Add(a, uint32(h)+836)) = C
	*(*int64)(unsafe.Add(a, uint32(h)+816)) = fF
	*(*uint16)(unsafe.Add(a, uint32(h)+840)) = uint16(nk)
	*(*int64)(unsafe.Add(a, uint32(h)+828)) = j3
	ay = R + 852
	*(*int64)(unsafe.Add(a, uint32(ay)+460)) = fG
	*(*int64)(unsafe.Add(a, uint32(ay)+4)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(ay)+468)) = fG
	*(*int32)(unsafe.Add(a, uint32(ay))) = R + 864
	nl = R + 1332
	*(*int32)(unsafe.Add(a, uint32(ay)+484)) = nl
	*(*int32)(unsafe.Add(a, uint32(ay)+480)) = nl
	*(*int32)(unsafe.Add(a, uint32(ay)+476)) = R + 1324
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
eP:
	ni = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	xH = *(*int32)(unsafe.Add(a, uint32(nj)+944))
	if xH == ni {
		goto eO
	}
	xI = *(*int32)(unsafe.Add(a, uint32(nj)+940))
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = xJ
	goto eQ
eR:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = g3
	xM = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = xM
	goto eS
eT:
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = g4
	xN = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = xN
	goto eU
dQ:
	xQ = m.G0
	g5 = xQ - 16
	m.G0 = g5
	xR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	nn = *(*int32)(unsafe.Add(a, uint32(xR)+776))
	if nn == 0 {
		goto ag
	}
	az = *(*int32)(unsafe.Add(a, uint32(nn)+440))
	if az == 0 {
		goto ag
	}
	S = 0
	xS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	sz = *(*int64)(unsafe.Add(a, uint32(xS+24)))
	if sz&-4294967296 != -523986010112 {
		goto eV
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.G0 = g5 + 16
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+42)))
	if x2&128 != 0 {
		goto eW
	}
eX:
	yf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	yg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(yf)+uint32(_consts[9])))))
	bT = l0 + 1044
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bT
	a1 = c + 112
	sC = 0
	*(*int64)(unsafe.Add(a, uint32(a1))) = sC
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = sC
	yh = *(*int32)(unsafe.Add(a, uint32(bT)+24))
	*(*int32)(unsafe.Add(a, uint32(bT)+24)) = yh + 1
	hg = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if hg != 0 {
		goto eY
	}
eZ:
	hh = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	if hh != 0 {
		goto e0
	}
e1:
	i = c + 184
	E = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(i))) = 28
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = E
	nW = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(nW)
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = E
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = E
	fH = 4
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = fH
	fI = 0
	*(*int64)(unsafe.Add(a, uint32(i)+84)) = fI
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = fI
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = 27
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = fH
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = 4
	m.StepsLeft = b - 1
	Fn4371(m, c+280)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+776)) = E
	j4 = 8
	*(*int64)(unsafe.Add(a, uint32(i)+768)) = j4
	*(*int32)(unsafe.Add(a, uint32(i)+788)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+800)) = E
	*(*int64)(unsafe.Add(a, uint32(i)+780)) = 16
	*(*int32)(unsafe.Add(a, uint32(i)+812)) = E
	*(*int64)(unsafe.Add(a, uint32(i)+792)) = j4
	*(*int32)(unsafe.Add(a, uint32(i)+824)) = E
	*(*int64)(unsafe.Add(a, uint32(i)+804)) = fH
	*(*int32)(unsafe.Add(a, uint32(i)+836)) = E
	*(*int64)(unsafe.Add(a, uint32(i)+816)) = fH
	*(*uint16)(unsafe.Add(a, uint32(i)+840)) = uint16(nW)
	*(*int64)(unsafe.Add(a, uint32(i)+828)) = j4
	aA = c + 1028
	*(*int64)(unsafe.Add(a, uint32(aA)+460)) = fI
	*(*int64)(unsafe.Add(a, uint32(aA)+4)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(aA)+468)) = fI
	*(*int32)(unsafe.Add(a, uint32(aA))) = c + 1040
	nX = c + 1508
	*(*int32)(unsafe.Add(a, uint32(aA)+484)) = nX
	*(*int32)(unsafe.Add(a, uint32(aA)+480)) = nX
	*(*int32)(unsafe.Add(a, uint32(aA)+476)) = c + 1500
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	goto a0
e2:
	if J == 0 {
		goto ag
	}
	goto a0
eV:
	no = base.I32_wrap_i64(sz)
	np = *(*int32)(unsafe.Add(a, uint32(no)+64))
	if np == 0 {
		J = S
		goto b
	}
	xT = *(*int32)(unsafe.Add(a, uint32(no)+68))
	if xT != 0 {
		J = S
		goto b
	}
	xU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	nq = 5
	nr = base.I32_rotl((xU^base.I32_rotl(np, nq))*-1640531527, nq)
	ns = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if nr == ns {
		J = S
		goto b
	}
	xV = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if xV == 0 {
		J = S
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(az)+8))
	nt = -2
	nu = ns ^ nr
	nv = nu * -480352335
	if uint32(nv) <= 1 {
		goto e3
	}
	dy = nv & nt
e4:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	dz = int32(uint32(dy) >> (uint(nw) % 32))
	g6 = *(*int32)(unsafe.Add(a, uint32(bQ+dz<<2)))
	if g6 == 0 {
		J = S
		goto b
	}
	nx = nu * -1640531527
	ny = 32 - nw
	if bQ != 0 {
		goto e5
	}
	nz = 0
e6:
	g7 = bQ + nz<<2
	if dy == g6&-2 {
		goto e7
	}
e8:
	nA = -1
	nB = int32(int64(nA<<(uint(ny)%32)) ^ int64(nA))
	nC = nB & (dz + 1)
	nD = *(*int32)(unsafe.Add(a, uint32(bQ+nC<<2)))
	if nD == 0 {
		J = S
		goto b
	}
	g8 = 2
	dA = nC
	g9 = nD
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dy == g9&-2 {
		goto fa
	}
fb:
	nE = (g8 + dA) & nB
	nF = *(*int32)(unsafe.Add(a, uint32(bQ+nE<<2)))
	if nF != 0 {
		g8 = g8 + 1
		dA = nE
		g9 = nF
		goto e9
	}
	J = S
b:
	goto e2
e3:
	dy = nt
	goto e4
e5:
	nz = int32(1) << (uint(ny) % 32)
	goto e6
a1:
	if uint32(nH) < 2 {
		J = S
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(g7+nG<<3)+4))
	xY = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if xY == 0 {
		J = S
		goto b
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(xZ))) = nI
	x0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(nI)+4)) = x0
	*(*int32)(unsafe.Add(a, uint32(D))) = az + 24
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = D
	nJ = *(*int32)(unsafe.Add(a, uint32(az)+28))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = nJ
	*(*int32)(unsafe.Add(a, uint32(nJ))) = D
	*(*int32)(unsafe.Add(a, uint32(az)+28)) = D
	x1 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(g5+12))) = x1
	J = 1
	goto b
e7:
	xW = *(*int32)(unsafe.Add(a, uint32(g7+dz<<3)))
	if xW == nx {
		nG = dz
		nH = g6
		goto a1
	}
	goto e8
fa:
	xX = *(*int32)(unsafe.Add(a, uint32(g7+dA<<3)))
	if xX == nx {
		nG = dA
		nH = g9
		goto a1
	}
	goto fb
eW:
	nK = c + 184
	bR = 0
	x3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(x3&-4)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	sA = *(*int64)(unsafe.Add(a, uint32(dB+16)))
	if sA&96 == 0 {
		hc = bR
		goto a2
	}
	nL = *(*int32)(unsafe.Add(a, uint32(dB+32)))
	ha = *(*int32)(unsafe.Add(a, uint32(nL)+48))
	if ha == 0 {
		goto a
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(nL)+52))
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)+8))
	nM = *(*int32)(unsafe.Add(a, uint32(x5)+20))
	x6 = *(*int32)(unsafe.Add(a, uint32(ha)))
	if uint32(x6) <= uint32(nM) {
		goto a
	}
	nN = ha + 8
	if nN != 0 {
		goto fc
	}
	hb = 4
fd:
	if hb != 0 {
		goto fe
	}
	nO = 4
ff:
	x7 = *(*int32)(unsafe.Add(a, uint32(nM<<2+nO)))
	nP = x7 & -8
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(nP)+4)))
	if uint32(nQ) <= 13 {
		goto fg
	}
fh:
	x8 = *(*int32)(unsafe.Add(a, uint32(nP)+8))
	hc = base.B2i32(x8 != 0)
a2:
	if sA&6656 != 512 {
		a0 = bR
		goto H
	}
	sB = *(*int64)(unsafe.Add(a, uint32(dB+40)))
	if base.B2i32(sB&-4294967296 == -523986010112)|base.B2i32(sB&4294967295 == 0) != 0 {
		a0 = bR
		goto H
	}
	x9 = *(*int32)(unsafe.Add(a, uint32(dB+32)))
	hd = *(*int32)(unsafe.Add(a, uint32(x9)+48))
	if hd == 0 {
		goto a3
	}
	ya = *(*int32)(unsafe.Add(a, uint32(hd)))
	if ya == 0 {
		goto a3
	}
	nS = hd + 8
	if nS != 0 {
		goto fi
	}
	he = 4
fj:
	if he != 0 {
		goto fk
	}
	nT = 4
fl:
	yb = *(*int32)(unsafe.Add(a, uint32(nT)))
	hf = yb & -8
	if hf == 0 {
		a0 = bR
		goto H
	}
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+4)))
	if uint32((yc-7)&255) < 254 {
		a0 = bR
		goto H
	}
	yd = *(*int32)(unsafe.Add(a, uint32(hf)+8))
	a0 = base.B2i32(yd != 0)
H:
	if hc != 0 {
		goto fm
	}
	if a0 != 0 {
		goto fn
	}
	nU = 0
fo:
	dC = 0
	dD = nU
ah:
	*(*int32)(unsafe.Add(a, uint32(nK)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(nK))) = dC
	goto eX
fc:
	hb = nN
	goto fd
fe:
	nO = hb
	goto ff
fg:
	nR = 1
	if nR<<(uint(nQ)%32)&12800 != 0 {
		hc = nR
		goto a2
	}
	goto fh
a3:
	goto a
fi:
	he = nS
	goto fj
fk:
	nT = he
	goto fl
fp:
	if bS == 0 {
		goto fq
	}
	ye = *(*int32)(unsafe.Add(a, uint32(bS+16)))
	dC = bS
	dD = ye
	goto ah
fm:
	if a0 != 0 {
		goto fp
	}
	dC = bS
	dD = 0
	goto ah
fn:
	nU = bS
	goto fo
fq:
	nV = 0
	dC = nV
	dD = nV
	goto ah
eY:
	*(*int32)(unsafe.Add(a, uint32(a1))) = hg
	yi = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = yi
	goto eZ
e0:
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = hh
	yj = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = yj
	goto e1
dR:
	yn = 8
	yo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hi)+8))))
	yp = yo - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(hi)+8)), uint32(yp))
	goto dS
dT:
	ys = *(*int32)(unsafe.Add(a, uint32(j)+12))
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	yv = *(*int32)(unsafe.Add(a, uint32(yu)+4))
	m.StepsLeft = b - 1
	Fn4318(m, yv+304, j)
	a = m.M
	b = m.StepsLeft
	goto dU
ae:
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aV
	n8 = 0
	if aV != 0 {
		goto fr
	}
	n9 = 0
fs:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = n9
	if ho == 0 {
		a8 = n8
		aI = c
		a9 = ae
		ba = l0
		bb = l1
		bc = O
		bd = af
		be = as
		goto z
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(ho)+792))
	*(*int32)(unsafe.Add(a, uint32(ho)+792)) = y0 - 1
	a8 = n8
	aI = c
	a9 = ae
	ba = l0
	bb = l1
	bc = O
	bd = af
	be = as
	goto z
a4:
	if hn != a2 {
		bU = hn
		goto dV
	}
	goto ae
dW:
	hk = hj + bU*24
	yx = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(hk)))
	yy = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	nZ = yy & -4
	yz = *(*int32)(unsafe.Add(a, uint32(nZ)+24))
	if yx == yz {
		goto ai
	}
	m.StepsLeft = b - 1
	ak = Fn4980(m, nZ, aB)
	a = m.M
	b = m.StepsLeft
	yA = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	yB = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	n0 = yB & -4
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(n0)+37)))
	if yC == 2 {
		goto ft
	}
fu:
	m.StepsLeft = b - 1
	Fn4979(m, n0, aB, yA)
	a = m.M
	b = m.StepsLeft
	yH = *(*int32)(unsafe.Add(a, uint32(aB&-1048576)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aC == 0 {
		goto I
	}
	bV = aC & -1048576
	yI = *(*int32)(unsafe.Add(a, uint32(bV)))
	if yI == 0 {
		goto fv
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(aC-8)))
	n1 = yJ & -4
fw:
	yK = *(*int32)(unsafe.Add(a, uint32(n1)))
	yL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(yK)+8))))
	if yL == 0 {
		goto I
	}
	yM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bV+int32(uint32(aC)>>6)&16380-192)))))
	if int32(uint32(yM)>>(uint(int32(uint32(aC)>>3))%32))&1 != 0 {
		goto I
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(bV)+32))
	yN = int32(*(*uint8)(unsafe.Add(a, uint32(n2)+16)))
	if yN == 1 {
		goto fx
	}
fy:
	yR = *(*int32)(unsafe.Add(a, uint32(n2)+4))
	yS = int32(*(*uint8)(unsafe.Add(a, uint32(aC&-4096)+4)))
	yT = *(*int32)(unsafe.Add(a, uint32(yS<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, yR, aC, yT)
	a = m.M
	b = m.StepsLeft
I:
	n3 = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = n3
	n4 = yH + 996
	if ak&1048575 == n3 {
		goto fz
	}
	yU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak&-1048576|int32(uint32(ak)>>17)&4)+192))))
	if int32(uint32(yU)>>(uint(int32(uint32(ak)>>14))%32))&1 != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn3417(m, n4, ak)
	a = m.M
	b = m.StepsLeft
ai:
	hl = bU + 1
	if uint32(a2) <= uint32(hl) {
		hn = hl
		goto a4
	}
	bW = hl
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yV = *(*int32)(unsafe.Add(a, uint32(hj+bW*24)))
	n5 = 0
	hm = hj
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yW = *(*int32)(unsafe.Add(a, uint32(hm)))
	if yV != yW {
		goto fC
	}
	n7 = bW + 1
	if a2 != n7 {
		bW = n7
		goto fA
	}
	goto ae
ft:
	yD = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	yE = *(*int32)(unsafe.Add(a, uint32(yD)))
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	yG = *(*int32)(unsafe.Add(a, uint32(yF)+4))
	m.StepsLeft = b - 1
	Fn4318(m, yG+304, aB)
	a = m.M
	b = m.StepsLeft
	goto fu
fv:
	n1 = bV + 32
	goto fw
fx:
	yO = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	yP = *(*int32)(unsafe.Add(a, uint32(yO)+68))
	yQ = *(*int32)(unsafe.Add(a, uint32(yw+172)))
	if yP != yQ {
		goto I
	}
	goto fy
fz:
	m.StepsLeft = b - 1
	Fn3416(m, n4, ak)
	a = m.M
	b = m.StepsLeft
	goto ai
fC:
	n6 = n5 + 1
	if n6 != bW {
		n5 = n6
		hm = hm + 24
		goto fB
	}
	hn = bW
	goto a4
fr:
	yZ = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	n9 = yZ
	goto fs
dd:
	y1 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	oa = y1
	goto de
fD:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	goto fD
di:
	ht = hs + 1
	*(*int32)(unsafe.Add(a, uint32(hr)+152)) = ht
	if ht == 0 {
		goto n
	}
	ok = 20
	hu = oe + ht*ok
	zg = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hu-ok))) = zg
	FQ = *(*int64)(unsafe.Add(a, uint32(aD)+12))
	*(*int64)(unsafe.Add(a, uint32(hu-8))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(hu-16))) = FQ
	goto dj
bW:
	dG = 0
	g = c
	on = x
	zi = ae
	hv = l0
	zj = A
	T = l1
	F = om
	hw = cN
	zk = O
	hx = c + 416
	hy = c + 376
	hz = c + 304
	hA = c + 280
	hB = c + 208
	zl = af
	oo = c + 344
	op = c + 248
	zm = as
	zn = c + 184 | 4
	zo = c + 112
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(F)+34)))
	if zp == 1 {
		goto fF
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(F)+44))
	if pQ == 0 {
		a7 = dG
		goto t
	}
	d4 = pQ
	pR = dG
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BD = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	BE = *(*int32)(unsafe.Add(a, uint32(T)))
	BF = *(*int32)(unsafe.Add(a, uint32(BE)+12))
	m.StepsLeft = b - 1
	BG = m.T0[BF].(func(*base.Module, int32, int32) int32)(m, T, BD)
	a = m.M
	b = m.StepsLeft
	ia = BG + pR
	BH = *(*int32)(unsafe.Add(a, uint32(F)+48))
	if d4 == BH {
		a7 = ia
		goto t
	}
	pS = *(*int32)(unsafe.Add(a, uint32(d4)+28))
	if pS != 0 {
		d4 = pS
		pR = ia
		goto fG
	}
	a7 = ia
t:
	pT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if pT != 0 {
		dG = a7
		F = pT
		goto fE
	}
	BK = *(*int32)(unsafe.Add(a, uint32(g)+100))
	b2 = g
	aG = BK
	d6 = zi
	d7 = hv
	d8 = T
	d9 = zk
	ea = zl
	eb = zm
	goto bX
fH:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8598208
	base.Wasm_trap_unreachable()
	for {
	}
fI:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604024
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8610442
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
fK:
	BI = m.G0
	d5 = BI - 16
	m.G0 = d5
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = on
	*(*int32)(unsafe.Add(a, uint32(d5))) = y
	m.StepsLeft = b - 1
	BJ = Fn10873(m, 8584077, d5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = BJ
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	goto C
fF:
	zq = *(*int32)(unsafe.Add(a, uint32(hv)+112))
	bX = *(*int32)(unsafe.Add(a, uint32(zq)+776))
	oq = bX + 240
	dH = 0
	f = g + 108
	*(*uint8)(unsafe.Add(a, uint32(f)+72)) = uint8(dH)
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = dH
	or = g + 112
	zr = int32(*(*uint8)(unsafe.Add(a, uint32(F)+36)))
	if zr&1 == dH {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = 2
	m.StepsLeft = b - 1
	zu = Fn7120(m, or, F, 0)
	a = m.M
	b = m.StepsLeft
	zv = *(*int32)(unsafe.Add(a, uint32(f)+68))
	switch zv - 1 {
	case 0:
		goto ak
	case 1:
		goto fN
	default:
	}
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oA = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if oA != 2 {
		goto fO
	}
	zG = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if zG == 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	Fn6589(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
fP:
	zH = *(*int32)(unsafe.Add(a, uint32(g)+176))
	hD = zH
	y = dG
	bY = dH
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch hD {
	case 0:
		a7 = y
		goto t
	case 1:
		goto fQ
	case 2:
		goto fR
	default:
		goto D
	}
ak:
	zB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if zB != 8 {
		goto k
	}
	ox = *(*int32)(unsafe.Add(a, uint32(f)))
	zC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(zC)))
	zD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+72)))
	if zD == 1 {
		goto fS
	}
	oz = ox
fT:
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = 2
	m.StepsLeft = b - 1
	zF = Fn7120(m, or, oz, hC)
	a = m.M
	b = m.StepsLeft
	goto k
fM:
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = 1
	zs = *(*int32)(unsafe.Add(a, uint32(F)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	os = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(os)
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = zs
	ot = *(*int32)(unsafe.Add(a, uint32(F)+120))
	if ot == os {
		goto ak
	}
	zt = *(*int32)(unsafe.Add(a, uint32(ot)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = zt
	goto ak
fN:
	zw = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if zw != 0 {
		goto k
	}
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	if zx&1 == 0 {
		goto k
	}
	ou = *(*int32)(unsafe.Add(a, uint32(f)))
	ov = *(*int32)(unsafe.Add(a, uint32(f)+60))
	zy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+72)))
	if zy == 1 {
		goto fU
	}
	ow = ou
fV:
	*(*int32)(unsafe.Add(a, uint32(zu))) = ov
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ow
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	zA = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(zA)
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 6
	goto k
fU:
	*(*int32)(unsafe.Add(a, uint32(ou)+36)) = ov
	zz = *(*int32)(unsafe.Add(a, uint32(f)))
	ow = zz
	goto fV
fS:
	if hC != 0 {
		goto fW
	}
	oy = 0
fX:
	*(*int32)(unsafe.Add(a, uint32(ox)+36)) = oy
	zE = *(*int32)(unsafe.Add(a, uint32(f)))
	oz = zE
	goto fT
fW:
	oy = hC | 1
	goto fX
a5:
	goto fP
fO:
	if uint32(oA) < 2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	switch oC {
	case 0:
		goto fY
	case 1:
		goto fZ
	default:
		b1 = y
	}
al:
	pH = *(*int32)(unsafe.Add(a, uint32(g)+112))
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bk = *(*int32)(unsafe.Add(a, uint32(f)+68))
	switch Bk - 1 {
	case 0:
		goto f1
	case 1:
		goto f2
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
fR:
	zI = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if zI == 0 {
		a7 = y
		goto t
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(g)+116))
	oC = zJ
	goto a7
fQ:
	oB = *(*int32)(unsafe.Add(a, uint32(g)+116))
	switch oB - 3 {
	case 0, 5:
		a7 = y
		goto t
	default:
		oC = oB
		goto a7
	}
fY:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(op))) = v
	*(*int64)(unsafe.Add(a, uint32(op)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(oo))) = v
	*(*int64)(unsafe.Add(a, uint32(oo)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(hB))) = v
	*(*int64)(unsafe.Add(a, uint32(hB)+8)) = v
	L = 0
	*(*int32)(unsafe.Add(a, uint32(hB)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(hA))) = v
	*(*int64)(unsafe.Add(a, uint32(hA)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(hA)+16)) = L
	A1 = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = zn
	A2 = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+196)) = uint8(A2)
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = hw
	*(*int32)(unsafe.Add(a, uint32(g)+232)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = 25432296
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+408)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = A1
	*(*int32)(unsafe.Add(a, uint32(hz)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(hz)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(hz))) = v
	*(*int64)(unsafe.Add(a, uint32(hy))) = v
	*(*int64)(unsafe.Add(a, uint32(hy)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(hy)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(hx))) = v
	*(*int64)(unsafe.Add(a, uint32(hx)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(hx)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+412)) = 256
	*(*uint8)(unsafe.Add(a, uint32(g)+452)) = uint8(L)
	m.StepsLeft = b - 1
	Fn4940(m, g+184, zo)
	a = m.M
	b = m.StepsLeft
	A3 = *(*int32)(unsafe.Add(a, uint32(g)+424))
	A4 = *(*int32)(unsafe.Add(a, uint32(T)))
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+12))
	m.StepsLeft = b - 1
	A6 = m.T0[A5].(func(*base.Module, int32, int32) int32)(m, T, A3)
	a = m.M
	b = m.StepsLeft
	h6 = A6 + y
	A7 = *(*int32)(unsafe.Add(a, uint32(g)+200))
	if A7 == L {
		d1 = h6
		goto am
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(g)+400))
	A9 = *(*int32)(unsafe.Add(a, uint32(g)+404))
	if uint32(A9) <= uint32(A8) {
		d1 = h6
		goto am
	}
	pG = h6
f3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn4946(m, g+184)
	a = m.M
	b = m.StepsLeft
	Ba = *(*int32)(unsafe.Add(a, uint32(g)+424))
	Bb = *(*int32)(unsafe.Add(a, uint32(T)))
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)+12))
	m.StepsLeft = b - 1
	Bd = m.T0[Bc].(func(*base.Module, int32, int32) int32)(m, T, Ba)
	a = m.M
	b = m.StepsLeft
	h7 = Bd + pG
	Be = *(*int32)(unsafe.Add(a, uint32(g)+200))
	if Be == 0 {
		d1 = h7
		goto am
	}
	Bf = *(*int32)(unsafe.Add(a, uint32(g)+400))
	Bg = *(*int32)(unsafe.Add(a, uint32(g)+404))
	if uint32(Bf) < uint32(Bg) {
		pG = h7
		goto f3
	}
	d1 = h7
am:
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = 25432296
	Bh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+452)))
	if 3 <= uint32(Bh) {
		goto A
	}
	Bi = *(*int32)(unsafe.Add(a, uint32(g)+192))
	Bj = *(*int32)(unsafe.Add(a, uint32(g)+188))
	*(*int32)(unsafe.Add(a, uint32(Bi))) = Bj
	b1 = d1
	goto al
fZ:
	zK = *(*int32)(unsafe.Add(a, uint32(g)+112))
	hE = *(*int32)(unsafe.Add(a, uint32(zK)+12))
	oD = hE & 3
	if 2 <= uint32(oD) {
		goto f4
	}
	hG = hE & -4
	zO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hG)))))
	if zO&1 != 0 {
		goto f5
	}
	dI = hG
f6:
	zQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dI)))))
	if zQ&1 != 0 {
		goto f7
	}
	oE = dI
f8:
	zS = *(*int32)(unsafe.Add(a, uint32(oE+32)))
	hH = zS
a8:
	zT = *(*int32)(unsafe.Add(a, uint32(T)))
	zU = *(*int32)(unsafe.Add(a, uint32(zT)+12))
	m.StepsLeft = b - 1
	zV = m.T0[zU].(func(*base.Module, int32, int32) int32)(m, T, hH)
	a = m.M
	b = m.StepsLeft
	if zV == 0 {
		b1 = y
		goto al
	}
	if uint32(on) <= uint32(y) {
		goto fK
	}
	a3 = zj + y*24
	zW = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(a3)))
	zX = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	al = *(*int32)(unsafe.Add(a, uint32(zX&-4)+24))
	if zW == al {
		goto an
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+112))
	hI = K - 16
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	if hJ&2 != 0 {
		goto an
	}
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+20)))
	if zY == 0 {
		goto fJ
	}
	hK = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	aF = hK & 268435455
	oF = K - 48
	oG = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	if oG != 0 {
		goto f9
	}
	oH = 0
ga:
	dJ = oH + aF
	a4 = int32(uint32(hK) >> 28)
	switch a4 {
	case 0, 1, 5:
		goto gb
	case 2, 10:
		goto gc
	case 3:
		goto gd
	case 4:
		goto ge
	case 6, 8, 9:
		goto gf
	case 7:
		goto gg
	default:
		h3 = 0
	}
a9:
	AJ = *(*int32)(unsafe.Add(a, uint32(hv)+112))
	pr = *(*int32)(unsafe.Add(a, uint32(AJ)+776))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+152))
	AK = *(*int32)(unsafe.Add(a, uint32(pr)+148))
	pt = 20
	AL = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	d0 = AK + ps*pt - pt
	pu = ps + 1
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pv = pu - 1
	if pv == 0 {
		goto fH
	}
	AM = *(*int32)(unsafe.Add(a, uint32(d0)))
	pw = d0 - 20
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	AO = *(*int32)(unsafe.Add(a, uint32(d0+4)))
	if AN+AO != AL {
		d0 = pw
		pu = pv
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(pw+32))) = h3
	AP = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if AP == 0 {
		goto an
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	U = *(*int32)(unsafe.Add(a, uint32(AQ)))
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+28)))
	if h4&256 == 0 {
		goto gi
	}
	pz = h4
gj:
	AX = *(*int32)(unsafe.Add(a, uint32(U)))
	AY = *(*int32)(unsafe.Add(a, uint32(U)+8))
	AZ = *(*int32)(unsafe.Add(a, uint32(U&-1048576)+4))
	A0 = 1
	*(*uint8)(unsafe.Add(a, uint32(AZ)+uint32(_consts[10]))) = uint8(A0)
	pA = pz & 31
	pB = AX - pA
	pC = 0
	pD = *(*int32)(unsafe.Add(a, _consts[11]))
	pE = pC - pD
	h5 = pE & pB
	pF = *(*int32)(unsafe.Add(a, _consts[12]))
	if base.B2i32(uint32(pF) <= uint32(h5))&base.B2i32(uint32((pB+(pA+AY)+pD+(h5^-1))&pE+h5) <= uint32(pF+146800640)) == pC {
		goto gk
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8611950
	base.Wasm_trap_unreachable()
	for {
	}
f4:
	if oD == 3 {
		goto fL
	}
	hF = hE & -4
	zL = 0
	zM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hF)))))
	if zM&1 == zL {
		hH = hF
		goto a8
	}
	zN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hF)))))
	hH = zN & -8
	goto a8
f5:
	zP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hG)))))
	dI = zP & -8
	goto f6
f7:
	zR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dI)))))
	oE = zR & -8
	goto f8
an:
	b1 = y + 1
	goto al
f9:
	zZ = *(*int32)(unsafe.Add(a, uint32(oG)+8))
	oH = zZ + 33
	goto ga
gc:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605278
	base.Wasm_trap_unreachable()
	for {
	}
ge:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8594920
	base.Wasm_trap_unreachable()
	for {
	}
u:
	AA = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	sE = *(*int64)(unsafe.Add(a, uint32(AA+24)))
	if sE&-4294967296 == -523986010112 {
		goto m
	}
	AB = *(*int32)(unsafe.Add(a, uint32(bX)+160))
	AC = *(*int32)(unsafe.Add(a, uint32(AB)))
	AD = *(*int32)(unsafe.Add(a, uint32(b0)))
	pn = AC + AD
	po = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(sE))+60))
	if po != 0 {
		goto gl
	}
	pp = 0
gm:
	AF = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	FS = *(*int64)(unsafe.Add(a, uint32(aE)+32))
	AG = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	pq = 2
	AH = *(*int32)(unsafe.Add(a, uint32(AG<<(uint(pq)%32))+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(g+56))) = AH
	AI = *(*int32)(unsafe.Add(a, uint32(a4<<(uint(pq)%32))+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(g+52))) = AI
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = pn
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = pp
	*(*int64)(unsafe.Add(a, uint32(g)+44)) = FS
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = AF
	m.StepsLeft = b - 1
	Fn4977(m, 36, 8451631, g+32)
	a = m.M
	b = m.StepsLeft
	h3 = pn
	goto a9
gf:
	pd = 2
	*(*int32)(unsafe.Add(a, uint32(hI))) = hJ | pd
	hW = *(*int32)(unsafe.Add(a, uint32(K)+12))
	pe = hW & 3
	if uint32(pd) <= uint32(pe) {
		goto gn
	}
	hY = hW & -4
	At = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hY)))))
	if At&1 != 0 {
		goto gp
	}
	dT = hY
gq:
	Av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dT)))))
	if Av&1 != 0 {
		goto gr
	}
	pf = dT
gs:
	Ax = *(*int32)(unsafe.Add(a, uint32(pf+32)))
	dU = Ax
ba:
	pg = *(*int32)(unsafe.Add(a, uint32(dU)+52))
	if pg != 0 {
		goto gt
	}
	ph = 0
gu:
	*(*int32)(unsafe.Add(a, uint32(oF))) = dU
	*(*int32)(unsafe.Add(a, uint32(K-44))) = dJ
	hZ = *(*int32)(unsafe.Add(a, uint32(K-32)))
	pi = *(*int32)(unsafe.Add(a, uint32(hZ)+84))
	pj = pi - 108
	if 4 <= uint32(pj) {
		goto gv
	}
	pm = 0
gw:
	*(*int32)(unsafe.Add(a, uint32(K-40))) = pm
	switch a4 - 7 {
	case 0:
		goto gx
	case 1:
		goto gy
	case 2:
		goto gz
	default:
		b0 = bX + 164
		goto u
	}
gg:
	o5 = 2
	*(*int32)(unsafe.Add(a, uint32(hI))) = hJ | o5
	hT = *(*int32)(unsafe.Add(a, uint32(K)+12))
	o6 = hT & 3
	if uint32(o5) <= uint32(o6) {
		goto gA
	}
	hV = hT & -4
	Aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hV)))))
	if Aj&1 != 0 {
		goto gB
	}
	dR = hV
gC:
	Al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dR)))))
	if Al&1 != 0 {
		goto gD
	}
	o7 = dR
gE:
	An = *(*int32)(unsafe.Add(a, uint32(o7+32)))
	dS = An
bb:
	*(*int32)(unsafe.Add(a, uint32(oF))) = dS
	o8 = *(*int32)(unsafe.Add(a, uint32(dS)+52))
	if o8 != 0 {
		goto gF
	}
	o9 = 0
gG:
	*(*int32)(unsafe.Add(a, uint32(K-44))) = o9
	pa = *(*int32)(unsafe.Add(a, uint32(K-32)))
	pb = 108
	Ap = *(*int32)(unsafe.Add(a, uint32(pa)+84))
	if Ap&-4 != pb {
		goto gH
	}
	pc = 0
gI:
	*(*int32)(unsafe.Add(a, uint32(K-40))) = pc
	b0 = oq
	goto u
bc:
	z7 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	sD = *(*int64)(unsafe.Add(a, uint32(z7+24)))
	if sD&-4294967296 == -523986010112 {
		goto m
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(sD))+60))
	if o1 != 0 {
		goto gJ
	}
	o2 = 0
gK:
	if base.B2i32(int32(base.Ui32(int32(1019))>>(uint(a4)%32))&1 == 0)|base.B2i32(2684354559 < uint32(hK)) != 0 {
		goto fI
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(o0)))
	Aa = *(*int32)(unsafe.Add(a, uint32(al)))
	Ab = *(*int32)(unsafe.Add(a, uint32(Aa)))
	Ac = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	FR = *(*int64)(unsafe.Add(a, uint32(aE)+32))
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	o3 = 2
	Ae = *(*int32)(unsafe.Add(a, uint32(a4<<(uint(o3)%32))+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(g+20))) = Ae
	Af = *(*int32)(unsafe.Add(a, uint32(Ad<<(uint(o3)%32))+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(g+24))) = Af
	o4 = z9 + Ab
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o2
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = FR
	*(*int32)(unsafe.Add(a, uint32(g))) = Ac
	m.StepsLeft = b - 1
	Fn4977(m, 36, 8451631, g)
	a = m.M
	b = m.StepsLeft
	h3 = o4
	goto a9
gd:
	z6 = *(*int32)(unsafe.Add(a, uint32(al)+32))
	oT = *(*int32)(unsafe.Add(a, uint32(al)+28))
	oU = z6 - oT
	if uint32(oU) < 8 {
		goto aj
	}
	oV = oT + al
	if oV != 0 {
		goto gL
	}
	oW = 4
gM:
	dQ = oW
	oX = int32(uint32(oU) >> 3)
gN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oY = *(*int32)(unsafe.Add(a, uint32(dQ+4)))
	if oY&268435455 != 0 {
		goto aj
	}
	if oY == 805306368 {
		o0 = dQ
		goto bc
	}
	oZ = oX - 1
	if oZ != 0 {
		dQ = dQ + 8
		oX = oZ
		goto gN
	}
	goto aj
gb:
	oI = *(*int32)(unsafe.Add(a, uint32(al)+28))
	oJ = oI + al
	if oJ != 0 {
		goto gO
	}
	dK = 4
gP:
	z0 = *(*int32)(unsafe.Add(a, uint32(al)+32))
	oK = z0 - oI
	a5 = int32(uint32(oK) >> 3)
	if uint32(oK) < 8 {
		a6 = 0
		goto bd
	}
	dL = 0
	hL = a5
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = int32(uint32(hL-dL)>>1) + dL
	z1 = *(*int32)(unsafe.Add(a, uint32(dK+dM<<3+4)))
	dN = z1 & 268435455
	if dN == aF {
		goto gR
	}
	z2 = base.B2i32(uint32(aF) < uint32(dN))
	if uint32(aF) < uint32(dN) {
		goto gS
	}
	dO = hL
gT:
	if uint32(aF) < uint32(dN) {
		goto gU
	}
	hM = dM + 1
gV:
	if dO != hM {
		dL = hM
		hL = dO
		goto gQ
	}
	a6 = dO
bd:
	oL = a6 - 1
	oM = a6 << 3
	oN = dK + oM
	bZ = a6
	hN = oN
	hO = oN - 4
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bZ == 0 {
		goto gX
	}
	if uint32(a5) <= uint32(oL) {
		goto a
	}
	oO = 8
	z3 = *(*int32)(unsafe.Add(a, uint32(hO)))
	if z3&268435455 == aF {
		bZ = bZ - 1
		hN = hN - oO
		hO = hO - oO
		goto gW
	}
gX:
	oP = a6 + 1
	if uint32(oP) < uint32(a5) {
		goto gY
	}
	oQ = oP
gZ:
	hP = oL
	hQ = dK + oM + 12
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a5) <= uint32(hP+2) {
		goto g1
	}
	oR = hP + 1
	z4 = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if z4&268435455 == aF {
		hP = oR
		hQ = hQ + 8
		goto g0
	}
	hR = oR
g2:
	if uint32(bZ) <= uint32(hR) {
		goto g3
	}
g4:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8610488
	base.Wasm_trap_unreachable()
	for {
	}
gO:
	dK = oJ
	goto gP
gR:
	a6 = dM
	goto bd
gS:
	dO = dM
	goto gT
gU:
	hM = dL
	goto gV
gY:
	oQ = a5
	goto gZ
g1:
	hR = oQ - 1
	goto g2
g3:
	dP = hN
	hS = bZ
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a5) <= uint32(hS) {
		goto a
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(dP+4)))
	if int32(uint32(z5)>>28) == a4 {
		o0 = dP
		goto bc
	}
	oS = hS + 1
	if hR+1 != oS {
		dP = dP + 8
		hS = oS
		goto g5
	}
	goto g4
gL:
	oW = oV
	goto gM
gJ:
	z8 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o2 = z8
	goto gK
gA:
	if o6 == 3 {
		goto C
	}
	hU = hT & -4
	Ag = 0
	Ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hU)))))
	if Ah&1 == Ag {
		dS = hU
		goto bb
	}
	Ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hU)))))
	dS = Ai & -8
	goto bb
gB:
	Ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hV)))))
	dR = Ak & -8
	goto gC
gD:
	Am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dR)))))
	o7 = Am & -8
	goto gE
gF:
	Ao = *(*int32)(unsafe.Add(a, uint32(o8)+8))
	o9 = Ao + 33
	goto gG
gH:
	pc = pa + pb
	goto gI
gn:
	if pe == 3 {
		goto C
	}
	hX = hW & -4
	Aq = 0
	Ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hX)))))
	if Ar&1 == Aq {
		dU = hX
		goto ba
	}
	As = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hX)))))
	dU = As & -8
	goto ba
gp:
	Au = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hY)))))
	dT = Au & -8
	goto gq
gr:
	Aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dT)))))
	pf = Aw & -8
	goto gs
gt:
	Ay = *(*int32)(unsafe.Add(a, uint32(pg)+8))
	ph = Ay + 33
	goto gu
gv:
	dV = dJ - ph
	pk = int32(uint32(pj) >> 2)
	dW = 0
	h0 = pk
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = int32(uint32(h0-dW)>>1) + dW
	dY = *(*int32)(unsafe.Add(a, uint32(pi+hZ+dX*20+12)))
	if dY == dV {
		goto g7
	}
	Az = base.B2i32(uint32(dV) < uint32(dY))
	if uint32(dV) < uint32(dY) {
		goto g8
	}
	dZ = h0
g9:
	if uint32(dV) < uint32(dY) {
		goto ha
	}
	h1 = dX + 1
hb:
	if dZ != h1 {
		dW = h1
		h0 = dZ
		goto g6
	}
	h2 = dZ
hc:
	if uint32(h2) < uint32(pk) {
		goto hd
	}
	pl = 0
he:
	pm = pl
	goto gw
g7:
	h2 = dX
	goto hc
g8:
	dZ = dX
	goto g9
ha:
	h1 = dW
	goto hb
hd:
	pl = hZ + h2<<2 + 108
	goto he
gy:
	b0 = bX + 248
	goto u
gz:
	b0 = bX + 244
	goto u
gx:
	b0 = oq
	goto u
gl:
	AE = *(*int32)(unsafe.Add(a, uint32(po)))
	pp = AE
	goto gm
gi:
	AR = *(*int32)(unsafe.Add(a, uint32(aE&-1048576)+32))
	AS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(AR)+8))))
	if AS != 0 {
		goto hf
	}
	px = h4
hg:
	py = px | 256
	*(*uint16)(unsafe.Add(a, uint32(U)+28)) = uint16(py)
	pz = py
	goto gj
hf:
	AT = int32(*(*uint8)(unsafe.Add(a, uint32(U)+29)))
	if AT&1 == 0 {
		goto hh
	}
hi:
	AW = int32(*(*uint16)(unsafe.Add(a, uint32(U)+28)))
	px = AW
	goto hg
hj:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
hk:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
hh:
	AU = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if AU != 0 {
		goto hk
	}
	AV = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if AV != 0 {
		goto hj
	}
	goto hi
gk:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587849
	base.Wasm_trap_unreachable()
	for {
	}
hl:
	hD = d3
	y = b1
	bY = pH
	goto a6
be:
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+176))
	if d3 != 2 {
		goto hm
	}
	BC = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if BC != 0 {
		goto f0
	}
	goto hl
v:
	Br = *(*int32)(unsafe.Add(a, uint32(f)+68))
	switch Br - 1 {
	case 0:
		goto hn
	case 1:
		goto ho
	default:
	}
J:
	goto be
bf:
	m.StepsLeft = b - 1
	Fn4934(m, h8)
	a = m.M
	b = m.StepsLeft
	goto v
f2:
	Bq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, g+112, Bq)
	a = m.M
	b = m.StepsLeft
	goto v
f1:
	h8 = g + 112
	Bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+72)))
	if Bl != 1 {
		goto bf
	}
	Bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	switch Bm {
	case 0, 1:
		pI = h8
	default:
		goto bf
	case 7:
		goto hp
	}
hq:
	d2 = *(*int32)(unsafe.Add(a, uint32(pI)))
	m.StepsLeft = b - 1
	Fn4934(m, h8)
	a = m.M
	b = m.StepsLeft
	if d2 == 0 {
		goto v
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(f)))
	Bp = *(*int32)(unsafe.Add(a, uint32(pJ)+36))
	if Bp == d2 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(pJ)+36)) = d2
	*(*int32)(unsafe.Add(a, uint32(d2-4))) = 9
	goto v
hp:
	Bn = *(*int32)(unsafe.Add(a, uint32(f)+28))
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)+120))
	pI = Bo + 20
	goto hq
ho:
	Bx = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if Bx != 0 {
		goto J
	}
	By = int32(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	if By&1 == 0 {
		goto J
	}
	pN = *(*int32)(unsafe.Add(a, uint32(f)))
	pO = *(*int32)(unsafe.Add(a, uint32(f)+60))
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+72)))
	if Bz == 1 {
		goto hr
	}
	pP = pN
hs:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = pP
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	BB = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(BB)
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = pO
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = 1
	goto J
hn:
	Bs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Bs != 8 {
		goto J
	}
	pK = *(*int32)(unsafe.Add(a, uint32(f)))
	Bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(Bt)))
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+72)))
	if Bu == 1 {
		goto ht
	}
	pM = pK
hu:
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = 2
	m.StepsLeft = b - 1
	Bw = Fn7120(m, g+112, pM, h9)
	a = m.M
	b = m.StepsLeft
	goto be
ht:
	if h9 != 0 {
		goto hv
	}
	pL = 0
hw:
	*(*int32)(unsafe.Add(a, uint32(pK)+36)) = pL
	Bv = *(*int32)(unsafe.Add(a, uint32(f)))
	pM = Bv
	goto hu
hv:
	pL = h9 | 1
	goto hw
hr:
	*(*int32)(unsafe.Add(a, uint32(pN)+36)) = pO
	BA = *(*int32)(unsafe.Add(a, uint32(f)))
	pP = BA
	goto hs
hm:
	if uint32(d3) < 2 {
		hD = d3
		y = b1
		bY = pH
		goto a6
	}
	goto D
hx:
	ig = b2
	ih = d6
	ii = d7
	ij = d8
	ik = d9
	il = ea
	im = eb
	goto S
bg:
	if ie != aG {
		b3 = ie
		goto bY
	}
	goto hx
bZ:
	pU = ib + b3*24
	V = *(*int32)(unsafe.Add(a, uint32(pU)+4))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	BM = *(*int32)(unsafe.Add(a, uint32(pV)+4))
	BN = *(*int32)(unsafe.Add(a, uint32(BM&-4)+24))
	if V == BN {
		goto ao
	}
	BO = *(*int32)(unsafe.Add(a, uint32(pV&-1048576)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if aH == 0 {
		goto K
	}
	b4 = aH & -1048576
	BP = *(*int32)(unsafe.Add(a, uint32(b4)))
	if BP == 0 {
		goto hy
	}
	BQ = *(*int32)(unsafe.Add(a, uint32(aH-8)))
	pW = BQ & -4
hz:
	BR = *(*int32)(unsafe.Add(a, uint32(pW)))
	BS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(BR)+8))))
	if BS == 0 {
		goto K
	}
	BT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b4+int32(uint32(aH)>>6)&16380-192)))))
	if int32(uint32(BT)>>(uint(int32(uint32(aH)>>3))%32))&1 != 0 {
		goto K
	}
	pX = *(*int32)(unsafe.Add(a, uint32(b4)+32))
	BU = int32(*(*uint8)(unsafe.Add(a, uint32(pX)+16)))
	if BU == 1 {
		goto hA
	}
hB:
	BY = *(*int32)(unsafe.Add(a, uint32(pX)+4))
	BZ = int32(*(*uint8)(unsafe.Add(a, uint32(aH&-4096)+4)))
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, BY, aH, B0)
	a = m.M
	b = m.StepsLeft
K:
	pY = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = pY
	pZ = BO + 996
	if V&1048575 == pY {
		goto hC
	}
	B1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V&-1048576|int32(uint32(V)>>17)&4)+192))))
	if int32(uint32(B1)>>(uint(int32(uint32(V)>>14))%32))&1 != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn3417(m, pZ, V)
	a = m.M
	b = m.StepsLeft
ao:
	ic = b3 + 1
	if uint32(aG) <= uint32(ic) {
		ie = ic
		goto bg
	}
	b5 = ic
hD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B2 = *(*int32)(unsafe.Add(a, uint32(ib+b5*24)))
	id = ib
	p0 = 0
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B3 = *(*int32)(unsafe.Add(a, uint32(id)))
	if B2 != B3 {
		goto hF
	}
	p2 = 1
	p3 = b5 + p2
	if aG != p3 {
		b5 = p3
		goto hD
	}
	a8 = p2
	aI = b2
	a9 = d6
	ba = d7
	bb = d8
	bc = d9
	bd = ea
	be = eb
	goto z
hy:
	pW = b4 + 32
	goto hz
hA:
	BV = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	BW = *(*int32)(unsafe.Add(a, uint32(BV)+68))
	BX = *(*int32)(unsafe.Add(a, uint32(BL+172)))
	if BW != BX {
		goto K
	}
	goto hB
hC:
	m.StepsLeft = b - 1
	Fn3416(m, pZ, V)
	a = m.M
	b = m.StepsLeft
	goto ao
hF:
	p1 = p0 + 1
	if p1 != b5 {
		id = id + 24
		p0 = p1
		goto hE
	}
	ie = b5
	goto bg
bM:
	bg = ee
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(ed)))
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)+16))
	m.StepsLeft = b - 1
	Ce = m.T0[Cd].(func(*base.Module, int32, int32) int32)(m, ed, d+8)
	a = m.M
	b = m.StepsLeft
	if Ce == 0 {
		fm = bg
		goto ap
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	switch Cf - 1 {
	case 0:
		goto hH
	case 1:
		goto hI
	default:
		goto B
	}
hJ:
	ar = d
	G = N
	fn = bf
	cI = fm
	fo = b6
	fp = b7
	goto bN
ap:
	m.StepsLeft = b - 1
	E8 = Fn6593(m, d+8)
	a = m.M
	b = m.StepsLeft
	E9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if E9 != 0 {
		bg = fm
		goto hG
	}
	goto hJ
L:
	ei = b9 & -4
	switch b9&3 - 1 {
	case 0:
		goto hK
	case 1:
		goto hL
	case 2:
		goto hM
	default:
	}
	Cu = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if Cu&64 == 0 {
		goto M
	}
	Z = bg
c:
	CS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	switch CS - 1 {
	case 0:
		goto hN
	case 1:
		goto hO
	default:
		goto B
	}
hP:
	Cl = *(*int32)(unsafe.Add(a, uint32(d)+44))
	io = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Cm = *(*int32)(unsafe.Add(a, uint32(d)+348))
	Cn = *(*int32)(unsafe.Add(a, uint32(d)+344))
	p6 = Cm - Cn
	am = 0
	eg = *(*int32)(unsafe.Add(a, uint32(Cl)+48))
	if eg == am {
		W = am
		goto d
	}
	Co = *(*int32)(unsafe.Add(a, uint32(eg)+20))
	if Co == 0 {
		W = am
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(eg)+16))
	p7 = -2
	p8 = io * -480352335
	if uint32(p8) <= 1 {
		goto hQ
	}
	eh = p8 & p7
hR:
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+8)))
	ip = int32(uint32(eh) >> (uint(p9) % 32))
	iq = *(*int32)(unsafe.Add(a, uint32(b8+ip<<2)))
	if iq == 0 {
		W = am
		goto d
	}
	qa = 32 - p9
	if b8 != 0 {
		goto hS
	}
	qb = 0
hT:
	qc = b8 + qb<<2
	if eh == iq&-2 {
		goto hU
	}
hV:
	qe = -1
	qf = int32(int64(qe<<(uint(qa)%32)) ^ int64(qe))
	qg = qf & (ip + 1)
	qh = *(*int32)(unsafe.Add(a, uint32(b8+qg<<2)))
	if qh == 0 {
		W = am
		goto d
	}
	ir = 2
	is = qh
	it = qg
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eh == is&-2 {
		goto hX
	}
hY:
	qj = (ir + it) & qf
	qk = *(*int32)(unsafe.Add(a, uint32(b8+qj<<2)))
	if qk != 0 {
		ir = ir + 1
		is = qk
		it = qj
		goto hW
	}
	W = am
d:
	if W != 0 {
		goto hZ
	}
	qm = 0
h0:
	b9 = qm
	goto L
hH:
	Ck = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b9 = Ck
	goto L
hI:
	Cg = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if Cg != 1 {
		Cj = *(*int32)(unsafe.Add(a, uint32(d)+88))
		b9 = Cj - 32 | 3
		goto L
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if Ch != 1 {
		goto hP
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(d)+52))
	b9 = Ci - 48 | 1
	goto L
hQ:
	eh = p7
	goto hR
hS:
	qb = int32(1) << (uint(qa) % 32)
	goto hT
bh:
	if uint32(ql) < 2 {
		W = am
		goto d
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(iu)+12))
	if uint32(Cr) <= uint32(p6) {
		W = am
		goto d
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(iu)+8))
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs+p6<<2)))
	W = Ct
	goto d
hU:
	qd = qc + ip*20
	Cp = *(*int32)(unsafe.Add(a, uint32(qd)))
	if Cp == io {
		ql = iq
		iu = qd
		goto bh
	}
	goto hV
hX:
	qi = qc + it*20
	Cq = *(*int32)(unsafe.Add(a, uint32(qi)))
	if Cq == io {
		ql = is
		iu = qi
		goto bh
	}
	goto hY
hZ:
	qm = W | 2
	goto h0
M:
	Cy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	switch Cy - 1 {
	case 0:
		goto h1
	case 1:
		goto h2
	default:
		goto B
	}
hL:
	Cx = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+1)))
	if Cx != 0 {
		Z = bg
		goto c
	}
	goto M
hM:
	Cw = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+24)))
	if Cw&2 == 0 {
		goto M
	}
	Z = bg
	goto c
hK:
	Cv = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+32)))
	if Cv&64 == 0 {
		goto M
	}
	Z = bg
	goto c
N:
	aJ = Y & -4
	switch Y&3 - 1 {
	case 0:
		goto h3
	case 1:
		goto h4
	case 2:
		goto h5
	default:
	}
	CN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = CN | 64
	Z = Y
	goto c
h6:
	CE = *(*int32)(unsafe.Add(a, uint32(d)+44))
	iv = *(*int32)(unsafe.Add(a, uint32(d)+52))
	CF = *(*int32)(unsafe.Add(a, uint32(d)+348))
	CG = *(*int32)(unsafe.Add(a, uint32(d)+344))
	qn = CF - CG
	an = 0
	ej = *(*int32)(unsafe.Add(a, uint32(CE)+48))
	if ej == an {
		X = an
		goto e
	}
	CH = *(*int32)(unsafe.Add(a, uint32(ej)+20))
	if CH == 0 {
		X = an
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ej)+16))
	qo = -2
	qp = iv * -480352335
	if uint32(qp) <= 1 {
		goto h7
	}
	ek = qp & qo
h8:
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+8)))
	iw = int32(uint32(ek) >> (uint(qq) % 32))
	ix = *(*int32)(unsafe.Add(a, uint32(ca+iw<<2)))
	if ix == 0 {
		X = an
		goto e
	}
	qr = 32 - qq
	if ca != 0 {
		goto h9
	}
	qs = 0
ia:
	qt = ca + qs<<2
	if ek == ix&-2 {
		goto ib
	}
ic:
	qv = -1
	qw = int32(int64(qv<<(uint(qr)%32)) ^ int64(qv))
	qx = qw & (iw + 1)
	qy = *(*int32)(unsafe.Add(a, uint32(ca+qx<<2)))
	if qy == 0 {
		X = an
		goto e
	}
	iy = 2
	iz = qy
	iA = qx
id:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ek == iz&-2 {
		goto ie
	}
ig:
	qA = (iy + iA) & qw
	qB = *(*int32)(unsafe.Add(a, uint32(ca+qA<<2)))
	if qB != 0 {
		iy = iy + 1
		iz = qB
		iA = qA
		goto id
	}
	X = an
e:
	if X != 0 {
		goto ih
	}
	qD = 0
ii:
	Y = qD
	goto N
h1:
	CD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Y = CD
	goto N
h2:
	Cz = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if Cz != 1 {
		CC = *(*int32)(unsafe.Add(a, uint32(d)+88))
		Y = CC - 32 | 3
		goto N
	}
	CA = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if CA != 1 {
		goto h6
	}
	CB = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Y = CB - 48 | 1
	goto N
h7:
	ek = qo
	goto h8
h9:
	qs = int32(1) << (uint(qr) % 32)
	goto ia
bi:
	if uint32(qC) < 2 {
		X = an
		goto e
	}
	CK = *(*int32)(unsafe.Add(a, uint32(iB)+12))
	if uint32(CK) <= uint32(qn) {
		X = an
		goto e
	}
	CL = *(*int32)(unsafe.Add(a, uint32(iB)+8))
	CM = *(*int32)(unsafe.Add(a, uint32(CL+qn<<2)))
	X = CM
	goto e
ib:
	qu = qt + iw*20
	CI = *(*int32)(unsafe.Add(a, uint32(qu)))
	if CI == iv {
		qC = ix
		iB = qu
		goto bi
	}
	goto ic
ie:
	qz = qt + iA*20
	CJ = *(*int32)(unsafe.Add(a, uint32(qz)))
	if CJ == iv {
		qC = iz
		iB = qz
		goto bi
	}
	goto ig
ih:
	qD = X | 2
	goto ii
h4:
	CR = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ)+1)) = uint8(CR)
	Z = Y
	goto c
h5:
	CP = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+24)))
	CQ = CP | 2
	*(*uint8)(unsafe.Add(a, uint32(aJ)+24)) = uint8(CQ)
	Z = Y
	goto c
h3:
	CO = *(*int32)(unsafe.Add(a, uint32(aJ)+32))
	*(*int32)(unsafe.Add(a, uint32(aJ)+32)) = CO | 64
	Z = Y
	goto c
O:
	bh = ep & -4
	Dl = m.G0
	p = Dl - 32
	m.G0 = p
	Dm = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+24)))
	if Dm&1 == 0 {
		goto ij
	}
ik:
	m.G0 = p + 32
	fm = Z
	goto ap
il:
	Dc = *(*int32)(unsafe.Add(a, uint32(d)+44))
	iK = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Dd = *(*int32)(unsafe.Add(a, uint32(d)+348))
	De = *(*int32)(unsafe.Add(a, uint32(d)+344))
	qW = Dd - De
	ap = 0
	en = *(*int32)(unsafe.Add(a, uint32(Dc)+48))
	if en == ap {
		aq = ap
		goto f
	}
	Df = *(*int32)(unsafe.Add(a, uint32(en)+20))
	if Df == 0 {
		aq = ap
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(en)+16))
	qX = -2
	qY = iK * -480352335
	if uint32(qY) <= 1 {
		goto im
	}
	eo = qY & qX
in:
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(en)+8)))
	iL = int32(uint32(eo) >> (uint(qZ) % 32))
	iM = *(*int32)(unsafe.Add(a, uint32(cc+iL<<2)))
	if iM == 0 {
		aq = ap
		goto f
	}
	q0 = 32 - qZ
	if cc != 0 {
		goto io
	}
	q1 = 0
ip:
	q2 = cc + q1<<2
	if eo == iM&-2 {
		goto iq
	}
ir:
	q4 = -1
	q5 = int32(int64(q4<<(uint(q0)%32)) ^ int64(q4))
	q6 = q5 & (iL + 1)
	q7 = *(*int32)(unsafe.Add(a, uint32(cc+q6<<2)))
	if q7 == 0 {
		aq = ap
		goto f
	}
	iN = 2
	iO = q7
	iP = q6
is:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eo == iO&-2 {
		goto it
	}
iu:
	q9 = (iN + iP) & q5
	ra = *(*int32)(unsafe.Add(a, uint32(cc+q9<<2)))
	if ra != 0 {
		iN = iN + 1
		iO = ra
		iP = q9
		goto is
	}
	aq = ap
f:
	ep = aq
	goto O
iv:
	Db = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ep = Db
	goto O
bj:
	Da = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ep = Da - 32
	goto O
aq:
	qV = 3
	if iJ&qV != qV {
		fm = Z
		goto ap
	}
	C6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	switch C6 - 1 {
	case 0:
		goto iv
	case 1:
		goto iw
	default:
		goto B
	}
ix:
	CX = *(*int32)(unsafe.Add(a, uint32(d)+44))
	iC = *(*int32)(unsafe.Add(a, uint32(d)+52))
	CY = *(*int32)(unsafe.Add(a, uint32(d)+348))
	CZ = *(*int32)(unsafe.Add(a, uint32(d)+344))
	qE = CY - CZ
	ao = 0
	el = *(*int32)(unsafe.Add(a, uint32(CX)+48))
	if el == ao {
		aa = ao
		goto g
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(el)+20))
	if C0 == 0 {
		aa = ao
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(el)+16))
	qF = -2
	qG = iC * -480352335
	if uint32(qG) <= 1 {
		goto iy
	}
	em = qG & qF
iz:
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(el)+8)))
	iD = int32(uint32(em) >> (uint(qH) % 32))
	iE = *(*int32)(unsafe.Add(a, uint32(cb+iD<<2)))
	if iE == 0 {
		aa = ao
		goto g
	}
	qI = 32 - qH
	if cb != 0 {
		goto iA
	}
	qJ = 0
iB:
	qK = cb + qJ<<2
	if em == iE&-2 {
		goto iC
	}
iD:
	qM = -1
	qN = int32(int64(qM<<(uint(qI)%32)) ^ int64(qM))
	qO = qN & (iD + 1)
	qP = *(*int32)(unsafe.Add(a, uint32(cb+qO<<2)))
	if qP == 0 {
		aa = ao
		goto g
	}
	iF = 2
	iG = qP
	iH = qO
iE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if em == iG&-2 {
		goto iF
	}
iG:
	qR = (iF + iH) & qN
	qS = *(*int32)(unsafe.Add(a, uint32(cb+qR<<2)))
	if qS != 0 {
		iF = iF + 1
		iG = qS
		iH = qR
		goto iE
	}
	aa = ao
g:
	if aa != 0 {
		goto iH
	}
	qU = 0
iI:
	iJ = qU
	goto aq
hN:
	CW = *(*int32)(unsafe.Add(a, uint32(d)+32))
	iJ = CW
	goto aq
hO:
	CT = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if CT != 1 {
		goto bj
	}
	CU = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if CU != 1 {
		goto ix
	}
	CV = *(*int32)(unsafe.Add(a, uint32(d)+52))
	iJ = CV - 48 | 1
	goto aq
iy:
	em = qF
	goto iz
iA:
	qJ = int32(1) << (uint(qI) % 32)
	goto iB
bk:
	if uint32(qT) < 2 {
		aa = ao
		goto g
	}
	C3 = *(*int32)(unsafe.Add(a, uint32(iI)+12))
	if uint32(C3) <= uint32(qE) {
		aa = ao
		goto g
	}
	C4 = *(*int32)(unsafe.Add(a, uint32(iI)+8))
	C5 = *(*int32)(unsafe.Add(a, uint32(C4+qE<<2)))
	aa = C5
	goto g
iC:
	qL = qK + iD*20
	C1 = *(*int32)(unsafe.Add(a, uint32(qL)))
	if C1 == iC {
		qT = iE
		iI = qL
		goto bk
	}
	goto iD
iF:
	qQ = qK + iH*20
	C2 = *(*int32)(unsafe.Add(a, uint32(qQ)))
	if C2 == iC {
		qT = iG
		iI = qQ
		goto bk
	}
	goto iG
iH:
	qU = aa | 2
	goto iI
iw:
	C7 = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if C7 != 1 {
		goto bj
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if C8 != 1 {
		goto il
	}
	C9 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ep = C9 - 48
	goto O
im:
	eo = qX
	goto in
io:
	q1 = int32(1) << (uint(q0) % 32)
	goto ip
bl:
	if uint32(rb) < 2 {
		aq = ap
		goto f
	}
	Di = *(*int32)(unsafe.Add(a, uint32(iQ)+12))
	if uint32(Di) <= uint32(qW) {
		aq = ap
		goto f
	}
	Dj = *(*int32)(unsafe.Add(a, uint32(iQ)+8))
	Dk = *(*int32)(unsafe.Add(a, uint32(Dj+qW<<2)))
	aq = Dk
	goto f
iq:
	q3 = q2 + iL*20
	Dg = *(*int32)(unsafe.Add(a, uint32(q3)))
	if Dg == iK {
		rb = iM
		iQ = q3
		goto bl
	}
	goto ir
it:
	q8 = q2 + iP*20
	Dh = *(*int32)(unsafe.Add(a, uint32(q8)))
	if Dh == iK {
		rb = iO
		iQ = q8
		goto bl
	}
	goto iu
iJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8621305
	base.Wasm_trap_unreachable()
	for {
	}
iK:
	E6 = m.G0
	fl = E6 - 16
	m.G0 = fl
	*(*int32)(unsafe.Add(a, uint32(fl)+4)) = e1
	*(*int32)(unsafe.Add(a, uint32(fl))) = t
	m.StepsLeft = b - 1
	E7 = Fn10873(m, 8584077, fl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = E7
	base.Wasm_trap_unreachable()
	for {
	}
iL:
	E4 = m.G0
	fk = E4 - 16
	m.G0 = fk
	*(*int32)(unsafe.Add(a, uint32(fk)+4)) = eY
	*(*int32)(unsafe.Add(a, uint32(fk))) = cy
	m.StepsLeft = b - 1
	E5 = Fn10873(m, 8584077, fk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = E5
	base.Wasm_trap_unreachable()
	for {
	}
iM:
	E2 = m.G0
	fj = E2 - 16
	m.G0 = fj
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(fj))) = s
	m.StepsLeft = b - 1
	E3 = Fn10873(m, 8584077, fj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = E3
	base.Wasm_trap_unreachable()
	for {
	}
iN:
	E0 = m.G0
	fi = E0 - 16
	m.G0 = fi
	*(*int32)(unsafe.Add(a, uint32(fi)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(fi))) = cj
	m.StepsLeft = b - 1
	E1 = Fn10873(m, 8584077, fi)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = E1
	base.Wasm_trap_unreachable()
	for {
	}
ij:
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+36))
	rc = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = rc
	eq = bh + 32
	er = p + 8
	cd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[16]))))
	if cd != 0 {
		goto iO
	}
	rf = 0
iP:
	iZ = rf
iQ:
	if iZ == 0 {
		eP = eq
		goto ar
	}
	ci = iZ
	bj = bi
	ex = eq
iR:
	fJ++
	if fJ&511 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Dy = int32(*(*uint8)(unsafe.Add(a, uint32(Dx)+24)))
	if uint32((Dy-1)&255) < 2 {
		eP = ex
		goto ar
	}
	Dz = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ci)+280)), base.Ui32(int32(1))))
	rg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ci)+276))))
	ey = *(*int32)(unsafe.Add(a, uint32(rg)+4))
	if ey != 0 {
		goto iS
	}
iT:
	DD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ci)+280)), base.Ui32(int32(1))))
P:
	jc = *(*int32)(unsafe.Add(a, uint32(ex)))
	bn = *(*int32)(unsafe.Add(a, uint32(jc)+4))
	rz = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = rz
	eJ = p + 8
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[16]))))
	if cn != 0 {
		goto iU
	}
	rC = 0
iV:
	jl = rC
iW:
	if jl != 0 {
		ci = jl
		bj = bn
		ex = jc
		goto iR
	}
	eP = jc
ar:
	rD = 8
	D4 = *(*int32)(unsafe.Add(a, uint32(eP+rD)))
	eQ = *(*int32)(unsafe.Add(a, uint32(D4)+136))
	bo = *(*int32)(unsafe.Add(a, uint32(bh)+36))
	rE = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = rE
	eR = p + rD
	cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[16]))))
	if cs != 0 {
		goto iX
	}
	rH = 0
iY:
	ju = rH
iZ:
	if ju == 0 {
		ff = eq
		goto as
	}
	cx = ju
	bp = bo
	eX = eq
i0:
	fJ++
	if fJ&511 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ef = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Eg = int32(*(*uint8)(unsafe.Add(a, uint32(Ef)+24)))
	if uint32((Eg-1)&255) < 2 {
		ff = eX
		goto as
	}
	Eh = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cx)+280)), base.Ui32(int32(1))))
	rI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cx)+276))))
	eY = *(*int32)(unsafe.Add(a, uint32(rI)+4))
	if eY != 0 {
		goto i1
	}
i2:
	El = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cx)+280)), base.Ui32(int32(1))))
Q:
	jH = *(*int32)(unsafe.Add(a, uint32(eX)))
	bt = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	r1 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = r1
	e9 = p + 8
	cC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[16]))))
	if cC != 0 {
		goto i3
	}
	r4 = 0
i4:
	jQ = r4
i5:
	if jQ != 0 {
		cx = jQ
		bp = bt
		eX = jH
		goto i0
	}
	ff = jH
as:
	cH = *(*int32)(unsafe.Add(a, uint32(ff+8)))
	r5 = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	r6 = 1
	*(*int32)(unsafe.Add(a, uint32(eQ)+12)) = r5 + r6
	if 4294967294 <= uint32(r5-r6) {
		goto i6
	}
i7:
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+24)))
	EZ = EY | 1
	*(*uint8)(unsafe.Add(a, uint32(bh)+24)) = uint8(EZ)
	goto ik
bm:
	Dw = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cd)+56)), base.Ui32(int32(1))))
	iZ = 0
	goto iQ
i8:
	m.StepsLeft = b - 1
	Fn10874(m, ch, eu)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i9:
	m.StepsLeft = b - 1
	Fn10874(m, ce, es)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iO:
	Dn = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cd)+56)), base.Ui32(int32(1))))
	rd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cd)+52))))
	es = *(*int32)(unsafe.Add(a, uint32(rd)+4))
	if es != 0 {
		goto ja
	}
jb:
	if er != 0 {
		goto jc
	}
	goto bm
jd:
	if er != 0 {
		goto je
	}
jf:
	Du = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cd)+56)), base.Ui32(int32(1))))
	Dv = *(*int32)(unsafe.Add(a, uint32(cf)))
	rf = Dv
	goto iP
ja:
	Do = *(*int32)(unsafe.Add(a, uint32(rd)))
	iR = es
	et = rc
jg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(uint32(iR-et)>>1) + et
	if uint32(es) <= uint32(ce) {
		goto i9
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Do+ce<<2)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	Dp = base.B2i32(uint32(bi) < uint32(cg))
	if Dp == 0 {
		goto jh
	}
ji:
	if uint32(bi) < uint32(cg) {
		goto jj
	}
	iS = iR
jk:
	if uint32(bi) < uint32(cg) {
		goto jl
	}
	iT = ce + 1
jm:
	if iS != iT {
		iR = iS
		et = iT
		goto jg
	}
	goto jb
jh:
	Dq = *(*int32)(unsafe.Add(a, uint32(cf)+20))
	if uint32(bi) < uint32(cg+Dq) {
		goto jd
	}
	goto ji
jj:
	iS = ce
	goto jk
jl:
	iT = et
	goto jm
jc:
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	goto bm
je:
	eu = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if eu != 0 {
		goto jn
	}
jo:
	re = 0
jp:
	*(*int32)(unsafe.Add(a, uint32(er))) = re
	goto jf
jn:
	ev = bi - cg
	Dr = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	iU = eu
	ew = 0
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = int32(uint32(iU-ew)>>1) + ew
	if uint32(eu) <= uint32(ch) {
		goto i8
	}
	iV = Dr + ch*28
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	Ds = base.B2i32(uint32(ev) < uint32(iW))
	if Ds == 0 {
		goto jr
	}
js:
	if uint32(ev) < uint32(iW) {
		goto jt
	}
	iX = iU
ju:
	if uint32(ev) < uint32(iW) {
		goto jv
	}
	iY = ch + 1
jw:
	if iX != iY {
		iU = iX
		ew = iY
		goto jq
	}
	goto jo
jr:
	Dt = *(*int32)(unsafe.Add(a, uint32(iV)+8))
	if uint32(ev) < uint32(Dt) {
		re = iV
		goto jp
	}
	goto js
jt:
	iX = ch
	goto ju
jv:
	iY = ew
	goto jw
jx:
	DE = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ci)+280)), base.Ui32(int32(1))))
	eB = *(*int32)(unsafe.Add(a, uint32(aK)+132))
	if eB == 0 {
		goto P
	}
	i3 = aK + 84
	ab = aK + 104
	DF = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	eC = bj - DF
	DG = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	i4 = eB
	eD = 0
jy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(uint32(i4-eD)>>1) + eD
	if uint32(eB) <= uint32(s) {
		goto iM
	}
	eE = *(*int32)(unsafe.Add(a, uint32(DG+s<<2)))
	if eE != eC {
		goto jz
	}
	ck = p + 12
	bk = 0
	cl = -1
	DI = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	if DI == bk {
		bl = cl
		bm = bk
		goto w
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	rh = -2
	ri = s * -1640531527
	if uint32(ri) <= 1 {
		goto jA
	}
	eF = ri & rh
jB:
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+40)))
	eG = int32(uint32(eF) >> (uint(rj) % 32))
	i7 = *(*int32)(unsafe.Add(a, uint32(cm+eG<<2)))
	if i7 == 0 {
		bl = cl
		bm = bk
		goto w
	}
	rk = 32 - rj
	if cm != 0 {
		goto jC
	}
	rl = 0
jD:
	i8 = cm + rl<<2
	if eF == i7&-2 {
		goto jE
	}
jF:
	rm = -1
	rn = int32(int64(rm<<(uint(rk)%32)) ^ int64(rm))
	ro = rn & (eG + 1)
	rp = *(*int32)(unsafe.Add(a, uint32(cm+ro<<2)))
	if rp == 0 {
		bl = cl
		bm = bk
		goto w
	}
	eH = ro
	i9 = rp
	ja = 2
jG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eF == i9&-2 {
		goto jH
	}
jI:
	rq = (eH + ja) & rn
	rr = *(*int32)(unsafe.Add(a, uint32(cm+rq<<2)))
	if rr != 0 {
		eH = rq
		i9 = rr
		ja = ja + 1
		goto jG
	}
	bl = cl
	bm = bk
w:
	ru = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if uint32(ru) <= uint32(s) {
		jb = ru
		goto at
	}
	rv = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if uint32(rv) <= uint32(s) {
		jb = rv
		goto at
	}
	rw = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	if uint32(rw) <= uint32(s) {
		jb = rw
		goto at
	}
	rx = s << 2
	DO = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	DP = *(*int32)(unsafe.Add(a, uint32(rx+DO)))
	*(*int32)(unsafe.Add(a, uint32(ck)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(ck))) = DP
	DQ = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	DR = *(*int32)(unsafe.Add(a, uint32(rx+DQ)))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = DR
	DS = *(*int32)(unsafe.Add(a, uint32(ab)))
	DT = int32(*(*uint8)(unsafe.Add(a, uint32(DS+s))))
	*(*uint8)(unsafe.Add(a, uint32(ck)+8)) = uint8(DT)
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(p)+20)))
	if 12 < uint32(ry) {
		goto P
	}
	if int32(1)<<(uint(ry)%32)&4246 != 0 {
		eP = ex
		goto ar
	}
	goto P
iS:
	DA = *(*int32)(unsafe.Add(a, uint32(rg)))
	i0 = ey
	ez = 0
jJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(uint32(i0-ez)>>1) + ez
	if uint32(ey) <= uint32(cj) {
		goto iN
	}
	aK = *(*int32)(unsafe.Add(a, uint32(DA+cj<<2)))
	eA = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	DB = base.B2i32(uint32(bj) < uint32(eA))
	if DB == 0 {
		goto jK
	}
jL:
	if uint32(bj) < uint32(eA) {
		goto jM
	}
	i1 = i0
jN:
	if uint32(bj) < uint32(eA) {
		goto jO
	}
	i2 = cj + 1
jP:
	if i1 != i2 {
		i0 = i1
		ez = i2
		goto jJ
	}
	goto iT
jK:
	DC = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if uint32(bj) < uint32(eA+DC) {
		goto jx
	}
	goto jL
jM:
	i1 = cj
	goto jN
jO:
	i2 = ez
	goto jP
jz:
	DH = base.B2i32(uint32(eC) < uint32(eE))
	if uint32(eC) < uint32(eE) {
		goto jQ
	}
	i5 = i4
jR:
	if uint32(eC) < uint32(eE) {
		goto jS
	}
	i6 = s + 1
jT:
	if i5 != i6 {
		i4 = i5
		eD = i6
		goto jy
	}
	goto P
jQ:
	i5 = s
	goto jR
jS:
	i6 = eD
	goto jT
at:
	m.StepsLeft = b - 1
	Fn10874(m, s, jb)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jU:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8618556
	base.Wasm_trap_unreachable()
	for {
	}
jV:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619786
	base.Wasm_trap_unreachable()
	for {
	}
jW:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607314
	base.Wasm_trap_unreachable()
	for {
	}
jA:
	eF = rh
	goto jB
jC:
	rl = int32(1) << (uint(rk) % 32)
	goto jD
bn:
	if uint32(rt) < 2 {
		bl = cl
		bm = bk
		goto w
	}
	DL = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+12)))
	if DL == 1 {
		goto jW
	}
	eI = *(*int32)(unsafe.Add(a, uint32(i8+rs<<3)+4))
	if eI == -1 {
		goto jV
	}
	DM = *(*int32)(unsafe.Add(a, uint32(i3)+4))
	if uint32(DM) <= uint32(eI) {
		goto jU
	}
	DN = *(*int32)(unsafe.Add(a, uint32(i3)))
	bl = eI
	bm = DN + eI*28
	goto w
jE:
	DJ = *(*int32)(unsafe.Add(a, uint32(i8+eG<<3)))
	if DJ == s {
		rs = eG
		rt = i7
		goto bn
	}
	goto jF
jH:
	DK = *(*int32)(unsafe.Add(a, uint32(i8+eH<<3)))
	if DK == s {
		rs = eH
		rt = i9
		goto bn
	}
	goto jI
bo:
	D3 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cn)+56)), base.Ui32(int32(1))))
	jl = 0
	goto iW
jX:
	m.StepsLeft = b - 1
	Fn10874(m, cr, eM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jY:
	m.StepsLeft = b - 1
	Fn10874(m, co, eK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iU:
	DU = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cn)+56)), base.Ui32(int32(1))))
	rA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cn)+52))))
	eK = *(*int32)(unsafe.Add(a, uint32(rA)+4))
	if eK != 0 {
		goto jZ
	}
j0:
	if eJ != 0 {
		goto j1
	}
	goto bo
j2:
	if eJ != 0 {
		goto j3
	}
j4:
	D1 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cn)+56)), base.Ui32(int32(1))))
	D2 = *(*int32)(unsafe.Add(a, uint32(cp)))
	rC = D2
	goto iV
jZ:
	DV = *(*int32)(unsafe.Add(a, uint32(rA)))
	jd = eK
	eL = rz
j5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = int32(uint32(jd-eL)>>1) + eL
	if uint32(eK) <= uint32(co) {
		goto jY
	}
	cp = *(*int32)(unsafe.Add(a, uint32(DV+co<<2)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	DW = base.B2i32(uint32(bn) < uint32(cq))
	if DW == 0 {
		goto j6
	}
j7:
	if uint32(bn) < uint32(cq) {
		goto j8
	}
	je = jd
j9:
	if uint32(bn) < uint32(cq) {
		goto ka
	}
	jf = co + 1
kb:
	if je != jf {
		jd = je
		eL = jf
		goto j5
	}
	goto j0
j6:
	DX = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	if uint32(bn) < uint32(cq+DX) {
		goto j2
	}
	goto j7
j8:
	je = co
	goto j9
ka:
	jf = eL
	goto kb
j1:
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	goto bo
j3:
	eM = *(*int32)(unsafe.Add(a, uint32(cp)+76))
	if eM != 0 {
		goto kc
	}
kd:
	rB = 0
ke:
	*(*int32)(unsafe.Add(a, uint32(eJ))) = rB
	goto j4
kc:
	eN = bn - cq
	DY = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	jg = eM
	eO = 0
kf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(uint32(jg-eO)>>1) + eO
	if uint32(eM) <= uint32(cr) {
		goto jX
	}
	jh = DY + cr*28
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	DZ = base.B2i32(uint32(eN) < uint32(ji))
	if DZ == 0 {
		goto kg
	}
kh:
	if uint32(eN) < uint32(ji) {
		goto ki
	}
	jj = jg
kj:
	if uint32(eN) < uint32(ji) {
		goto kk
	}
	jk = cr + 1
kl:
	if jj != jk {
		jg = jj
		eO = jk
		goto kf
	}
	goto kd
kg:
	D0 = *(*int32)(unsafe.Add(a, uint32(jh)+8))
	if uint32(eN) < uint32(D0) {
		rB = jh
		goto ke
	}
	goto kh
ki:
	jj = cr
	goto kj
kk:
	jk = eO
	goto kl
bp:
	Ee = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cs)+56)), base.Ui32(int32(1))))
	ju = 0
	goto iZ
km:
	m.StepsLeft = b - 1
	Fn10874(m, cw, eU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kn:
	m.StepsLeft = b - 1
	Fn10874(m, ct, eS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iX:
	D5 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cs)+56)), base.Ui32(int32(1))))
	rF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cs)+52))))
	eS = *(*int32)(unsafe.Add(a, uint32(rF)+4))
	if eS != 0 {
		goto ko
	}
kp:
	if eR != 0 {
		goto kq
	}
	goto bp
kr:
	if eR != 0 {
		goto ks
	}
kt:
	Ec = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cs)+56)), base.Ui32(int32(1))))
	Ed = *(*int32)(unsafe.Add(a, uint32(cu)))
	rH = Ed
	goto iY
ko:
	D6 = *(*int32)(unsafe.Add(a, uint32(rF)))
	jm = eS
	eT = rE
ku:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = int32(uint32(jm-eT)>>1) + eT
	if uint32(eS) <= uint32(ct) {
		goto kn
	}
	cu = *(*int32)(unsafe.Add(a, uint32(D6+ct<<2)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	D7 = base.B2i32(uint32(bo) < uint32(cv))
	if D7 == 0 {
		goto kv
	}
kw:
	if uint32(bo) < uint32(cv) {
		goto kx
	}
	jn = jm
ky:
	if uint32(bo) < uint32(cv) {
		goto kz
	}
	jo = ct + 1
kA:
	if jn != jo {
		jm = jn
		eT = jo
		goto ku
	}
	goto kp
kv:
	D8 = *(*int32)(unsafe.Add(a, uint32(cu)+20))
	if uint32(bo) < uint32(cv+D8) {
		goto kr
	}
	goto kw
kx:
	jn = ct
	goto ky
kz:
	jo = eT
	goto kA
kq:
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	goto bp
ks:
	eU = *(*int32)(unsafe.Add(a, uint32(cu)+76))
	if eU != 0 {
		goto kB
	}
kC:
	rG = 0
kD:
	*(*int32)(unsafe.Add(a, uint32(eR))) = rG
	goto kt
kB:
	eV = bo - cv
	D9 = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	jp = eU
	eW = 0
kE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = int32(uint32(jp-eW)>>1) + eW
	if uint32(eU) <= uint32(cw) {
		goto km
	}
	jq = D9 + cw*28
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	Ea = base.B2i32(uint32(eV) < uint32(jr))
	if Ea == 0 {
		goto kF
	}
kG:
	if uint32(eV) < uint32(jr) {
		goto kH
	}
	js = jp
kI:
	if uint32(eV) < uint32(jr) {
		goto kJ
	}
	jt = cw + 1
kK:
	if js != jt {
		jp = js
		eW = jt
		goto kE
	}
	goto kC
kF:
	Eb = *(*int32)(unsafe.Add(a, uint32(jq)+8))
	if uint32(eV) < uint32(Eb) {
		rG = jq
		goto kD
	}
	goto kG
kH:
	js = cw
	goto kI
kJ:
	jt = eW
	goto kK
kL:
	Em = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cx)+280)), base.Ui32(int32(1))))
	e1 = *(*int32)(unsafe.Add(a, uint32(aL)+132))
	if e1 == 0 {
		goto Q
	}
	jy = aL + 84
	ac = aL + 104
	En = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	e2 = bp - En
	Eo = *(*int32)(unsafe.Add(a, uint32(aL)+128))
	jz = e1
	e3 = 0
kM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(uint32(jz-e3)>>1) + e3
	if uint32(e1) <= uint32(t) {
		goto iK
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(Eo+t<<2)))
	if e4 != e2 {
		goto kN
	}
	cz = p + 12
	bq = 0
	cA = -1
	Eq = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	if Eq == bq {
		br = cA
		bs = bq
		goto x
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ac)+48))
	rJ = -2
	rK = t * -1640531527
	if uint32(rK) <= 1 {
		goto kO
	}
	e5 = rK & rJ
kP:
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+40)))
	e6 = int32(uint32(e5) >> (uint(rL) % 32))
	jC = *(*int32)(unsafe.Add(a, uint32(cB+e6<<2)))
	if jC == 0 {
		br = cA
		bs = bq
		goto x
	}
	rM = 32 - rL
	if cB != 0 {
		goto kQ
	}
	rN = 0
kR:
	jD = cB + rN<<2
	if e5 == jC&-2 {
		goto kS
	}
kT:
	rO = -1
	rP = int32(int64(rO<<(uint(rM)%32)) ^ int64(rO))
	rQ = rP & (e6 + 1)
	rR = *(*int32)(unsafe.Add(a, uint32(cB+rQ<<2)))
	if rR == 0 {
		br = cA
		bs = bq
		goto x
	}
	e7 = rQ
	jE = rR
	jF = 2
kU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e5 == jE&-2 {
		goto kV
	}
kW:
	rS = (e7 + jF) & rP
	rT = *(*int32)(unsafe.Add(a, uint32(cB+rS<<2)))
	if rT != 0 {
		e7 = rS
		jE = rT
		jF = jF + 1
		goto kU
	}
	br = cA
	bs = bq
x:
	rW = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if uint32(rW) <= uint32(t) {
		jG = rW
		goto au
	}
	rX = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if uint32(rX) <= uint32(t) {
		jG = rX
		goto au
	}
	rY = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	if uint32(rY) <= uint32(t) {
		jG = rY
		goto au
	}
	rZ = t << 2
	Ew = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	Ex = *(*int32)(unsafe.Add(a, uint32(rZ+Ew)))
	*(*int32)(unsafe.Add(a, uint32(cz)+16)) = bs
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(cz))) = Ex
	Ey = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	Ez = *(*int32)(unsafe.Add(a, uint32(rZ+Ey)))
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = Ez
	EA = *(*int32)(unsafe.Add(a, uint32(ac)))
	EB = int32(*(*uint8)(unsafe.Add(a, uint32(EA+t))))
	*(*uint8)(unsafe.Add(a, uint32(cz)+8)) = uint8(EB)
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+20)))
	if 12 < uint32(r0) {
		goto Q
	}
	if int32(1)<<(uint(r0)%32)&4246 != 0 {
		ff = eX
		goto as
	}
	goto Q
i1:
	Ei = *(*int32)(unsafe.Add(a, uint32(rI)))
	jv = eY
	eZ = 0
kX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(uint32(jv-eZ)>>1) + eZ
	if uint32(eY) <= uint32(cy) {
		goto iL
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Ei+cy<<2)))
	e0 = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	Ej = base.B2i32(uint32(bp) < uint32(e0))
	if Ej == 0 {
		goto kY
	}
kZ:
	if uint32(bp) < uint32(e0) {
		goto k0
	}
	jw = jv
k1:
	if uint32(bp) < uint32(e0) {
		goto k2
	}
	jx = cy + 1
k3:
	if jw != jx {
		jv = jw
		eZ = jx
		goto kX
	}
	goto i2
kY:
	Ek = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if uint32(bp) < uint32(e0+Ek) {
		goto kL
	}
	goto kZ
k0:
	jw = cy
	goto k1
k2:
	jx = eZ
	goto k3
kN:
	Ep = base.B2i32(uint32(e2) < uint32(e4))
	if uint32(e2) < uint32(e4) {
		goto k4
	}
	jA = jz
k5:
	if uint32(e2) < uint32(e4) {
		goto k6
	}
	jB = t + 1
k7:
	if jA != jB {
		jz = jA
		e3 = jB
		goto kM
	}
	goto Q
k4:
	jA = t
	goto k5
k6:
	jB = e3
	goto k7
au:
	m.StepsLeft = b - 1
	Fn10874(m, t, jG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k8:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8618556
	base.Wasm_trap_unreachable()
	for {
	}
k9:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619786
	base.Wasm_trap_unreachable()
	for {
	}
la:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607314
	base.Wasm_trap_unreachable()
	for {
	}
kO:
	e5 = rJ
	goto kP
kQ:
	rN = int32(1) << (uint(rM) % 32)
	goto kR
bq:
	if uint32(rV) < 2 {
		br = cA
		bs = bq
		goto x
	}
	Et = int32(*(*uint8)(unsafe.Add(a, uint32(jy)+12)))
	if Et == 1 {
		goto la
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(jD+rU<<3)+4))
	if e8 == -1 {
		goto k9
	}
	Eu = *(*int32)(unsafe.Add(a, uint32(jy)+4))
	if uint32(Eu) <= uint32(e8) {
		goto k8
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(jy)))
	br = e8
	bs = Ev + e8*28
	goto x
kS:
	Er = *(*int32)(unsafe.Add(a, uint32(jD+e6<<3)))
	if Er == t {
		rU = e6
		rV = jC
		goto bq
	}
	goto kT
kV:
	Es = *(*int32)(unsafe.Add(a, uint32(jD+e7<<3)))
	if Es == t {
		rU = e7
		rV = jE
		goto bq
	}
	goto kW
br:
	EL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cC)+56)), base.Ui32(int32(1))))
	jQ = 0
	goto i5
lb:
	m.StepsLeft = b - 1
	Fn10874(m, cG, fc)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lc:
	m.StepsLeft = b - 1
	Fn10874(m, cD, fa)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i3:
	EC = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cC)+56)), base.Ui32(int32(1))))
	r2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cC)+52))))
	fa = *(*int32)(unsafe.Add(a, uint32(r2)+4))
	if fa != 0 {
		goto ld
	}
le:
	if e9 != 0 {
		goto lf
	}
	goto br
lg:
	if e9 != 0 {
		goto lh
	}
li:
	EJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cC)+56)), base.Ui32(int32(1))))
	EK = *(*int32)(unsafe.Add(a, uint32(cE)))
	r4 = EK
	goto i4
ld:
	ED = *(*int32)(unsafe.Add(a, uint32(r2)))
	jI = fa
	fb = r1
lj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = int32(uint32(jI-fb)>>1) + fb
	if uint32(fa) <= uint32(cD) {
		goto lc
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ED+cD<<2)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	EE = base.B2i32(uint32(bt) < uint32(cF))
	if EE == 0 {
		goto lk
	}
ll:
	if uint32(bt) < uint32(cF) {
		goto lm
	}
	jJ = jI
ln:
	if uint32(bt) < uint32(cF) {
		goto lo
	}
	jK = cD + 1
lp:
	if jJ != jK {
		jI = jJ
		fb = jK
		goto lj
	}
	goto le
lk:
	EF = *(*int32)(unsafe.Add(a, uint32(cE)+20))
	if uint32(bt) < uint32(cF+EF) {
		goto lg
	}
	goto ll
lm:
	jJ = cD
	goto ln
lo:
	jK = fb
	goto lp
lf:
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	goto br
lh:
	fc = *(*int32)(unsafe.Add(a, uint32(cE)+76))
	if fc != 0 {
		goto lq
	}
lr:
	r3 = 0
ls:
	*(*int32)(unsafe.Add(a, uint32(e9))) = r3
	goto li
lq:
	fd = bt - cF
	EG = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	jL = fc
	fe = 0
lt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = int32(uint32(jL-fe)>>1) + fe
	if uint32(fc) <= uint32(cG) {
		goto lb
	}
	jM = EG + cG*28
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	EH = base.B2i32(uint32(fd) < uint32(jN))
	if EH == 0 {
		goto lu
	}
lv:
	if uint32(fd) < uint32(jN) {
		goto lw
	}
	jO = jL
lx:
	if uint32(fd) < uint32(jN) {
		goto ly
	}
	jP = cG + 1
lz:
	if jO != jP {
		jL = jO
		fe = jP
		goto lt
	}
	goto lr
lu:
	EI = *(*int32)(unsafe.Add(a, uint32(jM)+8))
	if uint32(fd) < uint32(EI) {
		r3 = jM
		goto ls
	}
	goto lv
lw:
	jO = cG
	goto lx
ly:
	jP = fe
	goto lz
i6:
	r7 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+288))
	EM = *(*int32)(unsafe.Add(a, uint32(cH)+96))
	EN = *(*int32)(unsafe.Add(a, uint32(EM)+288))
	if r8 != EN {
		goto iJ
	}
	fg = *(*int32)(unsafe.Add(a, uint32(r8)+40))
	if fg != 0 {
		goto lA
	}
	jT = r7
lB:
	EV = *(*int32)(unsafe.Add(a, uint32(jT)+296))
	EW = *(*int32)(unsafe.Add(a, uint32(EV)+16))
	EX = *(*int32)(unsafe.Add(a, uint32(jT)+384))
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = EW + EX
	goto i7
lA:
	r9 = 0
	if fg != 1 {
		goto lC
	}
	jS = r9
lD:
	ES = *(*int32)(unsafe.Add(a, uint32(cH)+140))
	sf = ES + int32(uint32(jS)>>3)&536870908
	ET = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = int32(int64(ET) | int64(int32(1)<<(uint(jS)%32)))
lE:
	EU = *(*int32)(unsafe.Add(a, uint32(eQ)))
	jT = EU
	goto lB
lC:
	fh = r9
lF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sa = int32(uint32(fh)>>3) & 536870908
	EO = *(*int32)(unsafe.Add(a, uint32(cH)+140))
	sb = sa + EO
	EP = *(*int32)(unsafe.Add(a, uint32(sb)))
	sc = fh & 30
	*(*int32)(unsafe.Add(a, uint32(sb))) = int32(int64(EP) | int64(int32(1)<<(uint(sc)%32)))
	EQ = *(*int32)(unsafe.Add(a, uint32(cH)+140))
	sd = EQ + sa
	ER = *(*int32)(unsafe.Add(a, uint32(sd)))
	se = 2
	*(*int32)(unsafe.Add(a, uint32(sd))) = int32(int64(ER) | int64(se<<(uint(sc)%32)))
	jR = fh + se
	if fg&-2 != jR {
		fh = jR
		goto lF
	}
	if fg&1 == 0 {
		goto lE
	}
	jS = jR
	goto lD
bP:
	fz = cJ + 28
	goto W
bQ:
	sg = 0
	Fd = m.G0
	sh = 32
	ad = Fd - sh
	m.G0 = ad
	si = *(*int32)(unsafe.Add(a, uint32(cJ)+36))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = sg
	sj = cJ + sh
	m.StepsLeft = b - 1
	sk = Fn7352(m, si, ad+8)
	a = m.M
	b = m.StepsLeft
	if sk == sg {
		fy = sj
		goto av
	}
	bu = si
	cK = sk
	fq = sj
lG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fe = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	Ff = int32(*(*uint8)(unsafe.Add(a, uint32(Fe)+24)))
	if uint32((Ff-1)&255) < 2 {
		fy = fq
		goto av
	}
	Fg = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cK)+280)), base.Ui32(int32(1))))
	sl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cK)+276))))
	fr = *(*int32)(unsafe.Add(a, uint32(sl)+4))
	if fr != 0 {
		goto lH
	}
lI:
	Fk = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cK)+280)), base.Ui32(int32(1))))
R:
	j0 = *(*int32)(unsafe.Add(a, uint32(fq)))
	so = *(*int32)(unsafe.Add(a, uint32(j0)+4))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 0
	m.StepsLeft = b - 1
	sp = Fn7352(m, so, ad+8)
	a = m.M
	b = m.StepsLeft
	if sp != 0 {
		bu = so
		cK = sp
		fq = j0
		goto lG
	}
	fy = j0
av:
	Fp = *(*int32)(unsafe.Add(a, uint32(fy+8)))
	m.StepsLeft = b - 1
	Fq = Fn7170(m, Fp)
	a = m.M
	b = m.StepsLeft
	Fr = *(*int32)(unsafe.Add(a, uint32(Fq)))
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)))
	Ft = *(*int32)(unsafe.Add(a, uint32(Fs)+4))
	Fu = *(*int32)(unsafe.Add(a, uint32(Ft)+72))
	m.G0 = ad + 32
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu+56)))
	fz = Fv + 836
	goto W
bO:
	fz = cJ + 12
	goto W
lJ:
	m.StepsLeft = b - 1
	Fn10874(m, bv, fu)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lK:
	m.StepsLeft = b - 1
	Fn10874(m, cL, fr)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lL:
	Fl = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cK)+280)), base.Ui32(int32(1))))
	fu = *(*int32)(unsafe.Add(a, uint32(aM)+132))
	if fu == 0 {
		goto R
	}
	Fm = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	fv = bu - Fm
	Fn = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	fw = 0
	jX = fu
lM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(uint32(jX-fw)>>1) + fw
	if uint32(fu) <= uint32(bv) {
		goto lJ
	}
	fx = *(*int32)(unsafe.Add(a, uint32(Fn+bv<<2)))
	if fx != fv {
		goto lN
	}
	sm = 12
	m.StepsLeft = b - 1
	Fn7090(m, ad+sm, aM+104, bv, aM+84)
	a = m.M
	b = m.StepsLeft
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+20)))
	if uint32(sm) < uint32(sn) {
		goto R
	}
	if int32(1)<<(uint(sn)%32)&4246 != 0 {
		fy = fq
		goto av
	}
	goto R
lH:
	Fh = *(*int32)(unsafe.Add(a, uint32(sl)))
	fs = 0
	jU = fr
lO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = int32(uint32(jU-fs)>>1) + fs
	if uint32(fr) <= uint32(cL) {
		goto lK
	}
	aM = *(*int32)(unsafe.Add(a, uint32(Fh+cL<<2)))
	ft = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	Fi = base.B2i32(uint32(bu) < uint32(ft))
	if Fi == 0 {
		goto lP
	}
lQ:
	if uint32(bu) < uint32(ft) {
		goto lR
	}
	jV = jU
lS:
	if uint32(bu) < uint32(ft) {
		goto lT
	}
	jW = cL + 1
lU:
	if jV != jW {
		fs = jW
		jU = jV
		goto lO
	}
	goto lI
lP:
	Fj = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if uint32(bu) < uint32(ft+Fj) {
		goto lL
	}
	goto lQ
lR:
	jV = cL
	goto lS
lT:
	jW = fs
	goto lU
lN:
	Fo = base.B2i32(uint32(fv) < uint32(fx))
	if uint32(fv) < uint32(fx) {
		goto lV
	}
	jY = jX
lW:
	if uint32(fv) < uint32(fx) {
		goto lX
	}
	jZ = bv + 1
lY:
	if jY != jZ {
		fw = jZ
		jX = jY
		goto lM
	}
	goto R
lV:
	jY = bv
	goto lW
lX:
	jZ = fw
	goto lY
bR:
	FB = *(*int32)(unsafe.Add(a, uint32(j1)+4))
	sq = FB
	goto bS
bT:
	FD = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cM)+1028)), uint32(FD))
	goto bU
}
func Fn3746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var x uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, mw, c, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ int32
	var mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, eb int32
	var ec, mZ, ed, aq, ee, o, m0, ef, ar, b7, m1, eg, eh, ei, b8, ej int32
	var m2, m3, b9, B, ek, m4, m5, m6, el, m7, em, m8, ca, en, eo, m9 int32
	var na, nb, nc, nd, as, ne, ep, nf, ng, eq, at, nh, ni, er, es, au int32
	var et, p, nj, eu, av, cb, nk, ev, ew, ex, cc, ey, nl, nm, cd, C int32
	var ez, nn, no, np, eA, nq, D, nr, ce, eB, eC, ns, nt, nu, nv, nw int32
	var aw, nx, eD, ny, nz, eE, E, F, nA, eF, eG, nB, eH, ax, eI, e int32
	var nC, eJ, cf, eK, cg, eL, eM, nD, eN, eO, ay, G, ch, az, aA, eP int32
	var z, nE, ci, eQ, eR, aB, aC, aD, eS, eT, eU, eV, nF, cj, eW, nG int32
	var nH, ck, eX, eY, eZ, e0, H, e1, cl, nI, e2, e3, e4, cm, e5, nJ int32
	var nK, cn, I, e6, nL, nM, nN, e7, nO, e8, nP, co, e9, fa, nQ, nR int32
	var nS, nT, nU, aE, nV, fb, nW, nX, fc, aF, nY, fd, fe, nZ, ff, aG int32
	var fg, f, n0, fh, cp, fi, cq, fj, fk, n1, fl, fm, fn, aH, J, cr int32
	var aI, aJ, cs, fo, aK, n2, ct, fp, fq, cu, cv, cw, cx, fr, fs, ft int32
	var fu, n3, cy, fv, fw, aL, y, cz, fx, fy, aM, n4, n5, n6, fz, fA int32
	var fB, cA, n7, fC, fD, fE, cB, fF, n8, n9, cC, K, fG, oa, ob, oc int32
	var fH, od, fI, oe, cD, fJ, fK, of, og, oh, oi, oj, aN, ok, fL, ol int32
	var om, fM, aO, on, fN, fO, oo, fP, aP, fQ, q, op, fR, aQ, cE, oq int32
	var fS, fT, fU, cF, fV, or, os, cG, L, fW, ot, ou, ov, fX, ow, fY int32
	var ox, cH, fZ, f0, oy, oz, oA, oB, oC, aR, oD, f1, oE, oF, f2, aS int32
	var oG, f3, f4, oH, f5, aT, f6, g, oI, f7, cI, f8, cJ, f9, ga, oJ int32
	var gb, gc, cK, N, aU, aV, cL, gd, O, ge, oK, oL, gf, gg, gh, oM int32
	var oN, cM, gi, gj, aW, aX, aY, gk, gl, gm, gn, oO, cN, gp, oP, oQ int32
	var cO, gq, gr, gs, gt, P, gu, cP, oR, gv, gw, gx, cQ, gy, oS, oT int32
	var cR, Q, gz, oU, oV, oW, gA, oX, gB, oY, cS, gC, gD, oZ, o0, o1 int32
	var o2, o3, aZ, o4, gE, o5, o6, gF, a0, o7, gG, gH, o8, gI, a1, gJ int32
	var r, o9, gK, a2, cT, pa, gL, gM, gN, cU, gO, pb, pc, cV, R, gP int32
	var pd, pe, pf, gQ, pg, gR, ph, cW, gS, gT, pi, pj, pk, pl, pm, a3 int32
	var pn, gU, po, pp, gV, a4, pq, gW, gX, pr, gY, a5, gZ, h, ps, g0 int32
	var cX, g1, cY, g2, g3, pt, g4, g5, cZ, S, a6, a7, c0, g6, T, g7 int32
	var pu, pv, g8, g9, ha, pw, px, c1, hb, hc, a8, a9, ba, hd, he, hf int32
	var hg, py, c2, hh, pz, pA, c3, hi, hj, hk, hl, U, hm, c4, pB, hn int32
	var ho, hp, c5, hq, pC, pD, c6, V, hr, pE, pF, pG, hs, pH, ht, pI int32
	var c7, hu, hv, pJ, pK, pL, pM, pN, bb, pO, hw, pP, pQ, hx, bc, pR int32
	var hy, hz, pS, hA, bd, hB, s, pT, hC, be, c8, pU, hD, hE, hF, c9 int32
	var hG, pV, pW, da, W, hH, pX, pY, pZ, hI, p0, hJ, p1, db, hK, hL int32
	var p2, p3, p4, p5, p6, bf, p7, hM, p8, p9, hN, bg, qa, hO, hP, qb int32
	var hQ, bh, hR, i, qc, hS, dc, hT, dd, hU, hV, qd, hW, hX, bi, X int32
	var de, bj, bk, hY, A, qe, df, hZ, h0, bl, bm, bn, h1, h2, h3, h4 int32
	var qf, dg, h5, qg, qh, dh, h6, h7, h8, h9, Y, ia, di, qi, ib, ic int32
	var id, dj, ie, qj, qk, dk, Z, ig, ql, qm, qn, ih, qo, ii, qp, dl int32
	var ij, ik, qq, qr, qs, qt, qu, bo, qv, il, qw, qx, im, bp, qy, in int32
	var io, qz, ip, bq, iq, t, qA, ir, br, dm, qB, is, it, iu, dn, iv int32
	var qC, qD, do, aa, iw, qE, qF, qG, ix, qH, iy, qI, dp, iz, iA, qJ int32
	var qK, qL, qM, qN, bs, qO, iB, qP, qQ, iC, bt, qR, iD, iE, qS, iF int32
	var bu, iG, j, qT, bv, iH, dq, iI, dr, iJ, iK, qU, iL, iM, ab, bw int32
	var ds, bx, dt, iN, ac, du, iO, qV, qW, iP, iQ, iR, qX, qY, dv, iS int32
	var iT, dw, iU, qZ, iV, q0, q1, q2, by, bz, bA, iW, iX, iY, iZ, q3 int32
	var i0, dx, q4, q5, dy, i1, i2, i3, i4, ad, dz, q6, i5, i6, i7, dA int32
	var i8, q7, q8, dB, ae, i9, q9, ra, rb, ja, rc, jb, rd, dC, jc, jd int32
	var re, rf, rg, rh, ri, bB, rj, je, rk, rl, jf, bC, rm, jg, jh, rn int32
	var ji, bD, jj, u, ro, jk, bE, dD, rp, jl, jm, jn, dE, jo, rq, rr int32
	var dF, af, jp, rs, rt, ru, jq, rv, jr, rw, dG, js, jt, rx, ry, rz int32
	var rA, rB, bF, rC, ju, rD, rE, jv, bG, rF, jw, jx, rG, jy, bH, jz int32
	var v, rH, jA, bI, dH, rI, jB, jC, jD, dI, jE, rJ, rK, dJ, ag, jF int32
	var rL, rM, rN, jG, rO, jH, rP, dK, jI, jJ, rQ, rR, rS, rT, rU, bJ int32
	var rV, jK, rW, rX, jL, bK, rY, jM, jN, rZ, jO, bL, jP, k, r0, jQ int32
	var dL, jR, dM, jS, jT, r1, jU, jV, dN, ah, bM, bN, dO, jW, ai, jX int32
	var r2, r3, jY, jZ, j0, r4, r5, dP, j1, j2, bO, bP, bQ, j3, j4, j5 int32
	var j6, r6, dQ, j7, r7, r8, dR, j8, j9, ka, kb, aj, kc, dS, r9, kd int32
	var ke, kf, dT, kg, sa, sb, dU, ak, kh, sc, sd, se, ki, sf, kj, sg int32
	var dV, kk, kl, sh, si, sj, sk, sl, bR, sm, km, sn, so, kn, bS, sp int32
	var ko, kp, sq, kq, bT, kr, l, sr, ks, dW, kt, dX, ku, kv, ss, kw int32
	var kx, dY, al, bU, bV, dZ, ky, am, kz, st, su, kA, kB, kC, sv, sw int32
	var d0, kD, kE, bW, bX, bY, kF, kG, kH, kI, sx, d1, kJ, sy, sz, d2 int32
	var kK, kL, kM, kN, an, kO, d3, sA, kP, kQ, kR, d4, kS, sB, sC, d5 int32
	var ao, kT, sD, sE, sF, kU, sG, kV, sH, d6, kW, kX, sI, sJ, sK, sL int32
	var sM, bZ, sN, kY, sO, sP, kZ, b0, sQ, k0, k1, sR, k2, b1, k3, w int32
	var sS, k4, b2, d7, sT, k5, k6, k7, d8, k8, sU, sV, d9, ap, k9, sW int32
	var sX, sY, la, sZ, lb, s0, ea, lc, ld, s1, s2, s3, s4, s5, b3, s6 int32
	var le, s7, s8, lf, b4, s9, d int32
	var ta, lg, lh, li, lj, tb, tc, td, te, tf, lk, ll, lm, ln, tg, th int64
	var ti, tj, b5, tk, lo, lp, lq, lr, tl, tm, tn, to, ls, tp, lt, lu int64
	var lv, lw, tq, tr, ts, tt, tu, lx, ly, lz, lA, tv, tw, tx, ty, lB int64
	var tz, lC, lD, lE, lF, tA, tB, tC, tD, tE, lG, lH, lI, lJ, tF, tG int64
	var tH, tI, lK, tJ, lL, lM, lN, lO, tK, tL, tM, tN, tO, lP, lQ, lR int64
	var lS, tP, tQ, tR, tS, b6, tT, lT, lU, lV, lW, tU, tV, tW, tX, tY int64
	var lX, lY, lZ, l5, tZ, t0, t1, t2, t3, l6, l7, l8, l9, t4, t5, t6 int64
	var t7, t8, ma, mb, mc, md, t9, ua, ub, uc, ud, me, mf, mg, mh, ue int64
	var uf, ug, uh, mi, ui, mj, mk, ml, mm, uj, uk, ul, um, mn, un, mo int64
	var mp, mq, mr, uo, up, uq, ur, us, ms, mt, mu, mv, ut, uu, uv, uw int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mZ, nh, nA, nB, nY, nZ, on, oo, oG, oH, o7, o8, pq, pr, pR, pS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qa, qb, qy, qz, qR, qS, q1, q2, rm, rn, rF, rG, rY, rZ, sp, sq
	_, _, _ = sQ, sR, s9
	n = 0
	mw = m.G0
	c = mw - 16
	m.G0 = c
	switch l3 - 1 {
	case 0:
		goto aQ
	case 1:
		goto aR
	case 2:
		goto aS
	case 3:
		goto aT
	case 4:
		goto aU
	case 5:
		goto aV
	case 6:
		goto aW
	case 7:
		goto aX
	case 8:
		goto aY
	case 9:
		goto aZ
	case 10:
		goto a0
	case 11:
		goto a1
	case 12:
		goto a2
	case 13:
		goto a3
	case 14:
		goto a4
	case 15:
		goto a5
	case 16:
		goto a6
	case 17:
		goto a7
	case 18:
		goto a8
	case 19:
		goto a9
	case 20:
		goto ba
	case 21:
		goto bb
	case 22:
		goto bc
	case 23:
		goto bd
	case 24:
		goto be
	case 25:
		goto bf
	case 26:
		goto bg
	case 27:
		goto bh
	case 28:
		goto bi
	case 29:
		goto bj
	case 30:
		goto bk
	case 31:
		goto bl
	case 32:
		goto bm
	case 33:
		goto bn
	case 34:
		goto bo
	case 35:
		goto bp
	case 36:
		goto bq
	case 37:
		goto br
	case 38:
		goto bs
	case 39:
		goto bt
	case 40:
		goto bu
	case 41:
		goto bv
	case 42:
		goto bw
	case 43:
		goto bx
	default:
	}
	m.StepsLeft = b - 1
	mx = Fn3772(m, l0, l1, l2, 0, l4)
	a = m.M
	b = m.StepsLeft
	d = mx
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	k0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k1 == 0 {
		goto by
	}
	k2 = l2 + 4
	b1 = k1
	k3 = n
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if b1 == w {
		goto bA
	}
	sS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = sS
bB:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k4
	m.StepsLeft = b - 1
	b2 = Fn3744(m, w, l0)
	a = m.M
	b = m.StepsLeft
	if b2 == 169 {
		d9 = k4
		goto d
	}
	d7 = 169 - b2
	sT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d7 == sT {
		goto bC
	}
	k6 = 1
	k7 = int32(uint32(170-b2) >> (uint(k6) % 32))
	if d7&k6 == 0 {
		d9 = k7
		goto d
	}
	d8 = k2 + k7<<2
	k8 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if k8 == 0 {
		goto bD
	}
	sU = *(*int32)(unsafe.Add(a, uint32(k8)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = sU
	sV = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(sV)+8)) = w
K:
	lb = b2 + k3
	us = *(*int64)(unsafe.Add(a, uint32(l4)))
	ms = us - 169
	*(*int64)(unsafe.Add(a, uint32(l4))) = ms
	if 0 < ms {
		goto L
	}
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+43)))
	if s0&1 != 0 {
		goto L
	}
	ea = 0
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if lc == 1 {
		b4 = ea
		goto e
	}
	ld = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ld == 0 {
		goto M
	}
	s1 = 0
	s2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ld)))))
	if s2 == s1 {
		goto M
	}
	s3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+40)) = uint8(s3)
M:
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	if s4 != 0 {
		b4 = ea
		goto e
	}
	if lc == 0 {
		goto bE
	}
bF:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 1000
L:
	lf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if lf != 0 {
		b1 = lf
		k3 = lb
		goto bz
	}
	b4 = 1
e:
	s9 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k0)+2292)), base.Ui32(lb)))
	d = b4
	goto a
bj:
	ko = *(*int32)(unsafe.Add(a, uint32(l0)))
	kp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if kp == 0 {
		goto bG
	}
	kq = l2 + 4
	bT = kp
	kr = n
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if bT == l {
		goto bI
	}
	sr = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = sr
bJ:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(ks)+uint32(_consts[17]))))
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(ks)+uint32(_consts[18]))))
	dX = *(*int32)(unsafe.Add(a, uint32(l)))
	if kt == dX&65535 {
		goto bK
	}
	kw = kt
	kx = dX
bL:
	dY = kw
	al = l
	bU = kx
	bV = 32
	dZ = 0
bM:
	x++
	if x&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ky = dY & 65535
	am = l + ky
	kz = am&-1048576 | 64
	st = 0
	su = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kz+int32(uint32(am)>>6)&16380-256)))))
	kA = int32(uint32(am) >> 3)
	if int32(uint32(su)>>(uint(kA)%32))&1 == st {
		goto bN
	}
bO:
	d0 = ky & 4095
	if d0 != bV&65535 {
		goto bP
	}
	kE = al
bQ:
	bW = kE
	bX = d0 + 16
	bY = dZ + 1
bR:
	kF = dY + dW
	kG = 65535
	kH = kF & kG
	if base.B2i32(4095 < uint32(kH))|base.B2i32(kH != bU&kG) == 0 {
		goto bS
	}
	d1 = kF
	kJ = bU
bT:
	if d1&65535 != 4096 {
		dY = d1
		al = bW
		bU = kJ
		bV = bX
		dZ = bY
		goto bM
	}
	sy = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = sy & -2
	if bX&65535 != 4096 {
		d2 = bW
		kK = bX
		kL = bY
		goto N
	}
	kN = bW
	an = bY
bU:
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(kN))) = kO
	if an == 254 {
		d5 = kO
		goto f
	}
	d3 = 254 - an
	sA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d3 == sA {
		goto bV
	}
	kQ = 1
	kR = int32(uint32(255-an) >> (uint(kQ) % 32))
	if d3&kQ == 0 {
		d5 = kR
		goto f
	}
	d4 = kq + kR<<2
	kS = *(*int32)(unsafe.Add(a, uint32(d4)))
	if kS == 0 {
		goto bW
	}
	sB = *(*int32)(unsafe.Add(a, uint32(kS)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = sB
	sC = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(sC)+8)) = l
O:
	kV = an + kr
	un = *(*int64)(unsafe.Add(a, uint32(l4)))
	mo = un - 254
	*(*int64)(unsafe.Add(a, uint32(l4))) = mo
	if 0 < mo {
		goto P
	}
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+43)))
	if sH&1 != 0 {
		goto P
	}
	d6 = 0
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if kW == 1 {
		b0 = d6
		goto g
	}
	kX = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if kX == 0 {
		goto Q
	}
	sI = 0
	sJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kX)))))
	if sJ == sI {
		goto Q
	}
	sK = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+40)) = uint8(sK)
Q:
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	if sL != 0 {
		b0 = d6
		goto g
	}
	if kW == 0 {
		goto bX
	}
bY:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 1000
P:
	kZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if kZ != 0 {
		bT = kZ
		kr = kV
		goto bH
	}
	b0 = 1
g:
	sQ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ko)+2292)), base.Ui32(kV)))
	d = b0
	goto a
bk:
	jM = *(*int32)(unsafe.Add(a, uint32(l0)))
	jN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if jN == 0 {
		goto bZ
	}
	jO = l2 + 4
	bL = jN
	jP = n
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	if bL == k {
		goto b1
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = r0
b2:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(jQ)+uint32(_consts[17]))))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(jQ)+uint32(_consts[18]))))
	dM = *(*int32)(unsafe.Add(a, uint32(k)))
	if jR == dM&65535 {
		goto b3
	}
	jU = jR
	jV = dM
b4:
	dN = jU
	ah = k
	bM = jV
	bN = 32
	dO = 0
b5:
	x++
	if x&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = dN & 65535
	ai = k + jW
	jX = ai&-1048576 | 64
	r2 = 0
	r3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jX+int32(uint32(ai)>>6)&16380-256)))))
	jY = int32(uint32(ai) >> 3)
	if int32(uint32(r3)>>(uint(jY)%32))&1 == r2 {
		goto b6
	}
b7:
	dP = jW & 4095
	if dP != bN&65535 {
		goto b8
	}
	j2 = ah
b9:
	bO = j2
	bP = dP + 16
	bQ = dO + 1
ca:
	j3 = dN + dL
	j4 = 65535
	j5 = j3 & j4
	if base.B2i32(4095 < uint32(j5))|base.B2i32(j5 != bM&j4) == 0 {
		goto cb
	}
	dQ = j3
	j7 = bM
cc:
	if dQ&65535 != 4096 {
		dN = dQ
		ah = bO
		bM = j7
		bN = bP
		dO = bQ
		goto b5
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r7 & -2
	if bP&65535 != 4096 {
		dR = bO
		j8 = bP
		j9 = bQ
		goto R
	}
	kb = bO
	aj = bQ
cd:
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(kb))) = kc
	if aj == 254 {
		dU = kc
		goto h
	}
	dS = 254 - aj
	r9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dS == r9 {
		goto ce
	}
	ke = 1
	kf = int32(uint32(255-aj) >> (uint(ke) % 32))
	if dS&ke == 0 {
		dU = kf
		goto h
	}
	dT = jO + kf<<2
	kg = *(*int32)(unsafe.Add(a, uint32(dT)))
	if kg == 0 {
		goto cf
	}
	sa = *(*int32)(unsafe.Add(a, uint32(kg)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = sa
	sb = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(sb)+8)) = k
S:
	kj = aj + jP
	ui = *(*int64)(unsafe.Add(a, uint32(l4)))
	mj = ui - 254
	*(*int64)(unsafe.Add(a, uint32(l4))) = mj
	if 0 < mj {
		goto T
	}
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+43)))
	if sg&1 != 0 {
		goto T
	}
	dV = 0
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if kk == 1 {
		bS = dV
		goto i
	}
	kl = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if kl == 0 {
		goto U
	}
	sh = 0
	si = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kl)))))
	if si == sh {
		goto U
	}
	sj = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+40)) = uint8(sj)
U:
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	if sk != 0 {
		bS = dV
		goto i
	}
	if kk == 0 {
		goto cg
	}
ch:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 1000
T:
	kn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if kn != 0 {
		bL = kn
		jP = kj
		goto b0
	}
	bS = 1
i:
	sp = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(jM)+2292)), base.Ui32(kj)))
	d = bS
	goto a
bl:
	jw = *(*int32)(unsafe.Add(a, uint32(l0)))
	jx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if jx == 0 {
		goto ci
	}
	jy = l2 + 4
	bH = jx
	jz = n
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if bH == v {
		goto ck
	}
	rH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = rH
cl:
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = jA
	m.StepsLeft = b - 1
	bI = Fn3743(m, v, l0)
	a = m.M
	b = m.StepsLeft
	if bI == 63 {
		dJ = jA
		goto j
	}
	dH = 63 - bI
	rI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dH == rI {
		goto cm
	}
	jC = 1
	jD = int32(uint32(64-bI) >> (uint(jC) % 32))
	if dH&jC == 0 {
		dJ = jD
		goto j
	}
	dI = jy + jD<<2
	jE = *(*int32)(unsafe.Add(a, uint32(dI)))
	if jE == 0 {
		goto cn
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(jE)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = rJ
	rK = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(rK)+8)) = v
V:
	jH = bI + jz
	ud = *(*int64)(unsafe.Add(a, uint32(l4)))
	me = ud - 63
	*(*int64)(unsafe.Add(a, uint32(l4))) = me
	if 0 < me {
		goto W
	}
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+43)))
	if rP&1 != 0 {
		goto W
	}
	dK = 0
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if jI == 1 {
		bK = dK
		goto k
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if jJ == 0 {
		goto X
	}
	rQ = 0
	rR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jJ)))))
	if rR == rQ {
		goto X
	}
	rS = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+40)) = uint8(rS)
X:
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	if rT != 0 {
		bK = dK
		goto k
	}
	if jI == 0 {
		goto co
	}
cp:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 1000
W:
	jL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if jL != 0 {
		bH = jL
		jz = jH
		goto cj
	}
	bK = 1
k:
	rY = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(jw)+2292)), base.Ui32(jH)))
	d = bK
	goto a
bm:
	jg = *(*int32)(unsafe.Add(a, uint32(l0)))
	jh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if jh == 0 {
		goto cq
	}
	ji = l2 + 4
	bD = jh
	jj = n
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if bD == u {
		goto cs
	}
	ro = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = ro
ct:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = jk
	m.StepsLeft = b - 1
	bE = Fn3742(m, u, l0)
	a = m.M
	b = m.StepsLeft
	if bE == 46 {
		dF = jk
		goto l
	}
	dD = 46 - bE
	rp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dD == rp {
		goto cu
	}
	jm = 1
	jn = int32(uint32(47-bE) >> (uint(jm) % 32))
	if dD&jm == 0 {
		dF = jn
		goto l
	}
	dE = ji + jn<<2
	jo = *(*int32)(unsafe.Add(a, uint32(dE)))
	if jo == 0 {
		goto cv
	}
	rq = *(*int32)(unsafe.Add(a, uint32(jo)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = rq
	rr = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(rr)+8)) = u
Y:
	jr = bE + jj
	t8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	ma = t8 - 46
	*(*int64)(unsafe.Add(a, uint32(l4))) = ma
	if 0 < ma {
		goto Z
	}
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+43)))
	if rw&1 != 0 {
		goto Z
	}
	dG = 0
	js = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if js == 1 {
		bG = dG
		goto m
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if jt == 0 {
		goto aa
	}
	rx = 0
	ry = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jt)))))
	if ry == rx {
		goto aa
	}
	rz = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+40)) = uint8(rz)
aa:
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	if rA != 0 {
		bG = dG
		goto m
	}
	if js == 0 {
		goto cw
	}
cx:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 1000
Z:
	jv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if jv != 0 {
		bD = jv
		jj = jr
		goto cr
	}
	bG = 1
m:
	rF = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(jg)+2292)), base.Ui32(jr)))
	d = bG
	goto a
bn:
	iD = *(*int32)(unsafe.Add(a, uint32(l0)))
	iE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if iE == 0 {
		goto cy
	}
	iF = l2 + 4
	bu = iE
	iG = n
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if bu == j {
		goto cA
	}
	qT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = qT
cB:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bv
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+uint32(_consts[17]))))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+uint32(_consts[18]))))
	dr = *(*int32)(unsafe.Add(a, uint32(j)))
	if iI == dr&65535 {
		goto cC
	}
	iL = dr
	iM = iI
cD:
	ab = j
	bw = iL
	ds = iM
	bx = 48
	dt = bv
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = ds & 65535
	ac = j + iN
	du = ac & -1048576
	iO = du | 64
	qV = 0
	qW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iO+int32(uint32(ac)>>6)&16380-256)))))
	iP = int32(uint32(ac) >> 3)
	if int32(uint32(qW)>>(uint(iP)%32))&1 == qV {
		goto cF
	}
cG:
	dv = iN & 4095
	if dv != bx&65535 {
		goto cH
	}
	iT = ab
cI:
	by = iT
	bz = dv + 88
	bA = dt + 1
cJ:
	iW = ds + dq
	iX = 65535
	iY = iW & iX
	if base.B2i32(4095 < uint32(iY))|base.B2i32(iY != bw&iX) == 0 {
		goto cK
	}
	i0 = bw
	dx = iW
cL:
	if dx&65535 != 4096 {
		ab = by
		bw = i0
		ds = dx
		bx = bz
		dt = bA
		goto cE
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q4 & -2
	if bz&65535 != 4096 {
		dy = by
		i1 = bz
		i2 = bA
		goto ab
	}
	i4 = by
	ad = bA
cM:
	*(*int32)(unsafe.Add(a, uint32(i4))) = 0
	if ad == 46 {
		dB = bv
		goto n
	}
	dz = 46 - ad
	q6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dz == q6 {
		goto cN
	}
	i6 = 1
	i7 = int32(uint32(47-ad) >> (uint(i6) % 32))
	if dz&i6 == 0 {
		dB = i7
		goto n
	}
	dA = iF + i7<<2
	i8 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if i8 == 0 {
		goto cO
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(i8)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q7
	q8 = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(q8)+8)) = j
ac:
	jb = ad + iG
	t3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	l6 = t3 - 46
	*(*int64)(unsafe.Add(a, uint32(l4))) = l6
	if 0 < l6 {
		goto ad
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+43)))
	if rd&1 != 0 {
		goto ad
	}
	dC = 0
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if jc == 1 {
		bC = dC
		goto o
	}
	jd = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if jd == 0 {
		goto ae
	}
	re = 0
	rf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jd)))))
	if rf == re {
		goto ae
	}
	rg = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+40)) = uint8(rg)
ae:
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	if rh != 0 {
		bC = dC
		goto o
	}
	if jc == 0 {
		goto cP
	}
cQ:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 1000
ad:
	jf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if jf != 0 {
		bu = jf
		iG = jb
		goto cz
	}
	bC = 1
o:
	rm = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(iD)+2292)), base.Ui32(jb)))
	d = bC
	goto a
bo:
	in = *(*int32)(unsafe.Add(a, uint32(l0)))
	io = *(*int32)(unsafe.Add(a, uint32(l1)))
	if io == 0 {
		goto cR
	}
	ip = l2 + 4
	bq = io
	iq = n
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if bq == t {
		goto cT
	}
	qA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = qA
cU:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ir
	m.StepsLeft = b - 1
	br = Fn3740(m, t, l0)
	a = m.M
	b = m.StepsLeft
	if br == 254 {
		do = ir
		goto p
	}
	dm = 254 - br
	qB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dm == qB {
		goto cV
	}
	it = 1
	iu = int32(uint32(255-br) >> (uint(it) % 32))
	if dm&it == 0 {
		do = iu
		goto p
	}
	dn = ip + iu<<2
	iv = *(*int32)(unsafe.Add(a, uint32(dn)))
	if iv == 0 {
		goto cW
	}
	qC = *(*int32)(unsafe.Add(a, uint32(iv)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = qC
	qD = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(qD)+8)) = t
af:
	iy = br + iq
	tY = *(*int64)(unsafe.Add(a, uint32(l4)))
	lX = tY - 254
	*(*int64)(unsafe.Add(a, uint32(l4))) = lX
	if 0 < lX {
		goto ag
	}
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+43)))
	if qI&1 != 0 {
		goto ag
	}
	dp = 0
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if iz == 1 {
		bt = dp
		goto q
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if iA == 0 {
		goto ah
	}
	qJ = 0
	qK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iA)))))
	if qK == qJ {
		goto ah
	}
	qL = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+40)) = uint8(qL)
ah:
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	if qM != 0 {
		bt = dp
		goto q
	}
	if iz == 0 {
		goto cX
	}
cY:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 1000
ag:
	iC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if iC != 0 {
		bq = iC
		iq = iy
		goto cS
	}
	bt = 1
q:
	qR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(in)+2292)), base.Ui32(iy)))
	d = bt
	goto a
bp:
	hO = *(*int32)(unsafe.Add(a, uint32(l0)))
	hP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if hP == 0 {
		goto cZ
	}
	hQ = l2 + 4
	bh = hP
	hR = n
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if bh == i {
		goto c1
	}
	qc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = qc
c2:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(hS)+uint32(_consts[17]))))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(hS)+uint32(_consts[18]))))
	dd = *(*int32)(unsafe.Add(a, uint32(i)))
	if hT == dd&65535 {
		goto c3
	}
	hW = hT
	hX = dd
c4:
	bi = hW
	X = i
	de = 0
	bj = hX
	bk = 32
c5:
	x++
	if x&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = bi & 65535
	A = i + hY
	qe = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A&-1048576|int32(uint32(A)>>6)&16380-192)))))
	if int32(uint32(qe)>>(uint(int32(uint32(bi)>>3))%32))&1 != 0 {
		goto c6
	}
	b6 = 5425512962855750475
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = b6
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = b6
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(A))) = b6
	bl = X
	bm = de
	bn = bk
c7:
	h1 = bi + dc
	h2 = 65535
	h3 = h1 & h2
	if base.B2i32(4095 < uint32(h3))|base.B2i32(h3 != bj&h2) == 0 {
		goto c8
	}
	dg = h1
	h5 = bj
c9:
	if dg&65535 != 4096 {
		bi = dg
		X = bl
		de = bm
		bj = h5
		bk = bn
		goto c5
	}
	qg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = qg & -2
	if bn&65535 != 4096 {
		dh = bl
		h6 = bm
		h7 = bn
		goto ai
	}
	h9 = bl
	Y = bm
da:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(h9))) = ia
	if Y == 127 {
		dk = ia
		goto r
	}
	di = 127 - Y
	qi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if di == qi {
		goto db
	}
	ic = 1
	id = int32(uint32(128-Y) >> (uint(ic) % 32))
	if di&ic == 0 {
		dk = id
		goto r
	}
	dj = hQ + id<<2
	ie = *(*int32)(unsafe.Add(a, uint32(dj)))
	if ie == 0 {
		goto dc
	}
	qj = *(*int32)(unsafe.Add(a, uint32(ie)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = qj
	qk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(qk)+8)) = i
aj:
	ii = Y + hR
	tT = *(*int64)(unsafe.Add(a, uint32(l4)))
	lT = tT - 127
	*(*int64)(unsafe.Add(a, uint32(l4))) = lT
	if 0 < lT {
		goto ak
	}
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+43)))
	if qp&1 != 0 {
		goto ak
	}
	dl = 0
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if ij == 1 {
		bp = dl
		goto s
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ik == 0 {
		goto al
	}
	qq = 0
	qr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ik)))))
	if qr == qq {
		goto al
	}
	qs = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+40)) = uint8(qs)
al:
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	if qt != 0 {
		bp = dl
		goto s
	}
	if ij == 0 {
		goto dd
	}
de:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 1000
ak:
	im = *(*int32)(unsafe.Add(a, uint32(l1)))
	if im != 0 {
		bh = im
		hR = ii
		goto c0
	}
	bp = 1
s:
	qy = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(hO)+2292)), base.Ui32(ii)))
	d = bp
	goto a
bq:
	hy = *(*int32)(unsafe.Add(a, uint32(l0)))
	hz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if hz == 0 {
		goto df
	}
	hA = l2 + 4
	bd = hz
	hB = n
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if bd == s {
		goto dh
	}
	pT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = pT
di:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = hC
	m.StepsLeft = b - 1
	be = Fn3739(m, s, l0)
	a = m.M
	b = m.StepsLeft
	if be == 169 {
		da = hC
		goto t
	}
	c8 = 169 - be
	pU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c8 == pU {
		goto dj
	}
	hE = 1
	hF = int32(uint32(170-be) >> (uint(hE) % 32))
	if c8&hE == 0 {
		da = hF
		goto t
	}
	c9 = hA + hF<<2
	hG = *(*int32)(unsafe.Add(a, uint32(c9)))
	if hG == 0 {
		goto dk
	}
	pV = *(*int32)(unsafe.Add(a, uint32(hG)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(pW)+8)) = s
am:
	hJ = be + hB
	tO = *(*int64)(unsafe.Add(a, uint32(l4)))
	lP = tO - 169
	*(*int64)(unsafe.Add(a, uint32(l4))) = lP
	if 0 < lP {
		goto an
	}
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+43)))
	if p1&1 != 0 {
		goto an
	}
	db = 0
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if hK == 1 {
		bg = db
		goto u
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if hL == 0 {
		goto ao
	}
	p2 = 0
	p3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hL)))))
	if p3 == p2 {
		goto ao
	}
	p4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+40)) = uint8(p4)
ao:
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	if p5 != 0 {
		bg = db
		goto u
	}
	if hK == 0 {
		goto dl
	}
dm:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 1000
an:
	hN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if hN != 0 {
		bd = hN
		hB = hJ
		goto dg
	}
	bg = 1
u:
	qa = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(hy)+2292)), base.Ui32(hJ)))
	d = bg
	goto a
br:
	gW = *(*int32)(unsafe.Add(a, uint32(l0)))
	gX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gX == 0 {
		goto dn
	}
	gY = l2 + 4
	a5 = gX
	gZ = n
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if a5 == h {
		goto dp
	}
	ps = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = ps
dq:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(g0)+uint32(_consts[17]))))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(g0)+uint32(_consts[18]))))
	cY = *(*int32)(unsafe.Add(a, uint32(h)))
	if g1 == cY&65535 {
		goto dr
	}
	g4 = g1
	g5 = cY
ds:
	cZ = g4
	S = h
	a6 = g5
	a7 = 32
	c0 = 0
dt:
	x++
	if x&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = cZ & 65535
	T = h + g6
	g7 = T&-1048576 | 64
	pu = 0
	pv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g7+int32(uint32(T)>>6)&16380-256)))))
	g8 = int32(uint32(T) >> 3)
	if int32(uint32(pv)>>(uint(g8)%32))&1 == pu {
		goto du
	}
dv:
	c1 = g6 & 4095
	if c1 != a7&65535 {
		goto dw
	}
	hc = S
dx:
	a8 = hc
	a9 = c1 + 16
	ba = c0 + 1
dy:
	hd = cZ + cX
	he = 65535
	hf = hd & he
	if base.B2i32(4095 < uint32(hf))|base.B2i32(hf != a6&he) == 0 {
		goto dz
	}
	c2 = hd
	hh = a6
dA:
	if c2&65535 != 4096 {
		cZ = c2
		S = a8
		a6 = hh
		a7 = a9
		c0 = ba
		goto dt
	}
	pz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = pz & -2
	if a9&65535 != 4096 {
		c3 = a8
		hi = a9
		hj = ba
		goto ap
	}
	hl = a8
	U = ba
dB:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(hl))) = hm
	if U == 254 {
		c6 = hm
		goto v
	}
	c4 = 254 - U
	pB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c4 == pB {
		goto dC
	}
	ho = 1
	hp = int32(uint32(255-U) >> (uint(ho) % 32))
	if c4&ho == 0 {
		c6 = hp
		goto v
	}
	c5 = gY + hp<<2
	hq = *(*int32)(unsafe.Add(a, uint32(c5)))
	if hq == 0 {
		goto dD
	}
	pC = *(*int32)(unsafe.Add(a, uint32(hq)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = pC
	pD = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(pD)+8)) = h
aq:
	ht = U + gZ
	tJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	lL = tJ - 254
	*(*int64)(unsafe.Add(a, uint32(l4))) = lL
	if 0 < lL {
		goto ar
	}
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+43)))
	if pI&1 != 0 {
		goto ar
	}
	c7 = 0
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if hu == 1 {
		bc = c7
		goto w
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if hv == 0 {
		goto as
	}
	pJ = 0
	pK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hv)))))
	if pK == pJ {
		goto as
	}
	pL = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+40)) = uint8(pL)
as:
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	if pM != 0 {
		bc = c7
		goto w
	}
	if hu == 0 {
		goto dE
	}
dF:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 1000
ar:
	hx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if hx != 0 {
		a5 = hx
		gZ = ht
		goto do
	}
	bc = 1
w:
	pR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(gW)+2292)), base.Ui32(ht)))
	d = bc
	goto a
bs:
	gG = *(*int32)(unsafe.Add(a, uint32(l0)))
	gH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gH == 0 {
		goto dG
	}
	gI = l2 + 4
	a1 = gH
	gJ = n
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if a1 == r {
		goto dI
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = o9
dJ:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = gK
	m.StepsLeft = b - 1
	a2 = Fn3738(m, r, l0)
	a = m.M
	b = m.StepsLeft
	if a2 == 127 {
		cV = gK
		goto x
	}
	cT = 127 - a2
	pa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cT == pa {
		goto dK
	}
	gM = 1
	gN = int32(uint32(128-a2) >> (uint(gM) % 32))
	if cT&gM == 0 {
		cV = gN
		goto x
	}
	cU = gI + gN<<2
	gO = *(*int32)(unsafe.Add(a, uint32(cU)))
	if gO == 0 {
		goto dL
	}
	pb = *(*int32)(unsafe.Add(a, uint32(gO)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(pc)+8)) = r
at:
	gR = a2 + gJ
	tE = *(*int64)(unsafe.Add(a, uint32(l4)))
	lG = tE - 127
	*(*int64)(unsafe.Add(a, uint32(l4))) = lG
	if 0 < lG {
		goto au
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+43)))
	if ph&1 != 0 {
		goto au
	}
	cW = 0
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if gS == 1 {
		a4 = cW
		goto y
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if gT == 0 {
		goto av
	}
	pi = 0
	pj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gT)))))
	if pj == pi {
		goto av
	}
	pk = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+40)) = uint8(pk)
av:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	if pl != 0 {
		a4 = cW
		goto y
	}
	if gS == 0 {
		goto dM
	}
dN:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 1000
au:
	gV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gV != 0 {
		a1 = gV
		gJ = gR
		goto dH
	}
	a4 = 1
y:
	pq = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(gG)+2292)), base.Ui32(gR)))
	d = a4
	goto a
bt:
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f4 == 0 {
		goto dO
	}
	f5 = l2 + 4
	aT = f4
	f6 = n
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if aT == g {
		goto dQ
	}
	oI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = oI
dR:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+uint32(_consts[17]))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+uint32(_consts[18]))))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if f8 == cJ&65535 {
		goto dS
	}
	gb = f8
	gc = cJ
dT:
	cK = gb
	N = g
	aU = gc
	aV = 32
	cL = 0
dU:
	x++
	if x&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = cK & 65535
	O = g + gd
	ge = O&-1048576 | 64
	oK = 0
	oL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ge+int32(uint32(O)>>6)&16380-256)))))
	gf = int32(uint32(O) >> 3)
	if int32(uint32(oL)>>(uint(gf)%32))&1 == oK {
		goto dV
	}
dW:
	cM = gd & 4095
	if cM != aV&65535 {
		goto dX
	}
	gj = N
dY:
	aW = gj
	aX = cM + 16
	aY = cL + 1
dZ:
	gk = cK + cI
	gl = 65535
	gm = gk & gl
	if base.B2i32(4095 < uint32(gm))|base.B2i32(gm != aU&gl) == 0 {
		goto d0
	}
	cN = gk
	gp = aU
d1:
	if cN&65535 != 4096 {
		cK = cN
		N = aW
		aU = gp
		aV = aX
		cL = aY
		goto dU
	}
	oP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = oP & -2
	if aX&65535 != 4096 {
		cO = aW
		gq = aX
		gr = aY
		goto aw
	}
	gt = aW
	P = aY
d2:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(gt))) = gu
	if P == 254 {
		cR = gu
		goto z
	}
	cP = 254 - P
	oR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cP == oR {
		goto d3
	}
	gw = 1
	gx = int32(uint32(255-P) >> (uint(gw) % 32))
	if cP&gw == 0 {
		cR = gx
		goto z
	}
	cQ = f5 + gx<<2
	gy = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if gy == 0 {
		goto d4
	}
	oS = *(*int32)(unsafe.Add(a, uint32(gy)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(oT)+8)) = g
ax:
	gB = P + f6
	tz = *(*int64)(unsafe.Add(a, uint32(l4)))
	lC = tz - 254
	*(*int64)(unsafe.Add(a, uint32(l4))) = lC
	if 0 < lC {
		goto ay
	}
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+43)))
	if oY&1 != 0 {
		goto ay
	}
	cS = 0
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if gC == 1 {
		a0 = cS
		goto A
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if gD == 0 {
		goto az
	}
	oZ = 0
	o0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gD)))))
	if o0 == oZ {
		goto az
	}
	o1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+40)) = uint8(o1)
az:
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	if o2 != 0 {
		a0 = cS
		goto A
	}
	if gC == 0 {
		goto d5
	}
d6:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 1000
ay:
	gF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gF != 0 {
		aT = gF
		f6 = gB
		goto dP
	}
	a0 = 1
A:
	o7 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f3)+2292)), base.Ui32(gB)))
	d = a0
	goto a
bu:
	fN = *(*int32)(unsafe.Add(a, uint32(l0)))
	fO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fO == 0 {
		goto d7
	}
	fP = l2 + 4
	aP = fO
	fQ = n
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if aP == q {
		goto d9
	}
	op = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = op
ea:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = fR
	m.StepsLeft = b - 1
	aQ = Fn3737(m, q, l0)
	a = m.M
	b = m.StepsLeft
	if aQ == 36 {
		cG = fR
		goto B
	}
	cE = 36 - aQ
	oq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cE == oq {
		goto eb
	}
	fT = 1
	fU = int32(uint32(37-aQ) >> (uint(fT) % 32))
	if cE&fT == 0 {
		cG = fU
		goto B
	}
	cF = fP + fU<<2
	fV = *(*int32)(unsafe.Add(a, uint32(cF)))
	if fV == 0 {
		goto ec
	}
	or = *(*int32)(unsafe.Add(a, uint32(fV)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = or
	os = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(os)+8)) = q
aA:
	fY = aQ + fQ
	tu = *(*int64)(unsafe.Add(a, uint32(l4)))
	lx = tu - 36
	*(*int64)(unsafe.Add(a, uint32(l4))) = lx
	if 0 < lx {
		goto aB
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+43)))
	if ox&1 != 0 {
		goto aB
	}
	cH = 0
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if fZ == 1 {
		aS = cH
		goto C
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f0 == 0 {
		goto aC
	}
	oy = 0
	oz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f0)))))
	if oz == oy {
		goto aC
	}
	oA = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+40)) = uint8(oA)
aC:
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	if oB != 0 {
		aS = cH
		goto C
	}
	if fZ == 0 {
		goto ed
	}
ee:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 1000
aB:
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f2 != 0 {
		aP = f2
		fQ = fY
		goto d8
	}
	aS = 1
C:
	oG = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(fN)+2292)), base.Ui32(fY)))
	d = aS
	goto a
bv:
	fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	fe = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fe == 0 {
		goto ef
	}
	ff = l2 + 4
	aG = fe
	fg = n
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if aG == f {
		goto eh
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = n0
ei:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+uint32(_consts[17]))))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+uint32(_consts[18]))))
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	if fi == cq&65535 {
		goto ej
	}
	fl = fi
	fm = cq
ek:
	fn = 0
	aH = fl
	J = f
	cr = fn
	aI = fm
	aJ = 32
	cs = fn
el:
	x++
	if x&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = aH & 65535
	aK = f + fo
	n2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK&-1048576|int32(uint32(aK)>>6)&16380-192)))))
	if int32(uint32(n2)>>(uint(int32(uint32(aH)>>3))%32))&1 != 0 {
		goto em
	}
	ls = 5425512962855750475
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = ls
	*(*int64)(unsafe.Add(a, uint32(aK))) = ls
	cu = J
	cv = cr
	cw = aJ
	cx = cs + 1
en:
	fr = aH + cp
	fs = 65535
	ft = fr & fs
	if base.B2i32(4095 < uint32(ft))|base.B2i32(ft != aI&fs) == 0 {
		goto eo
	}
	cy = fr
	fv = aI
ep:
	if cy&65535 != 4096 {
		aH = cy
		J = cu
		cr = cv
		aI = fv
		aJ = cw
		cs = cx
		goto el
	}
	aL = cu
	y = cv
	cz = cw
	fx = cx
eq:
	fy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if fy&1 != 0 {
		goto er
	}
	fz = fy
es:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fz & -2
	if cz&65535 != 4096 {
		goto et
	}
	fB = aL
eu:
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	if y == 254 {
		cC = 0
		goto D
	}
	cA = 254 - y
	n7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cA == n7 {
		goto ev
	}
	fD = 1
	fE = int32(uint32(255-y) >> (uint(fD) % 32))
	if cA&fD == 0 {
		cC = fE
		goto D
	}
	cB = ff + fE<<2
	fF = *(*int32)(unsafe.Add(a, uint32(cB)))
	if fF == 0 {
		goto ew
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(fF)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n8
	n9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(n9)+8)) = f
aD:
	fI = y + fg
	tp = *(*int64)(unsafe.Add(a, uint32(l4)))
	lt = tp - 254
	*(*int64)(unsafe.Add(a, uint32(l4))) = lt
	if 0 < lt {
		goto aE
	}
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+43)))
	if oe&1 != 0 {
		goto aE
	}
	cD = 0
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if fJ == 1 {
		aO = cD
		goto E
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if fK == 0 {
		goto aF
	}
	of = 0
	og = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fK)))))
	if og == of {
		goto aF
	}
	oh = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+40)) = uint8(oh)
aF:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	if oi != 0 {
		aO = cD
		goto E
	}
	if fJ == 0 {
		goto ex
	}
ey:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 1000
aE:
	fM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fM != 0 {
		aG = fM
		fg = fI
		goto eg
	}
	aO = 1
E:
	on = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(fd)+2292)), base.Ui32(fI)))
	d = aO
	goto a
bw:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	eG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eG == 0 {
		goto ez
	}
	eH = l2 + 4
	ax = eG
	eI = n
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if ax == e {
		goto eB
	}
	nC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = nC
eC:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+uint32(_consts[17]))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+uint32(_consts[18]))))
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if eK == cg&65535 {
		goto eD
	}
	eN = eK
	eO = cg
eE:
	ay = eN
	G = e
	ch = 0
	az = eO
	aA = 32
eF:
	x++
	if x&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = ay & 65535
	z = e + eP
	nE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z&-1048576|int32(uint32(z)>>6)&16380-192)))))
	if int32(uint32(nE)>>(uint(int32(uint32(ay)>>3))%32))&1 != 0 {
		goto eG
	}
	b5 = 5425512962855750475
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = b5
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = b5
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = b5
	*(*int64)(unsafe.Add(a, uint32(z))) = b5
	aB = G
	aC = ch
	aD = aA
eH:
	eS = ay + cf
	eT = 65535
	eU = eS & eT
	if base.B2i32(4095 < uint32(eU))|base.B2i32(eU != az&eT) == 0 {
		goto eI
	}
	cj = eS
	eW = az
eJ:
	if cj&65535 != 4096 {
		ay = cj
		G = aB
		ch = aC
		az = eW
		aA = aD
		goto eF
	}
	nG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = nG & -2
	if aD&65535 != 4096 {
		ck = aB
		eX = aC
		eY = aD
		goto aG
	}
	e0 = aB
	H = aC
eK:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1
	if H == 127 {
		cn = e1
		goto F
	}
	cl = 127 - H
	nI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cl == nI {
		goto eL
	}
	e3 = 1
	e4 = int32(uint32(128-H) >> (uint(e3) % 32))
	if cl&e3 == 0 {
		cn = e4
		goto F
	}
	cm = eH + e4<<2
	e5 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if e5 == 0 {
		goto eM
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(nK)+8)) = e
aH:
	e8 = H + eI
	tk = *(*int64)(unsafe.Add(a, uint32(l4)))
	lo = tk - 127
	*(*int64)(unsafe.Add(a, uint32(l4))) = lo
	if 0 < lo {
		goto aI
	}
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+43)))
	if nP&1 != 0 {
		goto aI
	}
	co = 0
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if e9 == 1 {
		aF = co
		goto G
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if fa == 0 {
		goto aJ
	}
	nQ = 0
	nR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fa)))))
	if nR == nQ {
		goto aJ
	}
	nS = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+40)) = uint8(nS)
aJ:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	if nT != 0 {
		aF = co
		goto G
	}
	if e9 == 0 {
		goto eN
	}
eO:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 1000
aI:
	fc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fc != 0 {
		ax = fc
		eI = e8
		goto eA
	}
	aF = 1
G:
	nY = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(eF)+2292)), base.Ui32(e8)))
	d = aF
	goto a
bx:
	ni = *(*int32)(unsafe.Add(a, uint32(l0)))
	er = *(*int32)(unsafe.Add(a, uint32(l1)))
	if er == 0 {
		goto eP
	}
	es = l2 + 4
	au = er
	et = n
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if au == p {
		goto eR
	}
	nj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = nj
eS:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = eu
	m.StepsLeft = b - 1
	av = Fn3736(m, p, l0)
	a = m.M
	b = m.StepsLeft
	if av == 254 {
		cd = eu
		goto H
	}
	cb = 254 - av
	nk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cb == nk {
		goto eT
	}
	ew = 1
	ex = int32(uint32(255-av) >> (uint(ew) % 32))
	if cb&ew == 0 {
		cd = ex
		goto H
	}
	cc = es + ex<<2
	ey = *(*int32)(unsafe.Add(a, uint32(cc)))
	if ey == 0 {
		goto eU
	}
	nl = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(nm)+8)) = p
aK:
	D = av + et
	tf = *(*int64)(unsafe.Add(a, uint32(l4)))
	lk = tf - 254
	*(*int64)(unsafe.Add(a, uint32(l4))) = lk
	if 0 < lk {
		goto aL
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+43)))
	if nr&1 != 0 {
		goto aL
	}
	ce = 0
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if eB == 1 {
		E = ce
		F = D
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if eC == 0 {
		goto aM
	}
	ns = 0
	nt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eC)))))
	if nt == ns {
		goto aM
	}
	nu = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+40)) = uint8(nu)
aM:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	if nv != 0 {
		E = ce
		F = D
		goto c
	}
	if eB == 0 {
		goto eV
	}
eW:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 1000
aL:
	eE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eE != 0 {
		au = eE
		et = D
		goto eQ
	}
	E = 1
	F = D
c:
	nA = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ni)+2292)), base.Ui32(F)))
	d = E
	goto a
bh:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)))
	ec = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ec == 0 {
		goto eX
	}
	ed = l2 + 4
	aq = ec
	ee = n
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if aq == o {
		goto eZ
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = m0
e0:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ef
	m.StepsLeft = b - 1
	ar = Fn3735(m, o, l0)
	a = m.M
	b = m.StepsLeft
	if ar == 72 {
		b9 = ef
		goto I
	}
	b7 = 72 - ar
	m1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b7 == m1 {
		goto e1
	}
	eh = 1
	ei = int32(uint32(73-ar) >> (uint(eh) % 32))
	if b7&eh == 0 {
		b9 = ei
		goto I
	}
	b8 = ed + ei<<2
	ej = *(*int32)(unsafe.Add(a, uint32(b8)))
	if ej == 0 {
		goto e2
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(m3)+8)) = o
aN:
	em = ar + ee
	ta = *(*int64)(unsafe.Add(a, uint32(l4)))
	lg = ta - 72
	*(*int64)(unsafe.Add(a, uint32(l4))) = lg
	if 0 < lg {
		goto aO
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+43)))
	if m8&1 != 0 {
		goto aO
	}
	ca = 0
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if en == 1 {
		at = ca
		goto J
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if eo == 0 {
		goto aP
	}
	m9 = 0
	na = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eo)))))
	if na == m9 {
		goto aP
	}
	nb = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+40)) = uint8(nb)
aP:
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	if nc != 0 {
		at = ca
		goto J
	}
	if en == 0 {
		goto e3
	}
e4:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 1000
aO:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eq != 0 {
		aq = eq
		ee = em
		goto eY
	}
	at = 1
J:
	nh = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(eb)+2292)), base.Ui32(em)))
	d = at
	goto a
bg:
	m.StepsLeft = b - 1
	mY = Fn3773(m, l0, l1, l2, 27, l4)
	a = m.M
	b = m.StepsLeft
	d = mY
	goto a
bf:
	m.StepsLeft = b - 1
	mX = Fn3773(m, l0, l1, l2, 26, l4)
	a = m.M
	b = m.StepsLeft
	d = mX
	goto a
be:
	m.StepsLeft = b - 1
	mW = Fn3772(m, l0, l1, l2, 25, l4)
	a = m.M
	b = m.StepsLeft
	d = mW
	goto a
bd:
	m.StepsLeft = b - 1
	mV = Fn3773(m, l0, l1, l2, 24, l4)
	a = m.M
	b = m.StepsLeft
	d = mV
	goto a
bc:
	m.StepsLeft = b - 1
	mU = Fn3773(m, l0, l1, l2, 23, l4)
	a = m.M
	b = m.StepsLeft
	d = mU
	goto a
bb:
	m.StepsLeft = b - 1
	mT = Fn3773(m, l0, l1, l2, 22, l4)
	a = m.M
	b = m.StepsLeft
	d = mT
	goto a
ba:
	m.StepsLeft = b - 1
	mS = Fn3772(m, l0, l1, l2, 21, l4)
	a = m.M
	b = m.StepsLeft
	d = mS
	goto a
a9:
	m.StepsLeft = b - 1
	mR = Fn3773(m, l0, l1, l2, 20, l4)
	a = m.M
	b = m.StepsLeft
	d = mR
	goto a
a8:
	m.StepsLeft = b - 1
	mQ = Fn3773(m, l0, l1, l2, 19, l4)
	a = m.M
	b = m.StepsLeft
	d = mQ
	goto a
a7:
	m.StepsLeft = b - 1
	mP = Fn3773(m, l0, l1, l2, 18, l4)
	a = m.M
	b = m.StepsLeft
	d = mP
	goto a
a6:
	m.StepsLeft = b - 1
	mO = Fn3772(m, l0, l1, l2, 17, l4)
	a = m.M
	b = m.StepsLeft
	d = mO
	goto a
a5:
	m.StepsLeft = b - 1
	mN = Fn3773(m, l0, l1, l2, 16, l4)
	a = m.M
	b = m.StepsLeft
	d = mN
	goto a
a4:
	m.StepsLeft = b - 1
	mM = Fn3773(m, l0, l1, l2, 15, l4)
	a = m.M
	b = m.StepsLeft
	d = mM
	goto a
a3:
	m.StepsLeft = b - 1
	mL = Fn3773(m, l0, l1, l2, 14, l4)
	a = m.M
	b = m.StepsLeft
	d = mL
	goto a
a2:
	m.StepsLeft = b - 1
	mK = Fn3772(m, l0, l1, l2, 13, l4)
	a = m.M
	b = m.StepsLeft
	d = mK
	goto a
a1:
	m.StepsLeft = b - 1
	mJ = Fn3773(m, l0, l1, l2, 12, l4)
	a = m.M
	b = m.StepsLeft
	d = mJ
	goto a
a0:
	m.StepsLeft = b - 1
	mI = Fn3773(m, l0, l1, l2, 11, l4)
	a = m.M
	b = m.StepsLeft
	d = mI
	goto a
aZ:
	m.StepsLeft = b - 1
	mH = Fn3773(m, l0, l1, l2, 10, l4)
	a = m.M
	b = m.StepsLeft
	d = mH
	goto a
aY:
	m.StepsLeft = b - 1
	mG = Fn3772(m, l0, l1, l2, 9, l4)
	a = m.M
	b = m.StepsLeft
	d = mG
	goto a
aX:
	m.StepsLeft = b - 1
	mF = Fn3773(m, l0, l1, l2, 8, l4)
	a = m.M
	b = m.StepsLeft
	d = mF
	goto a
aW:
	m.StepsLeft = b - 1
	mE = Fn3773(m, l0, l1, l2, 7, l4)
	a = m.M
	b = m.StepsLeft
	d = mE
	goto a
aV:
	m.StepsLeft = b - 1
	mD = Fn3773(m, l0, l1, l2, 6, l4)
	a = m.M
	b = m.StepsLeft
	d = mD
	goto a
aU:
	m.StepsLeft = b - 1
	mC = Fn3772(m, l0, l1, l2, 5, l4)
	a = m.M
	b = m.StepsLeft
	d = mC
	goto a
aT:
	m.StepsLeft = b - 1
	mB = Fn3773(m, l0, l1, l2, 4, l4)
	a = m.M
	b = m.StepsLeft
	d = mB
	goto a
aS:
	m.StepsLeft = b - 1
	mA = Fn3773(m, l0, l1, l2, 3, l4)
	a = m.M
	b = m.StepsLeft
	d = mA
	goto a
aR:
	m.StepsLeft = b - 1
	mz = Fn3772(m, l0, l1, l2, 2, l4)
	a = m.M
	b = m.StepsLeft
	d = mz
	goto a
aQ:
	m.StepsLeft = b - 1
	my = Fn3772(m, l0, l1, l2, 1, l4)
	a = m.M
	b = m.StepsLeft
	d = my
	goto a
eX:
	mZ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(eb)+2292)), base.Ui32(int32(0))))
	d = 1
	goto a
eZ:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto e0
I:
	B = ed + b9<<2
	ek = *(*int32)(unsafe.Add(a, uint32(B)))
	if ek == 0 {
		goto e5
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(m5)+8)) = o
	m6 = *(*int32)(unsafe.Add(a, uint32(B)))
	el = m6
e6:
	m7 = *(*int32)(unsafe.Add(a, uint32(el)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = m7
	goto aN
e1:
	eg = 1
	b9 = int32(uint32(b7)>>(uint(eg)%32)) + eg
	goto I
e2:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b8))) = o
	goto aN
e5:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(B))) = o
	el = o
	goto e6
e3:
	nd = m.G0
	as = nd - 16
	m.G0 = as
	ne = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	ep = Fn918(m, ne, 1, as+8)
	a = m.M
	b = m.StepsLeft
	if ep != 0 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	lh = *(*int64)(unsafe.Add(a, uint32(as)+8))
	li = 1000000000
	lj = base.I64_div_u_s(lh, li)
	*(*int64)(unsafe.Add(a, uint32(c))) = lj
	tb = lh - lj*li
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(tb)
e8:
	m.G0 = as + 16
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if ng != 0 {
		goto b
	}
	tc = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	td = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	te = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(tc) <= uint64(td+te*1000000000) {
		at = ca
		goto J
	}
	goto e4
e7:
	nf = m.G1
	*(*int32)(unsafe.Add(a, uint32(nf+40))) = ep
	goto e8
eP:
	E = 1
	F = n
	goto c
eR:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto eS
H:
	C = es + cd<<2
	ez = *(*int32)(unsafe.Add(a, uint32(C)))
	if ez == 0 {
		goto e9
	}
	nn = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = nn
	no = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(no)+8)) = p
	np = *(*int32)(unsafe.Add(a, uint32(C)))
	eA = np
fa:
	nq = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = nq
	goto aK
eT:
	ev = 1
	cd = int32(uint32(cb)>>(uint(ev)%32)) + ev
	goto H
eU:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(cc))) = p
	goto aK
e9:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(C))) = p
	eA = p
	goto fa
eV:
	nw = m.G0
	aw = nw - 16
	m.G0 = aw
	nx = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	eD = Fn918(m, nx, 1, aw+8)
	a = m.M
	b = m.StepsLeft
	if eD != 0 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ll = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	lm = 1000000000
	ln = base.I64_div_u_s(ll, lm)
	*(*int64)(unsafe.Add(a, uint32(c))) = ln
	tg = ll - ln*lm
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(tg)
fc:
	m.G0 = aw + 16
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if nz != 0 {
		goto b
	}
	th = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	ti = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	tj = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(th) <= uint64(ti+tj*1000000000) {
		E = ce
		F = D
		goto c
	}
	goto eW
fb:
	ny = m.G1
	*(*int32)(unsafe.Add(a, uint32(ny+40))) = eD
	goto fc
ez:
	nB = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(eF)+2292)), base.Ui32(int32(0))))
	d = 1
	goto a
eB:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto eC
aG:
	eZ = 4064
	*(*uint16)(unsafe.Add(a, uint32(ck)+2)) = uint16(eZ)
	*(*uint16)(unsafe.Add(a, uint32(ck))) = uint16(eY)
	e0 = e + eZ
	H = eX
	goto eK
fd:
	nH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = nH & -2
	ck = e
	eX = 0
	eY = 32
	goto aG
eD:
	eL = int32(uint32(cg) >> 16)
	eM = cf + eL
	if eM&65535 == 4096 {
		goto fd
	}
	nD = *(*int32)(unsafe.Add(a, uint32(eL+e)))
	eN = eM
	eO = nD
	goto eE
eG:
	ci = eP & 4095
	if ci != aA&65535 {
		goto fe
	}
	eR = G
ff:
	aB = eR
	aC = ch + 1
	aD = ci + 32
	goto eH
fe:
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(aA)
	eQ = ci - 32
	*(*uint16)(unsafe.Add(a, uint32(G)+2)) = uint16(eQ)
	eR = eQ&65535 + e
	goto ff
eI:
	eV = int32(uint32(az) >> 16)
	nF = *(*int32)(unsafe.Add(a, uint32(e+eV)))
	cj = cf + eV
	eW = nF
	goto eJ
F:
	I = eH + cn<<2
	e6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if e6 == 0 {
		goto fg
	}
	nL = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(nM)+8)) = e
	nN = *(*int32)(unsafe.Add(a, uint32(I)))
	e7 = nN
fh:
	nO = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = nO
	goto aH
eL:
	e2 = 1
	cn = int32(uint32(cl)>>(uint(e2)%32)) + e2
	goto F
eM:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(cm))) = e
	goto aH
fg:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	e7 = e
	goto fh
eN:
	nU = m.G0
	aE = nU - 16
	m.G0 = aE
	nV = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	fb = Fn918(m, nV, 1, aE+8)
	a = m.M
	b = m.StepsLeft
	if fb != 0 {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	lp = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	lq = 1000000000
	lr = base.I64_div_u_s(lp, lq)
	*(*int64)(unsafe.Add(a, uint32(c))) = lr
	tl = lp - lr*lq
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(tl)
fj:
	m.G0 = aE + 16
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if nX != 0 {
		goto b
	}
	tm = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	tn = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	to = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(tm) <= uint64(tn+to*1000000000) {
		aF = co
		goto G
	}
	goto eO
fi:
	nW = m.G1
	*(*int32)(unsafe.Add(a, uint32(nW+40))) = fb
	goto fj
ef:
	nZ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(fd)+2292)), base.Ui32(int32(0))))
	d = 1
	goto a
eh:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto ei
fk:
	fw = 0
	aL = f
	y = fw
	cz = 32
	fx = fw
	goto eq
ej:
	fj = int32(uint32(cq) >> 16)
	fk = cp + fj
	if fk&65535 == 4096 {
		goto fk
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(fj+f)))
	fl = fk
	fm = n1
	goto ek
em:
	ct = fo & 4095
	if ct != aJ&65535 {
		goto fl
	}
	fq = J
fm:
	cu = fq
	cv = cr + 1
	cw = ct + 16
	cx = cs
	goto en
fl:
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(aJ)
	fp = ct - 16
	*(*uint16)(unsafe.Add(a, uint32(J)+2)) = uint16(fp)
	fq = fp&65535 + f
	goto fm
eo:
	fu = int32(uint32(aI) >> 16)
	n3 = *(*int32)(unsafe.Add(a, uint32(f+fu)))
	cy = cp + fu
	fv = n3
	goto ep
er:
	aM = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+32))
	n4 = *(*int32)(unsafe.Add(a, uint32(aM)+1648))
	*(*int32)(unsafe.Add(a, uint32(aM)+1648)) = n4 + (y + fx)
	n5 = *(*int32)(unsafe.Add(a, uint32(aM)+1652))
	*(*int32)(unsafe.Add(a, uint32(aM)+1652)) = n5 + y
	n6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fz = n6
	goto es
et:
	fA = 4080
	*(*uint16)(unsafe.Add(a, uint32(aL)+2)) = uint16(fA)
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(cz)
	fB = f | fA
	goto eu
D:
	K = ff + cC<<2
	fG = *(*int32)(unsafe.Add(a, uint32(K)))
	if fG == 0 {
		goto fn
	}
	oa = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(ob)+8)) = f
	oc = *(*int32)(unsafe.Add(a, uint32(K)))
	fH = oc
fo:
	od = *(*int32)(unsafe.Add(a, uint32(fH)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = od
	goto aD
ev:
	fC = 1
	cC = int32(uint32(cA)>>(uint(fC)%32)) + fC
	goto D
ew:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(cB))) = f
	goto aD
fn:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(K))) = f
	fH = f
	goto fo
ex:
	oj = m.G0
	aN = oj - 16
	m.G0 = aN
	ok = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	fL = Fn918(m, ok, 1, aN+8)
	a = m.M
	b = m.StepsLeft
	if fL != 0 {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	lu = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	lv = 1000000000
	lw = base.I64_div_u_s(lu, lv)
	*(*int64)(unsafe.Add(a, uint32(c))) = lw
	tq = lu - lw*lv
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(tq)
fq:
	m.G0 = aN + 16
	om = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if om != 0 {
		goto b
	}
	tr = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	ts = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	tt = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(tr) <= uint64(ts+tt*1000000000) {
		aO = cD
		goto E
	}
	goto ey
fp:
	ol = m.G1
	*(*int32)(unsafe.Add(a, uint32(ol+40))) = fL
	goto fq
d7:
	oo = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(fN)+2292)), base.Ui32(int32(0))))
	d = 1
	goto a
d9:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto ea
B:
	L = fP + cG<<2
	fW = *(*int32)(unsafe.Add(a, uint32(L)))
	if fW == 0 {
		goto fr
	}
	ot = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ot
	ou = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(ou)+8)) = q
	ov = *(*int32)(unsafe.Add(a, uint32(L)))
	fX = ov
fs:
	ow = *(*int32)(unsafe.Add(a, uint32(fX)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = ow
	goto aA
eb:
	fS = 1
	cG = int32(uint32(cE)>>(uint(fS)%32)) + fS
	goto B
ec:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(cF))) = q
	goto aA
fr:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(L))) = q
	fX = q
	goto fs
ed:
	oC = m.G0
	aR = oC - 16
	m.G0 = aR
	oD = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	f1 = Fn918(m, oD, 1, aR+8)
	a = m.M
	b = m.StepsLeft
	if f1 != 0 {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ly = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	lz = 1000000000
	lA = base.I64_div_u_s(ly, lz)
	*(*int64)(unsafe.Add(a, uint32(c))) = lA
	tv = ly - lA*lz
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(tv)
fu:
	m.G0 = aR + 16
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if oF != 0 {
		goto b
	}
	tw = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	tx = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	ty = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(tw) <= uint64(tx+ty*1000000000) {
		aS = cH
		goto C
	}
	goto ee
ft:
	oE = m.G1
	*(*int32)(unsafe.Add(a, uint32(oE+40))) = f1
	goto fu
dO:
	oH = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f3)+2292)), base.Ui32(int32(0))))
	d = 1
	goto a
dQ:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto dR
aw:
	gs = 4080
	*(*uint16)(unsafe.Add(a, uint32(cO)+2)) = uint16(gs)
	*(*uint16)(unsafe.Add(a, uint32(cO))) = uint16(gq)
	gt = g | gs
	P = gr
	goto d2
fv:
	oQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = oQ & -2
	cO = g
	gq = 32
	gr = 0
	goto aw
dS:
	f9 = int32(uint32(cJ) >> 16)
	ga = cI + f9
	if ga&65535 == 4096 {
		goto fv
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(f9+g)))
	gb = ga
	gc = oJ
	goto dT
fw:
	lB = 5425512962855750475
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = lB
	*(*int64)(unsafe.Add(a, uint32(O))) = lB
	aW = N
	aX = aV
	aY = cL
	goto dZ
dV:
	gg = 1
	gh = gf&131071 + gg
	oM = 0
	oN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ge+int32(uint32(gh)>>3)&32764-256)))))
	if int32(uint32(oN)>>(uint(gh)%32))&gg == oM {
		goto fw
	}
	goto dW
dX:
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(aV)
	gi = cM - 16
	*(*uint16)(unsafe.Add(a, uint32(N)+2)) = uint16(gi)
	gj = gi&65535 + g
	goto dY
d0:
	gn = int32(uint32(aU) >> 16)
	oO = *(*int32)(unsafe.Add(a, uint32(g+gn)))
	cN = cI + gn
	gp = oO
	goto d1
z:
	Q = f5 + cR<<2
	gz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if gz == 0 {
		goto fx
	}
	oU = *(*int32)(unsafe.Add(a, uint32(gz)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = oU
	oV = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(oV)+8)) = g
	oW = *(*int32)(unsafe.Add(a, uint32(Q)))
	gA = oW
fy:
	oX = *(*int32)(unsafe.Add(a, uint32(gA)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = oX
	goto ax
d3:
	gv = 1
	cR = int32(uint32(cP)>>(uint(gv)%32)) + gv
	goto z
d4:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(cQ))) = g
	goto ax
fx:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(Q))) = g
	gA = g
	goto fy
d5:
	o3 = m.G0
	aZ = o3 - 16
	m.G0 = aZ
	o4 = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	gE = Fn918(m, o4, 1, aZ+8)
	a = m.M
	b = m.StepsLeft
	if gE != 0 {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	lD = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	lE = 1000000000
	lF = base.I64_div_u_s(lD, lE)
	*(*int64)(unsafe.Add(a, uint32(c))) = lF
	tA = lD - lF*lE
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(tA)
fA:
	m.G0 = aZ + 16
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if o6 != 0 {
		goto b
	}
	tB = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	tC = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	tD = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(tB) <= uint64(tC+tD*1000000000) {
		a0 = cS
		goto A
	}
	goto d6
fz:
	o5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(o5+40))) = gE
	goto fA
dG:
	o8 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(gG)+2292)), base.Ui32(int32(0))))
	d = 1
	goto a
dI:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto dJ
x:
	R = gI + cV<<2
	gP = *(*int32)(unsafe.Add(a, uint32(R)))
	if gP == 0 {
		goto fB
	}
	pd = *(*int32)(unsafe.Add(a, uint32(gP)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(pe)+8)) = r
	pf = *(*int32)(unsafe.Add(a, uint32(R)))
	gQ = pf
fC:
	pg = *(*int32)(unsafe.Add(a, uint32(gQ)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = pg
	goto at
dK:
	gL = 1
	cV = int32(uint32(cT)>>(uint(gL)%32)) + gL
	goto x
dL:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(cU))) = r
	goto at
fB:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(R))) = r
	gQ = r
	goto fC
dM:
	pm = m.G0
	a3 = pm - 16
	m.G0 = a3
	pn = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	gU = Fn918(m, pn, 1, a3+8)
	a = m.M
	b = m.StepsLeft
	if gU != 0 {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	lH = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	lI = 1000000000
	lJ = base.I64_div_u_s(lH, lI)
	*(*int64)(unsafe.Add(a, uint32(c))) = lJ
	tF = lH - lJ*lI
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(tF)
fE:
	m.G0 = a3 + 16
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if pp != 0 {
		goto b
	}
	tG = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	tH = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	tI = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(tG) <= uint64(tH+tI*1000000000) {
		a4 = cW
		goto y
	}
	goto dN
fD:
	po = m.G1
	*(*int32)(unsafe.Add(a, uint32(po+40))) = gU
	goto fE
dn:
	pr = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(gW)+2292)), base.Ui32(int32(0))))
	d = 1
	goto a
dp:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto dq
ap:
	hk = 4080
	*(*uint16)(unsafe.Add(a, uint32(c3)+2)) = uint16(hk)
	*(*uint16)(unsafe.Add(a, uint32(c3))) = uint16(hi)
	hl = h | hk
	U = hj
	goto dB
fF:
	pA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = pA & -2
	c3 = h
	hi = 32
	hj = 0
	goto ap
dr:
	g2 = int32(uint32(cY) >> 16)
	g3 = cX + g2
	if g3&65535 == 4096 {
		goto fF
	}
	pt = *(*int32)(unsafe.Add(a, uint32(g2+h)))
	g4 = g3
	g5 = pt
	goto ds
fG:
	lK = 5425512962855750475
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = lK
	*(*int64)(unsafe.Add(a, uint32(T))) = lK
	a8 = S
	a9 = a7
	ba = c0
	goto dy
du:
	g9 = 1
	ha = g8&131071 + g9
	pw = 0
	px = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g7+int32(uint32(ha)>>3)&32764-256)))))
	if int32(uint32(px)>>(uint(ha)%32))&g9 == pw {
		goto fG
	}
	goto dv
dw:
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(a7)
	hb = c1 - 16
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(hb)
	hc = hb&65535 + h
	goto dx
dz:
	hg = int32(uint32(a6) >> 16)
	py = *(*int32)(unsafe.Add(a, uint32(h+hg)))
	c2 = cX + hg
	hh = py
	goto dA
v:
	V = gY + c6<<2
	hr = *(*int32)(unsafe.Add(a, uint32(V)))
	if hr == 0 {
		goto fH
	}
	pE = *(*int32)(unsafe.Add(a, uint32(hr)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = pE
	pF = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(pF)+8)) = h
	pG = *(*int32)(unsafe.Add(a, uint32(V)))
	hs = pG
fI:
	pH = *(*int32)(unsafe.Add(a, uint32(hs)+8))
	*(*int32)(unsafe.Add(a, uint32(V))) = pH
	goto aq
dC:
	hn = 1
	c6 = int32(uint32(c4)>>(uint(hn)%32)) + hn
	goto v
dD:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c5))) = h
	goto aq
fH:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(V))) = h
	hs = h
	goto fI
dE:
	pN = m.G0
	bb = pN - 16
	m.G0 = bb
	pO = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	hw = Fn918(m, pO, 1, bb+8)
	a = m.M
	b = m.StepsLeft
	if hw != 0 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	lM = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	lN = 1000000000
	lO = base.I64_div_u_s(lM, lN)
	*(*int64)(unsafe.Add(a, uint32(c))) = lO
	tK = lM - lO*lN
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(tK)
fK:
	m.G0 = bb + 16
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if pQ != 0 {
		goto b
	}
	tL = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	tM = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	tN = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(tL) <= uint64(tM+tN*1000000000) {
		bc = c7
		goto w
	}
	goto dF
fJ:
	pP = m.G1
	*(*int32)(unsafe.Add(a, uint32(pP+40))) = hw
	goto fK
df:
	pS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(hy)+2292)), base.Ui32(int32(0))))
	d = 1
	goto a
dh:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto di
t:
	W = hA + da<<2
	hH = *(*int32)(unsafe.Add(a, uint32(W)))
	if hH == 0 {
		goto fL
	}
	pX = *(*int32)(unsafe.Add(a, uint32(hH)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = pX
	pY = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(pY)+8)) = s
	pZ = *(*int32)(unsafe.Add(a, uint32(W)))
	hI = pZ
fM:
	p0 = *(*int32)(unsafe.Add(a, uint32(hI)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = p0
	goto am
dj:
	hD = 1
	da = int32(uint32(c8)>>(uint(hD)%32)) + hD
	goto t
dk:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c9))) = s
	goto am
fL:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	hI = s
	goto fM
dl:
	p6 = m.G0
	bf = p6 - 16
	m.G0 = bf
	p7 = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	hM = Fn918(m, p7, 1, bf+8)
	a = m.M
	b = m.StepsLeft
	if hM != 0 {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	lQ = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	lR = 1000000000
	lS = base.I64_div_u_s(lQ, lR)
	*(*int64)(unsafe.Add(a, uint32(c))) = lS
	tP = lQ - lS*lR
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(tP)
fO:
	m.G0 = bf + 16
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if p9 != 0 {
		goto b
	}
	tQ = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	tR = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	tS = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(tQ) <= uint64(tR+tS*1000000000) {
		bg = db
		goto u
	}
	goto dm
fN:
	p8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(p8+40))) = hM
	goto fO
cZ:
	qb = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(hO)+2292)), base.Ui32(int32(0))))
	d = 1
	goto a
c1:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto c2
ai:
	h8 = 4064
	*(*uint16)(unsafe.Add(a, uint32(dh)+2)) = uint16(h8)
	*(*uint16)(unsafe.Add(a, uint32(dh))) = uint16(h7)
	h9 = i + h8
	Y = h6
	goto da
fP:
	qh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = qh & -2
	dh = i
	h6 = 0
	h7 = 32
	goto ai
c3:
	hU = int32(uint32(dd) >> 16)
	hV = dc + hU
	if hV&65535 == 4096 {
		goto fP
	}
	qd = *(*int32)(unsafe.Add(a, uint32(hU+i)))
	hW = hV
	hX = qd
	goto c4
c6:
	df = hY & 4095
	if df != bk&65535 {
		goto fQ
	}
	h0 = X
fR:
	bl = h0
	bm = de + 1
	bn = df + 32
	goto c7
fQ:
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(bk)
	hZ = df - 32
	*(*uint16)(unsafe.Add(a, uint32(X)+2)) = uint16(hZ)
	h0 = hZ&65535 + i
	goto fR
c8:
	h4 = int32(uint32(bj) >> 16)
	qf = *(*int32)(unsafe.Add(a, uint32(i+h4)))
	dg = dc + h4
	h5 = qf
	goto c9
r:
	Z = hQ + dk<<2
	ig = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ig == 0 {
		goto fS
	}
	ql = *(*int32)(unsafe.Add(a, uint32(ig)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ql
	qm = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(qm)+8)) = i
	qn = *(*int32)(unsafe.Add(a, uint32(Z)))
	ih = qn
fT:
	qo = *(*int32)(unsafe.Add(a, uint32(ih)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = qo
	goto aj
db:
	ib = 1
	dk = int32(uint32(di)>>(uint(ib)%32)) + ib
	goto r
dc:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(dj))) = i
	goto aj
fS:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(Z))) = i
	ih = i
	goto fT
dd:
	qu = m.G0
	bo = qu - 16
	m.G0 = bo
	qv = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	il = Fn918(m, qv, 1, bo+8)
	a = m.M
	b = m.StepsLeft
	if il != 0 {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	lU = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	lV = 1000000000
	lW = base.I64_div_u_s(lU, lV)
	*(*int64)(unsafe.Add(a, uint32(c))) = lW
	tU = lU - lW*lV
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(tU)
fV:
	m.G0 = bo + 16
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if qx != 0 {
		goto b
	}
	tV = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	tW = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	tX = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(tV) <= uint64(tW+tX*1000000000) {
		bp = dl
		goto s
	}
	goto de
fU:
	qw = m.G1
	*(*int32)(unsafe.Add(a, uint32(qw+40))) = il
	goto fV
cR:
	qz = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(in)+2292)), base.Ui32(int32(0))))
	d = 1
	goto a
cT:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto cU
p:
	aa = ip + do<<2
	iw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if iw == 0 {
		goto fW
	}
	qE = *(*int32)(unsafe.Add(a, uint32(iw)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = qE
	qF = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(qF)+8)) = t
	qG = *(*int32)(unsafe.Add(a, uint32(aa)))
	ix = qG
fX:
	qH = *(*int32)(unsafe.Add(a, uint32(ix)+8))
	*(*int32)(unsafe.Add(a, uint32(aa))) = qH
	goto af
cV:
	is = 1
	do = int32(uint32(dm)>>(uint(is)%32)) + is
	goto p
cW:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(dn))) = t
	goto af
fW:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(aa))) = t
	ix = t
	goto fX
cX:
	qN = m.G0
	bs = qN - 16
	m.G0 = bs
	qO = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	iB = Fn918(m, qO, 1, bs+8)
	a = m.M
	b = m.StepsLeft
	if iB != 0 {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	lY = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	lZ = 1000000000
	l5 = base.I64_div_u_s(lY, lZ)
	*(*int64)(unsafe.Add(a, uint32(c))) = l5
	tZ = lY - l5*lZ
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(tZ)
fZ:
	m.G0 = bs + 16
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if qQ != 0 {
		goto b
	}
	t0 = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	t1 = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	t2 = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(t0) <= uint64(t1+t2*1000000000) {
		bt = dp
		goto q
	}
	goto cY
fY:
	qP = m.G1
	*(*int32)(unsafe.Add(a, uint32(qP+40))) = iB
	goto fZ
cy:
	qS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(iD)+2292)), base.Ui32(int32(0))))
	d = 1
	goto a
cA:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto cB
n:
	ae = iF + dB<<2
	i9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if i9 == 0 {
		goto f0
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(i9)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q9
	ra = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ra)+8)) = j
	rb = *(*int32)(unsafe.Add(a, uint32(ae)))
	ja = rb
f1:
	rc = *(*int32)(unsafe.Add(a, uint32(ja)+8))
	*(*int32)(unsafe.Add(a, uint32(ae))) = rc
	goto ac
ab:
	i3 = 4008
	*(*uint16)(unsafe.Add(a, uint32(dy)+2)) = uint16(i3)
	*(*uint16)(unsafe.Add(a, uint32(dy))) = uint16(i1)
	i4 = j | i3
	ad = i2
	goto cM
f2:
	q5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q5 & -2
	dy = j
	i1 = 48
	i2 = bv
	goto ab
cC:
	iJ = int32(uint32(dr) >> 16)
	iK = dq + iJ
	if iK&65535 == 4096 {
		goto f2
	}
	qU = *(*int32)(unsafe.Add(a, uint32(j+iJ)))
	iL = qU
	iM = iK
	goto cD
f3:
	dw = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	if dw != 0 {
		goto f4
	}
f5:
	base.MemoryFill(m, ac, int32(75), int32(88))
	by = ab
	bz = bx
	bA = dt
	goto cJ
cF:
	iQ = 1
	iR = iP&131071 + iQ
	qX = 0
	qY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iO+int32(uint32(iR)>>3)&32764-256)))))
	if int32(uint32(qY)>>(uint(iR)%32))&iQ == qX {
		goto f3
	}
	goto cG
cH:
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(bx)
	iS = dv - 88
	*(*uint16)(unsafe.Add(a, uint32(ab)+2)) = uint16(iS)
	iT = iS&65535 + j
	goto cI
f4:
	iU = *(*int32)(unsafe.Add(a, uint32(dw)+24))
	if iU != 0 {
		goto f6
	}
f7:
	qZ = *(*int32)(unsafe.Add(a, uint32(du)))
	if qZ == 0 {
		goto f8
	}
f9:
	m.StepsLeft = b - 1
	Fn1062(m, dw)
	a = m.M
	b = m.StepsLeft
	goto f5
f6:
	m.StepsLeft = b - 1
	Fn1062(m, iU)
	a = m.M
	b = m.StepsLeft
	goto f7
f8:
	iV = *(*int32)(unsafe.Add(a, uint32(du)+32))
	q0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q0 == 5 {
		goto ga
	}
gb:
	q2 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(iV)+48)), base.Ui32(int32(40))))
	goto f9
ga:
	q1 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(iV)+56)), base.Ui32(int32(40))))
	goto gb
cK:
	iZ = int32(uint32(bw) >> 16)
	q3 = *(*int32)(unsafe.Add(a, uint32(j+iZ)))
	i0 = q3
	dx = dq + iZ
	goto cL
cN:
	i5 = 1
	dB = int32(uint32(dz)>>(uint(i5)%32)) + i5
	goto n
cO:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(dA))) = j
	goto ac
f0:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(ae))) = j
	ja = j
	goto f1
cP:
	ri = m.G0
	bB = ri - 16
	m.G0 = bB
	rj = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	je = Fn918(m, rj, 1, bB+8)
	a = m.M
	b = m.StepsLeft
	if je != 0 {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	l7 = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	l8 = 1000000000
	l9 = base.I64_div_u_s(l7, l8)
	*(*int64)(unsafe.Add(a, uint32(c))) = l9
	t4 = l7 - l9*l8
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(t4)
gd:
	m.G0 = bB + 16
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if rl != 0 {
		goto b
	}
	t5 = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	t6 = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	t7 = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(t5) <= uint64(t6+t7*1000000000) {
		bC = dC
		goto o
	}
	goto cQ
gc:
	rk = m.G1
	*(*int32)(unsafe.Add(a, uint32(rk+40))) = je
	goto gd
cq:
	rn = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(jg)+2292)), base.Ui32(int32(0))))
	d = 1
	goto a
cs:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto ct
l:
	af = ji + dF<<2
	jp = *(*int32)(unsafe.Add(a, uint32(af)))
	if jp == 0 {
		goto ge
	}
	rs = *(*int32)(unsafe.Add(a, uint32(jp)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = rs
	rt = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(rt)+8)) = u
	ru = *(*int32)(unsafe.Add(a, uint32(af)))
	jq = ru
gf:
	rv = *(*int32)(unsafe.Add(a, uint32(jq)+8))
	*(*int32)(unsafe.Add(a, uint32(af))) = rv
	goto Y
cu:
	jl = 1
	dF = int32(uint32(dD)>>(uint(jl)%32)) + jl
	goto l
cv:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(dE))) = u
	goto Y
ge:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(af))) = u
	jq = u
	goto gf
cw:
	rB = m.G0
	bF = rB - 16
	m.G0 = bF
	rC = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	ju = Fn918(m, rC, 1, bF+8)
	a = m.M
	b = m.StepsLeft
	if ju != 0 {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	mb = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	mc = 1000000000
	md = base.I64_div_u_s(mb, mc)
	*(*int64)(unsafe.Add(a, uint32(c))) = md
	t9 = mb - md*mc
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(t9)
gh:
	m.G0 = bF + 16
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if rE != 0 {
		goto b
	}
	ua = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	ub = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	uc = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(ua) <= uint64(ub+uc*1000000000) {
		bG = dG
		goto m
	}
	goto cx
gg:
	rD = m.G1
	*(*int32)(unsafe.Add(a, uint32(rD+40))) = ju
	goto gh
ci:
	rG = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(jw)+2292)), base.Ui32(int32(0))))
	d = 1
	goto a
ck:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto cl
j:
	ag = jy + dJ<<2
	jF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if jF == 0 {
		goto gi
	}
	rL = *(*int32)(unsafe.Add(a, uint32(jF)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = rL
	rM = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(rM)+8)) = v
	rN = *(*int32)(unsafe.Add(a, uint32(ag)))
	jG = rN
gj:
	rO = *(*int32)(unsafe.Add(a, uint32(jG)+8))
	*(*int32)(unsafe.Add(a, uint32(ag))) = rO
	goto V
cm:
	jB = 1
	dJ = int32(uint32(dH)>>(uint(jB)%32)) + jB
	goto j
cn:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(dI))) = v
	goto V
gi:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(ag))) = v
	jG = v
	goto gj
co:
	rU = m.G0
	bJ = rU - 16
	m.G0 = bJ
	rV = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	jK = Fn918(m, rV, 1, bJ+8)
	a = m.M
	b = m.StepsLeft
	if jK != 0 {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	mf = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	mg = 1000000000
	mh = base.I64_div_u_s(mf, mg)
	*(*int64)(unsafe.Add(a, uint32(c))) = mh
	ue = mf - mh*mg
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(ue)
gl:
	m.G0 = bJ + 16
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if rX != 0 {
		goto b
	}
	uf = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	ug = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	uh = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(uf) <= uint64(ug+uh*1000000000) {
		bK = dK
		goto k
	}
	goto cp
gk:
	rW = m.G1
	*(*int32)(unsafe.Add(a, uint32(rW+40))) = jK
	goto gl
bZ:
	rZ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(jM)+2292)), base.Ui32(int32(0))))
	d = 1
	goto a
b1:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b2
R:
	ka = 4080
	*(*uint16)(unsafe.Add(a, uint32(dR)+2)) = uint16(ka)
	*(*uint16)(unsafe.Add(a, uint32(dR))) = uint16(j8)
	kb = k | ka
	aj = j9
	goto cd
gm:
	r8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r8 & -2
	dR = k
	j8 = 32
	j9 = 0
	goto R
b3:
	jS = int32(uint32(dM) >> 16)
	jT = dL + jS
	if jT&65535 == 4096 {
		goto gm
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(jS+k)))
	jU = jT
	jV = r1
	goto b4
gn:
	mi = 5425512962855750475
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = mi
	*(*int64)(unsafe.Add(a, uint32(ai))) = mi
	bO = ah
	bP = bN
	bQ = dO
	goto ca
b6:
	jZ = 1
	j0 = jY&131071 + jZ
	r4 = 0
	r5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jX+int32(uint32(j0)>>3)&32764-256)))))
	if int32(uint32(r5)>>(uint(j0)%32))&jZ == r4 {
		goto gn
	}
	goto b7
b8:
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(bN)
	j1 = dP - 16
	*(*uint16)(unsafe.Add(a, uint32(ah)+2)) = uint16(j1)
	j2 = j1&65535 + k
	goto b9
cb:
	j6 = int32(uint32(bM) >> 16)
	r6 = *(*int32)(unsafe.Add(a, uint32(k+j6)))
	dQ = dL + j6
	j7 = r6
	goto cc
h:
	ak = jO + dU<<2
	kh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if kh == 0 {
		goto gp
	}
	sc = *(*int32)(unsafe.Add(a, uint32(kh)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = sc
	sd = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(sd)+8)) = k
	se = *(*int32)(unsafe.Add(a, uint32(ak)))
	ki = se
gq:
	sf = *(*int32)(unsafe.Add(a, uint32(ki)+8))
	*(*int32)(unsafe.Add(a, uint32(ak))) = sf
	goto S
ce:
	kd = 1
	dU = int32(uint32(dS)>>(uint(kd)%32)) + kd
	goto h
cf:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(dT))) = k
	goto S
gp:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(ak))) = k
	ki = k
	goto gq
cg:
	sl = m.G0
	bR = sl - 16
	m.G0 = bR
	sm = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	km = Fn918(m, sm, 1, bR+8)
	a = m.M
	b = m.StepsLeft
	if km != 0 {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	mk = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	ml = 1000000000
	mm = base.I64_div_u_s(mk, ml)
	*(*int64)(unsafe.Add(a, uint32(c))) = mm
	uj = mk - mm*ml
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(uj)
gs:
	m.G0 = bR + 16
	so = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if so != 0 {
		goto b
	}
	uk = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	ul = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	um = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(uk) <= uint64(ul+um*1000000000) {
		bS = dV
		goto i
	}
	goto ch
gr:
	sn = m.G1
	*(*int32)(unsafe.Add(a, uint32(sn+40))) = km
	goto gs
bG:
	sq = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ko)+2292)), base.Ui32(int32(0))))
	d = 1
	goto a
bI:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto bJ
N:
	kM = 4080
	*(*uint16)(unsafe.Add(a, uint32(d2)+2)) = uint16(kM)
	*(*uint16)(unsafe.Add(a, uint32(d2))) = uint16(kK)
	kN = l | kM
	an = kL
	goto bU
gt:
	sz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = sz & -2
	d2 = l
	kK = 32
	kL = 0
	goto N
bK:
	ku = int32(uint32(dX) >> 16)
	kv = dW + ku
	if kv&65535 == 4096 {
		goto gt
	}
	ss = *(*int32)(unsafe.Add(a, uint32(ku+l)))
	kw = kv
	kx = ss
	goto bL
gu:
	mn = 5425512962855750475
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = mn
	*(*int64)(unsafe.Add(a, uint32(am))) = mn
	bW = al
	bX = bV
	bY = dZ
	goto bR
bN:
	kB = 1
	kC = kA&131071 + kB
	sv = 0
	sw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kz+int32(uint32(kC)>>3)&32764-256)))))
	if int32(uint32(sw)>>(uint(kC)%32))&kB == sv {
		goto gu
	}
	goto bO
bP:
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(bV)
	kD = d0 - 16
	*(*uint16)(unsafe.Add(a, uint32(al)+2)) = uint16(kD)
	kE = kD&65535 + l
	goto bQ
bS:
	kI = int32(uint32(bU) >> 16)
	sx = *(*int32)(unsafe.Add(a, uint32(l+kI)))
	d1 = dW + kI
	kJ = sx
	goto bT
f:
	ao = kq + d5<<2
	kT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if kT == 0 {
		goto gv
	}
	sD = *(*int32)(unsafe.Add(a, uint32(kT)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = sD
	sE = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(sE)+8)) = l
	sF = *(*int32)(unsafe.Add(a, uint32(ao)))
	kU = sF
gw:
	sG = *(*int32)(unsafe.Add(a, uint32(kU)+8))
	*(*int32)(unsafe.Add(a, uint32(ao))) = sG
	goto O
bV:
	kP = 1
	d5 = int32(uint32(d3)>>(uint(kP)%32)) + kP
	goto f
bW:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d4))) = l
	goto O
gv:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(ao))) = l
	kU = l
	goto gw
bX:
	sM = m.G0
	bZ = sM - 16
	m.G0 = bZ
	sN = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	kY = Fn918(m, sN, 1, bZ+8)
	a = m.M
	b = m.StepsLeft
	if kY != 0 {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	mp = *(*int64)(unsafe.Add(a, uint32(bZ)+8))
	mq = 1000000000
	mr = base.I64_div_u_s(mp, mq)
	*(*int64)(unsafe.Add(a, uint32(c))) = mr
	uo = mp - mr*mq
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(uo)
gy:
	m.G0 = bZ + 16
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if sP != 0 {
		goto b
	}
	up = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	uq = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	ur = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(up) <= uint64(uq+ur*1000000000) {
		b0 = d6
		goto g
	}
	goto bY
gx:
	sO = m.G1
	*(*int32)(unsafe.Add(a, uint32(sO+40))) = kY
	goto gy
by:
	sR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k0)+2292)), base.Ui32(int32(0))))
	d = 1
	goto a
bA:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto bB
d:
	ap = k2 + d9<<2
	k9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if k9 == 0 {
		goto gz
	}
	sW = *(*int32)(unsafe.Add(a, uint32(k9)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = sW
	sX = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(sX)+8)) = w
	sY = *(*int32)(unsafe.Add(a, uint32(ap)))
	la = sY
gA:
	sZ = *(*int32)(unsafe.Add(a, uint32(la)+8))
	*(*int32)(unsafe.Add(a, uint32(ap))) = sZ
	goto K
bC:
	k5 = 1
	d9 = int32(uint32(d7)>>(uint(k5)%32)) + k5
	goto d
bD:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d8))) = w
	goto K
gz:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(ap))) = w
	la = w
	goto gA
bE:
	s5 = m.G0
	b3 = s5 - 16
	m.G0 = b3
	s6 = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	le = Fn918(m, s6, 1, b3+8)
	a = m.M
	b = m.StepsLeft
	if le != 0 {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	mt = *(*int64)(unsafe.Add(a, uint32(b3)+8))
	mu = 1000000000
	mv = base.I64_div_u_s(mt, mu)
	*(*int64)(unsafe.Add(a, uint32(c))) = mv
	ut = mt - mv*mu
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(ut)
gC:
	m.G0 = b3 + 16
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if s8 != 0 {
		goto b
	}
	uu = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	uv = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	uw = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(uu) <= uint64(uv+uw*1000000000) {
		b4 = ea
		goto e
	}
	goto bF
gB:
	s7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(s7+40))) = le
	goto gC
}
func Fn4307(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aZ, iu, c, w, q, iv, dP, iw, ix, dQ, dR, dS, dT, dU, dV, a0 int32
	var x, y, iy, iz, dW, dX, z, A, dY, B, G, dZ, iA, iB, iC, S int32
	var T, iD, iE, d0, U, d1, V, d2, a1, a2, iF, d3, l, h, d4, W int32
	var iG, iH, X, a3, a4, a5, iI, iJ, a6, d, iK, a7, a8, iL, d5, iM int32
	var H, Y, iN, iO, iP, a9, iQ, iR, d6, ba, Z, d7, aa, d8, bb, bc int32
	var iS, iT, iU, iV, d9, ab, iW, iX, ac, bd, be, bf, iY, iZ, bg, o int32
	var ea, i0, eb, i1, ec, ed, bh, bi, ee, i2, i3, bj, i4, ef, bk, eg int32
	var i5, eh, bl, i6, ei, ej, i7, ek, bm, i8, bn, i9, ja, jb, jc, I int32
	var ad, jd, je, bo, jf, jg, el, bp, ae, em, af, en, bq, ag, jh, ji int32
	var eo, br, ep, jj, jk, eq, er, bs, bt, es, jl, jm, bu, bv, et, jn int32
	var jo, eu, ev, bw, bx, ew, jp, jq, by, jr, js, ex, ey, jt, ju, jv int32
	var jw, ez, jx, jy, eA, eB, eC, eD, bz, eE, jz, jA, eF, eG, bA, bB int32
	var eH, jB, jC, bC, bD, eI, jD, jE, eJ, eK, bE, bF, eL, jF, jG, bG int32
	var eM, bH, eN, jH, jI, eO, eP, bI, bJ, eQ, jJ, jK, bK, bL, bM, jL int32
	var jM, eR, jN, jO, eS, eT, eU, bN, eV, jP, jQ, eW, eX, bO, bP, eY int32
	var jR, jS, bQ, jT, eZ, bR, e0, jU, jV, e1, e2, bS, bT, e3, jW, jX int32
	var bU, jY, jZ, j0, j1, j2, j3, j4, e4, j5, e5, j6, j7, e6, e7, e8 int32
	var J, ah, j8, e9, j9, fa, fb, fc, fd, ka, kb, fe, bV, ai, ff, aj int32
	var fg, bW, bX, kc, fh, kd, fi, ak, ke, kf, al, bY, bZ, b0, kg, kh int32
	var b1, p, am, fj, b2, fk, ki, fl, kj, fm, fn, b3, b4, fo, kk, kl int32
	var b5, km, fp, b6, fq, kn, fr, b7, ko, fs, kp, ft, an, kq, kr, ao int32
	var b8, b9, ca, ks, kt, cb, n, fu, ku, kv, kw, cc, fv, kx, fw, ky int32
	var cd, kz, fx, fy, kA, kB, kC, fz, kD, kE, kF, fA, kG, kH, fB, fC int32
	var fD, kI, fE, fF, fG, ap, kJ, kK, aq, ce, cf, cg, kL, kM, ch, f int32
	var kN, ci, cj, kO, fH, fI, kP, ck, fJ, kQ, kR, kS, fK, fL, cl, cm int32
	var fM, kT, kU, cn, kV, ar, kW, K, as, kX, kY, fN, kZ, fO, fP, fQ int32
	var fR, k0, k1, fS, co, at, fT, au, fU, cp, cq, k2, k3, k4, k5, C int32
	var L, cr, cs, fV, k6, k7, fW, fX, ct, fY, k8, k9, la, lb, lc, fZ int32
	var f0, f1, ld, le, lf, lg, f2, av, f3, aw, f4, cu, cv, lh, li, lj int32
	var cw, f5, lk, ll, lm, ln, f6, f7, cx, cy, f8, lo, lp, cz, lq, lr int32
	var ls, lt, f9, lu, lv, ga, gb, gc, lw, cA, gd, lx, ge, ly, cB, lz int32
	var gf, gg, lA, lB, lC, gh, gi, ax, lD, lE, ay, cC, cD, cE, lF, lG int32
	var cF, g, lH, cG, cH, lI, gj, gk, lJ, cI, gl, lK, lL, lM, gm, gn int32
	var cJ, cK, gp, lN, lO, cL, lP, cM, az, cN, lQ, gq, lR, lS, lT, lU int32
	var D, E, cO, aA, gr, lV, lW, gs, gt, cP, gu, lX, lY, lZ, l2, l3 int32
	var gv, gw, gx, l4, l5, l6, l7, gy, aB, gz, N, aC, l8, gA, gB, l9 int32
	var ma, mb, mc, md, me, mf, mg, mh, gC, cQ, gD, mi, mj, mk, ml, gE int32
	var gF, cR, cS, gG, mm, mn, cT, mo, mp, mq, mr, gH, ms, mt, gI, gJ int32
	var gK, mu, mv, O, aD, mw, mx, gL, my, gM, gN, gO, gP, mz, mA, gQ int32
	var cU, aE, gR, aF, gS, cV, cW, mB, mC, gT, mD, gU, mE, gV, aG, mF int32
	var mG, aH, cX, cY, cZ, mH, mI, c0, e, mJ, c1, c2, mK, gW, c3, c4 int32
	var c5, gX, mL, mM, gY, gZ, c6, c7, g0, mN, mO, c8, mP, i, j, P int32
	var g1, mQ, mR, mS, t, u, mT, mU, c9, g2, da, Q, g3, F, mV, mW int32
	var g4, mX, mY, mZ, g5, aI, aJ, g6, db, m0, m1, m2, m3, g7, g8, g9 int32
	var m4, ha, m5, m6, m7, m8, hb, m9, hc, na, nb, hd, he, hf, hg, nc int32
	var hh, nd, hi, ne, nf, hj, hk, hl, ng, hm, aK, nh, hn, ni, ho, hp int32
	var nj, aL, nk, nl, aM, dc, dd, de, nm, nn, df, k, no, np, hq, hr int32
	var aN, aO, nq, nr, hs, ht, hu, ns, nt, hv, hw, hx, hy, dg, hz, dh int32
	var di, nu, dj, dk, hA, nv, nw, hB, hC, dl, dm, hD, nx, ny, dn, hE int32
	var aP, nz, nA, aQ, do, dp, dq, nB, nC, dr, v, nD, ds, dt, nE, hF int32
	var hG, aR, nF, nG, aS, du, dv, dw, nH, nI, dx, r, hH, dy, dz, dA int32
	var dB, hI, nJ, nK, nL, nM, hJ, hK, dC, dD, hL, nN, nO, dE, nP, aT int32
	var aU, aV, nQ, dF, nR, hM, nS, hN, hO, nT, nU, hP, nV, dG, hQ, nW int32
	var nX, nY, hR, hS, dH, dI, hT, nZ, n0, dJ, dK, n1, R, aW, n2, n3 int32
	var hU, n4, hV, hW, hX, hY, n5, n6, hZ, dL, aX, h0, aY, h1, dM, dN int32
	var n7, n8, n9, oa, h2, ob, oc, h3, h4, h5, od, h6, oe, of, og, h7 int32
	var oh, h8, oi, oj, ok, ol, h9, om, on, ia, ib, ic, oo, op, s, dO int32
	var oq int32
	var id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it int64
	_ = l8
	aZ = 0
	iu = m.G0
	c = iu - 80
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if w < q {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	dZ = q + 1
ab:
	iA = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(iA)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = dZ
	l = l1 + 36
	h = aZ
d:
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d4
	W = *(*int32)(unsafe.Add(a, uint32(d4)))
	iG = *(*int32)(unsafe.Add(a, uint32(W)+32))
	if uint32(iG) <= 11 {
		goto ac
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if X == 0 {
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a4 = (0-a3)&7 + a3
	a5 = a4 + 12
	iI = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if base.B2i32(uint32(iI) < uint32(a5))|base.B2i32(uint32(a5) < uint32(a3)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = a5
	if a4 != 0 {
		d = a4
		goto ad
	}
s:
	m.StepsLeft = b - 1
	iJ = Fn2611(m, W, 12)
	a = m.M
	b = m.StepsLeft
	a6 = iJ
ae:
	if a6 == 0 {
		goto af
	}
	d = a6
ad:
	iK = *(*int32)(unsafe.Add(a, uint32(c+32)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 < a7 {
		goto ag
	}
	d5 = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(d))) = d5
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	iM = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if iM == 93 {
		goto ai
	}
	ek = 0
	bm = int32(*(*int8)(unsafe.Add(a, uint32(l1)+40)))
	if ek <= bm {
		goto aj
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(ft)))
	kq = *(*int32)(unsafe.Add(a, uint32(an)+32))
	if uint32(kq) <= 15 {
		goto ak
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ao == 0 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	b9 = (0-b8)&7 + b8
	ca = b9 + 16
	ks = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if base.B2i32(uint32(ks) < uint32(ca))|base.B2i32(uint32(ca) < uint32(b8)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = ca
	if b9 != 0 {
		n = b9
		goto al
	}
t:
	m.StepsLeft = b - 1
	kt = Fn2611(m, an, 16)
	a = m.M
	b = m.StepsLeft
	cb = kt
am:
	if cb == 0 {
		goto e
	}
	n = cb
al:
	*(*int32)(unsafe.Add(a, uint32(n))) = n + 4
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ft
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = fu
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	m.StepsLeft = b - 1
	Fn4309(m, c+8, l1, c+24, d, n, c+16)
	a = m.M
	b = m.StepsLeft
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if ku == 1 {
		goto an
	}
	kw = *(*int32)(unsafe.Add(a, uint32(l)))
	switch kw - 38 {
	case 0:
		goto ao
	default:
	case 7:
		goto ap
	}
f:
	ir = *(*int64)(unsafe.Add(a, uint32(c)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = mE
	gV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gV
	aG = *(*int32)(unsafe.Add(a, uint32(gV)))
	mF = *(*int32)(unsafe.Add(a, uint32(aG)+32))
	if uint32(mF) <= 11 {
		goto aq
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aH == 0 {
		goto u
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cY = (0-cX)&7 + cX
	cZ = cY + 12
	mH = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if base.B2i32(uint32(mH) < uint32(cZ))|base.B2i32(uint32(cZ) < uint32(cX)) != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = cZ
	if cY != 0 {
		e = cY
		goto ar
	}
u:
	m.StepsLeft = b - 1
	mI = Fn2611(m, aG, 12)
	a = m.M
	b = m.StepsLeft
	c0 = mI
as:
	if c0 == 0 {
		goto at
	}
	e = c0
ar:
	mJ = *(*int32)(unsafe.Add(a, uint32(c+60)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(e))) = c2
	if c2 < c1 {
		goto au
	}
	gW = 0
av:
	*(*int32)(unsafe.Add(a, uint32(e))) = gW
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e
	switch gU {
	case 0, 4:
		c3 = aZ
		goto v
	case 1, 2, 3:
		goto aw
	default:
	}
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	if B < q {
		goto ay
	}
	iF = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(iF)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	d3 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = q + d3
	l = G
	h = d3
	goto d
aa:
	iv = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	dP = base.B2i32(uint32(iv) <= uint32(c))
	if dP == 0 {
		goto az
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a0 = 1
	x = int32(*(*uint16)(unsafe.Add(a, uint32(dV+w<<(uint(a0)%32)))))
	y = w + a0
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	dW = 0
	if (iy|base.B2i32(iz&144 != dW))&a0 == dW {
		z = x
		A = y
		goto h
	}
	if q <= y {
		z = x
		A = y
		goto h
	}
	if x&64512 != 55296 {
		z = x
		A = y
		goto h
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(dV+y<<1))))
	if dX&64512 != 56320 {
		z = x
		A = y
		goto h
	}
	z = x<<10 + dX - 56613888
	A = w + 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = A
	dY = z
	B = A
aA:
	G = l1 + 36
	if dY == 94 {
		goto ax
	}
	l = G
	h = aZ
	goto d
az:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if iw == 1 {
		goto aB
	}
	dQ = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dQ
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(dQ)
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	dS = -1
	if 65535 < uint32(dR) {
		goto aC
	}
	dT = dS
aD:
	if dR == 2097152 {
		goto aE
	}
	dU = dT
aF:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = dU + w
	dZ = q
	goto ab
aB:
	ix = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	dY = ix
	B = w
	goto aA
aC:
	dT = -2
	goto aD
aE:
	dU = dS
	goto aF
ay:
	if dP == 0 {
		goto aG
	}
	T = 1
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	d0 = 0
	U = B + T
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d1+B<<(uint(T)%32)))))
	if base.B2i32((iD|base.B2i32(iE&144 != d0))&T == d0)|base.B2i32(q <= U)|base.B2i32(V&64512 != 55296) != 0 {
		a1 = V
		a2 = U
		goto w
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(d1+U<<1))))
	if d2&64512 != 56320 {
		a1 = V
		a2 = U
		goto w
	}
	a1 = V<<10 + d2 - 56613888
	a2 = B + 2
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = a1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = a2
	l = G
	h = T
	goto d
aG:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if iB == 0 {
		iC = 0
		*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(iC)
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = q
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
		S = 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
		*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(S)
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = B - S
		l = G
		h = S
		goto d
	}
	l = G
	h = 1
	goto d
af:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	iH = Fn2612(m, W, 12)
	a = m.M
	b = m.StepsLeft
	a6 = iH
	goto ae
ag:
	m.StepsLeft = b - 1
	iL = Fn4037(m, iK, a7)
	a = m.M
	b = m.StepsLeft
	d5 = iL
	goto ah
e:
	op = m.G0
	s = op - 1056
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 8402548
	dO = s + 32
	m.StepsLeft = b - 1
	Fn3720(m, dO, 8452071, s+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(s))) = dO
	oq = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, oq, 8631474, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = dO
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return
ai:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if H < Y {
		goto aH
	}
	iS = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(iS)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = Y + 1
j:
	iT = int32(*(*int8)(unsafe.Add(a, uint32(l1)+40)))
	if iT < 0 {
		goto aI
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(d9)))
	iW = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	if uint32(iW) <= 15 {
		goto aJ
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if ac == 0 {
		goto x
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	be = (0-bd)&7 + bd
	bf = be + 16
	iY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if base.B2i32(uint32(iY) < uint32(bf))|base.B2i32(uint32(bf) < uint32(bd)) != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bf
	if be != 0 {
		o = be
		goto aK
	}
x:
	m.StepsLeft = b - 1
	iZ = Fn2611(m, ab, 16)
	a = m.M
	b = m.StepsLeft
	bg = iZ
aL:
	if bg == 0 {
		goto e
	}
	o = bg
aK:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(ea)
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o))) = 25409020
	i0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i0 == ea {
		goto aM
	}
	bk = h
aN:
	if bk&21 != 4 {
		goto y
	}
	eg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < eg {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bk | 16
y:
	ej = o
aQ:
	i7 = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(i7)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ej
	goto a
aH:
	iN = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(iN) {
		goto aR
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	d6 = 0
	ba = 1
	Z = H + ba
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d7+H<<(uint(ba)%32)))))
	if base.B2i32((iQ|base.B2i32(iR&144 != d6))&ba == d6)|base.B2i32(Y <= Z)|base.B2i32(aa&64512 != 55296) != 0 {
		bb = aa
		bc = Z
		goto z
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(d7+Z<<1))))
	if d8&64512 != 56320 {
		bb = aa
		bc = Z
		goto z
	}
	bb = aa<<10 + d8 - 56613888
	bc = H + 2
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bb
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bc
	goto j
aR:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if iO != 0 {
		goto j
	}
	iP = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(iP)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = Y
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a9
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = H - a9
	goto j
aI:
	iU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	iV = Fn4154(m, iU, h)
	a = m.M
	b = m.StepsLeft
	ej = iV
	goto aQ
aJ:
	m.StepsLeft = b - 1
	iX = Fn2612(m, ab, 16)
	a = m.M
	b = m.StepsLeft
	bg = iX
	goto aL
aM:
	eb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < eb {
		goto aS
	}
	ec = 1
	ed = eb<<(uint(ec)%32) | ec
	m.StepsLeft = b - 1
	bh = Fn4037(m, d9, ed)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < bi {
		goto aT
	}
	bj = bi
aU:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bj + 1
	*(*int64)(unsafe.Add(a, uint32(bh+bj<<3))) = 4785070309113856
aV:
	i4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ef = i4 ^ 1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ef
	bk = ef
	goto aN
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	i1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(i1))) = 4785070309113856
	goto aV
aT:
	ee = bi << 3
	if ee != 0 {
		goto aW
	}
aX:
	i3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bj = i3
	goto aU
aW:
	i2 = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, bh, i2, ee)
	goto aX
aO:
	i5 = *(*int32)(unsafe.Add(a, uint32(d)))
	eh = eg
	bl = i5
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if uint32(i6) < 65536 {
		goto y
	}
	ei = eh - 1
	if ei != 0 {
		eh = ei
		bl = bl + 8
		goto aY
	}
	goto aP
aj:
	if bm&16 == 0 {
		goto aZ
	}
a0:
	bn = bm & 1
a1:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if i9 != 1 {
		goto b
	}
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn4308(m, l1, d, ja, bn, c+48, c+8)
	a = m.M
	b = m.StepsLeft
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if jb != 0 {
		goto b
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l)))
	if jc == 45 {
		goto a3
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if jT != 0 {
		goto c
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bR < e0 {
		goto a4
	}
	il = base.I64_extend_i32_u(eZ)
	jV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e1 = 1
	e2 = e0<<(uint(e1)%32) | e1
	m.StepsLeft = b - 1
	bS = Fn11164(m, jV, e2, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < bT {
		goto a5
	}
	bU = bT
a6:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bU + 1
	*(*int64)(unsafe.Add(a, uint32(bS+bU<<3))) = il<<32 | il
c:
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if jZ != 1 {
		goto b
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if j0 != 93 {
		goto a2
	}
b:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if j1 == 1 {
		goto a7
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if j3 == 0 {
		goto a8
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if J < ah {
		goto a9
	}
	kc = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(kc)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ah + 1
A:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(fi)))
	ke = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	if uint32(ke) <= 15 {
		goto ba
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if al == 0 {
		goto B
	}
	bY = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bZ = (0-bY)&7 + bY
	b0 = bZ + 16
	kg = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if base.B2i32(uint32(kg) < uint32(b0))|base.B2i32(uint32(b0) < uint32(bY)) != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = b0
	if bZ != 0 {
		p = bZ
		goto bb
	}
B:
	m.StepsLeft = b - 1
	kh = Fn2611(m, ak, 16)
	a = m.M
	b = m.StepsLeft
	b1 = kh
bc:
	if b1 == 0 {
		goto e
	}
	p = b1
bb:
	if fh&1 != 0 {
		goto bd
	}
	am = h | 4
be:
	if kd&1 != 0 {
		goto bf
	}
	fj = am | 8
bg:
	if fh&144 != 0 {
		goto bh
	}
	b2 = fj
bi:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b2
	*(*uint16)(unsafe.Add(a, uint32(p)+8)) = uint16(fk)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p))) = 25409020
	ki = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ki == fk {
		goto bj
	}
	b6 = b2
bk:
	if b6&21 != 4 {
		goto C
	}
	fq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < fq {
		goto bl
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b6 | 16
C:
	kp = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(kp)
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto a
aZ:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	if i8&1 == 0 {
		bn = ek
		goto a1
	}
	goto a0
bn:
	jY = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(jY)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ad + 1
	goto b
a3:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if ad <= I {
		goto bn
	}
	jd = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(jd) {
		goto bo
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	el = 0
	bp = 1
	ae = I + bp
	em = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(em+I<<(uint(bp)%32)))))
	if base.B2i32((jf|base.B2i32(jg&144 != el))&bp == el)|base.B2i32(ad <= ae)|base.B2i32(af&64512 != 55296) != 0 {
		bq = ae
		ag = af
		goto D
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(em+ae<<1))))
	if en&64512 != 56320 {
		bq = ae
		ag = af
		goto D
	}
	bq = I + 2
	ag = af<<10 + en - 56613888
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bq
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if jh != 1 {
		goto b
	}
	if ag == 93 {
		goto bp
	}
	jr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn4308(m, l1, d, jr, bn, c+32, c+72)
	a = m.M
	b = m.StepsLeft
	js = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if js != 0 {
		goto b
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if ex|ey&1 != 0 {
		goto bq
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(bM) < uint32(bL) {
		goto br
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bN < eV {
		goto bs
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eW = 1
	eX = eV<<(uint(eW)%32) | eW
	m.StepsLeft = b - 1
	bO = Fn11164(m, jQ, eX, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < bP {
		goto bt
	}
	bQ = bP
bu:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eX
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bQ + 1
	*(*int64)(unsafe.Add(a, uint32(bO+bQ<<3))) = base.I64_extend_i32_u(bL) | base.I64_extend_i32_u(bM)<<32
	goto c
bo:
	je = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(je)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bo
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = I - bo
	goto b
bp:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ji != 0 {
		goto E
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)+48))
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if br < ep {
		goto bv
	}
	ie = base.I64_extend_i32_u(eo)
	jk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eq = 1
	er = ep<<(uint(eq)%32) | eq
	m.StepsLeft = b - 1
	bs = Fn11164(m, jk, er, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < bt {
		goto bw
	}
	bu = bt
bx:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bu + 1
	*(*int64)(unsafe.Add(a, uint32(bs+bu<<3))) = ie<<32 | ie
E:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	et = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bv < et {
		goto by
	}
	jo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eu = 1
	ev = et<<(uint(eu)%32) | eu
	m.StepsLeft = b - 1
	bw = Fn11164(m, jo, ev, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < bx {
		goto bz
	}
	by = bx
bA:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ev
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = by + 1
	*(*int64)(unsafe.Add(a, uint32(bw+by<<3))) = 193273528365
	goto b
bv:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = br + 1
	jj = *(*int32)(unsafe.Add(a, uint32(d)))
	id = base.I64_extend_i32_u(eo)
	*(*int64)(unsafe.Add(a, uint32(jj+br<<3))) = id<<32 | id
	goto E
bw:
	es = bt << 3
	if es != 0 {
		goto bB
	}
bC:
	jm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = jm
	goto bx
bB:
	jl = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, bs, jl, es)
	goto bC
by:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bv + 1
	jn = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(jn+bv<<3))) = 193273528365
	goto b
bz:
	ew = bx << 3
	if ew != 0 {
		goto bD
	}
bE:
	jq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	by = jq
	goto bA
bD:
	jp = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, bw, jp, ew)
	goto bE
bq:
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if jt&144 == 0 {
		goto bF
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 27
	jv = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(jv)
	jw = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(jw)
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	jx = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	jy = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = jy
	eA = -1
	if 65535 < uint32(ez) {
		goto bH
	}
	eB = eA
bI:
	if ez == 2097152 {
		goto bJ
	}
	eC = eB
bK:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = jx + eC
	goto b
bL:
	if ex != 0 {
		goto F
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bz < eE {
		goto bM
	}
	ih = base.I64_extend_i32_u(eD)
	jA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eF = 1
	eG = eE<<(uint(eF)%32) | eF
	m.StepsLeft = b - 1
	bA = Fn11164(m, jA, eG, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < bB {
		goto bN
	}
	bC = bB
bO:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eG
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bC + 1
	*(*int64)(unsafe.Add(a, uint32(bA+bC<<3))) = ih<<32 | ih
F:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bD < eI {
		goto bP
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eJ = 1
	eK = eI<<(uint(eJ)%32) | eJ
	m.StepsLeft = b - 1
	bE = Fn11164(m, jE, eK, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < bF {
		goto bQ
	}
	bG = bF
bR:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bG + 1
	*(*int64)(unsafe.Add(a, uint32(bE+bG<<3))) = 193273528365
bS:
	if ey&1 != 0 {
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bH < eN {
		goto bT
	}
	ij = base.I64_extend_i32_u(eM)
	jI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eO = 1
	eP = eN<<(uint(eO)%32) | eO
	m.StepsLeft = b - 1
	bI = Fn11164(m, jI, eP, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < bJ {
		goto bU
	}
	bK = bJ
bV:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bK + 1
	*(*int64)(unsafe.Add(a, uint32(bI+bK<<3))) = ij<<32 | ij
	goto c
bF:
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	if ju&1 == 0 {
		goto bL
	}
	goto bG
bH:
	eB = -2
	goto bI
bJ:
	eC = eA
	goto bK
bM:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bz + 1
	jz = *(*int32)(unsafe.Add(a, uint32(d)))
	ig = base.I64_extend_i32_u(eD)
	*(*int64)(unsafe.Add(a, uint32(jz+bz<<3))) = ig<<32 | ig
	goto F
bN:
	eH = bB << 3
	if eH != 0 {
		goto bW
	}
bX:
	jC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bC = jC
	goto bO
bW:
	jB = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, bA, jB, eH)
	goto bX
bP:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bD + 1
	jD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(jD+bD<<3))) = 193273528365
	goto bS
bQ:
	eL = bF << 3
	if eL != 0 {
		goto bY
	}
bZ:
	jG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bG = jG
	goto bR
bY:
	jF = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, bE, jF, eL)
	goto bZ
bT:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bH + 1
	jH = *(*int32)(unsafe.Add(a, uint32(d)))
	ii = base.I64_extend_i32_u(eM)
	*(*int64)(unsafe.Add(a, uint32(jH+bH<<3))) = ii<<32 | ii
	goto c
bU:
	eQ = bJ << 3
	if eQ != 0 {
		goto b0
	}
b1:
	jK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bK = jK
	goto bV
b0:
	jJ = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, bI, jJ, eQ)
	goto b1
br:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 29
	jL = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(jL)
	jM = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(jM)
	eR = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	jN = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	jO = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = jO
	eS = -1
	if 65535 < uint32(eR) {
		goto b2
	}
	eT = eS
b3:
	if eR == 2097152 {
		goto b4
	}
	eU = eT
b5:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = jN + eU
	goto b
b2:
	eT = -2
	goto b3
b4:
	eU = eS
	goto b5
bs:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bN + 1
	jP = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(jP+bN<<3))) = base.I64_extend_i32_u(bL) | base.I64_extend_i32_u(bM)<<32
	goto c
bt:
	eY = bP << 3
	if eY != 0 {
		goto b6
	}
b7:
	jS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bQ = jS
	goto bu
b6:
	jR = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, bO, jR, eY)
	goto b7
a4:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bR + 1
	jU = *(*int32)(unsafe.Add(a, uint32(d)))
	ik = base.I64_extend_i32_u(eZ)
	*(*int64)(unsafe.Add(a, uint32(jU+bR<<3))) = ik<<32 | ik
	goto c
a5:
	e3 = bT << 3
	if e3 != 0 {
		goto b8
	}
b9:
	jX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bU = jX
	goto a6
b8:
	jW = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, bS, jW, e3)
	goto b9
a7:
	j2 = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(j2)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
a8:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	j4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(j4)
	e4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(e4)
	j5 = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(j5)
	*(*int32)(unsafe.Add(a, uint32(l0))) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	j6 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	j7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = j7
	e6 = -1
	if 65535 < uint32(e5) {
		goto ca
	}
	e7 = e6
cb:
	if e5 == 2097152 {
		goto cc
	}
	e8 = e7
cd:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = j6 + e8
	goto a
ca:
	e7 = -2
	goto cb
cc:
	e8 = e6
	goto cd
a9:
	j8 = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(j8) {
		goto ce
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	fe = 0
	bV = 1
	ai = J + bV
	ff = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ff+J<<(uint(bV)%32)))))
	if base.B2i32((ka|base.B2i32(kb&144 != fe))&bV == fe)|base.B2i32(ah <= ai)|base.B2i32(aj&64512 != 55296) != 0 {
		bW = aj
		bX = ai
		goto G
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(ff+ai<<1))))
	if fg&64512 != 56320 {
		bW = aj
		bX = ai
		goto G
	}
	bW = aj<<10 + fg - 56613888
	bX = J + 2
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bW
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bX
	goto A
ce:
	e9 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e9
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(e9)
	j9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(j9)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ah
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	fb = -1
	if 65535 < uint32(fa) {
		goto cf
	}
	fc = fb
cg:
	if fa == 2097152 {
		goto ch
	}
	fd = fc
ci:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = fd + J
	goto A
cf:
	fc = -2
	goto cg
ch:
	fd = fb
	goto ci
ba:
	m.StepsLeft = b - 1
	kf = Fn2612(m, ak, 16)
	a = m.M
	b = m.StepsLeft
	b1 = kf
	goto bc
bd:
	am = h
	goto be
bf:
	fj = am
	goto bg
bh:
	b2 = am
	goto bi
bj:
	fl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < fl {
		goto cj
	}
	fm = 1
	fn = fl<<(uint(fm)%32) | fm
	m.StepsLeft = b - 1
	b3 = Fn4037(m, fi, fn)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < b4 {
		goto ck
	}
	b5 = b4
cl:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = fn
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b5 + 1
	*(*int64)(unsafe.Add(a, uint32(b3+b5<<3))) = 4785070309113856
cm:
	km = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fp = km ^ 1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = fp
	b6 = fp
	goto bk
cj:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	kj = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(kj))) = 4785070309113856
	goto cm
ck:
	fo = b4 << 3
	if fo != 0 {
		goto cn
	}
co:
	kl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b5 = kl
	goto cl
cn:
	kk = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, b3, kk, fo)
	goto co
bl:
	kn = *(*int32)(unsafe.Add(a, uint32(d)))
	fr = fq
	b7 = kn
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b7)))
	if uint32(ko) < 65536 {
		goto C
	}
	fs = fr - 1
	if fs != 0 {
		fr = fs
		b7 = b7 + 8
		goto cp
	}
	goto bm
ak:
	m.StepsLeft = b - 1
	kr = Fn2612(m, an, 16)
	a = m.M
	b = m.StepsLeft
	cb = kr
	goto am
an:
	kv = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(kv)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
ao:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	gd = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if gd <= cA {
		goto f
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	ge = 0
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	cB = 1
	lz = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(lz+cA<<(uint(cB)%32)))))
	if base.B2i32(base.B2i32(lx&144 == ge)&(ly^cB)|base.B2i32(gd <= cA+cB)|base.B2i32(gf&64512 != 55296) == ge)|base.B2i32(gf != 38) != 0 {
		goto f
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lA == 0 {
		goto cq
	}
cr:
	iq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = iq
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(h)
	switch gg {
	case 0, 4:
		gh = 0
		goto H
	case 1, 2, 3:
		goto cs
	default:
		goto g
	}
ap:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if fv <= cc {
		goto f
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	fw = 0
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	cd = 1
	kz = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(kz+cc<<(uint(cd)%32)))))
	if base.B2i32(base.B2i32(kx&144 == fw)&(ky^cd)|base.B2i32(fv <= cc+cd)|base.B2i32(fx&64512 != 55296) == fw)|base.B2i32(fx != 45) != 0 {
		goto f
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kA == 0 {
		goto ct
	}
cu:
	in = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = in
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(h)
	switch fy {
	case 0, 4:
		goto cv
	case 1, 2, 3:
		goto cw
	default:
		goto g
	}
ct:
	if fy == 0 {
		goto cx
	}
cy:
	kB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	kC = Fn4279(m, kB, c+28, c+20)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = kC
	goto cu
cx:
	im = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	m.StepsLeft = b - 1
	Fn4295(m, l1, d, im<<32|im)
	a = m.M
	b = m.StepsLeft
	goto cy
I:
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fG
	ap = *(*int32)(unsafe.Add(a, uint32(fG)))
	kJ = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	if uint32(kJ) <= 11 {
		goto cz
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if aq == 0 {
		goto J
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cf = (0-ce)&7 + ce
	cg = cf + 12
	kL = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if base.B2i32(uint32(kL) < uint32(cg))|base.B2i32(uint32(cg) < uint32(ce)) != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = cg
	if cf != 0 {
		f = cf
		goto cA
	}
J:
	m.StepsLeft = b - 1
	kM = Fn2611(m, ap, 12)
	a = m.M
	b = m.StepsLeft
	ch = kM
cB:
	if ch == 0 {
		goto cC
	}
	f = ch
cA:
	kN = *(*int32)(unsafe.Add(a, uint32(c+68)))
	ci = *(*int32)(unsafe.Add(a, uint32(c+48)))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(f))) = cj
	if cj < ci {
		goto cD
	}
	fH = 0
cE:
	*(*int32)(unsafe.Add(a, uint32(f))) = fH
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	fI = c + 32
	kP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ck < fJ {
		goto cF
	}
	kS = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = 1
	fL = fJ<<(uint(fK)%32) | fK
	m.StepsLeft = b - 1
	cl = Fn3989(m, kP, fL)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < cm {
		goto cG
	}
	cn = cm
cH:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = fL
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cn + 1
	*(*int32)(unsafe.Add(a, uint32(cl+cn<<2))) = kS
cI:
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if kV == 1 {
		goto K
	}
cJ:
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if lr == 0 {
		goto cK
	}
cL:
	lw = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(lw)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
cv:
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(fE)
	fF = fE
	goto I
cw:
	io = in & 4294967296
	fz = base.I32_wrap_i64(int64(uint64(io) >> 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(fz)
	if base.B2i32(io == 0)|(h^1) != 0 {
		fF = fz
		goto I
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if kD == 0 {
		goto cM
	}
cN:
	kI = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(kI)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
cM:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 32
	kE = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(kE)
	kF = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(kF)
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	kG = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	kH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = kH
	fB = -1
	if 65535 < uint32(fA) {
		goto cO
	}
	fC = fB
cP:
	if fA == 2097152 {
		goto cQ
	}
	fD = fC
cR:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = kG + fD
	goto cN
cO:
	fC = -2
	goto cP
cQ:
	fD = fB
	goto cR
cC:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	m.StepsLeft = b - 1
	kK = Fn2612(m, ap, 12)
	a = m.M
	b = m.StepsLeft
	ch = kK
	goto cB
cD:
	m.StepsLeft = b - 1
	kO = Fn3989(m, kN, ci)
	a = m.M
	b = m.StepsLeft
	fH = kO
	goto cE
cF:
	kQ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ck + 1
	kR = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(kR+ck<<2))) = kQ
	goto cI
cG:
	fM = cm << 2
	if fM != 0 {
		goto cS
	}
cT:
	kU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cn = kU
	goto cH
cS:
	kT = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, cl, kT, fM)
	goto cT
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if ar != 45 {
		goto cU
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if L <= C {
		goto k
	}
	cr = 1
	cs = C + cr
	fV = base.B2i32(L <= cs)
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	fW = 0
	fX = k6 | base.B2i32(k7&144 != fW) ^ -1
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(ct+C<<(uint(cr)%32)))))
	if (fV|fX|base.B2i32(fY&64512 != 55296))&cr == fW {
		goto k
	}
	if fY == 45 {
		goto cV
	}
k:
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if k8 == 0 {
		goto cW
	}
cX:
	ld = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ld)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
cV:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cs
	if fV == 0 {
		goto cY
	}
	lh = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(lh)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = L + 1
l:
	m.StepsLeft = b - 1
	Fn4310(m, c+48, l1, c+68)
	a = m.M
	b = m.StepsLeft
	li = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if li == 1 {
		goto cZ
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cw < f5 {
		goto c0
	}
	lm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ln = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f6 = 1
	f7 = f5<<(uint(f6)%32) | f6
	m.StepsLeft = b - 1
	cx = Fn11164(m, ln, f7, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < cy {
		goto c1
	}
	cz = cy
c2:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f7
	*(*int32)(unsafe.Add(a, uint32(f))) = cx
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cz + 1
	*(*int32)(unsafe.Add(a, uint32(cx+cz<<2))) = lm
c3:
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if lq != 0 {
		goto K
	}
	goto cJ
cU:
	if ar != 93 {
		goto k
	}
	kW = m.G0
	K = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if K < as {
		goto c4
	}
	k2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(k2)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = as + 1
m:
	k3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	m.StepsLeft = b - 1
	k4 = Fn4297(m, k3, c+48, c - -64, c+60, c+72)
	a = m.M
	b = m.StepsLeft
	k5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(k5)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(fF)
	*(*int32)(unsafe.Add(a, uint32(l0))) = k4
	goto a
c4:
	kX = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(kW) < uint32(kX) {
		goto c5
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	fS = 0
	co = 1
	at = K + co
	fT = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(fT+K<<(uint(co)%32)))))
	if base.B2i32((k0|base.B2i32(k1&144 != fS))&co == fS)|base.B2i32(as <= at)|base.B2i32(au&64512 != 55296) != 0 {
		cp = au
		cq = at
		goto L
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(fT+at<<1))))
	if fU&64512 != 56320 {
		cp = au
		cq = at
		goto L
	}
	cp = au<<10 + fU - 56613888
	cq = K + 2
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cp
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cq
	goto m
c5:
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if kY != 0 {
		goto m
	}
	fN = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fN
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(fN)
	kZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(kZ)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = as
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	fP = -1
	if 65535 < uint32(fO) {
		goto c6
	}
	fQ = fP
c7:
	if fO == 2097152 {
		goto c8
	}
	fR = fQ
c9:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = fR + K
	goto m
c6:
	fQ = -2
	goto c7
c8:
	fR = fP
	goto c9
cW:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 30
	k9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(k9)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	la = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(la)
	lb = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	lc = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = lc
	fZ = -1
	if 65535 < uint32(ar) {
		goto da
	}
	f0 = fZ
db:
	if ar == 2097152 {
		goto dc
	}
	f1 = f0
dd:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = lb + f1
	goto cX
da:
	f0 = -2
	goto db
dc:
	f1 = fZ
	goto dd
cY:
	le = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(le) {
		goto de
	}
	av = C + 2
	f3 = 1
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(ct+cs<<(uint(f3)%32)))))
	if (base.B2i32(L <= av)|fX)&f3|base.B2i32(aw&64512 != 55296) != 0 {
		cu = aw
		cv = av
		goto M
	}
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(ct+av<<1))))
	if f4&64512 != 56320 {
		cu = aw
		cv = av
		goto M
	}
	cu = aw<<10 + f4 - 56613888
	cv = C + 3
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cu
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cv
	goto l
de:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if lf != 0 {
		goto l
	}
	lg = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(lg)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = C
	f2 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f2
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(f2)
	goto l
cZ:
	lj = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(lj)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
c0:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cw + 1
	lk = *(*int32)(unsafe.Add(a, uint32(f)))
	ll = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(lk+cw<<2))) = ll
	goto c3
c1:
	f8 = cy << 2
	if f8 != 0 {
		goto df
	}
dg:
	lp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cz = lp
	goto c2
df:
	lo = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, cx, lo, f8)
	goto dg
cK:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	ls = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(ls)
	lt = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(lt)
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	lu = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	lv = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = lv
	ga = -1
	if 65535 < uint32(f9) {
		goto dh
	}
	gb = ga
di:
	if f9 == 2097152 {
		goto dj
	}
	gc = gb
dk:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = lu + gc
	goto cL
dh:
	gb = -2
	goto di
dj:
	gc = ga
	goto dk
cq:
	if gg == 0 {
		goto dl
	}
dm:
	lB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	lC = Fn4279(m, lB, c+28, c+20)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = lC
	goto cr
dl:
	ip = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	m.StepsLeft = b - 1
	Fn4295(m, l1, d, ip<<32|ip)
	a = m.M
	b = m.StepsLeft
	goto dm
H:
	gi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gi
	ax = *(*int32)(unsafe.Add(a, uint32(gi)))
	lD = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	if uint32(lD) <= 11 {
		goto dn
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if ay == 0 {
		goto N
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cD = (0-cC)&7 + cC
	cE = cD + 12
	lF = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if base.B2i32(uint32(lF) < uint32(cE))|base.B2i32(uint32(cE) < uint32(cC)) != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = cE
	if cD != 0 {
		g = cD
		goto do
	}
N:
	m.StepsLeft = b - 1
	lG = Fn2611(m, ax, 12)
	a = m.M
	b = m.StepsLeft
	cF = lG
dp:
	if cF == 0 {
		goto dq
	}
	g = cF
do:
	lH = *(*int32)(unsafe.Add(a, uint32(c+68)))
	cG = *(*int32)(unsafe.Add(a, uint32(c+48)))
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(g))) = cH
	if cH < cG {
		goto dr
	}
	gj = 0
ds:
	*(*int32)(unsafe.Add(a, uint32(g))) = gj
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = g
	gk = c + 32
	lJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cI < gl {
		goto dt
	}
	lM = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = 1
	gn = gl<<(uint(gm)%32) | gm
	m.StepsLeft = b - 1
	cJ = Fn3989(m, lJ, gn)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < cK {
		goto du
	}
	cL = cK
dv:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = gn
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cL + 1
	*(*int32)(unsafe.Add(a, uint32(cJ+cL<<2))) = lM
dw:
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if lP == 1 {
		goto dx
	}
dy:
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if mp == 0 {
		goto dz
	}
dA:
	mu = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(mu)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
cs:
	gh = base.I32_wrap_i64(int64(uint64(iq&4294967296) >> 32))
	goto H
dq:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	m.StepsLeft = b - 1
	lE = Fn2612(m, ax, 12)
	a = m.M
	b = m.StepsLeft
	cF = lE
	goto dp
dr:
	m.StepsLeft = b - 1
	lI = Fn3989(m, lH, cG)
	a = m.M
	b = m.StepsLeft
	gj = lI
	goto ds
dt:
	lK = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cI + 1
	lL = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(lL+cI<<2))) = lK
	goto dw
du:
	gp = cK << 2
	if gp != 0 {
		goto dB
	}
dC:
	lO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cL = lO
	goto dv
dB:
	lN = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, cJ, lN, gp)
	goto dC
dD:
	mv = m.G0
	O = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if O < aD {
		goto dE
	}
	mB = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(mB)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aD + 1
n:
	mC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gT = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gT
	m.StepsLeft = b - 1
	mD = Fn4297(m, mC, c+48, c - -64, c+60, c+72)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(gT)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(cN)
	*(*int32)(unsafe.Add(a, uint32(l0))) = mD
	goto a
dx:
	cM = gh
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if az != 38 {
		goto dG
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if E <= D {
		goto o
	}
	cO = 1
	aA = D + cO
	gr = base.B2i32(E <= aA)
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	gs = 0
	gt = lV | base.B2i32(lW&144 != gs) ^ -1
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(cP+D<<(uint(cO)%32)))))
	if (gr|gt|base.B2i32(gu&64512 != 55296))&cO == gs {
		goto o
	}
	if gu == 38 {
		goto dH
	}
o:
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if lX == 0 {
		goto dI
	}
dJ:
	l4 = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(l4)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
dH:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aA
	if gr == 0 {
		goto dK
	}
	md = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(md)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = E + 1
p:
	m.StepsLeft = b - 1
	Fn4310(m, c+48, l1, c+68)
	a = m.M
	b = m.StepsLeft
	me = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if me == 1 {
		goto dL
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch mg {
	case 0, 4:
		gC = 0
		goto O
	case 1, 2, 3:
		goto dM
	default:
		goto g
	}
dG:
	if az != 93 {
		goto o
	}
	cN = cM & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(cN)
	if cN&h == 0 {
		goto dD
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if lQ == 0 {
		goto dN
	}
dO:
	lU = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(lU)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
dN:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 32
	gq = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(gq)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	lR = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(lR)
	lS = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	lT = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = lT
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = lS - gq
	goto dO
dI:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 30
	lY = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(lY)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	lZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(lZ)
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	l3 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = l3
	gv = -1
	if 65535 < uint32(az) {
		goto dP
	}
	gw = gv
dQ:
	if az == 2097152 {
		goto dR
	}
	gx = gw
dS:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l2 + gx
	goto dJ
dP:
	gw = -2
	goto dQ
dR:
	gx = gv
	goto dS
dK:
	l5 = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(l5) {
		goto dT
	}
	aB = D + 2
	gz = 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(cP+aA<<(uint(gz)%32)))))
	if (base.B2i32(E <= aB)|gt)&gz|base.B2i32(N&64512 != 55296) == 0 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aB
	if N != 38 {
		goto p
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if l9 != 0 {
		goto P
	}
	ma = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(ma)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 31
	mb = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(mb)
P:
	mc = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(mc)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
dT:
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if l6 != 0 {
		goto P
	}
	l7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(l7)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = D
	gy = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = gy
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(gy)
	goto p
dU:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(cP+aB<<1))))
	l8 = base.B2i32(aC&64512 == 56320)
	if aC&64512 == 56320 {
		goto dV
	}
	gA = N
dW:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = gA
	if aC&64512 == 56320 {
		goto dX
	}
	gB = aB
dY:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = gB
	goto p
dV:
	gA = aC + N<<10 - 56613888
	goto dW
dX:
	gB = D + 3
	goto dY
dL:
	mf = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(mf)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
O:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cQ < gD {
		goto dZ
	}
	mk = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ml = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gE = 1
	gF = gD<<(uint(gE)%32) | gE
	m.StepsLeft = b - 1
	cR = Fn11164(m, ml, gF, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < cS {
		goto d0
	}
	cT = cS
d1:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = gF
	*(*int32)(unsafe.Add(a, uint32(g))) = cR
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cT + 1
	*(*int32)(unsafe.Add(a, uint32(cR+cT<<2))) = mk
d2:
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if mo != 0 {
		cM = cM & gC
		goto dF
	}
	goto dy
dM:
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	gC = mh & 1
	goto O
dZ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cQ + 1
	mi = *(*int32)(unsafe.Add(a, uint32(g)))
	mj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(mi+cQ<<2))) = mj
	goto d2
d0:
	gG = cS << 2
	if gG != 0 {
		goto d3
	}
d4:
	mn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cT = mn
	goto d1
d3:
	mm = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, cR, mm, gG)
	goto d4
dz:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	mq = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(mq)
	mr = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(mr)
	gH = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	ms = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	mt = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = mt
	gI = -1
	if 65535 < uint32(gH) {
		goto d5
	}
	gJ = gI
d6:
	if gH == 2097152 {
		goto d7
	}
	gK = gJ
d8:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ms + gK
	goto dA
d5:
	gJ = -2
	goto d6
d7:
	gK = gI
	goto d8
dE:
	mw = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(mv) < uint32(mw) {
		goto d9
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	gQ = 0
	cU = 1
	aE = O + cU
	gR = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(gR+O<<(uint(cU)%32)))))
	if base.B2i32((mz|base.B2i32(mA&144 != gQ))&cU == gQ)|base.B2i32(aD <= aE)|base.B2i32(aF&64512 != 55296) != 0 {
		cV = aF
		cW = aE
		goto Q
	}
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(gR+aE<<1))))
	if gS&64512 != 56320 {
		cV = aF
		cW = aE
		goto Q
	}
	cV = aF<<10 + gS - 56613888
	cW = O + 2
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cV
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cW
	goto n
d9:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if mx != 0 {
		goto n
	}
	gL = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = gL
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(gL)
	my = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(my)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aD
	gM = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	gN = -1
	if 65535 < uint32(gM) {
		goto ea
	}
	gO = gN
eb:
	if gM == 2097152 {
		goto ec
	}
	gP = gO
ed:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = gP + O
	goto n
ea:
	gO = -2
	goto eb
ec:
	gP = gN
	goto ed
at:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b - 1
	mG = Fn2612(m, aG, 12)
	a = m.M
	b = m.StepsLeft
	c0 = mG
	goto as
au:
	m.StepsLeft = b - 1
	mK = Fn3989(m, mJ, c1)
	a = m.M
	b = m.StepsLeft
	gW = mK
	goto av
v:
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(c3)
	c4 = base.I32_wrap_i64(ir)
	if c4 == 0 {
		goto R
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if c5 < gX {
		goto ee
	}
	mM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gY = 1
	gZ = gX<<(uint(gY)%32) | gY
	m.StepsLeft = b - 1
	c6 = Fn11164(m, mM, gZ, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < c7 {
		goto ef
	}
	c8 = c7
eg:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = gZ
	*(*int32)(unsafe.Add(a, uint32(e))) = c6
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(c6+c8<<2))) = c4
R:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gU
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if mP != 1 {
		goto q
	}
	i = d
	j = n
	P = c3
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if g1 != 45 {
		goto ei
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if u <= t {
		goto ej
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	c9 = 0
	g2 = mT | base.B2i32(mU&144 != c9)
	da = 1
	Q = t + da
	g3 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(g3+t<<(uint(da)%32)))))
	if base.B2i32((g2^-1|base.B2i32(u <= Q)|base.B2i32(F&64512 != 55296))&da == c9)|base.B2i32(F != 45) == c9 {
		goto ek
	}
	mY = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(mY) {
		goto el
	}
	if base.B2i32(g2&base.B2i32(Q < u) == 0)|base.B2i32(F&64512 != 55296) != 0 {
		aI = Q
		aJ = F
		goto S
	}
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(g3+Q<<1))))
	if g5&64512 != 56320 {
		aI = Q
		aJ = F
		goto S
	}
	aI = t + 2
	aJ = F<<10 + g5 - 56613888
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aI
	g6 = aI
	db = aJ
em:
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if m0 != 0 {
		goto en
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn4309(m, c+48, l1, c+60, i, j, c+68)
	a = m.M
	b = m.StepsLeft
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if m5 == 1 {
		goto eo
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if m7 != 0 {
		goto ep
	}
	hg = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if uint32(ha) <= uint32(hg) {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 29
	nc = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(nc)
	hh = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(hh)
	nd = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(nd)
	*(*int32)(unsafe.Add(a, uint32(l0))) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	ne = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	nf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = nf
	hj = -1
	if 65535 < uint32(hi) {
		goto er
	}
	hk = hj
es:
	if hi == 2097152 {
		goto et
	}
	hl = hk
eu:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ne + hl
	goto a
aw:
	c3 = base.I32_wrap_i64(int64(uint64(ir&4294967296) >> 32))
	goto v
ee:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c5 + 1
	mL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(mL+c5<<2))) = c4
	goto R
ef:
	g0 = c7 << 2
	if g0 != 0 {
		goto ev
	}
ew:
	mO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c8 = mO
	goto eg
ev:
	mN = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, c6, mN, g0)
	goto ew
q:
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if oj == 0 {
		goto ex
	}
ey:
	oo = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(oo)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
T:
	oi = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(oi)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = h8
	goto q
ej:
	*(*int32)(unsafe.Add(a, uint32(l))) = 2097152
	h8 = u + 1
	goto T
ez:
	nR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if nR == 0 {
		goto eA
	}
eB:
	hM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	nS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if nS != 0 {
		goto eC
	}
	if hM == 0 {
		dK = P
		goto eD
	}
	hN = 1
eE:
	hO = hN | P
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(hO)
	nT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	nU = Fn4279(m, nT, c+32, c+72)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = nU
	hP = c + 48
	nV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dG < hQ {
		goto eF
	}
	nY = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = 1
	hS = hQ<<(uint(hR)%32) | hR
	m.StepsLeft = b - 1
	dH = Fn3989(m, nV, hS)
	a = m.M
	b = m.StepsLeft
	dI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < dI {
		goto eG
	}
	dJ = dI
eH:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hS
	*(*int32)(unsafe.Add(a, uint32(e))) = dH
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dJ + 1
	*(*int32)(unsafe.Add(a, uint32(dH+dJ<<2))) = nY
eI:
	dK = hO
eD:
	n1 = m.G0
	R = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if R < aW {
		goto eJ
	}
	n7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(n7)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aW + 1
r:
	if h&dK == 1 {
		goto eK
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oe = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if oe == 0 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	m.StepsLeft = b - 1
	og = Fn4297(m, h6, c+48, c+79, c+59, c - -64)
	a = m.M
	b = m.StepsLeft
	h7 = og
eM:
	oh = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(oh)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(dK)
	*(*int32)(unsafe.Add(a, uint32(l0))) = h7
	goto a
eN:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	dF = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dF
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(dF)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = t - dF
	h8 = u
	goto T
i:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if nQ != 0 {
		i = aT
		j = aU
		P = aV
		goto eh
	}
	goto q
eq:
	m.StepsLeft = b - 1
	Fn4295(m, l1, i, base.I64_extend_i32_u(ha)|base.I64_extend_i32_u(hg)<<32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 4
	aT = i
	aU = j
	aV = P
	goto i
eO:
	nP = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(nP)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
U:
	aK = hm | P
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(aK)
	nh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if nh == 0 {
		aT = i
		aU = j
		aV = aK
		goto i
	}
	hn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ni = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ni != 0 {
		goto eP
	}
	if hn == 0 {
		dy = i
		dz = j
		dA = aK
		goto eQ
	}
	ho = 1
eR:
	hp = ho | aK
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(hp)
	nj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(nj)))
	nk = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	if uint32(nk) <= 19 {
		goto eS
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if aM == 0 {
		goto V
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	dd = (0-dc)&7 + dc
	de = dd + 20
	nm = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if base.B2i32(uint32(nm) < uint32(de))|base.B2i32(uint32(de) < uint32(dc)) != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = de
	if dd != 0 {
		k = dd
		goto eT
	}
V:
	m.StepsLeft = b - 1
	nn = Fn2611(m, aL, 20)
	a = m.M
	b = m.StepsLeft
	df = nn
eU:
	if df == 0 {
		goto e
	}
	k = df
eT:
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k))) = 25408692
	no = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if no != 0 {
		goto eV
	}
eW:
	np = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if np == 0 {
		goto W
	}
	hq = *(*int32)(unsafe.Add(a, uint32(j)))
	hr = j + 4
	if hq == hr {
		goto W
	}
	aN = hq
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	nq = *(*int32)(unsafe.Add(a, uint32(aO)))
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+28))
	m.StepsLeft = b - 1
	hs = m.T0[nr].(func(*base.Module, int32) int32)(m, aO)
	a = m.M
	b = m.StepsLeft
	ht = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if hs < ht {
		goto eY
	}
	hu = ht
eZ:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hu
	ns = *(*int32)(unsafe.Add(a, uint32(aO)))
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+32))
	m.StepsLeft = b - 1
	hv = m.T0[nt].(func(*base.Module, int32) int32)(m, aO)
	a = m.M
	b = m.StepsLeft
	hw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if hv < hw {
		goto e0
	}
	hx = hv
e1:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if hy != 0 {
		goto e2
	}
	dh = aN
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	nu = *(*int32)(unsafe.Add(a, uint32(di)))
	if dh != nu {
		dh = di
		goto e3
	}
	dj = di
e4:
	if dj != hr {
		aN = dj
		goto eX
	}
W:
	dk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dk < hA {
		goto e5
	}
	nw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hB = 1
	hC = hA<<(uint(hB)%32) | hB
	m.StepsLeft = b - 1
	dl = Fn11164(m, nw, hC, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < dm {
		goto e6
	}
	dn = dm
e7:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hC
	*(*int32)(unsafe.Add(a, uint32(e))) = dl
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dn + 1
	*(*int32)(unsafe.Add(a, uint32(dl+dn<<2))) = k
e8:
	hE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hE
	aP = *(*int32)(unsafe.Add(a, uint32(hE)))
	nz = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	if uint32(nz) <= 11 {
		goto e9
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if aQ == 0 {
		goto X
	}
	do = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dp = (0-do)&7 + do
	dq = dp + 12
	nB = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if base.B2i32(uint32(nB) < uint32(dq))|base.B2i32(uint32(dq) < uint32(do)) != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = dq
	if dp != 0 {
		v = dp
		goto fa
	}
X:
	m.StepsLeft = b - 1
	nC = Fn2611(m, aP, 12)
	a = m.M
	b = m.StepsLeft
	dr = nC
fb:
	if dr == 0 {
		goto fc
	}
	v = dr
fa:
	nD = *(*int32)(unsafe.Add(a, uint32(c+40)))
	ds = *(*int32)(unsafe.Add(a, uint32(c+44)))
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(v))) = dt
	if dt < ds {
		goto fd
	}
	hF = 0
fe:
	*(*int32)(unsafe.Add(a, uint32(v))) = hF
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	hG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(hG)))
	nF = *(*int32)(unsafe.Add(a, uint32(aR)+32))
	if uint32(nF) <= 15 {
		goto ff
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if aS == 0 {
		goto Y
	}
	du = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	dv = (0-du)&7 + du
	dw = dv + 16
	nH = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if base.B2i32(uint32(nH) < uint32(dw))|base.B2i32(uint32(dw) < uint32(du)) != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = dw
	if dv != 0 {
		r = dv
		goto fg
	}
Y:
	m.StepsLeft = b - 1
	nI = Fn2611(m, aR, 16)
	a = m.M
	b = m.StepsLeft
	dx = nI
fh:
	if dx == 0 {
		goto e
	}
	r = dx
fg:
	*(*int32)(unsafe.Add(a, uint32(r))) = r + 4
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = hH
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = hG
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = hH
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = r
	dy = v
	dz = r
	dA = hp
eQ:
	dB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dB < hI {
		goto fi
	}
	nL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hJ = 1
	hK = hI<<(uint(hJ)%32) | hJ
	m.StepsLeft = b - 1
	dC = Fn11164(m, nM, hK, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	dD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < dD {
		goto fj
	}
	dE = dD
fk:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hK
	*(*int32)(unsafe.Add(a, uint32(e))) = dC
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dE + 1
	*(*int32)(unsafe.Add(a, uint32(dC+dE<<2))) = nL
	aT = dy
	aU = dz
	aV = dA
	goto i
fl:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	hm = ng & 1
	goto U
ei:
	if g1 == 93 {
		goto ez
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if mQ == 0 {
		goto fm
	}
fn:
	m.StepsLeft = b - 1
	Fn4309(m, c+48, l1, c+60, i, j, c+68)
	a = m.M
	b = m.StepsLeft
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if mR != 0 {
		goto eO
	}
	mS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	switch mS {
	case 0, 4:
		hm = 0
		goto U
	case 1, 2, 3:
		goto fl
	default:
		goto g
	}
fm:
	is = int64(*(*uint32)(unsafe.Add(a, uint32(c)+68)))
	m.StepsLeft = b - 1
	Fn4295(m, l1, i, is<<32|is)
	a = m.M
	b = m.StepsLeft
	goto fn
ek:
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if mV == 0 {
		goto fo
	}
fp:
	mX = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(mX)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
fo:
	mW = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(mW)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 30
	g4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(g4)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = t - g4
	goto fp
el:
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if mZ == 0 {
		goto eN
	}
	g6 = t
	db = 45
	goto em
en:
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if m1 == 0 {
		goto fq
	}
fr:
	m4 = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(m4)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
fq:
	m2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(m2)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 27
	m3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(m3)
	g7 = -1
	if 65535 < uint32(db) {
		goto fs
	}
	g8 = g7
ft:
	if db == 2097152 {
		goto fu
	}
	g9 = g8
fv:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = g9 + g6
	goto fr
fs:
	g8 = -2
	goto ft
fu:
	g9 = g7
	goto fv
eo:
	m6 = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(m6)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
ep:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 27
	m8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(m8)
	hb = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(hb)
	m9 = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(m9)
	*(*int32)(unsafe.Add(a, uint32(l0))) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	na = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	nb = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = nb
	hd = -1
	if 65535 < uint32(hc) {
		goto fw
	}
	he = hd
fx:
	if hc == 2097152 {
		goto fy
	}
	hf = he
fz:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = na + hf
	goto a
fw:
	he = -2
	goto fx
fy:
	hf = hd
	goto fz
er:
	hk = -2
	goto es
et:
	hl = hj
	goto eu
eP:
	ho = base.B2i32(hn != 0)
	goto eR
eS:
	m.StepsLeft = b - 1
	nl = Fn2612(m, aL, 20)
	a = m.M
	b = m.StepsLeft
	df = nl
	goto eU
eV:
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 8589934593
	goto eW
eY:
	hu = hs
	goto eZ
e0:
	hx = hw
	goto e1
e2:
	dg = hy
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = *(*int32)(unsafe.Add(a, uint32(dg)))
	if hz != 0 {
		dg = hz
		goto fA
	}
	dj = dg
	goto e4
e5:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dk + 1
	nv = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(nv+dk<<2))) = k
	goto e8
e6:
	hD = dm << 2
	if hD != 0 {
		goto fB
	}
fC:
	ny = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dn = ny
	goto e7
fB:
	nx = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, dl, nx, hD)
	goto fC
fc:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	m.StepsLeft = b - 1
	nA = Fn2612(m, aP, 12)
	a = m.M
	b = m.StepsLeft
	dr = nA
	goto fb
fd:
	m.StepsLeft = b - 1
	nE = Fn4037(m, nD, ds)
	a = m.M
	b = m.StepsLeft
	hF = nE
	goto fe
ff:
	m.StepsLeft = b - 1
	nG = Fn2612(m, aR, 16)
	a = m.M
	b = m.StepsLeft
	dx = nG
	goto fh
fi:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dB + 1
	nJ = *(*int32)(unsafe.Add(a, uint32(e)))
	nK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(nJ+dB<<2))) = nK
	aT = dy
	aU = dz
	aV = dA
	goto i
fj:
	hL = dD << 2
	if hL != 0 {
		goto fD
	}
fE:
	nO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dE = nO
	goto fk
fD:
	nN = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, dC, nN, hL)
	goto fE
eA:
	it = int64(*(*uint32)(unsafe.Add(a, uint32(c)+68)))
	m.StepsLeft = b - 1
	Fn4295(m, l1, i, it<<32|it)
	a = m.M
	b = m.StepsLeft
	goto eB
eC:
	hN = base.B2i32(hM != 0)
	goto eE
eF:
	nW = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dG + 1
	nX = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(nX+dG<<2))) = nW
	goto eI
eG:
	hT = dI << 2
	if hT != 0 {
		goto fF
	}
fG:
	n0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dJ = n0
	goto eH
fF:
	nZ = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, dH, nZ, hT)
	goto fG
eJ:
	n2 = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(n1) < uint32(n2) {
		goto fH
	}
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	hZ = 0
	dL = 1
	aX = R + dL
	h0 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(h0+R<<(uint(dL)%32)))))
	if base.B2i32((n5|base.B2i32(n6&144 != hZ))&dL == hZ)|base.B2i32(aW <= aX)|base.B2i32(aY&64512 != 55296) != 0 {
		dM = aY
		dN = aX
		goto Z
	}
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(h0+aX<<1))))
	if h1&64512 != 56320 {
		dM = aY
		dN = aX
		goto Z
	}
	dM = aY<<10 + h1 - 56613888
	dN = R + 2
Z:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = dM
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = dN
	goto r
fH:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if n3 != 0 {
		goto r
	}
	hU = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = hU
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(hU)
	n4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(n4)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aW
	hV = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	hW = -1
	if 65535 < uint32(hV) {
		goto fI
	}
	hX = hW
fJ:
	if hV == 2097152 {
		goto fK
	}
	hY = hX
fL:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = hY + R
	goto r
fI:
	hX = -2
	goto fJ
fK:
	hY = hW
	goto fL
eK:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if n8 == 0 {
		goto fM
	}
fN:
	od = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(od)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
fM:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 32
	n9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(n9)
	oa = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(oa)
	h2 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	ob = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	oc = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = oc
	h3 = -1
	if 65535 < uint32(h2) {
		goto fO
	}
	h4 = h3
fP:
	if h2 == 2097152 {
		goto fQ
	}
	h5 = h4
fR:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ob + h5
	goto fN
fO:
	h4 = -2
	goto fP
fQ:
	h5 = h3
	goto fR
eL:
	m.StepsLeft = b - 1
	of = Fn4154(m, h6, h)
	a = m.M
	b = m.StepsLeft
	h7 = of
	goto eM
ex:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	ok = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(ok)
	ol = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(ol)
	h9 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	om = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	on = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = on
	ia = -1
	if 65535 < uint32(h9) {
		goto fS
	}
	ib = ia
fT:
	if h9 == 2097152 {
		goto fU
	}
	ic = ib
fV:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = om + ic
	goto ey
fS:
	ib = -2
	goto fT
fU:
	ic = ia
	goto fV
}
func Fn4309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bP, c, bQ, Y, aI, aJ, bR, aK, aL, n, A, B, C, aM, aN, aO int32
	var aP, Z, o, f, aQ, bS, bT, bU, aR, aS, aT, aU, aV, aW, p, q int32
	var bV, bW, aX, aY, r, s, aa, i, bX, bY, ab, ac, bZ, ad, aZ, b0 int32
	var b1, b2, a0, a1, a2, b3, b4, b5, a3, ae, D, a4, E, a5, af, ag int32
	var b6, a6, a7, F, b7, b8, G, ah, ai, aj, b9, ca, ak, j, cb, al int32
	var am, cc, a8, an, cd, ao, ce, cf, cg, H, e, ch, ci, a9, ba, cj int32
	var ck, bb, I, cl, cm, J, ap, aq, ar, cn, co, as, g, cp, at, au int32
	var cq, bc, K, t, L, cr, cs, bd, ct, be, bf, bg, bh, cu, cv, bi int32
	var av, N, bj, O, bk, aw, ax, cw, d, cx, cy, cz, bl, cA, cB, cC int32
	var u, v, bm, bn, h, P, bo, bp, bq, cD, br, cE, cF, ay, bs, bt int32
	var bu, cG, bv, cH, cI, w, x, Q, az, bw, cJ, cK, bx, by, aA, aB int32
	var bz, cL, cM, aC, k, l, cN, aD, y, cO, aE, cP, cQ, z, R, cR int32
	var cS, bA, cT, bB, bC, bD, bE, cU, cV, bF, aF, S, bG, T, bH, aG int32
	var aH, cW, bI, cX, U, V, W, X, bJ, cY, bK, bL, cZ, c0, c1, c2 int32
	var c3, c4, c5 int32
	var bM, bN, bO, c6 int64
	bP = m.G0
	c = bP - 144
	m.G0 = c
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	switch bQ - 91 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b - 1
	c2 = Fn4271(m, l1)
	a = m.M
	b = m.StepsLeft
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if c3 == 1 {
		goto u
	}
	c5 = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c5)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = c2
a:
	m.G0 = c + 144
	m.StepsLeft = b
	return
c:
	bJ = 0
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if V&255 == bJ {
		goto v
	}
w:
	bL = W & 1
x:
	m.StepsLeft = b - 1
	Fn4306(m, c+8, l1, U, bJ, l3, l4, cY, bL)
	a = m.M
	b = m.StepsLeft
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if cZ == 1 {
		goto y
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if c1 != 1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	c6 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c6
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	m.StepsLeft = b - 1
	Fn4307(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aI <= Y {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aL = 1
	n = int32(*(*uint16)(unsafe.Add(a, uint32(aK+Y<<(uint(aL)%32)))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	C = B & 144
	aM = 0
	if (A|base.B2i32(C != aM))&aL == aM {
		goto j
	}
	aN = Y + 1
	if base.B2i32(n&64512 != 55296)|base.B2i32(aI <= aN) != 0 {
		goto j
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aK+aN<<1))))
	if aO&64512 != 56320 {
		U = n
		V = C
		W = B
		X = A
		goto c
	}
	U = n<<10 + aO - 56613888
	V = C
	W = B
	X = A
	goto c
z:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	U = 2097152
	V = aJ & -112
	W = aJ
	X = bR
	goto c
j:
	if n != 113 {
		U = n
		V = C
		W = B
		X = A
		goto c
	}
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	o = Z + aP
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = o
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if o < f {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	ac = f + 1
B:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ac
	ad = 2097152
	aZ = ac
C:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if b0 == 0 {
		goto D
	}
E:
	b3 = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(b3)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a6
	a7 = c + 76
	F = *(*int32)(unsafe.Add(a, uint32(a6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if uint32(b7) <= 11 {
		goto F
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if G == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ai = (0-ah)&7 + ah
	aj = ai + 12
	b9 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if base.B2i32(uint32(b9) < uint32(aj))|base.B2i32(uint32(aj) < uint32(ah)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aj
	if ai != 0 {
		j = ai
		goto G
	}
k:
	m.StepsLeft = b - 1
	ca = Fn2611(m, F, 12)
	a = m.M
	b = m.StepsLeft
	ak = ca
H:
	if ak == 0 {
		goto I
	}
	j = ak
G:
	cb = *(*int32)(unsafe.Add(a, uint32(a7)))
	al = *(*int32)(unsafe.Add(a, uint32(c+8)))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am < al {
		goto J
	}
	a8 = 0
K:
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(an)))
	bM = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c + 92
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a7
	cf = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 40
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bM
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if cg != 1 {
		aD = ao
		y = j
		goto l
	}
	H = ao
	e = j
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	switch ch - 124 {
	case 0:
		goto M
	case 1:
		aD = H
		y = e
		goto l
	default:
	}
	m.StepsLeft = b - 1
	d = Fn4271(m, l1)
	a = m.M
	b = m.StepsLeft
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if cx != 0 {
		bI = 0
		goto N
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if cy&1 != 0 {
		goto O
	}
	Q = d
P:
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if az < bw {
		goto Q
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = 1
	by = bw<<(uint(bx)%32) | bx
	m.StepsLeft = b - 1
	aA = Fn11164(m, cK, by, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < aB {
		goto R
	}
	aC = aB
S:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aC + 1
	*(*int32)(unsafe.Add(a, uint32(aA+aC<<2))) = Q
T:
	m.StepsLeft = b - 1
	Fn4273(m, c+8, Q)
	a = m.M
	b = m.StepsLeft
	k = H
	l = e
e:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if cN != 0 {
		H = k
		e = l
		goto L
	}
	aD = k
	y = l
l:
	m.StepsLeft = b - 1
	cO = Fn4301(m, c+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = cO
	aE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if aE == 1 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aE
	cQ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cQ
	m.StepsLeft = b - 1
	Fn4302(m, c+136, l4, c+124, c+132)
	a = m.M
	b = m.StepsLeft
V:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if z < R {
		goto W
	}
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(cW)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = R + 1
h:
	bI = (aD | base.B2i32(aE != 1)) & 1
N:
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(cX)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
X:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = f + 1
	goto d
Y:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	a3 = 0
	ae = 1
	D = i + ae
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(a4+i<<(uint(ae)%32)))))
	if base.B2i32((b4|base.B2i32(b5&144 != a3))&ae == a3)|base.B2i32(f <= D)|base.B2i32(E&64512 != 55296) != 0 {
		af = D
		ag = E
		goto m
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4+D<<1))))
	if a5&64512 != 56320 {
		af = D
		ag = E
		goto m
	}
	af = i + 2
	ag = E<<10 + a5 - 56613888
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = af
	goto d
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	bS = base.B2i32(uint32(aQ) <= uint32(c))
	if bS == 0 {
		goto Z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(aW+o<<1))))
	q = Z + 2
	if f <= q {
		r = p
		s = q
		goto i
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	aX = 0
	if base.B2i32((bV|base.B2i32(bW&144 != aX))&1 == aX)|base.B2i32(p&64512 != 55296) != 0 {
		r = p
		s = q
		goto i
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aW+q<<1))))
	if aY&64512 != 56320 {
		r = p
		s = q
		goto i
	}
	r = p<<10 + aY - 56613888
	s = Z + 3
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = s
	aa = r
	i = s
aa:
	if aa != 123 {
		ad = aa
		aZ = i
		goto C
	}
	if f <= i {
		goto X
	}
	if uint32(aQ) <= uint32(c) {
		goto Y
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bX != 0 {
		goto d
	}
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(bY)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = i - ab
	goto d
Z:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bT == 1 {
		goto ab
	}
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aR
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	aT = -1
	if 65535 < uint32(aS) {
		goto ac
	}
	aU = aT
ad:
	if aS == 2097152 {
		goto ae
	}
	aV = aU
af:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aV + o
	ac = f
	goto B
ab:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aa = bU
	i = o
	goto aa
ac:
	aU = -2
	goto ad
ae:
	aV = aT
	goto af
D:
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 8
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(b2)
	a0 = -1
	if 65535 < uint32(ad) {
		goto ag
	}
	a1 = a0
ah:
	if ad == 2097152 {
		goto ai
	}
	a2 = a1
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = a2 + aZ
	goto E
ag:
	a1 = -2
	goto ah
ai:
	a2 = a0
	goto aj
I:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	b8 = Fn2612(m, F, 12)
	a = m.M
	b = m.StepsLeft
	ak = b8
	goto H
J:
	m.StepsLeft = b - 1
	cc = Fn3989(m, cb, al)
	a = m.M
	b = m.StepsLeft
	a8 = cc
	goto K
M:
	m.StepsLeft = b - 1
	ci = Fn4301(m, c+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ci
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = base.B2i32(a9 != 1)
	if ba == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = a9
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ck
	m.StepsLeft = b - 1
	Fn4302(m, c+136, l4, c+124, c+132)
	a = m.M
	b = m.StepsLeft
al:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bb
	I = *(*int32)(unsafe.Add(a, uint32(bb)))
	cl = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if uint32(cl) <= 11 {
		goto am
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J == 0 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aq = (0-ap)&7 + ap
	ar = aq + 12
	cn = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if base.B2i32(uint32(cn) < uint32(ar))|base.B2i32(uint32(ar) < uint32(ap)) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ar
	if aq != 0 {
		g = aq
		goto an
	}
n:
	m.StepsLeft = b - 1
	co = Fn2611(m, I, 12)
	a = m.M
	b = m.StepsLeft
	as = co
ao:
	if as == 0 {
		goto ap
	}
	g = as
an:
	cp = *(*int32)(unsafe.Add(a, uint32(c+124)))
	at = *(*int32)(unsafe.Add(a, uint32(c+136)))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au < at {
		goto aq
	}
	bc = 0
ar:
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	K = H | ba
	t = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if t < L {
		goto as
	}
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(cw)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = L + 1
	k = K
	l = g
	goto e
ak:
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(cj))))
	m.StepsLeft = b - 1
	Fn4295(m, l1, l3, bN<<32|bN)
	a = m.M
	b = m.StepsLeft
	goto al
ap:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	cm = Fn2612(m, I, 12)
	a = m.M
	b = m.StepsLeft
	as = cm
	goto ao
aq:
	m.StepsLeft = b - 1
	cq = Fn3989(m, cp, at)
	a = m.M
	b = m.StepsLeft
	bc = cq
	goto ar
as:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(cr) {
		goto at
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	bi = 0
	av = 1
	N = t + av
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(bj+t<<(uint(av)%32)))))
	if base.B2i32((cu|base.B2i32(cv&144 != bi))&av == bi)|base.B2i32(L <= N)|base.B2i32(O&64512 != 55296) != 0 {
		aw = N
		ax = O
		goto o
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj+N<<1))))
	if bk&64512 != 56320 {
		aw = N
		ax = O
		goto o
	}
	aw = t + 2
	ax = O<<10 + bk - 56613888
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aw
	k = K
	l = g
	goto e
at:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if cs != 0 {
		k = K
		l = g
		goto e
	}
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bd
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(bd)
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(ct)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = L
	be = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	bf = -1
	if 65535 < uint32(be) {
		goto au
	}
	bg = bf
av:
	if be == 2097152 {
		goto aw
	}
	bh = bg
ax:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bh + t
	k = K
	l = g
	goto e
au:
	bg = -2
	goto av
aw:
	bh = bf
	goto ax
O:
	if uint32(d) <= 55295 {
		goto ay
	}
	if uint32(d) <= 65535 {
		goto az
	}
	if 1114111 < uint32(d) {
		u = 3596
		goto f
	}
	if 919551 < uint32(d) {
		u = 13540
		goto f
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[21]))))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+cB<<1)+uint32(_consts[22]))))
	u = d&31 + cC<<2
f:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[22]))))
	if v&8 == 0 {
		goto aA
	}
	bm = int32(uint32(v)>>3) & 8190
	bn = int32(*(*int16)(unsafe.Add(a, uint32(bm)+uint32(_consts[23]))))
	if 0 <= bn {
		goto aB
	}
	if d == 73 {
		goto aC
	}
	if d == 304 {
		w = d
		goto b
	}
aB:
	h = bn & 65535
	if h&512 != 0 {
		w = d
		goto b
	}
	P = bm + 25593970
	if h&16 != 0 {
		goto aD
	}
	bo = 0
aE:
	if bo == 0 {
		goto aF
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[24]))))
	bq = 0
	if h&256 == bq {
		goto aG
	}
	br = P + bp<<2
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(br)+2)))
	ay = cE<<16 | cF
aH:
	if h&1024 != 0 {
		goto aI
	}
	bs = ay
aJ:
	x = d + bs
g:
	Q = x
	goto P
b:
	x = w
	goto g
ay:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[22]))))
	u = d&31 + cz<<2
	goto f
az:
	if uint32(d) < 56320 {
		goto aK
	}
	bl = 0
aL:
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+bl)+uint32(_consts[22]))))
	u = d&31 + cA<<2
	goto f
aK:
	bl = 640
	goto aL
aA:
	if v&2 == 0 {
		w = d
		goto b
	}
	x = d + base.I32_extend16_s(v)>>7
	goto g
aC:
	x = 105
	goto g
p:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(bt)%32))^int64(int32(-1)))&h)+uint32(_consts[24]))))
	if h&256 == 0 {
		goto aM
	}
	bv = P + bu<<2
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(bv)+2)))
	w = cH<<16 | cI
	goto b
aN:
	if h&1 == 0 {
		w = d
		goto b
	}
	bt = 0
	goto p
aD:
	bo = v & 2
	goto aE
aF:
	if h&2 == 0 {
		goto aN
	}
	bt = 1
	goto p
aG:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(P+bp<<1))))
	ay = cD
	goto aH
aI:
	bs = bq - ay
	goto aJ
aM:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(P+bu<<1))))
	x = cG
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(cJ+az<<2))) = Q
	goto T
R:
	bz = aB << 2
	if bz != 0 {
		goto aO
	}
aP:
	cM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = cM
	goto S
aO:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, aA, cL, bz)
	goto aP
U:
	cP = *(*int32)(unsafe.Add(a, uint32(y)))
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(cP))))
	m.StepsLeft = b - 1
	Fn4295(m, l1, l3, bO<<32|bO)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(cR) {
		goto aQ
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	bF = 0
	aF = 1
	S = z + aF
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(bG+z<<(uint(aF)%32)))))
	if base.B2i32((cU|base.B2i32(cV&144 != bF))&aF == bF)|base.B2i32(R <= S)|base.B2i32(T&64512 != 55296) != 0 {
		aG = S
		aH = T
		goto q
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(bG+S<<1))))
	if bH&64512 != 56320 {
		aG = S
		aH = T
		goto q
	}
	aG = z + 2
	aH = T<<10 + bH - 56613888
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = aH
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aG
	goto h
aQ:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if cS != 0 {
		goto h
	}
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bA
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(bA)
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(cT)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = R
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	bC = -1
	if 65535 < uint32(bB) {
		goto aR
	}
	bD = bC
aS:
	if bB == 2097152 {
		goto aT
	}
	bE = bD
aU:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bE + z
	goto h
aR:
	bD = -2
	goto aS
aT:
	bE = bC
	goto aU
v:
	bK = 0
	if X&1 == bK {
		bL = bK
		goto x
	}
	goto w
y:
	c0 = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c0)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
u:
	c4 = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c4)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn4310(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4309(m, c, l1, l2, f, e, c+12)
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
	*(*int32)(unsafe.Add(a, _consts[0])) = L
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
	*(*int32)(unsafe.Add(a, _consts[0])) = K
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
func Fn5613(m *base.Module, l0 int32) {
	var j uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ic, q7, v, id, q8, ie, q9, ig, ih, ii, ra, ij, rb, ik, bO, il int32
	var rc, im, rd, in, io, ip, re, iq, rf, ir, dp, is, rg, it, rh, iu int32
	var dq, bP, ri, rj, rk, d, rl, bQ, bl, rm, rn, iv, dr, iw, ds, ix int32
	var dt, iy, iz, ro, rp, iA, iB, iC, a0, iD, rq, rr, iE, rs, rt, iF int32
	var ru, rv, iG, rw, rx, iH, ry, rz, a1, rA, A, iI, rB, rC, iJ, rD int32
	var rE, rF, rG, du, rH, rI, dv, rJ, dw, rK, rL, rM, rN, rO, iK, rP int32
	var rQ, rR, q, iL, iM, iN, bm, rS, rT, bR, iO, dx, iP, bn, iQ, iR int32
	var iS, bS, iT, ao, rU, iU, rV, iV, rW, rX, rY, iW, rZ, dy, iX, dz int32
	var r0, r1, r2, iY, iZ, i0, i1, r3, L, r4, r5, i2, dA, dB, r6, i3 int32
	var bT, i4, r7, i5, r8, dC, i6, i7, r9, sa, sb, i8, i9, ja, sc, N int32
	var sd, se, jb, dD, dE, sf, jc, O, dF, bU, jd, sg, je, jf, bV, sh int32
	var jg, jh, ji, jj, dG, dH, dI, dJ, dK, si, dL, bW, sj, dM, dN, sk int32
	var jk, jl, dO, sl, sm, sn, so, jm, sp, jn, sq, w, sr, jo, jp, jq int32
	var C, ss, B, dP, jr, dQ, x, js, st, su, sv, sw, sx, jt, sy, ju int32
	var jv, sz, sA, jw, sB, dR, jx, jy, a2, dS, jz, sC, sD, sE, dT, bo int32
	var bp, jA, jB, jC, sF, jD, a3, dU, jE, bX, sG, dV, jF, sH, sI, jG int32
	var sJ, dW, sK, jH, jI, jJ, sL, jK, a4, dX, jL, bY, sM, dY, jM, sN int32
	var sO, jN, sP, dZ, jO, jP, sQ, sR, d0, jQ, d1, jR, jS, jT, jU, jV int32
	var d2, d3, d4, sS, sT, sU, sV, d5, jW, jX, sW, P, sX, sY, jY, d6 int32
	var d7, sZ, jZ, j0, j1, j2, j3, a5, d8, j4, s0, s1, s2, d9, bq, br int32
	var j5, j6, j7, s3, j8, a6, ea, j9, bZ, s4, eb, ka, s5, s6, kb, s7 int32
	var ec, s8, kc, kd, ke, s9, kf, a7, ed, kg, b0, ta, ee, kh, tb, tc int32
	var ki, td, ef, kj, kk, te, tf, eg, kl, eh, Q, ei, b1, km, tg, kn int32
	var ko, b2, th, kp, kq, kr, ks, ej, ek, el, em, en, ti, eo, b3, tj int32
	var ep, eq, tk, kt, ku, er, tl, tm, tn, to, kv, tp, kw, kx, tq, e int32
	var ky, kz, kA, tr, R, es, b4, kB, ts, kC, kD, b5, tt, kE, kF, kG int32
	var kH, et, eu, ev, ew, ex, tu, ey, b6, tv, ez, eA, tw, eB, kI, tx int32
	var ty, tz, tA, kJ, tB, kK, kL, kM, kN, tC, S, eC, b7, kO, tD, kP int32
	var kQ, b8, tE, kR, kS, kT, kU, eD, eE, eF, eG, eH, tF, eI, b9, tG int32
	var eJ, eK, tH, kV, eL, kW, tI, tJ, tK, tL, kX, tM, kY, tN, tO, tP int32
	var tQ, kZ, tR, tS, tT, o, D, tU, bs, tV, y, k0, tW, tX, tY, tZ int32
	var t0, k1, t1, k2, k3, t2, t3, k4, t, t4, t5, k5, t6, eM, k6, t7 int32
	var t8, eN, k7, t9, ua, eO, k8, k9, la, lb, ub, uc, ud, eP, ue, uf int32
	var lc, ca, ld, eQ, ug, a8, cb, uh, eR, ui, uj, uk, ul, um, un, uo int32
	var up, uq, le, p, cc, lf, lg, ur, eS, eT, lh, li, lj, lk, us, ut int32
	var uu, uv, uw, ux, uy, eU, uz, l, cd, eV, ap, aq, uA, uB, uC, uD int32
	var ll, lm, uE, uF, uG, uH, uI, uJ, uK, ln, lo, uL, lp, lq, lr, bt int32
	var eW, eX, ce, uM, ls, lt, uN, uO, eY, uP, uQ, uR, lu, uS, cf, uT int32
	var uU, cg, uV, uW, ch, uX, uY, ci, uZ, eZ, lv, u0, lw, lx, e0, ar int32
	var e1, u1, as, u2, u3, u4, e2, ly, e3, at, e4, u5, au, u6, u7, u8 int32
	var e5, lz, e6, av, e7, u9, aw, va, vb, vc, e8, lA, e9, ax, fa, vd int32
	var ay, ve, vf, vg, fb, lB, fc, az, fd, vh, aA, vi, vj, vk, fe, lC int32
	var ff, aB, fg, vl, aC, vm, vn, vo, fh, lD, fi, aD, fj, vp, aE, vq int32
	var vr, vs, fk, lE, fl, aF, fm, vt, aG, vu, vv, vw, fn, lF, fo, aH int32
	var fp, vx, aI, vy, vz, vA, fq, lG, fr, aJ, fs, vB, aK, vC, vD, vE int32
	var ft, lH, fu, aL, fv, vF, aM, vG, vH, vI, fw, lI, fx, aN, fy, vJ int32
	var aO, vK, vL, vM, fz, lJ, fA, aP, fB, vN, aQ, vO, vP, vQ, fC, lK int32
	var fD, aR, fE, vR, aS, vS, vT, vU, fF, cj, vV, lL, vW, fG, lM, bu int32
	var ck, aT, fH, fI, vX, lN, vY, lO, cl, cm, lP, vZ, aU, bv, v0, v1 int32
	var lQ, v2, v3, v4, lR, v5, v6, v7, v8, v9, wa, wb, aV, bw, wc, wd int32
	var lS, we, wf, wg, lT, wh, wi, wj, wk, wl, wm, wn, lU, wo, lV, wp int32
	var wq, cn, lW, wr, ws, wt, lX, fJ, co, lY, wu, lZ, cp, wv, fK, fL int32
	var l1, ae, fM, ww, l2, wx, l3, cq, cr, l4, wy, a9, cs, wz, fN, wA int32
	var wB, wC, wD, wE, wF, wG, wH, wI, ba, ct, wJ, fO, wK, wL, wM, wN int32
	var wO, wP, wQ, wR, wS, l5, l6, wT, wU, wV, T, fP, wW, l7, wX, l8 int32
	var cu, cv, l9, wY, bb, cw, wZ, fQ, w0, w1, w2, w3, w4, w5, w6, w7 int32
	var w8, bc, cx, w9, fR, xa, xb, xc, xd, xe, xf, xg, xh, xi, ma, mb int32
	var xj, xk, xl, U, fS, xm, mc, xn, md, cy, cz, me, xo, bd, cA, xp int32
	var fT, xq, xr, xs, xt, xu, xv, xw, xx, xy, be, cB, xz, fU, xA, xB int32
	var xC, xD, xE, xF, xG, xH, xI, mf, mg, xJ, xK, xL, fV, mh, xM, fW int32
	var fX, xN, mi, cC, mj, xO, fY, fZ, mk, ml, xP, mm, xQ, xR, xS, mn int32
	var f0, mo, f1, mp, mq, cD, mr, ms, xT, xU, mt, mu, mv, I, mw, cE int32
	var xV, xW, xX, xY, xZ, x0, x1, x2, mx, my, x3, mz, x4, x5, x6, x7 int32
	var af, f2, x8, mA, x9, mB, cF, ya, mC, f3, mD, f4, mE, f5, mF, yb int32
	var mG, mH, mI, mJ, J, yc, ag, yd, ye, yf, yg, yh, yi, yj, mK, yk int32
	var yl, mL, mM, ym, c, cG, yn, mN, E, yo, yp, yq, yr, ys, cH, yt int32
	var yu, f6, yv, yw, yx, bf, yy, yz, mO, mP, f7, cI, mQ, yA, yB, mR int32
	var mS, f8, mT, f9, yC, mU, yD, mV, mW, mX, yE, V, ga, cJ, mY, yF int32
	var mZ, m0, cK, yG, m1, m2, m3, m4, gb, gc, gd, ge, gf, yH, gg, cL int32
	var yI, gh, gi, yJ, gj, m5, yK, yL, yM, yN, m6, yO, m7, m8, m9, na int32
	var yP, W, gk, cM, nb, yQ, nc, nd, cN, yR, ne, nf, ng, nh, gl, gm int32
	var gn, gp, gq, yS, gr, cO, yT, gs, gt, yU, ni, gu, nj, yV, yW, yX int32
	var yY, nk, yZ, nl, nm, nn, no, y0, X, gv, cP, np, y1, nq, nr, cQ int32
	var y2, ns, nt, nu, nv, gw, gx, gy, gz, gA, y3, gB, cR, y4, gC, gD int32
	var y5, nw, gE, nx, y6, y7, y8, y9, ny, za, nz, nA, nB, nC, zb, Y int32
	var gF, cS, nD, zc, nE, nF, cT, zd, nG, nH, nI, nJ, gG, gH, gI, gJ int32
	var gK, ze, gL, cU, zf, gM, gN, zg, nK, gO, nL, zh, zi, zj, zk, nM int32
	var zl, nN, zm, nO, nP, nQ, zn, Z, gP, cV, nR, zo, nS, nT, cW, zp int32
	var nU, nV, nW, nX, gQ, gR, gS, gT, gU, zq, gV, cX, zr, gW, gX, zs int32
	var nY, gY, nZ, zt, zu, zv, zw, n0, zx, n1, n2, zy, n3, n4, n5, zz int32
	var aa, gZ, cY, n6, zA, n7, n8, cZ, zB, n9, oa, ob, oc, g0, g1, g2 int32
	var g3, g4, zC, g5, c0, zD, g6, g7, zE, od, g8, oe, zF, zG, zH, zI int32
	var of, zJ, og, oh, zK, oi, oj, ok, g9, zL, zM, ol, zN, ab, ha, c1 int32
	var om, zO, on, oo, c2, zP, op, oq, or, os, hb, hc, hd, he, hf, zQ int32
	var hg, c3, zR, hh, hi, zS, ot, hj, ou, zT, zU, zV, zW, ov, zX, ow int32
	var ox, zY, oy, oz, bx, K, g, r, oA, oB, hk, oC, oD, oE, oF, oG int32
	var zZ, z0, z1, z2, z3, z4, z5, z6, z7, z8, z9, Aa, Ab, Ac, Ad, c4 int32
	var oH, Ae, Af, oI, oJ, hl, Ag, hm, Ah, hn, Ai, ah, ho, F, oK, by int32
	var oL, Aj, Ak, Al, Am, An, Ao, Ap, Aq, Ar, As, At, Au, Av, ai, hp int32
	var G, oM, bz, oN, Aw, Ax, Ay, Az, AA, AB, AC, AD, AE, AF, AG, AH int32
	var oO, AI, hq, c5, oP, AJ, oQ, oR, c6, AK, oS, oT, oU, oV, hr, hs int32
	var ht, oW, hu, AL, hv, c7, AM, hw, hx, AN, oX, oY, bA, hy, AO, hz int32
	var oZ, o0, bg, AP, hA, o1, c8, hB, AQ, o2, AR, AS, hC, o3, AT, ac int32
	var hD, o4, AU, AV, AW, c9, AX, o5, o6, hE, o7, hF, AY, bh, o8, AZ int32
	var A0, A1, o9, A2, A3, A4, pa, A5, A6, pb, pc, A7, pd, A8, pe, A9 int32
	var hG, H, pf, bB, pg, Ba, Bb, Bc, Bd, Be, Bf, Bg, Bh, Bi, Bj, Bk int32
	var Bl, Bm, ph, pi, Bn, f, Bo, da, Bp, aj, pj, Bq, Br, pk, Bs, hH int32
	var pl, Bt, pm, Bu, pn, hI, hJ, po, pp, Bv, Bw, Bx, pq, By, db, pr int32
	var Bz, BA, BB, BC, BD, BE, i, dc, BF, dd, BG, ak, ps, BH, BI, pt int32
	var BJ, hK, pu, BK, BL, BM, de, pv, pw, BN, px, BO, df, py, BP, BQ int32
	var BR, BS, al, BT, am, BU, h, z, pz, k, BV, bC, BW, bD, pA, pB int32
	var pC, BX, pD, BY, BZ, B0, B1, bE, bF, pE, pF, pG, B2, pH, B3, B4 int32
	var B5, B6, bG, bH, pI, pJ, pK, B7, pL, B8, B9, Ca, aW, pM, aX, pN int32
	var aY, pO, hL, pP, dg, s, Cb, pQ, Cc, hM, pR, bI, pS, pT, bi, pU int32
	var Cd, Ce, Cf, Cg, pV, hN, pW, Ch, Ci, pX, Cj, hO, pY, pZ, bj, p0 int32
	var Ck, Cl, Cm, Cn, p1, hP, p2, Co, Cp, p3, p4, p5, Cq, hQ, u, p6 int32
	var bk, n, Cr, Cs, p7, Ct, p8, Cu, hR, Cv, Cw, Cx, dh, p9, Cy, qa int32
	var Cz, hS, CA, CB, qb, CC, di, hT, CD, CE, CF, dj, hU, CG, CH, CI int32
	var dk, hV, CJ, CK, qc, qd, qe, qf, qg, hW, qh, CL, hX, aZ, bJ, CM int32
	var CN, qi, CO, CP, CQ, qj, CR, CS, CT, CU, CV, CW, CX, qk, CY, hY int32
	var ql, qm, hZ, CZ, dl, C0, qn, C1, C2, qo, C3, C4, qp, C5, C6, C7 int32
	var C8, h0, C9, Da, qq, Db, qr, Dc, Dd, qs, De, Df, qt, Dg, Dh, Di int32
	var Dj, h1, Dk, Dl, qu, Dm int32
	var Dn, Do, Dp, Dq, Dr, qv, h2, qw, qx, Ds, qy, qz, bK, h3, qA, qB int64
	var qC, qD, h4, qE, qF, Dt, qG, qH, bL, h5, qI, qJ, qK, qL, h6, qM int64
	var qN, Du, qO, qP, bM, h7, qQ, qR, qS, qT, Dv, Dw, qU, Dx, Dy, an int64
	var ad, dm, qV, Dz, DA, qW, DB, DC, qX, DD, DE, qY, DF, DG, qZ, DH int64
	var DI, q0, DJ, DK, dn, DL, q1, DM, h8, DN, q2, DO int64
	var q3, h9, q4, ia, q5, ib, q6, bN, do, DP float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rk, rn, ry, rY, sj, su, sv, sw, sx, sy, sz, sG, sM, s4, ta, tj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tr, tv, tC, tG, tO, tQ, tX, tY, tZ, t0, t1, t2, vV, wt, xP, x5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ya, yk, yq, ys, yz, yD, yE, yI, yP, yT, y0, y4, zb, zf, zn, zr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zz, zD, zR, zY, AI, AM, AN, AW, A1, A4, A6, A9, BC, BR, C9, Db
	_, _ = Dk, Dm
	ic = 0
	q7 = m.G0
	v = q7 - 48
	m.G0 = v
	id = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	if id != 0 {
		goto a1
	}
	ig = ic
a2:
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = 0
	m.StepsLeft = b - 1
	Fn1062(m, ig)
	a = m.M
	b = m.StepsLeft
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = ih
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25]))) = ih
	Dn = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[28]))) = Dn&-256 + 286
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	if ii != 0 {
		goto a3
	}
	ik = ic
a4:
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[30]))) = 0
	m.StepsLeft = b - 1
	Fn1062(m, ik)
	a = m.M
	b = m.StepsLeft
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = bO
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29]))) = bO
	Do = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))) = Do&-256 + 286
	il = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33])))
	if il != 0 {
		goto a5
	}
	in = bO
a6:
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = 0
	m.StepsLeft = b - 1
	Fn1062(m, in)
	a = m.M
	b = m.StepsLeft
	io = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))) = io
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))) = io
	Dp = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))) = Dp&-256 + 286
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37])))
	if ip != 0 {
		goto a7
	}
	ir = bO
a8:
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[38]))) = 0
	m.StepsLeft = b - 1
	Fn1062(m, ir)
	a = m.M
	b = m.StepsLeft
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39]))) = dp
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))) = dp
	Dq = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[40]))) = Dq&-256 + 286
	is = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	if is != 0 {
		goto a9
	}
	iu = dp
ba:
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = 0
	m.StepsLeft = b - 1
	Fn1062(m, iu)
	a = m.M
	b = m.StepsLeft
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = dq
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))) = dq
	Dr = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = Dr&-256 + 286
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+748))
	*(*int32)(unsafe.Add(a, uint32(l0)+748)) = dq
	if bP != 0 {
		goto bb
	}
bc:
	d = l0 + 832
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4016)))
	if rl == 1 {
		goto bd
	}
be:
	ym = m.G0
	c = ym - 144
	m.G0 = c
	cG = l0 + 5824
	yn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45])))
	if yn != 0 {
		goto bf
	}
bg:
	qV = 0
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = qV
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = qV
	mV = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = mV
	mW = c + 136
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = mW
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4294967296
	m.StepsLeft = b - 1
	mX = Fn1044(m, mV)
	a = m.M
	b = m.StepsLeft
	if mX == 0 {
		goto bh
	}
	al = mX
b:
	BT = m.G1
	*(*int32)(unsafe.Add(a, uint32(BT+40))) = al
bi:
	qn = 8530256
	C1 = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(C1+40)))
	m.StepsLeft = b - 1
	qo = Fn927(m, C2)
	a = m.M
	b = m.StepsLeft
	C3 = *(*int32)(unsafe.Add(a, _consts[46]))
	if C3 < 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	C4 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	qp = C4
bk:
	C5 = *(*int32)(unsafe.Add(a, _consts[47]))
	C6 = *(*int32)(unsafe.Add(a, _consts[48]))
	C7 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if C7 == 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	C8 = Fn1018(m, qn)
	a = m.M
	b = m.StepsLeft
	h0 = 25925896
	m.StepsLeft = b - 1
	C9 = Fn985(m, qn, C8, 1, h0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, h0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, h0)
	a = m.M
	b = m.StepsLeft
bl:
	m.StepsLeft = b - 1
	Da = Fn1018(m, qo)
	a = m.M
	b = m.StepsLeft
	qq = 25925896
	m.StepsLeft = b - 1
	Db = Fn985(m, qo, Da, 1, qq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, qq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[48])) = C6
	*(*int32)(unsafe.Add(a, _consts[47])) = C5
	if base.B2i32(qp == 0) == 0 {
		goto bm
	}
bn:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[28]))))
	ie = int32(4) << (uint(32-q8) % 32)
	if ie != 0 {
		goto bo
	}
bp:
	q9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	ig = q9
	goto a2
bo:
	base.MemoryFill(m, id, int32(0), ie)
	goto bp
a3:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))))
	ij = int32(4) << (uint(32-ra) % 32)
	if ij != 0 {
		goto bq
	}
br:
	rb = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	ik = rb
	goto a4
bq:
	base.MemoryFill(m, ii, int32(0), ij)
	goto br
a5:
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	im = int32(4) << (uint(32-rc) % 32)
	if im != 0 {
		goto bs
	}
bt:
	rd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33])))
	in = rd
	goto a6
bs:
	base.MemoryFill(m, il, int32(0), im)
	goto bt
a7:
	re = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[40]))))
	iq = int32(4) << (uint(32-re) % 32)
	if iq != 0 {
		goto bu
	}
bv:
	rf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37])))
	ir = rf
	goto a8
bu:
	base.MemoryFill(m, ip, int32(0), iq)
	goto bv
a9:
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))))
	it = int32(4) << (uint(32-rg) % 32)
	if it != 0 {
		goto bw
	}
bx:
	rh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	iu = rh
	goto ba
bw:
	base.MemoryFill(m, is, int32(0), it)
	goto bx
bb:
	ri = *(*int32)(unsafe.Add(a, uint32(bP)))
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	m.StepsLeft = b - 1
	rk = m.T0[rj].(func(*base.Module, int32) int32)(m, bP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
	goto bc
aa:
	qr = 8530192
	Dc = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(Dc+40)))
	m.StepsLeft = b - 1
	qs = Fn927(m, Dd)
	a = m.M
	b = m.StepsLeft
	De = *(*int32)(unsafe.Add(a, _consts[46]))
	if De < 0 {
		goto by
	}
	m.StepsLeft = b - 1
	Df = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	qt = Df
bz:
	Dg = *(*int32)(unsafe.Add(a, _consts[47]))
	Dh = *(*int32)(unsafe.Add(a, _consts[48]))
	Di = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if Di == 0 {
		goto bA
	}
	m.StepsLeft = b - 1
	Dj = Fn1018(m, qr)
	a = m.M
	b = m.StepsLeft
	h1 = 25925896
	m.StepsLeft = b - 1
	Dk = Fn985(m, qr, Dj, 1, h1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, h1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, h1)
	a = m.M
	b = m.StepsLeft
bA:
	m.StepsLeft = b - 1
	Dl = Fn1018(m, qs)
	a = m.M
	b = m.StepsLeft
	qu = 25925896
	m.StepsLeft = b - 1
	Dm = Fn985(m, qs, Dl, 1, qu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, qu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[48])) = Dh
	*(*int32)(unsafe.Add(a, _consts[47])) = Dg
	if base.B2i32(qt == 0) == 0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
q:
	C0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(C0+40))) = dl
	goto aa
t:
	CZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(CZ+40))) = hZ
	goto bi
bd:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bl = *(*int32)(unsafe.Add(a, uint32(bQ)+112))
	rm = *(*int32)(unsafe.Add(a, uint32(bl)+4092))
	if rm != 0 {
		goto bD
	}
bE:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = 0
	if dw != 0 {
		goto bF
	}
bG:
	rM = 3
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(rM)
	rN = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	*(*int32)(unsafe.Add(a, uint32(v))) = l0
	rO = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	iK = 0
	if base.B2i32(rO == iK)|rN&1 == iK {
		goto bH
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(v))) = l0
	rQ = 3
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(rQ)
	m.StepsLeft = b - 1
	Fn6653(m, v)
	a = m.M
	b = m.StepsLeft
	rR = m.G0
	q = rR - 32
	m.G0 = q
	iL = 25954296
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = iL
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 4294967296
	iM = q + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = iM
	m.StepsLeft = b - 1
	iN = Fn1044(m, iL)
	a = m.M
	b = m.StepsLeft
	if iN == 0 {
		goto bJ
	}
	hZ = iN
	goto t
bD:
	rn = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bl)+4020)), base.Ui32(int32(1))))
	iv = *(*int32)(unsafe.Add(a, uint32(bl)+944))
	if iv == 0 {
		goto ab
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bl)+940))
	iw = iv << 2
	ds = iw - 4
	ix = 12
	if ds&ix != ix {
		goto bK
	}
	iC = dr
bL:
	if uint32(ds) < 12 {
		goto ab
	}
	a0 = iC
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iD = *(*int32)(unsafe.Add(a, uint32(a0)))
	rq = *(*int32)(unsafe.Add(a, uint32(iD)+12))
	if rq != 0 {
		goto bN
	}
bO:
	iE = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	rs = *(*int32)(unsafe.Add(a, uint32(iE)+12))
	if rs != 0 {
		goto bP
	}
bQ:
	iF = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	ru = *(*int32)(unsafe.Add(a, uint32(iF)+12))
	if ru != 0 {
		goto bR
	}
bS:
	iG = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	rw = *(*int32)(unsafe.Add(a, uint32(iG)+12))
	if rw != 0 {
		goto bT
	}
bU:
	iH = a0 + 16
	if iH != dr+iw {
		a0 = iH
		goto bM
	}
ab:
	ry = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bl)+4020)), base.Ui32(int32(1))))
	rz = *(*int32)(unsafe.Add(a, uint32(bQ)+112))
	a1 = rz + 832
	rA = m.G0
	A = rA - 48
	m.G0 = A
	iI = *(*int32)(unsafe.Add(a, uint32(a1)+3252))
	if base.B2i32(iI == 4)|base.B2i32(iI == 35) == 0 {
		goto bV
	}
bW:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = dv
	rJ = 2
	*(*uint8)(unsafe.Add(a, uint32(A)+32)) = uint8(rJ)
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = dv
	*(*int64)(unsafe.Add(a, uint32(A))) = 9223372036854775807
	m.StepsLeft = b - 1
	Fn3488(m, a1, dv, A, 25)
	a = m.M
	b = m.StepsLeft
bX:
	m.G0 = A + 48
	goto bE
bK:
	dt = dr
	iy = 0 - (int32(uint32(ds)>>2)+1)&3
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = *(*int32)(unsafe.Add(a, uint32(dt)))
	ro = *(*int32)(unsafe.Add(a, uint32(iz)+12))
	if ro != 0 {
		goto bZ
	}
b0:
	iA = dt + 4
	iB = iy + 1
	if iB != 0 {
		dt = iA
		iy = iB
		goto bY
	}
	iC = iA
	goto bL
bZ:
	rp = 1
	*(*uint8)(unsafe.Add(a, uint32(iz)+2316)) = uint8(rp)
	goto b0
bN:
	rr = 1
	*(*uint8)(unsafe.Add(a, uint32(iD)+2316)) = uint8(rr)
	goto bO
bP:
	rt = 1
	*(*uint8)(unsafe.Add(a, uint32(iE)+2316)) = uint8(rt)
	goto bQ
bR:
	rv = 1
	*(*uint8)(unsafe.Add(a, uint32(iF)+2316)) = uint8(rv)
	goto bS
bT:
	rx = 1
	*(*uint8)(unsafe.Add(a, uint32(iG)+2316)) = uint8(rx)
	goto bU
b1:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8615565
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612407
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	rB = *(*int32)(unsafe.Add(a, uint32(a1)+3260))
	if rB != 6 {
		rI = 0
		*(*uint8)(unsafe.Add(a, uint32(a1)+3238)) = uint8(rI)
		goto bW
	}
	rC = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(rC+172)))
	rD = *(*int32)(unsafe.Add(a, uint32(a1)))
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+68))
	if iJ != rE {
		goto b2
	}
	rF = *(*int32)(unsafe.Add(a, uint32(iJ)+112))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+968))
	if rG != 0 {
		goto b1
	}
	du = 0
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = du
	rH = 2
	*(*uint8)(unsafe.Add(a, uint32(A)+32)) = uint8(rH)
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = du
	*(*int64)(unsafe.Add(a, uint32(A))) = 9223372036854775807
	m.StepsLeft = b - 1
	Fn3488(m, a1, du, A, 16)
	a = m.M
	b = m.StepsLeft
	goto bX
bF:
	rK = *(*int32)(unsafe.Add(a, uint32(dw)))
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+4))
	m.StepsLeft = b - 1
	m.T0[rL].(func(*base.Module, int32))(m, dw)
	a = m.M
	b = m.StepsLeft
	goto bG
bH:
	rP = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	Fn6654(m, rP, v)
	a = m.M
	b = m.StepsLeft
	goto bI
b3:
	sq = m.G0
	w = sq - 32
	m.G0 = w
	sr = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if sr != 1 {
		goto ac
	}
	jo = 25954296
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = jo
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 4294967296
	jp = w + 24
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = jp
	m.StepsLeft = b - 1
	jq = Fn1044(m, jo)
	a = m.M
	b = m.StepsLeft
	if jq != 0 {
		hZ = jq
		goto t
	}
	C = *(*int32)(unsafe.Add(a, _consts[52]))
	ss = m.G0
	B = ss - 16
	m.G0 = B
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if jr != 0 {
		goto b4
	}
	dR = dP
b5:
	*(*int32)(unsafe.Add(a, uint32(l0)+596)) = 0
	jx = l0 + 608
	if jx != dR {
		goto b6
	}
b7:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	jy = *(*int32)(unsafe.Add(a, uint32(C)+280))
	if jy != 0 {
		goto b8
	}
b9:
	jR = *(*int32)(unsafe.Add(a, uint32(C)+316))
	if jR == 0 {
		goto ad
	}
	jS = C + 328
	jT = *(*int32)(unsafe.Add(a, uint32(C)+312))
	jU = jT
	jV = jT + jR<<2
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = jU
	d3 = 0
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d2)))
	sS = *(*int32)(unsafe.Add(a, uint32(d4)))
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+4))
	m.StepsLeft = b - 1
	sU = m.T0[sT].(func(*base.Module, int32) int32)(m, d4)
	a = m.M
	b = m.StepsLeft
	if sU == 6 {
		goto cc
	}
	d5 = d3
cd:
	jW = d2 + 4
	if jW != jV {
		d2 = jW
		d3 = d5
		goto cb
	}
	if d5&1 == 0 {
		goto ad
	}
	qL = 9223372036854775807
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = qL
	jX = *(*int32)(unsafe.Add(a, uint32(w+12)+16))
	sW = m.G0
	P = sW - 32
	m.G0 = P
	h6 = *(*int64)(unsafe.Add(a, uint32(B+8)))
	if h6 == qL {
		goto ce
	}
	qM = 0
	if qM < h6 {
		goto cf
	}
	qN = qM
cg:
	q5 = base.F64_div(base.F64_convert_i64_u(qN), float64(1e+09))
	ib = float64(1000)
	Du = base.I64_rem_u_s(base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_mul(q5, ib), ib), ib)), int64(1000000000))
	m.StepsLeft = b - 1
	sY = Fn914(m, 25349928, P+16)
	a = m.M
	b = m.StepsLeft
	if sY != 0 {
		goto ch
	}
	jY = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if 1000000000 <= jY {
		goto ci
	}
	d6 = jY + base.I32_wrap_i64(Du)
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = d6
	qO = base.I64_trunc_sat_f64_s(q5)
	qP = *(*int64)(unsafe.Add(a, uint32(P)+16))
	bM = qP + qO
	d7 = base.B2i32(qO < 0) ^ base.B2i32(bM < qP)
	if 1000000000 <= d6 {
		goto cj
	}
	if d7 != 0 {
		goto ae
	}
	qS = bM
ck:
	*(*int64)(unsafe.Add(a, uint32(P))) = qS
	m.StepsLeft = b - 1
	jZ = Fn1039(m, jS, jX, P)
	a = m.M
	b = m.StepsLeft
	if jZ == 0 {
		goto af
	}
	if jZ != 73 {
		goto cl
	}
af:
	m.G0 = P + 32
	j0 = *(*int32)(unsafe.Add(a, uint32(C)+312))
	j1 = *(*int32)(unsafe.Add(a, uint32(C)+316))
	if j1 != 0 {
		jU = j0
		jV = j0 + j1<<2
		goto ca
	}
ad:
	j2 = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(C)+292))
	if j3 != 0 {
		goto cm
	}
cn:
	m.G0 = B + 16
	Q = *(*int32)(unsafe.Add(a, uint32(w)+28))
	ei = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	km = b1 & 128
	tg = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	kn = b1 & 15
	if kn == ei {
		ek = ei
		el = ei
		goto u
	}
	ko = m.G1
	b2 = ko + 52
	th = *(*int32)(unsafe.Add(a, uint32(b2)+20))
	kp = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if th != kp&1073741823 {
		ep = 63
		goto v
	}
	if b1&3 != 1 {
		goto ag
	}
	kq = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if kq == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = kq - 1
	eq = 0
co:
	if eq != 0 {
		dl = eq
		goto q
	}
	tk = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if tk != 0 {
		goto cp
	}
cq:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	kw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if kw == jp {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, kw)
	a = m.M
	b = m.StepsLeft
ac:
	m.G0 = w + 32
	kx = 0
	tq = m.G0
	e = tq - 112
	m.G0 = e
	qT = 0
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = qT
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = qT
	ky = 25954296
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = ky
	kz = e + 100
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = kz
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = 4294967296
	m.StepsLeft = b - 1
	kA = Fn1044(m, ky)
	a = m.M
	b = m.StepsLeft
	if kA == kx {
		goto cr
	}
	kZ = kA
cs:
	hZ = kZ
	goto t
bJ:
	bm = *(*int32)(unsafe.Add(a, _consts[52]))
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+376)))
	if rS != 1 {
		goto ah
	}
	rT = m.G0
	bR = rT - 16
	m.G0 = bR
	iO = bm + 328
	dx = bm + 248
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = *(*int32)(unsafe.Add(a, uint32(dx)))
	if dx != iP {
		goto cu
	}
cv:
	iW = *(*int32)(unsafe.Add(a, uint32(bm)+316))
	if iW != 0 {
		goto cw
	}
cx:
	m.G0 = bR + 16
	bT = *(*int32)(unsafe.Add(a, _consts[52]))
	i4 = bT + 328
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(bT)+264))
	i5 = *(*int32)(unsafe.Add(a, uint32(bT)+316))
	if i5 != 0 {
		goto cz
	}
cA:
	if r7 == 0 {
		goto ah
	}
cB:
	qD = 9223372036854775807
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = qD
	ja = *(*int32)(unsafe.Add(a, uint32(q)+20))
	sc = m.G0
	N = sc - 32
	m.G0 = N
	h4 = *(*int64)(unsafe.Add(a, uint32(q+24)))
	if h4 == qD {
		goto cC
	}
	qE = 0
	if qE < h4 {
		goto cD
	}
	qF = qE
cE:
	q4 = base.F64_div(base.F64_convert_i64_u(qF), float64(1e+09))
	ia = float64(1000)
	Dt = base.I64_rem_u_s(base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_mul(q4, ia), ia), ia)), int64(1000000000))
	m.StepsLeft = b - 1
	se = Fn914(m, 25349928, N+16)
	a = m.M
	b = m.StepsLeft
	if se != 0 {
		goto cF
	}
	jb = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if 1000000000 <= jb {
		goto cG
	}
	dD = jb + base.I32_wrap_i64(Dt)
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = dD
	qG = base.I64_trunc_sat_f64_s(q4)
	qH = *(*int64)(unsafe.Add(a, uint32(N)+16))
	bL = qH + qG
	dE = base.B2i32(qG < 0) ^ base.B2i32(bL < qH)
	if 1000000000 <= dD {
		goto cH
	}
	if dE != 0 {
		goto ai
	}
	qK = bL
cI:
	*(*int64)(unsafe.Add(a, uint32(N))) = qK
	m.StepsLeft = b - 1
	jc = Fn1039(m, i4, ja, N)
	a = m.M
	b = m.StepsLeft
	if jc == 0 {
		goto aj
	}
	if jc != 73 {
		goto cJ
	}
aj:
	m.G0 = N + 32
	goto cy
ah:
	O = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dF = 0
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	jd = bU & 128
	sg = *(*int32)(unsafe.Add(a, uint32(O)+8))
	je = bU & 15
	if je == dF {
		dH = dF
		dI = dF
		goto w
	}
	jf = m.G1
	bV = jf + 52
	sh = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	jg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if sh != jg&1073741823 {
		dM = 63
		goto x
	}
	if bU&3 != 1 {
		goto ak
	}
	jh = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if jh == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = jh - 1
	dN = 0
cK:
	if dN != 0 {
		dl = dN
		goto q
	}
	sk = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if sk != 0 {
		goto cL
	}
cM:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	jn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if iM != jn {
		goto cN
	}
cO:
	m.G0 = q + 32
	goto b3
cu:
	bn = iP
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	iR = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	if l0 != iR {
		goto cQ
	}
	iS = 0
cR:
	if iS != 0 {
		goto al
	}
	bS = bn - 4
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+8)))
	if iT != 0 {
		goto cS
	}
	ao = bS
cT:
	rU = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	iU = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, uint32(rU))) = iU
	rV = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(iU)+4)) = rV
	iV = ao + 4
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = iV
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = iV
	if iT != 0 {
		goto al
	}
	rW = *(*int32)(unsafe.Add(a, uint32(bS)))
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+8))
	m.StepsLeft = b - 1
	rY = m.T0[rX].(func(*base.Module, int32) int32)(m, bS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bS)
	a = m.M
	b = m.StepsLeft
al:
	if iQ != dx {
		bn = iQ
		goto cP
	}
	goto cv
cQ:
	iS = iR
	goto cR
cS:
	ao = 0
	goto cT
cU:
	qv = 9223372036854775807
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = qv
	i1 = *(*int32)(unsafe.Add(a, uint32(q+4)+16))
	r3 = m.G0
	L = r3 - 32
	m.G0 = L
	h2 = *(*int64)(unsafe.Add(a, uint32(bR+8)))
	if h2 == qv {
		goto cV
	}
	qw = 0
	if qw < h2 {
		goto cW
	}
	qx = qw
cX:
	q3 = base.F64_div(base.F64_convert_i64_u(qx), float64(1e+09))
	h9 = float64(1000)
	Ds = base.I64_rem_u_s(base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_mul(q3, h9), h9), h9)), int64(1000000000))
	m.StepsLeft = b - 1
	r5 = Fn914(m, 25349928, L+16)
	a = m.M
	b = m.StepsLeft
	if r5 != 0 {
		goto cY
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if 1000000000 <= i2 {
		goto cZ
	}
	dA = i2 + base.I32_wrap_i64(Ds)
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = dA
	qy = base.I64_trunc_sat_f64_s(q3)
	qz = *(*int64)(unsafe.Add(a, uint32(L)+16))
	bK = qz + qy
	dB = base.B2i32(qy < 0) ^ base.B2i32(bK < qz)
	if 1000000000 <= dA {
		goto c0
	}
	if dB != 0 {
		goto am
	}
	qC = bK
c1:
	*(*int64)(unsafe.Add(a, uint32(L))) = qC
	m.StepsLeft = b - 1
	i3 = Fn1039(m, iO, i1, L)
	a = m.M
	b = m.StepsLeft
	if i3 == 0 {
		goto an
	}
	if i3 != 73 {
		goto c2
	}
an:
	m.G0 = L + 32
	goto ct
cw:
	rZ = *(*int32)(unsafe.Add(a, uint32(bm)+312))
	dy = rZ
	iX = iW << 2
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	r0 = *(*int32)(unsafe.Add(a, uint32(dz)))
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+4))
	m.StepsLeft = b - 1
	r2 = m.T0[r1].(func(*base.Module, int32) int32)(m, dz)
	a = m.M
	b = m.StepsLeft
	if r2 == 13 {
		goto c4
	}
c5:
	iZ = 4
	i0 = iX - iZ
	if i0 != 0 {
		dy = dy + iZ
		iX = i0
		goto c3
	}
	goto cx
c4:
	iY = *(*int32)(unsafe.Add(a, uint32(dz)+16))
	if base.B2i32(iY == 0)|base.B2i32(l0 == iY) != 0 {
		goto cU
	}
	goto c5
c2:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608877
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620452
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606672
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591647
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	m.StepsLeft = b - 1
	r4 = Fn1040(m, iO, i1)
	a = m.M
	b = m.StepsLeft
	if r4 == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	qx = h2
	goto cX
c0:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = dA - 1000000000
	h3 = bK + 1
	r6 = base.B2i32(h3 < bK)
	if dB|r6 != 0 {
		goto am
	}
	if h3 < bK {
		goto c6
	}
	qA = h3
c7:
	if dB != 0 {
		goto c8
	}
	qB = qA
c9:
	qC = qB
	goto c1
c6:
	qA = 0
	goto c7
c8:
	qB = 1
	goto c9
cz:
	r8 = *(*int32)(unsafe.Add(a, uint32(bT)+312))
	dC = r8
	i6 = i5 << 2
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(dC)))
	r9 = *(*int32)(unsafe.Add(a, uint32(i7)))
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+4))
	m.StepsLeft = b - 1
	sb = m.T0[sa].(func(*base.Module, int32) int32)(m, i7)
	a = m.M
	b = m.StepsLeft
	if sb == 14 {
		goto cB
	}
	i8 = 4
	i9 = i6 - i8
	if i9 != 0 {
		dC = dC + i8
		i6 = i9
		goto da
	}
	goto cA
cJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608877
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620452
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606672
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591647
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	m.StepsLeft = b - 1
	sd = Fn1040(m, i4, ja)
	a = m.M
	b = m.StepsLeft
	if sd == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	qF = h4
	goto cE
cH:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = dD - 1000000000
	h5 = bL + 1
	sf = base.B2i32(h5 < bL)
	if dE|sf != 0 {
		goto ai
	}
	if h5 < bL {
		goto db
	}
	qI = h5
dc:
	if dE != 0 {
		goto dd
	}
	qJ = qI
de:
	qK = qJ
	goto cI
db:
	qI = 0
	goto dc
dd:
	qJ = 1
	goto de
x:
	dN = dM
	goto cK
w:
	dJ = O + 4
df:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	si = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(dJ))), base.Ui32(dK), base.Ui32(dH)))
	if dK != si {
		goto df
	}
	dL = 0
	if base.B2i32(je == dL)|base.B2i32(jd == dL) == dL {
		goto dg
	}
dh:
	bW = 0
	if base.B2i32(sg == bW)&base.B2i32(bW <= dK) != 0 {
		dM = bW
		goto x
	}
	sj = base.AtomicNotify(m, dJ, int32(0), int32(1))
	dM = bW
	goto x
ak:
	if jd != 0 {
		goto di
	}
dj:
	ji = jg << 1 & (bU << 29) >> 31 & 2147483647
	jj = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(jj))) = dG
	if dG == jf+124 {
		dH = ji
		dI = bV
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(dG-4))) = jj
	dH = ji
	dI = bV
	goto w
di:
	*(*int32)(unsafe.Add(a, uint32(bV)+80)) = O + 16
	goto dj
dg:
	*(*int32)(unsafe.Add(a, uint32(dI)+80)) = 0
	goto dh
cL:
	jk = 0
	jl = jk
	dO = jk
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	sm = *(*int32)(unsafe.Add(a, uint32(sl+dO)))
	sn = *(*int32)(unsafe.Add(a, _consts[52]))
	so = *(*int32)(unsafe.Add(a, uint32(sn)+324))
	m.StepsLeft = b - 1
	m.T0[so].(func(*base.Module, int32))(m, sm)
	a = m.M
	b = m.StepsLeft
	jm = jl + 1
	sp = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(jm) < uint32(sp) {
		jl = jm
		dO = dO + 4
		goto dk
	}
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn1062(m, jn)
	a = m.M
	b = m.StepsLeft
	goto cO
b4:
	dQ = dP
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(dQ+8)))
	if x == 0 {
		goto y
	}
	js = 1
	st = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(x))), base.Ui32(js)))
	if st != js {
		goto y
	}
	m.StepsLeft = b - 1
	su = Fn5928(m, x+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	sv = Fn5928(m, x+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	sw = Fn5928(m, x+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	sx = Fn5928(m, x+60)
	a = m.M
	b = m.StepsLeft
	jt = *(*int32)(unsafe.Add(a, uint32(x)+56))
	if jt != 0 {
		goto dm
	}
dn:
	m.StepsLeft = b - 1
	ju = Fn932(m, x+20)
	a = m.M
	b = m.StepsLeft
	if ju == 0 {
		goto do
	}
	sA = m.G1
	*(*int32)(unsafe.Add(a, uint32(sA+40))) = ju
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	sB = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	dR = sB
	goto b5
y:
	jw = dQ + 16
	if uint32(jw) < uint32(dP+jr<<4) {
		dQ = jw
		goto dl
	}
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto y
dm:
	if uint32(jt) <= 2 {
		goto dr
	}
ds:
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = 0
	goto dn
dr:
	m.StepsLeft = b - 1
	sy = Fn5928(m, x+48)
	a = m.M
	b = m.StepsLeft
	goto ds
do:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if 8 <= uint32(jv) {
		goto dt
	}
	m.StepsLeft = b - 1
	sz = Fn5928(m, x+8)
	a = m.M
	b = m.StepsLeft
du:
	goto dq
dt:
	if uint32(jv) < 11 {
		goto du
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	m.StepsLeft = b - 1
	Fn1062(m, dR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+592)) = jx
	goto b7
b8:
	a2 = C + 276
	dS = 0
	jz = jy
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sC = *(*int32)(unsafe.Add(a, uint32(a2)))
	sD = *(*int32)(unsafe.Add(a, uint32(sC+dS<<2)))
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+4))
	if sE == l0 {
		goto dw
	}
	d0 = jz
	jQ = dS
dx:
	d1 = jQ + 1
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = d1
	if uint32(d1) < uint32(d0) {
		dS = d1
		jz = d0
		goto dv
	}
	goto b9
dw:
	dT = B + 8
	bo = *(*int32)(unsafe.Add(a, uint32(dT)))
	bp = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if bo != bp-1 {
		goto dy
	}
	jH = bo
dz:
	*(*int32)(unsafe.Add(a, uint32(dT))) = jH - 1
	jI = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if jI == 0 {
		goto dA
	}
	jJ = jI - 1
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = jJ
	sL = *(*int32)(unsafe.Add(a, uint32(a2)))
	jK = sL + jJ<<2
	a4 = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = 0
	if a4 != 0 {
		goto dB
	}
dC:
	sQ = *(*int32)(unsafe.Add(a, uint32(C)+280))
	sR = *(*int32)(unsafe.Add(a, uint32(B)+8))
	d0 = sQ
	jQ = sR
	goto dx
dA:
	jP = 0
	m.StepsLeft = b - 1
	Fn10874(m, jP, jP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	m.StepsLeft = b - 1
	Fn10874(m, bo, bp)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	jO = 0
	m.StepsLeft = b - 1
	Fn10874(m, jO, jO)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	if bp == 0 {
		goto dE
	}
	if uint32(bp) <= uint32(bo) {
		goto dD
	}
	jA = *(*int32)(unsafe.Add(a, uint32(a2)))
	jB = 2
	jC = jA + bp<<(uint(jB)%32) - 4
	sF = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = 0
	jD = jA + bo<<(uint(jB)%32)
	a3 = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = sF
	if a3 != 0 {
		goto dF
	}
dG:
	sK = *(*int32)(unsafe.Add(a, uint32(dT)))
	jH = sK
	goto dz
dF:
	dU = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	jE = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if jE != 0 {
		goto dH
	}
	dW = dU
dI:
	if a3+20 != dW {
		goto dJ
	}
dK:
	m.StepsLeft = b - 1
	Fn1062(m, a3)
	a = m.M
	b = m.StepsLeft
	goto dG
dH:
	bX = dU
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	sG = Fn5928(m, bX+4)
	a = m.M
	b = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(bX)))
	if dV == 0 {
		goto ao
	}
	jF = 1
	sH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dV))), base.Ui32(jF)))
	if sH != jF {
		goto ao
	}
	m.StepsLeft = b - 1
	sI = Fn1119(m, dV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, sI)
	a = m.M
	b = m.StepsLeft
ao:
	jG = bX + 8
	if uint32(jG) < uint32(dU+jE<<3) {
		bX = jG
		goto dL
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	dW = sJ
	goto dI
dJ:
	m.StepsLeft = b - 1
	Fn1062(m, dW)
	a = m.M
	b = m.StepsLeft
	goto dK
dB:
	dX = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	jL = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if jL != 0 {
		goto dM
	}
	dZ = dX
dN:
	if a4+20 != dZ {
		goto dO
	}
dP:
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	goto dC
dM:
	bY = dX
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	sM = Fn5928(m, bY+4)
	a = m.M
	b = m.StepsLeft
	dY = *(*int32)(unsafe.Add(a, uint32(bY)))
	if dY == 0 {
		goto ap
	}
	jM = 1
	sN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dY))), base.Ui32(jM)))
	if sN != jM {
		goto ap
	}
	m.StepsLeft = b - 1
	sO = Fn1119(m, dY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, sO)
	a = m.M
	b = m.StepsLeft
ap:
	jN = bY + 8
	if uint32(jN) < uint32(dX+jL<<3) {
		bY = jN
		goto dQ
	}
	sP = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	dZ = sP
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn1062(m, dZ)
	a = m.M
	b = m.StepsLeft
	goto dP
cc:
	sV = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	d5 = base.B2i32(l0 == sV) | d3
	goto cd
cl:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608877
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620452
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606672
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591647
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	m.StepsLeft = b - 1
	sX = Fn1040(m, jS, jX)
	a = m.M
	b = m.StepsLeft
	if sX == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	qN = h6
	goto cg
cj:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = d6 - 1000000000
	h7 = bM + 1
	sZ = base.B2i32(h7 < bM)
	if d7|sZ != 0 {
		goto ae
	}
	if h7 < bM {
		goto dR
	}
	qQ = h7
dS:
	if d7 != 0 {
		goto dT
	}
	qR = qQ
dU:
	qS = qR
	goto ck
dR:
	qQ = 0
	goto dS
dT:
	qR = 1
	goto dU
cm:
	a5 = C + 288
	d8 = j2
	j4 = j3
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	s1 = *(*int32)(unsafe.Add(a, uint32(s0+d8<<2)))
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+4))
	if s2 == l0 {
		goto dW
	}
	eg = j4
	kl = d8
dX:
	eh = kl + 1
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = eh
	if uint32(eh) < uint32(eg) {
		d8 = eh
		j4 = eg
		goto dV
	}
	goto cn
dW:
	d9 = B + 8
	bq = *(*int32)(unsafe.Add(a, uint32(d9)))
	br = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if bq != br-1 {
		goto dY
	}
	kc = bq
dZ:
	*(*int32)(unsafe.Add(a, uint32(d9))) = kc - 1
	kd = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if kd == 0 {
		goto d0
	}
	ke = kd - 1
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ke
	s9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	kf = s9 + ke<<2
	a7 = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = 0
	if a7 != 0 {
		goto d1
	}
d2:
	te = *(*int32)(unsafe.Add(a, uint32(C)+292))
	tf = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eg = te
	kl = tf
	goto dX
d0:
	kk = 0
	m.StepsLeft = b - 1
	Fn10874(m, kk, kk)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	m.StepsLeft = b - 1
	Fn10874(m, bq, br)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	kj = 0
	m.StepsLeft = b - 1
	Fn10874(m, kj, kj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	if br == 0 {
		goto d4
	}
	if uint32(br) <= uint32(bq) {
		goto d3
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(a5)))
	j6 = 2
	j7 = j5 + br<<(uint(j6)%32) - 4
	s3 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = 0
	j8 = j5 + bq<<(uint(j6)%32)
	a6 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = s3
	if a6 != 0 {
		goto d5
	}
d6:
	s8 = *(*int32)(unsafe.Add(a, uint32(d9)))
	kc = s8
	goto dZ
d5:
	ea = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	j9 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if j9 != 0 {
		goto d7
	}
	ec = ea
d8:
	if a6+20 != ec {
		goto d9
	}
ea:
	m.StepsLeft = b - 1
	Fn1062(m, a6)
	a = m.M
	b = m.StepsLeft
	goto d6
d7:
	bZ = ea
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	s4 = Fn5928(m, bZ+4)
	a = m.M
	b = m.StepsLeft
	eb = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if eb == 0 {
		goto aq
	}
	ka = 1
	s5 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(eb))), base.Ui32(ka)))
	if s5 != ka {
		goto aq
	}
	m.StepsLeft = b - 1
	s6 = Fn1119(m, eb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, s6)
	a = m.M
	b = m.StepsLeft
aq:
	kb = bZ + 8
	if uint32(kb) < uint32(ea+j9<<3) {
		bZ = kb
		goto eb
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	ec = s7
	goto d8
d9:
	m.StepsLeft = b - 1
	Fn1062(m, ec)
	a = m.M
	b = m.StepsLeft
	goto ea
d1:
	ed = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	kg = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if kg != 0 {
		goto ec
	}
	ef = ed
ed:
	if a7+20 != ef {
		goto ee
	}
ef:
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
	goto d2
ec:
	b0 = ed
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ta = Fn5928(m, b0+4)
	a = m.M
	b = m.StepsLeft
	ee = *(*int32)(unsafe.Add(a, uint32(b0)))
	if ee == 0 {
		goto ar
	}
	kh = 1
	tb = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ee))), base.Ui32(kh)))
	if tb != kh {
		goto ar
	}
	m.StepsLeft = b - 1
	tc = Fn1119(m, ee)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, tc)
	a = m.M
	b = m.StepsLeft
ar:
	ki = b0 + 8
	if uint32(ki) < uint32(ed+kg<<3) {
		b0 = ki
		goto eg
	}
	td = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	ef = td
	goto ed
ee:
	m.StepsLeft = b - 1
	Fn1062(m, ef)
	a = m.M
	b = m.StepsLeft
	goto ef
v:
	eq = ep
	goto co
u:
	em = Q + 4
eh:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	ti = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(em))), base.Ui32(en), base.Ui32(ek)))
	if en != ti {
		goto eh
	}
	eo = 0
	if base.B2i32(kn == eo)|base.B2i32(km == eo) == eo {
		goto ei
	}
ej:
	b3 = 0
	if base.B2i32(tg == b3)&base.B2i32(b3 <= en) != 0 {
		ep = b3
		goto v
	}
	tj = base.AtomicNotify(m, em, int32(0), int32(1))
	ep = b3
	goto v
ag:
	if km != 0 {
		goto ek
	}
el:
	kr = kp << 1 & (b1 << 29) >> 31 & 2147483647
	ks = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ej
	if ej == ko+124 {
		ek = kr
		el = b2
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ej-4))) = ks
	ek = kr
	el = b2
	goto u
ek:
	*(*int32)(unsafe.Add(a, uint32(b2)+80)) = Q + 16
	goto el
ei:
	*(*int32)(unsafe.Add(a, uint32(el)+80)) = 0
	goto ej
cp:
	kt = 0
	ku = kt
	er = kt
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tl = *(*int32)(unsafe.Add(a, uint32(w)+12))
	tm = *(*int32)(unsafe.Add(a, uint32(tl+er)))
	tn = *(*int32)(unsafe.Add(a, _consts[52]))
	to = *(*int32)(unsafe.Add(a, uint32(tn)+324))
	m.StepsLeft = b - 1
	m.T0[to].(func(*base.Module, int32))(m, tm)
	a = m.M
	b = m.StepsLeft
	kv = ku + 1
	tp = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if uint32(kv) < uint32(tp) {
		ku = kv
		er = er + 4
		goto em
	}
	goto cq
en:
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[54]))))
	if tR == 0 {
		goto eo
	}
ep:
	tT = m.G0
	o = tT - 80
	m.G0 = o
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	tU = *(*int32)(unsafe.Add(a, uint32(D)+64))
	if tU != 0 {
		goto z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)+372))
	if bs != 0 {
		goto eq
	}
er:
	t = *(*int32)(unsafe.Add(a, uint32(D)+376))
	if t == 0 {
		goto z
	}
	t4 = 0
	t5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	if t5 == t4 {
		goto es
	}
	k5 = 1
	t6 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(t))), base.Ui32(k5)))
	if t6 != k5 {
		goto z
	}
	eM = *(*int32)(unsafe.Add(a, uint32(t)+152))
	if eM == 0 {
		goto as
	}
	k6 = 1
	t7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(eM))), base.Ui32(k6)))
	if t7 != k6 {
		goto as
	}
	m.StepsLeft = b - 1
	t8 = Fn2132(m, eM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, t8)
	a = m.M
	b = m.StepsLeft
as:
	m.StepsLeft = b - 1
	Fn3245(m, t+148)
	a = m.M
	b = m.StepsLeft
	eN = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if eN == 0 {
		goto at
	}
	k7 = 1
	t9 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(eN))), base.Ui32(k7)))
	if t9 != k7 {
		goto at
	}
	m.StepsLeft = b - 1
	ua = Fn1119(m, eN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ua)
	a = m.M
	b = m.StepsLeft
at:
	eO = t + 20
	m.StepsLeft = b - 1
	Fn2610(m, eO)
	a = m.M
	b = m.StepsLeft
	k8 = *(*int32)(unsafe.Add(a, uint32(t)+36))
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = 0
	if k8 != 0 {
		goto et
	}
eu:
	k9 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = 0
	if k9 != 0 {
		goto ev
	}
ew:
	la = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = 0
	if la != 0 {
		goto ex
	}
ey:
	lb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	if lb != 0 {
		goto ez
	}
eA:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
z:
	uc = *(*int32)(unsafe.Add(a, uint32(D)+372))
	if uc != 0 {
		goto eB
	}
eC:
	ud = *(*int32)(unsafe.Add(a, uint32(D)+376))
	if ud != 0 {
		goto eD
	}
eE:
	eP = *(*int32)(unsafe.Add(a, uint32(D)+392))
	if eP != 0 {
		goto eF
	}
eG:
	*(*int64)(unsafe.Add(a, uint32(D)+396)) = 0
	m.StepsLeft = b - 1
	Fn5686(m, D)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	if cc != 0 {
		goto eH
	}
eI:
	ur = *(*int32)(unsafe.Add(a, uint32(p)+64))
	if ur != 0 {
		goto au
	}
	eS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	if eS != 0 {
		goto eJ
	}
eK:
	li = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	if li != 0 {
		goto eL
	}
eM:
	lj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[1])))
	if lj != 0 {
		goto eN
	}
eO:
	lk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	if lk == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn1062(m, lk)
	a = m.M
	b = m.StepsLeft
au:
	us = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	if us != 0 {
		goto eP
	}
eQ:
	ut = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	if ut != 0 {
		goto eR
	}
eS:
	uu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	if uu != 0 {
		goto eT
	}
eU:
	uv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[1])))
	if uv != 0 {
		goto eV
	}
eW:
	uw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	if uw != 0 {
		goto eX
	}
eY:
	ux = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	if ux != 0 {
		goto eZ
	}
e0:
	uy = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if uy != 0 {
		goto e1
	}
e2:
	lv = *(*int32)(unsafe.Add(a, uint32(d)+3136))
	if lv == 0 {
		goto av
	}
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3128)))
	lw = int32(4) << (uint(32-u0) % 32)
	if lw == 0 {
		goto av
	}
	base.MemoryFill(m, lv, int32(0), lw)
av:
	*(*int64)(unsafe.Add(a, uint32(d)+3140)) = 0
	lx = *(*int32)(unsafe.Add(a, uint32(d)+2948))
	e0 = l0 + 3780
	if lx != e0 {
		goto e3
	}
e4:
	ly = *(*int32)(unsafe.Add(a, uint32(d)+2960))
	e3 = l0 + 3792
	if ly != e3 {
		goto e5
	}
e6:
	lz = *(*int32)(unsafe.Add(a, uint32(d)+2972))
	e6 = l0 + 3804
	if lz != e6 {
		goto e7
	}
e8:
	lA = *(*int32)(unsafe.Add(a, uint32(d)+2984))
	e9 = l0 + 3816
	if lA != e9 {
		goto e9
	}
fa:
	lB = *(*int32)(unsafe.Add(a, uint32(d)+2996))
	fc = l0 + 3828
	if lB != fc {
		goto fb
	}
fc:
	lC = *(*int32)(unsafe.Add(a, uint32(d)+3008))
	ff = l0 + 3840
	if lC != ff {
		goto fd
	}
fe:
	lD = *(*int32)(unsafe.Add(a, uint32(d)+3020))
	fi = l0 + 3852
	if lD != fi {
		goto ff
	}
fg:
	lE = *(*int32)(unsafe.Add(a, uint32(d)+3032))
	fl = l0 + 3864
	if lE != fl {
		goto fh
	}
fi:
	lF = *(*int32)(unsafe.Add(a, uint32(d)+3044))
	fo = l0 + 3876
	if lF != fo {
		goto fj
	}
fk:
	lG = *(*int32)(unsafe.Add(a, uint32(d)+3056))
	fr = l0 + 3888
	if lG != fr {
		goto fl
	}
fm:
	lH = *(*int32)(unsafe.Add(a, uint32(d)+3068))
	fu = l0 + 3900
	if lH != fu {
		goto fn
	}
fo:
	lI = *(*int32)(unsafe.Add(a, uint32(d)+3080))
	fx = l0 + 3912
	if lI != fx {
		goto fp
	}
fq:
	lJ = *(*int32)(unsafe.Add(a, uint32(d)+3092))
	fA = l0 + 3924
	if lJ != fA {
		goto fr
	}
fs:
	lK = *(*int32)(unsafe.Add(a, uint32(d)+3104))
	fD = l0 + 3936
	if lK != fD {
		goto ft
	}
fu:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	vV = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cj)+4020)), base.Ui32(int32(1))))
	lL = *(*int32)(unsafe.Add(a, uint32(cj)+944))
	if lL != 0 {
		goto fv
	}
fw:
	xP = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cj)+4020)), base.Ui32(int32(1))))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = -1
	mm = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+24)) = uint8(mm)
	xQ = 259
	*(*uint16)(unsafe.Add(a, uint32(o)+29)) = uint16(xQ)
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25400040
	xR = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = xR
	xS = 3
	*(*uint8)(unsafe.Add(a, uint32(o)+28)) = uint8(xS)
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	if mn == mm {
		goto aw
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61])))
	mo = mn << 3
	f1 = mo - 8
	mp = 24
	if f1&mp != mp {
		goto fx
	}
	mv = f0
fy:
	if uint32(f1) < 24 {
		goto aw
	}
	I = mv
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mw = 4
	cE = o + mw
	xV = *(*int32)(unsafe.Add(a, uint32(I+mw)))
	xW = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	m.T0[xW].(func(*base.Module, int32, int32))(m, cE, xV)
	a = m.M
	b = m.StepsLeft
	xX = *(*int32)(unsafe.Add(a, uint32(I+12)))
	xY = *(*int32)(unsafe.Add(a, uint32(I+8)))
	m.StepsLeft = b - 1
	m.T0[xY].(func(*base.Module, int32, int32))(m, cE, xX)
	a = m.M
	b = m.StepsLeft
	xZ = *(*int32)(unsafe.Add(a, uint32(I+20)))
	x0 = *(*int32)(unsafe.Add(a, uint32(I+16)))
	m.StepsLeft = b - 1
	m.T0[x0].(func(*base.Module, int32, int32))(m, cE, xZ)
	a = m.M
	b = m.StepsLeft
	x1 = *(*int32)(unsafe.Add(a, uint32(I+28)))
	x2 = *(*int32)(unsafe.Add(a, uint32(I+24)))
	m.StepsLeft = b - 1
	m.T0[x2].(func(*base.Module, int32, int32))(m, cE, x1)
	a = m.M
	b = m.StepsLeft
	mx = I + 32
	if mx != f0+mo {
		I = mx
		goto fz
	}
aw:
	my = 0
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = my
	x3 = 2
	*(*uint8)(unsafe.Add(a, uint32(o)+64)) = uint8(x3)
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = my
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = 9223372036854775807
	mz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62])))
	if mz != 0 {
		goto fA
	}
fB:
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[62]))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = 0
	m.G0 = o + 80
	mA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+742)) = uint8(mA)
	x9 = *(*int32)(unsafe.Add(a, uint32(bQ)+112))
	mB = 1
	*(*uint8)(unsafe.Add(a, uint32(x9)+3668)) = uint8(mB)
	cF = *(*int32)(unsafe.Add(a, uint32(bQ)+112))
	ya = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cF)+4020)), base.Ui32(mB)))
	mC = *(*int32)(unsafe.Add(a, uint32(cF)+944))
	if mC == mA {
		goto ax
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(cF)+940))
	mD = mC << 2
	f4 = mD - 4
	mE = 28
	if f4&mE != mE {
		goto fC
	}
	mJ = f3
fD:
	if uint32(f4) < 28 {
		goto ax
	}
	J = mJ
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yc = *(*int32)(unsafe.Add(a, uint32(J)))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(yc)+2316)) = uint8(ag)
	yd = *(*int32)(unsafe.Add(a, uint32(J+4)))
	*(*uint8)(unsafe.Add(a, uint32(yd)+2316)) = uint8(ag)
	ye = *(*int32)(unsafe.Add(a, uint32(J+8)))
	*(*uint8)(unsafe.Add(a, uint32(ye)+2316)) = uint8(ag)
	yf = *(*int32)(unsafe.Add(a, uint32(J+12)))
	*(*uint8)(unsafe.Add(a, uint32(yf)+2316)) = uint8(ag)
	yg = *(*int32)(unsafe.Add(a, uint32(J+16)))
	*(*uint8)(unsafe.Add(a, uint32(yg)+2316)) = uint8(ag)
	yh = *(*int32)(unsafe.Add(a, uint32(J+20)))
	*(*uint8)(unsafe.Add(a, uint32(yh)+2316)) = uint8(ag)
	yi = *(*int32)(unsafe.Add(a, uint32(J+24)))
	*(*uint8)(unsafe.Add(a, uint32(yi)+2316)) = uint8(ag)
	yj = *(*int32)(unsafe.Add(a, uint32(J+28)))
	*(*uint8)(unsafe.Add(a, uint32(yj)+2316)) = uint8(ag)
	mK = J + 32
	if mK != f3+mD {
		J = mK
		goto fE
	}
ax:
	yk = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cF)+4020)), base.Ui32(int32(1))))
	yl = *(*int32)(unsafe.Add(a, uint32(l0)+4092))
	if yl == 0 {
		goto fF
	}
fG:
	mL = 0
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = mL
	mM = 2
	*(*uint8)(unsafe.Add(a, uint32(v)+32)) = uint8(mM)
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = mL
	*(*int64)(unsafe.Add(a, uint32(v))) = 9223372036854775807
	m.StepsLeft = b - 1
	Fn3488(m, d, 1, v, mM)
	a = m.M
	b = m.StepsLeft
	goto be
cr:
	Dv = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = Dv
	Dw = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = Dw
	m.StepsLeft = b - 1
	tr = Fn3478(m, l0+5376, e+88, e+56)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(e)+104))
	es = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(R)))
	kB = b4 & 128
	ts = *(*int32)(unsafe.Add(a, uint32(R)+8))
	kC = b4 & 15
	if kC == es {
		eu = es
		ev = es
		goto A
	}
	kD = m.G1
	b5 = kD + 52
	tt = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	kE = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if tt != kE&1073741823 {
		ez = 63
		goto B
	}
	if b4&3 != 1 {
		goto ay
	}
	kF = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if kF == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = kF - 1
	eA = 0
fH:
	if eA != 0 {
		dl = eA
		goto q
	}
	tw = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if tw != 0 {
		goto fI
	}
fJ:
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = 0
	kK = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if kz != kK {
		goto fK
	}
fL:
	qU = 0
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = qU
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = qU
	kL = 25954296
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = kL
	kM = e + 100
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = kM
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = 4294967296
	m.StepsLeft = b - 1
	kN = Fn1044(m, kL)
	a = m.M
	b = m.StepsLeft
	if kN != 0 {
		goto fM
	}
	Dx = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = Dx
	Dy = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = Dy
	m.StepsLeft = b - 1
	tC = Fn3478(m, l0+5696, e+88, e+40)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(e)+104))
	eC = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	kO = b7 & 128
	tD = *(*int32)(unsafe.Add(a, uint32(S)+8))
	kP = b7 & 15
	if kP == eC {
		eE = eC
		eF = eC
		goto C
	}
	kQ = m.G1
	b8 = kQ + 52
	tE = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	kR = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if tE != kR&1073741823 {
		eJ = 63
		goto D
	}
	if b7&3 != 1 {
		goto az
	}
	kS = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if kS == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = kS - 1
	eK = 0
fN:
	if eK != 0 {
		dl = eK
		goto q
	}
	tH = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if tH != 0 {
		goto fO
	}
fP:
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = 0
	kY = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if kM != kY {
		goto fQ
	}
fR:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = an
	tN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = an
	m.StepsLeft = b - 1
	tO = Fn3480(m, tN, e+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = an
	tP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = an
	m.StepsLeft = b - 1
	tQ = Fn3480(m, tP, e+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + 112
	goto en
fM:
	kZ = kN
	goto cs
B:
	eA = ez
	goto fH
A:
	ew = R + 4
fS:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	tu = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ew))), base.Ui32(ex), base.Ui32(eu)))
	if ex != tu {
		goto fS
	}
	ey = 0
	if base.B2i32(kC == ey)|base.B2i32(kB == ey) == ey {
		goto fT
	}
fU:
	b6 = 0
	if base.B2i32(ts == b6)&base.B2i32(b6 <= ex) != 0 {
		ez = b6
		goto B
	}
	tv = base.AtomicNotify(m, ew, int32(0), int32(1))
	ez = b6
	goto B
ay:
	if kB != 0 {
		goto fV
	}
fW:
	kG = kE << 1 & (b4 << 29) >> 31 & 2147483647
	kH = *(*int32)(unsafe.Add(a, uint32(R)+12))
	et = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(kH))) = et
	if et == kD+124 {
		eu = kG
		ev = b5
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(et-4))) = kH
	eu = kG
	ev = b5
	goto A
fV:
	*(*int32)(unsafe.Add(a, uint32(b5)+80)) = R + 16
	goto fW
fT:
	*(*int32)(unsafe.Add(a, uint32(ev)+80)) = 0
	goto fU
fI:
	eB = 0
	kI = kx
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tx = *(*int32)(unsafe.Add(a, uint32(e)+88))
	ty = *(*int32)(unsafe.Add(a, uint32(tx+eB)))
	tz = *(*int32)(unsafe.Add(a, _consts[52]))
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+324))
	m.StepsLeft = b - 1
	m.T0[tA].(func(*base.Module, int32))(m, ty)
	a = m.M
	b = m.StepsLeft
	kJ = kI + 1
	tB = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if uint32(kJ) < uint32(tB) {
		eB = eB + 4
		kI = kJ
		goto fX
	}
	goto fJ
fK:
	m.StepsLeft = b - 1
	Fn1062(m, kK)
	a = m.M
	b = m.StepsLeft
	goto fL
D:
	eK = eJ
	goto fN
C:
	eG = S + 4
fY:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	tF = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(eG))), base.Ui32(eH), base.Ui32(eE)))
	if eH != tF {
		goto fY
	}
	eI = 0
	if base.B2i32(kP == eI)|base.B2i32(kO == eI) == eI {
		goto fZ
	}
f0:
	b9 = 0
	if base.B2i32(tD == b9)&base.B2i32(b9 <= eH) != 0 {
		eJ = b9
		goto D
	}
	tG = base.AtomicNotify(m, eG, int32(0), int32(1))
	eJ = b9
	goto D
az:
	if kO != 0 {
		goto f1
	}
f2:
	kT = kR << 1 & (b7 << 29) >> 31 & 2147483647
	kU = *(*int32)(unsafe.Add(a, uint32(S)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(kU))) = eD
	if eD == kQ+124 {
		eE = kT
		eF = b8
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(eD-4))) = kU
	eE = kT
	eF = b8
	goto C
f1:
	*(*int32)(unsafe.Add(a, uint32(b8)+80)) = S + 16
	goto f2
fZ:
	*(*int32)(unsafe.Add(a, uint32(eF)+80)) = 0
	goto f0
fO:
	kV = 0
	eL = kV
	kW = kV
f3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tI = *(*int32)(unsafe.Add(a, uint32(e)+88))
	tJ = *(*int32)(unsafe.Add(a, uint32(tI+eL)))
	tK = *(*int32)(unsafe.Add(a, _consts[52]))
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+324))
	m.StepsLeft = b - 1
	m.T0[tL].(func(*base.Module, int32))(m, tJ)
	a = m.M
	b = m.StepsLeft
	kX = kW + 1
	tM = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if uint32(kX) < uint32(tM) {
		eL = eL + 4
		kW = kX
		goto f3
	}
	goto fP
fQ:
	m.StepsLeft = b - 1
	Fn1062(m, kY)
	a = m.M
	b = m.StepsLeft
	goto fR
eo:
	tS = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[54]))) = uint8(tS)
	goto ep
es:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
f4:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+52)))
	if 3 <= uint32(tV) {
		goto f4
	}
	y = *(*int32)(unsafe.Add(a, uint32(bs)+36))
	if y == 0 {
		goto E
	}
	k0 = 1
	tW = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(y))), base.Ui32(k0)))
	if tW != k0 {
		goto E
	}
	m.StepsLeft = b - 1
	tX = Fn5928(m, y+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	tY = Fn5928(m, y+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	tZ = Fn5928(m, y+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t0 = Fn5928(m, y+60)
	a = m.M
	b = m.StepsLeft
	k1 = *(*int32)(unsafe.Add(a, uint32(y)+56))
	if k1 != 0 {
		goto f5
	}
f6:
	m.StepsLeft = b - 1
	k2 = Fn932(m, y+20)
	a = m.M
	b = m.StepsLeft
	if k2 == 0 {
		goto f7
	}
	t3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(t3+40))) = k2
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
E:
	k4 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if k4 != 4 {
		goto f8
	}
f9:
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
	goto er
ga:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto E
f5:
	if uint32(k1) <= 2 {
		goto gb
	}
gc:
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = 0
	goto f6
gb:
	m.StepsLeft = b - 1
	t1 = Fn5928(m, y+48)
	a = m.M
	b = m.StepsLeft
	goto gc
f7:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if 8 <= uint32(k3) {
		goto gd
	}
	m.StepsLeft = b - 1
	t2 = Fn5928(m, y+8)
	a = m.M
	b = m.StepsLeft
ge:
	goto ga
gd:
	if uint32(k3) < 11 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
f8:
	m.StepsLeft = b - 1
	Fn1062(m, k4)
	a = m.M
	b = m.StepsLeft
	goto f9
et:
	m.StepsLeft = b - 1
	Fn2133(m, k8)
	a = m.M
	b = m.StepsLeft
	goto eu
ev:
	m.StepsLeft = b - 1
	Fn2133(m, k9)
	a = m.M
	b = m.StepsLeft
	goto ew
ex:
	m.StepsLeft = b - 1
	Fn2133(m, la)
	a = m.M
	b = m.StepsLeft
	goto ey
ez:
	m.StepsLeft = b - 1
	ub = Fn2131(m, lb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ub)
	a = m.M
	b = m.StepsLeft
	goto eA
eB:
	*(*int32)(unsafe.Add(a, uint32(D)+372)) = 0
	goto eC
eD:
	*(*int32)(unsafe.Add(a, uint32(D)+376)) = 0
	goto eE
eF:
	ue = m.G1
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(D)+384)))
	lc = int32(1) << (uint(32-uf) % 32)
	ca = eP
	ld = lc
	eQ = eP + lc<<2
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ug = *(*int32)(unsafe.Add(a, uint32(ca)))
	if uint32(ug) < 2 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if a8 == 0 {
		goto f
	}
	cb = a8 & -1048576
	uh = *(*int32)(unsafe.Add(a, uint32(cb)))
	if uh != 0 {
		goto f
	}
	eR = *(*int32)(unsafe.Add(a, uint32(cb)+32))
	ui = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eR)+8))))
	if ui == 0 {
		goto f
	}
	uj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cb+int32(uint32(a8)>>6)&16380-192)))))
	if int32(uint32(uj)>>(uint(int32(uint32(a8)>>3))%32))&1 != 0 {
		goto f
	}
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+16)))
	if uk == 1 {
		goto gg
	}
gh:
	uo = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	up = int32(*(*uint8)(unsafe.Add(a, uint32(a8&-4096)+4)))
	uq = *(*int32)(unsafe.Add(a, uint32(up<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, uo, a8, uq)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	le = ld - 1
	if le != 0 {
		ca = ca + 4
		ld = le
		eQ = eQ + 12
		goto gf
	}
	goto eG
gg:
	ul = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	um = *(*int32)(unsafe.Add(a, uint32(ul)+68))
	un = *(*int32)(unsafe.Add(a, uint32(ue+172)))
	if um != un {
		goto f
	}
	goto gh
eH:
	lf = *(*int32)(unsafe.Add(a, uint32(cc)+28))
	if lf != 4 {
		goto gi
	}
gj:
	lg = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	if lg != 0 {
		goto gk
	}
gl:
	m.StepsLeft = b - 1
	Fn1062(m, cc)
	a = m.M
	b = m.StepsLeft
	goto eI
gi:
	m.StepsLeft = b - 1
	Fn1062(m, lf)
	a = m.M
	b = m.StepsLeft
	goto gj
gk:
	m.StepsLeft = b - 1
	Fn1062(m, lg)
	a = m.M
	b = m.StepsLeft
	goto gl
eJ:
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	if eT != 0 {
		goto gm
	}
gn:
	m.StepsLeft = b - 1
	Fn1062(m, eS)
	a = m.M
	b = m.StepsLeft
	goto eK
gm:
	lh = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	if lh != 0 {
		goto gp
	}
gq:
	m.StepsLeft = b - 1
	Fn1062(m, eT)
	a = m.M
	b = m.StepsLeft
	goto gn
gp:
	m.StepsLeft = b - 1
	Fn1062(m, lh)
	a = m.M
	b = m.StepsLeft
	goto gq
eL:
	m.StepsLeft = b - 1
	Fn1062(m, li)
	a = m.M
	b = m.StepsLeft
	goto eM
eN:
	m.StepsLeft = b - 1
	Fn1062(m, lj)
	a = m.M
	b = m.StepsLeft
	goto eO
eP:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55]))) = 0
	goto eQ
eR:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56]))) = 0
	goto eS
eT:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57]))) = 0
	goto eU
eV:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[1]))) = 0
	goto eW
eX:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58]))) = 0
	goto eY
eZ:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59]))) = 0
	goto e0
gr:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
gs:
	x7 = m.G0
	af = x7 - 1056
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = 8509529
	f2 = af + 32
	m.StepsLeft = b - 1
	Fn3720(m, f2, 8452071, af+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(af))) = f2
	x8 = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, x8, 8631474, af)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = f2
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	eU = l0 + 936
	uz = *(*int32)(unsafe.Add(a, uint32(d)+108))
	l = l0 + 940
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	eV = uz - cd
	ap = eV >> 2
	aq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ap == aq {
		goto gt
	}
	if aq == 0 {
		goto gu
	}
	uG = *(*int32)(unsafe.Add(a, uint32(cd+aq<<2-4)))
	uH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uH == aq {
		goto gv
	}
	ln = cd
	lo = aq
gw:
	*(*int32)(unsafe.Add(a, uint32(lo<<2+ln))) = uG
	uL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lp = 1
	lq = uL + lp
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = lq
	lr = aq - lp
	if uint32(ap) < uint32(lr) {
		goto gx
	}
	eY = lq
gy:
	if uint32(eY) <= uint32(ap) {
		goto gz
	}
	uP = *(*int32)(unsafe.Add(a, uint32(l)))
	uQ = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(uP+eV))) = uQ
gA:
	uR = *(*int32)(unsafe.Add(a, uint32(l)))
	eZ = uR + eV
aA:
	if eZ == 0 {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	goto e2
gB:
	uY = m.G0
	ci = uY - 16
	m.G0 = ci
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(ci))) = bt
	m.StepsLeft = b - 1
	uZ = Fn10873(m, 8584077, ci)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = uZ
	base.Wasm_trap_unreachable()
	for {
	}
gC:
	uW = m.G0
	ch = uW - 16
	m.G0 = ch
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(ch))) = bt - 1
	m.StepsLeft = b - 1
	uX = Fn10873(m, 8584077, ch)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = uX
	base.Wasm_trap_unreachable()
	for {
	}
gz:
	uU = m.G0
	cg = uU - 16
	m.G0 = cg
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = eY
	*(*int32)(unsafe.Add(a, uint32(cg))) = ap
	m.StepsLeft = b - 1
	uV = Fn10873(m, 8584077, cg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = uV
	base.Wasm_trap_unreachable()
	for {
	}
gu:
	lu = 0
	uS = m.G0
	cf = uS - 16
	m.G0 = cf
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = lu
	*(*int32)(unsafe.Add(a, uint32(cf))) = lu
	m.StepsLeft = b - 1
	uT = Fn10873(m, 8584077, cf)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = uT
	base.Wasm_trap_unreachable()
	for {
	}
gt:
	uA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uA == ap {
		goto gD
	}
	ll = cd
	lm = ap
gE:
	uE = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(ll+lm<<2))) = uE
	uF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = uF + 1
	goto gA
gD:
	m.StepsLeft = b - 1
	uB = Fn11123(m, l, 1, 8)
	a = m.M
	b = m.StepsLeft
	if uB == 0 {
		eZ = 0
		goto aA
	}
	uC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	uD = *(*int32)(unsafe.Add(a, uint32(l)))
	ll = uD
	lm = uC
	goto gE
gv:
	m.StepsLeft = b - 1
	uI = Fn11123(m, l, 1, 8)
	a = m.M
	b = m.StepsLeft
	if uI == 0 {
		eZ = 0
		goto aA
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(l)))
	uK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ln = uJ
	lo = uK
	goto gw
gx:
	bt = lr
	eW = aq<<2 - 4
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = bt - 1
	ce = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(ce) <= uint32(eX) {
		goto gC
	}
	if uint32(ce) <= uint32(bt) {
		goto gB
	}
	uM = *(*int32)(unsafe.Add(a, uint32(l)))
	ls = uM + eW
	lt = 4
	uN = *(*int32)(unsafe.Add(a, uint32(ls-lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = uN
	if uint32(ap) < uint32(eX) {
		bt = eX
		eW = eW - lt
		goto gF
	}
	uO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eY = uO
	goto gy
e3:
	ar = lx
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if u1 != 0 {
		goto gH
	}
	as = ar
gI:
	if e1 != as {
		goto gJ
	}
	e2 = ar
gK:
	if e2 != e0 {
		ar = e2
		goto gG
	}
	goto e4
gH:
	as = 0
	goto gI
gJ:
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 0
	u2 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(u2))) = e1
	u3 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = u3
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = as
	u4 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = u4
	goto gK
e5:
	at = ly
gL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(at)))
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if u5 != 0 {
		goto gM
	}
	au = at
gN:
	if e4 != au {
		goto gO
	}
	e5 = at
gP:
	if e5 != e3 {
		at = e5
		goto gL
	}
	goto e6
gM:
	au = 0
	goto gN
gO:
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = 0
	u6 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(u6))) = e4
	u7 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(e4)+4)) = u7
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = au
	u8 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = u8
	goto gP
e7:
	av = lz
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(av)))
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	if u9 != 0 {
		goto gR
	}
	aw = av
gS:
	if e7 != aw {
		goto gT
	}
	e8 = av
gU:
	if e8 != e6 {
		av = e8
		goto gQ
	}
	goto e8
gR:
	aw = 0
	goto gS
gT:
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = 0
	va = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(va))) = e7
	vb = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = vb
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = aw
	vc = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = vc
	goto gU
e9:
	ax = lA
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ax)))
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if vd != 0 {
		goto gW
	}
	ay = ax
gX:
	if fa != ay {
		goto gY
	}
	fb = ax
gZ:
	if fb != e9 {
		ax = fb
		goto gV
	}
	goto fa
gW:
	ay = 0
	goto gX
gY:
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = 0
	ve = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(ve))) = fa
	vf = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = vf
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ay
	vg = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = vg
	goto gZ
fb:
	az = lB
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = *(*int32)(unsafe.Add(a, uint32(az)))
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	if vh != 0 {
		goto g1
	}
	aA = az
g2:
	if fd != aA {
		goto g3
	}
	fe = az
g4:
	if fe != fc {
		az = fe
		goto g0
	}
	goto fc
g1:
	aA = 0
	goto g2
g3:
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = 0
	vi = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, uint32(vi))) = fd
	vj = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, uint32(fd)+4)) = vj
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = aA
	vk = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = vk
	goto g4
fd:
	aB = lC
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aB)))
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if vl != 0 {
		goto g6
	}
	aC = aB
g7:
	if fg != aC {
		goto g8
	}
	fh = aB
g9:
	if fh != ff {
		aB = fh
		goto g5
	}
	goto fe
g6:
	aC = 0
	goto g7
g8:
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = 0
	vm = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(vm))) = fg
	vn = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(fg)+4)) = vn
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aC
	vo = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = vo
	goto g9
ff:
	aD = lD
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aD)))
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
	if vp != 0 {
		goto hb
	}
	aE = aD
hc:
	if fj != aE {
		goto hd
	}
	fk = aD
he:
	if fk != fi {
		aD = fk
		goto ha
	}
	goto fg
hb:
	aE = 0
	goto hc
hd:
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = 0
	vq = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(vq))) = fj
	vr = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = vr
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aE
	vs = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = vs
	goto he
fh:
	aF = lE
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aF)))
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+8)))
	if vt != 0 {
		goto hg
	}
	aG = aF
hh:
	if fm != aG {
		goto hi
	}
	fn = aF
hj:
	if fn != fl {
		aF = fn
		goto hf
	}
	goto fi
hg:
	aG = 0
	goto hh
hi:
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = 0
	vu = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(vu))) = fm
	vv = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(fm)+4)) = vv
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aG
	vw = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = vw
	goto hj
fj:
	aH = lF
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aH)))
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+8)))
	if vx != 0 {
		goto hl
	}
	aI = aH
hm:
	if fp != aI {
		goto hn
	}
	fq = aH
ho:
	if fq != fo {
		aH = fq
		goto hk
	}
	goto fk
hl:
	aI = 0
	goto hm
hn:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = 0
	vy = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	*(*int32)(unsafe.Add(a, uint32(vy))) = fp
	vz = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = vz
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aI
	vA = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = vA
	goto ho
fl:
	aJ = lG
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+8)))
	if vB != 0 {
		goto hq
	}
	aK = aJ
hr:
	if fs != aK {
		goto hs
	}
	ft = aJ
ht:
	if ft != fr {
		aJ = ft
		goto hp
	}
	goto fm
hq:
	aK = 0
	goto hr
hs:
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = 0
	vC = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*int32)(unsafe.Add(a, uint32(vC))) = fs
	vD = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*int32)(unsafe.Add(a, uint32(fs)+4)) = vD
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aK
	vE = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = vE
	goto ht
fn:
	aL = lH
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aL)))
	vF = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if vF != 0 {
		goto hv
	}
	aM = aL
hw:
	if fv != aM {
		goto hx
	}
	fw = aL
hy:
	if fw != fu {
		aL = fw
		goto hu
	}
	goto fo
hv:
	aM = 0
	goto hw
hx:
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = 0
	vG = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	*(*int32)(unsafe.Add(a, uint32(vG))) = fv
	vH = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	*(*int32)(unsafe.Add(a, uint32(fv)+4)) = vH
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aM
	vI = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = vI
	goto hy
fp:
	aN = lI
hz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aN)))
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+8)))
	if vJ != 0 {
		goto hA
	}
	aO = aN
hB:
	if fy != aO {
		goto hC
	}
	fz = aN
hD:
	if fz != fx {
		aN = fz
		goto hz
	}
	goto fq
hA:
	aO = 0
	goto hB
hC:
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = 0
	vK = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	*(*int32)(unsafe.Add(a, uint32(vK))) = fy
	vL = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = vL
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aO
	vM = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = vM
	goto hD
fr:
	aP = lJ
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aP)))
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	if vN != 0 {
		goto hF
	}
	aQ = aP
hG:
	if fB != aQ {
		goto hH
	}
	fC = aP
hI:
	if fC != fA {
		aP = fC
		goto hE
	}
	goto fs
hF:
	aQ = 0
	goto hG
hH:
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = 2
	vO = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	*(*int32)(unsafe.Add(a, uint32(vO))) = fB
	vP = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	*(*int32)(unsafe.Add(a, uint32(fB)+4)) = vP
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aQ
	vQ = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = vQ
	goto hI
ft:
	aR = lK
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aR)))
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	if vR != 0 {
		goto hK
	}
	aS = aR
hL:
	if fE != aS {
		goto hM
	}
	fF = aR
hN:
	if fF != fD {
		aR = fF
		goto hJ
	}
	goto fu
hK:
	aS = 0
	goto hL
hM:
	*(*int64)(unsafe.Add(a, uint32(aR)+16)) = -523986010112
	vS = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	*(*int32)(unsafe.Add(a, uint32(vS))) = fE
	vT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	*(*int32)(unsafe.Add(a, uint32(fE)+4)) = vT
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aS
	vU = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = vU
	goto hN
fv:
	vW = *(*int32)(unsafe.Add(a, uint32(cj)+940))
	fG = vW
	lM = lL << 2
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(fG)))
	ck = *(*int32)(unsafe.Add(a, uint32(bu)+2308))
	if ck == 0 {
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ck)+144))
	if aT == 0 {
		goto F
	}
	fH = aT + 32
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+16))
	if fI != 0 {
		goto hP
	}
hQ:
	*(*int64)(unsafe.Add(a, uint32(fH)+20)) = 0
	wo = 1
	*(*uint8)(unsafe.Add(a, uint32(aT)+27)) = uint8(wo)
	lV = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+72)) = lV
	*(*uint8)(unsafe.Add(a, uint32(aT)+25)) = uint8(lV)
	wp = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if wp != 0 {
		goto hR
	}
hS:
	cn = *(*int32)(unsafe.Add(a, uint32(ck)+144))
	lW = 0
	*(*int32)(unsafe.Add(a, uint32(ck)+144)) = lW
	if cn == lW {
		goto F
	}
	wr = *(*int32)(unsafe.Add(a, uint32(cn)))
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	m.StepsLeft = b - 1
	wt = m.T0[ws].(func(*base.Module, int32) int32)(m, cn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cn)
	a = m.M
	b = m.StepsLeft
F:
	lX = *(*int32)(unsafe.Add(a, uint32(bu)+1756))
	if lX == 0 {
		goto g
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bu)+1752))
	co = fJ
hT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lY = *(*int32)(unsafe.Add(a, uint32(co)))
	wu = *(*int32)(unsafe.Add(a, uint32(lY)+64))
	if wu != 0 {
		goto hU
	}
	fZ = co + 4
	if uint32(fZ) < uint32(fJ) {
		goto g
	}
	if uint32(fZ) < uint32(fJ+lX<<2) {
		co = fZ
		goto hT
	}
g:
	mk = 4
	ml = lM - mk
	if ml != 0 {
		fG = fG + mk
		lM = ml
		goto hO
	}
	goto fw
hP:
	vX = m.G1
	lN = vX + 172
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+8)))
	lO = int32(1) << (uint(32-vY) % 32)
	cl = fI + lO<<2
	cm = fI
	lP = lO
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if uint32(vZ) < 2 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	if aU == 0 {
		goto r
	}
	bv = aU & -1048576
	v0 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if v0 == 0 {
		goto hW
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(aU-8)))
	lQ = v1 & -4
hX:
	v2 = *(*int32)(unsafe.Add(a, uint32(lQ)))
	v3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v2)+8))))
	if v3 == 0 {
		goto r
	}
	v4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bv+int32(uint32(aU)>>6)&16380-192)))))
	if int32(uint32(v4)>>(uint(int32(uint32(aU)>>3))%32))&1 != 0 {
		goto r
	}
	lR = *(*int32)(unsafe.Add(a, uint32(bv)+32))
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(lR)+16)))
	if v5 == 1 {
		goto hY
	}
hZ:
	v9 = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(aU&-4096)+4)))
	wb = *(*int32)(unsafe.Add(a, uint32(wa<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, v9, aU, wb)
	a = m.M
	b = m.StepsLeft
r:
	aV = *(*int32)(unsafe.Add(a, uint32(cl)))
	if aV == 0 {
		goto m
	}
	bw = aV & -1048576
	wc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if wc == 0 {
		goto h0
	}
	wd = *(*int32)(unsafe.Add(a, uint32(aV-8)))
	lS = wd & -4
h1:
	we = *(*int32)(unsafe.Add(a, uint32(lS)))
	wf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(we)+8))))
	if wf == 0 {
		goto m
	}
	wg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bw+int32(uint32(aV)>>6)&16380-192)))))
	if int32(uint32(wg)>>(uint(int32(uint32(aV)>>3))%32))&1 != 0 {
		goto m
	}
	lT = *(*int32)(unsafe.Add(a, uint32(bw)+32))
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(lT)+16)))
	if wh == 1 {
		goto h2
	}
h3:
	wl = *(*int32)(unsafe.Add(a, uint32(lT)+4))
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(aV&-4096)+4)))
	wn = *(*int32)(unsafe.Add(a, uint32(wm<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, wl, aV, wn)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	lU = lP - 1
	if lU != 0 {
		cl = cl + 8
		cm = cm + 4
		lP = lU
		goto hV
	}
	goto hQ
hW:
	lQ = bv + 32
	goto hX
hY:
	v6 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)+68))
	v8 = *(*int32)(unsafe.Add(a, uint32(lN)))
	if v7 != v8 {
		goto r
	}
	goto hZ
h0:
	lS = bw + 32
	goto h1
h2:
	wi = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	wj = *(*int32)(unsafe.Add(a, uint32(wi)+68))
	wk = *(*int32)(unsafe.Add(a, uint32(lN)))
	if wj != wk {
		goto m
	}
	goto h3
hR:
	wq = 0
	*(*uint8)(unsafe.Add(a, uint32(aT)+24)) = uint8(wq)
	goto hS
hU:
	lZ = co
	cp = lY
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wv = *(*int32)(unsafe.Add(a, uint32(cp)+60))
	fK = wv
h5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	l1 = *(*int32)(unsafe.Add(a, uint32(fL)+656))
	if l1 != 0 {
		goto h6
	}
h7:
	T = *(*int32)(unsafe.Add(a, uint32(fL)+208))
	if T != 0 {
		goto h8
	}
h9:
	U = *(*int32)(unsafe.Add(a, uint32(fL)+80))
	if U != 0 {
		goto ia
	}
ib:
	fV = fK + 4
	mh = *(*int32)(unsafe.Add(a, uint32(cp)+60))
	if uint32(mh) <= uint32(fV) {
		goto ic
	}
id:
	fW = lZ + 4
	fX = *(*int32)(unsafe.Add(a, uint32(bu)+1752))
	if uint32(fW) < uint32(fX) {
		goto g
	}
	xN = *(*int32)(unsafe.Add(a, uint32(bu)+1756))
	mi = fX + xN<<2
	if uint32(mi) <= uint32(fW) {
		goto g
	}
	cC = fW
ie:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mj = *(*int32)(unsafe.Add(a, uint32(cC)))
	xO = *(*int32)(unsafe.Add(a, uint32(mj)+64))
	if xO != 0 {
		lZ = cC
		cp = mj
		goto h4
	}
	fY = cC + 4
	if uint32(fY) < uint32(fX) {
		goto g
	}
	if uint32(fY) < uint32(mi) {
		cC = fY
		goto ie
	}
	goto g
h6:
	ae = l1 + 8
	fM = *(*int32)(unsafe.Add(a, uint32(ae)+48))
	if fM != 0 {
		goto ig
	}
ih:
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+72)) = l6
	*(*int64)(unsafe.Add(a, uint32(ae)+52)) = 0
	wT = 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+27)) = uint8(wT)
	*(*uint8)(unsafe.Add(a, uint32(ae)+25)) = uint8(l6)
	wU = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if wU != 0 {
		goto ii
	}
ij:
	goto h7
ig:
	ww = m.G1
	l2 = ww + 172
	wx = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+40)))
	l3 = int32(1) << (uint(32-wx) % 32)
	cq = fM
	cr = fM + l3<<2
	l4 = l3
ik:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wy = *(*int32)(unsafe.Add(a, uint32(cq)))
	if uint32(wy) < 2 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	if a9 == 0 {
		goto n
	}
	cs = a9 & -1048576
	wz = *(*int32)(unsafe.Add(a, uint32(cs)))
	if wz != 0 {
		goto n
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cs)+32))
	wA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fN)+8))))
	if wA == 0 {
		goto n
	}
	wB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cs+int32(uint32(a9)>>6)&16380-192)))))
	if int32(uint32(wB)>>(uint(int32(uint32(a9)>>3))%32))&1 != 0 {
		goto n
	}
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+16)))
	if wC == 1 {
		goto il
	}
im:
	wG = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(a9&-4096)+4)))
	wI = *(*int32)(unsafe.Add(a, uint32(wH<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, wG, a9, wI)
	a = m.M
	b = m.StepsLeft
n:
	ba = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ba == 0 {
		goto h
	}
	ct = ba & -1048576
	wJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if wJ != 0 {
		goto h
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ct)+32))
	wK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fO)+8))))
	if wK == 0 {
		goto h
	}
	wL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ct+int32(uint32(ba)>>6)&16380-192)))))
	if int32(uint32(wL)>>(uint(int32(uint32(ba)>>3))%32))&1 != 0 {
		goto h
	}
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(fO)+16)))
	if wM == 1 {
		goto in
	}
io:
	wQ = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(ba&-4096)+4)))
	wS = *(*int32)(unsafe.Add(a, uint32(wR<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, wQ, ba, wS)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	l5 = l4 - 1
	if l5 != 0 {
		cq = cq + 4
		cr = cr + 8
		l4 = l5
		goto ik
	}
	goto ih
il:
	wD = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	wE = *(*int32)(unsafe.Add(a, uint32(wD)+68))
	wF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if wE != wF {
		goto n
	}
	goto im
in:
	wN = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	wO = *(*int32)(unsafe.Add(a, uint32(wN)+68))
	wP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if wO != wP {
		goto h
	}
	goto io
ii:
	wV = 0
	*(*uint8)(unsafe.Add(a, uint32(ae)+24)) = uint8(wV)
	goto ij
h8:
	fP = *(*int32)(unsafe.Add(a, uint32(T)+48))
	if fP != 0 {
		goto ip
	}
iq:
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(T)+72)) = mb
	*(*int64)(unsafe.Add(a, uint32(T)+52)) = 0
	xj = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+27)) = uint8(xj)
	*(*uint8)(unsafe.Add(a, uint32(T)+25)) = uint8(mb)
	xk = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if xk != 0 {
		goto ir
	}
is:
	goto h9
ip:
	wW = m.G1
	l7 = wW + 172
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(T)+40)))
	l8 = int32(1) << (uint(32-wX) % 32)
	cu = fP
	cv = fP + l8<<2
	l9 = l8
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wY = *(*int32)(unsafe.Add(a, uint32(cu)))
	if uint32(wY) < 2 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(cv+4)))
	if bb == 0 {
		goto o
	}
	cw = bb & -1048576
	wZ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if wZ != 0 {
		goto o
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cw)+32))
	w0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fQ)+8))))
	if w0 == 0 {
		goto o
	}
	w1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cw+int32(uint32(bb)>>6)&16380-192)))))
	if int32(uint32(w1)>>(uint(int32(uint32(bb)>>3))%32))&1 != 0 {
		goto o
	}
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+16)))
	if w2 == 1 {
		goto iu
	}
iv:
	w6 = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(bb&-4096)+4)))
	w8 = *(*int32)(unsafe.Add(a, uint32(w7<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, w6, bb, w8)
	a = m.M
	b = m.StepsLeft
o:
	bc = *(*int32)(unsafe.Add(a, uint32(cv)))
	if bc == 0 {
		goto i
	}
	cx = bc & -1048576
	w9 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if w9 != 0 {
		goto i
	}
	fR = *(*int32)(unsafe.Add(a, uint32(cx)+32))
	xa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fR)+8))))
	if xa == 0 {
		goto i
	}
	xb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cx+int32(uint32(bc)>>6)&16380-192)))))
	if int32(uint32(xb)>>(uint(int32(uint32(bc)>>3))%32))&1 != 0 {
		goto i
	}
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+16)))
	if xc == 1 {
		goto iw
	}
ix:
	xg = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(bc&-4096)+4)))
	xi = *(*int32)(unsafe.Add(a, uint32(xh<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, xg, bc, xi)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	ma = l9 - 1
	if ma != 0 {
		cu = cu + 4
		cv = cv + 8
		l9 = ma
		goto it
	}
	goto iq
iu:
	w3 = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)+68))
	w5 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if w4 != w5 {
		goto o
	}
	goto iv
iw:
	xd = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+68))
	xf = *(*int32)(unsafe.Add(a, uint32(l7)))
	if xe != xf {
		goto i
	}
	goto ix
ir:
	xl = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+24)) = uint8(xl)
	goto is
ia:
	fS = *(*int32)(unsafe.Add(a, uint32(U)+48))
	if fS != 0 {
		goto iy
	}
iz:
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(U)+72)) = mg
	*(*int64)(unsafe.Add(a, uint32(U)+52)) = 0
	xJ = 1
	*(*uint8)(unsafe.Add(a, uint32(U)+27)) = uint8(xJ)
	*(*uint8)(unsafe.Add(a, uint32(U)+25)) = uint8(mg)
	xK = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if xK != 0 {
		goto iA
	}
iB:
	goto ib
iy:
	xm = m.G1
	mc = xm + 172
	xn = int32(*(*uint8)(unsafe.Add(a, uint32(U)+40)))
	md = int32(1) << (uint(32-xn) % 32)
	cy = fS
	cz = fS + md<<2
	me = md
iC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xo = *(*int32)(unsafe.Add(a, uint32(cy)))
	if uint32(xo) < 2 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(cz+4)))
	if bd == 0 {
		goto p
	}
	cA = bd & -1048576
	xp = *(*int32)(unsafe.Add(a, uint32(cA)))
	if xp != 0 {
		goto p
	}
	fT = *(*int32)(unsafe.Add(a, uint32(cA)+32))
	xq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fT)+8))))
	if xq == 0 {
		goto p
	}
	xr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cA+int32(uint32(bd)>>6)&16380-192)))))
	if int32(uint32(xr)>>(uint(int32(uint32(bd)>>3))%32))&1 != 0 {
		goto p
	}
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+16)))
	if xs == 1 {
		goto iD
	}
iE:
	xw = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(bd&-4096)+4)))
	xy = *(*int32)(unsafe.Add(a, uint32(xx<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, xw, bd, xy)
	a = m.M
	b = m.StepsLeft
p:
	be = *(*int32)(unsafe.Add(a, uint32(cz)))
	if be == 0 {
		goto j
	}
	cB = be & -1048576
	xz = *(*int32)(unsafe.Add(a, uint32(cB)))
	if xz != 0 {
		goto j
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cB)+32))
	xA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fU)+8))))
	if xA == 0 {
		goto j
	}
	xB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cB+int32(uint32(be)>>6)&16380-192)))))
	if int32(uint32(xB)>>(uint(int32(uint32(be)>>3))%32))&1 != 0 {
		goto j
	}
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+16)))
	if xC == 1 {
		goto iF
	}
iG:
	xG = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	xH = int32(*(*uint8)(unsafe.Add(a, uint32(be&-4096)+4)))
	xI = *(*int32)(unsafe.Add(a, uint32(xH<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, xG, be, xI)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	mf = me - 1
	if mf != 0 {
		cy = cy + 4
		cz = cz + 8
		me = mf
		goto iC
	}
	goto iz
iD:
	xt = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	xu = *(*int32)(unsafe.Add(a, uint32(xt)+68))
	xv = *(*int32)(unsafe.Add(a, uint32(mc)))
	if xu != xv {
		goto p
	}
	goto iE
iF:
	xD = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	xE = *(*int32)(unsafe.Add(a, uint32(xD)+68))
	xF = *(*int32)(unsafe.Add(a, uint32(mc)))
	if xE != xF {
		goto j
	}
	goto iG
iA:
	xL = 0
	*(*uint8)(unsafe.Add(a, uint32(U)+24)) = uint8(xL)
	goto iB
ic:
	xM = *(*int32)(unsafe.Add(a, uint32(cp)+64))
	if uint32(fV) < uint32(mh+xM<<2) {
		fK = fV
		goto h5
	}
	goto id
fx:
	mq = 3
	cD = f0
	mr = 0 - (int32(uint32(f1)>>(uint(mq)%32))+1)&mq
iH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ms = 4
	xT = *(*int32)(unsafe.Add(a, uint32(cD+ms)))
	xU = *(*int32)(unsafe.Add(a, uint32(cD)))
	m.StepsLeft = b - 1
	m.T0[xU].(func(*base.Module, int32, int32))(m, o+ms, xT)
	a = m.M
	b = m.StepsLeft
	mt = cD + 8
	mu = mr + 1
	if mu != 0 {
		cD = mt
		mr = mu
		goto iH
	}
	mv = mt
	goto fy
fA:
	x4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
	m.StepsLeft = b - 1
	x5 = m.T0[mz].(func(*base.Module, int32, int32, int32) int32)(m, o+4, o+32, x4)
	a = m.M
	b = m.StepsLeft
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+64)))
	if 3 <= uint32(x6) {
		goto gr
	}
	goto fB
fC:
	f5 = f3
	mF = 0 - (int32(uint32(f4)>>2)+1)&7
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yb = *(*int32)(unsafe.Add(a, uint32(f5)))
	mG = 1
	*(*uint8)(unsafe.Add(a, uint32(yb)+2316)) = uint8(mG)
	mH = f5 + 4
	mI = mF + mG
	if mI != 0 {
		f5 = mH
		mF = mI
		goto iI
	}
	mJ = mH
	goto fD
fF:
	*(*int64)(unsafe.Add(a, uint32(l0)+4076)) = 4294967298
	goto fG
bf:
	mN = m.G0
	E = mN + -64
	m.G0 = E
	yo = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45])))
	if yo == 0 {
		goto aB
	}
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(E)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(E)+56)) = ad
	yp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = ad
	m.StepsLeft = b - 1
	yq = Fn3480(m, yp, mN+-48)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = ad
	yr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(E))) = ad
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = ad
	m.StepsLeft = b - 1
	ys = Fn3480(m, yr, E)
	a = m.M
	b = m.StepsLeft
	cH = 0
	m.StepsLeft = b - 1
	Fn3678(m, cG, cG, cH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3678(m, cG, l0+5896, cH)
	a = m.M
	b = m.StepsLeft
	yt = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	m.StepsLeft = b - 1
	Fn3489(m, yt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))) = cH
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66]))) = cH
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))) = ad
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[68]))))
	if yu == 1 {
		goto iJ
	}
iK:
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[69]))) = dm
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = dm
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[71]))) = dm
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[72]))) = dm
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	yv = int32(*(*uint8)(unsafe.Add(a, uint32(f6)+uint32(_consts[74]))))
	if yv == 1 {
		goto iL
	}
	bf = f6
iM:
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+3184)))
	if yy != 1 {
		goto aB
	}
	yz = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bf)+3188)), base.Ui32(int32(1))))
	mO = *(*int32)(unsafe.Add(a, uint32(bf)+112))
	mP = mO << 2
	f7 = *(*int32)(unsafe.Add(a, uint32(bf)+108))
	if mO == 0 {
		f8 = f7
		goto aC
	}
	cI = f7
	mQ = mP
iN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yA = *(*int32)(unsafe.Add(a, uint32(cI)))
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(yA)+16)))
	if yB != 1 {
		f8 = cI
		goto aC
	}
	mR = 4
	mS = mQ - mR
	if mS != 0 {
		cI = cI + mR
		mQ = mS
		goto iN
	}
aD:
	yD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bf)+3188)), base.Ui32(int32(1))))
aB:
	m.G0 = E - -64
	goto bg
iJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[75]))) = 0
	goto iK
iL:
	yw = 0
	*(*uint16)(unsafe.Add(a, uint32(f6)+uint32(_consts[76]))) = uint16(yw)
	yx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	bf = yx
	goto iM
aC:
	mT = mP + f7
	if f8 == mT {
		goto aD
	}
	f9 = f8
iO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yC = *(*int32)(unsafe.Add(a, uint32(f9)))
	m.StepsLeft = b - 1
	Fn3679(m, cG, yC)
	a = m.M
	b = m.StepsLeft
	mU = f9 + 4
	if mU != mT {
		f9 = mU
		goto iO
	}
	goto aD
iP:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	if h != 0 {
		goto iQ
	}
iR:
	m.G0 = v + 48
	m.StepsLeft = b
	return
a:
	BU = m.G1
	*(*int32)(unsafe.Add(a, uint32(BU+40))) = am
	goto aa
k:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609941
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8610234
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	AI = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d)+3188)), base.Ui32(int32(1))))
	hq = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77])))
	oP = c5 & 128
	AJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	oQ = c5 & 15
	if oQ == hq {
		hs = hq
		ht = hq
		goto G
	}
	oR = m.G1
	c6 = oR + 52
	AK = *(*int32)(unsafe.Add(a, uint32(c6)+20))
	oS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
	if AK != oS&1073741823 {
		hw = 63
		goto H
	}
	if c5&3 != 1 {
		goto aF
	}
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[80])))
	if oT == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = oT - 1
	hx = 0
iS:
	if hx == 0 {
		goto iT
	}
	am = hx
	goto a
bh:
	Dz = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = Dz
	DA = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = DA
	m.StepsLeft = b - 1
	yE = Fn3478(m, l0+5512, c+124, c+88)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(c)+140))
	ga = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(V)))
	mY = cJ & 128
	yF = *(*int32)(unsafe.Add(a, uint32(V)+8))
	mZ = cJ & 15
	if mZ == ga {
		gc = ga
		gd = ga
		goto I
	}
	m0 = m.G1
	cK = m0 + 52
	yG = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	m1 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if yG != m1&1073741823 {
		gh = 63
		goto J
	}
	if cJ&3 != 1 {
		goto aG
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if m2 == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = m2 - 1
	gi = 0
iU:
	if gi == 0 {
		goto iV
	}
	am = gi
	goto a
J:
	gi = gh
	goto iU
I:
	ge = V + 4
iW:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	yH = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ge))), base.Ui32(gf), base.Ui32(gc)))
	if gf != yH {
		goto iW
	}
	gg = 0
	if base.B2i32(mZ == gg)|base.B2i32(mY == gg) == gg {
		goto iX
	}
iY:
	cL = 0
	if base.B2i32(yF == cL)&base.B2i32(cL <= gf) != 0 {
		gh = cL
		goto J
	}
	yI = base.AtomicNotify(m, ge, int32(0), int32(1))
	gh = cL
	goto J
aG:
	if mY != 0 {
		goto iZ
	}
i0:
	m3 = m1 << 1 & (cJ << 29) >> 31 & 2147483647
	m4 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(V)+16))
	*(*int32)(unsafe.Add(a, uint32(m4))) = gb
	if gb == m0+124 {
		gc = m3
		gd = cK
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(gb-4))) = m4
	gc = m3
	gd = cK
	goto I
iZ:
	*(*int32)(unsafe.Add(a, uint32(cK)+80)) = V + 16
	goto i0
iX:
	*(*int32)(unsafe.Add(a, uint32(gd)+80)) = 0
	goto iY
iV:
	yJ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if yJ != 0 {
		goto i1
	}
i2:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if mW != m7 {
		goto i3
	}
i4:
	qW = 0
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = qW
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = qW
	m8 = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = m8
	m9 = c + 136
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = m9
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4294967296
	m.StepsLeft = b - 1
	na = Fn1044(m, m8)
	a = m.M
	b = m.StepsLeft
	if na == 0 {
		goto i5
	}
	al = na
	goto b
i1:
	gj = 0
	m5 = 0
i6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yK = *(*int32)(unsafe.Add(a, uint32(c)+124))
	yL = *(*int32)(unsafe.Add(a, uint32(yK+gj)))
	yM = *(*int32)(unsafe.Add(a, _consts[52]))
	yN = *(*int32)(unsafe.Add(a, uint32(yM)+324))
	m.StepsLeft = b - 1
	m.T0[yN].(func(*base.Module, int32))(m, yL)
	a = m.M
	b = m.StepsLeft
	m6 = m5 + 1
	yO = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if uint32(m6) < uint32(yO) {
		gj = gj + 4
		m5 = m6
		goto i6
	}
	goto i2
i3:
	m.StepsLeft = b - 1
	Fn1062(m, m7)
	a = m.M
	b = m.StepsLeft
	goto i4
i5:
	DB = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = DB
	DC = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = DC
	m.StepsLeft = b - 1
	yP = Fn3478(m, l0+5632, c+124, c+72)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(c)+140))
	gk = 0
	cM = *(*int32)(unsafe.Add(a, uint32(W)))
	nb = cM & 128
	yQ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	nc = cM & 15
	if nc == gk {
		gm = gk
		gn = gk
		goto K
	}
	nd = m.G1
	cN = nd + 52
	yR = *(*int32)(unsafe.Add(a, uint32(cN)+20))
	ne = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if yR != ne&1073741823 {
		gs = 63
		goto L
	}
	if cM&3 != 1 {
		goto aH
	}
	nf = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if nf == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = nf - 1
	gt = 0
i7:
	if gt == 0 {
		goto i8
	}
	am = gt
	goto a
L:
	gt = gs
	goto i7
K:
	gp = W + 4
i9:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	yS = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(gp))), base.Ui32(gq), base.Ui32(gm)))
	if gq != yS {
		goto i9
	}
	gr = 0
	if base.B2i32(nc == gr)|base.B2i32(nb == gr) == gr {
		goto ja
	}
jb:
	cO = 0
	if base.B2i32(yQ == cO)&base.B2i32(cO <= gq) != 0 {
		gs = cO
		goto L
	}
	yT = base.AtomicNotify(m, gp, int32(0), int32(1))
	gs = cO
	goto L
aH:
	if nb != 0 {
		goto jc
	}
jd:
	ng = ne << 1 & (cM << 29) >> 31 & 2147483647
	nh = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(W)+16))
	*(*int32)(unsafe.Add(a, uint32(nh))) = gl
	if gl == nd+124 {
		gm = ng
		gn = cN
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(gl-4))) = nh
	gm = ng
	gn = cN
	goto K
jc:
	*(*int32)(unsafe.Add(a, uint32(cN)+80)) = W + 16
	goto jd
ja:
	*(*int32)(unsafe.Add(a, uint32(gn)+80)) = 0
	goto jb
i8:
	yU = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if yU != 0 {
		goto je
	}
jf:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	nl = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if m9 != nl {
		goto jg
	}
jh:
	qX = 0
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = qX
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = qX
	nm = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = nm
	nn = c + 136
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = nn
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4294967296
	m.StepsLeft = b - 1
	no = Fn1044(m, nm)
	a = m.M
	b = m.StepsLeft
	if no == 0 {
		goto ji
	}
	al = no
	goto b
je:
	ni = 0
	gu = ni
	nj = ni
jj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yV = *(*int32)(unsafe.Add(a, uint32(c)+124))
	yW = *(*int32)(unsafe.Add(a, uint32(yV+gu)))
	yX = *(*int32)(unsafe.Add(a, _consts[52]))
	yY = *(*int32)(unsafe.Add(a, uint32(yX)+324))
	m.StepsLeft = b - 1
	m.T0[yY].(func(*base.Module, int32))(m, yW)
	a = m.M
	b = m.StepsLeft
	nk = nj + 1
	yZ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if uint32(nk) < uint32(yZ) {
		gu = gu + 4
		nj = nk
		goto jj
	}
	goto jf
jg:
	m.StepsLeft = b - 1
	Fn1062(m, nl)
	a = m.M
	b = m.StepsLeft
	goto jh
ji:
	DD = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = DD
	DE = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = DE
	m.StepsLeft = b - 1
	y0 = Fn3478(m, l0+5448, c+124, c+56)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(c)+140))
	gv = 0
	cP = *(*int32)(unsafe.Add(a, uint32(X)))
	np = cP & 128
	y1 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	nq = cP & 15
	if nq == gv {
		gx = gv
		gy = gv
		goto M
	}
	nr = m.G1
	cQ = nr + 52
	y2 = *(*int32)(unsafe.Add(a, uint32(cQ)+20))
	ns = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if y2 != ns&1073741823 {
		gC = 63
		goto N
	}
	if cP&3 != 1 {
		goto aI
	}
	nt = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if nt == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = nt - 1
	gD = 0
jk:
	if gD == 0 {
		goto jl
	}
	am = gD
	goto a
N:
	gD = gC
	goto jk
M:
	gz = X + 4
jm:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	y3 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(gz))), base.Ui32(gA), base.Ui32(gx)))
	if gA != y3 {
		goto jm
	}
	gB = 0
	if base.B2i32(nq == gB)|base.B2i32(np == gB) == gB {
		goto jn
	}
jo:
	cR = 0
	if base.B2i32(y1 == cR)&base.B2i32(cR <= gA) != 0 {
		gC = cR
		goto N
	}
	y4 = base.AtomicNotify(m, gz, int32(0), int32(1))
	gC = cR
	goto N
aI:
	if np != 0 {
		goto jp
	}
jq:
	nu = ns << 1 & (cP << 29) >> 31 & 2147483647
	nv = *(*int32)(unsafe.Add(a, uint32(X)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(X)+16))
	*(*int32)(unsafe.Add(a, uint32(nv))) = gw
	if gw == nr+124 {
		gx = nu
		gy = cQ
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(gw-4))) = nv
	gx = nu
	gy = cQ
	goto M
jp:
	*(*int32)(unsafe.Add(a, uint32(cQ)+80)) = X + 16
	goto jq
jn:
	*(*int32)(unsafe.Add(a, uint32(gy)+80)) = 0
	goto jo
jl:
	y5 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if y5 != 0 {
		goto jr
	}
js:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	nz = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if nn != nz {
		goto jt
	}
ju:
	qY = 0
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = qY
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = qY
	nA = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = nA
	nB = c + 136
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = nB
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4294967296
	m.StepsLeft = b - 1
	nC = Fn1044(m, nA)
	a = m.M
	b = m.StepsLeft
	if nC == 0 {
		goto jv
	}
	al = nC
	goto b
jr:
	nw = 0
	gE = nw
	nx = nw
jw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	y7 = *(*int32)(unsafe.Add(a, uint32(y6+gE)))
	y8 = *(*int32)(unsafe.Add(a, _consts[52]))
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)+324))
	m.StepsLeft = b - 1
	m.T0[y9].(func(*base.Module, int32))(m, y7)
	a = m.M
	b = m.StepsLeft
	ny = nx + 1
	za = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if uint32(ny) < uint32(za) {
		gE = gE + 4
		nx = ny
		goto jw
	}
	goto js
jt:
	m.StepsLeft = b - 1
	Fn1062(m, nz)
	a = m.M
	b = m.StepsLeft
	goto ju
jv:
	DF = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = DF
	DG = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = DG
	m.StepsLeft = b - 1
	zb = Fn3478(m, l0+5696, c+124, c+40)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(c)+140))
	gF = 0
	cS = *(*int32)(unsafe.Add(a, uint32(Y)))
	nD = cS & 128
	zc = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	nE = cS & 15
	if nE == gF {
		gH = gF
		gI = gF
		goto O
	}
	nF = m.G1
	cT = nF + 52
	zd = *(*int32)(unsafe.Add(a, uint32(cT)+20))
	nG = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if zd != nG&1073741823 {
		gM = 63
		goto P
	}
	if cS&3 != 1 {
		goto aJ
	}
	nH = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if nH == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = nH - 1
	gN = 0
jx:
	if gN == 0 {
		goto jy
	}
	am = gN
	goto a
P:
	gN = gM
	goto jx
O:
	gJ = Y + 4
jz:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	ze = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(gJ))), base.Ui32(gK), base.Ui32(gH)))
	if gK != ze {
		goto jz
	}
	gL = 0
	if base.B2i32(nE == gL)|base.B2i32(nD == gL) == gL {
		goto jA
	}
jB:
	cU = 0
	if base.B2i32(zc == cU)&base.B2i32(cU <= gK) != 0 {
		gM = cU
		goto P
	}
	zf = base.AtomicNotify(m, gJ, int32(0), int32(1))
	gM = cU
	goto P
aJ:
	if nD != 0 {
		goto jC
	}
jD:
	nI = nG << 1 & (cS << 29) >> 31 & 2147483647
	nJ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = gG
	if gG == nF+124 {
		gH = nI
		gI = cT
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(gG-4))) = nJ
	gH = nI
	gI = cT
	goto O
jC:
	*(*int32)(unsafe.Add(a, uint32(cT)+80)) = Y + 16
	goto jD
jA:
	*(*int32)(unsafe.Add(a, uint32(gI)+80)) = 0
	goto jB
jy:
	zg = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if zg != 0 {
		goto jE
	}
jF:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	nN = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if nB != nN {
		goto jG
	}
jH:
	zm = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+uint32(_consts[81]))), uint32(zm))
	qZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = qZ
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = qZ
	nO = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = nO
	nP = c + 136
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = nP
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4294967296
	m.StepsLeft = b - 1
	nQ = Fn1044(m, nO)
	a = m.M
	b = m.StepsLeft
	if nQ == 0 {
		goto jI
	}
	al = nQ
	goto b
jE:
	nK = 0
	gO = nK
	nL = nK
jJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zh = *(*int32)(unsafe.Add(a, uint32(c)+124))
	zi = *(*int32)(unsafe.Add(a, uint32(zh+gO)))
	zj = *(*int32)(unsafe.Add(a, _consts[52]))
	zk = *(*int32)(unsafe.Add(a, uint32(zj)+324))
	m.StepsLeft = b - 1
	m.T0[zk].(func(*base.Module, int32))(m, zi)
	a = m.M
	b = m.StepsLeft
	nM = nL + 1
	zl = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if uint32(nM) < uint32(zl) {
		gO = gO + 4
		nL = nM
		goto jJ
	}
	goto jF
jG:
	m.StepsLeft = b - 1
	Fn1062(m, nN)
	a = m.M
	b = m.StepsLeft
	goto jH
jI:
	DH = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = DH
	DI = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = DI
	m.StepsLeft = b - 1
	zn = Fn3478(m, l0+5376, c+124, c+24)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(c)+140))
	gP = 0
	cV = *(*int32)(unsafe.Add(a, uint32(Z)))
	nR = cV & 128
	zo = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	nS = cV & 15
	if nS == gP {
		gR = gP
		gS = gP
		goto Q
	}
	nT = m.G1
	cW = nT + 52
	zp = *(*int32)(unsafe.Add(a, uint32(cW)+20))
	nU = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if zp != nU&1073741823 {
		gW = 63
		goto R
	}
	if cV&3 != 1 {
		goto aK
	}
	nV = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if nV == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = nV - 1
	gX = 0
jK:
	if gX == 0 {
		goto jL
	}
	am = gX
	goto a
R:
	gX = gW
	goto jK
Q:
	gT = Z + 4
jM:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	zq = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(gT))), base.Ui32(gU), base.Ui32(gR)))
	if gU != zq {
		goto jM
	}
	gV = 0
	if base.B2i32(nS == gV)|base.B2i32(nR == gV) == gV {
		goto jN
	}
jO:
	cX = 0
	if base.B2i32(zo == cX)&base.B2i32(cX <= gU) != 0 {
		gW = cX
		goto R
	}
	zr = base.AtomicNotify(m, gT, int32(0), int32(1))
	gW = cX
	goto R
aK:
	if nR != 0 {
		goto jP
	}
jQ:
	nW = nU << 1 & (cV << 29) >> 31 & 2147483647
	nX = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	*(*int32)(unsafe.Add(a, uint32(nX))) = gQ
	if gQ == nT+124 {
		gR = nW
		gS = cW
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(gQ-4))) = nX
	gR = nW
	gS = cW
	goto Q
jP:
	*(*int32)(unsafe.Add(a, uint32(cW)+80)) = Z + 16
	goto jQ
jN:
	*(*int32)(unsafe.Add(a, uint32(gS)+80)) = 0
	goto jO
jL:
	zs = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if zs != 0 {
		goto jR
	}
jS:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if nP != n1 {
		goto jT
	}
jU:
	n2 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+uint32(_consts[81]))), uint32(n2))
	zy = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))), uint32(zy))
	q0 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = q0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = q0
	n3 = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = n3
	n4 = c + 136
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = n4
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4294967296
	m.StepsLeft = b - 1
	n5 = Fn1044(m, n3)
	a = m.M
	b = m.StepsLeft
	if n5 == n2 {
		goto jV
	}
	al = n5
	goto b
jR:
	nY = 0
	gY = nY
	nZ = nY
jW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zt = *(*int32)(unsafe.Add(a, uint32(c)+124))
	zu = *(*int32)(unsafe.Add(a, uint32(zt+gY)))
	zv = *(*int32)(unsafe.Add(a, _consts[52]))
	zw = *(*int32)(unsafe.Add(a, uint32(zv)+324))
	m.StepsLeft = b - 1
	m.T0[zw].(func(*base.Module, int32))(m, zu)
	a = m.M
	b = m.StepsLeft
	n0 = nZ + 1
	zx = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if uint32(n0) < uint32(zx) {
		gY = gY + 4
		nZ = n0
		goto jW
	}
	goto jS
jT:
	m.StepsLeft = b - 1
	Fn1062(m, n1)
	a = m.M
	b = m.StepsLeft
	goto jU
jV:
	DJ = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = DJ
	DK = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = DK
	m.StepsLeft = b - 1
	zz = Fn3478(m, l0+5760, c+124, c+8)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(c)+140))
	gZ = 0
	cY = *(*int32)(unsafe.Add(a, uint32(aa)))
	n6 = cY & 128
	zA = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	n7 = cY & 15
	if n7 == gZ {
		g1 = gZ
		g2 = gZ
		goto S
	}
	n8 = m.G1
	cZ = n8 + 52
	zB = *(*int32)(unsafe.Add(a, uint32(cZ)+20))
	n9 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if zB != n9&1073741823 {
		g6 = 63
		goto T
	}
	if cY&3 != 1 {
		goto aL
	}
	oa = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if oa == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = oa - 1
	g7 = 0
jX:
	if g7 == 0 {
		goto jY
	}
	am = g7
	goto a
T:
	g7 = g6
	goto jX
S:
	g3 = aa + 4
jZ:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	zC = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g3))), base.Ui32(g4), base.Ui32(g1)))
	if g4 != zC {
		goto jZ
	}
	g5 = 0
	if base.B2i32(n7 == g5)|base.B2i32(n6 == g5) == g5 {
		goto j0
	}
j1:
	c0 = 0
	if base.B2i32(zA == c0)&base.B2i32(c0 <= g4) != 0 {
		g6 = c0
		goto T
	}
	zD = base.AtomicNotify(m, g3, int32(0), int32(1))
	g6 = c0
	goto T
aL:
	if n6 != 0 {
		goto j2
	}
j3:
	ob = n9 << 1 & (cY << 29) >> 31 & 2147483647
	oc = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	*(*int32)(unsafe.Add(a, uint32(oc))) = g0
	if g0 == n8+124 {
		g1 = ob
		g2 = cZ
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g0-4))) = oc
	g1 = ob
	g2 = cZ
	goto S
j2:
	*(*int32)(unsafe.Add(a, uint32(cZ)+80)) = aa + 16
	goto j3
j0:
	*(*int32)(unsafe.Add(a, uint32(g2)+80)) = 0
	goto j1
jY:
	zE = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if zE != 0 {
		goto j4
	}
j5:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	og = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if n4 != og {
		goto j6
	}
j7:
	oh = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))), uint32(oh))
	zK = *(*int32)(unsafe.Add(a, uint32(d)+3232))
	if zK == oh {
		goto aM
	}
	oi = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = oi
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4294967296
	oj = c + 136
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = oj
	m.StepsLeft = b - 1
	ok = Fn1044(m, oi)
	a = m.M
	b = m.StepsLeft
	if ok != 0 {
		goto j8
	}
	g9 = *(*int32)(unsafe.Add(a, _consts[52]))
	zL = *(*int32)(unsafe.Add(a, uint32(g9)+88))
	zM = *(*int32)(unsafe.Add(a, uint32(d)+3232))
	ol = zL - zM
	zN = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	if uint32(ol) <= uint32(zN) {
		goto j9
	}
ka:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+140))
	ha = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	om = c1 & 128
	zO = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	on = c1 & 15
	if on == ha {
		hc = ha
		hd = ha
		goto U
	}
	oo = m.G1
	c2 = oo + 52
	zP = *(*int32)(unsafe.Add(a, uint32(c2)+20))
	op = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if zP != op&1073741823 {
		hh = 63
		goto V
	}
	if c1&3 != 1 {
		goto aN
	}
	oq = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if oq == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = oq - 1
	hi = 0
kb:
	if hi != 0 {
		am = hi
		goto a
	}
	zS = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if zS != 0 {
		goto kc
	}
kd:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	ow = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if ow == oj {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn1062(m, ow)
	a = m.M
	b = m.StepsLeft
aM:
	m.StepsLeft = b - 1
	ox = Fn1044(m, l0+5304)
	a = m.M
	b = m.StepsLeft
	if ox == 0 {
		goto ke
	}
	al = ox
	goto b
j4:
	od = 0
	g8 = od
	oe = od
kf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zF = *(*int32)(unsafe.Add(a, uint32(c)+124))
	zG = *(*int32)(unsafe.Add(a, uint32(zF+g8)))
	zH = *(*int32)(unsafe.Add(a, _consts[52]))
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+324))
	m.StepsLeft = b - 1
	m.T0[zI].(func(*base.Module, int32))(m, zG)
	a = m.M
	b = m.StepsLeft
	of = oe + 1
	zJ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if uint32(of) < uint32(zJ) {
		g8 = g8 + 4
		oe = of
		goto kf
	}
	goto j5
j6:
	m.StepsLeft = b - 1
	Fn1062(m, og)
	a = m.M
	b = m.StepsLeft
	goto j7
j8:
	al = ok
	goto b
j9:
	*(*int32)(unsafe.Add(a, uint32(g9)+88)) = ol
	*(*int32)(unsafe.Add(a, uint32(d)+3232)) = 0
	goto ka
V:
	hi = hh
	goto kb
U:
	he = ab + 4
kg:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	zQ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(he))), base.Ui32(hf), base.Ui32(hc)))
	if hf != zQ {
		goto kg
	}
	hg = 0
	if base.B2i32(on == hg)|base.B2i32(om == hg) == hg {
		goto kh
	}
ki:
	c3 = 0
	if base.B2i32(zO == c3)&base.B2i32(c3 <= hf) != 0 {
		hh = c3
		goto V
	}
	zR = base.AtomicNotify(m, he, int32(0), int32(1))
	hh = c3
	goto V
aN:
	if om != 0 {
		goto kj
	}
kk:
	or = op << 1 & (c1 << 29) >> 31 & 2147483647
	os = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	hb = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(os))) = hb
	if hb == oo+124 {
		hc = or
		hd = c2
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(hb-4))) = os
	hc = or
	hd = c2
	goto U
kj:
	*(*int32)(unsafe.Add(a, uint32(c2)+80)) = ab + 16
	goto kk
kh:
	*(*int32)(unsafe.Add(a, uint32(hd)+80)) = 0
	goto ki
kc:
	ot = 0
	hj = ot
	ou = ot
kl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zT = *(*int32)(unsafe.Add(a, uint32(c)+124))
	zU = *(*int32)(unsafe.Add(a, uint32(zT+hj)))
	zV = *(*int32)(unsafe.Add(a, _consts[52]))
	zW = *(*int32)(unsafe.Add(a, uint32(zV)+324))
	m.StepsLeft = b - 1
	m.T0[zW].(func(*base.Module, int32))(m, zU)
	a = m.M
	b = m.StepsLeft
	ov = ou + 1
	zX = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if uint32(ov) < uint32(zX) {
		hj = hj + 4
		ou = ov
		goto kl
	}
	goto kd
ke:
	zY = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d)+3188)), base.Ui32(int32(1))))
	oy = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if oy == 0 {
		goto aE
	}
	oz = *(*int32)(unsafe.Add(a, uint32(d)+108))
	bx = oz
km:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(bx)))
	g = *(*int32)(unsafe.Add(a, uint32(K)+960))
	if g == 0 {
		goto W
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+32))
	oA = *(*int32)(unsafe.Add(a, uint32(r)+992))
	oB = *(*int32)(unsafe.Add(a, uint32(r)+968))
	hk = *(*int32)(unsafe.Add(a, uint32(r)+964))
	oC = *(*int32)(unsafe.Add(a, uint32(r)+976))
	oD = *(*int32)(unsafe.Add(a, uint32(r)+972))
	oE = *(*int32)(unsafe.Add(a, uint32(r)+988))
	oF = *(*int32)(unsafe.Add(a, uint32(r)+984))
	oG = *(*int32)(unsafe.Add(a, uint32(r)+980))
	if oA|(oB|hk|(oC|oD)|(oE|(oF|oG))) != 0 {
		goto kn
	}
ko:
	oI = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(oI)
	*(*int32)(unsafe.Add(a, uint32(K)+960)) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if oJ != 252 {
		goto kp
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	hm = *(*int32)(unsafe.Add(a, uint32(d)+2936))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = hm
	if hm != 0 {
		goto kq
	}
kr:
	*(*int32)(unsafe.Add(a, uint32(d)+2936)) = g
	Ah = *(*int32)(unsafe.Add(a, uint32(d)+2940))
	*(*int32)(unsafe.Add(a, uint32(d)+2940)) = Ah + 1
W:
	ah = *(*int32)(unsafe.Add(a, uint32(bx)))
	ho = *(*int32)(unsafe.Add(a, uint32(ah)+952))
	if ho == 0 {
		ai = ah
		goto aO
	}
	F = ho
	oK = ho
ks:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if F == oK {
		goto kt
	}
ku:
	oL = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if oL != 0 {
		goto kv
	}
kw:
	if by == 0 {
		goto kx
	}
	Ap = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = Ap
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 0
	Aq = *(*int32)(unsafe.Add(a, uint32(ah)+956))
	*(*int32)(unsafe.Add(a, uint32(ah)+956)) = Aq - 1
	Ar = *(*int32)(unsafe.Add(a, _consts[83]))
	As = base.I32_rem_u_s(F, Ar)
	if As != 0 {
		goto l
	}
	At = *(*int32)(unsafe.Add(a, _consts[11]))
	Au = base.I32_rem_u_s(int32(1048576), At)
	if Au != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	Av = *(*int32)(unsafe.Add(a, uint32(ah)+952))
	F = by
	oK = Av
	goto ks
kn:
	zZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84]))) = zZ | hk
	z0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	z1 = *(*int32)(unsafe.Add(a, uint32(r)+968))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85]))) = z0 | z1
	z2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	z3 = *(*int32)(unsafe.Add(a, uint32(r)+972))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86]))) = z2 | z3
	z4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	z5 = *(*int32)(unsafe.Add(a, uint32(r)+976))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87]))) = z4 | z5
	z6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	z7 = *(*int32)(unsafe.Add(a, uint32(r)+980))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88]))) = z6 | z7
	z8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	z9 = *(*int32)(unsafe.Add(a, uint32(r)+984))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89]))) = z8 | z9
	Aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	Ab = *(*int32)(unsafe.Add(a, uint32(r)+988))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90]))) = Aa | Ab
	Ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	Ad = *(*int32)(unsafe.Add(a, uint32(r)+992))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91]))) = Ac | Ad
	c4 = r + 964
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(c4)+24)) = dn
	*(*int64)(unsafe.Add(a, uint32(c4)+16)) = dn
	*(*int64)(unsafe.Add(a, uint32(c4)+8)) = dn
	*(*int64)(unsafe.Add(a, uint32(c4))) = dn
	oH = base.I32_popcnt(oA) + (base.I32_popcnt(oE) + (base.I32_popcnt(oF) + (base.I32_popcnt(oG) + (base.I32_popcnt(oC) + (base.I32_popcnt(oD) + (base.I32_popcnt(oB) + base.I32_popcnt(hk)))))))
	Ae = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = oH + Ae
	Af = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Af + oH
	goto ko
ky:
	hn = *(*int32)(unsafe.Add(a, uint32(K)+944))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = hn
	if hn != 0 {
		goto kz
	}
kA:
	*(*int32)(unsafe.Add(a, uint32(K)+944)) = g
	Ai = *(*int32)(unsafe.Add(a, uint32(K)+948))
	*(*int32)(unsafe.Add(a, uint32(K)+948)) = Ai + 1
	goto W
kp:
	if oJ != 0 {
		goto ky
	}
	hl = *(*int32)(unsafe.Add(a, uint32(K)+952))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = hl
	if hl != 0 {
		goto kB
	}
kC:
	*(*int32)(unsafe.Add(a, uint32(K)+952)) = g
	Ag = *(*int32)(unsafe.Add(a, uint32(K)+956))
	*(*int32)(unsafe.Add(a, uint32(K)+956)) = Ag + 1
	goto W
kB:
	*(*int32)(unsafe.Add(a, uint32(hl)+16)) = g
	goto kC
kq:
	*(*int32)(unsafe.Add(a, uint32(hm)+16)) = g
	goto kr
kz:
	*(*int32)(unsafe.Add(a, uint32(hn)+16)) = g
	goto kA
aO:
	hp = *(*int32)(unsafe.Add(a, uint32(ai)+944))
	if hp != 0 {
		goto kD
	}
kE:
	oO = bx + 4
	if oO != oz+oy<<2 {
		bx = oO
		goto km
	}
	goto aE
kt:
	*(*int32)(unsafe.Add(a, uint32(ah)+952)) = by
	goto ku
kv:
	*(*int32)(unsafe.Add(a, uint32(oL)+12)) = by
	goto kw
kx:
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 0
	Aj = *(*int32)(unsafe.Add(a, uint32(ah)+956))
	*(*int32)(unsafe.Add(a, uint32(ah)+956)) = Aj - 1
	Ak = *(*int32)(unsafe.Add(a, _consts[83]))
	Al = base.I32_rem_u_s(F, Ak)
	if Al != 0 {
		goto l
	}
	Am = *(*int32)(unsafe.Add(a, _consts[11]))
	An = base.I32_rem_u_s(int32(1048576), Am)
	if An != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	Ao = *(*int32)(unsafe.Add(a, uint32(bx)))
	ai = Ao
	goto aO
kD:
	G = hp
	oM = hp
kF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if G == oM {
		goto kG
	}
kH:
	oN = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if oN != 0 {
		goto kI
	}
kJ:
	if bz != 0 {
		goto kK
	}
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = 0
	AD = *(*int32)(unsafe.Add(a, uint32(ai)+948))
	*(*int32)(unsafe.Add(a, uint32(ai)+948)) = AD - 1
	AE = *(*int32)(unsafe.Add(a, _consts[83]))
	AF = base.I32_rem_u_s(G, AE)
	if AF != 0 {
		goto l
	}
	AG = *(*int32)(unsafe.Add(a, _consts[11]))
	AH = base.I32_rem_u_s(int32(1048576), AG)
	if AH != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto kE
kG:
	*(*int32)(unsafe.Add(a, uint32(ai)+944)) = bz
	goto kH
kI:
	*(*int32)(unsafe.Add(a, uint32(oN)+12)) = bz
	goto kJ
kK:
	Aw = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = Aw
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = 0
	Ax = *(*int32)(unsafe.Add(a, uint32(ai)+948))
	*(*int32)(unsafe.Add(a, uint32(ai)+948)) = Ax - 1
	Ay = *(*int32)(unsafe.Add(a, _consts[83]))
	Az = base.I32_rem_u_s(G, Ay)
	if Az != 0 {
		goto l
	}
	AA = *(*int32)(unsafe.Add(a, _consts[11]))
	AB = base.I32_rem_u_s(int32(1048576), AA)
	if AB != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	AC = *(*int32)(unsafe.Add(a, uint32(ai)+944))
	G = bz
	oM = AC
	goto kF
H:
	hx = hw
	goto iS
G:
	oW = l0 + 5308
kL:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
	AL = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(oW))), base.Ui32(hu), base.Ui32(hs)))
	if hu != AL {
		goto kL
	}
	hv = 0
	if base.B2i32(oQ == hv)|base.B2i32(oP == hv) == hv {
		goto kM
	}
kN:
	c7 = 0
	if base.B2i32(AJ == c7)&base.B2i32(c7 <= hu) != 0 {
		hw = c7
		goto H
	}
	AM = base.AtomicNotify(m, oW, int32(0), int32(1))
	hw = c7
	goto H
aF:
	if oP != 0 {
		goto kO
	}
kP:
	oU = oS << 1 & (c5 << 29) >> 31 & 2147483647
	oV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(oV))) = hr
	if hr == oR+124 {
		hs = oU
		ht = c6
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(hr-4))) = oV
	hs = oU
	ht = c6
	goto G
kO:
	*(*int32)(unsafe.Add(a, uint32(c6)+80)) = l0 + 5320
	goto kP
kM:
	*(*int32)(unsafe.Add(a, uint32(ht)+80)) = 0
	goto kN
iT:
	AN = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d)+3188)), base.Ui32(int32(1))))
	oX = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if oX != 0 {
		goto kQ
	}
kR:
	A9 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d)+3188)), base.Ui32(int32(1))))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 0
	hG = *(*int32)(unsafe.Add(a, uint32(d)+2936))
	if hG != 0 {
		goto kS
	}
kT:
	Bm = m.G1
	ph = 160
	pi = 0
	*(*int32)(unsafe.Add(a, uint32(Bm+ph))) = pi
	Bn = m.G0
	f = Bn - ph
	m.G0 = f
	Bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))))
	if Bo == 1 {
		goto kU
	}
kV:
	m.G0 = f + 160
	BE = m.G0
	i = BE - 96
	m.G0 = i
	dc = l0 + 976
	BF = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+2309)))
	if BF == 1 {
		goto kW
	}
kX:
	m.G0 = i + 96
	m.G0 = c + 144
	goto iP
kQ:
	oY = *(*int32)(unsafe.Add(a, uint32(d)+108))
	bA = oY
kY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = *(*int32)(unsafe.Add(a, uint32(d)))
	AO = *(*int32)(unsafe.Add(a, uint32(hy)+856))
	*(*int32)(unsafe.Add(a, uint32(hy)+856)) = 4
	hz = *(*int32)(unsafe.Add(a, uint32(bA)))
	oZ = *(*int32)(unsafe.Add(a, uint32(hz)+1752))
	o0 = oZ
	bg = oZ
kZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AP = *(*int32)(unsafe.Add(a, uint32(hz)+1756))
	if uint32(bg) < uint32(o0+AP<<2) {
		goto k0
	}
k1:
	A7 = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(A7)+1756)) = 0
	pd = *(*int32)(unsafe.Add(a, uint32(bA)))
	if pd != 0 {
		goto k2
	}
k3:
	*(*int32)(unsafe.Add(a, uint32(hy)+856)) = AO
	pe = bA + 4
	if pe != oY+oX<<2 {
		bA = pe
		goto kY
	}
	goto kR
k0:
	hA = *(*int32)(unsafe.Add(a, uint32(bg)))
	o1 = *(*int32)(unsafe.Add(a, uint32(hA)+60))
	c8 = o1
	hB = o1
k4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(hA)+64))
	if uint32(c8) < uint32(hB+AQ<<2) {
		goto k5
	}
k6:
	AT = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(AT)+64)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(bg)))
	if ac != 0 {
		goto k7
	}
k8:
	pb = bg + 4
	pc = *(*int32)(unsafe.Add(a, uint32(hz)+1752))
	if uint32(pc) <= uint32(pb) {
		o0 = pc
		bg = pb
		goto kZ
	}
	goto k1
k5:
	o2 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if o2 != 0 {
		goto k9
	}
	hC = hB
la:
	o3 = c8 + 4
	if uint32(hC) <= uint32(o3) {
		c8 = o3
		hB = hC
		goto k4
	}
	goto k6
k9:
	m.StepsLeft = b - 1
	AR = Fn5498(m, o2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, AR)
	a = m.M
	b = m.StepsLeft
	AS = *(*int32)(unsafe.Add(a, uint32(hA)+60))
	hC = AS
	goto la
k7:
	hD = *(*int32)(unsafe.Add(a, uint32(ac)+60))
	o4 = 0
	if base.B2i32(hD == ac+72)|base.B2i32(hD == o4) == o4 {
		goto lb
	}
lc:
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	if c9 != 0 {
		goto ld
	}
le:
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	goto k8
lb:
	AU = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	AV = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	AW = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(AU)+48)), base.Ui32(AV<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, hD)
	a = m.M
	b = m.StepsLeft
	goto lc
ld:
	AX = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+24)))
	o5 = 32 - AX
	o6 = int32(1) << (uint(o5) % 32)
	hE = 0
	o7 = o6
	hF = o6 << 2
lf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AY = *(*int32)(unsafe.Add(a, uint32(hE+c9)))
	if uint32(AY) < 2 {
		goto aP
	}
	bh = hF + c9
	o8 = *(*int32)(unsafe.Add(a, uint32(bh+44)))
	switch o8 {
	case 0, 4:
		goto lg
	default:
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(bh+40)))
	A0 = *(*int32)(unsafe.Add(a, uint32(bh+52)))
	A1 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(AZ)+48)), base.Ui32(A0<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, o8)
	a = m.M
	b = m.StepsLeft
lg:
	o9 = *(*int32)(unsafe.Add(a, uint32(bh+24)))
	if o9 == 0 {
		goto aP
	}
	A2 = *(*int32)(unsafe.Add(a, uint32(bh+8)))
	A3 = int32(*(*uint8)(unsafe.Add(a, uint32(bh+16))))
	A4 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(A2)+48)), base.Ui32(int32(12)<<(uint(32-A3)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, o9)
	a = m.M
	b = m.StepsLeft
aP:
	pa = o7 - 1
	if pa != 0 {
		hE = hE + 4
		o7 = pa
		hF = hF + 56
		goto lf
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	A6 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(A5)+48)), base.Ui32(int32(60)<<(uint(o5)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, c9)
	a = m.M
	b = m.StepsLeft
	goto le
k2:
	m.StepsLeft = b - 1
	A8 = Fn3836(m, pd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, A8)
	a = m.M
	b = m.StepsLeft
	goto k3
kS:
	H = hG
	pf = hG
lh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if H == pf {
		goto li
	}
lj:
	pg = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if pg != 0 {
		goto lk
	}
ll:
	if bB != 0 {
		goto lm
	}
	*(*int64)(unsafe.Add(a, uint32(H)+12)) = 0
	Bh = *(*int32)(unsafe.Add(a, uint32(d)+2940))
	*(*int32)(unsafe.Add(a, uint32(d)+2940)) = Bh - 1
	Bi = *(*int32)(unsafe.Add(a, _consts[83]))
	Bj = base.I32_rem_u_s(H, Bi)
	if Bj != 0 {
		goto l
	}
	Bk = *(*int32)(unsafe.Add(a, _consts[11]))
	Bl = base.I32_rem_u_s(int32(1048576), Bk)
	if Bl != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto kT
li:
	*(*int32)(unsafe.Add(a, uint32(d)+2936)) = bB
	goto lj
lk:
	*(*int32)(unsafe.Add(a, uint32(pg)+12)) = bB
	goto ll
lm:
	Ba = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = Ba
	*(*int64)(unsafe.Add(a, uint32(H)+12)) = 0
	Bb = *(*int32)(unsafe.Add(a, uint32(d)+2940))
	*(*int32)(unsafe.Add(a, uint32(d)+2940)) = Bb - 1
	Bc = *(*int32)(unsafe.Add(a, _consts[83]))
	Bd = base.I32_rem_u_s(H, Bc)
	if Bd != 0 {
		goto l
	}
	Be = *(*int32)(unsafe.Add(a, _consts[11]))
	Bf = base.I32_rem_u_s(int32(1048576), Be)
	if Bf != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	Bg = *(*int32)(unsafe.Add(a, uint32(d)+2936))
	H = bB
	pf = Bg
	goto lh
kU:
	*(*int64)(unsafe.Add(a, uint32(f)+148)) = 0
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+140)) = uint8(da)
	*(*int32)(unsafe.Add(a, uint32(f)+136)) = da
	*(*uint8)(unsafe.Add(a, uint32(f)+132)) = uint8(da)
	Bp = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = Bp
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = 25397120
	m.StepsLeft = b - 1
	aj = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = aj
	if aj == da {
		goto ln
	}
	hH = 0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(hH)
	*(*uint8)(unsafe.Add(a, uint32(aj)+63)) = uint8(hH)
	*(*int64)(unsafe.Add(a, uint32(f)+148)) = 34359738432
	pl = 8573345
	if base.B2i32(uint32(aj - -64) <= uint32(pl))|base.B2i32(uint32(pl) < uint32(aj)) == hH {
		goto lo
	}
	q1 = 4198277834460784973
lp:
	Bt = 0
	*(*uint8)(unsafe.Add(a, uint32(aj)+8)) = uint8(Bt)
	*(*int64)(unsafe.Add(a, uint32(aj))) = q1
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	Bu = *(*int32)(unsafe.Add(a, uint32(pm)))
	DM = *(*int64)(unsafe.Add(a, uint32(pm)+3200))
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = DM
	pn = f + 96
	m.StepsLeft = b - 1
	Fn11121(m, pn, 8573223, f+80, 31, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 42
	hI = f + 128
	m.StepsLeft = b - 1
	Fn5445(m, hI, 8403416, f - -64)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = Bu
	m.StepsLeft = b - 1
	Fn5445(m, hI, 8467525, f+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 59
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = pn
	m.StepsLeft = b - 1
	Fn5445(m, hI, 8451540, f+32)
	a = m.M
	b = m.StepsLeft
	hJ = pi
lq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(l0+6376+hJ)))
	if h8 == 9223372036854775807 {
		goto lr
	}
	if h8 == int64(-9223372036854775807-1) {
		goto ls
	}
	q6 = float64(1000)
	bN = base.F64_mul(base.F64_mul(base.F64_div(base.F64_convert_i64_s(h8), float64(1e+09)), q6), q6)
	if base.F64_lt(bN, float64(0.001)) != 0 {
		do = bN
		goto X
	}
	if base.F64_ge(bN, float64(1)) == 0 {
		goto lt
	}
	do = bN
X:
	m.StepsLeft = b - 1
	DP = Fn3469(m, do)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = base.I32_trunc_sat_f64_s(DP)
	m.StepsLeft = b - 1
	Fn5445(m, f+128, 8524931, f)
	a = m.M
	b = m.StepsLeft
lu:
	po = hJ + 8
	if po != 168 {
		hJ = po
		goto lq
	}
	pp = 1
	Bv = *(*int32)(unsafe.Add(a, uint32(f)+128))
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)))
	m.StepsLeft = b - 1
	m.T0[Bw].(func(*base.Module, int32, int32, int32))(m, f+128, 8637599, pp)
	a = m.M
	b = m.StepsLeft
	Bx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+132)))
	if Bx == pp {
		goto lv
	}
	*(*int64)(unsafe.Add(a, uint32(f)+148)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(f)+144))
	pr = 0
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = pr
	if db == pr {
		goto c
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)+152))
	m.StepsLeft = b - 1
	BB = Fn1018(m, db)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	BC = Fn985(m, db, 1, BB, BA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, db)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = 25455760
	BD = *(*int32)(unsafe.Add(a, uint32(f)+144))
	m.StepsLeft = b - 1
	Fn1062(m, BD)
	a = m.M
	b = m.StepsLeft
	goto kV
ln:
	pj = f + 128
	Bq = int32(*(*uint8)(unsafe.Add(a, uint32(pj)+4)))
	if Bq == 0 {
		goto lw
	}
lx:
	pk = *(*int32)(unsafe.Add(a, uint32(f)+136))
	if pk == 0 {
		goto c
	}
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+140)))
	if Bs&1 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, pk)
	a = m.M
	b = m.StepsLeft
	goto c
lw:
	Br = 1
	*(*uint8)(unsafe.Add(a, uint32(pj)+4)) = uint8(Br)
	goto lx
lo:
	DL = *(*int64)(unsafe.Add(a, _consts[96]))
	q1 = DL
	goto lp
lt:
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = bN
	m.StepsLeft = b - 1
	Fn5445(m, f+128, 8498576, f+16)
	a = m.M
	b = m.StepsLeft
	goto lu
lr:
	do = math.Float64frombits(uint64(0x7ff0000000000000))
	goto X
ls:
	do = math.Float64frombits(uint64(0xfff0000000000000))
	goto X
lv:
	pq = *(*int32)(unsafe.Add(a, uint32(f)+136))
	if pq == 0 {
		goto c
	}
	By = int32(*(*uint8)(unsafe.Add(a, uint32(f)+140)))
	if By&1 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, pq)
	a = m.M
	b = m.StepsLeft
	goto c
kW:
	*(*int64)(unsafe.Add(a, uint32(i)+84)) = 0
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+76)) = uint8(dd)
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = dd
	*(*uint8)(unsafe.Add(a, uint32(i)+68)) = uint8(dd)
	BG = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = BG
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = 25397120
	m.StepsLeft = b - 1
	ak = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = ak
	if ak == dd {
		goto ly
	}
	hK = 0
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(hK)
	*(*uint8)(unsafe.Add(a, uint32(ak)+63)) = uint8(hK)
	*(*int64)(unsafe.Add(a, uint32(i)+84)) = 34359738432
	pu = 8573354
	if base.B2i32(uint32(ak - -64) <= uint32(pu))|base.B2i32(uint32(pu) < uint32(ak)) == hK {
		goto lz
	}
	q2 = 4198277834460520781
lA:
	BK = 0
	*(*uint8)(unsafe.Add(a, uint32(ak)+8)) = uint8(BK)
	*(*int64)(unsafe.Add(a, uint32(ak))) = q2
	BL = *(*int32)(unsafe.Add(a, uint32(dc)))
	BM = *(*int32)(unsafe.Add(a, uint32(BL)))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = 42
	de = i - -64
	m.StepsLeft = b - 1
	Fn5445(m, de, 8403416, i+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = BM
	pv = 32
	m.StepsLeft = b - 1
	Fn5445(m, de, 8467525, i+pv)
	a = m.M
	b = m.StepsLeft
	DO = *(*int64)(unsafe.Add(a, uint32(dc)+2392))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = DO
	pw = l0 + 3376
	m.StepsLeft = b - 1
	Fn11121(m, pw, 8573270, i+16, 31, pv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = pw
	*(*int32)(unsafe.Add(a, uint32(i))) = 80
	m.StepsLeft = b - 1
	Fn5445(m, de, 8451540, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3728(m, l0+3296, de)
	a = m.M
	b = m.StepsLeft
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+68)))
	if BN == 1 {
		goto lB
	}
	*(*int64)(unsafe.Add(a, uint32(i)+84)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(i)+80))
	py = 0
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = py
	if df == py {
		goto d
	}
	BP = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	m.StepsLeft = b - 1
	BQ = Fn1018(m, df)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	BR = Fn985(m, df, 1, BQ, BP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, df)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = 25455760
	BS = *(*int32)(unsafe.Add(a, uint32(i)+80))
	m.StepsLeft = b - 1
	Fn1062(m, BS)
	a = m.M
	b = m.StepsLeft
	goto kX
ly:
	ps = i - -64
	BH = int32(*(*uint8)(unsafe.Add(a, uint32(ps)+4)))
	if BH == 0 {
		goto lC
	}
lD:
	pt = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if pt == 0 {
		goto d
	}
	BJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+76)))
	if BJ&1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6684(m, pt)
	a = m.M
	b = m.StepsLeft
	goto d
lC:
	BI = 1
	*(*uint8)(unsafe.Add(a, uint32(ps)+4)) = uint8(BI)
	goto lD
lz:
	DN = *(*int64)(unsafe.Add(a, _consts[97]))
	q2 = DN
	goto lA
lB:
	px = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if px == 0 {
		goto d
	}
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+76)))
	if BO&1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6684(m, px)
	a = m.M
	b = m.StepsLeft
	goto d
iQ:
	z = *(*int32)(unsafe.Add(a, uint32(h)+436))
	if z != 0 {
		goto lE
	}
lF:
	u = *(*int32)(unsafe.Add(a, uint32(h)+440))
	if u != 0 {
		goto lG
	}
lH:
	CC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+484)))
	if CC != 0 {
		goto aQ
	}
	di = h + 476
	hT = *(*int32)(unsafe.Add(a, uint32(di)))
	if hT == di {
		goto aQ
	}
	CD = *(*int32)(unsafe.Add(a, uint32(h)+480))
	*(*int32)(unsafe.Add(a, uint32(CD))) = hT
	CE = *(*int32)(unsafe.Add(a, uint32(h)+480))
	*(*int32)(unsafe.Add(a, uint32(hT)+4)) = CE
	*(*int32)(unsafe.Add(a, uint32(h)+480)) = di
	*(*int32)(unsafe.Add(a, uint32(h)+476)) = di
aQ:
	CF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+468)))
	if CF != 0 {
		goto aR
	}
	dj = h + 460
	hU = *(*int32)(unsafe.Add(a, uint32(dj)))
	if hU == dj {
		goto aR
	}
	CG = *(*int32)(unsafe.Add(a, uint32(h)+464))
	*(*int32)(unsafe.Add(a, uint32(CG))) = hU
	CH = *(*int32)(unsafe.Add(a, uint32(h)+464))
	*(*int32)(unsafe.Add(a, uint32(hU)+4)) = CH
	*(*int32)(unsafe.Add(a, uint32(h)+464)) = dj
	*(*int32)(unsafe.Add(a, uint32(h)+460)) = dj
aR:
	CI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+456)))
	if CI != 0 {
		goto aS
	}
	dk = h + 448
	hV = *(*int32)(unsafe.Add(a, uint32(dk)))
	if hV == dk {
		goto aS
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(h)+452))
	*(*int32)(unsafe.Add(a, uint32(CJ))) = hV
	CK = *(*int32)(unsafe.Add(a, uint32(h)+452))
	*(*int32)(unsafe.Add(a, uint32(hV)+4)) = CK
	*(*int32)(unsafe.Add(a, uint32(h)+452)) = dk
	*(*int32)(unsafe.Add(a, uint32(h)+448)) = dk
aS:
	qc = *(*int32)(unsafe.Add(a, uint32(h)+260))
	if qc != 4 {
		goto lI
	}
lJ:
	qd = *(*int32)(unsafe.Add(a, uint32(h)+228))
	if qd != 8 {
		goto lK
	}
lL:
	qe = *(*int32)(unsafe.Add(a, uint32(h)+216))
	if qe != 4 {
		goto lM
	}
lN:
	qf = *(*int32)(unsafe.Add(a, uint32(h)+204))
	if qf != 4 {
		goto lO
	}
lP:
	qg = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if qg != 4 {
		goto lQ
	}
lR:
	hW = *(*int32)(unsafe.Add(a, uint32(h)+148))
	qh = *(*int32)(unsafe.Add(a, uint32(h)+152))
	if qh != 0 {
		goto lS
	}
	hY = hW
lT:
	if hY != 20 {
		goto lU
	}
lV:
	ql = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ql != h+28 {
		goto lW
	}
lX:
	qm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	if qm != 0 {
		goto lY
	}
lZ:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto iR
lE:
	pz = *(*int32)(unsafe.Add(a, uint32(z)+80))
	if pz != 4 {
		goto l0
	}
l1:
	k = z + 12
	BV = m.G0
	bC = BV - 16
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 0
	BW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if BW != 0 {
		goto aT
	}
l2:
	B1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if B1 != 0 {
		goto l3
	}
l4:
	B6 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if B6 != 0 {
		goto l5
	}
l6:
	m.G0 = bC + 16
	aW = *(*int32)(unsafe.Add(a, uint32(z)+28))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	if aW != 0 {
		goto l7
	}
l8:
	aX = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = 0
	if aX != 0 {
		goto l9
	}
ma:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	if aY != 0 {
		goto mb
	}
mc:
	hL = *(*int32)(unsafe.Add(a, uint32(z)))
	pP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if pP != 0 {
		goto md
	}
	hQ = hL
me:
	if hQ != 4 {
		goto mf
	}
mg:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto lF
l0:
	m.StepsLeft = b - 1
	Fn1062(m, pz)
	a = m.M
	b = m.StepsLeft
	goto l1
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	pA = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = pA
	pB = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = pA
	pC = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = pB
	if pC != 0 {
		goto mh
	}
	pD = pB
mi:
	if pD == 0 {
		goto mj
	}
mk:
	BY = *(*int32)(unsafe.Add(a, uint32(k)+36))
	BZ = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = BY + (bD - BZ)
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, bD)
	a = m.M
	b = m.StepsLeft
	B0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if B0 != 0 {
		goto aT
	}
	goto l2
mh:
	m.StepsLeft = b - 1
	Fn2133(m, pC)
	a = m.M
	b = m.StepsLeft
	BX = *(*int32)(unsafe.Add(a, uint32(k)))
	pD = BX
	goto mi
mj:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	goto mk
l3:
	bE = z + 20
ml:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	pE = 0
	*(*int32)(unsafe.Add(a, uint32(bE))) = pE
	pF = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = pE
	pG = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = pF
	if pG != 0 {
		goto mm
	}
	pH = pF
mn:
	if pH == 0 {
		goto mo
	}
mp:
	B3 = *(*int32)(unsafe.Add(a, uint32(k)+36))
	B4 = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = B3 + (bF - B4)
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, bF)
	a = m.M
	b = m.StepsLeft
	B5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if B5 != 0 {
		goto ml
	}
	goto l4
mm:
	m.StepsLeft = b - 1
	Fn2133(m, pG)
	a = m.M
	b = m.StepsLeft
	B2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	pH = B2
	goto mn
mo:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	goto mp
l5:
	bG = z + 28
mq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	pI = 0
	*(*int32)(unsafe.Add(a, uint32(bG))) = pI
	pJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = pI
	pK = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = pJ
	if pK != 0 {
		goto mr
	}
	pL = pJ
ms:
	if pL == 0 {
		goto mt
	}
mu:
	B8 = *(*int32)(unsafe.Add(a, uint32(k)+36))
	B9 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = B8 + (bH - B9)
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, bH)
	a = m.M
	b = m.StepsLeft
	Ca = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if Ca != 0 {
		goto mq
	}
	goto l6
mr:
	m.StepsLeft = b - 1
	Fn2133(m, pK)
	a = m.M
	b = m.StepsLeft
	B7 = *(*int32)(unsafe.Add(a, uint32(bG)))
	pL = B7
	goto ms
mt:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 0
	goto mu
l7:
	if aW != 0 {
		goto mv
	}
mw:
	goto l8
mv:
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aW + 16
	pM = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	if pM != 0 {
		goto mx
	}
my:
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
	goto mw
mx:
	m.StepsLeft = b - 1
	Fn2133(m, pM)
	a = m.M
	b = m.StepsLeft
	goto my
l9:
	if aX != 0 {
		goto mz
	}
mA:
	goto ma
mz:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aX + 16
	pN = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	if pN != 0 {
		goto mB
	}
mC:
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
	goto mA
mB:
	m.StepsLeft = b - 1
	Fn2133(m, pN)
	a = m.M
	b = m.StepsLeft
	goto mC
mb:
	if aY != 0 {
		goto mD
	}
mE:
	goto mc
mD:
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aY + 16
	pO = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	if pO != 0 {
		goto mF
	}
mG:
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
	goto mE
mF:
	m.StepsLeft = b - 1
	Fn2133(m, pO)
	a = m.M
	b = m.StepsLeft
	goto mG
md:
	dg = hL
mH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	if s != 0 {
		goto mI
	}
mJ:
	p5 = dg + 4
	if uint32(p5) < uint32(hL+pP<<2) {
		dg = p5
		goto mH
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(z)))
	hQ = Cq
	goto me
mI:
	Cb = int32(*(*uint8)(unsafe.Add(a, uint32(s)+32)))
	switch Cb {
	case 0:
		goto mK
	case 1, 3, 4:
		goto e
	case 2:
		goto mL
	case 5:
		goto mM
	default:
	}
mN:
	goto mJ
e:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto mN
mM:
	p3 = *(*int32)(unsafe.Add(a, uint32(s)+36))
	p4 = 0
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = p4
	if p3 == p4 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, p3)
	a = m.M
	b = m.StepsLeft
	goto e
mL:
	pY = *(*int32)(unsafe.Add(a, uint32(s)+64))
	if pY != 12 {
		goto mO
	}
mP:
	pZ = *(*int32)(unsafe.Add(a, uint32(s)+52))
	*(*int32)(unsafe.Add(a, uint32(s)+52)) = 0
	if pZ != 0 {
		goto mQ
	}
mR:
	bj = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if bj == 0 {
		goto aU
	}
	p0 = 1
	Ck = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bj))), base.Ui32(p0)))
	if Ck&2147483647 != p0 {
		goto aU
	}
	Cl = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if Cl == 0 {
		goto Y
	}
	Cm = 0
	Cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)))))
	if Cn < Cm {
		goto Y
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if p1 == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1062(m, p1)
	a = m.M
	b = m.StepsLeft
Y:
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
aU:
	hP = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if hP == 0 {
		goto e
	}
	p2 = 1
	Co = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(hP))), base.Ui32(p2)))
	if Co != p2 {
		goto e
	}
	m.StepsLeft = b - 1
	Cp = Fn1119(m, hP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Cp)
	a = m.M
	b = m.StepsLeft
	goto e
mK:
	pQ = *(*int32)(unsafe.Add(a, uint32(s)+104))
	Cc = *(*int32)(unsafe.Add(a, uint32(pQ)+4))
	m.StepsLeft = b - 1
	Fn1062(m, pQ-Cc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+104)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(s)+36))
	pR = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if pR != 0 {
		goto mS
	}
	hO = hM
mT:
	if s+48 != hO {
		goto mU
	}
mV:
	goto e
mS:
	bI = hM
mW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pS = bI + 24
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = 0
	if pT != 0 {
		goto mX
	}
mY:
	bi = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	if bi == 0 {
		goto aV
	}
	pU = 1
	Cd = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bi))), base.Ui32(pU)))
	if Cd&2147483647 != pU {
		goto aV
	}
	Ce = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if Ce == 0 {
		goto Z
	}
	Cf = 0
	Cg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)))))
	if Cg < Cf {
		goto Z
	}
	pV = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if pV == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1062(m, pV)
	a = m.M
	b = m.StepsLeft
Z:
	m.StepsLeft = b - 1
	Fn1062(m, bi)
	a = m.M
	b = m.StepsLeft
aV:
	hN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if hN == 0 {
		goto aW
	}
	pW = 1
	Ch = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(hN))), base.Ui32(pW)))
	if Ch != pW {
		goto aW
	}
	m.StepsLeft = b - 1
	Ci = Fn1119(m, hN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Ci)
	a = m.M
	b = m.StepsLeft
aW:
	pX = bI + 28
	if uint32(pX) < uint32(hM+pR*28) {
		bI = pX
		goto mW
	}
	Cj = *(*int32)(unsafe.Add(a, uint32(s)+36))
	hO = Cj
	goto mT
mX:
	m.StepsLeft = b - 1
	Fn1062(m, pT)
	a = m.M
	b = m.StepsLeft
	goto mY
mU:
	m.StepsLeft = b - 1
	Fn1062(m, hO)
	a = m.M
	b = m.StepsLeft
	goto mV
mO:
	m.StepsLeft = b - 1
	Fn1062(m, pY)
	a = m.M
	b = m.StepsLeft
	goto mP
mQ:
	m.StepsLeft = b - 1
	Fn1062(m, pZ)
	a = m.M
	b = m.StepsLeft
	goto mR
mf:
	m.StepsLeft = b - 1
	Fn1062(m, hQ)
	a = m.M
	b = m.StepsLeft
	goto mg
lG:
	p6 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bk = u + 24
	if p6 != bk {
		goto mZ
	}
m0:
	p9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if p9 == 0 {
		goto aX
	}
	Cy = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	qa = int32(4) << (uint(32-Cy) % 32)
	if qa == 0 {
		goto aX
	}
	base.MemoryFill(m, p9, int32(0), qa)
aX:
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 0
	Cz = int32(*(*uint8)(unsafe.Add(a, uint32(u)+32)))
	if Cz != 0 {
		goto aY
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if hS == bk {
		goto aY
	}
	CA = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(CA))) = hS
	CB = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(hS)+4)) = CB
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = bk
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = u + 24
aY:
	qb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if qb != 0 {
		goto m1
	}
m2:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto lH
mZ:
	n = p6
m3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		dh = n
		goto aZ
	}
	Cr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if Cr&1 != 0 {
		dh = n
		goto aZ
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	p7 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(Cs))) = p7
	Ct = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(p7)+4)) = Ct
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(n))) = n
	p8 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if p8 != 4 {
		goto m4
	}
m5:
	Cu = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if Cu != 0 {
		goto a0
	}
	hR = *(*int32)(unsafe.Add(a, uint32(n)))
	if hR == n {
		goto a0
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(Cv))) = hR
	Cw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(hR)+4)) = Cw
a0:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	Cx = *(*int32)(unsafe.Add(a, uint32(bk)))
	dh = Cx
aZ:
	if dh != bk {
		n = dh
		goto m3
	}
	goto m0
m4:
	m.StepsLeft = b - 1
	Fn1062(m, p8)
	a = m.M
	b = m.StepsLeft
	goto m5
m1:
	m.StepsLeft = b - 1
	Fn1062(m, qb)
	a = m.M
	b = m.StepsLeft
	goto m2
lI:
	m.StepsLeft = b - 1
	Fn1062(m, qc)
	a = m.M
	b = m.StepsLeft
	goto lJ
lK:
	m.StepsLeft = b - 1
	Fn1062(m, qd)
	a = m.M
	b = m.StepsLeft
	goto lL
lM:
	m.StepsLeft = b - 1
	Fn1062(m, qe)
	a = m.M
	b = m.StepsLeft
	goto lN
lO:
	m.StepsLeft = b - 1
	Fn1062(m, qf)
	a = m.M
	b = m.StepsLeft
	goto lP
lQ:
	m.StepsLeft = b - 1
	Fn1062(m, qg)
	a = m.M
	b = m.StepsLeft
	goto lR
lS:
	CL = m.G1
	hX = hW
m6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(hX)))
	if aZ == 0 {
		goto s
	}
	bJ = aZ & -1048576
	CM = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if CM == 0 {
		goto m7
	}
	CN = *(*int32)(unsafe.Add(a, uint32(aZ-8)))
	qi = CN & -4
m8:
	CO = *(*int32)(unsafe.Add(a, uint32(qi)))
	CP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(CO)+8))))
	if CP == 0 {
		goto s
	}
	CQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bJ+int32(uint32(aZ)>>6)&16380-192)))))
	if int32(uint32(CQ)>>(uint(int32(uint32(aZ)>>3))%32))&1 != 0 {
		goto s
	}
	qj = *(*int32)(unsafe.Add(a, uint32(bJ)+32))
	CR = int32(*(*uint8)(unsafe.Add(a, uint32(qj)+16)))
	if CR == 1 {
		goto m9
	}
na:
	CV = *(*int32)(unsafe.Add(a, uint32(qj)+4))
	CW = int32(*(*uint8)(unsafe.Add(a, uint32(aZ&-4096)+4)))
	CX = *(*int32)(unsafe.Add(a, uint32(CW<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, CV, aZ, CX)
	a = m.M
	b = m.StepsLeft
s:
	qk = hX + 20
	if uint32(qk) < uint32(hW+qh*20) {
		hX = qk
		goto m6
	}
	CY = *(*int32)(unsafe.Add(a, uint32(h)+148))
	hY = CY
	goto lT
m7:
	qi = bJ + 32
	goto m8
m9:
	CS = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	CT = *(*int32)(unsafe.Add(a, uint32(CS)+68))
	CU = *(*int32)(unsafe.Add(a, uint32(CL+172)))
	if CT != CU {
		goto s
	}
	goto na
lU:
	m.StepsLeft = b - 1
	Fn1062(m, hY)
	a = m.M
	b = m.StepsLeft
	goto lV
lW:
	m.StepsLeft = b - 1
	Fn1062(m, ql)
	a = m.M
	b = m.StepsLeft
	goto lX
lY:
	m.StepsLeft = b - 1
	Fn1062(m, qm)
	a = m.M
	b = m.StepsLeft
	goto lZ
bj:
	qp = 0
	goto bk
bm:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto bn
by:
	qt = 0
	goto bz
bB:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto bC
}
func Fn5641(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, f, i, b, j, e, n, o, k, g, h, l, p, q, r, s int32
	var t int32
	d = 5
	f = 4
	i = 48
	if l1 == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0+i))) = base.I64_extend_i32_u(l1) | -489626271744
	b = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if j != l0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if uint32(d) <= uint32(e) {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+196))
	k = o + e
	if uint32(k) < uint32(f) {
		goto b
	}
	g = k
g:
	if uint32(f) <= uint32(e) {
		goto h
	}
	h = e
i:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = h
	if uint32(g) <= uint32(d) {
		goto j
	}
	l = g
k:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l - h
c:
	m.StepsLeft = c
	return
e:
	*(*int64)(unsafe.Add(a, uint32(l0+i))) = -532575944704
	goto c
l:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto c
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if p != 1 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if q != 0 {
		goto a
	}
	if j != 0 {
		goto m
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4294967300
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0
	s = *(*int32)(unsafe.Add(a, uint32(b)+172))
	t = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(s) < uint32(t) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, b, 21)
	a = m.M
	c = m.StepsLeft
	goto a
f:
	if d != e {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+196))
	g = n + d
	goto g
h:
	h = f
	goto i
j:
	l = d
	goto k
m:
	m.StepsLeft = c - 1
	r = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if r == 0 {
		goto l
	}
	goto d
	goto d
}
func Fn7723(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cD, gh, d, gi, cE, gj, cF, gk, cG, cH, cI, cJ, gl, cK, gm, cL int32
	var aw, aj, gn, ax, gp, gq, bt, l, cM, ay, gr, cN, bu, cO, az, cP int32
	var cQ, gs, gt, gu, cR, gv, gw, cS, O, cT, cU, cV, gx, bv, gy, gz int32
	var gA, P, cW, bw, bx, cX, gB, aA, gC, gD, by, n, cY, aB, gE, cZ int32
	var bz, c0, aC, c1, c2, gF, gG, gH, c3, gI, gJ, gK, bA, gL, o, D int32
	var gM, gN, E, X, Q, c4, c5, c6, ak, bB, gO, c7, c8, c9, da, al int32
	var bC, gP, db, dc, dd, z, h, de, gQ, gR, gS, gT, df, aD, dg, e int32
	var i, bD, gU, gV, gW, dh, di, gX, gY, dj, dk, dl, gZ, dm, aE, dn int32
	var A, g0, do, g1, g2, g3, g4, dp, dq, dr, bE, aF, ds, g5, bF, g6 int32
	var g7, dt, g8, du, bG, g9, ha, bH, hb, c, hc, Y, hd, he, dv, bI int32
	var aG, bJ, dw, aH, hf, aI, dx, dy, R, aJ, dz, hg, hh, hi, hj, dA int32
	var dB, dC, dD, aK, hk, hl, hm, dE, f, Z, dF, aa, dG, ab, dH, ac int32
	var am, aL, aM, F, aN, ad, dI, aO, dJ, dK, dL, dM, an, bK, bL, hn int32
	var dN, dO, dP, bM, ho, s, dQ, dR, dS, ae, bN, dT, dU, aP, dV, hp int32
	var hq, dW, dX, dY, dZ, aQ, d0, hr, hs, d1, bO, ao, d2, aR, d3, bP int32
	var d4, d5, d6, d7, bQ, d8, d9, ea, eb, ht, ec, bR, aS, ed, ee, bS int32
	var S, hu, ef, eg, bT, bU, af, eh, aT, bV, ei, ej, ek, el, bW, em int32
	var en, eo, ep, hv, aU, hw, T, bX, eq, aV, aW, hx, er, aX, es, et int32
	var bY, bZ, ap, hy, hz, b0, eu, ev, ew, b1, b2, b3, hA, hB, hC, hD int32
	var hE, b4, b5, hF, ex, ey, ez, hG, eA, eB, hH, aY, aZ, a0, b6, eC int32
	var hI, r, hJ, hK, hL, a1, a2, a3, b7, eD, hM, b8, eE, hN, eF, a4 int32
	var hO, eG, hP, eH, hQ, eI, hR, eJ, a5, a6, eK, hS, eL, b9, ca, hT int32
	var eM, hU, hV, eN, hW, eO, hX, eP, a7, a8, eQ, hY, eR, cb, cc, hZ int32
	var eS, eT, h0, eU, h1, eV, a9, ba, eW, h2, eX, cd, ce, h3, eY, ag int32
	var h4, eZ, h5, e0, bb, cf, h6, h7, e1, bc, cg, h8, h9, e2, bd, ch int32
	var ia, ib, e3, be, ci, ic, id, e4, bf, bg, e5, ie, e6, cj, e7, bh int32
	var ig, t, e8, bi, bj, ck, e9, bk, fa, fb, fc, cl, ih, ii, ij, cm int32
	var fd, ik, il, im, fe, cn, in, u, ff, co, cp, io, v, aq, fg, fh int32
	var fi, fj, ip, cq, iq, ir, is, fk, fl, ar, w, fm, it, p, iu, iv int32
	var iw, ix, iy, iz, iA, iB, iC, iD, fn, iE, G, fo, q, H, iF, iG int32
	var I, ah, U, fp, fq, fr, as, cr, iH, fs, ft, fu, fv, at, cs, iI int32
	var fw, fx, fy, B, j, fz, iJ, iK, iL, iM, fA, bl, fB, g, k, ct int32
	var iN, iO, iP, fC, fD, iQ, iR, fE, fF, fG, iS, fH, bm, fI, C, iT int32
	var fJ, iU, iV, iW, iX, fK, fL, fM, cu, bn, fN, iY, cv, iZ, i0, fO int32
	var i1, fP, i2, i3, cw, i4, i5, fQ, ai int32
	var i6, i7, cx, fR, fS, au, bo, x, J, cy, fT, V, K, i8, fU, fV int64
	var i9, ja, jb, jc, jd, je, fW, bp, fX, jf, jg, bq, cz, jh, ji, jj int64
	var jk, fY, fZ, jl, f0, f1, f2, cA, jm, f3, jn, cB, jo, f4, f5, br int64
	var jp, f6, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, f7, f8, f9, ga int64
	var gb, jA, gc, gd, av, bs, y, L, cC, ge, W, N, jB, gf, gg, jC int64
	var jD, jE int64
	_, _, _, _ = gU, gX, iN, iQ
	cD = 0
	gh = m.G0
	d = gh - 176
	m.G0 = d
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if gi != 0 {
		ai = 1
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if cE != 0 {
		goto U
	}
	cG = cD
V:
	cH = l0 + 80
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = 0
	m.StepsLeft = b - 1
	Fn1062(m, cG)
	a = m.M
	b = m.StepsLeft
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = cI
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = cI
	i6 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = i6&-256 + 286
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if cJ != 0 {
		goto W
	}
	cL = 0
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = 0
	m.StepsLeft = b - 1
	Fn1062(m, cL)
	a = m.M
	b = m.StepsLeft
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = aw
	i7 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = i7&-256 + 286
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = 25542748
	aj = d + 136
	gn = m.G0
	ax = gn - 16
	m.G0 = ax
	gp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aw < gp {
		goto h
	}
	gq = *(*int32)(unsafe.Add(a, _consts[98]))
	if gq == 0 {
		goto Y
	}
	cR = *(*int32)(unsafe.Add(a, _consts[99]))
	if cR <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cR
h:
	m.G0 = ax + 16
	gv = *(*int32)(unsafe.Add(a, _consts[100]))
	gw = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = cH
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = l1
	cS = 0
	if gw <= cS {
		goto Z
	}
	O = cS
aa:
	if 0 < O {
		goto ab
	}
	if O == 0 {
		goto ac
	}
t:
	P = d + 136
	cW = d + 126
	bw = cD
	bx = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = 25542748
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = cX
	gB = m.G0
	aA = gB - 16
	m.G0 = aA
	gC = *(*int32)(unsafe.Add(a, uint32(P)))
	if cX < gC {
		goto i
	}
	gD = *(*int32)(unsafe.Add(a, _consts[98]))
	if gD == 0 {
		goto ae
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[99]))
	if c3 <= 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = c3
i:
	m.G0 = aA + 16
	gI = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if gI <= 0 {
		goto af
	}
ag:
	cx = 4294967296
u:
	fR = 32
	fS = base.I64_rotr(cx, fR)
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = fS
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = fS
	o = d + 132
	D = d + 104
	gM = 0
	gN = m.G0
	E = gN - 16
	*(*uint16)(unsafe.Add(a, uint32(E)+8)) = uint16(gM)
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
	au = *(*int64)(unsafe.Add(a, uint32(D)))
	bo = int64(uint64(au) >> (uint(fR) % 64))
	X = base.I32_wrap_i64(bo)
	Q = base.I32_wrap_i64(au)
	if bo != 2 {
		goto ah
	}
	if uint64(au) < 8589934592 {
		goto j
	}
	ak = 2
ai:
	bB = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(bB+Q))))
	if 26 <= uint32((gO-97)&255) {
		goto j
	}
	c7 = bB + 1
	if c7 != ak {
		bB = c7
		goto aj
	}
	if ak != 0 {
		goto ak
	}
al:
	c8 = ak + base.B2i32(bo != 2)
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = X - c8
	dd = c8
am:
	*(*int32)(unsafe.Add(a, uint32(D))) = dd + Q
	x = *(*int64)(unsafe.Add(a, uint32(D)))
	J = int64(uint64(x) >> 32)
	z = base.I32_wrap_i64(J)
	h = base.I32_wrap_i64(x)
	if x&-4294967296 == 17179869184 {
		goto v
	}
	if uint64(x) < 21474836480 {
		e = z
		i = h
		V = x
		K = J
		goto f
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if de == 95 {
		goto v
	}
	if de != 45 {
		e = z
		i = h
		V = x
		K = J
		goto f
	}
v:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 25 < uint32((gQ-65)&255) {
		e = z
		i = h
		V = x
		K = J
		goto f
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if 25 < uint32((gR-97)&255) {
		e = z
		i = h
		V = x
		K = J
		goto f
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if 25 < uint32((gS-97)&255) {
		e = z
		i = h
		V = x
		K = J
		goto f
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if 25 < uint32((gT-97)&255) {
		e = z
		i = h
		V = x
		K = J
		goto f
	}
	df = 4
	if uint32(df) <= uint32(z) {
		goto an
	}
	aD = z
ao:
	if aD != 0 {
		goto ap
	}
aq:
	dg = aD + base.B2i32(J != 4)
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = z - dg
	*(*int32)(unsafe.Add(a, uint32(D))) = dg + h
	cy = *(*int64)(unsafe.Add(a, uint32(D)))
	fT = int64(uint64(cy) >> 32)
	e = base.I32_wrap_i64(fT)
	i = base.I32_wrap_i64(cy)
	V = cy
	K = fT
f:
	if K == 2 {
		goto w
	}
	if uint64(V) < 12884901888 {
		A = e
		goto c
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if bD == 95 {
		goto w
	}
	if bD != 45 {
		goto ar
	}
w:
	gU = base.B2i32(uint32(e) < 2)
	if uint32(e) < 2 {
		A = e
		goto c
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 25 < uint32((gV-65)&255) {
		A = e
		goto c
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if 26 <= uint32((gW-65)&255) {
		A = e
		goto c
	}
	if uint32(e) < 2 {
		goto as
	}
	dh = 2
at:
	aE = dh
	dn = 2
au:
	if aE != 0 {
		goto av
	}
aw:
	A = e - aE - base.B2i32(dn != e)
c:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(E)+8)))
	*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(g0)
	i8 = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(o))) = i8
	do = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+17)) = uint16(do)
	g1 = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(g1)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	*(*uint8)(unsafe.Add(a, uint32(o)+19)) = uint8(do)
x:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+148)))
	if g2 == 0 {
		goto ax
	}
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	*(*uint16)(unsafe.Add(a, uint32(cW))) = uint16(g3)
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	*(*uint8)(unsafe.Add(a, uint32(cW)+2)) = uint8(g4)
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+134)))
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(dp)
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+132)))
	*(*uint16)(unsafe.Add(a, uint32(d)+122)) = uint16(dq)
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+135)))
	*(*uint8)(unsafe.Add(a, uint32(d)+125)) = uint8(dr)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+139)))
	*(*uint8)(unsafe.Add(a, uint32(d)+129)) = uint8(bE)
	*(*uint8)(unsafe.Add(a, uint32(d)+170)) = uint8(dp)
	*(*uint16)(unsafe.Add(a, uint32(d)+168)) = uint16(dq)
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+140)))
	*(*uint16)(unsafe.Add(a, uint32(d)+130)) = uint16(aF)
	*(*uint16)(unsafe.Add(a, uint32(d)+96)) = uint16(aF)
	i9 = *(*int64)(unsafe.Add(a, uint32(d)+122))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = i9
	ds = d + 160
	m.StepsLeft = b - 1
	g5 = Fn7725(m, ds, d+88)
	a = m.M
	b = m.StepsLeft
	if g5 == 0 {
		goto y
	}
	bF = 0
	if base.B2i32(dr == bF)|base.B2i32(bE == bF) == bF {
		goto ay
	}
az:
	du = bw + 1
	if O != du {
		bw = du
		bx = bx + 4
		goto ad
	}
ac:
	bG = 0
	g9 = int32(*(*uint16)(unsafe.Add(a, _consts[101])))
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(g9)
	jb = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = jb
	m.StepsLeft = b - 1
	ha = Fn7725(m, d+160, d+56)
	a = m.M
	b = m.StepsLeft
	if ha == bG {
		ai = bG
		goto e
	}
	bH = 0
	hb = m.G0
	c = hb - 560
	m.G0 = c
	hc = m.G1
	Y = hc + 16
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if hd == 1 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn192(m, c+32)
	a = m.M
	b = m.StepsLeft
	je = *(*int64)(unsafe.Add(a, uint32(c)+32))
	fW = *(*int64)(unsafe.Add(a, uint32(c)+40))
	he = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+16)) = uint8(he)
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = fW
	bp = je
	fX = fW
aB:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bp
	*(*int64)(unsafe.Add(a, uint32(Y))) = bp + 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fX
	jf = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(c))) = jf
	jg = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = jg
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 50
	dv = c + 40
	base.MemoryCopy(m, dv, int32(21518320), int32(400))
	bI = bH
	aG = bH
	bJ = bH
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = dv + bJ<<3
	aH = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if 10 < uint32(aH) {
		goto aD
	}
	hf = *(*int32)(unsafe.Add(a, uint32(dw)))
	aI = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+488)) = uint16(aI)
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = 0
	if aH == aI {
		goto aE
	}
	dx = aH - 1
	dy = bI
	R = aI
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(R+hf))))
	if aJ != 0 {
		goto aG
	}
	hj = 0
	*(*uint8)(unsafe.Add(a, uint32(c+480+R))) = uint8(hj)
	dA = 1
	if R == dx {
		co = aG
		cp = dA
		goto k
	}
	dB = dA
aH:
	dy = dB
	R = R + 1
	goto aF
e:
	m.G0 = d + 176
	m.StepsLeft = b
	return ai
U:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	cF = int32(4) << (uint(32-gj) % 32)
	if cF != 0 {
		goto aI
	}
aJ:
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cG = gk
	goto V
aI:
	base.MemoryFill(m, cE, int32(0), cF)
	goto aJ
W:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	cK = int32(4) << (uint(32-gl) % 32)
	if cK != 0 {
		goto aK
	}
aL:
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cL = gm
	goto X
aK:
	base.MemoryFill(m, cJ, int32(0), cK)
	goto aL
Y:
	*(*int32)(unsafe.Add(a, _consts[105])) = 4704
	*(*int32)(unsafe.Add(a, _consts[98])) = 1
	bt = 0
	m.StepsLeft = b - 1
	l = Fn8848(m, bt, bt, 8399986, 2, aj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = 25542672
	m.StepsLeft = b - 1
	Fn8854(m, l, 8637602, ax+12, aj)
	a = m.M
	b = m.StepsLeft
	if l == bt {
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cM != 0 {
		goto aM
	}
aN:
	bu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cO = 0
	if base.B2i32(bu == cO)|base.B2i32(bu == 25542640) == cO {
		goto aO
	}
aP:
	az = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cP = 0
	if base.B2i32(az == 25542640)|base.B2i32(az == cP)|base.B2i32(az == l+20) == cP {
		goto aQ
	}
aR:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = cQ
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cQ
	gs = *(*int32)(unsafe.Add(a, uint32(l)+96))
	if base.B2i32(l == 25542640)|base.B2i32(gs != 19700503) != 0 {
		goto l
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l)+100))
	if gt != 19641227 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
l:
	gu = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, _consts[99])) = gu
	goto h
aM:
	ay = cM
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ay)+64))
	*(*int32)(unsafe.Add(a, uint32(ay)+64)) = gr - 1
	cN = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if cN != 0 {
		ay = cN
		goto aS
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1062(m, bu)
	a = m.M
	b = m.StepsLeft
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
	goto aR
m:
	if r != 0 {
		goto aT
	}
aU:
	if cw == 0 {
		ai = bG
		goto e
	}
	fQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+128)) = uint8(fQ)
	ai = fQ
	goto e
z:
	cw = 0
	goto m
aV:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ai = 0
	goto e
ax:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	O = gv
	goto aa
ab:
	if uint32(O) <= 536870912 {
		goto aW
	}
aX:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	ai = 0
	goto e
aW:
	cT = 1
	cU = 2
	cV = 3
	gx = base.I32_div_u_s(O<<(uint(cU)%32)|cU, cV)
	if uint32(O) < uint32(cV) {
		goto aY
	}
	bv = cT << (uint(0-base.I32_clz(gx-cT)) % 32)
aZ:
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if gy != 0 {
		goto a0
	}
a1:
	m.StepsLeft = b - 1
	gA = Fn7724(m, cH, bv)
	a = m.M
	b = m.StepsLeft
	if gA != 2 {
		goto t
	}
	goto aX
aY:
	bv = 4
	goto aZ
a0:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if uint32(bv) <= uint32(int32(1)<<(uint(32-gz)%32)) {
		goto t
	}
	goto a1
ae:
	*(*int32)(unsafe.Add(a, _consts[105])) = 4704
	*(*int32)(unsafe.Add(a, _consts[98])) = 1
	by = 0
	m.StepsLeft = b - 1
	n = Fn8848(m, by, by, 8399986, 2, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = 25542672
	m.StepsLeft = b - 1
	Fn8854(m, n, 8637602, aA+12, P)
	a = m.M
	b = m.StepsLeft
	if n == by {
		goto n
	}
	cY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cY != 0 {
		goto a2
	}
a3:
	bz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c0 = 0
	if base.B2i32(bz == c0)|base.B2i32(bz == 25542640) == c0 {
		goto a4
	}
a5:
	aC = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c1 = 0
	if base.B2i32(aC == 25542640)|base.B2i32(aC == c1)|base.B2i32(aC == n+20) == c1 {
		goto a6
	}
a7:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = c2
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = c2
	gF = *(*int32)(unsafe.Add(a, uint32(n)+96))
	if base.B2i32(n == 25542640)|base.B2i32(gF != 19700503) != 0 {
		goto n
	}
	gG = *(*int32)(unsafe.Add(a, uint32(n)+100))
	if gG != 19641227 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
n:
	gH = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, _consts[99])) = gH
	goto i
a2:
	aB = cY
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aB)+64))
	*(*int32)(unsafe.Add(a, uint32(aB)+64)) = gE - 1
	cZ = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if cZ != 0 {
		aB = cZ
		goto a8
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn1062(m, bz)
	a = m.M
	b = m.StepsLeft
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
	goto a7
a9:
	gK = *(*int32)(unsafe.Add(a, _consts[106]))
	bA = *(*int32)(unsafe.Add(a, uint32(gK+bx)))
	if bA == 0 {
		cx = 4294967296
		goto u
	}
	m.StepsLeft = b - 1
	gL = Fn1018(m, bA)
	a = m.M
	b = m.StepsLeft
	cx = base.I64_extend_i32_u(gL) | base.I64_extend_i32_u(bA)<<32
	goto u
af:
	gJ = *(*int32)(unsafe.Add(a, _consts[100]))
	if bw <= gJ {
		goto a9
	}
	goto ag
j:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	fV = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = fV
	*(*int64)(unsafe.Add(a, uint32(o))) = fV
	goto x
A:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	fU = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = fU
	*(*int64)(unsafe.Add(a, uint32(o))) = fU
	goto x
ba:
	if bo == 3 {
		goto B
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+3)))
	if c9 == 95 {
		goto B
	}
	if c9 != 45 {
		goto A
	}
B:
	da = 3
	if uint32(da) <= uint32(X) {
		goto bb
	}
	al = X
bc:
	bC = 0
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(bC+Q))))
	if uint32((gP-97)&255) < 26 {
		goto be
	}
	goto j
ah:
	if uint64(au) < 12884901888 {
		goto A
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	if base.B2i32(c4 != 95)&base.B2i32(c4 != 45) != 0 {
		goto ba
	}
	c5 = 2
	if uint32(c5) <= uint32(X) {
		goto bf
	}
	c6 = X
bg:
	ak = c6
	goto ai
bf:
	c6 = c5
	goto bg
ak:
	base.MemoryCopy(m, E, Q, ak)
	goto al
bb:
	al = da
	goto bc
bh:
	if al != 0 {
		goto bi
	}
bj:
	dc = al + base.B2i32(17179869183 < uint64(au))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = X - dc
	dd = dc
	goto am
be:
	db = bC + 1
	if db != al {
		bC = db
		goto bd
	}
	goto bh
bi:
	base.MemoryCopy(m, E, Q, al)
	goto bj
an:
	aD = df
	goto ao
ap:
	base.MemoryCopy(m, E|3, h, aD)
	goto aq
ar:
	if K == 3 {
		goto C
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if di == 95 {
		goto C
	}
	if di != 45 {
		A = e
		goto c
	}
C:
	gX = base.B2i32(uint32(e) < 3)
	if uint32(e) < 3 {
		A = e
		goto c
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	dj = 48
	dk = 255
	dl = 9
	if base.B2i32(uint32(dl) < uint32((gY-dj)&dk))|base.B2i32(uint32(dl) < uint32((bD-dj)&dk)) != 0 {
		A = e
		goto c
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if 9 < uint32((gZ-48)&255) {
		A = e
		goto c
	}
	if uint32(e) < 3 {
		goto bk
	}
	dm = 3
bl:
	aE = dm
	dn = 3
	goto au
as:
	dh = e
	goto at
bk:
	dm = e
	goto bl
av:
	base.MemoryCopy(m, E|7, i, aE)
	goto aw
ay:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+170)))
	*(*uint8)(unsafe.Add(a, uint32(d)+114)) = uint8(g6)
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+168)))
	*(*uint16)(unsafe.Add(a, uint32(d)+112)) = uint16(g7)
	*(*uint8)(unsafe.Add(a, uint32(d)+119)) = uint8(bE)
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(d)+115)) = dt
	*(*uint16)(unsafe.Add(a, uint32(d)+120)) = uint16(aF)
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(aF)
	ja = *(*int64)(unsafe.Add(a, uint32(d)+112))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = ja
	m.StepsLeft = b - 1
	g8 = Fn7725(m, ds, d+72)
	a = m.M
	b = m.StepsLeft
	if g8 == dt {
		goto y
	}
	goto az
bm:
	aq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fg = l0 + 104
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = fg
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = l1
	if aq != 0 {
		goto bn
	}
bo:
	i2 = int32(*(*uint16)(unsafe.Add(a, _consts[107])))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(i2)
	jE = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(d))) = jE
	m.StepsLeft = b - 1
	i3 = Fn7725(m, d+160, d)
	a = m.M
	b = m.StepsLeft
	cw = i3
	goto m
aA:
	jc = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	jd = *(*int64)(unsafe.Add(a, uint32(Y)))
	bp = jd
	fX = jc
	goto aB
k:
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = co
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = cp
	io = m.G0
	v = io - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 41
	*(*int32)(unsafe.Add(a, uint32(v))) = 21518720
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 21518028
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c + 480
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = base.I64_extend_i32_u(v+8) | 158913789952
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = base.I64_extend_i32_u(v) | 163208757248
	m.StepsLeft = b - 1
	Fn197(m, 8389312, v+16, 21518764)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	if aJ < 0 {
		goto bq
	}
	ff = 1
br:
	co = aG
	cp = ff
	goto k
bs:
	f = c + 32
	m.StepsLeft = b - 1
	Z = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto bt
	}
bu:
	m.StepsLeft = b - 1
	Fn193(m, 4, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	co = 10
	cp = 0
	goto k
D:
	*(*uint16)(unsafe.Add(a, uint32(c)+527)) = uint16(aK)
	hk = int32(uint32(aK) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c+529))) = uint8(hk)
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+482)))
	*(*uint8)(unsafe.Add(a, uint32(c)+522)) = uint8(hl)
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+480)))
	*(*uint16)(unsafe.Add(a, uint32(c)+520)) = uint16(hm)
	*(*int32)(unsafe.Add(a, uint32(c)+523)) = dC
	m.StepsLeft = b - 1
	Fn292(m, c, c+520)
	a = m.M
	b = m.StepsLeft
	dE = bJ + 1
	if dE != 50 {
		bI = dD
		aG = aG&-16777216 | aK&16777215
		bJ = dE
		goto aC
	}
	goto bs
aE:
	dC = 0
	dD = bI
	aK = aI
	goto D
aG:
	if (dy|base.B2i32(aJ < 0))&1 != 0 {
		goto bp
	}
	*(*uint8)(unsafe.Add(a, uint32(c+480+R))) = uint8(aJ)
	dz = 0
	if R != dx {
		dB = dz
		goto aH
	}
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+487)))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(c+489))))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+483))
	dC = hi
	dD = dz
	aK = hg | hh<<16
	goto D
bv:
	aN = c + 480 | 3
	ad = c + 495
	bq = bp
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn246(m, c+480, c+32)
	a = m.M
	b = m.StepsLeft
	dI = *(*int32)(unsafe.Add(a, uint32(c)+480))
	if dI != 2 {
		goto bw
	}
	ae = c + 32
	bN = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	if bN == -2147483647 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn250(m, c+80)
	a = m.M
	b = m.StepsLeft
	if bN == -2147483648 {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	if dU != 0 {
		goto bx
	}
by:
	if bN == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, dT)
	a = m.M
	b = m.StepsLeft
o:
	dX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if dX == -2147483648 {
		goto F
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if dZ != 0 {
		goto bz
	}
bA:
	if dX == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, dY)
	a = m.M
	b = m.StepsLeft
F:
	bO = 1
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ao == 0 {
		goto bB
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	d3 = aR + 8
	jk = *(*int64)(unsafe.Add(a, uint32(aR)))
	fY = -9187201950435737472
	fZ = jk & fY
	if fZ == fY {
		goto bC
	}
	d7 = d3
	bQ = aR
	f2 = fZ
bD:
	d8 = 0
	cA = f2 ^ -9187201950435737472
	d9 = bQ + int32(uint32(base.I32_wrap_i64(base.I64_ctz(cA)))>>3)*-10
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9-10))))
	if ea == 128 {
		aY = d8
		aZ = d8
		a0 = bO
		goto p
	}
	eb = d9 - 9
	jm = *(*int64)(unsafe.Add(a, uint32(eb)))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+528)) = uint8(ht)
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = jm
	ec = 4
	if uint32(ao) <= uint32(ec) {
		goto bE
	}
	bR = ao
bF:
	f3 = base.I64_extend_i32_u(bR) * 10
	if base.I32_wrap_i64(int64(uint64(f3)>>32)) != 0 {
		goto G
	}
	aS = base.I32_wrap_i64(f3)
	if aS < 0 {
		goto G
	}
	ed = 1
	if aS == 0 {
		goto bG
	}
	m.StepsLeft = b - 1
	ee = Fn1061(m, aS)
	a = m.M
	b = m.StepsLeft
	if ee == 0 {
		goto bH
	}
	bS = bR
	S = ee
bI:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(ea)
	jn = *(*int64)(unsafe.Add(a, uint32(c)+520))
	*(*int64)(unsafe.Add(a, uint32(S)+1)) = jn
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+528)))
	*(*uint8)(unsafe.Add(a, uint32(S)+9)) = uint8(hu)
	ef = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ef
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bS
	eg = ao - ef
	if eg == 0 {
		aY = bS
		aZ = ed
		a0 = S
		goto p
	}
	bT = d7
	bU = bQ
	af = ed
	eh = S
	aT = eg
	cB = (cA - 1) & cA
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cB == 0 {
		goto bK
	}
	el = bT
	bW = bU
	br = cB
bL:
	em = *(*int32)(unsafe.Add(a, uint32(c)+32))
	en = bW + int32(uint32(base.I32_wrap_i64(base.I64_ctz(br)))>>3)*-10
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(en-10))))
	if eo == 128 {
		eA = af
		eB = em
		goto bM
	}
	ep = en - 9
	jp = *(*int64)(unsafe.Add(a, uint32(ep)))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+488)) = uint8(hv)
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = jp
	if em == af {
		goto bN
	}
	b4 = eh
bO:
	b5 = b4 + af*10
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(eo)
	jq = *(*int64)(unsafe.Add(a, uint32(c)+480))
	*(*int64)(unsafe.Add(a, uint32(b5)+1)) = jq
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+488)))
	*(*uint8)(unsafe.Add(a, uint32(b5)+9)) = uint8(hF)
	ex = 1
	ey = af + ex
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ey
	ez = aT - ex
	if ez != 0 {
		bT = el
		bU = bW
		af = ey
		eh = b4
		aT = ez
		cB = (br - 1) & br
		goto bJ
	}
	hG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eA = ao
	eB = hG
bM:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aY = eB
	aZ = eA
	a0 = hH
p:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b6 == 0 {
		goto H
	}
	eC = (b6*10 + 17) & -8
	if b6+eC == -9 {
		goto H
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn1062(m, hI-eC)
	a = m.M
	b = m.StepsLeft
H:
	m.StepsLeft = b - 1
	r = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	m.G0 = c + 560
	goto bm
bt:
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = 717
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 21664052
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = dF
	*(*int64)(unsafe.Add(a, uint32(Z))) = 4294967296
	m.StepsLeft = b - 1
	aa = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aa == dF {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = 807
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 21664808
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = dG
	*(*int64)(unsafe.Add(a, uint32(aa))) = 4294967296
	m.StepsLeft = b - 1
	ab = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if ab == dG {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = 316
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 22679236
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = dH
	*(*int64)(unsafe.Add(a, uint32(ab))) = 4294967296
	m.StepsLeft = b - 1
	ac = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if ac != dH {
		*(*int64)(unsafe.Add(a, uint32(ac)+16)) = 19
		*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 22688180
		am = 0
		*(*int32)(unsafe.Add(a, uint32(ac)+8)) = am
		*(*int64)(unsafe.Add(a, uint32(ac))) = 4294967296
		aL = 39
		*(*int32)(unsafe.Add(a, uint32(f)+92)) = aL
		aM = 40
		*(*int32)(unsafe.Add(a, uint32(f)+88)) = aM
		*(*uint8)(unsafe.Add(a, uint32(f)+84)) = uint8(am)
		F = 1
		*(*int32)(unsafe.Add(a, uint32(f)+80)) = F
		*(*int32)(unsafe.Add(a, uint32(f)+76)) = aa
		*(*int32)(unsafe.Add(a, uint32(f)+72)) = F
		*(*int32)(unsafe.Add(a, uint32(f)+68)) = aL
		*(*int32)(unsafe.Add(a, uint32(f)+64)) = aM
		*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(am)
		*(*int32)(unsafe.Add(a, uint32(f)+56)) = F
		*(*int32)(unsafe.Add(a, uint32(f)+52)) = Z
		*(*int32)(unsafe.Add(a, uint32(f)+48)) = F
		*(*int32)(unsafe.Add(a, uint32(f)+44)) = aL
		*(*int32)(unsafe.Add(a, uint32(f)+40)) = aM
		*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(am)
		*(*int32)(unsafe.Add(a, uint32(f)+32)) = F
		*(*int32)(unsafe.Add(a, uint32(f)+28)) = ab
		*(*int32)(unsafe.Add(a, uint32(f)+24)) = F
		*(*int32)(unsafe.Add(a, uint32(f)+20)) = aL
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = aM
		*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(am)
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = ac
		*(*int32)(unsafe.Add(a, uint32(f))) = F
		goto bv
	}
I:
	goto bu
q:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+524)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = cn
	in = m.G0
	u = in - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(u))) = 21518805
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 21518028
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c + 520
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = base.I64_extend_i32_u(u+8) | 158913789952
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = base.I64_extend_i32_u(u) | 163208757248
	m.StepsLeft = b - 1
	Fn197(m, 8389312, u+16, 21518852)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	if bk < 0 {
		goto bR
	}
	fe = 1
bS:
	cn = fe
	goto q
r:
	ju = *(*int64)(unsafe.Add(a, uint32(c)+535))
	*(*int64)(unsafe.Add(a, uint32(c)+455)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(c)+520))
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = jw
	b7 = 255
	eD = a3 & b7
	if base.B2i32(base.B2i32(a1&b7 != 117)|base.B2i32(a2&b7 != 110) == 0)&base.B2i32(eD == 100) != 0 {
		goto E
	}
	jx = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(aN))) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(c)+455))
	*(*int64)(unsafe.Add(a, uint32(aN)+15)) = jz
	*(*uint8)(unsafe.Add(a, uint32(c)+481)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(c)+480)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(c)+482)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(c)+551)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = 0
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+480)))
	b8 = 4 - int32(uint32(base.I32_clz(hM|eD<<16))>>3)
	if b8 != 0 {
		goto bT
	}
bU:
	eE = 255
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+554)))
	eF = hN + b8
	if uint32(eE) <= uint32(eF) {
		goto bV
	}
	a4 = eF
bW:
	*(*uint8)(unsafe.Add(a, uint32(c)+554)) = uint8(a4)
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+483)))
	if hO != 128 {
		goto bX
	}
	ca = a4
bY:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+487)))
	if hT != 128 {
		goto bZ
	}
	cc = ca
b0:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+490)))
	if hZ != 128 {
		goto b1
	}
	ce = cc
	f8 = bq
b2:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+498)))
	if h3 != 128 {
		goto b3
	}
	e7 = ce
	ga = f8
b4:
	bh = e7 & 255
	if uint32(bh) <= 10 {
		goto b5
	}
	cn = 0
	goto q
bP:
	m.StepsLeft = b - 1
	Fn193(m, 4, 12)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	Fn193(m, 1, aS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	jr = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(ad)+15))
	*(*int64)(unsafe.Add(a, uint32(c)+535)) = jt
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+494)))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+493)))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+492)))
	a1 = hL
	a2 = hK
	a3 = hJ
	goto r
bw:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if uint32(aO) <= 8 {
		goto b7
	}
	bM = 0
	cz = base.I64_extend_i32_u(aO)<<32 | 8
J:
	*(*int64)(unsafe.Add(a, uint32(c)+524)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = bM
	ho = m.G0
	s = ho - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(s))) = 21517992
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 21518028
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c + 520
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = base.I64_extend_i32_u(s+8) | 158913789952
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = base.I64_extend_i32_u(s) | 163208757248
	m.StepsLeft = b - 1
	Fn197(m, 8389312, s+16, 21518044)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	jh = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(ad)+15))
	*(*int64)(unsafe.Add(a, uint32(c)+535)) = jj
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+494)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+493)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+492)))
	if dI == 0 {
		a1 = dS
		a2 = dR
		a3 = dQ
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, dJ)
	a = m.M
	b = m.StepsLeft
	a1 = dS
	a2 = dR
	a3 = dQ
	goto r
b7:
	if aO == 0 {
		goto b6
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+484))
	dK = aO - 1
	dL = 0
	dM = dL
	an = dL
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*int8)(unsafe.Add(a, uint32(an+dJ))))
	if bK != 0 {
		goto ca
	}
	dO = 1
	if dK != an {
		dP = dO
		goto K
	}
	bM = dO
	cz = bq
	goto J
K:
	dM = dP
	an = an + 1
	goto b9
cb:
	if dK == an {
		goto b8
	}
	dP = 0
	goto K
ca:
	bL = 0
	hn = base.B2i32(bK < bL)
	if (dM|hn)&1 == bL {
		goto cb
	}
	if bK < bL {
		goto cc
	}
	dN = 1
cd:
	bM = dN
	cz = bq
	goto J
cc:
	dN = 2
	goto cd
bx:
	aP = dT
	dV = dU
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aP)))
	if hp != 0 {
		goto cf
	}
cg:
	dW = dV - 1
	if dW != 0 {
		aP = aP + 24
		dV = dW
		goto ce
	}
	goto by
cf:
	hq = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	m.StepsLeft = b - 1
	Fn1062(m, hq)
	a = m.M
	b = m.StepsLeft
	goto cg
bz:
	aQ = dY
	d0 = dZ
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if hr != 0 {
		goto ci
	}
cj:
	d1 = d0 - 1
	if d1 != 0 {
		aQ = aQ + 24
		d0 = d1
		goto ch
	}
	goto bA
ci:
	hs = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	m.StepsLeft = b - 1
	Fn1062(m, hs)
	a = m.M
	b = m.StepsLeft
	goto cj
bB:
	d2 = 0
	aY = d2
	aZ = d2
	a0 = bO
	goto p
bC:
	bP = d3
	d4 = aR
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = bP + 8
	d6 = d4 - 80
	jl = *(*int64)(unsafe.Add(a, uint32(bP)))
	f0 = -9187201950435737472
	f1 = jl & f0
	if f1 == f0 {
		bP = d5
		d4 = d6
		goto ck
	}
	d7 = d5
	bQ = d6
	f2 = f1
	goto bD
bE:
	bR = ec
	goto bF
bG:
	bS = 0
	S = bO
	goto bI
bK:
	bV = bT
	ei = bU
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = bV + 8
	ek = ei - 80
	jo = *(*int64)(unsafe.Add(a, uint32(bV)))
	f4 = -9187201950435737472
	f5 = jo & f4
	if f5 == f4 {
		bV = ej
		ei = ek
		goto cl
	}
	el = ej
	bW = ek
	br = f5 ^ -9187201950435737472
	goto bL
bN:
	aU = c + 32
	hw = m.G0
	T = hw - 16
	m.G0 = T
	bX = af + aT
	if uint32(bX) < uint32(aT) {
		goto cm
	}
	aV = 4
	aW = T + aV
	hx = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	er = 0
	aX = 1
	es = *(*int32)(unsafe.Add(a, uint32(aU)))
	et = es << (uint(aX) % 32)
	if uint32(et) < uint32(bX) {
		goto cn
	}
	bY = et
co:
	if uint32(bY) <= 4 {
		goto cp
	}
	bZ = bY
cq:
	f6 = base.I64_extend_i32_u(int32(10)) * base.I64_extend_i32_u(bZ)
	if base.I32_wrap_i64(int64(uint64(f6)>>32)) != 0 {
		b1 = er
		b2 = aX
		b3 = aV
		goto L
	}
	ap = base.I32_wrap_i64(f6)
	if ap < 0 {
		b1 = er
		b2 = aX
		b3 = aV
		goto L
	}
	if es != 0 {
		goto cr
	}
	if ap == 0 {
		ev = aX
		goto M
	}
	m.StepsLeft = b - 1
	hz = Fn1061(m, ap)
	a = m.M
	b = m.StepsLeft
	b0 = hz
cs:
	if b0 != 0 {
		ev = b0
		goto M
	}
	eu = 1
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = eu
	ew = eu
ct:
	b1 = ap
	b2 = ew
	b3 = 8
L:
	*(*int32)(unsafe.Add(a, uint32(aW+b3))) = b1
	*(*int32)(unsafe.Add(a, uint32(aW))) = b2
	hA = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if hA == 1 {
		goto cu
	}
	hD = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = hD
	m.G0 = T + 16
	hE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b4 = hE
	goto bO
cm:
	eq = 0
	m.StepsLeft = b - 1
	Fn191(m, eq, eq)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	bY = bX
	goto co
cp:
	bZ = aV
	goto cq
M:
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = ev
	ew = 0
	goto ct
cr:
	m.StepsLeft = b - 1
	hy = Fn1064(m, hx, ap)
	a = m.M
	b = m.StepsLeft
	b0 = hy
	goto cs
cu:
	hB = *(*int32)(unsafe.Add(a, uint32(T)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(T)+12))
	m.StepsLeft = b - 1
	Fn191(m, hB, hC)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	base.MemoryCopy(m, c+544, c+480, b8)
	goto bU
bV:
	a4 = eE
	goto bW
b5:
	e8 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+528)) = uint16(e8)
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = 0
	if bh != 0 {
		goto cv
	}
	cm = e8
	fd = 0
cw:
	*(*uint16)(unsafe.Add(a, uint32(c)+477)) = uint16(cm)
	ik = int32(uint32(cm) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c+479))) = uint8(ik)
	il = int32(*(*uint8)(unsafe.Add(a, uint32(c)+522)))
	*(*uint8)(unsafe.Add(a, uint32(c)+472)) = uint8(il)
	im = int32(*(*uint16)(unsafe.Add(a, uint32(c)+520)))
	*(*uint16)(unsafe.Add(a, uint32(c)+470)) = uint16(im)
	*(*int32)(unsafe.Add(a, uint32(c)+473)) = fd
	m.StepsLeft = b - 1
	Fn292(m, c, c+470)
	a = m.M
	b = m.StepsLeft
	bq = ga
	goto E
a:
	ig = m.G0
	t = ig - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 25
	*(*int32)(unsafe.Add(a, uint32(t))) = 21518780
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 21518868
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c + 559
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = base.I64_extend_i32_u(t+8) | 158913789952
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = base.I64_extend_i32_u(t) | 163208757248
	m.StepsLeft = b - 1
	Fn197(m, 8389312, t+16, 21518884)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	eG = a4 & 255
	if 9 < uint32(eG) {
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c)+483))
	eH = c + 544
	hQ = 45
	*(*uint8)(unsafe.Add(a, uint32(eH+eG))) = uint8(hQ)
	eI = 255
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+554)))
	eJ = hR + 1
	if uint32(eI) <= uint32(eJ) {
		goto cx
	}
	a5 = eJ
cy:
	*(*uint8)(unsafe.Add(a, uint32(c)+554)) = uint8(a5)
	a6 = 4 - int32(uint32(base.I32_clz(hP))>>3)
	if 10 < uint32(a6+a5) {
		goto a
	}
	if a6 != 0 {
		goto cz
	}
cA:
	eK = 255
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+554)))
	eL = hS + a6
	if uint32(eK) <= uint32(eL) {
		goto cB
	}
	b9 = eL
cC:
	*(*uint8)(unsafe.Add(a, uint32(c)+554)) = uint8(b9)
	ca = b9
	goto bY
cx:
	a5 = eI
	goto cy
cz:
	base.MemoryCopy(m, a5+eH, aN, a6)
	goto cA
cB:
	b9 = eK
	goto cC
bZ:
	eM = ca & 255
	if 9 < uint32(eM) {
		goto a
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(c+489))))
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+487)))
	eN = c + 544
	hW = 45
	*(*uint8)(unsafe.Add(a, uint32(eN+eM))) = uint8(hW)
	eO = 255
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+554)))
	eP = hX + 1
	if uint32(eO) <= uint32(eP) {
		goto cD
	}
	a7 = eP
cE:
	*(*uint8)(unsafe.Add(a, uint32(c)+554)) = uint8(a7)
	a8 = 4 - int32(uint32(base.I32_clz(hV|hU<<16))>>3)
	if 10 < uint32(a8+a7) {
		goto a
	}
	if a8 != 0 {
		goto cF
	}
cG:
	eQ = 255
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+554)))
	eR = hY + a8
	if uint32(eQ) <= uint32(eR) {
		goto cH
	}
	cb = eR
cI:
	*(*uint8)(unsafe.Add(a, uint32(c)+554)) = uint8(cb)
	cc = cb
	goto b0
cD:
	a7 = eO
	goto cE
cF:
	base.MemoryCopy(m, a7+eN, c+487, a8)
	goto cG
cH:
	cb = eQ
	goto cI
b1:
	eS = cc & 255
	if 9 < uint32(eS) {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(c)+490))
	eT = c + 544
	h0 = 45
	*(*uint8)(unsafe.Add(a, uint32(eT+eS))) = uint8(h0)
	eU = 255
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+554)))
	eV = h1 + 1
	if uint32(eU) <= uint32(eV) {
		goto cJ
	}
	a9 = eV
cK:
	*(*uint8)(unsafe.Add(a, uint32(c)+554)) = uint8(a9)
	ba = 8 - int32(uint32(base.I32_wrap_i64(base.I64_clz(f7)))>>3)
	if 10 < uint32(ba+a9) {
		goto a
	}
	if ba != 0 {
		goto cL
	}
cM:
	eW = 255
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+554)))
	eX = h2 + ba
	if uint32(eW) <= uint32(eX) {
		goto cN
	}
	cd = eX
cO:
	*(*uint8)(unsafe.Add(a, uint32(c)+554)) = uint8(cd)
	ce = cd
	f8 = f7
	goto b2
cJ:
	a9 = eU
	goto cK
cL:
	base.MemoryCopy(m, a9+eT, c+490, ba)
	goto cM
cN:
	cd = eW
	goto cO
b3:
	eY = ce & 255
	if 9 < uint32(eY) {
		goto a
	}
	ag = c + 544
	h4 = 45
	*(*uint8)(unsafe.Add(a, uint32(eY+ag))) = uint8(h4)
	eZ = 255
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+554)))
	e0 = h5 + 1
	if uint32(eZ) <= uint32(e0) {
		goto cP
	}
	bb = e0
cQ:
	*(*uint8)(unsafe.Add(a, uint32(c)+554)) = uint8(bb)
	if 9 < uint32(bb) {
		goto a
	}
	cf = 255
	h6 = 117
	*(*uint8)(unsafe.Add(a, uint32(bb&cf+ag))) = uint8(h6)
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+554)))
	e1 = h7 + 1
	if uint32(cf) <= uint32(e1) {
		goto cR
	}
	bc = e1
cS:
	*(*uint8)(unsafe.Add(a, uint32(c)+554)) = uint8(bc)
	if 9 < uint32(bc) {
		goto a
	}
	cg = 255
	h8 = 45
	*(*uint8)(unsafe.Add(a, uint32(bc&cg+ag))) = uint8(h8)
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+554)))
	e2 = h9 + 1
	if uint32(cg) <= uint32(e2) {
		goto cT
	}
	bd = e2
cU:
	*(*uint8)(unsafe.Add(a, uint32(c)+554)) = uint8(bd)
	if 8 < uint32(bd) {
		goto a
	}
	ch = 255
	ia = 25715
	*(*uint16)(unsafe.Add(a, uint32(bd&ch+ag))) = uint16(ia)
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(c)+554)))
	e3 = ib + 2
	if uint32(ch) <= uint32(e3) {
		goto cV
	}
	be = e3
cW:
	*(*uint8)(unsafe.Add(a, uint32(c)+554)) = uint8(be)
	if 9 < uint32(be) {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(c)+498))
	ci = 255
	ic = 45
	*(*uint8)(unsafe.Add(a, uint32(be&ci+ag))) = uint8(ic)
	id = int32(*(*uint8)(unsafe.Add(a, uint32(c)+554)))
	e4 = id + 1
	if uint32(ci) <= uint32(e4) {
		goto cX
	}
	bf = e4
cY:
	*(*uint8)(unsafe.Add(a, uint32(c)+554)) = uint8(bf)
	bg = 8 - int32(uint32(base.I32_wrap_i64(base.I64_clz(f9)))>>3)
	if 10 < uint32(bg+bf) {
		goto a
	}
	if bg != 0 {
		goto cZ
	}
c0:
	e5 = 255
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(c)+554)))
	e6 = ie + bg
	if uint32(e5) <= uint32(e6) {
		goto c1
	}
	cj = e6
c2:
	*(*uint8)(unsafe.Add(a, uint32(c)+554)) = uint8(cj)
	e7 = cj
	ga = f9
	goto b4
cP:
	bb = eZ
	goto cQ
cR:
	bc = cf
	goto cS
cT:
	bd = cg
	goto cU
cV:
	be = ch
	goto cW
cX:
	bf = ci
	goto cY
cZ:
	base.MemoryCopy(m, ag+bf, c+498, bg)
	goto c0
c1:
	cj = e5
	goto c2
cv:
	bi = bh - 1
	bj = c + 520
	ck = c + 544
	e9 = 0
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*int8)(unsafe.Add(a, uint32(ck))))
	if bk != 0 {
		goto c4
	}
	fa = 0
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(fa)
	fb = 1
	if bi == fa {
		cn = fb
		goto q
	}
	fc = fb
c5:
	cl = 1
	bi = bi - cl
	bj = bj + cl
	ck = ck + cl
	e9 = fc
	goto c3
c6:
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(c)+527)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(c+529))))
	ij = *(*int32)(unsafe.Add(a, uint32(c)+523))
	cm = ih | ii<<16
	fd = ij
	goto cw
c4:
	if (e9|base.B2i32(bk < 0))&1 != 0 {
		goto bQ
	}
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(bk)
	if bi == 0 {
		goto c6
	}
	fc = 0
	goto c5
bR:
	fe = 2
	goto bS
bq:
	ff = 2
	goto br
bn:
	if uint32(aq) <= 536870912 {
		goto c7
	}
c8:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	cw = 0
	goto m
N:
	fk = d + 126
	fl = d + 136
	ar = 0
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = d + 152
	fm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(ar) < uint32(fm) {
		goto da
	}
	iE = m.G0
	G = iE - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = fm
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ar
	gb = 154618822656
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = base.I64_extend_i32_u(G+8) | gb
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = base.I64_extend_i32_u(G+12) | gb
	m.StepsLeft = b - 1
	Fn197(m, 8389145, G+16, 21519100)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	fh = 1
	fi = 2
	fj = 3
	ip = base.I32_div_u_s(aq<<(uint(fi)%32)|fi, fj)
	if uint32(aq) < uint32(fj) {
		goto db
	}
	cq = fh << (uint(0-base.I32_clz(ip-fh)) % 32)
dc:
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if iq != 0 {
		goto dd
	}
de:
	m.StepsLeft = b - 1
	is = Fn7724(m, fg, cq)
	a = m.M
	b = m.StepsLeft
	if is != 2 {
		goto N
	}
	goto c8
db:
	cq = 4
	goto dc
dd:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if uint32(cq) <= uint32(int32(1)<<(uint(32-ir)%32)) {
		goto N
	}
	goto de
b:
	if p != 0 {
		goto df
	}
	fo = 1
dg:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = fo
	jA = *(*int64)(unsafe.Add(a, uint32(d)+152))
	gc = 32
	gd = base.I64_rotr(jA, gc)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = gd
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = gd
	q = d + 132
	H = d + 48
	iF = 0
	iG = m.G0
	I = iG - 16
	*(*uint16)(unsafe.Add(a, uint32(I)+8)) = uint16(iF)
	*(*int64)(unsafe.Add(a, uint32(I))) = 0
	av = *(*int64)(unsafe.Add(a, uint32(H)))
	bs = int64(uint64(av) >> (uint(gc) % 64))
	ah = base.I32_wrap_i64(bs)
	U = base.I32_wrap_i64(av)
	if bs != 2 {
		goto dh
	}
	if uint64(av) < 8589934592 {
		goto s
	}
	as = 2
di:
	cr = 0
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(cr+U))))
	if 26 <= uint32((iH-97)&255) {
		goto s
	}
	fs = cr + 1
	if fs != as {
		cr = fs
		goto dj
	}
	if as != 0 {
		goto dk
	}
dl:
	ft = as + base.B2i32(bs != 2)
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ah - ft
	fy = ft
dm:
	*(*int32)(unsafe.Add(a, uint32(H))) = fy + U
	y = *(*int64)(unsafe.Add(a, uint32(H)))
	L = int64(uint64(y) >> 32)
	B = base.I32_wrap_i64(L)
	j = base.I32_wrap_i64(y)
	if y&-4294967296 == 17179869184 {
		goto O
	}
	if uint64(y) < 21474836480 {
		g = B
		k = j
		W = y
		N = L
		goto g
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if fz == 95 {
		goto O
	}
	if fz != 45 {
		g = B
		k = j
		W = y
		N = L
		goto g
	}
O:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 25 < uint32((iJ-65)&255) {
		g = B
		k = j
		W = y
		N = L
		goto g
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 25 < uint32((iK-97)&255) {
		g = B
		k = j
		W = y
		N = L
		goto g
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if 25 < uint32((iL-97)&255) {
		g = B
		k = j
		W = y
		N = L
		goto g
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if 25 < uint32((iM-97)&255) {
		g = B
		k = j
		W = y
		N = L
		goto g
	}
	fA = 4
	if uint32(fA) <= uint32(B) {
		goto dn
	}
	bl = B
do:
	if bl != 0 {
		goto dp
	}
dq:
	fB = bl + base.B2i32(L != 4)
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = B - fB
	*(*int32)(unsafe.Add(a, uint32(H))) = fB + j
	cC = *(*int64)(unsafe.Add(a, uint32(H)))
	ge = int64(uint64(cC) >> 32)
	g = base.I32_wrap_i64(ge)
	k = base.I32_wrap_i64(cC)
	W = cC
	N = ge
g:
	if N == 2 {
		goto P
	}
	if uint64(W) < 12884901888 {
		C = g
		goto d
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if ct == 95 {
		goto P
	}
	if ct != 45 {
		goto dr
	}
P:
	iN = base.B2i32(uint32(g) < 2)
	if uint32(g) < 2 {
		C = g
		goto d
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 25 < uint32((iO-65)&255) {
		C = g
		goto d
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 26 <= uint32((iP-65)&255) {
		C = g
		goto d
	}
	if uint32(g) < 2 {
		goto ds
	}
	fC = 2
dt:
	bm = fC
	fI = 2
du:
	if bm != 0 {
		goto dv
	}
dw:
	C = g - bm - base.B2i32(fI != g)
d:
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(I)+8)))
	*(*uint16)(unsafe.Add(a, uint32(q)+8)) = uint16(iT)
	jB = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(q))) = jB
	fJ = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+17)) = uint16(fJ)
	iU = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(iU)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = C
	*(*uint8)(unsafe.Add(a, uint32(q)+19)) = uint8(fJ)
Q:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+148)))
	if iV == 0 {
		goto aV
	}
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(fl))))
	*(*uint16)(unsafe.Add(a, uint32(fk))) = uint16(iW)
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+2)))
	*(*uint8)(unsafe.Add(a, uint32(fk)+2)) = uint8(iX)
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+134)))
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(fK)
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+132)))
	*(*uint16)(unsafe.Add(a, uint32(d)+122)) = uint16(fL)
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+135)))
	*(*uint8)(unsafe.Add(a, uint32(d)+125)) = uint8(fM)
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+139)))
	*(*uint8)(unsafe.Add(a, uint32(d)+129)) = uint8(cu)
	*(*uint8)(unsafe.Add(a, uint32(d)+170)) = uint8(fK)
	*(*uint16)(unsafe.Add(a, uint32(d)+168)) = uint16(fL)
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(d)+140)))
	*(*uint16)(unsafe.Add(a, uint32(d)+130)) = uint16(bn)
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(bn)
	jC = *(*int64)(unsafe.Add(a, uint32(d)+122))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = jC
	fN = d + 160
	m.StepsLeft = b - 1
	iY = Fn7725(m, fN, d+32)
	a = m.M
	b = m.StepsLeft
	if iY == 0 {
		goto z
	}
	cv = 0
	if base.B2i32(fM == cv)|base.B2i32(cu == cv) == cv {
		goto dx
	}
dy:
	fP = ar + 1
	if aq != fP {
		ar = fP
		goto c9
	}
	goto bo
da:
	it = *(*int32)(unsafe.Add(a, uint32(r)+4))
	p = it + ar*10
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if iu == 0 {
		goto dz
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if iv == 0 {
		goto dA
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if iw == 0 {
		goto dB
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	if ix == 0 {
		goto dC
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if iy == 0 {
		goto dD
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if iz == 0 {
		goto dE
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if iA == 0 {
		goto dF
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+7)))
	if iB == 0 {
		goto dG
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if iC == 0 {
		goto dH
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if iD != 0 {
		goto dI
	}
	fn = 9
dJ:
	*(*int32)(unsafe.Add(a, uint32(w))) = fn
	goto b
dz:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	goto b
dA:
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	goto b
dB:
	*(*int32)(unsafe.Add(a, uint32(w))) = 2
	goto b
dC:
	*(*int32)(unsafe.Add(a, uint32(w))) = 3
	goto b
dD:
	*(*int32)(unsafe.Add(a, uint32(w))) = 4
	goto b
dE:
	*(*int32)(unsafe.Add(a, uint32(w))) = 5
	goto b
dF:
	*(*int32)(unsafe.Add(a, uint32(w))) = 6
	goto b
dG:
	*(*int32)(unsafe.Add(a, uint32(w))) = 7
	goto b
dH:
	*(*int32)(unsafe.Add(a, uint32(w))) = 8
	goto b
dI:
	fn = 10
	goto dJ
df:
	fo = p
	goto dg
s:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	gg = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gg
	*(*int64)(unsafe.Add(a, uint32(q))) = gg
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	gf = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gf
	*(*int64)(unsafe.Add(a, uint32(q))) = gf
	goto Q
dK:
	if bs == 3 {
		goto S
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(U)+3)))
	if fu == 95 {
		goto S
	}
	if fu != 45 {
		goto R
	}
S:
	fv = 3
	if uint32(fv) <= uint32(ah) {
		goto dL
	}
	at = ah
dM:
	cs = 0
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(cs+U))))
	if uint32((iI-97)&255) < 26 {
		goto dO
	}
	goto s
dh:
	if uint64(av) < 12884901888 {
		goto R
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	if base.B2i32(fp != 95)&base.B2i32(fp != 45) != 0 {
		goto dK
	}
	fq = 2
	if uint32(fq) <= uint32(ah) {
		goto dP
	}
	fr = ah
dQ:
	as = fr
	goto di
dP:
	fr = fq
	goto dQ
dk:
	base.MemoryCopy(m, I, U, as)
	goto dl
dL:
	at = fv
	goto dM
dR:
	if at != 0 {
		goto dS
	}
dT:
	fx = at + base.B2i32(17179869183 < uint64(av))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ah - fx
	fy = fx
	goto dm
dO:
	fw = cs + 1
	if fw != at {
		cs = fw
		goto dN
	}
	goto dR
dS:
	base.MemoryCopy(m, I, U, at)
	goto dT
dn:
	bl = fA
	goto do
dp:
	base.MemoryCopy(m, I|3, j, bl)
	goto dq
dr:
	if N == 3 {
		goto T
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if fD == 95 {
		goto T
	}
	if fD != 45 {
		C = g
		goto d
	}
T:
	iQ = base.B2i32(uint32(g) < 3)
	if uint32(g) < 3 {
		C = g
		goto d
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	fE = 48
	fF = 255
	fG = 9
	if base.B2i32(uint32(fG) < uint32((iR-fE)&fF))|base.B2i32(uint32(fG) < uint32((ct-fE)&fF)) != 0 {
		C = g
		goto d
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 9 < uint32((iS-48)&255) {
		C = g
		goto d
	}
	if uint32(g) < 3 {
		goto dU
	}
	fH = 3
dV:
	bm = fH
	fI = 3
	goto du
ds:
	fC = g
	goto dt
dU:
	fH = g
	goto dV
dv:
	base.MemoryCopy(m, I|7, k, bm)
	goto dw
dx:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+170)))
	*(*uint8)(unsafe.Add(a, uint32(d)+114)) = uint8(iZ)
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+168)))
	*(*uint16)(unsafe.Add(a, uint32(d)+112)) = uint16(i0)
	*(*uint8)(unsafe.Add(a, uint32(d)+119)) = uint8(cu)
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(d)+115)) = fO
	*(*uint16)(unsafe.Add(a, uint32(d)+120)) = uint16(bn)
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(bn)
	jD = *(*int64)(unsafe.Add(a, uint32(d)+112))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = jD
	m.StepsLeft = b - 1
	i1 = Fn7725(m, fN, d+16)
	a = m.M
	b = m.StepsLeft
	if i1 == fO {
		goto z
	}
	goto dy
aT:
	i4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if i4 != 0 {
		goto dW
	}
dX:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto aU
dW:
	i5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	Fn1062(m, i5)
	a = m.M
	b = m.StepsLeft
	goto dX
}
