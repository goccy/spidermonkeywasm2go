//go:build !arm64 && !amd64

package p31

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p30"
	"sync/atomic"
	"unsafe"
)

func Fn30(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	var d, e, g, h, f, i int32
	if l1 != 0 {
		m.StepsLeft = a - 1
		Fn35(m, l0, base.I64_extend_i32_u(int32(0))|base.I64_extend_i32_u(int32(1))<<3)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn79(m, l0, 10)
		b = m.M
		a = m.StepsLeft
		c = base.I64_extend_i32_u(l1)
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
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn2676(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i6, z, e7, i7, i8, i9, ce, ja, j, ad, e8, e9, jb, fa, fb int32
	var cf, jc, jd, fc, je, n, cg, jf, aO, jg, jh, aP, ch, ci, cj, ji int32
	var jj, ck, jk, jl, e, jm, jn, jo, cl, fd, fe, jp, ff, fg, fh, jq int32
	var fi, jr, fj, fk, js, fl, fm, fn, jt, ju, T, fo, aQ, fp, fq, fr int32
	var fs, jv, ft, jw, fu, aR, fv, jx, aS, jy, jz, aT, cm, cn, co, jA int32
	var jB, cp, jC, jD, jE, fw, cq, cr, fx, fy, jF, aU, jG, fz, fA, fB int32
	var al, fC, jH, fD, jI, cs, aV, jJ, jK, aW, ct, cu, cv, jL, jM, cw int32
	var jN, jO, A, jP, fE, jQ, jR, fF, am, jS, B, jT, fG, jU, jV, cx int32
	var cy, jW, jX, jY, jZ, j0, cz, j1, j2, fH, aX, j3, j4, aY, cA, cB int32
	var cC, j5, j6, cD, j7, j8, C, j9, ka, kb, kc, fI, kd, fJ, cE, ke int32
	var kf, aZ, kg, kh, a0, cF, cG, cH, ki, kj, cI, kk, kl, O, km, kn int32
	var ko, kp, kq, fK, fL, kr, fM, fN, ks, kt, fO, ku, cJ, kv, f, P int32
	var kw, a1, kx, ky, a2, cK, cL, cM, kz, kA, cN, kB, kC, g, kD, fP int32
	var kE, kF, Q, cO, an, fQ, cP, fR, fS, kG, fT, fU, fV, kH, kI, ae int32
	var a3, fW, cQ, kJ, fX, fY, fZ, kK, f0, kL, f1, cR, f2, kM, a4, kN int32
	var kO, a5, cS, cT, cU, kP, kQ, cV, kR, kS, kT, f3, cW, cX, f4, f5 int32
	var kU, a6, kV, f6, f7, f8, ao, f9, kW, ga, kX, cY, a7, kY, kZ, a8 int32
	var cZ, c0, c1, k0, k1, c2, k2, k3, c3, k4, c4, k5, D, gb, gc, k6 int32
	var k7, gd, ge, k8, gf, gg, gh, k9, gi, la, gj, gk, lb, gl, gm, gn int32
	var lc, ld, af, gp, gq, gr, c5, le, gs, gt, gu, lf, gv, lg, gw, c6 int32
	var gx, lh, a9, li, lj, ba, c7, c8, c9, lk, ll, da, lm, ln, lo, gy int32
	var db, dc, gz, gA, lp, bb, lq, gB, gC, gD, ap, gE, lr, gF, gG, ls int32
	var dd, bc, lt, lu, bd, de, df, dg, lv, lw, dh, lx, ly, di, lz, dj int32
	var lA, gH, gI, lB, gJ, lC, gK, lD, gL, gM, gN, lE, gO, lF, gP, dk int32
	var gQ, lG, be, lH, lI, bf, dl, dm, dn, lJ, lK, do, lL, lM, dp, lN int32
	var gR, dq, dr, gS, gT, lO, bg, lP, gU, gV, gW, aq, gX, lQ, gY, lR int32
	var ds, bh, lS, lT, bi, dt, du, dv, lU, lV, dw, lW, lX, dx, lY, s int32
	var ar, gZ, lZ, l1, l2, l3, l4, g0, l5, dy, l6, l7, g1, bj, l8, l9 int32
	var bk, dz, dA, dB, ma, mb, dC, mc, md, t, me, mf, mg, mh, mi, g2 int32
	var g3, mj, g4, g5, g6, mk, ml, g7, g8, g9, ha, mm, hb, hc, mn, hd int32
	var mo, mp, he, mq, dD, hf, mr, ms, hg, dE, bl, mt, mu, mv, hh, mw int32
	var hi, mx, my, bm, mz, mA, bn, dF, dG, dH, mB, mC, dI, mD, mE, E int32
	var mF, hj, mG, mH, mI, mJ, mK, mL, hk, bo, d, as, dJ, mM, hl, at int32
	var mN, mO, au, dK, mP, bp, mQ, mR, mS, mT, hm, mU, mV, dL, mW, mX int32
	var hn, av, dM, mY, ho, mZ, hp, hq, aw, m0, hr, dN, m1, hs, m2, ht int32
	var m3, hu, ag, hv, m4, bq, m5, m6, br, dO, dP, dQ, m7, m8, dR, m9 int32
	var na, F, nb, hw, nc, nd, ne, nf, ng, nh, hx, bs, hy, ni, nj, u int32
	var nk, bt, dS, nl, nm, nn, hz, no, np, dT, nq, nr, dU, ns, nt, nu int32
	var bu, nv, nw, bv, dV, dW, dX, nx, ny, dY, nz, nA, G, nB, hA, nC int32
	var nD, nE, nF, nG, nH, hB, ah, dZ, nI, hC, nJ, hD, d0, hE, nK, hF int32
	var nL, bw, hG, d1, hH, nM, nN, hI, hJ, hK, nO, hL, nP, nQ, nR, hM int32
	var hN, ax, hO, d2, nS, hP, nT, nU, hQ, nV, hR, hS, k, U, V, o int32
	var ay, nW, az, nX, aA, nY, bx, nZ, by, hT, bz, d3, hU, hV, bA, d4 int32
	var n0, d5, bB, d6, d7, hW, hX, W, X, p, aB, n1, aC, n2, aD, n3 int32
	var bC, n4, bD, hY, bE, d8, hZ, h0, bF, d9, n5, ea, bG, eb, ec, h1 int32
	var n6, h2, n7, n8, n9, ed, H, h3, h4, oa, h5, h6, ob, h7, oc, od int32
	var h8, oe, I, of, bH, ee, og, oh, oi, h9, oj, ok, ef, ol, om, eg int32
	var on, oo, op, bI, oq, or, bJ, eh, ei, ej, os, ot, ek, ou, ov, J int32
	var ow, ia, ox, oy, oz, oA, oB, oC, ib, ai, ic, oD, bK, aE, el, oE int32
	var oF, oG, oH, oI, id, oJ, oK, em, oL, oM, oN, bL, oO, oP, bM, en int32
	var eo, ep, oQ, oR, eq, oS, oT, K, oU, ie, oV, oW, oX, oY, oZ, o0 int32
	var ig, aj, o1, o2, o3, L, aF, ih, ii, o4, ij, o5, o6, o7, o8, o9 int32
	var pa, pb, er, pc, pd, pe, bN, ik, pf, pg, il, ph, bO, pi, pj, bP int32
	var es, et, eu, pk, pl, ev, pm, pn, v, po, ew, pp, pq, pr, ps, pt int32
	var pu, im, bQ, ex, in, io, pv, pw, bR, ip, ey, ez, iq, px, py, pz int32
	var ir, pA, eA, pB, pC, pD, pE, R, is, eB, l, Y, q, aG, pF, aH int32
	var pG, aI, pH, bS, pI, bT, it, bU, eC, iu, iv, bV, eD, pJ, eE, bW int32
	var eF, eG, iw, ix, Z, aa, r, aJ, pK, aK, pL, aL, pM, bX, pN, bY int32
	var iy, bZ, eH, iz, iA, b0, eI, pO, eJ, b1, eK, eL, iB, pP, iC, pQ int32
	var pR, pS, eM, N, iD, iE, pT, iF, iG, pU, iH, pV, pW, iI, pX, iJ int32
	var iK, iL, pY, b2, pZ, p0, b3, eN, eO, eP, p1, p2, eQ, p3, p4, w int32
	var p5, eR, p6, p7, p8, p9, qa, qb, iM, iN, iO, b4, iP, qc, b5, qd int32
	var qe, b6, eS, eT, eU, qf, qg, eV, qh, qi, x, qj, eW, qk, ql, qm int32
	var qn, qo, qp, iQ, qq, iR, qr, qs, aM, eX, qt, b7, qu, qv, b8, eY int32
	var eZ, e0, qw, qx, e1, qy, qz, S, ab, qA, qB, qC, qD, iS, qE, aN int32
	var ac, qF, qG, iT, iU, qH, qI, qJ, qK, qL, b9, qM, qN, ca, e2, e3 int32
	var e4, qO, qP, e5, qQ, qR, y, qS, iV, qT, qU, qV, qW, qX, qY, iW int32
	var ak, iX, i, iY, h, cb, cc, qZ, cd, q0 int32
	var iZ, i0, q1, q2, i1, q3, q4, i2, q5, q6, i3, q7, q8, i4, q9, ra int64
	var e6, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, i5, rl int64
	_, _, _, _ = n0, n5, pJ, pO
	c = 0
	i6 = m.G0
	z = i6 - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = c
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i7 = *(*int32)(unsafe.Add(a, uint32(e7)+16))
	if i7 == c {
		goto aR
	}
aS:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 218, 0, 1)
	a = m.M
	b = m.StepsLeft
	h = c
b:
	m.G0 = z + 16
	m.StepsLeft = b
	return h
k:
	qZ = m.G0
	cd = qZ - 16
	m.G0 = cd
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(cd))) = cc
	m.StepsLeft = b - 1
	q0 = Fn10873(m, 8584077, cd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = q0
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	ce = l0 + 628
	ja = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	j = *(*int32)(unsafe.Add(a, uint32(ce+ja<<5)))
	ad = l0 + 948
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if e8 != 0 {
		goto aU
	}
	cf = 0
	m.StepsLeft = b - 1
	jc = Fn3324(m, ad, z+12, cf)
	a = m.M
	b = m.StepsLeft
	if jc == cf {
		h = cf
		goto b
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(z)+12)))
	fc = jd
aV:
	switch fc&255 - 13 {
	case 0:
		goto aW
	default:
	case 16:
		goto aX
	case 21:
		goto aY
	case 27:
		goto aZ
	case 28:
		goto a0
	case 40:
		goto a1
	case 44:
		goto a2
	case 50:
		goto a3
	case 88:
		goto a4
	}
	iY = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 204, iY, 1)
	a = m.M
	b = m.StepsLeft
	h = iY
	goto b
aR:
	i8 = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(i8)+4)))
	if i9&2 != 0 {
		goto aT
	}
	goto aS
aU:
	e9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = e8 - e9
	jb = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fa = (jb + e9) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fa
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fa<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(z)+12)) = uint8(fb)
	fc = fb
	goto aV
aY:
	o3 = m.G0
	L = o3 - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = 0
	aF = l0 + 948
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ih != 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	o6 = Fn3324(m, aF, L+14, 1)
	a = m.M
	b = m.StepsLeft
	if o6 == 0 {
		i = c
		goto c
	}
a6:
	o7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+8))
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+40))
	m.StepsLeft = b - 1
	pa = Fn1766(m, o9, 536870991)
	a = m.M
	b = m.StepsLeft
	switch pa {
	case 0:
		i = c
		goto c
	case 1:
		goto a7
	default:
	}
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	er = Fn3183(m, pb+240, 536870991)
	a = m.M
	b = m.StepsLeft
	if er == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = er
	m.StepsLeft = b - 1
	Fn11114(m, l0, 213, L, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, er)
	a = m.M
	b = m.StepsLeft
	i = c
c:
	m.G0 = L + 16
	h = i
	goto b
a3:
	m.StepsLeft = b - 1
	o2 = Fn2715(m, l0, j, 4)
	a = m.M
	b = m.StepsLeft
	h = o2
	goto b
a0:
	m.StepsLeft = b - 1
	o1 = Fn2715(m, l0, j, 5)
	a = m.M
	b = m.StepsLeft
	h = o1
	goto b
a1:
	oD = m.G0
	bK = oD - 16
	m.G0 = bK
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = aE
	m.StepsLeft = b - 1
	el = Fn2673(m, l0, aE, aE, aE)
	a = m.M
	b = m.StepsLeft
	if el == aE {
		aj = c
		goto e
	}
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+8))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+40))
	oH = *(*int32)(unsafe.Add(a, uint32(el)+16))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+20))
	id = *(*int32)(unsafe.Add(a, uint32(oI)+16))
	m.StepsLeft = b - 1
	oJ = Fn1766(m, oG, id)
	a = m.M
	b = m.StepsLeft
	switch oJ {
	case 0:
		aj = c
		goto e
	case 1:
		goto a9
	default:
	}
	oK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	em = Fn3183(m, oK+240, id)
	a = m.M
	b = m.StepsLeft
	if em == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = em
	m.StepsLeft = b - 1
	Fn11114(m, l0, 213, bK, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, em)
	a = m.M
	b = m.StepsLeft
	aj = c
e:
	m.G0 = bK + 16
	h = aj
	goto b
a2:
	dZ = l0 + 624
	nI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hC = dZ + nI<<5
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if nJ == 0 {
		goto x
	}
	hD = z + 14
	d0 = l0 + 88
	hE = *(*int32)(unsafe.Add(a, uint32(hC)+8))
	nK = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	hF = 0
	nL = *(*int32)(unsafe.Add(a, uint32(d0)+528))
	bw = nK - nL
	hG = bw + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	if uint32(hG) < uint32(d1) {
		goto bb
	}
	hJ = hF
	hK = hF
bc:
	*(*uint8)(unsafe.Add(a, uint32(hD)+1)) = uint8(hK)
	*(*uint8)(unsafe.Add(a, uint32(hD))) = uint8(hJ)
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(z)+15)))
	if nO == 0 {
		goto bd
	}
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+14)))
	if nP == 0 {
		goto x
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+(nQ+1)&3<<5))))
	h2 = nR
be:
	if h2&255 != 29 {
		goto y
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	n8 = *(*int32)(unsafe.Add(a, uint32(ce+n7<<5)))
	n9 = m.G0
	ed = n9 - 16
	m.G0 = ed
	H = ad - 948
	h3 = *(*int32)(unsafe.Add(a, uint32(H)+756))
	if h3 != 0 {
		goto bf
	}
	h6 = ed + 15
	m.StepsLeft = b - 1
	ob = Fn3324(m, ad, h6, 0)
	a = m.M
	b = m.StepsLeft
	if ob == 0 {
		goto z
	}
	h7 = h6
bg:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(h7))))
	if oc == 29 {
		goto z
	}
	od = *(*int32)(unsafe.Add(a, uint32(H)+756))
	h8 = 1
	*(*int32)(unsafe.Add(a, uint32(H)+756)) = od + h8
	oe = *(*int32)(unsafe.Add(a, uint32(H)+752))
	*(*int32)(unsafe.Add(a, uint32(H)+752)) = (oe - h8) & 3
z:
	m.G0 = ed + 16
	I = 0
	of = m.G0
	bH = of - 16
	m.G0 = bH
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = I
	m.StepsLeft = b - 1
	ee = Fn2660(m, l0, n8, I, I, 1)
	a = m.M
	b = m.StepsLeft
	if ee == I {
		ai = I
		goto f
	}
	og = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oh = *(*int32)(unsafe.Add(a, uint32(og)+8))
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+40))
	h9 = *(*int32)(unsafe.Add(a, uint32(ee)+16))
	oj = *(*int32)(unsafe.Add(a, uint32(h9)+60))
	ok = int32(*(*uint16)(unsafe.Add(a, uint32(h9)+68)))
	if ok&6144 != 0 {
		goto bh
	}
	ef = oj
bi:
	m.StepsLeft = b - 1
	ol = Fn1766(m, oi, ef)
	a = m.M
	b = m.StepsLeft
	switch ol {
	case 0:
		ai = I
		goto f
	case 1:
		goto bj
	default:
	}
	om = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	eg = Fn3183(m, om+240, ef)
	a = m.M
	b = m.StepsLeft
	if eg == 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eg
	m.StepsLeft = b - 1
	Fn2644(m, l0, 213, bH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, eg)
	a = m.M
	b = m.StepsLeft
	ai = I
f:
	m.G0 = bH + 16
	h = ai
	goto b
aX:
	ni = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nj = *(*int32)(unsafe.Add(a, uint32(ce+ni<<5)))
	u = 0
	nk = m.G0
	bt = nk - 16
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = u
	m.StepsLeft = b - 1
	dS = Fn2660(m, l0, nj, u, u, u)
	a = m.M
	b = m.StepsLeft
	if dS == u {
		ah = u
		goto g
	}
	nl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+8))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+40))
	hz = *(*int32)(unsafe.Add(a, uint32(dS)+16))
	no = *(*int32)(unsafe.Add(a, uint32(hz)+60))
	np = int32(*(*uint16)(unsafe.Add(a, uint32(hz)+68)))
	if np&6144 != 0 {
		goto bl
	}
	dT = no
bm:
	m.StepsLeft = b - 1
	nq = Fn1766(m, nn, dT)
	a = m.M
	b = m.StepsLeft
	switch nq {
	case 0:
		ah = u
		goto g
	case 1:
		goto bn
	default:
	}
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	dU = Fn3183(m, nr+240, dT)
	a = m.M
	b = m.StepsLeft
	if dU == 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dU
	m.StepsLeft = b - 1
	Fn2644(m, l0, 213, bt)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, dU)
	a = m.M
	b = m.StepsLeft
	ah = u
g:
	m.G0 = bt + 16
	h = ah
	goto b
aZ:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = as
	m.StepsLeft = b - 1
	dJ = Fn2653(m, l0, as, 1057, as, as)
	a = m.M
	b = m.StepsLeft
	if dJ == as {
		bs = c
		goto l
	}
	m.StepsLeft = b - 1
	mM = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if mM == 0 {
		bs = c
		goto l
	}
	hl = *(*int32)(unsafe.Add(a, uint32(dJ)+16))
	if hl != 0 {
		goto bp
	}
bq:
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rd = *(*int64)(unsafe.Add(a, uint32(l0+m4<<5+628)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	m5 = *(*int32)(unsafe.Add(a, uint32(bq)+32))
	if uint32(m5) <= 19 {
		goto br
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if br == 0 {
		goto A
	}
	dO = *(*int32)(unsafe.Add(a, uint32(br)+4))
	dP = (0-dO)&7 + dO
	dQ = dP + 20
	m7 = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if base.B2i32(uint32(m7) < uint32(dQ))|base.B2i32(uint32(dQ) < uint32(dO)) != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = dQ
	if dP != 0 {
		F = dP
		goto B
	}
A:
	m.StepsLeft = b - 1
	m8 = Fn2611(m, bq, 20)
	a = m.M
	b = m.StepsLeft
	dR = m8
bs:
	if dR != 0 {
		F = dR
		goto B
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	na = 1
	*(*uint8)(unsafe.Add(a, uint32(m9)+73)) = uint8(na)
	hy = 0
bt:
	h = hy
	goto b
aW:
	kv = m.G0
	f = kv - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = 0
	P = l0 + 628
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	q4 = *(*int64)(unsafe.Add(a, uint32(P+kw<<5)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	kx = *(*int32)(unsafe.Add(a, uint32(a1)+32))
	if uint32(kx) <= 31 {
		goto bu
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 == 0 {
		goto C
	}
	cK = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	cL = (0-cK)&7 + cK
	cM = cL + 32
	kz = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if base.B2i32(uint32(kz) < uint32(cM))|base.B2i32(uint32(cM) < uint32(cK)) != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = cM
	if cL != 0 {
		g = cL
		goto D
	}
C:
	m.StepsLeft = b - 1
	kA = Fn2611(m, a1, 32)
	a = m.M
	b = m.StepsLeft
	cN = kA
bv:
	if cN != 0 {
		g = cN
		goto D
	}
	kB = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	kC = 1
	*(*uint8)(unsafe.Add(a, uint32(kB)+73)) = uint8(kC)
	d = c
a:
	m.G0 = f + 16
	h = d
	goto b
a4:
	je = m.G0
	n = je - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = 0
	cg = l0 + 628
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iZ = *(*int64)(unsafe.Add(a, uint32(cg+jf<<5)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	jg = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	if uint32(jg) <= 31 {
		goto bw
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if aP == 0 {
		goto E
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ci = (0-ch)&7 + ch
	cj = ci + 32
	ji = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if base.B2i32(uint32(ji) < uint32(cj))|base.B2i32(uint32(cj) < uint32(ch)) != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = cj
	if ci != 0 {
		e = ci
		goto F
	}
E:
	m.StepsLeft = b - 1
	jj = Fn2611(m, aO, 32)
	a = m.M
	b = m.StepsLeft
	ck = jj
bx:
	if ck != 0 {
		e = ck
		goto F
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	jl = 1
	*(*uint8)(unsafe.Add(a, uint32(jk)+73)) = uint8(jl)
d:
	cJ = 0
G:
	m.G0 = n + 16
	h = cJ
	goto b
F:
	jm = 1089
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(jm)
	i0 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = i0
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = i0
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = iZ
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 16
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	jo = jn & 248
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(jo)
	cl = l0 + 948
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fd != 0 {
		goto by
	}
	fg = n + 14
	fh = 0
	m.StepsLeft = b - 1
	jq = Fn3324(m, cl, fg, fh)
	a = m.M
	b = m.StepsLeft
	if jq == fh {
		cJ = c
		goto G
	}
	fi = fg
bz:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if jr == 56 {
		goto bA
	}
	fI = l0 + 756
	kd = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = 1
	*(*int32)(unsafe.Add(a, uint32(fI))) = kd + fJ
	cE = l0 + 752
	ke = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = (ke - fJ) & 3
	kf = *(*int32)(unsafe.Add(a, uint32(cE)))
	i1 = *(*int64)(unsafe.Add(a, uint32(cg+kf<<5)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	kg = *(*int32)(unsafe.Add(a, uint32(aZ)+32))
	if uint32(kg) <= 15 {
		goto bB
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if a0 == 0 {
		goto H
	}
	cF = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	cG = (0-cF)&7 + cF
	cH = cG + 16
	ki = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if base.B2i32(uint32(ki) < uint32(cH))|base.B2i32(uint32(cH) < uint32(cF)) != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = cH
	if cG != 0 {
		O = cG
		goto I
	}
H:
	m.StepsLeft = b - 1
	kj = Fn2611(m, aZ, 16)
	a = m.M
	b = m.StepsLeft
	cI = kj
bC:
	if cI != 0 {
		O = cI
		goto I
	}
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	kl = 1
	*(*uint8)(unsafe.Add(a, uint32(kk)+73)) = uint8(kl)
	goto d
bw:
	m.StepsLeft = b - 1
	jh = Fn2612(m, aO, 32)
	a = m.M
	b = m.StepsLeft
	ck = jh
	goto bx
by:
	fe = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fd - fe
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ff = (jp + fe) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ff
	fi = l0 + ff<<5 + 624
	goto bz
bD:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 256, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto d
J:
	kq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = kq + 1
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fK != 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	ks = Fn3324(m, cl, n+15, 2)
	a = m.M
	b = m.StepsLeft
	if ks == 0 {
		goto d
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(n)+15)))
	fO = kt
bF:
	if fO&255 != 61 {
		goto bG
	}
	m.StepsLeft = b - 1
	ku = Fn2747(m, l0, j, e)
	a = m.M
	b = m.StepsLeft
	cJ = ku
	goto G
bA:
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fj != 0 {
		goto bH
	}
	fn = 0
	m.StepsLeft = b - 1
	jt = Fn3324(m, cl, n+13, fn)
	a = m.M
	b = m.StepsLeft
	if jt == fn {
		goto d
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	T = ju
bI:
	fo = 28
	aQ = 255
	fp = T & aQ
	if base.B2i32(uint32((T-fo)&aQ) < uint32(fo))|base.B2i32(uint32((T-73)&aQ) < 6)|(base.B2i32(fp == 17)|base.B2i32(uint32((T-56)&aQ) < 16)) != 0 {
		goto K
	}
	switch fp - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto K
	default:
	}
	if 2 < uint32((T-25)&255) {
		goto bJ
	}
K:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fr = l0 + fq<<5
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+624)))
	if uint32((fs-17)&255) <= 1 {
		goto bK
	}
	ft = (fs - 25) & 255
	if uint32(ft) <= 81 {
		goto bL
	}
	fu = 0
bM:
	aR = fu
bN:
	q1 = *(*int64)(unsafe.Add(a, uint32(cg+fq<<5)))
	if aR == 536870925 {
		goto bO
	}
bP:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	jy = *(*int32)(unsafe.Add(a, uint32(aS)+32))
	if uint32(jy) <= 23 {
		goto bQ
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if aT == 0 {
		goto L
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cn = (0-cm)&7 + cm
	co = cn + 24
	jA = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if base.B2i32(uint32(jA) < uint32(co))|base.B2i32(uint32(co) < uint32(cm)) != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = co
	if cn != 0 {
		B = cn
		goto M
	}
L:
	m.StepsLeft = b - 1
	jB = Fn2611(m, aS, 24)
	a = m.M
	b = m.StepsLeft
	cp = jB
bR:
	if cp != 0 {
		B = cp
		goto M
	}
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	jD = 1
	*(*uint8)(unsafe.Add(a, uint32(jC)+73)) = uint8(jD)
	goto d
bH:
	fk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fj - fk
	js = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fl = (js + fk) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fl
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fl<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(n)+13)) = uint8(fm)
	T = fm
	goto bI
N:
	jW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+40))
	m.StepsLeft = b - 1
	jZ = Fn1766(m, jY, cx)
	a = m.M
	b = m.StepsLeft
	switch jZ {
	case 0:
		goto d
	case 1:
		goto bS
	default:
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cz = Fn3183(m, j0+240, cx)
	a = m.M
	b = m.StepsLeft
	if cz == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cz
	m.StepsLeft = b - 1
	Fn11114(m, l0, 213, n, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cz)
	a = m.M
	b = m.StepsLeft
	goto d
M:
	jT = 1030
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(jT)
	fG = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+20)) = uint8(fG)
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = fG
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = q1
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	jV = jU & 248
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(jV)
	cx = aR
	cy = B
	goto N
bJ:
	if T&255 != 20 {
		goto bD
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fw = l0 + jE<<5
	cq = *(*int32)(unsafe.Add(a, uint32(fw+640)))
	if cq&-268435456 != 268435456 {
		goto n
	}
	cr = cq & 268435455
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+276))
	if uint32(fy) <= uint32(cr) {
		goto bU
	}
	jF = *(*int32)(unsafe.Add(a, uint32(fx)+272))
	aU = *(*int32)(unsafe.Add(a, uint32(jF+cr<<2)))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	if jG&1 == 0 {
		goto n
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if fz == 0 {
		goto n
	}
	fA = 12
	fB = aU + fz<<1 + fA
	al = aU + fA
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = al + 2
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	fD = jH & 64512
	if fD != 55296 {
		goto bW
	}
	if fB == fC {
		goto o
	}
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(al)+2)))
	if jI&64512 != 56320 {
		goto o
	}
	cs = al + 4
bX:
	if uint32(cs) < uint32(fB) {
		al = cs
		goto bV
	}
n:
	q2 = *(*int64)(unsafe.Add(a, uint32(fw+628)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	jJ = *(*int32)(unsafe.Add(a, uint32(aV)+32))
	if uint32(jJ) <= 23 {
		goto bY
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if aW == 0 {
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	cu = (0-ct)&7 + ct
	cv = cu + 24
	jL = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if base.B2i32(uint32(jL) < uint32(cv))|base.B2i32(uint32(cv) < uint32(ct)) != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = cv
	if cu != 0 {
		A = cu
		goto P
	}
O:
	m.StepsLeft = b - 1
	jM = Fn2611(m, aV, 24)
	a = m.M
	b = m.StepsLeft
	cw = jM
bZ:
	if cw != 0 {
		A = cw
		goto P
	}
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	jO = 1
	*(*uint8)(unsafe.Add(a, uint32(jN)+73)) = uint8(jO)
	am = 0
Q:
	if am == 0 {
		goto d
	}
	jS = *(*int32)(unsafe.Add(a, uint32(am)+16))
	cx = jS
	cy = am
	goto N
bK:
	jv = *(*int32)(unsafe.Add(a, uint32(fr+624)+16))
	aR = jv
	goto bN
bL:
	jw = *(*int32)(unsafe.Add(a, uint32(ft<<2)+uint32(_consts[1])))
	fu = jw
	goto bM
bO:
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jx = *(*int32)(unsafe.Add(a, uint32(fv)+168))
	*(*int32)(unsafe.Add(a, uint32(fv)+168)) = jx + 1
	goto bP
bQ:
	m.StepsLeft = b - 1
	jz = Fn2612(m, aS, 24)
	a = m.M
	b = m.StepsLeft
	cp = jz
	goto bR
o:
	fF = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 301, fF)
	a = m.M
	b = m.StepsLeft
	am = fF
	goto Q
bU:
	m.StepsLeft = b - 1
	Fn10874(m, cr, fy)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	if fD != 56320 {
		cs = fC
		goto bX
	}
	goto o
P:
	jP = 1036
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(jP)
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+20)) = uint8(fE)
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = fE
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = q2
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	jR = jQ & 248
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(jR)
	am = A
	goto Q
bY:
	m.StepsLeft = b - 1
	jK = Fn2612(m, aV, 24)
	a = m.M
	b = m.StepsLeft
	cw = jK
	goto bZ
bS:
	fH = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	j3 = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	if uint32(j3) <= 19 {
		goto b0
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if aY == 0 {
		goto R
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	cB = (0-cA)&7 + cA
	cC = cB + 20
	j5 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if base.B2i32(uint32(j5) < uint32(cC))|base.B2i32(uint32(cC) < uint32(cA)) != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = cC
	if cB != 0 {
		C = cB
		goto S
	}
R:
	m.StepsLeft = b - 1
	j6 = Fn2611(m, aX, 20)
	a = m.M
	b = m.StepsLeft
	cD = j6
b1:
	if cD != 0 {
		C = cD
		goto S
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	j8 = 1
	*(*uint8)(unsafe.Add(a, uint32(j7)+73)) = uint8(j8)
	goto d
bT:
	j1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j2 = 1
	*(*uint8)(unsafe.Add(a, uint32(j1)+73)) = uint8(j2)
	goto d
S:
	j9 = 1091
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(j9)
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = cy
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 0
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	kb = ka & 248
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(kb)
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = iZ&4294967295 | base.I64_extend_i32_u(fH)<<32
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fH
	kc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(kc))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C + 12
	goto J
b0:
	m.StepsLeft = b - 1
	j4 = Fn2612(m, aX, 20)
	a = m.M
	b = m.StepsLeft
	cD = j4
	goto b1
I:
	km = 1092
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(km)
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = i1
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	ko = kn & 248
	*(*uint8)(unsafe.Add(a, uint32(O)+2)) = uint8(ko)
	q3 = int64(uint64(i1) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(q3)
	kp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(kp))) = O
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = O + 12
	goto J
bB:
	m.StepsLeft = b - 1
	kh = Fn2612(m, aZ, 16)
	a = m.M
	b = m.StepsLeft
	cI = kh
	goto bC
bE:
	fL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fK - fL
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fM = (kr + fL) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fM
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fM<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(fN)
	fO = fN
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 223, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto d
D:
	kD = 1089
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(kD)
	i2 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = i2
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = i2
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = q4
	fP = g + 16
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = fP
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	kF = kE & 248
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(kF)
	Q = l0 + 624
	cO = l0 + 640
	an = l0 + 948
	fQ = l0 + 756
	cP = l0 + 752
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fR != 0 {
		goto b3
	}
	fV = 0
	m.StepsLeft = b - 1
	kH = Fn3324(m, an, f+13, fV)
	a = m.M
	b = m.StepsLeft
	if kH == fV {
		d = c
		goto a
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	ae = kI
b4:
	a3 = ae & 255
	if a3 == 14 {
		goto T
	}
	fW = 28
	cQ = 255
	if base.B2i32(uint32((ae-fW)&cQ) < uint32(fW))|base.B2i32(uint32((ae-73)&cQ) < 6)|(base.B2i32(a3 == 17)|base.B2i32(uint32((ae-56)&cQ) < 16)) != 0 {
		goto U
	}
	switch a3 - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto U
	default:
	}
	if 2 < uint32((ae-25)&255) {
		goto b5
	}
U:
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fX = kJ << 5
	fY = Q + fX
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	if uint32((fZ-17)&255) <= 1 {
		goto b6
	}
	f0 = (fZ - 25) & 255
	if uint32(f0) <= 81 {
		goto b7
	}
	f1 = 0
b8:
	cR = f1
b9:
	q5 = *(*int64)(unsafe.Add(a, uint32(fX+P)))
	if cR == 536870925 {
		goto ca
	}
cb:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	kN = *(*int32)(unsafe.Add(a, uint32(a4)+32))
	if uint32(kN) <= 23 {
		goto cc
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if a5 == 0 {
		goto V
	}
	cS = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	cT = (0-cS)&7 + cS
	cU = cT + 24
	kP = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if base.B2i32(uint32(kP) < uint32(cU))|base.B2i32(uint32(cU) < uint32(cS)) != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cU
	if cT != 0 {
		c4 = cT
		goto W
	}
V:
	m.StepsLeft = b - 1
	kQ = Fn2611(m, a4, 24)
	a = m.M
	b = m.StepsLeft
	cV = kQ
cd:
	if cV != 0 {
		c4 = cV
		goto W
	}
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	kS = 1
	*(*uint8)(unsafe.Add(a, uint32(kR)+73)) = uint8(kS)
	d = c
	goto a
bu:
	m.StepsLeft = b - 1
	ky = Fn2612(m, a1, 32)
	a = m.M
	b = m.StepsLeft
	cN = ky
	goto bv
p:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 301, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = c
	goto a
m:
	m.StepsLeft = b - 1
	Fn11114(m, l0, bo, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = c
	goto a
q:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 301, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = c
	goto a
T:
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if g9 != 0 {
		goto ce
	}
	hc = f + 15
	m.StepsLeft = b - 1
	mn = Fn3324(m, an, hc, 1)
	a = m.M
	b = m.StepsLeft
	if mn == 0 {
		d = c
		goto a
	}
	hd = hc
cf:
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(hd))))
	if mo == 61 {
		goto cg
	}
	he = l0 + 756
	mq = *(*int32)(unsafe.Add(a, uint32(he)))
	dD = 1
	*(*int32)(unsafe.Add(a, uint32(he))) = mq + dD
	hf = l0 + 752
	mr = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = (mr - dD) & 3
	m.StepsLeft = b - 1
	ms = Fn2654(m, l0, dD)
	a = m.M
	b = m.StepsLeft
	if ms == 0 {
		d = c
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(fP)))
	if hg == 0 {
		goto X
	}
	dE = hg
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(dE)+16))
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if mt != 1036 {
		goto ci
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	m.StepsLeft = b - 1
	Fn2623(m, l0, mx, 167, 0)
	a = m.M
	b = m.StepsLeft
	d = c
	goto a
cj:
	if g8 == 14 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 274, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = c
	goto a
b3:
	fS = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fR - fS
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fT = (kG + fS) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fT
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(Q+fT<<5))))
	*(*uint8)(unsafe.Add(a, uint32(f)+13)) = uint8(fU)
	ae = fU
	goto b4
Y:
	gc = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+20)) = uint8(gc)
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = gb
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = gc
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = i3
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	k7 = k6 & 248
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(k7)
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if gd != 0 {
		goto ck
	}
	gg = f + 14
	gh = 0
	m.StepsLeft = b - 1
	k9 = Fn3324(m, an, gg, gh)
	a = m.M
	b = m.StepsLeft
	if k9 == gh {
		d = c
		goto a
	}
	gi = gg
cl:
	la = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if la == 56 {
		goto cm
	}
	lB = *(*int32)(unsafe.Add(a, uint32(fQ)))
	gJ = 1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = lB + gJ
	lC = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = (lC - gJ) & 3
	gK = *(*int32)(unsafe.Add(a, uint32(cP)))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	if lD != 20 {
		goto cn
	}
	gR = gK << 5
	dq = *(*int32)(unsafe.Add(a, uint32(cO+gR)))
	if dq&-268435456 != 268435456 {
		goto r
	}
	dr = dq & 268435455
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+276))
	if uint32(gT) <= uint32(dr) {
		cb = gT
		cc = dr
		goto k
	}
	lO = *(*int32)(unsafe.Add(a, uint32(gS)+272))
	bg = *(*int32)(unsafe.Add(a, uint32(lO+dr<<2)))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+8)))
	if lP&1 == 0 {
		goto r
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if gU == 0 {
		goto r
	}
	gV = 12
	gW = bg + gU<<1 + gV
	aq = bg + gV
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = aq + 2
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	gY = lQ & 64512
	if gY != 55296 {
		goto cp
	}
	if gX == gW {
		goto q
	}
	lR = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+2)))
	if lR&64512 != 56320 {
		goto q
	}
	ds = aq + 4
cq:
	if uint32(ds) < uint32(gW) {
		aq = ds
		goto co
	}
r:
	ra = *(*int64)(unsafe.Add(a, uint32(gR+P)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	lS = *(*int32)(unsafe.Add(a, uint32(bh)+32))
	if uint32(lS) <= 23 {
		goto cr
	}
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if bi == 0 {
		goto Z
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	du = (0-dt)&7 + dt
	dv = du + 24
	lU = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if base.B2i32(uint32(lU) < uint32(dv))|base.B2i32(uint32(dv) < uint32(dt)) != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = dv
	if du != 0 {
		dx = du
		goto aa
	}
Z:
	m.StepsLeft = b - 1
	lV = Fn2611(m, bh, 24)
	a = m.M
	b = m.StepsLeft
	dw = lV
cs:
	if dw != 0 {
		dx = dw
		goto aa
	}
	lW = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	lX = 1
	*(*uint8)(unsafe.Add(a, uint32(lW)+73)) = uint8(lX)
	d = c
	goto a
W:
	k5 = 1030
	*(*uint16)(unsafe.Add(a, uint32(c4))) = uint16(k5)
	D = c4
	gb = cR
	i3 = q5
	goto Y
b5:
	if a3 == 20 {
		goto ct
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 255, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = c
	goto a
b6:
	kK = *(*int32)(unsafe.Add(a, uint32(fY)+16))
	cR = kK
	goto b9
b7:
	kL = *(*int32)(unsafe.Add(a, uint32(f0<<2)+uint32(_consts[1])))
	f1 = kL
	goto b8
ca:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kM = *(*int32)(unsafe.Add(a, uint32(f2)+168))
	*(*int32)(unsafe.Add(a, uint32(f2)+168)) = kM + 1
	goto cb
cc:
	m.StepsLeft = b - 1
	kO = Fn2612(m, a4, 24)
	a = m.M
	b = m.StepsLeft
	cV = kO
	goto cd
ct:
	kT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f3 = kT << 5
	cW = *(*int32)(unsafe.Add(a, uint32(cO+f3)))
	if cW&-268435456 != 268435456 {
		goto s
	}
	cX = cW & 268435455
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+276))
	if uint32(f5) <= uint32(cX) {
		cb = f5
		cc = cX
		goto k
	}
	kU = *(*int32)(unsafe.Add(a, uint32(f4)+272))
	a6 = *(*int32)(unsafe.Add(a, uint32(kU+cX<<2)))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	if kV&1 == 0 {
		goto s
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if f6 == 0 {
		goto s
	}
	f7 = 12
	f8 = a6 + f6<<1 + f7
	ao = a6 + f7
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = ao + 2
	kW = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	ga = kW & 64512
	if ga != 55296 {
		goto cv
	}
	if f9 == f8 {
		goto p
	}
	kX = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+2)))
	if kX&64512 != 56320 {
		goto p
	}
	cY = ao + 4
cw:
	if uint32(cY) < uint32(f8) {
		ao = cY
		goto cu
	}
s:
	q6 = *(*int64)(unsafe.Add(a, uint32(f3+P)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	kY = *(*int32)(unsafe.Add(a, uint32(a7)+32))
	if uint32(kY) <= 23 {
		goto cx
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if a8 == 0 {
		goto ab
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	c0 = (0-cZ)&7 + cZ
	c1 = c0 + 24
	k0 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if base.B2i32(uint32(k0) < uint32(c1))|base.B2i32(uint32(c1) < uint32(cZ)) != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = c1
	if c0 != 0 {
		c3 = c0
		goto ac
	}
ab:
	m.StepsLeft = b - 1
	k1 = Fn2611(m, a7, 24)
	a = m.M
	b = m.StepsLeft
	c2 = k1
cy:
	if c2 != 0 {
		c3 = c2
		goto ac
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	k3 = 1
	*(*uint8)(unsafe.Add(a, uint32(k2)+73)) = uint8(k3)
	d = c
	goto a
cv:
	if ga != 56320 {
		cY = f9
		goto cw
	}
	goto p
ac:
	k4 = 1036
	*(*uint16)(unsafe.Add(a, uint32(c3))) = uint16(k4)
	D = c3
	gb = cW
	i3 = q6
	goto Y
cx:
	m.StepsLeft = b - 1
	kZ = Fn2612(m, a7, 24)
	a = m.M
	b = m.StepsLeft
	c2 = kZ
	goto cy
ck:
	ge = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gd - ge
	k8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gf = (k8 + ge) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gf
	gi = Q + gf<<5
	goto cl
t:
	gZ = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+20)) = uint8(gZ)
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = gZ
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = e6
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	l1 = lZ & 248
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(l1)
	l2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	m.StepsLeft = b - 1
	g0 = Fn1766(m, l4, ar)
	a = m.M
	b = m.StepsLeft
	if g0 != 1 {
		goto cz
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	rb = int64(*(*uint32)(unsafe.Add(a, uint32(D)+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	l8 = *(*int32)(unsafe.Add(a, uint32(bj)+32))
	if uint32(l8) <= 23 {
		goto cA
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if bk == 0 {
		goto ad
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	dA = (0-dz)&7 + dz
	dB = dA + 24
	ma = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if base.B2i32(uint32(ma) < uint32(dB))|base.B2i32(uint32(dB) < uint32(dz)) != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = dB
	if dA != 0 {
		t = dA
		goto ae
	}
ad:
	m.StepsLeft = b - 1
	mb = Fn2611(m, bj, 24)
	a = m.M
	b = m.StepsLeft
	dC = mb
cB:
	if dC != 0 {
		t = dC
		goto ae
	}
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	md = 1
	*(*uint8)(unsafe.Add(a, uint32(mc)+73)) = uint8(md)
	d = c
	goto a
cm:
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if gj != 0 {
		goto cC
	}
	gn = 0
	m.StepsLeft = b - 1
	lc = Fn3324(m, an, f+12, gn)
	a = m.M
	b = m.StepsLeft
	if lc == gn {
		d = c
		goto a
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	af = ld
cD:
	gp = 28
	gq = 255
	if base.B2i32(uint32((af-gp)&gq) < uint32(gp))|base.B2i32(uint32((af-73)&gq) < 6) != 0 {
		goto u
	}
	gr = 255
	c5 = af & gr
	if base.B2i32(c5 == 17)|base.B2i32(uint32((af-56)&gr) < 16) != 0 {
		goto u
	}
	switch c5 - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto u
	default:
	}
	if 2 < uint32((af-25)&255) {
		goto cE
	}
u:
	le = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gs = le << 5
	gt = Q + gs
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	if uint32((gu-17)&255) <= 1 {
		goto cF
	}
	gv = (gu - 25) & 255
	if uint32(gv) <= 81 {
		goto cG
	}
	gw = 0
cH:
	c6 = gw
cI:
	q7 = *(*int64)(unsafe.Add(a, uint32(gs+P)))
	if c6 == 536870925 {
		goto cJ
	}
cK:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	li = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	if uint32(li) <= 23 {
		goto cL
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if ba == 0 {
		goto af
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	c8 = (0-c7)&7 + c7
	c9 = c8 + 24
	lk = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if base.B2i32(uint32(lk) < uint32(c9))|base.B2i32(uint32(c9) < uint32(c7)) != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = c9
	if c8 != 0 {
		dj = c8
		goto ag
	}
af:
	m.StepsLeft = b - 1
	ll = Fn2611(m, a9, 24)
	a = m.M
	b = m.StepsLeft
	da = ll
cM:
	if da != 0 {
		dj = da
		goto ag
	}
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ln = 1
	*(*uint8)(unsafe.Add(a, uint32(lm)+73)) = uint8(ln)
	d = c
	goto a
cC:
	gk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gj - gk
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gl = (lb + gk) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gl
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(Q+gl<<5))))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(gm)
	af = gm
	goto cD
ah:
	s = gH
	ar = gI
	e6 = i4
	goto t
ag:
	lA = 1030
	*(*uint16)(unsafe.Add(a, uint32(dj))) = uint16(lA)
	gH = dj
	gI = c6
	i4 = q7
	goto ah
cE:
	if c5 != 20 {
		goto cN
	}
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gy = lo << 5
	db = *(*int32)(unsafe.Add(a, uint32(cO+gy)))
	if db&-268435456 != 268435456 {
		goto v
	}
	dc = db & 268435455
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+276))
	if uint32(gA) <= uint32(dc) {
		cb = gA
		cc = dc
		goto k
	}
	lp = *(*int32)(unsafe.Add(a, uint32(gz)+272))
	bb = *(*int32)(unsafe.Add(a, uint32(lp+dc<<2)))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+8)))
	if lq&1 == 0 {
		goto v
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if gB == 0 {
		goto v
	}
	gC = 12
	gD = bb + gB<<1 + gC
	ap = bb + gC
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = ap + 2
	lr = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	gF = lr & 64512
	if gF != 55296 {
		goto cP
	}
	gG = 301
	if gD == gE {
		bo = gG
		goto m
	}
	ls = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+2)))
	if ls&64512 != 56320 {
		bo = gG
		goto m
	}
	dd = ap + 4
cQ:
	if uint32(dd) < uint32(gD) {
		ap = dd
		goto cO
	}
v:
	q8 = *(*int64)(unsafe.Add(a, uint32(P+gy)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	lt = *(*int32)(unsafe.Add(a, uint32(bc)+32))
	if uint32(lt) <= 23 {
		goto cR
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if bd == 0 {
		goto ai
	}
	de = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	df = (0-de)&7 + de
	dg = df + 24
	lv = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if base.B2i32(uint32(lv) < uint32(dg))|base.B2i32(uint32(dg) < uint32(de)) != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = dg
	if df != 0 {
		di = df
		goto aj
	}
ai:
	m.StepsLeft = b - 1
	lw = Fn2611(m, bc, 24)
	a = m.M
	b = m.StepsLeft
	dh = lw
cS:
	if dh != 0 {
		di = dh
		goto aj
	}
	lx = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ly = 1
	*(*uint8)(unsafe.Add(a, uint32(lx)+73)) = uint8(ly)
	d = c
	goto a
cF:
	lf = *(*int32)(unsafe.Add(a, uint32(gt)+16))
	c6 = lf
	goto cI
cG:
	lg = *(*int32)(unsafe.Add(a, uint32(gv<<2)+uint32(_consts[1])))
	gw = lg
	goto cH
cJ:
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lh = *(*int32)(unsafe.Add(a, uint32(gx)+168))
	*(*int32)(unsafe.Add(a, uint32(gx)+168)) = lh + 1
	goto cK
cL:
	m.StepsLeft = b - 1
	lj = Fn2612(m, a9, 24)
	a = m.M
	b = m.StepsLeft
	da = lj
	goto cM
cN:
	bo = 256
	goto m
cP:
	if gF != 56320 {
		dd = gE
		goto cQ
	}
	bo = 301
	goto m
aj:
	lz = 1036
	*(*uint16)(unsafe.Add(a, uint32(di))) = uint16(lz)
	gH = di
	gI = db
	i4 = q8
	goto ah
cR:
	m.StepsLeft = b - 1
	lu = Fn2612(m, bc, 24)
	a = m.M
	b = m.StepsLeft
	dh = lu
	goto cS
cn:
	gL = gK << 5
	gM = Q + gL
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	if uint32((gN-17)&255) <= 1 {
		goto cT
	}
	gO = (gN - 25) & 255
	if uint32(gO) <= 81 {
		goto cU
	}
	gP = 0
cV:
	dk = gP
cW:
	q9 = *(*int64)(unsafe.Add(a, uint32(gL+P)))
	if dk == 536870925 {
		goto cX
	}
cY:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	lH = *(*int32)(unsafe.Add(a, uint32(be)+32))
	if uint32(lH) <= 23 {
		goto cZ
	}
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if bf == 0 {
		goto ak
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	dm = (0-dl)&7 + dl
	dn = dm + 24
	lJ = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if base.B2i32(uint32(lJ) < uint32(dn))|base.B2i32(uint32(dn) < uint32(dl)) != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = dn
	if dm != 0 {
		dp = dm
		goto al
	}
ak:
	m.StepsLeft = b - 1
	lK = Fn2611(m, be, 24)
	a = m.M
	b = m.StepsLeft
	do = lK
c0:
	if do != 0 {
		dp = do
		goto al
	}
	lL = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	lM = 1
	*(*uint8)(unsafe.Add(a, uint32(lL)+73)) = uint8(lM)
	d = c
	goto a
cT:
	lE = *(*int32)(unsafe.Add(a, uint32(gM)+16))
	dk = lE
	goto cW
cU:
	lF = *(*int32)(unsafe.Add(a, uint32(gO<<2)+uint32(_consts[1])))
	gP = lF
	goto cV
cX:
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lG = *(*int32)(unsafe.Add(a, uint32(gQ)+168))
	*(*int32)(unsafe.Add(a, uint32(gQ)+168)) = lG + 1
	goto cY
al:
	lN = 1030
	*(*uint16)(unsafe.Add(a, uint32(dp))) = uint16(lN)
	s = dp
	ar = dk
	e6 = q9
	goto t
cZ:
	m.StepsLeft = b - 1
	lI = Fn2612(m, be, 24)
	a = m.M
	b = m.StepsLeft
	do = lI
	goto c0
cp:
	if gY != 56320 {
		ds = gX
		goto cq
	}
	goto q
aa:
	lY = 1036
	*(*uint16)(unsafe.Add(a, uint32(dx))) = uint16(lY)
	s = dx
	ar = dq
	e6 = ra
	goto t
cr:
	m.StepsLeft = b - 1
	lT = Fn2612(m, bh, 24)
	a = m.M
	b = m.StepsLeft
	dw = lT
	goto cs
cz:
	if g0 == 0 {
		d = c
		goto a
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	dy = Fn3183(m, l5+240, ar)
	a = m.M
	b = m.StepsLeft
	if dy != 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = dy
		m.StepsLeft = b - 1
		Fn11114(m, l0, 213, f, 1)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, dy)
		a = m.M
		b = m.StepsLeft
		d = c
		goto a
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+73)) = uint8(l7)
	d = c
	goto a
ae:
	me = 1090
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(me)
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	mg = mf & 248
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(mg)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = base.I64_extend_i32_u(g1)<<32 | rb
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g1
	mh = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(mh))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t + 12
	mi = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = mi + 1
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if g2 != 0 {
		goto c1
	}
	g6 = 0
	m.StepsLeft = b - 1
	mk = Fn3324(m, an, f+11, g6)
	a = m.M
	b = m.StepsLeft
	if mk == g6 {
		d = c
		goto a
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	g7 = ml
c2:
	g8 = g7 & 255
	if g8 == 3 {
		goto b2
	}
	goto cj
cA:
	m.StepsLeft = b - 1
	l9 = Fn2612(m, bj, 24)
	a = m.M
	b = m.StepsLeft
	dC = l9
	goto cB
c1:
	g3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = g2 - g3
	mj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	g4 = (mj + g3) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = g4
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+g4<<5))))
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(g5)
	g7 = g5
	goto c2
ce:
	ha = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = g9 - ha
	mm = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hb = (mm + ha) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = hb
	hd = Q + hb<<5
	goto cf
cg:
	m.StepsLeft = b - 1
	mp = Fn2747(m, l0, j, g)
	a = m.M
	b = m.StepsLeft
	d = mp
	goto a
X:
	my = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rc = *(*int64)(unsafe.Add(a, uint32(P+my<<5)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	mz = *(*int32)(unsafe.Add(a, uint32(bm)+32))
	if uint32(mz) <= 19 {
		goto c3
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if bn == 0 {
		goto am
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	dG = (0-dF)&7 + dF
	dH = dG + 20
	mB = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if base.B2i32(uint32(mB) < uint32(dH))|base.B2i32(uint32(dH) < uint32(dF)) != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = dH
	if dG != 0 {
		E = dG
		goto an
	}
am:
	m.StepsLeft = b - 1
	mC = Fn2611(m, bm, 20)
	a = m.M
	b = m.StepsLeft
	dI = mC
c4:
	if dI != 0 {
		E = dI
		goto an
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	mE = 1
	*(*uint8)(unsafe.Add(a, uint32(mD)+73)) = uint8(mE)
	d = c
	goto a
ci:
	mu = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	mv = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	hh = 0
	m.StepsLeft = b - 1
	mw = Fn2679(m, l0, mu, mv, hh, 126)
	a = m.M
	b = m.StepsLeft
	if mw == hh {
		d = c
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	if hi != 0 {
		dE = hi
		goto ch
	}
	goto X
an:
	mF = 1086
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(mF)
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = g
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = hj
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	mH = mG & 248
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(mH)
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = base.I64_extend_i32_u(j) | rc&-4294967296
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+8))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+40))
	m.StepsLeft = b - 1
	mL = Fn1762(m, mK, E)
	a = m.M
	b = m.StepsLeft
	if mL != 0 {
		goto c5
	}
	hk = hj
c6:
	d = hk
	goto a
c3:
	m.StepsLeft = b - 1
	mA = Fn2612(m, bm, 20)
	a = m.M
	b = m.StepsLeft
	dI = mA
	goto c4
c5:
	hk = E
	goto c6
l:
	hy = bs
	goto bt
bp:
	at = hl
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mN = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if mN == 1148 {
		goto c8
	}
	au = at
c9:
	dK = 0
	mP = m.G0
	bp = mP - 16
	m.G0 = bp
	mQ = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	switch mQ - 1023 {
	case 0:
		goto da
	default:
	case 7:
		goto db
	}
	hq = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if hq == 0 {
		goto h
	}
	aw = hq
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m0 = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	switch m0 - 1097 {
	case 0:
		hs = aw
		goto dd
	case 1:
		hr = 16
		goto de
	default:
	}
	hr = 20
de:
	dN = *(*int32)(unsafe.Add(a, uint32(aw+hr)))
	m1 = int32(*(*uint16)(unsafe.Add(a, uint32(dN))))
	if m1 != 1148 {
		ht = dN
		goto df
	}
	hs = dN
dd:
	m2 = *(*int32)(unsafe.Add(a, uint32(hs)+16))
	ht = m2
df:
	m.StepsLeft = b - 1
	m3 = Fn2748(m, l0, ht)
	a = m.M
	b = m.StepsLeft
	if m3 != 0 {
		goto dg
	}
	ag = 0
i:
	m.G0 = bp + 16
	if ag == 0 {
		bs = c
		goto l
	}
	hv = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if hv != 0 {
		at = hv
		goto c7
	}
	goto bq
c8:
	mO = *(*int32)(unsafe.Add(a, uint32(at)+16))
	au = mO
	goto c9
h:
	ag = 1
	goto i
da:
	hn = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if hn == 0 {
		goto h
	}
	av = hn
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if dM == 1024 {
		goto ao
	}
	if dM != 1148 {
		goto di
	}
dj:
	mY = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ho = mY
dk:
	m.StepsLeft = b - 1
	mZ = Fn2748(m, l0, ho)
	a = m.M
	b = m.StepsLeft
	if mZ != 0 {
		goto ao
	}
	ag = 0
	goto i
db:
	mR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+8))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+40))
	hm = *(*int32)(unsafe.Add(a, uint32(au)+16))
	m.StepsLeft = b - 1
	mU = Fn1766(m, mT, hm)
	a = m.M
	b = m.StepsLeft
	switch mU {
	case 0:
		ag = dK
		goto i
	case 1:
		goto h
	default:
	}
	mV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	dL = Fn3183(m, mV+240, hm)
	a = m.M
	b = m.StepsLeft
	if dL != 0 {
		*(*int32)(unsafe.Add(a, uint32(bp))) = dL
		m.StepsLeft = b - 1
		Fn2644(m, l0, 213, bp)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, dL)
		a = m.M
		b = m.StepsLeft
		ag = dK
		goto i
	}
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mX = 1
	*(*uint8)(unsafe.Add(a, uint32(mW)+73)) = uint8(mX)
	ag = dK
	goto i
ao:
	hp = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if hp != 0 {
		av = hp
		goto dh
	}
	goto h
di:
	if dM != 1097 {
		ho = av
		goto dk
	}
	goto dj
dg:
	hu = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if hu == 0 {
		goto h
	}
	aw = hu
	goto dc
B:
	nb = 1086
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(nb)
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = dJ
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = hw
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	nd = nc & 248
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(nd)
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = base.I64_extend_i32_u(j) | rd&-4294967296
	ne = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+8))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+40))
	m.StepsLeft = b - 1
	nh = Fn1762(m, ng, F)
	a = m.M
	b = m.StepsLeft
	if nh != 0 {
		goto dl
	}
	hx = hw
dm:
	bs = hx
	goto l
br:
	m.StepsLeft = b - 1
	m6 = Fn2612(m, bq, 20)
	a = m.M
	b = m.StepsLeft
	dR = m6
	goto bs
dl:
	hx = F
	goto dm
bn:
	nu = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	re = *(*int64)(unsafe.Add(a, uint32(l0+nu<<5+628)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	nv = *(*int32)(unsafe.Add(a, uint32(bu)+32))
	if uint32(nv) <= 19 {
		goto dn
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if bv == 0 {
		goto ap
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	dW = (0-dV)&7 + dV
	dX = dW + 20
	nx = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if base.B2i32(uint32(nx) < uint32(dX))|base.B2i32(uint32(dX) < uint32(dV)) != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = dX
	if dW != 0 {
		G = dW
		goto aq
	}
ap:
	m.StepsLeft = b - 1
	ny = Fn2611(m, bu, 20)
	a = m.M
	b = m.StepsLeft
	dY = ny
do:
	if dY != 0 {
		G = dY
		goto aq
	}
	nz = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	nA = 1
	*(*uint8)(unsafe.Add(a, uint32(nz)+73)) = uint8(nA)
	ah = u
	goto g
bl:
	dT = 0
	goto bm
bo:
	ns = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nt = 1
	*(*uint8)(unsafe.Add(a, uint32(ns)+73)) = uint8(nt)
	ah = u
	goto g
aq:
	nB = 1086
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(nB)
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = dS
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = hA
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	nD = nC & 248
	*(*uint8)(unsafe.Add(a, uint32(G)+2)) = uint8(nD)
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = base.I64_extend_i32_u(j) | re&-4294967296
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+8))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+40))
	m.StepsLeft = b - 1
	nH = Fn1762(m, nG, G)
	a = m.M
	b = m.StepsLeft
	if nH != 0 {
		goto dp
	}
	hB = hA
dq:
	ah = hB
	goto g
dn:
	m.StepsLeft = b - 1
	nw = Fn2612(m, bu, 20)
	a = m.M
	b = m.StepsLeft
	dY = nw
	goto do
dp:
	hB = G
	goto dq
y:
	ic = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 204, ic, 1)
	a = m.M
	b = m.StepsLeft
	h = ic
	goto b
x:
	hM = 0
	hN = z + 13
	ax = ad - 948
	hO = *(*int32)(unsafe.Add(a, uint32(ax)+756))
	if hO != 0 {
		goto dr
	}
	m.StepsLeft = b - 1
	nU = Fn3324(m, ad, hN, hM)
	a = m.M
	b = m.StepsLeft
	hQ = nU
ds:
	if hQ == 0 {
		h = hM
		goto b
	}
	nV = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = nV + hR
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (hS - hR) & 3
	k = l0 + 88
	U = *(*int32)(unsafe.Add(a, uint32(hC)+8))
	V = *(*int32)(unsafe.Add(a, uint32(k)+532))
	o = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(V) < uint32(o) {
		goto dt
	}
	m.StepsLeft = b - 1
	Fn10874(m, V, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
du:
	m.StepsLeft = b - 1
	Fn10874(m, bw, d1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	if uint32(d1) <= uint32(bw) {
		goto du
	}
	hH = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(hH+bw<<2)))
	if uint32(nM) <= uint32(hE) {
		goto dv
	}
	hI = 0
dw:
	hJ = hI
	hK = 1
	goto bc
dv:
	nN = *(*int32)(unsafe.Add(a, uint32(hH+hG<<2)))
	hI = base.B2i32(uint32(hE) < uint32(nN))
	goto dw
bd:
	hL = 0
	m.StepsLeft = b - 1
	Fn11114(m, ad, 134, hL, 1)
	a = m.M
	b = m.StepsLeft
	h = hL
	goto b
dr:
	d2 = 1
	*(*int32)(unsafe.Add(a, uint32(ax)+756)) = hO - d2
	nS = *(*int32)(unsafe.Add(a, uint32(ax)+752))
	hP = (nS + d2) & 3
	*(*int32)(unsafe.Add(a, uint32(ax)+752)) = hP
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(ax+hP<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(hN))) = uint8(nT)
	hQ = d2
	goto ds
ar:
	hX = dZ + hS<<5
	W = *(*int32)(unsafe.Add(a, uint32(hX)+4))
	X = *(*int32)(unsafe.Add(a, uint32(k)+532))
	p = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(X) < uint32(p) {
		goto dx
	}
	m.StepsLeft = b - 1
	Fn10874(m, X, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	m.StepsLeft = b - 1
	Fn10874(m, bA, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	m.StepsLeft = b - 1
	Fn10874(m, bx, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	m.StepsLeft = b - 1
	Fn10874(m, aA, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	m.StepsLeft = b - 1
	Fn10874(m, az, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(ay+V<<2)))
	if uint32(nW) <= uint32(U) {
		goto dC
	}
	by = 0
dD:
	hT = o - 2
	if uint32(hT) <= uint32(by) {
		goto dE
	}
	bz = by
	d3 = hT
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = 1
	hV = int32(uint32(d3-bz)>>(uint(hU)%32)) + bz
	bA = hV + hU
	if uint32(o) <= uint32(bA) {
		goto dy
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ay+bA<<2)))
	n0 = base.B2i32(uint32(U) < uint32(d4))
	if uint32(U) < uint32(d4) {
		goto dG
	}
	d5 = d3
dH:
	if uint32(U) < uint32(d4) {
		goto dI
	}
	bB = bA
dJ:
	if uint32(bB) < uint32(d5) {
		bz = bB
		d3 = d5
		goto dF
	}
	d6 = bB
dK:
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = d6
	d7 = d6
as:
	hW = d7
	goto ar
dC:
	az = V + 1
	if uint32(o) <= uint32(az) {
		goto dB
	}
	nX = *(*int32)(unsafe.Add(a, uint32(ay+az<<2)))
	if uint32(U) < uint32(nX) {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = az
	aA = V + 2
	if uint32(o) <= uint32(aA) {
		goto dA
	}
	nY = *(*int32)(unsafe.Add(a, uint32(ay+aA<<2)))
	if uint32(U) < uint32(nY) {
		d7 = az
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = aA
	bx = V + 3
	if uint32(o) <= uint32(bx) {
		goto dz
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(ay+bx<<2)))
	if uint32(U) < uint32(nZ) {
		d7 = aA
		goto as
	}
	by = bx
	goto dD
dL:
	hW = V
	goto ar
dE:
	d6 = by
	goto dK
dG:
	d5 = hV
	goto dH
dI:
	bB = bz
	goto dJ
at:
	if hW != h1 {
		goto y
	}
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(hX))))
	h2 = n6
	goto be
dM:
	m.StepsLeft = b - 1
	Fn10874(m, bF, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	m.StepsLeft = b - 1
	Fn10874(m, bC, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	m.StepsLeft = b - 1
	Fn10874(m, aD, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	m.StepsLeft = b - 1
	Fn10874(m, aC, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(aB+X<<2)))
	if uint32(n1) <= uint32(W) {
		goto dQ
	}
	bD = 0
dR:
	hY = p - 2
	if uint32(hY) <= uint32(bD) {
		goto dS
	}
	bE = bD
	d8 = hY
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = 1
	h0 = int32(uint32(d8-bE)>>(uint(hZ)%32)) + bE
	bF = h0 + hZ
	if uint32(p) <= uint32(bF) {
		goto dM
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aB+bF<<2)))
	n5 = base.B2i32(uint32(W) < uint32(d9))
	if uint32(W) < uint32(d9) {
		goto dU
	}
	ea = d8
dV:
	if uint32(W) < uint32(d9) {
		goto dW
	}
	bG = bF
dX:
	if uint32(bG) < uint32(ea) {
		bE = bG
		d8 = ea
		goto dT
	}
	eb = bG
dY:
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = eb
	ec = eb
au:
	h1 = ec
	goto at
dQ:
	aC = X + 1
	if uint32(p) <= uint32(aC) {
		goto dP
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(aB+aC<<2)))
	if uint32(W) < uint32(n2) {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = aC
	aD = X + 2
	if uint32(p) <= uint32(aD) {
		goto dO
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(aB+aD<<2)))
	if uint32(W) < uint32(n3) {
		ec = aC
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = aD
	bC = X + 3
	if uint32(p) <= uint32(bC) {
		goto dN
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(aB+bC<<2)))
	if uint32(W) < uint32(n4) {
		ec = aD
		goto au
	}
	bD = bC
	goto dR
dZ:
	h1 = X
	goto at
dS:
	eb = bD
	goto dY
dU:
	ea = h0
	goto dV
dW:
	bG = bE
	goto dX
bf:
	h4 = 1
	*(*int32)(unsafe.Add(a, uint32(H)+756)) = h3 - h4
	oa = *(*int32)(unsafe.Add(a, uint32(H)+752))
	h5 = (oa + h4) & 3
	*(*int32)(unsafe.Add(a, uint32(H)+752)) = h5
	h7 = H + h5<<5 + 624
	goto bg
bj:
	op = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rf = *(*int64)(unsafe.Add(a, uint32(l0+op<<5+628)))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	oq = *(*int32)(unsafe.Add(a, uint32(bI)+32))
	if uint32(oq) <= 19 {
		goto d0
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if bJ == 0 {
		goto av
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ei = (0-eh)&7 + eh
	ej = ei + 20
	os = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if base.B2i32(uint32(os) < uint32(ej))|base.B2i32(uint32(ej) < uint32(eh)) != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = ej
	if ei != 0 {
		J = ei
		goto aw
	}
av:
	m.StepsLeft = b - 1
	ot = Fn2611(m, bI, 20)
	a = m.M
	b = m.StepsLeft
	ek = ot
d1:
	if ek != 0 {
		J = ek
		goto aw
	}
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ov = 1
	*(*uint8)(unsafe.Add(a, uint32(ou)+73)) = uint8(ov)
	ai = I
	goto f
bh:
	ef = 0
	goto bi
bk:
	on = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oo = 1
	*(*uint8)(unsafe.Add(a, uint32(on)+73)) = uint8(oo)
	ai = I
	goto f
aw:
	ow = 1086
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(ow)
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ee
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ia
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	oy = ox & 248
	*(*uint8)(unsafe.Add(a, uint32(J)+2)) = uint8(oy)
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = base.I64_extend_i32_u(j) | rf&-4294967296
	oz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+8))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+40))
	m.StepsLeft = b - 1
	oC = Fn1762(m, oB, J)
	a = m.M
	b = m.StepsLeft
	if oC != 0 {
		goto d2
	}
	ib = ia
d3:
	ai = ib
	goto f
d0:
	m.StepsLeft = b - 1
	or = Fn2612(m, bI, 20)
	a = m.M
	b = m.StepsLeft
	ek = or
	goto d1
d2:
	ib = J
	goto d3
a9:
	oN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rg = *(*int64)(unsafe.Add(a, uint32(l0+oN<<5+628)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	oO = *(*int32)(unsafe.Add(a, uint32(bL)+32))
	if uint32(oO) <= 19 {
		goto d4
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if bM == 0 {
		goto ax
	}
	en = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	eo = (0-en)&7 + en
	ep = eo + 20
	oQ = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if base.B2i32(uint32(oQ) < uint32(ep))|base.B2i32(uint32(ep) < uint32(en)) != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = ep
	if eo != 0 {
		K = eo
		goto ay
	}
ax:
	m.StepsLeft = b - 1
	oR = Fn2611(m, bL, 20)
	a = m.M
	b = m.StepsLeft
	eq = oR
d5:
	if eq != 0 {
		K = eq
		goto ay
	}
	oS = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	oT = 1
	*(*uint8)(unsafe.Add(a, uint32(oS)+73)) = uint8(oT)
	aj = c
	goto e
ba:
	oL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oM = 1
	*(*uint8)(unsafe.Add(a, uint32(oL)+73)) = uint8(oM)
	aj = c
	goto e
ay:
	oU = 1086
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(oU)
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = el
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ie
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	oW = oV & 248
	*(*uint8)(unsafe.Add(a, uint32(K)+2)) = uint8(oW)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = base.I64_extend_i32_u(j) | rg&-4294967296
	oX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+8))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+40))
	m.StepsLeft = b - 1
	o0 = Fn1762(m, oZ, K)
	a = m.M
	b = m.StepsLeft
	if o0 != 0 {
		goto d6
	}
	ig = ie
d7:
	aj = ig
	goto e
d4:
	m.StepsLeft = b - 1
	oP = Fn2612(m, bL, 20)
	a = m.M
	b = m.StepsLeft
	eq = oP
	goto d5
d6:
	ig = K
	goto d7
a5:
	ii = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ih - ii
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ij = (o4 + ii) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ij
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ij<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(L)+14)) = uint8(o5)
	goto a6
a7:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(L)+14)))
	switch pe - 29 {
	case 0:
		goto d8
	default:
	case 24:
		goto d9
	case 28:
		goto ea
	}
eb:
	qq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	iR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = qq + iR
	qr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (qr - iR) & 3
	qs = m.G0
	aM = qs - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = 0
	eX = l0 + 628
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rk = *(*int64)(unsafe.Add(a, uint32(eX+qt<<5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	qu = *(*int32)(unsafe.Add(a, uint32(b7)+32))
	if uint32(qu) <= 23 {
		goto ec
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if b8 == 0 {
		goto az
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	eZ = (0-eY)&7 + eY
	e0 = eZ + 24
	qw = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	if base.B2i32(uint32(qw) < uint32(e0))|base.B2i32(uint32(e0) < uint32(eY)) != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = e0
	if eZ != 0 {
		S = eZ
		goto aA
	}
az:
	m.StepsLeft = b - 1
	qx = Fn2611(m, b7, 24)
	a = m.M
	b = m.StepsLeft
	e1 = qx
ed:
	if e1 != 0 {
		S = e1
		goto aA
	}
	qy = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	qz = 1
	*(*uint8)(unsafe.Add(a, uint32(qy)+73)) = uint8(qz)
	ak = 0
j:
	m.G0 = aM + 16
	i = ak
	goto c
a8:
	pc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pd = 1
	*(*uint8)(unsafe.Add(a, uint32(pc)+73)) = uint8(pd)
	i = c
	goto c
ee:
	iX = 0
	m.StepsLeft = b - 1
	Fn11114(m, aF, 134, iX, 1)
	a = m.M
	b = m.StepsLeft
	i = iX
	goto c
d9:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = b4
	m.StepsLeft = b - 1
	iP = Fn2673(m, l0, b4, b4, 1)
	a = m.M
	b = m.StepsLeft
	if iP == b4 {
		i = c
		goto c
	}
	qc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rj = *(*int64)(unsafe.Add(a, uint32(l0+qc<<5+628)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	qd = *(*int32)(unsafe.Add(a, uint32(b5)+32))
	if uint32(qd) <= 23 {
		goto ef
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if b6 == 0 {
		goto aB
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	eT = (0-eS)&7 + eS
	eU = eT + 24
	qf = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if base.B2i32(uint32(qf) < uint32(eU))|base.B2i32(uint32(eU) < uint32(eS)) != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = eU
	if eT != 0 {
		x = eT
		goto aC
	}
aB:
	m.StepsLeft = b - 1
	qg = Fn2611(m, b5, 24)
	a = m.M
	b = m.StepsLeft
	eV = qg
eg:
	if eV != 0 {
		x = eV
		goto aC
	}
	qh = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	qi = 1
	*(*uint8)(unsafe.Add(a, uint32(qh)+73)) = uint8(qi)
	i = c
	goto c
ea:
	bQ = l0 + 624
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	in = bQ + ex<<5
	io = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if io != 0 {
		goto eh
	}
	eA = 0
	m.StepsLeft = b - 1
	pB = Fn3324(m, aF, L+15, eA)
	a = m.M
	b = m.StepsLeft
	if pB == eA {
		i = eA
		goto c
	}
	pC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	pD = *(*int32)(unsafe.Add(a, uint32(in)+8))
	pE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	R = pD
	is = pC + 1
	eB = pE
ei:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = is
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (eB - 1) & 3
	l = l0 + 88
	Y = *(*int32)(unsafe.Add(a, uint32(l)+532))
	q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(Y) < uint32(q) {
		goto ej
	}
	m.StepsLeft = b - 1
	Fn10874(m, Y, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = bN
	ik = l0 + 628
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	pg = *(*int32)(unsafe.Add(a, uint32(ik+pf<<5)))
	m.StepsLeft = b - 1
	il = Fn2660(m, l0, pg, bN, 1, bN)
	a = m.M
	b = m.StepsLeft
	if il == bN {
		i = c
		goto c
	}
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rh = *(*int64)(unsafe.Add(a, uint32(ik+ph<<5)))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	pi = *(*int32)(unsafe.Add(a, uint32(bO)+32))
	if uint32(pi) <= 23 {
		goto ek
	}
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if bP == 0 {
		goto aD
	}
	es = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	et = (0-es)&7 + es
	eu = et + 24
	pk = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if base.B2i32(uint32(pk) < uint32(eu))|base.B2i32(uint32(eu) < uint32(es)) != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = eu
	if et != 0 {
		v = et
		goto aE
	}
aD:
	m.StepsLeft = b - 1
	pl = Fn2611(m, bO, 24)
	a = m.M
	b = m.StepsLeft
	ev = pl
el:
	if ev != 0 {
		v = ev
		goto aE
	}
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	pn = 1
	*(*uint8)(unsafe.Add(a, uint32(pm)+73)) = uint8(pn)
	i = c
	goto c
aE:
	po = 1088
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(po)
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = ew
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = il
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ew
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	pq = pp & 248
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(pq)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = base.I64_extend_i32_u(j) | rh&-4294967296
	pr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+8))
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+40))
	m.StepsLeft = b - 1
	pu = Fn1762(m, pt, v)
	a = m.M
	b = m.StepsLeft
	if pu != 0 {
		goto em
	}
	im = ew
en:
	i = im
	goto c
ek:
	m.StepsLeft = b - 1
	pj = Fn2612(m, bO, 24)
	a = m.M
	b = m.StepsLeft
	ev = pj
	goto el
em:
	im = v
	goto en
aF:
	goto eb
aG:
	if iC&255 != 29 {
		goto aF
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	pR = *(*int32)(unsafe.Add(a, uint32(l0+pQ<<5+628)))
	pS = m.G0
	eM = pS - 16
	m.G0 = eM
	N = aF - 948
	iD = *(*int32)(unsafe.Add(a, uint32(N)+756))
	if iD != 0 {
		goto eo
	}
	iG = eM + 15
	m.StepsLeft = b - 1
	pU = Fn3324(m, aF, iG, 0)
	a = m.M
	b = m.StepsLeft
	if pU == 0 {
		goto aH
	}
	iH = iG
ep:
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	if pV == 29 {
		goto aH
	}
	pW = *(*int32)(unsafe.Add(a, uint32(N)+756))
	iI = 1
	*(*int32)(unsafe.Add(a, uint32(N)+756)) = pW + iI
	pX = *(*int32)(unsafe.Add(a, uint32(N)+752))
	*(*int32)(unsafe.Add(a, uint32(N)+752)) = (pX - iI) & 3
aH:
	m.G0 = eM + 16
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = iJ
	iK = 1
	m.StepsLeft = b - 1
	iL = Fn2660(m, l0, pR, iJ, iK, iK)
	a = m.M
	b = m.StepsLeft
	if iL != 0 {
		goto eq
	}
	iN = 0
er:
	iO = iN
es:
	i = iO
	goto c
eh:
	pv = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	pw = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	bR = pv - pw
	ip = bR + 1
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(ey) <= uint32(ip) {
		goto ee
	}
	if uint32(ey) <= uint32(bR) {
		cb = ey
		cc = bR
		goto k
	}
	ez = *(*int32)(unsafe.Add(a, uint32(in)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	px = *(*int32)(unsafe.Add(a, uint32(iq+bR<<2)))
	if uint32(ez) < uint32(px) {
		goto et
	}
	py = *(*int32)(unsafe.Add(a, uint32(iq+ip<<2)))
	if !(uint32(py) <= uint32(ez)) {
		pz = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+(ex+1)&3<<5))))
		iC = pz
		goto aG
	}
et:
	ir = (ex + 1) & 3
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+ir<<5))))
	*(*uint8)(unsafe.Add(a, uint32(L)+15)) = uint8(pA)
	R = ez
	is = io
	eB = ir
	goto ei
aI:
	ix = bQ + eB<<5
	Z = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+532))
	r = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(aa) < uint32(r) {
		goto eu
	}
	m.StepsLeft = b - 1
	Fn10874(m, aa, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	m.StepsLeft = b - 1
	Fn10874(m, bV, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	m.StepsLeft = b - 1
	Fn10874(m, bS, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	m.StepsLeft = b - 1
	Fn10874(m, aI, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	m.StepsLeft = b - 1
	Fn10874(m, aH, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	aG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	pF = *(*int32)(unsafe.Add(a, uint32(aG+Y<<2)))
	if uint32(pF) <= uint32(R) {
		goto ez
	}
	bT = 0
eA:
	it = q - 2
	if uint32(it) <= uint32(bT) {
		goto eB
	}
	bU = bT
	eC = it
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = 1
	iv = int32(uint32(eC-bU)>>(uint(iu)%32)) + bU
	bV = iv + iu
	if uint32(q) <= uint32(bV) {
		goto ev
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aG+bV<<2)))
	pJ = base.B2i32(uint32(R) < uint32(eD))
	if uint32(R) < uint32(eD) {
		goto eD
	}
	eE = eC
eE:
	if uint32(R) < uint32(eD) {
		goto eF
	}
	bW = bV
eG:
	if uint32(bW) < uint32(eE) {
		bU = bW
		eC = eE
		goto eC
	}
	eF = bW
eH:
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = eF
	eG = eF
aJ:
	iw = eG
	goto aI
ez:
	aH = Y + 1
	if uint32(q) <= uint32(aH) {
		goto ey
	}
	pG = *(*int32)(unsafe.Add(a, uint32(aG+aH<<2)))
	if uint32(R) < uint32(pG) {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = aH
	aI = Y + 2
	if uint32(q) <= uint32(aI) {
		goto ex
	}
	pH = *(*int32)(unsafe.Add(a, uint32(aG+aI<<2)))
	if uint32(R) < uint32(pH) {
		eG = aH
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = aI
	bS = Y + 3
	if uint32(q) <= uint32(bS) {
		goto ew
	}
	pI = *(*int32)(unsafe.Add(a, uint32(aG+bS<<2)))
	if uint32(R) < uint32(pI) {
		eG = aI
		goto aJ
	}
	bT = bS
	goto eA
eI:
	iw = Y
	goto aI
eB:
	eF = bT
	goto eH
eD:
	eE = iv
	goto eE
eF:
	bW = bU
	goto eG
aK:
	if iw != iB {
		goto aF
	}
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(ix))))
	iC = pP
	goto aG
eJ:
	m.StepsLeft = b - 1
	Fn10874(m, b0, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	m.StepsLeft = b - 1
	Fn10874(m, bX, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eL:
	m.StepsLeft = b - 1
	Fn10874(m, aL, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	m.StepsLeft = b - 1
	Fn10874(m, aK, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	pK = *(*int32)(unsafe.Add(a, uint32(aJ+aa<<2)))
	if uint32(pK) <= uint32(Z) {
		goto eN
	}
	bY = 0
eO:
	iy = r - 2
	if uint32(iy) <= uint32(bY) {
		goto eP
	}
	bZ = bY
	eH = iy
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = 1
	iA = int32(uint32(eH-bZ)>>(uint(iz)%32)) + bZ
	b0 = iA + iz
	if uint32(r) <= uint32(b0) {
		goto eJ
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aJ+b0<<2)))
	pO = base.B2i32(uint32(Z) < uint32(eI))
	if uint32(Z) < uint32(eI) {
		goto eR
	}
	eJ = eH
eS:
	if uint32(Z) < uint32(eI) {
		goto eT
	}
	b1 = b0
eU:
	if uint32(b1) < uint32(eJ) {
		bZ = b1
		eH = eJ
		goto eQ
	}
	eK = b1
eV:
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = eK
	eL = eK
aL:
	iB = eL
	goto aK
eN:
	aK = aa + 1
	if uint32(r) <= uint32(aK) {
		goto eM
	}
	pL = *(*int32)(unsafe.Add(a, uint32(aJ+aK<<2)))
	if uint32(Z) < uint32(pL) {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = aK
	aL = aa + 2
	if uint32(r) <= uint32(aL) {
		goto eL
	}
	pM = *(*int32)(unsafe.Add(a, uint32(aJ+aL<<2)))
	if uint32(Z) < uint32(pM) {
		eL = aK
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = aL
	bX = aa + 3
	if uint32(r) <= uint32(bX) {
		goto eK
	}
	pN = *(*int32)(unsafe.Add(a, uint32(aJ+bX<<2)))
	if uint32(Z) < uint32(pN) {
		eL = aL
		goto aL
	}
	bY = bX
	goto eO
eW:
	iB = aa
	goto aK
eP:
	eK = bY
	goto eV
eR:
	eJ = iA
	goto eS
eT:
	b1 = bZ
	goto eU
eo:
	iE = 1
	*(*int32)(unsafe.Add(a, uint32(N)+756)) = iD - iE
	pT = *(*int32)(unsafe.Add(a, uint32(N)+752))
	iF = (pT + iE) & 3
	*(*int32)(unsafe.Add(a, uint32(N)+752)) = iF
	iH = N + iF<<5 + 624
	goto ep
eq:
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ri = *(*int64)(unsafe.Add(a, uint32(l0+pY<<5+628)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	pZ = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	if uint32(pZ) <= 23 {
		goto eX
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if b3 == 0 {
		goto aM
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	eO = (0-eN)&7 + eN
	eP = eO + 24
	p1 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if base.B2i32(uint32(p1) < uint32(eP))|base.B2i32(uint32(eP) < uint32(eN)) != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = eP
	if eO != 0 {
		w = eO
		goto aN
	}
aM:
	m.StepsLeft = b - 1
	p2 = Fn2611(m, b2, 24)
	a = m.M
	b = m.StepsLeft
	eQ = p2
eY:
	if eQ != 0 {
		w = eQ
		goto aN
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	p4 = 1
	*(*uint8)(unsafe.Add(a, uint32(p3)+73)) = uint8(p4)
	iO = 0
	goto es
aN:
	p5 = 1088
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(p5)
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = eR
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = iL
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = eR
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	p7 = p6 & 248
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(p7)
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = base.I64_extend_i32_u(j) | ri&-4294967296
	p8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+8))
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+40))
	m.StepsLeft = b - 1
	qb = Fn1762(m, qa, w)
	a = m.M
	b = m.StepsLeft
	if qb != 0 {
		goto eZ
	}
	iM = eR
e0:
	iN = iM
	goto er
eX:
	m.StepsLeft = b - 1
	p0 = Fn2612(m, b2, 24)
	a = m.M
	b = m.StepsLeft
	eQ = p0
	goto eY
eZ:
	iM = w
	goto e0
aC:
	qj = 1088
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(qj)
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = eW
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = iP
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = eW
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	ql = qk & 248
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(ql)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = base.I64_extend_i32_u(j) | rj&-4294967296
	qm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+8))
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+40))
	m.StepsLeft = b - 1
	qp = Fn1762(m, qo, x)
	a = m.M
	b = m.StepsLeft
	if qp != 0 {
		goto e1
	}
	iQ = eW
e2:
	i = iQ
	goto c
ef:
	m.StepsLeft = b - 1
	qe = Fn2612(m, b5, 24)
	a = m.M
	b = m.StepsLeft
	eV = qe
	goto eg
e1:
	iQ = x
	goto e2
aA:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+20)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(S)+12)) = 2305843348516110336
	qA = 1030
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(qA)
	*(*int64)(unsafe.Add(a, uint32(S)+4)) = rk
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	qC = qB & 248
	*(*uint8)(unsafe.Add(a, uint32(S)+2)) = uint8(qC)
	qD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iS = 5
	i5 = *(*int64)(unsafe.Add(a, uint32(eX+qD<<(uint(iS)%32))))
	*(*int64)(unsafe.Add(a, uint32(aM))) = i5
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = i5
	m.StepsLeft = b - 1
	qE = Fn2682(m, l0, 536870991, iS, aM, ab)
	a = m.M
	b = m.StepsLeft
	if qE == ab {
		ak = ab
		goto j
	}
	aN = 0
	m.StepsLeft = b - 1
	ac = Fn2650(m, l0, aN, aN, 1, aN, aN)
	a = m.M
	b = m.StepsLeft
	if ac == aN {
		ak = ab
		goto j
	}
	m.StepsLeft = b - 1
	qF = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if qF == 0 {
		ak = ab
		goto j
	}
	qG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rl = int64(*(*uint32)(unsafe.Add(a, uint32(eX+qG<<5)+4)))
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if iT != 1099 {
		goto e3
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if qJ != 0 {
		goto w
	}
aO:
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	qL = qK | 2
	*(*uint8)(unsafe.Add(a, uint32(ac)+2)) = uint8(qL)
w:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	qM = *(*int32)(unsafe.Add(a, uint32(b9)+32))
	if uint32(qM) <= 23 {
		goto e4
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if ca == 0 {
		goto aP
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	e3 = (0-e2)&7 + e2
	e4 = e3 + 24
	qO = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if base.B2i32(uint32(qO) < uint32(e4))|base.B2i32(uint32(e4) < uint32(e2)) != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = e4
	if e3 != 0 {
		y = e3
		goto aQ
	}
aP:
	m.StepsLeft = b - 1
	qP = Fn2611(m, b9, 24)
	a = m.M
	b = m.StepsLeft
	e5 = qP
e5:
	if e5 != 0 {
		y = e5
		goto aQ
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	qR = 1
	*(*uint8)(unsafe.Add(a, uint32(qQ)+73)) = uint8(qR)
	ak = ab
	goto j
ec:
	m.StepsLeft = b - 1
	qv = Fn2612(m, b7, 24)
	a = m.M
	b = m.StepsLeft
	e1 = qv
	goto ed
e3:
	if iT != 1047 {
		goto w
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(iU)+69)))
	if qH&24 != 0 {
		goto aO
	}
	qI = *(*int32)(unsafe.Add(a, uint32(iU)+60))
	if qI == 0 {
		goto aO
	}
	goto w
aQ:
	qS = 1088
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(qS)
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ac
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = iV
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	qU = qT & 248
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(qU)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = base.I64_extend_i32_u(j) | rl<<32
	qV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+8))
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+40))
	m.StepsLeft = b - 1
	qY = Fn1762(m, qX, y)
	a = m.M
	b = m.StepsLeft
	if qY != 0 {
		goto e6
	}
	iW = iV
e7:
	ak = iW
	goto j
e4:
	m.StepsLeft = b - 1
	qN = Fn2612(m, b9, 24)
	a = m.M
	b = m.StepsLeft
	e5 = qN
	goto e5
e6:
	iW = y
	goto e7
}
func Fn3324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var eC, lc, l, f, o, eD, eE, eF, eG, A, i, k, X, bX, ld, le int32
	var ag, eH, aD, eI, eJ, aE, lf, eK, bg, bY, bZ, b0, eL, eM, eN, eO int32
	var b1, eP, eQ, b2, eR, eS, b3, bh, b4, lg, eT, b5, lh, li, lj, eU int32
	var b6, b7, lk, ll, lm, ln, s, eV, lo, eW, lp, eX, lq, lr, w, ls int32
	var eY, lt, lu, bi, lv, lw, eZ, lx, ly, b8, lz, lA, lB, e0, lC, lD int32
	var e1, lE, lF, lG, lH, j, aF, lI, lJ, lK, lL, e2, lM, e3, e4, lN int32
	var lO, lP, lQ, lR, e5, lS, lT, lU, lV, lW, b9, lX, lY, lZ, e6, l3 int32
	var q, r, bj, l4, l5, ca, l6, l7, l8, l9, cb, ma, bk, F, e7, e8 int32
	var mb, e9, mc, cc, cd, ce, cf, md, fa, me, b, x, fb, bl, cg, G int32
	var ch, fc, fd, fe, ff, fg, fh, fi, ci, fj, cj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, aG, O, ck, fs, Y, aH, ft, fu, fv, cl, fw, P, cm int32
	var fx, cn, fy, fz, fA, fB, fC, co, mf, cp, mg, mh, mi, mj, fD, fE int32
	var fF, ah, fG, cq, bm, cr, cs, fH, fI, fJ, fK, ct, fL, fM, fN, cu int32
	var fO, fP, fQ, bn, d, aI, cv, cw, y, fR, bo, cx, H, cy, fS, fT int32
	var fU, fV, fW, fX, fY, cz, fZ, cA, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var aJ, Q, cB, f8, Z, aK, f9, ga, gb, cC, gc, R, cD, gd, cE, ge int32
	var gf, gg, gh, gi, cF, mk, gj, gk, ml, mm, gl, mn, mo, cG, cH, gm int32
	var ai, mp, mq, mr, ms, aj, gn, mt, cI, gp, mu, bp, gq, mv, gr, cJ int32
	var mw, c, z, gs, bq, cK, I, cL, gt, gu, gv, gw, gx, gy, gz, cM int32
	var gA, cN, gB, gC, gD, gE, gF, gG, gH, gI, aL, S, cO, gJ, aa, aM int32
	var gK, gL, gM, cP, gN, T, cQ, gO, cR, gP, gQ, gR, gS, gT, cS, mx int32
	var cT, my, mz, mA, mB, gU, gV, gW, mC, mD, ak, gX, gY, cU, gZ, mE int32
	var cV, g0, mF, al, g1, g2, cW, g3, mG, U, cX, mH, g4, cY, mI, mJ int32
	var mK, cZ, g5, mL, aN, g6, mM, c0, g7, mN, mO, mP, mQ, c1, mR, c2 int32
	var mS, c3, c4, g8, g9, ha, am, hb, aO, hc, hd, aP, mT, he, br, c5 int32
	var c6, c7, hf, hg, hh, hi, c8, hj, hk, c9, hl, hm, da, bs, db, mU int32
	var hn, mV, mW, ho, mX, dc, dd, mY, mZ, m0, hp, de, m1, m2, m3, m4 int32
	var df, dg, hq, hr, hs, an, ht, aQ, hu, hv, aR, m5, hw, bt, dh, di int32
	var dj, hx, hy, hz, hA, dk, hB, hC, dl, hD, hE, dm, bu, dn, m6, hF int32
	var m7, m8, hG, m9, do, dp, hH, dq, hI, na, hJ, dr, nb, nc, hK, ds int32
	var hL, nd, ne, nf, ng, hM, hN, dt, hO, hP, hQ, ao, hR, aS, hS, hT int32
	var aT, nh, hU, bv, du, dv, dw, hV, hW, hX, hY, dx, hZ, h0, dy, h1 int32
	var h2, dz, bw, dA, ni, h3, nj, nk, h4, nl, dB, dC, h5, dD, h6, J int32
	var nm, v, h7, h8, p, aU, aV, dE, aW, h9, ia, nn, K, t, no, aX int32
	var np, ib, ic, id, nq, ie, ig, ih, nr, ns, nt, ii, bx, nu, nv, nw int32
	var dF, nx, ny, nz, ij, nA, ik, nB, nC, ap, il, nD, nE, im, nF, aY int32
	var by, bz, in, dG, nG, aq, io, ip, dH, nH, iq, nI, dI, ir, nJ, is int32
	var dJ, nK, it, iu, iv, iw, dK, nL, ix, nM, iy, iz, iA, ab, nN, iB int32
	var nO, iC, nP, nQ, bA, nR, bB, nS, iD, nT, nU, nV, iE, iF, iG, nW int32
	var L, u, nX, aZ, nY, iH, iI, iJ, nZ, iK, iL, iM, n0, n1, n2, iN int32
	var bC, n3, n4, n5, dL, n6, n7, n8, iO, n9, iP, oa, ob, ar, iQ, oc int32
	var od, iR, iS, as, at, V, dM, bD, D, W, bE, iT, iU, oe, of, iV int32
	var og, iW, iX, oh, oi, iY, iZ, dN, oj, i0, i1, i2, a0, ok, i3, ol int32
	var i4, dO, i5, om, on, oo, i6, op, oq, dP, i7, i8, or, os, dQ, dR int32
	var i9, ot, a1, bF, bG, ja, dS, ou, au, jb, jc, dT, ov, jd, ow, dU int32
	var je, ox, jf, dV, oy, jg, jh, ji, jj, dW, oz, jk, oA, jl, jm, jn int32
	var ac, oB, jo, oC, jp, oD, dX, jq, jr, bH, oE, js, oF, oG, oH, jt int32
	var oI, oJ, E, dY, oK, bI, ju, dZ, a2, oL, bJ, jv, oM, oN, oO, oP int32
	var d0, oQ, oR, oS, oT, oU, jw, oV, oW, oX, oY, oZ, o0, o1, o2, jx int32
	var jy, o3, jz, o4, jA, o5, o6, jB, jC, d1, o7, o8, o9, pa, pb, a3 int32
	var pc, pd, pe, jD, jE, jF, pf, pg, ph, av, jG, pi, jH, d2, jI, pj int32
	var N, jJ, pk, d3, jK, pl, d4, jL, pm, jM, ad, pn, d5, jN, po, g int32
	var h, pp, pq, jO, pr, jP, jQ, ps, pt, pu, jR, pv, pw, px, py, aw int32
	var pz, pA, pB, B, bK, pC, pD, d6, jS, jT, pE, pF, d7, a4, a5, d8 int32
	var pG, pH, pI, bL, jU, d9, ea, jV, jW, pJ, pK, a6, jX, pL, ae, pM int32
	var pN, pO, jY, pP, pQ, jZ, j0, pR, j1, bM, j2, j3, pS, pT, eb, bN int32
	var j4, j5, j6, pU, pV, j7, pW, pX, j8, pY, pZ, ec, p0, p1, p2, ed int32
	var p3, j9, p4, p5, ee, a7, a8, ef, p6, p7, p8, ka, kb, kc, kd, ke int32
	var kf, p9, qa, eg, qb, qc, eh, qd, kg, qe, qf, a9, ba, ei, qg, qh int32
	var qi, kh, ki, kj, kk, kl, km, qj, qk, ej, ax, ay, az, bO, ql, qm int32
	var qn, kn, ko, ek, el, qo, kp, qp, qq, aA, kq, bb, kr, ks, bc, qr int32
	var kt, bP, em, en, eo, ku, kv, kw, kx, ep, ky, kz, eq, kA, kB, er int32
	var bQ, es, qs, qt, aB, qu, qv, et, qw, qx, qy, eu, qz, kC, qA, qB int32
	var ev, kD, kE, kF, kG, C, kH, ew, bR, kI, qC, bd, bS, bT, kJ, ex int32
	var qD, aC, kK, kL, ey, qE, kM, qF, ez, kN, qG, kO, eA, qH, kP, kQ int32
	var kR, kS, eB, qI, kT, qJ, kU, kV, kW, af, qK, kX, qL, kY, qM, kZ int32
	var k0, k1, k2, qN, qO, k3, qP, k4, k5, k6, qQ, qR, qS, be, qT, qU int32
	var bU, bf, qV, k7, k8, qW, qX, qY, bV, qZ, q0, q1, q2, q3, q4, q5 int32
	var k9, bW, la, q6, q7, q8, lb, q9, n int32
	var ra, rb, rc, rd int64
	var re float64
	_ = lm
	eC = 0
	lc = m.G0
	l = lc - 48
	m.G0 = l
	f = l0 - 948
	o = l0 + 4
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(eD) < uint32(eE) {
		goto aO
	}
aP:
	d1 = 1
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	o8 = o7 | d1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(o8)
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	pa = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	a3 = o - 952
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+764)))
	pd = pc | 2
	*(*uint8)(unsafe.Add(a, uint32(a3)+764)) = uint8(pd)
	pe = *(*int32)(unsafe.Add(a, uint32(a3)+752))
	jD = (pe + d1) & 3
	*(*int32)(unsafe.Add(a, uint32(a3)+752)) = jD
	jE = a3 + jD<<5
	jF = 0
	*(*uint8)(unsafe.Add(a, uint32(jE)+624)) = uint8(jF)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(jF)
	pf = *(*int32)(unsafe.Add(a, uint32(o)+100))
	pg = *(*int32)(unsafe.Add(a, uint32(o)+92))
	ph = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int64)(unsafe.Add(a, uint32(jE)+628)) = base.I64_extend_i32_u(o9+(pa-pb)) | base.I64_extend_i32_u(pf+(pg-ph))<<32
	n = d1
b:
	m.G0 = l + 48
	m.StepsLeft = e
	return n
aQ:
	px = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	py = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aw = px + j + (py ^ -1)
	if uint32(k) <= uint32(j) {
		goto aR
	}
	B = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = B
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	switch bK&223 - 66 {
	case 0:
		goto aS
	default:
	case 13:
		goto aT
	case 22:
		goto aU
	}
	if uint32((bK-48)&255) <= 9 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	if bK != 95 {
		lb = j
		goto R
	}
	j8 = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 237, j8, 1)
	a = m.M
	e = m.StepsLeft
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	pZ = pY | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pZ)
	n = j8
	goto b
D:
	jR = -1
	pv = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = e - 1
	pw = Fn3325(m, l0, j+r+(q^jR), pv+(cJ^jR), 1, 0, l1)
	a = m.M
	e = m.StepsLeft
	n = pw
	goto b
a:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	pq = pp | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pq)
	jO = 1
	pr = *(*int32)(unsafe.Add(a, uint32(f)+752))
	jP = (pr + jO) & 3
	*(*int32)(unsafe.Add(a, uint32(f)+752)) = jP
	jQ = f + jP<<5
	*(*uint8)(unsafe.Add(a, uint32(jQ)+624)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(g)
	ps = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	pt = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	pu = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(jQ)+628)) = base.I64_extend_i32_u(h) | base.I64_extend_i32_u(ps+(pt-pu))<<32
	n = jO
	goto b
E:
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch pn - 60 {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
		g = 89
		h = ad
		goto a
	}
aY:
	jM = j + r + (q ^ -1)
	if uint32(j) < uint32(k) {
		ad = jM
		goto E
	}
	g = 89
	h = jM
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	ad = j + r + (q ^ -1)
	goto E
aZ:
	N = j + r + (q ^ -1)
	jJ = 91
	if uint32(k) <= uint32(j) {
		g = jJ
		h = N
		goto a
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch pk - 61 {
	case 0:
		goto a0
	case 1:
		goto a1
	default:
		g = jJ
		h = N
		goto a
	}
a2:
	av = j + r + (q ^ -1)
	jG = 101
	if uint32(k) <= uint32(j) {
		g = jG
		h = av
		goto a
	}
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	jH = pi - 42
	if jH != 0 {
		goto a3
	}
	d2 = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d2
	jI = 104
	if uint32(k) <= uint32(d2) {
		g = jI
		h = av
		goto a
	}
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	if pj != 61 {
		g = jI
		h = av
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	g = 125
	h = av
	goto a
aO:
	eF = l0 - 168
	eG = l0 - 172
	A = l0 + 92
	i = eD
	k = eE
a4:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bX = base.I32_extend8_s(X)
	if bX < 0 {
		goto a5
	}
	j = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[2]))))
	if uint32(aF) <= 125 {
		goto a6
	}
	switch aF - 126 {
	case 0:
		goto c
	case 1:
		goto a7
	default:
	}
	if uint32((bX-49)&255) <= 8 {
		goto a8
	}
	if aF == 129 {
		goto a9
	}
	switch X - 10 {
	case 0:
		goto S
	case 1, 2:
		goto ba
	case 3:
		goto bb
	default:
	}
	if X == 48 {
		goto aQ
	}
ba:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	switch X - 33 {
	case 0:
		goto bc
	default:
	case 2:
		goto bd
	case 4:
		goto be
	case 5:
		goto bf
	case 9:
		goto a2
	case 10:
		goto bg
	case 12:
		goto bh
	case 13:
		goto bi
	case 14:
		goto bj
	case 27:
		goto bk
	case 28:
		goto bl
	case 29:
		goto aZ
	case 30:
		goto bm
	case 59:
		goto bn
	case 61:
		goto bo
	case 91:
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i
	m.StepsLeft = e - 1
	Fn11137(m, l0, X, 924)
	a = m.M
	e = m.StepsLeft
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	m0 = mZ | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(m0)
	n = 0
	goto b
c:
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(jB) < uint32(jC) {
		i = jB
		k = jC
		goto a4
	}
	goto aP
a5:
	ld = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	le = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ag = l + 40
	eH = 0
	aD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(eI) <= uint32(aD) {
		goto bq
	}
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	aE = eJ & 255
	if 0 <= eJ {
		goto br
	}
	eK = aE & 224
	if eK == 192 {
		goto bs
	}
	if aE&240 == 224 {
		goto bt
	}
	if aE&248 != 240 {
		goto n
	}
	bg = 3
	bY = 65536
	bZ = eH
	b0 = 7
T:
	eL = aD + 1
	if eI-eL < bg {
		goto n
	}
	eM = int32(*(*int8)(unsafe.Add(a, uint32(eL))))
	if -65 < eM {
		goto n
	}
	eN = aE & b0
	eO = eN << 6
	b1 = eO | eM&63
	if eK == 192 {
		goto bu
	}
	eP = int32(*(*int8)(unsafe.Add(a, uint32(aD)+2)))
	if -65 < eP {
		goto n
	}
	eQ = b1 << 6
	b2 = eQ | eP&63
	if bZ != 0 {
		goto bv
	}
	eR = int32(*(*int8)(unsafe.Add(a, uint32(aD)+3)))
	if -65 < eR {
		goto n
	}
	eS = b2 << 6
	b3 = b2
	bh = eS | eR&63
	b4 = eS
U:
	if base.B2i32(b3&32736 == 864)|base.B2i32(1114111 < uint32(b4)) != 0 {
		goto n
	}
	if uint32(bY) <= uint32(bh) {
		goto bw
	}
n:
	*(*int64)(unsafe.Add(a, uint32(ag))) = 0
F:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+44)))
	if eT == 0 {
		goto bx
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if uint32(w) <= 127 {
		goto by
	}
	if w == 160 {
		bi = 1
		goto G
	}
	if 65535 < uint32(w) {
		bi = 0
		goto G
	}
	eY = 6
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(eY)%32)))+uint32(_consts[3]))))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(w&63|lt<<(uint(eY)%32))+uint32(_consts[4]))))
	bi = base.B2i32(lu == 1)
G:
	if bi&1 != 0 {
		goto bz
	}
	if 65536 <= uint32(w) {
		goto bA
	}
	b8 = 6
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(b8)%32)))+uint32(_consts[3]))))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(w&63|lz<<(uint(b8)%32))+uint32(_consts[4]))))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(lA*b8)+uint32(_consts[5]))))
	e0 = int32(uint32(lB&2) >> 1)
bB:
	if e0 != 0 {
		goto bC
	}
	m.StepsLeft = e - 1
	Fn11137(m, l0, w, 924)
	a = m.M
	e = m.StepsLeft
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	lG = lF | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(lG)
	n = 0
	goto b
bq:
	*(*int64)(unsafe.Add(a, uint32(ag))) = 0
	goto F
br:
	lf = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+4)) = uint8(lf)
	*(*int32)(unsafe.Add(a, uint32(ag))) = aE
	goto F
bw:
	*(*int32)(unsafe.Add(a, uint32(ag))) = bh
	lg = bg + 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+4)) = uint8(lg)
	goto F
bs:
	bg = 1
	bY = 128
	bZ = eH
	b0 = 31
	goto T
bt:
	bg = 2
	bY = 2048
	bZ = 1
	b0 = 15
	goto T
bu:
	b3 = eN
	bh = b1
	b4 = eO
	goto U
bv:
	b3 = b1
	bh = b2
	b4 = eQ
	goto U
bx:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(lh) <= uint32(b5) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = b5 + 1
	eU = int32(*(*int8)(unsafe.Add(a, uint32(b5))))
	b6 = eU & 255
	if 0 <= eU {
		goto bE
	}
	ln = m.G0
	s = ln - 48
	m.G0 = s
	*(*uint8)(unsafe.Add(a, uint32(s)+47)) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = l0 + 92
	eV = s + 47
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = eV
	ra = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ra
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = eV
	rb = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s))) = rb
	m.StepsLeft = e - 1
	Fn3304(m, s+32, b6, s+40, s+8, s, o, o, o)
	a = m.M
	e = m.StepsLeft
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(s)+36)))
	if lo == 0 {
		goto V
	}
	eW = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if eW&-2 == 8232 {
		goto bF
	}
	eX = eW
bG:
	*(*int32)(unsafe.Add(a, uint32(l+24))) = eX
V:
	m.G0 = s + 48
H:
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	lr = lq | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(lr)
	n = 0
	goto b
bD:
	li = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	lj = li | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(lj)
	goto H
bE:
	switch b6 - 10 {
	case 0:
	default:
		goto H
	case 3:
		goto bH
	}
bI:
	m.StepsLeft = e - 1
	lm = Fn11132(m, o, 952)
	a = m.M
	e = m.StepsLeft
	goto H
bH:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+100))
	lk = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if uint32(lk) <= uint32(b7) {
		goto W
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if ll != 10 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(o)+100)) = b7 + 1
W:
	goto bI
bF:
	m.StepsLeft = e - 1
	lp = Fn3283(m, o)
	a = m.M
	e = m.StepsLeft
	if lp == 0 {
		goto V
	}
	eX = 10
	goto bG
bJ:
	lH = eZ & 253
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(lH)
	goto c
by:
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[6]))))
	bi = ls
	goto G
bz:
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = lv + eT
	switch w - 10 {
	case 0, 3:
		goto bK
	case 1, 2:
		goto c
	default:
	}
	if 2 <= uint32(w-8232) {
		goto c
	}
bK:
	m.StepsLeft = e - 1
	lw = Fn11132(m, o, 952)
	a = m.M
	e = m.StepsLeft
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	if lw != 0 {
		goto bJ
	}
	lx = eZ | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(lx)
	n = 0
	goto b
bA:
	m.StepsLeft = e - 1
	ly = Fn5146(m, w)
	a = m.M
	e = m.StepsLeft
	e0 = ly
	goto bB
bC:
	lC = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+44)))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = lC + lD
	e1 = 0
	m.StepsLeft = e - 1
	lE = Fn3325(m, l0, i+le-ld, i, e1, e1, l1)
	a = m.M
	e = m.StepsLeft
	n = lE
	goto b
a6:
	lI = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	lL = lK | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(lL)
	e2 = 1
	lM = *(*int32)(unsafe.Add(a, uint32(f)+752))
	e3 = (lM + e2) & 3
	*(*int32)(unsafe.Add(a, uint32(f)+752)) = e3
	e4 = f + e3<<5
	*(*uint8)(unsafe.Add(a, uint32(e4)+624)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aF)
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	lO = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	lP = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(e4)+628)) = base.I64_extend_i32_u(lI+j+(lJ^-1)) | base.I64_extend_i32_u(lN+(lO-lP))<<32
	n = e2
	goto b
a7:
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	lR = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	e5 = 0
	m.StepsLeft = e - 1
	lS = Fn3325(m, l0, lQ+j+(lR^-1), i, e5, e5, l1)
	a = m.M
	e = m.StepsLeft
	n = lS
	goto b
a8:
	lT = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	lU = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = e - 1
	lV = Fn11138(m, l0, X, lT+j+(lU^-1), i, l1, 184, 948)
	a = m.M
	e = m.StepsLeft
	n = lV
	goto b
a9:
	m.StepsLeft = e - 1
	lW = Fn3326(m, l0, bX, l1)
	a = m.M
	e = m.StepsLeft
	n = lW
	goto b
bj:
	if uint32(j) < uint32(k) {
		goto bL
	}
	h5 = j + r + (q ^ -1)
	if l2 == 1 {
		h6 = h5
		goto X
	}
	g = 102
	h = h5
	goto a
be:
	dq = j + r + (q ^ -1)
	hI = 103
	if uint32(k) <= uint32(j) {
		g = hI
		h = dq
		goto a
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if na != 61 {
		g = hI
		h = dq
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 124
	h = dq
	goto a
bh:
	if uint32(j) < uint32(k) {
		goto bM
	}
	g = 100
	h = j + r + (q ^ -1)
	goto a
bN:
	mY = e6 & 253
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mY)
	goto c
S:
	m.StepsLeft = e - 1
	lZ = Fn11132(m, o, 952)
	a = m.M
	e = m.StepsLeft
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	if lZ != 0 {
		goto bN
	}
	l3 = e6 | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(l3)
	n = 0
	goto b
bb:
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+100))
	lX = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if uint32(lX) <= uint32(b9) {
		goto Y
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if lY != 10 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(o)+100)) = b9 + 1
Y:
	goto S
bk:
	mO = *(*int32)(unsafe.Add(a, uint32(f)+28))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(mO)+23)))
	if base.B2i32(mP != 1)|base.B2i32(uint32(k) <= uint32(j)) != 0 {
		goto aY
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if mQ != 33 {
		goto bO
	}
	c1 = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c1
	if uint32(k) <= uint32(c1) {
		goto z
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if mR != 45 {
		goto z
	}
	c2 = i + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c2
	if uint32(k) <= uint32(c2) {
		goto z
	}
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if mS != 45 {
		goto z
	}
	c3 = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c3
	if uint32(k) <= uint32(c3) {
		goto c
	}
	c4 = c3
	g8 = k
bP:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	switch g9 - 10 {
	case 0, 3:
		goto c
	default:
	}
	if 0 <= base.I32_extend8_s(g9) {
		goto bQ
	}
	am = l + 40
	hb = 0
	aO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(hc) <= uint32(aO) {
		goto bR
	}
	hd = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	aP = hd & 255
	if 0 <= hd {
		goto bS
	}
	he = aP & 224
	if he == 192 {
		goto bT
	}
	if aP&240 == 224 {
		goto bU
	}
	if aP&248 != 240 {
		goto o
	}
	br = 3
	c5 = 65536
	c6 = hb
	c7 = 7
Z:
	hf = aO + 1
	if hc-hf < br {
		goto o
	}
	hg = int32(*(*int8)(unsafe.Add(a, uint32(hf))))
	if -65 < hg {
		goto o
	}
	hh = aP & c7
	hi = hh << 6
	c8 = hi | hg&63
	if he == 192 {
		goto bV
	}
	hj = int32(*(*int8)(unsafe.Add(a, uint32(aO)+2)))
	if -65 < hj {
		goto o
	}
	hk = c8 << 6
	c9 = hk | hj&63
	if c6 != 0 {
		goto bW
	}
	hl = int32(*(*int8)(unsafe.Add(a, uint32(aO)+3)))
	if -65 < hl {
		goto o
	}
	hm = c9 << 6
	da = c9
	bs = hm | hl&63
	db = hm
aa:
	if base.B2i32(da&32736 == 864)|base.B2i32(1114111 < uint32(db)) != 0 {
		goto o
	}
	if uint32(c5) <= uint32(bs) {
		goto bX
	}
o:
	*(*int64)(unsafe.Add(a, uint32(am))) = 0
I:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+44)))
	if hn == 0 {
		goto c
	}
	mV = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if mV&-2 == 8232 {
		goto c
	}
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ho = mW + hn
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ho
	mX = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	dc = ho
	dd = mX
bY:
	if uint32(dc) < uint32(dd) {
		c4 = dc
		g8 = dd
		goto bP
	}
	goto c
bc:
	aN = j + r + (q ^ -1)
	g6 = 107
	if uint32(k) <= uint32(j) {
		g = g6
		h = aN
		goto a
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if mM != 61 {
		g = g6
		h = aN
		goto a
	}
	c0 = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c0
	g7 = 88
	if uint32(k) <= uint32(c0) {
		g = g7
		h = aN
		goto a
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if mN != 61 {
		g = g7
		h = aN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	g = 87
	h = aN
	goto a
bm:
	U = j + r + (q ^ -1)
	cX = 4
	if uint32(k) <= uint32(j) {
		g = cX
		h = U
		goto a
	}
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	g4 = mH - 46
	if g4 != 0 {
		goto bZ
	}
	cY = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cY
	if uint32(k) <= uint32(cY) {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if uint32((mK-48)&255) <= 9 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cY
	g = 10
	h = U
	goto a
bf:
	al = j + r + (q ^ -1)
	g1 = 84
	if uint32(k) <= uint32(j) {
		g = g1
		h = al
		goto a
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if g2 != 61 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 118
	h = al
	goto a
bo:
	cV = j + r + (q ^ -1)
	g0 = 83
	if uint32(k) <= uint32(j) {
		g = g0
		h = cV
		goto a
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if mF != 61 {
		g = g0
		h = cV
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 117
	h = cV
	goto a
bp:
	ak = j + r + (q ^ -1)
	gX = 82
	if uint32(k) <= uint32(j) {
		g = gX
		h = ak
		goto a
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if gY != 61 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 116
	h = ak
	goto a
bn:
	m.StepsLeft = e - 1
	cJ = Fn11129(m, o, l+40, 952, 188)
	a = m.M
	e = m.StepsLeft
	if cJ == 0 {
		goto b4
	}
	c = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if 65536 <= uint32(c) {
		goto b5
	}
	if uint32(c) <= 127 {
		goto b6
	}
	cT = 6
	my = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(cT)%32)))+uint32(_consts[3]))))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(c&63|my<<(uint(cT)%32))+uint32(_consts[4]))))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(mz*cT)+uint32(_consts[5]))))
	if mA&2 != 0 {
		goto D
	}
ab:
	mB = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	gU = mB - cJ
b7:
	gV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = gU - gV
	gW = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 226, gW, gV)
	a = m.M
	e = m.StepsLeft
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mD = mC | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mD)
	n = gW
	goto b
bg:
	bp = j + r + (q ^ -1)
	gq = 99
	if uint32(k) <= uint32(j) {
		g = gq
		h = bp
		goto a
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	gr = mv - 43
	if gr != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 6
	h = bp
	goto a
bl:
	aj = j + r + (q ^ -1)
	gn = 110
	if uint32(k) <= uint32(j) {
		g = gn
		h = aj
		goto a
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch mt - 61 {
	case 0:
		goto b9
	case 1:
		goto ca
	default:
		g = gn
		h = aj
		goto a
	}
bd:
	cb = l + 40
	ma = m.G0
	bk = ma - 16
	m.G0 = bk
	F = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(e7) <= uint32(F) {
		goto cb
	}
	cc = 1
	cd = F + cc
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cd
	ce = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if ce < 0 {
		goto ac
	}
	cf = 1
	md = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[7]))))
	if md == cf {
		goto cc
	}
	if ce != 92 {
		goto ac
	}
	m.StepsLeft = e - 1
	fa = Fn11129(m, l0+4, bk+12, 952, 188)
	a = m.M
	e = m.StepsLeft
	if fa == 0 {
		goto cd
	}
	b = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if 65536 <= uint32(b) {
		goto ce
	}
	if uint32(b) <= 127 {
		goto cf
	}
	cp = 6
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>(uint(cp)%32)))+uint32(_consts[3]))))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(b&63|mg<<(uint(cp)%32))+uint32(_consts[4]))))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(mh*cp)+uint32(_consts[5]))))
	if mi&2 != 0 {
		goto J
	}
ad:
	mj = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	fD = mj - fa
cg:
	fE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = fD - fE
	fF = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 226, fF, fE)
	a = m.M
	e = m.StepsLeft
	ai = fF
v:
	m.G0 = bk + 16
	if ai == 0 {
		goto ch
	}
	mr = *(*int32)(unsafe.Add(a, uint32(l)+40))
	m.StepsLeft = e - 1
	ms = Fn3325(m, l0, j+r+(q^-1), i, mr, 1, l1)
	a = m.M
	e = m.StepsLeft
	n = ms
	goto b
bi:
	bj = j + r + (q ^ -1)
	if uint32(j) < uint32(k) {
		goto ci
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	l9 = l8 | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(l9)
	g = 8
	h = bj
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	g = 8
	h = bj
	goto a
ci:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((l4-48)&255) <= 9 {
		goto cj
	}
	ca = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ca
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if base.B2i32(l6 != 46)|base.B2i32(uint32(k) <= uint32(ca)) != 0 {
		goto ae
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if l7 != 46 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	g = 9
	h = bj
	goto a
cj:
	m.StepsLeft = e - 1
	l5 = Fn11138(m, l0, 46, bj, i, l1, 184, 948)
	a = m.M
	e = m.StepsLeft
	n = l5
	goto b
cb:
	e8 = l0 - 184
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	e9 = 1
	mc = mb | e9
	*(*uint8)(unsafe.Add(a, uint32(e8))) = uint8(mc)
	m.StepsLeft = e - 1
	Fn11114(m, l0, 227, 0, e9)
	a = m.M
	e = m.StepsLeft
	ai = 0
	goto v
J:
	*(*int32)(unsafe.Add(a, uint32(cb))) = 1
	ai = cf
	goto v
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = F
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if base.I32_extend8_s(ah) < 0 {
		goto ck
	}
	gj = ah
	gk = cc
cl:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(gj)+uint32(_consts[7]))))
	if ml != 0 {
		cG = F
		cH = gk
		goto K
	}
k:
	gm = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 227, gm, 1)
	a = m.M
	e = m.StepsLeft
	ai = gm
	goto v
cc:
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	ai = cf
	goto v
cd:
	me = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	fD = me
	goto cg
ce:
	if base.B2i32(uint32(b-69891) < 36)|base.B2i32(uint32(b-69840) < 25)|(base.B2i32(b == 69749)|base.B2i32(uint32(b-69763) < 45))|(base.B2i32(uint32(b-69745) < 2)|base.B2i32(uint32(b-69635) < 53)|(base.B2i32(uint32(b-69600) < 23)|base.B2i32(uint32(b-69552) < 21)))|(base.B2i32(uint32(b-69488) < 18)|base.B2i32(uint32(b-69424) < 22)|(base.B2i32(b == 69415)|base.B2i32(uint32(b-69376) < 29))|base.B2i32(uint32(b-69314) < 6)) != 0 {
		goto d
	}
	x = b & -2
	fb = 28
	if base.B2i32(x == 69296)|base.B2i32(uint32(b-69248) < 42)|(base.B2i32(uint32(b-68975) < 23)|base.B2i32(uint32(b-68938) < uint32(fb)))|(base.B2i32(uint32(b-68864) < 36)|base.B2i32(uint32(b&-65-68736) < 51)|(base.B2i32(uint32(b-68608) < 73)|base.B2i32(uint32(b-68480) < 18)))|(base.B2i32(uint32(b-68448) < 19)|base.B2i32(uint32(b-68416) < 22)|(base.B2i32(uint32(b-68352) < 54)|base.B2i32(uint32(b-68297) < uint32(fb)))) != 0 {
		goto d
	}
	bl = b & -8
	cg = 29
	if base.B2i32(bl == 68288)|base.B2i32(uint32(b-68224) < uint32(cg))|(base.B2i32(uint32(b-68192) < uint32(cg))|base.B2i32(uint32(b-68121) < uint32(cg)))|base.B2i32(uint32(b-68117) < 3) != 0 {
		goto d
	}
	G = b & -4
	ch = 26
	fc = 22
	fd = 19
	fe = 23
	ff = 2
	fg = 6
	fh = 52
	fi = 7
	ci = 15
	fj = 11
	cj = 36
	fk = 30
	if base.B2i32(G == 68112)|base.B2i32(b == 68096)|(base.B2i32(x == 68030)|base.B2i32(uint32(b-67968) < 56))|(base.B2i32(uint32(b-67904) < uint32(ch))|base.B2i32(uint32(b-67872) < uint32(ch))|(base.B2i32(x == 67828)|base.B2i32(uint32(b-67840) < uint32(fc))))|(base.B2i32(uint32(b-67808) < uint32(fd))|base.B2i32(uint32(b-67712) < 31)|(base.B2i32(uint32(b-67680) < uint32(fe))|base.B2i32(uint32(b-67647) < uint32(fe)))|(base.B2i32(b == 67644)|base.B2i32(uint32(b-67639) < uint32(ff))|(base.B2i32(b == 67592)|base.B2i32(uint32(b-67594) < 44))))|(base.B2i32(uint32(b-67584) < uint32(fg))|base.B2i32(uint32(b-67506) < 9)|(base.B2i32(uint32(b-67463) < 42)|base.B2i32(uint32(b-67456) < uint32(fg)))|(base.B2i32(bl == 67424)|base.B2i32(uint32(b-67392) < uint32(fc))|(base.B2i32(uint32(b-67072) < 311)|base.B2i32(uint32(b-67008) < uint32(fh))))|(base.B2i32(uint32(b-67003) < uint32(ff))|base.B2i32(uint32(b-66995) < uint32(fi))|(base.B2i32(uint32(b-66979) < uint32(ci))|base.B2i32(uint32(b-66967) < uint32(fj)))|(base.B2i32(x == 66964)|base.B2i32(uint32(b-66956) < uint32(fi))|(base.B2i32(uint32(b-66940) < uint32(ci))|base.B2i32(uint32(b-66928) < uint32(fj))))))|(base.B2i32(uint32(b-66864) < uint32(fh))|base.B2i32(uint32(b-66816) < 40)|(base.B2i32(uint32(b-66776) < uint32(cj))|base.B2i32(uint32(b-66736) < uint32(cj)))|(base.B2i32(uint32(b-66560) < 158)|base.B2i32(uint32(b-66513) < 5)|(base.B2i32(bl == 66504)|base.B2i32(uint32(b-66464) < uint32(cj))))|(base.B2i32(uint32(b-66432) < uint32(fk))|base.B2i32(uint32(b-66384) < 38)|(base.B2i32(b&-32 == 66304)|base.B2i32(uint32(b-66349) < uint32(fk)))|(base.B2i32(uint32(b-66208) < 49)|base.B2i32(uint32(b-66176) < 29)|(base.B2i32(uint32(b-65856) < 53)|base.B2i32(uint32(b-65664) < 123))))|(base.B2i32(uint32(b-65616) < 14)|base.B2i32(uint32(b-65599) < uint32(ci))|(base.B2i32(x == 65596)|base.B2i32(uint32(b-65576) < uint32(fd)))|(base.B2i32(uint32(b-65536) < 12)|base.B2i32(uint32(b-65549) < uint32(ch))))) != 0 {
		goto d
	}
	switch b - 69956 {
	case 0, 3:
		goto g
	default:
	}
	if base.B2i32(uint32(b-70081) < 4)|base.B2i32(uint32(b-70019) < 48)|(base.B2i32(b == 70006)|base.B2i32(uint32(b-69968) < 35)) != 0 {
		goto d
	}
	switch b - 70106 {
	case 0, 2:
		goto g
	default:
	}
	fl = 7
	fm = 2
	if base.B2i32(x == 70450)|base.B2i32(uint32(b-70453) < 5)|(base.B2i32(uint32(b-70442) < uint32(fl))|base.B2i32(uint32(b-70419) < 22))|(base.B2i32(uint32(b-70415) < uint32(fm))|base.B2i32(uint32(b-70405) < 8)|(base.B2i32(uint32(b-70320) < 47)|base.B2i32(uint32(b-70303) < 10)))|(base.B2i32(uint32(b-70287) < 15)|base.B2i32(uint32(b-70282) < 4)|(base.B2i32(b == 70280)|base.B2i32(uint32(b-70272) < uint32(fl)))|(base.B2i32(uint32(b-70207) < uint32(fm))|base.B2i32(uint32(b-70144) < 18)|base.B2i32(uint32(b-70163) < 25))) != 0 {
		goto d
	}
	fn = b - 70461
	if base.B2i32(fn == 0)|base.B2i32(fn == 19) != 0 {
		goto g
	}
	if base.B2i32(uint32(b-70493) < 5)|base.B2i32(uint32(b-70528) < 10) != 0 {
		goto d
	}
	switch b - 70539 {
	case 0, 3:
		goto g
	default:
	}
	if uint32(b-70544) < 38 {
		goto d
	}
	fo = b - 70583
	fp = 0
	fq = 8
	fr = 48
	if base.B2i32(base.B2i32(28 < uint32(fo))|base.B2i32(int32(1)<<(uint(fo)%32)&335544321 == fp) == fp)|base.B2i32(uint32(b-71960) < 24)|(base.B2i32(uint32(b-71957) < 2)|base.B2i32(uint32(b-71948) < uint32(fq)))|(base.B2i32(b == 71945)|base.B2i32(uint32(b-71935) < uint32(fq))|(base.B2i32(uint32(b-71840) < 64)|base.B2i32(uint32(b-71680) < 44)))|(base.B2i32(uint32(b-71488) < 7)|base.B2i32(uint32(b-71424) < 27)|(base.B2i32(b == 71352)|base.B2i32(uint32(b-71296) < 43))|(base.B2i32(b == 71236)|base.B2i32(uint32(b-71168) < uint32(fr))|(base.B2i32(G == 71128)|base.B2i32(uint32(b-71040) < 47))))|(base.B2i32(b == 70855)|base.B2i32(x == 70852)|(base.B2i32(uint32(b-70784) < uint32(fr))|base.B2i32(uint32(b-70751) < 3))|(base.B2i32(uint32(b-70656) < 53)|base.B2i32(uint32(b-70727) < 4))) != 0 {
		goto d
	}
	switch b - 71999 {
	case 0, 2:
		goto g
	default:
	}
	if base.B2i32(bl == 72096)|base.B2i32(uint32(b-72106) < 39) != 0 {
		goto d
	}
	switch b - 72161 {
	case 0, 2:
		goto g
	case 1:
		goto af
	default:
	}
	if b != 72192 {
		goto af
	}
d:
	co = 1
ag:
	if co != 0 {
		goto J
	}
	goto ad
g:
	co = 1
	goto ag
af:
	aG = 2
	O = 7
	ck = 5
	fs = 3
	Y = 31
	aH = 30
	ft = 28
	fu = 44
	fv = 45
	cl = 6
	fw = 8
	P = 25
	cm = 4
	fx = 9
	cn = 13
	fy = 32
	fz = 19
	if base.B2i32(b == 72250)|base.B2i32(uint32(b-72203) < 40)|(base.B2i32(b == 72272)|base.B2i32(uint32(b-126497) < uint32(aG)))|(base.B2i32(G == 126464)|base.B2i32(uint32(b-126469) < 27)|(base.B2i32(b == 125259)|base.B2i32(uint32(b-125184) < 68)))|(base.B2i32(uint32(b-124928) < 197)|base.B2i32(uint32(b-124912) < 15)|(base.B2i32(G == 124904)|base.B2i32(uint32(b-124909) < uint32(aG)))|(base.B2i32(x == 124670)|base.B2i32(uint32(b-124896) < uint32(O))|(base.B2i32(uint32(b-124656) < uint32(ck))|base.B2i32(uint32(b-124647) < uint32(O)))))|(base.B2i32(x == 124644)|base.B2i32(uint32(b-124640) < uint32(fs))|(base.B2i32(b == 124400)|base.B2i32(uint32(b-124608) < uint32(Y)))|(base.B2i32(uint32(b-124368) < uint32(aH))|base.B2i32(uint32(b-124112) < uint32(ft))|(base.B2i32(uint32(b-123584) < uint32(fu))|base.B2i32(uint32(b-123536) < uint32(aH))))|(base.B2i32(b == 123214)|base.B2i32(uint32(b-123191) < uint32(O))|(base.B2i32(uint32(b-123136) < uint32(fv))|base.B2i32(uint32(b-122928) < 62))|(base.B2i32(uint32(b-122661) < uint32(cl))|base.B2i32(uint32(b-122624) < uint32(Y))|(base.B2i32(uint32(b-120772) < uint32(fw))|base.B2i32(uint32(b-120746) < uint32(P))))))|(base.B2i32(uint32(b-120714) < uint32(Y))|base.B2i32(uint32(b-120688) < uint32(P))|(base.B2i32(uint32(b-120656) < uint32(Y))|base.B2i32(uint32(b-120630) < uint32(P)))|(base.B2i32(uint32(b-120598) < uint32(Y))|base.B2i32(uint32(b-120572) < uint32(P))|(base.B2i32(uint32(b-120540) < uint32(Y))|base.B2i32(uint32(b-120514) < uint32(P))))|(base.B2i32(uint32(b-120488) < uint32(P))|base.B2i32(uint32(b-120146) < 340)|(base.B2i32(b == 120134)|base.B2i32(uint32(b-120138) < uint32(O)))|(base.B2i32(uint32(b-120128) < uint32(ck))|base.B2i32(uint32(b-120123) < uint32(cm))|(base.B2i32(uint32(b-120094) < uint32(ft))|base.B2i32(uint32(b-120086) < uint32(O)))))|(base.B2i32(uint32(b-120077) < uint32(fw))|base.B2i32(uint32(b-120071) < uint32(cm))|(base.B2i32(uint32(b-120005) < 65)|base.B2i32(uint32(b-119997) < uint32(O)))|(base.B2i32(b == 119995)|base.B2i32(uint32(b-119982) < 12)|(base.B2i32(uint32(b-119977) < uint32(cm))|base.B2i32(uint32(b-119973) < uint32(aG))))|(base.B2i32(b == 119970)|base.B2i32(x == 119966)|(base.B2i32(uint32(b-119894) < 71)|base.B2i32(uint32(b-119808) < 85))|(base.B2i32(uint32(b-113808) < 10)|base.B2i32(uint32(b-113792) < uint32(fx))|(base.B2i32(uint32(b-113776) < uint32(cn))|base.B2i32(uint32(b-113664) < 107))))))|(base.B2i32(G == 110948)|base.B2i32(uint32(b-110960) < 396)|(base.B2i32(b == 110933)|base.B2i32(uint32(b-110928) < uint32(fs)))|(base.B2i32(b == 110898)|base.B2i32(uint32(b-110592) < 291)|(base.B2i32(uint32(b-110589) < uint32(aG))|base.B2i32(uint32(b-110581) < uint32(O))))|(base.B2i32(G == 110576)|base.B2i32(uint32(b-101760) < 115)|(base.B2i32(uint32(b-101631) < uint32(fy))|base.B2i32(uint32(b-94208) < 7382))|(base.B2i32(b == 94179)|base.B2i32(uint32(b-94194) < uint32(ck))|(base.B2i32(x == 94176)|base.B2i32(uint32(b-94099) < uint32(cn)))))|(base.B2i32(b == 94032)|base.B2i32(uint32(b-93952) < 75)|(base.B2i32(uint32(b-93883) < uint32(P))|base.B2i32(uint32(b-93856) < uint32(P)))|(base.B2i32(b&-64 == 93760)|base.B2i32(uint32(b-93504) < uint32(fv))|(base.B2i32(uint32(b-93053) < uint32(fz))|base.B2i32(uint32(b-93027) < 21)))|(base.B2i32(G == 92992)|base.B2i32(uint32(b-92928) < 48)|(base.B2i32(uint32(b-92880) < uint32(aH))|base.B2i32(uint32(b-92784) < 79))|(base.B2i32(uint32(b-92736) < uint32(Y))|base.B2i32(uint32(b-92160) < 569)|(base.B2i32(uint32(b-90368) < uint32(aH))|base.B2i32(uint32(b-82944) < 583)))))|(base.B2i32(uint32(b-78944) < 3995)|base.B2i32(uint32(b-78913) < uint32(cl))|(base.B2i32(uint32(b-77824) < 1072)|base.B2i32(uint32(b-77712) < 97))|(base.B2i32(uint32(b-74880) < 196)|base.B2i32(uint32(b-74752) < 111)|(base.B2i32(b == 73648)|base.B2i32(uint32(b-73728) < 922)))|(base.B2i32(uint32(b-73490) < 34)|base.B2i32(uint32(b-73476) < uint32(cn))|(base.B2i32(b == 73474)|base.B2i32(uint32(b-73440) < uint32(fz)))|(base.B2i32(b == 73112)|base.B2i32(uint32(b-73136) < uint32(fu))|(base.B2i32(uint32(b-73066) < uint32(fy))|base.B2i32(uint32(b-73063) < uint32(aG)))))|(base.B2i32(b == 73030)|base.B2i32(uint32(b-73056) < uint32(cl))|(base.B2i32(x == 72968)|base.B2i32(uint32(b-72971) < 38))|(base.B2i32(uint32(b-72960) < uint32(O))|base.B2i32(uint32(b-72818) < uint32(aH))|(base.B2i32(b == 72768)|base.B2i32(uint32(b-72714) < 37)))|(base.B2i32(uint32(b-72704) < uint32(fx))|base.B2i32(uint32(b-72640) < 33)|(base.B2i32(b == 72349)|base.B2i32(uint32(b-72368) < 73))|base.B2i32(uint32(b-72284) < 46))))) != 0 {
		goto d
	}
	switch b - 126500 {
	case 0, 3:
		goto g
	default:
	}
	if base.B2i32(G == 126516)|base.B2i32(uint32(b-126505) < 10) != 0 {
		goto d
	}
	fA = b - 126521
	if base.B2i32(uint32(fA) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(fA))%64)))&1) != 0 {
		goto g
	}
	fB = 17
	fC = 4
	if base.B2i32(uint32(b-196608) < 4939)|base.B2i32(uint32(b-194560) < 542)|(base.B2i32(uint32(b-191472) < 622)|base.B2i32(uint32(b-183984) < 7473))|(base.B2i32(uint32(b-178208) < 5774)|base.B2i32(uint32(b-173824) < 4382)|(base.B2i32(uint32(b-131072) < 42720)|base.B2i32(uint32(b-126635) < uint32(fB))))|(base.B2i32(uint32(b-126629) < 5)|base.B2i32(uint32(b-126625) < 3)|(base.B2i32(uint32(b-126603) < uint32(fB))|base.B2i32(uint32(b-126592) < 10))|(base.B2i32(b == 126590)|base.B2i32(uint32(b-126585) < uint32(fC))|(base.B2i32(G == 126580)|base.B2i32(uint32(b-126572) < 7))))|(base.B2i32(b == 126564)|base.B2i32(uint32(b-126567) < uint32(fC))) != 0 {
		goto d
	}
	if uint32(b-126561) < 2 {
		goto g
	}
	co = base.B2i32(uint32(b-201552) < 8490)
	goto ag
cf:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))))
	if mf == 0 {
		goto ad
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cG + cH
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	ai = 1
	goto v
cm:
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[3]))))
	gl = 6
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(mm<<(uint(gl)%32)|cv)+uint32(_consts[4]))))
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(mn*gl)+uint32(_consts[5]))))
	if mo&2 == 0 {
		goto k
	}
	cG = F
	cH = cw
	goto K
ck:
	fG = ah & 224
	if fG == 192 {
		goto cn
	}
	if ah&240 == 224 {
		goto co
	}
	if ah&248 != 240 {
		goto k
	}
	cq = 7
	bm = 3
	cr = eC
	cs = 65536
ah:
	if e7-cd < bm {
		goto k
	}
	fH = int32(*(*int8)(unsafe.Add(a, uint32(cd))))
	if -65 < fH {
		goto k
	}
	fI = ah & cq
	fJ = fI << 6
	fK = fH & 63
	ct = fJ | fK
	if fG == 192 {
		goto cp
	}
	fL = int32(*(*int8)(unsafe.Add(a, uint32(F)+2)))
	if -65 < fL {
		goto k
	}
	fM = ct << 6
	fN = fL & 63
	cu = fM | fN
	if cr != 0 {
		goto cq
	}
	fO = int32(*(*int8)(unsafe.Add(a, uint32(F)+3)))
	if -65 < fO {
		goto k
	}
	fP = cu << 6
	fQ = fO & 63
	bn = cu
	d = fP | fQ
	aI = fP
	cv = fQ
ai:
	if base.B2i32(bn&32736 == 864)|base.B2i32(1114111 < uint32(aI))|base.B2i32(uint32(d) < uint32(cs)) != 0 {
		goto k
	}
	cw = bm + 1
	if 65536 <= uint32(aI) {
		goto cr
	}
	if 127 < uint32(aI) {
		goto cm
	}
	gj = d
	gk = cw
	goto cl
cn:
	cq = 31
	bm = cc
	cr = eC
	cs = 128
	goto ah
co:
	cq = 15
	bm = 2
	cr = 1
	cs = 2048
	goto ah
cp:
	bn = fI
	d = ct
	aI = fJ
	cv = fK
	goto ai
cq:
	bn = ct
	d = cu
	aI = fM
	cv = fN
	goto ai
cr:
	if base.B2i32(uint32(d-69891) < 36)|base.B2i32(uint32(d-69840) < 25)|(base.B2i32(d == 69749)|base.B2i32(uint32(d-69763) < 45))|(base.B2i32(uint32(d-69745) < 2)|base.B2i32(uint32(d-69635) < 53)|(base.B2i32(uint32(d-69600) < 23)|base.B2i32(uint32(d-69552) < 21)))|(base.B2i32(uint32(d-69488) < 18)|base.B2i32(uint32(d-69424) < 22)|(base.B2i32(d == 69415)|base.B2i32(uint32(d-69376) < 29))|base.B2i32(uint32(d-69314) < 6)) != 0 {
		goto e
	}
	y = d & -2
	fR = 28
	if base.B2i32(y == 69296)|base.B2i32(uint32(d-69248) < 42)|(base.B2i32(uint32(d-68975) < 23)|base.B2i32(uint32(d-68938) < uint32(fR)))|(base.B2i32(uint32(d-68864) < 36)|base.B2i32(uint32(d&-65-68736) < 51)|(base.B2i32(uint32(d-68608) < 73)|base.B2i32(uint32(d-68480) < 18)))|(base.B2i32(uint32(d-68448) < 19)|base.B2i32(uint32(d-68416) < 22)|(base.B2i32(uint32(d-68352) < 54)|base.B2i32(uint32(d-68297) < uint32(fR)))) != 0 {
		goto e
	}
	bo = d & -8
	cx = 29
	if base.B2i32(bo == 68288)|base.B2i32(uint32(d-68224) < uint32(cx))|(base.B2i32(uint32(d-68192) < uint32(cx))|base.B2i32(uint32(d-68121) < uint32(cx)))|base.B2i32(uint32(d-68117) < 3) != 0 {
		goto e
	}
	H = d & -4
	cy = 26
	fS = 22
	fT = 19
	fU = 23
	fV = 2
	fW = 6
	fX = 52
	fY = 7
	cz = 15
	fZ = 11
	cA = 36
	f0 = 30
	if base.B2i32(H == 68112)|base.B2i32(d == 68096)|(base.B2i32(y == 68030)|base.B2i32(uint32(d-67968) < 56))|(base.B2i32(uint32(d-67904) < uint32(cy))|base.B2i32(uint32(d-67872) < uint32(cy))|(base.B2i32(y == 67828)|base.B2i32(uint32(d-67840) < uint32(fS))))|(base.B2i32(uint32(d-67808) < uint32(fT))|base.B2i32(uint32(d-67712) < 31)|(base.B2i32(uint32(d-67680) < uint32(fU))|base.B2i32(uint32(d-67647) < uint32(fU)))|(base.B2i32(d == 67644)|base.B2i32(uint32(d-67639) < uint32(fV))|(base.B2i32(d == 67592)|base.B2i32(uint32(d-67594) < 44))))|(base.B2i32(uint32(d-67584) < uint32(fW))|base.B2i32(uint32(d-67506) < 9)|(base.B2i32(uint32(d-67463) < 42)|base.B2i32(uint32(d-67456) < uint32(fW)))|(base.B2i32(bo == 67424)|base.B2i32(uint32(d-67392) < uint32(fS))|(base.B2i32(uint32(d-67072) < 311)|base.B2i32(uint32(d-67008) < uint32(fX))))|(base.B2i32(uint32(d-67003) < uint32(fV))|base.B2i32(uint32(d-66995) < uint32(fY))|(base.B2i32(uint32(d-66979) < uint32(cz))|base.B2i32(uint32(d-66967) < uint32(fZ)))|(base.B2i32(y == 66964)|base.B2i32(uint32(d-66956) < uint32(fY))|(base.B2i32(uint32(d-66940) < uint32(cz))|base.B2i32(uint32(d-66928) < uint32(fZ))))))|(base.B2i32(uint32(d-66864) < uint32(fX))|base.B2i32(uint32(d-66816) < 40)|(base.B2i32(uint32(d-66776) < uint32(cA))|base.B2i32(uint32(d-66736) < uint32(cA)))|(base.B2i32(uint32(d-66560) < 158)|base.B2i32(uint32(d-66513) < 5)|(base.B2i32(bo == 66504)|base.B2i32(uint32(d-66464) < uint32(cA))))|(base.B2i32(uint32(d-66432) < uint32(f0))|base.B2i32(uint32(d-66384) < 38)|(base.B2i32(d&-32 == 66304)|base.B2i32(uint32(d-66349) < uint32(f0)))|(base.B2i32(uint32(d-66208) < 49)|base.B2i32(uint32(d-66176) < 29)|(base.B2i32(uint32(d-65856) < 53)|base.B2i32(uint32(d-65664) < 123))))|(base.B2i32(uint32(d-65616) < 14)|base.B2i32(uint32(d-65599) < uint32(cz))|(base.B2i32(y == 65596)|base.B2i32(uint32(d-65576) < uint32(fT)))|(base.B2i32(uint32(d-65536) < 12)|base.B2i32(uint32(d-65549) < uint32(cy))))) != 0 {
		goto e
	}
	switch d - 69956 {
	case 0, 3:
		goto h
	default:
	}
	if base.B2i32(uint32(d-70081) < 4)|base.B2i32(uint32(d-70019) < 48)|(base.B2i32(d == 70006)|base.B2i32(uint32(d-69968) < 35)) != 0 {
		goto e
	}
	switch d - 70106 {
	case 0, 2:
		goto h
	default:
	}
	f1 = 7
	f2 = 2
	if base.B2i32(y == 70450)|base.B2i32(uint32(d-70453) < 5)|(base.B2i32(uint32(d-70442) < uint32(f1))|base.B2i32(uint32(d-70419) < 22))|(base.B2i32(uint32(d-70415) < uint32(f2))|base.B2i32(uint32(d-70405) < 8)|(base.B2i32(uint32(d-70320) < 47)|base.B2i32(uint32(d-70303) < 10)))|(base.B2i32(uint32(d-70287) < 15)|base.B2i32(uint32(d-70282) < 4)|(base.B2i32(d == 70280)|base.B2i32(uint32(d-70272) < uint32(f1)))|(base.B2i32(uint32(d-70207) < uint32(f2))|base.B2i32(uint32(d-70144) < 18)|base.B2i32(uint32(d-70163) < 25))) != 0 {
		goto e
	}
	f3 = d - 70461
	if base.B2i32(f3 == 0)|base.B2i32(f3 == 19) != 0 {
		goto h
	}
	if base.B2i32(uint32(d-70493) < 5)|base.B2i32(uint32(d-70528) < 10) != 0 {
		goto e
	}
	switch d - 70539 {
	case 0, 3:
		goto h
	default:
	}
	if uint32(d-70544) < 38 {
		goto e
	}
	f4 = d - 70583
	f5 = 0
	f6 = 8
	f7 = 48
	if base.B2i32(base.B2i32(28 < uint32(f4))|base.B2i32(int32(1)<<(uint(f4)%32)&335544321 == f5) == f5)|base.B2i32(uint32(d-71960) < 24)|(base.B2i32(uint32(d-71957) < 2)|base.B2i32(uint32(d-71948) < uint32(f6)))|(base.B2i32(d == 71945)|base.B2i32(uint32(d-71935) < uint32(f6))|(base.B2i32(uint32(d-71840) < 64)|base.B2i32(uint32(d-71680) < 44)))|(base.B2i32(uint32(d-71488) < 7)|base.B2i32(uint32(d-71424) < 27)|(base.B2i32(d == 71352)|base.B2i32(uint32(d-71296) < 43))|(base.B2i32(d == 71236)|base.B2i32(uint32(d-71168) < uint32(f7))|(base.B2i32(H == 71128)|base.B2i32(uint32(d-71040) < 47))))|(base.B2i32(d == 70855)|base.B2i32(y == 70852)|(base.B2i32(uint32(d-70784) < uint32(f7))|base.B2i32(uint32(d-70751) < 3))|(base.B2i32(uint32(d-70656) < 53)|base.B2i32(uint32(d-70727) < 4))) != 0 {
		goto e
	}
	switch d - 71999 {
	case 0, 2:
		goto h
	default:
	}
	if base.B2i32(bo == 72096)|base.B2i32(uint32(d-72106) < 39) != 0 {
		goto e
	}
	switch d - 72161 {
	case 0, 2:
		goto h
	case 1:
		goto aj
	default:
	}
	if d != 72192 {
		goto aj
	}
e:
	cF = 1
ak:
	if cF == 0 {
		goto k
	}
	mk = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	cG = mk
	cH = cw
	goto K
h:
	cF = 1
	goto ak
aj:
	aJ = 2
	Q = 7
	cB = 5
	f8 = 3
	Z = 31
	aK = 30
	f9 = 28
	ga = 44
	gb = 45
	cC = 6
	gc = 8
	R = 25
	cD = 4
	gd = 9
	cE = 13
	ge = 32
	gf = 19
	if base.B2i32(d == 72250)|base.B2i32(uint32(d-72203) < 40)|(base.B2i32(d == 72272)|base.B2i32(uint32(d-126497) < uint32(aJ)))|(base.B2i32(H == 126464)|base.B2i32(uint32(d-126469) < 27)|(base.B2i32(d == 125259)|base.B2i32(uint32(d-125184) < 68)))|(base.B2i32(uint32(d-124928) < 197)|base.B2i32(uint32(d-124912) < 15)|(base.B2i32(H == 124904)|base.B2i32(uint32(d-124909) < uint32(aJ)))|(base.B2i32(y == 124670)|base.B2i32(uint32(d-124896) < uint32(Q))|(base.B2i32(uint32(d-124656) < uint32(cB))|base.B2i32(uint32(d-124647) < uint32(Q)))))|(base.B2i32(y == 124644)|base.B2i32(uint32(d-124640) < uint32(f8))|(base.B2i32(d == 124400)|base.B2i32(uint32(d-124608) < uint32(Z)))|(base.B2i32(uint32(d-124368) < uint32(aK))|base.B2i32(uint32(d-124112) < uint32(f9))|(base.B2i32(uint32(d-123584) < uint32(ga))|base.B2i32(uint32(d-123536) < uint32(aK))))|(base.B2i32(d == 123214)|base.B2i32(uint32(d-123191) < uint32(Q))|(base.B2i32(uint32(d-123136) < uint32(gb))|base.B2i32(uint32(d-122928) < 62))|(base.B2i32(uint32(d-122661) < uint32(cC))|base.B2i32(uint32(d-122624) < uint32(Z))|(base.B2i32(uint32(d-120772) < uint32(gc))|base.B2i32(uint32(d-120746) < uint32(R))))))|(base.B2i32(uint32(d-120714) < uint32(Z))|base.B2i32(uint32(d-120688) < uint32(R))|(base.B2i32(uint32(d-120656) < uint32(Z))|base.B2i32(uint32(d-120630) < uint32(R)))|(base.B2i32(uint32(d-120598) < uint32(Z))|base.B2i32(uint32(d-120572) < uint32(R))|(base.B2i32(uint32(d-120540) < uint32(Z))|base.B2i32(uint32(d-120514) < uint32(R))))|(base.B2i32(uint32(d-120488) < uint32(R))|base.B2i32(uint32(d-120146) < 340)|(base.B2i32(d == 120134)|base.B2i32(uint32(d-120138) < uint32(Q)))|(base.B2i32(uint32(d-120128) < uint32(cB))|base.B2i32(uint32(d-120123) < uint32(cD))|(base.B2i32(uint32(d-120094) < uint32(f9))|base.B2i32(uint32(d-120086) < uint32(Q)))))|(base.B2i32(uint32(d-120077) < uint32(gc))|base.B2i32(uint32(d-120071) < uint32(cD))|(base.B2i32(uint32(d-120005) < 65)|base.B2i32(uint32(d-119997) < uint32(Q)))|(base.B2i32(d == 119995)|base.B2i32(uint32(d-119982) < 12)|(base.B2i32(uint32(d-119977) < uint32(cD))|base.B2i32(uint32(d-119973) < uint32(aJ))))|(base.B2i32(d == 119970)|base.B2i32(y == 119966)|(base.B2i32(uint32(d-119894) < 71)|base.B2i32(uint32(d-119808) < 85))|(base.B2i32(uint32(d-113808) < 10)|base.B2i32(uint32(d-113792) < uint32(gd))|(base.B2i32(uint32(d-113776) < uint32(cE))|base.B2i32(uint32(d-113664) < 107))))))|(base.B2i32(H == 110948)|base.B2i32(uint32(d-110960) < 396)|(base.B2i32(d == 110933)|base.B2i32(uint32(d-110928) < uint32(f8)))|(base.B2i32(d == 110898)|base.B2i32(uint32(d-110592) < 291)|(base.B2i32(uint32(d-110589) < uint32(aJ))|base.B2i32(uint32(d-110581) < uint32(Q))))|(base.B2i32(H == 110576)|base.B2i32(uint32(d-101760) < 115)|(base.B2i32(uint32(d-101631) < uint32(ge))|base.B2i32(uint32(d-94208) < 7382))|(base.B2i32(d == 94179)|base.B2i32(uint32(d-94194) < uint32(cB))|(base.B2i32(y == 94176)|base.B2i32(uint32(d-94099) < uint32(cE)))))|(base.B2i32(d == 94032)|base.B2i32(uint32(d-93952) < 75)|(base.B2i32(uint32(d-93883) < uint32(R))|base.B2i32(uint32(d-93856) < uint32(R)))|(base.B2i32(d&-64 == 93760)|base.B2i32(uint32(d-93504) < uint32(gb))|(base.B2i32(uint32(d-93053) < uint32(gf))|base.B2i32(uint32(d-93027) < 21)))|(base.B2i32(H == 92992)|base.B2i32(uint32(d-92928) < 48)|(base.B2i32(uint32(d-92880) < uint32(aK))|base.B2i32(uint32(d-92784) < 79))|(base.B2i32(uint32(d-92736) < uint32(Z))|base.B2i32(uint32(d-92160) < 569)|(base.B2i32(uint32(d-90368) < uint32(aK))|base.B2i32(uint32(d-82944) < 583)))))|(base.B2i32(uint32(d-78944) < 3995)|base.B2i32(uint32(d-78913) < uint32(cC))|(base.B2i32(uint32(d-77824) < 1072)|base.B2i32(uint32(d-77712) < 97))|(base.B2i32(uint32(d-74880) < 196)|base.B2i32(uint32(d-74752) < 111)|(base.B2i32(d == 73648)|base.B2i32(uint32(d-73728) < 922)))|(base.B2i32(uint32(d-73490) < 34)|base.B2i32(uint32(d-73476) < uint32(cE))|(base.B2i32(d == 73474)|base.B2i32(uint32(d-73440) < uint32(gf)))|(base.B2i32(d == 73112)|base.B2i32(uint32(d-73136) < uint32(ga))|(base.B2i32(uint32(d-73066) < uint32(ge))|base.B2i32(uint32(d-73063) < uint32(aJ)))))|(base.B2i32(d == 73030)|base.B2i32(uint32(d-73056) < uint32(cC))|(base.B2i32(y == 72968)|base.B2i32(uint32(d-72971) < 38))|(base.B2i32(uint32(d-72960) < uint32(Q))|base.B2i32(uint32(d-72818) < uint32(aK))|(base.B2i32(d == 72768)|base.B2i32(uint32(d-72714) < 37)))|(base.B2i32(uint32(d-72704) < uint32(gd))|base.B2i32(uint32(d-72640) < 33)|(base.B2i32(d == 72349)|base.B2i32(uint32(d-72368) < 73))|base.B2i32(uint32(d-72284) < 46))))) != 0 {
		goto e
	}
	switch d - 126500 {
	case 0, 3:
		goto h
	default:
	}
	if base.B2i32(H == 126516)|base.B2i32(uint32(d-126505) < 10) != 0 {
		goto e
	}
	gg = d - 126521
	if base.B2i32(uint32(gg) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(gg))%64)))&1) != 0 {
		goto h
	}
	gh = 17
	gi = 4
	if base.B2i32(uint32(d-196608) < 4939)|base.B2i32(uint32(d-194560) < 542)|(base.B2i32(uint32(d-191472) < 622)|base.B2i32(uint32(d-183984) < 7473))|(base.B2i32(uint32(d-178208) < 5774)|base.B2i32(uint32(d-173824) < 4382)|(base.B2i32(uint32(d-131072) < 42720)|base.B2i32(uint32(d-126635) < uint32(gh))))|(base.B2i32(uint32(d-126629) < 5)|base.B2i32(uint32(d-126625) < 3)|(base.B2i32(uint32(d-126603) < uint32(gh))|base.B2i32(uint32(d-126592) < 10))|(base.B2i32(d == 126590)|base.B2i32(uint32(d-126585) < uint32(gi))|(base.B2i32(H == 126580)|base.B2i32(uint32(d-126572) < 7))))|(base.B2i32(d == 126564)|base.B2i32(uint32(d-126567) < uint32(gi))) != 0 {
		goto e
	}
	if uint32(d-126561) < 2 {
		goto h
	}
	cF = base.B2i32(uint32(d-201552) < 8490)
	goto ak
ch:
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mq = mp | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mq)
	n = 0
	goto b
ca:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 109
	h = aj
	goto a
b9:
	cI = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cI
	gp = 86
	if uint32(k) <= uint32(cI) {
		g = gp
		h = aj
		goto a
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if mu != 61 {
		g = gp
		h = aj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	g = 85
	h = aj
	goto a
cs:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 111
	h = bp
	goto a
b8:
	if gr == 18 {
		goto cs
	}
	g = gq
	h = bp
	goto a
b4:
	mw = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	gU = mw
	goto b7
b5:
	if base.B2i32(uint32(c-69891) < 36)|base.B2i32(uint32(c-69840) < 25)|(base.B2i32(c == 69749)|base.B2i32(uint32(c-69763) < 45))|(base.B2i32(uint32(c-69745) < 2)|base.B2i32(uint32(c-69635) < 53)|(base.B2i32(uint32(c-69600) < 23)|base.B2i32(uint32(c-69552) < 21)))|(base.B2i32(uint32(c-69488) < 18)|base.B2i32(uint32(c-69424) < 22)|(base.B2i32(c == 69415)|base.B2i32(uint32(c-69376) < 29))|base.B2i32(uint32(c-69314) < 6)) != 0 {
		goto f
	}
	z = c & -2
	gs = 28
	if base.B2i32(z == 69296)|base.B2i32(uint32(c-69248) < 42)|(base.B2i32(uint32(c-68975) < 23)|base.B2i32(uint32(c-68938) < uint32(gs)))|(base.B2i32(uint32(c-68864) < 36)|base.B2i32(uint32(c&-65-68736) < 51)|(base.B2i32(uint32(c-68608) < 73)|base.B2i32(uint32(c-68480) < 18)))|(base.B2i32(uint32(c-68448) < 19)|base.B2i32(uint32(c-68416) < 22)|(base.B2i32(uint32(c-68352) < 54)|base.B2i32(uint32(c-68297) < uint32(gs)))) != 0 {
		goto f
	}
	bq = c & -8
	cK = 29
	if base.B2i32(bq == 68288)|base.B2i32(uint32(c-68224) < uint32(cK))|(base.B2i32(uint32(c-68192) < uint32(cK))|base.B2i32(uint32(c-68121) < uint32(cK)))|base.B2i32(uint32(c-68117) < 3) != 0 {
		goto f
	}
	I = c & -4
	cL = 26
	gt = 22
	gu = 19
	gv = 23
	gw = 2
	gx = 6
	gy = 52
	gz = 7
	cM = 15
	gA = 11
	cN = 36
	gB = 30
	if base.B2i32(I == 68112)|base.B2i32(c == 68096)|(base.B2i32(z == 68030)|base.B2i32(uint32(c-67968) < 56))|(base.B2i32(uint32(c-67904) < uint32(cL))|base.B2i32(uint32(c-67872) < uint32(cL))|(base.B2i32(z == 67828)|base.B2i32(uint32(c-67840) < uint32(gt))))|(base.B2i32(uint32(c-67808) < uint32(gu))|base.B2i32(uint32(c-67712) < 31)|(base.B2i32(uint32(c-67680) < uint32(gv))|base.B2i32(uint32(c-67647) < uint32(gv)))|(base.B2i32(c == 67644)|base.B2i32(uint32(c-67639) < uint32(gw))|(base.B2i32(c == 67592)|base.B2i32(uint32(c-67594) < 44))))|(base.B2i32(uint32(c-67584) < uint32(gx))|base.B2i32(uint32(c-67506) < 9)|(base.B2i32(uint32(c-67463) < 42)|base.B2i32(uint32(c-67456) < uint32(gx)))|(base.B2i32(bq == 67424)|base.B2i32(uint32(c-67392) < uint32(gt))|(base.B2i32(uint32(c-67072) < 311)|base.B2i32(uint32(c-67008) < uint32(gy))))|(base.B2i32(uint32(c-67003) < uint32(gw))|base.B2i32(uint32(c-66995) < uint32(gz))|(base.B2i32(uint32(c-66979) < uint32(cM))|base.B2i32(uint32(c-66967) < uint32(gA)))|(base.B2i32(z == 66964)|base.B2i32(uint32(c-66956) < uint32(gz))|(base.B2i32(uint32(c-66940) < uint32(cM))|base.B2i32(uint32(c-66928) < uint32(gA))))))|(base.B2i32(uint32(c-66864) < uint32(gy))|base.B2i32(uint32(c-66816) < 40)|(base.B2i32(uint32(c-66776) < uint32(cN))|base.B2i32(uint32(c-66736) < uint32(cN)))|(base.B2i32(uint32(c-66560) < 158)|base.B2i32(uint32(c-66513) < 5)|(base.B2i32(bq == 66504)|base.B2i32(uint32(c-66464) < uint32(cN))))|(base.B2i32(uint32(c-66432) < uint32(gB))|base.B2i32(uint32(c-66384) < 38)|(base.B2i32(c&-32 == 66304)|base.B2i32(uint32(c-66349) < uint32(gB)))|(base.B2i32(uint32(c-66208) < 49)|base.B2i32(uint32(c-66176) < 29)|(base.B2i32(uint32(c-65856) < 53)|base.B2i32(uint32(c-65664) < 123))))|(base.B2i32(uint32(c-65616) < 14)|base.B2i32(uint32(c-65599) < uint32(cM))|(base.B2i32(z == 65596)|base.B2i32(uint32(c-65576) < uint32(gu)))|(base.B2i32(uint32(c-65536) < 12)|base.B2i32(uint32(c-65549) < uint32(cL))))) != 0 {
		goto f
	}
	switch c - 69956 {
	case 0, 3:
		goto i
	default:
	}
	if base.B2i32(uint32(c-70081) < 4)|base.B2i32(uint32(c-70019) < 48)|(base.B2i32(c == 70006)|base.B2i32(uint32(c-69968) < 35)) != 0 {
		goto f
	}
	switch c - 70106 {
	case 0, 2:
		goto i
	default:
	}
	gC = 7
	gD = 2
	if base.B2i32(z == 70450)|base.B2i32(uint32(c-70453) < 5)|(base.B2i32(uint32(c-70442) < uint32(gC))|base.B2i32(uint32(c-70419) < 22))|(base.B2i32(uint32(c-70415) < uint32(gD))|base.B2i32(uint32(c-70405) < 8)|(base.B2i32(uint32(c-70320) < 47)|base.B2i32(uint32(c-70303) < 10)))|(base.B2i32(uint32(c-70287) < 15)|base.B2i32(uint32(c-70282) < 4)|(base.B2i32(c == 70280)|base.B2i32(uint32(c-70272) < uint32(gC)))|(base.B2i32(uint32(c-70207) < uint32(gD))|base.B2i32(uint32(c-70144) < 18)|base.B2i32(uint32(c-70163) < 25))) != 0 {
		goto f
	}
	gE = c - 70461
	if base.B2i32(gE == 0)|base.B2i32(gE == 19) != 0 {
		goto i
	}
	if base.B2i32(uint32(c-70493) < 5)|base.B2i32(uint32(c-70528) < 10) != 0 {
		goto f
	}
	switch c - 70539 {
	case 0, 3:
		goto i
	default:
	}
	if uint32(c-70544) < 38 {
		goto f
	}
	gF = c - 70583
	gG = 0
	gH = 8
	gI = 48
	if base.B2i32(base.B2i32(28 < uint32(gF))|base.B2i32(int32(1)<<(uint(gF)%32)&335544321 == gG) == gG)|base.B2i32(uint32(c-71960) < 24)|(base.B2i32(uint32(c-71957) < 2)|base.B2i32(uint32(c-71948) < uint32(gH)))|(base.B2i32(c == 71945)|base.B2i32(uint32(c-71935) < uint32(gH))|(base.B2i32(uint32(c-71840) < 64)|base.B2i32(uint32(c-71680) < 44)))|(base.B2i32(uint32(c-71488) < 7)|base.B2i32(uint32(c-71424) < 27)|(base.B2i32(c == 71352)|base.B2i32(uint32(c-71296) < 43))|(base.B2i32(c == 71236)|base.B2i32(uint32(c-71168) < uint32(gI))|(base.B2i32(I == 71128)|base.B2i32(uint32(c-71040) < 47))))|(base.B2i32(c == 70855)|base.B2i32(z == 70852)|(base.B2i32(uint32(c-70784) < uint32(gI))|base.B2i32(uint32(c-70751) < 3))|(base.B2i32(uint32(c-70656) < 53)|base.B2i32(uint32(c-70727) < 4))) != 0 {
		goto f
	}
	switch c - 71999 {
	case 0, 2:
		goto i
	default:
	}
	if base.B2i32(bq == 72096)|base.B2i32(uint32(c-72106) < 39) != 0 {
		goto f
	}
	switch c - 72161 {
	case 0, 2:
		goto i
	case 1:
		goto al
	default:
	}
	if c != 72192 {
		goto al
	}
f:
	cS = 1
am:
	if cS != 0 {
		goto D
	}
	goto ab
i:
	cS = 1
	goto am
al:
	aL = 2
	S = 7
	cO = 5
	gJ = 3
	aa = 31
	aM = 30
	gK = 28
	gL = 44
	gM = 45
	cP = 6
	gN = 8
	T = 25
	cQ = 4
	gO = 9
	cR = 13
	gP = 32
	gQ = 19
	if base.B2i32(c == 72250)|base.B2i32(uint32(c-72203) < 40)|(base.B2i32(c == 72272)|base.B2i32(uint32(c-126497) < uint32(aL)))|(base.B2i32(I == 126464)|base.B2i32(uint32(c-126469) < 27)|(base.B2i32(c == 125259)|base.B2i32(uint32(c-125184) < 68)))|(base.B2i32(uint32(c-124928) < 197)|base.B2i32(uint32(c-124912) < 15)|(base.B2i32(I == 124904)|base.B2i32(uint32(c-124909) < uint32(aL)))|(base.B2i32(z == 124670)|base.B2i32(uint32(c-124896) < uint32(S))|(base.B2i32(uint32(c-124656) < uint32(cO))|base.B2i32(uint32(c-124647) < uint32(S)))))|(base.B2i32(z == 124644)|base.B2i32(uint32(c-124640) < uint32(gJ))|(base.B2i32(c == 124400)|base.B2i32(uint32(c-124608) < uint32(aa)))|(base.B2i32(uint32(c-124368) < uint32(aM))|base.B2i32(uint32(c-124112) < uint32(gK))|(base.B2i32(uint32(c-123584) < uint32(gL))|base.B2i32(uint32(c-123536) < uint32(aM))))|(base.B2i32(c == 123214)|base.B2i32(uint32(c-123191) < uint32(S))|(base.B2i32(uint32(c-123136) < uint32(gM))|base.B2i32(uint32(c-122928) < 62))|(base.B2i32(uint32(c-122661) < uint32(cP))|base.B2i32(uint32(c-122624) < uint32(aa))|(base.B2i32(uint32(c-120772) < uint32(gN))|base.B2i32(uint32(c-120746) < uint32(T))))))|(base.B2i32(uint32(c-120714) < uint32(aa))|base.B2i32(uint32(c-120688) < uint32(T))|(base.B2i32(uint32(c-120656) < uint32(aa))|base.B2i32(uint32(c-120630) < uint32(T)))|(base.B2i32(uint32(c-120598) < uint32(aa))|base.B2i32(uint32(c-120572) < uint32(T))|(base.B2i32(uint32(c-120540) < uint32(aa))|base.B2i32(uint32(c-120514) < uint32(T))))|(base.B2i32(uint32(c-120488) < uint32(T))|base.B2i32(uint32(c-120146) < 340)|(base.B2i32(c == 120134)|base.B2i32(uint32(c-120138) < uint32(S)))|(base.B2i32(uint32(c-120128) < uint32(cO))|base.B2i32(uint32(c-120123) < uint32(cQ))|(base.B2i32(uint32(c-120094) < uint32(gK))|base.B2i32(uint32(c-120086) < uint32(S)))))|(base.B2i32(uint32(c-120077) < uint32(gN))|base.B2i32(uint32(c-120071) < uint32(cQ))|(base.B2i32(uint32(c-120005) < 65)|base.B2i32(uint32(c-119997) < uint32(S)))|(base.B2i32(c == 119995)|base.B2i32(uint32(c-119982) < 12)|(base.B2i32(uint32(c-119977) < uint32(cQ))|base.B2i32(uint32(c-119973) < uint32(aL))))|(base.B2i32(c == 119970)|base.B2i32(z == 119966)|(base.B2i32(uint32(c-119894) < 71)|base.B2i32(uint32(c-119808) < 85))|(base.B2i32(uint32(c-113808) < 10)|base.B2i32(uint32(c-113792) < uint32(gO))|(base.B2i32(uint32(c-113776) < uint32(cR))|base.B2i32(uint32(c-113664) < 107))))))|(base.B2i32(I == 110948)|base.B2i32(uint32(c-110960) < 396)|(base.B2i32(c == 110933)|base.B2i32(uint32(c-110928) < uint32(gJ)))|(base.B2i32(c == 110898)|base.B2i32(uint32(c-110592) < 291)|(base.B2i32(uint32(c-110589) < uint32(aL))|base.B2i32(uint32(c-110581) < uint32(S))))|(base.B2i32(I == 110576)|base.B2i32(uint32(c-101760) < 115)|(base.B2i32(uint32(c-101631) < uint32(gP))|base.B2i32(uint32(c-94208) < 7382))|(base.B2i32(c == 94179)|base.B2i32(uint32(c-94194) < uint32(cO))|(base.B2i32(z == 94176)|base.B2i32(uint32(c-94099) < uint32(cR)))))|(base.B2i32(c == 94032)|base.B2i32(uint32(c-93952) < 75)|(base.B2i32(uint32(c-93883) < uint32(T))|base.B2i32(uint32(c-93856) < uint32(T)))|(base.B2i32(c&-64 == 93760)|base.B2i32(uint32(c-93504) < uint32(gM))|(base.B2i32(uint32(c-93053) < uint32(gQ))|base.B2i32(uint32(c-93027) < 21)))|(base.B2i32(I == 92992)|base.B2i32(uint32(c-92928) < 48)|(base.B2i32(uint32(c-92880) < uint32(aM))|base.B2i32(uint32(c-92784) < 79))|(base.B2i32(uint32(c-92736) < uint32(aa))|base.B2i32(uint32(c-92160) < 569)|(base.B2i32(uint32(c-90368) < uint32(aM))|base.B2i32(uint32(c-82944) < 583)))))|(base.B2i32(uint32(c-78944) < 3995)|base.B2i32(uint32(c-78913) < uint32(cP))|(base.B2i32(uint32(c-77824) < 1072)|base.B2i32(uint32(c-77712) < 97))|(base.B2i32(uint32(c-74880) < 196)|base.B2i32(uint32(c-74752) < 111)|(base.B2i32(c == 73648)|base.B2i32(uint32(c-73728) < 922)))|(base.B2i32(uint32(c-73490) < 34)|base.B2i32(uint32(c-73476) < uint32(cR))|(base.B2i32(c == 73474)|base.B2i32(uint32(c-73440) < uint32(gQ)))|(base.B2i32(c == 73112)|base.B2i32(uint32(c-73136) < uint32(gL))|(base.B2i32(uint32(c-73066) < uint32(gP))|base.B2i32(uint32(c-73063) < uint32(aL)))))|(base.B2i32(c == 73030)|base.B2i32(uint32(c-73056) < uint32(cP))|(base.B2i32(z == 72968)|base.B2i32(uint32(c-72971) < 38))|(base.B2i32(uint32(c-72960) < uint32(S))|base.B2i32(uint32(c-72818) < uint32(aM))|(base.B2i32(c == 72768)|base.B2i32(uint32(c-72714) < 37)))|(base.B2i32(uint32(c-72704) < uint32(gO))|base.B2i32(uint32(c-72640) < 33)|(base.B2i32(c == 72349)|base.B2i32(uint32(c-72368) < 73))|base.B2i32(uint32(c-72284) < 46))))) != 0 {
		goto f
	}
	switch c - 126500 {
	case 0, 3:
		goto i
	default:
	}
	if base.B2i32(I == 126516)|base.B2i32(uint32(c-126505) < 10) != 0 {
		goto f
	}
	gR = c - 126521
	if base.B2i32(uint32(gR) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(gR))%64)))&1) != 0 {
		goto i
	}
	gS = 17
	gT = 4
	if base.B2i32(uint32(c-196608) < 4939)|base.B2i32(uint32(c-194560) < 542)|(base.B2i32(uint32(c-191472) < 622)|base.B2i32(uint32(c-183984) < 7473))|(base.B2i32(uint32(c-178208) < 5774)|base.B2i32(uint32(c-173824) < 4382)|(base.B2i32(uint32(c-131072) < 42720)|base.B2i32(uint32(c-126635) < uint32(gS))))|(base.B2i32(uint32(c-126629) < 5)|base.B2i32(uint32(c-126625) < 3)|(base.B2i32(uint32(c-126603) < uint32(gS))|base.B2i32(uint32(c-126592) < 10))|(base.B2i32(c == 126590)|base.B2i32(uint32(c-126585) < uint32(gT))|(base.B2i32(I == 126580)|base.B2i32(uint32(c-126572) < 7))))|(base.B2i32(c == 126564)|base.B2i32(uint32(c-126567) < uint32(gT))) != 0 {
		goto f
	}
	if uint32(c-126561) < 2 {
		goto i
	}
	cS = base.B2i32(uint32(c-201552) < 8490)
	goto am
b6:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	if mx == 0 {
		goto ab
	}
	goto D
b3:
	if gY != 124 {
		g = gX
		h = ak
		goto a
	}
	cU = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cU
	gZ = 80
	if uint32(k) <= uint32(cU) {
		g = gZ
		h = ak
		goto a
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if mE != 61 {
		g = gZ
		h = ak
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	g = 114
	h = ak
	goto a
b2:
	if g2 != 38 {
		g = g1
		h = al
		goto a
	}
	cW = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cW
	g3 = 81
	if uint32(k) <= uint32(cW) {
		g = g3
		h = al
		goto a
	}
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if mG != 61 {
		g = g3
		h = al
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	g = 115
	h = al
	goto a
ct:
	cZ = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cZ
	g5 = 79
	if uint32(k) <= uint32(cZ) {
		g = g5
		h = U
		goto a
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if mL != 61 {
		g = g5
		h = U
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	g = 113
	h = U
	goto a
bZ:
	if g4 == 17 {
		goto ct
	}
	g = cX
	h = U
	goto a
b0:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mJ = mI | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mJ)
	g = 10
	h = U
	goto a
b1:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	g = cX
	h = U
	goto a
bO:
	ad = j + r + (q ^ -1)
	goto E
bQ:
	ha = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ha
	dc = ha
	dd = g8
	goto bY
bR:
	*(*int64)(unsafe.Add(a, uint32(am))) = 0
	goto I
bS:
	mT = 1
	*(*uint8)(unsafe.Add(a, uint32(am)+4)) = uint8(mT)
	*(*int32)(unsafe.Add(a, uint32(am))) = aP
	goto I
bX:
	*(*int32)(unsafe.Add(a, uint32(am))) = bs
	mU = br + 1
	*(*uint8)(unsafe.Add(a, uint32(am)+4)) = uint8(mU)
	goto I
bT:
	br = 1
	c5 = 128
	c6 = hb
	c7 = 31
	goto Z
bU:
	br = 2
	c5 = 2048
	c6 = 1
	c7 = 15
	goto Z
bV:
	da = hh
	bs = c8
	db = hi
	goto aa
bW:
	da = c8
	bs = c9
	db = hk
	goto aa
bM:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if hp == 45 {
		goto cu
	}
	hH = j + r + (q ^ -1)
	if hp != 61 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 112
	h = hH
	goto a
cu:
	de = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = de
	m1 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(m1)+23)))
	if m2 != 1 {
		goto L
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	if m3&2|base.B2i32(uint32(k) <= uint32(de)) != 0 {
		goto L
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if m4 != 62 {
		goto L
	}
	df = i + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = df
	if uint32(k) <= uint32(df) {
		goto c
	}
	dg = df
	hq = k
cw:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	switch hr - 10 {
	case 0, 3:
		goto c
	default:
	}
	if 0 <= base.I32_extend8_s(hr) {
		goto cx
	}
	an = l + 40
	ht = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(hu) <= uint32(aQ) {
		goto cy
	}
	hv = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	aR = hv & 255
	if 0 <= hv {
		goto cz
	}
	hw = aR & 224
	if hw == 192 {
		goto cA
	}
	if aR&240 == 224 {
		goto cB
	}
	if aR&248 != 240 {
		goto p
	}
	bt = 3
	dh = 65536
	di = ht
	dj = 7
an:
	hx = aQ + 1
	if hu-hx < bt {
		goto p
	}
	hy = int32(*(*int8)(unsafe.Add(a, uint32(hx))))
	if -65 < hy {
		goto p
	}
	hz = aR & dj
	hA = hz << 6
	dk = hA | hy&63
	if hw == 192 {
		goto cC
	}
	hB = int32(*(*int8)(unsafe.Add(a, uint32(aQ)+2)))
	if -65 < hB {
		goto p
	}
	hC = dk << 6
	dl = hC | hB&63
	if di != 0 {
		goto cD
	}
	hD = int32(*(*int8)(unsafe.Add(a, uint32(aQ)+3)))
	if -65 < hD {
		goto p
	}
	hE = dl << 6
	dm = dl
	bu = hE | hD&63
	dn = hE
ao:
	if base.B2i32(dm&32736 == 864)|base.B2i32(1114111 < uint32(dn)) != 0 {
		goto p
	}
	if uint32(dh) <= uint32(bu) {
		goto cE
	}
p:
	*(*int64)(unsafe.Add(a, uint32(an))) = 0
M:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+44)))
	if hF == 0 {
		goto c
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if m7&-2 == 8232 {
		goto c
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	hG = m8 + hF
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hG
	m9 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	do = hG
	dp = m9
cF:
	if uint32(do) < uint32(dp) {
		dg = do
		hq = dp
		goto cw
	}
	goto c
L:
	g = 7
	h = j + r + (q ^ -1)
	goto a
cx:
	hs = dg + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hs
	do = hs
	dp = hq
	goto cF
cy:
	*(*int64)(unsafe.Add(a, uint32(an))) = 0
	goto M
cz:
	m5 = 1
	*(*uint8)(unsafe.Add(a, uint32(an)+4)) = uint8(m5)
	*(*int32)(unsafe.Add(a, uint32(an))) = aR
	goto M
cE:
	*(*int32)(unsafe.Add(a, uint32(an))) = bu
	m6 = bt + 1
	*(*uint8)(unsafe.Add(a, uint32(an)+4)) = uint8(m6)
	goto M
cA:
	bt = 1
	dh = 128
	di = ht
	dj = 31
	goto an
cB:
	bt = 2
	dh = 2048
	di = 1
	dj = 15
	goto an
cC:
	dm = hz
	bu = dk
	dn = hA
	goto ao
cD:
	dm = dk
	bu = dl
	dn = hC
	goto ao
cv:
	g = 100
	h = hH
	goto a
cG:
	dY = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dY
	if uint32(dY) < uint32(k) {
		goto cH
	}
cI:
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	jz = 1
	o4 = o3 | jz
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(o4)
	jA = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 302, jA, jz)
	a = m.M
	e = m.StepsLeft
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	o6 = o5 | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(o6)
	n = jA
	goto b
cJ:
	if hJ != 61 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 123
	h = dD
	goto a
X:
	J = 0
	nm = m.G0
	v = nm - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = l0
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(h7) < uint32(h8) {
		goto cL
	}
cM:
	bH = l0 - 184
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	js = 1
	oF = oE | js
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(oF)
	m.StepsLeft = e - 1
	Fn11114(m, l0, 303, 0, js)
	a = m.M
	e = m.StepsLeft
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	oH = oG | 4
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(oH)
	E = J
j:
	m.G0 = v + 32
	n = E
	goto b
cN:
	dD = j + r + (q ^ -1)
	if l2 != 1 {
		goto cJ
	}
	h6 = dD
	goto X
bL:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch hJ - 42 {
	case 0:
		goto cG
	default:
		goto cN
	case 5:
	}
	dr = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dr
	if uint32(k) <= uint32(dr) {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	ds = base.B2i32(hK == 64)
	hL = 0
	if base.B2i32(ds == hL)&base.B2i32(hK != 35) == hL {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dr
ap:
	hM = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(hN) <= uint32(hM) {
		goto c
	}
	dt = hM
	hO = hN
cQ:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	switch hP - 10 {
	case 0, 3:
		goto c
	default:
	}
	if 0 <= base.I32_extend8_s(hP) {
		goto cR
	}
	ao = l + 40
	hR = 0
	aS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hS = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(hS) <= uint32(aS) {
		goto cS
	}
	hT = int32(*(*int8)(unsafe.Add(a, uint32(aS))))
	aT = hT & 255
	if 0 <= hT {
		goto cT
	}
	hU = aT & 224
	if hU == 192 {
		goto cU
	}
	if aT&240 == 224 {
		goto cV
	}
	if aT&248 != 240 {
		goto q
	}
	bv = 3
	du = 65536
	dv = hR
	dw = 7
aq:
	hV = aS + 1
	if hS-hV < bv {
		goto q
	}
	hW = int32(*(*int8)(unsafe.Add(a, uint32(hV))))
	if -65 < hW {
		goto q
	}
	hX = aT & dw
	hY = hX << 6
	dx = hY | hW&63
	if hU == 192 {
		goto cW
	}
	hZ = int32(*(*int8)(unsafe.Add(a, uint32(aS)+2)))
	if -65 < hZ {
		goto q
	}
	h0 = dx << 6
	dy = h0 | hZ&63
	if dv != 0 {
		goto cX
	}
	h1 = int32(*(*int8)(unsafe.Add(a, uint32(aS)+3)))
	if -65 < h1 {
		goto q
	}
	h2 = dy << 6
	dz = dy
	bw = h2 | h1&63
	dA = h2
ar:
	if base.B2i32(dz&32736 == 864)|base.B2i32(1114111 < uint32(dA)) != 0 {
		goto q
	}
	if uint32(du) <= uint32(bw) {
		goto cY
	}
q:
	*(*int64)(unsafe.Add(a, uint32(ao))) = 0
N:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+44)))
	if h3 == 0 {
		goto c
	}
	nj = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if nj&-2 == 8232 {
		goto c
	}
	nk = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h4 = nk + h3
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = h4
	nl = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	dB = h4
	dC = nl
cZ:
	if uint32(dB) < uint32(dC) {
		dt = dB
		hO = dC
		goto cQ
	}
	goto c
cO:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	nc = nb | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(nc)
	goto ap
cP:
	m.StepsLeft = e - 1
	nd = Fn3327(m, l0, 0, ds, 25397348, 11, 8556395, eG)
	a = m.M
	e = m.StepsLeft
	if nd != 0 {
		goto c0
	}
c1:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	ng = nf | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(ng)
	n = 0
	goto b
c0:
	m.StepsLeft = e - 1
	ne = Fn3327(m, l0, 0, ds, 25397360, 18, 8556378, eF)
	a = m.M
	e = m.StepsLeft
	if ne != 0 {
		goto ap
	}
	goto c1
cR:
	hQ = dt + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hQ
	dB = hQ
	dC = hO
	goto cZ
cS:
	*(*int64)(unsafe.Add(a, uint32(ao))) = 0
	goto N
cT:
	nh = 1
	*(*uint8)(unsafe.Add(a, uint32(ao)+4)) = uint8(nh)
	*(*int32)(unsafe.Add(a, uint32(ao))) = aT
	goto N
cY:
	*(*int32)(unsafe.Add(a, uint32(ao))) = bw
	ni = bv + 1
	*(*uint8)(unsafe.Add(a, uint32(ao)+4)) = uint8(ni)
	goto N
cU:
	bv = 1
	du = 128
	dv = hR
	dw = 31
	goto aq
cV:
	bv = 2
	du = 2048
	dv = 1
	dw = 15
	goto aq
cW:
	dz = hX
	bw = dx
	dA = hY
	goto ar
cX:
	dz = dx
	bw = dy
	dA = h0
	goto ar
c2:
	jt = l0 - 184
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(jt))))
	oJ = oI | 4
	*(*uint8)(unsafe.Add(a, uint32(jt))) = uint8(oJ)
	E = J
	goto j
cL:
	p = l0 + 8
	aU = J
	aV = h7
	dE = h8
c3:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aV + 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	h9 = base.I32_extend8_s(aW)
	if h9 < 0 {
		goto c4
	}
	switch aW - 91 {
	case 0:
		dQ = 1
		dR = aW
		goto O
	case 1:
		goto c5
	case 2:
		goto c6
	default:
	}
	if (base.B2i32(h9 != 47)|aU)&1 != 0 {
		dP = aW
		i7 = aV
		goto as
	}
	iR = 0
	iS = aV + 1
	if uint32(iS) < uint32(dE) {
		goto c7
	}
	iZ = iR
c8:
	dN = l0 - 948
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+764)))
	i0 = oj | 1
	*(*uint8)(unsafe.Add(a, uint32(dN)+764)) = uint8(i0)
	i1 = i0
	i2 = iZ
	a0 = dN
c9:
	ok = i1 | 2
	*(*uint8)(unsafe.Add(a, uint32(a0)+764)) = uint8(ok)
	i3 = 1
	ol = *(*int32)(unsafe.Add(a, uint32(a0)+752))
	i4 = (ol + i3) & 3
	*(*int32)(unsafe.Add(a, uint32(a0)+752)) = i4
	dO = a0 + i4<<5
	i5 = 24
	*(*uint8)(unsafe.Add(a, uint32(dO)+624)) = uint8(i5)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(i5)
	om = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	on = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	oo = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*uint8)(unsafe.Add(a, uint32(dO)+640)) = uint8(i2)
	*(*int64)(unsafe.Add(a, uint32(dO)+628)) = base.I64_extend_i32_u(h6) | base.I64_extend_i32_u(om+(oo-on))<<32
	E = i3
	goto j
P:
	jq = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(jq) < uint32(jr) {
		aU = dX
		aV = jq
		dE = jr
		goto c3
	}
	goto cM
c4:
	ia = 0
	nn = m.G0
	K = nn - 16
	m.G0 = K
	t = *(*int32)(unsafe.Add(a, uint32(v+28)))
	m.StepsLeft = e - 1
	no = Fn3302(m, t+4, aW, K+8)
	a = m.M
	e = m.StepsLeft
	if no == ia {
		ap = ia
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if aX&-2 == 8232 {
		goto da
	}
	ic = t + 8
	id = aX - 1114112
	if uint32(id) <= 4293918719 {
		goto db
	}
	nq = int32(uint32(aX)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(K)+14)) = uint16(nq)
	ie = aX&1023 | -9216
	ig = K + 12
dc:
	*(*uint16)(unsafe.Add(a, uint32(ig))) = uint16(ie)
	ih = *(*int32)(unsafe.Add(a, uint32(t)+16))
	nr = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if ih == nr {
		goto dd
	}
	ii = ih
de:
	bx = 1
	nu = *(*int32)(unsafe.Add(a, uint32(t)+12))
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(K)+14)))
	*(*uint16)(unsafe.Add(a, uint32(nu+ii<<(uint(bx)%32)))) = uint16(nv)
	nw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dF = nw + bx
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = dF
	if uint32(id) < 4293918720 {
		ap = bx
		goto w
	}
	nx = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if nx == dF {
		goto df
	}
	ij = dF
dg:
	nA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ik = 1
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(K)+12)))
	*(*uint16)(unsafe.Add(a, uint32(nA+ij<<(uint(ik)%32)))) = uint16(nB)
	nC = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = nC + ik
	ap = bx
w:
	m.G0 = K + 16
	if ap != 0 {
		dX = aU
		goto P
	}
	il = l0 - 184
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(il))))
	nE = nD | 4
	*(*uint8)(unsafe.Add(a, uint32(il))) = uint8(nE)
	E = J
	goto j
da:
	np = *(*int32)(unsafe.Add(a, uint32(t)+104))
	*(*int32)(unsafe.Add(a, uint32(t)+104)) = np - 3
	ib = 0
	m.StepsLeft = e - 1
	Fn2644(m, t, 303, ib)
	a = m.M
	e = m.StepsLeft
	ap = ib
	goto w
db:
	ie = aX
	ig = K + 14
	goto dc
dd:
	m.StepsLeft = e - 1
	ns = Fn2167(m, ic, 1)
	a = m.M
	e = m.StepsLeft
	if ns != 0 {
		nt = *(*int32)(unsafe.Add(a, uint32(t)+16))
		ii = nt
		goto de
	}
	ap = 0
	goto w
df:
	m.StepsLeft = e - 1
	ny = Fn2167(m, ic, 1)
	a = m.M
	e = m.StepsLeft
	if ny != 0 {
		nz = *(*int32)(unsafe.Add(a, uint32(t)+16))
		ij = nz
		goto dg
	}
	ap = 0
	goto w
O:
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ot = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i9 == ot {
		goto dh
	}
	jo = i9
di:
	oC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jp = 1
	*(*uint16)(unsafe.Add(a, uint32(oC+jo<<(uint(jp)%32)))) = uint16(dR)
	oD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = oD + jp
	dX = dQ
	goto P
as:
	switch dP - 10 {
	case 0, 3:
		goto dj
	default:
		dQ = aU
		dR = dP
		goto O
	}
c6:
	dQ = 0
	dR = 93
	goto O
dk:
	i6 = l0 - 184
	op = int32(*(*uint8)(unsafe.Add(a, uint32(i6))))
	oq = op | 4
	*(*uint8)(unsafe.Add(a, uint32(i6))) = uint8(oq)
	E = J
	goto j
c5:
	im = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if im == nF {
		goto dl
	}
	iB = im
dm:
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	iC = 1
	nP = 92
	*(*uint16)(unsafe.Add(a, uint32(nO+iB<<(uint(iC)%32)))) = uint16(nP)
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = nQ + iC
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	nR = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(nR) <= uint32(bA) {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bA + 1
	iE = int32(*(*int8)(unsafe.Add(a, uint32(bA))))
	iF = iE & 255
	if 0 <= iE {
		dP = iF
		i7 = bA
		goto as
	}
	iG = 0
	nW = m.G0
	L = nW - 16
	m.G0 = L
	u = *(*int32)(unsafe.Add(a, uint32(v+28)))
	m.StepsLeft = e - 1
	nX = Fn3302(m, u+4, iF, L+8)
	a = m.M
	e = m.StepsLeft
	if nX == iG {
		ar = iG
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if aZ&-2 == 8232 {
		goto do
	}
	iI = u + 8
	iJ = aZ - 1114112
	if uint32(iJ) <= 4293918719 {
		goto dp
	}
	nZ = int32(uint32(aZ)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(L)+14)) = uint16(nZ)
	iK = aZ&1023 | -9216
	iL = L + 12
dq:
	*(*uint16)(unsafe.Add(a, uint32(iL))) = uint16(iK)
	iM = *(*int32)(unsafe.Add(a, uint32(u)+16))
	n0 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if iM == n0 {
		goto dr
	}
	iN = iM
ds:
	bC = 1
	n3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	n4 = int32(*(*uint16)(unsafe.Add(a, uint32(L)+14)))
	*(*uint16)(unsafe.Add(a, uint32(n3+iN<<(uint(bC)%32)))) = uint16(n4)
	n5 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dL = n5 + bC
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = dL
	if uint32(iJ) < 4293918720 {
		ar = bC
		goto x
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if n6 == dL {
		goto dt
	}
	iO = dL
du:
	n9 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	iP = 1
	oa = int32(*(*uint16)(unsafe.Add(a, uint32(L)+12)))
	*(*uint16)(unsafe.Add(a, uint32(n9+iO<<(uint(iP)%32)))) = uint16(oa)
	ob = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ob + iP
	ar = bC
x:
	m.G0 = L + 16
	if ar != 0 {
		dX = aU
		goto P
	}
	iQ = l0 - 184
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	od = oc | 4
	*(*uint8)(unsafe.Add(a, uint32(iQ))) = uint8(od)
	E = J
	goto j
dl:
	aY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aY == l0+24 {
		goto dv
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if by == 0 {
		goto dw
	}
	if 536870911 < uint32(by) {
		goto dx
	}
	bz = 1
	in = by << 2
	aq = by<<(uint(bz)%32) | base.B2i32(uint32(bz) < uint32(bz<<(uint(0-base.I32_clz(in-bz))%32)-in))
at:
	if l0+24 == aY {
		goto dy
	}
	iu = 1
	iv = aq << (uint(iu) % 32)
	m.StepsLeft = e - 1
	iw = Fn1064(m, aY, iv)
	a = m.M
	e = m.StepsLeft
	if iw != 0 {
		iz = iw
		goto au
	}
	dK = *(*int32)(unsafe.Add(a, uint32(p)))
	if dK&1 == 0 {
		goto dz
	}
	ix = dK & -2
	nM = *(*int32)(unsafe.Add(a, uint32(ix)+112))
	m.StepsLeft = e - 1
	iy = Fn5610(m, nM, 2, iv, aY, ix)
	a = m.M
	e = m.StepsLeft
	if iy != 0 {
		iz = iy
		goto au
	}
	ab = 0
r:
	if ab == 0 {
		goto dk
	}
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iB = nN
	goto dm
dx:
	dG = *(*int32)(unsafe.Add(a, uint32(p)))
	if dG&1 != 0 {
		goto dA
	}
	nG = 1
	*(*uint8)(unsafe.Add(a, uint32(dG)+74)) = uint8(nG)
	ab = 0
	goto r
dv:
	aq = 64
	goto at
dw:
	aq = 1
	goto at
dA:
	m.StepsLeft = e - 1
	Fn6732(m, dG&-2)
	a = m.M
	e = m.StepsLeft
	ab = 0
	goto r
av:
	ab = iA
	goto r
dy:
	io = aq << 1
	m.StepsLeft = e - 1
	ip = Fn1061(m, io)
	a = m.M
	e = m.StepsLeft
	if ip == 0 {
		goto dB
	}
	is = aY
	dJ = ip
dC:
	nK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	it = nK << 1
	if it != 0 {
		goto dD
	}
dE:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = dJ
	ab = 1
	goto r
dB:
	dH = *(*int32)(unsafe.Add(a, uint32(p)))
	if dH&1 == 0 {
		goto dF
	}
	iq = dH & -2
	nI = *(*int32)(unsafe.Add(a, uint32(iq)+112))
	dI = 0
	m.StepsLeft = e - 1
	ir = Fn5610(m, nI, dI, io, dI, iq)
	a = m.M
	e = m.StepsLeft
	if ir == dI {
		iA = 0
		goto av
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	is = nJ
	dJ = ir
	goto dC
dF:
	nH = 1
	*(*uint8)(unsafe.Add(a, uint32(dH)+73)) = uint8(nH)
	ab = 0
	goto r
dD:
	base.MemoryCopy(m, dJ, is, it)
	goto dE
au:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = iz
	iA = iu
	goto av
dz:
	nL = 1
	*(*uint8)(unsafe.Add(a, uint32(dK)+73)) = uint8(nL)
	ab = 0
	goto r
dn:
	bB = l0 - 184
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	iD = 1
	nT = nS | iD
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(nT)
	m.StepsLeft = e - 1
	Fn11114(m, l0, 303, 0, iD)
	a = m.M
	e = m.StepsLeft
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	nV = nU | 4
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(nV)
	E = J
	goto j
do:
	nY = *(*int32)(unsafe.Add(a, uint32(u)+104))
	*(*int32)(unsafe.Add(a, uint32(u)+104)) = nY - 3
	iH = 0
	m.StepsLeft = e - 1
	Fn2644(m, u, 303, iH)
	a = m.M
	e = m.StepsLeft
	ar = iH
	goto x
dp:
	iK = aZ
	iL = L + 14
	goto dq
dr:
	m.StepsLeft = e - 1
	n1 = Fn2167(m, iI, 1)
	a = m.M
	e = m.StepsLeft
	if n1 != 0 {
		n2 = *(*int32)(unsafe.Add(a, uint32(u)+16))
		iN = n2
		goto ds
	}
	ar = 0
	goto x
dt:
	m.StepsLeft = e - 1
	n7 = Fn2167(m, iI, 1)
	a = m.M
	e = m.StepsLeft
	if n7 != 0 {
		n8 = *(*int32)(unsafe.Add(a, uint32(u)+16))
		iO = n8
		goto du
	}
	ar = 0
	goto x
c7:
	as = iS
	at = iR
dG:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	V = 1
	dM = as + V
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dM
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	switch bD - 100 {
	case 0:
		D = 64
		W = V
		goto l
	default:
	case 3:
		goto dH
	case 5:
		goto dI
	case 9:
		goto dJ
	case 15:
		goto dK
	case 17:
		goto dL
	case 18:
		goto dM
	case 21:
		goto dN
	}
	if uint32((bD&223-65)&255) < 26 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = as
	iV = l0 - 948
	og = int32(*(*uint8)(unsafe.Add(a, uint32(iV)+764)))
	i1 = og
	i2 = at
	a0 = iV
	goto c9
dO:
	iZ = iY
	goto c8
dP:
	iY = at | D
	if dM != dE {
		as = dM
		at = iY
		goto dG
	}
	goto dO
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = as
	iW = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+27)) = uint8(iW)
	*(*uint8)(unsafe.Add(a, uint32(v)+26)) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(v))) = v + 26
	m.StepsLeft = e - 1
	Fn11114(m, l0, 22, v, 1)
	a = m.M
	e = m.StepsLeft
	iX = l0 - 184
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	oi = oh | 4
	*(*uint8)(unsafe.Add(a, uint32(iX))) = uint8(oi)
	E = iW
	goto j
l:
	if at&D != 0 {
		goto aw
	}
	bE = 0
	if base.B2i32(base.B2i32(W == bE)&int32(uint32(at)>>4) == bE)&(base.B2i32(D&16 == bE)|base.B2i32(bE <= base.I32_extend8_s(at))) != 0 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = as
	iT = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+27)) = uint8(iT)
	*(*uint8)(unsafe.Add(a, uint32(v)+26)) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = v + 26
	m.StepsLeft = e - 1
	Fn11114(m, l0, 22, v+16, 1)
	a = m.M
	e = m.StepsLeft
	iU = l0 - 184
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(iU))))
	of = oe | 4
	*(*uint8)(unsafe.Add(a, uint32(iU))) = uint8(of)
	E = iT
	goto j
dH:
	D = 2
	W = V
	goto l
dN:
	D = 8
	W = V
	goto l
dM:
	D = 128
	W = 0
	goto l
dL:
	D = 16
	W = V
	goto l
dK:
	D = 32
	W = V
	goto l
dJ:
	D = 4
	W = V
	goto l
dI:
	D = 1
	W = V
	goto l
dj:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i7
	m.StepsLeft = e - 1
	Fn11114(m, l0, 303, 0, 1)
	a = m.M
	e = m.StepsLeft
	i8 = l0 - 184
	or = int32(*(*uint8)(unsafe.Add(a, uint32(i8))))
	os = or | 4
	*(*uint8)(unsafe.Add(a, uint32(i8))) = uint8(os)
	E = J
	goto j
dh:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a1 == l0+24 {
		goto dQ
	}
	bF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bF == 0 {
		goto dR
	}
	if 536870911 < uint32(bF) {
		goto dS
	}
	bG = 1
	ja = bF << 2
	au = bF<<(uint(bG)%32) | base.B2i32(uint32(bG) < uint32(bG<<(uint(0-base.I32_clz(ja-bG))%32)-ja))
ax:
	if l0+24 == a1 {
		goto dT
	}
	jh = 1
	ji = au << (uint(jh) % 32)
	m.StepsLeft = e - 1
	jj = Fn1064(m, a1, ji)
	a = m.M
	e = m.StepsLeft
	if jj != 0 {
		jm = jj
		goto ay
	}
	dW = *(*int32)(unsafe.Add(a, uint32(p)))
	if dW&1 == 0 {
		goto dU
	}
	jk = dW & -2
	oA = *(*int32)(unsafe.Add(a, uint32(jk)+112))
	m.StepsLeft = e - 1
	jl = Fn5610(m, oA, 2, ji, a1, jk)
	a = m.M
	e = m.StepsLeft
	if jl != 0 {
		jm = jl
		goto ay
	}
	ac = 0
s:
	if ac == 0 {
		goto c2
	}
	oB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jo = oB
	goto di
dS:
	dS = *(*int32)(unsafe.Add(a, uint32(p)))
	if dS&1 != 0 {
		goto dV
	}
	ou = 1
	*(*uint8)(unsafe.Add(a, uint32(dS)+74)) = uint8(ou)
	ac = 0
	goto s
dQ:
	au = 64
	goto ax
dR:
	au = 1
	goto ax
dV:
	m.StepsLeft = e - 1
	Fn6732(m, dS&-2)
	a = m.M
	e = m.StepsLeft
	ac = 0
	goto s
az:
	ac = jn
	goto s
dT:
	jb = au << 1
	m.StepsLeft = e - 1
	jc = Fn1061(m, jb)
	a = m.M
	e = m.StepsLeft
	if jc == 0 {
		goto dW
	}
	jf = a1
	dV = jc
dX:
	oy = *(*int32)(unsafe.Add(a, uint32(p)+8))
	jg = oy << 1
	if jg != 0 {
		goto dY
	}
dZ:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = dV
	ac = 1
	goto s
dW:
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if dT&1 == 0 {
		goto d0
	}
	jd = dT & -2
	ow = *(*int32)(unsafe.Add(a, uint32(jd)+112))
	dU = 0
	m.StepsLeft = e - 1
	je = Fn5610(m, ow, dU, jb, dU, jd)
	a = m.M
	e = m.StepsLeft
	if je == dU {
		jn = 0
		goto az
	}
	ox = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jf = ox
	dV = je
	goto dX
d0:
	ov = 1
	*(*uint8)(unsafe.Add(a, uint32(dT)+73)) = uint8(ov)
	ac = 0
	goto s
dY:
	base.MemoryCopy(m, dV, jf, jg)
	goto dZ
ay:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = jm
	jn = jh
	goto az
dU:
	oz = 1
	*(*uint8)(unsafe.Add(a, uint32(dW)+73)) = uint8(oz)
	ac = 0
	goto s
cK:
	g = 102
	h = dD
	goto a
cH:
	oK = *(*int32)(unsafe.Add(a, uint32(f)+760))
	bI = dY
	ju = k
d1:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	dZ = bI + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dZ
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if a2 == 42 {
		goto d2
	}
	bJ = base.I32_extend8_s(a2)
	if base.B2i32(a2 != 64)&base.B2i32(a2 != 35) == 0 {
		goto d3
	}
	if 0 <= bJ {
		goto d4
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+39)) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = A
	jw = l + 39
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = jw
	rc = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = rc
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = jw
	rd = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = rd
	m.StepsLeft = e - 1
	Fn3304(m, l+40, bJ, l+32, l+8, l, o, o, o)
	a = m.M
	e = m.StepsLeft
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+44)))
	if oV != 0 {
		goto d5
	}
d6:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	oZ = oY | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(oZ)
	n = 0
	goto b
m:
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	jy = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(jx) < uint32(jy) {
		bI = jx
		ju = jy
		goto d1
	}
	goto cI
d7:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bI + 2
	o0 = *(*int32)(unsafe.Add(a, uint32(f)+760))
	if oK == o0 {
		goto c
	}
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	o2 = o1 & 253
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(o2)
	goto c
d2:
	if uint32(ju) <= uint32(dZ) {
		goto m
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if oL == 47 {
		goto d7
	}
	goto m
d3:
	jv = base.B2i32(bJ == 64)
	m.StepsLeft = e - 1
	oM = Fn3327(m, l0, 1, jv, 25397348, 11, 8556395, eG)
	a = m.M
	e = m.StepsLeft
	if oM != 0 {
		goto d8
	}
d9:
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	oP = oO | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(oP)
	n = 0
	goto b
d8:
	m.StepsLeft = e - 1
	oN = Fn3327(m, l0, 1, jv, 25397360, 18, 8556378, eF)
	a = m.M
	e = m.StepsLeft
	if oN != 0 {
		goto m
	}
	goto d9
d4:
	switch a2 - 10 {
	case 0:
	default:
		goto m
	case 3:
		goto ea
	}
eb:
	m.StepsLeft = e - 1
	oS = Fn11132(m, o, 952)
	a = m.M
	e = m.StepsLeft
	if oS != 0 {
		goto m
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	oU = oT | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(oU)
	n = 0
	goto b
ea:
	d0 = *(*int32)(unsafe.Add(a, uint32(o)+100))
	oQ = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if uint32(oQ) <= uint32(d0) {
		goto aA
	}
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	if oR != 10 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(o)+100)) = d0 + 1
aA:
	goto eb
d5:
	oW = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if oW&-2 != 8232 {
		goto m
	}
	m.StepsLeft = e - 1
	oX = Fn11132(m, o, 952)
	a = m.M
	e = m.StepsLeft
	if oX != 0 {
		goto m
	}
	goto d6
ec:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 122
	h = av
	goto a
a3:
	if jH == 19 {
		goto ec
	}
	g = jG
	h = av
	goto a
a0:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 92
	h = N
	goto a
a1:
	d3 = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d3
	jK = 97
	if uint32(k) <= uint32(d3) {
		g = jK
		h = N
		goto a
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	switch pl - 61 {
	case 0:
	case 1:
		goto ed
	default:
		g = jK
		h = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	g = 120
	h = N
	goto a
ed:
	d4 = i + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d4
	jL = 98
	if uint32(k) <= uint32(d4) {
		g = jL
		h = N
		goto a
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if pm != 61 {
		g = jL
		h = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 121
	h = N
	goto a
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 90
	h = ad
	goto a
aW:
	d5 = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d5
	jN = 96
	if uint32(k) <= uint32(d5) {
		g = jN
		h = ad
		goto a
	}
	po = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	if po != 61 {
		g = jN
		h = ad
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	g = 119
	h = ad
	goto a
R:
	m.StepsLeft = e - 1
	q9 = Fn11138(m, l0, 48, aw, lb-1, l1, 184, 948)
	a = m.M
	e = m.StepsLeft
	n = q9
	goto b
aR:
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	pA = pz | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pA)
	pB = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	lb = pB
	goto R
A:
	qV = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	k7 = l + 24
	k8 = l + 40
	m.StepsLeft = e - 1
	qW = Fn1775(m, bf, qV, bU, 1, k7, k8)
	a = m.M
	e = m.StepsLeft
	if qW != 0 {
		goto ee
	}
	qX = *(*int32)(unsafe.Add(a, uint32(k7)))
	m.StepsLeft = e - 1
	qY = Fn1776(m, bf, qX, k8)
	a = m.M
	e = m.StepsLeft
	bV = qY
ef:
	if bV == 0 {
		goto eg
	}
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	q4 = q3 | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(q4)
	q5 = *(*int32)(unsafe.Add(a, uint32(f)+752))
	k9 = (q5 + 1) & 3
	*(*int32)(unsafe.Add(a, uint32(f)+752)) = k9
	re = *(*float64)(unsafe.Add(a, uint32(l)+40))
	bW = f + k9<<5
	la = 19
	*(*uint8)(unsafe.Add(a, uint32(bW)+624)) = uint8(la)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(la)
	q6 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	q7 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	q8 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(bW)+648)) = 0
	*(*float64)(unsafe.Add(a, uint32(bW)+640)) = re
	*(*int64)(unsafe.Add(a, uint32(bW)+628)) = base.I64_extend_i32_u(aw) | base.I64_extend_i32_u(q6+(q8-q7))<<32
	n = bV
	goto b
y:
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	qU = qT | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(qU)
	bU = be
	bf = B
	goto A
aB:
	be = 2
	goto y
B:
	if ax == -1 {
		bU = ay
		bf = az
		goto A
	}
	if ax == 110 {
		goto eh
	}
	qn = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	kn = qn - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = kn
	ko = kn
	ek = ax
	el = 0
ei:
	if uint32(ek) <= 127 {
		goto ej
	}
	aA = l + 40
	kq = 0
	bb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	kr = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(kr) <= uint32(bb) {
		goto ek
	}
	ks = int32(*(*int8)(unsafe.Add(a, uint32(bb))))
	bc = ks & 255
	if 0 <= ks {
		goto el
	}
	kt = bc & 224
	if kt == 192 {
		goto em
	}
	if bc&240 == 224 {
		goto en
	}
	if bc&248 != 240 {
		goto t
	}
	bP = 3
	em = 65536
	en = kq
	eo = 7
aC:
	ku = bb + 1
	if kr-ku < bP {
		goto t
	}
	kv = int32(*(*int8)(unsafe.Add(a, uint32(ku))))
	if -65 < kv {
		goto t
	}
	kw = bc & eo
	kx = kw << 6
	ep = kx | kv&63
	if kt == 192 {
		goto eo
	}
	ky = int32(*(*int8)(unsafe.Add(a, uint32(bb)+2)))
	if -65 < ky {
		goto t
	}
	kz = ep << 6
	eq = kz | ky&63
	if en != 0 {
		goto ep
	}
	kA = int32(*(*int8)(unsafe.Add(a, uint32(bb)+3)))
	if -65 < kA {
		goto t
	}
	kB = eq << 6
	er = eq
	bQ = kB | kA&63
	es = kB
aD:
	if base.B2i32(er&32736 == 864)|base.B2i32(1114111 < uint32(es)) != 0 {
		goto t
	}
	if uint32(em) <= uint32(bQ) {
		goto eq
	}
t:
	*(*int64)(unsafe.Add(a, uint32(aA))) = 0
Q:
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(l)+44)))
	if qt != 0 {
		goto er
	}
es:
	if el == 0 {
		bU = ay
		bf = az
		goto A
	}
	qz = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ev = qz
aE:
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	kG = ev + kE + (aw + kF ^ -1)
	if kG != 0 {
		goto et
	}
eu:
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	qO = qN | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(qO)
	k3 = 1
	qP = *(*int32)(unsafe.Add(a, uint32(f)+752))
	k4 = (qP + k3) & 3
	*(*int32)(unsafe.Add(a, uint32(f)+752)) = k4
	k5 = f + k4<<5
	k6 = 21
	*(*uint8)(unsafe.Add(a, uint32(k5)+624)) = uint8(k6)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(k6)
	qQ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	qR = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	qS = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(k5)+628)) = base.I64_extend_i32_u(aw) | base.I64_extend_i32_u(qQ+(qR-qS))<<32
	n = k3
	goto b
aS:
	if uint32(k) <= uint32(B) {
		goto ev
	}
	eh = i + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = eh
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if qd&254 == 48 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = B
ex:
	kg = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 244, kg, 1)
	a = m.M
	e = m.StepsLeft
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	qf = qe | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(qf)
	n = kg
	goto b
aT:
	if uint32(k) <= uint32(B) {
		goto ey
	}
	ed = i + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ed
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if p3&248 == 48 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = B
eA:
	j9 = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 249, j9, 1)
	a = m.M
	e = m.StepsLeft
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	p5 = p4 | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(p5)
	n = j9
	goto b
aU:
	if uint32(k) <= uint32(B) {
		goto eB
	}
	d6 = i + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d6
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if uint32((jS-48)&255) < 10 {
		goto aF
	}
	switch jS - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aF
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = B
eC:
	jT = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 248, jT, 1)
	a = m.M
	e = m.StepsLeft
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	pF = pE | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pF)
	n = jT
	goto b
aF:
	d7 = 16
	if uint32(k) <= uint32(d6) {
		be = d7
		goto y
	}
	a4 = d6
eD:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = a5
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if uint32((d8-48)&255) <= 9 {
		goto eE
	}
	switch d8 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		a6 = a5
		goto C
	default:
	case 30:
		goto eF
	}
	ax = d8
	ay = d7
	az = B
	goto B
eB:
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	pD = pC | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pD)
	goto eC
eG:
	be = d7
	goto y
C:
	if uint32(a6) < uint32(k) {
		a4 = a6
		goto eD
	}
	goto eG
eE:
	a6 = a5
	goto C
eF:
	if uint32(k) <= uint32(a5) {
		goto eH
	}
	bL = a4 + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bL
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+1)))
	if uint32((jU-48)&255) < 10 {
		a6 = bL
		goto C
	}
	switch jU - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		a6 = bL
		goto C
	default:
	case 30:
		goto eI
	}
	d9 = a5
	ea = 250
aG:
	jV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d9 - jV
	jW = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, ea, jW, jV)
	a = m.M
	e = m.StepsLeft
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	pK = pJ | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pK)
	n = jW
	goto b
eH:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	pH = pG | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pH)
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d9 = pI
	ea = 250
	goto aG
eI:
	d9 = bL
	ea = 251
	goto aG
aH:
	if j3&1 == 0 {
		goto eJ
	}
	m.StepsLeft = e - 1
	p0 = Fn11138(m, l0, ec, aw, j0, l1, 184, 948)
	a = m.M
	e = m.StepsLeft
	n = p0
	goto b
aV:
	jX = 0
	pL = m.G0
	ae = pL - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = jX
	pM = 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+8)) = uint8(pM)
	m.StepsLeft = e - 1
	pN = Fn2739(m, l0, ae+4, 208, ae+12)
	a = m.M
	e = m.StepsLeft
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if 3 <= uint32(pO) {
		goto eK
	}
	m.G0 = ae + 16
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	if pN == 0 {
		goto eL
	}
	pQ = jY&231 | 8
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pQ)
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	j0 = jZ - 1
	pR = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	j1 = 0
	bM = jZ
	j2 = bK
eM:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	j3 = base.B2i32(55 < uint32(j2)) | j1
	if uint32(pR) <= uint32(bM) {
		goto eN
	}
	eb = bM + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = eb
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if uint32((bN-48)&255) < 10 {
		j1 = j3
		bM = eb
		j2 = bN
		goto eM
	}
	j4 = eb - 1
	j5 = bN - 95
	if j5 != 0 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j4
	j6 = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 237, j6, 1)
	a = m.M
	e = m.StepsLeft
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	pV = pU | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pV)
	n = j6
	goto b
eK:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
eL:
	pP = jY | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pP)
	n = jX
	goto b
eN:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	pT = pS | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pT)
	ec = -1
	goto aH
eP:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j4
	j7 = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 698, j7, 1)
	a = m.M
	e = m.StepsLeft
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	pX = pW | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pX)
	n = j7
	goto b
eO:
	if j5 == 15 {
		goto eP
	}
	ec = bN
	goto aH
eJ:
	ax = ec
	ay = 8
	az = j0
	goto B
ez:
	ee = 8
	if uint32(k) <= uint32(ed) {
		be = ee
		goto y
	}
	a7 = ed
eQ:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a8 = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = a8
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if ef&248 == 48 {
		goto eR
	}
	if ef != 95 {
		ax = ef
		ay = ee
		az = B
		goto B
	}
	if uint32(k) <= uint32(a8) {
		goto eS
	}
	ka = a7 + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ka
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+1)))
	if kb&248 == 48 {
		eg = ka
		goto aI
	}
	if kb == 95 {
		kd = a8
		ke = 251
		goto eT
	}
	kc = a8
eU:
	kd = kc - 1
	ke = 250
eT:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = kd
	kf = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, ke, kf, 1)
	a = m.M
	e = m.StepsLeft
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	qa = p9 | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(qa)
	n = kf
	goto b
ey:
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	p2 = p1 | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(p2)
	goto eA
eV:
	be = ee
	goto y
aI:
	if uint32(eg) < uint32(k) {
		a7 = eg
		goto eQ
	}
	goto eV
eR:
	eg = a8
	goto aI
eS:
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	p7 = p6 | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(p7)
	p8 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	kc = p8
	goto eU
ew:
	if uint32(k) <= uint32(eh) {
		goto aB
	}
	a9 = eh
eW:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ba = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ba
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if ei&254 == 48 {
		goto eX
	}
	if ei != 95 {
		goto eY
	}
	if uint32(k) <= uint32(ba) {
		goto eZ
	}
	kh = a9 + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = kh
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1)))
	if ki&254 == 48 {
		ej = kh
		goto aJ
	}
	if ki == 95 {
		kk = ba
		kl = 251
		goto e0
	}
	kj = ba
e1:
	kk = kj - 1
	kl = 250
e0:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = kk
	km = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, kl, km, 1)
	a = m.M
	e = m.StepsLeft
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	qk = qj | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(qk)
	n = km
	goto b
ev:
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	qc = qb | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(qc)
	goto ex
aJ:
	if uint32(ej) < uint32(k) {
		a9 = ej
		goto eW
	}
	goto aB
eX:
	ej = ba
	goto aJ
eY:
	ax = ei
	ay = 2
	az = B
	goto B
eZ:
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	qh = qg | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(qh)
	qi = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	kj = qi
	goto e1
eh:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ql = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(ql) <= uint32(bO) {
		ev = bO
		goto aE
	}
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	ko = bO
	ek = qm
	el = 1
	goto ei
e2:
	if el == 0 {
		bU = ay
		bf = az
		goto A
	}
	ev = ko
	goto aE
ej:
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+uint32(_consts[7]))))
	if qo != 1 {
		goto e2
	}
	kp = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 225, kp, 1)
	a = m.M
	e = m.StepsLeft
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	qq = qp | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(qq)
	n = kp
	goto b
ek:
	*(*int64)(unsafe.Add(a, uint32(aA))) = 0
	goto Q
el:
	qr = 1
	*(*uint8)(unsafe.Add(a, uint32(aA)+4)) = uint8(qr)
	*(*int32)(unsafe.Add(a, uint32(aA))) = bc
	goto Q
eq:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bQ
	qs = bP + 1
	*(*uint8)(unsafe.Add(a, uint32(aA)+4)) = uint8(qs)
	goto Q
em:
	bP = 1
	em = 128
	en = kq
	eo = 31
	goto aC
en:
	bP = 2
	em = 2048
	en = 1
	eo = 15
	goto aC
eo:
	er = kw
	bQ = ep
	es = kx
	goto aD
ep:
	er = ep
	bQ = eq
	es = kz
	goto aD
e3:
	kC = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 225, kC, 1)
	a = m.M
	e = m.StepsLeft
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	qB = qA | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(qB)
	n = kC
	goto b
er:
	aB = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if 65536 <= uint32(aB) {
		goto e4
	}
	if uint32(aB) <= 127 {
		goto e5
	}
	et = 6
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(et)%32)))+uint32(_consts[3]))))
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(aB&63|qw<<(uint(et)%32))+uint32(_consts[4]))))
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(qx*et)+uint32(_consts[5]))))
	eu = int32(uint32(qy&2) >> 1)
aK:
	if eu&1 != 0 {
		goto e3
	}
	goto es
e4:
	m.StepsLeft = e - 1
	qu = Fn5146(m, aB)
	a = m.M
	e = m.StepsLeft
	eu = qu
	goto aK
e5:
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[7]))))
	eu = qv
	goto aK
et:
	C = l0 + 8
	kH = kG
	ew = kF + (aw - kE)
	bR = kD
e6:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	if kI != 95 {
		goto e7
	}
	k0 = bR
e8:
	k1 = 1
	k2 = kH - k1
	if k2 != 0 {
		kH = k2
		ew = ew + k1
		bR = k0
		goto e6
	}
	goto eu
e7:
	qC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if qC == bR {
		goto e9
	}
	kX = bR
fa:
	qL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kY = 1
	*(*uint16)(unsafe.Add(a, uint32(qL+kX<<(uint(kY)%32)))) = uint16(kI)
	qM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kZ = qM + kY
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = kZ
	k0 = kZ
	goto e8
e9:
	bd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if bd == l0+24 {
		goto fb
	}
	bS = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bS == 0 {
		goto fc
	}
	if 536870911 < uint32(bS) {
		goto fd
	}
	bT = 1
	kJ = bS << 2
	aC = bS<<(uint(bT)%32) | base.B2i32(uint32(bT) < uint32(bT<<(uint(0-base.I32_clz(kJ-bT))%32)-kJ))
aL:
	if l0+24 == bd {
		goto fe
	}
	kQ = 1
	kR = aC << (uint(kQ) % 32)
	m.StepsLeft = e - 1
	kS = Fn1064(m, bd, kR)
	a = m.M
	e = m.StepsLeft
	if kS != 0 {
		kV = kS
		goto aM
	}
	eB = *(*int32)(unsafe.Add(a, uint32(C)))
	if eB&1 == 0 {
		goto ff
	}
	kT = eB & -2
	qJ = *(*int32)(unsafe.Add(a, uint32(kT)+112))
	m.StepsLeft = e - 1
	kU = Fn5610(m, qJ, 2, kR, bd, kT)
	a = m.M
	e = m.StepsLeft
	if kU != 0 {
		kV = kU
		goto aM
	}
	af = 0
u:
	if af == 0 {
		goto fg
	}
	qK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kX = qK
	goto fa
fd:
	ex = *(*int32)(unsafe.Add(a, uint32(C)))
	if ex&1 != 0 {
		goto fh
	}
	qD = 1
	*(*uint8)(unsafe.Add(a, uint32(ex)+74)) = uint8(qD)
	af = 0
	goto u
fb:
	aC = 64
	goto aL
fc:
	aC = 1
	goto aL
fh:
	m.StepsLeft = e - 1
	Fn6732(m, ex&-2)
	a = m.M
	e = m.StepsLeft
	af = 0
	goto u
aN:
	af = kW
	goto u
fe:
	kK = aC << 1
	m.StepsLeft = e - 1
	kL = Fn1061(m, kK)
	a = m.M
	e = m.StepsLeft
	if kL == 0 {
		goto fi
	}
	kO = bd
	eA = kL
fj:
	qH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	kP = qH << 1
	if kP != 0 {
		goto fk
	}
fl:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = eA
	af = 1
	goto u
fi:
	ey = *(*int32)(unsafe.Add(a, uint32(C)))
	if ey&1 == 0 {
		goto fm
	}
	kM = ey & -2
	qF = *(*int32)(unsafe.Add(a, uint32(kM)+112))
	ez = 0
	m.StepsLeft = e - 1
	kN = Fn5610(m, qF, ez, kK, ez, kM)
	a = m.M
	e = m.StepsLeft
	if kN == ez {
		kW = 0
		goto aN
	}
	qG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kO = qG
	eA = kN
	goto fj
fm:
	qE = 1
	*(*uint8)(unsafe.Add(a, uint32(ey)+73)) = uint8(qE)
	af = 0
	goto u
fk:
	base.MemoryCopy(m, eA, kO, kP)
	goto fl
aM:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = kV
	kW = kQ
	goto aN
ff:
	qI = 1
	*(*uint8)(unsafe.Add(a, uint32(eB)+73)) = uint8(qI)
	af = 0
	goto u
fg:
	n = 0
	goto b
ee:
	bV = 1
	goto ef
eg:
	qZ = *(*int32)(unsafe.Add(a, uint32(o)))
	q0 = 1
	*(*uint8)(unsafe.Add(a, uint32(qZ)+73)) = uint8(q0)
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	q2 = q1 | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(q2)
	n = bV
	goto b
}
func Fn6724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eW, Ph, g, Pi, eX, qt, aY, qu, qv, qw, qx, jU, qy, qz, qA, qB int32
	var qC, qD, aZ, qE, Pj, f, k, Pk, d, X, Y, eY, qF, jV, bZ, eZ int32
	var dF, qG, e0, e1, jW, jX, qH, e2, Pl, Pm, e3, dG, qI, Pn, qJ, e4 int32
	var Po, Pp, e5, jY, e6, qK, qL, l, Z, a0, dH, e7, qM, qN, ah, jZ int32
	var qO, qP, e8, qQ, qR, qS, qT, qU, qV, qW, j0, e9, qX, Pq, Pr, Ps int32
	var qY, qZ, q0, q1, q2, j1, q3, j2, q4, q5, q6, q7, j3, j4, Pt, q8 int32
	var q9, ra, j5, rb, rc, rd, re, rf, Pu, rg, rh, b0, Pv, fa, Pw, Px int32
	var j6, ri, rj, Py, rk, rl, rm, dI, dJ, fb, dK, j7, Pz, rn, ro, j8 int32
	var PA, rp, rq, rr, PB, rs, PC, rt, j9, ka, PD, ru, PE, rv, rw, rx int32
	var ry, rz, fc, fd, kb, dL, rA, rB, rC, rD, rE, PF, kc, rF, rG, rH int32
	var fe, c, V, aa, e, PG, rI, PH, PI, T, dM, rJ, kd, ff, a1, PJ int32
	var rK, ke, j, aM, rL, rM, rN, b1, aN, dN, PK, rO, a2, rP, kf, rQ int32
	var kg, fg, b2, fh, fi, fj, a3, n, PL, rR, ai, rS, rT, dO, rU, rV int32
	var rW, fk, rX, PM, PN, PO, rY, rZ, kh, r0, r1, ki, r2, r3, r4, kj int32
	var kk, PP, r5, r6, r7, r8, kl, r9, sa, sb, sc, PQ, b3, sd, se, PR int32
	var fl, PS, PT, km, sf, sg, PU, sh, si, sj, kn, fm, ko, sk, sl, sm int32
	var PV, sn, so, sp, sq, sr, dP, ss, kp, st, kq, fn, b4, b5, fo, fp int32
	var a4, o, PW, su, aj, sv, sw, dQ, sx, sy, sz, fq, sA, PX, PY, PZ int32
	var sB, sC, kr, sD, sE, ks, sF, sG, sH, kt, ku, P0, sI, sJ, sK, sL int32
	var kv, sM, sN, sO, sP, P1, b6, sQ, sR, P2, fr, P3, P4, kw, sS, sT int32
	var P5, sU, sV, sW, fs, b7, ft, sX, sY, sZ, s0, P6, s1, s2, P7, P8 int32
	var s3, s4, s5, s6, s7, s8, s9, ta, tb, kx, fu, dR, P9, tc, a5, td int32
	var ky, te, kz, fv, b8, fw, fx, fy, a6, p, Qa, tf, ak, tg, th, dS int32
	var ti, tj, tk, fz, tl, Qb, Qc, Qd, tm, tn, kA, to, tp, kB, tq, tr int32
	var ts, kC, kD, Qe, tt, tu, tv, tw, kE, tx, ty, tz, tA, Qf, b9, tB int32
	var tC, Qg, fA, Qh, Qi, kF, tD, tE, Qj, tF, tG, tH, kG, fB, kH, tI int32
	var tJ, tK, Qk, tL, tM, tN, tO, tP, dT, tQ, kI, tR, kJ, fC, ca, cb int32
	var fD, fE, a7, q, Ql, tS, al, tT, tU, dU, tV, tW, tX, fF, tY, Qm int32
	var Qn, Qo, tZ, t0, kK, t1, t2, kL, t3, t4, t5, kM, kN, Qp, t6, t7 int32
	var t8, t9, kO, ua, ub, uc, ud, Qq, cc, ue, uf, Qr, fG, Qs, Qt, kP int32
	var ug, uh, Qu, ui, uj, uk, fH, cd, fI, ul, um, un, uo, Qv, up, uq int32
	var Qw, Qx, ur, us, ut, uu, uv, uw, ux, uy, uz, kQ, fJ, dV, Qy, uA int32
	var a8, uB, kR, uC, kS, fK, ce, fL, fM, fN, a9, r, Qz, uD, am, uE int32
	var uF, dW, uG, uH, uI, fO, uJ, QA, QB, QC, uK, uL, kT, uM, uN, kU int32
	var uO, uP, uQ, kV, kW, QD, uR, uS, uT, uU, kX, uV, uW, uX, uY, QE int32
	var cf, uZ, u0, QF, fP, QG, QH, kY, u1, u2, QI, u3, u4, u5, kZ, fQ int32
	var k0, u6, u7, u8, QJ, u9, va, vb, vc, vd, dX, ve, k1, vf, k2, fR int32
	var cg, ch, fS, fT, ba, s, QK, vg, an, vh, vi, dY, vj, vk, vl, fU int32
	var vm, QL, QM, QN, vn, vo, k3, vp, vq, k4, vr, vs, vt, k5, k6, QO int32
	var vu, vv, vw, vx, k7, vy, vz, vA, vB, QP, ci, vC, vD, QQ, fV, QR int32
	var QS, k8, vE, vF, QT, vG, vH, vI, fW, cj, fX, vJ, vK, vL, vM, QU int32
	var vN, vO, QV, QW, vP, vQ, vR, vS, vT, vU, vV, vW, vX, k9, fY, la int32
	var dZ, QX, vY, bb, vZ, lb, v0, lc, fZ, ck, f0, f1, f2, bc, t, QY int32
	var v1, ao, v2, v3, d0, v4, v5, v6, f3, v7, QZ, Q0, Q1, v8, v9, ld int32
	var wa, wb, le, wc, wd, we, lf, lg, Q2, wf, wg, wh, wi, lh, wj, wk int32
	var wl, wm, Q3, cl, wn, wo, Q4, f4, Q5, Q6, li, wp, wq, Q7, wr, ws int32
	var wt, lj, f5, lk, wu, wv, ww, Q8, wx, wy, wz, wA, wB, d1, wC, ll int32
	var wD, lm, f6, cm, cn, f7, f8, bd, u, Q9, wE, ap, wF, wG, d2, wH int32
	var wI, wJ, f9, wK, Ra, Rb, Rc, wL, wM, ln, wN, wO, lo, wP, wQ, wR int32
	var lp, lq, Rd, wS, wT, wU, wV, lr, wW, wX, wY, wZ, Re, co, w0, w1 int32
	var Rf, ga, Rg, Rh, ls, w2, w3, Ri, w4, w5, w6, gb, cp, gc, w7, w8 int32
	var w9, xa, Rj, xb, xc, Rk, Rl, xd, xe, xf, xg, xh, xi, xj, xk, xl int32
	var lt, gd, xm, cq, cr, ge, Rm, Rn, be, Ro, xn, xo, d3, gf, xp, xq int32
	var gg, xr, xs, lu, gh, Rp, Rq, xt, bf, xu, lv, xv, lw, gi, cs, gj int32
	var gk, gl, bg, v, Rr, xw, aq, xx, xy, d4, xz, xA, xB, gm, xC, Rs int32
	var Rt, Ru, xD, xE, lx, xF, xG, ly, xH, xI, xJ, lz, lA, Rv, xK, xL int32
	var xM, xN, lB, xO, xP, xQ, xR, Rw, ct, xS, xT, Rx, gn, Ry, Rz, lC int32
	var xU, xV, RA, xW, xX, xY, lD, gp, lE, xZ, x0, x1, RB, x2, x3, x4 int32
	var x5, x6, d5, x7, lF, x8, lG, gq, cu, cv, gr, gs, bh, w, RC, x9 int32
	var ar, ya, yb, d6, yc, yd, ye, gt, yf, RD, RE, RF, yg, yh, lH, yi int32
	var yj, lI, yk, yl, ym, lJ, lK, RG, yn, yo, yp, yq, lL, yr, ys, yt int32
	var yu, RH, cw, yv, yw, RI, gu, RJ, RK, lM, yx, yy, RL, yz, yA, yB int32
	var gv, cx, gw, yC, yD, yE, yF, RM, yG, yH, RN, RO, yI, yJ, yK, yL int32
	var yM, yN, yO, yP, yQ, lN, gx, yR, yS, RP, yT, yU, yV, yW, yX, yY int32
	var yZ, gy, lO, lP, y0, y1, gz, RQ, RR, y2, bi, y3, lQ, y4, lR, gA int32
	var cy, gB, gC, gD, bj, x, RS, y5, as, y6, y7, d7, y8, y9, za, gE int32
	var zb, RT, RU, RV, zc, zd, lS, ze, zf, lT, zg, zh, zi, lU, lV, RW int32
	var zj, zk, zl, zm, lW, zn, zo, zp, zq, RX, cz, zr, zs, RY, gF, RZ int32
	var R0, lX, zt, zu, R1, zv, zw, zx, lY, gG, lZ, zy, zz, zA, R2, zB int32
	var zC, zD, zE, zF, d8, zG, l3, zH, l4, gH, cA, cB, gI, gJ, bk, y int32
	var R3, zI, at, zJ, zK, d9, zL, zM, zN, gK, zO, R4, R5, R6, zP, zQ int32
	var l5, zR, zS, l6, zT, zU, zV, l7, l8, R7, zW, zX, zY, zZ, l9, z0 int32
	var z1, z2, z3, R8, cC, z4, z5, R9, gL, Sa, Sb, ma, z6, z7, Sc, z8 int32
	var z9, Aa, gM, cD, gN, Ab, Ac, Ad, Ae, Sd, Af, Ag, Se, Sf, Ah, Ai int32
	var Aj, Ak, Al, Am, An, Ao, Ap, mb, gO, Aq, Ar, mc, Sg, As, At, ea int32
	var gP, Sh, ab, md, Si, Sj, Sk, Sl, Au, Sm, Sn, So, Sp, Sq, Av, Sr int32
	var Aw, Ax, Ay, Ss, St, Az, Su, AA, AB, me, mf, Sv, au, Sw, AC, mg int32
	var AD, AE, AF, mh, Sx, Sy, AG, Sz, SA, AH, SB, SC, SD, SE, AI, mi int32
	var SF, SG, SH, AJ, gQ, z, SI, SJ, SK, eb, SL, U, mj, A, cE, AK int32
	var AL, AM, AN, AO, gR, AP, AQ, gS, SM, SN, AR, bl, AS, mk, AT, ml int32
	var gT, cF, gU, gV, gW, bm, B, SO, AU, av, AV, AW, ec, AX, AY, AZ int32
	var gX, A0, SP, SQ, SR, A1, A2, mm, A3, A4, mn, A5, A6, A7, mo, mp int32
	var SS, A8, A9, Ba, Bb, mq, Bc, Bd, Be, Bf, ST, cG, Bg, Bh, SU, gY int32
	var SV, SW, mr, Bi, Bj, SX, Bk, Bl, Bm, ms, gZ, mt, Bn, Bo, Bp, SY int32
	var Bq, Br, Bs, Bt, Bu, ed, Bv, mu, Bw, mv, g0, cH, cI, g1, g2, bn int32
	var C, SZ, Bx, aw, By, Bz, ee, BA, BB, BC, g3, BD, S0, S1, S2, BE int32
	var BF, mw, BG, BH, mx, BI, BJ, BK, my, mz, S3, BL, BM, BN, BO, mA int32
	var BP, BQ, BR, BS, S4, cJ, BT, BU, S5, g4, S6, S7, mB, BV, BW, S8 int32
	var BX, BY, BZ, g5, cK, g6, B0, B1, B2, B3, S9, B4, B5, Ta, Tb, B6 int32
	var B7, B8, B9, Ca, Cb, Cc, Cd, Ce, mC, g7, Cf, Cg, Ch, Ci, g8, Cj int32
	var Ck, g9, Tc, Td, Cl, bo, Cm, mD, Cn, mE, ha, cL, hb, hc, hd, bp int32
	var D, Te, Co, ax, Cp, Cq, ef, Cr, Cs, Ct, he, Cu, Tf, Tg, Th, Cv int32
	var Cw, mF, Cx, Cy, mG, Cz, CA, CB, mH, mI, Ti, CC, CD, CE, CF, mJ int32
	var CG, CH, CI, CJ, Tj, cM, CK, CL, Tk, hf, Tl, Tm, mK, CM, CN, Tn int32
	var CO, CP, CQ, mL, hg, mM, CR, CS, CT, To, CU, CV, CW, CX, CY, eg int32
	var CZ, mN, C0, mO, hh, cN, cO, hi, hj, bq, E, Tp, C1, ay, C2, C3 int32
	var eh, C4, C5, C6, hk, C7, Tq, Tr, Ts, C8, C9, mP, Da, Db, mQ, Dc int32
	var Dd, De, mR, mS, Tt, Df, Dg, Dh, Di, mT, Dj, Dk, Dl, Dm, Tu, cP int32
	var Dn, Do, Tv, hl, Tw, Tx, mU, Dp, Dq, Ty, Dr, Ds, Dt, hm, cQ, hn int32
	var Du, Dv, Dw, Dx, Tz, Dy, Dz, TA, TB, DA, DB, DC, DD, DE, DF, DG int32
	var DH, DI, mV, ho, TC, DJ, DK, DL, mW, DM, mX, DN, DO, mY, mZ, DP int32
	var DQ, hp, TD, DR, DS, DT, hq, TE, TF, DU, br, DV, m0, DW, m1, hr int32
	var cR, hs, ht, hu, bs, F, TG, DX, az, DY, DZ, ei, D0, D1, D2, hv int32
	var D3, TH, TI, TJ, D4, D5, m2, D6, D7, m3, D8, D9, Ea, m4, m5, TK int32
	var Eb, Ec, Ed, Ee, m6, Ef, Eg, Eh, Ei, TL, cS, Ej, Ek, TM, hw, TN int32
	var TO, m7, El, Em, TP, En, Eo, Ep, m8, hx, m9, Eq, Er, Es, TQ, Et int32
	var Eu, Ev, Ew, Ex, ej, Ey, na, Ez, nb, hy, cT, cU, hz, hA, bt, G int32
	var TR, EA, aA, EB, EC, ek, ED, EE, EF, hB, EG, TS, TT, TU, EH, EI int32
	var nc, EJ, EK, nd, EL, EM, EN, ne, nf, TV, EO, EP, EQ, ER, ng, ES int32
	var ET, EU, EV, TW, cV, EW, EX, TX, hC, TY, TZ, nh, EY, EZ, T0, E0 int32
	var E1, E2, hD, cW, hE, E3, E4, E5, E6, T1, E7, E8, T2, T3, E9, Fa int32
	var Fb, Fc, Fd, Fe, Ff, Fg, Fh, ni, hF, nj, el, em, T4, cX, cY, Fi int32
	var Fj, Fk, Fl, hG, Fm, Fn, hH, T5, T6, Fo, bu, Fp, nk, Fq, nl, hI int32
	var cZ, hJ, hK, hL, bv, H, T7, Fr, aB, Fs, Ft, en, Fu, Fv, Fw, hM int32
	var Fx, T8, T9, Ua, Fy, Fz, nm, FA, FB, nn, FC, FD, FE, no, np, Ub int32
	var FF, FG, FH, FI, nq, FJ, FK, FL, FM, Uc, c0, FN, FO, Ud, hN, Ue int32
	var Uf, nr, FP, FQ, Ug, FR, FS, FT, ns, hO, nt, FU, FV, FW, Uh, FX int32
	var FY, FZ, F0, F1, eo, F2, nu, F3, nv, hP, c1, c2, hQ, hR, bw, I int32
	var Ui, F4, aC, F5, F6, ep, F7, F8, F9, hS, Ga, Uj, Uk, Ul, Gb, Gc int32
	var nw, Gd, Ge, nx, Gf, Gg, Gh, ny, nz, Um, Gi, Gj, Gk, Gl, nA, Gm int32
	var Gn, Go, Gp, Un, c3, Gq, Gr, Uo, hT, Up, Uq, nB, Gs, Gt, Ur, Gu int32
	var Gv, Gw, hU, c4, hV, Gx, Gy, Gz, GA, Us, GB, GC, Ut, Uu, GD, GE int32
	var GF, GG, GH, GI, GJ, GK, GL, nC, hW, Uv, GM, GN, GO, nD, nE, GP int32
	var GQ, GR, nF, nG, GS, GT, hX, Uw, GU, GV, GW, hY, Ux, Uy, GX, bx int32
	var GY, nH, GZ, nI, hZ, c5, h0, h1, h2, by, J, Uz, G2, aD, G3, G4 int32
	var eq, G5, G6, G7, h3, G8, UA, UB, UC, G9, Ha, nJ, Hb, Hc, nK, Hd int32
	var He, Hf, nL, nM, UD, Hg, Hh, Hi, Hj, nN, Hk, Hl, Hm, Hn, UE, c6 int32
	var Ho, Hp, UF, h4, UG, UH, nO, Hq, Hr, UI, Hs, Ht, Hu, nP, h5, nQ int32
	var Hv, Hw, Hx, UJ, Hy, Hz, HA, HB, HC, er, HD, nR, HE, nS, h6, c7 int32
	var c8, h7, h8, bz, K, UK, HF, aE, HG, HH, es, HI, HJ, HK, h9, HL int32
	var UL, UM, UN, HM, HN, nT, HO, HP, nU, HQ, HR, HS, nV, nW, UO, HT int32
	var HU, HV, HW, nX, HX, HY, HZ, H0, UP, c9, H1, H2, UQ, ia, UR, US int32
	var nY, H3, H4, UT, H5, H6, H7, ib, da, ic, H8, H9, Ia, Ib, UU, Ic int32
	var Id, UV, UW, Ie, If, Ig, Ih, Ii, Ij, Ik, Il, Im, nZ, id, n0, ie int32
	var n1, UX, ig, In, n2, UY, UZ, U0, U1, U2, n3, U3, Io, Ip, Iq, n4 int32
	var n5, Ir, Is, It, n6, n7, Iu, Iv, ih, U4, Iw, Ix, Iy, ii, U5, U6 int32
	var Iz, bA, IA, n8, IB, n9, ij, db, ik, il, im, bB, L, U7, IC, aF int32
	var ID, IE, et, IF, IG, IH, in, II, U8, U9, Va, IJ, IK, oa, IL, IM int32
	var ob, IN, IO, IP, oc, od, Vb, IQ, IR, IS, IT, oe, IU, IV, IW, IX int32
	var Vc, dc, IY, IZ, Vd, io, Ve, Vf, of, I0, I1, Vg, I2, I3, I4, og int32
	var ip, oh, I5, I6, I7, Vh, I8, I9, Ja, Jb, Jc, eu, Jd, oi, Je, oj int32
	var iq, dd, de, ir, is, bC, N, Vi, Jf, aG, Jg, Jh, ev, Ji, Jj, Jk int32
	var it, Jl, Vj, Vk, Vl, Jm, Jn, ok, Jo, Jp, ol, Jq, Jr, Js, om, on int32
	var Vm, Jt, Ju, Jv, Jw, oo, Jx, Jy, Jz, JA, Vn, df, JB, JC, Vo, iu int32
	var Vp, Vq, op, JD, JE, Vr, JF, JG, JH, iv, dg, iw, JI, JJ, JK, JL int32
	var Vs, JM, JN, Vt, Vu, JO, JP, JQ, JR, JS, JT, JU, JV, JW, oq, ix int32
	var or, os, ot, dh, bD, JX, iy, Vv, ac, ou, Vw, Vx, Vy, Vz, JY, VA int32
	var VB, VC, VD, VE, VF, JZ, VG, J0, J1, J2, VH, VI, J3, VJ, J4, J5 int32
	var ov, ow, VK, aH, VL, J6, ox, J7, J8, J9, oy, VM, VN, Ka, VO, VP int32
	var Kb, VQ, VR, VS, VT, Kc, oz, VU, VV, VW, Kd, VX, oA, oB, VY, VZ int32
	var V0, V1, V2, V3, iz, bE, iA, Ke, V4, V5, Kf, V6, V7, Kg, Kh, Ki int32
	var Kj, V8, ew, V9, Wa, iB, bF, iC, Kk, Wb, Wc, Kl, Wd, We, Km, Kn int32
	var Ko, Kp, Wf, ex, Wg, iD, aO, ey, Wh, iE, ez, eA, Kq, Kr, Ks, di int32
	var dj, Wi, Wj, Kt, Wk, Wl, Ku, Wm, Wn, Wo, Wp, oC, oD, oE, oF, Kv int32
	var Wq, Wr, Kw, Kx, iF, dk, iG, bG, iH, Ws, bH, O, Ky, aI, Kz, KA int32
	var eB, KB, KC, KD, iI, KE, Wt, Wu, Wv, KF, KG, oG, KH, KI, oH, KJ int32
	var KK, KL, oI, oJ, Ww, KM, KN, KO, KP, oK, KQ, KR, KS, KT, Wx, dl int32
	var KU, KV, Wy, iJ, Wz, WA, oL, KW, KX, WB, KY, KZ, K0, iK, iL, dm int32
	var K1, WC, oM, oN, iM, oO, K2, K3, K4, K5, K6, K7, K8, aP, iN, K9 int32
	var WD, La, WE, WF, WG, WH, WI, WJ, WK, iO, oP, WL, oQ, WM, oR, Lb int32
	var oS, WN, oT, Lc, Ld, oU, eC, WO, WP, Le, oV, WQ, aQ, eD, WR, iP int32
	var eE, eF, Lf, Lg, Lh, dn, do, WS, WT, Li, WU, WV, Lj, WW, WX, WY int32
	var WZ, oW, oX, oY, oZ, Lk, W0, W1, Ll, Lm, iQ, dp, iR, bI, iS, W2 int32
	var bJ, P, Ln, aJ, Lo, Lp, eG, Lq, Lr, Ls, iT, Lt, W3, W4, W5, Lu int32
	var Lv, o0, Lw, Lx, o1, Ly, Lz, LA, o2, o3, W6, LB, LC, LD, LE, o4 int32
	var LF, LG, LH, LI, W7, dq, LJ, LK, W8, iU, W9, Xa, o5, LL, LM, Xb int32
	var LN, LO, LP, iV, iW, dr, LQ, Xc, o6, o7, iX, o8, LR, LS, LT, LU int32
	var LV, LW, LX, Xd, Xe, iY, bK, iZ, LY, Xf, Xg, LZ, Xh, Xi, L0, L8 int32
	var L9, Ma, Xj, bL, Xk, Xl, Mb, Mc, Xm, aR, Xn, Xo, Xp, Xq, Xr, Md int32
	var Me, Xs, Mf, Xt, Mg, o9, pa, eH, Xu, Xv, Xw, pb, Mh, Xx, Xy, Mi int32
	var Xz, i0, bM, i1, Mj, XA, XB, Mk, XC, XD, Ml, Mm, Mn, Mo, XE, eI int32
	var XF, XG, i2, bN, i3, Mp, XH, XI, Mq, XJ, XK, Mr, Ms, Mt, Mu, XL int32
	var eJ, XM, i4, aS, eK, XN, i5, eL, eM, Mv, Mw, Mx, bO, i6, XO, XP int32
	var My, XQ, XR, Mz, XS, XT, MA, XU, XV, pc, MB, i7, MC, XW, XX, MD int32
	var ME, i8, ds, i9, bP, ja, XY, bQ, Q, MF, aK, MG, MH, eN, MI, MJ int32
	var MK, jb, ML, XZ, X0, X1, MM, MN, pd, MO, MP, pe, MQ, MR, MS, pf int32
	var pg, X2, MT, MU, MV, MW, ph, MX, MY, MZ, M0, X3, dt, M1, M2, X4 int32
	var jc, X5, X6, pi, M3, M4, X7, M5, M6, M7, jd, je, du, X8, pj, pk int32
	var jf, pl, M8, M9, Na, Nb, Nc, Nd, aT, Ne, X9, Nf, Ya, Yb, Yc, Yd int32
	var Ye, Yf, Yg, jg, pm, Yh, pn, Yi, po, Ng, pp, Yj, pq, Nh, Ni, eO int32
	var Nj, Yk, Nk, pr, Yl, aU, eP, Ym, jh, eQ, eR, Nl, Nm, Nn, bR, ji int32
	var Yn, Yo, No, Yp, Yq, Np, Yr, Ys, Nq, Yt, Yu, ps, Nr, jj, Ns, Yv int32
	var Yw, Nt, Nu, jk, dv, jl, bS, jm, Yx, bT, R, Nv, aL, Nw, Nx, eS int32
	var Ny, Nz, NA, jn, NB, Yy, Yz, YA, NC, ND, pt, NE, NF, pu, NG, NH int32
	var NI, pv, pw, YB, NJ, NK, NL, NM, px, NN, NO, NP, NQ, YC, dw, NR int32
	var NS, YD, jo, YE, YF, py, NT, NU, YG, NV, NW, NX, jp, jq, dx, YH int32
	var pz, pA, jr, pB, NY, NZ, N0, N1, N2, N3, YI, YJ, js, bU, jt, N4 int32
	var YK, YL, N5, YM, YN, N6, N7, N8, N9, YO, bV, YP, YQ, Oa, Ob, YR int32
	var aV, YS, YT, YU, YV, YW, Oc, Od, YX, Oe, YY, Of, pC, pD, eT, YZ int32
	var Y0, Y1, pE, Og, Y2, Y3, Oh, ju, Oi, Y4, jv, Y5, W, ad, bW, Y6 int32
	var Oj, ae, Y7, Ok, Ol, pF, Om, Y8, On, jw, dy, Oo, pG, pH, Y9, Op int32
	var pI, pJ, jx, pK, Oq, Za, Or, jy, Os, Ot, jz, dz, Ou, pL, pM, Ov int32
	var jA, pN, jB, pO, bX, ag, Ow, Ox, Oy, Zb, dA, Zc, Oz, OA, OB, Zd int32
	var af, Ze, OC, OD, Zf, pP, OE, jC, OF, eU, bY, jD, pQ, jE, OG, pR int32
	var OH, pS, OI, OJ, pT, Zg, OK, OL, OM, pU, pV, ON, pW, OO, OP, Zh int32
	var dB, pX, pY, pZ, p0, OQ, OR, p1, Zi, OS, p2, p3, Zj, Zk, p4, p5 int32
	var p6, aW, Zl, OT, Zm, p7, OU, jF, OV, dC, jG, OW, p8, OX, p9, OY int32
	var OZ, qa, Zn, O0, O1, qb, O2, qc, O3, O4, qd, O5, Zo, dD, qe, qf int32
	var qg, qh, O6, O7, qi, Zp, O8, qj, qk, Zq, Zr, O9, Pa, Pb, Zs, dE int32
	var eV, Zt, Pc, ql, Pd, Zu, S, Zv, Zw, Zx, h, i int32
	var Zy, Pe, aX, jH, Zz, ZA, ZB, ZC, ZD, ZE, ZF, ZG, ZH, ZI, ZJ, ZK int64
	var ZL, qm, ZM, jI, ZN, jJ, ZO, ZP, ZQ, qn, ZR, jK, ZS, jL, ZT, qo int64
	var ZU, jM, ZV, jN, Pf, ZW, ZX, ZY, qp, qq, ZZ, Z0, jO, jP, Z1, jQ int64
	var Pg, Z2, Z3, Z4, qr, qs, Z5, Z6, jR, jS, Z7, jT, Z8, Z9, aaa, aab int64
	var aac int64
	_, _, _, _, _, _, _, _, _, _ = SF, VU, Xn, Xo, Xp, Xy, YS, YT, YU, Y3
	eW = 0
	Ph = m.G0
	g = Ph - 96
	m.G0 = g
	Pi = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eX = *(*int32)(unsafe.Add(a, uint32(Pi)+uint32(_consts[8])))
	switch l2 - 1 {
	case 0:
		goto dv
	case 1:
		goto dw
	case 2:
		goto dx
	default:
	}
d:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l1
	f = l1 + l2
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = f
	k = 0
	Pk = m.G0
	d = Pk - 256
	m.G0 = d
	X = g + 44
	*(*int32)(unsafe.Add(a, uint32(X))) = k
	Y = g + 36
	*(*int32)(unsafe.Add(a, uint32(Y))) = k
	eY = g + 28
	qF = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(eY)))
	if qF == jV {
		fe = eW
		goto am
	}
	bZ = qF - jV
	eZ = 0
	dF = k
	qG = jV
	e0 = eW
	e1 = eW
	jW = eW
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jX = eZ & 65535
	qH = dF + qG
	e2 = int32(*(*int8)(unsafe.Add(a, uint32(qH))))
	if e2 < 0 {
		l = e2
		Z = dF
		a0 = qH
		dH = e1
		e7 = jW
		goto bs
	}
	Pl = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Pl + 1
	Pm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Pm < 0 {
		goto dz
	}
dA:
	if jW&1 == 0 {
		e5 = e2
		jY = dF
		e6 = e1
		goto bt
	}
	e3 = (e2<<16 | jX ^ base.I32_rotl(e1, int32(5))) * -1640531527
	dG = dF + 1
	if uint32(bZ) <= uint32(dG) {
		fe = e3
		goto am
	}
	qI = 0
	Pn = *(*int32)(unsafe.Add(a, uint32(eY)))
	qJ = Pn + dG
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(qJ))))
	if e4 < qI {
		l = e4
		Z = dG
		a0 = qJ
		dH = e3
		e7 = qI
		goto bs
	}
	Po = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Po + 1
	Pp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 0 <= Pp {
		e5 = e4
		jY = dG
		e6 = e3
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	e5 = e4
	jY = dG
	e6 = e3
bt:
	qK = 1
	qL = jY + qK
	if uint32(qL) < uint32(bZ) {
		rA = e5
		rB = qL
		rC = e0
		rD = e6
		rE = qK
		goto bu
	}
	kc = e5
	rF = e6
dB:
	rG = 5
	rH = -1640531527
	fe = (int32(uint32(kc&65280)>>8) ^ base.I32_rotl((kc&255^base.I32_rotl(rF, rG))*rH, rG)) * rH
am:
	*(*int32)(unsafe.Add(a, uint32(g+40))) = fe
	c = g
	V = k
	aa = 1
b:
	m.G0 = d + 256
	if aa == 0 {
		h = c
		i = V
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 1073741823 <= uint32(e) {
		goto dC
	}
	PI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = PI
	Zy = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Zy
	T = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	rJ = *(*int32)(unsafe.Add(a, uint32(dM)+1888))
	if rJ != 0 {
		b1 = rJ
		goto an
	}
	kd = 1
	Pe = base.I64_extend_i32_u(kd) * base.I64_extend_i32_u(int32(131072))
	if base.I32_wrap_i64(int64(uint64(Pe)>>32)) != 0 {
		goto dD
	}
	ff = base.I32_wrap_i64(Pe)
dE:
	m.StepsLeft = b - 1
	a1 = Fn1061(m, ff)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		goto bv
	}
	PJ = int32(*(*uint8)(unsafe.Add(a, uint32(a1-4))))
	rK = 0
	if base.B2i32(PJ&3 == rK)|base.B2i32(ff == rK) != 0 {
		goto bv
	}
	base.MemoryFill(m, a1, int32(0), ff)
bv:
	if a1 == 0 {
		goto dF
	}
	ke = -131072
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = ke + a1
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9]))) = aM
	aX = 4294967295
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[10]))) = aX
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11]))) = aM
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[12]))) = aX
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))) = aM
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))) = aX
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))) = aM
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[16]))) = aX
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17]))) = aM
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[18]))) = aX
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19]))) = aM
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[20]))) = aX
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21]))) = aM
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[22]))) = aX
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23]))) = aM
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[24]))) = aX
	rL = ke + 128
	if rL != 0 {
		ke = rL
		goto dG
	}
	rM = *(*int32)(unsafe.Add(a, uint32(dM)+1888))
	*(*int32)(unsafe.Add(a, uint32(dM)+1888)) = a1
	if rM == 0 {
		b1 = a1
		goto an
	}
	m.StepsLeft = b - 1
	Fn1062(m, rM)
	a = m.M
	b = m.StepsLeft
	rN = *(*int32)(unsafe.Add(a, uint32(dM)+1888))
	if rN != 0 {
		b1 = rN
		goto an
	}
	cq = 0
	cr = kd
K:
	ge = T * -1640531527
	Rm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Rn = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[25])))
	be = *(*int32)(unsafe.Add(a, uint32(Rn)))
	Ro = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if Ro == 0 {
		goto dH
	}
	xn = *(*int32)(unsafe.Add(a, uint32(be)+8))
	xo = -2
	d3 = ge & xo
	if uint32(ge) <= 1 {
		goto dI
	}
	gf = d3
dJ:
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	xq = int32(uint32(gf) >> (uint(xp) % 32))
	gg = xn + xq<<2
	xr = *(*int32)(unsafe.Add(a, uint32(gg)))
	if xr == 0 {
		eb = d3
		goto L
	}
	if xr&-2 != gf {
		goto ao
	}
	if xn != 0 {
		goto dK
	}
	xs = 0
dL:
	lu = gg + xs<<2
	gh = *(*int32)(unsafe.Add(a, uint32(lu)))
	Rp = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	if Rp != e {
		goto ao
	}
	Rq = *(*int32)(unsafe.Add(a, uint32(gh)+8))
	xt = *(*int32)(unsafe.Add(a, uint32(gh)))
	if xt&64 != 0 {
		goto dM
	}
	bf = Rq
dN:
	if xt&1024 != 0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	x7 = c + 80
	lF = 0
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(x7)))
	if x8 == lG {
		goto dP
	}
	gq = x8 - lG
	cu = 0
	cv = lF
	gr = lF
	gs = lF
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = cu + lG
	w = int32(*(*int8)(unsafe.Add(a, uint32(bh))))
	if 0 <= w {
		goto dR
	}
	x9 = 255
	if uint32((base.I32_clz((w^-1)&x9)-29)&x9) <= 252 {
		goto e
	}
	ar = base.I32_clz(w<<24 ^ -1)
	ya = cu + ar
	if uint32(gq) < uint32(ya) {
		goto dS
	}
	yd = -32
	ye = bh + 1
	gt = int32(*(*int8)(unsafe.Add(a, uint32(ye))))
	if base.B2i32(w == yd)&base.B2i32(gt&yd != -96)|base.B2i32(w == -19)&base.B2i32(-97 < gt)|(base.B2i32(w == -16)&base.B2i32(gt < -112)|base.B2i32(w == -12)&base.B2i32(-113 < gt)) != 0 {
		goto e
	}
	yf = w & 255
	if uint32(w) <= 4294967231 {
		goto ap
	}
	RD = int32(*(*int8)(unsafe.Add(a, uint32(ye))))
	if -64 <= RD {
		goto e
	}
	if ar == 2 {
		goto ap
	}
	RE = int32(*(*int8)(unsafe.Add(a, uint32(bh+2))))
	if -65 < RE {
		goto e
	}
	if ar == 3 {
		goto ap
	}
	RF = int32(*(*int8)(unsafe.Add(a, uint32(bh+3))))
	if -65 < RF {
		goto e
	}
	if ar == 1 {
		yC = yf
		yD = gr
		yE = gs
		goto dT
	}
ap:
	yg = -1
	yh = int32(int64(yg<<(uint(7-ar)%32))^int64(yg)) & yf
	lH = ar - 1
	yi = lH & 3
	if yi != 0 {
		goto dU
	}
	yq = bh
	lL = yh
	yr = lH
	ys = gr
	yt = gs
dV:
	yu = 2
	RH = *(*int32)(unsafe.Add(a, uint32(ar<<(uint(yu)%32))+uint32(_consts[26])))
	if 3 <= uint32(ar-yu) {
		goto dW
	}
	gv = lL
	cx = ys
	gw = yt
dX:
	if base.B2i32(gw&67108832 == 864)|base.B2i32(uint32(gv) < uint32(RH)) != 0 {
		goto bw
	}
	if 65536 <= uint32(cx) {
		goto dY
	}
	yC = gv
	yD = cx
	yE = gw
dT:
	yF = 1
	RM = int32(*(*uint16)(unsafe.Add(a, uint32(bf+cv<<(uint(yF)%32)))))
	if RM == yC&65535 {
		yI = yF
		yJ = yD
		yK = yE
		goto bx
	}
	gx = 0
aq:
	if gx != 0 {
		ea = lu
		gP = gg
		goto M
	}
ao:
	yR = *(*int32)(unsafe.Add(a, uint32(be)+8))
	yS = -1
	RP = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	yT = 32 - RP
	yU = int32(int64(yS<<(uint(yT)%32)) ^ int64(yS))
	yV = yU & (xq + 1)
	yW = yV << 2
	yX = yR + yW
	yY = *(*int32)(unsafe.Add(a, uint32(yX)))
	if yY == 0 {
		eb = d3
		goto L
	}
	yZ = 2
	gy = yR + int32(1)<<(uint(yT)%32)<<(uint(yZ)%32) + yW
	lO = yZ
	lP = yX
	y0 = yY
	y1 = yV
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y0&-2 != gf {
		goto ar
	}
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	RQ = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	if RQ != e {
		goto ar
	}
	RR = *(*int32)(unsafe.Add(a, uint32(gz)+8))
	y2 = *(*int32)(unsafe.Add(a, uint32(gz)))
	if y2&64 != 0 {
		goto d0
	}
	bi = RR
d1:
	if y2&1024 != 0 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	zG = c + 80
	l3 = 0
	zH = *(*int32)(unsafe.Add(a, uint32(zG)+4))
	l4 = *(*int32)(unsafe.Add(a, uint32(zG)))
	if zH == l4 {
		goto d3
	}
	gH = zH - l4
	cA = 0
	cB = l3
	gI = l3
	gJ = l3
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = cA + l4
	y = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	if 0 <= y {
		goto d5
	}
	zI = 255
	if uint32((base.I32_clz((y^-1)&zI)-29)&zI) <= 252 {
		goto f
	}
	at = base.I32_clz(y<<24 ^ -1)
	zJ = cA + at
	if uint32(gH) < uint32(zJ) {
		goto d6
	}
	zM = -32
	zN = bk + 1
	gK = int32(*(*int8)(unsafe.Add(a, uint32(zN))))
	if base.B2i32(y == zM)&base.B2i32(gK&zM != -96)|base.B2i32(y == -19)&base.B2i32(-97 < gK)|(base.B2i32(y == -16)&base.B2i32(gK < -112)|base.B2i32(y == -12)&base.B2i32(-113 < gK)) != 0 {
		goto f
	}
	zO = y & 255
	if uint32(y) <= 4294967231 {
		goto as
	}
	R4 = int32(*(*int8)(unsafe.Add(a, uint32(zN))))
	if -64 <= R4 {
		goto f
	}
	if at == 2 {
		goto as
	}
	R5 = int32(*(*int8)(unsafe.Add(a, uint32(bk+2))))
	if -65 < R5 {
		goto f
	}
	if at == 3 {
		goto as
	}
	R6 = int32(*(*int8)(unsafe.Add(a, uint32(bk+3))))
	if -65 < R6 {
		goto f
	}
	if at == 1 {
		Ab = zO
		Ac = gI
		Ad = gJ
		goto d7
	}
as:
	zP = -1
	zQ = int32(int64(zP<<(uint(7-at)%32))^int64(zP)) & zO
	l5 = at - 1
	zR = l5 & 3
	if zR != 0 {
		goto d8
	}
	zZ = bk
	l9 = zQ
	z0 = l5
	z1 = gI
	z2 = gJ
d9:
	z3 = 2
	R8 = *(*int32)(unsafe.Add(a, uint32(at<<(uint(z3)%32))+uint32(_consts[26])))
	if 3 <= uint32(at-z3) {
		goto ea
	}
	gM = l9
	cD = z1
	gN = z2
eb:
	if base.B2i32(gN&67108832 == 864)|base.B2i32(uint32(gM) < uint32(R8)) != 0 {
		goto by
	}
	if 65536 <= uint32(cD) {
		goto ec
	}
	Ab = gM
	Ac = cD
	Ad = gN
d7:
	Ae = 1
	Sd = int32(*(*uint16)(unsafe.Add(a, uint32(bi+cB<<(uint(Ae)%32)))))
	if Sd == Ab&65535 {
		Ah = Ae
		Ai = Ac
		Aj = Ad
		goto bz
	}
	gO = 0
at:
	if gO != 0 {
		ea = gy
		gP = lP
		goto M
	}
ar:
	Aq = *(*int32)(unsafe.Add(a, uint32(be)+8))
	Ar = (lO + y1) & yU
	mc = Aq + Ar<<2
	Sg = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if Aq != 0 {
		goto ed
	}
	As = 0
ee:
	At = *(*int32)(unsafe.Add(a, uint32(mc)))
	if At != 0 {
		gy = mc + As<<2
		lO = lO + 1
		lP = mc
		y0 = At
		y1 = Ar
		goto dZ
	}
	eb = d3
L:
	SL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	U = *(*int32)(unsafe.Add(a, uint32(SL)+uint32(_consts[27])))
	mj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mj
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	if uint32(ge) <= 1 {
		goto ef
	}
	A = eb
eg:
	cE = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if cE == 0 {
		goto eh
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	if Cf == 0 {
		goto ei
	}
	Cg = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	Ch = int32(uint32(A) >> (uint(Cg) % 32))
	Ci = 2
	g8 = Cf + Ch<<(uint(Ci)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = g8
	Cj = g8 + int32(1)<<(uint(32-Cg)%32)<<(uint(Ci)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = Cj
	Ck = *(*int32)(unsafe.Add(a, uint32(g8)))
	if Ck == 0 {
		goto ej
	}
	if Ck&-2 != A {
		goto N
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(Cj)))
	Tc = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	if Tc != e {
		goto N
	}
	Td = *(*int32)(unsafe.Add(a, uint32(g9)+8))
	Cl = *(*int32)(unsafe.Add(a, uint32(g9)))
	if Cl&64 != 0 {
		goto ek
	}
	bo = Td
el:
	if Cl&1024 != 0 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	CZ = c + 80
	mN = 0
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)+4))
	mO = *(*int32)(unsafe.Add(a, uint32(CZ)))
	if C0 == mO {
		goto en
	}
	hh = C0 - mO
	cN = 0
	cO = mN
	hi = mN
	hj = mN
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = cN + mO
	E = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	if 0 <= E {
		goto ep
	}
	C1 = 255
	if uint32((base.I32_clz((E^-1)&C1)-29)&C1) <= 252 {
		goto g
	}
	ay = base.I32_clz(E<<24 ^ -1)
	C2 = cN + ay
	if uint32(hh) < uint32(C2) {
		goto eq
	}
	C5 = -32
	C6 = bq + 1
	hk = int32(*(*int8)(unsafe.Add(a, uint32(C6))))
	if base.B2i32(E == C5)&base.B2i32(hk&C5 != -96)|base.B2i32(E == -19)&base.B2i32(-97 < hk)|(base.B2i32(E == -16)&base.B2i32(hk < -112)|base.B2i32(E == -12)&base.B2i32(-113 < hk)) != 0 {
		goto g
	}
	C7 = E & 255
	if uint32(E) <= 4294967231 {
		goto au
	}
	Tq = int32(*(*int8)(unsafe.Add(a, uint32(C6))))
	if -64 <= Tq {
		goto g
	}
	if ay == 2 {
		goto au
	}
	Tr = int32(*(*int8)(unsafe.Add(a, uint32(bq+2))))
	if -65 < Tr {
		goto g
	}
	if ay == 3 {
		goto au
	}
	Ts = int32(*(*int8)(unsafe.Add(a, uint32(bq+3))))
	if -65 < Ts {
		goto g
	}
	if ay == 1 {
		Du = C7
		Dv = hi
		Dw = hj
		goto er
	}
au:
	C8 = -1
	C9 = int32(int64(C8<<(uint(7-ay)%32))^int64(C8)) & C7
	mP = ay - 1
	Da = mP & 3
	if Da != 0 {
		goto es
	}
	Di = bq
	mT = C9
	Dj = mP
	Dk = hi
	Dl = hj
et:
	Dm = 2
	Tu = *(*int32)(unsafe.Add(a, uint32(ay<<(uint(Dm)%32))+uint32(_consts[26])))
	if 3 <= uint32(ay-Dm) {
		goto eu
	}
	hm = mT
	cQ = Dk
	hn = Dl
ev:
	if base.B2i32(hn&67108832 == 864)|base.B2i32(uint32(hm) < uint32(Tu)) != 0 {
		goto bA
	}
	if 65536 <= uint32(cQ) {
		goto ew
	}
	Du = hm
	Dv = cQ
	Dw = hn
er:
	Dx = 1
	Tz = int32(*(*uint16)(unsafe.Add(a, uint32(bo+cO<<(uint(Dx)%32)))))
	if Tz == Du&65535 {
		DA = Dx
		DB = Dv
		DC = Dw
		goto bB
	}
	ho = 0
av:
	if ho == 0 {
		goto N
	}
ex:
	ZK = *(*int64)(unsafe.Add(a, uint32(c)+72))
	jJ = ZK
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A
	el = base.I32_wrap_i64(jJ)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = el
	em = base.I32_wrap_i64(int64(uint64(jJ) >> 32))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = em
	if el == 0 {
		cX = em
		cY = el
		goto bD
	}
	T4 = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1 < uint32(T4) {
		dh = em
		bD = el
		goto G
	}
	cX = em
	cY = el
bD:
	Fi = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if Fi == 0 {
		dh = cX
		bD = cY
		goto G
	}
	Fj = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	Fk = int32(uint32(A) >> (uint(Fj) % 32))
	Fl = 2
	hG = Fi + Fk<<(uint(Fl)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = hG
	Fm = hG + int32(1)<<(uint(32-Fj)%32)<<(uint(Fl)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = Fm
	Fn = *(*int32)(unsafe.Add(a, uint32(hG)))
	if Fn == 0 {
		goto ey
	}
	if Fn&-2 != A {
		goto O
	}
	hH = *(*int32)(unsafe.Add(a, uint32(Fm)))
	T5 = *(*int32)(unsafe.Add(a, uint32(hH)+4))
	if T5 != e {
		goto O
	}
	T6 = *(*int32)(unsafe.Add(a, uint32(hH)+8))
	Fo = *(*int32)(unsafe.Add(a, uint32(hH)))
	if Fo&64 != 0 {
		goto ez
	}
	bu = T6
eA:
	if Fo&1024 != 0 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	F2 = c + 80
	nu = 0
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)+4))
	nv = *(*int32)(unsafe.Add(a, uint32(F2)))
	if F3 == nv {
		goto eC
	}
	hP = F3 - nv
	c1 = 0
	c2 = nu
	hQ = nu
	hR = nu
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = c1 + nv
	I = int32(*(*int8)(unsafe.Add(a, uint32(bw))))
	if 0 <= I {
		goto eE
	}
	F4 = 255
	if uint32((base.I32_clz((I^-1)&F4)-29)&F4) <= 252 {
		goto h
	}
	aC = base.I32_clz(I<<24 ^ -1)
	F5 = c1 + aC
	if uint32(hP) < uint32(F5) {
		goto eF
	}
	F8 = -32
	F9 = bw + 1
	hS = int32(*(*int8)(unsafe.Add(a, uint32(F9))))
	if base.B2i32(I == F8)&base.B2i32(hS&F8 != -96)|base.B2i32(I == -19)&base.B2i32(-97 < hS)|(base.B2i32(I == -16)&base.B2i32(hS < -112)|base.B2i32(I == -12)&base.B2i32(-113 < hS)) != 0 {
		goto h
	}
	Ga = I & 255
	if uint32(I) <= 4294967231 {
		goto aw
	}
	Uj = int32(*(*int8)(unsafe.Add(a, uint32(F9))))
	if -64 <= Uj {
		goto h
	}
	if aC == 2 {
		goto aw
	}
	Uk = int32(*(*int8)(unsafe.Add(a, uint32(bw+2))))
	if -65 < Uk {
		goto h
	}
	if aC == 3 {
		goto aw
	}
	Ul = int32(*(*int8)(unsafe.Add(a, uint32(bw+3))))
	if -65 < Ul {
		goto h
	}
	if aC == 1 {
		Gx = Ga
		Gy = hQ
		Gz = hR
		goto eG
	}
aw:
	Gb = -1
	Gc = int32(int64(Gb<<(uint(7-aC)%32))^int64(Gb)) & Ga
	nw = aC - 1
	Gd = nw & 3
	if Gd != 0 {
		goto eH
	}
	Gl = bw
	nA = Gc
	Gm = nw
	Gn = hQ
	Go = hR
eI:
	Gp = 2
	Un = *(*int32)(unsafe.Add(a, uint32(aC<<(uint(Gp)%32))+uint32(_consts[26])))
	if 3 <= uint32(aC-Gp) {
		goto eJ
	}
	hU = nA
	c4 = Gn
	hV = Go
eK:
	if base.B2i32(hV&67108832 == 864)|base.B2i32(uint32(hU) < uint32(Un)) != 0 {
		goto bE
	}
	if 65536 <= uint32(c4) {
		goto eL
	}
	Gx = hU
	Gy = c4
	Gz = hV
eG:
	GA = 1
	Us = int32(*(*uint16)(unsafe.Add(a, uint32(bu+c2<<(uint(GA)%32)))))
	if Us == Gx&65535 {
		GD = GA
		GE = Gy
		GF = Gz
		goto bF
	}
	hW = 0
ax:
	if hW == 0 {
		goto O
	}
eM:
	ZP = *(*int64)(unsafe.Add(a, uint32(c)+72))
	jL = ZP
bG:
	ie = base.I32_wrap_i64(jL)
	if ie == 0 {
		dh = cX
		bD = cY
		goto G
	}
	n1 = base.I32_wrap_i64(int64(uint64(jL) >> 32))
	UX = *(*int32)(unsafe.Add(a, uint32(n1)))
	if uint32(UX) < 2 {
		dh = cX
		bD = cY
		goto G
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	In = 0
	n2 = ig & -1048576
	UY = *(*int32)(unsafe.Add(a, uint32(n2)))
	if UY != 0 {
		n3 = In
		goto bH
	}
	UZ = *(*int32)(unsafe.Add(a, uint32(n2)+32))
	U0 = *(*int32)(unsafe.Add(a, uint32(UZ)+12))
	if U0 != 4 {
		n3 = In
		goto bH
	}
	m.StepsLeft = b - 1
	Fn3567(m, ig)
	a = m.M
	b = m.StepsLeft
	U1 = 0
	U2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n2+int32(uint32(ig)>>6)&16380-192)))))
	n3 = base.B2i32(int32(uint32(U2)>>(uint(int32(uint32(ig)>>3))%32))&1 == U1)
bH:
	if n3 != 0 {
		dh = cX
		bD = cY
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = n1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ie
	JX = n1
	iy = ie
eN:
	Vv = *(*int32)(unsafe.Add(a, uint32(JX)))
	if uint32(Vv) < 2 {
		goto bI
	}
	ac = *(*int32)(unsafe.Add(a, uint32(iy)))
	if ac == 0 {
		goto P
	}
	ou = ac & -1048576
	Vw = *(*int32)(unsafe.Add(a, uint32(ou)))
	if Vw != 0 {
		goto P
	}
	Vx = *(*int32)(unsafe.Add(a, uint32(ou)+32))
	Vy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Vx)+8))))
	if Vy != 0 {
		goto eO
	}
	JZ = ou - -64
	VG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(JZ+int32(uint32(ac)>>6)&16380-256)))))
	J0 = int32(uint32(ac) >> 3)
	if int32(uint32(VG)>>(uint(J0)%32))&1 != 0 {
		goto P
	}
	J1 = 1
	J2 = J0&131071 + J1
	VH = 0
	VI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(JZ+int32(uint32(J2)>>3)&32764-256)))))
	if int32(uint32(VI)>>(uint(J2)%32))&J1 == VH {
		goto P
	}
	J3 = 7
	VJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac&-4096)+4)))
	J4 = *(*int32)(unsafe.Add(a, uint32(VJ<<2)+uint32(_consts[28])))
	if uint32(J3) <= uint32(J4) {
		goto eP
	}
	J5 = J4
eQ:
	ov = ac | J5
	ow = 0
	VK = m.G0
	aH = VK - 16
	m.G0 = aH
	*(*uint8)(unsafe.Add(a, uint32(aH)+12)) = uint8(ow)
	*(*uint8)(unsafe.Add(a, uint32(aH)+8)) = uint8(ow)
	VL = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(VL+172)))
	if J6 != 0 {
		goto eR
	}
	J9 = ow
eS:
	oy = ov & -1048576
	VM = *(*int32)(unsafe.Add(a, uint32(oy)))
	if VM == 0 {
		goto eT
	}
	VN = *(*int32)(unsafe.Add(a, uint32(ov&-8-8)))
	Ka = VN & -4
eU:
	VO = *(*int32)(unsafe.Add(a, uint32(Ka)))
	VP = *(*int32)(unsafe.Add(a, uint32(VO)+12))
	if VP != 1 {
		goto eV
	}
	Kc = J9
eW:
	if Kc == 0 {
		goto bJ
	}
	oz = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if oz == 0 {
		goto bJ
	}
	VU = 8
	VV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(oz)+8))))
	VW = VV - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(oz)+8)), uint32(VW))
bJ:
	m.G0 = aH + 16
P:
	VX = *(*int32)(unsafe.Add(a, uint32(iy)))
	af = VX
ay:
	if af == 0 {
		goto eX
	}
	Ze = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if Ze&128 != 0 {
		goto az
	}
	OC = -2
	OD = int32(uint32(af) >> 3)
	Zf = *(*int32)(unsafe.Add(a, uint32(af&-4096)+16))
	pP = OD&511 + Zf<<5
	OE = 1
	jC = int32(uint32(pP+OE) >> 15)
	OF = jC * -1640531527
	if uint32(OF) <= uint32(OE) {
		goto eY
	}
	eU = OF & OC
eZ:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	jD = bY + 1864
	pQ = 0
	jE = *(*int32)(unsafe.Add(a, uint32(bY)+1872))
	if jE == pQ {
		p4 = pQ
		p5 = pQ
		goto aA
	}
	Pf = *(*int64)(unsafe.Add(a, uint32(jD)))
	OG = base.I32_wrap_i64(Pf) & 255
	pR = int32(uint32(eU) >> (uint(OG) % 32))
	OH = 2
	pS = jE + pR<<(uint(OH)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = pS
	OI = 32 - OG
	OJ = jE + int32(1)<<(uint(OI)%32)<<(uint(OH)%32) + pR<<3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = OJ
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	if pT == 0 {
		goto e0
	}
	if pT&-2 != eU {
		goto bK
	}
	Zg = *(*int32)(unsafe.Add(a, uint32(OJ)))
	if Zg != jC {
		goto bK
	}
	ZX = *(*int64)(unsafe.Add(a, uint32(c)+80))
	jQ = ZX
bL:
	p2 = base.I32_wrap_i64(int64(uint64(jQ) >> 32))
	p3 = base.I32_wrap_i64(jQ)
	if p3 == 0 {
		goto e1
	}
	Zj = *(*int32)(unsafe.Add(a, uint32(p2)))
	if uint32(Zj) < 2 {
		p4 = p3
		p5 = p2
		goto aA
	}
	Zk = *(*int32)(unsafe.Add(a, uint32(p3)+4))
	p7 = Zk
bM:
	if p7 != 0 {
		goto e2
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	h = c
	i = 0
a:
	m.G0 = h + 96
	m.StepsLeft = b
	return i
H:
	if aZ&254 != 194 {
		goto d
	}
	qE = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if -65 < qE {
		goto d
	}
	Pj = *(*int32)(unsafe.Add(a, uint32(eX+(qE|aZ<<6)&255<<2)+uint32(_consts[29])))
	h = g
	i = Pj
	goto a
bN:
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	if qD != 0 {
		h = g
		i = qD
		goto a
	}
	if l2 != 2 {
		goto d
	}
	aZ = qB
	goto H
dx:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 1 < uint32((jU-49)&255) {
		goto d
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if 9 < uint32((qy-48)&255) {
		goto d
	}
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if 9 < uint32((qz-48)&255) {
		goto d
	}
	qA = jU*100 + qy*10 + qz - 5328
	if 255 < uint32(qA) {
		goto d
	}
	qB = jU
	qC = eX + qA<<2 + 17408
	goto bN
dw:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if aY < 0 {
		aZ = aY
		goto H
	}
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[30]))))
	if qu == 255 {
		aZ = aY
		goto H
	}
	qv = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if qv < 0 {
		aZ = aY
		goto H
	}
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(qv)+uint32(_consts[30]))))
	if qw == 255 {
		aZ = aY
		goto H
	}
	qx = *(*int32)(unsafe.Add(a, uint32(eX+qu<<8+qw<<2)))
	if qx == 0 {
		aZ = aY
		goto H
	}
	h = g
	i = qx
	goto a
dv:
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	qB = qt
	qC = eX + qt<<2 + 16384
	goto bN
e3:
	if fd == 0 {
		fe = dL
		goto am
	}
	kc = fc
	rF = dL
	goto dB
bu:
	PF = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = rA
	dF = rB
	qG = PF
	e0 = rC
	e1 = rD
	jW = rE
	goto dy
bs:
	qM = 255
	if uint32((base.I32_clz((l^-1)&qM)-29)&qM) <= 252 {
		goto e4
	}
	ah = base.I32_clz(l<<24 ^ -1)
	jZ = Z + ah
	if uint32(bZ) < uint32(jZ) {
		goto e5
	}
	qW = -32
	j0 = a0 + 1
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(j0))))
	if base.B2i32(l == qW)&base.B2i32(e9&qW != -96)|base.B2i32(l == -19)&base.B2i32(-97 < e9)|(base.B2i32(l == -16)&base.B2i32(e9 < -112)|base.B2i32(l == -12)&base.B2i32(-113 < e9)) == 0 {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = Z
	qX = d + 245
	m.StepsLeft = b - 1
	Fn11121(m, qX, 8403555, d+176, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = qX
	m.StepsLeft = b - 1
	Fn11038(m, l0, 49, d+160, 1)
	a = m.M
	b = m.StepsLeft
	c = g
	V = k
	aa = 0
	goto b
dz:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	goto dA
e4:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	qN = d + 245
	m.StepsLeft = b - 1
	Fn11121(m, qN, 8403555, d+16, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = qN
	m.StepsLeft = b - 1
	Fn11038(m, l0, 49, d, 1)
	a = m.M
	b = m.StepsLeft
	c = g
	V = k
	aa = 0
	goto b
e5:
	if uint32(bZ) < uint32(Z+2) {
		goto e7
	}
	qP = -32
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(a0+1))))
	if base.B2i32(l == qP)&base.B2i32(e8&qP != -96)|base.B2i32(l == -19)&base.B2i32(-97 < e8) != 0 {
		goto bO
	}
	qQ = base.B2i32(e8 < -112)
	if qQ&base.B2i32(l == -16) != 0 {
		goto bO
	}
	if qQ|base.B2i32(l != -12) != 0 {
		goto e8
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Z
	qR = d + 245
	m.StepsLeft = b - 1
	Fn11121(m, qR, 8403555, d+48, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = qR
	m.StepsLeft = b - 1
	Fn11038(m, l0, 49, d+32, 1)
	a = m.M
	b = m.StepsLeft
	c = g
	V = k
	aa = 0
	goto b
e7:
	qO = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 131, qO, 1)
	a = m.M
	b = m.StepsLeft
	c = g
	V = k
	aa = qO
	goto b
e8:
	if -64 <= e8 {
		goto e9
	}
	if ah == 3 {
		goto fa
	}
	if uint32(bZ) < uint32(Z+3) {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = Z
	qV = d + 245
	m.StepsLeft = b - 1
	Fn11121(m, qV, 8403555, d+112, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = qV
	m.StepsLeft = b - 1
	Fn11038(m, l0, 49, d+96, 1)
	a = m.M
	b = m.StepsLeft
	c = g
	V = k
	aa = 0
	goto b
e9:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = Z
	qS = d + 245
	m.StepsLeft = b - 1
	Fn11121(m, qS, 8403555, d+144, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = qS
	m.StepsLeft = b - 1
	Fn11038(m, l0, 49, d+128, 1)
	a = m.M
	b = m.StepsLeft
	c = g
	V = k
	aa = 0
	goto b
fa:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = Z
	qT = d + 245
	m.StepsLeft = b - 1
	Fn11121(m, qT, 8403555, d+80, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = qT
	m.StepsLeft = b - 1
	Fn11038(m, l0, 49, d - -64, 1)
	a = m.M
	b = m.StepsLeft
	c = g
	V = k
	aa = 0
	goto b
fb:
	qU = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 131, qU, 1)
	a = m.M
	b = m.StepsLeft
	c = g
	V = k
	aa = qU
	goto b
aB:
	if uint32(bZ) <= uint32(jZ) {
		goto e3
	}
	rA = fc
	rB = jZ
	rC = kb
	rD = dL
	rE = fd
	goto bu
bP:
	fc = rx
	fd = 0
	kb = ry
	dL = rz
	goto aB
fc:
	rx = eZ
	ry = j7
	rz = (dK<<16 | jX ^ base.I32_rotl(dH, int32(5))) * -1640531527
	goto bP
fd:
	PB = *(*int32)(unsafe.Add(a, uint32(X)))
	rs = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = PB + rs
	PC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if PC <= rs {
		goto fe
	}
ff:
	rt = int32(uint32(fb)>>10) - 10304
	if e7&1 == 0 {
		goto fg
	}
	j9 = eZ
	ka = (rt<<16 | jX ^ base.I32_rotl(dH, int32(5))) * -1640531527
fh:
	PD = *(*int32)(unsafe.Add(a, uint32(X)))
	ru = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = PD + ru
	PE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if PE <= ru {
		goto fi
	}
fj:
	rv = dI&1023 | -9216
	rw = 1
	if e7&rw != 0 {
		goto fk
	}
	rx = j9
	ry = dJ
	rz = (j9&65535 | rv<<16 ^ base.I32_rotl(ka, int32(5))) * -1640531527
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = rq
	rr = d + 245
	m.StepsLeft = b - 1
	Fn11121(m, rr, 8401618, d+208, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = rr
	m.StepsLeft = b - 1
	Fn11038(m, l0, 48, d+192, 1)
	a = m.M
	b = m.StepsLeft
	c = g
	V = k
	aa = 0
	goto b
fl:
	if uint32(fb) <= 1114111 {
		goto fd
	}
	rq = dI
	goto bQ
bR:
	Pz = *(*int32)(unsafe.Add(a, uint32(X)))
	rn = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Pz + rn
	if uint32(dK) < 256 {
		goto fm
	}
	ro = 2
fn:
	if 127 < uint32(dK) {
		goto fo
	}
	j8 = 0
fp:
	PA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if PA < j8 {
		goto fq
	}
fr:
	rp = 1
	if e7&rp != 0 {
		goto fc
	}
	fc = dK
	fd = rp
	kb = j7
	dL = dH
	goto aB
bS:
	q1 = -1
	q2 = q0 & int32(int64(q1<<(uint(7-ah)%32))^int64(q1))
	j1 = ah - 1
	q3 = j1 & 3
	if q3 != 0 {
		goto fs
	}
	j5 = q2
	rb = j1
	rc = a0
	rd = e0
	re = j0
ft:
	rf = 2
	Pu = *(*int32)(unsafe.Add(a, uint32(ah<<(uint(rf)%32))+uint32(_consts[26])))
	if 3 <= uint32(ah-rf) {
		goto fu
	}
	dI = j5
	dJ = rd
	fb = re
fv:
	if base.B2i32(dJ&67108832 == 864)|base.B2i32(uint32(dI) < uint32(Pu)) != 0 {
		rq = -1
		goto bQ
	}
	if 65535 < uint32(fb) {
		goto fl
	}
	dK = dI
	j7 = dJ
	goto bR
fw:
	Pq = int32(*(*int8)(unsafe.Add(a, uint32(j0))))
	if -64 <= Pq {
		goto aC
	}
	if ah == 2 {
		goto bT
	}
	Pr = int32(*(*int8)(unsafe.Add(a, uint32(a0+2))))
	if -65 < Pr {
		goto aC
	}
	if ah == 3 {
		goto bT
	}
	Ps = int32(*(*int8)(unsafe.Add(a, uint32(a0+3))))
	if -64 <= Ps {
		goto aC
	}
bT:
	qY = l & 255
	if ah != 1 {
		q0 = qY
		goto bS
	}
	dK = qY
	j7 = e0
	goto bR
e6:
	if 4294967231 < uint32(l) {
		goto fw
	}
	q0 = l & 255
	goto bS
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = Z
	qZ = d + 245
	m.StepsLeft = b - 1
	Fn11121(m, qZ, 8403555, d+240, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = qZ
	m.StepsLeft = b - 1
	Fn11038(m, l0, 49, d+224, 1)
	a = m.M
	b = m.StepsLeft
	c = g
	V = k
	aa = 0
	goto b
fs:
	j2 = q2
	q4 = j1
	q5 = a0
	q6 = q3
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q7 = j2 << 6
	j3 = 1
	j4 = q5 + j3
	Pt = int32(*(*uint8)(unsafe.Add(a, uint32(j4))))
	q8 = q7 | Pt&63
	q9 = q4 - j3
	ra = q6 - j3
	if ra != 0 {
		j2 = q8
		q4 = q9
		q5 = j4
		q6 = ra
		goto fx
	}
	j5 = q8
	rb = q9
	rc = j4
	rd = j2
	re = q7
	goto ft
fu:
	rg = j5
	rh = rb
	b0 = rc + 4
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Pv = int32(*(*uint8)(unsafe.Add(a, uint32(b0-1))))
	fa = 63
	Pw = int32(*(*uint8)(unsafe.Add(a, uint32(b0-2))))
	Px = int32(*(*uint8)(unsafe.Add(a, uint32(b0-3))))
	j6 = 6
	ri = Pv&fa | (Pw&fa|(rg<<12|Px&fa<<(uint(j6)%32)))<<(uint(j6)%32)
	rj = ri << (uint(j6) % 32)
	Py = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	rk = rj | Py&fa
	rl = 4
	rm = rh - rl
	if rm != 0 {
		rg = rk
		rh = rm
		b0 = b0 + rl
		goto fy
	}
	dI = rk
	dJ = ri
	fb = rj
	goto fv
fm:
	ro = rn
	goto fn
fo:
	j8 = ro
	goto fp
fq:
	*(*int32)(unsafe.Add(a, uint32(Y))) = j8
	goto fr
fe:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 2
	goto ff
fg:
	j9 = rt
	ka = dH
	goto fh
fi:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 2
	goto fj
fk:
	fc = rv
	fd = rw
	kb = dJ
	dL = ka
	goto aB
dC:
	PG = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	rI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = PG + rI
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, 0, rI)
	a = m.M
	b = m.StepsLeft
	PH = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = PH - 1
	h = c
	i = V
	goto a
dF:
	xm = 0
	*(*int32)(unsafe.Add(a, uint32(dM)+1888)) = xm
	cq = xm
	cr = kd
	goto K
an:
	jH = base.I64_extend_i32_u(T) | base.I64_extend_i32_u(e)<<32
	aN = b1 + T&2047<<6
	Zz = *(*int64)(unsafe.Add(a, uint32(aN)))
	if jH != Zz {
		goto bU
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	PK = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	rO = *(*int32)(unsafe.Add(a, uint32(dN)))
	if rO&64 != 0 {
		goto fz
	}
	a2 = PK
fA:
	if rO&1024 != 0 {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	ss = c + 80
	kp = 0
	st = *(*int32)(unsafe.Add(a, uint32(ss)+4))
	kq = *(*int32)(unsafe.Add(a, uint32(ss)))
	if st == kq {
		goto fC
	}
	fn = st - kq
	b4 = 0
	b5 = kp
	fo = kp
	fp = kp
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = b4 + kq
	o = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	if 0 <= o {
		goto fE
	}
	su = 255
	if uint32((base.I32_clz((o^-1)&su)-29)&su) <= 252 {
		goto i
	}
	aj = base.I32_clz(o<<24 ^ -1)
	sv = b4 + aj
	if uint32(fn) < uint32(sv) {
		goto fF
	}
	sy = -32
	sz = a4 + 1
	fq = int32(*(*int8)(unsafe.Add(a, uint32(sz))))
	if base.B2i32(o == sy)&base.B2i32(fq&sy != -96)|base.B2i32(o == -19)&base.B2i32(-97 < fq)|(base.B2i32(o == -16)&base.B2i32(fq < -112)|base.B2i32(o == -12)&base.B2i32(-113 < fq)) != 0 {
		goto i
	}
	sA = o & 255
	if uint32(o) <= 4294967231 {
		goto aD
	}
	PX = int32(*(*int8)(unsafe.Add(a, uint32(sz))))
	if -64 <= PX {
		goto i
	}
	if aj == 2 {
		goto aD
	}
	PY = int32(*(*int8)(unsafe.Add(a, uint32(a4+2))))
	if -65 < PY {
		goto i
	}
	if aj == 3 {
		goto aD
	}
	PZ = int32(*(*int8)(unsafe.Add(a, uint32(a4+3))))
	if -65 < PZ {
		goto i
	}
	if aj == 1 {
		sX = sA
		sY = fo
		sZ = fp
		goto fG
	}
aD:
	sB = -1
	sC = int32(int64(sB<<(uint(7-aj)%32))^int64(sB)) & sA
	kr = aj - 1
	sD = kr & 3
	if sD != 0 {
		goto fH
	}
	sL = a4
	kv = sC
	sM = kr
	sN = fo
	sO = fp
fI:
	sP = 2
	P1 = *(*int32)(unsafe.Add(a, uint32(aj<<(uint(sP)%32))+uint32(_consts[26])))
	if 3 <= uint32(aj-sP) {
		goto fJ
	}
	fs = kv
	b7 = sN
	ft = sO
fK:
	if base.B2i32(ft&67108832 == 864)|base.B2i32(uint32(fs) < uint32(P1)) != 0 {
		goto bV
	}
	if 65536 <= uint32(b7) {
		goto fL
	}
	sX = fs
	sY = b7
	sZ = ft
fG:
	s0 = 1
	P6 = int32(*(*uint16)(unsafe.Add(a, uint32(a2+b5<<(uint(s0)%32)))))
	if P6 == sX&65535 {
		s3 = s0
		s4 = sY
		s5 = sZ
		goto bW
	}
	fu = 0
aE:
	if fu != 0 {
		h = c
		i = dN
		goto a
	}
bU:
	ZA = *(*int64)(unsafe.Add(a, uint32(aN)+16))
	if ZA != jH {
		goto bX
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	P9 = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	tc = *(*int32)(unsafe.Add(a, uint32(dR)))
	if tc&64 != 0 {
		goto fM
	}
	a5 = P9
fN:
	if tc&1024 != 0 {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	tQ = c + 80
	kI = 0
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(tQ)))
	if tR == kJ {
		goto fP
	}
	fC = tR - kJ
	ca = 0
	cb = kI
	fD = kI
	fE = kI
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = ca + kJ
	q = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	if 0 <= q {
		goto fR
	}
	tS = 255
	if uint32((base.I32_clz((q^-1)&tS)-29)&tS) <= 252 {
		goto j
	}
	al = base.I32_clz(q<<24 ^ -1)
	tT = ca + al
	if uint32(fC) < uint32(tT) {
		goto fS
	}
	tW = -32
	tX = a7 + 1
	fF = int32(*(*int8)(unsafe.Add(a, uint32(tX))))
	if base.B2i32(q == tW)&base.B2i32(fF&tW != -96)|base.B2i32(q == -19)&base.B2i32(-97 < fF)|(base.B2i32(q == -16)&base.B2i32(fF < -112)|base.B2i32(q == -12)&base.B2i32(-113 < fF)) != 0 {
		goto j
	}
	tY = q & 255
	if uint32(q) <= 4294967231 {
		goto aF
	}
	Qm = int32(*(*int8)(unsafe.Add(a, uint32(tX))))
	if -64 <= Qm {
		goto j
	}
	if al == 2 {
		goto aF
	}
	Qn = int32(*(*int8)(unsafe.Add(a, uint32(a7+2))))
	if -65 < Qn {
		goto j
	}
	if al == 3 {
		goto aF
	}
	Qo = int32(*(*int8)(unsafe.Add(a, uint32(a7+3))))
	if -65 < Qo {
		goto j
	}
	if al == 1 {
		ul = tY
		um = fD
		un = fE
		goto fT
	}
aF:
	tZ = -1
	t0 = int32(int64(tZ<<(uint(7-al)%32))^int64(tZ)) & tY
	kK = al - 1
	t1 = kK & 3
	if t1 != 0 {
		goto fU
	}
	t9 = a7
	kO = t0
	ua = kK
	ub = fD
	uc = fE
fV:
	ud = 2
	Qq = *(*int32)(unsafe.Add(a, uint32(al<<(uint(ud)%32))+uint32(_consts[26])))
	if 3 <= uint32(al-ud) {
		goto fW
	}
	fH = kO
	cd = ub
	fI = uc
fX:
	if base.B2i32(fI&67108832 == 864)|base.B2i32(uint32(fH) < uint32(Qq)) != 0 {
		goto bY
	}
	if 65536 <= uint32(cd) {
		goto fY
	}
	ul = fH
	um = cd
	un = fI
fT:
	uo = 1
	Qv = int32(*(*uint16)(unsafe.Add(a, uint32(a5+cb<<(uint(uo)%32)))))
	if Qv == ul&65535 {
		ur = uo
		us = um
		ut = un
		goto bZ
	}
	fJ = 0
aG:
	if fJ != 0 {
		h = c
		i = dR
		goto a
	}
bX:
	ZB = *(*int64)(unsafe.Add(a, uint32(aN)+32))
	if ZB != jH {
		goto b0
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aN)+40))
	Qy = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	uA = *(*int32)(unsafe.Add(a, uint32(dV)))
	if uA&64 != 0 {
		goto fZ
	}
	a8 = Qy
f0:
	if uA&1024 != 0 {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	ve = c + 80
	k1 = 0
	vf = *(*int32)(unsafe.Add(a, uint32(ve)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(ve)))
	if vf == k2 {
		goto f2
	}
	fR = vf - k2
	cg = 0
	ch = k1
	fS = k1
	fT = k1
f3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = cg + k2
	s = int32(*(*int8)(unsafe.Add(a, uint32(ba))))
	if 0 <= s {
		goto f4
	}
	vg = 255
	if uint32((base.I32_clz((s^-1)&vg)-29)&vg) <= 252 {
		goto k
	}
	an = base.I32_clz(s<<24 ^ -1)
	vh = cg + an
	if uint32(fR) < uint32(vh) {
		goto f5
	}
	vk = -32
	vl = ba + 1
	fU = int32(*(*int8)(unsafe.Add(a, uint32(vl))))
	if base.B2i32(s == vk)&base.B2i32(fU&vk != -96)|base.B2i32(s == -19)&base.B2i32(-97 < fU)|(base.B2i32(s == -16)&base.B2i32(fU < -112)|base.B2i32(s == -12)&base.B2i32(-113 < fU)) != 0 {
		goto k
	}
	vm = s & 255
	if uint32(s) <= 4294967231 {
		goto aH
	}
	QL = int32(*(*int8)(unsafe.Add(a, uint32(vl))))
	if -64 <= QL {
		goto k
	}
	if an == 2 {
		goto aH
	}
	QM = int32(*(*int8)(unsafe.Add(a, uint32(ba+2))))
	if -65 < QM {
		goto k
	}
	if an == 3 {
		goto aH
	}
	QN = int32(*(*int8)(unsafe.Add(a, uint32(ba+3))))
	if -65 < QN {
		goto k
	}
	if an == 1 {
		vJ = vm
		vK = fS
		vL = fT
		goto f6
	}
aH:
	vn = -1
	vo = int32(int64(vn<<(uint(7-an)%32))^int64(vn)) & vm
	k3 = an - 1
	vp = k3 & 3
	if vp != 0 {
		goto f7
	}
	vx = ba
	k7 = vo
	vy = k3
	vz = fS
	vA = fT
f8:
	vB = 2
	QP = *(*int32)(unsafe.Add(a, uint32(an<<(uint(vB)%32))+uint32(_consts[26])))
	if 3 <= uint32(an-vB) {
		goto f9
	}
	fW = k7
	cj = vz
	fX = vA
ga:
	if base.B2i32(fX&67108832 == 864)|base.B2i32(uint32(fW) < uint32(QP)) != 0 {
		goto b1
	}
	if 65536 <= uint32(cj) {
		goto gb
	}
	vJ = fW
	vK = cj
	vL = fX
f6:
	vM = 1
	QU = int32(*(*uint16)(unsafe.Add(a, uint32(a8+ch<<(uint(vM)%32)))))
	if QU == vJ&65535 {
		vP = vM
		vQ = vK
		vR = vL
		goto b2
	}
	fY = 0
aI:
	if fY != 0 {
		h = c
		i = dV
		goto a
	}
b0:
	la = 0
	ZC = *(*int64)(unsafe.Add(a, uint32(aN)+48))
	if ZC != jH {
		cq = b1
		cr = la
		goto K
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aN)+56))
	QX = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	vY = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if vY&64 != 0 {
		goto gc
	}
	bb = QX
gd:
	if vY&1024 != 0 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	wC = c + 80
	ll = 0
	wD = *(*int32)(unsafe.Add(a, uint32(wC)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(wC)))
	if wD == lm {
		goto gf
	}
	f6 = wD - lm
	cm = 0
	cn = ll
	f7 = ll
	f8 = ll
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = cm + lm
	u = int32(*(*int8)(unsafe.Add(a, uint32(bd))))
	if 0 <= u {
		goto gh
	}
	wE = 255
	if uint32((base.I32_clz((u^-1)&wE)-29)&wE) <= 252 {
		goto l
	}
	ap = base.I32_clz(u<<24 ^ -1)
	wF = cm + ap
	if uint32(f6) < uint32(wF) {
		goto gi
	}
	wI = -32
	wJ = bd + 1
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(wJ))))
	if base.B2i32(u == wI)&base.B2i32(f9&wI != -96)|base.B2i32(u == -19)&base.B2i32(-97 < f9)|(base.B2i32(u == -16)&base.B2i32(f9 < -112)|base.B2i32(u == -12)&base.B2i32(-113 < f9)) != 0 {
		goto l
	}
	wK = u & 255
	if uint32(u) <= 4294967231 {
		goto aJ
	}
	Ra = int32(*(*int8)(unsafe.Add(a, uint32(wJ))))
	if -64 <= Ra {
		goto l
	}
	if ap == 2 {
		goto aJ
	}
	Rb = int32(*(*int8)(unsafe.Add(a, uint32(bd+2))))
	if -65 < Rb {
		goto l
	}
	if ap == 3 {
		goto aJ
	}
	Rc = int32(*(*int8)(unsafe.Add(a, uint32(bd+3))))
	if -65 < Rc {
		goto l
	}
	if ap == 1 {
		w7 = wK
		w8 = f7
		w9 = f8
		goto gj
	}
aJ:
	wL = -1
	wM = int32(int64(wL<<(uint(7-ap)%32))^int64(wL)) & wK
	ln = ap - 1
	wN = ln & 3
	if wN != 0 {
		goto gk
	}
	wV = bd
	lr = wM
	wW = ln
	wX = f7
	wY = f8
gl:
	wZ = 2
	Re = *(*int32)(unsafe.Add(a, uint32(ap<<(uint(wZ)%32))+uint32(_consts[26])))
	if 3 <= uint32(ap-wZ) {
		goto gm
	}
	gb = lr
	cp = wX
	gc = wY
gn:
	if base.B2i32(gc&67108832 == 864)|base.B2i32(uint32(gb) < uint32(Re)) != 0 {
		goto b3
	}
	if 65536 <= uint32(cp) {
		goto gp
	}
	w7 = gb
	w8 = cp
	w9 = gc
gj:
	xa = 1
	Rj = int32(*(*uint16)(unsafe.Add(a, uint32(bb+cn<<(uint(xa)%32)))))
	if Rj == w7&65535 {
		xd = xa
		xe = w8
		xf = w9
		goto b4
	}
	gd = 0
aK:
	if gd != 0 {
		h = c
		i = dZ
		goto a
	}
	cq = b1
	cr = la
	goto K
dD:
	ff = -1
	goto dE
fz:
	a2 = dN + 8
	goto fA
fB:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	rP = c + 80
	kf = 0
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(rP)))
	if rQ == kg {
		goto gq
	}
	fg = rQ - kg
	b2 = 0
	fh = kf
	fi = kf
	fj = kf
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = b2 + kg
	n = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	if 0 <= n {
		goto gs
	}
	rR = 255
	if uint32((base.I32_clz((n^-1)&rR)-29)&rR) <= 252 {
		goto m
	}
	ai = base.I32_clz(n<<24 ^ -1)
	rS = b2 + ai
	if uint32(fg) < uint32(rS) {
		goto gt
	}
	rV = -32
	rW = a3 + 1
	fk = int32(*(*int8)(unsafe.Add(a, uint32(rW))))
	if base.B2i32(n == rV)&base.B2i32(fk&rV != -96)|base.B2i32(n == -19)&base.B2i32(-97 < fk)|(base.B2i32(n == -16)&base.B2i32(fk < -112)|base.B2i32(n == -12)&base.B2i32(-113 < fk)) != 0 {
		goto m
	}
	rX = n & 255
	if uint32(n) <= 4294967231 {
		goto aL
	}
	PM = int32(*(*int8)(unsafe.Add(a, uint32(rW))))
	if -64 <= PM {
		goto m
	}
	if ai == 2 {
		goto aL
	}
	PN = int32(*(*int8)(unsafe.Add(a, uint32(a3+2))))
	if -65 < PN {
		goto m
	}
	if ai == 3 {
		goto aL
	}
	PO = int32(*(*int8)(unsafe.Add(a, uint32(a3+3))))
	if -65 < PO {
		goto m
	}
	if ai == 1 {
		sk = rX
		sl = fi
		sm = fj
		goto gu
	}
aL:
	rY = -1
	rZ = int32(int64(rY<<(uint(7-ai)%32))^int64(rY)) & rX
	kh = ai - 1
	r0 = kh & 3
	if r0 != 0 {
		goto gv
	}
	r8 = a3
	kl = rZ
	r9 = kh
	sa = fi
	sb = fj
gw:
	sc = 2
	PQ = *(*int32)(unsafe.Add(a, uint32(ai<<(uint(sc)%32))+uint32(_consts[26])))
	if 3 <= uint32(ai-sc) {
		goto gx
	}
	kn = kl
	fm = sa
	ko = sb
gy:
	if base.B2i32(ko&67108832 == 864)|base.B2i32(uint32(kn) < uint32(PQ)) != 0 {
		goto b5
	}
	if 65536 <= uint32(fm) {
		goto gz
	}
	sk = kn
	sl = fm
	sm = ko
gu:
	PV = int32(*(*uint8)(unsafe.Add(a, uint32(a2+fh))))
	if sk == PV {
		goto gA
	}
	dP = 0
Q:
	if dP == 0 {
		goto bU
	}
	h = c
	i = dN
	goto a
gq:
	dP = 1
	goto Q
m:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
gB:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
gC:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
gD:
	dP = 1
	goto Q
b6:
	sq = 1
	sr = sn + sq
	if uint32(sr) < uint32(fg) {
		b2 = sr
		fh = fh + sq
		fi = so
		fj = sp
		goto gr
	}
	goto gD
gs:
	PL = int32(*(*uint8)(unsafe.Add(a, uint32(a2+fh))))
	if PL == n&255 {
		sn = b2
		so = fi
		sp = fj
		goto b6
	}
	dP = 0
	goto Q
gt:
	if uint32(fg) < uint32(b2+2) {
		goto gC
	}
	rT = -32
	dO = int32(*(*int8)(unsafe.Add(a, uint32(a3+1))))
	rU = -112
	if base.B2i32(n == rT)&base.B2i32(dO&rT != -96)|base.B2i32(n == -19)&base.B2i32(-97 < dO)|(base.B2i32(n == -16)&base.B2i32(dO < rU)|base.B2i32(n == -12)&base.B2i32(rU <= dO))|(base.B2i32(ai == 3)|base.B2i32(-64 <= dO)) != 0 {
		goto m
	}
	if uint32(fg) < uint32(b2+3) {
		goto gB
	}
	goto m
gA:
	sn = rS - 1
	so = sl
	sp = sm
	goto b6
b5:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
gz:
	if 1114112 <= uint32(fm) {
		goto b5
	}
	dP = 0
	goto Q
gv:
	r1 = a3
	ki = rZ
	r2 = kh
	r3 = r0
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r4 = ki << 6
	kj = 1
	kk = r1 + kj
	PP = int32(*(*uint8)(unsafe.Add(a, uint32(kk))))
	r5 = r4 | PP&63
	r6 = r2 - kj
	r7 = r3 - kj
	if r7 != 0 {
		r1 = kk
		ki = r5
		r2 = r6
		r3 = r7
		goto gE
	}
	r8 = kk
	kl = r5
	r9 = r6
	sa = r4
	sb = ki
	goto gw
gx:
	b3 = r8 + 4
	sd = kl
	se = r9
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	PR = int32(*(*uint8)(unsafe.Add(a, uint32(b3-1))))
	fl = 63
	PS = int32(*(*uint8)(unsafe.Add(a, uint32(b3-2))))
	PT = int32(*(*uint8)(unsafe.Add(a, uint32(b3-3))))
	km = 6
	sf = PR&fl | (PS&fl|(sd<<12|PT&fl<<(uint(km)%32)))<<(uint(km)%32)
	sg = sf << (uint(km) % 32)
	PU = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	sh = sg | PU&fl
	si = 4
	sj = se - si
	if sj != 0 {
		b3 = b3 + si
		sd = sh
		se = sj
		goto gF
	}
	kn = sh
	fm = sg
	ko = sf
	goto gy
fC:
	fu = 1
	goto aE
i:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
gG:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
gH:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
gI:
	fu = kx
	goto aE
aM:
	goto gI
b7:
	ta = 1
	tb = s6 + ta
	if uint32(tb) < uint32(fn) {
		b4 = tb
		b5 = s9
		fo = s7
		fp = s8
		goto fD
	}
	kx = ta
	goto aM
fE:
	PW = int32(*(*uint16)(unsafe.Add(a, uint32(a2+b5<<1))))
	if PW == o&65535 {
		s6 = b4
		s7 = fo
		s8 = fp
		s9 = b5 + 1
		goto b7
	}
	fu = 0
	goto aE
fF:
	if uint32(fn) < uint32(b4+2) {
		goto gH
	}
	sw = -32
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(a4+1))))
	sx = -112
	if base.B2i32(o == sw)&base.B2i32(dQ&sw != -96)|base.B2i32(o == -19)&base.B2i32(-97 < dQ)|(base.B2i32(o == -16)&base.B2i32(dQ < sx)|base.B2i32(o == -12)&base.B2i32(sx <= dQ))|(base.B2i32(aj == 3)|base.B2i32(-64 <= dQ)) != 0 {
		goto i
	}
	if uint32(fn) < uint32(b4+3) {
		goto gG
	}
	goto i
bW:
	s6 = sv - 1
	s7 = s4
	s8 = s5
	s9 = s3 + b5
	goto b7
fL:
	if 1114111 < uint32(b7) {
		goto bV
	}
	s1 = 0
	s2 = b5 << 1
	P7 = int32(*(*uint16)(unsafe.Add(a, uint32(a2+s2))))
	if P7 != (int32(uint32(b7)>>10)-10304)&65535 {
		kx = s1
		goto aM
	}
	P8 = int32(*(*uint16)(unsafe.Add(a, uint32(s2+(a2+2)))))
	if P8 != (fs|56320)&57343 {
		kx = s1
		goto aM
	}
	s3 = 2
	s4 = b7
	s5 = ft
	goto bW
fH:
	sE = a4
	ks = sC
	sF = kr
	sG = sD
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sH = ks << 6
	kt = 1
	ku = sE + kt
	P0 = int32(*(*uint8)(unsafe.Add(a, uint32(ku))))
	sI = sH | P0&63
	sJ = sF - kt
	sK = sG - kt
	if sK != 0 {
		sE = ku
		ks = sI
		sF = sJ
		sG = sK
		goto gJ
	}
	sL = ku
	kv = sI
	sM = sJ
	sN = sH
	sO = ks
	goto fI
fJ:
	b6 = sL + 4
	sQ = kv
	sR = sM
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P2 = int32(*(*uint8)(unsafe.Add(a, uint32(b6-1))))
	fr = 63
	P3 = int32(*(*uint8)(unsafe.Add(a, uint32(b6-2))))
	P4 = int32(*(*uint8)(unsafe.Add(a, uint32(b6-3))))
	kw = 6
	sS = P2&fr | (P3&fr|(sQ<<12|P4&fr<<(uint(kw)%32)))<<(uint(kw)%32)
	sT = sS << (uint(kw) % 32)
	P5 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	sU = sT | P5&fr
	sV = 4
	sW = sR - sV
	if sW != 0 {
		b6 = b6 + sV
		sQ = sU
		sR = sW
		goto gK
	}
	fs = sU
	b7 = sT
	ft = sS
	goto fK
fM:
	a5 = dR + 8
	goto fN
fO:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	td = c + 80
	ky = 0
	te = *(*int32)(unsafe.Add(a, uint32(td)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(td)))
	if te == kz {
		goto gL
	}
	fv = te - kz
	b8 = 0
	fw = ky
	fx = ky
	fy = ky
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = b8 + kz
	p = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	if 0 <= p {
		goto gN
	}
	tf = 255
	if uint32((base.I32_clz((p^-1)&tf)-29)&tf) <= 252 {
		goto n
	}
	ak = base.I32_clz(p<<24 ^ -1)
	tg = b8 + ak
	if uint32(fv) < uint32(tg) {
		goto gO
	}
	tj = -32
	tk = a6 + 1
	fz = int32(*(*int8)(unsafe.Add(a, uint32(tk))))
	if base.B2i32(p == tj)&base.B2i32(fz&tj != -96)|base.B2i32(p == -19)&base.B2i32(-97 < fz)|(base.B2i32(p == -16)&base.B2i32(fz < -112)|base.B2i32(p == -12)&base.B2i32(-113 < fz)) != 0 {
		goto n
	}
	tl = p & 255
	if uint32(p) <= 4294967231 {
		goto aN
	}
	Qb = int32(*(*int8)(unsafe.Add(a, uint32(tk))))
	if -64 <= Qb {
		goto n
	}
	if ak == 2 {
		goto aN
	}
	Qc = int32(*(*int8)(unsafe.Add(a, uint32(a6+2))))
	if -65 < Qc {
		goto n
	}
	if ak == 3 {
		goto aN
	}
	Qd = int32(*(*int8)(unsafe.Add(a, uint32(a6+3))))
	if -65 < Qd {
		goto n
	}
	if ak == 1 {
		tI = tl
		tJ = fx
		tK = fy
		goto gP
	}
aN:
	tm = -1
	tn = int32(int64(tm<<(uint(7-ak)%32))^int64(tm)) & tl
	kA = ak - 1
	to = kA & 3
	if to != 0 {
		goto gQ
	}
	tw = a6
	kE = tn
	tx = kA
	ty = fx
	tz = fy
gR:
	tA = 2
	Qf = *(*int32)(unsafe.Add(a, uint32(ak<<(uint(tA)%32))+uint32(_consts[26])))
	if 3 <= uint32(ak-tA) {
		goto gS
	}
	kG = kE
	fB = ty
	kH = tz
gT:
	if base.B2i32(kH&67108832 == 864)|base.B2i32(uint32(kG) < uint32(Qf)) != 0 {
		goto b8
	}
	if 65536 <= uint32(fB) {
		goto gU
	}
	tI = kG
	tJ = fB
	tK = kH
gP:
	Qk = int32(*(*uint8)(unsafe.Add(a, uint32(a5+fw))))
	if tI == Qk {
		goto gV
	}
	dT = 0
R:
	if dT == 0 {
		goto bX
	}
	h = c
	i = dR
	goto a
gL:
	dT = 1
	goto R
n:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
gW:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
gX:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
gY:
	dT = 1
	goto R
b9:
	tO = 1
	tP = tL + tO
	if uint32(tP) < uint32(fv) {
		b8 = tP
		fw = fw + tO
		fx = tM
		fy = tN
		goto gM
	}
	goto gY
gN:
	Qa = int32(*(*uint8)(unsafe.Add(a, uint32(a5+fw))))
	if Qa == p&255 {
		tL = b8
		tM = fx
		tN = fy
		goto b9
	}
	dT = 0
	goto R
gO:
	if uint32(fv) < uint32(b8+2) {
		goto gX
	}
	th = -32
	dS = int32(*(*int8)(unsafe.Add(a, uint32(a6+1))))
	ti = -112
	if base.B2i32(p == th)&base.B2i32(dS&th != -96)|base.B2i32(p == -19)&base.B2i32(-97 < dS)|(base.B2i32(p == -16)&base.B2i32(dS < ti)|base.B2i32(p == -12)&base.B2i32(ti <= dS))|(base.B2i32(ak == 3)|base.B2i32(-64 <= dS)) != 0 {
		goto n
	}
	if uint32(fv) < uint32(b8+3) {
		goto gW
	}
	goto n
gV:
	tL = tg - 1
	tM = tJ
	tN = tK
	goto b9
b8:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
gU:
	if 1114112 <= uint32(fB) {
		goto b8
	}
	dT = 0
	goto R
gQ:
	tp = a6
	kB = tn
	tq = kA
	tr = to
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ts = kB << 6
	kC = 1
	kD = tp + kC
	Qe = int32(*(*uint8)(unsafe.Add(a, uint32(kD))))
	tt = ts | Qe&63
	tu = tq - kC
	tv = tr - kC
	if tv != 0 {
		tp = kD
		kB = tt
		tq = tu
		tr = tv
		goto gZ
	}
	tw = kD
	kE = tt
	tx = tu
	ty = ts
	tz = kB
	goto gR
gS:
	b9 = tw + 4
	tB = kE
	tC = tx
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Qg = int32(*(*uint8)(unsafe.Add(a, uint32(b9-1))))
	fA = 63
	Qh = int32(*(*uint8)(unsafe.Add(a, uint32(b9-2))))
	Qi = int32(*(*uint8)(unsafe.Add(a, uint32(b9-3))))
	kF = 6
	tD = Qg&fA | (Qh&fA|(tB<<12|Qi&fA<<(uint(kF)%32)))<<(uint(kF)%32)
	tE = tD << (uint(kF) % 32)
	Qj = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	tF = tE | Qj&fA
	tG = 4
	tH = tC - tG
	if tH != 0 {
		b9 = b9 + tG
		tB = tF
		tC = tH
		goto g0
	}
	kG = tF
	fB = tE
	kH = tD
	goto gT
fP:
	fJ = 1
	goto aG
j:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
g1:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
g2:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
g3:
	fJ = kQ
	goto aG
aO:
	goto g3
ca:
	uy = 1
	uz = uu + uy
	if uint32(uz) < uint32(fC) {
		ca = uz
		cb = ux
		fD = uv
		fE = uw
		goto fQ
	}
	kQ = uy
	goto aO
fR:
	Ql = int32(*(*uint16)(unsafe.Add(a, uint32(a5+cb<<1))))
	if Ql == q&65535 {
		uu = ca
		uv = fD
		uw = fE
		ux = cb + 1
		goto ca
	}
	fJ = 0
	goto aG
fS:
	if uint32(fC) < uint32(ca+2) {
		goto g2
	}
	tU = -32
	dU = int32(*(*int8)(unsafe.Add(a, uint32(a7+1))))
	tV = -112
	if base.B2i32(q == tU)&base.B2i32(dU&tU != -96)|base.B2i32(q == -19)&base.B2i32(-97 < dU)|(base.B2i32(q == -16)&base.B2i32(dU < tV)|base.B2i32(q == -12)&base.B2i32(tV <= dU))|(base.B2i32(al == 3)|base.B2i32(-64 <= dU)) != 0 {
		goto j
	}
	if uint32(fC) < uint32(ca+3) {
		goto g1
	}
	goto j
bZ:
	uu = tT - 1
	uv = us
	uw = ut
	ux = ur + cb
	goto ca
fY:
	if 1114111 < uint32(cd) {
		goto bY
	}
	up = 0
	uq = cb << 1
	Qw = int32(*(*uint16)(unsafe.Add(a, uint32(a5+uq))))
	if Qw != (int32(uint32(cd)>>10)-10304)&65535 {
		kQ = up
		goto aO
	}
	Qx = int32(*(*uint16)(unsafe.Add(a, uint32(uq+(a5+2)))))
	if Qx != (fH|56320)&57343 {
		kQ = up
		goto aO
	}
	ur = 2
	us = cd
	ut = fI
	goto bZ
fU:
	t2 = a7
	kL = t0
	t3 = kK
	t4 = t1
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t5 = kL << 6
	kM = 1
	kN = t2 + kM
	Qp = int32(*(*uint8)(unsafe.Add(a, uint32(kN))))
	t6 = t5 | Qp&63
	t7 = t3 - kM
	t8 = t4 - kM
	if t8 != 0 {
		t2 = kN
		kL = t6
		t3 = t7
		t4 = t8
		goto g4
	}
	t9 = kN
	kO = t6
	ua = t7
	ub = t5
	uc = kL
	goto fV
fW:
	cc = t9 + 4
	ue = kO
	uf = ua
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Qr = int32(*(*uint8)(unsafe.Add(a, uint32(cc-1))))
	fG = 63
	Qs = int32(*(*uint8)(unsafe.Add(a, uint32(cc-2))))
	Qt = int32(*(*uint8)(unsafe.Add(a, uint32(cc-3))))
	kP = 6
	ug = Qr&fG | (Qs&fG|(ue<<12|Qt&fG<<(uint(kP)%32)))<<(uint(kP)%32)
	uh = ug << (uint(kP) % 32)
	Qu = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	ui = uh | Qu&fG
	uj = 4
	uk = uf - uj
	if uk != 0 {
		cc = cc + uj
		ue = ui
		uf = uk
		goto g5
	}
	fH = ui
	cd = uh
	fI = ug
	goto fX
fZ:
	a8 = dV + 8
	goto f0
f1:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	uB = c + 80
	kR = 0
	uC = *(*int32)(unsafe.Add(a, uint32(uB)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(uB)))
	if uC == kS {
		goto g6
	}
	fK = uC - kS
	ce = 0
	fL = kR
	fM = kR
	fN = kR
g7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = ce + kS
	r = int32(*(*int8)(unsafe.Add(a, uint32(a9))))
	if 0 <= r {
		goto g8
	}
	uD = 255
	if uint32((base.I32_clz((r^-1)&uD)-29)&uD) <= 252 {
		goto o
	}
	am = base.I32_clz(r<<24 ^ -1)
	uE = ce + am
	if uint32(fK) < uint32(uE) {
		goto g9
	}
	uH = -32
	uI = a9 + 1
	fO = int32(*(*int8)(unsafe.Add(a, uint32(uI))))
	if base.B2i32(r == uH)&base.B2i32(fO&uH != -96)|base.B2i32(r == -19)&base.B2i32(-97 < fO)|(base.B2i32(r == -16)&base.B2i32(fO < -112)|base.B2i32(r == -12)&base.B2i32(-113 < fO)) != 0 {
		goto o
	}
	uJ = r & 255
	if uint32(r) <= 4294967231 {
		goto aP
	}
	QA = int32(*(*int8)(unsafe.Add(a, uint32(uI))))
	if -64 <= QA {
		goto o
	}
	if am == 2 {
		goto aP
	}
	QB = int32(*(*int8)(unsafe.Add(a, uint32(a9+2))))
	if -65 < QB {
		goto o
	}
	if am == 3 {
		goto aP
	}
	QC = int32(*(*int8)(unsafe.Add(a, uint32(a9+3))))
	if -65 < QC {
		goto o
	}
	if am == 1 {
		u6 = uJ
		u7 = fM
		u8 = fN
		goto ha
	}
aP:
	uK = -1
	uL = int32(int64(uK<<(uint(7-am)%32))^int64(uK)) & uJ
	kT = am - 1
	uM = kT & 3
	if uM != 0 {
		goto hb
	}
	uU = a9
	kX = uL
	uV = kT
	uW = fM
	uX = fN
hc:
	uY = 2
	QE = *(*int32)(unsafe.Add(a, uint32(am<<(uint(uY)%32))+uint32(_consts[26])))
	if 3 <= uint32(am-uY) {
		goto hd
	}
	kZ = kX
	fQ = uW
	k0 = uX
he:
	if base.B2i32(k0&67108832 == 864)|base.B2i32(uint32(kZ) < uint32(QE)) != 0 {
		goto cb
	}
	if 65536 <= uint32(fQ) {
		goto hf
	}
	u6 = kZ
	u7 = fQ
	u8 = k0
ha:
	QJ = int32(*(*uint8)(unsafe.Add(a, uint32(a8+fL))))
	if u6 == QJ {
		goto hg
	}
	dX = 0
S:
	if dX == 0 {
		goto b0
	}
	h = c
	i = dV
	goto a
g6:
	dX = 1
	goto S
o:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
hh:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
hi:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
hj:
	dX = 1
	goto S
cc:
	vc = 1
	vd = u9 + vc
	if uint32(vd) < uint32(fK) {
		ce = vd
		fL = fL + vc
		fM = va
		fN = vb
		goto g7
	}
	goto hj
g8:
	Qz = int32(*(*uint8)(unsafe.Add(a, uint32(a8+fL))))
	if Qz == r&255 {
		u9 = ce
		va = fM
		vb = fN
		goto cc
	}
	dX = 0
	goto S
g9:
	if uint32(fK) < uint32(ce+2) {
		goto hi
	}
	uF = -32
	dW = int32(*(*int8)(unsafe.Add(a, uint32(a9+1))))
	uG = -112
	if base.B2i32(r == uF)&base.B2i32(dW&uF != -96)|base.B2i32(r == -19)&base.B2i32(-97 < dW)|(base.B2i32(r == -16)&base.B2i32(dW < uG)|base.B2i32(r == -12)&base.B2i32(uG <= dW))|(base.B2i32(am == 3)|base.B2i32(-64 <= dW)) != 0 {
		goto o
	}
	if uint32(fK) < uint32(ce+3) {
		goto hh
	}
	goto o
hg:
	u9 = uE - 1
	va = u7
	vb = u8
	goto cc
cb:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
hf:
	if 1114112 <= uint32(fQ) {
		goto cb
	}
	dX = 0
	goto S
hb:
	uN = a9
	kU = uL
	uO = kT
	uP = uM
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uQ = kU << 6
	kV = 1
	kW = uN + kV
	QD = int32(*(*uint8)(unsafe.Add(a, uint32(kW))))
	uR = uQ | QD&63
	uS = uO - kV
	uT = uP - kV
	if uT != 0 {
		uN = kW
		kU = uR
		uO = uS
		uP = uT
		goto hk
	}
	uU = kW
	kX = uR
	uV = uS
	uW = uQ
	uX = kU
	goto hc
hd:
	cf = uU + 4
	uZ = kX
	u0 = uV
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QF = int32(*(*uint8)(unsafe.Add(a, uint32(cf-1))))
	fP = 63
	QG = int32(*(*uint8)(unsafe.Add(a, uint32(cf-2))))
	QH = int32(*(*uint8)(unsafe.Add(a, uint32(cf-3))))
	kY = 6
	u1 = QF&fP | (QG&fP|(uZ<<12|QH&fP<<(uint(kY)%32)))<<(uint(kY)%32)
	u2 = u1 << (uint(kY) % 32)
	QI = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	u3 = u2 | QI&fP
	u4 = 4
	u5 = u0 - u4
	if u5 != 0 {
		cf = cf + u4
		uZ = u3
		u0 = u5
		goto hl
	}
	kZ = u3
	fQ = u2
	k0 = u1
	goto he
f2:
	fY = 1
	goto aI
k:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
hm:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
hn:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
ho:
	fY = k9
	goto aI
aQ:
	goto ho
cd:
	vW = 1
	vX = vS + vW
	if uint32(vX) < uint32(fR) {
		cg = vX
		ch = vV
		fS = vT
		fT = vU
		goto f3
	}
	k9 = vW
	goto aQ
f4:
	QK = int32(*(*uint16)(unsafe.Add(a, uint32(a8+ch<<1))))
	if QK == s&65535 {
		vS = cg
		vT = fS
		vU = fT
		vV = ch + 1
		goto cd
	}
	fY = 0
	goto aI
f5:
	if uint32(fR) < uint32(cg+2) {
		goto hn
	}
	vi = -32
	dY = int32(*(*int8)(unsafe.Add(a, uint32(ba+1))))
	vj = -112
	if base.B2i32(s == vi)&base.B2i32(dY&vi != -96)|base.B2i32(s == -19)&base.B2i32(-97 < dY)|(base.B2i32(s == -16)&base.B2i32(dY < vj)|base.B2i32(s == -12)&base.B2i32(vj <= dY))|(base.B2i32(an == 3)|base.B2i32(-64 <= dY)) != 0 {
		goto k
	}
	if uint32(fR) < uint32(cg+3) {
		goto hm
	}
	goto k
b2:
	vS = vh - 1
	vT = vQ
	vU = vR
	vV = vP + ch
	goto cd
gb:
	if 1114111 < uint32(cj) {
		goto b1
	}
	vN = 0
	vO = ch << 1
	QV = int32(*(*uint16)(unsafe.Add(a, uint32(a8+vO))))
	if QV != (int32(uint32(cj)>>10)-10304)&65535 {
		k9 = vN
		goto aQ
	}
	QW = int32(*(*uint16)(unsafe.Add(a, uint32(vO+(a8+2)))))
	if QW != (fW|56320)&57343 {
		k9 = vN
		goto aQ
	}
	vP = 2
	vQ = cj
	vR = fX
	goto b2
f7:
	vq = ba
	k4 = vo
	vr = k3
	vs = vp
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vt = k4 << 6
	k5 = 1
	k6 = vq + k5
	QO = int32(*(*uint8)(unsafe.Add(a, uint32(k6))))
	vu = vt | QO&63
	vv = vr - k5
	vw = vs - k5
	if vw != 0 {
		vq = k6
		k4 = vu
		vr = vv
		vs = vw
		goto hp
	}
	vx = k6
	k7 = vu
	vy = vv
	vz = vt
	vA = k4
	goto f8
f9:
	ci = vx + 4
	vC = k7
	vD = vy
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QQ = int32(*(*uint8)(unsafe.Add(a, uint32(ci-1))))
	fV = 63
	QR = int32(*(*uint8)(unsafe.Add(a, uint32(ci-2))))
	QS = int32(*(*uint8)(unsafe.Add(a, uint32(ci-3))))
	k8 = 6
	vE = QQ&fV | (QR&fV|(vC<<12|QS&fV<<(uint(k8)%32)))<<(uint(k8)%32)
	vF = vE << (uint(k8) % 32)
	QT = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	vG = vF | QT&fV
	vH = 4
	vI = vD - vH
	if vI != 0 {
		ci = ci + vH
		vC = vG
		vD = vI
		goto hq
	}
	fW = vG
	cj = vF
	fX = vE
	goto ga
gc:
	bb = dZ + 8
	goto gd
ge:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	vZ = c + 80
	lb = 0
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)+4))
	lc = *(*int32)(unsafe.Add(a, uint32(vZ)))
	if v0 == lc {
		goto hr
	}
	fZ = v0 - lc
	ck = 0
	f0 = lb
	f1 = lb
	f2 = lb
hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = ck + lc
	t = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	if 0 <= t {
		goto ht
	}
	v1 = 255
	if uint32((base.I32_clz((t^-1)&v1)-29)&v1) <= 252 {
		goto p
	}
	ao = base.I32_clz(t<<24 ^ -1)
	v2 = ck + ao
	if uint32(fZ) < uint32(v2) {
		goto hu
	}
	v5 = -32
	v6 = bc + 1
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(v6))))
	if base.B2i32(t == v5)&base.B2i32(f3&v5 != -96)|base.B2i32(t == -19)&base.B2i32(-97 < f3)|(base.B2i32(t == -16)&base.B2i32(f3 < -112)|base.B2i32(t == -12)&base.B2i32(-113 < f3)) != 0 {
		goto p
	}
	v7 = t & 255
	if uint32(t) <= 4294967231 {
		goto aR
	}
	QZ = int32(*(*int8)(unsafe.Add(a, uint32(v6))))
	if -64 <= QZ {
		goto p
	}
	if ao == 2 {
		goto aR
	}
	Q0 = int32(*(*int8)(unsafe.Add(a, uint32(bc+2))))
	if -65 < Q0 {
		goto p
	}
	if ao == 3 {
		goto aR
	}
	Q1 = int32(*(*int8)(unsafe.Add(a, uint32(bc+3))))
	if -65 < Q1 {
		goto p
	}
	if ao == 1 {
		wu = v7
		wv = f1
		ww = f2
		goto hv
	}
aR:
	v8 = -1
	v9 = int32(int64(v8<<(uint(7-ao)%32))^int64(v8)) & v7
	ld = ao - 1
	wa = ld & 3
	if wa != 0 {
		goto hw
	}
	wi = bc
	lh = v9
	wj = ld
	wk = f1
	wl = f2
hx:
	wm = 2
	Q3 = *(*int32)(unsafe.Add(a, uint32(ao<<(uint(wm)%32))+uint32(_consts[26])))
	if 3 <= uint32(ao-wm) {
		goto hy
	}
	lj = lh
	f5 = wk
	lk = wl
hz:
	if base.B2i32(lk&67108832 == 864)|base.B2i32(uint32(lj) < uint32(Q3)) != 0 {
		goto ce
	}
	if 65536 <= uint32(f5) {
		goto hA
	}
	wu = lj
	wv = f5
	ww = lk
hv:
	Q8 = int32(*(*uint8)(unsafe.Add(a, uint32(bb+f0))))
	if wu == Q8 {
		goto hB
	}
	d1 = 0
T:
	if d1 == 0 {
		cq = b1
		cr = la
		goto K
	}
	h = c
	i = dZ
	goto a
hr:
	d1 = 1
	goto T
p:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
hC:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
hD:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
hE:
	d1 = 1
	goto T
cf:
	wA = 1
	wB = wx + wA
	if uint32(wB) < uint32(fZ) {
		ck = wB
		f0 = f0 + wA
		f1 = wy
		f2 = wz
		goto hs
	}
	goto hE
ht:
	QY = int32(*(*uint8)(unsafe.Add(a, uint32(bb+f0))))
	if QY == t&255 {
		wx = ck
		wy = f1
		wz = f2
		goto cf
	}
	d1 = 0
	goto T
hu:
	if uint32(fZ) < uint32(ck+2) {
		goto hD
	}
	v3 = -32
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(bc+1))))
	v4 = -112
	if base.B2i32(t == v3)&base.B2i32(d0&v3 != -96)|base.B2i32(t == -19)&base.B2i32(-97 < d0)|(base.B2i32(t == -16)&base.B2i32(d0 < v4)|base.B2i32(t == -12)&base.B2i32(v4 <= d0))|(base.B2i32(ao == 3)|base.B2i32(-64 <= d0)) != 0 {
		goto p
	}
	if uint32(fZ) < uint32(ck+3) {
		goto hC
	}
	goto p
hB:
	wx = v2 - 1
	wy = wv
	wz = ww
	goto cf
ce:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
hA:
	if 1114112 <= uint32(f5) {
		goto ce
	}
	d1 = 0
	goto T
hw:
	wb = bc
	le = v9
	wc = ld
	wd = wa
hF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	we = le << 6
	lf = 1
	lg = wb + lf
	Q2 = int32(*(*uint8)(unsafe.Add(a, uint32(lg))))
	wf = we | Q2&63
	wg = wc - lf
	wh = wd - lf
	if wh != 0 {
		wb = lg
		le = wf
		wc = wg
		wd = wh
		goto hF
	}
	wi = lg
	lh = wf
	wj = wg
	wk = we
	wl = le
	goto hx
hy:
	cl = wi + 4
	wn = lh
	wo = wj
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q4 = int32(*(*uint8)(unsafe.Add(a, uint32(cl-1))))
	f4 = 63
	Q5 = int32(*(*uint8)(unsafe.Add(a, uint32(cl-2))))
	Q6 = int32(*(*uint8)(unsafe.Add(a, uint32(cl-3))))
	li = 6
	wp = Q4&f4 | (Q5&f4|(wn<<12|Q6&f4<<(uint(li)%32)))<<(uint(li)%32)
	wq = wp << (uint(li) % 32)
	Q7 = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	wr = wq | Q7&f4
	ws = 4
	wt = wo - ws
	if wt != 0 {
		cl = cl + ws
		wn = wr
		wo = wt
		goto hG
	}
	lj = wr
	f5 = wq
	lk = wp
	goto hz
gf:
	gd = 1
	goto aK
l:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
hH:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
hI:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
hJ:
	gd = lt
	goto aK
aS:
	goto hJ
cg:
	xk = 1
	xl = xg + xk
	if uint32(xl) < uint32(f6) {
		cm = xl
		cn = xj
		f7 = xh
		f8 = xi
		goto gg
	}
	lt = xk
	goto aS
gh:
	Q9 = int32(*(*uint16)(unsafe.Add(a, uint32(bb+cn<<1))))
	if Q9 == u&65535 {
		xg = cm
		xh = f7
		xi = f8
		xj = cn + 1
		goto cg
	}
	gd = 0
	goto aK
gi:
	if uint32(f6) < uint32(cm+2) {
		goto hI
	}
	wG = -32
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(bd+1))))
	wH = -112
	if base.B2i32(u == wG)&base.B2i32(d2&wG != -96)|base.B2i32(u == -19)&base.B2i32(-97 < d2)|(base.B2i32(u == -16)&base.B2i32(d2 < wH)|base.B2i32(u == -12)&base.B2i32(wH <= d2))|(base.B2i32(ap == 3)|base.B2i32(-64 <= d2)) != 0 {
		goto l
	}
	if uint32(f6) < uint32(cm+3) {
		goto hH
	}
	goto l
b4:
	xg = wF - 1
	xh = xe
	xi = xf
	xj = xd + cn
	goto cg
gp:
	if 1114111 < uint32(cp) {
		goto b3
	}
	xb = 0
	xc = cn << 1
	Rk = int32(*(*uint16)(unsafe.Add(a, uint32(bb+xc))))
	if Rk != (int32(uint32(cp)>>10)-10304)&65535 {
		lt = xb
		goto aS
	}
	Rl = int32(*(*uint16)(unsafe.Add(a, uint32(xc+(bb+2)))))
	if Rl != (gb|56320)&57343 {
		lt = xb
		goto aS
	}
	xd = 2
	xe = cp
	xf = gc
	goto b4
gk:
	wO = bd
	lo = wM
	wP = ln
	wQ = wN
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wR = lo << 6
	lp = 1
	lq = wO + lp
	Rd = int32(*(*uint8)(unsafe.Add(a, uint32(lq))))
	wS = wR | Rd&63
	wT = wP - lp
	wU = wQ - lp
	if wU != 0 {
		wO = lq
		lo = wS
		wP = wT
		wQ = wU
		goto hK
	}
	wV = lq
	lr = wS
	wW = wT
	wX = wR
	wY = lo
	goto gl
gm:
	co = wV + 4
	w0 = lr
	w1 = wW
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rf = int32(*(*uint8)(unsafe.Add(a, uint32(co-1))))
	ga = 63
	Rg = int32(*(*uint8)(unsafe.Add(a, uint32(co-2))))
	Rh = int32(*(*uint8)(unsafe.Add(a, uint32(co-3))))
	ls = 6
	w2 = Rf&ga | (Rg&ga|(w0<<12|Rh&ga<<(uint(ls)%32)))<<(uint(ls)%32)
	w3 = w2 << (uint(ls) % 32)
	Ri = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	w4 = w3 | Ri&ga
	w5 = 4
	w6 = w1 - w5
	if w6 != 0 {
		co = co + w5
		w0 = w4
		w1 = w6
		goto hL
	}
	gb = w4
	cp = w3
	gc = w2
	goto gn
dH:
	eb = ge & -2
	goto L
dI:
	gf = xo
	goto dJ
M:
	Sh = *(*int32)(unsafe.Add(a, uint32(gP)))
	if uint32(Sh) < 2 {
		eb = d3
		goto L
	}
	ab = *(*int32)(unsafe.Add(a, uint32(ea)))
	if ab == 0 {
		goto J
	}
	md = ab & -1048576
	Si = *(*int32)(unsafe.Add(a, uint32(md)))
	if Si != 0 {
		goto J
	}
	Sj = *(*int32)(unsafe.Add(a, uint32(md)+32))
	Sk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Sj)+8))))
	if Sk != 0 {
		goto hM
	}
	Av = md - -64
	Sr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Av+int32(uint32(ab)>>6)&16380-256)))))
	Aw = int32(uint32(ab) >> 3)
	if int32(uint32(Sr)>>(uint(Aw)%32))&1 != 0 {
		goto J
	}
	Ax = 1
	Ay = Aw&131071 + Ax
	Ss = 0
	St = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Av+int32(uint32(Ay)>>3)&32764-256)))))
	if int32(uint32(St)>>(uint(Ay)%32))&Ax == Ss {
		goto J
	}
	Az = 7
	Su = int32(*(*uint8)(unsafe.Add(a, uint32(ab&-4096)+4)))
	AA = *(*int32)(unsafe.Add(a, uint32(Su<<2)+uint32(_consts[28])))
	if uint32(Az) <= uint32(AA) {
		goto hN
	}
	AB = AA
hO:
	me = ab | AB
	mf = 0
	Sv = m.G0
	au = Sv - 16
	m.G0 = au
	*(*uint8)(unsafe.Add(a, uint32(au)+12)) = uint8(mf)
	*(*uint8)(unsafe.Add(a, uint32(au)+8)) = uint8(mf)
	Sw = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(Sw+172)))
	if AC != 0 {
		goto hP
	}
	AF = mf
hQ:
	mh = me & -1048576
	Sx = *(*int32)(unsafe.Add(a, uint32(mh)))
	if Sx == 0 {
		goto hR
	}
	Sy = *(*int32)(unsafe.Add(a, uint32(me&-8-8)))
	AG = Sy & -4
hS:
	Sz = *(*int32)(unsafe.Add(a, uint32(AG)))
	SA = *(*int32)(unsafe.Add(a, uint32(Sz)+12))
	if SA != 1 {
		goto hT
	}
	AI = AF
hU:
	if AI == 0 {
		goto ch
	}
	mi = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if mi == 0 {
		goto ch
	}
	SF = 8
	SG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mi)+8))))
	SH = SG - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(mi)+8)), uint32(SH))
ch:
	m.G0 = au + 16
J:
	gQ = *(*int32)(unsafe.Add(a, uint32(ea)))
	if cr != 0 {
		h = c
		i = gQ
		goto a
	}
	ZD = int64(*(*uint32)(unsafe.Add(a, uint32(gQ)+4)))
	z = cq + T&2047<<6
	SI = *(*int32)(unsafe.Add(a, uint32(z)+40))
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = SI
	ZE = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+48)) = ZE
	ZF = *(*int64)(unsafe.Add(a, uint32(z)+16))
	ZG = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ZG
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = ZF
	SJ = *(*int32)(unsafe.Add(a, uint32(z)+24))
	SK = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = SK
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = SJ
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(T) | ZD<<32
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = gQ
	h = c
	i = gQ
	goto a
dK:
	xs = int32(1) << (uint(32-xp) % 32)
	goto dL
dM:
	bf = gh + 8
	goto dN
dO:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	xu = c + 80
	lv = 0
	xv = *(*int32)(unsafe.Add(a, uint32(xu)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(xu)))
	if xv == lw {
		goto hV
	}
	gi = xv - lw
	cs = 0
	gj = lv
	gk = lv
	gl = lv
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = cs + lw
	v = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	if 0 <= v {
		goto hX
	}
	xw = 255
	if uint32((base.I32_clz((v^-1)&xw)-29)&xw) <= 252 {
		goto q
	}
	aq = base.I32_clz(v<<24 ^ -1)
	xx = cs + aq
	if uint32(gi) < uint32(xx) {
		goto hY
	}
	xA = -32
	xB = bg + 1
	gm = int32(*(*int8)(unsafe.Add(a, uint32(xB))))
	if base.B2i32(v == xA)&base.B2i32(gm&xA != -96)|base.B2i32(v == -19)&base.B2i32(-97 < gm)|(base.B2i32(v == -16)&base.B2i32(gm < -112)|base.B2i32(v == -12)&base.B2i32(-113 < gm)) != 0 {
		goto q
	}
	xC = v & 255
	if uint32(v) <= 4294967231 {
		goto aT
	}
	Rs = int32(*(*int8)(unsafe.Add(a, uint32(xB))))
	if -64 <= Rs {
		goto q
	}
	if aq == 2 {
		goto aT
	}
	Rt = int32(*(*int8)(unsafe.Add(a, uint32(bg+2))))
	if -65 < Rt {
		goto q
	}
	if aq == 3 {
		goto aT
	}
	Ru = int32(*(*int8)(unsafe.Add(a, uint32(bg+3))))
	if -65 < Ru {
		goto q
	}
	if aq == 1 {
		xZ = xC
		x0 = gk
		x1 = gl
		goto hZ
	}
aT:
	xD = -1
	xE = int32(int64(xD<<(uint(7-aq)%32))^int64(xD)) & xC
	lx = aq - 1
	xF = lx & 3
	if xF != 0 {
		goto h0
	}
	xN = bg
	lB = xE
	xO = lx
	xP = gk
	xQ = gl
h1:
	xR = 2
	Rw = *(*int32)(unsafe.Add(a, uint32(aq<<(uint(xR)%32))+uint32(_consts[26])))
	if 3 <= uint32(aq-xR) {
		goto h2
	}
	lD = lB
	gp = xP
	lE = xQ
h3:
	if base.B2i32(lE&67108832 == 864)|base.B2i32(uint32(lD) < uint32(Rw)) != 0 {
		goto ci
	}
	if 65536 <= uint32(gp) {
		goto h4
	}
	xZ = lD
	x0 = gp
	x1 = lE
hZ:
	RB = int32(*(*uint8)(unsafe.Add(a, uint32(bf+gj))))
	if xZ == RB {
		goto h5
	}
	d5 = 0
U:
	if d5 == 0 {
		goto ao
	}
	ea = lu
	gP = gg
	goto M
hV:
	d5 = 1
	goto U
q:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
h6:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
h7:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
h8:
	d5 = 1
	goto U
cj:
	x5 = 1
	x6 = x2 + x5
	if uint32(x6) < uint32(gi) {
		cs = x6
		gj = gj + x5
		gk = x3
		gl = x4
		goto hW
	}
	goto h8
hX:
	Rr = int32(*(*uint8)(unsafe.Add(a, uint32(bf+gj))))
	if Rr == v&255 {
		x2 = cs
		x3 = gk
		x4 = gl
		goto cj
	}
	d5 = 0
	goto U
hY:
	if uint32(gi) < uint32(cs+2) {
		goto h7
	}
	xy = -32
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(bg+1))))
	xz = -112
	if base.B2i32(v == xy)&base.B2i32(d4&xy != -96)|base.B2i32(v == -19)&base.B2i32(-97 < d4)|(base.B2i32(v == -16)&base.B2i32(d4 < xz)|base.B2i32(v == -12)&base.B2i32(xz <= d4))|(base.B2i32(aq == 3)|base.B2i32(-64 <= d4)) != 0 {
		goto q
	}
	if uint32(gi) < uint32(cs+3) {
		goto h6
	}
	goto q
h5:
	x2 = xx - 1
	x3 = x0
	x4 = x1
	goto cj
ci:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
h4:
	if 1114112 <= uint32(gp) {
		goto ci
	}
	d5 = 0
	goto U
h0:
	xG = bg
	ly = xE
	xH = lx
	xI = xF
h9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xJ = ly << 6
	lz = 1
	lA = xG + lz
	Rv = int32(*(*uint8)(unsafe.Add(a, uint32(lA))))
	xK = xJ | Rv&63
	xL = xH - lz
	xM = xI - lz
	if xM != 0 {
		xG = lA
		ly = xK
		xH = xL
		xI = xM
		goto h9
	}
	xN = lA
	lB = xK
	xO = xL
	xP = xJ
	xQ = ly
	goto h1
h2:
	ct = xN + 4
	xS = lB
	xT = xO
ia:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rx = int32(*(*uint8)(unsafe.Add(a, uint32(ct-1))))
	gn = 63
	Ry = int32(*(*uint8)(unsafe.Add(a, uint32(ct-2))))
	Rz = int32(*(*uint8)(unsafe.Add(a, uint32(ct-3))))
	lC = 6
	xU = Rx&gn | (Ry&gn|(xS<<12|Rz&gn<<(uint(lC)%32)))<<(uint(lC)%32)
	xV = xU << (uint(lC) % 32)
	RA = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	xW = xV | RA&gn
	xX = 4
	xY = xT - xX
	if xY != 0 {
		ct = ct + xX
		xS = xW
		xT = xY
		goto ia
	}
	lD = xW
	gp = xV
	lE = xU
	goto h3
dP:
	gx = 1
	goto aq
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
ib:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
ic:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
id:
	gx = lN
	goto aq
aU:
	goto id
ck:
	yP = 1
	yQ = yL + yP
	if uint32(yQ) < uint32(gq) {
		cu = yQ
		cv = yO
		gr = yM
		gs = yN
		goto dQ
	}
	lN = yP
	goto aU
dR:
	RC = int32(*(*uint16)(unsafe.Add(a, uint32(bf+cv<<1))))
	if RC == w&65535 {
		yL = cu
		yM = gr
		yN = gs
		yO = cv + 1
		goto ck
	}
	gx = 0
	goto aq
dS:
	if uint32(gq) < uint32(cu+2) {
		goto ic
	}
	yb = -32
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(bh+1))))
	yc = -112
	if base.B2i32(w == yb)&base.B2i32(d6&yb != -96)|base.B2i32(w == -19)&base.B2i32(-97 < d6)|(base.B2i32(w == -16)&base.B2i32(d6 < yc)|base.B2i32(w == -12)&base.B2i32(yc <= d6))|(base.B2i32(ar == 3)|base.B2i32(-64 <= d6)) != 0 {
		goto e
	}
	if uint32(gq) < uint32(cu+3) {
		goto ib
	}
	goto e
bx:
	yL = ya - 1
	yM = yJ
	yN = yK
	yO = yI + cv
	goto ck
dY:
	if 1114111 < uint32(cx) {
		goto bw
	}
	yG = 0
	yH = cv << 1
	RN = int32(*(*uint16)(unsafe.Add(a, uint32(bf+yH))))
	if RN != (int32(uint32(cx)>>10)-10304)&65535 {
		lN = yG
		goto aU
	}
	RO = int32(*(*uint16)(unsafe.Add(a, uint32(yH+(bf+2)))))
	if RO != (gv|56320)&57343 {
		lN = yG
		goto aU
	}
	yI = 2
	yJ = cx
	yK = gw
	goto bx
dU:
	yj = bh
	lI = yh
	yk = lH
	yl = yi
ie:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ym = lI << 6
	lJ = 1
	lK = yj + lJ
	RG = int32(*(*uint8)(unsafe.Add(a, uint32(lK))))
	yn = ym | RG&63
	yo = yk - lJ
	yp = yl - lJ
	if yp != 0 {
		yj = lK
		lI = yn
		yk = yo
		yl = yp
		goto ie
	}
	yq = lK
	lL = yn
	yr = yo
	ys = ym
	yt = lI
	goto dV
dW:
	cw = yq + 4
	yv = lL
	yw = yr
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RI = int32(*(*uint8)(unsafe.Add(a, uint32(cw-1))))
	gu = 63
	RJ = int32(*(*uint8)(unsafe.Add(a, uint32(cw-2))))
	RK = int32(*(*uint8)(unsafe.Add(a, uint32(cw-3))))
	lM = 6
	yx = RI&gu | (RJ&gu|(yv<<12|RK&gu<<(uint(lM)%32)))<<(uint(lM)%32)
	yy = yx << (uint(lM) % 32)
	RL = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	yz = yy | RL&gu
	yA = 4
	yB = yw - yA
	if yB != 0 {
		cw = cw + yA
		yv = yz
		yw = yB
		goto ig
	}
	gv = yz
	cx = yy
	gw = yx
	goto dX
d0:
	bi = gz + 8
	goto d1
d2:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	y3 = c + 80
	lQ = 0
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(y3)))
	if y4 == lR {
		goto ih
	}
	gA = y4 - lR
	cy = 0
	gB = lQ
	gC = lQ
	gD = lQ
ii:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = cy + lR
	x = int32(*(*int8)(unsafe.Add(a, uint32(bj))))
	if 0 <= x {
		goto ij
	}
	y5 = 255
	if uint32((base.I32_clz((x^-1)&y5)-29)&y5) <= 252 {
		goto r
	}
	as = base.I32_clz(x<<24 ^ -1)
	y6 = cy + as
	if uint32(gA) < uint32(y6) {
		goto ik
	}
	y9 = -32
	za = bj + 1
	gE = int32(*(*int8)(unsafe.Add(a, uint32(za))))
	if base.B2i32(x == y9)&base.B2i32(gE&y9 != -96)|base.B2i32(x == -19)&base.B2i32(-97 < gE)|(base.B2i32(x == -16)&base.B2i32(gE < -112)|base.B2i32(x == -12)&base.B2i32(-113 < gE)) != 0 {
		goto r
	}
	zb = x & 255
	if uint32(x) <= 4294967231 {
		goto aV
	}
	RT = int32(*(*int8)(unsafe.Add(a, uint32(za))))
	if -64 <= RT {
		goto r
	}
	if as == 2 {
		goto aV
	}
	RU = int32(*(*int8)(unsafe.Add(a, uint32(bj+2))))
	if -65 < RU {
		goto r
	}
	if as == 3 {
		goto aV
	}
	RV = int32(*(*int8)(unsafe.Add(a, uint32(bj+3))))
	if -65 < RV {
		goto r
	}
	if as == 1 {
		zy = zb
		zz = gC
		zA = gD
		goto il
	}
aV:
	zc = -1
	zd = int32(int64(zc<<(uint(7-as)%32))^int64(zc)) & zb
	lS = as - 1
	ze = lS & 3
	if ze != 0 {
		goto im
	}
	zm = bj
	lW = zd
	zn = lS
	zo = gC
	zp = gD
in:
	zq = 2
	RX = *(*int32)(unsafe.Add(a, uint32(as<<(uint(zq)%32))+uint32(_consts[26])))
	if 3 <= uint32(as-zq) {
		goto io
	}
	lY = lW
	gG = zo
	lZ = zp
ip:
	if base.B2i32(lZ&67108832 == 864)|base.B2i32(uint32(lY) < uint32(RX)) != 0 {
		goto cl
	}
	if 65536 <= uint32(gG) {
		goto iq
	}
	zy = lY
	zz = gG
	zA = lZ
il:
	R2 = int32(*(*uint8)(unsafe.Add(a, uint32(bi+gB))))
	if zy == R2 {
		goto ir
	}
	d8 = 0
V:
	if d8 != 0 {
		ea = gy
		gP = lP
		goto M
	}
	goto ar
ih:
	d8 = 1
	goto V
r:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
is:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
it:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
iu:
	d8 = 1
	goto V
cm:
	zE = 1
	zF = zB + zE
	if uint32(zF) < uint32(gA) {
		cy = zF
		gB = gB + zE
		gC = zC
		gD = zD
		goto ii
	}
	goto iu
ij:
	RS = int32(*(*uint8)(unsafe.Add(a, uint32(bi+gB))))
	if RS == x&255 {
		zB = cy
		zC = gC
		zD = gD
		goto cm
	}
	d8 = 0
	goto V
ik:
	if uint32(gA) < uint32(cy+2) {
		goto it
	}
	y7 = -32
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(bj+1))))
	y8 = -112
	if base.B2i32(x == y7)&base.B2i32(d7&y7 != -96)|base.B2i32(x == -19)&base.B2i32(-97 < d7)|(base.B2i32(x == -16)&base.B2i32(d7 < y8)|base.B2i32(x == -12)&base.B2i32(y8 <= d7))|(base.B2i32(as == 3)|base.B2i32(-64 <= d7)) != 0 {
		goto r
	}
	if uint32(gA) < uint32(cy+3) {
		goto is
	}
	goto r
ir:
	zB = y6 - 1
	zC = zz
	zD = zA
	goto cm
cl:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
iq:
	if 1114112 <= uint32(gG) {
		goto cl
	}
	d8 = 0
	goto V
im:
	zf = bj
	lT = zd
	zg = lS
	zh = ze
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zi = lT << 6
	lU = 1
	lV = zf + lU
	RW = int32(*(*uint8)(unsafe.Add(a, uint32(lV))))
	zj = zi | RW&63
	zk = zg - lU
	zl = zh - lU
	if zl != 0 {
		zf = lV
		lT = zj
		zg = zk
		zh = zl
		goto iv
	}
	zm = lV
	lW = zj
	zn = zk
	zo = zi
	zp = lT
	goto in
io:
	cz = zm + 4
	zr = lW
	zs = zn
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RY = int32(*(*uint8)(unsafe.Add(a, uint32(cz-1))))
	gF = 63
	RZ = int32(*(*uint8)(unsafe.Add(a, uint32(cz-2))))
	R0 = int32(*(*uint8)(unsafe.Add(a, uint32(cz-3))))
	lX = 6
	zt = RY&gF | (RZ&gF|(zr<<12|R0&gF<<(uint(lX)%32)))<<(uint(lX)%32)
	zu = zt << (uint(lX) % 32)
	R1 = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	zv = zu | R1&gF
	zw = 4
	zx = zs - zw
	if zx != 0 {
		cz = cz + zw
		zr = zv
		zs = zx
		goto iw
	}
	lY = zv
	gG = zu
	lZ = zt
	goto ip
d3:
	gO = 1
	goto at
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
by:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
ix:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
iy:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
iz:
	gO = mb
	goto at
aW:
	goto iz
cn:
	Ao = 1
	Ap = Ak + Ao
	if uint32(Ap) < uint32(gH) {
		cA = Ap
		cB = An
		gI = Al
		gJ = Am
		goto d4
	}
	mb = Ao
	goto aW
d5:
	R3 = int32(*(*uint16)(unsafe.Add(a, uint32(bi+cB<<1))))
	if R3 == y&65535 {
		Ak = cA
		Al = gI
		Am = gJ
		An = cB + 1
		goto cn
	}
	gO = 0
	goto at
d6:
	if uint32(gH) < uint32(cA+2) {
		goto iy
	}
	zK = -32
	d9 = int32(*(*int8)(unsafe.Add(a, uint32(bk+1))))
	zL = -112
	if base.B2i32(y == zK)&base.B2i32(d9&zK != -96)|base.B2i32(y == -19)&base.B2i32(-97 < d9)|(base.B2i32(y == -16)&base.B2i32(d9 < zL)|base.B2i32(y == -12)&base.B2i32(zL <= d9))|(base.B2i32(at == 3)|base.B2i32(-64 <= d9)) != 0 {
		goto f
	}
	if uint32(gH) < uint32(cA+3) {
		goto ix
	}
	goto f
bz:
	Ak = zJ - 1
	Al = Ai
	Am = Aj
	An = Ah + cB
	goto cn
ec:
	if 1114111 < uint32(cD) {
		goto by
	}
	Af = 0
	Ag = cB << 1
	Se = int32(*(*uint16)(unsafe.Add(a, uint32(bi+Ag))))
	if Se != (int32(uint32(cD)>>10)-10304)&65535 {
		mb = Af
		goto aW
	}
	Sf = int32(*(*uint16)(unsafe.Add(a, uint32(Ag+(bi+2)))))
	if Sf != (gM|56320)&57343 {
		mb = Af
		goto aW
	}
	Ah = 2
	Ai = cD
	Aj = gN
	goto bz
d8:
	zS = bk
	l6 = zQ
	zT = l5
	zU = zR
iA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zV = l6 << 6
	l7 = 1
	l8 = zS + l7
	R7 = int32(*(*uint8)(unsafe.Add(a, uint32(l8))))
	zW = zV | R7&63
	zX = zT - l7
	zY = zU - l7
	if zY != 0 {
		zS = l8
		l6 = zW
		zT = zX
		zU = zY
		goto iA
	}
	zZ = l8
	l9 = zW
	z0 = zX
	z1 = zV
	z2 = l6
	goto d9
ea:
	cC = zZ + 4
	z4 = l9
	z5 = z0
iB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R9 = int32(*(*uint8)(unsafe.Add(a, uint32(cC-1))))
	gL = 63
	Sa = int32(*(*uint8)(unsafe.Add(a, uint32(cC-2))))
	Sb = int32(*(*uint8)(unsafe.Add(a, uint32(cC-3))))
	ma = 6
	z6 = R9&gL | (Sa&gL|(z4<<12|Sb&gL<<(uint(ma)%32)))<<(uint(ma)%32)
	z7 = z6 << (uint(ma) % 32)
	Sc = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	z8 = z7 | Sc&gL
	z9 = 4
	Aa = z5 - z9
	if Aa != 0 {
		cC = cC + z9
		z4 = z8
		z5 = Aa
		goto iB
	}
	gM = z8
	cD = z7
	gN = z6
	goto eb
ed:
	As = int32(1) << (uint(32-Sg) % 32)
	goto ee
hM:
	Sl = 0
	Au = ab & -1048576
	Sm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Au|int32(uint32(ab)>>6)&16380-192)))))
	if int32(uint32(Sm)>>(uint(int32(uint32(ab)>>3))%32))&1 == Sl {
		goto iC
	}
iD:
	goto J
iC:
	Sn = *(*int32)(unsafe.Add(a, uint32(Au)+32))
	So = *(*int32)(unsafe.Add(a, uint32(Sn)+4))
	Sp = int32(*(*uint8)(unsafe.Add(a, uint32(ab&-4096)+4)))
	Sq = *(*int32)(unsafe.Add(a, uint32(Sp<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, So, ab, Sq)
	a = m.M
	b = m.StepsLeft
	goto iD
hN:
	AB = Az
	goto hO
hP:
	mg = *(*int32)(unsafe.Add(a, uint32(AC)+76))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = mg
	if mg != 0 {
		goto iE
	}
iF:
	AE = 1
	*(*uint8)(unsafe.Add(a, uint32(au)+12)) = uint8(AE)
	AF = AE
	goto hQ
iE:
	AD = 0
	m.StepsLeft = b - 1
	Fn1154(m, mg, 8495374, AD, au+8, 31, AD)
	a = m.M
	b = m.StepsLeft
	goto iF
iG:
	AJ = 0
	m.StepsLeft = b - 1
	Fn10874(m, AJ, AJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hR:
	AG = mh + 32
	goto hS
hT:
	AH = *(*int32)(unsafe.Add(a, uint32(mh)+4))
	SB = *(*int32)(unsafe.Add(a, uint32(AH)+3444))
	if SB == 0 {
		goto iG
	}
	SC = *(*int32)(unsafe.Add(a, uint32(AH)+3440))
	SD = *(*int32)(unsafe.Add(a, uint32(SC)))
	m.StepsLeft = b - 1
	Fn3524(m, SD, me)
	a = m.M
	b = m.StepsLeft
	SE = int32(*(*uint8)(unsafe.Add(a, uint32(au)+12)))
	AI = SE
	goto hU
ef:
	A = -2
	goto eg
bI:
	oA = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	oB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	VY = *(*int32)(unsafe.Add(a, uint32(oB)+944))
	if VY != 0 {
		goto iH
	}
	Oi = 0
	Y4 = m.G0
	jv = Y4 - 16
	m.G0 = jv
	*(*int32)(unsafe.Add(a, uint32(jv)+4)) = Oi
	*(*int32)(unsafe.Add(a, uint32(jv))) = Oi
	m.StepsLeft = b - 1
	Y5 = Fn10873(m, 8584077, jv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = Y5
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if bD == 0 {
		goto bI
	}
	JX = dh
	iy = bD
	goto eN
co:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ot
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = os
	dh = ot
	bD = os
	goto G
aX:
	os = base.I32_wrap_i64(jN)
	ot = base.I32_wrap_i64(int64(uint64(jN) >> 32))
	goto co
W:
	U3 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	Io = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(Io)
	Ip = -1
	ZT = *(*int64)(unsafe.Add(a, uint32(c)+64))
	Iq = Io
	n4 = gR
	n5 = 1
	Ir = AN
	qo = ZT
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Is = c - -64
	if Iq != 0 {
		n6 = Is
		jM = qo
		n7 = 1
		goto cp
	}
	It = *(*int32)(unsafe.Add(a, uint32(n4)))
	if It == 1 {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(n4))) = It | 1
	n6 = c + 72
	jM = qo
	n7 = 0
cp:
	Iu = *(*int32)(unsafe.Add(a, uint32(U)+8))
	Iv = (n5 + Ir) & int32(int64(Ip<<(uint(32-U3)%32))^int64(Ip))
	ih = Iu + Iv<<2
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ih
	U4 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if Iu != 0 {
		goto iK
	}
	Iw = 0
iL:
	Ix = ih + Iw<<2
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = Ix
	Iy = *(*int32)(unsafe.Add(a, uint32(ih)))
	if Iy == 0 {
		or = n6
		goto cq
	}
	if Iy&-2 != A {
		goto X
	}
	ii = *(*int32)(unsafe.Add(a, uint32(Ix)))
	U5 = *(*int32)(unsafe.Add(a, uint32(ii)+4))
	if U5 != e {
		goto X
	}
	U6 = *(*int32)(unsafe.Add(a, uint32(ii)+8))
	Iz = *(*int32)(unsafe.Add(a, uint32(ii)))
	if Iz&64 != 0 {
		goto iM
	}
	bA = U6
iN:
	if Iz&1024 != 0 {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	Jd = c + 80
	oi = 0
	Je = *(*int32)(unsafe.Add(a, uint32(Jd)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(Jd)))
	if Je == oj {
		goto iP
	}
	iq = Je - oj
	dd = 0
	de = oi
	ir = oi
	is = oi
iQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = dd + oj
	N = int32(*(*int8)(unsafe.Add(a, uint32(bC))))
	if 0 <= N {
		goto iR
	}
	Jf = 255
	if uint32((base.I32_clz((N^-1)&Jf)-29)&Jf) <= 252 {
		goto s
	}
	aG = base.I32_clz(N<<24 ^ -1)
	Jg = dd + aG
	if uint32(iq) < uint32(Jg) {
		goto iS
	}
	Jj = -32
	Jk = bC + 1
	it = int32(*(*int8)(unsafe.Add(a, uint32(Jk))))
	if base.B2i32(N == Jj)&base.B2i32(it&Jj != -96)|base.B2i32(N == -19)&base.B2i32(-97 < it)|(base.B2i32(N == -16)&base.B2i32(it < -112)|base.B2i32(N == -12)&base.B2i32(-113 < it)) != 0 {
		goto s
	}
	Jl = N & 255
	if uint32(N) <= 4294967231 {
		goto aY
	}
	Vj = int32(*(*int8)(unsafe.Add(a, uint32(Jk))))
	if -64 <= Vj {
		goto s
	}
	if aG == 2 {
		goto aY
	}
	Vk = int32(*(*int8)(unsafe.Add(a, uint32(bC+2))))
	if -65 < Vk {
		goto s
	}
	if aG == 3 {
		goto aY
	}
	Vl = int32(*(*int8)(unsafe.Add(a, uint32(bC+3))))
	if -65 < Vl {
		goto s
	}
	if aG == 1 {
		JI = Jl
		JJ = ir
		JK = is
		goto iT
	}
aY:
	Jm = -1
	Jn = int32(int64(Jm<<(uint(7-aG)%32))^int64(Jm)) & Jl
	ok = aG - 1
	Jo = ok & 3
	if Jo != 0 {
		goto iU
	}
	Jw = bC
	oo = Jn
	Jx = ok
	Jy = ir
	Jz = is
iV:
	JA = 2
	Vn = *(*int32)(unsafe.Add(a, uint32(aG<<(uint(JA)%32))+uint32(_consts[26])))
	if 3 <= uint32(aG-JA) {
		goto iW
	}
	iv = oo
	dg = Jy
	iw = Jz
iX:
	if base.B2i32(iw&67108832 == 864)|base.B2i32(uint32(iv) < uint32(Vn)) != 0 {
		goto cr
	}
	if 65536 <= uint32(dg) {
		goto iY
	}
	JI = iv
	JJ = dg
	JK = iw
iT:
	JL = 1
	Vs = int32(*(*uint16)(unsafe.Add(a, uint32(bA+de<<(uint(JL)%32)))))
	if Vs == JI&65535 {
		JO = JL
		JP = JJ
		JQ = JK
		goto cs
	}
	ix = 0
aZ:
	if ix == 0 {
		goto X
	}
	or = c + 72
cq:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = jM
	ZV = *(*int64)(unsafe.Add(a, uint32(or)))
	jN = ZV
	goto aX
eh:
	AK = 0
	AL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if AL == AK {
		os = mj
		ot = AK
		goto co
	}
	AM = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	AN = int32(uint32(A) >> (uint(AM) % 32))
	AO = 2
	gR = AL + AN<<(uint(AO)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gR
	AP = gR + int32(1)<<(uint(32-AM)%32)<<(uint(AO)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = AP
	AQ = *(*int32)(unsafe.Add(a, uint32(gR)))
	if AQ == 0 {
		goto iZ
	}
	if AQ&-2 != A {
		goto W
	}
	gS = *(*int32)(unsafe.Add(a, uint32(AP)))
	SM = *(*int32)(unsafe.Add(a, uint32(gS)+4))
	if SM != e {
		goto W
	}
	SN = *(*int32)(unsafe.Add(a, uint32(gS)+8))
	AR = *(*int32)(unsafe.Add(a, uint32(gS)))
	if AR&64 != 0 {
		goto i0
	}
	bl = SN
i1:
	if AR&1024 != 0 {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	Bv = c + 80
	mu = 0
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(Bv)))
	if Bw == mv {
		goto i3
	}
	g0 = Bw - mv
	cH = 0
	cI = mu
	g1 = mu
	g2 = mu
i4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = cH + mv
	C = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	if 0 <= C {
		goto i5
	}
	Bx = 255
	if uint32((base.I32_clz((C^-1)&Bx)-29)&Bx) <= 252 {
		goto t
	}
	aw = base.I32_clz(C<<24 ^ -1)
	By = cH + aw
	if uint32(g0) < uint32(By) {
		goto i6
	}
	BB = -32
	BC = bn + 1
	g3 = int32(*(*int8)(unsafe.Add(a, uint32(BC))))
	if base.B2i32(C == BB)&base.B2i32(g3&BB != -96)|base.B2i32(C == -19)&base.B2i32(-97 < g3)|(base.B2i32(C == -16)&base.B2i32(g3 < -112)|base.B2i32(C == -12)&base.B2i32(-113 < g3)) != 0 {
		goto t
	}
	BD = C & 255
	if uint32(C) <= 4294967231 {
		goto a0
	}
	S0 = int32(*(*int8)(unsafe.Add(a, uint32(BC))))
	if -64 <= S0 {
		goto t
	}
	if aw == 2 {
		goto a0
	}
	S1 = int32(*(*int8)(unsafe.Add(a, uint32(bn+2))))
	if -65 < S1 {
		goto t
	}
	if aw == 3 {
		goto a0
	}
	S2 = int32(*(*int8)(unsafe.Add(a, uint32(bn+3))))
	if -65 < S2 {
		goto t
	}
	if aw == 1 {
		B0 = BD
		B1 = g1
		B2 = g2
		goto i7
	}
a0:
	BE = -1
	BF = int32(int64(BE<<(uint(7-aw)%32))^int64(BE)) & BD
	mw = aw - 1
	BG = mw & 3
	if BG != 0 {
		goto i8
	}
	BO = bn
	mA = BF
	BP = mw
	BQ = g1
	BR = g2
i9:
	BS = 2
	S4 = *(*int32)(unsafe.Add(a, uint32(aw<<(uint(BS)%32))+uint32(_consts[26])))
	if 3 <= uint32(aw-BS) {
		goto ja
	}
	g5 = mA
	cK = BQ
	g6 = BR
jb:
	if base.B2i32(g6&67108832 == 864)|base.B2i32(uint32(g5) < uint32(S4)) != 0 {
		goto ct
	}
	if 65536 <= uint32(cK) {
		goto jc
	}
	B0 = g5
	B1 = cK
	B2 = g6
i7:
	B3 = 1
	S9 = int32(*(*uint16)(unsafe.Add(a, uint32(bl+cI<<(uint(B3)%32)))))
	if S9 == B0&65535 {
		B6 = B3
		B7 = B1
		B8 = B2
		goto cu
	}
	g7 = 0
a1:
	if g7 == 0 {
		goto W
	}
jd:
	ZI = *(*int64)(unsafe.Add(a, uint32(c)+72))
	jN = ZI
	goto aX
iZ:
	ZH = *(*int64)(unsafe.Add(a, uint32(c)+72))
	jN = ZH
	goto aX
i0:
	bl = gS + 8
	goto i1
i2:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	AS = c + 80
	mk = 0
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(AS)))
	if AT == ml {
		goto je
	}
	gT = AT - ml
	cF = 0
	gU = mk
	gV = mk
	gW = mk
jf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = cF + ml
	B = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	if 0 <= B {
		goto jg
	}
	AU = 255
	if uint32((base.I32_clz((B^-1)&AU)-29)&AU) <= 252 {
		goto u
	}
	av = base.I32_clz(B<<24 ^ -1)
	AV = cF + av
	if uint32(gT) < uint32(AV) {
		goto jh
	}
	AY = -32
	AZ = bm + 1
	gX = int32(*(*int8)(unsafe.Add(a, uint32(AZ))))
	if base.B2i32(B == AY)&base.B2i32(gX&AY != -96)|base.B2i32(B == -19)&base.B2i32(-97 < gX)|(base.B2i32(B == -16)&base.B2i32(gX < -112)|base.B2i32(B == -12)&base.B2i32(-113 < gX)) != 0 {
		goto u
	}
	A0 = B & 255
	if uint32(B) <= 4294967231 {
		goto a2
	}
	SP = int32(*(*int8)(unsafe.Add(a, uint32(AZ))))
	if -64 <= SP {
		goto u
	}
	if av == 2 {
		goto a2
	}
	SQ = int32(*(*int8)(unsafe.Add(a, uint32(bm+2))))
	if -65 < SQ {
		goto u
	}
	if av == 3 {
		goto a2
	}
	SR = int32(*(*int8)(unsafe.Add(a, uint32(bm+3))))
	if -65 < SR {
		goto u
	}
	if av == 1 {
		Bn = A0
		Bo = gV
		Bp = gW
		goto ji
	}
a2:
	A1 = -1
	A2 = int32(int64(A1<<(uint(7-av)%32))^int64(A1)) & A0
	mm = av - 1
	A3 = mm & 3
	if A3 != 0 {
		goto jj
	}
	Bb = bm
	mq = A2
	Bc = mm
	Bd = gV
	Be = gW
jk:
	Bf = 2
	ST = *(*int32)(unsafe.Add(a, uint32(av<<(uint(Bf)%32))+uint32(_consts[26])))
	if 3 <= uint32(av-Bf) {
		goto jl
	}
	ms = mq
	gZ = Bd
	mt = Be
jm:
	if base.B2i32(mt&67108832 == 864)|base.B2i32(uint32(ms) < uint32(ST)) != 0 {
		goto cv
	}
	if 65536 <= uint32(gZ) {
		goto jn
	}
	Bn = ms
	Bo = gZ
	Bp = mt
ji:
	SY = int32(*(*uint8)(unsafe.Add(a, uint32(bl+gU))))
	if Bn == SY {
		goto jo
	}
	ed = 0
Y:
	if ed != 0 {
		goto jd
	}
	goto W
je:
	ed = 1
	goto Y
u:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
jp:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
jq:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
jr:
	ed = 1
	goto Y
cw:
	Bt = 1
	Bu = Bq + Bt
	if uint32(Bu) < uint32(gT) {
		cF = Bu
		gU = gU + Bt
		gV = Br
		gW = Bs
		goto jf
	}
	goto jr
jg:
	SO = int32(*(*uint8)(unsafe.Add(a, uint32(bl+gU))))
	if SO == B&255 {
		Bq = cF
		Br = gV
		Bs = gW
		goto cw
	}
	ed = 0
	goto Y
jh:
	if uint32(gT) < uint32(cF+2) {
		goto jq
	}
	AW = -32
	ec = int32(*(*int8)(unsafe.Add(a, uint32(bm+1))))
	AX = -112
	if base.B2i32(B == AW)&base.B2i32(ec&AW != -96)|base.B2i32(B == -19)&base.B2i32(-97 < ec)|(base.B2i32(B == -16)&base.B2i32(ec < AX)|base.B2i32(B == -12)&base.B2i32(AX <= ec))|(base.B2i32(av == 3)|base.B2i32(-64 <= ec)) != 0 {
		goto u
	}
	if uint32(gT) < uint32(cF+3) {
		goto jp
	}
	goto u
jo:
	Bq = AV - 1
	Br = Bo
	Bs = Bp
	goto cw
cv:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
jn:
	if 1114112 <= uint32(gZ) {
		goto cv
	}
	ed = 0
	goto Y
jj:
	A4 = bm
	mn = A2
	A5 = mm
	A6 = A3
js:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A7 = mn << 6
	mo = 1
	mp = A4 + mo
	SS = int32(*(*uint8)(unsafe.Add(a, uint32(mp))))
	A8 = A7 | SS&63
	A9 = A5 - mo
	Ba = A6 - mo
	if Ba != 0 {
		A4 = mp
		mn = A8
		A5 = A9
		A6 = Ba
		goto js
	}
	Bb = mp
	mq = A8
	Bc = A9
	Bd = A7
	Be = mn
	goto jk
jl:
	cG = Bb + 4
	Bg = mq
	Bh = Bc
jt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	SU = int32(*(*uint8)(unsafe.Add(a, uint32(cG-1))))
	gY = 63
	SV = int32(*(*uint8)(unsafe.Add(a, uint32(cG-2))))
	SW = int32(*(*uint8)(unsafe.Add(a, uint32(cG-3))))
	mr = 6
	Bi = SU&gY | (SV&gY|(Bg<<12|SW&gY<<(uint(mr)%32)))<<(uint(mr)%32)
	Bj = Bi << (uint(mr) % 32)
	SX = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	Bk = Bj | SX&gY
	Bl = 4
	Bm = Bh - Bl
	if Bm != 0 {
		cG = cG + Bl
		Bg = Bk
		Bh = Bm
		goto jt
	}
	ms = Bk
	gZ = Bj
	mt = Bi
	goto jm
i3:
	g7 = 1
	goto a1
t:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
ju:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
jv:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
jw:
	g7 = mC
	goto a1
a3:
	goto jw
cx:
	Cd = 1
	Ce = B9 + Cd
	if uint32(Ce) < uint32(g0) {
		cH = Ce
		cI = Cc
		g1 = Ca
		g2 = Cb
		goto i4
	}
	mC = Cd
	goto a3
i5:
	SZ = int32(*(*uint16)(unsafe.Add(a, uint32(bl+cI<<1))))
	if SZ == C&65535 {
		B9 = cH
		Ca = g1
		Cb = g2
		Cc = cI + 1
		goto cx
	}
	g7 = 0
	goto a1
i6:
	if uint32(g0) < uint32(cH+2) {
		goto jv
	}
	Bz = -32
	ee = int32(*(*int8)(unsafe.Add(a, uint32(bn+1))))
	BA = -112
	if base.B2i32(C == Bz)&base.B2i32(ee&Bz != -96)|base.B2i32(C == -19)&base.B2i32(-97 < ee)|(base.B2i32(C == -16)&base.B2i32(ee < BA)|base.B2i32(C == -12)&base.B2i32(BA <= ee))|(base.B2i32(aw == 3)|base.B2i32(-64 <= ee)) != 0 {
		goto t
	}
	if uint32(g0) < uint32(cH+3) {
		goto ju
	}
	goto t
cu:
	B9 = By - 1
	Ca = B7
	Cb = B8
	Cc = B6 + cI
	goto cx
jc:
	if 1114111 < uint32(cK) {
		goto ct
	}
	B4 = 0
	B5 = cI << 1
	Ta = int32(*(*uint16)(unsafe.Add(a, uint32(bl+B5))))
	if Ta != (int32(uint32(cK)>>10)-10304)&65535 {
		mC = B4
		goto a3
	}
	Tb = int32(*(*uint16)(unsafe.Add(a, uint32(B5+(bl+2)))))
	if Tb != (g5|56320)&57343 {
		mC = B4
		goto a3
	}
	B6 = 2
	B7 = cK
	B8 = g6
	goto cu
i8:
	BH = bn
	mx = BF
	BI = mw
	BJ = BG
jx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BK = mx << 6
	my = 1
	mz = BH + my
	S3 = int32(*(*uint8)(unsafe.Add(a, uint32(mz))))
	BL = BK | S3&63
	BM = BI - my
	BN = BJ - my
	if BN != 0 {
		BH = mz
		mx = BL
		BI = BM
		BJ = BN
		goto jx
	}
	BO = mz
	mA = BL
	BP = BM
	BQ = BK
	BR = mx
	goto i9
ja:
	cJ = BO + 4
	BT = mA
	BU = BP
jy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S5 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ-1))))
	g4 = 63
	S6 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ-2))))
	S7 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ-3))))
	mB = 6
	BV = S5&g4 | (S6&g4|(BT<<12|S7&g4<<(uint(mB)%32)))<<(uint(mB)%32)
	BW = BV << (uint(mB) % 32)
	S8 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	BX = BW | S8&g4
	BY = 4
	BZ = BU - BY
	if BZ != 0 {
		cJ = cJ + BY
		BT = BX
		BU = BZ
		goto jy
	}
	g5 = BX
	cK = BW
	g6 = BV
	goto jb
ei:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A
	cX = 0
	cY = mj
	goto bD
ej:
	ZJ = *(*int64)(unsafe.Add(a, uint32(c)+72))
	jJ = ZJ
	goto bC
N:
	TC = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	DJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(DJ)
	DK = -1
	ZL = *(*int64)(unsafe.Add(a, uint32(c)+64))
	DL = Ch
	mW = g8
	DM = DJ
	mX = 1
	qm = ZL
jz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DN = c - -64
	if DM != 0 {
		mY = DN
		jI = qm
		mZ = 1
		goto cy
	}
	DO = *(*int32)(unsafe.Add(a, uint32(mW)))
	if DO == 1 {
		goto jA
	}
	*(*int32)(unsafe.Add(a, uint32(mW))) = DO | 1
	mY = c + 72
	jI = qm
	mZ = 0
cy:
	DP = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	DQ = (DL + mX) & int32(int64(DK<<(uint(32-TC)%32))^int64(DK))
	hp = DP + DQ<<2
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = hp
	TD = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if DP != 0 {
		goto jB
	}
	DR = 0
jC:
	DS = hp + DR<<2
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = DS
	DT = *(*int32)(unsafe.Add(a, uint32(hp)))
	if DT == 0 {
		nj = mY
		goto cz
	}
	if DT&-2 != A {
		goto Z
	}
	hq = *(*int32)(unsafe.Add(a, uint32(DS)))
	TE = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	if TE != e {
		goto Z
	}
	TF = *(*int32)(unsafe.Add(a, uint32(hq)+8))
	DU = *(*int32)(unsafe.Add(a, uint32(hq)))
	if DU&64 != 0 {
		goto jD
	}
	br = TF
jE:
	if DU&1024 != 0 {
		goto jF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	Ey = c + 80
	na = 0
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(Ey)))
	if Ez == nb {
		goto jG
	}
	hy = Ez - nb
	cT = 0
	cU = na
	hz = na
	hA = na
jH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = cT + nb
	G = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	if 0 <= G {
		goto jI
	}
	EA = 255
	if uint32((base.I32_clz((G^-1)&EA)-29)&EA) <= 252 {
		goto v
	}
	aA = base.I32_clz(G<<24 ^ -1)
	EB = cT + aA
	if uint32(hy) < uint32(EB) {
		goto jJ
	}
	EE = -32
	EF = bt + 1
	hB = int32(*(*int8)(unsafe.Add(a, uint32(EF))))
	if base.B2i32(G == EE)&base.B2i32(hB&EE != -96)|base.B2i32(G == -19)&base.B2i32(-97 < hB)|(base.B2i32(G == -16)&base.B2i32(hB < -112)|base.B2i32(G == -12)&base.B2i32(-113 < hB)) != 0 {
		goto v
	}
	EG = G & 255
	if uint32(G) <= 4294967231 {
		goto a4
	}
	TS = int32(*(*int8)(unsafe.Add(a, uint32(EF))))
	if -64 <= TS {
		goto v
	}
	if aA == 2 {
		goto a4
	}
	TT = int32(*(*int8)(unsafe.Add(a, uint32(bt+2))))
	if -65 < TT {
		goto v
	}
	if aA == 3 {
		goto a4
	}
	TU = int32(*(*int8)(unsafe.Add(a, uint32(bt+3))))
	if -65 < TU {
		goto v
	}
	if aA == 1 {
		E3 = EG
		E4 = hz
		E5 = hA
		goto jK
	}
a4:
	EH = -1
	EI = int32(int64(EH<<(uint(7-aA)%32))^int64(EH)) & EG
	nc = aA - 1
	EJ = nc & 3
	if EJ != 0 {
		goto jL
	}
	ER = bt
	ng = EI
	ES = nc
	ET = hz
	EU = hA
jM:
	EV = 2
	TW = *(*int32)(unsafe.Add(a, uint32(aA<<(uint(EV)%32))+uint32(_consts[26])))
	if 3 <= uint32(aA-EV) {
		goto jN
	}
	hD = ng
	cW = ET
	hE = EU
jO:
	if base.B2i32(hE&67108832 == 864)|base.B2i32(uint32(hD) < uint32(TW)) != 0 {
		goto cA
	}
	if 65536 <= uint32(cW) {
		goto jP
	}
	E3 = hD
	E4 = cW
	E5 = hE
jK:
	E6 = 1
	T1 = int32(*(*uint16)(unsafe.Add(a, uint32(br+cU<<(uint(E6)%32)))))
	if T1 == E3&65535 {
		E9 = E6
		Fa = E4
		Fb = E5
		goto cB
	}
	hF = 0
a5:
	if hF == 0 {
		goto Z
	}
	nj = c + 72
cz:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = jI
	ZN = *(*int64)(unsafe.Add(a, uint32(nj)))
	jJ = ZN
	goto bC
ek:
	bo = g9 + 8
	goto el
em:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	Cm = c + 80
	mD = 0
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(Cm)))
	if Cn == mE {
		goto jQ
	}
	ha = Cn - mE
	cL = 0
	hb = mD
	hc = mD
	hd = mD
jR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = cL + mE
	D = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	if 0 <= D {
		goto jS
	}
	Co = 255
	if uint32((base.I32_clz((D^-1)&Co)-29)&Co) <= 252 {
		goto w
	}
	ax = base.I32_clz(D<<24 ^ -1)
	Cp = cL + ax
	if uint32(ha) < uint32(Cp) {
		goto jT
	}
	Cs = -32
	Ct = bp + 1
	he = int32(*(*int8)(unsafe.Add(a, uint32(Ct))))
	if base.B2i32(D == Cs)&base.B2i32(he&Cs != -96)|base.B2i32(D == -19)&base.B2i32(-97 < he)|(base.B2i32(D == -16)&base.B2i32(he < -112)|base.B2i32(D == -12)&base.B2i32(-113 < he)) != 0 {
		goto w
	}
	Cu = D & 255
	if uint32(D) <= 4294967231 {
		goto a6
	}
	Tf = int32(*(*int8)(unsafe.Add(a, uint32(Ct))))
	if -64 <= Tf {
		goto w
	}
	if ax == 2 {
		goto a6
	}
	Tg = int32(*(*int8)(unsafe.Add(a, uint32(bp+2))))
	if -65 < Tg {
		goto w
	}
	if ax == 3 {
		goto a6
	}
	Th = int32(*(*int8)(unsafe.Add(a, uint32(bp+3))))
	if -65 < Th {
		goto w
	}
	if ax == 1 {
		CR = Cu
		CS = hc
		CT = hd
		goto jU
	}
a6:
	Cv = -1
	Cw = int32(int64(Cv<<(uint(7-ax)%32))^int64(Cv)) & Cu
	mF = ax - 1
	Cx = mF & 3
	if Cx != 0 {
		goto jV
	}
	CF = bp
	mJ = Cw
	CG = mF
	CH = hc
	CI = hd
jW:
	CJ = 2
	Tj = *(*int32)(unsafe.Add(a, uint32(ax<<(uint(CJ)%32))+uint32(_consts[26])))
	if 3 <= uint32(ax-CJ) {
		goto jX
	}
	mL = mJ
	hg = CH
	mM = CI
jY:
	if base.B2i32(mM&67108832 == 864)|base.B2i32(uint32(mL) < uint32(Tj)) != 0 {
		goto cC
	}
	if 65536 <= uint32(hg) {
		goto jZ
	}
	CR = mL
	CS = hg
	CT = mM
jU:
	To = int32(*(*uint8)(unsafe.Add(a, uint32(bo+hb))))
	if CR == To {
		goto j0
	}
	eg = 0
aa:
	if eg != 0 {
		goto ex
	}
	goto N
jQ:
	eg = 1
	goto aa
w:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
j1:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
j2:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
j3:
	eg = 1
	goto aa
cD:
	CX = 1
	CY = CU + CX
	if uint32(CY) < uint32(ha) {
		cL = CY
		hb = hb + CX
		hc = CV
		hd = CW
		goto jR
	}
	goto j3
jS:
	Te = int32(*(*uint8)(unsafe.Add(a, uint32(bo+hb))))
	if Te == D&255 {
		CU = cL
		CV = hc
		CW = hd
		goto cD
	}
	eg = 0
	goto aa
jT:
	if uint32(ha) < uint32(cL+2) {
		goto j2
	}
	Cq = -32
	ef = int32(*(*int8)(unsafe.Add(a, uint32(bp+1))))
	Cr = -112
	if base.B2i32(D == Cq)&base.B2i32(ef&Cq != -96)|base.B2i32(D == -19)&base.B2i32(-97 < ef)|(base.B2i32(D == -16)&base.B2i32(ef < Cr)|base.B2i32(D == -12)&base.B2i32(Cr <= ef))|(base.B2i32(ax == 3)|base.B2i32(-64 <= ef)) != 0 {
		goto w
	}
	if uint32(ha) < uint32(cL+3) {
		goto j1
	}
	goto w
j0:
	CU = Cp - 1
	CV = CS
	CW = CT
	goto cD
cC:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
jZ:
	if 1114112 <= uint32(hg) {
		goto cC
	}
	eg = 0
	goto aa
jV:
	Cy = bp
	mG = Cw
	Cz = mF
	CA = Cx
j4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CB = mG << 6
	mH = 1
	mI = Cy + mH
	Ti = int32(*(*uint8)(unsafe.Add(a, uint32(mI))))
	CC = CB | Ti&63
	CD = Cz - mH
	CE = CA - mH
	if CE != 0 {
		Cy = mI
		mG = CC
		Cz = CD
		CA = CE
		goto j4
	}
	CF = mI
	mJ = CC
	CG = CD
	CH = CB
	CI = mG
	goto jW
jX:
	cM = CF + 4
	CK = mJ
	CL = CG
j5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Tk = int32(*(*uint8)(unsafe.Add(a, uint32(cM-1))))
	hf = 63
	Tl = int32(*(*uint8)(unsafe.Add(a, uint32(cM-2))))
	Tm = int32(*(*uint8)(unsafe.Add(a, uint32(cM-3))))
	mK = 6
	CM = Tk&hf | (Tl&hf|(CK<<12|Tm&hf<<(uint(mK)%32)))<<(uint(mK)%32)
	CN = CM << (uint(mK) % 32)
	Tn = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	CO = CN | Tn&hf
	CP = 4
	CQ = CL - CP
	if CQ != 0 {
		cM = cM + CP
		CK = CO
		CL = CQ
		goto j5
	}
	mL = CO
	hg = CN
	mM = CM
	goto jY
en:
	ho = 1
	goto av
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
j6:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
j7:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
j8:
	ho = mV
	goto av
a7:
	goto j8
cE:
	DH = 1
	DI = DD + DH
	if uint32(DI) < uint32(hh) {
		cN = DI
		cO = DG
		hi = DE
		hj = DF
		goto eo
	}
	mV = DH
	goto a7
ep:
	Tp = int32(*(*uint16)(unsafe.Add(a, uint32(bo+cO<<1))))
	if Tp == E&65535 {
		DD = cN
		DE = hi
		DF = hj
		DG = cO + 1
		goto cE
	}
	ho = 0
	goto av
eq:
	if uint32(hh) < uint32(cN+2) {
		goto j7
	}
	C3 = -32
	eh = int32(*(*int8)(unsafe.Add(a, uint32(bq+1))))
	C4 = -112
	if base.B2i32(E == C3)&base.B2i32(eh&C3 != -96)|base.B2i32(E == -19)&base.B2i32(-97 < eh)|(base.B2i32(E == -16)&base.B2i32(eh < C4)|base.B2i32(E == -12)&base.B2i32(C4 <= eh))|(base.B2i32(ay == 3)|base.B2i32(-64 <= eh)) != 0 {
		goto g
	}
	if uint32(hh) < uint32(cN+3) {
		goto j6
	}
	goto g
bB:
	DD = C2 - 1
	DE = DB
	DF = DC
	DG = DA + cO
	goto cE
ew:
	if 1114111 < uint32(cQ) {
		goto bA
	}
	Dy = 0
	Dz = cO << 1
	TA = int32(*(*uint16)(unsafe.Add(a, uint32(bo+Dz))))
	if TA != (int32(uint32(cQ)>>10)-10304)&65535 {
		mV = Dy
		goto a7
	}
	TB = int32(*(*uint16)(unsafe.Add(a, uint32(Dz+(bo+2)))))
	if TB != (hm|56320)&57343 {
		mV = Dy
		goto a7
	}
	DA = 2
	DB = cQ
	DC = hn
	goto bB
es:
	Db = bq
	mQ = C9
	Dc = mP
	Dd = Da
j9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	De = mQ << 6
	mR = 1
	mS = Db + mR
	Tt = int32(*(*uint8)(unsafe.Add(a, uint32(mS))))
	Df = De | Tt&63
	Dg = Dc - mR
	Dh = Dd - mR
	if Dh != 0 {
		Db = mS
		mQ = Df
		Dc = Dg
		Dd = Dh
		goto j9
	}
	Di = mS
	mT = Df
	Dj = Dg
	Dk = De
	Dl = mQ
	goto et
eu:
	cP = Di + 4
	Dn = mT
	Do = Dj
ka:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Tv = int32(*(*uint8)(unsafe.Add(a, uint32(cP-1))))
	hl = 63
	Tw = int32(*(*uint8)(unsafe.Add(a, uint32(cP-2))))
	Tx = int32(*(*uint8)(unsafe.Add(a, uint32(cP-3))))
	mU = 6
	Dp = Tv&hl | (Tw&hl|(Dn<<12|Tx&hl<<(uint(mU)%32)))<<(uint(mU)%32)
	Dq = Dp << (uint(mU) % 32)
	Ty = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	Dr = Dq | Ty&hl
	Ds = 4
	Dt = Do - Ds
	if Dt != 0 {
		cP = cP + Ds
		Dn = Dr
		Do = Dt
		goto ka
	}
	hm = Dr
	cQ = Dq
	hn = Dp
	goto ev
jA:
	ZM = *(*int64)(unsafe.Add(a, uint32(c)+72))
	mY = DN
	jI = ZM
	mZ = 1
	goto cy
jB:
	DR = int32(1) << (uint(32-TD) % 32)
	goto jC
Z:
	DL = DQ
	mW = hp
	DM = mZ
	mX = mX + 1
	qm = jI
	goto jz
jD:
	br = hq + 8
	goto jE
jF:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	DV = c + 80
	m0 = 0
	DW = *(*int32)(unsafe.Add(a, uint32(DV)+4))
	m1 = *(*int32)(unsafe.Add(a, uint32(DV)))
	if DW == m1 {
		goto kb
	}
	hr = DW - m1
	cR = 0
	hs = m0
	ht = m0
	hu = m0
kc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = cR + m1
	F = int32(*(*int8)(unsafe.Add(a, uint32(bs))))
	if 0 <= F {
		goto kd
	}
	DX = 255
	if uint32((base.I32_clz((F^-1)&DX)-29)&DX) <= 252 {
		goto x
	}
	az = base.I32_clz(F<<24 ^ -1)
	DY = cR + az
	if uint32(hr) < uint32(DY) {
		goto ke
	}
	D1 = -32
	D2 = bs + 1
	hv = int32(*(*int8)(unsafe.Add(a, uint32(D2))))
	if base.B2i32(F == D1)&base.B2i32(hv&D1 != -96)|base.B2i32(F == -19)&base.B2i32(-97 < hv)|(base.B2i32(F == -16)&base.B2i32(hv < -112)|base.B2i32(F == -12)&base.B2i32(-113 < hv)) != 0 {
		goto x
	}
	D3 = F & 255
	if uint32(F) <= 4294967231 {
		goto a8
	}
	TH = int32(*(*int8)(unsafe.Add(a, uint32(D2))))
	if -64 <= TH {
		goto x
	}
	if az == 2 {
		goto a8
	}
	TI = int32(*(*int8)(unsafe.Add(a, uint32(bs+2))))
	if -65 < TI {
		goto x
	}
	if az == 3 {
		goto a8
	}
	TJ = int32(*(*int8)(unsafe.Add(a, uint32(bs+3))))
	if -65 < TJ {
		goto x
	}
	if az == 1 {
		Eq = D3
		Er = ht
		Es = hu
		goto kf
	}
a8:
	D4 = -1
	D5 = int32(int64(D4<<(uint(7-az)%32))^int64(D4)) & D3
	m2 = az - 1
	D6 = m2 & 3
	if D6 != 0 {
		goto kg
	}
	Ee = bs
	m6 = D5
	Ef = m2
	Eg = ht
	Eh = hu
kh:
	Ei = 2
	TL = *(*int32)(unsafe.Add(a, uint32(az<<(uint(Ei)%32))+uint32(_consts[26])))
	if 3 <= uint32(az-Ei) {
		goto ki
	}
	m8 = m6
	hx = Eg
	m9 = Eh
kj:
	if base.B2i32(m9&67108832 == 864)|base.B2i32(uint32(m8) < uint32(TL)) != 0 {
		goto cF
	}
	if 65536 <= uint32(hx) {
		goto kk
	}
	Eq = m8
	Er = hx
	Es = m9
kf:
	TQ = int32(*(*uint8)(unsafe.Add(a, uint32(br+hs))))
	if Eq == TQ {
		goto kl
	}
	ej = 0
ab:
	if ej == 0 {
		goto Z
	}
	nj = c + 72
	goto cz
kb:
	ej = 1
	goto ab
x:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
km:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
kn:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
ko:
	ej = 1
	goto ab
cG:
	Ew = 1
	Ex = Et + Ew
	if uint32(Ex) < uint32(hr) {
		cR = Ex
		hs = hs + Ew
		ht = Eu
		hu = Ev
		goto kc
	}
	goto ko
kd:
	TG = int32(*(*uint8)(unsafe.Add(a, uint32(br+hs))))
	if TG == F&255 {
		Et = cR
		Eu = ht
		Ev = hu
		goto cG
	}
	ej = 0
	goto ab
ke:
	if uint32(hr) < uint32(cR+2) {
		goto kn
	}
	DZ = -32
	ei = int32(*(*int8)(unsafe.Add(a, uint32(bs+1))))
	D0 = -112
	if base.B2i32(F == DZ)&base.B2i32(ei&DZ != -96)|base.B2i32(F == -19)&base.B2i32(-97 < ei)|(base.B2i32(F == -16)&base.B2i32(ei < D0)|base.B2i32(F == -12)&base.B2i32(D0 <= ei))|(base.B2i32(az == 3)|base.B2i32(-64 <= ei)) != 0 {
		goto x
	}
	if uint32(hr) < uint32(cR+3) {
		goto km
	}
	goto x
kl:
	Et = DY - 1
	Eu = Er
	Ev = Es
	goto cG
cF:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
kk:
	if 1114112 <= uint32(hx) {
		goto cF
	}
	ej = 0
	goto ab
kg:
	D7 = bs
	m3 = D5
	D8 = m2
	D9 = D6
kp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ea = m3 << 6
	m4 = 1
	m5 = D7 + m4
	TK = int32(*(*uint8)(unsafe.Add(a, uint32(m5))))
	Eb = Ea | TK&63
	Ec = D8 - m4
	Ed = D9 - m4
	if Ed != 0 {
		D7 = m5
		m3 = Eb
		D8 = Ec
		D9 = Ed
		goto kp
	}
	Ee = m5
	m6 = Eb
	Ef = Ec
	Eg = Ea
	Eh = m3
	goto kh
ki:
	cS = Ee + 4
	Ej = m6
	Ek = Ef
kq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	TM = int32(*(*uint8)(unsafe.Add(a, uint32(cS-1))))
	hw = 63
	TN = int32(*(*uint8)(unsafe.Add(a, uint32(cS-2))))
	TO = int32(*(*uint8)(unsafe.Add(a, uint32(cS-3))))
	m7 = 6
	El = TM&hw | (TN&hw|(Ej<<12|TO&hw<<(uint(m7)%32)))<<(uint(m7)%32)
	Em = El << (uint(m7) % 32)
	TP = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	En = Em | TP&hw
	Eo = 4
	Ep = Ek - Eo
	if Ep != 0 {
		cS = cS + Eo
		Ej = En
		Ek = Ep
		goto kq
	}
	m8 = En
	hx = Em
	m9 = El
	goto kj
jG:
	hF = 1
	goto a5
v:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
kr:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
ks:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
kt:
	hF = ni
	goto a5
a9:
	goto kt
cH:
	Fg = 1
	Fh = Fc + Fg
	if uint32(Fh) < uint32(hy) {
		cT = Fh
		cU = Ff
		hz = Fd
		hA = Fe
		goto jH
	}
	ni = Fg
	goto a9
jI:
	TR = int32(*(*uint16)(unsafe.Add(a, uint32(br+cU<<1))))
	if TR == G&65535 {
		Fc = cT
		Fd = hz
		Fe = hA
		Ff = cU + 1
		goto cH
	}
	hF = 0
	goto a5
jJ:
	if uint32(hy) < uint32(cT+2) {
		goto ks
	}
	EC = -32
	ek = int32(*(*int8)(unsafe.Add(a, uint32(bt+1))))
	ED = -112
	if base.B2i32(G == EC)&base.B2i32(ek&EC != -96)|base.B2i32(G == -19)&base.B2i32(-97 < ek)|(base.B2i32(G == -16)&base.B2i32(ek < ED)|base.B2i32(G == -12)&base.B2i32(ED <= ek))|(base.B2i32(aA == 3)|base.B2i32(-64 <= ek)) != 0 {
		goto v
	}
	if uint32(hy) < uint32(cT+3) {
		goto kr
	}
	goto v
cB:
	Fc = EB - 1
	Fd = Fa
	Fe = Fb
	Ff = E9 + cU
	goto cH
jP:
	if 1114111 < uint32(cW) {
		goto cA
	}
	E7 = 0
	E8 = cU << 1
	T2 = int32(*(*uint16)(unsafe.Add(a, uint32(br+E8))))
	if T2 != (int32(uint32(cW)>>10)-10304)&65535 {
		ni = E7
		goto a9
	}
	T3 = int32(*(*uint16)(unsafe.Add(a, uint32(E8+(br+2)))))
	if T3 != (hD|56320)&57343 {
		ni = E7
		goto a9
	}
	E9 = 2
	Fa = cW
	Fb = hE
	goto cB
jL:
	EK = bt
	nd = EI
	EL = nc
	EM = EJ
ku:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EN = nd << 6
	ne = 1
	nf = EK + ne
	TV = int32(*(*uint8)(unsafe.Add(a, uint32(nf))))
	EO = EN | TV&63
	EP = EL - ne
	EQ = EM - ne
	if EQ != 0 {
		EK = nf
		nd = EO
		EL = EP
		EM = EQ
		goto ku
	}
	ER = nf
	ng = EO
	ES = EP
	ET = EN
	EU = nd
	goto jM
jN:
	cV = ER + 4
	EW = ng
	EX = ES
kv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	TX = int32(*(*uint8)(unsafe.Add(a, uint32(cV-1))))
	hC = 63
	TY = int32(*(*uint8)(unsafe.Add(a, uint32(cV-2))))
	TZ = int32(*(*uint8)(unsafe.Add(a, uint32(cV-3))))
	nh = 6
	EY = TX&hC | (TY&hC|(EW<<12|TZ&hC<<(uint(nh)%32)))<<(uint(nh)%32)
	EZ = EY << (uint(nh) % 32)
	T0 = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	E0 = EZ | T0&hC
	E1 = 4
	E2 = EX - E1
	if E2 != 0 {
		cV = cV + E1
		EW = E0
		EX = E2
		goto kv
	}
	hD = E0
	cW = EZ
	hE = EY
	goto jO
ey:
	ZO = *(*int64)(unsafe.Add(a, uint32(c)+72))
	jL = ZO
	goto bG
O:
	Uv = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	GM = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(GM)
	GN = -1
	ZQ = *(*int64)(unsafe.Add(a, uint32(c)+64))
	GO = GM
	nD = hG
	nE = 1
	GP = Fk
	qn = ZQ
kw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GQ = c - -64
	if GO != 0 {
		nF = GQ
		jK = qn
		nG = 1
		goto cI
	}
	GR = *(*int32)(unsafe.Add(a, uint32(nD)))
	if GR == 1 {
		goto kx
	}
	*(*int32)(unsafe.Add(a, uint32(nD))) = GR | 1
	nF = c + 72
	jK = qn
	nG = 0
cI:
	GS = *(*int32)(unsafe.Add(a, uint32(U)+8))
	GT = (nE + GP) & int32(int64(GN<<(uint(32-Uv)%32))^int64(GN))
	hX = GS + GT<<2
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = hX
	Uw = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if GS != 0 {
		goto ky
	}
	GU = 0
kz:
	GV = hX + GU<<2
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = GV
	GW = *(*int32)(unsafe.Add(a, uint32(hX)))
	if GW == 0 {
		n0 = nF
		goto cJ
	}
	if GW&-2 != A {
		goto ac
	}
	hY = *(*int32)(unsafe.Add(a, uint32(GV)))
	Ux = *(*int32)(unsafe.Add(a, uint32(hY)+4))
	if Ux != e {
		goto ac
	}
	Uy = *(*int32)(unsafe.Add(a, uint32(hY)+8))
	GX = *(*int32)(unsafe.Add(a, uint32(hY)))
	if GX&64 != 0 {
		goto kA
	}
	bx = Uy
kB:
	if GX&1024 != 0 {
		goto kC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	HD = c + 80
	nR = 0
	HE = *(*int32)(unsafe.Add(a, uint32(HD)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(HD)))
	if HE == nS {
		goto kD
	}
	h6 = HE - nS
	c7 = 0
	c8 = nR
	h7 = nR
	h8 = nR
kE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = c7 + nS
	K = int32(*(*int8)(unsafe.Add(a, uint32(bz))))
	if 0 <= K {
		goto kF
	}
	HF = 255
	if uint32((base.I32_clz((K^-1)&HF)-29)&HF) <= 252 {
		goto y
	}
	aE = base.I32_clz(K<<24 ^ -1)
	HG = c7 + aE
	if uint32(h6) < uint32(HG) {
		goto kG
	}
	HJ = -32
	HK = bz + 1
	h9 = int32(*(*int8)(unsafe.Add(a, uint32(HK))))
	if base.B2i32(K == HJ)&base.B2i32(h9&HJ != -96)|base.B2i32(K == -19)&base.B2i32(-97 < h9)|(base.B2i32(K == -16)&base.B2i32(h9 < -112)|base.B2i32(K == -12)&base.B2i32(-113 < h9)) != 0 {
		goto y
	}
	HL = K & 255
	if uint32(K) <= 4294967231 {
		goto ba
	}
	UL = int32(*(*int8)(unsafe.Add(a, uint32(HK))))
	if -64 <= UL {
		goto y
	}
	if aE == 2 {
		goto ba
	}
	UM = int32(*(*int8)(unsafe.Add(a, uint32(bz+2))))
	if -65 < UM {
		goto y
	}
	if aE == 3 {
		goto ba
	}
	UN = int32(*(*int8)(unsafe.Add(a, uint32(bz+3))))
	if -65 < UN {
		goto y
	}
	if aE == 1 {
		H8 = HL
		H9 = h7
		Ia = h8
		goto kH
	}
ba:
	HM = -1
	HN = int32(int64(HM<<(uint(7-aE)%32))^int64(HM)) & HL
	nT = aE - 1
	HO = nT & 3
	if HO != 0 {
		goto kI
	}
	HW = bz
	nX = HN
	HX = nT
	HY = h7
	HZ = h8
kJ:
	H0 = 2
	UP = *(*int32)(unsafe.Add(a, uint32(aE<<(uint(H0)%32))+uint32(_consts[26])))
	if 3 <= uint32(aE-H0) {
		goto kK
	}
	ib = nX
	da = HY
	ic = HZ
kL:
	if base.B2i32(ic&67108832 == 864)|base.B2i32(uint32(ib) < uint32(UP)) != 0 {
		goto cK
	}
	if 65536 <= uint32(da) {
		goto kM
	}
	H8 = ib
	H9 = da
	Ia = ic
kH:
	Ib = 1
	UU = int32(*(*uint16)(unsafe.Add(a, uint32(bx+c8<<(uint(Ib)%32)))))
	if UU == H8&65535 {
		Ie = Ib
		If = H9
		Ig = Ia
		goto cL
	}
	id = 0
bb:
	if id == 0 {
		goto ac
	}
	n0 = c + 72
cJ:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = jK
	ZS = *(*int64)(unsafe.Add(a, uint32(n0)))
	jL = ZS
	goto bG
ez:
	bu = hH + 8
	goto eA
eB:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	Fp = c + 80
	nk = 0
	Fq = *(*int32)(unsafe.Add(a, uint32(Fp)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(Fp)))
	if Fq == nl {
		goto kN
	}
	hI = Fq - nl
	cZ = 0
	hJ = nk
	hK = nk
	hL = nk
kO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = cZ + nl
	H = int32(*(*int8)(unsafe.Add(a, uint32(bv))))
	if 0 <= H {
		goto kP
	}
	Fr = 255
	if uint32((base.I32_clz((H^-1)&Fr)-29)&Fr) <= 252 {
		goto z
	}
	aB = base.I32_clz(H<<24 ^ -1)
	Fs = cZ + aB
	if uint32(hI) < uint32(Fs) {
		goto kQ
	}
	Fv = -32
	Fw = bv + 1
	hM = int32(*(*int8)(unsafe.Add(a, uint32(Fw))))
	if base.B2i32(H == Fv)&base.B2i32(hM&Fv != -96)|base.B2i32(H == -19)&base.B2i32(-97 < hM)|(base.B2i32(H == -16)&base.B2i32(hM < -112)|base.B2i32(H == -12)&base.B2i32(-113 < hM)) != 0 {
		goto z
	}
	Fx = H & 255
	if uint32(H) <= 4294967231 {
		goto bc
	}
	T8 = int32(*(*int8)(unsafe.Add(a, uint32(Fw))))
	if -64 <= T8 {
		goto z
	}
	if aB == 2 {
		goto bc
	}
	T9 = int32(*(*int8)(unsafe.Add(a, uint32(bv+2))))
	if -65 < T9 {
		goto z
	}
	if aB == 3 {
		goto bc
	}
	Ua = int32(*(*int8)(unsafe.Add(a, uint32(bv+3))))
	if -65 < Ua {
		goto z
	}
	if aB == 1 {
		FU = Fx
		FV = hK
		FW = hL
		goto kR
	}
bc:
	Fy = -1
	Fz = int32(int64(Fy<<(uint(7-aB)%32))^int64(Fy)) & Fx
	nm = aB - 1
	FA = nm & 3
	if FA != 0 {
		goto kS
	}
	FI = bv
	nq = Fz
	FJ = nm
	FK = hK
	FL = hL
kT:
	FM = 2
	Uc = *(*int32)(unsafe.Add(a, uint32(aB<<(uint(FM)%32))+uint32(_consts[26])))
	if 3 <= uint32(aB-FM) {
		goto kU
	}
	ns = nq
	hO = FK
	nt = FL
kV:
	if base.B2i32(nt&67108832 == 864)|base.B2i32(uint32(ns) < uint32(Uc)) != 0 {
		goto cM
	}
	if 65536 <= uint32(hO) {
		goto kW
	}
	FU = ns
	FV = hO
	FW = nt
kR:
	Uh = int32(*(*uint8)(unsafe.Add(a, uint32(bu+hJ))))
	if FU == Uh {
		goto kX
	}
	eo = 0
ad:
	if eo != 0 {
		goto eM
	}
	goto O
kN:
	eo = 1
	goto ad
z:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
kY:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
kZ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
k0:
	eo = 1
	goto ad
cN:
	F0 = 1
	F1 = FX + F0
	if uint32(F1) < uint32(hI) {
		cZ = F1
		hJ = hJ + F0
		hK = FY
		hL = FZ
		goto kO
	}
	goto k0
kP:
	T7 = int32(*(*uint8)(unsafe.Add(a, uint32(bu+hJ))))
	if T7 == H&255 {
		FX = cZ
		FY = hK
		FZ = hL
		goto cN
	}
	eo = 0
	goto ad
kQ:
	if uint32(hI) < uint32(cZ+2) {
		goto kZ
	}
	Ft = -32
	en = int32(*(*int8)(unsafe.Add(a, uint32(bv+1))))
	Fu = -112
	if base.B2i32(H == Ft)&base.B2i32(en&Ft != -96)|base.B2i32(H == -19)&base.B2i32(-97 < en)|(base.B2i32(H == -16)&base.B2i32(en < Fu)|base.B2i32(H == -12)&base.B2i32(Fu <= en))|(base.B2i32(aB == 3)|base.B2i32(-64 <= en)) != 0 {
		goto z
	}
	if uint32(hI) < uint32(cZ+3) {
		goto kY
	}
	goto z
kX:
	FX = Fs - 1
	FY = FV
	FZ = FW
	goto cN
cM:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
kW:
	if 1114112 <= uint32(hO) {
		goto cM
	}
	eo = 0
	goto ad
kS:
	FB = bv
	nn = Fz
	FC = nm
	FD = FA
k1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FE = nn << 6
	no = 1
	np = FB + no
	Ub = int32(*(*uint8)(unsafe.Add(a, uint32(np))))
	FF = FE | Ub&63
	FG = FC - no
	FH = FD - no
	if FH != 0 {
		FB = np
		nn = FF
		FC = FG
		FD = FH
		goto k1
	}
	FI = np
	nq = FF
	FJ = FG
	FK = FE
	FL = nn
	goto kT
kU:
	c0 = FI + 4
	FN = nq
	FO = FJ
k2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ud = int32(*(*uint8)(unsafe.Add(a, uint32(c0-1))))
	hN = 63
	Ue = int32(*(*uint8)(unsafe.Add(a, uint32(c0-2))))
	Uf = int32(*(*uint8)(unsafe.Add(a, uint32(c0-3))))
	nr = 6
	FP = Ud&hN | (Ue&hN|(FN<<12|Uf&hN<<(uint(nr)%32)))<<(uint(nr)%32)
	FQ = FP << (uint(nr) % 32)
	Ug = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	FR = FQ | Ug&hN
	FS = 4
	FT = FO - FS
	if FT != 0 {
		c0 = c0 + FS
		FN = FR
		FO = FT
		goto k2
	}
	ns = FR
	hO = FQ
	nt = FP
	goto kV
eC:
	hW = 1
	goto ax
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
k3:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
k4:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
k5:
	hW = nC
	goto ax
bd:
	goto k5
cO:
	GK = 1
	GL = GG + GK
	if uint32(GL) < uint32(hP) {
		c1 = GL
		c2 = GJ
		hQ = GH
		hR = GI
		goto eD
	}
	nC = GK
	goto bd
eE:
	Ui = int32(*(*uint16)(unsafe.Add(a, uint32(bu+c2<<1))))
	if Ui == I&65535 {
		GG = c1
		GH = hQ
		GI = hR
		GJ = c2 + 1
		goto cO
	}
	hW = 0
	goto ax
eF:
	if uint32(hP) < uint32(c1+2) {
		goto k4
	}
	F6 = -32
	ep = int32(*(*int8)(unsafe.Add(a, uint32(bw+1))))
	F7 = -112
	if base.B2i32(I == F6)&base.B2i32(ep&F6 != -96)|base.B2i32(I == -19)&base.B2i32(-97 < ep)|(base.B2i32(I == -16)&base.B2i32(ep < F7)|base.B2i32(I == -12)&base.B2i32(F7 <= ep))|(base.B2i32(aC == 3)|base.B2i32(-64 <= ep)) != 0 {
		goto h
	}
	if uint32(hP) < uint32(c1+3) {
		goto k3
	}
	goto h
bF:
	GG = F5 - 1
	GH = GE
	GI = GF
	GJ = GD + c2
	goto cO
eL:
	if 1114111 < uint32(c4) {
		goto bE
	}
	GB = 0
	GC = c2 << 1
	Ut = int32(*(*uint16)(unsafe.Add(a, uint32(bu+GC))))
	if Ut != (int32(uint32(c4)>>10)-10304)&65535 {
		nC = GB
		goto bd
	}
	Uu = int32(*(*uint16)(unsafe.Add(a, uint32(GC+(bu+2)))))
	if Uu != (hU|56320)&57343 {
		nC = GB
		goto bd
	}
	GD = 2
	GE = c4
	GF = hV
	goto bF
eH:
	Ge = bw
	nx = Gc
	Gf = nw
	Gg = Gd
k6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gh = nx << 6
	ny = 1
	nz = Ge + ny
	Um = int32(*(*uint8)(unsafe.Add(a, uint32(nz))))
	Gi = Gh | Um&63
	Gj = Gf - ny
	Gk = Gg - ny
	if Gk != 0 {
		Ge = nz
		nx = Gi
		Gf = Gj
		Gg = Gk
		goto k6
	}
	Gl = nz
	nA = Gi
	Gm = Gj
	Gn = Gh
	Go = nx
	goto eI
eJ:
	c3 = Gl + 4
	Gq = nA
	Gr = Gm
k7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Uo = int32(*(*uint8)(unsafe.Add(a, uint32(c3-1))))
	hT = 63
	Up = int32(*(*uint8)(unsafe.Add(a, uint32(c3-2))))
	Uq = int32(*(*uint8)(unsafe.Add(a, uint32(c3-3))))
	nB = 6
	Gs = Uo&hT | (Up&hT|(Gq<<12|Uq&hT<<(uint(nB)%32)))<<(uint(nB)%32)
	Gt = Gs << (uint(nB) % 32)
	Ur = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	Gu = Gt | Ur&hT
	Gv = 4
	Gw = Gr - Gv
	if Gw != 0 {
		c3 = c3 + Gv
		Gq = Gu
		Gr = Gw
		goto k7
	}
	hU = Gu
	c4 = Gt
	hV = Gs
	goto eK
kx:
	ZR = *(*int64)(unsafe.Add(a, uint32(c)+72))
	nF = GQ
	jK = ZR
	nG = 1
	goto cI
ky:
	GU = int32(1) << (uint(32-Uw) % 32)
	goto kz
ac:
	GO = nG
	nD = hX
	nE = nE + 1
	GP = GT
	qn = jK
	goto kw
kA:
	bx = hY + 8
	goto kB
kC:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	GY = c + 80
	nH = 0
	GZ = *(*int32)(unsafe.Add(a, uint32(GY)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(GY)))
	if GZ == nI {
		goto k8
	}
	hZ = GZ - nI
	c5 = 0
	h0 = nH
	h1 = nH
	h2 = nH
k9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = c5 + nI
	J = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	if 0 <= J {
		goto la
	}
	G2 = 255
	if uint32((base.I32_clz((J^-1)&G2)-29)&G2) <= 252 {
		goto A
	}
	aD = base.I32_clz(J<<24 ^ -1)
	G3 = c5 + aD
	if uint32(hZ) < uint32(G3) {
		goto lb
	}
	G6 = -32
	G7 = by + 1
	h3 = int32(*(*int8)(unsafe.Add(a, uint32(G7))))
	if base.B2i32(J == G6)&base.B2i32(h3&G6 != -96)|base.B2i32(J == -19)&base.B2i32(-97 < h3)|(base.B2i32(J == -16)&base.B2i32(h3 < -112)|base.B2i32(J == -12)&base.B2i32(-113 < h3)) != 0 {
		goto A
	}
	G8 = J & 255
	if uint32(J) <= 4294967231 {
		goto be
	}
	UA = int32(*(*int8)(unsafe.Add(a, uint32(G7))))
	if -64 <= UA {
		goto A
	}
	if aD == 2 {
		goto be
	}
	UB = int32(*(*int8)(unsafe.Add(a, uint32(by+2))))
	if -65 < UB {
		goto A
	}
	if aD == 3 {
		goto be
	}
	UC = int32(*(*int8)(unsafe.Add(a, uint32(by+3))))
	if -65 < UC {
		goto A
	}
	if aD == 1 {
		Hv = G8
		Hw = h1
		Hx = h2
		goto lc
	}
be:
	G9 = -1
	Ha = int32(int64(G9<<(uint(7-aD)%32))^int64(G9)) & G8
	nJ = aD - 1
	Hb = nJ & 3
	if Hb != 0 {
		goto ld
	}
	Hj = by
	nN = Ha
	Hk = nJ
	Hl = h1
	Hm = h2
le:
	Hn = 2
	UE = *(*int32)(unsafe.Add(a, uint32(aD<<(uint(Hn)%32))+uint32(_consts[26])))
	if 3 <= uint32(aD-Hn) {
		goto lf
	}
	nP = nN
	h5 = Hl
	nQ = Hm
lg:
	if base.B2i32(nQ&67108832 == 864)|base.B2i32(uint32(nP) < uint32(UE)) != 0 {
		goto cP
	}
	if 65536 <= uint32(h5) {
		goto lh
	}
	Hv = nP
	Hw = h5
	Hx = nQ
lc:
	UJ = int32(*(*uint8)(unsafe.Add(a, uint32(bx+h0))))
	if Hv == UJ {
		goto li
	}
	er = 0
ae:
	if er == 0 {
		goto ac
	}
	n0 = c + 72
	goto cJ
k8:
	er = 1
	goto ae
A:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
lj:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
lk:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
ll:
	er = 1
	goto ae
cQ:
	HB = 1
	HC = Hy + HB
	if uint32(HC) < uint32(hZ) {
		c5 = HC
		h0 = h0 + HB
		h1 = Hz
		h2 = HA
		goto k9
	}
	goto ll
la:
	Uz = int32(*(*uint8)(unsafe.Add(a, uint32(bx+h0))))
	if Uz == J&255 {
		Hy = c5
		Hz = h1
		HA = h2
		goto cQ
	}
	er = 0
	goto ae
lb:
	if uint32(hZ) < uint32(c5+2) {
		goto lk
	}
	G4 = -32
	eq = int32(*(*int8)(unsafe.Add(a, uint32(by+1))))
	G5 = -112
	if base.B2i32(J == G4)&base.B2i32(eq&G4 != -96)|base.B2i32(J == -19)&base.B2i32(-97 < eq)|(base.B2i32(J == -16)&base.B2i32(eq < G5)|base.B2i32(J == -12)&base.B2i32(G5 <= eq))|(base.B2i32(aD == 3)|base.B2i32(-64 <= eq)) != 0 {
		goto A
	}
	if uint32(hZ) < uint32(c5+3) {
		goto lj
	}
	goto A
li:
	Hy = G3 - 1
	Hz = Hw
	HA = Hx
	goto cQ
cP:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
lh:
	if 1114112 <= uint32(h5) {
		goto cP
	}
	er = 0
	goto ae
ld:
	Hc = by
	nK = Ha
	Hd = nJ
	He = Hb
lm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hf = nK << 6
	nL = 1
	nM = Hc + nL
	UD = int32(*(*uint8)(unsafe.Add(a, uint32(nM))))
	Hg = Hf | UD&63
	Hh = Hd - nL
	Hi = He - nL
	if Hi != 0 {
		Hc = nM
		nK = Hg
		Hd = Hh
		He = Hi
		goto lm
	}
	Hj = nM
	nN = Hg
	Hk = Hh
	Hl = Hf
	Hm = nK
	goto le
lf:
	c6 = Hj + 4
	Ho = nN
	Hp = Hk
ln:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	UF = int32(*(*uint8)(unsafe.Add(a, uint32(c6-1))))
	h4 = 63
	UG = int32(*(*uint8)(unsafe.Add(a, uint32(c6-2))))
	UH = int32(*(*uint8)(unsafe.Add(a, uint32(c6-3))))
	nO = 6
	Hq = UF&h4 | (UG&h4|(Ho<<12|UH&h4<<(uint(nO)%32)))<<(uint(nO)%32)
	Hr = Hq << (uint(nO) % 32)
	UI = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	Hs = Hr | UI&h4
	Ht = 4
	Hu = Hp - Ht
	if Hu != 0 {
		c6 = c6 + Ht
		Ho = Hs
		Hp = Hu
		goto ln
	}
	nP = Hs
	h5 = Hr
	nQ = Hq
	goto lg
kD:
	id = 1
	goto bb
y:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
lo:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
lp:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
lq:
	id = nZ
	goto bb
bf:
	goto lq
cR:
	Il = 1
	Im = Ih + Il
	if uint32(Im) < uint32(h6) {
		c7 = Im
		c8 = Ik
		h7 = Ii
		h8 = Ij
		goto kE
	}
	nZ = Il
	goto bf
kF:
	UK = int32(*(*uint16)(unsafe.Add(a, uint32(bx+c8<<1))))
	if UK == K&65535 {
		Ih = c7
		Ii = h7
		Ij = h8
		Ik = c8 + 1
		goto cR
	}
	id = 0
	goto bb
kG:
	if uint32(h6) < uint32(c7+2) {
		goto lp
	}
	HH = -32
	es = int32(*(*int8)(unsafe.Add(a, uint32(bz+1))))
	HI = -112
	if base.B2i32(K == HH)&base.B2i32(es&HH != -96)|base.B2i32(K == -19)&base.B2i32(-97 < es)|(base.B2i32(K == -16)&base.B2i32(es < HI)|base.B2i32(K == -12)&base.B2i32(HI <= es))|(base.B2i32(aE == 3)|base.B2i32(-64 <= es)) != 0 {
		goto y
	}
	if uint32(h6) < uint32(c7+3) {
		goto lo
	}
	goto y
cL:
	Ih = HG - 1
	Ii = If
	Ij = Ig
	Ik = Ie + c8
	goto cR
kM:
	if 1114111 < uint32(da) {
		goto cK
	}
	Ic = 0
	Id = c8 << 1
	UV = int32(*(*uint16)(unsafe.Add(a, uint32(bx+Id))))
	if UV != (int32(uint32(da)>>10)-10304)&65535 {
		nZ = Ic
		goto bf
	}
	UW = int32(*(*uint16)(unsafe.Add(a, uint32(Id+(bx+2)))))
	if UW != (ib|56320)&57343 {
		nZ = Ic
		goto bf
	}
	Ie = 2
	If = da
	Ig = ic
	goto cL
kI:
	HP = bz
	nU = HN
	HQ = nT
	HR = HO
lr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HS = nU << 6
	nV = 1
	nW = HP + nV
	UO = int32(*(*uint8)(unsafe.Add(a, uint32(nW))))
	HT = HS | UO&63
	HU = HQ - nV
	HV = HR - nV
	if HV != 0 {
		HP = nW
		nU = HT
		HQ = HU
		HR = HV
		goto lr
	}
	HW = nW
	nX = HT
	HX = HU
	HY = HS
	HZ = nU
	goto kJ
kK:
	c9 = HW + 4
	H1 = nX
	H2 = HX
ls:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	UQ = int32(*(*uint8)(unsafe.Add(a, uint32(c9-1))))
	ia = 63
	UR = int32(*(*uint8)(unsafe.Add(a, uint32(c9-2))))
	US = int32(*(*uint8)(unsafe.Add(a, uint32(c9-3))))
	nY = 6
	H3 = UQ&ia | (UR&ia|(H1<<12|US&ia<<(uint(nY)%32)))<<(uint(nY)%32)
	H4 = H3 << (uint(nY) % 32)
	UT = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	H5 = H4 | UT&ia
	H6 = 4
	H7 = H2 - H6
	if H7 != 0 {
		c9 = c9 + H6
		H1 = H5
		H2 = H7
		goto ls
	}
	ib = H5
	da = H4
	ic = H3
	goto kL
iJ:
	ZU = *(*int64)(unsafe.Add(a, uint32(c)+72))
	n6 = Is
	jM = ZU
	n7 = 1
	goto cp
iK:
	Iw = int32(1) << (uint(32-U4) % 32)
	goto iL
X:
	Iq = n7
	n4 = ih
	n5 = n5 + 1
	Ir = Iv
	qo = jM
	goto iI
iM:
	bA = ii + 8
	goto iN
iO:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	IA = c + 80
	n8 = 0
	IB = *(*int32)(unsafe.Add(a, uint32(IA)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(IA)))
	if IB == n9 {
		goto lt
	}
	ij = IB - n9
	db = 0
	ik = n8
	il = n8
	im = n8
lu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = db + n9
	L = int32(*(*int8)(unsafe.Add(a, uint32(bB))))
	if 0 <= L {
		goto lv
	}
	IC = 255
	if uint32((base.I32_clz((L^-1)&IC)-29)&IC) <= 252 {
		goto B
	}
	aF = base.I32_clz(L<<24 ^ -1)
	ID = db + aF
	if uint32(ij) < uint32(ID) {
		goto lw
	}
	IG = -32
	IH = bB + 1
	in = int32(*(*int8)(unsafe.Add(a, uint32(IH))))
	if base.B2i32(L == IG)&base.B2i32(in&IG != -96)|base.B2i32(L == -19)&base.B2i32(-97 < in)|(base.B2i32(L == -16)&base.B2i32(in < -112)|base.B2i32(L == -12)&base.B2i32(-113 < in)) != 0 {
		goto B
	}
	II = L & 255
	if uint32(L) <= 4294967231 {
		goto bg
	}
	U8 = int32(*(*int8)(unsafe.Add(a, uint32(IH))))
	if -64 <= U8 {
		goto B
	}
	if aF == 2 {
		goto bg
	}
	U9 = int32(*(*int8)(unsafe.Add(a, uint32(bB+2))))
	if -65 < U9 {
		goto B
	}
	if aF == 3 {
		goto bg
	}
	Va = int32(*(*int8)(unsafe.Add(a, uint32(bB+3))))
	if -65 < Va {
		goto B
	}
	if aF == 1 {
		I5 = II
		I6 = il
		I7 = im
		goto lx
	}
bg:
	IJ = -1
	IK = int32(int64(IJ<<(uint(7-aF)%32))^int64(IJ)) & II
	oa = aF - 1
	IL = oa & 3
	if IL != 0 {
		goto ly
	}
	IT = bB
	oe = IK
	IU = oa
	IV = il
	IW = im
lz:
	IX = 2
	Vc = *(*int32)(unsafe.Add(a, uint32(aF<<(uint(IX)%32))+uint32(_consts[26])))
	if 3 <= uint32(aF-IX) {
		goto lA
	}
	og = oe
	ip = IV
	oh = IW
lB:
	if base.B2i32(oh&67108832 == 864)|base.B2i32(uint32(og) < uint32(Vc)) != 0 {
		goto cS
	}
	if 65536 <= uint32(ip) {
		goto lC
	}
	I5 = og
	I6 = ip
	I7 = oh
lx:
	Vh = int32(*(*uint8)(unsafe.Add(a, uint32(bA+ik))))
	if I5 == Vh {
		goto lD
	}
	eu = 0
af:
	if eu == 0 {
		goto X
	}
	or = c + 72
	goto cq
lt:
	eu = 1
	goto af
B:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
lE:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
lF:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
lG:
	eu = 1
	goto af
cT:
	Jb = 1
	Jc = I8 + Jb
	if uint32(Jc) < uint32(ij) {
		db = Jc
		ik = ik + Jb
		il = I9
		im = Ja
		goto lu
	}
	goto lG
lv:
	U7 = int32(*(*uint8)(unsafe.Add(a, uint32(bA+ik))))
	if U7 == L&255 {
		I8 = db
		I9 = il
		Ja = im
		goto cT
	}
	eu = 0
	goto af
lw:
	if uint32(ij) < uint32(db+2) {
		goto lF
	}
	IE = -32
	et = int32(*(*int8)(unsafe.Add(a, uint32(bB+1))))
	IF = -112
	if base.B2i32(L == IE)&base.B2i32(et&IE != -96)|base.B2i32(L == -19)&base.B2i32(-97 < et)|(base.B2i32(L == -16)&base.B2i32(et < IF)|base.B2i32(L == -12)&base.B2i32(IF <= et))|(base.B2i32(aF == 3)|base.B2i32(-64 <= et)) != 0 {
		goto B
	}
	if uint32(ij) < uint32(db+3) {
		goto lE
	}
	goto B
lD:
	I8 = ID - 1
	I9 = I6
	Ja = I7
	goto cT
cS:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
lC:
	if 1114112 <= uint32(ip) {
		goto cS
	}
	eu = 0
	goto af
ly:
	IM = bB
	ob = IK
	IN = oa
	IO = IL
lH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IP = ob << 6
	oc = 1
	od = IM + oc
	Vb = int32(*(*uint8)(unsafe.Add(a, uint32(od))))
	IQ = IP | Vb&63
	IR = IN - oc
	IS = IO - oc
	if IS != 0 {
		IM = od
		ob = IQ
		IN = IR
		IO = IS
		goto lH
	}
	IT = od
	oe = IQ
	IU = IR
	IV = IP
	IW = ob
	goto lz
lA:
	dc = IT + 4
	IY = oe
	IZ = IU
lI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Vd = int32(*(*uint8)(unsafe.Add(a, uint32(dc-1))))
	io = 63
	Ve = int32(*(*uint8)(unsafe.Add(a, uint32(dc-2))))
	Vf = int32(*(*uint8)(unsafe.Add(a, uint32(dc-3))))
	of = 6
	I0 = Vd&io | (Ve&io|(IY<<12|Vf&io<<(uint(of)%32)))<<(uint(of)%32)
	I1 = I0 << (uint(of) % 32)
	Vg = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	I2 = I1 | Vg&io
	I3 = 4
	I4 = IZ - I3
	if I4 != 0 {
		dc = dc + I3
		IY = I2
		IZ = I4
		goto lI
	}
	og = I2
	ip = I1
	oh = I0
	goto lB
iP:
	ix = 1
	goto aZ
s:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
lJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
lK:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
lL:
	ix = oq
	goto aZ
bh:
	goto lL
cU:
	JV = 1
	JW = JR + JV
	if uint32(JW) < uint32(iq) {
		dd = JW
		de = JU
		ir = JS
		is = JT
		goto iQ
	}
	oq = JV
	goto bh
iR:
	Vi = int32(*(*uint16)(unsafe.Add(a, uint32(bA+de<<1))))
	if Vi == N&65535 {
		JR = dd
		JS = ir
		JT = is
		JU = de + 1
		goto cU
	}
	ix = 0
	goto aZ
iS:
	if uint32(iq) < uint32(dd+2) {
		goto lK
	}
	Jh = -32
	ev = int32(*(*int8)(unsafe.Add(a, uint32(bC+1))))
	Ji = -112
	if base.B2i32(N == Jh)&base.B2i32(ev&Jh != -96)|base.B2i32(N == -19)&base.B2i32(-97 < ev)|(base.B2i32(N == -16)&base.B2i32(ev < Ji)|base.B2i32(N == -12)&base.B2i32(Ji <= ev))|(base.B2i32(aG == 3)|base.B2i32(-64 <= ev)) != 0 {
		goto s
	}
	if uint32(iq) < uint32(dd+3) {
		goto lJ
	}
	goto s
cs:
	JR = Jg - 1
	JS = JP
	JT = JQ
	JU = JO + de
	goto cU
iY:
	if 1114111 < uint32(dg) {
		goto cr
	}
	JM = 0
	JN = de << 1
	Vt = int32(*(*uint16)(unsafe.Add(a, uint32(bA+JN))))
	if Vt != (int32(uint32(dg)>>10)-10304)&65535 {
		oq = JM
		goto bh
	}
	Vu = int32(*(*uint16)(unsafe.Add(a, uint32(JN+(bA+2)))))
	if Vu != (iv|56320)&57343 {
		oq = JM
		goto bh
	}
	JO = 2
	JP = dg
	JQ = iw
	goto cs
iU:
	Jp = bC
	ol = Jn
	Jq = ok
	Jr = Jo
lM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Js = ol << 6
	om = 1
	on = Jp + om
	Vm = int32(*(*uint8)(unsafe.Add(a, uint32(on))))
	Jt = Js | Vm&63
	Ju = Jq - om
	Jv = Jr - om
	if Jv != 0 {
		Jp = on
		ol = Jt
		Jq = Ju
		Jr = Jv
		goto lM
	}
	Jw = on
	oo = Jt
	Jx = Ju
	Jy = Js
	Jz = ol
	goto iV
iW:
	df = Jw + 4
	JB = oo
	JC = Jx
lN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Vo = int32(*(*uint8)(unsafe.Add(a, uint32(df-1))))
	iu = 63
	Vp = int32(*(*uint8)(unsafe.Add(a, uint32(df-2))))
	Vq = int32(*(*uint8)(unsafe.Add(a, uint32(df-3))))
	op = 6
	JD = Vo&iu | (Vp&iu|(JB<<12|Vq&iu<<(uint(op)%32)))<<(uint(op)%32)
	JE = JD << (uint(op) % 32)
	Vr = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	JF = JE | Vr&iu
	JG = 4
	JH = JC - JG
	if JH != 0 {
		df = df + JG
		JB = JF
		JC = JH
		goto lN
	}
	iv = JF
	dg = JE
	iw = JD
	goto iX
eO:
	Vz = 0
	JY = ac & -1048576
	VA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(JY|int32(uint32(ac)>>6)&16380-192)))))
	if int32(uint32(VA)>>(uint(int32(uint32(ac)>>3))%32))&1 == Vz {
		goto lO
	}
lP:
	VF = *(*int32)(unsafe.Add(a, uint32(iy)))
	af = VF
	goto ay
lO:
	VB = *(*int32)(unsafe.Add(a, uint32(JY)+32))
	VC = *(*int32)(unsafe.Add(a, uint32(VB)+4))
	VD = int32(*(*uint8)(unsafe.Add(a, uint32(ac&-4096)+4)))
	VE = *(*int32)(unsafe.Add(a, uint32(VD<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, VC, ac, VE)
	a = m.M
	b = m.StepsLeft
	goto lP
eP:
	J5 = J3
	goto eQ
eR:
	ox = *(*int32)(unsafe.Add(a, uint32(J6)+76))
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = ox
	if ox != 0 {
		goto lQ
	}
lR:
	J8 = 1
	*(*uint8)(unsafe.Add(a, uint32(aH)+12)) = uint8(J8)
	J9 = J8
	goto eS
lQ:
	J7 = 0
	m.StepsLeft = b - 1
	Fn1154(m, ox, 8495374, J7, aH+8, 31, J7)
	a = m.M
	b = m.StepsLeft
	goto lR
lS:
	Kd = 0
	m.StepsLeft = b - 1
	Fn10874(m, Kd, Kd)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eT:
	Ka = oy + 32
	goto eU
eV:
	Kb = *(*int32)(unsafe.Add(a, uint32(oy)+4))
	VQ = *(*int32)(unsafe.Add(a, uint32(Kb)+3444))
	if VQ == 0 {
		goto lS
	}
	VR = *(*int32)(unsafe.Add(a, uint32(Kb)+3440))
	VS = *(*int32)(unsafe.Add(a, uint32(VR)))
	m.StepsLeft = b - 1
	Fn3524(m, VS, ov)
	a = m.M
	b = m.StepsLeft
	VT = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+12)))
	Kc = VT
	goto eW
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = oA
	if oA != 0 {
		goto lT
	}
	Oz = 0
lU:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = Oz
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dA
	if dA != 0 {
		goto lV
	}
lW:
	af = 0
	goto ay
bi:
	ad = 0
	bW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if uint32(bW-11) < 4294967286 {
		ag = ad
		goto c
	}
	Y6 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	Oj = *(*int32)(unsafe.Add(a, uint32(W)))
	if Oj&64 != 0 {
		goto lX
	}
	ae = Y6
lY:
	if Oj&1024 != 0 {
		goto lZ
	}
	Za = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	Or = Za - 48
	if 9 < uint32(Or&65535) {
		ag = ad
		goto c
	}
	jy = Or & 255
	if jy == 0 {
		goto l0
	}
	if uint32(bW) < 2 {
		bX = jy
		goto I
	}
	Os = ae + bW<<1
	Ot = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+2)))
	if 9 < uint32((Ot-48)&65535) {
		goto l1
	}
	jz = jy
	dz = ae + 4
	Ou = Ot
l2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pL = Ou & 15
	pM = pL + jz*10
	if uint32(Os) <= uint32(dz) {
		jA = pM
		pN = dz
		jB = jz
		pO = pL
		goto cV
	}
	Ov = int32(*(*uint16)(unsafe.Add(a, uint32(dz))))
	if uint32((Ov-48)&65535) <= 9 {
		jz = pM
		dz = dz + 2
		Ou = Ov
		goto l2
	}
	jA = pM
	pN = dz
	jB = jz
	pO = pL
cV:
	if pN != Os {
		ag = ad
		goto c
	}
	if uint32(jB) < 429496729 {
		bX = jA
		goto I
	}
	if base.B2i32(jB == 429496729)&base.B2i32(uint32(pO) < 5) == 0 {
		ag = ad
		goto c
	}
	bX = jA
I:
	*(*int32)(unsafe.Add(a, uint32(c+80))) = bX
	ag = 1
c:
	if ag == 0 {
		dA = W
		goto ag
	}
	Ow = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Ox = *(*int32)(unsafe.Add(a, uint32(W)))
	Oy = Ox | 512
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(W))), uint32(Oy))
	if Ox&2048|base.B2i32(65535 < uint32(Ow)) != 0 {
		dA = W
		goto ag
	}
	Zb = Ow<<16 | Oy | 2048
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(W))), uint32(Zb))
	dA = W
	goto ag
iH:
	VZ = *(*int32)(unsafe.Add(a, uint32(oB)+940))
	V0 = *(*int32)(unsafe.Add(a, uint32(VZ)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = V0
	if e == 0 {
		goto l3
	}
	V2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if V2 == 2 {
		goto l4
	}
	if uint32(e) <= 20 {
		goto l5
	}
	aT = c + 80
	if uint32(e) <= 513 {
		goto l6
	}
	m.StepsLeft = b - 1
	eO = Fn1061(m, e+9)
	a = m.M
	b = m.StepsLeft
	if eO == 0 {
		goto cW
	}
	*(*int64)(unsafe.Add(a, uint32(eO))) = 0
	Nj = 1
	Yk = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(eO))), uint32(Nj))
	Nk = eO + 8
	*(*uint8)(unsafe.Add(a, uint32(Nk+e))) = uint8(Yk)
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = e + Nj
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = Nk
	*(*int32)(unsafe.Add(a, uint32(aT))) = e
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 3
cX:
	pr = 0
	Yl = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if Yl == pr {
		pD = pr
		goto cY
	}
	aU = c + 16
	eP = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Ym = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jh = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if Ym == jh {
		goto l7
	}
	if eR == eQ {
		goto ah
	}
	jk = eQ - eR
	dv = 0
	jl = jh
	bS = jh
	jm = jh
l8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Yx = *(*int32)(unsafe.Add(a, uint32(aU)))
	bT = Yx + dv
	R = int32(*(*int8)(unsafe.Add(a, uint32(bT))))
	if 0 <= R {
		goto l9
	}
	Nv = 255
	if uint32((base.I32_clz((R^-1)&Nv)-29)&Nv) <= 252 {
		goto C
	}
	aL = base.I32_clz(R<<24 ^ -1)
	Nw = dv + aL
	if uint32(jk) < uint32(Nw) {
		goto ma
	}
	Nz = -32
	NA = bT + 1
	jn = int32(*(*int8)(unsafe.Add(a, uint32(NA))))
	if base.B2i32(R == Nz)&base.B2i32(jn&Nz != -96)|base.B2i32(R == -19)&base.B2i32(-97 < jn)|(base.B2i32(R == -16)&base.B2i32(jn < -112)|base.B2i32(R == -12)&base.B2i32(-113 < jn)) != 0 {
		goto C
	}
	NB = R & 255
	if uint32(R) <= 4294967231 {
		goto bj
	}
	Yy = int32(*(*int8)(unsafe.Add(a, uint32(NA))))
	if -64 <= Yy {
		goto C
	}
	if aL == 2 {
		goto bj
	}
	Yz = int32(*(*int8)(unsafe.Add(a, uint32(bT+2))))
	if -65 < Yz {
		goto C
	}
	if aL == 3 {
		goto bj
	}
	YA = int32(*(*int8)(unsafe.Add(a, uint32(bT+3))))
	if -65 < YA {
		goto C
	}
	if aL == 1 {
		pz = NB
		pA = jl
		jr = bS
		pB = jm
		goto cZ
	}
bj:
	NC = -1
	ND = int32(int64(NC<<(uint(7-aL)%32))^int64(NC)) & NB
	pt = aL - 1
	NE = pt & 3
	if NE != 0 {
		goto mb
	}
	NM = bT
	px = ND
	NN = pt
	NO = jl
	NP = jm
mc:
	NQ = 2
	YC = *(*int32)(unsafe.Add(a, uint32(aL<<(uint(NQ)%32))+uint32(_consts[26])))
	if 3 <= uint32(aL-NQ) {
		goto md
	}
	jp = px
	jq = NO
	dx = NP
me:
	if base.B2i32(jq&67108832 == 864)|base.B2i32(uint32(jp) < uint32(YC)) != 0 {
		goto c0
	}
	if uint32(dx) < 65536 {
		pz = jp
		pA = jq
		jr = bS
		pB = dx
		goto cZ
	}
	if 1114111 < uint32(dx) {
		goto c0
	}
	YH = int32(uint32(dx)>>10) + -64
	*(*uint8)(unsafe.Add(a, uint32(eP+bS))) = uint8(YH)
	pz = jp
	pA = jq
	jr = bS + 1
	pB = dx
cZ:
	*(*uint8)(unsafe.Add(a, uint32(eP+jr))) = uint8(pz)
	NY = Nw - 1
	NZ = pA
	N0 = jr
	N1 = pB
mf:
	N2 = 1
	N3 = NY + N2
	if uint32(N3) < uint32(jk) {
		dv = N3
		jl = NZ
		bS = N0 + N2
		jm = N1
		goto l8
	}
ah:
	YI = *(*int32)(unsafe.Add(a, uint32(c)+80))
	YJ = 37
	js = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bU = *(*int32)(unsafe.Add(a, uint32(js+148)+392))
	jt = int32(*(*uint16)(unsafe.Add(a, uint32(bU))))
	N4 = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+2)))
	if uint32(jt) < uint32(N4) {
		goto mg
	}
	if jt == 0 {
		goto mh
	}
	N5 = bU + N4
	YM = int32(*(*uint16)(unsafe.Add(a, uint32(N5))))
	*(*uint16)(unsafe.Add(a, uint32(bU))) = uint16(YM)
	YN = int32(*(*uint16)(unsafe.Add(a, uint32(N5)+2)))
	*(*uint16)(unsafe.Add(a, uint32(bU)+2)) = uint16(YN)
mi:
	N6 = bU + jt
	if N6 != 0 {
		N9 = N6
		goto mj
	}
mh:
	N7 = 0
	m.StepsLeft = b - 1
	N8 = Fn3394(m, js+208, YJ, 1)
	a = m.M
	b = m.StepsLeft
	if N8 == N7 {
		bV = N7
		goto mk
	}
	N9 = N8
mj:
	YO = *(*int32)(unsafe.Add(a, uint32(js)+1736))
	*(*int32)(unsafe.Add(a, uint32(js)+1736)) = YO + 1
	bV = N9
mk:
	if bV == 0 {
		pD = pr
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bV)+20)) = T
	YP = *(*int32)(unsafe.Add(a, uint32(c)+80))
	YQ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if YQ == 3 {
		goto ml
	}
	Oa = 1048
mm:
	Ob = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bV))), uint32(Oa))
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = YP
	YR = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = YR
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Ob
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = Ob
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	YS = 48
	YT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV)+48))))
	YU = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aV)+48)), base.Ui32(YI)))
	YV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV)+48))))
	YW = *(*int32)(unsafe.Add(a, uint32(aV)+60))
	if uint32(YW) <= uint32(YV) {
		goto mn
	}
mo:
	pD = bV
cY:
	eT = c + 80
	YZ = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	switch YZ - 2 {
	case 0:
		goto mp
	case 1:
		goto mq
	default:
	}
c1:
	*(*int32)(unsafe.Add(a, uint32(eT)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(eT))) = 4294967296
	ju = pD
c2:
	if ju != 0 {
		W = ju
		goto bi
	}
ai:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	dA = 0
	goto ag
l3:
	V1 = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[31])))
	ju = V1
	goto c2
l4:
	if uint32(e) <= 10 {
		goto mr
	}
	aP = c + 80
	if uint32(e) <= 256 {
		goto ms
	}
	oU = e << 1
	m.StepsLeft = b - 1
	eC = Fn1061(m, oU+10)
	a = m.M
	b = m.StepsLeft
	if eC == 0 {
		goto c3
	}
	*(*int64)(unsafe.Add(a, uint32(eC))) = 0
	WO = 1
	WP = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(eC))), uint32(WO))
	Le = eC + 8
	*(*uint16)(unsafe.Add(a, uint32(Le+oU))) = uint16(WP)
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = oU + 2
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = Le
	*(*int32)(unsafe.Add(a, uint32(aP))) = e
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 3
c4:
	oV = 0
	WQ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if WQ == oV {
		pa = oV
		goto c5
	}
	aQ = c + 16
	eD = *(*int32)(unsafe.Add(a, uint32(c)+84))
	WR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iP = 0
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if WR == iP {
		goto mt
	}
	if eE == eF {
		goto aj
	}
	iQ = eE - eF
	dp = 0
	iR = iP
	bI = iP
	iS = iP
mu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bJ = W2 + dp
	P = int32(*(*int8)(unsafe.Add(a, uint32(bJ))))
	if 0 <= P {
		goto mv
	}
	Ln = 255
	if uint32((base.I32_clz((P^-1)&Ln)-29)&Ln) <= 252 {
		goto D
	}
	aJ = base.I32_clz(P<<24 ^ -1)
	Lo = dp + aJ
	if uint32(iQ) < uint32(Lo) {
		goto mw
	}
	Lr = -32
	Ls = bJ + 1
	iT = int32(*(*int8)(unsafe.Add(a, uint32(Ls))))
	if base.B2i32(P == Lr)&base.B2i32(iT&Lr != -96)|base.B2i32(P == -19)&base.B2i32(-97 < iT)|(base.B2i32(P == -16)&base.B2i32(iT < -112)|base.B2i32(P == -12)&base.B2i32(-113 < iT)) != 0 {
		goto D
	}
	Lt = P & 255
	if uint32(P) <= 4294967231 {
		goto bk
	}
	W3 = int32(*(*int8)(unsafe.Add(a, uint32(Ls))))
	if -64 <= W3 {
		goto D
	}
	if aJ == 2 {
		goto bk
	}
	W4 = int32(*(*int8)(unsafe.Add(a, uint32(bJ+2))))
	if -65 < W4 {
		goto D
	}
	if aJ == 3 {
		goto bk
	}
	W5 = int32(*(*int8)(unsafe.Add(a, uint32(bJ+3))))
	if -65 < W5 {
		goto D
	}
	if aJ == 1 {
		o6 = Lt
		o7 = iR
		iX = bI
		o8 = iS
		goto c6
	}
bk:
	Lu = -1
	Lv = int32(int64(Lu<<(uint(7-aJ)%32))^int64(Lu)) & Lt
	o0 = aJ - 1
	Lw = o0 & 3
	if Lw != 0 {
		goto mx
	}
	LE = bJ
	o4 = Lv
	LF = o0
	LG = iR
	LH = iS
my:
	LI = 2
	W7 = *(*int32)(unsafe.Add(a, uint32(aJ<<(uint(LI)%32))+uint32(_consts[26])))
	if 3 <= uint32(aJ-LI) {
		goto mz
	}
	iV = o4
	iW = LG
	dr = LH
mA:
	if base.B2i32(iW&67108832 == 864)|base.B2i32(uint32(iV) < uint32(W7)) != 0 {
		goto c7
	}
	if uint32(dr) < 65536 {
		o6 = iV
		o7 = iW
		iX = bI
		o8 = dr
		goto c6
	}
	if 1114111 < uint32(dr) {
		goto c7
	}
	LQ = 1
	Xc = int32(uint32(dr)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(eD+bI<<(uint(LQ)%32)))) = uint16(Xc)
	o6 = iV&1023 | -9216
	o7 = iW
	iX = bI + LQ
	o8 = dr
c6:
	LR = 1
	*(*uint16)(unsafe.Add(a, uint32(eD+iX<<(uint(LR)%32)))) = uint16(o6)
	LS = Lo - LR
	LT = o7
	LU = iX
	LV = o8
mB:
	LW = 1
	LX = LS + LW
	if uint32(LX) < uint32(iQ) {
		dp = LX
		iR = LT
		bI = LU + LW
		iS = LV
		goto mu
	}
aj:
	Xd = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Xe = 37
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bK = *(*int32)(unsafe.Add(a, uint32(iY+148)+392))
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(bK))))
	LY = int32(*(*uint16)(unsafe.Add(a, uint32(bK)+2)))
	if uint32(iZ) < uint32(LY) {
		goto mC
	}
	if iZ == 0 {
		goto mD
	}
	LZ = bK + LY
	Xh = int32(*(*uint16)(unsafe.Add(a, uint32(LZ))))
	*(*uint16)(unsafe.Add(a, uint32(bK))) = uint16(Xh)
	Xi = int32(*(*uint16)(unsafe.Add(a, uint32(LZ)+2)))
	*(*uint16)(unsafe.Add(a, uint32(bK)+2)) = uint16(Xi)
mE:
	L0 = bK + iZ
	if L0 != 0 {
		Ma = L0
		goto mF
	}
mD:
	L8 = 0
	m.StepsLeft = b - 1
	L9 = Fn3394(m, iY+208, Xe, 1)
	a = m.M
	b = m.StepsLeft
	if L9 == L8 {
		bL = L8
		goto mG
	}
	Ma = L9
mF:
	Xj = *(*int32)(unsafe.Add(a, uint32(iY)+1736))
	*(*int32)(unsafe.Add(a, uint32(iY)+1736)) = Xj + 1
	bL = Ma
mG:
	if bL == 0 {
		pa = oV
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bL)+20)) = T
	Xk = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Xl = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if Xl == 3 {
		goto mH
	}
	Mb = 24
mI:
	Mc = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bL))), uint32(Mb))
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = Xk
	Xm = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = Xm
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Mc
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = Mc
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Xn = 48
	Xo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)+48))))
	Xp = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aR)+48)), base.Ui32(Xd<<1)))
	Xq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)+48))))
	Xr = *(*int32)(unsafe.Add(a, uint32(aR)+60))
	if uint32(Xr) <= uint32(Xq) {
		goto mJ
	}
mK:
	pa = bL
c5:
	eH = c + 80
	Xu = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	switch Xu - 2 {
	case 0:
		goto mL
	case 1:
		goto mM
	default:
	}
c8:
	*(*int32)(unsafe.Add(a, uint32(eH)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(eH))) = 8589934592
	ju = pa
	goto c2
mr:
	if uint32(e) <= 6 {
		goto mN
	}
	Wa = 36
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bF = *(*int32)(unsafe.Add(a, uint32(iB+144)+392))
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	Kk = int32(*(*uint16)(unsafe.Add(a, uint32(bF)+2)))
	if uint32(iC) < uint32(Kk) {
		goto mO
	}
	if iC == 0 {
		goto mP
	}
	Kl = bF + Kk
	Wd = int32(*(*uint16)(unsafe.Add(a, uint32(Kl))))
	*(*uint16)(unsafe.Add(a, uint32(bF))) = uint16(Wd)
	We = int32(*(*uint16)(unsafe.Add(a, uint32(Kl)+2)))
	*(*uint16)(unsafe.Add(a, uint32(bF)+2)) = uint16(We)
mQ:
	Km = bF + iC
	if Km != 0 {
		Kp = Km
		goto mR
	}
mP:
	Kn = 0
	m.StepsLeft = b - 1
	Ko = Fn3394(m, iB+208, Wa, 1)
	a = m.M
	b = m.StepsLeft
	if Ko == Kn {
		ex = Kn
		goto mS
	}
	Kp = Ko
mR:
	Wf = *(*int32)(unsafe.Add(a, uint32(iB)+1736))
	*(*int32)(unsafe.Add(a, uint32(iB)+1736)) = Wf + 1
	ex = Kp
mS:
	if ex == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ex)+28)) = T
	Wg = 216
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ex))), uint32(Wg))
	iD = ex
mT:
	*(*int32)(unsafe.Add(a, uint32(iD)+4)) = e
	aO = c + 16
	ey = iD + 8
	Wh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iE = 0
	ez = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if Wh == iE {
		goto mU
	}
	if ez == eA {
		goto ak
	}
	iF = ez - eA
	dk = 0
	iG = iE
	bG = iE
	iH = iE
mV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ws = *(*int32)(unsafe.Add(a, uint32(aO)))
	bH = Ws + dk
	O = int32(*(*int8)(unsafe.Add(a, uint32(bH))))
	if 0 <= O {
		goto mW
	}
	Ky = 255
	if uint32((base.I32_clz((O^-1)&Ky)-29)&Ky) <= 252 {
		goto E
	}
	aI = base.I32_clz(O<<24 ^ -1)
	Kz = dk + aI
	if uint32(iF) < uint32(Kz) {
		goto mX
	}
	KC = -32
	KD = bH + 1
	iI = int32(*(*int8)(unsafe.Add(a, uint32(KD))))
	if base.B2i32(O == KC)&base.B2i32(iI&KC != -96)|base.B2i32(O == -19)&base.B2i32(-97 < iI)|(base.B2i32(O == -16)&base.B2i32(iI < -112)|base.B2i32(O == -12)&base.B2i32(-113 < iI)) != 0 {
		goto E
	}
	KE = O & 255
	if uint32(O) <= 4294967231 {
		goto bl
	}
	Wt = int32(*(*int8)(unsafe.Add(a, uint32(KD))))
	if -64 <= Wt {
		goto E
	}
	if aI == 2 {
		goto bl
	}
	Wu = int32(*(*int8)(unsafe.Add(a, uint32(bH+2))))
	if -65 < Wu {
		goto E
	}
	if aI == 3 {
		goto bl
	}
	Wv = int32(*(*int8)(unsafe.Add(a, uint32(bH+3))))
	if -65 < Wv {
		goto E
	}
	if aI == 1 {
		oM = KE
		oN = iG
		iM = bG
		oO = iH
		goto c9
	}
bl:
	KF = -1
	KG = int32(int64(KF<<(uint(7-aI)%32))^int64(KF)) & KE
	oG = aI - 1
	KH = oG & 3
	if KH != 0 {
		goto mY
	}
	KP = bH
	oK = KG
	KQ = oG
	KR = iG
	KS = iH
mZ:
	KT = 2
	Wx = *(*int32)(unsafe.Add(a, uint32(aI<<(uint(KT)%32))+uint32(_consts[26])))
	if 3 <= uint32(aI-KT) {
		goto m0
	}
	iK = oK
	iL = KR
	dm = KS
m1:
	if base.B2i32(iL&67108832 == 864)|base.B2i32(uint32(iK) < uint32(Wx)) != 0 {
		goto da
	}
	if uint32(dm) < 65536 {
		oM = iK
		oN = iL
		iM = bG
		oO = dm
		goto c9
	}
	if 1114111 < uint32(dm) {
		goto da
	}
	K1 = 1
	WC = int32(uint32(dm)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(ey+bG<<(uint(K1)%32)))) = uint16(WC)
	oM = iK&1023 | -9216
	oN = iL
	iM = bG + K1
	oO = dm
c9:
	K2 = 1
	*(*uint16)(unsafe.Add(a, uint32(ey+iM<<(uint(K2)%32)))) = uint16(oM)
	K3 = Kz - K2
	K4 = oN
	K5 = iM
	K6 = oO
m2:
	K7 = 1
	K8 = K3 + K7
	if uint32(K8) < uint32(iF) {
		dk = K8
		iG = K4
		bG = K5 + K7
		iH = K6
		goto mV
	}
ak:
	W = iD
	goto bi
mN:
	V3 = 37
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bE = *(*int32)(unsafe.Add(a, uint32(iz+148)+392))
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	Ke = int32(*(*uint16)(unsafe.Add(a, uint32(bE)+2)))
	if uint32(iA) < uint32(Ke) {
		goto m3
	}
	if iA == 0 {
		goto m4
	}
	Kf = bE + Ke
	V6 = int32(*(*uint16)(unsafe.Add(a, uint32(Kf))))
	*(*uint16)(unsafe.Add(a, uint32(bE))) = uint16(V6)
	V7 = int32(*(*uint16)(unsafe.Add(a, uint32(Kf)+2)))
	*(*uint16)(unsafe.Add(a, uint32(bE)+2)) = uint16(V7)
m5:
	Kg = bE + iA
	if Kg != 0 {
		Kj = Kg
		goto m6
	}
m4:
	Kh = 0
	m.StepsLeft = b - 1
	Ki = Fn3394(m, iz+208, V3, 1)
	a = m.M
	b = m.StepsLeft
	if Ki == Kh {
		ew = Kh
		goto m7
	}
	Kj = Ki
m6:
	V8 = *(*int32)(unsafe.Add(a, uint32(iz)+1736))
	*(*int32)(unsafe.Add(a, uint32(iz)+1736)) = V8 + 1
	ew = Kj
m7:
	if ew == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ew)+20)) = T
	V9 = 88
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ew))), uint32(V9))
	iD = ew
	goto mT
m3:
	V4 = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	V5 = iA + V4
	*(*uint16)(unsafe.Add(a, uint32(bE))) = uint16(V5)
	goto m5
mO:
	Wb = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	Wc = iC + Wb
	*(*uint16)(unsafe.Add(a, uint32(bF))) = uint16(Wc)
	goto mQ
E:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
da:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
m8:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
m9:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
mU:
	if ez == eA {
		goto ak
	}
	Kq = ez - eA
	Kr = Kq & 3
	Ks = 0
	if uint32(eA-ez) <= 4294967292 {
		goto na
	}
	oD = Ks
nb:
	oE = oD
	oF = ey + oD<<1
	Kv = Kr
nc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Wq = *(*int32)(unsafe.Add(a, uint32(aO)))
	Wr = int32(*(*uint8)(unsafe.Add(a, uint32(Wq+oE))))
	*(*uint16)(unsafe.Add(a, uint32(oF))) = uint16(Wr)
	Kw = 1
	Kx = Kv - Kw
	if Kx != 0 {
		oE = oE + Kw
		oF = oF + 2
		Kv = Kx
		goto nc
	}
	goto ak
na:
	di = Ks
	dj = ey
nd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Wi = *(*int32)(unsafe.Add(a, uint32(aO)))
	Wj = int32(*(*uint8)(unsafe.Add(a, uint32(Wi+di))))
	*(*uint16)(unsafe.Add(a, uint32(dj))) = uint16(Wj)
	Kt = 2
	Wk = *(*int32)(unsafe.Add(a, uint32(aO)))
	Wl = int32(*(*uint8)(unsafe.Add(a, uint32(Wk+di+1))))
	*(*uint16)(unsafe.Add(a, uint32(dj+Kt))) = uint16(Wl)
	Ku = 4
	Wm = *(*int32)(unsafe.Add(a, uint32(aO)))
	Wn = int32(*(*uint8)(unsafe.Add(a, uint32(Wm+di+Kt))))
	*(*uint16)(unsafe.Add(a, uint32(dj+Ku))) = uint16(Wn)
	Wo = *(*int32)(unsafe.Add(a, uint32(aO)))
	Wp = int32(*(*uint8)(unsafe.Add(a, uint32(Wo+di+3))))
	*(*uint16)(unsafe.Add(a, uint32(dj+6))) = uint16(Wp)
	oC = di + Ku
	if Kq&-4 != oC {
		di = oC
		dj = dj + 8
		goto nd
	}
	if Kr == 0 {
		goto ak
	}
	oD = oC
	goto nb
mW:
	*(*uint16)(unsafe.Add(a, uint32(ey+bG<<1))) = uint16(O)
	K3 = dk
	K4 = iG
	K5 = bG
	K6 = iH
	goto m2
mX:
	if uint32(iF) < uint32(dk+2) {
		goto m9
	}
	KA = -32
	eB = int32(*(*int8)(unsafe.Add(a, uint32(bH+1))))
	KB = -112
	if base.B2i32(O == KA)&base.B2i32(eB&KA != -96)|base.B2i32(O == -19)&base.B2i32(-97 < eB)|(base.B2i32(O == -16)&base.B2i32(eB < KB)|base.B2i32(O == -12)&base.B2i32(KB <= eB))|(base.B2i32(aI == 3)|base.B2i32(-64 <= eB)) != 0 {
		goto E
	}
	if uint32(iF) < uint32(dk+3) {
		goto m8
	}
	goto E
mY:
	KI = bH
	oH = KG
	KJ = oG
	KK = KH
ne:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KL = oH << 6
	oI = 1
	oJ = KI + oI
	Ww = int32(*(*uint8)(unsafe.Add(a, uint32(oJ))))
	KM = KL | Ww&63
	KN = KJ - oI
	KO = KK - oI
	if KO != 0 {
		KI = oJ
		oH = KM
		KJ = KN
		KK = KO
		goto ne
	}
	KP = oJ
	oK = KM
	KQ = KN
	KR = oH
	KS = KL
	goto mZ
m0:
	dl = KP + 4
	KU = oK
	KV = KQ
nf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Wy = int32(*(*uint8)(unsafe.Add(a, uint32(dl-1))))
	iJ = 63
	Wz = int32(*(*uint8)(unsafe.Add(a, uint32(dl-2))))
	WA = int32(*(*uint8)(unsafe.Add(a, uint32(dl-3))))
	oL = 6
	KW = Wy&iJ | (Wz&iJ|(KU<<12|WA&iJ<<(uint(oL)%32)))<<(uint(oL)%32)
	KX = KW << (uint(oL) % 32)
	WB = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	KY = KX | WB&iJ
	KZ = 4
	K0 = KV - KZ
	if K0 != 0 {
		dl = dl + KZ
		KU = KY
		KV = K0
		goto nf
	}
	iK = KY
	iL = KW
	dm = KX
	goto m1
c3:
	*(*int64)(unsafe.Add(a, uint32(aP))) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 0
	goto c4
ms:
	iN = e << 1
	m.StepsLeft = b - 1
	K9 = Fn1061(m, iN)
	a = m.M
	b = m.StepsLeft
	if K9 != 0 {
		Ld = K9
		goto db
	}
	WD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	La = 0
	WE = m.G1
	WF = *(*int32)(unsafe.Add(a, uint32(WE+172)))
	WG = *(*int32)(unsafe.Add(a, uint32(WF)+112))
	WH = *(*int32)(unsafe.Add(a, uint32(WG)+968))
	if WH != 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn3511(m, WD+832)
	a = m.M
	b = m.StepsLeft
	switch La {
	case 0:
		goto ng
	case 1:
		goto nh
	case 2:
		goto ni
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
db:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = Ld
	*(*int32)(unsafe.Add(a, uint32(aP))) = e
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 2
	goto c4
nj:
	if oP != 0 {
		Ld = oP
		goto db
	}
	WL = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= WL {
		goto nk
	}
nl:
	goto c3
dc:
	goto nj
bm:
	oP = 0
	goto dc
bn:
	if iO != 0 {
		oP = iO
		goto dc
	}
	if l0 == 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto bm
ng:
	m.StepsLeft = b - 1
	WK = Fn1061(m, iN)
	a = m.M
	b = m.StepsLeft
	iO = WK
	goto bn
ni:
	m.StepsLeft = b - 1
	WJ = Fn1064(m, La, iN)
	a = m.M
	b = m.StepsLeft
	iO = WJ
	goto bn
nh:
	m.StepsLeft = b - 1
	WI = Fn1063(m, iN, 1)
	a = m.M
	b = m.StepsLeft
	iO = WI
	goto bn
nk:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	oQ = l0 + 1104
	WM = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if oQ == WM {
		goto nm
	}
nn:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	oS = l0 + 1128
	WN = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if oS == WN {
		goto no
	}
np:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto nl
nm:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	oR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = oR + 3936
	Lb = *(*int32)(unsafe.Add(a, uint32(oR)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = Lb
	*(*int32)(unsafe.Add(a, uint32(Lb))) = oQ
	*(*int32)(unsafe.Add(a, uint32(oR)+3940)) = oQ
	goto nn
no:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = oT + 3816
	Lc = *(*int32)(unsafe.Add(a, uint32(oT)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = Lc
	*(*int32)(unsafe.Add(a, uint32(Lc))) = oS
	*(*int32)(unsafe.Add(a, uint32(oT)+3820)) = oS
	goto np
D:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
nq:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
nr:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
mt:
	if eE == eF {
		goto aj
	}
	Lf = eE - eF
	Lg = Lf & 3
	Lh = 0
	if uint32(eF-eE) <= 4294967292 {
		goto ns
	}
	oX = Lh
nt:
	oY = oX
	oZ = eD + oX<<1
	Lk = Lg
nu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	W1 = int32(*(*uint8)(unsafe.Add(a, uint32(W0+oY))))
	*(*uint16)(unsafe.Add(a, uint32(oZ))) = uint16(W1)
	Ll = 1
	Lm = Lk - Ll
	if Lm != 0 {
		oY = oY + Ll
		oZ = oZ + 2
		Lk = Lm
		goto nu
	}
	goto aj
ns:
	dn = Lh
	do = eD
nv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	WS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	WT = int32(*(*uint8)(unsafe.Add(a, uint32(WS+dn))))
	*(*uint16)(unsafe.Add(a, uint32(do))) = uint16(WT)
	Li = 2
	WU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	WV = int32(*(*uint8)(unsafe.Add(a, uint32(WU+dn+1))))
	*(*uint16)(unsafe.Add(a, uint32(do+Li))) = uint16(WV)
	Lj = 4
	WW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	WX = int32(*(*uint8)(unsafe.Add(a, uint32(WW+dn+Li))))
	*(*uint16)(unsafe.Add(a, uint32(do+Lj))) = uint16(WX)
	WY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	WZ = int32(*(*uint8)(unsafe.Add(a, uint32(WY+dn+3))))
	*(*uint16)(unsafe.Add(a, uint32(do+6))) = uint16(WZ)
	oW = dn + Lj
	if Lf&-4 != oW {
		dn = oW
		do = do + 8
		goto nv
	}
	if Lg == 0 {
		goto aj
	}
	oX = oW
	goto nt
mv:
	*(*uint16)(unsafe.Add(a, uint32(eD+bI<<1))) = uint16(P)
	LS = dp
	LT = iR
	LU = bI
	LV = iS
	goto mB
mw:
	if uint32(iQ) < uint32(dp+2) {
		goto nr
	}
	Lp = -32
	eG = int32(*(*int8)(unsafe.Add(a, uint32(bJ+1))))
	Lq = -112
	if base.B2i32(P == Lp)&base.B2i32(eG&Lp != -96)|base.B2i32(P == -19)&base.B2i32(-97 < eG)|(base.B2i32(P == -16)&base.B2i32(eG < Lq)|base.B2i32(P == -12)&base.B2i32(Lq <= eG))|(base.B2i32(aJ == 3)|base.B2i32(-64 <= eG)) != 0 {
		goto D
	}
	if uint32(iQ) < uint32(dp+3) {
		goto nq
	}
	goto D
mx:
	Lx = bJ
	o1 = Lv
	Ly = o0
	Lz = Lw
nw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	LA = o1 << 6
	o2 = 1
	o3 = Lx + o2
	W6 = int32(*(*uint8)(unsafe.Add(a, uint32(o3))))
	LB = LA | W6&63
	LC = Ly - o2
	LD = Lz - o2
	if LD != 0 {
		Lx = o3
		o1 = LB
		Ly = LC
		Lz = LD
		goto nw
	}
	LE = o3
	o4 = LB
	LF = LC
	LG = o1
	LH = LA
	goto my
mz:
	dq = LE + 4
	LJ = o4
	LK = LF
nx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W8 = int32(*(*uint8)(unsafe.Add(a, uint32(dq-1))))
	iU = 63
	W9 = int32(*(*uint8)(unsafe.Add(a, uint32(dq-2))))
	Xa = int32(*(*uint8)(unsafe.Add(a, uint32(dq-3))))
	o5 = 6
	LL = W8&iU | (W9&iU|(LJ<<12|Xa&iU<<(uint(o5)%32)))<<(uint(o5)%32)
	LM = LL << (uint(o5) % 32)
	Xb = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	LN = LM | Xb&iU
	LO = 4
	LP = LK - LO
	if LP != 0 {
		dq = dq + LO
		LJ = LN
		LK = LP
		goto nx
	}
	iV = LN
	iW = LL
	dr = LM
	goto mA
mC:
	Xf = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	Xg = iZ + Xf
	*(*uint16)(unsafe.Add(a, uint32(bK))) = uint16(Xg)
	goto mE
mH:
	Mb = 4120
	goto mI
mJ:
	Md = *(*int32)(unsafe.Add(a, uint32(aR)))
	Me = aR + 60
	Xs = *(*int32)(unsafe.Add(a, uint32(Md)+968))
	if Xs != 0 {
		goto dd
	}
	Mf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR+48)))))
	Xt = *(*int32)(unsafe.Add(a, uint32(Me)))
	Mg = *(*int32)(unsafe.Add(a, uint32(Me)+8))
	if Mg == -1 {
		goto ny
	}
	o9 = Mg
nz:
	if uint32(Mf) < uint32(o9) {
		goto dd
	}
	m.StepsLeft = b - 1
	Fn3485(m, Md+832, aR, 5, Mf, o9)
	a = m.M
	b = m.StepsLeft
dd:
	goto mK
ny:
	o9 = Xt
	goto nz
de:
	m.StepsLeft = b - 1
	Fn1062(m, Mi)
	a = m.M
	b = m.StepsLeft
	goto c8
mM:
	Xw = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	pb = Xw - 8
	Mh = 1
	Xx = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(pb))), base.Ui32(Mh)))
	if Xx != Mh {
		goto c8
	}
	Xy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(pb)))))
	Mi = pb
	goto de
mL:
	Xv = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	Mi = Xv
	goto de
l5:
	if uint32(e) <= 12 {
		goto nA
	}
	XG = 36
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bN = *(*int32)(unsafe.Add(a, uint32(i2+144)+392))
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	Mp = int32(*(*uint16)(unsafe.Add(a, uint32(bN)+2)))
	if uint32(i3) < uint32(Mp) {
		goto nB
	}
	if i3 == 0 {
		goto nC
	}
	Mq = bN + Mp
	XJ = int32(*(*uint16)(unsafe.Add(a, uint32(Mq))))
	*(*uint16)(unsafe.Add(a, uint32(bN))) = uint16(XJ)
	XK = int32(*(*uint16)(unsafe.Add(a, uint32(Mq)+2)))
	*(*uint16)(unsafe.Add(a, uint32(bN)+2)) = uint16(XK)
nD:
	Mr = bN + i3
	if Mr != 0 {
		Mu = Mr
		goto nE
	}
nC:
	Ms = 0
	m.StepsLeft = b - 1
	Mt = Fn3394(m, i2+208, XG, 1)
	a = m.M
	b = m.StepsLeft
	if Mt == Ms {
		eJ = Ms
		goto nF
	}
	Mu = Mt
nE:
	XL = *(*int32)(unsafe.Add(a, uint32(i2)+1736))
	*(*int32)(unsafe.Add(a, uint32(i2)+1736)) = XL + 1
	eJ = Mu
nF:
	if eJ == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(eJ)+28)) = T
	XM = 1240
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(eJ))), uint32(XM))
	i4 = eJ
nG:
	*(*int32)(unsafe.Add(a, uint32(i4)+4)) = e
	aS = c + 16
	eK = i4 + 8
	XN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i5 = 0
	eL = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if XN == i5 {
		goto nH
	}
	if eM == eL {
		goto al
	}
	i8 = eL - eM
	ds = 0
	i9 = i5
	bP = i5
	ja = i5
nI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	XY = *(*int32)(unsafe.Add(a, uint32(aS)))
	bQ = XY + ds
	Q = int32(*(*int8)(unsafe.Add(a, uint32(bQ))))
	if 0 <= Q {
		goto nJ
	}
	MF = 255
	if uint32((base.I32_clz((Q^-1)&MF)-29)&MF) <= 252 {
		goto F
	}
	aK = base.I32_clz(Q<<24 ^ -1)
	MG = ds + aK
	if uint32(i8) < uint32(MG) {
		goto nK
	}
	MJ = -32
	MK = bQ + 1
	jb = int32(*(*int8)(unsafe.Add(a, uint32(MK))))
	if base.B2i32(Q == MJ)&base.B2i32(jb&MJ != -96)|base.B2i32(Q == -19)&base.B2i32(-97 < jb)|(base.B2i32(Q == -16)&base.B2i32(jb < -112)|base.B2i32(Q == -12)&base.B2i32(-113 < jb)) != 0 {
		goto F
	}
	ML = Q & 255
	if uint32(Q) <= 4294967231 {
		goto bo
	}
	XZ = int32(*(*int8)(unsafe.Add(a, uint32(MK))))
	if -64 <= XZ {
		goto F
	}
	if aK == 2 {
		goto bo
	}
	X0 = int32(*(*int8)(unsafe.Add(a, uint32(bQ+2))))
	if -65 < X0 {
		goto F
	}
	if aK == 3 {
		goto bo
	}
	X1 = int32(*(*int8)(unsafe.Add(a, uint32(bQ+3))))
	if -65 < X1 {
		goto F
	}
	if aK == 1 {
		pj = ML
		pk = i9
		jf = bP
		pl = ja
		goto df
	}
bo:
	MM = -1
	MN = int32(int64(MM<<(uint(7-aK)%32))^int64(MM)) & ML
	pd = aK - 1
	MO = pd & 3
	if MO != 0 {
		goto nL
	}
	MW = bQ
	ph = MN
	MX = pd
	MY = i9
	MZ = ja
nM:
	M0 = 2
	X3 = *(*int32)(unsafe.Add(a, uint32(aK<<(uint(M0)%32))+uint32(_consts[26])))
	if 3 <= uint32(aK-M0) {
		goto nN
	}
	jd = ph
	je = MY
	du = MZ
nO:
	if base.B2i32(je&67108832 == 864)|base.B2i32(uint32(jd) < uint32(X3)) != 0 {
		goto dg
	}
	if uint32(du) < 65536 {
		pj = jd
		pk = je
		jf = bP
		pl = du
		goto df
	}
	if 1114111 < uint32(du) {
		goto dg
	}
	X8 = int32(uint32(du)>>10) + -64
	*(*uint8)(unsafe.Add(a, uint32(eK+bP))) = uint8(X8)
	pj = jd
	pk = je
	jf = bP + 1
	pl = du
df:
	*(*uint8)(unsafe.Add(a, uint32(eK+jf))) = uint8(pj)
	M8 = MG - 1
	M9 = pk
	Na = jf
	Nb = pl
nP:
	Nc = 1
	Nd = M8 + Nc
	if uint32(Nd) < uint32(i8) {
		ds = Nd
		i9 = M9
		bP = Na + Nc
		ja = Nb
		goto nI
	}
al:
	W = i4
	goto bi
nA:
	Xz = 37
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bM = *(*int32)(unsafe.Add(a, uint32(i0+148)+392))
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	Mj = int32(*(*uint16)(unsafe.Add(a, uint32(bM)+2)))
	if uint32(i1) < uint32(Mj) {
		goto nQ
	}
	if i1 == 0 {
		goto nR
	}
	Mk = bM + Mj
	XC = int32(*(*uint16)(unsafe.Add(a, uint32(Mk))))
	*(*uint16)(unsafe.Add(a, uint32(bM))) = uint16(XC)
	XD = int32(*(*uint16)(unsafe.Add(a, uint32(Mk)+2)))
	*(*uint16)(unsafe.Add(a, uint32(bM)+2)) = uint16(XD)
nS:
	Ml = bM + i1
	if Ml != 0 {
		Mo = Ml
		goto nT
	}
nR:
	Mm = 0
	m.StepsLeft = b - 1
	Mn = Fn3394(m, i0+208, Xz, 1)
	a = m.M
	b = m.StepsLeft
	if Mn == Mm {
		eI = Mm
		goto nU
	}
	Mo = Mn
nT:
	XE = *(*int32)(unsafe.Add(a, uint32(i0)+1736))
	*(*int32)(unsafe.Add(a, uint32(i0)+1736)) = XE + 1
	eI = Mo
nU:
	if eI == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(eI)+20)) = T
	XF = 1112
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(eI))), uint32(XF))
	i4 = eI
	goto nG
nQ:
	XA = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	XB = i1 + XA
	*(*uint16)(unsafe.Add(a, uint32(bM))) = uint16(XB)
	goto nS
nB:
	XH = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	XI = i3 + XH
	*(*uint16)(unsafe.Add(a, uint32(bN))) = uint16(XI)
	goto nD
F:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
nV:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
nW:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
nH:
	if eM == eL {
		goto al
	}
	Mv = eL - eM
	Mw = Mv & 3
	Mx = 0
	if uint32(eM-eL) <= 4294967292 {
		goto nX
	}
	MB = Mx
nY:
	i7 = MB
	MC = Mw
nZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	XW = *(*int32)(unsafe.Add(a, uint32(aS)))
	XX = int32(*(*uint8)(unsafe.Add(a, uint32(XW+i7))))
	*(*uint8)(unsafe.Add(a, uint32(eK+i7))) = uint8(XX)
	MD = 1
	ME = MC - MD
	if ME != 0 {
		i7 = i7 + MD
		MC = ME
		goto nZ
	}
	goto al
nX:
	bO = Mx
n0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = eK + bO
	XO = *(*int32)(unsafe.Add(a, uint32(aS)))
	XP = int32(*(*uint8)(unsafe.Add(a, uint32(XO+bO))))
	*(*uint8)(unsafe.Add(a, uint32(i6))) = uint8(XP)
	My = 1
	XQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	XR = int32(*(*uint8)(unsafe.Add(a, uint32(XQ+bO+My))))
	*(*uint8)(unsafe.Add(a, uint32(i6+My))) = uint8(XR)
	Mz = 2
	XS = *(*int32)(unsafe.Add(a, uint32(aS)))
	XT = int32(*(*uint8)(unsafe.Add(a, uint32(XS+bO+Mz))))
	*(*uint8)(unsafe.Add(a, uint32(i6+Mz))) = uint8(XT)
	MA = 3
	XU = *(*int32)(unsafe.Add(a, uint32(aS)))
	XV = int32(*(*uint8)(unsafe.Add(a, uint32(XU+bO+MA))))
	*(*uint8)(unsafe.Add(a, uint32(i6+MA))) = uint8(XV)
	pc = bO + 4
	if Mv&-4 != pc {
		bO = pc
		goto n0
	}
	if Mw == 0 {
		goto al
	}
	MB = pc
	goto nY
nJ:
	*(*uint8)(unsafe.Add(a, uint32(eK+bP))) = uint8(Q)
	M8 = ds
	M9 = i9
	Na = bP
	Nb = ja
	goto nP
nK:
	if uint32(i8) < uint32(ds+2) {
		goto nW
	}
	MH = -32
	eN = int32(*(*int8)(unsafe.Add(a, uint32(bQ+1))))
	MI = -112
	if base.B2i32(Q == MH)&base.B2i32(eN&MH != -96)|base.B2i32(Q == -19)&base.B2i32(-97 < eN)|(base.B2i32(Q == -16)&base.B2i32(eN < MI)|base.B2i32(Q == -12)&base.B2i32(MI <= eN))|(base.B2i32(aK == 3)|base.B2i32(-64 <= eN)) != 0 {
		goto F
	}
	if uint32(i8) < uint32(ds+3) {
		goto nV
	}
	goto F
nL:
	MP = bQ
	pe = MN
	MQ = pd
	MR = MO
n1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	MS = pe << 6
	pf = 1
	pg = MP + pf
	X2 = int32(*(*uint8)(unsafe.Add(a, uint32(pg))))
	MT = MS | X2&63
	MU = MQ - pf
	MV = MR - pf
	if MV != 0 {
		MP = pg
		pe = MT
		MQ = MU
		MR = MV
		goto n1
	}
	MW = pg
	ph = MT
	MX = MU
	MY = pe
	MZ = MS
	goto nM
nN:
	dt = MW + 4
	M1 = ph
	M2 = MX
n2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X4 = int32(*(*uint8)(unsafe.Add(a, uint32(dt-1))))
	jc = 63
	X5 = int32(*(*uint8)(unsafe.Add(a, uint32(dt-2))))
	X6 = int32(*(*uint8)(unsafe.Add(a, uint32(dt-3))))
	pi = 6
	M3 = X4&jc | (X5&jc|(M1<<12|X6&jc<<(uint(pi)%32)))<<(uint(pi)%32)
	M4 = M3 << (uint(pi) % 32)
	X7 = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	M5 = M4 | X7&jc
	M6 = 4
	M7 = M2 - M6
	if M7 != 0 {
		dt = dt + M6
		M1 = M5
		M2 = M7
		goto n2
	}
	jd = M5
	je = M3
	du = M4
	goto nO
cW:
	*(*int64)(unsafe.Add(a, uint32(aT))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 0
	goto cX
l6:
	m.StepsLeft = b - 1
	Ne = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if Ne != 0 {
		Ni = Ne
		goto dh
	}
	X9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Nf = 0
	Ya = m.G1
	Yb = *(*int32)(unsafe.Add(a, uint32(Ya+172)))
	Yc = *(*int32)(unsafe.Add(a, uint32(Yb)+112))
	Yd = *(*int32)(unsafe.Add(a, uint32(Yc)+968))
	if Yd != 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	Fn3511(m, X9+832)
	a = m.M
	b = m.StepsLeft
	switch Nf {
	case 0:
		goto n3
	case 1:
		goto n4
	case 2:
		goto n5
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = Ni
	*(*int32)(unsafe.Add(a, uint32(aT))) = e
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 2
	goto cX
n6:
	if pm != 0 {
		Ni = pm
		goto dh
	}
	Yh = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= Yh {
		goto n7
	}
n8:
	goto cW
di:
	goto n6
bp:
	pm = 0
	goto di
bq:
	if jg != 0 {
		pm = jg
		goto di
	}
	if l0 == 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto bp
n3:
	m.StepsLeft = b - 1
	Yg = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	jg = Yg
	goto bq
n5:
	m.StepsLeft = b - 1
	Yf = Fn1064(m, Nf, e)
	a = m.M
	b = m.StepsLeft
	jg = Yf
	goto bq
n4:
	m.StepsLeft = b - 1
	Ye = Fn1063(m, e, 1)
	a = m.M
	b = m.StepsLeft
	jg = Ye
	goto bq
n7:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	pn = l0 + 1104
	Yi = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if pn == Yi {
		goto n9
	}
oa:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	pp = l0 + 1128
	Yj = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if pp == Yj {
		goto ob
	}
oc:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto n8
n9:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	po = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = po + 3936
	Ng = *(*int32)(unsafe.Add(a, uint32(po)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = Ng
	*(*int32)(unsafe.Add(a, uint32(Ng))) = pn
	*(*int32)(unsafe.Add(a, uint32(po)+3940)) = pn
	goto oa
ob:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	pq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = pq + 3816
	Nh = *(*int32)(unsafe.Add(a, uint32(pq)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = Nh
	*(*int32)(unsafe.Add(a, uint32(Nh))) = pp
	*(*int32)(unsafe.Add(a, uint32(pq)+3820)) = pp
	goto oc
C:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
od:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
oe:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
l7:
	if eR == eQ {
		goto ah
	}
	Nl = eQ - eR
	Nm = Nl & 3
	Nn = 0
	if uint32(eR-eQ) <= 4294967292 {
		goto of
	}
	Nr = Nn
og:
	jj = Nr
	Ns = Nm
oh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Yv = *(*int32)(unsafe.Add(a, uint32(aU)))
	Yw = int32(*(*uint8)(unsafe.Add(a, uint32(Yv+jj))))
	*(*uint8)(unsafe.Add(a, uint32(eP+jj))) = uint8(Yw)
	Nt = 1
	Nu = Ns - Nt
	if Nu != 0 {
		jj = jj + Nt
		Ns = Nu
		goto oh
	}
	goto ah
of:
	bR = Nn
oi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = eP + bR
	Yn = *(*int32)(unsafe.Add(a, uint32(aU)))
	Yo = int32(*(*uint8)(unsafe.Add(a, uint32(Yn+bR))))
	*(*uint8)(unsafe.Add(a, uint32(ji))) = uint8(Yo)
	No = 1
	Yp = *(*int32)(unsafe.Add(a, uint32(aU)))
	Yq = int32(*(*uint8)(unsafe.Add(a, uint32(Yp+bR+No))))
	*(*uint8)(unsafe.Add(a, uint32(ji+No))) = uint8(Yq)
	Np = 2
	Yr = *(*int32)(unsafe.Add(a, uint32(aU)))
	Ys = int32(*(*uint8)(unsafe.Add(a, uint32(Yr+bR+Np))))
	*(*uint8)(unsafe.Add(a, uint32(ji+Np))) = uint8(Ys)
	Nq = 3
	Yt = *(*int32)(unsafe.Add(a, uint32(aU)))
	Yu = int32(*(*uint8)(unsafe.Add(a, uint32(Yt+bR+Nq))))
	*(*uint8)(unsafe.Add(a, uint32(ji+Nq))) = uint8(Yu)
	ps = bR + 4
	if Nl&-4 != ps {
		bR = ps
		goto oi
	}
	if Nm == 0 {
		goto ah
	}
	Nr = ps
	goto og
l9:
	*(*uint8)(unsafe.Add(a, uint32(eP+bS))) = uint8(R)
	NY = dv
	NZ = jl
	N0 = bS
	N1 = jm
	goto mf
ma:
	if uint32(jk) < uint32(dv+2) {
		goto oe
	}
	Nx = -32
	eS = int32(*(*int8)(unsafe.Add(a, uint32(bT+1))))
	Ny = -112
	if base.B2i32(R == Nx)&base.B2i32(eS&Nx != -96)|base.B2i32(R == -19)&base.B2i32(-97 < eS)|(base.B2i32(R == -16)&base.B2i32(eS < Ny)|base.B2i32(R == -12)&base.B2i32(Ny <= eS))|(base.B2i32(aL == 3)|base.B2i32(-64 <= eS)) != 0 {
		goto C
	}
	if uint32(jk) < uint32(dv+3) {
		goto od
	}
	goto C
mb:
	NF = bT
	pu = ND
	NG = pt
	NH = NE
oj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	NI = pu << 6
	pv = 1
	pw = NF + pv
	YB = int32(*(*uint8)(unsafe.Add(a, uint32(pw))))
	NJ = NI | YB&63
	NK = NG - pv
	NL = NH - pv
	if NL != 0 {
		NF = pw
		pu = NJ
		NG = NK
		NH = NL
		goto oj
	}
	NM = pw
	px = NJ
	NN = NK
	NO = pu
	NP = NI
	goto mc
md:
	dw = NM + 4
	NR = px
	NS = NN
ok:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	YD = int32(*(*uint8)(unsafe.Add(a, uint32(dw-1))))
	jo = 63
	YE = int32(*(*uint8)(unsafe.Add(a, uint32(dw-2))))
	YF = int32(*(*uint8)(unsafe.Add(a, uint32(dw-3))))
	py = 6
	NT = YD&jo | (YE&jo|(NR<<12|YF&jo<<(uint(py)%32)))<<(uint(py)%32)
	NU = NT << (uint(py) % 32)
	YG = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	NV = NU | YG&jo
	NW = 4
	NX = NS - NW
	if NX != 0 {
		dw = dw + NW
		NR = NV
		NS = NX
		goto ok
	}
	jp = NV
	jq = NT
	dx = NU
	goto me
mg:
	YK = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	YL = jt + YK
	*(*uint16)(unsafe.Add(a, uint32(bU))) = uint16(YL)
	goto mi
ml:
	Oa = 5144
	goto mm
mn:
	Oc = *(*int32)(unsafe.Add(a, uint32(aV)))
	Od = aV + 60
	YX = *(*int32)(unsafe.Add(a, uint32(Oc)+968))
	if YX != 0 {
		goto dj
	}
	Oe = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV+48)))))
	YY = *(*int32)(unsafe.Add(a, uint32(Od)))
	Of = *(*int32)(unsafe.Add(a, uint32(Od)+8))
	if Of == -1 {
		goto ol
	}
	pC = Of
om:
	if uint32(Oe) < uint32(pC) {
		goto dj
	}
	m.StepsLeft = b - 1
	Fn3485(m, Oc+832, aV, 5, Oe, pC)
	a = m.M
	b = m.StepsLeft
dj:
	goto mo
ol:
	pC = YY
	goto om
dk:
	m.StepsLeft = b - 1
	Fn1062(m, Oh)
	a = m.M
	b = m.StepsLeft
	goto c1
mq:
	Y1 = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	pE = Y1 - 8
	Og = 1
	Y2 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(pE))), base.Ui32(Og)))
	if Y2 != Og {
		goto c1
	}
	Y3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(pE)))))
	Oh = pE
	goto dk
mp:
	Y0 = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	Oh = Y0
	goto dk
lX:
	ae = W + 8
	goto lY
l0:
	if bW != 1 {
		ag = ad
		goto c
	}
	bX = 0
	goto I
on:
	if bW == 1 {
		bX = 0
		goto I
	}
	ag = ad
	goto c
lZ:
	Y7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	Ok = Y7 - 48
	Ol = Ok & 255
	if 9 < uint32(Ol) {
		ag = ad
		goto c
	}
	if Ol == 0 {
		goto on
	}
	pF = Ok & 255
	if uint32(bW) < 2 {
		bX = pF
		goto I
	}
	Om = ae + bW
	Y8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	On = Y8 - 48
	if 9 < uint32(On&255) {
		goto oo
	}
	jw = pF
	dy = ae + 2
	Oo = On
op:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pG = Oo & 255
	pH = pG + jw*10
	if uint32(Om) <= uint32(dy) {
		pI = pH
		pJ = dy
		jx = jw
		pK = pG
		goto dl
	}
	Y9 = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	Op = Y9 - 48
	if uint32(Op&255) <= 9 {
		jw = pH
		dy = dy + 1
		Oo = Op
		goto op
	}
	pI = pH
	pJ = dy
	jx = jw
	pK = pG
dl:
	if pJ != Om {
		ag = ad
		goto c
	}
	Oq = 429496729
	if base.B2i32(jx == Oq)&base.B2i32(uint32(pK) < 5)|base.B2i32(uint32(jx) < uint32(Oq)) != 0 {
		bX = pI
		goto I
	}
	ag = ad
	goto c
oo:
	pI = pF
	pJ = ae + 1
	jx = 0
	pK = ad
	goto dl
l1:
	jA = jy
	pN = ae + 2
	jB = 0
	pO = ad
	goto cV
lT:
	Zc = *(*int32)(unsafe.Add(a, uint32(oA)+4))
	Oz = Zc
	goto lU
lV:
	OA = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if OA != 0 {
		goto oq
	}
	OB = U
or:
	m.StepsLeft = b - 1
	Zd = Fn6719(m, OB, c+48, c+80)
	a = m.M
	b = m.StepsLeft
	if Zd != 0 {
		af = dA
		goto ay
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto lW
oq:
	OB = OA
	goto or
eX:
	h = c
	i = 0
	goto a
az:
	if cr != 0 {
		h = c
		i = af
		goto a
	}
	Z9 = int64(*(*uint32)(unsafe.Add(a, uint32(af)+4)))
	S = cq + T&2047<<6
	Zv = *(*int32)(unsafe.Add(a, uint32(S)+40))
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = Zv
	aaa = *(*int64)(unsafe.Add(a, uint32(S)+32))
	*(*int64)(unsafe.Add(a, uint32(S)+48)) = aaa
	aab = *(*int64)(unsafe.Add(a, uint32(S)+16))
	aac = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = aac
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = aab
	Zw = *(*int32)(unsafe.Add(a, uint32(S)+24))
	Zx = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = Zx
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = Zw
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(T) | Z9<<32
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = af
	h = c
	i = af
	goto a
eY:
	eU = OC
	goto eZ
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = eU
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = p5
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = p4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jC
	p6 = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = b - 1
	aW = Fn1061(m, p6)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		goto dm
	}
	Zl = int32(*(*uint8)(unsafe.Add(a, uint32(aW-4))))
	OT = 0
	if base.B2i32(Zl&3 == OT)|base.B2i32(p6 == OT) != 0 {
		goto dm
	}
	base.MemoryFill(m, aW, int32(0), p6)
dm:
	if aW != 0 {
		goto os
	}
ot:
	p7 = 0
	goto bM
e0:
	ZW = *(*int64)(unsafe.Add(a, uint32(c)+80))
	jQ = ZW
	goto bL
bK:
	OK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(OK)
	OL = -1
	ZY = *(*int64)(unsafe.Add(a, uint32(c)+48))
	OM = pR
	pU = jE
	pV = pT
	ON = pS
	pW = 1
	OO = OK
	qp = Pf
	qq = ZY
ou:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	OP = c + 48
	if OO != 0 {
		dB = pU
		pX = OP
		jO = qp
		jP = qq
		pY = 1
		goto dn
	}
	if pV == 1 {
		goto ov
	}
	*(*int32)(unsafe.Add(a, uint32(ON))) = pV | 1
	Z0 = *(*int64)(unsafe.Add(a, uint32(bY)+1864))
	Zh = *(*int32)(unsafe.Add(a, uint32(bY)+1872))
	dB = Zh
	pX = c + 80
	jO = Z0
	jP = qq
	pY = 0
dn:
	pZ = (OM + pW) & int32(int64(OL<<(uint(OI)%32))^int64(OL))
	p0 = dB + pZ<<2
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = p0
	if dB != 0 {
		goto ow
	}
	OQ = 0
ox:
	OR = dB + OQ<<2 + pZ<<3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = OR
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	if p1 != 0 {
		goto oy
	}
	OS = pX
oz:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = jP
	Z1 = *(*int64)(unsafe.Add(a, uint32(OS)))
	jQ = Z1
	goto bL
ov:
	ZZ = *(*int64)(unsafe.Add(a, uint32(c)+80))
	dB = pU
	pX = OP
	jO = qp
	jP = ZZ
	pY = 1
	goto dn
ow:
	OQ = int32(1) << (uint(32-base.I32_wrap_i64(jO)&255) % 32)
	goto ox
do:
	OM = pZ
	pU = dB
	pV = p1
	ON = p0
	pW = pW + 1
	OO = pY
	qp = jO
	qq = jP
	goto ou
oy:
	if p1&-2 != eU {
		goto do
	}
	Zi = *(*int32)(unsafe.Add(a, uint32(OR)))
	if Zi != jC {
		goto do
	}
	OS = c + 80
	goto oz
e1:
	p4 = 0
	p5 = p2
	goto aA
os:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aW
	m.StepsLeft = b - 1
	Zm = Fn2607(m, jD, c+80, c+48, c+72)
	a = m.M
	b = m.StepsLeft
	if Zm == 0 {
		m.StepsLeft = b - 1
		Fn1062(m, aW)
		a = m.M
		b = m.StepsLeft
		goto ot
	}
	base.MemoryFill(m, aW, int32(0), int32(4096))
	p7 = aW
	goto bM
dp:
	if ql == 0 {
		goto az
	}
	Pd = ql + int32(uint32(pP)>>5)&1023<<2
	Zu = *(*int32)(unsafe.Add(a, uint32(Pd)))
	*(*int32)(unsafe.Add(a, uint32(Pd))) = int32(int64(Zu) | int64(int32(1)<<(uint(OD)%32)))
	goto az
dq:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Pa
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Pb
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dC
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dC
	Z8 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = Z8
	Zs = m.G0
	dE = Zs - 16
	m.G0 = dE
	*(*int32)(unsafe.Add(a, uint32(dE)+12)) = jF
	m.StepsLeft = b - 1
	eV = Fn1063(m, 1, 4096)
	a = m.M
	b = m.StepsLeft
	if eV != 0 {
		goto oA
	}
oB:
	Pc = 0
oC:
	m.G0 = dE + 16
	ql = Pc
	goto dp
dr:
	Pa = O9
	Pb = 0
	goto dq
br:
	qj = base.I32_wrap_i64(int64(uint64(jT) >> 32))
	qk = base.I32_wrap_i64(jT)
	if qk == 0 {
		O9 = qj
		goto dr
	}
	Zq = *(*int32)(unsafe.Add(a, uint32(qj)))
	if uint32(Zq) < 2 {
		Pa = qj
		Pb = qk
		goto dq
	}
	Zr = *(*int32)(unsafe.Add(a, uint32(qk)+4))
	ql = Zr
	goto dp
e2:
	OU = -2
	jF = int32(uint32(pP) >> 15)
	OV = jF * -1640531527
	if uint32(OV) <= 1 {
		goto oD
	}
	dC = OV & OU
oE:
	jG = *(*int32)(unsafe.Add(a, uint32(bY)+1872))
	if jG == 0 {
		goto oF
	}
	Pg = *(*int64)(unsafe.Add(a, uint32(jD)))
	OW = base.I32_wrap_i64(Pg) & 255
	p8 = int32(uint32(dC) >> (uint(OW) % 32))
	OX = 2
	p9 = jG + p8<<(uint(OX)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = p9
	OY = 32 - OW
	OZ = jG + int32(1)<<(uint(OY)%32)<<(uint(OX)%32) + p8<<3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = OZ
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	if qa == 0 {
		goto oG
	}
	if qa&-2 != dC {
		goto ds
	}
	Zn = *(*int32)(unsafe.Add(a, uint32(OZ)))
	if Zn != jF {
		goto ds
	}
	Z3 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	jT = Z3
	goto br
oD:
	dC = OU
	goto oE
oF:
	O9 = 0
	goto dr
oG:
	Z2 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	jT = Z2
	goto br
ds:
	O0 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(O0)
	O1 = -1
	Z4 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	qb = 1
	O2 = p8
	qc = jG
	O3 = p9
	O4 = O0
	qd = qa
	qr = Pg
	qs = Z4
oH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O5 = c + 48
	if O4 != 0 {
		dD = qc
		qe = O5
		jR = qr
		jS = qs
		qf = 1
		goto dt
	}
	if qd == 1 {
		goto oI
	}
	*(*int32)(unsafe.Add(a, uint32(O3))) = qd | 1
	Z6 = *(*int64)(unsafe.Add(a, uint32(bY)+1864))
	Zo = *(*int32)(unsafe.Add(a, uint32(bY)+1872))
	dD = Zo
	qe = c + 80
	jR = Z6
	jS = qs
	qf = 0
dt:
	qg = (qb + O2) & int32(int64(O1<<(uint(OY)%32))^int64(O1))
	qh = dD + qg<<2
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = qh
	if dD != 0 {
		goto oJ
	}
	O6 = 0
oK:
	O7 = dD + O6<<2 + qg<<3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = O7
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	if qi != 0 {
		goto oL
	}
	O8 = qe
oM:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = jS
	Z7 = *(*int64)(unsafe.Add(a, uint32(O8)))
	jT = Z7
	goto br
oI:
	Z5 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	dD = qc
	qe = O5
	jR = qr
	jS = Z5
	qf = 1
	goto dt
oJ:
	O6 = int32(1) << (uint(32-base.I32_wrap_i64(jR)&255) % 32)
	goto oK
du:
	qb = qb + 1
	O2 = qg
	qc = dD
	O3 = qh
	O4 = qf
	qd = qi
	qr = jR
	qs = jS
	goto oH
oL:
	if qi&-2 != dC {
		goto du
	}
	Zp = *(*int32)(unsafe.Add(a, uint32(O7)))
	if Zp != jF {
		goto du
	}
	O8 = c + 80
	goto oM
oA:
	*(*int32)(unsafe.Add(a, uint32(dE)+8)) = eV
	m.StepsLeft = b - 1
	Zt = Fn2607(m, jD, c, dE+12, dE+8)
	a = m.M
	b = m.StepsLeft
	if Zt == 0 {
		m.StepsLeft = b - 1
		Fn1062(m, eV)
		a = m.M
		b = m.StepsLeft
		goto oB
	}
	base.MemoryFill(m, eV, int32(0), int32(4096))
	Pc = eV
	goto oC
}
func Fn6963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bf, io, c, ev, ip, b1, iq, ew, X, ir, is, ex, b2, it, b3, iu int32
	var iv, iw, ix, iy, iz, iA, bg, b4, bh, b5, iB, iC, iD, ey, ez, iE int32
	var b6, eA, eB, iF, iG, iH, iI, eC, eD, iJ, iK, iL, eE, L, eF, iM int32
	var iN, iO, eG, iP, iQ, iR, eH, eI, iS, d, eJ, bi, iT, bj, iU, bk int32
	var eK, eL, bl, eM, eN, eO, eP, eQ, i, iV, B, bm, b7, b8, eR, aD int32
	var iW, b9, eS, ca, cb, aE, eT, f, cc, n, iX, eU, aF, iY, eV, aG int32
	var cd, ce, q, eW, eX, eY, cf, cg, iZ, i0, eZ, ch, e0, e1, ci, cj int32
	var i1, i2, e2, e3, e4, e5, ck, cl, i3, i4, e6, e7, e8, e9, cm, cn int32
	var i5, i6, fa, fb, fc, aH, bn, i7, co, i8, i9, ja, jb, jc, jd, je int32
	var jf, jg, jh, j, bo, ji, cp, jj, jk, jl, jm, jn, jo, jp, jq, jr int32
	var bp, js, cq, jt, ju, jv, jw, jx, jy, jz, jA, jB, fd, fe, ff, aI int32
	var cr, bq, cs, r, ct, cu, aJ, cv, fg, fh, cw, br, fi, Y, bs, jC int32
	var cx, jD, jE, jF, jG, jH, jI, jJ, jK, jL, cy, jM, fj, fk, cz, fl int32
	var fm, fn, cA, cB, aK, Z, jN, fo, aL, jO, fp, aM, cC, cD, s, fq int32
	var fr, fs, cE, cF, jP, jQ, ft, cG, fu, fv, cH, cI, jR, jS, fw, fx int32
	var fy, fz, cJ, cK, jT, jU, fA, fB, fC, fD, cL, cM, jV, jW, fE, fF int32
	var fG, aN, C, aO, aa, cN, k, cO, l, fH, fI, fJ, fK, bt, D, jX int32
	var fL, aP, jY, fM, aQ, cP, cQ, t, fN, fO, fP, cR, cS, jZ, j0, fQ int32
	var cT, fR, fS, cU, cV, j1, j2, fT, fU, fV, fW, cW, cX, j3, j4, fX int32
	var fY, fZ, f0, cY, cZ, j5, j6, f1, f2, f3, aR, f4, ab, ac, ad, bu int32
	var j7, c0, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, E, N, O, f5 int32
	var ki, bv, kj, c1, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ae, f6 int32
	var f7, ku, c2, c3, c4, c5, f8, bw, c6, f9, af, bx, kv, c7, kw, kx int32
	var ky, kz, kA, kB, kC, kD, kE, c8, kF, ga, gb, gc, gd, c9, by, ag int32
	var bz, kG, da, kH, kI, kJ, kK, kL, kM, kN, kO, kP, db, kQ, ge, dc int32
	var kR, e, kS, gf, kT, gg, dd, kU, kV, kW, kX, kY, kZ, k0, bA, de int32
	var P, df, ah, k1, bB, k2, gh, gi, dg, aS, gj, k3, k4, bC, F, dh int32
	var bD, gk, di, k5, k6, k7, k8, k9, la, lb, lc, ld, le, gl, dj, gm int32
	var aT, lf, lg, ai, gn, aU, lh, li, gp, lj, lk, ll, gq, lm, ln, lo int32
	var lp, lq, lr, ls, lt, gr, gs, gt, lu, lv, lw, lx, ly, lz, gu, gv int32
	var lA, lB, dk, aV, gw, Q, lC, aj, aW, bE, lD, dl, lE, lF, lG, lH int32
	var lI, lJ, lK, lL, lM, lN, dm, lO, aX, lP, lQ, aY, gx, lR, u, lS int32
	var lT, lU, lV, gy, gz, lW, gA, gB, dn, v, lX, lY, do, lZ, l3, l4 int32
	var gC, gD, l5, dp, l6, l7, l8, gE, bF, l9, gF, dq, gG, dr, gH, ds int32
	var gI, ma, gJ, gK, gL, gM, o, mb, G, mc, md, me, mf, mg, mh, mi int32
	var gN, mj, mk, ml, mm, mn, dt, mo, mp, mq, ak, R, mr, al, aZ, bG int32
	var ms, du, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, dv, mD, a0, mE int32
	var mF, mG, gO, gP, mH, w, mI, mJ, mK, mL, gQ, gR, mM, gS, gT, dw int32
	var x, mN, mO, dx, mP, mQ, mR, gU, gV, mS, dy, mT, mU, mV, gW, bH int32
	var mW, gX, dz, gY, dA, gZ, dB, g0, mX, g1, g2, g3, g4, p, mY, H int32
	var mZ, m0, m1, m2, m3, m4, m5, g5, m6, m7, m8, m9, na, dC, nb, nc int32
	var nd, dD, bI, g6, a1, bJ, ne, dE, nf, ng, nh, ni, nj, nk, nl, nm int32
	var nn, no, g, g7, a2, np, nq, g8, dF, g9, dG, ha, hb, nr, ns, nt int32
	var nu, nv, nw, hc, nx, ny, y, hd, nz, nA, nB, nC, nD, dH, he, nE int32
	var nF, nG, dI, nH, nI, nJ, S, nK, am, a3, bK, nL, dJ, nM, nN, nO int32
	var nP, nQ, nR, nS, nT, nU, nV, dK, nW, a4, nX, nY, nZ, n0, bL, hf int32
	var h, hg, a5, n1, n2, hh, dL, hi, dM, hj, hk, n3, n4, n5, n6, n7 int32
	var n8, hl, n9, oa, z, hm, ob, oc, od, oe, of, dN, hn, og, oh, oi int32
	var dO, oj, ok, ol, T, om, an, a6, bM, on, dP, oo, op, oq, or, os int32
	var ot, ou, ov, ow, ox, dQ, oy, a7, oz, oA, oB, oC, oD, ho, hp, hq int32
	var oE, oF, bN, oG, oH, ao, oI, bO, oJ, hr, hs, dR, a8, ht, oK, oL int32
	var bP, I, dS, bQ, hu, dT, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV int32
	var hv, dU, hw, a9, oW, oX, ap, hx, ba, oY, oZ, hy, o0, o1, o2, hz int32
	var o3, o4, o5, o6, o7, o8, o9, pa, hA, hB, hC, pb, pc, pd, pe, pf int32
	var pg, J, dV, ph, pi, K, dW, pj, dX, pk, hD, hE, hF, pl, pm, hG int32
	var hH, pn, hI, dY, hJ, po, pp, hK, hL, pq, pr, ps, hM, dZ, pt, pu int32
	var A, aq, bb, pv, U, bR, pw, hN, hO, d0, px, hP, hQ, py, hR, hS int32
	var d1, pz, hT, hU, d2, bS, hV, d3, pA, pB, pC, pD, pE, hW, hX, d4 int32
	var pF, pG, pH, pI, pJ, pK, hY, V, bc, bT, pL, d5, pM, pN, pO, pP int32
	var pQ, pR, pS, pT, pU, pV, hZ, bd, bU, pW, d6, pX, pY, pZ, p0, p1 int32
	var p2, p3, p4, p5, p6, W, p7, p8, p9, qa, qb, d7, qc, qd, h0, bV int32
	var h1, qe, d8, ar, bW, qf, d9, qg, qh, qi, qj, qk, ql, qm, qn, qo int32
	var h2, qp, qq, qr, qs, qt, as, qu, qv, ea, h3, qw, eb, at, bX, qx int32
	var ec, qy, qz, qA, qB, qC, qD, qE, qF, qG, h4, qH, ed, qI, qJ, h5 int32
	var qK, qL, qM, ee, h6, qN, ef, au, bY, qO, eg, qP, qQ, qR, qS, qT int32
	var qU, qV, qW, qX, h7, qY, eh, qZ, q0, h8, q1, av, q2, q3, ei, h9 int32
	var q4, ej, aw, bZ, q5, ek, q6, q7, q8, q9, ra, rb, rc, rd, re, ia int32
	var rf, el, rg, rh, ib, ri, rj, rk, rl, rm, ax, rn, ro, em, ic, rp int32
	var en, ay, b0, rq, eo, rr, rs, rt, ru, rv, rw, rx, ry, rz, id, rA int32
	var ep, rB, rC, ie, eq, rD, rE int32
	var ig, ih, ii, rF, be, rG, ij, rH, az, er, ik, rI, aA, es, il, rJ int64
	var aB, et, rK, aC, eu, rL, im, in int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iW, lx, ly, lS, lT, lU, l9, mj, mo, mI, mJ, mK, mW, m6, nb, ny
	_, _, _, _, _, _, _, _ = nH, oa, oj, pe, pf, qt, q1, rm
	bf = 0
	io = m.G0
	c = io - 160
	m.G0 = c
	ev = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == 2 {
		goto az
	}
	ih = *(*int64)(unsafe.Add(a, uint32(ev+32)))
	if ih&-4294967296 != -523986010112 {
		ii = ih
		goto X
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l0 + 12
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ip
aB:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ew
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 27
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25516932
	X = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = X
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ir
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ew
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 25516892
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 80 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = X
	m.StepsLeft = b - 1
	is = Fn6964(m, l0, l1, c+96, c+68)
	a = m.M
	b = m.StepsLeft
	if is != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 25516892
	qL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	qM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qM
	ee = *(*int32)(unsafe.Add(a, uint32(c)+68))
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if h6 != 0 {
		goto aD
	}
	eh = ee
aE:
	if eh != 4 {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25516932
	qZ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	q0 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q0
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if h8 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, h8)
	a = m.M
	b = m.StepsLeft
m:
	eq = 0
Y:
	rD = *(*int32)(unsafe.Add(a, uint32(c)+124))
	rE = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(rD))) = rE
	m.G0 = c + 160
	m.StepsLeft = b
	return eq
X:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l0 + 12
	b1 = base.I32_wrap_i64(ii)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = b1
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = iq
	if b1 != 0 {
		eq = b1
		goto Y
	}
	goto aB
az:
	ig = *(*int64)(unsafe.Add(a, uint32(ev+40)))
	if ig&-4294967296 == -523986010112 {
		goto aA
	}
	ii = ig
	goto X
Z:
	ri = *(*int32)(unsafe.Add(a, uint32(c)+8))
	rj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rj
	rk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	rl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(rk))) = rl
	m.StepsLeft = b - 1
	rm = Fn11087(m, c+40, 25516952)
	a = m.M
	b = m.StepsLeft
	ax = c + 56
	*(*int32)(unsafe.Add(a, uint32(ax))) = 25516892
	rn = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ro = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(rn))) = ro
	em = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if ic != 0 {
		goto aH
	}
	ep = em
aI:
	if ep != 4 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25516932
	rB = *(*int32)(unsafe.Add(a, uint32(c)+84))
	rC = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rC
	ie = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if ie == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, ie)
	a = m.M
	b = m.StepsLeft
	goto m
aL:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto Z
aM:
	m.StepsLeft = b - 1
	q1 = Fn11087(m, c+40, 25516952)
	a = m.M
	b = m.StepsLeft
	av = c + 56
	*(*int32)(unsafe.Add(a, uint32(av))) = 25516892
	q2 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	q3 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q3
	ei = *(*int32)(unsafe.Add(a, uint32(av)+12))
	h9 = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if h9 != 0 {
		goto aN
	}
	el = ei
aO:
	if el != 4 {
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25516932
	rg = *(*int32)(unsafe.Add(a, uint32(c)+84))
	rh = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(rg))) = rh
	ib = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if ib == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, ib)
	a = m.M
	b = m.StepsLeft
	goto m
aC:
	m.StepsLeft = b - 1
	ex = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if ex == 0 {
		goto aR
	}
	bh = ex
aS:
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bh))) = 4
	b5 = bh
aT:
	iB = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25516952
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iB
	if b5 == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 24
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = iC
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = iD
	ey = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ey != 0 {
		goto aU
	}
aV:
	iS = m.G0
	d = iS - 96
	m.G0 = d
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eJ
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 4
	bi = c + 52
	iT = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	if bj == eJ {
		goto N
	}
	m.StepsLeft = b - 1
	iU = Fn6955(m, d+16, bj)
	a = m.M
	b = m.StepsLeft
	if iU == 0 {
		goto aW
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eL = 2
	bl = bk + eK<<(uint(eL)%32)
	eM = bl + bj<<(uint(eL)%32)
	eN = bl + 4
	if uint32(eN) < uint32(eM) {
		goto aX
	}
	eO = eN
aY:
	eP = (eO+(bl^-1))&-4 + 4
	if eP != 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bj + eK
	eQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	i = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	if uint32(i) < 2 {
		goto N
	}
	iV = m.G1
	B = iV + 172
	bm = *(*int32)(unsafe.Add(a, uint32(eQ)))
	b7 = bm
	b8 = bf
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = b8 + 1
	aD = b8 + 3
	iW = base.B2i32(uint32(aD) < uint32(i))
	if uint32(aD) < uint32(i) {
		goto a2
	}
	b9 = i
a3:
	if eR != b9 {
		goto a4
	}
a5:
	if uint32(aD) < uint32(i) {
		b7 = b7 + 12
		b8 = aD
		goto a1
	}
	if 4 <= uint32(i) {
		goto a6
	}
	gc = bm
a7:
	if gc != bk {
		goto N
	}
	gd = i << 2
	c9 = bk
	by = bm
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(by)))
	if ag == 0 {
		goto n
	}
	bz = ag & -1048576
	kG = *(*int32)(unsafe.Add(a, uint32(bz)))
	if kG != 0 {
		goto n
	}
	da = *(*int32)(unsafe.Add(a, uint32(bz)+32))
	kH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(da)+8))))
	if kH == 0 {
		goto n
	}
	kI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bz+int32(uint32(ag)>>6)&16380-192)))))
	if int32(uint32(kI)>>(uint(int32(uint32(ag)>>3))%32))&1 != 0 {
		goto n
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(da)+16)))
	if kJ == 1 {
		goto a9
	}
ba:
	kN = *(*int32)(unsafe.Add(a, uint32(da)+4))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(ag&-4096)+4)))
	kP = *(*int32)(unsafe.Add(a, uint32(kO<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, kN, ag, kP)
	a = m.M
	b = m.StepsLeft
n:
	db = 4
	kQ = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(by))) = kQ
	ge = gd - db
	if ge != 0 {
		gd = ge
		c9 = c9 + db
		by = by + db
		goto a8
	}
N:
	dc = 0
	kR = m.G0
	e = kR - 80
	m.G0 = e
	kS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25375664
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = kS
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dc
	m.StepsLeft = b - 1
	gf = Fn1061(m, 40)
	a = m.M
	b = m.StepsLeft
	if gf == dc {
		goto bb
	}
	P = gf
bc:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = be
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = be
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = be
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(P))) = be
	df = P
bd:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = df
	if ah != 0 {
		goto be
	}
	gu = df
bf:
	gv = 0
	if gu != 0 {
		goto bg
	}
	bN = gv
bh:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25375664
	oG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	oH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oH
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	if ao != 0 {
		goto bi
	}
bj:
	m.G0 = e + 80
	dX = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bN
	pk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hD = d + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = hD
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = pk
	if bN == 0 {
		d7 = bf
		goto aa
	}
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = hE
	hF = 24
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l0 + hF
	pl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 60
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = pl
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = -523986010112
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 40
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = pm
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = hE
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 28
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dX
	hG = *(*int32)(unsafe.Add(a, uint32(bN+hF)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = hD
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	if hH != 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = d + 4
	p7 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	p8 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p8
	p9 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	qa = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qa
bl:
	qb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d7 = qb
aa:
	qc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qd
	h0 = d7
bm:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h1 != 0 {
		goto bn
	}
bo:
	if bV != 4 {
		goto bp
	}
bq:
	m.G0 = d + 96
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = h0
	qp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(qp))) = qq
	qr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	qs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qs
	m.StepsLeft = b - 1
	qt = Fn11087(m, c+40, 25516952)
	a = m.M
	b = m.StepsLeft
	as = c + 56
	*(*int32)(unsafe.Add(a, uint32(as))) = 25516892
	qu = *(*int32)(unsafe.Add(a, uint32(as)+4))
	qv = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qv
	ea = *(*int32)(unsafe.Add(a, uint32(as)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if h3 != 0 {
		goto br
	}
	ed = ea
bs:
	if ed != 4 {
		goto bt
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25516932
	qI = *(*int32)(unsafe.Add(a, uint32(c)+84))
	qJ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qJ
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if h5 != 0 {
		goto bv
	}
bw:
	qK = *(*int32)(unsafe.Add(a, uint32(c)+132))
	eq = qK
	goto Y
aR:
	b2 = 0
	it = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b3 = 12
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu+172)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+112))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+968))
	if ix != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn3511(m, it+832)
	a = m.M
	b = m.StepsLeft
	switch b2 {
	case 0:
		goto bx
	case 1:
		goto by
	case 2:
		goto bz
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	if b4 == 0 {
		b5 = b2
		goto aT
	}
	bh = b4
	goto aS
ab:
	goto bA
O:
	b4 = 0
	goto ab
P:
	if bg != 0 {
		b4 = bg
		goto ab
	}
	if l0 == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto O
bx:
	m.StepsLeft = b - 1
	iA = Fn1061(m, b3)
	a = m.M
	b = m.StepsLeft
	bg = iA
	goto P
bz:
	m.StepsLeft = b - 1
	iz = Fn1064(m, b2, b3)
	a = m.M
	b = m.StepsLeft
	bg = iz
	goto P
by:
	m.StepsLeft = b - 1
	iy = Fn1063(m, b3, 1)
	a = m.M
	b = m.StepsLeft
	bg = iy
	goto P
aU:
	ez = 2
	iE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	b6 = iE
	eA = ey << (uint(ez) % 32)
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eB
	if base.B2i32(l2 != ez) == 0 {
		goto bC
	}
bD:
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 140
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = eC
	eD = 25516912
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = eD
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = iI
	m.StepsLeft = b - 1
	iJ = Fn6965(m, l0, l1, c+36, c+148, c+16, eC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = eD
	iK = *(*int32)(unsafe.Add(a, uint32(c)+140))
	iL = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iL
	eE = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if eE != 8 {
		goto bE
	}
bF:
	if iJ == 0 {
		goto Z
	}
	rF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	if rF<<32 != -498216206336 {
		goto ac
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if eF == iM {
		goto bG
	}
	eG = eF
bH:
	iP = *(*int32)(unsafe.Add(a, uint32(L)))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(iP+eG<<2))) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = iR + 1
ac:
	eH = 4
	eI = eA - eH
	if eI != 0 {
		b6 = b6 + eH
		eA = eI
		goto bB
	}
	goto aV
bC:
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[34])))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+1772))
	if eB == iH {
		goto ac
	}
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn1062(m, eE)
	a = m.M
	b = m.StepsLeft
	goto bF
bG:
	m.StepsLeft = b - 1
	iN = Fn6955(m, L, 1)
	a = m.M
	b = m.StepsLeft
	if iN == 0 {
		goto aL
	}
	iO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	eG = iO
	goto bH
aW:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	h0 = bf
	goto bm
aX:
	eO = eM
	goto aY
aZ:
	base.MemoryFill(m, bl, int32(0), eP)
	goto a0
a2:
	b9 = aD
	goto a3
a4:
	eS = eR
	ca = -1
	cb = b7
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = cb
	eT = ca
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	cc = aE + 4
	n = *(*int32)(unsafe.Add(a, uint32(cc)))
	if f == n {
		goto ad
	}
	iX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(n)))
	if eU&64 != 0 {
		goto bK
	}
	aF = iX
bL:
	iY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(f)))
	if eV&64 != 0 {
		goto bM
	}
	aG = iY
bN:
	cd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(cd) < uint32(ce) {
		goto bO
	}
	q = ce
bP:
	eW = 1024
	eX = eU & eW
	if eV&eW != 0 {
		goto bQ
	}
	if eX != 0 {
		goto bR
	}
	if q == 0 {
		goto a
	}
	e9 = q
	cm = aF
	cn = aG
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(cn))))
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	fa = i5 - i6
	if fa != 0 {
		aH = fa
		goto H
	}
	fb = 2
	fc = e9 - 1
	if fc != 0 {
		e9 = fc
		cm = cm + fb
		cn = cn + fb
		goto bS
	}
a:
	aH = ce - cd
H:
	if aH <= 0 {
		goto ad
	}
	if f == 0 {
		j = n
		goto o
	}
	bn = f & -1048576
	i7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if i7 != 0 {
		j = n
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(bn)+32))
	i8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(co)+8))))
	if i8 == 0 {
		j = n
		goto o
	}
	i9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bn+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(i9)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		j = n
		goto o
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(co)+16)))
	if ja == 1 {
		goto bT
	}
bU:
	je = *(*int32)(unsafe.Add(a, uint32(co)+4))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, je, f, jg)
	a = m.M
	b = m.StepsLeft
	jh = *(*int32)(unsafe.Add(a, uint32(cc)))
	j = jh
o:
	*(*int32)(unsafe.Add(a, uint32(aE))) = j
	if j == 0 {
		goto p
	}
	bo = j & -1048576
	ji = *(*int32)(unsafe.Add(a, uint32(bo)))
	if ji != 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(bo)+32))
	jj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cp)+8))))
	if jj == 0 {
		goto p
	}
	jk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bo+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(jk)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto p
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+16)))
	if jl == 1 {
		goto bV
	}
bW:
	jp = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, jp, j, jr)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(cc))) = f
	if f == 0 {
		goto q
	}
	bp = f & -1048576
	js = *(*int32)(unsafe.Add(a, uint32(bp)))
	if js != 0 {
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bp)+32))
	jt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cq)+8))))
	if jt == 0 {
		goto q
	}
	ju = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bp+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(ju)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto q
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+16)))
	if jv == 1 {
		goto bX
	}
bY:
	jz = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, jz, f, jB)
	a = m.M
	b = m.StepsLeft
q:
	fd = eT + 1
	if fd != 0 {
		aE = aE - 4
		eT = fd
		goto bJ
	}
ad:
	fe = 1
	ff = eS + fe
	if ff != b9 {
		eS = ff
		ca = ca - fe
		cb = cb + 4
		goto bI
	}
	goto a5
bK:
	aF = n + 8
	goto bL
bM:
	aG = f + 8
	goto bN
bO:
	q = cd
	goto bP
bQ:
	if eX != 0 {
		goto bZ
	}
	if q == 0 {
		goto a
	}
	e1 = q
	ci = aF
	cj = aG
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	e2 = i1 - i2
	if e2 != 0 {
		aH = e2
		goto H
	}
	e3 = 1
	e4 = e1 - e3
	if e4 != 0 {
		e1 = e4
		ci = ci + 2
		cj = cj + e3
		goto b0
	}
	goto a
bZ:
	if q == 0 {
		goto a
	}
	eY = q
	cf = aF
	cg = aG
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	eZ = iZ - i0
	if eZ != 0 {
		aH = eZ
		goto H
	}
	ch = 1
	e0 = eY - ch
	if e0 != 0 {
		eY = e0
		cf = cf + ch
		cg = cg + ch
		goto b1
	}
	goto a
bR:
	if q == 0 {
		goto a
	}
	e5 = q
	ck = aF
	cl = aG
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(cl))))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	e6 = i3 - i4
	if e6 != 0 {
		aH = e6
		goto H
	}
	e7 = 1
	e8 = e5 - e7
	if e8 != 0 {
		e5 = e8
		ck = ck + e7
		cl = cl + 2
		goto b2
	}
	goto a
bT:
	jb = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+68))
	jd = *(*int32)(unsafe.Add(a, uint32(B)))
	if jc != jd {
		j = n
		goto o
	}
	goto bU
bV:
	jm = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+68))
	jo = *(*int32)(unsafe.Add(a, uint32(B)))
	if jn != jo {
		goto p
	}
	goto bW
bX:
	jw = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+68))
	jy = *(*int32)(unsafe.Add(a, uint32(B)))
	if jx != jy {
		goto q
	}
	goto bY
a6:
	cr = bk
	cs = bm
	ct = 3
	aI = cr
	bq = cs
	r = ct
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = r << 1
	aJ = 0
	cv = i << 2
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = r + aJ
	if uint32(i) <= uint32(fg) {
		goto b5
	}
	fk = i - fg
	if uint32(r) < uint32(fk) {
		goto b6
	}
	cz = fk
b7:
	fl = 2
	fm = aJ << (uint(fl) % 32)
	fn = aI + fm
	cA = fm + bq
	cB = cA + r<<(uint(fl)%32)
	aK = *(*int32)(unsafe.Add(a, uint32(cB-4)))
	Z = *(*int32)(unsafe.Add(a, uint32(cB)))
	if aK == Z {
		goto ae
	}
	jN = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if fo&64 != 0 {
		goto b8
	}
	aL = jN
b9:
	jO = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if fp&64 != 0 {
		goto ca
	}
	aM = jO
cb:
	cC = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if uint32(cC) < uint32(cD) {
		goto cc
	}
	s = cD
cd:
	fq = 1024
	fr = fo & fq
	if fp&fq != 0 {
		goto ce
	}
	if fr != 0 {
		goto cf
	}
	if s == 0 {
		goto b
	}
	fD = s
	cL = aL
	cM = aM
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(cM))))
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(cL))))
	fE = jV - jW
	if fE != 0 {
		aN = fE
		goto I
	}
	fF = 2
	fG = fD - 1
	if fG != 0 {
		fD = fG
		cL = cL + fF
		cM = cM + fF
		goto cg
	}
b:
	aN = cD - cC
I:
	if aN <= 0 {
		goto ae
	}
	C = fn
	aO = cB
	aa = cA
	cN = r
	k = Z
	cO = cz
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(aa)))
	if k == l {
		goto ch
	}
	bt = C + 4
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	jX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(k)))
	if fL&64 != 0 {
		goto ci
	}
	aP = jX
cj:
	jY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(l)))
	if fM&64 != 0 {
		goto ck
	}
	aQ = jY
cl:
	cP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(cP) < uint32(cQ) {
		goto cm
	}
	t = cQ
cn:
	fN = 1024
	fO = fL & fN
	if fM&fN != 0 {
		goto co
	}
	if fO != 0 {
		goto cp
	}
	if t == 0 {
		goto c
	}
	f0 = t
	cY = aP
	cZ = aQ
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ))))
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(cY))))
	f1 = j5 - j6
	if f1 != 0 {
		aR = f1
		goto J
	}
	f2 = 2
	f3 = f0 - 1
	if f3 != 0 {
		f0 = f3
		cY = cY + f2
		cZ = cZ + f2
		goto cq
	}
c:
	aR = cQ - cP
J:
	if 0 < aR {
		goto cr
	}
	f4 = aa + 4
	if D == 0 {
		E = bt
		N = f4
		O = l
		goto e
	}
	ab = bt
	ac = f4
	ad = D
cs:
	bu = ad & -1048576
	j7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if j7 != 0 {
		E = ab
		N = ac
		O = l
		goto e
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bu)+32))
	j8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c0)+8))))
	if j8 == 0 {
		E = ab
		N = ac
		O = l
		goto e
	}
	j9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bu+int32(uint32(ad)>>6)&16380-192)))))
	if int32(uint32(j9)>>(uint(int32(uint32(ad)>>3))%32))&1 != 0 {
		E = ab
		N = ac
		O = l
		goto e
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+16)))
	if ka == 1 {
		goto ct
	}
cu:
	ke = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(ad&-4096)+4)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, ke, ad, kg)
	a = m.M
	b = m.StepsLeft
	kh = *(*int32)(unsafe.Add(a, uint32(aa)))
	E = ab
	N = ac
	O = kh
e:
	*(*int32)(unsafe.Add(a, uint32(C))) = O
	f5 = cN - 1
	if f5 == 0 {
		goto cv
	}
	ki = *(*int32)(unsafe.Add(a, uint32(aO)))
	C = E
	aa = N
	cN = f5
	k = ki
	goto af
cw:
	gc = aI
	goto a7
cx:
	if uint32(cu) < uint32(i) {
		cr = bq
		cs = aI
		ct = cu
		aI = cr
		bq = cs
		r = ct
		goto b3
	}
	goto cw
ag:
	goto cx
b5:
	fh = aJ << 2
	cw = bq + fh
	br = fh + aI
	fi = cv
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(br)))
	if Y == 0 {
		goto r
	}
	bs = Y & -1048576
	jC = *(*int32)(unsafe.Add(a, uint32(bs)))
	if jC != 0 {
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bs)+32))
	jD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cx)+8))))
	if jD == 0 {
		goto r
	}
	jE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bs+int32(uint32(Y)>>6)&16380-192)))))
	if int32(uint32(jE)>>(uint(int32(uint32(Y)>>3))%32))&1 != 0 {
		goto r
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+16)))
	if jF == 1 {
		goto cz
	}
cA:
	jJ = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(Y&-4096)+4)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, jJ, Y, jL)
	a = m.M
	b = m.StepsLeft
r:
	cy = 4
	jM = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(br))) = jM
	fj = fi - cy
	if fj != 0 {
		cw = cw + cy
		br = br + cy
		fi = fj
		goto cy
	}
	goto ag
cz:
	jG = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+68))
	jI = *(*int32)(unsafe.Add(a, uint32(B)))
	if jH != jI {
		goto r
	}
	goto cA
b6:
	cz = r
	goto b7
Q:
	f8 = 2
	bw = c2
	c6 = c3
	f9 = c4<<(uint(f8)%32) + c5<<(uint(f8)%32)
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(bw)))
	if af == 0 {
		goto s
	}
	bx = af & -1048576
	kv = *(*int32)(unsafe.Add(a, uint32(bx)))
	if kv != 0 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bx)+32))
	kw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c7)+8))))
	if kw == 0 {
		goto s
	}
	kx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bx+int32(uint32(af)>>6)&16380-192)))))
	if int32(uint32(kx)>>(uint(int32(uint32(af)>>3))%32))&1 != 0 {
		goto s
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+16)))
	if ky == 1 {
		goto cC
	}
cD:
	kC = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(af&-4096)+4)))
	kE = *(*int32)(unsafe.Add(a, uint32(kD<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, kC, af, kE)
	a = m.M
	b = m.StepsLeft
s:
	c8 = 4
	kF = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = kF
	ga = f9 - c8
	if ga != 0 {
		bw = bw + c8
		c6 = c6 + c8
		f9 = ga
		goto cB
	}
	gb = aJ + cu
	if uint32(gb) < uint32(i) {
		aJ = gb
		cv = cv - r<<3
		goto b4
	}
	goto ag
ae:
	c2 = fn
	c3 = cA
	c4 = r
	c5 = cz
	goto Q
b8:
	aL = Z + 8
	goto b9
ca:
	aM = aK + 8
	goto cb
cc:
	s = cC
	goto cd
ce:
	if fr != 0 {
		goto cE
	}
	if s == 0 {
		goto b
	}
	fv = s
	cH = aL
	cI = aM
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(cH))))
	fw = jR - jS
	if fw != 0 {
		aN = fw
		goto I
	}
	fx = 1
	fy = fv - fx
	if fy != 0 {
		fv = fy
		cH = cH + 2
		cI = cI + fx
		goto cF
	}
	goto b
cE:
	if s == 0 {
		goto b
	}
	fs = s
	cE = aL
	cF = aM
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	ft = jP - jQ
	if ft != 0 {
		aN = ft
		goto I
	}
	cG = 1
	fu = fs - cG
	if fu != 0 {
		fs = fu
		cE = cE + cG
		cF = cF + cG
		goto cG
	}
	goto b
cf:
	if s == 0 {
		goto b
	}
	fz = s
	cJ = aL
	cK = aM
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(cK))))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	fA = jT - jU
	if fA != 0 {
		aN = fA
		goto I
	}
	fB = 1
	fC = fz - fB
	if fC != 0 {
		fz = fC
		cJ = cJ + fB
		cK = cK + 2
		goto cH
	}
	goto b
cI:
	c2 = bt
	c3 = aa
	c4 = cN
	c5 = 0
	goto Q
cv:
	c2 = E
	c3 = aO
	c4 = 0
	c5 = cO
	goto Q
cr:
	if D == 0 {
		ae = k
		goto t
	}
	bv = D & -1048576
	kj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if kj != 0 {
		ae = k
		goto t
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bv)+32))
	kk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c1)+8))))
	if kk == 0 {
		ae = k
		goto t
	}
	kl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bv+int32(uint32(D)>>6)&16380-192)))))
	if int32(uint32(kl)>>(uint(int32(uint32(D)>>3))%32))&1 != 0 {
		ae = k
		goto t
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+16)))
	if km == 1 {
		goto cJ
	}
cK:
	kq = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(D&-4096)+4)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, kq, D, ks)
	a = m.M
	b = m.StepsLeft
	kt = *(*int32)(unsafe.Add(a, uint32(aO)))
	ae = kt
t:
	*(*int32)(unsafe.Add(a, uint32(C))) = ae
	f6 = cO - 1
	if f6 == 0 {
		goto cI
	}
	f7 = aO + 4
	ku = *(*int32)(unsafe.Add(a, uint32(f7)))
	C = bt
	aO = f7
	k = ku
	cO = f6
	goto af
ch:
	fH = 4
	fI = aa + fH
	fJ = C + fH
	fK = *(*int32)(unsafe.Add(a, uint32(C)))
	if fK != 0 {
		ab = fJ
		ac = fI
		ad = fK
		goto cs
	}
	E = fJ
	N = fI
	O = l
	goto e
ci:
	aP = k + 8
	goto cj
ck:
	aQ = l + 8
	goto cl
cm:
	t = cP
	goto cn
co:
	if fO != 0 {
		goto cL
	}
	if t == 0 {
		goto c
	}
	fS = t
	cU = aP
	cV = aQ
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(cU))))
	fT = j1 - j2
	if fT != 0 {
		aR = fT
		goto J
	}
	fU = 1
	fV = fS - fU
	if fV != 0 {
		fS = fV
		cU = cU + 2
		cV = cV + fU
		goto cM
	}
	goto c
cL:
	if t == 0 {
		goto c
	}
	fP = t
	cR = aP
	cS = aQ
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	fQ = jZ - j0
	if fQ != 0 {
		aR = fQ
		goto J
	}
	cT = 1
	fR = fP - cT
	if fR != 0 {
		fP = fR
		cR = cR + cT
		cS = cS + cT
		goto cN
	}
	goto c
cp:
	if t == 0 {
		goto c
	}
	fW = t
	cW = aP
	cX = aQ
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = int32(*(*uint16)(unsafe.Add(a, uint32(cX))))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	fX = j3 - j4
	if fX != 0 {
		aR = fX
		goto J
	}
	fY = 1
	fZ = fW - fY
	if fZ != 0 {
		fW = fZ
		cW = cW + fY
		cX = cX + 2
		goto cO
	}
	goto c
ct:
	kb = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+68))
	kd = *(*int32)(unsafe.Add(a, uint32(B)))
	if kc != kd {
		E = ab
		N = ac
		O = l
		goto e
	}
	goto cu
cJ:
	kn = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+68))
	kp = *(*int32)(unsafe.Add(a, uint32(B)))
	if ko != kp {
		ae = k
		goto t
	}
	goto cK
cC:
	kz = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+68))
	kB = *(*int32)(unsafe.Add(a, uint32(B)))
	if kA != kB {
		goto s
	}
	goto cD
a9:
	kK = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+68))
	kM = *(*int32)(unsafe.Add(a, uint32(B)))
	if kL != kM {
		goto n
	}
	goto ba
bb:
	kT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gg = 0
	dd = 40
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU+172)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+112))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+968))
	if kX != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn3511(m, kT+832)
	a = m.M
	b = m.StepsLeft
	switch gg {
	case 0:
		goto cP
	case 1:
		goto cQ
	case 2:
		goto cR
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	if de == 0 {
		df = dc
		goto bd
	}
	P = de
	goto bc
ah:
	goto cS
R:
	de = 0
	goto ah
S:
	if bA != 0 {
		de = bA
		goto ah
	}
	if l0 == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto R
cP:
	m.StepsLeft = b - 1
	k0 = Fn1061(m, dd)
	a = m.M
	b = m.StepsLeft
	bA = k0
	goto S
cR:
	m.StepsLeft = b - 1
	kZ = Fn1064(m, gg, dd)
	a = m.M
	b = m.StepsLeft
	bA = kZ
	goto S
cQ:
	m.StepsLeft = b - 1
	kY = Fn1063(m, dd, 1)
	a = m.M
	b = m.StepsLeft
	bA = kY
	goto S
be:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+32)))
	if k1 == 0 {
		goto ai
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if bB == 0 {
		goto ai
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	gh = 32 - k2
	gi = int32(1) << (uint(gh) % 32)
	dg = bB
	aS = bB + gi<<2
	gj = gi
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 2 <= uint32(k3) {
		goto cU
	}
cV:
	gr = gj - 1
	if gr != 0 {
		dg = dg + 4
		aS = aS + 12
		gj = gr
		goto cT
	}
	gs = int32(16) << (uint(gh) % 32)
	gt = *(*int32)(unsafe.Add(a, uint32(ah)))
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu+160)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+16))
	if lw == 5 {
		goto cW
	}
cX:
	ly = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(gt)+48)), base.Ui32(gs)))
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
ai:
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	lz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	gu = lz
	goto bf
cU:
	k4 = m.G0
	bC = k4 - 16
	m.G0 = bC
	F = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if F == 0 {
		goto f
	}
	dh = aS + 4
	bD = F & -1048576
	gk = *(*int32)(unsafe.Add(a, uint32(bD)))
	if gk == 0 {
		goto cY
	}
	aT = gk
cZ:
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = dh
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+273)))
	if lf != 1 {
		goto f
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aT)+156))
	if dh == lg {
		goto c0
	}
	m.StepsLeft = b - 1
	Fn1413(m, aT+128, bC+12)
	a = m.M
	b = m.StepsLeft
f:
	ai = *(*int32)(unsafe.Add(a, uint32(aS)))
	switch ai & 7 {
	case 0, 4:
		goto c1
	default:
	}
K:
	m.G0 = bC + 16
	goto cV
cY:
	di = *(*int32)(unsafe.Add(a, uint32(bD)+32))
	k5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(di)+8))))
	if k5 == 0 {
		goto f
	}
	k6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bD+int32(uint32(F)>>6)&16380-192)))))
	if int32(uint32(k6)>>(uint(int32(uint32(F)>>3))%32))&1 != 0 {
		dj = F
		goto aj
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(di)+16)))
	if k7 == 1 {
		goto c2
	}
c3:
	lc = *(*int32)(unsafe.Add(a, uint32(di)+4))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(F&-4096)+4)))
	le = *(*int32)(unsafe.Add(a, uint32(ld<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, lc, F, le)
	a = m.M
	b = m.StepsLeft
	gl = *(*int32)(unsafe.Add(a, uint32(dh)))
	if gl == 0 {
		goto f
	}
	dj = gl
aj:
	gm = *(*int32)(unsafe.Add(a, uint32(dj&-1048576)))
	if gm == 0 {
		goto f
	}
	aT = gm
	goto cZ
c2:
	k8 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+68))
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la+172)))
	if k9 != lb {
		dj = F
		goto aj
	}
	goto c3
c0:
	*(*int32)(unsafe.Add(a, uint32(aT)+156)) = 0
	goto f
c1:
	gn = ai & -8
	aU = ai & -1048576
	lh = *(*int32)(unsafe.Add(a, uint32(aU)))
	if lh == 0 {
		goto c4
	}
	li = *(*int32)(unsafe.Add(a, uint32(gn-8)))
	gp = li & -4
c5:
	lj = *(*int32)(unsafe.Add(a, uint32(gp)))
	lk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(lj)+8))))
	if lk == 0 {
		goto K
	}
	ll = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU+int32(uint32(ai)>>6)&16380-192)))))
	if int32(uint32(ll)>>(uint(int32(uint32(ai)>>3))%32))&1 != 0 {
		goto K
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aU)+32))
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+16)))
	if lm == 1 {
		goto c6
	}
c7:
	lr = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(ai&-4096)+4)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, lr, gn, lt)
	a = m.M
	b = m.StepsLeft
	goto K
c4:
	gp = aU + 32
	goto c5
c6:
	ln = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+68))
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp+172)))
	if lo != lq {
		goto K
	}
	goto c7
cW:
	lx = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(gt)+56)), base.Ui32(gs)))
	goto cX
c8:
	pi = m.G0
	K = pi - 1056
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 8579281
	dW = K + 32
	m.StepsLeft = b - 1
	Fn3720(m, dW, 8452071, K+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(K))) = dW
	pj = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	Fn973(m, pj, 8631474, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = dW
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	pg = m.G0
	J = pg - 1056
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 8579281
	dV = J + 32
	m.StepsLeft = b - 1
	Fn3720(m, dV, 8452071, J+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(J))) = dV
	ph = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	Fn973(m, ph, 8631474, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = dV
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = l0 + 52
	rG = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e - -64
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = lA
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = rG | -498216206336
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = 25372928
	lB = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(lB)
	m.StepsLeft = b - 1
	dk = Fn5055(m, l0, 25372916, e+72, 0, e+56)
	a = m.M
	b = m.StepsLeft
	aV = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = dk
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 44
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gw
	if dk != 0 {
		goto da
	}
	ho = gw
	hp = aV
	hq = gv
db:
	*(*int32)(unsafe.Add(a, uint32(hp))) = ho
	oE = *(*int32)(unsafe.Add(a, uint32(e)+64))
	oF = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oF
	bN = hq
	goto bh
da:
	ij = int64(*(*uint32)(unsafe.Add(a, uint32(bi))))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ij
	Q = dk + 24
	rH = *(*int64)(unsafe.Add(a, uint32(Q)))
	if 18446743571198377984 <= uint64(rH) {
		goto dc
	}
	*(*int64)(unsafe.Add(a, uint32(Q))) = ij
dd:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+52))
	gx = aY & -1048576
	lR = *(*int32)(unsafe.Add(a, uint32(gx)))
	if lR != 0 {
		ak = aY
		goto L
	}
	u = *(*int32)(unsafe.Add(a, uint32(gx)+32))
	lS = 48
	lT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+48))))
	lU = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(u)+48)), base.Ui32(int32(12))))
	lV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+48))))
	gy = *(*int32)(unsafe.Add(a, uint32(u)+60))
	if uint32(lV) < uint32(gy) {
		ak = aY
		goto L
	}
	gz = *(*int32)(unsafe.Add(a, uint32(u)))
	lW = *(*int32)(unsafe.Add(a, uint32(gz)+968))
	if lW != 0 {
		ak = aY
		goto L
	}
	gA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+48))))
	gB = *(*int32)(unsafe.Add(a, uint32(u)+68))
	if gB == -1 {
		goto de
	}
	dn = gB
df:
	if uint32(gA) < uint32(dn) {
		ak = aY
		goto L
	}
	v = gz + 832
	lX = 5
	lY = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(lY+172)))
	lZ = *(*int32)(unsafe.Add(a, uint32(do)+112))
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)+968))
	if l3 != 0 {
		goto T
	}
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	gC = 0
	*(*uint16)(unsafe.Add(a, uint32(v)+2349)) = uint16(gC)
	gD = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+2348)) = uint8(gD)
	*(*uint8)(unsafe.Add(a, uint32(v)+2351)) = uint8(gC)
	*(*int64)(unsafe.Add(a, uint32(v)+2340)) = base.I64_extend_i32_u(gA) | base.I64_extend_i32_u(dn)<<32
	if l4 == gD {
		goto dg
	}
	ml = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+2316)) = uint8(ml)
	mm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+3196))))
	if mm != 99 {
		goto T
	}
dh:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v)+3196)), uint32(lX))
	mn = *(*int32)(unsafe.Add(a, uint32(v)))
	dt = *(*int32)(unsafe.Add(a, uint32(mn)+68))
	mo = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dt)+1260)), base.Ui32(int32(2))))
	mp = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dt)+1276)), uint32(mp))
	m.StepsLeft = b - 1
	Fn7353(m, dt)
	a = m.M
	b = m.StepsLeft
T:
	mq = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ak = mq
L:
	ik = int64(*(*uint32)(unsafe.Add(a, uint32(e)+20)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ik
	R = ak + 32
	rI = *(*int64)(unsafe.Add(a, uint32(R)))
	if 18446743571198377984 <= uint64(rI) {
		goto di
	}
	*(*int64)(unsafe.Add(a, uint32(R))) = ik
	gO = ak
dj:
	gP = gO & -1048576
	mH = *(*int32)(unsafe.Add(a, uint32(gP)))
	if mH != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(gP)+32))
	mI = 48
	mJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+48))))
	mK = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(w)+48)), base.Ui32(int32(40))))
	mL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+48))))
	gQ = *(*int32)(unsafe.Add(a, uint32(w)+60))
	if uint32(mL) < uint32(gQ) {
		goto d
	}
	gR = *(*int32)(unsafe.Add(a, uint32(w)))
	mM = *(*int32)(unsafe.Add(a, uint32(gR)+968))
	if mM != 0 {
		goto d
	}
	gS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+48))))
	gT = *(*int32)(unsafe.Add(a, uint32(w)+68))
	if gT == -1 {
		goto dk
	}
	dw = gT
dl:
	if uint32(gS) < uint32(dw) {
		goto d
	}
	x = gR + 832
	mN = 5
	mO = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(mO+172)))
	mP = *(*int32)(unsafe.Add(a, uint32(dx)+112))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+968))
	if mQ != 0 {
		goto d
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	gU = 0
	*(*uint16)(unsafe.Add(a, uint32(x)+2349)) = uint16(gU)
	gV = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+2348)) = uint8(gV)
	*(*uint8)(unsafe.Add(a, uint32(x)+2351)) = uint8(gU)
	*(*int64)(unsafe.Add(a, uint32(x)+2340)) = base.I64_extend_i32_u(gS) | base.I64_extend_i32_u(dw)<<32
	if mR == gV {
		goto dm
	}
	m8 = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+2316)) = uint8(m8)
	m9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+3196))))
	if m9 != 99 {
		goto d
	}
dn:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(x)+3196)), uint32(mN))
	na = *(*int32)(unsafe.Add(a, uint32(x)))
	dC = *(*int32)(unsafe.Add(a, uint32(na)+68))
	nb = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dC)+1260)), base.Ui32(int32(2))))
	nc = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dC)+1276)), uint32(nc))
	m.StepsLeft = b - 1
	Fn7353(m, dC)
	a = m.M
	b = m.StepsLeft
d:
	if l2 == 2 {
		goto do
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	hf = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int64)(unsafe.Add(a, uint32(bL+32))) = base.I64_extend_i32_u(hf) | -498216206336
	h = *(*int32)(unsafe.Add(a, uint32(hf&-1048576)))
	if h == 0 {
		goto u
	}
	hg = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if hg != bL {
		goto U
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if 3 <= uint32(a5) {
		goto dp
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	hh = n2 + a5
	if uint32(hh) < 2 {
		goto U
	}
	dL = hh
dq:
	hi = 2
	if uint32(hi) <= uint32(a5) {
		goto dr
	}
	dM = a5
ds:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = dM
	hj = 3
	if uint32(dL) <= uint32(hj) {
		goto dt
	}
	hk = dL
du:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = hk - dM
u:
	ol = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = -515396075520
	T = ol + 40
	rK = *(*int64)(unsafe.Add(a, uint32(T)))
	if 18446743571198377984 <= uint64(rK) {
		goto dv
	}
	*(*int64)(unsafe.Add(a, uint32(T))) = -515396075520
ak:
	oB = *(*int32)(unsafe.Add(a, uint32(e)+44))
	oC = *(*int32)(unsafe.Add(a, uint32(e)+52))
	oD = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ho = oD
	hp = oB
	hq = oC
	goto db
dc:
	lC = m.G0
	aj = lC - 16
	m.G0 = aj
	az = *(*int64)(unsafe.Add(a, uint32(Q)))
	if uint64(az) < 18446743571198377984 {
		goto v
	}
	aW = base.I32_wrap_i64(az)
	bE = aW & -1048576
	lD = *(*int32)(unsafe.Add(a, uint32(bE)))
	if lD != 0 {
		goto v
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bE)+32))
	lE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dl)+8))))
	if lE == 0 {
		goto v
	}
	lF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bE+int32(uint32(aW)>>6)&16380-192)))))
	if int32(uint32(lF)>>(uint(int32(uint32(aW)>>3))%32))&1 != 0 {
		goto v
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+16)))
	if lG == 1 {
		goto dw
	}
dx:
	lL = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(aW&-4096)+4)))
	lN = *(*int32)(unsafe.Add(a, uint32(lM<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, lL, aW, lN)
	a = m.M
	b = m.StepsLeft
v:
	er = *(*int64)(unsafe.Add(a, uint32(e+32)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = er
	if uint64(er) < 18446743571198377984 {
		goto al
	}
	dm = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(er)&-1048576)))
	if dm == 0 {
		goto al
	}
	if 18446743571198377984 <= uint64(az) {
		goto dy
	}
dz:
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = Q
	m.StepsLeft = b - 1
	Fn1422(m, dm, dm, aj+8, 19)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = aj + 16
	goto dd
dw:
	lH = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+68))
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ+172)))
	if lI != lK {
		goto v
	}
	goto dx
al:
	if uint64(az) < 18446743571198377984 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(az)&-1048576)))
	if aX == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = Q
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+273)))
	if lP != 1 {
		goto g
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	if Q == lQ {
		goto dA
	}
	m.StepsLeft = b - 1
	Fn1413(m, aX, aj+12)
	a = m.M
	b = m.StepsLeft
	goto g
dy:
	lO = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(az)&-1048576)))
	if lO != 0 {
		goto g
	}
	goto dz
dA:
	*(*int32)(unsafe.Add(a, uint32(aX)+28)) = 0
	goto g
de:
	dn = gy
	goto df
dg:
	l5 = *(*int32)(unsafe.Add(a, uint32(v)))
	dp = *(*int32)(unsafe.Add(a, uint32(l5)+68))
	if dp != do {
		goto am
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(do)+112))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+968))
	if l7&-2 == 2 {
		goto am
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(dp)+112))
	gE = 1
	*(*uint8)(unsafe.Add(a, uint32(l8)+3668)) = uint8(gE)
	bF = *(*int32)(unsafe.Add(a, uint32(dp)+112))
	l9 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bF)+4020)), base.Ui32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(bF)+944))
	if gF == 0 {
		goto an
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bF)+940))
	gG = gF << 2
	dr = gG - 4
	gH = 28
	if dr&gH != gH {
		goto dB
	}
	gM = dq
dC:
	if uint32(dr) < 28 {
		goto an
	}
	o = gM
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mb = *(*int32)(unsafe.Add(a, uint32(o)))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(mb)+2316)) = uint8(G)
	mc = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*uint8)(unsafe.Add(a, uint32(mc)+2316)) = uint8(G)
	md = *(*int32)(unsafe.Add(a, uint32(o+8)))
	*(*uint8)(unsafe.Add(a, uint32(md)+2316)) = uint8(G)
	me = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*uint8)(unsafe.Add(a, uint32(me)+2316)) = uint8(G)
	mf = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*uint8)(unsafe.Add(a, uint32(mf)+2316)) = uint8(G)
	mg = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*uint8)(unsafe.Add(a, uint32(mg)+2316)) = uint8(G)
	mh = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*uint8)(unsafe.Add(a, uint32(mh)+2316)) = uint8(G)
	mi = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*uint8)(unsafe.Add(a, uint32(mi)+2316)) = uint8(G)
	gN = o + 32
	if gN != dq+gG {
		o = gN
		goto dD
	}
an:
	mj = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bF)+4020)), base.Ui32(int32(1))))
	mk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+3196))))
	if mk == 99 {
		goto dh
	}
	goto T
am:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	ds = dq
	gI = 0 - (int32(uint32(dr)>>2)+1)&7
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ma = *(*int32)(unsafe.Add(a, uint32(ds)))
	gJ = 1
	*(*uint8)(unsafe.Add(a, uint32(ma)+2316)) = uint8(gJ)
	gK = ds + 4
	gL = gI + gJ
	if gL != 0 {
		ds = gK
		gI = gL
		goto dE
	}
	gM = gK
	goto dC
di:
	mr = m.G0
	al = mr - 16
	m.G0 = al
	aA = *(*int64)(unsafe.Add(a, uint32(R)))
	if uint64(aA) < 18446743571198377984 {
		goto w
	}
	aZ = base.I32_wrap_i64(aA)
	bG = aZ & -1048576
	ms = *(*int32)(unsafe.Add(a, uint32(bG)))
	if ms != 0 {
		goto w
	}
	du = *(*int32)(unsafe.Add(a, uint32(bG)+32))
	mt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(du)+8))))
	if mt == 0 {
		goto w
	}
	mu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bG+int32(uint32(aZ)>>6)&16380-192)))))
	if int32(uint32(mu)>>(uint(int32(uint32(aZ)>>3))%32))&1 != 0 {
		goto w
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(du)+16)))
	if mv == 1 {
		goto dF
	}
dG:
	mA = *(*int32)(unsafe.Add(a, uint32(du)+4))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(aZ&-4096)+4)))
	mC = *(*int32)(unsafe.Add(a, uint32(mB<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, mA, aZ, mC)
	a = m.M
	b = m.StepsLeft
w:
	es = *(*int64)(unsafe.Add(a, uint32(e+32)))
	*(*int64)(unsafe.Add(a, uint32(R))) = es
	if uint64(es) < 18446743571198377984 {
		goto ao
	}
	dv = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(es)&-1048576)))
	if dv == 0 {
		goto ao
	}
	if 18446743571198377984 <= uint64(aA) {
		goto dH
	}
dI:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = R
	m.StepsLeft = b - 1
	Fn1422(m, dv, dv, al+8, 19)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = al + 16
	mG = *(*int32)(unsafe.Add(a, uint32(e)+52))
	gO = mG
	goto dj
dF:
	mw = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+68))
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my+172)))
	if mx != mz {
		goto w
	}
	goto dG
ao:
	if uint64(aA) < 18446743571198377984 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aA)&-1048576)))
	if a0 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = R
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+273)))
	if mE != 1 {
		goto h
	}
	mF = *(*int32)(unsafe.Add(a, uint32(a0)+28))
	if R == mF {
		goto dJ
	}
	m.StepsLeft = b - 1
	Fn1413(m, a0, al+12)
	a = m.M
	b = m.StepsLeft
	goto h
dH:
	mD = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aA)&-1048576)))
	if mD != 0 {
		goto h
	}
	goto dI
dJ:
	*(*int32)(unsafe.Add(a, uint32(a0)+28)) = 0
	goto h
dk:
	dw = gQ
	goto dl
dm:
	mS = *(*int32)(unsafe.Add(a, uint32(x)))
	dy = *(*int32)(unsafe.Add(a, uint32(mS)+68))
	if dy != dx {
		goto ap
	}
	mT = *(*int32)(unsafe.Add(a, uint32(dx)+112))
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+968))
	if mU&-2 == 2 {
		goto ap
	}
	mV = *(*int32)(unsafe.Add(a, uint32(dy)+112))
	gW = 1
	*(*uint8)(unsafe.Add(a, uint32(mV)+3668)) = uint8(gW)
	bH = *(*int32)(unsafe.Add(a, uint32(dy)+112))
	mW = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bH)+4020)), base.Ui32(gW)))
	gX = *(*int32)(unsafe.Add(a, uint32(bH)+944))
	if gX == 0 {
		goto aq
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bH)+940))
	gY = gX << 2
	dA = gY - 4
	gZ = 28
	if dA&gZ != gZ {
		goto dK
	}
	g4 = dz
dL:
	if uint32(dA) < 28 {
		goto aq
	}
	p = g4
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mY = *(*int32)(unsafe.Add(a, uint32(p)))
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(mY)+2316)) = uint8(H)
	mZ = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*uint8)(unsafe.Add(a, uint32(mZ)+2316)) = uint8(H)
	m0 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	*(*uint8)(unsafe.Add(a, uint32(m0)+2316)) = uint8(H)
	m1 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*uint8)(unsafe.Add(a, uint32(m1)+2316)) = uint8(H)
	m2 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	*(*uint8)(unsafe.Add(a, uint32(m2)+2316)) = uint8(H)
	m3 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	*(*uint8)(unsafe.Add(a, uint32(m3)+2316)) = uint8(H)
	m4 = *(*int32)(unsafe.Add(a, uint32(p+24)))
	*(*uint8)(unsafe.Add(a, uint32(m4)+2316)) = uint8(H)
	m5 = *(*int32)(unsafe.Add(a, uint32(p+28)))
	*(*uint8)(unsafe.Add(a, uint32(m5)+2316)) = uint8(H)
	g5 = p + 32
	if g5 != dz+gY {
		p = g5
		goto dM
	}
aq:
	m6 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bH)+4020)), base.Ui32(int32(1))))
	m7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+3196))))
	if m7 == 99 {
		goto dn
	}
	goto d
ap:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	dB = dz
	g0 = 0 - (int32(uint32(dA)>>2)+1)&7
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mX = *(*int32)(unsafe.Add(a, uint32(dB)))
	g1 = 1
	*(*uint8)(unsafe.Add(a, uint32(mX)+2316)) = uint8(g1)
	g2 = dB + 4
	g3 = g0 + g1
	if g3 != 0 {
		dB = g2
		g0 = g3
		goto dN
	}
	g4 = g2
	goto dL
do:
	nd = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = e + 32
	dD = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = dD
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = nd
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	g6 = bI + 40
	il = *(*int64)(unsafe.Add(a, uint32(g6)))
	if uint64(il) < 18446743571198377984 {
		goto x
	}
	a1 = base.I32_wrap_i64(il)
	bJ = a1 & -1048576
	ne = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if ne != 0 {
		goto x
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bJ)+32))
	nf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dE)+8))))
	if nf == 0 {
		goto x
	}
	ng = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bJ+int32(uint32(a1)>>6)&16380-192)))))
	if int32(uint32(ng)>>(uint(int32(uint32(a1)>>3))%32))&1 != 0 {
		goto x
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+16)))
	if nh == 1 {
		goto dO
	}
dP:
	nm = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(a1&-4096)+4)))
	no = *(*int32)(unsafe.Add(a, uint32(nn<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, nm, a1, no)
	a = m.M
	b = m.StepsLeft
x:
	*(*int64)(unsafe.Add(a, uint32(g6))) = base.I64_extend_i32_u(dD) | -498216206336
	g = *(*int32)(unsafe.Add(a, uint32(dD&-1048576)))
	if g == 0 {
		goto y
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if g7 != bI {
		goto V
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if 4 <= uint32(a2) {
		goto dQ
	}
	nq = *(*int32)(unsafe.Add(a, uint32(g)+196))
	g8 = nq + a2
	if uint32(g8) < 3 {
		goto V
	}
	dF = g8
dR:
	g9 = 3
	if uint32(g9) <= uint32(a2) {
		goto dS
	}
	dG = a2
dT:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = dG
	ha = 4
	if uint32(dF) <= uint32(ha) {
		goto dU
	}
	hb = dF
dV:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = hb - dG
y:
	nJ = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -515396075519
	S = nJ + 40
	rJ = *(*int64)(unsafe.Add(a, uint32(S)))
	if 18446743571198377984 <= uint64(rJ) {
		goto dW
	}
	*(*int64)(unsafe.Add(a, uint32(S))) = -515396075519
dX:
	nZ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	n0 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n0
	goto ak
dO:
	ni = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+68))
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk+172)))
	if nj != nl {
		goto x
	}
	goto dP
V:
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if nr != 1 {
		goto y
	}
	ns = *(*int32)(unsafe.Add(a, uint32(bI&-1048576)))
	if ns != 0 {
		goto y
	}
	if g7 != 0 {
		goto dY
	}
dZ:
	*(*int64)(unsafe.Add(a, uint32(g)+192)) = 4294967299
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = bI
	nu = *(*int32)(unsafe.Add(a, uint32(g)+172))
	nv = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(nu) < uint32(nv) {
		goto y
	}
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+272)))
	if nw == 0 {
		goto d0
	}
d1:
	y = *(*int32)(unsafe.Add(a, uint32(g)+256))
	hd = *(*int32)(unsafe.Add(a, uint32(y)+144))
	nz = *(*int32)(unsafe.Add(a, uint32(hd)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+968))
	if nA == 3 {
		goto ar
	}
	nB = *(*int32)(unsafe.Add(a, uint32(y)+204))
	if nB != 99 {
		goto ar
	}
	nC = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y)+208)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dH = nD - 1
	he = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if uint32(he) <= uint32(dH) {
		goto d2
	}
	nE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	nF = *(*int32)(unsafe.Add(a, uint32(nE+dH<<2)))
	*(*int32)(unsafe.Add(a, uint32(y)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(y))) = nF - -1048576
	nG = *(*int32)(unsafe.Add(a, uint32(hd)))
	dI = *(*int32)(unsafe.Add(a, uint32(nG)+68))
	nH = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dI)+1260)), base.Ui32(int32(1))))
	nI = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dI)+1276)), uint32(nI))
	m.StepsLeft = b - 1
	Fn7353(m, dI)
	a = m.M
	b = m.StepsLeft
ar:
	goto y
dQ:
	if a2 != 4 {
		goto V
	}
	np = *(*int32)(unsafe.Add(a, uint32(g)+196))
	dF = np + 4
	goto dR
dS:
	dG = g9
	goto dT
dU:
	hb = ha
	goto dV
dY:
	m.StepsLeft = b - 1
	nt = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if nt == 0 {
		goto c9
	}
	goto dZ
d0:
	hc = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+272)) = uint8(hc)
	nx = *(*int32)(unsafe.Add(a, uint32(g)+252))
	ny = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(nx)+2284)), base.Ui32(hc)))
	goto d1
d2:
	m.StepsLeft = b - 1
	Fn10874(m, dH, he)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	nK = m.G0
	am = nK - 16
	m.G0 = am
	aB = *(*int64)(unsafe.Add(a, uint32(S)))
	if uint64(aB) < 18446743571198377984 {
		goto z
	}
	a3 = base.I32_wrap_i64(aB)
	bK = a3 & -1048576
	nL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if nL != 0 {
		goto z
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bK)+32))
	nM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dJ)+8))))
	if nM == 0 {
		goto z
	}
	nN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bK+int32(uint32(a3)>>6)&16380-192)))))
	if int32(uint32(nN)>>(uint(int32(uint32(a3)>>3))%32))&1 != 0 {
		goto z
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+16)))
	if nO == 1 {
		goto d3
	}
d4:
	nT = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(a3&-4096)+4)))
	nV = *(*int32)(unsafe.Add(a, uint32(nU<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, nT, a3, nV)
	a = m.M
	b = m.StepsLeft
z:
	et = *(*int64)(unsafe.Add(a, uint32(e+24)))
	*(*int64)(unsafe.Add(a, uint32(S))) = et
	if uint64(et) < 18446743571198377984 {
		goto as
	}
	dK = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(et)&-1048576)))
	if dK == 0 {
		goto as
	}
	if 18446743571198377984 <= uint64(aB) {
		goto d5
	}
d6:
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = S
	m.StepsLeft = b - 1
	Fn1422(m, dK, dK, am+8, 19)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = am + 16
	goto dX
d3:
	nP = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+68))
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR+172)))
	if nQ != nS {
		goto z
	}
	goto d4
as:
	if uint64(aB) < 18446743571198377984 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aB)&-1048576)))
	if a4 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = S
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+273)))
	if nX != 1 {
		goto i
	}
	nY = *(*int32)(unsafe.Add(a, uint32(a4)+28))
	if S == nY {
		goto d7
	}
	m.StepsLeft = b - 1
	Fn1413(m, a4, am+12)
	a = m.M
	b = m.StepsLeft
	goto i
d5:
	nW = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aB)&-1048576)))
	if nW != 0 {
		goto i
	}
	goto d6
d7:
	*(*int32)(unsafe.Add(a, uint32(a4)+28)) = 0
	goto i
U:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if n3 != 1 {
		goto u
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(bL&-1048576)))
	if n4 != 0 {
		goto u
	}
	if hg != 0 {
		goto d8
	}
d9:
	*(*int64)(unsafe.Add(a, uint32(h)+192)) = 4294967298
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = bL
	n6 = *(*int32)(unsafe.Add(a, uint32(h)+172))
	n7 = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(n6) < uint32(n7) {
		goto u
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+272)))
	if n8 == 0 {
		goto ea
	}
eb:
	z = *(*int32)(unsafe.Add(a, uint32(h)+256))
	hm = *(*int32)(unsafe.Add(a, uint32(z)+144))
	ob = *(*int32)(unsafe.Add(a, uint32(hm)))
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+968))
	if oc == 3 {
		goto at
	}
	od = *(*int32)(unsafe.Add(a, uint32(z)+204))
	if od != 99 {
		goto at
	}
	oe = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z)+208)) = oe
	of = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dN = of - 1
	hn = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if uint32(hn) <= uint32(dN) {
		goto ec
	}
	og = *(*int32)(unsafe.Add(a, uint32(z)+8))
	oh = *(*int32)(unsafe.Add(a, uint32(og+dN<<2)))
	*(*int32)(unsafe.Add(a, uint32(z)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(z))) = oh - -1048576
	oi = *(*int32)(unsafe.Add(a, uint32(hm)))
	dO = *(*int32)(unsafe.Add(a, uint32(oi)+68))
	oj = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dO)+1260)), base.Ui32(int32(1))))
	ok = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dO)+1276)), uint32(ok))
	m.StepsLeft = b - 1
	Fn7353(m, dO)
	a = m.M
	b = m.StepsLeft
at:
	goto u
dp:
	if a5 != 3 {
		goto U
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	dL = n1 + 3
	goto dq
dr:
	dM = hi
	goto ds
dt:
	hk = hj
	goto du
d8:
	m.StepsLeft = b - 1
	n5 = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if n5 == 0 {
		goto c8
	}
	goto d9
ea:
	hl = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+272)) = uint8(hl)
	n9 = *(*int32)(unsafe.Add(a, uint32(h)+252))
	oa = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(n9)+2284)), base.Ui32(hl)))
	goto eb
ec:
	m.StepsLeft = b - 1
	Fn10874(m, dN, hn)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	om = m.G0
	an = om - 16
	m.G0 = an
	aC = *(*int64)(unsafe.Add(a, uint32(T)))
	if uint64(aC) < 18446743571198377984 {
		goto A
	}
	a6 = base.I32_wrap_i64(aC)
	bM = a6 & -1048576
	on = *(*int32)(unsafe.Add(a, uint32(bM)))
	if on != 0 {
		goto A
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bM)+32))
	oo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dP)+8))))
	if oo == 0 {
		goto A
	}
	op = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bM+int32(uint32(a6)>>6)&16380-192)))))
	if int32(uint32(op)>>(uint(int32(uint32(a6)>>3))%32))&1 != 0 {
		goto A
	}
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+16)))
	if oq == 1 {
		goto ed
	}
ee:
	ov = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(a6&-4096)+4)))
	ox = *(*int32)(unsafe.Add(a, uint32(ow<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, ov, a6, ox)
	a = m.M
	b = m.StepsLeft
A:
	eu = *(*int64)(unsafe.Add(a, uint32(e+32)))
	*(*int64)(unsafe.Add(a, uint32(T))) = eu
	if uint64(eu) < 18446743571198377984 {
		goto au
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eu)&-1048576)))
	if dQ == 0 {
		goto au
	}
	if 18446743571198377984 <= uint64(aC) {
		goto ef
	}
eg:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = T
	m.StepsLeft = b - 1
	Fn1422(m, dQ, dQ, an+8, 19)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = an + 16
	goto ak
ed:
	or = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	os = *(*int32)(unsafe.Add(a, uint32(or)+68))
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot+172)))
	if os != ou {
		goto A
	}
	goto ee
au:
	if uint64(aC) < 18446743571198377984 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aC)&-1048576)))
	if a7 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = T
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+273)))
	if oz != 1 {
		goto j
	}
	oA = *(*int32)(unsafe.Add(a, uint32(a7)+28))
	if T == oA {
		goto eh
	}
	m.StepsLeft = b - 1
	Fn1413(m, a7, an+12)
	a = m.M
	b = m.StepsLeft
	goto j
ef:
	oy = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aC)&-1048576)))
	if oy != 0 {
		goto j
	}
	goto eg
eh:
	*(*int32)(unsafe.Add(a, uint32(a7)+28)) = 0
	goto j
bi:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+32)))
	if oI == 0 {
		goto av
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if bO == 0 {
		goto av
	}
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	hr = 32 - oJ
	hs = int32(1) << (uint(hr) % 32)
	dR = bO
	a8 = bO + hs<<2
	ht = hs
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oK = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 2 <= uint32(oK) {
		goto ej
	}
ek:
	hA = ht - 1
	if hA != 0 {
		dR = dR + 4
		a8 = a8 + 12
		ht = hA
		goto ei
	}
	hB = int32(16) << (uint(hr) % 32)
	hC = *(*int32)(unsafe.Add(a, uint32(ao)))
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb+160)))
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+16))
	if pd == 5 {
		goto el
	}
em:
	pf = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(hC)+48)), base.Ui32(hB)))
	m.StepsLeft = b - 1
	Fn1062(m, bO)
	a = m.M
	b = m.StepsLeft
av:
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	goto bj
ej:
	oL = m.G0
	bP = oL - 16
	m.G0 = bP
	I = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if I == 0 {
		goto k
	}
	dS = a8 + 4
	bQ = I & -1048576
	hu = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if hu == 0 {
		goto en
	}
	a9 = hu
eo:
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = dS
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+273)))
	if oW != 1 {
		goto k
	}
	oX = *(*int32)(unsafe.Add(a, uint32(a9)+156))
	if dS == oX {
		goto ep
	}
	m.StepsLeft = b - 1
	Fn1413(m, a9+128, bP+12)
	a = m.M
	b = m.StepsLeft
k:
	ap = *(*int32)(unsafe.Add(a, uint32(a8)))
	switch ap & 7 {
	case 0, 4:
		goto eq
	default:
	}
M:
	m.G0 = bP + 16
	goto ek
en:
	dT = *(*int32)(unsafe.Add(a, uint32(bQ)+32))
	oM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dT)+8))))
	if oM == 0 {
		goto k
	}
	oN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bQ+int32(uint32(I)>>6)&16380-192)))))
	if int32(uint32(oN)>>(uint(int32(uint32(I)>>3))%32))&1 != 0 {
		dU = I
		goto aw
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+16)))
	if oO == 1 {
		goto er
	}
es:
	oT = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(I&-4096)+4)))
	oV = *(*int32)(unsafe.Add(a, uint32(oU<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, oT, I, oV)
	a = m.M
	b = m.StepsLeft
	hv = *(*int32)(unsafe.Add(a, uint32(dS)))
	if hv == 0 {
		goto k
	}
	dU = hv
aw:
	hw = *(*int32)(unsafe.Add(a, uint32(dU&-1048576)))
	if hw == 0 {
		goto k
	}
	a9 = hw
	goto eo
er:
	oP = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+68))
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR+172)))
	if oQ != oS {
		dU = I
		goto aw
	}
	goto es
ep:
	*(*int32)(unsafe.Add(a, uint32(a9)+156)) = 0
	goto k
eq:
	hx = ap & -8
	ba = ap & -1048576
	oY = *(*int32)(unsafe.Add(a, uint32(ba)))
	if oY == 0 {
		goto et
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(hx-8)))
	hy = oZ & -4
eu:
	o0 = *(*int32)(unsafe.Add(a, uint32(hy)))
	o1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o0)+8))))
	if o1 == 0 {
		goto M
	}
	o2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba+int32(uint32(ap)>>6)&16380-192)))))
	if int32(uint32(o2)>>(uint(int32(uint32(ap)>>3))%32))&1 != 0 {
		goto M
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ba)+32))
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+16)))
	if o3 == 1 {
		goto ev
	}
ew:
	o8 = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(ap&-4096)+4)))
	pa = *(*int32)(unsafe.Add(a, uint32(o9<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, o8, hx, pa)
	a = m.M
	b = m.StepsLeft
	goto M
et:
	hy = ba + 32
	goto eu
ev:
	o4 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+68))
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6+172)))
	if o5 != o7 {
		goto M
	}
	goto ew
el:
	pe = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(hC)+56)), base.Ui32(hB)))
	goto em
bk:
	pn = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = d + 68
	dY = pn
	hJ = hH << 2
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	po = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = po
	pp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 76
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = hK
	hL = 25516912
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = hL
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = 8
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = pp
	m.StepsLeft = b - 1
	pq = Fn6965(m, l0, l1, hI, d+84, d+48, hK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = hL
	pr = *(*int32)(unsafe.Add(a, uint32(d)+76))
	ps = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(pr))) = ps
	hM = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if hM != 8 {
		goto ey
	}
ez:
	dZ = 0
	if pq == dZ {
		d4 = dZ
		goto ax
	}
	rL = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*uint32)(unsafe.Add(a, uint32(d)+36)) = uint32(rL)
	pt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	pu = m.G0
	A = pu - 16
	m.G0 = A
	aq = *(*int32)(unsafe.Add(a, uint32(hI)))
	bb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bb&512 == 0 {
		d3 = aq
		goto ay
	}
	if bb&2048 != 0 {
		goto eA
	}
	pv = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if bb&64 != 0 {
		goto eB
	}
	U = pv
eC:
	bR = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bb&1024 != 0 {
		goto eD
	}
	py = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	hR = (py + 208) & 255
	if uint32(bR) < 2 {
		bS = hR
		goto W
	}
	hS = hR
	d1 = U + 2
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pz = int32(*(*uint16)(unsafe.Add(a, uint32(d1))))
	hT = hS*10 + (pz+208)&255
	hU = d1 + 2
	if uint32(hU) < uint32(U+bR<<1) {
		hS = hT
		d1 = hU
		goto eE
	}
	d2 = hT
eF:
	if d2 < 0 {
		d3 = aq
		goto ay
	}
	bS = d2
W:
	hV = 1
	d3 = bS<<(uint(hV)%32) | hV
ay:
	pA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = A + 4
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = d3
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = pA
	pB = *(*int32)(unsafe.Add(a, uint32(pt+32)))
	m.StepsLeft = b - 1
	pC = Fn1701(m, pB, l0, A+12, d+36)
	a = m.M
	b = m.StepsLeft
	pD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	pE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pE
	m.G0 = A + 16
	if pC == 0 {
		d4 = dZ
		goto ax
	}
	hW = 4
	hX = hJ - hW
	if hX != 0 {
		dY = dY + hW
		hJ = hX
		goto ex
	}
	d4 = 1
ax:
	pF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	pG = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pG
	pH = *(*int32)(unsafe.Add(a, uint32(d)+40))
	pI = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pI
	pJ = *(*int32)(unsafe.Add(a, uint32(d)+60))
	pK = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pK
	if d4 != 0 {
		goto bl
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == 2 {
		goto eG
	}
	hZ = hY + 32
	in = *(*int64)(unsafe.Add(a, uint32(hZ)))
	if uint64(in) < 18446743571198377984 {
		goto B
	}
	bd = base.I32_wrap_i64(in)
	bU = bd & -1048576
	pW = *(*int32)(unsafe.Add(a, uint32(bU)))
	if pW != 0 {
		goto B
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bU)+32))
	pX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d6)+8))))
	if pX == 0 {
		goto B
	}
	pY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bU+int32(uint32(bd)>>6)&16380-192)))))
	if int32(uint32(pY)>>(uint(int32(uint32(bd)>>3))%32))&1 != 0 {
		goto B
	}
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+16)))
	if pZ == 1 {
		goto eH
	}
eI:
	p4 = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(bd&-4096)+4)))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, p4, bd, p6)
	a = m.M
	b = m.StepsLeft
B:
	W = hZ
l:
	*(*int64)(unsafe.Add(a, uint32(W))) = -523986010112
	d7 = bf
	goto aa
ey:
	m.StepsLeft = b - 1
	Fn1062(m, hM)
	a = m.M
	b = m.StepsLeft
	goto ez
eA:
	bS = int32(uint32(bb) >> 16)
	goto W
eB:
	U = aq + 8
	goto eC
eD:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	hN = (pw - 48) & 255
	if uint32(bR) < 2 {
		bS = hN
		goto W
	}
	hO = hN
	d0 = U + 1
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	hP = hO*10 + (px-48)&255
	hQ = d0 + 1
	if uint32(hQ) < uint32(U+bR) {
		hO = hP
		d0 = hQ
		goto eJ
	}
	d2 = hP
	goto eF
eG:
	V = hY + 40
	im = *(*int64)(unsafe.Add(a, uint32(V)))
	if uint64(im) < 18446743571198377984 {
		W = V
		goto l
	}
	bc = base.I32_wrap_i64(im)
	bT = bc & -1048576
	pL = *(*int32)(unsafe.Add(a, uint32(bT)))
	if pL != 0 {
		W = V
		goto l
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bT)+32))
	pM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d5)+8))))
	if pM == 0 {
		W = V
		goto l
	}
	pN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bT+int32(uint32(bc)>>6)&16380-192)))))
	if int32(uint32(pN)>>(uint(int32(uint32(bc)>>3))%32))&1 != 0 {
		W = V
		goto l
	}
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+16)))
	if pO == 1 {
		goto eK
	}
eL:
	pT = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(bc&-4096)+4)))
	pV = *(*int32)(unsafe.Add(a, uint32(pU<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, pT, bc, pV)
	a = m.M
	b = m.StepsLeft
	W = V
	goto l
eK:
	pP = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+68))
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR+172)))
	if pQ != pS {
		W = V
		goto l
	}
	goto eL
eH:
	p0 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+68))
	p2 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(p2+172)))
	if p1 != p3 {
		goto B
	}
	goto eI
bn:
	qe = m.G1
	d8 = bV
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d8)))
	if ar == 0 {
		goto C
	}
	bW = ar & -1048576
	qf = *(*int32)(unsafe.Add(a, uint32(bW)))
	if qf != 0 {
		goto C
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bW)+32))
	qg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d9)+8))))
	if qg == 0 {
		goto C
	}
	qh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bW+int32(uint32(ar)>>6)&16380-192)))))
	if int32(uint32(qh)>>(uint(int32(uint32(ar)>>3))%32))&1 != 0 {
		goto C
	}
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+16)))
	if qi == 1 {
		goto eN
	}
eO:
	qm = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(ar&-4096)+4)))
	qo = *(*int32)(unsafe.Add(a, uint32(qn<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, qm, ar, qo)
	a = m.M
	b = m.StepsLeft
C:
	h2 = d8 + 4
	if uint32(h2) < uint32(bV+h1<<2) {
		d8 = h2
		goto eM
	}
	goto bo
eN:
	qj = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+68))
	ql = *(*int32)(unsafe.Add(a, uint32(qe+172)))
	if qk != ql {
		goto C
	}
	goto eO
bp:
	m.StepsLeft = b - 1
	Fn1062(m, bV)
	a = m.M
	b = m.StepsLeft
	goto bq
br:
	qw = m.G1
	eb = ea
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(eb)))
	if at == 0 {
		goto D
	}
	bX = at & -1048576
	qx = *(*int32)(unsafe.Add(a, uint32(bX)))
	if qx != 0 {
		goto D
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bX)+32))
	qy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ec)+8))))
	if qy == 0 {
		goto D
	}
	qz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bX+int32(uint32(at)>>6)&16380-192)))))
	if int32(uint32(qz)>>(uint(int32(uint32(at)>>3))%32))&1 != 0 {
		goto D
	}
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+16)))
	if qA == 1 {
		goto eQ
	}
eR:
	qE = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(at&-4096)+4)))
	qG = *(*int32)(unsafe.Add(a, uint32(qF<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, qE, at, qG)
	a = m.M
	b = m.StepsLeft
D:
	h4 = eb + 4
	if uint32(h4) < uint32(ea+h3<<2) {
		eb = h4
		goto eP
	}
	qH = *(*int32)(unsafe.Add(a, uint32(as)+12))
	ed = qH
	goto bs
eQ:
	qB = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+68))
	qD = *(*int32)(unsafe.Add(a, uint32(qw+172)))
	if qC != qD {
		goto D
	}
	goto eR
bt:
	m.StepsLeft = b - 1
	Fn1062(m, ed)
	a = m.M
	b = m.StepsLeft
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn1062(m, h5)
	a = m.M
	b = m.StepsLeft
	goto bw
aD:
	qN = m.G1
	ef = ee
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(ef)))
	if au == 0 {
		goto E
	}
	bY = au & -1048576
	qO = *(*int32)(unsafe.Add(a, uint32(bY)))
	if qO != 0 {
		goto E
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bY)+32))
	qP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eg)+8))))
	if qP == 0 {
		goto E
	}
	qQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bY+int32(uint32(au)>>6)&16380-192)))))
	if int32(uint32(qQ)>>(uint(int32(uint32(au)>>3))%32))&1 != 0 {
		goto E
	}
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+16)))
	if qR == 1 {
		goto eT
	}
eU:
	qV = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(au&-4096)+4)))
	qX = *(*int32)(unsafe.Add(a, uint32(qW<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, qV, au, qX)
	a = m.M
	b = m.StepsLeft
E:
	h7 = ef + 4
	if uint32(h7) < uint32(ee+h6<<2) {
		ef = h7
		goto eS
	}
	qY = *(*int32)(unsafe.Add(a, uint32(c)+68))
	eh = qY
	goto aE
eT:
	qS = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+68))
	qU = *(*int32)(unsafe.Add(a, uint32(qN+172)))
	if qT != qU {
		goto E
	}
	goto eU
aF:
	m.StepsLeft = b - 1
	Fn1062(m, eh)
	a = m.M
	b = m.StepsLeft
	goto aG
aN:
	q4 = m.G1
	ej = ei
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(ej)))
	if aw == 0 {
		goto F
	}
	bZ = aw & -1048576
	q5 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if q5 != 0 {
		goto F
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bZ)+32))
	q6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ek)+8))))
	if q6 == 0 {
		goto F
	}
	q7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bZ+int32(uint32(aw)>>6)&16380-192)))))
	if int32(uint32(q7)>>(uint(int32(uint32(aw)>>3))%32))&1 != 0 {
		goto F
	}
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+16)))
	if q8 == 1 {
		goto eW
	}
eX:
	rc = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(aw&-4096)+4)))
	re = *(*int32)(unsafe.Add(a, uint32(rd<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, rc, aw, re)
	a = m.M
	b = m.StepsLeft
F:
	ia = ej + 4
	if uint32(ia) < uint32(ei+h9<<2) {
		ej = ia
		goto eV
	}
	rf = *(*int32)(unsafe.Add(a, uint32(av)+12))
	el = rf
	goto aO
eW:
	q9 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+68))
	rb = *(*int32)(unsafe.Add(a, uint32(q4+172)))
	if ra != rb {
		goto F
	}
	goto eX
aP:
	m.StepsLeft = b - 1
	Fn1062(m, el)
	a = m.M
	b = m.StepsLeft
	goto aQ
aH:
	rp = m.G1
	en = em
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(en)))
	if ay == 0 {
		goto G
	}
	b0 = ay & -1048576
	rq = *(*int32)(unsafe.Add(a, uint32(b0)))
	if rq != 0 {
		goto G
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b0)+32))
	rr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eo)+8))))
	if rr == 0 {
		goto G
	}
	rs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b0+int32(uint32(ay)>>6)&16380-192)))))
	if int32(uint32(rs)>>(uint(int32(uint32(ay)>>3))%32))&1 != 0 {
		goto G
	}
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+16)))
	if rt == 1 {
		goto eZ
	}
e0:
	rx = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(ay&-4096)+4)))
	rz = *(*int32)(unsafe.Add(a, uint32(ry<<2)+uint32(_consts[28])))
	m.StepsLeft = b - 1
	Fn3508(m, rx, ay, rz)
	a = m.M
	b = m.StepsLeft
G:
	id = en + 4
	if uint32(id) < uint32(em+ic<<2) {
		en = id
		goto eY
	}
	rA = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ep = rA
	goto aI
eZ:
	ru = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+68))
	rw = *(*int32)(unsafe.Add(a, uint32(rp+172)))
	if rv != rw {
		goto G
	}
	goto e0
aJ:
	m.StepsLeft = b - 1
	Fn1062(m, ep)
	a = m.M
	b = m.StepsLeft
	goto aK
}
func Fn9633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h4, b, b2, h5, b3, h6, i, j, aO, h7, h8, h9, b4, z, ia, ab int32
	var r, ib, b5, b6, aP, b7, ic, id, ac, ad, aQ, b8, ae, ie, b9, ca int32
	var I, ig, cb, af, ih, ii, cc, ij, cd, ik, ce, il, im, cf, in, cg int32
	var io, ch, ip, iq, ci, ir, cj, is, ck, it, iu, cl, iv, cm, iw, cn int32
	var ix, iy, co, iz, cp, iA, cq, iB, iC, cr, iD, cs, iE, ct, iF, iG int32
	var cu, iH, cv, iI, cw, iJ, iK, cx, iL, cy, iM, cz, iN, iO, cA, iP int32
	var cB, iQ, cC, iR, iS, cD, iT, cE, iU, cF, iV, iW, cG, iX, cH, iY int32
	var cI, iZ, i0, cJ, i1, cK, i2, cL, i3, i4, cM, i5, cN, i6, cO, i7 int32
	var J, cP, i8, p, i9, ja, aR, cQ, cR, cS, cT, aS, cU, jb, aT, cV int32
	var jc, aU, cW, jd, cX, je, q, jf, jg, aV, cY, cZ, c0, c1, aW, c2 int32
	var jh, aX, c3, ji, aY, c4, jj, c5, c6, jk, d, c7, c8, c9, da, jl int32
	var aZ, db, jm, jn, jo, dc, dd, de, jp, ag, ah, jq, df, dg, jr, dh int32
	var a0, di, js, a1, dj, dk, jt, dl, dm, dn, a2, do, ju, a3, dp, a4 int32
	var dq, dr, jv, a5, ds, jw, a6, dt, jx, du, u, k, l, jy, a7, jz int32
	var jA, dv, jB, K, a8, dw, a9, dx, n, o, jC, jD, jE, dy, jF, L int32
	var ba, dz, bb, dA, jG, jH, jI, dB, bc, jJ, A, jK, dC, jL, jM, dD int32
	var jN, jO, jP, ai, dE, jQ, dF, bd, dG, jR, N, jS, O, dH, jT, be int32
	var jU, jV, bf, bg, dI, bh, aj, dJ, dK, jW, jX, dL, dM, bi, jY, ak int32
	var dN, jZ, s, dO, x, P, dP, dQ, j0, j1, dR, Q, dS, dT, j2, j3 int32
	var bj, bk, R, dU, dV, j4, j5, dW, bl, dX, S, dY, dZ, bm, d0, j6 int32
	var j7, d1, bn, d2, T, j8, U, j9, d3, d4, B, d5, ka, V, v, d6 int32
	var bo, kb, bp, kc, d7, al, d8, kd, bq, ke, am, kf, kg, an, br, d9 int32
	var ao, bs, C, kh, bt, D, ki, ea, eb, ec, kj, ed, ee, kk, ap, kl int32
	var km, ef, kn, eg, ko, eh, kp, kq, kr, ei, ks, ej, kt, ek, aq, ku int32
	var kv, el, kw, em, kx, en, ar, ky, kz, eo, kA, ep, kB, eq, as, kC int32
	var kD, er, kE, es, kF, et, kG, kH, eu, kI, ev, kJ, ew, at, kK, kL int32
	var ex, kM, ey, kN, ez, kO, eA, eB, eC, eD, eE, W, eF, kP, w, eG int32
	var au, bu, bv, kQ, eH, av, eI, eJ, kR, eK, eL, kS, kT, kU, eM, eN int32
	var kV, aw, eO, ax, kW, bw, kX, eP, ay, eQ, kY, bx, kZ, az, k0, k1 int32
	var aA, by, eR, aB, bz, E, k2, bA, F, k3, eS, eT, eU, k4, eV, eW int32
	var k5, aC, k6, k7, eX, k8, eY, e, k9, eZ, aD, la, lb, y, lc, bB int32
	var e0, ld, G, le, lf, e1, lg, bC, e2, lh, e3, e4, bD, e5, aE, e6 int32
	var li, e7, lj, h, e8, lk, e9, ll, fa, lm, fb, ln, fc, bE, bF, fd int32
	var lo, lp, fe, lq, ff, lr, fg, ls, lt, lu, lv, fh, lw, fi, lx, fj int32
	var ly, lz, fk, lA, fl, lB, fm, lC, lD, fn, lE, fo, lF, fp, fq, lG int32
	var lH, fr, lI, fs, lJ, ft, lK, lL, fu, lM, fv, lN, fw, lO, lP, fx int32
	var lQ, fy, lR, fz, lS, lT, fA, lU, fB, lV, fC, lW, lX, fD, lY, fE int32
	var lZ, fF, l8, l9, fG, ma, fH, mb, fI, fJ, bG, fK, g, mc, f, md int32
	var X, bH, fL, bI, fM, fN, fO, fP, Y, fQ, fR, me, fS, mf, mg, mh int32
	var mi, fT, mj, mk, ml, bJ, mm, fU, mn, aF, t, mo, fV, fW, bK, fX int32
	var mp, mq, aG, aH, bL, fY, aI, mr, fZ, f0, Z, ms, f1, aJ, mt, mu int32
	var f2, mv, f3, mw, f4, mx, aa, bM, f5, bN, f6, my, mz, f7, mA, f8 int32
	var mB, f9, mC, mD, ga, mE, gb, mF, gc, aK, mG, mH, gd, mI, ge, mJ int32
	var gf, aL, mK, mL, gg, mM, gh, mN, gi, aM, mO, mP, gj, mQ, gk, mR int32
	var gl, aN, mS, mT, gm, mU, gn, mV, gp, mW, mX, gq, mY, gr, mZ, gs int32
	var m0, m1, gt, m2, gu, m3, gv, m4, m5, gw, m6, gx, m7, gy, m8, m9 int32
	var gz, na, gA, nb, gB, nc, nd, gC, ne, gD, nf, gE, ng, nh, gF, ni int32
	var gG, nj, gH, nk, nl, gI, nm, gJ, nn, gK, no, np, gL, nq, gM, nr int32
	var gN, ns, nt, gO, nu, gP, nv, gQ, nw, nx, gR, ny, gS, nz, gT, nA int32
	var nB, gU, nC, gV, nD, gW, nE, nF, gX, nG, gY, nH, gZ, nI, nJ, g0 int32
	var nK, g1, nL, g2, nM, nN, g3, nO, g4, nP, g5, nQ, nR, g6, nS, g7 int32
	var nT, g8, nU, nV, g9, nW, ha, nX, hb, nY, nZ, hc, n0, hd, n1, he int32
	var n2, n3, hf, n4, hg, n5, hh, n6, n7, hi, n8, hj, n9, hk, oa, ob int32
	var hl, oc, hm, od, hn, oe, of, ho, og, hp, oh, hq, oi, oj, hr, ok int32
	var hs, ol, ht, om, on, hu, oo, hv, op, hw, oq, or, hx, os, hy, ot int32
	var hz, ou, ov, hA, ow, hB, ox, hC, oy, hD, oz, hE, bO, hF, hG, hH int32
	var hI, bP, hJ, oA, bQ, hK, oB, bR, hL, oC, hM, bS, hN, hO, hP, hQ int32
	var bT, hR, oD, bU, hS, oE, bV, hT, oF, hU, bW, hV, hW, hX, hY, bX int32
	var hZ, oG, bY, h0, oH, bZ, h1, oI, h2 int32
	var H, oJ, b0, h3, oK, b1, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ie, jt, jI, jN, jU, jW, ka, kj, kk, kR, kV, k4, k5, la, mi, mk
	_ = mr
	h4 = m.G0
	b = h4 - 2528
	m.G0 = b
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
	if b2 == -1 {
		goto a3
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b2<<2)+uint32(_consts[36])))
	b3 = h5
a4:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if h6 != 0 {
		goto a5
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < i7 {
		goto g
	}
	if l6 == 0 {
		goto a6
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = H
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = J
	*(*uint8)(unsafe.Add(a, uint32(b)+2112)) = uint8(J)
	cP = 8
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = b + 2116
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = J
	*(*uint8)(unsafe.Add(a, uint32(b)+2048)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(b)+2044)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+2040)) = b + 2052
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = H
	i8 = m.G0
	p = i8 + -64
	m.G0 = p
	m.StepsLeft = c - 1
	Fn9575(m, p, l1, l7)
	a = m.M
	c = m.StepsLeft
	i9 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if J < i9 {
		b0 = H
		goto ay
	}
	ja = *(*int32)(unsafe.Add(a, uint32(p)))
	if 2 <= uint32(ja) {
		goto a7
	}
	oJ = *(*int64)(unsafe.Add(a, uint32(p)+56))
	b0 = oJ
ay:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+52))
	cQ = 0
	if base.B2i32(aR == cQ)|base.B2i32(aR == 25542640) == cQ {
		goto a8
	}
a9:
	cR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 0 < cR {
		goto ba
	}
bb:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if jd == 0 {
		goto az
	}
	cX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if cX == 25542640 {
		goto az
	}
	m.StepsLeft = c - 1
	Fn1062(m, cX)
	a = m.M
	c = m.StepsLeft
az:
	m.G0 = p - -64
	if base.B2i32(b0 == 0) == 0 {
		goto bc
	}
bd:
	c6 = b + 1136
	jk = m.G0
	d = jk - 96
	m.G0 = d
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c7 != 0 {
		goto be
	}
	c8 = -1
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
	if c9 < 0 {
		aZ = c8
		goto aA
	}
	da = int32(*(*int16)(unsafe.Add(a, uint32(l1)+8)))
	if da < 0 {
		aZ = c8
		goto aA
	}
	jl = *(*int32)(unsafe.Add(a, uint32(c9<<2)+uint32(_consts[37])))
	aZ = jl + da
aA:
	db = *(*int32)(unsafe.Add(a, uint32(aZ<<2)+uint32(_consts[38])))
	m.StepsLeft = c - 1
	jm = Fn1018(m, db)
	a = m.M
	c = m.StepsLeft
	jn = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < jn {
		goto bf
	}
	jo = *(*int32)(unsafe.Add(a, _consts[39]))
	if jo != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 1
	m.StepsLeft = c - 1
	Fn9562(m, l7)
	a = m.M
	c = m.StepsLeft
	dd = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, _consts[40])) = dd
	if dd <= 0 {
		goto aB
	}
bh:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	ag = 25883410
aC:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 40
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ag
	*(*uint16)(unsafe.Add(a, uint32(d)+92)) = uint16(ah)
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = d + 45
	m.StepsLeft = c - 1
	Fn9570(m, c6, d+8, l7)
	a = m.M
	c = m.StepsLeft
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if jq == ah {
		goto aD
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if df == 25542640 {
		goto aD
	}
	m.StepsLeft = c - 1
	Fn1062(m, df)
	a = m.M
	c = m.StepsLeft
aD:
	dg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if dg == 25542640 {
		goto aE
	}
	m.StepsLeft = c - 1
	Fn1062(m, dg)
	a = m.M
	c = m.StepsLeft
aE:
	m.G0 = d + 96
	jr = *(*int32)(unsafe.Add(a, uint32(l7)))
	if jr <= 0 {
		goto bi
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+1188))
	hF = 0
	if base.B2i32(bO == hF)|base.B2i32(bO == 25542640) == hF {
		goto bj
	}
bk:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+1140))
	if 0 < hG {
		goto bl
	}
bm:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1152)))
	if oC == 0 {
		goto c
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if hM == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, hM)
	a = m.M
	c = m.StepsLeft
c:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+2084))
	hN = 0
	if base.B2i32(bS == hN)|base.B2i32(bS == 25542640) == hN {
		goto bn
	}
bo:
	hO = *(*int32)(unsafe.Add(a, uint32(b)+2036))
	if 0 < hO {
		goto bp
	}
bq:
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2048)))
	if oF == 0 {
		goto aF
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if hU == 25542640 {
		goto aF
	}
	m.StepsLeft = c - 1
	Fn1062(m, hU)
	a = m.M
	c = m.StepsLeft
aF:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+2148))
	hV = 0
	if base.B2i32(bW == hV)|base.B2i32(bW == 25542640) == hV {
		goto br
	}
bs:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+2100))
	if 0 < hW {
		goto bt
	}
bu:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2112)))
	if oI == 0 {
		goto g
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if h2 == 25542640 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, h2)
	a = m.M
	c = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(l6)+780)) = l5
	*(*int32)(unsafe.Add(a, uint32(l6)+776)) = l4
h:
	m.G0 = b + 2528
	m.StepsLeft = c
	return
a3:
	b3 = 8637602
	goto a4
a5:
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1844)) = uint16(i)
	j = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+1840)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+1780)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+1776)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+1716)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+1712)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+1652)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+1588)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+1584)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+1524)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+1460)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+1396)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+1332)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+1328)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+1268)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+1204)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+1200)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+1140)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = j
	aO = b + 1136
	m.StepsLeft = c - 1
	Fn9634(m, l0, l1, l2, l3, aO, l7)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9635(m, l0, l1, aO, l7)
	a = m.M
	c = m.StepsLeft
	h7 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < h7 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+780)) = l5
	*(*int32)(unsafe.Add(a, uint32(l6)+776)) = l4
	m.StepsLeft = c - 1
	Fn9636(m, l6, aO, 43, l7)
	a = m.M
	c = m.StepsLeft
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1780)))
	if h8&1 != 0 {
		goto d
	}
	h9 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(h9)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25837860
	b4 = 0
	m.StepsLeft = c - 1
	z = Fn8750(m, b+24, b+1776, b4)
	a = m.M
	c = m.StepsLeft
	ia = *(*int32)(unsafe.Add(a, uint32(l7)))
	ab = m.G0
	r = ab + -64
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b5 = int32(*(*int16)(unsafe.Add(a, uint32(z)+4)))
	if b5 < b4 {
		goto bv
	}
	b6 = b5 >> 5
bw:
	if b6 == 0 {
		goto bx
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = aP
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 40
	*(*uint16)(unsafe.Add(a, uint32(r)+12)) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ab + -51
	m.StepsLeft = c - 1
	b7 = Fn8442(m, ab+-60, z, ab+-4)
	a = m.M
	c = m.StepsLeft
	ic = *(*int32)(unsafe.Add(a, uint32(r)+60))
	if aP < ic {
		goto by
	}
	id = *(*int32)(unsafe.Add(a, uint32(b7)))
	ac = 7
	ad = 0
bz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ac <= ad {
		goto bA
	}
	aQ = int32(uint32(ac+ad) >> 1)
	b8 = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[41])))
	m.StepsLeft = c - 1
	ae = Fn1015(m, id, b8)
	a = m.M
	c = m.StepsLeft
	ie = base.B2i32(0 < ae)
	if 0 < ae {
		goto bB
	}
	b9 = aQ
bC:
	if 0 < ae {
		goto bD
	}
	ca = ad
bE:
	if ae != 0 {
		ac = b9
		ad = ca
		goto bz
	}
	I = b8
aG:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	if ig == 0 {
		af = I
		goto l
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b7)))
	if cb == 25542640 {
		af = I
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, cb)
	a = m.M
	c = m.StepsLeft
	af = I
l:
	m.G0 = r - -64
	*(*int32)(unsafe.Add(a, uint32(z))) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l6)+784)) = af
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if ih&4 == 0 {
		goto d
	}
	ii = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cc = ii - 4
	ij = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = ij - 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	if cd != 0 {
		goto d
	}
	ik = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ce = ik - 4
	if ce == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, ce)
	a = m.M
	c = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(b)+1840)) = 25837860
	il = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1844)))
	if il&4 == 0 {
		goto m
	}
	im = *(*int32)(unsafe.Add(a, uint32(b)+1856))
	cf = im - 4
	in = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = in - 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	if cg != 0 {
		goto m
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+1856))
	ch = io - 4
	if ch == 25542640 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, ch)
	a = m.M
	c = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(b)+1776)) = 25837860
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1780)))
	if ip&4 == 0 {
		goto n
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+1792))
	ci = iq - 4
	ir = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = ir - 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	if cj != 0 {
		goto n
	}
	is = *(*int32)(unsafe.Add(a, uint32(b)+1792))
	ck = is - 4
	if ck == 25542640 {
		goto n
	}
	m.StepsLeft = c - 1
	Fn1062(m, ck)
	a = m.M
	c = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(b)+1712)) = 25837860
	it = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1716)))
	if it&4 == 0 {
		goto o
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b)+1728))
	cl = iu - 4
	iv = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = iv - 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	if cm != 0 {
		goto o
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)+1728))
	cn = iw - 4
	if cn == 25542640 {
		goto o
	}
	m.StepsLeft = c - 1
	Fn1062(m, cn)
	a = m.M
	c = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = 25837860
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1652)))
	if ix&4 == 0 {
		goto p
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b)+1664))
	co = iy - 4
	iz = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = iz - 1
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	if cp != 0 {
		goto p
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b)+1664))
	cq = iA - 4
	if cq == 25542640 {
		goto p
	}
	m.StepsLeft = c - 1
	Fn1062(m, cq)
	a = m.M
	c = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(b)+1584)) = 25837860
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1588)))
	if iB&4 == 0 {
		goto q
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+1600))
	cr = iC - 4
	iD = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = iD - 1
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	if cs != 0 {
		goto q
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)+1600))
	ct = iE - 4
	if ct == 25542640 {
		goto q
	}
	m.StepsLeft = c - 1
	Fn1062(m, ct)
	a = m.M
	c = m.StepsLeft
q:
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = 25837860
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1524)))
	if iF&4 == 0 {
		goto r
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	cu = iG - 4
	iH = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = iH - 1
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	if cv != 0 {
		goto r
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	cw = iI - 4
	if cw == 25542640 {
		goto r
	}
	m.StepsLeft = c - 1
	Fn1062(m, cw)
	a = m.M
	c = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = 25837860
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1460)))
	if iJ&4 == 0 {
		goto s
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b)+1472))
	cx = iK - 4
	iL = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = iL - 1
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	if cy != 0 {
		goto s
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+1472))
	cz = iM - 4
	if cz == 25542640 {
		goto s
	}
	m.StepsLeft = c - 1
	Fn1062(m, cz)
	a = m.M
	c = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = 25837860
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1396)))
	if iN&4 == 0 {
		goto t
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b)+1408))
	cA = iO - 4
	iP = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = iP - 1
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	if cB != 0 {
		goto t
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+1408))
	cC = iQ - 4
	if cC == 25542640 {
		goto t
	}
	m.StepsLeft = c - 1
	Fn1062(m, cC)
	a = m.M
	c = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(b)+1328)) = 25837860
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1332)))
	if iR&4 == 0 {
		goto u
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b)+1344))
	cD = iS - 4
	iT = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = iT - 1
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	if cE != 0 {
		goto u
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b)+1344))
	cF = iU - 4
	if cF == 25542640 {
		goto u
	}
	m.StepsLeft = c - 1
	Fn1062(m, cF)
	a = m.M
	c = m.StepsLeft
u:
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = 25837860
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1268)))
	if iV&4 == 0 {
		goto v
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b)+1280))
	cG = iW - 4
	iX = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = iX - 1
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH
	if cH != 0 {
		goto v
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b)+1280))
	cI = iY - 4
	if cI == 25542640 {
		goto v
	}
	m.StepsLeft = c - 1
	Fn1062(m, cI)
	a = m.M
	c = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(b)+1200)) = 25837860
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1204)))
	if iZ&4 == 0 {
		goto w
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+1216))
	cJ = i0 - 4
	i1 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = i1 - 1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	if cK != 0 {
		goto w
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+1216))
	cL = i2 - 4
	if cL == 25542640 {
		goto w
	}
	m.StepsLeft = c - 1
	Fn1062(m, cL)
	a = m.M
	c = m.StepsLeft
w:
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = 25837860
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1140)))
	if i3&4 == 0 {
		goto h
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+1152))
	cM = i4 - 4
	i5 = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = i5 - 1
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	if cN != 0 {
		goto h
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+1152))
	cO = i6 - 4
	if cO == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, cO)
	a = m.M
	c = m.StepsLeft
	goto h
bv:
	b6 = ib
	goto bw
bx:
	af = 8637602
	goto l
by:
	I = 8637602
	goto aG
bA:
	I = 8637602
	goto aG
bB:
	b9 = ac
	goto bC
bD:
	ca = aQ + 1
	goto bE
a6:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 5
	goto g
a7:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	b0 = H
	goto ay
a8:
	m.StepsLeft = c - 1
	Fn1062(m, aR)
	a = m.M
	c = m.StepsLeft
	goto a9
ba:
	cS = 0
	cT = cS
	aS = cS
	cU = cR
bF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(jb+aS)))
	cV = 0
	if base.B2i32(aT == cV)|base.B2i32(aT == 25542640) == cV {
		goto bG
	}
	aU = cU
bH:
	cW = cT + 1
	if cW < aU {
		cT = cW
		aS = aS + 4
		cU = aU
		goto bF
	}
	goto bb
bG:
	m.StepsLeft = c - 1
	Fn1062(m, aT)
	a = m.M
	c = m.StepsLeft
	jc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aU = jc
	goto bH
bc:
	h3 = 0
	je = m.G0
	q = je + -64
	m.G0 = q
	m.StepsLeft = c - 1
	Fn9575(m, q, l1, l7)
	a = m.M
	c = m.StepsLeft
	jf = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < jf {
		b1 = h3
		goto aH
	}
	jg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 2 <= uint32(jg) {
		goto bI
	}
	oK = *(*int64)(unsafe.Add(a, uint32(q)+56))
	b1 = oK
aH:
	aV = *(*int32)(unsafe.Add(a, uint32(q)+52))
	cY = 0
	if base.B2i32(aV == cY)|base.B2i32(aV == 25542640) == cY {
		goto bJ
	}
bK:
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 0 < cZ {
		goto bL
	}
bM:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if jj == 0 {
		goto aI
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if c5 == 25542640 {
		goto aI
	}
	m.StepsLeft = c - 1
	Fn1062(m, c5)
	a = m.M
	c = m.StepsLeft
aI:
	m.G0 = q - -64
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b1
	goto bd
bI:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	b1 = h3
	goto aH
bJ:
	m.StepsLeft = c - 1
	Fn1062(m, aV)
	a = m.M
	c = m.StepsLeft
	goto bK
bL:
	c0 = 0
	c1 = c0
	aW = c0
	c2 = cZ
bN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(jh+aW)))
	c3 = 0
	if base.B2i32(aX == c3)|base.B2i32(aX == 25542640) == c3 {
		goto bO
	}
	aY = c2
bP:
	c4 = c1 + 1
	if c4 < aY {
		c1 = c4
		aW = aW + 4
		c2 = aY
		goto bN
	}
	goto bM
bO:
	m.StepsLeft = c - 1
	Fn1062(m, aX)
	a = m.M
	c = m.StepsLeft
	ji = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = ji
	goto bP
be:
	m.StepsLeft = c - 1
	Fn9505(m, c6, c7, l7)
	a = m.M
	c = m.StepsLeft
	goto aE
bf:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	ag = 25883410
	goto aC
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jm
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = db
	de = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = de
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = de
	jp = *(*int32)(unsafe.Add(a, _consts[42]))
	ag = jp
	goto aC
bg:
	dc = *(*int32)(unsafe.Add(a, _consts[40]))
	if dc <= 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = dc
	goto bh
bi:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+1140))
	if 0 < dh {
		goto bQ
	}
	dn = dh
bR:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+1188))
	do = 0
	if base.B2i32(a2 == do)|base.B2i32(a2 == 25542640) == do {
		goto bS
	}
	a3 = dn
bT:
	if 0 < a3 {
		goto bU
	}
bV:
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1152)))
	if jx == 0 {
		goto aJ
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if du == 25542640 {
		goto aJ
	}
	m.StepsLeft = c - 1
	Fn1062(m, du)
	a = m.M
	c = m.StepsLeft
aJ:
	m.StepsLeft = c - 1
	u = Fn9638(m, b+1912, l0, 8505358, 8460640)
	a = m.M
	c = m.StepsLeft
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1844)) = uint16(k)
	l = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+1840)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+1780)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+1776)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+1716)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+1712)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+1652)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+1588)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+1584)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+1524)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+1460)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+1396)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+1332)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+1328)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+1268)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+1204)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+1200)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+1140)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = l
	jy = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1104)) = uint8(jy)
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = 25543456
	a7 = l0 + 4
	m.StepsLeft = c - 1
	Fn8478(m, b+1104, a7)
	a = m.M
	c = m.StepsLeft
	jz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if jA != 0 {
		goto bW
	}
	dv = jz
bX:
	m.StepsLeft = c - 1
	Fn9639(m, b+2096, b+1100, l2, dv, b+1136, l7)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = 25543456
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1104)))
	if jB != 2 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if K == 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dw = 0
	if base.B2i32(a8 == dw)|base.B2i32(a8 == 25542640) == dw {
		goto bY
	}
bZ:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dx = 0
	if base.B2i32(a9 == dx)|base.B2i32(a9 == 25542640) == dx {
		goto b0
	}
b1:
	if K == 25542640 {
		goto x
	}
	m.StepsLeft = c - 1
	Fn1062(m, K)
	a = m.M
	c = m.StepsLeft
x:
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1028)) = uint16(n)
	o = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+964)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+900)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+836)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+772)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+708)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+644)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+580)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+516)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+452)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+388)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+324)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = o
	jC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+288)) = uint8(jC)
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 25543456
	m.StepsLeft = c - 1
	Fn8478(m, b+288, a7)
	a = m.M
	c = m.StepsLeft
	jD = *(*int32)(unsafe.Add(a, uint32(u)+64))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if jE != 0 {
		goto b2
	}
	dy = jD
b3:
	m.StepsLeft = c - 1
	Fn9639(m, b+2032, b+284, l2, dy, b+320, l7)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 25543456
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if jF != 2 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if L == 0 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dz = 0
	if base.B2i32(ba == dz)|base.B2i32(ba == 25542640) == dz {
		goto b4
	}
b5:
	bb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dA = 0
	if base.B2i32(bb == dA)|base.B2i32(bb == 25542640) == dA {
		goto b6
	}
b7:
	if L == 25542640 {
		goto y
	}
	m.StepsLeft = c - 1
	Fn1062(m, L)
	a = m.M
	c = m.StepsLeft
y:
	jG = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+224)) = uint16(jG)
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 25837860
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+900)))
	if jH&1 == 0 {
		goto b8
	}
	dB = b + 2264
	m.StepsLeft = c - 1
	Fn9640(m, dB, 12893362528, l0, l2, l7)
	a = m.M
	c = m.StepsLeft
	bc = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+2176)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = 25837860
	m.StepsLeft = c - 1
	Fn8545(m, b+2168, dB, bc, bc, l7)
	a = m.M
	c = m.StepsLeft
	jJ = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < jJ {
		goto b9
	}
	A = b + 2396
	jK = 2
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(jK)
	*(*int32)(unsafe.Add(a, uint32(A))) = 25837860
	dC = 0
	m.StepsLeft = c - 1
	jL = Fn8750(m, A, b+320 - -64, dC)
	a = m.M
	c = m.StepsLeft
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if jM&1 == dC {
		goto aK
	}
	dD = 0
	m.StepsLeft = c - 1
	jN = Fn8750(m, jL, b+640, dD)
	a = m.M
	c = m.StepsLeft
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if jO&1 == dD {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 5
aK:
	jP = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+2468)) = uint16(jP)
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = 25837860
	ai = b + 2460
	dE = 0
	m.StepsLeft = c - 1
	Fn8545(m, ai, A, dE, 1, l7)
	a = m.M
	c = m.StepsLeft
	jQ = *(*int32)(unsafe.Add(a, uint32(l7)))
	if dE < jQ {
		goto ca
	}
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+8)))
	bd = base.I32_extend16_s(dF)
	dG = b + 2332
	if dF&17 != 0 {
		N = 0
		goto aL
	}
	if bd&2 != 0 {
		N = b + 2470
		goto aL
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	N = jR
aL:
	jS = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if bd < 0 {
		goto cb
	}
	O = bd >> 5
cc:
	dH = 0
	jT = m.G0
	be = jT - 16
	m.G0 = be
	if O == 0 {
		goto cd
	}
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	m.StepsLeft = c - 1
	bf = Fn8753(m, dG, O+(jV^-1))
	a = m.M
	c = m.StepsLeft
	if O < 2 {
		goto aM
	}
	bg = 1
ce:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dI = 1
	bh = bg + dI
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(N+bg<<(uint(dI)%32)))))
	if 257 <= uint32(aj) {
		goto cf
	}
	if aj < dH {
		goto cg
	}
ch:
	bi = bh
ci:
	if bi < O {
		bg = bi
		goto ce
	}
aM:
	m.G0 = be + 16
	jY = *(*int32)(unsafe.Add(a, uint32(b)+2340))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(b)+2336)))
	if ak < 0 {
		goto cj
	}
	dN = ak >> 5
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dN
	if ak&17 != 0 {
		s = 0
		goto aN
	}
	if ak&2 != 0 {
		s = b + 2338
		goto aN
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+2348))
	s = jZ
aN:
	dO = b + 216
	x = *(*int32)(unsafe.Add(a, uint32(dO)))
	if x <= 0 {
		T = s
		goto aO
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if uint32(P) <= 55295 {
		goto cl
	}
	if uint32(P) < 56320 {
		goto cm
	}
	dP = 0
cn:
	dQ = int32(uint32(P)>>4)&4094 + dP + 25653728
co:
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(dQ))))
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(j0<<3+P&31<<1)+uint32(_consts[43]))))
	if int32(1)<<(uint(j1)%32)&28672 == 0 {
		goto cp
	}
cq:
	bj = s
	bk = 0
cr:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if uint32(R) <= 55295 {
		goto cs
	}
	if uint32(R) < 56320 {
		goto ct
	}
	dU = 0
cu:
	dV = int32(uint32(R)>>4)&4094 + dU + 25653728
cv:
	j4 = int32(*(*uint16)(unsafe.Add(a, uint32(dV))))
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(j4<<3+R&31<<1)+uint32(_consts[43]))))
	if int32(1)<<(uint(j5)%32)&28672 == 0 {
		goto cw
	}
	d1 = bk + 1
	if x != d1 {
		bj = bj + 2
		bk = d1
		goto cr
	}
	bn = x
	d2 = x
cx:
	*(*int32)(unsafe.Add(a, uint32(dO))) = d2 - bn
	T = s + bn<<1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 25837860
	if T == 0 {
		goto cy
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if U < 0 {
		goto cz
	}
	if uint32(U) <= 1023 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = U
	d3 = 65512
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = T
	*(*uint16)(unsafe.Add(a, uint32(b)+156)) = uint16(d3)
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = U
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	d4 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(d4)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25837860
	B = b + 88
	d5 = 0
	m.StepsLeft = c - 1
	ka = Fn8749(m, B, 25884724, d5, 3)
	a = m.M
	c = m.StepsLeft
	V = b + 152
	*(*int32)(unsafe.Add(a, uint32(b)+2164)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2160)) = B
	v = b + 2168
	d6 = b + 2160
	bo = b + 220
	kb = m.G0
	bp = kb - 16
	m.G0 = bp
	kc = *(*int32)(unsafe.Add(a, uint32(l7)))
	if d5 < kc {
		goto z
	}
	if base.B2i32(d6 == 0)&1|0 != 0 {
		goto A
	}
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+8)))
	al = base.I32_extend16_s(d7)
	d8 = d7 & 17
	if d8 != 0 {
		bq = 0
		goto aQ
	}
	if al&2 != 0 {
		bq = b + 2178
		goto aQ
	}
	kd = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bq = kd
aQ:
	ke = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if al < 0 {
		goto cC
	}
	am = al >> 5
cD:
	if am != 0 {
		goto cE
	}
cF:
	if d8 != 0 {
		an = 0
		goto aR
	}
	if al&2 != 0 {
		an = b + 2178
		goto aR
	}
	kg = *(*int32)(unsafe.Add(a, uint32(v)+20))
	an = kg
aR:
	if am < 2 {
		goto z
	}
	br = 1
cG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d9 = 1
	ao = br + d9
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(an+br<<(uint(d9)%32)))))
	if uint32(bs) <= 255 {
		goto cH
	}
	ed = an + ao<<1
	ee = bs - 256
	m.StepsLeft = c - 1
	kk = Fn8749(m, bo, ed, 0, ee)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = ed
	ap = ee + ao
aS:
	if ap < am {
		br = ap
		goto cG
	}
z:
	m.G0 = bp + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = 25837860
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if kl&4 == 0 {
		goto B
	}
	km = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ef = km - 4
	kn = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = kn - 1
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	if eg != 0 {
		goto B
	}
	ko = *(*int32)(unsafe.Add(a, uint32(B)+16))
	eh = ko - 4
	if eh == 25542640 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn1062(m, eh)
	a = m.M
	c = m.StepsLeft
B:
	kp = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 25837860
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if kq&4 == 0 {
		goto C
	}
	kr = *(*int32)(unsafe.Add(a, uint32(V)+16))
	ei = kr - 4
	ks = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = ks - 1
	*(*int32)(unsafe.Add(a, uint32(ei))) = ej
	if ej != 0 {
		goto C
	}
	kt = *(*int32)(unsafe.Add(a, uint32(V)+16))
	ek = kt - 4
	if ek == 25542640 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn1062(m, ek)
	a = m.M
	c = m.StepsLeft
C:
	aq = b + 2332
	*(*int32)(unsafe.Add(a, uint32(aq))) = 25837860
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if ku&4 == 0 {
		goto D
	}
	kv = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	el = kv - 4
	kw = *(*int32)(unsafe.Add(a, uint32(el)))
	em = kw - 1
	*(*int32)(unsafe.Add(a, uint32(el))) = em
	if em != 0 {
		goto D
	}
	kx = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	en = kx - 4
	if en == 25542640 {
		goto D
	}
	m.StepsLeft = c - 1
	Fn1062(m, en)
	a = m.M
	c = m.StepsLeft
D:
	ar = b + 2460
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 25837860
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if ky&4 == 0 {
		goto E
	}
	kz = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	eo = kz - 4
	kA = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = kA - 1
	*(*int32)(unsafe.Add(a, uint32(eo))) = ep
	if ep != 0 {
		goto E
	}
	kB = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	eq = kB - 4
	if eq == 25542640 {
		goto E
	}
	m.StepsLeft = c - 1
	Fn1062(m, eq)
	a = m.M
	c = m.StepsLeft
E:
	as = b + 2396
	*(*int32)(unsafe.Add(a, uint32(as))) = 25837860
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if kC&4 == 0 {
		goto F
	}
	kD = *(*int32)(unsafe.Add(a, uint32(as)+16))
	er = kD - 4
	kE = *(*int32)(unsafe.Add(a, uint32(er)))
	es = kE - 1
	*(*int32)(unsafe.Add(a, uint32(er))) = es
	if es != 0 {
		goto F
	}
	kF = *(*int32)(unsafe.Add(a, uint32(as)+16))
	et = kF - 4
	if et == 25542640 {
		goto F
	}
	m.StepsLeft = c - 1
	Fn1062(m, et)
	a = m.M
	c = m.StepsLeft
F:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 25837860
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if kG&4 == 0 {
		goto G
	}
	kH = *(*int32)(unsafe.Add(a, uint32(v)+20))
	eu = kH - 4
	kI = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = kI - 1
	*(*int32)(unsafe.Add(a, uint32(eu))) = ev
	if ev != 0 {
		goto G
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ew = kJ - 4
	if ew == 25542640 {
		goto G
	}
	m.StepsLeft = c - 1
	Fn1062(m, ew)
	a = m.M
	c = m.StepsLeft
G:
	at = b + 2264
	*(*int32)(unsafe.Add(a, uint32(at))) = 25837860
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if kK&4 == 0 {
		goto H
	}
	kL = *(*int32)(unsafe.Add(a, uint32(at)+16))
	ex = kL - 4
	kM = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = kM - 1
	*(*int32)(unsafe.Add(a, uint32(ex))) = ey
	if ey != 0 {
		goto H
	}
	kN = *(*int32)(unsafe.Add(a, uint32(at)+16))
	ez = kN - 4
	if ez == 25542640 {
		goto H
	}
	m.StepsLeft = c - 1
	Fn1062(m, ez)
	a = m.M
	c = m.StepsLeft
H:
	if 0 < kp {
		goto a
	}
cI:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+228))
	eA = int32(*(*int16)(unsafe.Add(a, uint32(b)+224)))
	if eA < 0 {
		goto cJ
	}
	eB = eA >> 5
cK:
	if eB == 0 {
		goto cL
	}
	eC = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+156)) = uint16(eC)
	eD = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eD
	eE = 0
	m.StepsLeft = c - 1
	W = Fn8750(m, b+152, b+220, eE)
	a = m.M
	c = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(b)+2468)) = uint16(eC)
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = eD
	eF = 1
	m.StepsLeft = c - 1
	Fn8545(m, b+2460, W, eF, eF, l7)
	a = m.M
	c = m.StepsLeft
	kP = *(*int32)(unsafe.Add(a, uint32(l7)))
	if eE < kP {
		goto e
	}
	w = b + 2236
	eG = 0
	au = eG
	bu = b + 1136
	bv = eG
cM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kQ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+2400)) = uint16(kQ)
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = 25837860
	eH = 0
	m.StepsLeft = c - 1
	av = Fn8750(m, b+2396, bu, eH)
	a = m.M
	c = m.StepsLeft
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2400)))
	if eI&1 == eH {
		eL = eI
		goto aT
	}
	eJ = 0
	m.StepsLeft = c - 1
	kR = Fn8750(m, av, b+1456, eJ)
	a = m.M
	c = m.StepsLeft
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2400)))
	if eK&1 == eJ {
		eL = eK
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 5
b:
	*(*int32)(unsafe.Add(a, uint32(av))) = 25837860
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2400)))
	if lS&4 == 0 {
		goto e
	}
	lT = *(*int32)(unsafe.Add(a, uint32(b)+2412))
	fA = lT - 4
	lU = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = lU - 1
	*(*int32)(unsafe.Add(a, uint32(fA))) = fB
	if fB != 0 {
		goto e
	}
	lV = *(*int32)(unsafe.Add(a, uint32(b)+2412))
	fC = lV - 4
	if fC == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, fC)
	a = m.M
	c = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = 25837860
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2468)))
	if lW&4 == 0 {
		goto I
	}
	lX = *(*int32)(unsafe.Add(a, uint32(b)+2480))
	fD = lX - 4
	lY = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = lY - 1
	*(*int32)(unsafe.Add(a, uint32(fD))) = fE
	if fE != 0 {
		goto I
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+2480))
	fF = lZ - 4
	if fF == 25542640 {
		goto I
	}
	m.StepsLeft = c - 1
	Fn1062(m, fF)
	a = m.M
	c = m.StepsLeft
I:
	*(*int32)(unsafe.Add(a, uint32(W))) = 25837860
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	if l8&4 == 0 {
		goto i
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	fG = l9 - 4
	ma = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = ma - 1
	*(*int32)(unsafe.Add(a, uint32(fG))) = fH
	if fH != 0 {
		goto i
	}
	mb = *(*int32)(unsafe.Add(a, uint32(W)+16))
	fI = mb - 4
	if fI == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, fI)
	a = m.M
	c = m.StepsLeft
i:
	fJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+2464)) = uint8(fJ)
	bG = 25543456
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = bG
	fK = b + 2464
	m.StepsLeft = c - 1
	Fn8478(m, fK, a7)
	a = m.M
	c = m.StepsLeft
	g = b + 2168
	mc = m.G0
	f = mc - 112
	m.G0 = f
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(fJ)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bG
	m.StepsLeft = c - 1
	Fn8478(m, f+16, fK)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9644(m, f+48, f+12, 8460640, l7)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bG
	md = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if md != 2 {
		goto J
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if X == 0 {
		goto J
	}
	bH = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fL = 0
	if base.B2i32(bH == fL)|base.B2i32(bH == 25542640) == fL {
		goto cN
	}
cO:
	bI = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fM = 0
	if base.B2i32(bI == fM)|base.B2i32(bI == 25542640) == fM {
		goto cP
	}
cQ:
	if X == 25542640 {
		goto J
	}
	m.StepsLeft = c - 1
	Fn1062(m, X)
	a = m.M
	c = m.StepsLeft
J:
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+52)))
	fO = fN & 2
	fP = *(*int32)(unsafe.Add(a, uint32(f)+56))
	Y = base.I32_extend16_s(fN)
	fQ = Y >> 5
	if Y < 0 {
		goto cR
	}
	fR = fQ
cS:
	if fR != 1 {
		goto cT
	}
	me = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if fO != 0 {
		goto cU
	}
	fS = me
cV:
	mf = int32(*(*uint16)(unsafe.Add(a, uint32(fS))))
	switch mf - 48 {
	case 0:
		goto cW
	case 1:
		goto cX
	default:
	}
cT:
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	if fO != 0 {
		goto cY
	}
	oU = *(*int64)(unsafe.Add(a, uint32(f)+60))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = oU
	if 0 <= Y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = fP
j:
	m.G0 = f + 112
	mn = *(*int32)(unsafe.Add(a, uint32(l7)))
	aF = m.G0
	t = aF + -64
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+60)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fV = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if fV < 0 {
		goto cZ
	}
	fW = fV >> 5
c0:
	if fW == 0 {
		goto c1
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = bK
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 40
	*(*uint16)(unsafe.Add(a, uint32(t)+12)) = uint16(bK)
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aF + -51
	m.StepsLeft = c - 1
	fX = Fn8442(m, aF+-60, g, aF+-4)
	a = m.M
	c = m.StepsLeft
	mp = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if bK < mp {
		goto c2
	}
	mq = *(*int32)(unsafe.Add(a, uint32(fX)))
	aG = 7
	aH = 0
c3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aG <= aH {
		goto c4
	}
	bL = int32(uint32(aG+aH) >> 1)
	fY = *(*int32)(unsafe.Add(a, uint32(bL<<2)+uint32(_consts[41])))
	m.StepsLeft = c - 1
	aI = Fn1015(m, mq, fY)
	a = m.M
	c = m.StepsLeft
	mr = base.B2i32(0 < aI)
	if 0 < aI {
		goto c5
	}
	fZ = bL
c6:
	if 0 < aI {
		goto c7
	}
	f0 = aH
c8:
	if aI != 0 {
		aG = fZ
		aH = f0
		goto c3
	}
	Z = fY
aU:
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	if ms == 0 {
		aJ = Z
		goto K
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(fX)))
	if f1 == 25542640 {
		aJ = Z
		goto K
	}
	m.StepsLeft = c - 1
	Fn1062(m, f1)
	a = m.M
	c = m.StepsLeft
	aJ = Z
K:
	m.G0 = t - -64
	*(*int32)(unsafe.Add(a, uint32(l6)+784)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = 25837860
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2172)))
	if mt&4 == 0 {
		goto L
	}
	mu = *(*int32)(unsafe.Add(a, uint32(b)+2184))
	f2 = mu - 4
	mv = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = mv - 1
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3
	if f3 != 0 {
		goto L
	}
	mw = *(*int32)(unsafe.Add(a, uint32(b)+2184))
	f4 = mw - 4
	if f4 == 25542640 {
		goto L
	}
	m.StepsLeft = c - 1
	Fn1062(m, f4)
	a = m.M
	c = m.StepsLeft
L:
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = 25543456
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2464)))
	if mx != 2 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+2488))
	if aa == 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	f5 = 0
	if base.B2i32(bM == f5)|base.B2i32(bM == 25542640) == f5 {
		goto c9
	}
da:
	bN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	f6 = 0
	if base.B2i32(bN == f6)|base.B2i32(bN == 25542640) == f6 {
		goto db
	}
dc:
	if aa == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, aa)
	a = m.M
	c = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 25837860
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if mW&4 == 0 {
		goto M
	}
	mX = *(*int32)(unsafe.Add(a, uint32(b)+236))
	gq = mX - 4
	mY = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = mY - 1
	*(*int32)(unsafe.Add(a, uint32(gq))) = gr
	if gr != 0 {
		goto M
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	gs = mZ - 4
	if gs == 25542640 {
		goto M
	}
	m.StepsLeft = c - 1
	Fn1062(m, gs)
	a = m.M
	c = m.StepsLeft
M:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = 25837860
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1028)))
	if m0&4 == 0 {
		goto N
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+1040))
	gt = m1 - 4
	m2 = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = m2 - 1
	*(*int32)(unsafe.Add(a, uint32(gt))) = gu
	if gu != 0 {
		goto N
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+1040))
	gv = m3 - 4
	if gv == 25542640 {
		goto N
	}
	m.StepsLeft = c - 1
	Fn1062(m, gv)
	a = m.M
	c = m.StepsLeft
N:
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = 25837860
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+964)))
	if m4&4 == 0 {
		goto O
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+976))
	gw = m5 - 4
	m6 = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = m6 - 1
	*(*int32)(unsafe.Add(a, uint32(gw))) = gx
	if gx != 0 {
		goto O
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+976))
	gy = m7 - 4
	if gy == 25542640 {
		goto O
	}
	m.StepsLeft = c - 1
	Fn1062(m, gy)
	a = m.M
	c = m.StepsLeft
O:
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = 25837860
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+900)))
	if m8&4 == 0 {
		goto P
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+912))
	gz = m9 - 4
	na = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = na - 1
	*(*int32)(unsafe.Add(a, uint32(gz))) = gA
	if gA != 0 {
		goto P
	}
	nb = *(*int32)(unsafe.Add(a, uint32(b)+912))
	gB = nb - 4
	if gB == 25542640 {
		goto P
	}
	m.StepsLeft = c - 1
	Fn1062(m, gB)
	a = m.M
	c = m.StepsLeft
P:
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = 25837860
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+836)))
	if nc&4 == 0 {
		goto Q
	}
	nd = *(*int32)(unsafe.Add(a, uint32(b)+848))
	gC = nd - 4
	ne = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = ne - 1
	*(*int32)(unsafe.Add(a, uint32(gC))) = gD
	if gD != 0 {
		goto Q
	}
	nf = *(*int32)(unsafe.Add(a, uint32(b)+848))
	gE = nf - 4
	if gE == 25542640 {
		goto Q
	}
	m.StepsLeft = c - 1
	Fn1062(m, gE)
	a = m.M
	c = m.StepsLeft
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = 25837860
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(b)+772)))
	if ng&4 == 0 {
		goto R
	}
	nh = *(*int32)(unsafe.Add(a, uint32(b)+784))
	gF = nh - 4
	ni = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = ni - 1
	*(*int32)(unsafe.Add(a, uint32(gF))) = gG
	if gG != 0 {
		goto R
	}
	nj = *(*int32)(unsafe.Add(a, uint32(b)+784))
	gH = nj - 4
	if gH == 25542640 {
		goto R
	}
	m.StepsLeft = c - 1
	Fn1062(m, gH)
	a = m.M
	c = m.StepsLeft
R:
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = 25837860
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+708)))
	if nk&4 == 0 {
		goto S
	}
	nl = *(*int32)(unsafe.Add(a, uint32(b)+720))
	gI = nl - 4
	nm = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = nm - 1
	*(*int32)(unsafe.Add(a, uint32(gI))) = gJ
	if gJ != 0 {
		goto S
	}
	nn = *(*int32)(unsafe.Add(a, uint32(b)+720))
	gK = nn - 4
	if gK == 25542640 {
		goto S
	}
	m.StepsLeft = c - 1
	Fn1062(m, gK)
	a = m.M
	c = m.StepsLeft
S:
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = 25837860
	no = int32(*(*uint8)(unsafe.Add(a, uint32(b)+644)))
	if no&4 == 0 {
		goto T
	}
	np = *(*int32)(unsafe.Add(a, uint32(b)+656))
	gL = np - 4
	nq = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = nq - 1
	*(*int32)(unsafe.Add(a, uint32(gL))) = gM
	if gM != 0 {
		goto T
	}
	nr = *(*int32)(unsafe.Add(a, uint32(b)+656))
	gN = nr - 4
	if gN == 25542640 {
		goto T
	}
	m.StepsLeft = c - 1
	Fn1062(m, gN)
	a = m.M
	c = m.StepsLeft
T:
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 25837860
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(b)+580)))
	if ns&4 == 0 {
		goto U
	}
	nt = *(*int32)(unsafe.Add(a, uint32(b)+592))
	gO = nt - 4
	nu = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = nu - 1
	*(*int32)(unsafe.Add(a, uint32(gO))) = gP
	if gP != 0 {
		goto U
	}
	nv = *(*int32)(unsafe.Add(a, uint32(b)+592))
	gQ = nv - 4
	if gQ == 25542640 {
		goto U
	}
	m.StepsLeft = c - 1
	Fn1062(m, gQ)
	a = m.M
	c = m.StepsLeft
U:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 25837860
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+516)))
	if nw&4 == 0 {
		goto V
	}
	nx = *(*int32)(unsafe.Add(a, uint32(b)+528))
	gR = nx - 4
	ny = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = ny - 1
	*(*int32)(unsafe.Add(a, uint32(gR))) = gS
	if gS != 0 {
		goto V
	}
	nz = *(*int32)(unsafe.Add(a, uint32(b)+528))
	gT = nz - 4
	if gT == 25542640 {
		goto V
	}
	m.StepsLeft = c - 1
	Fn1062(m, gT)
	a = m.M
	c = m.StepsLeft
V:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 25837860
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+452)))
	if nA&4 == 0 {
		goto W
	}
	nB = *(*int32)(unsafe.Add(a, uint32(b)+464))
	gU = nB - 4
	nC = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = nC - 1
	*(*int32)(unsafe.Add(a, uint32(gU))) = gV
	if gV != 0 {
		goto W
	}
	nD = *(*int32)(unsafe.Add(a, uint32(b)+464))
	gW = nD - 4
	if gW == 25542640 {
		goto W
	}
	m.StepsLeft = c - 1
	Fn1062(m, gW)
	a = m.M
	c = m.StepsLeft
W:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 25837860
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+388)))
	if nE&4 == 0 {
		goto X
	}
	nF = *(*int32)(unsafe.Add(a, uint32(b)+400))
	gX = nF - 4
	nG = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = nG - 1
	*(*int32)(unsafe.Add(a, uint32(gX))) = gY
	if gY != 0 {
		goto X
	}
	nH = *(*int32)(unsafe.Add(a, uint32(b)+400))
	gZ = nH - 4
	if gZ == 25542640 {
		goto X
	}
	m.StepsLeft = c - 1
	Fn1062(m, gZ)
	a = m.M
	c = m.StepsLeft
X:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 25837860
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+324)))
	if nI&4 == 0 {
		goto Y
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	g0 = nJ - 4
	nK = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = nK - 1
	*(*int32)(unsafe.Add(a, uint32(g0))) = g1
	if g1 != 0 {
		goto Y
	}
	nL = *(*int32)(unsafe.Add(a, uint32(b)+336))
	g2 = nL - 4
	if g2 == 25542640 {
		goto Y
	}
	m.StepsLeft = c - 1
	Fn1062(m, g2)
	a = m.M
	c = m.StepsLeft
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+1840)) = 25837860
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1844)))
	if nM&4 == 0 {
		goto Z
	}
	nN = *(*int32)(unsafe.Add(a, uint32(b)+1856))
	g3 = nN - 4
	nO = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = nO - 1
	*(*int32)(unsafe.Add(a, uint32(g3))) = g4
	if g4 != 0 {
		goto Z
	}
	nP = *(*int32)(unsafe.Add(a, uint32(b)+1856))
	g5 = nP - 4
	if g5 == 25542640 {
		goto Z
	}
	m.StepsLeft = c - 1
	Fn1062(m, g5)
	a = m.M
	c = m.StepsLeft
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+1776)) = 25837860
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1780)))
	if nQ&4 == 0 {
		goto aa
	}
	nR = *(*int32)(unsafe.Add(a, uint32(b)+1792))
	g6 = nR - 4
	nS = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = nS - 1
	*(*int32)(unsafe.Add(a, uint32(g6))) = g7
	if g7 != 0 {
		goto aa
	}
	nT = *(*int32)(unsafe.Add(a, uint32(b)+1792))
	g8 = nT - 4
	if g8 == 25542640 {
		goto aa
	}
	m.StepsLeft = c - 1
	Fn1062(m, g8)
	a = m.M
	c = m.StepsLeft
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+1712)) = 25837860
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1716)))
	if nU&4 == 0 {
		goto ab
	}
	nV = *(*int32)(unsafe.Add(a, uint32(b)+1728))
	g9 = nV - 4
	nW = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = nW - 1
	*(*int32)(unsafe.Add(a, uint32(g9))) = ha
	if ha != 0 {
		goto ab
	}
	nX = *(*int32)(unsafe.Add(a, uint32(b)+1728))
	hb = nX - 4
	if hb == 25542640 {
		goto ab
	}
	m.StepsLeft = c - 1
	Fn1062(m, hb)
	a = m.M
	c = m.StepsLeft
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = 25837860
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1652)))
	if nY&4 == 0 {
		goto ac
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+1664))
	hc = nZ - 4
	n0 = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = n0 - 1
	*(*int32)(unsafe.Add(a, uint32(hc))) = hd
	if hd != 0 {
		goto ac
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+1664))
	he = n1 - 4
	if he == 25542640 {
		goto ac
	}
	m.StepsLeft = c - 1
	Fn1062(m, he)
	a = m.M
	c = m.StepsLeft
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+1584)) = 25837860
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1588)))
	if n2&4 == 0 {
		goto ad
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+1600))
	hf = n3 - 4
	n4 = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = n4 - 1
	*(*int32)(unsafe.Add(a, uint32(hf))) = hg
	if hg != 0 {
		goto ad
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+1600))
	hh = n5 - 4
	if hh == 25542640 {
		goto ad
	}
	m.StepsLeft = c - 1
	Fn1062(m, hh)
	a = m.M
	c = m.StepsLeft
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = 25837860
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1524)))
	if n6&4 == 0 {
		goto ae
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	hi = n7 - 4
	n8 = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = n8 - 1
	*(*int32)(unsafe.Add(a, uint32(hi))) = hj
	if hj != 0 {
		goto ae
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	hk = n9 - 4
	if hk == 25542640 {
		goto ae
	}
	m.StepsLeft = c - 1
	Fn1062(m, hk)
	a = m.M
	c = m.StepsLeft
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = 25837860
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1460)))
	if oa&4 == 0 {
		goto af
	}
	ob = *(*int32)(unsafe.Add(a, uint32(b)+1472))
	hl = ob - 4
	oc = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = oc - 1
	*(*int32)(unsafe.Add(a, uint32(hl))) = hm
	if hm != 0 {
		goto af
	}
	od = *(*int32)(unsafe.Add(a, uint32(b)+1472))
	hn = od - 4
	if hn == 25542640 {
		goto af
	}
	m.StepsLeft = c - 1
	Fn1062(m, hn)
	a = m.M
	c = m.StepsLeft
af:
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = 25837860
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1396)))
	if oe&4 == 0 {
		goto ag
	}
	of = *(*int32)(unsafe.Add(a, uint32(b)+1408))
	ho = of - 4
	og = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = og - 1
	*(*int32)(unsafe.Add(a, uint32(ho))) = hp
	if hp != 0 {
		goto ag
	}
	oh = *(*int32)(unsafe.Add(a, uint32(b)+1408))
	hq = oh - 4
	if hq == 25542640 {
		goto ag
	}
	m.StepsLeft = c - 1
	Fn1062(m, hq)
	a = m.M
	c = m.StepsLeft
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+1328)) = 25837860
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1332)))
	if oi&4 == 0 {
		goto ah
	}
	oj = *(*int32)(unsafe.Add(a, uint32(b)+1344))
	hr = oj - 4
	ok = *(*int32)(unsafe.Add(a, uint32(hr)))
	hs = ok - 1
	*(*int32)(unsafe.Add(a, uint32(hr))) = hs
	if hs != 0 {
		goto ah
	}
	ol = *(*int32)(unsafe.Add(a, uint32(b)+1344))
	ht = ol - 4
	if ht == 25542640 {
		goto ah
	}
	m.StepsLeft = c - 1
	Fn1062(m, ht)
	a = m.M
	c = m.StepsLeft
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = 25837860
	om = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1268)))
	if om&4 == 0 {
		goto ai
	}
	on = *(*int32)(unsafe.Add(a, uint32(b)+1280))
	hu = on - 4
	oo = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = oo - 1
	*(*int32)(unsafe.Add(a, uint32(hu))) = hv
	if hv != 0 {
		goto ai
	}
	op = *(*int32)(unsafe.Add(a, uint32(b)+1280))
	hw = op - 4
	if hw == 25542640 {
		goto ai
	}
	m.StepsLeft = c - 1
	Fn1062(m, hw)
	a = m.M
	c = m.StepsLeft
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+1200)) = 25837860
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1204)))
	if oq&4 == 0 {
		goto aj
	}
	or = *(*int32)(unsafe.Add(a, uint32(b)+1216))
	hx = or - 4
	os = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = os - 1
	*(*int32)(unsafe.Add(a, uint32(hx))) = hy
	if hy != 0 {
		goto aj
	}
	ot = *(*int32)(unsafe.Add(a, uint32(b)+1216))
	hz = ot - 4
	if hz == 25542640 {
		goto aj
	}
	m.StepsLeft = c - 1
	Fn1062(m, hz)
	a = m.M
	c = m.StepsLeft
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = 25837860
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1140)))
	if ou&4 == 0 {
		goto ak
	}
	ov = *(*int32)(unsafe.Add(a, uint32(b)+1152))
	hA = ov - 4
	ow = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = ow - 1
	*(*int32)(unsafe.Add(a, uint32(hA))) = hB
	if hB != 0 {
		goto ak
	}
	ox = *(*int32)(unsafe.Add(a, uint32(b)+1152))
	hC = ox - 4
	if hC == 25542640 {
		goto ak
	}
	m.StepsLeft = c - 1
	Fn1062(m, hC)
	a = m.M
	c = m.StepsLeft
ak:
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(u)+72)))
	if oy == 0 {
		goto aV
	}
	hD = *(*int32)(unsafe.Add(a, uint32(u)+64))
	if hD == 25542640 {
		goto aV
	}
	m.StepsLeft = c - 1
	Fn1062(m, hD)
	a = m.M
	c = m.StepsLeft
aV:
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if oz == 0 {
		goto c
	}
	hE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hE == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, hE)
	a = m.M
	c = m.StepsLeft
	goto c
bQ:
	a0 = 0
	di = 0
dd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	a1 = *(*int32)(unsafe.Add(a, uint32(js+a0)))
	dj = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if dj <= 0 {
		goto de
	}
	dk = b + 2096
df:
	m.StepsLeft = c - 1
	jt = Fn9564(m, dk, a1, l7)
	a = m.M
	c = m.StepsLeft
	dl = di + 1
	dm = *(*int32)(unsafe.Add(a, uint32(b)+1140))
	if dl < dm {
		a0 = a0 + 4
		di = dl
		goto dd
	}
	dn = dm
	goto bR
de:
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = 0 - dj
	dk = b + 2032
	goto df
bS:
	m.StepsLeft = c - 1
	Fn1062(m, a2)
	a = m.M
	c = m.StepsLeft
	ju = *(*int32)(unsafe.Add(a, uint32(b)+1140))
	a3 = ju
	goto bT
bU:
	dp = 0
	a4 = dp
	dq = a3
	dr = dp
dg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	a5 = *(*int32)(unsafe.Add(a, uint32(jv+a4)))
	ds = 0
	if base.B2i32(a5 == ds)|base.B2i32(a5 == 25542640) == ds {
		goto dh
	}
	a6 = dq
di:
	dt = dr + 1
	if dt < a6 {
		a4 = a4 + 4
		dq = a6
		dr = dt
		goto dg
	}
	goto bV
dh:
	m.StepsLeft = c - 1
	Fn1062(m, a5)
	a = m.M
	c = m.StepsLeft
	jw = *(*int32)(unsafe.Add(a, uint32(b)+1140))
	a6 = jw
	goto di
bW:
	dv = l3
	goto bX
bY:
	m.StepsLeft = c - 1
	Fn1062(m, a8)
	a = m.M
	c = m.StepsLeft
	goto bZ
b0:
	m.StepsLeft = c - 1
	Fn1062(m, a9)
	a = m.M
	c = m.StepsLeft
	goto b1
b2:
	dy = l3
	goto b3
b4:
	m.StepsLeft = c - 1
	Fn1062(m, ba)
	a = m.M
	c = m.StepsLeft
	goto b5
b6:
	m.StepsLeft = c - 1
	Fn1062(m, bb)
	a = m.M
	c = m.StepsLeft
	goto b7
ca:
	aK = b + 2460
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 25837860
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+8)))
	if mG&4 == 0 {
		goto al
	}
	mH = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	gd = mH - 4
	mI = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = mI - 1
	*(*int32)(unsafe.Add(a, uint32(gd))) = ge
	if ge != 0 {
		goto al
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	gf = mJ - 4
	if gf == 25542640 {
		goto al
	}
	m.StepsLeft = c - 1
	Fn1062(m, gf)
	a = m.M
	c = m.StepsLeft
al:
	aL = b + 2396
	*(*int32)(unsafe.Add(a, uint32(aL))) = 25837860
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	if mK&4 == 0 {
		goto am
	}
	mL = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	gg = mL - 4
	mM = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = mM - 1
	*(*int32)(unsafe.Add(a, uint32(gg))) = gh
	if gh != 0 {
		goto am
	}
	mN = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	gi = mN - 4
	if gi == 25542640 {
		goto am
	}
	m.StepsLeft = c - 1
	Fn1062(m, gi)
	a = m.M
	c = m.StepsLeft
am:
	aM = b + 2168
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 25837860
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if mO&4 == 0 {
		goto an
	}
	mP = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	gj = mP - 4
	mQ = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = mQ - 1
	*(*int32)(unsafe.Add(a, uint32(gj))) = gk
	if gk != 0 {
		goto an
	}
	mR = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	gl = mR - 4
	if gl == 25542640 {
		goto an
	}
	m.StepsLeft = c - 1
	Fn1062(m, gl)
	a = m.M
	c = m.StepsLeft
an:
	aN = b + 2264
	*(*int32)(unsafe.Add(a, uint32(aN))) = 25837860
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+4)))
	if mS&4 == 0 {
		goto ao
	}
	mT = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	gm = mT - 4
	mU = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = mU - 1
	*(*int32)(unsafe.Add(a, uint32(gm))) = gn
	if gn != 0 {
		goto ao
	}
	mV = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	gp = mV - 4
	if gp == 25542640 {
		goto ao
	}
	m.StepsLeft = c - 1
	Fn1062(m, gp)
	a = m.M
	c = m.StepsLeft
ao:
	goto a
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = 25837860
	my = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2176)))
	if my&4 == 0 {
		goto ap
	}
	mz = *(*int32)(unsafe.Add(a, uint32(b)+2188))
	f7 = mz - 4
	mA = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = mA - 1
	*(*int32)(unsafe.Add(a, uint32(f7))) = f8
	if f8 != 0 {
		goto ap
	}
	mB = *(*int32)(unsafe.Add(a, uint32(b)+2188))
	f9 = mB - 4
	if f9 == 25542640 {
		goto ap
	}
	m.StepsLeft = c - 1
	Fn1062(m, f9)
	a = m.M
	c = m.StepsLeft
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = 25837860
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2268)))
	if mC&4 == 0 {
		goto a
	}
	mD = *(*int32)(unsafe.Add(a, uint32(b)+2280))
	ga = mD - 4
	mE = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = mE - 1
	*(*int32)(unsafe.Add(a, uint32(ga))) = gb
	if gb != 0 {
		goto a
	}
	mF = *(*int32)(unsafe.Add(a, uint32(b)+2280))
	gc = mF - 4
	if gc == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, gc)
	a = m.M
	c = m.StepsLeft
	goto a
b8:
	m.StepsLeft = c - 1
	jI = Fn8750(m, b+220, b+896, 0)
	a = m.M
	c = m.StepsLeft
	goto cI
cb:
	O = jS
	goto cc
cd:
	m.StepsLeft = c - 1
	jU = Fn8753(m, dG, -1)
	a = m.M
	c = m.StepsLeft
	goto aM
cf:
	dJ = N + bh<<1
	dK = aj - 256
	m.StepsLeft = c - 1
	jW = Fn8749(m, bf, dJ, 0, dK)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = dJ
	bi = dK + bh
	goto ci
cg:
	jX = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	dL = int32(*(*int16)(unsafe.Add(a, uint32(bf)+4)))
	if dL < 0 {
		goto dj
	}
	dM = dL >> 5
dk:
	*(*int32)(unsafe.Add(a, uint32(dH+aj<<2))) = dM
	goto ch
dj:
	dM = jX
	goto dk
cj:
	dN = jY
	goto ck
cl:
	dQ = int32(uint32(P)>>4)&4094 + 25653728
	goto co
cm:
	dP = 640
	goto cn
cp:
	dR = 1
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(s+x<<(uint(dR)%32)-2))))
	if uint32(Q) <= 55295 {
		goto dl
	}
	if uint32(Q) < 56320 {
		goto dm
	}
	dS = 0
dn:
	dT = int32(uint32(Q)>>4)&4094 + dS + 25653728
do:
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	j3 = int32(*(*uint16)(unsafe.Add(a, uint32(j2<<3+Q&31<<1)+uint32(_consts[43]))))
	if dR<<(uint(j3)%32)&28672 == 0 {
		T = s
		goto aO
	}
	goto cq
dl:
	dT = int32(uint32(Q)>>4)&4094 + 25653728
	goto do
dm:
	dS = 640
	goto dn
cs:
	dV = int32(uint32(R)>>4)&4094 + 25653728
	goto cv
ct:
	dU = 640
	goto cu
cw:
	dW = 1
	bl = x<<(uint(dW)%32) + s - 2
	dX = x + dW
dp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if uint32(S) <= 55295 {
		goto dq
	}
	if uint32(S) < 56320 {
		goto dr
	}
	dY = 0
ds:
	dZ = int32(uint32(S)>>4)&4094 + dY + 25653728
dt:
	bm = 1
	d0 = dX - bm
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(dZ))))
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(j6<<3+S&31<<(uint(bm)%32))+uint32(_consts[43]))))
	if bm<<(uint(j7)%32)&28672 != 0 {
		bl = bl - 2
		dX = d0
		goto dp
	}
	bn = bk
	d2 = d0
	goto cx
dq:
	dZ = int32(uint32(S)>>4)&4094 + 25653728
	goto dt
dr:
	dY = 640
	goto ds
cy:
	j8 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+156)) = uint16(j8)
	goto aP
cz:
	j9 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+156)) = uint16(j9)
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 0
	goto aP
cA:
	d3 = U<<5 | 8
	goto cB
A:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto z
cC:
	am = ke
	goto cD
cE:
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if uint32(d4) < uint32(kf) {
		goto A
	}
	goto cF
cH:
	C = *(*int32)(unsafe.Add(a, uint32(d6+bs<<2)))
	if base.B2i32(C == 0)|base.B2i32(C == bo) != 0 {
		goto A
	}
	kh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bt = int32(*(*int16)(unsafe.Add(a, uint32(C)+4)))
	if bt < 0 {
		goto du
	}
	D = bt >> 5
dv:
	if D == 0 {
		ap = ao
		goto aS
	}
	ki = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bt&2 != 0 {
		goto dw
	}
	ea = ki
dx:
	eb = 0
	if eb < D {
		goto dy
	}
	ec = eb
dz:
	m.StepsLeft = c - 1
	kj = Fn8749(m, bo, ea, D>>31&D, ec)
	a = m.M
	c = m.StepsLeft
	ap = ao
	goto aS
du:
	D = kh
	goto dv
dw:
	ea = C + 6
	goto dx
dy:
	ec = D
	goto dz
cJ:
	eB = kO
	goto cK
cL:
	m.StepsLeft = c - 1
	Fn9636(m, l6, b+1136, 43, l7)
	a = m.M
	c = m.StepsLeft
	goto i
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = 25837860
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2272)))
	if lK&4 == 0 {
		goto aq
	}
	lL = *(*int32)(unsafe.Add(a, uint32(b)+2284))
	fu = lL - 4
	lM = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = lM - 1
	*(*int32)(unsafe.Add(a, uint32(fu))) = fv
	if fv != 0 {
		goto aq
	}
	lN = *(*int32)(unsafe.Add(a, uint32(b)+2284))
	fw = lN - 4
	if fw == 25542640 {
		goto aq
	}
	m.StepsLeft = c - 1
	Fn1062(m, fw)
	a = m.M
	c = m.StepsLeft
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = 25837860
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2336)))
	if lO&4 == 0 {
		goto b
	}
	lP = *(*int32)(unsafe.Add(a, uint32(b)+2348))
	fx = lP - 4
	lQ = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = lQ - 1
	*(*int32)(unsafe.Add(a, uint32(fx))) = fy
	if fy != 0 {
		goto b
	}
	lR = *(*int32)(unsafe.Add(a, uint32(b)+2348))
	fz = lR - 4
	if fz == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, fz)
	a = m.M
	c = m.StepsLeft
	goto b
dB:
	*(*int32)(unsafe.Add(a, uint32(ax))) = 25837860
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2336)))
	if lG&4 == 0 {
		goto b
	}
	lH = *(*int32)(unsafe.Add(a, uint32(b)+2348))
	fr = lH - 4
	lI = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = lI - 1
	*(*int32)(unsafe.Add(a, uint32(fr))) = fs
	if fs != 0 {
		goto b
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+2348))
	ft = lJ - 4
	if ft == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, ft)
	a = m.M
	c = m.StepsLeft
	goto b
aT:
	kS = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < kS {
		goto b
	}
	kT = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+2336)) = uint16(kT)
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = 25837860
	kU = *(*int32)(unsafe.Add(a, uint32(b)+2404))
	eM = base.I32_extend16_s(eL)
	if eM < 0 {
		goto dC
	}
	eN = eM >> 5
dD:
	if eN == 0 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = av
	aw = b + 2460
	eO = b + 2168
	ax = b + 2332
	kW = m.G0
	bw = kW - 16
	m.G0 = bw
	kX = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < kX {
		goto ar
	}
	if base.B2i32(eO == 0)&1|0 != 0 {
		goto as
	}
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+8)))
	ay = base.I32_extend16_s(eP)
	eQ = eP & 17
	if eQ != 0 {
		bx = 0
		goto aW
	}
	if ay&2 != 0 {
		bx = b + 2470
		goto aW
	}
	kY = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	bx = kY
aW:
	kZ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if ay < 0 {
		goto dF
	}
	az = ay >> 5
dG:
	if az != 0 {
		goto dH
	}
dI:
	if eQ != 0 {
		aA = 0
		goto aX
	}
	if ay&2 != 0 {
		aA = b + 2470
		goto aX
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	aA = k1
aX:
	if az < 2 {
		goto ar
	}
	by = 1
dJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eR = 1
	aB = by + eR
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aA+by<<(uint(eR)%32)))))
	if uint32(bz) <= 255 {
		goto dK
	}
	eV = aA + aB<<1
	eW = bz - 256
	m.StepsLeft = c - 1
	k5 = Fn8749(m, ax, eV, 0, eW)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = eV
	aC = eW + aB
aY:
	if aC < az {
		by = aC
		goto dJ
	}
ar:
	m.G0 = bw + 16
	k6 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < k6 {
		goto dB
	}
dL:
	k7 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+2272)) = uint16(k7)
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = 25837860
	eX = 0
	m.StepsLeft = c - 1
	Fn8545(m, b+2264, b+2332, eX, 1, l7)
	a = m.M
	c = m.StepsLeft
	k8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if eX < k8 {
		goto dA
	}
	eY = 2
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l6 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	oL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = oL
	e = b + 2168
	k9 = 43
	eZ = b + 8
	aD = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(eY)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(e))) = 25886640
	m.StepsLeft = c - 1
	la = Fn8750(m, b+2172, b+2268, aD)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = aD
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = -4294967296
	*(*uint8)(unsafe.Add(a, uint32(e)+69)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(e)+68)) = uint8(k9)
	oM = *(*int64)(unsafe.Add(a, uint32(eZ)))
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = oM
	lb = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = lb
	y = int32(*(*int16)(unsafe.Add(a, uint32(e)+8)))
	if y&17 != 0 {
		bB = aD
		goto aZ
	}
	if y&2 != 0 {
		bB = b + 2178
		goto aZ
	}
	lc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bB = lc
aZ:
	e0 = 65279
	ld = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y < 0 {
		goto dM
	}
	G = y >> 5
dN:
	if G == 0 {
		bC = e0
		goto a0
	}
	le = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	if le != 0 {
		goto dO
	}
	if G == 1 {
		bC = e0
		goto a0
	}
	lf = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if y&2 != 0 {
		goto dP
	}
	e1 = lf
dQ:
	lg = int32(*(*uint16)(unsafe.Add(a, uint32(e1)+2)))
	bC = lg - 256
a0:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = bC
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 0
at:
	h = l6 + bv
	e8 = h + 16
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	if lk&4 == 0 {
		goto au
	}
	e9 = h + 28
	ll = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = ll - 4
	lm = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = lm - 1
	*(*int32)(unsafe.Add(a, uint32(fa))) = fb
	if fb != 0 {
		goto au
	}
	ln = *(*int32)(unsafe.Add(a, uint32(e9)))
	fc = ln - 4
	if fc == 25542640 {
		goto au
	}
	m.StepsLeft = c - 1
	Fn1062(m, fc)
	a = m.M
	c = m.StepsLeft
au:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2176)))
	*(*uint16)(unsafe.Add(a, uint32(e8))) = uint16(bE)
	bF = base.I32_extend16_s(bE)
	if bE&2 != 0 {
		goto dR
	}
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(h+24))) = oQ
	if bF < 0 {
		goto dS
	}
dT:
	lt = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(h+100))) = lt
	oR = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(h+92))) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(h+84))) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(h+76))) = oT
k:
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = 25837860
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2272)))
	if lu&4 == 0 {
		goto av
	}
	lv = *(*int32)(unsafe.Add(a, uint32(b)+2284))
	fh = lv - 4
	lw = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = lw - 1
	*(*int32)(unsafe.Add(a, uint32(fh))) = fi
	if fi != 0 {
		goto av
	}
	lx = *(*int32)(unsafe.Add(a, uint32(b)+2284))
	fj = lx - 4
	if fj == 25542640 {
		goto av
	}
	m.StepsLeft = c - 1
	Fn1062(m, fj)
	a = m.M
	c = m.StepsLeft
av:
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = 25837860
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2336)))
	if ly&4 == 0 {
		goto aw
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b)+2348))
	fk = lz - 4
	lA = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = lA - 1
	*(*int32)(unsafe.Add(a, uint32(fk))) = fl
	if fl != 0 {
		goto aw
	}
	lB = *(*int32)(unsafe.Add(a, uint32(b)+2348))
	fm = lB - 4
	if fm == 25542640 {
		goto aw
	}
	m.StepsLeft = c - 1
	Fn1062(m, fm)
	a = m.M
	c = m.StepsLeft
aw:
	*(*int32)(unsafe.Add(a, uint32(av))) = 25837860
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2400)))
	if lC&4 == 0 {
		goto ax
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+2412))
	fn = lD - 4
	lE = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = lE - 1
	*(*int32)(unsafe.Add(a, uint32(fn))) = fo
	if fo != 0 {
		goto ax
	}
	lF = *(*int32)(unsafe.Add(a, uint32(b)+2412))
	fp = lF - 4
	if fp == 25542640 {
		goto ax
	}
	m.StepsLeft = c - 1
	Fn1062(m, fp)
	a = m.M
	c = m.StepsLeft
ax:
	fq = bv + 96
	if fq != 768 {
		au = au + 1
		bu = bu - -64
		bv = fq
		goto cM
	}
	goto e
dC:
	eN = kU
	goto dD
dE:
	m.StepsLeft = c - 1
	kV = Fn8750(m, b+2332, W, 0)
	a = m.M
	c = m.StepsLeft
	goto dL
as:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto ar
dF:
	az = kZ
	goto dG
dH:
	k0 = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	if 1 < uint32(k0) {
		goto as
	}
	goto dI
dK:
	E = *(*int32)(unsafe.Add(a, uint32(eO+bz<<2)))
	if base.B2i32(E == 0)|base.B2i32(E == ax) != 0 {
		goto as
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bA = int32(*(*int16)(unsafe.Add(a, uint32(E)+4)))
	if bA < 0 {
		goto dU
	}
	F = bA >> 5
dV:
	if F == 0 {
		aC = aB
		goto aY
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if bA&2 != 0 {
		goto dW
	}
	eS = k3
dX:
	eT = 0
	if eT < F {
		goto dY
	}
	eU = eT
dZ:
	m.StepsLeft = c - 1
	k4 = Fn8749(m, ax, eS, F>>31&F, eU)
	a = m.M
	c = m.StepsLeft
	aC = aB
	goto aY
dU:
	F = k2
	goto dV
dW:
	eS = E + 6
	goto dX
dY:
	eU = F
	goto dZ
dO:
	if G == 1 {
		bD = 65535
		goto a1
	}
	e2 = 2
	lh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if y&e2 != 0 {
		goto d0
	}
	e3 = lh
d1:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(e3)+2)))
	if e4 != 0 {
		bD = e4
		goto a1
	}
	aE = e2
	e6 = 3
d2:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = aE
	if G <= e6 {
		goto d3
	}
	if uint32(G) <= uint32(aE) {
		goto d4
	}
	li = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if y&2 != 0 {
		goto d5
	}
	e7 = li
d6:
	lj = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1+e7))))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = lj - 256
	goto at
dM:
	G = ld
	goto dN
dP:
	e1 = b + 2178
	goto dQ
a1:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = bD - 256
	e5 = bD - 253
	aE = e5
	e6 = e5
	goto d2
d0:
	e3 = b + 2178
	goto d1
d3:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 0
	goto at
d4:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 65279
	goto at
d5:
	e7 = b + 2178
	goto d6
dR:
	if h+8 == e {
		goto a2
	}
	fd = bF >> 5 << 1
	if fd == 0 {
		goto a2
	}
	base.MemoryCopy(m, h+18, b+2178, fd)
a2:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25886640
	lo = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(h+100))) = lo
	oN = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(h+92))) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(h+84))) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(h+76))) = oP
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = 25837860
	if bF&4 == 0 {
		goto k
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b)+2188))
	fe = lp - 4
	lq = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = lq - 1
	*(*int32)(unsafe.Add(a, uint32(fe))) = ff
	if ff != 0 {
		goto k
	}
	lr = *(*int32)(unsafe.Add(a, uint32(b)+2188))
	fg = lr - 4
	if fg == 25542640 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, fg)
	a = m.M
	c = m.StepsLeft
	goto k
dS:
	ls = *(*int32)(unsafe.Add(a, uint32(b)+2180))
	*(*int32)(unsafe.Add(a, uint32(h+20))) = ls
	goto dT
cN:
	m.StepsLeft = c - 1
	Fn1062(m, bH)
	a = m.M
	c = m.StepsLeft
	goto cO
cP:
	m.StepsLeft = c - 1
	Fn1062(m, bI)
	a = m.M
	c = m.StepsLeft
	goto cQ
f:
	if Y&4 == 0 {
		goto j
	}
	ml = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bJ = ml - 4
	mm = *(*int32)(unsafe.Add(a, uint32(bJ)))
	fU = mm - 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fU
	if fU != 0 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, bJ)
	a = m.M
	c = m.StepsLeft
	goto j
cW:
	mj = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(mj)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	m.StepsLeft = c - 1
	mk = Fn8750(m, g, b+1776, 0)
	a = m.M
	c = m.StepsLeft
	goto f
cR:
	fR = fP
	goto cS
cX:
	if b+320 == 0 {
		goto d7
	}
	mh = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(mh)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	m.StepsLeft = c - 1
	mi = Fn8750(m, g, b+960, 0)
	a = m.M
	c = m.StepsLeft
	goto f
cU:
	fS = f + 54
	goto cV
d7:
	mg = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(mg)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	goto f
cY:
	fT = fQ << 1
	if fT == 0 {
		goto f
	}
	base.MemoryCopy(m, b+2174, f+54, fT)
	goto f
cZ:
	fW = mo
	goto c0
c1:
	aJ = 8637602
	goto K
c2:
	Z = 8637602
	goto aU
c4:
	Z = 8637602
	goto aU
c5:
	fZ = aG
	goto c6
c7:
	f0 = bL + 1
	goto c8
c9:
	m.StepsLeft = c - 1
	Fn1062(m, bM)
	a = m.M
	c = m.StepsLeft
	goto da
db:
	m.StepsLeft = c - 1
	Fn1062(m, bN)
	a = m.M
	c = m.StepsLeft
	goto dc
bj:
	m.StepsLeft = c - 1
	Fn1062(m, bO)
	a = m.M
	c = m.StepsLeft
	goto bk
bl:
	hH = 0
	hI = hH
	bP = hH
	hJ = hG
d8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	oA = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	bQ = *(*int32)(unsafe.Add(a, uint32(oA+bP)))
	hK = 0
	if base.B2i32(bQ == hK)|base.B2i32(bQ == 25542640) == hK {
		goto d9
	}
	bR = hJ
ea:
	hL = hI + 1
	if hL < bR {
		hI = hL
		bP = bP + 4
		hJ = bR
		goto d8
	}
	goto bm
d9:
	m.StepsLeft = c - 1
	Fn1062(m, bQ)
	a = m.M
	c = m.StepsLeft
	oB = *(*int32)(unsafe.Add(a, uint32(b)+1140))
	bR = oB
	goto ea
bn:
	m.StepsLeft = c - 1
	Fn1062(m, bS)
	a = m.M
	c = m.StepsLeft
	goto bo
bp:
	hP = 0
	hQ = hP
	bT = hP
	hR = hO
eb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	oD = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	bU = *(*int32)(unsafe.Add(a, uint32(oD+bT)))
	hS = 0
	if base.B2i32(bU == hS)|base.B2i32(bU == 25542640) == hS {
		goto ec
	}
	bV = hR
ed:
	hT = hQ + 1
	if hT < bV {
		hQ = hT
		bT = bT + 4
		hR = bV
		goto eb
	}
	goto bq
ec:
	m.StepsLeft = c - 1
	Fn1062(m, bU)
	a = m.M
	c = m.StepsLeft
	oE = *(*int32)(unsafe.Add(a, uint32(b)+2036))
	bV = oE
	goto ed
br:
	m.StepsLeft = c - 1
	Fn1062(m, bW)
	a = m.M
	c = m.StepsLeft
	goto bs
bt:
	hX = 0
	hY = hX
	bX = hX
	hZ = hW
ee:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	oG = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	bY = *(*int32)(unsafe.Add(a, uint32(oG+bX)))
	h0 = 0
	if base.B2i32(bY == h0)|base.B2i32(bY == 25542640) == h0 {
		goto ef
	}
	bZ = hZ
eg:
	h1 = hY + 1
	if h1 < bZ {
		hY = h1
		bX = bX + 4
		hZ = bZ
		goto ee
	}
	goto bu
ef:
	m.StepsLeft = c - 1
	Fn1062(m, bY)
	a = m.M
	c = m.StepsLeft
	oH = *(*int32)(unsafe.Add(a, uint32(b)+2100))
	bZ = oH
	goto eg
}
func Fn9970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ep, kj, c, kk, o, bl, e, kl, km, kn, cg, Q, ko, t, kp, ch int32
	var eq, er, es, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, h int32
	var kC, kD, kE, et, eu, ev, ew, ci, kF, ex, bm, ey, ez, kG, eA, eB int32
	var eC, eD, cj, kH, eE, ck, u, kI, aI, cl, bn, q, at, cm, v, kJ int32
	var eF, eG, kK, w, cn, aJ, eH, kL, eI, kM, kN, co, kO, kP, kQ, kR int32
	var kS, eJ, eK, kT, kU, kV, kW, eL, kX, kY, cp, aK, eM, au, kZ, ah int32
	var k0, eN, k1, bo, k2, k3, eO, eP, x, eQ, aL, cq, bp, eR, bq, eS int32
	var br, eT, cr, k4, eU, eV, bs, bt, eW, k5, k6, eX, cs, ct, eY, eZ int32
	var cu, cv, k7, e0, e1, e2, k8, e3, cw, k9, e4, la, e5, e6, cx, e7 int32
	var cy, bu, lb, e8, cz, e9, fa, R, lc, y, ld, cA, fb, fc, fd, le int32
	var lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, f, lq, lr, fe, S int32
	var ls, z, lt, cB, ff, fg, fh, lu, lv, lw, lx, ly, lz, lA, lB, lC int32
	var lD, lE, lF, d, lG, lH, lI, lJ, fi, fj, fk, lK, fl, bv, lL, fm int32
	var lM, aM, aN, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, A, lX, k int32
	var aO, bw, bx, lY, fn, lZ, fo, l3, fp, l4, fq, fr, l5, l6, fs, l7 int32
	var ft, l8, fu, l9, ma, fv, mb, fw, mc, fx, cC, fy, md, aP, fz, me int32
	var mf, fA, mg, fB, mh, fC, mi, l, by, mj, B, cD, mk, cE, ml, cF int32
	var fD, cG, cH, fE, mm, fF, fG, fH, fI, fJ, fK, fL, C, D, fM, mn int32
	var fN, mo, fO, mp, fP, mq, bz, mr, ms, mt, mu, fQ, fR, fS, mv, mw int32
	var mx, fT, my, fU, mz, fV, mA, mB, cI, av, mC, fW, fX, fY, mD, mE int32
	var fZ, f0, mF, mG, cJ, aw, mH, f1, f2, f3, mI, mJ, f4, mK, mL, mM int32
	var f5, mN, f6, mO, f7, mP, mQ, f8, mR, f9, mS, ga, gb, gc, bA, mT int32
	var gd, cK, ge, bB, gf, gg, mU, mV, gh, bC, mW, gi, cL, gj, bD, gk int32
	var gl, mX, mY, gm, bE, mZ, gn, cM, gp, bF, gq, gr, m0, m1, gs, bG int32
	var m2, gt, cN, gu, bH, gv, gw, m3, m4, gx, m5, gy, gz, m6, cO, r int32
	var m7, T, m8, m9, gA, na, gB, nb, gC, cP, gD, gE, nc, nd, ne, nf int32
	var ng, nh, gF, ni, gG, nj, gH, gI, nk, gJ, gK, nl, gL, g, n, nm int32
	var gM, gN, gO, nn, cQ, aQ, no, gP, gQ, np, gR, nq, cR, aR, nr, gS int32
	var gT, ns, gU, nt, cS, aS, nu, gV, gW, nv, gX, nw, cT, aT, nx, gY int32
	var gZ, ny, g0, nz, cU, aU, nA, g1, g2, nB, g3, nC, cV, aV, nD, g4 int32
	var g5, nE, g6, nF, cW, aW, nG, g7, g8, nH, g9, nI, cX, ax, nJ, ha int32
	var cY, nK, nL, hb, nM, cZ, ai, nN, hc, bI, nO, nP, nQ, hd, nR, c0 int32
	var ay, nS, he, c1, nT, nU, hf, nV, c2, E, nW, hg, aj, nX, nY, nZ int32
	var n0, n1, n2, hh, n3, c3, ak, n4, hi, bJ, n5, n6, n7, bK, hj, n8 int32
	var c4, al, hk, hl, hm, hn, az, c5, n9, c6, c7, oa, ho, hp, hq, c8 int32
	var c9, hr, hs, ht, hu, hv, aX, hw, ob, bL, hx, oc, da, am, hy, hz int32
	var hA, hB, aA, db, od, dc, dd, oe, hC, hD, hE, de, df, hF, hG, hH int32
	var hI, hJ, aY, hK, of, bM, hL, og, dg, an, hM, hN, hO, hP, aB, dh int32
	var oh, di, dj, oi, hQ, hR, hS, dk, dl, hT, hU, hV, hW, hX, aZ, hY int32
	var oj, bN, hZ, ok, dm, ao, h0, h1, h2, h3, aC, dn, ol, do, dp, om int32
	var h4, h5, h6, dq, dr, h7, h8, h9, ia, ib, a0, ic, on, id, i, oo int32
	var ie, ds, op, dt, oq, ig, or, du, ih, ii, dv, ij, os, ik, il, ot int32
	var ou, dw, ov, im, p, ow, bO, in, U, ox, oy, bP, io, V, bQ, ip int32
	var a1, iq, W, oz, oA, oB, oC, oD, ir, oE, s, oF, is, it, oG, oH int32
	var F, bR, X, oI, a2, iu, iv, iw, ix, bS, iy, bT, dx, bU, iz, oJ int32
	var oK, iA, bV, oL, dy, oM, oN, oO, G, bW, Y, oP, a3, iB, iC, iD int32
	var iE, bX, iF, bY, dz, bZ, iG, oQ, oR, iH, b0, oS, dA, oT, oU, oV int32
	var oW, oX, dB, oY, oZ, dC, iI, ap, o0, iJ, iK, a4, dD, o1, iL, a5 int32
	var a6, dE, dF, J, iM, iN, Z, iO, dG, b1, o2, dH, dI, iP, aq, o3 int32
	var iQ, iR, a7, dJ, o4, iS, a8, a9, dK, dL, K, iT, iU, aa, iV, dM int32
	var b2, o5, dN, o6, o7, o8, dO, iW, ar, o9, iX, iY, ba, dP, pa, iZ int32
	var bb, bc, dQ, dR, L, i0, i1, ab, i2, dS, bd, dT, i3, pb, dU, i4 int32
	var pc, pd, i5, pe, i6, i7, dV, pf, dW, i8, i9, as, pg, ja, jb, be int32
	var dX, ph, jc, bf, bg, dY, dZ, N, jd, je, ac, jf, d0, b3, d1, jg int32
	var pi, d2, jh, pj, pk, ji, pl, d3, d4, jj, d5, pm, pn, d6, d7, po int32
	var pp, jk, jl, d8, jm, pq, H, b4, ad, bh, jn, jo, jp, jq, b5, jr int32
	var b6, d9, b7, js, pr, ps, jt, b8, pt, ea, pu, pv, ju, pw, px, I int32
	var b9, ae, py, pz, pA, eb, bi, jv, jw, jx, jy, ca, jz, cb, ec, cc int32
	var jA, pB, pC, jB, cd, pD, ed, pE, pF, pG, pH, jC, j, ee, ef, eg int32
	var pI, eh, jD, ei, jE, bj, ce, jF, pJ, ej, O, pK, jG, aD, pL, pM int32
	var pN, pO, pP, pQ, jH, jI, jJ, ek, el, pR, pS, pT, pU, pV, pW, em int32
	var aE, pX, pY, jK, jL, jM, pZ, p0, p1, p2, p3, p4, p5, en, aF, p6 int32
	var p7, jN, jO, jP, p8, p9, aG, bk, jQ, af, qa, jR, P, qb, jS, qc int32
	var qd, qe, jT, qf, jU, jV, ag, jW, jX, qg, eo, jY, jZ, j0, qh, qi int32
	var qj, qk, j1, ql, qm, j2, qn, j3, qo, j4, qp, qq, j5, qr, j6, qs int32
	var j7, cf, qt, qu, j8, qv, j9, qw, ka, qx, qy, aH int32
	var kb, kc, kd, ke, kf, kg, kh, ki int64
	_, _, _, _, _, _, _, _, _, _, _ = kO, kR, k4, mD, mF, mI, mK, m7, pI, pZ, p8
	ep = 0
	kj = m.G0
	c = kj - 608
	m.G0 = c
	kk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ep < kk {
		aH = ep
		goto v
	}
	if 2 <= l1 {
		goto a6
	}
	m.StepsLeft = b - 1
	o = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto a7
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bl
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = 25893048
	m.StepsLeft = b - 1
	e = Fn8848(m, bl, bl, 8441875, 2, l2)
	a = m.M
	b = m.StepsLeft
	kl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bl < kl {
		goto a8
	}
	switch l1 {
	case 0:
		cg = 8446349
		goto aq
	case 1:
		goto a9
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	kn = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(kn)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 25837860
w:
	if e == 0 {
		goto L
	}
	gs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if gs != 0 {
		goto ba
	}
bb:
	cN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gu = 0
	if base.B2i32(cN == gu)|base.B2i32(cN == 25542640) == gu {
		goto bc
	}
bd:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gv = 0
	if base.B2i32(bH == 25542640)|base.B2i32(bH == gv)|base.B2i32(bH == e+20) == gv {
		goto be
	}
bf:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = gw
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = gw
	m3 = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(e == 25542640)|base.B2i32(m3 != 19700503) != 0 {
		goto L
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if m4 != 19641227 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
L:
	gx = *(*int32)(unsafe.Add(a, uint32(l2)))
	m5 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	gy = int32(*(*int16)(unsafe.Add(a, uint32(c)+144)))
	if gy < 0 {
		goto bg
	}
	gz = gy >> 5
bh:
	if gz == 0 {
		goto bi
	}
	gI = gx
bj:
	kb = 0
	*(*int64)(unsafe.Add(a, uint32(c)+412)) = kb
	nk = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+352)) = uint16(nk)
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 25893176
	*(*int64)(unsafe.Add(a, uint32(c)+420)) = kb
	*(*int64)(unsafe.Add(a, uint32(c)+428)) = -1
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = gJ
	if gJ < gI {
		goto i
	}
	gK = int32(*(*int16)(unsafe.Add(a, uint32(c)+144)))
	nl = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = c + 140
	if gK < 0 {
		goto bk
	}
	gL = gK >> 5
bl:
	if gL <= 0 {
		goto i
	}
	g = c + 348
	n = c + 354
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn9971(m, c+336, l2)
	a = m.M
	b = m.StepsLeft
	nm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < nm {
		goto i
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+416))
	switch gM {
	case 0, 3:
		ie = gM
		goto bn
	default:
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c)+412))
	if gN != 10 {
		i = gN
		goto b
	}
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+352)))
	if gO&1 == 0 {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25893184
bq:
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+352)))
	if gR&1 == 0 {
		goto br
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 25893188
bt:
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+352)))
	if gU&1 == 0 {
		goto bu
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 25893192
bw:
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+352)))
	if gX&1 == 0 {
		goto bx
	}
by:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 25893196
bz:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+352)))
	if g0&1 == 0 {
		goto bA
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25893200
bC:
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+352)))
	if g3&1 == 0 {
		goto bD
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25893204
bF:
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+352)))
	if g6&1 == 0 {
		goto bG
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25893208
bI:
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+352)))
	if g9&1 != 0 {
		goto ar
	}
	nI = *(*int32)(unsafe.Add(a, uint32(c)+356))
	cX = base.I32_extend16_s(g9)
	if cX < 0 {
		goto bJ
	}
	ax = cX >> 5
bK:
	if ax <= 0 {
		goto C
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if cX&2 != 0 {
		goto bL
	}
	ha = nJ
bM:
	cY = ax>>31&ax<<1 + ha
	if cY == 25893212 {
		goto C
	}
	nK = int32(*(*uint16)(unsafe.Add(a, uint32(cY))))
	if nK != 105 {
		goto ar
	}
	if uint32(ax) < 2 {
		goto C
	}
	nL = int32(*(*uint16)(unsafe.Add(a, uint32(cY)+2)))
	if nL == 115 {
		goto C
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 25893212
bN:
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+352)))
	if hb&1 != 0 {
		goto M
	}
	nM = *(*int32)(unsafe.Add(a, uint32(c)+356))
	cZ = base.I32_extend16_s(hb)
	if cZ < 0 {
		goto bO
	}
	ai = cZ >> 5
bP:
	if ai <= 0 {
		goto x
	}
	nN = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if cZ&2 != 0 {
		goto bQ
	}
	hc = nN
bR:
	bI = ai>>31&ai<<1 + hc
	if bI == 25893218 {
		goto x
	}
	nO = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if nO != 97 {
		goto M
	}
	if uint32(ai) < 2 {
		goto x
	}
	nP = int32(*(*uint16)(unsafe.Add(a, uint32(bI)+2)))
	if nP != 110 {
		goto M
	}
	if ai == 2 {
		goto x
	}
	nQ = int32(*(*uint16)(unsafe.Add(a, uint32(bI)+4)))
	if nQ == 100 {
		goto x
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25893218
bS:
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+352)))
	if hd&1 != 0 {
		goto as
	}
	nR = *(*int32)(unsafe.Add(a, uint32(c)+356))
	c0 = base.I32_extend16_s(hd)
	if c0 < 0 {
		goto bT
	}
	ay = c0 >> 5
bU:
	if ay <= 0 {
		goto D
	}
	nS = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if c0&2 != 0 {
		goto bV
	}
	he = nS
bW:
	c1 = ay>>31&ay<<1 + he
	if c1 == 25893226 {
		goto D
	}
	nT = int32(*(*uint16)(unsafe.Add(a, uint32(c1))))
	if nT != 105 {
		goto as
	}
	if uint32(ay) < 2 {
		goto D
	}
	nU = int32(*(*uint16)(unsafe.Add(a, uint32(c1)+2)))
	if nU == 110 {
		goto D
	}
as:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 25893226
bX:
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(c)+352)))
	if hf&1 != 0 {
		goto p
	}
	nV = *(*int32)(unsafe.Add(a, uint32(c)+356))
	c2 = base.I32_extend16_s(hf)
	if c2 < 0 {
		goto bY
	}
	E = c2 >> 5
bZ:
	if E <= 0 {
		goto h
	}
	nW = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if c2&2 != 0 {
		goto b0
	}
	hg = nW
b1:
	aj = E>>31&E<<1 + hg
	if aj == 25893232 {
		goto h
	}
	nX = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if nX != 119 {
		goto p
	}
	if uint32(E) < 2 {
		goto h
	}
	nY = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	if nY != 105 {
		goto p
	}
	if E == 2 {
		goto h
	}
	nZ = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+4)))
	if nZ != 116 {
		goto p
	}
	if uint32(E) < 4 {
		goto h
	}
	n0 = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+6)))
	if n0 != 104 {
		goto p
	}
	if E == 4 {
		goto h
	}
	n1 = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+8)))
	if n1 != 105 {
		goto p
	}
	if uint32(E) < 6 {
		goto h
	}
	n2 = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+10)))
	if n2 == 110 {
		goto h
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 25893232
b2:
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(c)+352)))
	if hh&1 != 0 {
		goto N
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	c3 = base.I32_extend16_s(hh)
	if c3 < 0 {
		goto b3
	}
	ak = c3 >> 5
b4:
	if ak <= 0 {
		goto y
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if c3&2 != 0 {
		goto b5
	}
	hi = n4
b6:
	bJ = ak>>31&ak<<1 + hi
	if bJ == 25893246 {
		goto y
	}
	n5 = int32(*(*uint16)(unsafe.Add(a, uint32(bJ))))
	if n5 != 110 {
		goto N
	}
	if uint32(ak) < 2 {
		goto y
	}
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(bJ)+2)))
	if n6 != 111 {
		goto N
	}
	if ak == 2 {
		goto y
	}
	n7 = int32(*(*uint16)(unsafe.Add(a, uint32(bJ)+4)))
	if n7 == 116 {
		goto y
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25893246
b7:
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = 25893254
	bK = 3
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if hj&1 != 0 {
		aX = 255
		goto E
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c4 = base.I32_extend16_s(hj)
	if c4 < 0 {
		goto b8
	}
	al = c4 >> 5
b9:
	hk = al & (al >> 31)
	hl = al - hk
	if al < hl {
		goto ca
	}
	hm = hl
cb:
	hn = 0
	if hn <= al {
		goto cc
	}
	az = hn
cd:
	c5 = *(*int32)(unsafe.Add(a, uint32(c+268)))
	if c5 == 0 {
		goto ce
	}
	n9 = base.B2i32(az < bK)
	c6 = base.B2i32(bK < az) - n9
	if az < bK {
		goto cf
	}
	c7 = bK
cg:
	if c7 <= 0 {
		aX = c6
		goto E
	}
	oa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if c4&2 != 0 {
		goto ch
	}
	ho = oa
ci:
	hp = hk<<1 + ho
	if hp == c5 {
		aX = c6
		goto E
	}
	hq = c7 + 1
	c8 = hp
	c9 = c5
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(c8))))
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	if hr == hs {
		goto ck
	}
	aX = int32(uint32(hr-hs)>>15) | 1
E:
	hw = base.I32_extend8_s(aX)
cl:
	ob = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ob
	if hw == 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 25893262
	bL = 2
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if hx&1 != 0 {
		aY = 255
		goto F
	}
	oc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	da = base.I32_extend16_s(hx)
	if da < 0 {
		goto cn
	}
	am = da >> 5
co:
	hy = am & (am >> 31)
	hz = am - hy
	if am < hz {
		goto cp
	}
	hA = hz
cq:
	hB = 0
	if hB <= am {
		goto cr
	}
	aA = hB
cs:
	db = *(*int32)(unsafe.Add(a, uint32(c+204)))
	if db == 0 {
		goto ct
	}
	od = base.B2i32(aA < bL)
	dc = base.B2i32(bL < aA) - od
	if aA < bL {
		goto cu
	}
	dd = bL
cv:
	if dd <= 0 {
		aY = dc
		goto F
	}
	oe = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if da&2 != 0 {
		goto cw
	}
	hC = oe
cx:
	hD = hy<<1 + hC
	if hD == db {
		aY = dc
		goto F
	}
	hE = dd + 1
	de = hD
	df = db
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(de))))
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(df))))
	if hF == hG {
		goto cz
	}
	aY = int32(uint32(hF-hG)>>15) | 1
F:
	hK = base.I32_extend8_s(aY)
cA:
	of = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = of
	if hK == 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+604)) = 25893280
	bM = 7
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if hL&1 != 0 {
		aZ = 255
		goto G
	}
	og = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dg = base.I32_extend16_s(hL)
	if dg < 0 {
		goto cC
	}
	an = dg >> 5
cD:
	hM = an & (an >> 31)
	hN = an - hM
	if an < hN {
		goto cE
	}
	hO = hN
cF:
	hP = 0
	if hP <= an {
		goto cG
	}
	aB = hP
cH:
	dh = *(*int32)(unsafe.Add(a, uint32(c+604)))
	if dh == 0 {
		goto cI
	}
	oh = base.B2i32(aB < bM)
	di = base.B2i32(bM < aB) - oh
	if aB < bM {
		goto cJ
	}
	dj = bM
cK:
	if dj <= 0 {
		aZ = di
		goto G
	}
	oi = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if dg&2 != 0 {
		goto cL
	}
	hQ = oi
cM:
	hR = hM<<1 + hQ
	if hR == dh {
		aZ = di
		goto G
	}
	hS = dj + 1
	dk = hR
	dl = dh
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(dk))))
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(dl))))
	if hT == hU {
		goto cO
	}
	aZ = int32(uint32(hT-hU)>>15) | 1
G:
	hY = base.I32_extend8_s(aZ)
cP:
	oj = *(*int32)(unsafe.Add(a, uint32(c)+604))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = oj
	if hY == 0 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = 25893296
	bN = 7
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if hZ&1 != 0 {
		a0 = 255
		goto H
	}
	ok = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dm = base.I32_extend16_s(hZ)
	if dm < 0 {
		goto cR
	}
	ao = dm >> 5
cS:
	h0 = ao & (ao >> 31)
	h1 = ao - h0
	if ao < h1 {
		goto cT
	}
	h2 = h1
cU:
	h3 = 0
	if h3 <= ao {
		goto cV
	}
	aC = h3
cW:
	dn = *(*int32)(unsafe.Add(a, uint32(c+600)))
	if dn == 0 {
		goto cX
	}
	ol = base.B2i32(aC < bN)
	do = base.B2i32(bN < aC) - ol
	if aC < bN {
		goto cY
	}
	dp = bN
cZ:
	if dp <= 0 {
		a0 = do
		goto H
	}
	om = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if dm&2 != 0 {
		goto c0
	}
	h4 = om
c1:
	h5 = h0<<1 + h4
	if h5 == dn {
		a0 = do
		goto H
	}
	h6 = dp + 1
	dq = h5
	dr = dn
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(dq))))
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(dr))))
	if h7 == h8 {
		goto c3
	}
	a0 = int32(uint32(h7-h8)>>15) | 1
H:
	ic = base.I32_extend8_s(a0)
c4:
	on = *(*int32)(unsafe.Add(a, uint32(c)+600))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = on
	if ic != 0 {
		goto c5
	}
	id = 29
c6:
	i = id
b:
	*(*int32)(unsafe.Add(a, uint32(c)+412)) = i
	oo = *(*int32)(unsafe.Add(a, uint32(c)+416))
	ie = oo
bn:
	switch ie {
	case 0, 3:
		goto c7
	case 1:
		goto c8
	case 2:
		goto c9
	default:
	case 5:
		goto da
	case 6:
		goto db
	case 8, 13, 15, 16, 17, 19:
		goto dc
	case 10:
		goto dd
	case 11, 12:
		goto de
	case 14:
		goto df
	case 20:
		goto dg
	case 21, 22, 23, 24, 25, 26, 27:
		goto dh
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65792
i:
	m.StepsLeft = b - 1
	Fn9959(m, c+268, l0, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ag = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto di
	}
	qj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < qj {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
at:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ag
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+276)))
	if qk == 0 {
		goto au
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if j1 == 25542640 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn1062(m, j1)
	a = m.M
	b = m.StepsLeft
au:
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 25893176
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(c)+352)))
	if ql&4 == 0 {
		goto O
	}
	qm = *(*int32)(unsafe.Add(a, uint32(c)+364))
	j2 = qm - 4
	qn = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = qn - 1
	*(*int32)(unsafe.Add(a, uint32(j2))) = j3
	if j3 != 0 {
		goto O
	}
	qo = *(*int32)(unsafe.Add(a, uint32(c)+364))
	j4 = qo - 4
	if j4 == 25542640 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, j4)
	a = m.M
	b = m.StepsLeft
O:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 25837860
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	if qp&4 == 0 {
		aH = o
		goto v
	}
	qq = *(*int32)(unsafe.Add(a, uint32(c)+156))
	j5 = qq - 4
	qr = *(*int32)(unsafe.Add(a, uint32(j5)))
	j6 = qr - 1
	*(*int32)(unsafe.Add(a, uint32(j5))) = j6
	if j6 != 0 {
		aH = o
		goto v
	}
	qs = *(*int32)(unsafe.Add(a, uint32(c)+156))
	j7 = qs - 4
	if j7 == 25542640 {
		aH = o
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, j7)
	a = m.M
	b = m.StepsLeft
	aH = o
v:
	m.G0 = c + 608
	m.StepsLeft = b
	return aH
P:
	aH = 0
	goto v
a6:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto P
a7:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto P
a8:
	km = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(km)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 25837860
	goto w
aq:
	Q = 0
	ko = m.G0
	t = ko - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cg
	if l2 == Q {
		h = Q
		goto q
	}
	kp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < kp {
		h = Q
		goto q
	}
	if e == 0 {
		goto dj
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(ch&-268435456 != 536870912)&base.B2i32(ch&-536870912 != 1073741824) == 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	h = Q
q:
	m.G0 = t + 16
	kC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < kC {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = 0
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch kE {
	case 0:
		bm = 8637602
		goto I
	case 1:
		goto dm
	case 2:
		goto dn
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	cg = 8442045
	goto aq
dj:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	h = Q
	goto q
dk:
	eq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	er = t + 8
	m.StepsLeft = b - 1
	es = Fn8891(m, eq+20, ch, t+4, er)
	a = m.M
	b = m.StepsLeft
	if es == -1 {
		goto do
	}
	ky = *(*int32)(unsafe.Add(a, uint32(t)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(e+12)))
	kA = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	kB = Fn8846(m, eq, es, ky, -1, kz, kA, 0, Q, l2)
	a = m.M
	b = m.StepsLeft
	h = kB
	goto q
av:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	h = Q
	goto q
do:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cg
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if kq == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	kr = Fn8856(m, e, er, t+12, l2)
	a = m.M
	b = m.StepsLeft
	ks = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ks {
		goto av
	}
	kt = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ku = *(*int32)(unsafe.Add(a, uint32(t)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(e+12)))
	kw = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	kx = Fn8846(m, kr, kt, ku, -1, kv, kw, 0, Q, l2)
	a = m.M
	b = m.StepsLeft
	h = kx
	goto q
J:
	if h == 0 {
		goto w
	}
	gm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if gm != 0 {
		goto dp
	}
dq:
	cM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gp = 0
	if base.B2i32(cM == gp)|base.B2i32(cM == 25542640) == gp {
		goto dr
	}
ds:
	bF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gq = 0
	if base.B2i32(bF == 25542640)|base.B2i32(bF == gq)|base.B2i32(bF == h+20) == gq {
		goto dt
	}
du:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = gr
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = gr
	m0 = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if base.B2i32(h == 25542640)|base.B2i32(m0 != 19700503) != 0 {
		goto w
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if m1 != 19641227 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto w
dl:
	kD = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(kD)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 25837860
	goto J
I:
	m.StepsLeft = b - 1
	ey = Fn8857(m, h, bm, c+600, l2)
	a = m.M
	b = m.StepsLeft
	if ey != 0 {
		e5 = ey
		goto aw
	}
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = ez
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch kG {
	case 0:
		ck = 8637602
		goto Q
	case 1:
		goto dv
	case 2:
		goto dw
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	bm = l0 + 19
	goto I
dn:
	et = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+8))
	if eu != 0 {
		bm = eu
		goto I
	}
	ev = 8637602
	ew = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if ew != 0 {
		goto dx
	}
	ci = ev
dy:
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if kF == 64 {
		goto dz
	}
	ex = ci
dA:
	bm = ex
	goto I
dx:
	ci = ew
	goto dy
dz:
	ex = ev
	goto dA
aw:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+600))
	if 0 <= e6 {
		goto dB
	}
dC:
	fa = 8445926
	R = 0
	lc = m.G0
	y = lc - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = fa
	if l2 == R {
		f = R
		goto r
	}
	ld = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ld {
		f = R
		goto r
	}
	if e == 0 {
		goto dD
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(cA&-268435456 != 536870912)&base.B2i32(cA&-536870912 != 1073741824) == 0 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	f = R
r:
	m.G0 = y + 16
	lq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < lq {
		goto dF
	}
	fe = c + 336
	S = 0
	ls = m.G0
	z = ls - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = fe
	if l2 == S {
		d = S
		goto s
	}
	lt = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < lt {
		d = S
		goto s
	}
	if f == 0 {
		goto dG
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if base.B2i32(cB&-268435456 != 536870912)&base.B2i32(cB&-536870912 != 1073741824) == 0 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	d = S
s:
	m.G0 = z + 16
	lG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < lG {
		goto dI
	}
	if d == 0 {
		goto dJ
	}
	lJ = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(lJ)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 25837860
	fi = *(*int32)(unsafe.Add(a, uint32(d)+108))
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = fj
	if fi <= fj {
		goto R
	}
	fk = fi
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lK = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+272)) = uint16(lK)
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = 25837860
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = fl
	bv = c + 204
	if l2 == fl {
		goto dL
	}
	lL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < lL {
		goto ax
	}
	if d == 0 {
		goto dM
	}
	fm = *(*int32)(unsafe.Add(a, uint32(d)+104))
	lM = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if fm == lM-1 {
		goto dN
	}
	aM = fm + 1
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+88))
	switch int32(uint32(aN) >> 28) {
	case 0, 6:
		goto dO
	case 1, 7, 14:
		goto dP
	case 2, 4, 5:
		goto dQ
	case 3:
		goto dR
	case 8, 9:
		goto dS
	default:
	}
ax:
	A = 0
j:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = A
	lX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if lX <= 0 {
		goto dT
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if me&4 == 0 {
		goto S
	}
	mf = *(*int32)(unsafe.Add(a, uint32(c)+284))
	fA = mf - 4
	mg = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = mg - 1
	*(*int32)(unsafe.Add(a, uint32(fA))) = fB
	if fB != 0 {
		goto S
	}
	mh = *(*int32)(unsafe.Add(a, uint32(c)+284))
	fC = mh - 4
	if fC == 25542640 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, fC)
	a = m.M
	b = m.StepsLeft
S:
	mi = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+272)) = uint16(mi)
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 0
dU:
	l = c + 204
	by = *(*int32)(unsafe.Add(a, uint32(c)+332))
	mj = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(mj)
	*(*int32)(unsafe.Add(a, uint32(l))) = 25837860
	if by != 0 {
		goto dV
	}
T:
	mB = *(*int32)(unsafe.Add(a, uint32(c)+212))
	cI = int32(*(*int16)(unsafe.Add(a, uint32(c)+208)))
	if cI < 0 {
		goto dW
	}
	av = cI >> 5
dX:
	if av != 0 {
		goto dY
	}
dZ:
	mE = 58
	*(*uint16)(unsafe.Add(a, uint32(c)+604)) = uint16(mE)
	fZ = c + 140
	f0 = 0
	m.StepsLeft = b - 1
	mF = Fn8749(m, fZ, c+604, f0, 1)
	a = m.M
	b = m.StepsLeft
	mG = *(*int32)(unsafe.Add(a, uint32(c)+276))
	cJ = int32(*(*int16)(unsafe.Add(a, uint32(c)+272)))
	if cJ < f0 {
		goto d0
	}
	aw = cJ >> 5
d1:
	if aw != 0 {
		goto d2
	}
d3:
	mJ = 59
	*(*uint16)(unsafe.Add(a, uint32(c)+604)) = uint16(mJ)
	f4 = 0
	m.StepsLeft = b - 1
	mK = Fn8749(m, c+140, c+604, f4, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = 25837860
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	if mL&4 == f4 {
		goto U
	}
	mM = *(*int32)(unsafe.Add(a, uint32(c)+220))
	f5 = mM - 4
	mN = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = mN - 1
	*(*int32)(unsafe.Add(a, uint32(f5))) = f6
	if f6 != 0 {
		goto U
	}
	mO = *(*int32)(unsafe.Add(a, uint32(c)+220))
	f7 = mO - 4
	if f7 == 25542640 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, f7)
	a = m.M
	b = m.StepsLeft
U:
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = 25837860
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if mP&4 == 0 {
		goto V
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+284))
	f8 = mQ - 4
	mR = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = mR - 1
	*(*int32)(unsafe.Add(a, uint32(f8))) = f9
	if f9 != 0 {
		goto V
	}
	mS = *(*int32)(unsafe.Add(a, uint32(c)+284))
	ga = mS - 4
	if ga == 25542640 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, ga)
	a = m.M
	b = m.StepsLeft
V:
	gb = fk - 1
	if gb != 0 {
		fk = gb
		goto dK
	}
R:
	if d == 0 {
		goto z
	}
	if d == 0 {
		goto z
	}
	gc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if gc != 0 {
		goto d4
	}
d5:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ge = 0
	if base.B2i32(cK == ge)|base.B2i32(cK == 25542640) == ge {
		goto d6
	}
d7:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gf = 0
	if base.B2i32(bB == 25542640)|base.B2i32(bB == gf)|base.B2i32(bB == d+20) == gf {
		goto d8
	}
d9:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = gg
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = gg
	mU = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(mU != 19700503) != 0 {
		goto z
	}
	mV = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if mV != 19641227 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
z:
	if f == 0 {
		goto J
	}
	if f == 0 {
		goto W
	}
	gh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if gh != 0 {
		goto ea
	}
eb:
	cL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gj = 0
	if base.B2i32(cL == gj)|base.B2i32(cL == 25542640) == gj {
		goto ec
	}
ed:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	gk = 0
	if base.B2i32(bD == 25542640)|base.B2i32(bD == gk)|base.B2i32(bD == f+20) == gk {
		goto ee
	}
ef:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = gl
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = gl
	mX = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(mX != 19700503) != 0 {
		goto W
	}
	mY = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if mY != 19641227 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
W:
	goto J
ay:
	if u != 0 {
		goto eg
	}
	aI = ez
eh:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+344)) = uint16(cl)
	bn = c + 345
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = bn
	q = c + 336
	at = c + 204
	cm = m.G0
	v = cm + -64
	m.G0 = v
	kJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if cl < kJ {
		goto f
	}
	eF = 0
	if u|base.B2i32(aI == eF) != 0 {
		goto ei
	}
	eG = eF
ej:
	if eG == 0 {
		goto ek
	}
	if aI < 0 {
		goto el
	}
	w = aI
em:
	if w <= 0 {
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+52))
	eH = cn + aJ
	if eH == u {
		goto en
	}
	if base.B2i32(uint32(u) < uint32(cn))|base.B2i32(uint32(eH) <= uint32(u)) != 0 {
		goto az
	}
	kN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if w < kN-aJ {
		goto az
	}
	co = 0
	*(*int32)(unsafe.Add(a, uint32(v)+60)) = co
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(co)
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cm + -47
	m.StepsLeft = b - 1
	kO = Fn8440(m, cm+-56, u, w, at)
	a = m.M
	b = m.StepsLeft
	kP = *(*int32)(unsafe.Add(a, uint32(v)+8))
	kQ = *(*int32)(unsafe.Add(a, uint32(v)+60))
	m.StepsLeft = b - 1
	kR = Fn8440(m, q, kP, kQ, at)
	a = m.M
	b = m.StepsLeft
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if kS == co {
		goto f
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if eJ == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, eJ)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = v - -64
	cp = c + 277
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = c + 268
	eM = *(*int32)(unsafe.Add(a, uint32(c)+336))
	au = 0
	kZ = m.G0
	ah = kZ - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(aK)+52)) = au
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(aK)+8)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(aK))) = c + 277
	k0 = *(*int32)(unsafe.Add(a, uint32(c+204)))
	if au < k0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 25543276
	if eM != 0 {
		x = eM
		goto K
	}
	eN = *(*int32)(unsafe.Add(a, _consts[44]))
	if eN == 0 {
		goto ep
	}
	bo = eN
eq:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+4)))
	switch k2 {
	case 0:
		x = 8637602
		goto K
	case 1:
		goto er
	case 2:
		goto es
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	u = ck
	goto ay
dv:
	ck = l0 + 19
	goto Q
dw:
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	if eB != 0 {
		ck = eB
		goto Q
	}
	eC = 8637602
	eD = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	if eD != 0 {
		goto et
	}
	cj = eC
eu:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if kH == 64 {
		goto ev
	}
	eE = cj
ew:
	u = eE
	goto ay
et:
	cj = eD
	goto eu
ev:
	eE = eC
	goto ew
eg:
	m.StepsLeft = b - 1
	kI = Fn1018(m, u)
	a = m.M
	b = m.StepsLeft
	aI = kI
	goto eh
ei:
	eG = base.B2i32(-1 <= aI)
	goto ej
ek:
	*(*int32)(unsafe.Add(a, uint32(at))) = 1
	goto f
el:
	m.StepsLeft = b - 1
	kK = Fn1018(m, u)
	a = m.M
	b = m.StepsLeft
	w = kK
	goto em
en:
	kL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if !(kL-aJ <= w) {
		eI = w + aJ
		*(*int32)(unsafe.Add(a, uint32(q)+52)) = eI
		kM = 0
		*(*uint8)(unsafe.Add(a, uint32(eI+cn))) = uint8(kM)
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = 5
	goto f
az:
	eK = 0
	m.StepsLeft = b - 1
	kT = Fn8438(m, q, w+aJ+1, eK, at)
	a = m.M
	b = m.StepsLeft
	if kT == eK {
		goto f
	}
	if w != 0 {
		goto ex
	}
ey:
	kW = *(*int32)(unsafe.Add(a, uint32(q)+52))
	eL = kW + w
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = eL
	kX = *(*int32)(unsafe.Add(a, uint32(q)))
	kY = 0
	*(*uint8)(unsafe.Add(a, uint32(kX+eL))) = uint8(kY)
	goto f
ex:
	kU = *(*int32)(unsafe.Add(a, uint32(q)))
	kV = *(*int32)(unsafe.Add(a, uint32(q)+52))
	base.MemoryCopy(m, kU+kV, u, w)
	goto ey
ez:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if eW == 0 {
		goto eA
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+344)))
	if k6 == 0 {
		goto aA
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if eX == 25542640 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn1062(m, eX)
	a = m.M
	b = m.StepsLeft
aA:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+272))
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = cs
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+276)))
	*(*uint8)(unsafe.Add(a, uint32(c)+344)) = uint8(ct)
	eY = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if cp == eY {
		goto eB
	}
	eZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+276)) = uint8(eZ)
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = cp
	cu = eZ
	cv = eY
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = cv
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = k7
	e0 = cu
eC:
	if e0&255 == 0 {
		goto aC
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if e1 == 25542640 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn1062(m, e1)
	a = m.M
	b = m.StepsLeft
aC:
	if eW == 0 {
		goto eD
	}
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = e2
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	m.StepsLeft = b - 1
	e3 = Fn8857(m, h, k8, c+600, c+204)
	a = m.M
	b = m.StepsLeft
	if e3 == e2 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	cw = e3
eF:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+344)))
	if k9 == 0 {
		goto aD
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if e4 == 25542640 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn1062(m, e4)
	a = m.M
	b = m.StepsLeft
aD:
	if cw != 0 {
		e5 = cw
		goto aw
	}
	la = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(la)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 25837860
	goto J
X:
	m.G0 = ah + 16
	goto ez
K:
	m.StepsLeft = b - 1
	eQ = Fn1022(m, x, 95)
	a = m.M
	b = m.StepsLeft
	aL = eQ - x
	if eQ != 0 {
		goto eG
	}
	cq = 0
eH:
	if cq <= 0 {
		goto X
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if uint32((bp-65)&255) < 26 {
		goto eI
	}
	eR = bp
eJ:
	if base.B2i32(bp == 0)|base.B2i32(eR != 117) != 0 {
		bs = aL
		bt = au
		goto Y
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if uint32((bq-65)&255) < 26 {
		goto eK
	}
	eS = bq
eL:
	if base.B2i32(bq == 0)|base.B2i32(eS != 110) != 0 {
		bs = aL
		bt = au
		goto Y
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if uint32((br-65)&255) < 26 {
		goto eM
	}
	eT = br
eN:
	if base.B2i32(br == 0)|base.B2i32(eT != 100) != 0 {
		bs = aL
		bt = au
		goto Y
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	k4 = base.B2i32(cr == 95)
	if cr == 95 {
		goto eO
	}
	eU = aL
eP:
	if cr == 95 {
		goto eQ
	}
	eV = 0
eR:
	bs = eU
	bt = eV
Y:
	m.StepsLeft = b - 1
	Fn8467(m, ah+4, x+bt, bs)
	a = m.M
	b = m.StepsLeft
	goto X
ep:
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = 0
	m.StepsLeft = b - 1
	k1 = Fn8475(m, ah+12)
	a = m.M
	b = m.StepsLeft
	bo = k1
	goto eq
er:
	x = bo + 19
	goto K
es:
	k3 = *(*int32)(unsafe.Add(a, uint32(bo)+28))
	eO = *(*int32)(unsafe.Add(a, uint32(k3)+4))
	if eO != 0 {
		goto eS
	}
	eP = 8637602
eT:
	x = eP
	goto K
eS:
	eP = eO
	goto eT
eG:
	cq = aL
	goto eH
eI:
	eR = bp | 32
	goto eJ
eK:
	eS = bq | 32
	goto eL
eM:
	eT = br | 32
	goto eN
eO:
	eU = cq - 3
	goto eP
eQ:
	eV = 3
	goto eR
eA:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+276)))
	e0 = k5
	goto eC
eB:
	if cs != 0 {
		base.MemoryCopy(m, bn, cp, cs)
		cu = ct
		cv = bn
		goto aB
	}
	cu = ct
	cv = bn
	goto aB
eE:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 0
	goto eo
eD:
	cw = 0
	goto eF
dB:
	cx = c + 336
	e7 = e6 + 2
	cy = e5
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(cy))))
	if uint32(bu) <= 127 {
		goto eV
	}
eW:
	e8 = 0
eX:
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(e8)
	cz = 1
	e9 = e7 - cz
	if cz < e9 {
		cx = cx + cz
		e7 = e9
		cy = cy + 2
		goto eU
	}
	goto dC
eV:
	lb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bu)>>3)&8188)+uint32(_consts[45])))
	if int32(uint32(lb)>>(uint(bu)%32))&1 != 0 {
		e8 = bu
		goto eX
	}
	goto eW
dD:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	f = R
	goto r
dE:
	fb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fc = y + 8
	m.StepsLeft = b - 1
	fd = Fn8891(m, fb+20, cA, y+4, fc)
	a = m.M
	b = m.StepsLeft
	if fd == -1 {
		goto eY
	}
	lm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ln = *(*int32)(unsafe.Add(a, uint32(e+12)))
	lo = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	lp = Fn8846(m, fb, fd, lm, -1, ln, lo, 0, R, l2)
	a = m.M
	b = m.StepsLeft
	f = lp
	goto r
aE:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	f = R
	goto r
eY:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = fa
	le = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if le == 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	lf = Fn8856(m, e, fc, y+12, l2)
	a = m.M
	b = m.StepsLeft
	lg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < lg {
		goto aE
	}
	lh = *(*int32)(unsafe.Add(a, uint32(y)+12))
	li = *(*int32)(unsafe.Add(a, uint32(y)+8))
	lj = *(*int32)(unsafe.Add(a, uint32(e+12)))
	lk = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	ll = Fn8846(m, lf, lh, li, -1, lj, lk, 0, R, l2)
	a = m.M
	b = m.StepsLeft
	f = ll
	goto r
dF:
	lr = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(lr)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 25837860
	goto z
dG:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	d = S
	goto s
dH:
	ff = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fg = z + 8
	m.StepsLeft = b - 1
	fh = Fn8891(m, ff+20, cB, z+4, fg)
	a = m.M
	b = m.StepsLeft
	if fh == -1 {
		goto eZ
	}
	lC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(f+12)))
	lE = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	lF = Fn8846(m, ff, fh, lC, -1, lD, lE, 0, S, l2)
	a = m.M
	b = m.StepsLeft
	d = lF
	goto s
aF:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	d = S
	goto s
eZ:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = fe
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if lu == 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	lv = Fn8856(m, f, fg, z+12, l2)
	a = m.M
	b = m.StepsLeft
	lw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < lw {
		goto aF
	}
	lx = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ly = *(*int32)(unsafe.Add(a, uint32(z)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(f+12)))
	lA = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	lB = Fn8846(m, lv, lx, ly, -1, lz, lA, 0, S, l2)
	a = m.M
	b = m.StepsLeft
	d = lB
	goto s
dI:
	lH = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(lH)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 25837860
	goto R
dJ:
	lI = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(lI)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 25837860
	goto R
dL:
	A = 0
	goto j
dM:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	A = 0
	goto j
dN:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	A = 0
	goto j
dP:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	goto ax
dR:
	m.StepsLeft = b - 1
	lW = Fn8843(m, d, aN, aM, bv, l2)
	a = m.M
	b = m.StepsLeft
	A = lW
	goto j
dS:
	lT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	lU = Fn8894(m, lT+20, aN, aM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lV = Fn8843(m, d, lU, aM, bv, l2)
	a = m.M
	b = m.StepsLeft
	A = lV
	goto j
dQ:
	lP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	lQ = Fn8892(m, lP+20, aN, aM, c+332)
	a = m.M
	b = m.StepsLeft
	lR = *(*int32)(unsafe.Add(a, uint32(d)+104))
	m.StepsLeft = b - 1
	lS = Fn8843(m, d, lQ, lR, bv, l2)
	a = m.M
	b = m.StepsLeft
	A = lS
	goto j
dO:
	lN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	lO = Fn8876(m, lN+20, aN, bv)
	a = m.M
	b = m.StepsLeft
	A = lO
	goto j
dT:
	*(*int32)(unsafe.Add(a, uint32(c)+604)) = A
	k = c + 268
	aO = *(*int32)(unsafe.Add(a, uint32(c)+204))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if bw&16 == 0 {
		goto e0
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = A
	goto dU
e0:
	bx = *(*int32)(unsafe.Add(a, uint32(c+604)))
	if bx == 0 {
		goto e1
	}
	fq = -1
	fr = base.B2i32(aO == fq)
	if fr&0|base.B2i32(aO < fq) == 0 {
		goto e2
	}
e3:
	if bw&4 == 0 {
		goto aa
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fs = l6 - 4
	l7 = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = l7 - 1
	*(*int32)(unsafe.Add(a, uint32(fs))) = ft
	if ft != 0 {
		goto aa
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fu = l8 - 4
	if fu == 25542640 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1062(m, fu)
	a = m.M
	b = m.StepsLeft
aa:
	l9 = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(l9)
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 0
	goto Z
e1:
	if bw&4 == 0 {
		goto ab
	}
	lY = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fn = lY - 4
	lZ = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = lZ - 1
	*(*int32)(unsafe.Add(a, uint32(fn))) = fo
	if fo != 0 {
		goto ab
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fp = l3 - 4
	if fp == 25542640 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn1062(m, fp)
	a = m.M
	b = m.StepsLeft
ab:
	l4 = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(l4)
	goto Z
aG:
	if bw&4 == 0 {
		goto ac
	}
	ma = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fv = ma - 4
	mb = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = mb - 1
	*(*int32)(unsafe.Add(a, uint32(fv))) = fw
	if fw != 0 {
		goto ac
	}
	mc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fx = mc - 4
	if fx == 25542640 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, fx)
	a = m.M
	b = m.StepsLeft
ac:
	if aO == -1 {
		goto e4
	}
	aP = aO
e5:
	if aP <= 1023 {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aP
	fz = 65512
e7:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bx
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(fz)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aP + 1
	goto Z
e2:
	if fr|0 != 0 {
		goto aG
	}
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(bx+aO<<1))))
	if l5 == 0 {
		goto aG
	}
	goto e3
e4:
	cC = 0
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = cC + 2
	md = int32(*(*uint16)(unsafe.Add(a, uint32(bx+cC))))
	if md != 0 {
		cC = fy
		goto e8
	}
	aP = (fy - 2) >> 1
	goto e5
e6:
	fz = aP<<5 | 8
	goto e7
dV:
	m.StepsLeft = b - 1
	B = Fn1018(m, by)
	a = m.M
	b = m.StepsLeft
	cD = 0
	m.StepsLeft = b - 1
	mk = Fn8754(m, l, B, B, cD, cD, cD)
	a = m.M
	b = m.StepsLeft
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if mk != 0 {
		goto e9
	}
	if cE&4 == 0 {
		goto ad
	}
	mx = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fT = mx - 4
	my = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = my - 1
	*(*int32)(unsafe.Add(a, uint32(fT))) = fU
	if fU != 0 {
		goto ad
	}
	mz = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fV = mz - 4
	if fV == 25542640 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn1062(m, fV)
	a = m.M
	b = m.StepsLeft
ad:
	mA = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(mA)
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	goto T
e9:
	if 0 < B {
		goto fa
	}
	fS = cE
fb:
	mv = fS&31 | B<<5
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(mv)
	goto T
fc:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	mw = fR | 65504
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(mw)
	goto T
fa:
	ml = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if cE&2 != 0 {
		goto fd
	}
	cF = ml
fe:
	fD = B & 7
	if fD == 0 {
		goto ff
	}
	cG = by
	cH = cF
	fE = fD
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	*(*uint16)(unsafe.Add(a, uint32(cH))) = uint16(mm)
	fF = cH + 2
	fG = 1
	fH = cG + fG
	fI = fE - fG
	if fI != 0 {
		cG = fH
		cH = fF
		fE = fI
		goto fg
	}
	fJ = fH
	fK = fF
	fL = B & -8
fh:
	if 8 <= uint32(B) {
		goto fi
	}
fj:
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if 1023 < uint32(B) {
		goto fc
	}
	fS = fR
	goto fb
fd:
	cF = c + 210
	goto fe
ff:
	fJ = by
	fK = cF
	fL = B
	goto fh
fi:
	C = fJ
	D = fK
	fM = fL + 8
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(mn)
	fN = 2
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(C+1))))
	*(*uint16)(unsafe.Add(a, uint32(D+fN))) = uint16(mo)
	fO = 4
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(C+fN))))
	*(*uint16)(unsafe.Add(a, uint32(D+fO))) = uint16(mp)
	fP = 6
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(C+3))))
	*(*uint16)(unsafe.Add(a, uint32(D+fP))) = uint16(mq)
	bz = 8
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(C+fO))))
	*(*uint16)(unsafe.Add(a, uint32(D+bz))) = uint16(mr)
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(C+5))))
	*(*uint16)(unsafe.Add(a, uint32(D+10))) = uint16(ms)
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(C+fP))))
	*(*uint16)(unsafe.Add(a, uint32(D+12))) = uint16(mt)
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(C+7))))
	*(*uint16)(unsafe.Add(a, uint32(D+14))) = uint16(mu)
	fQ = fM - bz
	if bz < fQ {
		C = C + bz
		D = D + 16
		fM = fQ
		goto fk
	}
	goto fj
dW:
	av = mB
	goto dX
dY:
	mC = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if cI&2 != 0 {
		goto fl
	}
	fW = mC
fm:
	fX = 0
	if fX < av {
		goto fn
	}
	fY = fX
fo:
	m.StepsLeft = b - 1
	mD = Fn8749(m, c+140, fW, av>>31&av, fY)
	a = m.M
	b = m.StepsLeft
	goto dZ
fl:
	fW = c + 210
	goto fm
fn:
	fY = av
	goto fo
d0:
	aw = mG
	goto d1
d2:
	mH = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if cJ&2 != 0 {
		goto fp
	}
	f1 = mH
fq:
	f2 = 0
	if f2 < aw {
		goto fr
	}
	f3 = f2
fs:
	m.StepsLeft = b - 1
	mI = Fn8749(m, fZ, f1, aw>>31&aw, f3)
	a = m.M
	b = m.StepsLeft
	goto d3
fp:
	f1 = c + 274
	goto fq
fr:
	f3 = aw
	goto fs
d4:
	bA = gc
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = *(*int32)(unsafe.Add(a, uint32(bA)+64))
	*(*int32)(unsafe.Add(a, uint32(bA)+64)) = mT - 1
	gd = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if gd != 0 {
		bA = gd
		goto ft
	}
	goto d5
d6:
	m.StepsLeft = b - 1
	Fn1062(m, cK)
	a = m.M
	b = m.StepsLeft
	goto d7
d8:
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
	goto d9
ea:
	bC = gh
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mW = *(*int32)(unsafe.Add(a, uint32(bC)+64))
	*(*int32)(unsafe.Add(a, uint32(bC)+64)) = mW - 1
	gi = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if gi != 0 {
		bC = gi
		goto fu
	}
	goto eb
ec:
	m.StepsLeft = b - 1
	Fn1062(m, cL)
	a = m.M
	b = m.StepsLeft
	goto ed
ee:
	m.StepsLeft = b - 1
	Fn1062(m, bD)
	a = m.M
	b = m.StepsLeft
	goto ef
dp:
	bE = gm
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(bE)+64))
	*(*int32)(unsafe.Add(a, uint32(bE)+64)) = mZ - 1
	gn = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if gn != 0 {
		bE = gn
		goto fv
	}
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn1062(m, cM)
	a = m.M
	b = m.StepsLeft
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn1062(m, bF)
	a = m.M
	b = m.StepsLeft
	goto du
ba:
	bG = gs
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(bG)+64))
	*(*int32)(unsafe.Add(a, uint32(bG)+64)) = m2 - 1
	gt = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if gt != 0 {
		bG = gt
		goto fw
	}
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
	goto bd
be:
	m.StepsLeft = b - 1
	Fn1062(m, bH)
	a = m.M
	b = m.StepsLeft
	goto bf
fx:
	cf = c + 140
	*(*int32)(unsafe.Add(a, uint32(cf))) = 25837860
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+4)))
	if qt&4 == 0 {
		goto ae
	}
	qu = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	j8 = qu - 4
	qv = *(*int32)(unsafe.Add(a, uint32(j8)))
	j9 = qv - 1
	*(*int32)(unsafe.Add(a, uint32(j8))) = j9
	if j9 != 0 {
		goto ae
	}
	qw = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	ka = qw - 4
	if ka == 25542640 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn1062(m, ka)
	a = m.M
	b = m.StepsLeft
ae:
	qx = *(*int32)(unsafe.Add(a, uint32(o)))
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+4))
	m.StepsLeft = b - 1
	m.T0[qy].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	goto P
bg:
	gz = m5
	goto bh
bi:
	if gx == 7 {
		goto fx
	}
	m6 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+340)) = uint16(m6)
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 25837860
	cO = 0
	r = c + 336
	m.StepsLeft = b - 1
	m7 = Fn8749(m, r, 25893088, cO, 8)
	a = m.M
	b = m.StepsLeft
	T = c + 140
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if m8&4 == cO {
		goto af
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	gA = m9 - 4
	na = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = na - 1
	*(*int32)(unsafe.Add(a, uint32(gA))) = gB
	if gB != 0 {
		goto af
	}
	nb = *(*int32)(unsafe.Add(a, uint32(T)+16))
	gC = nb - 4
	if gC == 25542640 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn1062(m, gC)
	a = m.M
	b = m.StepsLeft
af:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(cP)
	gD = base.I32_extend16_s(cP)
	if cP&2 != 0 {
		goto fy
	}
	nc = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = nd
	if gD < 0 {
		goto fz
	}
fA:
	nf = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(nf)
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(r))) = 25837860
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if ng&4 == 0 {
		goto ah
	}
	nh = *(*int32)(unsafe.Add(a, uint32(r)+16))
	gF = nh - 4
	ni = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = ni - 1
	*(*int32)(unsafe.Add(a, uint32(gF))) = gG
	if gG != 0 {
		goto ah
	}
	nj = *(*int32)(unsafe.Add(a, uint32(r)+16))
	gH = nj - 4
	if gH == 25542640 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, gH)
	a = m.M
	b = m.StepsLeft
ah:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	gI = cO
	goto bj
fy:
	if T == r {
		goto ag
	}
	gE = gD >> 5 << 1
	if gE == 0 {
		goto ag
	}
	base.MemoryCopy(m, c+146, c+342, gE)
	goto ag
fz:
	ne = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ne
	goto fA
bk:
	gL = nl
	goto bl
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 25893184
	if aQ != 1 {
		goto bq
	}
	i = 21
	goto b
bo:
	nn = *(*int32)(unsafe.Add(a, uint32(c)+356))
	cQ = base.I32_extend16_s(gO)
	if cQ < 0 {
		goto fB
	}
	aQ = cQ >> 5
fC:
	if aQ <= 0 {
		goto ai
	}
	no = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if cQ&2 != 0 {
		goto fD
	}
	gP = no
fE:
	gQ = aQ>>31&aQ<<1 + gP
	if gQ == 25893184 {
		goto ai
	}
	np = int32(*(*uint16)(unsafe.Add(a, uint32(gQ))))
	if np == 110 {
		goto ai
	}
	goto bp
fB:
	aQ = nn
	goto fC
fD:
	gP = n
	goto fE
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 25893188
	if aR != 1 {
		goto bt
	}
	i = 22
	goto b
br:
	nq = *(*int32)(unsafe.Add(a, uint32(c)+356))
	cR = base.I32_extend16_s(gR)
	if cR < 0 {
		goto fF
	}
	aR = cR >> 5
fG:
	if aR <= 0 {
		goto aj
	}
	nr = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if cR&2 != 0 {
		goto fH
	}
	gS = nr
fI:
	gT = aR>>31&aR<<1 + gS
	if gT == 25893188 {
		goto aj
	}
	ns = int32(*(*uint16)(unsafe.Add(a, uint32(gT))))
	if ns == 105 {
		goto aj
	}
	goto bs
fF:
	aR = nq
	goto fG
fH:
	gS = n
	goto fI
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 25893192
	if aS != 1 {
		goto bw
	}
	i = 23
	goto b
bu:
	nt = *(*int32)(unsafe.Add(a, uint32(c)+356))
	cS = base.I32_extend16_s(gU)
	if cS < 0 {
		goto fJ
	}
	aS = cS >> 5
fK:
	if aS <= 0 {
		goto ak
	}
	nu = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if cS&2 != 0 {
		goto fL
	}
	gV = nu
fM:
	gW = aS>>31&aS<<1 + gV
	if gW == 25893192 {
		goto ak
	}
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(gW))))
	if nv == 102 {
		goto ak
	}
	goto bv
fJ:
	aS = nt
	goto fK
fL:
	gV = n
	goto fM
al:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 25893196
	if aT != 1 {
		goto bz
	}
	i = 25
	goto b
bx:
	nw = *(*int32)(unsafe.Add(a, uint32(c)+356))
	cT = base.I32_extend16_s(gX)
	if cT < 0 {
		goto fN
	}
	aT = cT >> 5
fO:
	if aT <= 0 {
		goto al
	}
	nx = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if cT&2 != 0 {
		goto fP
	}
	gY = nx
fQ:
	gZ = aT>>31&aT<<1 + gY
	if gZ == 25893196 {
		goto al
	}
	ny = int32(*(*uint16)(unsafe.Add(a, uint32(gZ))))
	if ny == 116 {
		goto al
	}
	goto by
fN:
	aT = nw
	goto fO
fP:
	gY = n
	goto fQ
am:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 25893200
	if aU != 1 {
		goto bC
	}
	i = 26
	goto b
bA:
	nz = *(*int32)(unsafe.Add(a, uint32(c)+356))
	cU = base.I32_extend16_s(g0)
	if cU < 0 {
		goto fR
	}
	aU = cU >> 5
fS:
	if aU <= 0 {
		goto am
	}
	nA = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if cU&2 != 0 {
		goto fT
	}
	g1 = nA
fU:
	g2 = aU>>31&aU<<1 + g1
	if g2 == 25893200 {
		goto am
	}
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(g2))))
	if nB == 101 {
		goto am
	}
	goto bB
fR:
	aU = nz
	goto fS
fT:
	g1 = n
	goto fU
an:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 25893204
	if aV != 1 {
		goto bF
	}
	i = 27
	goto b
bD:
	nC = *(*int32)(unsafe.Add(a, uint32(c)+356))
	cV = base.I32_extend16_s(g3)
	if cV < 0 {
		goto fV
	}
	aV = cV >> 5
fW:
	if aV <= 0 {
		goto an
	}
	nD = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if cV&2 != 0 {
		goto fX
	}
	g4 = nD
fY:
	g5 = aV>>31&aV<<1 + g4
	if g5 == 25893204 {
		goto an
	}
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(g5))))
	if nE == 99 {
		goto an
	}
	goto bE
fV:
	aV = nC
	goto fW
fX:
	g4 = n
	goto fY
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 25893208
	if aW != 1 {
		goto bI
	}
	i = 24
	goto b
bG:
	nF = *(*int32)(unsafe.Add(a, uint32(c)+356))
	cW = base.I32_extend16_s(g6)
	if cW < 0 {
		goto fZ
	}
	aW = cW >> 5
f0:
	if aW <= 0 {
		goto ao
	}
	nG = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if cW&2 != 0 {
		goto f1
	}
	g7 = nG
f2:
	g8 = aW>>31&aW<<1 + g7
	if g8 == 25893208 {
		goto ao
	}
	nH = int32(*(*uint16)(unsafe.Add(a, uint32(g8))))
	if nH == 118 {
		goto ao
	}
	goto bH
fZ:
	aW = nF
	goto f0
f1:
	g7 = n
	goto f2
C:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 25893212
	if ax != 2 {
		goto bN
	}
	i = 20
	goto b
bJ:
	ax = nI
	goto bK
bL:
	ha = n
	goto bM
x:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 25893218
	if ai != 3 {
		goto bS
	}
	i = 11
	goto b
bO:
	ai = nM
	goto bP
bQ:
	hc = n
	goto bR
D:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 25893226
	if ay != 2 {
		goto bX
	}
	i = 15
	goto b
bT:
	ay = nR
	goto bU
bV:
	he = n
	goto bW
h:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 25893232
	if E != 6 {
		goto b2
	}
	i = 19
	goto b
bY:
	E = nV
	goto bZ
b0:
	hg = n
	goto b1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25893246
	if ak != 3 {
		goto b7
	}
	i = 14
	goto b
b3:
	ak = n3
	goto b4
b5:
	hi = n
	goto b6
b8:
	al = n8
	goto b9
ca:
	hm = al
	goto cb
cc:
	az = hm
	goto cd
ce:
	hw = base.I32_extend8_s(base.B2i32(az != 0))
	goto cl
cf:
	c7 = az
	goto cg
ch:
	ho = c + 354
	goto ci
ck:
	ht = 2
	hu = 1
	hv = hq - hu
	if hu < hv {
		hq = hv
		c8 = c8 + ht
		c9 = c9 + ht
		goto cj
	}
	aX = c6
	goto E
cm:
	i = 13
	goto b
cn:
	am = oc
	goto co
cp:
	hA = am
	goto cq
cr:
	aA = hA
	goto cs
ct:
	hK = base.I32_extend8_s(base.B2i32(aA != 0))
	goto cA
cu:
	dd = aA
	goto cv
cw:
	hC = c + 354
	goto cx
cz:
	hH = 2
	hI = 1
	hJ = hE - hI
	if hI < hJ {
		hE = hJ
		de = de + hH
		df = df + hH
		goto cy
	}
	aY = dc
	goto F
cB:
	i = 12
	goto b
cC:
	an = og
	goto cD
cE:
	hO = an
	goto cF
cG:
	aB = hO
	goto cH
cI:
	hY = base.I32_extend8_s(base.B2i32(aB != 0))
	goto cP
cJ:
	dj = aB
	goto cK
cL:
	hQ = c + 354
	goto cM
cO:
	hV = 2
	hW = 1
	hX = hS - hW
	if hW < hX {
		hS = hX
		dk = dk + hV
		dl = dl + hV
		goto cN
	}
	aZ = di
	goto G
cQ:
	i = 28
	goto b
cR:
	ao = ok
	goto cS
cT:
	h2 = ao
	goto cU
cV:
	aC = h2
	goto cW
cX:
	ic = base.I32_extend8_s(base.B2i32(aC != 0))
	goto c4
cY:
	dp = aC
	goto cZ
c0:
	h4 = c + 354
	goto c1
c3:
	h9 = 2
	ia = 1
	ib = h6 - ia
	if ia < ib {
		h6 = ib
		dq = dq + h9
		dr = dr + h9
		goto c2
	}
	a0 = do
	goto H
c5:
	id = 10
	goto c6
e:
	ow = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ow {
		goto i
	}
	switch p - 1 {
	case 0:
		goto f3
	case 1:
		goto f4
	default:
	case 9:
		goto f5
	case 10:
		goto f6
	case 11:
		goto f7
	case 12:
		goto f8
	case 13:
		goto f9
	case 14, 15, 18:
		goto aH
	case 16:
		goto ga
	case 20, 21, 22, 23, 24, 25, 26:
		goto gb
	case 27:
		goto gc
	case 28:
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = p
ge:
	qe = *(*int32)(unsafe.Add(a, uint32(c)+344))
	jT = *(*int32)(unsafe.Add(a, uint32(c)+340))
	qf = *(*int32)(unsafe.Add(a, uint32(jT)+8))
	jU = int32(*(*int16)(unsafe.Add(a, uint32(jT)+4)))
	if jU < 0 {
		goto gf
	}
	jV = jU >> 5
gg:
	if qe < jV {
		goto bm
	}
	goto i
db:
	im = *(*int32)(unsafe.Add(a, uint32(c)+412))
	if im&-2 == 28 {
		p = im
		goto e
	}
	goto d
c8:
	ou = *(*int32)(unsafe.Add(a, uint32(c)+412))
	dw = ou - 2
	if base.B2i32(28 < uint32(dw))|base.B2i32(int32(base.Ui32(int32(268891731))>>(uint(dw)%32))&1 == 0) != 0 {
		goto d
	}
	ov = *(*int32)(unsafe.Add(a, uint32(dw<<2)+uint32(_consts[46])))
	p = ov
	goto e
c9:
	il = 1
	ot = *(*int32)(unsafe.Add(a, uint32(c)+412))
	if ot == il {
		p = il
		goto e
	}
	goto d
de:
	ik = *(*int32)(unsafe.Add(a, uint32(c)+412))
	if uint32(ik-21) < 7 {
		p = ik
		goto e
	}
	goto d
dc:
	ij = 1
	os = *(*int32)(unsafe.Add(a, uint32(c)+412))
	if os == ij {
		p = ij
		goto e
	}
	goto d
df:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+412))
	if 19 < uint32(dv) {
		goto d
	}
	if int32(1)<<(uint(dv)%32)&557058 != 0 {
		p = dv
		goto e
	}
	goto d
dg:
	ih = *(*int32)(unsafe.Add(a, uint32(c)+412))
	ii = ih - 1
	if base.B2i32(ii == 0)|base.B2i32(ii == 13) != 0 {
		p = ih
		goto e
	}
	goto d
da:
	du = *(*int32)(unsafe.Add(a, uint32(c)+412))
	if base.B2i32(uint32(du-21) < 7)|base.B2i32(du == 6) != 0 {
		p = du
		goto e
	}
	goto d
dd:
	ig = 5
	or = *(*int32)(unsafe.Add(a, uint32(c)+412))
	if or == ig {
		p = ig
		goto e
	}
	goto d
dh:
	op = *(*int32)(unsafe.Add(a, uint32(c)+412))
	dt = op - 13
	if base.B2i32(7 < uint32(dt))|base.B2i32(int32(base.Ui32(int32(223))>>(uint(dt)%32))&1 == 0) != 0 {
		goto d
	}
	oq = *(*int32)(unsafe.Add(a, uint32(dt<<2)+uint32(_consts[47])))
	p = oq
	goto e
c7:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+412))
	if base.B2i32(ds == 10)|base.B2i32(ds == 30) != 0 {
		p = ds
		goto e
	}
	goto d
a:
	qc = *(*int32)(unsafe.Add(a, uint32(c)+412))
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = qc
	qd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < qd {
		goto i
	}
	goto ge
aI:
	*(*int32)(unsafe.Add(a, uint32(s))) = 25857492
	jS = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if jS != 25542640 {
		goto gh
	}
gi:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	if s != 25542640 {
		goto gj
	}
gk:
	goto a
c:
	qb = *(*int32)(unsafe.Add(a, uint32(c)+412))
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = qb
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = P
	goto c
aJ:
	m.StepsLeft = b - 1
	aG = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		P = jC
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aG)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aG))) = 25893144
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = aG
	bk = aG
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if jQ != 0 {
		bk = jQ
		goto gl
	}
	m.StepsLeft = b - 1
	af = Fn1061(m, 36)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	qa = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	jR = qa
gn:
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = jR
	goto a
gd:
	m.StepsLeft = b - 1
	Fn9971(m, c+336, l2)
	a = m.M
	b = m.StepsLeft
	p1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < p1 {
		goto c
	}
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+412))
	switch p2 - 3 {
	case 0, 3, 27:
		goto a
	default:
	case 6:
		goto gq
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	en = int32(*(*int16)(unsafe.Add(a, uint32(c)+352)))
	if en < 0 {
		goto gr
	}
	aF = en >> 5
gs:
	if aF == 0 {
		goto aK
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(c)+424))
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if en&2 != 0 {
		goto gt
	}
	jN = p7
gu:
	jO = 0
	if jO < aF {
		goto gv
	}
	jP = jO
gw:
	m.StepsLeft = b - 1
	p8 = Fn8749(m, p6+140, jN, aF>>31&aF, jP)
	a = m.M
	b = m.StepsLeft
aK:
	m.StepsLeft = b - 1
	Fn9971(m, c+336, l2)
	a = m.M
	b = m.StepsLeft
	p9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p9 <= 0 {
		goto gp
	}
	goto c
gc:
	m.StepsLeft = b - 1
	Fn9971(m, c+336, l2)
	a = m.M
	b = m.StepsLeft
	pS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < pS {
		goto c
	}
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pT = *(*int32)(unsafe.Add(a, uint32(c)+412))
	switch pT - 3 {
	case 0, 3, 27:
		goto a
	default:
	case 6:
		goto gy
	}
	pW = *(*int32)(unsafe.Add(a, uint32(c)+356))
	em = int32(*(*int16)(unsafe.Add(a, uint32(c)+352)))
	if em < 0 {
		goto gz
	}
	aE = em >> 5
gA:
	if aE == 0 {
		goto aL
	}
	pX = *(*int32)(unsafe.Add(a, uint32(c)+424))
	pY = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if em&2 != 0 {
		goto gB
	}
	jK = pY
gC:
	jL = 0
	if jL < aE {
		goto gD
	}
	jM = jL
gE:
	m.StepsLeft = b - 1
	pZ = Fn8749(m, pX+76, jK, aE>>31&aE, jM)
	a = m.M
	b = m.StepsLeft
aL:
	m.StepsLeft = b - 1
	Fn9971(m, c+336, l2)
	a = m.M
	b = m.StepsLeft
	p0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p0 <= 0 {
		goto gx
	}
	goto c
gF:
	*(*int32)(unsafe.Add(a, uint32(bO)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	pR = *(*int32)(unsafe.Add(a, uint32(bO)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = pR
	goto a
f5:
	jC = 7
	m.StepsLeft = b - 1
	j = Fn1061(m, 212)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		P = jC
		goto g
	}
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(j)+208)) = ee
	*(*uint16)(unsafe.Add(a, uint32(j)+204)) = uint16(ee)
	ef = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+144)) = uint16(ef)
	eg = 25837860
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = eg
	*(*uint16)(unsafe.Add(a, uint32(j)+80)) = uint16(ef)
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = eg
	*(*int64)(unsafe.Add(a, uint32(j)+68)) = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(ef)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(j))) = 25893160
	m.StepsLeft = b - 1
	pI = Fn8750(m, j+4, g, ee)
	a = m.M
	b = m.StepsLeft
	eh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if eh != 0 {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j
	goto aJ
gb:
	pH = *(*int32)(unsafe.Add(a, uint32(c)+420))
	*(*int32)(unsafe.Add(a, uint32(pH)+24)) = p
	goto a
f8:
	pG = *(*int32)(unsafe.Add(a, uint32(c)+420))
	*(*int32)(unsafe.Add(a, uint32(pG)+4)) = 1
	goto a
f4:
	jl = 65792
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+420))
	if d8 == 0 {
		P = jl
		goto g
	}
	jm = *(*int32)(unsafe.Add(a, uint32(d8)+16))
	if jm == 0 {
		P = jl
		goto g
	}
	pq = *(*int32)(unsafe.Add(a, uint32(jm)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = pq
	H = *(*int32)(unsafe.Add(a, uint32(d8)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if base.B2i32(-1 <= ad)&base.B2i32(ad < b4) != 0 {
		ea = ad
		goto aM
	}
	if ad <= -2 {
		goto gH
	}
	if ad < b4 {
		ea = ad
		goto aM
	}
	bh = *(*int32)(unsafe.Add(a, uint32(H)+12))
	jn = 0
	if base.B2i32(bh <= jn)|base.B2i32(ad < bh) == jn {
		goto gI
	}
	if 1073741824 <= b4 {
		goto gJ
	}
	jo = 1
	jp = b4 << (uint(jo) % 32)
	jq = ad + jo
	if jq < jp {
		goto gK
	}
	b5 = jq
gL:
	if b5 < bh {
		goto gM
	}
	jr = bh
gN:
	if 0 < bh {
		goto gO
	}
	b6 = b5
gP:
	if 536870912 <= b6 {
		goto gQ
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	b7 = b6 << 2
	js = 25542640
	if d9 == js {
		goto gR
	}
	if b7 == 0 {
		goto gS
	}
	m.StepsLeft = b - 1
	ps = Fn1064(m, d9, b7)
	a = m.M
	b = m.StepsLeft
	jt = ps
gT:
	b8 = jt
aN:
	if b8 == 0 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = b8
	pt = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ea = pt
aM:
	pu = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(pu+ea<<2))) = -1
	pv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = pv + 1
A:
	ju = *(*int32)(unsafe.Add(a, uint32(c)+420))
	pw = *(*int32)(unsafe.Add(a, uint32(ju)+16))
	px = *(*int32)(unsafe.Add(a, uint32(pw)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = px
	I = *(*int32)(unsafe.Add(a, uint32(ju)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(I)+4))
	py = base.B2i32(ae < -1)
	pz = base.B2i32(ae < b9)
	if base.B2i32(py == 0)&pz != 0 {
		ed = ae
		goto aO
	}
	pA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < pA {
		goto c
	}
	eb = 1
	if ae < -1 {
		P = eb
		goto g
	}
	if ae < b9 {
		ed = ae
		goto aO
	}
	bi = *(*int32)(unsafe.Add(a, uint32(I)+12))
	jv = 0
	if base.B2i32(bi <= jv)|base.B2i32(ae < bi) == jv {
		goto gV
	}
	if 1073741823 < b9 {
		P = eb
		goto g
	}
	jw = 1
	jx = b9 << (uint(jw) % 32)
	jy = ae + jw
	if jy < jx {
		goto gW
	}
	ca = jy
gX:
	if ca < bi {
		goto gY
	}
	jz = bi
gZ:
	if 0 < bi {
		goto g0
	}
	cb = ca
g1:
	if 536870911 < cb {
		P = eb
		goto g
	}
	ec = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cc = cb << 2
	jA = 25542640
	if ec == jA {
		goto g2
	}
	if cc == 0 {
		goto g3
	}
	m.StepsLeft = b - 1
	pC = Fn1064(m, ec, cc)
	a = m.M
	b = m.StepsLeft
	jB = pC
g4:
	cd = jB
aP:
	if cd == 0 {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = cd
	pD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ed = pD
aO:
	pE = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(pE+ed<<2))) = -1
	pF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = pF + 1
	goto a
f3:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+420))
	oY = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if oY != 1 {
		goto aQ
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	if oZ != -1 {
		goto aQ
	}
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = dC
	iI = c + 268
	ap = *(*int32)(unsafe.Add(a, uint32(iI)))
	o0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	iK = base.I32_extend16_s(iJ)
	if iK < dC {
		goto g6
	}
	a4 = iK >> 5
g7:
	if ap < a4 {
		goto g8
	}
	dD = ap
g9:
	o1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if iJ&2 != 0 {
		goto ha
	}
	iL = o1
hb:
	a5 = 0
	a6 = ap<<1 + iL + 2
	dE = dC
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a5+(ap-dD) == 0 {
		goto hd
	}
	dF = a5 + ap
	if uint32(a4) <= uint32(dF) {
		Z = 65535
		goto k
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(a6-2))))
	if J&63488 != 55296 {
		Z = J
		goto k
	}
	if J&1024 == 0 {
		goto he
	}
	if dF <= 0 {
		Z = J
		goto k
	}
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(a6-4))))
	if iN&64512 != 55296 {
		Z = J
		goto k
	}
	Z = J + iN<<10 - 56613888
k:
	m.StepsLeft = b - 1
	iO = Fn8559(m, Z)
	a = m.M
	b = m.StepsLeft
	if iO < 0 {
		dG = dF
		goto aR
	}
	ke = base.I64_extend_i32_u(iO) + base.I64_extend_i32_s(dE)*10
	if ke <= 2147483647 {
		a5 = a5 + 1
		a6 = a6 + 2
		dE = base.I32_wrap_i64(ke)
		goto hc
	}
	b1 = -1
aS:
	if b1 == -1 {
		goto hf
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(c)+420))
	*(*int32)(unsafe.Add(a, uint32(o2)+8)) = b1
	goto a
aH:
	ir = *(*int32)(unsafe.Add(a, uint32(c)+420))
	oE = *(*int32)(unsafe.Add(a, uint32(ir)+16))
	if oE != 0 {
		goto hg
	}
	m.StepsLeft = b - 1
	s = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto hh
	}
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = 25857492
	is = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = is
	m.StepsLeft = b - 1
	it = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = it
	if it == is {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 8
	oG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < oG {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ir)+16)) = s
	oH = *(*int32)(unsafe.Add(a, uint32(c)+420))
	F = *(*int32)(unsafe.Add(a, uint32(oH)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(F)+8))
	X = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if base.B2i32(-1 <= X)&base.B2i32(X < bR) != 0 {
		dy = X
		goto aT
	}
	oI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < oI {
		goto t
	}
	if X <= -2 {
		goto hj
	}
	if X < bR {
		dy = X
		goto aT
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	iu = 0
	if base.B2i32(a2 <= iu)|base.B2i32(X < a2) == iu {
		goto hk
	}
	if 1073741824 <= bR {
		goto hl
	}
	iv = 1
	iw = bR << (uint(iv) % 32)
	ix = X + iv
	if ix < iw {
		goto hm
	}
	bS = ix
hn:
	if bS < a2 {
		goto ho
	}
	iy = a2
hp:
	if 0 < a2 {
		goto hq
	}
	bT = bS
hr:
	if 536870912 <= bT {
		goto hs
	}
	dx = *(*int32)(unsafe.Add(a, uint32(F)+16))
	bU = bT << 2
	iz = 25542640
	if dx == iz {
		goto ht
	}
	if bU == 0 {
		goto hu
	}
	m.StepsLeft = b - 1
	oK = Fn1064(m, dx, bU)
	a = m.M
	b = m.StepsLeft
	iA = oK
hv:
	bV = iA
aU:
	if bV == 0 {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bV
	oL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dy = oL
aT:
	oM = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(oM+dy<<2))) = -1
	oN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = oN + 1
t:
	oO = *(*int32)(unsafe.Add(a, uint32(c)+420))
	G = *(*int32)(unsafe.Add(a, uint32(oO)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(G)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if base.B2i32(-1 <= Y)&base.B2i32(Y < bW) != 0 {
		dA = Y
		goto aV
	}
	oP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < oP {
		goto u
	}
	if Y <= -2 {
		goto hx
	}
	if Y < bW {
		dA = Y
		goto aV
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	iB = 0
	if base.B2i32(a3 <= iB)|base.B2i32(Y < a3) == iB {
		goto hy
	}
	if 1073741824 <= bW {
		goto hz
	}
	iC = 1
	iD = bW << (uint(iC) % 32)
	iE = Y + iC
	if iE < iD {
		goto hA
	}
	bX = iE
hB:
	if bX < a3 {
		goto hC
	}
	iF = a3
hD:
	if 0 < a3 {
		goto hE
	}
	bY = bX
hF:
	if 536870912 <= bY {
		goto hG
	}
	dz = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bZ = bY << 2
	iG = 25542640
	if dz == iG {
		goto hH
	}
	if bZ == 0 {
		goto hI
	}
	m.StepsLeft = b - 1
	oR = Fn1064(m, dz, bZ)
	a = m.M
	b = m.StepsLeft
	iH = oR
hJ:
	b0 = iH
aW:
	if b0 == 0 {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = b0
	oS = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dA = oS
aV:
	oT = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(oT+dA<<2))) = -1
	oU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = oU + 1
u:
	*(*int64)(unsafe.Add(a, uint32(c)+428)) = 4294967296
	oV = *(*int32)(unsafe.Add(a, uint32(c)+420))
	*(*int32)(unsafe.Add(a, uint32(oV)+12)) = 2147483647
	oW = *(*int32)(unsafe.Add(a, uint32(c)+420))
	oX = *(*int32)(unsafe.Add(a, uint32(c)+412))
	*(*uint8)(unsafe.Add(a, uint32(oW)+21)) = uint8(base.B2i32(oX != 19))
	goto a
ga:
	oC = *(*int32)(unsafe.Add(a, uint32(c)+420))
	oD = 1
	*(*uint8)(unsafe.Add(a, uint32(oC)+20)) = uint8(oD)
	goto aH
f9:
	oA = *(*int32)(unsafe.Add(a, uint32(c)+420))
	oB = 1
	*(*uint8)(unsafe.Add(a, uint32(oA)+20)) = uint8(oB)
	goto a
f7:
	ox = *(*int32)(unsafe.Add(a, uint32(c)+424))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+72))
	bP = oy
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if io != 0 {
		bP = io
		goto hL
	}
	m.StepsLeft = b - 1
	V = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto hM
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(V))) = 25893144
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bQ
	ip = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if bQ < ip {
		goto hN
	}
	a1 = V
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if iq != 0 {
		a1 = iq
		goto hO
	}
	m.StepsLeft = b - 1
	W = Fn1061(m, 36)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	oz = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = oz
	goto a
f6:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+420))
	in = *(*int32)(unsafe.Add(a, uint32(bO)+32))
	if 0 < in {
		goto hQ
	}
	m.StepsLeft = b - 1
	U = Fn1061(m, 36)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto gF
	}
	kc = 0
	*(*int64)(unsafe.Add(a, uint32(U)+28)) = kc
	*(*int64)(unsafe.Add(a, uint32(U)+12)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(U))) = 25893128
	*(*int64)(unsafe.Add(a, uint32(U)+20)) = kc
	*(*int32)(unsafe.Add(a, uint32(bO)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = U
	goto a
hQ:
	*(*int32)(unsafe.Add(a, uint32(l2))) = in
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = 0
	goto a
hM:
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto c
hN:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ip
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = 0
	goto a
hP:
	kd = 0
	*(*int64)(unsafe.Add(a, uint32(W)+28)) = kd
	*(*int64)(unsafe.Add(a, uint32(W)+12)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(W))) = 25893128
	*(*int64)(unsafe.Add(a, uint32(W)+20)) = kd
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = W
	goto a
hg:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65792
	goto c
hh:
	oF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < oF {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto c
hi:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto aI
hj:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto t
hk:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	goto t
hl:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto t
hm:
	bS = iw
	goto hn
ho:
	iy = bS
	goto hp
hq:
	bT = iy
	goto hr
hs:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto t
ht:
	if bU == 0 {
		iA = iz
		goto hv
	}
	m.StepsLeft = b - 1
	oJ = Fn1061(m, bU)
	a = m.M
	b = m.StepsLeft
	bV = oJ
	goto aU
hu:
	m.StepsLeft = b - 1
	Fn1062(m, dx)
	a = m.M
	b = m.StepsLeft
	bV = 25542640
	goto aU
hw:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto t
hx:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto u
hy:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	goto u
hz:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto u
hA:
	bX = iD
	goto hB
hC:
	iF = bX
	goto hD
hE:
	bY = iF
	goto hF
hG:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto u
hH:
	if bZ == 0 {
		iH = iG
		goto hJ
	}
	m.StepsLeft = b - 1
	oQ = Fn1061(m, bZ)
	a = m.M
	b = m.StepsLeft
	b0 = oQ
	goto aW
hI:
	m.StepsLeft = b - 1
	Fn1062(m, dz)
	a = m.M
	b = m.StepsLeft
	b0 = 25542640
	goto aW
hK:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto u
aQ:
	dH = *(*int32)(unsafe.Add(a, uint32(dB)+16))
	if dH == 0 {
		goto hR
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)+428))
	if dN < 0 {
		goto ap
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if o6 <= dN {
		goto ap
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(dH)+16))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7+dN<<2)))
	if o8 != -1 {
		goto ap
	}
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = dO
	iW = c + 268
	ar = *(*int32)(unsafe.Add(a, uint32(iW)))
	o9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	iY = base.I32_extend16_s(iX)
	if iY < dO {
		goto hS
	}
	ba = iY >> 5
hT:
	if ar < ba {
		goto hU
	}
	dP = ar
hV:
	pa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if iX&2 != 0 {
		goto hW
	}
	iZ = pa
hX:
	bb = 0
	bc = ar<<1 + iZ + 2
	dQ = dO
hY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bb+(ar-dP) == 0 {
		goto hZ
	}
	dR = bb + ar
	if uint32(ba) <= uint32(dR) {
		ab = 65535
		goto l
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(bc-2))))
	if L&63488 != 55296 {
		ab = L
		goto l
	}
	if L&1024 == 0 {
		goto h0
	}
	if dR <= 0 {
		ab = L
		goto l
	}
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(bc-4))))
	if i1&64512 != 55296 {
		ab = L
		goto l
	}
	ab = L + i1<<10 - 56613888
l:
	m.StepsLeft = b - 1
	i2 = Fn8559(m, ab)
	a = m.M
	b = m.StepsLeft
	if i2 < 0 {
		dS = dR
		goto aX
	}
	kg = base.I64_extend_i32_u(i2) + base.I64_extend_i32_s(dQ)*10
	if kg <= 2147483647 {
		bb = bb + 1
		bc = bc + 2
		dQ = base.I32_wrap_i64(kg)
		goto hY
	}
	bd = -1
aY:
	if bd == -1 {
		goto h1
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+428))
	i3 = 0
	pb = *(*int32)(unsafe.Add(a, uint32(c)+420))
	dU = *(*int32)(unsafe.Add(a, uint32(pb)+16))
	i4 = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	if base.B2i32(dT < i3)|base.B2i32(i4 <= dT) == i3 {
		goto h2
	}
	i6 = i4
	i7 = dU
h3:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+432))
	if base.B2i32(dV < 0)|base.B2i32(i6 <= dV) != 0 {
		goto a
	}
	pf = *(*int32)(unsafe.Add(a, uint32(i7)+16))
	*(*int32)(unsafe.Add(a, uint32(pf+dV<<2))) = bd
	goto a
g6:
	a4 = o0
	goto g7
g8:
	dD = a4
	goto g9
ha:
	iL = c + 354
	goto hb
aR:
	if ap == dG {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(iI))) = dG
	b1 = dE
	goto aS
hd:
	dG = dD
	goto aR
he:
	if a5+(ap-a4+1) == 0 {
		Z = J
		goto k
	}
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if iM&64512 != 56320 {
		Z = J
		goto k
	}
	Z = J<<10 + iM - 56613888
	goto k
h4:
	b1 = -1
	goto aS
hf:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65792
	goto c
hR:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = dI
	iP = c + 268
	aq = *(*int32)(unsafe.Add(a, uint32(iP)))
	o3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	iR = base.I32_extend16_s(iQ)
	if iR < dI {
		goto h5
	}
	a7 = iR >> 5
h6:
	if aq < a7 {
		goto h7
	}
	dJ = aq
h8:
	o4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if iQ&2 != 0 {
		goto h9
	}
	iS = o4
ia:
	a8 = 0
	a9 = aq<<1 + iS + 2
	dK = dI
ib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8+(aq-dJ) == 0 {
		goto ic
	}
	dL = a8 + aq
	if uint32(a7) <= uint32(dL) {
		aa = 65535
		goto m
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(a9-2))))
	if K&63488 != 55296 {
		aa = K
		goto m
	}
	if K&1024 == 0 {
		goto id
	}
	if dL <= 0 {
		aa = K
		goto m
	}
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(a9-4))))
	if iU&64512 != 55296 {
		aa = K
		goto m
	}
	aa = K + iU<<10 - 56613888
m:
	m.StepsLeft = b - 1
	iV = Fn8559(m, aa)
	a = m.M
	b = m.StepsLeft
	if iV < 0 {
		dM = dL
		goto aZ
	}
	kf = base.I64_extend_i32_u(iV) + base.I64_extend_i32_s(dK)*10
	if kf <= 2147483647 {
		a8 = a8 + 1
		a9 = a9 + 2
		dK = base.I32_wrap_i64(kf)
		goto ib
	}
	b2 = -1
a0:
	if b2 == -1 {
		goto ie
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(c)+420))
	*(*int32)(unsafe.Add(a, uint32(o5)+12)) = b2
	goto a
h5:
	a7 = o3
	goto h6
h7:
	dJ = a7
	goto h8
h9:
	iS = c + 354
	goto ia
aZ:
	if aq == dM {
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(iP))) = dM
	b2 = dK
	goto a0
ic:
	dM = dJ
	goto aZ
id:
	if a8+(aq-a7+1) == 0 {
		aa = K
		goto m
	}
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if iT&64512 != 56320 {
		aa = K
		goto m
	}
	aa = K<<10 + iT - 56613888
	goto m
ig:
	b2 = -1
	goto a0
ie:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65792
	goto c
ap:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = dW
	i8 = 65792
	i9 = c + 268
	as = *(*int32)(unsafe.Add(a, uint32(i9)))
	pg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	jb = base.I32_extend16_s(ja)
	if jb < dW {
		goto ih
	}
	be = jb >> 5
ii:
	if as < be {
		goto ij
	}
	dX = as
ik:
	ph = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ja&2 != 0 {
		goto il
	}
	jc = ph
im:
	bf = 0
	bg = as<<1 + jc + 2
	dY = dW
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf+(as-dX) == 0 {
		goto io
	}
	dZ = bf + as
	if uint32(be) <= uint32(dZ) {
		ac = 65535
		goto n
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(bg-2))))
	if N&63488 != 55296 {
		ac = N
		goto n
	}
	if N&1024 == 0 {
		goto ip
	}
	if dZ <= 0 {
		ac = N
		goto n
	}
	je = int32(*(*uint16)(unsafe.Add(a, uint32(bg-4))))
	if je&64512 != 55296 {
		ac = N
		goto n
	}
	ac = N + je<<10 - 56613888
n:
	m.StepsLeft = b - 1
	jf = Fn8559(m, ac)
	a = m.M
	b = m.StepsLeft
	if jf < 0 {
		d0 = dZ
		goto a1
	}
	kh = base.I64_extend_i32_u(jf) + base.I64_extend_i32_s(dY)*10
	if kh <= 2147483647 {
		bf = bf + 1
		bg = bg + 2
		dY = base.I32_wrap_i64(kh)
		goto in
	}
	b3 = -1
a2:
	if b3 == -1 {
		P = i8
		goto g
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+432))
	jg = 0
	pi = *(*int32)(unsafe.Add(a, uint32(c)+420))
	d2 = *(*int32)(unsafe.Add(a, uint32(pi)+16))
	jh = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	if base.B2i32(d1 < jg)|base.B2i32(jh <= d1) == jg {
		goto iq
	}
	d3 = jh
	d4 = d2
ir:
	jj = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+428))
	if d5 < jj {
		d6 = jj
		goto a3
	}
	if d3 <= d5 {
		d6 = 0
		goto a3
	}
	pm = *(*int32)(unsafe.Add(a, uint32(d4)+16))
	pn = *(*int32)(unsafe.Add(a, uint32(pm+d5<<2)))
	d6 = pn
a3:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+432))
	if base.B2i32(d7 < 0)|base.B2i32(d3 <= d7) != 0 {
		goto is
	}
	po = *(*int32)(unsafe.Add(a, uint32(d4)+16))
	pp = *(*int32)(unsafe.Add(a, uint32(po+d7<<2)))
	jk = pp
it:
	if d6 <= jk {
		goto a
	}
	P = i8
	goto g
hS:
	ba = o9
	goto hT
hU:
	dP = ba
	goto hV
hW:
	iZ = c + 354
	goto hX
aX:
	if ar == dS {
		goto iu
	}
	*(*int32)(unsafe.Add(a, uint32(iW))) = dS
	bd = dQ
	goto aY
hZ:
	dS = dP
	goto aX
h0:
	if bb+(ar-ba+1) == 0 {
		ab = L
		goto l
	}
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	if i0&64512 != 56320 {
		ab = L
		goto l
	}
	ab = L<<10 + i0 - 56613888
	goto l
iu:
	bd = -1
	goto aY
h1:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65792
	goto c
h2:
	pc = *(*int32)(unsafe.Add(a, uint32(dU)+16))
	*(*int32)(unsafe.Add(a, uint32(pc+dT<<2))) = bd
	pd = *(*int32)(unsafe.Add(a, uint32(c)+420))
	i5 = *(*int32)(unsafe.Add(a, uint32(pd)+16))
	pe = *(*int32)(unsafe.Add(a, uint32(i5)+4))
	i6 = pe
	i7 = i5
	goto h3
ih:
	be = pg
	goto ii
ij:
	dX = be
	goto ik
il:
	jc = c + 354
	goto im
a1:
	if as == d0 {
		goto iv
	}
	*(*int32)(unsafe.Add(a, uint32(i9))) = d0
	b3 = dY
	goto a2
io:
	d0 = dX
	goto a1
ip:
	if bf+(as-be+1) == 0 {
		ac = N
		goto n
	}
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	if jd&64512 != 56320 {
		ac = N
		goto n
	}
	ac = N<<10 + jd - 56613888
	goto n
iv:
	b3 = -1
	goto a2
iq:
	pj = *(*int32)(unsafe.Add(a, uint32(d2)+16))
	*(*int32)(unsafe.Add(a, uint32(pj+d1<<2))) = b3
	pk = *(*int32)(unsafe.Add(a, uint32(c)+420))
	ji = *(*int32)(unsafe.Add(a, uint32(pk)+16))
	pl = *(*int32)(unsafe.Add(a, uint32(ji)+4))
	d3 = pl
	d4 = ji
	goto ir
is:
	jk = 0
	goto it
gH:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto A
gI:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	goto A
gJ:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto A
gK:
	b5 = jp
	goto gL
gM:
	jr = b5
	goto gN
gO:
	b6 = jr
	goto gP
gQ:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto A
gR:
	if b7 == 0 {
		jt = js
		goto gT
	}
	m.StepsLeft = b - 1
	pr = Fn1061(m, b7)
	a = m.M
	b = m.StepsLeft
	b8 = pr
	goto aN
gS:
	m.StepsLeft = b - 1
	Fn1062(m, d9)
	a = m.M
	b = m.StepsLeft
	b8 = 25542640
	goto aN
gU:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto A
gV:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	goto c
gW:
	ca = jx
	goto gX
gY:
	jz = ca
	goto gZ
g0:
	cb = jz
	goto g1
g2:
	if cc == 0 {
		jB = jA
		goto g4
	}
	m.StepsLeft = b - 1
	pB = Fn1061(m, cc)
	a = m.M
	b = m.StepsLeft
	cd = pB
	goto aP
g3:
	m.StepsLeft = b - 1
	Fn1062(m, ec)
	a = m.M
	b = m.StepsLeft
	cd = 25542640
	goto aP
g5:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto c
gG:
	jD = eh + 68
	ei = 0
	jE = *(*int32)(unsafe.Add(a, uint32(eh)+68))
	if jE == ei {
		ek = jD
		el = ei
		goto a4
	}
	bj = jE
	ce = jD
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+8)))
	if jF&1 != 0 {
		goto B
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ej = base.I32_extend16_s(jF)
	if ej < 0 {
		goto ix
	}
	O = ej >> 5
iy:
	if O <= 0 {
		goto o
	}
	pK = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	if ej&2 != 0 {
		goto iz
	}
	jG = pK
iA:
	aD = O>>31&O<<1 + jG
	if aD == 25893106 {
		goto o
	}
	pL = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if pL != 111 {
		goto B
	}
	if uint32(O) < 2 {
		goto o
	}
	pM = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+2)))
	if pM != 116 {
		goto B
	}
	if O == 2 {
		goto o
	}
	pN = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+4)))
	if pN != 104 {
		goto B
	}
	if uint32(O) < 4 {
		goto o
	}
	pO = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+6)))
	if pO != 101 {
		goto B
	}
	if O == 4 {
		goto o
	}
	pP = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+8)))
	if pP == 114 {
		goto o
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25893106
iB:
	jH = *(*int32)(unsafe.Add(a, uint32(ce)))
	jI = jH + 68
	jJ = *(*int32)(unsafe.Add(a, uint32(jH)+68))
	if jJ != 0 {
		bj = jJ
		ce = jI
		goto iw
	}
	ek = jI
	el = ei
a4:
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = el
	*(*int32)(unsafe.Add(a, uint32(ek))) = j
	goto aJ
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25893106
	if O != 5 {
		goto iB
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(ce)))
	ek = ce
	el = pQ
	goto a4
ix:
	O = pJ
	goto iy
iz:
	jG = bj + 10
	goto iA
gy:
	pU = *(*int32)(unsafe.Add(a, uint32(c)+424))
	pV = 1
	*(*uint8)(unsafe.Add(a, uint32(pU)+204)) = uint8(pV)
	goto aL
gz:
	aE = pW
	goto gA
gB:
	jK = n
	goto gC
gD:
	jM = aE
	goto gE
gq:
	p3 = *(*int32)(unsafe.Add(a, uint32(c)+424))
	p4 = 1
	*(*uint8)(unsafe.Add(a, uint32(p3)+205)) = uint8(p4)
	goto aK
gr:
	aF = p5
	goto gs
gt:
	jN = n
	goto gu
gv:
	jP = aF
	goto gw
gm:
	ki = 0
	*(*int64)(unsafe.Add(a, uint32(af)+28)) = ki
	*(*int64)(unsafe.Add(a, uint32(af)+12)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(af))) = 25893128
	*(*int64)(unsafe.Add(a, uint32(af)+20)) = ki
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = af
	jR = af
	goto gn
gh:
	m.StepsLeft = b - 1
	Fn1062(m, jS)
	a = m.M
	b = m.StepsLeft
	goto gi
gj:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto gk
gf:
	jV = qf
	goto gg
di:
	jW = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(ag))) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(c)+272))
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = jX
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+276)))
	*(*uint8)(unsafe.Add(a, uint32(ag)+8)) = uint8(qg)
	eo = c + 280
	if jW == eo {
		goto iC
	}
	qh = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+276)) = uint8(qh)
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = eo
a5:
	qi = *(*int32)(unsafe.Add(a, uint32(c)+316))
	*(*int32)(unsafe.Add(a, uint32(ag)+48)) = qi
	goto at
iC:
	jY = 12
	jZ = ag + jY
	*(*int32)(unsafe.Add(a, uint32(ag))) = jZ
	j0 = jX * jY
	if j0 == 0 {
		goto a5
	}
	base.MemoryCopy(m, jZ, eo, j0)
	goto a5
}
func Fn10483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, tR, w, H, gF, gG, bc, tS, gH, tT, tU, gI, tV, tW, tX, B int32
	var tY, tZ, t0, t1, gJ, gK, t2, gL, gM, t3, cq, t4, t5, gN, t6, t7 int32
	var gO, cr, t8, t9, ua, ub, an, ao, gP, gQ, uc, l, cs, gR, gS, gT int32
	var gU, gV, gW, bd, ud, ue, ap, gX, gY, uf, ug, gZ, g0, be, ct, uh int32
	var bf, bg, ui, uj, aG, cu, g1, cv, g2, cw, bh, uk, ul, aH, cx, g3 int32
	var cy, g4, um, un, uo, bi, g5, cz, cA, v, E, g6, g7, cB, F, n int32
	var g8, ab, bj, aI, y, g9, bk, aJ, aK, bl, aL, ha, cC, up, uq, aM int32
	var ac, ur, aN, aq, us, hb, hc, bm, cD, hd, he, hf, ut, ad, G, ae int32
	var hg, hh, bn, hi, cE, hj, cF, hk, cG, cH, hl, uu, hm, cI, hn, ho int32
	var hp, cJ, cK, bo, bp, bq, aO, hq, hr, cL, cM, br, hs, ht, uv, uw int32
	var cN, hu, ux, uy, uz, uA, uB, uC, hv, cO, cP, cQ, bs, af, bt, hw int32
	var uD, cR, aP, uE, aQ, hx, uF, bu, bv, hy, uG, uH, uI, cS, hz, bw int32
	var cT, hA, cU, aR, ag, hB, uJ, ar, bx, uK, aS, K, hC, by, as, hD int32
	var bz, bA, uL, cV, uM, uN, uO, aT, hE, aU, aV, hF, cW, cX, uP, bB int32
	var cY, bC, uQ, uR, cZ, aW, uS, hG, c0, bD, uT, A, hH, uU, hI, uV int32
	var uW, uX, bE, uY, c1, hJ, hK, bF, hL, at, uZ, bG, L, hM, hN, c2 int32
	var u0, hO, hP, T, u1, c3, c4, hQ, u2, aX, u3, bH, N, U, hR, bI int32
	var u4, c5, c6, aY, bJ, u5, hS, hT, au, hU, hV, aZ, c7, a0, hW, c8 int32
	var hX, av, hY, u6, hZ, u7, u8, u9, h0, a1, I, O, va, h1, vb, h2 int32
	var vc, vd, c9, h3, da, db, bK, ve, bL, vf, h4, aw, h5, bM, bN, h6 int32
	var aj, h7, vg, h8, h9, dc, ia, vh, x, vi, vj, bO, vk, o, ib, ic int32
	var vl, id, vm, vn, vo, ie, vp, ig, vq, ih, ii, vr, ij, vs, vt, vu int32
	var ik, vv, il, vw, im, in, io, vx, ip, vy, vz, vA, iq, vB, ir, vC int32
	var is, bP, it, iu, vD, vE, vF, vG, vH, vI, iv, iw, vJ, dd, ix, iy int32
	var iz, iA, iB, iC, bQ, iD, vK, vL, vM, P, vN, de, df, iE, a2, iF int32
	var vO, iG, vP, ak, iH, bR, dg, iI, dh, vQ, vR, vS, di, vT, bS, bT int32
	var iJ, vU, iK, bU, iL, dj, vV, bV, bW, iM, bX, iN, dk, vW, dl, dm int32
	var ax, vX, dn, do, iO, iP, iQ, vY, iR, vZ, iS, v0, iT, dp, bY, bZ int32
	var b0, dq, iU, a3, v1, dr, al, v2, ds, b1, v3, iV, iW, dt, a4, b2 int32
	var v4, iX, iY, iZ, i0, b3, i1, a5, du, dv, dw, dx, a6, b4, b5, b6 int32
	var b7, b8, i2, i3, dy, dz, Q, a7, d, am, R, g, ay, az, aA, aB int32
	var v5, dA, i4, v6, i5, v7, i6, v8, v9, wa, wb, dB, a8, wc, dC, i7 int32
	var dD, i8, dE, dF, b9, wd, i9, ja, ah, c, a9, e, aC, jb, we, wf int32
	var wg, jc, jd, wh, wi, wj, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt int32
	var wu, wv, ww, wx, wy, wz, wA, wB, wC, wD, wE, wF, wG, wH, wI, wJ int32
	var wK, wL, wM, wN, wO, wP, wQ, wR, wS, wT, wU, wV, wW, wX, dG, wY int32
	var dH, dI, h, wZ, je, jf, w0, w1, w2, w3, w4, w5, w6, w7, w8, w9 int32
	var xa, xb, xc, xd, xe, xf, xg, xh, xi, xj, xk, xl, xm, xn, xo, xp int32
	var xq, xr, xs, xt, xu, xv, xw, xx, xy, xz, xA, xB, xC, xD, xE, xF int32
	var xG, dJ, xH, dK, dL, i, xI, jg, ca, xJ, xK, xL, dM, xM, jh, ji int32
	var jj, xN, xO, jk, xP, xQ, xR, dN, jl, xS, xT, xU, jm, xV, jn, jo int32
	var jp, jq, xW, xX, jr, xY, xZ, x0, js, jt, ju, ai, cb, jv, x1, cc int32
	var cd, x2, x3, jw, x4, jx, x5, p, ce, x6, jy, jz, jA, dO, jB, jC int32
	var jD, jE, dP, jF, jG, jH, jI, dQ, jJ, jK, jL, jM, dR, jN, jO, jP int32
	var jQ, dS, jR, jS, jT, jU, dT, jV, jW, jX, jY, dU, jZ, j0, j1, j2 int32
	var dV, j3, j4, j5, j6, dW, j7, j8, j9, ka, dX, kb, kc, kd, ke, dY int32
	var kf, kg, kh, ki, dZ, kj, kk, kl, km, d0, kn, ko, kp, kq, d1, kr int32
	var ks, kt, ku, d2, kv, kw, kx, ky, d3, kz, kA, kB, kC, d4, kD, kE int32
	var kF, kG, d5, kH, kI, kJ, kK, d6, kL, kM, kN, kO, d7, kP, kQ, kR int32
	var kS, d8, kT, kU, kV, kW, d9, kX, ea, x7, kY, kZ, k0, eb, k1, k2 int32
	var k3, x8, x9, ya, ec, yb, yc, yd, k4, ye, yf, yg, k5, k6, k7, k8 int32
	var yh, yi, yj, yk, yl, ym, cf, yn, k9, la, yo, yp, yq, yr, ys, yt int32
	var yu, yv, yw, yx, yy, yz, yA, yB, yC, yD, yE, yF, yG, yH, yI, yJ int32
	var yK, yL, yM, yN, yO, yP, yQ, yR, yS, yT, yU, yV, yW, yX, yY, yZ int32
	var y0, y1, y2, y3, y4, ed, y5, ee, ef, j, y6, lb, lc, y7, y8, y9 int32
	var za, zb, zc, zd, ze, zf, zg, zh, zi, zj, zk, zl, zm, zn, zo, zp int32
	var zq, zr, zs, zt, zu, zv, zw, zx, zy, zz, zA, zB, zC, zD, zE, zF int32
	var zG, zH, zI, zJ, zK, zL, zM, zN, eg, zO, eh, ei, k, zP, ld, ej int32
	var le, lf, zQ, zR, W, zS, zT, zU, zV, zW, lg, lh, zX, zY, zZ, z0 int32
	var z1, z2, li, z3, lj, z4, q, cg, z5, lk, ll, lm, ek, ln, lo, lp int32
	var lq, el, lr, ls, lt, lu, em, lv, lw, lx, ly, en, lz, lA, lB, lC int32
	var eo, lD, lE, lF, lG, ep, lH, lI, lJ, lK, eq, lL, lM, lN, lO, er int32
	var lP, lQ, lR, lS, es, lT, lU, lV, lW, et, lX, lY, lZ, l4, eu, l5 int32
	var l6, l7, l8, ev, l9, ma, mb, mc, ew, md, me, mf, mg, ex, mh, mi int32
	var mj, mk, ey, ml, mm, mn, mo, ez, mp, mq, mr, ms, eA, mt, mu, mv int32
	var mw, eB, mx, my, mz, mA, eC, mB, mC, mD, mE, eD, mF, mG, mH, mI int32
	var eE, mJ, mK, mL, mM, eF, mN, eG, z6, mO, mP, mQ, eH, mR, mS, mT int32
	var z7, z8, z9, eI, Aa, Ab, Ac, Ad, Ae, Af, mU, Ag, Ah, f, X, Ai int32
	var Aj, mV, Ak, mW, Al, J, Am, An, Ao, mX, Ap, mY, Aq, r, ch, Ar int32
	var mZ, m0, m1, eJ, m2, m3, m4, m5, eK, m6, m7, m8, m9, eL, na, nb int32
	var nc, nd, eM, ne, nf, ng, nh, eN, ni, nj, nk, nl, eO, nm, nn, no int32
	var np, eP, nq, nr, ns, nt, eQ, nu, nv, nw, nx, eR, ny, nz, nA, nB int32
	var eS, nC, nD, nE, nF, eT, nG, nH, nI, nJ, eU, nK, nL, nM, nN, eV int32
	var nO, nP, nQ, nR, eW, nS, nT, nU, nV, eX, nW, nX, nY, nZ, eY, n0 int32
	var n1, n2, n3, eZ, n4, n5, n6, n7, e0, n8, n9, oa, ob, e1, oc, od int32
	var oe, of, e2, og, oh, oi, oj, e3, ok, ol, om, on, e4, oo, e5, As int32
	var op, oq, or, e6, os, ot, ou, At, Au, Av, e7, e8, Aw, ov, Ax, ow int32
	var Ay, s, ci, Az, ox, oy, oz, e9, oA, oB, oC, oD, fa, oE, oF, oG int32
	var oH, fb, oI, oJ, oK, oL, fc, oM, oN, oO, oP, fd, oQ, oR, oS, oT int32
	var fe, oU, oV, oW, oX, ff, oY, oZ, o0, o1, fg, o2, o3, o4, o5, fh int32
	var o6, o7, o8, o9, fi, pa, pb, pc, pd, fj, pe, pf, pg, ph, fk, pi int32
	var pj, pk, pl, fl, pm, pn, po, pp, fm, pq, pr, ps, pt, fn, pu, pv int32
	var pw, px, fo, py, pz, pA, pB, fp, pC, pD, pE, pF, fq, pG, pH, pI int32
	var pJ, fr, pK, pL, pM, pN, fs, pO, pP, pQ, pR, ft, pS, pT, pU, pV int32
	var fu, pW, fv, AA, pX, pY, pZ, fw, p0, p1, p2, AB, AC, AD, AE, fx int32
	var p3, AF, AG, AH, AI, AJ, p4, p5, AK, AL, p6, AM, AN, AO, AP, p7 int32
	var AQ, p8, AR, AS, AT, AU, p9, AV, AW, AX, AY, qa, AZ, A0, A1, cj int32
	var fy, A2, A3, fz, A4, A5, A6, A7, A8, ck, qb, fA, A9, Ba, Bb, Bc int32
	var qc, Bd, qd, Be, t, cl, Bf, qe, qf, qg, fB, qh, qi, qj, qk, fC int32
	var ql, qm, qn, qo, fD, qp, qq, qr, qs, fE, qt, qu, qv, qw, fF, qx int32
	var qy, qz, qA, fG, qB, qC, qD, qE, fH, qF, qG, qH, qI, fI, qJ, qK int32
	var qL, qM, fJ, qN, qO, qP, qQ, fK, qR, qS, qT, qU, fL, qV, qW, qX int32
	var qY, fM, qZ, q0, q1, q2, fN, q3, q4, q5, q6, fO, q7, q8, q9, ra int32
	var fP, rb, rc, rd, re, fQ, rf, rg, rh, ri, fR, rj, rk, rl, rm, fS int32
	var rn, ro, rp, rq, fT, rr, rs, rt, ru, fU, rv, rw, rx, ry, fV, rz int32
	var rA, rB, rC, fW, rD, fX, Bg, rE, rF, rG, fY, rH, rI, rJ, Bh, Bi int32
	var Bj, fZ, f0, Bk, rK, Bl, rL, Bm, u, cm, Bn, rM, rN, rO, f1, rP int32
	var rQ, rR, rS, f2, rT, rU, rV, rW, f3, rX, rY, rZ, r0, f4, r1, r2 int32
	var r3, r4, f5, r5, r6, r7, r8, f6, r9, sa, sb, sc, f7, sd, se, sf int32
	var sg, f8, sh, si, sj, sk, f9, sl, sm, sn, so, ga, sp, sq, sr, ss int32
	var gb, st, su, sv, sw, gc, sx, sy, sz, sA, gd, sB, sC, sD, sE, ge int32
	var sF, sG, sH, sI, gf, sJ, sK, sL, sM, gg, sN, sO, sP, sQ, gh, sR int32
	var sS, sT, sU, gi, sV, sW, sX, sY, gj, sZ, s0, s1, s2, gk, s3, s4 int32
	var s5, s6, gl, s7, s8, s9, ta, gm, tb, gn, Bo, tc, td, te, gp, tf int32
	var tg, th, Bp, Bq, Br, Bs, gq, ti, Bt, Bu, Bv, z, Y, C, Z, D int32
	var V, aa, Bw, tj, Bx, By, tk, gr, Bz, BA, BB, BC, BD, BE, BF, BG int32
	var BH, tl, tm, BI, tn, to, BJ, gs, BK, BL, BM, BN, gt, gu, cn, gv int32
	var BO, BP, tp, ba, tq, BQ, BR, gw, tr, ts, tt, gx int32
	var tu, co, tv, gy, tw, gz, bb, tx, gA, gB, ty, tz, BS, gC, BT, tA float64
	var BU, aD, aE, tB, tC, tD, tE, tF, BV, tG, tH, cp, tI, gD float64
	var gE, aF, tJ, tK, tL, tM, tN, tO, tP, tQ int64
	_, _, _, _, _, _, _, _, _, _, _, _ = ui, uk, uG, uQ, vE, vG, vI, vV, wY, xH, y5, zO
	S = 0
	tR = m.G0
	w = tR - 112
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = S
	H = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = H
	if H < S {
		goto aK
	}
	gF = -1
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = gF
	gG = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+27)) = uint8(gG)
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = gF
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = gG
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bc == l2 {
		an = S
		ao = l2
		goto V
	}
	if bc == 0 {
		goto aL
	}
	tS = *(*int32)(unsafe.Add(a, uint32(l2)))
	gH = 4
	tT = *(*int32)(unsafe.Add(a, uint32(tS-gH)))
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(bc)))
	tV = *(*int32)(unsafe.Add(a, uint32(gI-gH)))
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+4))
	if tU == tW {
		an = S
		ao = l2
		goto V
	}
	tX = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	m.StepsLeft = b - 1
	B = m.T0[tX].(func(*base.Module, int32) int32)(m, bc)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		gw = l3
		tr = H
		ts = w
		tt = H
		goto W
	}
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	if tY&1 == 0 {
		goto aM
	}
aN:
	tu = float64(1.838821689216e+17)
	co = *(*float64)(unsafe.Add(a, uint32(l2)+128))
	if base.F64_gt(co, tu) != 0 {
		goto aO
	}
	tv = float64(-1.84303902528e+17)
	if base.F64_lt(co, tv) != 0 {
		goto aP
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(co)&9223372036854775807) {
		goto s
	}
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+140)))
	cq = t3
	gy = co
X:
	*(*float64)(unsafe.Add(a, uint32(B)+128)) = gy
	t4 = cq&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(B)+140)) = uint8(t4)
	base.MemoryFill(m, B+4, int32(0), int32(120))
	t5 = 2
	*(*uint8)(unsafe.Add(a, uint32(B)+124)) = uint8(t5)
	gN = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	t6 = *(*int32)(unsafe.Add(a, uint32(gN)))
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+48))
	m.StepsLeft = b - 1
	gO = m.T0[t7].(func(*base.Module, int32) int32)(m, gN)
	a = m.M
	b = m.StepsLeft
	if gO != 0 {
		goto aQ
	}
aR:
	an = B
	ao = B
V:
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+276))
	if gQ == 0 {
		bi = S
		goto t
	}
	uc = *(*int32)(unsafe.Add(a, uint32(gP)+280))
	if uc < 7 {
		bi = S
		goto t
	}
	m.StepsLeft = b - 1
	l = Fn1061(m, 284)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto aS
	}
	cs = w + 36
	*(*int32)(unsafe.Add(a, uint32(l))) = 25872636
	m.StepsLeft = b - 1
	gR = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	gS = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(gS)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 25543456
	if gR != 0 {
		goto aT
	}
	gT = gS
aU:
	m.StepsLeft = b - 1
	Fn8478(m, l+8, gR+gT+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gU = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	gV = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+44)) = uint8(gV)
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = 25543456
	if gU != 0 {
		goto aV
	}
	gW = gV
aW:
	m.StepsLeft = b - 1
	Fn8478(m, l+44, gU+gW+4)
	a = m.M
	b = m.StepsLeft
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+80)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l))) = 25904796
	m.StepsLeft = b - 1
	Fn8478(m, l+80, l0+288)
	a = m.M
	b = m.StepsLeft
	gE = 0
	*(*int64)(unsafe.Add(a, uint32(l)+184)) = gE
	ud = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+124)) = uint16(ud)
	*(*int32)(unsafe.Add(a, uint32(l)+120)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l)+116)) = bd
	*(*int32)(unsafe.Add(a, uint32(l)+112)) = 25897936
	*(*int64)(unsafe.Add(a, uint32(l)+192)) = gE
	*(*int64)(unsafe.Add(a, uint32(l)+200)) = gE
	*(*int32)(unsafe.Add(a, uint32(l)+207)) = bd
	ue = *(*int32)(unsafe.Add(a, uint32(cs)))
	if bd < ue {
		goto Y
	}
	m.StepsLeft = b - 1
	ap = Fn1061(m, 524)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto aX
	}
	base.MemoryFill(m, ap+8, int32(0), int32(516))
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 32
	gX = ap + 12
	*(*int32)(unsafe.Add(a, uint32(ap))) = gX
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = gX
	*(*int32)(unsafe.Add(a, uint32(l)+184)) = ap
Y:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(l)+225)) = aF
	*(*int64)(unsafe.Add(a, uint32(l)+220)) = aF
	*(*int64)(unsafe.Add(a, uint32(l)+212)) = aF
	*(*int64)(unsafe.Add(a, uint32(l)+236)) = aF
	*(*int64)(unsafe.Add(a, uint32(l)+244)) = aF
	*(*int64)(unsafe.Add(a, uint32(l)+276)) = 4294967296
	gY = 25905152
	*(*int32)(unsafe.Add(a, uint32(l)+268)) = gY
	*(*int64)(unsafe.Add(a, uint32(l)+260)) = aF
	*(*int32)(unsafe.Add(a, uint32(l)+252)) = gY
	*(*int32)(unsafe.Add(a, uint32(l)+272)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+256)) = l
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+80)))
	switch uf {
	case 0:
		be = 8637602
		goto u
	case 1:
		goto aY
	case 2:
		goto aZ
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = gx + 112
	m.StepsLeft = b
	return
aK:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	gx = w
	goto v
W:
	*(*int32)(unsafe.Add(a, uint32(gw)+4)) = tt
	*(*int32)(unsafe.Add(a, uint32(gw)+8)) = tr
	gx = ts
	goto v
Z:
	BQ = *(*int32)(unsafe.Add(a, uint32(ba)+36))
	if BQ <= 0 {
		gx = ba
		goto v
	}
	BR = *(*int32)(unsafe.Add(a, uint32(ba)+32))
	gw = tp
	tr = BR
	ts = ba
	tt = tq
	goto W
w:
	BO = *(*int32)(unsafe.Add(a, uint32(cn)))
	BP = *(*int32)(unsafe.Add(a, uint32(BO)+4))
	m.StepsLeft = b - 1
	m.T0[BP].(func(*base.Module, int32))(m, cn)
	a = m.M
	b = m.StepsLeft
	tp = gt
	ba = gu
	tq = gv
	goto Z
s:
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = 1
	gt = l3
	gu = w
	cn = B
	gv = H
	goto w
f:
	if V != 0 {
		goto a0
	}
a1:
	if Z == 0 {
		tp = Y
		ba = C
		tq = aa
		goto Z
	}
	gt = Y
	gu = C
	cn = Z
	gv = aa
	goto w
aL:
	m.StepsLeft = b - 1
	Fn893(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	tZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+124))
	m.StepsLeft = b - 1
	m.T0[t0].(func(*base.Module, int32, int32))(m, l2, w+36)
	a = m.M
	b = m.StepsLeft
	t1 = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if 0 < t1 {
		gt = l3
		gu = w
		cn = B
		gv = H
		goto w
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	if gJ&20 == 4 {
		goto a2
	}
	gK = -12
a3:
	t2 = gK&gJ | 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+140)) = uint8(t2)
	goto aN
a2:
	gK = -10
	goto a3
aO:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(B)+140)))
	if gL&16 == 0 {
		goto s
	}
	cq = gL
	gy = tu
	goto X
aP:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(B)+140)))
	if gM&16 != 0 {
		cq = gM
		gy = tv
		goto X
	}
	goto s
aQ:
	cr = *(*int32)(unsafe.Add(a, uint32(B)+136))
	if cr != 0 {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(B)+136)) = gO
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(B)+140)))
	ub = ua & 253
	*(*uint8)(unsafe.Add(a, uint32(B)+140)) = uint8(ub)
	goto aR
a4:
	t8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+4))
	m.StepsLeft = b - 1
	m.T0[t9].(func(*base.Module, int32))(m, cr)
	a = m.M
	b = m.StepsLeft
	goto a5
g:
	if z == D {
		goto f
	}
	Bw = *(*int32)(unsafe.Add(a, uint32(C)+36))
	if 0 < Bw {
		goto f
	}
	tj = *(*int32)(unsafe.Add(a, uint32(D)+136))
	Bx = *(*int32)(unsafe.Add(a, uint32(tj)))
	By = *(*int32)(unsafe.Add(a, uint32(Bx)+48))
	m.StepsLeft = b - 1
	tk = m.T0[By].(func(*base.Module, int32) int32)(m, tj)
	a = m.M
	b = m.StepsLeft
	if tk != 0 {
		goto a6
	}
a7:
	BD = *(*int32)(unsafe.Add(a, uint32(C)+36))
	if 0 < BD {
		goto f
	}
	BE = int32(*(*uint8)(unsafe.Add(a, uint32(D)+140)))
	if BE&1 == 0 {
		goto a8
	}
a9:
	tH = float64(1.838821689216e+17)
	cp = *(*float64)(unsafe.Add(a, uint32(D)+128))
	if base.F64_gt(cp, tH) != 0 {
		goto ba
	}
	tI = float64(-1.84303902528e+17)
	if base.F64_lt(cp, tI) != 0 {
		goto bb
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(cp)&9223372036854775807) {
		goto bc
	}
	BJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+140)))
	gs = BJ
	gD = cp
aa:
	*(*float64)(unsafe.Add(a, uint32(z)+128)) = gD
	BK = gs&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(z)+140)) = uint8(BK)
	base.MemoryFill(m, z+4, int32(0), int32(120))
	BL = 2
	*(*uint8)(unsafe.Add(a, uint32(z)+124)) = uint8(BL)
	goto f
t:
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	cz = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if cz < 0 {
		goto bd
	}
	cA = cz >> 5
be:
	if 0 < cA {
		goto bf
	}
	Q = l0
	a7 = l1
	d = l2
	am = l3
	R = H
	g = w
	ay = an
	az = ao
	aA = bi
	aB = H
bg:
	v5 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	dA = int32(*(*int16)(unsafe.Add(a, uint32(a7)+4)))
	if dA < 0 {
		goto bh
	}
	i4 = dA >> 5
bi:
	if uint32(i4) <= uint32(R) {
		ah = R
		goto i
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	if dA&2 != 0 {
		goto bj
	}
	i5 = v6
bk:
	v7 = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1+i5))))
	if v7 != 46 {
		ah = R
		goto i
	}
	i6 = 0
	v8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)+112))
	m.StepsLeft = b - 1
	wa = m.T0[v9].(func(*base.Module, int32, int32, int32) int32)(m, Q, i6, g+36)
	a = m.M
	b = m.StepsLeft
	if wa == i6 {
		ah = R
		goto i
	}
	wb = *(*int32)(unsafe.Add(a, uint32(Q)+100))
	dB = int32(*(*int16)(unsafe.Add(a, uint32(Q)+96)))
	if dB < 0 {
		goto bl
	}
	a8 = dB >> 5
bm:
	if a8 <= 0 {
		ah = R
		goto i
	}
	wc = *(*int32)(unsafe.Add(a, uint32(Q)+108))
	if dB&2 != 0 {
		goto bn
	}
	dC = wc
bo:
	i7 = a8 << 1
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(dC+i7-2))))
	if 127 < uint32(dD) {
		ah = R
		goto i
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+uint32(_consts[48]))))
	if i8 == 255 {
		goto bp
	}
	dE = i8
bq:
	if dE == 38 {
		ah = R
		goto i
	}
	dF = dC + i7 - 4
	b9 = -1
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a8+b9-1) < uint32(a8) {
		goto bs
	}
bt:
	tO = int64(1) << (uint(base.I64_extend8_s(base.I64_extend_i32_u(dE))) % 64)
	tP = 0
	i9 = 0
	if base.B2i32(tO&17187585530 != tP)|base.B2i32(base.B2i32(tO&503840772 == tP) == i9)&base.B2i32(i9-b9 < 3) != 0 {
		ah = R
		goto i
	}
	ja = R + 1
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ja
	ah = ja
i:
	c = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if c < 0 {
		goto e
	}
	a9 = g + 36
	m.StepsLeft = b - 1
	e = Fn10509(m, Q+284, a9)
	a = m.M
	b = m.StepsLeft
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if aC&8 == 0 {
		goto bu
	}
bv:
	ca = 0
	xJ = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if ca < xJ {
		cc = ca
		cd = aC
		goto x
	}
	if aC&1 == 0 {
		goto bw
	}
	jj = aC
bx:
	if jj&2 == 0 {
		goto by
	}
bz:
	xR = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ju = xR
bA:
	ai = ju
	cb = 1
y:
	if 10 < uint32(ai-13) {
		goto bB
	}
	jv = 0
bC:
	if jv != 0 {
		goto bD
	}
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	cc = ai
	cd = x1
x:
	if cd&8 != 0 {
		goto bE
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cc
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	if jw == 127 {
		goto bG
	}
	ec = jw
bH:
	*(*uint8)(unsafe.Add(a, uint32(d)+111)) = uint8(ec)
	yb = ec + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(yb)
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	yd = yc & 244
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(yd)
e:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ah
	le = int32(*(*uint8)(unsafe.Add(a, uint32(g)+27)))
	lf = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if le|lf == 0 {
		z = d
		Y = am
		C = g
		Z = ay
		D = az
		V = aA
		aa = aB
		goto g
	}
	if le != 0 {
		goto bI
	}
	mU = lf
bJ:
	if mU == 0 {
		z = d
		Y = am
		C = g
		Z = ay
		D = az
		V = aA
		aa = aB
		goto g
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(d)))
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)+12))
	m.StepsLeft = b - 1
	f = m.T0[Ah].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto bK
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+136))
	m.StepsLeft = b - 1
	Ai = Fn899(m, X, 25906504, 25891924, 0)
	a = m.M
	b = m.StepsLeft
	if Ai != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Aj = Fn899(m, X, 25906504, 25903152, 0)
	a = m.M
	b = m.StepsLeft
	if Aj != 0 {
		goto z
	}
	mV = 0
	m.StepsLeft = b - 1
	Ak = Fn899(m, X, 25906504, 25894152, mV)
	a = m.M
	b = m.StepsLeft
	if Ak != 0 {
		goto z
	}
	mW = 0
	m.StepsLeft = b - 1
	Al = Fn899(m, X, 25906504, 25910016, mW)
	a = m.M
	b = m.StepsLeft
	if Al == mW {
		J = mV
		goto bL
	}
z:
	J = X
bL:
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+140)))
	if Am&8 != 0 {
		goto bM
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 0
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+124)))
	if mX == 127 {
		goto bO
	}
	e7 = mX
bP:
	*(*uint8)(unsafe.Add(a, uint32(f)+115)) = uint8(e7)
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = 0
	e8 = e7 + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+124)) = uint8(e8)
	Aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+140)))
	ov = Aw & -12
	*(*uint8)(unsafe.Add(a, uint32(f)+140)) = uint8(ov)
	if e8&255 == 127 {
		goto bQ
	}
	fx = e8
	p3 = ov
bR:
	*(*uint8)(unsafe.Add(a, uint32(f)+140)) = uint8(p3)
	*(*uint8)(unsafe.Add(a, uint32(f)+116)) = uint8(fx)
	AF = fx + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+124)) = uint8(AF)
	tA = float64(0)
	AG = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if 0 < AG {
		aD = tA
		goto ab
	}
	AH = *(*int32)(unsafe.Add(a, uint32(f)))
	AI = *(*int32)(unsafe.Add(a, uint32(AH)+124))
	m.StepsLeft = b - 1
	m.T0[AI].(func(*base.Module, int32, int32))(m, f, g+36)
	a = m.M
	b = m.StepsLeft
	AJ = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if 0 < AJ {
		aD = tA
		goto ab
	}
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+140)))
	if p4&20 == 4 {
		goto bS
	}
	p5 = -12
bT:
	AK = p5&p4 | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+140)) = uint8(AK)
	BU = *(*float64)(unsafe.Add(a, uint32(f)+128))
	aD = BU
ab:
	if J != 0 {
		goto bU
	}
	AN = *(*int32)(unsafe.Add(a, uint32(X)))
	AO = *(*int32)(unsafe.Add(a, uint32(AN)+24))
	m.StepsLeft = b - 1
	m.T0[AO].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, X, aD, 1, g+108, g+12, g+36)
	a = m.M
	b = m.StepsLeft
ac:
	AP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if AP == 1 {
		fA = 0
		goto ad
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if p7 != 0 {
		fA = p7
		goto ad
	}
	if J != 0 {
		goto bV
	}
	A6 = *(*int32)(unsafe.Add(a, uint32(X)))
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)+52))
	m.StepsLeft = b - 1
	A8 = m.T0[A7].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	b = m.StepsLeft
	ck = A8
ae:
	if ck != 0 {
		goto bW
	}
	qb = 3600000
bX:
	fA = qb
ad:
	A9 = *(*int32)(unsafe.Add(a, uint32(g)+108))
	Ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if Ba&8 != 0 {
		goto bY
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = A9
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	if qc == 127 {
		goto b0
	}
	fZ = qc
b1:
	*(*uint8)(unsafe.Add(a, uint32(d)+115)) = uint8(fZ)
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = fA
	f0 = fZ + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(f0)
	Bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	rK = Bk & -12
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(rK)
	if f0&255 == 127 {
		goto b2
	}
	gq = f0
	ti = rK
b3:
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(ti)
	*(*uint8)(unsafe.Add(a, uint32(d)+116)) = uint8(gq)
	Bt = gq + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(Bt)
	Bu = *(*int32)(unsafe.Add(a, uint32(f)))
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)+4))
	m.StepsLeft = b - 1
	m.T0[Bv].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	z = d
	Y = am
	C = g
	Z = ay
	D = az
	V = aA
	aa = aB
	goto g
aS:
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = 7
	z = l2
	Y = l3
	C = w
	Z = an
	D = ao
	V = S
	aa = H
	goto g
aT:
	gT = 648
	goto aU
aV:
	gW = 648
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(l+184))) = 0
	*(*int32)(unsafe.Add(a, uint32(cs))) = 7
	goto Y
u:
	ct = 0
	uh = m.G0
	bf = uh - 48
	m.G0 = bf
	m.StepsLeft = b - 1
	bg = Fn8485(m, bf+12, be, ct, ct, ct)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ui = Fn8486(m, l+4, bg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bg))) = 25543456
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+4)))
	if uj != 2 {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(bg)+28))
	if aG == 0 {
		goto A
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	g1 = 0
	if base.B2i32(cu == g1)|base.B2i32(cu == 25542640) == g1 {
		goto b4
	}
b5:
	cv = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	g2 = 0
	if base.B2i32(cv == g2)|base.B2i32(cv == 25542640) == g2 {
		goto b6
	}
b7:
	if aG == 25542640 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
A:
	cw = 0
	m.StepsLeft = b - 1
	bh = Fn8485(m, bf+12, be, cw, cw, cw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	uk = Fn8486(m, l+40, bh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bh))) = 25543456
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+4)))
	if ul != 2 {
		goto B
	}
	aH = *(*int32)(unsafe.Add(a, uint32(bh)+28))
	if aH == 0 {
		goto B
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	g3 = 0
	if base.B2i32(cx == g3)|base.B2i32(cx == 25542640) == g3 {
		goto b8
	}
b9:
	cy = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	g4 = 0
	if base.B2i32(cy == g4)|base.B2i32(cy == 25542640) == g4 {
		goto ca
	}
cb:
	if aH == 25542640 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
B:
	m.G0 = bf + 48
	um = *(*int32)(unsafe.Add(a, uint32(l)))
	un = *(*int32)(unsafe.Add(a, uint32(um)+40))
	m.StepsLeft = b - 1
	m.T0[un].(func(*base.Module, int32, int32, int32))(m, l, gQ+384, cs)
	a = m.M
	b = m.StepsLeft
	uo = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if 0 < uo {
		z = l2
		Y = l3
		C = w
		Z = an
		D = ao
		V = l
		aa = H
		goto g
	}
	bi = l
	goto t
aZ:
	ug = *(*int32)(unsafe.Add(a, uint32(l)+104))
	gZ = *(*int32)(unsafe.Add(a, uint32(ug)+4))
	if gZ != 0 {
		goto cc
	}
	g0 = 8637602
cd:
	be = g0
	goto u
aY:
	be = l + 95
	goto u
cc:
	g0 = gZ
	goto cd
b4:
	m.StepsLeft = b - 1
	Fn1062(m, cu)
	a = m.M
	b = m.StepsLeft
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn1062(m, cv)
	a = m.M
	b = m.StepsLeft
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn1062(m, cx)
	a = m.M
	b = m.StepsLeft
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn1062(m, cy)
	a = m.M
	b = m.StepsLeft
	goto cb
bd:
	cA = g5
	goto be
bf:
	v = l0
	E = l1
	g6 = l2
	g7 = l3
	cB = cz
	F = H
	n = w
	g8 = g5
	ab = cA
	bj = H
	aI = -1
	y = S
	g9 = an
	bk = ao
	aJ = S
	aK = S
	bl = bi
	aL = l0 + 98
	ha = H
	cC = l1 + 6
	up = w + 46
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ab) <= uint32(y) {
		goto C
	}
	uq = *(*int32)(unsafe.Add(a, uint32(v)+108))
	if cB&2 != 0 {
		goto cf
	}
	aM = uq
cg:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(aM+y<<1))))
	if 127 < uint32(ac) {
		goto C
	}
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[49]))))
	if ur == 0 {
		goto C
	}
	aN = 1
	aq = y + aN
	if ab <= aq {
		goto ch
	}
	if uint32(ab) <= uint32(aq) {
		goto ci
	}
	us = int32(*(*uint16)(unsafe.Add(a, uint32(aM+aq<<1))))
	if us != ac {
		ad = aN
		G = y
		ae = aq
		goto k
	}
	hb = 1
	hc = aN
	bm = y
	cD = aM + y<<(uint(hb)%32) + 4
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm != ab-2 {
		goto ck
	}
	ad = ab - y
	G = ab - hb
	ae = ab
k:
	hg = -1
	tJ = int64(*(*int8)(unsafe.Add(a, uint32(ac)+uint32(_consts[48]))))
	if tJ == -1 {
		dp = hg
		goto D
	}
	tK = int64(1) << (uint(tJ) % 64)
	tL = 0
	if base.B2i32(tK&17187585530 == tL)&(base.B2i32(tK&503840772 == tL)|base.B2i32(2 < ad)) != 0 {
		dp = hg
		goto D
	}
	if 0 <= aI {
		goto cl
	}
	hh = base.I32_extend16_s(cB)
	if hh < 0 {
		goto cm
	}
	bn = hh >> 5
cn:
	if base.B2i32(bn <= ae)|base.B2i32(uint32(bn) <= uint32(ae)) != 0 {
		goto E
	}
	hi = aM + ae<<1
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(hi))))
	if 127 < uint32(cE) {
		goto E
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[48]))))
	if hj == 255 {
		goto co
	}
	cF = hj
cp:
	if cF == 38 {
		goto E
	}
	hk = bn - 1
	cG = hi + 2
	cH = ae
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hk == cH {
		hm = hk
		goto cr
	}
	hl = cH + 1
	uu = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	if uu == cE {
		cG = cG + 2
		cH = hl
		goto cq
	}
	hm = hl - 1
cr:
	tM = int64(1) << (uint(base.I64_extend8_s(base.I64_extend_i32_u(cF))) % 64)
	if tM&17187585530 == 0 {
		goto cs
	}
	cJ = 0
	cK = bj
	bo = y
ct:
	if bo < 0 {
		bY = cJ
		bZ = cK
		b0 = bo
		goto af
	}
	bp = cJ
	bq = cK
	aO = bo
cu:
	if aO != y {
		goto cv
	}
	hq = ad - bp
	if hq == 0 {
		goto F
	}
	hr = hq
	cL = bp + 1
cw:
	cM = 0
	m.StepsLeft = b - 1
	br = Fn10484(m, v, E, n+32, ac, hr, 1, cM, n+27, n+20, bk, G, bl, n+16, cM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = br
	if br < cM {
		goto cx
	}
	a6 = br
	b4 = G
	b5 = br
	b6 = aO
	b7 = bq
	b8 = cL
G:
	i2 = b4 + 1
	i3 = *(*int32)(unsafe.Add(a, uint32(v)+100))
	dy = int32(*(*int16)(unsafe.Add(a, uint32(v)+96)))
	if dy < 0 {
		goto cy
	}
	dz = dy >> 5
cz:
	if i2 < dz {
		cB = dy
		F = a6
		g8 = i3
		ab = dz
		bj = b5
		aI = b6
		y = i2
		aJ = b7
		aK = b8
		goto ce
	}
	Q = v
	a7 = E
	d = g6
	am = g7
	R = a6
	g = n
	ay = g9
	az = bk
	aA = bl
	aB = ha
	goto bg
H:
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = a5
	a6 = a5
	b4 = du
	b5 = a5
	b6 = dx
	b7 = dv
	b8 = dw
	goto G
ag:
	a5 = iU
	du = i1
	dv = bZ
	dw = bY
	dx = b0
	goto H
I:
	i1 = G
	goto ag
l:
	i1 = b3
	goto ag
F:
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = 9
	z = g6
	Y = g7
	C = n
	Z = g9
	D = bk
	V = bl
	aa = ha
	goto g
af:
	if ac == 108 {
		goto cA
	}
	m.StepsLeft = b - 1
	dq = Fn10484(m, v, E, n+32, ac, ad, 0, 1, n+27, n+20, bk, G, bl, n+16, n+28)
	a = m.M
	b = m.StepsLeft
	iU = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if dq^iU == -1 {
		goto cB
	}
	if 0 < dq {
		a5 = dq
		du = G
		dv = bZ
		dw = bY
		dx = b0
		goto H
	}
	goto F
D:
	bY = aK
	bZ = aJ
	b0 = dp
	goto af
E:
	dp = aI
	goto D
ah:
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = 25837860
	if iP&4 == 0 {
		goto J
	}
	vY = *(*int32)(unsafe.Add(a, uint32(n)+56))
	iR = vY - 4
	vZ = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = vZ - 1
	*(*int32)(unsafe.Add(a, uint32(iR))) = iS
	if iS != 0 {
		goto J
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(n)+56))
	iT = v0 - 4
	if iT == 25542640 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, iT)
	a = m.M
	b = m.StepsLeft
J:
	if iO == 0 {
		a6 = do
		b4 = iQ
		b5 = do
		b6 = -1
		b7 = aJ
		b8 = aK
		goto G
	}
	goto F
K:
	do = F
	iO = dn
	iP = bG
	iQ = y
	goto ah
cx:
	a5 = bq
	du = aO - 1
	dv = bq
	dw = cL
	dx = aO
	goto H
C:
	hs = 0
	ht = n + 36
	uv = *(*int32)(unsafe.Add(a, uint32(v)))
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+112))
	m.StepsLeft = b - 1
	cN = m.T0[uw].(func(*base.Module, int32, int32, int32) int32)(m, v, hs, ht)
	a = m.M
	b = m.StepsLeft
	hu = 2
	ux = *(*int32)(unsafe.Add(a, uint32(v)))
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+112))
	m.StepsLeft = b - 1
	uz = m.T0[uy].(func(*base.Module, int32, int32, int32) int32)(m, v, hu, ht)
	a = m.M
	b = m.StepsLeft
	uA = *(*int32)(unsafe.Add(a, uint32(v)))
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+48))
	m.StepsLeft = b - 1
	uC = m.T0[uB].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(n)+44)) = uint16(hu)
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = 25837860
	hv = *(*int32)(unsafe.Add(a, uint32(v)+100))
	cO = int32(*(*int16)(unsafe.Add(a, uint32(v)+96)))
	if cO < hs {
		goto cC
	}
	cP = cO >> 5
cD:
	if cP <= y {
		aR = y
		goto ai
	}
	cQ = cO
	bs = 0
	af = y
	bt = cP
	hw = hv
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bt) <= uint32(af) {
		bu = 65535
		bv = af
		goto m
	}
	uD = *(*int32)(unsafe.Add(a, uint32(v)+108))
	if cQ&2 != 0 {
		goto cF
	}
	cR = uD
cG:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(cR+af<<1))))
	if bs&255 == 0 {
		goto cH
	}
cI:
	if aP != 39 {
		bu = aP
		bv = af
		goto m
	}
	aQ = af + 1
	if base.B2i32(bt <= aQ)|base.B2i32(uint32(bt) <= uint32(aQ)) == 0 {
		goto cJ
	}
cK:
	cS = cQ
	hz = bs ^ 1
	bw = aQ
	cT = hw
cL:
	hA = base.I32_extend16_s(cS)
	if hA < 0 {
		goto cM
	}
	cU = hA >> 5
cN:
	if bw < cU {
		cQ = cS
		bs = hz
		af = bw
		bt = cU
		hw = cT
		goto cE
	}
	aR = bw
ai:
	if cN == 0 {
		bF = F
		goto L
	}
	ag = n + 40
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+4)))
	if hB&1 != 0 {
		goto n
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ar = base.I32_extend16_s(hB)
	if ar < 0 {
		goto cO
	}
	bx = ar >> 5
cP:
	if bx <= 0 {
		goto n
	}
	uK = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if ar&2 != 0 {
		goto cQ
	}
	aS = uK
cR:
	K = bx
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = 1
	by = K - hC
	as = int32(*(*uint16)(unsafe.Add(a, uint32(aS+by<<(uint(hC)%32)))))
	if as&64512 == 56320 {
		goto cT
	}
	if as == 32 {
		cV = by
		goto cU
	}
	bz = as
	bA = by
M:
	m.StepsLeft = b - 1
	uL = Fn8558(m, bz)
	a = m.M
	b = m.StepsLeft
	if uL == 0 {
		goto cV
	}
	cV = bA
cU:
	if 0 < cV {
		K = cV
		goto cS
	}
	uM = ar & 30
	*(*uint16)(unsafe.Add(a, uint32(ag)+4)) = uint16(uM)
cW:
	uR = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cZ = int32(*(*int16)(unsafe.Add(a, uint32(E)+4)))
	if cZ < 0 {
		goto cX
	}
	aW = cZ >> 5
cY:
	if aW <= F {
		bF = F
		goto L
	}
	uS = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if cZ&2 != 0 {
		goto cZ
	}
	hG = uS
c0:
	c0 = F<<1 + hG
	bD = F
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bD) < uint32(aW) {
		goto c2
	}
	A = 65535
c3:
	hH = 1
	if uint32(A) <= 55295 {
		goto c4
	}
	if uint32(A) <= 65535 {
		goto c5
	}
	if 1114111 < uint32(A) {
		bE = 4756
		goto N
	}
	uW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(A)>>10)&4194302)+uint32(_consts[50]))))
	uX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(A)>>4)&126+uW<<1)+uint32(_consts[43]))))
	bE = A&31 + uX<<2
N:
	uY = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<1)+uint32(_consts[43]))))
	if hH<<(uint(uY)%32)&28672 != 0 {
		goto c6
	}
	if 22 < uint32(A-9) {
		c1 = 0
		goto aj
	}
	c1 = base.B2i32(uint32(A-28) < 4294967282)
aj:
	hJ = c1
c7:
	if hJ == 0 {
		bF = bD
		goto L
	}
	hK = bD + 1
	if aW != hK {
		c0 = c0 + 2
		bD = hK
		goto c1
	}
	bF = aW
L:
	hL = *(*int32)(unsafe.Add(a, uint32(v)+100))
	at = int32(*(*int16)(unsafe.Add(a, uint32(v)+96)))
	uZ = *(*int32)(unsafe.Add(a, uint32(n)+48))
	bG = int32(*(*int16)(unsafe.Add(a, uint32(n)+44)))
	if bG < 0 {
		goto c8
	}
	L = bG >> 5
c9:
	if L <= 0 {
		goto da
	}
	hM = 0
	hN = at >> 5
	if at < hM {
		goto db
	}
	c2 = hN
dc:
	u0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	hP = base.I32_extend16_s(hO)
	if hP < 0 {
		goto dd
	}
	T = hP >> 5
de:
	u1 = *(*int32)(unsafe.Add(a, uint32(v)+108))
	if at&2 != 0 {
		goto df
	}
	c3 = u1
dg:
	c4 = 1
	hQ = y - c4
	u2 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if hO&2 != 0 {
		goto dh
	}
	aX = u2
di:
	u3 = *(*int32)(unsafe.Add(a, uint32(n)+56))
	if bG&2 != 0 {
		goto dj
	}
	bH = u3
dk:
	N = bF
	U = hM
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T <= N {
		bM = N
		bN = U
		goto O
	}
	if base.B2i32(L <= U)|base.B2i32(uint32(L) <= uint32(U)) != 0 {
		goto dm
	}
	hR = U << 1
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bH+hR))))
	if uint32(bI) <= 255 {
		goto dn
	}
	if uint32((bI-8234)&65535) < 65508 {
		goto do
	}
	if 24 <= uint32((bI-8208)&65535) {
		goto ak
	}
	I = N
	O = U
o:
	if I < T {
		goto dp
	}
dq:
	if cN == 0 {
		goto p
	}
	vc = base.B2i32(uint32(T) <= uint32(I))
	if vc|base.B2i32(I != F)|base.B2i32(y <= 0) != 0 {
		goto j
	}
	vd = int32(*(*uint16)(unsafe.Add(a, uint32(aX+F<<1))))
	if base.B2i32(vd != 46)|base.B2i32(uint32(c2) <= uint32(hQ)) != 0 {
		goto j
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(c3+hQ<<(uint(c4)%32)))))
	if 127 < uint32(c9) {
		goto j
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+uint32(_consts[48]))))
	if h3 == 255 {
		goto dr
	}
	da = h3
ds:
	if da == 38 {
		goto j
	}
	db = c3 + y<<(uint(c4)%32) - 4
	bK = -1
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y+bK-1) < uint32(c2) {
		goto du
	}
dv:
	tN = int64(1) << (uint(base.I64_extend8_s(base.I64_extend_i32_u(da))) % 64)
	if tN&17187585530 != 0 {
		goto j
	}
	if base.B2i32(tN&503840772 == 0)|base.B2i32(2 < 0-bK) != 0 {
		aw = O
		goto q
	}
j:
	if uint32(T) <= uint32(I) {
		goto p
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(aX+I<<1))))
	if uint32(bL) <= 255 {
		goto dw
	}
	if uint32((bL-8234)&65535) < 65508 {
		goto p
	}
	if 23 < uint32((bL-8208)&65535) {
		aw = O
		goto q
	}
p:
	h4 = 1
	if uz == 0 {
		dn = h4
		goto K
	}
	if uC == 0 {
		dn = h4
		goto K
	}
	bM = I
	bN = O
O:
	if 0 < bN {
		ax = bM
		goto r
	}
	h6 = hN
dx:
	aj = 0
	if at < aj {
		goto dy
	}
	h7 = h6
dz:
	if uint32(h7) <= uint32(aR) {
		P = aj
		goto h
	}
	vg = *(*int32)(unsafe.Add(a, uint32(v)+108))
	if at&2 != 0 {
		goto dA
	}
	h8 = vg
dB:
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1+h8))))
	if 127 < uint32(h9) {
		P = aj
		goto h
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+uint32(_consts[48]))))
	if dc == 255 {
		P = aj
		goto h
	}
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(n)+108)) = ia
	vh = *(*int32)(unsafe.Add(a, _consts[51]))
	if vh == ia {
		goto dC
	}
	vi = *(*int32)(unsafe.Add(a, _consts[52]))
	if 0 < vi {
		P = aj
		goto h
	}
	vj = *(*int32)(unsafe.Add(a, _consts[53]))
	bQ = vj
dD:
	if 26 < uint32(dc) {
		goto al
	}
	iD = int32(1) << (uint(dc) % 32)
	if iD&98544 == 0 {
		goto dE
	}
	vL = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	P = vL
h:
	vN = *(*int32)(unsafe.Add(a, uint32(E)+8))
	de = int32(*(*int16)(unsafe.Add(a, uint32(E)+4)))
	if de < 0 {
		goto dF
	}
	df = de >> 5
dG:
	if df <= F {
		goto dH
	}
	if P == 0 {
		goto dI
	}
	iE = df
	a2 = F
	iF = de
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a2) < uint32(iE) {
		goto dK
	}
	ak = 65535
dL:
	iH = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if iH == 0 {
		goto dM
	}
	dh = iH
dN:
	vQ = *(*int32)(unsafe.Add(a, uint32(dh)))
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+8))
	m.StepsLeft = b - 1
	vS = m.T0[vR].(func(*base.Module, int32, int32) int32)(m, dh, ak)
	a = m.M
	b = m.StepsLeft
	iN = vS
dO:
	if iN == 0 {
		ax = a2
		goto r
	}
	dk = a2 + 1
	vW = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dl = int32(*(*int16)(unsafe.Add(a, uint32(E)+4)))
	if dl < 0 {
		goto dP
	}
	dm = dl >> 5
dQ:
	if dk < dm {
		iE = dm
		a2 = dk
		iF = dl
		goto dJ
	}
	ax = dk
r:
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = ax
	vX = int32(*(*uint16)(unsafe.Add(a, uint32(n)+44)))
	do = ax
	iO = 0
	iP = vX
	iQ = aR - 1
	goto ah
cf:
	aM = aL
	goto cg
ch:
	ad = aN
	G = y
	ae = aq
	goto k
ci:
	ad = aN
	G = y
	ae = aq
	goto k
dR:
	ad = hf
	G = he
	ae = bm + 2
	goto k
ck:
	hd = 1
	he = bm + hd
	hf = hc + hd
	ut = int32(*(*uint16)(unsafe.Add(a, uint32(cD))))
	if ac == ut {
		hc = hf
		bm = he
		cD = cD + 2
		goto cj
	}
	goto dR
cl:
	bp = aK
	bq = aJ
	aO = aI
	goto cu
cm:
	bn = g8
	goto cn
co:
	cF = 38
	goto cp
cs:
	cI = base.B2i32(tM&503840772 == 0) | base.B2i32(2 < hm-G)
	if cI != 0 {
		goto dS
	}
	hn = y
dT:
	if cI != 0 {
		goto dU
	}
	ho = bj
dV:
	if cI != 0 {
		goto dW
	}
	hp = 0
dX:
	cJ = hp
	cK = ho
	bo = hn
	goto ct
dS:
	hn = aI
	goto dT
dU:
	ho = aJ
	goto dV
dW:
	hp = aK
	goto dX
cv:
	hr = ad
	cL = bp
	goto cw
cC:
	cP = hv
	goto cD
m:
	*(*uint16)(unsafe.Add(a, uint32(n)+108)) = uint16(bu)
	hy = 1
	m.StepsLeft = b - 1
	uG = Fn8749(m, n+40, n+108, 0, hy)
	a = m.M
	b = m.StepsLeft
	uH = *(*int32)(unsafe.Add(a, uint32(v)+100))
	uI = int32(*(*uint16)(unsafe.Add(a, uint32(v)+96)))
	cS = uI
	hz = bs
	bw = bv + hy
	cT = uH
	goto cL
cF:
	cR = aL
	goto cG
cH:
	if 127 < uint32(aP) {
		bu = aP
		bv = af
		goto m
	}
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[49]))))
	if uE != 0 {
		aR = af
		goto ai
	}
	goto cI
cJ:
	hx = 39
	uF = int32(*(*uint16)(unsafe.Add(a, uint32(cR+aQ<<1))))
	if uF == hx {
		bu = hx
		bv = aQ
		goto m
	}
	goto cK
cM:
	cU = cT
	goto cN
n:
	goto cW
cO:
	bx = uJ
	goto cP
cQ:
	aS = n + 46
	goto cR
cV:
	if bx <= K {
		goto am
	}
	if uint32(K) <= 1023 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = K
	uO = ar | 65504
	*(*uint16)(unsafe.Add(a, uint32(ag)+4)) = uint16(uO)
am:
	aT = 0
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = 1
	aU = aT + hE
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aS+aT<<(uint(hE)%32)))))
	if base.B2i32(aU == K)|base.B2i32(aV&64512 != 55296) == 0 {
		goto d0
	}
	if aV == 32 {
		bB = aU
		goto d1
	}
	cW = aV
	cX = aU
an:
	m.StepsLeft = b - 1
	uP = Fn8558(m, cW)
	a = m.M
	b = m.StepsLeft
	if uP == 0 {
		cY = aT
		goto d2
	}
	bB = cX
d1:
	if bB < K {
		aT = bB
		goto dZ
	}
	cY = bB
d2:
	if cY <= 0 {
		goto n
	}
	bC = 0
	m.StepsLeft = b - 1
	uQ = Fn8759(m, ag, bC, cY, bC, bC, bC)
	a = m.M
	b = m.StepsLeft
	goto n
cT:
	if K == 1 {
		goto d3
	}
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(aS-4+K<<1))))
	if hD&64512 != 55296 {
		bz = as
		bA = by
		goto M
	}
	bz = as + hD<<10 - 56613888
	bA = K - 2
	goto M
d3:
	bz = as
	bA = 0
	goto M
dY:
	uN = ar&30 | K<<5
	*(*uint16)(unsafe.Add(a, uint32(ag)+4)) = uint16(uN)
	goto am
d0:
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(aS+aU<<1))))
	if hF&64512 != 56320 {
		cW = aV
		cX = aU
		goto an
	}
	cW = aV<<10 + hF - 56613888
	cX = aT + 2
	goto an
cX:
	aW = uR
	goto cY
cZ:
	hG = cC
	goto c0
c2:
	uT = int32(*(*uint16)(unsafe.Add(a, uint32(c0))))
	A = uT
	goto c3
c4:
	uU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(A)>>4)&268435454)+uint32(_consts[43]))))
	bE = A&31 + uU<<2
	goto N
c5:
	if uint32(A) < 56320 {
		goto d4
	}
	hI = 0
d5:
	uV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(A)>>4)&268435454+hI)+uint32(_consts[43]))))
	bE = A&31 + uV<<2
	goto N
d4:
	hI = 640
	goto d5
c6:
	if base.B2i32(base.B2i32(A == 160)|base.B2i32(A == 8239) == 0)&base.B2i32(A != 8199) != 0 {
		c1 = hH
		goto aj
	}
	hJ = 0
	goto c7
c8:
	L = uZ
	goto c9
da:
	h6 = at >> 5
	goto dx
db:
	c2 = hL
	goto dc
dd:
	T = u0
	goto de
df:
	c3 = aL
	goto dg
dh:
	aX = cC
	goto di
dj:
	bH = up
	goto dk
dm:
	I = N
	O = U
	goto o
ak:
	c5 = U + 1
	if L <= c5 {
		au = c5
		goto P
	}
	c6 = hR + (bH + 2)
	aY = c5
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aY) < uint32(L) {
		goto d7
	}
d8:
	au = L
P:
	hU = N + 1
	if hU < T {
		goto d9
	}
	hV = hU
ea:
	aZ = N
	c7 = aX + N<<1
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T) <= uint32(aZ) {
		goto ec
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c7))))
	if uint32(a0) <= 55295 {
		goto ed
	}
	if uint32(a0) < 56320 {
		goto ee
	}
	hW = 0
ef:
	c8 = a0
	hX = hW
eg:
	av = c8
	hY = int32(uint32(c8)>>4)&4094 + hX<<1 + 25701952
eh:
	u6 = int32(*(*uint16)(unsafe.Add(a, uint32(hY))))
	hZ = 1
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(u6<<3+av&31<<(uint(hZ)%32))+uint32(_consts[54]))))
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(u7<<2)+uint32(_consts[55]))))
	if u8&hZ != 0 {
		goto ao
	}
	if uint32(av) <= 255 {
		goto ei
	}
	if base.B2i32(uint32(av-8234) < 4294967268)|base.B2i32(uint32(av-8208) < 24) != 0 {
		a1 = aZ
		goto ap
	}
ao:
	h0 = aZ + 1
	if h0 < T {
		aZ = h0
		c7 = c7 + 2
		goto eb
	}
	a1 = hV
ap:
	if cN|base.B2i32(a1 != N) == 0 {
		goto ej
	}
	if L <= au {
		bM = a1
		bN = au
		goto O
	}
	I = a1
	O = au
	goto o
dn:
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[56]))))
	if u4&4 != 0 {
		goto ak
	}
	I = N
	O = U
	goto o
do:
	I = N
	O = U
	goto o
d7:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c6))))
	if uint32(bJ) <= 255 {
		goto ek
	}
	hS = 65535
	if base.B2i32(uint32((bJ-8234)&hS) < 65508)|base.B2i32(uint32((bJ-8208)&hS) < 24) != 0 {
		au = aY
		goto P
	}
el:
	hT = aY + 1
	if L != hT {
		c6 = c6 + 2
		aY = hT
		goto d6
	}
	goto d8
ek:
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[56]))))
	if u5&4 != 0 {
		goto el
	}
	au = aY
	goto P
d9:
	hV = T
	goto ea
ec:
	c8 = 65535
	hX = 0
	goto eg
ed:
	av = a0
	hY = int32(uint32(a0)>>4)&4094 + 25701952
	goto eh
ee:
	hW = 320
	goto ef
ei:
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[56]))))
	if u9&4 != 0 {
		goto ao
	}
	a1 = aZ
	goto ap
ej:
	dn = 1
	goto K
q:
	h5 = I + 1
	if aw < L {
		N = h5
		U = aw
		goto dl
	}
	bM = h5
	bN = aw
	goto O
em:
	aw = O + 1
	goto q
dp:
	if uint32(O) < uint32(L) {
		goto en
	}
	h1 = 65535
eo:
	if uint32(I) < uint32(T) {
		goto ep
	}
	h2 = 65535
eq:
	if h1&65535 == h2&65535 {
		goto em
	}
	goto dq
en:
	va = int32(*(*uint16)(unsafe.Add(a, uint32(bH+O<<1))))
	h1 = va
	goto eo
ep:
	vb = int32(*(*uint16)(unsafe.Add(a, uint32(aX+I<<1))))
	h2 = vb
	goto eq
dr:
	da = 38
	goto ds
du:
	ve = int32(*(*uint16)(unsafe.Add(a, uint32(db))))
	if c9 == ve {
		db = db - 2
		bK = bK - 1
		goto dt
	}
	goto dv
dw:
	vf = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[56]))))
	if vf&4 == 0 {
		goto p
	}
	aw = O
	goto q
dy:
	h7 = hL
	goto dz
dA:
	h8 = aL
	goto dB
er:
	bO = n + 108
	vk = m.G0
	o = vk - 80
	m.G0 = o
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ib
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
	m.StepsLeft = b - 1
	ic = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if ic == ib {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 25905776
	vl = 648
	*(*uint16)(unsafe.Add(a, uint32(o)+20)) = uint16(vl)
	id = 25837860
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = id
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 21
	m.StepsLeft = b - 1
	vm = Fn8729(m, ic, o+16, bO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x))) = vm
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = id
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(o)+20)))
	if vn&4 == 0 {
		goto Q
	}
	vo = *(*int32)(unsafe.Add(a, uint32(o)+32))
	ie = vo - 4
	vp = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = vp - 1
	*(*int32)(unsafe.Add(a, uint32(ie))) = ig
	if ig != 0 {
		goto Q
	}
	vq = *(*int32)(unsafe.Add(a, uint32(o)+32))
	ih = vq - 4
	if ih == 25542640 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, ih)
	a = m.M
	b = m.StepsLeft
Q:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 25905776
et:
	m.StepsLeft = b - 1
	ii = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if ii == 0 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 25905818
	vr = 616
	*(*uint16)(unsafe.Add(a, uint32(o)+20)) = uint16(vr)
	ij = 25837860
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ij
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 20
	m.StepsLeft = b - 1
	vs = Fn8729(m, ii, o+16, bO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = vs
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ij
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(o)+20)))
	if vt&4 == 0 {
		goto R
	}
	vu = *(*int32)(unsafe.Add(a, uint32(o)+32))
	ik = vu - 4
	vv = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = vv - 1
	*(*int32)(unsafe.Add(a, uint32(ik))) = il
	if il != 0 {
		goto R
	}
	vw = *(*int32)(unsafe.Add(a, uint32(o)+32))
	im = vw - 4
	if im == 25542640 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1062(m, im)
	a = m.M
	b = m.StepsLeft
R:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25905818
ev:
	m.StepsLeft = b - 1
	in = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if in == 0 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 25905858
	vx = 456
	*(*uint16)(unsafe.Add(a, uint32(o)+20)) = uint16(vx)
	ip = 25837860
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ip
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 15
	m.StepsLeft = b - 1
	vy = Fn8729(m, in, o+16, bO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = vy
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ip
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+20)))
	if vz&4 == 0 {
		goto S
	}
	vA = *(*int32)(unsafe.Add(a, uint32(o)+32))
	iq = vA - 4
	vB = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = vB - 1
	*(*int32)(unsafe.Add(a, uint32(iq))) = ir
	if ir != 0 {
		goto S
	}
	vC = *(*int32)(unsafe.Add(a, uint32(o)+32))
	is = vC - 4
	if is == 25542640 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, is)
	a = m.M
	b = m.StepsLeft
S:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25905858
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	it = 0
	iu = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if base.B2i32(bP == it)|base.B2i32(iu == it) != 0 {
		goto aq
	}
	vD = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if vD == 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	vE = Fn8705(m, bP)
	a = m.M
	b = m.StepsLeft
	vF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	vG = Fn8705(m, vF)
	a = m.M
	b = m.StepsLeft
	vH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	m.StepsLeft = b - 1
	vI = Fn8705(m, vH)
	a = m.M
	b = m.StepsLeft
ex:
	m.G0 = o + 80
	*(*int32)(unsafe.Add(a, _consts[53])) = x
	iC = *(*int32)(unsafe.Add(a, uint32(n)+108))
	*(*int32)(unsafe.Add(a, _consts[52])) = iC
	if 0 < iC {
		P = aj
		goto h
	}
	bQ = x
	goto dD
dC:
	*(*int32)(unsafe.Add(a, _consts[57])) = 1363
	*(*int32)(unsafe.Add(a, _consts[51])) = 1
	*(*int32)(unsafe.Add(a, _consts[58])) = 6296
	m.StepsLeft = b - 1
	x = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 7
	*(*int32)(unsafe.Add(a, _consts[53])) = 0
	P = aj
	goto h
es:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	goto et
eu:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 0
	goto ev
ar:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = ix
	if dd == ix {
		goto as
	}
	m.StepsLeft = b - 1
	iy = Fn8674(m, dd)
	a = m.M
	b = m.StepsLeft
	if iy == 25542640 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn1062(m, iy)
	a = m.M
	b = m.StepsLeft
as:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if iA == iz {
		goto at
	}
	m.StepsLeft = b - 1
	iB = Fn8674(m, iA)
	a = m.M
	b = m.StepsLeft
	if iB == 25542640 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn1062(m, iB)
	a = m.M
	b = m.StepsLeft
at:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bO))) = 7
	goto ex
T:
	vJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dd = vJ
	goto ar
au:
	m.StepsLeft = b - 1
	iw = Fn8674(m, iv)
	a = m.M
	b = m.StepsLeft
	if iw == 25542640 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn1062(m, iw)
	a = m.M
	b = m.StepsLeft
	goto T
ew:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	io = *(*int32)(unsafe.Add(a, uint32(x)))
	if io != 0 {
		iv = io
		goto au
	}
	goto T
aq:
	if bP == 0 {
		dd = iu
		goto ar
	}
	iv = bP
	goto au
al:
	vM = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	P = vM
	goto h
dE:
	if iD&100663310 == 0 {
		goto al
	}
	vK = *(*int32)(unsafe.Add(a, uint32(bQ)))
	P = vK
	goto h
dF:
	df = vN
	goto dG
dH:
	ax = F
	goto r
dI:
	ax = F
	goto r
dK:
	vO = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if iF&2 != 0 {
		goto ey
	}
	iG = vO
ez:
	vP = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1+iG))))
	ak = vP
	goto dL
ey:
	iG = cC
	goto ez
eA:
	di = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	vT = *(*int32)(unsafe.Add(a, uint32(di)))
	if ak < vT {
		bX = 0
		goto U
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	bT = bS - 1
	iJ = 2
	if base.B2i32(bS == iJ)|base.B2i32(bS < iJ) != 0 {
		bX = bT
		goto U
	}
	vU = *(*int32)(unsafe.Add(a, uint32(di+bS<<2-8)))
	if vU <= ak {
		bX = bT
		goto U
	}
	iK = 0
	bU = int32(uint32(bT) >> 1)
	iL = bT
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(di+bU<<2)))
	vV = base.B2i32(ak < dj)
	if ak < dj {
		goto eC
	}
	bV = bU
eD:
	if ak < dj {
		goto eE
	}
	bW = iL
eF:
	iM = int32(uint32(bV+bW) >> 1)
	if bV != iM {
		iK = bV
		bU = iM
		iL = bW
		goto eB
	}
	bX = bW
U:
	iN = bX & 1
	goto dO
dM:
	bR = P
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bR)+48))
	if dg == 0 {
		goto eA
	}
	iI = *(*int32)(unsafe.Add(a, uint32(dg)+28))
	if iI == 0 {
		bR = dg + 4
		goto eG
	}
	dh = iI
	goto dN
eC:
	bV = iK
	goto eD
eE:
	bW = bU
	goto eF
dP:
	dm = vW
	goto dQ
cA:
	a6 = F
	b4 = G
	b5 = bj
	b6 = b0
	b7 = bZ
	b8 = bY
	goto G
cB:
	a3 = G + 1
	v1 = *(*int32)(unsafe.Add(a, uint32(v)+100))
	dr = int32(*(*int16)(unsafe.Add(a, uint32(v)+96)))
	if dr < 0 {
		goto eH
	}
	al = dr >> 5
eI:
	if base.B2i32(al <= a3)|base.B2i32(uint32(al) <= uint32(a3)) != 0 {
		goto I
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(v)+108))
	if dr&2 != 0 {
		goto eJ
	}
	ds = v2
eK:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(ds+a3<<1))))
	if uint32(b1) <= 255 {
		goto eL
	}
	iV = 65535
	if base.B2i32(uint32((b1-8234)&iV) < 65508)|base.B2i32(uint32((b1-8208)&iV) < 24) != 0 {
		goto I
	}
eM:
	iW = G + 2
	if base.B2i32(al <= iW)|base.B2i32(uint32(al) <= uint32(iW)) != 0 {
		b3 = a3
		goto l
	}
	dt = ds + G<<1 + 4
	a4 = a3
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(dt))))
	if uint32(b2) <= 255 {
		goto eO
	}
	iX = 65535
	if base.B2i32(uint32((b2-8234)&iX) < 65508)|base.B2i32(uint32((b2-8208)&iX) < 24) != 0 {
		b3 = a4
		goto l
	}
eP:
	iY = 2
	iZ = a4 + iY
	i0 = a4 + 1
	if base.B2i32(iZ < al)&base.B2i32(uint32(iZ) < uint32(al)) != 0 {
		dt = dt + iY
		a4 = i0
		goto eN
	}
	b3 = i0
	goto l
eH:
	al = v1
	goto eI
eJ:
	ds = aL
	goto eK
eL:
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[56]))))
	if v3&4 == 0 {
		goto I
	}
	goto eM
eO:
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[56]))))
	if v4&4 == 0 {
		b3 = a4
		goto l
	}
	goto eP
cy:
	dz = i3
	goto cz
bh:
	i4 = v5
	goto bi
bj:
	i5 = a7 + 6
	goto bk
bl:
	a8 = wb
	goto bm
bn:
	dC = Q + 98
	goto bo
bp:
	dE = 38
	goto bq
bs:
	wd = int32(*(*uint16)(unsafe.Add(a, uint32(dF))))
	if dD == wd {
		dF = dF - 2
		b9 = b9 - 1
		goto br
	}
	goto bt
bD:
	if cb == 0 {
		goto e
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if k4&1 == 0 {
		goto eQ
	}
	k8 = k4
eR:
	if k8&2 == 0 {
		goto eS
	}
eT:
	ym = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cf = g + 36
	yn = *(*int32)(unsafe.Add(a, uint32(cf)))
	if yn <= 0 {
		goto eU
	}
eV:
	ef = -1
av:
	j = ef
a:
	y6 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if y6 <= 0 {
		goto eW
	}
eX:
	ei = -1
aw:
	k = ei
b:
	zP = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if 0 < zP {
		goto e
	}
	tx = base.F64_mul(base.F64_convert_i32_s(k+j), float64(0.5))
	if j <= k {
		gB = tx
		goto ax
	}
	gA = base.F64_add(tx, float64(12))
	if base.F64_ge(gA, float64(24)) == 0 {
		gB = gA
		goto ax
	}
	gB = base.F64_add(gA, float64(-24))
ax:
	if ai != 12 {
		goto eY
	}
	ld = 0
eZ:
	ty = base.F64_sub(base.F64_add(base.F64_div(base.F64_convert_i32_s(ym), float64(60)), base.F64_convert_i32_s(ld)), gB)
	ej = 0
	if base.B2i32(base.F64_ge(ty, float64(-6)) == ej)|base.B2i32(base.F64_lt(ty, float64(6)) == ej) == ej {
		goto e0
	}
	m.StepsLeft = b - 1
	Fn8970(m, d, 9, 1)
	a = m.M
	b = m.StepsLeft
	goto e
e1:
	dN = 12
	jl = 0
	xS = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if jl < xS {
		ai = dN
		cb = jl
		goto y
	}
	if aC&1 == 0 {
		goto e2
	}
	jq = aC
e3:
	if jq&2 == 0 {
		goto e4
	}
e5:
	js = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if js != 0 {
		goto e6
	}
	jt = 12
e7:
	ju = jt
	goto bA
bu:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+111)))
	we = int32(*(*uint8)(unsafe.Add(a, uint32(d)+110)))
	if jb|we == 0 {
		goto e8
	}
	if jb == 0 {
		goto e1
	}
	goto bv
e8:
	wf = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if 0 < wf {
		goto e
	}
	wg = *(*int32)(unsafe.Add(a, uint32(a9)))
	if wg <= 0 {
		goto e9
	}
fa:
	dI = -1
ay:
	h = dI
c:
	wZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if wZ <= 0 {
		goto fb
	}
fc:
	dL = -1
az:
	i = dL
d:
	xI = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if 0 < xI {
		goto e
	}
	tw = base.F64_mul(base.F64_convert_i32_s(i+h), float64(0.5))
	if h <= i {
		bb = tw
		goto aA
	}
	gz = base.F64_add(tw, float64(12))
	if base.F64_ge(gz, float64(24)) == 0 {
		bb = gz
		goto aA
	}
	bb = base.F64_add(gz, float64(-24))
aA:
	m.StepsLeft = b - 1
	Fn8970(m, d, 11, base.I32_trunc_sat_f64_s(bb))
	a = m.M
	b = m.StepsLeft
	if base.F64_gt(bb, base.F64_trunc(bb)) != 0 {
		goto fd
	}
	jg = 0
fe:
	m.StepsLeft = b - 1
	Fn8970(m, d, 12, jg)
	a = m.M
	b = m.StepsLeft
	goto e
e9:
	switch c {
	case 0:
		dI = c
		goto ay
	case 1:
		goto ff
	default:
	}
	jc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(c == jc)&base.B2i32(jd == c) == 0 {
		goto fg
	}
	wh = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if c != wh {
		goto fh
	}
	wi = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if c != wi {
		goto fi
	}
	wj = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if c != wj {
		goto fj
	}
	wk = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if c != wk {
		goto fk
	}
	wl = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if c != wl {
		goto fl
	}
	wm = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if c != wm {
		goto fm
	}
	wn = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if c != wn {
		goto fn
	}
	wo = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if c != wo {
		goto fo
	}
	wp = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if c != wp {
		goto fp
	}
	wq = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if c != wq {
		goto fq
	}
	wr = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if c != wr {
		goto fr
	}
	ws = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if c != ws {
		goto fs
	}
	wt = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if c != wt {
		goto ft
	}
	wu = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if c != wu {
		goto fu
	}
	wv = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if c != wv {
		goto fv
	}
	ww = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if c != ww {
		goto fw
	}
	wx = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if c != wx {
		goto fx
	}
	wy = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c != wy {
		goto fy
	}
	wz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if c != wz {
		goto fz
	}
	wA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if c != wA {
		goto fA
	}
	wB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c != wB {
		goto fB
	}
	wC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if wC == c {
		goto aB
	}
	h = 2
	goto c
ff:
	h = 12
	goto c
aB:
	*(*int32)(unsafe.Add(a, uint32(a9))) = 1
	goto fa
fC:
	wD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == wD {
		goto fD
	}
	wE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c == wE {
		goto fE
	}
	wF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if c == wF {
		goto fF
	}
	wG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if c == wG {
		goto fG
	}
	wH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c == wH {
		goto fH
	}
	wI = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if c == wI {
		goto fI
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if c == wJ {
		goto fJ
	}
	wK = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if c == wK {
		goto fK
	}
	wL = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if c == wL {
		goto fL
	}
	wM = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if c == wM {
		goto fM
	}
	wN = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if c == wN {
		goto fN
	}
	wO = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if c == wO {
		goto fO
	}
	wP = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if c == wP {
		goto fP
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if c == wQ {
		goto fQ
	}
	wR = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if c == wR {
		goto fR
	}
	wS = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if c == wS {
		goto fS
	}
	wT = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if c == wT {
		goto fT
	}
	wU = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if c == wU {
		goto fU
	}
	wV = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if c == wV {
		goto fV
	}
	wW = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if c == wW {
		goto fW
	}
	wX = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if c == wX {
		goto fX
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)+92))
	wY = base.B2i32(dG == c)
	if dG == c {
		goto fY
	}
	dH = 23
fZ:
	if dG == c {
		goto f0
	}
	if c == jd {
		dI = dH
		goto ay
	}
	goto aB
fg:
	if c != jc {
		goto fC
	}
	h = 0
	goto c
fh:
	h = 23
	goto c
fi:
	h = 22
	goto c
fj:
	h = 21
	goto c
fk:
	h = 20
	goto c
fl:
	h = 19
	goto c
fm:
	h = 18
	goto c
fn:
	h = 17
	goto c
fo:
	h = 16
	goto c
fp:
	h = 15
	goto c
fq:
	h = 14
	goto c
fr:
	h = 13
	goto c
fs:
	h = 12
	goto c
ft:
	h = 11
	goto c
fu:
	h = 10
	goto c
fv:
	h = 9
	goto c
fw:
	h = 8
	goto c
fx:
	h = 7
	goto c
fy:
	h = 6
	goto c
fz:
	h = 5
	goto c
fA:
	h = 4
	goto c
fB:
	h = 3
	goto c
fD:
	h = 1
	goto c
fE:
	h = 2
	goto c
fF:
	h = 3
	goto c
fG:
	h = 4
	goto c
fH:
	h = 5
	goto c
fI:
	h = 6
	goto c
fJ:
	h = 7
	goto c
fK:
	h = 8
	goto c
fL:
	h = 9
	goto c
fM:
	h = 10
	goto c
fN:
	h = 11
	goto c
fO:
	h = 12
	goto c
fP:
	h = 13
	goto c
fQ:
	h = 14
	goto c
fR:
	h = 15
	goto c
fS:
	h = 16
	goto c
fT:
	h = 17
	goto c
fU:
	h = 18
	goto c
fV:
	h = 19
	goto c
fW:
	h = 20
	goto c
fX:
	h = 21
	goto c
fY:
	dH = 22
	goto fZ
f0:
	h = dH
	goto c
fb:
	switch c {
	case 0:
		dL = c
		goto az
	case 1:
		goto f1
	default:
	}
	je = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(c == je)&base.B2i32(jf == c) == 0 {
		goto f2
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c != w0 {
		goto f3
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c != w1 {
		goto f4
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if c != w2 {
		goto f5
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if c != w3 {
		goto f6
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c != w4 {
		goto f7
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if c != w5 {
		goto f8
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if c != w6 {
		goto f9
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if c != w7 {
		goto ga
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if c != w8 {
		goto gb
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if c != w9 {
		goto gc
	}
	xa = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if c != xa {
		goto gd
	}
	xb = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if c != xb {
		goto ge
	}
	xc = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if c != xc {
		goto gf
	}
	xd = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if c != xd {
		goto gg
	}
	xe = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if c != xe {
		goto gh
	}
	xf = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if c != xf {
		goto gi
	}
	xg = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if c != xg {
		goto gj
	}
	xh = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if c != xh {
		goto gk
	}
	xi = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if c != xi {
		goto gl
	}
	xj = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if c != xj {
		goto gm
	}
	xk = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if c != xk {
		goto gn
	}
	xl = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if xl == c {
		goto aC
	}
	i = 22
	goto d
f1:
	i = 12
	goto d
aC:
	*(*int32)(unsafe.Add(a, uint32(a9))) = 1
	goto fc
gp:
	xm = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if c == xm {
		goto gq
	}
	xn = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if c == xn {
		goto gr
	}
	xo = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if c == xo {
		goto gs
	}
	xp = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if c == xp {
		goto gt
	}
	xq = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if c == xq {
		goto gu
	}
	xr = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if c == xr {
		goto gv
	}
	xs = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if c == xs {
		goto gw
	}
	xt = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if c == xt {
		goto gx
	}
	xu = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if c == xu {
		goto gy
	}
	xv = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if c == xv {
		goto gz
	}
	xw = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if c == xw {
		goto gA
	}
	xx = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if c == xx {
		goto gB
	}
	xy = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if c == xy {
		goto gC
	}
	xz = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if c == xz {
		goto gD
	}
	xA = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if c == xA {
		goto gE
	}
	xB = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if c == xB {
		goto gF
	}
	xC = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if c == xC {
		goto gG
	}
	xD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c == xD {
		goto gH
	}
	xE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if c == xE {
		goto gI
	}
	xF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if c == xF {
		goto gJ
	}
	xG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c == xG {
		goto gK
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	xH = base.B2i32(dJ == c)
	if dJ == c {
		goto gL
	}
	dK = 1
gM:
	if c == je {
		goto gN
	}
	if dJ == c {
		dL = dK
		goto az
	}
	goto aC
f2:
	if c != jf {
		goto gp
	}
	i = 24
	goto d
f3:
	i = 1
	goto d
f4:
	i = 2
	goto d
f5:
	i = 3
	goto d
f6:
	i = 4
	goto d
f7:
	i = 5
	goto d
f8:
	i = 6
	goto d
f9:
	i = 7
	goto d
ga:
	i = 8
	goto d
gb:
	i = 9
	goto d
gc:
	i = 10
	goto d
gd:
	i = 11
	goto d
ge:
	i = 12
	goto d
gf:
	i = 13
	goto d
gg:
	i = 14
	goto d
gh:
	i = 15
	goto d
gi:
	i = 16
	goto d
gj:
	i = 17
	goto d
gk:
	i = 18
	goto d
gl:
	i = 19
	goto d
gm:
	i = 20
	goto d
gn:
	i = 21
	goto d
gq:
	i = 23
	goto d
gr:
	i = 22
	goto d
gs:
	i = 21
	goto d
gt:
	i = 20
	goto d
gu:
	i = 19
	goto d
gv:
	i = 18
	goto d
gw:
	i = 17
	goto d
gx:
	i = 16
	goto d
gy:
	i = 15
	goto d
gz:
	i = 14
	goto d
gA:
	i = 13
	goto d
gB:
	i = 12
	goto d
gC:
	i = 11
	goto d
gD:
	i = 10
	goto d
gE:
	i = 9
	goto d
gF:
	i = 8
	goto d
gG:
	i = 7
	goto d
gH:
	i = 6
	goto d
gI:
	i = 5
	goto d
gJ:
	i = 4
	goto d
gK:
	i = 3
	goto d
gL:
	dK = 2
	goto gM
gN:
	i = dK
	goto d
fd:
	jg = 30
	goto fe
bw:
	xK = *(*int32)(unsafe.Add(a, uint32(d)))
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+124))
	m.StepsLeft = b - 1
	m.T0[xL].(func(*base.Module, int32, int32))(m, d, g+36)
	a = m.M
	b = m.StepsLeft
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	xM = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if 0 < xM {
		cc = ca
		cd = dM
		goto x
	}
	if dM&20 == 4 {
		goto gO
	}
	jh = -12
gP:
	ji = jh&dM | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(ji)
	jj = ji
	goto bx
gO:
	jh = -10
	goto gP
by:
	xN = *(*int32)(unsafe.Add(a, uint32(d)))
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+128))
	m.StepsLeft = b - 1
	m.T0[xO].(func(*base.Module, int32, int32))(m, d, g+36)
	a = m.M
	b = m.StepsLeft
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	xP = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if 0 < xP {
		cc = ca
		cd = jk
		goto x
	}
	xQ = jk | 6
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(xQ)
	goto bz
e2:
	xT = *(*int32)(unsafe.Add(a, uint32(d)))
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+124))
	m.StepsLeft = b - 1
	m.T0[xU].(func(*base.Module, int32, int32))(m, d, g+36)
	a = m.M
	b = m.StepsLeft
	jm = 0
	xV = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if jm < xV {
		ai = dN
		cb = jm
		goto y
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if jn&20 == 4 {
		goto gQ
	}
	jo = -12
gR:
	jp = jo&jn | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(jp)
	jq = jp
	goto e3
gQ:
	jo = -10
	goto gR
e4:
	xW = *(*int32)(unsafe.Add(a, uint32(d)))
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+128))
	m.StepsLeft = b - 1
	m.T0[xX].(func(*base.Module, int32, int32))(m, d, g+36)
	a = m.M
	b = m.StepsLeft
	jr = 0
	xY = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if jr < xY {
		ai = dN
		cb = jr
		goto y
	}
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	x0 = xZ | 6
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(x0)
	goto e5
e6:
	jt = js
	goto e7
bB:
	jv = ai
	goto bC
bE:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 0
	x2 = *(*int32)(unsafe.Add(a, uint32(d)))
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)+128))
	m.StepsLeft = b - 1
	m.T0[x3].(func(*base.Module, int32, int32))(m, d, g+40)
	a = m.M
	b = m.StepsLeft
	goto bF
bG:
	x4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(x4)
	jx = 24
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	p = base.I32_extend8_s(x5)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+100)))
	x6 = base.B2i32(base.I32_extend8_s(ce) <= p)
	jy = 127
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+101)))
	jA = base.I32_extend8_s(jz)
	if base.I32_extend8_s(ce) <= p {
		goto gT
	}
	dO = ce
gU:
	jB = base.B2i32(p < jA) & base.B2i32(jA < base.I32_extend8_s(dO))
	if jB != 0 {
		goto gV
	}
	jC = 0 - (x6 | base.B2i32(ce == jy))
gW:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+102)))
	jE = base.I32_extend8_s(jD)
	if jB != 0 {
		goto gX
	}
	dP = dO
gY:
	jF = base.B2i32(p < jE) & base.B2i32(jE < base.I32_extend8_s(dP))
	if jF != 0 {
		goto gZ
	}
	jG = jC
g0:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+103)))
	jI = base.I32_extend8_s(jH)
	if jF != 0 {
		goto g1
	}
	dQ = dP
g2:
	jJ = base.B2i32(p < jI) & base.B2i32(jI < base.I32_extend8_s(dQ))
	if jJ != 0 {
		goto g3
	}
	jK = jG
g4:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+104)))
	jM = base.I32_extend8_s(jL)
	if jJ != 0 {
		goto g5
	}
	dR = dQ
g6:
	jN = base.B2i32(p < jM) & base.B2i32(jM < base.I32_extend8_s(dR))
	if jN != 0 {
		goto g7
	}
	jO = jK
g8:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+105)))
	jQ = base.I32_extend8_s(jP)
	if jN != 0 {
		goto g9
	}
	dS = dR
ha:
	jR = base.B2i32(p < jQ) & base.B2i32(jQ < base.I32_extend8_s(dS))
	if jR != 0 {
		goto hb
	}
	jS = jO
hc:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+106)))
	jU = base.I32_extend8_s(jT)
	if jR != 0 {
		goto hd
	}
	dT = dS
he:
	jV = base.B2i32(p < jU) & base.B2i32(jU < base.I32_extend8_s(dT))
	if jV != 0 {
		goto hf
	}
	jW = jS
hg:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+107)))
	jY = base.I32_extend8_s(jX)
	if jV != 0 {
		goto hh
	}
	dU = dT
hi:
	jZ = base.B2i32(p < jY) & base.B2i32(jY < base.I32_extend8_s(dU))
	if jZ != 0 {
		goto hj
	}
	j0 = jW
hk:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+108)))
	j2 = base.I32_extend8_s(j1)
	if jZ != 0 {
		goto hl
	}
	dV = dU
hm:
	j3 = base.B2i32(p < j2) & base.B2i32(j2 < base.I32_extend8_s(dV))
	if j3 != 0 {
		goto hn
	}
	j4 = j0
ho:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+109)))
	j6 = base.I32_extend8_s(j5)
	if j3 != 0 {
		goto hp
	}
	dW = dV
hq:
	j7 = base.B2i32(p < j6) & base.B2i32(j6 < base.I32_extend8_s(dW))
	if j7 != 0 {
		goto hr
	}
	j8 = j4
hs:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+110)))
	ka = base.I32_extend8_s(j9)
	if j7 != 0 {
		goto ht
	}
	dX = dW
hu:
	kb = base.B2i32(p < ka) & base.B2i32(ka < base.I32_extend8_s(dX))
	if kb != 0 {
		goto hv
	}
	kc = j8
hw:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+111)))
	ke = base.I32_extend8_s(kd)
	if kb != 0 {
		goto hx
	}
	dY = dX
hy:
	kf = base.B2i32(p < ke) & base.B2i32(ke < base.I32_extend8_s(dY))
	if kf != 0 {
		goto hz
	}
	kg = kc
hA:
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	ki = base.I32_extend8_s(kh)
	if kf != 0 {
		goto hB
	}
	dZ = dY
hC:
	kj = base.B2i32(p < ki) & base.B2i32(ki < base.I32_extend8_s(dZ))
	if kj != 0 {
		goto hD
	}
	kk = kg
hE:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+113)))
	km = base.I32_extend8_s(kl)
	if kj != 0 {
		goto hF
	}
	d0 = dZ
hG:
	kn = base.B2i32(p < km) & base.B2i32(km < base.I32_extend8_s(d0))
	if kn != 0 {
		goto hH
	}
	ko = kk
hI:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+114)))
	kq = base.I32_extend8_s(kp)
	if kn != 0 {
		goto hJ
	}
	d1 = d0
hK:
	kr = base.B2i32(p < kq) & base.B2i32(kq < base.I32_extend8_s(d1))
	if kr != 0 {
		goto hL
	}
	ks = ko
hM:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+115)))
	ku = base.I32_extend8_s(kt)
	if kr != 0 {
		goto hN
	}
	d2 = d1
hO:
	kv = base.B2i32(p < ku) & base.B2i32(ku < base.I32_extend8_s(d2))
	if kv != 0 {
		goto hP
	}
	kw = ks
hQ:
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+116)))
	ky = base.I32_extend8_s(kx)
	if kv != 0 {
		goto hR
	}
	d3 = d2
hS:
	kz = base.B2i32(p < ky) & base.B2i32(ky < base.I32_extend8_s(d3))
	if kz != 0 {
		goto hT
	}
	kA = kw
hU:
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+117)))
	kC = base.I32_extend8_s(kB)
	if kz != 0 {
		goto hV
	}
	d4 = d3
hW:
	kD = base.B2i32(p < kC) & base.B2i32(kC < base.I32_extend8_s(d4))
	if kD != 0 {
		goto hX
	}
	kE = kA
hY:
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+118)))
	kG = base.I32_extend8_s(kF)
	if kD != 0 {
		goto hZ
	}
	d5 = d4
h0:
	kH = base.B2i32(p < kG) & base.B2i32(kG < base.I32_extend8_s(d5))
	if kH != 0 {
		goto h1
	}
	kI = kE
h2:
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+119)))
	kK = base.I32_extend8_s(kJ)
	if kH != 0 {
		goto h3
	}
	d6 = d5
h4:
	kL = base.B2i32(p < kK) & base.B2i32(kK < base.I32_extend8_s(d6))
	if kL != 0 {
		goto h5
	}
	kM = kI
h6:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+120)))
	kO = base.I32_extend8_s(kN)
	if kL != 0 {
		goto h7
	}
	d7 = d6
h8:
	kP = base.B2i32(p < kO) & base.B2i32(kO < base.I32_extend8_s(d7))
	if kP != 0 {
		goto h9
	}
	kQ = kM
ia:
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+121)))
	kS = base.I32_extend8_s(kR)
	if kP != 0 {
		goto ib
	}
	d8 = d7
ic:
	kT = base.B2i32(p < kS) & base.B2i32(kS < base.I32_extend8_s(d8))
	if kT != 0 {
		goto id
	}
	kU = kQ
ie:
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+122)))
	kW = base.I32_extend8_s(kV)
	if kT != 0 {
		goto ig
	}
	d9 = d8
ih:
	kX = base.B2i32(p < kW) & base.B2i32(kW < base.I32_extend8_s(d9))
	if kX != 0 {
		goto ii
	}
	ea = kU
ij:
	x7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+123)))
	kY = base.I32_extend8_s(x7)
	if kX != 0 {
		goto ik
	}
	kZ = d9
il:
	if kY < base.I32_extend8_s(kZ) {
		goto im
	}
	k0 = ea
in:
	if p < kY {
		goto io
	}
	eb = ea
ip:
	if 0 <= eb {
		goto iq
	}
ir:
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	x9 = x8 + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(x9)
	ya = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	ec = ya
	goto bH
gT:
	dO = jy
	goto gU
gV:
	jC = 1
	goto gW
gX:
	dP = jz
	goto gY
gZ:
	jG = 2
	goto g0
g1:
	dQ = jD
	goto g2
g3:
	jK = 3
	goto g4
g5:
	dR = jH
	goto g6
g7:
	jO = 4
	goto g8
g9:
	dS = jL
	goto ha
hb:
	jS = 5
	goto hc
hd:
	dT = jP
	goto he
hf:
	jW = 6
	goto hg
hh:
	dU = jT
	goto hi
hj:
	j0 = 7
	goto hk
hl:
	dV = jX
	goto hm
hn:
	j4 = 8
	goto ho
hp:
	dW = j1
	goto hq
hr:
	j8 = 9
	goto hs
ht:
	dX = j5
	goto hu
hv:
	kc = 10
	goto hw
hx:
	dY = j9
	goto hy
hz:
	kg = 11
	goto hA
hB:
	dZ = kd
	goto hC
hD:
	kk = 12
	goto hE
hF:
	d0 = kh
	goto hG
hH:
	ko = 13
	goto hI
hJ:
	d1 = kl
	goto hK
hL:
	ks = 14
	goto hM
hN:
	d2 = kp
	goto hO
hP:
	kw = 15
	goto hQ
hR:
	d3 = kt
	goto hS
hT:
	kA = 16
	goto hU
hV:
	d4 = kx
	goto hW
hX:
	kE = 17
	goto hY
hZ:
	d5 = kB
	goto h0
h1:
	kI = 18
	goto h2
h3:
	d6 = kF
	goto h4
h5:
	kM = 19
	goto h6
h7:
	d7 = kJ
	goto h8
h9:
	kQ = 20
	goto ia
ib:
	d8 = kN
	goto ic
id:
	kU = 21
	goto ie
ig:
	d9 = kR
	goto ih
ii:
	ea = 22
	goto ij
ik:
	kZ = kV
	goto il
im:
	k0 = 23
	goto in
io:
	eb = k0
	goto ip
iq:
	k1 = 1
	k2 = p + k1
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(k2)
	*(*uint8)(unsafe.Add(a, uint32(eb+(d+100)))) = uint8(k2)
	k3 = jx - k1
	if k3 != 0 {
		jx = k3
		goto gS
	}
	goto ir
eQ:
	ye = *(*int32)(unsafe.Add(a, uint32(d)))
	yf = *(*int32)(unsafe.Add(a, uint32(ye)+124))
	m.StepsLeft = b - 1
	m.T0[yf].(func(*base.Module, int32, int32))(m, d, g+36)
	a = m.M
	b = m.StepsLeft
	yg = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if 0 < yg {
		goto e
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if k5&20 == 4 {
		goto is
	}
	k6 = -12
it:
	k7 = k6&k5 | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(k7)
	k8 = k7
	goto eR
is:
	k6 = -10
	goto it
eS:
	yh = *(*int32)(unsafe.Add(a, uint32(d)))
	yi = *(*int32)(unsafe.Add(a, uint32(yh)+128))
	m.StepsLeft = b - 1
	m.T0[yi].(func(*base.Module, int32, int32))(m, d, g+36)
	a = m.M
	b = m.StepsLeft
	yj = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if 0 < yj {
		goto e
	}
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	yl = yk | 6
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(yl)
	goto eT
eU:
	switch c {
	case 0:
		ef = c
		goto av
	case 1:
		goto iu
	default:
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	la = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(c == k9)&base.B2i32(la == c) == 0 {
		goto iv
	}
	yo = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if c != yo {
		goto iw
	}
	yp = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if c != yp {
		goto ix
	}
	yq = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if c != yq {
		goto iy
	}
	yr = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if c != yr {
		goto iz
	}
	ys = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if c != ys {
		goto iA
	}
	yt = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if c != yt {
		goto iB
	}
	yu = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if c != yu {
		goto iC
	}
	yv = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if c != yv {
		goto iD
	}
	yw = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if c != yw {
		goto iE
	}
	yx = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if c != yx {
		goto iF
	}
	yy = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if c != yy {
		goto iG
	}
	yz = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if c != yz {
		goto iH
	}
	yA = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if c != yA {
		goto iI
	}
	yB = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if c != yB {
		goto iJ
	}
	yC = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if c != yC {
		goto iK
	}
	yD = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if c != yD {
		goto iL
	}
	yE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if c != yE {
		goto iM
	}
	yF = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c != yF {
		goto iN
	}
	yG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if c != yG {
		goto iO
	}
	yH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if c != yH {
		goto iP
	}
	yI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c != yI {
		goto iQ
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if yJ == c {
		goto aD
	}
	j = 2
	goto a
iu:
	j = 12
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(cf))) = 1
	goto eV
iR:
	yK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == yK {
		goto iS
	}
	yL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c == yL {
		goto iT
	}
	yM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if c == yM {
		goto iU
	}
	yN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if c == yN {
		goto iV
	}
	yO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c == yO {
		goto iW
	}
	yP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if c == yP {
		goto iX
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if c == yQ {
		goto iY
	}
	yR = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if c == yR {
		goto iZ
	}
	yS = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if c == yS {
		goto i0
	}
	yT = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if c == yT {
		goto i1
	}
	yU = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if c == yU {
		goto i2
	}
	yV = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if c == yV {
		goto i3
	}
	yW = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if c == yW {
		goto i4
	}
	yX = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if c == yX {
		goto i5
	}
	yY = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if c == yY {
		goto i6
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if c == yZ {
		goto i7
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if c == y0 {
		goto i8
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if c == y1 {
		goto i9
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if c == y2 {
		goto ja
	}
	y3 = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if c == y3 {
		goto jb
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if c == y4 {
		goto jc
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e)+92))
	y5 = base.B2i32(ed == c)
	if ed == c {
		goto jd
	}
	ee = 23
je:
	if ed == c {
		goto jf
	}
	if c == la {
		ef = ee
		goto av
	}
	goto aD
iv:
	if c != k9 {
		goto iR
	}
	j = 0
	goto a
iw:
	j = 23
	goto a
ix:
	j = 22
	goto a
iy:
	j = 21
	goto a
iz:
	j = 20
	goto a
iA:
	j = 19
	goto a
iB:
	j = 18
	goto a
iC:
	j = 17
	goto a
iD:
	j = 16
	goto a
iE:
	j = 15
	goto a
iF:
	j = 14
	goto a
iG:
	j = 13
	goto a
iH:
	j = 12
	goto a
iI:
	j = 11
	goto a
iJ:
	j = 10
	goto a
iK:
	j = 9
	goto a
iL:
	j = 8
	goto a
iM:
	j = 7
	goto a
iN:
	j = 6
	goto a
iO:
	j = 5
	goto a
iP:
	j = 4
	goto a
iQ:
	j = 3
	goto a
iS:
	j = 1
	goto a
iT:
	j = 2
	goto a
iU:
	j = 3
	goto a
iV:
	j = 4
	goto a
iW:
	j = 5
	goto a
iX:
	j = 6
	goto a
iY:
	j = 7
	goto a
iZ:
	j = 8
	goto a
i0:
	j = 9
	goto a
i1:
	j = 10
	goto a
i2:
	j = 11
	goto a
i3:
	j = 12
	goto a
i4:
	j = 13
	goto a
i5:
	j = 14
	goto a
i6:
	j = 15
	goto a
i7:
	j = 16
	goto a
i8:
	j = 17
	goto a
i9:
	j = 18
	goto a
ja:
	j = 19
	goto a
jb:
	j = 20
	goto a
jc:
	j = 21
	goto a
jd:
	ee = 22
	goto je
jf:
	j = ee
	goto a
eW:
	switch c {
	case 0:
		ei = c
		goto aw
	case 1:
		goto jg
	default:
	}
	lb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lc = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(c == lb)&base.B2i32(lc == c) == 0 {
		goto jh
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c != y7 {
		goto ji
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c != y8 {
		goto jj
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if c != y9 {
		goto jk
	}
	za = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if c != za {
		goto jl
	}
	zb = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c != zb {
		goto jm
	}
	zc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if c != zc {
		goto jn
	}
	zd = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if c != zd {
		goto jo
	}
	ze = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if c != ze {
		goto jp
	}
	zf = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if c != zf {
		goto jq
	}
	zg = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if c != zg {
		goto jr
	}
	zh = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if c != zh {
		goto js
	}
	zi = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if c != zi {
		goto jt
	}
	zj = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if c != zj {
		goto ju
	}
	zk = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if c != zk {
		goto jv
	}
	zl = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if c != zl {
		goto jw
	}
	zm = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if c != zm {
		goto jx
	}
	zn = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if c != zn {
		goto jy
	}
	zo = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if c != zo {
		goto jz
	}
	zp = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if c != zp {
		goto jA
	}
	zq = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if c != zq {
		goto jB
	}
	zr = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if c != zr {
		goto jC
	}
	zs = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if zs == c {
		goto aE
	}
	k = 22
	goto b
jg:
	k = 12
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(cf))) = 1
	goto eX
jD:
	zt = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if c == zt {
		goto jE
	}
	zu = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if c == zu {
		goto jF
	}
	zv = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if c == zv {
		goto jG
	}
	zw = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if c == zw {
		goto jH
	}
	zx = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if c == zx {
		goto jI
	}
	zy = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if c == zy {
		goto jJ
	}
	zz = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if c == zz {
		goto jK
	}
	zA = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if c == zA {
		goto jL
	}
	zB = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if c == zB {
		goto jM
	}
	zC = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if c == zC {
		goto jN
	}
	zD = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if c == zD {
		goto jO
	}
	zE = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if c == zE {
		goto jP
	}
	zF = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if c == zF {
		goto jQ
	}
	zG = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if c == zG {
		goto jR
	}
	zH = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if c == zH {
		goto jS
	}
	zI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if c == zI {
		goto jT
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if c == zJ {
		goto jU
	}
	zK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c == zK {
		goto jV
	}
	zL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if c == zL {
		goto jW
	}
	zM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if c == zM {
		goto jX
	}
	zN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c == zN {
		goto jY
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	zO = base.B2i32(eg == c)
	if eg == c {
		goto jZ
	}
	eh = 1
j0:
	if c == lb {
		goto j1
	}
	if eg == c {
		ei = eh
		goto aw
	}
	goto aE
jh:
	if c != lc {
		goto jD
	}
	k = 24
	goto b
ji:
	k = 1
	goto b
jj:
	k = 2
	goto b
jk:
	k = 3
	goto b
jl:
	k = 4
	goto b
jm:
	k = 5
	goto b
jn:
	k = 6
	goto b
jo:
	k = 7
	goto b
jp:
	k = 8
	goto b
jq:
	k = 9
	goto b
jr:
	k = 10
	goto b
js:
	k = 11
	goto b
jt:
	k = 12
	goto b
ju:
	k = 13
	goto b
jv:
	k = 14
	goto b
jw:
	k = 15
	goto b
jx:
	k = 16
	goto b
jy:
	k = 17
	goto b
jz:
	k = 18
	goto b
jA:
	k = 19
	goto b
jB:
	k = 20
	goto b
jC:
	k = 21
	goto b
jE:
	k = 23
	goto b
jF:
	k = 22
	goto b
jG:
	k = 21
	goto b
jH:
	k = 20
	goto b
jI:
	k = 19
	goto b
jJ:
	k = 18
	goto b
jK:
	k = 17
	goto b
jL:
	k = 16
	goto b
jM:
	k = 15
	goto b
jN:
	k = 14
	goto b
jO:
	k = 13
	goto b
jP:
	k = 12
	goto b
jQ:
	k = 11
	goto b
jR:
	k = 10
	goto b
jS:
	k = 9
	goto b
jT:
	k = 8
	goto b
jU:
	k = 7
	goto b
jV:
	k = 6
	goto b
jW:
	k = 5
	goto b
jX:
	k = 4
	goto b
jY:
	k = 3
	goto b
jZ:
	eh = 2
	goto j0
j1:
	k = eh
	goto b
eY:
	ld = ai
	goto eZ
e0:
	m.StepsLeft = b - 1
	Fn8970(m, d, 9, 0)
	a = m.M
	b = m.StepsLeft
	goto e
bI:
	zQ = *(*int32)(unsafe.Add(a, uint32(d)))
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)+12))
	m.StepsLeft = b - 1
	W = m.T0[zR].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto j2
	}
	tz = float64(0)
	zS = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if 0 < zS {
		gC = tz
		goto aF
	}
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(W)+140)))
	if zT&1 == 0 {
		goto j3
	}
j4:
	BS = *(*float64)(unsafe.Add(a, uint32(W)+128))
	gC = BS
aF:
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+352)))
	if zY == 0 {
		goto aG
	}
	BT = *(*float64)(unsafe.Add(a, uint32(Q)+328))
	if base.F64_lt(gC, BT) == 0 {
		goto aG
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(Q)+340))
	z0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if z0&8 != 0 {
		goto j5
	}
j6:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = zZ + 100
	li = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	if li == 127 {
		goto j7
	}
	eI = li
j8:
	*(*uint8)(unsafe.Add(a, uint32(d)+101)) = uint8(eI)
	Aa = eI + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(Aa)
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	Ac = Ab & 244
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(Ac)
aG:
	Ad = *(*int32)(unsafe.Add(a, uint32(W)))
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)+4))
	m.StepsLeft = b - 1
	m.T0[Ae].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	Af = *(*int32)(unsafe.Add(a, uint32(g)+16))
	mU = Af
	goto bJ
j2:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 7
	z = d
	Y = am
	C = g
	Z = ay
	D = az
	V = aA
	aa = aB
	goto g
j3:
	zU = *(*int32)(unsafe.Add(a, uint32(W)))
	zV = *(*int32)(unsafe.Add(a, uint32(zU)+124))
	m.StepsLeft = b - 1
	m.T0[zV].(func(*base.Module, int32, int32))(m, W, g+36)
	a = m.M
	b = m.StepsLeft
	zW = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if 0 < zW {
		gC = tz
		goto aF
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(W)+140)))
	if lg&20 == 4 {
		goto j9
	}
	lh = -12
ka:
	zX = lh&lg | 1
	*(*uint8)(unsafe.Add(a, uint32(W)+140)) = uint8(zX)
	goto j4
j9:
	lh = -10
	goto ka
j5:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 0
	z1 = *(*int32)(unsafe.Add(a, uint32(d)))
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)+128))
	m.StepsLeft = b - 1
	m.T0[z2].(func(*base.Module, int32, int32))(m, d, g+40)
	a = m.M
	b = m.StepsLeft
	goto j6
j7:
	z3 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(z3)
	lj = 24
kb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	q = base.I32_extend8_s(z4)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+100)))
	z5 = base.B2i32(base.I32_extend8_s(cg) <= q)
	lk = 127
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(d)+101)))
	lm = base.I32_extend8_s(ll)
	if base.I32_extend8_s(cg) <= q {
		goto kc
	}
	ek = cg
kd:
	ln = base.B2i32(q < lm) & base.B2i32(lm < base.I32_extend8_s(ek))
	if ln != 0 {
		goto ke
	}
	lo = 0 - (z5 | base.B2i32(cg == lk))
kf:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+102)))
	lq = base.I32_extend8_s(lp)
	if ln != 0 {
		goto kg
	}
	el = ek
kh:
	lr = base.B2i32(q < lq) & base.B2i32(lq < base.I32_extend8_s(el))
	if lr != 0 {
		goto ki
	}
	ls = lo
kj:
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+103)))
	lu = base.I32_extend8_s(lt)
	if lr != 0 {
		goto kk
	}
	em = el
kl:
	lv = base.B2i32(q < lu) & base.B2i32(lu < base.I32_extend8_s(em))
	if lv != 0 {
		goto km
	}
	lw = ls
kn:
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+104)))
	ly = base.I32_extend8_s(lx)
	if lv != 0 {
		goto ko
	}
	en = em
kp:
	lz = base.B2i32(q < ly) & base.B2i32(ly < base.I32_extend8_s(en))
	if lz != 0 {
		goto kq
	}
	lA = lw
kr:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+105)))
	lC = base.I32_extend8_s(lB)
	if lz != 0 {
		goto ks
	}
	eo = en
kt:
	lD = base.B2i32(q < lC) & base.B2i32(lC < base.I32_extend8_s(eo))
	if lD != 0 {
		goto ku
	}
	lE = lA
kv:
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+106)))
	lG = base.I32_extend8_s(lF)
	if lD != 0 {
		goto kw
	}
	ep = eo
kx:
	lH = base.B2i32(q < lG) & base.B2i32(lG < base.I32_extend8_s(ep))
	if lH != 0 {
		goto ky
	}
	lI = lE
kz:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+107)))
	lK = base.I32_extend8_s(lJ)
	if lH != 0 {
		goto kA
	}
	eq = ep
kB:
	lL = base.B2i32(q < lK) & base.B2i32(lK < base.I32_extend8_s(eq))
	if lL != 0 {
		goto kC
	}
	lM = lI
kD:
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+108)))
	lO = base.I32_extend8_s(lN)
	if lL != 0 {
		goto kE
	}
	er = eq
kF:
	lP = base.B2i32(q < lO) & base.B2i32(lO < base.I32_extend8_s(er))
	if lP != 0 {
		goto kG
	}
	lQ = lM
kH:
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+109)))
	lS = base.I32_extend8_s(lR)
	if lP != 0 {
		goto kI
	}
	es = er
kJ:
	lT = base.B2i32(q < lS) & base.B2i32(lS < base.I32_extend8_s(es))
	if lT != 0 {
		goto kK
	}
	lU = lQ
kL:
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+110)))
	lW = base.I32_extend8_s(lV)
	if lT != 0 {
		goto kM
	}
	et = es
kN:
	lX = base.B2i32(q < lW) & base.B2i32(lW < base.I32_extend8_s(et))
	if lX != 0 {
		goto kO
	}
	lY = lU
kP:
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+111)))
	l4 = base.I32_extend8_s(lZ)
	if lX != 0 {
		goto kQ
	}
	eu = et
kR:
	l5 = base.B2i32(q < l4) & base.B2i32(l4 < base.I32_extend8_s(eu))
	if l5 != 0 {
		goto kS
	}
	l6 = lY
kT:
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	l8 = base.I32_extend8_s(l7)
	if l5 != 0 {
		goto kU
	}
	ev = eu
kV:
	l9 = base.B2i32(q < l8) & base.B2i32(l8 < base.I32_extend8_s(ev))
	if l9 != 0 {
		goto kW
	}
	ma = l6
kX:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+113)))
	mc = base.I32_extend8_s(mb)
	if l9 != 0 {
		goto kY
	}
	ew = ev
kZ:
	md = base.B2i32(q < mc) & base.B2i32(mc < base.I32_extend8_s(ew))
	if md != 0 {
		goto k0
	}
	me = ma
k1:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+114)))
	mg = base.I32_extend8_s(mf)
	if md != 0 {
		goto k2
	}
	ex = ew
k3:
	mh = base.B2i32(q < mg) & base.B2i32(mg < base.I32_extend8_s(ex))
	if mh != 0 {
		goto k4
	}
	mi = me
k5:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+115)))
	mk = base.I32_extend8_s(mj)
	if mh != 0 {
		goto k6
	}
	ey = ex
k7:
	ml = base.B2i32(q < mk) & base.B2i32(mk < base.I32_extend8_s(ey))
	if ml != 0 {
		goto k8
	}
	mm = mi
k9:
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+116)))
	mo = base.I32_extend8_s(mn)
	if ml != 0 {
		goto la
	}
	ez = ey
lb:
	mp = base.B2i32(q < mo) & base.B2i32(mo < base.I32_extend8_s(ez))
	if mp != 0 {
		goto lc
	}
	mq = mm
ld:
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+117)))
	ms = base.I32_extend8_s(mr)
	if mp != 0 {
		goto le
	}
	eA = ez
lf:
	mt = base.B2i32(q < ms) & base.B2i32(ms < base.I32_extend8_s(eA))
	if mt != 0 {
		goto lg
	}
	mu = mq
lh:
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+118)))
	mw = base.I32_extend8_s(mv)
	if mt != 0 {
		goto li
	}
	eB = eA
lj:
	mx = base.B2i32(q < mw) & base.B2i32(mw < base.I32_extend8_s(eB))
	if mx != 0 {
		goto lk
	}
	my = mu
ll:
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+119)))
	mA = base.I32_extend8_s(mz)
	if mx != 0 {
		goto lm
	}
	eC = eB
ln:
	mB = base.B2i32(q < mA) & base.B2i32(mA < base.I32_extend8_s(eC))
	if mB != 0 {
		goto lo
	}
	mC = my
lp:
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+120)))
	mE = base.I32_extend8_s(mD)
	if mB != 0 {
		goto lq
	}
	eD = eC
lr:
	mF = base.B2i32(q < mE) & base.B2i32(mE < base.I32_extend8_s(eD))
	if mF != 0 {
		goto ls
	}
	mG = mC
lt:
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+121)))
	mI = base.I32_extend8_s(mH)
	if mF != 0 {
		goto lu
	}
	eE = eD
lv:
	mJ = base.B2i32(q < mI) & base.B2i32(mI < base.I32_extend8_s(eE))
	if mJ != 0 {
		goto lw
	}
	mK = mG
lx:
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+122)))
	mM = base.I32_extend8_s(mL)
	if mJ != 0 {
		goto ly
	}
	eF = eE
lz:
	mN = base.B2i32(q < mM) & base.B2i32(mM < base.I32_extend8_s(eF))
	if mN != 0 {
		goto lA
	}
	eG = mK
lB:
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+123)))
	mO = base.I32_extend8_s(z6)
	if mN != 0 {
		goto lC
	}
	mP = eF
lD:
	if mO < base.I32_extend8_s(mP) {
		goto lE
	}
	mQ = eG
lF:
	if q < mO {
		goto lG
	}
	eH = eG
lH:
	if 0 <= eH {
		goto lI
	}
lJ:
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	z8 = z7 + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(z8)
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	eI = z9
	goto j8
kc:
	ek = lk
	goto kd
ke:
	lo = 1
	goto kf
kg:
	el = ll
	goto kh
ki:
	ls = 2
	goto kj
kk:
	em = lp
	goto kl
km:
	lw = 3
	goto kn
ko:
	en = lt
	goto kp
kq:
	lA = 4
	goto kr
ks:
	eo = lx
	goto kt
ku:
	lE = 5
	goto kv
kw:
	ep = lB
	goto kx
ky:
	lI = 6
	goto kz
kA:
	eq = lF
	goto kB
kC:
	lM = 7
	goto kD
kE:
	er = lJ
	goto kF
kG:
	lQ = 8
	goto kH
kI:
	es = lN
	goto kJ
kK:
	lU = 9
	goto kL
kM:
	et = lR
	goto kN
kO:
	lY = 10
	goto kP
kQ:
	eu = lV
	goto kR
kS:
	l6 = 11
	goto kT
kU:
	ev = lZ
	goto kV
kW:
	ma = 12
	goto kX
kY:
	ew = l7
	goto kZ
k0:
	me = 13
	goto k1
k2:
	ex = mb
	goto k3
k4:
	mi = 14
	goto k5
k6:
	ey = mf
	goto k7
k8:
	mm = 15
	goto k9
la:
	ez = mj
	goto lb
lc:
	mq = 16
	goto ld
le:
	eA = mn
	goto lf
lg:
	mu = 17
	goto lh
li:
	eB = mr
	goto lj
lk:
	my = 18
	goto ll
lm:
	eC = mv
	goto ln
lo:
	mC = 19
	goto lp
lq:
	eD = mz
	goto lr
ls:
	mG = 20
	goto lt
lu:
	eE = mD
	goto lv
lw:
	mK = 21
	goto lx
ly:
	eF = mH
	goto lz
lA:
	eG = 22
	goto lB
lC:
	mP = mL
	goto lD
lE:
	mQ = 23
	goto lF
lG:
	eH = mQ
	goto lH
lI:
	mR = 1
	mS = q + mR
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(mS)
	*(*uint8)(unsafe.Add(a, uint32(eH+(d+100)))) = uint8(mS)
	mT = lj - mR
	if mT != 0 {
		lj = mT
		goto kb
	}
	goto lJ
bK:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 7
	z = d
	Y = am
	C = g
	Z = ay
	D = az
	V = aA
	aa = aB
	goto g
bM:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 0
	An = *(*int32)(unsafe.Add(a, uint32(f)))
	Ao = *(*int32)(unsafe.Add(a, uint32(An)+128))
	m.StepsLeft = b - 1
	m.T0[Ao].(func(*base.Module, int32, int32))(m, f, g+40)
	a = m.M
	b = m.StepsLeft
	goto bN
bO:
	Ap = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+124)) = uint8(Ap)
	mY = 24
lK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+124)))
	r = base.I32_extend8_s(Aq)
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(f)+100)))
	Ar = base.B2i32(base.I32_extend8_s(ch) <= r)
	mZ = 127
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+101)))
	m1 = base.I32_extend8_s(m0)
	if base.I32_extend8_s(ch) <= r {
		goto lL
	}
	eJ = ch
lM:
	m2 = base.B2i32(r < m1) & base.B2i32(m1 < base.I32_extend8_s(eJ))
	if m2 != 0 {
		goto lN
	}
	m3 = 0 - (Ar | base.B2i32(ch == mZ))
lO:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+102)))
	m5 = base.I32_extend8_s(m4)
	if m2 != 0 {
		goto lP
	}
	eK = eJ
lQ:
	m6 = base.B2i32(r < m5) & base.B2i32(m5 < base.I32_extend8_s(eK))
	if m6 != 0 {
		goto lR
	}
	m7 = m3
lS:
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+103)))
	m9 = base.I32_extend8_s(m8)
	if m6 != 0 {
		goto lT
	}
	eL = eK
lU:
	na = base.B2i32(r < m9) & base.B2i32(m9 < base.I32_extend8_s(eL))
	if na != 0 {
		goto lV
	}
	nb = m7
lW:
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+104)))
	nd = base.I32_extend8_s(nc)
	if na != 0 {
		goto lX
	}
	eM = eL
lY:
	ne = base.B2i32(r < nd) & base.B2i32(nd < base.I32_extend8_s(eM))
	if ne != 0 {
		goto lZ
	}
	nf = nb
l0:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(f)+105)))
	nh = base.I32_extend8_s(ng)
	if ne != 0 {
		goto l1
	}
	eN = eM
l2:
	ni = base.B2i32(r < nh) & base.B2i32(nh < base.I32_extend8_s(eN))
	if ni != 0 {
		goto l3
	}
	nj = nf
l4:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+106)))
	nl = base.I32_extend8_s(nk)
	if ni != 0 {
		goto l5
	}
	eO = eN
l6:
	nm = base.B2i32(r < nl) & base.B2i32(nl < base.I32_extend8_s(eO))
	if nm != 0 {
		goto l7
	}
	nn = nj
l8:
	no = int32(*(*uint8)(unsafe.Add(a, uint32(f)+107)))
	np = base.I32_extend8_s(no)
	if nm != 0 {
		goto l9
	}
	eP = eO
ma:
	nq = base.B2i32(r < np) & base.B2i32(np < base.I32_extend8_s(eP))
	if nq != 0 {
		goto mb
	}
	nr = nn
mc:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(f)+108)))
	nt = base.I32_extend8_s(ns)
	if nq != 0 {
		goto md
	}
	eQ = eP
me:
	nu = base.B2i32(r < nt) & base.B2i32(nt < base.I32_extend8_s(eQ))
	if nu != 0 {
		goto mf
	}
	nv = nr
mg:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+109)))
	nx = base.I32_extend8_s(nw)
	if nu != 0 {
		goto mh
	}
	eR = eQ
mi:
	ny = base.B2i32(r < nx) & base.B2i32(nx < base.I32_extend8_s(eR))
	if ny != 0 {
		goto mj
	}
	nz = nv
mk:
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+110)))
	nB = base.I32_extend8_s(nA)
	if ny != 0 {
		goto ml
	}
	eS = eR
mm:
	nC = base.B2i32(r < nB) & base.B2i32(nB < base.I32_extend8_s(eS))
	if nC != 0 {
		goto mn
	}
	nD = nz
mo:
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+111)))
	nF = base.I32_extend8_s(nE)
	if nC != 0 {
		goto mp
	}
	eT = eS
mq:
	nG = base.B2i32(r < nF) & base.B2i32(nF < base.I32_extend8_s(eT))
	if nG != 0 {
		goto mr
	}
	nH = nD
ms:
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+112)))
	nJ = base.I32_extend8_s(nI)
	if nG != 0 {
		goto mt
	}
	eU = eT
mu:
	nK = base.B2i32(r < nJ) & base.B2i32(nJ < base.I32_extend8_s(eU))
	if nK != 0 {
		goto mv
	}
	nL = nH
mw:
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+113)))
	nN = base.I32_extend8_s(nM)
	if nK != 0 {
		goto mx
	}
	eV = eU
my:
	nO = base.B2i32(r < nN) & base.B2i32(nN < base.I32_extend8_s(eV))
	if nO != 0 {
		goto mz
	}
	nP = nL
mA:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+114)))
	nR = base.I32_extend8_s(nQ)
	if nO != 0 {
		goto mB
	}
	eW = eV
mC:
	nS = base.B2i32(r < nR) & base.B2i32(nR < base.I32_extend8_s(eW))
	if nS != 0 {
		goto mD
	}
	nT = nP
mE:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+115)))
	nV = base.I32_extend8_s(nU)
	if nS != 0 {
		goto mF
	}
	eX = eW
mG:
	nW = base.B2i32(r < nV) & base.B2i32(nV < base.I32_extend8_s(eX))
	if nW != 0 {
		goto mH
	}
	nX = nT
mI:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+116)))
	nZ = base.I32_extend8_s(nY)
	if nW != 0 {
		goto mJ
	}
	eY = eX
mK:
	n0 = base.B2i32(r < nZ) & base.B2i32(nZ < base.I32_extend8_s(eY))
	if n0 != 0 {
		goto mL
	}
	n1 = nX
mM:
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+117)))
	n3 = base.I32_extend8_s(n2)
	if n0 != 0 {
		goto mN
	}
	eZ = eY
mO:
	n4 = base.B2i32(r < n3) & base.B2i32(n3 < base.I32_extend8_s(eZ))
	if n4 != 0 {
		goto mP
	}
	n5 = n1
mQ:
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+118)))
	n7 = base.I32_extend8_s(n6)
	if n4 != 0 {
		goto mR
	}
	e0 = eZ
mS:
	n8 = base.B2i32(r < n7) & base.B2i32(n7 < base.I32_extend8_s(e0))
	if n8 != 0 {
		goto mT
	}
	n9 = n5
mU:
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+119)))
	ob = base.I32_extend8_s(oa)
	if n8 != 0 {
		goto mV
	}
	e1 = e0
mW:
	oc = base.B2i32(r < ob) & base.B2i32(ob < base.I32_extend8_s(e1))
	if oc != 0 {
		goto mX
	}
	od = n9
mY:
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(f)+120)))
	of = base.I32_extend8_s(oe)
	if oc != 0 {
		goto mZ
	}
	e2 = e1
m0:
	og = base.B2i32(r < of) & base.B2i32(of < base.I32_extend8_s(e2))
	if og != 0 {
		goto m1
	}
	oh = od
m2:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+121)))
	oj = base.I32_extend8_s(oi)
	if og != 0 {
		goto m3
	}
	e3 = e2
m4:
	ok = base.B2i32(r < oj) & base.B2i32(oj < base.I32_extend8_s(e3))
	if ok != 0 {
		goto m5
	}
	ol = oh
m6:
	om = int32(*(*uint8)(unsafe.Add(a, uint32(f)+122)))
	on = base.I32_extend8_s(om)
	if ok != 0 {
		goto m7
	}
	e4 = e3
m8:
	oo = base.B2i32(r < on) & base.B2i32(on < base.I32_extend8_s(e4))
	if oo != 0 {
		goto m9
	}
	e5 = ol
na:
	As = int32(*(*uint8)(unsafe.Add(a, uint32(f)+123)))
	op = base.I32_extend8_s(As)
	if oo != 0 {
		goto nb
	}
	oq = e4
nc:
	if op < base.I32_extend8_s(oq) {
		goto nd
	}
	or = e5
ne:
	if r < op {
		goto nf
	}
	e6 = e5
ng:
	if 0 <= e6 {
		goto nh
	}
ni:
	At = int32(*(*uint8)(unsafe.Add(a, uint32(f)+124)))
	Au = At + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+124)) = uint8(Au)
	Av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+124)))
	e7 = Av
	goto bP
lL:
	eJ = mZ
	goto lM
lN:
	m3 = 1
	goto lO
lP:
	eK = m0
	goto lQ
lR:
	m7 = 2
	goto lS
lT:
	eL = m4
	goto lU
lV:
	nb = 3
	goto lW
lX:
	eM = m8
	goto lY
lZ:
	nf = 4
	goto l0
l1:
	eN = nc
	goto l2
l3:
	nj = 5
	goto l4
l5:
	eO = ng
	goto l6
l7:
	nn = 6
	goto l8
l9:
	eP = nk
	goto ma
mb:
	nr = 7
	goto mc
md:
	eQ = no
	goto me
mf:
	nv = 8
	goto mg
mh:
	eR = ns
	goto mi
mj:
	nz = 9
	goto mk
ml:
	eS = nw
	goto mm
mn:
	nD = 10
	goto mo
mp:
	eT = nA
	goto mq
mr:
	nH = 11
	goto ms
mt:
	eU = nE
	goto mu
mv:
	nL = 12
	goto mw
mx:
	eV = nI
	goto my
mz:
	nP = 13
	goto mA
mB:
	eW = nM
	goto mC
mD:
	nT = 14
	goto mE
mF:
	eX = nQ
	goto mG
mH:
	nX = 15
	goto mI
mJ:
	eY = nU
	goto mK
mL:
	n1 = 16
	goto mM
mN:
	eZ = nY
	goto mO
mP:
	n5 = 17
	goto mQ
mR:
	e0 = n2
	goto mS
mT:
	n9 = 18
	goto mU
mV:
	e1 = n6
	goto mW
mX:
	od = 19
	goto mY
mZ:
	e2 = oa
	goto m0
m1:
	oh = 20
	goto m2
m3:
	e3 = oe
	goto m4
m5:
	ol = 21
	goto m6
m7:
	e4 = oi
	goto m8
m9:
	e5 = 22
	goto na
nb:
	oq = om
	goto nc
nd:
	or = 23
	goto ne
nf:
	e6 = or
	goto ng
nh:
	os = 1
	ot = r + os
	*(*uint8)(unsafe.Add(a, uint32(f)+124)) = uint8(ot)
	*(*uint8)(unsafe.Add(a, uint32(e6+(f+100)))) = uint8(ot)
	ou = mY - os
	if ou != 0 {
		mY = ou
		goto lK
	}
	goto ni
bQ:
	Ax = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+124)) = uint8(Ax)
	ow = 24
nj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+124)))
	s = base.I32_extend8_s(Ay)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(f)+100)))
	Az = base.B2i32(base.I32_extend8_s(ci) <= s)
	ox = 127
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+101)))
	oz = base.I32_extend8_s(oy)
	if base.I32_extend8_s(ci) <= s {
		goto nk
	}
	e9 = ci
nl:
	oA = base.B2i32(s < oz) & base.B2i32(oz < base.I32_extend8_s(e9))
	if oA != 0 {
		goto nm
	}
	oB = 0 - (Az | base.B2i32(ci == ox))
nn:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+102)))
	oD = base.I32_extend8_s(oC)
	if oA != 0 {
		goto no
	}
	fa = e9
np:
	oE = base.B2i32(s < oD) & base.B2i32(oD < base.I32_extend8_s(fa))
	if oE != 0 {
		goto nq
	}
	oF = oB
nr:
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+103)))
	oH = base.I32_extend8_s(oG)
	if oE != 0 {
		goto ns
	}
	fb = fa
nt:
	oI = base.B2i32(s < oH) & base.B2i32(oH < base.I32_extend8_s(fb))
	if oI != 0 {
		goto nu
	}
	oJ = oF
nv:
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+104)))
	oL = base.I32_extend8_s(oK)
	if oI != 0 {
		goto nw
	}
	fc = fb
nx:
	oM = base.B2i32(s < oL) & base.B2i32(oL < base.I32_extend8_s(fc))
	if oM != 0 {
		goto ny
	}
	oN = oJ
nz:
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+105)))
	oP = base.I32_extend8_s(oO)
	if oM != 0 {
		goto nA
	}
	fd = fc
nB:
	oQ = base.B2i32(s < oP) & base.B2i32(oP < base.I32_extend8_s(fd))
	if oQ != 0 {
		goto nC
	}
	oR = oN
nD:
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+106)))
	oT = base.I32_extend8_s(oS)
	if oQ != 0 {
		goto nE
	}
	fe = fd
nF:
	oU = base.B2i32(s < oT) & base.B2i32(oT < base.I32_extend8_s(fe))
	if oU != 0 {
		goto nG
	}
	oV = oR
nH:
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+107)))
	oX = base.I32_extend8_s(oW)
	if oU != 0 {
		goto nI
	}
	ff = fe
nJ:
	oY = base.B2i32(s < oX) & base.B2i32(oX < base.I32_extend8_s(ff))
	if oY != 0 {
		goto nK
	}
	oZ = oV
nL:
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+108)))
	o1 = base.I32_extend8_s(o0)
	if oY != 0 {
		goto nM
	}
	fg = ff
nN:
	o2 = base.B2i32(s < o1) & base.B2i32(o1 < base.I32_extend8_s(fg))
	if o2 != 0 {
		goto nO
	}
	o3 = oZ
nP:
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+109)))
	o5 = base.I32_extend8_s(o4)
	if o2 != 0 {
		goto nQ
	}
	fh = fg
nR:
	o6 = base.B2i32(s < o5) & base.B2i32(o5 < base.I32_extend8_s(fh))
	if o6 != 0 {
		goto nS
	}
	o7 = o3
nT:
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+110)))
	o9 = base.I32_extend8_s(o8)
	if o6 != 0 {
		goto nU
	}
	fi = fh
nV:
	pa = base.B2i32(s < o9) & base.B2i32(o9 < base.I32_extend8_s(fi))
	if pa != 0 {
		goto nW
	}
	pb = o7
nX:
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+111)))
	pd = base.I32_extend8_s(pc)
	if pa != 0 {
		goto nY
	}
	fj = fi
nZ:
	pe = base.B2i32(s < pd) & base.B2i32(pd < base.I32_extend8_s(fj))
	if pe != 0 {
		goto n0
	}
	pf = pb
n1:
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+112)))
	ph = base.I32_extend8_s(pg)
	if pe != 0 {
		goto n2
	}
	fk = fj
n3:
	pi = base.B2i32(s < ph) & base.B2i32(ph < base.I32_extend8_s(fk))
	if pi != 0 {
		goto n4
	}
	pj = pf
n5:
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+113)))
	pl = base.I32_extend8_s(pk)
	if pi != 0 {
		goto n6
	}
	fl = fk
n7:
	pm = base.B2i32(s < pl) & base.B2i32(pl < base.I32_extend8_s(fl))
	if pm != 0 {
		goto n8
	}
	pn = pj
n9:
	po = int32(*(*uint8)(unsafe.Add(a, uint32(f)+114)))
	pp = base.I32_extend8_s(po)
	if pm != 0 {
		goto oa
	}
	fm = fl
ob:
	pq = base.B2i32(s < pp) & base.B2i32(pp < base.I32_extend8_s(fm))
	if pq != 0 {
		goto oc
	}
	pr = pn
od:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(f)+115)))
	pt = base.I32_extend8_s(ps)
	if pq != 0 {
		goto oe
	}
	fn = fm
of:
	pu = base.B2i32(s < pt) & base.B2i32(pt < base.I32_extend8_s(fn))
	if pu != 0 {
		goto og
	}
	pv = pr
oh:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+116)))
	px = base.I32_extend8_s(pw)
	if pu != 0 {
		goto oi
	}
	fo = fn
oj:
	py = base.B2i32(s < px) & base.B2i32(px < base.I32_extend8_s(fo))
	if py != 0 {
		goto ok
	}
	pz = pv
ol:
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+117)))
	pB = base.I32_extend8_s(pA)
	if py != 0 {
		goto om
	}
	fp = fo
on:
	pC = base.B2i32(s < pB) & base.B2i32(pB < base.I32_extend8_s(fp))
	if pC != 0 {
		goto oo
	}
	pD = pz
op:
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+118)))
	pF = base.I32_extend8_s(pE)
	if pC != 0 {
		goto oq
	}
	fq = fp
or:
	pG = base.B2i32(s < pF) & base.B2i32(pF < base.I32_extend8_s(fq))
	if pG != 0 {
		goto os
	}
	pH = pD
ot:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+119)))
	pJ = base.I32_extend8_s(pI)
	if pG != 0 {
		goto ou
	}
	fr = fq
ov:
	pK = base.B2i32(s < pJ) & base.B2i32(pJ < base.I32_extend8_s(fr))
	if pK != 0 {
		goto ow
	}
	pL = pH
ox:
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+120)))
	pN = base.I32_extend8_s(pM)
	if pK != 0 {
		goto oy
	}
	fs = fr
oz:
	pO = base.B2i32(s < pN) & base.B2i32(pN < base.I32_extend8_s(fs))
	if pO != 0 {
		goto oA
	}
	pP = pL
oB:
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+121)))
	pR = base.I32_extend8_s(pQ)
	if pO != 0 {
		goto oC
	}
	ft = fs
oD:
	pS = base.B2i32(s < pR) & base.B2i32(pR < base.I32_extend8_s(ft))
	if pS != 0 {
		goto oE
	}
	pT = pP
oF:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+122)))
	pV = base.I32_extend8_s(pU)
	if pS != 0 {
		goto oG
	}
	fu = ft
oH:
	pW = base.B2i32(s < pV) & base.B2i32(pV < base.I32_extend8_s(fu))
	if pW != 0 {
		goto oI
	}
	fv = pT
oJ:
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+123)))
	pX = base.I32_extend8_s(AA)
	if pW != 0 {
		goto oK
	}
	pY = fu
oL:
	if pX < base.I32_extend8_s(pY) {
		goto oM
	}
	pZ = fv
oN:
	if s < pX {
		goto oO
	}
	fw = fv
oP:
	if 0 <= fw {
		goto oQ
	}
oR:
	AB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+124)))
	AC = AB + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+124)) = uint8(AC)
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+140)))
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+124)))
	fx = AE
	p3 = AD & -12
	goto bR
nk:
	e9 = ox
	goto nl
nm:
	oB = 1
	goto nn
no:
	fa = oy
	goto np
nq:
	oF = 2
	goto nr
ns:
	fb = oC
	goto nt
nu:
	oJ = 3
	goto nv
nw:
	fc = oG
	goto nx
ny:
	oN = 4
	goto nz
nA:
	fd = oK
	goto nB
nC:
	oR = 5
	goto nD
nE:
	fe = oO
	goto nF
nG:
	oV = 6
	goto nH
nI:
	ff = oS
	goto nJ
nK:
	oZ = 7
	goto nL
nM:
	fg = oW
	goto nN
nO:
	o3 = 8
	goto nP
nQ:
	fh = o0
	goto nR
nS:
	o7 = 9
	goto nT
nU:
	fi = o4
	goto nV
nW:
	pb = 10
	goto nX
nY:
	fj = o8
	goto nZ
n0:
	pf = 11
	goto n1
n2:
	fk = pc
	goto n3
n4:
	pj = 12
	goto n5
n6:
	fl = pg
	goto n7
n8:
	pn = 13
	goto n9
oa:
	fm = pk
	goto ob
oc:
	pr = 14
	goto od
oe:
	fn = po
	goto of
og:
	pv = 15
	goto oh
oi:
	fo = ps
	goto oj
ok:
	pz = 16
	goto ol
om:
	fp = pw
	goto on
oo:
	pD = 17
	goto op
oq:
	fq = pA
	goto or
os:
	pH = 18
	goto ot
ou:
	fr = pE
	goto ov
ow:
	pL = 19
	goto ox
oy:
	fs = pI
	goto oz
oA:
	pP = 20
	goto oB
oC:
	ft = pM
	goto oD
oE:
	pT = 21
	goto oF
oG:
	fu = pQ
	goto oH
oI:
	fv = 22
	goto oJ
oK:
	pY = pU
	goto oL
oM:
	pZ = 23
	goto oN
oO:
	fw = pZ
	goto oP
oQ:
	p0 = 1
	p1 = s + p0
	*(*uint8)(unsafe.Add(a, uint32(f)+124)) = uint8(p1)
	*(*uint8)(unsafe.Add(a, uint32(fw+(f+100)))) = uint8(p1)
	p2 = ow - p0
	if p2 != 0 {
		ow = p2
		goto nj
	}
	goto oR
bS:
	p5 = -10
	goto bT
bU:
	AL = *(*int32)(unsafe.Add(a, uint32(J)))
	p6 = *(*int32)(unsafe.Add(a, uint32(AL)+80))
	AM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if AM != 1 {
		m.StepsLeft = b - 1
		m.T0[p6].(func(*base.Module, int32, float64, int32, int32, int32, int32, int32))(m, J, aD, 7, 15, g+108, g+12, g+36)
		a = m.M
		b = m.StepsLeft
		goto ac
	}
	m.StepsLeft = b - 1
	m.T0[p6].(func(*base.Module, int32, float64, int32, int32, int32, int32, int32))(m, J, aD, 5, 13, g+108, g+12, g+36)
	a = m.M
	b = m.StepsLeft
	goto ac
bV:
	AQ = *(*int32)(unsafe.Add(a, uint32(g)+108))
	tQ = 0
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = tQ
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 25908952
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = tQ
	aE = base.F64_add(aD, base.F64_convert_i32_s(AQ))
	tB = base.F64_add(aE, float64(9.4608e+11))
	if base.F64_lt(aE, tB) == 0 {
		goto aH
	}
	tC = aE
oS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p8 = 0
	AR = *(*int32)(unsafe.Add(a, uint32(J)))
	AS = *(*int32)(unsafe.Add(a, uint32(AR)+56))
	m.StepsLeft = b - 1
	AT = m.T0[AS].(func(*base.Module, int32, float64, int32, int32) int32)(m, J, tC, p8, g+40)
	a = m.M
	b = m.StepsLeft
	if AT == p8 {
		goto aH
	}
	AU = *(*int32)(unsafe.Add(a, uint32(g)+60))
	p9 = *(*int32)(unsafe.Add(a, uint32(AU)+72))
	if p9 != 0 {
		cj = p9
		goto aI
	}
	tD = *(*float64)(unsafe.Add(a, uint32(g)+48))
	if base.F64_lt(tD, tB) != 0 {
		tC = tD
		goto oS
	}
aH:
	tE = base.F64_add(aE, float64(-9.4608e+11))
	if base.F64_gt(aE, tE) == 0 {
		goto aJ
	}
	tF = aE
oT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AV = *(*int32)(unsafe.Add(a, uint32(J)))
	AW = *(*int32)(unsafe.Add(a, uint32(AV)+60))
	m.StepsLeft = b - 1
	AX = m.T0[AW].(func(*base.Module, int32, float64, int32, int32) int32)(m, J, tF, 1, g+40)
	a = m.M
	b = m.StepsLeft
	if AX == 0 {
		goto aJ
	}
	AY = *(*int32)(unsafe.Add(a, uint32(g)+56))
	qa = *(*int32)(unsafe.Add(a, uint32(AY)+72))
	if qa != 0 {
		cj = qa
		goto aI
	}
	BV = *(*float64)(unsafe.Add(a, uint32(g)+48))
	tG = base.F64_add(BV, float64(-1))
	if base.F64_gt(tG, tE) != 0 {
		tF = tG
		goto oT
	}
aJ:
	AZ = *(*int32)(unsafe.Add(a, uint32(J)))
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)+52))
	m.StepsLeft = b - 1
	A1 = m.T0[A0].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	cj = A1
aI:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 25908952
	fy = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if fy != 0 {
		goto oU
	}
oV:
	fz = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if fz == 0 {
		ck = cj
		goto ae
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(fz)))
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+4))
	m.StepsLeft = b - 1
	m.T0[A5].(func(*base.Module, int32))(m, fz)
	a = m.M
	b = m.StepsLeft
	ck = cj
	goto ae
oU:
	A2 = *(*int32)(unsafe.Add(a, uint32(fy)))
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)+4))
	m.StepsLeft = b - 1
	m.T0[A3].(func(*base.Module, int32))(m, fy)
	a = m.M
	b = m.StepsLeft
	goto oV
bW:
	qb = ck
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 0
	Bb = *(*int32)(unsafe.Add(a, uint32(d)))
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)+128))
	m.StepsLeft = b - 1
	m.T0[Bc].(func(*base.Module, int32, int32))(m, d, g+40)
	a = m.M
	b = m.StepsLeft
	goto bZ
b0:
	Bd = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(Bd)
	qd = 24
oW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	t = base.I32_extend8_s(Be)
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+100)))
	Bf = base.B2i32(base.I32_extend8_s(cl) <= t)
	qe = 127
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+101)))
	qg = base.I32_extend8_s(qf)
	if base.I32_extend8_s(cl) <= t {
		goto oX
	}
	fB = cl
oY:
	qh = base.B2i32(t < qg) & base.B2i32(qg < base.I32_extend8_s(fB))
	if qh != 0 {
		goto oZ
	}
	qi = 0 - (Bf | base.B2i32(cl == qe))
o0:
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+102)))
	qk = base.I32_extend8_s(qj)
	if qh != 0 {
		goto o1
	}
	fC = fB
o2:
	ql = base.B2i32(t < qk) & base.B2i32(qk < base.I32_extend8_s(fC))
	if ql != 0 {
		goto o3
	}
	qm = qi
o4:
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+103)))
	qo = base.I32_extend8_s(qn)
	if ql != 0 {
		goto o5
	}
	fD = fC
o6:
	qp = base.B2i32(t < qo) & base.B2i32(qo < base.I32_extend8_s(fD))
	if qp != 0 {
		goto o7
	}
	qq = qm
o8:
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+104)))
	qs = base.I32_extend8_s(qr)
	if qp != 0 {
		goto o9
	}
	fE = fD
pa:
	qt = base.B2i32(t < qs) & base.B2i32(qs < base.I32_extend8_s(fE))
	if qt != 0 {
		goto pb
	}
	qu = qq
pc:
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+105)))
	qw = base.I32_extend8_s(qv)
	if qt != 0 {
		goto pd
	}
	fF = fE
pe:
	qx = base.B2i32(t < qw) & base.B2i32(qw < base.I32_extend8_s(fF))
	if qx != 0 {
		goto pf
	}
	qy = qu
pg:
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+106)))
	qA = base.I32_extend8_s(qz)
	if qx != 0 {
		goto ph
	}
	fG = fF
pi:
	qB = base.B2i32(t < qA) & base.B2i32(qA < base.I32_extend8_s(fG))
	if qB != 0 {
		goto pj
	}
	qC = qy
pk:
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+107)))
	qE = base.I32_extend8_s(qD)
	if qB != 0 {
		goto pl
	}
	fH = fG
pm:
	qF = base.B2i32(t < qE) & base.B2i32(qE < base.I32_extend8_s(fH))
	if qF != 0 {
		goto pn
	}
	qG = qC
po:
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+108)))
	qI = base.I32_extend8_s(qH)
	if qF != 0 {
		goto pp
	}
	fI = fH
pq:
	qJ = base.B2i32(t < qI) & base.B2i32(qI < base.I32_extend8_s(fI))
	if qJ != 0 {
		goto pr
	}
	qK = qG
ps:
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+109)))
	qM = base.I32_extend8_s(qL)
	if qJ != 0 {
		goto pt
	}
	fJ = fI
pu:
	qN = base.B2i32(t < qM) & base.B2i32(qM < base.I32_extend8_s(fJ))
	if qN != 0 {
		goto pv
	}
	qO = qK
pw:
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+110)))
	qQ = base.I32_extend8_s(qP)
	if qN != 0 {
		goto px
	}
	fK = fJ
py:
	qR = base.B2i32(t < qQ) & base.B2i32(qQ < base.I32_extend8_s(fK))
	if qR != 0 {
		goto pz
	}
	qS = qO
pA:
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+111)))
	qU = base.I32_extend8_s(qT)
	if qR != 0 {
		goto pB
	}
	fL = fK
pC:
	qV = base.B2i32(t < qU) & base.B2i32(qU < base.I32_extend8_s(fL))
	if qV != 0 {
		goto pD
	}
	qW = qS
pE:
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	qY = base.I32_extend8_s(qX)
	if qV != 0 {
		goto pF
	}
	fM = fL
pG:
	qZ = base.B2i32(t < qY) & base.B2i32(qY < base.I32_extend8_s(fM))
	if qZ != 0 {
		goto pH
	}
	q0 = qW
pI:
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+113)))
	q2 = base.I32_extend8_s(q1)
	if qZ != 0 {
		goto pJ
	}
	fN = fM
pK:
	q3 = base.B2i32(t < q2) & base.B2i32(q2 < base.I32_extend8_s(fN))
	if q3 != 0 {
		goto pL
	}
	q4 = q0
pM:
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+114)))
	q6 = base.I32_extend8_s(q5)
	if q3 != 0 {
		goto pN
	}
	fO = fN
pO:
	q7 = base.B2i32(t < q6) & base.B2i32(q6 < base.I32_extend8_s(fO))
	if q7 != 0 {
		goto pP
	}
	q8 = q4
pQ:
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+115)))
	ra = base.I32_extend8_s(q9)
	if q7 != 0 {
		goto pR
	}
	fP = fO
pS:
	rb = base.B2i32(t < ra) & base.B2i32(ra < base.I32_extend8_s(fP))
	if rb != 0 {
		goto pT
	}
	rc = q8
pU:
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+116)))
	re = base.I32_extend8_s(rd)
	if rb != 0 {
		goto pV
	}
	fQ = fP
pW:
	rf = base.B2i32(t < re) & base.B2i32(re < base.I32_extend8_s(fQ))
	if rf != 0 {
		goto pX
	}
	rg = rc
pY:
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+117)))
	ri = base.I32_extend8_s(rh)
	if rf != 0 {
		goto pZ
	}
	fR = fQ
p0:
	rj = base.B2i32(t < ri) & base.B2i32(ri < base.I32_extend8_s(fR))
	if rj != 0 {
		goto p1
	}
	rk = rg
p2:
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+118)))
	rm = base.I32_extend8_s(rl)
	if rj != 0 {
		goto p3
	}
	fS = fR
p4:
	rn = base.B2i32(t < rm) & base.B2i32(rm < base.I32_extend8_s(fS))
	if rn != 0 {
		goto p5
	}
	ro = rk
p6:
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+119)))
	rq = base.I32_extend8_s(rp)
	if rn != 0 {
		goto p7
	}
	fT = fS
p8:
	rr = base.B2i32(t < rq) & base.B2i32(rq < base.I32_extend8_s(fT))
	if rr != 0 {
		goto p9
	}
	rs = ro
qa:
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+120)))
	ru = base.I32_extend8_s(rt)
	if rr != 0 {
		goto qb
	}
	fU = fT
qc:
	rv = base.B2i32(t < ru) & base.B2i32(ru < base.I32_extend8_s(fU))
	if rv != 0 {
		goto qd
	}
	rw = rs
qe:
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+121)))
	ry = base.I32_extend8_s(rx)
	if rv != 0 {
		goto qf
	}
	fV = fU
qg:
	rz = base.B2i32(t < ry) & base.B2i32(ry < base.I32_extend8_s(fV))
	if rz != 0 {
		goto qh
	}
	rA = rw
qi:
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+122)))
	rC = base.I32_extend8_s(rB)
	if rz != 0 {
		goto qj
	}
	fW = fV
qk:
	rD = base.B2i32(t < rC) & base.B2i32(rC < base.I32_extend8_s(fW))
	if rD != 0 {
		goto ql
	}
	fX = rA
qm:
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+123)))
	rE = base.I32_extend8_s(Bg)
	if rD != 0 {
		goto qn
	}
	rF = fW
qo:
	if rE < base.I32_extend8_s(rF) {
		goto qp
	}
	rG = fX
qq:
	if t < rE {
		goto qr
	}
	fY = fX
qs:
	if 0 <= fY {
		goto qt
	}
qu:
	Bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	Bi = Bh + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(Bi)
	Bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	fZ = Bj
	goto b1
oX:
	fB = qe
	goto oY
oZ:
	qi = 1
	goto o0
o1:
	fC = qf
	goto o2
o3:
	qm = 2
	goto o4
o5:
	fD = qj
	goto o6
o7:
	qq = 3
	goto o8
o9:
	fE = qn
	goto pa
pb:
	qu = 4
	goto pc
pd:
	fF = qr
	goto pe
pf:
	qy = 5
	goto pg
ph:
	fG = qv
	goto pi
pj:
	qC = 6
	goto pk
pl:
	fH = qz
	goto pm
pn:
	qG = 7
	goto po
pp:
	fI = qD
	goto pq
pr:
	qK = 8
	goto ps
pt:
	fJ = qH
	goto pu
pv:
	qO = 9
	goto pw
px:
	fK = qL
	goto py
pz:
	qS = 10
	goto pA
pB:
	fL = qP
	goto pC
pD:
	qW = 11
	goto pE
pF:
	fM = qT
	goto pG
pH:
	q0 = 12
	goto pI
pJ:
	fN = qX
	goto pK
pL:
	q4 = 13
	goto pM
pN:
	fO = q1
	goto pO
pP:
	q8 = 14
	goto pQ
pR:
	fP = q5
	goto pS
pT:
	rc = 15
	goto pU
pV:
	fQ = q9
	goto pW
pX:
	rg = 16
	goto pY
pZ:
	fR = rd
	goto p0
p1:
	rk = 17
	goto p2
p3:
	fS = rh
	goto p4
p5:
	ro = 18
	goto p6
p7:
	fT = rl
	goto p8
p9:
	rs = 19
	goto qa
qb:
	fU = rp
	goto qc
qd:
	rw = 20
	goto qe
qf:
	fV = rt
	goto qg
qh:
	rA = 21
	goto qi
qj:
	fW = rx
	goto qk
ql:
	fX = 22
	goto qm
qn:
	rF = rB
	goto qo
qp:
	rG = 23
	goto qq
qr:
	fY = rG
	goto qs
qt:
	rH = 1
	rI = t + rH
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(rI)
	*(*uint8)(unsafe.Add(a, uint32(fY+(d+100)))) = uint8(rI)
	rJ = qd - rH
	if rJ != 0 {
		qd = rJ
		goto oW
	}
	goto qu
b2:
	Bl = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(Bl)
	rL = 24
qv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	u = base.I32_extend8_s(Bm)
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+100)))
	Bn = base.B2i32(base.I32_extend8_s(cm) <= u)
	rM = 127
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+101)))
	rO = base.I32_extend8_s(rN)
	if base.I32_extend8_s(cm) <= u {
		goto qw
	}
	f1 = cm
qx:
	rP = base.B2i32(u < rO) & base.B2i32(rO < base.I32_extend8_s(f1))
	if rP != 0 {
		goto qy
	}
	rQ = 0 - (Bn | base.B2i32(cm == rM))
qz:
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+102)))
	rS = base.I32_extend8_s(rR)
	if rP != 0 {
		goto qA
	}
	f2 = f1
qB:
	rT = base.B2i32(u < rS) & base.B2i32(rS < base.I32_extend8_s(f2))
	if rT != 0 {
		goto qC
	}
	rU = rQ
qD:
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+103)))
	rW = base.I32_extend8_s(rV)
	if rT != 0 {
		goto qE
	}
	f3 = f2
qF:
	rX = base.B2i32(u < rW) & base.B2i32(rW < base.I32_extend8_s(f3))
	if rX != 0 {
		goto qG
	}
	rY = rU
qH:
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+104)))
	r0 = base.I32_extend8_s(rZ)
	if rX != 0 {
		goto qI
	}
	f4 = f3
qJ:
	r1 = base.B2i32(u < r0) & base.B2i32(r0 < base.I32_extend8_s(f4))
	if r1 != 0 {
		goto qK
	}
	r2 = rY
qL:
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+105)))
	r4 = base.I32_extend8_s(r3)
	if r1 != 0 {
		goto qM
	}
	f5 = f4
qN:
	r5 = base.B2i32(u < r4) & base.B2i32(r4 < base.I32_extend8_s(f5))
	if r5 != 0 {
		goto qO
	}
	r6 = r2
qP:
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+106)))
	r8 = base.I32_extend8_s(r7)
	if r5 != 0 {
		goto qQ
	}
	f6 = f5
qR:
	r9 = base.B2i32(u < r8) & base.B2i32(r8 < base.I32_extend8_s(f6))
	if r9 != 0 {
		goto qS
	}
	sa = r6
qT:
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+107)))
	sc = base.I32_extend8_s(sb)
	if r9 != 0 {
		goto qU
	}
	f7 = f6
qV:
	sd = base.B2i32(u < sc) & base.B2i32(sc < base.I32_extend8_s(f7))
	if sd != 0 {
		goto qW
	}
	se = sa
qX:
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+108)))
	sg = base.I32_extend8_s(sf)
	if sd != 0 {
		goto qY
	}
	f8 = f7
qZ:
	sh = base.B2i32(u < sg) & base.B2i32(sg < base.I32_extend8_s(f8))
	if sh != 0 {
		goto q0
	}
	si = se
q1:
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+109)))
	sk = base.I32_extend8_s(sj)
	if sh != 0 {
		goto q2
	}
	f9 = f8
q3:
	sl = base.B2i32(u < sk) & base.B2i32(sk < base.I32_extend8_s(f9))
	if sl != 0 {
		goto q4
	}
	sm = si
q5:
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+110)))
	so = base.I32_extend8_s(sn)
	if sl != 0 {
		goto q6
	}
	ga = f9
q7:
	sp = base.B2i32(u < so) & base.B2i32(so < base.I32_extend8_s(ga))
	if sp != 0 {
		goto q8
	}
	sq = sm
q9:
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+111)))
	ss = base.I32_extend8_s(sr)
	if sp != 0 {
		goto ra
	}
	gb = ga
rb:
	st = base.B2i32(u < ss) & base.B2i32(ss < base.I32_extend8_s(gb))
	if st != 0 {
		goto rc
	}
	su = sq
rd:
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	sw = base.I32_extend8_s(sv)
	if st != 0 {
		goto re
	}
	gc = gb
rf:
	sx = base.B2i32(u < sw) & base.B2i32(sw < base.I32_extend8_s(gc))
	if sx != 0 {
		goto rg
	}
	sy = su
rh:
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+113)))
	sA = base.I32_extend8_s(sz)
	if sx != 0 {
		goto ri
	}
	gd = gc
rj:
	sB = base.B2i32(u < sA) & base.B2i32(sA < base.I32_extend8_s(gd))
	if sB != 0 {
		goto rk
	}
	sC = sy
rl:
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+114)))
	sE = base.I32_extend8_s(sD)
	if sB != 0 {
		goto rm
	}
	ge = gd
rn:
	sF = base.B2i32(u < sE) & base.B2i32(sE < base.I32_extend8_s(ge))
	if sF != 0 {
		goto ro
	}
	sG = sC
rp:
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+115)))
	sI = base.I32_extend8_s(sH)
	if sF != 0 {
		goto rq
	}
	gf = ge
rr:
	sJ = base.B2i32(u < sI) & base.B2i32(sI < base.I32_extend8_s(gf))
	if sJ != 0 {
		goto rs
	}
	sK = sG
rt:
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+116)))
	sM = base.I32_extend8_s(sL)
	if sJ != 0 {
		goto ru
	}
	gg = gf
rv:
	sN = base.B2i32(u < sM) & base.B2i32(sM < base.I32_extend8_s(gg))
	if sN != 0 {
		goto rw
	}
	sO = sK
rx:
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+117)))
	sQ = base.I32_extend8_s(sP)
	if sN != 0 {
		goto ry
	}
	gh = gg
rz:
	sR = base.B2i32(u < sQ) & base.B2i32(sQ < base.I32_extend8_s(gh))
	if sR != 0 {
		goto rA
	}
	sS = sO
rB:
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+118)))
	sU = base.I32_extend8_s(sT)
	if sR != 0 {
		goto rC
	}
	gi = gh
rD:
	sV = base.B2i32(u < sU) & base.B2i32(sU < base.I32_extend8_s(gi))
	if sV != 0 {
		goto rE
	}
	sW = sS
rF:
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+119)))
	sY = base.I32_extend8_s(sX)
	if sV != 0 {
		goto rG
	}
	gj = gi
rH:
	sZ = base.B2i32(u < sY) & base.B2i32(sY < base.I32_extend8_s(gj))
	if sZ != 0 {
		goto rI
	}
	s0 = sW
rJ:
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+120)))
	s2 = base.I32_extend8_s(s1)
	if sZ != 0 {
		goto rK
	}
	gk = gj
rL:
	s3 = base.B2i32(u < s2) & base.B2i32(s2 < base.I32_extend8_s(gk))
	if s3 != 0 {
		goto rM
	}
	s4 = s0
rN:
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+121)))
	s6 = base.I32_extend8_s(s5)
	if s3 != 0 {
		goto rO
	}
	gl = gk
rP:
	s7 = base.B2i32(u < s6) & base.B2i32(s6 < base.I32_extend8_s(gl))
	if s7 != 0 {
		goto rQ
	}
	s8 = s4
rR:
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+122)))
	ta = base.I32_extend8_s(s9)
	if s7 != 0 {
		goto rS
	}
	gm = gl
rT:
	tb = base.B2i32(u < ta) & base.B2i32(ta < base.I32_extend8_s(gm))
	if tb != 0 {
		goto rU
	}
	gn = s8
rV:
	Bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+123)))
	tc = base.I32_extend8_s(Bo)
	if tb != 0 {
		goto rW
	}
	td = gm
rX:
	if tc < base.I32_extend8_s(td) {
		goto rY
	}
	te = gn
rZ:
	if u < tc {
		goto r0
	}
	gp = gn
r1:
	if 0 <= gp {
		goto r2
	}
r3:
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	Bq = Bp + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(Bq)
	Br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	gq = Bs
	ti = Br & -12
	goto b3
qw:
	f1 = rM
	goto qx
qy:
	rQ = 1
	goto qz
qA:
	f2 = rN
	goto qB
qC:
	rU = 2
	goto qD
qE:
	f3 = rR
	goto qF
qG:
	rY = 3
	goto qH
qI:
	f4 = rV
	goto qJ
qK:
	r2 = 4
	goto qL
qM:
	f5 = rZ
	goto qN
qO:
	r6 = 5
	goto qP
qQ:
	f6 = r3
	goto qR
qS:
	sa = 6
	goto qT
qU:
	f7 = r7
	goto qV
qW:
	se = 7
	goto qX
qY:
	f8 = sb
	goto qZ
q0:
	si = 8
	goto q1
q2:
	f9 = sf
	goto q3
q4:
	sm = 9
	goto q5
q6:
	ga = sj
	goto q7
q8:
	sq = 10
	goto q9
ra:
	gb = sn
	goto rb
rc:
	su = 11
	goto rd
re:
	gc = sr
	goto rf
rg:
	sy = 12
	goto rh
ri:
	gd = sv
	goto rj
rk:
	sC = 13
	goto rl
rm:
	ge = sz
	goto rn
ro:
	sG = 14
	goto rp
rq:
	gf = sD
	goto rr
rs:
	sK = 15
	goto rt
ru:
	gg = sH
	goto rv
rw:
	sO = 16
	goto rx
ry:
	gh = sL
	goto rz
rA:
	sS = 17
	goto rB
rC:
	gi = sP
	goto rD
rE:
	sW = 18
	goto rF
rG:
	gj = sT
	goto rH
rI:
	s0 = 19
	goto rJ
rK:
	gk = sX
	goto rL
rM:
	s4 = 20
	goto rN
rO:
	gl = s1
	goto rP
rQ:
	s8 = 21
	goto rR
rS:
	gm = s5
	goto rT
rU:
	gn = 22
	goto rV
rW:
	td = s9
	goto rX
rY:
	te = 23
	goto rZ
r0:
	gp = te
	goto r1
r2:
	tf = 1
	tg = u + tf
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(tg)
	*(*uint8)(unsafe.Add(a, uint32(gp+(d+100)))) = uint8(tg)
	th = rL - tf
	if th != 0 {
		rL = th
		goto qv
	}
	goto r3
a6:
	gr = *(*int32)(unsafe.Add(a, uint32(z)+136))
	if gr != 0 {
		goto r4
	}
r5:
	*(*int32)(unsafe.Add(a, uint32(z)+136)) = tk
	BB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+140)))
	BC = BB & 253
	*(*uint8)(unsafe.Add(a, uint32(z)+140)) = uint8(BC)
	goto a7
r4:
	Bz = *(*int32)(unsafe.Add(a, uint32(gr)))
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)+4))
	m.StepsLeft = b - 1
	m.T0[BA].(func(*base.Module, int32))(m, gr)
	a = m.M
	b = m.StepsLeft
	goto r5
a8:
	BF = *(*int32)(unsafe.Add(a, uint32(D)))
	BG = *(*int32)(unsafe.Add(a, uint32(BF)+124))
	m.StepsLeft = b - 1
	m.T0[BG].(func(*base.Module, int32, int32))(m, D, C+36)
	a = m.M
	b = m.StepsLeft
	BH = *(*int32)(unsafe.Add(a, uint32(C)+36))
	if 0 < BH {
		goto f
	}
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(D)+140)))
	if tl&20 == 4 {
		goto r6
	}
	tm = -12
r7:
	BI = tm&tl | 1
	*(*uint8)(unsafe.Add(a, uint32(D)+140)) = uint8(BI)
	goto a9
r6:
	tm = -10
	goto r7
bc:
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = 1
	goto f
ba:
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(z)+140)))
	if tn&16 != 0 {
		gs = tn
		gD = tH
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = 1
	goto f
bb:
	to = int32(*(*uint8)(unsafe.Add(a, uint32(z)+140)))
	if to&16 != 0 {
		gs = to
		gD = tI
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = 1
	goto f
a0:
	BM = *(*int32)(unsafe.Add(a, uint32(V)))
	BN = *(*int32)(unsafe.Add(a, uint32(BM)+4))
	m.StepsLeft = b - 1
	m.T0[BN].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
	goto a1
}
func Fn10484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bF, k0, d6, d7, d8, d9, ea, eb, ec, ed, ee int64
	var k1, c, ef, eg, k2, n, x, D, eh, ei, ej, ek, el, ak, em, bG int32
	var k3, en, aW, eo, aX, ep, k4, eq, k5, er, k6, es, k7, k8, k9, la int32
	var et, lb, eu, lc, ev, ld, le, lf, bH, ew, bI, ex, r, al, bJ, k int32
	var ey, bK, ez, bL, lg, bM, eA, o, eB, eC, eD, bN, E, lh, li, lj int32
	var eE, am, bO, lk, y, aY, eF, ll, lm, ln, eG, aZ, eH, bP, eI, eJ int32
	var lo, eK, eL, eM, lp, lq, eN, bQ, eO, eP, eQ, lr, ls, V, lt, lu int32
	var eR, eS, bR, a0, eT, lv, eU, lw, eV, lx, eW, ly, eX, eY, eZ, e0 int32
	var e1, lz, e2, e3, e4, lA, lB, e5, lC, a1, e6, a2, e7, lD, e8, lE int32
	var a3, bS, e9, lF, lG, lH, fa, lI, lJ, lK, lL, lM, lN, lO, e, a4 int32
	var p, lP, lQ, lR, lS, fb, lT, bT, bU, bV, lU, lV, fc, lW, bW, bX int32
	var an, fd, lX, F, fe, ff, fg, fh, W, lY, bY, bZ, lZ, ao, fi, ap int32
	var ma, b0, b1, mb, fj, fk, fl, fm, b2, b3, fn, fo, fp, fq, fr, aq int32
	var b4, b5, mc, fs, ft, z, fu, fv, b6, md, ar, X, fw, fx, as, me int32
	var mf, fy, a5, fz, fA, Y, fB, fC, at, mg, fD, a6, fE, fF, a7, mh int32
	var G, mi, b7, b8, mj, b9, fG, s, fH, fI, fJ, H, g, mk, fK, ml int32
	var mm, mn, a8, mo, mp, fL, fM, A, fN, fO, ca, mq, au, Z, fP, fQ int32
	var av, mr, ms, fR, a9, fS, fT, aa, fU, fV, aw, mt, fW, ba, fX, fY int32
	var I, mu, cb, cc, mv, cd, fZ, t, f0, f1, f2, J, h, mw, f3, mx int32
	var my, mz, bb, mA, mB, mC, f4, f5, f6, f7, mD, K, ce, mE, cf, cg int32
	var ax, f8, mF, L, f9, ga, gb, gc, ab, mG, ch, ci, mH, ay, gd, az int32
	var mI, cj, ck, mJ, ge, gf, gg, gh, cl, cm, gi, gj, gk, gl, gm, aA int32
	var cn, co, mK, gn, gp, B, gq, gr, cp, mL, aB, ac, gs, gt, aC, mM int32
	var mN, gu, bc, gv, gw, ad, gx, gy, aD, mO, gz, bd, gA, gB, be, mP int32
	var N, mQ, cq, cr, mR, cs, gC, u, gD, gE, gF, O, i, mS, gG, mT int32
	var mU, mV, bf, mW, mX, gH, gI, C, gJ, gK, ct, mY, aE, ae, gL, gM int32
	var aF, mZ, m0, gN, bg, gO, gP, af, gQ, gR, aG, m1, gS, bh, gT, gU int32
	var P, m2, cu, cv, m3, cw, gV, v, gW, gX, gY, Q, j, m4, gZ, m5 int32
	var m6, m7, bi, m8, m9, na, g0, g1, g2, g3, nb, ag, nc, g4, g5, nd int32
	var ne, g6, g7, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr int32
	var ns, nt, nu, g8, aH, nv, bj, g9, ha, bk, hb, nw, nx, ny, aI, nz int32
	var hc, nA, nB, nC, nD, cx, bl, nE, nF, nG, hd, nH, he, nI, nJ, cy int32
	var hf, hg, nK, nL, nM, cz, hh, bm, hi, nN, nO, nP, aJ, nQ, hj, nR int32
	var nS, nT, nU, cA, bn, nV, nW, nX, hk, nY, hl, nZ, n0, cB, hm, hn int32
	var ho, hp, n1, n2, n3, cC, cD, cE, n4, hq, n5, n6, cF, cG, n7, n8 int32
	var n9, oa, ob, oc, hr, hs, od, ht, hu, oe, hv, cH, of, hw, cI, hx int32
	var ah, hy, q, hz, hA, hB, cJ, R, og, oh, oi, hC, aK, cK, oj, bo int32
	var bp, hD, ok, hE, hF, hG, w, hH, hI, hJ, hK, hL, hM, hN, hO, hP int32
	var cL, hQ, hR, hS, hT, cM, hU, hV, hW, hX, hY, cN, hZ, h0, h1, h2 int32
	var h3, h4, cO, ol, cP, om, on, oo, op, oq, h5, or, h6, os, ot, h7 int32
	var cQ, h8, h9, ou, ov, ow, ia, ox, ib, oy, oz, ic, cR, id, oA, oB int32
	var oC, ie, oD, ig, oE, oF, ih, cS, ii, oG, oH, oI, ij, oJ, ik, oK int32
	var oL, il, cT, cU, oM, oN, oO, oP, oQ, oR, oS, im, oT, in, oU, oV int32
	var io, cV, ip, iq, oW, oX, oY, ir, oZ, is, o0, o1, it, cW, iu, o2 int32
	var o3, o4, iv, o5, iw, o6, o7, ix, cX, iy, o8, o9, pa, pb, pc, pd int32
	var iz, pe, iA, pf, pg, iB, iC, ph, pi, pj, iD, pk, iE, pl, pm, iF int32
	var iG, pn, po, pp, iH, pq, iI, pr, ps, iJ, iK, pt, pu, pv, pw, iL int32
	var iM, px, iN, py, pz, pA, pB, iO, pC, iP, pD, pE, cY, iQ, iR, pF int32
	var pG, pH, iS, pI, iT, pJ, pK, cZ, iU, pL, pM, pN, iV, pO, iW, pP int32
	var pQ, c0, iX, iY, pR, pS, pT, pU, pV, pW, pX, iZ, pY, pZ, p0, p1 int32
	var i0, p2, i1, p3, p4, c1, i2, i3, p5, p6, p7, i4, p8, i5, p9, qa int32
	var c2, i6, qb, qc, qd, i7, qe, i8, qf, qg, c3, i9, ja, qh, qi, qj int32
	var qk, ql, qm, qn, c4, qo, jb, jc, qp, qq, qr, jd, c5, qs, qt, qu int32
	var qv, qw, qx, c6, qy, je, jf, jg, qz, qA, qB, jh, c7, qC, qD, qE int32
	var qF, qG, qH, c8, qI, ji, qJ, qK, qL, jj, c9, qM, qN, qO, qP, qQ int32
	var qR, jk, qS, jl, da, qT, qU, qV, qW, jm, db, qX, qY, qZ, q0, q1 int32
	var q2, dc, q3, jn, q4, q5, q6, jo, dd, q7, q8, q9, ra, rb, rc, jp int32
	var rd, jq, de, re, rf, rg, rh, jr, df, ri, rj, rk, rl, rm, rn, js int32
	var ro, jt, dg, rp, rq, rr, rs, ju, dh, rt, ru, rv, rw, rx, ry, di int32
	var dj, S, rz, f, jv, rA, dk, T, jw, jx, jy, jz, ai, dl, rB, dm int32
	var dn, rC, jA, jB, jC, do, dp, jD, jE, jF, jG, jH, aL, jI, rD, rE int32
	var rF, bq, jJ, rG, rH, jK, jL, jM, rI, br, aM, rJ, rK, rL, aN, jN int32
	var rM, dq, U, jO, jP, jQ, jR, aj, dr, rN, ds, dt, rO, jS, jT, jU int32
	var du, dv, jV, jW, jX, jY, jZ, aO, j0, rP, rQ, rR, bs, j1, rS, rT int32
	var j2, j3, j4, rU, dw, rV, j5, rW, rX, rY, j6, rZ, j7, r0, j8, r1 int32
	var r2, j9, r3, ka, r4, kb, r5, r6, kc, r7, kd, r8, ke, kf, kg, kh int32
	var r9, sa, sb, ki, dx, sc, sd, kj, dy, kk, aP, dz, bt, se, dA, bu int32
	var kl, dB, sf, sg, sh, km, dC, si, sj, kn, dD, ko, aQ, dE, bv, sk int32
	var dF, bw, kp, dG, sl, sm, sn, dH, so, sp, kq, dI, kr, aR, dJ, bx int32
	var sq, dK, by, ks, dL, sr, kt, ss, st, su, ku, dM, kv, sv, kw, dN int32
	var dO, kx, aS, dP, bz, sw, dQ, bA, ky, dR, sx, sy, sz, kz, dS, kA int32
	var sA, kB, dT, dU, kC, aT, dV, bB, sB, dW, bC, kD, dX, sC, sD, sE int32
	var kE, dY, kF, sF, kG, dZ, d0, kH, aU, d1, bD, sG, d2, bE, kI, d3 int32
	var sH, sI, kJ, kK, sJ, kL, kM, kN, sK, sL, sM, sN, sO, sP, d4, kO int32
	var sQ, sR, d5, l, sS, sT, sU, kP, sV, sW, sX, sY, sZ, s0, s1, s2 int32
	var s3, s4, s5, s6, s7, s8, s9, ta, tb, tc, kQ, td, te, tf, tg, th int32
	var ti, d, tj, tk, kR, tl, kS, tm, kT, tn, to, kU, tp, kV, tq, kW int32
	var aV, tr, ts, kX, tt, kY, tu, kZ int32
	_, _, _, _, _, _, _, _ = rI, rU, se, sk, sq, sw, sB, sG
	bF = 0
	k1 = m.G0
	c = k1 - 464
	m.G0 = c
	ef = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = ef
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = 25872580
	eg = 2
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = eg
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = bF
	k2 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+400)) = uint16(k2)
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = bF
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 25808856
	*(*uint16)(unsafe.Add(a, uint32(c)+288)) = uint16(eg)
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = ef
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+uint32(_consts[48]))))
	if n == 255 {
		goto aD
	}
	x = n
aE:
	if x == 38 {
		goto O
	}
	D = base.I32_extend8_s(x)
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if eh != 0 {
		goto aF
	}
aG:
	ej = l0 + 80
aH:
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = ek
	if ek == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 25837860
	el = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+224)) = uint16(el)
	ak = *(*int32)(unsafe.Add(a, uint32(D<<(uint(el)%32))+uint32(_consts[59])))
	em = 4
	bG = 0
	m.StepsLeft = b - 1
	k3 = Fn8754(m, c+220, em, em, bG, bG, bG)
	a = m.M
	b = m.StepsLeft
	en = int32(*(*uint16)(unsafe.Add(a, uint32(c)+224)))
	if k3 != 0 {
		goto aI
	}
	if en&4 == 0 {
		goto q
	}
	la = *(*int32)(unsafe.Add(a, uint32(c)+236))
	et = la - 4
	lb = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = lb - 1
	*(*int32)(unsafe.Add(a, uint32(et))) = eu
	if eu != 0 {
		goto q
	}
	lc = *(*int32)(unsafe.Add(a, uint32(c)+236))
	ev = lc - 4
	if ev == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, ev)
	a = m.M
	b = m.StepsLeft
q:
	ld = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+224)) = uint16(ld)
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = 0
aJ:
	if l11 != 0 {
		goto aK
	}
aL:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bI = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bI < 0 {
		goto aM
	}
	ex = bI >> 5
aN:
	if bH < ex {
		goto aO
	}
	eJ = bH
aP:
	d = 0 - eJ
a:
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 25837860
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	if tj&4 == 0 {
		goto r
	}
	tk = *(*int32)(unsafe.Add(a, uint32(c)+236))
	kR = tk - 4
	tl = *(*int32)(unsafe.Add(a, uint32(kR)))
	kS = tl - 1
	*(*int32)(unsafe.Add(a, uint32(kR))) = kS
	if kS != 0 {
		goto r
	}
	tm = *(*int32)(unsafe.Add(a, uint32(c)+236))
	kT = tm - 4
	if kT == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, kT)
	a = m.M
	b = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 25837860
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+288)))
	if tn&4 == 0 {
		aV = d
		goto k
	}
	to = *(*int32)(unsafe.Add(a, uint32(c)+300))
	kU = to - 4
	tp = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = tp - 1
	*(*int32)(unsafe.Add(a, uint32(kU))) = kV
	if kV != 0 {
		aV = d
		goto k
	}
	tq = *(*int32)(unsafe.Add(a, uint32(c)+300))
	kW = tq - 4
	if kW == 25542640 {
		aV = d
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, kW)
	a = m.M
	b = m.StepsLeft
	aV = d
k:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = 25872580
	m.StepsLeft = b - 1
	Fn9332(m, c+368)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = 25837860
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+400)))
	if tr&4 == 0 {
		goto s
	}
	ts = *(*int32)(unsafe.Add(a, uint32(c)+412))
	kX = ts - 4
	tt = *(*int32)(unsafe.Add(a, uint32(kX)))
	kY = tt - 1
	*(*int32)(unsafe.Add(a, uint32(kX))) = kY
	if kY != 0 {
		goto s
	}
	tu = *(*int32)(unsafe.Add(a, uint32(c)+412))
	kZ = tu - 4
	if kZ == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, kZ)
	a = m.M
	b = m.StepsLeft
s:
	m.G0 = c + 464
	m.StepsLeft = b
	return aV
P:
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = k
	eK = 2
	eL = int32(1) << (uint(n) % 32)
	if eL&98352 != 0 {
		goto aQ
	}
	eM = 0
aR:
	lp = *(*int32)(unsafe.Add(a, uint32(l9)))
	lq = *(*int32)(unsafe.Add(a, uint32(lp-4)))
	eN = *(*int32)(unsafe.Add(a, uint32(lq)+4))
	bQ = base.B2i32(eN == 25865952) | base.B2i32(eN == 25867268)
	eO = 0
	if eL&1074003970 != 0 {
		goto aS
	}
	eP = eO
aT:
	if (base.B2i32(x == 19)|base.B2i32(x == 25)|base.B2i32(x == eK)|base.B2i32(uint32(D-26) < 3))&base.B2i32(l4 <= eK)|eM|(bQ&base.B2i32(x == eO)|base.B2i32(x == 8)|eP) == 0 {
		goto aU
	}
	eQ = 0
	if base.B2i32(l11 == eQ)|base.B2i32(n != 26)&base.B2i32(n != 2) == eQ {
		goto aV
	}
aW:
	if l5 != 0 {
		goto aX
	}
	e5 = l1
aY:
	lC = *(*int32)(unsafe.Add(a, uint32(c)+348))
	m.StepsLeft = b - 1
	Fn10485(m, e5, c+368, c+352, l6, lC)
	a = m.M
	b = m.StepsLeft
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if a1 <= k {
		goto aZ
	}
	e6 = l10 + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if a2 < 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	lE = Fn10486(m, l0, l1, a1, e6, 0)
	a = m.M
	b = m.StepsLeft
	a3 = a2
	bS = lE
a1:
	e9 = 0
	lF = *(*int32)(unsafe.Add(a, uint32(l0)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+112))
	m.StepsLeft = b - 1
	lH = m.T0[lG].(func(*base.Module, int32, int32, int32) int32)(m, l0, e9, c+364)
	a = m.M
	b = m.StepsLeft
	if lH|base.B2i32(int64(1)<<(uint(base.I64_extend_i32_u(D))%64)&100663500 == 0) != 0 {
		goto R
	}
	fa = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[60])))
	lI = *(*int32)(unsafe.Add(a, uint32(l9)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+64))
	m.StepsLeft = b - 1
	lK = m.T0[lJ].(func(*base.Module, int32, int32) int32)(m, l9, ak)
	a = m.M
	b = m.StepsLeft
	if a3 <= fa+lK {
		goto a2
	}
a3:
	lO = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = 0 - lO
	goto a
O:
	lo = *(*int32)(unsafe.Add(a, uint32(l2)))
	aV = 0 - lo
	goto k
aD:
	x = 38
	goto aE
a4:
	ej = ei + 16
	goto aH
aF:
	ei = *(*int32)(unsafe.Add(a, uint32(eh+D<<2)))
	if ei != 0 {
		goto a4
	}
	goto aG
aI:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+236))
	eo = 2
	aX = en & eo
	if aX != 0 {
		goto a5
	}
	ep = aW + eo
a6:
	k4 = 101
	*(*uint16)(unsafe.Add(a, uint32(ep))) = uint16(k4)
	if aX != 0 {
		goto a7
	}
	eq = aW
a8:
	k5 = 104
	*(*uint16)(unsafe.Add(a, uint32(eq))) = uint16(k5)
	if aX != 0 {
		goto a9
	}
	er = aW + 4
ba:
	k6 = 98
	*(*uint16)(unsafe.Add(a, uint32(er))) = uint16(k6)
	if aX != 0 {
		goto bb
	}
	es = aW + 6
bc:
	k7 = 114
	*(*uint16)(unsafe.Add(a, uint32(es))) = uint16(k7)
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+224)))
	k9 = k8&31 | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+224)) = uint16(k9)
	goto aJ
a5:
	ep = c + 228
	goto a6
a7:
	eq = c + 226
	goto a8
a9:
	er = c + 230
	goto ba
bb:
	es = c + 232
	goto bc
aK:
	le = *(*int32)(unsafe.Add(a, uint32(l11)))
	lf = *(*int32)(unsafe.Add(a, uint32(le)+60))
	m.StepsLeft = b - 1
	m.T0[lf].(func(*base.Module, int32, int32, int32))(m, l11, c+348, 1)
	a = m.M
	b = m.StepsLeft
	goto aL
aM:
	ex = ew
	goto aN
aO:
	r = c + 80
	al = c + 144
	bJ = bI
	k = bH
	ey = ew
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = 0
	ez = base.I32_extend16_s(bJ)
	if ez < bK {
		goto be
	}
	bL = ez >> 5
bf:
	if uint32(bL) <= uint32(k) {
		goto bg
	}
	lg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bJ&2 != 0 {
		goto bh
	}
	bM = lg
bi:
	eA = bM + k<<1
	o = int32(*(*uint16)(unsafe.Add(a, uint32(eA))))
	if o&63488 == 55296 {
		goto bj
	}
	if 55295 < uint32(o) {
		goto g
	}
	lj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&4094)+uint32(_consts[54]))))
	y = o
	aY = o&31 + lj<<2
t:
	eF = 1
	ll = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<(uint(eF)%32))+uint32(_consts[54]))))
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(ll<<2)+uint32(_consts[55]))))
	if lm&eF != 0 {
		goto S
	}
	if uint32(y) <= 255 {
		goto bk
	}
	if base.B2i32(uint32(y-8234) < 4294967268)|base.B2i32(uint32(y-8208) < 24) != 0 {
		goto P
	}
S:
	if uint32(y) < 65536 {
		goto bl
	}
	eG = 2
bm:
	aZ = k + eG
	*(*int32)(unsafe.Add(a, uint32(l2))) = aZ
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bP = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bP < 0 {
		goto bn
	}
	eI = bP >> 5
bo:
	if aZ < eI {
		bJ = bP
		k = aZ
		ey = eH
		goto bd
	}
	eJ = aZ
	goto aP
u:
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(am)>>4)&268435454+bO<<1)+uint32(_consts[54]))))
	y = am
	aY = am&31 + lk<<2
	goto t
be:
	bL = ey
	goto bf
bg:
	am = 65535
	bO = bK
	goto u
g:
	if uint32(o) < 56320 {
		goto bp
	}
	eE = 0
bq:
	am = o
	bO = eE
	goto u
bh:
	bM = l1 + 6
	goto bi
bj:
	if o&1024 == 0 {
		goto br
	}
	if k <= 0 {
		goto g
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(eA-2))))
	if eD&64512 != 55296 {
		goto g
	}
	bN = o + eD<<10 - 56613888
	if uint32(bN) < 65536 {
		am = bN
		bO = bK
		goto u
	}
	E = bN
bs:
	if 1114111 < uint32(E) {
		y = E
		aY = 6052
		goto t
	}
	lh = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(E)>>10)&4194302)+uint32(_consts[61]))))
	li = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(E)>>4)&126+lh<<1)+uint32(_consts[54]))))
	y = E
	aY = E&31 + li<<2
	goto t
br:
	eB = k + 1
	if eB == bL {
		goto g
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(bM+eB<<1))))
	if eC&64512 != 56320 {
		goto g
	}
	E = o<<10 + eC - 56613888
	goto bs
bp:
	eE = 320
	goto bq
bk:
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[56]))))
	if ln&4 != 0 {
		goto S
	}
	goto P
bl:
	eG = 1
	goto bm
bn:
	eI = eH
	goto bo
v:
	switch n {
	case 0:
		goto bt
	case 1, 8, 18:
		goto T
	case 2, 26:
		goto bu
	default:
	case 4, 5, 15, 16:
		goto bv
	case 9:
		goto w
	case 14:
		goto U
	case 17:
		goto V
	case 19:
		goto bw
	case 23:
		goto bx
	case 24:
		goto by
	case 25:
		goto bz
	case 27:
		goto bA
	case 28:
		goto bB
	case 29:
		goto bC
	case 30:
		goto bD
	case 31:
		goto bE
	case 32:
		goto bF
	case 33:
		goto bG
	case 35:
		goto bH
	case 36:
		goto bI
	case 37:
		goto bJ
	}
b:
	sI = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if l5 != 0 {
		goto bK
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(c)+348))
	m.StepsLeft = b - 1
	Fn10485(m, l1, c+368, c+352, l6, sQ)
	a = m.M
	b = m.StepsLeft
	sR = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d5 = sR
W:
	if sI != d5 {
		goto bL
	}
	ti = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = 0 - ti
	goto a
aQ:
	eM = base.B2i32(uint32(n) <= 16)
	goto aR
aS:
	eP = base.B2i32(uint32(n) <= 30)
	goto aT
aU:
	e = 0
	a4 = k
	p = 1
	goto v
aV:
	lr = *(*int32)(unsafe.Add(a, uint32(l11)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+92))
	m.StepsLeft = b - 1
	V = m.T0[ls].(func(*base.Module, int32, int32, int32, int32) int32)(m, l11, l1, c+352, c+16)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto l
	}
	lt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if lt != 1 {
		goto l
	}
	lu = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if lu <= k {
		goto l
	}
	eR = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if base.B2i32(5 < uint32(eR))|base.B2i32(int32(1)<<(uint(eR)%32)&38 == 0) != 0 {
		goto l
	}
	k0 = int64(*(*int32)(unsafe.Add(a, uint32(V)+8)))
	m.StepsLeft = b - 1
	Fn9332(m, c+368)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = k0
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = 2
	m.StepsLeft = b - 1
	Fn8970(m, l9, 22, 1)
	a = m.M
	b = m.StepsLeft
	eS = *(*int32)(unsafe.Add(a, uint32(V-4)))
	if eS != 0 {
		goto bM
	}
bN:
	eZ = V - 8
	if eZ == 25542640 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, eZ)
	a = m.M
	b = m.StepsLeft
	goto Q
l:
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = k
	m.StepsLeft = b - 1
	Fn8970(m, l9, 22, 0)
	a = m.M
	b = m.StepsLeft
	goto aW
bM:
	bR = eS * 96
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = V + bR
	eT = a0 - 96
	*(*int32)(unsafe.Add(a, uint32(eT))) = 25872580
	m.StepsLeft = b - 1
	Fn9332(m, eT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a0-68))) = 25837860
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(a0+-64))))
	if lv&4 == 0 {
		goto x
	}
	eU = a0 - 52
	lw = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = lw - 4
	lx = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = lx - 1
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW
	if eW != 0 {
		goto x
	}
	ly = *(*int32)(unsafe.Add(a, uint32(eU)))
	eX = ly - 4
	if eX == 25542640 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, eX)
	a = m.M
	b = m.StepsLeft
x:
	eY = bR - 96
	if eY != 0 {
		bR = eY
		goto bO
	}
	goto bN
aX:
	e0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	e1 = e0 + l4
	lz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e2 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if e2 < 0 {
		goto bP
	}
	e3 = e2 >> 5
bQ:
	if e3 < e1 {
		goto bR
	}
	e4 = c + 284
	lA = *(*int32)(unsafe.Add(a, uint32(l1)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+12))
	m.StepsLeft = b - 1
	m.T0[lB].(func(*base.Module, int32, int32, int32, int32))(m, l1, 0, e1, e4)
	a = m.M
	b = m.StepsLeft
	e5 = e4
	goto aY
bP:
	e3 = lz
	goto bQ
bR:
	d = 0 - e0
	goto a
aZ:
	e = 0
	a4 = a1
	p = 1
	goto v
a0:
	m.StepsLeft = b - 1
	e7 = Fn10486(m, l0, l1, a1, e6, 1)
	a = m.M
	b = m.StepsLeft
	lD = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if e7 == lD {
		goto bS
	}
	e8 = 0 - a2
bT:
	a3 = e8
	bS = e7
	goto a1
bS:
	e8 = a2
	goto bT
R:
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = bS
	e = a3
	a4 = bS
	p = e9
	goto v
a2:
	lL = *(*int32)(unsafe.Add(a, uint32(l9)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+56))
	m.StepsLeft = b - 1
	lN = m.T0[lM].(func(*base.Module, int32, int32) int32)(m, l9, ak)
	a = m.M
	b = m.StepsLeft
	if lN+fa <= a3 {
		goto R
	}
	goto a3
bI:
	kt = 3
	ss = *(*int32)(unsafe.Add(a, uint32(l0)))
	st = *(*int32)(unsafe.Add(a, uint32(ss)+112))
	m.StepsLeft = b - 1
	su = m.T0[st].(func(*base.Module, int32, int32, int32) int32)(m, l0, kt, c+364)
	a = m.M
	b = m.StepsLeft
	ku = 0
	if base.B2i32(su == ku)&base.B2i32(l4 != kt) == ku {
		goto bU
	}
bV:
	sx = *(*int32)(unsafe.Add(a, uint32(l0)))
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+112))
	m.StepsLeft = b - 1
	sz = m.T0[sy].(func(*base.Module, int32, int32, int32) int32)(m, l0, 3, c+364)
	a = m.M
	b = m.StepsLeft
	kz = 0
	if base.B2i32(sz == kz)&base.B2i32(l4 != 5) == kz {
		goto bW
	}
bX:
	sC = *(*int32)(unsafe.Add(a, uint32(l0)))
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+112))
	m.StepsLeft = b - 1
	sE = m.T0[sD].(func(*base.Module, int32, int32, int32) int32)(m, l0, 3, c+364)
	a = m.M
	b = m.StepsLeft
	kE = 0
	if base.B2i32(sE == kE)&base.B2i32(l4 != 4) == kE {
		goto bY
	}
bZ:
	sH = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = 0 - sH
	goto a
bH:
	kf = 0
	m.StepsLeft = b - 1
	kg = Fn10484(m, l0, l1, l2, 97, l4, l5, l6, l7, l8, l9, l10, l11, l12, kf)
	a = m.M
	b = m.StepsLeft
	if kf < kg {
		d = kg
		goto a
	}
	kh = 3
	r9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+112))
	m.StepsLeft = b - 1
	sb = m.T0[sa].(func(*base.Module, int32, int32, int32) int32)(m, l0, kh, c+364)
	a = m.M
	b = m.StepsLeft
	ki = 0
	if base.B2i32(sb == ki)&base.B2i32(l4 != kh) == ki {
		goto b0
	}
b1:
	sf = *(*int32)(unsafe.Add(a, uint32(l0)))
	sg = *(*int32)(unsafe.Add(a, uint32(sf)+112))
	m.StepsLeft = b - 1
	sh = m.T0[sg].(func(*base.Module, int32, int32, int32) int32)(m, l0, 3, c+364)
	a = m.M
	b = m.StepsLeft
	km = 0
	if base.B2i32(sh == km)&base.B2i32(l4 != 5) == km {
		goto b2
	}
b3:
	sl = *(*int32)(unsafe.Add(a, uint32(l0)))
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+112))
	m.StepsLeft = b - 1
	sn = m.T0[sm].(func(*base.Module, int32, int32, int32) int32)(m, l0, 3, c+364)
	a = m.M
	b = m.StepsLeft
	if sn != 0 {
		goto b4
	}
b5:
	sr = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = 0 - sr
	goto a
bJ:
	di = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(di)
	dj = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = dj
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(di)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dj
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(di)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dj
	S = 1
	rz = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	m.StepsLeft = b - 1
	f = Fn8750(m, c+16, rz+164, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25904496
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if jv&S != 0 {
		aL = 255
		goto m
	}
	rA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dk = base.I32_extend16_s(jv)
	if dk < 0 {
		goto b6
	}
	T = dk >> 5
b7:
	jw = T & (T >> 31)
	jx = T - jw
	if T < jx {
		goto b8
	}
	jy = jx
b9:
	jz = 0
	if jz <= T {
		goto ca
	}
	ai = jz
cb:
	dl = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if dl == 0 {
		goto cc
	}
	rB = base.B2i32(ai < S)
	dm = base.B2i32(S < ai) - rB
	if ai < S {
		goto cd
	}
	dn = S
ce:
	if dn <= 0 {
		aL = dm
		goto m
	}
	rC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if dk&2 != 0 {
		goto cf
	}
	jA = rC
cg:
	jB = jw<<1 + jA
	if jB == dl {
		aL = dm
		goto m
	}
	jC = dn + 1
	do = jB
	dp = dl
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(do))))
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(dp))))
	if jD == jE {
		goto ci
	}
	aL = int32(uint32(jD-jE)>>15) | 1
m:
	jI = base.I32_extend8_s(aL)
cj:
	rD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = rD
	if jI != 0 {
		goto ck
	}
	br = S
	aM = r
cl:
	rJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+48))
	m.StepsLeft = b - 1
	rL = m.T0[rK].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	if rL == 0 {
		dw = br
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25904498
	aN = 1
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if jN&aN != 0 {
		aO = 255
		goto n
	}
	rM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dq = base.I32_extend16_s(jN)
	if dq < 0 {
		goto cm
	}
	U = dq >> 5
cn:
	jO = U & (U >> 31)
	jP = U - jO
	if U < jP {
		goto co
	}
	jQ = jP
cp:
	jR = 0
	if jR <= U {
		goto cq
	}
	aj = jR
cr:
	dr = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if dr == 0 {
		goto cs
	}
	rN = base.B2i32(aj < aN)
	ds = base.B2i32(aN < aj) - rN
	if aj < aN {
		goto ct
	}
	dt = aN
cu:
	if dt <= 0 {
		aO = ds
		goto n
	}
	rO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if dq&2 != 0 {
		goto cv
	}
	jS = rO
cw:
	jT = jO<<1 + jS
	if jT == dr {
		aO = ds
		goto n
	}
	jU = dt + 1
	du = jT
	dv = dr
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(du))))
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(dv))))
	if jV == jW {
		goto cy
	}
	aO = int32(uint32(jV-jW)>>15) | 1
n:
	j0 = base.I32_extend8_s(aO)
cz:
	rP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = rP
	if j0 == 0 {
		dw = br
		goto X
	}
	rQ = 46
	rR = m.G0
	bs = rR - 16
	m.G0 = bs
	*(*uint16)(unsafe.Add(a, uint32(bs)+14)) = uint16(rQ)
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(aM)+4)))
	if j1&1 != 0 {
		goto cA
	}
	rT = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	j2 = base.I32_extend16_s(j1)
	if j2 < 0 {
		goto cB
	}
	j3 = j2 >> 5
cC:
	j4 = j3
cD:
	m.StepsLeft = b - 1
	rU = Fn8759(m, aM, 0, j4, bs+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = bs + 16
	dw = br + 1
X:
	rV = *(*int32)(unsafe.Add(a, uint32(l2)))
	j5 = 0
	m.StepsLeft = b - 1
	rW = Fn10487(m, l1, rV, 24, f, dw, j5, l9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al))) = 25837860
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if rX&4 == j5 {
		goto y
	}
	rY = *(*int32)(unsafe.Add(a, uint32(al)+16))
	j6 = rY - 4
	rZ = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = rZ - 1
	*(*int32)(unsafe.Add(a, uint32(j6))) = j7
	if j7 != 0 {
		goto y
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	j8 = r0 - 4
	if j8 == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, j8)
	a = m.M
	b = m.StepsLeft
y:
	*(*int32)(unsafe.Add(a, uint32(r))) = 25837860
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if r1&4 == 0 {
		goto z
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	j9 = r2 - 4
	r3 = *(*int32)(unsafe.Add(a, uint32(j9)))
	ka = r3 - 1
	*(*int32)(unsafe.Add(a, uint32(j9))) = ka
	if ka != 0 {
		goto z
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	kb = r4 - 4
	if kb == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, kb)
	a = m.M
	b = m.StepsLeft
z:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if r5&4 == 0 {
		goto A
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	kc = r6 - 4
	r7 = *(*int32)(unsafe.Add(a, uint32(kc)))
	kd = r7 - 1
	*(*int32)(unsafe.Add(a, uint32(kc))) = kd
	if kd != 0 {
		goto A
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ke = r8 - 4
	if ke == 25542640 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, ke)
	a = m.M
	b = m.StepsLeft
A:
	d = rW
	goto a
bG:
	js = l4 - 1
	if uint32(js) <= 3 {
		goto cE
	}
	jt = 16
cF:
	m.StepsLeft = b - 1
	dg = Fn10481(m, l0, c+364)
	a = m.M
	b = m.StepsLeft
	rp = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if 0 < rp {
		goto Y
	}
	rq = *(*int32)(unsafe.Add(a, uint32(dg)+676))
	rr = *(*int32)(unsafe.Add(a, uint32(dg)))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+36))
	m.StepsLeft = b - 1
	ju = m.T0[rs].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, dg, jt, l1, c+352, rq, l12)
	a = m.M
	b = m.StepsLeft
	if ju == 0 {
		goto Y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l9)+136))
	if dh != 0 {
		goto cG
	}
cH:
	*(*int32)(unsafe.Add(a, uint32(l9)+136)) = ju
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(l9)+140)))
	rw = rv & 253
	*(*uint8)(unsafe.Add(a, uint32(l9)+140)) = uint8(rw)
	rx = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = rx
	goto a
bF:
	jp = l4 - 1
	if uint32(jp) <= 3 {
		goto cI
	}
	jq = 15
cJ:
	m.StepsLeft = b - 1
	de = Fn10481(m, l0, c+364)
	a = m.M
	b = m.StepsLeft
	re = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if 0 < re {
		goto Z
	}
	rf = *(*int32)(unsafe.Add(a, uint32(de)+676))
	rg = *(*int32)(unsafe.Add(a, uint32(de)))
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+36))
	m.StepsLeft = b - 1
	jr = m.T0[rh].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, de, jq, l1, c+352, rf, l12)
	a = m.M
	b = m.StepsLeft
	if jr == 0 {
		goto Z
	}
	df = *(*int32)(unsafe.Add(a, uint32(l9)+136))
	if df != 0 {
		goto cK
	}
cL:
	*(*int32)(unsafe.Add(a, uint32(l9)+136)) = jr
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(l9)+140)))
	rl = rk & 253
	*(*uint8)(unsafe.Add(a, uint32(l9)+140)) = uint8(rl)
	rm = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = rm
	goto a
bE:
	m.StepsLeft = b - 1
	dc = Fn10481(m, l0, c+364)
	a = m.M
	b = m.StepsLeft
	q3 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if 0 < q3 {
		goto aa
	}
	if l4 < 4 {
		goto cM
	}
	jn = 5
cN:
	q4 = *(*int32)(unsafe.Add(a, uint32(dc)+676))
	q5 = *(*int32)(unsafe.Add(a, uint32(dc)))
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+36))
	m.StepsLeft = b - 1
	jo = m.T0[q6].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, dc, jn, l1, c+352, q4, l12)
	a = m.M
	b = m.StepsLeft
	if jo == 0 {
		goto aa
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l9)+136))
	if dd != 0 {
		goto cO
	}
cP:
	*(*int32)(unsafe.Add(a, uint32(l9)+136)) = jo
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(l9)+140)))
	ra = q9 & 253
	*(*uint8)(unsafe.Add(a, uint32(l9)+140)) = uint8(ra)
	rb = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = rb
	goto a
bC:
	jk = l4 - 1
	if uint32(jk) <= 2 {
		goto cQ
	}
	jl = 0
cR:
	m.StepsLeft = b - 1
	da = Fn10481(m, l0, c+364)
	a = m.M
	b = m.StepsLeft
	qT = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if 0 < qT {
		goto ab
	}
	qU = *(*int32)(unsafe.Add(a, uint32(da)+676))
	qV = *(*int32)(unsafe.Add(a, uint32(da)))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+36))
	m.StepsLeft = b - 1
	jm = m.T0[qW].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, da, jl, l1, c+352, qU, l12)
	a = m.M
	b = m.StepsLeft
	if jm == 0 {
		goto ab
	}
	db = *(*int32)(unsafe.Add(a, uint32(l9)+136))
	if db != 0 {
		goto cS
	}
cT:
	*(*int32)(unsafe.Add(a, uint32(l9)+136)) = jm
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(l9)+140)))
	q0 = qZ & 253
	*(*uint8)(unsafe.Add(a, uint32(l9)+140)) = uint8(q0)
	q1 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = q1
	goto a
by:
	m.StepsLeft = b - 1
	c8 = Fn10481(m, l0, c+364)
	a = m.M
	b = m.StepsLeft
	qI = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if 0 < qI {
		goto ac
	}
	if l4 < 4 {
		goto cU
	}
	ji = 1
cV:
	qJ = *(*int32)(unsafe.Add(a, uint32(c8)+676))
	qK = *(*int32)(unsafe.Add(a, uint32(c8)))
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+36))
	m.StepsLeft = b - 1
	jj = m.T0[qL].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c8, ji, l1, c+352, qJ, l12)
	a = m.M
	b = m.StepsLeft
	if jj == 0 {
		goto ac
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l9)+136))
	if c9 != 0 {
		goto cW
	}
cX:
	*(*int32)(unsafe.Add(a, uint32(l9)+136)) = jj
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(l9)+140)))
	qP = qO & 253
	*(*uint8)(unsafe.Add(a, uint32(l9)+140)) = uint8(qP)
	qQ = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = qQ
	goto a
bx:
	m.StepsLeft = b - 1
	c6 = Fn10481(m, l0, c+364)
	a = m.M
	b = m.StepsLeft
	qy = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if 0 < qy {
		goto ad
	}
	je = 5
	if l4 == je {
		goto cY
	}
	jf = je
cZ:
	if l4 < 4 {
		goto c0
	}
	jg = jf
c1:
	qz = *(*int32)(unsafe.Add(a, uint32(c6)+676))
	qA = *(*int32)(unsafe.Add(a, uint32(c6)))
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+36))
	m.StepsLeft = b - 1
	jh = m.T0[qB].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c6, jg, l1, c+352, qz, l12)
	a = m.M
	b = m.StepsLeft
	if jh == 0 {
		goto ad
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l9)+136))
	if c7 != 0 {
		goto c2
	}
c3:
	*(*int32)(unsafe.Add(a, uint32(l9)+136)) = jh
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(l9)+140)))
	qF = qE & 253
	*(*uint8)(unsafe.Add(a, uint32(l9)+140)) = uint8(qF)
	qG = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = qG
	goto a
V:
	m.StepsLeft = b - 1
	c4 = Fn10481(m, l0, c+364)
	a = m.M
	b = m.StepsLeft
	qo = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if 0 < qo {
		goto ae
	}
	jb = 4
	if l4 < jb {
		goto c4
	}
	jc = 3
c5:
	qp = *(*int32)(unsafe.Add(a, uint32(c4)+676))
	qq = *(*int32)(unsafe.Add(a, uint32(c4)))
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+36))
	m.StepsLeft = b - 1
	jd = m.T0[qr].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c4, jc, l1, c+352, qp, l12)
	a = m.M
	b = m.StepsLeft
	if jd == 0 {
		goto ae
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l9)+136))
	if c5 != 0 {
		goto c6
	}
c7:
	*(*int32)(unsafe.Add(a, uint32(l9)+136)) = jd
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(l9)+140)))
	qv = qu & 253
	*(*uint8)(unsafe.Add(a, uint32(l9)+140)) = uint8(qv)
	qw = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = qw
	goto a
bB:
	if p == 0 {
		goto c8
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+112))
	m.StepsLeft = b - 1
	p1 = m.T0[p0].(func(*base.Module, int32, int32, int32) int32)(m, l0, 3, c+364)
	a = m.M
	b = m.StepsLeft
	if l4 != 4 {
		goto c9
	}
da:
	p2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	p3 = *(*int32)(unsafe.Add(a, uint32(i1)+252))
	p4 = *(*int32)(unsafe.Add(a, uint32(i1)+256))
	m.StepsLeft = b - 1
	c1 = Fn10489(m, l1, p2, p3, p4, l9)
	a = m.M
	b = m.StepsLeft
	if 0 < c1 {
		d = c1
		goto a
	}
	i2 = c1
db:
	i3 = 3
	p5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+112))
	m.StepsLeft = b - 1
	p7 = m.T0[p6].(func(*base.Module, int32, int32, int32) int32)(m, l0, i3, c+364)
	a = m.M
	b = m.StepsLeft
	i4 = 0
	if base.B2i32(p7 == i4)&base.B2i32(l4 != i3) == i4 {
		goto dc
	}
	i6 = i2
dd:
	qb = *(*int32)(unsafe.Add(a, uint32(l0)))
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+112))
	m.StepsLeft = b - 1
	qd = m.T0[qc].(func(*base.Module, int32, int32, int32) int32)(m, l0, 3, c+364)
	a = m.M
	b = m.StepsLeft
	i7 = 0
	if base.B2i32(qd == i7)&base.B2i32(l4 != 5) == i7 {
		goto de
	}
	i9 = i6
df:
	ja = c + 364
	qh = *(*int32)(unsafe.Add(a, uint32(l0)))
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+112))
	m.StepsLeft = b - 1
	qj = m.T0[qi].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, ja)
	a = m.M
	b = m.StepsLeft
	if qj == 0 {
		d = i9
		goto a
	}
	qk = *(*int32)(unsafe.Add(a, uint32(l0)))
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+112))
	m.StepsLeft = b - 1
	qm = m.T0[ql].(func(*base.Module, int32, int32, int32) int32)(m, l0, 3, ja)
	a = m.M
	b = m.StepsLeft
	if qm != 0 {
		goto b
	}
	qn = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = 0 - qn
	goto a
bA:
	if p == 0 {
		goto dg
	}
	pz = *(*int32)(unsafe.Add(a, uint32(l0)))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+112))
	m.StepsLeft = b - 1
	pB = m.T0[pA].(func(*base.Module, int32, int32, int32) int32)(m, l0, 3, c+364)
	a = m.M
	b = m.StepsLeft
	if l4 != 4 {
		goto dh
	}
di:
	pC = *(*int32)(unsafe.Add(a, uint32(l2)))
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	pD = *(*int32)(unsafe.Add(a, uint32(iP)+228))
	pE = *(*int32)(unsafe.Add(a, uint32(iP)+232))
	m.StepsLeft = b - 1
	cY = Fn10489(m, l1, pC, pD, pE, l9)
	a = m.M
	b = m.StepsLeft
	if 0 < cY {
		d = cY
		goto a
	}
	iQ = cY
dj:
	iR = 3
	pF = *(*int32)(unsafe.Add(a, uint32(l0)))
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+112))
	m.StepsLeft = b - 1
	pH = m.T0[pG].(func(*base.Module, int32, int32, int32) int32)(m, l0, iR, c+364)
	a = m.M
	b = m.StepsLeft
	iS = 0
	if base.B2i32(pH == iS)&base.B2i32(l4 != iR) == iS {
		goto dk
	}
	iU = iQ
dl:
	pL = *(*int32)(unsafe.Add(a, uint32(l0)))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+112))
	m.StepsLeft = b - 1
	pN = m.T0[pM].(func(*base.Module, int32, int32, int32) int32)(m, l0, 3, c+364)
	a = m.M
	b = m.StepsLeft
	iV = 0
	if base.B2i32(pN == iV)&base.B2i32(l4 != 5) == iV {
		goto dm
	}
	iX = iU
dn:
	iY = c + 364
	pR = *(*int32)(unsafe.Add(a, uint32(l0)))
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+112))
	m.StepsLeft = b - 1
	pT = m.T0[pS].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, iY)
	a = m.M
	b = m.StepsLeft
	if pT == 0 {
		d = iX
		goto a
	}
	pU = *(*int32)(unsafe.Add(a, uint32(l0)))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+112))
	m.StepsLeft = b - 1
	pW = m.T0[pV].(func(*base.Module, int32, int32, int32) int32)(m, l0, 3, iY)
	a = m.M
	b = m.StepsLeft
	if pW != 0 {
		goto b
	}
	pX = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = 0 - pX
	goto a
af:
	m.StepsLeft = b - 1
	Fn8970(m, l9, 10, iM)
	a = m.M
	b = m.StepsLeft
	px = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = px
	goto a
do:
	pu = *(*int32)(unsafe.Add(a, uint32(l9)))
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+80))
	m.StepsLeft = b - 1
	pw = m.T0[pv].(func(*base.Module, int32, int32) int32)(m, l9, 10)
	a = m.M
	b = m.StepsLeft
	if e != pw+1 {
		goto dp
	}
	iL = 0
dq:
	iM = iL
	goto af
U:
	pb = *(*int32)(unsafe.Add(a, uint32(l0)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+112))
	m.StepsLeft = b - 1
	pd = m.T0[pc].(func(*base.Module, int32, int32, int32) int32)(m, l0, 3, c+364)
	a = m.M
	b = m.StepsLeft
	iz = 0
	if base.B2i32(pd == iz)&base.B2i32(l4 != 4) == iz {
		goto dr
	}
ds:
	ph = *(*int32)(unsafe.Add(a, uint32(l0)))
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+112))
	m.StepsLeft = b - 1
	pj = m.T0[pi].(func(*base.Module, int32, int32, int32) int32)(m, l0, 3, c+364)
	a = m.M
	b = m.StepsLeft
	iD = 0
	if base.B2i32(pj == iD)&base.B2i32(4 <= l4) == iD {
		goto dt
	}
du:
	pn = *(*int32)(unsafe.Add(a, uint32(l0)))
	po = *(*int32)(unsafe.Add(a, uint32(pn)+112))
	m.StepsLeft = b - 1
	pp = m.T0[po].(func(*base.Module, int32, int32, int32) int32)(m, l0, 3, c+364)
	a = m.M
	b = m.StepsLeft
	iH = 0
	if base.B2i32(pp == iH)&base.B2i32(l4 <= 4) == iH {
		goto dv
	}
dw:
	pt = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = 0 - pt
	goto a
bz:
	if p == 0 {
		goto dx
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+112))
	m.StepsLeft = b - 1
	oS = m.T0[oR].(func(*base.Module, int32, int32, int32) int32)(m, l0, 3, c+364)
	a = m.M
	b = m.StepsLeft
	if l4 != 4 {
		goto dy
	}
dz:
	oT = *(*int32)(unsafe.Add(a, uint32(l2)))
	in = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	oU = *(*int32)(unsafe.Add(a, uint32(in)+108))
	oV = *(*int32)(unsafe.Add(a, uint32(in)+112))
	io = 0
	m.StepsLeft = b - 1
	cV = Fn10487(m, l1, oT, 7, oU, oV, io, l9)
	a = m.M
	b = m.StepsLeft
	if io < cV {
		d = cV
		goto a
	}
	ip = cV
dA:
	iq = 3
	oW = *(*int32)(unsafe.Add(a, uint32(l0)))
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+112))
	m.StepsLeft = b - 1
	oY = m.T0[oX].(func(*base.Module, int32, int32, int32) int32)(m, l0, iq, c+364)
	a = m.M
	b = m.StepsLeft
	ir = 0
	if base.B2i32(oY == ir)&base.B2i32(l4 != iq) == ir {
		goto dB
	}
	iu = ip
dC:
	o2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)+112))
	m.StepsLeft = b - 1
	o4 = m.T0[o3].(func(*base.Module, int32, int32, int32) int32)(m, l0, 3, c+364)
	a = m.M
	b = m.StepsLeft
	iv = 0
	if base.B2i32(o4 == iv)&base.B2i32(l4 != 6) == iv {
		goto dD
	}
	iy = iu
dE:
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+112))
	m.StepsLeft = b - 1
	pa = m.T0[o9].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, c+364)
	a = m.M
	b = m.StepsLeft
	if pa == 0 {
		d = iy
		goto a
	}
	goto b
w:
	oo = *(*int32)(unsafe.Add(a, uint32(l0)))
	op = *(*int32)(unsafe.Add(a, uint32(oo)+112))
	m.StepsLeft = b - 1
	oq = m.T0[op].(func(*base.Module, int32, int32, int32) int32)(m, l0, 3, c+364)
	a = m.M
	b = m.StepsLeft
	if l4 != 4 {
		goto dF
	}
dG:
	or = *(*int32)(unsafe.Add(a, uint32(l2)))
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	os = *(*int32)(unsafe.Add(a, uint32(h6)+76))
	ot = *(*int32)(unsafe.Add(a, uint32(h6)+80))
	h7 = 0
	m.StepsLeft = b - 1
	cQ = Fn10487(m, l1, or, 7, os, ot, h7, l9)
	a = m.M
	b = m.StepsLeft
	if h7 < cQ {
		d = cQ
		goto a
	}
	h8 = cQ
dH:
	h9 = 3
	ou = *(*int32)(unsafe.Add(a, uint32(l0)))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+112))
	m.StepsLeft = b - 1
	ow = m.T0[ov].(func(*base.Module, int32, int32, int32) int32)(m, l0, h9, c+364)
	a = m.M
	b = m.StepsLeft
	ia = 0
	if base.B2i32(ow == ia)&base.B2i32(l4 != h9) == ia {
		goto dI
	}
	id = h8
dJ:
	oA = *(*int32)(unsafe.Add(a, uint32(l0)))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+112))
	m.StepsLeft = b - 1
	oC = m.T0[oB].(func(*base.Module, int32, int32, int32) int32)(m, l0, 3, c+364)
	a = m.M
	b = m.StepsLeft
	ie = 0
	if base.B2i32(oC == ie)&base.B2i32(l4 != 6) == ie {
		goto dK
	}
	ii = id
dL:
	oG = *(*int32)(unsafe.Add(a, uint32(l0)))
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+112))
	m.StepsLeft = b - 1
	oI = m.T0[oH].(func(*base.Module, int32, int32, int32) int32)(m, l0, 3, c+364)
	a = m.M
	b = m.StepsLeft
	ij = 0
	if base.B2i32(oI == ij)&base.B2i32(l4 != 5) == ij {
		goto dM
	}
	cU = ii
dN:
	oM = *(*int32)(unsafe.Add(a, uint32(l0)))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+112))
	m.StepsLeft = b - 1
	oO = m.T0[oN].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, c+364)
	a = m.M
	b = m.StepsLeft
	if l3 == 69 {
		d = cU
		goto a
	}
	if oO != 0 {
		goto b
	}
	d = cU
	goto a
bw:
	if p != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn8970(m, l9, 18, e)
	a = m.M
	b = m.StepsLeft
	on = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = on
	goto a
dO:
	ht = 0
	hu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hu < a4 {
		goto dP
	}
	w = ht
dQ:
	if w <= 2 {
		goto dR
	}
	cM = 1
	if w == 3 {
		cO = cM
		goto ag
	}
	hU = w - 3
	hV = 7
	hW = hU & hV
	if uint32(hV) <= uint32(w-4) {
		goto dS
	}
	h0 = cM
dT:
	h1 = h0
	h2 = hW
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = h1 * 10
	h4 = h2 - 1
	if h4 != 0 {
		h1 = h3
		h2 = h4
		goto dU
	}
	cO = h3
ag:
	ol = base.I32_div_s(e, cO)
	cP = ol
ah:
	m.StepsLeft = b - 1
	Fn8970(m, l9, 14, cP)
	a = m.M
	b = m.StepsLeft
	om = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = om
	goto a
ai:
	m.StepsLeft = b - 1
	Fn8970(m, l9, 11, hs)
	a = m.M
	b = m.StepsLeft
	od = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = od
	goto a
dV:
	oa = *(*int32)(unsafe.Add(a, uint32(l9)))
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+64))
	m.StepsLeft = b - 1
	oc = m.T0[ob].(func(*base.Module, int32, int32) int32)(m, l9, 11)
	a = m.M
	b = m.StepsLeft
	if e != oc+1 {
		goto dW
	}
	hr = 0
dX:
	hs = hr
	goto ai
dY:
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	aH = *(*int32)(unsafe.Add(a, uint32(g8)+276))
	if aH == 0 {
		goto aj
	}
	nv = *(*int32)(unsafe.Add(a, uint32(g8)+280))
	if nv < 7 {
		goto aj
	}
	if l3 != 77 {
		goto dZ
	}
	g9 = aH - -64
	ha = aH
d0:
	bk = 0
	hb = 3
	nw = *(*int32)(unsafe.Add(a, uint32(l0)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+112))
	m.StepsLeft = b - 1
	ny = m.T0[nx].(func(*base.Module, int32, int32, int32) int32)(m, l0, hb, c+364)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(ny == bk)|base.B2i32(1 < uint32(l4-hb)) != 0 {
		bl = bk
		goto B
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	nz = *(*int32)(unsafe.Add(a, uint32(aI)+276))
	if nz != 0 {
		bl = bk
		goto B
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	nA = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if hc != nA {
		bl = bk
		goto B
	}
	nB = *(*int32)(unsafe.Add(a, uint32(l2)))
	nC = *(*int32)(unsafe.Add(a, uint32(aI)+28))
	nD = *(*int32)(unsafe.Add(a, uint32(aI)+36))
	m.StepsLeft = b - 1
	cx = Fn10488(m, l1, nB, nC, nD, hc, l9)
	a = m.M
	b = m.StepsLeft
	if 0 < cx {
		d = cx
		goto a
	}
	bl = cx
B:
	nE = *(*int32)(unsafe.Add(a, uint32(l0)))
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+112))
	m.StepsLeft = b - 1
	nG = m.T0[nF].(func(*base.Module, int32, int32, int32) int32)(m, l0, 3, c+364)
	a = m.M
	b = m.StepsLeft
	hd = 0
	if base.B2i32(nG == hd)&base.B2i32(l4 != 4) == hd {
		goto d1
	}
	hf = bl
d2:
	hg = 3
	nK = *(*int32)(unsafe.Add(a, uint32(l0)))
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+112))
	m.StepsLeft = b - 1
	nM = m.T0[nL].(func(*base.Module, int32, int32, int32) int32)(m, l0, hg, c+364)
	a = m.M
	b = m.StepsLeft
	if nM|base.B2i32(l4 == hg) != 0 {
		cC = 36
		cD = g9
		cE = 40
		goto C
	}
	cG = hf
ak:
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+112))
	m.StepsLeft = b - 1
	n9 = m.T0[n8].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, c+364)
	a = m.M
	b = m.StepsLeft
	if n9 != 0 {
		goto b
	}
	d = cG
	goto a
al:
	nm = *(*int32)(unsafe.Add(a, uint32(l9)))
	nn = *(*int32)(unsafe.Add(a, uint32(nm-4)))
	no = *(*int32)(unsafe.Add(a, uint32(nn)+4))
	if no == 25874964 {
		goto d3
	}
	m.StepsLeft = b - 1
	Fn8970(m, l9, 2, e-1)
	a = m.M
	b = m.StepsLeft
	nu = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = nu
	goto a
bu:
	if p != 0 {
		goto dY
	}
	goto al
bD:
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+284))
	if g5 != 0 {
		goto d4
	}
d5:
	if p != 0 {
		goto am
	}
	nf = *(*int32)(unsafe.Add(a, uint32(l0)))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+112))
	m.StepsLeft = b - 1
	nh = m.T0[ng].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, c+364)
	a = m.M
	b = m.StepsLeft
	if nh == 0 {
		goto d6
	}
d7:
	m.StepsLeft = b - 1
	Fn8970(m, l9, 1, e)
	a = m.M
	b = m.StepsLeft
	nk = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = nk
	goto a
d8:
	cf = l0 + 156
	cg = c + 220
	ax = int32(*(*int16)(unsafe.Add(a, uint32(cf)+4)))
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(cg)+4)))
	if f8&1 != 0 {
		goto d9
	}
	if ax&1 != 0 {
		aA = 255
		goto o
	}
	mF = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	if ax < 0 {
		goto ea
	}
	L = ax >> 5
eb:
	f9 = L & (L >> 31)
	ga = L - f9
	if L < ga {
		goto ec
	}
	gb = ga
ed:
	gc = 0
	if gc <= L {
		goto ee
	}
	ab = gc
ef:
	mG = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	ch = base.I32_extend16_s(f8)
	if ch&2 != 0 {
		goto eg
	}
	ci = mG
eh:
	if ci == 0 {
		goto ei
	}
	mH = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if ch < 0 {
		goto ej
	}
	ay = ch >> 5
ek:
	gd = 0
	if gd < ay {
		goto el
	}
	az = gd
em:
	mI = base.B2i32(ab < az)
	cj = base.B2i32(az < ab) - mI
	if ab < az {
		goto en
	}
	ck = az
eo:
	if ck <= 0 {
		aA = cj
		goto o
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	if ax&2 != 0 {
		goto ep
	}
	ge = mJ
eq:
	gf = f9<<1 + ge
	gg = ci + ay>>31&ay<<1
	if gf == gg {
		aA = cj
		goto o
	}
	gh = ck + 1
	cl = gf
	cm = gg
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(cl))))
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	if gi == gj {
		goto es
	}
	aA = int32(uint32(gi-gj)>>15) | 1
o:
	cn = base.I32_extend8_s(aA)
an:
	if cn|base.B2i32(999 < e) == 0 {
		goto et
	}
	co = *(*int32)(unsafe.Add(a, uint32(l2)))
	mK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	gp = base.I32_extend16_s(gn)
	if gp < 0 {
		goto eu
	}
	B = gp >> 5
ev:
	if co < B {
		goto ew
	}
	gq = B
ex:
	gr = 0
	if gr <= co {
		goto ey
	}
	cp = gr
ez:
	mL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if gn&2 != 0 {
		goto eA
	}
	aB = mL
eB:
	if B < 0 {
		goto eC
	}
	ac = cp
	gs = 3
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B <= ac {
		be = ac
		goto D
	}
	gt = 1
	aC = ac + gt
	mM = int32(*(*uint16)(unsafe.Add(a, uint32(aB+ac<<(uint(gt)%32)))))
	if mM&64512 != 55296 {
		bc = aC
		goto ao
	}
	if aC == B {
		bc = aC
		goto ao
	}
	mN = int32(*(*uint16)(unsafe.Add(a, uint32(aB+aC<<1))))
	if mN&64512 == 56320 {
		goto eE
	}
	gu = aC
eF:
	bc = gu
ao:
	gv = 1
	gw = gs - gv
	if gv < gw {
		ac = bc
		gs = gw
		goto eD
	}
	be = bc
D:
	mP = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if be != mP {
		ag = e
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	mQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cq = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cq < 0 {
		goto eG
	}
	cr = cq >> 5
eH:
	if uint32(cr) <= uint32(N) {
		O = 65535
		goto c
	}
	mR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cq&2 != 0 {
		goto eI
	}
	cs = mR
eJ:
	gC = cs + N<<1
	u = int32(*(*uint16)(unsafe.Add(a, uint32(gC))))
	if u&63488 != 55296 {
		O = u
		goto c
	}
	if u&1024 == 0 {
		goto eK
	}
	if N <= 0 {
		O = u
		goto c
	}
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(gC-2))))
	if gF&64512 != 55296 {
		O = u
		goto c
	}
	O = u + gF<<10 - 56613888
c:
	i = O
eL:
	if uint32(i) <= 55295 {
		goto eM
	}
	if uint32(i) <= 65535 {
		goto eN
	}
	if 1114111 < uint32(i) {
		bf = 4756
		goto E
	}
	mU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>10)&4194302)+uint32(_consts[50]))))
	mV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&126+mU<<1)+uint32(_consts[43]))))
	bf = i&31 + mV<<2
E:
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[43]))))
	if base.B2i32(mW&31 == 9) == 0 {
		ag = e
		goto h
	}
	mX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	gI = base.I32_extend16_s(gH)
	if gI < 0 {
		goto eO
	}
	C = gI >> 5
eP:
	if N < C {
		goto eQ
	}
	gJ = C
eR:
	gK = 0
	if gK <= N {
		goto eS
	}
	ct = gK
eT:
	mY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if gH&2 != 0 {
		goto eU
	}
	aE = mY
eV:
	if C < 0 {
		goto eW
	}
	ae = ct
	gL = 2
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C <= ae {
		P = ae
		goto F
	}
	gM = 1
	aF = ae + gM
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(aE+ae<<(uint(gM)%32)))))
	if mZ&64512 != 55296 {
		bg = aF
		goto ap
	}
	if aF == C {
		bg = aF
		goto ap
	}
	m0 = int32(*(*uint16)(unsafe.Add(a, uint32(aE+aF<<1))))
	if m0&64512 == 56320 {
		goto eY
	}
	gN = aF
eZ:
	bg = gN
ap:
	gO = 1
	gP = gL - gO
	if gO < gP {
		ae = bg
		gL = gP
		goto eX
	}
	P = bg
F:
	m2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cu = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cu < 0 {
		goto e0
	}
	cv = cu >> 5
e1:
	if uint32(cv) <= uint32(P) {
		Q = 65535
		goto d
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cu&2 != 0 {
		goto e2
	}
	cw = m3
e3:
	gV = cw + P<<1
	v = int32(*(*uint16)(unsafe.Add(a, uint32(gV))))
	if v&63488 != 55296 {
		Q = v
		goto d
	}
	if v&1024 == 0 {
		goto e4
	}
	if P <= 0 {
		Q = v
		goto d
	}
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(gV-2))))
	if gY&64512 != 55296 {
		Q = v
		goto d
	}
	Q = v + gY<<10 - 56613888
d:
	j = Q
e5:
	if uint32(j) <= 55295 {
		goto e6
	}
	if uint32(j) <= 65535 {
		goto e7
	}
	if 1114111 < uint32(j) {
		bi = 4756
		goto G
	}
	m6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>10)&4194302)+uint32(_consts[50]))))
	m7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>4)&126+m6<<1)+uint32(_consts[43]))))
	bi = j&31 + m7<<2
G:
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[43]))))
	if base.B2i32(m8&31 == 9) == 0 {
		ag = e
		goto h
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+352)))
	if m9 == 0 {
		ag = e
		goto h
	}
	na = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	g0 = 100
	g1 = base.I32_rem_s(na, g0)
	*(*uint8)(unsafe.Add(a, uint32(l7))) = uint8(base.B2i32(e == g1))
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if e < g1 {
		goto e8
	}
	g3 = 0
e9:
	nb = base.I32_rem_s(g2, int32(100))
	ag = g2 + e + g3 - nb
h:
	m.StepsLeft = b - 1
	Fn8970(m, l9, 17, ag)
	a = m.M
	b = m.StepsLeft
	nc = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = nc
	goto a
fa:
	bW = l0 + 156
	bX = c + 220
	an = int32(*(*int16)(unsafe.Add(a, uint32(bW)+4)))
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(bX)+4)))
	if fd&1 != 0 {
		goto fb
	}
	if an&1 != 0 {
		aq = 255
		goto p
	}
	lX = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if an < 0 {
		goto fc
	}
	F = an >> 5
fd:
	fe = F & (F >> 31)
	ff = F - fe
	if F < ff {
		goto fe
	}
	fg = ff
ff:
	fh = 0
	if fh <= F {
		goto fg
	}
	W = fh
fh:
	lY = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	bY = base.I32_extend16_s(fd)
	if bY&2 != 0 {
		goto fi
	}
	bZ = lY
fj:
	if bZ == 0 {
		goto fk
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if bY < 0 {
		goto fl
	}
	ao = bY >> 5
fm:
	fi = 0
	if fi < ao {
		goto fn
	}
	ap = fi
fo:
	ma = base.B2i32(W < ap)
	b0 = base.B2i32(ap < W) - ma
	if W < ap {
		goto fp
	}
	b1 = ap
fq:
	if b1 <= 0 {
		aq = b0
		goto p
	}
	mb = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	if an&2 != 0 {
		goto fr
	}
	fj = mb
fs:
	fk = fe<<1 + fj
	fl = bZ + ao>>31&ao<<1
	if fk == fl {
		aq = b0
		goto p
	}
	fm = b1 + 1
	b2 = fk
	b3 = fl
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(b2))))
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(b3))))
	if fn == fo {
		goto fu
	}
	aq = int32(uint32(fn-fo)>>15) | 1
p:
	b4 = base.I32_extend8_s(aq)
aq:
	if b4|base.B2i32(999 < e) == 0 {
		goto fv
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	mc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	ft = base.I32_extend16_s(fs)
	if ft < 0 {
		goto fw
	}
	z = ft >> 5
fx:
	if b5 < z {
		goto fy
	}
	fu = z
fz:
	fv = 0
	if fv <= b5 {
		goto fA
	}
	b6 = fv
fB:
	md = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if fs&2 != 0 {
		goto fC
	}
	ar = md
fD:
	if z < 0 {
		goto fE
	}
	X = b6
	fw = 3
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z <= X {
		a7 = X
		goto H
	}
	fx = 1
	as = X + fx
	me = int32(*(*uint16)(unsafe.Add(a, uint32(ar+X<<(uint(fx)%32)))))
	if me&64512 != 55296 {
		a5 = as
		goto ar
	}
	if as == z {
		a5 = as
		goto ar
	}
	mf = int32(*(*uint16)(unsafe.Add(a, uint32(ar+as<<1))))
	if mf&64512 == 56320 {
		goto fG
	}
	fy = as
fH:
	a5 = fy
ar:
	fz = 1
	fA = fw - fz
	if fz < fA {
		X = a5
		fw = fA
		goto fF
	}
	a7 = a5
H:
	mh = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if bQ|base.B2i32(a7 != mh) != 0 {
		K = e
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	mi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if b7 < 0 {
		goto fI
	}
	b8 = b7 >> 5
fJ:
	if uint32(b8) <= uint32(G) {
		H = 65535
		goto e
	}
	mj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if b7&2 != 0 {
		goto fK
	}
	b9 = mj
fL:
	fG = b9 + G<<1
	s = int32(*(*uint16)(unsafe.Add(a, uint32(fG))))
	if s&63488 != 55296 {
		H = s
		goto e
	}
	if s&1024 == 0 {
		goto fM
	}
	if G <= 0 {
		H = s
		goto e
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(fG-2))))
	if fJ&64512 != 55296 {
		H = s
		goto e
	}
	H = s + fJ<<10 - 56613888
e:
	g = H
fN:
	if uint32(g) <= 55295 {
		goto fO
	}
	if uint32(g) <= 65535 {
		goto fP
	}
	if 1114111 < uint32(g) {
		a8 = 4756
		goto I
	}
	mm = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>10)&4194302)+uint32(_consts[50]))))
	mn = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&126+mm<<1)+uint32(_consts[43]))))
	a8 = g&31 + mn<<2
I:
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(a8<<1)+uint32(_consts[43]))))
	if base.B2i32(mo&31 == 9) == 0 {
		K = e
		goto i
	}
	mp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	fM = base.I32_extend16_s(fL)
	if fM < 0 {
		goto fQ
	}
	A = fM >> 5
fR:
	if G < A {
		goto fS
	}
	fN = A
fT:
	fO = 0
	if fO <= G {
		goto fU
	}
	ca = fO
fV:
	mq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if fL&2 != 0 {
		goto fW
	}
	au = mq
fX:
	if A < 0 {
		goto fY
	}
	Z = ca
	fP = 2
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A <= Z {
		I = Z
		goto J
	}
	fQ = 1
	av = Z + fQ
	mr = int32(*(*uint16)(unsafe.Add(a, uint32(au+Z<<(uint(fQ)%32)))))
	if mr&64512 != 55296 {
		a9 = av
		goto as
	}
	if av == A {
		a9 = av
		goto as
	}
	ms = int32(*(*uint16)(unsafe.Add(a, uint32(au+av<<1))))
	if ms&64512 == 56320 {
		goto f0
	}
	fR = av
f1:
	a9 = fR
as:
	fS = 1
	fT = fP - fS
	if fS < fT {
		Z = a9
		fP = fT
		goto fZ
	}
	I = a9
J:
	mu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cb = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cb < 0 {
		goto f2
	}
	cc = cb >> 5
f3:
	if uint32(cc) <= uint32(I) {
		J = 65535
		goto f
	}
	mv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cb&2 != 0 {
		goto f4
	}
	cd = mv
f5:
	fZ = cd + I<<1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(fZ))))
	if t&63488 != 55296 {
		J = t
		goto f
	}
	if t&1024 == 0 {
		goto f6
	}
	if I <= 0 {
		J = t
		goto f
	}
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(fZ-2))))
	if f2&64512 != 55296 {
		J = t
		goto f
	}
	J = t + f2<<10 - 56613888
f:
	h = J
f7:
	if uint32(h) <= 55295 {
		goto f8
	}
	if uint32(h) <= 65535 {
		goto f9
	}
	if 1114111 < uint32(h) {
		bb = 4756
		goto K
	}
	my = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>10)&4194302)+uint32(_consts[50]))))
	mz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&126+my<<1)+uint32(_consts[43]))))
	bb = h&31 + mz<<2
K:
	mA = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[43]))))
	if base.B2i32(base.B2i32(mA&31 == 9) == 0)|base.B2i32(2 < l4) != 0 {
		K = e
		goto i
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+352)))
	if mB == 0 {
		K = e
		goto i
	}
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	f4 = 100
	f5 = base.I32_rem_s(mC, f4)
	*(*uint8)(unsafe.Add(a, uint32(l7))) = uint8(base.B2i32(e == f5))
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if e < f5 {
		goto ga
	}
	f7 = 0
gb:
	mD = base.I32_rem_s(f6, int32(100))
	K = f6 + e + f7 - mD
i:
	m.StepsLeft = b - 1
	Fn8970(m, l9, 1, K)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 <= ce {
		goto gc
	}
gd:
	mE = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = mE
	goto a
bt:
	if bQ != 0 {
		goto ge
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	lT = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch l4 - 4 {
	case 0:
		goto gf
	case 1:
		bT = 20
		bU = 24
		goto at
	default:
	}
	bT = 4
	bU = 8
at:
	bV = 0
	lU = *(*int32)(unsafe.Add(a, uint32(fb+bT)))
	lV = *(*int32)(unsafe.Add(a, uint32(fb+bU)))
	m.StepsLeft = b - 1
	fc = Fn10487(m, l1, lT, bV, lU, lV, bV, l9)
	a = m.M
	b = m.StepsLeft
	lW = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = fc - base.B2i32(fc == bV-lW)
	goto a
T:
	if p != 0 {
		goto gg
	}
	switch n - 1 {
	case 0:
		goto fa
	case 1:
		goto al
	default:
		goto b
	case 3:
		goto dV
	case 4:
		hs = e
		goto ai
	case 7:
		goto dO
	case 8:
		goto w
	case 13:
		goto U
	case 14:
		goto do
	case 15:
		iM = e
		goto af
	case 16:
		goto V
	case 17:
		goto d8
	}
bv:
	if uint32(e) < 25 {
		goto T
	}
	lP = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = 0 - lP
	goto a
gg:
	lQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = 0 - lQ
	goto a
ge:
	if p == 0 {
		m.StepsLeft = b - 1
		Fn8970(m, l9, 0, e)
		a = m.M
		b = m.StepsLeft
		lS = *(*int32)(unsafe.Add(a, uint32(c)+356))
		d = lS
		goto a
	}
	lR = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = 0 - lR
	goto a
gf:
	bT = 12
	bU = 16
	goto at
fb:
	b4 = base.I32_extend8_s((an ^ -1) & 1)
	goto aq
fc:
	F = lX
	goto fd
fe:
	fg = F
	goto ff
fg:
	W = fg
	goto fh
fi:
	bZ = c + 226
	goto fj
fk:
	b4 = base.I32_extend8_s(base.B2i32(W != 0))
	goto aq
fl:
	ao = lZ
	goto fm
fn:
	ap = ao
	goto fo
fp:
	b1 = W
	goto fq
fr:
	fj = l0 + 162
	goto fs
fu:
	fp = 2
	fq = 1
	fr = fm - fq
	if fq < fr {
		fm = fr
		b2 = b2 + fp
		b3 = b3 + fp
		goto ft
	}
	aq = b0
	goto p
fv:
	K = e + 5000
	goto i
fw:
	z = mc
	goto fx
fy:
	fu = b5
	goto fz
fA:
	b6 = fu
	goto fB
fC:
	ar = l1 + 6
	goto fD
fE:
	Y = b6
	fB = 3
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(ar+Y<<1))))
	if base.B2i32(fC == 0)&base.B2i32(z <= Y) != 0 {
		a7 = Y
		goto H
	}
	at = Y + 1
	if fC&64512 != 55296 {
		a6 = at
		goto au
	}
	if at == z {
		a6 = at
		goto au
	}
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(ar+at<<1))))
	if mg&64512 == 56320 {
		goto gi
	}
	fD = at
gj:
	a6 = fD
au:
	fE = 1
	fF = fB - fE
	if fE < fF {
		Y = a6
		fB = fF
		goto gh
	}
	a7 = a6
	goto H
fG:
	fy = X + 2
	goto fH
gi:
	fD = Y + 2
	goto gj
fI:
	b8 = mi
	goto fJ
fK:
	b9 = l1 + 6
	goto fL
fM:
	fH = G + 1
	if fH == b8 {
		H = s
		goto e
	}
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(b9+fH<<1))))
	if fI&64512 != 56320 {
		H = s
		goto e
	}
	g = s<<10 + fI - 56613888
	goto fN
fO:
	mk = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454)+uint32(_consts[43]))))
	a8 = g&31 + mk<<2
	goto I
fP:
	if uint32(g) < 56320 {
		goto gk
	}
	fK = 0
gl:
	ml = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454+fK)+uint32(_consts[43]))))
	a8 = g&31 + ml<<2
	goto I
gk:
	fK = 640
	goto gl
fQ:
	A = mp
	goto fR
fS:
	fN = G
	goto fT
fU:
	ca = fN
	goto fV
fW:
	au = l1 + 6
	goto fX
fY:
	aa = ca
	fU = 2
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(au+aa<<1))))
	if base.B2i32(fV == 0)&base.B2i32(A <= aa) != 0 {
		I = aa
		goto J
	}
	aw = aa + 1
	if fV&64512 != 55296 {
		ba = aw
		goto av
	}
	if aw == A {
		ba = aw
		goto av
	}
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(au+aw<<1))))
	if mt&64512 == 56320 {
		goto gn
	}
	fW = aw
gp:
	ba = fW
av:
	fX = 1
	fY = fU - fX
	if fX < fY {
		aa = ba
		fU = fY
		goto gm
	}
	I = ba
	goto J
f0:
	fR = Z + 2
	goto f1
gn:
	fW = aa + 2
	goto gp
f2:
	cc = mu
	goto f3
f4:
	cd = l1 + 6
	goto f5
f6:
	f0 = I + 1
	if f0 == cc {
		J = t
		goto f
	}
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(cd+f0<<1))))
	if f1&64512 != 56320 {
		J = t
		goto f
	}
	h = t<<10 + f1 - 56613888
	goto f7
f8:
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454)+uint32(_consts[43]))))
	bb = h&31 + mw<<2
	goto K
f9:
	if uint32(h) < 56320 {
		goto gq
	}
	f3 = 0
gr:
	mx = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454+f3)+uint32(_consts[43]))))
	bb = h&31 + mx<<2
	goto K
gq:
	f3 = 640
	goto gr
ga:
	f7 = f4
	goto gb
gc:
	d6 = 12
	d7 = base.I64_rem_s(base.I64_extend_i32_s(K)*d6+17, int64(19))
	if d7 < 0 {
		goto gs
	}
	d8 = d6
gt:
	m.StepsLeft = b - 1
	Fn8970(m, l9, 2, ce-(base.B2i32(uint32(ce) < 6)|base.B2i32(d8 <= d7)))
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l8))) = -1
	goto gd
gs:
	d8 = -7
	goto gt
d9:
	cn = base.I32_extend8_s((ax ^ -1) & 1)
	goto an
ea:
	L = mF
	goto eb
ec:
	gb = L
	goto ed
ee:
	ab = gb
	goto ef
eg:
	ci = c + 226
	goto eh
ei:
	cn = base.I32_extend8_s(base.B2i32(ab != 0))
	goto an
ej:
	ay = mH
	goto ek
el:
	az = ay
	goto em
en:
	ck = ab
	goto eo
ep:
	ge = l0 + 162
	goto eq
es:
	gk = 2
	gl = 1
	gm = gh - gl
	if gl < gm {
		gh = gm
		cl = cl + gk
		cm = cm + gk
		goto er
	}
	aA = cj
	goto o
et:
	ag = e + 5000
	goto h
eu:
	B = mK
	goto ev
ew:
	gq = co
	goto ex
ey:
	cp = gq
	goto ez
eA:
	aB = l1 + 6
	goto eB
eC:
	ad = cp
	gx = 3
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(aB+ad<<1))))
	if base.B2i32(gy == 0)&base.B2i32(B <= ad) != 0 {
		be = ad
		goto D
	}
	aD = ad + 1
	if gy&64512 != 55296 {
		bd = aD
		goto aw
	}
	if aD == B {
		bd = aD
		goto aw
	}
	mO = int32(*(*uint16)(unsafe.Add(a, uint32(aB+aD<<1))))
	if mO&64512 == 56320 {
		goto gv
	}
	gz = aD
gw:
	bd = gz
aw:
	gA = 1
	gB = gx - gA
	if gA < gB {
		ad = bd
		gx = gB
		goto gu
	}
	be = bd
	goto D
eE:
	gu = ac + 2
	goto eF
gv:
	gz = ad + 2
	goto gw
eG:
	cr = mQ
	goto eH
eI:
	cs = l1 + 6
	goto eJ
eK:
	gD = N + 1
	if gD == cr {
		O = u
		goto c
	}
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(cs+gD<<1))))
	if gE&64512 != 56320 {
		O = u
		goto c
	}
	i = u<<10 + gE - 56613888
	goto eL
eM:
	mS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&268435454)+uint32(_consts[43]))))
	bf = i&31 + mS<<2
	goto E
eN:
	if uint32(i) < 56320 {
		goto gx
	}
	gG = 0
gy:
	mT = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&268435454+gG)+uint32(_consts[43]))))
	bf = i&31 + mT<<2
	goto E
gx:
	gG = 640
	goto gy
eO:
	C = mX
	goto eP
eQ:
	gJ = N
	goto eR
eS:
	ct = gJ
	goto eT
eU:
	aE = l1 + 6
	goto eV
eW:
	af = ct
	gQ = 2
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(aE+af<<1))))
	if base.B2i32(gR == 0)&base.B2i32(C <= af) != 0 {
		P = af
		goto F
	}
	aG = af + 1
	if gR&64512 != 55296 {
		bh = aG
		goto ax
	}
	if aG == C {
		bh = aG
		goto ax
	}
	m1 = int32(*(*uint16)(unsafe.Add(a, uint32(aE+aG<<1))))
	if m1&64512 == 56320 {
		goto gA
	}
	gS = aG
gB:
	bh = gS
ax:
	gT = 1
	gU = gQ - gT
	if gT < gU {
		af = bh
		gQ = gU
		goto gz
	}
	P = bh
	goto F
eY:
	gN = ae + 2
	goto eZ
gA:
	gS = af + 2
	goto gB
e0:
	cv = m2
	goto e1
e2:
	cw = l1 + 6
	goto e3
e4:
	gW = P + 1
	if gW == cv {
		Q = v
		goto d
	}
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(cw+gW<<1))))
	if gX&64512 != 56320 {
		Q = v
		goto d
	}
	j = v<<10 + gX - 56613888
	goto e5
e6:
	m4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>4)&268435454)+uint32(_consts[43]))))
	bi = j&31 + m4<<2
	goto G
e7:
	if uint32(j) < 56320 {
		goto gC
	}
	gZ = 0
gD:
	m5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>4)&268435454+gZ)+uint32(_consts[43]))))
	bi = j&31 + m5<<2
	goto G
gC:
	gZ = 640
	goto gD
e8:
	g3 = g0
	goto e9
d4:
	nd = *(*int32)(unsafe.Add(a, uint32(l2)))
	ne = *(*int32)(unsafe.Add(a, uint32(g4)+288))
	g6 = 0
	m.StepsLeft = b - 1
	g7 = Fn10487(m, l1, nd, 1, g5, ne, g6, l9)
	a = m.M
	b = m.StepsLeft
	if g6 < g7 {
		d = g7
		goto a
	}
	goto d5
am:
	nl = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = 0 - nl
	goto a
d6:
	ni = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+288))
	if e <= nj {
		goto am
	}
	goto d7
d3:
	np = int32(*(*uint8)(unsafe.Add(a, uint32(l9)+101)))
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(l9)+140)))
	if np|nq&8 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l8))) = e
		nt = *(*int32)(unsafe.Add(a, uint32(c)+356))
		d = nt
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	nr = Fn8968(m, l9, 1, c+16)
	a = m.M
	b = m.StepsLeft
	d9 = 12
	ea = base.I64_rem_s(base.I64_extend_i32_s(nr)*d9+17, int64(19))
	if ea < 0 {
		goto gE
	}
	eb = d9
gF:
	m.StepsLeft = b - 1
	Fn8970(m, l9, 2, e-(base.B2i32(e < 6)|base.B2i32(eb <= ea)))
	a = m.M
	b = m.StepsLeft
	ns = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = ns
	goto a
gE:
	eb = -7
	goto gF
C:
	n4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	n5 = *(*int32)(unsafe.Add(a, uint32(cC+hq)))
	n6 = *(*int32)(unsafe.Add(a, uint32(hq+cE)))
	m.StepsLeft = b - 1
	cF = Fn10487(m, l1, n4, 2, n5, n6, cD, l9)
	a = m.M
	b = m.StepsLeft
	if 0 < cF {
		d = cF
		goto a
	}
	cG = cF
	goto ak
ay:
	bm = 0
	hi = 3
	nN = *(*int32)(unsafe.Add(a, uint32(l0)))
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+112))
	m.StepsLeft = b - 1
	nP = m.T0[nO].(func(*base.Module, int32, int32, int32) int32)(m, l0, hi, c+364)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(nP == bm)|base.B2i32(1 < uint32(l4-hi)) != 0 {
		bn = bm
		goto L
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	nQ = *(*int32)(unsafe.Add(a, uint32(aJ)+276))
	if nQ != 0 {
		bn = bm
		goto L
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aJ)+56))
	nR = *(*int32)(unsafe.Add(a, uint32(aJ)+64))
	if hj != nR {
		bn = bm
		goto L
	}
	nS = *(*int32)(unsafe.Add(a, uint32(l2)))
	nT = *(*int32)(unsafe.Add(a, uint32(aJ)+52))
	nU = *(*int32)(unsafe.Add(a, uint32(aJ)+60))
	m.StepsLeft = b - 1
	cA = Fn10488(m, l1, nS, nT, nU, hj, l9)
	a = m.M
	b = m.StepsLeft
	if 0 < cA {
		d = cA
		goto a
	}
	bn = cA
L:
	nV = *(*int32)(unsafe.Add(a, uint32(l0)))
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+112))
	m.StepsLeft = b - 1
	nX = m.T0[nW].(func(*base.Module, int32, int32, int32) int32)(m, l0, 3, c+364)
	a = m.M
	b = m.StepsLeft
	hk = 0
	if base.B2i32(nX == hk)&base.B2i32(l4 != 4) == hk {
		goto gG
	}
	hm = bn
gH:
	hn = 64
	ho = 60
	hp = 3
	n1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+112))
	m.StepsLeft = b - 1
	n3 = m.T0[n2].(func(*base.Module, int32, int32, int32) int32)(m, l0, hp, c+364)
	a = m.M
	b = m.StepsLeft
	if l4 == hp {
		goto gI
	}
	if n3 == 0 {
		cG = hm
		goto ak
	}
	cC = ho
	cD = cz
	cE = hn
	goto C
dZ:
	cz = aH + 256
	hh = aH + 192
	goto ay
aj:
	bj = 0
	if l3 != 77 {
		cz = bj
		hh = bj
		goto ay
	}
	g9 = bj
	ha = bj
	goto d0
d1:
	nH = *(*int32)(unsafe.Add(a, uint32(l2)))
	he = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	nI = *(*int32)(unsafe.Add(a, uint32(he)+28))
	nJ = *(*int32)(unsafe.Add(a, uint32(he)+32))
	m.StepsLeft = b - 1
	cy = Fn10487(m, l1, nH, 2, nI, nJ, ha, l9)
	a = m.M
	b = m.StepsLeft
	if 0 < cy {
		d = cy
		goto a
	}
	hf = cy
	goto d2
gG:
	nY = *(*int32)(unsafe.Add(a, uint32(l2)))
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	nZ = *(*int32)(unsafe.Add(a, uint32(hl)+52))
	n0 = *(*int32)(unsafe.Add(a, uint32(hl)+56))
	m.StepsLeft = b - 1
	cB = Fn10487(m, l1, nY, 2, nZ, n0, hh, l9)
	a = m.M
	b = m.StepsLeft
	if 0 < cB {
		d = cB
		goto a
	}
	hm = cB
	goto gH
gI:
	cC = ho
	cD = cz
	cE = hn
	goto C
dW:
	hr = e
	goto dX
dP:
	oe = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if hv&2 != 0 {
		goto gJ
	}
	cH = oe
gK:
	of = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hw = base.I32_extend16_s(hv)
	if hw < 0 {
		goto gL
	}
	cI = hw >> 5
gM:
	hx = ht
	ah = hu
gN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cI) <= uint32(ah) {
		aK = 65535
		cK = 0
		goto M
	}
	hy = cH + ah<<1
	q = int32(*(*uint16)(unsafe.Add(a, uint32(hy))))
	if q&63488 == 55296 {
		goto gO
	}
	if 55295 < uint32(q) {
		goto j
	}
	oi = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&4094)+uint32(_consts[43]))))
	bo = q
	bp = q&31 + oi<<2
N:
	hD = 1
	ok = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<(uint(hD)%32))+uint32(_consts[43]))))
	hE = hx + base.B2i32(ok&31 == 9)
	if uint32(bo) < 65536 {
		goto gP
	}
	hF = 2
gQ:
	hG = hF + ah
	if hG < a4 {
		hx = hE
		ah = hG
		goto gN
	}
	w = hE
	goto dQ
gJ:
	cH = l1 + 6
	goto gK
gL:
	cI = of
	goto gM
M:
	oj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aK)>>4)&268435454+cK<<1)+uint32(_consts[43]))))
	bo = aK
	bp = aK&31 + oj<<2
	goto N
j:
	if uint32(q) < 56320 {
		goto gR
	}
	hC = 0
gS:
	aK = q
	cK = hC
	goto M
gO:
	if q&1024 == 0 {
		goto gT
	}
	if ah <= 0 {
		goto j
	}
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(hy-2))))
	if hB&64512 != 55296 {
		goto j
	}
	cJ = q + hB<<10 - 56613888
	if uint32(cJ) < 65536 {
		aK = cJ
		cK = 0
		goto M
	}
	R = cJ
gU:
	if 1114111 < uint32(R) {
		bo = R
		bp = 4756
		goto N
	}
	og = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(R)>>10)&4194302)+uint32(_consts[50]))))
	oh = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(R)>>4)&126+og<<1)+uint32(_consts[43]))))
	bo = R
	bp = R&31 + oh<<2
	goto N
gT:
	hz = ah + 1
	if hz == cI {
		goto j
	}
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(cH+hz<<1))))
	if hA&64512 != 56320 {
		goto j
	}
	R = q<<10 + hA - 56613888
	goto gU
gR:
	hC = 320
	goto gS
gP:
	hF = hD
	goto gQ
dR:
	hH = (3 - w) & 7
	if hH == 0 {
		goto gV
	}
	hI = w
	hJ = e
	hK = hH
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = 1
	hM = hI + hL
	hN = hJ * 10
	hO = hK - hL
	if hO != 0 {
		hI = hM
		hJ = hN
		hK = hO
		goto gW
	}
	hP = hM
	cL = hN
gX:
	if uint32(w+4) < 7 {
		cP = cL
		goto ah
	}
	hQ = hP - 3
	hR = cL
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = hR * 100000000
	hT = hQ + 8
	if hT != 0 {
		hQ = hT
		hR = hS
		goto gY
	}
	cP = hS
	goto ah
gV:
	hP = w
	cL = e
	goto gX
dS:
	hX = hU & -8
	hY = cM
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = hY * 100000000
	hZ = hX - 8
	if hZ != 0 {
		hX = hZ
		hY = cN
		goto gZ
	}
	if hW == 0 {
		cO = cN
		goto ag
	}
	h0 = cN
	goto dT
dF:
	h5 = 0
	if oq == h5 {
		h8 = h5
		goto dH
	}
	goto dG
dI:
	ox = *(*int32)(unsafe.Add(a, uint32(l2)))
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	oy = *(*int32)(unsafe.Add(a, uint32(ib)+84))
	oz = *(*int32)(unsafe.Add(a, uint32(ib)+88))
	ic = 0
	m.StepsLeft = b - 1
	cR = Fn10487(m, l1, ox, 7, oy, oz, ic, l9)
	a = m.M
	b = m.StepsLeft
	if ic < cR {
		d = cR
		goto a
	}
	id = cR
	goto dJ
dK:
	oD = *(*int32)(unsafe.Add(a, uint32(l2)))
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	oE = *(*int32)(unsafe.Add(a, uint32(ig)+92))
	oF = *(*int32)(unsafe.Add(a, uint32(ig)+96))
	ih = 0
	m.StepsLeft = b - 1
	cS = Fn10487(m, l1, oD, 7, oE, oF, ih, l9)
	a = m.M
	b = m.StepsLeft
	if ih < cS {
		d = cS
		goto a
	}
	ii = cS
	goto dL
dM:
	oJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	oK = *(*int32)(unsafe.Add(a, uint32(ik)+100))
	oL = *(*int32)(unsafe.Add(a, uint32(ik)+104))
	il = 0
	m.StepsLeft = b - 1
	cT = Fn10487(m, l1, oJ, 7, oK, oL, il, l9)
	a = m.M
	b = m.StepsLeft
	if il < cT {
		d = cT
		goto a
	}
	cU = cT
	goto dN
dx:
	m.StepsLeft = b - 1
	Fn8970(m, l9, 18, e)
	a = m.M
	b = m.StepsLeft
	oP = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = oP
	goto a
dy:
	im = 0
	if oS == im {
		ip = im
		goto dA
	}
	goto dz
dB:
	oZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	is = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	o0 = *(*int32)(unsafe.Add(a, uint32(is)+116))
	o1 = *(*int32)(unsafe.Add(a, uint32(is)+120))
	it = 0
	m.StepsLeft = b - 1
	cW = Fn10487(m, l1, oZ, 7, o0, o1, it, l9)
	a = m.M
	b = m.StepsLeft
	if it < cW {
		d = cW
		goto a
	}
	iu = cW
	goto dC
dD:
	o5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	iw = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	o6 = *(*int32)(unsafe.Add(a, uint32(iw)+124))
	o7 = *(*int32)(unsafe.Add(a, uint32(iw)+128))
	ix = 0
	m.StepsLeft = b - 1
	cX = Fn10487(m, l1, o5, 7, o6, o7, ix, l9)
	a = m.M
	b = m.StepsLeft
	if ix < cX {
		d = cX
		goto a
	}
	iy = cX
	goto dE
dr:
	pe = *(*int32)(unsafe.Add(a, uint32(l2)))
	iA = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	pf = *(*int32)(unsafe.Add(a, uint32(iA)+148))
	pg = *(*int32)(unsafe.Add(a, uint32(iA)+152))
	iB = 0
	m.StepsLeft = b - 1
	iC = Fn10487(m, l1, pe, 9, pf, pg, iB, l9)
	a = m.M
	b = m.StepsLeft
	if iB < iC {
		d = iC
		goto a
	}
	goto ds
dt:
	pk = *(*int32)(unsafe.Add(a, uint32(l2)))
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	pl = *(*int32)(unsafe.Add(a, uint32(iE)+140))
	pm = *(*int32)(unsafe.Add(a, uint32(iE)+144))
	iF = 0
	m.StepsLeft = b - 1
	iG = Fn10487(m, l1, pk, 9, pl, pm, iF, l9)
	a = m.M
	b = m.StepsLeft
	if iF < iG {
		d = iG
		goto a
	}
	goto du
dv:
	pq = *(*int32)(unsafe.Add(a, uint32(l2)))
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	pr = *(*int32)(unsafe.Add(a, uint32(iI)+156))
	ps = *(*int32)(unsafe.Add(a, uint32(iI)+160))
	iJ = 0
	m.StepsLeft = b - 1
	iK = Fn10487(m, l1, pq, 9, pr, ps, iJ, l9)
	a = m.M
	b = m.StepsLeft
	if iJ < iK {
		d = iK
		goto a
	}
	goto dw
dp:
	iL = e
	goto dq
dg:
	iN = 3
	m.StepsLeft = b - 1
	Fn8970(m, l9, 2, e*iN-iN)
	a = m.M
	b = m.StepsLeft
	py = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = py
	goto a
dh:
	iO = 0
	if pB == iO {
		iQ = iO
		goto dj
	}
	goto di
dk:
	pI = *(*int32)(unsafe.Add(a, uint32(l2)))
	iT = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	pJ = *(*int32)(unsafe.Add(a, uint32(iT)+236))
	pK = *(*int32)(unsafe.Add(a, uint32(iT)+240))
	m.StepsLeft = b - 1
	cZ = Fn10489(m, l1, pI, pJ, pK, l9)
	a = m.M
	b = m.StepsLeft
	if 0 < cZ {
		d = cZ
		goto a
	}
	iU = cZ
	goto dl
dm:
	pO = *(*int32)(unsafe.Add(a, uint32(l2)))
	iW = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	pP = *(*int32)(unsafe.Add(a, uint32(iW)+244))
	pQ = *(*int32)(unsafe.Add(a, uint32(iW)+248))
	m.StepsLeft = b - 1
	c0 = Fn10489(m, l1, pO, pP, pQ, l9)
	a = m.M
	b = m.StepsLeft
	if 0 < c0 {
		d = c0
		goto a
	}
	iX = c0
	goto dn
c8:
	iZ = 3
	m.StepsLeft = b - 1
	Fn8970(m, l9, 2, e*iZ-iZ)
	a = m.M
	b = m.StepsLeft
	pY = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = pY
	goto a
c9:
	i0 = 0
	if p1 == i0 {
		i2 = i0
		goto db
	}
	goto da
dc:
	p8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	p9 = *(*int32)(unsafe.Add(a, uint32(i5)+260))
	qa = *(*int32)(unsafe.Add(a, uint32(i5)+264))
	m.StepsLeft = b - 1
	c2 = Fn10489(m, l1, p8, p9, qa, l9)
	a = m.M
	b = m.StepsLeft
	if 0 < c2 {
		d = c2
		goto a
	}
	i6 = c2
	goto dd
de:
	qe = *(*int32)(unsafe.Add(a, uint32(l2)))
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	qf = *(*int32)(unsafe.Add(a, uint32(i8)+268))
	qg = *(*int32)(unsafe.Add(a, uint32(i8)+272))
	m.StepsLeft = b - 1
	c3 = Fn10489(m, l1, qe, qf, qg, l9)
	a = m.M
	b = m.StepsLeft
	if 0 < c3 {
		d = c3
		goto a
	}
	i9 = c3
	goto df
ae:
	qx = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = 0 - qx
	goto a
c4:
	jc = jb
	goto c5
c6:
	qs = *(*int32)(unsafe.Add(a, uint32(c5)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+4))
	m.StepsLeft = b - 1
	m.T0[qt].(func(*base.Module, int32))(m, c5)
	a = m.M
	b = m.StepsLeft
	goto c7
ad:
	qH = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = 0 - qH
	goto a
cY:
	jf = 15
	goto cZ
c0:
	jg = 12
	goto c1
c2:
	qC = *(*int32)(unsafe.Add(a, uint32(c7)))
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+4))
	m.StepsLeft = b - 1
	m.T0[qD].(func(*base.Module, int32))(m, c7)
	a = m.M
	b = m.StepsLeft
	goto c3
ac:
	qR = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = 0 - qR
	goto a
cU:
	ji = 2
	goto cV
cW:
	qM = *(*int32)(unsafe.Add(a, uint32(c9)))
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+4))
	m.StepsLeft = b - 1
	m.T0[qN].(func(*base.Module, int32))(m, c9)
	a = m.M
	b = m.StepsLeft
	goto cX
cQ:
	qS = *(*int32)(unsafe.Add(a, uint32(jk<<2)+uint32(_consts[62])))
	jl = qS
	goto cR
ab:
	q2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = 0 - q2
	goto a
cS:
	qX = *(*int32)(unsafe.Add(a, uint32(db)))
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+4))
	m.StepsLeft = b - 1
	m.T0[qY].(func(*base.Module, int32))(m, db)
	a = m.M
	b = m.StepsLeft
	goto cT
aa:
	rc = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = 0 - rc
	goto a
cM:
	jn = 6
	goto cN
cO:
	q7 = *(*int32)(unsafe.Add(a, uint32(dd)))
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+4))
	m.StepsLeft = b - 1
	m.T0[q8].(func(*base.Module, int32))(m, dd)
	a = m.M
	b = m.StepsLeft
	goto cP
cI:
	rd = *(*int32)(unsafe.Add(a, uint32(jp<<2)+uint32(_consts[63])))
	jq = rd
	goto cJ
Z:
	rn = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = 0 - rn
	goto a
cK:
	ri = *(*int32)(unsafe.Add(a, uint32(df)))
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+4))
	m.StepsLeft = b - 1
	m.T0[rj].(func(*base.Module, int32))(m, df)
	a = m.M
	b = m.StepsLeft
	goto cL
cE:
	ro = *(*int32)(unsafe.Add(a, uint32(js<<2)+uint32(_consts[64])))
	jt = ro
	goto cF
Y:
	ry = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = 0 - ry
	goto a
cG:
	rt = *(*int32)(unsafe.Add(a, uint32(dh)))
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+4))
	m.StepsLeft = b - 1
	m.T0[ru].(func(*base.Module, int32))(m, dh)
	a = m.M
	b = m.StepsLeft
	goto cH
b6:
	T = rA
	goto b7
b8:
	jy = T
	goto b9
ca:
	ai = jy
	goto cb
cc:
	jI = base.I32_extend8_s(base.B2i32(ai != 0))
	goto cj
cd:
	dn = ai
	goto ce
cf:
	jA = f + 6
	goto cg
ci:
	jF = 2
	jG = 1
	jH = jC - jG
	if jG < jH {
		jC = jH
		do = do + jF
		dp = dp + jF
		goto ch
	}
	aL = dm
	goto m
ck:
	rE = 58
	rF = m.G0
	bq = rF - 16
	m.G0 = bq
	*(*uint16)(unsafe.Add(a, uint32(bq)+14)) = uint16(rE)
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	if jJ&1 != 0 {
		goto g0
	}
	rH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	jK = base.I32_extend16_s(jJ)
	if jK < 0 {
		goto g1
	}
	jL = jK >> 5
g2:
	jM = jL
g3:
	m.StepsLeft = b - 1
	rI = Fn8759(m, r, 0, jM, bq+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = bq + 16
	br = 2
	aM = al
	goto cl
g0:
	rG = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(rG)
	jM = 0
	goto g3
g1:
	jL = rH
	goto g2
cm:
	U = rM
	goto cn
co:
	jQ = U
	goto cp
cq:
	aj = jQ
	goto cr
cs:
	j0 = base.I32_extend8_s(base.B2i32(aj != 0))
	goto cz
ct:
	dt = aj
	goto cu
cv:
	jS = f + 6
	goto cw
cy:
	jX = 2
	jY = 1
	jZ = jU - jY
	if jY < jZ {
		jU = jZ
		du = du + jX
		dv = dv + jX
		goto cx
	}
	aO = ds
	goto n
cA:
	rS = 2
	*(*uint16)(unsafe.Add(a, uint32(aM)+4)) = uint16(rS)
	j4 = 0
	goto cD
cB:
	j3 = rT
	goto cC
b0:
	dx = *(*int32)(unsafe.Add(a, uint32(l2)))
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+444))
	kj = 0
	dy = sd
	kk = -1
	aP = kj
	dz = kj
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bt = Fn10492(m, l1, dx, dy)
	a = m.M
	b = m.StepsLeft
	se = base.B2i32(aP < bt)
	if aP < bt {
		goto g5
	}
	dA = aP
g6:
	if aP < bt {
		goto g7
	}
	bu = kk
g8:
	kl = dz + 1
	if 2 != kl {
		dy = dy - -64
		kk = bu
		aP = dA
		dz = kl
		goto g4
	}
	if bu < 0 {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(l13))) = bu
	dB = dx + dA
ha:
	if 0 < dB {
		d = dB
		goto a
	}
	goto b1
g9:
	dB = 0 - dx
	goto ha
g5:
	dA = bt
	goto g6
g7:
	bu = dz
	goto g8
b2:
	dC = *(*int32)(unsafe.Add(a, uint32(l2)))
	si = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	sj = *(*int32)(unsafe.Add(a, uint32(si)+460))
	kn = 0
	dD = sj
	ko = -1
	aQ = kn
	dE = kn
hb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bv = Fn10492(m, l1, dC, dD)
	a = m.M
	b = m.StepsLeft
	sk = base.B2i32(aQ < bv)
	if aQ < bv {
		goto hc
	}
	dF = aQ
hd:
	if aQ < bv {
		goto he
	}
	bw = ko
hf:
	kp = dE + 1
	if 2 != kp {
		dD = dD - -64
		ko = bw
		aQ = dF
		dE = kp
		goto hb
	}
	if bw < 0 {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(l13))) = bw
	dG = dC + dF
hh:
	if 0 < dG {
		d = dG
		goto a
	}
	goto b3
hg:
	dG = 0 - dC
	goto hh
hc:
	dF = bv
	goto hd
he:
	bw = dE
	goto hf
b4:
	dH = *(*int32)(unsafe.Add(a, uint32(l2)))
	so = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	sp = *(*int32)(unsafe.Add(a, uint32(so)+452))
	kq = 0
	dI = sp
	kr = -1
	aR = kq
	dJ = kq
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bx = Fn10492(m, l1, dH, dI)
	a = m.M
	b = m.StepsLeft
	sq = base.B2i32(aR < bx)
	if aR < bx {
		goto hj
	}
	dK = aR
hk:
	if aR < bx {
		goto hl
	}
	by = kr
hm:
	ks = dJ + 1
	if 2 != ks {
		dI = dI - -64
		kr = by
		aR = dK
		dJ = ks
		goto hi
	}
	if by < 0 {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(l13))) = by
	dL = dH + dK
ho:
	if 0 < dL {
		d = dL
		goto a
	}
	goto b5
hn:
	dL = 0 - dH
	goto ho
hj:
	dK = bx
	goto hk
hl:
	by = dJ
	goto hm
bU:
	dM = *(*int32)(unsafe.Add(a, uint32(l2)))
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	sv = *(*int32)(unsafe.Add(a, uint32(kv)+444))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+448))
	dN = 0
	if kw <= dN {
		goto az
	}
	dO = sv
	kx = -1
	aS = dN
	dP = dN
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bz = Fn10492(m, l1, dM, dO)
	a = m.M
	b = m.StepsLeft
	sw = base.B2i32(aS < bz)
	if aS < bz {
		goto hq
	}
	dQ = aS
hr:
	if aS < bz {
		goto hs
	}
	bA = kx
ht:
	ky = dP + 1
	if kw != ky {
		dO = dO - -64
		kx = bA
		aS = dQ
		dP = ky
		goto hp
	}
	if bA < 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l13))) = bA
	dR = dM + dQ
hu:
	if 0 < dR {
		d = dR
		goto a
	}
	goto bV
az:
	dR = 0 - dM
	goto hu
hq:
	dQ = bz
	goto hr
hs:
	bA = dP
	goto ht
bW:
	dS = *(*int32)(unsafe.Add(a, uint32(l2)))
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	sA = *(*int32)(unsafe.Add(a, uint32(kA)+460))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+464))
	dT = 0
	if kB <= dT {
		goto aA
	}
	dU = sA
	kC = -1
	aT = dT
	dV = dT
hv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bB = Fn10492(m, l1, dS, dU)
	a = m.M
	b = m.StepsLeft
	sB = base.B2i32(aT < bB)
	if aT < bB {
		goto hw
	}
	dW = aT
hx:
	if aT < bB {
		goto hy
	}
	bC = kC
hz:
	kD = dV + 1
	if kB != kD {
		dU = dU - -64
		kC = bC
		aT = dW
		dV = kD
		goto hv
	}
	if bC < 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l13))) = bC
	dX = dS + dW
hA:
	if 0 < dX {
		d = dX
		goto a
	}
	goto bX
aA:
	dX = 0 - dS
	goto hA
hw:
	dW = bB
	goto hx
hy:
	bC = dV
	goto hz
bY:
	dY = *(*int32)(unsafe.Add(a, uint32(l2)))
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	sF = *(*int32)(unsafe.Add(a, uint32(kF)+452))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+456))
	dZ = 0
	if kG <= dZ {
		goto aB
	}
	d0 = sF
	kH = -1
	aU = dZ
	d1 = dZ
hB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bD = Fn10492(m, l1, dY, d0)
	a = m.M
	b = m.StepsLeft
	sG = base.B2i32(aU < bD)
	if aU < bD {
		goto hC
	}
	d2 = aU
hD:
	if aU < bD {
		goto hE
	}
	bE = kH
hF:
	kI = d1 + 1
	if kG != kI {
		d0 = d0 - -64
		kH = bE
		aU = d2
		d1 = kI
		goto hB
	}
	if bE < 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l13))) = bE
	d3 = dY + d2
hG:
	if 0 < d3 {
		d = d3
		goto a
	}
	goto bZ
aB:
	d3 = 0 - dY
	goto hG
hC:
	d2 = bD
	goto hD
hE:
	bE = d1
	goto hF
bK:
	kJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	kK = kJ + l4
	sJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kL = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if kL < 0 {
		goto hH
	}
	kM = kL >> 5
hI:
	if kM < kK {
		goto hJ
	}
	kN = c + 284
	sK = *(*int32)(unsafe.Add(a, uint32(l1)))
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+12))
	m.StepsLeft = b - 1
	m.T0[sL].(func(*base.Module, int32, int32, int32, int32))(m, l1, 0, kK, kN)
	a = m.M
	b = m.StepsLeft
	sM = *(*int32)(unsafe.Add(a, uint32(c)+348))
	m.StepsLeft = b - 1
	Fn10485(m, kN, c+368, c+352, l6, sM)
	a = m.M
	b = m.StepsLeft
	sN = *(*int32)(unsafe.Add(a, uint32(l0)))
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+48))
	m.StepsLeft = b - 1
	sP = m.T0[sO].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if sP != 0 {
		d5 = d4
		goto W
	}
	kO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if kO+l4 <= d4 {
		d5 = d4
		goto W
	}
	d = 0 - kO
	goto a
hH:
	kM = sJ
	goto hI
hJ:
	d = 0 - kJ
	goto a
bL:
	l = *(*int32)(unsafe.Add(a, uint32(c)+376))
	sS = *(*int32)(unsafe.Add(a, uint32(l0)))
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+112))
	m.StepsLeft = b - 1
	sU = m.T0[sT].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, c+364)
	a = m.M
	b = m.StepsLeft
	if sU|base.B2i32(int64(1)<<(uint(base.I64_extend_i32_u(D))%64)&100663500 == 0) != 0 {
		goto aC
	}
	kP = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[60])))
	sV = *(*int32)(unsafe.Add(a, uint32(l9)))
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+64))
	m.StepsLeft = b - 1
	sX = m.T0[sW].(func(*base.Module, int32, int32) int32)(m, l9, ak)
	a = m.M
	b = m.StepsLeft
	if l <= kP+sX {
		goto hK
	}
hL:
	s1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = 0 - s1
	goto a
aC:
	switch n - 2 {
	case 0:
		goto hM
	default:
	case 17, 23:
		goto hN
	case 24:
		goto hO
	case 25, 26:
		goto hP
	case 32:
		goto hQ
	}
	m.StepsLeft = b - 1
	Fn8970(m, l9, ak, l)
	a = m.M
	b = m.StepsLeft
	th = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = th
	goto a
hK:
	sY = *(*int32)(unsafe.Add(a, uint32(l9)))
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+56))
	m.StepsLeft = b - 1
	s0 = m.T0[sZ].(func(*base.Module, int32, int32) int32)(m, l9, ak)
	a = m.M
	b = m.StepsLeft
	if s0+kP <= l {
		goto aC
	}
	goto hL
hQ:
	te = *(*int32)(unsafe.Add(a, uint32(l9)))
	tf = *(*int32)(unsafe.Add(a, uint32(te)+224))
	m.StepsLeft = b - 1
	m.T0[tf].(func(*base.Module, int32, int32))(m, l9, l)
	a = m.M
	b = m.StepsLeft
	tg = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = tg
	goto a
hP:
	kQ = 3
	m.StepsLeft = b - 1
	Fn8970(m, l9, 2, l*kQ-kQ)
	a = m.M
	b = m.StepsLeft
	td = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = td
	goto a
hN:
	m.StepsLeft = b - 1
	Fn8970(m, l9, 18, l)
	a = m.M
	b = m.StepsLeft
	tc = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = tc
	goto a
hO:
	m.StepsLeft = b - 1
	Fn8970(m, l9, 2, l-1)
	a = m.M
	b = m.StepsLeft
	tb = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = tb
	goto a
hM:
	s2 = *(*int32)(unsafe.Add(a, uint32(l9)))
	s3 = *(*int32)(unsafe.Add(a, uint32(s2-4)))
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+4))
	if s4 != 25874964 {
		m.StepsLeft = b - 1
		Fn8970(m, l9, 2, l-1)
		a = m.M
		b = m.StepsLeft
		ta = *(*int32)(unsafe.Add(a, uint32(c)+356))
		d = ta
		goto a
	}
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(l9)+101)))
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(l9)+140)))
	if s5|s6&8 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l8))) = l
		s9 = *(*int32)(unsafe.Add(a, uint32(c)+356))
		d = s9
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	s7 = Fn8968(m, l9, 1, c+16)
	a = m.M
	b = m.StepsLeft
	ec = 12
	ed = base.I64_rem_s(base.I64_extend_i32_s(s7)*ec+17, int64(19))
	if ed < 0 {
		goto hR
	}
	ee = ec
hS:
	m.StepsLeft = b - 1
	Fn8970(m, l9, 2, l-(base.B2i32(l < 6)|base.B2i32(ee <= ed)))
	a = m.M
	b = m.StepsLeft
	s8 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	d = s8
	goto a
hR:
	ee = -7
	goto hS
}
