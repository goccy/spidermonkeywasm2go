//go:build !arm64 && !amd64

package p34

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p33"
	"sync/atomic"
	"unsafe"
)

func Fn361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, T, mY, b, b1, mZ, i, q, fn, r, aI, fo, b2, s, bh, bi int32
	var bj, fp, m0, m1, b3, m2, b4, fq, fr, m3, bk, fs, b5, ft, m4, b6 int32
	var m5, b7, m6, b8, aJ, bl, m7, fu, aK, m8, m9, na, k, e, fv, bm int32
	var b9, fw, ca, L, cb, fx, nb, fy, nc, c, h, nd, ne, fz, cc, nf int32
	var ng, fA, fB, fC, fD, fE, fF, bn, aL, nh, fG, fH, fI, fJ, fK, fL int32
	var fM, cd, fN, fO, fP, fQ, fR, U, ni, l, ce, fS, cf, cg, aM, bo int32
	var ch, fT, fU, fV, fW, fX, fY, ci, cj, aN, ck, fZ, cl, cm, cn, co int32
	var cp, f0, cq, f1, cr, cs, ct, cu, f2, cv, f3, f4, f5, f6, nj, nk int32
	var nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, f7, f8, f9, ga, gb int32
	var gc, gd, ge, nw, nx, cw, ny, nz, gf, gg, gh, gi, cx, gj, gk, gl int32
	var gm, cy, gn, gp, cz, gq, gr, gs, gt, gu, V, nA, n, cA, gv, cB int32
	var cC, aO, bp, cD, gw, gx, gy, gz, gA, gB, cE, cF, aP, cG, gC, cH int32
	var cI, cJ, cK, cL, gD, cM, gE, cN, cO, cP, cQ, gF, cR, gG, gH, gI int32
	var gJ, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, gK, gL int32
	var gM, gN, gO, gP, gQ, gR, nO, nP, aQ, aR, nQ, gS, nR, nS, gT, cS int32
	var gU, bq, gV, gW, gX, gY, cT, gZ, g0, g1, cU, cV, W, nT, nU, nV int32
	var nW, nX, nY, nZ, aS, cW, n0, n1, g2, g3, g4, g5, g6, g7, g8, cX int32
	var g9, ab, cY, cZ, c0, c1, aT, ha, hb, ac, hc, hd, he, hf, n2, hg int32
	var hh, c2, c3, hi, hj, hk, hl, hm, hn, ho, hp, hq, c4, hr, c5, c6 int32
	var c7, c8, c9, aU, hs, ht, ad, n3, hu, hv, ae, af, hw, w, hx, hy int32
	var hz, da, hA, hB, hC, hD, hE, db, ag, hF, dc, hG, av, n4, n5, n6 int32
	var n7, n8, hH, hI, hJ, hK, hL, hM, dd, hN, n9, hO, de, df, br, bs int32
	var oa, ob, bt, bu, oc, od, bv, bw, oe, of, hP, og, hQ, hR, hS, hT int32
	var dg, hU, X, oh, oi, oj, ok, ol, om, on, hV, hW, hX, hY, hZ, h0 int32
	var bx, oo, h1, h2, dh, h3, h4, di, dj, dk, dl, dm, op, oq, h5, h6 int32
	var h7, h8, dn, h9, do, dp, ia, or, dq, ib, os, dr, ic, ot, ds, id int32
	var ie, ou, dt, ig, ov, du, ih, ow, ii, ox, dv, ij, oy, dw, ik, oz int32
	var dx, il, oA, dy, im, in, oB, dz, io, oC, dA, ip, oD, iq, oE, ir int32
	var is, it, by, Y, oF, oG, oH, oI, oJ, oK, oL, aV, iu, iv, iw, ix int32
	var iy, iz, aW, oM, iA, iB, dB, iC, iD, oN, oO, oP, oQ, oR, iE, Z int32
	var oS, o, dC, iF, dD, dE, aX, bz, dF, iG, iH, iI, iJ, iK, iL, dG int32
	var dH, aY, dI, iM, dJ, dK, dL, dM, dN, iN, dO, iO, dP, dQ, dR, dS int32
	var iP, dT, iQ, iR, iS, iT, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2 int32
	var o3, o4, o5, iU, iV, iW, iX, iY, iZ, i0, i1, o6, o7, i2, aa, o8 int32
	var p, dU, i3, dV, dW, aZ, bA, dX, i4, i5, i6, i7, i8, i9, dY, dZ int32
	var a0, d0, ja, d1, d2, d3, d4, d5, jb, d6, jc, d7, d8, d9, ea, jd int32
	var eb, je, jf, jg, jh, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj int32
	var pk, pl, ji, jj, jk, jl, jm, jn, jo, jp, pm, pn, jq, jr, js, jt int32
	var ju, ec, jv, x, y, aw, ax, z, A, ay, jw, po, jx, jy, jz, jA int32
	var ed, jB, bB, a1, jC, jD, jE, ee, jF, jG, ef, jH, ah, ai, eg, jI int32
	var jJ, jK, jL, jM, jN, eh, jO, ei, jP, aj, ak, bC, jQ, ej, jR, jS int32
	var jT, jU, jV, jW, jX, ek, jY, jZ, j0, j1, j2, j3, el, j4, al, am int32
	var N, O, em, an, bD, P, az, aA, ao, j5, a2, a3, aB, j6, j7, j8 int32
	var j9, ka, kb, a4, pp, kc, kd, en, ke, kf, B, C, ap, aq, kg, eo int32
	var kh, ep, ki, pq, pr, kj, bE, kk, eq, er, kl, km, kn, bF, a5, aC int32
	var aD, ko, es, kp, et, kq, ps, pt, kr, bG, ks, eu, ev, kt, ku, kv int32
	var t, u, pu, aE, kw, pv, Q, R, aF, aG, D, pw, kx, px, py, ew int32
	var pz, pA, ex, pB, ky, ey, pC, pD, ez, pE, kz, kA, kB, pF, a6, a7 int32
	var f, E, j, pG, pH, pI, pJ, kC, kD, eA, eB, kE, kF, kG, H, kH int64
	var eC, kI, bH, eD, kJ, kK, kL, kM, bI, kN, eE, kO, kP, kQ, kR, bJ int64
	var a8, kS, kT, kU, bK, eF, kV, bL, eG, a9, eH, kW, eI, kX, kY, kZ int64
	var eJ, k0, pK, pL, pM, pN, k1, k2, eK, eL, k3, k4, k5, I, k6, eM int64
	var k7, bM, eN, k8, k9, la, lb, bN, lc, eO, ld, le, lf, lg, bO, ba int64
	var lh, li, lj, bP, eP, lk, bQ, eQ, bb, eR, ll, eS, lm, ln, lo, eT int64
	var lp, lq, lr, ls, lt, lu, lv, eU, lw, lx, ly, lz, lA, lB, eV, eW int64
	var lC, eX, lD, lE, pO, lF, lG, lH, lI, lJ, lK, lL, pP, pQ, lM, lN int64
	var eY, eZ, lO, lP, lQ, J, lR, e0, lS, bR, e1, lT, lU, lV, lW, bS int64
	var lX, e2, lY, lZ, l6, l7, bT, bc, l8, l9, ma, bU, e3, mb, bV, e4 int64
	var bd, e5, mc, e6, md, me, mf, e7, mg, mh, mi, e8, e9, mj, mk, ml int64
	var K, mm, fa, mn, bW, fb, mo, mp, mq, mr, bX, ms, fc, mt, mu, mv int64
	var mw, bY, be, mx, my, mz, bZ, fd, mA, b0, fe, bf, ff, mB, fg, mC int64
	var mD, mE, fh, mF, fi, mG, mH, fj, mI, mJ, pR, mK, F, pS, pT, pU int64
	var fk, mL, fl, mM, mN, pV, mO, ar, pW, pX, as, pY, mP, fm, mQ, mR int64
	var mS, mT, mU, pZ, at, p0, p1, mV, bg, p2, G, p3, au, p4, mW, p5 int64
	var p6, p7, p8, mX, p9, qa, v, qb, qc, qd, S, aH, qe, qf int64
	_, _ = n2, n3
	g = l4
	T = 0
	f = 0
	mY = m.G0
	b = mY - 112
	m.G0 = b
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	mZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l5)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == T {
		k = T
		e = T
		goto M
	}
	fn = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r == fn {
		k = T
		e = fn
		goto M
	}
	aI = b + 88
	if r == 0 {
		goto F
	}
	fo = r - 7
	if uint32(fo) <= uint32(r) {
		goto ax
	}
	b2 = 0
ay:
	s = 0
az:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(q+s))))
	bi = base.I32_extend8_s(bh)
	if 0 <= bi {
		goto aA
	}
	E = 1103806595072
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[0]))))
	switch m2 - 2 {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	default:
		j = E
	}
a:
	*(*int64)(unsafe.Add(a, uint32(aI)+4)) = j | base.I64_extend_i32_u(s)
	*(*int32)(unsafe.Add(a, uint32(aI))) = 1
aE:
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if m8 != 0 {
		goto aF
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	na = *(*int32)(unsafe.Add(a, uint32(b)+92))
	k = m9
	e = na
M:
	fv = 3
	if b1 != 0 {
		goto aG
	}
	bm = 0
aH:
	if 4 < uint32(bm) {
		a6 = T
		a7 = fv
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if bm != 0 {
		goto aI
	}
	c = T
	h = q
aJ:
	nd = 0
	ne = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(int32(1))))
	if nd <= ne {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(l0))) = a7
	m.G0 = b + 112
	m.StepsLeft = d
	return
F:
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	goto aE
ax:
	b2 = fo
	goto ay
w:
	if uint32(aK) < uint32(r) {
		s = aK
		goto az
	}
	goto F
G:
	if uint32(r) <= uint32(aJ) {
		aK = aJ
		goto w
	}
	bl = aJ
aL:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	m7 = int32(*(*int8)(unsafe.Add(a, uint32(q+bl))))
	if m7 < 0 {
		aK = bl
		goto w
	}
	fu = bl + 1
	if r != fu {
		bl = fu
		goto aL
	}
	goto F
aM:
	aK = s + 1
	goto w
aA:
	if ((q+3)&-4-q-s)&3 != 0 {
		goto aM
	}
	if uint32(b2) <= uint32(s) {
		aJ = s
		goto G
	}
	bj = s
aN:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	fp = q + bj
	m0 = *(*int32)(unsafe.Add(a, uint32(fp+4)))
	m1 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if (m0|m1)&-2139062144 != 0 {
		aJ = bj
		goto G
	}
	b3 = bj + 8
	if uint32(b3) < uint32(b2) {
		bj = b3
		goto aN
	}
	aJ = b3
	goto G
H:
	aK = b8 + 1
	goto w
x:
	b7 = s + 2
	if uint32(r) <= uint32(b7) {
		j = 0
		goto a
	}
	m6 = int32(*(*int8)(unsafe.Add(a, uint32(q+b7))))
	if m6 <= -65 {
		b8 = b7
		goto H
	}
	j = 2203318222848
	goto a
aO:
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(q+fr))))
	switch bh - 240 {
	case 0:
		goto aP
	default:
	case 4:
		goto aQ
	}
	if 2 < uint32((bi+15)&255) {
		j = E
		goto a
	}
	if b5 < -64 {
		goto I
	}
	j = E
	goto a
aR:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(q+fq))))
	fs = bh - 224
	if fs != 0 {
		goto aS
	}
	if bk&-32 == -96 {
		goto x
	}
	j = E
	goto a
aT:
	m3 = int32(*(*int8)(unsafe.Add(a, uint32(q+b4))))
	if -65 < m3 {
		j = E
		goto a
	}
	b8 = b4
	goto H
aD:
	fr = s + 1
	if uint32(fr) < uint32(r) {
		goto aO
	}
	j = 0
	goto a
aC:
	fq = s + 1
	if uint32(fq) < uint32(r) {
		goto aR
	}
	j = 0
	goto a
aB:
	b4 = s + 1
	if uint32(b4) < uint32(r) {
		goto aT
	}
	j = 0
	goto a
aU:
	if 12 <= uint32((bi+31)&255) {
		goto aV
	}
	if bk < -64 {
		goto x
	}
	j = E
	goto a
aW:
	if -97 < bk {
		j = E
		goto a
	}
	goto x
aS:
	if fs == 13 {
		goto aW
	}
	goto aU
aV:
	if bi&-2 != -18 {
		j = E
		goto a
	}
	if bk < -64 {
		goto x
	}
	j = E
	goto a
I:
	ft = s + 2
	if uint32(r) <= uint32(ft) {
		goto aX
	}
	m4 = int32(*(*int8)(unsafe.Add(a, uint32(q+ft))))
	if -65 < m4 {
		goto aY
	}
	b6 = s + 3
	if uint32(r) <= uint32(b6) {
		j = 0
		goto a
	}
	m5 = int32(*(*int8)(unsafe.Add(a, uint32(q+b6))))
	if m5 < -64 {
		b8 = b6
		goto H
	}
	j = 3302829850624
	goto a
aQ:
	if -113 < b5 {
		j = E
		goto a
	}
	goto I
aP:
	if uint32((b5+112)&255) < 48 {
		goto I
	}
	j = E
	goto a
aX:
	j = 0
	goto a
aY:
	j = 2203318222848
	goto a
aF:
	a6 = T
	a7 = 2
	goto s
aG:
	bm = mZ
	goto aH
N:
	a6 = 0
	a7 = fv
	goto s
aI:
	if b1 != 0 {
		goto aZ
	}
	b9 = 1
a0:
	fw = bm - 1
	ca = 0
	L = T
O:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cb = int32(*(*int8)(unsafe.Add(a, uint32(L+b9))))
	if cb != 0 {
		goto a1
	}
	nb = 0
	*(*uint8)(unsafe.Add(a, uint32(b+88+L))) = uint8(nb)
	if L == fw {
		goto N
	}
	fy = 1
	ca = fy
	L = L + fy
	goto O
aZ:
	b9 = b1
	goto a0
a2:
	nc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = nc
	h = b9
	goto aJ
a3:
	*(*uint8)(unsafe.Add(a, uint32(b+88+L))) = uint8(cb)
	if L != fw {
		goto a4
	}
	goto a2
a1:
	fx = 0
	if base.B2i32(cb < fx)|ca == fx {
		goto a3
	}
	goto N
a4:
	ca = 0
	L = L + 1
	goto O
c:
	qf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = qf
	pw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pw
	kx = 1
	px = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(kx)))
	if px == kx {
		goto a5
	}
a6:
	a6 = 0
	a7 = D + 1
	goto s
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	qe = int64(*(*uint32)(unsafe.Add(a, uint32(b)+89)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH | qe
	D = aF
	goto c
P:
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(fE)
	aF = 2
	aG = fD
	aH = f
	goto n
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	D = Q
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+93)) = -134217728
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = l2
	qd = *(*int64)(unsafe.Add(a, uint32(b)+89))
	Q = 0
	R = 134217728
	S = qd
	goto g
b:
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(fz)
	qb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = qb
	pu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = pu
	m.StepsLeft = d - 1
	aE = Fn1061(m, 20)
	a = m.M
	d = m.StepsLeft
	if aE == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = u
	kw = b + 20
	pv = *(*int32)(unsafe.Add(a, uint32(kw)+8))
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = pv
	qc = *(*int64)(unsafe.Add(a, uint32(kw)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = qc
	a6 = 1
	a7 = aE
	goto s
y:
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(ko)
	qa = *(*int64)(unsafe.Add(a, uint32(b)+89))
	Q = 2
	R = fL
	S = qa
	goto g
a8:
	t = cd
	u = eu&255 | g<<8
	v = mX
	goto b
R:
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+89))
	Q = kv
	R = ku
	S = p9
	goto g
z:
	ko = cd&255 | fM<<8
	switch int32(uint32(base.I32_clz(c&65535|ko<<16)) >> 3) {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
		goto y
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+89))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p8
	D = aC
	goto c
S:
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(cx)
	aC = 2
	aD = gi
	goto o
A:
	*(*uint8)(unsafe.Add(a, uint32(b)+94)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+93)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = l2
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+89))
	t = bF
	u = a5
	v = p7
	goto b
B:
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(kg)
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+89))
	Q = 2
	R = gn
	S = p6
	goto g
bb:
	t = cz
	u = eq&255 | g<<8
	v = mW
	goto b
T:
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+89))
	Q = kn
	R = km
	S = p5
	goto g
C:
	kg = cz&255 | gp<<8
	switch int32(uint32(base.I32_clz(c&65535|kg<<16)) >> 3) {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
		goto B
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	p4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+89)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au | p4
	D = ap
	goto c
U:
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(cT)
	ap = 2
	aq = gY
	au = f
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	p3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+89)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G | p3
	D = B
	goto c
D:
	j6 = 16
	j7 = int32(uint32(c) >> (uint(j6) % 32))
	j8 = 255
	j9 = int32(uint32(c) >> 24)
	ka = j7&j8 | j9<<8
	if int32(uint32(base.I32_clz(c&65535|ka<<(uint(j6)%32)))>>3)-1|base.B2i32(c&j8 != 77) != 0 {
		goto V
	}
	kb = j7 + int32(uint32(c)>>8)*10
	if uint32((kb-29)&255) <= 243 {
		goto V
	}
	a4 = kb - 16
	if a4&255 == 2 {
		goto be
	}
	en = int32(uint32(a4&8)>>3) ^ a4 | 30
bf:
	ke = 255
	kf = en & ke
	if uint32(kf) <= uint32((g-1)&ke) {
		goto bg
	}
	t = en
	u = a4
	v = base.I64_extend_i32_u(aB) | base.I64_extend_i32_u(a4)&255<<32 | base.I64_extend_i32_u(g)<<40
	goto b
W:
	aB = 1 - l2
	goto D
t:
	p2 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+89)))
	Q = a2
	R = a3
	S = bg | p2
	goto g
u:
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(hB)
	a2 = 2
	a3 = 0
	bg = 0
	goto t
bh:
	t = az
	u = aA&255 | g<<8
	v = base.I64_extend_i32_u(l2) | base.I64_extend_i32_u(w)<<32
	goto b
X:
	a2 = 0
	a3 = j5
	bg = mV
	goto t
p:
	if uint32((g-1)&255) < uint32(ao) {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = g
	j5 = ao
	mV = 4294967296
	goto X
J:
	bD = 30
	P = em & 255
	if 12 < uint32(P) {
		az = P
		aA = an
		ao = bD
		goto p
	}
	if int32(1)<<(uint(P)%32)&5456 != 0 {
		goto Y
	}
	if P != 2 {
		goto bi
	}
	if int32(1)<<(uint(w)%32)&5805 == 0 {
		az = P
		aA = an
		ao = bD
		goto p
	}
Y:
	az = P
	aA = an
	ao = 29
	goto p
h:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+89))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p1
	D = N
	goto c
Z:
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(hL)
	N = 2
	O = hK
	goto h
j:
	p0 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+89)))
	Q = al
	R = am
	S = at | p0
	goto g
aa:
	jY = 16
	jZ = int32(uint32(c) >> (uint(jY) % 32))
	j0 = 255
	j1 = jZ&j0 | int32(uint32(c)>>24)<<8
	if int32(uint32(base.I32_clz(c&65535|j1<<(uint(jY)%32)))>>3)-1|base.B2i32(c&j0 != 77) != 0 {
		goto ab
	}
	j2 = jZ + int32(uint32(c)>>8)*10
	if uint32((j2-29)&255) <= 243 {
		goto ab
	}
	j3 = j2 - 16
	el = 1
	j4 = int32(uint32(ek&65535)>>(uint((j3-el)&15)%32))&el + 29
	if uint32(j4) <= uint32((g-el)&255) {
		goto bj
	}
	t = jW
	u = j3&255 | g<<8
	v = base.I64_extend_i32_u(jX) | base.I64_extend_i32_u(ek)&65535<<32
	goto b
ac:
	jQ = base.I32_rem_s(bC*11+14, int32(30))
	if jQ < 0 {
		goto bk
	}
	mP = 0
bl:
	if uint64(mP+base.I64_extend_i32_s(jQ)) < 11 {
		goto bm
	}
	ej = 1365
bn:
	fm = base.I64_extend_i32_s(bC)
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if jR != 0 {
		goto bo
	}
	mQ = 227014
bp:
	mR = fm*11 + 3
	mS = 30
	mT = base.I64_div_s(mR, mS)
	mU = 10631
	pZ = base.I64_div_s(fm*mU-mU, int64(-30))
	jS = base.I32_wrap_i64(fm*354+mQ+mT+(mR-mT*mS)>>63+pZ) - 41
	jT = base.I32_extend8_s(jS)
	if jT < 0 {
		goto bq
	}
	jU = ej
br:
	jV = jT >> 7
	jW = jR
	jX = bC
	ek = jU | (jS^jV-jV)<<13
	goto aa
k:
	pY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+89)))
	Q = aj
	R = ak
	S = as | pY
	goto g
K:
	jI = 8
	m.StepsLeft = d - 1
	Fn334(m, b+jI, eg)
	a = m.M
	d = m.StepsLeft
	jJ = 16
	jK = int32(uint32(c) >> (uint(jJ) % 32))
	jL = 255
	jM = jK&jL | int32(uint32(c)>>24)<<(uint(jI)%32)
	if int32(uint32(base.I32_clz(c&65535|jM<<(uint(jJ)%32)))>>3)-1|base.B2i32(c&jL != 77) != 0 {
		goto ad
	}
	jN = jK + int32(uint32(c)>>8)*10
	if uint32((jN-29)&255) <= 243 {
		goto ad
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	jO = jN - 16
	ei = 1
	jP = int32(uint32(eh)>>(uint((jO-ei)&15)%32))&ei + 29
	if uint32(jP) <= uint32((g-ei)&255) {
		goto bs
	}
	pX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	t = eh
	u = jO&255 | g<<8
	v = pX | base.I64_extend_i32_u(eh)&65535<<32
	goto b
l:
	pW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+89)))
	Q = ah
	R = ai
	S = ar | pW
	goto g
E:
	jC = 16
	jD = int32(uint32(c) >> (uint(jC) % 32))
	jE = 255
	ee = jD&jE | int32(uint32(c)>>24)<<8
	if int32(uint32(base.I32_clz(c&65535|ee<<(uint(jC)%32)))>>3)-1|base.B2i32(c&jE != 77) != 0 {
		goto ae
	}
	jF = jD + int32(uint32(c)>>8)*10
	if uint32((jF-29)&255) <= 243 {
		goto ae
	}
	jG = jF - 16
	ef = 1
	jH = int32(uint32(a1&65535)>>(uint((jG-ef)&15)%32))&ef + 29
	if uint32(jH) <= uint32((g-ef)&255) {
		goto bt
	}
	t = ee
	u = jG&255 | g<<8
	v = base.I64_extend_i32_u(bB) | base.I64_extend_i32_u(a1)&65535<<32
	goto b
af:
	jw = ay - 1300
	if uint32(jw) <= 300 {
		goto bu
	}
	fk = base.I64_extend_i32_s(ay)
	mL = fk*11 + 3
	fl = 30
	mM = base.I64_div_s(mL, fl)
	mN = 10631
	pV = base.I64_div_s(fk*mN-mN, int64(-30))
	jx = base.I32_wrap_i64(fk*98+mM+(mL-mM*fl)>>63+pV) - 98
	jy = base.I32_extend8_s(jx)
	jz = jy >> 7
	jA = base.I32_rem_s(ay*11+14, int32(30))
	if jA < 0 {
		goto bv
	}
	mO = 0
bw:
	if uint64(mO+base.I64_extend_i32_s(jA)) < 11 {
		goto bx
	}
	ed = 1365
by:
	if jy < 0 {
		goto bz
	}
	jB = ed
bA:
	bB = ay
	a1 = (jx^jz-jz)<<13 | jB
	goto E
e:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	pU = *(*int64)(unsafe.Add(a, uint32(b)+89))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pU
	D = z
	goto c
ag:
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(hZ)
	z = 2
	A = hY
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	pT = *(*int64)(unsafe.Add(a, uint32(b)+89))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pT
	D = aw
	goto c
ah:
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(dn)
	aw = 2
	ax = h8
	goto q
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	pS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+89)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F | pS
	D = x
	goto c
ai:
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(iy)
	x = 2
	y = ix
	F = f
	goto f
aK:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch fz - 1 {
	case 0:
		goto bB
	case 1:
		goto bC
	case 2:
		goto bD
	case 3:
		goto bE
	case 4:
		goto bF
	case 5:
		goto bG
	case 6:
		goto bH
	case 7:
		goto bI
	case 8:
		goto bJ
	case 9:
		goto bK
	case 10:
		goto bL
	case 11:
		goto bM
	case 12:
		goto bN
	case 13:
		goto bO
	case 14:
		goto bP
	default:
	}
	if uint32(l2-134217729) <= 4026531838 {
		goto bQ
	}
	if e != 0 {
		goto bR
	}
bS:
	fA = 16
	fB = int32(uint32(c) >> (uint(fA) % 32))
	fC = 255
	fD = int32(uint32(c) >> 24)
	fE = fB&fC | fD<<8
	if int32(uint32(base.I32_clz(c&65535|fE<<(uint(fA)%32)))>>3)-1|base.B2i32(c&fC != 77) != 0 {
		goto P
	}
	fF = fB + int32(uint32(c)>>8)*10
	if uint32((fF-29)&255) <= 243 {
		goto P
	}
	bn = l2 - 543
	aL = fF - 16
	if aL&255 == 2 {
		goto bT
	}
	fI = int32(uint32(aL&8)>>3) ^ aL | 30
bU:
	fJ = 255
	fK = fI & fJ
	if uint32((g-1)&fJ) < uint32(fK) {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = g
	aF = 0
	aG = fK
	aH = 4294967296
	goto n
bW:
	t = dB
	u = aW
	v = base.I64_extend_i32_u(aV) | base.I64_extend_i32_u(aW)&255<<32 | base.I64_extend_i32_u(g)<<40
	goto b
bX:
	fi = base.I64_extend_i32_s(l2)
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if jq != 0 {
		goto bY
	}
	mG = 227014
bZ:
	mH = fi*11 + 3
	fj = 30
	mI = base.I64_div_s(mH, fj)
	mJ = 10631
	pR = base.I64_div_s(fi*mJ-mJ, int64(-30))
	jr = base.I32_wrap_i64(fi*354+mG+mI+(mH-mI*fj)>>63+pR) - 41
	js = base.I32_extend8_s(jr)
	jt = js >> 7
	ju = base.I32_rem_s(l2*11+14, int32(30))
	if ju < 0 {
		goto b0
	}
	mK = 0
b1:
	if uint64(mK+base.I64_extend_i32_s(ju)) < 11 {
		goto b2
	}
	ec = 1365
b3:
	if js < 0 {
		goto b4
	}
	jv = ec
b5:
	jW = jq
	jX = l2
	ek = (jr^jt-jt)<<13 | jv
	goto aa
b6:
	t = cT
	u = cU
	v = base.I64_extend_i32_u(bq) | base.I64_extend_i32_u(cU)&255<<32 | base.I64_extend_i32_u(g)<<40
	goto b
b7:
	i2 = b + 80
	mh = 32400000
	aa = 0
	o8 = m.G0
	p = o8 - 16
	mi = 11640000
	e8 = base.I64_extend_i32_s(l2)
	e9 = e8 + 2147483999
	mj = base.I64_div_u_s(e9, int64(100))
	mk = int64(uint64(e9) >> 2)
	ml = base.I64_div_u_s(e9, int64(400))
	K = 86400000
	mm = (e8*365-mj+mk+ml)*K - mh - 45057197749440001
	fa = 31556952000
	mn = base.I64_div_s(mm, fa)
	bW = 63
	fb = mh + ((mm-mn*fa)>>(uint(bW)%64)+mn)*fa + 63081531840000
	mo = fb >> (uint(bW) % 64)
	mp = base.I64_div_s(fb, K)
	mq = mo + mp
	mr = mq*K - mi - 63082800000001
	bX = 2551442876
	ms = base.I64_div_s(mr, bX)
	fc = mi + ((mr-ms*bX)>>(uint(bW)%64)+ms)*bX + 63082886400000
	mt = fc >> (uint(bW) % 64)
	mu = base.I64_div_s(fc, K)
	mv = (mt&K+(fc-mu*K))&4294967295 + bX
	mw = base.I64_div_u_s(mv, K)
	bY = mq
	be = mw + (mu + mt)
	dU = -2
	i3 = base.I32_wrap_i64(mv - mw*K)
	dV = aa
	dW = base.I32_wrap_i64(fb - mp*K + mo&K)
b8:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(bY < be)|dV == 0 {
		goto b9
	}
	mx = base.I64_extend_i32_u(dW) + 2629746000
	my = 86400000
	mz = base.I64_div_u_s(mx, my)
	bZ = bY + mz
	aZ = dU + 1
	bA = dV
	dX = base.I32_wrap_i64(mx - mz*my)
ca:
	i4 = i3 - 1743524420
	i5 = 86400000
	i6 = base.I32_div_u_s(i4, i5)
	i7 = i4 - i6*i5
	fd = be + base.I64_extend_i32_u(i6)
	i8 = 0
	if base.B2i32(bA|base.B2i32(bZ < fd) == i8)|base.B2i32(aZ < i8) != 0 {
		bY = bZ
		be = fd
		dU = aZ
		i3 = i7
		dV = bA
		dW = dX
		goto b8
	}
	mA = 0
	*(*int64)(unsafe.Add(a, uint32(p)+5)) = mA
	*(*int64)(unsafe.Add(a, uint32(p))) = mA
	i9 = 0
	if uint32(aZ) <= 11 {
		goto cb
	}
	ji = i9
	jj = aa
	jk = aa
	jl = aa
	jm = aa
	jn = aa
	jo = aa
cc:
	*(*int32)(unsafe.Add(a, uint32(i2))) = l2
	jp = jj | (base.I32_wrap_i64(e8*32403+mj-(mk+ml)+be)<<17+2118123520)&8257536 | jo | jn | jk | ji | jm
	pm = int32(uint32(jp) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b+86))) = uint8(pm)
	pn = jp&65280 | jl&255
	*(*uint16)(unsafe.Add(a, uint32(i2)+4)) = uint16(pn)
	goto C
cd:
	iE = b + 80
	lM = 28800000
	Z = 0
	oS = m.G0
	o = oS - 16
	lN = 8040000
	eY = base.I64_extend_i32_s(l2)
	eZ = eY + 2147483999
	lO = base.I64_div_u_s(eZ, int64(100))
	lP = int64(uint64(eZ) >> 2)
	lQ = base.I64_div_u_s(eZ, int64(400))
	J = 86400000
	lR = (eY*365-lO+lP+lQ)*J - lM - 45057197749440001
	e0 = 31556952000
	lS = base.I64_div_s(lR, e0)
	bR = 63
	e1 = lM + ((lR-lS*e0)>>(uint(bR)%64)+lS)*e0 + 63081531840000
	lT = e1 >> (uint(bR) % 64)
	lU = base.I64_div_s(e1, J)
	lV = lT + lU
	lW = lV*J - lN - 63082800000001
	bS = 2551442876
	lX = base.I64_div_s(lW, bS)
	e2 = lN + ((lW-lX*bS)>>(uint(bR)%64)+lX)*bS + 63082886400000
	lY = e2 >> (uint(bR) % 64)
	lZ = base.I64_div_s(e2, J)
	l6 = (lY&J+(e2-lZ*J))&4294967295 + bS
	l7 = base.I64_div_u_s(l6, J)
	bT = lV
	bc = l7 + (lZ + lY)
	dC = -2
	iF = base.I32_wrap_i64(l6 - l7*J)
	dD = Z
	dE = base.I32_wrap_i64(e1 - lU*J + lT&J)
ce:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(bT < bc)|dD == 0 {
		goto cf
	}
	l8 = base.I64_extend_i32_u(dE) + 2629746000
	l9 = 86400000
	ma = base.I64_div_u_s(l8, l9)
	bU = bT + ma
	aX = dC + 1
	bz = dD
	dF = base.I32_wrap_i64(l8 - ma*l9)
cg:
	iG = iF - 1743524420
	iH = 86400000
	iI = base.I32_div_u_s(iG, iH)
	iJ = iG - iI*iH
	e3 = bc + base.I64_extend_i32_u(iI)
	iK = 0
	if base.B2i32(bz|base.B2i32(bU < e3) == iK)|base.B2i32(aX < iK) != 0 {
		bT = bU
		bc = e3
		dC = aX
		iF = iJ
		dD = bz
		dE = dF
		goto ce
	}
	mb = 0
	*(*int64)(unsafe.Add(a, uint32(o)+5)) = mb
	*(*int64)(unsafe.Add(a, uint32(o))) = mb
	iL = 0
	if uint32(aX) <= 11 {
		goto ch
	}
	iU = iL
	iV = Z
	iW = Z
	iX = Z
	iY = Z
	iZ = Z
	i0 = Z
ci:
	*(*int32)(unsafe.Add(a, uint32(iE))) = l2
	i1 = iV | (base.I32_wrap_i64(eY*32403+lO-(lP+lQ)+bc)<<17+2118123520)&8257536 | i0 | iZ | iW | iU | iY
	o6 = int32(uint32(i1) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b+86))) = uint8(o6)
	o7 = i1&65280 | iX&255
	*(*uint16)(unsafe.Add(a, uint32(iE)+4)) = uint16(o7)
	goto z
bV:
	t = bn
	u = aL
	v = base.I64_extend_i32_u(bn) | base.I64_extend_i32_u(aL)&255<<32 | base.I64_extend_i32_u(g)<<40
	goto b
cj:
	oR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oR
	pQ = int64(*(*uint16)(unsafe.Add(a, uint32(b)+98)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(dk) | pQ<<48 | lJ<<32 | lI<<40
	D = dl
	goto c
ck:
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oQ
	pP = int64(*(*uint16)(unsafe.Add(a, uint32(b)+98)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(di) | pP<<48 | lH<<32 | lG<<40
	D = dj
	goto c
cl:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if oP == 104 {
		ay = l2
		goto af
	}
	ah = bw
	ai = bv
	ar = f
	goto l
cm:
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if oO == 104 {
		eg = l2
		goto K
	}
	aj = bu
	ak = bt
	as = f
	goto k
cn:
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if oN == 104 {
		bC = l2
		goto ac
	}
	al = bs
	am = br
	at = f
	goto j
bP:
	if uint32(l2-134217729) <= 4026531838 {
		goto co
	}
	if e != 0 {
		goto cp
	}
	aV = l2 + 1911
aj:
	iu = 16
	iv = int32(uint32(c) >> (uint(iu) % 32))
	iw = 255
	ix = int32(uint32(c) >> 24)
	iy = iv&iw | ix<<8
	if int32(uint32(base.I32_clz(c&65535|iy<<(uint(iu)%32)))>>3)-1|base.B2i32(c&iw != 77) != 0 {
		goto ai
	}
	iz = iv + int32(uint32(c)>>8)*10
	if uint32((iz-29)&255) <= 243 {
		goto ai
	}
	aW = iz - 16
	if aW&255 == 2 {
		goto cq
	}
	dB = int32(uint32(aW&8)>>3) ^ aW | 30
cr:
	iC = 255
	iD = dB & iC
	if uint32((g-1)&iC) < uint32(iD) {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = g
	x = 0
	y = iD
	F = 4294967296
	goto f
bO:
	if uint32(l2-134217729) <= 4026531838 {
		goto cs
	}
	if e != 0 {
		goto ct
	}
cu:
	h5 = 16
	h6 = int32(uint32(c) >> (uint(h5) % 32))
	h7 = 255
	h8 = int32(uint32(c) >> 24)
	dn = h6&h7 | h8<<8
	if int32(uint32(base.I32_clz(c&65535|dn<<(uint(h5)%32)))>>3)-1|base.B2i32(c&h7 != 77) != 0 {
		goto ah
	}
	h9 = h6 + int32(uint32(c)>>8)*10
	if uint32((h9-29)&255) <= 243 {
		goto ah
	}
	do = h9 - 16
	if uint32(do&255) < 7 {
		by = 31
		goto ak
	}
	if uint32(do&255) < 12 {
		by = 30
		goto ak
	}
	if l2 <= 1501 {
		goto L
	}
	if 2488 <= uint32(l2) {
		goto cv
	}
	dp = 0
cw:
	ia = dp + 19
	or = *(*int32)(unsafe.Add(a, uint32(ia<<2)+uint32(_consts[1])))
	if l2 < or {
		goto cx
	}
	dq = ia
cy:
	ib = dq + 10
	os = *(*int32)(unsafe.Add(a, uint32(ib<<2)+uint32(_consts[1])))
	if l2 < os {
		goto cz
	}
	dr = ib
cA:
	ic = dr + 5
	ot = *(*int32)(unsafe.Add(a, uint32(ic<<2)+uint32(_consts[1])))
	if l2 < ot {
		goto cB
	}
	ds = ic
cC:
	id = 2
	ie = ds + id
	ou = *(*int32)(unsafe.Add(a, uint32(ie<<(uint(id)%32))+uint32(_consts[1])))
	if l2 < ou {
		goto cD
	}
	dt = ie
cE:
	ig = dt + 1
	ov = *(*int32)(unsafe.Add(a, uint32(ig<<2)+uint32(_consts[1])))
	if l2 < ov {
		goto cF
	}
	du = ig
cG:
	ih = du + 1
	ow = *(*int32)(unsafe.Add(a, uint32(ih<<2)+uint32(_consts[1])))
	if l2 < ow {
		goto cH
	}
	ii = ih
cI:
	ox = *(*int32)(unsafe.Add(a, uint32(ii<<2)+uint32(_consts[1])))
	if l2 != ox {
		goto cJ
	}
	ir = 0
cK:
	is = ir
cL:
	if is != 0 {
		goto cM
	}
	it = 29
cN:
	by = it
ak:
	if uint32((g-1)&255) < uint32(by) {
		bF = dn
		a5 = do
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+93)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = g
	aw = 0
	ax = by
	goto q
bN:
	m.StepsLeft = d - 1
	Fn340(m, b+88, e, k, l2, c, g, i+12)
	a = m.M
	d = m.StepsLeft
	lI = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	lJ = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if dl != 3 {
		goto cj
	}
	t = dl
	u = dk
	v = base.I64_extend_i32_u(dk) | lJ<<32 | lI<<40
	goto b
bM:
	m.StepsLeft = d - 1
	Fn340(m, b+88, e, k, l2, c, g, i+12)
	a = m.M
	d = m.StepsLeft
	lG = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	lH = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	di = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if dj != 3 {
		goto ck
	}
	t = dj
	u = di
	v = base.I64_extend_i32_u(di) | lH<<32 | lG<<40
	goto b
bL:
	if uint32(l2-134217729) <= 4026531838 {
		goto cO
	}
	if e != 0 {
		goto cP
	}
cQ:
	hV = 16
	hW = int32(uint32(c) >> (uint(hV) % 32))
	hX = 255
	hY = int32(uint32(c) >> 24)
	hZ = hW&hX | hY<<8
	if int32(uint32(base.I32_clz(c&65535|hZ<<(uint(hV)%32)))>>3)-1|base.B2i32(c&hX != 77) != 0 {
		goto ag
	}
	h0 = hW + int32(uint32(c)>>8)*10
	if uint32((h0-29)&255) <= 243 {
		goto ag
	}
	bx = h0 - 16
	if bx&255 == 2 {
		goto cR
	}
	dh = int32(uint32(bx&8)>>3) ^ bx | 30
cS:
	h3 = 255
	h4 = dh & h3
	if uint32((g-1)&h3) < uint32(h4) {
		bF = dh
		a5 = bx
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+93)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = g
	z = 0
	A = h4
	goto e
bK:
	if uint32(l2-134217729) <= 4026531838 {
		goto cT
	}
	if e != 0 {
		goto cU
	}
	hP = l2 - 1300
	if uint32(hP) <= 300 {
		goto cV
	}
	eW = base.I64_extend_i32_s(l2)
	lC = eW*11 + 3
	eX = 30
	lD = base.I64_div_s(lC, eX)
	lE = 10631
	pO = base.I64_div_s(eW*lE-lE, int64(-30))
	hQ = base.I32_wrap_i64(eW*98+lD+(lC-lD*eX)>>63+pO) - 98
	hR = base.I32_extend8_s(hQ)
	hS = hR >> 7
	hT = base.I32_rem_s(l2*11+14, int32(30))
	if hT < 0 {
		goto cW
	}
	lF = 0
cX:
	if uint64(lF+base.I64_extend_i32_s(hT)) < 11 {
		goto cY
	}
	dg = 1365
cZ:
	if hR < 0 {
		goto c0
	}
	hU = dg
c1:
	bB = l2
	a1 = (hQ^hS-hS)<<13 | hU
	goto E
bJ:
	if uint32(l2-134217729) <= 4026531838 {
		goto c2
	}
	if e == 0 {
		eg = l2
		goto K
	}
	bt = 0
	bu = 1
	if k != 2 {
		aj = bu
		ak = bt
		as = f
		goto k
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch oc - 97 {
	case 0:
		goto cm
	case 1:
		goto c3
	default:
		aj = bu
		ak = bt
		as = f
		goto k
	}
bI:
	if uint32(l2-134217729) <= 4026531838 {
		goto c4
	}
	if e == 0 {
		goto bX
	}
	br = 0
	bs = 1
	if k != 2 {
		al = bs
		am = br
		at = f
		goto j
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch oa - 97 {
	case 0:
		goto cn
	case 1:
		goto c5
	default:
		al = bs
		am = br
		at = f
		goto j
	}
bH:
	if uint32(l2-134217729) <= 4026531838 {
		goto c6
	}
	if e != 0 {
		goto c7
	}
c8:
	hH = 16
	hI = int32(uint32(c) >> (uint(hH) % 32))
	hJ = 255
	hK = int32(uint32(c) >> 24)
	hL = hI&hJ | hK<<8
	if int32(uint32(base.I32_clz(c&65535|hL<<(uint(hH)%32)))>>3)-1|base.B2i32(c&hJ != 77) != 0 {
		goto Z
	}
	hM = hI + int32(uint32(c)>>8)*10
	if uint32((hM-29)&255) <= 243 {
		goto Z
	}
	dd = hM - 16
	if dd&255 == 1 {
		goto c9
	}
	de = base.B2i32(uint32(dd&255) < 7)
da:
	if de&1 != 0 {
		goto db
	}
	df = 30
dc:
	if uint32((g-1)&255) < uint32(df) {
		bF = de
		a5 = dd
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+93)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = g
	N = 0
	O = df
	goto h
bG:
	if uint32(l2-134217729) <= 4026531838 {
		goto dd
	}
	if e != 0 {
		goto de
	}
	lw = base.I64_extend_i32_s(l2)*235 - 234
	lx = 19
	ly = base.I64_div_s(lw, lx)
	lz = 63
	lA = 181440
	lB = base.I64_rem_s(((lw-ly*lx)>>(uint(lz)%64)+ly)*765433+31524, lA)
	eV = lB>>(uint(lz)%64)&lA + lB
	hj = 19
	hk = base.I32_rem_s(l2, hj)
	hl = hk>>31&hj + hk
	if uint32(hl) <= 18 {
		goto df
	}
dg:
	c5 = 71280
	c6 = 1
	c7 = 45360
	c8 = 90335
	c9 = 22091
	aU = 151691
al:
	hs = 7
	ht = 0
	if 174959 < eV {
		ae = hs
		af = ht
		goto r
	}
	ad = base.I32_wrap_i64(eV)
	if ad < c9 {
		ae = hs
		af = ht
		goto r
	}
	if uint32(ad) < uint32(c7) {
		goto dh
	}
	if uint32(ad) < uint32(c5) {
		goto di
	}
	if uint32(ad) < uint32(c8) {
		goto dj
	}
	if uint64(eV) < 123120 {
		goto dk
	}
	n3 = base.B2i32(uint32(ad) < uint32(aU))
	if uint32(ad) < uint32(aU) {
		goto dl
	}
	hu = 13
dm:
	if uint32(ad) < uint32(aU) {
		goto dn
	}
	hv = 6
do:
	ae = hu
	af = hv
r:
	if c6 != 0 {
		goto dp
	}
	hw = af
dq:
	w = hw
v:
	hx = 8
	hy = int32(uint32(c) >> (uint(hx) % 32))
	hz = 16
	da = int32(uint32(c) >> (uint(hz) % 32))
	hA = int32(uint32(c) >> 24)
	hB = da&255 | hA<<(uint(hx)%32)
	switch int32(uint32(base.I32_clz(c&65535|hB<<(uint(hz)%32))) >> 3) {
	case 0:
		goto dr
	case 1:
		goto ds
	default:
		goto u
	}
bF:
	if uint32(l2-134217729) <= 4026531838 {
		goto dt
	}
	if e == 0 {
		aB = l2
		goto D
	}
	W = 1
	switch k - 2 {
	case 0:
		goto du
	case 1:
		goto dv
	default:
		B = W
		C = h
		G = f
		goto d
	}
bE:
	if uint32(l2-134217729) <= 4026531838 {
		goto dw
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if e != 0 {
		goto dx
	}
	if aQ&255 != 0 {
		goto dy
	}
	gU = -276
dz:
	bq = gU + l2
am:
	gV = 16
	gW = int32(uint32(c) >> (uint(gV) % 32))
	gX = 255
	gY = int32(uint32(c) >> 24)
	cT = gW&gX | gY<<8
	if int32(uint32(base.I32_clz(c&65535|cT<<(uint(gV)%32)))>>3)-1|base.B2i32(c&gX != 77) != 0 {
		goto U
	}
	gZ = gW + int32(uint32(c)>>8)*10
	if uint32((gZ-30)&255) <= 242 {
		goto U
	}
	g0 = 3
	if bq&g0 == g0 {
		goto dA
	}
	g1 = 5
dB:
	cU = gZ - 16
	if uint32(cU&255) < 13 {
		goto dC
	}
	cV = g1
dD:
	if uint32((g-1)&255) < uint32(cV) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = g
	ap = 0
	aq = cV
	au = 4294967296
	goto i
bD:
	if uint32(l2-134217729) <= 4026531838 {
		goto Q
	}
	gn = 0
	if e != 0 {
		km = gn
		kn = 1
		goto T
	}
	gp = int32(uint32(c) >> 24)
	cz = int32(uint32(c) >> 16)
	gq = l2 - 1912
	if uint32(gq) <= 190 {
		goto dE
	}
	if 1912 < l2 {
		goto b7
	}
	gs = l2 - 1900
	if uint32(gs) <= 11 {
		goto dF
	}
	gu = b + 80
	k1 = 27940000
	V = 0
	nA = m.G0
	n = nA - 16
	k2 = 7180000
	eK = base.I64_extend_i32_s(l2)
	eL = eK + 2147483999
	k3 = base.I64_div_u_s(eL, int64(100))
	k4 = int64(uint64(eL) >> 2)
	k5 = base.I64_div_u_s(eL, int64(400))
	I = 86400000
	k6 = (eK*365-k3+k4+k5)*I - k1 - 45057197749440001
	eM = 31556952000
	k7 = base.I64_div_s(k6, eM)
	bM = 63
	eN = k1 + ((k6-k7*eM)>>(uint(bM)%64)+k7)*eM + 63081531840000
	k8 = eN >> (uint(bM) % 64)
	k9 = base.I64_div_s(eN, I)
	la = k8 + k9
	lb = la*I - k2 - 63082800000001
	bN = 2551442876
	lc = base.I64_div_s(lb, bN)
	eO = k2 + ((lb-lc*bN)>>(uint(bM)%64)+lc)*bN + 63082886400000
	ld = eO >> (uint(bM) % 64)
	le = base.I64_div_s(eO, I)
	lf = (ld&I+(eO-le*I))&4294967295 + bN
	lg = base.I64_div_u_s(lf, I)
	bO = la
	ba = lg + (le + ld)
	cA = -2
	gv = base.I32_wrap_i64(lf - lg*I)
	cB = V
	cC = base.I32_wrap_i64(eN - k9*I + k8&I)
dG:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(bO < ba)|cB == 0 {
		goto dH
	}
	lh = base.I64_extend_i32_u(cC) + 2629746000
	li = 86400000
	lj = base.I64_div_u_s(lh, li)
	bP = bO + lj
	aO = cA + 1
	bp = cB
	cD = base.I32_wrap_i64(lh - lj*li)
dI:
	gw = gv - 1743524420
	gx = 86400000
	gy = base.I32_div_u_s(gw, gx)
	gz = gw - gy*gx
	eP = ba + base.I64_extend_i32_u(gy)
	gA = 0
	if base.B2i32(bp|base.B2i32(bP < eP) == gA)|base.B2i32(aO < gA) != 0 {
		bO = bP
		ba = eP
		cA = aO
		gv = gz
		cB = bp
		cC = cD
		goto dG
	}
	lk = 0
	*(*int64)(unsafe.Add(a, uint32(n)+5)) = lk
	*(*int64)(unsafe.Add(a, uint32(n))) = lk
	gB = 0
	if uint32(aO) <= 11 {
		goto dJ
	}
	gK = gB
	gL = V
	gM = V
	gN = V
	gO = V
	gP = V
	gQ = V
dK:
	*(*int32)(unsafe.Add(a, uint32(gu))) = l2
	gR = gL | (base.I32_wrap_i64(eK*32403+k3-(k4+k5)+ba)<<17+2118123520)&8257536 | gQ | gP | gM | gK | gO
	nO = int32(uint32(gR) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b+86))) = uint8(nO)
	nP = gR&65280 | gN&255
	*(*uint16)(unsafe.Add(a, uint32(gu)+4)) = uint16(nP)
	goto C
bC:
	if uint32(l2-134217729) <= 4026531838 {
		goto dL
	}
	if e != 0 {
		goto dM
	}
dN:
	gf = 16
	gg = int32(uint32(c) >> (uint(gf) % 32))
	gh = 255
	gi = int32(uint32(c) >> 24)
	cx = gg&gh | gi<<8
	if int32(uint32(base.I32_clz(c&65535|cx<<(uint(gf)%32)))>>3)-1|base.B2i32(c&gh != 77) != 0 {
		goto S
	}
	gj = gg + int32(uint32(c)>>8)*10
	if uint32((gj-30)&255) <= 242 {
		goto S
	}
	gk = 3
	if l2&gk == gk {
		goto dO
	}
	gl = 5
dP:
	gm = gj - 16
	if uint32(gm&255) < 13 {
		goto dQ
	}
	cy = gl
dR:
	if uint32(cy) <= uint32((g-1)&255) {
		goto dS
	}
	bF = cx
	a5 = gm
	goto A
bB:
	if uint32(l2-134217729) <= 4026531838 {
		goto Q
	}
	fL = 0
	if e != 0 {
		ku = fL
		kv = 1
		goto R
	}
	fM = int32(uint32(c) >> 24)
	cd = int32(uint32(c) >> 16)
	fN = l2 - 1912
	if uint32(fN) <= 190 {
		goto dT
	}
	if 1912 < l2 {
		goto cd
	}
	fP = l2 - 1900
	if uint32(fP) <= 11 {
		goto dU
	}
	fR = b + 80
	kC = 27940000
	U = 0
	ni = m.G0
	l = ni - 16
	kD = 7180000
	eA = base.I64_extend_i32_s(l2)
	eB = eA + 2147483999
	kE = base.I64_div_u_s(eB, int64(100))
	kF = int64(uint64(eB) >> 2)
	kG = base.I64_div_u_s(eB, int64(400))
	H = 86400000
	kH = (eA*365-kE+kF+kG)*H - kC - 45057197749440001
	eC = 31556952000
	kI = base.I64_div_s(kH, eC)
	bH = 63
	eD = kC + ((kH-kI*eC)>>(uint(bH)%64)+kI)*eC + 63081531840000
	kJ = eD >> (uint(bH) % 64)
	kK = base.I64_div_s(eD, H)
	kL = kJ + kK
	kM = kL*H - kD - 63082800000001
	bI = 2551442876
	kN = base.I64_div_s(kM, bI)
	eE = kD + ((kM-kN*bI)>>(uint(bH)%64)+kN)*bI + 63082886400000
	kO = eE >> (uint(bH) % 64)
	kP = base.I64_div_s(eE, H)
	kQ = (kO&H+(eE-kP*H))&4294967295 + bI
	kR = base.I64_div_u_s(kQ, H)
	bJ = kL
	a8 = kR + (kP + kO)
	ce = -2
	fS = base.I32_wrap_i64(kQ - kR*H)
	cf = U
	cg = base.I32_wrap_i64(eD - kK*H + kJ&H)
dV:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(bJ < a8)|cf == 0 {
		goto dW
	}
	kS = base.I64_extend_i32_u(cg) + 2629746000
	kT = 86400000
	kU = base.I64_div_u_s(kS, kT)
	bK = bJ + kU
	aM = ce + 1
	bo = cf
	ch = base.I32_wrap_i64(kS - kU*kT)
dX:
	fT = fS - 1743524420
	fU = 86400000
	fV = base.I32_div_u_s(fT, fU)
	fW = fT - fV*fU
	eF = a8 + base.I64_extend_i32_u(fV)
	fX = 0
	if base.B2i32(bo|base.B2i32(bK < eF) == fX)|base.B2i32(aM < fX) != 0 {
		bJ = bK
		a8 = eF
		ce = aM
		fS = fW
		cf = bo
		cg = ch
		goto dV
	}
	kV = 0
	*(*int64)(unsafe.Add(a, uint32(l)+5)) = kV
	*(*int64)(unsafe.Add(a, uint32(l))) = kV
	fY = 0
	if uint32(aM) <= 11 {
		goto dY
	}
	f7 = fY
	f8 = U
	f9 = U
	ga = U
	gb = U
	gc = U
	gd = U
dZ:
	*(*int32)(unsafe.Add(a, uint32(fR))) = l2
	ge = f8 | (base.I32_wrap_i64(eA*32403+kE-(kF+kG)+a8)<<17+2118123520)&8257536 | gd | gc | f9 | f7 | gb
	nw = int32(uint32(ge) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b+86))) = uint8(nw)
	nx = ge&65280 | ga&255
	*(*uint16)(unsafe.Add(a, uint32(fR)+4)) = uint16(nx)
	goto z
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = l2
	aF = 0
	aG = 134217728
	aH = -576460752303423488
	goto n
bR:
	cc = 1
	if k != 2 {
		aF = cc
		aG = h
		aH = f
		goto n
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if nf != 98 {
		aF = cc
		aG = h
		aH = f
		goto n
	}
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ng != 101 {
		aF = cc
		aG = h
		aH = f
		goto n
	}
	goto bS
bT:
	nh = base.I32_rem_s(bn, int32(25))
	if nh != 0 {
		goto d0
	}
	fG = 15
d1:
	if fG&bn != 0 {
		goto d2
	}
	fH = 29
d3:
	fI = fH
	goto bU
d0:
	fG = 3
	goto d1
d2:
	fH = 28
	goto d3
dT:
	fO = fN * 3
	pG = int64(*(*uint8)(unsafe.Add(a, uint32(fO)+uint32(_consts[2]))))
	pH = int64(*(*uint16)(unsafe.Add(a, uint32(fO)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(l2) | (pG<<48 | pH<<32)
	goto z
dU:
	fQ = fP * 3
	pI = int64(*(*uint8)(unsafe.Add(a, uint32(fQ)+uint32(_consts[4]))))
	pJ = int64(*(*uint16)(unsafe.Add(a, uint32(fQ)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(l2) | (pI<<48 | pJ<<32)
	goto z
dW:
	bK = bJ
	aM = ce
	bo = 1
	ch = cg
	goto dX
dY:
	eG = bK
	eH = eF
	eI = a8
	cj = fY
	ck = aM
	cl = fW
	cn = bo
	cp = ch
	cq = U
	bL = eG
	a9 = eH
	kW = eI
	ci = cj
	aN = ck
	fZ = cl
	cm = cn
	co = cp
	f0 = cq
d4:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	f1 = aN + ci&1
	if uint32(f1) <= 12 {
		goto d5
	}
d6:
	if base.B2i32(bL < a9)|cm != 0 {
		goto d7
	}
	cr = 1
	eJ = bL
	cs = cr
	ct = aN
	cu = cr
	f2 = co
	cv = aN + cr
d8:
	f3 = fZ - 1743524420
	f4 = 86400000
	f5 = base.I32_div_u_s(f3, f4)
	k0 = a9 + base.I64_extend_i32_u(f5)
	if base.B2i32(cu|base.B2i32(eJ < k0) == 0)|base.B2i32(ct < 12) != 0 {
		eG = eJ
		eH = k0
		eI = a9
		cj = cs
		ck = ct
		cl = f3 - f5*f4
		cn = cu
		cp = f2
		cq = cv
		bL = eG
		a9 = eH
		kW = eI
		ci = cj
		aN = ck
		fZ = cl
		cm = cn
		co = cp
		f0 = cq
		goto d4
	}
	if cs&1 != 0 {
		goto d9
	}
	f6 = 0
ea:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	np = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+7)))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(l)+10)))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+11)))
	f7 = nv << 11
	f8 = f6
	f9 = ns << 10
	ga = nj | nk<<1 | nl<<2 | nm<<3 | nn<<4 | no<<5 | np<<6 | nq<<7
	gb = nr << 12
	gc = nt << 9
	gd = nu << 8
	goto dZ
d5:
	*(*uint8)(unsafe.Add(a, uint32(l+f1))) = uint8(base.B2i32(a9-kW == 30))
	goto d6
d7:
	kX = base.I64_extend_i32_u(co) + 2629746000
	kY = 86400000
	kZ = base.I64_div_u_s(kX, kY)
	eJ = bL + kZ
	cs = ci
	ct = aN + 1
	cu = cm
	f2 = base.I32_wrap_i64(kX - kZ*kY)
	cv = f0
	goto d8
d9:
	f6 = cv & 255 << 13
	goto ea
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+93)) = -134217728
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = l2
	aC = 0
	aD = 134217728
	goto o
dM:
	cw = 1
	if k != 2 {
		aC = cw
		aD = h
		goto o
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ny != 97 {
		aC = cw
		aD = h
		goto o
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if nz != 109 {
		aC = cw
		aD = h
		goto o
	}
	goto dN
dO:
	gl = 6
	goto dP
dQ:
	cy = 30
	goto dR
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+93)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = g
	aC = 0
	aD = cy
	goto o
dE:
	gr = gq * 3
	pK = int64(*(*uint8)(unsafe.Add(a, uint32(gr)+uint32(_consts[6]))))
	pL = int64(*(*uint16)(unsafe.Add(a, uint32(gr)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(l2) | (pK<<48 | pL<<32)
	goto C
dF:
	gt = gs * 3
	pM = int64(*(*uint8)(unsafe.Add(a, uint32(gt)+uint32(_consts[4]))))
	pN = int64(*(*uint16)(unsafe.Add(a, uint32(gt)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(l2) | (pM<<48 | pN<<32)
	goto C
dH:
	bP = bO
	aO = cA
	bp = 1
	cD = cC
	goto dI
dJ:
	eQ = bP
	eR = eP
	eS = ba
	cF = gB
	cG = aO
	cH = gz
	cJ = bp
	cL = cD
	cM = V
	bQ = eQ
	bb = eR
	ll = eS
	cE = cF
	aP = cG
	gC = cH
	cI = cJ
	cK = cL
	gD = cM
eb:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	gE = aP + cE&1
	if uint32(gE) <= 12 {
		goto ec
	}
ed:
	if base.B2i32(bQ < bb)|cI != 0 {
		goto ee
	}
	cN = 1
	eT = bQ
	cO = cN
	cP = aP
	cQ = cN
	gF = cK
	cR = aP + cN
ef:
	gG = gC - 1743524420
	gH = 86400000
	gI = base.I32_div_u_s(gG, gH)
	lp = bb + base.I64_extend_i32_u(gI)
	if base.B2i32(cQ|base.B2i32(eT < lp) == 0)|base.B2i32(cP < 12) != 0 {
		eQ = eT
		eR = lp
		eS = bb
		cF = cO
		cG = cP
		cH = gG - gI*gH
		cJ = cQ
		cL = gF
		cM = cR
		bQ = eQ
		bb = eR
		ll = eS
		cE = cF
		aP = cG
		gC = cH
		cI = cJ
		cK = cL
		gD = cM
		goto eb
	}
	if cO&1 != 0 {
		goto eg
	}
	gJ = 0
eh:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+7)))
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+10)))
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(n)+11)))
	gK = nN << 11
	gL = gJ
	gM = nK << 10
	gN = nB | nC<<1 | nD<<2 | nE<<3 | nF<<4 | nG<<5 | nH<<6 | nI<<7
	gO = nJ << 12
	gP = nL << 9
	gQ = nM << 8
	goto dK
ec:
	*(*uint8)(unsafe.Add(a, uint32(n+gE))) = uint8(base.B2i32(bb-ll == 30))
	goto ed
ee:
	lm = base.I64_extend_i32_u(cK) + 2629746000
	ln = 86400000
	lo = base.I64_div_u_s(lm, ln)
	eT = bQ + lo
	cO = cE
	cP = aP + 1
	cQ = cI
	gF = base.I32_wrap_i64(lm - lo*ln)
	cR = gD
	goto ef
eg:
	gJ = cR & 255 << 13
	goto eh
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = l2
	ap = 0
	aq = 134217728
	au = -576460752303423488
	goto i
dx:
	aR = 1
	if aQ&aR != 0 {
		goto ei
	}
	if k != 2 {
		ap = aR
		aq = aQ
		au = f
		goto i
	}
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if nQ != 97 {
		ap = aR
		aq = aQ
		au = f
		goto i
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gS != 109 {
		gT = gS
		cS = 0
		goto an
	}
	bq = l2 - 276
	goto am
an:
	if cS|base.B2i32(gT&255 != 97) != 0 {
		ap = aR
		aq = cS
		au = f
		goto i
	}
	bq = l2 - 5776
	goto am
ej:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	gT = nR
	cS = base.B2i32(nS != 97)
	goto an
ei:
	if k == 2 {
		goto ej
	}
	ap = aR
	aq = aQ
	au = f
	goto i
dy:
	gU = -5776
	goto dz
dA:
	g1 = 6
	goto dB
dC:
	cV = 30
	goto dD
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = l2
	B = 0
	C = 134217728
	G = -576460752303423488
	goto d
ek:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if nZ == 100 {
		aB = l2
		goto D
	}
	B = W
	C = h
	G = f
	goto d
el:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if nY != 101 {
		B = W
		C = h
		G = f
		goto d
	}
	aB = l2
	goto D
dv:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if nV != 98 {
		B = W
		C = h
		G = f
		goto d
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if nW != 99 {
		B = W
		C = h
		G = f
		goto d
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if nX == 101 {
		goto W
	}
	B = W
	C = h
	G = f
	goto d
du:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch nT - 97 {
	case 0:
		goto ek
	case 1:
	case 2:
		goto el
	default:
		B = W
		C = h
		G = f
		goto d
	}
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if nU != 99 {
		B = W
		C = h
		G = f
		goto d
	}
	goto W
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = l2
	j5 = 134217728
	mV = -576460752303423488
	goto X
de:
	aS = 0
	cW = 1
	if k != 2 {
		a2 = cW
		a3 = aS
		bg = f
		goto t
	}
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if n0 != 97 {
		a2 = cW
		a3 = aS
		bg = f
		goto t
	}
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if n1 != 109 {
		a2 = cW
		a3 = aS
		bg = f
		goto t
	}
	lq = base.I64_extend_i32_s(l2)*235 - 234
	lr = 19
	ls = base.I64_div_s(lq, lr)
	lt = 63
	lu = 181440
	lv = base.I64_rem_s(((lq-ls*lr)>>(uint(lt)%64)+ls)*765433+31524, lu)
	eU = lv>>(uint(lt)%64)&lu + lv
	g2 = 19
	g3 = base.I32_rem_s(l2, g2)
	g4 = g3>>31&g2 + g3
	if uint32(g4) <= 18 {
		goto em
	}
en:
	ab = 1
	cY = 71280
	cZ = 45360
	c0 = 22091
	c1 = 90335
	aT = 151691
ao:
	ha = 7
	hb = 0
	if 174959 < eU {
		c2 = hb
		c3 = ha
		goto ap
	}
	ac = base.I32_wrap_i64(eU)
	if ac < c0 {
		c2 = hb
		c3 = ha
		goto ap
	}
	if ab != 0 {
		goto eo
	}
	hc = 1
ep:
	if uint32(ac) < uint32(cZ) {
		w = hc
		goto v
	}
	if ab != 0 {
		goto eq
	}
	hd = 2
er:
	if uint32(ac) < uint32(cY) {
		w = hd
		goto v
	}
	if ab != 0 {
		goto es
	}
	he = 3
et:
	if uint32(ac) < uint32(c1) {
		w = he
		goto v
	}
	if ab != 0 {
		goto eu
	}
	hf = 4
ev:
	if uint64(eU) < 123120 {
		w = hf
		goto v
	}
	n2 = base.B2i32(uint32(ac) < uint32(aT))
	if uint32(ac) < uint32(aT) {
		goto ew
	}
	hg = 13
ex:
	if uint32(ac) < uint32(aT) {
		goto ey
	}
	hh = 6
ez:
	c2 = hh
	c3 = hg
ap:
	if ab != 0 {
		goto eA
	}
	hi = c2
eB:
	w = hi
	goto v
aq:
	ab = aS
	cY = g7
	cZ = g9
	c0 = g5
	c1 = g8
	aT = 139524
	goto ao
eC:
	g9 = 45360
	goto aq
em:
	g5 = 9924
	g6 = 42709
	g7 = 61764
	g8 = 113604
	cX = int32(1) << (uint(g4) % 32)
	if cX&37394 != 0 {
		ab = aS
		cY = g7
		cZ = g6
		c0 = g5
		c1 = g8
		aT = 130008
		goto ao
	}
	if cX&74788 != 0 {
		goto eC
	}
	if cX&262272 != 0 {
		g9 = g6
		goto aq
	}
	goto en
eo:
	hc = 8
	goto ep
eq:
	hd = 9
	goto er
es:
	he = 10
	goto et
eu:
	hf = 11
	goto ev
ew:
	hg = 12
	goto ex
ey:
	hh = 5
	goto ez
eA:
	hi = c3
	goto eB
ar:
	c5 = ho
	c6 = hq
	c7 = hr
	c8 = hp
	c9 = hm
	aU = 139524
	goto al
eD:
	hr = 45360
	goto ar
df:
	hm = 9924
	hn = 42709
	ho = 61764
	hp = 113604
	hq = 0
	c4 = int32(1) << (uint(hl) % 32)
	if c4&37394 != 0 {
		c5 = ho
		c6 = hq
		c7 = hn
		c8 = hp
		c9 = hm
		aU = 130008
		goto al
	}
	if c4&74788 != 0 {
		goto eD
	}
	if c4&262272 != 0 {
		hr = hn
		goto ar
	}
	goto dg
dh:
	ae = 8
	af = 1
	goto r
di:
	ae = 9
	af = 2
	goto r
dj:
	ae = 10
	af = 3
	goto r
dk:
	ae = 11
	af = 4
	goto r
dl:
	hu = 12
	goto dm
dn:
	hv = 5
	goto do
dp:
	hw = ae
	goto dq
as:
	hF = 255
	dc = ag & hF
	hG = 6
	switch (base.B2i32(uint32(hG) < uint32(dc)) - base.B2i32(uint32(dc) < uint32(hG))) & hF {
	case 0:
		az = dc
		aA = ag
		ao = 30
		goto p
	case 1:
		goto eE
	default:
	}
	em = ag
	an = ag
	goto J
ds:
	if c&255 != 77 {
		goto u
	}
	hD = da + hy*10
	if 12 <= uint32((hD-17)&255) {
		goto u
	}
	hE = hD - 16
	db = hE + base.B2i32(5 < uint32(hE&255))&base.B2i32(6 < uint32(w))
	if uint32(w) < 7 {
		em = db
		an = db
		goto J
	}
	ag = db
	goto as
dr:
	hC = 255
	if base.B2i32(c&hC != 77)|base.B2i32(hA != 76)|base.B2i32((da+hy*10)&hC != 21) != 0 {
		goto u
	}
	if uint32(w) < 7 {
		goto u
	}
	ag = 6
	goto as
eE:
	em = ag - 1
	an = ag
	goto J
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+93)) = -134217728
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = l2
	N = 0
	O = 134217728
	goto h
c7:
	av = 1
	if k != 5 {
		N = av
		O = h
		goto h
	}
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if n4 != 115 {
		N = av
		O = h
		goto h
	}
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if n5 != 104 {
		N = av
		O = h
		goto h
	}
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if n6 != 97 {
		N = av
		O = h
		goto h
	}
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if n7 != 107 {
		N = av
		O = h
		goto h
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if n8 != 97 {
		N = av
		O = h
		goto h
	}
	goto c8
c9:
	hN = l2 + 78
	n9 = base.I32_rem_s(hN, int32(25))
	if n9 != 0 {
		goto eF
	}
	hO = 15
eG:
	de = base.B2i32(hO&hN == 0)
	goto da
eF:
	hO = 3
	goto eG
db:
	df = 31
	goto dc
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = l2
	al = 0
	am = 134217728
	at = -576460752303423488
	goto j
c5:
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ob != 104 {
		al = bs
		am = br
		at = f
		goto j
	}
	bC = 1 - l2
	goto ac
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = l2
	aj = 0
	ak = 134217728
	as = -576460752303423488
	goto k
c3:
	od = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if od != 104 {
		aj = bu
		ak = bt
		as = f
		goto k
	}
	eg = 1 - l2
	goto K
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = l2
	ah = 0
	ai = 134217728
	ar = -576460752303423488
	goto l
cU:
	bv = 0
	bw = 1
	if k != 2 {
		ah = bw
		ai = bv
		ar = f
		goto l
	}
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch oe - 97 {
	case 0:
		goto cl
	case 1:
	default:
		ah = bw
		ai = bv
		ar = f
		goto l
	}
	of = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if of != 104 {
		ah = bw
		ai = bv
		ar = f
		goto l
	}
	ay = 1 - l2
	goto af
cV:
	og = int32(*(*uint16)(unsafe.Add(a, uint32(hP<<1)+uint32(_consts[8]))))
	bB = l2
	a1 = og
	goto E
cW:
	lF = eX
	goto cX
cY:
	dg = 3413
	goto cZ
c0:
	hU = dg | 4096
	goto c1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+93)) = -134217728
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = l2
	z = 0
	A = 134217728
	goto e
cP:
	X = 1
	if k != 7 {
		z = X
		A = h
		goto e
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if oh != 100 {
		z = X
		A = h
		goto e
	}
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if oi != 101 {
		z = X
		A = h
		goto e
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if oj != 102 {
		z = X
		A = h
		goto e
	}
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if ok != 97 {
		z = X
		A = h
		goto e
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ol != 117 {
		z = X
		A = h
		goto e
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if om != 108 {
		z = X
		A = h
		goto e
	}
	on = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if on != 116 {
		z = X
		A = h
		goto e
	}
	goto cQ
cR:
	oo = base.I32_rem_s(l2, int32(25))
	if oo != 0 {
		goto eH
	}
	h1 = 15
eI:
	if h1&l2 != 0 {
		goto eJ
	}
	h2 = 29
eK:
	dh = h2
	goto cS
eH:
	h1 = 3
	goto eI
eJ:
	h2 = 28
	goto eK
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+93)) = -134217728
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = l2
	aw = 0
	ax = 134217728
	goto q
ct:
	dm = 1
	if k != 2 {
		aw = dm
		ax = h
		goto q
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if op != 97 {
		aw = dm
		ax = h
		goto q
	}
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if oq != 112 {
		aw = dm
		ax = h
		goto q
	}
	goto cu
L:
	lK = 33
	lL = base.I64_rem_s(base.I64_extend_i32_s(l2)*25+11, lK)
	is = base.B2i32(uint64(lL>>63&lK+lL) < 8)
	goto cL
cv:
	dp = 39
	goto cw
cx:
	dq = dp
	goto cy
cz:
	dr = dq
	goto cA
cB:
	ds = dr
	goto cC
cD:
	dt = ds
	goto cE
cF:
	du = dt
	goto cG
cH:
	ii = du
	goto cI
cJ:
	if l2 == 1502 {
		goto L
	}
	if 2489 <= uint32(l2) {
		goto eL
	}
	dv = 0
eM:
	ij = dv + 19
	oy = *(*int32)(unsafe.Add(a, uint32(ij<<2)+uint32(_consts[1])))
	if oy < l2 {
		goto eN
	}
	dw = dv
eO:
	ik = dw + 10
	oz = *(*int32)(unsafe.Add(a, uint32(ik<<2)+uint32(_consts[1])))
	if oz < l2 {
		goto eP
	}
	dx = dw
eQ:
	il = dx + 5
	oA = *(*int32)(unsafe.Add(a, uint32(il<<2)+uint32(_consts[1])))
	if oA < l2 {
		goto eR
	}
	dy = dx
eS:
	im = 2
	in = dy + im
	oB = *(*int32)(unsafe.Add(a, uint32(in<<(uint(im)%32))+uint32(_consts[1])))
	if oB < l2 {
		goto eT
	}
	dz = dy
eU:
	io = dz + 1
	oC = *(*int32)(unsafe.Add(a, uint32(io<<2)+uint32(_consts[1])))
	if oC < l2 {
		goto eV
	}
	dA = dz
eW:
	ip = dA + 1
	oD = *(*int32)(unsafe.Add(a, uint32(ip<<2)+uint32(_consts[1])))
	if oD < l2 {
		goto eX
	}
	iq = dA
eY:
	oE = *(*int32)(unsafe.Add(a, uint32(iq<<2)+uint32(_consts[1])))
	if oE != l2-1 {
		goto L
	}
	ir = 1
	goto cK
eL:
	dv = 39
	goto eM
eN:
	dw = ij
	goto eO
eP:
	dx = ik
	goto eQ
eR:
	dy = il
	goto eS
eT:
	dz = in
	goto eU
eV:
	dA = io
	goto eW
eX:
	iq = ip
	goto eY
cM:
	it = 30
	goto cN
co:
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = l2
	x = 0
	y = 134217728
	F = -576460752303423488
	goto f
cp:
	Y = 1
	switch k - 3 {
	case 0:
		goto eZ
	case 1:
	default:
		x = Y
		y = h
		F = f
		goto f
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if oI != 98 {
		x = Y
		y = h
		F = f
		goto f
	}
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if oJ != 114 {
		x = Y
		y = h
		F = f
		goto f
	}
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if oK != 111 {
		x = Y
		y = h
		F = f
		goto f
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if oL != 99 {
		x = Y
		y = h
		F = f
		goto f
	}
	aV = 1912 - l2
	goto aj
eZ:
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if oF != 114 {
		x = Y
		y = h
		F = f
		goto f
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if oG != 111 {
		x = Y
		y = h
		F = f
		goto f
	}
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if oH != 99 {
		x = Y
		y = h
		F = f
		goto f
	}
	aV = l2 + 1911
	goto aj
cq:
	oM = base.I32_rem_s(aV, int32(25))
	if oM != 0 {
		goto e0
	}
	iA = 15
e1:
	if iA&aV != 0 {
		goto e2
	}
	iB = 29
e3:
	dB = iB
	goto cr
e0:
	iA = 3
	goto e1
e2:
	iB = 28
	goto e3
cf:
	bU = bT
	aX = dC
	bz = 1
	dF = dE
	goto cg
ch:
	e4 = bU
	e5 = e3
	e6 = bc
	dH = iL
	dI = aX
	dJ = iJ
	dL = bz
	dN = dF
	dO = Z
	bV = e4
	bd = e5
	mc = e6
	dG = dH
	aY = dI
	iM = dJ
	dK = dL
	dM = dN
	iN = dO
e4:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	iO = aY + dG&1
	if uint32(iO) <= 12 {
		goto e5
	}
e6:
	if base.B2i32(bV < bd)|dK != 0 {
		goto e7
	}
	dP = 1
	e7 = bV
	dQ = dP
	dR = aY
	dS = dP
	iP = dM
	dT = aY + dP
e8:
	iQ = iM - 1743524420
	iR = 86400000
	iS = base.I32_div_u_s(iQ, iR)
	mg = bd + base.I64_extend_i32_u(iS)
	if base.B2i32(dS|base.B2i32(e7 < mg) == 0)|base.B2i32(dR < 12) != 0 {
		e4 = e7
		e5 = mg
		e6 = bd
		dH = dQ
		dI = dR
		dJ = iQ - iS*iR
		dL = dS
		dN = iP
		dO = dT
		bV = e4
		bd = e5
		mc = e6
		dG = dH
		aY = dI
		iM = dJ
		dK = dL
		dM = dN
		iN = dO
		goto e4
	}
	if dQ&1 != 0 {
		goto e9
	}
	iT = 0
fa:
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+10)))
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+11)))
	iU = o5 << 11
	iV = iT
	iW = o2 << 10
	iX = oT | oU<<1 | oV<<2 | oW<<3 | oX<<4 | oY<<5 | oZ<<6 | o0<<7
	iY = o1 << 12
	iZ = o3 << 9
	i0 = o4 << 8
	goto ci
e5:
	*(*uint8)(unsafe.Add(a, uint32(o+iO))) = uint8(base.B2i32(bd-mc == 30))
	goto e6
e7:
	md = base.I64_extend_i32_u(dM) + 2629746000
	me = 86400000
	mf = base.I64_div_u_s(md, me)
	e7 = bV + mf
	dQ = dG
	dR = aY + 1
	dS = dK
	iP = base.I32_wrap_i64(md - mf*me)
	dT = iN
	goto e8
e9:
	iT = dT & 255 << 13
	goto fa
b9:
	bZ = bY
	aZ = dU
	bA = 1
	dX = dW
	goto ca
cb:
	fe = bZ
	ff = fd
	fg = be
	dZ = i9
	d0 = aZ
	d1 = i7
	d3 = bA
	d5 = dX
	d6 = aa
	b0 = fe
	bf = ff
	mB = fg
	dY = dZ
	a0 = d0
	ja = d1
	d2 = d3
	d4 = d5
	jb = d6
fb:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	jc = a0 + dY&1
	if uint32(jc) <= 12 {
		goto fc
	}
fd:
	if base.B2i32(b0 < bf)|d2 != 0 {
		goto fe
	}
	d7 = 1
	fh = b0
	d8 = d7
	d9 = a0
	ea = d7
	jd = d4
	eb = a0 + d7
ff:
	je = ja - 1743524420
	jf = 86400000
	jg = base.I32_div_u_s(je, jf)
	mF = bf + base.I64_extend_i32_u(jg)
	if base.B2i32(ea|base.B2i32(fh < mF) == 0)|base.B2i32(d9 < 12) != 0 {
		fe = fh
		ff = mF
		fg = bf
		dZ = d8
		d0 = d9
		d1 = je - jg*jf
		d3 = ea
		d5 = jd
		d6 = eb
		b0 = fe
		bf = ff
		mB = fg
		dY = dZ
		a0 = d0
		ja = d1
		d2 = d3
		d4 = d5
		jb = d6
		goto fb
	}
	if d8&1 != 0 {
		goto fg
	}
	jh = 0
fh:
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+7)))
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(p)+10)))
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+11)))
	ji = pl << 11
	jj = jh
	jk = pi << 10
	jl = o9 | pa<<1 | pb<<2 | pc<<3 | pd<<4 | pe<<5 | pf<<6 | pg<<7
	jm = ph << 12
	jn = pj << 9
	jo = pk << 8
	goto cc
fc:
	*(*uint8)(unsafe.Add(a, uint32(p+jc))) = uint8(base.B2i32(bf-mB == 30))
	goto fd
fe:
	mC = base.I64_extend_i32_u(d4) + 2629746000
	mD = 86400000
	mE = base.I64_div_u_s(mC, mD)
	fh = b0 + mE
	d8 = dY
	d9 = a0 + 1
	ea = d2
	jd = base.I32_wrap_i64(mC - mE*mD)
	eb = jb
	goto ff
fg:
	jh = eb & 255 << 13
	goto fh
bY:
	mG = 227015
	goto bZ
b0:
	mK = fj
	goto b1
b2:
	ec = 3413
	goto b3
b4:
	jv = ec | 4096
	goto b5
bu:
	po = int32(*(*uint16)(unsafe.Add(a, uint32(jw<<1)+uint32(_consts[8]))))
	bB = ay
	a1 = po
	goto E
bv:
	mO = fl
	goto bw
bx:
	ed = 3413
	goto by
bz:
	jB = ed | 4096
	goto bA
ae:
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(ee)
	ah = 2
	ai = 0
	ar = 0
	goto l
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = g
	ah = 0
	ai = jH
	ar = 4294967296
	goto l
ad:
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(jM)
	aj = 2
	ak = 0
	as = f
	goto k
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = g
	aj = 0
	ak = jP
	as = 4294967296
	goto k
bk:
	mP = 30
	goto bl
bm:
	ej = 3413
	goto bn
bo:
	mQ = 227015
	goto bp
bq:
	jU = ej | 4096
	goto br
ab:
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(j1)
	al = 2
	am = 0
	at = 0
	goto j
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = g
	al = 0
	am = j4
	at = 4294967296
	goto j
bi:
	if P != 3 {
		az = P
		aA = an
		ao = bD
		goto p
	}
	if int32(1)<<(uint(w)%32)&11102 == 0 {
		goto Y
	}
	az = P
	aA = an
	ao = bD
	goto p
V:
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(ka)
	B = 2
	C = j9
	G = f
	goto d
be:
	pp = base.I32_rem_s(aB, int32(25))
	if pp != 0 {
		goto fi
	}
	kc = 15
fj:
	if kc&aB != 0 {
		goto fk
	}
	kd = 29
fl:
	en = kd
	goto bf
fi:
	kc = 3
	goto fj
fk:
	kd = 28
	goto fl
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = g
	B = 0
	C = kf
	G = 4294967296
	goto d
at:
	kh = 8
	ep = cz + int32(uint32(c)>>(uint(kh)%32))*10 - 16
	ki = ep & 255
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+86)))
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	kj = pq<<3&kh | int32(uint32(pr)>>5)
	if kj != 0 {
		goto fm
	}
	bE = 14
fn:
	if ki == (bE-1)&255 {
		goto fo
	}
	kk = 0
fp:
	if kk == 0 {
		goto fq
	}
	eq = bE
fr:
	mW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	er = 1
	kl = int32(uint32(base.I32_wrap_i64(int64(uint64(mW)>>32))&65535)>>(uint((eq-er)&15)%32))&er + 29
	if uint32((g-er)&255) < uint32(kl) {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+93)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = g
	km = kl
	kn = 0
	goto T
bc:
	if base.B2i32(c&255 != 77)|base.B2i32(gp != 76) != 0 {
		goto B
	}
	eo = 1
	goto at
bd:
	if c&255 != 77 {
		goto B
	}
	eo = 0
	goto at
fm:
	bE = kj
	goto fn
fo:
	kk = eo
	goto fp
fq:
	if base.B2i32(uint32((ep-13)&255) < 244)|eo != 0 {
		goto B
	}
	eq = ep + base.B2i32(uint32(bE) <= uint32(ki))
	goto fr
au:
	kp = 8
	et = cd + int32(uint32(c)>>(uint(kp)%32))*10 - 16
	kq = et & 255
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(b)+86)))
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	kr = ps<<3&kp | int32(uint32(pt)>>5)
	if kr != 0 {
		goto fs
	}
	bG = 14
ft:
	if kq == (bG-1)&255 {
		goto fu
	}
	ks = 0
fv:
	if ks == 0 {
		goto fw
	}
	eu = bG
fx:
	mX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	ev = 1
	kt = int32(uint32(base.I32_wrap_i64(int64(uint64(mX)>>32))&65535)>>(uint((eu-ev)&15)%32))&ev + 29
	if uint32((g-ev)&255) < uint32(kt) {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+93)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+89)) = g
	ku = kt
	kv = 0
	goto R
a9:
	if base.B2i32(c&255 != 77)|base.B2i32(fM != 76) != 0 {
		goto y
	}
	es = 1
	goto au
ba:
	if c&255 != 77 {
		goto y
	}
	es = 0
	goto au
fs:
	bG = kr
	goto ft
fu:
	ks = es
	goto fv
fw:
	if base.B2i32(uint32((et-13)&255) < 244)|es != 0 {
		goto y
	}
	eu = et + base.B2i32(uint32(bG) <= uint32(kq))
	goto fx
a7:
	m.StepsLeft = d - 1
	Fn193(m, 4, 20)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	py = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch py - 12 {
	case 0:
		goto fy
	case 1:
		goto fz
	default:
	}
m:
	if i == -1 {
		goto av
	}
	kB = 1
	pF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i)+4)), base.Ui32(kB)))
	if pF != kB {
		goto av
	}
	m.StepsLeft = d - 1
	Fn1062(m, i)
	a = m.M
	d = m.StepsLeft
av:
	goto a6
aw:
	m.StepsLeft = d - 1
	Fn278(m, kA)
	a = m.M
	d = m.StepsLeft
	goto m
fz:
	ey = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ey == 0 {
		goto m
	}
	pC = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if pC != 0 {
		goto fA
	}
fB:
	if ey == 25338986 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 25338986
	ez = ey - 8
	pE = *(*int32)(unsafe.Add(a, uint32(ez)))
	kz = pE - 1
	*(*int32)(unsafe.Add(a, uint32(ez))) = kz
	if kz != 0 {
		goto m
	}
	kA = ez
	goto aw
fy:
	ew = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ew == 0 {
		goto m
	}
	pz = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if pz != 0 {
		goto fC
	}
fD:
	if ew == 25338986 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 25338986
	ex = ew - 8
	pB = *(*int32)(unsafe.Add(a, uint32(ex)))
	ky = pB - 1
	*(*int32)(unsafe.Add(a, uint32(ex))) = ky
	if ky == 0 {
		kA = ex
		goto aw
	}
	goto m
fC:
	pA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = d - 1
	Fn1062(m, pA)
	a = m.M
	d = m.StepsLeft
	goto fD
fA:
	pD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = d - 1
	Fn1062(m, pD)
	a = m.M
	d = m.StepsLeft
	goto fB
}
func Fn923(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	m.Wasi_snapshot_preview1.Proc_exit(m, l0)
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2195(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b5, kh, e, e1, e2, b6, a2, a3, e3, a4, e4, b7, e5, e6, e7, e8 int32
	var e9, E, b8, fa, fb, b9, fc, fd, ca, fe, ff, cb, fg, fh, fi, z int32
	var a5, cc, cd, ce, fj, fk, cf, cg, ch, a6, fl, ci, cj, fm, a7, O int32
	var ck, cl, fn, fo, fp, fq, fr, cm, cn, fs, ft, az, ki, fu, P, a8 int32
	var fv, kj, fw, kk, fx, kl, fy, co, aA, fz, fA, aB, cp, fB, fC, fD int32
	var Q, a9, fE, fF, km, fG, fH, kn, ko, fI, fJ, fK, fL, kp, cq, fM int32
	var R, ba, c, S, u, F, A, T, U, V, bb, aC, aD, aE, bc, f int32
	var kq, d, W, cr, fN, cs, ct, fO, fP, fQ, X, bd, be, cu, fR, fS int32
	var fT, bf, Y, cv, fU, fV, fW, fX, aF, fY, fZ, v, cw, f0, cx, f1 int32
	var cy, f2, kr, G, Z, aa, cz, f3, cA, cB, f4, f5, cC, f6, cD, cE int32
	var cF, cG, f7, f8, aG, ks, f9, cH, kt, ga, gb, gc, cI, aH, cJ, gd int32
	var ge, gf, gg, gh, gi, aI, gj, g, cK, ab, cL, gk, gl, gm, gn, ac int32
	var cM, gp, gq, gr, ad, cN, cO, gs, gt, gu, B, cP, gv, gw, ku, kv int32
	var kw, kx, gx, cQ, gy, ky, gz, bg, gA, kz, kA, ae, cR, C, gB, aJ int32
	var cS, gC, gD, gE, cT, k, gF, gG, gH, aK, cU, cV, gI, gJ, gK, gL int32
	var bh, gM, gN, bi, gO, gP, gQ, kB, H, af, ag, cW, gR, cX, cY, gS int32
	var gT, cZ, gU, c0, c1, c2, c3, gV, gW, aL, kC, gX, c4, kD, gY, gZ int32
	var kE, kF, ah, ai, c5, g0, aM, c6, g1, g2, g3, kG, kH, kI, o, kJ int32
	var kK, c7, g4, c8, g5, c9, g6, da, g7, db, g8, dc, g9, dd, ha, kL int32
	var hb, aN, kM, kN, hc, kO, kP, bj, kQ, kR, kS, kT, hd, kU, kV, kW int32
	var de, kX, aO, kY, kZ, he, k0, k1, hf, bk, k2, k3, k4, k5, hg, k6 int32
	var k7, k8, df, k9, aP, la, lb, hh, lc, ld, hi, dg, hj, hk, dh, bl int32
	var aQ, le, lf, lg, hl, lh, li, lj, di, lk, ll, lm, hm, ln, lo, dj int32
	var hn, dk, ho, lp, dl, hp, dm, dn, lq, hq, aj, lr, ls, lt, hr, lu int32
	var lv, lw, do, lx, ly, lz, hs, lA, lB, dp, ht, hu, bm, dq, aR, lC int32
	var lD, lE, hv, lF, lG, lH, dr, lI, lJ, lK, hw, lL, lM, hx, bn, hy int32
	var hz, ds, bo, lN, lO, lP, hA, lQ, lR, hB, bp, dt, bq, lS, hC, p int32
	var j, lT, lU, lV, lW, lX, lY, lZ, ak, l2, l3, l4, hD, l5, hE, l6 int32
	var l7, l8, du, al, l9, ma, mb, hF, mc, md, me, mf, hG, mg, br, mh int32
	var dv, hH, am, hI, dw, dx, dy, dz, hJ, hK, hL, dA, hM, dB, dC, dD int32
	var bs, hN, hO, h, i, hP, dE, bt, hQ, hR, dF, hS, bu, hT, hU, mi int32
	var dG, hV, dH, hW, hX, dI, hY, mj, w, dJ, hZ, h0, dK, aS, dL, h1 int32
	var h2, h3, h4, h5, h6, bv, h7, x, h8, h9, dM, aT, dN, ia, ib, ic int32
	var id, ie, ig, bw, ih, ii, ij, ik, il, dO, im, dP, bx, in, io, ip int32
	var mk, I, an, ao, dQ, iq, dR, dS, ir, is, dT, it, dU, dV, dW, dX int32
	var iu, iv, aU, ml, iw, dY, mm, ix, mn, by, ap, dZ, iy, aV, d0, iz int32
	var iA, iB, aq, d1, iC, aW, d2, iD, iE, iF, mo, mp, iG, d3, bz, mq int32
	var iH, iI, mr, ar, ms, mt, mu, iJ, iK, mv, d4, iL, bA, iM, d5, iN int32
	var mw, bB, d6, bC, mx, iO, d7, bD, my, iP, iQ, y, iR, d8, d9, ea int32
	var iS, iT, iU, eb, iV, ec, mz, mA, mB, iW, mC, mD, mE, ed, mF, mG int32
	var mH, iX, mI, mJ, iY, mK, ee, ef, iZ, bE, i0, bF, i1, eg, eh, mL int32
	var ei, i2, ej, ek, mM, mN, mO, mP, mQ, i3, mR, mS, aX, J, el, bG int32
	var mT, i4, D, s, mU, i5, mV, mW, i6, mX, mY, i7, i8, i9, t, ja int32
	var q, mZ, bH, m0, m1, m2, m3, m4, m5, m6, jb, m7, m8, m9, em, na int32
	var nb, nc, nd, ne, nf, ng, nh, bI, jc, bJ, en, bK, jd, ni, eo, je int32
	var ep, jf, jg, eq, jh, as, bL, ji, jj, bM, nj, nk, jk, nl, nm, jl int32
	var jm, nn, no, jn, er, np, bN, jo, bO, es, bP, jp, nq, et, jq, eu int32
	var jr, js, ev, jt, at, bQ, ju, jv, bR, nr, ns, jw, nt, nu, jx, jy int32
	var nv, nw, jz, ew, l, K, nx, ny, jA, nz, nA, jB, nB, nC, nD, nE int32
	var nF, jC, nG, jD, nH, nI, nJ, ex, nK, nL, nM, jE, nN, nO, nP, jF int32
	var nQ, nR, jG, nS, nT, nU, nV, nW, jH, nX, L, nY, jI, nZ, ey, ez int32
	var jJ, au, jK, eA, eB, eC, eD, jL, jM, jN, eE, jO, eF, eG, eH, bS int32
	var jP, jQ, eI, av, aw, jR, n, r, jS, jT, bT, bU, bV, eJ, eK, eL int32
	var eM, eN, eO, bW, eP, eQ, eR, eS, jU, ax, eT, ay, bX, aY, bY, jV int32
	var bZ, jW, eU, jX, jY, jZ, j0, j1, N, eV, j2, j3, eW, j4, j5, eX int32
	var j6, j7, eY, j8, j9, b0, eZ, e0, aZ, a0, a1, ka, n0, b1, n1, b2 int32
	var b3, n2, b4, n3 int32
	var kb, kc, n4, n5, kd, ke, n6, n7, n8, n9, oa, ob, oc, od, oe, of int64
	var og, oh, oi, oj, ok, ol, kf, kg int64
	b5 = 0
	kh = m.G0
	e = kh - 240
	m.G0 = e
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if e1 == b5 {
		ax = l0
		eT = l1
		ay = e
		goto A
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	b6 = e2
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.StepsLeft = b - 1
	a3 = Fn1018(m, a2)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto B
	}
	e3 = a3 & 3
	if e3 != 0 {
		goto ae
	}
	e9 = a2
af:
	if uint32(a3) < 4 {
		goto B
	}
	E = e9
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if uint32((b8-65)&255) < 26 {
		goto ah
	}
	fa = b8
ai:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(fa)
	fb = E + 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if uint32((b9-65)&255) < 26 {
		goto aj
	}
	fc = b9
ak:
	*(*uint8)(unsafe.Add(a, uint32(fb))) = uint8(fc)
	fd = E + 2
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	if uint32((ca-65)&255) < 26 {
		goto al
	}
	fe = ca
am:
	*(*uint8)(unsafe.Add(a, uint32(fd))) = uint8(fe)
	ff = E + 3
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	if uint32((cb-65)&255) < 26 {
		goto an
	}
	fg = cb
ao:
	*(*uint8)(unsafe.Add(a, uint32(ff))) = uint8(fg)
	fh = E + 4
	if fh != a2+a3 {
		E = fh
		goto ag
	}
B:
	fi = b6 + 4
	if fi != e2+e1<<2 {
		b6 = fi
		goto ad
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if 2 <= uint32(z) {
		goto ap
	}
	cq = z
aq:
	if cq == 0 {
		ax = l0
		eT = l1
		ay = e
		goto A
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	R = l0
	ba = l1
	c = e
	S = b5
	u = e + 44
	F = fM
	A = e + 88
	T = e + 164
	U = e + 216
	V = e + 184
	bb = fM + cq<<2
	aC = e + 152 | 1
	aD = e + 167
	aE = e + 162
	bc = b5
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch kq - 116 {
	case 0:
		goto as
	case 1:
		goto at
	default:
		bT = R
		bU = ba
		bV = c
		eJ = S
		eK = u
		eL = A
		eM = T
		eN = U
		eO = V
		bW = bb
		eP = aC
		eQ = aD
		eR = aE
		eS = bc
	}
C:
	jU = F + 4
	if jU != bW {
		R = bT
		ba = bU
		c = bV
		S = eJ
		u = eK
		F = jU
		A = eL
		T = eM
		U = eN
		V = eO
		bb = bW
		aC = eP
		aD = eQ
		aE = eR
		bc = eS
		goto ar
	}
	ax = bT
	eT = bU
	ay = bV
A:
	bX = 1
	aY = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if aY == 0 {
		aZ = ax
		a0 = ay
		a1 = bX
		goto m
	}
	m.StepsLeft = b - 1
	bY = Fn1018(m, aY)
	a = m.M
	b = m.StepsLeft
	if bY == 0 {
		aZ = ax
		a0 = ay
		a1 = bX
		goto m
	}
	jV = bY & 3
	if jV != 0 {
		goto au
	}
	j1 = aY
av:
	if uint32(bY) < 4 {
		aZ = ax
		a0 = ay
		a1 = bX
		goto m
	}
	N = j1
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if uint32((eV-65)&255) < 26 {
		goto ax
	}
	j2 = eV
ay:
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(j2)
	j3 = N + 1
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(j3))))
	if uint32((eW-65)&255) < 26 {
		goto az
	}
	j4 = eW
aA:
	*(*uint8)(unsafe.Add(a, uint32(j3))) = uint8(j4)
	j5 = N + 2
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(j5))))
	if uint32((eX-65)&255) < 26 {
		goto aB
	}
	j6 = eX
aC:
	*(*uint8)(unsafe.Add(a, uint32(j5))) = uint8(j6)
	j7 = N + 3
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(j7))))
	if uint32((eY-65)&255) < 26 {
		goto aD
	}
	j8 = eY
aE:
	*(*uint8)(unsafe.Add(a, uint32(j7))) = uint8(j8)
	j9 = N + 4
	if j9 != aY+bY {
		N = j9
		goto aw
	}
	aZ = ax
	a0 = ay
	a1 = bX
m:
	*(*uint8)(unsafe.Add(a, uint32(aZ)+2)) = uint8(a1)
	m.G0 = a0 + 240
	m.StepsLeft = b
	return
n:
	n2 = m.G0
	b4 = n2 - 16
	m.G0 = b4
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(b4))) = b2
	m.StepsLeft = b - 1
	n3 = Fn10873(m, 8584077, b4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = n3
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ka = 0
	n0 = m.G0
	b1 = n0 - 16
	m.G0 = b1
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = ka
	*(*int32)(unsafe.Add(a, uint32(b1))) = ka
	m.StepsLeft = b - 1
	n1 = Fn10873(m, 8584077, b1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = n1
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*uint8)(unsafe.Add(a, uint32(b0)+1)) = uint8(e0)
	aZ = b0
	a0 = eZ
	a1 = 0
	goto m
ae:
	a4 = a2
	e4 = e3
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if uint32((b7-65)&255) < 26 {
		goto aG
	}
	e5 = b7
aH:
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(e5)
	e6 = 1
	e7 = a4 + e6
	e8 = e4 - e6
	if e8 != 0 {
		a4 = e7
		e4 = e8
		goto aF
	}
	e9 = e7
	goto af
aG:
	e5 = b7 + 32
	goto aH
ah:
	fa = b8 + 32
	goto ai
aj:
	fc = b9 + 32
	goto ak
al:
	fe = ca + 32
	goto am
an:
	fg = cb + 32
	goto ao
ap:
	if z == 2 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(e)+156)) = 34359738368
	fm = e + 164
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = fm
	if 9 <= uint32(z) {
		goto aJ
	}
	fu = 0
aK:
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = fu + z
	P = 0
	a8 = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(fv) <= uint32(P) {
		b2 = P
		b3 = fv
		goto n
	}
	kj = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	fw = kj + a8
	kk = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(e)+156))
	if uint32(fx) <= uint32(P) {
		b2 = P
		b3 = fx
		goto n
	}
	kl = *(*int32)(unsafe.Add(a, uint32(e)+152))
	*(*int32)(unsafe.Add(a, uint32(kl+a8))) = kk
	fy = P + 1
	if z != fy {
		P = fy
		a8 = a8 + 4
		goto aL
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)+152))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+156))
	fz = co + aA<<2
	fA = 0
	if 129 <= aA {
		goto aM
	}
	fD = fA
aN:
	m.StepsLeft = b - 1
	Fn2196(m, co, fz, aA, 0, fD)
	a = m.M
	b = m.StepsLeft
aO:
	Q = 0
	a9 = fA
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = *(*int32)(unsafe.Add(a, uint32(e)+156))
	if uint32(fE) <= uint32(Q) {
		b2 = Q
		b3 = fE
		goto n
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(fF) <= uint32(Q) {
		b2 = Q
		b3 = fF
		goto n
	}
	km = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	fG = km + a9
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	kn = *(*int32)(unsafe.Add(a, uint32(e)+152))
	ko = *(*int32)(unsafe.Add(a, uint32(kn+a9)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = ko
	if fH != 0 {
		goto aQ
	}
aR:
	fI = 1
	fJ = Q + fI
	if z != fJ {
		Q = fJ
		a9 = a9 + 4
		goto aP
	}
	fK = fI
aS:
	fL = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if fm != fL {
		goto aT
	}
aU:
	if fK == 0 {
		b0 = l0
		eZ = e
		e0 = 2
		goto x
	}
D:
	kp = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	cq = kp
	goto aq
aI:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	cc = *(*int32)(unsafe.Add(a, uint32(a5)))
	cd = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if base.B2i32(ce == 0)|base.B2i32(ce != fj) != 0 {
		ci = ce
		cj = fj
		goto E
	}
	fk = 1
	cf = cc + fk
	cg = cd + fk
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if a6 == 0 {
		ci = a6
		cj = ch
		goto E
	}
	fl = 1
	if a6 == ch {
		cf = cf + fl
		cg = cg + fl
		goto aV
	}
	ci = a6
	cj = ch
E:
	if ci-cj <= 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(a5))) = cd
	goto D
aJ:
	a7 = 0
	O = e + 152
	ck = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cl = z + ck
	if base.B2i32(uint32(cl) < uint32(ck))|base.B2i32(268435455 < uint32(cl)) != 0 {
		az = a7
		goto o
	}
	fn = 2
	fo = (0 - base.I32_clz(cl<<(uint(fn)%32)-1)) & 31
	if uint32(fo) < uint32(fn) {
		az = a7
		goto o
	}
	fp = int32(1) << (uint(fo) % 32)
	fq = fp & -4
	fr = int32(uint32(fp) >> 2)
	cm = *(*int32)(unsafe.Add(a, uint32(O)))
	if cm == e+164 {
		goto aW
	}
	m.StepsLeft = b - 1
	ft = Fn1064(m, cm, fq)
	a = m.M
	b = m.StepsLeft
	if ft == 0 {
		az = a7
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = fr
	*(*int32)(unsafe.Add(a, uint32(O))) = ft
aX:
	az = 1
o:
	if az == 0 {
		goto aY
	}
	ki = *(*int32)(unsafe.Add(a, uint32(e)+156))
	fu = ki
	goto aK
aW:
	m.StepsLeft = b - 1
	cn = Fn1061(m, fq)
	a = m.M
	b = m.StepsLeft
	if cn == 0 {
		az = a7
		goto o
	}
	fs = ck << 2
	if fs != 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = fr
	*(*int32)(unsafe.Add(a, uint32(O))) = cn
	goto aX
aZ:
	base.MemoryCopy(m, cn, cm, fs)
	goto a0
aY:
	fK = 0
	goto aS
a1:
	m.StepsLeft = b - 1
	Fn2196(m, co, fz, aA, cp, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cp)
	a = m.M
	b = m.StepsLeft
	goto aO
aM:
	aB = aA
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cp = Fn910(m, aB<<2)
	a = m.M
	b = m.StepsLeft
	if cp != 0 {
		goto a1
	}
	fB = 1
	fC = int32(uint32(aB) >> (uint(fB) % 32))
	if uint32(fB) < uint32(aB) {
		aB = fC
		goto a2
	}
	fD = fC
	goto aN
aQ:
	m.StepsLeft = b - 1
	Fn1062(m, fH)
	a = m.M
	b = m.StepsLeft
	goto aR
aT:
	m.StepsLeft = b - 1
	Fn1062(m, fL)
	a = m.M
	b = m.StepsLeft
	goto aU
d:
	jS = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if A != jS {
		goto a3
	}
a4:
	jT = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if T != jT {
		goto a5
	}
a6:
	if r == 0 {
		b0 = R
		eZ = c
		e0 = n
		goto x
	}
	bT = R
	bU = ba
	bV = c
	eJ = S
	eK = u
	eL = A
	eM = T
	eN = U
	eO = V
	bW = bb
	eP = aC
	eQ = aD
	eR = aE
	eS = n
	goto C
p:
	n = 1
	r = 0
	goto d
F:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if uint32(ap) < 2 {
		goto G
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = kc
	iy = dZ + ap<<3
	if 129 <= ap {
		goto a7
	}
	iB = 0
a8:
	m.StepsLeft = b - 1
	Fn2200(m, dZ, iy, c+32, ap, 0, iB)
	a = m.M
	b = m.StepsLeft
G:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if uint32(aq) < 2 {
		goto H
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = kc
	iC = d1 + aq<<3
	if 129 <= aq {
		goto a9
	}
	iF = 0
ba:
	m.StepsLeft = b - 1
	Fn2201(m, d1, iC, c+32, aq, 0, iF)
	a = m.M
	b = m.StepsLeft
H:
	mo = 117
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(mo)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 137438953473
	mp = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if mp == 0 {
		goto bb
	}
	iG = *(*int32)(unsafe.Add(a, uint32(c)+152))
	d3 = *(*int32)(unsafe.Add(a, uint32(iG)))
	if uint32(d) < uint32(d3) {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(iG)+4))
	mq = base.B2i32(bz == -1)
	iH = d - d3
	if base.B2i32(mq == 0)&base.B2i32(uint32(iH) < uint32(bz)) != 0 {
		goto b
	}
	iI = 2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = iI
	mr = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+45)) = uint8(mr)
	if bz == -1 {
		goto bc
	}
	ar = bz
bd:
	if uint32(ar-31) <= 4294967262 {
		goto be
	}
	iJ = u
	iK = iI
bf:
	if ar != 0 {
		goto bg
	}
bh:
	mv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d4 = mv + ar
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d4
	iL = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if uint32(iL) < 2 {
		bE = d4
		goto I
	}
	bA = d4
	iM = iL
	d5 = 0
	iN = 1
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mw = *(*int32)(unsafe.Add(a, uint32(c)+152))
	bB = mw + d5
	d6 = *(*int32)(unsafe.Add(a, uint32(bB+8)))
	if uint32(d) < uint32(d6) {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB+12)))
	mx = base.B2i32(bC == -1)
	iO = d - d6
	if base.B2i32(mx == 0)&base.B2i32(uint32(iO) < uint32(bC)) != 0 {
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if uint32(d) < uint32(d7) {
		goto J
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	my = base.B2i32(bD == -1)
	iP = d - d7
	if base.B2i32(my == 0)&base.B2i32(uint32(iP) < uint32(bD)) != 0 {
		goto J
	}
	iQ = d6 + f
	if bC == -1 {
		goto bj
	}
	y = bC
bk:
	if bD == -1 {
		goto bl
	}
	iR = bD
bm:
	if y == iR {
		goto bn
	}
bo:
	mz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if mz == bA {
		goto bp
	}
	iW = bA
bq:
	mC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	mD = 45
	*(*uint8)(unsafe.Add(a, uint32(iW+mC))) = uint8(mD)
	mE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ed = mE + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ed
	mF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(mF) < uint32(ed+y) {
		goto br
	}
	iX = ed
bs:
	if y != 0 {
		goto bt
	}
bu:
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iY = mJ + y
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = iY
	mK = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ee = iY
	ef = mK
bv:
	iZ = iN + 1
	if uint32(iZ) < uint32(ef) {
		bA = ee
		iM = ef
		d5 = d5 + 8
		iN = iZ
		goto bi
	}
	bE = ee
I:
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if i0 != 0 {
		goto bw
	}
	au = bE
bx:
	jK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if jK != 0 {
		goto by
	}
	eA = 1
bz:
	if au != d {
		goto K
	}
	eB = 0
	if d == eB {
		eF = eB
		goto L
	}
	eC = eA
	eD = f
	jL = d
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if jM == jN {
		goto bB
	}
	eF = jM - jN
L:
	if eF != 0 {
		goto K
	}
	eI = 1
M:
	av = bc
	aw = eI
q:
	jR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if jR == u {
		n = av
		r = aw
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, jR)
	a = m.M
	b = m.StepsLeft
	n = av
	r = aw
	goto d
N:
	if hX != 2 {
		by = dH
		goto r
	}
	hY = f + 1
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(hY+dI))))
	if 25 < uint32((mj&223-65)&255) {
		by = dH
		goto r
	}
	w = hW
	dJ = dI
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(w) {
		dO = w
		goto O
	}
	hZ = d - w
	h0 = 0
	dK = h0
	aS = h0
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aS+(w+f)))))
	if uint32((dL&223-65)&255) < 26 {
		goto bE
	}
	if 10 <= uint32((dL-48)&255) {
		goto bF
	}
	h1 = 2
bG:
	h2 = h1 | dK
	h3 = aS + 1
	if hZ != h3 {
		dK = h2
		aS = h3
		goto bD
	}
	h6 = h2
	bv = hZ
bH:
	h7 = w + bv + 1
	if uint32(bv-3) <= 5 {
		goto bI
	}
	ii = h6
	ij = w
	ik = bv
	il = h7
bJ:
	dP = ii
	bx = ij
	in = il
	io = base.B2i32(ik == 2)
bK:
	ip = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mk = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if ip == mk {
		goto bL
	}
	iw = ip
bM:
	dY = iw + 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dY
	if dY != 0 {
		goto bN
	}
	goto w
as:
	m.StepsLeft = b - 1
	g = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	kd = 0
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = kd
	ke = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = ke
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = kd
	cK = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+168)) = uint16(cK)
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = ke
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = cK
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	if g == cK {
		goto a
	}
	ab = 0
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ab+f))))
	gk = 255
	if base.B2i32(uint32((cL-48)&gk) < 10)|base.B2i32(uint32((cL&-33-65)&gk) < 26) == 0 {
		goto bP
	}
	gm = ab + 1
	if g != gm {
		ab = gm
		goto bO
	}
	gn = g
	ac = g + 1
bQ:
	if base.B2i32(gn != 1)|base.B2i32(uint32(g) <= uint32(ac)) != 0 {
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((cM-65)&255) < 26 {
		goto bR
	}
	gp = cM
bS:
	if gp&255 != 116 {
		goto a
	}
	gq = g - ac
	gr = 0
	ad = gr
	cN = gr
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ad+f+2))))
	if uint32((cO&223-65)&255) < 26 {
		goto bU
	}
	if 10 <= uint32((cO-48)&255) {
		goto bV
	}
	gs = 2
bW:
	gt = gs | cN
	gu = ad + 1
	if gq != gu {
		ad = gu
		cN = gt
		goto bT
	}
	B = gq
	cP = gt
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = B
	gv = B + 3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gv
	*(*uint8)(unsafe.Add(a, uint32(c)+236)) = uint8(cP)
	switch cP & 255 {
	case 0:
		goto a
	case 1:
		goto bY
	default:
		gx = B
		cQ = ac
		gy = gv
	}
bZ:
	if gx != 2 {
		goto b0
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+236)))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gA = bg + cQ
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	if 25 < uint32((kz&223-65)&255) {
		ah = gz
		goto i
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(gA+1))))
	if 9 < uint32((kA-48)&255) {
		ah = gz
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cR = cQ
	C = gy
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ae) <= uint32(C) {
		goto a
	}
	gB = ae - C
	aJ = 0
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+(C+bg)))))
	gC = 255
	if base.B2i32(uint32((cS-48)&gC) < 10)|base.B2i32(uint32((cS&-33-65)&gC) < 26) == 0 {
		goto b3
	}
	gE = aJ + 1
	if gB != gE {
		aJ = gE
		goto b2
	}
	cT = gB
b4:
	if 5 < uint32(cT-3) {
		goto a
	}
	k = cT + C + 1
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ae) <= uint32(k) {
		goto b6
	}
	gG = ae - k
	gH = 0
	aK = gH
	cU = gH
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aK+(k+bg)))))
	if uint32((cV&223-65)&255) < 26 {
		goto b8
	}
	if 10 <= uint32((cV-48)&255) {
		goto b9
	}
	gI = 2
ca:
	gJ = gI | cU
	gK = aK + 1
	if gG != gK {
		aK = gK
		cU = gJ
		goto b7
	}
	bh = gG
	gM = gJ
cb:
	gN = bh + k + 1
	if uint32(bh-3) < 6 {
		k = gN
		goto b5
	}
	bi = gM
	gO = gN
	gP = base.B2i32(bh == 2)
cc:
	if uint32(k) <= uint32(C) {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	kB = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if gQ == kB {
		goto cd
	}
	gX = gQ
ce:
	c4 = gX + 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c4
	if c4 != 0 {
		goto cf
	}
	goto w
at:
	m.StepsLeft = b - 1
	d = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = T
	kb = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = kb
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = kb
	if d == 0 {
		goto p
	}
	kc = base.I64_extend_i32_u(d) | base.I64_extend_i32_u(f)<<32
	W = 0
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(W+f))))
	fN = 255
	if base.B2i32(uint32((cr-48)&fN) < 10)|base.B2i32(uint32((cr&-33-65)&fN) < 26) == 0 {
		goto ch
	}
	fP = W + 1
	if d != fP {
		W = fP
		goto cg
	}
	fQ = d
	X = d + 1
ci:
	bd = 1
	be = 0
	if base.B2i32(fQ != bd)|base.B2i32(uint32(d) <= uint32(X)) != 0 {
		n = bd
		r = be
		goto d
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((cu-65)&255) < 26 {
		goto cj
	}
	fR = cu
ck:
	if fR&255 != 117 {
		n = bd
		r = be
		goto d
	}
	fS = d - X
	fT = 0
	bf = fT
	Y = fT
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(Y+f+2))))
	if uint32((cv&223-65)&255) < 26 {
		goto cm
	}
	if 10 <= uint32((cv-48)&255) {
		goto cn
	}
	fU = 2
co:
	fV = fU | bf
	fW = Y + 1
	if fS != fW {
		bf = fV
		Y = fW
		goto cl
	}
	fX = fV
	aF = fS
cp:
	fY = 3
	fZ = aF + fY
	if 5 < uint32(aF-fY) {
		dH = fX
		hW = fZ
		hX = aF
		dI = X
		goto N
	}
	cw = fZ
	cx = aF
	cy = X
	v = cw
	f0 = cx
	f1 = cy
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	kr = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if f2 == kr {
		goto cr
	}
	f9 = f2
cs:
	cH = f9 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = cH
	if cH == 0 {
		goto w
	}
	kt = *(*int32)(unsafe.Add(a, uint32(c)+152))
	ga = kt + cH<<3
	*(*int32)(unsafe.Add(a, uint32(ga-4))) = f0
	*(*int32)(unsafe.Add(a, uint32(ga-8))) = f1
	if uint32(d) <= uint32(v) {
		goto F
	}
	gb = d - v
	gc = 0
	cI = gc
	aH = gc
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aH+(v+f)))))
	if uint32((cJ&223-65)&255) < 26 {
		goto cu
	}
	if 10 <= uint32((cJ-48)&255) {
		goto cv
	}
	gd = 2
cw:
	ge = gd | cI
	gf = aH + 1
	if gb != gf {
		cI = ge
		aH = gf
		goto ct
	}
	gi = ge
	aI = gb
cx:
	gj = v + aI + 1
	if uint32(aI-3) < 6 {
		cw = gj
		cx = aI
		cy = v
		v = cw
		f0 = cx
		f1 = cy
		goto cq
	}
	dH = gi
	hW = gj
	hX = aI
	dI = v
	goto N
ch:
	cs = 1
	ct = 0
	fO = W + cs
	if base.B2i32(W == ct)|base.B2i32(uint32(d) <= uint32(fO)) != 0 {
		n = cs
		r = ct
		goto d
	}
	if cr == 45 {
		fQ = W
		X = fO
		goto ci
	}
	n = cs
	r = ct
	goto d
cj:
	fR = cu + 32
	goto ck
cn:
	if base.B2i32(cv != 45)|base.B2i32(uint32(Y+2) <= uint32(X))|(base.B2i32(bf&255 == 0)|base.B2i32(uint32(d) <= uint32(Y+3))) != 0 {
		n = bd
		r = be
		goto d
	}
	fX = bf
	aF = Y
	goto cp
cm:
	fU = 1
	goto co
cr:
	G = c + 152
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if Z != c+164 {
		goto cy
	}
	m.StepsLeft = b - 1
	cz = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if cz == 0 {
		goto cz
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if f3 != 0 {
		goto cA
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(G))) = cz
	aG = 1
s:
	if aG == 0 {
		goto p
	}
	ks = *(*int32)(unsafe.Add(a, uint32(c)+156))
	f9 = ks
	goto cs
P:
	m.StepsLeft = b - 1
	cE = Fn1061(m, cD<<3)
	a = m.M
	b = m.StepsLeft
	if cE == 0 {
		goto cC
	}
	if aa != 0 {
		goto cD
	}
cE:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(G))) = cE
	aG = 1
	goto s
cF:
	cC = 1
	f6 = aa << 4
	cD = aa<<(uint(cC)%32) | base.B2i32(7 < uint32(cC<<(uint(0-base.I32_clz(f6-cC))%32)-f6))
	goto P
cy:
	aa = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aa == 0 {
		cD = 1
		goto P
	}
	if uint32(aa) <= 134217727 {
		goto cF
	}
	aG = 0
	goto s
cz:
	aG = 0
	goto s
cA:
	cA = cz
	cB = Z
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n4 = *(*int64)(unsafe.Add(a, uint32(cB)))
	*(*int64)(unsafe.Add(a, uint32(cA))) = n4
	f4 = 8
	f5 = cB + f4
	if uint32(f5) < uint32(Z+f3<<3) {
		cA = cA + f4
		cB = f5
		goto cG
	}
	goto cB
cC:
	aG = 0
	goto s
cD:
	cF = Z
	cG = cE
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n5 = *(*int64)(unsafe.Add(a, uint32(cF)))
	*(*int64)(unsafe.Add(a, uint32(cG))) = n5
	f7 = 8
	f8 = cF + f7
	if uint32(f8) < uint32(Z+aa<<3) {
		cF = f8
		cG = cG + f7
		goto cH
	}
	goto cE
cv:
	gg = 1
	gh = v + aH
	if base.B2i32(cJ != 45)|base.B2i32(uint32(gh) <= uint32(v))|base.B2i32(uint32(d) <= uint32(gh+gg)) != 0 {
		n = gg
		r = be
		goto d
	}
	gi = cI
	aI = aH
	goto cx
cu:
	gd = 1
	goto cw
y:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if A != hQ {
		goto cI
	}
cJ:
	hR = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 0
	if hR != 0 {
		goto cK
	}
cL:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+204))
	hS = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if hS != 0 {
		goto cM
	}
	dG = dF
cN:
	if dG != U {
		goto cO
	}
cP:
	hV = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V != hV {
		goto cQ
	}
cR:
	if dE == 0 {
		b0 = R
		eZ = c
		e0 = bt
		goto x
	}
	bT = R
	bU = ba
	bV = c
	eJ = bt
	eK = u
	eL = A
	eM = T
	eN = U
	eO = V
	bW = bb
	eP = aC
	eQ = aD
	eR = aE
	eS = bc
	goto C
a:
	dE = 0
	bt = 1
	goto y
bP:
	gl = ab + 1
	if base.B2i32(ab == 0)|base.B2i32(uint32(g) <= uint32(gl)) != 0 {
		goto a
	}
	if cL == 45 {
		gn = ab
		ac = gl
		goto bQ
	}
	goto a
bR:
	gp = cM + 32
	goto bS
bV:
	if base.B2i32(cO != 45)|base.B2i32(uint32(ad+2) <= uint32(ac))|base.B2i32(uint32(g) <= uint32(ad+3)) != 0 {
		goto a
	}
	B = ad
	cP = cN
	goto bX
bU:
	gs = 1
	goto bW
bY:
	gw = 4
	if (base.B2i32(B == gw)|base.B2i32(8 < uint32(B)))&base.B2i32(uint32(gw) <= uint32(B))|base.B2i32(uint32(B) < 2) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2198(m, c+24, c+32, c+152, c+228)
	a = m.M
	b = m.StepsLeft
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if ku&1 == 0 {
		goto a
	}
	kv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	kw = *(*int32)(unsafe.Add(a, uint32(c)+228))
	kx = *(*int32)(unsafe.Add(a, uint32(c)+232))
	gx = kx
	cQ = kw
	gy = kv
	goto bZ
i:
	if ah&255 != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if uint32(ai) < 2 {
		goto Q
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(g) | base.I64_extend_i32_u(f)<<32
	g0 = c5 + ai<<3
	if 129 <= ai {
		goto cS
	}
	g3 = 0
cT:
	m.StepsLeft = b - 1
	Fn2199(m, c5, g0, c+32, ai, 0, g3)
	a = m.M
	b = m.StepsLeft
Q:
	kG = 116
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(kG)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 137438953473
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if kH == 0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2
	kI = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+45)) = uint8(kI)
	m.StepsLeft = b - 1
	Fn2187(m, c+228, c+152)
	a = m.M
	b = m.StepsLeft
	o = 0
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+230)))
	if kJ&1 == o {
		goto cV
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+162)))
	if uint32((c7-65)&255) < 26 {
		goto cW
	}
	g4 = c7
cX:
	*(*uint8)(unsafe.Add(a, uint32(c)+162)) = uint8(g4)
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+163)))
	if uint32((c8-65)&255) < 26 {
		goto cY
	}
	g5 = c8
cZ:
	*(*uint8)(unsafe.Add(a, uint32(c)+163)) = uint8(g5)
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	if uint32((c9-65)&255) < 26 {
		goto c0
	}
	g6 = c9
c1:
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(g6)
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+165)))
	if uint32((da-65)&255) < 26 {
		goto c2
	}
	g7 = da
c3:
	*(*uint8)(unsafe.Add(a, uint32(c)+165)) = uint8(g7)
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c)+167)))
	if uint32((db-65)&255) < 26 {
		goto c4
	}
	g8 = db
c5:
	*(*uint8)(unsafe.Add(a, uint32(c)+167)) = uint8(g8)
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
	if uint32((dc-65)&255) < 26 {
		goto c6
	}
	g9 = dc
c7:
	*(*uint8)(unsafe.Add(a, uint32(c)+168)) = uint8(g9)
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+169)))
	if uint32((dd-65)&255) < 26 {
		goto c8
	}
	ha = dd
c9:
	*(*uint8)(unsafe.Add(a, uint32(c)+169)) = uint8(ha)
	kL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if uint32(kL) < uint32(hb+aN) {
		goto da
	}
	hc = hb
db:
	if aN != 0 {
		goto dc
	}
dd:
	kP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bj = kP + aN
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bj
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+161)))
	if kQ != 0 {
		goto de
	}
	bk = bj
df:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+166)))
	if k2 != 0 {
		goto dg
	}
	dg = bk
dh:
	hj = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if hj != 0 {
		goto di
	}
	dk = dg
dj:
	ho = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if ho != 0 {
		goto dk
	}
	bm = dk
dl:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if dq == 0 {
		bn = bm
		goto R
	}
	m.StepsLeft = b - 1
	aR = Fn1018(m, dq)
	a = m.M
	b = m.StepsLeft
	lC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if lC == bm {
		goto dm
	}
	hv = bm
dn:
	lF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lG = 45
	*(*uint8)(unsafe.Add(a, uint32(hv+lF))) = uint8(lG)
	lH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dr = lH + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dr
	lI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(lI) < uint32(dr+aR) {
		goto do
	}
	hw = dr
dp:
	if aR != 0 {
		goto dq
	}
dr:
	lM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hx = lM + aR
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hx
	bn = hx
R:
	hy = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if hy != 0 {
		goto ds
	}
	am = bn
dt:
	hI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if hI != 0 {
		goto du
	}
	dw = 1
dv:
	if am != g {
		goto S
	}
	dx = 0
	if g == dx {
		dB = dx
		goto T
	}
	dy = dw
	dz = f
	hJ = g
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if hK == hL {
		goto dx
	}
	dB = hK - hL
T:
	if dB != 0 {
		goto S
	}
	h = 1
	i = S
c:
	hP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if hP == u {
		dE = h
		bt = i
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, hP)
	a = m.M
	b = m.StepsLeft
	dE = h
	bt = i
	goto y
b0:
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(c)+236)))
	ah = ky
	goto i
b3:
	gD = aJ + C
	if base.B2i32(cS != 45)|base.B2i32(uint32(gD) <= uint32(C))|base.B2i32(uint32(ae) <= uint32(gD+1)) != 0 {
		goto a
	}
	cT = aJ
	goto b4
b6:
	gF = 0
	bi = gF
	gO = k + 1
	gP = gF
	goto cc
b9:
	gL = aK + k
	if base.B2i32(cV != 45)|base.B2i32(uint32(gL) <= uint32(k))|base.B2i32(uint32(ae) <= uint32(gL+1)) != 0 {
		goto a
	}
	bh = aK
	gM = cU
	goto cb
b8:
	gI = 1
	goto ca
cd:
	H = c + 76
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if af != c+88 {
		goto dy
	}
	m.StepsLeft = b - 1
	cW = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if cW == 0 {
		goto dz
	}
	gR = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if gR != 0 {
		goto dA
	}
dB:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(H))) = cW
	aL = 1
t:
	if aL == 0 {
		goto a
	}
	kC = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gX = kC
	goto ce
U:
	m.StepsLeft = b - 1
	c1 = Fn1061(m, c0<<3)
	a = m.M
	b = m.StepsLeft
	if c1 == 0 {
		goto dC
	}
	if ag != 0 {
		goto dD
	}
dE:
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(H))) = c1
	aL = 1
	goto t
dF:
	cZ = 1
	gU = ag << 4
	c0 = ag<<(uint(cZ)%32) | base.B2i32(7 < uint32(cZ<<(uint(0-base.I32_clz(gU-cZ))%32)-gU))
	goto U
dy:
	ag = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if ag == 0 {
		c0 = 1
		goto U
	}
	if uint32(ag) <= 134217727 {
		goto dF
	}
	aL = 0
	goto t
dz:
	aL = 0
	goto t
dA:
	cX = cW
	cY = af
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n6 = *(*int64)(unsafe.Add(a, uint32(cY)))
	*(*int64)(unsafe.Add(a, uint32(cX))) = n6
	gS = 8
	gT = cY + gS
	if uint32(gT) < uint32(af+gR<<3) {
		cX = cX + gS
		cY = gT
		goto dG
	}
	goto dB
dC:
	aL = 0
	goto t
dD:
	c2 = af
	c3 = c1
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n7 = *(*int64)(unsafe.Add(a, uint32(c2)))
	*(*int64)(unsafe.Add(a, uint32(c3))) = n7
	gV = 8
	gW = c2 + gV
	if uint32(gW) < uint32(af+ag<<3) {
		c2 = gW
		c3 = c3 + gV
		goto dH
	}
	goto dE
cf:
	kD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	gY = kD + c4<<3
	*(*int32)(unsafe.Add(a, uint32(gY-4))) = k + (cR ^ -1)
	*(*int32)(unsafe.Add(a, uint32(gY-8))) = cR
	if gP == 0 {
		ah = bi
		goto i
	}
	gZ = k + bg
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(gZ))))
	if 25 < uint32((kE&223-65)&255) {
		ah = bi
		goto i
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(gZ+1))))
	if 9 < uint32((kF-48)&255) {
		ah = bi
		goto i
	}
	cR = k
	C = gO
	goto b1
dI:
	m.StepsLeft = b - 1
	Fn2199(m, c5, g0, c+32, ai, c6, aM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, c6)
	a = m.M
	b = m.StepsLeft
	goto Q
cS:
	aM = ai
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	c6 = Fn910(m, aM<<3)
	a = m.M
	b = m.StepsLeft
	if c6 != 0 {
		goto dI
	}
	g1 = 1
	g2 = int32(uint32(aM) >> (uint(g1) % 32))
	if uint32(g1) < uint32(aM) {
		aM = g2
		goto dJ
	}
	g3 = g2
	goto cT
j:
	h = 0
	i = 2
	goto c
cU:
	bn = 1
	goto R
cV:
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+229)))
	h = o
	i = kK
	goto c
cW:
	g4 = c7 + 32
	goto cX
cY:
	g5 = c8 + 32
	goto cZ
c0:
	g6 = c9 + 32
	goto c1
c2:
	g7 = da + 32
	goto c3
c4:
	g8 = db + 32
	goto c5
c6:
	g9 = dc + 32
	goto c7
c8:
	ha = dd + 32
	goto c9
da:
	m.StepsLeft = b - 1
	kM = Fn11088(m, c+32, aN, 64)
	a = m.M
	b = m.StepsLeft
	if kM != 0 {
		kN = *(*int32)(unsafe.Add(a, uint32(c)+36))
		hc = kN
		goto db
	}
	h = o
	i = 2
	goto c
dc:
	kO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, kO+hc, aC, aN)
	goto dd
de:
	kR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if kR == bj {
		goto dK
	}
	hd = bj
dL:
	kU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kV = 45
	*(*uint8)(unsafe.Add(a, uint32(hd+kU))) = uint8(kV)
	kW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	de = kW + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = de
	kX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+161)))
	if uint32(kX) < uint32(de+aO) {
		goto dM
	}
	he = de
dN:
	if aO != 0 {
		goto dO
	}
dP:
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hf = k1 + aO
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hf
	bk = hf
	goto df
dK:
	m.StepsLeft = b - 1
	kS = Fn11088(m, c+32, 1, 64)
	a = m.M
	b = m.StepsLeft
	if kS != 0 {
		kT = *(*int32)(unsafe.Add(a, uint32(c)+36))
		hd = kT
		goto dL
	}
	h = o
	i = 2
	goto c
dM:
	m.StepsLeft = b - 1
	kY = Fn11088(m, c+32, aO, 64)
	a = m.M
	b = m.StepsLeft
	if kY != 0 {
		kZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
		he = kZ
		goto dN
	}
	h = o
	i = 2
	goto c
dO:
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, k0+he, aE, aO)
	goto dP
dg:
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if k3 == bk {
		goto dQ
	}
	hg = bk
dR:
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	k7 = 45
	*(*uint8)(unsafe.Add(a, uint32(hg+k6))) = uint8(k7)
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	df = k8 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = df
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+166)))
	if uint32(k9) < uint32(df+aP) {
		goto dS
	}
	hh = df
dT:
	if aP != 0 {
		goto dU
	}
dV:
	ld = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hi = ld + aP
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hi
	dg = hi
	goto dh
dQ:
	m.StepsLeft = b - 1
	k4 = Fn11088(m, c+32, 1, 64)
	a = m.M
	b = m.StepsLeft
	if k4 != 0 {
		k5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
		hg = k5
		goto dR
	}
	h = o
	i = 2
	goto c
dS:
	m.StepsLeft = b - 1
	la = Fn11088(m, c+32, aP, 64)
	a = m.M
	b = m.StepsLeft
	if la != 0 {
		lb = *(*int32)(unsafe.Add(a, uint32(c)+36))
		hh = lb
		goto dT
	}
	h = o
	i = 2
	goto c
dU:
	lc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, lc+hh, aD, aP)
	goto dV
di:
	hk = *(*int32)(unsafe.Add(a, uint32(c)+172))
	dh = dg
	bl = hk
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	le = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if le == dh {
		goto dX
	}
	hl = dh
dY:
	lh = *(*int32)(unsafe.Add(a, uint32(c)+32))
	li = 45
	*(*uint8)(unsafe.Add(a, uint32(hl+lh))) = uint8(li)
	lj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	di = lj + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = di
	lk = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(lk) < uint32(di+aQ) {
		goto dZ
	}
	hm = di
d0:
	if aQ != 0 {
		goto d1
	}
d2:
	lo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dj = lo + aQ
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dj
	hn = bl + 9
	if hn != hk+hj*9 {
		dh = dj
		bl = hn
		goto dW
	}
	dk = dj
	goto dj
dX:
	m.StepsLeft = b - 1
	lf = Fn11088(m, c+32, 1, 64)
	a = m.M
	b = m.StepsLeft
	if lf != 0 {
		lg = *(*int32)(unsafe.Add(a, uint32(c)+36))
		hl = lg
		goto dY
	}
	h = o
	i = 2
	goto c
dZ:
	m.StepsLeft = b - 1
	ll = Fn11088(m, c+32, aQ, 64)
	a = m.M
	b = m.StepsLeft
	if ll != 0 {
		lm = *(*int32)(unsafe.Add(a, uint32(c)+36))
		hm = lm
		goto d0
	}
	h = o
	i = 2
	goto c
d1:
	ln = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, ln+hm, bl+1, aQ)
	goto d2
dk:
	lp = *(*int32)(unsafe.Add(a, uint32(c)+204))
	dl = dk
	hp = ho << 2
	dm = lp
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if dn == 0 {
		goto d4
	}
	m.StepsLeft = b - 1
	lq = Fn1018(m, dn)
	a = m.M
	b = m.StepsLeft
	hq = dn
	aj = lq
d5:
	lr = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if lr == dl {
		goto d6
	}
	hr = dl
d7:
	lu = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lv = 45
	*(*uint8)(unsafe.Add(a, uint32(hr+lu))) = uint8(lv)
	lw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	do = lw + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = do
	lx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(lx) < uint32(do+aj) {
		goto d8
	}
	hs = do
d9:
	if aj != 0 {
		goto ea
	}
eb:
	lB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dp = lB + aj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dp
	ht = 4
	hu = hp - ht
	if hu != 0 {
		dl = dp
		hp = hu
		dm = dm + ht
		goto d3
	}
	bm = dp
	goto dl
d4:
	hq = 1
	aj = 0
	goto d5
d6:
	m.StepsLeft = b - 1
	ls = Fn11088(m, c+32, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ls == 0 {
		goto j
	}
	lt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hr = lt
	goto d7
d8:
	m.StepsLeft = b - 1
	ly = Fn11088(m, c+32, aj, 64)
	a = m.M
	b = m.StepsLeft
	if ly == 0 {
		goto j
	}
	lz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hs = lz
	goto d9
ea:
	lA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, lA+hs, hq, aj)
	goto eb
dm:
	m.StepsLeft = b - 1
	lD = Fn11088(m, c+32, 1, 64)
	a = m.M
	b = m.StepsLeft
	if lD != 0 {
		lE = *(*int32)(unsafe.Add(a, uint32(c)+36))
		hv = lE
		goto dn
	}
	h = o
	i = 2
	goto c
do:
	m.StepsLeft = b - 1
	lJ = Fn11088(m, c+32, aR, 64)
	a = m.M
	b = m.StepsLeft
	if lJ != 0 {
		lK = *(*int32)(unsafe.Add(a, uint32(c)+36))
		hw = lK
		goto dp
	}
	h = o
	i = 2
	goto c
dq:
	lL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, lL+hw, dq, aR)
	goto dr
ds:
	hz = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ds = bn
	bo = hz
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if lN == ds {
		goto ed
	}
	hA = ds
ee:
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lR = 45
	*(*uint8)(unsafe.Add(a, uint32(hA+lQ))) = uint8(lR)
	hB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bp = hB + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bp
	dt = *(*int32)(unsafe.Add(a, uint32(bo)))
	if uint32(g) < uint32(dt) {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	lS = base.B2i32(bq == -1)
	hC = g - dt
	if base.B2i32(lS == 0)&base.B2i32(uint32(hC) < uint32(bq)) != 0 {
		goto b
	}
	if bq == -1 {
		goto ef
	}
	p = bq
eg:
	if uint32(p) <= 1 {
		goto b
	}
	if p == 2 {
		goto b
	}
	j = dt + f
	lT = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if lT == 12388 {
		goto eh
	}
	lV = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if lV != 12397 {
		goto g
	}
	switch p - 8 {
	case 0:
		goto ei
	default:
	case 2:
		goto ej
	case 8:
		goto ek
	case 9:
		goto el
	}
g:
	md = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(md) < uint32(p+bp) {
		goto em
	}
	hG = bp
en:
	if p == 0 {
		br = p
		goto z
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, mg+hG, j, p)
	br = p
z:
	mh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dv = mh + br
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dv
	hH = bo + 8
	if hH != hz+hy<<3 {
		ds = dv
		bo = hH
		goto ec
	}
	am = dv
	goto dt
ed:
	m.StepsLeft = b - 1
	lO = Fn11088(m, c+32, 1, 64)
	a = m.M
	b = m.StepsLeft
	if lO == 0 {
		goto j
	}
	lP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hA = lP
	goto ee
ef:
	p = hC
	goto eg
l:
	l2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(l2) < uint32(hB+4) {
		goto eo
	}
	hD = bp
ep:
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hE = hD + l5
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	*(*uint8)(unsafe.Add(a, uint32(hE)+2)) = uint8(l6)
	l7 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	*(*uint16)(unsafe.Add(a, uint32(hE))) = uint16(l7)
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	du = l8 + 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = du
	m.StepsLeft = b - 1
	al = Fn1018(m, ak)
	a = m.M
	b = m.StepsLeft
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(l9) < uint32(al+du) {
		goto eq
	}
	hF = du
er:
	if al == 0 {
		br = al
		goto z
	}
	mc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, mc+hF, ak, al)
	br = al
	goto z
eh:
	if p != 7 {
		goto g
	}
	lU = *(*int32)(unsafe.Add(a, uint32(j)+3))
	if lU != 1701667182 {
		goto g
	}
	ak = 8511242
	goto l
el:
	oa = *(*int64)(unsafe.Add(a, uint32(j)+3))
	ob = *(*int64)(unsafe.Add(a, uint32(j+9)))
	if oa^7809573142420743540|(ob^8388353864141204577) != 0 {
		goto g
	}
	ak = 8487717
	goto l
ei:
	lY = *(*int32)(unsafe.Add(a, uint32(j)+3))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	if lY^1701667182|(lZ^115) != 0 {
		goto g
	}
	ak = 8511233
	goto l
ej:
	lW = *(*int32)(unsafe.Add(a, uint32(j)+3))
	lX = *(*int32)(unsafe.Add(a, uint32(j+6)))
	if lW^762537321|(lX^1936026157) != 0 {
		goto g
	}
	ak = 8446407
	goto l
ek:
	n8 = *(*int64)(unsafe.Add(a, uint32(j)+3))
	n9 = *(*int64)(unsafe.Add(a, uint32(j+8)))
	if base.B2i32(n8^8387229922723390818|(n9^7377292449547576685) == 0) == 0 {
		goto g
	}
	ak = 8434146
	goto l
eo:
	m.StepsLeft = b - 1
	l3 = Fn11088(m, c+32, 3, 64)
	a = m.M
	b = m.StepsLeft
	if l3 == 0 {
		goto j
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hD = l4
	goto ep
eq:
	m.StepsLeft = b - 1
	ma = Fn11088(m, c+32, al, 64)
	a = m.M
	b = m.StepsLeft
	if ma == 0 {
		goto j
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hF = mb
	goto er
em:
	m.StepsLeft = b - 1
	me = Fn11088(m, c+32, p, 64)
	a = m.M
	b = m.StepsLeft
	if me == 0 {
		goto j
	}
	mf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hG = mf
	goto en
du:
	dw = hI
	goto dv
S:
	dC = 1
	dD = am + dC
	m.StepsLeft = b - 1
	bs = Fn909(m, dD)
	a = m.M
	b = m.StepsLeft
	if dD != 0 {
		goto es
	}
et:
	if am != 0 {
		goto eu
	}
ev:
	hN = 0
	*(*uint8)(unsafe.Add(a, uint32(am+bs))) = uint8(hN)
	hO = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bs
	if hO == hN {
		h = dC
		i = S
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, hO)
	a = m.M
	b = m.StepsLeft
	h = dC
	i = S
	goto c
dx:
	dA = 1
	hM = hJ - dA
	if hM != 0 {
		dy = dy + dA
		dz = dz + dA
		hJ = hM
		goto dw
	}
	dB = dx
	goto T
es:
	base.MemoryFill(m, bs, int32(0), dD)
	goto et
eu:
	base.MemoryCopy(m, bs, dw, am)
	goto ev
cI:
	m.StepsLeft = b - 1
	Fn1062(m, hQ)
	a = m.M
	b = m.StepsLeft
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn1062(m, hR)
	a = m.M
	b = m.StepsLeft
	goto cL
cM:
	bu = dF
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	if hT != 0 {
		goto ex
	}
ey:
	hU = bu + 4
	if uint32(hU) < uint32(dF+hS<<2) {
		bu = hU
		goto ew
	}
	mi = *(*int32)(unsafe.Add(a, uint32(c)+204))
	dG = mi
	goto cN
ex:
	m.StepsLeft = b - 1
	Fn1062(m, hT)
	a = m.M
	b = m.StepsLeft
	goto ey
cO:
	m.StepsLeft = b - 1
	Fn1062(m, dG)
	a = m.M
	b = m.StepsLeft
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn1062(m, hV)
	a = m.M
	b = m.StepsLeft
	goto cR
r:
	if by&255 != 0 {
		goto p
	}
	goto F
O:
	im = 0
	dP = im
	bx = dO
	in = dO + 1
	io = im
	goto bK
bF:
	h4 = 1
	h5 = w + aS
	if base.B2i32(dL != 45)|base.B2i32(uint32(h5) <= uint32(w))|base.B2i32(uint32(d) <= uint32(h5+h4)) != 0 {
		n = h4
		r = 0
		goto d
	}
	h6 = dK
	bv = aS
	goto bH
bE:
	h1 = 1
	goto bG
bI:
	x = h7
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(x) {
		dO = x
		goto O
	}
	h8 = d - x
	h9 = 0
	dM = h9
	aT = h9
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(aT+(x+f)))))
	if uint32((dN&223-65)&255) < 26 {
		goto eB
	}
	if 10 <= uint32((dN-48)&255) {
		goto eC
	}
	ia = 2
eD:
	ib = ia | dM
	ic = aT + 1
	if h8 != ic {
		dM = ib
		aT = ic
		goto eA
	}
	ig = ib
	bw = h8
eE:
	ih = x + bw + 1
	if uint32(bw-3) < 6 {
		x = ih
		goto ez
	}
	ii = ig
	ij = x
	ik = bw
	il = ih
	goto bJ
eC:
	id = 1
	ie = x + aT
	if base.B2i32(dN != 45)|base.B2i32(uint32(ie) <= uint32(x))|base.B2i32(uint32(d) <= uint32(ie+id)) != 0 {
		n = id
		r = 0
		goto d
	}
	ig = dM
	bw = aT
	goto eE
eB:
	ia = 1
	goto eD
bL:
	I = c + 76
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if an != c+88 {
		goto eF
	}
	m.StepsLeft = b - 1
	dQ = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if dQ == 0 {
		goto eG
	}
	iq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if iq != 0 {
		goto eH
	}
eI:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(I))) = dQ
	aU = 1
u:
	if aU == 0 {
		goto p
	}
	ml = *(*int32)(unsafe.Add(a, uint32(c)+80))
	iw = ml
	goto bM
V:
	m.StepsLeft = b - 1
	dV = Fn1061(m, dU<<3)
	a = m.M
	b = m.StepsLeft
	if dV == 0 {
		goto eJ
	}
	if ao != 0 {
		goto eK
	}
eL:
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(I))) = dV
	aU = 1
	goto u
eM:
	dT = 1
	it = ao << 4
	dU = ao<<(uint(dT)%32) | base.B2i32(7 < uint32(dT<<(uint(0-base.I32_clz(it-dT))%32)-it))
	goto V
eF:
	ao = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ao == 0 {
		dU = 1
		goto V
	}
	if uint32(ao) <= 134217727 {
		goto eM
	}
	aU = 0
	goto u
eG:
	aU = 0
	goto u
eH:
	dR = dQ
	dS = an
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = *(*int64)(unsafe.Add(a, uint32(dS)))
	*(*int64)(unsafe.Add(a, uint32(dR))) = oc
	ir = 8
	is = dS + ir
	if uint32(is) < uint32(an+iq<<3) {
		dR = dR + ir
		dS = is
		goto eN
	}
	goto eI
eJ:
	aU = 0
	goto u
eK:
	dW = an
	dX = dV
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	od = *(*int64)(unsafe.Add(a, uint32(dW)))
	*(*int64)(unsafe.Add(a, uint32(dX))) = od
	iu = 8
	iv = dW + iu
	if uint32(iv) < uint32(an+ao<<3) {
		dW = iv
		dX = dX + iu
		goto eO
	}
	goto eL
bN:
	mm = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ix = mm + dY<<3
	*(*int32)(unsafe.Add(a, uint32(ix-4))) = bx + (dJ ^ -1)
	*(*int32)(unsafe.Add(a, uint32(ix-8))) = dJ
	if io == 0 {
		by = dP
		goto r
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(bx+hY))))
	if 25 < uint32((mn&223-65)&255) {
		by = dP
		goto r
	}
	w = in
	dJ = bx
	goto bC
eP:
	m.StepsLeft = b - 1
	Fn2200(m, dZ, iy, c+32, ap, d0, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, d0)
	a = m.M
	b = m.StepsLeft
	goto G
a7:
	aV = ap
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	d0 = Fn910(m, aV<<3)
	a = m.M
	b = m.StepsLeft
	if d0 != 0 {
		goto eP
	}
	iz = 1
	iA = int32(uint32(aV) >> (uint(iz) % 32))
	if uint32(iz) < uint32(aV) {
		aV = iA
		goto eQ
	}
	iB = iA
	goto a8
eR:
	m.StepsLeft = b - 1
	Fn2201(m, d1, iC, c+32, aq, d2, aW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, d2)
	a = m.M
	b = m.StepsLeft
	goto H
a9:
	aW = aq
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	d2 = Fn910(m, aW<<3)
	a = m.M
	b = m.StepsLeft
	if d2 != 0 {
		goto eR
	}
	iD = 1
	iE = int32(uint32(aW) >> (uint(iD) % 32))
	if uint32(iD) < uint32(aW) {
		aW = iE
		goto eS
	}
	iF = iE
	goto ba
h:
	av = 2
	aw = 0
	goto q
bb:
	bE = 1
	goto I
bc:
	ar = iH
	goto bd
be:
	m.StepsLeft = b - 1
	ms = Fn11088(m, c+32, ar, 64)
	a = m.M
	b = m.StepsLeft
	if ms == 0 {
		goto h
	}
	mt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	mu = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iJ = mu
	iK = mt
	goto bf
bg:
	base.MemoryCopy(m, iJ+iK, d3+f, ar)
	goto bh
J:
	goto b
bj:
	y = iO
	goto bk
bl:
	iR = iP
	goto bm
bn:
	d8 = 0
	if y == d8 {
		ec = d8
		goto W
	}
	d9 = iQ
	ea = f + d7
	iS = y
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if iT == iU {
		goto eU
	}
	ec = iT - iU
W:
	if ec == 0 {
		ee = bA
		ef = iM
		goto bv
	}
	goto bo
eU:
	eb = 1
	iV = iS - eb
	if iV != 0 {
		d9 = d9 + eb
		ea = ea + eb
		iS = iV
		goto eT
	}
	ec = d8
	goto W
bp:
	m.StepsLeft = b - 1
	mA = Fn11088(m, c+32, 1, 64)
	a = m.M
	b = m.StepsLeft
	if mA == 0 {
		goto h
	}
	mB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iW = mB
	goto bq
br:
	m.StepsLeft = b - 1
	mG = Fn11088(m, c+32, y, 64)
	a = m.M
	b = m.StepsLeft
	if mG == 0 {
		goto h
	}
	mH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iX = mH
	goto bs
bt:
	mI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, mI+iX, iQ, y)
	goto bu
bw:
	bF = bE
	i1 = i0
	eg = 0
	eh = 4
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mL = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ei = mL + eh
	i2 = ei - 4
	if eg != 0 {
		goto eW
	}
eX:
	mO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if mO == bF {
		goto eY
	}
	i3 = bF
eZ:
	mR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	mS = 45
	*(*uint8)(unsafe.Add(a, uint32(i3+mR))) = uint8(mS)
	aX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	J = aX + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	el = *(*int32)(unsafe.Add(a, uint32(i2)))
	if uint32(d) < uint32(el) {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ei)))
	mT = base.B2i32(bG == -1)
	i4 = d - el
	if base.B2i32(mT == 0)&base.B2i32(uint32(i4) < uint32(bG)) != 0 {
		goto b
	}
	D = el + f
	if bG == -1 {
		goto e0
	}
	s = bG
e1:
	if s == 2 {
		goto e2
	}
	if uint32(s) <= 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 2
	i7 = 3
	i8 = s - i7
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i8
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = D
	i9 = D + i7
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i9
	oe = *(*int64)(unsafe.Add(a, uint32(c)+228))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = of
	t = c + 8
	ja = 0
	q = *(*int32)(unsafe.Add(a, uint32(c+16)+4))
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if mZ == 24931 {
		goto e3
	}
	m1 = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if m1 == 25195 {
		goto v
	}
	m2 = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if m2 == 25451 {
		goto v
	}
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if m3 == 26731 {
		goto v
	}
	m4 = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if m4 == 27499 {
		goto v
	}
	m5 = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if m5 != 28267 {
		goto e4
	}
v:
	m6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if m6 != 3 {
		goto e
	}
	jb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m7 = int32(*(*uint16)(unsafe.Add(a, uint32(jb))))
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(jb+2))))
	if m7^25977|(m8^115) != 0 {
		goto e
	}
	l = 8500503
f:
	if l != 0 {
		goto e5
	}
	if i8 != 4 {
		goto X
	}
	nO = *(*int32)(unsafe.Add(a, uint32(i9)))
	if nO != 1702195828 {
		goto X
	}
	nP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(nP) < uint32(aX+3) {
		goto e6
	}
	jG = J
e7:
	nS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	nT = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	*(*uint16)(unsafe.Add(a, uint32(jG+nS))) = uint16(nT)
	L = 2
k:
	nY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jI = nY + L
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jI
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ey = jI
	ez = nZ
e8:
	jJ = eg + 1
	if uint32(jJ) < uint32(ez) {
		bF = ey
		i1 = ez
		eg = jJ
		eh = eh + 8
		goto eV
	}
	au = ey
	goto bx
eW:
	ej = *(*int32)(unsafe.Add(a, uint32(i2)))
	if base.B2i32(uint32(ej) <= uint32(d))&base.B2i32(1 < uint32(d-ej)) == 0 {
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ei-12)))
	if base.B2i32(uint32(d) < uint32(ek))|base.B2i32(uint32(d-ek) <= 1) != 0 {
		goto b
	}
	mM = int32(*(*uint16)(unsafe.Add(a, uint32(ej+f))))
	mN = int32(*(*uint16)(unsafe.Add(a, uint32(f+ek))))
	if mM == mN {
		ey = bF
		ez = i1
		goto e8
	}
	goto eX
eY:
	m.StepsLeft = b - 1
	mP = Fn11088(m, c+32, 1, 64)
	a = m.M
	b = m.StepsLeft
	if mP == 0 {
		goto h
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	i3 = mQ
	goto eZ
e0:
	s = i4
	goto e1
e2:
	mU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(mU) < uint32(aX+3) {
		goto e9
	}
	i6 = J
fa:
	mX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	mY = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	*(*uint16)(unsafe.Add(a, uint32(i6+mX))) = uint16(mY)
	L = 2
	goto k
e9:
	i5 = 2
	m.StepsLeft = b - 1
	mV = Fn11088(m, c+32, i5, 64)
	a = m.M
	b = m.StepsLeft
	if mV != 0 {
		mW = *(*int32)(unsafe.Add(a, uint32(c)+36))
		i6 = mW
		goto fa
	}
	av = i5
	aw = 0
	goto q
e:
	l = 0
	goto f
e3:
	bH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(t)))
	switch m0 - 8 {
	case 0:
	default:
		goto e
	case 11:
		goto fb
	}
	oj = *(*int64)(unsafe.Add(a, uint32(bH)))
	if oj != 7161683750956069737 {
		goto e
	}
	l = 8481493
	goto f
fb:
	og = *(*int64)(unsafe.Add(a, uint32(bH)))
	oh = *(*int64)(unsafe.Add(a, uint32(bH+8)))
	oi = *(*int64)(unsafe.Add(a, uint32(bH+11)))
	if base.B2i32(og^7163380306121618533|(oh^7002364546223268141)|(oi^7882825887411172453) == 0) == 0 {
		goto e
	}
	l = 8537609
	goto f
e4:
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if m9 == 29547 {
		goto fc
	}
	nd = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if nd == 29549 {
		goto fd
	}
	ng = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if ng != 26482 {
		goto fe
	}
ff:
	kf = *(*int64)(unsafe.Add(a, uint32(t)))
	bI = base.I32_wrap_i64(kf)
	if bI != 0 {
		goto fg
	}
	nl = 25926336
	nm = *(*int32)(unsafe.Add(a, _consts[10]))
	jl = nm
	jm = nl
fh:
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(jl+bI))))
	if nn != 0 {
		er = 0
		goto Y
	}
	no = *(*int32)(unsafe.Add(a, uint32(jm-538896)))
	jn = no
fi:
	er = jn
Y:
	l = er
	goto f
fc:
	em = *(*int32)(unsafe.Add(a, uint32(t)+4))
	na = *(*int32)(unsafe.Add(a, uint32(t)))
	switch na - 7 {
	case 0:
		goto fj
	case 1:
	default:
		goto e
	}
	ok = *(*int64)(unsafe.Add(a, uint32(em)))
	if ok != 8751164131487409524 {
		goto e
	}
	l = 8576630
	goto f
fj:
	nb = *(*int32)(unsafe.Add(a, uint32(em)))
	nc = *(*int32)(unsafe.Add(a, uint32(em+3)))
	if nb^1835627120|(nc^2037539181) != 0 {
		goto e
	}
	l = 8578260
	goto f
fd:
	ne = *(*int32)(unsafe.Add(a, uint32(t)))
	if ne != 8 {
		goto e
	}
	nf = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ol = *(*int64)(unsafe.Add(a, uint32(nf)))
	if ol != 7809639168886205801 {
		goto e
	}
	l = 8478183
	goto f
fk:
	np = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if np != 31348 {
		goto e
	}
	kg = *(*int64)(unsafe.Add(a, uint32(t)))
	bN = base.I32_wrap_i64(kg)
	if bN != 0 {
		goto fl
	}
	nt = 25926928
	nu = *(*int32)(unsafe.Add(a, _consts[11]))
	jx = nu
	jy = nt
fm:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(jx+bN))))
	if nv != 0 {
		ew = 0
		goto Z
	}
	nw = *(*int32)(unsafe.Add(a, uint32(jy-538896)))
	jz = nw
fn:
	ew = jz
Z:
	l = ew
	goto f
fe:
	nh = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if nh != 25715 {
		goto fk
	}
	goto ff
fg:
	jc = base.I32_wrap_i64(int64(uint64(kf) >> 32))
	bJ = ja
	en = 147
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(uint32(en) >> 1)
	jd = bK<<2 + bJ
	ni = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[10])))
	eo = jc
	je = bI
	ep = ni
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if jf != jg {
		goto fq
	}
	eq = 1
	jh = je - eq
	if jh != 0 {
		eo = eo + eq
		je = jh
		ep = ep + eq
		goto fp
	}
	as = bJ
	bL = bK
aa:
	if bL != 0 {
		bJ = as
		en = bL
		goto fo
	}
	if as == 588 {
		er = 0
		goto Y
	}
	ji = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[10])))
	jj = 0
	bM = jj
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(ji+bM))))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(bM+jc))))
	if nj != nk {
		jn = jj
		goto fi
	}
	jk = bM + 1
	if bI != jk {
		bM = jk
		goto fr
	}
	jl = ji
	jm = as + 25926336
	goto fh
fq:
	if uint32(jg) <= uint32(jf) {
		as = bJ
		bL = bK
		goto aa
	}
	as = jd + 4
	bL = en + (bK ^ -1)
	goto aa
fl:
	jo = base.I32_wrap_i64(int64(uint64(kg) >> 32))
	bO = ja
	es = 50
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(uint32(es) >> 1)
	jp = bP<<2 + bO
	nq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[11])))
	et = jo
	jq = bN
	eu = nq
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if jr != js {
		goto fu
	}
	ev = 1
	jt = jq - ev
	if jt != 0 {
		et = et + ev
		jq = jt
		eu = eu + ev
		goto ft
	}
	at = bO
	bQ = bP
ab:
	if bQ != 0 {
		bO = at
		es = bQ
		goto fs
	}
	if at == 200 {
		ew = 0
		goto Z
	}
	ju = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[11])))
	jv = 0
	bR = jv
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(ju+bR))))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(bR+jo))))
	if nr != ns {
		jz = jv
		goto fn
	}
	jw = bR + 1
	if bN != jw {
		bR = jw
		goto fv
	}
	jx = ju
	jy = at + 25926928
	goto fm
fu:
	if uint32(js) <= uint32(jr) {
		at = bO
		bQ = bP
		goto ab
	}
	at = jp + 4
	bQ = es + (bP ^ -1)
	goto ab
e5:
	m.StepsLeft = b - 1
	K = Fn1018(m, l)
	a = m.M
	b = m.StepsLeft
	if K != 4 {
		goto ac
	}
	nx = *(*int32)(unsafe.Add(a, uint32(l)))
	if nx != 1702195828 {
		goto ac
	}
	ny = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(ny) < uint32(aX+3) {
		goto fw
	}
	jB = J
fx:
	nB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	nC = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	*(*uint16)(unsafe.Add(a, uint32(jB+nB))) = uint16(nC)
	L = 2
	goto k
ac:
	nD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(nD) < uint32(aX+4) {
		goto fy
	}
	jC = J
fz:
	nG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jD = jC + nG
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	*(*uint8)(unsafe.Add(a, uint32(jD)+2)) = uint8(nH)
	nI = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	*(*uint16)(unsafe.Add(a, uint32(jD))) = uint16(nI)
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ex = nJ + 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ex
	nK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(nK) < uint32(K+ex) {
		goto fA
	}
	jE = ex
fB:
	if K == 0 {
		L = K
		goto k
	}
	nN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, nN+jE, l, K)
	L = K
	goto k
fw:
	jA = 2
	m.StepsLeft = b - 1
	nz = Fn11088(m, c+32, jA, 64)
	a = m.M
	b = m.StepsLeft
	if nz != 0 {
		nA = *(*int32)(unsafe.Add(a, uint32(c)+36))
		jB = nA
		goto fx
	}
	av = jA
	aw = 0
	goto q
fy:
	m.StepsLeft = b - 1
	nE = Fn11088(m, c+32, 3, 64)
	a = m.M
	b = m.StepsLeft
	if nE == 0 {
		goto h
	}
	nF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jC = nF
	goto fz
fA:
	m.StepsLeft = b - 1
	nL = Fn11088(m, c+32, K, 64)
	a = m.M
	b = m.StepsLeft
	if nL == 0 {
		goto h
	}
	nM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jE = nM
	goto fB
X:
	nU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(nU) < uint32(s+J) {
		goto fC
	}
	jH = J
fD:
	if s == 0 {
		L = s
		goto k
	}
	nX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, nX+jH, D, s)
	L = s
	goto k
e6:
	jF = 2
	m.StepsLeft = b - 1
	nQ = Fn11088(m, c+32, jF, 64)
	a = m.M
	b = m.StepsLeft
	if nQ != 0 {
		nR = *(*int32)(unsafe.Add(a, uint32(c)+36))
		jG = nR
		goto e7
	}
	av = jF
	aw = 0
	goto q
fC:
	m.StepsLeft = b - 1
	nV = Fn11088(m, c+32, s, 64)
	a = m.M
	b = m.StepsLeft
	if nV == 0 {
		goto h
	}
	nW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jH = nW
	goto fD
by:
	eA = jK
	goto bz
K:
	eG = 1
	eH = au + eG
	m.StepsLeft = b - 1
	bS = Fn909(m, eH)
	a = m.M
	b = m.StepsLeft
	if eH != 0 {
		goto fE
	}
fF:
	if au != 0 {
		goto fG
	}
fH:
	jP = 0
	*(*uint8)(unsafe.Add(a, uint32(au+bS))) = uint8(jP)
	jQ = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bS
	if jQ == jP {
		eI = eG
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, jQ)
	a = m.M
	b = m.StepsLeft
	eI = eG
	goto M
bB:
	eE = 1
	jO = jL - eE
	if jO != 0 {
		eC = eC + eE
		eD = eD + eE
		jL = jO
		goto bA
	}
	eF = eB
	goto L
fE:
	base.MemoryFill(m, bS, int32(0), eH)
	goto fF
fG:
	base.MemoryCopy(m, bS, eA, au)
	goto fH
a3:
	m.StepsLeft = b - 1
	Fn1062(m, jS)
	a = m.M
	b = m.StepsLeft
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn1062(m, jT)
	a = m.M
	b = m.StepsLeft
	goto a6
au:
	bZ = aY
	jW = jV
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if uint32((eU-65)&255) < 26 {
		goto fJ
	}
	jX = eU
fK:
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(jX)
	jY = 1
	jZ = bZ + jY
	j0 = jW - jY
	if j0 != 0 {
		bZ = jZ
		jW = j0
		goto fI
	}
	j1 = jZ
	goto av
fJ:
	jX = eU + 32
	goto fK
ax:
	j2 = eV + 32
	goto ay
az:
	j4 = eW + 32
	goto aA
aB:
	j6 = eX + 32
	goto aC
aD:
	j8 = eY + 32
	goto aE
}
func Fn2907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ht, c, aa, bP, hu, hv, aI, do, bQ, dp, dq, hw, hx, dr, ds, dt int32
	var du, dv, dw, dx, hy, e, dy, dz, hz, dA, dB, hA, hB, bR, S, hC int32
	var ab, hD, hE, bS, dC, hF, hG, dD, hH, dE, hI, hJ, dF, dG, dH, aJ int32
	var aK, hK, hL, aL, bT, dI, dJ, hM, hN, hO, bU, hP, ac, dK, dL, hQ int32
	var dM, dN, hR, dO, dP, dQ, y, aM, hS, hT, dR, hU, hV, dS, aN, aO int32
	var dT, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, dU, h7, h8, bV int32
	var h9, ia, bW, dV, ib, ic, dW, id, dX, ie, ig, ih, bX, ii, ij, bY int32
	var dY, ik, il, dZ, im, d0, in, io, ip, d1, iq, ir, d2, d3, d4, d5 int32
	var is, it, d6, d7, iu, d8, ad, bZ, d9, ea, iv, iw, aP, eb, b0, b1 int32
	var ec, ix, iy, iz, ed, iA, iB, iC, iD, iE, ee, b2, z, g, D, n int32
	var ae, iF, af, iG, ag, iH, aQ, iI, aR, ef, aS, b3, eg, eh, aT, b4 int32
	var iJ, b5, aU, b6, b7, ei, ej, E, F, o, ah, iK, ai, iL, aj, iM int32
	var aV, iN, aW, ek, aX, b8, el, em, aY, b9, iO, ca, aZ, cb, cc, en int32
	var iP, a0, cd, eo, ep, iQ, iR, a1, eq, ce, cf, er, iS, iT, iU, es int32
	var iV, cg, iW, iX, iY, iZ, et, ch, A, h, G, p, ak, i0, al, i1 int32
	var am, i2, a2, i3, a3, eu, a4, ci, ev, ew, a5, cj, i4, ck, a6, cl int32
	var cm, ex, ey, H, I, q, an, i5, ao, i6, ap, i7, a7, i8, a8, ez int32
	var a9, cn, eA, eB, ba, co, i9, cp, bb, cq, cr, eC, ja, eD, bc, eE int32
	var aq, cs, jb, eF, ct, jc, jd, je, jf, T, i, bd, be, eG, J, cu int32
	var bf, eH, eI, eJ, bg, eK, bh, cv, cw, eL, bi, bj, jg, eM, cx, eN int32
	var eO, eP, eQ, jh, cy, cz, cA, eR, ji, eS, cB, eT, cC, cD, jj, eU int32
	var eV, jk, bk, cE, cF, eW, jl, eX, jm, eY, jn, jo, U, eZ, e0, e1 int32
	var bl, bm, jp, jq, bn, cG, e2, e3, jr, js, jt, cH, ju, ar, e4, e5 int32
	var jv, jw, e6, e7, as, cI, jx, e8, jy, jz, jA, jB, jC, bo, jD, jE int32
	var e9, jF, jG, fa, jH, jI, fb, jJ, cJ, jK, fc, fd, fe, bp, bq, jL int32
	var jM, br, cK, ff, fg, jN, jO, jP, cL, jQ, at, fh, fi, jR, jS, fj int32
	var fk, cM, jT, jU, K, jV, w, fl, jW, jX, fm, cN, bs, fn, jY, jZ int32
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, fo, j9, cO, fp, fq, fr, fs int32
	var r, au, cP, u, ft, fu, fv, fw, fx, fy, ka, fz, fA, fB, kb, kc int32
	var av, kd, fC, ke, kf, kg, kh, fD, fE, cQ, aw, bt, V, ki, fF, ax int32
	var W, fG, fH, kj, fI, cR, cS, fJ, kk, fK, fL, fM, fN, cT, kl, fO int32
	var km, fP, fQ, kn, fR, fS, ko, fT, kp, kq, fU, kr, X, ks, kt, ay int32
	var fV, fW, ku, fX, fY, kv, kw, fZ, f0, cU, f1, f2, kx, f3, f4, L int32
	var ky, kz, f5, kA, kB, kC, cV, kD, f6, f7, kE, N, Y, Z, cW, f8 int32
	var f9, ga, kF, bu, kG, gb, kH, bv, kI, kJ, bw, kK, v, gc, az, gd int32
	var ge, kL, gf, kM, kN, f, kO, kP, kQ, kR, kS, gg, kT, kU, kV, kW int32
	var kX, gh, kY, j, k, bx, by, bz, bA, gi, gj, gk, gl, gm, gn, cX int32
	var gp, gq, kZ, B, k0, k1, cY, k2, k3, k4, k5, k6, gr, k7, k8, gs int32
	var cZ, k9, C, la, lb, lc, c0, ld, le, lf, lg, gt, gu, gv, gw, lh int32
	var gx, bB, gy, c1, li, c2, gz, lj, gA, lk, ll, gB, lm, c3, gC, aA int32
	var gD, c4, ln, gE, lo, lp, gF, gG, gH, lq, lr, c5, ls, lt, c6, x int32
	var gI, gJ, lu, gK, gL, lv, gM, lw, lx, gN, ly, lz, gO, lA, gP, c7 int32
	var gQ, lB, gR, lC, bC, gS, c8, gT, lD, lE, gU, gV, gW, lF, lG, lH int32
	var lI, gX, aB, gY, c9, lJ, gZ, lK, lL, g0, lM, g1, g2, l, O, P int32
	var s, aC, lN, aD, lO, aE, lP, bD, lQ, bE, g3, bF, da, g4, g5, bG int32
	var db, lR, dc, bH, dd, de, g6, g7, Q, R, t, aF, lS, aG, lT, aH int32
	var lU, bI, lV, bJ, g8, bK, df, g9, ha, bL, dg, lW, dh, bM, di, dj int32
	var hb, lX, hc, bN, hd, he, hf, lY, hg, lZ, bO, l5, hh, dk, dl, hi int32
	var hj, hk, l6, hl, hm, l7, hn, l8, l9, ho, ma, hp, hq, mb, d, dm int32
	var mc int32
	var hr, md, me, mf, dn, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq int64
	var mr, ms, mt, mu, mv, mw, hs, mx, my, mz int64
	_, _, _, _, _, _, _ = iJ, iO, i4, i9, kN, lR, lW
	ht = m.G0
	c = ht - 256
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aa)+100))
	if bP == 0 {
		goto Z
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bP)+104))
	*(*int32)(unsafe.Add(a, uint32(bP)+104)) = hv + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	do = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(aa)+100))
	if bQ != 0 {
		goto aa
	}
	dp = do
	dq = aI
ab:
	dr = dp
	ds = dq
	dt = c + 40
	du = c + 36
	dv = c + 44
	dw = c + 32
ac:
	if uint32(dr) < uint32(c) {
		goto ad
	}
	dx = ds
ae:
	hy = 1
	*(*uint8)(unsafe.Add(a, uint32(dx)+72)) = uint8(hy)
	d = 0
a:
	dm = *(*int32)(unsafe.Add(a, uint32(aa)+100))
	if dm != 0 {
		goto af
	}
ag:
	m.G0 = c + 256
	m.StepsLeft = b
	return d
ad:
	e = l0 + 936
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dy != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	hA = Fn3359(m, e, c+222, 1)
	a = m.M
	b = m.StepsLeft
	if hA == 0 {
		goto ai
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+222)))
	bR = hB
aj:
	S = l0 + 628
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ab = *(*int32)(unsafe.Add(a, uint32(S+hC<<5)))
	if bR&255 == 17 {
		goto ak
	}
	bV = bR
al:
	if bV&255 == 19 {
		goto am
	}
	bX = bV
an:
	if bX&255 == 20 {
		goto ao
	}
	d2 = bX
ap:
	d3 = 0
	d4 = d2&255 - 57
	if d4 != 0 {
		goto aq
	}
	a0 = l0 + 624
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eo = a0 + cd<<5
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ep != 0 {
		goto ar
	}
	cg = 0
	m.StepsLeft = b - 1
	iW = Fn3359(m, e, c+56, cg)
	a = m.M
	b = m.StepsLeft
	if iW == cg {
		d = cg
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	iY = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	et = iX + 1
	ch = iZ
	A = iY
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = et
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ch - 1) & 3
	h = l0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(h)+532))
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(G) < uint32(p) {
		goto at
	}
	m.StepsLeft = b - 1
	Fn10874(m, G, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	hw = *(*int32)(unsafe.Add(a, uint32(bQ)+104))
	hx = *(*int32)(unsafe.Add(a, uint32(bQ)+108))
	if uint32(hx) <= uint32(hw) {
		dx = aI
		goto ae
	}
	dr = do
	ds = aI
	dt = c + 40
	du = c + 36
	dv = c + 44
	dw = c + 32
	goto ac
Z:
	hu = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	dp = hu
	dq = aa
	goto ab
ah:
	dz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dy - dz
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dA = (hz + dz) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dA
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dA<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+222)) = uint8(dB)
	bR = dB
	goto aj
ai:
	d = 0
	goto a
s:
	dk = 1
	dl = hh & 255
	if dk<<(uint(dl)%32)&86063 != 0 {
		goto au
	}
	hi = 0
av:
	if hi != 0 {
		d = dk
		goto a
	}
	switch dl - 94 {
	case 0:
		d = dk
		goto a
	default:
	case 7:
		goto aw
	}
l:
	hp = 1
	hq = 0
	m.StepsLeft = b - 1
	mb = Fn2907(m, l0, l1, hp, hp, hq)
	a = m.M
	b = m.StepsLeft
	d = base.B2i32(mb != hq)
	goto a
t:
	m.StepsLeft = b - 1
	Fn11139(m, e, c+56, 312, 936)
	a = m.M
	b = m.StepsLeft
	c1 = *(*int32)(unsafe.Add(a, uint32(gy)))
	li = *(*int32)(unsafe.Add(a, uint32(c1)+68))
	if uint32(bB) < uint32(li) {
		goto ax
	}
ay:
	c3 = 0
	gC = c + 223
	aA = e - 936
	gD = *(*int32)(unsafe.Add(a, uint32(aA)+756))
	if gD != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	lp = Fn3359(m, e, gC, 1)
	a = m.M
	b = m.StepsLeft
	gF = lp
aA:
	if gF == 0 {
		d = c3
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gG - gH) & 3
	lq = *(*int32)(unsafe.Add(a, uint32(S+gG<<5)))
	lr = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lr + gH
	c5 = 0
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(c)+223)))
	if ls != 57 {
		bO = c5
		goto m
	}
	lt = m.G0
	c6 = lt - 16
	m.G0 = c6
	x = e - 936
	gI = *(*int32)(unsafe.Add(a, uint32(x)+756))
	if gI != 0 {
		goto aB
	}
	gL = c6 + 15
	m.StepsLeft = b - 1
	lv = Fn3359(m, e, gL, 1)
	a = m.M
	b = m.StepsLeft
	if lv == 0 {
		goto u
	}
	gM = gL
aC:
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	if lw == 57 {
		goto u
	}
	lx = *(*int32)(unsafe.Add(a, uint32(x)+756))
	gN = 1
	*(*int32)(unsafe.Add(a, uint32(x)+756)) = lx + gN
	ly = *(*int32)(unsafe.Add(a, uint32(x)+752))
	*(*int32)(unsafe.Add(a, uint32(x)+752)) = (ly - gN) & 3
u:
	m.G0 = c6 + 16
	lz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gO = i + lz<<5
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if lA == 0 {
		goto v
	}
	gP = c + 224
	c7 = l0 + 88
	gQ = *(*int32)(unsafe.Add(a, uint32(gO)+8))
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	gR = 0
	lC = *(*int32)(unsafe.Add(a, uint32(c7)+528))
	bC = lB - lC
	gS = bC + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if uint32(gS) < uint32(c8) {
		goto aD
	}
	gV = gR
	gW = gR
aE:
	*(*uint8)(unsafe.Add(a, uint32(gP)+1)) = uint8(gW)
	*(*uint8)(unsafe.Add(a, uint32(gP))) = uint8(gV)
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+225)))
	if lF == 0 {
		goto aF
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	if lG == 0 {
		goto v
	}
	lH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(i+(lH+1)&3<<5))))
	bN = lI
aG:
	hd = 255
	if base.B2i32(bN&hd == 17)|base.B2i32(uint32((bN-56)&hd) < 16) != 0 {
		bO = 1
		goto m
	}
	he = bN - 15
	if uint32(he&255) < 64 {
		goto aH
	}
aI:
	lY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hg = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lY + hg
	lZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (lZ - hg) & 3
	bO = 0
m:
	m.StepsLeft = b - 1
	l5 = Fn2931(m, l0, 11, lq, l1, l2, c5, 2, c5, bO, 0)
	a = m.M
	b = m.StepsLeft
	d = l5
	goto a
w:
	gc = c + 27
	az = e - 936
	gd = *(*int32)(unsafe.Add(a, uint32(az)+756))
	if gd != 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	kN = Fn3359(m, e, gc, 1)
	a = m.M
	b = m.StepsLeft
aK:
	f = 0
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	switch kO - 110 {
	case 0:
		goto aL
	case 1:
		bx = f
		by = 1149
		bz = f
		bA = f
		goto e
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	case 8:
		goto aS
	case 9:
		goto aT
	case 10:
		goto aU
	case 11:
		goto aV
	case 12:
		goto aW
	case 13:
		goto aX
	case 14:
		goto aY
	case 15:
		goto aZ
	default:
	}
	if l4 == 0 {
		goto a0
	}
	kT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if kT != 1 {
		goto x
	}
	kU = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if kU == 1 {
		goto x
	}
	my = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(l4)+20)) = my
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = 1
x:
	kV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if kV != 1 {
		goto n
	}
	kW = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if kW == 1 {
		goto n
	}
	mz = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = mz
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 1
n:
	kX = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	gh = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = kX + gh
	kY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (kY - gh) & 3
	d = v
	goto a
a1:
	kJ = m.G0
	bw = kJ - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(bw))) = bT
	m.StepsLeft = b - 1
	kK = Fn10873(m, 8584077, bw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = kK
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if hD != 0 {
		goto a2
	}
	bS = 0
	dC = c + 56
	m.StepsLeft = b - 1
	hF = Fn3359(m, e, dC, bS)
	a = m.M
	b = m.StepsLeft
	if hF == bS {
		d = bS
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hG + dD
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (hH - dD) & 3
	dE = dC
a3:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+hI)+785)))
	if hJ == 1 {
		goto a4
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+222)))
	bV = h8
	goto al
a2:
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dE = l0 + (hE+1)&3<<5 + 624
	goto a3
a4:
	dF = l0 + 624
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dH = dG << 5
	aJ = dF + dH
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if uint32((aK-17)&255) <= 1 {
		goto a5
	}
	dM = 255
	dN = (aK&dM - 25) & dM
	if uint32(dN) <= 81 {
		goto a6
	}
	dO = 0
a7:
	dP = aK
	dQ = dH
	y = dO
a8:
	aM = 0
	hS = *(*int32)(unsafe.Add(a, uint32(dQ+S)))
	m.StepsLeft = b - 1
	hT = Fn2679(m, l0, y, hS, l2, dP&255)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(hT == aM)|base.B2i32(y == aM) != 0 {
		d = aM
		goto a
	}
	if y == 536870925 {
		goto a9
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hr = *(*int64)(unsafe.Add(a, uint32(S+hV<<5)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = y
	if y == 536870934 {
		goto ba
	}
bb:
	if y == 536871040 {
		goto bc
	}
	dS = 15
bd:
	aN = dS
y:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	hW = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(hW)+4)))
	if hX&7 != 0 {
		goto o
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aO)+96))
	if dT != hY {
		goto o
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+460))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+32))
	if h1 != 0 {
		goto o
	}
	d = aN
	goto a
a5:
	hK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if aL&-268435456 == 268435456 {
		goto be
	}
	bU = aL & -268238848
	if bU != 537001984 {
		goto bf
	}
	ac = 2
f:
	if ac != hL-hK {
		goto bg
	}
	dK = aK
bh:
	dL = dG << 5
	hQ = *(*int32)(unsafe.Add(a, uint32(dF+dL)+16))
	dP = dK
	dQ = dL
	y = hQ
	goto a8
be:
	bT = aL & 268435455
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+276))
	if uint32(dJ) <= uint32(bT) {
		goto a1
	}
	hM = *(*int32)(unsafe.Add(a, uint32(dI)+272))
	hN = *(*int32)(unsafe.Add(a, uint32(hM+bT<<2)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	ac = hO
	goto f
bi:
	ac = 3
	goto f
bf:
	if bU == 536936448 {
		ac = 1
		goto f
	}
	if bU != 536870912 {
		goto bi
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aL&65535*12)+uint32(_consts[12])))
	ac = hP
	goto f
bg:
	dK = 126
	goto bh
a6:
	hR = *(*int32)(unsafe.Add(a, uint32(dN<<2)+uint32(_consts[13])))
	dO = hR
	goto a7
a9:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hU = *(*int32)(unsafe.Add(a, uint32(dR)+168))
	*(*int32)(unsafe.Add(a, uint32(dR)+168)) = hU + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	aN = 16
	goto y
ba:
	if base.I32_wrap_i64(int64(uint64(hr)>>32)) == base.I32_wrap_i64(hr)+5 {
		aN = 19
		goto y
	}
	goto bb
bc:
	dS = 18
	goto bd
o:
	h2 = *(*int32)(unsafe.Add(a, uint32(dT)+24))
	h3 = *(*int32)(unsafe.Add(a, uint32(aO)+160))
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h6
	md = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c))) = md
	dU = 0
	m.StepsLeft = b - 1
	h7 = Fn3150(m, h5, h4, y, dU, h3, h2, c)
	a = m.M
	b = m.StepsLeft
	if h7 == dU {
		d = aM
		goto a
	}
	d = aN
	goto a
am:
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if h9 != 0 {
		goto bj
	}
	bW = 0
	dV = c + 56
	m.StepsLeft = b - 1
	ib = Fn3359(m, e, dV, bW)
	a = m.M
	b = m.StepsLeft
	if ib == bW {
		d = bW
		goto a
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ic + dW
	id = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (id - dW) & 3
	dX = dV
bk:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ie)+785)))
	if ig != 0 {
		goto bl
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(c)+222)))
	bX = ih
	goto an
bj:
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dX = l0 + (ia+1)&3<<5 + 624
	goto bk
bl:
	d = 1
	goto a
ao:
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ii != 0 {
		goto bm
	}
	bY = 0
	dY = c + 56
	m.StepsLeft = b - 1
	ik = Fn3359(m, e, dY, bY)
	a = m.M
	b = m.StepsLeft
	if ik == bY {
		d = bY
		goto a
	}
	il = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = il + dZ
	im = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (im - dZ) & 3
	d0 = dY
bn:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(l0+in)+785)))
	if io == 1 {
		goto bo
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(c)+222)))
	d2 = ir
	goto ap
bm:
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d0 = l0 + (ij+1)&3<<5 + 624
	goto bn
bo:
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d1 = ip << 5
	iq = *(*int32)(unsafe.Add(a, uint32(l0+d1+640)))
	me = *(*int64)(unsafe.Add(a, uint32(d1+S)))
	*(*int64)(unsafe.Add(a, uint32(l0)+924)) = me
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = iq
	d = 32
	goto a
bp:
	kH = m.G0
	bv = kH - 16
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(bv))) = aP
	m.StepsLeft = b - 1
	kI = Fn10873(m, 8584077, bv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = kI
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	gb = 0
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, gb, 1)
	a = m.M
	b = m.StepsLeft
	d = gb
	goto a
br:
	kF = m.G0
	bu = kF - 16
	m.G0 = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(bu))) = a1
	m.StepsLeft = b - 1
	kG = Fn10873(m, 8584077, bu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = kG
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	ga = 0
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, ga, 1)
	a = m.M
	b = m.StepsLeft
	d = ga
	goto a
g:
	cs = l0 + 756
	jb = *(*int32)(unsafe.Add(a, uint32(cs)))
	eF = 1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jb + eF
	ct = l0 + 752
	jc = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = (jc - eF) & 3
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(c)+188)) = dn
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = dn
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = dn
	jd = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jd
	je = int32(*(*uint8)(unsafe.Add(a, uint32(l0+764))))
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(je)
	jf = *(*int32)(unsafe.Add(a, uint32(l0+760)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jf
	mg = *(*int64)(unsafe.Add(a, uint32(l0+768)))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = mg
	T = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = T
	i = l0 + 624
	bd = *(*int32)(unsafe.Add(a, uint32(ct)))
	be = i + bd<<5
	mh = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(be)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(be)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(be)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = mk
	if T != 0 {
		goto bt
	}
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(jh)+68))
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	cA = l0 + 12
	if aq == cz {
		fp = cy
		fq = cA
		goto z
	}
	eR = c + 224
	m.StepsLeft = b - 1
	ji = Fn3359(m, e, eR, 1)
	a = m.M
	b = m.StepsLeft
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ji == 0 {
		bk = eS
		cE = cy
		cF = cA
		goto A
	}
	cB = eS
	eT = eR
	cC = cy
	cD = cA
bu:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	if jj == 57 {
		bk = cB
		cE = cC
		cF = cD
		goto A
	}
	eU = 1
	eV = cB + eU
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eV
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jk - eU) & 3
	bk = eV
	cE = cC
	cF = cD
A:
	if bk != 0 {
		goto bv
	}
	eY = 0
	m.StepsLeft = b - 1
	jn = Fn3359(m, e, c+224, eY)
	a = m.M
	b = m.StepsLeft
	if jn == eY {
		goto h
	}
bw:
	jo = m.G0
	U = jo - 32
	m.G0 = U
	eZ = l0 + 624
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	e1 = e0 << 5
	bl = eZ + e1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if uint32((bm-17)&255) <= 1 {
		goto bx
	}
	m.StepsLeft = b - 1
	jw = Fn3364(m, bm&255)
	a = m.M
	b = m.StepsLeft
	e6 = bm
	e7 = e1
	as = jw
by:
	cI = *(*int32)(unsafe.Add(a, uint32(l0+e7+628)))
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(jx)+8))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+5)))
	if jy&1 == 0 {
		goto bz
	}
bA:
	if as == 536871040 {
		goto bB
	}
	if as != 536870925 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 8432773
	m.StepsLeft = b - 1
	jA = Fn2688(m, l0, cI, 171, U)
	a = m.M
	b = m.StepsLeft
	if jA == 0 {
		goto p
	}
	bo = 536870925
q:
	m.G0 = U + 32
	if bo == 0 {
		goto h
	}
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if jD != 0 {
		goto bC
	}
	m.StepsLeft = b - 1
	jF = Fn3359(m, e, c+27, 1)
	a = m.M
	b = m.StepsLeft
	if jF == 0 {
		goto h
	}
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jG + fa
	jH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jH - fa) & 3
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	fb = jI
bD:
	if fb&255 == 109 {
		bB = cE
		gy = cF
		goto t
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jJ + cJ
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jK - cJ) & 3
	fc = l0 + 624
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fe = fd << 5
	bp = fc + fe
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if uint32((bq-17)&255) <= uint32(cJ) {
		goto bE
	}
	m.StepsLeft = b - 1
	jS = Fn3364(m, bq&255)
	a = m.M
	b = m.StepsLeft
	fj = bq
	fk = fe
	cM = jS
bF:
	jT = *(*int32)(unsafe.Add(a, uint32(l0+fk+628)))
	m.StepsLeft = b - 1
	jU = Fn2679(m, l0, cM, jT, l2, fj&255)
	a = m.M
	b = m.StepsLeft
	if jU != 0 {
		goto bG
	}
	K = 0
bH:
	if K == 0 {
		goto h
	}
	jV = m.G0
	w = jV - 32
	m.G0 = w
	if K == 536870925 {
		goto bI
	}
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hs = *(*int64)(unsafe.Add(a, uint32(l0+jX<<5+628)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = K
	if K == 536870934 {
		goto bJ
	}
bK:
	if K == 536871040 {
		goto bL
	}
	fm = 15
bM:
	cN = fm
C:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	jY = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(jY)+4)))
	if jZ&7 != 0 {
		goto D
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bs)+96))
	if fn != j0 {
		goto D
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+460))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+32))
	if j3 == 0 {
		goto bN
	}
D:
	j4 = *(*int32)(unsafe.Add(a, uint32(fn)+24))
	j5 = *(*int32)(unsafe.Add(a, uint32(bs)+160))
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j8 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j8
	mx = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = mx
	fo = 0
	m.StepsLeft = b - 1
	j9 = Fn3150(m, j7, j6, K, fo, j5, j4, w)
	a = m.M
	b = m.StepsLeft
	if j9 == fo {
		cO = 0
		goto bO
	}
bN:
	cO = cN
bO:
	m.G0 = w + 32
	if cO != 0 {
		v = cO
		goto w
	}
h:
	d = 0
	goto a
aq:
	if d4 != 14 {
		aq = d3
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	is = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	it = *(*int32)(unsafe.Add(a, uint32(is)+4))
	d6 = 32772
	if it&d6 != d6 {
		aq = d3
		goto g
	}
	d7 = l0 + 752
	iu = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = 5
	mf = *(*int64)(unsafe.Add(a, uint32(S+iu<<(uint(d8)%32))))
	*(*uint32)(unsafe.Add(a, uint32(d5)+152)) = uint32(mf)
	ad = l0 + 624
	bZ = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = ad + bZ<<(uint(d8)%32)
	ea = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if ea != 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	iB = Fn3359(m, e, c+56, 1)
	a = m.M
	b = m.StepsLeft
	if iB == 0 {
		goto bQ
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	iD = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ee = iC + 1
	b2 = iE
	z = iD
bR:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ee
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (b2 - 1) & 3
	g = l0 + 88
	D = *(*int32)(unsafe.Add(a, uint32(g)+532))
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(D) < uint32(n) {
		goto bS
	}
	m.StepsLeft = b - 1
	Fn10874(m, D, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	d = 0
	goto a
bP:
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	iw = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	aP = iv - iw
	eb = aP + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(b0) <= uint32(eb) {
		goto bq
	}
	if uint32(b0) <= uint32(aP) {
		goto bp
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ix = *(*int32)(unsafe.Add(a, uint32(ec+aP<<2)))
	if uint32(b1) < uint32(ix) {
		goto bT
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ec+eb<<2)))
	if !(uint32(iy) <= uint32(b1)) {
		iz = int32(*(*uint8)(unsafe.Add(a, uint32(ad+(bZ+1)&3<<5))))
		hh = iz
		goto s
	}
bT:
	ed = (bZ + 1) & 3
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(ad+ed<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(iA)
	ee = ea
	b2 = ed
	z = b1
	goto bR
E:
	ej = ad + b2<<5
	E = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	F = *(*int32)(unsafe.Add(a, uint32(g)+532))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(F) < uint32(o) {
		goto bU
	}
	m.StepsLeft = b - 1
	Fn10874(m, F, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	m.StepsLeft = b - 1
	Fn10874(m, aT, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	m.StepsLeft = b - 1
	Fn10874(m, aQ, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	m.StepsLeft = b - 1
	Fn10874(m, ag, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	m.StepsLeft = b - 1
	Fn10874(m, af, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(ae+D<<2)))
	if uint32(iF) <= uint32(z) {
		goto bZ
	}
	aR = 0
b0:
	ef = n - 2
	if uint32(ef) <= uint32(aR) {
		goto b1
	}
	aS = aR
	b3 = ef
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = 1
	eh = int32(uint32(b3-aS)>>(uint(eg)%32)) + aS
	aT = eh + eg
	if uint32(n) <= uint32(aT) {
		goto bV
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ae+aT<<2)))
	iJ = base.B2i32(uint32(z) < uint32(b4))
	if uint32(z) < uint32(b4) {
		goto b3
	}
	b5 = b3
b4:
	if uint32(z) < uint32(b4) {
		goto b5
	}
	aU = aT
b6:
	if uint32(aU) < uint32(b5) {
		aS = aU
		b3 = b5
		goto b2
	}
	b6 = aU
b7:
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = b6
	b7 = b6
F:
	ei = b7
	goto E
bZ:
	af = D + 1
	if uint32(n) <= uint32(af) {
		goto bY
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ae+af<<2)))
	if uint32(z) < uint32(iG) {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = af
	ag = D + 2
	if uint32(n) <= uint32(ag) {
		goto bX
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ae+ag<<2)))
	if uint32(z) < uint32(iH) {
		b7 = af
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = ag
	aQ = D + 3
	if uint32(n) <= uint32(aQ) {
		goto bW
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ae+aQ<<2)))
	if uint32(z) < uint32(iI) {
		b7 = ag
		goto F
	}
	aR = aQ
	goto b0
b8:
	ei = D
	goto E
b1:
	b6 = aR
	goto b7
b3:
	b5 = eh
	goto b4
b5:
	aU = aS
	goto b6
G:
	if ei == en {
		goto b9
	}
	d = 1
	goto a
ca:
	m.StepsLeft = b - 1
	Fn10874(m, aY, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	m.StepsLeft = b - 1
	Fn10874(m, aV, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	m.StepsLeft = b - 1
	Fn10874(m, aj, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	m.StepsLeft = b - 1
	Fn10874(m, ai, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(ah+F<<2)))
	if uint32(iK) <= uint32(E) {
		goto ce
	}
	aW = 0
cf:
	ek = o - 2
	if uint32(ek) <= uint32(aW) {
		goto cg
	}
	aX = aW
	b8 = ek
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = 1
	em = int32(uint32(b8-aX)>>(uint(el)%32)) + aX
	aY = em + el
	if uint32(o) <= uint32(aY) {
		goto ca
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ah+aY<<2)))
	iO = base.B2i32(uint32(E) < uint32(b9))
	if uint32(E) < uint32(b9) {
		goto ci
	}
	ca = b8
cj:
	if uint32(E) < uint32(b9) {
		goto ck
	}
	aZ = aY
cl:
	if uint32(aZ) < uint32(ca) {
		aX = aZ
		b8 = ca
		goto ch
	}
	cb = aZ
cm:
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = cb
	cc = cb
H:
	en = cc
	goto G
ce:
	ai = F + 1
	if uint32(o) <= uint32(ai) {
		goto cd
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ah+ai<<2)))
	if uint32(E) < uint32(iL) {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = ai
	aj = F + 2
	if uint32(o) <= uint32(aj) {
		goto cc
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ah+aj<<2)))
	if uint32(E) < uint32(iM) {
		cc = ai
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = aj
	aV = F + 3
	if uint32(o) <= uint32(aV) {
		goto cb
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ah+aV<<2)))
	if uint32(E) < uint32(iN) {
		cc = aj
		goto H
	}
	aW = aV
	goto cf
cn:
	en = F
	goto G
cg:
	cb = aW
	goto cm
ci:
	ca = em
	goto cj
ck:
	aZ = aX
	goto cl
b9:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	hh = iP
	goto s
I:
	eE = 255
	if base.B2i32(bc&eE == 17)|base.B2i32(uint32((bc-56)&eE) < 16) != 0 {
		aq = 1
		goto g
	}
	aq = base.B2i32(uint32((bc-73)&255) < 6)
	goto g
ar:
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	iR = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	a1 = iQ - iR
	eq = a1 + 1
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(ce) <= uint32(eq) {
		goto bs
	}
	if uint32(ce) <= uint32(a1) {
		goto br
	}
	cf = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	er = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	iS = *(*int32)(unsafe.Add(a, uint32(er+a1<<2)))
	if uint32(cf) < uint32(iS) {
		goto co
	}
	iT = *(*int32)(unsafe.Add(a, uint32(er+eq<<2)))
	if !(uint32(iT) <= uint32(cf)) {
		iU = int32(*(*uint8)(unsafe.Add(a, uint32(a0+(cd+1)&3<<5))))
		bc = iU
		goto I
	}
co:
	es = (cd + 1) & 3
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(a0+es<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(iV)
	et = ep
	ch = es
	A = cf
	goto as
J:
	ey = a0 + ch<<5
	H = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	I = *(*int32)(unsafe.Add(a, uint32(h)+532))
	q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(I) < uint32(q) {
		goto cp
	}
	m.StepsLeft = b - 1
	Fn10874(m, I, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	m.StepsLeft = b - 1
	Fn10874(m, a5, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	m.StepsLeft = b - 1
	Fn10874(m, a2, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	m.StepsLeft = b - 1
	Fn10874(m, am, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	m.StepsLeft = b - 1
	Fn10874(m, al, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(ak+G<<2)))
	if uint32(i0) <= uint32(A) {
		goto cu
	}
	a3 = 0
cv:
	eu = p - 2
	if uint32(eu) <= uint32(a3) {
		goto cw
	}
	a4 = a3
	ci = eu
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = 1
	ew = int32(uint32(ci-a4)>>(uint(ev)%32)) + a4
	a5 = ew + ev
	if uint32(p) <= uint32(a5) {
		goto cq
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ak+a5<<2)))
	i4 = base.B2i32(uint32(A) < uint32(cj))
	if uint32(A) < uint32(cj) {
		goto cy
	}
	ck = ci
cz:
	if uint32(A) < uint32(cj) {
		goto cA
	}
	a6 = a5
cB:
	if uint32(a6) < uint32(ck) {
		a4 = a6
		ci = ck
		goto cx
	}
	cl = a6
cC:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = cl
	cm = cl
K:
	ex = cm
	goto J
cu:
	al = G + 1
	if uint32(p) <= uint32(al) {
		goto ct
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(ak+al<<2)))
	if uint32(A) < uint32(i1) {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = al
	am = G + 2
	if uint32(p) <= uint32(am) {
		goto cs
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(ak+am<<2)))
	if uint32(A) < uint32(i2) {
		cm = al
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = am
	a2 = G + 3
	if uint32(p) <= uint32(a2) {
		goto cr
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ak+a2<<2)))
	if uint32(A) < uint32(i3) {
		cm = am
		goto K
	}
	a3 = a2
	goto cv
cD:
	ex = G
	goto J
cw:
	cl = a3
	goto cC
cy:
	ck = ew
	goto cz
cA:
	a6 = a4
	goto cB
L:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	if eC != ex {
		goto cE
	}
	eD = ja
cF:
	bc = eD
	goto I
cG:
	m.StepsLeft = b - 1
	Fn10874(m, ba, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	m.StepsLeft = b - 1
	Fn10874(m, a7, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	m.StepsLeft = b - 1
	Fn10874(m, ap, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	m.StepsLeft = b - 1
	Fn10874(m, ao, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(an+I<<2)))
	if uint32(i5) <= uint32(H) {
		goto cK
	}
	a8 = 0
cL:
	ez = q - 2
	if uint32(ez) <= uint32(a8) {
		goto cM
	}
	a9 = a8
	cn = ez
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = 1
	eB = int32(uint32(cn-a9)>>(uint(eA)%32)) + a9
	ba = eB + eA
	if uint32(q) <= uint32(ba) {
		goto cG
	}
	co = *(*int32)(unsafe.Add(a, uint32(an+ba<<2)))
	i9 = base.B2i32(uint32(H) < uint32(co))
	if uint32(H) < uint32(co) {
		goto cO
	}
	cp = cn
cP:
	if uint32(H) < uint32(co) {
		goto cQ
	}
	bb = ba
cR:
	if uint32(bb) < uint32(cp) {
		a9 = bb
		cn = cp
		goto cN
	}
	cq = bb
cS:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = cq
	cr = cq
M:
	eC = cr
	goto L
cK:
	ao = I + 1
	if uint32(q) <= uint32(ao) {
		goto cJ
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(an+ao<<2)))
	if uint32(H) < uint32(i6) {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = ao
	ap = I + 2
	if uint32(q) <= uint32(ap) {
		goto cI
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(an+ap<<2)))
	if uint32(H) < uint32(i7) {
		cr = ao
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = ap
	a7 = I + 3
	if uint32(q) <= uint32(a7) {
		goto cH
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(an+a7<<2)))
	if uint32(H) < uint32(i8) {
		cr = ap
		goto M
	}
	a8 = a7
	goto cL
cT:
	eC = I
	goto L
cM:
	cq = a8
	goto cS
cO:
	cp = eB
	goto cP
cQ:
	bb = a9
	goto cR
cE:
	eD = 1
	goto cF
z:
	fr = c + 28
	m.StepsLeft = b - 1
	fs = Fn2943(m, l0, l2, l3, fr, 1)
	a = m.M
	b = m.StepsLeft
	if fs == 0 {
		goto r
	}
	r = 0
	au = fs
	cP = fr
	u = 2
	ft = dw
	fu = dt
	fv = du
	fw = dv
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fx != 0 {
		goto cV
	}
	fB = 0
	m.StepsLeft = b - 1
	kb = Fn3359(m, e, c+223, fB)
	a = m.M
	b = m.StepsLeft
	if kb == fB {
		goto r
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+223)))
	av = kc
cW:
	kd = base.B2i32(au != 20)
	if kd == 0 {
		goto cX
	}
	if av&255 == 94 {
		goto cY
	}
	if uint32((av-79)&255) <= 25 {
		fC = av
		goto N
	}
	bt = u
	V = 1164
O:
	if r <= 0 {
		goto cZ
	}
	if V == 1164 {
		goto c0
	}
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1+c+222))))
	fF = ki
	ax = bt
	W = V
c1:
	fG = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[14])))
	fH = fF & 65535
	if fH != 1164 {
		goto c2
	}
	fI = 0
c3:
	if fI < fG {
		N = r
		Y = ax
		Z = W
		goto d
	}
	if r == 1 {
		goto c4
	}
	cR = r
	cS = c + 220 + r<<1
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(cS))))
	if fJ != 1164 {
		goto c6
	}
	fK = 0
c7:
	if fK < fG {
		goto c8
	}
	fL = 2
	fM = cR - 1
	if uint32(fL) <= uint32(fM) {
		cR = fM
		cS = cS - fL
		goto c5
	}
	N = 0
	Y = ax
	Z = W
d:
	cW = 1
	*(*uint16)(unsafe.Add(a, uint32(c+224+N<<(uint(cW)%32)))) = uint16(Z)
	f8 = 0
	m.StepsLeft = b - 1
	f9 = Fn2943(m, l0, l2, l3, f8, cW)
	a = m.M
	b = m.StepsLeft
	if f9 != 0 {
		r = N + cW
		au = f9
		cP = f8
		u = Y
		ft = 4
		fu = 12
		fv = 8
		fw = 16
		goto cU
	}
r:
	d = 0
	goto a
bt:
	eG = 0
	if T != 1 {
		goto c9
	}
	cw = eG
da:
	eL = 5
	bi = c + 120 + cw<<(uint(eL)%32)
	bj = i + (cw+bd+1)&3<<(uint(eL)%32)
	mt = *(*int64)(unsafe.Add(a, uint32(bj)+24))
	*(*int64)(unsafe.Add(a, uint32(bi)+24)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(bj)+16))
	*(*int64)(unsafe.Add(a, uint32(bi)+16)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(bi))) = mw
db:
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(jg)+68))
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	eN = l0 + 12
	if aq == cx {
		fp = eM
		fq = eN
		goto z
	}
	eO = 1
	eP = T - eO
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eP
	eQ = (bd + eO) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eQ
	cB = eP
	eT = i + eQ<<5
	cC = eM
	cD = eN
	goto bu
c9:
	J = c + 152
	cu = eG
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = J - 32
	eH = cu + bd
	eI = 3
	eJ = 5
	bg = i + (eH+1)&eI<<(uint(eJ)%32)
	ml = *(*int64)(unsafe.Add(a, uint32(bg)+24))
	*(*int64)(unsafe.Add(a, uint32(bf)+24)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(bg)+16))
	*(*int64)(unsafe.Add(a, uint32(bf)+16)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(bf))) = mo
	eK = 2
	bh = i + (eH+eK)&eI<<(uint(eJ)%32)
	mp = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(J))) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(bh)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(bh)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = ms
	cv = cu + eK
	if T&-2 != cv {
		J = J - -64
		cu = cv
		goto dc
	}
	if T&1 == 0 {
		goto db
	}
	cw = cv
	goto da
bv:
	eW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bk - eW
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eX = (jl + eW) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eX
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(i+eX<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(jm)
	goto bw
dd:
	m.StepsLeft = b - 1
	Fn10874(m, cG, e3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	jp = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	if bn&-268435456 == 268435456 {
		goto de
	}
	cH = bn & -268238848
	if cH != 537001984 {
		goto df
	}
	ar = 2
i:
	if ar != jq-jp {
		goto dg
	}
	e4 = bm
dh:
	e5 = e0 << 5
	jv = *(*int32)(unsafe.Add(a, uint32(eZ+e5)+16))
	e6 = e4
	e7 = e5
	as = jv
	goto by
de:
	cG = bn & 268435455
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+276))
	if uint32(e3) <= uint32(cG) {
		goto dd
	}
	jr = *(*int32)(unsafe.Add(a, uint32(e2)+272))
	js = *(*int32)(unsafe.Add(a, uint32(jr+cG<<2)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)+4))
	ar = jt
	goto i
di:
	ar = 3
	goto i
df:
	if cH == 536936448 {
		ar = 1
		goto i
	}
	if cH != 536870912 {
		goto di
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bn&65535*12)+uint32(_consts[12])))
	ar = ju
	goto i
dg:
	e4 = 126
	goto dh
p:
	bo = 0
	goto q
bB:
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 8482065
	m.StepsLeft = b - 1
	jC = Fn2688(m, l0, cI, 171, U+16)
	a = m.M
	b = m.StepsLeft
	if jC != 0 {
		bo = 536871040
		goto q
	}
	goto p
B:
	m.StepsLeft = b - 1
	jB = Fn2679(m, l0, as, cI, l2, e6&255)
	a = m.M
	b = m.StepsLeft
	if jB == 0 {
		goto p
	}
	bo = as
	goto q
bz:
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(e8)+33)))
	if jz&64 == 0 {
		goto B
	}
	goto bA
bC:
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+(jE+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(e9)
	fb = e9
	goto bD
dj:
	m.StepsLeft = b - 1
	Fn10874(m, cK, fg)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	jL = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	br = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	if br&-268435456 == 268435456 {
		goto dk
	}
	cL = br & -268238848
	if cL != 537001984 {
		goto dl
	}
	at = 2
j:
	if at != jM-jL {
		goto dm
	}
	fh = bq
dn:
	fi = fd << 5
	jR = *(*int32)(unsafe.Add(a, uint32(fc+fi)+16))
	fj = fh
	fk = fi
	cM = jR
	goto bF
dk:
	cK = br & 268435455
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+276))
	if uint32(fg) <= uint32(cK) {
		goto dj
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ff)+272))
	jO = *(*int32)(unsafe.Add(a, uint32(jN+cK<<2)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+4))
	at = jP
	goto j
do:
	at = 3
	goto j
dl:
	if cL == 536936448 {
		at = 1
		goto j
	}
	if cL != 536870912 {
		goto do
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(br&65535*12)+uint32(_consts[12])))
	at = jQ
	goto j
dm:
	fh = 126
	goto dn
bG:
	K = cM
	goto bH
bI:
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jW = *(*int32)(unsafe.Add(a, uint32(fl)+168))
	*(*int32)(unsafe.Add(a, uint32(fl)+168)) = jW + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	cN = 16
	goto C
bJ:
	if base.I32_wrap_i64(int64(uint64(hs)>>32)) == base.I32_wrap_i64(hs)+5 {
		cN = 19
		goto C
	}
	goto bK
bL:
	fm = 18
	goto bM
cV:
	fy = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fx - fy
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fz = (ka + fy) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fz
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(i+fz<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+223)) = uint8(fA)
	av = fA
	goto cW
P:
	cT = l0 + 756
	kl = *(*int32)(unsafe.Add(a, uint32(cT)))
	fO = 1
	*(*int32)(unsafe.Add(a, uint32(cT))) = kl + fO
	km = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (km - fO) & 3
	fP = *(*int32)(unsafe.Add(a, uint32(cT)))
	if fP != 0 {
		goto dp
	}
	fS = c + 224
	m.StepsLeft = b - 1
	ko = Fn3359(m, e, fS, 2)
	a = m.M
	b = m.StepsLeft
	if ko == 0 {
		goto dq
	}
	fT = fS
dr:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	if kp != 4 {
		goto ds
	}
	X = 0
	m.StepsLeft = b - 1
	ks = Fn2907(m, l0, X, l2, 1, X)
	a = m.M
	b = m.StepsLeft
	if ks == X {
		d = X
		goto a
	}
	kt = m.G0
	ay = kt - 16
	m.G0 = ay
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fV != 0 {
		goto dt
	}
	m.StepsLeft = b - 1
	kv = Fn3359(m, l0+936, ay+15, 2)
	a = m.M
	b = m.StepsLeft
	if kv == 0 {
		goto du
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+15)))
	fZ = kw
dv:
	if 5 == fZ {
		goto dw
	}
	f0 = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 189, f0)
	a = m.M
	b = m.StepsLeft
	cU = f0
Q:
	m.G0 = ay + 16
	if cU == 0 {
		d = X
		goto a
	}
	f1 = 1
	f2 = 0
	m.StepsLeft = b - 1
	kx = Fn2907(m, l0, l1, l2, f1, f2)
	a = m.M
	b = m.StepsLeft
	if kx == f2 {
		d = X
		goto a
	}
	f3 = f1
dx:
	f4 = c + 27
	L = e - 936
	ky = *(*int32)(unsafe.Add(a, uint32(L)+756))
	if ky != 0 {
		goto dy
	}
	m.StepsLeft = b - 1
	kB = Fn3359(m, e, f4, 1)
	a = m.M
	b = m.StepsLeft
	if kB != 0 {
		goto dz
	}
	f6 = 0
dA:
	f7 = f6
dB:
	if f7 == 0 {
		d = 0
		goto a
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if kE != 109 {
		v = f3
		goto w
	}
	bB = fp
	gy = fq
	goto t
cZ:
	if V != 1164 {
		N = r
		Y = bt
		Z = V
		goto d
	}
	fN = au
	goto P
N:
	if cP == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	ke = *(*int32)(unsafe.Add(a, uint32(ft)))
	if ke != 1 {
		goto R
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cP)))
	kg = *(*int32)(unsafe.Add(a, uint32(fv)))
	kh = *(*int32)(unsafe.Add(a, uint32(fu)))
	fD = 0
	m.StepsLeft = b - 1
	Fn2623(m, kf, kg, kh, fD)
	a = m.M
	b = m.StepsLeft
	d = fD
	goto a
S:
	fC = 94
	goto N
dC:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 318, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto r
cX:
	if l1|base.B2i32(av&255 != 94) != 0 {
		goto dC
	}
	goto S
cY:
	if l1 == 0 {
		goto S
	}
	bt = u
	V = 1164
	goto O
R:
	fE = fC & 255
	switch fE - 79 {
	case 0:
		goto dD
	case 1, 2:
		goto dE
	default:
		aw = u
	case 15:
		goto dF
	case 25:
		goto dG
	}
k:
	bt = aw
	V = fE + 1043
	goto O
dF:
	if au != 20 {
		aw = u
		goto k
	}
	if r <= 0 {
		goto dH
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1+c+222))))
	if base.B2i32(cQ == 1164)|base.B2i32(uint32((cQ-1122)&65535) < 10) != 0 {
		fF = cQ
		ax = u
		W = 1138
		goto c1
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 319, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
dD:
	if u != 1 {
		goto dI
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 151, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
dE:
	if u != 0 {
		goto dJ
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 151, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
dG:
	if au != 34 {
		aw = u
		goto k
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 168, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
dJ:
	aw = 1
	goto k
dI:
	aw = 0
	goto k
dH:
	N = r
	Y = u
	Z = 1138
	goto d
c0:
	fN = 1
	goto P
c2:
	kj = *(*int32)(unsafe.Add(a, uint32(fH<<2)+uint32(_consts[14])))
	fI = kj
	goto c3
c4:
	N = 0
	Y = ax
	Z = W
	goto d
c8:
	N = cR - 1
	Y = ax
	Z = W
	goto d
c6:
	kk = *(*int32)(unsafe.Add(a, uint32(fJ<<2)+uint32(_consts[14])))
	fK = kk
	goto c7
dq:
	d = 0
	goto a
dp:
	fQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fP - fQ
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fR = (kn + fQ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fR
	fT = i + fR<<5
	goto dr
ds:
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = kq + fU
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (kr - fU) & 3
	f3 = fN
	goto dx
dt:
	fW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fV - fW
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fX = (ku + fW) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fX
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fX<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(ay)+15)) = uint8(fY)
	fZ = fY
	goto dv
du:
	cU = 0
	goto Q
dw:
	cU = 1
	goto Q
dy:
	kz = *(*int32)(unsafe.Add(a, uint32(L)+752))
	f5 = 1
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(L+(kz+f5)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(f4))) = uint8(kA)
	f7 = f5
	goto dB
dz:
	kC = *(*int32)(unsafe.Add(a, uint32(L)+756))
	cV = 1
	*(*int32)(unsafe.Add(a, uint32(L)+756)) = kC + cV
	kD = *(*int32)(unsafe.Add(a, uint32(L)+752))
	*(*int32)(unsafe.Add(a, uint32(L)+752)) = (kD - cV) & 3
	f6 = cV
	goto dA
aJ:
	ge = 1
	*(*int32)(unsafe.Add(a, uint32(az)+756)) = gd - ge
	kL = *(*int32)(unsafe.Add(a, uint32(az)+752))
	gf = (kL + ge) & 3
	*(*int32)(unsafe.Add(a, uint32(az)+752)) = gf
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(az+gf<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(gc))) = uint8(kM)
	goto aK
T:
	gw = 0
	m.StepsLeft = b - 1
	lh = Fn2907(m, l0, l1, l2, 1, gw)
	a = m.M
	b = m.StepsLeft
	if lh == gw {
		d = gu
		goto a
	}
	if gv == 1148 {
		goto dK
	}
	gx = 1
dL:
	d = gx
	goto a
dM:
	gt = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, ab, 166, gt)
	a = m.M
	b = m.StepsLeft
	d = gt
	goto a
c:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c0
	ld = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ld != 1 {
		gu = c0
		gv = gk
		goto T
	}
	le = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn2623(m, le, lf, lg, 0)
	a = m.M
	b = m.StepsLeft
	d = c0
	goto a
dN:
	if v == 27 {
		goto dO
	}
	if (v-21)&-7 == 0 {
		goto c
	}
	if v != 13 {
		goto dM
	}
	if gm|(gj|gl) == 1 {
		goto dP
	}
	cZ = 0
	k9 = m.G0
	C = k9 - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ab
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(cZ)
	m.StepsLeft = b - 1
	la = Fn2739(m, l0, C+4, 166, C+12)
	a = m.M
	b = m.StepsLeft
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if 3 <= uint32(lb) {
		goto dQ
	}
	m.G0 = C + 16
	if la == 0 {
		d = cZ
		goto a
	}
	if l4 == 0 {
		goto c
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if lc == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = 158
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = 1
	goto c
dR:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cY
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if k2 != 1 {
		goto dS
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn2623(m, k3, k4, k5, 0)
	a = m.M
	b = m.StepsLeft
	d = cY
	goto a
U:
	if 4 < uint32(v-15) {
		goto dN
	}
	if v == 16 {
		goto dT
	}
	gn = 0
dU:
	if v == 18 {
		goto dV
	}
	cX = gn
dW:
	if cX == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cX
	gp = 0
	gq = 16
	kZ = m.G0
	B = kZ - gq
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c + gq
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ab
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(gp)
	m.StepsLeft = b - 1
	k0 = Fn2739(m, l0, B+4, 171, B+12)
	a = m.M
	b = m.StepsLeft
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if 3 <= uint32(k1) {
		goto dX
	}
	m.G0 = B + 16
	if k0 != 0 {
		goto c
	}
	d = gp
	goto a
aL:
	if v&-2 == 30 {
		goto dR
	}
	gj = f
	gk = 1148
	gl = f
	gm = f
	goto U
e:
	if v&-2 != 30 {
		gj = bx
		gk = by
		gl = bz
		gm = bA
		goto U
	}
	gi = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 157, gi, 1)
	a = m.M
	b = m.StepsLeft
	d = gi
	goto a
b:
	bx = f
	by = k
	bz = j
	bA = f
	goto e
aN:
	j = 1
	k = 1151
	goto b
aZ:
	j = f
	k = 1163
	goto b
aY:
	j = f
	k = 1162
	goto b
aX:
	j = f
	k = 1161
	goto b
aW:
	j = f
	k = 1160
	goto b
aV:
	j = f
	k = 1159
	goto b
aU:
	j = f
	k = 1158
	goto b
aT:
	j = f
	k = 1157
	goto b
aS:
	j = f
	k = 1156
	goto b
aR:
	j = f
	k = 1155
	goto b
aQ:
	j = f
	k = 1154
	goto b
aP:
	bx = f
	by = 1153
	bz = f
	bA = 1
	goto e
aO:
	bx = 1
	by = 1152
	bz = f
	bA = f
	goto e
aM:
	j = f
	k = 1150
	goto b
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	kP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if kP != 1 {
		goto n
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	kS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gg = 0
	m.StepsLeft = b - 1
	Fn2623(m, kQ, kR, kS, gg)
	a = m.M
	b = m.StepsLeft
	d = gg
	goto a
dT:
	gn = 8432773
	goto dU
dV:
	cX = 8482065
	goto dW
dX:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	gu = cY
	gv = 1148
	goto T
dO:
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gr = *(*int32)(unsafe.Add(a, uint32(k6)+8))
	k7 = int32(*(*uint16)(unsafe.Add(a, uint32(gr)+33)))
	k8 = k7 & 65023
	*(*uint16)(unsafe.Add(a, uint32(gr)+33)) = uint16(k8)
	goto c
dP:
	gs = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, ab, 166, gs)
	a = m.M
	b = m.StepsLeft
	d = gs
	goto a
dQ:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	gx = 33
	goto dL
ax:
	c2 = bB*20 + 16
	gz = bB
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lj = *(*int32)(unsafe.Add(a, uint32(c1)+64))
	gA = lj + c2
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(gA))))
	ll = lk | 32768
	*(*uint16)(unsafe.Add(a, uint32(gA))) = uint16(ll)
	gB = gz + 1
	lm = *(*int32)(unsafe.Add(a, uint32(c1)+68))
	if uint32(gB) < uint32(lm) {
		c2 = c2 + 20
		gz = gB
		goto dY
	}
	goto ay
az:
	c4 = 1
	*(*int32)(unsafe.Add(a, uint32(aA)+756)) = gD - c4
	ln = *(*int32)(unsafe.Add(a, uint32(aA)+752))
	gE = (ln + c4) & 3
	*(*int32)(unsafe.Add(a, uint32(aA)+752)) = gE
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(aA+gE<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(gC))) = uint8(lo)
	gF = c4
	goto aA
aB:
	gJ = 1
	*(*int32)(unsafe.Add(a, uint32(x)+756)) = gI - gJ
	lu = *(*int32)(unsafe.Add(a, uint32(x)+752))
	gK = (lu + gJ) & 3
	*(*int32)(unsafe.Add(a, uint32(x)+752)) = gK
	gM = x + gK<<5 + 624
	goto aC
v:
	gX = c + 224
	aB = e - 936
	gY = *(*int32)(unsafe.Add(a, uint32(aB)+756))
	if gY != 0 {
		goto dZ
	}
	m.StepsLeft = b - 1
	lL = Fn3359(m, e, gX, 0)
	a = m.M
	b = m.StepsLeft
	g0 = lL
d0:
	if g0 == 0 {
		d = c3
		goto a
	}
	lM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	g1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lM + g1
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (g2 - g1) & 3
	l = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(gO)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l)+532))
	s = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(P) < uint32(s) {
		goto d1
	}
	m.StepsLeft = b - 1
	Fn10874(m, P, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	m.StepsLeft = b - 1
	Fn10874(m, bC, c8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	if uint32(c8) <= uint32(bC) {
		goto d2
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(gT+bC<<2)))
	if uint32(lD) <= uint32(gQ) {
		goto d3
	}
	gU = 0
d4:
	gV = gU
	gW = 1
	goto aE
d3:
	lE = *(*int32)(unsafe.Add(a, uint32(gT+gS<<2)))
	gU = base.B2i32(uint32(gQ) < uint32(lE))
	goto d4
aF:
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = c3
	goto a
dZ:
	c9 = 1
	*(*int32)(unsafe.Add(a, uint32(aB)+756)) = gY - c9
	lJ = *(*int32)(unsafe.Add(a, uint32(aB)+752))
	gZ = (lJ + c9) & 3
	*(*int32)(unsafe.Add(a, uint32(aB)+752)) = gZ
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(aB+gZ<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(gX))) = uint8(lK)
	g0 = c9
	goto d0
V:
	g7 = i + g2<<5
	Q = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l)+532))
	t = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(R) < uint32(t) {
		goto d5
	}
	m.StepsLeft = b - 1
	Fn10874(m, R, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	m.StepsLeft = b - 1
	Fn10874(m, bG, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	m.StepsLeft = b - 1
	Fn10874(m, bD, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	m.StepsLeft = b - 1
	Fn10874(m, aE, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	m.StepsLeft = b - 1
	Fn10874(m, aD, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(aC+P<<2)))
	if uint32(lN) <= uint32(O) {
		goto ea
	}
	bE = 0
eb:
	g3 = s - 2
	if uint32(g3) <= uint32(bE) {
		goto ec
	}
	bF = bE
	da = g3
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = 1
	g5 = int32(uint32(da-bF)>>(uint(g4)%32)) + bF
	bG = g5 + g4
	if uint32(s) <= uint32(bG) {
		goto d6
	}
	db = *(*int32)(unsafe.Add(a, uint32(aC+bG<<2)))
	lR = base.B2i32(uint32(O) < uint32(db))
	if uint32(O) < uint32(db) {
		goto ee
	}
	dc = da
ef:
	if uint32(O) < uint32(db) {
		goto eg
	}
	bH = bG
eh:
	if uint32(bH) < uint32(dc) {
		bF = bH
		da = dc
		goto ed
	}
	dd = bH
ei:
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = dd
	de = dd
W:
	g6 = de
	goto V
ea:
	aD = P + 1
	if uint32(s) <= uint32(aD) {
		goto d9
	}
	lO = *(*int32)(unsafe.Add(a, uint32(aC+aD<<2)))
	if uint32(O) < uint32(lO) {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = aD
	aE = P + 2
	if uint32(s) <= uint32(aE) {
		goto d8
	}
	lP = *(*int32)(unsafe.Add(a, uint32(aC+aE<<2)))
	if uint32(O) < uint32(lP) {
		de = aD
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = aE
	bD = P + 3
	if uint32(s) <= uint32(bD) {
		goto d7
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(aC+bD<<2)))
	if uint32(O) < uint32(lQ) {
		de = aE
		goto W
	}
	bE = bD
	goto eb
ej:
	g6 = P
	goto V
ec:
	dd = bE
	goto ei
ee:
	dc = g5
	goto ef
eg:
	bH = bF
	goto eh
X:
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(g7))))
	if g6 != hb {
		goto ek
	}
	hc = lX
el:
	bN = hc
	goto aG
em:
	m.StepsLeft = b - 1
	Fn10874(m, bL, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
en:
	m.StepsLeft = b - 1
	Fn10874(m, bI, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	m.StepsLeft = b - 1
	Fn10874(m, aH, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	m.StepsLeft = b - 1
	Fn10874(m, aG, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	aF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(aF+R<<2)))
	if uint32(lS) <= uint32(Q) {
		goto eq
	}
	bJ = 0
er:
	g8 = t - 2
	if uint32(g8) <= uint32(bJ) {
		goto es
	}
	bK = bJ
	df = g8
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = 1
	ha = int32(uint32(df-bK)>>(uint(g9)%32)) + bK
	bL = ha + g9
	if uint32(t) <= uint32(bL) {
		goto em
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aF+bL<<2)))
	lW = base.B2i32(uint32(Q) < uint32(dg))
	if uint32(Q) < uint32(dg) {
		goto eu
	}
	dh = df
ev:
	if uint32(Q) < uint32(dg) {
		goto ew
	}
	bM = bL
ex:
	if uint32(bM) < uint32(dh) {
		bK = bM
		df = dh
		goto et
	}
	di = bM
ey:
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = di
	dj = di
Y:
	hb = dj
	goto X
eq:
	aG = R + 1
	if uint32(t) <= uint32(aG) {
		goto ep
	}
	lT = *(*int32)(unsafe.Add(a, uint32(aF+aG<<2)))
	if uint32(Q) < uint32(lT) {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = aG
	aH = R + 2
	if uint32(t) <= uint32(aH) {
		goto eo
	}
	lU = *(*int32)(unsafe.Add(a, uint32(aF+aH<<2)))
	if uint32(Q) < uint32(lU) {
		dj = aG
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = aH
	bI = R + 3
	if uint32(t) <= uint32(bI) {
		goto en
	}
	lV = *(*int32)(unsafe.Add(a, uint32(aF+bI<<2)))
	if uint32(Q) < uint32(lV) {
		dj = aH
		goto Y
	}
	bJ = bI
	goto er
ez:
	hb = R
	goto X
es:
	di = bJ
	goto ey
eu:
	dh = ha
	goto ev
ew:
	bM = bK
	goto ex
ek:
	hc = 1
	goto el
aH:
	hf = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(-288230376151711743))>>(uint(base.I64_extend_i32_u(he))%64)))&hf != 0 {
		bO = hf
		goto m
	}
	goto aI
au:
	hi = base.B2i32(uint32(dl) <= 16)
	goto av
aw:
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if hj != 0 {
		goto eA
	}
	hm = c + 56
	m.StepsLeft = b - 1
	l7 = Fn3359(m, e, hm, 1)
	a = m.M
	b = m.StepsLeft
	if l7 == 0 {
		goto l
	}
	hn = hm
eB:
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(hn))))
	if l8 == 101 {
		goto l
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ho = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = l9 + ho
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ma - ho) & 3
	goto l
eA:
	hk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hj - hk
	l6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hl = (l6 + hk) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = hl
	hn = ad + hl<<5
	goto eB
af:
	mc = *(*int32)(unsafe.Add(a, uint32(dm)+104))
	*(*int32)(unsafe.Add(a, uint32(dm)+104)) = mc - 1
	goto ag
}
func Fn3351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var ik, n, f, o, dp, dq, dr, ds, a0, i, k, D, il, im, bv, dt int32
	var bw, du, dv, in, io, bx, ad, by, ip, iq, ir, dw, is, a1, it, iu int32
	var iv, dx, iw, ix, v, iy, dy, iz, iA, a2, iB, dz, iC, iD, bz, iE int32
	var iF, iG, dA, iH, dB, dC, iI, iJ, iK, iL, j, au, iM, iN, iO, iP int32
	var av, iQ, dD, dE, iR, iS, iT, iU, iV, dF, dG, iW, iX, iY, dH, iZ int32
	var i0, bA, i1, i2, i3, dI, i4, q, r, dJ, a3, i5, i6, bB, i7, i8 int32
	var i9, ja, jb, a4, ae, dK, dL, jc, dM, jd, bC, bD, dN, je, dO, jf int32
	var b, w, dP, a5, bE, E, bF, dQ, dR, dS, dT, dU, dV, dW, bG, dX int32
	var bH, dY, dZ, d0, d1, d2, d3, d4, d5, aw, I, bI, d6, S, ax, d7 int32
	var d8, d9, bJ, ea, J, bK, eb, bL, ec, ed, ee, ef, eg, bM, jg, bN int32
	var jh, ji, jj, jk, eh, ei, af, ej, d, x, ek, a6, bO, F, bP, el int32
	var em, en, eo, ep, eq, er, bQ, es, bR, et, eu, ev, ew, ex, ey, ez int32
	var eA, ay, K, bS, eB, T, az, eC, eD, eE, bT, eF, L, bU, eG, bV int32
	var eH, eI, eJ, eK, eL, bW, jl, jm, bX, jn, jo, jp, eM, eN, eO, eP int32
	var eQ, ag, jq, jr, bY, js, jt, eR, ah, eS, ju, bZ, eT, jv, eU, a7 int32
	var eV, jw, eW, b0, jx, c, y, eX, a8, b1, G, b2, eY, eZ, e0, e1 int32
	var e2, e3, e4, b3, e5, b4, e6, e7, e8, e9, fa, fb, fc, fd, aA, N int32
	var b5, fe, U, aB, ff, fg, fh, b6, fi, O, b7, fj, b8, fk, fl, fm int32
	var fn, fo, b9, jy, ca, jz, jA, jB, jC, fp, fq, jD, jE, fr, ai, fs int32
	var ft, cb, fu, jF, fv, cc, fw, jG, fx, aj, fy, fz, cd, fA, jH, fB int32
	var P, ce, jI, fC, cf, jJ, jK, jL, cg, fD, jM, fE, aC, fF, jN, ch int32
	var fG, jO, jP, jQ, fH, jR, ci, jS, cj, jT, ck, cl, fI, cm, fJ, fK int32
	var fL, V, jU, cn, fM, jV, fN, H, fO, jW, co, fP, jX, cp, fQ, jY int32
	var fR, ak, fS, jZ, fT, cq, fU, j0, fV, cr, j1, j2, fW, cs, fX, j3 int32
	var j4, j5, j6, fY, fZ, ct, f0, cu, cv, j7, aD, cw, aE, W, j8, j9 int32
	var ka, kb, cx, f1, kc, kd, ke, kf, cy, kg, kh, ki, kj, kk, kl, km int32
	var kn, ko, f2, f3, kp, f4, kq, f5, kr, ks, cz, cA, cB, f6, f7, cC int32
	var f8, kt, f9, cD, ku, kv, kw, kx, cE, cF, ga, cG, gb, gc, gd, ky int32
	var kz, ge, g, h, kA, kB, cH, kC, gf, gg, kD, kE, kF, kG, gh, gi int32
	var aF, kH, kI, kJ, kK, kL, aG, kM, kN, kO, gj, gk, gl, kP, kQ, kR int32
	var gm, z, kS, u, gn, gp, p, aH, aI, cI, B, kT, X, s, a9, kU int32
	var kV, kW, Q, kX, gq, gr, gs, kY, gt, gu, gv, kZ, k0, k1, gw, ba int32
	var k2, k3, k4, cJ, k5, k6, k7, gx, k8, gy, k9, la, aJ, gz, lb, lc int32
	var gA, ld, aK, bb, bc, gB, cK, le, al, gC, gD, cL, lf, gE, lg, cM int32
	var gF, lh, gG, cN, li, gH, gI, gJ, gK, cO, lj, gL, lk, gM, gN, gO int32
	var Y, ll, gP, lm, gQ, ln, lo, bd, lp, be, lq, gR, lr, ls, lt, Z int32
	var lu, aa, t, bf, lv, lw, lx, R, ly, gS, gT, gU, lz, gV, gW, gX int32
	var lA, lB, lC, gY, bg, lD, lE, lF, cP, lG, lH, lI, gZ, lJ, g0, lK int32
	var lL, aL, g1, lM, lN, g2, g3, am, an, cQ, cR, bh, aM, aN, bi, ao int32
	var aO, cS, lO, g4, lP, lQ, g5, lR, g6, lS, g7, lT, lU, g8, g9, cT int32
	var lV, ha, hb, aP, hc, lW, cU, lX, hd, cV, he, lY, lZ, l3, hf, l4 int32
	var l5, hg, cW, hh, l6, l7, cX, cY, hi, l8, aQ, bj, bk, hj, cZ, l9 int32
	var ap, hk, hl, c0, ma, hm, mb, c1, hn, mc, ho, c2, md, hp, hq, hr int32
	var hs, c3, me, ht, mf, hu, hv, hw, ab, mg, hx, mh, hy, mi, c4, hz int32
	var hA, bl, mj, hB, mk, ml, mm, hC, mn, mo, C, bm, mp, mq, mr, ms int32
	var hD, bn, mt, mu, mv, A, bo, mw, mx, c5, hE, hF, my, mz, c6, aR int32
	var aS, c7, mA, mB, mC, bp, hG, c8, c9, hH, mD, mE, aT, hI, mF, ac int32
	var mG, mH, mI, hJ, mJ, mK, hK, hL, mL, hM, bq, hN, hO, mM, mN, da int32
	var br, hP, hQ, hR, mO, mP, hS, mQ, mR, hT, mS, mT, db, mU, mV, mW int32
	var dc, mX, hU, mY, mZ, dd, aU, aV, de, m0, m1, m2, hV, hW, hX, hY int32
	var hZ, h0, m3, m4, df, m5, m6, dg, m7, h1, m8, m9, aW, aX, dh, na int32
	var nb, nc, h2, h3, h4, h5, h6, h7, nd, ne, di, aq, ar, as, h8, nf int32
	var ng, nh, dj, dk, ni, h9, nj, nk, dl, ia, dm, ib, ic, nl, nm, nn int32
	var at, no, np, dn, nq, nr, ns, do, id, nt, nu, nv, aY, nw, nx, bs int32
	var aZ, ny, ie, nz, nA, nB, bt, nC, nD, nE, nF, nG, nH, nI, ig, ih int32
	var bu, ii, nJ, nK, nL, ij, nM, l int32
	var nN float64
	_ = ir
	ik = m.G0
	n = ik - 16
	m.G0 = n
	f = l0 - 948
	o = l0 + 4
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(dp) < uint32(dq) {
		goto aw
	}
ax:
	aF = 1
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	kI = kH | aF
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(kI)
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aG = o - 952
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+764)))
	kN = kM | 2
	*(*uint8)(unsafe.Add(a, uint32(aG)+764)) = uint8(kN)
	kO = *(*int32)(unsafe.Add(a, uint32(aG)+752))
	gj = (kO + aF) & 3
	*(*int32)(unsafe.Add(a, uint32(aG)+752)) = gj
	gk = aG + gj<<5
	gl = 0
	*(*uint8)(unsafe.Add(a, uint32(gk)+624)) = uint8(gl)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(gl)
	kP = *(*int32)(unsafe.Add(a, uint32(o)+92))
	kQ = *(*int32)(unsafe.Add(a, uint32(o)+100))
	kR = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int64)(unsafe.Add(a, uint32(gk)+628)) = base.I64_extend_i32_u(kJ+int32(uint32(kK-kL)>>(uint(aF)%32))) | base.I64_extend_i32_u(kP+int32(uint32(kQ-kR)>>(uint(aF)%32)))<<32
	l = aF
b:
	m.G0 = n + 16
	m.StepsLeft = e
	return l
ay:
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ms = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	hD = 1
	bn = mr + int32(uint32(j-ms)>>(uint(hD)%32)) - hD
	if uint32(k) <= uint32(j) {
		goto az
	}
	A = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = A
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	switch bo&65503 - 66 {
	case 0:
		goto aA
	default:
	case 13:
		goto aB
	case 22:
		goto aC
	}
	if uint32((bo-48)&65535) <= 9 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	if bo != 95 {
		ij = j
		goto I
	}
	hT = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 237, hT, 1)
	a = m.M
	e = m.StepsLeft
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mT = mS | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mT)
	l = hT
	goto b
y:
	bm = 1
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = e - 1
	mq = Fn3352(m, l0, r+int32(uint32(j-q)>>(uint(bm)%32))-bm, mp-b0<<(uint(bm)%32)-2, bm, 0, l1)
	a = m.M
	e = m.StepsLeft
	l = mq
	goto b
J:
	z = 0
	kS = m.G0
	u = kS - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = l0
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(gn) < uint32(gp) {
		goto aE
	}
aF:
	bl = l0 - 184
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	hB = 1
	mk = mj | hB
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(mk)
	m.StepsLeft = e - 1
	Fn11114(m, l0, 303, 0, hB)
	a = m.M
	e = m.StepsLeft
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	mm = ml | 4
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(mm)
	C = z
g:
	m.G0 = u + 32
	l = C
	goto b
aw:
	dr = l0 - 168
	ds = l0 - 172
	a0 = l0 + 92
	i = dp
	k = dq
aG:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if 128 <= uint32(D) {
		goto aH
	}
	j = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	au = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[15]))))
	if uint32(au) <= 125 {
		goto aI
	}
	switch au - 126 {
	case 0:
		goto c
	case 1:
		goto aJ
	default:
	}
	if uint32((D-49)&65535) <= 8 {
		goto aK
	}
	if au == 129 {
		goto aL
	}
	switch D - 10 {
	case 0:
		goto K
	case 1, 2:
		goto aM
	case 3:
		goto aN
	default:
	}
	if D == 48 {
		goto ay
	}
aM:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	switch D&255 - 33 {
	case 0:
		goto aO
	default:
	case 2:
		goto aP
	case 4:
		goto aQ
	case 5:
		goto aR
	case 9:
		goto aS
	case 10:
		goto aT
	case 12:
		goto aU
	case 13:
		goto aV
	case 14:
		goto aW
	case 27:
		goto aX
	case 28:
		goto aY
	case 29:
		goto aZ
	case 30:
		goto a0
	case 59:
		goto a1
	case 61:
		goto a2
	case 91:
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i
	m.StepsLeft = e - 1
	Fn11137(m, l0, D, 924)
	a = m.M
	e = m.StepsLeft
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	kz = ky | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(kz)
	l = 0
	goto b
c:
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(gh) < uint32(gi) {
		i = gh
		k = gi
		goto aG
	}
	goto ax
aH:
	il = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	im = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bv = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if uint32(dt) <= uint32(bv) {
		goto a4
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	if bw&64512 != 55296 {
		goto L
	}
	du = bv + 2
	if uint32(dt) <= uint32(du) {
		goto L
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(du))))
	if dv&64512 == 56320 {
		goto a5
	}
L:
	in = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(in)
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
M:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bx == 0 {
		goto a6
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(v) <= 127 {
		goto a7
	}
	if v == 160 {
		a2 = 1
		goto z
	}
	if 65535 < uint32(v) {
		a2 = 0
		goto z
	}
	dy = 6
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(dy)%32)))+uint32(_consts[16]))))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(v&63|iz<<(uint(dy)%32))+uint32(_consts[17]))))
	a2 = base.B2i32(iA == 1)
z:
	if a2&1 != 0 {
		goto a8
	}
	if 65536 <= uint32(v) {
		goto a9
	}
	bz = 6
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(bz)%32)))+uint32(_consts[16]))))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(v&63|iE<<(uint(bz)%32))+uint32(_consts[17]))))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(iF*bz)+uint32(_consts[18]))))
	dA = int32(uint32(iG&2) >> 1)
ba:
	if dA != 0 {
		goto bb
	}
	m.StepsLeft = e - 1
	Fn11137(m, l0, v, 924)
	a = m.M
	e = m.StepsLeft
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	iK = iJ | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(iK)
	l = 0
	goto b
a4:
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto M
a5:
	io = 2
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(io)
	*(*int32)(unsafe.Add(a, uint32(n))) = bw<<10 + dv - 56613888
	goto M
a6:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if uint32(ad) <= 127 {
		goto bc
	}
	dw = n + 12
	*(*int32)(unsafe.Add(a, uint32(dw))) = ad
	if ad&64512 != 55296 {
		goto bd
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+100))
	it = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if uint32(it) <= uint32(a1) {
		goto l
	}
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if iu&64512 != 56320 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o)+100)) = a1 + 2
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	dx = iv + ad<<10 - 56613888
be:
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
l:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	ix = iw | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(ix)
	l = 0
	goto b
bc:
	switch ad - 10 {
	case 0:
	default:
		goto l
	case 3:
		goto bf
	}
bg:
	m.StepsLeft = e - 1
	ir = Fn11134(m, o, 952)
	a = m.M
	e = m.StepsLeft
	goto l
bf:
	by = *(*int32)(unsafe.Add(a, uint32(o)+100))
	ip = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if uint32(ip) <= uint32(by) {
		goto N
	}
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	if iq != 10 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(o)+100)) = by + 2
N:
	goto bg
bd:
	if ad&65534 != 8232 {
		goto l
	}
	m.StepsLeft = e - 1
	is = Fn3293(m, o)
	a = m.M
	e = m.StepsLeft
	if is != 0 {
		dx = 10
		goto be
	}
	goto l
bh:
	iL = dz & 253
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(iL)
	goto c
a7:
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[19]))))
	a2 = iy
	goto z
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + bx<<1
	switch v - 10 {
	case 0, 3:
		goto bi
	case 1, 2:
		goto c
	default:
	}
	if 2 <= uint32(v-8232) {
		goto c
	}
bi:
	m.StepsLeft = e - 1
	iB = Fn11134(m, o, 952)
	a = m.M
	e = m.StepsLeft
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	if iB != 0 {
		goto bh
	}
	iC = dz | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(iC)
	l = 0
	goto b
a9:
	m.StepsLeft = e - 1
	iD = Fn5146(m, v)
	a = m.M
	e = m.StepsLeft
	dA = iD
	goto ba
bb:
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	dB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = iH + bx<<(uint(dB)%32)
	dC = 0
	m.StepsLeft = e - 1
	iI = Fn3352(m, l0, int32(uint32(i-il)>>(uint(dB)%32))+im, i, dC, dC, l1)
	a = m.M
	e = m.StepsLeft
	l = iI
	goto b
aI:
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	iN = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	iP = iO | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(iP)
	av = 1
	iQ = *(*int32)(unsafe.Add(a, uint32(f)+752))
	dD = (iQ + av) & 3
	*(*int32)(unsafe.Add(a, uint32(f)+752)) = dD
	dE = f + dD<<5
	*(*uint8)(unsafe.Add(a, uint32(dE)+624)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(au)
	iR = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	iT = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(dE)+628)) = base.I64_extend_i32_u(iM+int32(uint32(j-iN)>>(uint(av)%32))-av) | base.I64_extend_i32_u(iR+int32(uint32(iS-iT)>>(uint(av)%32)))<<32
	l = av
	goto b
aJ:
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	dF = 1
	dG = 0
	m.StepsLeft = e - 1
	iW = Fn3352(m, l0, iU+int32(uint32(j-iV)>>(uint(dF)%32))-dF, i, dG, dG, l1)
	a = m.M
	e = m.StepsLeft
	l = iW
	goto b
aK:
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	dH = 1
	m.StepsLeft = e - 1
	iZ = Fn3348(m, l0, D, iX+int32(uint32(j-iY)>>(uint(dH)%32))-dH, i, l1)
	a = m.M
	e = m.StepsLeft
	l = iZ
	goto b
aL:
	m.StepsLeft = e - 1
	i0 = Fn3353(m, l0, base.I32_extend8_s(D), l1)
	a = m.M
	e = m.StepsLeft
	l = i0
	goto b
bj:
	kG = dI & 253
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(kG)
	goto c
K:
	m.StepsLeft = e - 1
	i3 = Fn11134(m, o, 952)
	a = m.M
	e = m.StepsLeft
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	if i3 != 0 {
		goto bj
	}
	i4 = dI | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(i4)
	l = 0
	goto b
aN:
	bA = *(*int32)(unsafe.Add(a, uint32(o)+100))
	i1 = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if uint32(i1) <= uint32(bA) {
		goto O
	}
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	if i2 != 10 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(o)+100)) = bA + 2
O:
	goto K
a:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	kB = kA | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(kB)
	cH = 1
	kC = *(*int32)(unsafe.Add(a, uint32(f)+752))
	gf = (kC + cH) & 3
	*(*int32)(unsafe.Add(a, uint32(f)+752)) = gf
	gg = f + gf<<5
	*(*uint8)(unsafe.Add(a, uint32(gg)+624)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(g)
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(gg)+628)) = base.I64_extend_i32_u(h) | base.I64_extend_i32_u(kD+int32(uint32(kE-kF)>>(uint(cH)%32)))<<32
	l = cH
	goto b
A:
	ge = 1
	g = 7
	h = r + int32(uint32(j-q)>>(uint(ge)%32)) - ge
	goto a
aU:
	if uint32(j) < uint32(k) {
		goto bk
	}
	gb = 1
	g = 100
	h = r + int32(uint32(j-q)>>(uint(gb)%32)) - gb
	goto a
aQ:
	f7 = 1
	cC = r + int32(uint32(j-q)>>(uint(f7)%32)) - f7
	f8 = 103
	if uint32(k) <= uint32(j) {
		g = f8
		h = cC
		goto a
	}
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if kt != 61 {
		g = f8
		h = cC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 124
	h = cC
	goto a
aW:
	if uint32(j) < uint32(k) {
		goto bl
	}
	cB = 1
	f6 = r + int32(uint32(j-q)>>(uint(cB)%32)) - cB
	if l2 == cB {
		gm = f6
		goto J
	}
	g = 102
	h = f6
	goto a
aS:
	fR = 1
	ak = r + int32(uint32(j-q)>>(uint(fR)%32)) - fR
	fS = 101
	if uint32(k) <= uint32(j) {
		g = fS
		h = ak
		goto a
	}
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	fT = jZ - 42
	if fT != 0 {
		goto bm
	}
	cq = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cq
	fU = 104
	if uint32(k) <= uint32(cq) {
		g = fU
		h = ak
		goto a
	}
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(cq))))
	if j0 != 61 {
		g = fU
		h = ak
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	g = 125
	h = ak
	goto a
aZ:
	fN = 1
	H = r + int32(uint32(j-q)>>(uint(fN)%32)) - fN
	fO = 91
	if uint32(k) <= uint32(j) {
		g = fO
		h = H
		goto a
	}
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	switch jW - 61 {
	case 0:
		goto bn
	case 1:
		goto bo
	default:
		g = fO
		h = H
		goto a
	}
aX:
	jP = *(*int32)(unsafe.Add(a, uint32(f)+28))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+23)))
	if base.B2i32(jQ != 1)|base.B2i32(uint32(k) <= uint32(j)) == 0 {
		goto bp
	}
	fJ = 1
	fK = r + int32(uint32(j-q)>>(uint(fJ)%32)) - fJ
	if uint32(j) < uint32(k) {
		V = fK
		goto B
	}
	g = 89
	h = fK
	goto a
aO:
	fE = 1
	aC = r + int32(uint32(j-q)>>(uint(fE)%32)) - fE
	fF = 107
	if uint32(k) <= uint32(j) {
		g = fF
		h = aC
		goto a
	}
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if jN != 61 {
		g = fF
		h = aC
		goto a
	}
	ch = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ch
	fG = 88
	if uint32(k) <= uint32(ch) {
		g = fG
		h = aC
		goto a
	}
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	if jO != 61 {
		g = fG
		h = aC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	g = 87
	h = aC
	goto a
a0:
	fB = 1
	P = r + int32(uint32(j-q)>>(uint(fB)%32)) - fB
	ce = 4
	if uint32(k) <= uint32(j) {
		g = ce
		h = P
		goto a
	}
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	fC = jI - 46
	if fC != 0 {
		goto bq
	}
	cf = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cf
	if uint32(k) <= uint32(cf) {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if uint32((jL-48)&65535) <= 9 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cf
	g = 10
	h = P
	goto a
aR:
	fx = 1
	aj = r + int32(uint32(j-q)>>(uint(fx)%32)) - fx
	fy = 84
	if uint32(k) <= uint32(j) {
		g = fy
		h = aj
		goto a
	}
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if fz != 61 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 118
	h = aj
	goto a
a2:
	fv = 1
	cc = r + int32(uint32(j-q)>>(uint(fv)%32)) - fv
	fw = 83
	if uint32(k) <= uint32(j) {
		g = fw
		h = cc
		goto a
	}
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if jG != 61 {
		g = fw
		h = cc
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 117
	h = cc
	goto a
a3:
	fr = 1
	ai = r + int32(uint32(j-q)>>(uint(fr)%32)) - fr
	fs = 82
	if uint32(k) <= uint32(j) {
		g = fs
		h = ai
		goto a
	}
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if ft != 61 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 116
	h = ai
	goto a
a1:
	m.StepsLeft = e - 1
	b0 = Fn11133(m, o, n, 952, 188)
	a = m.M
	e = m.StepsLeft
	if b0 == 0 {
		goto bv
	}
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if 65536 <= uint32(c) {
		goto bw
	}
	if uint32(c) <= 127 {
		goto bx
	}
	ca = 6
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(ca)%32)))+uint32(_consts[16]))))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(c&63|jz<<(uint(ca)%32))+uint32(_consts[17]))))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(jA*ca)+uint32(_consts[18]))))
	if jB&2 != 0 {
		goto y
	}
P:
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	fp = jC - b0<<1
by:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = fp - 2
	fq = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 226, fq, 1)
	a = m.M
	e = m.StepsLeft
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	jE = jD | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(jE)
	l = fq
	goto b
aT:
	eU = 1
	a7 = r + int32(uint32(j-q)>>(uint(eU)%32)) - eU
	eV = 99
	if uint32(k) <= uint32(j) {
		g = eV
		h = a7
		goto a
	}
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	eW = jw - 43
	if eW != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 6
	h = a7
	goto a
aY:
	eR = 1
	ah = r + int32(uint32(j-q)>>(uint(eR)%32)) - eR
	eS = 110
	if uint32(k) <= uint32(j) {
		g = eS
		h = ah
		goto a
	}
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	switch ju - 61 {
	case 0:
		goto bA
	case 1:
		goto bB
	default:
		g = eS
		h = ah
		goto a
	}
aP:
	jb = m.G0
	a4 = jb - 16
	m.G0 = a4
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(dK) <= uint32(ae) {
		goto bC
	}
	bC = ae + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bC
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if 127 < uint32(bD) {
		goto Q
	}
	dN = 1
	je = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[20]))))
	if je == dN {
		goto bD
	}
	if bD != 92 {
		goto Q
	}
	m.StepsLeft = e - 1
	dO = Fn11133(m, l0+4, a4+12, 952, 188)
	a = m.M
	e = m.StepsLeft
	if dO == 0 {
		goto bE
	}
	b = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if 65536 <= uint32(b) {
		goto bF
	}
	if uint32(b) <= 127 {
		goto bG
	}
	bN = 6
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>(uint(bN)%32)))+uint32(_consts[16]))))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(b&63|jh<<(uint(bN)%32))+uint32(_consts[17]))))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ji*bN)+uint32(_consts[18]))))
	if jj&2 != 0 {
		goto C
	}
R:
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	eh = jk - dO<<1
bH:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = eh - 2
	ei = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 226, ei, 1)
	a = m.M
	e = m.StepsLeft
	ag = ei
o:
	m.G0 = a4 + 16
	if ag == 0 {
		goto bI
	}
	bY = 1
	js = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = e - 1
	jt = Fn3352(m, l0, r+int32(uint32(j-q)>>(uint(bY)%32))-bY, i, js, bY, l1)
	a = m.M
	e = m.StepsLeft
	l = jt
	goto b
aV:
	dJ = 1
	a3 = r + int32(uint32(j-q)>>(uint(dJ)%32)) - dJ
	if uint32(j) < uint32(k) {
		goto bJ
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	ja = i9 | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(ja)
	g = 8
	h = a3
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	g = 8
	h = a3
	goto a
bJ:
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32((i5-48)&65535) <= 9 {
		goto bK
	}
	bB = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bB
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if base.B2i32(i7 != 46)|base.B2i32(uint32(k) <= uint32(bB)) != 0 {
		goto S
	}
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	if i8 != 46 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	g = 9
	h = a3
	goto a
bK:
	m.StepsLeft = e - 1
	i6 = Fn3348(m, l0, 46, a3, i, l1)
	a = m.M
	e = m.StepsLeft
	l = i6
	goto b
bC:
	dL = l0 - 184
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	dM = 1
	jd = jc | dM
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(jd)
	m.StepsLeft = e - 1
	Fn11114(m, l0, 227, 0, dM)
	a = m.M
	e = m.StepsLeft
	ag = 0
	goto o
C:
	eQ = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = eQ
	ag = eQ
	goto o
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ae
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if af&64512 == 55296 {
		goto bL
	}
	if 127 < uint32(af) {
		goto D
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[20]))))
	if jm != 0 {
		goto T
	}
U:
	eP = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 227, eP, 1)
	a = m.M
	e = m.StepsLeft
	ag = eP
	goto o
bD:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	ag = dN
	goto o
bE:
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	eh = jf
	goto bH
bF:
	if base.B2i32(uint32(b-69891) < 36)|base.B2i32(uint32(b-69840) < 25)|(base.B2i32(b == 69749)|base.B2i32(uint32(b-69763) < 45))|(base.B2i32(uint32(b-69745) < 2)|base.B2i32(uint32(b-69635) < 53)|(base.B2i32(uint32(b-69600) < 23)|base.B2i32(uint32(b-69552) < 21)))|(base.B2i32(uint32(b-69488) < 18)|base.B2i32(uint32(b-69424) < 22)|(base.B2i32(b == 69415)|base.B2i32(uint32(b-69376) < 29))|base.B2i32(uint32(b-69314) < 6)) != 0 {
		goto d
	}
	w = b & -2
	dP = 28
	if base.B2i32(w == 69296)|base.B2i32(uint32(b-69248) < 42)|(base.B2i32(uint32(b-68975) < 23)|base.B2i32(uint32(b-68938) < uint32(dP)))|(base.B2i32(uint32(b-68864) < 36)|base.B2i32(uint32(b&-65-68736) < 51)|(base.B2i32(uint32(b-68608) < 73)|base.B2i32(uint32(b-68480) < 18)))|(base.B2i32(uint32(b-68448) < 19)|base.B2i32(uint32(b-68416) < 22)|(base.B2i32(uint32(b-68352) < 54)|base.B2i32(uint32(b-68297) < uint32(dP)))) != 0 {
		goto d
	}
	a5 = b & -8
	bE = 29
	if base.B2i32(a5 == 68288)|base.B2i32(uint32(b-68224) < uint32(bE))|(base.B2i32(uint32(b-68192) < uint32(bE))|base.B2i32(uint32(b-68121) < uint32(bE)))|base.B2i32(uint32(b-68117) < 3) != 0 {
		goto d
	}
	E = b & -4
	bF = 26
	dQ = 22
	dR = 19
	dS = 23
	dT = 2
	dU = 6
	dV = 52
	dW = 7
	bG = 15
	dX = 11
	bH = 36
	dY = 30
	if base.B2i32(E == 68112)|base.B2i32(b == 68096)|(base.B2i32(w == 68030)|base.B2i32(uint32(b-67968) < 56))|(base.B2i32(uint32(b-67904) < uint32(bF))|base.B2i32(uint32(b-67872) < uint32(bF))|(base.B2i32(w == 67828)|base.B2i32(uint32(b-67840) < uint32(dQ))))|(base.B2i32(uint32(b-67808) < uint32(dR))|base.B2i32(uint32(b-67712) < 31)|(base.B2i32(uint32(b-67680) < uint32(dS))|base.B2i32(uint32(b-67647) < uint32(dS)))|(base.B2i32(b == 67644)|base.B2i32(uint32(b-67639) < uint32(dT))|(base.B2i32(b == 67592)|base.B2i32(uint32(b-67594) < 44))))|(base.B2i32(uint32(b-67584) < uint32(dU))|base.B2i32(uint32(b-67506) < 9)|(base.B2i32(uint32(b-67463) < 42)|base.B2i32(uint32(b-67456) < uint32(dU)))|(base.B2i32(a5 == 67424)|base.B2i32(uint32(b-67392) < uint32(dQ))|(base.B2i32(uint32(b-67072) < 311)|base.B2i32(uint32(b-67008) < uint32(dV))))|(base.B2i32(uint32(b-67003) < uint32(dT))|base.B2i32(uint32(b-66995) < uint32(dW))|(base.B2i32(uint32(b-66979) < uint32(bG))|base.B2i32(uint32(b-66967) < uint32(dX)))|(base.B2i32(w == 66964)|base.B2i32(uint32(b-66956) < uint32(dW))|(base.B2i32(uint32(b-66940) < uint32(bG))|base.B2i32(uint32(b-66928) < uint32(dX))))))|(base.B2i32(uint32(b-66864) < uint32(dV))|base.B2i32(uint32(b-66816) < 40)|(base.B2i32(uint32(b-66776) < uint32(bH))|base.B2i32(uint32(b-66736) < uint32(bH)))|(base.B2i32(uint32(b-66560) < 158)|base.B2i32(uint32(b-66513) < 5)|(base.B2i32(a5 == 66504)|base.B2i32(uint32(b-66464) < uint32(bH))))|(base.B2i32(uint32(b-66432) < uint32(dY))|base.B2i32(uint32(b-66384) < 38)|(base.B2i32(b&-32 == 66304)|base.B2i32(uint32(b-66349) < uint32(dY)))|(base.B2i32(uint32(b-66208) < 49)|base.B2i32(uint32(b-66176) < 29)|(base.B2i32(uint32(b-65856) < 53)|base.B2i32(uint32(b-65664) < 123))))|(base.B2i32(uint32(b-65616) < 14)|base.B2i32(uint32(b-65599) < uint32(bG))|(base.B2i32(w == 65596)|base.B2i32(uint32(b-65576) < uint32(dR)))|(base.B2i32(uint32(b-65536) < 12)|base.B2i32(uint32(b-65549) < uint32(bF))))) != 0 {
		goto d
	}
	switch b - 69956 {
	case 0, 3:
		goto h
	default:
	}
	if base.B2i32(uint32(b-70081) < 4)|base.B2i32(uint32(b-70019) < 48)|(base.B2i32(b == 70006)|base.B2i32(uint32(b-69968) < 35)) != 0 {
		goto d
	}
	switch b - 70106 {
	case 0, 2:
		goto h
	default:
	}
	dZ = 7
	d0 = 2
	if base.B2i32(w == 70450)|base.B2i32(uint32(b-70453) < 5)|(base.B2i32(uint32(b-70442) < uint32(dZ))|base.B2i32(uint32(b-70419) < 22))|(base.B2i32(uint32(b-70415) < uint32(d0))|base.B2i32(uint32(b-70405) < 8)|(base.B2i32(uint32(b-70320) < 47)|base.B2i32(uint32(b-70303) < 10)))|(base.B2i32(uint32(b-70287) < 15)|base.B2i32(uint32(b-70282) < 4)|(base.B2i32(b == 70280)|base.B2i32(uint32(b-70272) < uint32(dZ)))|(base.B2i32(uint32(b-70207) < uint32(d0))|base.B2i32(uint32(b-70144) < 18)|base.B2i32(uint32(b-70163) < 25))) != 0 {
		goto d
	}
	d1 = b - 70461
	if base.B2i32(d1 == 0)|base.B2i32(d1 == 19) != 0 {
		goto h
	}
	if base.B2i32(uint32(b-70493) < 5)|base.B2i32(uint32(b-70528) < 10) != 0 {
		goto d
	}
	switch b - 70539 {
	case 0, 3:
		goto h
	default:
	}
	if uint32(b-70544) < 38 {
		goto d
	}
	d2 = b - 70583
	d3 = 0
	d4 = 8
	d5 = 48
	if base.B2i32(base.B2i32(28 < uint32(d2))|base.B2i32(int32(1)<<(uint(d2)%32)&335544321 == d3) == d3)|base.B2i32(uint32(b-71960) < 24)|(base.B2i32(uint32(b-71957) < 2)|base.B2i32(uint32(b-71948) < uint32(d4)))|(base.B2i32(b == 71945)|base.B2i32(uint32(b-71935) < uint32(d4))|(base.B2i32(uint32(b-71840) < 64)|base.B2i32(uint32(b-71680) < 44)))|(base.B2i32(uint32(b-71488) < 7)|base.B2i32(uint32(b-71424) < 27)|(base.B2i32(b == 71352)|base.B2i32(uint32(b-71296) < 43))|(base.B2i32(b == 71236)|base.B2i32(uint32(b-71168) < uint32(d5))|(base.B2i32(E == 71128)|base.B2i32(uint32(b-71040) < 47))))|(base.B2i32(b == 70855)|base.B2i32(w == 70852)|(base.B2i32(uint32(b-70784) < uint32(d5))|base.B2i32(uint32(b-70751) < 3))|(base.B2i32(uint32(b-70656) < 53)|base.B2i32(uint32(b-70727) < 4))) != 0 {
		goto d
	}
	switch b - 71999 {
	case 0, 2:
		goto h
	default:
	}
	if base.B2i32(a5 == 72096)|base.B2i32(uint32(b-72106) < 39) != 0 {
		goto d
	}
	switch b - 72161 {
	case 0, 2:
		goto h
	case 1:
		goto V
	default:
	}
	if b != 72192 {
		goto V
	}
d:
	bM = 1
W:
	if bM != 0 {
		goto C
	}
	goto R
h:
	bM = 1
	goto W
V:
	aw = 2
	I = 7
	bI = 5
	d6 = 3
	S = 31
	ax = 30
	d7 = 28
	d8 = 44
	d9 = 45
	bJ = 6
	ea = 8
	J = 25
	bK = 4
	eb = 9
	bL = 13
	ec = 32
	ed = 19
	if base.B2i32(b == 72250)|base.B2i32(uint32(b-72203) < 40)|(base.B2i32(b == 72272)|base.B2i32(uint32(b-126497) < uint32(aw)))|(base.B2i32(E == 126464)|base.B2i32(uint32(b-126469) < 27)|(base.B2i32(b == 125259)|base.B2i32(uint32(b-125184) < 68)))|(base.B2i32(uint32(b-124928) < 197)|base.B2i32(uint32(b-124912) < 15)|(base.B2i32(E == 124904)|base.B2i32(uint32(b-124909) < uint32(aw)))|(base.B2i32(w == 124670)|base.B2i32(uint32(b-124896) < uint32(I))|(base.B2i32(uint32(b-124656) < uint32(bI))|base.B2i32(uint32(b-124647) < uint32(I)))))|(base.B2i32(w == 124644)|base.B2i32(uint32(b-124640) < uint32(d6))|(base.B2i32(b == 124400)|base.B2i32(uint32(b-124608) < uint32(S)))|(base.B2i32(uint32(b-124368) < uint32(ax))|base.B2i32(uint32(b-124112) < uint32(d7))|(base.B2i32(uint32(b-123584) < uint32(d8))|base.B2i32(uint32(b-123536) < uint32(ax))))|(base.B2i32(b == 123214)|base.B2i32(uint32(b-123191) < uint32(I))|(base.B2i32(uint32(b-123136) < uint32(d9))|base.B2i32(uint32(b-122928) < 62))|(base.B2i32(uint32(b-122661) < uint32(bJ))|base.B2i32(uint32(b-122624) < uint32(S))|(base.B2i32(uint32(b-120772) < uint32(ea))|base.B2i32(uint32(b-120746) < uint32(J))))))|(base.B2i32(uint32(b-120714) < uint32(S))|base.B2i32(uint32(b-120688) < uint32(J))|(base.B2i32(uint32(b-120656) < uint32(S))|base.B2i32(uint32(b-120630) < uint32(J)))|(base.B2i32(uint32(b-120598) < uint32(S))|base.B2i32(uint32(b-120572) < uint32(J))|(base.B2i32(uint32(b-120540) < uint32(S))|base.B2i32(uint32(b-120514) < uint32(J))))|(base.B2i32(uint32(b-120488) < uint32(J))|base.B2i32(uint32(b-120146) < 340)|(base.B2i32(b == 120134)|base.B2i32(uint32(b-120138) < uint32(I)))|(base.B2i32(uint32(b-120128) < uint32(bI))|base.B2i32(uint32(b-120123) < uint32(bK))|(base.B2i32(uint32(b-120094) < uint32(d7))|base.B2i32(uint32(b-120086) < uint32(I)))))|(base.B2i32(uint32(b-120077) < uint32(ea))|base.B2i32(uint32(b-120071) < uint32(bK))|(base.B2i32(uint32(b-120005) < 65)|base.B2i32(uint32(b-119997) < uint32(I)))|(base.B2i32(b == 119995)|base.B2i32(uint32(b-119982) < 12)|(base.B2i32(uint32(b-119977) < uint32(bK))|base.B2i32(uint32(b-119973) < uint32(aw))))|(base.B2i32(b == 119970)|base.B2i32(w == 119966)|(base.B2i32(uint32(b-119894) < 71)|base.B2i32(uint32(b-119808) < 85))|(base.B2i32(uint32(b-113808) < 10)|base.B2i32(uint32(b-113792) < uint32(eb))|(base.B2i32(uint32(b-113776) < uint32(bL))|base.B2i32(uint32(b-113664) < 107))))))|(base.B2i32(E == 110948)|base.B2i32(uint32(b-110960) < 396)|(base.B2i32(b == 110933)|base.B2i32(uint32(b-110928) < uint32(d6)))|(base.B2i32(b == 110898)|base.B2i32(uint32(b-110592) < 291)|(base.B2i32(uint32(b-110589) < uint32(aw))|base.B2i32(uint32(b-110581) < uint32(I))))|(base.B2i32(E == 110576)|base.B2i32(uint32(b-101760) < 115)|(base.B2i32(uint32(b-101631) < uint32(ec))|base.B2i32(uint32(b-94208) < 7382))|(base.B2i32(b == 94179)|base.B2i32(uint32(b-94194) < uint32(bI))|(base.B2i32(w == 94176)|base.B2i32(uint32(b-94099) < uint32(bL)))))|(base.B2i32(b == 94032)|base.B2i32(uint32(b-93952) < 75)|(base.B2i32(uint32(b-93883) < uint32(J))|base.B2i32(uint32(b-93856) < uint32(J)))|(base.B2i32(b&-64 == 93760)|base.B2i32(uint32(b-93504) < uint32(d9))|(base.B2i32(uint32(b-93053) < uint32(ed))|base.B2i32(uint32(b-93027) < 21)))|(base.B2i32(E == 92992)|base.B2i32(uint32(b-92928) < 48)|(base.B2i32(uint32(b-92880) < uint32(ax))|base.B2i32(uint32(b-92784) < 79))|(base.B2i32(uint32(b-92736) < uint32(S))|base.B2i32(uint32(b-92160) < 569)|(base.B2i32(uint32(b-90368) < uint32(ax))|base.B2i32(uint32(b-82944) < 583)))))|(base.B2i32(uint32(b-78944) < 3995)|base.B2i32(uint32(b-78913) < uint32(bJ))|(base.B2i32(uint32(b-77824) < 1072)|base.B2i32(uint32(b-77712) < 97))|(base.B2i32(uint32(b-74880) < 196)|base.B2i32(uint32(b-74752) < 111)|(base.B2i32(b == 73648)|base.B2i32(uint32(b-73728) < 922)))|(base.B2i32(uint32(b-73490) < 34)|base.B2i32(uint32(b-73476) < uint32(bL))|(base.B2i32(b == 73474)|base.B2i32(uint32(b-73440) < uint32(ed)))|(base.B2i32(b == 73112)|base.B2i32(uint32(b-73136) < uint32(d8))|(base.B2i32(uint32(b-73066) < uint32(ec))|base.B2i32(uint32(b-73063) < uint32(aw)))))|(base.B2i32(b == 73030)|base.B2i32(uint32(b-73056) < uint32(bJ))|(base.B2i32(w == 72968)|base.B2i32(uint32(b-72971) < 38))|(base.B2i32(uint32(b-72960) < uint32(I))|base.B2i32(uint32(b-72818) < uint32(ax))|(base.B2i32(b == 72768)|base.B2i32(uint32(b-72714) < 37)))|(base.B2i32(uint32(b-72704) < uint32(eb))|base.B2i32(uint32(b-72640) < 33)|(base.B2i32(b == 72349)|base.B2i32(uint32(b-72368) < 73))|base.B2i32(uint32(b-72284) < 46))))) != 0 {
		goto d
	}
	switch b - 126500 {
	case 0, 3:
		goto h
	default:
	}
	if base.B2i32(E == 126516)|base.B2i32(uint32(b-126505) < 10) != 0 {
		goto d
	}
	ee = b - 126521
	if base.B2i32(uint32(ee) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(ee))%64)))&1) != 0 {
		goto h
	}
	ef = 17
	eg = 4
	if base.B2i32(uint32(b-196608) < 4939)|base.B2i32(uint32(b-194560) < 542)|(base.B2i32(uint32(b-191472) < 622)|base.B2i32(uint32(b-183984) < 7473))|(base.B2i32(uint32(b-178208) < 5774)|base.B2i32(uint32(b-173824) < 4382)|(base.B2i32(uint32(b-131072) < 42720)|base.B2i32(uint32(b-126635) < uint32(ef))))|(base.B2i32(uint32(b-126629) < 5)|base.B2i32(uint32(b-126625) < 3)|(base.B2i32(uint32(b-126603) < uint32(ef))|base.B2i32(uint32(b-126592) < 10))|(base.B2i32(b == 126590)|base.B2i32(uint32(b-126585) < uint32(eg))|(base.B2i32(E == 126580)|base.B2i32(uint32(b-126572) < 7))))|(base.B2i32(b == 126564)|base.B2i32(uint32(b-126567) < uint32(eg))) != 0 {
		goto d
	}
	if uint32(b-126561) < 2 {
		goto h
	}
	bM = base.B2i32(uint32(b-201552) < 8490)
	goto W
bG:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))))
	if jg == 0 {
		goto R
	}
	goto C
X:
	eO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = eM + eN<<(uint(eO)%32)
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	ag = eO
	goto o
T:
	eM = ae
	eN = 1
	goto X
D:
	bX = 6
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(bX)%32)))+uint32(_consts[16]))))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(af&63|jn<<(uint(bX)%32))+uint32(_consts[17]))))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(jo*bX)+uint32(_consts[18]))))
	if jp&2 == 0 {
		goto U
	}
	goto T
bL:
	if uint32(dK) <= uint32(bC) {
		goto D
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	if ej&64512 != 56320 {
		goto D
	}
	d = af<<10 + ej - 56613888
	if base.B2i32(uint32(d-69891) < 36)|base.B2i32(uint32(d-69840) < 25)|(base.B2i32(d == 69749)|base.B2i32(uint32(d-69763) < 45))|(base.B2i32(uint32(d-69745) < 2)|base.B2i32(uint32(d-69635) < 53)|(base.B2i32(uint32(d-69600) < 23)|base.B2i32(uint32(d-69552) < 21)))|(base.B2i32(uint32(d-69488) < 18)|base.B2i32(uint32(d-69424) < 22)|(base.B2i32(d == 69415)|base.B2i32(uint32(d-69376) < 29))|base.B2i32(uint32(d-69314) < 6)) != 0 {
		goto e
	}
	x = d & -2
	ek = 28
	if base.B2i32(x == 69296)|base.B2i32(uint32(d-69248) < 42)|(base.B2i32(uint32(d-68975) < 23)|base.B2i32(uint32(d-68938) < uint32(ek)))|(base.B2i32(uint32(d-68864) < 36)|base.B2i32(uint32(d&-65-68736) < 51)|(base.B2i32(uint32(d-68608) < 73)|base.B2i32(uint32(d-68480) < 18)))|(base.B2i32(uint32(d-68448) < 19)|base.B2i32(uint32(d-68416) < 22)|(base.B2i32(uint32(d-68352) < 54)|base.B2i32(uint32(d-68297) < uint32(ek)))) != 0 {
		goto e
	}
	a6 = d & -8
	bO = 29
	if base.B2i32(a6 == 68288)|base.B2i32(uint32(d-68224) < uint32(bO))|(base.B2i32(uint32(d-68192) < uint32(bO))|base.B2i32(uint32(d-68121) < uint32(bO)))|base.B2i32(uint32(d-68117) < 3) != 0 {
		goto e
	}
	F = d & -4
	bP = 26
	el = 22
	em = 19
	en = 23
	eo = 2
	ep = 6
	eq = 52
	er = 7
	bQ = 15
	es = 11
	bR = 36
	et = 30
	if base.B2i32(F == 68112)|base.B2i32(d == 68096)|(base.B2i32(x == 68030)|base.B2i32(uint32(d-67968) < 56))|(base.B2i32(uint32(d-67904) < uint32(bP))|base.B2i32(uint32(d-67872) < uint32(bP))|(base.B2i32(x == 67828)|base.B2i32(uint32(d-67840) < uint32(el))))|(base.B2i32(uint32(d-67808) < uint32(em))|base.B2i32(uint32(d-67712) < 31)|(base.B2i32(uint32(d-67680) < uint32(en))|base.B2i32(uint32(d-67647) < uint32(en)))|(base.B2i32(d == 67644)|base.B2i32(uint32(d-67639) < uint32(eo))|(base.B2i32(d == 67592)|base.B2i32(uint32(d-67594) < 44))))|(base.B2i32(uint32(d-67584) < uint32(ep))|base.B2i32(uint32(d-67506) < 9)|(base.B2i32(uint32(d-67463) < 42)|base.B2i32(uint32(d-67456) < uint32(ep)))|(base.B2i32(a6 == 67424)|base.B2i32(uint32(d-67392) < uint32(el))|(base.B2i32(uint32(d-67072) < 311)|base.B2i32(uint32(d-67008) < uint32(eq))))|(base.B2i32(uint32(d-67003) < uint32(eo))|base.B2i32(uint32(d-66995) < uint32(er))|(base.B2i32(uint32(d-66979) < uint32(bQ))|base.B2i32(uint32(d-66967) < uint32(es)))|(base.B2i32(x == 66964)|base.B2i32(uint32(d-66956) < uint32(er))|(base.B2i32(uint32(d-66940) < uint32(bQ))|base.B2i32(uint32(d-66928) < uint32(es))))))|(base.B2i32(uint32(d-66864) < uint32(eq))|base.B2i32(uint32(d-66816) < 40)|(base.B2i32(uint32(d-66776) < uint32(bR))|base.B2i32(uint32(d-66736) < uint32(bR)))|(base.B2i32(uint32(d-66560) < 158)|base.B2i32(uint32(d-66513) < 5)|(base.B2i32(a6 == 66504)|base.B2i32(uint32(d-66464) < uint32(bR))))|(base.B2i32(uint32(d-66432) < uint32(et))|base.B2i32(uint32(d-66384) < 38)|(base.B2i32(d&-32 == 66304)|base.B2i32(uint32(d-66349) < uint32(et)))|(base.B2i32(uint32(d-66208) < 49)|base.B2i32(uint32(d-66176) < 29)|(base.B2i32(uint32(d-65856) < 53)|base.B2i32(uint32(d-65664) < 123))))|(base.B2i32(uint32(d-65616) < 14)|base.B2i32(uint32(d-65599) < uint32(bQ))|(base.B2i32(x == 65596)|base.B2i32(uint32(d-65576) < uint32(em)))|(base.B2i32(uint32(d-65536) < 12)|base.B2i32(uint32(d-65549) < uint32(bP))))) != 0 {
		goto e
	}
	switch d - 69956 {
	case 0, 3:
		goto i
	default:
	}
	if base.B2i32(uint32(d-70081) < 4)|base.B2i32(uint32(d-70019) < 48)|(base.B2i32(d == 70006)|base.B2i32(uint32(d-69968) < 35)) != 0 {
		goto e
	}
	switch d - 70106 {
	case 0, 2:
		goto i
	default:
	}
	eu = 7
	ev = 2
	if base.B2i32(x == 70450)|base.B2i32(uint32(d-70453) < 5)|(base.B2i32(uint32(d-70442) < uint32(eu))|base.B2i32(uint32(d-70419) < 22))|(base.B2i32(uint32(d-70415) < uint32(ev))|base.B2i32(uint32(d-70405) < 8)|(base.B2i32(uint32(d-70320) < 47)|base.B2i32(uint32(d-70303) < 10)))|(base.B2i32(uint32(d-70287) < 15)|base.B2i32(uint32(d-70282) < 4)|(base.B2i32(d == 70280)|base.B2i32(uint32(d-70272) < uint32(eu)))|(base.B2i32(uint32(d-70207) < uint32(ev))|base.B2i32(uint32(d-70144) < 18)|base.B2i32(uint32(d-70163) < 25))) != 0 {
		goto e
	}
	ew = d - 70461
	if base.B2i32(ew == 0)|base.B2i32(ew == 19) != 0 {
		goto i
	}
	if base.B2i32(uint32(d-70493) < 5)|base.B2i32(uint32(d-70528) < 10) != 0 {
		goto e
	}
	switch d - 70539 {
	case 0, 3:
		goto i
	default:
	}
	if uint32(d-70544) < 38 {
		goto e
	}
	ex = d - 70583
	ey = 0
	ez = 8
	eA = 48
	if base.B2i32(base.B2i32(28 < uint32(ex))|base.B2i32(int32(1)<<(uint(ex)%32)&335544321 == ey) == ey)|base.B2i32(uint32(d-71960) < 24)|(base.B2i32(uint32(d-71957) < 2)|base.B2i32(uint32(d-71948) < uint32(ez)))|(base.B2i32(d == 71945)|base.B2i32(uint32(d-71935) < uint32(ez))|(base.B2i32(uint32(d-71840) < 64)|base.B2i32(uint32(d-71680) < 44)))|(base.B2i32(uint32(d-71488) < 7)|base.B2i32(uint32(d-71424) < 27)|(base.B2i32(d == 71352)|base.B2i32(uint32(d-71296) < 43))|(base.B2i32(d == 71236)|base.B2i32(uint32(d-71168) < uint32(eA))|(base.B2i32(F == 71128)|base.B2i32(uint32(d-71040) < 47))))|(base.B2i32(d == 70855)|base.B2i32(x == 70852)|(base.B2i32(uint32(d-70784) < uint32(eA))|base.B2i32(uint32(d-70751) < 3))|(base.B2i32(uint32(d-70656) < 53)|base.B2i32(uint32(d-70727) < 4))) != 0 {
		goto e
	}
	switch d - 71999 {
	case 0, 2:
		goto i
	default:
	}
	if base.B2i32(a6 == 72096)|base.B2i32(uint32(d-72106) < 39) != 0 {
		goto e
	}
	switch d - 72161 {
	case 0, 2:
		goto i
	case 1:
		goto Y
	default:
	}
	if d != 72192 {
		goto Y
	}
e:
	bW = 1
Z:
	if bW == 0 {
		goto U
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	eM = jl
	eN = 2
	goto X
i:
	bW = 1
	goto Z
Y:
	ay = 2
	K = 7
	bS = 5
	eB = 3
	T = 31
	az = 30
	eC = 28
	eD = 44
	eE = 45
	bT = 6
	eF = 8
	L = 25
	bU = 4
	eG = 9
	bV = 13
	eH = 32
	eI = 19
	if base.B2i32(d == 72250)|base.B2i32(uint32(d-72203) < 40)|(base.B2i32(d == 72272)|base.B2i32(uint32(d-126497) < uint32(ay)))|(base.B2i32(F == 126464)|base.B2i32(uint32(d-126469) < 27)|(base.B2i32(d == 125259)|base.B2i32(uint32(d-125184) < 68)))|(base.B2i32(uint32(d-124928) < 197)|base.B2i32(uint32(d-124912) < 15)|(base.B2i32(F == 124904)|base.B2i32(uint32(d-124909) < uint32(ay)))|(base.B2i32(x == 124670)|base.B2i32(uint32(d-124896) < uint32(K))|(base.B2i32(uint32(d-124656) < uint32(bS))|base.B2i32(uint32(d-124647) < uint32(K)))))|(base.B2i32(x == 124644)|base.B2i32(uint32(d-124640) < uint32(eB))|(base.B2i32(d == 124400)|base.B2i32(uint32(d-124608) < uint32(T)))|(base.B2i32(uint32(d-124368) < uint32(az))|base.B2i32(uint32(d-124112) < uint32(eC))|(base.B2i32(uint32(d-123584) < uint32(eD))|base.B2i32(uint32(d-123536) < uint32(az))))|(base.B2i32(d == 123214)|base.B2i32(uint32(d-123191) < uint32(K))|(base.B2i32(uint32(d-123136) < uint32(eE))|base.B2i32(uint32(d-122928) < 62))|(base.B2i32(uint32(d-122661) < uint32(bT))|base.B2i32(uint32(d-122624) < uint32(T))|(base.B2i32(uint32(d-120772) < uint32(eF))|base.B2i32(uint32(d-120746) < uint32(L))))))|(base.B2i32(uint32(d-120714) < uint32(T))|base.B2i32(uint32(d-120688) < uint32(L))|(base.B2i32(uint32(d-120656) < uint32(T))|base.B2i32(uint32(d-120630) < uint32(L)))|(base.B2i32(uint32(d-120598) < uint32(T))|base.B2i32(uint32(d-120572) < uint32(L))|(base.B2i32(uint32(d-120540) < uint32(T))|base.B2i32(uint32(d-120514) < uint32(L))))|(base.B2i32(uint32(d-120488) < uint32(L))|base.B2i32(uint32(d-120146) < 340)|(base.B2i32(d == 120134)|base.B2i32(uint32(d-120138) < uint32(K)))|(base.B2i32(uint32(d-120128) < uint32(bS))|base.B2i32(uint32(d-120123) < uint32(bU))|(base.B2i32(uint32(d-120094) < uint32(eC))|base.B2i32(uint32(d-120086) < uint32(K)))))|(base.B2i32(uint32(d-120077) < uint32(eF))|base.B2i32(uint32(d-120071) < uint32(bU))|(base.B2i32(uint32(d-120005) < 65)|base.B2i32(uint32(d-119997) < uint32(K)))|(base.B2i32(d == 119995)|base.B2i32(uint32(d-119982) < 12)|(base.B2i32(uint32(d-119977) < uint32(bU))|base.B2i32(uint32(d-119973) < uint32(ay))))|(base.B2i32(d == 119970)|base.B2i32(x == 119966)|(base.B2i32(uint32(d-119894) < 71)|base.B2i32(uint32(d-119808) < 85))|(base.B2i32(uint32(d-113808) < 10)|base.B2i32(uint32(d-113792) < uint32(eG))|(base.B2i32(uint32(d-113776) < uint32(bV))|base.B2i32(uint32(d-113664) < 107))))))|(base.B2i32(F == 110948)|base.B2i32(uint32(d-110960) < 396)|(base.B2i32(d == 110933)|base.B2i32(uint32(d-110928) < uint32(eB)))|(base.B2i32(d == 110898)|base.B2i32(uint32(d-110592) < 291)|(base.B2i32(uint32(d-110589) < uint32(ay))|base.B2i32(uint32(d-110581) < uint32(K))))|(base.B2i32(F == 110576)|base.B2i32(uint32(d-101760) < 115)|(base.B2i32(uint32(d-101631) < uint32(eH))|base.B2i32(uint32(d-94208) < 7382))|(base.B2i32(d == 94179)|base.B2i32(uint32(d-94194) < uint32(bS))|(base.B2i32(x == 94176)|base.B2i32(uint32(d-94099) < uint32(bV)))))|(base.B2i32(d == 94032)|base.B2i32(uint32(d-93952) < 75)|(base.B2i32(uint32(d-93883) < uint32(L))|base.B2i32(uint32(d-93856) < uint32(L)))|(base.B2i32(d&-64 == 93760)|base.B2i32(uint32(d-93504) < uint32(eE))|(base.B2i32(uint32(d-93053) < uint32(eI))|base.B2i32(uint32(d-93027) < 21)))|(base.B2i32(F == 92992)|base.B2i32(uint32(d-92928) < 48)|(base.B2i32(uint32(d-92880) < uint32(az))|base.B2i32(uint32(d-92784) < 79))|(base.B2i32(uint32(d-92736) < uint32(T))|base.B2i32(uint32(d-92160) < 569)|(base.B2i32(uint32(d-90368) < uint32(az))|base.B2i32(uint32(d-82944) < 583)))))|(base.B2i32(uint32(d-78944) < 3995)|base.B2i32(uint32(d-78913) < uint32(bT))|(base.B2i32(uint32(d-77824) < 1072)|base.B2i32(uint32(d-77712) < 97))|(base.B2i32(uint32(d-74880) < 196)|base.B2i32(uint32(d-74752) < 111)|(base.B2i32(d == 73648)|base.B2i32(uint32(d-73728) < 922)))|(base.B2i32(uint32(d-73490) < 34)|base.B2i32(uint32(d-73476) < uint32(bV))|(base.B2i32(d == 73474)|base.B2i32(uint32(d-73440) < uint32(eI)))|(base.B2i32(d == 73112)|base.B2i32(uint32(d-73136) < uint32(eD))|(base.B2i32(uint32(d-73066) < uint32(eH))|base.B2i32(uint32(d-73063) < uint32(ay)))))|(base.B2i32(d == 73030)|base.B2i32(uint32(d-73056) < uint32(bT))|(base.B2i32(x == 72968)|base.B2i32(uint32(d-72971) < 38))|(base.B2i32(uint32(d-72960) < uint32(K))|base.B2i32(uint32(d-72818) < uint32(az))|(base.B2i32(d == 72768)|base.B2i32(uint32(d-72714) < 37)))|(base.B2i32(uint32(d-72704) < uint32(eG))|base.B2i32(uint32(d-72640) < 33)|(base.B2i32(d == 72349)|base.B2i32(uint32(d-72368) < 73))|base.B2i32(uint32(d-72284) < 46))))) != 0 {
		goto e
	}
	switch d - 126500 {
	case 0, 3:
		goto i
	default:
	}
	if base.B2i32(F == 126516)|base.B2i32(uint32(d-126505) < 10) != 0 {
		goto e
	}
	eJ = d - 126521
	if base.B2i32(uint32(eJ) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(eJ))%64)))&1) != 0 {
		goto i
	}
	eK = 17
	eL = 4
	if base.B2i32(uint32(d-196608) < 4939)|base.B2i32(uint32(d-194560) < 542)|(base.B2i32(uint32(d-191472) < 622)|base.B2i32(uint32(d-183984) < 7473))|(base.B2i32(uint32(d-178208) < 5774)|base.B2i32(uint32(d-173824) < 4382)|(base.B2i32(uint32(d-131072) < 42720)|base.B2i32(uint32(d-126635) < uint32(eK))))|(base.B2i32(uint32(d-126629) < 5)|base.B2i32(uint32(d-126625) < 3)|(base.B2i32(uint32(d-126603) < uint32(eK))|base.B2i32(uint32(d-126592) < 10))|(base.B2i32(d == 126590)|base.B2i32(uint32(d-126585) < uint32(eL))|(base.B2i32(F == 126580)|base.B2i32(uint32(d-126572) < 7))))|(base.B2i32(d == 126564)|base.B2i32(uint32(d-126567) < uint32(eL))) != 0 {
		goto e
	}
	if uint32(d-126561) < 2 {
		goto i
	}
	bW = base.B2i32(uint32(d-201552) < 8490)
	goto Z
bI:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	jr = jq | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(jr)
	l = 0
	goto b
bB:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 109
	h = ah
	goto a
bA:
	bZ = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bZ
	eT = 86
	if uint32(k) <= uint32(bZ) {
		g = eT
		h = ah
		goto a
	}
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(bZ))))
	if jv != 61 {
		g = eT
		h = ah
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	g = 85
	h = ah
	goto a
bM:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 111
	h = a7
	goto a
bz:
	if eW == 18 {
		goto bM
	}
	g = eV
	h = a7
	goto a
bv:
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	fp = jx
	goto by
bw:
	if base.B2i32(uint32(c-69891) < 36)|base.B2i32(uint32(c-69840) < 25)|(base.B2i32(c == 69749)|base.B2i32(uint32(c-69763) < 45))|(base.B2i32(uint32(c-69745) < 2)|base.B2i32(uint32(c-69635) < 53)|(base.B2i32(uint32(c-69600) < 23)|base.B2i32(uint32(c-69552) < 21)))|(base.B2i32(uint32(c-69488) < 18)|base.B2i32(uint32(c-69424) < 22)|(base.B2i32(c == 69415)|base.B2i32(uint32(c-69376) < 29))|base.B2i32(uint32(c-69314) < 6)) != 0 {
		goto f
	}
	y = c & -2
	eX = 28
	if base.B2i32(y == 69296)|base.B2i32(uint32(c-69248) < 42)|(base.B2i32(uint32(c-68975) < 23)|base.B2i32(uint32(c-68938) < uint32(eX)))|(base.B2i32(uint32(c-68864) < 36)|base.B2i32(uint32(c&-65-68736) < 51)|(base.B2i32(uint32(c-68608) < 73)|base.B2i32(uint32(c-68480) < 18)))|(base.B2i32(uint32(c-68448) < 19)|base.B2i32(uint32(c-68416) < 22)|(base.B2i32(uint32(c-68352) < 54)|base.B2i32(uint32(c-68297) < uint32(eX)))) != 0 {
		goto f
	}
	a8 = c & -8
	b1 = 29
	if base.B2i32(a8 == 68288)|base.B2i32(uint32(c-68224) < uint32(b1))|(base.B2i32(uint32(c-68192) < uint32(b1))|base.B2i32(uint32(c-68121) < uint32(b1)))|base.B2i32(uint32(c-68117) < 3) != 0 {
		goto f
	}
	G = c & -4
	b2 = 26
	eY = 22
	eZ = 19
	e0 = 23
	e1 = 2
	e2 = 6
	e3 = 52
	e4 = 7
	b3 = 15
	e5 = 11
	b4 = 36
	e6 = 30
	if base.B2i32(G == 68112)|base.B2i32(c == 68096)|(base.B2i32(y == 68030)|base.B2i32(uint32(c-67968) < 56))|(base.B2i32(uint32(c-67904) < uint32(b2))|base.B2i32(uint32(c-67872) < uint32(b2))|(base.B2i32(y == 67828)|base.B2i32(uint32(c-67840) < uint32(eY))))|(base.B2i32(uint32(c-67808) < uint32(eZ))|base.B2i32(uint32(c-67712) < 31)|(base.B2i32(uint32(c-67680) < uint32(e0))|base.B2i32(uint32(c-67647) < uint32(e0)))|(base.B2i32(c == 67644)|base.B2i32(uint32(c-67639) < uint32(e1))|(base.B2i32(c == 67592)|base.B2i32(uint32(c-67594) < 44))))|(base.B2i32(uint32(c-67584) < uint32(e2))|base.B2i32(uint32(c-67506) < 9)|(base.B2i32(uint32(c-67463) < 42)|base.B2i32(uint32(c-67456) < uint32(e2)))|(base.B2i32(a8 == 67424)|base.B2i32(uint32(c-67392) < uint32(eY))|(base.B2i32(uint32(c-67072) < 311)|base.B2i32(uint32(c-67008) < uint32(e3))))|(base.B2i32(uint32(c-67003) < uint32(e1))|base.B2i32(uint32(c-66995) < uint32(e4))|(base.B2i32(uint32(c-66979) < uint32(b3))|base.B2i32(uint32(c-66967) < uint32(e5)))|(base.B2i32(y == 66964)|base.B2i32(uint32(c-66956) < uint32(e4))|(base.B2i32(uint32(c-66940) < uint32(b3))|base.B2i32(uint32(c-66928) < uint32(e5))))))|(base.B2i32(uint32(c-66864) < uint32(e3))|base.B2i32(uint32(c-66816) < 40)|(base.B2i32(uint32(c-66776) < uint32(b4))|base.B2i32(uint32(c-66736) < uint32(b4)))|(base.B2i32(uint32(c-66560) < 158)|base.B2i32(uint32(c-66513) < 5)|(base.B2i32(a8 == 66504)|base.B2i32(uint32(c-66464) < uint32(b4))))|(base.B2i32(uint32(c-66432) < uint32(e6))|base.B2i32(uint32(c-66384) < 38)|(base.B2i32(c&-32 == 66304)|base.B2i32(uint32(c-66349) < uint32(e6)))|(base.B2i32(uint32(c-66208) < 49)|base.B2i32(uint32(c-66176) < 29)|(base.B2i32(uint32(c-65856) < 53)|base.B2i32(uint32(c-65664) < 123))))|(base.B2i32(uint32(c-65616) < 14)|base.B2i32(uint32(c-65599) < uint32(b3))|(base.B2i32(y == 65596)|base.B2i32(uint32(c-65576) < uint32(eZ)))|(base.B2i32(uint32(c-65536) < 12)|base.B2i32(uint32(c-65549) < uint32(b2))))) != 0 {
		goto f
	}
	switch c - 69956 {
	case 0, 3:
		goto j
	default:
	}
	if base.B2i32(uint32(c-70081) < 4)|base.B2i32(uint32(c-70019) < 48)|(base.B2i32(c == 70006)|base.B2i32(uint32(c-69968) < 35)) != 0 {
		goto f
	}
	switch c - 70106 {
	case 0, 2:
		goto j
	default:
	}
	e7 = 7
	e8 = 2
	if base.B2i32(y == 70450)|base.B2i32(uint32(c-70453) < 5)|(base.B2i32(uint32(c-70442) < uint32(e7))|base.B2i32(uint32(c-70419) < 22))|(base.B2i32(uint32(c-70415) < uint32(e8))|base.B2i32(uint32(c-70405) < 8)|(base.B2i32(uint32(c-70320) < 47)|base.B2i32(uint32(c-70303) < 10)))|(base.B2i32(uint32(c-70287) < 15)|base.B2i32(uint32(c-70282) < 4)|(base.B2i32(c == 70280)|base.B2i32(uint32(c-70272) < uint32(e7)))|(base.B2i32(uint32(c-70207) < uint32(e8))|base.B2i32(uint32(c-70144) < 18)|base.B2i32(uint32(c-70163) < 25))) != 0 {
		goto f
	}
	e9 = c - 70461
	if base.B2i32(e9 == 0)|base.B2i32(e9 == 19) != 0 {
		goto j
	}
	if base.B2i32(uint32(c-70493) < 5)|base.B2i32(uint32(c-70528) < 10) != 0 {
		goto f
	}
	switch c - 70539 {
	case 0, 3:
		goto j
	default:
	}
	if uint32(c-70544) < 38 {
		goto f
	}
	fa = c - 70583
	fb = 0
	fc = 8
	fd = 48
	if base.B2i32(base.B2i32(28 < uint32(fa))|base.B2i32(int32(1)<<(uint(fa)%32)&335544321 == fb) == fb)|base.B2i32(uint32(c-71960) < 24)|(base.B2i32(uint32(c-71957) < 2)|base.B2i32(uint32(c-71948) < uint32(fc)))|(base.B2i32(c == 71945)|base.B2i32(uint32(c-71935) < uint32(fc))|(base.B2i32(uint32(c-71840) < 64)|base.B2i32(uint32(c-71680) < 44)))|(base.B2i32(uint32(c-71488) < 7)|base.B2i32(uint32(c-71424) < 27)|(base.B2i32(c == 71352)|base.B2i32(uint32(c-71296) < 43))|(base.B2i32(c == 71236)|base.B2i32(uint32(c-71168) < uint32(fd))|(base.B2i32(G == 71128)|base.B2i32(uint32(c-71040) < 47))))|(base.B2i32(c == 70855)|base.B2i32(y == 70852)|(base.B2i32(uint32(c-70784) < uint32(fd))|base.B2i32(uint32(c-70751) < 3))|(base.B2i32(uint32(c-70656) < 53)|base.B2i32(uint32(c-70727) < 4))) != 0 {
		goto f
	}
	switch c - 71999 {
	case 0, 2:
		goto j
	default:
	}
	if base.B2i32(a8 == 72096)|base.B2i32(uint32(c-72106) < 39) != 0 {
		goto f
	}
	switch c - 72161 {
	case 0, 2:
		goto j
	case 1:
		goto aa
	default:
	}
	if c != 72192 {
		goto aa
	}
f:
	b9 = 1
ab:
	if b9 != 0 {
		goto y
	}
	goto P
j:
	b9 = 1
	goto ab
aa:
	aA = 2
	N = 7
	b5 = 5
	fe = 3
	U = 31
	aB = 30
	ff = 28
	fg = 44
	fh = 45
	b6 = 6
	fi = 8
	O = 25
	b7 = 4
	fj = 9
	b8 = 13
	fk = 32
	fl = 19
	if base.B2i32(c == 72250)|base.B2i32(uint32(c-72203) < 40)|(base.B2i32(c == 72272)|base.B2i32(uint32(c-126497) < uint32(aA)))|(base.B2i32(G == 126464)|base.B2i32(uint32(c-126469) < 27)|(base.B2i32(c == 125259)|base.B2i32(uint32(c-125184) < 68)))|(base.B2i32(uint32(c-124928) < 197)|base.B2i32(uint32(c-124912) < 15)|(base.B2i32(G == 124904)|base.B2i32(uint32(c-124909) < uint32(aA)))|(base.B2i32(y == 124670)|base.B2i32(uint32(c-124896) < uint32(N))|(base.B2i32(uint32(c-124656) < uint32(b5))|base.B2i32(uint32(c-124647) < uint32(N)))))|(base.B2i32(y == 124644)|base.B2i32(uint32(c-124640) < uint32(fe))|(base.B2i32(c == 124400)|base.B2i32(uint32(c-124608) < uint32(U)))|(base.B2i32(uint32(c-124368) < uint32(aB))|base.B2i32(uint32(c-124112) < uint32(ff))|(base.B2i32(uint32(c-123584) < uint32(fg))|base.B2i32(uint32(c-123536) < uint32(aB))))|(base.B2i32(c == 123214)|base.B2i32(uint32(c-123191) < uint32(N))|(base.B2i32(uint32(c-123136) < uint32(fh))|base.B2i32(uint32(c-122928) < 62))|(base.B2i32(uint32(c-122661) < uint32(b6))|base.B2i32(uint32(c-122624) < uint32(U))|(base.B2i32(uint32(c-120772) < uint32(fi))|base.B2i32(uint32(c-120746) < uint32(O))))))|(base.B2i32(uint32(c-120714) < uint32(U))|base.B2i32(uint32(c-120688) < uint32(O))|(base.B2i32(uint32(c-120656) < uint32(U))|base.B2i32(uint32(c-120630) < uint32(O)))|(base.B2i32(uint32(c-120598) < uint32(U))|base.B2i32(uint32(c-120572) < uint32(O))|(base.B2i32(uint32(c-120540) < uint32(U))|base.B2i32(uint32(c-120514) < uint32(O))))|(base.B2i32(uint32(c-120488) < uint32(O))|base.B2i32(uint32(c-120146) < 340)|(base.B2i32(c == 120134)|base.B2i32(uint32(c-120138) < uint32(N)))|(base.B2i32(uint32(c-120128) < uint32(b5))|base.B2i32(uint32(c-120123) < uint32(b7))|(base.B2i32(uint32(c-120094) < uint32(ff))|base.B2i32(uint32(c-120086) < uint32(N)))))|(base.B2i32(uint32(c-120077) < uint32(fi))|base.B2i32(uint32(c-120071) < uint32(b7))|(base.B2i32(uint32(c-120005) < 65)|base.B2i32(uint32(c-119997) < uint32(N)))|(base.B2i32(c == 119995)|base.B2i32(uint32(c-119982) < 12)|(base.B2i32(uint32(c-119977) < uint32(b7))|base.B2i32(uint32(c-119973) < uint32(aA))))|(base.B2i32(c == 119970)|base.B2i32(y == 119966)|(base.B2i32(uint32(c-119894) < 71)|base.B2i32(uint32(c-119808) < 85))|(base.B2i32(uint32(c-113808) < 10)|base.B2i32(uint32(c-113792) < uint32(fj))|(base.B2i32(uint32(c-113776) < uint32(b8))|base.B2i32(uint32(c-113664) < 107))))))|(base.B2i32(G == 110948)|base.B2i32(uint32(c-110960) < 396)|(base.B2i32(c == 110933)|base.B2i32(uint32(c-110928) < uint32(fe)))|(base.B2i32(c == 110898)|base.B2i32(uint32(c-110592) < 291)|(base.B2i32(uint32(c-110589) < uint32(aA))|base.B2i32(uint32(c-110581) < uint32(N))))|(base.B2i32(G == 110576)|base.B2i32(uint32(c-101760) < 115)|(base.B2i32(uint32(c-101631) < uint32(fk))|base.B2i32(uint32(c-94208) < 7382))|(base.B2i32(c == 94179)|base.B2i32(uint32(c-94194) < uint32(b5))|(base.B2i32(y == 94176)|base.B2i32(uint32(c-94099) < uint32(b8)))))|(base.B2i32(c == 94032)|base.B2i32(uint32(c-93952) < 75)|(base.B2i32(uint32(c-93883) < uint32(O))|base.B2i32(uint32(c-93856) < uint32(O)))|(base.B2i32(c&-64 == 93760)|base.B2i32(uint32(c-93504) < uint32(fh))|(base.B2i32(uint32(c-93053) < uint32(fl))|base.B2i32(uint32(c-93027) < 21)))|(base.B2i32(G == 92992)|base.B2i32(uint32(c-92928) < 48)|(base.B2i32(uint32(c-92880) < uint32(aB))|base.B2i32(uint32(c-92784) < 79))|(base.B2i32(uint32(c-92736) < uint32(U))|base.B2i32(uint32(c-92160) < 569)|(base.B2i32(uint32(c-90368) < uint32(aB))|base.B2i32(uint32(c-82944) < 583)))))|(base.B2i32(uint32(c-78944) < 3995)|base.B2i32(uint32(c-78913) < uint32(b6))|(base.B2i32(uint32(c-77824) < 1072)|base.B2i32(uint32(c-77712) < 97))|(base.B2i32(uint32(c-74880) < 196)|base.B2i32(uint32(c-74752) < 111)|(base.B2i32(c == 73648)|base.B2i32(uint32(c-73728) < 922)))|(base.B2i32(uint32(c-73490) < 34)|base.B2i32(uint32(c-73476) < uint32(b8))|(base.B2i32(c == 73474)|base.B2i32(uint32(c-73440) < uint32(fl)))|(base.B2i32(c == 73112)|base.B2i32(uint32(c-73136) < uint32(fg))|(base.B2i32(uint32(c-73066) < uint32(fk))|base.B2i32(uint32(c-73063) < uint32(aA)))))|(base.B2i32(c == 73030)|base.B2i32(uint32(c-73056) < uint32(b6))|(base.B2i32(y == 72968)|base.B2i32(uint32(c-72971) < 38))|(base.B2i32(uint32(c-72960) < uint32(N))|base.B2i32(uint32(c-72818) < uint32(aB))|(base.B2i32(c == 72768)|base.B2i32(uint32(c-72714) < 37)))|(base.B2i32(uint32(c-72704) < uint32(fj))|base.B2i32(uint32(c-72640) < 33)|(base.B2i32(c == 72349)|base.B2i32(uint32(c-72368) < 73))|base.B2i32(uint32(c-72284) < 46))))) != 0 {
		goto f
	}
	switch c - 126500 {
	case 0, 3:
		goto j
	default:
	}
	if base.B2i32(G == 126516)|base.B2i32(uint32(c-126505) < 10) != 0 {
		goto f
	}
	fm = c - 126521
	if base.B2i32(uint32(fm) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(fm))%64)))&1) != 0 {
		goto j
	}
	fn = 17
	fo = 4
	if base.B2i32(uint32(c-196608) < 4939)|base.B2i32(uint32(c-194560) < 542)|(base.B2i32(uint32(c-191472) < 622)|base.B2i32(uint32(c-183984) < 7473))|(base.B2i32(uint32(c-178208) < 5774)|base.B2i32(uint32(c-173824) < 4382)|(base.B2i32(uint32(c-131072) < 42720)|base.B2i32(uint32(c-126635) < uint32(fn))))|(base.B2i32(uint32(c-126629) < 5)|base.B2i32(uint32(c-126625) < 3)|(base.B2i32(uint32(c-126603) < uint32(fn))|base.B2i32(uint32(c-126592) < 10))|(base.B2i32(c == 126590)|base.B2i32(uint32(c-126585) < uint32(fo))|(base.B2i32(G == 126580)|base.B2i32(uint32(c-126572) < 7))))|(base.B2i32(c == 126564)|base.B2i32(uint32(c-126567) < uint32(fo))) != 0 {
		goto f
	}
	if uint32(c-126561) < 2 {
		goto j
	}
	b9 = base.B2i32(uint32(c-201552) < 8490)
	goto ab
bx:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	if jy == 0 {
		goto P
	}
	goto y
bu:
	if ft != 124 {
		g = fs
		h = ai
		goto a
	}
	cb = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cb
	fu = 80
	if uint32(k) <= uint32(cb) {
		g = fu
		h = ai
		goto a
	}
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	if jF != 61 {
		g = fu
		h = ai
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	g = 114
	h = ai
	goto a
bt:
	if fz != 38 {
		g = fy
		h = aj
		goto a
	}
	cd = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cd
	fA = 81
	if uint32(k) <= uint32(cd) {
		g = fA
		h = aj
		goto a
	}
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	if jH != 61 {
		g = fA
		h = aj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	g = 115
	h = aj
	goto a
bN:
	cg = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cg
	fD = 79
	if uint32(k) <= uint32(cg) {
		g = fD
		h = P
		goto a
	}
	jM = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	if jM != 61 {
		g = fD
		h = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	g = 113
	h = P
	goto a
bq:
	if fC == 17 {
		goto bN
	}
	g = ce
	h = P
	goto a
br:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	jK = jJ | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(jK)
	g = 10
	h = P
	goto a
bs:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	g = ce
	h = P
	goto a
B:
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	switch jU - 60 {
	case 0:
		goto bO
	case 1:
		goto bP
	default:
		g = 89
		h = V
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	fL = 1
	V = r + int32(uint32(j-q)>>(uint(fL)%32)) - fL
	goto B
bp:
	fH = 1
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if jR != 33 {
		V = r + int32(uint32(j-q)>>(uint(fH)%32)) - fH
		goto B
	}
	ci = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ci
	if uint32(k) <= uint32(ci) {
		goto r
	}
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	if jS != 45 {
		goto r
	}
	cj = i + 6
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cj
	if uint32(k) <= uint32(cj) {
		goto r
	}
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(cj))))
	if jT != 45 {
		goto r
	}
	ck = i + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ck
	if uint32(k) <= uint32(ck) {
		goto c
	}
	cl = ck
bQ:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(cl))))
	switch fI - 10 {
	case 0, 3:
		goto c
	case 1, 2:
		goto bR
	default:
	}
	if uint32(fI-8232) < 2 {
		goto c
	}
bR:
	cm = cl + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cm
	if uint32(cm) < uint32(k) {
		cl = cm
		goto bQ
	}
	goto c
bP:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 90
	h = V
	goto a
bO:
	cn = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cn
	fM = 96
	if uint32(k) <= uint32(cn) {
		g = fM
		h = V
		goto a
	}
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(cn))))
	if jV != 61 {
		g = fM
		h = V
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	g = 119
	h = V
	goto a
bn:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 92
	h = H
	goto a
bo:
	co = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = co
	fP = 97
	if uint32(k) <= uint32(co) {
		g = fP
		h = H
		goto a
	}
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(co))))
	switch jX - 61 {
	case 0:
	case 1:
		goto bS
	default:
		g = fP
		h = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	g = 120
	h = H
	goto a
bS:
	cp = i + 6
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cp
	fQ = 98
	if uint32(k) <= uint32(cp) {
		g = fQ
		h = H
		goto a
	}
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	if jY != 61 {
		g = fQ
		h = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 8
	g = 121
	h = H
	goto a
bT:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 122
	h = ak
	goto a
bm:
	if fT == 19 {
		goto bT
	}
	g = fS
	h = ak
	goto a
bU:
	if fV != 61 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 123
	h = cA
	goto a
bl:
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	switch fV - 42 {
	case 0:
		goto bW
	default:
	case 5:
		goto bX
	}
	cz = 1
	cA = r + int32(uint32(j-q)>>(uint(cz)%32)) - cz
	if l2 != cz {
		goto bU
	}
	gm = cA
	goto J
bW:
	cv = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cv
	if uint32(cv) < uint32(k) {
		goto bY
	}
bZ:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	f4 = 1
	kq = kp | f4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(kq)
	f5 = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 302, f5, f4)
	a = m.M
	e = m.StepsLeft
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	ks = kr | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(ks)
	l = f5
	goto b
bX:
	cr = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cr
	if uint32(k) <= uint32(cr) {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	cs = base.B2i32(fW == 64)
	fX = 0
	if base.B2i32(cs == fX)&base.B2i32(fW != 35) == fX {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cr
ac:
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(fZ) <= uint32(fY) {
		goto c
	}
	ct = fY
b2:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	switch f0 - 10 {
	case 0, 3:
		goto c
	case 1, 2:
		goto b3
	default:
	}
	if uint32(f0-8232) < 2 {
		goto c
	}
b3:
	cu = ct + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cu
	if uint32(cu) < uint32(fZ) {
		ct = cu
		goto b2
	}
	goto c
b0:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	j2 = j1 | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(j2)
	goto ac
b1:
	m.StepsLeft = e - 1
	j3 = Fn3354(m, l0, 0, cs, 25397496, 11, 8556395, ds)
	a = m.M
	e = m.StepsLeft
	if j3 != 0 {
		goto b4
	}
b5:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	j6 = j5 | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(j6)
	l = 0
	goto b
b4:
	m.StepsLeft = e - 1
	j4 = Fn3354(m, l0, 0, cs, 25397520, 18, 8556378, dr)
	a = m.M
	e = m.StepsLeft
	if j4 != 0 {
		goto ac
	}
	goto b5
bY:
	j7 = *(*int32)(unsafe.Add(a, uint32(f)+760))
	aD = cv
	cw = k
b6:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aE = aD + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aE
	W = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if W == 42 {
		goto b7
	}
	cx = base.B2i32(W == 64)
	f1 = 0
	if base.B2i32(cx == f1)&base.B2i32(W != 35) == f1 {
		goto b8
	}
	if uint32(W) <= 127 {
		goto b9
	}
	if W&64512 != 55296 {
		goto ca
	}
	if uint32(cw) <= uint32(aE) {
		goto k
	}
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if ko&64512 != 56320 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aD + 4
k:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(f2) < uint32(f3) {
		aD = f2
		cw = f3
		goto b6
	}
	goto bZ
b7:
	if uint32(cw) <= uint32(aE) {
		goto k
	}
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if j8 != 47 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aD + 4
	j9 = *(*int32)(unsafe.Add(a, uint32(f)+760))
	if j7 == j9 {
		goto c
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	kb = ka & 253
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(kb)
	goto c
b8:
	m.StepsLeft = e - 1
	kc = Fn3354(m, l0, 1, cx, 25397496, 11, 8556395, ds)
	a = m.M
	e = m.StepsLeft
	if kc != 0 {
		goto cb
	}
cc:
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	kf = ke | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(kf)
	l = 0
	goto b
cb:
	m.StepsLeft = e - 1
	kd = Fn3354(m, l0, 1, cx, 25397520, 18, 8556378, dr)
	a = m.M
	e = m.StepsLeft
	if kd != 0 {
		goto k
	}
	goto cc
b9:
	switch W - 10 {
	case 0:
	default:
		goto k
	case 3:
		goto cd
	}
ce:
	m.StepsLeft = e - 1
	ki = Fn11134(m, o, 952)
	a = m.M
	e = m.StepsLeft
	if ki != 0 {
		goto k
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	kk = kj | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(kk)
	l = 0
	goto b
cd:
	cy = *(*int32)(unsafe.Add(a, uint32(o)+100))
	kg = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if uint32(kg) <= uint32(cy) {
		goto ad
	}
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(cy))))
	if kh != 10 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(o)+100)) = cy + 2
ad:
	goto ce
ca:
	if W&65534 != 8232 {
		goto k
	}
	m.StepsLeft = e - 1
	kl = Fn11134(m, o, 952)
	a = m.M
	e = m.StepsLeft
	if kl != 0 {
		goto k
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	kn = km | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(kn)
	l = 0
	goto b
bV:
	g = 102
	h = cA
	goto a
cf:
	gc = 1
	gd = r + int32(uint32(j-q)>>(uint(gc)%32)) - gc
	if f9 != 61 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 112
	h = gd
	goto a
bk:
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if f9 != 45 {
		goto cf
	}
	cD = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cD
	ku = *(*int32)(unsafe.Add(a, uint32(f)+28))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+23)))
	if kv != 1 {
		goto A
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	if kw&2|base.B2i32(uint32(k) <= uint32(cD)) != 0 {
		goto A
	}
	kx = int32(*(*uint16)(unsafe.Add(a, uint32(cD))))
	if kx != 62 {
		goto A
	}
	cE = i + 6
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cE
	if uint32(k) <= uint32(cE) {
		goto c
	}
	cF = cE
ch:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(cF))))
	switch ga - 10 {
	case 0, 3:
		goto c
	case 1, 2:
		goto ci
	default:
	}
	if uint32(ga-8232) < 2 {
		goto c
	}
ci:
	cG = cF + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cG
	if uint32(cG) < uint32(k) {
		cF = cG
		goto ch
	}
	goto c
cg:
	g = 100
	h = gd
	goto a
cj:
	hC = l0 - 184
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(hC))))
	mo = mn | 4
	*(*uint8)(unsafe.Add(a, uint32(hC))) = uint8(mo)
	C = z
	goto g
aE:
	p = l0 + 8
	aH = z
	aI = gn
	cI = gp
ck:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aI + 2
	B = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if 128 <= uint32(B) {
		goto cl
	}
	switch B - 91 {
	case 0:
		cX = 1
		cY = B
		goto E
	case 1:
		goto cm
	case 2:
		goto cn
	default:
	}
	if (base.B2i32(B != 47)|aH)&1 != 0 {
		hg = aI
		cW = B
		goto ae
	}
	g2 = 0
	g3 = aI + 2
	if uint32(g3) < uint32(cI) {
		goto co
	}
	g9 = g2
cp:
	cT = l0 - 948
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+764)))
	ha = lV | 1
	*(*uint8)(unsafe.Add(a, uint32(cT)+764)) = uint8(ha)
	hb = ha
	aP = cT
	hc = g9
cq:
	lW = hb | 2
	*(*uint8)(unsafe.Add(a, uint32(aP)+764)) = uint8(lW)
	cU = 1
	lX = *(*int32)(unsafe.Add(a, uint32(aP)+752))
	hd = (lX + cU) & 3
	*(*int32)(unsafe.Add(a, uint32(aP)+752)) = hd
	cV = aP + hd<<5
	he = 24
	*(*uint8)(unsafe.Add(a, uint32(cV)+624)) = uint8(he)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(he)
	lY = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	lZ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	l3 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*uint8)(unsafe.Add(a, uint32(cV)+640)) = uint8(hc)
	*(*int64)(unsafe.Add(a, uint32(cV)+628)) = base.I64_extend_i32_u(gm) | base.I64_extend_i32_u(lY+int32(uint32(lZ-l3)>>(uint(cU)%32)))<<32
	C = cU
	goto g
F:
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(hz) < uint32(hA) {
		aH = c4
		aI = hz
		cI = hA
		goto ck
	}
	goto aF
cl:
	kT = m.G0
	X = kT - 16
	m.G0 = X
	s = *(*int32)(unsafe.Add(a, uint32(u+28)))
	if B&64512 != 55296 {
		Q = B
		goto G
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+104))
	kU = *(*int32)(unsafe.Add(a, uint32(s)+100))
	if uint32(kU) <= uint32(a9) {
		Q = B
		goto G
	}
	kV = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if kV&64512 != 56320 {
		Q = B
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s)+104)) = a9 + 2
	kW = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	Q = kW + B<<10 - 56613888
G:
	if Q&-2 == 8232 {
		goto cr
	}
	gr = s + 8
	gs = Q - 1114112
	if uint32(gs) <= 4293918719 {
		goto cs
	}
	kY = int32(uint32(Q)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(X)+14)) = uint16(kY)
	gt = Q&1023 | -9216
	gu = X + 12
ct:
	*(*uint16)(unsafe.Add(a, uint32(gu))) = uint16(gt)
	gv = *(*int32)(unsafe.Add(a, uint32(s)+16))
	kZ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if gv == kZ {
		goto cu
	}
	gw = gv
cv:
	ba = 1
	k2 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	k3 = int32(*(*uint16)(unsafe.Add(a, uint32(X)+14)))
	*(*uint16)(unsafe.Add(a, uint32(k2+gw<<(uint(ba)%32)))) = uint16(k3)
	k4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cJ = k4 + ba
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = cJ
	if uint32(gs) < 4293918720 {
		aJ = ba
		goto s
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if k5 == cJ {
		goto cw
	}
	gx = cJ
cx:
	k8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gy = 1
	k9 = int32(*(*uint16)(unsafe.Add(a, uint32(X)+12)))
	*(*uint16)(unsafe.Add(a, uint32(k8+gx<<(uint(gy)%32)))) = uint16(k9)
	la = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = la + gy
	aJ = ba
s:
	m.G0 = X + 16
	if aJ != 0 {
		c4 = aH
		goto F
	}
	gz = l0 - 184
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(gz))))
	lc = lb | 4
	*(*uint8)(unsafe.Add(a, uint32(gz))) = uint8(lc)
	C = z
	goto g
cr:
	kX = *(*int32)(unsafe.Add(a, uint32(s)+104))
	*(*int32)(unsafe.Add(a, uint32(s)+104)) = kX - 2
	gq = 0
	m.StepsLeft = e - 1
	Fn2644(m, s, 303, gq)
	a = m.M
	e = m.StepsLeft
	aJ = gq
	goto s
cs:
	gt = Q
	gu = X + 14
	goto ct
cu:
	m.StepsLeft = e - 1
	k0 = Fn2167(m, gr, 1)
	a = m.M
	e = m.StepsLeft
	if k0 != 0 {
		k1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
		gw = k1
		goto cv
	}
	aJ = 0
	goto s
cw:
	m.StepsLeft = e - 1
	k6 = Fn2167(m, gr, 1)
	a = m.M
	e = m.StepsLeft
	if k6 != 0 {
		k7 = *(*int32)(unsafe.Add(a, uint32(s)+16))
		gx = k7
		goto cx
	}
	aJ = 0
	goto s
E:
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if hi == l8 {
		goto cy
	}
	hx = hi
cz:
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hy = 1
	*(*uint16)(unsafe.Add(a, uint32(mh+hx<<(uint(hy)%32)))) = uint16(cY)
	mi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = mi + hy
	c4 = cX
	goto F
ae:
	switch cW - 10 {
	case 0, 3:
		goto cA
	default:
		cX = aH
		cY = cW
		goto E
	}
cn:
	cX = 0
	cY = 93
	goto E
cB:
	hf = l0 - 184
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(hf))))
	l5 = l4 | 4
	*(*uint8)(unsafe.Add(a, uint32(hf))) = uint8(l5)
	C = z
	goto g
cm:
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ld = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if gA == ld {
		goto cC
	}
	gP = gA
cD:
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gQ = 1
	ln = 92
	*(*uint16)(unsafe.Add(a, uint32(lm+gP<<(uint(gQ)%32)))) = uint16(ln)
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = lo + gQ
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	lp = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(lp) <= uint32(bd) {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bd + 2
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if uint32(Z) < 128 {
		hg = bd
		cW = Z
		goto ae
	}
	lu = m.G0
	aa = lu - 16
	m.G0 = aa
	t = *(*int32)(unsafe.Add(a, uint32(u+28)))
	if Z&64512 != 55296 {
		R = Z
		goto H
	}
	bf = *(*int32)(unsafe.Add(a, uint32(t)+104))
	lv = *(*int32)(unsafe.Add(a, uint32(t)+100))
	if uint32(lv) <= uint32(bf) {
		R = Z
		goto H
	}
	lw = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if lw&64512 != 56320 {
		R = Z
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t)+104)) = bf + 2
	lx = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	R = lx + Z<<10 - 56613888
H:
	if R&-2 == 8232 {
		goto cF
	}
	gT = t + 8
	gU = R - 1114112
	if uint32(gU) <= 4293918719 {
		goto cG
	}
	lz = int32(uint32(R)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aa)+14)) = uint16(lz)
	gV = R&1023 | -9216
	gW = aa + 12
cH:
	*(*uint16)(unsafe.Add(a, uint32(gW))) = uint16(gV)
	gX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	lA = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if gX == lA {
		goto cI
	}
	gY = gX
cJ:
	bg = 1
	lD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	lE = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+14)))
	*(*uint16)(unsafe.Add(a, uint32(lD+gY<<(uint(bg)%32)))) = uint16(lE)
	lF = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cP = lF + bg
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = cP
	if uint32(gU) < 4293918720 {
		aL = bg
		goto t
	}
	lG = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if lG == cP {
		goto cK
	}
	gZ = cP
cL:
	lJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g0 = 1
	lK = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+12)))
	*(*uint16)(unsafe.Add(a, uint32(lJ+gZ<<(uint(g0)%32)))) = uint16(lK)
	lL = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = lL + g0
	aL = bg
t:
	m.G0 = aa + 16
	if aL != 0 {
		c4 = aH
		goto F
	}
	g1 = l0 - 184
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	lN = lM | 4
	*(*uint8)(unsafe.Add(a, uint32(g1))) = uint8(lN)
	C = z
	goto g
cC:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aK == l0+24 {
		goto cM
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bb == 0 {
		goto cN
	}
	if 536870911 < uint32(bb) {
		goto cO
	}
	bc = 1
	gB = bb << 2
	al = bb<<(uint(bc)%32) | base.B2i32(uint32(bc) < uint32(bc<<(uint(0-base.I32_clz(gB-bc))%32)-gB))
af:
	if l0+24 == aK {
		goto cP
	}
	gI = 1
	gJ = al << (uint(gI) % 32)
	m.StepsLeft = e - 1
	gK = Fn1064(m, aK, gJ)
	a = m.M
	e = m.StepsLeft
	if gK != 0 {
		gN = gK
		goto ag
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if cO&1 == 0 {
		goto cQ
	}
	gL = cO & -2
	lk = *(*int32)(unsafe.Add(a, uint32(gL)+112))
	m.StepsLeft = e - 1
	gM = Fn5610(m, lk, 2, gJ, aK, gL)
	a = m.M
	e = m.StepsLeft
	if gM != 0 {
		gN = gM
		goto ag
	}
	Y = 0
m:
	if Y == 0 {
		goto cB
	}
	ll = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gP = ll
	goto cD
cO:
	cK = *(*int32)(unsafe.Add(a, uint32(p)))
	if cK&1 != 0 {
		goto cR
	}
	le = 1
	*(*uint8)(unsafe.Add(a, uint32(cK)+74)) = uint8(le)
	Y = 0
	goto m
cM:
	al = 64
	goto af
cN:
	al = 1
	goto af
cR:
	m.StepsLeft = e - 1
	Fn6732(m, cK&-2)
	a = m.M
	e = m.StepsLeft
	Y = 0
	goto m
ah:
	Y = gO
	goto m
cP:
	gC = al << 1
	m.StepsLeft = e - 1
	gD = Fn1061(m, gC)
	a = m.M
	e = m.StepsLeft
	if gD == 0 {
		goto cS
	}
	gG = aK
	cN = gD
cT:
	li = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gH = li << 1
	if gH != 0 {
		goto cU
	}
cV:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = cN
	Y = 1
	goto m
cS:
	cL = *(*int32)(unsafe.Add(a, uint32(p)))
	if cL&1 == 0 {
		goto cW
	}
	gE = cL & -2
	lg = *(*int32)(unsafe.Add(a, uint32(gE)+112))
	cM = 0
	m.StepsLeft = e - 1
	gF = Fn5610(m, lg, cM, gC, cM, gE)
	a = m.M
	e = m.StepsLeft
	if gF == cM {
		gO = 0
		goto ah
	}
	lh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gG = lh
	cN = gF
	goto cT
cW:
	lf = 1
	*(*uint8)(unsafe.Add(a, uint32(cL)+73)) = uint8(lf)
	Y = 0
	goto m
cU:
	base.MemoryCopy(m, cN, gG, gH)
	goto cV
ag:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = gN
	gO = gI
	goto ah
cQ:
	lj = 1
	*(*uint8)(unsafe.Add(a, uint32(cO)+73)) = uint8(lj)
	Y = 0
	goto m
cE:
	be = l0 - 184
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	gR = 1
	lr = lq | gR
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(lr)
	m.StepsLeft = e - 1
	Fn11114(m, l0, 303, 0, gR)
	a = m.M
	e = m.StepsLeft
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	lt = ls | 4
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(lt)
	C = z
	goto g
cF:
	ly = *(*int32)(unsafe.Add(a, uint32(t)+104))
	*(*int32)(unsafe.Add(a, uint32(t)+104)) = ly - 2
	gS = 0
	m.StepsLeft = e - 1
	Fn2644(m, t, 303, gS)
	a = m.M
	e = m.StepsLeft
	aL = gS
	goto t
cG:
	gV = R
	gW = aa + 14
	goto cH
cI:
	m.StepsLeft = e - 1
	lB = Fn2167(m, gT, 1)
	a = m.M
	e = m.StepsLeft
	if lB != 0 {
		lC = *(*int32)(unsafe.Add(a, uint32(t)+16))
		gY = lC
		goto cJ
	}
	aL = 0
	goto t
cK:
	m.StepsLeft = e - 1
	lH = Fn2167(m, gT, 1)
	a = m.M
	e = m.StepsLeft
	if lH != 0 {
		lI = *(*int32)(unsafe.Add(a, uint32(t)+16))
		gZ = lI
		goto cL
	}
	aL = 0
	goto t
co:
	am = g3
	an = g2
cX:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cQ = am + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cQ
	cR = 1
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	switch bh - 100 {
	case 0:
		bi = cR
		ao = 64
		aO = bh
		goto u
	default:
	case 3:
		goto cY
	case 5:
		goto cZ
	case 9:
		goto c0
	case 15:
		goto c1
	case 17:
		goto c2
	case 18:
		goto c3
	case 21:
		goto c4
	}
	if uint32(bh&65503-65) < 26 {
		g6 = bh
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = am
	g5 = l0 - 948
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(g5)+764)))
	hb = lR
	aP = g5
	hc = an
	goto cq
c5:
	g9 = g8
	goto cp
c6:
	g8 = ao | an
	if uint32(cQ) < uint32(cI) {
		am = cQ
		an = g8
		goto cX
	}
	goto c5
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = am
	lS = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+27)) = uint8(lS)
	*(*uint8)(unsafe.Add(a, uint32(u)+26)) = uint8(g6)
	*(*int32)(unsafe.Add(a, uint32(u))) = u + 26
	m.StepsLeft = e - 1
	Fn11114(m, l0, 22, u, 1)
	a = m.M
	e = m.StepsLeft
	g7 = l0 - 184
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(g7))))
	lU = lT | 4
	*(*uint8)(unsafe.Add(a, uint32(g7))) = uint8(lU)
	C = z
	goto g
u:
	if ao&an != 0 {
		g6 = aO
		goto ai
	}
	cS = 0
	if base.B2i32((bi^1)&int32(uint32(an)>>4) == cS)&(base.B2i32(ao&16 == cS)|base.B2i32(cS <= base.I32_extend8_s(an))) != 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = am
	lO = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+27)) = uint8(lO)
	*(*uint8)(unsafe.Add(a, uint32(u)+26)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = u + 26
	m.StepsLeft = e - 1
	Fn11114(m, l0, 22, u+16, 1)
	a = m.M
	e = m.StepsLeft
	g4 = l0 - 184
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	lQ = lP | 4
	*(*uint8)(unsafe.Add(a, uint32(g4))) = uint8(lQ)
	C = z
	goto g
p:
	bi = cR
	ao = aN
	aO = aM
	goto u
cY:
	aM = 103
	aN = 2
	goto p
c4:
	aM = 121
	aN = 8
	goto p
c3:
	bi = 0
	ao = 128
	aO = 118
	goto u
c2:
	aM = 117
	aN = 16
	goto p
c1:
	aM = 115
	aN = 32
	goto p
c0:
	aM = 109
	aN = 4
	goto p
cZ:
	bi = cR
	ao = 1
	aO = 105
	goto u
cA:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hg
	m.StepsLeft = e - 1
	Fn11114(m, l0, 303, 0, 1)
	a = m.M
	e = m.StepsLeft
	hh = l0 - 184
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(hh))))
	l7 = l6 | 4
	*(*uint8)(unsafe.Add(a, uint32(hh))) = uint8(l7)
	C = z
	goto g
cy:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aQ == l0+24 {
		goto c7
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bj == 0 {
		goto c8
	}
	if 536870911 < uint32(bj) {
		goto c9
	}
	bk = 1
	hj = bj << 2
	ap = bj<<(uint(bk)%32) | base.B2i32(uint32(bk) < uint32(bk<<(uint(0-base.I32_clz(hj-bk))%32)-hj))
aj:
	if l0+24 == aQ {
		goto da
	}
	hq = 1
	hr = ap << (uint(hq) % 32)
	m.StepsLeft = e - 1
	hs = Fn1064(m, aQ, hr)
	a = m.M
	e = m.StepsLeft
	if hs != 0 {
		hv = hs
		goto ak
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c3&1 == 0 {
		goto db
	}
	ht = c3 & -2
	mf = *(*int32)(unsafe.Add(a, uint32(ht)+112))
	m.StepsLeft = e - 1
	hu = Fn5610(m, mf, 2, hr, aQ, ht)
	a = m.M
	e = m.StepsLeft
	if hu != 0 {
		hv = hu
		goto ak
	}
	ab = 0
n:
	if ab == 0 {
		goto cj
	}
	mg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hx = mg
	goto cz
c9:
	cZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if cZ&1 != 0 {
		goto dc
	}
	l9 = 1
	*(*uint8)(unsafe.Add(a, uint32(cZ)+74)) = uint8(l9)
	ab = 0
	goto n
c7:
	ap = 64
	goto aj
c8:
	ap = 1
	goto aj
dc:
	m.StepsLeft = e - 1
	Fn6732(m, cZ&-2)
	a = m.M
	e = m.StepsLeft
	ab = 0
	goto n
al:
	ab = hw
	goto n
da:
	hk = ap << 1
	m.StepsLeft = e - 1
	hl = Fn1061(m, hk)
	a = m.M
	e = m.StepsLeft
	if hl == 0 {
		goto dd
	}
	ho = aQ
	c2 = hl
de:
	md = *(*int32)(unsafe.Add(a, uint32(p)+8))
	hp = md << 1
	if hp != 0 {
		goto df
	}
dg:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c2
	ab = 1
	goto n
dd:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c0&1 == 0 {
		goto dh
	}
	hm = c0 & -2
	mb = *(*int32)(unsafe.Add(a, uint32(hm)+112))
	c1 = 0
	m.StepsLeft = e - 1
	hn = Fn5610(m, mb, c1, hk, c1, hm)
	a = m.M
	e = m.StepsLeft
	if hn == c1 {
		hw = 0
		goto al
	}
	mc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ho = mc
	c2 = hn
	goto de
dh:
	ma = 1
	*(*uint8)(unsafe.Add(a, uint32(c0)+73)) = uint8(ma)
	ab = 0
	goto n
df:
	base.MemoryCopy(m, c2, ho, hp)
	goto dg
ak:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = hv
	hw = hq
	goto al
db:
	me = 1
	*(*uint8)(unsafe.Add(a, uint32(c3)+73)) = uint8(me)
	ab = 0
	goto n
I:
	m.StepsLeft = e - 1
	nM = Fn3348(m, l0, 48, bn, ij-2, l1)
	a = m.M
	e = m.StepsLeft
	l = nM
	goto b
az:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mu = mt | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mu)
	mv = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ij = mv
	goto I
v:
	ny = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ie = n + 12
	m.StepsLeft = e - 1
	nz = Fn1771(m, aZ, ny, bs, 1, ie, n)
	a = m.M
	e = m.StepsLeft
	if nz != 0 {
		goto di
	}
	nA = *(*int32)(unsafe.Add(a, uint32(ie)))
	m.StepsLeft = e - 1
	nB = Fn1772(m, aZ, nA, n)
	a = m.M
	e = m.StepsLeft
	bt = nB
dj:
	if bt == 0 {
		goto dk
	}
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	nH = nG | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(nH)
	nI = *(*int32)(unsafe.Add(a, uint32(f)+752))
	ig = 1
	ih = (nI + ig) & 3
	*(*int32)(unsafe.Add(a, uint32(f)+752)) = ih
	nN = *(*float64)(unsafe.Add(a, uint32(n)))
	bu = f + ih<<5
	ii = 19
	*(*uint8)(unsafe.Add(a, uint32(bu)+624)) = uint8(ii)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ii)
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	nK = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	nL = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(bu)+648)) = 0
	*(*float64)(unsafe.Add(a, uint32(bu)+640)) = nN
	*(*int64)(unsafe.Add(a, uint32(bu)+628)) = base.I64_extend_i32_u(bn) | base.I64_extend_i32_u(nJ+int32(uint32(nK-nL)>>(uint(ig)%32)))<<32
	l = bt
	goto b
q:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	nx = nw | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(nx)
	bs = aY
	aZ = A
	goto v
am:
	aY = 2
	goto q
w:
	if ar == -1 {
		bs = aq
		aZ = as
		goto v
	}
	if ar == 110 {
		goto dl
	}
	nh = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = nh - 2
	dj = ar
	dk = 0
dm:
	if uint32(dj) <= 127 {
		goto dn
	}
	dl = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if uint32(ia) <= uint32(dl) {
		goto do
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(dl))))
	if dm&64512 != 55296 {
		goto an
	}
	ib = dl + 2
	if uint32(ia) <= uint32(ib) {
		goto an
	}
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(ib))))
	if ic&64512 == 56320 {
		goto dp
	}
an:
	nl = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(nl)
	*(*int32)(unsafe.Add(a, uint32(n))) = dm
ao:
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if nn != 0 {
		goto dq
	}
dr:
	if dk == 0 {
		bs = aq
		aZ = as
		goto v
	}
ap:
	m.StepsLeft = e - 1
	nv = Fn11143(m, l0, bn, l1, 948)
	a = m.M
	e = m.StepsLeft
	l = nv
	goto b
aA:
	if uint32(k) <= uint32(A) {
		goto ds
	}
	dg = i + 6
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dg
	m7 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if m7&65534 == 48 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = A
du:
	h1 = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 244, h1, 1)
	a = m.M
	e = m.StepsLeft
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	m9 = m8 | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(m9)
	l = h1
	goto b
aB:
	if uint32(k) <= uint32(A) {
		goto dv
	}
	dc = i + 6
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dc
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if mX&65528 == 48 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = A
dx:
	hU = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 249, hU, 1)
	a = m.M
	e = m.StepsLeft
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mZ = mY | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mZ)
	l = hU
	goto b
aC:
	if uint32(k) <= uint32(A) {
		goto dy
	}
	c5 = i + 6
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c5
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if uint32((hE-48)&65535) < 10 {
		goto aq
	}
	switch hE - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aq
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = A
dz:
	hF = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 248, hF, 1)
	a = m.M
	e = m.StepsLeft
	my = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mz = my | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mz)
	l = hF
	goto b
aq:
	c6 = 16
	if uint32(k) <= uint32(c5) {
		aY = c6
		goto q
	}
	aR = c5
dA:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aS = aR + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aS
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if uint32((c7-48)&65535) <= 9 {
		goto dB
	}
	switch c7 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		aT = aS
		goto x
	default:
	case 30:
		goto dC
	}
	aq = c6
	ar = c7
	as = A
	goto w
dy:
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mx = mw | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mx)
	goto dz
dD:
	aY = c6
	goto q
x:
	if uint32(aT) < uint32(k) {
		aR = aT
		goto dA
	}
	goto dD
dB:
	aT = aS
	goto x
dC:
	if uint32(k) <= uint32(aS) {
		goto dE
	}
	bp = aR + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bp
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(aR)+2)))
	if uint32((hG-48)&65535) < 10 {
		aT = bp
		goto x
	}
	switch hG - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		aT = bp
		goto x
	default:
	case 30:
		goto dF
	}
	c8 = aS
	c9 = 250
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c8 - 2
	hH = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, c9, hH, 1)
	a = m.M
	e = m.StepsLeft
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mE = mD | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mE)
	l = hH
	goto b
dE:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mB = mA | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mB)
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c8 = mC
	c9 = 250
	goto ar
dF:
	c8 = bp
	c9 = 251
	goto ar
as:
	if hO&1 == 0 {
		goto dG
	}
	m.StepsLeft = e - 1
	mU = Fn3348(m, l0, db, bn, hL, l1)
	a = m.M
	e = m.StepsLeft
	l = mU
	goto b
aD:
	hI = 0
	mF = m.G0
	ac = mF - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = hI
	mG = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+8)) = uint8(mG)
	m.StepsLeft = e - 1
	mH = Fn2739(m, l0, ac+4, 208, ac+12)
	a = m.M
	e = m.StepsLeft
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if 3 <= uint32(mI) {
		goto dH
	}
	m.G0 = ac + 16
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	if mH == 0 {
		goto dI
	}
	mK = hJ&231 | 8
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mK)
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	hL = hK - 2
	mL = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	hM = 0
	bq = hK
	hN = bo
dJ:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	hO = base.B2i32(55 < uint32(hN)) | hM
	if uint32(mL) <= uint32(bq) {
		goto dK
	}
	da = bq + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = da
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if uint32((br-48)&65535) < 10 {
		hM = hO
		bq = da
		hN = br
		goto dJ
	}
	hP = da - 2
	hQ = br - 95
	if hQ != 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hP
	hR = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 237, hR, 1)
	a = m.M
	e = m.StepsLeft
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mP = mO | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mP)
	l = hR
	goto b
dH:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	mJ = hJ | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mJ)
	l = hI
	goto b
dK:
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mN = mM | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mN)
	db = -1
	goto as
dM:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hP
	hS = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 698, hS, 1)
	a = m.M
	e = m.StepsLeft
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mR = mQ | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mR)
	l = hS
	goto b
dL:
	if hQ == 15 {
		goto dM
	}
	db = br
	goto as
dG:
	aq = 8
	ar = db
	as = hL
	goto w
dw:
	dd = 8
	if uint32(k) <= uint32(dc) {
		aY = dd
		goto q
	}
	aU = dc
dN:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aV = aU + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aV
	de = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if de&65528 == 48 {
		goto dO
	}
	if de != 95 {
		aq = dd
		ar = de
		as = A
		goto w
	}
	if uint32(k) <= uint32(aV) {
		goto dP
	}
	hV = aU + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hV
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(aU)+2)))
	if hW&65528 == 48 {
		df = hV
		goto at
	}
	if hW == 95 {
		hY = aV
		hZ = 251
		goto dQ
	}
	hX = aV
dR:
	hY = hX - 2
	hZ = 250
dQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hY
	h0 = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, hZ, h0, 1)
	a = m.M
	e = m.StepsLeft
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	m4 = m3 | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(m4)
	l = h0
	goto b
dv:
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mW = mV | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mW)
	goto dx
dS:
	aY = dd
	goto q
at:
	if uint32(df) < uint32(k) {
		aU = df
		goto dN
	}
	goto dS
dO:
	df = aV
	goto at
dP:
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	m1 = m0 | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(m1)
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	hX = m2
	goto dR
dt:
	if uint32(k) <= uint32(dg) {
		goto am
	}
	aW = dg
dT:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aX = aW + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aX
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if dh&65534 == 48 {
		goto dU
	}
	if dh != 95 {
		goto dV
	}
	if uint32(k) <= uint32(aX) {
		goto dW
	}
	h2 = aW + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = h2
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+2)))
	if h3&65534 == 48 {
		di = h2
		goto au
	}
	if h3 == 95 {
		h5 = aX
		h6 = 251
		goto dX
	}
	h4 = aX
dY:
	h5 = h4 - 2
	h6 = 250
dX:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = h5
	h7 = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, h6, h7, 1)
	a = m.M
	e = m.StepsLeft
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	ne = nd | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(ne)
	l = h7
	goto b
ds:
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	m6 = m5 | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(m6)
	goto du
au:
	if uint32(di) < uint32(k) {
		aW = di
		goto dT
	}
	goto am
dU:
	di = aX
	goto au
dV:
	aq = 2
	ar = dh
	as = A
	goto w
dW:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	nb = na | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(nb)
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h4 = nc
	goto dY
dl:
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	nf = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(nf) <= uint32(h8) {
		goto ap
	}
	ng = int32(*(*uint16)(unsafe.Add(a, uint32(h8))))
	dj = ng
	dk = 1
	goto dm
dZ:
	if dk == 0 {
		bs = aq
		aZ = as
		goto v
	}
	goto ap
dn:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[20]))))
	if ni != 1 {
		goto dZ
	}
	h9 = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 225, h9, 1)
	a = m.M
	e = m.StepsLeft
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	nk = nj | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(nk)
	l = h9
	goto b
do:
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto ao
dp:
	nm = 2
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(nm)
	*(*int32)(unsafe.Add(a, uint32(n))) = dm<<10 + ic - 56613888
	goto ao
d0:
	id = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 225, id, 1)
	a = m.M
	e = m.StepsLeft
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	nu = nt | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(nu)
	l = id
	goto b
dq:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 65536 <= uint32(at) {
		goto d1
	}
	if uint32(at) <= 127 {
		goto d2
	}
	dn = 6
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(dn)%32)))+uint32(_consts[16]))))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(at&63|nq<<(uint(dn)%32))+uint32(_consts[17]))))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(nr*dn)+uint32(_consts[18]))))
	do = int32(uint32(ns&2) >> 1)
av:
	if do&1 != 0 {
		goto d0
	}
	goto dr
d1:
	m.StepsLeft = e - 1
	no = Fn5146(m, at)
	a = m.M
	e = m.StepsLeft
	do = no
	goto av
d2:
	np = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[20]))))
	do = np
	goto av
di:
	bt = 1
	goto dj
dk:
	nC = *(*int32)(unsafe.Add(a, uint32(o)))
	nD = 1
	*(*uint8)(unsafe.Add(a, uint32(nC)+73)) = uint8(nD)
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	nF = nE | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(nF)
	l = bt
	goto b
}
func Fn3359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var ik, n, f, o, dp, dq, dr, ds, a0, i, k, D, il, im, bv, dt int32
	var bw, du, dv, in, io, bx, ad, by, ip, iq, ir, dw, is, a1, it, iu int32
	var iv, dx, iw, ix, v, iy, dy, iz, iA, a2, iB, dz, iC, iD, bz, iE int32
	var iF, iG, dA, iH, dB, dC, iI, iJ, iK, iL, j, au, iM, iN, iO, iP int32
	var av, iQ, dD, dE, iR, iS, iT, iU, iV, dF, dG, iW, iX, iY, dH, iZ int32
	var i0, bA, i1, i2, i3, dI, i4, q, r, dJ, a3, i5, i6, bB, i7, i8 int32
	var i9, ja, jb, a4, ae, dK, dL, jc, dM, jd, bC, bD, dN, je, dO, jf int32
	var b, w, dP, a5, bE, E, bF, dQ, dR, dS, dT, dU, dV, dW, bG, dX int32
	var bH, dY, dZ, d0, d1, d2, d3, d4, d5, aw, I, bI, d6, S, ax, d7 int32
	var d8, d9, bJ, ea, J, bK, eb, bL, ec, ed, ee, ef, eg, bM, jg, bN int32
	var jh, ji, jj, jk, eh, ei, af, ej, d, x, ek, a6, bO, F, bP, el int32
	var em, en, eo, ep, eq, er, bQ, es, bR, et, eu, ev, ew, ex, ey, ez int32
	var eA, ay, K, bS, eB, T, az, eC, eD, eE, bT, eF, L, bU, eG, bV int32
	var eH, eI, eJ, eK, eL, bW, jl, jm, bX, jn, jo, jp, eM, eN, eO, eP int32
	var eQ, ag, jq, jr, bY, js, jt, eR, ah, eS, ju, bZ, eT, jv, eU, a7 int32
	var eV, jw, eW, b0, jx, c, y, eX, a8, b1, G, b2, eY, eZ, e0, e1 int32
	var e2, e3, e4, b3, e5, b4, e6, e7, e8, e9, fa, fb, fc, fd, aA, N int32
	var b5, fe, U, aB, ff, fg, fh, b6, fi, O, b7, fj, b8, fk, fl, fm int32
	var fn, fo, b9, jy, ca, jz, jA, jB, jC, fp, fq, jD, jE, fr, ai, fs int32
	var ft, cb, fu, jF, fv, cc, fw, jG, fx, aj, fy, fz, cd, fA, jH, fB int32
	var P, ce, jI, fC, cf, jJ, jK, jL, cg, fD, jM, fE, aC, fF, jN, ch int32
	var fG, jO, jP, jQ, fH, jR, ci, jS, cj, jT, ck, cl, fI, cm, fJ, fK int32
	var fL, V, jU, cn, fM, jV, fN, H, fO, jW, co, fP, jX, cp, fQ, jY int32
	var fR, ak, fS, jZ, fT, cq, fU, j0, fV, cr, j1, j2, fW, cs, fX, j3 int32
	var j4, j5, j6, fY, fZ, ct, f0, cu, cv, j7, aD, cw, aE, W, j8, j9 int32
	var ka, kb, cx, f1, kc, kd, ke, kf, cy, kg, kh, ki, kj, kk, kl, km int32
	var kn, ko, f2, f3, kp, f4, kq, f5, kr, ks, cz, cA, cB, f6, f7, cC int32
	var f8, kt, f9, cD, ku, kv, kw, kx, cE, cF, ga, cG, gb, gc, gd, ky int32
	var kz, ge, g, h, kA, kB, cH, kC, gf, gg, kD, kE, kF, kG, gh, gi int32
	var aF, kH, kI, kJ, kK, kL, aG, kM, kN, kO, gj, gk, gl, kP, kQ, kR int32
	var gm, z, kS, u, gn, gp, p, aH, aI, cI, B, kT, X, s, a9, kU int32
	var kV, kW, Q, kX, gq, gr, gs, kY, gt, gu, gv, kZ, k0, k1, gw, ba int32
	var k2, k3, k4, cJ, k5, k6, k7, gx, k8, gy, k9, la, aJ, gz, lb, lc int32
	var gA, ld, aK, bb, bc, gB, cK, le, al, gC, gD, cL, lf, gE, lg, cM int32
	var gF, lh, gG, cN, li, gH, gI, gJ, gK, cO, lj, gL, lk, gM, gN, gO int32
	var Y, ll, gP, lm, gQ, ln, lo, bd, lp, be, lq, gR, lr, ls, lt, Z int32
	var lu, aa, t, bf, lv, lw, lx, R, ly, gS, gT, gU, lz, gV, gW, gX int32
	var lA, lB, lC, gY, bg, lD, lE, lF, cP, lG, lH, lI, gZ, lJ, g0, lK int32
	var lL, aL, g1, lM, lN, g2, g3, am, an, cQ, cR, bh, aM, aN, bi, ao int32
	var aO, cS, lO, g4, lP, lQ, g5, lR, g6, lS, g7, lT, lU, g8, g9, cT int32
	var lV, ha, hb, aP, hc, lW, cU, lX, hd, cV, he, lY, lZ, l3, hf, l4 int32
	var l5, hg, cW, hh, l6, l7, cX, cY, hi, l8, aQ, bj, bk, hj, cZ, l9 int32
	var ap, hk, hl, c0, ma, hm, mb, c1, hn, mc, ho, c2, md, hp, hq, hr int32
	var hs, c3, me, ht, mf, hu, hv, hw, ab, mg, hx, mh, hy, mi, c4, hz int32
	var hA, bl, mj, hB, mk, ml, mm, hC, mn, mo, C, bm, mp, mq, mr, ms int32
	var hD, bn, mt, mu, mv, A, bo, mw, mx, c5, hE, hF, my, mz, c6, aR int32
	var aS, c7, mA, mB, mC, bp, hG, c8, c9, hH, mD, mE, aT, hI, mF, ac int32
	var mG, mH, mI, hJ, mJ, mK, hK, hL, mL, hM, bq, hN, hO, mM, mN, da int32
	var br, hP, hQ, hR, mO, mP, hS, mQ, mR, hT, mS, mT, db, mU, mV, mW int32
	var dc, mX, hU, mY, mZ, dd, aU, aV, de, m0, m1, m2, hV, hW, hX, hY int32
	var hZ, h0, m3, m4, df, m5, m6, dg, m7, h1, m8, m9, aW, aX, dh, na int32
	var nb, nc, h2, h3, h4, h5, h6, h7, nd, ne, di, aq, ar, as, h8, nf int32
	var ng, nh, dj, dk, ni, h9, nj, nk, dl, ia, dm, ib, ic, nl, nm, nn int32
	var at, no, np, dn, nq, nr, ns, do, id, nt, nu, nv, aY, nw, nx, bs int32
	var aZ, ny, ie, nz, nA, nB, bt, nC, nD, nE, nF, nG, nH, nI, ig, ih int32
	var bu, ii, nJ, nK, nL, ij, nM, l int32
	var nN float64
	_ = ir
	ik = m.G0
	n = ik - 16
	m.G0 = n
	f = l0 - 936
	o = l0 + 4
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(dp) < uint32(dq) {
		goto aw
	}
ax:
	aF = 1
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	kI = kH | aF
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(kI)
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aG = o - 940
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+764)))
	kN = kM | 2
	*(*uint8)(unsafe.Add(a, uint32(aG)+764)) = uint8(kN)
	kO = *(*int32)(unsafe.Add(a, uint32(aG)+752))
	gj = (kO + aF) & 3
	*(*int32)(unsafe.Add(a, uint32(aG)+752)) = gj
	gk = aG + gj<<5
	gl = 0
	*(*uint8)(unsafe.Add(a, uint32(gk)+624)) = uint8(gl)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(gl)
	kP = *(*int32)(unsafe.Add(a, uint32(o)+92))
	kQ = *(*int32)(unsafe.Add(a, uint32(o)+100))
	kR = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int64)(unsafe.Add(a, uint32(gk)+628)) = base.I64_extend_i32_u(kJ+int32(uint32(kK-kL)>>(uint(aF)%32))) | base.I64_extend_i32_u(kP+int32(uint32(kQ-kR)>>(uint(aF)%32)))<<32
	l = aF
b:
	m.G0 = n + 16
	m.StepsLeft = e
	return l
ay:
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ms = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	hD = 1
	bn = mr + int32(uint32(j-ms)>>(uint(hD)%32)) - hD
	if uint32(k) <= uint32(j) {
		goto az
	}
	A = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = A
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	switch bo&65503 - 66 {
	case 0:
		goto aA
	default:
	case 13:
		goto aB
	case 22:
		goto aC
	}
	if uint32((bo-48)&65535) <= 9 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	if bo != 95 {
		ij = j
		goto I
	}
	hT = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 237, hT, 1)
	a = m.M
	e = m.StepsLeft
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mT = mS | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mT)
	l = hT
	goto b
y:
	bm = 1
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = e - 1
	mq = Fn3360(m, l0, r+int32(uint32(j-q)>>(uint(bm)%32))-bm, mp-b0<<(uint(bm)%32)-2, bm, 0, l1)
	a = m.M
	e = m.StepsLeft
	l = mq
	goto b
J:
	z = 0
	kS = m.G0
	u = kS - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = l0
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(gn) < uint32(gp) {
		goto aE
	}
aF:
	bl = l0 - 172
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	hB = 1
	mk = mj | hB
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(mk)
	m.StepsLeft = e - 1
	Fn11114(m, l0, 303, 0, hB)
	a = m.M
	e = m.StepsLeft
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	mm = ml | 4
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(mm)
	C = z
g:
	m.G0 = u + 32
	l = C
	goto b
aw:
	dr = l0 - 156
	ds = l0 - 160
	a0 = l0 + 92
	i = dp
	k = dq
aG:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if 128 <= uint32(D) {
		goto aH
	}
	j = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	au = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[15]))))
	if uint32(au) <= 125 {
		goto aI
	}
	switch au - 126 {
	case 0:
		goto c
	case 1:
		goto aJ
	default:
	}
	if uint32((D-49)&65535) <= 8 {
		goto aK
	}
	if au == 129 {
		goto aL
	}
	switch D - 10 {
	case 0:
		goto K
	case 1, 2:
		goto aM
	case 3:
		goto aN
	default:
	}
	if D == 48 {
		goto ay
	}
aM:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	switch D&255 - 33 {
	case 0:
		goto aO
	default:
	case 2:
		goto aP
	case 4:
		goto aQ
	case 5:
		goto aR
	case 9:
		goto aS
	case 10:
		goto aT
	case 12:
		goto aU
	case 13:
		goto aV
	case 14:
		goto aW
	case 27:
		goto aX
	case 28:
		goto aY
	case 29:
		goto aZ
	case 30:
		goto a0
	case 59:
		goto a1
	case 61:
		goto a2
	case 91:
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i
	m.StepsLeft = e - 1
	Fn11137(m, l0, D, 912)
	a = m.M
	e = m.StepsLeft
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	kz = ky | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(kz)
	l = 0
	goto b
c:
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(gh) < uint32(gi) {
		i = gh
		k = gi
		goto aG
	}
	goto ax
aH:
	il = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	im = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bv = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if uint32(dt) <= uint32(bv) {
		goto a4
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	if bw&64512 != 55296 {
		goto L
	}
	du = bv + 2
	if uint32(dt) <= uint32(du) {
		goto L
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(du))))
	if dv&64512 == 56320 {
		goto a5
	}
L:
	in = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(in)
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
M:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bx == 0 {
		goto a6
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(v) <= 127 {
		goto a7
	}
	if v == 160 {
		a2 = 1
		goto z
	}
	if 65535 < uint32(v) {
		a2 = 0
		goto z
	}
	dy = 6
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(dy)%32)))+uint32(_consts[16]))))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(v&63|iz<<(uint(dy)%32))+uint32(_consts[17]))))
	a2 = base.B2i32(iA == 1)
z:
	if a2&1 != 0 {
		goto a8
	}
	if 65536 <= uint32(v) {
		goto a9
	}
	bz = 6
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(bz)%32)))+uint32(_consts[16]))))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(v&63|iE<<(uint(bz)%32))+uint32(_consts[17]))))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(iF*bz)+uint32(_consts[18]))))
	dA = int32(uint32(iG&2) >> 1)
ba:
	if dA != 0 {
		goto bb
	}
	m.StepsLeft = e - 1
	Fn11137(m, l0, v, 912)
	a = m.M
	e = m.StepsLeft
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	iK = iJ | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(iK)
	l = 0
	goto b
a4:
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto M
a5:
	io = 2
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(io)
	*(*int32)(unsafe.Add(a, uint32(n))) = bw<<10 + dv - 56613888
	goto M
a6:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if uint32(ad) <= 127 {
		goto bc
	}
	dw = n + 12
	*(*int32)(unsafe.Add(a, uint32(dw))) = ad
	if ad&64512 != 55296 {
		goto bd
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+100))
	it = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if uint32(it) <= uint32(a1) {
		goto l
	}
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if iu&64512 != 56320 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o)+100)) = a1 + 2
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	dx = iv + ad<<10 - 56613888
be:
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
l:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	ix = iw | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(ix)
	l = 0
	goto b
bc:
	switch ad - 10 {
	case 0:
	default:
		goto l
	case 3:
		goto bf
	}
bg:
	m.StepsLeft = e - 1
	ir = Fn11134(m, o, 940)
	a = m.M
	e = m.StepsLeft
	goto l
bf:
	by = *(*int32)(unsafe.Add(a, uint32(o)+100))
	ip = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if uint32(ip) <= uint32(by) {
		goto N
	}
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	if iq != 10 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(o)+100)) = by + 2
N:
	goto bg
bd:
	if ad&65534 != 8232 {
		goto l
	}
	m.StepsLeft = e - 1
	is = Fn3295(m, o)
	a = m.M
	e = m.StepsLeft
	if is != 0 {
		dx = 10
		goto be
	}
	goto l
bh:
	iL = dz & 253
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(iL)
	goto c
a7:
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[19]))))
	a2 = iy
	goto z
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + bx<<1
	switch v - 10 {
	case 0, 3:
		goto bi
	case 1, 2:
		goto c
	default:
	}
	if 2 <= uint32(v-8232) {
		goto c
	}
bi:
	m.StepsLeft = e - 1
	iB = Fn11134(m, o, 940)
	a = m.M
	e = m.StepsLeft
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	if iB != 0 {
		goto bh
	}
	iC = dz | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(iC)
	l = 0
	goto b
a9:
	m.StepsLeft = e - 1
	iD = Fn5146(m, v)
	a = m.M
	e = m.StepsLeft
	dA = iD
	goto ba
bb:
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	dB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = iH + bx<<(uint(dB)%32)
	dC = 0
	m.StepsLeft = e - 1
	iI = Fn3360(m, l0, int32(uint32(i-il)>>(uint(dB)%32))+im, i, dC, dC, l1)
	a = m.M
	e = m.StepsLeft
	l = iI
	goto b
aI:
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	iN = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	iP = iO | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(iP)
	av = 1
	iQ = *(*int32)(unsafe.Add(a, uint32(f)+752))
	dD = (iQ + av) & 3
	*(*int32)(unsafe.Add(a, uint32(f)+752)) = dD
	dE = f + dD<<5
	*(*uint8)(unsafe.Add(a, uint32(dE)+624)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(au)
	iR = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	iT = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(dE)+628)) = base.I64_extend_i32_u(iM+int32(uint32(j-iN)>>(uint(av)%32))-av) | base.I64_extend_i32_u(iR+int32(uint32(iS-iT)>>(uint(av)%32)))<<32
	l = av
	goto b
aJ:
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	dF = 1
	dG = 0
	m.StepsLeft = e - 1
	iW = Fn3360(m, l0, iU+int32(uint32(j-iV)>>(uint(dF)%32))-dF, i, dG, dG, l1)
	a = m.M
	e = m.StepsLeft
	l = iW
	goto b
aK:
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	dH = 1
	m.StepsLeft = e - 1
	iZ = Fn3357(m, l0, D, iX+int32(uint32(j-iY)>>(uint(dH)%32))-dH, i, l1)
	a = m.M
	e = m.StepsLeft
	l = iZ
	goto b
aL:
	m.StepsLeft = e - 1
	i0 = Fn3361(m, l0, base.I32_extend8_s(D), l1)
	a = m.M
	e = m.StepsLeft
	l = i0
	goto b
bj:
	kG = dI & 253
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(kG)
	goto c
K:
	m.StepsLeft = e - 1
	i3 = Fn11134(m, o, 940)
	a = m.M
	e = m.StepsLeft
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	if i3 != 0 {
		goto bj
	}
	i4 = dI | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(i4)
	l = 0
	goto b
aN:
	bA = *(*int32)(unsafe.Add(a, uint32(o)+100))
	i1 = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if uint32(i1) <= uint32(bA) {
		goto O
	}
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	if i2 != 10 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(o)+100)) = bA + 2
O:
	goto K
a:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	kB = kA | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(kB)
	cH = 1
	kC = *(*int32)(unsafe.Add(a, uint32(f)+752))
	gf = (kC + cH) & 3
	*(*int32)(unsafe.Add(a, uint32(f)+752)) = gf
	gg = f + gf<<5
	*(*uint8)(unsafe.Add(a, uint32(gg)+624)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(g)
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(gg)+628)) = base.I64_extend_i32_u(h) | base.I64_extend_i32_u(kD+int32(uint32(kE-kF)>>(uint(cH)%32)))<<32
	l = cH
	goto b
A:
	ge = 1
	g = 7
	h = r + int32(uint32(j-q)>>(uint(ge)%32)) - ge
	goto a
aU:
	if uint32(j) < uint32(k) {
		goto bk
	}
	gb = 1
	g = 100
	h = r + int32(uint32(j-q)>>(uint(gb)%32)) - gb
	goto a
aQ:
	f7 = 1
	cC = r + int32(uint32(j-q)>>(uint(f7)%32)) - f7
	f8 = 103
	if uint32(k) <= uint32(j) {
		g = f8
		h = cC
		goto a
	}
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if kt != 61 {
		g = f8
		h = cC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 124
	h = cC
	goto a
aW:
	if uint32(j) < uint32(k) {
		goto bl
	}
	cB = 1
	f6 = r + int32(uint32(j-q)>>(uint(cB)%32)) - cB
	if l2 == cB {
		gm = f6
		goto J
	}
	g = 102
	h = f6
	goto a
aS:
	fR = 1
	ak = r + int32(uint32(j-q)>>(uint(fR)%32)) - fR
	fS = 101
	if uint32(k) <= uint32(j) {
		g = fS
		h = ak
		goto a
	}
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	fT = jZ - 42
	if fT != 0 {
		goto bm
	}
	cq = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cq
	fU = 104
	if uint32(k) <= uint32(cq) {
		g = fU
		h = ak
		goto a
	}
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(cq))))
	if j0 != 61 {
		g = fU
		h = ak
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	g = 125
	h = ak
	goto a
aZ:
	fN = 1
	H = r + int32(uint32(j-q)>>(uint(fN)%32)) - fN
	fO = 91
	if uint32(k) <= uint32(j) {
		g = fO
		h = H
		goto a
	}
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	switch jW - 61 {
	case 0:
		goto bn
	case 1:
		goto bo
	default:
		g = fO
		h = H
		goto a
	}
aX:
	jP = *(*int32)(unsafe.Add(a, uint32(f)+28))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+23)))
	if base.B2i32(jQ != 1)|base.B2i32(uint32(k) <= uint32(j)) == 0 {
		goto bp
	}
	fJ = 1
	fK = r + int32(uint32(j-q)>>(uint(fJ)%32)) - fJ
	if uint32(j) < uint32(k) {
		V = fK
		goto B
	}
	g = 89
	h = fK
	goto a
aO:
	fE = 1
	aC = r + int32(uint32(j-q)>>(uint(fE)%32)) - fE
	fF = 107
	if uint32(k) <= uint32(j) {
		g = fF
		h = aC
		goto a
	}
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if jN != 61 {
		g = fF
		h = aC
		goto a
	}
	ch = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ch
	fG = 88
	if uint32(k) <= uint32(ch) {
		g = fG
		h = aC
		goto a
	}
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	if jO != 61 {
		g = fG
		h = aC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	g = 87
	h = aC
	goto a
a0:
	fB = 1
	P = r + int32(uint32(j-q)>>(uint(fB)%32)) - fB
	ce = 4
	if uint32(k) <= uint32(j) {
		g = ce
		h = P
		goto a
	}
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	fC = jI - 46
	if fC != 0 {
		goto bq
	}
	cf = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cf
	if uint32(k) <= uint32(cf) {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if uint32((jL-48)&65535) <= 9 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cf
	g = 10
	h = P
	goto a
aR:
	fx = 1
	aj = r + int32(uint32(j-q)>>(uint(fx)%32)) - fx
	fy = 84
	if uint32(k) <= uint32(j) {
		g = fy
		h = aj
		goto a
	}
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if fz != 61 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 118
	h = aj
	goto a
a2:
	fv = 1
	cc = r + int32(uint32(j-q)>>(uint(fv)%32)) - fv
	fw = 83
	if uint32(k) <= uint32(j) {
		g = fw
		h = cc
		goto a
	}
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if jG != 61 {
		g = fw
		h = cc
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 117
	h = cc
	goto a
a3:
	fr = 1
	ai = r + int32(uint32(j-q)>>(uint(fr)%32)) - fr
	fs = 82
	if uint32(k) <= uint32(j) {
		g = fs
		h = ai
		goto a
	}
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if ft != 61 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 116
	h = ai
	goto a
a1:
	m.StepsLeft = e - 1
	b0 = Fn11133(m, o, n, 940, 176)
	a = m.M
	e = m.StepsLeft
	if b0 == 0 {
		goto bv
	}
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if 65536 <= uint32(c) {
		goto bw
	}
	if uint32(c) <= 127 {
		goto bx
	}
	ca = 6
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(ca)%32)))+uint32(_consts[16]))))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(c&63|jz<<(uint(ca)%32))+uint32(_consts[17]))))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(jA*ca)+uint32(_consts[18]))))
	if jB&2 != 0 {
		goto y
	}
P:
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	fp = jC - b0<<1
by:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = fp - 2
	fq = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 226, fq, 1)
	a = m.M
	e = m.StepsLeft
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	jE = jD | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(jE)
	l = fq
	goto b
aT:
	eU = 1
	a7 = r + int32(uint32(j-q)>>(uint(eU)%32)) - eU
	eV = 99
	if uint32(k) <= uint32(j) {
		g = eV
		h = a7
		goto a
	}
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	eW = jw - 43
	if eW != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 6
	h = a7
	goto a
aY:
	eR = 1
	ah = r + int32(uint32(j-q)>>(uint(eR)%32)) - eR
	eS = 110
	if uint32(k) <= uint32(j) {
		g = eS
		h = ah
		goto a
	}
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	switch ju - 61 {
	case 0:
		goto bA
	case 1:
		goto bB
	default:
		g = eS
		h = ah
		goto a
	}
aP:
	jb = m.G0
	a4 = jb - 16
	m.G0 = a4
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(dK) <= uint32(ae) {
		goto bC
	}
	bC = ae + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bC
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if 127 < uint32(bD) {
		goto Q
	}
	dN = 1
	je = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[20]))))
	if je == dN {
		goto bD
	}
	if bD != 92 {
		goto Q
	}
	m.StepsLeft = e - 1
	dO = Fn11133(m, l0+4, a4+12, 940, 176)
	a = m.M
	e = m.StepsLeft
	if dO == 0 {
		goto bE
	}
	b = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if 65536 <= uint32(b) {
		goto bF
	}
	if uint32(b) <= 127 {
		goto bG
	}
	bN = 6
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>(uint(bN)%32)))+uint32(_consts[16]))))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(b&63|jh<<(uint(bN)%32))+uint32(_consts[17]))))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ji*bN)+uint32(_consts[18]))))
	if jj&2 != 0 {
		goto C
	}
R:
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	eh = jk - dO<<1
bH:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = eh - 2
	ei = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 226, ei, 1)
	a = m.M
	e = m.StepsLeft
	ag = ei
o:
	m.G0 = a4 + 16
	if ag == 0 {
		goto bI
	}
	bY = 1
	js = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = e - 1
	jt = Fn3360(m, l0, r+int32(uint32(j-q)>>(uint(bY)%32))-bY, i, js, bY, l1)
	a = m.M
	e = m.StepsLeft
	l = jt
	goto b
aV:
	dJ = 1
	a3 = r + int32(uint32(j-q)>>(uint(dJ)%32)) - dJ
	if uint32(j) < uint32(k) {
		goto bJ
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	ja = i9 | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(ja)
	g = 8
	h = a3
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	g = 8
	h = a3
	goto a
bJ:
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32((i5-48)&65535) <= 9 {
		goto bK
	}
	bB = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bB
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if base.B2i32(i7 != 46)|base.B2i32(uint32(k) <= uint32(bB)) != 0 {
		goto S
	}
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	if i8 != 46 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	g = 9
	h = a3
	goto a
bK:
	m.StepsLeft = e - 1
	i6 = Fn3357(m, l0, 46, a3, i, l1)
	a = m.M
	e = m.StepsLeft
	l = i6
	goto b
bC:
	dL = l0 - 172
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	dM = 1
	jd = jc | dM
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(jd)
	m.StepsLeft = e - 1
	Fn11114(m, l0, 227, 0, dM)
	a = m.M
	e = m.StepsLeft
	ag = 0
	goto o
C:
	eQ = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = eQ
	ag = eQ
	goto o
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ae
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if af&64512 == 55296 {
		goto bL
	}
	if 127 < uint32(af) {
		goto D
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[20]))))
	if jm != 0 {
		goto T
	}
U:
	eP = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 227, eP, 1)
	a = m.M
	e = m.StepsLeft
	ag = eP
	goto o
bD:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	ag = dN
	goto o
bE:
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	eh = jf
	goto bH
bF:
	if base.B2i32(uint32(b-69891) < 36)|base.B2i32(uint32(b-69840) < 25)|(base.B2i32(b == 69749)|base.B2i32(uint32(b-69763) < 45))|(base.B2i32(uint32(b-69745) < 2)|base.B2i32(uint32(b-69635) < 53)|(base.B2i32(uint32(b-69600) < 23)|base.B2i32(uint32(b-69552) < 21)))|(base.B2i32(uint32(b-69488) < 18)|base.B2i32(uint32(b-69424) < 22)|(base.B2i32(b == 69415)|base.B2i32(uint32(b-69376) < 29))|base.B2i32(uint32(b-69314) < 6)) != 0 {
		goto d
	}
	w = b & -2
	dP = 28
	if base.B2i32(w == 69296)|base.B2i32(uint32(b-69248) < 42)|(base.B2i32(uint32(b-68975) < 23)|base.B2i32(uint32(b-68938) < uint32(dP)))|(base.B2i32(uint32(b-68864) < 36)|base.B2i32(uint32(b&-65-68736) < 51)|(base.B2i32(uint32(b-68608) < 73)|base.B2i32(uint32(b-68480) < 18)))|(base.B2i32(uint32(b-68448) < 19)|base.B2i32(uint32(b-68416) < 22)|(base.B2i32(uint32(b-68352) < 54)|base.B2i32(uint32(b-68297) < uint32(dP)))) != 0 {
		goto d
	}
	a5 = b & -8
	bE = 29
	if base.B2i32(a5 == 68288)|base.B2i32(uint32(b-68224) < uint32(bE))|(base.B2i32(uint32(b-68192) < uint32(bE))|base.B2i32(uint32(b-68121) < uint32(bE)))|base.B2i32(uint32(b-68117) < 3) != 0 {
		goto d
	}
	E = b & -4
	bF = 26
	dQ = 22
	dR = 19
	dS = 23
	dT = 2
	dU = 6
	dV = 52
	dW = 7
	bG = 15
	dX = 11
	bH = 36
	dY = 30
	if base.B2i32(E == 68112)|base.B2i32(b == 68096)|(base.B2i32(w == 68030)|base.B2i32(uint32(b-67968) < 56))|(base.B2i32(uint32(b-67904) < uint32(bF))|base.B2i32(uint32(b-67872) < uint32(bF))|(base.B2i32(w == 67828)|base.B2i32(uint32(b-67840) < uint32(dQ))))|(base.B2i32(uint32(b-67808) < uint32(dR))|base.B2i32(uint32(b-67712) < 31)|(base.B2i32(uint32(b-67680) < uint32(dS))|base.B2i32(uint32(b-67647) < uint32(dS)))|(base.B2i32(b == 67644)|base.B2i32(uint32(b-67639) < uint32(dT))|(base.B2i32(b == 67592)|base.B2i32(uint32(b-67594) < 44))))|(base.B2i32(uint32(b-67584) < uint32(dU))|base.B2i32(uint32(b-67506) < 9)|(base.B2i32(uint32(b-67463) < 42)|base.B2i32(uint32(b-67456) < uint32(dU)))|(base.B2i32(a5 == 67424)|base.B2i32(uint32(b-67392) < uint32(dQ))|(base.B2i32(uint32(b-67072) < 311)|base.B2i32(uint32(b-67008) < uint32(dV))))|(base.B2i32(uint32(b-67003) < uint32(dT))|base.B2i32(uint32(b-66995) < uint32(dW))|(base.B2i32(uint32(b-66979) < uint32(bG))|base.B2i32(uint32(b-66967) < uint32(dX)))|(base.B2i32(w == 66964)|base.B2i32(uint32(b-66956) < uint32(dW))|(base.B2i32(uint32(b-66940) < uint32(bG))|base.B2i32(uint32(b-66928) < uint32(dX))))))|(base.B2i32(uint32(b-66864) < uint32(dV))|base.B2i32(uint32(b-66816) < 40)|(base.B2i32(uint32(b-66776) < uint32(bH))|base.B2i32(uint32(b-66736) < uint32(bH)))|(base.B2i32(uint32(b-66560) < 158)|base.B2i32(uint32(b-66513) < 5)|(base.B2i32(a5 == 66504)|base.B2i32(uint32(b-66464) < uint32(bH))))|(base.B2i32(uint32(b-66432) < uint32(dY))|base.B2i32(uint32(b-66384) < 38)|(base.B2i32(b&-32 == 66304)|base.B2i32(uint32(b-66349) < uint32(dY)))|(base.B2i32(uint32(b-66208) < 49)|base.B2i32(uint32(b-66176) < 29)|(base.B2i32(uint32(b-65856) < 53)|base.B2i32(uint32(b-65664) < 123))))|(base.B2i32(uint32(b-65616) < 14)|base.B2i32(uint32(b-65599) < uint32(bG))|(base.B2i32(w == 65596)|base.B2i32(uint32(b-65576) < uint32(dR)))|(base.B2i32(uint32(b-65536) < 12)|base.B2i32(uint32(b-65549) < uint32(bF))))) != 0 {
		goto d
	}
	switch b - 69956 {
	case 0, 3:
		goto h
	default:
	}
	if base.B2i32(uint32(b-70081) < 4)|base.B2i32(uint32(b-70019) < 48)|(base.B2i32(b == 70006)|base.B2i32(uint32(b-69968) < 35)) != 0 {
		goto d
	}
	switch b - 70106 {
	case 0, 2:
		goto h
	default:
	}
	dZ = 7
	d0 = 2
	if base.B2i32(w == 70450)|base.B2i32(uint32(b-70453) < 5)|(base.B2i32(uint32(b-70442) < uint32(dZ))|base.B2i32(uint32(b-70419) < 22))|(base.B2i32(uint32(b-70415) < uint32(d0))|base.B2i32(uint32(b-70405) < 8)|(base.B2i32(uint32(b-70320) < 47)|base.B2i32(uint32(b-70303) < 10)))|(base.B2i32(uint32(b-70287) < 15)|base.B2i32(uint32(b-70282) < 4)|(base.B2i32(b == 70280)|base.B2i32(uint32(b-70272) < uint32(dZ)))|(base.B2i32(uint32(b-70207) < uint32(d0))|base.B2i32(uint32(b-70144) < 18)|base.B2i32(uint32(b-70163) < 25))) != 0 {
		goto d
	}
	d1 = b - 70461
	if base.B2i32(d1 == 0)|base.B2i32(d1 == 19) != 0 {
		goto h
	}
	if base.B2i32(uint32(b-70493) < 5)|base.B2i32(uint32(b-70528) < 10) != 0 {
		goto d
	}
	switch b - 70539 {
	case 0, 3:
		goto h
	default:
	}
	if uint32(b-70544) < 38 {
		goto d
	}
	d2 = b - 70583
	d3 = 0
	d4 = 8
	d5 = 48
	if base.B2i32(base.B2i32(28 < uint32(d2))|base.B2i32(int32(1)<<(uint(d2)%32)&335544321 == d3) == d3)|base.B2i32(uint32(b-71960) < 24)|(base.B2i32(uint32(b-71957) < 2)|base.B2i32(uint32(b-71948) < uint32(d4)))|(base.B2i32(b == 71945)|base.B2i32(uint32(b-71935) < uint32(d4))|(base.B2i32(uint32(b-71840) < 64)|base.B2i32(uint32(b-71680) < 44)))|(base.B2i32(uint32(b-71488) < 7)|base.B2i32(uint32(b-71424) < 27)|(base.B2i32(b == 71352)|base.B2i32(uint32(b-71296) < 43))|(base.B2i32(b == 71236)|base.B2i32(uint32(b-71168) < uint32(d5))|(base.B2i32(E == 71128)|base.B2i32(uint32(b-71040) < 47))))|(base.B2i32(b == 70855)|base.B2i32(w == 70852)|(base.B2i32(uint32(b-70784) < uint32(d5))|base.B2i32(uint32(b-70751) < 3))|(base.B2i32(uint32(b-70656) < 53)|base.B2i32(uint32(b-70727) < 4))) != 0 {
		goto d
	}
	switch b - 71999 {
	case 0, 2:
		goto h
	default:
	}
	if base.B2i32(a5 == 72096)|base.B2i32(uint32(b-72106) < 39) != 0 {
		goto d
	}
	switch b - 72161 {
	case 0, 2:
		goto h
	case 1:
		goto V
	default:
	}
	if b != 72192 {
		goto V
	}
d:
	bM = 1
W:
	if bM != 0 {
		goto C
	}
	goto R
h:
	bM = 1
	goto W
V:
	aw = 2
	I = 7
	bI = 5
	d6 = 3
	S = 31
	ax = 30
	d7 = 28
	d8 = 44
	d9 = 45
	bJ = 6
	ea = 8
	J = 25
	bK = 4
	eb = 9
	bL = 13
	ec = 32
	ed = 19
	if base.B2i32(b == 72250)|base.B2i32(uint32(b-72203) < 40)|(base.B2i32(b == 72272)|base.B2i32(uint32(b-126497) < uint32(aw)))|(base.B2i32(E == 126464)|base.B2i32(uint32(b-126469) < 27)|(base.B2i32(b == 125259)|base.B2i32(uint32(b-125184) < 68)))|(base.B2i32(uint32(b-124928) < 197)|base.B2i32(uint32(b-124912) < 15)|(base.B2i32(E == 124904)|base.B2i32(uint32(b-124909) < uint32(aw)))|(base.B2i32(w == 124670)|base.B2i32(uint32(b-124896) < uint32(I))|(base.B2i32(uint32(b-124656) < uint32(bI))|base.B2i32(uint32(b-124647) < uint32(I)))))|(base.B2i32(w == 124644)|base.B2i32(uint32(b-124640) < uint32(d6))|(base.B2i32(b == 124400)|base.B2i32(uint32(b-124608) < uint32(S)))|(base.B2i32(uint32(b-124368) < uint32(ax))|base.B2i32(uint32(b-124112) < uint32(d7))|(base.B2i32(uint32(b-123584) < uint32(d8))|base.B2i32(uint32(b-123536) < uint32(ax))))|(base.B2i32(b == 123214)|base.B2i32(uint32(b-123191) < uint32(I))|(base.B2i32(uint32(b-123136) < uint32(d9))|base.B2i32(uint32(b-122928) < 62))|(base.B2i32(uint32(b-122661) < uint32(bJ))|base.B2i32(uint32(b-122624) < uint32(S))|(base.B2i32(uint32(b-120772) < uint32(ea))|base.B2i32(uint32(b-120746) < uint32(J))))))|(base.B2i32(uint32(b-120714) < uint32(S))|base.B2i32(uint32(b-120688) < uint32(J))|(base.B2i32(uint32(b-120656) < uint32(S))|base.B2i32(uint32(b-120630) < uint32(J)))|(base.B2i32(uint32(b-120598) < uint32(S))|base.B2i32(uint32(b-120572) < uint32(J))|(base.B2i32(uint32(b-120540) < uint32(S))|base.B2i32(uint32(b-120514) < uint32(J))))|(base.B2i32(uint32(b-120488) < uint32(J))|base.B2i32(uint32(b-120146) < 340)|(base.B2i32(b == 120134)|base.B2i32(uint32(b-120138) < uint32(I)))|(base.B2i32(uint32(b-120128) < uint32(bI))|base.B2i32(uint32(b-120123) < uint32(bK))|(base.B2i32(uint32(b-120094) < uint32(d7))|base.B2i32(uint32(b-120086) < uint32(I)))))|(base.B2i32(uint32(b-120077) < uint32(ea))|base.B2i32(uint32(b-120071) < uint32(bK))|(base.B2i32(uint32(b-120005) < 65)|base.B2i32(uint32(b-119997) < uint32(I)))|(base.B2i32(b == 119995)|base.B2i32(uint32(b-119982) < 12)|(base.B2i32(uint32(b-119977) < uint32(bK))|base.B2i32(uint32(b-119973) < uint32(aw))))|(base.B2i32(b == 119970)|base.B2i32(w == 119966)|(base.B2i32(uint32(b-119894) < 71)|base.B2i32(uint32(b-119808) < 85))|(base.B2i32(uint32(b-113808) < 10)|base.B2i32(uint32(b-113792) < uint32(eb))|(base.B2i32(uint32(b-113776) < uint32(bL))|base.B2i32(uint32(b-113664) < 107))))))|(base.B2i32(E == 110948)|base.B2i32(uint32(b-110960) < 396)|(base.B2i32(b == 110933)|base.B2i32(uint32(b-110928) < uint32(d6)))|(base.B2i32(b == 110898)|base.B2i32(uint32(b-110592) < 291)|(base.B2i32(uint32(b-110589) < uint32(aw))|base.B2i32(uint32(b-110581) < uint32(I))))|(base.B2i32(E == 110576)|base.B2i32(uint32(b-101760) < 115)|(base.B2i32(uint32(b-101631) < uint32(ec))|base.B2i32(uint32(b-94208) < 7382))|(base.B2i32(b == 94179)|base.B2i32(uint32(b-94194) < uint32(bI))|(base.B2i32(w == 94176)|base.B2i32(uint32(b-94099) < uint32(bL)))))|(base.B2i32(b == 94032)|base.B2i32(uint32(b-93952) < 75)|(base.B2i32(uint32(b-93883) < uint32(J))|base.B2i32(uint32(b-93856) < uint32(J)))|(base.B2i32(b&-64 == 93760)|base.B2i32(uint32(b-93504) < uint32(d9))|(base.B2i32(uint32(b-93053) < uint32(ed))|base.B2i32(uint32(b-93027) < 21)))|(base.B2i32(E == 92992)|base.B2i32(uint32(b-92928) < 48)|(base.B2i32(uint32(b-92880) < uint32(ax))|base.B2i32(uint32(b-92784) < 79))|(base.B2i32(uint32(b-92736) < uint32(S))|base.B2i32(uint32(b-92160) < 569)|(base.B2i32(uint32(b-90368) < uint32(ax))|base.B2i32(uint32(b-82944) < 583)))))|(base.B2i32(uint32(b-78944) < 3995)|base.B2i32(uint32(b-78913) < uint32(bJ))|(base.B2i32(uint32(b-77824) < 1072)|base.B2i32(uint32(b-77712) < 97))|(base.B2i32(uint32(b-74880) < 196)|base.B2i32(uint32(b-74752) < 111)|(base.B2i32(b == 73648)|base.B2i32(uint32(b-73728) < 922)))|(base.B2i32(uint32(b-73490) < 34)|base.B2i32(uint32(b-73476) < uint32(bL))|(base.B2i32(b == 73474)|base.B2i32(uint32(b-73440) < uint32(ed)))|(base.B2i32(b == 73112)|base.B2i32(uint32(b-73136) < uint32(d8))|(base.B2i32(uint32(b-73066) < uint32(ec))|base.B2i32(uint32(b-73063) < uint32(aw)))))|(base.B2i32(b == 73030)|base.B2i32(uint32(b-73056) < uint32(bJ))|(base.B2i32(w == 72968)|base.B2i32(uint32(b-72971) < 38))|(base.B2i32(uint32(b-72960) < uint32(I))|base.B2i32(uint32(b-72818) < uint32(ax))|(base.B2i32(b == 72768)|base.B2i32(uint32(b-72714) < 37)))|(base.B2i32(uint32(b-72704) < uint32(eb))|base.B2i32(uint32(b-72640) < 33)|(base.B2i32(b == 72349)|base.B2i32(uint32(b-72368) < 73))|base.B2i32(uint32(b-72284) < 46))))) != 0 {
		goto d
	}
	switch b - 126500 {
	case 0, 3:
		goto h
	default:
	}
	if base.B2i32(E == 126516)|base.B2i32(uint32(b-126505) < 10) != 0 {
		goto d
	}
	ee = b - 126521
	if base.B2i32(uint32(ee) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(ee))%64)))&1) != 0 {
		goto h
	}
	ef = 17
	eg = 4
	if base.B2i32(uint32(b-196608) < 4939)|base.B2i32(uint32(b-194560) < 542)|(base.B2i32(uint32(b-191472) < 622)|base.B2i32(uint32(b-183984) < 7473))|(base.B2i32(uint32(b-178208) < 5774)|base.B2i32(uint32(b-173824) < 4382)|(base.B2i32(uint32(b-131072) < 42720)|base.B2i32(uint32(b-126635) < uint32(ef))))|(base.B2i32(uint32(b-126629) < 5)|base.B2i32(uint32(b-126625) < 3)|(base.B2i32(uint32(b-126603) < uint32(ef))|base.B2i32(uint32(b-126592) < 10))|(base.B2i32(b == 126590)|base.B2i32(uint32(b-126585) < uint32(eg))|(base.B2i32(E == 126580)|base.B2i32(uint32(b-126572) < 7))))|(base.B2i32(b == 126564)|base.B2i32(uint32(b-126567) < uint32(eg))) != 0 {
		goto d
	}
	if uint32(b-126561) < 2 {
		goto h
	}
	bM = base.B2i32(uint32(b-201552) < 8490)
	goto W
bG:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))))
	if jg == 0 {
		goto R
	}
	goto C
X:
	eO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = eM + eN<<(uint(eO)%32)
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	ag = eO
	goto o
T:
	eM = ae
	eN = 1
	goto X
D:
	bX = 6
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(bX)%32)))+uint32(_consts[16]))))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(af&63|jn<<(uint(bX)%32))+uint32(_consts[17]))))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(jo*bX)+uint32(_consts[18]))))
	if jp&2 == 0 {
		goto U
	}
	goto T
bL:
	if uint32(dK) <= uint32(bC) {
		goto D
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	if ej&64512 != 56320 {
		goto D
	}
	d = af<<10 + ej - 56613888
	if base.B2i32(uint32(d-69891) < 36)|base.B2i32(uint32(d-69840) < 25)|(base.B2i32(d == 69749)|base.B2i32(uint32(d-69763) < 45))|(base.B2i32(uint32(d-69745) < 2)|base.B2i32(uint32(d-69635) < 53)|(base.B2i32(uint32(d-69600) < 23)|base.B2i32(uint32(d-69552) < 21)))|(base.B2i32(uint32(d-69488) < 18)|base.B2i32(uint32(d-69424) < 22)|(base.B2i32(d == 69415)|base.B2i32(uint32(d-69376) < 29))|base.B2i32(uint32(d-69314) < 6)) != 0 {
		goto e
	}
	x = d & -2
	ek = 28
	if base.B2i32(x == 69296)|base.B2i32(uint32(d-69248) < 42)|(base.B2i32(uint32(d-68975) < 23)|base.B2i32(uint32(d-68938) < uint32(ek)))|(base.B2i32(uint32(d-68864) < 36)|base.B2i32(uint32(d&-65-68736) < 51)|(base.B2i32(uint32(d-68608) < 73)|base.B2i32(uint32(d-68480) < 18)))|(base.B2i32(uint32(d-68448) < 19)|base.B2i32(uint32(d-68416) < 22)|(base.B2i32(uint32(d-68352) < 54)|base.B2i32(uint32(d-68297) < uint32(ek)))) != 0 {
		goto e
	}
	a6 = d & -8
	bO = 29
	if base.B2i32(a6 == 68288)|base.B2i32(uint32(d-68224) < uint32(bO))|(base.B2i32(uint32(d-68192) < uint32(bO))|base.B2i32(uint32(d-68121) < uint32(bO)))|base.B2i32(uint32(d-68117) < 3) != 0 {
		goto e
	}
	F = d & -4
	bP = 26
	el = 22
	em = 19
	en = 23
	eo = 2
	ep = 6
	eq = 52
	er = 7
	bQ = 15
	es = 11
	bR = 36
	et = 30
	if base.B2i32(F == 68112)|base.B2i32(d == 68096)|(base.B2i32(x == 68030)|base.B2i32(uint32(d-67968) < 56))|(base.B2i32(uint32(d-67904) < uint32(bP))|base.B2i32(uint32(d-67872) < uint32(bP))|(base.B2i32(x == 67828)|base.B2i32(uint32(d-67840) < uint32(el))))|(base.B2i32(uint32(d-67808) < uint32(em))|base.B2i32(uint32(d-67712) < 31)|(base.B2i32(uint32(d-67680) < uint32(en))|base.B2i32(uint32(d-67647) < uint32(en)))|(base.B2i32(d == 67644)|base.B2i32(uint32(d-67639) < uint32(eo))|(base.B2i32(d == 67592)|base.B2i32(uint32(d-67594) < 44))))|(base.B2i32(uint32(d-67584) < uint32(ep))|base.B2i32(uint32(d-67506) < 9)|(base.B2i32(uint32(d-67463) < 42)|base.B2i32(uint32(d-67456) < uint32(ep)))|(base.B2i32(a6 == 67424)|base.B2i32(uint32(d-67392) < uint32(el))|(base.B2i32(uint32(d-67072) < 311)|base.B2i32(uint32(d-67008) < uint32(eq))))|(base.B2i32(uint32(d-67003) < uint32(eo))|base.B2i32(uint32(d-66995) < uint32(er))|(base.B2i32(uint32(d-66979) < uint32(bQ))|base.B2i32(uint32(d-66967) < uint32(es)))|(base.B2i32(x == 66964)|base.B2i32(uint32(d-66956) < uint32(er))|(base.B2i32(uint32(d-66940) < uint32(bQ))|base.B2i32(uint32(d-66928) < uint32(es))))))|(base.B2i32(uint32(d-66864) < uint32(eq))|base.B2i32(uint32(d-66816) < 40)|(base.B2i32(uint32(d-66776) < uint32(bR))|base.B2i32(uint32(d-66736) < uint32(bR)))|(base.B2i32(uint32(d-66560) < 158)|base.B2i32(uint32(d-66513) < 5)|(base.B2i32(a6 == 66504)|base.B2i32(uint32(d-66464) < uint32(bR))))|(base.B2i32(uint32(d-66432) < uint32(et))|base.B2i32(uint32(d-66384) < 38)|(base.B2i32(d&-32 == 66304)|base.B2i32(uint32(d-66349) < uint32(et)))|(base.B2i32(uint32(d-66208) < 49)|base.B2i32(uint32(d-66176) < 29)|(base.B2i32(uint32(d-65856) < 53)|base.B2i32(uint32(d-65664) < 123))))|(base.B2i32(uint32(d-65616) < 14)|base.B2i32(uint32(d-65599) < uint32(bQ))|(base.B2i32(x == 65596)|base.B2i32(uint32(d-65576) < uint32(em)))|(base.B2i32(uint32(d-65536) < 12)|base.B2i32(uint32(d-65549) < uint32(bP))))) != 0 {
		goto e
	}
	switch d - 69956 {
	case 0, 3:
		goto i
	default:
	}
	if base.B2i32(uint32(d-70081) < 4)|base.B2i32(uint32(d-70019) < 48)|(base.B2i32(d == 70006)|base.B2i32(uint32(d-69968) < 35)) != 0 {
		goto e
	}
	switch d - 70106 {
	case 0, 2:
		goto i
	default:
	}
	eu = 7
	ev = 2
	if base.B2i32(x == 70450)|base.B2i32(uint32(d-70453) < 5)|(base.B2i32(uint32(d-70442) < uint32(eu))|base.B2i32(uint32(d-70419) < 22))|(base.B2i32(uint32(d-70415) < uint32(ev))|base.B2i32(uint32(d-70405) < 8)|(base.B2i32(uint32(d-70320) < 47)|base.B2i32(uint32(d-70303) < 10)))|(base.B2i32(uint32(d-70287) < 15)|base.B2i32(uint32(d-70282) < 4)|(base.B2i32(d == 70280)|base.B2i32(uint32(d-70272) < uint32(eu)))|(base.B2i32(uint32(d-70207) < uint32(ev))|base.B2i32(uint32(d-70144) < 18)|base.B2i32(uint32(d-70163) < 25))) != 0 {
		goto e
	}
	ew = d - 70461
	if base.B2i32(ew == 0)|base.B2i32(ew == 19) != 0 {
		goto i
	}
	if base.B2i32(uint32(d-70493) < 5)|base.B2i32(uint32(d-70528) < 10) != 0 {
		goto e
	}
	switch d - 70539 {
	case 0, 3:
		goto i
	default:
	}
	if uint32(d-70544) < 38 {
		goto e
	}
	ex = d - 70583
	ey = 0
	ez = 8
	eA = 48
	if base.B2i32(base.B2i32(28 < uint32(ex))|base.B2i32(int32(1)<<(uint(ex)%32)&335544321 == ey) == ey)|base.B2i32(uint32(d-71960) < 24)|(base.B2i32(uint32(d-71957) < 2)|base.B2i32(uint32(d-71948) < uint32(ez)))|(base.B2i32(d == 71945)|base.B2i32(uint32(d-71935) < uint32(ez))|(base.B2i32(uint32(d-71840) < 64)|base.B2i32(uint32(d-71680) < 44)))|(base.B2i32(uint32(d-71488) < 7)|base.B2i32(uint32(d-71424) < 27)|(base.B2i32(d == 71352)|base.B2i32(uint32(d-71296) < 43))|(base.B2i32(d == 71236)|base.B2i32(uint32(d-71168) < uint32(eA))|(base.B2i32(F == 71128)|base.B2i32(uint32(d-71040) < 47))))|(base.B2i32(d == 70855)|base.B2i32(x == 70852)|(base.B2i32(uint32(d-70784) < uint32(eA))|base.B2i32(uint32(d-70751) < 3))|(base.B2i32(uint32(d-70656) < 53)|base.B2i32(uint32(d-70727) < 4))) != 0 {
		goto e
	}
	switch d - 71999 {
	case 0, 2:
		goto i
	default:
	}
	if base.B2i32(a6 == 72096)|base.B2i32(uint32(d-72106) < 39) != 0 {
		goto e
	}
	switch d - 72161 {
	case 0, 2:
		goto i
	case 1:
		goto Y
	default:
	}
	if d != 72192 {
		goto Y
	}
e:
	bW = 1
Z:
	if bW == 0 {
		goto U
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	eM = jl
	eN = 2
	goto X
i:
	bW = 1
	goto Z
Y:
	ay = 2
	K = 7
	bS = 5
	eB = 3
	T = 31
	az = 30
	eC = 28
	eD = 44
	eE = 45
	bT = 6
	eF = 8
	L = 25
	bU = 4
	eG = 9
	bV = 13
	eH = 32
	eI = 19
	if base.B2i32(d == 72250)|base.B2i32(uint32(d-72203) < 40)|(base.B2i32(d == 72272)|base.B2i32(uint32(d-126497) < uint32(ay)))|(base.B2i32(F == 126464)|base.B2i32(uint32(d-126469) < 27)|(base.B2i32(d == 125259)|base.B2i32(uint32(d-125184) < 68)))|(base.B2i32(uint32(d-124928) < 197)|base.B2i32(uint32(d-124912) < 15)|(base.B2i32(F == 124904)|base.B2i32(uint32(d-124909) < uint32(ay)))|(base.B2i32(x == 124670)|base.B2i32(uint32(d-124896) < uint32(K))|(base.B2i32(uint32(d-124656) < uint32(bS))|base.B2i32(uint32(d-124647) < uint32(K)))))|(base.B2i32(x == 124644)|base.B2i32(uint32(d-124640) < uint32(eB))|(base.B2i32(d == 124400)|base.B2i32(uint32(d-124608) < uint32(T)))|(base.B2i32(uint32(d-124368) < uint32(az))|base.B2i32(uint32(d-124112) < uint32(eC))|(base.B2i32(uint32(d-123584) < uint32(eD))|base.B2i32(uint32(d-123536) < uint32(az))))|(base.B2i32(d == 123214)|base.B2i32(uint32(d-123191) < uint32(K))|(base.B2i32(uint32(d-123136) < uint32(eE))|base.B2i32(uint32(d-122928) < 62))|(base.B2i32(uint32(d-122661) < uint32(bT))|base.B2i32(uint32(d-122624) < uint32(T))|(base.B2i32(uint32(d-120772) < uint32(eF))|base.B2i32(uint32(d-120746) < uint32(L))))))|(base.B2i32(uint32(d-120714) < uint32(T))|base.B2i32(uint32(d-120688) < uint32(L))|(base.B2i32(uint32(d-120656) < uint32(T))|base.B2i32(uint32(d-120630) < uint32(L)))|(base.B2i32(uint32(d-120598) < uint32(T))|base.B2i32(uint32(d-120572) < uint32(L))|(base.B2i32(uint32(d-120540) < uint32(T))|base.B2i32(uint32(d-120514) < uint32(L))))|(base.B2i32(uint32(d-120488) < uint32(L))|base.B2i32(uint32(d-120146) < 340)|(base.B2i32(d == 120134)|base.B2i32(uint32(d-120138) < uint32(K)))|(base.B2i32(uint32(d-120128) < uint32(bS))|base.B2i32(uint32(d-120123) < uint32(bU))|(base.B2i32(uint32(d-120094) < uint32(eC))|base.B2i32(uint32(d-120086) < uint32(K)))))|(base.B2i32(uint32(d-120077) < uint32(eF))|base.B2i32(uint32(d-120071) < uint32(bU))|(base.B2i32(uint32(d-120005) < 65)|base.B2i32(uint32(d-119997) < uint32(K)))|(base.B2i32(d == 119995)|base.B2i32(uint32(d-119982) < 12)|(base.B2i32(uint32(d-119977) < uint32(bU))|base.B2i32(uint32(d-119973) < uint32(ay))))|(base.B2i32(d == 119970)|base.B2i32(x == 119966)|(base.B2i32(uint32(d-119894) < 71)|base.B2i32(uint32(d-119808) < 85))|(base.B2i32(uint32(d-113808) < 10)|base.B2i32(uint32(d-113792) < uint32(eG))|(base.B2i32(uint32(d-113776) < uint32(bV))|base.B2i32(uint32(d-113664) < 107))))))|(base.B2i32(F == 110948)|base.B2i32(uint32(d-110960) < 396)|(base.B2i32(d == 110933)|base.B2i32(uint32(d-110928) < uint32(eB)))|(base.B2i32(d == 110898)|base.B2i32(uint32(d-110592) < 291)|(base.B2i32(uint32(d-110589) < uint32(ay))|base.B2i32(uint32(d-110581) < uint32(K))))|(base.B2i32(F == 110576)|base.B2i32(uint32(d-101760) < 115)|(base.B2i32(uint32(d-101631) < uint32(eH))|base.B2i32(uint32(d-94208) < 7382))|(base.B2i32(d == 94179)|base.B2i32(uint32(d-94194) < uint32(bS))|(base.B2i32(x == 94176)|base.B2i32(uint32(d-94099) < uint32(bV)))))|(base.B2i32(d == 94032)|base.B2i32(uint32(d-93952) < 75)|(base.B2i32(uint32(d-93883) < uint32(L))|base.B2i32(uint32(d-93856) < uint32(L)))|(base.B2i32(d&-64 == 93760)|base.B2i32(uint32(d-93504) < uint32(eE))|(base.B2i32(uint32(d-93053) < uint32(eI))|base.B2i32(uint32(d-93027) < 21)))|(base.B2i32(F == 92992)|base.B2i32(uint32(d-92928) < 48)|(base.B2i32(uint32(d-92880) < uint32(az))|base.B2i32(uint32(d-92784) < 79))|(base.B2i32(uint32(d-92736) < uint32(T))|base.B2i32(uint32(d-92160) < 569)|(base.B2i32(uint32(d-90368) < uint32(az))|base.B2i32(uint32(d-82944) < 583)))))|(base.B2i32(uint32(d-78944) < 3995)|base.B2i32(uint32(d-78913) < uint32(bT))|(base.B2i32(uint32(d-77824) < 1072)|base.B2i32(uint32(d-77712) < 97))|(base.B2i32(uint32(d-74880) < 196)|base.B2i32(uint32(d-74752) < 111)|(base.B2i32(d == 73648)|base.B2i32(uint32(d-73728) < 922)))|(base.B2i32(uint32(d-73490) < 34)|base.B2i32(uint32(d-73476) < uint32(bV))|(base.B2i32(d == 73474)|base.B2i32(uint32(d-73440) < uint32(eI)))|(base.B2i32(d == 73112)|base.B2i32(uint32(d-73136) < uint32(eD))|(base.B2i32(uint32(d-73066) < uint32(eH))|base.B2i32(uint32(d-73063) < uint32(ay)))))|(base.B2i32(d == 73030)|base.B2i32(uint32(d-73056) < uint32(bT))|(base.B2i32(x == 72968)|base.B2i32(uint32(d-72971) < 38))|(base.B2i32(uint32(d-72960) < uint32(K))|base.B2i32(uint32(d-72818) < uint32(az))|(base.B2i32(d == 72768)|base.B2i32(uint32(d-72714) < 37)))|(base.B2i32(uint32(d-72704) < uint32(eG))|base.B2i32(uint32(d-72640) < 33)|(base.B2i32(d == 72349)|base.B2i32(uint32(d-72368) < 73))|base.B2i32(uint32(d-72284) < 46))))) != 0 {
		goto e
	}
	switch d - 126500 {
	case 0, 3:
		goto i
	default:
	}
	if base.B2i32(F == 126516)|base.B2i32(uint32(d-126505) < 10) != 0 {
		goto e
	}
	eJ = d - 126521
	if base.B2i32(uint32(eJ) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(eJ))%64)))&1) != 0 {
		goto i
	}
	eK = 17
	eL = 4
	if base.B2i32(uint32(d-196608) < 4939)|base.B2i32(uint32(d-194560) < 542)|(base.B2i32(uint32(d-191472) < 622)|base.B2i32(uint32(d-183984) < 7473))|(base.B2i32(uint32(d-178208) < 5774)|base.B2i32(uint32(d-173824) < 4382)|(base.B2i32(uint32(d-131072) < 42720)|base.B2i32(uint32(d-126635) < uint32(eK))))|(base.B2i32(uint32(d-126629) < 5)|base.B2i32(uint32(d-126625) < 3)|(base.B2i32(uint32(d-126603) < uint32(eK))|base.B2i32(uint32(d-126592) < 10))|(base.B2i32(d == 126590)|base.B2i32(uint32(d-126585) < uint32(eL))|(base.B2i32(F == 126580)|base.B2i32(uint32(d-126572) < 7))))|(base.B2i32(d == 126564)|base.B2i32(uint32(d-126567) < uint32(eL))) != 0 {
		goto e
	}
	if uint32(d-126561) < 2 {
		goto i
	}
	bW = base.B2i32(uint32(d-201552) < 8490)
	goto Z
bI:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	jr = jq | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(jr)
	l = 0
	goto b
bB:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 109
	h = ah
	goto a
bA:
	bZ = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bZ
	eT = 86
	if uint32(k) <= uint32(bZ) {
		g = eT
		h = ah
		goto a
	}
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(bZ))))
	if jv != 61 {
		g = eT
		h = ah
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	g = 85
	h = ah
	goto a
bM:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 111
	h = a7
	goto a
bz:
	if eW == 18 {
		goto bM
	}
	g = eV
	h = a7
	goto a
bv:
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	fp = jx
	goto by
bw:
	if base.B2i32(uint32(c-69891) < 36)|base.B2i32(uint32(c-69840) < 25)|(base.B2i32(c == 69749)|base.B2i32(uint32(c-69763) < 45))|(base.B2i32(uint32(c-69745) < 2)|base.B2i32(uint32(c-69635) < 53)|(base.B2i32(uint32(c-69600) < 23)|base.B2i32(uint32(c-69552) < 21)))|(base.B2i32(uint32(c-69488) < 18)|base.B2i32(uint32(c-69424) < 22)|(base.B2i32(c == 69415)|base.B2i32(uint32(c-69376) < 29))|base.B2i32(uint32(c-69314) < 6)) != 0 {
		goto f
	}
	y = c & -2
	eX = 28
	if base.B2i32(y == 69296)|base.B2i32(uint32(c-69248) < 42)|(base.B2i32(uint32(c-68975) < 23)|base.B2i32(uint32(c-68938) < uint32(eX)))|(base.B2i32(uint32(c-68864) < 36)|base.B2i32(uint32(c&-65-68736) < 51)|(base.B2i32(uint32(c-68608) < 73)|base.B2i32(uint32(c-68480) < 18)))|(base.B2i32(uint32(c-68448) < 19)|base.B2i32(uint32(c-68416) < 22)|(base.B2i32(uint32(c-68352) < 54)|base.B2i32(uint32(c-68297) < uint32(eX)))) != 0 {
		goto f
	}
	a8 = c & -8
	b1 = 29
	if base.B2i32(a8 == 68288)|base.B2i32(uint32(c-68224) < uint32(b1))|(base.B2i32(uint32(c-68192) < uint32(b1))|base.B2i32(uint32(c-68121) < uint32(b1)))|base.B2i32(uint32(c-68117) < 3) != 0 {
		goto f
	}
	G = c & -4
	b2 = 26
	eY = 22
	eZ = 19
	e0 = 23
	e1 = 2
	e2 = 6
	e3 = 52
	e4 = 7
	b3 = 15
	e5 = 11
	b4 = 36
	e6 = 30
	if base.B2i32(G == 68112)|base.B2i32(c == 68096)|(base.B2i32(y == 68030)|base.B2i32(uint32(c-67968) < 56))|(base.B2i32(uint32(c-67904) < uint32(b2))|base.B2i32(uint32(c-67872) < uint32(b2))|(base.B2i32(y == 67828)|base.B2i32(uint32(c-67840) < uint32(eY))))|(base.B2i32(uint32(c-67808) < uint32(eZ))|base.B2i32(uint32(c-67712) < 31)|(base.B2i32(uint32(c-67680) < uint32(e0))|base.B2i32(uint32(c-67647) < uint32(e0)))|(base.B2i32(c == 67644)|base.B2i32(uint32(c-67639) < uint32(e1))|(base.B2i32(c == 67592)|base.B2i32(uint32(c-67594) < 44))))|(base.B2i32(uint32(c-67584) < uint32(e2))|base.B2i32(uint32(c-67506) < 9)|(base.B2i32(uint32(c-67463) < 42)|base.B2i32(uint32(c-67456) < uint32(e2)))|(base.B2i32(a8 == 67424)|base.B2i32(uint32(c-67392) < uint32(eY))|(base.B2i32(uint32(c-67072) < 311)|base.B2i32(uint32(c-67008) < uint32(e3))))|(base.B2i32(uint32(c-67003) < uint32(e1))|base.B2i32(uint32(c-66995) < uint32(e4))|(base.B2i32(uint32(c-66979) < uint32(b3))|base.B2i32(uint32(c-66967) < uint32(e5)))|(base.B2i32(y == 66964)|base.B2i32(uint32(c-66956) < uint32(e4))|(base.B2i32(uint32(c-66940) < uint32(b3))|base.B2i32(uint32(c-66928) < uint32(e5))))))|(base.B2i32(uint32(c-66864) < uint32(e3))|base.B2i32(uint32(c-66816) < 40)|(base.B2i32(uint32(c-66776) < uint32(b4))|base.B2i32(uint32(c-66736) < uint32(b4)))|(base.B2i32(uint32(c-66560) < 158)|base.B2i32(uint32(c-66513) < 5)|(base.B2i32(a8 == 66504)|base.B2i32(uint32(c-66464) < uint32(b4))))|(base.B2i32(uint32(c-66432) < uint32(e6))|base.B2i32(uint32(c-66384) < 38)|(base.B2i32(c&-32 == 66304)|base.B2i32(uint32(c-66349) < uint32(e6)))|(base.B2i32(uint32(c-66208) < 49)|base.B2i32(uint32(c-66176) < 29)|(base.B2i32(uint32(c-65856) < 53)|base.B2i32(uint32(c-65664) < 123))))|(base.B2i32(uint32(c-65616) < 14)|base.B2i32(uint32(c-65599) < uint32(b3))|(base.B2i32(y == 65596)|base.B2i32(uint32(c-65576) < uint32(eZ)))|(base.B2i32(uint32(c-65536) < 12)|base.B2i32(uint32(c-65549) < uint32(b2))))) != 0 {
		goto f
	}
	switch c - 69956 {
	case 0, 3:
		goto j
	default:
	}
	if base.B2i32(uint32(c-70081) < 4)|base.B2i32(uint32(c-70019) < 48)|(base.B2i32(c == 70006)|base.B2i32(uint32(c-69968) < 35)) != 0 {
		goto f
	}
	switch c - 70106 {
	case 0, 2:
		goto j
	default:
	}
	e7 = 7
	e8 = 2
	if base.B2i32(y == 70450)|base.B2i32(uint32(c-70453) < 5)|(base.B2i32(uint32(c-70442) < uint32(e7))|base.B2i32(uint32(c-70419) < 22))|(base.B2i32(uint32(c-70415) < uint32(e8))|base.B2i32(uint32(c-70405) < 8)|(base.B2i32(uint32(c-70320) < 47)|base.B2i32(uint32(c-70303) < 10)))|(base.B2i32(uint32(c-70287) < 15)|base.B2i32(uint32(c-70282) < 4)|(base.B2i32(c == 70280)|base.B2i32(uint32(c-70272) < uint32(e7)))|(base.B2i32(uint32(c-70207) < uint32(e8))|base.B2i32(uint32(c-70144) < 18)|base.B2i32(uint32(c-70163) < 25))) != 0 {
		goto f
	}
	e9 = c - 70461
	if base.B2i32(e9 == 0)|base.B2i32(e9 == 19) != 0 {
		goto j
	}
	if base.B2i32(uint32(c-70493) < 5)|base.B2i32(uint32(c-70528) < 10) != 0 {
		goto f
	}
	switch c - 70539 {
	case 0, 3:
		goto j
	default:
	}
	if uint32(c-70544) < 38 {
		goto f
	}
	fa = c - 70583
	fb = 0
	fc = 8
	fd = 48
	if base.B2i32(base.B2i32(28 < uint32(fa))|base.B2i32(int32(1)<<(uint(fa)%32)&335544321 == fb) == fb)|base.B2i32(uint32(c-71960) < 24)|(base.B2i32(uint32(c-71957) < 2)|base.B2i32(uint32(c-71948) < uint32(fc)))|(base.B2i32(c == 71945)|base.B2i32(uint32(c-71935) < uint32(fc))|(base.B2i32(uint32(c-71840) < 64)|base.B2i32(uint32(c-71680) < 44)))|(base.B2i32(uint32(c-71488) < 7)|base.B2i32(uint32(c-71424) < 27)|(base.B2i32(c == 71352)|base.B2i32(uint32(c-71296) < 43))|(base.B2i32(c == 71236)|base.B2i32(uint32(c-71168) < uint32(fd))|(base.B2i32(G == 71128)|base.B2i32(uint32(c-71040) < 47))))|(base.B2i32(c == 70855)|base.B2i32(y == 70852)|(base.B2i32(uint32(c-70784) < uint32(fd))|base.B2i32(uint32(c-70751) < 3))|(base.B2i32(uint32(c-70656) < 53)|base.B2i32(uint32(c-70727) < 4))) != 0 {
		goto f
	}
	switch c - 71999 {
	case 0, 2:
		goto j
	default:
	}
	if base.B2i32(a8 == 72096)|base.B2i32(uint32(c-72106) < 39) != 0 {
		goto f
	}
	switch c - 72161 {
	case 0, 2:
		goto j
	case 1:
		goto aa
	default:
	}
	if c != 72192 {
		goto aa
	}
f:
	b9 = 1
ab:
	if b9 != 0 {
		goto y
	}
	goto P
j:
	b9 = 1
	goto ab
aa:
	aA = 2
	N = 7
	b5 = 5
	fe = 3
	U = 31
	aB = 30
	ff = 28
	fg = 44
	fh = 45
	b6 = 6
	fi = 8
	O = 25
	b7 = 4
	fj = 9
	b8 = 13
	fk = 32
	fl = 19
	if base.B2i32(c == 72250)|base.B2i32(uint32(c-72203) < 40)|(base.B2i32(c == 72272)|base.B2i32(uint32(c-126497) < uint32(aA)))|(base.B2i32(G == 126464)|base.B2i32(uint32(c-126469) < 27)|(base.B2i32(c == 125259)|base.B2i32(uint32(c-125184) < 68)))|(base.B2i32(uint32(c-124928) < 197)|base.B2i32(uint32(c-124912) < 15)|(base.B2i32(G == 124904)|base.B2i32(uint32(c-124909) < uint32(aA)))|(base.B2i32(y == 124670)|base.B2i32(uint32(c-124896) < uint32(N))|(base.B2i32(uint32(c-124656) < uint32(b5))|base.B2i32(uint32(c-124647) < uint32(N)))))|(base.B2i32(y == 124644)|base.B2i32(uint32(c-124640) < uint32(fe))|(base.B2i32(c == 124400)|base.B2i32(uint32(c-124608) < uint32(U)))|(base.B2i32(uint32(c-124368) < uint32(aB))|base.B2i32(uint32(c-124112) < uint32(ff))|(base.B2i32(uint32(c-123584) < uint32(fg))|base.B2i32(uint32(c-123536) < uint32(aB))))|(base.B2i32(c == 123214)|base.B2i32(uint32(c-123191) < uint32(N))|(base.B2i32(uint32(c-123136) < uint32(fh))|base.B2i32(uint32(c-122928) < 62))|(base.B2i32(uint32(c-122661) < uint32(b6))|base.B2i32(uint32(c-122624) < uint32(U))|(base.B2i32(uint32(c-120772) < uint32(fi))|base.B2i32(uint32(c-120746) < uint32(O))))))|(base.B2i32(uint32(c-120714) < uint32(U))|base.B2i32(uint32(c-120688) < uint32(O))|(base.B2i32(uint32(c-120656) < uint32(U))|base.B2i32(uint32(c-120630) < uint32(O)))|(base.B2i32(uint32(c-120598) < uint32(U))|base.B2i32(uint32(c-120572) < uint32(O))|(base.B2i32(uint32(c-120540) < uint32(U))|base.B2i32(uint32(c-120514) < uint32(O))))|(base.B2i32(uint32(c-120488) < uint32(O))|base.B2i32(uint32(c-120146) < 340)|(base.B2i32(c == 120134)|base.B2i32(uint32(c-120138) < uint32(N)))|(base.B2i32(uint32(c-120128) < uint32(b5))|base.B2i32(uint32(c-120123) < uint32(b7))|(base.B2i32(uint32(c-120094) < uint32(ff))|base.B2i32(uint32(c-120086) < uint32(N)))))|(base.B2i32(uint32(c-120077) < uint32(fi))|base.B2i32(uint32(c-120071) < uint32(b7))|(base.B2i32(uint32(c-120005) < 65)|base.B2i32(uint32(c-119997) < uint32(N)))|(base.B2i32(c == 119995)|base.B2i32(uint32(c-119982) < 12)|(base.B2i32(uint32(c-119977) < uint32(b7))|base.B2i32(uint32(c-119973) < uint32(aA))))|(base.B2i32(c == 119970)|base.B2i32(y == 119966)|(base.B2i32(uint32(c-119894) < 71)|base.B2i32(uint32(c-119808) < 85))|(base.B2i32(uint32(c-113808) < 10)|base.B2i32(uint32(c-113792) < uint32(fj))|(base.B2i32(uint32(c-113776) < uint32(b8))|base.B2i32(uint32(c-113664) < 107))))))|(base.B2i32(G == 110948)|base.B2i32(uint32(c-110960) < 396)|(base.B2i32(c == 110933)|base.B2i32(uint32(c-110928) < uint32(fe)))|(base.B2i32(c == 110898)|base.B2i32(uint32(c-110592) < 291)|(base.B2i32(uint32(c-110589) < uint32(aA))|base.B2i32(uint32(c-110581) < uint32(N))))|(base.B2i32(G == 110576)|base.B2i32(uint32(c-101760) < 115)|(base.B2i32(uint32(c-101631) < uint32(fk))|base.B2i32(uint32(c-94208) < 7382))|(base.B2i32(c == 94179)|base.B2i32(uint32(c-94194) < uint32(b5))|(base.B2i32(y == 94176)|base.B2i32(uint32(c-94099) < uint32(b8)))))|(base.B2i32(c == 94032)|base.B2i32(uint32(c-93952) < 75)|(base.B2i32(uint32(c-93883) < uint32(O))|base.B2i32(uint32(c-93856) < uint32(O)))|(base.B2i32(c&-64 == 93760)|base.B2i32(uint32(c-93504) < uint32(fh))|(base.B2i32(uint32(c-93053) < uint32(fl))|base.B2i32(uint32(c-93027) < 21)))|(base.B2i32(G == 92992)|base.B2i32(uint32(c-92928) < 48)|(base.B2i32(uint32(c-92880) < uint32(aB))|base.B2i32(uint32(c-92784) < 79))|(base.B2i32(uint32(c-92736) < uint32(U))|base.B2i32(uint32(c-92160) < 569)|(base.B2i32(uint32(c-90368) < uint32(aB))|base.B2i32(uint32(c-82944) < 583)))))|(base.B2i32(uint32(c-78944) < 3995)|base.B2i32(uint32(c-78913) < uint32(b6))|(base.B2i32(uint32(c-77824) < 1072)|base.B2i32(uint32(c-77712) < 97))|(base.B2i32(uint32(c-74880) < 196)|base.B2i32(uint32(c-74752) < 111)|(base.B2i32(c == 73648)|base.B2i32(uint32(c-73728) < 922)))|(base.B2i32(uint32(c-73490) < 34)|base.B2i32(uint32(c-73476) < uint32(b8))|(base.B2i32(c == 73474)|base.B2i32(uint32(c-73440) < uint32(fl)))|(base.B2i32(c == 73112)|base.B2i32(uint32(c-73136) < uint32(fg))|(base.B2i32(uint32(c-73066) < uint32(fk))|base.B2i32(uint32(c-73063) < uint32(aA)))))|(base.B2i32(c == 73030)|base.B2i32(uint32(c-73056) < uint32(b6))|(base.B2i32(y == 72968)|base.B2i32(uint32(c-72971) < 38))|(base.B2i32(uint32(c-72960) < uint32(N))|base.B2i32(uint32(c-72818) < uint32(aB))|(base.B2i32(c == 72768)|base.B2i32(uint32(c-72714) < 37)))|(base.B2i32(uint32(c-72704) < uint32(fj))|base.B2i32(uint32(c-72640) < 33)|(base.B2i32(c == 72349)|base.B2i32(uint32(c-72368) < 73))|base.B2i32(uint32(c-72284) < 46))))) != 0 {
		goto f
	}
	switch c - 126500 {
	case 0, 3:
		goto j
	default:
	}
	if base.B2i32(G == 126516)|base.B2i32(uint32(c-126505) < 10) != 0 {
		goto f
	}
	fm = c - 126521
	if base.B2i32(uint32(fm) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(fm))%64)))&1) != 0 {
		goto j
	}
	fn = 17
	fo = 4
	if base.B2i32(uint32(c-196608) < 4939)|base.B2i32(uint32(c-194560) < 542)|(base.B2i32(uint32(c-191472) < 622)|base.B2i32(uint32(c-183984) < 7473))|(base.B2i32(uint32(c-178208) < 5774)|base.B2i32(uint32(c-173824) < 4382)|(base.B2i32(uint32(c-131072) < 42720)|base.B2i32(uint32(c-126635) < uint32(fn))))|(base.B2i32(uint32(c-126629) < 5)|base.B2i32(uint32(c-126625) < 3)|(base.B2i32(uint32(c-126603) < uint32(fn))|base.B2i32(uint32(c-126592) < 10))|(base.B2i32(c == 126590)|base.B2i32(uint32(c-126585) < uint32(fo))|(base.B2i32(G == 126580)|base.B2i32(uint32(c-126572) < 7))))|(base.B2i32(c == 126564)|base.B2i32(uint32(c-126567) < uint32(fo))) != 0 {
		goto f
	}
	if uint32(c-126561) < 2 {
		goto j
	}
	b9 = base.B2i32(uint32(c-201552) < 8490)
	goto ab
bx:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	if jy == 0 {
		goto P
	}
	goto y
bu:
	if ft != 124 {
		g = fs
		h = ai
		goto a
	}
	cb = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cb
	fu = 80
	if uint32(k) <= uint32(cb) {
		g = fu
		h = ai
		goto a
	}
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	if jF != 61 {
		g = fu
		h = ai
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	g = 114
	h = ai
	goto a
bt:
	if fz != 38 {
		g = fy
		h = aj
		goto a
	}
	cd = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cd
	fA = 81
	if uint32(k) <= uint32(cd) {
		g = fA
		h = aj
		goto a
	}
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	if jH != 61 {
		g = fA
		h = aj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	g = 115
	h = aj
	goto a
bN:
	cg = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cg
	fD = 79
	if uint32(k) <= uint32(cg) {
		g = fD
		h = P
		goto a
	}
	jM = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	if jM != 61 {
		g = fD
		h = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	g = 113
	h = P
	goto a
bq:
	if fC == 17 {
		goto bN
	}
	g = ce
	h = P
	goto a
br:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	jK = jJ | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(jK)
	g = 10
	h = P
	goto a
bs:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	g = ce
	h = P
	goto a
B:
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	switch jU - 60 {
	case 0:
		goto bO
	case 1:
		goto bP
	default:
		g = 89
		h = V
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	fL = 1
	V = r + int32(uint32(j-q)>>(uint(fL)%32)) - fL
	goto B
bp:
	fH = 1
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if jR != 33 {
		V = r + int32(uint32(j-q)>>(uint(fH)%32)) - fH
		goto B
	}
	ci = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ci
	if uint32(k) <= uint32(ci) {
		goto r
	}
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	if jS != 45 {
		goto r
	}
	cj = i + 6
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cj
	if uint32(k) <= uint32(cj) {
		goto r
	}
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(cj))))
	if jT != 45 {
		goto r
	}
	ck = i + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ck
	if uint32(k) <= uint32(ck) {
		goto c
	}
	cl = ck
bQ:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(cl))))
	switch fI - 10 {
	case 0, 3:
		goto c
	case 1, 2:
		goto bR
	default:
	}
	if uint32(fI-8232) < 2 {
		goto c
	}
bR:
	cm = cl + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cm
	if uint32(cm) < uint32(k) {
		cl = cm
		goto bQ
	}
	goto c
bP:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 90
	h = V
	goto a
bO:
	cn = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cn
	fM = 96
	if uint32(k) <= uint32(cn) {
		g = fM
		h = V
		goto a
	}
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(cn))))
	if jV != 61 {
		g = fM
		h = V
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	g = 119
	h = V
	goto a
bn:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 92
	h = H
	goto a
bo:
	co = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = co
	fP = 97
	if uint32(k) <= uint32(co) {
		g = fP
		h = H
		goto a
	}
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(co))))
	switch jX - 61 {
	case 0:
	case 1:
		goto bS
	default:
		g = fP
		h = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	g = 120
	h = H
	goto a
bS:
	cp = i + 6
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cp
	fQ = 98
	if uint32(k) <= uint32(cp) {
		g = fQ
		h = H
		goto a
	}
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	if jY != 61 {
		g = fQ
		h = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 8
	g = 121
	h = H
	goto a
bT:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 122
	h = ak
	goto a
bm:
	if fT == 19 {
		goto bT
	}
	g = fS
	h = ak
	goto a
bU:
	if fV != 61 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 123
	h = cA
	goto a
bl:
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	switch fV - 42 {
	case 0:
		goto bW
	default:
	case 5:
		goto bX
	}
	cz = 1
	cA = r + int32(uint32(j-q)>>(uint(cz)%32)) - cz
	if l2 != cz {
		goto bU
	}
	gm = cA
	goto J
bW:
	cv = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cv
	if uint32(cv) < uint32(k) {
		goto bY
	}
bZ:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	f4 = 1
	kq = kp | f4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(kq)
	f5 = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 302, f5, f4)
	a = m.M
	e = m.StepsLeft
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	ks = kr | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(ks)
	l = f5
	goto b
bX:
	cr = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cr
	if uint32(k) <= uint32(cr) {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 6
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	cs = base.B2i32(fW == 64)
	fX = 0
	if base.B2i32(cs == fX)&base.B2i32(fW != 35) == fX {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cr
ac:
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(fZ) <= uint32(fY) {
		goto c
	}
	ct = fY
b2:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	switch f0 - 10 {
	case 0, 3:
		goto c
	case 1, 2:
		goto b3
	default:
	}
	if uint32(f0-8232) < 2 {
		goto c
	}
b3:
	cu = ct + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cu
	if uint32(cu) < uint32(fZ) {
		ct = cu
		goto b2
	}
	goto c
b0:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	j2 = j1 | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(j2)
	goto ac
b1:
	m.StepsLeft = e - 1
	j3 = Fn3354(m, l0, 0, cs, 25397576, 11, 8556395, ds)
	a = m.M
	e = m.StepsLeft
	if j3 != 0 {
		goto b4
	}
b5:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	j6 = j5 | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(j6)
	l = 0
	goto b
b4:
	m.StepsLeft = e - 1
	j4 = Fn3354(m, l0, 0, cs, 25397600, 18, 8556378, dr)
	a = m.M
	e = m.StepsLeft
	if j4 != 0 {
		goto ac
	}
	goto b5
bY:
	j7 = *(*int32)(unsafe.Add(a, uint32(f)+760))
	aD = cv
	cw = k
b6:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aE = aD + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aE
	W = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if W == 42 {
		goto b7
	}
	cx = base.B2i32(W == 64)
	f1 = 0
	if base.B2i32(cx == f1)&base.B2i32(W != 35) == f1 {
		goto b8
	}
	if uint32(W) <= 127 {
		goto b9
	}
	if W&64512 != 55296 {
		goto ca
	}
	if uint32(cw) <= uint32(aE) {
		goto k
	}
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if ko&64512 != 56320 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aD + 4
k:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(f2) < uint32(f3) {
		aD = f2
		cw = f3
		goto b6
	}
	goto bZ
b7:
	if uint32(cw) <= uint32(aE) {
		goto k
	}
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if j8 != 47 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aD + 4
	j9 = *(*int32)(unsafe.Add(a, uint32(f)+760))
	if j7 == j9 {
		goto c
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	kb = ka & 253
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(kb)
	goto c
b8:
	m.StepsLeft = e - 1
	kc = Fn3354(m, l0, 1, cx, 25397576, 11, 8556395, ds)
	a = m.M
	e = m.StepsLeft
	if kc != 0 {
		goto cb
	}
cc:
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	kf = ke | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(kf)
	l = 0
	goto b
cb:
	m.StepsLeft = e - 1
	kd = Fn3354(m, l0, 1, cx, 25397600, 18, 8556378, dr)
	a = m.M
	e = m.StepsLeft
	if kd != 0 {
		goto k
	}
	goto cc
b9:
	switch W - 10 {
	case 0:
	default:
		goto k
	case 3:
		goto cd
	}
ce:
	m.StepsLeft = e - 1
	ki = Fn11134(m, o, 940)
	a = m.M
	e = m.StepsLeft
	if ki != 0 {
		goto k
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	kk = kj | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(kk)
	l = 0
	goto b
cd:
	cy = *(*int32)(unsafe.Add(a, uint32(o)+100))
	kg = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if uint32(kg) <= uint32(cy) {
		goto ad
	}
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(cy))))
	if kh != 10 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(o)+100)) = cy + 2
ad:
	goto ce
ca:
	if W&65534 != 8232 {
		goto k
	}
	m.StepsLeft = e - 1
	kl = Fn11134(m, o, 940)
	a = m.M
	e = m.StepsLeft
	if kl != 0 {
		goto k
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	kn = km | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(kn)
	l = 0
	goto b
bV:
	g = 102
	h = cA
	goto a
cf:
	gc = 1
	gd = r + int32(uint32(j-q)>>(uint(gc)%32)) - gc
	if f9 != 61 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 112
	h = gd
	goto a
bk:
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if f9 != 45 {
		goto cf
	}
	cD = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cD
	ku = *(*int32)(unsafe.Add(a, uint32(f)+28))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+23)))
	if kv != 1 {
		goto A
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	if kw&2|base.B2i32(uint32(k) <= uint32(cD)) != 0 {
		goto A
	}
	kx = int32(*(*uint16)(unsafe.Add(a, uint32(cD))))
	if kx != 62 {
		goto A
	}
	cE = i + 6
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cE
	if uint32(k) <= uint32(cE) {
		goto c
	}
	cF = cE
ch:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(cF))))
	switch ga - 10 {
	case 0, 3:
		goto c
	case 1, 2:
		goto ci
	default:
	}
	if uint32(ga-8232) < 2 {
		goto c
	}
ci:
	cG = cF + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cG
	if uint32(cG) < uint32(k) {
		cF = cG
		goto ch
	}
	goto c
cg:
	g = 100
	h = gd
	goto a
cj:
	hC = l0 - 172
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(hC))))
	mo = mn | 4
	*(*uint8)(unsafe.Add(a, uint32(hC))) = uint8(mo)
	C = z
	goto g
aE:
	p = l0 + 8
	aH = z
	aI = gn
	cI = gp
ck:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aI + 2
	B = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if 128 <= uint32(B) {
		goto cl
	}
	switch B - 91 {
	case 0:
		cX = 1
		cY = B
		goto E
	case 1:
		goto cm
	case 2:
		goto cn
	default:
	}
	if (base.B2i32(B != 47)|aH)&1 != 0 {
		hg = aI
		cW = B
		goto ae
	}
	g2 = 0
	g3 = aI + 2
	if uint32(g3) < uint32(cI) {
		goto co
	}
	g9 = g2
cp:
	cT = l0 - 936
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+764)))
	ha = lV | 1
	*(*uint8)(unsafe.Add(a, uint32(cT)+764)) = uint8(ha)
	hb = ha
	aP = cT
	hc = g9
cq:
	lW = hb | 2
	*(*uint8)(unsafe.Add(a, uint32(aP)+764)) = uint8(lW)
	cU = 1
	lX = *(*int32)(unsafe.Add(a, uint32(aP)+752))
	hd = (lX + cU) & 3
	*(*int32)(unsafe.Add(a, uint32(aP)+752)) = hd
	cV = aP + hd<<5
	he = 24
	*(*uint8)(unsafe.Add(a, uint32(cV)+624)) = uint8(he)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(he)
	lY = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	lZ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	l3 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*uint8)(unsafe.Add(a, uint32(cV)+640)) = uint8(hc)
	*(*int64)(unsafe.Add(a, uint32(cV)+628)) = base.I64_extend_i32_u(gm) | base.I64_extend_i32_u(lY+int32(uint32(lZ-l3)>>(uint(cU)%32)))<<32
	C = cU
	goto g
F:
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(hz) < uint32(hA) {
		aH = c4
		aI = hz
		cI = hA
		goto ck
	}
	goto aF
cl:
	kT = m.G0
	X = kT - 16
	m.G0 = X
	s = *(*int32)(unsafe.Add(a, uint32(u+28)))
	if B&64512 != 55296 {
		Q = B
		goto G
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+104))
	kU = *(*int32)(unsafe.Add(a, uint32(s)+100))
	if uint32(kU) <= uint32(a9) {
		Q = B
		goto G
	}
	kV = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if kV&64512 != 56320 {
		Q = B
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s)+104)) = a9 + 2
	kW = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	Q = kW + B<<10 - 56613888
G:
	if Q&-2 == 8232 {
		goto cr
	}
	gr = s + 8
	gs = Q - 1114112
	if uint32(gs) <= 4293918719 {
		goto cs
	}
	kY = int32(uint32(Q)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(X)+14)) = uint16(kY)
	gt = Q&1023 | -9216
	gu = X + 12
ct:
	*(*uint16)(unsafe.Add(a, uint32(gu))) = uint16(gt)
	gv = *(*int32)(unsafe.Add(a, uint32(s)+16))
	kZ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if gv == kZ {
		goto cu
	}
	gw = gv
cv:
	ba = 1
	k2 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	k3 = int32(*(*uint16)(unsafe.Add(a, uint32(X)+14)))
	*(*uint16)(unsafe.Add(a, uint32(k2+gw<<(uint(ba)%32)))) = uint16(k3)
	k4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cJ = k4 + ba
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = cJ
	if uint32(gs) < 4293918720 {
		aJ = ba
		goto s
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if k5 == cJ {
		goto cw
	}
	gx = cJ
cx:
	k8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gy = 1
	k9 = int32(*(*uint16)(unsafe.Add(a, uint32(X)+12)))
	*(*uint16)(unsafe.Add(a, uint32(k8+gx<<(uint(gy)%32)))) = uint16(k9)
	la = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = la + gy
	aJ = ba
s:
	m.G0 = X + 16
	if aJ != 0 {
		c4 = aH
		goto F
	}
	gz = l0 - 172
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(gz))))
	lc = lb | 4
	*(*uint8)(unsafe.Add(a, uint32(gz))) = uint8(lc)
	C = z
	goto g
cr:
	kX = *(*int32)(unsafe.Add(a, uint32(s)+104))
	*(*int32)(unsafe.Add(a, uint32(s)+104)) = kX - 2
	gq = 0
	m.StepsLeft = e - 1
	Fn2644(m, s, 303, gq)
	a = m.M
	e = m.StepsLeft
	aJ = gq
	goto s
cs:
	gt = Q
	gu = X + 14
	goto ct
cu:
	m.StepsLeft = e - 1
	k0 = Fn2167(m, gr, 1)
	a = m.M
	e = m.StepsLeft
	if k0 != 0 {
		k1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
		gw = k1
		goto cv
	}
	aJ = 0
	goto s
cw:
	m.StepsLeft = e - 1
	k6 = Fn2167(m, gr, 1)
	a = m.M
	e = m.StepsLeft
	if k6 != 0 {
		k7 = *(*int32)(unsafe.Add(a, uint32(s)+16))
		gx = k7
		goto cx
	}
	aJ = 0
	goto s
E:
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if hi == l8 {
		goto cy
	}
	hx = hi
cz:
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hy = 1
	*(*uint16)(unsafe.Add(a, uint32(mh+hx<<(uint(hy)%32)))) = uint16(cY)
	mi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = mi + hy
	c4 = cX
	goto F
ae:
	switch cW - 10 {
	case 0, 3:
		goto cA
	default:
		cX = aH
		cY = cW
		goto E
	}
cn:
	cX = 0
	cY = 93
	goto E
cB:
	hf = l0 - 172
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(hf))))
	l5 = l4 | 4
	*(*uint8)(unsafe.Add(a, uint32(hf))) = uint8(l5)
	C = z
	goto g
cm:
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ld = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if gA == ld {
		goto cC
	}
	gP = gA
cD:
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gQ = 1
	ln = 92
	*(*uint16)(unsafe.Add(a, uint32(lm+gP<<(uint(gQ)%32)))) = uint16(ln)
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = lo + gQ
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	lp = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(lp) <= uint32(bd) {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bd + 2
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if uint32(Z) < 128 {
		hg = bd
		cW = Z
		goto ae
	}
	lu = m.G0
	aa = lu - 16
	m.G0 = aa
	t = *(*int32)(unsafe.Add(a, uint32(u+28)))
	if Z&64512 != 55296 {
		R = Z
		goto H
	}
	bf = *(*int32)(unsafe.Add(a, uint32(t)+104))
	lv = *(*int32)(unsafe.Add(a, uint32(t)+100))
	if uint32(lv) <= uint32(bf) {
		R = Z
		goto H
	}
	lw = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if lw&64512 != 56320 {
		R = Z
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t)+104)) = bf + 2
	lx = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	R = lx + Z<<10 - 56613888
H:
	if R&-2 == 8232 {
		goto cF
	}
	gT = t + 8
	gU = R - 1114112
	if uint32(gU) <= 4293918719 {
		goto cG
	}
	lz = int32(uint32(R)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aa)+14)) = uint16(lz)
	gV = R&1023 | -9216
	gW = aa + 12
cH:
	*(*uint16)(unsafe.Add(a, uint32(gW))) = uint16(gV)
	gX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	lA = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if gX == lA {
		goto cI
	}
	gY = gX
cJ:
	bg = 1
	lD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	lE = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+14)))
	*(*uint16)(unsafe.Add(a, uint32(lD+gY<<(uint(bg)%32)))) = uint16(lE)
	lF = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cP = lF + bg
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = cP
	if uint32(gU) < 4293918720 {
		aL = bg
		goto t
	}
	lG = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if lG == cP {
		goto cK
	}
	gZ = cP
cL:
	lJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g0 = 1
	lK = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+12)))
	*(*uint16)(unsafe.Add(a, uint32(lJ+gZ<<(uint(g0)%32)))) = uint16(lK)
	lL = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = lL + g0
	aL = bg
t:
	m.G0 = aa + 16
	if aL != 0 {
		c4 = aH
		goto F
	}
	g1 = l0 - 172
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	lN = lM | 4
	*(*uint8)(unsafe.Add(a, uint32(g1))) = uint8(lN)
	C = z
	goto g
cC:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aK == l0+24 {
		goto cM
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bb == 0 {
		goto cN
	}
	if 536870911 < uint32(bb) {
		goto cO
	}
	bc = 1
	gB = bb << 2
	al = bb<<(uint(bc)%32) | base.B2i32(uint32(bc) < uint32(bc<<(uint(0-base.I32_clz(gB-bc))%32)-gB))
af:
	if l0+24 == aK {
		goto cP
	}
	gI = 1
	gJ = al << (uint(gI) % 32)
	m.StepsLeft = e - 1
	gK = Fn1064(m, aK, gJ)
	a = m.M
	e = m.StepsLeft
	if gK != 0 {
		gN = gK
		goto ag
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if cO&1 == 0 {
		goto cQ
	}
	gL = cO & -2
	lk = *(*int32)(unsafe.Add(a, uint32(gL)+112))
	m.StepsLeft = e - 1
	gM = Fn5610(m, lk, 2, gJ, aK, gL)
	a = m.M
	e = m.StepsLeft
	if gM != 0 {
		gN = gM
		goto ag
	}
	Y = 0
m:
	if Y == 0 {
		goto cB
	}
	ll = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gP = ll
	goto cD
cO:
	cK = *(*int32)(unsafe.Add(a, uint32(p)))
	if cK&1 != 0 {
		goto cR
	}
	le = 1
	*(*uint8)(unsafe.Add(a, uint32(cK)+74)) = uint8(le)
	Y = 0
	goto m
cM:
	al = 64
	goto af
cN:
	al = 1
	goto af
cR:
	m.StepsLeft = e - 1
	Fn6732(m, cK&-2)
	a = m.M
	e = m.StepsLeft
	Y = 0
	goto m
ah:
	Y = gO
	goto m
cP:
	gC = al << 1
	m.StepsLeft = e - 1
	gD = Fn1061(m, gC)
	a = m.M
	e = m.StepsLeft
	if gD == 0 {
		goto cS
	}
	gG = aK
	cN = gD
cT:
	li = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gH = li << 1
	if gH != 0 {
		goto cU
	}
cV:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = cN
	Y = 1
	goto m
cS:
	cL = *(*int32)(unsafe.Add(a, uint32(p)))
	if cL&1 == 0 {
		goto cW
	}
	gE = cL & -2
	lg = *(*int32)(unsafe.Add(a, uint32(gE)+112))
	cM = 0
	m.StepsLeft = e - 1
	gF = Fn5610(m, lg, cM, gC, cM, gE)
	a = m.M
	e = m.StepsLeft
	if gF == cM {
		gO = 0
		goto ah
	}
	lh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gG = lh
	cN = gF
	goto cT
cW:
	lf = 1
	*(*uint8)(unsafe.Add(a, uint32(cL)+73)) = uint8(lf)
	Y = 0
	goto m
cU:
	base.MemoryCopy(m, cN, gG, gH)
	goto cV
ag:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = gN
	gO = gI
	goto ah
cQ:
	lj = 1
	*(*uint8)(unsafe.Add(a, uint32(cO)+73)) = uint8(lj)
	Y = 0
	goto m
cE:
	be = l0 - 172
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	gR = 1
	lr = lq | gR
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(lr)
	m.StepsLeft = e - 1
	Fn11114(m, l0, 303, 0, gR)
	a = m.M
	e = m.StepsLeft
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	lt = ls | 4
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(lt)
	C = z
	goto g
cF:
	ly = *(*int32)(unsafe.Add(a, uint32(t)+104))
	*(*int32)(unsafe.Add(a, uint32(t)+104)) = ly - 2
	gS = 0
	m.StepsLeft = e - 1
	Fn2644(m, t, 303, gS)
	a = m.M
	e = m.StepsLeft
	aL = gS
	goto t
cG:
	gV = R
	gW = aa + 14
	goto cH
cI:
	m.StepsLeft = e - 1
	lB = Fn2167(m, gT, 1)
	a = m.M
	e = m.StepsLeft
	if lB != 0 {
		lC = *(*int32)(unsafe.Add(a, uint32(t)+16))
		gY = lC
		goto cJ
	}
	aL = 0
	goto t
cK:
	m.StepsLeft = e - 1
	lH = Fn2167(m, gT, 1)
	a = m.M
	e = m.StepsLeft
	if lH != 0 {
		lI = *(*int32)(unsafe.Add(a, uint32(t)+16))
		gZ = lI
		goto cL
	}
	aL = 0
	goto t
co:
	am = g3
	an = g2
cX:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cQ = am + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cQ
	cR = 1
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	switch bh - 100 {
	case 0:
		bi = cR
		ao = 64
		aO = bh
		goto u
	default:
	case 3:
		goto cY
	case 5:
		goto cZ
	case 9:
		goto c0
	case 15:
		goto c1
	case 17:
		goto c2
	case 18:
		goto c3
	case 21:
		goto c4
	}
	if uint32(bh&65503-65) < 26 {
		g6 = bh
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = am
	g5 = l0 - 936
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(g5)+764)))
	hb = lR
	aP = g5
	hc = an
	goto cq
c5:
	g9 = g8
	goto cp
c6:
	g8 = ao | an
	if uint32(cQ) < uint32(cI) {
		am = cQ
		an = g8
		goto cX
	}
	goto c5
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = am
	lS = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+27)) = uint8(lS)
	*(*uint8)(unsafe.Add(a, uint32(u)+26)) = uint8(g6)
	*(*int32)(unsafe.Add(a, uint32(u))) = u + 26
	m.StepsLeft = e - 1
	Fn11114(m, l0, 22, u, 1)
	a = m.M
	e = m.StepsLeft
	g7 = l0 - 172
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(g7))))
	lU = lT | 4
	*(*uint8)(unsafe.Add(a, uint32(g7))) = uint8(lU)
	C = z
	goto g
u:
	if ao&an != 0 {
		g6 = aO
		goto ai
	}
	cS = 0
	if base.B2i32((bi^1)&int32(uint32(an)>>4) == cS)&(base.B2i32(ao&16 == cS)|base.B2i32(cS <= base.I32_extend8_s(an))) != 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = am
	lO = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+27)) = uint8(lO)
	*(*uint8)(unsafe.Add(a, uint32(u)+26)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = u + 26
	m.StepsLeft = e - 1
	Fn11114(m, l0, 22, u+16, 1)
	a = m.M
	e = m.StepsLeft
	g4 = l0 - 172
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	lQ = lP | 4
	*(*uint8)(unsafe.Add(a, uint32(g4))) = uint8(lQ)
	C = z
	goto g
p:
	bi = cR
	ao = aN
	aO = aM
	goto u
cY:
	aM = 103
	aN = 2
	goto p
c4:
	aM = 121
	aN = 8
	goto p
c3:
	bi = 0
	ao = 128
	aO = 118
	goto u
c2:
	aM = 117
	aN = 16
	goto p
c1:
	aM = 115
	aN = 32
	goto p
c0:
	aM = 109
	aN = 4
	goto p
cZ:
	bi = cR
	ao = 1
	aO = 105
	goto u
cA:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hg
	m.StepsLeft = e - 1
	Fn11114(m, l0, 303, 0, 1)
	a = m.M
	e = m.StepsLeft
	hh = l0 - 172
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(hh))))
	l7 = l6 | 4
	*(*uint8)(unsafe.Add(a, uint32(hh))) = uint8(l7)
	C = z
	goto g
cy:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aQ == l0+24 {
		goto c7
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bj == 0 {
		goto c8
	}
	if 536870911 < uint32(bj) {
		goto c9
	}
	bk = 1
	hj = bj << 2
	ap = bj<<(uint(bk)%32) | base.B2i32(uint32(bk) < uint32(bk<<(uint(0-base.I32_clz(hj-bk))%32)-hj))
aj:
	if l0+24 == aQ {
		goto da
	}
	hq = 1
	hr = ap << (uint(hq) % 32)
	m.StepsLeft = e - 1
	hs = Fn1064(m, aQ, hr)
	a = m.M
	e = m.StepsLeft
	if hs != 0 {
		hv = hs
		goto ak
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c3&1 == 0 {
		goto db
	}
	ht = c3 & -2
	mf = *(*int32)(unsafe.Add(a, uint32(ht)+112))
	m.StepsLeft = e - 1
	hu = Fn5610(m, mf, 2, hr, aQ, ht)
	a = m.M
	e = m.StepsLeft
	if hu != 0 {
		hv = hu
		goto ak
	}
	ab = 0
n:
	if ab == 0 {
		goto cj
	}
	mg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hx = mg
	goto cz
c9:
	cZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if cZ&1 != 0 {
		goto dc
	}
	l9 = 1
	*(*uint8)(unsafe.Add(a, uint32(cZ)+74)) = uint8(l9)
	ab = 0
	goto n
c7:
	ap = 64
	goto aj
c8:
	ap = 1
	goto aj
dc:
	m.StepsLeft = e - 1
	Fn6732(m, cZ&-2)
	a = m.M
	e = m.StepsLeft
	ab = 0
	goto n
al:
	ab = hw
	goto n
da:
	hk = ap << 1
	m.StepsLeft = e - 1
	hl = Fn1061(m, hk)
	a = m.M
	e = m.StepsLeft
	if hl == 0 {
		goto dd
	}
	ho = aQ
	c2 = hl
de:
	md = *(*int32)(unsafe.Add(a, uint32(p)+8))
	hp = md << 1
	if hp != 0 {
		goto df
	}
dg:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c2
	ab = 1
	goto n
dd:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c0&1 == 0 {
		goto dh
	}
	hm = c0 & -2
	mb = *(*int32)(unsafe.Add(a, uint32(hm)+112))
	c1 = 0
	m.StepsLeft = e - 1
	hn = Fn5610(m, mb, c1, hk, c1, hm)
	a = m.M
	e = m.StepsLeft
	if hn == c1 {
		hw = 0
		goto al
	}
	mc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ho = mc
	c2 = hn
	goto de
dh:
	ma = 1
	*(*uint8)(unsafe.Add(a, uint32(c0)+73)) = uint8(ma)
	ab = 0
	goto n
df:
	base.MemoryCopy(m, c2, ho, hp)
	goto dg
ak:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = hv
	hw = hq
	goto al
db:
	me = 1
	*(*uint8)(unsafe.Add(a, uint32(c3)+73)) = uint8(me)
	ab = 0
	goto n
I:
	m.StepsLeft = e - 1
	nM = Fn3357(m, l0, 48, bn, ij-2, l1)
	a = m.M
	e = m.StepsLeft
	l = nM
	goto b
az:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mu = mt | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mu)
	mv = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ij = mv
	goto I
v:
	ny = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ie = n + 12
	m.StepsLeft = e - 1
	nz = Fn1771(m, aZ, ny, bs, 1, ie, n)
	a = m.M
	e = m.StepsLeft
	if nz != 0 {
		goto di
	}
	nA = *(*int32)(unsafe.Add(a, uint32(ie)))
	m.StepsLeft = e - 1
	nB = Fn1772(m, aZ, nA, n)
	a = m.M
	e = m.StepsLeft
	bt = nB
dj:
	if bt == 0 {
		goto dk
	}
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	nH = nG | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(nH)
	nI = *(*int32)(unsafe.Add(a, uint32(f)+752))
	ig = 1
	ih = (nI + ig) & 3
	*(*int32)(unsafe.Add(a, uint32(f)+752)) = ih
	nN = *(*float64)(unsafe.Add(a, uint32(n)))
	bu = f + ih<<5
	ii = 19
	*(*uint8)(unsafe.Add(a, uint32(bu)+624)) = uint8(ii)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ii)
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	nK = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	nL = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(bu)+648)) = 0
	*(*float64)(unsafe.Add(a, uint32(bu)+640)) = nN
	*(*int64)(unsafe.Add(a, uint32(bu)+628)) = base.I64_extend_i32_u(bn) | base.I64_extend_i32_u(nJ+int32(uint32(nK-nL)>>(uint(ig)%32)))<<32
	l = bt
	goto b
q:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	nx = nw | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(nx)
	bs = aY
	aZ = A
	goto v
am:
	aY = 2
	goto q
w:
	if ar == -1 {
		bs = aq
		aZ = as
		goto v
	}
	if ar == 110 {
		goto dl
	}
	nh = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = nh - 2
	dj = ar
	dk = 0
dm:
	if uint32(dj) <= 127 {
		goto dn
	}
	dl = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if uint32(ia) <= uint32(dl) {
		goto do
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(dl))))
	if dm&64512 != 55296 {
		goto an
	}
	ib = dl + 2
	if uint32(ia) <= uint32(ib) {
		goto an
	}
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(ib))))
	if ic&64512 == 56320 {
		goto dp
	}
an:
	nl = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(nl)
	*(*int32)(unsafe.Add(a, uint32(n))) = dm
ao:
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if nn != 0 {
		goto dq
	}
dr:
	if dk == 0 {
		bs = aq
		aZ = as
		goto v
	}
ap:
	m.StepsLeft = e - 1
	nv = Fn11143(m, l0, bn, l1, 936)
	a = m.M
	e = m.StepsLeft
	l = nv
	goto b
aA:
	if uint32(k) <= uint32(A) {
		goto ds
	}
	dg = i + 6
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dg
	m7 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if m7&65534 == 48 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = A
du:
	h1 = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 244, h1, 1)
	a = m.M
	e = m.StepsLeft
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	m9 = m8 | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(m9)
	l = h1
	goto b
aB:
	if uint32(k) <= uint32(A) {
		goto dv
	}
	dc = i + 6
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dc
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if mX&65528 == 48 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = A
dx:
	hU = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 249, hU, 1)
	a = m.M
	e = m.StepsLeft
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mZ = mY | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mZ)
	l = hU
	goto b
aC:
	if uint32(k) <= uint32(A) {
		goto dy
	}
	c5 = i + 6
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c5
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if uint32((hE-48)&65535) < 10 {
		goto aq
	}
	switch hE - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aq
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = A
dz:
	hF = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 248, hF, 1)
	a = m.M
	e = m.StepsLeft
	my = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mz = my | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mz)
	l = hF
	goto b
aq:
	c6 = 16
	if uint32(k) <= uint32(c5) {
		aY = c6
		goto q
	}
	aR = c5
dA:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aS = aR + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aS
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if uint32((c7-48)&65535) <= 9 {
		goto dB
	}
	switch c7 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		aT = aS
		goto x
	default:
	case 30:
		goto dC
	}
	aq = c6
	ar = c7
	as = A
	goto w
dy:
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mx = mw | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mx)
	goto dz
dD:
	aY = c6
	goto q
x:
	if uint32(aT) < uint32(k) {
		aR = aT
		goto dA
	}
	goto dD
dB:
	aT = aS
	goto x
dC:
	if uint32(k) <= uint32(aS) {
		goto dE
	}
	bp = aR + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bp
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(aR)+2)))
	if uint32((hG-48)&65535) < 10 {
		aT = bp
		goto x
	}
	switch hG - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		aT = bp
		goto x
	default:
	case 30:
		goto dF
	}
	c8 = aS
	c9 = 250
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c8 - 2
	hH = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, c9, hH, 1)
	a = m.M
	e = m.StepsLeft
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mE = mD | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mE)
	l = hH
	goto b
dE:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mB = mA | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mB)
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c8 = mC
	c9 = 250
	goto ar
dF:
	c8 = bp
	c9 = 251
	goto ar
as:
	if hO&1 == 0 {
		goto dG
	}
	m.StepsLeft = e - 1
	mU = Fn3357(m, l0, db, bn, hL, l1)
	a = m.M
	e = m.StepsLeft
	l = mU
	goto b
aD:
	hI = 0
	mF = m.G0
	ac = mF - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = hI
	mG = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+8)) = uint8(mG)
	m.StepsLeft = e - 1
	mH = Fn2739(m, l0, ac+4, 208, ac+12)
	a = m.M
	e = m.StepsLeft
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if 3 <= uint32(mI) {
		goto dH
	}
	m.G0 = ac + 16
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	if mH == 0 {
		goto dI
	}
	mK = hJ&231 | 8
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mK)
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	hL = hK - 2
	mL = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	hM = 0
	bq = hK
	hN = bo
dJ:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	hO = base.B2i32(55 < uint32(hN)) | hM
	if uint32(mL) <= uint32(bq) {
		goto dK
	}
	da = bq + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = da
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if uint32((br-48)&65535) < 10 {
		hM = hO
		bq = da
		hN = br
		goto dJ
	}
	hP = da - 2
	hQ = br - 95
	if hQ != 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hP
	hR = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 237, hR, 1)
	a = m.M
	e = m.StepsLeft
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mP = mO | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mP)
	l = hR
	goto b
dH:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	mJ = hJ | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mJ)
	l = hI
	goto b
dK:
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mN = mM | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mN)
	db = -1
	goto as
dM:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hP
	hS = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 698, hS, 1)
	a = m.M
	e = m.StepsLeft
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mR = mQ | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mR)
	l = hS
	goto b
dL:
	if hQ == 15 {
		goto dM
	}
	db = br
	goto as
dG:
	aq = 8
	ar = db
	as = hL
	goto w
dw:
	dd = 8
	if uint32(k) <= uint32(dc) {
		aY = dd
		goto q
	}
	aU = dc
dN:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aV = aU + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aV
	de = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if de&65528 == 48 {
		goto dO
	}
	if de != 95 {
		aq = dd
		ar = de
		as = A
		goto w
	}
	if uint32(k) <= uint32(aV) {
		goto dP
	}
	hV = aU + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hV
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(aU)+2)))
	if hW&65528 == 48 {
		df = hV
		goto at
	}
	if hW == 95 {
		hY = aV
		hZ = 251
		goto dQ
	}
	hX = aV
dR:
	hY = hX - 2
	hZ = 250
dQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hY
	h0 = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, hZ, h0, 1)
	a = m.M
	e = m.StepsLeft
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	m4 = m3 | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(m4)
	l = h0
	goto b
dv:
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mW = mV | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mW)
	goto dx
dS:
	aY = dd
	goto q
at:
	if uint32(df) < uint32(k) {
		aU = df
		goto dN
	}
	goto dS
dO:
	df = aV
	goto at
dP:
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	m1 = m0 | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(m1)
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	hX = m2
	goto dR
dt:
	if uint32(k) <= uint32(dg) {
		goto am
	}
	aW = dg
dT:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aX = aW + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aX
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if dh&65534 == 48 {
		goto dU
	}
	if dh != 95 {
		goto dV
	}
	if uint32(k) <= uint32(aX) {
		goto dW
	}
	h2 = aW + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = h2
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+2)))
	if h3&65534 == 48 {
		di = h2
		goto au
	}
	if h3 == 95 {
		h5 = aX
		h6 = 251
		goto dX
	}
	h4 = aX
dY:
	h5 = h4 - 2
	h6 = 250
dX:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = h5
	h7 = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, h6, h7, 1)
	a = m.M
	e = m.StepsLeft
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	ne = nd | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(ne)
	l = h7
	goto b
ds:
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	m6 = m5 | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(m6)
	goto du
au:
	if uint32(di) < uint32(k) {
		aW = di
		goto dT
	}
	goto am
dU:
	di = aX
	goto au
dV:
	aq = 2
	ar = dh
	as = A
	goto w
dW:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	nb = na | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(nb)
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h4 = nc
	goto dY
dl:
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	nf = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(nf) <= uint32(h8) {
		goto ap
	}
	ng = int32(*(*uint16)(unsafe.Add(a, uint32(h8))))
	dj = ng
	dk = 1
	goto dm
dZ:
	if dk == 0 {
		bs = aq
		aZ = as
		goto v
	}
	goto ap
dn:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[20]))))
	if ni != 1 {
		goto dZ
	}
	h9 = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 225, h9, 1)
	a = m.M
	e = m.StepsLeft
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	nk = nj | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(nk)
	l = h9
	goto b
do:
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto ao
dp:
	nm = 2
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(nm)
	*(*int32)(unsafe.Add(a, uint32(n))) = dm<<10 + ic - 56613888
	goto ao
d0:
	id = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 225, id, 1)
	a = m.M
	e = m.StepsLeft
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	nu = nt | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(nu)
	l = id
	goto b
dq:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 65536 <= uint32(at) {
		goto d1
	}
	if uint32(at) <= 127 {
		goto d2
	}
	dn = 6
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(dn)%32)))+uint32(_consts[16]))))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(at&63|nq<<(uint(dn)%32))+uint32(_consts[17]))))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(nr*dn)+uint32(_consts[18]))))
	do = int32(uint32(ns&2) >> 1)
av:
	if do&1 != 0 {
		goto d0
	}
	goto dr
d1:
	m.StepsLeft = e - 1
	no = Fn5146(m, at)
	a = m.M
	e = m.StepsLeft
	do = no
	goto av
d2:
	np = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[20]))))
	do = np
	goto av
di:
	bt = 1
	goto dj
dk:
	nC = *(*int32)(unsafe.Add(a, uint32(o)))
	nD = 1
	*(*uint8)(unsafe.Add(a, uint32(nC)+73)) = uint8(nD)
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	nF = nE | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(nF)
	l = bt
	goto b
}
func Fn6515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var gg, nf, b, ng, l, aV, nh, gh, ni, gi, cw, cx, nj, nk, aW, nl int32
	var gj, v, gk, nm, nn, no, np, nq, nr, y, ns, gl, nt, cy, t, cz int32
	var cA, V, gm, gn, nu, nv, nw, nx, gp, ny, nz, nA, aX, gq, nB, nC int32
	var nD, nE, nF, gr, nG, gs, cB, nH, nI, gt, nJ, gu, gv, cC, gw, nK int32
	var ar, gx, cD, gy, aY, gz, gA, gB, gC, aZ, gD, gE, gF, gG, nL, gH int32
	var nM, cE, nN, nO, nP, g, gI, nQ, gJ, nR, nS, gK, nT, nU, nV, nW int32
	var cF, gL, nX, nY, nZ, n0, a0, n1, gM, W, gN, n2, n3, n4, gO, n5 int32
	var gP, n6, a1, as, n, J, X, gQ, cG, n7, cH, gR, at, gS, a2, cI int32
	var a3, cJ, cK, gT, gU, n8, gV, gW, gX, gY, cL, gZ, cM, cN, g0, g1 int32
	var g2, cO, g3, cP, cQ, a4, a5, a6, cR, g4, g5, g6, n9, g7, cS, g8 int32
	var g9, ha, cT, cU, cV, cW, cX, a7, a8, hb, hc, hd, cY, cZ, c0, c1 int32
	var c2, a9, ba, he, hf, hg, c3, c4, c5, hh, oa, ob, oc, od, oe, of int32
	var au, hi, hj, w, hk, og, oh, oi, oj, ok, ol, om, Y, hl, z, av int32
	var on, c6, oo, op, hm, oq, hn, c7, ho, or, c8, os, hp, ot, ou, ov int32
	var hq, hr, c9, ow, ox, hs, oy, ht, da, hu, oz, hv, oA, oB, oC, hw int32
	var db, oD, oE, hx, oF, hy, dc, hz, oG, aw, hA, dd, hB, bb, hC, hD int32
	var hE, hF, bc, hG, hH, hI, hJ, oH, hK, oI, de, oJ, oK, oL, e, hL int32
	var oM, ax, oN, oO, hM, oP, hN, hO, hP, df, bd, hQ, hR, oQ, oR, oS int32
	var dg, oT, hS, oU, ay, o, K, Z, hT, dh, oV, di, hU, az, hV, be int32
	var dj, bf, dk, dl, hW, hX, oW, hY, hZ, h0, h1, dm, h2, dn, do, h3 int32
	var h4, h5, dp, h6, dq, dr, bg, bh, bi, ds, h7, h8, h9, oX, ia, dt int32
	var ib, ic, id, du, dv, dw, dx, dy, bj, bk, ie, ig, ih, dz, dA, dB int32
	var dC, dD, bl, bm, ii, ij, ik, dE, dF, dG, il, oY, oZ, L, o0, o1 int32
	var o2, o3, im, o4, in, dH, o5, o6, io, o7, ip, iq, dI, ir, o8, aA int32
	var is, dJ, it, bn, iu, iv, iw, ix, bo, iy, iz, iA, iB, o9, iC, pa int32
	var dK, pb, pc, pd, h, iD, iE, iF, pe, iG, pf, iH, iI, pg, ph, pi int32
	var bp, pj, iJ, aa, iK, pk, pl, pm, iL, pn, iM, po, bq, aB, p, N int32
	var ab, iN, dL, pp, dM, iO, aC, iP, br, dN, bs, dO, dP, iQ, iR, pq int32
	var iS, iT, iU, iV, dQ, iW, dR, dS, iX, iY, iZ, dT, i0, dU, dV, bt int32
	var bu, bv, dW, i1, i2, i3, pr, i4, dX, i5, i6, i7, dY, dZ, d0, d1 int32
	var d2, bw, bx, i8, i9, ja, d3, d4, d5, d6, d7, by, bz, jb, jc, jd int32
	var d8, d9, ea, je, ps, pt, pu, jf, jg, pv, pw, px, py, pz, pA, pB int32
	var pC, pD, A, eb, jh, u, pE, ji, pF, pG, pH, pI, pJ, pK, pL, jj int32
	var pM, jk, ec, pN, pO, jl, pP, jm, jn, ed, jo, pQ, aD, jp, ee, jq int32
	var bA, jr, js, jt, ju, bB, jv, jw, jx, jy, pR, jz, pS, ef, pT, pU int32
	var pV, d, pW, bC, B, aE, pX, pY, pZ, jA, p0, p1, jB, p2, p3, p4 int32
	var p5, jC, eg, jD, p6, p7, p8, p9, qa, qb, qc, jE, qd, qe, bD, qf int32
	var jF, ac, jG, qg, qh, qi, jH, qj, jI, qk, bE, aF, q, O, ad, jJ int32
	var eh, ql, ei, jK, aG, jL, bF, ej, bG, ek, el, jM, jN, qm, jO, jP int32
	var jQ, jR, em, jS, en, eo, jT, jU, jV, ep, jW, eq, er, bH, bI, bJ int32
	var es, jX, jY, jZ, qn, j0, et, j1, j2, j3, eu, ev, ew, ex, ey, bK int32
	var bL, j4, j5, j6, ez, eA, eB, eC, eD, bM, bN, j7, j8, j9, eE, eF int32
	var eG, C, aH, qo, qp, qq, D, G, ae, ka, P, qr, qs, eH, aI, qt int32
	var qu, qv, qw, qx, qy, af, qz, qA, kb, kc, kd, eI, qB, qC, qD, qE int32
	var ke, qF, qG, qH, qI, kf, kg, qJ, bO, qK, qL, qM, qN, kh, ki, qO int32
	var qP, qQ, kj, qR, qS, k, eJ, kk, qT, qU, qV, kl, qW, aJ, km, eK int32
	var kn, bP, ko, eL, kp, eM, kq, kr, ks, kt, qX, ku, kv, kw, kx, ky int32
	var eN, kz, eO, eP, kA, qY, kB, kC, kD, bQ, eQ, kE, eR, kF, qZ, kG int32
	var q0, kH, q1, kI, kJ, q2, q3, bR, q4, q5, q6, q7, q8, q9, ra, kK int32
	var rb, kL, eS, rc, rd, bS, re, kM, ag, kN, rf, rg, rh, kO, ri, kP int32
	var rj, bT, aK, r, Q, ah, kQ, eT, rk, eU, kR, aL, kS, bU, eV, bV int32
	var eW, eX, kT, kU, rl, kV, kW, kX, kY, eY, kZ, eZ, e0, k0, k1, k2 int32
	var e1, k3, e2, e3, bW, bX, bY, e4, k4, k5, k6, rm, k7, e5, k8, k9 int32
	var la, e6, e7, e8, e9, fa, bZ, b0, lb, lc, ld, fb, fc, fd, fe, ff int32
	var b1, b2, le, lf, lg, fg, fh, fi, lh, rn, ro, rp, rq, rr, li, fj int32
	var rs, rt, lj, ru, lk, ll, fk, lm, rv, aM, ln, fl, lo, b3, lp, lq int32
	var lr, ls, b4, lt, lu, lv, lw, rw, lx, rx, fm, ry, rz, rA, f, b5 int32
	var rB, ly, rC, lz, lA, rD, lB, lC, lD, R, ai, rE, lE, lF, b6, rF int32
	var lG, rG, rH, aN, rI, rJ, rK, rL, rM, rN, b7, lH, rO, rP, rQ, rR int32
	var rS, lI, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, x int32
	var aj, r6, r7, lJ, r8, fn, aO, b8, r9, fo, sa, sb, sc, sd, se, sf int32
	var sg, sh, si, i, lK, ak, lL, sj, sk, lM, fp, fq, fr, lN, sl, sm int32
	var sn, so, sp, sq, lO, sr, ss, E, lP, st, su, sv, sw, sx, fs, lQ int32
	var sy, sz, sA, ft, sB, sC, sD, H, fu, sE, sF, lR, lS, sG, lT, sH int32
	var sI, sJ, sK, sL, sM, sN, sO, sP, S, b9, sQ, lU, al, lV, sR, sS int32
	var sT, lW, sU, lX, sV, ca, aP, s, T, am, lY, fv, sW, fw, lZ, aQ int32
	var l4, cb, fx, cc, fy, fz, l5, l6, sX, l7, l8, l9, ma, fA, mb, fB int32
	var fC, mc, md, me, fD, mf, fE, fF, cd, ce, cf, fG, mg, mh, mi, sY int32
	var mj, fH, mk, ml, mm, fI, fJ, fK, fL, fM, cg, ch, mn, mo, mp, fN int32
	var fO, fP, fQ, fR, ci, cj, mq, mr, ms, fS, fT, fU, mt, sZ, mu, mv int32
	var s0, s1, mw, s2, s3, F, mx, my, I, s4, mz, ck, fV, cl, s5, aR int32
	var aS, s6, cm, aT, mA, fW, mB, aU, cn, s7, s8, s9, co, fX, cp, cq int32
	var mC, ta, mD, mE, tb, tc, td, te, tf, fY, fZ, an, f0, cr, ao, mF int32
	var f1, f2, tg, f3, th, mG, f4, mH, f5, mI, ti, cs, ap, tj, mJ, mK int32
	var tk, tl, tm, tn, mL, to, j, mM, tp, tq, tr, ts, tt, mN, mO, tu int32
	var mP, tv, tw, tx, mQ, mR, mS, mT, aq, mU, f6, ty, tz, tA, tB, tC int32
	var mV, tD, tE, tF, f7, tG, tH, mW, tI, tJ, tK, tL, tM, mX, tN, f8 int32
	var f9, tO, ga, ct, tP, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0 int32
	var t1, t2, t3, t4, t5, mY, gb, gc, gd, t6, t7, t8, t9, ua, mZ, m0 int32
	var ub, uc, ud, ue, uf, ug, uh, ui, m1, m2, uj, uk, U, ul, um, un int32
	var uo, up, uq, ur, us, ut, uu, cu, uv, uw, ux, uy int32
	var uz, m3, m4, ge, cv, m5, uA, m6, gf, m7, m8, uB, m9, uC, na, uD int64
	var nb, nc, uE, nd, ne int64
	_, _, _ = ss, sB, sL
	gg = 0
	nf = m.G0
	b = nf - 272
	m.G0 = b
	ng = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = ng
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	nh = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	gh = nh & 48
	if gh != 0 {
		aW = aV
		goto z
	}
	ni = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ni != 25500332 {
		aW = aV
		goto z
	}
	gi = l + 8
aJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(gi+8)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+4)))
	if nj&48 != 0 {
		aW = cx
		goto z
	}
	nk = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	if nk == 25500332 {
		gi = cw + 8
		goto aJ
	}
	aW = cx
z:
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+9)))
	if nl&1 == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	y = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	ns = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ns
	gl = b + 68
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gl
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	nt = *(*int32)(unsafe.Add(a, uint32(l2)))
	cy = *(*int32)(unsafe.Add(a, uint32(nt)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 80
	t = b + 88
	if cy&1 != 0 {
		goto aL
	}
	pD = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = pD
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eb = *(*int32)(unsafe.Add(a, uint32(A)))
	jh = *(*int32)(unsafe.Add(a, uint32(eb)))
	u = *(*int32)(unsafe.Add(a, uint32(jh)))
	if u == 25511608 {
		goto aM
	}
aN:
	ji = 0
	if base.B2i32(base.B2i32(u == 25511608)|base.B2i32(u == 25511560)|(base.B2i32(u == 25511672)|base.B2i32(u == 25511648))|(base.B2i32(u == 25511536)|base.B2i32(u == 25511512)|(base.B2i32(u == 25511488)|base.B2i32(u == 25511584))) == ji)&base.B2i32(u != 25511464) == ji {
		goto aO
	}
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+4)))
	if pG&48 != 0 {
		goto V
	}
	pH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if pH != 25500332 {
		goto V
	}
	pI = *(*int32)(unsafe.Add(a, uint32(A+24)))
	A = pI
	goto s
aK:
	gj = *(*int32)(unsafe.Add(a, uint32(aV)))
	v = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = 0
	if base.B2i32(base.B2i32(v == 25511560)|base.B2i32(v == 25511672)|(base.B2i32(v == 25511648)|base.B2i32(v == 25511608))|(base.B2i32(v == 25511536)|base.B2i32(v == 25511512)|(base.B2i32(v == 25511488)|base.B2i32(v == 25511584))) == gk)&base.B2i32(v != 25511464) == gk {
		goto aP
	}
	if gh != 0 {
		goto W
	}
	nn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if nn != 25500332 {
		goto W
	}
	no = *(*int32)(unsafe.Add(a, uint32(l+24)))
	l = no
	goto r
aP:
	nm = *(*int32)(unsafe.Add(a, uint32(l+16)))
	l = nm
	goto r
W:
	np = int32(*(*uint8)(unsafe.Add(a, uint32(v)+6)))
	if np&2 != 0 {
		l = 0
		goto r
	}
	nq = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	l = nr
	goto r
a:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
t:
	uv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	uw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(uv))) = uw
	ux = *(*int32)(unsafe.Add(a, uint32(b)+80))
	uy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(ux))) = uy
	m.G0 = b + 272
	m.StepsLeft = c
	return cu
u:
	ur = *(*int32)(unsafe.Add(a, uint32(b)+204))
	us = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(ur))) = us
	ut = *(*int32)(unsafe.Add(a, uint32(b)+100))
	uu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(ut))) = uu
	cu = gg
	goto t
A:
	up = *(*int32)(unsafe.Add(a, uint32(b)+160))
	uq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(up))) = uq
	goto u
X:
	un = *(*int32)(unsafe.Add(a, uint32(b)+116))
	uo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(un))) = uo
	goto A
Y:
	rq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	rr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(rq))) = rr
	li = *(*int32)(unsafe.Add(a, uint32(l2)))
	fj = *(*int32)(unsafe.Add(a, uint32(li)+48))
	if fj == 0 {
		goto a
	}
	rs = *(*int32)(unsafe.Add(a, uint32(li)+52))
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+8))
	lj = *(*int32)(unsafe.Add(a, uint32(rt)+20))
	ru = *(*int32)(unsafe.Add(a, uint32(fj)))
	if uint32(ru) <= uint32(lj) {
		goto a
	}
	lk = b + 212
	ll = fj + 8
	if ll != 0 {
		goto aQ
	}
	fk = 4
aR:
	if fk != 0 {
		goto aS
	}
	lm = 4
aT:
	rv = *(*int32)(unsafe.Add(a, uint32(lj<<2+lm)))
	aM = rv & -8
	ln = *(*int32)(unsafe.Add(a, uint32(aM)))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	switch fl - 1 {
	case 0:
		goto aU
	case 1, 2, 3, 6:
		goto aV
	case 4, 5:
		lx = 16777216
		goto aW
	case 7:
		goto aX
	default:
	}
B:
	lx = 0
aW:
	m.StepsLeft = c - 1
	rx = Fn5666(m, lk, fl, ln, lx)
	a = m.M
	c = m.StepsLeft
	f = rx
aY:
	b5 = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 25488152
	rB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = rB
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 160 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b + 204
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25500372
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	ly = *(*int32)(unsafe.Add(a, uint32(b)+248))
	rC = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if ly == rC {
		goto i
	}
	lz = b + 76
	lA = b + 184
	rD = m.G1
	lB = l0 + 48
	lC = b + 120
	lD = 0
	R = ly
	ai = lD
aZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	rE = *(*int32)(unsafe.Add(a, uint32(b)+264))
	lE = 2
	lF = *(*int32)(unsafe.Add(a, uint32(rE+R<<(uint(lE)%32))))
	if lF&lE != 0 {
		S = ai
		goto l
	}
	b6 = lF & -4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b6
	rF = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(R) < uint32(rF) {
		goto v
	}
	lG = 1
	rG = *(*int32)(unsafe.Add(a, uint32(l2)))
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(rG)+40)))
	if rH&lG != 0 {
		goto a0
	}
	aN = 5
a1:
	rI = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(R) < uint32(rI) {
		goto a2
	}
	rK = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if uint32(R) < uint32(rK) {
		goto a3
	}
	rL = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if uint32(R) < uint32(rL) {
		b7 = aN
		goto Z
	}
	rM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if uint32(rM) <= uint32(R) {
		goto v
	}
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	if rN&32 != 0 {
		goto v
	}
	b7 = aN | 2
Z:
	m5 = -506806140928
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = m5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b6
	if base.B2i32(lD <= cy) == 0 {
		goto a4
	}
	m7 = m5
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = -1
	sF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 112 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = m7
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	if b7&2 != 0 {
		goto a6
	}
	lR = 48
a7:
	if b7&4 != 0 {
		goto a8
	}
	lS = 79
a9:
	sG = lR | lS
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(sG)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = sF
	lT = b + 100
	m.StepsLeft = c - 1
	sH = Fn7000(m, l0, lz, lA, b+128, lT)
	a = m.M
	c = m.StepsLeft
	sI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sJ
	if sH == 0 {
		goto C
	}
	sK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if sK == 0 {
		S = ai
		goto l
	}
	m.StepsLeft = c - 1
	sL = Fn1070(m, lT, l0, lz, lA)
	a = m.M
	c = m.StepsLeft
C:
	sM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	sN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(sM))) = sN
	sO = *(*int32)(unsafe.Add(a, uint32(b)+204))
	sP = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(sO))) = sP
	cu = 0
	goto t
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cz
	*(*int32)(unsafe.Add(a, uint32(y))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gl
	if cz != l {
		goto ba
	}
	z = l
bb:
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	on = int32(*(*uint8)(unsafe.Add(a, uint32(av)+40)))
	if on&1 == 0 {
		L = z
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(av)+48))
	if c6 == 0 {
		goto a
	}
	oo = *(*int32)(unsafe.Add(a, uint32(av)+52))
	op = *(*int32)(unsafe.Add(a, uint32(oo)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(op)+20))
	oq = *(*int32)(unsafe.Add(a, uint32(c6)))
	if uint32(oq) <= uint32(hm) {
		goto a
	}
	hn = c6 + 8
	if hn != 0 {
		goto bc
	}
	c7 = 4
bd:
	if c7 != 0 {
		goto be
	}
	ho = 4
bf:
	or = *(*int32)(unsafe.Add(a, uint32(hm<<2+ho)))
	c8 = or & -8
bg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	os = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+4)))
	if os != 0 {
		goto bh
	}
	ot = *(*int32)(unsafe.Add(a, uint32(z)))
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	if ov != 25511584 {
		L = z
		goto j
	}
	hq = *(*int32)(unsafe.Add(a, uint32(z+24)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq+32)))
	c9 = *(*int32)(unsafe.Add(a, uint32(hr)+48))
	if c9 == 0 {
		goto a
	}
	ow = *(*int32)(unsafe.Add(a, uint32(hr)+52))
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(ox)+20))
	oy = *(*int32)(unsafe.Add(a, uint32(c9)))
	if uint32(oy) <= uint32(hs) {
		goto a
	}
	ht = c9 + 8
	if ht != 0 {
		goto bi
	}
	da = 4
bj:
	if da != 0 {
		goto bk
	}
	hu = 4
bl:
	oz = *(*int32)(unsafe.Add(a, uint32(hs<<2+hu)))
	hv = oz & -8
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+4)))
	if oA != 0 {
		L = z
		goto j
	}
	oB = *(*int32)(unsafe.Add(a, uint32(hv)))
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(oB)+8)))
	if oC&1 == 0 {
		L = z
		goto j
	}
	uz = *(*int64)(unsafe.Add(a, uint32(hq+16)))
	if uz&7 == 1 {
		L = z
		goto j
	}
	hw = b + 200
	db = *(*int32)(unsafe.Add(a, uint32(av)+48))
	if db != 0 {
		goto bm
	}
bn:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
w:
	pB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	pC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pC
	cu = gg
	goto t
ba:
	cA = l0 + 24
	V = cz
bo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(V)))
	nu = *(*int32)(unsafe.Add(a, uint32(gn)))
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	if nv != 25511608 {
		goto bp
	}
	aX = V
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	gq = *(*int32)(unsafe.Add(a, uint32(aX)))
	nB = *(*int32)(unsafe.Add(a, uint32(gq)))
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	if nC != 25511608 {
		goto aa
	}
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+8)))
	if nD&2 == 0 {
		goto aa
	}
	nE = *(*int32)(unsafe.Add(a, uint32(aX+32)))
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(nE)+4)))
	if nF == 3 {
		goto x
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cA
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gr
	nG = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nG
	gs = *(*int32)(unsafe.Add(a, uint32(l2)))
	cB = *(*int32)(unsafe.Add(a, uint32(gs)+48))
	if cB == gr {
		goto a
	}
	nH = *(*int32)(unsafe.Add(a, uint32(gs)+52))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(nI)+20))
	nJ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if uint32(nJ) <= uint32(gt) {
		goto a
	}
	gu = b + 200
	gv = cB + 8
	if gv != 0 {
		goto br
	}
	cC = 4
bs:
	if cC != 0 {
		goto bt
	}
	gw = 4
bu:
	nK = *(*int32)(unsafe.Add(a, uint32(gt<<2+gw)))
	ar = nK & -8
	gx = *(*int32)(unsafe.Add(a, uint32(ar)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	switch cD - 1 {
	case 0:
		goto bv
	case 1, 2, 3, 6:
		goto bw
	case 4, 5:
		gH = 16777216
		goto bx
	case 7:
		goto by
	default:
	}
D:
	gH = 0
bx:
	m.StepsLeft = c - 1
	nM = Fn5666(m, gu, cD, gx, gH)
	a = m.M
	c = m.StepsLeft
	g = nM
bz:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+236))
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if gI != nQ {
		goto bA
	}
bB:
	ob = *(*int32)(unsafe.Add(a, uint32(b)+160))
	oc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(ob))) = oc
	od = *(*int32)(unsafe.Add(a, uint32(b)+112))
	oe = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(od))) = oe
	of = *(*int32)(unsafe.Add(a, uint32(b)+108))
	au = of
bC:
	hi = *(*int32)(unsafe.Add(a, uint32(au)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	w = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = 0
	if base.B2i32(base.B2i32(w == 25511560)|base.B2i32(w == 25511672)|(base.B2i32(w == 25511648)|base.B2i32(w == 25511608))|(base.B2i32(w == 25511536)|base.B2i32(w == 25511512)|(base.B2i32(w == 25511488)|base.B2i32(w == 25511584))) == hk)&base.B2i32(w != 25511464) == hk {
		goto bD
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(hi)+4)))
	if oh&48 != 0 {
		goto ab
	}
	oi = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if oi != 25500332 {
		goto ab
	}
	oj = *(*int32)(unsafe.Add(a, uint32(au+24)))
	Y = oj
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	hl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y != hl {
		V = Y
		goto bo
	}
	z = hl
	goto bb
x:
	*(*int32)(unsafe.Add(a, uint32(y))) = gm
	au = V
	goto bC
bp:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+4)))
	if nw&48 != 0 {
		goto x
	}
	nx = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if nx != 25500332 {
		goto x
	}
	gp = *(*int32)(unsafe.Add(a, uint32(V+16)))
	ny = *(*int32)(unsafe.Add(a, uint32(gp)))
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	if nA != 25511608 {
		goto x
	}
	aX = gp
	goto bq
br:
	cC = gv
	goto bs
bt:
	gw = cC
	goto bu
F:
	nN = *(*int32)(unsafe.Add(a, uint32(cE)))
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+4))
	m.StepsLeft = c - 1
	nP = Fn5666(m, gu, cD, gx, nO)
	a = m.M
	c = m.StepsLeft
	g = nP
	goto bz
bv:
	gG = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(gG)+4)))
	if nL != 0 {
		goto D
	}
	cE = gG
	goto F
by:
	gC = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if gC != 0 {
		goto bE
	}
bF:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	gy = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if gy != 0 {
		goto bG
	}
bH:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	cE = aY
	goto F
bG:
	aY = gy
bJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+4)))
	if uint32(gz) <= 14 {
		goto bK
	}
bL:
	gB = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if gB != 0 {
		aY = gB
		goto bJ
	}
	goto bH
bK:
	gA = int32(1) << (uint(gz) % 32)
	if gA&19871 != 0 {
		goto bI
	}
	if gA&12384 != 0 {
		goto D
	}
	goto bL
bM:
	cE = aZ
	goto F
bE:
	aZ = gC
bN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+4)))
	if uint32(gD) <= 14 {
		goto bO
	}
bP:
	gF = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if gF != 0 {
		aZ = gF
		goto bN
	}
	goto bF
bO:
	gE = int32(1) << (uint(gD) % 32)
	if gE&19871 != 0 {
		goto bM
	}
	if gE&12384 != 0 {
		goto D
	}
	goto bP
bA:
	gJ = gI
bQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	nR = *(*int32)(unsafe.Add(a, uint32(b)+252))
	nS = *(*int32)(unsafe.Add(a, uint32(nR+gJ<<2)))
	gK = nS & -4
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gK
	nT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	m.StepsLeft = c - 1
	Fn6985(m, b+92, nT, l0, gK)
	a = m.M
	c = m.StepsLeft
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if nU != 0 {
		goto bR
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	if a0&7 == 0 {
		goto bS
	}
	gM = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+236))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if base.B2i32(a0&1 == gM)|base.B2i32(uint32(gN) <= uint32(W)) == gM {
		goto bT
	}
bU:
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	gO = *(*int32)(unsafe.Add(a, uint32(n4+W<<2)))
	if gO&1 != 0 {
		goto bV
	}
	gP = 0
	if base.B2i32(a0&2 == gP)|(base.B2i32(a0&8 == gP)|base.B2i32(uint32(gO) < 4))&base.B2i32(uint32(W) < uint32(gN)) != 0 {
		a1 = W
		goto G
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = n6 + 1
	a1 = W
G:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a1 + 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	if as&16 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+36))
	J = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if n == J {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if as&7 == 0 {
		goto bW
	}
	gR = as & 1
	at = *(*int32)(unsafe.Add(a, uint32(g)+48))
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(g)+42)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if as&2 == 0 {
		goto bX
	}
	g3 = as & 8
	cP = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if gR != 0 {
		goto bY
	}
	if g3 != 0 {
		goto bZ
	}
	c1 = n
	c2 = X + n<<2
	a9 = cP
	ba = at
b0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	he = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 3 < uint32(he) {
		goto b
	}
	if he&1 != 0 {
		goto b1
	}
	if uint32(c1) < uint32(a2) {
		c3 = a9
		c4 = ba
		goto ac
	}
	hg = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = hg
	c3 = hg
	c4 = ba
ac:
	c5 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = c5
	if c5 != J {
		c1 = c5
		c2 = c2 + 4
		a9 = c3
		ba = c4
		goto b0
	}
b:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+236))
	oa = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if hh != oa {
		gJ = hh
		goto bQ
	}
	goto bB
bR:
	nV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	nW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	m.StepsLeft = c - 1
	cF = Fn5450(m, l0, nW, 0)
	a = m.M
	c = m.StepsLeft
	if cF != 0 {
		goto b2
	}
b3:
	nX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	nY = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nY
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n0
	goto w
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cF
	if nV&4 != 0 {
		goto b4
	}
	gL = 8407768
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gL
	m.StepsLeft = c - 1
	Fn11038(m, l0, 36, b+48, 1)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, cF)
	a = m.M
	c = m.StepsLeft
	goto b3
b4:
	gL = 8424367
	goto b5
bS:
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	a1 = n1
	goto G
bT:
	n2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+242)))
	n3 = n2 + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+242)) = uint16(n3)
	goto bU
bV:
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = n5 + 1
	a1 = W
	goto G
bW:
	gQ = n
	cG = X + n<<2
b6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 3 < uint32(n7) {
		goto b
	}
	cH = gQ + 1
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = cH
	if cH != J {
		gQ = cH
		cG = cG + 4
		goto b6
	}
	goto b
bX:
	if gR != 0 {
		goto b7
	}
	gZ = n
	cM = X + n<<2
	cN = at
b8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 3 < uint32(g0) {
		goto b
	}
	if g0&1 != 0 {
		goto b9
	}
	g2 = cN
ca:
	cO = gZ + 1
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = cO
	if cO != J {
		gZ = cO
		cM = cM + 4
		cN = g2
		goto b8
	}
	goto b
b7:
	cI = n
	a3 = X + n<<2
	cJ = at
	cK = gS
cb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gT = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 3 < uint32(gT) {
		goto b
	}
	if uint32(cI) < uint32(a2) {
		goto cc
	}
	gV = cK
	gW = gT
cd:
	if gW&1 != 0 {
		goto ce
	}
	gY = cJ
cf:
	cL = cI + 1
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = cL
	if cL != J {
		cI = cL
		a3 = a3 + 4
		cJ = gY
		cK = gV
		goto cb
	}
	goto b
cc:
	gU = cK + 1
	*(*uint16)(unsafe.Add(a, uint32(g)+42)) = uint16(gU)
	n8 = *(*int32)(unsafe.Add(a, uint32(a3)))
	gV = gU
	gW = n8
	goto cd
ce:
	gX = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = gX
	gY = gX
	goto cf
b9:
	g1 = cN + 1
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = g1
	g2 = g1
	goto ca
bY:
	cQ = n
	a4 = X + n<<2
	a5 = cP
	a6 = at
	cR = gS
cg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 3 < uint32(g4) {
		goto b
	}
	g5 = base.B2i32(uint32(a2) <= uint32(cQ))
	if g5 == 0 {
		goto ch
	}
	g7 = cR
	cS = g4
ci:
	if cS&1 != 0 {
		goto cj
	}
	g9 = 0
	if base.B2i32(g5 == g9)&(base.B2i32(g3 == g9)|base.B2i32(uint32(cS) < 4)) != 0 {
		cT = a5
		cU = a6
		goto ad
	}
	ha = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ha
	cT = ha
	cU = a6
ad:
	cV = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = cV
	if cV != J {
		cQ = cV
		a4 = a4 + 4
		a5 = cT
		a6 = cU
		cR = g7
		goto cg
	}
	goto b
ch:
	g6 = cR + 1
	*(*uint16)(unsafe.Add(a, uint32(g)+42)) = uint16(g6)
	n9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	g7 = g6
	cS = n9
	goto ci
cj:
	g8 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = g8
	cT = a5
	cU = g8
	goto ad
bZ:
	cW = n
	cX = X + n<<2
	a7 = cP
	a8 = at
ck:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hb = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 3 < uint32(hb) {
		goto b
	}
	if hb&1 != 0 {
		goto cl
	}
	if uint32(cW) < uint32(a2) {
		cY = a7
		cZ = a8
		goto ae
	}
	hd = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = hd
	cY = hd
	cZ = a8
ae:
	c0 = cW + 1
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = c0
	if c0 != J {
		cW = c0
		cX = cX + 4
		a7 = cY
		a8 = cZ
		goto ck
	}
	goto b
cl:
	hc = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = hc
	cY = a7
	cZ = hc
	goto ae
b1:
	hf = ba + 1
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = hf
	c3 = a9
	c4 = hf
	goto ac
bD:
	og = *(*int32)(unsafe.Add(a, uint32(au+16)))
	Y = og
	goto E
ab:
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	if ok&2 != 0 {
		Y = 0
		goto E
	}
	ol = *(*int32)(unsafe.Add(a, uint32(hj)+4))
	om = *(*int32)(unsafe.Add(a, uint32(ol)+72))
	Y = om
	goto E
j:
	o0 = *(*int32)(unsafe.Add(a, uint32(L)))
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(o2)+6)))
	if o3&2 != 0 {
		goto cm
	}
cn:
	goto Y
bc:
	c7 = hn
	goto bd
be:
	ho = c7
	goto bf
bh:
	hp = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	if hp != 0 {
		c8 = hp
		goto bg
	}
	L = z
	goto j
bi:
	da = ht
	goto bj
bk:
	hu = da
	goto bl
co:
	hy = db + 8
	if hy != 0 {
		goto cp
	}
	dc = 4
cq:
	if dc != 0 {
		goto cr
	}
	hz = 4
cs:
	oG = *(*int32)(unsafe.Add(a, uint32(hx<<2+hz)))
	aw = oG & -8
	hA = *(*int32)(unsafe.Add(a, uint32(aw)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	switch dd - 1 {
	case 0:
		goto ct
	case 1, 2, 3, 6:
		goto cu
	case 4, 5:
		hK = 16777216
		goto cv
	case 7:
		goto cw
	default:
	}
H:
	hK = 0
cv:
	m.StepsLeft = c - 1
	oI = Fn5666(m, hw, dd, hA, hK)
	a = m.M
	c = m.StepsLeft
	e = oI
cx:
	hL = *(*int32)(unsafe.Add(a, uint32(e)+36))
	oM = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if hL != oM {
		goto cy
	}
cz:
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = oZ
	goto j
bm:
	oD = *(*int32)(unsafe.Add(a, uint32(av)+52))
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(oE)+20))
	oF = *(*int32)(unsafe.Add(a, uint32(db)))
	if uint32(hx) < uint32(oF) {
		goto co
	}
	goto bn
cp:
	dc = hy
	goto cq
cr:
	hz = dc
	goto cs
I:
	oJ = *(*int32)(unsafe.Add(a, uint32(de)))
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+4))
	m.StepsLeft = c - 1
	oL = Fn5666(m, hw, dd, hA, oK)
	a = m.M
	c = m.StepsLeft
	e = oL
	goto cx
ct:
	hJ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(hJ)+4)))
	if oH != 0 {
		goto H
	}
	de = hJ
	goto I
cw:
	hF = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if hF != 0 {
		goto cA
	}
cB:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	hB = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if hB != 0 {
		goto cC
	}
cD:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	de = bb
	goto I
cC:
	bb = hB
cF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+4)))
	if uint32(hC) <= 14 {
		goto cG
	}
cH:
	hE = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if hE != 0 {
		bb = hE
		goto cF
	}
	goto cD
cG:
	hD = int32(1) << (uint(hC) % 32)
	if hD&19871 != 0 {
		goto cE
	}
	if hD&12384 != 0 {
		goto H
	}
	goto cH
cI:
	de = bc
	goto I
cA:
	bc = hF
cJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+4)))
	if uint32(hG) <= 14 {
		goto cK
	}
cL:
	hI = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if hI != 0 {
		bc = hI
		goto cJ
	}
	goto cB
cK:
	hH = int32(1) << (uint(hG) % 32)
	if hH&19871 != 0 {
		goto cI
	}
	if hH&12384 != 0 {
		goto H
	}
	goto cL
cy:
	ax = hL
cM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	oN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[21])))
	hM = *(*int32)(unsafe.Add(a, uint32(oO)+52))
	oP = *(*int32)(unsafe.Add(a, uint32(e)+52))
	hN = oP + ax<<2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	if hM == hO&-4 {
		goto cN
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if bd&7 == 0 {
		goto J
	}
	hQ = 0
	hR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(bd&1 == hQ)|base.B2i32(uint32(hR) <= uint32(ax)) == hQ {
		goto cO
	}
	dg = hO
cP:
	if dg&1 != 0 {
		goto cQ
	}
	hS = 0
	if base.B2i32(bd&2 == hS)|(base.B2i32(bd&8 == hS)|base.B2i32(uint32(dg) < 4))&base.B2i32(uint32(ax) < uint32(hR)) != 0 {
		goto J
	}
	oU = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = oU + 1
J:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ax + 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if ay&16 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+36))
	K = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if o == K {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if ay&7 == 0 {
		goto cR
	}
	hU = ay & 1
	az = *(*int32)(unsafe.Add(a, uint32(e)+48))
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(e)+42)))
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ay&2 == 0 {
		goto cS
	}
	h6 = ay & 8
	dq = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if hU != 0 {
		goto cT
	}
	if h6 != 0 {
		goto cU
	}
	dC = o
	dD = Z + o<<2
	bl = dq
	bm = az
cV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ii = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 3 < uint32(ii) {
		goto c
	}
	if ii&1 != 0 {
		goto cW
	}
	if uint32(dC) < uint32(be) {
		dE = bl
		dF = bm
		goto af
	}
	ik = bl + 1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ik
	dE = ik
	dF = bm
af:
	dG = dC + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = dG
	if dG != K {
		dC = dG
		dD = dD + 4
		bl = dE
		bm = dF
		goto cV
	}
c:
	il = *(*int32)(unsafe.Add(a, uint32(e)+36))
	oY = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if il != oY {
		ax = il
		goto cM
	}
	goto cz
cN:
	hP = 0
	m.StepsLeft = c - 1
	df = Fn5450(m, l0, hM, hP)
	a = m.M
	c = m.StepsLeft
	if df == hP {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8424367
	m.StepsLeft = c - 1
	Fn11038(m, l0, 36, b+32, 1)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, df)
	a = m.M
	c = m.StepsLeft
	goto w
cO:
	oQ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+42)))
	oR = oQ + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+42)) = uint16(oR)
	oS = *(*int32)(unsafe.Add(a, uint32(hN)))
	dg = oS
	goto cP
cQ:
	oT = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = oT + 1
	goto J
cR:
	hT = o
	dh = Z + o<<2
cX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	oV = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 3 < uint32(oV) {
		goto c
	}
	di = hT + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = di
	if di != K {
		hT = di
		dh = dh + 4
		goto cX
	}
	goto c
cS:
	if hU != 0 {
		goto cY
	}
	h2 = o
	dn = Z + o<<2
	do = az
cZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 3 < uint32(h3) {
		goto c
	}
	if h3&1 != 0 {
		goto c0
	}
	h5 = do
c1:
	dp = h2 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = dp
	if dp != K {
		h2 = dp
		dn = dn + 4
		do = h5
		goto cZ
	}
	goto c
cY:
	dj = o
	bf = Z + o<<2
	dk = az
	dl = hV
c2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 3 < uint32(hW) {
		goto c
	}
	if uint32(dj) < uint32(be) {
		goto c3
	}
	hY = dl
	hZ = hW
c4:
	if hZ&1 != 0 {
		goto c5
	}
	h1 = dk
c6:
	dm = dj + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = dm
	if dm != K {
		dj = dm
		bf = bf + 4
		dk = h1
		dl = hY
		goto c2
	}
	goto c
c3:
	hX = dl + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+42)) = uint16(hX)
	oW = *(*int32)(unsafe.Add(a, uint32(bf)))
	hY = hX
	hZ = oW
	goto c4
c5:
	h0 = dk + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = h0
	h1 = h0
	goto c6
c0:
	h4 = do + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = h4
	h5 = h4
	goto c1
cT:
	dr = o
	bg = Z + o<<2
	bh = dq
	bi = az
	ds = hV
c7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 3 < uint32(h7) {
		goto c
	}
	h8 = base.B2i32(uint32(be) <= uint32(dr))
	if h8 == 0 {
		goto c8
	}
	ia = ds
	dt = h7
c9:
	if dt&1 != 0 {
		goto da
	}
	ic = 0
	if base.B2i32(h8 == ic)&(base.B2i32(h6 == ic)|base.B2i32(uint32(dt) < 4)) != 0 {
		du = bh
		dv = bi
		goto ag
	}
	id = bh + 1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = id
	du = id
	dv = bi
ag:
	dw = dr + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = dw
	if dw != K {
		dr = dw
		bg = bg + 4
		bh = du
		bi = dv
		ds = ia
		goto c7
	}
	goto c
c8:
	h9 = ds + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+42)) = uint16(h9)
	oX = *(*int32)(unsafe.Add(a, uint32(bg)))
	ia = h9
	dt = oX
	goto c9
da:
	ib = bi + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ib
	du = bh
	dv = ib
	goto ag
cU:
	dx = o
	dy = Z + o<<2
	bj = dq
	bk = az
db:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ie = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 3 < uint32(ie) {
		goto c
	}
	if ie&1 != 0 {
		goto dc
	}
	if uint32(dx) < uint32(be) {
		dz = bj
		dA = bk
		goto ah
	}
	ih = bj + 1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ih
	dz = ih
	dA = bk
ah:
	dB = dx + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = dB
	if dB != K {
		dx = dB
		dy = dy + 4
		bj = dz
		bk = dA
		goto db
	}
	goto c
dc:
	ig = bk + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ig
	dz = bj
	dA = ig
	goto ah
cW:
	ij = bm + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ij
	dE = bl
	dF = ij
	goto af
dd:
	px = *(*int32)(unsafe.Add(a, uint32(b)+204))
	py = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(px))) = py
	pz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	pA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pA
	goto w
cm:
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = im
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0 + 24
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o4
	in = *(*int32)(unsafe.Add(a, uint32(l2)))
	dH = *(*int32)(unsafe.Add(a, uint32(in)+48))
	if dH == im {
		goto a
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(in)+52))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+8))
	io = *(*int32)(unsafe.Add(a, uint32(o6)+20))
	o7 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if uint32(o7) <= uint32(io) {
		goto a
	}
	ip = b + 212
	iq = dH + 8
	if iq != 0 {
		goto de
	}
	dI = 4
df:
	if dI != 0 {
		goto dg
	}
	ir = 4
dh:
	o8 = *(*int32)(unsafe.Add(a, uint32(io<<2+ir)))
	aA = o8 & -8
	is = *(*int32)(unsafe.Add(a, uint32(aA)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+4)))
	switch dJ - 1 {
	case 0:
		goto di
	case 1, 2, 3, 6:
		goto dj
	case 4, 5:
		iC = 16777216
		goto dk
	case 7:
		goto dl
	default:
	}
K:
	iC = 0
dk:
	m.StepsLeft = c - 1
	pa = Fn5666(m, ip, dJ, is, iC)
	a = m.M
	c = m.StepsLeft
	h = pa
dm:
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 204
	iE = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = iE
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 25488152
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = iD
	iF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	pe = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if iF != pe {
		goto dn
	}
	jf = iD
	jg = iE
do:
	*(*int32)(unsafe.Add(a, uint32(jg))) = jf
	pv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	pw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(pv))) = pw
	goto cn
de:
	dI = iq
	goto df
dg:
	ir = dI
	goto dh
L:
	pb = *(*int32)(unsafe.Add(a, uint32(dK)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+4))
	m.StepsLeft = c - 1
	pd = Fn5666(m, ip, dJ, is, pc)
	a = m.M
	c = m.StepsLeft
	h = pd
	goto dm
di:
	iB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(iB)+4)))
	if o9 != 0 {
		goto K
	}
	dK = iB
	goto L
dl:
	ix = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if ix != 0 {
		goto dp
	}
dq:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	it = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if it != 0 {
		goto dr
	}
ds:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	dK = bn
	goto L
dr:
	bn = it
du:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+4)))
	if uint32(iu) <= 14 {
		goto dv
	}
dw:
	iw = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	if iw != 0 {
		bn = iw
		goto du
	}
	goto ds
dv:
	iv = int32(1) << (uint(iu) % 32)
	if iv&19871 != 0 {
		goto dt
	}
	if iv&12384 != 0 {
		goto K
	}
	goto dw
dx:
	dK = bo
	goto L
dp:
	bo = ix
dy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+4)))
	if uint32(iy) <= 14 {
		goto dz
	}
dA:
	iA = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if iA != 0 {
		bo = iA
		goto dy
	}
	goto dq
dz:
	iz = int32(1) << (uint(iy) % 32)
	if iz&19871 != 0 {
		goto dx
	}
	if iz&12384 != 0 {
		goto K
	}
	goto dA
dn:
	iG = iF
dB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	pf = *(*int32)(unsafe.Add(a, uint32(b)+264))
	iH = 2
	iI = pf + iG<<(uint(iH)%32)
	pg = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = pg & -4
	ph = *(*int32)(unsafe.Add(a, uint32(iI)))
	m.StepsLeft = c - 1
	pi = Fn6517(m, l0, t, b+120, int32(uint32(ph&iH)>>1))
	a = m.M
	c = m.StepsLeft
	if pi == 0 {
		goto dd
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	if bp&7 == 0 {
		goto dC
	}
	iJ = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)+248))
	iK = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if base.B2i32(bp&1 == iJ)|base.B2i32(uint32(iK) <= uint32(aa)) == iJ {
		goto dD
	}
dE:
	pm = *(*int32)(unsafe.Add(a, uint32(b)+264))
	iL = *(*int32)(unsafe.Add(a, uint32(pm+aa<<2)))
	if iL&1 != 0 {
		goto dF
	}
	iM = 0
	if base.B2i32(bp&2 == iM)|(base.B2i32(bp&8 == iM)|base.B2i32(uint32(iL) < 4))&base.B2i32(uint32(aa) < uint32(iK)) != 0 {
		bq = aa
		goto M
	}
	po = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = po + 1
	bq = aa
M:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bq + 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	if aB&16 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+36))
	N = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if p == N {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if aB&7 == 0 {
		goto dG
	}
	iO = aB & 1
	aC = *(*int32)(unsafe.Add(a, uint32(h)+48))
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(h)+42)))
	br = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aB&2 == 0 {
		goto dH
	}
	i0 = aB & 8
	dU = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if iO != 0 {
		goto dI
	}
	if i0 != 0 {
		goto dJ
	}
	d6 = p
	d7 = ab + p<<2
	by = dU
	bz = aC
dK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jb = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 3 < uint32(jb) {
		goto d
	}
	if jb&1 != 0 {
		goto dL
	}
	if uint32(d6) < uint32(br) {
		d8 = by
		d9 = bz
		goto ai
	}
	jd = by + 1
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = jd
	d8 = jd
	d9 = bz
ai:
	ea = d6 + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ea
	if ea != N {
		d6 = ea
		d7 = d7 + 4
		by = d8
		bz = d9
		goto dK
	}
d:
	je = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ps = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if je != ps {
		iG = je
		goto dB
	}
	pt = *(*int32)(unsafe.Add(a, uint32(b)+208))
	pu = *(*int32)(unsafe.Add(a, uint32(b)+204))
	jf = pt
	jg = pu
	goto do
dC:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	bq = pj
	goto M
dD:
	pk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+254)))
	pl = pk + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+254)) = uint16(pl)
	goto dE
dF:
	pn = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = pn + 1
	bq = aa
	goto M
dG:
	iN = p
	dL = ab + p<<2
dM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	pp = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 3 < uint32(pp) {
		goto d
	}
	dM = iN + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = dM
	if dM != N {
		iN = dM
		dL = dL + 4
		goto dM
	}
	goto d
dH:
	if iO != 0 {
		goto dN
	}
	iW = p
	dR = ab + p<<2
	dS = aC
dO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iX = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 3 < uint32(iX) {
		goto d
	}
	if iX&1 != 0 {
		goto dP
	}
	iZ = dS
dQ:
	dT = iW + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = dT
	if dT != N {
		iW = dT
		dR = dR + 4
		dS = iZ
		goto dO
	}
	goto d
dN:
	dN = p
	bs = ab + p<<2
	dO = aC
	dP = iP
dR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 3 < uint32(iQ) {
		goto d
	}
	if uint32(dN) < uint32(br) {
		goto dS
	}
	iS = dP
	iT = iQ
dT:
	if iT&1 != 0 {
		goto dU
	}
	iV = dO
dV:
	dQ = dN + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = dQ
	if dQ != N {
		dN = dQ
		bs = bs + 4
		dO = iV
		dP = iS
		goto dR
	}
	goto d
dS:
	iR = dP + 1
	*(*uint16)(unsafe.Add(a, uint32(h)+42)) = uint16(iR)
	pq = *(*int32)(unsafe.Add(a, uint32(bs)))
	iS = iR
	iT = pq
	goto dT
dU:
	iU = dO + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = iU
	iV = iU
	goto dV
dP:
	iY = dS + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = iY
	iZ = iY
	goto dQ
dI:
	dV = p
	bt = ab + p<<2
	bu = dU
	bv = aC
	dW = iP
dW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 3 < uint32(i1) {
		goto d
	}
	i2 = base.B2i32(uint32(br) <= uint32(dV))
	if i2 == 0 {
		goto dX
	}
	i4 = dW
	dX = i1
dY:
	if dX&1 != 0 {
		goto dZ
	}
	i6 = 0
	if base.B2i32(i2 == i6)&(base.B2i32(i0 == i6)|base.B2i32(uint32(dX) < 4)) != 0 {
		dY = bu
		dZ = bv
		goto aj
	}
	i7 = bu + 1
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = i7
	dY = i7
	dZ = bv
aj:
	d0 = dV + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = d0
	if d0 != N {
		dV = d0
		bt = bt + 4
		bu = dY
		bv = dZ
		dW = i4
		goto dW
	}
	goto d
dX:
	i3 = dW + 1
	*(*uint16)(unsafe.Add(a, uint32(h)+42)) = uint16(i3)
	pr = *(*int32)(unsafe.Add(a, uint32(bt)))
	i4 = i3
	dX = pr
	goto dY
dZ:
	i5 = bv + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = i5
	dY = bu
	dZ = i5
	goto aj
dJ:
	d1 = p
	d2 = ab + p<<2
	bw = dU
	bx = aC
d0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 3 < uint32(i8) {
		goto d
	}
	if i8&1 != 0 {
		goto d1
	}
	if uint32(d1) < uint32(br) {
		d3 = bw
		d4 = bx
		goto ak
	}
	ja = bw + 1
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ja
	d3 = ja
	d4 = bx
ak:
	d5 = d1 + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = d5
	if d5 != N {
		d1 = d5
		d2 = d2 + 4
		bw = d3
		bx = d4
		goto d0
	}
	goto d
d1:
	i9 = bx + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = i9
	d3 = bw
	d4 = i9
	goto ak
dL:
	jc = bz + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = jc
	d8 = by
	d9 = jc
	goto ai
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0 + 24
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jj
	pM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pM
	jk = *(*int32)(unsafe.Add(a, uint32(l2)))
	ec = *(*int32)(unsafe.Add(a, uint32(jk)+48))
	if ec == jj {
		goto a
	}
	pN = *(*int32)(unsafe.Add(a, uint32(jk)+52))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(pO)+20))
	pP = *(*int32)(unsafe.Add(a, uint32(ec)))
	if uint32(pP) <= uint32(jl) {
		goto a
	}
	jm = b + 212
	jn = ec + 8
	if jn != 0 {
		goto d3
	}
	ed = 4
d4:
	if ed != 0 {
		goto d5
	}
	jo = 4
d6:
	pQ = *(*int32)(unsafe.Add(a, uint32(jl<<2+jo)))
	aD = pQ & -8
	jp = *(*int32)(unsafe.Add(a, uint32(aD)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	switch ee - 1 {
	case 0:
		goto d7
	case 1, 2, 3, 6:
		goto d8
	case 4, 5:
		jz = 16777216
		goto d9
	case 7:
		goto ea
	default:
	}
N:
	jz = 0
d9:
	m.StepsLeft = c - 1
	pS = Fn5666(m, jm, ee, jp, jz)
	a = m.M
	c = m.StepsLeft
	d = pS
eb:
	pW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 204
	bC = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 25488152
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = pW
	B = *(*int32)(unsafe.Add(a, uint32(b)+248))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if B == aE {
		D = B
		G = aE
		goto k
	}
	pX = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(pX) {
		D = B
		G = aE
		goto k
	}
	pY = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(B) < uint32(pY) {
		D = B
		G = aE
		goto k
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if uint32(pZ) <= uint32(B) {
		D = B
		G = aE
		goto k
	}
	jA = B
ec:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	p1 = *(*int32)(unsafe.Add(a, uint32(p0+jA<<2)))
	jB = p1 & -4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jB
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.StepsLeft = c - 1
	Fn6985(m, b+112, p2, l0, jB)
	a = m.M
	c = m.StepsLeft
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	if p3 != 0 {
		goto ed
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(p9)+6)))
	if qa&2 != 0 {
		goto ee
	}
ef:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	if bD&7 == 0 {
		goto eg
	}
	jF = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+248))
	jG = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if base.B2i32(bD&1 == jF)|base.B2i32(uint32(jG) <= uint32(ac)) == jF {
		goto eh
	}
ei:
	qi = *(*int32)(unsafe.Add(a, uint32(b)+264))
	jH = *(*int32)(unsafe.Add(a, uint32(qi+ac<<2)))
	if jH&1 != 0 {
		goto ej
	}
	jI = 0
	if base.B2i32(bD&2 == jI)|(base.B2i32(bD&8 == jI)|base.B2i32(uint32(jH) < 4))&base.B2i32(uint32(ac) < uint32(jG)) != 0 {
		bE = ac
		goto O
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = qk + 1
	bE = ac
O:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bE + 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if aF&16 == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	O = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if q == O {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if aF&7 == 0 {
		goto ek
	}
	jK = aF & 1
	aG = *(*int32)(unsafe.Add(a, uint32(d)+48))
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+42)))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aF&2 == 0 {
		goto el
	}
	jW = aF & 8
	eq = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if jK != 0 {
		goto em
	}
	if jW != 0 {
		goto en
	}
	eC = q
	eD = ad + q<<2
	bM = eq
	bN = aG
eo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 3 < uint32(j7) {
		goto e
	}
	if j7&1 != 0 {
		goto ep
	}
	if uint32(eC) < uint32(bF) {
		eE = bM
		eF = bN
		goto al
	}
	j9 = bM + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = j9
	eE = j9
	eF = bN
al:
	eG = eC + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = eG
	if eG != O {
		eC = eG
		eD = eD + 4
		bM = eE
		bN = eF
		goto eo
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+248))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if C == aH {
		D = C
		G = aH
		goto k
	}
	qo = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(C) < uint32(qo) {
		D = C
		G = aH
		goto k
	}
	qp = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(C) < uint32(qp) {
		D = C
		G = aH
		goto k
	}
	qq = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if uint32(C) < uint32(qq) {
		jA = C
		goto ec
	}
	D = C
	G = aH
k:
	if D != G {
		goto eq
	}
er:
	ro = *(*int32)(unsafe.Add(a, uint32(b)+204))
	rp = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(ro))) = rp
	goto Y
aM:
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+8)))
	if pE&2 == 0 {
		goto d2
	}
	goto aN
aO:
	pF = *(*int32)(unsafe.Add(a, uint32(A+16)))
	A = pF
	goto s
V:
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+6)))
	if pJ&2 != 0 {
		A = 0
		goto s
	}
	pK = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+72))
	A = pL
	goto s
d3:
	ed = jn
	goto d4
d5:
	jo = ed
	goto d6
P:
	pT = *(*int32)(unsafe.Add(a, uint32(ef)))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+4))
	m.StepsLeft = c - 1
	pV = Fn5666(m, jm, ee, jp, pU)
	a = m.M
	c = m.StepsLeft
	d = pV
	goto eb
d7:
	jy = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(jy)+4)))
	if pR != 0 {
		goto N
	}
	ef = jy
	goto P
ea:
	ju = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if ju != 0 {
		goto es
	}
et:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	jq = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if jq != 0 {
		goto eu
	}
ev:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	ef = bA
	goto P
eu:
	bA = jq
ex:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+4)))
	if uint32(jr) <= 14 {
		goto ey
	}
ez:
	jt = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if jt != 0 {
		bA = jt
		goto ex
	}
	goto ev
ey:
	js = int32(1) << (uint(jr) % 32)
	if js&19871 != 0 {
		goto ew
	}
	if js&12384 != 0 {
		goto N
	}
	goto ez
eA:
	ef = bB
	goto P
es:
	bB = ju
eB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+4)))
	if uint32(jv) <= 14 {
		goto eC
	}
eD:
	jx = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if jx != 0 {
		bB = jx
		goto eB
	}
	goto et
eC:
	jw = int32(1) << (uint(jv) % 32)
	if jw&19871 != 0 {
		goto eA
	}
	if jw&12384 != 0 {
		goto N
	}
	goto eD
ed:
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jC = 0
	m.StepsLeft = c - 1
	eg = Fn5450(m, l0, p5, jC)
	a = m.M
	c = m.StepsLeft
	if eg == jC {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eg
	if p4&4 != 0 {
		goto eE
	}
	jD = 8407768
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jD
	m.StepsLeft = c - 1
	Fn11038(m, l0, 36, b+16, 1)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, eg)
	a = m.M
	c = m.StepsLeft
	goto u
eE:
	jD = 8424367
	goto eF
ee:
	qb = *(*int32)(unsafe.Add(a, uint32(b)+264))
	qc = *(*int32)(unsafe.Add(a, uint32(b)+248))
	jE = 2
	qd = *(*int32)(unsafe.Add(a, uint32(qb+qc<<(uint(jE)%32))))
	m.StepsLeft = c - 1
	qe = Fn6517(m, l0, t, b+108, int32(uint32(qd&jE)>>1))
	a = m.M
	c = m.StepsLeft
	if qe == 0 {
		goto u
	}
	goto ef
eg:
	qf = *(*int32)(unsafe.Add(a, uint32(b)+248))
	bE = qf
	goto O
eh:
	qg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+254)))
	qh = qg + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+254)) = uint16(qh)
	goto ei
ej:
	qj = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = qj + 1
	bE = ac
	goto O
ek:
	jJ = q
	eh = ad + q<<2
eG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ql = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 3 < uint32(ql) {
		goto e
	}
	ei = jJ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ei
	if ei != O {
		jJ = ei
		eh = eh + 4
		goto eG
	}
	goto e
el:
	if jK != 0 {
		goto eH
	}
	jS = q
	en = ad + q<<2
	eo = aG
eI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jT = *(*int32)(unsafe.Add(a, uint32(en)))
	if 3 < uint32(jT) {
		goto e
	}
	if jT&1 != 0 {
		goto eJ
	}
	jV = eo
eK:
	ep = jS + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ep
	if ep != O {
		jS = ep
		en = en + 4
		eo = jV
		goto eI
	}
	goto e
eH:
	ej = q
	bG = ad + q<<2
	ek = aG
	el = jL
eL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 3 < uint32(jM) {
		goto e
	}
	if uint32(ej) < uint32(bF) {
		goto eM
	}
	jO = el
	jP = jM
eN:
	if jP&1 != 0 {
		goto eO
	}
	jR = ek
eP:
	em = ej + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = em
	if em != O {
		ej = em
		bG = bG + 4
		ek = jR
		el = jO
		goto eL
	}
	goto e
eM:
	jN = el + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(jN)
	qm = *(*int32)(unsafe.Add(a, uint32(bG)))
	jO = jN
	jP = qm
	goto eN
eO:
	jQ = ek + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jQ
	jR = jQ
	goto eP
eJ:
	jU = eo + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jU
	jV = jU
	goto eK
em:
	er = q
	bH = ad + q<<2
	bI = eq
	bJ = aG
	es = jL
eQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 3 < uint32(jX) {
		goto e
	}
	jY = base.B2i32(uint32(bF) <= uint32(er))
	if jY == 0 {
		goto eR
	}
	j0 = es
	et = jX
eS:
	if et&1 != 0 {
		goto eT
	}
	j2 = 0
	if base.B2i32(jY == j2)&(base.B2i32(jW == j2)|base.B2i32(uint32(et) < 4)) != 0 {
		eu = bI
		ev = bJ
		goto am
	}
	j3 = bI + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = j3
	eu = j3
	ev = bJ
am:
	ew = er + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ew
	if ew != O {
		er = ew
		bH = bH + 4
		bI = eu
		bJ = ev
		es = j0
		goto eQ
	}
	goto e
eR:
	jZ = es + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(jZ)
	qn = *(*int32)(unsafe.Add(a, uint32(bH)))
	j0 = jZ
	et = qn
	goto eS
eT:
	j1 = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = j1
	eu = bI
	ev = j1
	goto am
en:
	ex = q
	ey = ad + q<<2
	bK = eq
	bL = aG
eU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 3 < uint32(j4) {
		goto e
	}
	if j4&1 != 0 {
		goto eV
	}
	if uint32(ex) < uint32(bF) {
		ez = bK
		eA = bL
		goto an
	}
	j6 = bK + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = j6
	ez = j6
	eA = bL
an:
	eB = ex + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = eB
	if eB != O {
		ex = eB
		ey = ey + 4
		bK = ez
		bL = eA
		goto eU
	}
	goto e
eV:
	j5 = bL + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = j5
	ez = bK
	eA = j5
	goto an
ep:
	j8 = bN + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = j8
	eE = bM
	eF = j8
	goto al
eq:
	ae = b + 128
	ka = b + 168
	P = D
eW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	qr = *(*int32)(unsafe.Add(a, uint32(b)+264))
	qs = *(*int32)(unsafe.Add(a, uint32(qr+P<<2)))
	eH = qs & -4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eH
	aI = 0
	qt = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(P) < uint32(qt) {
		af = aI
		goto p
	}
	qu = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(P) < uint32(qu) {
		af = aI
		goto p
	}
	qv = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if uint32(P) < uint32(qv) {
		af = aI
		goto p
	}
	qw = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if uint32(P) < uint32(qw) {
		af = aI
		goto p
	}
	qx = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if uint32(qx) <= uint32(P) {
		af = aI
		goto p
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	af = base.B2i32(qy&32 == 0)
p:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eH
	qz = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qz
	qA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.StepsLeft = c - 1
	Fn6985(m, b+112, qA, l0, eH)
	a = m.M
	c = m.StepsLeft
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if base.B2i32(m3&1095216660480 == 0) == 0 {
		goto eX
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	qB = *(*int32)(unsafe.Add(a, uint32(eI)))
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+4))
	if qC&16 != 0 {
		goto eY
	}
	ke = eI
eZ:
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = cv
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = cv
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = cv
	*(*int64)(unsafe.Add(a, uint32(ae))) = cv
	qF = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = b + 112 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25377396
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = qF
	qG = *(*int32)(unsafe.Add(a, uint32(ke)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	kf = *(*int32)(unsafe.Add(a, uint32(qI)+20))
	if kf != 0 {
		goto e0
	}
e1:
	m.StepsLeft = c - 1
	qJ = Fn7007(m, l0, t, ka, ae)
	a = m.M
	c = m.StepsLeft
	if qJ != 0 {
		goto ao
	}
	goto X
h:
	rc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(rc))) = rd
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	if bS&7 == 0 {
		goto e2
	}
	kM = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)+248))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if base.B2i32(bS&1 == kM)|base.B2i32(uint32(kN) <= uint32(ag)) == kM {
		goto e3
	}
e4:
	rh = *(*int32)(unsafe.Add(a, uint32(b)+264))
	kO = *(*int32)(unsafe.Add(a, uint32(rh+ag<<2)))
	if kO&1 != 0 {
		goto e5
	}
	kP = 0
	if base.B2i32(bS&2 == kP)|(base.B2i32(bS&8 == kP)|base.B2i32(uint32(kO) < 4))&base.B2i32(uint32(ag) < uint32(kN)) != 0 {
		bT = ag
		goto Q
	}
	rj = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = rj + 1
	bT = ag
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bT + 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if aK&16 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if r == Q {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if aK&7 == 0 {
		goto e6
	}
	kR = aK & 1
	aL = *(*int32)(unsafe.Add(a, uint32(d)+48))
	kS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+42)))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aK&2 == 0 {
		goto e7
	}
	k3 = aK & 8
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if kR != 0 {
		goto e8
	}
	if k3 != 0 {
		goto e9
	}
	fe = r
	ff = ah + r<<2
	b1 = e2
	b2 = aL
fa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	le = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 3 < uint32(le) {
		goto f
	}
	if le&1 != 0 {
		goto fb
	}
	if uint32(fe) < uint32(bU) {
		fg = b1
		fh = b2
		goto ap
	}
	lg = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = lg
	fg = lg
	fh = b2
ap:
	fi = fe + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = fi
	if fi != Q {
		fe = fi
		ff = ff + 4
		b1 = fg
		b2 = fh
		goto fa
	}
f:
	lh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	rn = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if lh != rn {
		P = lh
		goto eW
	}
	goto er
fc:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8612294
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	rb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kL = 0
	m.StepsLeft = c - 1
	eS = Fn5450(m, l0, rb, kL)
	a = m.M
	c = m.StepsLeft
	if eS == kL {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eS
	*(*int32)(unsafe.Add(a, uint32(b))) = kK
	m.StepsLeft = c - 1
	Fn11038(m, l0, 36, b, 1)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, eS)
	a = m.M
	c = m.StepsLeft
	goto A
eX:
	kb = 0
	m4 = m3 & 4
	if af^base.I32_wrap_i64(int64(uint64(m4)>>2)) != 0 {
		goto fd
	}
	kc = kb
fe:
	if kc != 0 {
		goto h
	}
	if m4 != 0 {
		goto ff
	}
	kd = 8407768
fg:
	kK = kd
	goto aq
fd:
	kc = base.B2i32(cy < kb)
	goto fe
ff:
	kd = 8424367
	goto fg
ar:
	kK = 8394795
	goto aq
ao:
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if q5 != 0 {
		goto fh
	}
fi:
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q8
	goto h
fj:
	m.StepsLeft = c - 1
	q4 = m.T0[kg].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, t, ka, ae)
	a = m.M
	c = m.StepsLeft
	if q4 == 0 {
		goto X
	}
	goto ao
fk:
	if ge&1 == 0 {
		goto ar
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	qK = *(*int32)(unsafe.Add(a, uint32(bO)))
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(qM)+6)))
	if qN&2 == 0 {
		goto h
	}
	kh = *(*int32)(unsafe.Add(a, uint32(bO+56)))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+1032))
	if ki == -1 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(kh)+1032)) = ki + 1
	qO = *(*int32)(unsafe.Add(a, uint32(bO)))
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(qO)+9)))
	if qP&128 == 0 {
		goto h
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	m.StepsLeft = c - 1
	Fn7027(m, b+112, qQ+2448, b+92)
	a = m.M
	c = m.StepsLeft
	kj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if kj == 0 {
		goto h
	}
	qR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	if uint32(qS) <= 1 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(kj)+4))
	if k == 0 {
		goto h
	}
	eJ = base.I32_wrap_i64(ge)
	kk = int32(uint32(eJ) >> 12)
	qT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(qT) <= uint32(kk) {
		goto h
	}
	qU = *(*int32)(unsafe.Add(a, uint32(k)))
	qV = *(*int32)(unsafe.Add(a, uint32(qU+kk<<2)))
	if int32(uint32(qV)>>(uint(int32(uint32(eJ)>>7)&30)%32))&3 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	kl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if kl != -1 {
		goto fl
	}
fm:
	qW = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if qW == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	km = -2
	eK = int32(uint32(eJ) >> 8)
	kn = eK * -1640531527
	if uint32(kn) <= 1 {
		goto fn
	}
	bP = kn & km
fo:
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	eL = int32(uint32(bP) >> (uint(ko) % 32))
	kp = aJ + eL<<2
	eM = *(*int32)(unsafe.Add(a, uint32(kp)))
	if eM == 0 {
		goto m
	}
	kq = 32 - ko
	if aJ != 0 {
		goto fp
	}
	kr = 0
fq:
	ks = aJ + kr<<2
	if bP == eM&-2 {
		goto fr
	}
fs:
	ku = -1
	kv = int32(int64(ku<<(uint(kq)%32)) ^ int64(ku))
	kw = kv & (eL + 1)
	kx = aJ + kw<<2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	if ky == 0 {
		goto m
	}
	eN = 2
	kz = kx
	eO = ky
	eP = kw
ft:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bP == eO&-2 {
		goto fu
	}
fv:
	kB = (eN + eP) & kv
	kC = aJ + kB<<2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	if kD != 0 {
		eN = eN + 1
		kz = kC
		eO = kD
		eP = kB
		goto ft
	}
m:
	goto h
eY:
	qD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m.StepsLeft = c - 1
	Fn6985(m, b+112, eI, l0, qD)
	a = m.M
	c = m.StepsLeft
	ge = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if ge&1095216660480 != 0 {
		goto fk
	}
	qE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ke = qE
	goto eZ
e0:
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+20))
	if kg != 0 {
		goto fj
	}
	goto e1
fl:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = kl + 1
	goto fm
fn:
	bP = km
	goto fo
fp:
	kr = int32(1) << (uint(kq) % 32)
	goto fq
as:
	if uint32(kE) < 2 {
		goto m
	}
	eR = eQ + 4
	m.StepsLeft = c - 1
	Fn6677(m, eR, l0, 8394828)
	a = m.M
	c = m.StepsLeft
	kF = eQ + 16
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if qZ&1 != 0 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	kH = *(*int32)(unsafe.Add(a, uint32(eR)))
	if kF == kH {
		goto at
	}
	m.StepsLeft = c - 1
	Fn1062(m, kH)
	a = m.M
	c = m.StepsLeft
at:
	q1 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	kI = 1
	kJ = q1 - kI
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = kJ
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	q3 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if q3 != 0 {
		goto fx
	}
	bR = 0
fy:
	if base.B2i32(uint32(bR) < 5)|base.B2i32(uint32(int32(uint32(bR)>>2)) < uint32(kJ)) != 0 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn7020(m, k+16, int32(uint32(bR)>>1))
	a = m.M
	c = m.StepsLeft
	goto m
fr:
	kt = ks + eL<<5
	qX = *(*int32)(unsafe.Add(a, uint32(kt)))
	if qX == eK {
		bQ = kp
		eQ = kt
		kE = eM
		goto as
	}
	goto fs
fu:
	kA = ks + eP<<5
	qY = *(*int32)(unsafe.Add(a, uint32(kA)))
	if qY == eK {
		bQ = kz
		eQ = kA
		kE = eO
		goto as
	}
	goto fv
fw:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 1
	kG = *(*int32)(unsafe.Add(a, uint32(eR)))
	if kF != kG {
		goto fz
	}
fA:
	q0 = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = q0 + 1
	goto at
fz:
	m.StepsLeft = c - 1
	Fn1062(m, kG)
	a = m.M
	c = m.StepsLeft
	goto fA
fx:
	bR = kI << (uint(32-q2) % 32)
	goto fy
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25377396
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ra = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(q9))) = ra
	goto ar
fh:
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if q6&2 == 0 {
		goto fB
	}
	goto fi
e2:
	re = *(*int32)(unsafe.Add(a, uint32(b)+248))
	bT = re
	goto Q
e3:
	rf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+254)))
	rg = rf + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+254)) = uint16(rg)
	goto e4
e5:
	ri = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ri + 1
	bT = ag
	goto Q
e6:
	kQ = r
	eT = ah + r<<2
fC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	rk = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 3 < uint32(rk) {
		goto f
	}
	eU = kQ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = eU
	if eU != Q {
		kQ = eU
		eT = eT + 4
		goto fC
	}
	goto f
e7:
	if kR != 0 {
		goto fD
	}
	kZ = r
	eZ = ah + r<<2
	e0 = aL
fE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 3 < uint32(k0) {
		goto f
	}
	if k0&1 != 0 {
		goto fF
	}
	k2 = e0
fG:
	e1 = kZ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e1
	if e1 != Q {
		kZ = e1
		eZ = eZ + 4
		e0 = k2
		goto fE
	}
	goto f
fD:
	eV = r
	bV = ah + r<<2
	eW = aL
	eX = kS
fH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kT = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 3 < uint32(kT) {
		goto f
	}
	if uint32(eV) < uint32(bU) {
		goto fI
	}
	kV = eX
	kW = kT
fJ:
	if kW&1 != 0 {
		goto fK
	}
	kY = eW
fL:
	eY = eV + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = eY
	if eY != Q {
		eV = eY
		bV = bV + 4
		eW = kY
		eX = kV
		goto fH
	}
	goto f
fI:
	kU = eX + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(kU)
	rl = *(*int32)(unsafe.Add(a, uint32(bV)))
	kV = kU
	kW = rl
	goto fJ
fK:
	kX = eW + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = kX
	kY = kX
	goto fL
fF:
	k1 = e0 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = k1
	k2 = k1
	goto fG
e8:
	e3 = r
	bW = ah + r<<2
	bX = e2
	bY = aL
	e4 = kS
fM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 3 < uint32(k4) {
		goto f
	}
	k5 = base.B2i32(uint32(bU) <= uint32(e3))
	if k5 == 0 {
		goto fN
	}
	k7 = e4
	e5 = k4
fO:
	if e5&1 != 0 {
		goto fP
	}
	k9 = 0
	if base.B2i32(k5 == k9)&(base.B2i32(k3 == k9)|base.B2i32(uint32(e5) < 4)) != 0 {
		e6 = bX
		e7 = bY
		goto au
	}
	la = bX + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = la
	e6 = la
	e7 = bY
au:
	e8 = e3 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e8
	if e8 != Q {
		e3 = e8
		bW = bW + 4
		bX = e6
		bY = e7
		e4 = k7
		goto fM
	}
	goto f
fN:
	k6 = e4 + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(k6)
	rm = *(*int32)(unsafe.Add(a, uint32(bW)))
	k7 = k6
	e5 = rm
	goto fO
fP:
	k8 = bY + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = k8
	e6 = bX
	e7 = k8
	goto au
e9:
	e9 = r
	fa = ah + r<<2
	bZ = e2
	b0 = aL
fQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lb = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 3 < uint32(lb) {
		goto f
	}
	if lb&1 != 0 {
		goto fR
	}
	if uint32(e9) < uint32(bU) {
		fb = bZ
		fc = b0
		goto av
	}
	ld = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ld
	fb = ld
	fc = b0
av:
	fd = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = fd
	if fd != Q {
		e9 = fd
		fa = fa + 4
		bZ = fb
		b0 = fc
		goto fQ
	}
	goto f
fR:
	lc = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = lc
	fb = bZ
	fc = lc
	goto av
fb:
	lf = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = lf
	fg = b1
	fh = lf
	goto ap
aQ:
	fk = ll
	goto aR
aS:
	lm = fk
	goto aT
R:
	ry = *(*int32)(unsafe.Add(a, uint32(fm)))
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+4))
	m.StepsLeft = c - 1
	rA = Fn5666(m, lk, fl, ln, rz)
	a = m.M
	c = m.StepsLeft
	f = rA
	goto aY
aU:
	lw = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(lw)+4)))
	if rw != 0 {
		goto B
	}
	fm = lw
	goto R
aX:
	ls = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if ls != 0 {
		goto fS
	}
fT:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	lo = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if lo != 0 {
		goto fU
	}
fV:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
fW:
	fm = b3
	goto R
fU:
	b3 = lo
fX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+4)))
	if uint32(lp) <= 14 {
		goto fY
	}
fZ:
	lr = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	if lr != 0 {
		b3 = lr
		goto fX
	}
	goto fV
fY:
	lq = int32(1) << (uint(lp) % 32)
	if lq&19871 != 0 {
		goto fW
	}
	if lq&12384 != 0 {
		goto B
	}
	goto fZ
f0:
	fm = b4
	goto R
fS:
	b4 = ls
f1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+4)))
	if uint32(lt) <= 14 {
		goto f2
	}
f3:
	lv = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	if lv != 0 {
		b4 = lv
		goto f1
	}
	goto fT
f2:
	lu = int32(1) << (uint(lt) % 32)
	if lu&19871 != 0 {
		goto f0
	}
	if lu&12384 != 0 {
		goto B
	}
	goto f3
v:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8604440
	base.Wasm_trap_unreachable()
	for {
	}
i:
	tb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(tb))) = tc
	td = *(*int32)(unsafe.Add(a, uint32(b)+204))
	te = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(td))) = te
	tf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 200 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 25500392
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = tf
	fY = l0 + 52
	fZ = l0 + 48
	an = b + 120
	f0 = b + 236
	cr = b + 224
	ao = b + 216
	mF = 0
	f1 = mF
	f2 = mF
f4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tg = *(*int32)(unsafe.Add(a, uint32(l2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(tg)+48))
	if f3 == 0 {
		goto aw
	}
	th = *(*int32)(unsafe.Add(a, uint32(f3)))
	if uint32(th) <= uint32(f2) {
		goto aw
	}
	mG = f3 + 8
	if mG != 0 {
		goto f5
	}
	f4 = 4
f6:
	if f4 != 0 {
		goto f7
	}
	mH = 4
f8:
	f5 = *(*int32)(unsafe.Add(a, uint32(mH+f1)))
	mI = 7
	if f5&mI == mI {
		goto f9
	}
ga:
	cs = f5 & -8
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cs
	ap = 0
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(cs+17))))
	if tj&24 != 0 {
		goto gb
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(cs+40)))
	if m8&-4294967296 != -523986010112 {
		goto gc
	}
	mJ = 0
gd:
	mK = mJ
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mK
	tk = *(*int32)(unsafe.Add(a, uint32(cs)))
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	tm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tm
	tn = *(*int32)(unsafe.Add(a, uint32(tl)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = tn
	mL = b + 112
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = mL
	to = m.G0
	j = to - 32
	m.G0 = j
	mM = *(*int32)(unsafe.Add(a, uint32(ao)))
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(mM+16))))
	tq = *(*int32)(unsafe.Add(a, uint32(mM)))
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	tt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j + 8
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = tt
	mN = int32(uint32(tp)>>3) & 1
	mO = *(*int32)(unsafe.Add(a, uint32(an)))
	tu = *(*int32)(unsafe.Add(a, uint32(ao)))
	mP = *(*int32)(unsafe.Add(a, uint32(tu)))
	tv = *(*int32)(unsafe.Add(a, uint32(mP)))
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+8))
	if mO == tw {
		goto gf
	}
	tx = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if mN != 0 {
		goto gg
	}
	mQ = 4
gh:
	mR = 0
	m.StepsLeft = c - 1
	mS = Fn5881(m, l0, ts, tx, mO, mQ, mR)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = mS
	if mS == mR {
		goto ax
	}
gi:
	mT = 0
	m.StepsLeft = c - 1
	aq = Fn3237(m, l0, mN, mT, j+16)
	a = m.M
	c = m.StepsLeft
	if aq == mT {
		goto ax
	}
	mU = 16
	f6 = aq + mU
	ty = *(*int32)(unsafe.Add(a, uint32(ao)))
	uB = int64(*(*uint16)(unsafe.Add(a, uint32(ty+18))))
	m9 = uB << 16
	uC = int64(*(*uint16)(unsafe.Add(a, uint32(f6))))
	na = -541165879296
	*(*int64)(unsafe.Add(a, uint32(f6))) = m9 | uC | na
	tz = *(*int32)(unsafe.Add(a, uint32(ao)))
	uD = int64(*(*uint16)(unsafe.Add(a, uint32(tz+mU))))
	*(*int64)(unsafe.Add(a, uint32(f6))) = m9 | uD | na
	tA = *(*int32)(unsafe.Add(a, uint32(ao)))
	nb = *(*int64)(unsafe.Add(a, uint32(tA+40)))
	if nb&-4294967296 == -523986010112 {
		goto ay
	}
	nc = nb & 4294967295
	if nc == 0 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = nc | -489626271744
	m.StepsLeft = c - 1
	Fn1206(m, aq, 3, j+24)
	a = m.M
	c = m.StepsLeft
ay:
	tB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	tC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(tB))) = tC
	mV = 32
	tD = *(*int32)(unsafe.Add(a, uint32(ao)))
	uE = int64(*(*uint32)(unsafe.Add(a, uint32(tD+mV))))
	*(*int64)(unsafe.Add(a, uint32(aq+mV))) = uE
	nd = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	if nd == 0 {
		goto gj
	}
	ne = nd | -498216206336
gk:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ne
	m.StepsLeft = c - 1
	Fn1206(m, aq, 1, j+8)
	a = m.M
	c = m.StepsLeft
	f7 = aq
gl:
	m.G0 = j + 32
	tG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	tH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(tG))) = tH
	if f7 == 0 {
		U = ap
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = base.I64_extend_i32_u(f7) | -498216206336
	mW = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+164)) = uint16(mW)
	tI = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = tI
	tJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = mL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tJ
	m.StepsLeft = c - 1
	tK = Fn6853(m, l0, t, an, b+232, b+160)
	a = m.M
	c = m.StepsLeft
	tL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	tM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(tL))) = tM
	if tK == mW {
		U = ap
		goto n
	}
	mX = 1
	tN = *(*int32)(unsafe.Add(a, uint32(l2)))
	f8 = *(*int32)(unsafe.Add(a, uint32(tN)+40))
	if f8&mX != 0 {
		goto gm
	}
	f9 = 5
gn:
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	if tO != 0 {
		goto gp
	}
gq:
	tP = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = tP
	tQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tQ
	m.StepsLeft = c - 1
	tR = Fn6838(m, l0, t, an, cr, f9)
	a = m.M
	c = m.StepsLeft
	tS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	tT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(tS))) = tT
	if tR != 0 {
		goto y
	}
	U = ap
n:
	ul = *(*int32)(unsafe.Add(a, uint32(b)+204))
	um = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(ul))) = um
	cu = U
	goto t
gr:
	if S == 0 {
		goto i
	}
	mu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(mv)+9)))
	if s0&128 == 0 {
		goto i
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(mv&-1048576)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mu
	m.StepsLeft = c - 1
	Fn7027(m, b+112, s1+2448, b+100)
	a = m.M
	c = m.StepsLeft
	mw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if mw == 0 {
		goto i
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	if uint32(s3) <= 1 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(mw)+4))
	if F == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1
	mx = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if mx != -1 {
		goto gs
	}
gt:
	my = 0
	I = *(*int32)(unsafe.Add(a, uint32(F)+24))
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	mz = int32(1) << (uint(32-s4) % 32)
	if I != 0 {
		goto gu
	}
	ck = my
gv:
	fV = I + ck<<2
	cl = fV + ck<<5
	if I == 0 {
		cm = my
		aT = fV
		goto S
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1 < uint32(s5) {
		cm = I
		aT = fV
		goto S
	}
	aR = ck<<2 + I + 32
	aS = I + 4
gw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(cl) <= uint32(aR) {
		cm = aS
		aT = aR
		goto S
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(s6) < 2 {
		aR = aR + 32
		aS = aS + 4
		goto gw
	}
	cm = aS
	aT = aR
S:
	if aT != cl {
		goto gx
	}
	co = I
	fX = mz
gy:
	if co != 0 {
		goto gz
	}
gA:
	*(*int64)(unsafe.Add(a, uint32(F)+28)) = 0
	goto i
l:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	if b9&7 == 0 {
		goto gB
	}
	lU = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)+248))
	lV = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if base.B2i32(b9&1 == lU)|base.B2i32(uint32(lV) <= uint32(al)) == lU {
		goto gC
	}
gD:
	sT = *(*int32)(unsafe.Add(a, uint32(b)+264))
	lW = *(*int32)(unsafe.Add(a, uint32(sT+al<<2)))
	if lW&1 != 0 {
		goto gE
	}
	lX = 0
	if base.B2i32(b9&2 == lX)|(base.B2i32(b9&8 == lX)|base.B2i32(uint32(lW) < 4))&base.B2i32(uint32(al) < uint32(lV)) != 0 {
		ca = al
		goto T
	}
	sV = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = sV + 1
	ca = al
T:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ca + 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if aP&16 == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+36))
	T = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if s == T {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if aP&7 == 0 {
		goto gF
	}
	lZ = aP & 1
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+48))
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+42)))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aP&2 == 0 {
		goto gG
	}
	mf = aP & 8
	fE = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if lZ != 0 {
		goto gH
	}
	if mf != 0 {
		goto gI
	}
	fQ = s
	fR = am + s<<2
	ci = fE
	cj = aQ
gJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mq = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 3 < uint32(mq) {
		goto g
	}
	if mq&1 != 0 {
		goto gK
	}
	if uint32(fQ) < uint32(cb) {
		fS = ci
		fT = cj
		goto az
	}
	ms = ci + 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ms
	fS = ms
	fT = cj
az:
	fU = fQ + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = fU
	if fU != T {
		fQ = fU
		fR = fR + 4
		ci = fS
		cj = fT
		goto gJ
	}
g:
	mt = *(*int32)(unsafe.Add(a, uint32(b)+248))
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if mt != sZ {
		R = mt
		ai = S
		goto aZ
	}
	goto gr
a0:
	aN = lG
	goto a1
a4:
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.StepsLeft = c - 1
	Fn6985(m, b+112, r3, l0, b6)
	a = m.M
	c = m.StepsLeft
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	if r4 == 0 {
		goto gL
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	x = int32(uint32(r5) >> 8)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	r6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+4))
	lJ = int32(uint32(r7)>>6) & 31
	if uint32(x) < uint32(lJ) {
		goto gM
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	fn = r8 + (x-lJ)<<3
gN:
	m6 = *(*int64)(unsafe.Add(a, uint32(fn)))
	if uint64(m6) < 18446743571198377984 {
		goto q
	}
	aO = base.I32_wrap_i64(m6)
	b8 = aO & -1048576
	r9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if r9 != 0 {
		goto q
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b8)+32))
	sa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fo)+8))))
	if sa == 0 {
		goto q
	}
	sb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b8+int32(uint32(aO)>>6)&16380-192)))))
	if int32(uint32(sb)>>(uint(int32(uint32(aO)>>3))%32))&1 != 0 {
		goto q
	}
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(fo)+16)))
	if sc == 1 {
		goto gO
	}
gP:
	sg = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(aO&-4096)+4)))
	si = *(*int32)(unsafe.Add(a, uint32(sh<<2)+uint32(_consts[22])))
	m.StepsLeft = c - 1
	Fn3508(m, sg, aO, si)
	a = m.M
	c = m.StepsLeft
q:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(fn))) = gf
	if uint64(gf) < 18446743571198377984 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(gf)&-1048576)))
	if i == 0 {
		goto o
	}
	lK = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if lK != aj {
		goto U
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(x) < uint32(ak) {
		goto gQ
	}
	sk = *(*int32)(unsafe.Add(a, uint32(i)+196))
	lM = sk + ak
	if uint32(lM) < uint32(x) {
		goto U
	}
	fp = lM
	fq = x + 1
gR:
	if uint32(x) < uint32(ak) {
		goto gS
	}
	fr = ak
gT:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = fr
	if uint32(fq) < uint32(fp) {
		goto gU
	}
	lN = fq
gV:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = lN - fr
o:
	S = 1
	goto l
a3:
	lH = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(lH)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lB
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b6
	rO = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = rO
	m.StepsLeft = c - 1
	rP = Fn6853(m, l0, t, lC, b+180, b+100)
	a = m.M
	c = m.StepsLeft
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	rR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rR
	if rP == lH {
		goto C
	}
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if rS != 0 {
		goto gW
	}
gX:
	rY = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lB
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = rY
	rZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = rZ
	m.StepsLeft = c - 1
	r0 = Fn6838(m, l0, t, lC, 8637704, aN)
	a = m.M
	c = m.StepsLeft
	r1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	r2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r2
	if r0 != 0 {
		S = ai
		goto l
	}
	goto C
a2:
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	if rJ&8 != 0 {
		b7 = aN
		goto Z
	}
	goto v
gW:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	rT = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if lI == rT {
		S = ai
		goto l
	}
	rU = *(*int32)(unsafe.Add(a, uint32(lI)))
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(rW)+6)))
	if rX&2 == 0 {
		S = ai
		goto l
	}
	goto gX
gL:
	uA = *(*int64)(unsafe.Add(a, uint32(b)+192))
	m7 = uA
	goto a5
gM:
	fn = aj + x<<3 + 16
	goto gN
gO:
	sd = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	se = *(*int32)(unsafe.Add(a, uint32(sd)+68))
	sf = *(*int32)(unsafe.Add(a, uint32(rD+172)))
	if se != sf {
		goto q
	}
	goto gP
gY:
	sD = m.G0
	H = sD - 1056
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 8579281
	fu = H + 32
	m.StepsLeft = c - 1
	Fn3720(m, fu, 8452071, H+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(H))) = fu
	sE = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = c - 1
	Fn973(m, sE, 8631474, H)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = fu
	base.Wasm_trap_unreachable()
	for {
	}
U:
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if sl != 1 {
		goto o
	}
	sm = *(*int32)(unsafe.Add(a, uint32(aj&-1048576)))
	if sm != 0 {
		goto o
	}
	if lK != 0 {
		goto gZ
	}
g0:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = aj
	so = *(*int32)(unsafe.Add(a, uint32(i)+172))
	sp = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(so) < uint32(sp) {
		goto o
	}
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+272)))
	if sq == 0 {
		goto g1
	}
g2:
	E = *(*int32)(unsafe.Add(a, uint32(i)+256))
	lP = *(*int32)(unsafe.Add(a, uint32(E)+144))
	st = *(*int32)(unsafe.Add(a, uint32(lP)))
	su = *(*int32)(unsafe.Add(a, uint32(st)+968))
	if su == 3 {
		goto aA
	}
	sv = *(*int32)(unsafe.Add(a, uint32(E)+204))
	if sv != 99 {
		goto aA
	}
	sw = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E)+208)) = sw
	sx = *(*int32)(unsafe.Add(a, uint32(E)+20))
	fs = sx - 1
	lQ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(lQ) <= uint32(fs) {
		goto g3
	}
	sy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	sz = *(*int32)(unsafe.Add(a, uint32(sy+fs<<2)))
	*(*int32)(unsafe.Add(a, uint32(E)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(E))) = sz - -1048576
	sA = *(*int32)(unsafe.Add(a, uint32(lP)))
	ft = *(*int32)(unsafe.Add(a, uint32(sA)+68))
	sB = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ft)+1260)), base.Ui32(int32(1))))
	sC = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ft)+1276)), uint32(sC))
	m.StepsLeft = c - 1
	Fn7353(m, ft)
	a = m.M
	c = m.StepsLeft
aA:
	goto o
gQ:
	lL = x + 1
	if uint32(lL) < uint32(ak) {
		goto U
	}
	sj = *(*int32)(unsafe.Add(a, uint32(i)+196))
	fp = sj + ak
	fq = lL
	goto gR
gS:
	fr = x
	goto gT
gU:
	lN = fp
	goto gV
gZ:
	m.StepsLeft = c - 1
	sn = Fn1126(m, i+160, i+188)
	a = m.M
	c = m.StepsLeft
	if sn == 0 {
		goto gY
	}
	goto g0
g1:
	lO = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+272)) = uint8(lO)
	sr = *(*int32)(unsafe.Add(a, uint32(i)+252))
	ss = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(sr)+2284)), base.Ui32(lO)))
	goto g2
g3:
	m.StepsLeft = c - 1
	Fn10874(m, fs, lQ)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	lR = 16
	goto a7
a8:
	lS = 77
	goto a9
gB:
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ca = sQ
	goto T
gC:
	sR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+254)))
	sS = sR + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+254)) = uint16(sS)
	goto gD
gE:
	sU = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = sU + 1
	ca = al
	goto T
gF:
	lY = s
	fv = am + s<<2
g4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	sW = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 3 < uint32(sW) {
		goto g
	}
	fw = lY + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = fw
	if fw != T {
		lY = fw
		fv = fv + 4
		goto g4
	}
	goto g
gG:
	if lZ != 0 {
		goto g5
	}
	mb = s
	fB = am + s<<2
	fC = aQ
g6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mc = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 3 < uint32(mc) {
		goto g
	}
	if mc&1 != 0 {
		goto g7
	}
	me = fC
g8:
	fD = mb + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = fD
	if fD != T {
		mb = fD
		fB = fB + 4
		fC = me
		goto g6
	}
	goto g
g5:
	fx = s
	cc = am + s<<2
	fy = aQ
	fz = l4
g9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 3 < uint32(l5) {
		goto g
	}
	if uint32(fx) < uint32(cb) {
		goto ha
	}
	l7 = fz
	l8 = l5
hb:
	if l8&1 != 0 {
		goto hc
	}
	ma = fy
hd:
	fA = fx + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = fA
	if fA != T {
		fx = fA
		cc = cc + 4
		fy = ma
		fz = l7
		goto g9
	}
	goto g
ha:
	l6 = fz + 1
	*(*uint16)(unsafe.Add(a, uint32(f)+42)) = uint16(l6)
	sX = *(*int32)(unsafe.Add(a, uint32(cc)))
	l7 = l6
	l8 = sX
	goto hb
hc:
	l9 = fy + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = l9
	ma = l9
	goto hd
g7:
	md = fC + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = md
	me = md
	goto g8
gH:
	fF = s
	cd = am + s<<2
	ce = fE
	cf = aQ
	fG = l4
he:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mg = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 3 < uint32(mg) {
		goto g
	}
	mh = base.B2i32(uint32(cb) <= uint32(fF))
	if mh == 0 {
		goto hf
	}
	mj = fG
	fH = mg
hg:
	if fH&1 != 0 {
		goto hh
	}
	ml = 0
	if base.B2i32(mh == ml)&(base.B2i32(mf == ml)|base.B2i32(uint32(fH) < 4)) != 0 {
		fI = ce
		fJ = cf
		goto aB
	}
	mm = ce + 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = mm
	fI = mm
	fJ = cf
aB:
	fK = fF + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = fK
	if fK != T {
		fF = fK
		cd = cd + 4
		ce = fI
		cf = fJ
		fG = mj
		goto he
	}
	goto g
hf:
	mi = fG + 1
	*(*uint16)(unsafe.Add(a, uint32(f)+42)) = uint16(mi)
	sY = *(*int32)(unsafe.Add(a, uint32(cd)))
	mj = mi
	fH = sY
	goto hg
hh:
	mk = cf + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = mk
	fI = ce
	fJ = mk
	goto aB
gI:
	fL = s
	fM = am + s<<2
	cg = fE
	ch = aQ
hi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mn = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 3 < uint32(mn) {
		goto g
	}
	if mn&1 != 0 {
		goto hj
	}
	if uint32(fL) < uint32(cb) {
		fN = cg
		fO = ch
		goto aC
	}
	mp = cg + 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = mp
	fN = mp
	fO = ch
aC:
	fP = fL + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = fP
	if fP != T {
		fL = fP
		fM = fM + 4
		cg = fN
		ch = fO
		goto hi
	}
	goto g
hj:
	mo = ch + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = mo
	fN = cg
	fO = mo
	goto aC
gK:
	mr = cj + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = mr
	fS = ci
	fT = mr
	goto az
gs:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = mx + 1
	goto gt
gu:
	ck = mz
	goto gv
gx:
	mA = cm
	fW = aT
hk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mB = 4
	m.StepsLeft = c - 1
	Fn6677(m, fW+mB, l0, 8472563)
	a = m.M
	c = m.StepsLeft
	aU = fW + 32
	cn = mA + mB
hl:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(cl) <= uint32(aU) {
		goto hm
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if uint32(s7) < 2 {
		aU = aU + 32
		cn = cn + 4
		goto hl
	}
hm:
	if aU != cl {
		mA = cn
		fW = aU
		goto hk
	}
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	s9 = *(*int32)(unsafe.Add(a, uint32(F)+24))
	co = s9
	fX = int32(1) << (uint(32-s8) % 32)
	goto gy
gz:
	cp = co
	cq = fX<<2 + co + 16
	mC = fX
hn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ta = *(*int32)(unsafe.Add(a, uint32(cp)))
	if uint32(ta) < 2 {
		goto aD
	}
	mD = *(*int32)(unsafe.Add(a, uint32(cq-12)))
	if cq == mD {
		goto aD
	}
	m.StepsLeft = c - 1
	Fn1062(m, mD)
	a = m.M
	c = m.StepsLeft
aD:
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	mE = mC - 1
	if mE != 0 {
		cp = cp + 4
		cq = cq + 32
		mC = mE
		goto hn
	}
	goto gA
aE:
	uj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	uk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(uj))) = uk
	U = ap
	goto n
aw:
	goto a
y:
	m1 = 1
	m2 = f2 + m1
	if l3+1 != m2 {
		f1 = f1 + 4
		f2 = m2
		goto f4
	}
	U = m1
	goto n
f5:
	f4 = mG
	goto f6
f7:
	mH = f4
	goto f8
f9:
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(f5&-4096)+4)))
	if ti == 40 {
		goto y
	}
	goto ga
gb:
	mK = 0
	goto ge
gc:
	mJ = base.I32_wrap_i64(m8)
	goto gd
ax:
	tE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	tF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(tE))) = tF
	f7 = 0
	goto gl
gf:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = mP
	goto gi
gg:
	mQ = 7
	goto gh
gj:
	ne = -532575944704
	goto gk
gm:
	f9 = mX
	goto gn
ho:
	tU = *(*int32)(unsafe.Add(a, uint32(ct)))
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(tW)+6)))
	if tX&2 == 0 {
		gb = ct
		gc = ga
		gd = f8
		goto aF
	}
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if tY&1 == 0 {
		gb = ct
		gc = ga
		gd = f8
		goto aF
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = tZ
	t0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t0
	m.StepsLeft = c - 1
	t1 = Fn6838(m, l0, t, an, cr, f9)
	a = m.M
	c = m.StepsLeft
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t3
	if t1 == 0 {
		U = ap
		goto n
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+40))
	mY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gb = mY
	gc = mY
	gd = t5
aF:
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = t6
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(gc) | -498216206336
	t7 = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t7
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = -1
	t8 = *(*int32)(unsafe.Add(a, uint32(gb)))
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	mZ = *(*int32)(unsafe.Add(a, uint32(ua)+20))
	if mZ == 0 {
		goto aG
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+16))
	if m0 == 0 {
		goto aG
	}
	m.StepsLeft = c - 1
	ub = m.T0[m0].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, t, f0, cr, an, b+100)
	a = m.M
	c = m.StepsLeft
	if ub != 0 {
		goto aH
	}
	goto aE
gp:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+232))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ga == ct {
		goto ho
	}
	goto gq
aH:
	if gd&256 != 0 {
		goto hp
	}
aI:
	ue = *(*int32)(unsafe.Add(a, uint32(b)+112))
	uf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(ue))) = uf
	goto y
aG:
	m.StepsLeft = c - 1
	uc = Fn7013(m, l0, t, f0, cr, an, b+100)
	a = m.M
	c = m.StepsLeft
	if uc == 0 {
		goto aE
	}
	goto aH
hq:
	m.StepsLeft = c - 1
	ug = Fn1070(m, b+100, l0, t, f0)
	a = m.M
	c = m.StepsLeft
	uh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ui = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(uh))) = ui
	if ug == 0 {
		U = ap
		goto n
	}
	goto y
hp:
	ud = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ud != 0 {
		goto hq
	}
	goto aI
	goto aI
}
func Fn6755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, nb, c, fE, cT, fF, a8, cU, fG, cV, cW, nc, nd, e, aP, ne int32
	var j, J, ad, fH, cX, fI, fJ, nf, cY, by, fK, ng, fL, fM, bz, nh int32
	var fN, fO, fP, fQ, cZ, c0, c1, c2, c3, ni, c4, bA, nj, c5, c6, nk int32
	var nl, c7, fR, aQ, bB, nm, fS, nn, no, np, nq, fT, nr, ns, a9, nt int32
	var nu, fU, nv, fV, fW, nw, fX, fY, nx, ny, nz, fZ, f0, Q, nA, nB int32
	var nC, nD, nE, nF, nG, nH, nI, nJ, f1, nK, nL, nM, o, aA, nN, w int32
	var x, f2, nO, nP, nQ, nR, c8, bC, c9, nS, f3, nT, nU, nV, nW, nX int32
	var nY, f4, nZ, f5, f6, f7, da, db, n0, f8, f9, n1, dc, bD, ga, n2 int32
	var gb, gc, bE, n3, gd, ge, gf, gg, dd, de, df, dg, dh, n4, di, bF int32
	var n5, dj, dk, n6, dl, bG, gh, n7, gi, gj, bH, n8, gk, gl, gm, gn int32
	var dm, dn, do, dp, dq, n9, dr, bI, oa, ds, dt, gp, gq, gr, ob, gs int32
	var gt, oc, od, oe, gu, gv, R, of, og, oh, oi, oj, ok, ol, om, on int32
	var oo, gw, op, oq, or, p, aB, os, y, z, gx, ot, ou, ov, ow, du int32
	var bJ, dv, ox, gy, oy, oz, oA, oB, oC, oD, gz, oE, gA, gB, gC, dw int32
	var dx, oF, gD, gE, oG, dy, bK, gF, oH, gG, gH, bL, oI, gI, gJ, gK int32
	var gL, dz, dA, dB, dC, dD, oJ, dE, bM, oK, dF, dG, oL, dH, bN, gM int32
	var oM, gN, gO, bO, oN, gP, gQ, gR, gS, dI, dJ, dK, dL, dM, oO, dN int32
	var bP, oP, dO, dP, gT, gU, Z, oQ, bQ, oR, gV, gW, oS, D, oT, aR int32
	var oU, gX, oV, gY, gZ, g0, g1, oW, g2, oX, oY, oZ, g3, o0, o1, g4 int32
	var o2, o3, o4, g5, o5, g6, o6, aC, o7, o8, g7, o9, bR, aD, pa, pb int32
	var g8, g9, ha, ba, ae, pc, dQ, pd, K, pe, pf, k, hb, hc, aS, pg int32
	var bS, dR, bT, hd, ph, pi, he, hf, hg, bU, pj, hh, hi, aE, pk, bb int32
	var bc, S, dS, bV, hj, pl, pm, pn, hk, hl, dT, dU, hm, hn, bW, ho int32
	var dV, hp, dW, bX, po, bY, bd, hq, hr, pp, hs, aF, aG, bZ, ht, aT int32
	var hu, hv, pq, hw, pr, ps, pt, dX, dY, hx, hy, dZ, hz, hA, pu, hB int32
	var hC, hD, b0, pv, hE, hF, hG, hH, hI, hJ, pw, px, hK, py, hL, pz int32
	var pA, d0, be, hM, hN, hO, d1, pB, d2, pC, L, pD, pE, A, hP, hQ int32
	var aU, pF, b1, d3, b2, hR, pG, pH, hS, hT, hU, b3, pI, hV, hW, aH int32
	var pJ, bf, bg, T, d4, b4, hX, pK, pL, pM, hY, hZ, d5, d6, h0, h1 int32
	var b5, h2, d7, h3, d8, b6, pN, b7, bh, h4, h5, pO, h6, b8, h7, b9 int32
	var h8, h9, ia, ib, ic, id, pP, ie, ig, pQ, ih, pR, d9, ii, bi, ij int32
	var ik, il, ea, ca, im, pS, eb, cb, pT, q, pU, cc, pV, ec, f, pW int32
	var af, pX, N, s, in, ed, io, ip, ee, ef, iq, ir, pY, eg, is, eh int32
	var cd, it, pZ, iu, iv, ce, p0, iw, ix, iy, iz, ei, ej, ek, el, em int32
	var p1, en, cf, p2, eo, ep, eq, p3, bj, p4, ag, aa, er, iA, es, p5 int32
	var p6, p7, d, iB, iC, p8, et, cg, iD, iE, p9, qa, qb, iF, qc, ch int32
	var qd, iG, qe, ah, eu, ab, E, ci, ev, aI, F, iH, iI, ai, iJ, iK int32
	var iL, cj, iM, iN, iO, iP, iQ, iR, iS, ew, ck, qf, qg, qh, iT, iU int32
	var iV, iW, ex, iX, ey, iY, iZ, i0, i1, ez, eA, qi, i2, i3, i4, eB int32
	var i5, i6, i7, i8, i9, qj, ja, aV, jb, qk, cl, ql, qm, eC, jc, jd int32
	var qn, je, jf, jg, eD, cm, eE, eF, eG, jh, eH, bk, ji, bl, qo, qp int32
	var qq, jj, eI, qr, ac, cn, G, aJ, aK, B, jk, jl, aj, jm, jn, co int32
	var jo, jp, jq, jr, js, jt, eJ, cp, ju, qs, qt, qu, jv, jw, jx, eK int32
	var jy, eL, jz, jA, jB, jC, eM, eN, qv, jD, jE, jF, eO, jG, jH, jI int32
	var jJ, jK, qw, jL, aW, jM, qx, cq, qy, qz, eP, jN, jO, qA, jP, jQ int32
	var jR, bm, cr, cs, jS, jT, qB, eQ, eR, ct, jU, jV, jW, jX, jY, jZ int32
	var j0, j1, j2, h, j3, j4, j5, qC, cu, qD, cv, qE, qF, j6, j7, j8 int32
	var qG, bn, j9, ka, qH, qI, qJ, qK, kb, kc, qL, qM, kd, qN, eS, qO int32
	var ke, eT, kf, qP, qQ, kg, kh, qR, qS, bo, aX, ki, kj, kk, H, qT int32
	var aY, qU, kl, qV, km, kn, ko, kp, qW, kq, qX, qY, qZ, kr, q0, q1 int32
	var ks, q2, q3, q4, kt, q5, eU, cw, ku, q6, kv, kw, cx, q7, kx, ky int32
	var kz, kA, eV, eW, eX, eY, eZ, q8, e0, cy, q9, e1, e2, kB, ra, kC int32
	var rb, cz, U, rc, kD, aZ, rd, re, rf, rg, kE, rh, ri, rj, rk, rl int32
	var kF, kG, kH, kI, ao, rm, rn, ro, rp, rq, rr, rs, rt, cA, kJ, kK int32
	var cB, kL, ru, rv, V, rw, kM, a0, rx, ry, rz, rA, kN, rB, kO, rC int32
	var rD, rE, rF, rG, rH, kP, kQ, kR, kS, a1, rI, rJ, rK, rL, rM, rN int32
	var cC, rO, kT, l, rP, kU, a2, rQ, rR, rS, rT, kV, rU, rV, rW, rX int32
	var rY, kW, kX, kY, kZ, ap, rZ, r0, r1, r2, r3, r4, r5, r6, cD, cE int32
	var r7, k0, bp, r8, r9, k1, k2, sa, k3, k4, sb, sc, sd, e3, se, k5 int32
	var k6, cF, sf, sg, sh, k7, si, sj, sk, k8, sl, sm, sn, k9, e4, so int32
	var la, aq, cG, lb, bq, sp, i, e5, lc, sq, sr, ss, st, ld, le, su int32
	var lf, cH, sv, sw, sx, sy, lg, lh, li, sz, sA, sB, lj, sC, ar, sD int32
	var lk, ll, lm, br, ln, bs, cI, sE, e6, sF, sG, sH, sI, sJ, sK, sL int32
	var sM, sN, sO, t, lo, a3, lp, sP, sQ, lq, e7, e8, e9, lr, sR, sS int32
	var sT, sU, sV, ls, lt, lu, cJ, sW, sX, sY, lv, sZ, s0, s1, s2, lw int32
	var s3, s4, s5, lx, n, as, fa, s6, ly, s7, s8, lz, bt, s9, ta, lA int32
	var tb, lB, tc, td, te, lC, cK, aL, W, tf, tg, th, lD, fb, cL, lE int32
	var lF, lG, fc, fd, ti, lH, tj, tk, tl, lI, lJ, tm, tn, at, X, lK int32
	var ak, lL, aM, to, tp, tq, tr, lM, ts, tt, tu, tv, tw, lN, fe, lO int32
	var lP, ff, tx, ty, tz, tA, g, tB, lQ, lR, cM, tC, tD, tE, lS, tF int32
	var tG, tH, lT, tI, tJ, tK, lU, fg, tL, au, al, bu, tM, tN, lV, am int32
	var tO, lW, lX, tP, tQ, tR, tS, lY, lZ, tT, tU, tV, av, l3, bv, tW int32
	var u, fh, tX, l4, tY, tZ, l5, t0, t1, l6, t2, l7, t3, t4, t5, l8 int32
	var cN, aN, t6, t7, t8, l9, fi, cO, ma, mb, mc, fj, fk, t9, md, ua int32
	var ub, uc, me, mf, ud, mg, ue, aw, Y, mh, an, mi, aO, uf, ug, uh int32
	var ui, mj, uj, uk, ul, um, un, mk, fl, ml, mm, fm, bw, mn, uo, up int32
	var uq, mo, ur, us, ut, uu, mp, uv, uw, ux, mq, fn, mr, uy, uz, uA int32
	var uB, bx, uC, ms, mt, uD, mu, uE, uF, uG, a4, a5, C, r, O, uH int32
	var mv, mw, mx, ax, P, uI, a6, uJ, ay, my, I, uK, a7, uL, mz, uM int32
	var mA, mB, mC, mD, uN, mE, uO, uP, uQ, mF, uR, uS, mG, uT, uU, uV int32
	var mH, uW, fo, cP, mI, uX, mJ, mK, cQ, uY, mL, mM, mN, mO, fp, fq int32
	var fr, fs, ft, uZ, fu, cR, u0, fv, fw, u1, u2, mP, u3, mQ, u4, mR int32
	var u5, u6, mS, u7, u8, mT, u9, va, vb, vc, fx, vd, ve, mU, vf, mV int32
	var vg, vh, mW, vi, vj, mX, vk, vl, vm, vn, fy, vo, vp, mY, vq int32
	var cS, mZ, m0, m1, vr, vs, m2, m3, vt, m4, m5, fz, vu, fA, vv, fB int64
	var m6, fC, m7, m8, fD, vw, m9, na int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nj, nT, nV, nW, nX, nY, n5, oa, oy, oA, oB, oC, oD, oK, oP, oY
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o0, o3, o5, p2, qY, q0, q3, q5, q9, rc, rw, rP, uP, uR, uU, uW
	_, _, _, _, _ = u0, vd, vf, vo, vq
	az = 0
	nb = m.G0
	c = nb - 160
	m.G0 = c
	fE = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int64)(unsafe.Add(a, uint32(fE+16)))
	if cS&96 == 0 {
		goto bc
	}
	fF = base.I32_wrap_i64(cS)
	a8 = 0
	cU = base.B2i32(fF&16 == a8) | base.B2i32(fF&96 == a8)
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(cU)
	if base.B2i32(cU == a8)|(base.B2i32(l2 == a8)|base.B2i32(cS&512 == 0)) == a8 {
		goto bd
	}
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(cV)
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(cV)
	if cU == cV {
		eb = az
		cb = az
		goto E
	}
	cW = az
be:
	nc = *(*int32)(unsafe.Add(a, uint32(fE+32)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+12))
	mZ = *(*int64)(unsafe.Add(a, uint32(nd+24)))
	if mZ&-4294967296 != -523986010112 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
u:
	mV = 8530192
	vg = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(vg+40)))
	m.StepsLeft = b - 1
	mW = Fn927(m, vh)
	a = m.M
	b = m.StepsLeft
	vi = *(*int32)(unsafe.Add(a, _consts[24]))
	if vi < 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	vj = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	mX = vj
bh:
	vk = *(*int32)(unsafe.Add(a, _consts[25]))
	vl = *(*int32)(unsafe.Add(a, _consts[26]))
	vm = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if vm == 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	vn = Fn1018(m, mV)
	a = m.M
	b = m.StepsLeft
	fy = 25925896
	m.StepsLeft = b - 1
	vo = Fn985(m, mV, vn, 1, fy)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, fy)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, fy)
	a = m.M
	b = m.StepsLeft
bi:
	m.StepsLeft = b - 1
	vp = Fn1018(m, mW)
	a = m.M
	b = m.StepsLeft
	mY = 25925896
	m.StepsLeft = b - 1
	vq = Fn985(m, mW, vp, 1, mY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, mY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[26])) = vl
	*(*int32)(unsafe.Add(a, _consts[25])) = vk
	if base.B2i32(mX == 0) == 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
v:
	mR = 8530256
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5+40)))
	m.StepsLeft = b - 1
	mS = Fn927(m, u6)
	a = m.M
	b = m.StepsLeft
	u7 = *(*int32)(unsafe.Add(a, _consts[24]))
	if u7 < 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	u8 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	mT = u8
bm:
	u9 = *(*int32)(unsafe.Add(a, _consts[25]))
	va = *(*int32)(unsafe.Add(a, _consts[26]))
	vb = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if vb == 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	vc = Fn1018(m, mR)
	a = m.M
	b = m.StepsLeft
	fx = 25925896
	m.StepsLeft = b - 1
	vd = Fn985(m, mR, vc, 1, fx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, fx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, fx)
	a = m.M
	b = m.StepsLeft
bn:
	m.StepsLeft = b - 1
	ve = Fn1018(m, mS)
	a = m.M
	b = m.StepsLeft
	mU = 25925896
	m.StepsLeft = b - 1
	vf = Fn985(m, mS, ve, 1, mU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, mU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[26])) = va
	*(*int32)(unsafe.Add(a, _consts[25])) = u9
	if base.B2i32(mT == 0) == 0 {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8596313
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8601643
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	u4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(u4+40))) = mQ
	goto u
d:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	u3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(u3+40))) = mP
	goto v
e:
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(P)+144)))
	if uI == 0 {
		goto I
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(P)+136))
	if a6 == 0 {
		goto I
	}
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+140)))
	if uJ&1 == 0 {
		goto I
	}
	ay = a6 + 20
	m.StepsLeft = b - 1
	my = Fn1044(m, ay)
	a = m.M
	b = m.StepsLeft
	if my != 0 {
		goto bq
	}
	I = a6 + 44
	uK = m.G0
	a7 = uK - 16
	m.G0 = a7
	uL = *(*int32)(unsafe.Add(a, uint32(I)))
	mz = uL - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = mz
	if mz != 0 {
		goto J
	}
	uM = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if uM == 0 {
		goto J
	}
	mA = a6 + 48
	mB = *(*int32)(unsafe.Add(a, uint32(P+136)))
	mC = mB + 8
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(mB)+16)))
	if 4 <= uint32(mD) {
		goto br
	}
	uN = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = uN
	mE = a7 + 8
	uO = *(*int32)(unsafe.Add(a, uint32(I)+8))
	m.StepsLeft = b - 1
	Fn6900(m, mC, mE, uO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	uP = Fn5928(m, mE)
	a = m.M
	b = m.StepsLeft
	uQ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	mF = 1
	if uint32(uQ-mF) <= uint32(mF) {
		goto bs
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 0
J:
	m.G0 = a7 + 16
	fo = 0
	cP = *(*int32)(unsafe.Add(a, uint32(ay)))
	mI = cP & 128
	uX = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	mJ = cP & 15
	if mJ == fo {
		fq = fo
		fr = fo
		goto K
	}
	mK = m.G1
	cQ = mK + 52
	uY = *(*int32)(unsafe.Add(a, uint32(cQ)+20))
	mL = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if uY != mL&1073741823 {
		fv = 63
		goto L
	}
	if cP&3 != 1 {
		goto az
	}
	mM = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if mM == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = mM - 1
	fw = 0
bu:
	if fw != 0 {
		goto bv
	}
I:
	m.G0 = P + 160
	m.StepsLeft = b
	return ax
E:
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25954168
	pT = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+132)) = uint8(pT)
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 343597383688
	q = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 | 1
	if cb != 0 {
		goto bw
	}
bx:
	cc = c + 24
	if eb&1 != 0 {
		goto by
	}
	if l2 == 0 {
		goto bz
	}
	kL = *(*int32)(unsafe.Add(a, uint32(l1)))
	fz = *(*int64)(unsafe.Add(a, uint32(kL+16)))
	if fz&32 == 0 {
		fA = fz
		goto M
	}
	ru = *(*int32)(unsafe.Add(a, uint32(kL+32)))
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(ru)+41)))
	if rv&64 == 0 {
		fA = fz
		goto M
	}
	V = c + 20
	rw = 8628700
	kM = c + 24
	a0 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	rx = *(*int32)(unsafe.Add(a, uint32(V)+104))
	if rx == 1 {
		goto bA
	}
	rF = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if uint32(rF-a0) <= 5 {
		goto bB
	}
	kP = a0
bC:
	kQ = kP + 6
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = kQ
	if uint32(a0) <= uint32(kQ) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(cT)
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(cT)
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(cT)
	eb = az
	cb = az
	goto E
bd:
	fG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(fG)
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(fG)
	cW = base.B2i32(cS&7 != 1)
	goto be
bf:
	e = c + 136
	aP = c + 151
	ne = m.G0
	j = ne - 32
	m.G0 = j
	J = base.I32_wrap_i64(mZ)
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = J
	ad = J + 20
	m.StepsLeft = b - 1
	fH = Fn1044(m, ad)
	a = m.M
	b = m.StepsLeft
	if fH == 0 {
		goto bE
	}
	o7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(o7+40))) = fH
	goto v
bF:
	if aC == 0 {
		ax = az
		P = c
		goto e
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+151)))
	if cW|base.B2i32(g7&1 == 0) != 0 {
		eb = g7
		cb = cW
		goto E
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(o9+32)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	pa = *(*int32)(unsafe.Add(a, uint32(aD)+1960))
	if bR == pa {
		goto bG
	}
	pb = *(*int32)(unsafe.Add(a, uint32(aD)+1968))
	if pb != bR {
		goto bH
	}
	g8 = 1968
bI:
	g9 = *(*int32)(unsafe.Add(a, uint32(g8+aD)+4))
	if g9 != 0 {
		ax = g9
		P = c
		goto e
	}
bH:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	ba = *(*int32)(unsafe.Add(a, uint32(bR)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(bR)+24))
	if uint32(ba-ae) <= 100 {
		goto bJ
	}
	if ha == 0 {
		goto d
	}
	pB = *(*int32)(unsafe.Add(a, uint32(c)+136))
	d2 = pB + 8
	pC = m.G0
	L = pC - 32
	m.G0 = L
	if ba == ae {
		goto bK
	}
	A = ba - ae
	m1 = 0
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = m1
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = m1
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+8)))
	if 4 <= uint32(hP) {
		goto bL
	}
	hQ = 0
	m.StepsLeft = b - 1
	aU = Fn6896(m, d2, l0, L+16, ae, A)
	a = m.M
	b = m.StepsLeft
	if aU == hQ {
		bi = hQ
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = A + aU
	pF = m.G0
	b1 = pF - 16
	m.G0 = b1
	d3 = A & 2147483632
	if d3 != 0 {
		goto bM
	}
bN:
	hT = A & 15
	if hT == 0 {
		aH = A
		goto O
	}
	hU = hT
	b3 = d3
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pI = int32(*(*int8)(unsafe.Add(a, uint32(aU+b3))))
	if pI < 0 {
		goto bP
	}
	hV = 1
	hW = hU - hV
	if hW != 0 {
		hU = hW
		b3 = b3 + hV
		goto bO
	}
	aH = A
O:
	m.G0 = b1 + 16
	if aH != A {
		goto bQ
	}
	h5 = 0
bR:
	m.StepsLeft = b - 1
	pO = Fn5985(m, l0, L+8, h5)
	a = m.M
	b = m.StepsLeft
	bi = pO
N:
	ij = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if ij != 0 {
		goto bS
	}
bT:
	ik = *(*int32)(unsafe.Add(a, uint32(L)+28))
	il = 0
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = il
	if ik == il {
		ea = bi
		goto aA
	}
	m.StepsLeft = b - 1
	Fn1062(m, ik)
	a = m.M
	b = m.StepsLeft
	ea = bi
aA:
	m.G0 = L + 32
	ca = ea
bU:
	im = 0
	if ca == im {
		ax = im
		P = c
		goto e
	}
	pS = *(*int32)(unsafe.Add(a, uint32(l1)))
	vr = *(*int64)(unsafe.Add(a, uint32(pS+32)))
	vs = *(*int64)(unsafe.Add(a, uint32(aD)+1960))
	*(*int64)(unsafe.Add(a, uint32(aD)+1968)) = vs
	*(*int32)(unsafe.Add(a, uint32(aD)+1964)) = ca
	*(*uint32)(unsafe.Add(a, uint32(aD)+1960)) = uint32(vr)
	ax = ca
	P = c
	goto e
P:
	goto H
bV:
	o8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(o8+40))) = c6
	goto u
bE:
	cX = 0
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if 4 <= uint32(fI) {
		goto bW
	}
	fJ = cX
bX:
	nf = *(*int32)(unsafe.Add(a, uint32(J)+44))
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = nf + 1
	cY = 0
	by = *(*int32)(unsafe.Add(a, uint32(ad)))
	fK = by & 128
	ng = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fL = by & 15
	if fL == cY {
		c0 = cY
		c1 = cY
		goto Q
	}
	fM = m.G1
	bz = fM + 52
	nh = *(*int32)(unsafe.Add(a, uint32(bz)+20))
	fN = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if nh != fN&1073741823 {
		c5 = 63
		goto R
	}
	if by&3 != 1 {
		goto aB
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if fO == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = fO - 1
	c6 = 0
bY:
	if c6 != 0 {
		goto bV
	}
	nk = 1
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(nk)
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if nl != 0 {
		goto P
	}
	c7 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(fJ)
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(c7)
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	aC = c7
l:
	m.G0 = j + 32
	goto bF
S:
	*(*uint8)(unsafe.Add(a, uint32(j)+26)) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(j)+25)) = uint8(bB)
	nm = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(nm)
	m.StepsLeft = b - 1
	fS = Fn1046(m, ad)
	a = m.M
	b = m.StepsLeft
	if fS != 0 {
		goto bZ
	}
	no = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(no)
	if bB == 0 {
		goto b0
	}
	ns = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a9 = *(*int32)(unsafe.Add(a, uint32(ns)+336))
	if a9 == 0 {
		goto b1
	}
	if aQ != 0 {
		goto b2
	}
	gq = 0
	gr = *(*int32)(unsafe.Add(a, uint32(J)+60))
	if gr != 0 {
		goto b3
	}
	gs = 0
b4:
	gt = 0
	oc = *(*int32)(unsafe.Add(a, uint32(a9)))
	od = *(*int32)(unsafe.Add(a, uint32(oc)+8))
	m.StepsLeft = b - 1
	oe = m.T0[od].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, a9, l0, gs, gt, j+12, j+16)
	a = m.M
	b = m.StepsLeft
	if oe == gt {
		Z = gq
		goto h
	}
	gu = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if gu == 0 {
		goto b5
	}
	oq = *(*int32)(unsafe.Add(a, uint32(j)+16))
	or = m.G0
	p = or - 32
	m.G0 = p
	aB = j + 20
	os = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if os != 0 {
		goto b6
	}
	goto d
b7:
	fR = 1
	aQ = fR
	bB = fR
	goto S
bW:
	switch fI - 4 {
	case 0, 1, 2, 3:
	case 4:
		goto b8
	case 5:
		goto b7
	case 6:
		aQ = cX
		bB = az
		goto S
	default:
		goto c
	}
	fJ = 1
	goto bX
b8:
	aQ = cX
	bB = 1
	goto S
R:
	c6 = c5
	goto bY
Q:
	c2 = J + 24
b9:
	v++
	if v&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	ni = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(c2))), base.Ui32(c3), base.Ui32(c0)))
	if c3 != ni {
		goto b9
	}
	c4 = 0
	if base.B2i32(fL == c4)|base.B2i32(fK == c4) == c4 {
		goto ca
	}
cb:
	bA = 0
	if base.B2i32(ng == bA)&base.B2i32(bA <= c3) != 0 {
		c5 = bA
		goto R
	}
	nj = base.AtomicNotify(m, c2, int32(0), int32(1))
	c5 = bA
	goto R
aB:
	if fK != 0 {
		goto cc
	}
cd:
	fP = fN << 1 & (by << 29) >> 31 & 2147483647
	fQ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cZ
	if cZ == fM+124 {
		c0 = fP
		c1 = bz
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(cZ-4))) = fQ
	c0 = fP
	c1 = bz
	goto Q
cc:
	*(*int32)(unsafe.Add(a, uint32(bz)+80)) = J + 36
	goto cd
ca:
	*(*int32)(unsafe.Add(a, uint32(c1)+80)) = 0
	goto cb
bZ:
	nn = m.G1
	*(*int32)(unsafe.Add(a, uint32(nn+40))) = fS
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	np = 0
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(np)
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if nq != 0 {
		goto P
	}
	fT = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(fT)
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(aQ)
	nr = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(nr)
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	aC = fT
	goto l
b1:
	nt = 0
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(nt)
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if nu != 0 {
		goto P
	}
	fU = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(fU)
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(aQ)
	nv = 256
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(nv)
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	aC = fU
	goto l
h:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if oQ == 0 {
		aC = Z
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bQ == 0 {
		aC = Z
		goto l
	}
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if oR&1 == 0 {
		aC = Z
		goto l
	}
	gV = bQ + 20
	m.StepsLeft = b - 1
	gW = Fn1044(m, gV)
	a = m.M
	b = m.StepsLeft
	if gW != 0 {
		goto ce
	}
	D = bQ + 44
	oT = m.G0
	aR = oT - 16
	m.G0 = aR
	oU = *(*int32)(unsafe.Add(a, uint32(D)))
	gX = oU - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = gX
	if gX != 0 {
		goto T
	}
	oV = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if oV == 0 {
		goto T
	}
	gY = bQ + 48
	gZ = *(*int32)(unsafe.Add(a, uint32(j+20)))
	g0 = gZ + 8
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(gZ)+16)))
	if 4 <= uint32(g1) {
		goto cf
	}
	oW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = oW
	g2 = aR + 8
	oX = *(*int32)(unsafe.Add(a, uint32(D)+8))
	m.StepsLeft = b - 1
	Fn6900(m, g0, g2, oX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oY = Fn5928(m, g2)
	a = m.M
	b = m.StepsLeft
	oZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	g3 = 1
	if uint32(oZ-g3) <= uint32(g3) {
		goto cg
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
T:
	m.G0 = aR + 16
	m.StepsLeft = b - 1
	g6 = Fn1046(m, gV)
	a = m.M
	b = m.StepsLeft
	if g6 != 0 {
		goto ci
	}
	aC = Z
	goto l
aC:
	gU = 1
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(gU)
	Z = gU
	goto h
b2:
	fV = 0
	fW = *(*int32)(unsafe.Add(a, uint32(J)+60))
	if fW != 0 {
		goto cj
	}
	fX = 0
ck:
	fY = 0
	nx = *(*int32)(unsafe.Add(a, uint32(a9)))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+8))
	m.StepsLeft = b - 1
	nz = m.T0[ny].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, a9, l0, fX, j+12, fY, j+16)
	a = m.M
	b = m.StepsLeft
	if nz == fY {
		Z = fV
		goto h
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if fZ == 0 {
		goto cl
	}
	nL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	nM = m.G0
	o = nM - 32
	m.G0 = o
	aA = j + 20
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if nN != 0 {
		goto cm
	}
	goto d
cj:
	nw = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = nw
	goto ck
cl:
	f0 = 0
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(f0)
	Q = j + 20
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if nA == f0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
co:
	Z = 1
	goto h
o:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if nB == 0 {
		goto o
	}
	nC = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(e))) = nC
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if nD == 0 {
		goto o
	}
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(nE)
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if nF == 0 {
		goto o
	}
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+5)))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(nG)
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if nH == 0 {
		goto o
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+6)))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(nI)
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if nJ == 0 {
		goto o
	}
	f1 = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+8)) = uint8(f1)
	*(*int32)(unsafe.Add(a, uint32(Q))) = f1
	nK = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(nK)
	goto co
cp:
	if bC != 0 {
		goto aC
	}
	Z = fV
	goto h
aD:
	mQ = gp
	goto ax
cm:
	w = *(*int32)(unsafe.Add(a, uint32(aA)))
	x = w + 20
	m.StepsLeft = b - 1
	f2 = Fn1044(m, x)
	a = m.M
	b = m.StepsLeft
	if f2 != 0 {
		mP = f2
		goto ay
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if nO == 0 {
		goto d
	}
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+4)))
	if nP == 1 {
		goto cq
	}
cr:
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(aA)+8)) = uint8(c8)
	*(*int32)(unsafe.Add(a, uint32(aA))) = c8
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = fZ
	m.StepsLeft = b - 1
	Fn5932(m, o+24, o+28, nL)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if bC == c8 {
		goto cs
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = c9
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c9
	nS = 5
	*(*uint8)(unsafe.Add(a, uint32(o)+20)) = uint8(nS)
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c9
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if 8 <= uint32(f3) {
		goto ct
	}
	m.StepsLeft = b - 1
	nT = Fn5928(m, w+8)
	a = m.M
	b = m.StepsLeft
cu:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bC
	nU = 5
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(nU)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	m.StepsLeft = b - 1
	nV = Fn5928(m, o+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nW = Fn5928(m, o+8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nX = Fn5928(m, o+4)
	a = m.M
	b = m.StepsLeft
cv:
	m.StepsLeft = b - 1
	nY = Fn5928(m, o+24)
	a = m.M
	b = m.StepsLeft
	f4 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 0
	if f4 != 0 {
		goto cw
	}
cx:
	if bC != 0 {
		goto cy
	}
	dl = 0
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	gh = bG & 128
	n7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gi = bG & 15
	if gi == dl {
		dn = dl
		do = dl
		goto U
	}
	gj = m.G1
	bH = gj + 52
	n8 = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	gk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if n8 != gk&1073741823 {
		ds = 63
		goto V
	}
	if bG&3 != 1 {
		goto aE
	}
	gl = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if gl == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = gl - 1
	dt = 0
cz:
	if dt != 0 {
		gp = dt
		goto aD
	}
cA:
	m.G0 = o + 32
	goto cp
cq:
	nQ = *(*int32)(unsafe.Add(a, uint32(w)+44))
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = nQ - 1
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if nR == 0 {
		goto d
	}
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto cv
ct:
	if uint32(f3) < 11 {
		goto cu
	}
	goto c
cw:
	m.StepsLeft = b - 1
	Fn1062(m, f4)
	a = m.M
	b = m.StepsLeft
	goto cx
cy:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if nZ != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	f5 = 0
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if 4 <= uint32(f6) {
		goto cB
	}
	f8 = 0
cC:
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(f8)
	f9 = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(f9)
	n1 = *(*int32)(unsafe.Add(a, uint32(w)+44))
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = n1 + f9
cD:
	dc = 0
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	ga = bD & 128
	n2 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gb = bD & 15
	if gb == dc {
		de = dc
		df = dc
		goto W
	}
	gc = m.G1
	bE = gc + 52
	n3 = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	gd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if n3 != gd&1073741823 {
		dj = 63
		goto X
	}
	if bD&3 != 1 {
		goto aF
	}
	ge = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if ge == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ge - 1
	dk = 0
cE:
	if dk != 0 {
		gp = dk
		goto aD
	}
	n6 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(n6)
	goto cA
cB:
	switch f6 - 4 {
	case 0, 1, 2, 3:
	case 4:
		goto cF
	case 5:
		goto cG
	case 6:
		da = 0
		db = f5
		goto Y
	default:
		goto c
	}
	f8 = 1
	goto cC
Y:
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(db)
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(da)
	n0 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(n0)
	goto cD
cG:
	f7 = 1
	da = f7
	db = f7
	goto Y
cF:
	da = 1
	db = f5
	goto Y
X:
	dk = dj
	goto cE
W:
	dg = w + 24
cH:
	v++
	if v&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	n4 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(dg))), base.Ui32(dh), base.Ui32(de)))
	if dh != n4 {
		goto cH
	}
	di = 0
	if base.B2i32(gb == di)|base.B2i32(ga == di) == di {
		goto cI
	}
cJ:
	bF = 0
	if base.B2i32(n2 == bF)&base.B2i32(bF <= dh) != 0 {
		dj = bF
		goto X
	}
	n5 = base.AtomicNotify(m, dg, int32(0), int32(1))
	dj = bF
	goto X
aF:
	if ga != 0 {
		goto cK
	}
cL:
	gf = gd << 1 & (bD << 29) >> 31 & 2147483647
	gg = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(gg))) = dd
	if dd == gc+124 {
		de = gf
		df = bE
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(dd-4))) = gg
	de = gf
	df = bE
	goto W
cK:
	*(*int32)(unsafe.Add(a, uint32(bE)+80)) = w + 36
	goto cL
cI:
	*(*int32)(unsafe.Add(a, uint32(df)+80)) = 0
	goto cJ
V:
	dt = ds
	goto cz
U:
	dp = w + 24
cM:
	v++
	if v&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	n9 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(dp))), base.Ui32(dq), base.Ui32(dn)))
	if dq != n9 {
		goto cM
	}
	dr = 0
	if base.B2i32(gi == dr)|base.B2i32(gh == dr) == dr {
		goto cN
	}
cO:
	bI = 0
	if base.B2i32(n7 == bI)&base.B2i32(bI <= dq) != 0 {
		ds = bI
		goto V
	}
	oa = base.AtomicNotify(m, dp, int32(0), int32(1))
	ds = bI
	goto V
aE:
	if gh != 0 {
		goto cP
	}
cQ:
	gm = gk << 1 & (bG << 29) >> 31 & 2147483647
	gn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(gn))) = dm
	if dm == gj+124 {
		dn = gm
		do = bH
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(dm-4))) = gn
	dn = gm
	do = bH
	goto U
cP:
	*(*int32)(unsafe.Add(a, uint32(bH)+80)) = w + 36
	goto cQ
cN:
	*(*int32)(unsafe.Add(a, uint32(do)+80)) = 0
	goto cO
b3:
	ob = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = ob
	goto b4
b5:
	gv = 0
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(gv)
	R = j + 20
	of = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if of == gv {
		goto cR
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	Z = 1
	goto h
p:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	og = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if og == 0 {
		goto p
	}
	oh = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(e))) = oh
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if oi == 0 {
		goto p
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(oj)
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if ok == 0 {
		goto p
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(ol)
	om = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if om == 0 {
		goto p
	}
	on = int32(*(*uint8)(unsafe.Add(a, uint32(R)+6)))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(on)
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if oo == 0 {
		goto p
	}
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(R)+8)) = uint8(gw)
	*(*int32)(unsafe.Add(a, uint32(R))) = gw
	op = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(op)
	goto cS
cT:
	if base.B2i32(bJ != 0) == 0 {
		Z = gq
		goto h
	}
	goto aC
aG:
	mQ = gT
	goto ax
b6:
	y = *(*int32)(unsafe.Add(a, uint32(aB)))
	z = y + 20
	m.StepsLeft = b - 1
	gx = Fn1044(m, z)
	a = m.M
	b = m.StepsLeft
	if gx != 0 {
		mP = gx
		goto ay
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if ot == 0 {
		goto d
	}
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	if ou == 1 {
		goto cU
	}
cV:
	du = 0
	*(*uint8)(unsafe.Add(a, uint32(aB)+8)) = uint8(du)
	*(*int32)(unsafe.Add(a, uint32(aB))) = du
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = gu
	m.StepsLeft = b - 1
	Fn5930(m, p+24, p+28, oq)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if bJ == du {
		goto cW
	}
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = dv
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = dv
	ox = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(ox)
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dv
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if 8 <= uint32(gy) {
		goto cX
	}
	m.StepsLeft = b - 1
	oy = Fn5928(m, y+8)
	a = m.M
	b = m.StepsLeft
cY:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bJ
	oz = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(oz)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	m.StepsLeft = b - 1
	oA = Fn5928(m, p+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oB = Fn5928(m, p+8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oC = Fn5928(m, p+4)
	a = m.M
	b = m.StepsLeft
cZ:
	m.StepsLeft = b - 1
	oD = Fn5928(m, p+24)
	a = m.M
	b = m.StepsLeft
	gz = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = 0
	if gz != 0 {
		goto c0
	}
c1:
	if bJ != 0 {
		goto c2
	}
	dH = 0
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	gM = bN & 128
	oM = *(*int32)(unsafe.Add(a, uint32(z)+8))
	gN = bN & 15
	if gN == dH {
		dJ = dH
		dK = dH
		goto Z
	}
	gO = m.G1
	bO = gO + 52
	oN = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	gP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if oN != gP&1073741823 {
		dO = 63
		goto aa
	}
	if bN&3 != 1 {
		goto aH
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if gQ == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = gQ - 1
	dP = 0
c3:
	if dP != 0 {
		gT = dP
		goto aG
	}
c4:
	m.G0 = p + 32
	goto cT
cU:
	ov = *(*int32)(unsafe.Add(a, uint32(y)+44))
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = ov - 1
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if ow == 0 {
		goto d
	}
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto cZ
cX:
	if uint32(gy) < 11 {
		goto cY
	}
	goto c
c0:
	m.StepsLeft = b - 1
	Fn1062(m, gz)
	a = m.M
	b = m.StepsLeft
	goto c1
c2:
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if oE != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	gA = 0
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if 4 <= uint32(gB) {
		goto c5
	}
	gD = 0
c6:
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(gD)
	gE = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(gE)
	oG = *(*int32)(unsafe.Add(a, uint32(y)+44))
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = oG + gE
c7:
	dy = 0
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	gF = bK & 128
	oH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	gG = bK & 15
	if gG == dy {
		dA = dy
		dB = dy
		goto ab
	}
	gH = m.G1
	bL = gH + 52
	oI = *(*int32)(unsafe.Add(a, uint32(bL)+20))
	gI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if oI != gI&1073741823 {
		dF = 63
		goto ac
	}
	if bK&3 != 1 {
		goto aI
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if gJ == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = gJ - 1
	dG = 0
c8:
	if dG != 0 {
		gT = dG
		goto aG
	}
	oL = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(oL)
	goto c4
c5:
	switch gB - 4 {
	case 0, 1, 2, 3:
	case 4:
		goto c9
	case 5:
		goto da
	case 6:
		dw = 0
		dx = gA
		goto ad
	default:
		goto c
	}
	gD = 1
	goto c6
ad:
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(dx)
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(dw)
	oF = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(oF)
	goto c7
da:
	gC = 1
	dw = gC
	dx = gC
	goto ad
c9:
	dw = 1
	dx = gA
	goto ad
ac:
	dG = dF
	goto c8
ab:
	dC = y + 24
db:
	v++
	if v&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	oJ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(dC))), base.Ui32(dD), base.Ui32(dA)))
	if dD != oJ {
		goto db
	}
	dE = 0
	if base.B2i32(gG == dE)|base.B2i32(gF == dE) == dE {
		goto dc
	}
dd:
	bM = 0
	if base.B2i32(oH == bM)&base.B2i32(bM <= dD) != 0 {
		dF = bM
		goto ac
	}
	oK = base.AtomicNotify(m, dC, int32(0), int32(1))
	dF = bM
	goto ac
aI:
	if gF != 0 {
		goto de
	}
df:
	gK = gI << 1 & (bK << 29) >> 31 & 2147483647
	gL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(gL))) = dz
	if dz == gH+124 {
		dA = gK
		dB = bL
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(dz-4))) = gL
	dA = gK
	dB = bL
	goto ab
de:
	*(*int32)(unsafe.Add(a, uint32(bL)+80)) = y + 36
	goto df
dc:
	*(*int32)(unsafe.Add(a, uint32(dB)+80)) = 0
	goto dd
aa:
	dP = dO
	goto c3
Z:
	dL = y + 24
dg:
	v++
	if v&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	oO = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(dL))), base.Ui32(dM), base.Ui32(dJ)))
	if dM != oO {
		goto dg
	}
	dN = 0
	if base.B2i32(gN == dN)|base.B2i32(gM == dN) == dN {
		goto dh
	}
di:
	bP = 0
	if base.B2i32(oM == bP)&base.B2i32(bP <= dM) != 0 {
		dO = bP
		goto aa
	}
	oP = base.AtomicNotify(m, dL, int32(0), int32(1))
	dO = bP
	goto aa
aH:
	if gM != 0 {
		goto dj
	}
dk:
	gR = gP << 1 & (bN << 29) >> 31 & 2147483647
	gS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(gS))) = dI
	if dI == gO+124 {
		dJ = gR
		dK = bO
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(dI-4))) = gS
	dJ = gR
	dK = bO
	goto Z
dj:
	*(*int32)(unsafe.Add(a, uint32(bO)+80)) = y + 36
	goto dk
dh:
	*(*int32)(unsafe.Add(a, uint32(dK)+80)) = 0
	goto di
ce:
	oS = m.G1
	*(*int32)(unsafe.Add(a, uint32(oS+40))) = gW
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	o1 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = o1
	g4 = aR + 12
	o2 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	m.StepsLeft = b - 1
	Fn6901(m, g0, g4, o2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o3 = Fn5928(m, g4)
	a = m.M
	b = m.StepsLeft
	o4 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	g5 = 1
	if uint32(o4-g5) <= uint32(g5) {
		goto dm
	}
dn:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
	goto T
cf:
	switch g1 - 4 {
	case 0, 1, 2, 3, 5:
		goto dl
	case 4:
		goto do
	case 6:
		goto dp
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8596313
	base.Wasm_trap_unreachable()
	for {
	}
do:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8601643
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	m.StepsLeft = b - 1
	o0 = Fn5928(m, gY)
	a = m.M
	b = m.StepsLeft
	goto ch
dm:
	m.StepsLeft = b - 1
	o5 = Fn5928(m, gY)
	a = m.M
	b = m.StepsLeft
	goto dn
ci:
	o6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(o6+40))) = g6
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	g8 = 1960
	goto bI
bJ:
	if ha == 0 {
		goto d
	}
	pc = *(*int32)(unsafe.Add(a, uint32(c)+136))
	dQ = pc + 8
	pd = m.G0
	K = pd - 32
	m.G0 = K
	if ba == ae {
		goto dq
	}
	k = ba - ae
	m0 = 0
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = m0
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = m0
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+8)))
	if 4 <= uint32(hb) {
		goto dr
	}
	hc = 0
	m.StepsLeft = b - 1
	aS = Fn6896(m, dQ, l0, K+16, ae, k)
	a = m.M
	b = m.StepsLeft
	if aS == hc {
		be = hc
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k + aS
	pg = m.G0
	bS = pg - 16
	m.G0 = bS
	dR = k & 2147483632
	if dR != 0 {
		goto ds
	}
dt:
	hf = k & 15
	if hf == 0 {
		aE = k
		goto af
	}
	hg = hf
	bU = dR
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pj = int32(*(*int8)(unsafe.Add(a, uint32(aS+bU))))
	if pj < 0 {
		goto dv
	}
	hh = 1
	hi = hg - hh
	if hi != 0 {
		hg = hi
		bU = bU + hh
		goto du
	}
	aE = k
af:
	m.G0 = bS + 16
	if aE != k {
		goto dw
	}
	hr = 0
dx:
	m.StepsLeft = b - 1
	pp = Fn5985(m, l0, K+8, hr)
	a = m.M
	b = m.StepsLeft
	be = pp
ae:
	hM = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if hM != 0 {
		goto dy
	}
dz:
	hN = *(*int32)(unsafe.Add(a, uint32(K)+28))
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = hO
	if hN == hO {
		d1 = be
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn1062(m, hN)
	a = m.M
	b = m.StepsLeft
	d1 = be
aJ:
	m.G0 = K + 32
	ca = d1
	goto bU
dA:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	pe = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[29])))
	d1 = pf
	goto aJ
dB:
	hs = 0
	m.StepsLeft = b - 1
	aF = Fn6897(m, dQ, l0, K+16, ae, k)
	a = m.M
	b = m.StepsLeft
	if aF == hs {
		be = hs
		goto ae
	}
	aG = 0
	if aF != 0 {
		goto dC
	}
	bZ = 2
dD:
	if uint32(k) <= 15 {
		goto dE
	}
	m.StepsLeft = b - 1
	pw = Fn330(m, bZ, k)
	a = m.M
	b = m.StepsLeft
	if pw != 0 {
		goto ag
	}
	if uint32(k) < 1073741823 {
		goto f
	}
	px = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	hK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = px + hK
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	py = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = py - hK
	hL = aG
dF:
	d0 = hL
aK:
	be = d0
	goto ae
dr:
	switch hb - 4 {
	case 0, 1, 2, 3, 5:
		goto dB
	case 4:
		goto G
	case 6:
		goto F
	default:
		goto c
	}
ds:
	bT = 0
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = aS + bT
	m.StepsLeft = b - 1
	ph = Fn311(m, hd)
	a = m.M
	b = m.StepsLeft
	if ph == 0 {
		goto dH
	}
	he = bT + 16
	if dR != he {
		bT = he
		goto dG
	}
	goto dt
dH:
	m.StepsLeft = b - 1
	Fn312(m, bS+8, hd)
	a = m.M
	b = m.StepsLeft
	pi = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aE = pi + bT
	goto af
dv:
	aE = bU
	goto af
dw:
	if uint32(k) < uint32(aE) {
		goto dA
	}
	pk = m.G0
	bb = pk - 16
	m.G0 = bb
	bc = aE + aS
	S = k - aE
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = S & -16
	if dS != 0 {
		goto dJ
	}
dK:
	hl = S & 15
	if hl != 0 {
		goto dL
	}
	bd = 1
w:
	m.G0 = bb + 16
	if bd != 0 {
		goto dM
	}
	hq = 2
dN:
	hr = hq
	goto dx
dO:
	m.StepsLeft = b - 1
	Fn237(m, bX, S, 21522108)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	m.StepsLeft = b - 1
	Fn226(m, bY, S, S, 21522124)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	dW = 0
	if hp&254 != 194 {
		bd = dW
		goto w
	}
	bX = dV + 1
	if bX == S {
		bd = dW
		goto w
	}
	if uint32(S) <= uint32(bX) {
		goto dO
	}
	po = int32(*(*int8)(unsafe.Add(a, uint32(bc+bX))))
	if -64 <= po {
		bd = dW
		goto w
	}
	bY = dV + 2
	if uint32(bY) <= uint32(S) {
		goto dQ
	}
	goto dP
dJ:
	bV = 0
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = bc + bV
	m.StepsLeft = b - 1
	pl = Fn311(m, hj)
	a = m.M
	b = m.StepsLeft
	if pl == 0 {
		goto dS
	}
	hk = bV + 16
	if dS != hk {
		bV = hk
		goto dR
	}
	goto dK
dS:
	m.StepsLeft = b - 1
	Fn312(m, bb+8, hj)
	a = m.M
	b = m.StepsLeft
	pm = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+8)))
	dV = pm + bV
	hp = pn
	goto aL
dL:
	dT = bc + S&2147483632
	dU = dS
	hm = hl
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = int32(*(*int8)(unsafe.Add(a, uint32(dT))))
	if hn < 0 {
		dV = dU
		hp = hn
		goto aL
	}
	bW = 1
	ho = hm - bW
	if ho != 0 {
		dT = dT + bW
		dU = dU + bW
		hm = ho
		goto dT
	}
	bd = bW
	goto w
dQ:
	bc = bc + bY
	S = S - bY
	goto dI
dM:
	hq = 1
	goto dN
dC:
	bZ = aF
	goto dD
ag:
	m.StepsLeft = b - 1
	pA = Fn5975(m, l0, aF, k, aG)
	a = m.M
	b = m.StepsLeft
	d0 = pA
	goto aK
f:
	m.StepsLeft = b - 1
	pz = Fn5976(m, l0, aF, k, aG)
	a = m.M
	b = m.StepsLeft
	d0 = pz
	goto aK
dE:
	if k == 0 {
		goto ag
	}
	ht = k & 3
	if 4 <= uint32(k) {
		goto dU
	}
	hx = aG
	hy = aG
dV:
	dZ = bZ + hy<<1
	hz = hx
	hA = ht
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pu = int32(*(*uint16)(unsafe.Add(a, uint32(dZ))))
	hB = pu | hz
	hC = hA - 1
	if hC != 0 {
		dZ = dZ + 2
		hz = hB
		hA = hC
		goto dW
	}
	hD = hB
dX:
	if uint32(hD&65535) <= 255 {
		goto ag
	}
	if 2 < uint32(k) {
		goto f
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	pv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hE = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[30])))
	if k == 1 {
		goto dY
	}
	if 127 < uint32(b0) {
		goto f
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[31]))))
	if hF == 255 {
		goto f
	}
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+2)))
	if 127 < uint32(hG) {
		goto f
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+uint32(_consts[31]))))
	if hH == 255 {
		goto f
	}
	hI = hE + hF<<8 + hH<<2
dZ:
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	if hJ != 0 {
		hL = hJ
		goto dF
	}
	goto f
dU:
	aT = bZ
	hu = aG
	hv = aG
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pq = int32(*(*uint16)(unsafe.Add(a, uint32(aT+6))))
	hw = 4
	pr = int32(*(*uint16)(unsafe.Add(a, uint32(aT+hw))))
	ps = int32(*(*uint16)(unsafe.Add(a, uint32(aT+2))))
	pt = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	dX = pq | (pr | (ps | (pt | hu)))
	dY = hv + hw
	if k&12 != dY {
		aT = aT + 8
		hu = dX
		hv = dY
		goto d0
	}
	if ht == 0 {
		hD = dX
		goto dX
	}
	hx = dX
	hy = dY
	goto dV
dY:
	if 255 < uint32(b0) {
		goto f
	}
	hI = hE + b0<<2 + 16384
	goto dZ
dy:
	*(*int32)(unsafe.Add(a, uint32(hM)+4)) = 0
	goto dz
d1:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	pD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[29])))
	ea = pE
	goto aA
d2:
	h6 = 0
	m.StepsLeft = b - 1
	b8 = Fn6897(m, d2, l0, L+16, ae, A)
	a = m.M
	b = m.StepsLeft
	if b8 == h6 {
		bi = h6
		goto N
	}
	if uint32(A) <= 2 {
		goto d3
	}
	if uint32(A) < 1073741823 {
		goto g
	}
	pP = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ie = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = pP + ie
	ig = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, ig)
	a = m.M
	b = m.StepsLeft
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = pQ - ie
	ii = ig
d4:
	bi = ii
	goto N
bL:
	switch hP - 4 {
	case 0, 1, 2, 3, 5:
		goto d2
	case 4:
		goto G
	case 6:
		goto F
	default:
		goto c
	}
bM:
	b2 = 0
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = aU + b2
	m.StepsLeft = b - 1
	pG = Fn311(m, hR)
	a = m.M
	b = m.StepsLeft
	if pG == 0 {
		goto d6
	}
	hS = b2 + 16
	if d3 != hS {
		b2 = hS
		goto d5
	}
	goto bN
d6:
	m.StepsLeft = b - 1
	Fn312(m, b1+8, hR)
	a = m.M
	b = m.StepsLeft
	pH = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aH = pH + b2
	goto O
bP:
	aH = b3
	goto O
bQ:
	if uint32(A) < uint32(aH) {
		goto d1
	}
	pJ = m.G0
	bf = pJ - 16
	m.G0 = bf
	bg = aH + aU
	T = A - aH
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = T & -16
	if d4 != 0 {
		goto d8
	}
d9:
	hZ = T & 15
	if hZ != 0 {
		goto ea
	}
	bh = 1
x:
	m.G0 = bf + 16
	if bh != 0 {
		goto eb
	}
	h4 = 2
ec:
	h5 = h4
	goto bR
ed:
	m.StepsLeft = b - 1
	Fn237(m, b6, T, 21522108)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	m.StepsLeft = b - 1
	Fn226(m, b7, T, T, 21522124)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	d8 = 0
	if h3&254 != 194 {
		bh = d8
		goto x
	}
	b6 = d7 + 1
	if b6 == T {
		bh = d8
		goto x
	}
	if uint32(T) <= uint32(b6) {
		goto ed
	}
	pN = int32(*(*int8)(unsafe.Add(a, uint32(bg+b6))))
	if -64 <= pN {
		bh = d8
		goto x
	}
	b7 = d7 + 2
	if uint32(b7) <= uint32(T) {
		goto ef
	}
	goto ee
d8:
	b4 = 0
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = bg + b4
	m.StepsLeft = b - 1
	pK = Fn311(m, hX)
	a = m.M
	b = m.StepsLeft
	if pK == 0 {
		goto eh
	}
	hY = b4 + 16
	if d4 != hY {
		b4 = hY
		goto eg
	}
	goto d9
eh:
	m.StepsLeft = b - 1
	Fn312(m, bf+8, hX)
	a = m.M
	b = m.StepsLeft
	pL = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+8)))
	d7 = pL + b4
	h3 = pM
	goto aM
ea:
	d5 = bg + T&2147483632
	d6 = d4
	h0 = hZ
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = int32(*(*int8)(unsafe.Add(a, uint32(d5))))
	if h1 < 0 {
		d7 = d6
		h3 = h1
		goto aM
	}
	b5 = 1
	h2 = h0 - b5
	if h2 != 0 {
		d5 = d5 + b5
		d6 = d6 + b5
		h0 = h2
		goto ei
	}
	bh = b5
	goto x
ef:
	bg = bg + b7
	T = T - b7
	goto d7
eb:
	h4 = 1
	goto ec
ah:
	ii = d9
	goto d4
g:
	m.StepsLeft = b - 1
	pR = Fn5976(m, l0, b8, A, 0)
	a = m.M
	b = m.StepsLeft
	d9 = pR
	goto ah
ej:
	ih = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[29])))
	if ih != 0 {
		d9 = ih
		goto ah
	}
	goto g
d3:
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if A == 0 {
		goto ej
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[30])))
	if A == 1 {
		goto ek
	}
	if 127 < uint32(b9) {
		goto g
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[31]))))
	if h9 == 255 {
		goto g
	}
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+2)))
	if 127 < uint32(ia) {
		goto g
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+uint32(_consts[31]))))
	if ib == 255 {
		goto g
	}
	ic = h8 + h9<<8 + ib<<2
el:
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	if id == 0 {
		goto g
	}
	d9 = id
	goto ah
ek:
	if 255 < uint32(b9) {
		goto g
	}
	ic = h8 + b9<<2 + 16384
	goto el
bS:
	*(*int32)(unsafe.Add(a, uint32(ij)+4)) = 0
	goto bT
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 9
	pU = 40
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(pU)
	goto bx
b:
	uH = *(*int32)(unsafe.Add(a, uint32(r)+124))
	switch uH - 1 {
	case 0:
		goto em
	case 1:
		goto en
	default:
		ax = C
		P = r
		goto e
	}
m:
	C = 0
	r = a4
	O = a5
	goto b
ai:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cb != 0 {
		goto eo
	}
	fn = bw
ep:
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if mr == fn {
		goto eq
	}
	if 1073741823 <= uint32(fn-mr) {
		goto er
	}
	mu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	uE = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if uE == 1 {
		goto es
	}
	m.StepsLeft = b - 1
	uG = Fn5138(m, c+20, mu, 0)
	a = m.M
	b = m.StepsLeft
	C = uG
	r = c
	O = q
	goto b
by:
	pV = *(*int32)(unsafe.Add(a, uint32(l1)))
	ec = *(*int32)(unsafe.Add(a, uint32(pV+32)))
	f = c + 20
	pW = m.G0
	af = pW - 16
	m.G0 = af
	pX = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	m2 = *(*int64)(unsafe.Add(a, uint32(pX+24)))
	if m2&-4294967296 != -523986010112 {
		goto et
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	if aX != 0 {
		goto ai
	}
	a4 = c
	a5 = q
	goto m
aN:
	rb = m.G1
	*(*int32)(unsafe.Add(a, uint32(rb+40))) = kC
	goto u
aO:
	ra = m.G1
	*(*int32)(unsafe.Add(a, uint32(ra+40))) = kB
	goto v
et:
	N = base.I32_wrap_i64(m2)
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = N
	s = N + 20
	m.StepsLeft = b - 1
	in = Fn1044(m, s)
	a = m.M
	b = m.StepsLeft
	if in != 0 {
		kB = in
		goto aO
	}
	ed = 0
	io = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if 4 <= uint32(io) {
		goto ev
	}
	ir = ed
ew:
	pY = *(*int32)(unsafe.Add(a, uint32(N)+44))
	eg = 1
	*(*int32)(unsafe.Add(a, uint32(N)+44)) = pY + eg
	*(*uint8)(unsafe.Add(a, uint32(af)+14)) = uint8(ir)
	*(*uint16)(unsafe.Add(a, uint32(af)+12)) = uint16(eg)
	is = eg
ex:
	eh = 0
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	it = cd & 128
	pZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	iu = cd & 15
	if iu == eh {
		ej = eh
		ek = eh
		goto aj
	}
	iv = m.G1
	ce = iv + 52
	p0 = *(*int32)(unsafe.Add(a, uint32(ce)+20))
	iw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if p0 != iw&1073741823 {
		eo = 63
		goto ak
	}
	if cd&3 != 1 {
		goto aP
	}
	ix = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ix == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = ix - 1
	ep = 0
ey:
	if ep != 0 {
		kC = ep
		goto aN
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ec)+24))
	p3 = *(*int32)(unsafe.Add(a, uint32(ec)+28))
	bj = 0
	p4 = m.G0
	ag = p4 - 16
	m.G0 = ag
	m3 = 0
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = m3
	*(*int64)(unsafe.Add(a, uint32(ag))) = m3
	aa = p3 - eq
	er = N + 8
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(er)+8)))
	if 4 <= uint32(iA) {
		goto ez
	}
	m.StepsLeft = b - 1
	es = Fn6896(m, er, l0, ag, eq, aa)
	a = m.M
	b = m.StepsLeft
	if es == 0 {
		aX = bj
		goto q
	}
	if uint32(aa) < 101 {
		goto aQ
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if p5 == 2 {
		goto aQ
	}
	m.StepsLeft = b - 1
	p6 = Fn5134(m, f)
	a = m.M
	b = m.StepsLeft
	if p6 == 0 {
		aX = bj
		goto q
	}
aQ:
	p7 = m.G0
	d = p7 - 512
	m.G0 = d
	iB = c + 24
	iC = 1
	p8 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if p8 == iC {
		goto eA
	}
	if aa == 0 {
		goto eB
	}
	ah = aa
	eu = es
eC:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	E = 0
	ci = 0
	ev = bj
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = E + eu
	F = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	if 0 <= F {
		goto eE
	}
	iH = 255
	if uint32((base.I32_clz((F^-1)&iH)-29)&iH) <= 252 {
		goto eF
	}
	ai = base.I32_clz(F<<24 ^ -1)
	iJ = E + ai
	if uint32(ah) < uint32(iJ) {
		goto eG
	}
	iS = -32
	ew = aI + 1
	ck = int32(*(*int8)(unsafe.Add(a, uint32(ew))))
	if base.B2i32(F == iS)&base.B2i32(ck&iS != -96)|base.B2i32(F == -19)&base.B2i32(-97 < ck)|(base.B2i32(F == -16)&base.B2i32(ck < -112)|base.B2i32(F == -12)&base.B2i32(-113 < ck)) != 0 {
		goto eH
	}
	if uint32(F) <= 4294967231 {
		goto y
	}
	qf = int32(*(*int8)(unsafe.Add(a, uint32(ew))))
	if -64 <= qf {
		goto aR
	}
	if ai == 2 {
		goto y
	}
	qg = int32(*(*int8)(unsafe.Add(a, uint32(aI+2))))
	if -65 < qg {
		goto aR
	}
	if ai == 3 {
		goto y
	}
	qh = int32(*(*int8)(unsafe.Add(a, uint32(aI+3))))
	if qh < -64 {
		goto eI
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+496)) = E
	iT = d + 501
	m.StepsLeft = b - 1
	Fn11121(m, iT, 8403555, d+496, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+480)) = iT
	m.StepsLeft = b - 1
	Fn11038(m, ab, 49, d+480, 1)
	a = m.M
	b = m.StepsLeft
	h = 0
a:
	m.G0 = d + 512
	aX = h
q:
	ki = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ki != 0 {
		goto eJ
	}
eK:
	kj = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 0
	if kj != 0 {
		goto eL
	}
eM:
	m.G0 = ag + 16
	if is != 0 {
		goto eN
	}
eO:
	m.G0 = af + 16
	goto eu
ev:
	switch io - 4 {
	case 0, 1, 2, 3:
	case 4:
		goto eP
	case 5:
		goto eQ
	case 6:
		ee = ed
		ef = 0
		goto al
	default:
		goto c
	}
	ir = 1
	goto ew
al:
	*(*uint8)(unsafe.Add(a, uint32(af)+14)) = uint8(ee)
	*(*uint8)(unsafe.Add(a, uint32(af)+13)) = uint8(ef)
	iq = 0
	*(*uint8)(unsafe.Add(a, uint32(af)+12)) = uint8(iq)
	is = iq
	goto ex
eQ:
	ip = 1
	ee = ip
	ef = ip
	goto al
eP:
	ee = ed
	ef = 1
	goto al
ak:
	ep = eo
	goto ey
aj:
	el = N + 24
eR:
	v++
	if v&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	p1 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(el))), base.Ui32(em), base.Ui32(ej)))
	if em != p1 {
		goto eR
	}
	en = 0
	if base.B2i32(iu == en)|base.B2i32(it == en) == en {
		goto eS
	}
eT:
	cf = 0
	if base.B2i32(pZ == cf)&base.B2i32(cf <= em) != 0 {
		eo = cf
		goto ak
	}
	p2 = base.AtomicNotify(m, el, int32(0), int32(1))
	eo = cf
	goto ak
aP:
	if it != 0 {
		goto eU
	}
eV:
	iy = iw << 1 & (cd << 29) >> 31 & 2147483647
	iz = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(iz))) = ei
	if ei == iv+124 {
		ej = iy
		ek = ce
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ei-4))) = iz
	ej = iy
	ek = ce
	goto aj
eU:
	*(*int32)(unsafe.Add(a, uint32(ce)+80)) = N + 36
	goto eV
eS:
	*(*int32)(unsafe.Add(a, uint32(ek)+80)) = 0
	goto eT
eW:
	m.StepsLeft = b - 1
	cv = Fn6897(m, er, l0, ag, eq, aa)
	a = m.M
	b = m.StepsLeft
	if cv == 0 {
		aX = bj
		goto q
	}
	if uint32(aa) < 101 {
		goto aS
	}
	qE = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if qE == 2 {
		goto aS
	}
	m.StepsLeft = b - 1
	qF = Fn5134(m, f)
	a = m.M
	b = m.StepsLeft
	if qF == 0 {
		aX = bj
		goto q
	}
aS:
	j6 = c + 24
	j7 = 1
	j8 = cv + aa<<(uint(j7)%32)
	qG = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if qG != j7 {
		eS = cv
		goto aT
	}
	if aa == 0 {
		goto eX
	}
	bn = cv
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	if uint32(j9) <= 255 {
		goto eZ
	}
	m.StepsLeft = b - 1
	qN = Fn5134(m, f)
	a = m.M
	b = m.StepsLeft
	if qN != 0 {
		eS = bn
		goto aT
	}
	bo = 0
z:
	aX = bo
	goto q
ez:
	switch iA - 4 {
	case 0, 1, 2, 3, 5:
		goto eW
	case 4:
		goto G
	case 6:
		goto F
	default:
		goto c
	}
aU:
	qC = m.G0
	cu = qC - 16
	m.G0 = cu
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = j4
	*(*int32)(unsafe.Add(a, uint32(cu))) = j5
	m.StepsLeft = b - 1
	qD = Fn10873(m, 8584077, cu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = qD
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	j3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	j4 = j3
	j5 = j3
	goto aU
eA:
	if aa == 0 {
		h = iC
		goto a
	}
	et = aa
	cg = es
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iD = int32(*(*int8)(unsafe.Add(a, uint32(cg))))
	if 0 <= iD {
		goto e1
	}
	m.StepsLeft = b - 1
	qe = Fn5134(m, f)
	a = m.M
	b = m.StepsLeft
	if qe != 0 {
		ah = et
		eu = cg
		goto eC
	}
	h = 0
	goto a
e1:
	iE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if iE == p9 {
		goto e2
	}
	iF = iE
e3:
	qc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(iF+qc))) = uint8(iD)
	ch = 1
	qd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = qd + ch
	iG = et - ch
	if iG != 0 {
		et = iG
		cg = cg + ch
		goto e0
	}
	h = ch
	goto a
e2:
	m.StepsLeft = b - 1
	qa = Fn1105(m, iB, 1)
	a = m.M
	b = m.StepsLeft
	if qa != 0 {
		qb = *(*int32)(unsafe.Add(a, uint32(f)+16))
		iF = qb
		goto e3
	}
	h = 0
	goto a
e4:
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = G
	j2 = d + 501
	m.StepsLeft = b - 1
	Fn11121(m, j2, 8403555, d+176, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = j2
	m.StepsLeft = b - 1
	Fn11038(m, ac, 49, d+160, 1)
	a = m.M
	b = m.StepsLeft
	h = 1
	goto a
eH:
	*(*int32)(unsafe.Add(a, uint32(d)+432)) = E
	j1 = d + 501
	m.StepsLeft = b - 1
	Fn11121(m, j1, 8403555, d+432, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = j1
	m.StepsLeft = b - 1
	Fn11038(m, ab, 49, d+416, 1)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto a
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+464)) = jZ
	j0 = d + 501
	m.StepsLeft = b - 1
	Fn11121(m, j0, 8401618, d+464, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+448)) = j0
	m.StepsLeft = b - 1
	Fn11038(m, ab, 48, d+448, 1)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto a
e5:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	qo = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(qo-bl) < uint32(bk) {
		goto e6
	}
	jj = bl
e7:
	eI = jj + bk
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eI
	if uint32(eI) <= uint32(bl) {
		j4 = eI
		j5 = bl
		goto aU
	}
	qr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	cn = eH
	G = 0
	aJ = qr + bl<<1
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = G + eu
	B = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	if 0 <= B {
		goto e9
	}
	jk = 255
	if uint32((base.I32_clz((B^-1)&jk)-29)&jk) <= 252 {
		goto fa
	}
	aj = base.I32_clz(B<<24 ^ -1)
	jm = G + aj
	if uint32(ah) < uint32(jm) {
		goto fb
	}
	jt = -32
	eJ = aK + 1
	cp = int32(*(*int8)(unsafe.Add(a, uint32(eJ))))
	if base.B2i32(B == jt)&base.B2i32(cp&jt != -96)|base.B2i32(B == -19)&base.B2i32(-97 < cp)|(base.B2i32(B == -16)&base.B2i32(cp < -112)|base.B2i32(B == -12)&base.B2i32(-113 < cp)) != 0 {
		goto e4
	}
	ju = B & 255
	if 4294967231 < uint32(B) {
		goto fc
	}
fd:
	jw = -1
	jx = ju & int32(int64(jw<<(uint(7-aj)%32))^int64(jw))
	eK = aj - 1
	jy = eK & 3
	if jy != 0 {
		goto fe
	}
	eO = jx
	jG = cn
	jH = aK
	jI = eJ
	jJ = eK
ff:
	jK = 2
	qw = *(*int32)(unsafe.Add(a, uint32(aj<<(uint(jK)%32))+uint32(_consts[32])))
	if 3 <= uint32(aj-jK) {
		goto fg
	}
	bm = eO
	cr = jG
	cs = jI
fh:
	if base.B2i32(cr&67108832 == 864)|base.B2i32(uint32(bm) < uint32(qw)) != 0 {
		goto fi
	}
	if uint32(cs) <= 65535 {
		eQ = bm
		eR = cr
		ct = aJ
		goto am
	}
	if uint32(cs) <= 1114111 {
		goto fj
	}
	jS = bm
fk:
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = jS
	jT = d + 501
	m.StepsLeft = b - 1
	Fn11121(m, jT, 8401618, d+208, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = jT
	m.StepsLeft = b - 1
	Fn11038(m, ac, 48, d+192, 1)
	a = m.M
	b = m.StepsLeft
	h = 1
	goto a
aW:
	ji = jh + 1
	if uint32(ji) < uint32(ah) {
		E = ji
		ci = eH
		ev = bk
		goto eD
	}
	goto e5
eE:
	jh = E
	eH = ci
	bk = ev + 1
	goto aW
eF:
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = E
	iI = d + 501
	m.StepsLeft = b - 1
	Fn11121(m, iI, 8403555, d+272, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = iI
	m.StepsLeft = b - 1
	Fn11038(m, ab, 49, d+256, 1)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto a
eG:
	if uint32(ah) < uint32(E+2) {
		goto fl
	}
	iL = -32
	cj = int32(*(*int8)(unsafe.Add(a, uint32(aI+1))))
	if base.B2i32(F == iL)&base.B2i32(cj&iL != -96)|base.B2i32(F == -19)&base.B2i32(-97 < cj) != 0 {
		goto aX
	}
	iM = base.B2i32(cj < -112)
	if iM&base.B2i32(F == -16) != 0 {
		goto aX
	}
	if iM|base.B2i32(F != -12) != 0 {
		goto fm
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = E
	iN = d + 501
	m.StepsLeft = b - 1
	Fn11121(m, iN, 8403555, d+304, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = iN
	m.StepsLeft = b - 1
	Fn11038(m, ab, 49, d+288, 1)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto a
fl:
	iK = 0
	m.StepsLeft = b - 1
	Fn11038(m, ab, 131, iK, 1)
	a = m.M
	b = m.StepsLeft
	h = iK
	goto a
fm:
	if -64 <= cj {
		goto fn
	}
	if ai == 3 {
		goto fo
	}
	if uint32(ah) < uint32(E+3) {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = E
	iR = d + 501
	m.StepsLeft = b - 1
	Fn11121(m, iR, 8403555, d+368, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = iR
	m.StepsLeft = b - 1
	Fn11038(m, ab, 49, d+352, 1)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto a
fn:
	*(*int32)(unsafe.Add(a, uint32(d)+400)) = E
	iO = d + 501
	m.StepsLeft = b - 1
	Fn11121(m, iO, 8403555, d+400, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+384)) = iO
	m.StepsLeft = b - 1
	Fn11038(m, ab, 49, d+384, 1)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto a
fo:
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = E
	iP = d + 501
	m.StepsLeft = b - 1
	Fn11121(m, iP, 8403555, d+336, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = iP
	m.StepsLeft = b - 1
	Fn11038(m, ab, 49, d+320, 1)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto a
fp:
	iQ = 0
	m.StepsLeft = b - 1
	Fn11038(m, ab, 131, iQ, 1)
	a = m.M
	b = m.StepsLeft
	h = iQ
	goto a
an:
	jh = iJ - 1
	eH = eF
	bk = eG + ev
	goto aW
y:
	iV = -1
	iW = F & 255 & int32(int64(iV<<(uint(7-ai)%32))^int64(iV))
	ex = ai - 1
	iX = ex & 3
	if iX != 0 {
		goto fq
	}
	eB = iW
	i5 = ci
	i6 = aI
	i7 = ew
	i8 = ex
fr:
	i9 = 2
	qj = *(*int32)(unsafe.Add(a, uint32(ai<<(uint(i9)%32))+uint32(_consts[32])))
	if 3 <= uint32(ai-i9) {
		goto fs
	}
	eD = eB
	cm = i5
	eE = i7
ft:
	if base.B2i32(cm&67108832 == 864)|base.B2i32(uint32(eD) < uint32(qj)) != 0 {
		jZ = -1
		goto aV
	}
	if uint32(eE) < 65536 {
		eF = cm
		eG = 1
		goto an
	}
	if 1114112 <= uint32(eE) {
		jZ = eD
		goto aV
	}
	eF = cm
	eG = 2
	goto an
eI:
	iU = 1
	if ai == iU {
		eF = ci
		eG = iU
		goto an
	}
	goto y
fq:
	ey = iW
	iY = aI
	iZ = iX
	i0 = ex
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = ey << 6
	ez = 1
	eA = iY + ez
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	i2 = i1 | qi&63
	i3 = i0 - ez
	i4 = iZ - ez
	if i4 != 0 {
		ey = i2
		iY = eA
		iZ = i4
		i0 = i3
		goto fu
	}
	eB = i2
	i5 = ey
	i6 = eA
	i7 = i1
	i8 = i3
	goto fr
fs:
	ja = eB
	aV = i6 + 4
	jb = i8
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(aV-1))))
	cl = 63
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(aV-2))))
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(aV-3))))
	eC = 6
	jc = qk&cl | (ql&cl|(ja<<12|qm&cl<<(uint(eC)%32)))<<(uint(eC)%32)
	jd = jc << (uint(eC) % 32)
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	je = jd | qn&cl
	jf = 4
	jg = jb - jf
	if jg != 0 {
		ja = je
		aV = aV + jf
		jb = jg
		goto fv
	}
	eD = je
	cm = jc
	eE = jd
	goto ft
e6:
	m.StepsLeft = b - 1
	qp = Fn1106(m, iB, bk)
	a = m.M
	b = m.StepsLeft
	if qp != 0 {
		qq = *(*int32)(unsafe.Add(a, uint32(f)+16))
		jj = qq
		goto e7
	}
	h = 0
	goto a
fw:
	h = jX
	goto a
aY:
	jX = 1
	jY = jV + jX
	if uint32(jY) < uint32(ah) {
		cn = jU
		G = jY
		aJ = jW + 2
		goto e8
	}
	goto fw
e9:
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(B)
	jU = cn
	jV = G
	jW = aJ
	goto aY
fa:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	jl = d + 501
	m.StepsLeft = b - 1
	Fn11121(m, jl, 8403555, d+16, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = jl
	m.StepsLeft = b - 1
	Fn11038(m, ac, 49, d, 1)
	a = m.M
	b = m.StepsLeft
	h = 1
	goto a
fb:
	if uint32(ah) < uint32(G+2) {
		goto fx
	}
	jn = -32
	co = int32(*(*int8)(unsafe.Add(a, uint32(aK+1))))
	if base.B2i32(B == jn)&base.B2i32(co&jn != -96)|base.B2i32(B == -19)&base.B2i32(-97 < co) != 0 {
		goto aZ
	}
	jo = base.B2i32(co < -112)
	if jo&base.B2i32(B == -16) != 0 {
		goto aZ
	}
	if jo|base.B2i32(B != -12) != 0 {
		goto fy
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = G
	jp = d + 501
	m.StepsLeft = b - 1
	Fn11121(m, jp, 8403555, d+48, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = jp
	m.StepsLeft = b - 1
	Fn11038(m, ac, 49, d+32, 1)
	a = m.M
	b = m.StepsLeft
	h = 1
	goto a
fx:
	m.StepsLeft = b - 1
	Fn11038(m, ac, 131, 0, 1)
	a = m.M
	b = m.StepsLeft
	h = 1
	goto a
fy:
	if -64 <= co {
		goto fz
	}
	if aj == 3 {
		goto fA
	}
	if uint32(ah) < uint32(G+3) {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = G
	js = d + 501
	m.StepsLeft = b - 1
	Fn11121(m, js, 8403555, d+112, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = js
	m.StepsLeft = b - 1
	Fn11038(m, ac, 49, d+96, 1)
	a = m.M
	b = m.StepsLeft
	h = 1
	goto a
fz:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = G
	jq = d + 501
	m.StepsLeft = b - 1
	Fn11121(m, jq, 8403555, d+144, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = jq
	m.StepsLeft = b - 1
	Fn11038(m, ac, 49, d+128, 1)
	a = m.M
	b = m.StepsLeft
	h = 1
	goto a
fA:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = G
	jr = d + 501
	m.StepsLeft = b - 1
	Fn11121(m, jr, 8403555, d+80, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = jr
	m.StepsLeft = b - 1
	Fn11038(m, ac, 49, d - -64, 1)
	a = m.M
	b = m.StepsLeft
	h = 1
	goto a
fB:
	m.StepsLeft = b - 1
	Fn11038(m, ac, 131, 0, 1)
	a = m.M
	b = m.StepsLeft
	h = 1
	goto a
am:
	*(*uint16)(unsafe.Add(a, uint32(ct))) = uint16(eQ)
	jU = eR
	jV = jm - 1
	jW = ct
	goto aY
fc:
	qs = int32(*(*int8)(unsafe.Add(a, uint32(eJ))))
	if -64 <= qs {
		goto a0
	}
	if aj == 2 {
		goto ao
	}
	qt = int32(*(*int8)(unsafe.Add(a, uint32(aK+2))))
	if -65 < qt {
		goto a0
	}
	if aj == 3 {
		goto ao
	}
	qu = int32(*(*int8)(unsafe.Add(a, uint32(aK+3))))
	if qu < -64 {
		goto ao
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = G
	jv = d + 501
	m.StepsLeft = b - 1
	Fn11121(m, jv, 8403555, d+240, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = jv
	m.StepsLeft = b - 1
	Fn11038(m, ac, 49, d+224, 1)
	a = m.M
	b = m.StepsLeft
	h = 1
	goto a
ao:
	if aj == 1 {
		eQ = ju
		eR = cn
		ct = aJ
		goto am
	}
	goto fd
fe:
	eL = jx
	jz = aK
	jA = jy
	jB = eK
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = eL << 6
	eM = 1
	eN = jz + eM
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	jD = jC | qv&63
	jE = jB - eM
	jF = jA - eM
	if jF != 0 {
		eL = jD
		jz = eN
		jA = jF
		jB = jE
		goto fC
	}
	eO = jD
	jG = eL
	jH = eN
	jI = jC
	jJ = jE
	goto ff
fg:
	jL = eO
	aW = jH + 4
	jM = jJ
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(aW-1))))
	cq = 63
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(aW-2))))
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(aW-3))))
	eP = 6
	jN = qx&cq | (qy&cq|(jL<<12|qz&cq<<(uint(eP)%32)))<<(uint(eP)%32)
	jO = jN << (uint(eP) % 32)
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	jP = jO | qA&cq
	jQ = 4
	jR = jM - jQ
	if jR != 0 {
		jL = jP
		aW = aW + jQ
		jM = jR
		goto fD
	}
	bm = jP
	cr = jN
	cs = jO
	goto fh
fj:
	qB = int32(uint32(cs)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(qB)
	eQ = bm&1023 | -9216
	eR = cr
	ct = aJ + 2
	goto am
fi:
	jS = -1
	goto fk
a1:
	bo = 1
	goto z
aT:
	qO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ke = j8 - eS
	eT = int32(uint32(ke) >> 1)
	kf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(qO) < uint32(eT+kf) {
		goto fE
	}
	kg = kf
fF:
	kh = ke & -2
	if kh != 0 {
		goto fG
	}
fH:
	qS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = qS + eT
	goto a1
eX:
	bo = 1
	goto z
eZ:
	ka = *(*int32)(unsafe.Add(a, uint32(f)+16))
	qH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ka == qH {
		goto fI
	}
	kb = j9
	kc = ka
fJ:
	qL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(qL+kc))) = uint8(kb)
	qM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = qM + 1
	kd = bn + 2
	if uint32(kd) < uint32(j8) {
		bn = kd
		goto eY
	}
	goto a1
fI:
	m.StepsLeft = b - 1
	qI = Fn1105(m, j6, 1)
	a = m.M
	b = m.StepsLeft
	if qI != 0 {
		qJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
		qK = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
		kb = qK
		kc = qJ
		goto fJ
	}
	bo = 0
	goto z
fE:
	m.StepsLeft = b - 1
	qP = Fn1106(m, j6, eT)
	a = m.M
	b = m.StepsLeft
	if qP != 0 {
		qQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
		kg = qQ
		goto fF
	}
	bo = 0
	goto z
fG:
	qR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, qR+kg<<1, eS, kh)
	goto fH
eJ:
	*(*int32)(unsafe.Add(a, uint32(ki)+4)) = 0
	goto eK
eL:
	m.StepsLeft = b - 1
	Fn1062(m, kj)
	a = m.M
	b = m.StepsLeft
	goto eM
eN:
	m.StepsLeft = b - 1
	kk = Fn1044(m, s)
	a = m.M
	b = m.StepsLeft
	if kk != 0 {
		kB = kk
		goto aO
	}
	H = N + 44
	qT = m.G0
	aY = qT - 16
	m.G0 = aY
	qU = *(*int32)(unsafe.Add(a, uint32(H)))
	kl = qU - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = kl
	if kl != 0 {
		goto ap
	}
	qV = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if qV == 0 {
		goto ap
	}
	km = N + 48
	kn = *(*int32)(unsafe.Add(a, uint32(af+8)))
	ko = kn + 8
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(kn)+16)))
	if 4 <= uint32(kp) {
		goto fK
	}
	qW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = qW
	kq = aY + 8
	qX = *(*int32)(unsafe.Add(a, uint32(H)+8))
	m.StepsLeft = b - 1
	Fn6900(m, ko, kq, qX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	qY = Fn5928(m, kq)
	a = m.M
	b = m.StepsLeft
	qZ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	kr = 1
	if uint32(qZ-kr) <= uint32(kr) {
		goto fL
	}
fM:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 0
ap:
	m.G0 = aY + 16
	eU = 0
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	ku = cw & 128
	q6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	kv = cw & 15
	if kv == eU {
		eW = eU
		eX = eU
		goto aq
	}
	kw = m.G1
	cx = kw + 52
	q7 = *(*int32)(unsafe.Add(a, uint32(cx)+20))
	kx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if q7 != kx&1073741823 {
		e1 = 63
		goto ar
	}
	if cw&3 != 1 {
		goto a2
	}
	ky = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ky == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = ky - 1
	e2 = 0
fN:
	if e2 != 0 {
		kC = e2
		goto aN
	}
	goto eO
fO:
	q1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = q1
	ks = aY + 12
	q2 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	m.StepsLeft = b - 1
	Fn6901(m, ko, ks, q2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	q3 = Fn5928(m, ks)
	a = m.M
	b = m.StepsLeft
	q4 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	kt = 1
	if uint32(q4-kt) <= uint32(kt) {
		goto fP
	}
fQ:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 0
	goto ap
fK:
	switch kp - 4 {
	case 0, 1, 2, 3, 5:
		goto fO
	case 4:
		goto fR
	case 6:
		goto fS
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
fS:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8596313
	base.Wasm_trap_unreachable()
	for {
	}
fR:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8601643
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	m.StepsLeft = b - 1
	q0 = Fn5928(m, km)
	a = m.M
	b = m.StepsLeft
	goto fM
fP:
	m.StepsLeft = b - 1
	q5 = Fn5928(m, km)
	a = m.M
	b = m.StepsLeft
	goto fQ
ar:
	e2 = e1
	goto fN
aq:
	eY = N + 24
fT:
	v++
	if v&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	q8 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(eY))), base.Ui32(eZ), base.Ui32(eW)))
	if eZ != q8 {
		goto fT
	}
	e0 = 0
	if base.B2i32(kv == e0)|base.B2i32(ku == e0) == e0 {
		goto fU
	}
fV:
	cy = 0
	if base.B2i32(q6 == cy)&base.B2i32(cy <= eZ) != 0 {
		e1 = cy
		goto ar
	}
	q9 = base.AtomicNotify(m, eY, int32(0), int32(1))
	e1 = cy
	goto ar
a2:
	if ku != 0 {
		goto fW
	}
fX:
	kz = kx << 1 & (cw << 29) >> 31 & 2147483647
	kA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(kA))) = eV
	if eV == kw+124 {
		eW = kz
		eX = cx
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(eV-4))) = kA
	eW = kz
	eX = cx
	goto aq
fW:
	*(*int32)(unsafe.Add(a, uint32(cx)+80)) = N + 36
	goto fX
fU:
	*(*int32)(unsafe.Add(a, uint32(eX)+80)) = 0
	goto fV
r:
	Y = c + 20
	mh = 8393912
	an = 24
	mi = c + an
	aO = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	uf = *(*int32)(unsafe.Add(a, uint32(Y)+104))
	if uf == 1 {
		goto fY
	}
	ul = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if uint32(ul-aO) < uint32(an) {
		goto fZ
	}
	mk = aO
f0:
	fl = mk + an
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = fl
	if uint32(fl) < uint32(aO) {
		goto f1
	}
	ml = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if ml != 0 {
		goto f2
	}
	mm = 2
f3:
	m.StepsLeft = b - 1
	Fn315(m, mh, an, aO<<1+mm, fl-aO)
	a = m.M
	b = m.StepsLeft
f4:
	fm = 1
a3:
	if fm == 0 {
		C = cz
		r = c
		O = q
		goto b
	}
	goto ai
as:
	g = c + 20
	tB = 32
	lQ = c + 24
	lR = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	tC = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if tC == 1 {
		goto f5
	}
	if cM == lR {
		goto f6
	}
	lT = cM
f7:
	tI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	tJ = 32
	*(*uint16)(unsafe.Add(a, uint32(tI+lT<<1))) = uint16(tJ)
f8:
	tK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	lU = 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = tK + lU
	fg = lU
a4:
	if fg == 0 {
		C = cz
		r = c
		O = q
		goto b
	}
	tL = *(*int32)(unsafe.Add(a, uint32(l1)))
	na = *(*int64)(unsafe.Add(a, uint32(tL+40)))
	au = base.I32_wrap_i64(na)
	al = 0
	if na&-4294967296 != -523986010112 {
		goto f9
	}
	bu = al
ga:
	tM = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if uint32(tM) < 4 {
		av = al
		goto i
	}
	tN = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	lV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if lV&64 != 0 {
		goto gb
	}
	am = tN
gc:
	if lV&1024 != 0 {
		goto gd
	}
	tS = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	lY = tS - 103
	lZ = 0
	if base.B2i32(lY == lZ)|base.B2i32(lY == 12) == lZ {
		av = al
		goto i
	}
	tT = int32(*(*uint16)(unsafe.Add(a, uint32(am)+2)))
	if tT != 101 {
		av = al
		goto i
	}
	tU = int32(*(*uint16)(unsafe.Add(a, uint32(am)+4)))
	if tU != 116 {
		av = al
		goto i
	}
	tV = int32(*(*uint16)(unsafe.Add(a, uint32(am)+6)))
	av = base.B2i32(tV == 32)
i:
	l3 = av
ge:
	if l3 != 0 {
		goto gf
	}
	bv = al
gg:
	tW = *(*int32)(unsafe.Add(a, uint32(au)+4))
	u = tW - bv
	fh = c + 24
	tX = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if tX != 1 {
		goto a5
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if l4&1024 != 0 {
		goto gh
	}
	m.StepsLeft = b - 1
	t4 = Fn5134(m, g)
	a = m.M
	b = m.StepsLeft
	if t4 != 0 {
		goto a5
	}
	aw = 0
j:
	if aw == 0 {
		C = cz
		r = c
		O = q
		goto b
	}
	goto r
gi:
	switch cB - 3 {
	case 0, 3:
		goto as
	default:
		goto r
	}
bz:
	cz = 0
	U = c + 20
	rc = 8471142
	kD = c + 24
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+16))
	rd = *(*int32)(unsafe.Add(a, uint32(U)+104))
	if rd == 1 {
		goto gj
	}
	rj = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if uint32(rj-aZ) <= 7 {
		goto gk
	}
	kF = aZ
gl:
	kG = kF + 8
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = kG
	if uint32(aZ) <= uint32(kG) {
		goto gm
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if cA == 0 {
		C = cz
		r = c
		O = q
		goto b
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	m4 = *(*int64)(unsafe.Add(a, uint32(kJ+16)))
	if m4&6144 != 0 {
		goto r
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(kJ+40)))
	if base.B2i32(m5&-4294967296 == -523986010112)|base.B2i32(m5&4294967295 == 0) != 0 {
		goto r
	}
	kK = base.I32_wrap_i64(m4)
	cB = kK & 7
	if cB == 0 {
		goto as
	}
	if kK&96|base.B2i32(cB == 6) != 0 {
		goto gi
	}
	if 4 <= uint32(cB-3) {
		goto r
	}
	goto as
gj:
	re = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if uint32(re) < uint32(aZ+8) {
		goto gn
	}
	kE = aZ
gp:
	rh = *(*int32)(unsafe.Add(a, uint32(U)+12))
	vt = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(kE+rh))) = vt
	ri = *(*int32)(unsafe.Add(a, uint32(U)+16))
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = ri + 8
	cA = 1
	goto A
gn:
	m.StepsLeft = b - 1
	rf = Fn1105(m, kD, 8)
	a = m.M
	b = m.StepsLeft
	if rf != 0 {
		rg = *(*int32)(unsafe.Add(a, uint32(U)+16))
		kE = rg
		goto gp
	}
	cA = 0
	goto A
gk:
	m.StepsLeft = b - 1
	rk = Fn1106(m, kD, 8)
	a = m.M
	b = m.StepsLeft
	if rk != 0 {
		rl = *(*int32)(unsafe.Add(a, uint32(U)+16))
		kF = rl
		goto gl
	}
	cA = 0
	goto A
gm:
	kH = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if kH != 0 {
		goto gq
	}
	kI = 2
gr:
	ao = aZ<<1 + kI
	rm = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(rm)
	rn = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	*(*uint16)(unsafe.Add(a, uint32(ao)+2)) = uint16(rn)
	ro = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint16)(unsafe.Add(a, uint32(ao)+4)) = uint16(ro)
	rp = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	*(*uint16)(unsafe.Add(a, uint32(ao)+6)) = uint16(rp)
	rq = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	*(*uint16)(unsafe.Add(a, uint32(ao)+8)) = uint16(rq)
	rr = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	*(*uint16)(unsafe.Add(a, uint32(ao)+10)) = uint16(rr)
	rs = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	*(*uint16)(unsafe.Add(a, uint32(ao)+12)) = uint16(rs)
	rt = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	*(*uint16)(unsafe.Add(a, uint32(ao)+14)) = uint16(rt)
	cA = 1
	goto A
gq:
	kI = kH
	goto gr
M:
	if fA&7 == 1 {
		goto at
	}
	kT = 0
	l = c + 20
	rP = 8471142
	kU = c + 24
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	rQ = *(*int32)(unsafe.Add(a, uint32(l)+104))
	if rQ == 1 {
		goto gs
	}
	rW = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(rW-a2) <= 7 {
		goto gt
	}
	kW = a2
gu:
	kX = kW + 8
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = kX
	if uint32(a2) <= uint32(kX) {
		goto gv
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if cC == 0 {
		a4 = c
		a5 = q
		goto m
	}
	rO = *(*int32)(unsafe.Add(a, uint32(l1)))
	vu = *(*int64)(unsafe.Add(a, uint32(rO+16)))
	fA = vu
	goto M
bA:
	ry = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if uint32(ry) < uint32(a0+6) {
		goto gw
	}
	kN = a0
gx:
	rB = *(*int32)(unsafe.Add(a, uint32(V)+12))
	kO = kN + rB
	rC = int32(*(*uint16)(unsafe.Add(a, _consts[41])))
	*(*uint16)(unsafe.Add(a, uint32(kO)+4)) = uint16(rC)
	rD = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(kO))) = rD
	rE = *(*int32)(unsafe.Add(a, uint32(V)+16))
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = rE + 6
	cC = 1
	goto B
gw:
	m.StepsLeft = b - 1
	rz = Fn1105(m, kM, 6)
	a = m.M
	b = m.StepsLeft
	if rz != 0 {
		rA = *(*int32)(unsafe.Add(a, uint32(V)+16))
		kN = rA
		goto gx
	}
	cC = 0
	goto B
bB:
	m.StepsLeft = b - 1
	rG = Fn1106(m, kM, 6)
	a = m.M
	b = m.StepsLeft
	if rG != 0 {
		rH = *(*int32)(unsafe.Add(a, uint32(V)+16))
		kP = rH
		goto bC
	}
	cC = 0
	goto B
bD:
	kR = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if kR != 0 {
		goto gy
	}
	kS = 2
gz:
	a1 = a0<<1 + kS
	rI = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(rI)
	rJ = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	*(*uint16)(unsafe.Add(a, uint32(a1)+2)) = uint16(rJ)
	rK = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	*(*uint16)(unsafe.Add(a, uint32(a1)+4)) = uint16(rK)
	rL = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	*(*uint16)(unsafe.Add(a, uint32(a1)+6)) = uint16(rL)
	rM = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	*(*uint16)(unsafe.Add(a, uint32(a1)+8)) = uint16(rM)
	rN = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	*(*uint16)(unsafe.Add(a, uint32(a1)+10)) = uint16(rN)
	cC = 1
	goto B
gy:
	kS = kR
	goto gz
at:
	so = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 8
	la = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = la
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = so
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	fC = *(*int64)(unsafe.Add(a, uint32(aq+16)))
	if base.B2i32(fC&1024 == 0) == la {
		goto gA
	}
	if fC&6144 != 0 {
		goto au
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(aq+40)))
	if m9&-4294967296 == -523986010112 {
		goto au
	}
	lt = base.I32_wrap_i64(m9)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = lt
	if lt == 0 {
		goto au
	}
gB:
	lu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	sW = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if sW == 1 {
		goto gC
	}
	if cJ == lu {
		goto gD
	}
	lw = cJ
gE:
	s3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	s4 = 32
	*(*uint16)(unsafe.Add(a, uint32(s3+lw<<1))) = uint16(s4)
gF:
	s5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lx = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s5 + lx
	n = c + 20
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fa = c + 24
	s6 = *(*int32)(unsafe.Add(a, uint32(n)+104))
	if s6 != lx {
		goto a6
	}
	ly = *(*int32)(unsafe.Add(a, uint32(as)))
	if ly&1024 != 0 {
		goto gG
	}
	m.StepsLeft = b - 1
	td = Fn5134(m, n)
	a = m.M
	b = m.StepsLeft
	if td != 0 {
		goto a6
	}
	at = 0
k:
	if at == 0 {
		goto C
	}
au:
	X = c + 20
	lK = 8393912
	ak = 24
	lL = c + ak
	aM = *(*int32)(unsafe.Add(a, uint32(X)+16))
	to = *(*int32)(unsafe.Add(a, uint32(X)+104))
	if to == 1 {
		goto gH
	}
	tu = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if uint32(tu-aM) < uint32(ak) {
		goto gI
	}
	lN = aM
gJ:
	fe = lN + ak
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = fe
	if uint32(fe) < uint32(aM) {
		goto gK
	}
	lO = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if lO != 0 {
		goto gL
	}
	lP = 2
gM:
	m.StepsLeft = b - 1
	Fn315(m, lK, ak, aM<<1+lP, fe-aM)
	a = m.M
	b = m.StepsLeft
gN:
	ff = 1
a7:
	tx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ty = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(tx))) = ty
	if ff == 0 {
		a4 = c
		a5 = q
		goto m
	}
	goto ai
D:
	if cD == 0 {
		C = kT
		r = c
		O = q
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	r7 = m.G0
	k0 = 16
	bp = r7 - k0
	m.G0 = bp
	fB = *(*int64)(unsafe.Add(a, uint32(cE+k0)))
	if base.B2i32(fB&32 == 0) == 0 {
		goto gO
	}
	if fB&64 == 0 {
		e3 = 0
		goto a8
	}
	if fB&8 == 0 {
		goto gP
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(cE&-1048576)+4))
	m6 = *(*int64)(unsafe.Add(a, uint32(cE+48)))
	if m6&-4294967296 == -489626271744 {
		goto gQ
	}
	k2 = 0
gR:
	m.StepsLeft = b - 1
	Fn5688(m, bp+4, k1, k2)
	a = m.M
	b = m.StepsLeft
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+12)))
	if sa == 0 {
		goto gS
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(k1)+376))
	sb = *(*int32)(unsafe.Add(a, uint32(k4)+84))
	if uint32(sb) <= uint32(k3) {
		goto gT
	}
	sc = *(*int32)(unsafe.Add(a, uint32(k4)+88))
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(sc+k3*36)+1)))
	e3 = int32(uint32(sd) >> 7)
a8:
	m.G0 = bp + 16
	if e3 == 0 {
		goto at
	}
	se = 42
	k5 = c + 24
	k6 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	sf = *(*int32)(unsafe.Add(a, uint32(l)+104))
	if sf == 1 {
		goto gU
	}
	if cF == k6 {
		goto gV
	}
	k8 = cF
gW:
	sl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	sm = 42
	*(*uint16)(unsafe.Add(a, uint32(sl+k8<<1))) = uint16(sm)
gX:
	sn = *(*int32)(unsafe.Add(a, uint32(l)+16))
	k9 = 1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = sn + k9
	e4 = k9
a9:
	if e4 == 0 {
		C = kT
		r = c
		O = q
		goto b
	}
	goto at
gs:
	rR = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(rR) < uint32(a2+8) {
		goto gY
	}
	kV = a2
gZ:
	rU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	vv = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(kV+rU))) = vv
	rV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = rV + 8
	cD = 1
	goto D
gY:
	m.StepsLeft = b - 1
	rS = Fn1105(m, kU, 8)
	a = m.M
	b = m.StepsLeft
	if rS != 0 {
		rT = *(*int32)(unsafe.Add(a, uint32(l)+16))
		kV = rT
		goto gZ
	}
	cD = 0
	goto D
gt:
	m.StepsLeft = b - 1
	rX = Fn1106(m, kU, 8)
	a = m.M
	b = m.StepsLeft
	if rX != 0 {
		rY = *(*int32)(unsafe.Add(a, uint32(l)+16))
		kW = rY
		goto gu
	}
	cD = 0
	goto D
gv:
	kY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if kY != 0 {
		goto g0
	}
	kZ = 2
g1:
	ap = a2<<1 + kZ
	rZ = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(rZ)
	r0 = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	*(*uint16)(unsafe.Add(a, uint32(ap)+2)) = uint16(r0)
	r1 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint16)(unsafe.Add(a, uint32(ap)+4)) = uint16(r1)
	r2 = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	*(*uint16)(unsafe.Add(a, uint32(ap)+6)) = uint16(r2)
	r3 = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	*(*uint16)(unsafe.Add(a, uint32(ap)+8)) = uint16(r3)
	r4 = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	*(*uint16)(unsafe.Add(a, uint32(ap)+10)) = uint16(r4)
	r5 = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	*(*uint16)(unsafe.Add(a, uint32(ap)+12)) = uint16(r5)
	r6 = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	*(*uint16)(unsafe.Add(a, uint32(ap)+14)) = uint16(r6)
	cD = 1
	goto D
g0:
	kZ = kY
	goto g1
gT:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
gS:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
gP:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8620896
	base.Wasm_trap_unreachable()
	for {
	}
gO:
	r8 = *(*int32)(unsafe.Add(a, uint32(cE+32)))
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(r8)+41)))
	e3 = int32(uint32(r9) >> 7)
	goto a8
gQ:
	k2 = base.I32_wrap_i64(m6)
	goto gR
gU:
	if cF == k6 {
		goto g2
	}
	k7 = cF
g3:
	si = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(k7+si))) = uint8(se)
	goto gX
g2:
	m.StepsLeft = b - 1
	sg = Fn1105(m, k5, 1)
	a = m.M
	b = m.StepsLeft
	if sg != 0 {
		sh = *(*int32)(unsafe.Add(a, uint32(l)+16))
		k7 = sh
		goto g3
	}
	e4 = 0
	goto a9
gV:
	m.StepsLeft = b - 1
	sj = Fn1106(m, k5, 1)
	a = m.M
	b = m.StepsLeft
	if sj != 0 {
		sk = *(*int32)(unsafe.Add(a, uint32(l)+16))
		k8 = sk
		goto gW
	}
	e4 = 0
	goto a9
C:
	tz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	tA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(tz))) = tA
	a4 = c
	a5 = q
	goto m
gA:
	m7 = *(*int64)(unsafe.Add(a, uint32(aq+40)))
	if m7&-4294967296 != -523986010112 {
		goto g4
	}
	cG = 0
g5:
	if fC&7 == 4 {
		goto g6
	}
	lb = 2
g7:
	bq = 0
	sp = m.G0
	i = sp - 128
	m.G0 = i
	*(*uint8)(unsafe.Add(a, uint32(i)+124)) = uint8(bq)
	*(*int64)(unsafe.Add(a, uint32(i)+116)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 25954156
	e5 = i + 36
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = e5
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	lc = 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l0 | lc
	if lb == lc {
		goto g8
	}
	m.StepsLeft = b - 1
	sr = Fn1158(m, i+12, 8628268)
	a = m.M
	b = m.StepsLeft
	if sr == 0 {
		ar = bq
		goto s
	}
g9:
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if ss&16 == 0 {
		goto ha
	}
	le = cG
hb:
	m.StepsLeft = b - 1
	su = Fn1104(m, i+12, le)
	a = m.M
	b = m.StepsLeft
	if su == 0 {
		ar = bq
		goto s
	}
	lf = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+124)))
	if lf == cH {
		goto hc
	}
	lg = lf - cH
	lh = *(*int32)(unsafe.Add(a, uint32(i)+24))
	li = *(*int32)(unsafe.Add(a, uint32(i)+12))
	sz = *(*int32)(unsafe.Add(a, uint32(i)+116))
	if sz == 1 {
		goto hd
	}
	m.StepsLeft = b - 1
	sB = Fn6721(m, li, lh+cH<<1, lg)
	a = m.M
	b = m.StepsLeft
	lj = sB
he:
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+124)))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = sC
	ar = lj
s:
	sD = *(*int32)(unsafe.Add(a, uint32(i)+116))
	switch sD - 1 {
	case 0:
		goto hf
	case 1:
		goto hg
	default:
	}
av:
	m.G0 = i + 128
	if ar == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = base.I64_extend_i32_u(ar) | -489626271744
	br = 3
	ln = aq + 40
	m8 = *(*int64)(unsafe.Add(a, uint32(ln)))
	if uint64(m8) < 18446743571198377984 {
		goto t
	}
	bs = base.I32_wrap_i64(m8)
	cI = bs & -1048576
	sE = *(*int32)(unsafe.Add(a, uint32(cI)))
	if sE != 0 {
		goto t
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(cI)+32))
	sF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e6)+8))))
	if sF == 0 {
		goto t
	}
	sG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cI+int32(uint32(bs)>>6)&16380-192)))))
	if int32(uint32(sG)>>(uint(int32(uint32(bs)>>3))%32))&1 != 0 {
		goto t
	}
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+16)))
	if sH == 1 {
		goto hh
	}
hi:
	sM = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(bs&-4096)+4)))
	sO = *(*int32)(unsafe.Add(a, uint32(sN<<2)+uint32(_consts[22])))
	m.StepsLeft = b - 1
	Fn3508(m, sM, bs, sO)
	a = m.M
	b = m.StepsLeft
t:
	fD = *(*int64)(unsafe.Add(a, uint32(c+152)))
	*(*int64)(unsafe.Add(a, uint32(ln))) = fD
	if uint64(fD) < 18446743571198377984 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(fD)&-1048576)))
	if t == 0 {
		goto n
	}
	lo = *(*int32)(unsafe.Add(a, uint32(t)+188))
	if lo != aq {
		goto aw
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+192))
	if uint32(br) < uint32(a3) {
		goto hj
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(t)+196))
	lq = sQ + a3
	if uint32(lq) < uint32(br) {
		goto aw
	}
	e7 = 4
	e8 = lq
hk:
	if uint32(br) < uint32(a3) {
		goto hl
	}
	e9 = a3
hm:
	*(*int32)(unsafe.Add(a, uint32(t)+192)) = e9
	if uint32(e7) < uint32(e8) {
		goto hn
	}
	lr = e7
ho:
	*(*int32)(unsafe.Add(a, uint32(t)+196)) = lr - e9
hp:
	ls = aq + 16
	vw = *(*int64)(unsafe.Add(a, uint32(ls)))
	*(*int64)(unsafe.Add(a, uint32(ls))) = vw&4294966271 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	goto gB
g4:
	cG = base.I32_wrap_i64(m7)
	goto g5
g6:
	lb = 1
	goto g7
g8:
	m.StepsLeft = b - 1
	sq = Fn1158(m, i+12, 8628273)
	a = m.M
	b = m.StepsLeft
	if sq != 0 {
		goto g9
	}
	ar = bq
	goto s
ha:
	st = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	ld = Fn5955(m, cG, st)
	a = m.M
	b = m.StepsLeft
	if ld == 0 {
		ar = bq
		goto s
	}
	le = ld
	goto hb
hc:
	sv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	sw = *(*int32)(unsafe.Add(a, uint32(sv)+112))
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[21])))
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+448))
	ar = sy
	goto s
hd:
	m.StepsLeft = b - 1
	sA = Fn6720(m, li, cH+lh, lg)
	a = m.M
	b = m.StepsLeft
	lj = sA
	goto he
ba:
	m.StepsLeft = b - 1
	Fn1062(m, lm)
	a = m.M
	b = m.StepsLeft
	goto av
hg:
	ll = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ll == e5 {
		goto av
	}
	lm = ll
	goto ba
hf:
	lk = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if lk != e5 {
		lm = lk
		goto ba
	}
	goto av
hh:
	sI = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+68))
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK+172)))
	if sJ != sL {
		goto t
	}
	goto hi
hq:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	goto hp
aw:
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+273)))
	if sR != 1 {
		goto n
	}
	sS = *(*int32)(unsafe.Add(a, uint32(aq&-1048576)))
	if sS != 0 {
		goto n
	}
	if lo != 0 {
		goto hr
	}
hs:
	*(*int32)(unsafe.Add(a, uint32(t)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(t)+192)) = br
	*(*int32)(unsafe.Add(a, uint32(t)+188)) = aq
	sU = *(*int32)(unsafe.Add(a, uint32(t)+172))
	sV = *(*int32)(unsafe.Add(a, uint32(t)+184))
	if uint32(sU) < uint32(sV) {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3388(m, t, 21)
	a = m.M
	b = m.StepsLeft
	goto n
hj:
	lp = 4
	if uint32(lp) < uint32(a3) {
		goto aw
	}
	sP = *(*int32)(unsafe.Add(a, uint32(t)+196))
	e7 = lp
	e8 = sP + a3
	goto hk
hl:
	e9 = br
	goto hm
hn:
	lr = e8
	goto ho
hr:
	m.StepsLeft = b - 1
	sT = Fn1126(m, t+160, t+188)
	a = m.M
	b = m.StepsLeft
	if sT == 0 {
		goto hq
	}
	goto hs
gC:
	if cJ == lu {
		goto ht
	}
	lv = cJ
hu:
	sZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	s0 = 32
	*(*uint8)(unsafe.Add(a, uint32(lv+sZ))) = uint8(s0)
	goto gF
ht:
	m.StepsLeft = b - 1
	sX = Fn1105(m, cc, 1)
	a = m.M
	b = m.StepsLeft
	if sX == 0 {
		goto C
	}
	sY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lv = sY
	goto hu
gD:
	m.StepsLeft = b - 1
	s1 = Fn1106(m, cc, 1)
	a = m.M
	b = m.StepsLeft
	if s1 == 0 {
		goto C
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lw = s2
	goto gE
a6:
	te = *(*int32)(unsafe.Add(a, uint32(as)+8))
	lC = *(*int32)(unsafe.Add(a, uint32(as)))
	if lC&64 != 0 {
		goto hv
	}
	cK = te
hw:
	aL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	W = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if lC&1024 != 0 {
		goto hx
	}
	tj = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(tj) < uint32(W+aL) {
		goto hy
	}
	lI = aL
hz:
	lJ = W << 1
	if lJ != 0 {
		goto hA
	}
hB:
	tn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = tn + W
hC:
	at = 1
	goto k
gG:
	s7 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	s8 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	lz = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if uint32(s8) < uint32(lz+bt) {
		goto hD
	}
	lA = lz
hE:
	if bt != 0 {
		goto hF
	}
hG:
	tc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = tc + bt
	at = 1
	goto k
hD:
	m.StepsLeft = b - 1
	s9 = Fn1105(m, fa, bt)
	a = m.M
	b = m.StepsLeft
	if s9 != 0 {
		ta = *(*int32)(unsafe.Add(a, uint32(n)+16))
		lA = ta
		goto hE
	}
	at = 0
	goto k
hF:
	tb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ly&64 != 0 {
		goto hH
	}
	lB = s7
hI:
	base.MemoryCopy(m, tb+lA, lB, bt)
	goto hG
hH:
	lB = as + 8
	goto hI
hv:
	cK = as + 8
	goto hw
hJ:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
hx:
	tf = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(tf-aL) < uint32(W) {
		goto hK
	}
	lD = aL
hL:
	fb = lD + W
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = fb
	if uint32(fb) < uint32(aL) {
		goto hJ
	}
	if cK != 0 {
		goto hM
	}
	cL = 1
hN:
	lE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if lE != 0 {
		goto hO
	}
	lF = 2
hP:
	lG = aL<<1 + lF
	if uint32(W) <= 15 {
		goto hQ
	}
	m.StepsLeft = b - 1
	Fn315(m, cL, W, lG, fb-aL)
	a = m.M
	b = m.StepsLeft
	at = 1
	goto k
hK:
	m.StepsLeft = b - 1
	tg = Fn1106(m, fa, W)
	a = m.M
	b = m.StepsLeft
	if tg != 0 {
		th = *(*int32)(unsafe.Add(a, uint32(n)+16))
		lD = th
		goto hL
	}
	at = 0
	goto k
hM:
	cL = cK
	goto hN
hO:
	lF = lE
	goto hP
hQ:
	if W == 0 {
		goto hR
	}
	fc = lG
	fd = cL
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	*(*uint16)(unsafe.Add(a, uint32(fc))) = uint16(ti)
	lH = fd + 1
	if uint32(lH) < uint32(cL+W) {
		fc = fc + 2
		fd = lH
		goto hS
	}
	goto hC
hR:
	at = 1
	goto k
hy:
	m.StepsLeft = b - 1
	tk = Fn1106(m, fa, W)
	a = m.M
	b = m.StepsLeft
	if tk != 0 {
		tl = *(*int32)(unsafe.Add(a, uint32(n)+16))
		lI = tl
		goto hz
	}
	at = 0
	goto k
hA:
	tm = *(*int32)(unsafe.Add(a, uint32(n)+12))
	base.MemoryCopy(m, tm+lI<<1, cK, lJ)
	goto hB
gK:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
gH:
	tp = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if uint32(tp) < uint32(ak+aM) {
		goto hT
	}
	lM = aM
hU:
	ts = *(*int32)(unsafe.Add(a, uint32(X)+12))
	base.MemoryCopy(m, ts+lM, lK, ak)
	tt = *(*int32)(unsafe.Add(a, uint32(X)+16))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = tt + ak
	goto gN
hT:
	m.StepsLeft = b - 1
	tq = Fn1105(m, lL, ak)
	a = m.M
	b = m.StepsLeft
	if tq != 0 {
		tr = *(*int32)(unsafe.Add(a, uint32(X)+16))
		lM = tr
		goto hU
	}
	ff = 0
	goto a7
gI:
	m.StepsLeft = b - 1
	tv = Fn1106(m, lL, ak)
	a = m.M
	b = m.StepsLeft
	if tv != 0 {
		tw = *(*int32)(unsafe.Add(a, uint32(X)+16))
		lN = tw
		goto gJ
	}
	ff = 0
	goto a7
gL:
	lP = lO
	goto gM
f5:
	if cM == lR {
		goto hV
	}
	lS = cM
hW:
	tF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(lS+tF))) = uint8(tB)
	goto f8
hV:
	m.StepsLeft = b - 1
	tD = Fn1105(m, lQ, 1)
	a = m.M
	b = m.StepsLeft
	if tD != 0 {
		tE = *(*int32)(unsafe.Add(a, uint32(g)+16))
		lS = tE
		goto hW
	}
	fg = 0
	goto a4
f6:
	m.StepsLeft = b - 1
	tG = Fn1106(m, lQ, 1)
	a = m.M
	b = m.StepsLeft
	if tG != 0 {
		tH = *(*int32)(unsafe.Add(a, uint32(g)+16))
		lT = tH
		goto f7
	}
	fg = 0
	goto a4
f9:
	bu = au
	goto ga
gb:
	am = bu + 8
	goto gc
gd:
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	lW = tO - 103
	lX = 0
	if base.B2i32(lW == lX)|base.B2i32(lW == 12) == lX {
		av = al
		goto i
	}
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if tP != 101 {
		av = al
		goto i
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	if tQ != 116 {
		av = al
		goto i
	}
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(am)+3)))
	l3 = base.B2i32(tR == 32)
	goto ge
gf:
	bv = 4
	goto gg
a5:
	t5 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	l8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if l8&64 != 0 {
		goto hX
	}
	cN = t5
hY:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if l8&1024 != 0 {
		goto hZ
	}
	ua = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(ua) < uint32(u+aN) {
		goto h0
	}
	me = aN
h1:
	mf = u << 1
	if mf != 0 {
		goto h2
	}
h3:
	ue = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ue + u
h4:
	aw = 1
	goto j
gh:
	tY = *(*int32)(unsafe.Add(a, uint32(au)+8))
	tZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	l5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(tZ) < uint32(l5+u) {
		goto h5
	}
	l6 = l5
h6:
	if u != 0 {
		goto h7
	}
h8:
	t3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t3 + u
	aw = 1
	goto j
h5:
	m.StepsLeft = b - 1
	t0 = Fn1105(m, fh, u)
	a = m.M
	b = m.StepsLeft
	if t0 != 0 {
		t1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
		l6 = t1
		goto h6
	}
	aw = 0
	goto j
h7:
	t2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if l4&64 != 0 {
		goto h9
	}
	l7 = tY
ia:
	base.MemoryCopy(m, t2+l6, l7+bv, u)
	goto h8
h9:
	l7 = au + 8
	goto ia
hX:
	cN = au + 8
	goto hY
ib:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
hZ:
	t6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(t6-aN) < uint32(u) {
		goto ic
	}
	l9 = aN
id:
	fi = l9 + u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = fi
	if uint32(fi) < uint32(aN) {
		goto ib
	}
	if cN != 0 {
		goto ie
	}
	cO = 1
ig:
	ma = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ma != 0 {
		goto ih
	}
	mb = 2
ii:
	mc = aN<<1 + mb
	if uint32(u) <= 15 {
		goto ij
	}
	m.StepsLeft = b - 1
	Fn315(m, cO, u, mc, fi-aN)
	a = m.M
	b = m.StepsLeft
	aw = 1
	goto j
ic:
	m.StepsLeft = b - 1
	t7 = Fn1106(m, fh, u)
	a = m.M
	b = m.StepsLeft
	if t7 != 0 {
		t8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
		l9 = t8
		goto id
	}
	aw = 0
	goto j
ie:
	cO = cN + bv
	goto ig
ih:
	mb = ma
	goto ii
ij:
	if u == 0 {
		goto ik
	}
	fj = mc
	fk = cO
il:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	*(*uint16)(unsafe.Add(a, uint32(fj))) = uint16(t9)
	md = fk + 1
	if uint32(md) < uint32(cO+u) {
		fj = fj + 2
		fk = md
		goto il
	}
	goto h4
ik:
	aw = 1
	goto j
h0:
	m.StepsLeft = b - 1
	ub = Fn1106(m, fh, u)
	a = m.M
	b = m.StepsLeft
	if ub != 0 {
		uc = *(*int32)(unsafe.Add(a, uint32(g)+16))
		me = uc
		goto h1
	}
	aw = 0
	goto j
h2:
	ud = *(*int32)(unsafe.Add(a, uint32(g)+12))
	mg = 1
	base.MemoryCopy(m, ud+me<<(uint(mg)%32), cN+bv<<(uint(mg)%32), mf)
	goto h3
f1:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
fY:
	ug = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if uint32(ug) < uint32(an+aO) {
		goto im
	}
	mj = aO
in:
	uj = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	base.MemoryCopy(m, uj+mj, mh, an)
	uk = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = uk + an
	goto f4
im:
	m.StepsLeft = b - 1
	uh = Fn1105(m, mi, an)
	a = m.M
	b = m.StepsLeft
	if uh != 0 {
		ui = *(*int32)(unsafe.Add(a, uint32(Y)+16))
		mj = ui
		goto in
	}
	fm = 0
	goto a3
fZ:
	m.StepsLeft = b - 1
	um = Fn1106(m, mi, an)
	a = m.M
	b = m.StepsLeft
	if um != 0 {
		un = *(*int32)(unsafe.Add(a, uint32(Y)+16))
		mk = un
		goto f0
	}
	fm = 0
	goto a3
f2:
	mm = ml
	goto f3
eo:
	mn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	uo = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if uo == 1 {
		goto io
	}
	if bw == mn {
		goto ip
	}
	mp = bw
iq:
	uv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	uw = 41
	*(*uint16)(unsafe.Add(a, uint32(uv+mp<<1))) = uint16(uw)
ir:
	ux = *(*int32)(unsafe.Add(a, uint32(c)+36))
	mq = ux + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = mq
	fn = mq
	goto ep
io:
	if bw == mn {
		goto is
	}
	mo = bw
it:
	ur = *(*int32)(unsafe.Add(a, uint32(c)+32))
	us = 41
	*(*uint8)(unsafe.Add(a, uint32(mo+ur))) = uint8(us)
	goto ir
is:
	m.StepsLeft = b - 1
	up = Fn1105(m, cc, 1)
	a = m.M
	b = m.StepsLeft
	if up == 0 {
		a4 = c
		a5 = q
		goto m
	}
	uq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	mo = uq
	goto it
ip:
	m.StepsLeft = b - 1
	ut = Fn1106(m, cc, 1)
	a = m.M
	b = m.StepsLeft
	if ut == 0 {
		a4 = c
		a5 = q
		goto m
	}
	uu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	mp = uu
	goto iq
eq:
	uy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+112))
	uA = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[21])))
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+448))
	C = uB
	r = c
	O = q
	goto b
er:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	uC = *(*int32)(unsafe.Add(a, uint32(bx)+160))
	ms = 1
	*(*int32)(unsafe.Add(a, uint32(bx)+160)) = uC + ms
	mt = 0
	m.StepsLeft = b - 1
	Fn11038(m, bx, 129, mt, ms)
	a = m.M
	b = m.StepsLeft
	uD = *(*int32)(unsafe.Add(a, uint32(bx)+160))
	*(*int32)(unsafe.Add(a, uint32(bx)+160)) = uD - 1
	C = mt
	r = c
	O = q
	goto b
es:
	m.StepsLeft = b - 1
	uF = Fn5137(m, c+20, mu, 0)
	a = m.M
	b = m.StepsLeft
	C = uF
	r = c
	O = q
	goto b
bb:
	m.StepsLeft = b - 1
	Fn1062(m, mx)
	a = m.M
	b = m.StepsLeft
	ax = C
	P = r
	goto e
en:
	mw = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if mw == O {
		ax = C
		P = r
		goto e
	}
	mx = mw
	goto bb
em:
	mv = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if mv != O {
		mx = mv
		goto bb
	}
	ax = C
	P = r
	goto e
bv:
	u2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(u2+40))) = fw
	goto u
bq:
	u1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(u1+40))) = my
	goto v
iu:
	uS = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = uS
	mG = a7 + 12
	uT = *(*int32)(unsafe.Add(a, uint32(I)+8))
	m.StepsLeft = b - 1
	Fn6901(m, mC, mG, uT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	uU = Fn5928(m, mG)
	a = m.M
	b = m.StepsLeft
	uV = *(*int32)(unsafe.Add(a, uint32(I)+12))
	mH = 1
	if uint32(uV-mH) <= uint32(mH) {
		goto iv
	}
iw:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 0
	goto J
br:
	switch mD - 4 {
	case 0, 1, 2, 3, 5:
		goto iu
	case 4:
		goto ix
	case 6:
		goto iy
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
iy:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8596313
	base.Wasm_trap_unreachable()
	for {
	}
ix:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8601643
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	m.StepsLeft = b - 1
	uR = Fn5928(m, mA)
	a = m.M
	b = m.StepsLeft
	goto bt
iv:
	m.StepsLeft = b - 1
	uW = Fn5928(m, mA)
	a = m.M
	b = m.StepsLeft
	goto iw
L:
	fw = fv
	goto bu
K:
	fs = a6 + 24
iz:
	v++
	if v&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	uZ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(fs))), base.Ui32(ft), base.Ui32(fq)))
	if ft != uZ {
		goto iz
	}
	fu = 0
	if base.B2i32(mJ == fu)|base.B2i32(mI == fu) == fu {
		goto iA
	}
iB:
	cR = 0
	if base.B2i32(uX == cR)&base.B2i32(cR <= ft) != 0 {
		fv = cR
		goto L
	}
	u0 = base.AtomicNotify(m, fs, int32(0), int32(1))
	fv = cR
	goto L
az:
	if mI != 0 {
		goto iC
	}
iD:
	mN = mL << 1 & (cP << 29) >> 31 & 2147483647
	mO = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	*(*int32)(unsafe.Add(a, uint32(mO))) = fp
	if fp == mK+124 {
		fq = mN
		fr = cQ
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(fp-4))) = mO
	fq = mN
	fr = cQ
	goto K
iC:
	*(*int32)(unsafe.Add(a, uint32(cQ)+80)) = a6 + 36
	goto iD
iA:
	*(*int32)(unsafe.Add(a, uint32(fr)+80)) = 0
	goto iB
bl:
	mT = 0
	goto bm
bo:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto bp
bg:
	mX = 0
	goto bh
bj:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto bk
}
func Fn8646(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var hH, nf, s, ng, nh, ni, hI, nj, k, nk, A, fs, ft, hJ, fu, fv int32
	var dt, hK, fw, nl, nm, fx, ay, e, hL, nn, az, no, fy, hM, hN, hO int32
	var np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, T, hP, bw, nB int32
	var aA, nC, fz, hQ, hR, hS, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM int32
	var nN, nO, U, nP, aP, hT, t, nQ, aB, nR, fA, hU, hV, hW, nS, nT int32
	var nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, ak, aQ, hX, n4, aC, n5 int32
	var fB, hY, hZ, h0, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh int32
	var al, by, fC, bz, fD, bA, fE, bB, h1, d, h, aR, p, q, u, am int32
	var oi, oj, bC, h2, ok, cx, ol, h3, om, du, fF, h4, fG, h5, on, h6 int32
	var oo, op, oq, or, os, h7, ot, ou, ov, ow, ox, oy, oz, v, oA, oB int32
	var b3, oC, dv, cy, fH, h8, oD, oE, V, b4, h9, fI, oF, ia, oG, oH int32
	var oI, oJ, fJ, oK, ib, ic, id, aD, bx, C, oL, I, dw, dx, oM, ie int32
	var oN, ig, oO, ih, oP, ii, ij, oQ, oR, ik, oS, il, oT, im, oU, oV int32
	var in, oW, io, oX, ip, fK, iq, oY, cz, ir, oZ, o0, is, o1, it, o2 int32
	var iu, o3, o4, o5, an, iv, b5, o6, b6, iw, ix, fL, iy, iz, o7, o8 int32
	var iA, o9, dy, iB, pa, aS, cA, iC, pb, iD, fM, iE, pc, iF, bD, fN int32
	var fO, iG, iH, fP, fQ, pd, fR, dz, iI, iJ, dA, iK, dB, pe, iL, fS int32
	var fT, iM, dC, pf, iN, fU, iO, pg, ph, iP, iQ, b7, fV, iR, fW, fX int32
	var fY, dD, iS, fZ, f0, iT, pi, dE, pj, B, f1, f2, iU, f3, f4, dF int32
	var iV, f5, pk, pl, cB, pm, iW, aT, aU, pn, aE, po, f6, iX, iY, iZ int32
	var pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, bE, i0, pB, i1 int32
	var cC, aV, aW, pC, aF, pD, f7, i2, i3, i4, pE, pF, pG, pH, pI, pJ int32
	var pK, pL, pM, pN, pO, pP, bF, i5, pQ, i6, cD, W, aX, pR, aG, pS int32
	var f8, i7, i8, i9, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4 int32
	var Q, p5, dG, ja, p6, p7, c, f, X, g, ao, Y, Z, aa, ab, ac int32
	var ad, ae, af, D, R, bG, ag, bH, jb, p8, cE, p9, jc, qa, dH, f9 int32
	var jd, ga, je, qb, jf, qc, qd, qe, qf, qg, jg, qh, qi, qj, qk, ql int32
	var qm, qn, l, qo, aH, gb, jh, gc, gd, ge, dI, ji, gf, gg, gh, jj int32
	var gi, gj, gk, dJ, jk, gl, gm, gn, jl, gp, gq, gr, dK, jm, gs, gt int32
	var jn, jo, qp, jp, cF, ap, jq, b8, qq, b9, jr, js, gu, jt, ju, qr int32
	var qs, jv, qt, ca, dL, jw, jx, gv, gw, qu, jy, qv, cG, cH, jz, dM int32
	var jA, qw, qx, jB, jC, jD, jE, bI, qy, qz, jF, qA, qB, jG, qC, qD int32
	var jH, qE, qF, jI, qG, gx, qH, qI, gy, gz, qJ, bJ, dN, cI, gA, jJ int32
	var qK, qL, ah, cb, jK, gB, qM, jL, qN, qO, qP, qQ, gC, qR, jM, aq int32
	var aY, aI, qS, J, dO, dP, qT, jN, qU, jO, qV, jP, qW, jQ, jR, qX int32
	var qY, jS, qZ, jT, q0, jU, q1, q2, jV, q3, jW, q4, jX, gD, jY, q5 int32
	var cJ, jZ, q6, q7, j0, q8, j1, q9, j2, ra, rb, rc, ar, j3, cc, rd int32
	var cd, j4, j5, gE, j6, j7, re, rf, j8, rg, dQ, j9, rh, aZ, cK, ka int32
	var ri, kb, gF, kc, rj, kd, bK, gG, gH, ke, kf, gI, gJ, rk, gK, dR int32
	var kg, kh, dS, ki, dT, rl, kj, gL, gM, kk, dU, rm, kl, gN, km, rn int32
	var ro, kn, ko, dV, K, rp, ce, cf, kp, kq, gO, kr, ks, rq, rr, kt int32
	var rs, i, ku, rt, kv, ru, rv, rw, kw, kx, ky, kz, rx, cL, aJ, bL int32
	var kA, ry, cM, rz, kB, rA, dW, gP, kC, gQ, kD, rB, kE, rC, rD, rE int32
	var rF, rG, kF, rH, rI, rJ, rK, rL, rM, rN, r, rO, dX, cN, gR, kG int32
	var rP, rQ, ai, cg, kH, gS, rR, kI, rS, rT, gT, rU, rV, rW, bM, bN int32
	var gU, gV, dY, kJ, rX, dZ, gW, kK, rY, d0, gX, gY, gZ, kL, d1, rZ int32
	var kM, d2, r0, kN, kO, kP, kQ, kR, g0, cO, r1, as, r2, ch, kS, ci int32
	var kT, kU, g1, kV, kW, r3, r4, kX, r5, cP, kY, r6, cj, kZ, k0, r7 int32
	var k1, ck, at, k2, cl, r8, cm, k3, k4, g2, k5, k6, r9, sa, k7, sb int32
	var cn, d3, k8, k9, g3, g4, sc, la, sd, cQ, cR, lb, d4, lc, se, sf int32
	var ld, le, lf, lg, bO, sg, sh, lh, si, sj, li, sk, sl, lj, sm, sn int32
	var lk, so, g5, ll, g6, sp, sq, g7, g8, cS, cT, d5, au, d6, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, lm int32
	var eo, sr, ln, g9, lo, ep, lp, lq, ss, st, cU, eq, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, er, c8, es, c9, o, da, et int32
	var n, co, eu, ev, ew, ex, ey, ez, eA, eB, eC, db, eD, lr, eE, eF int32
	var su, ls, ha, aK, bP, lt, sv, dc, sw, lu, sx, eG, hb, lv, hc, lw int32
	var sy, lx, sz, sA, sB, sC, sD, ly, sE, sF, sG, sH, sI, sJ, sK, w int32
	var sL, eH, dd, hd, lz, sM, sN, aj, cp, lA, he, sO, lB, sP, sQ, hf int32
	var sR, sS, sT, bQ, bR, hg, hh, eI, lC, sU, eJ, hi, lD, sV, eK, hj int32
	var hk, hl, lE, eL, sW, lF, eM, sX, lG, lH, lI, lJ, lK, hm, lL, sY int32
	var av, sZ, cq, lM, cr, lN, lO, hn, lP, lQ, s0, s1, lR, s2, de, lS int32
	var s3, eN, ho, s4, s5, hp, hq, L, eO, lT, eP, s6, lU, hr, lV, eQ int32
	var lW, lX, s7, s8, S, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, s9, ta, lY, tb, lZ, tc, l0, td, te, l1, tf, l2 int32
	var tg, l3, th, ti, hs, l4, tj, tk, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, eR, eS, eT, eU, aw, eV, eW, eX int32
	var eY, eZ, e0, e1, e2, e3, e4, e5, l5, e6, tl, l6, ht, l7, e7, l8 int32
	var l9, tm, tn, j, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, df int32
	var dg, cs, to, ma, ax, ct, tp, cu, mb, mc, hu, md, me, tq, tr, mf int32
	var ts, cv, mg, tt, x, tu, tv, mh, tw, mi, mj, mk, ml, tx, ty, bv int32
	var N, O, P, dh, di, dj, dk, dl, dm, e8, mm, e9, tz, mn, hv, mo int32
	var fa, mp, mq, tA, tB, mr, fb, tC, ms, hw, mt, fc, mu, mv, tD, tE int32
	var mw, fd, tF, mx, hx, my, fe, mz, mA, tG, tH, tI, tJ, mB, tK, mC int32
	var tL, mD, ff, tM, tN, mE, tO, mF, tP, mG, dn, do, dp, dq, dr, ds int32
	var E, mH, fg, tQ, mI, hy, mJ, fh, mK, mL, tR, tS, aL, aM, aN, y int32
	var z, aO, mM, fi, tT, mN, hz, mO, fj, mP, mQ, tU, tV, mR, fk, tW int32
	var mS, hA, mT, fl, mU, mV, tX, tY, cw, F, G, H, mW, fm, tZ, mX int32
	var hB, mY, fn, mZ, m0, t0, t1, m1, fo, t2, m2, hC, m3, fp, m4, m5 int32
	var t3, t4, m6, fq, t5, m7, hD, m8, fr, m9, na, t6, t7, nb, nc, nd int32
	var hE, ne, hF, hG int64
	hH = 0
	nf = m.G0
	s = nf - 224
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = hH
	ng = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if ng != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = 4799
	ni = 1
	*(*uint8)(unsafe.Add(a, _consts[47])) = uint8(ni)
	hI = 0
	nj = 4
	k = s + 72
	nk = *(*int32)(unsafe.Add(a, uint32(k)))
	if nk <= hI {
		goto a3
	}
a4:
	fx = 0
ac:
	*(*int32)(unsafe.Add(a, _consts[49])) = fx
	ay = 0
	m.StepsLeft = b - 1
	e = Fn8848(m, ay, ay, 8536798, 2, k)
	a = m.M
	b = m.StepsLeft
	hL = 8467291
	nn = m.G0
	az = nn - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = hL
	if k == ay {
		T = ay
		goto f
	}
	no = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < no {
		T = ay
		goto f
	}
	if e == 0 {
		goto a5
	}
	fy = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(fy&-268435456 != 536870912)&base.B2i32(fy&-536870912 != 1073741824) == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 17
	T = ay
f:
	m.G0 = az + 16
	hP = 8467423
	bw = 0
	nB = m.G0
	aA = nB - 16
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = hP
	if k == bw {
		U = bw
		goto g
	}
	nC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < nC {
		U = bw
		goto g
	}
	if e == 0 {
		goto a7
	}
	fz = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(fz&-268435456 != 536870912)&base.B2i32(fz&-536870912 != 1073741824) == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 17
	U = bw
g:
	m.G0 = aA + 16
	nP = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if 0 < nP {
		cw = s
		F = T
		G = e
		H = U
		goto s
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(s)+212)) = aP
	hT = 8449560
	t = s + 212
	nQ = m.G0
	aB = nQ - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = hT
	if t == aP {
		ak = aP
		goto h
	}
	nR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 < nR {
		ak = aP
		goto h
	}
	if e == 0 {
		goto a9
	}
	fA = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(fA&-268435456 != 536870912)&base.B2i32(fA&-536870912 != 1073741824) == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 17
	ak = aP
h:
	m.G0 = aB + 16
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(s)+212)) = aQ
	hX = 8449570
	n4 = m.G0
	aC = n4 - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = hX
	if t == aQ {
		al = aQ
		goto i
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 < n5 {
		al = aQ
		goto i
	}
	if e == 0 {
		goto bb
	}
	fB = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(fB&-268435456 != 536870912)&base.B2i32(fB&-536870912 != 1073741824) == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 17
	al = aQ
i:
	m.G0 = aC + 16
	m.StepsLeft = b - 1
	by = Fn1061(m, 48)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		goto bd
	}
	fC = 0
	*(*uint8)(unsafe.Add(a, uint32(by)+12)) = uint8(fC)
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(by))) = fC
	*(*int32)(unsafe.Add(a, _consts[50])) = by
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = by + 16
	m.StepsLeft = b - 1
	bz = Fn1061(m, 48)
	a = m.M
	b = m.StepsLeft
	if bz == fC {
		goto be
	}
	fD = 0
	*(*uint8)(unsafe.Add(a, uint32(bz)+12)) = uint8(fD)
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(bz))) = fD
	*(*int32)(unsafe.Add(a, _consts[51])) = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = bz + 16
	m.StepsLeft = b - 1
	bA = Fn1061(m, 48)
	a = m.M
	b = m.StepsLeft
	if bA == fD {
		goto bf
	}
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(bA)+12)) = uint8(fE)
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(bA))) = fE
	*(*int32)(unsafe.Add(a, _consts[52])) = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = bA + 16
	m.StepsLeft = b - 1
	bB = Fn1061(m, 48)
	a = m.M
	b = m.StepsLeft
	if bB == fE {
		goto bg
	}
	h1 = 0
	*(*uint8)(unsafe.Add(a, uint32(bB)+12)) = uint8(h1)
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(bB))) = h1
	*(*int32)(unsafe.Add(a, _consts[53])) = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = bB + 16
	d = s
	h = T
	aR = e
	p = ak
	q = al
	u = U
	am = hH
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		aL = d
		aM = h
		aN = aR
		y = p
		z = q
		aO = u
		goto j
	}
	oi = *(*int32)(unsafe.Add(a, uint32(h)+104))
	oj = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if oj-1 <= oi {
		dn = d
		do = h
		dp = aR
		dq = p
		dr = q
		ds = u
		E = am
		goto x
	}
	bC = d + 72
	h2 = 0
	ok = m.G0
	cx = ok - 16
	m.G0 = cx
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = h2
	if bC == h2 {
		v = am
		goto a
	}
	ol = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 0 < ol {
		v = am
		goto a
	}
	if h == 0 {
		goto bi
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(h)+104))
	om = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if h3 == om-1 {
		goto bj
	}
	du = h3 + 1
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = du
	fF = *(*int32)(unsafe.Add(a, uint32(h)+88))
	h4 = int32(uint32(fF) >> 28)
	if 14 < uint32(h4) {
		v = am
		goto a
	}
	fG = int32(1) << (uint(h4) % 32)
	if fG&16579 == 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	or = Fn8839(m, am, h, bC)
	a = m.M
	b = m.StepsLeft
	v = or
a:
	m.G0 = cx + 16
	oA = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if 0 < oA {
		dn = d
		do = h
		dp = aR
		dq = p
		dr = q
		ds = u
		E = v
		goto x
	}
	if v == 0 {
		goto bl
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	oC = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+152)) = uint16(oC)
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = 25837860
	dv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if cy&-268435456 == 1610612736 {
		goto bm
	}
	if 268435455 < uint32(cy) {
		ib = 17
		ic = b3
		goto ad
	}
	if cy != 0 {
		goto bn
	}
	fJ = 25856192
bo:
	oK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	aD = oK
	bx = fJ + 4
	C = b3
q:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bx
	oL = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if oL <= 0 {
		goto bp
	}
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+152)))
	if oZ&4 == 0 {
		goto y
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(d)+164))
	is = o0 - 4
	o1 = *(*int32)(unsafe.Add(a, uint32(is)))
	it = o1 - 1
	*(*int32)(unsafe.Add(a, uint32(is))) = it
	if it != 0 {
		goto y
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(d)+164))
	iu = o2 - 4
	if iu == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, iu)
	a = m.M
	b = m.StepsLeft
y:
	o3 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+152)) = uint16(o3)
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = 0
bq:
	o4 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if 0 < o4 {
		goto t
	}
	o5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+152)))
	if 32 <= uint32(o5) {
		goto br
	}
	b7 = C
bs:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	iR = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if base.B2i32(fV == 0)|base.B2i32(fV != iR) != 0 {
		fZ = fV
		f0 = iR
		goto ae
	}
	fW = C + 1
	fX = 8509182
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	if dD == 0 {
		fZ = dD
		f0 = fY
		goto ae
	}
	iS = 1
	if dD == fY {
		fW = fW + iS
		fX = fX + iS
		goto bt
	}
	fZ = dD
	f0 = fY
ae:
	iT = 0
	pi = 4
	dE = d + 72
	pj = *(*int32)(unsafe.Add(a, uint32(dE)))
	if pj <= iT {
		goto bu
	}
bv:
	cB = 0
af:
	pm = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if 0 < pm {
		goto t
	}
	iW = 0
	if p != 0 {
		goto bw
	}
	cC = iW
bx:
	if q != 0 {
		goto by
	}
	cD = iW
bz:
	W = 0
	aX = d + 72
	pR = m.G0
	aG = pR - 16
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = C
	if aX == W {
		Q = W
		goto k
	}
	pS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 0 < pS {
		Q = W
		goto k
	}
	if u == 0 {
		goto bA
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(u)+88))
	if base.B2i32(f8&-268435456 != 536870912)&base.B2i32(f8&-536870912 != 1073741824) == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = 17
	Q = W
k:
	m.G0 = aG + 16
	p5 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if 0 < p5 {
		bv = d
		N = cC
		O = cD
		P = Q
		dh = h
		di = aR
		dj = p
		dk = q
		dl = u
		dm = v
		e8 = W
		goto z
	}
	dG = 0
	if Q == dG {
		j = d
		bS = cC
		bT = cD
		bU = Q
		bV = h
		bW = aR
		bX = p
		bY = q
		bZ = u
		b0 = C
		b1 = v
		b2 = b7
		df = cB
		dg = dG
		cs = W
		goto u
	}
	ja = 0
	p6 = *(*int32)(unsafe.Add(a, uint32(Q)+104))
	p7 = *(*int32)(unsafe.Add(a, uint32(Q)+108))
	if p7-1 <= p6 {
		bf = d
		bg = cC
		bh = cD
		bi = Q
		bj = ja
		bk = h
		bl = aR
		bm = p
		bn = q
		bo = u
		bp = C
		bq = v
		br = b7
		bs = cB
		bt = dG
		bu = W
		goto e
	}
	c = d
	f = cC
	X = cD
	g = Q
	ao = ja
	Y = h
	Z = aR
	aa = p
	ab = q
	ac = u
	ad = C
	ae = v
	af = b7
	D = cB
	R = dG
	bG = fZ - f0
	ag = W
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = c + 72
	jb = 0
	p8 = m.G0
	cE = p8 - 16
	m.G0 = cE
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = jb
	if bH == jb {
		l = ao
		goto b
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 0 < p9 {
		l = ao
		goto b
	}
	if g == 0 {
		goto bC
	}
	jc = *(*int32)(unsafe.Add(a, uint32(g)+104))
	qa = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if jc == qa-1 {
		goto bD
	}
	dH = jc + 1
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = dH
	f9 = *(*int32)(unsafe.Add(a, uint32(g)+88))
	jd = int32(uint32(f9) >> 28)
	if 14 < uint32(jd) {
		l = ao
		goto b
	}
	ga = int32(1) << (uint(jd) % 32)
	if ga&16579 == 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	qf = Fn8839(m, ao, g, bH)
	a = m.M
	b = m.StepsLeft
	l = qf
b:
	m.G0 = cE + 16
	qo = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if 0 < qo {
		bf = c
		bg = f
		bh = X
		bi = g
		bj = l
		bk = Y
		bl = Z
		bm = aa
		bn = ab
		bo = ac
		bp = ad
		bq = ae
		br = af
		bs = D
		bt = R
		bu = ag
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	jh = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if base.B2i32(gb == 0)|base.B2i32(gb != jh) != 0 {
		gf = gb
		gg = jh
		goto ah
	}
	gc = aH + 1
	gd = 8546268
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	if dI == 0 {
		gf = dI
		gg = ge
		goto ah
	}
	ji = 1
	if dI == ge {
		gc = gc + ji
		gd = gd + ji
		goto bF
	}
	gf = dI
	gg = ge
ah:
	if gf-gg == 0 {
		goto bG
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	jj = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if base.B2i32(gh == 0)|base.B2i32(gh != jj) != 0 {
		gl = gh
		gm = jj
		goto ai
	}
	gi = aH + 1
	gj = 8567171
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if dJ == 0 {
		gl = dJ
		gm = gk
		goto ai
	}
	jk = 1
	if dJ == gk {
		gi = gi + jk
		gj = gj + jk
		goto bH
	}
	gl = dJ
	gm = gk
ai:
	if gl-gm == 0 {
		goto bI
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	jl = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if base.B2i32(gn == 0)|base.B2i32(gn != jl) != 0 {
		gs = gn
		gt = jl
		goto aj
	}
	gp = aH + 1
	gq = 8561858
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	if dK == 0 {
		gs = dK
		gt = gr
		goto aj
	}
	jm = 1
	if dK == gr {
		gp = gp + jm
		gq = gq + jm
		goto bJ
	}
	gs = dK
	gt = gr
aj:
	if gs-gt == 0 {
		goto bK
	}
	if bG != 0 {
		goto ak
	}
	jn = 58
	m.StepsLeft = b - 1
	jo = Fn1014(m, aH, jn)
	a = m.M
	b = m.StepsLeft
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(jo))))
	if qp == jn {
		goto bL
	}
	jp = 0
bM:
	if jp == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aH
	m.StepsLeft = b - 1
	cF = Fn1018(m, aH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cF
	ap = *(*int32)(unsafe.Add(a, _consts[50]))
	jq = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	qq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b8 == qq {
		goto bN
	}
bO:
	m.StepsLeft = b - 1
	ca = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if ca == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	hE = *(*int64)(unsafe.Add(a, uint32(c+84)))
	if uint64(hE) < 4294967296 {
		goto A
	}
	dL = base.I32_wrap_i64(int64(uint64(hE) >> 32))
	jw = dL + 1
	if jw == 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	gv = Fn1061(m, jw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ca))) = gv
	if gv == 0 {
		goto A
	}
	gw = gv
bQ:
	if dL != 0 {
		goto bR
	}
bS:
	qu = 0
	*(*uint8)(unsafe.Add(a, uint32(gw+dL))) = uint8(qu)
A:
	jy = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = jy + 1
	qv = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, uint32(qv+jy<<2))) = ca
	cG = ca
al:
	if cG == 0 {
		goto am
	}
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if cH == 0 {
		goto am
	}
	if cF != 0 {
		goto bT
	}
	gx = cH
bU:
	qH = *(*int32)(unsafe.Add(a, uint32(c)+72))
	qI = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(qI)
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 25837860
	if gx != 0 {
		goto bV
	}
	gy = 8637602
bW:
	gz = 0
	if qH <= gz {
		bJ = gy
		goto an
	}
	aq = gz
	aY = gz
	aI = gy
l:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aY
	qS = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if qS <= 0 {
		goto bX
	}
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if q6&4 == 0 {
		goto B
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	j0 = q7 - 4
	q8 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j1 = q8 - 1
	*(*int32)(unsafe.Add(a, uint32(j0))) = j1
	if j1 != 0 {
		goto B
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	j2 = q9 - 4
	if j2 == 25542640 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, j2)
	a = m.M
	b = m.StepsLeft
B:
	ra = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(ra)
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 0
bY:
	rb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if 0 < rb {
		S = c
		a0 = f
		a1 = X
		a2 = g
		a3 = l
		a4 = Y
		a5 = Z
		a6 = aa
		a7 = ab
		a8 = ac
		a9 = ad
		ba = ae
		bb = af
		bc = D
		bd = R
		be = ag
		goto r
	}
	rc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	if 32 <= uint32(rc) {
		goto bZ
	}
	dV = aI
b0:
	K = *(*int32)(unsafe.Add(a, _consts[52]))
	rp = *(*int32)(unsafe.Add(a, uint32(K)))
	ce = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if rp == ce {
		goto b1
	}
b2:
	m.StepsLeft = b - 1
	i = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto b3
	}
	ku = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ku + 1
	rt = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(rt+ku<<2))) = i
C:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 7
	S = c
	a0 = f
	a1 = X
	a2 = g
	a3 = l
	a4 = Y
	a5 = Z
	a6 = aa
	a7 = ab
	a8 = ac
	a9 = ad
	ba = ae
	bb = af
	bc = D
	bd = R
	be = ag
r:
	*(*int32)(unsafe.Add(a, uint32(S)+84)) = 25837860
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+88)))
	if s9&4 == 0 {
		bf = S
		bg = a0
		bh = a1
		bi = a2
		bj = a3
		bk = a4
		bl = a5
		bm = a6
		bn = a7
		bo = a8
		bp = a9
		bq = ba
		br = bb
		bs = bc
		bt = bd
		bu = be
		goto e
	}
	ta = *(*int32)(unsafe.Add(a, uint32(S)+100))
	lY = ta - 4
	tb = *(*int32)(unsafe.Add(a, uint32(lY)))
	lZ = tb - 1
	*(*int32)(unsafe.Add(a, uint32(lY))) = lZ
	if lZ != 0 {
		bf = S
		bg = a0
		bh = a1
		bi = a2
		bj = a3
		bk = a4
		bl = a5
		bm = a6
		bn = a7
		bo = a8
		bp = a9
		bq = ba
		br = bb
		bs = bc
		bt = bd
		bu = be
		goto e
	}
	tc = *(*int32)(unsafe.Add(a, uint32(S)+100))
	l0 = tc - 4
	if l0 == 25542640 {
		bf = S
		bg = a0
		bh = a1
		bi = a2
		bj = a3
		bk = a4
		bl = a5
		bm = a6
		bn = a7
		bo = a8
		bp = a9
		bq = ba
		br = bb
		bs = bc
		bt = bd
		bu = be
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	bf = S
	bg = a0
	bh = a1
	bi = a2
	bj = a3
	bk = a4
	bl = a5
	bm = a6
	bn = a7
	bo = a8
	bp = a9
	bq = ba
	br = bb
	bs = bc
	bt = bd
	bu = be
e:
	if bj == 0 {
		j = bf
		bS = bg
		bT = bh
		bU = bi
		bV = bk
		bW = bl
		bX = bm
		bY = bn
		bZ = bo
		b0 = bp
		b1 = bq
		b2 = br
		df = bs
		dg = bt
		cs = bu
		goto u
	}
	eR = bf
	eS = bg
	eT = bh
	eU = bi
	aw = bj
	eV = bk
	eW = bl
	eX = bm
	eY = bn
	eZ = bo
	e0 = bp
	e1 = bq
	e2 = br
	e3 = bs
	e4 = bt
	e5 = bu
b4:
	l5 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if l5 != 0 {
		goto b5
	}
b6:
	ht = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	l7 = 0
	if base.B2i32(ht == l7)|base.B2i32(ht == 25542640) == l7 {
		goto b7
	}
b8:
	e7 = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	l8 = 0
	if base.B2i32(e7 == 25542640)|base.B2i32(e7 == l8)|base.B2i32(e7 == aw+20) == l8 {
		goto b9
	}
ca:
	l9 = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+84)) = l9
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = l9
	tm = *(*int32)(unsafe.Add(a, uint32(aw)+96))
	if base.B2i32(aw == 25542640)|base.B2i32(tm != 19700503) != 0 {
		j = eR
		bS = eS
		bT = eT
		bU = eU
		bV = eV
		bW = eW
		bX = eX
		bY = eY
		bZ = eZ
		b0 = e0
		b1 = e1
		b2 = e2
		df = e3
		dg = e4
		cs = e5
		goto u
	}
	tn = *(*int32)(unsafe.Add(a, uint32(aw)+100))
	if tn != 19641227 {
		j = eR
		bS = eS
		bT = eT
		bU = eU
		bV = eV
		bW = eW
		bX = eX
		bY = eY
		bZ = eZ
		b0 = e0
		b1 = e1
		b2 = e2
		df = e3
		dg = e4
		cs = e5
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	j = eR
	bS = eS
	bT = eT
	bU = eU
	bV = eV
	bW = eW
	bX = eX
	bY = eY
	bZ = eZ
	b0 = e0
	b1 = e1
	b2 = e2
	df = e3
	dg = e4
	cs = e5
u:
	to = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if 0 < to {
		bv = j
		N = bS
		O = bT
		P = bU
		dh = bV
		di = bW
		dj = bX
		dk = bY
		dl = bZ
		dm = b1
		e8 = cs
		goto z
	}
	ma = 0
	ax = *(*int32)(unsafe.Add(a, _consts[51]))
	ct = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	tp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ct == tp {
		goto cb
	}
cc:
	m.StepsLeft = b - 1
	cv = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if cv != 0 {
		goto cd
	}
ce:
	mg = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = mg + 1
	tt = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	*(*int32)(unsafe.Add(a, uint32(tt+mg<<2))) = cv
	x = cv
ao:
	if x == 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	tu = Fn1018(m, b2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = tu
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b2
	m.StepsLeft = b - 1
	tv = Fn1018(m, b0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = dg
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = tv
	*(*int32)(unsafe.Add(a, uint32(x))) = b0
	mh = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if mh != 0 {
		goto cg
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = df
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = x
	tw = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+220)) = x
	mi = j + 84
	mj = j + 72
	m.StepsLeft = b - 1
	Fn8594(m, mi, tw, j+20, j+16, 3, mj)
	a = m.M
	b = m.StepsLeft
	if b0 != b2 {
		goto ci
	}
cj:
	ty = *(*int32)(unsafe.Add(a, uint32(j)+72))
	bv = j
	N = bS
	O = bT
	P = bU
	dh = bV
	di = bW
	dj = bX
	dk = bY
	dl = bZ
	dm = b1
	e8 = base.B2i32(ty <= 0)
z:
	if P == 0 {
		goto D
	}
	mm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if mm != 0 {
		goto ck
	}
cl:
	hv = *(*int32)(unsafe.Add(a, uint32(P)+8))
	mo = 0
	if base.B2i32(hv == mo)|base.B2i32(hv == 25542640) == mo {
		goto cm
	}
cn:
	fa = *(*int32)(unsafe.Add(a, uint32(P)+16))
	mp = 0
	if base.B2i32(fa == 25542640)|base.B2i32(fa == mp)|base.B2i32(fa == P+20) == mp {
		goto co
	}
cp:
	mq = 0
	*(*int32)(unsafe.Add(a, uint32(P)+84)) = mq
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = mq
	tA = *(*int32)(unsafe.Add(a, uint32(P)+96))
	if base.B2i32(P == 25542640)|base.B2i32(tA != 19700503) != 0 {
		goto D
	}
	tB = *(*int32)(unsafe.Add(a, uint32(P)+100))
	if tB != 19641227 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
D:
	if O == 0 {
		goto E
	}
	mr = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if mr != 0 {
		goto cq
	}
cr:
	hw = *(*int32)(unsafe.Add(a, uint32(O)+8))
	mt = 0
	if base.B2i32(hw == mt)|base.B2i32(hw == 25542640) == mt {
		goto cs
	}
ct:
	fc = *(*int32)(unsafe.Add(a, uint32(O)+16))
	mu = 0
	if base.B2i32(fc == 25542640)|base.B2i32(fc == mu)|base.B2i32(fc == O+20) == mu {
		goto cu
	}
cv:
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(O)+84)) = mv
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = mv
	tD = *(*int32)(unsafe.Add(a, uint32(O)+96))
	if base.B2i32(O == 25542640)|base.B2i32(tD != 19700503) != 0 {
		goto E
	}
	tE = *(*int32)(unsafe.Add(a, uint32(O)+100))
	if tE != 19641227 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
E:
	if N == 0 {
		goto F
	}
	mw = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if mw != 0 {
		goto cw
	}
cx:
	hx = *(*int32)(unsafe.Add(a, uint32(N)+8))
	my = 0
	if base.B2i32(hx == my)|base.B2i32(hx == 25542640) == my {
		goto cy
	}
cz:
	fe = *(*int32)(unsafe.Add(a, uint32(N)+16))
	mz = 0
	if base.B2i32(fe == 25542640)|base.B2i32(fe == mz)|base.B2i32(fe == N+20) == mz {
		goto cA
	}
cB:
	mA = 0
	*(*int32)(unsafe.Add(a, uint32(N)+84)) = mA
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = mA
	tG = *(*int32)(unsafe.Add(a, uint32(N)+96))
	if base.B2i32(N == 25542640)|base.B2i32(tG != 19700503) != 0 {
		goto F
	}
	tH = *(*int32)(unsafe.Add(a, uint32(N)+100))
	if tH != 19641227 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
F:
	*(*int32)(unsafe.Add(a, uint32(bv)+148)) = 25837860
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+152)))
	if tI&4 == 0 {
		goto G
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(bv)+164))
	mB = tJ - 4
	tK = *(*int32)(unsafe.Add(a, uint32(mB)))
	mC = tK - 1
	*(*int32)(unsafe.Add(a, uint32(mB))) = mC
	if mC != 0 {
		goto G
	}
	tL = *(*int32)(unsafe.Add(a, uint32(bv)+164))
	mD = tL - 4
	if mD == 25542640 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, mD)
	a = m.M
	b = m.StepsLeft
G:
	if e8 != 0 {
		d = bv
		h = dh
		aR = di
		p = dj
		q = dk
		u = dl
		am = dm
		goto bh
	}
	dn = bv
	do = dh
	dp = di
	dq = dj
	dr = dk
	ds = dl
	E = dm
x:
	if E == 0 {
		aL = dn
		aM = do
		aN = dp
		y = dq
		z = dr
		aO = ds
		goto j
	}
	if E == 0 {
		goto H
	}
	mH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if mH != 0 {
		goto cC
	}
cD:
	hy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	mJ = 0
	if base.B2i32(hy == mJ)|base.B2i32(hy == 25542640) == mJ {
		goto cE
	}
cF:
	fh = *(*int32)(unsafe.Add(a, uint32(E)+16))
	mK = 0
	if base.B2i32(fh == 25542640)|base.B2i32(fh == mK)|base.B2i32(fh == E+20) == mK {
		goto cG
	}
cH:
	mL = 0
	*(*int32)(unsafe.Add(a, uint32(E)+84)) = mL
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = mL
	tR = *(*int32)(unsafe.Add(a, uint32(E)+96))
	if base.B2i32(E == 25542640)|base.B2i32(tR != 19700503) != 0 {
		goto H
	}
	tS = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if tS != 19641227 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
H:
	aL = dn
	aM = do
	aN = dp
	y = dq
	z = dr
	aO = ds
j:
	if z == 0 {
		goto I
	}
	mM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if mM != 0 {
		goto cI
	}
cJ:
	hz = *(*int32)(unsafe.Add(a, uint32(z)+8))
	mO = 0
	if base.B2i32(hz == mO)|base.B2i32(hz == 25542640) == mO {
		goto cK
	}
cL:
	fj = *(*int32)(unsafe.Add(a, uint32(z)+16))
	mP = 0
	if base.B2i32(fj == 25542640)|base.B2i32(fj == mP)|base.B2i32(fj == z+20) == mP {
		goto cM
	}
cN:
	mQ = 0
	*(*int32)(unsafe.Add(a, uint32(z)+84)) = mQ
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = mQ
	tU = *(*int32)(unsafe.Add(a, uint32(z)+96))
	if base.B2i32(z == 25542640)|base.B2i32(tU != 19700503) != 0 {
		goto I
	}
	tV = *(*int32)(unsafe.Add(a, uint32(z)+100))
	if tV != 19641227 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
I:
	if y == 0 {
		cw = aL
		F = aM
		G = aN
		H = aO
		goto s
	}
	mR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if mR != 0 {
		goto cO
	}
cP:
	hA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	mT = 0
	if base.B2i32(hA == mT)|base.B2i32(hA == 25542640) == mT {
		goto cQ
	}
cR:
	fl = *(*int32)(unsafe.Add(a, uint32(y)+16))
	mU = 0
	if base.B2i32(fl == 25542640)|base.B2i32(fl == mU)|base.B2i32(fl == y+20) == mU {
		goto cS
	}
cT:
	mV = 0
	*(*int32)(unsafe.Add(a, uint32(y)+84)) = mV
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = mV
	tX = *(*int32)(unsafe.Add(a, uint32(y)+96))
	if base.B2i32(y == 25542640)|base.B2i32(tX != 19700503) != 0 {
		cw = aL
		F = aM
		G = aN
		H = aO
		goto s
	}
	tY = *(*int32)(unsafe.Add(a, uint32(y)+100))
	if tY != 19641227 {
		cw = aL
		F = aM
		G = aN
		H = aO
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	cw = aL
	F = aM
	G = aN
	H = aO
s:
	if H == 0 {
		goto J
	}
	mW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if mW != 0 {
		goto cU
	}
cV:
	hB = *(*int32)(unsafe.Add(a, uint32(H)+8))
	mY = 0
	if base.B2i32(hB == mY)|base.B2i32(hB == 25542640) == mY {
		goto cW
	}
cX:
	fn = *(*int32)(unsafe.Add(a, uint32(H)+16))
	mZ = 0
	if base.B2i32(fn == 25542640)|base.B2i32(fn == mZ)|base.B2i32(fn == H+20) == mZ {
		goto cY
	}
cZ:
	m0 = 0
	*(*int32)(unsafe.Add(a, uint32(H)+84)) = m0
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = m0
	t0 = *(*int32)(unsafe.Add(a, uint32(H)+96))
	if base.B2i32(H == 25542640)|base.B2i32(t0 != 19700503) != 0 {
		goto J
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(H)+100))
	if t1 != 19641227 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
J:
	if F == 0 {
		goto K
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if m1 != 0 {
		goto c0
	}
c1:
	hC = *(*int32)(unsafe.Add(a, uint32(F)+8))
	m3 = 0
	if base.B2i32(hC == m3)|base.B2i32(hC == 25542640) == m3 {
		goto c2
	}
c3:
	fp = *(*int32)(unsafe.Add(a, uint32(F)+16))
	m4 = 0
	if base.B2i32(fp == 25542640)|base.B2i32(fp == m4)|base.B2i32(fp == F+20) == m4 {
		goto c4
	}
c5:
	m5 = 0
	*(*int32)(unsafe.Add(a, uint32(F)+84)) = m5
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = m5
	t3 = *(*int32)(unsafe.Add(a, uint32(F)+96))
	if base.B2i32(F == 25542640)|base.B2i32(t3 != 19700503) != 0 {
		goto K
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(F)+100))
	if t4 != 19641227 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
K:
	if G == 0 {
		goto L
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if m6 != 0 {
		goto c6
	}
c7:
	hD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	m8 = 0
	if base.B2i32(hD == m8)|base.B2i32(hD == 25542640) == m8 {
		goto c8
	}
c9:
	fr = *(*int32)(unsafe.Add(a, uint32(G)+16))
	m9 = 0
	if base.B2i32(fr == 25542640)|base.B2i32(fr == m9)|base.B2i32(fr == G+20) == m9 {
		goto da
	}
db:
	na = 0
	*(*int32)(unsafe.Add(a, uint32(G)+84)) = na
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = na
	t6 = *(*int32)(unsafe.Add(a, uint32(G)+96))
	if base.B2i32(G == 25542640)|base.B2i32(t6 != 19700503) != 0 {
		goto L
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(G)+100))
	if t7 != 19641227 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
L:
	nb = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	*(*int32)(unsafe.Add(a, _consts[58])) = nb
	nc = nb
	nd = cw
dc:
	m.G0 = nd + 224
	m.StepsLeft = b
	return base.B2i32(nc <= 0)
a2:
	nh = *(*int32)(unsafe.Add(a, _consts[58]))
	nc = nh
	nd = s
	goto dc
a3:
	m.StepsLeft = b - 1
	A = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto dd
	}
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = hI
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 4801
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 4800
	*(*uint8)(unsafe.Add(a, uint32(A)+48)) = uint8(nj)
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = 1056964608
	fs = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = fs
	ft = fs * 12
	if ft == 0 {
		goto de
	}
	m.StepsLeft = b - 1
	fu = Fn1061(m, ft)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A))) = fu
	if fu == 0 {
		goto df
	}
	fv = fu
dg:
	dt = fv
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(dt))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(dt+8))) = 0
	hK = dt + 12
	if uint32(hK) < uint32(ft+fv) {
		dt = hK
		goto dh
	}
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = fw
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = fw
	nl = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+49)) = uint8(nl)
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(fs), float32(0.5)))
	nm = *(*int32)(unsafe.Add(a, uint32(k)))
	if fw < nm {
		goto ap
	}
	fx = A
	goto ac
dd:
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
	fx = 0
	goto ac
ap:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto a4
df:
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
	goto ap
de:
	hJ = 25542640
	*(*int32)(unsafe.Add(a, uint32(A))) = hJ
	fv = hJ
	goto dg
a5:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	T = ay
	goto f
a6:
	hM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hN = az + 8
	m.StepsLeft = b - 1
	hO = Fn8891(m, hM+20, fy, az+4, hN)
	a = m.M
	b = m.StepsLeft
	if hO == -1 {
		goto di
	}
	nx = *(*int32)(unsafe.Add(a, uint32(az)+8))
	ny = *(*int32)(unsafe.Add(a, uint32(e+12)))
	nz = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	nA = Fn8846(m, hM, hO, nx, -1, ny, nz, 0, ay, k)
	a = m.M
	b = m.StepsLeft
	T = nA
	goto f
aq:
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	T = ay
	goto f
di:
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = hL
	np = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if np == 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	nq = Fn8856(m, e, hN, az+12, k)
	a = m.M
	b = m.StepsLeft
	nr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < nr {
		goto aq
	}
	ns = *(*int32)(unsafe.Add(a, uint32(az)+12))
	nt = *(*int32)(unsafe.Add(a, uint32(az)+8))
	nu = *(*int32)(unsafe.Add(a, uint32(e+12)))
	nv = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	nw = Fn8846(m, nq, ns, nt, -1, nu, nv, 0, ay, k)
	a = m.M
	b = m.StepsLeft
	T = nw
	goto f
a7:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	U = bw
	goto g
a8:
	hQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hR = aA + 8
	m.StepsLeft = b - 1
	hS = Fn8891(m, hQ+20, fz, aA+4, hR)
	a = m.M
	b = m.StepsLeft
	if hS == -1 {
		goto dj
	}
	nL = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	nM = *(*int32)(unsafe.Add(a, uint32(e+12)))
	nN = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	nO = Fn8846(m, hQ, hS, nL, -1, nM, nN, 0, bw, k)
	a = m.M
	b = m.StepsLeft
	U = nO
	goto g
ar:
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	U = bw
	goto g
dj:
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = hP
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if nD == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	nE = Fn8856(m, e, hR, aA+12, k)
	a = m.M
	b = m.StepsLeft
	nF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < nF {
		goto ar
	}
	nG = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	nH = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	nI = *(*int32)(unsafe.Add(a, uint32(e+12)))
	nJ = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	nK = Fn8846(m, nE, nG, nH, -1, nI, nJ, 0, bw, k)
	a = m.M
	b = m.StepsLeft
	U = nK
	goto g
a9:
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	ak = aP
	goto h
ba:
	hU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hV = aB + 8
	m.StepsLeft = b - 1
	hW = Fn8891(m, hU+20, fA, aB+4, hV)
	a = m.M
	b = m.StepsLeft
	if hW == -1 {
		goto dk
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	n1 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	n2 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	n3 = Fn8846(m, hU, hW, n0, -1, n1, n2, 0, aP, t)
	a = m.M
	b = m.StepsLeft
	ak = n3
	goto h
as:
	*(*int32)(unsafe.Add(a, uint32(t))) = 2
	ak = aP
	goto h
dk:
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = hT
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if nS == 0 {
		goto as
	}
	m.StepsLeft = b - 1
	nT = Fn8856(m, e, hV, aB+12, t)
	a = m.M
	b = m.StepsLeft
	nU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 < nU {
		goto as
	}
	nV = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	nW = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	nX = *(*int32)(unsafe.Add(a, uint32(e+12)))
	nY = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	nZ = Fn8846(m, nT, nV, nW, -1, nX, nY, 0, aP, t)
	a = m.M
	b = m.StepsLeft
	ak = nZ
	goto h
bb:
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	al = aQ
	goto i
bc:
	hY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hZ = aC + 8
	m.StepsLeft = b - 1
	h0 = Fn8891(m, hY+20, fB, aC+4, hZ)
	a = m.M
	b = m.StepsLeft
	if h0 == -1 {
		goto dl
	}
	oe = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	of = *(*int32)(unsafe.Add(a, uint32(e+12)))
	og = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	oh = Fn8846(m, hY, h0, oe, -1, of, og, 0, aQ, t)
	a = m.M
	b = m.StepsLeft
	al = oh
	goto i
at:
	*(*int32)(unsafe.Add(a, uint32(t))) = 2
	al = aQ
	goto i
dl:
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = hX
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if n6 == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	n7 = Fn8856(m, e, hZ, aC+12, t)
	a = m.M
	b = m.StepsLeft
	n8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 < n8 {
		goto at
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	oa = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	ob = *(*int32)(unsafe.Add(a, uint32(e+12)))
	oc = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	od = Fn8846(m, n7, n9, oa, -1, ob, oc, 0, aQ, t)
	a = m.M
	b = m.StepsLeft
	al = od
	goto i
bd:
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = 7
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
	aL = s
	aM = T
	aN = e
	y = ak
	z = al
	aO = U
	goto j
be:
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = 7
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
	aL = s
	aM = T
	aN = e
	y = ak
	z = al
	aO = U
	goto j
bf:
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = 7
	*(*int32)(unsafe.Add(a, _consts[52])) = 0
	aL = s
	aM = T
	aN = e
	y = ak
	z = al
	aO = U
	goto j
bg:
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = 7
	*(*int32)(unsafe.Add(a, _consts[53])) = 0
	aL = s
	aM = T
	aN = e
	y = ak
	z = al
	aO = U
	goto j
dm:
	ff = d + 148
	*(*int32)(unsafe.Add(a, uint32(ff))) = 25837860
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+4)))
	if tM&4 == 0 {
		goto M
	}
	tN = *(*int32)(unsafe.Add(a, uint32(ff)+16))
	mE = tN - 4
	tO = *(*int32)(unsafe.Add(a, uint32(mE)))
	mF = tO - 1
	*(*int32)(unsafe.Add(a, uint32(mE))) = mF
	if mF != 0 {
		goto M
	}
	tP = *(*int32)(unsafe.Add(a, uint32(ff)+16))
	mG = tP - 4
	if mG == 25542640 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, mG)
	a = m.M
	b = m.StepsLeft
M:
	dn = d
	do = h
	dp = aR
	dq = p
	dr = q
	ds = u
	E = v
	goto x
bi:
	*(*int32)(unsafe.Add(a, uint32(bC))) = 1
	v = am
	goto a
bj:
	*(*int32)(unsafe.Add(a, uint32(bC))) = 8
	v = am
	goto a
dn:
	os = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h7 = 12
	m.StepsLeft = b - 1
	ot = Fn8892(m, os+20, fF, du, cx+h7)
	a = m.M
	b = m.StepsLeft
	ou = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	ow = *(*int32)(unsafe.Add(a, uint32(h)+104))
	ox = *(*int32)(unsafe.Add(a, uint32(h+h7)))
	oy = *(*int32)(unsafe.Add(a, uint32(h+16)))
	m.StepsLeft = b - 1
	oz = Fn8846(m, ou, ot, ov, ow, ox, oy, 0, am, bC)
	a = m.M
	b = m.StepsLeft
	v = oz
	goto a
bk:
	if fG&52 != 0 {
		goto dn
	}
	if fG&768 == 0 {
		v = am
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	on = Fn8894(m, h5+20, fF, du)
	a = m.M
	b = m.StepsLeft
	h6 = 0
	oo = *(*int32)(unsafe.Add(a, uint32(h+12)))
	op = *(*int32)(unsafe.Add(a, uint32(h+16)))
	m.StepsLeft = b - 1
	oq = Fn8846(m, h5, on, h6, du, oo, op, h6, am, bC)
	a = m.M
	b = m.StepsLeft
	v = oq
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ib
	id = 0
	aD = id
	bx = id
	C = ic
	goto q
bl:
	oB = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+152)) = uint16(oB)
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = 25837860
	ib = 1
	ic = 0
	goto ad
bm:
	fH = cy & 268435455
	h8 = *(*int32)(unsafe.Add(a, uint32(dv)+48))
	if fH < h8 {
		goto do
	}
	oE = *(*int32)(unsafe.Add(a, uint32(dv)+28))
	V = oE + (fH-h8)<<1
dp:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if b4&64512 != 56320 {
		goto dq
	}
	if uint32(b4) <= 57326 {
		goto dr
	}
	if uint32(b4) <= 57342 {
		goto ds
	}
	oH = int32(*(*uint16)(unsafe.Add(a, uint32(V)+4)))
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(V)+2)))
	aD = oH | oI<<16
	bx = V + 6
	C = b3
	goto q
do:
	oD = *(*int32)(unsafe.Add(a, uint32(dv)+44))
	V = oD + fH<<1
	goto dp
dq:
	if b4 != 0 {
		goto dt
	}
	ia = V
du:
	aD = (ia - V) >> 1
	bx = V
	C = b3
	goto q
dt:
	h9 = V
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = h9 + 2
	oF = int32(*(*uint16)(unsafe.Add(a, uint32(fI))))
	if oF != 0 {
		h9 = fI
		goto dv
	}
	ia = fI
	goto du
dr:
	aD = b4 & 1023
	bx = V + 2
	C = b3
	goto q
ds:
	oG = int32(*(*uint16)(unsafe.Add(a, uint32(V)+2)))
	aD = oG | b4<<16 + 537985024
	bx = V + 4
	C = b3
	goto q
bn:
	oJ = *(*int32)(unsafe.Add(a, uint32(dv)+24))
	fJ = oJ + cy<<2
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bx
	I = d + 148
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	if dw&16 == 0 {
		goto dw
	}
N:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bx
	goto bq
dw:
	dx = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if dx == 0 {
		goto dx
	}
	ii = -1
	ij = base.B2i32(aD == ii)
	if ij&0|base.B2i32(aD < ii) == 0 {
		goto dy
	}
dz:
	if dw&4 == 0 {
		goto O
	}
	oR = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ik = oR - 4
	oS = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = oS - 1
	*(*int32)(unsafe.Add(a, uint32(ik))) = il
	if il != 0 {
		goto O
	}
	oT = *(*int32)(unsafe.Add(a, uint32(I)+16))
	im = oT - 4
	if im == 25542640 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, im)
	a = m.M
	b = m.StepsLeft
O:
	oU = 1
	*(*uint16)(unsafe.Add(a, uint32(I)+4)) = uint16(oU)
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = 0
	goto N
dx:
	if dw&4 == 0 {
		goto P
	}
	oM = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ie = oM - 4
	oN = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = oN - 1
	*(*int32)(unsafe.Add(a, uint32(ie))) = ig
	if ig != 0 {
		goto P
	}
	oO = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ih = oO - 4
	if ih == 25542640 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, ih)
	a = m.M
	b = m.StepsLeft
P:
	oP = 2
	*(*uint16)(unsafe.Add(a, uint32(I)+4)) = uint16(oP)
	goto N
au:
	if dw&4 == 0 {
		goto Q
	}
	oV = *(*int32)(unsafe.Add(a, uint32(I)+16))
	in = oV - 4
	oW = *(*int32)(unsafe.Add(a, uint32(in)))
	io = oW - 1
	*(*int32)(unsafe.Add(a, uint32(in))) = io
	if io != 0 {
		goto Q
	}
	oX = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ip = oX - 4
	if ip == 25542640 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, ip)
	a = m.M
	b = m.StepsLeft
Q:
	if aD == -1 {
		goto dA
	}
	cz = aD
dB:
	if cz <= 1023 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cz
	ir = 65512
dD:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = dx
	*(*uint16)(unsafe.Add(a, uint32(I)+4)) = uint16(ir)
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cz + 1
	goto N
dy:
	if ij|0 != 0 {
		goto au
	}
	oQ = int32(*(*uint16)(unsafe.Add(a, uint32(dx+aD<<1))))
	if oQ == 0 {
		goto au
	}
	goto dz
dA:
	fK = 0
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = fK + 2
	oY = int32(*(*uint16)(unsafe.Add(a, uint32(dx+fK))))
	if oY != 0 {
		fK = iq
		goto dE
	}
	cz = (iq - 2) >> 1
	goto dB
dC:
	ir = cz<<5 | 8
	goto dD
t:
	goto dm
br:
	an = *(*int32)(unsafe.Add(a, _consts[50]))
	iv = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	o6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if b5 == o6 {
		goto dF
	}
dG:
	m.StepsLeft = b - 1
	dy = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if dy != 0 {
		goto dH
	}
dI:
	iB = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = iB + 1
	pa = *(*int32)(unsafe.Add(a, uint32(an)+4))
	*(*int32)(unsafe.Add(a, uint32(pa+iB<<2))) = dy
	aS = dy
av:
	if aS == 0 {
		goto dJ
	}
	cA = d + 148
	iC = d + 72
	pb = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 0 < pb {
		goto m
	}
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(cA)+4)))
	if uint32(iD) <= 31 {
		goto dK
	}
	pc = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	iF = base.I32_extend16_s(iD)
	if iF < 0 {
		goto dL
	}
	bD = iF >> 5
dM:
	fN = bD + 1
	fO = *(*int32)(unsafe.Add(a, uint32(aS)))
	iG = 0
	if base.B2i32(fO == iG)|base.B2i32(fO == 25542640) == iG {
		goto dN
	}
dO:
	if fN == 0 {
		goto dP
	}
	m.StepsLeft = b - 1
	fP = Fn1061(m, fN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aS))) = fP
	if fP == 0 {
		goto dQ
	}
	if bD < -1 {
		goto m
	}
	fQ = fP
dR:
	pd = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	fR = int32(*(*int16)(unsafe.Add(a, uint32(cA)+4)))
	if fR < 0 {
		goto dS
	}
	dz = fR >> 5
dT:
	iI = dz & (dz >> 31)
	iJ = dz - iI
	if bD < iJ {
		goto dU
	}
	dA = iJ
dV:
	iK = 0
	if iK <= bD {
		goto dW
	}
	dB = iK
dX:
	if fN < dB {
		goto m
	}
	if 0 < dB {
		goto dY
	}
dZ:
	if bD|dB < 0 {
		goto m
	}
	pg = 0
	*(*uint8)(unsafe.Add(a, uint32(fQ+dA))) = uint8(pg)
m:
	ph = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if 0 < ph {
		goto t
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aS)))
	if iP != 0 {
		goto d0
	}
	iQ = 8637602
d1:
	b7 = iQ
	goto bs
dF:
	if b5 == 8 {
		goto d2
	}
	b6 = b5 << 1
d3:
	if b6 <= 0 {
		aS = iv
		goto av
	}
	iw = b6 << 2
	if iw == 0 {
		goto d4
	}
	m.StepsLeft = b - 1
	ix = Fn1061(m, iw)
	a = m.M
	b = m.StepsLeft
	if ix == 0 {
		aS = iv
		goto av
	}
	fL = ix
d5:
	if b5 <= 0 {
		goto aw
	}
	if uint32(b5) < uint32(b6) {
		goto d6
	}
	iy = b6
d7:
	iz = iy << 2
	if iz == 0 {
		goto aw
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	base.MemoryCopy(m, fL, o7, iz)
aw:
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+12)))
	if o8 == 0 {
		goto ax
	}
	iA = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if iA == 25542640 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn1062(m, iA)
	a = m.M
	b = m.StepsLeft
ax:
	o9 = 1
	*(*uint8)(unsafe.Add(a, uint32(an)+12)) = uint8(o9)
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = fL
	goto dG
d2:
	b6 = 32
	goto d3
d4:
	fL = 25542640
	goto d5
d6:
	iy = b5
	goto d7
dH:
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	goto dI
dJ:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 7
	goto t
dK:
	fM = *(*int32)(unsafe.Add(a, uint32(aS)))
	iE = 0
	if base.B2i32(fM == iE)|base.B2i32(fM == 25542640) == iE {
		goto d8
	}
d9:
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	goto m
d8:
	m.StepsLeft = b - 1
	Fn1062(m, fM)
	a = m.M
	b = m.StepsLeft
	goto d9
dL:
	bD = pc
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn1062(m, fO)
	a = m.M
	b = m.StepsLeft
	goto dO
dP:
	iH = 25542640
	*(*int32)(unsafe.Add(a, uint32(aS))) = iH
	fQ = iH
	goto dR
dQ:
	*(*int32)(unsafe.Add(a, uint32(iC))) = 7
	goto m
dS:
	dz = pd
	goto dT
dU:
	dA = bD
	goto dV
dW:
	dB = dA
	goto dX
dY:
	pe = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	if fR&2 != 0 {
		goto ea
	}
	iL = pe
eb:
	fS = iI<<1 + iL
	fT = fQ
	iM = dA + 1
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(fS))))
	if uint32(dC) <= 127 {
		goto ed
	}
ee:
	iN = 0
ef:
	*(*uint8)(unsafe.Add(a, uint32(fT))) = uint8(iN)
	fU = 1
	iO = iM - fU
	if fU < iO {
		fS = fS + 2
		fT = fT + fU
		iM = iO
		goto ec
	}
	goto dZ
ea:
	iL = d + 154
	goto eb
ed:
	pf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dC)>>3)&8188)+uint32(_consts[60])))
	if int32(uint32(pf)>>(uint(dC)%32))&1 != 0 {
		iN = dC
		goto ef
	}
	goto ee
d0:
	iQ = iP
	goto d1
bu:
	m.StepsLeft = b - 1
	B = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto eg
	}
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = iT
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4801
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 4800
	*(*uint8)(unsafe.Add(a, uint32(B)+48)) = uint8(pi)
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = 1056964608
	f1 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = f1
	f2 = f1 * 12
	if f2 == 0 {
		goto eh
	}
	m.StepsLeft = b - 1
	f3 = Fn1061(m, f2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B))) = f3
	if f3 == 0 {
		goto ei
	}
	f4 = f3
ej:
	dF = f4
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(dF))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(dF+8))) = 0
	iV = dF + 12
	if uint32(iV) < uint32(f2+f4) {
		dF = iV
		goto ek
	}
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = f5
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = f5
	pk = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+49)) = uint8(pk)
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(f1), float32(0.5)))
	pl = *(*int32)(unsafe.Add(a, uint32(dE)))
	if f5 < pl {
		goto ay
	}
	cB = B
	goto af
eg:
	*(*int32)(unsafe.Add(a, uint32(dE))) = 7
	cB = 0
	goto af
ay:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto bv
ei:
	*(*int32)(unsafe.Add(a, uint32(dE))) = 7
	goto ay
eh:
	iU = 25542640
	*(*int32)(unsafe.Add(a, uint32(B))) = iU
	f4 = iU
	goto ej
bw:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = aT
	aU = d + 212
	pn = m.G0
	aE = pn - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = C
	if aU == aT {
		bE = aT
		goto n
	}
	po = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 0 < po {
		bE = aT
		goto n
	}
	if p == 0 {
		goto el
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if base.B2i32(f6&-268435456 != 536870912)&base.B2i32(f6&-536870912 != 1073741824) == 0 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = 17
	bE = aT
n:
	m.G0 = aE + 16
	i0 = 0
	pB = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if pB <= i0 {
		goto en
	}
	i1 = i0
eo:
	cC = i1
	goto bx
el:
	*(*int32)(unsafe.Add(a, uint32(aU))) = 1
	bE = aT
	goto n
em:
	iX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iY = aE + 8
	m.StepsLeft = b - 1
	iZ = Fn8891(m, iX+20, f6, aE+4, iY)
	a = m.M
	b = m.StepsLeft
	if iZ == -1 {
		goto ep
	}
	px = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	py = *(*int32)(unsafe.Add(a, uint32(p+12)))
	pz = *(*int32)(unsafe.Add(a, uint32(p+16)))
	m.StepsLeft = b - 1
	pA = Fn8846(m, iX, iZ, px, -1, py, pz, 0, aT, aU)
	a = m.M
	b = m.StepsLeft
	bE = pA
	goto n
az:
	*(*int32)(unsafe.Add(a, uint32(aU))) = 2
	bE = aT
	goto n
ep:
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = C
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(p)+92)))
	if pp == 0 {
		goto az
	}
	m.StepsLeft = b - 1
	pq = Fn8856(m, p, iY, aE+12, aU)
	a = m.M
	b = m.StepsLeft
	pr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 0 < pr {
		goto az
	}
	ps = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	pt = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	pu = *(*int32)(unsafe.Add(a, uint32(p+12)))
	pv = *(*int32)(unsafe.Add(a, uint32(p+16)))
	m.StepsLeft = b - 1
	pw = Fn8846(m, pq, ps, pt, -1, pu, pv, 0, aT, aU)
	a = m.M
	b = m.StepsLeft
	bE = pw
	goto n
en:
	i1 = bE
	goto eo
by:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = aV
	aW = d + 212
	pC = m.G0
	aF = pC - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = b7
	if aW == aV {
		bF = aV
		goto o
	}
	pD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 0 < pD {
		bF = aV
		goto o
	}
	if q == 0 {
		goto eq
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(q)+88))
	if base.B2i32(f7&-268435456 != 536870912)&base.B2i32(f7&-536870912 != 1073741824) == 0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = 17
	bF = aV
o:
	m.G0 = aF + 16
	i5 = 0
	pQ = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if pQ <= i5 {
		goto es
	}
	i6 = i5
et:
	cD = i6
	goto bz
eq:
	*(*int32)(unsafe.Add(a, uint32(aW))) = 1
	bF = aV
	goto o
er:
	i2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i3 = aF + 8
	m.StepsLeft = b - 1
	i4 = Fn8891(m, i2+20, f7, aF+4, i3)
	a = m.M
	b = m.StepsLeft
	if i4 == -1 {
		goto eu
	}
	pM = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	pN = *(*int32)(unsafe.Add(a, uint32(q+12)))
	pO = *(*int32)(unsafe.Add(a, uint32(q+16)))
	m.StepsLeft = b - 1
	pP = Fn8846(m, i2, i4, pM, -1, pN, pO, 0, aV, aW)
	a = m.M
	b = m.StepsLeft
	bF = pP
	goto o
aA:
	*(*int32)(unsafe.Add(a, uint32(aW))) = 2
	bF = aV
	goto o
eu:
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = b7
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+92)))
	if pE == 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	pF = Fn8856(m, q, i3, aF+12, aW)
	a = m.M
	b = m.StepsLeft
	pG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 0 < pG {
		goto aA
	}
	pH = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	pI = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	pJ = *(*int32)(unsafe.Add(a, uint32(q+12)))
	pK = *(*int32)(unsafe.Add(a, uint32(q+16)))
	m.StepsLeft = b - 1
	pL = Fn8846(m, pF, pH, pI, -1, pJ, pK, 0, aV, aW)
	a = m.M
	b = m.StepsLeft
	bF = pL
	goto o
es:
	i6 = bF
	goto et
bA:
	*(*int32)(unsafe.Add(a, uint32(aX))) = 1
	Q = W
	goto k
bB:
	i7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i8 = aG + 8
	m.StepsLeft = b - 1
	i9 = Fn8891(m, i7+20, f8, aG+4, i8)
	a = m.M
	b = m.StepsLeft
	if i9 == -1 {
		goto ev
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	p2 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	p3 = *(*int32)(unsafe.Add(a, uint32(u+16)))
	m.StepsLeft = b - 1
	p4 = Fn8846(m, i7, i9, p1, -1, p2, p3, 0, W, aX)
	a = m.M
	b = m.StepsLeft
	Q = p4
	goto k
aB:
	*(*int32)(unsafe.Add(a, uint32(aX))) = 2
	Q = W
	goto k
ev:
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = C
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(u)+92)))
	if pT == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	pU = Fn8856(m, u, i8, aG+12, aX)
	a = m.M
	b = m.StepsLeft
	pV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 0 < pV {
		goto aB
	}
	pW = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	pX = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	pY = *(*int32)(unsafe.Add(a, uint32(u+12)))
	pZ = *(*int32)(unsafe.Add(a, uint32(u+16)))
	m.StepsLeft = b - 1
	p0 = Fn8846(m, pU, pW, pX, -1, pY, pZ, 0, W, aX)
	a = m.M
	b = m.StepsLeft
	Q = p0
	goto k
ew:
	bf = c
	bg = f
	bh = X
	bi = g
	bj = l
	bk = Y
	bl = Z
	bm = aa
	bn = ab
	bo = ac
	bp = ad
	bq = ae
	br = af
	bs = D
	bt = l4
	bu = ag
	goto e
bC:
	*(*int32)(unsafe.Add(a, uint32(bH))) = 1
	l = ao
	goto b
bD:
	*(*int32)(unsafe.Add(a, uint32(bH))) = 8
	l = ao
	goto b
ex:
	qg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jg = 12
	m.StepsLeft = b - 1
	qh = Fn8892(m, qg+20, f9, dH, cE+jg)
	a = m.M
	b = m.StepsLeft
	qi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qj = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	qk = *(*int32)(unsafe.Add(a, uint32(g)+104))
	ql = *(*int32)(unsafe.Add(a, uint32(g+jg)))
	qm = *(*int32)(unsafe.Add(a, uint32(g+16)))
	m.StepsLeft = b - 1
	qn = Fn8846(m, qi, qh, qj, qk, ql, qm, 0, ao, bH)
	a = m.M
	b = m.StepsLeft
	l = qn
	goto b
bE:
	if ga&52 != 0 {
		goto ex
	}
	if ga&768 == 0 {
		l = ao
		goto b
	}
	je = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	qb = Fn8894(m, je+20, f9, dH)
	a = m.M
	b = m.StepsLeft
	jf = 0
	qc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	qd = *(*int32)(unsafe.Add(a, uint32(g+16)))
	m.StepsLeft = b - 1
	qe = Fn8846(m, je, qb, jf, dH, qc, qd, jf, ao, bH)
	a = m.M
	b = m.StepsLeft
	l = qe
	goto b
R:
	l4 = hs | R
	tj = *(*int32)(unsafe.Add(a, uint32(g)+104))
	tk = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if tj < tk-1 {
		ao = l
		R = l4
		goto ag
	}
	goto ew
bG:
	hs = 1
	goto R
bI:
	hs = 2
	goto R
bK:
	hs = 4
	goto R
an:
	dN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(l)+88))
	if cI&-268435456 == 1610612736 {
		goto ey
	}
	if uint32(cI) <= 268435455 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 17
	jM = 0
	aq = jM
	aY = jM
	aI = bJ
	goto l
ak:
	qJ = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(qJ)
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 25837860
	bJ = aH
	goto an
bL:
	jp = jo
	goto bM
am:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 7
	eR = c
	eS = f
	eT = X
	eU = g
	aw = l
	eV = Y
	eW = Z
	eX = aa
	eY = ab
	eZ = ac
	e0 = ad
	e1 = ae
	e2 = af
	e3 = D
	e4 = R
	e5 = ag
	goto b4
bN:
	if b8 == 8 {
		goto eA
	}
	b9 = b8 << 1
eB:
	if b9 <= 0 {
		cG = jq
		goto al
	}
	jr = b9 << 2
	if jr == 0 {
		goto eC
	}
	m.StepsLeft = b - 1
	js = Fn1061(m, jr)
	a = m.M
	b = m.StepsLeft
	if js == 0 {
		cG = jq
		goto al
	}
	gu = js
eD:
	if b8 <= 0 {
		goto aC
	}
	if uint32(b8) < uint32(b9) {
		goto eE
	}
	jt = b9
eF:
	ju = jt << 2
	if ju == 0 {
		goto aC
	}
	qr = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	base.MemoryCopy(m, gu, qr, ju)
aC:
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+12)))
	if qs == 0 {
		goto aD
	}
	jv = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if jv == 25542640 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn1062(m, jv)
	a = m.M
	b = m.StepsLeft
aD:
	qt = 1
	*(*uint8)(unsafe.Add(a, uint32(ap)+12)) = uint8(qt)
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = gu
	goto bO
eA:
	b9 = 32
	goto eB
eC:
	gu = 25542640
	goto eD
eE:
	jt = b8
	goto eF
bP:
	jx = 25542640
	*(*int32)(unsafe.Add(a, uint32(ca))) = jx
	gw = jx
	goto bQ
bR:
	base.MemoryCopy(m, gw, base.I32_wrap_i64(hE), dL)
	goto bS
bT:
	jz = cF & 3
	if jz != 0 {
		goto eG
	}
	jE = cH
eH:
	if 4 <= uint32(cF) {
		goto eI
	}
eJ:
	qG = *(*int32)(unsafe.Add(a, uint32(cG)))
	gx = qG
	goto bU
eG:
	dM = cH
	jA = jz
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if qw == 58 {
		goto eL
	}
eM:
	jB = 1
	jC = dM + jB
	jD = jA - jB
	if jD != 0 {
		dM = jC
		jA = jD
		goto eK
	}
	jE = jC
	goto eH
eL:
	qx = 47
	*(*uint8)(unsafe.Add(a, uint32(dM))) = uint8(qx)
	goto eM
eI:
	bI = jE
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if qy == 58 {
		goto eO
	}
eP:
	jF = bI + 1
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(jF))))
	if qA == 58 {
		goto eQ
	}
eR:
	jG = bI + 2
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(jG))))
	if qC == 58 {
		goto eS
	}
eT:
	jH = bI + 3
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(jH))))
	if qE == 58 {
		goto eU
	}
eV:
	jI = bI + 4
	if jI != cF+cH {
		bI = jI
		goto eN
	}
	goto eJ
eO:
	qz = 47
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(qz)
	goto eP
eQ:
	qB = 47
	*(*uint8)(unsafe.Add(a, uint32(jF))) = uint8(qB)
	goto eR
eS:
	qD = 47
	*(*uint8)(unsafe.Add(a, uint32(jG))) = uint8(qD)
	goto eT
eU:
	qF = 47
	*(*uint8)(unsafe.Add(a, uint32(jH))) = uint8(qF)
	goto eV
bV:
	gy = gx
	goto bW
ey:
	gA = cI & 268435455
	jJ = *(*int32)(unsafe.Add(a, uint32(dN)+48))
	if gA < jJ {
		goto eW
	}
	qL = *(*int32)(unsafe.Add(a, uint32(dN)+28))
	ah = qL + (gA-jJ)<<1
eX:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if cb&64512 != 56320 {
		goto eY
	}
	if uint32(cb) <= 57326 {
		goto eZ
	}
	if uint32(cb) <= 57342 {
		goto e0
	}
	qO = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+4)))
	qP = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+2)))
	aq = qO | qP<<16
	aY = ah + 6
	aI = bJ
	goto l
eW:
	qK = *(*int32)(unsafe.Add(a, uint32(dN)+44))
	ah = qK + gA<<1
	goto eX
eY:
	if cb != 0 {
		goto e1
	}
	jL = ah
e2:
	aq = (jL - ah) >> 1
	aY = ah
	aI = bJ
	goto l
e1:
	jK = ah
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = jK + 2
	qM = int32(*(*uint16)(unsafe.Add(a, uint32(gB))))
	if qM != 0 {
		jK = gB
		goto e3
	}
	jL = gB
	goto e2
eZ:
	aq = cb & 1023
	aY = ah + 2
	aI = bJ
	goto l
e0:
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+2)))
	aq = qN | cb<<16 + 537985024
	aY = ah + 4
	aI = bJ
	goto l
ez:
	if cI != 0 {
		goto e4
	}
	gC = 25856192
e5:
	qR = *(*int32)(unsafe.Add(a, uint32(gC)))
	aq = qR
	aY = gC + 4
	aI = bJ
	goto l
e4:
	qQ = *(*int32)(unsafe.Add(a, uint32(dN)+24))
	gC = qQ + cI<<2
	goto e5
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aY
	J = c + 84
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(J)+4)))
	if dO&16 == 0 {
		goto e6
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aY
	goto bY
e6:
	dP = *(*int32)(unsafe.Add(a, uint32(c+76)))
	if dP == 0 {
		goto e7
	}
	jQ = -1
	jR = base.B2i32(aq == jQ)
	if jR&0|base.B2i32(aq < jQ) == 0 {
		goto e8
	}
e9:
	if dO&4 == 0 {
		goto T
	}
	qY = *(*int32)(unsafe.Add(a, uint32(J)+16))
	jS = qY - 4
	qZ = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = qZ - 1
	*(*int32)(unsafe.Add(a, uint32(jS))) = jT
	if jT != 0 {
		goto T
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	jU = q0 - 4
	if jU == 25542640 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn1062(m, jU)
	a = m.M
	b = m.StepsLeft
T:
	q1 = 1
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(q1)
	*(*int64)(unsafe.Add(a, uint32(J)+12)) = 0
	goto S
e7:
	if dO&4 == 0 {
		goto U
	}
	qT = *(*int32)(unsafe.Add(a, uint32(J)+16))
	jN = qT - 4
	qU = *(*int32)(unsafe.Add(a, uint32(jN)))
	jO = qU - 1
	*(*int32)(unsafe.Add(a, uint32(jN))) = jO
	if jO != 0 {
		goto U
	}
	qV = *(*int32)(unsafe.Add(a, uint32(J)+16))
	jP = qV - 4
	if jP == 25542640 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, jP)
	a = m.M
	b = m.StepsLeft
U:
	qW = 2
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(qW)
	goto S
aE:
	if dO&4 == 0 {
		goto V
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	jV = q2 - 4
	q3 = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = q3 - 1
	*(*int32)(unsafe.Add(a, uint32(jV))) = jW
	if jW != 0 {
		goto V
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	jX = q4 - 4
	if jX == 25542640 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, jX)
	a = m.M
	b = m.StepsLeft
V:
	if aq == -1 {
		goto fa
	}
	cJ = aq
fb:
	if cJ <= 1023 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cJ
	jZ = 65512
fd:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = dP
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(jZ)
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cJ + 1
	goto S
e8:
	if jR|0 != 0 {
		goto aE
	}
	qX = int32(*(*uint16)(unsafe.Add(a, uint32(dP+aq<<1))))
	if qX == 0 {
		goto aE
	}
	goto e9
fa:
	gD = 0
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = gD + 2
	q5 = int32(*(*uint16)(unsafe.Add(a, uint32(dP+gD))))
	if q5 != 0 {
		gD = jY
		goto fe
	}
	cJ = (jY - 2) >> 1
	goto fb
fc:
	jZ = cJ<<5 | 8
	goto fd
aF:
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = 25837860
	td = int32(*(*uint8)(unsafe.Add(a, uint32(o)+88)))
	if td&4 == 0 {
		goto W
	}
	te = *(*int32)(unsafe.Add(a, uint32(o)+100))
	l1 = te - 4
	tf = *(*int32)(unsafe.Add(a, uint32(l1)))
	l2 = tf - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	if l2 != 0 {
		goto W
	}
	tg = *(*int32)(unsafe.Add(a, uint32(o)+100))
	l3 = tg - 4
	if l3 == 25542640 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, l3)
	a = m.M
	b = m.StepsLeft
W:
	th = *(*int32)(unsafe.Add(a, uint32(co)+104))
	ti = *(*int32)(unsafe.Add(a, uint32(co)+108))
	if th < ti-1 {
		c = o
		f = et
		X = n
		g = co
		ao = eu
		Y = ev
		Z = ew
		aa = ex
		ab = ey
		ac = ez
		ad = eA
		ae = eB
		af = eC
		D = db
		R = eD
		bG = lr
		ag = eE
		goto ag
	}
	bf = o
	bg = et
	bh = n
	bi = co
	bj = eu
	bk = ev
	bl = ew
	bm = ex
	bn = ey
	bo = ez
	bp = eA
	bq = eB
	br = eC
	bs = db
	bt = eD
	bu = eE
	goto e
b3:
	ne = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ne
	*(*int64)(unsafe.Add(a, uint32(i))) = ne
	kv = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = kv + 1
	ru = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(ru+kv<<2))) = i
	m.StepsLeft = b - 1
	rv = Fn1018(m, dV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = rv
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dV
	m.StepsLeft = b - 1
	rw = Fn1018(m, aI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = rw
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = i
	kw = c + 76
	kx = c + 72
	m.StepsLeft = b - 1
	Fn8594(m, kw, D, c+52, c+48, 3, kx)
	a = m.M
	b = m.StepsLeft
	if dV != aI {
		goto ff
	}
fg:
	kz = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if 0 < kz {
		S = c
		a0 = f
		a1 = X
		a2 = g
		a3 = l
		a4 = Y
		a5 = Z
		a6 = aa
		a7 = ab
		a8 = ac
		a9 = ad
		ba = ae
		bb = af
		bc = D
		bd = R
		be = ag
		goto r
	}
	if f != 0 {
		goto fh
	}
	o = c
	da = i
	et = f
	n = X
	co = g
	eu = l
	ev = Y
	ew = Z
	ex = aa
	ey = ab
	ez = ac
	eA = ad
	eB = ae
	eC = af
	db = D
	eD = R
	lr = bG
	eE = ag
fi:
	if n == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(n)+104)) = -1
	eF = 0
	su = *(*int32)(unsafe.Add(a, uint32(n)+108))
	ls = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if base.B2i32(su <= eF)|base.B2i32(eF < ls) != 0 {
		hp = ls
		hq = eF
		goto aG
	}
	ha = 0
	aK = eF
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = o + 72
	lt = 0
	sv = m.G0
	dc = sv - 16
	m.G0 = dc
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = lt
	if bP == lt {
		w = aK
		goto c
	}
	sw = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 0 < sw {
		w = aK
		goto c
	}
	if n == 0 {
		goto fk
	}
	lu = *(*int32)(unsafe.Add(a, uint32(n)+104))
	sx = *(*int32)(unsafe.Add(a, uint32(n)+108))
	if lu == sx-1 {
		goto fl
	}
	eG = lu + 1
	*(*int32)(unsafe.Add(a, uint32(n)+104)) = eG
	hb = *(*int32)(unsafe.Add(a, uint32(n)+88))
	lv = int32(uint32(hb) >> 28)
	if 14 < uint32(lv) {
		w = aK
		goto c
	}
	hc = int32(1) << (uint(lv) % 32)
	if hc&16579 == 0 {
		goto fm
	}
	m.StepsLeft = b - 1
	sC = Fn8839(m, aK, n, bP)
	a = m.M
	b = m.StepsLeft
	w = sC
c:
	m.G0 = dc + 16
	sL = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if 0 < sL {
		L = w
		eO = ha
		goto X
	}
	if w == 0 {
		goto fn
	}
	eH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if dd&-268435456 == 1610612736 {
		goto fo
	}
	if 268435455 < uint32(dd) {
		goto fp
	}
	if dd != 0 {
		goto fq
	}
	hf = 25856192
fr:
	sR = *(*int32)(unsafe.Add(a, uint32(hf)))
	bQ = sR
	bR = hf + 4
v:
	hg = *(*int32)(unsafe.Add(a, uint32(da)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(da)+12))
	eI = 0
	lC = -1
	if base.B2i32(hg == eI)|base.B2i32(hh < lC)|(base.B2i32(bR == eI)|base.B2i32(bQ < lC)) != 0 {
		hm = eI
		goto aH
	}
	if hh < 0 {
		goto fs
	}
	eJ = hh
ft:
	if bQ < 0 {
		goto fu
	}
	eK = bQ
fv:
	if eJ < eK {
		goto fw
	}
	hj = eK
fx:
	if 0 < hj {
		goto fy
	}
fz:
	hm = eJ - eK
aH:
	if hm == 0 {
		goto fA
	}
fB:
	ho = *(*int32)(unsafe.Add(a, uint32(o)+72))
	s4 = *(*int32)(unsafe.Add(a, uint32(n)+104))
	s5 = *(*int32)(unsafe.Add(a, uint32(n)+108))
	if s5-1 <= s4 {
		hp = ho
		hq = w
		goto aG
	}
	if ho <= 0 {
		aK = w
		goto fj
	}
	hp = ho
	hq = w
aG:
	L = hq
	eO = base.B2i32(hp <= 0)
X:
	if L == 0 {
		goto Y
	}
	lT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if lT != 0 {
		goto fC
	}
fD:
	hr = *(*int32)(unsafe.Add(a, uint32(L)+8))
	lV = 0
	if base.B2i32(hr == lV)|base.B2i32(hr == 25542640) == lV {
		goto fE
	}
fF:
	eQ = *(*int32)(unsafe.Add(a, uint32(L)+16))
	lW = 0
	if base.B2i32(eQ == 25542640)|base.B2i32(eQ == lW)|base.B2i32(eQ == L+20) == lW {
		goto fG
	}
fH:
	lX = 0
	*(*int32)(unsafe.Add(a, uint32(L)+84)) = lX
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = lX
	s7 = *(*int32)(unsafe.Add(a, uint32(L)+96))
	if base.B2i32(L == 25542640)|base.B2i32(s7 != 19700503) != 0 {
		goto Y
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(L)+100))
	if s8 != 19641227 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
Y:
	if eO != 0 {
		goto aF
	}
	S = o
	a0 = et
	a1 = n
	a2 = co
	a3 = eu
	a4 = ev
	a5 = ew
	a6 = ex
	a7 = ey
	a8 = ez
	a9 = eA
	ba = eB
	bb = eC
	bc = db
	bd = eD
	be = eE
	goto r
bZ:
	ar = *(*int32)(unsafe.Add(a, _consts[50]))
	j3 = 0
	cc = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	rd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cc == rd {
		goto fI
	}
fJ:
	m.StepsLeft = b - 1
	dQ = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if dQ != 0 {
		goto fK
	}
fL:
	j9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = j9 + 1
	rh = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(rh+j9<<2))) = dQ
	aZ = dQ
aI:
	if aZ == 0 {
		goto C
	}
	cK = c + 84
	ka = c + 72
	ri = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 0 < ri {
		goto p
	}
	kb = int32(*(*uint16)(unsafe.Add(a, uint32(cK)+4)))
	if uint32(kb) <= 31 {
		goto fM
	}
	rj = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	kd = base.I32_extend16_s(kb)
	if kd < 0 {
		goto fN
	}
	bK = kd >> 5
fO:
	gG = bK + 1
	gH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ke = 0
	if base.B2i32(gH == ke)|base.B2i32(gH == 25542640) == ke {
		goto fP
	}
fQ:
	if gG == 0 {
		goto fR
	}
	m.StepsLeft = b - 1
	gI = Fn1061(m, gG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gI
	if gI == 0 {
		goto fS
	}
	if bK < -1 {
		goto p
	}
	gJ = gI
fT:
	rk = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	gK = int32(*(*int16)(unsafe.Add(a, uint32(cK)+4)))
	if gK < 0 {
		goto fU
	}
	dR = gK >> 5
fV:
	kg = dR & (dR >> 31)
	kh = dR - kg
	if bK < kh {
		goto fW
	}
	dS = kh
fX:
	ki = 0
	if ki <= bK {
		goto fY
	}
	dT = ki
fZ:
	if gG < dT {
		goto p
	}
	if 0 < dT {
		goto f0
	}
f1:
	if bK|dT < 0 {
		goto p
	}
	rn = 0
	*(*uint8)(unsafe.Add(a, uint32(gJ+dS))) = uint8(rn)
p:
	ro = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if 0 < ro {
		S = c
		a0 = f
		a1 = X
		a2 = g
		a3 = l
		a4 = Y
		a5 = Z
		a6 = aa
		a7 = ab
		a8 = ac
		a9 = ad
		ba = ae
		bb = af
		bc = D
		bd = R
		be = ag
		goto r
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if kn != 0 {
		goto f2
	}
	ko = 8637602
f3:
	dV = ko
	goto b0
fI:
	if cc == 8 {
		goto f4
	}
	cd = cc << 1
f5:
	if cd <= 0 {
		aZ = j3
		goto aI
	}
	j4 = cd << 2
	if j4 == 0 {
		goto f6
	}
	m.StepsLeft = b - 1
	j5 = Fn1061(m, j4)
	a = m.M
	b = m.StepsLeft
	if j5 == 0 {
		aZ = j3
		goto aI
	}
	gE = j5
f7:
	if cc <= 0 {
		goto aJ
	}
	if uint32(cc) < uint32(cd) {
		goto f8
	}
	j6 = cd
f9:
	j7 = j6 << 2
	if j7 == 0 {
		goto aJ
	}
	re = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	base.MemoryCopy(m, gE, re, j7)
aJ:
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+12)))
	if rf == 0 {
		goto aK
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if j8 == 25542640 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn1062(m, j8)
	a = m.M
	b = m.StepsLeft
aK:
	rg = 1
	*(*uint8)(unsafe.Add(a, uint32(ar)+12)) = uint8(rg)
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = gE
	goto fJ
f4:
	cd = 32
	goto f5
f6:
	gE = 25542640
	goto f7
f8:
	j6 = cc
	goto f9
fK:
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	goto fL
fM:
	gF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	kc = 0
	if base.B2i32(gF == kc)|base.B2i32(gF == 25542640) == kc {
		goto ga
	}
gb:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	goto p
ga:
	m.StepsLeft = b - 1
	Fn1062(m, gF)
	a = m.M
	b = m.StepsLeft
	goto gb
fN:
	bK = rj
	goto fO
fP:
	m.StepsLeft = b - 1
	Fn1062(m, gH)
	a = m.M
	b = m.StepsLeft
	goto fQ
fR:
	kf = 25542640
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kf
	gJ = kf
	goto fT
fS:
	*(*int32)(unsafe.Add(a, uint32(ka))) = 7
	goto p
fU:
	dR = rk
	goto fV
fW:
	dS = bK
	goto fX
fY:
	dT = dS
	goto fZ
f0:
	rl = *(*int32)(unsafe.Add(a, uint32(cK)+16))
	if gK&2 != 0 {
		goto gc
	}
	kj = rl
gd:
	gL = kg<<1 + kj
	gM = gJ
	kk = dS + 1
ge:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(gL))))
	if uint32(dU) <= 127 {
		goto gf
	}
gg:
	kl = 0
gh:
	*(*uint8)(unsafe.Add(a, uint32(gM))) = uint8(kl)
	gN = 1
	km = kk - gN
	if gN < km {
		gL = gL + 2
		gM = gM + gN
		kk = km
		goto ge
	}
	goto f1
gc:
	kj = c + 90
	goto gd
gf:
	rm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dU)>>3)&8188)+uint32(_consts[60])))
	if int32(uint32(rm)>>(uint(dU)%32))&1 != 0 {
		kl = dU
		goto gh
	}
	goto gg
f2:
	ko = kn
	goto f3
b1:
	if ce == 8 {
		goto gi
	}
	cf = ce << 1
gj:
	if cf <= 0 {
		goto C
	}
	kp = cf << 2
	if kp == 0 {
		goto gk
	}
	m.StepsLeft = b - 1
	kq = Fn1061(m, kp)
	a = m.M
	b = m.StepsLeft
	if kq == 0 {
		goto C
	}
	gO = kq
gl:
	if ce <= 0 {
		goto aL
	}
	if uint32(ce) < uint32(cf) {
		goto gm
	}
	kr = cf
gn:
	ks = kr << 2
	if ks == 0 {
		goto aL
	}
	rq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	base.MemoryCopy(m, gO, rq, ks)
aL:
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(K)+12)))
	if rr == 0 {
		goto aM
	}
	kt = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if kt == 25542640 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn1062(m, kt)
	a = m.M
	b = m.StepsLeft
aM:
	rs = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+12)) = uint8(rs)
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = gO
	goto b2
gi:
	cf = 32
	goto gj
gk:
	gO = 25542640
	goto gl
gm:
	kr = ce
	goto gn
ff:
	ky = i + 8
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = ky
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ky
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = i
	m.StepsLeft = b - 1
	Fn8594(m, kw, D, c+44, c+40, 3, kx)
	a = m.M
	b = m.StepsLeft
	goto fg
fh:
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = -1
	rx = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if rx <= 0 {
		goto gp
	}
	cL = 0
	aJ = cL
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = c + 72
	kA = 0
	ry = m.G0
	cM = ry - 16
	m.G0 = cM
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = kA
	if bL == kA {
		r = aJ
		goto d
	}
	rz = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 0 < rz {
		r = aJ
		goto d
	}
	if f == 0 {
		goto gr
	}
	kB = *(*int32)(unsafe.Add(a, uint32(f)+104))
	rA = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if kB == rA-1 {
		goto gs
	}
	dW = kB + 1
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = dW
	gP = *(*int32)(unsafe.Add(a, uint32(f)+88))
	kC = int32(uint32(gP) >> 28)
	if 14 < uint32(kC) {
		r = aJ
		goto d
	}
	gQ = int32(1) << (uint(kC) % 32)
	if gQ&16579 == 0 {
		goto gt
	}
	m.StepsLeft = b - 1
	rF = Fn8839(m, aJ, f, bL)
	a = m.M
	b = m.StepsLeft
	r = rF
d:
	m.G0 = cM + 16
	rO = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if 0 < rO {
		cS = r
		cT = cL
		goto Z
	}
	if r == 0 {
		goto gu
	}
	dX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if cN&-268435456 == 1610612736 {
		goto gv
	}
	if 268435455 < uint32(cN) {
		goto gw
	}
	if cN != 0 {
		goto gx
	}
	gT = 25856192
gy:
	rU = *(*int32)(unsafe.Add(a, uint32(gT)))
	bM = rU
	bN = gT + 4
w:
	gU = *(*int32)(unsafe.Add(a, uint32(i)))
	gV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dY = 0
	kJ = -1
	if base.B2i32(gU == dY)|base.B2i32(gV < kJ)|(base.B2i32(bN == dY)|base.B2i32(bM < kJ)) != 0 {
		g0 = dY
		goto aN
	}
	if gV < 0 {
		goto gz
	}
	dZ = gV
gA:
	if bM < 0 {
		goto gB
	}
	d0 = bM
gC:
	if dZ < d0 {
		goto gD
	}
	gX = d0
gE:
	if 0 < gX {
		goto gF
	}
gG:
	g0 = dZ - d0
aN:
	if g0 == 0 {
		goto gH
	}
gI:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	sp = *(*int32)(unsafe.Add(a, uint32(f)+104))
	sq = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if sq-1 <= sp {
		g7 = g6
		g8 = r
		goto aO
	}
	if g6 <= 0 {
		aJ = r
		goto gq
	}
	g7 = g6
	g8 = r
aO:
	cS = g8
	cT = base.B2i32(g7 <= 0)
Z:
	if cS == 0 {
		cU = c
		eq = i
		cV = f
		cW = X
		cX = g
		cY = l
		cZ = Y
		c0 = Z
		c1 = aa
		c2 = ab
		c3 = ac
		c4 = ad
		c5 = ae
		c6 = af
		c7 = D
		er = cT
		c8 = R
		es = bG
		c9 = ag
		goto aa
	}
	d5 = c
	au = cS
	d6 = i
	d7 = f
	d8 = X
	d9 = g
	ea = l
	eb = Y
	ec = Z
	ed = aa
	ee = ab
	ef = ac
	eg = ad
	eh = ae
	ei = af
	ej = D
	ek = cT
	el = R
	em = bG
	en = ag
gJ:
	lm = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if lm != 0 {
		goto gK
	}
gL:
	g9 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	lo = 0
	if base.B2i32(g9 == lo)|base.B2i32(g9 == 25542640) == lo {
		goto gM
	}
gN:
	ep = *(*int32)(unsafe.Add(a, uint32(au)+16))
	lp = 0
	if base.B2i32(ep == 25542640)|base.B2i32(ep == lp)|base.B2i32(ep == au+20) == lp {
		goto gO
	}
gP:
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(au)+84)) = lq
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = lq
	ss = *(*int32)(unsafe.Add(a, uint32(au)+96))
	if base.B2i32(au == 25542640)|base.B2i32(ss != 19700503) != 0 {
		cU = d5
		eq = d6
		cV = d7
		cW = d8
		cX = d9
		cY = ea
		cZ = eb
		c0 = ec
		c1 = ed
		c2 = ee
		c3 = ef
		c4 = eg
		c5 = eh
		c6 = ei
		c7 = ej
		er = ek
		c8 = el
		es = em
		c9 = en
		goto aa
	}
	st = *(*int32)(unsafe.Add(a, uint32(au)+100))
	if st != 19641227 {
		cU = d5
		eq = d6
		cV = d7
		cW = d8
		cX = d9
		cY = ea
		cZ = eb
		c0 = ec
		c1 = ed
		c2 = ee
		c3 = ef
		c4 = eg
		c5 = eh
		c6 = ei
		c7 = ej
		er = ek
		c8 = el
		es = em
		c9 = en
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
	cU = d5
	eq = d6
	cV = d7
	cW = d8
	cX = d9
	cY = ea
	cZ = eb
	c0 = ec
	c1 = ed
	c2 = ee
	c3 = ef
	c4 = eg
	c5 = eh
	c6 = ei
	c7 = ej
	er = ek
	c8 = el
	es = em
	c9 = en
aa:
	if er == 0 {
		S = cU
		a0 = cV
		a1 = cW
		a2 = cX
		a3 = cY
		a4 = cZ
		a5 = c0
		a6 = c1
		a7 = c2
		a8 = c3
		a9 = c4
		ba = c5
		bb = c6
		bc = c7
		bd = c8
		be = c9
		goto r
	}
	o = cU
	da = eq
	et = cV
	n = cW
	co = cX
	eu = cY
	ev = cZ
	ew = c0
	ex = c1
	ey = c2
	ez = c3
	eA = c4
	eB = c5
	eC = c6
	db = c7
	eD = c8
	lr = es
	eE = c9
	goto fi
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 7
	d5 = c
	au = r
	d6 = i
	d7 = f
	d8 = X
	d9 = g
	ea = l
	eb = Y
	ec = Z
	ed = aa
	ee = ab
	ef = ac
	eg = ad
	eh = ae
	ei = af
	ej = D
	ek = cL
	el = R
	em = bG
	en = ag
	goto gJ
gp:
	g7 = kz
	g8 = 0
	goto aO
gr:
	*(*int32)(unsafe.Add(a, uint32(bL))) = 1
	r = aJ
	goto d
gs:
	*(*int32)(unsafe.Add(a, uint32(bL))) = 8
	r = aJ
	goto d
gQ:
	rG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kF = 12
	m.StepsLeft = b - 1
	rH = Fn8892(m, rG+20, gP, dW, cM+kF)
	a = m.M
	b = m.StepsLeft
	rI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	rJ = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	rK = *(*int32)(unsafe.Add(a, uint32(f)+104))
	rL = *(*int32)(unsafe.Add(a, uint32(f+kF)))
	rM = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	rN = Fn8846(m, rI, rH, rJ, rK, rL, rM, 0, aJ, bL)
	a = m.M
	b = m.StepsLeft
	r = rN
	goto d
gt:
	if gQ&52 != 0 {
		goto gQ
	}
	if gQ&768 == 0 {
		r = aJ
		goto d
	}
	kD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	rB = Fn8894(m, kD+20, gP, dW)
	a = m.M
	b = m.StepsLeft
	kE = 0
	rC = *(*int32)(unsafe.Add(a, uint32(f+12)))
	rD = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	rE = Fn8846(m, kD, rB, kE, dW, rC, rD, kE, aJ, bL)
	a = m.M
	b = m.StepsLeft
	r = rE
	goto d
gu:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	cS = r
	cT = cL
	goto Z
gR:
	rV = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+4)))
	rW = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+2)))
	bM = rV | rW<<16
	bN = ai + 6
	goto w
gv:
	gR = cN & 268435455
	kG = *(*int32)(unsafe.Add(a, uint32(dX)+48))
	if gR < kG {
		goto gS
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(dX)+28))
	ai = rQ + (gR-kG)<<1
gT:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if cg&64512 != 56320 {
		goto gU
	}
	if uint32(cg) <= 57326 {
		goto gV
	}
	if 57342 < uint32(cg) {
		goto gR
	}
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+2)))
	bM = rS | cg<<16 + 537985024
	bN = ai + 4
	goto w
gS:
	rP = *(*int32)(unsafe.Add(a, uint32(dX)+44))
	ai = rP + gR<<1
	goto gT
gU:
	if cg != 0 {
		goto gW
	}
	kI = ai
gX:
	bM = (kI - ai) >> 1
	bN = ai
	goto w
gW:
	kH = ai
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = kH + 2
	rR = int32(*(*uint16)(unsafe.Add(a, uint32(gS))))
	if rR != 0 {
		kH = gS
		goto gY
	}
	kI = gS
	goto gX
gV:
	bM = cg & 1023
	bN = ai + 2
	goto w
gw:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 17
	cS = r
	cT = cL
	goto Z
gx:
	rT = *(*int32)(unsafe.Add(a, uint32(dX)+24))
	gT = rT + cN<<2
	goto gy
gz:
	m.StepsLeft = b - 1
	rX = Fn1018(m, gU)
	a = m.M
	b = m.StepsLeft
	dZ = rX
	goto gA
gB:
	gW = dY
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kK = gW + 2
	rY = int32(*(*uint16)(unsafe.Add(a, uint32(bN+gW))))
	if rY != 0 {
		gW = kK
		goto gZ
	}
	d0 = (kK - 2) >> 1
	goto gC
gD:
	gX = dZ
	goto gE
gF:
	gY = gU
	gZ = bN
	kL = gX + 1
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(gY))))
	if 0 <= d1 {
		goto g1
	}
g2:
	kM = -1
g3:
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(gZ))))
	if uint32(d2) <= 127 {
		goto g4
	}
g5:
	kN = -2
g6:
	kO = kM - kN
	if kO != 0 {
		g0 = kO
		goto aN
	}
	kP = 1
	kQ = 2
	kR = kL - kP
	if kQ <= kR {
		gY = gY + kP
		gZ = gZ + kQ
		kL = kR
		goto g0
	}
	goto gG
g1:
	rZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d1)>>3)&536870908)+uint32(_consts[60])))
	if int32(uint32(rZ)>>(uint(d1)%32))&1 != 0 {
		kM = d1
		goto g3
	}
	goto g2
g4:
	r0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d2)>>3)&8188)+uint32(_consts[60])))
	if int32(uint32(r0)>>(uint(d2)%32))&1 != 0 {
		kN = d2
		goto g6
	}
	goto g5
gH:
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	r1 = Fn1018(m, cO)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, _consts[53]))
	r2 = *(*int32)(unsafe.Add(a, uint32(as)))
	ch = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if r2 == ch {
		goto g7
	}
g8:
	m.StepsLeft = b - 1
	cP = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if cP != 0 {
		goto g9
	}
ha:
	kY = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = kY + 1
	r6 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(r6+kY<<2))) = cP
	cj = cP
aQ:
	if bG != 0 {
		goto aR
	}
	kZ = 58
	m.StepsLeft = b - 1
	k0 = Fn1014(m, cO, kZ)
	a = m.M
	b = m.StepsLeft
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(k0))))
	if r7 == kZ {
		goto hb
	}
	k1 = 0
hc:
	if k1 == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cO
	m.StepsLeft = b - 1
	ck = Fn1018(m, cO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ck
	at = *(*int32)(unsafe.Add(a, _consts[50]))
	k2 = 0
	cl = *(*int32)(unsafe.Add(a, uint32(at)+8))
	r8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if cl == r8 {
		goto hd
	}
he:
	m.StepsLeft = b - 1
	cn = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if cn == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	hF = *(*int64)(unsafe.Add(a, uint32(c+76)))
	if uint64(hF) < 4294967296 {
		goto ab
	}
	d3 = base.I32_wrap_i64(int64(uint64(hF) >> 32))
	k8 = d3 + 1
	if k8 == 0 {
		goto hf
	}
	m.StepsLeft = b - 1
	g3 = Fn1061(m, k8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cn))) = g3
	if g3 == 0 {
		goto ab
	}
	g4 = g3
hg:
	if d3 != 0 {
		goto hh
	}
hi:
	sc = 0
	*(*uint8)(unsafe.Add(a, uint32(g4+d3))) = uint8(sc)
ab:
	la = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = la + 1
	sd = *(*int32)(unsafe.Add(a, uint32(at)+4))
	*(*int32)(unsafe.Add(a, uint32(sd+la<<2))) = cn
	cQ = cn
aS:
	if cQ == 0 {
		goto aP
	}
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if cR == 0 {
		goto aP
	}
	if ck != 0 {
		goto hj
	}
	g5 = cR
hk:
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = ck
	if g5 != 0 {
		goto hl
	}
	ll = 8637602
hm:
	*(*int32)(unsafe.Add(a, uint32(cj))) = ll
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = cj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cj
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = i
	m.StepsLeft = b - 1
	Fn8594(m, c+76, D, c+36, c+32, 3, c+72)
	a = m.M
	b = m.StepsLeft
	goto gI
g7:
	kS = 0
	if ch == 8 {
		goto hn
	}
	ci = ch << 1
ho:
	if ci <= 0 {
		cj = kS
		goto aQ
	}
	kT = ci << 2
	if kT == 0 {
		goto hp
	}
	m.StepsLeft = b - 1
	kU = Fn1061(m, kT)
	a = m.M
	b = m.StepsLeft
	if kU == 0 {
		cj = kS
		goto aQ
	}
	g1 = kU
hq:
	if ch <= 0 {
		goto aT
	}
	if uint32(ch) < uint32(ci) {
		goto hr
	}
	kV = ci
hs:
	kW = kV << 2
	if kW == 0 {
		goto aT
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	base.MemoryCopy(m, g1, r3, kW)
aT:
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+12)))
	if r4 == 0 {
		goto aU
	}
	kX = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if kX == 25542640 {
		goto aU
	}
	m.StepsLeft = b - 1
	Fn1062(m, kX)
	a = m.M
	b = m.StepsLeft
aU:
	r5 = 1
	*(*uint8)(unsafe.Add(a, uint32(as)+12)) = uint8(r5)
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = g1
	goto g8
hn:
	ci = 32
	goto ho
hp:
	g1 = 25542640
	goto hq
hr:
	kV = ch
	goto hs
g9:
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = r1
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO
	goto ha
hb:
	k1 = k0
	goto hc
hd:
	if cl == 8 {
		goto ht
	}
	cm = cl << 1
hu:
	if cm <= 0 {
		cQ = k2
		goto aS
	}
	k3 = cm << 2
	if k3 == 0 {
		goto hv
	}
	m.StepsLeft = b - 1
	k4 = Fn1061(m, k3)
	a = m.M
	b = m.StepsLeft
	if k4 == 0 {
		cQ = k2
		goto aS
	}
	g2 = k4
hw:
	if cl <= 0 {
		goto aV
	}
	if uint32(cl) < uint32(cm) {
		goto hx
	}
	k5 = cm
hy:
	k6 = k5 << 2
	if k6 == 0 {
		goto aV
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	base.MemoryCopy(m, g2, r9, k6)
aV:
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(at)+12)))
	if sa == 0 {
		goto aW
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if k7 == 25542640 {
		goto aW
	}
	m.StepsLeft = b - 1
	Fn1062(m, k7)
	a = m.M
	b = m.StepsLeft
aW:
	sb = 1
	*(*uint8)(unsafe.Add(a, uint32(at)+12)) = uint8(sb)
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = g2
	goto he
ht:
	cm = 32
	goto hu
hv:
	g2 = 25542640
	goto hw
hx:
	k5 = cl
	goto hy
hf:
	k9 = 25542640
	*(*int32)(unsafe.Add(a, uint32(cn))) = k9
	g4 = k9
	goto hg
hh:
	base.MemoryCopy(m, g4, base.I32_wrap_i64(hF), d3)
	goto hi
hj:
	lb = ck & 3
	if lb != 0 {
		goto hz
	}
	lg = cR
hA:
	if 4 <= uint32(ck) {
		goto hB
	}
hC:
	so = *(*int32)(unsafe.Add(a, uint32(cQ)))
	g5 = so
	goto hk
hz:
	d4 = cR
	lc = lb
hD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	se = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if se == 58 {
		goto hE
	}
hF:
	ld = 1
	le = d4 + ld
	lf = lc - ld
	if lf != 0 {
		d4 = le
		lc = lf
		goto hD
	}
	lg = le
	goto hA
hE:
	sf = 47
	*(*uint8)(unsafe.Add(a, uint32(d4))) = uint8(sf)
	goto hF
hB:
	bO = lg
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if sg == 58 {
		goto hH
	}
hI:
	lh = bO + 1
	si = int32(*(*uint8)(unsafe.Add(a, uint32(lh))))
	if si == 58 {
		goto hJ
	}
hK:
	li = bO + 2
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	if sk == 58 {
		goto hL
	}
hM:
	lj = bO + 3
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(lj))))
	if sm == 58 {
		goto hN
	}
hO:
	lk = bO + 4
	if lk != cR+ck {
		bO = lk
		goto hG
	}
	goto hC
hH:
	sh = 47
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(sh)
	goto hI
hJ:
	sj = 47
	*(*uint8)(unsafe.Add(a, uint32(lh))) = uint8(sj)
	goto hK
hL:
	sl = 47
	*(*uint8)(unsafe.Add(a, uint32(li))) = uint8(sl)
	goto hM
hN:
	sn = 47
	*(*uint8)(unsafe.Add(a, uint32(lj))) = uint8(sn)
	goto hO
hl:
	ll = g5
	goto hm
gK:
	eo = lm
hP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sr = *(*int32)(unsafe.Add(a, uint32(eo)+64))
	*(*int32)(unsafe.Add(a, uint32(eo)+64)) = sr - 1
	ln = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if ln != 0 {
		eo = ln
		goto hP
	}
	goto gL
gM:
	m.StepsLeft = b - 1
	Fn1062(m, g9)
	a = m.M
	b = m.StepsLeft
	goto gN
gO:
	m.StepsLeft = b - 1
	Fn1062(m, ep)
	a = m.M
	b = m.StepsLeft
	goto gP
fk:
	*(*int32)(unsafe.Add(a, uint32(bP))) = 1
	w = aK
	goto c
fl:
	*(*int32)(unsafe.Add(a, uint32(bP))) = 8
	w = aK
	goto c
hQ:
	sD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ly = 12
	m.StepsLeft = b - 1
	sE = Fn8892(m, sD+20, hb, eG, dc+ly)
	a = m.M
	b = m.StepsLeft
	sF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	sG = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	sH = *(*int32)(unsafe.Add(a, uint32(n)+104))
	sI = *(*int32)(unsafe.Add(a, uint32(n+ly)))
	sJ = *(*int32)(unsafe.Add(a, uint32(n+16)))
	m.StepsLeft = b - 1
	sK = Fn8846(m, sF, sE, sG, sH, sI, sJ, 0, aK, bP)
	a = m.M
	b = m.StepsLeft
	w = sK
	goto c
fm:
	if hc&52 != 0 {
		goto hQ
	}
	if hc&768 == 0 {
		w = aK
		goto c
	}
	lw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	sy = Fn8894(m, lw+20, hb, eG)
	a = m.M
	b = m.StepsLeft
	lx = 0
	sz = *(*int32)(unsafe.Add(a, uint32(n+12)))
	sA = *(*int32)(unsafe.Add(a, uint32(n+16)))
	m.StepsLeft = b - 1
	sB = Fn8846(m, lw, sy, lx, eG, sz, sA, lx, aK, bP)
	a = m.M
	b = m.StepsLeft
	w = sB
	goto c
fn:
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = 1
	L = w
	eO = ha
	goto X
hR:
	sS = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+4)))
	sT = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	bQ = sS | sT<<16
	bR = aj + 6
	goto v
fo:
	hd = dd & 268435455
	lz = *(*int32)(unsafe.Add(a, uint32(eH)+48))
	if hd < lz {
		goto hS
	}
	sN = *(*int32)(unsafe.Add(a, uint32(eH)+28))
	aj = sN + (hd-lz)<<1
hT:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if cp&64512 != 56320 {
		goto hU
	}
	if uint32(cp) <= 57326 {
		goto hV
	}
	if 57342 < uint32(cp) {
		goto hR
	}
	sP = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	bQ = sP | cp<<16 + 537985024
	bR = aj + 4
	goto v
hS:
	sM = *(*int32)(unsafe.Add(a, uint32(eH)+44))
	aj = sM + hd<<1
	goto hT
hU:
	if cp != 0 {
		goto hW
	}
	lB = aj
hX:
	bQ = (lB - aj) >> 1
	bR = aj
	goto v
hW:
	lA = aj
hY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = lA + 2
	sO = int32(*(*uint16)(unsafe.Add(a, uint32(he))))
	if sO != 0 {
		lA = he
		goto hY
	}
	lB = he
	goto hX
hV:
	bQ = cp & 1023
	bR = aj + 2
	goto v
fp:
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = 17
	L = w
	eO = ha
	goto X
fq:
	sQ = *(*int32)(unsafe.Add(a, uint32(eH)+24))
	hf = sQ + dd<<2
	goto fr
fs:
	m.StepsLeft = b - 1
	sU = Fn1018(m, hg)
	a = m.M
	b = m.StepsLeft
	eJ = sU
	goto ft
fu:
	hi = eI
hZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lD = hi + 2
	sV = int32(*(*uint16)(unsafe.Add(a, uint32(bR+hi))))
	if sV != 0 {
		hi = lD
		goto hZ
	}
	eK = (lD - 2) >> 1
	goto fv
fw:
	hj = eJ
	goto fx
fy:
	hk = hg
	hl = bR
	lE = hj + 1
h0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = int32(*(*int8)(unsafe.Add(a, uint32(hk))))
	if 0 <= eL {
		goto h1
	}
h2:
	lF = -1
h3:
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(hl))))
	if uint32(eM) <= 127 {
		goto h4
	}
h5:
	lG = -2
h6:
	lH = lF - lG
	if lH != 0 {
		hm = lH
		goto aH
	}
	lI = 1
	lJ = 2
	lK = lE - lI
	if lJ <= lK {
		hk = hk + lI
		hl = hl + lJ
		lE = lK
		goto h0
	}
	goto fz
h1:
	sW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eL)>>3)&536870908)+uint32(_consts[60])))
	if int32(uint32(sW)>>(uint(eL)%32))&1 != 0 {
		lF = eL
		goto h3
	}
	goto h2
h4:
	sX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eM)>>3)&8188)+uint32(_consts[60])))
	if int32(uint32(sX)>>(uint(eM)%32))&1 != 0 {
		lG = eM
		goto h6
	}
	goto h5
fA:
	lL = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	sY = Fn1018(m, lL)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, _consts[53]))
	sZ = *(*int32)(unsafe.Add(a, uint32(av)))
	cq = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if sZ == cq {
		goto h7
	}
h8:
	m.StepsLeft = b - 1
	de = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if de != 0 {
		goto h9
	}
ia:
	lS = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = lS + 1
	s3 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(s3+lS<<2))) = de
	eN = de
aX:
	*(*int32)(unsafe.Add(a, uint32(o)+220)) = eN
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = eN
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = da
	*(*int32)(unsafe.Add(a, uint32(o)+216)) = da
	m.StepsLeft = b - 1
	Fn8594(m, o+76, db, o+28, o+24, 3, o+72)
	a = m.M
	b = m.StepsLeft
	goto fB
h7:
	lM = 0
	if cq == 8 {
		goto ib
	}
	cr = cq << 1
ic:
	if cr <= 0 {
		eN = lM
		goto aX
	}
	lN = cr << 2
	if lN == 0 {
		goto id
	}
	m.StepsLeft = b - 1
	lO = Fn1061(m, lN)
	a = m.M
	b = m.StepsLeft
	if lO == 0 {
		eN = lM
		goto aX
	}
	hn = lO
ie:
	if cq <= 0 {
		goto aY
	}
	if uint32(cq) < uint32(cr) {
		goto ig
	}
	lP = cr
ih:
	lQ = lP << 2
	if lQ == 0 {
		goto aY
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	base.MemoryCopy(m, hn, s0, lQ)
aY:
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+12)))
	if s1 == 0 {
		goto aZ
	}
	lR = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if lR == 25542640 {
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn1062(m, lR)
	a = m.M
	b = m.StepsLeft
aZ:
	s2 = 1
	*(*uint8)(unsafe.Add(a, uint32(av)+12)) = uint8(s2)
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = hn
	goto h8
ib:
	cr = 32
	goto ic
id:
	hn = 25542640
	goto ie
ig:
	lP = cq
	goto ih
h9:
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = sY
	*(*int32)(unsafe.Add(a, uint32(de))) = lL
	goto ia
fC:
	eP = lT
ii:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(eP)+64))
	*(*int32)(unsafe.Add(a, uint32(eP)+64)) = s6 - 1
	lU = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	if lU != 0 {
		eP = lU
		goto ii
	}
	goto fD
fE:
	m.StepsLeft = b - 1
	Fn1062(m, hr)
	a = m.M
	b = m.StepsLeft
	goto fF
fG:
	m.StepsLeft = b - 1
	Fn1062(m, eQ)
	a = m.M
	b = m.StepsLeft
	goto fH
b5:
	e6 = l5
ij:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tl = *(*int32)(unsafe.Add(a, uint32(e6)+64))
	*(*int32)(unsafe.Add(a, uint32(e6)+64)) = tl - 1
	l6 = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	if l6 != 0 {
		e6 = l6
		goto ij
	}
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn1062(m, ht)
	a = m.M
	b = m.StepsLeft
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn1062(m, e7)
	a = m.M
	b = m.StepsLeft
	goto ca
cb:
	if ct == 8 {
		goto ik
	}
	cu = ct << 1
il:
	if cu <= 0 {
		x = ma
		goto ao
	}
	mb = cu << 2
	if mb == 0 {
		goto im
	}
	m.StepsLeft = b - 1
	mc = Fn1061(m, mb)
	a = m.M
	b = m.StepsLeft
	if mc == 0 {
		x = ma
		goto ao
	}
	hu = mc
in:
	if ct <= 0 {
		goto a0
	}
	if uint32(ct) < uint32(cu) {
		goto io
	}
	md = cu
ip:
	me = md << 2
	if me == 0 {
		goto a0
	}
	tq = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	base.MemoryCopy(m, hu, tq, me)
a0:
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+12)))
	if tr == 0 {
		goto a1
	}
	mf = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if mf == 25542640 {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn1062(m, mf)
	a = m.M
	b = m.StepsLeft
a1:
	ts = 1
	*(*uint8)(unsafe.Add(a, uint32(ax)+12)) = uint8(ts)
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = hu
	goto cc
ik:
	cu = 32
	goto il
im:
	hu = 25542640
	goto in
io:
	md = ct
	goto ip
cd:
	hG = 0
	*(*int64)(unsafe.Add(a, uint32(cv)+16)) = hG
	*(*int64)(unsafe.Add(a, uint32(cv)+8)) = hG
	*(*int64)(unsafe.Add(a, uint32(cv))) = hG
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = 7
	bv = j
	N = bS
	O = bT
	P = bU
	dh = bV
	di = bW
	dj = bX
	dk = bY
	dl = bZ
	dm = b1
	e8 = cs
	goto z
cg:
	m.StepsLeft = b - 1
	Fn8591(m, mh)
	a = m.M
	b = m.StepsLeft
	goto ch
ci:
	mk = 8
	ml = x + mk
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ml
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	tx = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = ml
	*(*int32)(unsafe.Add(a, uint32(j)+220)) = x
	m.StepsLeft = b - 1
	Fn8594(m, mi, tx, j+12, j+mk, 3, mj)
	a = m.M
	b = m.StepsLeft
	goto cj
ck:
	e9 = mm
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tz = *(*int32)(unsafe.Add(a, uint32(e9)+64))
	*(*int32)(unsafe.Add(a, uint32(e9)+64)) = tz - 1
	mn = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	if mn != 0 {
		e9 = mn
		goto iq
	}
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn1062(m, hv)
	a = m.M
	b = m.StepsLeft
	goto cn
co:
	m.StepsLeft = b - 1
	Fn1062(m, fa)
	a = m.M
	b = m.StepsLeft
	goto cp
cq:
	fb = mr
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tC = *(*int32)(unsafe.Add(a, uint32(fb)+64))
	*(*int32)(unsafe.Add(a, uint32(fb)+64)) = tC - 1
	ms = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	if ms != 0 {
		fb = ms
		goto ir
	}
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn1062(m, hw)
	a = m.M
	b = m.StepsLeft
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn1062(m, fc)
	a = m.M
	b = m.StepsLeft
	goto cv
cw:
	fd = mw
is:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tF = *(*int32)(unsafe.Add(a, uint32(fd)+64))
	*(*int32)(unsafe.Add(a, uint32(fd)+64)) = tF - 1
	mx = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	if mx != 0 {
		fd = mx
		goto is
	}
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn1062(m, hx)
	a = m.M
	b = m.StepsLeft
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn1062(m, fe)
	a = m.M
	b = m.StepsLeft
	goto cB
cC:
	fg = mH
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(fg)+64))
	*(*int32)(unsafe.Add(a, uint32(fg)+64)) = tQ - 1
	mI = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	if mI != 0 {
		fg = mI
		goto it
	}
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn1062(m, hy)
	a = m.M
	b = m.StepsLeft
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn1062(m, fh)
	a = m.M
	b = m.StepsLeft
	goto cH
cI:
	fi = mM
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tT = *(*int32)(unsafe.Add(a, uint32(fi)+64))
	*(*int32)(unsafe.Add(a, uint32(fi)+64)) = tT - 1
	mN = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	if mN != 0 {
		fi = mN
		goto iu
	}
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn1062(m, hz)
	a = m.M
	b = m.StepsLeft
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn1062(m, fj)
	a = m.M
	b = m.StepsLeft
	goto cN
cO:
	fk = mR
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tW = *(*int32)(unsafe.Add(a, uint32(fk)+64))
	*(*int32)(unsafe.Add(a, uint32(fk)+64)) = tW - 1
	mS = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	if mS != 0 {
		fk = mS
		goto iv
	}
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn1062(m, hA)
	a = m.M
	b = m.StepsLeft
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn1062(m, fl)
	a = m.M
	b = m.StepsLeft
	goto cT
cU:
	fm = mW
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(fm)+64))
	*(*int32)(unsafe.Add(a, uint32(fm)+64)) = tZ - 1
	mX = *(*int32)(unsafe.Add(a, uint32(fm)+8))
	if mX != 0 {
		fm = mX
		goto iw
	}
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn1062(m, hB)
	a = m.M
	b = m.StepsLeft
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn1062(m, fn)
	a = m.M
	b = m.StepsLeft
	goto cZ
c0:
	fo = m1
ix:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(fo)+64))
	*(*int32)(unsafe.Add(a, uint32(fo)+64)) = t2 - 1
	m2 = *(*int32)(unsafe.Add(a, uint32(fo)+8))
	if m2 != 0 {
		fo = m2
		goto ix
	}
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn1062(m, hC)
	a = m.M
	b = m.StepsLeft
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn1062(m, fp)
	a = m.M
	b = m.StepsLeft
	goto c5
c6:
	fq = m6
iy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(fq)+64))
	*(*int32)(unsafe.Add(a, uint32(fq)+64)) = t5 - 1
	m7 = *(*int32)(unsafe.Add(a, uint32(fq)+8))
	if m7 != 0 {
		fq = m7
		goto iy
	}
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn1062(m, hD)
	a = m.M
	b = m.StepsLeft
	goto c9
da:
	m.StepsLeft = b - 1
	Fn1062(m, fr)
	a = m.M
	b = m.StepsLeft
	goto db
}
func Fn10474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var jM, c, dH, dI, dJ, a1, dK, dL, l, p, jN, jO, bO, jP, V, jQ int32
	var jR, bP, dM, jS, jT, bQ, bR, jU, jV, dN, jW, jX, dO, jY, dP, dQ int32
	var dR, dS, a2, jZ, j0, dT, bS, dU, j1, dV, j2, I, j3, j4, j5, j6 int32
	var j7, j8, bT, bU, a3, aK, k, g, dW, j9, dX, ka, kb, kc, dY, dZ int32
	var d0, d1, d2, d3, kd, ke, kf, kg, kh, d4, d5, ki, kj, kk, kl, d6 int32
	var d, bV, d7, d8, d9, ea, n, aL, km, kn, a4, bW, eb, bX, bY, bZ int32
	var a5, ec, b0, b1, b2, ed, b3, b4, b5, a6, ee, b6, b7, W, ko, kp int32
	var a7, kq, b8, X, kr, ef, eg, eh, ks, kt, ku, a8, kv, b9, Y, kw int32
	var ei, ej, ek, kx, ky, kz, a9, kA, ca, Z, kB, el, em, en, kC, ba int32
	var eo, ep, eq, cb, bb, kD, cc, aa, kE, er, es, et, kF, eu, bc, aM int32
	var ev, kG, O, ew, ex, ey, ez, aN, kH, cd, ce, kI, aO, eA, bd, cf int32
	var cg, kJ, eB, eC, eD, ch, ci, eE, kK, kL, eF, eG, eH, P, eI, cj int32
	var eJ, eK, kM, kN, eL, kO, kP, eM, eN, eO, kQ, eP, kR, kS, kT, kU int32
	var kV, kW, eQ, eR, eS, eT, ab, eU, kX, kY, eV, kZ, eW, eX, eY, eZ int32
	var k0, e0, k1, k2, e1, k3, k4, k5, e2, k6, Q, ac, h, e3, e4, e5 int32
	var k7, k8, k9, G, J, ad, e6, la, lb, ck, lc, v, be, ld, cl, ae int32
	var le, e7, e8, e9, lf, lg, fa, fb, cm, lh, li, lj, fc, lk, fd, ll int32
	var fe, ff, lm, ln, cn, lo, w, bf, lp, co, af, lq, fg, fh, fi, lr int32
	var ls, fj, fk, cp, lt, lu, lv, fl, lw, fm, lx, fn, ag, fo, ly, lz int32
	var cq, lA, x, bg, lB, cr, ah, lC, fp, fq, fr, lD, lE, fs, ft, cs int32
	var lF, lG, lH, fu, lI, fv, lJ, fw, fx, lK, lL, ct, lM, y, bh, lN int32
	var cu, ai, lO, fy, fz, fA, lP, lQ, fB, fC, cv, lR, lS, lT, fD, lU int32
	var fE, lV, fF, aj, fG, lW, lX, cw, lY, z, bi, lZ, cx, ak, l8, fH int32
	var fI, fJ, l9, ma, fK, fL, cy, mb, mc, md, fM, me, fN, mf, fO, fP int32
	var mg, mh, cz, mi, A, bj, mj, cA, al, mk, fQ, fR, fS, ml, mm, fT int32
	var fU, cB, mn, mo, mp, fV, mq, fW, mr, fX, ms, aP, mt, mu, cC, mv int32
	var B, cD, mw, cE, am, mx, fY, fZ, f0, my, mz, f1, f2, cF, mA, mB int32
	var mC, f3, mD, f4, mE, f5, mF, mG, f6, mH, f7, mI, f8, cG, mJ, mK int32
	var mL, bk, f9, cH, mM, mN, ga, cI, mO, mP, gb, s, aQ, K, mQ, mR int32
	var bl, mS, cJ, an, mT, gc, gd, ge, mU, mV, mW, bm, mX, cK, ao, mY int32
	var gf, gg, gh, mZ, m0, m1, bn, m2, cL, ap, m3, gi, gj, gk, m4, m5 int32
	var m6, bo, m7, cM, aq, m8, gl, gm, gn, m9, ar, t, na, L, nb, nc int32
	var bp, nd, cN, as, ne, gp, gq, gr, nf, ng, nh, bq, ni, cO, at, nj int32
	var gs, gt, gu, nk, nl, nm, br, nn, cP, au, no, gv, gw, gx, np, nq int32
	var nr, bs, ns, cQ, av, nt, gy, gz, gA, nu, bt, aw, nv, nw, bu, nx int32
	var cR, ax, ny, gB, gC, gD, nz, nA, nB, bv, nC, cS, ay, nD, gE, gF int32
	var gG, nE, nF, nG, bw, nH, cT, az, nI, gH, gI, gJ, nJ, nK, nL, aA int32
	var nM, bx, aB, nN, gK, gL, gM, nO, nP, gN, gO, nQ, gP, nR, gQ, nS int32
	var gR, gS, cU, gT, nT, nU, nV, gU, gV, nW, i, nX, nY, nZ, gW, gX int32
	var n0, n1, gY, gZ, g0, cV, n2, n3, n4, by, n5, f, n6, g1, n7, n8 int32
	var n9, oa, ob, g2, oc, od, oe, of, og, oh, oi, oj, ok, ol, om, on int32
	var oo, op, oq, or, os, g3, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC int32
	var oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS int32
	var oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, g4 int32
	var R, o8, g5, o9, cW, pa, g6, g7, g8, g9, cX, pb, ha, aR, cY, hb int32
	var cZ, c0, c1, bz, hc, c2, c3, hd, bA, he, hf, pc, c4, hg, pd, aS int32
	var c5, pe, S, pf, hh, hi, pg, c6, ph, hj, hk, hl, hm, c7, pi, hn int32
	var aT, c8, ho, c9, da, db, bB, hp, dc, dd, de, hq, pj, df, hr, pk int32
	var aU, pl, hs, pm, dg, ht, bC, pn, hu, po, hv, pp, hw, pq, hx, pr int32
	var ps, pt, dh, aC, pu, hy, hz, hA, pv, aV, D, hB, pw, px, bD, py int32
	var di, aD, pz, hC, hD, hE, pA, hF, pB, pC, bE, pD, dj, aE, pE, hG int32
	var hH, hI, pF, hJ, pG, pH, bF, pI, dk, aF, pJ, hK, hL, hM, pK, aW int32
	var E, hN, pL, pM, bG, pN, dl, aG, pO, hO, hP, hQ, pP, hR, pQ, pR int32
	var bH, pS, dm, aH, pT, hS, hT, hU, pU, hV, pV, pW, bI, pX, dn, aI int32
	var pY, hW, hX, hY, pZ, hZ, p0, p1, h0, h1, p2, h2, h3, h4, h5, h6 int32
	var do, p3, p4, dp, dq, p5, p6, h7, h8, h9, bJ, dr, ds, p7, p8, p9 int32
	var qa, ia, ib, ic, id, dt, ie, ig, qb, qc, ih, qd, qe, du, qf, qg int32
	var N, qh, ii, ij, qi, qj, ik, qk, il, im, in, io, ql, ip, qm, qn int32
	var iq, qo, qp, qq, ir, qr, qs, is, it, qt, qu, iu, qv, iv, iw, ix int32
	var iy, qw, iz, qx, qy, iA, qz, qA, qB, iB, qC, qD, C, iC, iD, qE int32
	var iE, aJ, iF, dv, qF, iG, aX, qG, iH, iI, qH, iJ, bK, dw, iK, iL int32
	var iM, iN, qI, iO, aY, qJ, dx, dy, iP, qK, qL, dz, qM, iQ, iR, iS int32
	var iT, qN, iU, qO, qP, dA, iV, qQ, qR, qS, qT, F, u, qU, iW, qV int32
	var qW, qX, iX, iY, iZ, qY, i0, qZ, q0, q1, q2, q3, q4, q5, T, q6 int32
	var i1, q7, q8, q9, i2, i3, i4, ra, i5, rb, rc, rd, re, rf, rg, rh int32
	var i6, i7, ri, i8, rj, dB, i9, bL, rk, ja, rl, jb, rm, jc, rn, jd int32
	var ro, rp, je, jf, q, r, o, dC, rq, rr, aZ, U, rs, jg, dD, rt int32
	var dE, ru, rv, jh, bM, H, ji, dF, rw, jj, a0, rx, jk, jl, ry, jm int32
	var bN, dG, jn, jo, jp, jq, rz, jr, rA, rB, js, rC, jt, rD, ju, jv int32
	var rE, rF, jw, rG, jx, rH, jy, jz, e, jA, jB, jC, jD, rI, jE, jF int32
	var rJ, rK int32
	var rL, jG, jH, jI, rM, jJ, jK, jL, rN, rO, rP, rQ, rR, rS, rT, rU int64
	var rV, rW, rX, rY int64
	var j float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jT, jY, jZ, ks, kx, kC, kF, lf, lh, lr, lt, lD, lF, lP, lR, l9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mb, ml, mn, my, mA, mU, mZ, m4, m9, nf, nk, np, nu, nz, nE, nJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nO, n7, oa, oc, od, og, oj, om, op, os, ov, oy, oB, oE, oH, oK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oN, oQ, oT, oW, oZ, o2, o5, o6, ps, pv, pA, pF, pK, pP, pU, pZ
	_, _, _ = qI, rp, rz
	jM = m.G0
	c = jM - 384
	m.G0 = c
	dH = 452
	if 5 < uint32(l3) {
		goto aw
	}
	dI = 460
ax:
	if l3 == 4 {
		goto ay
	}
	dJ = dI
az:
	if uint32(l3) < 4 {
		goto aA
	}
	a1 = dJ
aB:
	dK = l0 + 284
	dL = l0 + 80
	l = l2
	p = l4
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jN = base.AtomicLoad32_8u(m, int32(25957832), int32(0))
	if jN&1 != 0 {
		goto v
	}
	jO = 25957832
	bO = 0
	jP = m.G0
	V = jP - 32
	m.G0 = V
	jQ = base.AtomicLoad32_8u(m, jO, bO)
	if jQ == bO {
		goto aC
	}
	dN = bO
aD:
	m.G0 = V + 32
	if dN == 0 {
		goto v
	}
	jW = 2
	*(*uint16)(unsafe.Add(a, _consts[61])) = uint16(jW)
	jX = 25957768
	*(*int32)(unsafe.Add(a, _consts[62])) = 25837860
	dO = 0
	m.StepsLeft = b - 1
	jY = Fn8749(m, jX, 25904312, dO, 4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	dP = *(*int32)(unsafe.Add(a, _consts[63]))
	if dP == dO {
		goto aE
	}
	dR = dP
aF:
	dS = *(*int32)(unsafe.Add(a, _consts[64]))
	if dS == 32 {
		goto aG
	}
	dT = dR
	bS = dS
aH:
	*(*int32)(unsafe.Add(a, _consts[64])) = bS + 1
	dU = dT + bS<<2
	*(*int32)(unsafe.Add(a, uint32(dU+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(dU+4))) = 6295
aI:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	j1 = 25957832
	dV = 0
	j2 = m.G0
	I = j2 - 48
	m.G0 = I
	j3 = 1
	base.AtomicStore32_8(m, j1, dV, j3)
	m.StepsLeft = b - 1
	j4 = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if j4 == dV {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, I+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	dI = dH
	goto ax
ay:
	dJ = dH
	goto az
aA:
	a1 = 444
	goto aB
e:
	m.G0 = c + 384
	m.StepsLeft = b
	return
a:
	jA = p & 65535
	if uint32(jA) <= 127 {
		goto aK
	}
	jD = 38
aL:
	rI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jE = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if jE < 0 {
		goto aM
	}
	jF = jE >> 5
aN:
	rJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+8))
	m.StepsLeft = b - 1
	m.T0[rK].(func(*base.Module, int32, int32, int32, int32))(m, l5, jD, e, jF)
	a = m.M
	b = m.StepsLeft
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if rA&4 == 0 {
		goto w
	}
	rB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	js = rB - 4
	rC = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = rC - 1
	*(*int32)(unsafe.Add(a, uint32(js))) = jt
	if jt != 0 {
		goto w
	}
	rD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ju = rD - 4
	if ju == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, ju)
	a = m.M
	b = m.StepsLeft
w:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25837860
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if rE&4 == jv {
		goto x
	}
	rF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	jw = rF - 4
	rG = *(*int32)(unsafe.Add(a, uint32(jw)))
	jx = rG - 1
	*(*int32)(unsafe.Add(a, uint32(jw))) = jx
	if jx != 0 {
		goto x
	}
	rH = *(*int32)(unsafe.Add(a, uint32(c)+80))
	jy = rH - 4
	if jy == 25542640 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, jy)
	a = m.M
	b = m.StepsLeft
x:
	if g < jv {
		goto aO
	}
	jz = g >> 5
aP:
	e = jz
	goto a
aQ:
	dF = 0
	rw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	jj = base.I32_extend16_s(ji)
	if jj < dF {
		goto aR
	}
	a0 = jj >> 5
aS:
	if a0 != 0 {
		goto aT
	}
aU:
	if g < 0 {
		goto aV
	}
	jr = g >> 5
aW:
	e = jr
	goto a
v:
	bT = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < bT {
		goto e
	}
	bU = l & 65535
	if uint32(bU) <= 127 {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 3
	goto e
aZ:
	*(*int32)(unsafe.Add(a, uint32(V))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, V)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, V+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	jR = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if jR != 0 {
		goto a0
	}
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if bP&2 != 0 {
		goto a1
	}
	bR = bP
a2:
	if bR != 1 {
		goto a3
	}
a4:
	m.StepsLeft = b - 1
	jV = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if jV != 0 {
		goto aZ
	}
	dN = base.B2i32(bR != 1)
	goto aD
a1:
	dM = bP
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jS = dM | 4
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(jS)
	m.StepsLeft = b - 1
	jT = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if bQ&2 != 0 {
		dM = bQ
		goto a5
	}
	bR = bQ
	goto a2
a3:
	jU = 2
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(jU)
	goto a4
aE:
	dQ = 25948596
	*(*int32)(unsafe.Add(a, _consts[63])) = dQ
	dR = dQ
	goto aF
aG:
	m.StepsLeft = b - 1
	a2 = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		goto aI
	}
	jZ = 25948588
	j0 = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(a2))) = j0
	*(*int32)(unsafe.Add(a, _consts[63])) = a2
	dT = a2
	bS = 0
	goto aH
a6:
	*(*int32)(unsafe.Add(a, uint32(I))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, I)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, I+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	j5 = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	j6 = 1
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(j6)
	m.StepsLeft = b - 1
	j7 = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if j7 != 0 {
		goto a7
	}
	if j5&4 != 0 {
		goto a8
	}
a9:
	m.G0 = I + 48
	goto v
a8:
	m.StepsLeft = b - 1
	j8 = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if j8 != 0 {
		goto a6
	}
	goto a9
ba:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	dW = base.I32_extend8_s(aK) << 2
	if 34 < uint32(aK) {
		d = 0
		bV = bT
		goto I
	}
	if aK != 34 {
		goto bb
	}
	kj = *(*int32)(unsafe.Add(a, uint32(l6)))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+220))
	m.StepsLeft = b - 1
	kl = m.T0[kk].(func(*base.Module, int32, int32) int32)(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	d6 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < d6 {
		goto e
	}
	d = kl
	bV = d6
I:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if d7 != 0 {
		goto bc
	}
	ea = dL
bd:
	n = *(*int32)(unsafe.Add(a, uint32(ea)))
	if n == 0 {
		goto be
	}
	switch a3 {
	case 0:
		goto bf
	case 1, 18:
		goto bg
	case 2, 26:
		goto bh
	default:
	case 4:
		goto bi
	case 8:
		goto bj
	case 9:
		goto bk
	case 14:
		goto bl
	case 15:
		goto bm
	case 17, 23, 24, 29, 31, 32, 33:
		goto bn
	case 19:
		goto bo
	case 25:
		goto bp
	case 27:
		goto bq
	case 28:
		goto br
	case 30:
		goto bs
	case 35:
		goto bt
	case 36:
		goto bu
	case 37:
		goto bv
	}
	m.StepsLeft = b - 1
	Fn10477(m, l0, n, l1, d, l3, 10)
	a = m.M
	b = m.StepsLeft
	if g < 0 {
		goto bw
	}
	i6 = g >> 5
bx:
	e = i6
	goto a
aX:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[66]))))
	if a3 == 255 {
		goto by
	}
	aK = a3
bz:
	if aK != 38 {
		goto ba
	}
	if bU == 108 {
		goto e
	}
	goto aY
by:
	aK = 38
	goto bz
bb:
	j9 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[67])))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if dX&1 == 0 {
		goto bA
	}
	d2 = dX
	d3 = bT
bB:
	if d2&2 == 0 {
		goto bC
	}
	d5 = d3
bD:
	ki = *(*int32)(unsafe.Add(a, uint32(l6+4+j9<<2)))
	d = ki
	bV = d5
	goto I
bA:
	ka = *(*int32)(unsafe.Add(a, uint32(l6)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+124))
	m.StepsLeft = b - 1
	m.T0[kb].(func(*base.Module, int32, int32))(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	kc = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < kc {
		goto e
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if dY&20 == 4 {
		goto bE
	}
	dZ = -12
bF:
	d0 = dZ&dY | 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(d0)
	d1 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < d1 {
		goto e
	}
	d2 = d0
	d3 = d1
	goto bB
bE:
	dZ = -10
	goto bF
bC:
	kd = *(*int32)(unsafe.Add(a, uint32(l6)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+128))
	m.StepsLeft = b - 1
	m.T0[ke].(func(*base.Module, int32, int32))(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	kf = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < kf {
		goto e
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	kh = kg | 6
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(kh)
	d4 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < d4 {
		goto e
	}
	d5 = d4
	goto bD
bc:
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+dW)))
	if d8 != 0 {
		goto bG
	}
	d9 = dL
bH:
	ea = d9
	goto bd
bG:
	d9 = d8 + 16
	goto bH
be:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 5
	goto e
d:
	dC = 0
	if base.B2i32(r == dC)|(o|base.B2i32(q == dC)) == dC {
		goto bI
	}
	if base.B2i32(o == 12)&q&r == 0 {
		goto J
	}
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+1)))
	if rr != 0 {
		U = 1
		goto K
	}
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+o<<2+4)))
	if 11 < uint32(aZ) {
		U = aZ
		goto K
	}
	if int32(1)<<(uint(aZ)%32)&3073 != 0 {
		dE = aZ
		goto L
	}
	U = aZ
K:
	rs = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	jg = *(*int32)(unsafe.Add(a, uint32(rs+a1)))
	if jg == 0 {
		dE = U
		goto L
	}
	dD = jg + U<<6
	if 1 < uint32(U) {
		bM = U
		H = dD
		goto y
	}
	rt = int32(*(*uint16)(unsafe.Add(a, uint32(dD)+4)))
	if rt&1 != 0 {
		goto z
	}
	bM = U
	H = dD
y:
	if bM&-2 == 10 {
		l = dy
		p = dx
		goto c
	}
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	if ji&1 != 0 {
		l = dy
		p = dx
		goto c
	}
	goto aQ
M:
	jf = 1
	q = jf
	r = jf
	o = je
	goto d
bJ:
	ri = 25904322
	i8 = 0
	rj = int32(*(*uint16)(unsafe.Add(a, _consts[68])))
	if rj == i8 {
		goto A
	}
	dB = 25904324
	i9 = i8
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = i9 + 1
	rk = int32(*(*uint16)(unsafe.Add(a, uint32(dB))))
	if rk != 0 {
		dB = dB + 2
		i9 = bL
		goto bK
	}
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if base.B2i32(bL == 0)|ja&17 != 0 {
		goto A
	}
	if bL < 0 {
		goto bL
	}
	m.StepsLeft = b - 1
	rp = Fn8749(m, l1, ri, 0, bL)
	a = m.M
	b = m.StepsLeft
A:
	goto s
bM:
	if g < 0 {
		goto bN
	}
	i7 = g >> 5
bO:
	e = i7
	goto a
bu:
	m.StepsLeft = b - 1
	aY = Fn10509(m, dK, l7)
	a = m.M
	b = m.StepsLeft
	qJ = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < qJ {
		goto bM
	}
	dx = 66
	dy = 97
	if aY == 0 {
		l = dy
		p = dx
		goto c
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if iP&1 == 0 {
		goto bP
	}
	iU = iP
bQ:
	if iU&2 == 0 {
		goto bR
	}
bS:
	F = *(*int32)(unsafe.Add(a, uint32(l6)+48))
	u = 1
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if qU != 0 {
		goto bT
	}
	T = u
bU:
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+337)))
	if q6 == 0 {
		q = T
		r = u
		o = F
		goto d
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if i1&1 != 0 {
		i5 = i1
		goto N
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+124))
	m.StepsLeft = b - 1
	m.T0[q8].(func(*base.Module, int32, int32))(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	q9 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < q9 {
		q = T
		r = u
		o = F
		goto d
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if i2&20 == 4 {
		goto bV
	}
	i3 = -12
bW:
	i4 = i3&i2 | 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(i4)
	ra = *(*int32)(unsafe.Add(a, uint32(l7)))
	if ra <= 0 {
		i5 = i4
		goto N
	}
	q = T
	r = u
	o = F
	goto d
bt:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if hZ&1 == 0 {
		goto bX
	}
	h6 = bV
	do = hZ
bY:
	if do&2 == 0 {
		goto bZ
	}
	h9 = 97
	bJ = 98
	dr = h6
	ds = do
b0:
	p7 = *(*int32)(unsafe.Add(a, uint32(l6)+48))
	if p7 != 12 {
		l = h9
		p = bJ
		goto c
	}
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if p8 == 0 {
		N = dr
		goto h
	}
	if ds&1 == 0 {
		goto b1
	}
	ie = dr
	ig = ds
b2:
	if ig&2 == 0 {
		goto b3
	}
	qg = *(*int32)(unsafe.Add(a, uint32(l6)+52))
	if qg != 0 {
		l = 97
		p = bJ
		goto c
	}
	N = ie
h:
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+337)))
	if qh != 0 {
		goto b4
	}
	is = 0
	if is < N {
		C = is
		goto f
	}
b5:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if it&1 == 0 {
		goto b6
	}
	iz = it
b7:
	if iz&2 == 0 {
		goto b8
	}
b9:
	qD = *(*int32)(unsafe.Add(a, uint32(l6)+40))
	C = qD
f:
	iC = 98
	iD = 97
	qE = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	iE = *(*int32)(unsafe.Add(a, uint32(qE+a1)))
	if iE == 0 {
		l = iD
		p = iC
		goto c
	}
	aJ = iE + C<<6
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+4)))
	if iF&1 != 0 {
		l = iD
		p = iC
		goto c
	}
	dv = 0
	qF = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	iG = base.I32_extend16_s(iF)
	if iG < dv {
		goto ca
	}
	aX = iG >> 5
cb:
	if aX != 0 {
		goto cc
	}
cd:
	if g < 0 {
		goto ce
	}
	iO = g >> 5
cf:
	e = iO
	goto a
br:
	if g < 0 {
		goto cg
	}
	aW = g >> 5
ch:
	E = base.I32_div_s(d, int32(3))
	if 5 <= uint32(l3) {
		goto ci
	}
	switch l3 - 3 {
	case 0:
		goto cj
	case 1:
		goto ck
	default:
	}
	m.StepsLeft = b - 1
	Fn10477(m, l0, n, l1, E+1, l3, 10)
	a = m.M
	b = m.StepsLeft
	e = aW
	goto a
bq:
	if g < 0 {
		goto cl
	}
	aV = g >> 5
cm:
	D = base.I32_div_s(d, int32(3))
	if 5 <= uint32(l3) {
		goto cn
	}
	switch l3 - 3 {
	case 0:
		goto co
	case 1:
		goto cp
	default:
	}
	m.StepsLeft = b - 1
	Fn10477(m, l0, n, l1, D+1, l3, 10)
	a = m.M
	b = m.StepsLeft
	e = aV
	goto a
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25837860
	gU = 128
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gU
	gV = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(gV)
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c + gU
	i = *(*int32)(unsafe.Add(a, uint32(l6)+136))
	if nW&1 == gV {
		goto cq
	}
cr:
	j = *(*float64)(unsafe.Add(a, uint32(l6)+128))
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if gY == 0 {
		goto cs
	}
	f = gY
ct:
	switch a3 - 17 {
	case 0:
		goto cu
	default:
	case 6:
		goto cv
	case 7:
		goto cw
	case 12:
		goto cx
	case 14:
		goto cy
	case 15:
		goto cz
	case 16:
		goto cA
	}
O:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	if g < 0 {
		goto cB
	}
	cU = g >> 5
cC:
	if d == 0 {
		goto cD
	}
	m.StepsLeft = b - 1
	Fn10477(m, l0, n, l1, d, l3, 10)
	a = m.M
	b = m.StepsLeft
	e = cU
	goto a
bv:
	nK = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(nK)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25837860
	nL = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	m.StepsLeft = b - 1
	aA = Fn8750(m, c+128, nL+164, 1)
	a = m.M
	b = m.StepsLeft
	nM = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	bx = int32(*(*int16)(unsafe.Add(a, uint32(c)+132)))
	if bx < 0 {
		goto cE
	}
	aB = bx >> 5
cF:
	if aB != 0 {
		goto cG
	}
	gN = bx
cH:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = 25837860
	if gN&4 == gO {
		goto B
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	gP = nQ - 4
	nR = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = nR - 1
	*(*int32)(unsafe.Add(a, uint32(gP))) = gQ
	if gQ != 0 {
		goto B
	}
	nS = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	gR = nS - 4
	if gR == 25542640 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, gR)
	a = m.M
	b = m.StepsLeft
B:
	if g < gO {
		goto cI
	}
	gS = g >> 5
cJ:
	e = gS
	goto a
bl:
	if g < 0 {
		goto cK
	}
	bt = g >> 5
cL:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	switch l3 - 4 {
	case 0:
		goto cM
	case 1:
		goto cN
	default:
	}
	nF = *(*int32)(unsafe.Add(a, uint32(aw)+140))
	nG = *(*int32)(unsafe.Add(a, uint32(aw)+144))
	if base.B2i32(d < 0)|base.B2i32(nG <= d) != 0 {
		goto P
	}
	bw = nF + d<<6
	nH = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	cT = int32(*(*int16)(unsafe.Add(a, uint32(bw)+4)))
	if cT < 0 {
		goto cO
	}
	az = cT >> 5
cP:
	if az == 0 {
		goto P
	}
	nI = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if cT&2 != 0 {
		goto cQ
	}
	gH = nI
cR:
	gI = 0
	if gI < az {
		goto cS
	}
	gJ = gI
cT:
	m.StepsLeft = b - 1
	nJ = Fn8749(m, l1, gH, az>>31&az, gJ)
	a = m.M
	b = m.StepsLeft
P:
	e = bt
	goto a
bp:
	if g < 0 {
		goto cU
	}
	ar = g >> 5
cV:
	if uint32(l3) <= 2 {
		goto cW
	}
	m.StepsLeft = b - 1
	t = Fn8968(m, l6, 7, l7)
	a = m.M
	b = m.StepsLeft
	na = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < na {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	switch l3 - 4 {
	case 0:
		goto cX
	case 1:
		goto cY
	case 2:
		goto cZ
	default:
	}
	nq = *(*int32)(unsafe.Add(a, uint32(L)+116))
	nr = *(*int32)(unsafe.Add(a, uint32(L)+120))
	if base.B2i32(t < 0)|base.B2i32(nr <= t) != 0 {
		goto Q
	}
	bs = nq + t<<6
	ns = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	cQ = int32(*(*int16)(unsafe.Add(a, uint32(bs)+4)))
	if cQ < 0 {
		goto c0
	}
	av = cQ >> 5
c1:
	if av == 0 {
		goto Q
	}
	nt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	if cQ&2 != 0 {
		goto c2
	}
	gy = nt
c3:
	gz = 0
	if gz < av {
		goto c4
	}
	gA = gz
c5:
	m.StepsLeft = b - 1
	nu = Fn8749(m, l1, gy, av>>31&av, gA)
	a = m.M
	b = m.StepsLeft
Q:
	e = ar
	goto a
R:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	switch l3 - 4 {
	case 0:
		goto c6
	case 1:
		goto c7
	case 2:
		goto c8
	default:
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(K)+84))
	m6 = *(*int32)(unsafe.Add(a, uint32(K)+88))
	if base.B2i32(s < 0)|base.B2i32(m6 <= s) != 0 {
		goto S
	}
	bo = m5 + s<<6
	m7 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	cM = int32(*(*int16)(unsafe.Add(a, uint32(bo)+4)))
	if cM < 0 {
		goto c9
	}
	aq = cM >> 5
da:
	if aq == 0 {
		goto S
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	if cM&2 != 0 {
		goto db
	}
	gl = m8
dc:
	gm = 0
	if gm < aq {
		goto dd
	}
	gn = gm
de:
	m.StepsLeft = b - 1
	m9 = Fn8749(m, l1, gl, aq>>31&aq, gn)
	a = m.M
	b = m.StepsLeft
S:
	e = aQ
	goto a
bk:
	if g < 0 {
		goto df
	}
	gb = g >> 5
dg:
	s = d
	aQ = gb
	goto R
bo:
	if g < 0 {
		goto dh
	}
	cI = g >> 5
di:
	if uint32(l3) <= 2 {
		goto dj
	}
	m.StepsLeft = b - 1
	mO = Fn8968(m, l6, 7, l7)
	a = m.M
	b = m.StepsLeft
	mP = *(*int32)(unsafe.Add(a, uint32(l7)))
	if mP <= 0 {
		s = mO
		aQ = cI
		goto R
	}
	goto e
bj:
	if g < 0 {
		goto dk
	}
	bk = g >> 5
dl:
	f9 = 3
	if f9 <= l3 {
		goto dm
	}
	cH = l3
dn:
	switch l3 - 1 {
	case 0:
		goto do
	case 1:
		goto dp
	default:
	}
	m.StepsLeft = b - 1
	Fn10477(m, l0, n, l1, d, cH, 10)
	a = m.M
	b = m.StepsLeft
	if uint32(l3) < 4 {
		e = bk
		goto a
	}
	m.StepsLeft = b - 1
	Fn10477(m, l0, n, l1, 0, l3-3, 10)
	a = m.M
	b = m.StepsLeft
	e = bk
	goto a
bi:
	if g < 0 {
		goto dq
	}
	cG = g >> 5
dr:
	if d == 0 {
		goto ds
	}
	m.StepsLeft = b - 1
	Fn10477(m, l0, n, l1, d, l3, 10)
	a = m.M
	b = m.StepsLeft
	e = cG
	goto a
bh:
	eK = *(*int32)(unsafe.Add(a, uint32(l6)))
	kM = *(*int32)(unsafe.Add(a, uint32(eK-4)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+4))
	if kN == 25874964 {
		goto dt
	}
	h = d
du:
	e3 = 0
	e4 = 1
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	k7 = *(*int32)(unsafe.Add(a, uint32(e5)+276))
	if k7 == e3 {
		G = e4
		goto T
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(e5)+280))
	if k8 < 7 {
		G = e4
		goto T
	}
	m.StepsLeft = b - 1
	k9 = Fn8968(m, l6, 22, l7)
	a = m.M
	b = m.StepsLeft
	G = base.B2i32(k9 == 0)
T:
	if g < e3 {
		goto dv
	}
	J = g >> 5
dw:
	switch l3 - 3 {
	case 0:
		goto dx
	case 1:
		goto dy
	case 2:
		goto dz
	default:
	}
	ms = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(ms)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25837860
	aP = c + 128
	m.StepsLeft = b - 1
	Fn10477(m, l0, n, aP, h+1, l3, 10)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto dA
	}
	mt = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+276))
	cC = mu + 384
dB:
	mv = m.G0
	B = mv - 80
	m.G0 = B
	if cC == 0 {
		goto dC
	}
	mz = 2
	*(*uint16)(unsafe.Add(a, uint32(B)+16)) = uint16(mz)
	f1 = 25837860
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f1
	f2 = B + 8
	cF = 1
	m.StepsLeft = b - 1
	Fn8545(m, f2, cC, cF, cF, l7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = c + 128
	m.StepsLeft = b - 1
	mA = Fn8546(m, f2, B+76, cF, l1, l7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f1
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if mB&4 == 0 {
		goto p
	}
	mC = *(*int32)(unsafe.Add(a, uint32(B)+28))
	f3 = mC - 4
	mD = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = mD - 1
	*(*int32)(unsafe.Add(a, uint32(f3))) = f4
	if f4 != 0 {
		goto p
	}
	mE = *(*int32)(unsafe.Add(a, uint32(B)+28))
	f5 = mE - 4
	if f5 == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, f5)
	a = m.M
	b = m.StepsLeft
p:
	m.G0 = B + 80
	*(*int32)(unsafe.Add(a, uint32(aP))) = 25837860
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+4)))
	if mF&4 == 0 {
		goto C
	}
	mG = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	f6 = mG - 4
	mH = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = mH - 1
	*(*int32)(unsafe.Add(a, uint32(f6))) = f7
	if f7 != 0 {
		goto C
	}
	mI = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	f8 = mI - 4
	if f8 == 25542640 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, f8)
	a = m.M
	b = m.StepsLeft
C:
	e = J
	goto a
D:
	aM = int32(*(*int16)(unsafe.Add(a, uint32(l0)+160)))
	ev = int32(*(*uint16)(unsafe.Add(a, _consts[61])))
	if ev&1 != 0 {
		goto dD
	}
	if aM&1 != 0 {
		P = 0
		goto i
	}
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if aM < 0 {
		goto dE
	}
	O = aM >> 5
dF:
	ew = O & (O >> 31)
	ex = O - ew
	if O < ex {
		goto dG
	}
	ey = ex
dH:
	ez = 0
	if ez <= O {
		goto dI
	}
	aN = ez
dJ:
	kH = *(*int32)(unsafe.Add(a, _consts[69]))
	cd = base.I32_extend16_s(ev)
	if cd&2 != 0 {
		goto dK
	}
	ce = kH
dL:
	if ce == 0 {
		goto dM
	}
	kI = *(*int32)(unsafe.Add(a, _consts[70]))
	if cd < 0 {
		goto dN
	}
	aO = cd >> 5
dO:
	eA = 0
	if eA < aO {
		goto dP
	}
	bd = eA
dQ:
	cf = base.B2i32(aN == bd)
	if aN < bd {
		goto dR
	}
	cg = bd
dS:
	if cg <= 0 {
		P = cf
		goto i
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aM&2 != 0 {
		goto dT
	}
	eB = kJ
dU:
	eC = ew<<1 + eB
	eD = ce + aO>>31&aO<<1
	if eC == eD {
		P = cf
		goto i
	}
	ch = eC
	ci = eD
	eE = cg + 1
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	if kK != kL {
		goto dW
	}
	eF = 2
	eG = 1
	eH = eE - eG
	if eG < eH {
		ch = ch + eF
		ci = ci + eF
		eE = eH
		goto dV
	}
	P = cf
i:
	if P != 0 {
		goto dX
	}
	eI = d
dY:
	if uint32(d-5001) < 999 {
		goto dZ
	}
	cj = d
d0:
	if l3 == 2 {
		goto d1
	}
	m.StepsLeft = b - 1
	Fn10477(m, l0, n, l1, cj, l3, 10)
	a = m.M
	b = m.StepsLeft
	e = bc
	goto a
bg:
	if g < 0 {
		goto d2
	}
	eu = g >> 5
d3:
	bc = eu
	goto D
bs:
	if g < 0 {
		goto d4
	}
	ba = g >> 5
d5:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+284))
	if ep == 0 {
		bc = ba
		goto D
	}
	eq = *(*int32)(unsafe.Add(a, uint32(eo)+288))
	if eq < d {
		bc = ba
		goto D
	}
	cb = d - 1
	if base.B2i32(cb < 0)|base.B2i32(eq <= cb) != 0 {
		goto U
	}
	bb = ep + cb<<6
	kD = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	cc = int32(*(*int16)(unsafe.Add(a, uint32(bb)+4)))
	if cc < 0 {
		goto d6
	}
	aa = cc >> 5
d7:
	if aa == 0 {
		goto U
	}
	kE = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	if cc&2 != 0 {
		goto d8
	}
	er = kE
d9:
	es = 0
	if es < aa {
		goto ea
	}
	et = es
eb:
	m.StepsLeft = b - 1
	kF = Fn8749(m, l1, er, aa>>31&aa, et)
	a = m.M
	b = m.StepsLeft
U:
	e = ba
	goto a
bf:
	if g < 0 {
		goto ec
	}
	aL = g >> 5
ed:
	km = *(*int32)(unsafe.Add(a, uint32(l6)))
	kn = *(*int32)(unsafe.Add(a, uint32(km)+92))
	m.StepsLeft = b - 1
	a4 = m.T0[kn].(func(*base.Module, int32) int32)(m, l6)
	a = m.M
	b = m.StepsLeft
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	eb = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if base.B2i32(bW == 0)|base.B2i32(bW != eb) != 0 {
		b0 = bW
		b1 = eb
		goto V
	}
	bX = a4 + 1
	bY = 8505264
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if a5 == 0 {
		b0 = a5
		b1 = bZ
		goto V
	}
	ec = 1
	if a5 == bZ {
		bX = bX + ec
		bY = bY + ec
		goto ee
	}
	b0 = a5
	b1 = bZ
V:
	if b0-b1 != 0 {
		goto ef
	}
eg:
	m.StepsLeft = b - 1
	Fn10477(m, l0, n, l1, d, 1, 9)
	a = m.M
	b = m.StepsLeft
	e = aL
	goto a
ec:
	aL = k
	goto ed
eh:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	switch l3 - 4 {
	case 0:
		goto ei
	case 1:
		goto ej
	default:
	}
	ky = *(*int32)(unsafe.Add(a, uint32(W)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if base.B2i32(d < 0)|base.B2i32(kz <= d) != 0 {
		goto W
	}
	a9 = ky + d<<6
	kA = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	ca = int32(*(*int16)(unsafe.Add(a, uint32(a9)+4)))
	if ca < 0 {
		goto ek
	}
	Z = ca >> 5
el:
	if Z == 0 {
		goto W
	}
	kB = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if ca&2 != 0 {
		goto em
	}
	el = kB
en:
	em = 0
	if em < Z {
		goto eo
	}
	en = em
ep:
	m.StepsLeft = b - 1
	kC = Fn8749(m, l1, el, Z>>31&Z, en)
	a = m.M
	b = m.StepsLeft
W:
	e = aL
	goto a
ef:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	ed = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if base.B2i32(b2 == 0)|base.B2i32(b2 != ed) != 0 {
		b6 = b2
		b7 = ed
		goto X
	}
	b3 = a4 + 1
	b4 = 8487805
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if a6 == 0 {
		b6 = a6
		b7 = b5
		goto X
	}
	ee = 1
	if a6 == b5 {
		b3 = b3 + ee
		b4 = b4 + ee
		goto eq
	}
	b6 = a6
	b7 = b5
X:
	if b6-b7 != 0 {
		goto eh
	}
	goto eg
ei:
	kt = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ku = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if base.B2i32(d < 0)|base.B2i32(ku <= d) != 0 {
		goto Y
	}
	a8 = kt + d<<6
	kv = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	b9 = int32(*(*int16)(unsafe.Add(a, uint32(a8)+4)))
	if b9 < 0 {
		goto er
	}
	Y = b9 >> 5
es:
	if Y == 0 {
		goto Y
	}
	kw = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if b9&2 != 0 {
		goto et
	}
	ei = kw
eu:
	ej = 0
	if ej < Y {
		goto ev
	}
	ek = ej
ew:
	m.StepsLeft = b - 1
	kx = Fn8749(m, l1, ei, Y>>31&Y, ek)
	a = m.M
	b = m.StepsLeft
Y:
	e = aL
	goto a
ej:
	ko = *(*int32)(unsafe.Add(a, uint32(W)+20))
	kp = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if base.B2i32(d < 0)|base.B2i32(kp <= d) != 0 {
		goto Z
	}
	a7 = ko + d<<6
	kq = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	b8 = int32(*(*int16)(unsafe.Add(a, uint32(a7)+4)))
	if b8 < 0 {
		goto ex
	}
	X = b8 >> 5
ey:
	if X == 0 {
		goto Z
	}
	kr = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	if b8&2 != 0 {
		goto ez
	}
	ef = kr
eA:
	eg = 0
	if eg < X {
		goto eB
	}
	eh = eg
eC:
	m.StepsLeft = b - 1
	ks = Fn8749(m, l1, ef, X>>31&X, eh)
	a = m.M
	b = m.StepsLeft
Z:
	e = aL
	goto a
ex:
	X = kq
	goto ey
ez:
	ef = a7 + 6
	goto eA
eB:
	eh = X
	goto eC
er:
	Y = kv
	goto es
et:
	ei = a8 + 6
	goto eu
ev:
	ek = Y
	goto ew
ek:
	Z = kA
	goto el
em:
	el = a9 + 6
	goto en
eo:
	en = Z
	goto ep
d4:
	ba = k
	goto d5
d6:
	aa = kD
	goto d7
d8:
	er = bb + 6
	goto d9
ea:
	et = aa
	goto eb
d2:
	eu = k
	goto d3
dD:
	P = aM & 1
	goto i
dE:
	O = kG
	goto dF
dG:
	ey = O
	goto dH
dI:
	aN = ey
	goto dJ
dK:
	ce = 25957774
	goto dL
dM:
	P = base.B2i32(aN == 0)
	goto i
dN:
	aO = kI
	goto dO
dP:
	bd = aO
	goto dQ
dR:
	cg = aN
	goto dS
dT:
	eB = l0 + 162
	goto dU
dW:
	P = 0
	goto i
dX:
	eI = d - 5000
	goto dY
dZ:
	cj = eI
	goto d0
d1:
	eJ = 2
	m.StepsLeft = b - 1
	Fn10477(m, l0, n, l1, cj, eJ, eJ)
	a = m.M
	b = m.StepsLeft
	e = bc
	goto a
dt:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if eL&1 == 0 {
		goto eD
	}
	eP = eL
eE:
	if eP&2 != 0 {
		goto aa
	}
	kR = *(*int32)(unsafe.Add(a, uint32(l6)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+128))
	m.StepsLeft = b - 1
	m.T0[kS].(func(*base.Module, int32, int32))(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	kT = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < kT {
		goto E
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	kV = kU | 6
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(kV)
	kW = *(*int32)(unsafe.Add(a, uint32(l7)))
	if kW <= 0 {
		goto aa
	}
E:
	if d == 6 {
		goto eF
	}
	eQ = d
eG:
	if 2 < uint32(l3) {
		goto eH
	}
	eR = d
eI:
	Q = eR
	ac = 0
q:
	h = Q - base.B2i32(5 < Q)&ac&base.B2i32(uint32(l3) < 3)
	goto du
aa:
	rL = int64(*(*int32)(unsafe.Add(a, uint32(l6)+8)))
	jG = 12
	jH = base.I64_rem_s(rL*jG+17, int64(19))
	if jH < 0 {
		goto eJ
	}
	jI = jG
eK:
	if jI <= jH {
		goto eL
	}
	eS = d
eM:
	if d == 6 {
		goto eN
	}
	eT = d
eO:
	if 2 < uint32(l3) {
		goto eP
	}
	ab = d
eQ:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if eU&1 == 0 {
		goto eR
	}
	e0 = eU
eS:
	if e0&2 == 0 {
		goto eT
	}
eU:
	rM = int64(*(*int32)(unsafe.Add(a, uint32(l6)+8)))
	jJ = 12
	jK = base.I64_rem_s(rM*jJ+17, int64(19))
	if jK < 0 {
		goto eV
	}
	jL = jJ
eW:
	Q = ab
	ac = base.B2i32(jK < jL)
	goto q
eD:
	kO = *(*int32)(unsafe.Add(a, uint32(eK)+124))
	m.StepsLeft = b - 1
	m.T0[kO].(func(*base.Module, int32, int32))(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	kP = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < kP {
		goto E
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if eM&20 == 4 {
		goto eX
	}
	eN = -12
eY:
	eO = eN&eM | 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(eO)
	kQ = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < kQ {
		goto E
	}
	eP = eO
	goto eE
eX:
	eN = -10
	goto eY
eF:
	eQ = 13
	goto eG
eH:
	eR = eQ
	goto eI
eJ:
	jI = -7
	goto eK
eL:
	eS = 13
	goto eM
eN:
	eT = eS
	goto eO
eP:
	ab = eT
	goto eQ
eR:
	kX = *(*int32)(unsafe.Add(a, uint32(l6)))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+124))
	m.StepsLeft = b - 1
	m.T0[kY].(func(*base.Module, int32, int32))(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	eV = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(l7)))
	if eV < kZ {
		Q = ab
		ac = eV
		goto q
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if eW&20 == 4 {
		goto eZ
	}
	eX = -12
e0:
	eY = eX&eW | 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(eY)
	eZ = 0
	k0 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if eZ < k0 {
		Q = ab
		ac = eZ
		goto q
	}
	e0 = eY
	goto eS
eZ:
	eX = -10
	goto e0
eT:
	k1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+128))
	m.StepsLeft = b - 1
	m.T0[k2].(func(*base.Module, int32, int32))(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	e1 = 0
	k3 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if e1 < k3 {
		Q = ab
		ac = e1
		goto q
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	k5 = k4 | 6
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(k5)
	e2 = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if e2 < k6 {
		Q = ab
		ac = e2
		goto q
	}
	goto eU
eV:
	jL = -7
	goto eW
dv:
	J = k
	goto dw
dx:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if l&65535 == 77 {
		goto e1
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aj)+60))
	mg = *(*int32)(unsafe.Add(a, uint32(aj)+64))
	if G != 0 {
		goto e2
	}
	mh = *(*int32)(unsafe.Add(a, uint32(aj)+276))
	cz = mh + 256
e3:
	mi = m.G0
	A = mi - 80
	m.G0 = A
	if base.B2i32(h < 0)|base.B2i32(mg <= h) != 0 {
		goto j
	}
	if cz == 0 {
		goto e4
	}
	mm = 2
	*(*uint16)(unsafe.Add(a, uint32(A)+16)) = uint16(mm)
	fT = 25837860
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = fT
	fU = A + 8
	cB = 1
	m.StepsLeft = b - 1
	Fn8545(m, fU, cz, cB, cB, l7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = fP + h<<6
	m.StepsLeft = b - 1
	mn = Fn8546(m, fU, A+76, cB, l1, l7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = fT
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if mo&4 == 0 {
		goto j
	}
	mp = *(*int32)(unsafe.Add(a, uint32(A)+28))
	fV = mp - 4
	mq = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = mq - 1
	*(*int32)(unsafe.Add(a, uint32(fV))) = fW
	if fW != 0 {
		goto j
	}
	mr = *(*int32)(unsafe.Add(a, uint32(A)+28))
	fX = mr - 4
	if fX == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, fX)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = A + 80
	e = J
	goto a
dy:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if l&65535 == 77 {
		goto e5
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	lK = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	if G != 0 {
		goto e6
	}
	lL = *(*int32)(unsafe.Add(a, uint32(ag)+276))
	ct = lL + 192
e7:
	lM = m.G0
	y = lM - 80
	m.G0 = y
	if base.B2i32(h < 0)|base.B2i32(lK <= h) != 0 {
		goto k
	}
	if ct == 0 {
		goto e8
	}
	lQ = 2
	*(*uint16)(unsafe.Add(a, uint32(y)+16)) = uint16(lQ)
	fB = 25837860
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fB
	fC = y + 8
	cv = 1
	m.StepsLeft = b - 1
	Fn8545(m, fC, ct, cv, cv, l7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+76)) = fx + h<<6
	m.StepsLeft = b - 1
	lR = Fn8546(m, fC, y+76, cv, l1, l7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fB
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if lS&4 == 0 {
		goto k
	}
	lT = *(*int32)(unsafe.Add(a, uint32(y)+28))
	fD = lT - 4
	lU = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = lU - 1
	*(*int32)(unsafe.Add(a, uint32(fD))) = fE
	if fE != 0 {
		goto k
	}
	lV = *(*int32)(unsafe.Add(a, uint32(y)+28))
	fF = lV - 4
	if fF == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, fF)
	a = m.M
	b = m.StepsLeft
k:
	m.G0 = y + 80
	e = J
	goto a
dz:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if l&65535 == 77 {
		goto e9
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	lm = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if G != 0 {
		goto fa
	}
	ln = *(*int32)(unsafe.Add(a, uint32(ad)+276))
	cn = ln + 320
fb:
	lo = m.G0
	w = lo - 80
	m.G0 = w
	if base.B2i32(h < 0)|base.B2i32(lm <= h) != 0 {
		goto l
	}
	if cn == 0 {
		goto fc
	}
	ls = 2
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(ls)
	fj = 25837860
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = fj
	fk = w + 8
	cp = 1
	m.StepsLeft = b - 1
	Fn8545(m, fk, cn, cp, cp, l7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = ff + h<<6
	m.StepsLeft = b - 1
	lt = Fn8546(m, fk, w+76, cp, l1, l7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = fj
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if lu&4 == 0 {
		goto l
	}
	lv = *(*int32)(unsafe.Add(a, uint32(w)+28))
	fl = lv - 4
	lw = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = lw - 1
	*(*int32)(unsafe.Add(a, uint32(fl))) = fm
	if fm != 0 {
		goto l
	}
	lx = *(*int32)(unsafe.Add(a, uint32(w)+28))
	fn = lx - 4
	if fn == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, fn)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = w + 80
	e = J
	goto a
e9:
	e6 = *(*int32)(unsafe.Add(a, uint32(ad)+44))
	la = *(*int32)(unsafe.Add(a, uint32(ad)+48))
	if G != 0 {
		goto fd
	}
	lb = *(*int32)(unsafe.Add(a, uint32(ad)+276))
	ck = lb + 128
fe:
	lc = m.G0
	v = lc - 80
	m.G0 = v
	if base.B2i32(h < 0)|base.B2i32(la <= h) != 0 {
		goto m
	}
	if ck == 0 {
		goto ff
	}
	lg = 2
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(lg)
	fa = 25837860
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = fa
	fb = v + 8
	cm = 1
	m.StepsLeft = b - 1
	Fn8545(m, fb, ck, cm, cm, l7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = e6 + h<<6
	m.StepsLeft = b - 1
	lh = Fn8546(m, fb, v+76, cm, l1, l7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = fa
	li = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if li&4 == 0 {
		goto m
	}
	lj = *(*int32)(unsafe.Add(a, uint32(v)+28))
	fc = lj - 4
	lk = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = lk - 1
	*(*int32)(unsafe.Add(a, uint32(fc))) = fd
	if fd != 0 {
		goto m
	}
	ll = *(*int32)(unsafe.Add(a, uint32(v)+28))
	fe = ll - 4
	if fe == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, fe)
	a = m.M
	b = m.StepsLeft
m:
	m.G0 = v + 80
	e = J
	goto a
fd:
	ck = 0
	goto fe
ff:
	be = e6 + h<<6
	ld = *(*int32)(unsafe.Add(a, uint32(be)+8))
	cl = int32(*(*int16)(unsafe.Add(a, uint32(be)+4)))
	if cl < 0 {
		goto fg
	}
	ae = cl >> 5
fh:
	if ae == 0 {
		goto m
	}
	le = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if cl&2 != 0 {
		goto fi
	}
	e7 = le
fj:
	e8 = 0
	if e8 < ae {
		goto fk
	}
	e9 = e8
fl:
	m.StepsLeft = b - 1
	lf = Fn8749(m, l1, e7, ae>>31&ae, e9)
	a = m.M
	b = m.StepsLeft
	goto m
fg:
	ae = ld
	goto fh
fi:
	e7 = be + 6
	goto fj
fk:
	e9 = ae
	goto fl
fa:
	cn = 0
	goto fb
fc:
	bf = ff + h<<6
	lp = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	co = int32(*(*int16)(unsafe.Add(a, uint32(bf)+4)))
	if co < 0 {
		goto fm
	}
	af = co >> 5
fn:
	if af == 0 {
		goto l
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	if co&2 != 0 {
		goto fo
	}
	fg = lq
fp:
	fh = 0
	if fh < af {
		goto fq
	}
	fi = fh
fr:
	m.StepsLeft = b - 1
	lr = Fn8749(m, l1, fg, af>>31&af, fi)
	a = m.M
	b = m.StepsLeft
	goto l
fm:
	af = lp
	goto fn
fo:
	fg = bf + 6
	goto fp
fq:
	fi = af
	goto fr
e5:
	fo = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	ly = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	if G != 0 {
		goto fs
	}
	lz = *(*int32)(unsafe.Add(a, uint32(ag)+276))
	cq = lz
ft:
	lA = m.G0
	x = lA - 80
	m.G0 = x
	if base.B2i32(h < 0)|base.B2i32(ly <= h) != 0 {
		goto n
	}
	if cq == 0 {
		goto fu
	}
	lE = 2
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(lE)
	fs = 25837860
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = fs
	ft = x + 8
	cs = 1
	m.StepsLeft = b - 1
	Fn8545(m, ft, cq, cs, cs, l7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = fo + h<<6
	m.StepsLeft = b - 1
	lF = Fn8546(m, ft, x+76, cs, l1, l7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = fs
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if lG&4 == 0 {
		goto n
	}
	lH = *(*int32)(unsafe.Add(a, uint32(x)+28))
	fu = lH - 4
	lI = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = lI - 1
	*(*int32)(unsafe.Add(a, uint32(fu))) = fv
	if fv != 0 {
		goto n
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(x)+28))
	fw = lJ - 4
	if fw == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, fw)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = x + 80
	e = J
	goto a
fs:
	cq = 0
	goto ft
fu:
	bg = fo + h<<6
	lB = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	cr = int32(*(*int16)(unsafe.Add(a, uint32(bg)+4)))
	if cr < 0 {
		goto fv
	}
	ah = cr >> 5
fw:
	if ah == 0 {
		goto n
	}
	lC = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if cr&2 != 0 {
		goto fx
	}
	fp = lC
fy:
	fq = 0
	if fq < ah {
		goto fz
	}
	fr = fq
fA:
	m.StepsLeft = b - 1
	lD = Fn8749(m, l1, fp, ah>>31&ah, fr)
	a = m.M
	b = m.StepsLeft
	goto n
fv:
	ah = lB
	goto fw
fx:
	fp = bg + 6
	goto fy
fz:
	fr = ah
	goto fA
e6:
	ct = 0
	goto e7
e8:
	bh = fx + h<<6
	lN = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	cu = int32(*(*int16)(unsafe.Add(a, uint32(bh)+4)))
	if cu < 0 {
		goto fB
	}
	ai = cu >> 5
fC:
	if ai == 0 {
		goto k
	}
	lO = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	if cu&2 != 0 {
		goto fD
	}
	fy = lO
fE:
	fz = 0
	if fz < ai {
		goto fF
	}
	fA = fz
fG:
	m.StepsLeft = b - 1
	lP = Fn8749(m, l1, fy, ai>>31&ai, fA)
	a = m.M
	b = m.StepsLeft
	goto k
fB:
	ai = lN
	goto fC
fD:
	fy = bh + 6
	goto fE
fF:
	fA = ai
	goto fG
e1:
	fG = *(*int32)(unsafe.Add(a, uint32(aj)+36))
	lW = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	if G != 0 {
		goto fH
	}
	lX = *(*int32)(unsafe.Add(a, uint32(aj)+276))
	cw = lX - -64
fI:
	lY = m.G0
	z = lY - 80
	m.G0 = z
	if base.B2i32(h < 0)|base.B2i32(lW <= h) != 0 {
		goto o
	}
	if cw == 0 {
		goto fJ
	}
	ma = 2
	*(*uint16)(unsafe.Add(a, uint32(z)+16)) = uint16(ma)
	fK = 25837860
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = fK
	fL = z + 8
	cy = 1
	m.StepsLeft = b - 1
	Fn8545(m, fL, cw, cy, cy, l7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = fG + h<<6
	m.StepsLeft = b - 1
	mb = Fn8546(m, fL, z+76, cy, l1, l7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = fK
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if mc&4 == 0 {
		goto o
	}
	md = *(*int32)(unsafe.Add(a, uint32(z)+28))
	fM = md - 4
	me = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = me - 1
	*(*int32)(unsafe.Add(a, uint32(fM))) = fN
	if fN != 0 {
		goto o
	}
	mf = *(*int32)(unsafe.Add(a, uint32(z)+28))
	fO = mf - 4
	if fO == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, fO)
	a = m.M
	b = m.StepsLeft
o:
	m.G0 = z + 80
	e = J
	goto a
fH:
	cw = 0
	goto fI
fJ:
	bi = fG + h<<6
	lZ = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	cx = int32(*(*int16)(unsafe.Add(a, uint32(bi)+4)))
	if cx < 0 {
		goto fK
	}
	ak = cx >> 5
fL:
	if ak == 0 {
		goto o
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	if cx&2 != 0 {
		goto fM
	}
	fH = l8
fN:
	fI = 0
	if fI < ak {
		goto fO
	}
	fJ = fI
fP:
	m.StepsLeft = b - 1
	l9 = Fn8749(m, l1, fH, ak>>31&ak, fJ)
	a = m.M
	b = m.StepsLeft
	goto o
fK:
	ak = lZ
	goto fL
fM:
	fH = bi + 6
	goto fN
fO:
	fJ = ak
	goto fP
e2:
	cz = 0
	goto e3
e4:
	bj = fP + h<<6
	mj = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	cA = int32(*(*int16)(unsafe.Add(a, uint32(bj)+4)))
	if cA < 0 {
		goto fQ
	}
	al = cA >> 5
fR:
	if al == 0 {
		goto j
	}
	mk = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if cA&2 != 0 {
		goto fS
	}
	fQ = mk
fT:
	fR = 0
	if fR < al {
		goto fU
	}
	fS = fR
fV:
	m.StepsLeft = b - 1
	ml = Fn8749(m, l1, fQ, al>>31&al, fS)
	a = m.M
	b = m.StepsLeft
	goto j
fQ:
	al = mj
	goto fR
fS:
	fQ = bj + 6
	goto fT
fU:
	fS = al
	goto fV
dA:
	cC = 0
	goto dB
dC:
	cD = c + 128
	mw = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	cE = int32(*(*int16)(unsafe.Add(a, uint32(cD)+4)))
	if cE < 0 {
		goto fW
	}
	am = cE >> 5
fX:
	if am == 0 {
		goto p
	}
	mx = *(*int32)(unsafe.Add(a, uint32(cD)+16))
	if cE&2 != 0 {
		goto fY
	}
	fY = mx
fZ:
	fZ = 0
	if fZ < am {
		goto f0
	}
	f0 = fZ
f1:
	m.StepsLeft = b - 1
	my = Fn8749(m, l1, fY, am>>31&am, f0)
	a = m.M
	b = m.StepsLeft
	goto p
fW:
	am = mw
	goto fX
fY:
	fY = c + 134
	goto fZ
f0:
	f0 = am
	goto f1
dq:
	cG = k
	goto dr
ds:
	mJ = *(*int32)(unsafe.Add(a, uint32(l6)))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+64))
	m.StepsLeft = b - 1
	mL = m.T0[mK].(func(*base.Module, int32, int32) int32)(m, l6, 11)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10477(m, l0, n, l1, mL+1, l3, 10)
	a = m.M
	b = m.StepsLeft
	e = cG
	goto a
dk:
	bk = k
	goto dl
dm:
	cH = f9
	goto dn
ab:
	m.StepsLeft = b - 1
	Fn10477(m, l0, n, l1, ga, cH, 10)
	a = m.M
	b = m.StepsLeft
	e = bk
	goto a
dp:
	mN = base.I32_div_s(d, int32(10))
	ga = mN
	goto ab
do:
	mM = base.I32_div_s(d, int32(100))
	ga = mM
	goto ab
dh:
	cI = k
	goto di
dj:
	m.StepsLeft = b - 1
	Fn10477(m, l0, n, l1, d, l3, 10)
	a = m.M
	b = m.StepsLeft
	e = cI
	goto a
df:
	gb = k
	goto dg
c8:
	m0 = *(*int32)(unsafe.Add(a, uint32(K)+92))
	m1 = *(*int32)(unsafe.Add(a, uint32(K)+96))
	if base.B2i32(s < 0)|base.B2i32(m1 <= s) != 0 {
		goto ac
	}
	bn = m0 + s<<6
	m2 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	cL = int32(*(*int16)(unsafe.Add(a, uint32(bn)+4)))
	if cL < 0 {
		goto f2
	}
	ap = cL >> 5
f3:
	if ap == 0 {
		goto ac
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	if cL&2 != 0 {
		goto f4
	}
	gi = m3
f5:
	gj = 0
	if gj < ap {
		goto f6
	}
	gk = gj
f7:
	m.StepsLeft = b - 1
	m4 = Fn8749(m, l1, gi, ap>>31&ap, gk)
	a = m.M
	b = m.StepsLeft
ac:
	e = aQ
	goto a
c6:
	mV = *(*int32)(unsafe.Add(a, uint32(K)+76))
	mW = *(*int32)(unsafe.Add(a, uint32(K)+80))
	if base.B2i32(s < 0)|base.B2i32(mW <= s) != 0 {
		goto ad
	}
	bm = mV + s<<6
	mX = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	cK = int32(*(*int16)(unsafe.Add(a, uint32(bm)+4)))
	if cK < 0 {
		goto f8
	}
	ao = cK >> 5
f9:
	if ao == 0 {
		goto ad
	}
	mY = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	if cK&2 != 0 {
		goto ga
	}
	gf = mY
gb:
	gg = 0
	if gg < ao {
		goto gc
	}
	gh = gg
gd:
	m.StepsLeft = b - 1
	mZ = Fn8749(m, l1, gf, ao>>31&ao, gh)
	a = m.M
	b = m.StepsLeft
ad:
	e = aQ
	goto a
c7:
	mQ = *(*int32)(unsafe.Add(a, uint32(K)+100))
	mR = *(*int32)(unsafe.Add(a, uint32(K)+104))
	if base.B2i32(s < 0)|base.B2i32(mR <= s) != 0 {
		goto ae
	}
	bl = mQ + s<<6
	mS = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	cJ = int32(*(*int16)(unsafe.Add(a, uint32(bl)+4)))
	if cJ < 0 {
		goto ge
	}
	an = cJ >> 5
gf:
	if an == 0 {
		goto ae
	}
	mT = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	if cJ&2 != 0 {
		goto gg
	}
	gc = mT
gh:
	gd = 0
	if gd < an {
		goto gi
	}
	ge = gd
gj:
	m.StepsLeft = b - 1
	mU = Fn8749(m, l1, gc, an>>31&an, ge)
	a = m.M
	b = m.StepsLeft
ae:
	e = aQ
	goto a
ge:
	an = mS
	goto gf
gg:
	gc = bl + 6
	goto gh
gi:
	ge = an
	goto gj
f8:
	ao = mX
	goto f9
ga:
	gf = bm + 6
	goto gb
gc:
	gh = ao
	goto gd
f2:
	ap = m2
	goto f3
f4:
	gi = bn + 6
	goto f5
f6:
	gk = ap
	goto f7
c9:
	aq = m7
	goto da
db:
	gl = bo + 6
	goto dc
dd:
	gn = aq
	goto de
cU:
	ar = k
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn10477(m, l0, n, l1, d, 1, 10)
	a = m.M
	b = m.StepsLeft
	e = ar
	goto a
cZ:
	nl = *(*int32)(unsafe.Add(a, uint32(L)+124))
	nm = *(*int32)(unsafe.Add(a, uint32(L)+128))
	if base.B2i32(t < 0)|base.B2i32(nm <= t) != 0 {
		goto af
	}
	br = nl + t<<6
	nn = *(*int32)(unsafe.Add(a, uint32(br)+8))
	cP = int32(*(*int16)(unsafe.Add(a, uint32(br)+4)))
	if cP < 0 {
		goto gk
	}
	au = cP >> 5
gl:
	if au == 0 {
		goto af
	}
	no = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if cP&2 != 0 {
		goto gm
	}
	gv = no
gn:
	gw = 0
	if gw < au {
		goto gp
	}
	gx = gw
gq:
	m.StepsLeft = b - 1
	np = Fn8749(m, l1, gv, au>>31&au, gx)
	a = m.M
	b = m.StepsLeft
af:
	e = ar
	goto a
cX:
	ng = *(*int32)(unsafe.Add(a, uint32(L)+108))
	nh = *(*int32)(unsafe.Add(a, uint32(L)+112))
	if base.B2i32(t < 0)|base.B2i32(nh <= t) != 0 {
		goto ag
	}
	bq = ng + t<<6
	ni = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	cO = int32(*(*int16)(unsafe.Add(a, uint32(bq)+4)))
	if cO < 0 {
		goto gr
	}
	at = cO >> 5
gs:
	if at == 0 {
		goto ag
	}
	nj = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if cO&2 != 0 {
		goto gt
	}
	gs = nj
gu:
	gt = 0
	if gt < at {
		goto gv
	}
	gu = gt
gw:
	m.StepsLeft = b - 1
	nk = Fn8749(m, l1, gs, at>>31&at, gu)
	a = m.M
	b = m.StepsLeft
ag:
	e = ar
	goto a
cY:
	nb = *(*int32)(unsafe.Add(a, uint32(L)+132))
	nc = *(*int32)(unsafe.Add(a, uint32(L)+136))
	if base.B2i32(t < 0)|base.B2i32(nc <= t) != 0 {
		goto ah
	}
	bp = nb + t<<6
	nd = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	cN = int32(*(*int16)(unsafe.Add(a, uint32(bp)+4)))
	if cN < 0 {
		goto gx
	}
	as = cN >> 5
gy:
	if as == 0 {
		goto ah
	}
	ne = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	if cN&2 != 0 {
		goto gz
	}
	gp = ne
gA:
	gq = 0
	if gq < as {
		goto gB
	}
	gr = gq
gC:
	m.StepsLeft = b - 1
	nf = Fn8749(m, l1, gp, as>>31&as, gr)
	a = m.M
	b = m.StepsLeft
ah:
	e = ar
	goto a
gx:
	as = nd
	goto gy
gz:
	gp = bp + 6
	goto gA
gB:
	gr = as
	goto gC
gr:
	at = ni
	goto gs
gt:
	gs = bq + 6
	goto gu
gv:
	gu = at
	goto gw
gk:
	au = nn
	goto gl
gm:
	gv = br + 6
	goto gn
gp:
	gx = au
	goto gq
c0:
	av = ns
	goto c1
c2:
	gy = bs + 6
	goto c3
c4:
	gA = av
	goto c5
cK:
	bt = k
	goto cL
cN:
	nA = *(*int32)(unsafe.Add(a, uint32(aw)+156))
	nB = *(*int32)(unsafe.Add(a, uint32(aw)+160))
	if base.B2i32(d < 0)|base.B2i32(nB <= d) != 0 {
		goto ai
	}
	bv = nA + d<<6
	nC = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	cS = int32(*(*int16)(unsafe.Add(a, uint32(bv)+4)))
	if cS < 0 {
		goto gD
	}
	ay = cS >> 5
gE:
	if ay == 0 {
		goto ai
	}
	nD = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	if cS&2 != 0 {
		goto gF
	}
	gE = nD
gG:
	gF = 0
	if gF < ay {
		goto gH
	}
	gG = gF
gI:
	m.StepsLeft = b - 1
	nE = Fn8749(m, l1, gE, ay>>31&ay, gG)
	a = m.M
	b = m.StepsLeft
ai:
	e = bt
	goto a
cM:
	nv = *(*int32)(unsafe.Add(a, uint32(aw)+148))
	nw = *(*int32)(unsafe.Add(a, uint32(aw)+152))
	if base.B2i32(d < 0)|base.B2i32(nw <= d) != 0 {
		goto aj
	}
	bu = nv + d<<6
	nx = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	cR = int32(*(*int16)(unsafe.Add(a, uint32(bu)+4)))
	if cR < 0 {
		goto gJ
	}
	ax = cR >> 5
gK:
	if ax == 0 {
		goto aj
	}
	ny = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	if cR&2 != 0 {
		goto gL
	}
	gB = ny
gM:
	gC = 0
	if gC < ax {
		goto gN
	}
	gD = gC
gO:
	m.StepsLeft = b - 1
	nz = Fn8749(m, l1, gB, ax>>31&ax, gD)
	a = m.M
	b = m.StepsLeft
aj:
	e = bt
	goto a
gJ:
	ax = nx
	goto gK
gL:
	gB = bu + 6
	goto gM
gN:
	gD = ax
	goto gO
gD:
	ay = nC
	goto gE
gF:
	gE = bv + 6
	goto gG
gH:
	gG = ay
	goto gI
cO:
	az = nH
	goto cP
cQ:
	gH = bw + 6
	goto cR
cS:
	gJ = az
	goto cT
cE:
	aB = nM
	goto cF
cG:
	nN = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if bx&2 != 0 {
		goto gP
	}
	gK = nN
gQ:
	gL = 0
	if gL < aB {
		goto gR
	}
	gM = gL
gS:
	m.StepsLeft = b - 1
	nO = Fn8749(m, l1, gK, aB>>31&aB, gM)
	a = m.M
	b = m.StepsLeft
	nP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	gN = nP
	goto cH
gP:
	gK = aA + 6
	goto gQ
gR:
	gM = aB
	goto gS
cI:
	gS = k
	goto cJ
cB:
	cU = k
	goto cC
cD:
	gT = 10
	nT = *(*int32)(unsafe.Add(a, uint32(l6)))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+80))
	m.StepsLeft = b - 1
	nV = m.T0[nU].(func(*base.Module, int32, int32) int32)(m, l6, gT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10477(m, l0, n, l1, nV+1, l3, gT)
	a = m.M
	b = m.StepsLeft
	e = cU
	goto a
g:
	pt = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dh = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if dh < 0 {
		goto gT
	}
	aC = dh >> 5
gU:
	if aC == 0 {
		goto s
	}
	pu = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if dh&2 != 0 {
		goto gV
	}
	hy = pu
gW:
	hz = 0
	if hz < aC {
		goto gX
	}
	hA = hz
gY:
	m.StepsLeft = b - 1
	pv = Fn8749(m, l1, hy, aC>>31&aC, hA)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	ho = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if base.B2i32(c8 == 0)|base.B2i32(c8 != ho) != 0 {
		dc = c8
		dd = ho
		goto ak
	}
	c9 = aT + 1
	da = 8572420
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if bB == 0 {
		dc = bB
		dd = db
		goto ak
	}
	hp = 1
	if bB == db {
		c9 = c9 + hp
		da = da + hp
		goto gZ
	}
	dc = bB
	dd = db
ak:
	if dc-dd != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	de = Fn8750(m, c, i+4, 0)
	a = m.M
	b = m.StepsLeft
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if hq&1 != 0 {
		goto g
	}
	pj = *(*int32)(unsafe.Add(a, uint32(de)+8))
	df = base.I32_extend16_s(hq)
	if df < 0 {
		goto g0
	}
	hr = df >> 5
g1:
	if hr != 13 {
		goto g
	}
	pk = *(*int32)(unsafe.Add(a, uint32(de)+16))
	if df&2 != 0 {
		goto g2
	}
	aU = pk
g3:
	rV = *(*int64)(unsafe.Add(a, uint32(aU)))
	rW = *(*int64)(unsafe.Add(a, uint32(aU+8)))
	rX = *(*int64)(unsafe.Add(a, uint32(aU+16)))
	rY = int64(*(*uint16)(unsafe.Add(a, uint32(aU+24))))
	if rV^31244212048822341|(rW^21392300100092016)|(rX^31244151918821487|(rY^110)) != 0 {
		goto g
	}
	pl = 25904330
	hs = 0
	pm = int32(*(*uint16)(unsafe.Add(a, _consts[74])))
	if pm == hs {
		goto F
	}
	dg = 25904332
	ht = hs
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = ht + 1
	pn = int32(*(*uint16)(unsafe.Add(a, uint32(dg))))
	if pn != 0 {
		dg = dg + 2
		ht = bC
		goto g4
	}
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if base.B2i32(bC == 0)|hu&17 != 0 {
		goto F
	}
	if bC < 0 {
		goto g5
	}
	m.StepsLeft = b - 1
	ps = Fn8749(m, l1, pl, 0, bC)
	a = m.M
	b = m.StepsLeft
F:
	goto s
g6:
	aT = l0 + 303
	goto t
b:
	o7 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(o7)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	R = base.I32_extend16_s(g4)
	if g4&1 != 0 {
		S = R
		goto r
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if R < 0 {
		goto g7
	}
	g5 = R >> 5
g8:
	if g5 != 5 {
		S = R
		goto r
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if R&2 != 0 {
		goto g9
	}
	cW = o9
ha:
	rN = *(*int64)(unsafe.Add(a, uint32(cW)))
	rO = int64(*(*uint16)(unsafe.Add(a, uint32(cW+8))))
	if rN^12103784780857415|(rO^48) != 0 {
		S = R
		goto r
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+288)))
	switch pa {
	case 0:
		aR = 8637602
		goto u
	case 1:
		goto hb
	case 2:
		goto hc
	default:
		goto O
	}
cq:
	nX = *(*int32)(unsafe.Add(a, uint32(l6)))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+124))
	m.StepsLeft = b - 1
	m.T0[nY].(func(*base.Module, int32, int32))(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	nZ = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < nZ {
		goto b
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if gW&20 == 4 {
		goto hd
	}
	gX = -12
he:
	n0 = gX&gW | 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(n0)
	n1 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < n1 {
		goto b
	}
	goto cr
hd:
	gX = -10
	goto he
cs:
	gZ = 0
	m.StepsLeft = b - 1
	g0 = Fn1061(m, 840)
	a = m.M
	b = m.StepsLeft
	if g0 == gZ {
		by = gZ
		goto al
	}
	m.StepsLeft = b - 1
	cV = Fn10609(m, g0, dK, l7)
	a = m.M
	b = m.StepsLeft
	n2 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if n2 <= 0 {
		by = cV
		goto al
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(cV)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+4))
	m.StepsLeft = b - 1
	m.T0[n4].(func(*base.Module, int32))(m, cV)
	a = m.M
	b = m.StepsLeft
	by = 0
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = by
	n5 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < n5 {
		goto b
	}
	f = by
	goto ct
hf:
	m.StepsLeft = b - 1
	o6 = m.T0[g1].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 3, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
cA:
	switch l3 - 1 {
	case 0:
		goto hg
	case 1:
		goto hh
	case 2:
		goto hi
	case 3:
		goto hj
	case 4:
		goto hk
	default:
		goto b
	}
cz:
	switch l3 - 1 {
	case 0:
		goto hl
	case 1:
		goto hm
	case 2:
		goto hn
	case 3:
		goto ho
	case 4:
		goto hp
	default:
		goto b
	}
cy:
	switch l3 - 1 {
	case 0:
		goto hq
	default:
		goto b
	case 3:
		goto hr
	}
cx:
	switch l3 - 1 {
	case 0:
		goto hs
	case 1:
		goto ht
	case 2:
		goto hu
	case 3:
		goto hv
	default:
		goto b
	}
cw:
	switch l3 - 1 {
	case 0:
		goto hw
	default:
		goto b
	case 3:
		goto hx
	}
cv:
	if uint32(l3) <= 3 {
		goto hy
	}
	ob = *(*int32)(unsafe.Add(a, uint32(f)))
	g2 = *(*int32)(unsafe.Add(a, uint32(ob)+32))
	if l3 == 5 {
		goto hz
	}
	m.StepsLeft = b - 1
	od = m.T0[g2].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 5, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
cu:
	n6 = *(*int32)(unsafe.Add(a, uint32(f)))
	g1 = *(*int32)(unsafe.Add(a, uint32(n6)+32))
	if 3 < uint32(l3) {
		goto hf
	}
	m.StepsLeft = b - 1
	n7 = m.T0[g1].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 4, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
hy:
	n8 = *(*int32)(unsafe.Add(a, uint32(f)))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+32))
	m.StepsLeft = b - 1
	oa = m.T0[n9].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 12, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
hz:
	m.StepsLeft = b - 1
	oc = m.T0[g2].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 15, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
hx:
	oh = *(*int32)(unsafe.Add(a, uint32(f)))
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+32))
	m.StepsLeft = b - 1
	oj = m.T0[oi].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 1, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
hw:
	oe = *(*int32)(unsafe.Add(a, uint32(f)))
	of = *(*int32)(unsafe.Add(a, uint32(oe)+32))
	m.StepsLeft = b - 1
	og = m.T0[of].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 2, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
hv:
	g3 = 0
	ot = *(*int32)(unsafe.Add(a, uint32(f)))
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+32))
	m.StepsLeft = b - 1
	ov = m.T0[ou].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, g3, i, j, c - -64, g3)
	a = m.M
	b = m.StepsLeft
	goto b
hu:
	oq = *(*int32)(unsafe.Add(a, uint32(f)))
	or = *(*int32)(unsafe.Add(a, uint32(oq)+32))
	m.StepsLeft = b - 1
	os = m.T0[or].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 19, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
ht:
	on = *(*int32)(unsafe.Add(a, uint32(f)))
	oo = *(*int32)(unsafe.Add(a, uint32(on)+32))
	m.StepsLeft = b - 1
	op = m.T0[oo].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 17, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
hs:
	ok = *(*int32)(unsafe.Add(a, uint32(f)))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+32))
	m.StepsLeft = b - 1
	om = m.T0[ol].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 18, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
hr:
	oz = *(*int32)(unsafe.Add(a, uint32(f)))
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+32))
	m.StepsLeft = b - 1
	oB = m.T0[oA].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 5, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
hq:
	ow = *(*int32)(unsafe.Add(a, uint32(f)))
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+32))
	m.StepsLeft = b - 1
	oy = m.T0[ox].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 6, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
hp:
	oO = *(*int32)(unsafe.Add(a, uint32(f)))
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+32))
	m.StepsLeft = b - 1
	oQ = m.T0[oP].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 15, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
ho:
	oL = *(*int32)(unsafe.Add(a, uint32(f)))
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+32))
	m.StepsLeft = b - 1
	oN = m.T0[oM].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 11, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
hn:
	oI = *(*int32)(unsafe.Add(a, uint32(f)))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+32))
	m.StepsLeft = b - 1
	oK = m.T0[oJ].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 13, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
hm:
	oF = *(*int32)(unsafe.Add(a, uint32(f)))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+32))
	m.StepsLeft = b - 1
	oH = m.T0[oG].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 9, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
hl:
	oC = *(*int32)(unsafe.Add(a, uint32(f)))
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+32))
	m.StepsLeft = b - 1
	oE = m.T0[oD].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 7, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
hk:
	o3 = *(*int32)(unsafe.Add(a, uint32(f)))
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+32))
	m.StepsLeft = b - 1
	o5 = m.T0[o4].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 16, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
hj:
	o0 = *(*int32)(unsafe.Add(a, uint32(f)))
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+32))
	m.StepsLeft = b - 1
	o2 = m.T0[o1].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 12, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
hi:
	oX = *(*int32)(unsafe.Add(a, uint32(f)))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+32))
	m.StepsLeft = b - 1
	oZ = m.T0[oY].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 14, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
hh:
	oU = *(*int32)(unsafe.Add(a, uint32(f)))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+32))
	m.StepsLeft = b - 1
	oW = m.T0[oV].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 10, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
hg:
	oR = *(*int32)(unsafe.Add(a, uint32(f)))
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+32))
	m.StepsLeft = b - 1
	oT = m.T0[oS].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, 8, i, j, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	goto b
r:
	if S&1 != 0 {
		goto g
	}
	pf = *(*int32)(unsafe.Add(a, uint32(c)+72))
	hh = base.I32_extend16_s(S)
	if hh < 0 {
		goto hA
	}
	hi = hh >> 5
hB:
	if hi != 5 {
		goto g
	}
	pg = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if S&2 != 0 {
		goto hC
	}
	c6 = pg
hD:
	rT = *(*int64)(unsafe.Add(a, uint32(c6)))
	rU = int64(*(*uint16)(unsafe.Add(a, uint32(c6+8))))
	if rT^12103784780857415|(rU^49) != 0 {
		goto g
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+288)))
	switch ph {
	case 0:
		aT = 8637602
		goto t
	case 1:
		goto g6
	case 2:
		goto hE
	default:
		goto O
	}
g7:
	g5 = o8
	goto g8
g9:
	cW = c + 70
	goto ha
u:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	hb = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if base.B2i32(cY == 0)|base.B2i32(cY != hb) != 0 {
		c2 = cY
		c3 = hb
		goto am
	}
	cZ = aR + 1
	c0 = 8572420
hF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if bz == 0 {
		c2 = bz
		c3 = c1
		goto am
	}
	hc = 1
	if bz == c1 {
		cZ = cZ + hc
		c0 = c0 + hc
		goto hF
	}
	c2 = bz
	c3 = c1
am:
	if c2-c3 != 0 {
		S = R
		goto r
	}
	hd = 0
	m.StepsLeft = b - 1
	bA = Fn8750(m, c, i+4, hd)
	a = m.M
	b = m.StepsLeft
	he = int32(*(*uint16)(unsafe.Add(a, uint32(bA)+4)))
	if he&1 != 0 {
		c5 = hd
		goto an
	}
	hf = 0
	pc = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	c4 = base.I32_extend16_s(he)
	if c4 < hf {
		goto hG
	}
	hg = c4 >> 5
hH:
	if hg != 13 {
		c5 = hf
		goto an
	}
	pd = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	if c4&2 != 0 {
		goto hI
	}
	aS = pd
hJ:
	rP = *(*int64)(unsafe.Add(a, uint32(aS)))
	rQ = *(*int64)(unsafe.Add(a, uint32(aS+8)))
	rR = *(*int64)(unsafe.Add(a, uint32(aS+16)))
	rS = int64(*(*uint16)(unsafe.Add(a, uint32(aS+24))))
	c5 = base.B2i32(rP^31244212048822341|(rQ^21392300100092016)|(rR^31244151918821487|(rS^110)) == 0)
an:
	if c5 != 0 {
		goto bJ
	}
	pe = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	S = pe
	goto r
hb:
	aR = l0 + 303
	goto u
hc:
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+8))
	if g7 != 0 {
		aR = g7
		goto u
	}
	g8 = 8637602
	g9 = *(*int32)(unsafe.Add(a, uint32(g6)+4))
	if g9 != 0 {
		goto hK
	}
	cX = g8
hL:
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if pb == 64 {
		goto hM
	}
	ha = cX
hN:
	aR = ha
	goto u
hK:
	cX = g9
	goto hL
hM:
	ha = g8
	goto hN
hG:
	hg = pc
	goto hH
hI:
	aS = bA + 6
	goto hJ
hA:
	hi = pf
	goto hB
hC:
	c6 = c + 70
	goto hD
hE:
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+8))
	if hk != 0 {
		aT = hk
		goto t
	}
	hl = 8637602
	hm = *(*int32)(unsafe.Add(a, uint32(hj)+4))
	if hm != 0 {
		goto hO
	}
	c7 = hl
hP:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if pi == 64 {
		goto hQ
	}
	hn = c7
hR:
	aT = hn
	goto t
hO:
	c7 = hm
	goto hP
hQ:
	hn = hl
	goto hR
g0:
	hr = pj
	goto g1
g2:
	aU = de + 6
	goto g3
g5:
	if hu&4 == 0 {
		goto G
	}
	po = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	hv = po - 4
	pp = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = pp - 1
	*(*int32)(unsafe.Add(a, uint32(hv))) = hw
	if hw != 0 {
		goto G
	}
	pq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	hx = pq - 4
	if hx == 25542640 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, hx)
	a = m.M
	b = m.StepsLeft
G:
	pr = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(pr)
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
	goto F
gT:
	aC = pt
	goto gU
gV:
	hy = c + 70
	goto gW
gX:
	hA = aC
	goto gY
cl:
	aV = k
	goto cm
cn:
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	pw = *(*int32)(unsafe.Add(a, uint32(hB)+244))
	px = *(*int32)(unsafe.Add(a, uint32(hB)+248))
	if base.B2i32(D < 0)|base.B2i32(px <= D) != 0 {
		goto ao
	}
	bD = pw + D<<6
	py = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	di = int32(*(*int16)(unsafe.Add(a, uint32(bD)+4)))
	if di < 0 {
		goto hS
	}
	aD = di >> 5
hT:
	if aD == 0 {
		goto ao
	}
	pz = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	if di&2 != 0 {
		goto hU
	}
	hC = pz
hV:
	hD = 0
	if hD < aD {
		goto hW
	}
	hE = hD
hX:
	m.StepsLeft = b - 1
	pA = Fn8749(m, l1, hC, aD>>31&aD, hE)
	a = m.M
	b = m.StepsLeft
ao:
	e = aV
	goto a
hS:
	aD = py
	goto hT
hU:
	hC = bD + 6
	goto hV
hW:
	hE = aD
	goto hX
co:
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	pG = *(*int32)(unsafe.Add(a, uint32(hJ)+236))
	pH = *(*int32)(unsafe.Add(a, uint32(hJ)+240))
	if base.B2i32(D < 0)|base.B2i32(pH <= D) != 0 {
		goto ap
	}
	bF = pG + D<<6
	pI = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	dk = int32(*(*int16)(unsafe.Add(a, uint32(bF)+4)))
	if dk < 0 {
		goto hY
	}
	aF = dk >> 5
hZ:
	if aF == 0 {
		goto ap
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	if dk&2 != 0 {
		goto h0
	}
	hK = pJ
h1:
	hL = 0
	if hL < aF {
		goto h2
	}
	hM = hL
h3:
	m.StepsLeft = b - 1
	pK = Fn8749(m, l1, hK, aF>>31&aF, hM)
	a = m.M
	b = m.StepsLeft
ap:
	e = aV
	goto a
cp:
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	pB = *(*int32)(unsafe.Add(a, uint32(hF)+228))
	pC = *(*int32)(unsafe.Add(a, uint32(hF)+232))
	if base.B2i32(D < 0)|base.B2i32(pC <= D) != 0 {
		goto aq
	}
	bE = pB + D<<6
	pD = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	dj = int32(*(*int16)(unsafe.Add(a, uint32(bE)+4)))
	if dj < 0 {
		goto h4
	}
	aE = dj >> 5
h5:
	if aE == 0 {
		goto aq
	}
	pE = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if dj&2 != 0 {
		goto h6
	}
	hG = pE
h7:
	hH = 0
	if hH < aE {
		goto h8
	}
	hI = hH
h9:
	m.StepsLeft = b - 1
	pF = Fn8749(m, l1, hG, aE>>31&aE, hI)
	a = m.M
	b = m.StepsLeft
aq:
	e = aV
	goto a
h4:
	aE = pD
	goto h5
h6:
	hG = bE + 6
	goto h7
h8:
	hI = aE
	goto h9
hY:
	aF = pI
	goto hZ
h0:
	hK = bF + 6
	goto h1
h2:
	hM = aF
	goto h3
cg:
	aW = k
	goto ch
ci:
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	pL = *(*int32)(unsafe.Add(a, uint32(hN)+268))
	pM = *(*int32)(unsafe.Add(a, uint32(hN)+272))
	if base.B2i32(E < 0)|base.B2i32(pM <= E) != 0 {
		goto ar
	}
	bG = pL + E<<6
	pN = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	dl = int32(*(*int16)(unsafe.Add(a, uint32(bG)+4)))
	if dl < 0 {
		goto ia
	}
	aG = dl >> 5
ib:
	if aG == 0 {
		goto ar
	}
	pO = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	if dl&2 != 0 {
		goto ic
	}
	hO = pO
id:
	hP = 0
	if hP < aG {
		goto ie
	}
	hQ = hP
ig:
	m.StepsLeft = b - 1
	pP = Fn8749(m, l1, hO, aG>>31&aG, hQ)
	a = m.M
	b = m.StepsLeft
ar:
	e = aW
	goto a
ia:
	aG = pN
	goto ib
ic:
	hO = bG + 6
	goto id
ie:
	hQ = aG
	goto ig
cj:
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	pV = *(*int32)(unsafe.Add(a, uint32(hV)+260))
	pW = *(*int32)(unsafe.Add(a, uint32(hV)+264))
	if base.B2i32(E < 0)|base.B2i32(pW <= E) != 0 {
		goto as
	}
	bI = pV + E<<6
	pX = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	dn = int32(*(*int16)(unsafe.Add(a, uint32(bI)+4)))
	if dn < 0 {
		goto ih
	}
	aI = dn >> 5
ii:
	if aI == 0 {
		goto as
	}
	pY = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if dn&2 != 0 {
		goto ij
	}
	hW = pY
ik:
	hX = 0
	if hX < aI {
		goto il
	}
	hY = hX
im:
	m.StepsLeft = b - 1
	pZ = Fn8749(m, l1, hW, aI>>31&aI, hY)
	a = m.M
	b = m.StepsLeft
as:
	e = aW
	goto a
ck:
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	pQ = *(*int32)(unsafe.Add(a, uint32(hR)+252))
	pR = *(*int32)(unsafe.Add(a, uint32(hR)+256))
	if base.B2i32(E < 0)|base.B2i32(pR <= E) != 0 {
		goto at
	}
	bH = pQ + E<<6
	pS = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	dm = int32(*(*int16)(unsafe.Add(a, uint32(bH)+4)))
	if dm < 0 {
		goto in
	}
	aH = dm >> 5
io:
	if aH == 0 {
		goto at
	}
	pT = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	if dm&2 != 0 {
		goto ip
	}
	hS = pT
iq:
	hT = 0
	if hT < aH {
		goto ir
	}
	hU = hT
is:
	m.StepsLeft = b - 1
	pU = Fn8749(m, l1, hS, aH>>31&aH, hU)
	a = m.M
	b = m.StepsLeft
at:
	e = aW
	goto a
in:
	aH = pS
	goto io
ip:
	hS = bH + 6
	goto iq
ir:
	hU = aH
	goto is
ih:
	aI = pX
	goto ii
ij:
	hW = bI + 6
	goto ik
il:
	hY = aI
	goto im
bX:
	p0 = *(*int32)(unsafe.Add(a, uint32(l6)))
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+124))
	m.StepsLeft = b - 1
	m.T0[p1].(func(*base.Module, int32, int32))(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	h0 = 98
	h1 = 97
	p2 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < p2 {
		l = h1
		p = h0
		goto c
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if h2&20 == 4 {
		goto it
	}
	h3 = -12
iu:
	h4 = h3&h2 | 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(h4)
	h5 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < h5 {
		l = h1
		p = h0
		goto c
	}
	h6 = h5
	do = h4
	goto bY
it:
	h3 = -10
	goto iu
bZ:
	p3 = *(*int32)(unsafe.Add(a, uint32(l6)))
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+128))
	m.StepsLeft = b - 1
	m.T0[p4].(func(*base.Module, int32, int32))(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	dp = 98
	dq = 97
	p5 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < p5 {
		l = dq
		p = dp
		goto c
	}
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	h7 = p6 | 6
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(h7)
	h8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < h8 {
		l = dq
		p = dp
		goto c
	}
	h9 = dq
	bJ = dp
	dr = h8
	ds = h7
	goto b0
b1:
	p9 = *(*int32)(unsafe.Add(a, uint32(l6)))
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+124))
	m.StepsLeft = b - 1
	m.T0[qa].(func(*base.Module, int32, int32))(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	ia = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < ia {
		N = ia
		goto h
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if ib&20 == 4 {
		goto iv
	}
	ic = -12
iw:
	id = ic&ib | 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(id)
	dt = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < dt {
		N = dt
		goto h
	}
	ie = dt
	ig = id
	goto b2
iv:
	ic = -10
	goto iw
b3:
	qb = *(*int32)(unsafe.Add(a, uint32(l6)))
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+128))
	m.StepsLeft = b - 1
	m.T0[qc].(func(*base.Module, int32, int32))(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	ih = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < ih {
		N = ih
		goto h
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	qe = qd | 6
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(qe)
	du = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < du {
		N = du
		goto h
	}
	qf = *(*int32)(unsafe.Add(a, uint32(l6)+52))
	if qf != 0 {
		l = 97
		p = bJ
		goto c
	}
	N = du
	goto h
b4:
	ii = 0
	if ii < N {
		C = ii
		goto f
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if ij&1 == 0 {
		goto ix
	}
	ip = ij
iy:
	if ip&2 == 0 {
		goto iz
	}
iA:
	qs = *(*int32)(unsafe.Add(a, uint32(l6)+56))
	if qs != 0 {
		l = 97
		p = 98
		goto c
	}
	goto b5
ix:
	qi = *(*int32)(unsafe.Add(a, uint32(l6)))
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+124))
	m.StepsLeft = b - 1
	m.T0[qj].(func(*base.Module, int32, int32))(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	ik = 0
	qk = *(*int32)(unsafe.Add(a, uint32(l7)))
	if ik < qk {
		C = ik
		goto f
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if il&20 == 4 {
		goto iB
	}
	im = -12
iC:
	in = im&il | 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(in)
	io = 0
	ql = *(*int32)(unsafe.Add(a, uint32(l7)))
	if io < ql {
		C = io
		goto f
	}
	ip = in
	goto iy
iB:
	im = -10
	goto iC
iz:
	qm = *(*int32)(unsafe.Add(a, uint32(l6)))
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+128))
	m.StepsLeft = b - 1
	m.T0[qn].(func(*base.Module, int32, int32))(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	iq = 0
	qo = *(*int32)(unsafe.Add(a, uint32(l7)))
	if iq < qo {
		C = iq
		goto f
	}
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	qq = qp | 6
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(qq)
	ir = 0
	qr = *(*int32)(unsafe.Add(a, uint32(l7)))
	if ir < qr {
		C = ir
		goto f
	}
	goto iA
b6:
	qt = *(*int32)(unsafe.Add(a, uint32(l6)))
	qu = *(*int32)(unsafe.Add(a, uint32(qt)+124))
	m.StepsLeft = b - 1
	m.T0[qu].(func(*base.Module, int32, int32))(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	iu = 0
	qv = *(*int32)(unsafe.Add(a, uint32(l7)))
	if iu < qv {
		C = iu
		goto f
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if iv&20 == 4 {
		goto iD
	}
	iw = -12
iE:
	ix = iw&iv | 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(ix)
	iy = 0
	qw = *(*int32)(unsafe.Add(a, uint32(l7)))
	if iy < qw {
		C = iy
		goto f
	}
	iz = ix
	goto b7
iD:
	iw = -10
	goto iE
b8:
	qx = *(*int32)(unsafe.Add(a, uint32(l6)))
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+128))
	m.StepsLeft = b - 1
	m.T0[qy].(func(*base.Module, int32, int32))(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	iA = 0
	qz = *(*int32)(unsafe.Add(a, uint32(l7)))
	if iA < qz {
		C = iA
		goto f
	}
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	qB = qA | 6
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(qB)
	iB = 0
	qC = *(*int32)(unsafe.Add(a, uint32(l7)))
	if iB < qC {
		C = iB
		goto f
	}
	goto b9
ca:
	aX = qF
	goto cb
cc:
	qG = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+4)))
	if iH&2 != 0 {
		goto iF
	}
	iI = qG
iG:
	qH = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	iJ = base.I32_extend16_s(iH)
	if iJ < 0 {
		goto iH
	}
	bK = iJ >> 5
iI:
	if dv < bK {
		goto iJ
	}
	dw = bK
iK:
	iK = bK - dw
	if aX < iK {
		goto iL
	}
	iL = iK
iM:
	iM = 0
	if iM <= aX {
		goto iN
	}
	iN = iM
iO:
	m.StepsLeft = b - 1
	qI = Fn8749(m, l1, iI, dw, iN)
	a = m.M
	b = m.StepsLeft
	goto cd
iF:
	iI = aJ + 6
	goto iG
iH:
	bK = qH
	goto iI
iJ:
	dw = dv
	goto iK
iL:
	iL = aX
	goto iM
iN:
	iN = iL
	goto iO
ce:
	iO = k
	goto cf
bP:
	qK = *(*int32)(unsafe.Add(a, uint32(l6)))
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+124))
	m.StepsLeft = b - 1
	m.T0[qL].(func(*base.Module, int32, int32))(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	dz = 0
	qM = *(*int32)(unsafe.Add(a, uint32(l7)))
	if dz < qM {
		je = dz
		goto M
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if iQ&20 == 4 {
		goto iP
	}
	iR = -12
iQ:
	iS = 1
	iT = iR&iQ | iS
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(iT)
	qN = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < qN {
		q = 1
		r = iS
		o = dz
		goto d
	}
	iU = iT
	goto bQ
iP:
	iR = -10
	goto iQ
bR:
	qO = *(*int32)(unsafe.Add(a, uint32(l6)))
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+128))
	m.StepsLeft = b - 1
	m.T0[qP].(func(*base.Module, int32, int32))(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	dA = 0
	iV = 1
	qQ = *(*int32)(unsafe.Add(a, uint32(l7)))
	if dA < qQ {
		goto iR
	}
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	qS = qR | 6
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(qS)
	qT = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < qT {
		q = iV
		r = 1
		o = dA
		goto d
	}
	goto bS
iR:
	q = iV
	r = 1
	o = dA
	goto d
bT:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if iW&1 != 0 {
		i0 = iW
		goto au
	}
	qV = *(*int32)(unsafe.Add(a, uint32(l6)))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+124))
	m.StepsLeft = b - 1
	m.T0[qW].(func(*base.Module, int32, int32))(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	qX = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < qX {
		je = F
		goto M
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if iX&20 == 4 {
		goto iS
	}
	iY = -12
iT:
	iZ = iY&iX | 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(iZ)
	qY = *(*int32)(unsafe.Add(a, uint32(l7)))
	if qY <= 0 {
		i0 = iZ
		goto au
	}
	q = u
	r = u
	o = F
	goto d
au:
	if i0&2 != 0 {
		goto av
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(l6)))
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+128))
	m.StepsLeft = b - 1
	m.T0[q0].(func(*base.Module, int32, int32))(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	q1 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < q1 {
		q = u
		r = u
		o = F
		goto d
	}
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	q3 = q2 | 6
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(q3)
	q4 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if q4 <= 0 {
		goto av
	}
	q = u
	r = u
	o = F
	goto d
iS:
	iY = -10
	goto iT
av:
	q5 = *(*int32)(unsafe.Add(a, uint32(l6)+52))
	T = base.B2i32(q5 == 0)
	goto bU
N:
	if i5&2 == 0 {
		goto iU
	}
iV:
	rh = *(*int32)(unsafe.Add(a, uint32(l6)+56))
	q = T
	r = base.B2i32(rh == 0)
	o = F
	goto d
bV:
	i3 = -10
	goto bW
iU:
	rb = *(*int32)(unsafe.Add(a, uint32(l6)))
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+128))
	m.StepsLeft = b - 1
	m.T0[rc].(func(*base.Module, int32, int32))(m, l6, l7)
	a = m.M
	b = m.StepsLeft
	rd = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < rd {
		q = T
		r = u
		o = F
		goto d
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	rf = re | 6
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(rf)
	rg = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < rg {
		q = T
		r = u
		o = F
		goto d
	}
	goto iV
bw:
	i6 = k
	goto bx
bN:
	i7 = k
	goto bO
bL:
	if ja&4 == 0 {
		goto H
	}
	rl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	jb = rl - 4
	rm = *(*int32)(unsafe.Add(a, uint32(jb)))
	jc = rm - 1
	*(*int32)(unsafe.Add(a, uint32(jb))) = jc
	if jc != 0 {
		goto H
	}
	rn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	jd = rn - 4
	if jd == 25542640 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, jd)
	a = m.M
	b = m.StepsLeft
H:
	ro = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(ro)
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
	goto A
z:
	ru = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	rv = *(*int32)(unsafe.Add(a, uint32(ru+a1)))
	jh = *(*int32)(unsafe.Add(a, uint32(aY+o<<2+4)))
	bM = jh
	H = rv + jh<<6
	goto y
L:
	if 1 < uint32(dE) {
		bM = dE
		H = 0
		goto y
	}
	goto z
bI:
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if rq == 0 {
		goto J
	}
	goto z
aR:
	a0 = rw
	goto aS
aT:
	rx = *(*int32)(unsafe.Add(a, uint32(H)+16))
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	if jk&2 != 0 {
		goto iW
	}
	jl = rx
iX:
	ry = *(*int32)(unsafe.Add(a, uint32(H)+8))
	jm = base.I32_extend16_s(jk)
	if jm < 0 {
		goto iY
	}
	bN = jm >> 5
iZ:
	if dF < bN {
		goto i0
	}
	dG = bN
i1:
	jn = bN - dG
	if a0 < jn {
		goto i2
	}
	jo = jn
i3:
	jp = 0
	if jp <= a0 {
		goto i4
	}
	jq = jp
i5:
	m.StepsLeft = b - 1
	rz = Fn8749(m, l1, jl, dG, jq)
	a = m.M
	b = m.StepsLeft
	goto aU
iW:
	jl = H + 6
	goto iX
iY:
	bN = ry
	goto iZ
i0:
	dG = dF
	goto i1
i2:
	jo = a0
	goto i3
i4:
	jq = jo
	goto i5
aV:
	jr = k
	goto aW
aO:
	jz = k
	goto aP
aK:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+uint32(_consts[66]))))
	if jB == 255 {
		goto i6
	}
	jC = jB
i7:
	jD = base.I32_extend8_s(jC)
	goto aL
i6:
	jC = 38
	goto i7
aM:
	jF = rI
	goto aN
}
