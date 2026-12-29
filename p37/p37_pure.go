//go:build !arm64 && !amd64

package p37

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p36"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn1180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cT, h2, G, aA, Z, cU, cV, cW, cX, cY, h3, H, bk, aB, aa, cZ float64
	var c0, c1, c2, c3 float64
	var h4, c, B, h5, h6, h7, c4, h8, h9, ia, ab, ib, ic, id, ie, ig int32
	var c5, c6, ih, ii, ac, ad, c7, y, ij, ik, il, im, in, c8, c9, io int32
	var da, ip, T, bl, db, dc, iq, dd, ir, is, bm, it, iu, de, iv, iw int32
	var ix, iy, iz, iA, ae, iB, iC, iD, aC, aD, iE, C, iF, iG, aE, af int32
	var iH, iI, bn, iJ, iK, df, iL, dg, aF, aG, iM, dh, di, iN, iO, iP int32
	var iQ, iR, iS, iT, ag, iU, D, iV, iW, dj, bo, bp, iX, iY, dk, iZ int32
	var dl, i0, i1, dm, bq, i2, i3, dn, br, bs, bt, i4, i5, i6, do, dp int32
	var dq, dr, bu, i7, bv, i8, i9, ja, ah, jb, jc, ds, dt, jd, l, je int32
	var du, jf, jg, aH, jh, dv, ji, jj, bw, jk, jl, dw, jm, dx, dy, jn int32
	var jo, dz, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, dA, dB, bx int32
	var dC, by, jA, jB, jC, jD, jE, jF, I, jG, dD, jH, J, ai, jI, dE int32
	var dF, dG, jJ, dH, dI, dJ, jK, dK, dL, dM, dN, jL, jM, dO, dP, bz int32
	var jN, jO, jP, jQ, jR, jS, aI, jT, jU, dQ, jV, jW, dR, o, aJ, dS int32
	var bA, jX, jY, bB, aj, jZ, j0, j1, dT, dU, j2, j3, j4, j5, j6, dV int32
	var j7, j8, ak, bC, dW, dX, aK, bD, aL, j9, ka, kb, bE, kc, kd, dY int32
	var ke, bF, E, kf, dZ, d0, kg, bG, d1, kh, al, aM, ki, bH, kj, kk int32
	var kl, km, kn, ko, kp, kq, kr, d2, ks, d3, d4, aN, bI, bJ, kt, bK int32
	var d5, d6, ku, aO, am, aP, d7, d8, kv, kw, d9, ea, kx, ky, aQ, aR int32
	var kz, eb, kA, kB, kC, ec, ed, ee, ef, bL, bM, kD, kE, eg, kF, aS int32
	var eh, kG, i, aT, K, ei, bN, U, ej, kH, kI, ek, bO, bP, bQ, el int32
	var kJ, kK, kL, kM, kN, em, aU, bR, kO, en, bS, bT, kP, kQ, eo, ep int32
	var eq, er, kR, kS, bU, kT, kU, es, et, eu, kV, ev, ew, ex, kW, ey int32
	var kX, ez, V, n, kY, kZ, eA, bV, bW, k0, eB, k1, eC, eD, k2, k3 int32
	var eE, k4, k5, k6, k7, eF, r, eG, eH, k8, k9, la, lb, eI, lc, ld int32
	var le, lf, lg, lh, li, lj, eJ, lk, ll, lm, eK, ln, bX, bY, lo, eL int32
	var eM, lp, lq, eN, lr, ls, eO, eP, an, lt, eQ, eR, lu, eS, L, z int32
	var eT, bZ, F, b0, lv, eU, N, aV, lw, eV, eW, b1, lx, eX, eY, ly int32
	var eZ, e0, b2, lz, e1, e2, aW, aX, lA, lB, lC, e3, e4, lD, e5, e6 int32
	var lE, lF, e7, lG, lH, b3, aY, lI, lJ, aZ, a0, e8, lK, lL, lM, lN int32
	var b4, lO, e9, fa, h, fb, lP, lQ, lR, fc, a1, fd, fe, ff, fg, lS int32
	var lT, fh, W, O, b5, ao, b6, b7, fi, a2, ap, fj, b8, b9, fk, fl int32
	var fm, fn, ca, fo, cb, a3, cc, aq, fp, fq, fr, fs, ft, ar, fu, fv int32
	var fw, fx, fy, fz, fA, as, cd, a4, ce, A, cf, cg, ch, at, fB, fC int32
	var ci, cj, fD, lU, ck, fE, fF, cl, fG, fH, fI, cm, cn, lV, fJ, au int32
	var av, a5, a6, co, a7, fK, fL, fM, fN, fO, cp, fP, lW, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, cq, cr, fY, lX, cs, fZ, f0, f1, f2, ct, f3 int32
	var cu, lY, f4, f5, f6, f7, f8, f9, s, t, lZ, ga, l3, gb, l4, gc int32
	var l5, gd, l6, ge, l7, gf, l8, gg, l9, gh, gi, cv, cw, X, a8, aw int32
	var cx, ma, gj, a9, cy, gk, mb, mc, md, ba, me, gl, mf, bb, mg, bc int32
	var P, bd, be, mh, mi, mj, gm, mk, gn, bf, gp, gq, gr, gs, ml, gt int32
	var gu, cz, gv, mm, gw, gx, mn, cA, gy, gz, mo, mp, mq, gA, f, mr int32
	var g, gB, d, ms, mt, gC, cB, mu, mv, mw, gD, mx, my, cC, mz, gE int32
	var gF, gG, gH, mA, mB, cD, mC, gI, gJ, gK, gL, mD, mE, cE, mF, gM int32
	var gN, gO, cF, mG, gP, gQ, gR, gS, mH, mI, bg, mJ, gT, gU, gV, mK int32
	var gW, gX, gY, gZ, mL, mM, cG, mN, g0, g1, g2, bh, mO, g3, g4, g5 int32
	var mP, g6, g7, g8, g9, mQ, mR, ax, mS, ha, hb, hc, mT, hd, he, hf int32
	var mU, hg, hh, hi, hj, mV, mW, u, hk, mX, hl, mY, mZ, hm, hn, cH int32
	var m0, m1, Y, ho, hp, cI, Q, ay, m2, m3, p, v, m4, m5, bi, cJ int32
	var cK, cL, cM, m6, m7, m8 int32
	var cN, hq, m9, na, k, R, cO, hr, hs, ht, hu, hv, w, S, cP, hw int64
	var hx, hy, hz, hA, e, j, hB, nb, nc, hC, hD, hE, hF, hG, nd, cQ int64
	var bj, hH, hI, ne, nf, x, hJ, hK, cR, hL, hM, hN, hO, ng, q, az int64
	var hP, hQ, cS, nh, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, ni int64
	_, _, _, _ = h9, ic, kY, m6
	cT = float64(0)
	h4 = m.G0
	c = h4 - 128
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	if B != 0 {
		goto ak
	}
al:
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hq = cN & -4294967296
	if hq == -498216206336 {
		goto am
	}
	if cN&-17179869184 == -532575944704 {
		goto an
	}
	m.StepsLeft = b - 1
	ii = Fn6871(m, l0, l2+8)
	a = m.M
	b = m.StepsLeft
	ac = ii
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	ad = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c7
	if ac == 0 {
		goto ap
	}
	y = c + 24
	ij = *(*int32)(unsafe.Add(a, uint32(ac)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	if il == 25358736 {
		goto aq
	}
	m.StepsLeft = b - 1
	in = Fn1138(m, l0, y, c+8)
	a = m.M
	b = m.StepsLeft
	if in != 0 {
		goto I
	}
	p = c
	v = 0
a:
	m4 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	m5 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bi = p
	cJ = v
	cK = m5
	cL = m4
J:
	*(*int32)(unsafe.Add(a, uint32(cL))) = cK
	cM = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	if cM != 0 {
		goto ar
	}
as:
	m.G0 = bi + 128
	m.StepsLeft = b
	return cJ
ak:
	h5 = 8506399
	h6 = 8520976
	h7 = c + 28
	c4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+8))))
	h8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(h8) <= uint32(c4) {
		goto at
	}
au:
	h9 = 4
	ia = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+4))))
	ab = ia + c4*40
	ib = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ab))), uint32(h5))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ab)+4)), uint32(h6))
	ic = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ab)+8)), uint32(h7))
	id = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ab)+32)), uint32(id))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ab)+24)), uint32(ib))
	ie = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+8))))
	ig = ie + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+8)), uint32(ig))
	goto al
at:
	m.StepsLeft = b - 1
	Fn5250(m, B)
	a = m.M
	b = m.StepsLeft
	goto au
am:
	ac = base.I32_wrap_i64(cN)
	goto ao
an:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8428180
	if hq == -532575944704 {
		goto av
	}
	c5 = 8529440
aw:
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c, 1)
	a = m.M
	b = m.StepsLeft
	c6 = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c6
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 16
	bi = c
	cJ = 0
	cK = ih
	cL = c6
	goto J
av:
	c5 = 8480040
	goto aw
ap:
	bi = c
	cJ = 0
	cK = c7
	cL = ad
	goto J
I:
	if l1 == 0 {
		goto ax
	}
	k = *(*int64)(unsafe.Add(a, uint32(c)+8))
	c8 = l2 + 16
	R = *(*int64)(unsafe.Add(a, uint32(c8)))
	cO = R & -4294967296
	if cO == -523986010112 {
		w = 0
		goto i
	}
	if cO == -541165879296 {
		goto ay
	}
	if uint64(R) < 18446743528248705024 {
		goto az
	}
	if cO != -489626271744 {
		goto K
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(R))))
	if c9&2048 == 0 {
		goto K
	}
	Z = base.F64_convert_i32_u(int32(uint32(c9) >> 16))
m:
	cU = base.F64_convert_i64_u(k)
	if base.F64_lt(cU, Z) != 0 {
		goto aA
	}
	cV = Z
aB:
	w = base.I64_trunc_sat_f64_u(cV)
i:
	if l1 == 1 {
		e = k
		j = w
		goto d
	}
	S = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	cP = S & -4294967296
	if cP == -523986010112 {
		e = k
		j = w
		goto d
	}
	if cP == -541165879296 {
		goto aC
	}
	if uint64(S) < 18446743528248705024 {
		goto aD
	}
	if cP != -489626271744 {
		goto L
	}
	da = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(S))))
	if da&2048 == 0 {
		goto L
	}
	aa = base.F64_convert_i32_u(int32(uint32(da) >> 16))
n:
	cZ = base.F64_convert_i64_u(k)
	if base.F64_lt(cZ, aa) != 0 {
		goto aE
	}
	c0 = aa
aF:
	e = base.I64_trunc_sat_f64_u(c0)
	j = w
d:
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(T)))
	db = *(*int32)(unsafe.Add(a, uint32(bl)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+4)))
	if iq&48 != 0 {
		goto aG
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+4)))
	if i7&16 == 0 {
		goto b
	}
e:
	if uint64(j) < uint64(e) {
		goto aH
	}
	q = e
aI:
	az = e - q
	if 4294967296 <= uint64(az) {
		goto aJ
	}
	o = base.I32_wrap_i64(az)
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 4294967295 < uint64(e) {
		bE = aJ
		goto M
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bA = *(*int32)(unsafe.Add(a, uint32(dS)))
	jX = *(*int32)(unsafe.Add(a, uint32(bA)))
	if jX != 25358736 {
		goto o
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	bB = jY - 16
	aj = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if aj != jZ {
		goto N
	}
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if j0&128 != 0 {
		goto N
	}
	if uint64(e) <= uint64(base.I64_extend_i32_u(aj)) {
		ak = aj
		goto p
	}
N:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+8)))
	if j1&4 != 0 {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if dT == 0 {
		ak = aj
		goto p
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2+56)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+36))
	if dT != j4 {
		goto o
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(dU)+1152))
	if j5 == 0 {
		ak = aj
		goto p
	}
o:
	m.StepsLeft = b - 1
	j6 = Fn1136(m, aJ)
	a = m.M
	b = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j6 != 0 {
		bE = dV
		goto M
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7-12)))
	ak = j8
p:
	bC = base.I32_wrap_i64(q)
	dW = ak - bC
	if uint32(o) < uint32(dW) {
		goto aK
	}
	dX = dW
aL:
	if uint32(bC) < uint32(ak) {
		goto aM
	}
	aK = 0
aN:
	bD = 0
	m.StepsLeft = b - 1
	aL = Fn1181(m, l0, aK, bD, bD)
	a = m.M
	b = m.StepsLeft
	if aL == bD {
		p = c
		v = 0
		goto a
	}
	if o < 0 {
		goto aO
	}
aP:
	ka = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	*(*int32)(unsafe.Add(a, uint32(ka-4))) = o
	if aK != 0 {
		goto aQ
	}
aR:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(aL) | -498216206336
	p = c
	v = 1
	goto a
aq:
	im = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	m9 = int64(*(*uint32)(unsafe.Add(a, uint32(im-4))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = m9
	goto I
ax:
	na = *(*int64)(unsafe.Add(a, uint32(c)+8))
	e = na
	j = 0
	goto d
aS:
	ht = 0
	hu = k - (ht-R)&4294967295
	if uint64(hu) <= uint64(k) {
		goto aT
	}
	hv = ht
aU:
	w = hv
	goto i
ay:
	if R&2147483648 != 0 {
		goto aS
	}
	hr = R & 2147483647
	if uint64(k) < uint64(hr) {
		goto aV
	}
	hs = hr
aW:
	w = hs
	goto i
aV:
	hs = k
	goto aW
aX:
	p = c
	v = 0
	goto a
aY:
	cW = float64(0)
	cX = base.F64_add(aA, base.F64_convert_i64_u(k))
	if base.F64_lt(cX, cW) != 0 {
		goto aZ
	}
	cY = cX
a0:
	w = base.I64_trunc_sat_f64_u(cY)
	goto i
az:
	G = base.F64_reinterpret_i64(R)
a1:
	if base.F64_eq(G, float64(0)) != 0 {
		Z = cT
		goto m
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(G)&9223372036854775807) {
		goto a2
	}
	aA = base.F64_add(base.F64_trunc(G), float64(0))
a3:
	if base.F64_ge(aA, float64(0)) == 0 {
		goto aY
	}
	Z = aA
	goto m
K:
	m.StepsLeft = b - 1
	io = Fn1672(m, l0, c8, c - -64)
	a = m.M
	b = m.StepsLeft
	if io == 0 {
		goto aX
	}
	h2 = *(*float64)(unsafe.Add(a, uint32(c)+64))
	G = h2
	goto a1
a2:
	if base.F64_eq(G, G) != 0 {
		aA = G
		goto a3
	}
	Z = cT
	goto m
aA:
	cV = cU
	goto aB
aZ:
	cY = cW
	goto a0
aT:
	hv = hu
	goto aU
a4:
	hy = 0
	hz = k - (hy-S)&4294967295
	if uint64(hz) <= uint64(k) {
		goto a5
	}
	hA = hy
a6:
	e = hA
	j = w
	goto d
aC:
	if S&2147483648 != 0 {
		goto a4
	}
	hw = S & 2147483647
	if uint64(k) < uint64(hw) {
		goto a7
	}
	hx = hw
a8:
	e = hx
	j = w
	goto d
a7:
	hx = k
	goto a8
a9:
	p = c
	v = 0
	goto a
ba:
	c1 = float64(0)
	c2 = base.F64_add(aB, base.F64_convert_i64_u(k))
	if base.F64_lt(c2, c1) != 0 {
		goto bb
	}
	c3 = c2
bc:
	e = base.I64_trunc_sat_f64_u(c3)
	j = w
	goto d
aD:
	H = base.F64_reinterpret_i64(S)
bd:
	bk = float64(0)
	if base.F64_eq(H, bk) != 0 {
		aa = bk
		goto n
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(H)&9223372036854775807) {
		goto be
	}
	aB = base.F64_add(base.F64_trunc(H), float64(0))
bf:
	if base.F64_ge(aB, float64(0)) == 0 {
		goto ba
	}
	aa = aB
	goto n
L:
	m.StepsLeft = b - 1
	ip = Fn1672(m, l0, l2+24, c - -64)
	a = m.M
	b = m.StepsLeft
	if ip == 0 {
		goto a9
	}
	h3 = *(*float64)(unsafe.Add(a, uint32(c)+64))
	H = h3
	goto bd
be:
	if base.F64_eq(H, H) != 0 {
		aB = H
		goto bf
	}
	aa = bk
	goto n
aE:
	c0 = cZ
	goto aF
bb:
	c3 = c1
	goto bc
a5:
	hA = hz
	goto a6
b:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bv
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 84
	hG = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = hG
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = hG
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l0 + 56
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 112
	nd = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = nd | -498216206336
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = i9
	cQ = e - j
	if uint64(cQ) <= uint64(e) {
		goto bg
	}
	bj = 0
bh:
	if uint64(bj) < 2147483648 {
		goto bi
	}
	hH = base.I64_reinterpret_f64(base.F64_convert_i64_u(bj))
bj:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = hH
	ja = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 48
	ah = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ah
	hI = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = hI
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[0])))
	ds = jc + 68
	dt = 56
	jd = m.G0
	l = jd - 32
	m.G0 = l
	je = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l + 8
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = hI
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = je
	du = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	jf = *(*int32)(unsafe.Add(a, uint32(du)+72))
	jg = *(*int32)(unsafe.Add(a, uint32(jf+dt)))
	aH = *(*int32)(unsafe.Add(a, uint32(jg)+844))
	jh = *(*int32)(unsafe.Add(a, uint32(ds)))
	m.StepsLeft = b - 1
	Fn6985(m, l+24, aH, l0, jh)
	a = m.M
	b = m.StepsLeft
	dv = l + 16
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(l)+28)))
	if ji != 0 {
		goto bk
	}
	dy = 0
	m.StepsLeft = b - 1
	jn = Fn6640(m, l0, du+72, ds, dv)
	a = m.M
	b = m.StepsLeft
	if jn == dy {
		dz = dy
		goto bl
	}
bm:
	m.StepsLeft = b - 1
	jo = Fn5157(m, l0, dv, 8637704, c - -64, c+dt, 0)
	a = m.M
	b = m.StepsLeft
	dz = jo
bl:
	jp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	jq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jq
	m.G0 = l + 32
	if dz == 0 {
		goto bn
	}
	nf = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*uint32)(unsafe.Add(a, uint32(c)+40)) = uint32(nf)
	jv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(c)+84))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jy
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = -523986010112
	jz = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = jz
	dA = c + 40
	if uint64(j) < uint64(e) {
		goto bo
	}
	hO = 0
bp:
	m.StepsLeft = b - 1
	jS = Fn1146(m, l0, dA, hO)
	a = m.M
	b = m.StepsLeft
	if jS != 0 {
		goto bq
	}
	aI = 0
q:
	jT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jU = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jU
	dQ = aI
br:
	jV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jW
	p = c
	v = dQ
	goto a
bs:
	if hD == -523986010112 {
		goto e
	}
	goto b
aG:
	if dc != 25358736 {
		goto e
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ir = *(*int32)(unsafe.Add(a, uint32(dd)+1048))
	if ir != 0 {
		ae = T
		goto j
	}
	is = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	bm = *(*int32)(unsafe.Add(a, uint32(is+56)))
	it = *(*int32)(unsafe.Add(a, uint32(bm)+872))
	if bl == it {
		goto e
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bm)+32))
	if iu == 0 {
		ae = T
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(bm)+36))
	if de == 0 {
		ae = T
		goto j
	}
	iv = *(*int32)(unsafe.Add(a, uint32(db)+8))
	if iv != de {
		ae = T
		goto j
	}
	iw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[0])))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+236))
	m.StepsLeft = b - 1
	Fn6986(m, c - -64, T, iy)
	a = m.M
	b = m.StepsLeft
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if iz == 0 {
		goto e
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ae = iA
j:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = -523986010112
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[0])))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+236))
	aC = c - -64
	aD = 0
	iE = m.G0
	C = iE - 16
	m.G0 = C
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(aD)
	m.StepsLeft = b - 1
	iF = Fn6859(m, l0, ae, iD, C+12, C)
	a = m.M
	b = m.StepsLeft
	if iF == aD {
		aF = aD
		goto r
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if iG == 0 {
		goto bt
	}
	hB = *(*int64)(unsafe.Add(a, uint32(C)))
	aE = base.I32_wrap_i64(hB)
	af = *(*int32)(unsafe.Add(a, uint32(C)+12))
	switch base.I32_wrap_i64(int64(uint64(hB)>>32))&255 - 3 {
	case 0:
		goto bu
	case 1:
		goto bv
	default:
	}
	if aE&24 != 0 {
		aF = aD
		goto r
	}
	bn = int32(uint32(aE) >> 8)
	iJ = *(*int32)(unsafe.Add(a, uint32(af)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	df = int32(uint32(iK)>>6) & 31
	if uint32(bn) < uint32(df) {
		goto bw
	}
	iL = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dg = iL + (bn-df)<<3
bx:
	nc = *(*int64)(unsafe.Add(a, uint32(dg)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = nc
O:
	aF = 1
r:
	m.G0 = C + 16
	if aF == 0 {
		goto b
	}
	hC = *(*int64)(unsafe.Add(a, uint32(c)+64))
	hD = hC & -4294967296
	if hD != -498216206336 {
		goto bs
	}
	aG = base.I32_wrap_i64(hC)
	iM = *(*int32)(unsafe.Add(a, uint32(aG)))
	dh = *(*int32)(unsafe.Add(a, uint32(iM)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	if base.B2i32(di != 25515568)&base.B2i32(di != 25515592) != 0 {
		goto b
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(aG+16))))
	if iN&96 != 0 {
		goto b
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aG+24)))
	if iO != 483 {
		goto b
	}
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	iQ = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	if iP != iQ {
		goto e
	}
	iR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[1])))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+20))
	ag = 0
	iU = m.G0
	D = iU - 16
	m.G0 = D
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(ag)
	m.StepsLeft = b - 1
	iV = Fn6859(m, l0, aG, iT|4, D+12, D)
	a = m.M
	b = m.StepsLeft
	if iV == ag {
		bs = ag
		goto P
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	switch iW {
	case 0:
		br = ag
		goto s
	case 1:
		goto by
	default:
		bs = ag
	}
P:
	m.G0 = D + 16
	if bs == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bt == 0 {
		goto b
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[0])))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+368))
	do = 0
	hE = *(*int64)(unsafe.Add(a, uint32(bt+16)))
	if hE&8 == 0 {
		bu = do
		goto Q
	}
	dp = base.I32_wrap_i64(hE)
	dq = 0
	if base.B2i32(dp&16 == dq)|base.B2i32(dp&96 == dq) != 0 {
		bu = do
		goto Q
	}
	hF = *(*int64)(unsafe.Add(a, uint32(bt+48)))
	if hF&-4294967296 == -489626271744 {
		goto bz
	}
	dr = 0
bA:
	bu = base.B2i32(dr == i6)
Q:
	if bu != 0 {
		goto e
	}
	goto b
bt:
	*(*int64)(unsafe.Add(a, uint32(aC))) = -523986010112
	goto O
bv:
	m.StepsLeft = b - 1
	iI = Fn6155(m, af, aE, aC)
	a = m.M
	b = m.StepsLeft
	aF = iI
	goto r
bu:
	iH = *(*int32)(unsafe.Add(a, uint32(af)+12))
	nb = *(*int64)(unsafe.Add(a, uint32(iH+aE<<3)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = nb
	goto O
bw:
	dg = af + bn<<3 + 16
	goto bx
s:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = br
	bs = 1
	goto P
by:
	dj = *(*int32)(unsafe.Add(a, uint32(D)))
	if dj&8 == 0 {
		goto t
	}
	bo = int32(uint32(dj) >> 8)
	bp = *(*int32)(unsafe.Add(a, uint32(D)+12))
	iX = *(*int32)(unsafe.Add(a, uint32(bp)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	dk = int32(uint32(iY)>>6) & 31
	if uint32(bo) < uint32(dk) {
		goto bB
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0+(bo-dk)<<3)))
	dm = *(*int32)(unsafe.Add(a, uint32(i1)))
	if dm == 0 {
		goto t
	}
	bq = dm
bC:
	i2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	dn = *(*int32)(unsafe.Add(a, uint32(i3)))
	if base.B2i32(dn == 25515568)|base.B2i32(dn == 25515592) != 0 {
		br = bq
		goto s
	}
t:
	br = 0
	goto s
bB:
	iZ = *(*int32)(unsafe.Add(a, uint32(bp+bo<<3+16)))
	dl = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if dl != 0 {
		bq = dl
		goto bC
	}
	goto t
bz:
	dr = base.I32_wrap_i64(hF)
	goto bA
bg:
	bj = cQ
	goto bh
bi:
	hH = bj | -541165879296
	goto bj
bk:
	jj = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bw = int32(uint32(jj) >> 8)
	jk = *(*int32)(unsafe.Add(a, uint32(aH)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+4))
	dw = int32(uint32(jl)>>6) & 31
	if uint32(bw) < uint32(dw) {
		goto bD
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	dx = jm + (bw-dw)<<3
bE:
	ne = *(*int64)(unsafe.Add(a, uint32(dx)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ne
	goto bm
bD:
	dx = aH + bw<<3 + 16
	goto bE
bn:
	jr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	js = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(jr))) = js
	jt = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(jt))) = ju
	dQ = bv
	goto br
bq:
	ng = int64(*(*uint32)(unsafe.Add(a, uint32(c)+40)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ng | -498216206336
	aI = 1
	goto q
u:
	aI = 0
	goto q
bo:
	dB = c + 72
	bx = l0 + 48
	dC = c + 56
	by = 1
	x = 0
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if jA == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	jB = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if jB != 0 {
		goto R
	}
	aI = 0
	goto q
bG:
	hO = cQ
	goto bp
R:
	m.StepsLeft = b - 1
	jC = Fn1139(m, l0, y, y, x+j, c+47, dB)
	a = m.M
	b = m.StepsLeft
	if jC == 0 {
		goto u
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if jD == 0 {
		goto bH
	}
bI:
	hN = x + 1
	if j-e+hN != 0 {
		by = by + 2
		x = hN
		goto bF
	}
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 2
	jE = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jE
	if uint64(x) <= 2147483647 {
		goto bJ
	}
	jF = m.G0
	I = jF - 48
	m.G0 = I
	if uint64(x) <= 4294967295 {
		goto bK
	}
	dD = I + 16
	if 10000000000 <= uint64(x) {
		goto bL
	}
	cR = x
	J = dD
bM:
	hL = 100000000
	hM = base.I64_div_u_s(cR, hL)
	ai = 1
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(hM)<<(uint(ai)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(jI)
	dE = base.I32_wrap_i64(cR - hM*hL)
	dF = 1000000
	dG = base.I32_div_u_s(dE, dF)
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32(dG<<(uint(ai)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(J)+2)) = uint16(jJ)
	dH = dE - dG*dF
	dI = 10000
	dJ = base.I32_div_u_s(dH, dI)
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(dJ<<(uint(ai)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(jK)
	dK = dH - dJ*dI
	dL = 65535
	dM = 100
	dN = base.I32_div_u_s(dK&dL, dM)
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(dN<<(uint(ai)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(J)+6)) = uint16(jL)
	jM = int32(*(*uint16)(unsafe.Add(a, uint32((dK-dN*dM)&dL<<(uint(ai)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(J)+8)) = uint16(jM)
	dO = J + 10
bN:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	dP = I + 16
	m.StepsLeft = b - 1
	bz = Fn6707(m, l0, dP, dO-dP, I+8)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto bO
	}
bP:
	m.G0 = I + 48
	if bz == 0 {
		jN = *(*int32)(unsafe.Add(a, uint32(c)+48))
		jO = *(*int32)(unsafe.Add(a, uint32(c)+52))
		*(*int32)(unsafe.Add(a, uint32(jN))) = jO
		goto u
	}
bQ:
	m.StepsLeft = b - 1
	jP = Fn6838(m, l0, dA, dC, dB, 1)
	a = m.M
	b = m.StepsLeft
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jR
	if jP == 0 {
		goto u
	}
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = by
	goto bQ
bK:
	m.StepsLeft = b - 1
	jG = Fn622(m, I+16, base.I32_wrap_i64(x))
	a = m.M
	b = m.StepsLeft
	dO = jG
	goto bN
bL:
	hJ = 10000000000
	hK = base.I64_div_u_s(x, hJ)
	m.StepsLeft = b - 1
	jH = Fn622(m, dD, base.I32_wrap_i64(hK))
	a = m.M
	b = m.StepsLeft
	cR = x - hK*hJ
	J = jH
	goto bM
bO:
	*(*int32)(unsafe.Add(a, uint32(dC))) = bz
	goto bP
aH:
	q = j
	goto aI
aJ:
	dR = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, dR, 1)
	a = m.M
	b = m.StepsLeft
	p = c
	v = dR
	goto a
M:
	kc = *(*int32)(unsafe.Add(a, uint32(bE)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	dY = *(*int32)(unsafe.Add(a, uint32(kd)))
	if base.B2i32(dY != 25454128)&base.B2i32(dY != 25454104) != 0 {
		goto S
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(bE+16))))
	if ke&5 != 0 {
		goto S
	}
	bF = 0
	m.StepsLeft = b - 1
	E = Fn1181(m, l0, o, bF, bF)
	a = m.M
	b = m.StepsLeft
	if E == bF {
		goto T
	}
	kf = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dZ = kf - 16
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	if uint32(o) < uint32(d0) {
		goto bR
	}
	d3 = dZ
bS:
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = o
	if o == 0 {
		goto T
	}
	d4 = 0
	aN = d4
	bI = d4
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	kt = *(*int32)(unsafe.Add(a, uint32(bJ+24)))
	bK = kt + (base.I32_wrap_i64(q)<<3 + 16) + aN
	hQ = *(*int64)(unsafe.Add(a, uint32(bK)))
	if hQ&-4294967296 != -506806140928 {
		aS = bK
		goto v
	}
	d5 = base.I32_wrap_i64(hQ)
	if uint32(d5) < 15 {
		aS = bK
		goto v
	}
	d6 = 16
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+d6))))
	if ku&d6 == 0 {
		goto bU
	}
	aO = d5 - 14
	am = *(*int32)(unsafe.Add(a, uint32(bJ+32)))
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	d8 = 48
	if d7&d8 == d8 {
		goto bV
	}
	d9 = 1023
	ea = int32(uint32(d7)>>11) & d9
	if ea != d9 {
		bM = ea
		goto U
	}
	kx = *(*int32)(unsafe.Add(a, uint32(aP)))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ky+5))))
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if aR == 0 {
		bL = aQ
		goto V
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eb = kz&15 - 1
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if kA&8 != 0 {
		goto bW
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aR+eb<<2)+44))
	ec = kC
bX:
	ed = int32(uint32(ec) >> 8)
	if ed == 16777215 {
		bL = aQ
		goto V
	}
	ee = ed + 1
	if uint32(aQ) < uint32(ee) {
		goto bY
	}
	ef = aQ
bZ:
	bL = ef
V:
	bM = bL
U:
	if uint32(bM) <= uint32(aO) {
		goto b0
	}
	kD = *(*int32)(unsafe.Add(a, uint32(am)))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+4))
	eg = int32(uint32(kE)>>6) & 31
	if uint32(aO) < uint32(eg) {
		goto b1
	}
	kF = *(*int32)(unsafe.Add(a, uint32(am)+8))
	aS = kF + (aO-eg)<<3
v:
	eh = *(*int32)(unsafe.Add(a, uint32(E)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(eh-16)))
	cS = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(aN+eh))) = cS
	if uint64(cS) < 18446743571198377984 {
		goto w
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cS)&-1048576)))
	if i == 0 {
		goto w
	}
	aT = 1
	K = bI + int32(uint32(kG)>>21)
	ei = *(*int32)(unsafe.Add(a, uint32(i)+188))
	bN = E | aT
	if ei != bN {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(K) < uint32(U) {
		goto b2
	}
	kI = *(*int32)(unsafe.Add(a, uint32(i)+196))
	ek = kI + U
	if uint32(ek) < uint32(K) {
		goto x
	}
	bO = K + aT
	bP = ek
b3:
	if uint32(K) < uint32(U) {
		goto b4
	}
	bQ = U
b5:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = bQ
	if uint32(bO) < uint32(bP) {
		goto b6
	}
	el = bO
b7:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = el - bQ
w:
	em = bI + 1
	if o != em {
		aN = aN + 8
		bI = em
		goto bT
	}
T:
	if E == 0 {
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(E) | -498216206336
	p = c
	v = 1
	goto a
aK:
	dX = o
	goto aL
aM:
	aK = dX
	goto aN
aO:
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn6676(m, j9+24248, l0)
	a = m.M
	b = m.StepsLeft
	goto aP
aQ:
	kb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn1182(m, aL, kb, bC, aK)
	a = m.M
	b = m.StepsLeft
	goto aR
S:
	aU = 0
	m.StepsLeft = b - 1
	bR = Fn1183(m, l0, o, aU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bR
	kO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	en = c + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = en
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = kO
	if bR == aU {
		Q = c
		ay = aU
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 4294967295 < uint64(e) {
		goto y
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bT)))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	eo = *(*int32)(unsafe.Add(a, uint32(kQ)+20))
	if eo == 0 {
		goto y
	}
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+28))
	if ep == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bR
	eq = c - -64
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eq
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = en
	m.StepsLeft = b - 1
	er = m.T0[ep].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, y, base.I32_wrap_i64(q), base.I32_wrap_i64(e), eq)
	a = m.M
	b = m.StepsLeft
	if er != 0 {
		goto b9
	}
ca:
	kR = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kS = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kS
	Q = c
	ay = er
k:
	m2 = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	m3 = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m3
	p = Q
	v = ay
	goto a
b0:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8617159
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8620856
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	kg = m.G1
	bG = o << 3
	d1 = d0 - o
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kh = *(*int32)(unsafe.Add(a, uint32(E)+12))
	hP = *(*int64)(unsafe.Add(a, uint32(kh+bG)))
	if uint64(hP) < 18446743571198377984 {
		goto g
	}
	al = base.I32_wrap_i64(hP)
	aM = al & -1048576
	ki = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ki != 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	kj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bH)+8))))
	if kj == 0 {
		goto g
	}
	kk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM+int32(uint32(al)>>6)&16380-192)))))
	if int32(uint32(kk)>>(uint(int32(uint32(al)>>3))%32))&1 != 0 {
		goto g
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+16)))
	if kl == 1 {
		goto cc
	}
cd:
	kp = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(al&-4096)+4)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn3508(m, kp, al, kr)
	a = m.M
	b = m.StepsLeft
g:
	d2 = d1 - 1
	if d2 != 0 {
		bG = bG + 8
		d1 = d2
		goto cb
	}
	ks = *(*int32)(unsafe.Add(a, uint32(E)+12))
	d3 = ks - 16
	goto bS
cc:
	km = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(km)+68))
	ko = *(*int32)(unsafe.Add(a, uint32(kg+172)))
	if kn != ko {
		goto g
	}
	goto cd
bV:
	kv = *(*int32)(unsafe.Add(a, uint32(am)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(kv-12)))
	bM = kw
	goto U
bW:
	kB = int32(*(*uint16)(unsafe.Add(a, uint32(aR+eb<<1)+36)))
	ec = kB
	goto bX
bY:
	ef = ee
	goto bZ
b1:
	aS = am + aO<<3 + 16
	goto v
x:
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if kJ != 1 {
		goto z
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bN&-1048576)))
	if kK != 0 {
		goto z
	}
	if ei != 0 {
		goto ce
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = aT
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = bN
	kM = *(*int32)(unsafe.Add(a, uint32(i)+172))
	kN = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(kM) < uint32(kN) {
		goto z
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
z:
	goto w
b2:
	ej = K + aT
	if uint32(ej) < uint32(U) {
		goto x
	}
	kH = *(*int32)(unsafe.Add(a, uint32(i)+196))
	bO = ej
	bP = kH + U
	goto b3
b4:
	bQ = K
	goto b5
b6:
	el = bP
	goto b7
cg:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	m.StepsLeft = b - 1
	kL = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if kL == 0 {
		goto cg
	}
	goto cf
b8:
	p = c
	v = 0
	goto a
y:
	bU = c + 40
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+4)))
	if base.B2i32(kT&16 == 0)|base.B2i32(uint64(az) < 1001) != 0 {
		goto W
	}
	kU = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if kU&4 == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 4
	es = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = es
	if 4294967295 < uint64(e) {
		goto h
	}
	et = bS
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+4)))
	if kV&16 == 0 {
		goto h
	}
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	if ex != 0 {
		goto ci
	}
cj:
	ey = *(*int32)(unsafe.Add(a, uint32(ew)+20))
	if ey != 0 {
		goto ck
	}
cl:
	ez = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if ez != 0 {
		et = ez
		goto ch
	}
	V = base.I32_wrap_i64(q)
	n = bS
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = base.B2i32(uint64(e) <= uint64(j))
	if uint64(e) <= uint64(j) {
		goto X
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(kZ-12)))
	if uint32(eA) <= uint32(V) {
		goto X
	}
	hR = base.I64_extend_i32_u(eA)
	if uint64(hR) < uint64(e) {
		goto cn
	}
	hS = e
co:
	bV = V << 3
	bW = V
	hT = q
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	hU = *(*int64)(unsafe.Add(a, uint32(k0+bV)))
	hV = hU & -4294967296
	if base.B2i32(base.I32_wrap_i64(hU) != 1)&base.B2i32(hV == -506806140928) != 0 {
		goto cq
	}
	if hV != -506806140928 {
		goto cr
	}
cs:
	hW = hT + 1
	if uint64(hW) < uint64(hS) {
		bV = bV + 8
		bW = bW + 1
		hT = hW
		goto cp
	}
X:
	k6 = *(*int32)(unsafe.Add(a, uint32(n)))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	eF = *(*int32)(unsafe.Add(a, uint32(k7)))
	if base.B2i32(uint32(eF) < 25493792)|base.B2i32(25494656 <= uint32(eF)) != 0 {
		goto l
	}
	r = c - -64
	eG = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if eG != 0 {
		goto ct
	}
	m.StepsLeft = b - 1
	k9 = Fn5319(m, n)
	a = m.M
	b = m.StepsLeft
	if k9 != 0 {
		goto cu
	}
	la = *(*int32)(unsafe.Add(a, uint32(n)+12))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(la-16))))
	if lb&8 == 0 {
		goto A
	}
	eI = *(*int32)(unsafe.Add(a, uint32(n+16)))
	lc = *(*int32)(unsafe.Add(a, uint32(eI)))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	if le != 25489056 {
		goto A
	}
	lf = *(*int32)(unsafe.Add(a, uint32(n+48)))
	if lf == 0 {
		goto A
	}
	lg = *(*int32)(unsafe.Add(a, uint32(eI+16)))
	lh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(lg)+8))))
	li = *(*int32)(unsafe.Add(a, uint32(n+32)))
	m.StepsLeft = b - 1
	lj = Fn5317(m, n)
	a = m.M
	b = m.StepsLeft
	eJ = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+5)) = uint16(eJ)
	lk = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(lk)
	*(*uint8)(unsafe.Add(a, uint32(r)+7)) = uint8(eJ)
	ll = base.I32_div_u_s(lh-li, lj)
	*(*int32)(unsafe.Add(a, uint32(r))) = ll
B:
	if uint64(e) <= uint64(j) {
		goto l
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if lm == 0 {
		goto l
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if uint32(eK) <= uint32(V) {
		goto l
	}
	hX = base.I64_extend_i32_u(eK)
	if uint64(hX) < uint64(e) {
		goto cv
	}
	hY = e
cw:
	ln = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bX = ln
	bY = V
	hZ = q
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if lo == bX {
		goto cy
	}
	eN = bX
cz:
	lr = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(lr+eN<<2))) = bY
	ls = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eO = 1
	eP = ls + eO
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eP
	h0 = hZ + 1
	if uint64(h0) < uint64(hY) {
		bX = eP
		bY = bY + eO
		hZ = h0
		goto cx
	}
l:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if lt&4 == 0 {
		b4 = an
		goto C
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eR = eQ & 15
	if eR == 0 {
		b4 = an
		goto C
	}
	lu = *(*int32)(unsafe.Add(a, uint32(an)+16))
	eS = 48
	L = eR
	z = lu
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = 1
	bZ = L - eT
	F = *(*int32)(unsafe.Add(a, uint32(z+L<<2)))
	if F&eT != 0 {
		goto cA
	}
	if F&6 != 0 {
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b0&512 == 0 {
		goto E
	}
	if b0&2048 != 0 {
		aX = int32(uint32(b0) >> 16)
		goto Y
	}
	lv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(F)))
	if eU&64 != 0 {
		goto cB
	}
	N = lv
cC:
	aV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if eU&1024 != 0 {
		goto cD
	}
	ly = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	eZ = (ly + 208) & 255
	if uint32(aV) < 2 {
		aW = eZ
		goto F
	}
	e0 = eZ
	b2 = N + 2
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lz = int32(*(*uint16)(unsafe.Add(a, uint32(b2))))
	e1 = e0*10 + (lz+208)&255
	e2 = b2 + 2
	if uint32(e2) < uint32(N+aV<<1) {
		e0 = e1
		b2 = e2
		goto cE
	}
	aW = e1
F:
	aX = aW
Y:
	h1 = base.I64_extend_i32_u(aX)
	if base.B2i32(uint64(h1) < uint64(q))|base.B2i32(uint64(e) <= uint64(h1)) != 0 {
		goto E
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if lA&8 != 0 {
		goto cF
	}
	lC = *(*int32)(unsafe.Add(a, uint32(z+bZ<<2)+44))
	e3 = lC
cG:
	if e3&24 != 0 {
		goto h
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if e4 == lD {
		goto cH
	}
	e7 = e4
cI:
	lG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(lG+e7<<2))) = aX
	lH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = lH + 1
E:
	if base.B2i32(eQ&eS != eS) == 0 {
		goto cJ
	}
	if L != 1 {
		L = bZ
		goto D
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if lL&16 == 0 {
		goto Z
	}
	lM = *(*int32)(unsafe.Add(a, uint32(z)+36))
	L = 8
	z = lM
	goto D
b9:
	nh = int64(*(*uint32)(unsafe.Add(a, uint32(c)+40)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = nh | -498216206336
	goto ca
aa:
	ni = int64(*(*uint32)(unsafe.Add(a, uint32(cI)+40)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ni | -498216206336
	Q = cI
	ay = 1
	goto k
f:
	ho = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ho != 4 {
		goto cK
	}
cL:
	hp = 0
	if Y == hp {
		Q = c
		ay = hp
		goto k
	}
	cI = c
	goto aa
G:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if gv != 4 {
		goto cM
	}
cN:
	if cz == 0 {
		goto cO
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0 + 52
	mm = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = mm
	gw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if gw == 0 {
		cH = 1
		goto ab
	}
	gx = c + 72
	mn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cA = mn
	gy = gw << 2
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cA)))
	m.StepsLeft = b - 1
	mo = Fn1144(m, l0, y, y, gz, c+47, gx)
	a = m.M
	b = m.StepsLeft
	if mo == 0 {
		goto ac
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if mp == 0 {
		goto cQ
	}
cR:
	hm = 4
	hn = gy - hm
	if hn != 0 {
		cA = cA + hm
		gy = hn
		goto cP
	}
	cH = 1
ab:
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m1
	Y = cH
	goto f
ad:
	cz = 1
	goto G
ae:
	P = c + 48
	bd = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(bd) < uint32(bc) {
		goto cS
	}
	gt = bc
cT:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = gt
	gu = 1
cU:
	if gu != 0 {
		goto ad
	}
	cz = 0
	goto G
cV:
	bc = cy + 1
	goto ae
af:
	mf = m.G0
	bb = mf - 16
	m.G0 = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(bb))) = gl
	m.StepsLeft = b - 1
	mg = Fn10873(m, 8584077, bb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = mg
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	md = m.G0
	ba = md - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ba))) = a8
	m.StepsLeft = b - 1
	me = Fn10873(m, 8584077, ba)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = me
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	mc = Fn1184(m, l0, y, q, az, bU)
	a = m.M
	b = m.StepsLeft
	if mc == 0 {
		Q = c
		ay = aU
		goto k
	}
	cI = c
	goto aa
h:
	m.StepsLeft = b - 1
	mb = Fn1184(m, l0, y, q, az, bU)
	a = m.M
	b = m.StepsLeft
	Y = mb
	goto f
ci:
	kW = *(*int32)(unsafe.Add(a, uint32(ex)+16))
	if kW != 0 {
		goto h
	}
	goto cj
ck:
	kX = *(*int32)(unsafe.Add(a, uint32(ey)))
	if kX != 0 {
		goto h
	}
	goto cl
cX:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fa
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = es
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 4
	h = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if h != 0 {
		goto cY
	}
	fh = fa
	W = 4
cZ:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fh
	O = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(h) < 2 {
		goto H
	}
	b5 = O
	ao = 0
	b6 = -1
	b7 = 0
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = ao + 1
	a2 = ao + 3
	if uint32(h) < uint32(a2) {
		goto c1
	}
	ap = a2
c2:
	if fi == ap {
		goto ag
	}
	fj = b7 * -3
	if (fj-ap)&1 == 0 {
		goto c3
	}
	ca = fi
c4:
	if ap == 2-fj {
		goto ag
	}
	fo = ca << 2
	cb = O + fo
	a3 = ca
	cc = fo + (O - 4)
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = cc
	fp = ao
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aq)))
	fr = aq + 4
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	if uint32(fs) < uint32(fq) {
		goto c7
	}
c8:
	ar = cb
	fu = b6
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ar)))
	fw = ar + 4
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if uint32(fx) < uint32(fv) {
		goto da
	}
db:
	fz = 8
	fA = a3 + 2
	if fA != ap {
		cb = cb + fz
		a3 = fA
		cc = cc + fz
		goto c5
	}
ag:
	if uint32(a2) < uint32(h) {
		b5 = b5 + 12
		ao = a2
		b6 = b6 + 3
		b7 = b7 + 1
		goto c0
	}
	if 4 <= uint32(h) {
		goto dc
	}
	f1 = O
dd:
	if f1 != W {
		goto H
	}
	f2 = h & 7
	if f2 == 0 {
		goto de
	}
	ct = W
	f3 = f2
	cu = O
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lY = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = lY
	f4 = 4
	f5 = cu + f4
	f6 = ct + f4
	f7 = f3 - 1
	if f7 != 0 {
		ct = f6
		f3 = f7
		cu = f5
		goto df
	}
	f8 = f6
	f9 = f5
dg:
	if uint32((h-1)&1073741823) < 7 {
		goto H
	}
	s = f8
	t = f9
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(t))) = lZ
	ga = 4
	l3 = *(*int32)(unsafe.Add(a, uint32(s+ga)))
	*(*int32)(unsafe.Add(a, uint32(t+ga))) = l3
	gb = 8
	l4 = *(*int32)(unsafe.Add(a, uint32(s+gb)))
	*(*int32)(unsafe.Add(a, uint32(t+gb))) = l4
	gc = 12
	l5 = *(*int32)(unsafe.Add(a, uint32(s+gc)))
	*(*int32)(unsafe.Add(a, uint32(t+gc))) = l5
	gd = 16
	l6 = *(*int32)(unsafe.Add(a, uint32(s+gd)))
	*(*int32)(unsafe.Add(a, uint32(t+gd))) = l6
	ge = 20
	l7 = *(*int32)(unsafe.Add(a, uint32(s+ge)))
	*(*int32)(unsafe.Add(a, uint32(t+ge))) = l7
	gf = 24
	l8 = *(*int32)(unsafe.Add(a, uint32(s+gf)))
	*(*int32)(unsafe.Add(a, uint32(t+gf))) = l8
	gg = 28
	l9 = *(*int32)(unsafe.Add(a, uint32(s+gg)))
	*(*int32)(unsafe.Add(a, uint32(t+gg))) = l9
	gh = 32
	gi = s + gh
	if gi != W+h<<2 {
		s = gi
		t = t + gh
		goto dh
	}
H:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	switch cv {
	case 0:
		goto ad
	case 1:
		bc = cv
		goto ae
	default:
	}
	cw = 4
	X = 0
	a8 = 1
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(aw) <= uint32(a8) {
		goto cW
	}
	if uint32(aw) <= uint32(X) {
		gl = X
		goto af
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ma = *(*int32)(unsafe.Add(a, uint32(cx+X<<2)))
	gj = *(*int32)(unsafe.Add(a, uint32(cw+cx)))
	if ma != gj {
		goto dj
	}
	cy = X
dk:
	gk = a8 + 1
	if gk != cv {
		cw = cw + 4
		X = cy
		a8 = gk
		goto di
	}
	goto cV
cn:
	hS = hR
	goto co
cr:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if eB == k1 {
		goto dl
	}
	eE = eB
dm:
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(k4+eE<<2))) = bW
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k5 + 1
	goto cs
dl:
	eC = 1
	eD = 3
	m.StepsLeft = b - 1
	k2 = Fn11042(m, c+48, eC, 2, eD, eD, 268435455, 4, eC)
	a = m.M
	b = m.StepsLeft
	if k2 != 0 {
		k3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
		eE = k3
		goto dm
	}
	Y = 0
	goto f
ct:
	eH = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+5)) = uint16(eH)
	k8 = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(k8)
	*(*int32)(unsafe.Add(a, uint32(r))) = eG
	*(*uint8)(unsafe.Add(a, uint32(r)+7)) = uint8(eH)
	goto B
cu:
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	goto B
A:
	*(*int64)(unsafe.Add(a, uint32(r))) = 4294967296
	goto B
cv:
	hY = hX
	goto cw
cy:
	eL = 1
	eM = 3
	m.StepsLeft = b - 1
	lp = Fn11042(m, c+48, eL, 2, eM, eM, 268435455, 4, eL)
	a = m.M
	b = m.StepsLeft
	if lp != 0 {
		lq = *(*int32)(unsafe.Add(a, uint32(c)+56))
		eN = lq
		goto cz
	}
	Y = 0
	goto f
C:
	lO = *(*int32)(unsafe.Add(a, uint32(b4)))
	e9 = *(*int32)(unsafe.Add(a, uint32(lO)+8))
	if e9 != 0 {
		n = e9
		goto cm
	}
	goto cX
dn:
	lN = *(*int32)(unsafe.Add(a, uint32(n)))
	b4 = lN
	goto C
cA:
	aX = int32(uint32(F) >> 1)
	goto Y
cB:
	N = F + 8
	goto cC
cD:
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	eV = (lw - 48) & 255
	if uint32(aV) < 2 {
		aW = eV
		goto F
	}
	eW = eV
	b1 = N + 1
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	eX = eW*10 + (lx-48)&255
	eY = b1 + 1
	if uint32(eY) < uint32(N+aV) {
		eW = eX
		b1 = eY
		goto do
	}
	aW = eX
	goto F
cF:
	lB = int32(*(*uint16)(unsafe.Add(a, uint32(z+bZ<<1)+36)))
	e3 = lB
	goto cG
cH:
	e5 = 1
	e6 = 3
	m.StepsLeft = b - 1
	lE = Fn11042(m, c+48, e5, 2, e6, e6, 268435455, 4, e5)
	a = m.M
	b = m.StepsLeft
	if lE != 0 {
		lF = *(*int32)(unsafe.Add(a, uint32(c)+56))
		e7 = lF
		goto cI
	}
	Y = 0
	goto f
Z:
	goto dn
cJ:
	b3 = L
	aY = z
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b3) <= 1 {
		goto dq
	}
	aZ = aY
	a0 = b3 - 1
dr:
	e8 = 2
	lK = *(*int32)(unsafe.Add(a, uint32(a0<<(uint(e8)%32)+aZ)))
	if lK == e8 {
		b3 = a0
		aY = aZ
		goto dp
	}
	L = a0
	z = aZ
	goto D
dq:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if lI&16 == 0 {
		goto Z
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(aY)+36))
	aZ = lJ
	a0 = 8
	goto dr
cY:
	fb = 3
	m.StepsLeft = b - 1
	lP = Fn11042(m, c - -64, h, 2, fb, fb, 268435455, 4, 1)
	a = m.M
	b = m.StepsLeft
	if lP == 0 {
		cz = 0
		goto G
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	lR = *(*int32)(unsafe.Add(a, uint32(c)+72))
	fc = 2
	a1 = lQ + lR<<(uint(fc)%32)
	fd = a1 + h<<(uint(fc)%32)
	fe = a1 + 4
	if uint32(fe) < uint32(fd) {
		goto ds
	}
	ff = fe
dt:
	fg = (ff+(a1^-1))&-4 + 4
	if fg != 0 {
		goto du
	}
dv:
	lS = *(*int32)(unsafe.Add(a, uint32(c)+72))
	lT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fh = lS + h
	W = lT
	goto cZ
ds:
	ff = fd
	goto dt
du:
	base.MemoryFill(m, a1, int32(0), fg)
	goto dv
c1:
	ap = h
	goto c2
c3:
	b8 = 0
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = b8 + b5
	fk = *(*int32)(unsafe.Add(a, uint32(b9)))
	fl = b9 + 4
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	if uint32(fm) < uint32(fk) {
		goto dx
	}
dy:
	ca = ao + 2
	goto c4
dx:
	*(*int32)(unsafe.Add(a, uint32(b9))) = fm
	*(*int32)(unsafe.Add(a, uint32(fl))) = fk
	fn = b8 - 4
	if fn != -4 {
		b8 = fn
		goto dw
	}
	goto dy
c7:
	*(*int32)(unsafe.Add(a, uint32(aq))) = fs
	*(*int32)(unsafe.Add(a, uint32(fr))) = fq
	ft = fp + 1
	if a3 != ft {
		aq = aq - 4
		fp = ft
		goto c6
	}
	goto c8
da:
	*(*int32)(unsafe.Add(a, uint32(ar))) = fx
	*(*int32)(unsafe.Add(a, uint32(fw))) = fv
	fy = fu + 1
	if a3 != fy {
		ar = ar - 4
		fu = fy
		goto c9
	}
	goto db
dc:
	cd = W
	ce = O
	cf = 3
	as = cd
	a4 = ce
	A = cf
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = A << 1
	ch = h << 2
	at = 0
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = A + at
	if uint32(h) <= uint32(fB) {
		goto dB
	}
	fF = h - fB
	if uint32(A) < uint32(fF) {
		goto dC
	}
	cl = fF
dD:
	fG = 2
	fH = at << (uint(fG) % 32)
	fI = as + fH
	cm = fH + a4
	cn = cm + A<<(uint(fG)%32)
	lV = *(*int32)(unsafe.Add(a, uint32(cn-4)))
	fJ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if uint32(lV) <= uint32(fJ) {
		goto dE
	}
	au = fI
	av = cm
	a5 = A
	a6 = cn
	co = fJ
	a7 = cl
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(fK) <= uint32(co) {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = co
	fM = a7 - 1
	if fM == 0 {
		goto dH
	}
	fN = av
	fO = a5
	cp = a6 + 4
	fP = fM
dI:
	lW = *(*int32)(unsafe.Add(a, uint32(cp)))
	au = au + 4
	av = fN
	a5 = fO
	a6 = cp
	co = lW
	a7 = fP
	goto dF
dJ:
	f1 = as
	goto dd
dK:
	if uint32(cg) < uint32(h) {
		cd = a4
		ce = as
		cf = cg
		as = cd
		a4 = ce
		A = cf
		goto dz
	}
	goto dJ
ah:
	goto dK
dB:
	fC = at << 2
	ci = a4 + fC
	cj = as + fC
	fD = ch
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lU = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = lU
	ck = 4
	fE = fD - ck
	if fE != 0 {
		ci = ci + ck
		cj = cj + ck
		fD = fE
		goto dL
	}
	goto ah
dC:
	cl = A
	goto dD
ai:
	fX = 2
	cq = fT
	cr = fV
	fY = fU<<(uint(fX)%32) + fW<<(uint(fX)%32)
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lX = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = lX
	cs = 4
	fZ = fY - cs
	if fZ != 0 {
		cq = cq + cs
		cr = cr + cs
		fY = fZ
		goto dM
	}
	f0 = at + cg
	if uint32(f0) < uint32(h) {
		ch = ch - A<<3
		at = f0
		goto dA
	}
	goto ah
dE:
	fT = fI
	fU = A
	fV = cm
	fW = cl
	goto ai
aj:
	fT = au + 4
	fU = fQ
	fV = fR
	fW = fS
	goto ai
dH:
	fQ = a5
	fR = av
	fS = 0
	goto aj
dN:
	fQ = 0
	fR = a6
	fS = a7
	goto aj
dG:
	*(*int32)(unsafe.Add(a, uint32(au))) = fK
	fL = a5 - 1
	if fL == 0 {
		goto dN
	}
	fN = av + 4
	fO = fL
	cp = a6
	fP = a7
	goto dI
de:
	f8 = W
	f9 = O
	goto dg
dj:
	a9 = X + 1
	if uint32(aw) <= uint32(a9) {
		gl = a9
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(cx+a9<<2))) = gj
	cy = a9
	goto dk
cS:
	be = bc - bd
	mh = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if uint32(mh-bd) < uint32(be) {
		goto dO
	}
	gm = bd
dP:
	mk = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gn = 2
	bf = mk + gm<<(uint(gn)%32)
	gp = bf + be<<(uint(gn)%32)
	gq = bf + 4
	if uint32(gq) < uint32(gp) {
		goto dQ
	}
	gr = gq
dR:
	gs = (gr+(bf^-1))&-4 + 4
	if gs != 0 {
		goto dS
	}
dT:
	ml = *(*int32)(unsafe.Add(a, uint32(P)+8))
	gt = ml + be
	goto cT
dO:
	m.StepsLeft = b - 1
	mi = Fn1150(m, P, be)
	a = m.M
	b = m.StepsLeft
	if mi != 0 {
		mj = *(*int32)(unsafe.Add(a, uint32(P)+8))
		gm = mj
		goto dP
	}
	gu = 0
	goto cU
dQ:
	gr = gp
	goto dR
dS:
	base.MemoryFill(m, bf, int32(0), gs)
	goto dT
cM:
	m.StepsLeft = b - 1
	Fn1062(m, gv)
	a = m.M
	b = m.StepsLeft
	goto cN
cO:
	Y = 0
	goto f
ac:
	cH = 0
	goto ab
cQ:
	mq = m.G0
	gA = 48
	f = mq - gA
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0 + gA
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = mr
	g = gz - V
	if 0 <= g {
		goto dU
	}
	d = f + 38
	if uint32(g) <= 999999 {
		goto dV
	}
	if uint32(g) <= 99999999 {
		goto dW
	}
	cG = base.I32_div_u_s(g, int32(100000000))
	if uint32(g) <= 999999999 {
		goto dX
	}
	ax = 1
	mS = int32(*(*uint16)(unsafe.Add(a, uint32(cG<<(uint(ax)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(mS)
	ha = g - cG*100000000
	hb = 1000000
	hc = base.I32_div_u_s(ha, hb)
	mT = int32(*(*uint16)(unsafe.Add(a, uint32(hc<<(uint(ax)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(mT)
	hd = ha - hc*hb
	he = 10000
	hf = base.I32_div_u_s(hd, he)
	mU = int32(*(*uint16)(unsafe.Add(a, uint32(hf<<(uint(ax)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(mU)
	hg = hd - hf*he
	hh = 65535
	hi = 100
	hj = base.I32_div_u_s(hg&hh, hi)
	mV = int32(*(*uint16)(unsafe.Add(a, uint32(hj<<(uint(ax)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(mV)
	mW = int32(*(*uint16)(unsafe.Add(a, uint32((hg-hj*hi)&hh<<(uint(ax)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(mW)
	u = f + 48
c:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 0
	m.StepsLeft = b - 1
	hk = Fn6707(m, l0, d, u-d, f+24)
	a = m.M
	b = m.StepsLeft
	if hk == 0 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = hk
dZ:
	m.StepsLeft = b - 1
	mX = Fn6838(m, l0, bU, f+20, gx, 1)
	a = m.M
	b = m.StepsLeft
	hl = mX
d0:
	mY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	mZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(mY))) = mZ
	m.G0 = f + 48
	if hl == 0 {
		goto ac
	}
	goto cR
dY:
	hl = 0
	goto d0
dU:
	gB = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g<<(uint(gB)%32) | gB
	goto dZ
dV:
	if uint32(g) <= 9999 {
		goto d1
	}
	cC = base.I32_div_u_s(g, int32(10000))
	if uint32(g) <= 99999 {
		goto d2
	}
	cD = 1
	mC = int32(*(*uint16)(unsafe.Add(a, uint32(cC<<(uint(cD)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(mC)
	gI = g - cC*10000
	gJ = 65535
	gK = 100
	gL = base.I32_div_u_s(gI&gJ, gK)
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(gL<<(uint(cD)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(mD)
	mE = int32(*(*uint16)(unsafe.Add(a, uint32((gI-gL*gK)&gJ<<(uint(cD)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(mE)
	u = f + 44
	goto c
d1:
	if uint32(g) <= 99 {
		goto d3
	}
	gC = g & 65535
	cB = base.I32_div_u_s(gC, int32(100))
	if uint32(g) <= 999 {
		goto d4
	}
	gD = 1
	mx = int32(*(*uint16)(unsafe.Add(a, uint32(cB<<(uint(gD)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(mx)
	my = int32(*(*uint16)(unsafe.Add(a, uint32((g-cB*100)&65535<<(uint(gD)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(my)
	u = f + 42
	goto c
d3:
	if !(uint32(g) <= 9) {
		mt = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(mt)
		u = f + 40
		goto c
	}
	ms = g | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ms)
	u = f + 39
	goto c
d4:
	mu = cB | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(mu)
	mv = base.I32_rem_u_s(gC, int32(100))
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(mv<<1)+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(mw)
	u = f + 41
	goto c
d2:
	mz = cC | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(mz)
	gE = base.I32_rem_u_s(g, int32(10000))
	gF = 100
	gG = base.I32_div_u_s(gE, gF)
	gH = 1
	mA = int32(*(*uint16)(unsafe.Add(a, uint32(gG<<(uint(gH)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(mA)
	mB = int32(*(*uint16)(unsafe.Add(a, uint32((gE-gG*gF)&65535<<(uint(gH)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(mB)
	u = f + 43
	goto c
dW:
	cE = base.I32_div_u_s(g, int32(1000000))
	if !(uint32(g) <= 9999999) {
		bg = 1
		mJ = int32(*(*uint16)(unsafe.Add(a, uint32(cE<<(uint(bg)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(mJ)
		gT = g - cE*1000000
		gU = 10000
		gV = base.I32_div_u_s(gT, gU)
		mK = int32(*(*uint16)(unsafe.Add(a, uint32(gV<<(uint(bg)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(mK)
		gW = gT - gV*gU
		gX = 65535
		gY = 100
		gZ = base.I32_div_u_s(gW&gX, gY)
		mL = int32(*(*uint16)(unsafe.Add(a, uint32(gZ<<(uint(bg)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(mL)
		mM = int32(*(*uint16)(unsafe.Add(a, uint32((gW-gZ*gY)&gX<<(uint(bg)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(mM)
		u = f + 46
		goto c
	}
	mF = cE + 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(mF)
	gM = base.I32_rem_u_s(g, int32(1000000))
	gN = 10000
	gO = base.I32_div_u_s(gM, gN)
	cF = 1
	mG = int32(*(*uint16)(unsafe.Add(a, uint32(gO<<(uint(cF)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(mG)
	gP = gM - gO*gN
	gQ = 65535
	gR = 100
	gS = base.I32_div_u_s(gP&gQ, gR)
	mH = int32(*(*uint16)(unsafe.Add(a, uint32(gS<<(uint(cF)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(mH)
	mI = int32(*(*uint16)(unsafe.Add(a, uint32((gP-gS*gR)&gQ<<(uint(cF)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(mI)
	u = f + 45
	goto c
dX:
	mN = cG | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(mN)
	g0 = base.I32_rem_u_s(g, int32(100000000))
	g1 = 1000000
	g2 = base.I32_div_u_s(g0, g1)
	bh = 1
	mO = int32(*(*uint16)(unsafe.Add(a, uint32(g2<<(uint(bh)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(mO)
	g3 = g0 - g2*g1
	g4 = 10000
	g5 = base.I32_div_u_s(g3, g4)
	mP = int32(*(*uint16)(unsafe.Add(a, uint32(g5<<(uint(bh)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(mP)
	g6 = g3 - g5*g4
	g7 = 65535
	g8 = 100
	g9 = base.I32_div_u_s(g6&g7, g8)
	mQ = int32(*(*uint16)(unsafe.Add(a, uint32(g9<<(uint(bh)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(mQ)
	mR = int32(*(*uint16)(unsafe.Add(a, uint32((g6-g9*g8)&g7<<(uint(bh)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+7)) = uint16(mR)
	u = f + 47
	goto c
cK:
	m.StepsLeft = b - 1
	Fn1062(m, ho)
	a = m.M
	b = m.StepsLeft
	goto cL
ar:
	m6 = 8
	m7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cM)+8))))
	m8 = m7 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cM)+8)), uint32(m8))
	goto as
}
func Fn1723(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fj, c, k, aD, X, b6, aE, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, b7, aF, b8, C, fu, fv, e, fw, D, b9, aG, ca, Y, cb, cc int32
	var cd, ce, aH, cf, cg, ch, fx, ci, cj, ck, cl, cm, aI, aJ, aK, cn int32
	var fy, co, cp, cq, aL, aM, cr, fz, fA, cs, ct, fB, fC, Z, fD, l int32
	var aN, aa, cu, aO, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, cv, aP int32
	var cw, E, fO, fP, f, fQ, F, cx, aQ, cy, ab, cz, cA, cB, cC, aR int32
	var cD, cE, cF, fR, cG, cH, cI, cJ, cK, aS, aT, aU, cL, fS, cM, cN int32
	var cO, aV, aW, cP, fT, fU, cQ, cR, fV, fW, ac, fX, n, aX, ad, cS int32
	var aY, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, cT, aZ, cU, G, f8 int32
	var f9, g, ga, H, cV, a0, cW, ae, cX, cY, cZ, c0, a1, c1, c2, c3 int32
	var gb, c4, c5, c6, c7, c8, a2, a3, a4, c9, gc, da, db, dc, a5, a6 int32
	var dd, gd, ge, de, df, gf, gg, af, gh, a7, dg, gi, ag, gj, dh, di int32
	var a8, I, dj, gk, gl, ah, o, a9, ai, dk, ba, gm, gn, gp, gq, gr int32
	var gs, gt, gu, gv, gw, dl, bb, dm, J, gx, gy, x, dn, K, gz, gA int32
	var do, gB, gC, gD, dp, gE, gF, gG, gH, gI, gJ, gK, gL, dq, dr, ds int32
	var gM, gN, gO, gP, gQ, bc, dt, bd, gR, du, gS, be, bf, dv, p, gT int32
	var aj, y, ak, gU, bg, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, z int32
	var al, g5, bh, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, q, am, dw int32
	var bi, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, dx, bj, dy, L, hq int32
	var hr, dz, hs, bk, an, ht, dA, bl, r, dB, hu, hv, A, s, bm, ao int32
	var dC, bn, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, dD, bo, dE, N int32
	var hG, hH, t, ap, dF, bp, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR int32
	var dG, bq, dH, O, hS, hT, dI, br, dJ, hU, B, u, aq, dK, bs, hV int32
	var hW, hX, hY, hZ, h0, h1, h2, h3, dL, bt, dM, P, h4, h5, h, h6 int32
	var Q, dN, bu, dO, ar, dP, dQ, dR, dS, bv, dT, dU, dV, h7, dW, dX int32
	var dY, dZ, d0, bw, bx, by, d1, h8, d2, d3, d4, bz, bA, d5, h9, ia int32
	var d6, d7, ib, ic, as, id, d8, ie, bB, v, bC, at, d9, bD, ig, ih int32
	var ii, ij, ik, il, im, in, io, ip, ea, bE, eb, R, iq, ir, i, is int32
	var S, ec, bF, ed, au, ee, ef, eg, eh, bG, ei, ej, ek, it, el, em int32
	var en, eo, ep, bH, bI, bJ, eq, iu, er, es, et, bK, bL, eu, iv, iw int32
	var ev, ew, ix, iy, av, iz, w, bM, aw, ex, bN, iA, iB, iC, iD, iE int32
	var iF, iG, iH, iI, iJ, ey, bO, ez, T, iK, iL, j, iM, U, eA, bP int32
	var eB, ax, eC, eD, eE, eF, bQ, eG, eH, eI, iN, eJ, eK, eL, eM, eN int32
	var bR, bS, bT, eO, iO, eP, eQ, eR, bU, bV, eS, iP, iQ, eT, eU, iR int32
	var iS, ay, iT, bW, V, az, eV, bX, iU, iV, iW, iX, iY, iZ, i0, i1 int32
	var i2, i3, eW, d, i4, i5, i6, W, eX, bY, eY, aA, eZ, e0, e1, e2 int32
	var bZ, e3, e4, e5, i7, e6, e7, e8, e9, fa, b0, b1, b2, fb, i8, fc int32
	var fd, fe, b3, b4, ff, i9, ja, fg, fh, jb, jc, aB, jd int32
	var aC, fi, b5 int64
	_, _, _, _, _, _, _, _, _ = fD, fX, gh, gP, gQ, id, iz, iT, jd
	fj = m.G0
	c = fj - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if k == 0 {
		goto a
	}
	aD = l0 + 160
	X = k & -1048576
	b6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if b6 == 0 {
		goto H
	}
	C = b6
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aD
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(C)+273)))
	if fu != 1 {
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(C)+156))
	if aD == fv {
		goto J
	}
	e = C + 128
	fw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if fw == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b9 = -2
	aG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ca = aG * -480352335
	if uint32(ca) <= 1 {
		goto K
	}
	Y = ca & b9
L:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	cc = int32(uint32(Y) >> (uint(cb) % 32))
	cd = cc << 2
	ce = D + cd
	aH = *(*int32)(unsafe.Add(a, uint32(ce)))
	if aH == 0 {
		goto a
	}
	cf = 32 - cb
	if D != 0 {
		goto M
	}
	cg = 0
N:
	ch = D + cg<<2
	if Y == aH&-2 {
		goto O
	}
P:
	ci = -1
	cj = int32(int64(ci<<(uint(cf)%32)) ^ int64(ci))
	ck = cj & (cc + 1)
	cl = D + ck<<2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if cm == 0 {
		goto a
	}
	aI = 2
	aJ = cm
	aK = ck
	cn = cl
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == aJ&-2 {
		goto R
	}
S:
	co = (aI + aK) & cj
	cp = D + co<<2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if cq != 0 {
		aI = aI + 1
		aJ = cq
		aK = co
		cn = cp
		goto Q
	}
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if l == 0 {
		goto b
	}
	aN = l0 + 156
	aa = l & -1048576
	cu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cu == 0 {
		goto T
	}
	E = cu
U:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(E)+273)))
	if fO != 1 {
		goto b
	}
	fP = *(*int32)(unsafe.Add(a, uint32(E)+156))
	if aN == fP {
		goto V
	}
	f = E + 128
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if fQ == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cx = -2
	aQ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cy = aQ * -480352335
	if uint32(cy) <= 1 {
		goto W
	}
	ab = cy & cx
X:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	cA = int32(uint32(ab) >> (uint(cz) % 32))
	cB = cA << 2
	cC = F + cB
	aR = *(*int32)(unsafe.Add(a, uint32(cC)))
	if aR == 0 {
		goto b
	}
	cD = 32 - cz
	if F != 0 {
		goto Y
	}
	cE = 0
Z:
	cF = F + cE<<2
	if ab == aR&-2 {
		goto aa
	}
ab:
	cG = -1
	cH = int32(int64(cG<<(uint(cD)%32)) ^ int64(cG))
	cI = cH & (cA + 1)
	cJ = F + cI<<2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if cK == 0 {
		goto b
	}
	aS = 2
	aT = cK
	aU = cI
	cL = cJ
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == aT&-2 {
		goto ad
	}
ae:
	cM = (aS + aU) & cH
	cN = F + cM<<2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if cO != 0 {
		aS = aS + 1
		aT = cO
		aU = cM
		cL = cN
		goto ac
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if n == 0 {
		goto c
	}
	aX = l0 + 152
	ad = n & -1048576
	cS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cS == 0 {
		goto af
	}
	G = cS
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+273)))
	if f8 != 1 {
		goto c
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(G)+156))
	if aX == f9 {
		goto ah
	}
	g = G + 128
	ga = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ga == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cV = -2
	a0 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cW = a0 * -480352335
	if uint32(cW) <= 1 {
		goto ai
	}
	ae = cW & cV
aj:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cY = int32(uint32(ae) >> (uint(cX) % 32))
	cZ = cY << 2
	c0 = H + cZ
	a1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if a1 == 0 {
		goto c
	}
	c1 = 32 - cX
	if H != 0 {
		goto ak
	}
	c2 = 0
al:
	c3 = H + c2<<2
	if ae == a1&-2 {
		goto am
	}
an:
	c4 = -1
	c5 = int32(int64(c4<<(uint(c1)%32)) ^ int64(c4))
	c6 = c5 & (cY + 1)
	c7 = H + c6<<2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if c8 == 0 {
		goto c
	}
	a2 = 2
	a3 = c8
	a4 = c6
	c9 = c7
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == a3&-2 {
		goto ap
	}
aq:
	da = (a2 + a4) & c5
	db = H + da<<2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if dc != 0 {
		a2 = a2 + 1
		a3 = dc
		a4 = da
		c9 = db
		goto ao
	}
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	if a7 != 0 {
		goto ar
	}
as:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if gi == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if ag == 0 {
		goto o
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	dh = 32 - gj
	di = int32(1) << (uint(dh) % 32)
	a8 = ag
	I = ag + di<<2
	dj = di
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 2 <= uint32(gk) {
		goto au
	}
av:
	dq = dj - 1
	if dq != 0 {
		a8 = a8 + 4
		I = I + 12
		dj = dq
		goto at
	}
	dr = int32(16) << (uint(dh) % 32)
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM+160)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+16))
	if gO == 5 {
		goto aw
	}
ax:
	gQ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ds)+48)), base.Ui32(dr)))
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
o:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if dt != 0 {
		goto ay
	}
	be = bc
az:
	if be != 28 {
		goto aA
	}
aB:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if dv != 0 {
		goto aC
	}
	bk = bf
aD:
	if bk != 24 {
		goto aE
	}
aF:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if an != 0 {
		goto aG
	}
aH:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if dJ != 0 {
		goto aI
	}
	bB = br
aJ:
	if bB != 12 {
		goto aK
	}
aL:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if v == 0 {
		goto d
	}
	bC = l0 + 36
	at = v & -1048576
	d9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if d9 == 0 {
		goto aM
	}
	R = d9
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bC
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(R)+273)))
	if iq != 1 {
		goto d
	}
	ir = *(*int32)(unsafe.Add(a, uint32(R)+156))
	if bC == ir {
		goto aO
	}
	i = R + 128
	is = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if is == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ec = -2
	bF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ed = bF * -480352335
	if uint32(ed) <= 1 {
		goto aP
	}
	au = ed & ec
aQ:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ef = int32(uint32(au) >> (uint(ee) % 32))
	eg = ef << 2
	eh = S + eg
	bG = *(*int32)(unsafe.Add(a, uint32(eh)))
	if bG == 0 {
		goto d
	}
	ei = 32 - ee
	if S != 0 {
		goto aR
	}
	ej = 0
aS:
	ek = S + ej<<2
	if au == bG&-2 {
		goto aT
	}
aU:
	el = -1
	em = int32(int64(el<<(uint(ei)%32)) ^ int64(el))
	en = em & (ef + 1)
	eo = S + en<<2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	if ep == 0 {
		goto d
	}
	bH = 2
	bI = ep
	bJ = en
	eq = eo
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == bI&-2 {
		goto aW
	}
aX:
	er = (bH + bJ) & em
	es = S + er<<2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	if et != 0 {
		bH = bH + 1
		bI = et
		bJ = er
		eq = es
		goto aV
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w == 0 {
		goto e
	}
	bM = l0 + 32
	aw = w & -1048576
	ex = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ex == 0 {
		goto aY
	}
	T = ex
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bM
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(T)+273)))
	if iK != 1 {
		goto e
	}
	iL = *(*int32)(unsafe.Add(a, uint32(T)+156))
	if bM == iL {
		goto a0
	}
	j = T + 128
	iM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if iM == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	eA = -2
	bP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	eB = bP * -480352335
	if uint32(eB) <= 1 {
		goto a1
	}
	ax = eB & eA
a2:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	eD = int32(uint32(ax) >> (uint(eC) % 32))
	eE = eD << 2
	eF = U + eE
	bQ = *(*int32)(unsafe.Add(a, uint32(eF)))
	if bQ == 0 {
		goto e
	}
	eG = 32 - eC
	if U != 0 {
		goto a3
	}
	eH = 0
a4:
	eI = U + eH<<2
	if ax == bQ&-2 {
		goto a5
	}
a6:
	eJ = -1
	eK = int32(int64(eJ<<(uint(eG)%32)) ^ int64(eJ))
	eL = eK & (eD + 1)
	eM = U + eL<<2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	if eN == 0 {
		goto e
	}
	bR = 2
	bS = eN
	bT = eL
	eO = eM
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == bS&-2 {
		goto a8
	}
a9:
	eP = (bR + bT) & eK
	eQ = U + eP<<2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if eR != 0 {
		bR = bR + 1
		bS = eR
		bT = eP
		eO = eQ
		goto a7
	}
e:
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if uint64(aC) < 18446743571198377984 {
		goto f
	}
	bW = l0 + 24
	V = base.I32_wrap_i64(aC)
	az = V & -1048576
	eV = *(*int32)(unsafe.Add(a, uint32(az)))
	if eV == 0 {
		goto ba
	}
	d = eV
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bW
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if i4 != 1 {
		goto f
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bW == i5 {
		goto bc
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i6 == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eX = -2
	bY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	eY = bY * -480352335
	if uint32(eY) <= 1 {
		goto bd
	}
	aA = eY & eX
be:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e0 = int32(uint32(aA) >> (uint(eZ) % 32))
	e1 = e0 << 2
	e2 = W + e1
	bZ = *(*int32)(unsafe.Add(a, uint32(e2)))
	if bZ == 0 {
		goto f
	}
	e3 = 32 - eZ
	if W != 0 {
		goto bf
	}
	e4 = 0
bg:
	e5 = W + e4<<2
	if aA == bZ&-2 {
		goto bh
	}
bi:
	e6 = -1
	e7 = int32(int64(e6<<(uint(e3)%32)) ^ int64(e6))
	e8 = e7 & (e0 + 1)
	e9 = W + e8<<2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	if fa == 0 {
		goto f
	}
	b0 = 2
	b1 = fa
	b2 = e8
	fb = e9
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == b1&-2 {
		goto bk
	}
bl:
	fc = (b0 + b2) & e7
	fd = W + fc<<2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	if fe != 0 {
		b0 = b0 + 1
		b1 = fe
		b2 = fc
		fb = fd
		goto bj
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return l0
H:
	aE = *(*int32)(unsafe.Add(a, uint32(X)+32))
	fk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE)+8))))
	if fk == 0 {
		goto a
	}
	fl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(fl)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		aF = k
		goto p
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	if fm == 1 {
		goto bm
	}
bn:
	fr = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn3508(m, fr, k, ft)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if b7 == 0 {
		goto a
	}
	aF = b7
p:
	b8 = *(*int32)(unsafe.Add(a, uint32(aF&-1048576)))
	if b8 == 0 {
		goto a
	}
	C = b8
	goto I
bm:
	fn = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+68))
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp+172)))
	if fo != fq {
		aF = k
		goto p
	}
	goto bn
J:
	*(*int32)(unsafe.Add(a, uint32(C)+156)) = 0
	goto a
K:
	Y = b9
	goto L
M:
	cg = int32(1) << (uint(cf) % 32)
	goto N
q:
	if uint32(aL) < 2 {
		goto a
	}
	if aL&1 != 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
bp:
	fA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cs = 1
	ct = fA - cs
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ct
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	fC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fC != 0 {
		goto bq
	}
	Z = 0
br:
	if base.B2i32(uint32(Z) < 5)|base.B2i32(uint32(int32(uint32(Z)>>2)) < uint32(ct)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fD = Fn1135(m, e, int32(uint32(Z)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
O:
	fx = *(*int32)(unsafe.Add(a, uint32(cd+ch)))
	if fx == aG {
		aL = aH
		aM = ce
		goto q
	}
	goto P
R:
	fy = *(*int32)(unsafe.Add(a, uint32(ch+aK<<2)))
	if fy == aG {
		aL = aJ
		aM = cn
		goto q
	}
	goto S
bo:
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cr
	fz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fz + cr
	goto bp
bq:
	Z = cs << (uint(32-fB) % 32)
	goto br
T:
	aO = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	fE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO)+8))))
	if fE == 0 {
		goto b
	}
	fF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(fF)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		aP = l
		goto r
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+16)))
	if fG == 1 {
		goto bs
	}
bt:
	fL = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn3508(m, fL, l, fN)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cv == 0 {
		goto b
	}
	aP = cv
r:
	cw = *(*int32)(unsafe.Add(a, uint32(aP&-1048576)))
	if cw == 0 {
		goto b
	}
	E = cw
	goto U
bs:
	fH = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+68))
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ+172)))
	if fI != fK {
		aP = l
		goto r
	}
	goto bt
V:
	*(*int32)(unsafe.Add(a, uint32(E)+156)) = 0
	goto b
W:
	ab = cx
	goto X
Y:
	cE = int32(1) << (uint(cD) % 32)
	goto Z
s:
	if uint32(aV) < 2 {
		goto b
	}
	if aV&1 != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
bv:
	fU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cQ = 1
	cR = fU - cQ
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cR
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	fW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fW != 0 {
		goto bw
	}
	ac = 0
bx:
	if base.B2i32(uint32(ac) < 5)|base.B2i32(uint32(int32(uint32(ac)>>2)) < uint32(cR)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	fX = Fn1135(m, f, int32(uint32(ac)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
aa:
	fR = *(*int32)(unsafe.Add(a, uint32(cB+cF)))
	if fR == aQ {
		aV = aR
		aW = cC
		goto s
	}
	goto ab
ad:
	fS = *(*int32)(unsafe.Add(a, uint32(cF+aU<<2)))
	if fS == aQ {
		aV = aT
		aW = cL
		goto s
	}
	goto ae
bu:
	cP = 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cP
	fT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fT + cP
	goto bv
bw:
	ac = cQ << (uint(32-fV) % 32)
	goto bx
af:
	aY = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	fY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY)+8))))
	if fY == 0 {
		goto c
	}
	fZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(fZ)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		aZ = n
		goto t
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+16)))
	if f0 == 1 {
		goto by
	}
bz:
	f5 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn3508(m, f5, n, f7)
	a = m.M
	b = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if cT == 0 {
		goto c
	}
	aZ = cT
t:
	cU = *(*int32)(unsafe.Add(a, uint32(aZ&-1048576)))
	if cU == 0 {
		goto c
	}
	G = cU
	goto ag
by:
	f1 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+68))
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3+172)))
	if f2 != f4 {
		aZ = n
		goto t
	}
	goto bz
ah:
	*(*int32)(unsafe.Add(a, uint32(G)+156)) = 0
	goto c
ai:
	ae = cV
	goto aj
ak:
	c2 = int32(1) << (uint(c1) % 32)
	goto al
u:
	if uint32(a5) < 2 {
		goto c
	}
	if a5&1 != 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
bB:
	ge = *(*int32)(unsafe.Add(a, uint32(g)+12))
	de = 1
	df = ge - de
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = df
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	gg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gg != 0 {
		goto bC
	}
	af = 0
bD:
	if base.B2i32(uint32(af) < 5)|base.B2i32(uint32(int32(uint32(af)>>2)) < uint32(df)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	gh = Fn1135(m, g, int32(uint32(af)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
am:
	gb = *(*int32)(unsafe.Add(a, uint32(cZ+c3)))
	if gb == a0 {
		a5 = a1
		a6 = c0
		goto u
	}
	goto an
ap:
	gc = *(*int32)(unsafe.Add(a, uint32(c3+a4<<2)))
	if gc == a0 {
		a5 = a3
		a6 = c9
		goto u
	}
	goto aq
bA:
	dd = 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dd
	gd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gd + dd
	goto bB
bC:
	af = de << (uint(32-gf) % 32)
	goto bD
ar:
	dg = *(*int32)(unsafe.Add(a, uint32(a7)))
	if dg != 4 {
		goto bE
	}
bF:
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
	goto as
bE:
	m.StepsLeft = b - 1
	Fn1062(m, dg)
	a = m.M
	b = m.StepsLeft
	goto bF
au:
	gl = m.G0
	ah = gl - 16
	m.G0 = ah
	o = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if o == 0 {
		goto h
	}
	a9 = I + 4
	ai = o & -1048576
	dk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dk == 0 {
		goto bG
	}
	J = dk
bH:
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = a9
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(J)+273)))
	if gx != 1 {
		goto h
	}
	gy = *(*int32)(unsafe.Add(a, uint32(J)+156))
	if a9 == gy {
		goto bI
	}
	m.StepsLeft = b - 1
	Fn1413(m, J+128, ah+12)
	a = m.M
	b = m.StepsLeft
h:
	x = *(*int32)(unsafe.Add(a, uint32(I)))
	switch x & 7 {
	case 0, 4:
		goto bJ
	default:
	}
n:
	m.G0 = ah + 16
	goto av
bG:
	ba = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	gm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba)+8))))
	if gm == 0 {
		goto h
	}
	gn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(gn)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		bb = o
		goto v
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+16)))
	if gp == 1 {
		goto bK
	}
bL:
	gu = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn3508(m, gu, o, gw)
	a = m.M
	b = m.StepsLeft
	dl = *(*int32)(unsafe.Add(a, uint32(a9)))
	if dl == 0 {
		goto h
	}
	bb = dl
v:
	dm = *(*int32)(unsafe.Add(a, uint32(bb&-1048576)))
	if dm == 0 {
		goto h
	}
	J = dm
	goto bH
bK:
	gq = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+68))
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs+172)))
	if gr != gt {
		bb = o
		goto v
	}
	goto bL
bI:
	*(*int32)(unsafe.Add(a, uint32(J)+156)) = 0
	goto h
bJ:
	dn = x & -8
	K = x & -1048576
	gz = *(*int32)(unsafe.Add(a, uint32(K)))
	if gz == 0 {
		goto bM
	}
	gA = *(*int32)(unsafe.Add(a, uint32(dn-8)))
	do = gA & -4
bN:
	gB = *(*int32)(unsafe.Add(a, uint32(do)))
	gC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gB)+8))))
	if gC == 0 {
		goto n
	}
	gD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(x)>>6)&16380-192)))))
	if int32(uint32(gD)>>(uint(int32(uint32(x)>>3))%32))&1 != 0 {
		goto n
	}
	dp = *(*int32)(unsafe.Add(a, uint32(K)+32))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+16)))
	if gE == 1 {
		goto bO
	}
bP:
	gJ = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(x&-4096)+4)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn3508(m, gJ, dn, gL)
	a = m.M
	b = m.StepsLeft
	goto n
bM:
	do = K + 32
	goto bN
bO:
	gF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+68))
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH+172)))
	if gG != gI {
		goto n
	}
	goto bP
aw:
	gP = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ds)+56)), base.Ui32(dr)))
	goto ax
ay:
	bd = bc
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gR = Fn1732(m, bd)
	a = m.M
	b = m.StepsLeft
	du = 28
	if uint32(gR+du) < uint32(bc+dt*28) {
		bd = bd + du
		goto bQ
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	be = gS
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1062(m, be)
	a = m.M
	b = m.StepsLeft
	goto aB
aC:
	p = bf
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = m.G0
	aj = gT - 16
	m.G0 = aj
	y = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if y == 0 {
		goto l
	}
	ak = y & -1048576
	gU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if gU != 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	gV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bg)+8))))
	if gV == 0 {
		goto l
	}
	gW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(gW)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto l
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+16)))
	if gX == 1 {
		goto bS
	}
bT:
	g2 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn3508(m, g2, y, g4)
	a = m.M
	b = m.StepsLeft
l:
	z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if z == 0 {
		goto m
	}
	al = z & -1048576
	g5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if g5 != 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(al)+32))
	g6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bh)+8))))
	if g6 == 0 {
		goto m
	}
	g7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(z)>>6)&16380-192)))))
	if int32(uint32(g7)>>(uint(int32(uint32(z)>>3))%32))&1 != 0 {
		goto m
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+16)))
	if g8 == 1 {
		goto bU
	}
bV:
	hd = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(z&-4096)+4)))
	hf = *(*int32)(unsafe.Add(a, uint32(he<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn3508(m, hd, z, hf)
	a = m.M
	b = m.StepsLeft
m:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto i
	}
	am = q & -1048576
	dw = *(*int32)(unsafe.Add(a, uint32(am)))
	if dw == 0 {
		goto bW
	}
	L = dw
bX:
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = p
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(L)+273)))
	if hq != 1 {
		goto i
	}
	hr = *(*int32)(unsafe.Add(a, uint32(L)+156))
	if p == hr {
		goto bY
	}
	m.StepsLeft = b - 1
	Fn1413(m, L+128, aj+12)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = aj + 16
	dz = p + 24
	if uint32(dz) < uint32(bf+dv*24) {
		p = dz
		goto bR
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bk = hs
	goto aD
bS:
	gY = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+68))
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0+172)))
	if gZ != g1 {
		goto l
	}
	goto bT
bU:
	g9 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+68))
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb+172)))
	if ha != hc {
		goto m
	}
	goto bV
bW:
	bi = *(*int32)(unsafe.Add(a, uint32(am)+32))
	hg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)+8))))
	if hg == 0 {
		goto i
	}
	hh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(hh)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		bj = q
		goto w
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+16)))
	if hi == 1 {
		goto bZ
	}
b0:
	hn = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn3508(m, hn, q, hp)
	a = m.M
	b = m.StepsLeft
	dx = *(*int32)(unsafe.Add(a, uint32(p)))
	if dx == 0 {
		goto i
	}
	bj = dx
w:
	dy = *(*int32)(unsafe.Add(a, uint32(bj&-1048576)))
	if dy == 0 {
		goto i
	}
	L = dy
	goto bX
bZ:
	hj = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+68))
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl+172)))
	if hk != hm {
		bj = q
		goto w
	}
	goto b0
bY:
	*(*int32)(unsafe.Add(a, uint32(L)+156)) = 0
	goto i
aE:
	m.StepsLeft = b - 1
	Fn1062(m, bk)
	a = m.M
	b = m.StepsLeft
	goto aF
aG:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	dA = int32(1) << (uint(32-ht) % 32)
	bl = an
	r = an + dA<<2
	dB = dA
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 2 <= uint32(hu) {
		goto b2
	}
b3:
	dI = dB - 1
	if dI != 0 {
		bl = bl + 4
		r = r + 8
		dB = dI
		goto b1
	}
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	goto aH
b2:
	hv = m.G0
	A = hv - 16
	m.G0 = A
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		goto j
	}
	bm = r + 4
	ao = s & -1048576
	dC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if dC == 0 {
		goto b4
	}
	N = dC
b5:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bm
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(N)+273)))
	if hG != 1 {
		goto j
	}
	hH = *(*int32)(unsafe.Add(a, uint32(N)+156))
	if bm == hH {
		goto b6
	}
	m.StepsLeft = b - 1
	Fn1413(m, N+128, A+8)
	a = m.M
	b = m.StepsLeft
j:
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	if t == 0 {
		goto k
	}
	ap = t & -1048576
	dF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if dF == 0 {
		goto b7
	}
	O = dF
b8:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = r
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(O)+273)))
	if hS != 1 {
		goto k
	}
	hT = *(*int32)(unsafe.Add(a, uint32(O)+156))
	if r == hT {
		goto b9
	}
	m.StepsLeft = b - 1
	Fn1413(m, O+128, A+12)
	a = m.M
	b = m.StepsLeft
k:
	m.G0 = A + 16
	goto b3
b4:
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	hw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bn)+8))))
	if hw == 0 {
		goto j
	}
	hx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(hx)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		bo = s
		goto x
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+16)))
	if hy == 1 {
		goto ca
	}
cb:
	hD = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn3508(m, hD, s, hF)
	a = m.M
	b = m.StepsLeft
	dD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if dD == 0 {
		goto j
	}
	bo = dD
x:
	dE = *(*int32)(unsafe.Add(a, uint32(bo&-1048576)))
	if dE == 0 {
		goto j
	}
	N = dE
	goto b5
ca:
	hz = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+68))
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB+172)))
	if hA != hC {
		bo = s
		goto x
	}
	goto cb
b6:
	*(*int32)(unsafe.Add(a, uint32(N)+156)) = 0
	goto j
b7:
	bp = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	hI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bp)+8))))
	if hI == 0 {
		goto k
	}
	hJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap+int32(uint32(t)>>6)&16380-192)))))
	if int32(uint32(hJ)>>(uint(int32(uint32(t)>>3))%32))&1 != 0 {
		bq = t
		goto y
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+16)))
	if hK == 1 {
		goto cc
	}
cd:
	hP = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(t&-4096)+4)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn3508(m, hP, t, hR)
	a = m.M
	b = m.StepsLeft
	dG = *(*int32)(unsafe.Add(a, uint32(r)))
	if dG == 0 {
		goto k
	}
	bq = dG
y:
	dH = *(*int32)(unsafe.Add(a, uint32(bq&-1048576)))
	if dH == 0 {
		goto k
	}
	O = dH
	goto b8
cc:
	hL = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+68))
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN+172)))
	if hM != hO {
		bq = t
		goto y
	}
	goto cd
b9:
	*(*int32)(unsafe.Add(a, uint32(O)+156)) = 0
	goto k
aI:
	hU = m.G1
	B = br
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(B)))
	if u == 0 {
		goto g
	}
	aq = u & -1048576
	dK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if dK == 0 {
		goto cf
	}
	P = dK
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+273)))
	if h4 != 1 {
		goto g
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(P)+156))
	if h5 == B {
		goto ch
	}
	h = P + 128
	h6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if h6 == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dN = -2
	bu = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dO = bu * -480352335
	if uint32(dO) <= 1 {
		goto ci
	}
	ar = dO & dN
cj:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	dQ = int32(uint32(ar) >> (uint(dP) % 32))
	dR = dQ << 2
	dS = Q + dR
	bv = *(*int32)(unsafe.Add(a, uint32(dS)))
	if bv == 0 {
		goto g
	}
	dT = 32 - dP
	if Q != 0 {
		goto ck
	}
	dU = 0
cl:
	dV = Q + dU<<2
	if ar == bv&-2 {
		goto cm
	}
cn:
	dW = -1
	dX = int32(int64(dW<<(uint(dT)%32)) ^ int64(dW))
	dY = dX & (dQ + 1)
	dZ = Q + dY<<2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if d0 == 0 {
		goto g
	}
	bw = 2
	bx = d0
	by = dY
	d1 = dZ
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == bx&-2 {
		goto cp
	}
cq:
	d2 = (bw + by) & dX
	d3 = Q + d2<<2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if d4 != 0 {
		bw = bw + 1
		bx = d4
		by = d2
		d1 = d3
		goto co
	}
g:
	d8 = B + 12
	if uint32(d8) < uint32(br+dJ*12) {
		B = d8
		goto ce
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bB = ie
	goto aJ
cf:
	bs = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	hV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bs)+8))))
	if hV == 0 {
		goto g
	}
	hW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq+int32(uint32(u)>>6)&16380-192)))))
	if int32(uint32(hW)>>(uint(int32(uint32(u)>>3))%32))&1 != 0 {
		bt = u
		goto z
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+16)))
	if hX == 1 {
		goto cr
	}
cs:
	h1 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn3508(m, h1, u, h3)
	a = m.M
	b = m.StepsLeft
	dL = *(*int32)(unsafe.Add(a, uint32(B)))
	if dL == 0 {
		goto g
	}
	bt = dL
z:
	dM = *(*int32)(unsafe.Add(a, uint32(bt&-1048576)))
	if dM == 0 {
		goto g
	}
	P = dM
	goto cg
cr:
	hY = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+68))
	h0 = *(*int32)(unsafe.Add(a, uint32(hU+172)))
	if hZ != h0 {
		bt = u
		goto z
	}
	goto cs
ch:
	*(*int32)(unsafe.Add(a, uint32(P)+156)) = 0
	goto g
ci:
	ar = dN
	goto cj
ck:
	dU = int32(1) << (uint(dT) % 32)
	goto cl
A:
	if uint32(bz) < 2 {
		goto g
	}
	if bz&1 != 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
cu:
	ia = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d6 = 1
	d7 = ia - d6
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d7
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ic = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ic != 0 {
		goto cv
	}
	as = 0
cw:
	if base.B2i32(uint32(as) < 5)|base.B2i32(uint32(int32(uint32(as)>>2)) < uint32(d7)) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	id = Fn1135(m, h, int32(uint32(as)>>1))
	a = m.M
	b = m.StepsLeft
	goto g
cm:
	h7 = *(*int32)(unsafe.Add(a, uint32(dR+dV)))
	if h7 == bu {
		bz = bv
		bA = dS
		goto A
	}
	goto cn
cp:
	h8 = *(*int32)(unsafe.Add(a, uint32(dV+by<<2)))
	if h8 == bu {
		bz = bx
		bA = d1
		goto A
	}
	goto cq
ct:
	d5 = 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = d5
	h9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = h9 + d5
	goto cu
cv:
	as = d6 << (uint(32-ib) % 32)
	goto cw
aK:
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
	goto aL
aM:
	bD = *(*int32)(unsafe.Add(a, uint32(at)+32))
	ig = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bD)+8))))
	if ig == 0 {
		goto d
	}
	ih = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at+int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(ih)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		bE = v
		goto B
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+16)))
	if ii == 1 {
		goto cx
	}
cy:
	in = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	ip = *(*int32)(unsafe.Add(a, uint32(io<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn3508(m, in, v, ip)
	a = m.M
	b = m.StepsLeft
	ea = *(*int32)(unsafe.Add(a, uint32(bC)))
	if ea == 0 {
		goto d
	}
	bE = ea
B:
	eb = *(*int32)(unsafe.Add(a, uint32(bE&-1048576)))
	if eb == 0 {
		goto d
	}
	R = eb
	goto aN
cx:
	ij = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+68))
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il+172)))
	if ik != im {
		bE = v
		goto B
	}
	goto cy
aO:
	*(*int32)(unsafe.Add(a, uint32(R)+156)) = 0
	goto d
aP:
	au = ec
	goto aQ
aR:
	ej = int32(1) << (uint(ei) % 32)
	goto aS
C:
	if uint32(bK) < 2 {
		goto d
	}
	if bK&1 != 0 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
cA:
	iw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ev = 1
	ew = iw - ev
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ew
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	iy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if iy != 0 {
		goto cB
	}
	av = 0
cC:
	if base.B2i32(uint32(av) < 5)|base.B2i32(uint32(int32(uint32(av)>>2)) < uint32(ew)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	iz = Fn1135(m, i, int32(uint32(av)>>1))
	a = m.M
	b = m.StepsLeft
	goto d
aT:
	it = *(*int32)(unsafe.Add(a, uint32(eg+ek)))
	if it == bF {
		bK = bG
		bL = eh
		goto C
	}
	goto aU
aW:
	iu = *(*int32)(unsafe.Add(a, uint32(ek+bJ<<2)))
	if iu == bF {
		bK = bI
		bL = eq
		goto C
	}
	goto aX
cz:
	eu = 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = eu
	iv = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = iv + eu
	goto cA
cB:
	av = ev << (uint(32-ix) % 32)
	goto cC
aY:
	bN = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	iA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bN)+8))))
	if iA == 0 {
		goto e
	}
	iB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(iB)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		bO = w
		goto D
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+16)))
	if iC == 1 {
		goto cD
	}
cE:
	iH = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn3508(m, iH, w, iJ)
	a = m.M
	b = m.StepsLeft
	ey = *(*int32)(unsafe.Add(a, uint32(bM)))
	if ey == 0 {
		goto e
	}
	bO = ey
D:
	ez = *(*int32)(unsafe.Add(a, uint32(bO&-1048576)))
	if ez == 0 {
		goto e
	}
	T = ez
	goto aZ
cD:
	iD = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+68))
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF+172)))
	if iE != iG {
		bO = w
		goto D
	}
	goto cE
a0:
	*(*int32)(unsafe.Add(a, uint32(T)+156)) = 0
	goto e
a1:
	ax = eA
	goto a2
a3:
	eH = int32(1) << (uint(eG) % 32)
	goto a4
E:
	if uint32(bU) < 2 {
		goto e
	}
	if bU&1 != 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
cG:
	iQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eT = 1
	eU = iQ - eT
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = eU
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	iS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if iS != 0 {
		goto cH
	}
	ay = 0
cI:
	if base.B2i32(uint32(ay) < 5)|base.B2i32(uint32(int32(uint32(ay)>>2)) < uint32(eU)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	iT = Fn1135(m, j, int32(uint32(ay)>>1))
	a = m.M
	b = m.StepsLeft
	goto e
a5:
	iN = *(*int32)(unsafe.Add(a, uint32(eE+eI)))
	if iN == bP {
		bU = bQ
		bV = eF
		goto E
	}
	goto a6
a8:
	iO = *(*int32)(unsafe.Add(a, uint32(eI+bT<<2)))
	if iO == bP {
		bU = bS
		bV = eO
		goto E
	}
	goto a9
cF:
	eS = 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = eS
	iP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = iP + eS
	goto cG
cH:
	ay = eT << (uint(32-iR) % 32)
	goto cI
ba:
	bX = *(*int32)(unsafe.Add(a, uint32(az)+32))
	iU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bX)+8))))
	if iU == 0 {
		goto f
	}
	iV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(az+int32(uint32(V)>>6)&16380-192)))))
	if int32(uint32(iV)>>(uint(int32(uint32(V)>>3))%32))&1 != 0 {
		b5 = aC
		goto F
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+16)))
	if iW == 1 {
		goto cJ
	}
cK:
	i1 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(V&-4096)+4)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn3508(m, i1, V, i3)
	a = m.M
	b = m.StepsLeft
	fi = *(*int64)(unsafe.Add(a, uint32(bW)))
	if uint64(fi) < 18446743571198377984 {
		goto f
	}
	b5 = fi
F:
	eW = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b5)&-1048576)))
	if eW == 0 {
		goto f
	}
	d = eW
	goto bb
cJ:
	iX = *(*int32)(unsafe.Add(a, uint32(az)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+68))
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ+172)))
	if iY != i0 {
		b5 = aC
		goto F
	}
	goto cK
bc:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	goto f
bd:
	aA = eX
	goto be
bf:
	e4 = int32(1) << (uint(e3) % 32)
	goto bg
G:
	if uint32(b3) < 2 {
		goto f
	}
	if b3&1 != 0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
cM:
	ja = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fg = 1
	fh = ja - fg
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fh
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	jc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jc != 0 {
		goto cN
	}
	aB = 0
cO:
	if base.B2i32(uint32(aB) < 5)|base.B2i32(uint32(int32(uint32(aB)>>2)) < uint32(fh)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	jd = Fn1135(m, d, int32(uint32(aB)>>1))
	a = m.M
	b = m.StepsLeft
	goto f
bh:
	i7 = *(*int32)(unsafe.Add(a, uint32(e1+e5)))
	if i7 == bY {
		b3 = bZ
		b4 = e2
		goto G
	}
	goto bi
bk:
	i8 = *(*int32)(unsafe.Add(a, uint32(e5+b2<<2)))
	if i8 == bY {
		b3 = b1
		b4 = fb
		goto G
	}
	goto bl
cL:
	ff = 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ff
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i9 + ff
	goto cM
cN:
	aB = fg << (uint(32-jb) % 32)
	goto cO
}
func Fn2214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var ej, c, bB, l, bC, bD, g, I, a0, r, a1, s, b, as, at, aO int32
	var au, av, bE, bF, ek, el, em, en, eo, bG, t, q, a2, R, bH, ep int32
	var bI, eq, bJ, er, bK, bL, es, et, eu, ev, ew, bM, bN, ex, ey, ez int32
	var eA, eB, eC, eD, bO, bP, eE, eF, bQ, eG, f, h, u, a3, S, bR int32
	var eH, bS, eI, eJ, eK, bT, bU, eL, eM, eN, eO, bV, eP, eQ, eR, eS int32
	var eT, bW, bX, eU, eV, eW, eX, bY, bZ, eY, eZ, e0, e1, b0, b1, e2 int32
	var e3, e4, e5, b2, b3, e6, e7, e8, e9, aw, b4, b5, fa, fb, b6, fc int32
	var b7, b8, fd, fe, ff, fg, b9, ca, fh, fi, fj, fk, cb, cc, fl, fm int32
	var fn, fo, fp, a4, cd, y, a5, ax, a6, a7, a8, a9, ay, ce, fq, fr int32
	var fs, ba, T, bb, cf, ft, fu, cg, U, ch, ci, bc, bd, V, be, bf int32
	var bg, bh, az, cj, fv, fw, z, ck, fx, cl, cm, fy, cn, co, bi, W int32
	var cp, aP, cq, cr, aQ, C, cs, ct, cu, fz, fA, X, aR, cv, aA, bj int32
	var fB, fC, A, aB, aS, aC, aT, aD, fD, cw, cx, aU, D, cy, cz, cA int32
	var fE, fF, J, aE, cB, fG, fH, aF, cC, fI, aV, bk, cD, aG, bl, cE int32
	var cF, bm, cG, cH, cI, cJ, fJ, fK, p, aH, fL, Y, fM, fN, fO, bn int32
	var bo, cK, fP, cL, Z, cM, aI, fQ, fR, fS, aJ, cN, cO, cP, cQ, aa int32
	var cR, fT, fU, ab, e, ac, bp, ad, cS, cT, fV, cU, fW, fX, fY, fZ int32
	var cV, cW, f0, f1, f2, f3, f4, cX, f5, f6, f7, f8, f9, ga, gb, cY int32
	var cZ, gc, gd, ge, gf, gg, c0, v, aK, bq, i, ae, c1, c2, gh, c3 int32
	var gi, gj, gk, gl, c4, c5, gm, gn, c6, gp, c7, gq, c8, gr, c9, gs int32
	var da, db, gt, gu, gv, gw, gx, j, w, af, br, ag, dc, dd, gy, de int32
	var gz, gA, gB, gC, df, dg, gD, gE, dh, gF, di, gG, dj, gH, dk, gI int32
	var dl, dm, gJ, gK, gL, gM, gN, bs, ah, dn, gO, bt, gP, gQ, gR, gS int32
	var gT, do, dp, gU, gV, gW, gX, gY, bu, bv, ai, dq, dr, gZ, ds, g0 int32
	var g1, g2, g3, dt, du, g4, g5, g6, g7, g8, dv, g9, ha, hb, hc, hd int32
	var he, hf, dw, dx, hg, hh, hi, hj, hk, dy, k, o, aj, bw, ak, dz int32
	var hl, dA, hm, hn, ho, dB, dC, hp, hq, hr, hs, dD, ht, hu, hv, hw int32
	var hx, dE, dF, hy, hz, hA, hB, dG, dH, hC, hD, hE, hF, dI, dJ, hG int32
	var hH, hI, hJ, dK, dL, hK, hL, hM, hN, bx, hO, hP, hQ, hR, hS, hT int32
	var hU, dM, dN, hV, hW, hX, hY, hZ, h0, h1, h2, dO, aL, n, dP, h3 int32
	var x, dQ, h4, by, h5, B, dR, dS, h6, K, dT, dU, h7, E, aM, bz int32
	var h8, dV, h9, aW, ia, al, am, ib, ic, id, F, dW, dX, ie, bA, an int32
	var dY, ig, aN, aX, ih, G, ii, aY, dZ, ao, d0, ij, H, d1, d2, d3 int32
	var ik, L, d4, d5, il, N, ap, aq, im, in, io, aZ, ar, d6, ip, O int32
	var d7, d8, iq, P, Q, ir, d9, is int32
	var it, iu, iv, ea, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, eb, iG int64
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW int64
	var ec, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb int64
	var jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr int64
	var js, jt, ju, jv, jw, jx, ed, jy, ee, jz, ef, jA, jB, jC, jD, jE int64
	var jF, jG, eg, jH, eh, jI, ei, jJ, jK, jL, jM, jN, jO, jP, jQ, jR int64
	var jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7 int64
	var j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn int64
	var ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD int64
	var kE, kF, kG, kH int64
	ej = m.G0
	c = ej - 48
	m.G0 = c
	bB = l0
	l = l1
	bC = l2
	bD = l3
ae:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	g = l - 12
	I = l - 8
	a0 = l - 32
	r = l - 36
	a1 = l - 20
	s = l - 24
	b = bB
	as = bC
	at = bD
n:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aO = l - b
	au = base.I32_div_s(aO, int32(12))
	switch au {
	case 0, 1:
		goto a
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	case 5:
		goto ai
	default:
	}
	if aO <= 287 {
		goto aj
	}
	if as == 0 {
		goto ak
	}
	e = b + int32(uint32(au)>>1)*12
	if 1537 <= uint32(aO) {
		goto al
	}
	bu = b + 4
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ai) < uint32(dq) {
		goto x
	}
	dr = e + 4
	if ai == dq {
		goto am
	}
an:
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ai) <= uint32(ds) {
		goto ao
	}
ap:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g1
	jT = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = jT
	g2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g2
	jU = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b))) = jU
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g3
	jV = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = jV
	dt = *(*int32)(unsafe.Add(a, uint32(b)))
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(du) <= uint32(dt) {
		goto aq
	}
ar:
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g6
	jW = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = jW
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g7
	jX = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e))) = jX
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g8
	jY = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = jY
b:
	dO = 1
	aL = as - dO
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	dP = at & dO
	if dP != 0 {
		goto as
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dQ = *(*int32)(unsafe.Add(a, uint32(b-12)))
	if uint32(dQ) < uint32(n) {
		G = x
		goto o
	}
	if dQ == n {
		goto at
	}
au:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(n) < uint32(by) {
		goto y
	}
	if n == by {
		goto av
	}
aw:
	B = b + 12
z:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(l) <= uint32(B) {
		E = B
		goto k
	}
	dR = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(n) < uint32(dR) {
		E = B
		goto k
	}
	dS = B + 12
	if dR != n {
		B = dS
		goto z
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if uint32(x) <= uint32(h6) {
		B = dS
		goto z
	}
	E = B
k:
	if uint32(l) <= uint32(E) {
		aW = l
		goto p
	}
	aM = g
	bz = by
ax:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(bz) <= uint32(n) {
		goto ay
	}
az:
	dV = aM - 12
	h9 = *(*int32)(unsafe.Add(a, uint32(dV)))
	aM = dV
	bz = h9
	goto ax
aA:
	m.G0 = c + 48
	m.StepsLeft = d
	return
a:
	goto aA
c:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h0
	kx = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = kx
	h1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h1
	ky = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ky
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h2
	kz = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = kz
	goto b
A:
	if uint32(ah) <= uint32(bx) {
		goto aB
	}
aC:
	hP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hP
	ko = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = kp
	hQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = hQ
	kq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = kq
	hR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = hR
	goto c
ah:
	dy = 12
	k = b + dy
	o = b + 24
	aj = l - dy
	bw = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	dz = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(ak) < uint32(dz) {
		goto B
	}
	if ak == dz {
		goto aD
	}
aE:
	dA = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(ak) <= uint32(dA) {
		goto aF
	}
aG:
	hn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ho
	j8 = *(*int64)(unsafe.Add(a, uint32(k)))
	j9 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(k))) = j9
	*(*int64)(unsafe.Add(a, uint32(o))) = j8
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = hn
	dB = *(*int32)(unsafe.Add(a, uint32(k)))
	dC = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(dC) <= uint32(dB) {
		goto aH
	}
aI:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hs
	ka = *(*int64)(unsafe.Add(a, uint32(b)))
	kb = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b))) = kb
	*(*int64)(unsafe.Add(a, uint32(k))) = ka
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = hr
d:
	dG = *(*int32)(unsafe.Add(a, uint32(aj)))
	dH = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(dH) <= uint32(dG) {
		goto aJ
	}
aK:
	hE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = hF
	ki = *(*int64)(unsafe.Add(a, uint32(o)))
	kj = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(o))) = kj
	*(*int64)(unsafe.Add(a, uint32(aj))) = ki
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = hE
	dI = *(*int32)(unsafe.Add(a, uint32(o)))
	dJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(dJ) <= uint32(dI) {
		goto aL
	}
aM:
	hI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = hJ
	kk = *(*int64)(unsafe.Add(a, uint32(k)))
	kl = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(k))) = kl
	*(*int64)(unsafe.Add(a, uint32(o))) = kk
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = hI
	dK = *(*int32)(unsafe.Add(a, uint32(k)))
	dL = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(dL) <= uint32(dK) {
		goto aN
	}
aO:
	hM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hN
	km = *(*int64)(unsafe.Add(a, uint32(b)))
	kn = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b))) = kn
	*(*int64)(unsafe.Add(a, uint32(k))) = km
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = hM
i:
	goto a
ai:
	f = b + 12
	h = b + 24
	u = b + 36
	a3 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(S) < uint32(bR) {
		goto C
	}
	if S == bR {
		goto aP
	}
aQ:
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(S) <= uint32(bS) {
		goto aR
	}
aS:
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eK
	iH = *(*int64)(unsafe.Add(a, uint32(f)))
	iI = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f))) = iI
	*(*int64)(unsafe.Add(a, uint32(h))) = iH
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = eJ
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(bU) <= uint32(bT) {
		goto aT
	}
aU:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eO
	iJ = *(*int64)(unsafe.Add(a, uint32(b)))
	iK = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = iK
	*(*int64)(unsafe.Add(a, uint32(f))) = iJ
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eN
e:
	bY = *(*int32)(unsafe.Add(a, uint32(u)))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(bZ) <= uint32(bY) {
		goto aV
	}
aW:
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e1
	iR = *(*int64)(unsafe.Add(a, uint32(h)))
	iS = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(h))) = iS
	*(*int64)(unsafe.Add(a, uint32(u))) = iR
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e0
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(b1) <= uint32(b0) {
		goto aX
	}
aY:
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e5
	iT = *(*int64)(unsafe.Add(a, uint32(f)))
	iU = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f))) = iU
	*(*int64)(unsafe.Add(a, uint32(h))) = iT
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e4
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(b3) <= uint32(b2) {
		goto aZ
	}
a0:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e9
	iV = *(*int64)(unsafe.Add(a, uint32(b)))
	iW = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = iW
	*(*int64)(unsafe.Add(a, uint32(f))) = iV
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e8
j:
	aw = l - 12
	b4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(b5) <= uint32(b4) {
		goto a1
	}
a2:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b6
	ec = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ec
	iX = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(u))) = iX
	fc = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = fc
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(aw))) = ec
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(b8) <= uint32(b7) {
		goto a3
	}
a4:
	iY = *(*int64)(unsafe.Add(a, uint32(u)))
	iZ = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(u))) = iZ
	*(*int64)(unsafe.Add(a, uint32(h))) = iY
	ff = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = fg
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ff
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ca) <= uint32(b9) {
		goto a5
	}
a6:
	i0 = *(*int64)(unsafe.Add(a, uint32(h)))
	i1 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(h))) = i1
	*(*int64)(unsafe.Add(a, uint32(f))) = i0
	fj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = fk
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fj
	cb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(cc) <= uint32(cb) {
		goto a7
	}
a8:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fn
	i2 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i3
	fo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fo
	i4 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = i4
	fp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fp
	goto a
ag:
	bG = 12
	t = l - bG
	q = b + bG
	a2 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(R) < uint32(bH) {
		goto D
	}
	if R == bH {
		goto a9
	}
ba:
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(R) <= uint32(bI) {
		goto bb
	}
bc:
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bJ
	ea = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ea
	iw = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(q))) = iw
	er = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(t))) = ea
	bK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(bL) <= uint32(bK) {
		goto bd
	}
be:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eu
	ix = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b))) = iy
	ev = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ev
	iz = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(q))) = iz
	ew = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ew
	goto a
af:
	av = l - 12
	bE = *(*int32)(unsafe.Add(a, uint32(av)))
	bF = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(bF) <= uint32(bE) {
		goto bf
	}
bg:
	em = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = em
	it = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = it
	en = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = en
	iu = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(b))) = iu
	eo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = eo
	iv = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(av))) = iv
	goto a
bf:
	if bE != bF {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l-8)))
	el = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(ek) <= uint32(el) {
		goto a
	}
	goto bg
D:
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(R) <= uint32(bM) {
		goto bh
	}
bi:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ey
	iA = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = iA
	ez = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ez
	iB = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b))) = iB
	eA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = eA
	iC = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(t))) = iC
	goto a
a9:
	ep = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(ep) < uint32(a2) {
		goto D
	}
	goto ba
bb:
	if R != bI {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l-8)))
	if uint32(eq) <= uint32(a2) {
		goto a
	}
	goto bc
bd:
	if bK != bL {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(b+16)))
	et = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(es) <= uint32(et) {
		goto a
	}
	goto be
E:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eB
	iD = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b))) = iE
	eC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eC
	iF = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(q))) = iF
	eD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = eD
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bP) <= uint32(bO) {
		goto bj
	}
bk:
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bQ
	eb = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eb
	iG = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(q))) = iG
	eG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(t))) = eb
	goto a
bh:
	bN = l - 8
	if R != bM {
		goto E
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bN)))
	if uint32(ex) <= uint32(a2) {
		goto E
	}
	goto bi
bj:
	if bO != bP {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bN)))
	eF = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if uint32(eE) <= uint32(eF) {
		goto a
	}
	goto bk
C:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(S) <= uint32(bV) {
		goto bl
	}
bm:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eR
	iL = *(*int64)(unsafe.Add(a, uint32(b)))
	iM = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b))) = iM
	*(*int64)(unsafe.Add(a, uint32(h))) = iL
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = eQ
	goto e
aP:
	eH = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(eH) < uint32(a3) {
		goto C
	}
	goto aQ
aR:
	if S != bS {
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if uint32(eI) <= uint32(a3) {
		goto e
	}
	goto aS
aT:
	if bT != bU {
		goto e
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b+16)))
	eM = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(eL) <= uint32(eM) {
		goto e
	}
	goto aU
F:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eT
	iN = *(*int64)(unsafe.Add(a, uint32(b)))
	iO = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = iO
	*(*int64)(unsafe.Add(a, uint32(f))) = iN
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eS
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(bX) <= uint32(bW) {
		goto bn
	}
bo:
	eW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eX
	iP = *(*int64)(unsafe.Add(a, uint32(f)))
	iQ = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f))) = iQ
	*(*int64)(unsafe.Add(a, uint32(h))) = iP
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = eW
	goto e
bl:
	if S != bV {
		goto F
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if uint32(eP) <= uint32(a3) {
		goto F
	}
	goto bm
bn:
	if bW != bX {
		goto e
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b+28)))
	eV = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if uint32(eU) <= uint32(eV) {
		goto e
	}
	goto bo
aV:
	if bY != bZ {
		goto j
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b+40)))
	eZ = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if uint32(eY) <= uint32(eZ) {
		goto j
	}
	goto aW
aX:
	if b0 != b1 {
		goto j
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	e3 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if uint32(e2) <= uint32(e3) {
		goto j
	}
	goto aY
aZ:
	if b2 != b3 {
		goto j
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	e7 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(e6) <= uint32(e7) {
		goto j
	}
	goto a0
a1:
	if b4 != b5 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l-8)))
	fb = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if uint32(fa) <= uint32(fb) {
		goto a
	}
	goto a2
a3:
	if b7 != b8 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b+40)))
	fe = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if uint32(fd) <= uint32(fe) {
		goto a
	}
	goto a4
a5:
	if b9 != ca {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b+28)))
	fi = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if uint32(fh) <= uint32(fi) {
		goto a
	}
	goto a6
a7:
	if cb != cc {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b+16)))
	fm = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(fl) <= uint32(fm) {
		goto a
	}
	goto a8
aj:
	a4 = b + 12
	cd = base.B2i32(l == b) | base.B2i32(a4 == l)
	if at&1 != 0 {
		goto bp
	}
	if cd != 0 {
		goto a
	}
	bd = b - 12
	be = b
	bg = a4
	bc = bd
	V = be
	bf = bg
bq:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(V+16)))
	az = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(cj) <= uint32(az) {
		goto br
	}
bs:
	fw = *(*int32)(unsafe.Add(a, uint32(V)+20))
	z = bc
bt:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ck = z + 20
	fx = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(z+32))) = fx
	cl = z + 12
	i7 = *(*int64)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(z+24))) = i7
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(cm) <= uint32(az) {
		goto bu
	}
bv:
	z = z - 12
	goto bt
bp:
	if cd != 0 {
		goto a
	}
	a5 = b
	a6 = a4
	a8 = 0
	y = a5
	ax = a6
	a7 = a8
bw:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(ce) <= uint32(ay) {
		goto bx
	}
by:
	fr = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = fs
	i5 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(ax))) = i5
	if y == b {
		U = b
		goto q
	}
	ba = a7
bz:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	T = ba + b
	bb = T - 12
	cf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if uint32(cf) <= uint32(ay) {
		goto bA
	}
bB:
	fu = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = fu
	i6 = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(T))) = i6
	cg = ba - 12
	if cg != 0 {
		ba = cg
		goto bz
	}
	U = b
q:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = fr
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(U))) = ay
G:
	ch = 12
	ci = ax + ch
	if ci != l {
		a5 = ax
		a6 = ci
		a8 = a7 + ch
		y = a5
		ax = a6
		a7 = a8
		goto bw
	}
	goto a
bx:
	if ce != ay {
		goto G
	}
	fq = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if uint32(a9) <= uint32(fq) {
		goto G
	}
	goto by
bA:
	if ay != cf {
		U = T
		goto q
	}
	ft = *(*int32)(unsafe.Add(a, uint32(T-8)))
	if uint32(a9) <= uint32(ft) {
		U = T
		goto q
	}
	goto bB
r:
	cn = 12
	co = bf + cn
	if co != l {
		bd = bc + cn
		be = bf
		bg = co
		bc = bd
		V = be
		bf = bg
		goto bq
	}
	goto a
br:
	if az != cj {
		goto r
	}
	fv = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if uint32(bh) <= uint32(fv) {
		goto r
	}
	goto bs
bC:
	*(*int32)(unsafe.Add(a, uint32(ck))) = fw
	*(*int32)(unsafe.Add(a, uint32(z+16))) = bh
	*(*int32)(unsafe.Add(a, uint32(cl))) = az
	goto r
H:
	goto bC
bu:
	if az != cm {
		goto H
	}
	fy = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if uint32(bh) <= uint32(fy) {
		goto H
	}
	goto bv
ak:
	if l == b {
		goto a
	}
	bi = int32(uint32(au-2) >> 1)
	W = bi
bD:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if bi < W {
		goto s
	}
	cp = 12
	aP = b + W*cp
	cq = 1
	cr = W << (uint(cq) % 32)
	aQ = cr | cq
	C = b + aQ*cp
	cs = cr + 2
	if au <= cs {
		goto bE
	}
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	cu = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if uint32(ct) < uint32(cu) {
		goto I
	}
	if ct != cu {
		goto bF
	}
	fz = *(*int32)(unsafe.Add(a, uint32(C+4)))
	fA = *(*int32)(unsafe.Add(a, uint32(C+16)))
	if uint32(fA) < uint32(fz) {
		goto I
	}
	X = C
	aR = aQ
t:
	cv = *(*int32)(unsafe.Add(a, uint32(X)))
	aA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(cv) < uint32(aA) {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	if cv == aA {
		goto bG
	}
bH:
	fC = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aB = X
	aC = aR
	aD = aP
	A = aB
	aS = aC
	aT = aD
J:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	fD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = fD
	i8 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(aT))) = i8
	if bi < aS {
		goto K
	}
	cw = 1
	cx = aS << (uint(cw) % 32)
	aU = cx | cw
	D = b + aU*12
	cy = cx + 2
	if au <= cy {
		goto bI
	}
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	cA = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if uint32(cz) < uint32(cA) {
		goto L
	}
	if cz != cA {
		goto bJ
	}
	fE = *(*int32)(unsafe.Add(a, uint32(D+4)))
	fF = *(*int32)(unsafe.Add(a, uint32(D+16)))
	if uint32(fF) < uint32(fE) {
		goto L
	}
	J = D
	aE = aU
u:
	cB = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(cB) < uint32(aA) {
		goto K
	}
	if cB != aA {
		aB = J
		aC = aE
		aD = A
		A = aB
		aS = aC
		aT = aD
		goto J
	}
	fG = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if uint32(fG) <= uint32(bj) {
		aB = J
		aC = aE
		aD = A
		A = aB
		aS = aC
		aT = aD
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = fC
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
s:
	if W != 0 {
		W = W - 1
		goto bD
	}
	fH = base.I32_div_u_s(aO, int32(12))
	aF = fH
	cC = l
bK:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fI
	i9 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i9
	aV = b
	bk = 0
bL:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cD = 12
	aG = aV + bk*cD
	bl = aG + cD
	cE = 1
	cF = bk << (uint(cE) % 32)
	bm = cF | cE
	cG = cF + 2
	if aF <= cG {
		p = bl
		aH = bm
		goto v
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	cI = aG + 24
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if uint32(cJ) <= uint32(cH) {
		goto bM
	}
bN:
	p = cI
	aH = cG
v:
	fL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = fL
	ja = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = ja
	if aH <= int32(uint32(aF-2)>>1) {
		aV = p
		bk = aH
		goto bL
	}
	Y = cC - 12
	if Y == p {
		goto bO
	}
	fN = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = fN
	jc = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(p))) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(Y))) = jd
	fO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = fO
	bn = p - b + 12
	if bn < 13 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p+4)))
	cK = 12
	fP = base.I32_div_u_s(bn, cK)
	cL = int32(uint32(fP-2) >> 1)
	Z = b + cL*cK
	cM = *(*int32)(unsafe.Add(a, uint32(Z)))
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(aI) <= uint32(cM) {
		goto bP
	}
bQ:
	je = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(p))) = je
	fR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = fS
	if uint32(bn) < 48 {
		goto bR
	}
	aJ = Z
	cN = cL
bS:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cO = 1
	cP = cN - cO
	cQ = int32(uint32(cP) >> (uint(cO) % 32))
	aa = b + cQ*12
	cR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(cR) < uint32(aI) {
		goto M
	}
	if aI != cR {
		goto bT
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if uint32(bo) < uint32(fT) {
		goto M
	}
	ab = aJ
w:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = fR
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI
l:
	if 2 < aF {
		aF = aF - 1
		cC = Y
		goto bK
	}
	goto a
bE:
	X = C
	aR = aQ
	goto t
I:
	X = C + 12
	aR = cs
	goto t
bF:
	X = C
	aR = aQ
	goto t
bG:
	fB = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if uint32(bj) < uint32(fB) {
		goto s
	}
	goto bH
bI:
	J = D
	aE = aU
	goto u
L:
	J = D + 12
	aE = cy
	goto u
bJ:
	J = D
	aE = aU
	goto u
bM:
	if cJ != cH {
		p = bl
		aH = bm
		goto v
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	fK = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	if uint32(fJ) <= uint32(fK) {
		p = bl
		aH = bm
		goto v
	}
	goto bN
bO:
	fM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = fM
	jb = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(p))) = jb
	goto l
bP:
	if aI != cM {
		goto l
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if uint32(fQ) <= uint32(bo) {
		goto l
	}
	goto bQ
bR:
	ab = Z
	goto w
bU:
	ab = aa
	goto w
M:
	fU = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = fU
	jf = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = jf
	if 1 < uint32(cP) {
		aJ = aa
		cN = cQ
		goto bS
	}
	goto bU
bT:
	ab = aJ
	goto w
al:
	ac = e + 4
	bp = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	cS = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(ad) < uint32(cS) {
		goto N
	}
	cT = b + 4
	if ad == cS {
		goto bV
	}
bW:
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ad) <= uint32(cU) {
		goto bX
	}
bY:
	fX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fX
	jg = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = jg
	fY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fY
	jh = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e))) = jh
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = fZ
	ji = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = ji
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	cW = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(cW) <= uint32(cV) {
		goto bZ
	}
b0:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f2
	jj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = jj
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f3
	jk = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = jk
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f4
	jl = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = jl
f:
	c0 = 12
	v = b + c0
	aK = e - 8
	bq = *(*int32)(unsafe.Add(a, uint32(aK)))
	i = e - c0
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ae) < uint32(c1) {
		goto O
	}
	c2 = b + 16
	if ae == c1 {
		goto b1
	}
b2:
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(ae) <= uint32(c3) {
		goto b3
	}
b4:
	gj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gj
	jv = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = jv
	gk = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = gk
	jw = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(i))) = jw
	gl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = gl
	jx = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(s))) = jx
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	c5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(c5) <= uint32(c4) {
		goto b5
	}
b6:
	c6 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c6
	ed = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ed
	jy = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(v))) = jy
	gp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = gp
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c6
	*(*int64)(unsafe.Add(a, uint32(i))) = ed
g:
	j = e + 12
	w = b + 24
	af = e + 16
	br = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(ag) < uint32(dc) {
		goto P
	}
	dd = b + 28
	if ag == dc {
		goto b7
	}
b8:
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(ag) <= uint32(de) {
		goto b9
	}
ca:
	gA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gA
	jE = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = jE
	gB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = gB
	jF = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(j))) = jF
	gC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = gC
	jG = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(r))) = jG
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(dg) <= uint32(df) {
		goto cb
	}
cc:
	dh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dh
	eg = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eg
	jH = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(w))) = jH
	gF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = gF
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dh
	*(*int64)(unsafe.Add(a, uint32(j))) = eg
h:
	bs = *(*int32)(unsafe.Add(a, uint32(ac)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	dn = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ah) < uint32(dn) {
		goto cd
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if ah == dn {
		goto ce
	}
cf:
	if uint32(ah) <= uint32(bt) {
		goto cg
	}
ch:
	gR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gR
	jN = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e))) = jO
	gS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gS
	jP = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = jP
	gT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = gT
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	dp = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(dp) <= uint32(do) {
		goto ci
	}
cj:
	gW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gW
	jQ = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(i))) = jR
	gX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = gX
	jS = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = jS
	gY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gY
	goto c
N:
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ad) <= uint32(cX) {
		goto ck
	}
cl:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f6
	jm = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = jm
	f7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f7
	jn = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b))) = jn
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f8
	jo = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = jo
	goto f
bV:
	fV = *(*int32)(unsafe.Add(a, uint32(cT)))
	if uint32(fV) < uint32(bp) {
		goto N
	}
	goto bW
bX:
	if ad != cU {
		goto f
	}
	fW = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(fW) <= uint32(bp) {
		goto f
	}
	goto bY
bZ:
	if cV != cW {
		goto f
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	f1 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if uint32(f0) <= uint32(f1) {
		goto f
	}
	goto b0
Q:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f9
	jp = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = jp
	ga = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ga
	jq = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = jq
	gb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gb
	jr = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = jr
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(cZ) <= uint32(cY) {
		goto cm
	}
cn:
	ge = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ge
	js = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = js
	gf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gf
	jt = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e))) = jt
	gg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = gg
	ju = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = ju
	goto f
ck:
	if ad != cX {
		goto Q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(f5) <= uint32(bp) {
		goto Q
	}
	goto cl
cm:
	if cY != cZ {
		goto f
	}
	gc = *(*int32)(unsafe.Add(a, uint32(I)))
	gd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(gc) <= uint32(gd) {
		goto f
	}
	goto cn
O:
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(ae) <= uint32(c7) {
		goto co
	}
cp:
	c8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c8
	ee = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ee
	jz = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(v))) = jz
	gr = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = gr
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c8
	*(*int64)(unsafe.Add(a, uint32(s))) = ee
	goto g
b1:
	gh = *(*int32)(unsafe.Add(a, uint32(c2)))
	if uint32(gh) < uint32(bq) {
		goto O
	}
	goto b2
b3:
	if ae != c3 {
		goto g
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a1)))
	if uint32(gi) <= uint32(bq) {
		goto g
	}
	goto b4
b5:
	if c4 != c5 {
		goto g
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aK)))
	gn = *(*int32)(unsafe.Add(a, uint32(c2)))
	if uint32(gm) <= uint32(gn) {
		goto g
	}
	goto b6
R:
	c9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c9
	ef = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ef
	jA = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(v))) = jA
	gs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = gs
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c9
	*(*int64)(unsafe.Add(a, uint32(i))) = ef
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(db) <= uint32(da) {
		goto cq
	}
cr:
	gv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gv
	jB = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = jB
	gw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = gw
	jC = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(i))) = jC
	gx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = gx
	jD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(s))) = jD
	goto g
co:
	if ae != c7 {
		goto R
	}
	gq = *(*int32)(unsafe.Add(a, uint32(a1)))
	if uint32(gq) <= uint32(bq) {
		goto R
	}
	goto cp
cq:
	if da != db {
		goto g
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a1)))
	gu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(gt) <= uint32(gu) {
		goto g
	}
	goto cr
P:
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(ag) <= uint32(di) {
		goto cs
	}
ct:
	dj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dj
	eh = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eh
	jI = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(w))) = jI
	gH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = gH
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dj
	*(*int64)(unsafe.Add(a, uint32(r))) = eh
	goto h
b7:
	gy = *(*int32)(unsafe.Add(a, uint32(dd)))
	if uint32(gy) < uint32(br) {
		goto P
	}
	goto b8
b9:
	if ag != de {
		goto h
	}
	gz = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(gz) <= uint32(br) {
		goto h
	}
	goto ca
cb:
	if df != dg {
		goto h
	}
	gD = *(*int32)(unsafe.Add(a, uint32(af)))
	gE = *(*int32)(unsafe.Add(a, uint32(dd)))
	if uint32(gD) <= uint32(gE) {
		goto h
	}
	goto cc
S:
	dk = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dk
	ei = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ei
	jJ = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(w))) = jJ
	gI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = gI
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dk
	*(*int64)(unsafe.Add(a, uint32(j))) = ei
	dl = *(*int32)(unsafe.Add(a, uint32(r)))
	dm = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(dm) <= uint32(dl) {
		goto cu
	}
cv:
	gL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gL
	jK = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = jK
	gM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = gM
	jL = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(j))) = jL
	gN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = gN
	jM = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(r))) = jM
	goto h
cs:
	if ag != di {
		goto S
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(gG) <= uint32(br) {
		goto S
	}
	goto ct
cu:
	if dl != dm {
		goto h
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	gK = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(gJ) <= uint32(gK) {
		goto h
	}
	goto cv
cd:
	gO = *(*int32)(unsafe.Add(a, uint32(j)))
	bx = gO
	goto A
ce:
	gP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(gP) < uint32(bs) {
		bx = bt
		goto A
	}
	goto cf
cg:
	if bt != ah {
		goto c
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(gQ) <= uint32(bs) {
		goto c
	}
	goto ch
ci:
	if do != dp {
		goto c
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ac)))
	gV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(gU) <= uint32(gV) {
		goto c
	}
	goto cj
x:
	dv = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ai) <= uint32(dv) {
		goto cw
	}
cx:
	ha = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ha
	jZ = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = jZ
	hb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = hb
	j0 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e))) = j0
	hc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = hc
	j1 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = j1
	goto b
am:
	gZ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if uint32(gZ) < uint32(bv) {
		goto x
	}
	goto an
ao:
	if ai != ds {
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(g0) <= uint32(bv) {
		goto b
	}
	goto ap
aq:
	if dt != du {
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bu)))
	g5 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if uint32(g4) <= uint32(g5) {
		goto b
	}
	goto ar
T:
	hd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hd
	j2 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j2
	he = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = he
	j3 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e))) = j3
	hf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hf
	j4 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = j4
	dw = *(*int32)(unsafe.Add(a, uint32(g)))
	dx = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(dx) <= uint32(dw) {
		goto cy
	}
cz:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hi
	j5 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j5
	hj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hj
	j6 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j6
	hk = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = hk
	j7 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = j7
	goto b
cw:
	if ai != dv {
		goto T
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(g9) <= uint32(bv) {
		goto T
	}
	goto cx
cy:
	if dw != dx {
		goto b
	}
	hg = *(*int32)(unsafe.Add(a, uint32(I)))
	hh = *(*int32)(unsafe.Add(a, uint32(bu)))
	if uint32(hg) <= uint32(hh) {
		goto b
	}
	goto cz
B:
	dD = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(ak) <= uint32(dD) {
		goto cA
	}
cB:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hv
	kc = *(*int64)(unsafe.Add(a, uint32(b)))
	kd = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b))) = kd
	*(*int64)(unsafe.Add(a, uint32(o))) = kc
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = hu
	goto d
aD:
	hl = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(hl) < uint32(bw) {
		goto B
	}
	goto aE
aF:
	if ak != dA {
		goto d
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if uint32(hm) <= uint32(bw) {
		goto d
	}
	goto aG
aH:
	if dB != dC {
		goto d
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b+16)))
	hq = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(hp) <= uint32(hq) {
		goto d
	}
	goto aI
U:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hx
	ke = *(*int64)(unsafe.Add(a, uint32(b)))
	kf = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b))) = kf
	*(*int64)(unsafe.Add(a, uint32(k))) = ke
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = hw
	dE = *(*int32)(unsafe.Add(a, uint32(o)))
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(dF) <= uint32(dE) {
		goto cC
	}
cD:
	hA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = hB
	kg = *(*int64)(unsafe.Add(a, uint32(k)))
	kh = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(k))) = kh
	*(*int64)(unsafe.Add(a, uint32(o))) = kg
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = hA
	goto d
cA:
	if ak != dD {
		goto U
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if uint32(ht) <= uint32(bw) {
		goto U
	}
	goto cB
cC:
	if dE != dF {
		goto d
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b+28)))
	hz = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if uint32(hy) <= uint32(hz) {
		goto d
	}
	goto cD
aJ:
	if dG != dH {
		goto i
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	hD = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if uint32(hC) <= uint32(hD) {
		goto i
	}
	goto aK
aL:
	if dI != dJ {
		goto i
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b+28)))
	hH = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if uint32(hG) <= uint32(hH) {
		goto i
	}
	goto aM
aN:
	if dK != dL {
		goto i
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b+16)))
	hL = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(hK) <= uint32(hL) {
		goto i
	}
	goto aO
V:
	hS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hS
	kr = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ks
	hT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = hT
	kt = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = kt
	hU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = hU
	dM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(dN) <= uint32(dM) {
		goto cE
	}
cF:
	hX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hX
	ku = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e))) = kv
	hY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = hY
	kw = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = kw
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = hZ
	goto c
aB:
	if bx != ah {
		goto V
	}
	hO = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(hO) <= uint32(bs) {
		goto V
	}
	goto aC
cE:
	if dM != dN {
		goto c
	}
	hV = *(*int32)(unsafe.Add(a, uint32(af)))
	hW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(hV) <= uint32(hW) {
		goto c
	}
	goto cF
o:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aY = 0
cG:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	dZ = aY + b
	ao = dZ + 12
	d0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(n) <= uint32(d0) {
		goto cH
	}
cI:
	aY = aY + 12
	goto cG
as:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = h3
	goto o
at:
	h4 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	if uint32(x) < uint32(h4) {
		G = x
		goto o
	}
	goto au
y:
	K = b + 12
W:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(n) < uint32(dT) {
		E = K
		goto k
	}
	dU = K + 12
	if dT != n {
		K = dU
		goto W
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if uint32(x) <= uint32(h7) {
		K = dU
		goto W
	}
	E = K
	goto k
av:
	h5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(h5) < uint32(x) {
		goto y
	}
	goto aw
p:
	ia = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(E) < uint32(aW) {
		goto cJ
	}
	aN = E
cK:
	aX = aN - 12
	if aX != b {
		goto cL
	}
cM:
	*(*int32)(unsafe.Add(a, uint32(aX))) = n
	*(*int32)(unsafe.Add(a, uint32(aN-4))) = ia
	*(*int32)(unsafe.Add(a, uint32(aN-8))) = x
	b = aN
	as = aL
	at = 0
	goto n
ay:
	if n != bz {
		aW = aM
		goto p
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	if uint32(x) <= uint32(h8) {
		aW = aM
		goto p
	}
	goto az
cJ:
	al = E
	am = aW
cN:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ib = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ib
	kA = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = kA
	ic = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ic
	kB = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(al))) = kB
	id = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = id
	kC = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(am))) = kC
	F = al + 12
X:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	dW = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(dW) <= uint32(n) {
		goto cO
	}
cP:
	bA = am
Y:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	an = bA - 12
	dY = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(n) < uint32(dY) {
		bA = an
		goto Y
	}
	if dY == n {
		goto cQ
	}
cR:
	if uint32(F) < uint32(an) {
		al = F
		am = an
		goto cN
	}
	aN = F
	goto cK
cO:
	dX = F + 12
	if dW != n {
		F = dX
		goto X
	}
	ie = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if uint32(x) <= uint32(ie) {
		F = dX
		goto X
	}
	goto cP
cQ:
	ig = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if uint32(ig) < uint32(x) {
		bA = an
		goto Y
	}
	goto cR
cL:
	ih = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ih
	kD = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(b))) = kD
	goto cM
cS:
	if aY == 0 {
		goto cT
	}
	L = g
Z:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(d4) < uint32(n) {
		N = L
		goto m
	}
	d5 = L - 12
	if d4 != n {
		L = d5
		goto Z
	}
	il = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if uint32(il) <= uint32(G) {
		L = d5
		goto Z
	}
	N = L
m:
	if uint32(ao) < uint32(N) {
		goto cU
	}
	P = ao
cV:
	Q = P - 12
	if Q != b {
		goto cW
	}
cX:
	*(*int32)(unsafe.Add(a, uint32(Q))) = n
	*(*int32)(unsafe.Add(a, uint32(P-4))) = ii
	*(*int32)(unsafe.Add(a, uint32(P-8))) = G
	if uint32(N) <= uint32(ao) {
		goto cY
	}
cZ:
	m.StepsLeft = d - 1
	Fn2214(m, b, Q, aL, dP)
	a = m.M
	d = m.StepsLeft
	b = P
	as = aL
	at = 0
	goto n
aa:
	goto cS
cH:
	if d0 != n {
		goto aa
	}
	ij = *(*int32)(unsafe.Add(a, uint32(dZ+16)))
	if uint32(ij) <= uint32(G) {
		goto aa
	}
	goto cI
c0:
	N = d1
	goto m
cT:
	H = g
ab:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	d1 = H + 12
	if uint32(d1) <= uint32(ao) {
		goto c0
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(d2) < uint32(n) {
		N = H
		goto m
	}
	d3 = H - 12
	if d2 != n {
		H = d3
		goto ab
	}
	ik = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if uint32(ik) <= uint32(G) {
		H = d3
		goto ab
	}
	N = H
	goto m
cU:
	ap = ao
	aq = N
c1:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	im = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = im
	kE = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = kE
	in = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = in
	kF = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = kF
	io = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = io
	kG = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(aq))) = kG
	aZ = ap
ac:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ar = aZ + 12
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(d6) < uint32(n) {
		aZ = ar
		goto ac
	}
	if d6 == n {
		goto c2
	}
c3:
	O = aq - 12
ad:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(n) <= uint32(d7) {
		goto c4
	}
c5:
	if uint32(ar) < uint32(O) {
		ap = ar
		aq = O
		goto c1
	}
	P = ar
	goto cV
c2:
	ip = *(*int32)(unsafe.Add(a, uint32(aZ+16)))
	if uint32(G) < uint32(ip) {
		aZ = ar
		goto ac
	}
	goto c3
c4:
	d8 = O - 12
	if n != d7 {
		O = d8
		goto ad
	}
	iq = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if uint32(iq) <= uint32(G) {
		O = d8
		goto ad
	}
	goto c5
cW:
	ir = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ir
	kH = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(b))) = kH
	goto cX
cY:
	m.StepsLeft = d - 1
	d9 = Fn2217(m, b, Q)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	is = Fn2217(m, P, l)
	a = m.M
	d = m.StepsLeft
	if is != 0 {
		goto c6
	}
	if d9 != 0 {
		b = P
		as = aL
		goto n
	}
	goto cZ
c6:
	if d9 == 0 {
		bB = b
		l = Q
		bC = aL
		bD = at
		goto ae
	}
	goto a
	goto a
}
func Fn2650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cs, iT, c, am, ct, iU, iV, aT, eW, cu, iW, iX, cv, cw, eX, iY int32
	var e, eY, eZ, iZ, e0, e1, i0, i1, cx, an, i2, ao, i3, i4, cy, e2 int32
	var i5, i6, e3, i7, e4, i8, i9, e5, e6, e7, aU, aV, ja, jb, aW, cz int32
	var e8, e9, jc, jd, je, cA, jf, ap, fa, fb, jg, fc, fd, jh, fe, ff int32
	var fg, ag, cB, ji, jj, jk, z, jl, fh, jm, aX, jn, jo, aY, cC, cD int32
	var cE, jp, jq, cF, jr, js, A, jt, cG, ju, jv, jw, aZ, fi, jx, jy int32
	var jz, jA, jB, jC, jD, jE, jF, jG, jH, cH, jI, cI, jJ, cJ, jK, jL int32
	var cK, fj, jM, jN, fk, jO, fl, jP, jQ, jR, cL, jS, jT, jU, cM, jV int32
	var a0, jW, jX, a1, cN, cO, cP, jY, jZ, cQ, j0, j1, B, j2, j3, j4 int32
	var cR, fm, j5, j6, fn, j7, fo, j8, j9, ka, fp, kb, a2, kc, kd, a3 int32
	var cS, cT, cU, ke, kf, cV, kg, kh, C, ki, fq, kj, kk, kl, fr, fs int32
	var ft, km, kn, fu, fv, ko, fw, fx, aq, cW, fy, fz, kp, kq, a4, fA int32
	var cX, cY, fB, kr, ks, kt, fC, ku, kv, kw, kx, ky, O, fD, cZ, k int32
	var T, q, ar, kz, as, kA, at, kB, a5, kC, a6, fE, a7, c0, fF, fG int32
	var a8, c1, kD, c2, a9, c3, c4, fH, fI, U, V, r, au, kE, av, kF int32
	var aw, kG, ba, kH, bb, fJ, bc, c5, fK, fL, bd, c6, kI, c7, be, c8 int32
	var c9, fM, kJ, fN, da, bf, db, fO, fP, kK, kL, bg, fQ, dc, dd, fR int32
	var kM, kN, kO, fS, kP, de, kQ, kR, kS, kT, fT, df, P, l, W, s int32
	var ax, kU, ay, kV, az, kW, bh, kX, bi, fU, bj, dg, fV, fW, bk, dh int32
	var kY, di, bl, dj, dk, fX, fY, X, Y, t, aA, kZ, aB, k0, aC, k1 int32
	var bm, k2, bn, fZ, bo, dl, f0, f1, bp, dm, k3, dn, bq, do, dp, f2 int32
	var k4, f3, br, f4, aD, dq, k5, f5, dr, k6, k7, k8, k9, ah, j, bs int32
	var bt, f6, Z, ds, bu, f7, f8, f9, bv, ga, bw, dt, du, gb, bx, by int32
	var la, gc, dv, gd, ge, gf, gg, lb, dw, dx, dy, gh, lc, gi, dz, gj int32
	var dA, dB, ld, gk, gl, le, bz, dC, dD, gm, lf, gn, lg, gp, lh, li int32
	var ai, gq, gr, gs, bA, bB, lj, lk, bC, dE, gt, gu, ll, lm, ln, dF int32
	var lo, aE, gv, gw, lp, lq, gx, gy, aF, dG, lr, gz, ls, lt, lu, lv int32
	var lw, bD, lx, ly, gA, lz, lA, gB, lB, lC, gC, lD, dH, lE, gD, gE int32
	var gF, bE, bF, lF, lG, bG, dI, gG, gH, lH, lI, lJ, dJ, lK, aG, gI int32
	var gJ, lL, lM, gK, gL, dK, lN, lO, aH, lP, D, lQ, gM, lR, bH, lS int32
	var lT, bI, dL, dM, dN, lU, lV, dO, lW, lX, E, lY, dP, lZ, l6, l7 int32
	var bJ, gN, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, dQ, mj, bK int32
	var gO, gP, gQ, gR, aj, aa, F, ab, G, gS, gT, mk, gU, gV, gW, ml int32
	var mm, aI, mn, dR, mo, mp, mq, mr, gX, gY, ms, mt, mu, gZ, g0, mv int32
	var g1, dS, g2, dT, u, g3, h, bL, mw, mx, my, mz, mA, mB, bM, mC int32
	var mD, bN, dU, dV, dW, mE, mF, dX, f, mG, mH, g4, mI, mJ, mK, mL int32
	var mM, bO, dY, mN, g5, mO, g6, g7, mP, g8, g9, mQ, ha, mR, mS, hb int32
	var hc, mT, H, hd, he, hf, mU, hg, hh, mV, mW, hi, dZ, d0, bP, bQ int32
	var mX, mY, bR, d1, d2, d3, mZ, m0, d4, m1, m2, n, m3, m4, m5, m6 int32
	var hj, hk, m7, hl, m8, m9, hm, na, nb, hn, ak, bS, d5, ho, hp, bT int32
	var d6, bU, I, hq, al, nc, hr, nd, i, ne, nf, ng, nh, ni, nj, bV int32
	var nk, nl, bW, d7, d8, d9, nm, nn, ea, g, no, np, hs, nq, nr, ns int32
	var nt, nu, bX, ht, hu, hv, nv, bY, nw, hw, nx, bZ, ny, nz, b0, nA int32
	var J, hx, aJ, hy, hz, nB, hA, nC, nD, hB, nE, hC, nF, nG, nH, nI int32
	var nJ, nK, nL, nM, nN, hD, nO, eb, o, ec, b1, ed, b2, nP, hE, ee int32
	var nQ, nR, nS, nT, hF, hG, hH, nU, nV, Q, nW, nX, hI, ef, nY, R int32
	var nZ, n0, n1, hJ, n2, hK, n3, n4, eg, n5, n6, n7, n8, hL, eh, S int32
	var hM, hN, n9, oa, hO, hP, ob, oc, od, oe, of, b3, og, oh, b4, ei int32
	var ej, ek, oi, oj, el, ok, ol, K, om, on, hQ, b5, hR, em, oo, en int32
	var hS, op, hT, oq, or, hU, os, eo, hV, aK, hW, ep, ot, hX, ou, ov int32
	var hY, hZ, h0, ow, ox, oy, eq, L, h1, h2, oz, h3, h4, oA, h5, oB int32
	var oC, h6, oD, oE, h7, oF, h8, er, h9, oG, ia, oH, b6, ib, es, ic int32
	var oI, oJ, id, ie, ig, oK, oL, oM, oN, ih, aL, ii, et, oO, ij, oP int32
	var oQ, ik, oR, il, im, p, ac, ad, v, aM, oS, aN, oT, aO, oU, b7 int32
	var oV, b8, in, b9, eu, io, ip, ca, ev, oW, ew, cb, ex, ey, iq, ir int32
	var ae, af, w, aP, oX, aQ, oY, aR, oZ, cc, o0, cd, is, ce, ez, it int32
	var iu, cf, eA, o1, eB, cg, eC, eD, iv, o2, iw, ch, ix, iy, iz, o3 int32
	var iA, o4, ci, iB, cj, o5, o6, ck, eE, eF, eG, o7, o8, eH, o9, pa int32
	var N, pb, pc, pd, pe, eI, eJ, pf, iC, iD, pg, iE, iF, ph, iG, pi int32
	var pj, iH, pk, aS, iI, eK, iJ, cl, cm, pl, pm, cn, eL, eM, eN, pn int32
	var po, eO, pp, pq, x, pr, ps, pt, co, iK, eP, pu, iL, iM, iN, cp int32
	var cq, pv, pw, cr, eQ, eR, eS, px, py, eT, pz, pA, y, pB, pC, pD int32
	var d, eU, pE int32
	var pF, pG, pH, pI, iO, iP, eV, pJ, pK, pL, pM, pN, pO, pP, pQ, pR int64
	var pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, iQ, p2, p3, iR, p4, p5 int64
	var p6, p7, iS, p8, p9 int64
	var qa float64
	_, _, _, _, _, _, _ = kD, kI, kY, k3, nD, oW, o1
	cs = 0
	iT = m.G0
	c = iT - 288
	m.G0 = c
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(am)+100))
	if ct == cs {
		goto aF
	}
	iV = *(*int32)(unsafe.Add(a, uint32(ct)+104))
	*(*int32)(unsafe.Add(a, uint32(ct)+104)) = iV + 1
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	cu = *(*int32)(unsafe.Add(a, uint32(am)+100))
	if cu == 0 {
		cv = eW
		cw = aT
		goto v
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cu)+104))
	iX = *(*int32)(unsafe.Add(a, uint32(cu)+108))
	if uint32(iX) <= uint32(iW) {
		eX = aT
		goto aG
	}
	cv = eW
	cw = aT
v:
	if uint32(cv) < uint32(c) {
		goto aH
	}
	eX = cw
aG:
	iY = 1
	*(*uint8)(unsafe.Add(a, uint32(eX)+72)) = uint8(iY)
	d = 0
a:
	eU = *(*int32)(unsafe.Add(a, uint32(am)+100))
	if eU != 0 {
		goto aI
	}
aJ:
	m.G0 = c + 288
	m.StepsLeft = b
	return d
aH:
	e = l0 + 948
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if eY != 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	i0 = Fn3324(m, e, c+206, 1)
	a = m.M
	b = m.StepsLeft
	if i0 == 0 {
		goto aL
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+206)))
	cx = i1
aM:
	an = l0 + 628
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ao = *(*int32)(unsafe.Add(a, uint32(an+i2<<5)))
	if cx&255 == 17 {
		goto aN
	}
	cJ = cx
aO:
	if cJ&255 == 19 {
		goto aP
	}
	cL = cJ
aQ:
	if cL&255 != 20 {
		fr = cL
		goto aR
	}
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if jS == 0 {
		goto aS
	}
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fo = l0 + (jT+1)&3<<5 + 624
aT:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+j8)+785)))
	if j9 == 1 {
		goto aU
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+206)))
	fr = kl
aR:
	fs = fr&255 - 57
	if fs != 0 {
		goto aV
	}
	bf = l0 + 624
	db = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fO = bf + db<<5
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fP != 0 {
		goto aW
	}
	de = 0
	m.StepsLeft = b - 1
	kQ = Fn3324(m, e, c+40, de)
	a = m.M
	b = m.StepsLeft
	if kQ == de {
		d = de
		goto a
	}
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	kS = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	kT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fT = kR + 1
	df = kT
	P = kS
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fT
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (df - 1) & 3
	l = l0 + 88
	W = *(*int32)(unsafe.Add(a, uint32(l)+532))
	s = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(W) < uint32(s) {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn10874(m, W, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	iU = *(*int32)(unsafe.Add(a, uint32(am)+92))
	cv = iU
	cw = am
	goto v
aK:
	eZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eY - eZ
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	e0 = (iZ + eZ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = e0
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e0<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+206)) = uint8(e1)
	cx = e1
	goto aM
aL:
	d = 0
	goto a
w:
	iN = l0 + 920
	cp = 20
	cq = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	pv = *(*int32)(unsafe.Add(a, uint32(cq)+32))
	if uint32(pv) < uint32(cp) {
		goto aZ
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if cr == 0 {
		goto x
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	eR = (0-eQ)&7 + eQ
	eS = eR + cp
	px = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if base.B2i32(uint32(px) < uint32(eS))|base.B2i32(uint32(eS) < uint32(eQ)) != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = eS
	if eR != 0 {
		y = eR
		goto y
	}
x:
	m.StepsLeft = b - 1
	py = Fn2611(m, cq, cp)
	a = m.M
	b = m.StepsLeft
	eT = py
a0:
	if eT != 0 {
		y = eT
		goto y
	}
	pz = *(*int32)(unsafe.Add(a, uint32(iN)))
	pA = 1
	*(*uint8)(unsafe.Add(a, uint32(pz)+73)) = uint8(pA)
	y = 0
y:
	if y == 0 {
		goto a1
	}
	pB = 1075
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(pB)
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = iL
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	pD = pC & 248
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(pD)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = base.I64_extend_i32_u(iM)<<32 | iP
	d = y
	goto a
m:
	iL = 0
	iM = fx + 1
	goto w
a2:
	switch da - 94 {
	case 0:
		goto m
	default:
	case 7:
		goto a3
	}
	co = 0
	iK = 1
	m.StepsLeft = b - 1
	eP = Fn2650(m, l0, l1, iK, iK, co, co)
	a = m.M
	b = m.StepsLeft
	if eP == co {
		d = co
		goto a
	}
	pu = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	iL = eP
	iM = pu
	goto w
g:
	iB = l0 + 920
	cj = *(*int32)(unsafe.Add(a, uint32(iB)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(cj)+32))
	if uint32(o5) <= 27 {
		goto a4
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if ck == 0 {
		goto z
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	eF = (0-eE)&7 + eE
	eG = eF + 28
	o7 = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if base.B2i32(uint32(o7) < uint32(eG))|base.B2i32(uint32(eG) < uint32(eE)) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = eG
	if eF != 0 {
		N = eF
		goto A
	}
z:
	m.StepsLeft = b - 1
	o8 = Fn2611(m, cj, 28)
	a = m.M
	b = m.StepsLeft
	eH = o8
a5:
	if eH != 0 {
		N = eH
		goto A
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(iB)))
	pa = 1
	*(*uint8)(unsafe.Add(a, uint32(o9)+73)) = uint8(pa)
	eI = 0
a6:
	if eI == 0 {
		d = eo
		goto a
	}
	eJ = 0
	m.StepsLeft = b - 1
	pf = Fn2683(m, l0, eI, base.I32_wrap_i64(iS), l1, l2, eJ, 2, eJ, ci, eJ)
	a = m.M
	b = m.StepsLeft
	d = pf
	goto a
a7:
	o3 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	iA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = o3 + iA
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (o4 - iA) & 3
	ci = 0
	goto g
B:
	d = 0
	goto a
C:
	m.StepsLeft = b - 1
	Fn11139(m, e, c+40, 324, 948)
	a = m.M
	b = m.StepsLeft
	em = *(*int32)(unsafe.Add(a, uint32(hR)))
	oo = *(*int32)(unsafe.Add(a, uint32(em)+68))
	if uint32(b5) < uint32(oo) {
		goto a8
	}
a9:
	eo = 0
	hV = c + 207
	aK = e - 948
	hW = *(*int32)(unsafe.Add(a, uint32(aK)+756))
	if hW != 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	ov = Fn3324(m, e, hV, 1)
	a = m.M
	b = m.StepsLeft
	hY = ov
bb:
	if hY == 0 {
		d = eo
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	h0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (hZ - h0) & 3
	iS = *(*int64)(unsafe.Add(a, uint32(an+hZ<<5)))
	ow = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ow + h0
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = iS
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(c)+207)))
	if ox != 57 {
		ci = 0
		goto g
	}
	oy = m.G0
	eq = oy - 16
	m.G0 = eq
	L = e - 948
	h1 = *(*int32)(unsafe.Add(a, uint32(L)+756))
	if h1 != 0 {
		goto bc
	}
	h4 = eq + 15
	m.StepsLeft = b - 1
	oA = Fn3324(m, e, h4, 1)
	a = m.M
	b = m.StepsLeft
	if oA == 0 {
		goto D
	}
	h5 = h4
bd:
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	if oB == 57 {
		goto D
	}
	oC = *(*int32)(unsafe.Add(a, uint32(L)+756))
	h6 = 1
	*(*int32)(unsafe.Add(a, uint32(L)+756)) = oC + h6
	oD = *(*int32)(unsafe.Add(a, uint32(L)+752))
	*(*int32)(unsafe.Add(a, uint32(L)+752)) = (oD - h6) & 3
D:
	m.G0 = eq + 16
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	h7 = j + oE<<5
	oF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if oF == 0 {
		goto E
	}
	h8 = c + 208
	er = l0 + 88
	h9 = *(*int32)(unsafe.Add(a, uint32(h7)+8))
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	ia = 0
	oH = *(*int32)(unsafe.Add(a, uint32(er)+528))
	b6 = oG - oH
	ib = b6 + 1
	es = *(*int32)(unsafe.Add(a, uint32(er)+8))
	if uint32(ib) < uint32(es) {
		goto be
	}
	ie = ia
	ig = ia
bf:
	*(*uint8)(unsafe.Add(a, uint32(h8)+1)) = uint8(ig)
	*(*uint8)(unsafe.Add(a, uint32(h8))) = uint8(ie)
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+209)))
	if oK == 0 {
		goto bg
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	if oL == 0 {
		goto E
	}
	oM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(j+(oM+1)&3<<5))))
	ch = oN
bh:
	ix = 1
	iy = 255
	if base.B2i32(ch&iy == 17)|base.B2i32(uint32((ch-56)&iy) < 16) != 0 {
		ci = ix
		goto g
	}
	iz = ch - 15
	if base.B2i32(64 <= uint32(iz&255))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(-288230376151711743))>>(uint(base.I64_extend_i32_u(iz))%64)))&1 == 0) != 0 {
		goto a7
	}
	ci = ix
	goto g
F:
	hx = c + 11
	aJ = e - 948
	hy = *(*int32)(unsafe.Add(a, uint32(aJ)+756))
	if hy != 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	nD = Fn3324(m, e, hx, 1)
	a = m.M
	b = m.StepsLeft
bj:
	hB = 0
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	switch nE - 110 {
	case 0:
		ec = hB
		b1 = 1148
		ed = 1
		goto n
	case 1:
		goto bk
	case 2:
		goto bl
	case 3:
		goto bm
	case 4:
		goto bn
	case 5:
		goto bo
	case 6:
		goto bp
	case 7:
		goto bq
	case 8:
		goto br
	case 9:
		goto bs
	case 10:
		goto bt
	case 11:
		goto bu
	case 12:
		goto bv
	case 13:
		goto bw
	case 14:
		goto bx
	case 15:
		goto by
	default:
	}
	if l4 == 0 {
		goto bz
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if nJ != 1 {
		goto G
	}
	nK = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if nK == 1 {
		goto G
	}
	p4 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l4)+20)) = p4
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = 1
G:
	nL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if nL != 1 {
		goto o
	}
	nM = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if nM == 1 {
		goto o
	}
	p5 = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = p5
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 1
o:
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = nN + hD
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (nO - hD) & 3
	d = J
	goto a
bA:
	nz = m.G0
	b0 = nz - 16
	m.G0 = b0
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = e9
	*(*int32)(unsafe.Add(a, uint32(b0))) = cz
	m.StepsLeft = b - 1
	nA = Fn10873(m, 8584077, b0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = nA
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if i3 != 0 {
		goto bB
	}
	cy = 0
	e2 = c + 40
	m.StepsLeft = b - 1
	i5 = Fn3324(m, e, e2, cy)
	a = m.M
	b = m.StepsLeft
	if i5 == cy {
		d = cy
		goto a
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	e3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = i6 + e3
	i7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (i7 - e3) & 3
	e4 = e2
bC:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+i8)+785)))
	if i9 == 1 {
		goto bD
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+206)))
	cJ = jJ
	goto aO
bB:
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	e4 = l0 + (i4+1)&3<<5 + 624
	goto bC
bD:
	e5 = l0 + 624
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	e7 = e6 << 5
	aU = e5 + e7
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if uint32((aV-17)&255) <= 1 {
		goto bE
	}
	fc = 255
	fd = (aV&fc - 25) & fc
	if uint32(fd) <= 81 {
		goto bF
	}
	fe = 0
bG:
	ff = e7
	fg = aV
	ag = fe
bH:
	cB = 0
	ji = *(*int32)(unsafe.Add(a, uint32(ff+an)))
	m.StepsLeft = b - 1
	jj = Fn2679(m, l0, ag, ji, l2, fg&255)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(jj == cB)|base.B2i32(ag == cB) != 0 {
		d = cB
		goto a
	}
	jk = m.G0
	z = jk - 32
	m.G0 = z
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	pF = *(*int64)(unsafe.Add(a, uint32(l0+jl<<5+628)))
	if ag == 536870925 {
		goto bI
	}
bJ:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	jn = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	if uint32(jn) <= 23 {
		goto bK
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if aY == 0 {
		goto H
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	cD = (0-cC)&7 + cC
	cE = cD + 24
	jp = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if base.B2i32(uint32(jp) < uint32(cE))|base.B2i32(uint32(cE) < uint32(cC)) != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = cE
	if cD != 0 {
		A = cD
		goto I
	}
H:
	m.StepsLeft = b - 1
	jq = Fn2611(m, aX, 24)
	a = m.M
	b = m.StepsLeft
	cF = jq
bL:
	if cF != 0 {
		A = cF
		goto I
	}
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	js = 1
	*(*uint8)(unsafe.Add(a, uint32(jr)+73)) = uint8(js)
	cI = 0
J:
	m.G0 = z + 32
	d = cI
	goto a
bE:
	ja = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if aW&-268435456 == 268435456 {
		goto bM
	}
	cA = aW & -268238848
	if cA != 537001984 {
		goto bN
	}
	ap = 2
h:
	if ap != jb-ja {
		goto bO
	}
	fa = aV
bP:
	fb = e6 << 5
	jg = *(*int32)(unsafe.Add(a, uint32(e5+fb)+16))
	ff = fb
	fg = fa
	ag = jg
	goto bH
bM:
	cz = aW & 268435455
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+276))
	if uint32(e9) <= uint32(cz) {
		goto bA
	}
	jc = *(*int32)(unsafe.Add(a, uint32(e8)+272))
	jd = *(*int32)(unsafe.Add(a, uint32(jc+cz<<2)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	ap = je
	goto h
bQ:
	ap = 3
	goto h
bN:
	if cA == 536936448 {
		ap = 1
		goto h
	}
	if cA != 536870912 {
		goto bQ
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aW&65535*12)+uint32(_consts[5])))
	ap = jf
	goto h
bO:
	fa = 126
	goto bP
bF:
	jh = *(*int32)(unsafe.Add(a, uint32(fd<<2)+uint32(_consts[6])))
	fe = jh
	goto bG
bI:
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jm = *(*int32)(unsafe.Add(a, uint32(fh)+168))
	*(*int32)(unsafe.Add(a, uint32(fh)+168)) = jm + 1
	goto bJ
I:
	jt = 1030
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(jt)
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+20)) = uint8(cG)
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cG
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = pF
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	jv = ju & 248
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(jv)
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = cG
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = 0
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if jw != 0 {
		goto K
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	jx = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(jx)+4)))
	if jy&7 != 0 {
		goto L
	}
	jz = *(*int32)(unsafe.Add(a, uint32(aZ)+96))
	if fi != jz {
		goto L
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+460))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+32))
	if jC == 0 {
		goto K
	}
L:
	jD = *(*int32)(unsafe.Add(a, uint32(fi)+24))
	jE = *(*int32)(unsafe.Add(a, uint32(aZ)+160))
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jH = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = jH
	pG = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z))) = pG
	cH = 0
	m.StepsLeft = b - 1
	jI = Fn3150(m, jG, jF, ag, cH, jE, jD, z)
	a = m.M
	b = m.StepsLeft
	if jI == cH {
		cI = cH
		goto J
	}
K:
	cI = A
	goto J
bK:
	m.StepsLeft = b - 1
	jo = Fn2612(m, aX, 24)
	a = m.M
	b = m.StepsLeft
	cF = jo
	goto bL
aS:
	cR = 0
	fm = c + 40
	m.StepsLeft = b - 1
	j5 = Fn3324(m, e, fm, cR)
	a = m.M
	b = m.StepsLeft
	if j5 == cR {
		d = cR
		goto a
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fn = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = j6 + fn
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (j7 - fn) & 3
	fo = fm
	goto aT
bR:
	jU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cM = l0 + jU<<5
	jV = *(*int32)(unsafe.Add(a, uint32(cM)+648))
	qa = *(*float64)(unsafe.Add(a, uint32(cM)+640))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	jW = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	if uint32(jW) <= 31 {
		goto bS
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if a1 == 0 {
		goto M
	}
	cN = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	cO = (0-cN)&7 + cN
	cP = cO + 32
	jY = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if base.B2i32(uint32(jY) < uint32(cP))|base.B2i32(uint32(cP) < uint32(cN)) != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = cP
	if cO != 0 {
		B = cO
		goto N
	}
M:
	m.StepsLeft = b - 1
	jZ = Fn2611(m, a0, 32)
	a = m.M
	b = m.StepsLeft
	cQ = jZ
bT:
	if cQ != 0 {
		B = cQ
		goto N
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	j1 = 1
	*(*uint8)(unsafe.Add(a, uint32(j0)+73)) = uint8(j1)
	d = 0
	goto a
aP:
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if jK != 0 {
		goto bU
	}
	cK = 0
	fj = c + 40
	m.StepsLeft = b - 1
	jM = Fn3324(m, e, fj, cK)
	a = m.M
	b = m.StepsLeft
	if jM == cK {
		d = cK
		goto a
	}
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jN + fk
	jO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jO - fk) & 3
	fl = fj
bV:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+jP)+785)))
	if jQ != 0 {
		goto bR
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+206)))
	cL = jR
	goto aQ
bU:
	jL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fl = l0 + (jL+1)&3<<5 + 624
	goto bV
N:
	j2 = 1034
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(j2)
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	j4 = j3 & 248
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(j4)
	pH = *(*int64)(unsafe.Add(a, uint32(cM+624)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = jV
	*(*float64)(unsafe.Add(a, uint32(B)+16)) = qa
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = pH
	d = B
	goto a
bS:
	m.StepsLeft = b - 1
	jX = Fn2612(m, a0, 32)
	a = m.M
	b = m.StepsLeft
	cQ = jX
	goto bT
aU:
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fp = ka << 5
	pI = *(*int64)(unsafe.Add(a, uint32(an+fp)))
	kb = *(*int32)(unsafe.Add(a, uint32(l0+fp+640)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	kc = *(*int32)(unsafe.Add(a, uint32(a2)+32))
	if uint32(kc) <= 23 {
		goto bW
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if a3 == 0 {
		goto O
	}
	cS = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	cT = (0-cS)&7 + cS
	cU = cT + 24
	ke = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if base.B2i32(uint32(ke) < uint32(cU))|base.B2i32(uint32(cU) < uint32(cS)) != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = cU
	if cT != 0 {
		C = cT
		goto P
	}
O:
	m.StepsLeft = b - 1
	kf = Fn2611(m, a2, 24)
	a = m.M
	b = m.StepsLeft
	cV = kf
bX:
	if cV != 0 {
		C = cV
		goto P
	}
	kg = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	kh = 1
	*(*uint8)(unsafe.Add(a, uint32(kg)+73)) = uint8(kh)
	d = 0
	goto a
P:
	ki = 1036
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(ki)
	fq = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+20)) = uint8(fq)
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = kb
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = fq
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = pI
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	kk = kj & 248
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(kk)
	d = C
	goto a
bW:
	m.StepsLeft = b - 1
	kd = Fn2612(m, a2, 24)
	a = m.M
	b = m.StepsLeft
	cV = kd
	goto bX
bY:
	nx = m.G0
	bZ = nx - 16
	m.G0 = bZ
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(bZ))) = a4
	m.StepsLeft = b - 1
	ny = Fn10873(m, 8584077, bZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = ny
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	hw = 0
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, hw, 1)
	a = m.M
	b = m.StepsLeft
	d = hw
	goto a
b0:
	d = 0
	goto a
b1:
	nv = m.G0
	bY = nv - 16
	m.G0 = bY
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(bY))) = bg
	m.StepsLeft = b - 1
	nw = Fn10873(m, 8584077, bY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = nw
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	hv = 0
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, hv, 1)
	a = m.M
	b = m.StepsLeft
	d = hv
	goto a
i:
	dq = l0 + 756
	k5 = *(*int32)(unsafe.Add(a, uint32(dq)))
	f5 = 1
	*(*int32)(unsafe.Add(a, uint32(dq))) = k5 + f5
	dr = l0 + 752
	k6 = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = (k6 - f5) & 3
	eV = 0
	*(*int64)(unsafe.Add(a, uint32(c)+172)) = eV
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = eV
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = eV
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k7
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+764))))
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(k8)
	k9 = *(*int32)(unsafe.Add(a, uint32(l0+760)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k9
	pJ = *(*int64)(unsafe.Add(a, uint32(l0+768)))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = pJ
	ah = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ah
	j = l0 + 624
	bs = *(*int32)(unsafe.Add(a, uint32(dr)))
	bt = j + bs<<5
	pK = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(bt)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(bt)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = pN
	if ah != 0 {
		goto b3
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(lb)+68))
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dx
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dx
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	dy = l0 + 12
	if aD == dx {
		gO = dw
		gP = dy
		goto Q
	}
	gh = c + 240
	m.StepsLeft = b - 1
	lc = Fn3324(m, e, gh, 1)
	a = m.M
	b = m.StepsLeft
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if lc == 0 {
		bz = gi
		dC = dw
		dD = dy
		goto R
	}
	dz = gi
	gj = gh
	dA = dw
	dB = dy
b4:
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	if ld == 57 {
		bz = dz
		dC = dA
		dD = dB
		goto R
	}
	gk = 1
	gl = dz + gk
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gl
	le = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (le - gk) & 3
	bz = gl
	dC = dA
	dD = dB
R:
	if bz != 0 {
		goto b5
	}
	gp = 0
	m.StepsLeft = b - 1
	lh = Fn3324(m, e, c+240, gp)
	a = m.M
	b = m.StepsLeft
	if lh == gp {
		goto j
	}
b6:
	li = m.G0
	ai = li - 32
	m.G0 = ai
	gq = l0 + 624
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gs = gr << 5
	bA = gq + gs
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if uint32((bB-17)&255) <= 1 {
		goto b7
	}
	m.StepsLeft = b - 1
	lq = Fn3364(m, bB&255)
	a = m.M
	b = m.StepsLeft
	gx = bB
	gy = gs
	aF = lq
b8:
	dG = *(*int32)(unsafe.Add(a, uint32(l0+gy+628)))
	lr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gz = *(*int32)(unsafe.Add(a, uint32(lr)+8))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+5)))
	if ls&1 == 0 {
		goto b9
	}
ca:
	if aF == 536871040 {
		goto cb
	}
	if aF != 536870925 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 8432773
	m.StepsLeft = b - 1
	lu = Fn2688(m, l0, dG, 171, ai)
	a = m.M
	b = m.StepsLeft
	if lu == 0 {
		goto p
	}
	bD = 536870925
q:
	m.G0 = ai + 32
	if bD == 0 {
		goto j
	}
	lx = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if lx != 0 {
		goto cc
	}
	m.StepsLeft = b - 1
	lz = Fn3324(m, e, c+11, 1)
	a = m.M
	b = m.StepsLeft
	if lz == 0 {
		goto j
	}
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	gB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lA + gB
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (lB - gB) & 3
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	gC = lC
cd:
	if gC&255 == 109 {
		b5 = dC
		hR = dD
		goto C
	}
	lD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lD + dH
	lE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (lE - dH) & 3
	gD = l0 + 624
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gF = gE << 5
	bE = gD + gF
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if uint32((bF-17)&255) <= uint32(dH) {
		goto ce
	}
	m.StepsLeft = b - 1
	lM = Fn3364(m, bF&255)
	a = m.M
	b = m.StepsLeft
	gK = bF
	gL = gF
	dK = lM
cf:
	lN = *(*int32)(unsafe.Add(a, uint32(l0+gL+628)))
	m.StepsLeft = b - 1
	lO = Fn2679(m, l0, dK, lN, l2, gK&255)
	a = m.M
	b = m.StepsLeft
	if lO != 0 {
		goto cg
	}
	aH = 0
ch:
	if aH == 0 {
		goto j
	}
	lP = m.G0
	D = lP - 32
	m.G0 = D
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	p0 = *(*int64)(unsafe.Add(a, uint32(l0+lQ<<5+628)))
	if aH == 536870925 {
		goto ci
	}
cj:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	lS = *(*int32)(unsafe.Add(a, uint32(bH)+32))
	if uint32(lS) <= 23 {
		goto ck
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if bI == 0 {
		goto T
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	dM = (0-dL)&7 + dL
	dN = dM + 24
	lU = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if base.B2i32(uint32(lU) < uint32(dN))|base.B2i32(uint32(dN) < uint32(dL)) != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = dN
	if dM != 0 {
		E = dM
		goto U
	}
T:
	m.StepsLeft = b - 1
	lV = Fn2611(m, bH, 24)
	a = m.M
	b = m.StepsLeft
	dO = lV
cl:
	if dO != 0 {
		E = dO
		goto U
	}
	lW = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	lX = 1
	*(*uint8)(unsafe.Add(a, uint32(lW)+73)) = uint8(lX)
	bK = 0
V:
	m.G0 = D + 32
	if bK != 0 {
		J = bK
		goto F
	}
j:
	d = 0
	goto a
aV:
	if fs != 14 {
		aD = cs
		goto i
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	km = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	kn = *(*int32)(unsafe.Add(a, uint32(km)+4))
	fu = 32772
	if kn&fu != fu {
		aD = cs
		goto i
	}
	fv = l0 + 752
	ko = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = 5
	iO = *(*int64)(unsafe.Add(a, uint32(an+ko<<(uint(fw)%32))))
	fx = base.I32_wrap_i64(iO)
	*(*int32)(unsafe.Add(a, uint32(ft)+152)) = fx
	aq = l0 + 624
	cW = *(*int32)(unsafe.Add(a, uint32(fv)))
	fy = aq + cW<<(uint(fw)%32)
	iP = iO & 4294967295
	fz = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if fz != 0 {
		goto cm
	}
	m.StepsLeft = b - 1
	kv = Fn3324(m, e, c+40, 1)
	a = m.M
	b = m.StepsLeft
	if kv == 0 {
		goto b0
	}
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	kx = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	ky = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	O = kx
	fD = kw + 1
	cZ = ky
cn:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fD
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (cZ - 1) & 3
	k = l0 + 88
	T = *(*int32)(unsafe.Add(a, uint32(k)+532))
	q = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(T) < uint32(q) {
		goto co
	}
	m.StepsLeft = b - 1
	Fn10874(m, T, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	da = fN & 255
	if base.B2i32(16 < uint32(da))|base.B2i32(int32(1)<<(uint(da)%32)&86063 == 0) != 0 {
		goto a2
	}
	goto m
cm:
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	a4 = kp - kq
	fA = a4 + 1
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(cX) <= uint32(fA) {
		goto bZ
	}
	if uint32(cX) <= uint32(a4) {
		goto bY
	}
	cY = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	kr = *(*int32)(unsafe.Add(a, uint32(fB+a4<<2)))
	if uint32(cY) < uint32(kr) {
		goto cp
	}
	ks = *(*int32)(unsafe.Add(a, uint32(fB+fA<<2)))
	if !(uint32(ks) <= uint32(cY)) {
		kt = int32(*(*uint8)(unsafe.Add(a, uint32(aq+(cW+1)&3<<5))))
		fN = kt
		goto W
	}
cp:
	fC = (cW + 1) & 3
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(aq+fC<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(ku)
	O = cY
	fD = fz
	cZ = fC
	goto cn
X:
	fI = aq + cZ<<5
	U = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	V = *(*int32)(unsafe.Add(a, uint32(k)+532))
	r = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(V) < uint32(r) {
		goto cq
	}
	m.StepsLeft = b - 1
	Fn10874(m, V, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	m.StepsLeft = b - 1
	Fn10874(m, a8, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	m.StepsLeft = b - 1
	Fn10874(m, a5, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	m.StepsLeft = b - 1
	Fn10874(m, at, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	m.StepsLeft = b - 1
	Fn10874(m, as, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
co:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(ar+T<<2)))
	if uint32(kz) <= uint32(O) {
		goto cv
	}
	a6 = 0
cw:
	fE = q - 2
	if uint32(fE) <= uint32(a6) {
		goto cx
	}
	a7 = a6
	c0 = fE
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = 1
	fG = int32(uint32(c0-a7)>>(uint(fF)%32)) + a7
	a8 = fG + fF
	if uint32(q) <= uint32(a8) {
		goto cr
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ar+a8<<2)))
	kD = base.B2i32(uint32(O) < uint32(c1))
	if uint32(O) < uint32(c1) {
		goto cz
	}
	c2 = c0
cA:
	if uint32(O) < uint32(c1) {
		goto cB
	}
	a9 = a8
cC:
	if uint32(a9) < uint32(c2) {
		a7 = a9
		c0 = c2
		goto cy
	}
	c3 = a9
cD:
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = c3
	c4 = c3
Y:
	fH = c4
	goto X
cv:
	as = T + 1
	if uint32(q) <= uint32(as) {
		goto cu
	}
	kA = *(*int32)(unsafe.Add(a, uint32(ar+as<<2)))
	if uint32(O) < uint32(kA) {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = as
	at = T + 2
	if uint32(q) <= uint32(at) {
		goto ct
	}
	kB = *(*int32)(unsafe.Add(a, uint32(ar+at<<2)))
	if uint32(O) < uint32(kB) {
		c4 = as
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = at
	a5 = T + 3
	if uint32(q) <= uint32(a5) {
		goto cs
	}
	kC = *(*int32)(unsafe.Add(a, uint32(ar+a5<<2)))
	if uint32(O) < uint32(kC) {
		c4 = at
		goto Y
	}
	a6 = a5
	goto cw
cE:
	fH = T
	goto X
cx:
	c3 = a6
	goto cD
cz:
	c2 = fG
	goto cA
cB:
	a9 = a7
	goto cC
Z:
	if fH != fM {
		goto m
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	fN = kJ
	goto W
cF:
	m.StepsLeft = b - 1
	Fn10874(m, bd, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	m.StepsLeft = b - 1
	Fn10874(m, ba, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	m.StepsLeft = b - 1
	Fn10874(m, aw, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	m.StepsLeft = b - 1
	Fn10874(m, av, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(au+V<<2)))
	if uint32(kE) <= uint32(U) {
		goto cJ
	}
	bb = 0
cK:
	fJ = r - 2
	if uint32(fJ) <= uint32(bb) {
		goto cL
	}
	bc = bb
	c5 = fJ
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = 1
	fL = int32(uint32(c5-bc)>>(uint(fK)%32)) + bc
	bd = fL + fK
	if uint32(r) <= uint32(bd) {
		goto cF
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(au+bd<<2)))
	kI = base.B2i32(uint32(U) < uint32(c6))
	if uint32(U) < uint32(c6) {
		goto cN
	}
	c7 = c5
cO:
	if uint32(U) < uint32(c6) {
		goto cP
	}
	be = bd
cQ:
	if uint32(be) < uint32(c7) {
		bc = be
		c5 = c7
		goto cM
	}
	c8 = be
cR:
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = c8
	c9 = c8
aa:
	fM = c9
	goto Z
cJ:
	av = V + 1
	if uint32(r) <= uint32(av) {
		goto cI
	}
	kF = *(*int32)(unsafe.Add(a, uint32(au+av<<2)))
	if uint32(U) < uint32(kF) {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = av
	aw = V + 2
	if uint32(r) <= uint32(aw) {
		goto cH
	}
	kG = *(*int32)(unsafe.Add(a, uint32(au+aw<<2)))
	if uint32(U) < uint32(kG) {
		c9 = av
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = aw
	ba = V + 3
	if uint32(r) <= uint32(ba) {
		goto cG
	}
	kH = *(*int32)(unsafe.Add(a, uint32(au+ba<<2)))
	if uint32(U) < uint32(kH) {
		c9 = aw
		goto aa
	}
	bb = ba
	goto cK
cS:
	fM = V
	goto Z
cL:
	c8 = bb
	goto cR
cN:
	c7 = fL
	goto cO
cP:
	be = bc
	goto cQ
ab:
	f4 = 255
	if base.B2i32(br&f4 == 17)|base.B2i32(uint32((br-56)&f4) < 16) != 0 {
		aD = 1
		goto i
	}
	aD = base.B2i32(uint32((br-73)&255) < 6)
	goto i
aW:
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	bg = kK - kL
	fQ = bg + 1
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(dc) <= uint32(fQ) {
		goto b2
	}
	if uint32(dc) <= uint32(bg) {
		goto b1
	}
	dd = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	kM = *(*int32)(unsafe.Add(a, uint32(fR+bg<<2)))
	if uint32(dd) < uint32(kM) {
		goto cT
	}
	kN = *(*int32)(unsafe.Add(a, uint32(fR+fQ<<2)))
	if !(uint32(kN) <= uint32(dd)) {
		kO = int32(*(*uint8)(unsafe.Add(a, uint32(bf+(db+1)&3<<5))))
		br = kO
		goto ab
	}
cT:
	fS = (db + 1) & 3
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(bf+fS<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(kP)
	fT = fP
	df = fS
	P = dd
	goto aX
ac:
	fY = bf + df<<5
	X = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+532))
	t = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(Y) < uint32(t) {
		goto cU
	}
	m.StepsLeft = b - 1
	Fn10874(m, Y, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	m.StepsLeft = b - 1
	Fn10874(m, bk, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	m.StepsLeft = b - 1
	Fn10874(m, bh, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	m.StepsLeft = b - 1
	Fn10874(m, az, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	m.StepsLeft = b - 1
	Fn10874(m, ay, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(ax+W<<2)))
	if uint32(kU) <= uint32(P) {
		goto cZ
	}
	bi = 0
c0:
	fU = s - 2
	if uint32(fU) <= uint32(bi) {
		goto c1
	}
	bj = bi
	dg = fU
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = 1
	fW = int32(uint32(dg-bj)>>(uint(fV)%32)) + bj
	bk = fW + fV
	if uint32(s) <= uint32(bk) {
		goto cV
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ax+bk<<2)))
	kY = base.B2i32(uint32(P) < uint32(dh))
	if uint32(P) < uint32(dh) {
		goto c3
	}
	di = dg
c4:
	if uint32(P) < uint32(dh) {
		goto c5
	}
	bl = bk
c6:
	if uint32(bl) < uint32(di) {
		bj = bl
		dg = di
		goto c2
	}
	dj = bl
c7:
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = dj
	dk = dj
ad:
	fX = dk
	goto ac
cZ:
	ay = W + 1
	if uint32(s) <= uint32(ay) {
		goto cY
	}
	kV = *(*int32)(unsafe.Add(a, uint32(ax+ay<<2)))
	if uint32(P) < uint32(kV) {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = ay
	az = W + 2
	if uint32(s) <= uint32(az) {
		goto cX
	}
	kW = *(*int32)(unsafe.Add(a, uint32(ax+az<<2)))
	if uint32(P) < uint32(kW) {
		dk = ay
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = az
	bh = W + 3
	if uint32(s) <= uint32(bh) {
		goto cW
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ax+bh<<2)))
	if uint32(P) < uint32(kX) {
		dk = az
		goto ad
	}
	bi = bh
	goto c0
c8:
	fX = W
	goto ac
c1:
	dj = bi
	goto c7
c3:
	di = fW
	goto c4
c5:
	bl = bj
	goto c6
ae:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	if f2 != fX {
		goto c9
	}
	f3 = k4
da:
	br = f3
	goto ab
db:
	m.StepsLeft = b - 1
	Fn10874(m, bp, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	m.StepsLeft = b - 1
	Fn10874(m, bm, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	m.StepsLeft = b - 1
	Fn10874(m, aC, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
de:
	m.StepsLeft = b - 1
	Fn10874(m, aB, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(aA+Y<<2)))
	if uint32(kZ) <= uint32(X) {
		goto df
	}
	bn = 0
dg:
	fZ = t - 2
	if uint32(fZ) <= uint32(bn) {
		goto dh
	}
	bo = bn
	dl = fZ
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = 1
	f1 = int32(uint32(dl-bo)>>(uint(f0)%32)) + bo
	bp = f1 + f0
	if uint32(t) <= uint32(bp) {
		goto db
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aA+bp<<2)))
	k3 = base.B2i32(uint32(X) < uint32(dm))
	if uint32(X) < uint32(dm) {
		goto dj
	}
	dn = dl
dk:
	if uint32(X) < uint32(dm) {
		goto dl
	}
	bq = bp
dm:
	if uint32(bq) < uint32(dn) {
		bo = bq
		dl = dn
		goto di
	}
	do = bq
dn:
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = do
	dp = do
af:
	f2 = dp
	goto ae
df:
	aB = Y + 1
	if uint32(t) <= uint32(aB) {
		goto de
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(aA+aB<<2)))
	if uint32(X) < uint32(k0) {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = aB
	aC = Y + 2
	if uint32(t) <= uint32(aC) {
		goto dd
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(aA+aC<<2)))
	if uint32(X) < uint32(k1) {
		dp = aB
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = aC
	bm = Y + 3
	if uint32(t) <= uint32(bm) {
		goto dc
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(aA+bm<<2)))
	if uint32(X) < uint32(k2) {
		dp = aC
		goto af
	}
	bn = bm
	goto dg
do:
	f2 = Y
	goto ae
dh:
	do = bn
	goto dn
dj:
	dn = f1
	goto dk
dl:
	bq = bo
	goto dm
c9:
	f3 = 1
	goto da
Q:
	gQ = c + 12
	m.StepsLeft = b - 1
	gR = Fn2741(m, l0, l2, l3, gQ, l5, 1)
	a = m.M
	b = m.StepsLeft
	if gR == 0 {
		goto f
	}
	aj = l0 + 920
	aa = gQ
	F = 0
	ab = gR
	G = 2
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if gS != 0 {
		goto dq
	}
	gW = 0
	m.StepsLeft = b - 1
	ml = Fn3324(m, e, c+207, gW)
	a = m.M
	b = m.StepsLeft
	if ml == gW {
		goto f
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+207)))
	aI = mm
dr:
	mn = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if mn == 1032 {
		goto ds
	}
	if aI&255 == 94 {
		goto dt
	}
	if 25 < uint32((aI-79)&255) {
		goto ag
	}
	dR = aI
ah:
	if aa == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = 0
	mo = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if mo != 1 {
		goto ai
	}
	mp = *(*int32)(unsafe.Add(a, uint32(aa)))
	mq = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	mr = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	gX = 0
	m.StepsLeft = b - 1
	Fn2623(m, mp, mq, mr, gX)
	a = m.M
	b = m.StepsLeft
	d = gX
	goto a
b3:
	f6 = 0
	if ah != 1 {
		goto du
	}
	du = f6
dv:
	gb = 5
	bx = c + 104 + du<<(uint(gb)%32)
	by = j + (du+bs+1)&3<<(uint(gb)%32)
	pW = *(*int64)(unsafe.Add(a, uint32(by)+24))
	*(*int64)(unsafe.Add(a, uint32(bx)+24)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(by)+16))
	*(*int64)(unsafe.Add(a, uint32(bx)+16)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(by)+8))
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(bx))) = pZ
dw:
	la = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(la)+68))
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dv
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dv
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	gd = l0 + 12
	if aD == dv {
		gO = gc
		gP = gd
		goto Q
	}
	ge = 1
	gf = ah - ge
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gf
	gg = (bs + ge) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gg
	dz = gf
	gj = j + gg<<5
	dA = gc
	dB = gd
	goto b4
du:
	Z = c + 136
	ds = f6
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = Z - 32
	f7 = ds + bs
	f8 = 3
	f9 = 5
	bv = j + (f7+1)&f8<<(uint(f9)%32)
	pO = *(*int64)(unsafe.Add(a, uint32(bv)+24))
	*(*int64)(unsafe.Add(a, uint32(bu)+24)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(bv)+16))
	*(*int64)(unsafe.Add(a, uint32(bu)+16)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(bu))) = pR
	ga = 2
	bw = j + (f7+ga)&f8<<(uint(f9)%32)
	pS = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(bw)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(bw)+24))
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = pV
	dt = ds + ga
	if ah&-2 != dt {
		Z = Z - -64
		ds = dt
		goto dx
	}
	if ah&1 == 0 {
		goto dw
	}
	du = dt
	goto dv
b5:
	gm = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bz - gm
	lf = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gn = (lf + gm) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gn
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(j+gn<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(lg)
	goto b6
dy:
	m.StepsLeft = b - 1
	Fn10874(m, dE, gu)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	lj = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	if bC&-268435456 == 268435456 {
		goto dz
	}
	dF = bC & -268238848
	if dF != 537001984 {
		goto dA
	}
	aE = 2
k:
	if aE != lk-lj {
		goto dB
	}
	gv = bB
dC:
	gw = gr << 5
	lp = *(*int32)(unsafe.Add(a, uint32(gq+gw)+16))
	gx = gv
	gy = gw
	aF = lp
	goto b8
dz:
	dE = bC & 268435455
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+276))
	if uint32(gu) <= uint32(dE) {
		goto dy
	}
	ll = *(*int32)(unsafe.Add(a, uint32(gt)+272))
	lm = *(*int32)(unsafe.Add(a, uint32(ll+dE<<2)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+4))
	aE = ln
	goto k
dD:
	aE = 3
	goto k
dA:
	if dF == 536936448 {
		aE = 1
		goto k
	}
	if dF != 536870912 {
		goto dD
	}
	lo = *(*int32)(unsafe.Add(a, uint32(bC&65535*12)+uint32(_consts[5])))
	aE = lo
	goto k
dB:
	gv = 126
	goto dC
p:
	bD = 0
	goto q
cb:
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = 8482065
	m.StepsLeft = b - 1
	lw = Fn2688(m, l0, dG, 171, ai+16)
	a = m.M
	b = m.StepsLeft
	if lw != 0 {
		bD = 536871040
		goto q
	}
	goto p
S:
	m.StepsLeft = b - 1
	lv = Fn2679(m, l0, aF, dG, l2, gx&255)
	a = m.M
	b = m.StepsLeft
	if lv == 0 {
		goto p
	}
	bD = aF
	goto q
b9:
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(gz)+33)))
	if lt&64 == 0 {
		goto S
	}
	goto ca
cc:
	ly = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(j+(ly+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(gA)
	gC = gA
	goto cd
dE:
	m.StepsLeft = b - 1
	Fn10874(m, dI, gH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	lF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if bG&-268435456 == 268435456 {
		goto dF
	}
	dJ = bG & -268238848
	if dJ != 537001984 {
		goto dG
	}
	aG = 2
l:
	if aG != lG-lF {
		goto dH
	}
	gI = bF
dI:
	gJ = gE << 5
	lL = *(*int32)(unsafe.Add(a, uint32(gD+gJ)+16))
	gK = gI
	gL = gJ
	dK = lL
	goto cf
dF:
	dI = bG & 268435455
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+276))
	if uint32(gH) <= uint32(dI) {
		goto dE
	}
	lH = *(*int32)(unsafe.Add(a, uint32(gG)+272))
	lI = *(*int32)(unsafe.Add(a, uint32(lH+dI<<2)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+4))
	aG = lJ
	goto l
dJ:
	aG = 3
	goto l
dG:
	if dJ == 536936448 {
		aG = 1
		goto l
	}
	if dJ != 536870912 {
		goto dJ
	}
	lK = *(*int32)(unsafe.Add(a, uint32(bG&65535*12)+uint32(_consts[5])))
	aG = lK
	goto l
dH:
	gI = 126
	goto dI
cg:
	aH = dK
	goto ch
ci:
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lR = *(*int32)(unsafe.Add(a, uint32(gM)+168))
	*(*int32)(unsafe.Add(a, uint32(gM)+168)) = lR + 1
	goto cj
U:
	lY = 1030
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(lY)
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+20)) = uint8(dP)
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = dP
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = p0
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	l6 = lZ & 248
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(l6)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = dP
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = 0
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if l7 != 0 {
		goto aj
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gN = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	l8 = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+4)))
	if l9&7 != 0 {
		goto ak
	}
	ma = *(*int32)(unsafe.Add(a, uint32(bJ)+96))
	if gN != ma {
		goto ak
	}
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+460))
	md = *(*int32)(unsafe.Add(a, uint32(mc)+32))
	if md == 0 {
		goto aj
	}
ak:
	me = *(*int32)(unsafe.Add(a, uint32(gN)+24))
	mf = *(*int32)(unsafe.Add(a, uint32(bJ)+160))
	mg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mi = *(*int32)(unsafe.Add(a, uint32(D)+24))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = mi
	p1 = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(D))) = p1
	dQ = 0
	m.StepsLeft = b - 1
	mj = Fn3150(m, mh, mg, aH, dQ, mf, me, D)
	a = m.M
	b = m.StepsLeft
	if mj == dQ {
		bK = dQ
		goto V
	}
aj:
	bK = E
	goto V
ck:
	m.StepsLeft = b - 1
	lT = Fn2612(m, bH, 24)
	a = m.M
	b = m.StepsLeft
	dO = lT
	goto cl
f:
	d = 0
	goto a
dq:
	gT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gS - gT
	mk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gU = (mk + gT) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gU
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(j+gU<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+207)) = uint8(gV)
	aI = gV
	goto dr
r:
	ho = 1
	hp = 2
	bT = c + 206 + F<<(uint(ho)%32)
	d6 = F + ho
	bU = c + 236 + F<<(uint(hp)%32)
	I = ab
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = d6 - 1
	if hq <= 0 {
		goto al
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	if al != 1164 {
		goto dL
	}
	hr = 0
dM:
	nd = *(*int32)(unsafe.Add(a, uint32(bS<<(uint(hp)%32))+uint32(_consts[7])))
	if hr < nd {
		goto al
	}
	i = *(*int32)(unsafe.Add(a, uint32(bU)))
	ne = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if ne != al {
		goto s
	}
	if al == 1147 {
		goto dN
	}
	if 25 < uint32((al-1122)&65535) {
		goto s
	}
dO:
	ng = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(nh))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = I + 12
	ni = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ni + 1
	nj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = nj
	bX = i
am:
	if bX != 0 {
		bT = bT - 2
		d6 = hq
		bU = bU - 4
		I = bX
		goto dK
	}
	goto f
d:
	bS = gY + 1043
	d5 = ak
	goto r
ag:
	mv = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+207)) = uint8(mv)
	g1 = 1
	dS = F<<(uint(g1)%32) + c + 206
	g2 = F + g1
	dT = F<<2 + c + 236
	u = ab
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = g2 - 1
	if 0 < g3 {
		goto dQ
	}
	dY = l0 + 756
	mN = *(*int32)(unsafe.Add(a, uint32(dY)))
	g5 = 1
	*(*int32)(unsafe.Add(a, uint32(dY))) = mN + g5
	mO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (mO - g5) & 3
	g6 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if g6 != 0 {
		goto dR
	}
	g9 = c + 240
	m.StepsLeft = b - 1
	mQ = Fn3324(m, e, g9, 2)
	a = m.M
	b = m.StepsLeft
	if mQ == 0 {
		goto B
	}
	ha = g9
dS:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(ha))))
	if mR != 4 {
		goto dT
	}
	H = 0
	m.StepsLeft = b - 1
	hd = Fn2650(m, l0, H, l2, 1, H, H)
	a = m.M
	b = m.StepsLeft
	if hd == H {
		d = H
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if he != 0 {
		goto dU
	}
	m.StepsLeft = b - 1
	mV = Fn3324(m, e, c+240, 2)
	a = m.M
	b = m.StepsLeft
	if mV == 0 {
		d = H
		goto a
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	hi = mW
dV:
	if hi&255 != 5 {
		goto dW
	}
	dZ = 0
	m.StepsLeft = b - 1
	d0 = Fn2650(m, l0, l1, l2, 1, dZ, dZ)
	a = m.M
	b = m.StepsLeft
	if d0 == dZ {
		d = H
		goto a
	}
	bP = 28
	bQ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	mX = *(*int32)(unsafe.Add(a, uint32(bQ)+32))
	if uint32(mX) < uint32(bP) {
		goto dX
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if bR == 0 {
		goto an
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	d2 = (0-d1)&7 + d1
	d3 = d2 + bP
	mZ = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if base.B2i32(uint32(mZ) < uint32(d3))|base.B2i32(uint32(d3) < uint32(d1)) != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = d3
	if d2 != 0 {
		n = d2
		goto ao
	}
an:
	m.StepsLeft = b - 1
	m0 = Fn2611(m, bQ, bP)
	a = m.M
	b = m.StepsLeft
	d4 = m0
dY:
	if d4 != 0 {
		n = d4
		goto ao
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	m2 = 1
	*(*uint8)(unsafe.Add(a, uint32(m1)+73)) = uint8(m2)
	n = 0
ao:
	if n == 0 {
		d = H
		goto a
	}
	p2 = int64(*(*uint32)(unsafe.Add(a, uint32(u)+4)))
	p3 = int64(*(*uint32)(unsafe.Add(a, uint32(d0)+8)))
	m3 = 1004
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(m3)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = d0
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = hd
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	m5 = m4 & 248
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(m5)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = p2 | p3<<32
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hj = m6
	hk = n
dZ:
	if hj != 0 {
		goto d0
	}
	m.StepsLeft = b - 1
	m8 = Fn3324(m, e, c+11, 1)
	a = m.M
	b = m.StepsLeft
	if m8 == 0 {
		goto d1
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hm = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = m9 + hm
	na = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (na - hm) & 3
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	hn = nb
d2:
	if hn&255 != 109 {
		J = hk
		goto F
	}
	b5 = gO
	hR = gP
	goto C
ds:
	if l1|base.B2i32(aI&255 != 94) != 0 {
		m.StepsLeft = b - 1
		Fn11114(m, l0, 318, 0, 1)
		a = m.M
		b = m.StepsLeft
		d = 0
		goto a
	}
	dR = 94
	goto ah
dt:
	if l1 != 0 {
		goto ag
	}
	dR = 94
	goto ah
ai:
	gY = dR & 255
	switch gY - 79 {
	case 0:
		goto d3
	case 1, 2:
		goto d4
	default:
		ak = G
		goto d
	case 15:
	case 25:
		goto d5
	}
	mu = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if mu != 1032 {
		ak = G
		goto d
	}
	gZ = 1138
	if F <= 0 {
		bS = gZ
		d5 = G
		goto r
	}
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1+c+206))))
	if base.B2i32(g0 == 1164)|base.B2i32(uint32((g0-1122)&65535) < 10) != 0 {
		bS = gZ
		d5 = G
		goto r
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 319, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
d3:
	if G != 1 {
		goto d6
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 151, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
d4:
	if G != 0 {
		goto d7
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 151, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
d5:
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	if ms&1 != 0 {
		ak = G
		goto d
	}
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	switch mt - 1007 {
	case 0, 1, 57, 58, 59, 60, 61, 109, 110, 111, 112, 113, 114:
	default:
		ak = G
		goto d
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 168, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
d7:
	ak = 1
	goto d
d6:
	ak = 0
	goto d
dQ:
	h = *(*int32)(unsafe.Add(a, uint32(dT)))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(dS))))
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if mw != bL {
		goto t
	}
	if bL == 1147 {
		goto d8
	}
	if 25 < uint32((bL-1122)&65535) {
		goto t
	}
d9:
	my = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(mz))) = u
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = u + 12
	mA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = mA + 1
	mB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = mB
	bO = h
ap:
	if bO != 0 {
		dS = dS - 2
		g2 = g3
		dT = dT - 4
		u = bO
		goto dP
	}
	goto f
t:
	bM = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	mC = *(*int32)(unsafe.Add(a, uint32(bM)+32))
	if uint32(mC) <= 31 {
		goto ea
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if bN == 0 {
		goto aq
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	dV = (0-dU)&7 + dU
	dW = dV + 32
	mE = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if base.B2i32(uint32(mE) < uint32(dW))|base.B2i32(uint32(dW) < uint32(dU)) != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = dW
	if dV != 0 {
		f = dV
		goto eb
	}
aq:
	m.StepsLeft = b - 1
	mF = Fn2611(m, bM, 32)
	a = m.M
	b = m.StepsLeft
	dX = mF
ec:
	if dX == 0 {
		goto ed
	}
	f = dX
eb:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bL)
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	mH = mG & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(mH)
	iQ = *(*int64)(unsafe.Add(a, uint32(h)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = iQ
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(g4) < uint32(base.I32_wrap_i64(iQ)) {
		goto ee
	}
ef:
	mI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = mJ
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u + 12
	mK = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = mK + 1
	bO = f
	goto ap
d8:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if mx&1 == 0 {
		goto d9
	}
	goto t
ed:
	mL = *(*int32)(unsafe.Add(a, uint32(aj)))
	mM = 1
	*(*uint8)(unsafe.Add(a, uint32(mL)+73)) = uint8(mM)
	bO = 0
	goto ap
ea:
	m.StepsLeft = b - 1
	mD = Fn2612(m, bM, 32)
	a = m.M
	b = m.StepsLeft
	dX = mD
	goto ec
ee:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g4
	goto ef
dR:
	g7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = g6 - g7
	mP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	g8 = (mP + g7) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = g8
	ha = j + g8<<5
	goto dS
dT:
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hb = 1
	hc = mS + hb
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hc
	mT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (mT - hb) & 3
	hj = hc
	hk = u
	goto dZ
dU:
	hf = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = he - hf
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hg = (mU + hf) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = hg
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(j+hg<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(hh)
	hi = hh
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 189, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = H
	goto a
dX:
	m.StepsLeft = b - 1
	mY = Fn2612(m, bQ, bP)
	a = m.M
	b = m.StepsLeft
	d4 = mY
	goto dY
d0:
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(j+(m7+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(hl)
	hn = hl
	goto d2
d1:
	d = 0
	goto a
eg:
	*(*uint16)(unsafe.Add(a, uint32(bT+2))) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(bU+4))) = I
	ht = 0
	m.StepsLeft = b - 1
	hu = Fn2741(m, l0, l2, l3, ht, l5, 1)
	a = m.M
	b = m.StepsLeft
	if hu != 0 {
		aa = ht
		F = d6
		ab = hu
		G = d5
		goto dp
	}
	goto f
al:
	goto eg
dL:
	nc = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[7])))
	hr = nc
	goto dM
s:
	bV = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	nk = *(*int32)(unsafe.Add(a, uint32(bV)+32))
	if uint32(nk) <= 31 {
		goto eh
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if bW == 0 {
		goto ar
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	d8 = (0-d7)&7 + d7
	d9 = d8 + 32
	nm = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if base.B2i32(uint32(nm) < uint32(d9))|base.B2i32(uint32(d9) < uint32(d7)) != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = d9
	if d8 != 0 {
		g = d8
		goto ei
	}
ar:
	m.StepsLeft = b - 1
	nn = Fn2611(m, bV, 32)
	a = m.M
	b = m.StepsLeft
	ea = nn
ej:
	if ea == 0 {
		goto ek
	}
	g = ea
ei:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(al)
	no = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	np = no & 248
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(np)
	iR = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = iR
	hs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(hs) < uint32(base.I32_wrap_i64(iR)) {
		goto el
	}
em:
	nq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = nr
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = I + 12
	ns = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ns + 1
	bX = g
	goto am
dN:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if nf&1 == 0 {
		goto dO
	}
	goto s
ek:
	nt = *(*int32)(unsafe.Add(a, uint32(aj)))
	nu = 1
	*(*uint8)(unsafe.Add(a, uint32(nt)+73)) = uint8(nu)
	bX = 0
	goto am
eh:
	m.StepsLeft = b - 1
	nl = Fn2612(m, bV, 32)
	a = m.M
	b = m.StepsLeft
	ea = nl
	goto ej
el:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hs
	goto em
bi:
	hz = 1
	*(*int32)(unsafe.Add(a, uint32(aJ)+756)) = hy - hz
	nB = *(*int32)(unsafe.Add(a, uint32(aJ)+752))
	hA = (nB + hz) & 3
	*(*int32)(unsafe.Add(a, uint32(aJ)+752)) = hA
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+hA<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(hx))) = uint8(nC)
	goto bj
n:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	if nP&1 == 0 {
		goto en
	}
	hF = b2 - 1015
	if hF == 0 {
		goto as
	}
	if hF != 15 {
		goto at
	}
eo:
	hG = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if hG == 536871040 {
		goto ep
	}
	if hG != 536870925 {
		goto c
	}
	hH = 8432773
eq:
	*(*int32)(unsafe.Add(a, uint32(c))) = hH
	nU = 0
	nV = m.G0
	Q = nV - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ao
	*(*uint8)(unsafe.Add(a, uint32(Q)+8)) = uint8(nU)
	m.StepsLeft = b - 1
	nW = Fn2739(m, l0, Q+4, 171, Q+12)
	a = m.M
	b = m.StepsLeft
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if 3 <= uint32(nX) {
		goto er
	}
	m.G0 = Q + 16
	if nW != 0 {
		goto c
	}
	d = 0
	goto a
b:
	ec = hB
	b1 = o
	ed = 0
	goto n
u:
	ec = 1
	b1 = eb
	ed = 0
	goto n
by:
	o = 1163
	goto b
bx:
	o = 1162
	goto b
bw:
	o = 1161
	goto b
bv:
	o = 1160
	goto b
bu:
	o = 1159
	goto b
bt:
	o = 1158
	goto b
bs:
	o = 1157
	goto b
br:
	o = 1156
	goto b
bq:
	o = 1155
	goto b
bp:
	o = 1154
	goto b
bo:
	eb = 1153
	goto u
bn:
	eb = 1152
	goto u
bm:
	eb = 1151
	goto u
bl:
	o = 1150
	goto b
bk:
	o = 1149
	goto b
bz:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hC
	nF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if nF != 1 {
		goto o
	}
	nG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn2623(m, nG, nH, nI, 0)
	a = m.M
	b = m.StepsLeft
	d = hC
	goto a
au:
	eh = 0
	m.StepsLeft = b - 1
	S = Fn2650(m, l0, l1, l2, 1, eh, eh)
	a = m.M
	b = m.StepsLeft
	if S == eh {
		d = hL
		goto a
	}
	hM = l0 + 920
	hN = b1 - 1148
	if base.B2i32(5 < uint32(hN))|base.B2i32(int32(1)<<(uint(hN)%32)&57 == 0) != 0 {
		goto e
	}
	n9 = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if n9 != 1030 {
		goto e
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	if oa&1 != 0 {
		goto e
	}
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if hO != 1099 {
		goto es
	}
	od = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if od != 0 {
		goto e
	}
av:
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	of = oe | 2
	*(*uint8)(unsafe.Add(a, uint32(S)+2)) = uint8(of)
e:
	b3 = *(*int32)(unsafe.Add(a, uint32(hM)+4))
	og = *(*int32)(unsafe.Add(a, uint32(b3)+32))
	if uint32(og) <= 23 {
		goto et
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if b4 == 0 {
		goto aw
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	ej = (0-ei)&7 + ei
	ek = ej + 24
	oi = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	if base.B2i32(uint32(oi) < uint32(ek))|base.B2i32(uint32(ek) < uint32(ei)) != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = ek
	if ej != 0 {
		K = ej
		goto ax
	}
aw:
	m.StepsLeft = b - 1
	oj = Fn2611(m, b3, 24)
	a = m.M
	b = m.StepsLeft
	el = oj
eu:
	if el != 0 {
		K = el
		goto ax
	}
	ok = *(*int32)(unsafe.Add(a, uint32(hM)))
	ol = 1
	*(*uint8)(unsafe.Add(a, uint32(ok)+73)) = uint8(ol)
	hQ = 0
ev:
	d = hQ
	goto a
c:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eg
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n5 != 1 {
		hL = eg
		goto au
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn2623(m, n6, n7, n8, 0)
	a = m.M
	b = m.StepsLeft
	d = eg
	goto a
as:
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hK = *(*int32)(unsafe.Add(a, uint32(n2)+8))
	n3 = int32(*(*uint16)(unsafe.Add(a, uint32(hK)+33)))
	n4 = n3 & 65023
	*(*uint16)(unsafe.Add(a, uint32(hK)+33)) = uint16(n4)
	goto c
at:
	if uint32((b2-1014)&65535) < 4 {
		goto c
	}
	if b2 == 1028 {
		goto ew
	}
	hJ = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, ao, 166, hJ)
	a = m.M
	b = m.StepsLeft
	d = hJ
	goto a
en:
	switch b2 - 1015 {
	case 0:
		goto as
	default:
		goto at
	case 8, 12:
	case 15:
		goto eo
	}
	if ed == 0 {
		goto ex
	}
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ee
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if nQ != 1 {
		goto ey
	}
	nR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	nT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn2623(m, nR, nS, nT, 0)
	a = m.M
	b = m.StepsLeft
	d = ee
	goto a
ex:
	hE = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 157, hE, 1)
	a = m.M
	b = m.StepsLeft
	d = hE
	goto a
ey:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	hL = ee
	goto au
ep:
	hH = 8482065
	goto eq
er:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	if ec != 0 {
		goto ez
	}
	ef = 0
	nY = m.G0
	R = nY - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ef
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ao
	*(*uint8)(unsafe.Add(a, uint32(R)+8)) = uint8(ef)
	m.StepsLeft = b - 1
	nZ = Fn2739(m, l0, R+4, 166, R+12)
	a = m.M
	b = m.StepsLeft
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if 3 <= uint32(n0) {
		goto eA
	}
	m.G0 = R + 16
	if nZ == 0 {
		d = ef
		goto a
	}
	if l4 == 0 {
		goto c
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if n1 == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = 158
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = 1
	goto c
ez:
	hI = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, ao, 166, hI)
	a = m.M
	b = m.StepsLeft
	d = hI
	goto a
eA:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
es:
	if hO != 1047 {
		goto e
	}
	hP = *(*int32)(unsafe.Add(a, uint32(S)+16))
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(hP)+69)))
	if ob&24 != 0 {
		goto av
	}
	oc = *(*int32)(unsafe.Add(a, uint32(hP)+60))
	if oc == 0 {
		goto av
	}
	goto e
ax:
	p6 = int64(*(*uint32)(unsafe.Add(a, uint32(J)+4)))
	p7 = int64(*(*uint32)(unsafe.Add(a, uint32(S)+8)))
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(b1)
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 0
	om = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	on = om & 248
	*(*uint8)(unsafe.Add(a, uint32(K)+2)) = uint8(on)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = p6 | p7<<32
	hQ = K
	goto ev
et:
	m.StepsLeft = b - 1
	oh = Fn2612(m, b3, 24)
	a = m.M
	b = m.StepsLeft
	el = oh
	goto eu
a8:
	en = b5*20 + 16
	hS = b5
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	op = *(*int32)(unsafe.Add(a, uint32(em)+64))
	hT = op + en
	oq = int32(*(*uint16)(unsafe.Add(a, uint32(hT))))
	or = oq | 32768
	*(*uint16)(unsafe.Add(a, uint32(hT))) = uint16(or)
	hU = hS + 1
	os = *(*int32)(unsafe.Add(a, uint32(em)+68))
	if uint32(hU) < uint32(os) {
		en = en + 20
		hS = hU
		goto eB
	}
	goto a9
ba:
	ep = 1
	*(*int32)(unsafe.Add(a, uint32(aK)+756)) = hW - ep
	ot = *(*int32)(unsafe.Add(a, uint32(aK)+752))
	hX = (ot + ep) & 3
	*(*int32)(unsafe.Add(a, uint32(aK)+752)) = hX
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(aK+hX<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(hV))) = uint8(ou)
	hY = ep
	goto bb
bc:
	h2 = 1
	*(*int32)(unsafe.Add(a, uint32(L)+756)) = h1 - h2
	oz = *(*int32)(unsafe.Add(a, uint32(L)+752))
	h3 = (oz + h2) & 3
	*(*int32)(unsafe.Add(a, uint32(L)+752)) = h3
	h5 = L + h3<<5 + 624
	goto bd
E:
	ih = c + 208
	aL = e - 948
	ii = *(*int32)(unsafe.Add(a, uint32(aL)+756))
	if ii != 0 {
		goto eC
	}
	m.StepsLeft = b - 1
	oQ = Fn3324(m, e, ih, 0)
	a = m.M
	b = m.StepsLeft
	ik = oQ
eD:
	if ik == 0 {
		goto B
	}
	oR = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	il = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = oR + il
	im = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (im - il) & 3
	p = l0 + 88
	ac = *(*int32)(unsafe.Add(a, uint32(h7)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+532))
	v = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(ad) < uint32(v) {
		goto eE
	}
	m.StepsLeft = b - 1
	Fn10874(m, ad, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	m.StepsLeft = b - 1
	Fn10874(m, b6, es)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
be:
	if uint32(es) <= uint32(b6) {
		goto eF
	}
	ic = *(*int32)(unsafe.Add(a, uint32(er)+4))
	oI = *(*int32)(unsafe.Add(a, uint32(ic+b6<<2)))
	if uint32(oI) <= uint32(h9) {
		goto eG
	}
	id = 0
eH:
	ie = id
	ig = 1
	goto bf
eG:
	oJ = *(*int32)(unsafe.Add(a, uint32(ic+ib<<2)))
	id = base.B2i32(uint32(h9) < uint32(oJ))
	goto eH
bg:
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = eo
	goto a
eC:
	et = 1
	*(*int32)(unsafe.Add(a, uint32(aL)+756)) = ii - et
	oO = *(*int32)(unsafe.Add(a, uint32(aL)+752))
	ij = (oO + et) & 3
	*(*int32)(unsafe.Add(a, uint32(aL)+752)) = ij
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(aL+ij<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(ih))) = uint8(oP)
	ik = et
	goto eD
ay:
	ir = j + im<<5
	ae = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	af = *(*int32)(unsafe.Add(a, uint32(p)+532))
	w = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(af) < uint32(w) {
		goto eI
	}
	m.StepsLeft = b - 1
	Fn10874(m, af, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	m.StepsLeft = b - 1
	Fn10874(m, ca, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	m.StepsLeft = b - 1
	Fn10874(m, b7, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eL:
	m.StepsLeft = b - 1
	Fn10874(m, aO, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	m.StepsLeft = b - 1
	Fn10874(m, aN, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eE:
	aM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(aM+ad<<2)))
	if uint32(oS) <= uint32(ac) {
		goto eN
	}
	b8 = 0
eO:
	in = v - 2
	if uint32(in) <= uint32(b8) {
		goto eP
	}
	b9 = b8
	eu = in
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = 1
	ip = int32(uint32(eu-b9)>>(uint(io)%32)) + b9
	ca = ip + io
	if uint32(v) <= uint32(ca) {
		goto eJ
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aM+ca<<2)))
	oW = base.B2i32(uint32(ac) < uint32(ev))
	if uint32(ac) < uint32(ev) {
		goto eR
	}
	ew = eu
eS:
	if uint32(ac) < uint32(ev) {
		goto eT
	}
	cb = ca
eU:
	if uint32(cb) < uint32(ew) {
		b9 = cb
		eu = ew
		goto eQ
	}
	ex = cb
eV:
	*(*int32)(unsafe.Add(a, uint32(p)+532)) = ex
	ey = ex
az:
	iq = ey
	goto ay
eN:
	aN = ad + 1
	if uint32(v) <= uint32(aN) {
		goto eM
	}
	oT = *(*int32)(unsafe.Add(a, uint32(aM+aN<<2)))
	if uint32(ac) < uint32(oT) {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(p)+532)) = aN
	aO = ad + 2
	if uint32(v) <= uint32(aO) {
		goto eL
	}
	oU = *(*int32)(unsafe.Add(a, uint32(aM+aO<<2)))
	if uint32(ac) < uint32(oU) {
		ey = aN
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(p)+532)) = aO
	b7 = ad + 3
	if uint32(v) <= uint32(b7) {
		goto eK
	}
	oV = *(*int32)(unsafe.Add(a, uint32(aM+b7<<2)))
	if uint32(ac) < uint32(oV) {
		ey = aO
		goto az
	}
	b8 = b7
	goto eO
eW:
	iq = ad
	goto ay
eP:
	ex = b8
	goto eV
eR:
	ew = ip
	goto eS
eT:
	cb = b9
	goto eU
aA:
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(ir))))
	if iv != iq {
		goto eX
	}
	iw = o2
eY:
	ch = iw
	goto bh
eZ:
	m.StepsLeft = b - 1
	Fn10874(m, cf, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	m.StepsLeft = b - 1
	Fn10874(m, cc, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	m.StepsLeft = b - 1
	Fn10874(m, aR, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	m.StepsLeft = b - 1
	Fn10874(m, aQ, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	aP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	oX = *(*int32)(unsafe.Add(a, uint32(aP+af<<2)))
	if uint32(oX) <= uint32(ae) {
		goto e3
	}
	cd = 0
e4:
	is = w - 2
	if uint32(is) <= uint32(cd) {
		goto e5
	}
	ce = cd
	ez = is
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	it = 1
	iu = int32(uint32(ez-ce)>>(uint(it)%32)) + ce
	cf = iu + it
	if uint32(w) <= uint32(cf) {
		goto eZ
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aP+cf<<2)))
	o1 = base.B2i32(uint32(ae) < uint32(eA))
	if uint32(ae) < uint32(eA) {
		goto e7
	}
	eB = ez
e8:
	if uint32(ae) < uint32(eA) {
		goto e9
	}
	cg = cf
fa:
	if uint32(cg) < uint32(eB) {
		ce = cg
		ez = eB
		goto e6
	}
	eC = cg
fb:
	*(*int32)(unsafe.Add(a, uint32(p)+532)) = eC
	eD = eC
aB:
	iv = eD
	goto aA
e3:
	aQ = af + 1
	if uint32(w) <= uint32(aQ) {
		goto e2
	}
	oY = *(*int32)(unsafe.Add(a, uint32(aP+aQ<<2)))
	if uint32(ae) < uint32(oY) {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(p)+532)) = aQ
	aR = af + 2
	if uint32(w) <= uint32(aR) {
		goto e1
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(aP+aR<<2)))
	if uint32(ae) < uint32(oZ) {
		eD = aQ
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(p)+532)) = aR
	cc = af + 3
	if uint32(w) <= uint32(cc) {
		goto e0
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(aP+cc<<2)))
	if uint32(ae) < uint32(o0) {
		eD = aR
		goto aB
	}
	cd = cc
	goto e4
fc:
	iv = af
	goto aA
e5:
	eC = cd
	goto fb
e7:
	eB = iu
	goto e8
e9:
	cg = ce
	goto fa
eX:
	iw = 1
	goto eY
A:
	pb = 1047
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(pb)
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	pd = pc & 248
	*(*uint8)(unsafe.Add(a, uint32(N)+2)) = uint8(pd)
	p8 = *(*int64)(unsafe.Add(a, uint32(c+240)))
	pe = 2
	*(*uint8)(unsafe.Add(a, uint32(N)+24)) = uint8(pe)
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(N)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(N)+4)) = p8
	eI = N
	goto a6
a4:
	m.StepsLeft = b - 1
	o6 = Fn2612(m, cj, 28)
	a = m.M
	b = m.StepsLeft
	eH = o6
	goto a5
a3:
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if iC != 0 {
		goto fd
	}
	iF = c + 40
	m.StepsLeft = b - 1
	ph = Fn3324(m, e, iF, 1)
	a = m.M
	b = m.StepsLeft
	if ph == 0 {
		goto aC
	}
	iG = iF
fe:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	if pi == 101 {
		goto aC
	}
	pj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	iH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = pj + iH
	pk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (pk - iH) & 3
aC:
	aS = 0
	iI = 1
	m.StepsLeft = b - 1
	eK = Fn2650(m, l0, l1, iI, iI, aS, aS)
	a = m.M
	b = m.StepsLeft
	if eK == aS {
		d = aS
		goto a
	}
	p9 = int64(*(*uint32)(unsafe.Add(a, uint32(eK)+8)))
	iJ = l0 + 920
	cl = 20
	cm = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	pl = *(*int32)(unsafe.Add(a, uint32(cm)+32))
	if uint32(pl) < uint32(cl) {
		goto ff
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if cn == 0 {
		goto aD
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	eM = (0-eL)&7 + eL
	eN = eM + cl
	pn = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if base.B2i32(uint32(pn) < uint32(eN))|base.B2i32(uint32(eN) < uint32(eL)) != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = eN
	if eM != 0 {
		x = eM
		goto aE
	}
aD:
	m.StepsLeft = b - 1
	po = Fn2611(m, cm, cl)
	a = m.M
	b = m.StepsLeft
	eO = po
fg:
	if eO != 0 {
		x = eO
		goto aE
	}
	pp = *(*int32)(unsafe.Add(a, uint32(iJ)))
	pq = 1
	*(*uint8)(unsafe.Add(a, uint32(pp)+73)) = uint8(pq)
	x = 0
aE:
	if x == 0 {
		d = aS
		goto a
	}
	pr = 1076
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(pr)
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = eK
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	pt = ps & 248
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(pt)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = p9<<32 | iP
	d = x
	goto a
fd:
	iD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = iC - iD
	pg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iE = (pg + iD) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = iE
	iG = aq + iE<<5
	goto fe
ff:
	m.StepsLeft = b - 1
	pm = Fn2612(m, cm, cl)
	a = m.M
	b = m.StepsLeft
	eO = pm
	goto fg
aZ:
	m.StepsLeft = b - 1
	pw = Fn2612(m, cq, cp)
	a = m.M
	b = m.StepsLeft
	eT = pw
	goto a0
a1:
	d = 0
	goto a
aI:
	pE = *(*int32)(unsafe.Add(a, uint32(eU)+104))
	*(*int32)(unsafe.Add(a, uint32(eU)+104)) = pE - 1
	goto aJ
}
func Fn2839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cs, iT, c, am, ct, iU, iV, aT, eW, cu, iW, iX, cv, cw, eX, iY int32
	var e, eY, eZ, iZ, e0, e1, i0, i1, cx, an, i2, ao, i3, i4, cy, e2 int32
	var i5, i6, e3, i7, e4, i8, i9, e5, e6, e7, aU, aV, ja, jb, aW, cz int32
	var e8, e9, jc, jd, je, cA, jf, ap, fa, fb, jg, fc, fd, jh, fe, ff int32
	var fg, ag, cB, ji, jj, jk, z, jl, fh, jm, aX, jn, jo, aY, cC, cD int32
	var cE, jp, jq, cF, jr, js, A, jt, cG, ju, jv, jw, aZ, fi, jx, jy int32
	var jz, jA, jB, jC, jD, jE, jF, jG, jH, cH, jI, cI, jJ, cJ, jK, jL int32
	var cK, fj, jM, jN, fk, jO, fl, jP, jQ, jR, cL, jS, jT, jU, cM, jV int32
	var a0, jW, jX, a1, cN, cO, cP, jY, jZ, cQ, j0, j1, B, j2, j3, j4 int32
	var cR, fm, j5, j6, fn, j7, fo, j8, j9, ka, fp, kb, a2, kc, kd, a3 int32
	var cS, cT, cU, ke, kf, cV, kg, kh, C, ki, fq, kj, kk, kl, fr, fs int32
	var ft, km, kn, fu, fv, ko, fw, fx, aq, cW, fy, fz, kp, kq, a4, fA int32
	var cX, cY, fB, kr, ks, kt, fC, ku, kv, kw, kx, ky, O, fD, cZ, k int32
	var T, q, ar, kz, as, kA, at, kB, a5, kC, a6, fE, a7, c0, fF, fG int32
	var a8, c1, kD, c2, a9, c3, c4, fH, fI, U, V, r, au, kE, av, kF int32
	var aw, kG, ba, kH, bb, fJ, bc, c5, fK, fL, bd, c6, kI, c7, be, c8 int32
	var c9, fM, kJ, fN, da, bf, db, fO, fP, kK, kL, bg, fQ, dc, dd, fR int32
	var kM, kN, kO, fS, kP, de, kQ, kR, kS, kT, fT, df, P, l, W, s int32
	var ax, kU, ay, kV, az, kW, bh, kX, bi, fU, bj, dg, fV, fW, bk, dh int32
	var kY, di, bl, dj, dk, fX, fY, X, Y, t, aA, kZ, aB, k0, aC, k1 int32
	var bm, k2, bn, fZ, bo, dl, f0, f1, bp, dm, k3, dn, bq, do, dp, f2 int32
	var k4, f3, br, f4, aD, dq, k5, f5, dr, k6, k7, k8, k9, ah, j, bs int32
	var bt, f6, Z, ds, bu, f7, f8, f9, bv, ga, bw, dt, du, gb, bx, by int32
	var la, gc, dv, gd, ge, gf, gg, lb, dw, dx, dy, gh, lc, gi, dz, gj int32
	var dA, dB, ld, gk, gl, le, bz, dC, dD, gm, lf, gn, lg, gp, lh, li int32
	var ai, gq, gr, gs, bA, bB, lj, lk, bC, dE, gt, gu, ll, lm, ln, dF int32
	var lo, aE, gv, gw, lp, lq, gx, gy, aF, dG, lr, gz, ls, lt, lu, lv int32
	var lw, bD, lx, ly, gA, lz, lA, gB, lB, lC, gC, lD, dH, lE, gD, gE int32
	var gF, bE, bF, lF, lG, bG, dI, gG, gH, lH, lI, lJ, dJ, lK, aG, gI int32
	var gJ, lL, lM, gK, gL, dK, lN, lO, aH, lP, D, lQ, gM, lR, bH, lS int32
	var lT, bI, dL, dM, dN, lU, lV, dO, lW, lX, E, lY, dP, lZ, l6, l7 int32
	var bJ, gN, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, dQ, mj, bK int32
	var gO, gP, gQ, gR, aj, aa, F, ab, G, gS, gT, mk, gU, gV, gW, ml int32
	var mm, aI, mn, dR, mo, mp, mq, mr, gX, gY, ms, mt, mu, gZ, g0, mv int32
	var g1, dS, g2, dT, u, g3, h, bL, mw, mx, my, mz, mA, mB, bM, mC int32
	var mD, bN, dU, dV, dW, mE, mF, dX, f, mG, mH, g4, mI, mJ, mK, mL int32
	var mM, bO, dY, mN, g5, mO, g6, g7, mP, g8, g9, mQ, ha, mR, mS, hb int32
	var hc, mT, H, hd, he, hf, mU, hg, hh, mV, mW, hi, dZ, d0, bP, bQ int32
	var mX, mY, bR, d1, d2, d3, mZ, m0, d4, m1, m2, n, m3, m4, m5, m6 int32
	var hj, hk, m7, hl, m8, m9, hm, na, nb, hn, ak, bS, d5, ho, hp, bT int32
	var d6, bU, I, hq, al, nc, hr, nd, i, ne, nf, ng, nh, ni, nj, bV int32
	var nk, nl, bW, d7, d8, d9, nm, nn, ea, g, no, np, hs, nq, nr, ns int32
	var nt, nu, bX, ht, hu, hv, nv, bY, nw, hw, nx, bZ, ny, nz, b0, nA int32
	var J, hx, aJ, hy, hz, nB, hA, nC, nD, hB, nE, hC, nF, nG, nH, nI int32
	var nJ, nK, nL, nM, nN, hD, nO, eb, o, ec, b1, ed, b2, nP, hE, ee int32
	var nQ, nR, nS, nT, hF, hG, hH, nU, nV, Q, nW, nX, hI, ef, nY, R int32
	var nZ, n0, n1, hJ, n2, hK, n3, n4, eg, n5, n6, n7, n8, hL, eh, S int32
	var hM, hN, n9, oa, hO, hP, ob, oc, od, oe, of, b3, og, oh, b4, ei int32
	var ej, ek, oi, oj, el, ok, ol, K, om, on, hQ, b5, hR, em, oo, en int32
	var hS, op, hT, oq, or, hU, os, eo, hV, aK, hW, ep, ot, hX, ou, ov int32
	var hY, hZ, h0, ow, ox, oy, eq, L, h1, h2, oz, h3, h4, oA, h5, oB int32
	var oC, h6, oD, oE, h7, oF, h8, er, h9, oG, ia, oH, b6, ib, es, ic int32
	var oI, oJ, id, ie, ig, oK, oL, oM, oN, ih, aL, ii, et, oO, ij, oP int32
	var oQ, ik, oR, il, im, p, ac, ad, v, aM, oS, aN, oT, aO, oU, b7 int32
	var oV, b8, in, b9, eu, io, ip, ca, ev, oW, ew, cb, ex, ey, iq, ir int32
	var ae, af, w, aP, oX, aQ, oY, aR, oZ, cc, o0, cd, is, ce, ez, it int32
	var iu, cf, eA, o1, eB, cg, eC, eD, iv, o2, iw, ch, ix, iy, iz, o3 int32
	var iA, o4, ci, iB, cj, o5, o6, ck, eE, eF, eG, o7, o8, eH, o9, pa int32
	var N, pb, pc, pd, pe, eI, eJ, pf, iC, iD, pg, iE, iF, ph, iG, pi int32
	var pj, iH, pk, aS, iI, eK, iJ, cl, cm, pl, pm, cn, eL, eM, eN, pn int32
	var po, eO, pp, pq, x, pr, ps, pt, co, iK, eP, pu, iL, iM, iN, cp int32
	var cq, pv, pw, cr, eQ, eR, eS, px, py, eT, pz, pA, y, pB, pC, pD int32
	var d, eU, pE int32
	var pF, pG, pH, pI, iO, iP, eV, pJ, pK, pL, pM, pN, pO, pP, pQ, pR int64
	var pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, iQ, p2, p3, iR, p4, p5 int64
	var p6, p7, iS, p8, p9 int64
	var qa float64
	_, _, _, _, _, _, _ = kD, kI, kY, k3, nD, oW, o1
	cs = 0
	iT = m.G0
	c = iT - 288
	m.G0 = c
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(am)+100))
	if ct == cs {
		goto aF
	}
	iV = *(*int32)(unsafe.Add(a, uint32(ct)+104))
	*(*int32)(unsafe.Add(a, uint32(ct)+104)) = iV + 1
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	cu = *(*int32)(unsafe.Add(a, uint32(am)+100))
	if cu == 0 {
		cv = eW
		cw = aT
		goto v
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cu)+104))
	iX = *(*int32)(unsafe.Add(a, uint32(cu)+108))
	if uint32(iX) <= uint32(iW) {
		eX = aT
		goto aG
	}
	cv = eW
	cw = aT
v:
	if uint32(cv) < uint32(c) {
		goto aH
	}
	eX = cw
aG:
	iY = 1
	*(*uint8)(unsafe.Add(a, uint32(eX)+72)) = uint8(iY)
	d = 0
a:
	eU = *(*int32)(unsafe.Add(a, uint32(am)+100))
	if eU != 0 {
		goto aI
	}
aJ:
	m.G0 = c + 288
	m.StepsLeft = b
	return d
aH:
	e = l0 + 948
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if eY != 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	i0 = Fn3351(m, e, c+206, 1)
	a = m.M
	b = m.StepsLeft
	if i0 == 0 {
		goto aL
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+206)))
	cx = i1
aM:
	an = l0 + 628
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ao = *(*int32)(unsafe.Add(a, uint32(an+i2<<5)))
	if cx&255 == 17 {
		goto aN
	}
	cJ = cx
aO:
	if cJ&255 == 19 {
		goto aP
	}
	cL = cJ
aQ:
	if cL&255 != 20 {
		fr = cL
		goto aR
	}
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if jS == 0 {
		goto aS
	}
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fo = l0 + (jT+1)&3<<5 + 624
aT:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+j8)+785)))
	if j9 == 1 {
		goto aU
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+206)))
	fr = kl
aR:
	fs = fr&255 - 57
	if fs != 0 {
		goto aV
	}
	bf = l0 + 624
	db = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fO = bf + db<<5
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fP != 0 {
		goto aW
	}
	de = 0
	m.StepsLeft = b - 1
	kQ = Fn3351(m, e, c+40, de)
	a = m.M
	b = m.StepsLeft
	if kQ == de {
		d = de
		goto a
	}
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	kS = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	kT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fT = kR + 1
	df = kT
	P = kS
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fT
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (df - 1) & 3
	l = l0 + 88
	W = *(*int32)(unsafe.Add(a, uint32(l)+532))
	s = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(W) < uint32(s) {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn10874(m, W, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	iU = *(*int32)(unsafe.Add(a, uint32(am)+92))
	cv = iU
	cw = am
	goto v
aK:
	eZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eY - eZ
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	e0 = (iZ + eZ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = e0
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e0<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+206)) = uint8(e1)
	cx = e1
	goto aM
aL:
	d = 0
	goto a
w:
	iN = l0 + 920
	cp = 20
	cq = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	pv = *(*int32)(unsafe.Add(a, uint32(cq)+32))
	if uint32(pv) < uint32(cp) {
		goto aZ
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if cr == 0 {
		goto x
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	eR = (0-eQ)&7 + eQ
	eS = eR + cp
	px = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if base.B2i32(uint32(px) < uint32(eS))|base.B2i32(uint32(eS) < uint32(eQ)) != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = eS
	if eR != 0 {
		y = eR
		goto y
	}
x:
	m.StepsLeft = b - 1
	py = Fn2611(m, cq, cp)
	a = m.M
	b = m.StepsLeft
	eT = py
a0:
	if eT != 0 {
		y = eT
		goto y
	}
	pz = *(*int32)(unsafe.Add(a, uint32(iN)))
	pA = 1
	*(*uint8)(unsafe.Add(a, uint32(pz)+73)) = uint8(pA)
	y = 0
y:
	if y == 0 {
		goto a1
	}
	pB = 1075
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(pB)
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = iL
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	pD = pC & 248
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(pD)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = base.I64_extend_i32_u(iM)<<32 | iP
	d = y
	goto a
m:
	iL = 0
	iM = fx + 1
	goto w
a2:
	switch da - 94 {
	case 0:
		goto m
	default:
	case 7:
		goto a3
	}
	co = 0
	iK = 1
	m.StepsLeft = b - 1
	eP = Fn2839(m, l0, l1, iK, iK, co, co)
	a = m.M
	b = m.StepsLeft
	if eP == co {
		d = co
		goto a
	}
	pu = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	iL = eP
	iM = pu
	goto w
g:
	iB = l0 + 920
	cj = *(*int32)(unsafe.Add(a, uint32(iB)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(cj)+32))
	if uint32(o5) <= 27 {
		goto a4
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if ck == 0 {
		goto z
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	eF = (0-eE)&7 + eE
	eG = eF + 28
	o7 = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if base.B2i32(uint32(o7) < uint32(eG))|base.B2i32(uint32(eG) < uint32(eE)) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = eG
	if eF != 0 {
		N = eF
		goto A
	}
z:
	m.StepsLeft = b - 1
	o8 = Fn2611(m, cj, 28)
	a = m.M
	b = m.StepsLeft
	eH = o8
a5:
	if eH != 0 {
		N = eH
		goto A
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(iB)))
	pa = 1
	*(*uint8)(unsafe.Add(a, uint32(o9)+73)) = uint8(pa)
	eI = 0
a6:
	if eI == 0 {
		d = eo
		goto a
	}
	eJ = 0
	m.StepsLeft = b - 1
	pf = Fn2868(m, l0, eI, base.I32_wrap_i64(iS), l1, l2, eJ, 2, eJ, ci, eJ)
	a = m.M
	b = m.StepsLeft
	d = pf
	goto a
a7:
	o3 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	iA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = o3 + iA
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (o4 - iA) & 3
	ci = 0
	goto g
B:
	d = 0
	goto a
C:
	m.StepsLeft = b - 1
	Fn11139(m, e, c+40, 324, 948)
	a = m.M
	b = m.StepsLeft
	em = *(*int32)(unsafe.Add(a, uint32(hR)))
	oo = *(*int32)(unsafe.Add(a, uint32(em)+68))
	if uint32(b5) < uint32(oo) {
		goto a8
	}
a9:
	eo = 0
	hV = c + 207
	aK = e - 948
	hW = *(*int32)(unsafe.Add(a, uint32(aK)+756))
	if hW != 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	ov = Fn3351(m, e, hV, 1)
	a = m.M
	b = m.StepsLeft
	hY = ov
bb:
	if hY == 0 {
		d = eo
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	h0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (hZ - h0) & 3
	iS = *(*int64)(unsafe.Add(a, uint32(an+hZ<<5)))
	ow = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ow + h0
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = iS
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(c)+207)))
	if ox != 57 {
		ci = 0
		goto g
	}
	oy = m.G0
	eq = oy - 16
	m.G0 = eq
	L = e - 948
	h1 = *(*int32)(unsafe.Add(a, uint32(L)+756))
	if h1 != 0 {
		goto bc
	}
	h4 = eq + 15
	m.StepsLeft = b - 1
	oA = Fn3351(m, e, h4, 1)
	a = m.M
	b = m.StepsLeft
	if oA == 0 {
		goto D
	}
	h5 = h4
bd:
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	if oB == 57 {
		goto D
	}
	oC = *(*int32)(unsafe.Add(a, uint32(L)+756))
	h6 = 1
	*(*int32)(unsafe.Add(a, uint32(L)+756)) = oC + h6
	oD = *(*int32)(unsafe.Add(a, uint32(L)+752))
	*(*int32)(unsafe.Add(a, uint32(L)+752)) = (oD - h6) & 3
D:
	m.G0 = eq + 16
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	h7 = j + oE<<5
	oF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if oF == 0 {
		goto E
	}
	h8 = c + 208
	er = l0 + 88
	h9 = *(*int32)(unsafe.Add(a, uint32(h7)+8))
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	ia = 0
	oH = *(*int32)(unsafe.Add(a, uint32(er)+528))
	b6 = oG - oH
	ib = b6 + 1
	es = *(*int32)(unsafe.Add(a, uint32(er)+8))
	if uint32(ib) < uint32(es) {
		goto be
	}
	ie = ia
	ig = ia
bf:
	*(*uint8)(unsafe.Add(a, uint32(h8)+1)) = uint8(ig)
	*(*uint8)(unsafe.Add(a, uint32(h8))) = uint8(ie)
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+209)))
	if oK == 0 {
		goto bg
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	if oL == 0 {
		goto E
	}
	oM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(j+(oM+1)&3<<5))))
	ch = oN
bh:
	ix = 1
	iy = 255
	if base.B2i32(ch&iy == 17)|base.B2i32(uint32((ch-56)&iy) < 16) != 0 {
		ci = ix
		goto g
	}
	iz = ch - 15
	if base.B2i32(64 <= uint32(iz&255))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(-288230376151711743))>>(uint(base.I64_extend_i32_u(iz))%64)))&1 == 0) != 0 {
		goto a7
	}
	ci = ix
	goto g
F:
	hx = c + 11
	aJ = e - 948
	hy = *(*int32)(unsafe.Add(a, uint32(aJ)+756))
	if hy != 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	nD = Fn3351(m, e, hx, 1)
	a = m.M
	b = m.StepsLeft
bj:
	hB = 0
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	switch nE - 110 {
	case 0:
		ec = hB
		b1 = 1148
		ed = 1
		goto n
	case 1:
		goto bk
	case 2:
		goto bl
	case 3:
		goto bm
	case 4:
		goto bn
	case 5:
		goto bo
	case 6:
		goto bp
	case 7:
		goto bq
	case 8:
		goto br
	case 9:
		goto bs
	case 10:
		goto bt
	case 11:
		goto bu
	case 12:
		goto bv
	case 13:
		goto bw
	case 14:
		goto bx
	case 15:
		goto by
	default:
	}
	if l4 == 0 {
		goto bz
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if nJ != 1 {
		goto G
	}
	nK = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if nK == 1 {
		goto G
	}
	p4 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l4)+20)) = p4
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = 1
G:
	nL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if nL != 1 {
		goto o
	}
	nM = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if nM == 1 {
		goto o
	}
	p5 = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = p5
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 1
o:
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = nN + hD
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (nO - hD) & 3
	d = J
	goto a
bA:
	nz = m.G0
	b0 = nz - 16
	m.G0 = b0
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = e9
	*(*int32)(unsafe.Add(a, uint32(b0))) = cz
	m.StepsLeft = b - 1
	nA = Fn10873(m, 8584077, b0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = nA
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if i3 != 0 {
		goto bB
	}
	cy = 0
	e2 = c + 40
	m.StepsLeft = b - 1
	i5 = Fn3351(m, e, e2, cy)
	a = m.M
	b = m.StepsLeft
	if i5 == cy {
		d = cy
		goto a
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	e3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = i6 + e3
	i7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (i7 - e3) & 3
	e4 = e2
bC:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+i8)+785)))
	if i9 == 1 {
		goto bD
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+206)))
	cJ = jJ
	goto aO
bB:
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	e4 = l0 + (i4+1)&3<<5 + 624
	goto bC
bD:
	e5 = l0 + 624
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	e7 = e6 << 5
	aU = e5 + e7
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if uint32((aV-17)&255) <= 1 {
		goto bE
	}
	fc = 255
	fd = (aV&fc - 25) & fc
	if uint32(fd) <= 81 {
		goto bF
	}
	fe = 0
bG:
	ff = e7
	fg = aV
	ag = fe
bH:
	cB = 0
	ji = *(*int32)(unsafe.Add(a, uint32(ff+an)))
	m.StepsLeft = b - 1
	jj = Fn2679(m, l0, ag, ji, l2, fg&255)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(jj == cB)|base.B2i32(ag == cB) != 0 {
		d = cB
		goto a
	}
	jk = m.G0
	z = jk - 32
	m.G0 = z
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	pF = *(*int64)(unsafe.Add(a, uint32(l0+jl<<5+628)))
	if ag == 536870925 {
		goto bI
	}
bJ:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	jn = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	if uint32(jn) <= 23 {
		goto bK
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if aY == 0 {
		goto H
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	cD = (0-cC)&7 + cC
	cE = cD + 24
	jp = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if base.B2i32(uint32(jp) < uint32(cE))|base.B2i32(uint32(cE) < uint32(cC)) != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = cE
	if cD != 0 {
		A = cD
		goto I
	}
H:
	m.StepsLeft = b - 1
	jq = Fn2611(m, aX, 24)
	a = m.M
	b = m.StepsLeft
	cF = jq
bL:
	if cF != 0 {
		A = cF
		goto I
	}
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	js = 1
	*(*uint8)(unsafe.Add(a, uint32(jr)+73)) = uint8(js)
	cI = 0
J:
	m.G0 = z + 32
	d = cI
	goto a
bE:
	ja = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if aW&-268435456 == 268435456 {
		goto bM
	}
	cA = aW & -268238848
	if cA != 537001984 {
		goto bN
	}
	ap = 2
h:
	if ap != jb-ja {
		goto bO
	}
	fa = aV
bP:
	fb = e6 << 5
	jg = *(*int32)(unsafe.Add(a, uint32(e5+fb)+16))
	ff = fb
	fg = fa
	ag = jg
	goto bH
bM:
	cz = aW & 268435455
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+276))
	if uint32(e9) <= uint32(cz) {
		goto bA
	}
	jc = *(*int32)(unsafe.Add(a, uint32(e8)+272))
	jd = *(*int32)(unsafe.Add(a, uint32(jc+cz<<2)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	ap = je
	goto h
bQ:
	ap = 3
	goto h
bN:
	if cA == 536936448 {
		ap = 1
		goto h
	}
	if cA != 536870912 {
		goto bQ
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aW&65535*12)+uint32(_consts[5])))
	ap = jf
	goto h
bO:
	fa = 126
	goto bP
bF:
	jh = *(*int32)(unsafe.Add(a, uint32(fd<<2)+uint32(_consts[6])))
	fe = jh
	goto bG
bI:
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jm = *(*int32)(unsafe.Add(a, uint32(fh)+168))
	*(*int32)(unsafe.Add(a, uint32(fh)+168)) = jm + 1
	goto bJ
I:
	jt = 1030
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(jt)
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+20)) = uint8(cG)
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cG
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = pF
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	jv = ju & 248
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(jv)
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = cG
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = 0
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if jw != 0 {
		goto K
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	jx = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(jx)+4)))
	if jy&7 != 0 {
		goto L
	}
	jz = *(*int32)(unsafe.Add(a, uint32(aZ)+96))
	if fi != jz {
		goto L
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+460))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+32))
	if jC == 0 {
		goto K
	}
L:
	jD = *(*int32)(unsafe.Add(a, uint32(fi)+24))
	jE = *(*int32)(unsafe.Add(a, uint32(aZ)+160))
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jH = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = jH
	pG = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z))) = pG
	cH = 0
	m.StepsLeft = b - 1
	jI = Fn3150(m, jG, jF, ag, cH, jE, jD, z)
	a = m.M
	b = m.StepsLeft
	if jI == cH {
		cI = cH
		goto J
	}
K:
	cI = A
	goto J
bK:
	m.StepsLeft = b - 1
	jo = Fn2612(m, aX, 24)
	a = m.M
	b = m.StepsLeft
	cF = jo
	goto bL
aS:
	cR = 0
	fm = c + 40
	m.StepsLeft = b - 1
	j5 = Fn3351(m, e, fm, cR)
	a = m.M
	b = m.StepsLeft
	if j5 == cR {
		d = cR
		goto a
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fn = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = j6 + fn
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (j7 - fn) & 3
	fo = fm
	goto aT
bR:
	jU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cM = l0 + jU<<5
	jV = *(*int32)(unsafe.Add(a, uint32(cM)+648))
	qa = *(*float64)(unsafe.Add(a, uint32(cM)+640))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	jW = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	if uint32(jW) <= 31 {
		goto bS
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if a1 == 0 {
		goto M
	}
	cN = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	cO = (0-cN)&7 + cN
	cP = cO + 32
	jY = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if base.B2i32(uint32(jY) < uint32(cP))|base.B2i32(uint32(cP) < uint32(cN)) != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = cP
	if cO != 0 {
		B = cO
		goto N
	}
M:
	m.StepsLeft = b - 1
	jZ = Fn2611(m, a0, 32)
	a = m.M
	b = m.StepsLeft
	cQ = jZ
bT:
	if cQ != 0 {
		B = cQ
		goto N
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	j1 = 1
	*(*uint8)(unsafe.Add(a, uint32(j0)+73)) = uint8(j1)
	d = 0
	goto a
aP:
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if jK != 0 {
		goto bU
	}
	cK = 0
	fj = c + 40
	m.StepsLeft = b - 1
	jM = Fn3351(m, e, fj, cK)
	a = m.M
	b = m.StepsLeft
	if jM == cK {
		d = cK
		goto a
	}
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jN + fk
	jO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jO - fk) & 3
	fl = fj
bV:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+jP)+785)))
	if jQ != 0 {
		goto bR
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+206)))
	cL = jR
	goto aQ
bU:
	jL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fl = l0 + (jL+1)&3<<5 + 624
	goto bV
N:
	j2 = 1034
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(j2)
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	j4 = j3 & 248
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(j4)
	pH = *(*int64)(unsafe.Add(a, uint32(cM+624)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = jV
	*(*float64)(unsafe.Add(a, uint32(B)+16)) = qa
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = pH
	d = B
	goto a
bS:
	m.StepsLeft = b - 1
	jX = Fn2612(m, a0, 32)
	a = m.M
	b = m.StepsLeft
	cQ = jX
	goto bT
aU:
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fp = ka << 5
	pI = *(*int64)(unsafe.Add(a, uint32(an+fp)))
	kb = *(*int32)(unsafe.Add(a, uint32(l0+fp+640)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	kc = *(*int32)(unsafe.Add(a, uint32(a2)+32))
	if uint32(kc) <= 23 {
		goto bW
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if a3 == 0 {
		goto O
	}
	cS = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	cT = (0-cS)&7 + cS
	cU = cT + 24
	ke = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if base.B2i32(uint32(ke) < uint32(cU))|base.B2i32(uint32(cU) < uint32(cS)) != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = cU
	if cT != 0 {
		C = cT
		goto P
	}
O:
	m.StepsLeft = b - 1
	kf = Fn2611(m, a2, 24)
	a = m.M
	b = m.StepsLeft
	cV = kf
bX:
	if cV != 0 {
		C = cV
		goto P
	}
	kg = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	kh = 1
	*(*uint8)(unsafe.Add(a, uint32(kg)+73)) = uint8(kh)
	d = 0
	goto a
P:
	ki = 1036
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(ki)
	fq = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+20)) = uint8(fq)
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = kb
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = fq
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = pI
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	kk = kj & 248
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(kk)
	d = C
	goto a
bW:
	m.StepsLeft = b - 1
	kd = Fn2612(m, a2, 24)
	a = m.M
	b = m.StepsLeft
	cV = kd
	goto bX
bY:
	nx = m.G0
	bZ = nx - 16
	m.G0 = bZ
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(bZ))) = a4
	m.StepsLeft = b - 1
	ny = Fn10873(m, 8584077, bZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = ny
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	hw = 0
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, hw, 1)
	a = m.M
	b = m.StepsLeft
	d = hw
	goto a
b0:
	d = 0
	goto a
b1:
	nv = m.G0
	bY = nv - 16
	m.G0 = bY
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(bY))) = bg
	m.StepsLeft = b - 1
	nw = Fn10873(m, 8584077, bY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = nw
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	hv = 0
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, hv, 1)
	a = m.M
	b = m.StepsLeft
	d = hv
	goto a
i:
	dq = l0 + 756
	k5 = *(*int32)(unsafe.Add(a, uint32(dq)))
	f5 = 1
	*(*int32)(unsafe.Add(a, uint32(dq))) = k5 + f5
	dr = l0 + 752
	k6 = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = (k6 - f5) & 3
	eV = 0
	*(*int64)(unsafe.Add(a, uint32(c)+172)) = eV
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = eV
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = eV
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k7
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+764))))
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(k8)
	k9 = *(*int32)(unsafe.Add(a, uint32(l0+760)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k9
	pJ = *(*int64)(unsafe.Add(a, uint32(l0+768)))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = pJ
	ah = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ah
	j = l0 + 624
	bs = *(*int32)(unsafe.Add(a, uint32(dr)))
	bt = j + bs<<5
	pK = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(bt)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(bt)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = pN
	if ah != 0 {
		goto b3
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(lb)+68))
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dx
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dx
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	dy = l0 + 12
	if aD == dx {
		gO = dw
		gP = dy
		goto Q
	}
	gh = c + 240
	m.StepsLeft = b - 1
	lc = Fn3351(m, e, gh, 1)
	a = m.M
	b = m.StepsLeft
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if lc == 0 {
		bz = gi
		dC = dw
		dD = dy
		goto R
	}
	dz = gi
	gj = gh
	dA = dw
	dB = dy
b4:
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	if ld == 57 {
		bz = dz
		dC = dA
		dD = dB
		goto R
	}
	gk = 1
	gl = dz + gk
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gl
	le = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (le - gk) & 3
	bz = gl
	dC = dA
	dD = dB
R:
	if bz != 0 {
		goto b5
	}
	gp = 0
	m.StepsLeft = b - 1
	lh = Fn3351(m, e, c+240, gp)
	a = m.M
	b = m.StepsLeft
	if lh == gp {
		goto j
	}
b6:
	li = m.G0
	ai = li - 32
	m.G0 = ai
	gq = l0 + 624
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gs = gr << 5
	bA = gq + gs
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if uint32((bB-17)&255) <= 1 {
		goto b7
	}
	m.StepsLeft = b - 1
	lq = Fn3364(m, bB&255)
	a = m.M
	b = m.StepsLeft
	gx = bB
	gy = gs
	aF = lq
b8:
	dG = *(*int32)(unsafe.Add(a, uint32(l0+gy+628)))
	lr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gz = *(*int32)(unsafe.Add(a, uint32(lr)+8))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+5)))
	if ls&1 == 0 {
		goto b9
	}
ca:
	if aF == 536871040 {
		goto cb
	}
	if aF != 536870925 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 8432773
	m.StepsLeft = b - 1
	lu = Fn2688(m, l0, dG, 171, ai)
	a = m.M
	b = m.StepsLeft
	if lu == 0 {
		goto p
	}
	bD = 536870925
q:
	m.G0 = ai + 32
	if bD == 0 {
		goto j
	}
	lx = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if lx != 0 {
		goto cc
	}
	m.StepsLeft = b - 1
	lz = Fn3351(m, e, c+11, 1)
	a = m.M
	b = m.StepsLeft
	if lz == 0 {
		goto j
	}
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	gB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lA + gB
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (lB - gB) & 3
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	gC = lC
cd:
	if gC&255 == 109 {
		b5 = dC
		hR = dD
		goto C
	}
	lD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lD + dH
	lE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (lE - dH) & 3
	gD = l0 + 624
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gF = gE << 5
	bE = gD + gF
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if uint32((bF-17)&255) <= uint32(dH) {
		goto ce
	}
	m.StepsLeft = b - 1
	lM = Fn3364(m, bF&255)
	a = m.M
	b = m.StepsLeft
	gK = bF
	gL = gF
	dK = lM
cf:
	lN = *(*int32)(unsafe.Add(a, uint32(l0+gL+628)))
	m.StepsLeft = b - 1
	lO = Fn2679(m, l0, dK, lN, l2, gK&255)
	a = m.M
	b = m.StepsLeft
	if lO != 0 {
		goto cg
	}
	aH = 0
ch:
	if aH == 0 {
		goto j
	}
	lP = m.G0
	D = lP - 32
	m.G0 = D
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	p0 = *(*int64)(unsafe.Add(a, uint32(l0+lQ<<5+628)))
	if aH == 536870925 {
		goto ci
	}
cj:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	lS = *(*int32)(unsafe.Add(a, uint32(bH)+32))
	if uint32(lS) <= 23 {
		goto ck
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if bI == 0 {
		goto T
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	dM = (0-dL)&7 + dL
	dN = dM + 24
	lU = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if base.B2i32(uint32(lU) < uint32(dN))|base.B2i32(uint32(dN) < uint32(dL)) != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = dN
	if dM != 0 {
		E = dM
		goto U
	}
T:
	m.StepsLeft = b - 1
	lV = Fn2611(m, bH, 24)
	a = m.M
	b = m.StepsLeft
	dO = lV
cl:
	if dO != 0 {
		E = dO
		goto U
	}
	lW = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	lX = 1
	*(*uint8)(unsafe.Add(a, uint32(lW)+73)) = uint8(lX)
	bK = 0
V:
	m.G0 = D + 32
	if bK != 0 {
		J = bK
		goto F
	}
j:
	d = 0
	goto a
aV:
	if fs != 14 {
		aD = cs
		goto i
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	km = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	kn = *(*int32)(unsafe.Add(a, uint32(km)+4))
	fu = 32772
	if kn&fu != fu {
		aD = cs
		goto i
	}
	fv = l0 + 752
	ko = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = 5
	iO = *(*int64)(unsafe.Add(a, uint32(an+ko<<(uint(fw)%32))))
	fx = base.I32_wrap_i64(iO)
	*(*int32)(unsafe.Add(a, uint32(ft)+152)) = fx
	aq = l0 + 624
	cW = *(*int32)(unsafe.Add(a, uint32(fv)))
	fy = aq + cW<<(uint(fw)%32)
	iP = iO & 4294967295
	fz = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if fz != 0 {
		goto cm
	}
	m.StepsLeft = b - 1
	kv = Fn3351(m, e, c+40, 1)
	a = m.M
	b = m.StepsLeft
	if kv == 0 {
		goto b0
	}
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	kx = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	ky = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	O = kx
	fD = kw + 1
	cZ = ky
cn:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fD
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (cZ - 1) & 3
	k = l0 + 88
	T = *(*int32)(unsafe.Add(a, uint32(k)+532))
	q = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(T) < uint32(q) {
		goto co
	}
	m.StepsLeft = b - 1
	Fn10874(m, T, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	da = fN & 255
	if base.B2i32(16 < uint32(da))|base.B2i32(int32(1)<<(uint(da)%32)&86063 == 0) != 0 {
		goto a2
	}
	goto m
cm:
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	a4 = kp - kq
	fA = a4 + 1
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(cX) <= uint32(fA) {
		goto bZ
	}
	if uint32(cX) <= uint32(a4) {
		goto bY
	}
	cY = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	kr = *(*int32)(unsafe.Add(a, uint32(fB+a4<<2)))
	if uint32(cY) < uint32(kr) {
		goto cp
	}
	ks = *(*int32)(unsafe.Add(a, uint32(fB+fA<<2)))
	if !(uint32(ks) <= uint32(cY)) {
		kt = int32(*(*uint8)(unsafe.Add(a, uint32(aq+(cW+1)&3<<5))))
		fN = kt
		goto W
	}
cp:
	fC = (cW + 1) & 3
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(aq+fC<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(ku)
	O = cY
	fD = fz
	cZ = fC
	goto cn
X:
	fI = aq + cZ<<5
	U = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	V = *(*int32)(unsafe.Add(a, uint32(k)+532))
	r = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(V) < uint32(r) {
		goto cq
	}
	m.StepsLeft = b - 1
	Fn10874(m, V, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	m.StepsLeft = b - 1
	Fn10874(m, a8, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	m.StepsLeft = b - 1
	Fn10874(m, a5, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	m.StepsLeft = b - 1
	Fn10874(m, at, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	m.StepsLeft = b - 1
	Fn10874(m, as, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
co:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(ar+T<<2)))
	if uint32(kz) <= uint32(O) {
		goto cv
	}
	a6 = 0
cw:
	fE = q - 2
	if uint32(fE) <= uint32(a6) {
		goto cx
	}
	a7 = a6
	c0 = fE
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = 1
	fG = int32(uint32(c0-a7)>>(uint(fF)%32)) + a7
	a8 = fG + fF
	if uint32(q) <= uint32(a8) {
		goto cr
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ar+a8<<2)))
	kD = base.B2i32(uint32(O) < uint32(c1))
	if uint32(O) < uint32(c1) {
		goto cz
	}
	c2 = c0
cA:
	if uint32(O) < uint32(c1) {
		goto cB
	}
	a9 = a8
cC:
	if uint32(a9) < uint32(c2) {
		a7 = a9
		c0 = c2
		goto cy
	}
	c3 = a9
cD:
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = c3
	c4 = c3
Y:
	fH = c4
	goto X
cv:
	as = T + 1
	if uint32(q) <= uint32(as) {
		goto cu
	}
	kA = *(*int32)(unsafe.Add(a, uint32(ar+as<<2)))
	if uint32(O) < uint32(kA) {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = as
	at = T + 2
	if uint32(q) <= uint32(at) {
		goto ct
	}
	kB = *(*int32)(unsafe.Add(a, uint32(ar+at<<2)))
	if uint32(O) < uint32(kB) {
		c4 = as
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = at
	a5 = T + 3
	if uint32(q) <= uint32(a5) {
		goto cs
	}
	kC = *(*int32)(unsafe.Add(a, uint32(ar+a5<<2)))
	if uint32(O) < uint32(kC) {
		c4 = at
		goto Y
	}
	a6 = a5
	goto cw
cE:
	fH = T
	goto X
cx:
	c3 = a6
	goto cD
cz:
	c2 = fG
	goto cA
cB:
	a9 = a7
	goto cC
Z:
	if fH != fM {
		goto m
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	fN = kJ
	goto W
cF:
	m.StepsLeft = b - 1
	Fn10874(m, bd, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	m.StepsLeft = b - 1
	Fn10874(m, ba, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	m.StepsLeft = b - 1
	Fn10874(m, aw, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	m.StepsLeft = b - 1
	Fn10874(m, av, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(au+V<<2)))
	if uint32(kE) <= uint32(U) {
		goto cJ
	}
	bb = 0
cK:
	fJ = r - 2
	if uint32(fJ) <= uint32(bb) {
		goto cL
	}
	bc = bb
	c5 = fJ
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = 1
	fL = int32(uint32(c5-bc)>>(uint(fK)%32)) + bc
	bd = fL + fK
	if uint32(r) <= uint32(bd) {
		goto cF
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(au+bd<<2)))
	kI = base.B2i32(uint32(U) < uint32(c6))
	if uint32(U) < uint32(c6) {
		goto cN
	}
	c7 = c5
cO:
	if uint32(U) < uint32(c6) {
		goto cP
	}
	be = bd
cQ:
	if uint32(be) < uint32(c7) {
		bc = be
		c5 = c7
		goto cM
	}
	c8 = be
cR:
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = c8
	c9 = c8
aa:
	fM = c9
	goto Z
cJ:
	av = V + 1
	if uint32(r) <= uint32(av) {
		goto cI
	}
	kF = *(*int32)(unsafe.Add(a, uint32(au+av<<2)))
	if uint32(U) < uint32(kF) {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = av
	aw = V + 2
	if uint32(r) <= uint32(aw) {
		goto cH
	}
	kG = *(*int32)(unsafe.Add(a, uint32(au+aw<<2)))
	if uint32(U) < uint32(kG) {
		c9 = av
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = aw
	ba = V + 3
	if uint32(r) <= uint32(ba) {
		goto cG
	}
	kH = *(*int32)(unsafe.Add(a, uint32(au+ba<<2)))
	if uint32(U) < uint32(kH) {
		c9 = aw
		goto aa
	}
	bb = ba
	goto cK
cS:
	fM = V
	goto Z
cL:
	c8 = bb
	goto cR
cN:
	c7 = fL
	goto cO
cP:
	be = bc
	goto cQ
ab:
	f4 = 255
	if base.B2i32(br&f4 == 17)|base.B2i32(uint32((br-56)&f4) < 16) != 0 {
		aD = 1
		goto i
	}
	aD = base.B2i32(uint32((br-73)&255) < 6)
	goto i
aW:
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	bg = kK - kL
	fQ = bg + 1
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(dc) <= uint32(fQ) {
		goto b2
	}
	if uint32(dc) <= uint32(bg) {
		goto b1
	}
	dd = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	kM = *(*int32)(unsafe.Add(a, uint32(fR+bg<<2)))
	if uint32(dd) < uint32(kM) {
		goto cT
	}
	kN = *(*int32)(unsafe.Add(a, uint32(fR+fQ<<2)))
	if !(uint32(kN) <= uint32(dd)) {
		kO = int32(*(*uint8)(unsafe.Add(a, uint32(bf+(db+1)&3<<5))))
		br = kO
		goto ab
	}
cT:
	fS = (db + 1) & 3
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(bf+fS<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(kP)
	fT = fP
	df = fS
	P = dd
	goto aX
ac:
	fY = bf + df<<5
	X = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+532))
	t = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(Y) < uint32(t) {
		goto cU
	}
	m.StepsLeft = b - 1
	Fn10874(m, Y, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	m.StepsLeft = b - 1
	Fn10874(m, bk, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	m.StepsLeft = b - 1
	Fn10874(m, bh, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	m.StepsLeft = b - 1
	Fn10874(m, az, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	m.StepsLeft = b - 1
	Fn10874(m, ay, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(ax+W<<2)))
	if uint32(kU) <= uint32(P) {
		goto cZ
	}
	bi = 0
c0:
	fU = s - 2
	if uint32(fU) <= uint32(bi) {
		goto c1
	}
	bj = bi
	dg = fU
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = 1
	fW = int32(uint32(dg-bj)>>(uint(fV)%32)) + bj
	bk = fW + fV
	if uint32(s) <= uint32(bk) {
		goto cV
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ax+bk<<2)))
	kY = base.B2i32(uint32(P) < uint32(dh))
	if uint32(P) < uint32(dh) {
		goto c3
	}
	di = dg
c4:
	if uint32(P) < uint32(dh) {
		goto c5
	}
	bl = bk
c6:
	if uint32(bl) < uint32(di) {
		bj = bl
		dg = di
		goto c2
	}
	dj = bl
c7:
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = dj
	dk = dj
ad:
	fX = dk
	goto ac
cZ:
	ay = W + 1
	if uint32(s) <= uint32(ay) {
		goto cY
	}
	kV = *(*int32)(unsafe.Add(a, uint32(ax+ay<<2)))
	if uint32(P) < uint32(kV) {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = ay
	az = W + 2
	if uint32(s) <= uint32(az) {
		goto cX
	}
	kW = *(*int32)(unsafe.Add(a, uint32(ax+az<<2)))
	if uint32(P) < uint32(kW) {
		dk = ay
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = az
	bh = W + 3
	if uint32(s) <= uint32(bh) {
		goto cW
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ax+bh<<2)))
	if uint32(P) < uint32(kX) {
		dk = az
		goto ad
	}
	bi = bh
	goto c0
c8:
	fX = W
	goto ac
c1:
	dj = bi
	goto c7
c3:
	di = fW
	goto c4
c5:
	bl = bj
	goto c6
ae:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	if f2 != fX {
		goto c9
	}
	f3 = k4
da:
	br = f3
	goto ab
db:
	m.StepsLeft = b - 1
	Fn10874(m, bp, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	m.StepsLeft = b - 1
	Fn10874(m, bm, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	m.StepsLeft = b - 1
	Fn10874(m, aC, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
de:
	m.StepsLeft = b - 1
	Fn10874(m, aB, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(aA+Y<<2)))
	if uint32(kZ) <= uint32(X) {
		goto df
	}
	bn = 0
dg:
	fZ = t - 2
	if uint32(fZ) <= uint32(bn) {
		goto dh
	}
	bo = bn
	dl = fZ
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = 1
	f1 = int32(uint32(dl-bo)>>(uint(f0)%32)) + bo
	bp = f1 + f0
	if uint32(t) <= uint32(bp) {
		goto db
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aA+bp<<2)))
	k3 = base.B2i32(uint32(X) < uint32(dm))
	if uint32(X) < uint32(dm) {
		goto dj
	}
	dn = dl
dk:
	if uint32(X) < uint32(dm) {
		goto dl
	}
	bq = bp
dm:
	if uint32(bq) < uint32(dn) {
		bo = bq
		dl = dn
		goto di
	}
	do = bq
dn:
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = do
	dp = do
af:
	f2 = dp
	goto ae
df:
	aB = Y + 1
	if uint32(t) <= uint32(aB) {
		goto de
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(aA+aB<<2)))
	if uint32(X) < uint32(k0) {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = aB
	aC = Y + 2
	if uint32(t) <= uint32(aC) {
		goto dd
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(aA+aC<<2)))
	if uint32(X) < uint32(k1) {
		dp = aB
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = aC
	bm = Y + 3
	if uint32(t) <= uint32(bm) {
		goto dc
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(aA+bm<<2)))
	if uint32(X) < uint32(k2) {
		dp = aC
		goto af
	}
	bn = bm
	goto dg
do:
	f2 = Y
	goto ae
dh:
	do = bn
	goto dn
dj:
	dn = f1
	goto dk
dl:
	bq = bo
	goto dm
c9:
	f3 = 1
	goto da
Q:
	gQ = c + 12
	m.StepsLeft = b - 1
	gR = Fn2892(m, l0, l2, l3, gQ, l5, 1)
	a = m.M
	b = m.StepsLeft
	if gR == 0 {
		goto f
	}
	aj = l0 + 920
	aa = gQ
	F = 0
	ab = gR
	G = 2
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if gS != 0 {
		goto dq
	}
	gW = 0
	m.StepsLeft = b - 1
	ml = Fn3351(m, e, c+207, gW)
	a = m.M
	b = m.StepsLeft
	if ml == gW {
		goto f
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+207)))
	aI = mm
dr:
	mn = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if mn == 1032 {
		goto ds
	}
	if aI&255 == 94 {
		goto dt
	}
	if 25 < uint32((aI-79)&255) {
		goto ag
	}
	dR = aI
ah:
	if aa == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = 0
	mo = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if mo != 1 {
		goto ai
	}
	mp = *(*int32)(unsafe.Add(a, uint32(aa)))
	mq = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	mr = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	gX = 0
	m.StepsLeft = b - 1
	Fn2623(m, mp, mq, mr, gX)
	a = m.M
	b = m.StepsLeft
	d = gX
	goto a
b3:
	f6 = 0
	if ah != 1 {
		goto du
	}
	du = f6
dv:
	gb = 5
	bx = c + 104 + du<<(uint(gb)%32)
	by = j + (du+bs+1)&3<<(uint(gb)%32)
	pW = *(*int64)(unsafe.Add(a, uint32(by)+24))
	*(*int64)(unsafe.Add(a, uint32(bx)+24)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(by)+16))
	*(*int64)(unsafe.Add(a, uint32(bx)+16)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(by)+8))
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(bx))) = pZ
dw:
	la = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(la)+68))
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dv
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dv
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	gd = l0 + 12
	if aD == dv {
		gO = gc
		gP = gd
		goto Q
	}
	ge = 1
	gf = ah - ge
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gf
	gg = (bs + ge) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gg
	dz = gf
	gj = j + gg<<5
	dA = gc
	dB = gd
	goto b4
du:
	Z = c + 136
	ds = f6
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = Z - 32
	f7 = ds + bs
	f8 = 3
	f9 = 5
	bv = j + (f7+1)&f8<<(uint(f9)%32)
	pO = *(*int64)(unsafe.Add(a, uint32(bv)+24))
	*(*int64)(unsafe.Add(a, uint32(bu)+24)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(bv)+16))
	*(*int64)(unsafe.Add(a, uint32(bu)+16)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(bu))) = pR
	ga = 2
	bw = j + (f7+ga)&f8<<(uint(f9)%32)
	pS = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(bw)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(bw)+24))
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = pV
	dt = ds + ga
	if ah&-2 != dt {
		Z = Z - -64
		ds = dt
		goto dx
	}
	if ah&1 == 0 {
		goto dw
	}
	du = dt
	goto dv
b5:
	gm = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bz - gm
	lf = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gn = (lf + gm) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gn
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(j+gn<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(lg)
	goto b6
dy:
	m.StepsLeft = b - 1
	Fn10874(m, dE, gu)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	lj = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	if bC&-268435456 == 268435456 {
		goto dz
	}
	dF = bC & -268238848
	if dF != 537001984 {
		goto dA
	}
	aE = 2
k:
	if aE != lk-lj {
		goto dB
	}
	gv = bB
dC:
	gw = gr << 5
	lp = *(*int32)(unsafe.Add(a, uint32(gq+gw)+16))
	gx = gv
	gy = gw
	aF = lp
	goto b8
dz:
	dE = bC & 268435455
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+276))
	if uint32(gu) <= uint32(dE) {
		goto dy
	}
	ll = *(*int32)(unsafe.Add(a, uint32(gt)+272))
	lm = *(*int32)(unsafe.Add(a, uint32(ll+dE<<2)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+4))
	aE = ln
	goto k
dD:
	aE = 3
	goto k
dA:
	if dF == 536936448 {
		aE = 1
		goto k
	}
	if dF != 536870912 {
		goto dD
	}
	lo = *(*int32)(unsafe.Add(a, uint32(bC&65535*12)+uint32(_consts[5])))
	aE = lo
	goto k
dB:
	gv = 126
	goto dC
p:
	bD = 0
	goto q
cb:
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = 8482065
	m.StepsLeft = b - 1
	lw = Fn2688(m, l0, dG, 171, ai+16)
	a = m.M
	b = m.StepsLeft
	if lw != 0 {
		bD = 536871040
		goto q
	}
	goto p
S:
	m.StepsLeft = b - 1
	lv = Fn2679(m, l0, aF, dG, l2, gx&255)
	a = m.M
	b = m.StepsLeft
	if lv == 0 {
		goto p
	}
	bD = aF
	goto q
b9:
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(gz)+33)))
	if lt&64 == 0 {
		goto S
	}
	goto ca
cc:
	ly = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(j+(ly+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(gA)
	gC = gA
	goto cd
dE:
	m.StepsLeft = b - 1
	Fn10874(m, dI, gH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	lF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if bG&-268435456 == 268435456 {
		goto dF
	}
	dJ = bG & -268238848
	if dJ != 537001984 {
		goto dG
	}
	aG = 2
l:
	if aG != lG-lF {
		goto dH
	}
	gI = bF
dI:
	gJ = gE << 5
	lL = *(*int32)(unsafe.Add(a, uint32(gD+gJ)+16))
	gK = gI
	gL = gJ
	dK = lL
	goto cf
dF:
	dI = bG & 268435455
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+276))
	if uint32(gH) <= uint32(dI) {
		goto dE
	}
	lH = *(*int32)(unsafe.Add(a, uint32(gG)+272))
	lI = *(*int32)(unsafe.Add(a, uint32(lH+dI<<2)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+4))
	aG = lJ
	goto l
dJ:
	aG = 3
	goto l
dG:
	if dJ == 536936448 {
		aG = 1
		goto l
	}
	if dJ != 536870912 {
		goto dJ
	}
	lK = *(*int32)(unsafe.Add(a, uint32(bG&65535*12)+uint32(_consts[5])))
	aG = lK
	goto l
dH:
	gI = 126
	goto dI
cg:
	aH = dK
	goto ch
ci:
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lR = *(*int32)(unsafe.Add(a, uint32(gM)+168))
	*(*int32)(unsafe.Add(a, uint32(gM)+168)) = lR + 1
	goto cj
U:
	lY = 1030
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(lY)
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+20)) = uint8(dP)
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = dP
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = p0
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	l6 = lZ & 248
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(l6)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = dP
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = 0
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if l7 != 0 {
		goto aj
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gN = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	l8 = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+4)))
	if l9&7 != 0 {
		goto ak
	}
	ma = *(*int32)(unsafe.Add(a, uint32(bJ)+96))
	if gN != ma {
		goto ak
	}
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+460))
	md = *(*int32)(unsafe.Add(a, uint32(mc)+32))
	if md == 0 {
		goto aj
	}
ak:
	me = *(*int32)(unsafe.Add(a, uint32(gN)+24))
	mf = *(*int32)(unsafe.Add(a, uint32(bJ)+160))
	mg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mi = *(*int32)(unsafe.Add(a, uint32(D)+24))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = mi
	p1 = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(D))) = p1
	dQ = 0
	m.StepsLeft = b - 1
	mj = Fn3150(m, mh, mg, aH, dQ, mf, me, D)
	a = m.M
	b = m.StepsLeft
	if mj == dQ {
		bK = dQ
		goto V
	}
aj:
	bK = E
	goto V
ck:
	m.StepsLeft = b - 1
	lT = Fn2612(m, bH, 24)
	a = m.M
	b = m.StepsLeft
	dO = lT
	goto cl
f:
	d = 0
	goto a
dq:
	gT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gS - gT
	mk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gU = (mk + gT) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gU
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(j+gU<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+207)) = uint8(gV)
	aI = gV
	goto dr
r:
	ho = 1
	hp = 2
	bT = c + 206 + F<<(uint(ho)%32)
	d6 = F + ho
	bU = c + 236 + F<<(uint(hp)%32)
	I = ab
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = d6 - 1
	if hq <= 0 {
		goto al
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	if al != 1164 {
		goto dL
	}
	hr = 0
dM:
	nd = *(*int32)(unsafe.Add(a, uint32(bS<<(uint(hp)%32))+uint32(_consts[7])))
	if hr < nd {
		goto al
	}
	i = *(*int32)(unsafe.Add(a, uint32(bU)))
	ne = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if ne != al {
		goto s
	}
	if al == 1147 {
		goto dN
	}
	if 25 < uint32((al-1122)&65535) {
		goto s
	}
dO:
	ng = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(nh))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = I + 12
	ni = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ni + 1
	nj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = nj
	bX = i
am:
	if bX != 0 {
		bT = bT - 2
		d6 = hq
		bU = bU - 4
		I = bX
		goto dK
	}
	goto f
d:
	bS = gY + 1043
	d5 = ak
	goto r
ag:
	mv = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+207)) = uint8(mv)
	g1 = 1
	dS = F<<(uint(g1)%32) + c + 206
	g2 = F + g1
	dT = F<<2 + c + 236
	u = ab
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = g2 - 1
	if 0 < g3 {
		goto dQ
	}
	dY = l0 + 756
	mN = *(*int32)(unsafe.Add(a, uint32(dY)))
	g5 = 1
	*(*int32)(unsafe.Add(a, uint32(dY))) = mN + g5
	mO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (mO - g5) & 3
	g6 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if g6 != 0 {
		goto dR
	}
	g9 = c + 240
	m.StepsLeft = b - 1
	mQ = Fn3351(m, e, g9, 2)
	a = m.M
	b = m.StepsLeft
	if mQ == 0 {
		goto B
	}
	ha = g9
dS:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(ha))))
	if mR != 4 {
		goto dT
	}
	H = 0
	m.StepsLeft = b - 1
	hd = Fn2839(m, l0, H, l2, 1, H, H)
	a = m.M
	b = m.StepsLeft
	if hd == H {
		d = H
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if he != 0 {
		goto dU
	}
	m.StepsLeft = b - 1
	mV = Fn3351(m, e, c+240, 2)
	a = m.M
	b = m.StepsLeft
	if mV == 0 {
		d = H
		goto a
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	hi = mW
dV:
	if hi&255 != 5 {
		goto dW
	}
	dZ = 0
	m.StepsLeft = b - 1
	d0 = Fn2839(m, l0, l1, l2, 1, dZ, dZ)
	a = m.M
	b = m.StepsLeft
	if d0 == dZ {
		d = H
		goto a
	}
	bP = 28
	bQ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	mX = *(*int32)(unsafe.Add(a, uint32(bQ)+32))
	if uint32(mX) < uint32(bP) {
		goto dX
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if bR == 0 {
		goto an
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	d2 = (0-d1)&7 + d1
	d3 = d2 + bP
	mZ = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if base.B2i32(uint32(mZ) < uint32(d3))|base.B2i32(uint32(d3) < uint32(d1)) != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = d3
	if d2 != 0 {
		n = d2
		goto ao
	}
an:
	m.StepsLeft = b - 1
	m0 = Fn2611(m, bQ, bP)
	a = m.M
	b = m.StepsLeft
	d4 = m0
dY:
	if d4 != 0 {
		n = d4
		goto ao
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	m2 = 1
	*(*uint8)(unsafe.Add(a, uint32(m1)+73)) = uint8(m2)
	n = 0
ao:
	if n == 0 {
		d = H
		goto a
	}
	p2 = int64(*(*uint32)(unsafe.Add(a, uint32(u)+4)))
	p3 = int64(*(*uint32)(unsafe.Add(a, uint32(d0)+8)))
	m3 = 1004
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(m3)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = d0
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = hd
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	m5 = m4 & 248
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(m5)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = p2 | p3<<32
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hj = m6
	hk = n
dZ:
	if hj != 0 {
		goto d0
	}
	m.StepsLeft = b - 1
	m8 = Fn3351(m, e, c+11, 1)
	a = m.M
	b = m.StepsLeft
	if m8 == 0 {
		goto d1
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hm = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = m9 + hm
	na = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (na - hm) & 3
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	hn = nb
d2:
	if hn&255 != 109 {
		J = hk
		goto F
	}
	b5 = gO
	hR = gP
	goto C
ds:
	if l1|base.B2i32(aI&255 != 94) != 0 {
		m.StepsLeft = b - 1
		Fn11114(m, l0, 318, 0, 1)
		a = m.M
		b = m.StepsLeft
		d = 0
		goto a
	}
	dR = 94
	goto ah
dt:
	if l1 != 0 {
		goto ag
	}
	dR = 94
	goto ah
ai:
	gY = dR & 255
	switch gY - 79 {
	case 0:
		goto d3
	case 1, 2:
		goto d4
	default:
		ak = G
		goto d
	case 15:
	case 25:
		goto d5
	}
	mu = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if mu != 1032 {
		ak = G
		goto d
	}
	gZ = 1138
	if F <= 0 {
		bS = gZ
		d5 = G
		goto r
	}
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1+c+206))))
	if base.B2i32(g0 == 1164)|base.B2i32(uint32((g0-1122)&65535) < 10) != 0 {
		bS = gZ
		d5 = G
		goto r
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 319, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
d3:
	if G != 1 {
		goto d6
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 151, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
d4:
	if G != 0 {
		goto d7
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 151, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
d5:
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	if ms&1 != 0 {
		ak = G
		goto d
	}
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	switch mt - 1007 {
	case 0, 1, 57, 58, 59, 60, 61, 109, 110, 111, 112, 113, 114:
	default:
		ak = G
		goto d
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 168, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
d7:
	ak = 1
	goto d
d6:
	ak = 0
	goto d
dQ:
	h = *(*int32)(unsafe.Add(a, uint32(dT)))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(dS))))
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if mw != bL {
		goto t
	}
	if bL == 1147 {
		goto d8
	}
	if 25 < uint32((bL-1122)&65535) {
		goto t
	}
d9:
	my = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(mz))) = u
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = u + 12
	mA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = mA + 1
	mB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = mB
	bO = h
ap:
	if bO != 0 {
		dS = dS - 2
		g2 = g3
		dT = dT - 4
		u = bO
		goto dP
	}
	goto f
t:
	bM = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	mC = *(*int32)(unsafe.Add(a, uint32(bM)+32))
	if uint32(mC) <= 31 {
		goto ea
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if bN == 0 {
		goto aq
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	dV = (0-dU)&7 + dU
	dW = dV + 32
	mE = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if base.B2i32(uint32(mE) < uint32(dW))|base.B2i32(uint32(dW) < uint32(dU)) != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = dW
	if dV != 0 {
		f = dV
		goto eb
	}
aq:
	m.StepsLeft = b - 1
	mF = Fn2611(m, bM, 32)
	a = m.M
	b = m.StepsLeft
	dX = mF
ec:
	if dX == 0 {
		goto ed
	}
	f = dX
eb:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bL)
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	mH = mG & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(mH)
	iQ = *(*int64)(unsafe.Add(a, uint32(h)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = iQ
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(g4) < uint32(base.I32_wrap_i64(iQ)) {
		goto ee
	}
ef:
	mI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = mJ
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u + 12
	mK = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = mK + 1
	bO = f
	goto ap
d8:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if mx&1 == 0 {
		goto d9
	}
	goto t
ed:
	mL = *(*int32)(unsafe.Add(a, uint32(aj)))
	mM = 1
	*(*uint8)(unsafe.Add(a, uint32(mL)+73)) = uint8(mM)
	bO = 0
	goto ap
ea:
	m.StepsLeft = b - 1
	mD = Fn2612(m, bM, 32)
	a = m.M
	b = m.StepsLeft
	dX = mD
	goto ec
ee:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g4
	goto ef
dR:
	g7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = g6 - g7
	mP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	g8 = (mP + g7) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = g8
	ha = j + g8<<5
	goto dS
dT:
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hb = 1
	hc = mS + hb
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hc
	mT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (mT - hb) & 3
	hj = hc
	hk = u
	goto dZ
dU:
	hf = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = he - hf
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hg = (mU + hf) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = hg
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(j+hg<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(hh)
	hi = hh
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 189, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = H
	goto a
dX:
	m.StepsLeft = b - 1
	mY = Fn2612(m, bQ, bP)
	a = m.M
	b = m.StepsLeft
	d4 = mY
	goto dY
d0:
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(j+(m7+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(hl)
	hn = hl
	goto d2
d1:
	d = 0
	goto a
eg:
	*(*uint16)(unsafe.Add(a, uint32(bT+2))) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(bU+4))) = I
	ht = 0
	m.StepsLeft = b - 1
	hu = Fn2892(m, l0, l2, l3, ht, l5, 1)
	a = m.M
	b = m.StepsLeft
	if hu != 0 {
		aa = ht
		F = d6
		ab = hu
		G = d5
		goto dp
	}
	goto f
al:
	goto eg
dL:
	nc = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[7])))
	hr = nc
	goto dM
s:
	bV = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	nk = *(*int32)(unsafe.Add(a, uint32(bV)+32))
	if uint32(nk) <= 31 {
		goto eh
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if bW == 0 {
		goto ar
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	d8 = (0-d7)&7 + d7
	d9 = d8 + 32
	nm = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if base.B2i32(uint32(nm) < uint32(d9))|base.B2i32(uint32(d9) < uint32(d7)) != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = d9
	if d8 != 0 {
		g = d8
		goto ei
	}
ar:
	m.StepsLeft = b - 1
	nn = Fn2611(m, bV, 32)
	a = m.M
	b = m.StepsLeft
	ea = nn
ej:
	if ea == 0 {
		goto ek
	}
	g = ea
ei:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(al)
	no = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	np = no & 248
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(np)
	iR = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = iR
	hs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(hs) < uint32(base.I32_wrap_i64(iR)) {
		goto el
	}
em:
	nq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = nr
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = I + 12
	ns = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ns + 1
	bX = g
	goto am
dN:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if nf&1 == 0 {
		goto dO
	}
	goto s
ek:
	nt = *(*int32)(unsafe.Add(a, uint32(aj)))
	nu = 1
	*(*uint8)(unsafe.Add(a, uint32(nt)+73)) = uint8(nu)
	bX = 0
	goto am
eh:
	m.StepsLeft = b - 1
	nl = Fn2612(m, bV, 32)
	a = m.M
	b = m.StepsLeft
	ea = nl
	goto ej
el:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hs
	goto em
bi:
	hz = 1
	*(*int32)(unsafe.Add(a, uint32(aJ)+756)) = hy - hz
	nB = *(*int32)(unsafe.Add(a, uint32(aJ)+752))
	hA = (nB + hz) & 3
	*(*int32)(unsafe.Add(a, uint32(aJ)+752)) = hA
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+hA<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(hx))) = uint8(nC)
	goto bj
n:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	if nP&1 == 0 {
		goto en
	}
	hF = b2 - 1015
	if hF == 0 {
		goto as
	}
	if hF != 15 {
		goto at
	}
eo:
	hG = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if hG == 536871040 {
		goto ep
	}
	if hG != 536870925 {
		goto c
	}
	hH = 8432773
eq:
	*(*int32)(unsafe.Add(a, uint32(c))) = hH
	nU = 0
	nV = m.G0
	Q = nV - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ao
	*(*uint8)(unsafe.Add(a, uint32(Q)+8)) = uint8(nU)
	m.StepsLeft = b - 1
	nW = Fn2739(m, l0, Q+4, 171, Q+12)
	a = m.M
	b = m.StepsLeft
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if 3 <= uint32(nX) {
		goto er
	}
	m.G0 = Q + 16
	if nW != 0 {
		goto c
	}
	d = 0
	goto a
b:
	ec = hB
	b1 = o
	ed = 0
	goto n
u:
	ec = 1
	b1 = eb
	ed = 0
	goto n
by:
	o = 1163
	goto b
bx:
	o = 1162
	goto b
bw:
	o = 1161
	goto b
bv:
	o = 1160
	goto b
bu:
	o = 1159
	goto b
bt:
	o = 1158
	goto b
bs:
	o = 1157
	goto b
br:
	o = 1156
	goto b
bq:
	o = 1155
	goto b
bp:
	o = 1154
	goto b
bo:
	eb = 1153
	goto u
bn:
	eb = 1152
	goto u
bm:
	eb = 1151
	goto u
bl:
	o = 1150
	goto b
bk:
	o = 1149
	goto b
bz:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hC
	nF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if nF != 1 {
		goto o
	}
	nG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn2623(m, nG, nH, nI, 0)
	a = m.M
	b = m.StepsLeft
	d = hC
	goto a
au:
	eh = 0
	m.StepsLeft = b - 1
	S = Fn2839(m, l0, l1, l2, 1, eh, eh)
	a = m.M
	b = m.StepsLeft
	if S == eh {
		d = hL
		goto a
	}
	hM = l0 + 920
	hN = b1 - 1148
	if base.B2i32(5 < uint32(hN))|base.B2i32(int32(1)<<(uint(hN)%32)&57 == 0) != 0 {
		goto e
	}
	n9 = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if n9 != 1030 {
		goto e
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	if oa&1 != 0 {
		goto e
	}
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if hO != 1099 {
		goto es
	}
	od = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if od != 0 {
		goto e
	}
av:
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	of = oe | 2
	*(*uint8)(unsafe.Add(a, uint32(S)+2)) = uint8(of)
e:
	b3 = *(*int32)(unsafe.Add(a, uint32(hM)+4))
	og = *(*int32)(unsafe.Add(a, uint32(b3)+32))
	if uint32(og) <= 23 {
		goto et
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if b4 == 0 {
		goto aw
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	ej = (0-ei)&7 + ei
	ek = ej + 24
	oi = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	if base.B2i32(uint32(oi) < uint32(ek))|base.B2i32(uint32(ek) < uint32(ei)) != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = ek
	if ej != 0 {
		K = ej
		goto ax
	}
aw:
	m.StepsLeft = b - 1
	oj = Fn2611(m, b3, 24)
	a = m.M
	b = m.StepsLeft
	el = oj
eu:
	if el != 0 {
		K = el
		goto ax
	}
	ok = *(*int32)(unsafe.Add(a, uint32(hM)))
	ol = 1
	*(*uint8)(unsafe.Add(a, uint32(ok)+73)) = uint8(ol)
	hQ = 0
ev:
	d = hQ
	goto a
c:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eg
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n5 != 1 {
		hL = eg
		goto au
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn2623(m, n6, n7, n8, 0)
	a = m.M
	b = m.StepsLeft
	d = eg
	goto a
as:
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hK = *(*int32)(unsafe.Add(a, uint32(n2)+8))
	n3 = int32(*(*uint16)(unsafe.Add(a, uint32(hK)+33)))
	n4 = n3 & 65023
	*(*uint16)(unsafe.Add(a, uint32(hK)+33)) = uint16(n4)
	goto c
at:
	if uint32((b2-1014)&65535) < 4 {
		goto c
	}
	if b2 == 1028 {
		goto ew
	}
	hJ = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, ao, 166, hJ)
	a = m.M
	b = m.StepsLeft
	d = hJ
	goto a
en:
	switch b2 - 1015 {
	case 0:
		goto as
	default:
		goto at
	case 8, 12:
	case 15:
		goto eo
	}
	if ed == 0 {
		goto ex
	}
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ee
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if nQ != 1 {
		goto ey
	}
	nR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	nT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn2623(m, nR, nS, nT, 0)
	a = m.M
	b = m.StepsLeft
	d = ee
	goto a
ex:
	hE = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 157, hE, 1)
	a = m.M
	b = m.StepsLeft
	d = hE
	goto a
ey:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	hL = ee
	goto au
ep:
	hH = 8482065
	goto eq
er:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	if ec != 0 {
		goto ez
	}
	ef = 0
	nY = m.G0
	R = nY - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ef
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ao
	*(*uint8)(unsafe.Add(a, uint32(R)+8)) = uint8(ef)
	m.StepsLeft = b - 1
	nZ = Fn2739(m, l0, R+4, 166, R+12)
	a = m.M
	b = m.StepsLeft
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if 3 <= uint32(n0) {
		goto eA
	}
	m.G0 = R + 16
	if nZ == 0 {
		d = ef
		goto a
	}
	if l4 == 0 {
		goto c
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if n1 == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = 158
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = 1
	goto c
ez:
	hI = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, ao, 166, hI)
	a = m.M
	b = m.StepsLeft
	d = hI
	goto a
eA:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
es:
	if hO != 1047 {
		goto e
	}
	hP = *(*int32)(unsafe.Add(a, uint32(S)+16))
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(hP)+69)))
	if ob&24 != 0 {
		goto av
	}
	oc = *(*int32)(unsafe.Add(a, uint32(hP)+60))
	if oc == 0 {
		goto av
	}
	goto e
ax:
	p6 = int64(*(*uint32)(unsafe.Add(a, uint32(J)+4)))
	p7 = int64(*(*uint32)(unsafe.Add(a, uint32(S)+8)))
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(b1)
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 0
	om = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	on = om & 248
	*(*uint8)(unsafe.Add(a, uint32(K)+2)) = uint8(on)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = p6 | p7<<32
	hQ = K
	goto ev
et:
	m.StepsLeft = b - 1
	oh = Fn2612(m, b3, 24)
	a = m.M
	b = m.StepsLeft
	el = oh
	goto eu
a8:
	en = b5*20 + 16
	hS = b5
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	op = *(*int32)(unsafe.Add(a, uint32(em)+64))
	hT = op + en
	oq = int32(*(*uint16)(unsafe.Add(a, uint32(hT))))
	or = oq | 32768
	*(*uint16)(unsafe.Add(a, uint32(hT))) = uint16(or)
	hU = hS + 1
	os = *(*int32)(unsafe.Add(a, uint32(em)+68))
	if uint32(hU) < uint32(os) {
		en = en + 20
		hS = hU
		goto eB
	}
	goto a9
ba:
	ep = 1
	*(*int32)(unsafe.Add(a, uint32(aK)+756)) = hW - ep
	ot = *(*int32)(unsafe.Add(a, uint32(aK)+752))
	hX = (ot + ep) & 3
	*(*int32)(unsafe.Add(a, uint32(aK)+752)) = hX
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(aK+hX<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(hV))) = uint8(ou)
	hY = ep
	goto bb
bc:
	h2 = 1
	*(*int32)(unsafe.Add(a, uint32(L)+756)) = h1 - h2
	oz = *(*int32)(unsafe.Add(a, uint32(L)+752))
	h3 = (oz + h2) & 3
	*(*int32)(unsafe.Add(a, uint32(L)+752)) = h3
	h5 = L + h3<<5 + 624
	goto bd
E:
	ih = c + 208
	aL = e - 948
	ii = *(*int32)(unsafe.Add(a, uint32(aL)+756))
	if ii != 0 {
		goto eC
	}
	m.StepsLeft = b - 1
	oQ = Fn3351(m, e, ih, 0)
	a = m.M
	b = m.StepsLeft
	ik = oQ
eD:
	if ik == 0 {
		goto B
	}
	oR = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	il = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = oR + il
	im = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (im - il) & 3
	p = l0 + 88
	ac = *(*int32)(unsafe.Add(a, uint32(h7)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+532))
	v = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(ad) < uint32(v) {
		goto eE
	}
	m.StepsLeft = b - 1
	Fn10874(m, ad, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	m.StepsLeft = b - 1
	Fn10874(m, b6, es)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
be:
	if uint32(es) <= uint32(b6) {
		goto eF
	}
	ic = *(*int32)(unsafe.Add(a, uint32(er)+4))
	oI = *(*int32)(unsafe.Add(a, uint32(ic+b6<<2)))
	if uint32(oI) <= uint32(h9) {
		goto eG
	}
	id = 0
eH:
	ie = id
	ig = 1
	goto bf
eG:
	oJ = *(*int32)(unsafe.Add(a, uint32(ic+ib<<2)))
	id = base.B2i32(uint32(h9) < uint32(oJ))
	goto eH
bg:
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = eo
	goto a
eC:
	et = 1
	*(*int32)(unsafe.Add(a, uint32(aL)+756)) = ii - et
	oO = *(*int32)(unsafe.Add(a, uint32(aL)+752))
	ij = (oO + et) & 3
	*(*int32)(unsafe.Add(a, uint32(aL)+752)) = ij
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(aL+ij<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(ih))) = uint8(oP)
	ik = et
	goto eD
ay:
	ir = j + im<<5
	ae = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	af = *(*int32)(unsafe.Add(a, uint32(p)+532))
	w = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(af) < uint32(w) {
		goto eI
	}
	m.StepsLeft = b - 1
	Fn10874(m, af, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	m.StepsLeft = b - 1
	Fn10874(m, ca, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	m.StepsLeft = b - 1
	Fn10874(m, b7, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eL:
	m.StepsLeft = b - 1
	Fn10874(m, aO, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	m.StepsLeft = b - 1
	Fn10874(m, aN, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eE:
	aM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(aM+ad<<2)))
	if uint32(oS) <= uint32(ac) {
		goto eN
	}
	b8 = 0
eO:
	in = v - 2
	if uint32(in) <= uint32(b8) {
		goto eP
	}
	b9 = b8
	eu = in
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = 1
	ip = int32(uint32(eu-b9)>>(uint(io)%32)) + b9
	ca = ip + io
	if uint32(v) <= uint32(ca) {
		goto eJ
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aM+ca<<2)))
	oW = base.B2i32(uint32(ac) < uint32(ev))
	if uint32(ac) < uint32(ev) {
		goto eR
	}
	ew = eu
eS:
	if uint32(ac) < uint32(ev) {
		goto eT
	}
	cb = ca
eU:
	if uint32(cb) < uint32(ew) {
		b9 = cb
		eu = ew
		goto eQ
	}
	ex = cb
eV:
	*(*int32)(unsafe.Add(a, uint32(p)+532)) = ex
	ey = ex
az:
	iq = ey
	goto ay
eN:
	aN = ad + 1
	if uint32(v) <= uint32(aN) {
		goto eM
	}
	oT = *(*int32)(unsafe.Add(a, uint32(aM+aN<<2)))
	if uint32(ac) < uint32(oT) {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(p)+532)) = aN
	aO = ad + 2
	if uint32(v) <= uint32(aO) {
		goto eL
	}
	oU = *(*int32)(unsafe.Add(a, uint32(aM+aO<<2)))
	if uint32(ac) < uint32(oU) {
		ey = aN
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(p)+532)) = aO
	b7 = ad + 3
	if uint32(v) <= uint32(b7) {
		goto eK
	}
	oV = *(*int32)(unsafe.Add(a, uint32(aM+b7<<2)))
	if uint32(ac) < uint32(oV) {
		ey = aO
		goto az
	}
	b8 = b7
	goto eO
eW:
	iq = ad
	goto ay
eP:
	ex = b8
	goto eV
eR:
	ew = ip
	goto eS
eT:
	cb = b9
	goto eU
aA:
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(ir))))
	if iv != iq {
		goto eX
	}
	iw = o2
eY:
	ch = iw
	goto bh
eZ:
	m.StepsLeft = b - 1
	Fn10874(m, cf, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	m.StepsLeft = b - 1
	Fn10874(m, cc, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	m.StepsLeft = b - 1
	Fn10874(m, aR, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	m.StepsLeft = b - 1
	Fn10874(m, aQ, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	aP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	oX = *(*int32)(unsafe.Add(a, uint32(aP+af<<2)))
	if uint32(oX) <= uint32(ae) {
		goto e3
	}
	cd = 0
e4:
	is = w - 2
	if uint32(is) <= uint32(cd) {
		goto e5
	}
	ce = cd
	ez = is
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	it = 1
	iu = int32(uint32(ez-ce)>>(uint(it)%32)) + ce
	cf = iu + it
	if uint32(w) <= uint32(cf) {
		goto eZ
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aP+cf<<2)))
	o1 = base.B2i32(uint32(ae) < uint32(eA))
	if uint32(ae) < uint32(eA) {
		goto e7
	}
	eB = ez
e8:
	if uint32(ae) < uint32(eA) {
		goto e9
	}
	cg = cf
fa:
	if uint32(cg) < uint32(eB) {
		ce = cg
		ez = eB
		goto e6
	}
	eC = cg
fb:
	*(*int32)(unsafe.Add(a, uint32(p)+532)) = eC
	eD = eC
aB:
	iv = eD
	goto aA
e3:
	aQ = af + 1
	if uint32(w) <= uint32(aQ) {
		goto e2
	}
	oY = *(*int32)(unsafe.Add(a, uint32(aP+aQ<<2)))
	if uint32(ae) < uint32(oY) {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(p)+532)) = aQ
	aR = af + 2
	if uint32(w) <= uint32(aR) {
		goto e1
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(aP+aR<<2)))
	if uint32(ae) < uint32(oZ) {
		eD = aQ
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(p)+532)) = aR
	cc = af + 3
	if uint32(w) <= uint32(cc) {
		goto e0
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(aP+cc<<2)))
	if uint32(ae) < uint32(o0) {
		eD = aR
		goto aB
	}
	cd = cc
	goto e4
fc:
	iv = af
	goto aA
e5:
	eC = cd
	goto fb
e7:
	eB = iu
	goto e8
e9:
	cg = ce
	goto fa
eX:
	iw = 1
	goto eY
A:
	pb = 1047
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(pb)
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	pd = pc & 248
	*(*uint8)(unsafe.Add(a, uint32(N)+2)) = uint8(pd)
	p8 = *(*int64)(unsafe.Add(a, uint32(c+240)))
	pe = 2
	*(*uint8)(unsafe.Add(a, uint32(N)+24)) = uint8(pe)
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(N)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(N)+4)) = p8
	eI = N
	goto a6
a4:
	m.StepsLeft = b - 1
	o6 = Fn2612(m, cj, 28)
	a = m.M
	b = m.StepsLeft
	eH = o6
	goto a5
a3:
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if iC != 0 {
		goto fd
	}
	iF = c + 40
	m.StepsLeft = b - 1
	ph = Fn3351(m, e, iF, 1)
	a = m.M
	b = m.StepsLeft
	if ph == 0 {
		goto aC
	}
	iG = iF
fe:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	if pi == 101 {
		goto aC
	}
	pj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	iH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = pj + iH
	pk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (pk - iH) & 3
aC:
	aS = 0
	iI = 1
	m.StepsLeft = b - 1
	eK = Fn2839(m, l0, l1, iI, iI, aS, aS)
	a = m.M
	b = m.StepsLeft
	if eK == aS {
		d = aS
		goto a
	}
	p9 = int64(*(*uint32)(unsafe.Add(a, uint32(eK)+8)))
	iJ = l0 + 920
	cl = 20
	cm = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	pl = *(*int32)(unsafe.Add(a, uint32(cm)+32))
	if uint32(pl) < uint32(cl) {
		goto ff
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if cn == 0 {
		goto aD
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	eM = (0-eL)&7 + eL
	eN = eM + cl
	pn = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if base.B2i32(uint32(pn) < uint32(eN))|base.B2i32(uint32(eN) < uint32(eL)) != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = eN
	if eM != 0 {
		x = eM
		goto aE
	}
aD:
	m.StepsLeft = b - 1
	po = Fn2611(m, cm, cl)
	a = m.M
	b = m.StepsLeft
	eO = po
fg:
	if eO != 0 {
		x = eO
		goto aE
	}
	pp = *(*int32)(unsafe.Add(a, uint32(iJ)))
	pq = 1
	*(*uint8)(unsafe.Add(a, uint32(pp)+73)) = uint8(pq)
	x = 0
aE:
	if x == 0 {
		d = aS
		goto a
	}
	pr = 1076
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(pr)
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = eK
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	pt = ps & 248
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(pt)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = p9<<32 | iP
	d = x
	goto a
fd:
	iD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = iC - iD
	pg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iE = (pg + iD) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = iE
	iG = aq + iE<<5
	goto fe
ff:
	m.StepsLeft = b - 1
	pm = Fn2612(m, cm, cl)
	a = m.M
	b = m.StepsLeft
	eO = pm
	goto fg
aZ:
	m.StepsLeft = b - 1
	pw = Fn2612(m, cq, cp)
	a = m.M
	b = m.StepsLeft
	eT = pw
	goto a0
a1:
	d = 0
	goto a
aI:
	pE = *(*int32)(unsafe.Add(a, uint32(eU)+104))
	*(*int32)(unsafe.Add(a, uint32(eU)+104)) = pE - 1
	goto aJ
}
func Fn4300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cn, co, cp, eM, bd, cq, cr, eN, eO, eP, eQ, cs, be, jC, jD, jE int64
	var eR, jF, jG, eS, eT, ct, eU, eV int64
	var jH, d, eW, eX, cu, bf, cv, cw, eY, eZ, cx, e0, e1, e2, e3, e4 int32
	var e5, jI, cy, cz, e6, jJ, e7, e8, cA, cB, e9, jK, jL, cC, fa, fb int32
	var cD, bg, cE, cF, fc, fd, cG, fe, ff, fg, fh, fi, fj, jM, aM, f int32
	var jN, aj, cH, bh, jO, fk, fl, jP, jQ, jR, jS, fm, jT, jU, fn, fo int32
	var jV, fp, fq, jW, cI, jX, fr, fs, cJ, bi, cK, cL, ft, fu, cM, fv int32
	var fw, fx, fy, fz, fA, jY, jZ, fB, cN, j0, c, j1, j, fC, j2, G int32
	var cO, j3, fD, j4, j5, fE, fF, j6, j7, fG, cP, fH, j8, fI, fJ, cQ int32
	var cR, fK, j9, ka, cS, fL, fM, fN, kb, cT, aN, H, fO, cU, kc, kd int32
	var fP, ak, bj, ke, kf, kg, al, kh, ki, bk, fQ, bl, kj, I, fR, kk int32
	var fS, cV, cW, kl, km, kn, ko, kp, bm, kq, fT, fU, bn, fV, g, J int32
	var kr, fW, r, fX, fY, bo, fZ, f0, f1, bp, cX, cY, z, bq, br, ks int32
	var f2, K, aO, f3, f4, f5, kt, cZ, bs, f6, c0, ku, kv, f7, f8, f9 int32
	var am, L, an, ga, s, bt, gb, bu, gc, gd, ge, gf, c1, c2, c3, c4 int32
	var c5, c6, kw, kx, ky, kz, aP, bv, gg, kA, kB, bw, gh, bx, kC, N int32
	var gi, kD, gj, c7, c8, kE, kF, kG, kH, kI, c9, kJ, gk, kK, kL, by int32
	var gl, bz, kM, O, gm, kN, gn, da, db, kO, kP, kQ, kR, kS, dc, kT int32
	var gp, aQ, gq, gr, kU, dd, gs, bA, gt, h, kV, gu, e, aR, kW, gv int32
	var de, kX, gw, kY, gx, ao, gy, kZ, k0, bB, gz, bC, k1, P, gA, k2 int32
	var gB, df, dg, k3, k4, k5, k6, k7, dh, k8, gC, gD, gE, bD, k9, la int32
	var ap, aS, lb, gF, di, lc, gG, ld, gH, aq, gI, le, lf, bE, gJ, bF int32
	var lg, Q, gK, lh, gL, dj, dk, li, lj, lk, ll, lm, dl, ln, gM, gN int32
	var gO, bG, dm, lo, gP, dn, lp, lq, R, aT, lr, gQ, do, ls, gR, lt int32
	var gS, ar, gT, lu, lv, bH, gU, bI, lw, S, gV, lx, gW, dp, dq, ly int32
	var lz, lA, lB, lC, dr, lD, gX, gY, gZ, bJ, bK, lE, ds, dt, lF, g0 int32
	var du, lG, lH, A, aU, lI, g1, dv, lJ, g2, lK, g3, as, g4, lL, lM int32
	var bL, g5, bM, lN, T, g6, lO, g7, dw, dx, lP, lQ, lR, lS, lT, dy int32
	var lU, g8, g9, ha, bN, bO, lV, dz, dA, lW, hb, dB, hc, hd, lX, he int32
	var dC, lY, lZ, x, aV, l5, hf, dD, l6, hg, l7, hh, at, dE, l8, hi int32
	var aW, hj, bP, hk, l9, ma, bQ, hl, bR, mb, U, hm, mc, hn, dF, dG int32
	var md, me, mf, mg, mh, bS, mi, ho, hp, hq, mj, mk, bT, hr, bU, ml int32
	var V, hs, mm, ht, dH, dI, mn, mo, mp, mq, mr, dJ, ms, hu, hv, hw int32
	var au, dK, dL, bV, dM, av, dN, dO, hx, bW, dP, o, hy, aX, mt, hz int32
	var dQ, mu, hA, mv, q, aw, dR, mw, W, X, B, hB, hC, dS, hD, C int32
	var dT, hE, aY, dU, Y, ax, dV, dW, bX, dX, ay, dY, dZ, hF, bY, d0 int32
	var p, hG, aZ, mx, hH, d1, my, hI, mz, t, az, hJ, mA, Z, aa, d2 int32
	var hK, y, a0, mB, hL, d3, mC, hM, mD, aA, a1, d4, mE, mF, bZ, hN int32
	var b0, mG, ab, hO, mH, hP, d5, d6, mI, mJ, mK, mL, mM, d7, mN, hQ int32
	var hR, k, hS, d8, aB, ac, mO, d9, b1, hT, mP, b2, mQ, ad, ea, hU int32
	var mR, hV, eb, hW, mS, mT, mU, mV, mW, a2, hX, b3, a3, ec, mX, mY int32
	var mZ, hY, b4, hZ, b5, m0, ae, ed, h0, m1, h1, ee, h2, m2, m3, m4 int32
	var m5, m6, h3, h4, m7, m8, m9, b6, h5, b7, na, af, h6, nb, h7, ef int32
	var eg, nc, nd, ne, nf, ng, eh, nh, h8, b8, ni, nj, aC, h9, ia, ib int32
	var a4, ei, b9, ej, ek, a5, ic, id, ie, ig, el, ih, aD, ii, u, ij int32
	var a6, nk, ik, il, im, in, io, ip, nl, nm, nn, iq, ca, ir, em, en int32
	var cb, is, it, no, iu, l, n, cc, i, cd, aE, a7, ce, a8, eo, iv int32
	var iw, a9, ix, np, nq, nr, iy, ns, nt, iz, iA, nu, nv, ag, ba, iB int32
	var iC, cf, nw, nx, iD, ny, nz, nA, iE, iF, iG, ah, ep, nB, iH, nC int32
	var nD, iI, iJ, nE, nF, iK, eq, iL, nG, iM, iN, er, es, iO, nH, nI int32
	var et, iP, nJ, D, nK, nL, bb, iQ, iR, iS, eu, iT, aF, iU, iV, nM int32
	var iW, cg, ch, ev, iX, iY, nN, nO, iZ, nP, ci, i0, nQ, ew, nR, ai int32
	var i1, i2, nS, i3, i4, ex, ey, nT, nU, nV, nW, nX, ez, i5, nY, i6 int32
	var i7, i8, nZ, n0, eA, eB, eC, cj, ck, cl, i9, n1, v, cm, bc, ja int32
	var jb, n2, n3, jc, eD, jd, je, jf, n4, n5, jg, eE, eF, jh, ji, jj int32
	var eG, eH, aG, w, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv int32
	var eI, jw, n6, jx, jy, eJ, eK, jz, n7, n8, eL, jA, n9, E, aH, aI int32
	var aJ, jB, oa, F, aK, aL int32
	_ = jX
	cn = 0
	jH = m.G0
	d = jH - 160
	m.G0 = d
	eW = 8396755
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if eX == 0 {
		goto Z
	}
	cu = l0 + 1
	bf = eW
	cv = 4
	cw = eX
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = 0
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if base.B2i32(cv == eY)|(base.B2i32(cw != eZ)|base.B2i32(eZ == eY)) != 0 {
		e2 = bf
		e3 = cw
		goto ab
	}
	cx = 1
	e0 = bf + cx
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if e1 != 0 {
		cu = cu + cx
		bf = e0
		cv = cv - cx
		cw = e1
		goto aa
	}
	e2 = e0
	e3 = 0
ab:
	e4 = e2
	e5 = e3
ac:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	if e5-jI == 0 {
		goto ad
	}
	fa = 8558739
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if fb == 0 {
		goto ae
	}
	cD = l0 + 1
	bg = fa
	cE = 6
	cF = fb
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = 0
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if base.B2i32(cE == fc)|(base.B2i32(cF != fd)|base.B2i32(fd == fc)) != 0 {
		fg = bg
		fh = cF
		goto ag
	}
	cG = 1
	fe = bg + cG
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if ff != 0 {
		cD = cD + cG
		bg = fe
		cE = cE - cG
		cF = ff
		goto af
	}
	fg = fe
	fh = 0
ag:
	fi = fg
	fj = fh
ah:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if fj-jM == 0 {
		goto ai
	}
	fr = 8529709
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if fs == 0 {
		goto aj
	}
	cJ = l0 + 1
	bi = fr
	cK = 9
	cL = fs
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = 0
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if base.B2i32(cK == ft)|(base.B2i32(cL != fu)|base.B2i32(fu == ft)) != 0 {
		fx = bi
		fy = cL
		goto al
	}
	cM = 1
	fv = bi + cM
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if fw != 0 {
		cJ = cJ + cM
		bi = fv
		cK = cK - cM
		cL = fw
		goto ak
	}
	fx = fv
	fy = 0
al:
	fz = fx
	fA = fy
am:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	if fA-jY == 0 {
		goto an
	}
	fB = 129
	cN = 0
	j0 = m.G0
	c = j0 - 48
	m.G0 = c
	m.StepsLeft = b - 1
	j1 = Fn1018(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn533(m, l0, j1)
	a = m.M
	b = m.StepsLeft
	if j == cN {
		aH = c
		aI = d
		aJ = j
		goto d
	}
	if base.B2i32(l3&fB == fB) == 0 {
		goto ao
	}
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fM
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 17179869184
	fN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if fN == fM {
		goto ap
	}
	kb = *(*int32)(unsafe.Add(a, uint32(j)))
	cT = cN
	aN = fN
	H = kb
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN != 1 {
		goto ar
	}
F:
	jB = 1
	oa = m.G0
	F = oa - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = jB
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = jB
	eV = 154618822656
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = base.I64_extend_i32_u(F+8) | eV
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = base.I64_extend_i32_u(F+12) | eV
	m.StepsLeft = b - 1
	Fn197(m, 8389145, F+16, 25311988)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = aL + 160
	m.StepsLeft = b
	return aK & 1
Z:
	e4 = eW
	e5 = 0
	goto ac
ad:
	cy = 1
	if l2 != 0 {
		aK = cy
		aL = d
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cz < e6 {
		goto as
	}
	e7 = 1
	e8 = e6<<(uint(e7)%32) | e7
	m.StepsLeft = b - 1
	cA = Fn11164(m, l4, e8, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < cB {
		goto at
	}
	cC = cB
au:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e8
	*(*int32)(unsafe.Add(a, uint32(l1))) = cA
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cC + 1
	*(*int64)(unsafe.Add(a, uint32(cA+cC<<3))) = 4785070309113856
	aK = cy
	aL = d
	goto e
as:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cz + 1
	jJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(jJ+cz<<3))) = 4785070309113856
	aK = cy
	aL = d
	goto e
at:
	e9 = cB << 3
	if e9 != 0 {
		goto av
	}
aw:
	jL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cC = jL
	goto au
av:
	jK = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, cA, jK, e9)
	goto aw
ae:
	fi = fa
	fj = 0
	goto ah
ai:
	co = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = co
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25808064
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = co
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = co
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 60
	f = d + 8
	jN = m.G0
	aj = jN - 16
	m.G0 = aj
	cH = 128
	bh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bh&1 == 0 {
		goto l
	}
	if bh != 1 {
		goto ax
	}
	fl = -2
ay:
	jP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	jQ = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if jP|jQ != 0 {
		goto l
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if jR&1 != 0 {
		goto l
	}
	jS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fm = jS + bh<<2
	if aM == fl {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(fm-4))) = aM
	jT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	jU = Fn8667(m, f, jT+2)
	a = m.M
	b = m.StepsLeft
	if jU == 0 {
		goto G
	}
	fn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fo = 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fn + fo
	jV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fp = 2
	*(*int32)(unsafe.Add(a, uint32(jV+fn<<(uint(fp)%32)))) = cH
	fq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fq + fo
	jW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(jW+fq<<(uint(fp)%32)))) = 1114112
G:
	cI = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if cI == 0 {
		goto H
	}
	if cI != 25542640 {
		goto aA
	}
aB:
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = 0
H:
	m.G0 = aj + 16
	m.StepsLeft = b - 1
	Fn4305(m, f, l2, l3, l1, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jX = Fn8674(m, f)
	a = m.M
	b = m.StepsLeft
	aK = 1
	aL = d
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aM
	m.StepsLeft = b - 1
	Fn8668(m, f, aj+4, 2)
	a = m.M
	b = m.StepsLeft
	goto H
ax:
	jO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(jO+bh<<2-8)))
	if aM < fk {
		goto l
	}
	fl = fk
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(fm-8))) = cH
	goto G
aA:
	m.StepsLeft = b - 1
	Fn1062(m, cI)
	a = m.M
	b = m.StepsLeft
	goto aB
aj:
	fz = fr
	fA = 0
	goto am
an:
	m.StepsLeft = b - 1
	Fn4299(m, d+8, 4101, 8529698, l2^1, l1, 0, l3, l4)
	a = m.M
	b = m.StepsLeft
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	aK = jZ
	aL = d
	goto e
aC:
	aK = base.B2i32(aJ != 0)
	aL = aI
	goto e
d:
	m.G0 = aH + 48
	goto aC
aD:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bc == 0 {
		goto aE
	}
	jb = 0
	n2 = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+2)))
	jc = n2 | n3<<16
	if jc != 0 {
		goto aF
	}
	eD = 2
aG:
	jd = 1
	eQ = base.I64_extend_i32_u(jc-jd) << 32
	je = 3
	jf = cm + bc*je
	n4 = int32(*(*uint16)(unsafe.Add(a, uint32(jf-je))))
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(jf-jd))))
	jg = n4 | n5<<16
	if jg == 1114111 {
		goto aH
	}
	eE = eD
	eF = jb
	cs = base.I64_extend_i32_u(jg) | 4785070309113856
	be = eQ
I:
	if uint32(bc) < 2 {
		goto aI
	}
	jh = cm + 3
aJ:
	ji = bc - 2
	if uint32(ji) <= uint32(bc) {
		goto aK
	}
	jj = 0
aL:
	eG = eE
	eH = eF
	aG = jj
	w = jh
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eG&255 == 4 {
		goto J
	}
	jk = 2
	if eG&254 != jk {
		goto aN
	}
	jl = 0
	if base.B2i32(w == jl)|base.B2i32(aG == jl) != 0 {
		goto J
	}
	if aG == 1 {
		goto aO
	}
	jC = int64(*(*uint8)(unsafe.Add(a, uint32(w))))
	jD = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	jE = int64(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	eR = 16
	jF = int64(*(*uint16)(unsafe.Add(a, uint32(w)+3)))
	jG = int64(*(*uint8)(unsafe.Add(a, uint32(w)+5)))
	jm = 3
	jn = aG - 2
	jo = w + 6
	eS = (jF | jG<<(uint(eR)%64) - 1) & 4294967295
	eT = jC | (jD<<8 | jE<<(uint(eR)%64))
aP:
	jq = jm
	jr = eH
	js = jn
	jt = jo
	ct = eT&4294967295 | eS<<32
aQ:
	ju = base.I32_wrap_i64(ct)
	jv = base.I32_wrap_i64(int64(uint64(ct) >> 32))
	eI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if eI < jw {
		goto aR
	}
	jx = 1
	jy = jw<<(uint(jx)%32) | jx
	m.StepsLeft = b - 1
	eJ = Fn4037(m, l4, jy)
	a = m.M
	b = m.StepsLeft
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < eK {
		goto aS
	}
	eL = eK
aT:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = jy
	*(*int32)(unsafe.Add(a, uint32(l1))) = eJ
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = eL + 1
	*(*int64)(unsafe.Add(a, uint32(eJ+eL<<3))) = base.I64_extend_i32_u(ju) | base.I64_extend_i32_u(jv)<<32
aU:
	eG = jq
	eH = jr
	aG = js
	w = jt
	goto aM
aV:
	m.StepsLeft = b - 1
	Fn193(m, 1, iT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = ck
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = cl
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = cj
	i9 = 32
	n1 = m.G0
	v = n1 - i9
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(v))) = 25338922
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 22688776
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i + i9
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = base.I64_extend_i32_u(v+8) | 158913789952
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = base.I64_extend_i32_u(v) | 163208757248
	m.StepsLeft = b - 1
	Fn197(m, 8389312, v+16, 22688824)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	nL = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	bb = 3
	iQ = l * bb
	iR = base.I32_div_u_s(iQ-bb, bb)
	if uint32(iR) <= uint32(bb) {
		goto aW
	}
	iS = iR
aX:
	eu = iS + 1
	iT = eu * 3
	m.StepsLeft = b - 1
	aF = Fn1061(m, iT)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto aV
	}
	iU = 16
	iV = nL | nK<<(uint(iU)%32)
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(iV)
	nM = int32(uint32(iV) >> (uint(iU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aF+2))) = uint8(nM)
	iW = 1
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = iW
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = eu
	if l == iW {
		goto aY
	}
	cg = 3
	ch = 1
	ev = iQ - 6
	iX = aF
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = cg + n
	nN = int32(*(*uint16)(unsafe.Add(a, uint32(iY))))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(iY+2))))
	iZ = nN | nO<<16
	nP = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if nP == ch {
		goto a0
	}
	ez = iX
a1:
	i5 = cg + ez
	*(*uint16)(unsafe.Add(a, uint32(i5))) = uint16(iZ)
	nY = int32(uint32(iZ) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(i5+2))) = uint8(nY)
	i6 = ch + 1
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = i6
	i7 = 3
	i8 = ev - i7
	if i8 != -3 {
		cg = cg + i7
		ch = i6
		ev = i8
		iX = ez
		goto aZ
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(i)+36))
	n0 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	eA = n0
	eB = l
	eC = nZ
a2:
	if ce != 0 {
		cj = eA
		ck = eB
		cl = eC
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	cj = eA
	ck = eB
	cl = eC
	goto m
a3:
	nJ = m.G0
	D = nJ - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 1
	eP = 154618822656
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = base.I64_extend_i32_u(D+8) | eP
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = base.I64_extend_i32_u(D+12) | eP
	m.StepsLeft = b - 1
	Fn197(m, 8389145, D+16, 22688840)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	m.StepsLeft = b - 1
	Fn193(m, 1, ek)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if cd != 0 {
		goto a5
	}
a6:
	if l != 0 {
		goto a7
	}
	if n != 0 {
		goto q
	}
	iG = 0
	cj = iG
	ck = iG
	cl = aE
	goto m
a8:
	l = 0
	n = 1
	cc = ia
	i = c
	cd = ib
	aE = aC
	a7 = d
	ce = h9
	a8 = j
	goto n
K:
	m.StepsLeft = b - 1
	a5 = Fn1061(m, ek)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		goto a4
	}
	ic = 1
	id = (b9 - ic) & 1073741823
	ie = id + ic
	ig = 3
	el = ie & ig
	ih = 0
	if uint32(ig) <= uint32(id) {
		goto a9
	}
	ir = a4
	em = ih
ba:
	en = ir
	cb = a5 + em*3
	is = el
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	it = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*uint16)(unsafe.Add(a, uint32(cb))) = uint16(it)
	no = int32(uint32(it) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cb+2))) = uint8(no)
	iu = is - 1
	if iu != 0 {
		en = en + 4
		cb = cb + 3
		is = iu
		goto bb
	}
	l = em + el
	n = a5
	cc = a4
	i = c
	cd = ei
	aE = b9
	a7 = d
	ce = ej
	a8 = j
	goto n
L:
	h9 = base.B2i32(aC == 0)
	ia = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ib = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aC == 0 {
		goto a8
	}
	a4 = ia
	ei = ib
	b9 = aC
	ej = h9
	ek = aC * 3
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b8
	ni = *(*int32)(unsafe.Add(a, uint32(c)+24))
	nj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a4 = ni
	ei = nj
	b9 = b8
	ej = 0
	ek = b8 * 3
	goto K
N:
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(m9) <= 1 {
		goto bc
	}
	eh = 0
bd:
	nh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h8 = 2
	*(*int64)(unsafe.Add(a, uint32(nh+eh<<(uint(h8)%32)))) = 4785074604081152
	b8 = eh + h8
	goto M
ap:
	if l2 != 0 {
		goto N
	}
	h4 = 1
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = cN
	n = h4
	cc = m7
	i = c
	cd = m8
	aE = 0
	a7 = d
	ce = h4
	a8 = j
	goto n
O:
	if b4 == hZ {
		goto be
	}
	h3 = hY
bf:
	*(*int32)(unsafe.Add(a, uint32(h3+b4<<2))) = 1114112
	b8 = b4 + 1
	goto M
ao:
	if l2 != 0 {
		goto aD
	}
	fC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if fC == 0 {
		aH = c
		aI = d
		aJ = j
		goto d
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(j)))
	G = j2
	cO = fC
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cO == 1 {
		goto F
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	fD = 1
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(G+fD))))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(G+2))))
	fE = 16
	fF = j3 | (j4<<8 | j5<<(uint(fE)%32))
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(G+3))))
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(G+5))))
	fG = j6 | j7<<(uint(fE)%32) - fD
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cP < fH {
		goto bh
	}
	fI = 1
	fJ = fH<<(uint(fI)%32) | fI
	m.StepsLeft = b - 1
	cQ = Fn4037(m, l4, fJ)
	a = m.M
	b = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < cR {
		goto bi
	}
	cS = cR
bj:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fJ
	*(*int32)(unsafe.Add(a, uint32(l1))) = cQ
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cS + 1
	*(*int64)(unsafe.Add(a, uint32(cQ+cS<<3))) = base.I64_extend_i32_u(fF) | base.I64_extend_i32_u(fG)<<32
bk:
	fL = cO - 2
	if fL != 0 {
		G = G + 6
		cO = fL
		goto bg
	}
	aH = c
	aI = d
	aJ = j
	goto d
bh:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cP + 1
	j8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(j8+cP<<3))) = base.I64_extend_i32_u(fF) | base.I64_extend_i32_u(fG)<<32
	goto bk
bi:
	fK = cR << 3
	if fK != 0 {
		goto bl
	}
bm:
	ka = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cS = ka
	goto bj
bl:
	j9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, cQ, j9, fK)
	goto bm
bn:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l2 == 0 {
		aC = aB
		goto L
	}
	if aB == 0 {
		goto N
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if mO == 0 {
		goto bo
	}
	mP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if mP == aB {
		goto bp
	}
	a2 = ac
bq:
	hX = aB << 2
	if hX != 0 {
		goto br
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	b3 = a2
	a3 = aB + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a3
	ec = a3 - 1
	mX = *(*int32)(unsafe.Add(a, uint32(b3+ec<<2)))
	if mX != 1114112 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ec
	aC = ec
	goto L
r:
	if fV != 0 {
		cT = d8
		aN = fV
		H = H + cU*3
		goto aq
	}
	goto bn
ar:
	fO = 2
	if uint32(fO) <= uint32(aN) {
		goto bu
	}
	cU = aN
bv:
	kc = int32(*(*uint16)(unsafe.Add(a, uint32(H)+3)))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(H)+5)))
	fP = 16
	ak = kc | kd<<(uint(fP)%32)
	bj = ak - 1
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	al = ke | (kf<<8 | kg<<(uint(fP)%32))
	if base.B2i32(uint32(ak) < uint32(al))|base.B2i32(1114112 < uint32(ak))|base.B2i32(uint32(ak) <= uint32(al)) != 0 {
		bn = cT
		goto Q
	}
	kh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if kh == 0 {
		goto bw
	}
	m.StepsLeft = b - 1
	Fn473(m, c+20, al, ak)
	a = m.M
	b = m.StepsLeft
	bn = cT
Q:
	fV = aN - cU
	if uint32(bj) < uint32(al) {
		d8 = bn
		goto r
	}
	g = al
	J = bn
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(g^55296-1114112) < 4293855232)|base.B2i32(uint32(g-304) < 2) != 0 {
		k = J
		goto a
	}
	if g != 73 {
		goto by
	}
	kA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if kA != 0 {
		goto bz
	}
	kB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(kB) <= 1 {
		goto bA
	}
	c9 = 0
bB:
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gk = 2
	*(*int64)(unsafe.Add(a, uint32(kJ+c9<<(uint(gk)%32)))) = 455266533481
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c9 + gk
	k = J
a:
	if uint32(bj) <= uint32(g) {
		d8 = k
		goto r
	}
	hS = g + base.B2i32(uint32(g) < uint32(bj))
	if uint32(hS) <= uint32(bj) {
		g = hS
		J = k
		goto bx
	}
	d8 = k
	goto r
bu:
	cU = fO
	goto bv
bw:
	ki = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ki) <= 1 {
		goto bC
	}
	bm = 0
bD:
	kq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fT = 2
	fU = kq + bm<<(uint(fT)%32)
	*(*int32)(unsafe.Add(a, uint32(fU)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(fU))) = al
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bm + fT
	bn = bm
	goto Q
bC:
	bk = c + 20
	fQ = 2
	bl = 4
	kj = m.G0
	I = kj - 16
	m.G0 = I
	fR = *(*int32)(unsafe.Add(a, uint32(bk)))
	kk = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	fS = fR << 1
	if uint32(fS) < uint32(fQ) {
		goto bE
	}
	cV = fS
bF:
	if uint32(cV) <= 4 {
		goto bG
	}
	cW = cV
bH:
	m.StepsLeft = b - 1
	Fn471(m, I+bl, fR, kk, cW, bl, bl)
	a = m.M
	b = m.StepsLeft
	kl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if kl == 1 {
		goto bI
	}
	ko = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(bk))) = cW
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = ko
	m.G0 = I + 16
	kp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bm = kp
	goto bD
bE:
	cV = fQ
	goto bF
bG:
	cW = bl
	goto bH
bI:
	km = *(*int32)(unsafe.Add(a, uint32(I)+8))
	kn = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m.StepsLeft = b - 1
	Fn191(m, km, kn)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	hw = c + 8
	au = 0
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if int32(uint32(dK)>>7)&1 == au {
		W = e
		X = au
		goto f
	}
	dL = h + 2
	bV = dL + e
	dM = dK & 63
	if dM != 0 {
		goto bJ
	}
	o = dL
	hy = dM
bK:
	if dK&64 == 0 {
		goto bL
	}
	if o == bV {
		W = hy
		X = au
		goto f
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if 0 <= aX {
		goto bM
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	hz = mt & 63
	dQ = aX & 31
	if uint32(aX) <= 4294967263 {
		goto bN
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	hA = mu&63 | hz<<6
	if uint32(aX) < 4294967280 {
		goto bO
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	q = dQ<<18&1835008 | (mv&63 | hA<<6)
	aw = o + 4
s:
	dR = bV - aw
	if q == 0 {
		goto R
	}
	if uint32(dR) <= uint32(q) {
		goto bP
	}
	mw = int32(*(*int8)(unsafe.Add(a, uint32(aw+q))))
	if mw <= -65 {
		W = q
		X = au
		goto f
	}
R:
	W = dR - q
	X = aw + q
f:
	*(*int32)(unsafe.Add(a, uint32(hw)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(hw))) = X
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B == 0 {
		Y = B
		goto j
	}
	hB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hB == 0 {
		Y = B
		goto j
	}
	hC = hB + B
	dS = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	if dS < 0 {
		goto bQ
	}
	C = B + 1
S:
	if hC == C {
		Y = C
		goto j
	}
	dT = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if 0 <= dT {
		aY = C + 1
		goto T
	}
	if uint32(dT) < 4294967264 {
		aY = C + 2
		goto T
	}
	if 4294967279 < uint32(dT) {
		goto bR
	}
	hE = 3
bS:
	aY = C + hE
T:
	if hC == aY {
		Y = aY
		goto j
	}
	dU = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	if 0 <= dU {
		Y = dU
		goto j
	}
	Y = dU
j:
	ax = 0
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if int32(uint32(dV)>>6)&1 == ax {
		Z = e
		aa = ax
		goto g
	}
	dW = h + 2
	bX = dW + e
	dX = dV & 63
	if dX != 0 {
		goto bT
	}
	p = dW
	hG = dX
bU:
	if dV&-128 == 0 {
		goto bV
	}
	if p == bX {
		Z = hG
		aa = ax
		goto g
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if 0 <= aZ {
		goto bW
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	hH = mx & 63
	d1 = aZ & 31
	if uint32(aZ) <= 4294967263 {
		goto bX
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	hI = my&63 | hH<<6
	if uint32(aZ) < 4294967280 {
		goto bY
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	t = d1<<18&1835008 | (mz&63 | hI<<6)
	az = p + 4
t:
	hJ = bX - az
	if t == 0 {
		goto u
	}
	if uint32(hJ) <= uint32(t) {
		goto bZ
	}
	mA = int32(*(*int8)(unsafe.Add(a, uint32(az+t))))
	if -65 < mA {
		goto u
	}
	Z = t
	aa = ax
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d2 == 0 {
		k = Y
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if hK == 0 {
		k = Y
		goto a
	}
	y = d2
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if 0 <= a0 {
		goto b1
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	hL = mB & 63
	d3 = a0 & 31
	if uint32(a0) <= 4294967263 {
		goto b2
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	hM = mC&63 | hL<<6
	if uint32(a0) < 4294967280 {
		goto b3
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	aA = d3<<18&1835008 | (mD&63 | hM<<6)
	a1 = y + 4
v:
	d4 = aA + 1
	mE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if mE == 0 {
		goto b4
	}
	m.StepsLeft = b - 1
	Fn473(m, c+20, aA, d4)
	a = m.M
	b = m.StepsLeft
b5:
	if a1 != d2+hK {
		y = a1
		goto b0
	}
	k = d4
	goto a
b6:
	hq = aW + 1
	mj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if mj == 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	Fn473(m, c+20, aW, hq)
	a = m.M
	b = m.StepsLeft
	goto b
bz:
	m.StepsLeft = b - 1
	Fn473(m, c+20, 105, 106)
	a = m.M
	b = m.StepsLeft
	k = J
	goto a
b8:
	if bv&65535 == 0 {
		k = aP
		goto a
	}
	hj = g + base.I32_extend16_s(bv)
	if uint32(hj^55296-1114112) < 4293855232 {
		goto b9
	}
	bP = hj
ca:
	hk = bP + 1
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l9 == 0 {
		goto cb
	}
	m.StepsLeft = b - 1
	Fn473(m, c+20, bP, hk)
	a = m.M
	b = m.StepsLeft
	k = aP
	goto a
cc:
	aQ = bv & 65535
	if uint32(aQ) <= 378 {
		goto cd
	}
	bA = 0
	gt = aP
ce:
	if bA != 0 {
		goto cf
	}
	h = 25124140
cg:
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	gu = 0
	if bA != 0 {
		goto ch
	}
	e = gu
ci:
	if base.B2i32(kV&1 == gu)|base.B2i32(e == 0) != 0 {
		goto w
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	if 0 <= aR {
		goto cj
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	gv = kW & 63
	de = aR & 31
	if uint32(aR) <= 4294967263 {
		goto ck
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	gw = kX&63 | gv<<6
	if uint32(aR) < 4294967280 {
		goto cl
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	gx = de<<18&1835008 | (kY&63 | gw<<6)
	if gx == 1114112 {
		goto w
	}
	ao = gx
x:
	gy = ao + 1
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if kZ == 0 {
		goto cm
	}
	m.StepsLeft = b - 1
	Fn473(m, c+20, ao, gy)
	a = m.M
	b = m.StepsLeft
w:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if gE&2 == 0 {
		goto k
	}
	bD = h + 2
	if gE&1 != 0 {
		goto cn
	}
	ap = bD
co:
	if ap == e+bD {
		goto k
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if 0 <= aS {
		goto cp
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	gF = lb & 63
	di = aS & 31
	if uint32(aS) <= 4294967263 {
		goto cq
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+2)))
	gG = lc&63 | gF<<6
	if uint32(aS) < 4294967280 {
		goto cr
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+3)))
	gH = di<<18&1835008 | (ld&63 | gG<<6)
	if gH == 1114112 {
		goto k
	}
	aq = gH
y:
	gI = aq + 1
	le = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if le == 0 {
		goto cs
	}
	m.StepsLeft = b - 1
	Fn473(m, c+20, aq, gI)
	a = m.M
	b = m.StepsLeft
k:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if gO&4 == 0 {
		goto h
	}
	bG = h + 2
	dm = gO & 3
	if dm == 0 {
		R = bG
		goto U
	}
	if e == 0 {
		goto h
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(lo)+uint32(_consts[8]))))
	dn = bG + gP
	if dm&(dm-1) == 0 {
		R = dn
		goto U
	}
	if e == gP {
		goto h
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(lp)+uint32(_consts[8]))))
	R = dn + lq
U:
	if R == e+bG {
		goto h
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if 0 <= aT {
		goto ct
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	gQ = lr & 63
	do = aT & 31
	if uint32(aT) <= 4294967263 {
		goto cu
	}
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	gR = ls&63 | gQ<<6
	if uint32(aT) < 4294967280 {
		goto cv
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(R)+3)))
	gS = do<<18&1835008 | (lt&63 | gR<<6)
	if gS == 1114112 {
		goto h
	}
	ar = gS
z:
	gT = ar + 1
	lu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if lu == 0 {
		goto cw
	}
	m.StepsLeft = b - 1
	Fn473(m, c+20, ar, gT)
	a = m.M
	b = m.StepsLeft
h:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if gZ&8 == 0 {
		goto c
	}
	bJ = h + 2
	bK = gZ & 7
	if bK == 0 {
		A = bJ
		goto A
	}
	if e == 0 {
		goto c
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(lE)+uint32(_consts[8]))))
	dt = bJ + ds
	if bK&(bK-1) == 0 {
		A = dt
		goto A
	}
	if e == ds {
		goto c
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(lF)+uint32(_consts[8]))))
	du = dt + g0
	if base.I32_popcnt(bK) == 2 {
		A = du
		goto A
	}
	if e == ds+g0 {
		goto c
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(lG)+uint32(_consts[8]))))
	A = du + lH
A:
	if A == e+bJ {
		goto c
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if 0 <= aU {
		goto cx
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	g1 = lI & 63
	dv = aU & 31
	if uint32(aU) <= 4294967263 {
		goto cy
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	g2 = lJ&63 | g1<<6
	if uint32(aU) < 4294967280 {
		goto cz
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	g3 = dv<<18&1835008 | (lK&63 | g2<<6)
	if g3 == 1114112 {
		goto c
	}
	as = g3
B:
	g4 = as + 1
	lL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if lL == 0 {
		goto cA
	}
	m.StepsLeft = b - 1
	Fn473(m, c+20, as, g4)
	a = m.M
	b = m.StepsLeft
c:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if ha&16 == 0 {
		goto b
	}
	bN = h + 2
	bO = ha & 15
	if bO == 0 {
		x = bN
		goto o
	}
	if e == 0 {
		goto b
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(lV)+uint32(_consts[8]))))
	dA = bN + dz
	if bO&(bO-1) == 0 {
		x = dA
		goto o
	}
	if e == dz {
		goto b
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(lW)+uint32(_consts[8]))))
	dB = dA + hb
	hc = base.I32_popcnt(bO)
	if hc == 2 {
		x = dB
		goto o
	}
	hd = dz + hb
	if e == hd {
		goto b
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(lX)+uint32(_consts[8]))))
	dC = dB + he
	if hc == 3 {
		x = dC
		goto o
	}
	if e == hd+he {
		goto b
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(lY)+uint32(_consts[8]))))
	x = dC + lZ
o:
	if x == e+bN {
		goto b
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if 0 <= aV {
		goto cB
	}
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	hf = l5 & 63
	dD = aV & 31
	if uint32(aV) <= 4294967263 {
		goto cC
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	hg = l6&63 | hf<<6
	if uint32(aV) < 4294967280 {
		goto cD
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	hh = dD<<18&1835008 | (l7&63 | hg<<6)
	if hh == 1114112 {
		goto b
	}
	at = hh
C:
	if 55295 < uint32(at) {
		goto cE
	}
	dE = at
cF:
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if l8&4 != 0 {
		goto cG
	}
	hi = dE
cH:
	aW = hi + g
	if aW < 0 {
		goto b
	}
	if 4293855232 <= uint32(aW^55296-1114112) {
		goto b6
	}
	goto b
cI:
	kK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if kK == 0 {
		goto cJ
	}
	m.StepsLeft = b - 1
	Fn473(m, c+20, 73, 74)
	a = m.M
	b = m.StepsLeft
	k = J
	goto a
by:
	if g == 105 {
		goto cI
	}
	if uint32(g) <= 4095 {
		goto cK
	}
	z = c + 32
	bq = 0
	if 918015 < uint32(g) {
		am = 7078
		L = bq
		an = bq
		goto i
	}
	br = 7079
	ks = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>13)&524286)+uint32(_consts[9]))))
	f2 = ks + int32(uint32(g)>>9)&31
	if 2169 < uint32(f2) {
		am = br
		L = bq
		an = bq
		goto i
	}
	K = int32(uint32(g) >> 4)
	aO = K & 31
	f3 = int32(*(*int16)(unsafe.Add(a, uint32(f2<<1)+uint32(_consts[10]))))
	f4 = f3 & 65535
	if 0 <= f3 {
		goto cL
	}
	cZ = f4&32767 + (K&24 | int32(uint32(aO)>>3))
	if 2170 <= uint32(cZ) {
		am = br
		L = aO
		an = K
		goto i
	}
	bs = K & 7
	f6 = bs + cZ + 1
	if 2169 < uint32(f6) {
		am = br
		L = bs
		an = K
		goto i
	}
	c0 = 1
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(f6<<(uint(c0)%32))+uint32(_consts[10]))))
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(cZ<<(uint(c0)%32))+uint32(_consts[10]))))
	f7 = bs
	f8 = ku | kv<<(uint(bs<<(uint(c0)%32)+2)%32)&196608
cM:
	f9 = f8 + g&15
	if uint32(f9) < 7080 {
		am = f9
		L = f7
		an = K
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(z))) = 1
cN:
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	aP = J
	bv = ky
	gg = kz
cO:
	switch gg&255 - 1 {
	case 0:
		k = aP
		goto a
	case 1:
		goto b8
	default:
		goto cc
	}
cK:
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>5)&134217726)+uint32(_consts[10]))))
	fW = 1
	r = int32(*(*uint16)(unsafe.Add(a, uint32((kr+g&63)<<(uint(fW)%32))+uint32(_consts[11]))))
	fX = r & 8
	fY = 3
	switch r&fY - fW {
	case 0:
		goto cP
	case 1:
		goto cQ
	case 2:
		bo = fY
		goto D
	default:
	}
	f0 = 0
	if fX == f0 {
		goto cR
	}
	f1 = f0
cS:
	cp = 0
	bp = int32(uint32(r) >> 4)
	cX = f1
	bd = cp
	cq = cp
	cr = cp
	cY = int32(uint32(r) >> 12)
V:
	eN = 16
	eO = cr | base.I64_extend_i32_u(int32(uint32(r)>>2)&1)<<48 | cq | base.I64_extend_i32_u(bp&255|cY<<8)<<(uint(eN)%64)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eO | (base.I64_extend_i32_u(cX)<<8 | bd)
	aP = bp
	bv = base.I32_wrap_i64(int64(uint64(eO) >> (uint(eN) % 64)))
	gg = base.I32_wrap_i64(bd)
	goto cO
cR:
	eM = 0
	bp = int32(uint32(r)>>5) & 3
	cX = int32(uint32(r)>>4) & 1
	bd = 1
	cq = eM
	cr = eM
	cY = 0
	goto V
D:
	if fX != 0 {
		f1 = bo
		goto cS
	}
	fZ = base.I32_extend16_s(r) >> 7
	bp = fZ
	cX = bo
	bd = 2
	cq = base.I64_extend_i32_u(int32(uint32(r)>>4)&1) << 32
	cr = base.I64_extend_i32_u(int32(uint32(r)>>5)&3) << 40
	cY = int32(uint32(fZ)>>8) & 255
	goto V
cQ:
	bo = 2
	goto D
cP:
	bo = 1
	goto D
i:
	ga = 1
	s = int32(*(*uint16)(unsafe.Add(a, uint32(am<<(uint(ga)%32))+uint32(_consts[11]))))
	bt = s & 8
	gb = 3
	switch s&gb - ga {
	case 0:
		goto cT
	case 1:
		goto cU
	case 2:
		bu = gb
		goto E
	default:
	}
	gd = 0
	if bt == gd {
		goto cV
	}
	ge = gd
cW:
	c1 = ge
	c2 = L
	c3 = int32(uint32(s) >> 12)
	c4 = bt
	c5 = int32(uint32(s) >> 4)
	c6 = 0
W:
	*(*int64)(unsafe.Add(a, uint32(z))) = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+5)) = uint8(c2)
	*(*uint8)(unsafe.Add(a, uint32(z)+4)) = uint8(c4)
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(c1)
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(c6)
	kw = int32(uint32(s)>>2) & 1
	*(*uint8)(unsafe.Add(a, uint32(z)+6)) = uint8(kw)
	kx = c5&255 | c3<<8
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(kx)
	goto cN
cL:
	f5 = f4 + aO
	if 2170 <= uint32(f5) {
		am = br
		L = aO
		an = K
		goto i
	}
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(f5<<1)+uint32(_consts[10]))))
	f7 = aO
	f8 = kt
	goto cM
cV:
	gf = 1
	c1 = int32(uint32(s)>>4) & gf
	c2 = L
	c3 = an
	c4 = bt
	c5 = int32(uint32(s)>>5) & 3
	c6 = gf
	goto W
E:
	if bt != 0 {
		ge = bu
		goto cW
	}
	gc = base.I32_extend16_s(s) >> 7
	c1 = bu
	c2 = int32(uint32(s)>>5) & 3
	c3 = int32(uint32(gc)>>8) & 255
	c4 = int32(uint32(s)>>4) & 1
	c5 = gc
	c6 = 2
	goto W
cU:
	bu = 2
	goto E
cT:
	bu = 1
	goto E
bA:
	bw = c + 20
	gh = 2
	bx = 4
	kC = m.G0
	N = kC - 16
	m.G0 = N
	gi = *(*int32)(unsafe.Add(a, uint32(bw)))
	kD = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	gj = gi << 1
	if uint32(gj) < uint32(gh) {
		goto cX
	}
	c7 = gj
cY:
	if uint32(c7) <= 4 {
		goto cZ
	}
	c8 = c7
c0:
	m.StepsLeft = b - 1
	Fn471(m, N+bx, gi, kD, c8, bx, bx)
	a = m.M
	b = m.StepsLeft
	kE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if kE == 1 {
		goto c1
	}
	kH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(bw))) = c8
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = kH
	m.G0 = N + 16
	kI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c9 = kI
	goto bB
cX:
	c7 = gh
	goto cY
cZ:
	c8 = bx
	goto c0
c1:
	kF = *(*int32)(unsafe.Add(a, uint32(N)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m.StepsLeft = b - 1
	Fn191(m, kF, kG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	kL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(kL) <= 1 {
		goto c2
	}
	dc = 0
c3:
	kT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gp = 2
	*(*int64)(unsafe.Add(a, uint32(kT+dc<<(uint(gp)%32)))) = 317827579977
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dc + gp
	k = J
	goto a
c2:
	by = c + 20
	gl = 2
	bz = 4
	kM = m.G0
	O = kM - 16
	m.G0 = O
	gm = *(*int32)(unsafe.Add(a, uint32(by)))
	kN = *(*int32)(unsafe.Add(a, uint32(by)+4))
	gn = gm << 1
	if uint32(gn) < uint32(gl) {
		goto c4
	}
	da = gn
c5:
	if uint32(da) <= 4 {
		goto c6
	}
	db = da
c7:
	m.StepsLeft = b - 1
	Fn471(m, O+bz, gm, kN, db, bz, bz)
	a = m.M
	b = m.StepsLeft
	kO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if kO == 1 {
		goto c8
	}
	kR = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(by))) = db
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = kR
	m.G0 = O + 16
	kS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dc = kS
	goto c3
c4:
	da = gl
	goto c5
c6:
	db = bz
	goto c7
c8:
	kP = *(*int32)(unsafe.Add(a, uint32(O)+8))
	kQ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	m.StepsLeft = b - 1
	Fn191(m, kP, kQ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	if aQ == 0 {
		goto c9
	}
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[12]))))
	if aQ == 378 {
		dd = gq
		gs = 3645
		goto da
	}
	gr = gq
db:
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[13]))))
	dd = gr
	gs = kU
da:
	bA = dd + 25312778
	gt = gs - dd - 2
	goto ce
c9:
	gr = 0
	goto db
cf:
	h = bA
	goto cg
ch:
	e = gt
	goto ci
cj:
	ao = aR & 255
	goto x
ck:
	ao = de<<6 | gv
	goto x
cl:
	ao = gw | de<<12
	goto x
cm:
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(k0) <= 1 {
		goto dc
	}
	dh = 0
dd:
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gC = 2
	gD = k8 + dh<<(uint(gC)%32)
	*(*int32)(unsafe.Add(a, uint32(gD)+4)) = gy
	*(*int32)(unsafe.Add(a, uint32(gD))) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dh + gC
	goto w
dc:
	bB = c + 20
	gz = 2
	bC = 4
	k1 = m.G0
	P = k1 - 16
	m.G0 = P
	gA = *(*int32)(unsafe.Add(a, uint32(bB)))
	k2 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	gB = gA << 1
	if uint32(gB) < uint32(gz) {
		goto de
	}
	df = gB
df:
	if uint32(df) <= 4 {
		goto dg
	}
	dg = df
dh:
	m.StepsLeft = b - 1
	Fn471(m, P+bC, gA, k2, dg, bC, bC)
	a = m.M
	b = m.StepsLeft
	k3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if k3 == 1 {
		goto di
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(bB))) = dg
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = k6
	m.G0 = P + 16
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dh = k7
	goto dd
de:
	df = gz
	goto df
dg:
	dg = bC
	goto dh
di:
	k4 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	k5 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m.StepsLeft = b - 1
	Fn191(m, k4, k5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	if e == 0 {
		goto k
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(k9)+uint32(_consts[8]))))
	ap = bD + la
	goto co
cp:
	aq = aS & 255
	goto y
cq:
	aq = di<<6 | gF
	goto y
cr:
	aq = gG | di<<12
	goto y
cs:
	lf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(lf) <= 1 {
		goto dj
	}
	dl = 0
dk:
	ln = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gM = 2
	gN = ln + dl<<(uint(gM)%32)
	*(*int32)(unsafe.Add(a, uint32(gN)+4)) = gI
	*(*int32)(unsafe.Add(a, uint32(gN))) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dl + gM
	goto k
dj:
	bE = c + 20
	gJ = 2
	bF = 4
	lg = m.G0
	Q = lg - 16
	m.G0 = Q
	gK = *(*int32)(unsafe.Add(a, uint32(bE)))
	lh = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	gL = gK << 1
	if uint32(gL) < uint32(gJ) {
		goto dl
	}
	dj = gL
dm:
	if uint32(dj) <= 4 {
		goto dn
	}
	dk = dj
do:
	m.StepsLeft = b - 1
	Fn471(m, Q+bF, gK, lh, dk, bF, bF)
	a = m.M
	b = m.StepsLeft
	li = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if li == 1 {
		goto dp
	}
	ll = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(bE))) = dk
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = ll
	m.G0 = Q + 16
	lm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dl = lm
	goto dk
dl:
	dj = gJ
	goto dm
dn:
	dk = bF
	goto do
dp:
	lj = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	lk = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	m.StepsLeft = b - 1
	Fn191(m, lj, lk)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	ar = aT & 255
	goto z
cu:
	ar = do<<6 | gQ
	goto z
cv:
	ar = gR | do<<12
	goto z
cw:
	lv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(lv) <= 1 {
		goto dq
	}
	dr = 0
dr:
	lD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gX = 2
	gY = lD + dr<<(uint(gX)%32)
	*(*int32)(unsafe.Add(a, uint32(gY)+4)) = gT
	*(*int32)(unsafe.Add(a, uint32(gY))) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dr + gX
	goto h
dq:
	bH = c + 20
	gU = 2
	bI = 4
	lw = m.G0
	S = lw - 16
	m.G0 = S
	gV = *(*int32)(unsafe.Add(a, uint32(bH)))
	lx = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	gW = gV << 1
	if uint32(gW) < uint32(gU) {
		goto ds
	}
	dp = gW
dt:
	if uint32(dp) <= 4 {
		goto du
	}
	dq = dp
dv:
	m.StepsLeft = b - 1
	Fn471(m, S+bI, gV, lx, dq, bI, bI)
	a = m.M
	b = m.StepsLeft
	ly = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if ly == 1 {
		goto dw
	}
	lB = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(bH))) = dq
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = lB
	m.G0 = S + 16
	lC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dr = lC
	goto dr
ds:
	dp = gU
	goto dt
du:
	dq = bI
	goto dv
dw:
	lz = *(*int32)(unsafe.Add(a, uint32(S)+8))
	lA = *(*int32)(unsafe.Add(a, uint32(S)+12))
	m.StepsLeft = b - 1
	Fn191(m, lz, lA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	as = aU & 255
	goto B
cy:
	as = dv<<6 | g1
	goto B
cz:
	as = g2 | dv<<12
	goto B
cA:
	lM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(lM) <= 1 {
		goto dx
	}
	dy = 0
dy:
	lU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g8 = 2
	g9 = lU + dy<<(uint(g8)%32)
	*(*int32)(unsafe.Add(a, uint32(g9)+4)) = g4
	*(*int32)(unsafe.Add(a, uint32(g9))) = as
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dy + g8
	goto c
dx:
	bL = c + 20
	g5 = 2
	bM = 4
	lN = m.G0
	T = lN - 16
	m.G0 = T
	g6 = *(*int32)(unsafe.Add(a, uint32(bL)))
	lO = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	g7 = g6 << 1
	if uint32(g7) < uint32(g5) {
		goto dz
	}
	dw = g7
dA:
	if uint32(dw) <= 4 {
		goto dB
	}
	dx = dw
dC:
	m.StepsLeft = b - 1
	Fn471(m, T+bM, g6, lO, dx, bM, bM)
	a = m.M
	b = m.StepsLeft
	lP = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if lP == 1 {
		goto dD
	}
	lS = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(bL))) = dx
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = lS
	m.G0 = T + 16
	lT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dy = lT
	goto dy
dz:
	dw = g5
	goto dA
dB:
	dx = bM
	goto dC
dD:
	lQ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(T)+12))
	m.StepsLeft = b - 1
	Fn191(m, lQ, lR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	at = aV & 255
	goto C
cC:
	at = dD<<6 | hf
	goto C
cD:
	at = hg | dD<<12
	goto C
cE:
	dE = at - 2048
	goto cF
cG:
	hi = 0 - dE
	goto cH
b9:
	bP = g
	goto ca
cb:
	ma = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ma) <= 1 {
		goto dE
	}
	bS = 0
dF:
	mi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ho = 2
	hp = mi + bS<<(uint(ho)%32)
	*(*int32)(unsafe.Add(a, uint32(hp)+4)) = hk
	*(*int32)(unsafe.Add(a, uint32(hp))) = bP
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bS + ho
	k = bS
	goto a
dE:
	bQ = c + 20
	hl = 2
	bR = 4
	mb = m.G0
	U = mb - 16
	m.G0 = U
	hm = *(*int32)(unsafe.Add(a, uint32(bQ)))
	mc = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	hn = hm << 1
	if uint32(hn) < uint32(hl) {
		goto dG
	}
	dF = hn
dH:
	if uint32(dF) <= 4 {
		goto dI
	}
	dG = dF
dJ:
	m.StepsLeft = b - 1
	Fn471(m, U+bR, hm, mc, dG, bR, bR)
	a = m.M
	b = m.StepsLeft
	md = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if md == 1 {
		goto dK
	}
	mg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dG
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = mg
	m.G0 = U + 16
	mh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bS = mh
	goto dF
dG:
	dF = hl
	goto dH
dI:
	dG = bR
	goto dJ
dK:
	me = *(*int32)(unsafe.Add(a, uint32(U)+8))
	mf = *(*int32)(unsafe.Add(a, uint32(U)+12))
	m.StepsLeft = b - 1
	Fn191(m, me, mf)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	mk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(mk) <= 1 {
		goto dL
	}
	dJ = 0
dM:
	ms = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hu = 2
	hv = ms + dJ<<(uint(hu)%32)
	*(*int32)(unsafe.Add(a, uint32(hv)+4)) = hq
	*(*int32)(unsafe.Add(a, uint32(hv))) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dJ + hu
	goto b
dL:
	bT = c + 20
	hr = 2
	bU = 4
	ml = m.G0
	V = ml - 16
	m.G0 = V
	hs = *(*int32)(unsafe.Add(a, uint32(bT)))
	mm = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	ht = hs << 1
	if uint32(ht) < uint32(hr) {
		goto dN
	}
	dH = ht
dO:
	if uint32(dH) <= 4 {
		goto dP
	}
	dI = dH
dQ:
	m.StepsLeft = b - 1
	Fn471(m, V+bU, hs, mm, dI, bU, bU)
	a = m.M
	b = m.StepsLeft
	mn = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if mn == 1 {
		goto dR
	}
	mq = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(bT))) = dI
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = mq
	m.G0 = V + 16
	mr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dJ = mr
	goto dM
dN:
	dH = hr
	goto dO
dP:
	dI = bU
	goto dQ
dR:
	mo = *(*int32)(unsafe.Add(a, uint32(V)+8))
	mp = *(*int32)(unsafe.Add(a, uint32(V)+12))
	m.StepsLeft = b - 1
	Fn191(m, mo, mp)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	av = dL
	dN = base.I32_popcnt(dM)
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == bV {
		W = dN
		X = au
		goto f
	}
	dO = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	if 0 <= dO {
		bW = av + 1
		goto X
	}
	if uint32(dO) < 4294967264 {
		bW = av + 2
		goto X
	}
	if 4294967279 < uint32(dO) {
		goto dT
	}
	hx = 3
dU:
	bW = av + hx
X:
	dP = dN - 1
	if dP != 0 {
		av = bW
		dN = dP
		goto dS
	}
	o = bW
	hy = dP
	goto bK
dT:
	hx = 4
	goto dU
bL:
	W = bV - o
	X = o
	goto f
bM:
	q = aX & 255
	aw = o + 1
	goto s
bN:
	q = dQ<<6 | hz
	aw = o + 2
	goto s
bO:
	q = hA | dQ<<12
	aw = o + 3
	goto s
bP:
	if q == dR {
		goto R
	}
	W = q
	X = au
	goto f
dV:
	if 4294967279 < uint32(dS) {
		goto dW
	}
	hD = 3
dX:
	C = B + hD
	goto S
bQ:
	if 4294967263 < uint32(dS) {
		goto dV
	}
	C = B + 2
	goto S
dW:
	hD = 4
	goto dX
bR:
	hE = 4
	goto bS
bT:
	ay = dW
	dY = base.I32_popcnt(dX)
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay == bX {
		Z = dY
		aa = ax
		goto g
	}
	dZ = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	if 0 <= dZ {
		bY = ay + 1
		goto Y
	}
	if uint32(dZ) < 4294967264 {
		bY = ay + 2
		goto Y
	}
	if 4294967279 < uint32(dZ) {
		goto dZ
	}
	hF = 3
d0:
	bY = ay + hF
Y:
	d0 = dY - 1
	if d0 != 0 {
		ay = bY
		dY = d0
		goto dY
	}
	p = bY
	hG = d0
	goto bU
dZ:
	hF = 4
	goto d0
bV:
	Z = bX - p
	aa = p
	goto g
bW:
	t = aZ & 255
	az = p + 1
	goto t
bX:
	t = d1<<6 | hH
	az = p + 2
	goto t
bY:
	t = hI | d1<<12
	az = p + 3
	goto t
u:
	Z = t
	aa = az
	goto g
bZ:
	if t == hJ {
		goto u
	}
	Z = t
	aa = ax
	goto g
b1:
	aA = a0 & 255
	a1 = y + 1
	goto v
b2:
	aA = d3<<6 | hL
	a1 = y + 2
	goto v
b3:
	aA = hM | d3<<12
	a1 = y + 3
	goto v
b4:
	mF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(mF) <= 1 {
		goto d1
	}
	d7 = 0
d2:
	mN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hQ = 2
	hR = mN + d7<<(uint(hQ)%32)
	*(*int32)(unsafe.Add(a, uint32(hR)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(hR))) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d7 + hQ
	goto b5
d1:
	bZ = c + 20
	hN = 2
	b0 = 4
	mG = m.G0
	ab = mG - 16
	m.G0 = ab
	hO = *(*int32)(unsafe.Add(a, uint32(bZ)))
	mH = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	hP = hO << 1
	if uint32(hP) < uint32(hN) {
		goto d3
	}
	d5 = hP
d4:
	if uint32(d5) <= 4 {
		goto d5
	}
	d6 = d5
d6:
	m.StepsLeft = b - 1
	Fn471(m, ab+b0, hO, mH, d6, b0, b0)
	a = m.M
	b = m.StepsLeft
	mI = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if mI == 1 {
		goto d7
	}
	mL = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d6
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = mL
	m.G0 = ab + 16
	mM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d7 = mM
	goto d2
d3:
	d5 = hN
	goto d4
d5:
	d6 = b0
	goto d6
d7:
	mJ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	mK = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	m.StepsLeft = b - 1
	Fn191(m, mJ, mK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hY = ac
	b4 = d9
	hZ = mZ
	goto O
bo:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d9
	b1 = aB - 1
	if b1 == d9 {
		goto d8
	}
	hT = b1 << 2
	if hT == 0 {
		b3 = ac
		a3 = b1
		goto P
	}
	base.MemoryCopy(m, ac, ac+4, hT)
	b3 = ac
	a3 = b1
	goto P
bp:
	b2 = c + 20
	mQ = m.G0
	ad = mQ - 16
	m.G0 = ad
	ea = 4
	hU = *(*int32)(unsafe.Add(a, uint32(b2)))
	mR = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	hV = hU << 1
	if uint32(hV) <= uint32(ea) {
		goto d9
	}
	eb = hV
ea:
	hW = 4
	m.StepsLeft = b - 1
	Fn471(m, ad+ea, hU, mR, eb, hW, hW)
	a = m.M
	b = m.StepsLeft
	mS = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if mS == 1 {
		goto eb
	}
	mV = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(b2))) = eb
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = mV
	m.G0 = ad + 16
	mW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a2 = mW
	goto bq
d9:
	eb = ea
	goto ea
eb:
	mT = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	mU = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	m.StepsLeft = b - 1
	Fn191(m, mT, mU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
br:
	base.MemoryCopy(m, a2+4, a2, hX)
	goto bs
bt:
	mY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hY = b3
	b4 = a3
	hZ = mY
	goto O
be:
	b5 = c + 20
	m0 = m.G0
	ae = m0 - 16
	m.G0 = ae
	ed = 4
	h0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m1 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	h1 = h0 << 1
	if uint32(h1) <= uint32(ed) {
		goto ec
	}
	ee = h1
ed:
	h2 = 4
	m.StepsLeft = b - 1
	Fn471(m, ae+ed, h0, m1, ee, h2, h2)
	a = m.M
	b = m.StepsLeft
	m2 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if m2 == 1 {
		goto ee
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ee
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = m5
	m.G0 = ae + 16
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h3 = m6
	goto bf
ec:
	ee = ed
	goto ed
ee:
	m3 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	m4 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	m.StepsLeft = b - 1
	Fn191(m, m3, m4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	b6 = c + 20
	h5 = 2
	b7 = 4
	na = m.G0
	af = na - 16
	m.G0 = af
	h6 = *(*int32)(unsafe.Add(a, uint32(b6)))
	nb = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	h7 = h6 << 1
	if uint32(h7) < uint32(h5) {
		goto ef
	}
	ef = h7
eg:
	if uint32(ef) <= 4 {
		goto eh
	}
	eg = ef
ei:
	m.StepsLeft = b - 1
	Fn471(m, af+b7, h6, nb, eg, b7, b7)
	a = m.M
	b = m.StepsLeft
	nc = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if nc == 1 {
		goto ej
	}
	nf = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(b6))) = eg
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = nf
	m.G0 = af + 16
	ng = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eh = ng
	goto bd
ef:
	ef = h5
	goto eg
eh:
	eg = b7
	goto ei
ej:
	nd = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(af)+12))
	m.StepsLeft = b - 1
	Fn191(m, nd, ne)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	aD = a4
	ii = ih
	u = a5
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ij)
	a6 = 16
	nk = int32(uint32(ij) >> (uint(a6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(u+2))) = uint8(nk)
	ik = 4
	il = *(*int32)(unsafe.Add(a, uint32(aD+ik)))
	*(*uint16)(unsafe.Add(a, uint32(u+3))) = uint16(il)
	im = 8
	in = *(*int32)(unsafe.Add(a, uint32(aD+im)))
	*(*uint16)(unsafe.Add(a, uint32(u+6))) = uint16(in)
	io = 12
	ip = *(*int32)(unsafe.Add(a, uint32(aD+io)))
	*(*uint16)(unsafe.Add(a, uint32(u+9))) = uint16(ip)
	nl = int32(uint32(il) >> (uint(a6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(u+5))) = uint8(nl)
	nm = int32(uint32(in) >> (uint(a6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(u+im))) = uint8(nm)
	nn = int32(uint32(ip) >> (uint(a6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(u+11))) = uint8(nn)
	iq = aD + a6
	ca = ii + ik
	if ie&2147483644 != ca {
		aD = iq
		ii = ca
		u = u + io
		goto ek
	}
	if el == 0 {
		l = ca
		n = a5
		cc = a4
		i = c
		cd = ei
		aE = b9
		a7 = d
		ce = ej
		a8 = j
		goto n
	}
	ir = iq
	em = ca
	goto ba
a5:
	m.StepsLeft = b - 1
	Fn1062(m, cc)
	a = m.M
	b = m.StepsLeft
	goto a6
q:
	if aE == 0 {
		aH = i
		aI = a7
		aJ = a8
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	aH = i
	aI = a7
	aJ = a8
	goto d
el:
	if l == 0 {
		goto q
	}
	ah = n
	ep = l
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ep == 1 {
		goto F
	}
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	iH = 1
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(ah+iH))))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(ah+2))))
	iI = 16
	iJ = nB | (nC<<8 | nD<<(uint(iI)%32))
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(ah+3))))
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(ah+5))))
	iK = nE | nF<<(uint(iI)%32) - iH
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if eq < iL {
		goto en
	}
	iM = 1
	iN = iL<<(uint(iM)%32) | iM
	m.StepsLeft = b - 1
	er = Fn4037(m, l4, iN)
	a = m.M
	b = m.StepsLeft
	es = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < es {
		goto eo
	}
	et = es
ep:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = iN
	*(*int32)(unsafe.Add(a, uint32(l1))) = er
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = et + 1
	*(*int64)(unsafe.Add(a, uint32(er+et<<3))) = base.I64_extend_i32_u(iJ) | base.I64_extend_i32_u(iK)<<32
eq:
	iP = ep - 2
	if iP != 0 {
		ah = ah + 6
		ep = iP
		goto em
	}
	goto q
a7:
	if l&1 != 0 {
		goto p
	}
	eo = 0
	iv = l + 1
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iw = iv - 1
	if 2 <= uint32(iw) {
		goto es
	}
	iz = 3
	iA = n + l*iz
	nu = int32(*(*uint16)(unsafe.Add(a, uint32(iA-iz))))
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(iA-1))))
	if 1114112 < uint32(nu|nv<<16) {
		goto p
	}
	ag = n
	ba = l
	iB = 0
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iC = 2
	if uint32(iC) <= uint32(ba) {
		goto eu
	}
	cf = ba
ev:
	if ba == 1 {
		goto a3
	}
	nw = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+3)))
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+5)))
	iD = 16
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	iE = nw | nx<<(uint(iD)%32) + iB - (ny | nz<<(uint(iD)%32) | nA<<8)
	iF = ba - cf
	if iF != 0 {
		ag = ag + cf*3
		ba = iF
		iB = iE
		goto et
	}
	if n != 0 {
		goto el
	}
	cj = l
	ck = iE
	cl = aE
	goto m
es:
	a9 = eo + n
	ix = 3
	np = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(a9+1))))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(a9+2))))
	iy = 16
	ns = int32(*(*uint16)(unsafe.Add(a, uint32(a9+ix))))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(a9+5))))
	if uint32(np|(nq<<8|nr<<(uint(iy)%32))) < uint32(ns|nt<<(uint(iy)%32)) {
		eo = eo + ix
		iv = iw
		goto er
	}
	goto p
eu:
	cf = iC
	goto ev
en:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = eq + 1
	nG = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(nG+eq<<3))) = base.I64_extend_i32_u(iJ) | base.I64_extend_i32_u(iK)<<32
	goto eq
eo:
	iO = es << 3
	if iO != 0 {
		goto ew
	}
ex:
	nI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	et = nI
	goto ep
ew:
	nH = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, er, nH, iO)
	goto ex
aW:
	iS = bb
	goto aX
aY:
	eA = eu
	eB = 1
	eC = aF
	goto a2
a0:
	ci = i + 32
	i0 = 3
	nQ = base.I32_div_u_s(ev, i0)
	ew = 1
	nR = m.G0
	ai = nR - 16
	m.G0 = ai
	i1 = 4
	i2 = *(*int32)(unsafe.Add(a, uint32(ci)))
	nS = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	i3 = ch + (nQ + ew)
	i4 = i2 << (uint(ew) % 32)
	if uint32(i4) < uint32(i3) {
		goto ey
	}
	ex = i4
ez:
	if uint32(ex) <= 4 {
		goto eA
	}
	ey = ex
eB:
	m.StepsLeft = b - 1
	Fn471(m, ai+i1, i2, nS, ey, ew, i0)
	a = m.M
	b = m.StepsLeft
	nT = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if nT == 1 {
		goto eC
	}
	nW = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ey
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = nW
	m.G0 = ai + 16
	nX = *(*int32)(unsafe.Add(a, uint32(i)+36))
	ez = nX
	goto a1
ey:
	ex = i3
	goto ez
eA:
	ey = i1
	goto eB
eC:
	nU = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	nV = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	m.StepsLeft = b - 1
	Fn191(m, nU, nV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	ja = 2
	eE = ja
	eF = ja
	cs = cn
	be = cn
	goto I
aF:
	eD = jb
	goto aG
aH:
	eE = eD
	eF = 2
	cs = cn
	be = eQ
	goto I
aI:
	jh = 1
	goto aJ
aK:
	jj = ji
	goto aL
eD:
	jA = 1
	n9 = m.G0
	E = n9 - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = jA
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = jA
	eU = 154618822656
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = base.I64_extend_i32_u(E+8) | eU
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = base.I64_extend_i32_u(E+12) | eU
	m.StepsLeft = b - 1
	Fn197(m, 8389145, E+16, 25312004)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	goto eD
J:
	jp = 2
	if eH&255 == jp {
		aH = c
		aI = d
		aJ = j
		goto d
	}
	jq = 4
	jr = jp
	js = aG
	jt = w
	ct = cs
	goto aQ
aN:
	jm = jk
	jn = aG
	jo = w
	eS = int64(uint64(be) >> 32)
	eT = be
	goto aP
aR:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = eI + 1
	n6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(n6+eI<<3))) = base.I64_extend_i32_u(ju) | base.I64_extend_i32_u(jv)<<32
	goto aU
aS:
	jz = eK << 3
	if jz != 0 {
		goto eE
	}
eF:
	n8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eL = n8
	goto aT
eE:
	n7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, eJ, n7, jz)
	goto eF
}
func Fn5501(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var jk uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, jl, ak, P, d, dI, jm, aI, o, dJ, dK, bu, dL, jn, dM, dN int32
	var jo, jp, dO, jq, jr, A, js, jt, ju, dP, jv, jw, jx, al, jy, jz int32
	var jA, jB, jC, jD, bv, jE, jF, jG, dQ, bw, jH, dR, jI, jJ, jK, jL int32
	var jM, aJ, jN, dS, jO, dT, dU, dV, jP, jQ, jR, dW, jS, jT, dX, jU int32
	var i, aK, jV, jW, jX, am, jY, p, aL, jZ, dY, j0, j1, j2, j3, j4 int32
	var dZ, j5, d0, d1, d2, j6, j7, d3, j8, d4, d5, bx, by, j9, w, ka int32
	var d6, bz, d7, d8, d9, bA, kb, kc, ea, kd, ke, eb, kf, kg, kh, ki int32
	var ec, bB, kj, kk, kl, ed, ee, km, q, aM, kn, ef, ko, kp, kq, kr int32
	var ks, eg, kt, eh, ei, ej, ku, kv, ek, kw, el, em, bC, bD, kx, x int32
	var ky, en, bE, eo, ep, eq, bF, kz, kA, er, kB, kC, es, kD, kE, kF int32
	var kG, et, bG, kH, kI, kJ, eu, bH, c, kK, kL, kM, an, kN, kO, kP int32
	var kQ, ev, kR, kS, bI, kT, ew, ex, kU, kV, kW, kX, kY, ey, kZ, ez int32
	var eA, k0, k1, k2, k3, k4, eB, k5, k6, l, eC, j, eD, ao, bJ, eE int32
	var bK, aN, eF, bL, k7, bM, Q, k8, eG, k9, la, eH, bN, lb, bO, bP int32
	var lc, bQ, ld, le, lf, lg, lh, li, lj, aO, bR, lk, bS, bT, eI, B int32
	var y, bU, eJ, ap, ll, lm, r, ln, aq, eK, bV, eL, aP, eM, eN, eO int32
	var eP, bW, eQ, eR, eS, lo, eT, eU, eV, eW, eX, bX, bY, bZ, eY, lp int32
	var eZ, e0, e1, b0, b1, e2, lq, lr, e3, e4, ls, lt, aQ, lu, R, S int32
	var e5, lv, e6, aR, e7, lw, b2, e8, lx, e9, fa, fb, ly, b3, fc, lz int32
	var fd, fe, lA, lB, lC, lD, lE, ff, lF, fg, fh, fi, fj, fk, fl, lG int32
	var T, U, V, fm, b4, lH, lI, lJ, lK, lL, lM, lN, lO, lP, fn, b5 int32
	var fo, ar, lQ, lR, s, lS, as, fp, b6, fq, aS, fr, fs, ft, fu, b7 int32
	var fv, fw, fx, lT, fy, fz, fA, fB, fC, b8, b9, ca, fD, lU, fE, fF int32
	var fG, cb, cc, fH, lV, lW, fI, fJ, lX, lY, aT, lZ, fK, fL, cd, ce int32
	var l3, l4, l5, l6, l7, l8, l9, ma, aU, cf, mb, mc, cg, ch, fM, z int32
	var C, ci, fN, at, md, me, t, mf, au, fO, cj, fP, aV, fQ, fR, fS int32
	var fT, ck, fU, fV, fW, mg, fX, fY, fZ, f0, f1, cl, cm, cn, f2, mh int32
	var f3, f4, f5, co, cp, f6, mi, mj, f7, f8, mk, ml, aW, mm, W, X int32
	var f9, mn, ga, aX, gb, mo, cq, gc, mp, gd, ge, gf, mq, cr, gg, mr int32
	var gh, gi, ms, mt, mu, mv, mw, gj, mx, gk, gl, gm, gn, cs, gp, gq int32
	var my, Y, Z, aa, gr, ct, mz, mA, mB, mC, mD, mE, mF, mG, mH, gs int32
	var cu, gt, av, mI, mJ, u, mK, aw, gu, cv, gv, aY, gw, gx, gy, gz int32
	var cw, gA, gB, gC, mL, gD, gE, gF, gG, gH, cx, cy, cz, gI, mM, gJ int32
	var gK, gL, cA, cB, gM, mN, mO, gN, gO, mP, mQ, aZ, mR, gP, mS, cC int32
	var D, mT, gQ, cD, gR, mU, ax, gS, cE, ab, ac, gT, mV, gU, a0, gV int32
	var mW, cF, gW, mX, gX, gY, gZ, mY, cG, g0, mZ, g1, g2, m0, m1, m2 int32
	var m3, m4, ay, g3, g4, a1, cH, g5, g6, az, m5, m6, cI, cJ, g7, g8 int32
	var g9, m7, m8, a2, ha, m9, na, nb, hb, a3, a4, ad, a5, hc, cK, nc int32
	var nd, ne, nf, ng, nh, ni, nj, nk, hd, he, aA, nl, nm, v, nn, aB int32
	var hf, cL, hg, a6, hh, hi, hj, hk, cM, hl, hm, hn, no, ho, hp, hq int32
	var hr, hs, cN, cO, cP, ht, np, hu, hv, hw, cQ, cR, hx, nq, nr, hy int32
	var hz, ns, nt, a7, nu, nv, hA, a8, a9, cS, hB, hC, ba, nw, nx, cT int32
	var cU, hD, hE, hF, hG, hH, ny, bb, nz, hI, nA, bc, nB, ae, nC, nD int32
	var cV, nE, hJ, nF, hK, nG, nH, hL, cW, hM, aC, hN, hO, hP, nI, nJ int32
	var hQ, nK, nL, hR, cX, hS, f, hT, hU, hV, nM, hW, bd, nN, hX, nO int32
	var nP, nQ, nR, nS, hY, nT, hZ, h0, be, nU, nV, nW, nX, nY, nZ, n0 int32
	var n1, n2, n3, h1, n4, h2, n5, n6, n7, n8, n9, oa, ob, oc, od, oe int32
	var of, og, E, cY, oh, oi, F, cZ, oj, h3, aD, aE, K, c0, h4, h5 int32
	var h6, h7, bf, h8, af, h9, ok, ia, c1, ol, om, on, oo, op, oq, or int32
	var bg, c2, e, c3, ib, os, ot, bh, ic, c4, c5, ou, bi, ov, ow, ox int32
	var oy, h, c6, bj, oz, oA, oB, G, id, oC, oD, oE, oF, oG, oH, oI int32
	var c7, bk, oJ, oK, c8, aF, ie, oL, oM, oN, ig, oO, ih, oP, ii, oQ int32
	var oR, oS, L, ij, oT, ik, oU, oV, il, oW, oX, im, oY, c9, oZ, o0 int32
	var o1, o2, in, o3, o4, o5, io, o6, H, da, o7, db, o8, k, ip, iq int32
	var ir, n, g, ag, is, dc, it, dd, iu, iv, de, o9, iw, ix, df, iy int32
	var iz, dg, dh, iA, pa, di, N, dj, dk, dl, iB, iC, dm, pb, pc, iD int32
	var bl, dn, bm, pd, ah, bn, pe, do, pf, pg, ph, pi, pj, pk, pl, pm int32
	var pn, po, pp, iE, iF, bo, iG, bp, iH, pq, pr, iI, iJ, dp, dq, iK int32
	var dr, iL, iM, iN, iO, iP, ds, iQ, dt, iR, du, dv, iS, ps, pt, pu int32
	var iT, iU, pv, pw, iV, iW, dw, iX, iY, px, iZ, i0, dx, dy, i1, dz int32
	var i2, i3, i4, i5, i6, dA, i7, dB, i8, dC, dD, i9, py, O, ai, aj int32
	var pz, pA, ja, pB, aG, pC, I, dE, pD, pE, J, dF, pF int32
	var jb, pG, pH, jc float64
	var jd, bq, je, jf, jg, jh, ji, pI, pJ, pK, pL, pM, pN, pO, pP, pQ int64
	var jj, pR, pS, pT, dG, dH, pU, pV, br, bs, pW, bt int64
	_, _, _, _, _, _, _, _, _, _, _ = jw, jz, jE, kj, kH, lu, lZ, mm, mR, nu, ox
	aH = 0
	jl = m.G0
	ak = jl - 16
	m.G0 = ak
	P = m.G0
	d = P + -64
	m.G0 = d
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	jm = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = P + -12
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = jm
	aI = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = dI
	o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	dJ = *(*int32)(unsafe.Add(a, uint32(o)+728))
	if dJ != 0 {
		goto aj
	}
	jb = *(*float64)(unsafe.Add(a, uint32(o)+696))
	if base.F64_eq(jb, float64(1)) != 0 {
		bu = 0
		goto B
	}
	dK = -1
	if base.F64_eq(jb, float64(0)) != 0 {
		h3 = dK
		goto C
	}
	jd = *(*int64)(unsafe.Add(a, uint32(o)+712))
	bq = *(*int64)(unsafe.Add(a, uint32(o)+720))
	*(*int64)(unsafe.Add(a, uint32(o)+712)) = bq
	je = jd ^ jd<<23
	jf = bq ^ (int64(uint64(bq)>>26) ^ int64(uint64(je)>>17)) ^ je
	*(*int64)(unsafe.Add(a, uint32(o)+720)) = jf
	pG = *(*float64)(unsafe.Add(a, uint32(o)+704))
	m.StepsLeft = b - 1
	pH = Fn5608(m, base.F64_mul(base.F64_convert_i64_u((jf+bq)&9007199254740991), float64(1.1102230246251565e-16)))
	a = m.M
	b = m.StepsLeft
	jc = base.F64_floor(base.F64_mul(pG, pH))
	if base.F64_lt(jc, float64(4.294967295e+09)) == 0 {
		bu = dK
		goto B
	}
	bu = base.I32_trunc_sat_f64_u(jc)
B:
	*(*int32)(unsafe.Add(a, uint32(o)+728)) = bu
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aI
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dL
	jn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = P + -24
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = jn
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(dL)
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dM != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8617304
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(h5))) = h6
	m.G0 = h4 - -64
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = c0
	if c0 != 0 {
		goto al
	}
am:
	m.G0 = bf + 16
	m.StepsLeft = b
	return
C:
	*(*int32)(unsafe.Add(a, uint32(o)+728)) = h3
	aD = l0
	aE = l1
	K = l2
	c0 = 0
	h4 = d
	h5 = aI
	h6 = dI
	h7 = aH
	bf = ak
	goto D
aj:
	h3 = dJ - 1
	goto C
an:
	oi = m.G0
	F = oi - 1056
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 8535992
	cZ = F + 32
	m.StepsLeft = b - 1
	Fn3720(m, cZ, 8452071, F+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(F))) = cZ
	oj = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	Fn973(m, oj, 8631474, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = cZ
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	og = m.G0
	E = og - 1056
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 8535992
	cY = E + 32
	m.StepsLeft = b - 1
	Fn3720(m, cY, 8452071, E+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(E))) = cY
	oh = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	Fn973(m, oh, 8631474, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = cY
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dN = P + -16
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(o)+736)))
	if jo != 0 {
		goto r
	}
	jp = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if 1 < jp {
		goto r
	}
	dO = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if dO == 0 {
		goto r
	}
	jq = *(*int32)(unsafe.Add(a, uint32(dO+56)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+8))
	if jr != 0 {
		goto ap
	}
r:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
aq:
	jL = *(*int32)(unsafe.Add(a, uint32(d)+60))
	jM = m.G0
	aJ = jM - 16
	m.G0 = aJ
	jN = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	dS = Fn918(m, jN, 1, aJ+8)
	a = m.M
	b = m.StepsLeft
	if dS != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	jg = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	jh = 1000000000
	ji = base.I64_div_u_s(jg, jh)
	*(*int64)(unsafe.Add(a, uint32(d))) = ji
	pI = jg - ji*jh
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(pI)
as:
	m.G0 = aJ + 16
	pJ = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	pK = *(*int64)(unsafe.Add(a, uint32(d)))
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = dT + 1
	dU = l1 + 160
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	jP = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	dW = *(*int32)(unsafe.Add(a, uint32(jR)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(dW)+824))
	if jS == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = jL
	jT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = jT
	dX = P + -56
	jU = m.G0
	i = jU - 32
	m.G0 = i
	aK = dW + 816
	jV = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if jV != 0 {
		goto au
	}
av:
	hL = l0
	cW = l1
	hM = l2
	aC = d
	hN = aH
	hO = ak
	hP = 1
aw:
	m.G0 = i + 32
	nI = *(*int32)(unsafe.Add(a, uint32(aC)))
	nJ = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nJ
	hQ = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	nK = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = nK - 1
	if hP == 0 {
		goto an
	}
	nL = *(*int32)(unsafe.Add(a, uint32(cW)+88))
	hR = hL
	cX = cW
	hS = hM
	f = aC
	hT = nL
	hU = hN
	hV = hO
ax:
	nM = *(*int32)(unsafe.Add(a, uint32(hT)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(nM)+708))
	if hW != 0 {
		goto ay
	}
az:
	ob = *(*int32)(unsafe.Add(a, uint32(f)+48))
	oc = *(*int32)(unsafe.Add(a, uint32(f)+40))
	od = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(oc))) = od
	oe = *(*int32)(unsafe.Add(a, uint32(f)+52))
	of = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aD = hR
	aE = cX
	K = hS
	c0 = ob
	h4 = f
	h5 = oe
	h6 = of
	h7 = hU
	bf = hV
	goto D
ap:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = A
	if A != 0 {
		goto aA
	}
aB:
	m.StepsLeft = b - 1
	jD = Fn5648(m, o+664, l1, dN, d, 8637760)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bv != 0 {
		goto aC
	}
aD:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if dQ != 2 {
		goto aE
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bw == 0 {
		goto s
	}
	jH = *(*int32)(unsafe.Add(a, uint32(d)))
	dR = 1
	jI = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bw)+4)), base.Ui32(dR)))
	if jI != dR {
		goto s
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(jH)+112))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+348))
	m.StepsLeft = b - 1
	m.T0[jK].(func(*base.Module, int32))(m, bw)
	a = m.M
	b = m.StepsLeft
s:
	if jD == 0 {
		goto ao
	}
	goto aq
aA:
	js = 8485822
	jt = 0
	ju = P + -32
	dP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+8))))
	jv = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(jv) <= uint32(dP) {
		goto aF
	}
aG:
	jw = 4
	jx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+4))))
	al = jx + dP*40
	jy = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(al))), uint32(js))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(al)+4)), uint32(jt))
	jz = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(al)+8)), uint32(ju))
	jA = 851969
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(al)+32)), uint32(jA))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(al)+24)), uint32(jy))
	jB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+8))))
	jC = jB + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+8)), uint32(jC))
	goto aB
aF:
	m.StepsLeft = b - 1
	Fn5250(m, A)
	a = m.M
	b = m.StepsLeft
	goto aG
aC:
	jE = 8
	jF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bv)+8))))
	jG = jF - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bv)+8)), uint32(jG))
	goto aD
aE:
	if uint32(dQ) < 2 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	jO = m.G1
	*(*int32)(unsafe.Add(a, uint32(jO+40))) = dS
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(dU))) = dT
	hR = l0
	cX = l1
	hS = l2
	f = d
	hT = dV
	hU = aH
	hV = ak
	goto ax
au:
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	am = jX
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = *(*int32)(unsafe.Add(a, uint32(am)))
	p = *(*int32)(unsafe.Add(a, uint32(jY)+12))
	if p == 0 {
		goto g
	}
	aL = p & -1048576
	jZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if jZ != 0 {
		goto g
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	j0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dY)+8))))
	if j0 != 0 {
		goto aI
	}
	dZ = aL - -64
	j5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dZ+int32(uint32(p)>>6)&16380-256)))))
	d0 = int32(uint32(p) >> 3)
	if int32(uint32(j5)>>(uint(d0)%32))&1 != 0 {
		goto g
	}
	d1 = 1
	d2 = d0&131071 + d1
	j6 = 0
	j7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dZ+int32(uint32(d2)>>3)&32764-256)))))
	if int32(uint32(j7)>>(uint(d2)%32))&d1 == j6 {
		goto g
	}
	d3 = 7
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	d4 = *(*int32)(unsafe.Add(a, uint32(j8<<2)+uint32(_consts[4])))
	if uint32(d3) <= uint32(d4) {
		goto aJ
	}
	d5 = d4
aK:
	bx = p | d5
	by = 0
	j9 = m.G0
	w = j9 - 16
	m.G0 = w
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(by)
	ka = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(ka+172)))
	if d6 != 0 {
		goto aL
	}
	d9 = by
aM:
	bA = bx & -1048576
	kb = *(*int32)(unsafe.Add(a, uint32(bA)))
	if kb == 0 {
		goto aN
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bx&-8-8)))
	ea = kc & -4
aO:
	kd = *(*int32)(unsafe.Add(a, uint32(ea)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+12))
	if ke != 1 {
		goto aP
	}
	ec = d9
aQ:
	if ec == 0 {
		goto E
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bB == 0 {
		goto E
	}
	kj = 8
	kk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bB)+8))))
	kl = kk - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bB)+8)), uint32(kl))
E:
	m.G0 = w + 16
g:
	ee = *(*int32)(unsafe.Add(a, uint32(am)))
	km = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+160)))
	if km != 1 {
		goto F
	}
	q = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	if q == 0 {
		goto h
	}
	aM = q & -1048576
	kn = *(*int32)(unsafe.Add(a, uint32(aM)))
	if kn != 0 {
		goto h
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	ko = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ef)+8))))
	if ko != 0 {
		goto aR
	}
	eg = aM - -64
	kt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eg+int32(uint32(q)>>6)&16380-256)))))
	eh = int32(uint32(q) >> 3)
	if int32(uint32(kt)>>(uint(eh)%32))&1 != 0 {
		goto h
	}
	ei = 1
	ej = eh&131071 + ei
	ku = 0
	kv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eg+int32(uint32(ej)>>3)&32764-256)))))
	if int32(uint32(kv)>>(uint(ej)%32))&ei == ku {
		goto h
	}
	ek = 7
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	el = *(*int32)(unsafe.Add(a, uint32(kw<<2)+uint32(_consts[4])))
	if uint32(ek) <= uint32(el) {
		goto aS
	}
	em = el
aT:
	bC = q | em
	bD = 0
	kx = m.G0
	x = kx - 16
	m.G0 = x
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(bD)
	ky = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(ky+172)))
	if en != 0 {
		goto aU
	}
	eq = bD
aV:
	bF = bC & -1048576
	kz = *(*int32)(unsafe.Add(a, uint32(bF)))
	if kz == 0 {
		goto aW
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bC&-8-8)))
	er = kA & -4
aX:
	kB = *(*int32)(unsafe.Add(a, uint32(er)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+12))
	if kC != 1 {
		goto aY
	}
	et = eq
aZ:
	if et == 0 {
		goto G
	}
	bG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bG == 0 {
		goto G
	}
	kH = 8
	kI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bG)+8))))
	kJ = kI - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bG)+8)), uint32(kJ))
G:
	m.G0 = x + 16
h:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	c = *(*int32)(unsafe.Add(a, uint32(am)))
	kK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	an = *(*int32)(unsafe.Add(a, uint32(kM)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(an)+792))
	*(*int32)(unsafe.Add(a, uint32(an)+792)) = kN + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = an
	kO = *(*int32)(unsafe.Add(a, uint32(an)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = kO
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = l1 + 12
	kP = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = i + 20
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = kQ
	ev = 0
	kR = *(*int32)(unsafe.Add(a, uint32(an)))
	m.StepsLeft = b - 1
	kS = Fn6436(m, kR, l1, i+28)
	a = m.M
	b = m.StepsLeft
	if kS == ev {
		ae = ev
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(dX)))
	kT = *(*int32)(unsafe.Add(a, uint32(bI)))
	ew = *(*int32)(unsafe.Add(a, uint32(kT)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	kU = *(*int32)(unsafe.Add(a, uint32(ex)))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+4)))
	if kV&16 == 0 {
		goto H
	}
	kW = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(kY)+328))
	if ey == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	m.T0[ey].(func(*base.Module, int32, int32))(m, i+8, bI)
	a = m.M
	b = m.StepsLeft
	kZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	eA = kZ
a0:
	k0 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[16])))
	k2 = *(*int32)(unsafe.Add(a, uint32(eA)+16))
	m.StepsLeft = b - 1
	pL = m.T0[k2].(func(*base.Module, int32, int32) int64)(m, i+8, k1)
	a = m.M
	b = m.StepsLeft
	k3 = *(*int32)(unsafe.Add(a, uint32(dX)))
	k4 = *(*int32)(unsafe.Add(a, uint32(k3&-1048576)))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+152))
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if eB == k5 {
		goto a1
	}
	gQ = eB
a2:
	cD = gQ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cD
	if cD != 0 {
		goto a3
	}
	hH = 0
	ny = m.G0
	bb = ny - 16
	m.G0 = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = hH
	*(*int32)(unsafe.Add(a, uint32(bb))) = hH
	m.StepsLeft = b - 1
	nz = Fn10873(m, 8584077, bb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = nz
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	goto av
aI:
	j1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(j1)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto g
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn3508(m, j2, p, j4)
	a = m.M
	b = m.StepsLeft
	goto g
aJ:
	d5 = d3
	goto aK
aL:
	bz = *(*int32)(unsafe.Add(a, uint32(d6)+76))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bz
	if bz != 0 {
		goto a5
	}
a6:
	d8 = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(d8)
	d9 = d8
	goto aM
a5:
	d7 = 0
	m.StepsLeft = b - 1
	Fn1154(m, bz, 8495374, d7, w+8, 31, d7)
	a = m.M
	b = m.StepsLeft
	goto a6
a7:
	ed = 0
	m.StepsLeft = b - 1
	Fn10874(m, ed, ed)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	ea = bA + 32
	goto aO
aP:
	eb = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(eb)+3444))
	if kf == 0 {
		goto a7
	}
	kg = *(*int32)(unsafe.Add(a, uint32(eb)+3440))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	m.StepsLeft = b - 1
	Fn3524(m, kh, bx)
	a = m.M
	b = m.StepsLeft
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	ec = ki
	goto aQ
F:
	hK = am + 8
	nG = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if uint32(hK) < uint32(nG+nH<<3) {
		am = hK
		goto aH
	}
	goto a4
aR:
	kp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(kp)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto h
	}
	kq = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn3508(m, kq, q, ks)
	a = m.M
	b = m.StepsLeft
	goto h
aS:
	em = ek
	goto aT
aU:
	bE = *(*int32)(unsafe.Add(a, uint32(en)+76))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bE
	if bE != 0 {
		goto a8
	}
a9:
	ep = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(ep)
	eq = ep
	goto aV
a8:
	eo = 0
	m.StepsLeft = b - 1
	Fn1154(m, bE, 8495374, eo, x+8, 31, eo)
	a = m.M
	b = m.StepsLeft
	goto a9
ba:
	eu = 0
	m.StepsLeft = b - 1
	Fn10874(m, eu, eu)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	er = bF + 32
	goto aX
aY:
	es = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(es)+3444))
	if kD == 0 {
		goto ba
	}
	kE = *(*int32)(unsafe.Add(a, uint32(es)+3440))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	m.StepsLeft = b - 1
	Fn3524(m, kF, bC)
	a = m.M
	b = m.StepsLeft
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(x)+12)))
	et = kG
	goto aZ
i:
	nC = *(*int32)(unsafe.Add(a, uint32(i)+20))
	nD = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nD
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bH
	if bH != 0 {
		goto bb
	}
	hJ = 0
bc:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = hJ
	if cV != 0 {
		goto bd
	}
be:
	if ae != 0 {
		goto F
	}
	hL = l0
	cW = l1
	hM = l2
	aC = d
	hN = aH
	hO = ak
	hP = 0
	goto aw
H:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bI
	ez = 25491372
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ez
	eA = ez
	goto a0
bf:
	hI = 0
	nA = m.G0
	bc = nA - 16
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = hI
	*(*int32)(unsafe.Add(a, uint32(bc))) = hI
	m.StepsLeft = b - 1
	nB = Fn10873(m, 8584077, bc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = nB
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	ae = 0
	goto i
a1:
	k6 = m.G0
	l = k6 - 16
	m.G0 = l
	eC = 32
	j = c + 144
	eD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if eD != eC {
		goto bh
	}
	m.StepsLeft = b - 1
	eH = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if eH == 0 {
		goto bi
	}
	bS = eH
	bT = eC
bj:
	eI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eI == 0 {
		goto I
	}
	B = bS
	y = bT
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	if bU != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
J:
	ff = 24
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(y+ff))))
	*(*uint8)(unsafe.Add(a, uint32(B+ff))) = uint8(lF)
	fg = 16
	pM = *(*int64)(unsafe.Add(a, uint32(y+fg)))
	*(*int64)(unsafe.Add(a, uint32(B+fg))) = pM
	fh = 8
	pN = *(*int64)(unsafe.Add(a, uint32(y+fh)))
	*(*int64)(unsafe.Add(a, uint32(B+fh))) = pN
	fi = 32
	fj = y + fi
	if uint32(fj) < uint32(bT+eI<<5) {
		B = B + fi
		y = fj
		goto bk
	}
	fk = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fk == 0 {
		goto I
	}
	fl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lG = m.G1
	T = fl
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == 0 {
		goto b
	}
	V = U & -1048576
	fm = *(*int32)(unsafe.Add(a, uint32(V)))
	if fm == 0 {
		goto bn
	}
	ar = fm
bo:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = T
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+273)))
	if lQ != 1 {
		goto b
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ar)+156))
	if lR == T {
		goto bp
	}
	s = ar + 128
	lS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if lS == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fp = -2
	b6 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	fq = b6 * -480352335
	if uint32(fq) <= 1 {
		goto bq
	}
	aS = fq & fp
br:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	fs = int32(uint32(aS) >> (uint(fr) % 32))
	ft = fs << 2
	fu = as + ft
	b7 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if b7 == 0 {
		goto b
	}
	fv = 32 - fr
	if as != 0 {
		goto bs
	}
	fw = 0
bt:
	fx = as + fw<<2
	if aS == b7&-2 {
		goto bu
	}
bv:
	fy = -1
	fz = int32(int64(fy<<(uint(fv)%32)) ^ int64(fy))
	fA = fz & (fs + 1)
	fB = as + fA<<2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if fC == 0 {
		goto b
	}
	b8 = 2
	b9 = fC
	ca = fA
	fD = fB
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aS == b9&-2 {
		goto bx
	}
by:
	fE = (b8 + ca) & fz
	fF = as + fE<<2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	if fG != 0 {
		b8 = b8 + 1
		b9 = fG
		ca = fE
		fD = fF
		goto bw
	}
b:
	fK = T + 32
	if uint32(fK) < uint32(fl+fk<<5) {
		T = fK
		goto bm
	}
I:
	fL = 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = fL
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bS
	D = fL
f:
	m.G0 = l + 16
	if D == 0 {
		goto bg
	}
	mT = *(*int32)(unsafe.Add(a, uint32(c)+152))
	gQ = mT
	goto a2
K:
	if fM == 0 {
		cC = ch
		goto L
	}
	z = ch
	C = cg
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	if ci != 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
M:
	gj = 24
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(z+gj))))
	*(*uint8)(unsafe.Add(a, uint32(C+gj))) = uint8(mx)
	gk = 16
	pO = *(*int64)(unsafe.Add(a, uint32(z+gk)))
	*(*int64)(unsafe.Add(a, uint32(C+gk))) = pO
	gl = 8
	pP = *(*int64)(unsafe.Add(a, uint32(z+gl)))
	*(*int64)(unsafe.Add(a, uint32(C+gl))) = pP
	gm = 32
	gn = z + gm
	cs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	gq = cs + gp<<5
	if uint32(gn) < uint32(gq) {
		z = gn
		C = C + gm
		goto bz
	}
	if gp == 0 {
		goto bB
	}
	my = m.G1
	Y = cs
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == 0 {
		goto c
	}
	aa = Z & -1048576
	gr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if gr == 0 {
		goto bD
	}
	av = gr
bE:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Y
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(av)+273)))
	if mI != 1 {
		goto c
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(av)+156))
	if mJ == Y {
		goto bF
	}
	u = av + 128
	mK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if mK == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	gu = -2
	cv = *(*int32)(unsafe.Add(a, uint32(l+12)))
	gv = cv * -480352335
	if uint32(gv) <= 1 {
		goto bG
	}
	aY = gv & gu
bH:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	gx = int32(uint32(aY) >> (uint(gw) % 32))
	gy = gx << 2
	gz = aw + gy
	cw = *(*int32)(unsafe.Add(a, uint32(gz)))
	if cw == 0 {
		goto c
	}
	gA = 32 - gw
	if aw != 0 {
		goto bI
	}
	gB = 0
bJ:
	gC = aw + gB<<2
	if aY == cw&-2 {
		goto bK
	}
bL:
	gD = -1
	gE = int32(int64(gD<<(uint(gA)%32)) ^ int64(gD))
	gF = gE & (gx + 1)
	gG = aw + gF<<2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	if gH == 0 {
		goto c
	}
	cx = 2
	cy = gH
	cz = gF
	gI = gG
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY == cy&-2 {
		goto bN
	}
bO:
	gJ = (cx + cz) & gE
	gK = aw + gJ<<2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	if gL != 0 {
		cx = cx + 1
		cy = gL
		cz = gJ
		gI = gK
		goto bM
	}
c:
	gP = Y + 32
	if uint32(gP) < uint32(gq) {
		Y = gP
		goto bC
	}
	mS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cC = mS
L:
	m.StepsLeft = b - 1
	Fn1062(m, cC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cg
	D = 1
	goto f
bP:
	cd = 0
	ce = bL & -2
	l3 = *(*int32)(unsafe.Add(a, uint32(ce)+112))
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4+172)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+112))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+968))
	if l7 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3511(m, l3+832)
	a = m.M
	b = m.StepsLeft
	switch cd {
	case 0:
		goto bQ
	case 1:
		goto bR
	case 2:
		goto bS
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ao != 0 {
		goto bT
	}
	bK = 1
bU:
	aN = bK << 5
	m.StepsLeft = b - 1
	eF = Fn1061(m, aN)
	a = m.M
	b = m.StepsLeft
	if eF != 0 {
		cg = eF
		ch = eD
		fM = ao
		goto K
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if bL&1 != 0 {
		goto bP
	}
	k7 = 1
	*(*uint8)(unsafe.Add(a, uint32(bL)+73)) = uint8(k7)
	D = 0
	goto f
bV:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if bM&1 != 0 {
		goto bW
	}
	la = 1
	*(*uint8)(unsafe.Add(a, uint32(bM)+74)) = uint8(la)
	D = 0
	goto f
bT:
	if 33554431 < uint32(ao) {
		goto bV
	}
	bJ = 1
	eE = ao << 6
	bK = ao<<(uint(bJ)%32) | base.B2i32(31 < uint32(bJ<<(uint(0-base.I32_clz(eE-bJ))%32)-eE))
	goto bU
bW:
	Q = bM & -2
	if Q != 0 {
		goto bX
	}
bY:
	D = 0
	goto f
bX:
	k8 = *(*int32)(unsafe.Add(a, uint32(Q)+160))
	eG = 1
	*(*int32)(unsafe.Add(a, uint32(Q)+160)) = k8 + eG
	m.StepsLeft = b - 1
	Fn1069(m, Q, 129, 0)
	a = m.M
	b = m.StepsLeft
	k9 = *(*int32)(unsafe.Add(a, uint32(Q)+160))
	*(*int32)(unsafe.Add(a, uint32(Q)+160)) = k9 - eG
	goto bY
bi:
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if bN&1 == 0 {
		goto bZ
	}
	bO = 0
	bP = bN & -2
	lc = *(*int32)(unsafe.Add(a, uint32(bP)+112))
	bQ = 32
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld+172)))
	lf = *(*int32)(unsafe.Add(a, uint32(le)+112))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+968))
	if lg != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3511(m, lc+832)
	a = m.M
	b = m.StepsLeft
	switch bO {
	case 0:
		goto b0
	case 1:
		goto b1
	case 2:
		goto b2
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	lb = 1
	*(*uint8)(unsafe.Add(a, uint32(bN)+73)) = uint8(lb)
	D = 0
	goto f
b3:
	if bR == 0 {
		D = bO
		goto f
	}
	lk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bS = bR
	bT = lk
	goto bj
N:
	goto b3
u:
	bR = 0
	goto N
v:
	if aO != 0 {
		bR = aO
		goto N
	}
	if bP == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn6684(m, bP)
	a = m.M
	b = m.StepsLeft
	goto u
b0:
	m.StepsLeft = b - 1
	lj = Fn1061(m, bQ)
	a = m.M
	b = m.StepsLeft
	aO = lj
	goto v
b2:
	m.StepsLeft = b - 1
	li = Fn1064(m, bO, bQ)
	a = m.M
	b = m.StepsLeft
	aO = li
	goto v
b1:
	m.StepsLeft = b - 1
	lh = Fn1063(m, bQ, 1)
	a = m.M
	b = m.StepsLeft
	aO = lh
	goto v
bl:
	eJ = bU & -1048576
	ap = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if ap == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+273)))
	if ll != 1 {
		goto d
	}
	lm = *(*int32)(unsafe.Add(a, uint32(ap)+156))
	if lm == y {
		goto b4
	}
	r = ap + 128
	ln = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ln == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eK = -2
	bV = *(*int32)(unsafe.Add(a, uint32(l+12)))
	eL = bV * -480352335
	if uint32(eL) <= 1 {
		goto b5
	}
	aP = eL & eK
b6:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	eN = int32(uint32(aP) >> (uint(eM) % 32))
	eO = eN << 2
	eP = aq + eO
	bW = *(*int32)(unsafe.Add(a, uint32(eP)))
	if bW == 0 {
		goto d
	}
	eQ = 32 - eM
	if aq != 0 {
		goto b7
	}
	eR = 0
b8:
	eS = aq + eR<<2
	if aP == bW&-2 {
		goto b9
	}
ca:
	eT = -1
	eU = int32(int64(eT<<(uint(eQ)%32)) ^ int64(eT))
	eV = eU & (eN + 1)
	eW = aq + eV<<2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	if eX == 0 {
		goto d
	}
	bX = 2
	bY = eX
	bZ = eV
	eY = eW
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == bY&-2 {
		goto cc
	}
cd:
	eZ = (bX + bZ) & eU
	e0 = aq + eZ<<2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if e1 != 0 {
		bX = bX + 1
		bY = e1
		bZ = eZ
		eY = e0
		goto cb
	}
d:
	*(*int32)(unsafe.Add(a, uint32(B))) = bU
	R = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if R == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	S = R + 128
	e5 = l + 12
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(R)+273)))
	if lv != 1 {
		goto m
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	aR = *(*int32)(unsafe.Add(a, uint32(R)+256))
	e7 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if e7 != 0 {
		goto ce
	}
cf:
	fb = *(*int32)(unsafe.Add(a, uint32(aR)+84))
	if fb != 0 {
		goto cg
	}
ch:
	lA = *(*int32)(unsafe.Add(a, uint32(S)+28))
	if lA != 0 {
		goto ci
	}
cj:
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = 0
	lC = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(S)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if uint32(lD) < uint32(lE) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3388(m, R, 20)
	a = m.M
	b = m.StepsLeft
m:
	goto J
b4:
	*(*int32)(unsafe.Add(a, uint32(ap)+156)) = 0
	goto d
b5:
	aP = eK
	goto b6
b7:
	eR = int32(1) << (uint(eQ) % 32)
	goto b8
O:
	if uint32(b0) < 2 {
		goto d
	}
	if b0&1 != 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
cl:
	lr = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e3 = 1
	e4 = lr - e3
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = e4
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	lt = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if lt != 0 {
		goto cm
	}
	aQ = 0
cn:
	if base.B2i32(uint32(aQ) < 5)|base.B2i32(uint32(int32(uint32(aQ)>>2)) < uint32(e4)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	lu = Fn1135(m, r, int32(uint32(aQ)>>1))
	a = m.M
	b = m.StepsLeft
	goto d
b9:
	lo = *(*int32)(unsafe.Add(a, uint32(eO+eS)))
	if lo == bV {
		b0 = bW
		b1 = eP
		goto O
	}
	goto ca
cc:
	lp = *(*int32)(unsafe.Add(a, uint32(eS+bZ<<2)))
	if lp == bV {
		b0 = bY
		b1 = eY
		goto O
	}
	goto cd
ck:
	e2 = 1
	*(*int32)(unsafe.Add(a, uint32(b1))) = e2
	lq = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = lq + e2
	goto cl
cm:
	aQ = e3 << (uint(32-ls) % 32)
	goto cn
co:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	lw = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	b2 = lw
	e8 = e7 << 2
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lx = *(*int32)(unsafe.Add(a, uint32(b2)))
	if uint32(e6-lx) <= 1048575 {
		goto m
	}
	e9 = 4
	fa = e8 - e9
	if fa != 0 {
		b2 = b2 + e9
		e8 = fa
		goto cp
	}
	goto cf
cg:
	ly = *(*int32)(unsafe.Add(a, uint32(aR)+80))
	b3 = ly
	fc = fb << 2
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b3)))
	if uint32(e6-lz) <= 1048575 {
		goto m
	}
	fd = 4
	fe = fc - fd
	if fe != 0 {
		b3 = b3 + fd
		fc = fe
		goto cq
	}
	goto ch
ci:
	m.StepsLeft = b - 1
	lB = Fn1535(m, S, R+156)
	a = m.M
	b = m.StepsLeft
	if lB == 0 {
		goto co
	}
	goto cj
bn:
	b4 = *(*int32)(unsafe.Add(a, uint32(V)+32))
	lH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b4)+8))))
	if lH == 0 {
		goto b
	}
	lI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V+int32(uint32(U)>>6)&16380-192)))))
	if int32(uint32(lI)>>(uint(int32(uint32(U)>>3))%32))&1 != 0 {
		b5 = V
		goto P
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+16)))
	if lJ == 1 {
		goto cr
	}
cs:
	lN = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(U&-4096)+4)))
	lP = *(*int32)(unsafe.Add(a, uint32(lO<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn3508(m, lN, U, lP)
	a = m.M
	b = m.StepsLeft
	fn = *(*int32)(unsafe.Add(a, uint32(T)))
	if fn == 0 {
		goto b
	}
	b5 = fn & -1048576
P:
	fo = *(*int32)(unsafe.Add(a, uint32(b5)))
	if fo == 0 {
		goto b
	}
	ar = fo
	goto bo
cr:
	lK = *(*int32)(unsafe.Add(a, uint32(V)+4))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+68))
	lM = *(*int32)(unsafe.Add(a, uint32(lG+172)))
	if lL != lM {
		b5 = V
		goto P
	}
	goto cs
bp:
	*(*int32)(unsafe.Add(a, uint32(ar)+156)) = 0
	goto b
bq:
	aS = fp
	goto br
bs:
	fw = int32(1) << (uint(fv) % 32)
	goto bt
Q:
	if uint32(cb) < 2 {
		goto b
	}
	if cb&1 != 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
cu:
	lW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fI = 1
	fJ = lW - fI
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = fJ
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	lY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if lY != 0 {
		goto cv
	}
	aT = 0
cw:
	if base.B2i32(uint32(aT) < 5)|base.B2i32(uint32(int32(uint32(aT)>>2)) < uint32(fJ)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	lZ = Fn1135(m, s, int32(uint32(aT)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
bu:
	lT = *(*int32)(unsafe.Add(a, uint32(ft+fx)))
	if lT == b6 {
		cb = b7
		cc = fu
		goto Q
	}
	goto bv
bx:
	lU = *(*int32)(unsafe.Add(a, uint32(fx+ca<<2)))
	if lU == b6 {
		cb = b9
		cc = fD
		goto Q
	}
	goto by
ct:
	fH = 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = fH
	lV = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = lV + fH
	goto cu
cv:
	aT = fI << (uint(32-lX) % 32)
	goto cw
cx:
	if cf == 0 {
		D = cd
		goto f
	}
	mb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	mc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cg = cf
	ch = mc
	fM = mb
	goto K
R:
	goto cx
t:
	cf = 0
	goto R
w:
	if aU != 0 {
		cf = aU
		goto R
	}
	if ce == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn6684(m, ce)
	a = m.M
	b = m.StepsLeft
	goto t
bQ:
	m.StepsLeft = b - 1
	ma = Fn1061(m, aN)
	a = m.M
	b = m.StepsLeft
	aU = ma
	goto w
bS:
	m.StepsLeft = b - 1
	l9 = Fn1064(m, cd, aN)
	a = m.M
	b = m.StepsLeft
	aU = l9
	goto w
bR:
	m.StepsLeft = b - 1
	l8 = Fn1063(m, aN, 1)
	a = m.M
	b = m.StepsLeft
	aU = l8
	goto w
bA:
	fN = ci & -1048576
	at = *(*int32)(unsafe.Add(a, uint32(fN)))
	if at == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	md = int32(*(*uint8)(unsafe.Add(a, uint32(at)+273)))
	if md != 1 {
		goto e
	}
	me = *(*int32)(unsafe.Add(a, uint32(at)+156))
	if me == z {
		goto cy
	}
	t = at + 128
	mf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if mf == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fO = -2
	cj = *(*int32)(unsafe.Add(a, uint32(l+12)))
	fP = cj * -480352335
	if uint32(fP) <= 1 {
		goto cz
	}
	aV = fP & fO
cA:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	fR = int32(uint32(aV) >> (uint(fQ) % 32))
	fS = fR << 2
	fT = au + fS
	ck = *(*int32)(unsafe.Add(a, uint32(fT)))
	if ck == 0 {
		goto e
	}
	fU = 32 - fQ
	if au != 0 {
		goto cB
	}
	fV = 0
cC:
	fW = au + fV<<2
	if aV == ck&-2 {
		goto cD
	}
cE:
	fX = -1
	fY = int32(int64(fX<<(uint(fU)%32)) ^ int64(fX))
	fZ = fY & (fR + 1)
	f0 = au + fZ<<2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if f1 == 0 {
		goto e
	}
	cl = 2
	cm = f1
	cn = fZ
	f2 = f0
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV == cm&-2 {
		goto cG
	}
cH:
	f3 = (cl + cn) & fY
	f4 = au + f3<<2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if f5 != 0 {
		cl = cl + 1
		cm = f5
		cn = f3
		f2 = f4
		goto cF
	}
e:
	*(*int32)(unsafe.Add(a, uint32(C))) = ci
	W = *(*int32)(unsafe.Add(a, uint32(fN)))
	if W == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = C
	X = W + 128
	f9 = l + 12
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(W)+273)))
	if mn != 1 {
		goto n
	}
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	aX = *(*int32)(unsafe.Add(a, uint32(W)+256))
	gb = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if gb != 0 {
		goto cI
	}
cJ:
	gf = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	if gf != 0 {
		goto cK
	}
cL:
	ms = *(*int32)(unsafe.Add(a, uint32(X)+28))
	if ms != 0 {
		goto cM
	}
cN:
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = 0
	mu = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(X)+12))
	mw = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if uint32(mv) < uint32(mw) {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3388(m, W, 20)
	a = m.M
	b = m.StepsLeft
n:
	goto M
cy:
	*(*int32)(unsafe.Add(a, uint32(at)+156)) = 0
	goto e
cz:
	aV = fO
	goto cA
cB:
	fV = int32(1) << (uint(fU) % 32)
	goto cC
S:
	if uint32(co) < 2 {
		goto e
	}
	if co&1 != 0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
cP:
	mj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f7 = 1
	f8 = mj - f7
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f8
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ml = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ml != 0 {
		goto cQ
	}
	aW = 0
cR:
	if base.B2i32(uint32(aW) < 5)|base.B2i32(uint32(int32(uint32(aW)>>2)) < uint32(f8)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	mm = Fn1135(m, t, int32(uint32(aW)>>1))
	a = m.M
	b = m.StepsLeft
	goto e
cD:
	mg = *(*int32)(unsafe.Add(a, uint32(fS+fW)))
	if mg == cj {
		co = ck
		cp = fT
		goto S
	}
	goto cE
cG:
	mh = *(*int32)(unsafe.Add(a, uint32(fW+cn<<2)))
	if mh == cj {
		co = cm
		cp = f2
		goto S
	}
	goto cH
cO:
	f6 = 1
	*(*int32)(unsafe.Add(a, uint32(cp))) = f6
	mi = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = mi + f6
	goto cP
cQ:
	aW = f7 << (uint(32-mk) % 32)
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	mo = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	cq = mo
	gc = gb << 2
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mp = *(*int32)(unsafe.Add(a, uint32(cq)))
	if uint32(ga-mp) <= 1048575 {
		goto n
	}
	gd = 4
	ge = gc - gd
	if ge != 0 {
		cq = cq + gd
		gc = ge
		goto cT
	}
	goto cJ
cK:
	mq = *(*int32)(unsafe.Add(a, uint32(aX)+80))
	cr = mq
	gg = gf << 2
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mr = *(*int32)(unsafe.Add(a, uint32(cr)))
	if uint32(ga-mr) <= 1048575 {
		goto n
	}
	gh = 4
	gi = gg - gh
	if gi != 0 {
		cr = cr + gh
		gg = gi
		goto cU
	}
	goto cL
cM:
	m.StepsLeft = b - 1
	mt = Fn1535(m, X, W+156)
	a = m.M
	b = m.StepsLeft
	if mt == 0 {
		goto cS
	}
	goto cN
bB:
	cC = cs
	goto L
bD:
	ct = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	mz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ct)+8))))
	if mz == 0 {
		goto c
	}
	mA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa+int32(uint32(Z)>>6)&16380-192)))))
	if int32(uint32(mA)>>(uint(int32(uint32(Z)>>3))%32))&1 != 0 {
		cu = aa
		goto T
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+16)))
	if mB == 1 {
		goto cV
	}
cW:
	mF = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(Z&-4096)+4)))
	mH = *(*int32)(unsafe.Add(a, uint32(mG<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn3508(m, mF, Z, mH)
	a = m.M
	b = m.StepsLeft
	gs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if gs == 0 {
		goto c
	}
	cu = gs & -1048576
T:
	gt = *(*int32)(unsafe.Add(a, uint32(cu)))
	if gt == 0 {
		goto c
	}
	av = gt
	goto bE
cV:
	mC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+68))
	mE = *(*int32)(unsafe.Add(a, uint32(my+172)))
	if mD != mE {
		cu = aa
		goto T
	}
	goto cW
bF:
	*(*int32)(unsafe.Add(a, uint32(av)+156)) = 0
	goto c
bG:
	aY = gu
	goto bH
bI:
	gB = int32(1) << (uint(gA) % 32)
	goto bJ
U:
	if uint32(cA) < 2 {
		goto c
	}
	if cA&1 != 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
cY:
	mO = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gN = 1
	gO = mO - gN
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = gO
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	mQ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if mQ != 0 {
		goto cZ
	}
	aZ = 0
c0:
	if base.B2i32(uint32(aZ) < 5)|base.B2i32(uint32(int32(uint32(aZ)>>2)) < uint32(gO)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	mR = Fn1135(m, u, int32(uint32(aZ)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
bK:
	mL = *(*int32)(unsafe.Add(a, uint32(gy+gC)))
	if mL == cv {
		cA = cw
		cB = gz
		goto U
	}
	goto bL
bN:
	mM = *(*int32)(unsafe.Add(a, uint32(gC+cz<<2)))
	if mM == cv {
		cA = cy
		cB = gI
		goto U
	}
	goto bO
cX:
	gM = 1
	*(*int32)(unsafe.Add(a, uint32(cB))) = gM
	mN = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = mN + gM
	goto cY
cZ:
	aZ = gN << (uint(32-mP) % 32)
	goto c0
a3:
	gR = 0
	mU = *(*int32)(unsafe.Add(a, uint32(c)+148))
	ax = mU + cD<<5
	gS = ax - 32
	cE = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(gS))) = cE
	if cE == gR {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(cE&-1048576)))
	if ab == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = gS
	ac = ab + 128
	gT = i + 8
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+273)))
	if mV != 1 {
		goto j
	}
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ab)+256))
	gV = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if gV != 0 {
		goto c1
	}
c2:
	gZ = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	if gZ != 0 {
		goto c3
	}
c4:
	m0 = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	if m0 != 0 {
		goto c5
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = 0
	m2 = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	m4 = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	if uint32(m3) < uint32(m4) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3388(m, ab, 20)
	a = m.M
	b = m.StepsLeft
j:
	*(*uint8)(unsafe.Add(a, uint32(ax-8))) = uint8(base.B2i32(k4 != gR))
	*(*uint32)(unsafe.Add(a, uint32(ax-12))) = uint32(pL)
	*(*int32)(unsafe.Add(a, uint32(ax-16))) = kU
	*(*int64)(unsafe.Add(a, uint32(ax-24))) = pK*1000000000 + pJ
	ay = *(*int32)(unsafe.Add(a, uint32(c)+152))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if g3 == 0 {
		goto c7
	}
	a2 = g3
	ha = ay
c8:
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if uint32(a2+ha) <= uint32(m9) {
		ae = 1
		goto i
	}
	if a2 == 0 {
		goto bf
	}
	na = *(*int32)(unsafe.Add(a, uint32(c)+132))
	hb = na
	a3 = a2 - 1
c9:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = a3
	a4 = hb + a3<<5
	ad = *(*int32)(unsafe.Add(a, uint32(a4)))
	if ad != 0 {
		goto da
	}
	hA = a3
db:
	if hA != 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if a8 == 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if cS != 32 {
		goto dc
	}
	hC = 32
	if a9 == hC {
		ba = hC
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 32
dd:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = a9
	ba = a9
V:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = a8
	nw = *(*int32)(unsafe.Add(a, uint32(c)+140))
	nx = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = nx
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = nw
	if a8 == 1 {
		goto x
	}
	cT = ba
	cU = ba + a8<<5 - 32
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn2506(m, cT, cU)
	a = m.M
	b = m.StepsLeft
	hD = 32
	hE = cT + hD
	hF = cU - hD
	if uint32(hE) < uint32(hF) {
		cT = hE
		cU = hF
		goto de
	}
x:
	hG = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+180)) = uint8(hG)
	ae = hG
	goto i
df:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	mW = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	cF = mW
	gW = gV << 2
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mX = *(*int32)(unsafe.Add(a, uint32(cF)))
	if uint32(gU-mX) <= 1048575 {
		goto j
	}
	gX = 4
	gY = gW - gX
	if gY != 0 {
		cF = cF + gX
		gW = gY
		goto dg
	}
	goto c2
c3:
	mY = *(*int32)(unsafe.Add(a, uint32(a0)+80))
	cG = mY
	g0 = gZ << 2
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if uint32(gU-mZ) <= 1048575 {
		goto j
	}
	g1 = 4
	g2 = g0 - g1
	if g2 != 0 {
		cG = cG + g1
		g0 = g2
		goto dh
	}
	goto c4
c5:
	m.StepsLeft = b - 1
	m1 = Fn1535(m, ac, ab+156)
	a = m.M
	b = m.StepsLeft
	if m1 == 0 {
		goto df
	}
	goto c6
di:
	nb = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if nb != 0 {
		ae = g4
		goto i
	}
	hb = az
	a3 = 0
	goto c9
c7:
	g4 = 1
	if ay == 0 {
		ae = g4
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if cH != 32 {
		goto dj
	}
	g6 = 32
	if a1 == g6 {
		az = g6
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 32
dk:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = a1
	az = a1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = ay
	m5 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = m6
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = m5
	if ay == 1 {
		goto di
	}
	cI = az
	cJ = az + ay<<5 - 32
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn2506(m, cI, cJ)
	a = m.M
	b = m.StepsLeft
	g7 = 32
	g8 = cI + g7
	g9 = cJ - g7
	if uint32(g8) < uint32(g9) {
		cI = g8
		cJ = g9
		goto dl
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	a2 = m8
	ha = m7
	goto c8
dm:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = cH
	goto dk
dj:
	if a1 != 32 {
		goto dm
	}
	g5 = 32
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = g5
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = cH
	az = g5
	goto W
da:
	a5 = ad & -1048576
	hc = *(*int32)(unsafe.Add(a, uint32(a5)))
	if hc == 0 {
		goto dn
	}
	aA = hc
do:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a4
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+273)))
	if nl != 1 {
		goto a
	}
	nm = *(*int32)(unsafe.Add(a, uint32(aA)+156))
	if a4 == nm {
		goto dp
	}
	v = aA + 128
	nn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if nn == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	hf = -2
	cL = *(*int32)(unsafe.Add(a, uint32(i+8)))
	hg = cL * -480352335
	if uint32(hg) <= 1 {
		goto dq
	}
	a6 = hg & hf
dr:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	hi = int32(uint32(a6) >> (uint(hh) % 32))
	hj = hi << 2
	hk = aB + hj
	cM = *(*int32)(unsafe.Add(a, uint32(hk)))
	if cM == 0 {
		goto a
	}
	hl = 32 - hh
	if aB != 0 {
		goto ds
	}
	hm = 0
dt:
	hn = aB + hm<<2
	if a6 == cM&-2 {
		goto du
	}
dv:
	ho = -1
	hp = int32(int64(ho<<(uint(hl)%32)) ^ int64(ho))
	hq = hp & (hi + 1)
	hr = aB + hq<<2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	if hs == 0 {
		goto a
	}
	cN = 2
	cO = hs
	cP = hq
	ht = hr
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 == cO&-2 {
		goto dx
	}
dy:
	hu = (cN + cP) & hp
	hv = aB + hu<<2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	if hw != 0 {
		cN = cN + 1
		cO = hw
		cP = hu
		ht = hv
		goto dw
	}
a:
	nv = *(*int32)(unsafe.Add(a, uint32(c)+136))
	hA = nv
	goto db
dn:
	cK = *(*int32)(unsafe.Add(a, uint32(a5)+32))
	nc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cK)+8))))
	if nc == 0 {
		goto a
	}
	nd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a5+int32(uint32(ad)>>6)&16380-192)))))
	if int32(uint32(nd)>>(uint(int32(uint32(ad)>>3))%32))&1 != 0 {
		goto a
	}
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+16)))
	if ne == 1 {
		goto dz
	}
dA:
	ni = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(ad&-4096)+4)))
	nk = *(*int32)(unsafe.Add(a, uint32(nj<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn3508(m, ni, ad, nk)
	a = m.M
	b = m.StepsLeft
	hd = *(*int32)(unsafe.Add(a, uint32(a4)))
	if hd == 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(hd&-1048576)))
	if he == 0 {
		goto a
	}
	aA = he
	goto do
dz:
	nf = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+68))
	nh = *(*int32)(unsafe.Add(a, uint32(jW+172)))
	if ng != nh {
		goto a
	}
	goto dA
dp:
	*(*int32)(unsafe.Add(a, uint32(aA)+156)) = 0
	goto a
dq:
	a6 = hf
	goto dr
ds:
	hm = int32(1) << (uint(hl) % 32)
	goto dt
X:
	if uint32(cQ) < 2 {
		goto a
	}
	if cQ&1 != 0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
dC:
	nr = *(*int32)(unsafe.Add(a, uint32(v)+12))
	hy = 1
	hz = nr - hy
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = hz
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	nt = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if nt != 0 {
		goto dD
	}
	a7 = 0
dE:
	if base.B2i32(uint32(a7) < 5)|base.B2i32(uint32(int32(uint32(a7)>>2)) < uint32(hz)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nu = Fn1135(m, v, int32(uint32(a7)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
du:
	no = *(*int32)(unsafe.Add(a, uint32(hj+hn)))
	if no == cL {
		cQ = cM
		cR = hk
		goto X
	}
	goto dv
dx:
	np = *(*int32)(unsafe.Add(a, uint32(hn+cP<<2)))
	if np == cL {
		cQ = cO
		cR = ht
		goto X
	}
	goto dy
dB:
	hx = 1
	*(*int32)(unsafe.Add(a, uint32(cR))) = hx
	nq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = nq + hx
	goto dC
dD:
	a7 = hy << (uint(32-ns) % 32)
	goto dE
dF:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = cS
	goto dd
dc:
	if a9 != 32 {
		goto dF
	}
	hB = 32
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = hB
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = cS
	ba = hB
	goto V
bb:
	nE = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	hJ = nE
	goto bc
bd:
	nF = *(*int32)(unsafe.Add(a, uint32(cV)+792))
	*(*int32)(unsafe.Add(a, uint32(cV)+792)) = nF - 1
	goto be
ay:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if bd == 0 {
		goto dG
	}
	nN = *(*int32)(unsafe.Add(a, uint32(bd)))
	hX = *(*int32)(unsafe.Add(a, uint32(nN)))
	nO = *(*int32)(unsafe.Add(a, uint32(hX)))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(nO)+4)))
	if nP&16 == 0 {
		goto Y
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(hX)+4))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(nS)+328))
	if hY == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	m.T0[hY].(func(*base.Module, int32, int32))(m, f+32, bd)
	a = m.M
	b = m.StepsLeft
	nT = *(*int32)(unsafe.Add(a, uint32(f)+32))
	h0 = nT
dH:
	be = f + 32
	nU = *(*int32)(unsafe.Add(a, uint32(h0)+12))
	m.StepsLeft = b - 1
	nV = m.T0[nU].(func(*base.Module, int32) int32)(m, be)
	a = m.M
	b = m.StepsLeft
	nW = *(*int32)(unsafe.Add(a, uint32(f)+32))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+48))
	m.StepsLeft = b - 1
	nY = m.T0[nX].(func(*base.Module, int32) int32)(m, be)
	a = m.M
	b = m.StepsLeft
	nZ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+44))
	m.StepsLeft = b - 1
	n1 = m.T0[n0].(func(*base.Module, int32) int32)(m, be)
	a = m.M
	b = m.StepsLeft
	n2 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+8))
	m.StepsLeft = b - 1
	h1 = m.T0[n3].(func(*base.Module, int32) int32)(m, be)
	a = m.M
	b = m.StepsLeft
	if uint32(h1) <= 4 {
		goto dI
	}
	h2 = 8469394
dJ:
	n5 = *(*int32)(unsafe.Add(a, uint32(cX)+112))
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[16])))
	n7 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+16))
	m.StepsLeft = b - 1
	pQ = m.T0[n8].(func(*base.Module, int32, int32) int64)(m, f+32, n6)
	a = m.M
	b = m.StepsLeft
	n9 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	oa = *(*int32)(unsafe.Add(a, uint32(n9&-1048576)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = pQ
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = nY
	*(*int32)(unsafe.Add(a, uint32(f))) = nV
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(base.B2i32(oa != 0))
	m.StepsLeft = b - 1
	m.T0[hW].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	goto az
Z:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 25491372
	h0 = hZ
	goto dH
dG:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	hZ = 25491372
	goto Z
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bd
	hZ = 25491372
	goto Z
dI:
	n4 = *(*int32)(unsafe.Add(a, uint32(h1<<2)+uint32(_consts[17])))
	h2 = n4
	goto dJ
dK:
	pE = m.G0
	J = pE - 1056
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 8535971
	dF = J + 32
	m.StepsLeft = b - 1
	Fn3720(m, dF, 8452071, J+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(J))) = dF
	pF = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	Fn973(m, pF, 8631474, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = dF
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	pC = m.G0
	I = pC - 1056
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 8535971
	dE = I + 32
	m.StepsLeft = b - 1
	Fn3720(m, dE, 8452071, I+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(I))) = dE
	pD = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	Fn973(m, pD, 8631474, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = dE
	base.Wasm_trap_unreachable()
	for {
	}
al:
	h8 = *(*int32)(unsafe.Add(a, uint32(aD)+208))
	if h8 != 0 {
		h = h8
		goto aa
	}
	af = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	m.StepsLeft = b - 1
	h9 = Fn1061(m, 80)
	a = m.M
	b = m.StepsLeft
	if h9 == 0 {
		goto dM
	}
	e = h9
dN:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c3
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c3
	*(*int32)(unsafe.Add(a, uint32(e))) = 25394716
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+23)) = c3
	ib = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(ib)
	os = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if ib<<(uint(os)%32)&12 != 0 {
		goto dO
	}
dP:
	bh = *(*int32)(unsafe.Add(a, uint32(af)+1740))
	if bh == 0 {
		goto dQ
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	*(*int32)(unsafe.Add(a, uint32(c4&-2)+4)) = c4&1 | e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = e
dR:
	*(*int32)(unsafe.Add(a, uint32(af)+1740)) = e
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = c5
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = c5
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 30
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(e))) = 25457332
	*(*int64)(unsafe.Add(a, uint32(e)+68)) = 4
	ou = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(ou)
	bi = *(*int32)(unsafe.Add(a, uint32(aD)+208))
	*(*int32)(unsafe.Add(a, uint32(aD)+208)) = e
	if bi == c5 {
		h = e
		goto aa
	}
	ov = *(*int32)(unsafe.Add(a, uint32(bi)))
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	m.StepsLeft = b - 1
	ox = m.T0[ow].(func(*base.Module, int32) int32)(m, bi)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bi)
	a = m.M
	b = m.StepsLeft
	oy = *(*int32)(unsafe.Add(a, uint32(aD)+208))
	h = oy
aa:
	c6 = bf + 8
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	oz = *(*int32)(unsafe.Add(a, uint32(bj)))
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(oz)+4)))
	if oA&48 != 0 {
		goto y
	}
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if oB != 0 {
		goto y
	}
	G = bj
dS:
	jk++
	if jk&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = *(*int32)(unsafe.Add(a, uint32(G)))
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(id)+4)))
	if oC&48 != 0 {
		goto dT
	}
	oD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+4))
	if oE != 25437567 {
		goto dU
	}
	oF = *(*int32)(unsafe.Add(a, uint32(G&-1048576)+4))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+672))
	oH = *(*int32)(unsafe.Add(a, uint32(id)))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	if oG == oI {
		goto dV
	}
	c7 = 0
	bk = *(*int32)(unsafe.Add(a, uint32(G+16)))
	if bk == c7 {
		aF = c7
		goto o
	}
	oJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk)))))
	if oJ&1 != 0 {
		goto dW
	}
	c8 = bk
dX:
	if c8 != 0 {
		G = c8
		goto dS
	}
	aF = c7
o:
	if aF == bj {
		goto dY
	}
dZ:
	ig = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(ig)
	oO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*uint8)(unsafe.Add(a, uint32(oO)+2320)) = uint8(ig)
y:
	ih = *(*int32)(unsafe.Add(a, uint32(K)))
	if ih != 0 {
		goto d0
	}
d1:
	ii = *(*int32)(unsafe.Add(a, uint32(c6)))
	if ii == 0 {
		goto p
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(ii&-1048576)))
	if oQ == 0 {
		goto p
	}
d2:
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+26)))
	if oR == 0 {
		goto d3
	}
d4:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+27)))
	if oY != 1 {
		goto p
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+72))
	oZ = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if uint32(int32(uint32(oZ)>>1)) <= uint32(c9) {
		goto ab
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if o0 == c9 {
		goto d5
	}
	in = c9
d6:
	o3 = *(*int32)(unsafe.Add(a, uint32(h)+68))
	o4 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(o3+in<<2))) = o4
	o5 = *(*int32)(unsafe.Add(a, uint32(h)+72))
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = o5 + 1
p:
	db = 0
	o8 = m.G0
	k = o8 - 16
	m.G0 = k
	ip = -2
	iq = *(*int32)(unsafe.Add(a, uint32(K)))
	ir = iq * -480352335
	if uint32(ir) <= 1 {
		goto d7
	}
	n = ir & ip
d8:
	g = h + 32
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ag == 0 {
		goto d9
	}
	jj = *(*int64)(unsafe.Add(a, uint32(g)+8))
	is = base.I32_wrap_i64(jj) & 255
	dc = int32(uint32(n) >> (uint(is) % 32))
	it = 2
	dd = ag + dc<<(uint(it)%32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = dd
	iu = 32 - is
	iv = ag + int32(1)<<(uint(iu)%32)<<(uint(it)%32) + dc<<3
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = iv
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	if de == 0 {
		goto ea
	}
	if de&-2 != n {
		goto ac
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(iv)))
	if o9 != iq {
		goto ac
	}
	pS = *(*int64)(unsafe.Add(a, uint32(k)+8))
	bl = ag
	bt = pS
ad:
	dn = base.I32_wrap_i64(int64(uint64(bt) >> 32))
	bm = base.I32_wrap_i64(bt)
	if bm == 0 {
		iE = bl
		iF = dn
		goto ae
	}
	pd = *(*int32)(unsafe.Add(a, uint32(dn)))
	if uint32(pd) < 2 {
		bo = bm
		iG = bl
		bp = dn
		goto af
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if ah == 0 {
		goto k
	}
	bn = ah & -1048576
	pe = *(*int32)(unsafe.Add(a, uint32(bn)))
	if pe != 0 {
		goto k
	}
	do = *(*int32)(unsafe.Add(a, uint32(bn)+32))
	pf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(do)+8))))
	if pf == 0 {
		goto k
	}
	pg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bn+int32(uint32(ah)>>6)&16380-192)))))
	if int32(uint32(pg)>>(uint(int32(uint32(ah)>>3))%32))&1 != 0 {
		goto k
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(do)+16)))
	if ph == 1 {
		goto eb
	}
ec:
	pm = *(*int32)(unsafe.Add(a, uint32(do)+4))
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(ah&-4096)+4)))
	po = *(*int32)(unsafe.Add(a, uint32(pn<<2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn3508(m, pm, ah, po)
	a = m.M
	b = m.StepsLeft
k:
	pp = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = pp
	aG = 1
q:
	m.G0 = k + 16
	if aG == 0 {
		goto dK
	}
	goto am
dM:
	ok = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	ia = 0
	c1 = 80
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol+172)))
	on = *(*int32)(unsafe.Add(a, uint32(om)+112))
	oo = *(*int32)(unsafe.Add(a, uint32(on)+968))
	if oo != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn3511(m, ok+832)
	a = m.M
	b = m.StepsLeft
	switch ia {
	case 0:
		goto ed
	case 1:
		goto ee
	case 2:
		goto ef
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	if c2 == 0 {
		goto dL
	}
	e = c2
	goto dN
ag:
	goto eg
z:
	c2 = 0
	goto ag
A:
	if bg != 0 {
		c2 = bg
		goto ag
	}
	if aE == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn6684(m, aE)
	a = m.M
	b = m.StepsLeft
	goto z
ed:
	m.StepsLeft = b - 1
	or = Fn1061(m, c1)
	a = m.M
	b = m.StepsLeft
	bg = or
	goto A
ef:
	m.StepsLeft = b - 1
	oq = Fn1064(m, ia, c1)
	a = m.M
	b = m.StepsLeft
	bg = oq
	goto A
ee:
	m.StepsLeft = b - 1
	op = Fn1063(m, c1, 1)
	a = m.M
	b = m.StepsLeft
	bg = op
	goto A
dO:
	ot = 2
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e+20))), uint32(ot))
	goto dP
dQ:
	ic = e | 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ic
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ic
	goto dR
dT:
	aF = G
	goto o
dU:
	aF = G
	goto o
dV:
	aF = G
	goto o
dW:
	oK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk)))))
	c8 = oK & -8
	goto dX
dY:
	ie = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	oL = *(*int32)(unsafe.Add(a, uint32(ie)))
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+148))
	m.StepsLeft = b - 1
	oN = m.T0[oM].(func(*base.Module, int32) int32)(m, ie)
	a = m.M
	b = m.StepsLeft
	if oN == 0 {
		goto y
	}
	goto dZ
d0:
	oP = *(*int32)(unsafe.Add(a, uint32(ih&-1048576)))
	if oP != 0 {
		goto d2
	}
	goto d1
eh:
	o6 = m.G0
	H = o6 - 1056
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 8446657
	da = H + 32
	m.StepsLeft = b - 1
	Fn3720(m, da, 8452071, H+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(H))) = da
	o7 = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	Fn973(m, o7, 8631474, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = da
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	oS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = *(*int32)(unsafe.Add(a, uint32(oS)))
	ij = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[18])))
	oT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[19])))
	if ij == oT {
		goto ei
	}
	il = ij
ej:
	oW = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(oW+il<<2))) = h
	oX = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[18])))
	im = 1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[18]))) = oX + im
	*(*uint8)(unsafe.Add(a, uint32(h)+26)) = uint8(im)
	goto d4
ei:
	ik = 3
	m.StepsLeft = b - 1
	oU = Fn11080(m, L+6840, 1, 4, 2, ik, ik, 268435455)
	a = m.M
	b = m.StepsLeft
	if oU == 0 {
		goto eh
	}
	oV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[18])))
	il = oV
	goto ej
ab:
	io = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+27)) = uint8(io)
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = io
	goto p
d5:
	m.StepsLeft = b - 1
	o1 = Fn2496(m, h - -64)
	a = m.M
	b = m.StepsLeft
	if o1 == 0 {
		goto ab
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(h)+72))
	in = o2
	goto d6
d7:
	n = ip
	goto d8
af:
	if n == 0 {
		aG = db
		goto q
	}
	if bo == 0 {
		goto ek
	}
	pt = *(*int32)(unsafe.Add(a, uint32(bp)))
	if pt == 1 {
		goto el
	}
	iU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	pv = *(*int32)(unsafe.Add(a, uint32(g)+20))
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	iV = 32 - pw
	iW = int32(1) << (uint(iV) % 32)
	if iG != 0 {
		goto em
	}
	dw = 0
en:
	if uint32(iU+pv) < uint32(int32(uint32(dw*3)>>2)) {
		O = bo
		ai = n
		aj = bp
		goto l
	}
	iX = 2
	if uint32(iU) < uint32(int32(uint32(dw)>>(uint(iX)%32))) {
		goto eo
	}
	iY = iW
ep:
	m.StepsLeft = b - 1
	px = Fn2497(m, g, iY, 1)
	a = m.M
	b = m.StepsLeft
	if px == 2 {
		aG = db
		goto q
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	i0 = 32 - iZ
	dx = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dy = int32(uint32(n) >> (uint(iZ) % 32))
	i1 = 2
	dz = dx + dy<<(uint(i1)%32)
	i2 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if uint32(i2) < uint32(i1) {
		goto eq
	}
	i4 = -1
	i5 = i2
	i6 = dy
	dA = 1
	i7 = dz
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = 1
	*(*int32)(unsafe.Add(a, uint32(i7))) = i5 | dB
	i8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dC = (i6 + dA) & int32(int64(i4<<(uint(i0)%32))^int64(i4))
	dD = i8 + dC<<2
	i9 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if uint32(dB) < uint32(i9) {
		i5 = i9
		i6 = dC
		dA = dA + dB
		i7 = dD
		goto er
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	O = i8 + int32(1)<<(uint(32-py)%32)<<2 + dC<<3
	ai = n
	aj = dD
l:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	pz = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(O))) = pz
	pA = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = pA
	ja = 1
	pB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = pB + ja
	aG = ja
	goto q
ae:
	bo = 0
	iG = iE
	bp = iF
	goto af
d9:
	iE = 0
	iF = h7
	goto ae
ea:
	pR = *(*int64)(unsafe.Add(a, uint32(k)+8))
	bl = ag
	bt = pR
	goto ad
ac:
	iw = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(iw)
	ix = -1
	pT = *(*int64)(unsafe.Add(a, uint32(k)))
	df = de
	iy = iw
	iz = dd
	dg = 1
	dh = ag
	iA = dc
	dG = pT
	dH = jj
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iy != 0 {
		di = k
		N = dh
		br = dG
		bs = dH
		dj = 1
		goto ah
	}
	if df == 1 {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(iz))) = df | 1
	pV = *(*int64)(unsafe.Add(a, uint32(g)+8))
	pa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	di = k + 8
	N = pa
	br = dG
	bs = pV
	dj = 0
ah:
	dk = (dg + iA) & int32(int64(ix<<(uint(iu)%32))^int64(ix))
	dl = N + dk<<2
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = dl
	if N != 0 {
		goto eu
	}
	iB = 0
ev:
	iC = N + iB<<2 + dk<<3
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = iC
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if dm != 0 {
		goto ew
	}
	iD = di
ex:
	*(*int64)(unsafe.Add(a, uint32(k))) = br
	pW = *(*int64)(unsafe.Add(a, uint32(iD)))
	bl = N
	bt = pW
	goto ad
et:
	pU = *(*int64)(unsafe.Add(a, uint32(k)+8))
	di = k
	N = dh
	br = pU
	bs = dH
	dj = 1
	goto ah
eu:
	iB = int32(1) << (uint(32-base.I32_wrap_i64(bs)&255) % 32)
	goto ev
ai:
	df = dm
	iy = dj
	iz = dl
	dg = dg + 1
	dh = N
	iA = dk
	dG = br
	dH = bs
	goto es
ew:
	if dm&-2 != n {
		goto ai
	}
	pb = *(*int32)(unsafe.Add(a, uint32(iC)))
	pc = *(*int32)(unsafe.Add(a, uint32(K)))
	if pb != pc {
		goto ai
	}
	iD = k + 8
	goto ex
eb:
	pi = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+68))
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk+172)))
	if pj != pl {
		goto k
	}
	goto ec
ek:
	iH = 1
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	m.StepsLeft = b - 1
	pr = Fn2497(m, g, iH<<(uint(32-pq)%32), iH)
	a = m.M
	b = m.StepsLeft
	if pr == 2 {
		aG = db
		goto q
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	iJ = 32 - iI
	dp = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dq = int32(uint32(n) >> (uint(iI) % 32))
	iK = 2
	dr = dp + dq<<(uint(iK)%32)
	iL = *(*int32)(unsafe.Add(a, uint32(dr)))
	if uint32(iL) < uint32(iK) {
		goto ey
	}
	iN = -1
	iO = iL
	iP = dq
	ds = 1
	iQ = dr
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = 1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iO | dt
	iR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	du = (iP + ds) & int32(int64(iN<<(uint(iJ)%32))^int64(iN))
	dv = iR + du<<2
	iS = *(*int32)(unsafe.Add(a, uint32(dv)))
	if uint32(dt) < uint32(iS) {
		iO = iS
		iP = du
		ds = ds + dt
		iQ = dv
		goto ez
	}
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	O = iR + int32(1)<<(uint(32-ps)%32)<<2 + du<<3
	ai = n
	aj = dv
	goto l
ey:
	if dp != 0 {
		goto eA
	}
	iM = 0
eB:
	O = dp + iM<<2 + dq<<3
	ai = n
	aj = dr
	goto l
eA:
	iM = int32(1) << (uint(iJ) % 32)
	goto eB
el:
	pu = *(*int32)(unsafe.Add(a, uint32(g)+24))
	iT = 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = pu - iT
	O = bo
	ai = n | iT
	aj = bp
	goto l
em:
	dw = iW
	goto en
eo:
	iY = iX << (uint(iV) % 32)
	goto ep
eq:
	if dx != 0 {
		goto eC
	}
	i3 = 0
eD:
	O = dx + i3<<2 + dy<<3
	ai = n
	aj = dz
	goto l
eC:
	i3 = int32(1) << (uint(i0) % 32)
	goto eD
}
func Fn6056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var nh, c, ni, nj, r, cS, fE, fF, fG, nk, fH, fI, cT, nl, fJ, fK int32
	var nm, bq, nn, fL, fM, fN, cU, s, no, np, br, fO, e, fP, aZ, fQ int32
	var nq, nr, fR, cV, cW, cX, fS, ns, nt, nu, nv, nw, fT, E, fU, fV int32
	var fW, fX, nx, ci, cj, fY, ad, fZ, f0, ny, nz, f1, f2, nA, ck, f3 int32
	var nB, cY, nC, f4, nD, f5, cZ, f6, nE, a0, f7, f8, nF, nG, f9, nH int32
	var ae, ga, nI, af, nJ, nK, nL, nM, nN, gb, gc, nO, gd, nP, ge, c0 int32
	var gf, bs, nQ, nR, nS, nT, c1, gg, nU, R, nV, gh, gi, bt, nW, c2 int32
	var aN, c3, nX, nY, gj, gk, nZ, n0, n1, n2, n3, n4, c4, gl, gm, c5 int32
	var n5, gn, gp, n6, bu, n7, gq, gr, gs, c6, t, n8, n9, bv, gt, f int32
	var gu, a1, gv, oa, ob, gw, c7, c8, c9, gx, oc, od, oe, of, og, gy int32
	var F, gz, gA, gB, gC, oh, cl, cm, gD, ag, gE, gF, oi, oj, gG, gH int32
	var ok, cn, gI, ol, da, om, gJ, on, gK, db, gL, oo, a2, gM, gN, op int32
	var oq, gO, or, ah, gP, os, ai, ot, ou, ov, ow, ox, gQ, gR, oy, gS int32
	var oz, gT, dc, gU, bw, oA, oB, oC, oD, dd, gV, oE, S, oF, gW, gX int32
	var bx, oG, de, aO, df, oH, oI, gY, gZ, oJ, oK, oL, oM, oN, oO, dg int32
	var g0, by, g1, dh, g2, oP, di, g3, oQ, bz, oR, g4, g5, g6, dj, u int32
	var oS, oT, bA, g7, g, g8, a3, g9, oU, oV, ha, dk, dl, dm, hb, oW int32
	var oX, oY, oZ, o0, hc, G, hd, he, dn, hf, o1, co, cp, hg, aj, hh int32
	var hi, o2, o3, hj, hk, o4, cq, hl, o5, do, o6, hm, o7, hn, dp, ho int32
	var o8, a4, hp, hq, o9, pa, hr, pb, ak, hs, pc, al, pd, pe, pf, pg int32
	var ph, ht, hu, pi, hv, pj, hw, dq, hx, bB, pk, pl, pm, pn, dr, hy int32
	var po, T, pp, hz, hA, bC, pq, ds, aP, dt, pr, ps, hB, hC, pt, pu int32
	var pv, pw, px, py, du, hD, bD, hE, dv, hF, pz, dw, hG, pA, bE, pB int32
	var hH, hI, hJ, dx, v, pC, pD, bF, hK, h, hL, a5, hM, pE, pF, hN int32
	var dy, dz, dA, hO, pG, pH, pI, pJ, pK, hP, H, hQ, hR, dB, hS, pL int32
	var cr, cs, hT, am, hU, hV, pM, pN, hW, hX, pO, ct, hY, pP, dC, pQ int32
	var hZ, pR, h0, dD, h1, pS, a6, h2, h3, pT, pU, h4, pV, an, h5, pW int32
	var ao, pX, pY, pZ, p0, p1, h6, h7, p2, h8, p3, h9, dE, ia, bG, p4 int32
	var p5, p6, p7, dF, ib, p8, U, p9, ic, id, bH, qa, dG, aQ, dH, qb int32
	var qc, ie, ig, qd, qe, qf, qg, qh, qi, dI, ih, bI, ii, dJ, ij, qj int32
	var dK, ik, qk, bJ, ql, il, im, in, dL, w, qm, qn, bK, io, i, ip int32
	var a7, iq, qo, qp, ir, dM, dN, dO, is, qq, qr, qs, qt, qu, it, I int32
	var iu, iv, dP, iw, qv, cu, cv, ix, ap, iy, iz, qw, qx, iA, iB, qy int32
	var cw, iC, qz, dQ, qA, iD, qB, iE, dR, iF, qC, a8, iG, iH, qD, qE int32
	var iI, qF, aq, iJ, qG, ar, qH, qI, qJ, qK, qL, iK, iL, qM, iM, qN int32
	var iN, dS, iO, bL, qO, qP, qQ, qR, dT, iP, qS, V, qT, iQ, iR, bM int32
	var qU, dU, aR, dV, qV, qW, iS, iT, qX, qY, qZ, q0, q1, q2, dW, iU int32
	var bN, iV, dX, iW, q3, dY, iX, q4, bO, q5, iY, iZ, i0, dZ, x, q6 int32
	var q7, bP, i1, j, i2, a9, i3, q8, q9, i4, d0, d1, d2, i5, ra, rb int32
	var rc, rd, re, i6, J, i7, i8, d3, i9, rf, cx, cy, ja, as, jb, jc int32
	var rg, rh, jd, je, ri, cz, jf, rj, d4, rk, jg, rl, jh, d5, ji, rm int32
	var ba, jj, jk, rn, ro, jl, rp, at, jm, rq, au, rr, rs, rt, ru, rv int32
	var jn, jo, rw, jp, rx, jq, d6, jr, bQ, ry, rz, rA, rB, d7, js, rC int32
	var W, rD, jt, ju, bR, rE, d8, aS, d9, rF, rG, jv, jw, rH, rI, rJ int32
	var rK, rL, rM, ea, jx, bS, jy, eb, jz, rN, ec, jA, rO, bT, rP, jB int32
	var jC, jD, ed, y, rQ, rR, bU, jE, k, jF, bb, jG, rS, rT, jH, ee int32
	var ef, eg, jI, rU, rV, rW, rX, rY, jJ, K, jK, jL, eh, jM, rZ, cA int32
	var cB, jN, av, jO, jP, r0, r1, jQ, jR, r2, cC, jS, r3, ei, r4, jT int32
	var r5, jU, ej, jV, r6, bc, jW, jX, r7, r8, jY, r9, aw, jZ, sa, ax int32
	var sb, sc, sd, se, sf, j0, j1, sg, j2, sh, j3, ek, j4, bV, si, sj int32
	var sk, sl, el, j5, sm, X, sn, j6, j7, bW, so, em, aT, en, sp, sq int32
	var j8, j9, sr, ss, st, su, sv, sw, eo, ka, bd, kb, ep, kc, sx, eq int32
	var kd, sy, bX, sz, ke, kf, kg, er, z, sA, sB, bY, kh, l, ki, be int32
	var kj, sC, sD, kk, es, et, eu, kl, sE, sF, sG, sH, sI, km, L, kn int32
	var sJ, cD, cE, ko, ay, kp, kq, sK, sL, kr, ks, sM, cF, kt, sN, ev int32
	var sO, ku, sP, kv, ew, kw, sQ, bf, kx, ky, sR, sS, kz, sT, az, kA int32
	var sU, aA, sV, sW, sX, sY, sZ, kB, kC, s0, kD, s1, kE, ex, kF, bZ int32
	var s2, s3, s4, s5, ey, kG, s6, Y, s7, kH, kI, b0, s8, ez, aU, eA int32
	var s9, ta, kJ, kK, tb, tc, td, te, tf, tg, eB, kL, kM, eC, th, kN int32
	var kO, ti, b1, tj, kP, kQ, kR, eD, A, tk, tl, b2, kS, n, kT, bg int32
	var kU, tm, tn, kV, eE, eF, eG, kW, to, tp, tq, tr, ts, kX, N, kY int32
	var kZ, k0, k1, tt, cG, cH, k2, aB, k3, k4, tu, tv, k5, k6, tw, cI int32
	var k7, tx, eH, ty, k8, tz, k9, eI, la, tA, bh, lb, lc, tB, tC, ld int32
	var tD, aC, le, tE, aD, tF, tG, tH, tI, tJ, lf, lg, tK, lh, tL, li int32
	var eJ, lj, b3, tM, tN, tO, tP, eK, lk, tQ, Z, tR, ll, lm, b4, tS int32
	var eL, aV, eM, tT, tU, ln, lo, tV, tW, tX, tY, tZ, t0, eN, lp, bi int32
	var lq, eO, lr, t1, eP, ls, t2, b5, t3, lt, lu, lv, eQ, B, t4, t5 int32
	var b6, lw, o, lx, bj, ly, t6, t7, lz, eR, eS, eT, lA, t8, t9, ua int32
	var ub, uc, lB, O, lC, ud, cJ, cK, lD, aE, lE, lF, ue, uf, lG, lH int32
	var ug, cL, lI, uh, eU, ui, lJ, uj, lK, eV, lL, uk, bk, lM, lN, ul int32
	var um, lO, un, aF, lP, uo, aG, up, uq, ur, us, ut, lQ, lR, uu, lS int32
	var uv, lT, eW, lU, b7, uw, ux, uy, uz, eX, lV, uA, aa, uB, lW, lX int32
	var b8, uC, eY, aW, eZ, uD, uE, lY, lZ, uF, uG, uH, uI, uJ, uK, e0 int32
	var l3, bl, l4, e1, l5, uL, e2, l6, uM, b9, uN, l7, l8, l9, e3, C int32
	var uO, uP, ca, ma, p, mb, bm, mc, uQ, uR, md, e4, e5, e6, me, uS int32
	var uT, uU, uV, uW, mf, P, mg, uX, cM, cN, mh, aH, mi, mj, uY, uZ int32
	var mk, ml, u0, cO, mm, u1, e7, u2, mn, u3, mo, e8, mp, u4, bn, mq int32
	var mr, u5, u6, ms, u7, aI, mt, u8, aJ, u9, va, vb, vc, vd, mu, mv int32
	var ve, mw, vf, mx, e9, my, cb, vg, vh, vi, vj, fa, mz, vk, ab, vl int32
	var mA, mB, cc, vm, fb, aX, fc, vn, vo, mC, mD, vp, vq, vr, vs, vt int32
	var vu, fd, mE, cd, mF, fe, mG, vv, ff, mH, vw, ce, vx, mI, mJ, mK int32
	var fg, D, vy, vz, cf, mL, q, mM, bo, mN, vA, vB, mO, fh, fi, fj int32
	var mP, vC, vD, vE, vF, vG, mQ, Q, mR, mS, fk, mT, vH, cP, cQ, mU int32
	var aK, mV, mW, vI, vJ, mX, mY, vK, cR, mZ, vL, fl, vM, m0, vN, m1 int32
	var fm, m2, vO, bp, m3, m4, vP, vQ, m5, vR, aL, m6, vS, aM, vT, vU int32
	var vV, vW, vX, m7, m8, vY, m9, vZ, na, fn, nb, cg, v0, v1, v2, v3 int32
	var fo, nc, v4, ac, v5, nd, ne, ch, v6, fp, aY, fq, v7, v8, nf, ng int32
	var v9, wa, wb, wc, wd, we, fr, d int32
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nJ, nK, nL, ot, ou, ov, pd, pe, pf, pX, pY, pZ, qH, qI, qJ, rr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rs, rt, sb, sc, sd, sV, sW, sX, tF, tG, tH, up, uq, ur, u9, va
	_, _, _, _ = vb, vT, vU, vV
	nh = m.G0
	c = nh - 32
	m.G0 = c
	ni = *(*int32)(unsafe.Add(a, uint32(l1)))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	r = *(*int32)(unsafe.Add(a, uint32(nj)))
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	fE = 25494368
	if uint32(cS) < uint32(fE) {
		goto be
	}
	fF = fE
bf:
	if uint32(cS) < 25494080 {
		goto bg
	}
	fG = fF
bh:
	nk = base.I32_div_s(cS-fG, int32(24))
	switch nk {
	case 0:
		goto bi
	case 1:
		goto bj
	case 2:
		goto bk
	case 3:
		goto bl
	case 4:
		goto bm
	case 5:
		goto bn
	case 6:
		goto bo
	case 7:
		goto bp
	case 8:
		goto bq
	case 9:
		goto br
	case 10:
		goto bs
	case 11:
		goto bt
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
bt:
	if 1073741824 <= uint32(l2) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	cd = l2 << 1
	if 48 < uint32(l2) {
		ff = 11
		goto aj
	}
	mF = 1
	if uint32(cd) <= uint32(mF) {
		goto bv
	}
	fe = cd
bw:
	mG = (0-fe)&7 + fe
	if 103 < uint32(mG) {
		ff = 27
		goto aj
	}
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(mG)>>3))+uint32(_consts[21]))))
	ff = vv + 2
aj:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	mH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = mH
	vw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = vw
	ce = 0
	vx = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	mI = Fn5881(m, l0, 25494056, vx, mH, 4, ce)
	a = m.M
	b = m.StepsLeft
	mJ = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = mJ
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = mI
	mK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = mK
	if mI == ce {
		goto bx
	}
	fg = 0
	m.StepsLeft = b - 1
	D = Fn1633(m, l0, ff&255, fg, c+24, fg)
	a = m.M
	b = m.StepsLeft
	vy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	vz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(vy))) = vz
	if D == fg {
		cg = ce
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -515396075520
	cf = 0
	mL = 16
	fD = *(*int64)(unsafe.Add(a, uint32(c+mL)))
	*(*int64)(unsafe.Add(a, uint32(D+mL))) = fD
	if uint64(fD) < 18446743571198377984 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(fD)&-1048576)))
	if q == 0 {
		goto b
	}
	mM = *(*int32)(unsafe.Add(a, uint32(q)+188))
	if mM != D {
		goto M
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)+192))
	if uint32(cf) < uint32(bo) {
		goto by
	}
	vB = *(*int32)(unsafe.Add(a, uint32(q)+196))
	mO = vB + bo
	if uint32(mO) < uint32(cf) {
		goto M
	}
	fh = 1
	fi = mO
bz:
	if uint32(cf) < uint32(bo) {
		goto bA
	}
	fj = bo
bB:
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = fj
	if uint32(fh) < uint32(fi) {
		goto bC
	}
	mP = fh
bD:
	*(*int32)(unsafe.Add(a, uint32(q)+196)) = mP - fj
bE:
	*(*int64)(unsafe.Add(a, uint32(D+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(D+24))) = base.I64_extend_i32_u(l2)
	mQ = D + 16
	if 49 <= uint32(l2) {
		goto bF
	}
	nb = D + 48
	*(*int64)(unsafe.Add(a, uint32(mQ)+24)) = base.I64_extend_i32_u(nb)
	if cd == 0 {
		goto ak
	}
	base.MemoryFill(m, nb, int32(0), cd)
ak:
	cg = D
L:
	v0 = *(*int32)(unsafe.Add(a, uint32(c)))
	v1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(v0))) = v1
	v2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)+796))
	if v3 == 0 {
		d = cg
		goto a
	}
	fo = c + 12
	nc = 0
	v4 = m.G0
	ac = v4 - 16
	m.G0 = ac
	v5 = *(*int32)(unsafe.Add(a, uint32(fo)))
	nd = *(*int32)(unsafe.Add(a, uint32(v5)+88))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+248))
	*(*int32)(unsafe.Add(a, uint32(nd)+248)) = nc
	if ne == nc {
		goto al
	}
	ch = *(*int32)(unsafe.Add(a, uint32(fo)))
	v6 = *(*int32)(unsafe.Add(a, uint32(ch)+1100))
	if 1 < v6 {
		goto al
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ch)+160))
	*(*int32)(unsafe.Add(a, uint32(ch)+160)) = fp + 1
	aY = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(aY)+84))
	v7 = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+1304)))
	if v7 != 0 {
		fr = fp
		goto am
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(aY)+1100))
	if v8 == 4 {
		fr = fp
		goto am
	}
	nf = 1
	*(*uint8)(unsafe.Add(a, uint32(fq)+1304)) = uint8(nf)
	ng = 12
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aY + ng
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ne
	v9 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = ac + 4
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = v9
	wa = *(*int32)(unsafe.Add(a, uint32(aY)+88))
	m.StepsLeft = b - 1
	Fn5501(m, wa, aY, ac+ng)
	a = m.M
	b = m.StepsLeft
	wb = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	wc = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(wb))) = wc
	wd = 0
	*(*uint8)(unsafe.Add(a, uint32(fq)+1304)) = uint8(wd)
	we = *(*int32)(unsafe.Add(a, uint32(ch)+160))
	fr = we - nf
am:
	*(*int32)(unsafe.Add(a, uint32(ch)+160)) = fr
al:
	m.G0 = ac + 16
	d = cg
	goto a
bs:
	if 268435456 <= uint32(l2) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	bl = l2 << 3
	if 12 < uint32(l2) {
		e2 = 11
		goto an
	}
	l4 = 1
	if uint32(bl) <= uint32(l4) {
		goto bH
	}
	e1 = bl
bI:
	l5 = (0-e1)&7 + e1
	if 103 < uint32(l5) {
		e2 = 27
		goto an
	}
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l5)>>3))+uint32(_consts[21]))))
	e2 = uL + 2
an:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	l6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l6
	uM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = uM
	b9 = 0
	uN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	l7 = Fn5881(m, l0, 25494032, uN, l6, 4, b9)
	a = m.M
	b = m.StepsLeft
	l8 = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l7
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l9
	if l7 == b9 {
		goto bJ
	}
	e3 = 0
	m.StepsLeft = b - 1
	C = Fn1633(m, l0, e2&255, e3, c+24, e3)
	a = m.M
	b = m.StepsLeft
	uO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	uP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(uO))) = uP
	if C == e3 {
		cb = b9
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -515396075520
	ca = 0
	ma = 16
	fC = *(*int64)(unsafe.Add(a, uint32(c+ma)))
	*(*int64)(unsafe.Add(a, uint32(C+ma))) = fC
	if uint64(fC) < 18446743571198377984 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(fC)&-1048576)))
	if p == 0 {
		goto c
	}
	mb = *(*int32)(unsafe.Add(a, uint32(p)+188))
	if mb != C {
		goto O
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)+192))
	if uint32(ca) < uint32(bm) {
		goto bK
	}
	uR = *(*int32)(unsafe.Add(a, uint32(p)+196))
	md = uR + bm
	if uint32(md) < uint32(ca) {
		goto O
	}
	e4 = 1
	e5 = md
bL:
	if uint32(ca) < uint32(bm) {
		goto bM
	}
	e6 = bm
bN:
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = e6
	if uint32(e4) < uint32(e5) {
		goto bO
	}
	me = e4
bP:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = me - e6
bQ:
	*(*int64)(unsafe.Add(a, uint32(C+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(C+24))) = base.I64_extend_i32_u(l2)
	mf = C + 16
	if 13 <= uint32(l2) {
		goto bR
	}
	my = C + 48
	*(*int64)(unsafe.Add(a, uint32(mf)+24)) = base.I64_extend_i32_u(my)
	if bl == 0 {
		goto ao
	}
	base.MemoryFill(m, my, int32(0), bl)
ao:
	cb = C
N:
	vg = *(*int32)(unsafe.Add(a, uint32(c)))
	vh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(vg))) = vh
	vi = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+796))
	if vj == 0 {
		d = cb
		goto a
	}
	fa = c + 12
	mz = 0
	vk = m.G0
	ab = vk - 16
	m.G0 = ab
	vl = *(*int32)(unsafe.Add(a, uint32(fa)))
	mA = *(*int32)(unsafe.Add(a, uint32(vl)+88))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+248))
	*(*int32)(unsafe.Add(a, uint32(mA)+248)) = mz
	if mB == mz {
		goto ap
	}
	cc = *(*int32)(unsafe.Add(a, uint32(fa)))
	vm = *(*int32)(unsafe.Add(a, uint32(cc)+1100))
	if 1 < vm {
		goto ap
	}
	fb = *(*int32)(unsafe.Add(a, uint32(cc)+160))
	*(*int32)(unsafe.Add(a, uint32(cc)+160)) = fb + 1
	aX = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(fc)+1304)))
	if vn != 0 {
		fd = fb
		goto aq
	}
	vo = *(*int32)(unsafe.Add(a, uint32(aX)+1100))
	if vo == 4 {
		fd = fb
		goto aq
	}
	mC = 1
	*(*uint8)(unsafe.Add(a, uint32(fc)+1304)) = uint8(mC)
	mD = 12
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aX + mD
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = mB
	vp = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = ab + 4
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = vp
	vq = *(*int32)(unsafe.Add(a, uint32(aX)+88))
	m.StepsLeft = b - 1
	Fn5501(m, vq, aX, ab+mD)
	a = m.M
	b = m.StepsLeft
	vr = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	vs = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(vr))) = vs
	vt = 0
	*(*uint8)(unsafe.Add(a, uint32(fc)+1304)) = uint8(vt)
	vu = *(*int32)(unsafe.Add(a, uint32(cc)+160))
	fd = vu - mC
aq:
	*(*int32)(unsafe.Add(a, uint32(cc)+160)) = fd
ap:
	m.G0 = ab + 16
	d = cb
	goto a
br:
	if 268435456 <= uint32(l2) {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	bi = l2 << 3
	if 12 < uint32(l2) {
		eP = 11
		goto ar
	}
	lq = 1
	if uint32(bi) <= uint32(lq) {
		goto bT
	}
	eO = bi
bU:
	lr = (0-eO)&7 + eO
	if 103 < uint32(lr) {
		eP = 27
		goto ar
	}
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(lr)>>3))+uint32(_consts[21]))))
	eP = t1 + 2
ar:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	ls = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ls
	t2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t2
	b5 = 0
	t3 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	lt = Fn5881(m, l0, 25494008, t3, ls, 4, b5)
	a = m.M
	b = m.StepsLeft
	lu = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = lu
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = lt
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = lv
	if lt == b5 {
		goto bV
	}
	eQ = 0
	m.StepsLeft = b - 1
	B = Fn1633(m, l0, eP&255, eQ, c+24, eQ)
	a = m.M
	b = m.StepsLeft
	t4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(t4))) = t5
	if B == eQ {
		b7 = b5
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -515396075520
	b6 = 0
	lw = 16
	fB = *(*int64)(unsafe.Add(a, uint32(c+lw)))
	*(*int64)(unsafe.Add(a, uint32(B+lw))) = fB
	if uint64(fB) < 18446743571198377984 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(fB)&-1048576)))
	if o == 0 {
		goto d
	}
	lx = *(*int32)(unsafe.Add(a, uint32(o)+188))
	if lx != B {
		goto Q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)+192))
	if uint32(b6) < uint32(bj) {
		goto bW
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(o)+196))
	lz = t7 + bj
	if uint32(lz) < uint32(b6) {
		goto Q
	}
	eR = 1
	eS = lz
bX:
	if uint32(b6) < uint32(bj) {
		goto bY
	}
	eT = bj
bZ:
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = eT
	if uint32(eR) < uint32(eS) {
		goto b0
	}
	lA = eR
b1:
	*(*int32)(unsafe.Add(a, uint32(o)+196)) = lA - eT
b2:
	*(*int64)(unsafe.Add(a, uint32(B+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(B+24))) = base.I64_extend_i32_u(l2)
	lB = B + 16
	if 13 <= uint32(l2) {
		goto b3
	}
	lU = B + 48
	*(*int64)(unsafe.Add(a, uint32(lB)+24)) = base.I64_extend_i32_u(lU)
	if bi == 0 {
		goto as
	}
	base.MemoryFill(m, lU, int32(0), bi)
as:
	b7 = B
P:
	uw = *(*int32)(unsafe.Add(a, uint32(c)))
	ux = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(uw))) = ux
	uy = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+796))
	if uz == 0 {
		d = b7
		goto a
	}
	eX = c + 12
	lV = 0
	uA = m.G0
	aa = uA - 16
	m.G0 = aa
	uB = *(*int32)(unsafe.Add(a, uint32(eX)))
	lW = *(*int32)(unsafe.Add(a, uint32(uB)+88))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+248))
	*(*int32)(unsafe.Add(a, uint32(lW)+248)) = lV
	if lX == lV {
		goto at
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(eX)))
	uC = *(*int32)(unsafe.Add(a, uint32(b8)+1100))
	if 1 < uC {
		goto at
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b8)+160))
	*(*int32)(unsafe.Add(a, uint32(b8)+160)) = eY + 1
	aW = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aW)+84))
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+1304)))
	if uD != 0 {
		e0 = eY
		goto au
	}
	uE = *(*int32)(unsafe.Add(a, uint32(aW)+1100))
	if uE == 4 {
		e0 = eY
		goto au
	}
	lY = 1
	*(*uint8)(unsafe.Add(a, uint32(eZ)+1304)) = uint8(lY)
	lZ = 12
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aW + lZ
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = lX
	uF = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = aa + 4
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = uF
	uG = *(*int32)(unsafe.Add(a, uint32(aW)+88))
	m.StepsLeft = b - 1
	Fn5501(m, uG, aW, aa+lZ)
	a = m.M
	b = m.StepsLeft
	uH = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	uI = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(uH))) = uI
	uJ = 0
	*(*uint8)(unsafe.Add(a, uint32(eZ)+1304)) = uint8(uJ)
	uK = *(*int32)(unsafe.Add(a, uint32(b8)+160))
	e0 = uK - lY
au:
	*(*int32)(unsafe.Add(a, uint32(b8)+160)) = e0
at:
	m.G0 = aa + 16
	d = b7
	goto a
bq:
	if l2 < 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	if uint32(l2) <= 96 {
		goto b5
	}
	kN = 11
b6:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	kO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = kO
	ti = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ti
	b1 = 0
	tj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	kP = Fn5881(m, l0, 25493984, tj, kO, 4, b1)
	a = m.M
	b = m.StepsLeft
	kQ = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = kQ
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = kP
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = kR
	if kP == b1 {
		goto b7
	}
	eD = 0
	m.StepsLeft = b - 1
	A = Fn1633(m, l0, kN&255, eD, c+24, eD)
	a = m.M
	b = m.StepsLeft
	tk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(tk))) = tl
	if A == eD {
		b3 = b1
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -515396075520
	b2 = 0
	kS = 16
	fA = *(*int64)(unsafe.Add(a, uint32(c+kS)))
	*(*int64)(unsafe.Add(a, uint32(A+kS))) = fA
	if uint64(fA) < 18446743571198377984 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(fA)&-1048576)))
	if n == 0 {
		goto e
	}
	kT = *(*int32)(unsafe.Add(a, uint32(n)+188))
	if kT != A {
		goto S
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)+192))
	if uint32(b2) < uint32(bg) {
		goto b8
	}
	tn = *(*int32)(unsafe.Add(a, uint32(n)+196))
	kV = tn + bg
	if uint32(kV) < uint32(b2) {
		goto S
	}
	eE = 1
	eF = kV
b9:
	if uint32(b2) < uint32(bg) {
		goto ca
	}
	eG = bg
cb:
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = eG
	if uint32(eE) < uint32(eF) {
		goto cc
	}
	kW = eE
cd:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = kW - eG
ce:
	*(*int64)(unsafe.Add(a, uint32(A+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(A+24))) = base.I64_extend_i32_u(l2)
	kX = A + 16
	if 97 <= uint32(l2) {
		goto cf
	}
	lj = A + 48
	*(*int64)(unsafe.Add(a, uint32(kX)+24)) = base.I64_extend_i32_u(lj)
	if l2 == 0 {
		goto av
	}
	base.MemoryFill(m, lj, int32(0), l2)
av:
	b3 = A
R:
	tM = *(*int32)(unsafe.Add(a, uint32(c)))
	tN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(tM))) = tN
	tO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+796))
	if tP == 0 {
		d = b3
		goto a
	}
	eK = c + 12
	lk = 0
	tQ = m.G0
	Z = tQ - 16
	m.G0 = Z
	tR = *(*int32)(unsafe.Add(a, uint32(eK)))
	ll = *(*int32)(unsafe.Add(a, uint32(tR)+88))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+248))
	*(*int32)(unsafe.Add(a, uint32(ll)+248)) = lk
	if lm == lk {
		goto aw
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(eK)))
	tS = *(*int32)(unsafe.Add(a, uint32(b4)+1100))
	if 1 < tS {
		goto aw
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b4)+160))
	*(*int32)(unsafe.Add(a, uint32(b4)+160)) = eL + 1
	aV = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(aV)+84))
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+1304)))
	if tT != 0 {
		eN = eL
		goto ax
	}
	tU = *(*int32)(unsafe.Add(a, uint32(aV)+1100))
	if tU == 4 {
		eN = eL
		goto ax
	}
	ln = 1
	*(*uint8)(unsafe.Add(a, uint32(eM)+1304)) = uint8(ln)
	lo = 12
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aV + lo
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = lm
	tV = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = Z + 4
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = tV
	tW = *(*int32)(unsafe.Add(a, uint32(aV)+88))
	m.StepsLeft = b - 1
	Fn5501(m, tW, aV, Z+lo)
	a = m.M
	b = m.StepsLeft
	tX = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	tY = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tY
	tZ = 0
	*(*uint8)(unsafe.Add(a, uint32(eM)+1304)) = uint8(tZ)
	t0 = *(*int32)(unsafe.Add(a, uint32(b4)+160))
	eN = t0 - ln
ax:
	*(*int32)(unsafe.Add(a, uint32(b4)+160)) = eN
aw:
	m.G0 = Z + 16
	d = b3
	goto a
bp:
	if 268435456 <= uint32(l2) {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	bd = l2 << 3
	if 12 < uint32(l2) {
		eq = 11
		goto ay
	}
	kb = 1
	if uint32(bd) <= uint32(kb) {
		goto ch
	}
	ep = bd
ci:
	kc = (0-ep)&7 + ep
	if 103 < uint32(kc) {
		eq = 27
		goto ay
	}
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(kc)>>3))+uint32(_consts[21]))))
	eq = sx + 2
ay:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	kd = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = kd
	sy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = sy
	bX = 0
	sz = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	ke = Fn5881(m, l0, 25493960, sz, kd, 4, bX)
	a = m.M
	b = m.StepsLeft
	kf = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = kf
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ke
	kg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = kg
	if ke == bX {
		goto cj
	}
	er = 0
	m.StepsLeft = b - 1
	z = Fn1633(m, l0, eq&255, er, c+24, er)
	a = m.M
	b = m.StepsLeft
	sA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	sB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sB
	if z == er {
		bZ = bX
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -515396075520
	bY = 0
	kh = 16
	fz = *(*int64)(unsafe.Add(a, uint32(c+kh)))
	*(*int64)(unsafe.Add(a, uint32(z+kh))) = fz
	if uint64(fz) < 18446743571198377984 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(fz)&-1048576)))
	if l == 0 {
		goto f
	}
	ki = *(*int32)(unsafe.Add(a, uint32(l)+188))
	if ki != z {
		goto U
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if uint32(bY) < uint32(be) {
		goto ck
	}
	sD = *(*int32)(unsafe.Add(a, uint32(l)+196))
	kk = sD + be
	if uint32(kk) < uint32(bY) {
		goto U
	}
	es = 1
	et = kk
cl:
	if uint32(bY) < uint32(be) {
		goto cm
	}
	eu = be
cn:
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = eu
	if uint32(es) < uint32(et) {
		goto co
	}
	kl = es
cp:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = kl - eu
cq:
	*(*int64)(unsafe.Add(a, uint32(z+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(z+24))) = base.I64_extend_i32_u(l2)
	km = z + 16
	if 13 <= uint32(l2) {
		goto cr
	}
	kF = z + 48
	*(*int64)(unsafe.Add(a, uint32(km)+24)) = base.I64_extend_i32_u(kF)
	if bd == 0 {
		goto az
	}
	base.MemoryFill(m, kF, int32(0), bd)
az:
	bZ = z
T:
	s2 = *(*int32)(unsafe.Add(a, uint32(c)))
	s3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(s2))) = s3
	s4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)+796))
	if s5 == 0 {
		d = bZ
		goto a
	}
	ey = c + 12
	kG = 0
	s6 = m.G0
	Y = s6 - 16
	m.G0 = Y
	s7 = *(*int32)(unsafe.Add(a, uint32(ey)))
	kH = *(*int32)(unsafe.Add(a, uint32(s7)+88))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+248))
	*(*int32)(unsafe.Add(a, uint32(kH)+248)) = kG
	if kI == kG {
		goto aA
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ey)))
	s8 = *(*int32)(unsafe.Add(a, uint32(b0)+1100))
	if 1 < s8 {
		goto aA
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b0)+160))
	*(*int32)(unsafe.Add(a, uint32(b0)+160)) = ez + 1
	aU = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+1304)))
	if s9 != 0 {
		eB = ez
		goto aB
	}
	ta = *(*int32)(unsafe.Add(a, uint32(aU)+1100))
	if ta == 4 {
		eB = ez
		goto aB
	}
	kJ = 1
	*(*uint8)(unsafe.Add(a, uint32(eA)+1304)) = uint8(kJ)
	kK = 12
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aU + kK
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = kI
	tb = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = Y + 4
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = tb
	tc = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	m.StepsLeft = b - 1
	Fn5501(m, tc, aU, Y+kK)
	a = m.M
	b = m.StepsLeft
	td = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	te = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(td))) = te
	tf = 0
	*(*uint8)(unsafe.Add(a, uint32(eA)+1304)) = uint8(tf)
	tg = *(*int32)(unsafe.Add(a, uint32(b0)+160))
	eB = tg - kJ
aB:
	*(*int32)(unsafe.Add(a, uint32(b0)+160)) = eB
aA:
	m.G0 = Y + 16
	d = bZ
	goto a
bo:
	if 536870912 <= uint32(l2) {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	bS = l2 << 2
	if 24 < uint32(l2) {
		ec = 11
		goto aC
	}
	jy = 1
	if uint32(bS) <= uint32(jy) {
		goto ct
	}
	eb = bS
cu:
	jz = (0-eb)&7 + eb
	if 103 < uint32(jz) {
		ec = 27
		goto aC
	}
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(jz)>>3))+uint32(_consts[21]))))
	ec = rN + 2
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	jA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = jA
	rO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = rO
	bT = 0
	rP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	jB = Fn5881(m, l0, 25493936, rP, jA, 4, bT)
	a = m.M
	b = m.StepsLeft
	jC = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jC
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = jB
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jD
	if jB == bT {
		goto cv
	}
	ed = 0
	m.StepsLeft = b - 1
	y = Fn1633(m, l0, ec&255, ed, c+24, ed)
	a = m.M
	b = m.StepsLeft
	rQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	rR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rR
	if y == ed {
		bV = bT
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -515396075520
	bU = 0
	jE = 16
	fy = *(*int64)(unsafe.Add(a, uint32(c+jE)))
	*(*int64)(unsafe.Add(a, uint32(y+jE))) = fy
	if uint64(fy) < 18446743571198377984 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(fy)&-1048576)))
	if k == 0 {
		goto g
	}
	jF = *(*int32)(unsafe.Add(a, uint32(k)+188))
	if jF != y {
		goto W
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if uint32(bU) < uint32(bb) {
		goto cw
	}
	rT = *(*int32)(unsafe.Add(a, uint32(k)+196))
	jH = rT + bb
	if uint32(jH) < uint32(bU) {
		goto W
	}
	ee = 1
	ef = jH
cx:
	if uint32(bU) < uint32(bb) {
		goto cy
	}
	eg = bb
cz:
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = eg
	if uint32(ee) < uint32(ef) {
		goto cA
	}
	jI = ee
cB:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = jI - eg
cC:
	*(*int64)(unsafe.Add(a, uint32(y+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(y+24))) = base.I64_extend_i32_u(l2)
	jJ = y + 16
	if 25 <= uint32(l2) {
		goto cD
	}
	j4 = y + 48
	*(*int64)(unsafe.Add(a, uint32(jJ)+24)) = base.I64_extend_i32_u(j4)
	if bS == 0 {
		goto aD
	}
	base.MemoryFill(m, j4, int32(0), bS)
aD:
	bV = y
V:
	si = *(*int32)(unsafe.Add(a, uint32(c)))
	sj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(si))) = sj
	sk = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+796))
	if sl == 0 {
		d = bV
		goto a
	}
	el = c + 12
	j5 = 0
	sm = m.G0
	X = sm - 16
	m.G0 = X
	sn = *(*int32)(unsafe.Add(a, uint32(el)))
	j6 = *(*int32)(unsafe.Add(a, uint32(sn)+88))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+248))
	*(*int32)(unsafe.Add(a, uint32(j6)+248)) = j5
	if j7 == j5 {
		goto aE
	}
	bW = *(*int32)(unsafe.Add(a, uint32(el)))
	so = *(*int32)(unsafe.Add(a, uint32(bW)+1100))
	if 1 < so {
		goto aE
	}
	em = *(*int32)(unsafe.Add(a, uint32(bW)+160))
	*(*int32)(unsafe.Add(a, uint32(bW)+160)) = em + 1
	aT = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(aT)+84))
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(en)+1304)))
	if sp != 0 {
		eo = em
		goto aF
	}
	sq = *(*int32)(unsafe.Add(a, uint32(aT)+1100))
	if sq == 4 {
		eo = em
		goto aF
	}
	j8 = 1
	*(*uint8)(unsafe.Add(a, uint32(en)+1304)) = uint8(j8)
	j9 = 12
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aT + j9
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = j7
	sr = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = X + 4
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = sr
	ss = *(*int32)(unsafe.Add(a, uint32(aT)+88))
	m.StepsLeft = b - 1
	Fn5501(m, ss, aT, X+j9)
	a = m.M
	b = m.StepsLeft
	st = *(*int32)(unsafe.Add(a, uint32(X)+4))
	su = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(st))) = su
	sv = 0
	*(*uint8)(unsafe.Add(a, uint32(en)+1304)) = uint8(sv)
	sw = *(*int32)(unsafe.Add(a, uint32(bW)+160))
	eo = sw - j8
aF:
	*(*int32)(unsafe.Add(a, uint32(bW)+160)) = eo
aE:
	m.G0 = X + 16
	d = bV
	goto a
bn:
	if 536870912 <= uint32(l2) {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	bN = l2 << 2
	if 24 < uint32(l2) {
		dY = 11
		goto aG
	}
	iV = 1
	if uint32(bN) <= uint32(iV) {
		goto cF
	}
	dX = bN
cG:
	iW = (0-dX)&7 + dX
	if 103 < uint32(iW) {
		dY = 27
		goto aG
	}
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(iW)>>3))+uint32(_consts[21]))))
	dY = q3 + 2
aG:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	iX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iX
	q4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q4
	bO = 0
	q5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	iY = Fn5881(m, l0, 25493912, q5, iX, 4, bO)
	a = m.M
	b = m.StepsLeft
	iZ = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iZ
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = iY
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i0
	if iY == bO {
		goto cH
	}
	dZ = 0
	m.StepsLeft = b - 1
	x = Fn1633(m, l0, dY&255, dZ, c+24, dZ)
	a = m.M
	b = m.StepsLeft
	q6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q7
	if x == dZ {
		bQ = bO
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -515396075520
	bP = 0
	i1 = 16
	fx = *(*int64)(unsafe.Add(a, uint32(c+i1)))
	*(*int64)(unsafe.Add(a, uint32(x+i1))) = fx
	if uint64(fx) < 18446743571198377984 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(fx)&-1048576)))
	if j == 0 {
		goto h
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(j)+188))
	if i2 != x {
		goto Y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(bP) < uint32(a9) {
		goto cI
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(j)+196))
	i4 = q9 + a9
	if uint32(i4) < uint32(bP) {
		goto Y
	}
	d0 = 1
	d1 = i4
cJ:
	if uint32(bP) < uint32(a9) {
		goto cK
	}
	d2 = a9
cL:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = d2
	if uint32(d0) < uint32(d1) {
		goto cM
	}
	i5 = d0
cN:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = i5 - d2
cO:
	*(*int64)(unsafe.Add(a, uint32(x+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(x+24))) = base.I64_extend_i32_u(l2)
	i6 = x + 16
	if 25 <= uint32(l2) {
		goto cP
	}
	jr = x + 48
	*(*int64)(unsafe.Add(a, uint32(i6)+24)) = base.I64_extend_i32_u(jr)
	if bN == 0 {
		goto aH
	}
	base.MemoryFill(m, jr, int32(0), bN)
aH:
	bQ = x
X:
	ry = *(*int32)(unsafe.Add(a, uint32(c)))
	rz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ry))) = rz
	rA = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+796))
	if rB == 0 {
		d = bQ
		goto a
	}
	d7 = c + 12
	js = 0
	rC = m.G0
	W = rC - 16
	m.G0 = W
	rD = *(*int32)(unsafe.Add(a, uint32(d7)))
	jt = *(*int32)(unsafe.Add(a, uint32(rD)+88))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+248))
	*(*int32)(unsafe.Add(a, uint32(jt)+248)) = js
	if ju == js {
		goto aI
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d7)))
	rE = *(*int32)(unsafe.Add(a, uint32(bR)+1100))
	if 1 < rE {
		goto aI
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bR)+160))
	*(*int32)(unsafe.Add(a, uint32(bR)+160)) = d8 + 1
	aS = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aS)+84))
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+1304)))
	if rF != 0 {
		ea = d8
		goto aJ
	}
	rG = *(*int32)(unsafe.Add(a, uint32(aS)+1100))
	if rG == 4 {
		ea = d8
		goto aJ
	}
	jv = 1
	*(*uint8)(unsafe.Add(a, uint32(d9)+1304)) = uint8(jv)
	jw = 12
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aS + jw
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ju
	rH = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = W + 4
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = rH
	rI = *(*int32)(unsafe.Add(a, uint32(aS)+88))
	m.StepsLeft = b - 1
	Fn5501(m, rI, aS, W+jw)
	a = m.M
	b = m.StepsLeft
	rJ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	rK = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rK
	rL = 0
	*(*uint8)(unsafe.Add(a, uint32(d9)+1304)) = uint8(rL)
	rM = *(*int32)(unsafe.Add(a, uint32(bR)+160))
	ea = rM - jv
aJ:
	*(*int32)(unsafe.Add(a, uint32(bR)+160)) = ea
aI:
	m.G0 = W + 16
	d = bQ
	goto a
bm:
	if 536870912 <= uint32(l2) {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	bI = l2 << 2
	if 24 < uint32(l2) {
		dK = 11
		goto aK
	}
	ii = 1
	if uint32(bI) <= uint32(ii) {
		goto cR
	}
	dJ = bI
cS:
	ij = (0-dJ)&7 + dJ
	if 103 < uint32(ij) {
		dK = 27
		goto aK
	}
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ij)>>3))+uint32(_consts[21]))))
	dK = qj + 2
aK:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	ik = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ik
	qk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = qk
	bJ = 0
	ql = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	il = Fn5881(m, l0, 25493888, ql, ik, 4, bJ)
	a = m.M
	b = m.StepsLeft
	im = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = im
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = il
	in = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = in
	if il == bJ {
		goto cT
	}
	dL = 0
	m.StepsLeft = b - 1
	w = Fn1633(m, l0, dK&255, dL, c+24, dL)
	a = m.M
	b = m.StepsLeft
	qm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	qn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qn
	if w == dL {
		bL = bJ
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -515396075520
	bK = 0
	io = 16
	fw = *(*int64)(unsafe.Add(a, uint32(c+io)))
	*(*int64)(unsafe.Add(a, uint32(w+io))) = fw
	if uint64(fw) < 18446743571198377984 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(fw)&-1048576)))
	if i == 0 {
		goto i
	}
	ip = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if ip != w {
		goto aa
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(bK) < uint32(a7) {
		goto cU
	}
	qp = *(*int32)(unsafe.Add(a, uint32(i)+196))
	ir = qp + a7
	if uint32(ir) < uint32(bK) {
		goto aa
	}
	dM = 1
	dN = ir
cV:
	if uint32(bK) < uint32(a7) {
		goto cW
	}
	dO = a7
cX:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = dO
	if uint32(dM) < uint32(dN) {
		goto cY
	}
	is = dM
cZ:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = is - dO
c0:
	*(*int64)(unsafe.Add(a, uint32(w+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(w+24))) = base.I64_extend_i32_u(l2)
	it = w + 16
	if 25 <= uint32(l2) {
		goto c1
	}
	iO = w + 48
	*(*int64)(unsafe.Add(a, uint32(it)+24)) = base.I64_extend_i32_u(iO)
	if bI == 0 {
		goto aL
	}
	base.MemoryFill(m, iO, int32(0), bI)
aL:
	bL = w
Z:
	qO = *(*int32)(unsafe.Add(a, uint32(c)))
	qP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qP
	qQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)+796))
	if qR == 0 {
		d = bL
		goto a
	}
	dT = c + 12
	iP = 0
	qS = m.G0
	V = qS - 16
	m.G0 = V
	qT = *(*int32)(unsafe.Add(a, uint32(dT)))
	iQ = *(*int32)(unsafe.Add(a, uint32(qT)+88))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+248))
	*(*int32)(unsafe.Add(a, uint32(iQ)+248)) = iP
	if iR == iP {
		goto aM
	}
	bM = *(*int32)(unsafe.Add(a, uint32(dT)))
	qU = *(*int32)(unsafe.Add(a, uint32(bM)+1100))
	if 1 < qU {
		goto aM
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bM)+160))
	*(*int32)(unsafe.Add(a, uint32(bM)+160)) = dU + 1
	aR = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(aR)+84))
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+1304)))
	if qV != 0 {
		dW = dU
		goto aN
	}
	qW = *(*int32)(unsafe.Add(a, uint32(aR)+1100))
	if qW == 4 {
		dW = dU
		goto aN
	}
	iS = 1
	*(*uint8)(unsafe.Add(a, uint32(dV)+1304)) = uint8(iS)
	iT = 12
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aR + iT
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = iR
	qX = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = V + 4
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = qX
	qY = *(*int32)(unsafe.Add(a, uint32(aR)+88))
	m.StepsLeft = b - 1
	Fn5501(m, qY, aR, V+iT)
	a = m.M
	b = m.StepsLeft
	qZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	q0 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q0
	q1 = 0
	*(*uint8)(unsafe.Add(a, uint32(dV)+1304)) = uint8(q1)
	q2 = *(*int32)(unsafe.Add(a, uint32(bM)+160))
	dW = q2 - iS
aN:
	*(*int32)(unsafe.Add(a, uint32(bM)+160)) = dW
aM:
	m.G0 = V + 16
	d = bL
	goto a
bl:
	if 1073741824 <= uint32(l2) {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	bD = l2 << 1
	if 48 < uint32(l2) {
		dw = 11
		goto aO
	}
	hE = 1
	if uint32(bD) <= uint32(hE) {
		goto c3
	}
	dv = bD
c4:
	hF = (0-dv)&7 + dv
	if 103 < uint32(hF) {
		dw = 27
		goto aO
	}
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(hF)>>3))+uint32(_consts[21]))))
	dw = pz + 2
aO:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	hG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hG
	pA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = pA
	bE = 0
	pB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	hH = Fn5881(m, l0, 25493864, pB, hG, 4, bE)
	a = m.M
	b = m.StepsLeft
	hI = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hI
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hH
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hJ
	if hH == bE {
		goto c5
	}
	dx = 0
	m.StepsLeft = b - 1
	v = Fn1633(m, l0, dw&255, dx, c+24, dx)
	a = m.M
	b = m.StepsLeft
	pC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	pD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pD
	if v == dx {
		bG = bE
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -515396075520
	bF = 0
	hK = 16
	fv = *(*int64)(unsafe.Add(a, uint32(c+hK)))
	*(*int64)(unsafe.Add(a, uint32(v+hK))) = fv
	if uint64(fv) < 18446743571198377984 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(fv)&-1048576)))
	if h == 0 {
		goto j
	}
	hL = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if hL != v {
		goto ac
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(bF) < uint32(a5) {
		goto c6
	}
	pF = *(*int32)(unsafe.Add(a, uint32(h)+196))
	hN = pF + a5
	if uint32(hN) < uint32(bF) {
		goto ac
	}
	dy = 1
	dz = hN
c7:
	if uint32(bF) < uint32(a5) {
		goto c8
	}
	dA = a5
c9:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = dA
	if uint32(dy) < uint32(dz) {
		goto da
	}
	hO = dy
db:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = hO - dA
dc:
	*(*int64)(unsafe.Add(a, uint32(v+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(v+24))) = base.I64_extend_i32_u(l2)
	hP = v + 16
	if 49 <= uint32(l2) {
		goto dd
	}
	ia = v + 48
	*(*int64)(unsafe.Add(a, uint32(hP)+24)) = base.I64_extend_i32_u(ia)
	if bD == 0 {
		goto aP
	}
	base.MemoryFill(m, ia, int32(0), bD)
aP:
	bG = v
ab:
	p4 = *(*int32)(unsafe.Add(a, uint32(c)))
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p5
	p6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+796))
	if p7 == 0 {
		d = bG
		goto a
	}
	dF = c + 12
	ib = 0
	p8 = m.G0
	U = p8 - 16
	m.G0 = U
	p9 = *(*int32)(unsafe.Add(a, uint32(dF)))
	ic = *(*int32)(unsafe.Add(a, uint32(p9)+88))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+248))
	*(*int32)(unsafe.Add(a, uint32(ic)+248)) = ib
	if id == ib {
		goto aQ
	}
	bH = *(*int32)(unsafe.Add(a, uint32(dF)))
	qa = *(*int32)(unsafe.Add(a, uint32(bH)+1100))
	if 1 < qa {
		goto aQ
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bH)+160))
	*(*int32)(unsafe.Add(a, uint32(bH)+160)) = dG + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(aQ)+84))
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+1304)))
	if qb != 0 {
		dI = dG
		goto aR
	}
	qc = *(*int32)(unsafe.Add(a, uint32(aQ)+1100))
	if qc == 4 {
		dI = dG
		goto aR
	}
	ie = 1
	*(*uint8)(unsafe.Add(a, uint32(dH)+1304)) = uint8(ie)
	ig = 12
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aQ + ig
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = id
	qd = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = U + 4
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = qd
	qe = *(*int32)(unsafe.Add(a, uint32(aQ)+88))
	m.StepsLeft = b - 1
	Fn5501(m, qe, aQ, U+ig)
	a = m.M
	b = m.StepsLeft
	qf = *(*int32)(unsafe.Add(a, uint32(U)+4))
	qg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qg
	qh = 0
	*(*uint8)(unsafe.Add(a, uint32(dH)+1304)) = uint8(qh)
	qi = *(*int32)(unsafe.Add(a, uint32(bH)+160))
	dI = qi - ie
aR:
	*(*int32)(unsafe.Add(a, uint32(bH)+160)) = dI
aQ:
	m.G0 = U + 16
	d = bG
	goto a
bk:
	if 1073741824 <= uint32(l2) {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	by = l2 << 1
	if 48 < uint32(l2) {
		di = 11
		goto aS
	}
	g1 = 1
	if uint32(by) <= uint32(g1) {
		goto df
	}
	dh = by
dg:
	g2 = (0-dh)&7 + dh
	if 103 < uint32(g2) {
		di = 27
		goto aS
	}
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g2)>>3))+uint32(_consts[21]))))
	di = oP + 2
aS:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	g3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g3
	oQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = oQ
	bz = 0
	oR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	g4 = Fn5881(m, l0, 25493840, oR, g3, 4, bz)
	a = m.M
	b = m.StepsLeft
	g5 = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g4
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g6
	if g4 == bz {
		goto dh
	}
	dj = 0
	m.StepsLeft = b - 1
	u = Fn1633(m, l0, di&255, dj, c+24, dj)
	a = m.M
	b = m.StepsLeft
	oS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	oT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oT
	if u == dj {
		bB = bz
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -515396075520
	bA = 0
	g7 = 16
	fu = *(*int64)(unsafe.Add(a, uint32(c+g7)))
	*(*int64)(unsafe.Add(a, uint32(u+g7))) = fu
	if uint64(fu) < 18446743571198377984 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(fu)&-1048576)))
	if g == 0 {
		goto k
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if g8 != u {
		goto ae
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(bA) < uint32(a3) {
		goto di
	}
	oV = *(*int32)(unsafe.Add(a, uint32(g)+196))
	ha = oV + a3
	if uint32(ha) < uint32(bA) {
		goto ae
	}
	dk = 1
	dl = ha
dj:
	if uint32(bA) < uint32(a3) {
		goto dk
	}
	dm = a3
dl:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = dm
	if uint32(dk) < uint32(dl) {
		goto dm
	}
	hb = dk
dn:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = hb - dm
do:
	*(*int64)(unsafe.Add(a, uint32(u+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(u+24))) = base.I64_extend_i32_u(l2)
	hc = u + 16
	if 49 <= uint32(l2) {
		goto dp
	}
	hx = u + 48
	*(*int64)(unsafe.Add(a, uint32(hc)+24)) = base.I64_extend_i32_u(hx)
	if by == 0 {
		goto aT
	}
	base.MemoryFill(m, hx, int32(0), by)
aT:
	bB = u
ad:
	pk = *(*int32)(unsafe.Add(a, uint32(c)))
	pl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pl
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+796))
	if pn == 0 {
		d = bB
		goto a
	}
	dr = c + 12
	hy = 0
	po = m.G0
	T = po - 16
	m.G0 = T
	pp = *(*int32)(unsafe.Add(a, uint32(dr)))
	hz = *(*int32)(unsafe.Add(a, uint32(pp)+88))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+248))
	*(*int32)(unsafe.Add(a, uint32(hz)+248)) = hy
	if hA == hy {
		goto aU
	}
	bC = *(*int32)(unsafe.Add(a, uint32(dr)))
	pq = *(*int32)(unsafe.Add(a, uint32(bC)+1100))
	if 1 < pq {
		goto aU
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bC)+160))
	*(*int32)(unsafe.Add(a, uint32(bC)+160)) = ds + 1
	aP = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(aP)+84))
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+1304)))
	if pr != 0 {
		du = ds
		goto aV
	}
	ps = *(*int32)(unsafe.Add(a, uint32(aP)+1100))
	if ps == 4 {
		du = ds
		goto aV
	}
	hB = 1
	*(*uint8)(unsafe.Add(a, uint32(dt)+1304)) = uint8(hB)
	hC = 12
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aP + hC
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = hA
	pt = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = T + 4
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = pt
	pu = *(*int32)(unsafe.Add(a, uint32(aP)+88))
	m.StepsLeft = b - 1
	Fn5501(m, pu, aP, T+hC)
	a = m.M
	b = m.StepsLeft
	pv = *(*int32)(unsafe.Add(a, uint32(T)+4))
	pw = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(pv))) = pw
	px = 0
	*(*uint8)(unsafe.Add(a, uint32(dt)+1304)) = uint8(px)
	py = *(*int32)(unsafe.Add(a, uint32(bC)+160))
	du = py - hB
aV:
	*(*int32)(unsafe.Add(a, uint32(bC)+160)) = du
aU:
	m.G0 = T + 16
	d = bB
	goto a
bj:
	if l2 < 0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	if uint32(l2) <= 96 {
		goto dr
	}
	gn = 11
ds:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	gp = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gp
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n6
	bu = 0
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	gq = Fn5881(m, l0, 25493816, n7, gp, 4, bu)
	a = m.M
	b = m.StepsLeft
	gr = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gr
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gq
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gs
	if gq == bu {
		goto dt
	}
	c6 = 0
	m.StepsLeft = b - 1
	t = Fn1633(m, l0, gn&255, c6, c+24, c6)
	a = m.M
	b = m.StepsLeft
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(n8))) = n9
	if t == c6 {
		bw = bu
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -515396075520
	bv = 0
	gt = 16
	ft = *(*int64)(unsafe.Add(a, uint32(c+gt)))
	*(*int64)(unsafe.Add(a, uint32(t+gt))) = ft
	if uint64(ft) < 18446743571198377984 {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ft)&-1048576)))
	if f == 0 {
		goto l
	}
	gu = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if gu != t {
		goto ag
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(bv) < uint32(a1) {
		goto du
	}
	ob = *(*int32)(unsafe.Add(a, uint32(f)+196))
	gw = ob + a1
	if uint32(gw) < uint32(bv) {
		goto ag
	}
	c7 = 1
	c8 = gw
dv:
	if uint32(bv) < uint32(a1) {
		goto dw
	}
	c9 = a1
dx:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = c9
	if uint32(c7) < uint32(c8) {
		goto dy
	}
	gx = c7
dz:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = gx - c9
dA:
	*(*int64)(unsafe.Add(a, uint32(t+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(t+24))) = base.I64_extend_i32_u(l2)
	gy = t + 16
	if 97 <= uint32(l2) {
		goto dB
	}
	gU = t + 48
	*(*int64)(unsafe.Add(a, uint32(gy)+24)) = base.I64_extend_i32_u(gU)
	if l2 == 0 {
		goto aW
	}
	base.MemoryFill(m, gU, int32(0), l2)
aW:
	bw = t
af:
	oA = *(*int32)(unsafe.Add(a, uint32(c)))
	oB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oB
	oC = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+796))
	if oD == 0 {
		d = bw
		goto a
	}
	dd = c + 12
	gV = 0
	oE = m.G0
	S = oE - 16
	m.G0 = S
	oF = *(*int32)(unsafe.Add(a, uint32(dd)))
	gW = *(*int32)(unsafe.Add(a, uint32(oF)+88))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+248))
	*(*int32)(unsafe.Add(a, uint32(gW)+248)) = gV
	if gX == gV {
		goto aX
	}
	bx = *(*int32)(unsafe.Add(a, uint32(dd)))
	oG = *(*int32)(unsafe.Add(a, uint32(bx)+1100))
	if 1 < oG {
		goto aX
	}
	de = *(*int32)(unsafe.Add(a, uint32(bx)+160))
	*(*int32)(unsafe.Add(a, uint32(bx)+160)) = de + 1
	aO = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(aO)+84))
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(df)+1304)))
	if oH != 0 {
		dg = de
		goto aY
	}
	oI = *(*int32)(unsafe.Add(a, uint32(aO)+1100))
	if oI == 4 {
		dg = de
		goto aY
	}
	gY = 1
	*(*uint8)(unsafe.Add(a, uint32(df)+1304)) = uint8(gY)
	gZ = 12
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aO + gZ
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = gX
	oJ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = S + 4
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	m.StepsLeft = b - 1
	Fn5501(m, oK, aO, S+gZ)
	a = m.M
	b = m.StepsLeft
	oL = *(*int32)(unsafe.Add(a, uint32(S)+4))
	oM = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oM
	oN = 0
	*(*uint8)(unsafe.Add(a, uint32(df)+1304)) = uint8(oN)
	oO = *(*int32)(unsafe.Add(a, uint32(bx)+160))
	dg = oO - gY
aY:
	*(*int32)(unsafe.Add(a, uint32(bx)+160)) = dg
aX:
	m.G0 = S + 16
	d = bw
	goto a
bi:
	if l2 < 0 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	if uint32(l2) <= 96 {
		goto dD
	}
	fJ = 11
dE:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	fK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fK
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = nm
	bq = 0
	nn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	fL = Fn5881(m, l0, 25493792, nn, fK, 4, bq)
	a = m.M
	b = m.StepsLeft
	fM = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fM
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fL
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fN
	if fL == bq {
		goto dF
	}
	cU = 0
	m.StepsLeft = b - 1
	s = Fn1633(m, l0, fJ&255, cU, c+24, cU)
	a = m.M
	b = m.StepsLeft
	no = *(*int32)(unsafe.Add(a, uint32(c)+16))
	np = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(no))) = np
	if s == cU {
		bs = bq
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -515396075520
	br = 0
	fO = 16
	fs = *(*int64)(unsafe.Add(a, uint32(c+fO)))
	*(*int64)(unsafe.Add(a, uint32(s+fO))) = fs
	if uint64(fs) < 18446743571198377984 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(fs)&-1048576)))
	if e == 0 {
		goto m
	}
	fP = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if fP != s {
		goto ai
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(br) < uint32(aZ) {
		goto dG
	}
	nr = *(*int32)(unsafe.Add(a, uint32(e)+196))
	fR = nr + aZ
	if uint32(fR) < uint32(br) {
		goto ai
	}
	cV = 1
	cW = fR
dH:
	if uint32(br) < uint32(aZ) {
		goto dI
	}
	cX = aZ
dJ:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = cX
	if uint32(cV) < uint32(cW) {
		goto dK
	}
	fS = cV
dL:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = fS - cX
dM:
	*(*int64)(unsafe.Add(a, uint32(s+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(s+24))) = base.I64_extend_i32_u(l2)
	fT = s + 16
	if 97 <= uint32(l2) {
		goto dN
	}
	gf = s + 48
	*(*int64)(unsafe.Add(a, uint32(fT)+24)) = base.I64_extend_i32_u(gf)
	if l2 == 0 {
		goto aZ
	}
	base.MemoryFill(m, gf, int32(0), l2)
aZ:
	bs = s
ah:
	nQ = *(*int32)(unsafe.Add(a, uint32(c)))
	nR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nR
	nS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+796))
	if nT == 0 {
		d = bs
		goto a
	}
	c1 = c + 12
	gg = 0
	nU = m.G0
	R = nU - 16
	m.G0 = R
	nV = *(*int32)(unsafe.Add(a, uint32(c1)))
	gh = *(*int32)(unsafe.Add(a, uint32(nV)+88))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+248))
	*(*int32)(unsafe.Add(a, uint32(gh)+248)) = gg
	if gi == gg {
		goto a0
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c1)))
	nW = *(*int32)(unsafe.Add(a, uint32(bt)+1100))
	if 1 < nW {
		goto a0
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bt)+160))
	*(*int32)(unsafe.Add(a, uint32(bt)+160)) = c2 + 1
	aN = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+1304)))
	if nX != 0 {
		c4 = c2
		goto a1
	}
	nY = *(*int32)(unsafe.Add(a, uint32(aN)+1100))
	if nY == 4 {
		c4 = c2
		goto a1
	}
	gj = 1
	*(*uint8)(unsafe.Add(a, uint32(c3)+1304)) = uint8(gj)
	gk = 12
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aN + gk
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = gi
	nZ = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = R + 4
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = nZ
	n0 = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	m.StepsLeft = b - 1
	Fn5501(m, n0, aN, R+gk)
	a = m.M
	b = m.StepsLeft
	n1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	n2 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n2
	n3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c3)+1304)) = uint8(n3)
	n4 = *(*int32)(unsafe.Add(a, uint32(bt)+160))
	c4 = n4 - gj
a1:
	*(*int32)(unsafe.Add(a, uint32(bt)+160)) = c4
a0:
	m.G0 = R + 16
	d = bs
	goto a
be:
	fF = 25494080
	goto bf
bg:
	fG = 25493792
	goto bh
dC:
	fH = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, fH, 1)
	a = m.M
	b = m.StepsLeft
	d = fH
	goto a
dD:
	fI = 1
	if uint32(l2) <= uint32(fI) {
		goto dO
	}
	cT = l2
dP:
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32((0-cT)&7+cT)>>3))+uint32(_consts[21]))))
	fJ = nl + 2
	goto dE
dO:
	cT = fI
	goto dP
dF:
	*(*int32)(unsafe.Add(a, uint32(fM))) = fN
	bs = bq
	goto ah
dQ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto dM
ai:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if ns != 1 {
		goto m
	}
	nt = *(*int32)(unsafe.Add(a, uint32(s&-1048576)))
	if nt != 0 {
		goto m
	}
	if fP != 0 {
		goto dR
	}
dS:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = br
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = s
	nv = *(*int32)(unsafe.Add(a, uint32(e)+172))
	nw = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(nv) < uint32(nw) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto m
dG:
	fQ = 1
	if uint32(fQ) < uint32(aZ) {
		goto ai
	}
	nq = *(*int32)(unsafe.Add(a, uint32(e)+196))
	cV = fQ
	cW = nq + aZ
	goto dH
dI:
	cX = br
	goto dJ
dK:
	fS = cW
	goto dL
dR:
	m.StepsLeft = b - 1
	nu = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if nu == 0 {
		goto dQ
	}
	goto dS
dN:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	fU = 7
	fV = -8
	fW = (l2 + fU) & fV
	fX = 0
	nx = m.G0
	ci = nx - 16
	m.G0 = ci
	cj = s & -1048576
	fY = *(*int32)(unsafe.Add(a, uint32(cj)))
	ad = (fW + fU) & fV
	if base.B2i32(fY == fX)|base.B2i32(1024 < uint32(ad)) == fX {
		goto dT
	}
	cY = fY
dU:
	if cY == 0 {
		f4 = cj + 32
		goto dV
	}
	nC = *(*int32)(unsafe.Add(a, uint32(s-8)))
	f4 = nC & -4
dV:
	nD = *(*int32)(unsafe.Add(a, uint32(f4)))
	m.StepsLeft = b - 1
	f5 = Fn1063(m, ad, 1)
	a = m.M
	b = m.StepsLeft
	if f5 == 0 {
		goto dW
	}
	a0 = f5
	f7 = cY
dX:
	if f7 == 0 {
		ae = a0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = a0
	f8 = ci + 12
	m.StepsLeft = b - 1
	nF = Fn3682(m, E+40, f8, f8)
	a = m.M
	b = m.StepsLeft
	if nF != 0 {
		goto dY
	}
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
	ae = 0
n:
	m.G0 = ci + 16
	if ae == 0 {
		goto dZ
	}
	ga = s & -1048576
	nI = *(*int32)(unsafe.Add(a, uint32(ga)))
	if nI != 0 {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(ga)+32))
	nJ = 48
	nK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)+48))))
	nL = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(af)+48)), base.Ui32(fW)))
	nM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)+48))))
	nN = *(*int32)(unsafe.Add(a, uint32(af)+60))
	if uint32(nM) < uint32(nN) {
		goto F
	}
	gb = *(*int32)(unsafe.Add(a, uint32(af)))
	gc = af + 60
	nO = *(*int32)(unsafe.Add(a, uint32(gb)+968))
	if nO != 0 {
		goto F
	}
	gd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af+48)))))
	nP = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	if ge == -1 {
		goto d0
	}
	c0 = ge
d1:
	if uint32(gd) < uint32(c0) {
		goto F
	}
	m.StepsLeft = b - 1
	Fn3485(m, gb+832, af, 5, gd, c0)
	a = m.M
	b = m.StepsLeft
F:
	*(*int64)(unsafe.Add(a, uint32(fT)+24)) = base.I64_extend_i32_u(ae)
	goto aZ
dT:
	fZ = *(*int32)(unsafe.Add(a, uint32(E)))
	f0 = fZ + ad
	ny = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(ny) < uint32(f0) {
		goto d2
	}
	ck = fZ
	f3 = f0
d3:
	*(*int32)(unsafe.Add(a, uint32(E))) = f3
	if ad == 0 {
		ae = ck
		goto n
	}
	base.MemoryFill(m, ck, int32(0), ad)
	ae = ck
	goto n
a2:
	nB = *(*int32)(unsafe.Add(a, uint32(cj)))
	cY = nB
	goto dU
d2:
	m.StepsLeft = b - 1
	nz = Fn3680(m, E)
	a = m.M
	b = m.StepsLeft
	if nz != 99 {
		goto a2
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(E)))
	f2 = f1 + ad
	nA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(nA) < uint32(f2) {
		goto a2
	}
	ck = f1
	f3 = f2
	goto d3
dW:
	cZ = 0
	m.StepsLeft = b - 1
	f6 = Fn3834(m, nD, 1, ad, cZ)
	a = m.M
	b = m.StepsLeft
	if f6 == cZ {
		ae = cZ
		goto n
	}
	nE = *(*int32)(unsafe.Add(a, uint32(cj)))
	a0 = f6
	f7 = nE
	goto dX
dY:
	nG = *(*int32)(unsafe.Add(a, uint32(E)+64))
	f9 = nG + ad
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = f9
	nH = *(*int32)(unsafe.Add(a, uint32(E)+148))
	if uint32(f9) <= uint32(nH<<3) {
		ae = a0
		goto n
	}
	m.StepsLeft = b - 1
	Fn3683(m, E)
	a = m.M
	b = m.StepsLeft
	ae = a0
	goto n
dZ:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bs = bq
	goto ah
d0:
	c0 = nP
	goto d1
dq:
	gl = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, gl, 1)
	a = m.M
	b = m.StepsLeft
	d = gl
	goto a
dr:
	gm = 1
	if uint32(l2) <= uint32(gm) {
		goto d4
	}
	c5 = l2
d5:
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32((0-c5)&7+c5)>>3))+uint32(_consts[21]))))
	gn = n5 + 2
	goto ds
d4:
	c5 = gm
	goto d5
dt:
	*(*int32)(unsafe.Add(a, uint32(gr))) = gs
	bw = bu
	goto af
d6:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto dA
ag:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if oc != 1 {
		goto l
	}
	od = *(*int32)(unsafe.Add(a, uint32(t&-1048576)))
	if od != 0 {
		goto l
	}
	if gu != 0 {
		goto d7
	}
d8:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = bv
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = t
	of = *(*int32)(unsafe.Add(a, uint32(f)+172))
	og = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(of) < uint32(og) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto l
du:
	gv = 1
	if uint32(gv) < uint32(a1) {
		goto ag
	}
	oa = *(*int32)(unsafe.Add(a, uint32(f)+196))
	c7 = gv
	c8 = oa + a1
	goto dv
dw:
	c9 = bv
	goto dx
dy:
	gx = c8
	goto dz
d7:
	m.StepsLeft = b - 1
	oe = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if oe == 0 {
		goto d6
	}
	goto d8
dB:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	gz = 7
	gA = -8
	gB = (l2 + gz) & gA
	gC = 0
	oh = m.G0
	cl = oh - 16
	m.G0 = cl
	cm = t & -1048576
	gD = *(*int32)(unsafe.Add(a, uint32(cm)))
	ag = (gB + gz) & gA
	if base.B2i32(gD == gC)|base.B2i32(1024 < uint32(ag)) == gC {
		goto d9
	}
	da = gD
ea:
	if da == 0 {
		gJ = cm + 32
		goto eb
	}
	om = *(*int32)(unsafe.Add(a, uint32(t-8)))
	gJ = om & -4
eb:
	on = *(*int32)(unsafe.Add(a, uint32(gJ)))
	m.StepsLeft = b - 1
	gK = Fn1063(m, ag, 1)
	a = m.M
	b = m.StepsLeft
	if gK == 0 {
		goto ec
	}
	a2 = gK
	gM = da
ed:
	if gM == 0 {
		ah = a2
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = a2
	gN = cl + 12
	m.StepsLeft = b - 1
	op = Fn3682(m, F+40, gN, gN)
	a = m.M
	b = m.StepsLeft
	if op != 0 {
		goto ee
	}
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
	ah = 0
o:
	m.G0 = cl + 16
	if ah == 0 {
		goto ef
	}
	gP = t & -1048576
	os = *(*int32)(unsafe.Add(a, uint32(gP)))
	if os != 0 {
		goto G
	}
	ai = *(*int32)(unsafe.Add(a, uint32(gP)+32))
	ot = 48
	ou = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)+48))))
	ov = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ai)+48)), base.Ui32(gB)))
	ow = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)+48))))
	ox = *(*int32)(unsafe.Add(a, uint32(ai)+60))
	if uint32(ow) < uint32(ox) {
		goto G
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	gR = ai + 60
	oy = *(*int32)(unsafe.Add(a, uint32(gQ)+968))
	if oy != 0 {
		goto G
	}
	gS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai+48)))))
	oz = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gR)+8))
	if gT == -1 {
		goto eg
	}
	dc = gT
eh:
	if uint32(gS) < uint32(dc) {
		goto G
	}
	m.StepsLeft = b - 1
	Fn3485(m, gQ+832, ai, 5, gS, dc)
	a = m.M
	b = m.StepsLeft
G:
	*(*int64)(unsafe.Add(a, uint32(gy)+24)) = base.I64_extend_i32_u(ah)
	goto aW
d9:
	gE = *(*int32)(unsafe.Add(a, uint32(F)))
	gF = gE + ag
	oi = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if uint32(oi) < uint32(gF) {
		goto ei
	}
	cn = gE
	gI = gF
ej:
	*(*int32)(unsafe.Add(a, uint32(F))) = gI
	if ag == 0 {
		ah = cn
		goto o
	}
	base.MemoryFill(m, cn, int32(0), ag)
	ah = cn
	goto o
a3:
	ol = *(*int32)(unsafe.Add(a, uint32(cm)))
	da = ol
	goto ea
ei:
	m.StepsLeft = b - 1
	oj = Fn3680(m, F)
	a = m.M
	b = m.StepsLeft
	if oj != 99 {
		goto a3
	}
	gG = *(*int32)(unsafe.Add(a, uint32(F)))
	gH = gG + ag
	ok = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if uint32(ok) < uint32(gH) {
		goto a3
	}
	cn = gG
	gI = gH
	goto ej
ec:
	db = 0
	m.StepsLeft = b - 1
	gL = Fn3834(m, on, 1, ag, db)
	a = m.M
	b = m.StepsLeft
	if gL == db {
		ah = db
		goto o
	}
	oo = *(*int32)(unsafe.Add(a, uint32(cm)))
	a2 = gL
	gM = oo
	goto ed
ee:
	oq = *(*int32)(unsafe.Add(a, uint32(F)+64))
	gO = oq + ag
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = gO
	or = *(*int32)(unsafe.Add(a, uint32(F)+148))
	if uint32(gO) <= uint32(or<<3) {
		ah = a2
		goto o
	}
	m.StepsLeft = b - 1
	Fn3683(m, F)
	a = m.M
	b = m.StepsLeft
	ah = a2
	goto o
ef:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bw = bu
	goto af
eg:
	dc = oz
	goto eh
de:
	g0 = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, g0, 1)
	a = m.M
	b = m.StepsLeft
	d = g0
	goto a
df:
	dh = g1
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(g5))) = g6
	bB = bz
	goto ad
ek:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto do
ae:
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if oW != 1 {
		goto k
	}
	oX = *(*int32)(unsafe.Add(a, uint32(u&-1048576)))
	if oX != 0 {
		goto k
	}
	if g8 != 0 {
		goto el
	}
em:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = bA
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = u
	oZ = *(*int32)(unsafe.Add(a, uint32(g)+172))
	o0 = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(oZ) < uint32(o0) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto k
di:
	g9 = 1
	if uint32(g9) < uint32(a3) {
		goto ae
	}
	oU = *(*int32)(unsafe.Add(a, uint32(g)+196))
	dk = g9
	dl = oU + a3
	goto dj
dk:
	dm = bA
	goto dl
dm:
	hb = dl
	goto dn
el:
	m.StepsLeft = b - 1
	oY = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if oY == 0 {
		goto ek
	}
	goto em
dp:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	hd = 7
	he = -8
	dn = (by + hd) & he
	hf = 0
	o1 = m.G0
	co = o1 - 16
	m.G0 = co
	cp = u & -1048576
	hg = *(*int32)(unsafe.Add(a, uint32(cp)))
	aj = (dn + hd) & he
	if base.B2i32(hg == hf)|base.B2i32(1024 < uint32(aj)) == hf {
		goto en
	}
	do = hg
eo:
	if do == 0 {
		hm = cp + 32
		goto ep
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(u-8)))
	hm = o6 & -4
ep:
	o7 = *(*int32)(unsafe.Add(a, uint32(hm)))
	m.StepsLeft = b - 1
	hn = Fn1063(m, aj, 1)
	a = m.M
	b = m.StepsLeft
	if hn == 0 {
		goto eq
	}
	a4 = hn
	hp = do
er:
	if hp == 0 {
		ak = a4
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = a4
	hq = co + 12
	m.StepsLeft = b - 1
	o9 = Fn3682(m, G+40, hq, hq)
	a = m.M
	b = m.StepsLeft
	if o9 != 0 {
		goto es
	}
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	ak = 0
p:
	m.G0 = co + 16
	if ak == 0 {
		goto et
	}
	if dn == 0 {
		goto z
	}
	hs = u & -1048576
	pc = *(*int32)(unsafe.Add(a, uint32(hs)))
	if pc != 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(hs)+32))
	pd = 48
	pe = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)+48))))
	pf = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(al)+48)), base.Ui32(dn)))
	pg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)+48))))
	ph = *(*int32)(unsafe.Add(a, uint32(al)+60))
	if uint32(pg) < uint32(ph) {
		goto z
	}
	ht = *(*int32)(unsafe.Add(a, uint32(al)))
	hu = al + 60
	pi = *(*int32)(unsafe.Add(a, uint32(ht)+968))
	if pi != 0 {
		goto z
	}
	hv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+48)))))
	pj = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hu)+8))
	if hw == -1 {
		goto eu
	}
	dq = hw
ev:
	if uint32(hv) < uint32(dq) {
		goto z
	}
	m.StepsLeft = b - 1
	Fn3485(m, ht+832, al, 5, hv, dq)
	a = m.M
	b = m.StepsLeft
z:
	*(*int64)(unsafe.Add(a, uint32(hc)+24)) = base.I64_extend_i32_u(ak)
	goto aT
en:
	hh = *(*int32)(unsafe.Add(a, uint32(G)))
	hi = hh + aj
	o2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if uint32(o2) < uint32(hi) {
		goto ew
	}
	cq = hh
	hl = hi
ex:
	*(*int32)(unsafe.Add(a, uint32(G))) = hl
	if aj == 0 {
		ak = cq
		goto p
	}
	base.MemoryFill(m, cq, int32(0), aj)
	ak = cq
	goto p
a4:
	o5 = *(*int32)(unsafe.Add(a, uint32(cp)))
	do = o5
	goto eo
ew:
	m.StepsLeft = b - 1
	o3 = Fn3680(m, G)
	a = m.M
	b = m.StepsLeft
	if o3 != 99 {
		goto a4
	}
	hj = *(*int32)(unsafe.Add(a, uint32(G)))
	hk = hj + aj
	o4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if uint32(o4) < uint32(hk) {
		goto a4
	}
	cq = hj
	hl = hk
	goto ex
eq:
	dp = 0
	m.StepsLeft = b - 1
	ho = Fn3834(m, o7, 1, aj, dp)
	a = m.M
	b = m.StepsLeft
	if ho == dp {
		ak = dp
		goto p
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(cp)))
	a4 = ho
	hp = o8
	goto er
es:
	pa = *(*int32)(unsafe.Add(a, uint32(G)+64))
	hr = pa + aj
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = hr
	pb = *(*int32)(unsafe.Add(a, uint32(G)+148))
	if uint32(hr) <= uint32(pb<<3) {
		ak = a4
		goto p
	}
	m.StepsLeft = b - 1
	Fn3683(m, G)
	a = m.M
	b = m.StepsLeft
	ak = a4
	goto p
et:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bB = bz
	goto ad
eu:
	dq = pj
	goto ev
c2:
	hD = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, hD, 1)
	a = m.M
	b = m.StepsLeft
	d = hD
	goto a
c3:
	dv = hE
	goto c4
c5:
	*(*int32)(unsafe.Add(a, uint32(hI))) = hJ
	bG = bE
	goto ab
ey:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto dc
ac:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if pG != 1 {
		goto j
	}
	pH = *(*int32)(unsafe.Add(a, uint32(v&-1048576)))
	if pH != 0 {
		goto j
	}
	if hL != 0 {
		goto ez
	}
eA:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = bF
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = v
	pJ = *(*int32)(unsafe.Add(a, uint32(h)+172))
	pK = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(pJ) < uint32(pK) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto j
c6:
	hM = 1
	if uint32(hM) < uint32(a5) {
		goto ac
	}
	pE = *(*int32)(unsafe.Add(a, uint32(h)+196))
	dy = hM
	dz = pE + a5
	goto c7
c8:
	dA = bF
	goto c9
da:
	hO = dz
	goto db
ez:
	m.StepsLeft = b - 1
	pI = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if pI == 0 {
		goto ey
	}
	goto eA
dd:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	hQ = 7
	hR = -8
	dB = (bD + hQ) & hR
	hS = 0
	pL = m.G0
	cr = pL - 16
	m.G0 = cr
	cs = v & -1048576
	hT = *(*int32)(unsafe.Add(a, uint32(cs)))
	am = (dB + hQ) & hR
	if base.B2i32(hT == hS)|base.B2i32(1024 < uint32(am)) == hS {
		goto eB
	}
	dC = hT
eC:
	if dC == 0 {
		hZ = cs + 32
		goto eD
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(v-8)))
	hZ = pQ & -4
eD:
	pR = *(*int32)(unsafe.Add(a, uint32(hZ)))
	m.StepsLeft = b - 1
	h0 = Fn1063(m, am, 1)
	a = m.M
	b = m.StepsLeft
	if h0 == 0 {
		goto eE
	}
	a6 = h0
	h2 = dC
eF:
	if h2 == 0 {
		an = a6
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = a6
	h3 = cr + 12
	m.StepsLeft = b - 1
	pT = Fn3682(m, H+40, h3, h3)
	a = m.M
	b = m.StepsLeft
	if pT != 0 {
		goto eG
	}
	m.StepsLeft = b - 1
	Fn1062(m, a6)
	a = m.M
	b = m.StepsLeft
	an = 0
q:
	m.G0 = cr + 16
	if an == 0 {
		goto eH
	}
	if dB == 0 {
		goto A
	}
	h5 = v & -1048576
	pW = *(*int32)(unsafe.Add(a, uint32(h5)))
	if pW != 0 {
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h5)+32))
	pX = 48
	pY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)+48))))
	pZ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ao)+48)), base.Ui32(dB)))
	p0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)+48))))
	p1 = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	if uint32(p0) < uint32(p1) {
		goto A
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	h7 = ao + 60
	p2 = *(*int32)(unsafe.Add(a, uint32(h6)+968))
	if p2 != 0 {
		goto A
	}
	h8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao+48)))))
	p3 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h7)+8))
	if h9 == -1 {
		goto eI
	}
	dE = h9
eJ:
	if uint32(h8) < uint32(dE) {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3485(m, h6+832, ao, 5, h8, dE)
	a = m.M
	b = m.StepsLeft
A:
	*(*int64)(unsafe.Add(a, uint32(hP)+24)) = base.I64_extend_i32_u(an)
	goto aP
eB:
	hU = *(*int32)(unsafe.Add(a, uint32(H)))
	hV = hU + am
	pM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if uint32(pM) < uint32(hV) {
		goto eK
	}
	ct = hU
	hY = hV
eL:
	*(*int32)(unsafe.Add(a, uint32(H))) = hY
	if am == 0 {
		an = ct
		goto q
	}
	base.MemoryFill(m, ct, int32(0), am)
	an = ct
	goto q
a5:
	pP = *(*int32)(unsafe.Add(a, uint32(cs)))
	dC = pP
	goto eC
eK:
	m.StepsLeft = b - 1
	pN = Fn3680(m, H)
	a = m.M
	b = m.StepsLeft
	if pN != 99 {
		goto a5
	}
	hW = *(*int32)(unsafe.Add(a, uint32(H)))
	hX = hW + am
	pO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if uint32(pO) < uint32(hX) {
		goto a5
	}
	ct = hW
	hY = hX
	goto eL
eE:
	dD = 0
	m.StepsLeft = b - 1
	h1 = Fn3834(m, pR, 1, am, dD)
	a = m.M
	b = m.StepsLeft
	if h1 == dD {
		an = dD
		goto q
	}
	pS = *(*int32)(unsafe.Add(a, uint32(cs)))
	a6 = h1
	h2 = pS
	goto eF
eG:
	pU = *(*int32)(unsafe.Add(a, uint32(H)+64))
	h4 = pU + am
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = h4
	pV = *(*int32)(unsafe.Add(a, uint32(H)+148))
	if uint32(h4) <= uint32(pV<<3) {
		an = a6
		goto q
	}
	m.StepsLeft = b - 1
	Fn3683(m, H)
	a = m.M
	b = m.StepsLeft
	an = a6
	goto q
eH:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bG = bE
	goto ab
eI:
	dE = p3
	goto eJ
cQ:
	ih = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, ih, 1)
	a = m.M
	b = m.StepsLeft
	d = ih
	goto a
cR:
	dJ = ii
	goto cS
cT:
	*(*int32)(unsafe.Add(a, uint32(im))) = in
	bL = bJ
	goto Z
eM:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto c0
aa:
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if qq != 1 {
		goto i
	}
	qr = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if qr != 0 {
		goto i
	}
	if ip != 0 {
		goto eN
	}
eO:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = bK
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = w
	qt = *(*int32)(unsafe.Add(a, uint32(i)+172))
	qu = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(qt) < uint32(qu) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
	goto i
cU:
	iq = 1
	if uint32(iq) < uint32(a7) {
		goto aa
	}
	qo = *(*int32)(unsafe.Add(a, uint32(i)+196))
	dM = iq
	dN = qo + a7
	goto cV
cW:
	dO = bK
	goto cX
cY:
	is = dN
	goto cZ
eN:
	m.StepsLeft = b - 1
	qs = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if qs == 0 {
		goto eM
	}
	goto eO
c1:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	iu = 7
	iv = -8
	dP = (bI + iu) & iv
	iw = 0
	qv = m.G0
	cu = qv - 16
	m.G0 = cu
	cv = w & -1048576
	ix = *(*int32)(unsafe.Add(a, uint32(cv)))
	ap = (dP + iu) & iv
	if base.B2i32(ix == iw)|base.B2i32(1024 < uint32(ap)) == iw {
		goto eP
	}
	dQ = ix
eQ:
	if dQ == 0 {
		iD = cv + 32
		goto eR
	}
	qA = *(*int32)(unsafe.Add(a, uint32(w-8)))
	iD = qA & -4
eR:
	qB = *(*int32)(unsafe.Add(a, uint32(iD)))
	m.StepsLeft = b - 1
	iE = Fn1063(m, ap, 1)
	a = m.M
	b = m.StepsLeft
	if iE == 0 {
		goto eS
	}
	a8 = iE
	iG = dQ
eT:
	if iG == 0 {
		aq = a8
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = a8
	iH = cu + 12
	m.StepsLeft = b - 1
	qD = Fn3682(m, I+40, iH, iH)
	a = m.M
	b = m.StepsLeft
	if qD != 0 {
		goto eU
	}
	m.StepsLeft = b - 1
	Fn1062(m, a8)
	a = m.M
	b = m.StepsLeft
	aq = 0
r:
	m.G0 = cu + 16
	if aq == 0 {
		goto eV
	}
	if dP == 0 {
		goto B
	}
	iJ = w & -1048576
	qG = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if qG != 0 {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, uint32(iJ)+32))
	qH = 48
	qI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)+48))))
	qJ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ar)+48)), base.Ui32(dP)))
	qK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)+48))))
	qL = *(*int32)(unsafe.Add(a, uint32(ar)+60))
	if uint32(qK) < uint32(qL) {
		goto B
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ar)))
	iL = ar + 60
	qM = *(*int32)(unsafe.Add(a, uint32(iK)+968))
	if qM != 0 {
		goto B
	}
	iM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar+48)))))
	qN = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iL)+8))
	if iN == -1 {
		goto eW
	}
	dS = iN
eX:
	if uint32(iM) < uint32(dS) {
		goto B
	}
	m.StepsLeft = b - 1
	Fn3485(m, iK+832, ar, 5, iM, dS)
	a = m.M
	b = m.StepsLeft
B:
	*(*int64)(unsafe.Add(a, uint32(it)+24)) = base.I64_extend_i32_u(aq)
	goto aL
eP:
	iy = *(*int32)(unsafe.Add(a, uint32(I)))
	iz = iy + ap
	qw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if uint32(qw) < uint32(iz) {
		goto eY
	}
	cw = iy
	iC = iz
eZ:
	*(*int32)(unsafe.Add(a, uint32(I))) = iC
	if ap == 0 {
		aq = cw
		goto r
	}
	base.MemoryFill(m, cw, int32(0), ap)
	aq = cw
	goto r
a6:
	qz = *(*int32)(unsafe.Add(a, uint32(cv)))
	dQ = qz
	goto eQ
eY:
	m.StepsLeft = b - 1
	qx = Fn3680(m, I)
	a = m.M
	b = m.StepsLeft
	if qx != 99 {
		goto a6
	}
	iA = *(*int32)(unsafe.Add(a, uint32(I)))
	iB = iA + ap
	qy = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if uint32(qy) < uint32(iB) {
		goto a6
	}
	cw = iA
	iC = iB
	goto eZ
eS:
	dR = 0
	m.StepsLeft = b - 1
	iF = Fn3834(m, qB, 1, ap, dR)
	a = m.M
	b = m.StepsLeft
	if iF == dR {
		aq = dR
		goto r
	}
	qC = *(*int32)(unsafe.Add(a, uint32(cv)))
	a8 = iF
	iG = qC
	goto eT
eU:
	qE = *(*int32)(unsafe.Add(a, uint32(I)+64))
	iI = qE + ap
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = iI
	qF = *(*int32)(unsafe.Add(a, uint32(I)+148))
	if uint32(iI) <= uint32(qF<<3) {
		aq = a8
		goto r
	}
	m.StepsLeft = b - 1
	Fn3683(m, I)
	a = m.M
	b = m.StepsLeft
	aq = a8
	goto r
eV:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bL = bJ
	goto Z
eW:
	dS = qN
	goto eX
cE:
	iU = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, iU, 1)
	a = m.M
	b = m.StepsLeft
	d = iU
	goto a
cF:
	dX = iV
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i0
	bQ = bO
	goto X
e0:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto cO
Y:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if ra != 1 {
		goto h
	}
	rb = *(*int32)(unsafe.Add(a, uint32(x&-1048576)))
	if rb != 0 {
		goto h
	}
	if i2 != 0 {
		goto e1
	}
e2:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = bP
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = x
	rd = *(*int32)(unsafe.Add(a, uint32(j)+172))
	re = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(rd) < uint32(re) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
	goto h
cI:
	i3 = 1
	if uint32(i3) < uint32(a9) {
		goto Y
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(j)+196))
	d0 = i3
	d1 = q8 + a9
	goto cJ
cK:
	d2 = bP
	goto cL
cM:
	i5 = d1
	goto cN
e1:
	m.StepsLeft = b - 1
	rc = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if rc == 0 {
		goto e0
	}
	goto e2
cP:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	i7 = 7
	i8 = -8
	d3 = (bN + i7) & i8
	i9 = 0
	rf = m.G0
	cx = rf - 16
	m.G0 = cx
	cy = x & -1048576
	ja = *(*int32)(unsafe.Add(a, uint32(cy)))
	as = (d3 + i7) & i8
	if base.B2i32(ja == i9)|base.B2i32(1024 < uint32(as)) == i9 {
		goto e3
	}
	d4 = ja
e4:
	if d4 == 0 {
		jg = cy + 32
		goto e5
	}
	rk = *(*int32)(unsafe.Add(a, uint32(x-8)))
	jg = rk & -4
e5:
	rl = *(*int32)(unsafe.Add(a, uint32(jg)))
	m.StepsLeft = b - 1
	jh = Fn1063(m, as, 1)
	a = m.M
	b = m.StepsLeft
	if jh == 0 {
		goto e6
	}
	ba = jh
	jj = d4
e7:
	if jj == 0 {
		at = ba
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = ba
	jk = cx + 12
	m.StepsLeft = b - 1
	rn = Fn3682(m, J+40, jk, jk)
	a = m.M
	b = m.StepsLeft
	if rn != 0 {
		goto e8
	}
	m.StepsLeft = b - 1
	Fn1062(m, ba)
	a = m.M
	b = m.StepsLeft
	at = 0
s:
	m.G0 = cx + 16
	if at == 0 {
		goto e9
	}
	if d3 == 0 {
		goto C
	}
	jm = x & -1048576
	rq = *(*int32)(unsafe.Add(a, uint32(jm)))
	if rq != 0 {
		goto C
	}
	au = *(*int32)(unsafe.Add(a, uint32(jm)+32))
	rr = 48
	rs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)+48))))
	rt = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(au)+48)), base.Ui32(d3)))
	ru = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)+48))))
	rv = *(*int32)(unsafe.Add(a, uint32(au)+60))
	if uint32(ru) < uint32(rv) {
		goto C
	}
	jn = *(*int32)(unsafe.Add(a, uint32(au)))
	jo = au + 60
	rw = *(*int32)(unsafe.Add(a, uint32(jn)+968))
	if rw != 0 {
		goto C
	}
	jp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au+48)))))
	rx = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jo)+8))
	if jq == -1 {
		goto fa
	}
	d6 = jq
fb:
	if uint32(jp) < uint32(d6) {
		goto C
	}
	m.StepsLeft = b - 1
	Fn3485(m, jn+832, au, 5, jp, d6)
	a = m.M
	b = m.StepsLeft
C:
	*(*int64)(unsafe.Add(a, uint32(i6)+24)) = base.I64_extend_i32_u(at)
	goto aH
e3:
	jb = *(*int32)(unsafe.Add(a, uint32(J)))
	jc = jb + as
	rg = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if uint32(rg) < uint32(jc) {
		goto fc
	}
	cz = jb
	jf = jc
fd:
	*(*int32)(unsafe.Add(a, uint32(J))) = jf
	if as == 0 {
		at = cz
		goto s
	}
	base.MemoryFill(m, cz, int32(0), as)
	at = cz
	goto s
a7:
	rj = *(*int32)(unsafe.Add(a, uint32(cy)))
	d4 = rj
	goto e4
fc:
	m.StepsLeft = b - 1
	rh = Fn3680(m, J)
	a = m.M
	b = m.StepsLeft
	if rh != 99 {
		goto a7
	}
	jd = *(*int32)(unsafe.Add(a, uint32(J)))
	je = jd + as
	ri = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if uint32(ri) < uint32(je) {
		goto a7
	}
	cz = jd
	jf = je
	goto fd
e6:
	d5 = 0
	m.StepsLeft = b - 1
	ji = Fn3834(m, rl, 1, as, d5)
	a = m.M
	b = m.StepsLeft
	if ji == d5 {
		at = d5
		goto s
	}
	rm = *(*int32)(unsafe.Add(a, uint32(cy)))
	ba = ji
	jj = rm
	goto e7
e8:
	ro = *(*int32)(unsafe.Add(a, uint32(J)+64))
	jl = ro + as
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = jl
	rp = *(*int32)(unsafe.Add(a, uint32(J)+148))
	if uint32(jl) <= uint32(rp<<3) {
		at = ba
		goto s
	}
	m.StepsLeft = b - 1
	Fn3683(m, J)
	a = m.M
	b = m.StepsLeft
	at = ba
	goto s
e9:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bQ = bO
	goto X
fa:
	d6 = rx
	goto fb
cs:
	jx = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, jx, 1)
	a = m.M
	b = m.StepsLeft
	d = jx
	goto a
ct:
	eb = jy
	goto cu
cv:
	*(*int32)(unsafe.Add(a, uint32(jC))) = jD
	bV = bT
	goto V
fe:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto cC
W:
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if rU != 1 {
		goto g
	}
	rV = *(*int32)(unsafe.Add(a, uint32(y&-1048576)))
	if rV != 0 {
		goto g
	}
	if jF != 0 {
		goto ff
	}
fg:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = bU
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = y
	rX = *(*int32)(unsafe.Add(a, uint32(k)+172))
	rY = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if uint32(rX) < uint32(rY) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 21)
	a = m.M
	b = m.StepsLeft
	goto g
cw:
	jG = 1
	if uint32(jG) < uint32(bb) {
		goto W
	}
	rS = *(*int32)(unsafe.Add(a, uint32(k)+196))
	ee = jG
	ef = rS + bb
	goto cx
cy:
	eg = bU
	goto cz
cA:
	jI = ef
	goto cB
ff:
	m.StepsLeft = b - 1
	rW = Fn1126(m, k+160, k+188)
	a = m.M
	b = m.StepsLeft
	if rW == 0 {
		goto fe
	}
	goto fg
cD:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	jK = 7
	jL = -8
	eh = (bS + jK) & jL
	jM = 0
	rZ = m.G0
	cA = rZ - 16
	m.G0 = cA
	cB = y & -1048576
	jN = *(*int32)(unsafe.Add(a, uint32(cB)))
	av = (eh + jK) & jL
	if base.B2i32(jN == jM)|base.B2i32(1024 < uint32(av)) == jM {
		goto fh
	}
	ei = jN
fi:
	if ei == 0 {
		jT = cB + 32
		goto fj
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(y-8)))
	jT = r4 & -4
fj:
	r5 = *(*int32)(unsafe.Add(a, uint32(jT)))
	m.StepsLeft = b - 1
	jU = Fn1063(m, av, 1)
	a = m.M
	b = m.StepsLeft
	if jU == 0 {
		goto fk
	}
	bc = jU
	jW = ei
fl:
	if jW == 0 {
		aw = bc
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = bc
	jX = cA + 12
	m.StepsLeft = b - 1
	r7 = Fn3682(m, K+40, jX, jX)
	a = m.M
	b = m.StepsLeft
	if r7 != 0 {
		goto fm
	}
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	aw = 0
t:
	m.G0 = cA + 16
	if aw == 0 {
		goto fn
	}
	if eh == 0 {
		goto D
	}
	jZ = y & -1048576
	sa = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if sa != 0 {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(jZ)+32))
	sb = 48
	sc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)+48))))
	sd = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ax)+48)), base.Ui32(eh)))
	se = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)+48))))
	sf = *(*int32)(unsafe.Add(a, uint32(ax)+60))
	if uint32(se) < uint32(sf) {
		goto D
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	j1 = ax + 60
	sg = *(*int32)(unsafe.Add(a, uint32(j0)+968))
	if sg != 0 {
		goto D
	}
	j2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax+48)))))
	sh = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j1)+8))
	if j3 == -1 {
		goto fo
	}
	ek = j3
fp:
	if uint32(j2) < uint32(ek) {
		goto D
	}
	m.StepsLeft = b - 1
	Fn3485(m, j0+832, ax, 5, j2, ek)
	a = m.M
	b = m.StepsLeft
D:
	*(*int64)(unsafe.Add(a, uint32(jJ)+24)) = base.I64_extend_i32_u(aw)
	goto aD
fh:
	jO = *(*int32)(unsafe.Add(a, uint32(K)))
	jP = jO + av
	r0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if uint32(r0) < uint32(jP) {
		goto fq
	}
	cC = jO
	jS = jP
fr:
	*(*int32)(unsafe.Add(a, uint32(K))) = jS
	if av == 0 {
		aw = cC
		goto t
	}
	base.MemoryFill(m, cC, int32(0), av)
	aw = cC
	goto t
a8:
	r3 = *(*int32)(unsafe.Add(a, uint32(cB)))
	ei = r3
	goto fi
fq:
	m.StepsLeft = b - 1
	r1 = Fn3680(m, K)
	a = m.M
	b = m.StepsLeft
	if r1 != 99 {
		goto a8
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(K)))
	jR = jQ + av
	r2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if uint32(r2) < uint32(jR) {
		goto a8
	}
	cC = jQ
	jS = jR
	goto fr
fk:
	ej = 0
	m.StepsLeft = b - 1
	jV = Fn3834(m, r5, 1, av, ej)
	a = m.M
	b = m.StepsLeft
	if jV == ej {
		aw = ej
		goto t
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	bc = jV
	jW = r6
	goto fl
fm:
	r8 = *(*int32)(unsafe.Add(a, uint32(K)+64))
	jY = r8 + av
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = jY
	r9 = *(*int32)(unsafe.Add(a, uint32(K)+148))
	if uint32(jY) <= uint32(r9<<3) {
		aw = bc
		goto t
	}
	m.StepsLeft = b - 1
	Fn3683(m, K)
	a = m.M
	b = m.StepsLeft
	aw = bc
	goto t
fn:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bV = bT
	goto V
fo:
	ek = sh
	goto fp
cg:
	ka = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, ka, 1)
	a = m.M
	b = m.StepsLeft
	d = ka
	goto a
ch:
	ep = kb
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(kf))) = kg
	bZ = bX
	goto T
fs:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto cq
U:
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if sE != 1 {
		goto f
	}
	sF = *(*int32)(unsafe.Add(a, uint32(z&-1048576)))
	if sF != 0 {
		goto f
	}
	if ki != 0 {
		goto ft
	}
fu:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = bY
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = z
	sH = *(*int32)(unsafe.Add(a, uint32(l)+172))
	sI = *(*int32)(unsafe.Add(a, uint32(l)+184))
	if uint32(sH) < uint32(sI) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, l, 21)
	a = m.M
	b = m.StepsLeft
	goto f
ck:
	kj = 1
	if uint32(kj) < uint32(be) {
		goto U
	}
	sC = *(*int32)(unsafe.Add(a, uint32(l)+196))
	es = kj
	et = sC + be
	goto cl
cm:
	eu = bY
	goto cn
co:
	kl = et
	goto cp
ft:
	m.StepsLeft = b - 1
	sG = Fn1126(m, l+160, l+188)
	a = m.M
	b = m.StepsLeft
	if sG == 0 {
		goto fs
	}
	goto fu
cr:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	kn = 0
	sJ = m.G0
	cD = sJ - 16
	m.G0 = cD
	cE = z & -1048576
	ko = *(*int32)(unsafe.Add(a, uint32(cE)))
	ay = (bd + 7) & -8
	if base.B2i32(ko == kn)|base.B2i32(1024 < uint32(ay)) == kn {
		goto fv
	}
	ev = ko
fw:
	if ev == 0 {
		ku = cE + 32
		goto fx
	}
	sO = *(*int32)(unsafe.Add(a, uint32(z-8)))
	ku = sO & -4
fx:
	sP = *(*int32)(unsafe.Add(a, uint32(ku)))
	m.StepsLeft = b - 1
	kv = Fn1063(m, ay, 1)
	a = m.M
	b = m.StepsLeft
	if kv == 0 {
		goto fy
	}
	bf = kv
	kx = ev
fz:
	if kx == 0 {
		az = bf
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = bf
	ky = cD + 12
	m.StepsLeft = b - 1
	sR = Fn3682(m, L+40, ky, ky)
	a = m.M
	b = m.StepsLeft
	if sR != 0 {
		goto fA
	}
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
	az = 0
u:
	m.G0 = cD + 16
	if az == 0 {
		goto fB
	}
	kA = z & -1048576
	sU = *(*int32)(unsafe.Add(a, uint32(kA)))
	if sU != 0 {
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(kA)+32))
	sV = 48
	sW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)+48))))
	sX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aA)+48)), base.Ui32(bd)))
	sY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)+48))))
	sZ = *(*int32)(unsafe.Add(a, uint32(aA)+60))
	if uint32(sY) < uint32(sZ) {
		goto H
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aA)))
	kC = aA + 60
	s0 = *(*int32)(unsafe.Add(a, uint32(kB)+968))
	if s0 != 0 {
		goto H
	}
	kD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA+48)))))
	s1 = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = *(*int32)(unsafe.Add(a, uint32(kC)+8))
	if kE == -1 {
		goto fC
	}
	ex = kE
fD:
	if uint32(kD) < uint32(ex) {
		goto H
	}
	m.StepsLeft = b - 1
	Fn3485(m, kB+832, aA, 5, kD, ex)
	a = m.M
	b = m.StepsLeft
H:
	*(*int64)(unsafe.Add(a, uint32(km)+24)) = base.I64_extend_i32_u(az)
	goto az
fv:
	kp = *(*int32)(unsafe.Add(a, uint32(L)))
	kq = kp + ay
	sK = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if uint32(sK) < uint32(kq) {
		goto fE
	}
	cF = kp
	kt = kq
fF:
	*(*int32)(unsafe.Add(a, uint32(L))) = kt
	if ay == 0 {
		az = cF
		goto u
	}
	base.MemoryFill(m, cF, int32(0), ay)
	az = cF
	goto u
a9:
	sN = *(*int32)(unsafe.Add(a, uint32(cE)))
	ev = sN
	goto fw
fE:
	m.StepsLeft = b - 1
	sL = Fn3680(m, L)
	a = m.M
	b = m.StepsLeft
	if sL != 99 {
		goto a9
	}
	kr = *(*int32)(unsafe.Add(a, uint32(L)))
	ks = kr + ay
	sM = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if uint32(sM) < uint32(ks) {
		goto a9
	}
	cF = kr
	kt = ks
	goto fF
fy:
	ew = 0
	m.StepsLeft = b - 1
	kw = Fn3834(m, sP, 1, ay, ew)
	a = m.M
	b = m.StepsLeft
	if kw == ew {
		az = ew
		goto u
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(cE)))
	bf = kw
	kx = sQ
	goto fz
fA:
	sS = *(*int32)(unsafe.Add(a, uint32(L)+64))
	kz = sS + ay
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = kz
	sT = *(*int32)(unsafe.Add(a, uint32(L)+148))
	if uint32(kz) <= uint32(sT<<3) {
		az = bf
		goto u
	}
	m.StepsLeft = b - 1
	Fn3683(m, L)
	a = m.M
	b = m.StepsLeft
	az = bf
	goto u
fB:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bZ = bX
	goto T
fC:
	ex = s1
	goto fD
b4:
	kL = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, kL, 1)
	a = m.M
	b = m.StepsLeft
	d = kL
	goto a
b5:
	kM = 1
	if uint32(l2) <= uint32(kM) {
		goto fG
	}
	eC = l2
fH:
	th = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32((0-eC)&7+eC)>>3))+uint32(_consts[21]))))
	kN = th + 2
	goto b6
fG:
	eC = kM
	goto fH
b7:
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kR
	b3 = b1
	goto R
fI:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto ce
S:
	to = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if to != 1 {
		goto e
	}
	tp = *(*int32)(unsafe.Add(a, uint32(A&-1048576)))
	if tp != 0 {
		goto e
	}
	if kT != 0 {
		goto fJ
	}
fK:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = b2
	*(*int32)(unsafe.Add(a, uint32(n)+188)) = A
	tr = *(*int32)(unsafe.Add(a, uint32(n)+172))
	ts = *(*int32)(unsafe.Add(a, uint32(n)+184))
	if uint32(tr) < uint32(ts) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, n, 21)
	a = m.M
	b = m.StepsLeft
	goto e
b8:
	kU = 1
	if uint32(kU) < uint32(bg) {
		goto S
	}
	tm = *(*int32)(unsafe.Add(a, uint32(n)+196))
	eE = kU
	eF = tm + bg
	goto b9
ca:
	eG = b2
	goto cb
cc:
	kW = eF
	goto cd
fJ:
	m.StepsLeft = b - 1
	tq = Fn1126(m, n+160, n+188)
	a = m.M
	b = m.StepsLeft
	if tq == 0 {
		goto fI
	}
	goto fK
cf:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	kY = 7
	kZ = -8
	k0 = (l2 + kY) & kZ
	k1 = 0
	tt = m.G0
	cG = tt - 16
	m.G0 = cG
	cH = A & -1048576
	k2 = *(*int32)(unsafe.Add(a, uint32(cH)))
	aB = (k0 + kY) & kZ
	if base.B2i32(k2 == k1)|base.B2i32(1024 < uint32(aB)) == k1 {
		goto fL
	}
	eH = k2
fM:
	if eH == 0 {
		k8 = cH + 32
		goto fN
	}
	ty = *(*int32)(unsafe.Add(a, uint32(A-8)))
	k8 = ty & -4
fN:
	tz = *(*int32)(unsafe.Add(a, uint32(k8)))
	m.StepsLeft = b - 1
	k9 = Fn1063(m, aB, 1)
	a = m.M
	b = m.StepsLeft
	if k9 == 0 {
		goto fO
	}
	bh = k9
	lb = eH
fP:
	if lb == 0 {
		aC = bh
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = bh
	lc = cG + 12
	m.StepsLeft = b - 1
	tB = Fn3682(m, N+40, lc, lc)
	a = m.M
	b = m.StepsLeft
	if tB != 0 {
		goto fQ
	}
	m.StepsLeft = b - 1
	Fn1062(m, bh)
	a = m.M
	b = m.StepsLeft
	aC = 0
v:
	m.G0 = cG + 16
	if aC == 0 {
		goto fR
	}
	le = A & -1048576
	tE = *(*int32)(unsafe.Add(a, uint32(le)))
	if tE != 0 {
		goto I
	}
	aD = *(*int32)(unsafe.Add(a, uint32(le)+32))
	tF = 48
	tG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)+48))))
	tH = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aD)+48)), base.Ui32(k0)))
	tI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)+48))))
	tJ = *(*int32)(unsafe.Add(a, uint32(aD)+60))
	if uint32(tI) < uint32(tJ) {
		goto I
	}
	lf = *(*int32)(unsafe.Add(a, uint32(aD)))
	lg = aD + 60
	tK = *(*int32)(unsafe.Add(a, uint32(lf)+968))
	if tK != 0 {
		goto I
	}
	lh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD+48)))))
	tL = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = *(*int32)(unsafe.Add(a, uint32(lg)+8))
	if li == -1 {
		goto fS
	}
	eJ = li
fT:
	if uint32(lh) < uint32(eJ) {
		goto I
	}
	m.StepsLeft = b - 1
	Fn3485(m, lf+832, aD, 5, lh, eJ)
	a = m.M
	b = m.StepsLeft
I:
	*(*int64)(unsafe.Add(a, uint32(kX)+24)) = base.I64_extend_i32_u(aC)
	goto av
fL:
	k3 = *(*int32)(unsafe.Add(a, uint32(N)))
	k4 = k3 + aB
	tu = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if uint32(tu) < uint32(k4) {
		goto fU
	}
	cI = k3
	k7 = k4
fV:
	*(*int32)(unsafe.Add(a, uint32(N))) = k7
	if aB == 0 {
		aC = cI
		goto v
	}
	base.MemoryFill(m, cI, int32(0), aB)
	aC = cI
	goto v
ba:
	tx = *(*int32)(unsafe.Add(a, uint32(cH)))
	eH = tx
	goto fM
fU:
	m.StepsLeft = b - 1
	tv = Fn3680(m, N)
	a = m.M
	b = m.StepsLeft
	if tv != 99 {
		goto ba
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(N)))
	k6 = k5 + aB
	tw = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if uint32(tw) < uint32(k6) {
		goto ba
	}
	cI = k5
	k7 = k6
	goto fV
fO:
	eI = 0
	m.StepsLeft = b - 1
	la = Fn3834(m, tz, 1, aB, eI)
	a = m.M
	b = m.StepsLeft
	if la == eI {
		aC = eI
		goto v
	}
	tA = *(*int32)(unsafe.Add(a, uint32(cH)))
	bh = la
	lb = tA
	goto fP
fQ:
	tC = *(*int32)(unsafe.Add(a, uint32(N)+64))
	ld = tC + aB
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = ld
	tD = *(*int32)(unsafe.Add(a, uint32(N)+148))
	if uint32(ld) <= uint32(tD<<3) {
		aC = bh
		goto v
	}
	m.StepsLeft = b - 1
	Fn3683(m, N)
	a = m.M
	b = m.StepsLeft
	aC = bh
	goto v
fR:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	b3 = b1
	goto R
fS:
	eJ = tL
	goto fT
bS:
	lp = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, lp, 1)
	a = m.M
	b = m.StepsLeft
	d = lp
	goto a
bT:
	eO = lq
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(lu))) = lv
	b7 = b5
	goto P
fW:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto b2
Q:
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	if t8 != 1 {
		goto d
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(B&-1048576)))
	if t9 != 0 {
		goto d
	}
	if lx != 0 {
		goto fX
	}
fY:
	*(*int32)(unsafe.Add(a, uint32(o)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = b6
	*(*int32)(unsafe.Add(a, uint32(o)+188)) = B
	ub = *(*int32)(unsafe.Add(a, uint32(o)+172))
	uc = *(*int32)(unsafe.Add(a, uint32(o)+184))
	if uint32(ub) < uint32(uc) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, o, 21)
	a = m.M
	b = m.StepsLeft
	goto d
bW:
	ly = 1
	if uint32(ly) < uint32(bj) {
		goto Q
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(o)+196))
	eR = ly
	eS = t6 + bj
	goto bX
bY:
	eT = b6
	goto bZ
b0:
	lA = eS
	goto b1
fX:
	m.StepsLeft = b - 1
	ua = Fn1126(m, o+160, o+188)
	a = m.M
	b = m.StepsLeft
	if ua == 0 {
		goto fW
	}
	goto fY
b3:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	lC = 0
	ud = m.G0
	cJ = ud - 16
	m.G0 = cJ
	cK = B & -1048576
	lD = *(*int32)(unsafe.Add(a, uint32(cK)))
	aE = (bi + 7) & -8
	if base.B2i32(lD == lC)|base.B2i32(1024 < uint32(aE)) == lC {
		goto fZ
	}
	eU = lD
f0:
	if eU == 0 {
		lJ = cK + 32
		goto f1
	}
	ui = *(*int32)(unsafe.Add(a, uint32(B-8)))
	lJ = ui & -4
f1:
	uj = *(*int32)(unsafe.Add(a, uint32(lJ)))
	m.StepsLeft = b - 1
	lK = Fn1063(m, aE, 1)
	a = m.M
	b = m.StepsLeft
	if lK == 0 {
		goto f2
	}
	bk = lK
	lM = eU
f3:
	if lM == 0 {
		aF = bk
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = bk
	lN = cJ + 12
	m.StepsLeft = b - 1
	ul = Fn3682(m, O+40, lN, lN)
	a = m.M
	b = m.StepsLeft
	if ul != 0 {
		goto f4
	}
	m.StepsLeft = b - 1
	Fn1062(m, bk)
	a = m.M
	b = m.StepsLeft
	aF = 0
w:
	m.G0 = cJ + 16
	if aF == 0 {
		goto f5
	}
	lP = B & -1048576
	uo = *(*int32)(unsafe.Add(a, uint32(lP)))
	if uo != 0 {
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, uint32(lP)+32))
	up = 48
	uq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)+48))))
	ur = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aG)+48)), base.Ui32(bi)))
	us = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)+48))))
	ut = *(*int32)(unsafe.Add(a, uint32(aG)+60))
	if uint32(us) < uint32(ut) {
		goto J
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	lR = aG + 60
	uu = *(*int32)(unsafe.Add(a, uint32(lQ)+968))
	if uu != 0 {
		goto J
	}
	lS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG+48)))))
	uv = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = *(*int32)(unsafe.Add(a, uint32(lR)+8))
	if lT == -1 {
		goto f6
	}
	eW = lT
f7:
	if uint32(lS) < uint32(eW) {
		goto J
	}
	m.StepsLeft = b - 1
	Fn3485(m, lQ+832, aG, 5, lS, eW)
	a = m.M
	b = m.StepsLeft
J:
	*(*int64)(unsafe.Add(a, uint32(lB)+24)) = base.I64_extend_i32_u(aF)
	goto as
fZ:
	lE = *(*int32)(unsafe.Add(a, uint32(O)))
	lF = lE + aE
	ue = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if uint32(ue) < uint32(lF) {
		goto f8
	}
	cL = lE
	lI = lF
f9:
	*(*int32)(unsafe.Add(a, uint32(O))) = lI
	if aE == 0 {
		aF = cL
		goto w
	}
	base.MemoryFill(m, cL, int32(0), aE)
	aF = cL
	goto w
bb:
	uh = *(*int32)(unsafe.Add(a, uint32(cK)))
	eU = uh
	goto f0
f8:
	m.StepsLeft = b - 1
	uf = Fn3680(m, O)
	a = m.M
	b = m.StepsLeft
	if uf != 99 {
		goto bb
	}
	lG = *(*int32)(unsafe.Add(a, uint32(O)))
	lH = lG + aE
	ug = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if uint32(ug) < uint32(lH) {
		goto bb
	}
	cL = lG
	lI = lH
	goto f9
f2:
	eV = 0
	m.StepsLeft = b - 1
	lL = Fn3834(m, uj, 1, aE, eV)
	a = m.M
	b = m.StepsLeft
	if lL == eV {
		aF = eV
		goto w
	}
	uk = *(*int32)(unsafe.Add(a, uint32(cK)))
	bk = lL
	lM = uk
	goto f3
f4:
	um = *(*int32)(unsafe.Add(a, uint32(O)+64))
	lO = um + aE
	*(*int32)(unsafe.Add(a, uint32(O)+64)) = lO
	un = *(*int32)(unsafe.Add(a, uint32(O)+148))
	if uint32(lO) <= uint32(un<<3) {
		aF = bk
		goto w
	}
	m.StepsLeft = b - 1
	Fn3683(m, O)
	a = m.M
	b = m.StepsLeft
	aF = bk
	goto w
f5:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	b7 = b5
	goto P
f6:
	eW = uv
	goto f7
bG:
	l3 = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, l3, 1)
	a = m.M
	b = m.StepsLeft
	d = l3
	goto a
bH:
	e1 = l4
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(l8))) = l9
	cb = b9
	goto N
ga:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto bQ
O:
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if uS != 1 {
		goto c
	}
	uT = *(*int32)(unsafe.Add(a, uint32(C&-1048576)))
	if uT != 0 {
		goto c
	}
	if mb != 0 {
		goto gb
	}
gc:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = ca
	*(*int32)(unsafe.Add(a, uint32(p)+188)) = C
	uV = *(*int32)(unsafe.Add(a, uint32(p)+172))
	uW = *(*int32)(unsafe.Add(a, uint32(p)+184))
	if uint32(uV) < uint32(uW) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, p, 21)
	a = m.M
	b = m.StepsLeft
	goto c
bK:
	mc = 1
	if uint32(mc) < uint32(bm) {
		goto O
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(p)+196))
	e4 = mc
	e5 = uQ + bm
	goto bL
bM:
	e6 = ca
	goto bN
bO:
	me = e5
	goto bP
gb:
	m.StepsLeft = b - 1
	uU = Fn1126(m, p+160, p+188)
	a = m.M
	b = m.StepsLeft
	if uU == 0 {
		goto ga
	}
	goto gc
bR:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	mg = 0
	uX = m.G0
	cM = uX - 16
	m.G0 = cM
	cN = C & -1048576
	mh = *(*int32)(unsafe.Add(a, uint32(cN)))
	aH = (bl + 7) & -8
	if base.B2i32(mh == mg)|base.B2i32(1024 < uint32(aH)) == mg {
		goto gd
	}
	e7 = mh
ge:
	if e7 == 0 {
		mn = cN + 32
		goto gf
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(C-8)))
	mn = u2 & -4
gf:
	u3 = *(*int32)(unsafe.Add(a, uint32(mn)))
	m.StepsLeft = b - 1
	mo = Fn1063(m, aH, 1)
	a = m.M
	b = m.StepsLeft
	if mo == 0 {
		goto gg
	}
	bn = mo
	mq = e7
gh:
	if mq == 0 {
		aI = bn
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = bn
	mr = cM + 12
	m.StepsLeft = b - 1
	u5 = Fn3682(m, P+40, mr, mr)
	a = m.M
	b = m.StepsLeft
	if u5 != 0 {
		goto gi
	}
	m.StepsLeft = b - 1
	Fn1062(m, bn)
	a = m.M
	b = m.StepsLeft
	aI = 0
x:
	m.G0 = cM + 16
	if aI == 0 {
		goto gj
	}
	mt = C & -1048576
	u8 = *(*int32)(unsafe.Add(a, uint32(mt)))
	if u8 != 0 {
		goto K
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(mt)+32))
	u9 = 48
	va = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)+48))))
	vb = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aJ)+48)), base.Ui32(bl)))
	vc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)+48))))
	vd = *(*int32)(unsafe.Add(a, uint32(aJ)+60))
	if uint32(vc) < uint32(vd) {
		goto K
	}
	mu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	mv = aJ + 60
	ve = *(*int32)(unsafe.Add(a, uint32(mu)+968))
	if ve != 0 {
		goto K
	}
	mw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ+48)))))
	vf = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = *(*int32)(unsafe.Add(a, uint32(mv)+8))
	if mx == -1 {
		goto gk
	}
	e9 = mx
gl:
	if uint32(mw) < uint32(e9) {
		goto K
	}
	m.StepsLeft = b - 1
	Fn3485(m, mu+832, aJ, 5, mw, e9)
	a = m.M
	b = m.StepsLeft
K:
	*(*int64)(unsafe.Add(a, uint32(mf)+24)) = base.I64_extend_i32_u(aI)
	goto ao
gd:
	mi = *(*int32)(unsafe.Add(a, uint32(P)))
	mj = mi + aH
	uY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if uint32(uY) < uint32(mj) {
		goto gm
	}
	cO = mi
	mm = mj
gn:
	*(*int32)(unsafe.Add(a, uint32(P))) = mm
	if aH == 0 {
		aI = cO
		goto x
	}
	base.MemoryFill(m, cO, int32(0), aH)
	aI = cO
	goto x
bc:
	u1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	e7 = u1
	goto ge
gm:
	m.StepsLeft = b - 1
	uZ = Fn3680(m, P)
	a = m.M
	b = m.StepsLeft
	if uZ != 99 {
		goto bc
	}
	mk = *(*int32)(unsafe.Add(a, uint32(P)))
	ml = mk + aH
	u0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if uint32(u0) < uint32(ml) {
		goto bc
	}
	cO = mk
	mm = ml
	goto gn
gg:
	e8 = 0
	m.StepsLeft = b - 1
	mp = Fn3834(m, u3, 1, aH, e8)
	a = m.M
	b = m.StepsLeft
	if mp == e8 {
		aI = e8
		goto x
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(cN)))
	bn = mp
	mq = u4
	goto gh
gi:
	u6 = *(*int32)(unsafe.Add(a, uint32(P)+64))
	ms = u6 + aH
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = ms
	u7 = *(*int32)(unsafe.Add(a, uint32(P)+148))
	if uint32(ms) <= uint32(u7<<3) {
		aI = bn
		goto x
	}
	m.StepsLeft = b - 1
	Fn3683(m, P)
	a = m.M
	b = m.StepsLeft
	aI = bn
	goto x
gj:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	cb = b9
	goto N
gk:
	e9 = vf
	goto gl
bu:
	mE = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, mE, 1)
	a = m.M
	b = m.StepsLeft
	d = mE
	goto a
bv:
	fe = mF
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mK
	cg = ce
	goto L
gp:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto bE
M:
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if vC != 1 {
		goto b
	}
	vD = *(*int32)(unsafe.Add(a, uint32(D&-1048576)))
	if vD != 0 {
		goto b
	}
	if mM != 0 {
		goto gq
	}
gr:
	*(*int32)(unsafe.Add(a, uint32(q)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = cf
	*(*int32)(unsafe.Add(a, uint32(q)+188)) = D
	vF = *(*int32)(unsafe.Add(a, uint32(q)+172))
	vG = *(*int32)(unsafe.Add(a, uint32(q)+184))
	if uint32(vF) < uint32(vG) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, q, 21)
	a = m.M
	b = m.StepsLeft
	goto b
by:
	mN = 1
	if uint32(mN) < uint32(bo) {
		goto M
	}
	vA = *(*int32)(unsafe.Add(a, uint32(q)+196))
	fh = mN
	fi = vA + bo
	goto bz
bA:
	fj = cf
	goto bB
bC:
	mP = fi
	goto bD
gq:
	m.StepsLeft = b - 1
	vE = Fn1126(m, q+160, q+188)
	a = m.M
	b = m.StepsLeft
	if vE == 0 {
		goto gp
	}
	goto gr
bF:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	mR = 7
	mS = -8
	fk = (cd + mR) & mS
	mT = 0
	vH = m.G0
	cP = vH - 16
	m.G0 = cP
	cQ = D & -1048576
	mU = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aK = (fk + mR) & mS
	if base.B2i32(mU == mT)|base.B2i32(1024 < uint32(aK)) == mT {
		goto gs
	}
	fl = mU
gt:
	if fl == 0 {
		m0 = cQ + 32
		goto gu
	}
	vM = *(*int32)(unsafe.Add(a, uint32(D-8)))
	m0 = vM & -4
gu:
	vN = *(*int32)(unsafe.Add(a, uint32(m0)))
	m.StepsLeft = b - 1
	m1 = Fn1063(m, aK, 1)
	a = m.M
	b = m.StepsLeft
	if m1 == 0 {
		goto gv
	}
	bp = m1
	m3 = fl
gw:
	if m3 == 0 {
		aL = bp
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = bp
	m4 = cP + 12
	m.StepsLeft = b - 1
	vP = Fn3682(m, Q+40, m4, m4)
	a = m.M
	b = m.StepsLeft
	if vP != 0 {
		goto gx
	}
	m.StepsLeft = b - 1
	Fn1062(m, bp)
	a = m.M
	b = m.StepsLeft
	aL = 0
y:
	m.G0 = cP + 16
	if aL == 0 {
		goto gy
	}
	if fk == 0 {
		goto E
	}
	m6 = D & -1048576
	vS = *(*int32)(unsafe.Add(a, uint32(m6)))
	if vS != 0 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(m6)+32))
	vT = 48
	vU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)+48))))
	vV = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aM)+48)), base.Ui32(fk)))
	vW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)+48))))
	vX = *(*int32)(unsafe.Add(a, uint32(aM)+60))
	if uint32(vW) < uint32(vX) {
		goto E
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	m8 = aM + 60
	vY = *(*int32)(unsafe.Add(a, uint32(m7)+968))
	if vY != 0 {
		goto E
	}
	m9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM+48)))))
	vZ = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = *(*int32)(unsafe.Add(a, uint32(m8)+8))
	if na == -1 {
		goto gz
	}
	fn = na
gA:
	if uint32(m9) < uint32(fn) {
		goto E
	}
	m.StepsLeft = b - 1
	Fn3485(m, m7+832, aM, 5, m9, fn)
	a = m.M
	b = m.StepsLeft
E:
	*(*int64)(unsafe.Add(a, uint32(mQ)+24)) = base.I64_extend_i32_u(aL)
	goto ak
gs:
	mV = *(*int32)(unsafe.Add(a, uint32(Q)))
	mW = mV + aK
	vI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if uint32(vI) < uint32(mW) {
		goto gB
	}
	cR = mV
	mZ = mW
gC:
	*(*int32)(unsafe.Add(a, uint32(Q))) = mZ
	if aK == 0 {
		aL = cR
		goto y
	}
	base.MemoryFill(m, cR, int32(0), aK)
	aL = cR
	goto y
bd:
	vL = *(*int32)(unsafe.Add(a, uint32(cQ)))
	fl = vL
	goto gt
gB:
	m.StepsLeft = b - 1
	vJ = Fn3680(m, Q)
	a = m.M
	b = m.StepsLeft
	if vJ != 99 {
		goto bd
	}
	mX = *(*int32)(unsafe.Add(a, uint32(Q)))
	mY = mX + aK
	vK = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if uint32(vK) < uint32(mY) {
		goto bd
	}
	cR = mX
	mZ = mY
	goto gC
gv:
	fm = 0
	m.StepsLeft = b - 1
	m2 = Fn3834(m, vN, 1, aK, fm)
	a = m.M
	b = m.StepsLeft
	if m2 == fm {
		aL = fm
		goto y
	}
	vO = *(*int32)(unsafe.Add(a, uint32(cQ)))
	bp = m2
	m3 = vO
	goto gw
gx:
	vQ = *(*int32)(unsafe.Add(a, uint32(Q)+64))
	m5 = vQ + aK
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = m5
	vR = *(*int32)(unsafe.Add(a, uint32(Q)+148))
	if uint32(m5) <= uint32(vR<<3) {
		aL = bp
		goto y
	}
	m.StepsLeft = b - 1
	Fn3683(m, Q)
	a = m.M
	b = m.StepsLeft
	aL = bp
	goto y
gy:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	cg = ce
	goto L
gz:
	fn = vZ
	goto gA
}
func Fn6384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fK, e, fL, fM, bZ, b0, K, ct, cu, a6, fN, c, cv, I, fO, S int32
	var W, fP, fQ, cw, fR, cx, cy, cz, cA, a7, cB, b1, fS, fT, b2, fU int32
	var fV, b3, fW, fX, X, fY, fZ, f0, Y, b4, a8, Z, f1, f2, cC, f3 int32
	var a9, b5, f4, hO, f5, f6, ba, b6, b7, cD, cE, cF, f7, cG, f8, f9 int32
	var cH, bb, ga, hP, gb, gc, cI, gd, b8, cJ, cK, cL, ge, cM, gf, gg int32
	var cN, bc, gh, hQ, gi, gj, cO, gk, b9, cP, cQ, cR, gl, cS, gm, gn int32
	var cT, bd, gp, hR, gq, gr, cU, gs, aa, gt, be, cV, cW, gu, gv, gw int32
	var cX, gx, gy, gz, hS, gA, gB, E, cY, ca, gC, cb, cc, gD, cZ, c0 int32
	var c1, cd, c2, gE, gF, gG, gH, c3, c4, c5, ce, c6, gI, gJ, gK, gL int32
	var c7, c8, c9, cf, da, gM, gN, gO, ab, f, gP, bf, F, bg, J, bh int32
	var hT, ac, ad, db, dc, gQ, gR, dd, gS, de, gT, df, gU, dg, ae, o int32
	var gV, dh, cg, bi, di, gW, dj, gX, dk, gY, dl, bj, gZ, ch, dm, dn int32
	var hU, g0, do, g1, dp, ci, g2, dq, cj, dr, ck, ds, g3, dt, g4, T int32
	var U, bk, bl, du, g5, dv, g6, dw, g7, dx, bm, g8, cl, bn, af, g9 int32
	var hV, ag, dy, dz, dA, cm, ha, cn, hb, co, hc, dB, hd int32
	var ah, ai, dC, dD, p, g, dE, q, dF, dG, dH, aj, ak, dI, dJ, dK int64
	var dL, al, dM, dN, am, an, dO, dP, ao, r, dQ, dR, ap, dS, dT, G int64
	var dU, L, dV, he, aq, dW, hf, ar, dX, hg, as, dY, s, h, dZ, t int64
	var d0, d1, d2, at, au, d3, d4, d5, d6, av, d7, d8, N, bo, bp, bq int64
	var br, O, cp, hh, hi, hj, hk, d9, bs, bt, bu, bv, aw, ea, hl, eb int64
	var bw, bx, by, bz, ax, ec, hm, ed, bA, bB, bC, bD, ay, ee, hn, bE int64
	var bF, bG, bH, hW, hX, P, cq, Q, ho, hp, hq, hr, ef, az, eg, hs int64
	var eh, aA, ei, ht, ej, aB, ek, u, i, el, v, em, en, eo, aC, aD int64
	var ep, eq, er, es, aE, et, eu, w, j, ev, x, ew, ex, ey, aF, aG int64
	var ez, eA, eB, eC, aH, eD, eE, y, k, eF, z, eG, eH, eI, aI, aJ int64
	var eJ, eK, eL, eM, aK, eN, eO, A, l, eP, B, eQ, eR, eS, aL, aM int64
	var eT, eU, eV, eW, aN, eX, eY, hY, hZ, C, n, eZ, D, e0, e1, e2 int64
	var aO, aP, e3, e4, e5, e6, aQ, e7, e8, d, bI, cr, hu, hv, e9, hw int64
	var bJ, fa, bK, bL, bM, fb, bN, fc, hx, hy, fd, fe, V, ff, bO, fg int64
	var bP, fh, bQ, fi, bR, fj, bS, fk, hz, hA, bT, fl, hB, hC, h0, h1 int64
	var hD, hE, aR, fm, aS, fn, aT, fo, fp, aU, fq, h2, aV, aW, aX, fr int64
	var aY, fs, ft, bU, fu, hF, fv, fw, hG, fx, bV, fy, bW, fz, cs, bX int64
	var bY, hH, hI, h3, hJ, hK, aZ, fA, a0, fB, a1, fC, fD, a2, fE, h4 int64
	var H, fF, R, fG, hL, a3, fH, hM, a4, fI, hN, a5, fJ int64
	_, _, _, _, _ = hO, hP, hQ, hR, hS
	fK = l0
	e = l1
	fL = l2
	fM = l3
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = e - 24
	b0 = e - 16
	K = e - 8
	ct = fK
	cu = fL
	a6 = fM
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = a6 & 1
	c = ct
	cv = cu
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = (e - c) >> 3
	switch I {
	case 0, 1:
		goto a
	case 2:
		goto bO
	case 3:
		goto bP
	case 4:
		goto bQ
	case 5:
		goto bR
	default:
	}
	if 23 < I {
		goto bS
	}
	cw = c + 8
	fR = base.B2i32(e == c) | base.B2i32(cw == e)
	if a6&1 == 0 {
		goto bT
	}
	if fR != 0 {
		goto a
	}
	cy = cw
	cA = c
	cB = 0
	cx = cy
	cz = cA
	a7 = cB
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int64)(unsafe.Add(a, uint32(cz)+8))
	if 18442240474082181120 < uint64(G) {
		dU = G
		goto q
	}
	if G < 0 {
		goto bV
	}
	dU = G | int64(-9223372036854775807-1)
q:
	L = *(*int64)(unsafe.Add(a, uint32(cz)))
	if 18442240474082181120 < uint64(L) {
		dV = L
		goto r
	}
	if L < 0 {
		goto bW
	}
	dV = L | int64(-9223372036854775807-1)
r:
	if uint64(dU) < uint64(dV) {
		goto bX
	}
bY:
	fY = 8
	fZ = cx + fY
	if fZ != e {
		cy = fZ
		cA = cx
		cB = a7 + fY
		cx = cy
		cz = cA
		a7 = cB
		goto bU
	}
a:
	m.StepsLeft = b
	return
bT:
	if fR != 0 {
		goto a
	}
	dy = cw
	dA = c
	ag = dy
	dz = dA
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int64)(unsafe.Add(a, uint32(dz)+8))
	if 18442240474082181120 < uint64(H) {
		fF = H
		goto s
	}
	if H < 0 {
		goto b0
	}
	fF = H | int64(-9223372036854775807-1)
s:
	R = *(*int64)(unsafe.Add(a, uint32(dz)))
	if 18442240474082181120 < uint64(R) {
		fG = R
		goto t
	}
	if R < 0 {
		goto b1
	}
	fG = R | int64(-9223372036854775807-1)
t:
	if uint64(fF) < uint64(fG) {
		goto b2
	}
b3:
	hd = ag + 8
	if hd != e {
		dy = hd
		dA = ag
		ag = dy
		dz = dA
		goto bZ
	}
	goto a
b4:
	m.StepsLeft = b - 1
	Fn6384(m, c, af, bh, fN)
	a = m.M
	b = m.StepsLeft
	ct = bn
	cu = bh
	a6 = 0
	goto p
bS:
	if cv == 0 {
		goto b5
	}
	f = c + I<<2&-8
	if 129 <= uint32(I) {
		goto b6
	}
	C = *(*int64)(unsafe.Add(a, uint32(f)))
	n = *(*int64)(unsafe.Add(a, uint32(c)))
	if 18442240474082181120 < uint64(n) {
		eZ = n
		goto u
	}
	if n < 0 {
		goto b7
	}
	eZ = n | int64(-9223372036854775807-1)
u:
	D = *(*int64)(unsafe.Add(a, uint32(K)))
	if 18442240474082181120 < uint64(C) {
		e0 = C
		goto v
	}
	if C < 0 {
		e0 = C ^ -1
		goto v
	}
	e0 = C | int64(-9223372036854775807-1)
v:
	if uint64(e0) <= uint64(eZ) {
		goto b8
	}
	if 18442240474082181120 < uint64(D) {
		e5 = D
		goto w
	}
	if D < 0 {
		e5 = D ^ -1
		goto w
	}
	e5 = D | int64(-9223372036854775807-1)
w:
	if 18442240474082181120 < uint64(n) {
		e6 = n
		goto x
	}
	if n < 0 {
		e6 = n ^ -1
		goto x
	}
	e6 = n | int64(-9223372036854775807-1)
x:
	if uint64(e5) < uint64(e6) {
		goto b9
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	aQ = *(*int64)(unsafe.Add(a, uint32(K)))
	if 18442240474082181120 < uint64(aQ) {
		e7 = aQ
		goto y
	}
	if aQ < 0 {
		goto ca
	}
	e7 = aQ | int64(-9223372036854775807-1)
y:
	if 18442240474082181120 < uint64(C) {
		e8 = C
		goto z
	}
	if C < 0 {
		e8 = C ^ -1
		goto z
	}
	e8 = C | int64(-9223372036854775807-1)
z:
	if uint64(e8) <= uint64(e7) {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = aQ
cb:
	*(*int64)(unsafe.Add(a, uint32(K))) = C
c:
	bh = cv - 1
	d = *(*int64)(unsafe.Add(a, uint32(c)))
	if fN == 0 {
		goto cc
	}
	hx = d | int64(-9223372036854775807-1)
	hy = d ^ -1
	if uint64(d) < 18442240474082181121 {
		aV = hx
		aW = hy
		goto A
	}
	fd = hx
	fe = hy
cd:
	db = 0
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int64)(unsafe.Add(a, uint32(db+c+8)))
	if 18442240474082181120 < uint64(V) {
		ff = V
		goto B
	}
	if V < 0 {
		goto cf
	}
	ff = V | int64(-9223372036854775807-1)
B:
	dc = db + 8
	if uint64(ff) < uint64(d) {
		db = dc
		goto ce
	}
	gQ = dc + c
	if dc == 8 {
		goto cg
	}
	gR = e
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = gR - 8
	bO = *(*int64)(unsafe.Add(a, uint32(dd)))
	if 18442240474082181120 < uint64(bO) {
		fg = bO
		goto C
	}
	if bO < 0 {
		goto ci
	}
	fg = bO | int64(-9223372036854775807-1)
C:
	if uint64(d) <= uint64(fg) {
		gR = dd
		goto ch
	}
	cs = V
	bX = fd
	bY = fe
	T = gQ
	U = dd
	bk = 1
n:
	if uint32(T) < uint32(U) {
		goto cj
	}
	bn = T
ck:
	af = bn - 8
	if af != c {
		goto cl
	}
cm:
	*(*int64)(unsafe.Add(a, uint32(af))) = d
	if uint32(U) <= uint32(T) {
		goto cn
	}
co:
	goto b4
bP:
	f0 = 8
	Y = c + f0
	b4 = e - f0
	s = *(*int64)(unsafe.Add(a, uint32(c)))
	h = *(*int64)(unsafe.Add(a, uint32(Y)))
	if 18442240474082181120 < uint64(h) {
		dZ = h
		goto D
	}
	if h < 0 {
		goto cp
	}
	dZ = h | int64(-9223372036854775807-1)
D:
	t = *(*int64)(unsafe.Add(a, uint32(b4)))
	if 18442240474082181120 < uint64(s) {
		d0 = s
		goto E
	}
	if s < 0 {
		d0 = s ^ -1
		goto E
	}
	d0 = s | int64(-9223372036854775807-1)
E:
	if uint64(d0) <= uint64(dZ) {
		goto cq
	}
	if 18442240474082181120 < uint64(t) {
		d5 = t
		goto F
	}
	if t < 0 {
		d5 = t ^ -1
		goto F
	}
	d5 = t | int64(-9223372036854775807-1)
F:
	if 18442240474082181120 < uint64(h) {
		d6 = h
		goto G
	}
	if h < 0 {
		d6 = h ^ -1
		goto G
	}
	d6 = h | int64(-9223372036854775807-1)
G:
	if uint64(d5) < uint64(d6) {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	*(*int64)(unsafe.Add(a, uint32(Y))) = s
	av = *(*int64)(unsafe.Add(a, uint32(b4)))
	if 18442240474082181120 < uint64(av) {
		d7 = av
		goto H
	}
	if av < 0 {
		goto cs
	}
	d7 = av | int64(-9223372036854775807-1)
H:
	if 18442240474082181120 < uint64(s) {
		d8 = s
		goto I
	}
	if s < 0 {
		d8 = s ^ -1
		goto I
	}
	d8 = s | int64(-9223372036854775807-1)
I:
	if uint64(d8) <= uint64(d7) {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(Y))) = av
ct:
	*(*int64)(unsafe.Add(a, uint32(b4))) = s
g:
	goto a
bR:
	fQ = 8
	m.StepsLeft = b - 1
	Fn6390(m, c, c+fQ, c+16, c+24, e-fQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
bQ:
	S = c + 8
	W = c + 16
	p = *(*int64)(unsafe.Add(a, uint32(c)))
	g = *(*int64)(unsafe.Add(a, uint32(S)))
	if 18442240474082181120 < uint64(g) {
		dE = g
		goto J
	}
	if g < 0 {
		goto cu
	}
	dE = g | int64(-9223372036854775807-1)
J:
	q = *(*int64)(unsafe.Add(a, uint32(W)))
	if 18442240474082181120 < uint64(p) {
		dF = p
		goto K
	}
	if p < 0 {
		dF = p ^ -1
		goto K
	}
	dF = p | int64(-9223372036854775807-1)
K:
	if uint64(dF) <= uint64(dE) {
		goto cv
	}
	if 18442240474082181120 < uint64(q) {
		dK = q
		goto L
	}
	if q < 0 {
		dK = q ^ -1
		goto L
	}
	dK = q | int64(-9223372036854775807-1)
L:
	if 18442240474082181120 < uint64(g) {
		dL = g
		goto M
	}
	if g < 0 {
		dL = g ^ -1
		goto M
	}
	dL = g | int64(-9223372036854775807-1)
M:
	if uint64(dK) < uint64(dL) {
		goto cw
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	*(*int64)(unsafe.Add(a, uint32(S))) = p
	al = *(*int64)(unsafe.Add(a, uint32(W)))
	if 18442240474082181120 < uint64(al) {
		dM = al
		goto N
	}
	if al < 0 {
		goto cx
	}
	dM = al | int64(-9223372036854775807-1)
N:
	if 18442240474082181120 < uint64(p) {
		dN = p
		goto O
	}
	if p < 0 {
		dN = p ^ -1
		goto O
	}
	dN = p | int64(-9223372036854775807-1)
O:
	if uint64(dN) <= uint64(dM) {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(S))) = al
cy:
	*(*int64)(unsafe.Add(a, uint32(W))) = p
h:
	am = *(*int64)(unsafe.Add(a, uint32(c)+16))
	fP = e - 8
	an = *(*int64)(unsafe.Add(a, uint32(fP)))
	if 18442240474082181120 < uint64(an) {
		dO = an
		goto P
	}
	if an < 0 {
		goto cz
	}
	dO = an | int64(-9223372036854775807-1)
P:
	if 18442240474082181120 < uint64(am) {
		dP = am
		goto Q
	}
	if am < 0 {
		goto cA
	}
	dP = am | int64(-9223372036854775807-1)
Q:
	if uint64(dP) <= uint64(dO) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(W))) = an
	*(*int64)(unsafe.Add(a, uint32(fP))) = am
	ao = *(*int64)(unsafe.Add(a, uint32(S)))
	r = *(*int64)(unsafe.Add(a, uint32(W)))
	if 18442240474082181120 < uint64(r) {
		dQ = r
		goto R
	}
	if r < 0 {
		goto cB
	}
	dQ = r | int64(-9223372036854775807-1)
R:
	if 18442240474082181120 < uint64(ao) {
		dR = ao
		goto S
	}
	if ao < 0 {
		goto cC
	}
	dR = ao | int64(-9223372036854775807-1)
S:
	if uint64(dR) <= uint64(dQ) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	ap = *(*int64)(unsafe.Add(a, uint32(c)))
	if 18442240474082181120 < uint64(r) {
		dS = r
		goto T
	}
	if r < 0 {
		dS = r ^ -1
		goto T
	}
	dS = r | int64(-9223372036854775807-1)
T:
	if 18442240474082181120 < uint64(ap) {
		dT = ap
		goto U
	}
	if ap < 0 {
		goto cD
	}
	dT = ap | int64(-9223372036854775807-1)
U:
	if uint64(dT) <= uint64(dS) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b
	return
bO:
	ah = *(*int64)(unsafe.Add(a, uint32(c)))
	fO = e - 8
	ai = *(*int64)(unsafe.Add(a, uint32(fO)))
	if 18442240474082181120 < uint64(ai) {
		dC = ai
		goto V
	}
	if ai < 0 {
		goto cE
	}
	dC = ai | int64(-9223372036854775807-1)
V:
	if 18442240474082181120 < uint64(ah) {
		dD = ah
		goto W
	}
	if ah < 0 {
		goto cF
	}
	dD = ah | int64(-9223372036854775807-1)
W:
	if uint64(dD) <= uint64(dC) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = ai
	*(*int64)(unsafe.Add(a, uint32(fO))) = ah
	m.StepsLeft = b
	return
cE:
	dC = ai ^ -1
	goto V
cF:
	dD = ah ^ -1
	goto W
cu:
	dE = g ^ -1
	goto J
cv:
	if 18442240474082181120 < uint64(q) {
		dG = q
		goto X
	}
	if q < 0 {
		dG = q ^ -1
		goto X
	}
	dG = q | int64(-9223372036854775807-1)
X:
	if 18442240474082181120 < uint64(g) {
		dH = g
		goto Y
	}
	if g < 0 {
		dH = g ^ -1
		goto Y
	}
	dH = g | int64(-9223372036854775807-1)
Y:
	if uint64(dH) <= uint64(dG) {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(S))) = q
	*(*int64)(unsafe.Add(a, uint32(W))) = g
	aj = *(*int64)(unsafe.Add(a, uint32(c)))
	ak = *(*int64)(unsafe.Add(a, uint32(S)))
	if 18442240474082181120 < uint64(ak) {
		dI = ak
		goto Z
	}
	if ak < 0 {
		goto cG
	}
	dI = ak | int64(-9223372036854775807-1)
Z:
	if 18442240474082181120 < uint64(aj) {
		dJ = aj
		goto aa
	}
	if aj < 0 {
		dJ = aj ^ -1
		goto aa
	}
	dJ = aj | int64(-9223372036854775807-1)
aa:
	if uint64(dJ) <= uint64(dI) {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = ak
	*(*int64)(unsafe.Add(a, uint32(S))) = aj
	goto h
cG:
	dI = ak ^ -1
	goto Z
cw:
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	goto cy
cx:
	dM = al ^ -1
	goto N
cz:
	dO = an ^ -1
	goto P
cA:
	dP = am ^ -1
	goto Q
cB:
	dQ = r ^ -1
	goto R
cC:
	dR = ao ^ -1
	goto S
cD:
	dT = ap ^ -1
	goto U
bV:
	dU = G ^ -1
	goto q
bW:
	dV = L ^ -1
	goto r
bX:
	if 18442240474082181121 <= uint64(G) {
		goto cH
	}
	if G < 0 {
		goto cI
	}
	b3 = a7
	hg = L
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = b3 + c
	*(*int64)(unsafe.Add(a, uint32(fW+8))) = hg
	if b3 == 0 {
		X = c
		goto d
	}
	as = *(*int64)(unsafe.Add(a, uint32(fW-8)))
	if 18442240474082181120 < uint64(as) {
		dY = as
		goto ab
	}
	if as < 0 {
		goto cK
	}
	dY = as | int64(-9223372036854775807-1)
ab:
	fX = b3 - 8
	if uint64(G|int64(-9223372036854775807-1)) < uint64(dY) {
		b3 = fX
		hg = as
		goto cJ
	}
	X = fX + c + 8
d:
	*(*int64)(unsafe.Add(a, uint32(X))) = G
	goto bY
cH:
	b1 = a7
	he = L
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = b1 + c
	*(*int64)(unsafe.Add(a, uint32(fS+8))) = he
	if b1 == 0 {
		X = c
		goto d
	}
	aq = *(*int64)(unsafe.Add(a, uint32(fS-8)))
	if 18442240474082181120 < uint64(aq) {
		dW = aq
		goto ac
	}
	if aq < 0 {
		goto cM
	}
	dW = aq | int64(-9223372036854775807-1)
ac:
	fT = b1 - 8
	if uint64(G) < uint64(dW) {
		b1 = fT
		he = aq
		goto cL
	}
	X = fT + c + 8
	goto d
cM:
	dW = aq ^ -1
	goto ac
cI:
	b2 = a7
	hf = L
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = b2 + c
	*(*int64)(unsafe.Add(a, uint32(fU+8))) = hf
	if b2 == 0 {
		X = c
		goto d
	}
	ar = *(*int64)(unsafe.Add(a, uint32(fU-8)))
	if 18442240474082181120 < uint64(ar) {
		dX = ar
		goto ad
	}
	if ar < 0 {
		goto cO
	}
	dX = ar | int64(-9223372036854775807-1)
ad:
	fV = b2 - 8
	if uint64(G^-1) < uint64(dX) {
		b2 = fV
		hf = ar
		goto cN
	}
	X = fV + c + 8
	goto d
cO:
	dX = ar ^ -1
	goto ad
cK:
	dY = as ^ -1
	goto ab
cp:
	dZ = h ^ -1
	goto D
cq:
	if 18442240474082181120 < uint64(t) {
		d1 = t
		goto ae
	}
	if t < 0 {
		d1 = t ^ -1
		goto ae
	}
	d1 = t | int64(-9223372036854775807-1)
ae:
	if 18442240474082181120 < uint64(h) {
		d2 = h
		goto af
	}
	if h < 0 {
		d2 = h ^ -1
		goto af
	}
	d2 = h | int64(-9223372036854775807-1)
af:
	if uint64(d2) <= uint64(d1) {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(Y))) = t
	*(*int64)(unsafe.Add(a, uint32(b4))) = h
	at = *(*int64)(unsafe.Add(a, uint32(c)))
	au = *(*int64)(unsafe.Add(a, uint32(Y)))
	if 18442240474082181120 < uint64(au) {
		d3 = au
		goto ag
	}
	if au < 0 {
		goto cP
	}
	d3 = au | int64(-9223372036854775807-1)
ag:
	if 18442240474082181120 < uint64(at) {
		d4 = at
		goto ah
	}
	if at < 0 {
		d4 = at ^ -1
		goto ah
	}
	d4 = at | int64(-9223372036854775807-1)
ah:
	if uint64(d4) <= uint64(d3) {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = au
	*(*int64)(unsafe.Add(a, uint32(Y))) = at
	goto g
cP:
	d3 = au ^ -1
	goto ag
cr:
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	goto ct
cs:
	d7 = av ^ -1
	goto H
b5:
	if e == c {
		goto a
	}
	a8 = int32(uint32(I-2) >> 1)
	Z = a8
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 < Z {
		goto o
	}
	f1 = 1
	f2 = Z << (uint(f1) % 32)
	cC = f2 | f1
	f3 = 3
	a9 = c + cC<<(uint(f3)%32)
	b5 = c + Z<<(uint(f3)%32)
	N = *(*int64)(unsafe.Add(a, uint32(b5)))
	f4 = f2 + 2
	if f4 < I {
		goto cR
	}
	ba = a9
	b6 = cC
cS:
	O = *(*int64)(unsafe.Add(a, uint32(ba)))
	if 18442240474082181120 < uint64(O) {
		cp = O
		goto ai
	}
	if O < 0 {
		goto cT
	}
	cp = O | int64(-9223372036854775807-1)
ai:
	if uint64(N) <= 18442240474082181120 {
		goto cU
	}
	if uint64(cp) < uint64(N) {
		goto o
	}
	cP = ba
	ed = O
	cR = b6
	cS = b5
	b9 = cP
	hm = ed
	cQ = cR
	gl = cS
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(gl))) = hm
	if a8 < cQ {
		aa = b9
		goto e
	}
	gm = 1
	gn = cQ << (uint(gm) % 32)
	cT = gn | gm
	bd = c + cT<<3
	gp = gn + 2
	if gp < I {
		goto cW
	}
	cU = bd
	gs = cT
cX:
	ay = *(*int64)(unsafe.Add(a, uint32(cU)))
	if 18442240474082181120 < uint64(ay) {
		ee = ay
		goto aj
	}
	if ay < 0 {
		goto cY
	}
	ee = ay | int64(-9223372036854775807-1)
aj:
	if uint64(N) <= uint64(ee) {
		cP = cU
		ed = ay
		cR = gs
		cS = b9
		b9 = cP
		hm = ed
		cQ = cR
		gl = cS
		goto cV
	}
	aa = b9
e:
	*(*int64)(unsafe.Add(a, uint32(aa))) = N
o:
	if Z != 0 {
		Z = Z - 1
		goto cQ
	}
	gt = e
	be = I
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = *(*int64)(unsafe.Add(a, uint32(c)))
	cV = 0
	cW = c
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = 1
	gv = cV << (uint(gu) % 32)
	gw = gv | gu
	cX = cW + cV<<3
	gx = cX + 8
	gy = gv + 2
	if be <= gy {
		goto c1
	}
	gz = cX + 16
	bE = *(*int64)(unsafe.Add(a, uint32(gz)))
	bF = *(*int64)(unsafe.Add(a, uint32(cX+8)))
	if 18442240474082181120 < uint64(bF) {
		bG = bF
		goto ak
	}
	if bF < 0 {
		goto c2
	}
	bG = bF | int64(-9223372036854775807-1)
ak:
	if 18442240474082181120 < uint64(bE) {
		bH = bE
		goto al
	}
	if bE < 0 {
		goto c3
	}
	bH = bE | int64(-9223372036854775807-1)
al:
	hS = base.B2i32(uint64(bG) < uint64(bH))
	if uint64(bG) < uint64(bH) {
		goto c4
	}
	gA = gw
c5:
	if uint64(bG) < uint64(bH) {
		goto c6
	}
	gB = gx
c7:
	E = gB
	cY = gA
c8:
	hW = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(cW))) = hW
	if cY <= int32(uint32(be-2)>>1) {
		cV = cY
		cW = E
		goto c0
	}
	ca = gt - 8
	if ca == E {
		goto c9
	}
	hX = *(*int64)(unsafe.Add(a, uint32(ca)))
	*(*int64)(unsafe.Add(a, uint32(E))) = hX
	*(*int64)(unsafe.Add(a, uint32(ca))) = hn
	gC = (E - c + 8) >> 3
	if gC < 2 {
		goto i
	}
	cb = int32(uint32(gC-2) >> 1)
	cc = c + cb<<3
	P = *(*int64)(unsafe.Add(a, uint32(cc)))
	if 18442240474082181120 < uint64(P) {
		cq = P
		goto am
	}
	if P < 0 {
		goto da
	}
	cq = P | int64(-9223372036854775807-1)
am:
	Q = *(*int64)(unsafe.Add(a, uint32(E)))
	if uint64(Q) <= 18442240474082181120 {
		goto db
	}
	if uint64(Q) <= uint64(cq) {
		goto i
	}
	c7 = E
	ej = P
	c9 = cb
	da = cc
	gL = c7
	ht = ej
	c8 = c9
	cf = da
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(gL))) = ht
	if c8 == 0 {
		ab = cf
		goto f
	}
	gM = 1
	gN = int32(uint32(c8-gM) >> (uint(gM) % 32))
	gO = c + gN<<3
	aB = *(*int64)(unsafe.Add(a, uint32(gO)))
	if 18442240474082181120 < uint64(aB) {
		ek = aB
		goto an
	}
	if aB < 0 {
		goto dd
	}
	ek = aB | int64(-9223372036854775807-1)
an:
	if uint64(ek) < uint64(Q) {
		c7 = cf
		ej = aB
		c9 = gN
		da = gO
		gL = c7
		ht = ej
		c8 = c9
		cf = da
		goto dc
	}
	ab = cf
f:
	*(*int64)(unsafe.Add(a, uint32(ab))) = Q
i:
	if 2 < be {
		gt = ca
		be = be - 1
		goto cZ
	}
	goto a
cR:
	bo = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(a9)))
	if 18442240474082181120 < uint64(bp) {
		bq = bp
		goto ao
	}
	if bp < 0 {
		goto de
	}
	bq = bp | int64(-9223372036854775807-1)
ao:
	if 18442240474082181120 < uint64(bo) {
		br = bo
		goto ap
	}
	if bo < 0 {
		goto df
	}
	br = bo | int64(-9223372036854775807-1)
ap:
	hO = base.B2i32(uint64(bq) < uint64(br))
	if uint64(bq) < uint64(br) {
		goto dg
	}
	f5 = cC
dh:
	if uint64(bq) < uint64(br) {
		goto di
	}
	f6 = a9
dj:
	ba = f6
	b6 = f5
	goto cS
de:
	bq = bp ^ -1
	goto ao
df:
	br = bo ^ -1
	goto ap
dg:
	f5 = f4
	goto dh
di:
	f6 = a9 + 8
	goto dj
cT:
	cp = O ^ -1
	goto ai
cU:
	hh = N ^ -1
	hi = N | int64(-9223372036854775807-1)
	if N < 0 {
		goto dk
	}
	hj = hi
dl:
	if uint64(cp) < uint64(hj) {
		goto o
	}
	if 0 <= N {
		goto dm
	}
	cJ = ba
	eb = O
	cL = b6
	cM = b5
	b8 = cJ
	hl = eb
	cK = cL
	ge = cM
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(ge))) = hl
	if a8 < cK {
		aa = b8
		goto e
	}
	gf = 1
	gg = cK << (uint(gf) % 32)
	cN = gg | gf
	bc = c + cN<<3
	gh = gg + 2
	if gh < I {
		goto do
	}
	cO = bc
	gk = cN
dp:
	ax = *(*int64)(unsafe.Add(a, uint32(cO)))
	if 18442240474082181120 < uint64(ax) {
		ec = ax
		goto aq
	}
	if ax < 0 {
		goto dq
	}
	ec = ax | int64(-9223372036854775807-1)
aq:
	if uint64(hh) <= uint64(ec) {
		cJ = cO
		eb = ax
		cL = gk
		cM = b8
		b8 = cJ
		hl = eb
		cK = cL
		ge = cM
		goto dn
	}
	aa = b8
	goto e
dk:
	hj = hh
	goto dl
dm:
	cD = ba
	d9 = O
	cF = b6
	cG = b5
	b7 = cD
	hk = d9
	cE = cF
	f7 = cG
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(f7))) = hk
	if a8 < cE {
		aa = b7
		goto e
	}
	f8 = 1
	f9 = cE << (uint(f8) % 32)
	cH = f9 | f8
	bb = c + cH<<3
	ga = f9 + 2
	if ga < I {
		goto ds
	}
	cI = bb
	gd = cH
dt:
	aw = *(*int64)(unsafe.Add(a, uint32(cI)))
	if 18442240474082181120 < uint64(aw) {
		ea = aw
		goto ar
	}
	if aw < 0 {
		goto du
	}
	ea = aw | int64(-9223372036854775807-1)
ar:
	if uint64(hi) <= uint64(ea) {
		cD = cI
		d9 = aw
		cF = gd
		cG = b7
		b7 = cD
		hk = d9
		cE = cF
		f7 = cG
		goto dr
	}
	aa = b7
	goto e
ds:
	bs = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	bt = *(*int64)(unsafe.Add(a, uint32(bb)))
	if 18442240474082181120 < uint64(bt) {
		bu = bt
		goto as
	}
	if bt < 0 {
		goto dv
	}
	bu = bt | int64(-9223372036854775807-1)
as:
	if 18442240474082181120 < uint64(bs) {
		bv = bs
		goto at
	}
	if bs < 0 {
		goto dw
	}
	bv = bs | int64(-9223372036854775807-1)
at:
	hP = base.B2i32(uint64(bu) < uint64(bv))
	if uint64(bu) < uint64(bv) {
		goto dx
	}
	gb = cH
dy:
	if uint64(bu) < uint64(bv) {
		goto dz
	}
	gc = bb
dA:
	cI = gc
	gd = gb
	goto dt
dv:
	bu = bt ^ -1
	goto as
dw:
	bv = bs ^ -1
	goto at
dx:
	gb = ga
	goto dy
dz:
	gc = bb + 8
	goto dA
du:
	ea = aw ^ -1
	goto ar
do:
	bw = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(bc)))
	if 18442240474082181120 < uint64(bx) {
		by = bx
		goto au
	}
	if bx < 0 {
		goto dB
	}
	by = bx | int64(-9223372036854775807-1)
au:
	if 18442240474082181120 < uint64(bw) {
		bz = bw
		goto av
	}
	if bw < 0 {
		goto dC
	}
	bz = bw | int64(-9223372036854775807-1)
av:
	hQ = base.B2i32(uint64(by) < uint64(bz))
	if uint64(by) < uint64(bz) {
		goto dD
	}
	gi = cN
dE:
	if uint64(by) < uint64(bz) {
		goto dF
	}
	gj = bc
dG:
	cO = gj
	gk = gi
	goto dp
dB:
	by = bx ^ -1
	goto au
dC:
	bz = bw ^ -1
	goto av
dD:
	gi = gh
	goto dE
dF:
	gj = bc + 8
	goto dG
dq:
	ec = ax ^ -1
	goto aq
cW:
	bA = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(bd)))
	if 18442240474082181120 < uint64(bB) {
		bC = bB
		goto aw
	}
	if bB < 0 {
		goto dH
	}
	bC = bB | int64(-9223372036854775807-1)
aw:
	if 18442240474082181120 < uint64(bA) {
		bD = bA
		goto ax
	}
	if bA < 0 {
		goto dI
	}
	bD = bA | int64(-9223372036854775807-1)
ax:
	hR = base.B2i32(uint64(bC) < uint64(bD))
	if uint64(bC) < uint64(bD) {
		goto dJ
	}
	gq = cT
dK:
	if uint64(bC) < uint64(bD) {
		goto dL
	}
	gr = bd
dM:
	cU = gr
	gs = gq
	goto cX
dH:
	bC = bB ^ -1
	goto aw
dI:
	bD = bA ^ -1
	goto ax
dJ:
	gq = gp
	goto dK
dL:
	gr = bd + 8
	goto dM
cY:
	ee = ay ^ -1
	goto aj
c1:
	E = gx
	cY = gw
	goto c8
c2:
	bG = bF ^ -1
	goto ak
c3:
	bH = bE ^ -1
	goto al
c4:
	gA = gy
	goto c5
c6:
	gB = gz
	goto c7
c9:
	*(*int64)(unsafe.Add(a, uint32(E))) = hn
	goto i
da:
	cq = P ^ -1
	goto am
db:
	ho = Q ^ -1
	hp = Q | int64(-9223372036854775807-1)
	if Q < 0 {
		goto dN
	}
	hq = hp
dO:
	if uint64(hq) <= uint64(cq) {
		goto i
	}
	if 0 <= Q {
		goto dP
	}
	c3 = E
	eh = P
	c5 = cb
	c6 = cc
	gH = c3
	hs = eh
	c4 = c5
	ce = c6
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(gH))) = hs
	if c4 == 0 {
		ab = ce
		goto f
	}
	gI = 1
	gJ = int32(uint32(c4-gI) >> (uint(gI) % 32))
	gK = c + gJ<<3
	aA = *(*int64)(unsafe.Add(a, uint32(gK)))
	if 18442240474082181120 < uint64(aA) {
		ei = aA
		goto ay
	}
	if aA < 0 {
		goto dR
	}
	ei = aA | int64(-9223372036854775807-1)
ay:
	if uint64(ei) < uint64(ho) {
		c3 = ce
		eh = aA
		c5 = gJ
		c6 = gK
		gH = c3
		hs = eh
		c4 = c5
		ce = c6
		goto dQ
	}
	ab = ce
	goto f
dN:
	hq = ho
	goto dO
dP:
	cZ = E
	ef = P
	c1 = cb
	c2 = cc
	gD = cZ
	hr = ef
	c0 = c1
	cd = c2
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(gD))) = hr
	if c0 == 0 {
		ab = cd
		goto f
	}
	gE = 1
	gF = int32(uint32(c0-gE) >> (uint(gE) % 32))
	gG = c + gF<<3
	az = *(*int64)(unsafe.Add(a, uint32(gG)))
	if 18442240474082181120 < uint64(az) {
		eg = az
		goto az
	}
	if az < 0 {
		goto dT
	}
	eg = az | int64(-9223372036854775807-1)
az:
	if uint64(eg) < uint64(hp) {
		cZ = cd
		ef = az
		c1 = gF
		c2 = gG
		gD = cZ
		hr = ef
		c0 = c1
		cd = c2
		goto dS
	}
	ab = cd
	goto f
dT:
	eg = az ^ -1
	goto az
dR:
	ei = aA ^ -1
	goto ay
dd:
	ek = aB ^ -1
	goto an
b6:
	u = *(*int64)(unsafe.Add(a, uint32(c)))
	i = *(*int64)(unsafe.Add(a, uint32(f)))
	if 18442240474082181120 < uint64(i) {
		el = i
		goto aA
	}
	if i < 0 {
		goto dU
	}
	el = i | int64(-9223372036854775807-1)
aA:
	v = *(*int64)(unsafe.Add(a, uint32(K)))
	if 18442240474082181120 < uint64(u) {
		em = u
		goto aB
	}
	if u < 0 {
		em = u ^ -1
		goto aB
	}
	em = u | int64(-9223372036854775807-1)
aB:
	if uint64(em) <= uint64(el) {
		goto dV
	}
	if 18442240474082181120 < uint64(v) {
		er = v
		goto aC
	}
	if v < 0 {
		er = v ^ -1
		goto aC
	}
	er = v | int64(-9223372036854775807-1)
aC:
	if 18442240474082181120 < uint64(i) {
		es = i
		goto aD
	}
	if i < 0 {
		es = i ^ -1
		goto aD
	}
	es = i | int64(-9223372036854775807-1)
aD:
	if uint64(er) < uint64(es) {
		goto dW
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	*(*int64)(unsafe.Add(a, uint32(f))) = u
	aE = *(*int64)(unsafe.Add(a, uint32(K)))
	if 18442240474082181120 < uint64(aE) {
		et = aE
		goto aE
	}
	if aE < 0 {
		goto dX
	}
	et = aE | int64(-9223372036854775807-1)
aE:
	if 18442240474082181120 < uint64(u) {
		eu = u
		goto aF
	}
	if u < 0 {
		eu = u ^ -1
		goto aF
	}
	eu = u | int64(-9223372036854775807-1)
aF:
	if uint64(eu) <= uint64(et) {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = aE
dY:
	*(*int64)(unsafe.Add(a, uint32(K))) = u
j:
	gP = 8
	bf = c + gP
	F = f - gP
	w = *(*int64)(unsafe.Add(a, uint32(bf)))
	j = *(*int64)(unsafe.Add(a, uint32(F)))
	if 18442240474082181120 < uint64(j) {
		ev = j
		goto aG
	}
	if j < 0 {
		goto dZ
	}
	ev = j | int64(-9223372036854775807-1)
aG:
	x = *(*int64)(unsafe.Add(a, uint32(b0)))
	if 18442240474082181120 < uint64(w) {
		ew = w
		goto aH
	}
	if w < 0 {
		ew = w ^ -1
		goto aH
	}
	ew = w | int64(-9223372036854775807-1)
aH:
	if uint64(ew) <= uint64(ev) {
		goto d0
	}
	if 18442240474082181120 < uint64(x) {
		eB = x
		goto aI
	}
	if x < 0 {
		eB = x ^ -1
		goto aI
	}
	eB = x | int64(-9223372036854775807-1)
aI:
	if 18442240474082181120 < uint64(j) {
		eC = j
		goto aJ
	}
	if j < 0 {
		eC = j ^ -1
		goto aJ
	}
	eC = j | int64(-9223372036854775807-1)
aJ:
	if uint64(eB) < uint64(eC) {
		goto d1
	}
	*(*int64)(unsafe.Add(a, uint32(bf))) = j
	*(*int64)(unsafe.Add(a, uint32(F))) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b0)))
	if 18442240474082181120 < uint64(aH) {
		eD = aH
		goto aK
	}
	if aH < 0 {
		goto d2
	}
	eD = aH | int64(-9223372036854775807-1)
aK:
	if 18442240474082181120 < uint64(w) {
		eE = w
		goto aL
	}
	if w < 0 {
		eE = w ^ -1
		goto aL
	}
	eE = w | int64(-9223372036854775807-1)
aL:
	if uint64(eE) <= uint64(eD) {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = aH
d3:
	*(*int64)(unsafe.Add(a, uint32(b0))) = w
k:
	bg = c + 16
	J = f + 8
	y = *(*int64)(unsafe.Add(a, uint32(bg)))
	k = *(*int64)(unsafe.Add(a, uint32(J)))
	if 18442240474082181120 < uint64(k) {
		eF = k
		goto aM
	}
	if k < 0 {
		goto d4
	}
	eF = k | int64(-9223372036854775807-1)
aM:
	z = *(*int64)(unsafe.Add(a, uint32(bZ)))
	if 18442240474082181120 < uint64(y) {
		eG = y
		goto aN
	}
	if y < 0 {
		eG = y ^ -1
		goto aN
	}
	eG = y | int64(-9223372036854775807-1)
aN:
	if uint64(eG) <= uint64(eF) {
		goto d5
	}
	if 18442240474082181120 < uint64(z) {
		eL = z
		goto aO
	}
	if z < 0 {
		eL = z ^ -1
		goto aO
	}
	eL = z | int64(-9223372036854775807-1)
aO:
	if 18442240474082181120 < uint64(k) {
		eM = k
		goto aP
	}
	if k < 0 {
		eM = k ^ -1
		goto aP
	}
	eM = k | int64(-9223372036854775807-1)
aP:
	if uint64(eL) < uint64(eM) {
		goto d6
	}
	*(*int64)(unsafe.Add(a, uint32(bg))) = k
	*(*int64)(unsafe.Add(a, uint32(J))) = y
	aK = *(*int64)(unsafe.Add(a, uint32(bZ)))
	if 18442240474082181120 < uint64(aK) {
		eN = aK
		goto aQ
	}
	if aK < 0 {
		goto d7
	}
	eN = aK | int64(-9223372036854775807-1)
aQ:
	if 18442240474082181120 < uint64(y) {
		eO = y
		goto aR
	}
	if y < 0 {
		eO = y ^ -1
		goto aR
	}
	eO = y | int64(-9223372036854775807-1)
aR:
	if uint64(eO) <= uint64(eN) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(J))) = aK
d8:
	*(*int64)(unsafe.Add(a, uint32(bZ))) = y
l:
	A = *(*int64)(unsafe.Add(a, uint32(F)))
	l = *(*int64)(unsafe.Add(a, uint32(f)))
	if 18442240474082181120 < uint64(l) {
		eP = l
		goto aS
	}
	if l < 0 {
		goto d9
	}
	eP = l | int64(-9223372036854775807-1)
aS:
	B = *(*int64)(unsafe.Add(a, uint32(J)))
	if 18442240474082181120 < uint64(A) {
		eQ = A
		goto aT
	}
	if A < 0 {
		eQ = A ^ -1
		goto aT
	}
	eQ = A | int64(-9223372036854775807-1)
aT:
	if uint64(eQ) <= uint64(eP) {
		goto ea
	}
	if 18442240474082181120 < uint64(B) {
		eV = B
		goto aU
	}
	if B < 0 {
		eV = B ^ -1
		goto aU
	}
	eV = B | int64(-9223372036854775807-1)
aU:
	if 18442240474082181120 < uint64(l) {
		eW = l
		goto aV
	}
	if l < 0 {
		eW = l ^ -1
		goto aV
	}
	eW = l | int64(-9223372036854775807-1)
aV:
	if uint64(eV) < uint64(eW) {
		goto eb
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = l
	*(*int64)(unsafe.Add(a, uint32(f))) = A
	aN = *(*int64)(unsafe.Add(a, uint32(J)))
	if 18442240474082181120 < uint64(aN) {
		eX = aN
		goto aW
	}
	if aN < 0 {
		goto ec
	}
	eX = aN | int64(-9223372036854775807-1)
aW:
	if 18442240474082181120 < uint64(A) {
		eY = A
		goto aX
	}
	if A < 0 {
		eY = A ^ -1
		goto aX
	}
	eY = A | int64(-9223372036854775807-1)
aX:
	if uint64(eY) <= uint64(eX) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = aN
ed:
	*(*int64)(unsafe.Add(a, uint32(J))) = A
m:
	hY = *(*int64)(unsafe.Add(a, uint32(c)))
	hZ = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = hZ
	*(*int64)(unsafe.Add(a, uint32(f))) = hY
	goto c
dU:
	el = i ^ -1
	goto aA
dV:
	if 18442240474082181120 < uint64(v) {
		en = v
		goto aY
	}
	if v < 0 {
		en = v ^ -1
		goto aY
	}
	en = v | int64(-9223372036854775807-1)
aY:
	if 18442240474082181120 < uint64(i) {
		eo = i
		goto aZ
	}
	if i < 0 {
		eo = i ^ -1
		goto aZ
	}
	eo = i | int64(-9223372036854775807-1)
aZ:
	if uint64(eo) <= uint64(en) {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = v
	*(*int64)(unsafe.Add(a, uint32(K))) = i
	aC = *(*int64)(unsafe.Add(a, uint32(c)))
	aD = *(*int64)(unsafe.Add(a, uint32(f)))
	if 18442240474082181120 < uint64(aD) {
		ep = aD
		goto a0
	}
	if aD < 0 {
		goto ee
	}
	ep = aD | int64(-9223372036854775807-1)
a0:
	if 18442240474082181120 < uint64(aC) {
		eq = aC
		goto a1
	}
	if aC < 0 {
		eq = aC ^ -1
		goto a1
	}
	eq = aC | int64(-9223372036854775807-1)
a1:
	if uint64(eq) <= uint64(ep) {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = aD
	*(*int64)(unsafe.Add(a, uint32(f))) = aC
	goto j
ee:
	ep = aD ^ -1
	goto a0
dW:
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	goto dY
dX:
	et = aE ^ -1
	goto aE
dZ:
	ev = j ^ -1
	goto aG
d0:
	if 18442240474082181120 < uint64(x) {
		ex = x
		goto a2
	}
	if x < 0 {
		ex = x ^ -1
		goto a2
	}
	ex = x | int64(-9223372036854775807-1)
a2:
	if 18442240474082181120 < uint64(j) {
		ey = j
		goto a3
	}
	if j < 0 {
		ey = j ^ -1
		goto a3
	}
	ey = j | int64(-9223372036854775807-1)
a3:
	if uint64(ey) <= uint64(ex) {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = x
	*(*int64)(unsafe.Add(a, uint32(b0))) = j
	aF = *(*int64)(unsafe.Add(a, uint32(bf)))
	aG = *(*int64)(unsafe.Add(a, uint32(F)))
	if 18442240474082181120 < uint64(aG) {
		ez = aG
		goto a4
	}
	if aG < 0 {
		goto ef
	}
	ez = aG | int64(-9223372036854775807-1)
a4:
	if 18442240474082181120 < uint64(aF) {
		eA = aF
		goto a5
	}
	if aF < 0 {
		eA = aF ^ -1
		goto a5
	}
	eA = aF | int64(-9223372036854775807-1)
a5:
	if uint64(eA) <= uint64(ez) {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(bf))) = aG
	*(*int64)(unsafe.Add(a, uint32(F))) = aF
	goto k
ef:
	ez = aG ^ -1
	goto a4
d1:
	*(*int64)(unsafe.Add(a, uint32(bf))) = x
	goto d3
d2:
	eD = aH ^ -1
	goto aK
d4:
	eF = k ^ -1
	goto aM
d5:
	if 18442240474082181120 < uint64(z) {
		eH = z
		goto a6
	}
	if z < 0 {
		eH = z ^ -1
		goto a6
	}
	eH = z | int64(-9223372036854775807-1)
a6:
	if 18442240474082181120 < uint64(k) {
		eI = k
		goto a7
	}
	if k < 0 {
		eI = k ^ -1
		goto a7
	}
	eI = k | int64(-9223372036854775807-1)
a7:
	if uint64(eI) <= uint64(eH) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(J))) = z
	*(*int64)(unsafe.Add(a, uint32(bZ))) = k
	aI = *(*int64)(unsafe.Add(a, uint32(bg)))
	aJ = *(*int64)(unsafe.Add(a, uint32(J)))
	if 18442240474082181120 < uint64(aJ) {
		eJ = aJ
		goto a8
	}
	if aJ < 0 {
		goto eg
	}
	eJ = aJ | int64(-9223372036854775807-1)
a8:
	if 18442240474082181120 < uint64(aI) {
		eK = aI
		goto a9
	}
	if aI < 0 {
		eK = aI ^ -1
		goto a9
	}
	eK = aI | int64(-9223372036854775807-1)
a9:
	if uint64(eK) <= uint64(eJ) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(bg))) = aJ
	*(*int64)(unsafe.Add(a, uint32(J))) = aI
	goto l
eg:
	eJ = aJ ^ -1
	goto a8
d6:
	*(*int64)(unsafe.Add(a, uint32(bg))) = z
	goto d8
d7:
	eN = aK ^ -1
	goto aQ
d9:
	eP = l ^ -1
	goto aS
ea:
	if 18442240474082181120 < uint64(B) {
		eR = B
		goto ba
	}
	if B < 0 {
		eR = B ^ -1
		goto ba
	}
	eR = B | int64(-9223372036854775807-1)
ba:
	if 18442240474082181120 < uint64(l) {
		eS = l
		goto bb
	}
	if l < 0 {
		eS = l ^ -1
		goto bb
	}
	eS = l | int64(-9223372036854775807-1)
bb:
	if uint64(eS) <= uint64(eR) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = B
	*(*int64)(unsafe.Add(a, uint32(J))) = l
	aL = *(*int64)(unsafe.Add(a, uint32(F)))
	aM = *(*int64)(unsafe.Add(a, uint32(f)))
	if 18442240474082181120 < uint64(aM) {
		eT = aM
		goto bc
	}
	if aM < 0 {
		goto eh
	}
	eT = aM | int64(-9223372036854775807-1)
bc:
	if 18442240474082181120 < uint64(aL) {
		eU = aL
		goto bd
	}
	if aL < 0 {
		eU = aL ^ -1
		goto bd
	}
	eU = aL | int64(-9223372036854775807-1)
bd:
	if uint64(eU) <= uint64(eT) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = aM
	*(*int64)(unsafe.Add(a, uint32(f))) = aL
	goto m
eh:
	eT = aM ^ -1
	goto bc
eb:
	*(*int64)(unsafe.Add(a, uint32(F))) = B
	goto ed
ec:
	eX = aN ^ -1
	goto aW
b7:
	eZ = n ^ -1
	goto u
b8:
	if 18442240474082181120 < uint64(D) {
		e1 = D
		goto be
	}
	if D < 0 {
		e1 = D ^ -1
		goto be
	}
	e1 = D | int64(-9223372036854775807-1)
be:
	if 18442240474082181120 < uint64(n) {
		e2 = n
		goto bf
	}
	if n < 0 {
		e2 = n ^ -1
		goto bf
	}
	e2 = n | int64(-9223372036854775807-1)
bf:
	if uint64(e2) <= uint64(e1) {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	*(*int64)(unsafe.Add(a, uint32(K))) = n
	aO = *(*int64)(unsafe.Add(a, uint32(f)))
	aP = *(*int64)(unsafe.Add(a, uint32(c)))
	if 18442240474082181120 < uint64(aP) {
		e3 = aP
		goto bg
	}
	if aP < 0 {
		goto ei
	}
	e3 = aP | int64(-9223372036854775807-1)
bg:
	if 18442240474082181120 < uint64(aO) {
		e4 = aO
		goto bh
	}
	if aO < 0 {
		e4 = aO ^ -1
		goto bh
	}
	e4 = aO | int64(-9223372036854775807-1)
bh:
	if uint64(e4) <= uint64(e3) {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = aP
	*(*int64)(unsafe.Add(a, uint32(c))) = aO
	goto c
ei:
	e3 = aP ^ -1
	goto bg
b9:
	*(*int64)(unsafe.Add(a, uint32(f))) = D
	goto cb
ca:
	e7 = aQ ^ -1
	goto y
bi:
	cs = ft
	bX = aV
	bY = aW
	T = ci
	U = g4
	bk = 0
	goto n
ej:
	g3 = e
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = g3 - 8
	bW = *(*int64)(unsafe.Add(a, uint32(dt)))
	if 18442240474082181120 < uint64(bW) {
		fz = bW
		goto bj
	}
	if bW < 0 {
		goto el
	}
	fz = bW | int64(-9223372036854775807-1)
bj:
	if uint64(aW) <= uint64(fz) {
		g3 = dt
		goto ek
	}
	g4 = dt
	goto bi
bk:
	ck = e
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ck) <= uint32(cj) {
		cs = fv
		bX = fw
		bY = fx
		T = cj
		U = ck
		bk = dr
		goto n
	}
	ds = ck - 8
	bV = *(*int64)(unsafe.Add(a, uint32(ds)))
	if 18442240474082181120 < uint64(bV) {
		fy = bV
		goto bl
	}
	if bV < 0 {
		goto en
	}
	fy = bV | int64(-9223372036854775807-1)
bl:
	if uint64(hG) <= uint64(fy) {
		ck = ds
		goto em
	}
	cs = fv
	bX = fw
	bY = fx
	T = cj
	U = ds
	bk = dr
	goto n
A:
	hU = base.B2i32(0 <= d)
	if 0 <= d {
		goto eo
	}
	g1 = c
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = g1 + 8
	aY = *(*int64)(unsafe.Add(a, uint32(dp)))
	if 18442240474082181120 < uint64(aY) {
		fs = aY
		goto bm
	}
	if aY < 0 {
		goto eq
	}
	fs = aY | int64(-9223372036854775807-1)
bm:
	if uint64(fs) < uint64(aW) {
		g1 = dp
		goto ep
	}
	ft = aY
	ci = dp
er:
	if ci-8 != c {
		goto es
	}
	if d < 0 {
		goto et
	}
	hF = aV
eu:
	fv = ft
	fw = aV
	hG = hF
	fx = aW
	cj = ci
	dr = 0
	goto bk
b:
	if uint32(o) < uint32(e) {
		goto ev
	}
	cg = e
ew:
	if uint32(o) < uint32(cg) {
		goto ex
	}
	dm = o
ey:
	dn = dm - 8
	if dn != c {
		goto ez
	}
eA:
	*(*int64)(unsafe.Add(a, uint32(dn))) = d
	ct = dm
	cu = bh
	a6 = 0
	goto p
eB:
	ae = c + 8
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(ae) {
		o = ae
		goto b
	}
	bS = *(*int64)(unsafe.Add(a, uint32(ae)))
	if 18442240474082181120 < uint64(bS) {
		fk = bS
		goto bn
	}
	if bS < 0 {
		goto eD
	}
	fk = bS | int64(-9223372036854775807-1)
bn:
	if uint64(fk) <= uint64(bK) {
		ae = ae + 8
		goto eC
	}
	o = ae
	goto b
eE:
	if 18442240474082181121 <= uint64(d) {
		goto eF
	}
	if 0 <= d {
		goto eG
	}
	gU = c
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = gU + 8
	bR = *(*int64)(unsafe.Add(a, uint32(dg)))
	if 18442240474082181120 < uint64(bR) {
		fj = bR
		goto bo
	}
	if bR < 0 {
		goto eI
	}
	fj = bR | int64(-9223372036854775807-1)
bo:
	if uint64(fj) <= uint64(bL) {
		gU = dg
		goto eH
	}
	o = dg
	goto b
eJ:
	fd = d
	fe = d ^ -1
	goto cd
cc:
	bI = *(*int64)(unsafe.Add(a, uint32(c-8)))
	if 18442240474082181120 < uint64(bI) {
		cr = bI
		goto bp
	}
	if bI < 0 {
		goto eK
	}
	cr = bI | int64(-9223372036854775807-1)
bp:
	hT = base.B2i32(18442240474082181120 < uint64(d))
	if hT == 0 {
		goto eL
	}
	if uint64(cr) < uint64(d) {
		goto eJ
	}
	hw = d
eM:
	bJ = *(*int64)(unsafe.Add(a, uint32(K)))
	if 18442240474082181120 < uint64(bJ) {
		fa = bJ
		goto bq
	}
	if bJ < 0 {
		goto eN
	}
	fa = bJ | int64(-9223372036854775807-1)
bq:
	bK = d | int64(-9223372036854775807-1)
	bL = d ^ -1
	if uint64(hw) < uint64(fa) {
		goto eE
	}
	if 18442240474082181121 <= uint64(d) {
		goto eO
	}
	if 0 <= d {
		goto eB
	}
	ad = c + 8
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(ad) {
		o = ad
		goto b
	}
	bN = *(*int64)(unsafe.Add(a, uint32(ad)))
	if 18442240474082181120 < uint64(bN) {
		fc = bN
		goto br
	}
	if bN < 0 {
		goto eQ
	}
	fc = bN | int64(-9223372036854775807-1)
br:
	if uint64(fc) <= uint64(bL) {
		ad = ad + 8
		goto eP
	}
	o = ad
	goto b
eK:
	cr = bI ^ -1
	goto bp
eL:
	hu = d ^ -1
	hv = d | int64(-9223372036854775807-1)
	if d < 0 {
		goto eR
	}
	e9 = hv
eS:
	if uint64(e9) <= uint64(cr) {
		hw = e9
		goto eM
	}
	aV = hv
	aW = hu
	goto A
eR:
	e9 = hu
	goto eS
eN:
	fa = bJ ^ -1
	goto bq
eO:
	ac = c + 8
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(ac) {
		o = ac
		goto b
	}
	bM = *(*int64)(unsafe.Add(a, uint32(ac)))
	if 18442240474082181120 < uint64(bM) {
		fb = bM
		goto bs
	}
	if bM < 0 {
		goto eU
	}
	fb = bM | int64(-9223372036854775807-1)
bs:
	if uint64(fb) <= uint64(d) {
		ac = ac + 8
		goto eT
	}
	o = ac
	goto b
eU:
	fb = bM ^ -1
	goto bs
eQ:
	fc = bN ^ -1
	goto br
cf:
	ff = V ^ -1
	goto B
cg:
	fv = V
	fw = fd
	hG = d
	fx = fe
	cj = gQ
	dr = 1
	goto bk
ci:
	fg = bO ^ -1
	goto C
eF:
	gS = c
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = gS + 8
	bP = *(*int64)(unsafe.Add(a, uint32(de)))
	if 18442240474082181120 < uint64(bP) {
		fh = bP
		goto bt
	}
	if bP < 0 {
		goto eW
	}
	fh = bP | int64(-9223372036854775807-1)
bt:
	if uint64(fh) <= uint64(d) {
		gS = de
		goto eV
	}
	o = de
	goto b
eW:
	fh = bP ^ -1
	goto bt
eG:
	gT = c
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = gT + 8
	bQ = *(*int64)(unsafe.Add(a, uint32(df)))
	if 18442240474082181120 < uint64(bQ) {
		fi = bQ
		goto bu
	}
	if bQ < 0 {
		goto eY
	}
	fi = bQ | int64(-9223372036854775807-1)
bu:
	if uint64(fi) <= uint64(bK) {
		gT = df
		goto eX
	}
	o = df
	goto b
eY:
	fi = bQ ^ -1
	goto bu
eI:
	fj = bR ^ -1
	goto bo
eD:
	fk = bS ^ -1
	goto bn
ev:
	if d < 0 {
		goto eZ
	}
	hz = bK
e0:
	if 18442240474082181120 < uint64(d) {
		goto e1
	}
	hA = hz
e2:
	gV = e
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = gV - 8
	bT = *(*int64)(unsafe.Add(a, uint32(dh)))
	if 18442240474082181120 < uint64(bT) {
		fl = bT
		goto bv
	}
	if bT < 0 {
		goto e4
	}
	fl = bT | int64(-9223372036854775807-1)
bv:
	if uint64(hA) < uint64(fl) {
		gV = dh
		goto e3
	}
	cg = dh
	goto ew
eZ:
	hz = bL
	goto e0
e1:
	hA = d
	goto e2
e4:
	fl = bT ^ -1
	goto bv
ex:
	if d < 0 {
		goto e5
	}
	hB = bK
e6:
	if 18442240474082181120 < uint64(d) {
		goto e7
	}
	hC = hB
e8:
	h0 = *(*int64)(unsafe.Add(a, uint32(cg)))
	h1 = *(*int64)(unsafe.Add(a, uint32(o)))
	bi = o
	hD = h1
	hE = h0
	di = cg
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(bi))) = hE
	*(*int64)(unsafe.Add(a, uint32(di))) = hD
	if 18442240474082181121 <= uint64(d) {
		goto fa
	}
	if 0 <= d {
		goto fb
	}
	gY = bi
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = gY + 8
	aT = *(*int64)(unsafe.Add(a, uint32(dl)))
	if 18442240474082181120 < uint64(aT) {
		fo = aT
		goto bw
	}
	if aT < 0 {
		goto fd
	}
	fo = aT | int64(-9223372036854775807-1)
bw:
	if uint64(fo) <= uint64(bL) {
		gY = dl
		goto fc
	}
	bj = dl
	fp = aT
bx:
	gZ = di
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = gZ - 8
	aU = *(*int64)(unsafe.Add(a, uint32(ch)))
	if 18442240474082181120 < uint64(aU) {
		fq = aU
		goto by
	}
	if aU < 0 {
		goto ff
	}
	fq = aU | int64(-9223372036854775807-1)
by:
	if uint64(hC) < uint64(fq) {
		gZ = ch
		goto fe
	}
	if uint32(bj) < uint32(ch) {
		bi = bj
		hD = fp
		hE = aU
		di = ch
		goto e9
	}
	dm = bj
	goto ey
e5:
	hB = bL
	goto e6
e7:
	hC = d
	goto e8
fa:
	gW = bi
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = gW + 8
	aR = *(*int64)(unsafe.Add(a, uint32(dj)))
	if 18442240474082181120 < uint64(aR) {
		fm = aR
		goto bz
	}
	if aR < 0 {
		goto fh
	}
	fm = aR | int64(-9223372036854775807-1)
bz:
	if uint64(fm) <= uint64(d) {
		gW = dj
		goto fg
	}
	bj = dj
	fp = aR
	goto bx
fh:
	fm = aR ^ -1
	goto bz
fb:
	gX = bi
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = gX + 8
	aS = *(*int64)(unsafe.Add(a, uint32(dk)))
	if 18442240474082181120 < uint64(aS) {
		fn = aS
		goto bA
	}
	if aS < 0 {
		goto fj
	}
	fn = aS | int64(-9223372036854775807-1)
bA:
	if uint64(fn) <= uint64(bK) {
		gX = dk
		goto fi
	}
	bj = dk
	fp = aS
	goto bx
fj:
	fn = aS ^ -1
	goto bA
fd:
	fo = aT ^ -1
	goto bw
ff:
	fq = aU ^ -1
	goto by
ez:
	h2 = *(*int64)(unsafe.Add(a, uint32(dn)))
	*(*int64)(unsafe.Add(a, uint32(c))) = h2
	goto eA
eo:
	g0 = c
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = g0 + 8
	aX = *(*int64)(unsafe.Add(a, uint32(do)))
	if 18442240474082181120 < uint64(aX) {
		fr = aX
		goto bB
	}
	if aX < 0 {
		goto fl
	}
	fr = aX | int64(-9223372036854775807-1)
bB:
	if uint64(fr) < uint64(aV) {
		g0 = do
		goto fk
	}
	ft = aX
	ci = do
	goto er
fl:
	fr = aX ^ -1
	goto bB
eq:
	fs = aY ^ -1
	goto bm
es:
	if hU == 0 {
		goto ej
	}
	g2 = e
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = g2 - 8
	bU = *(*int64)(unsafe.Add(a, uint32(dq)))
	if 18442240474082181120 < uint64(bU) {
		fu = bU
		goto bC
	}
	if bU < 0 {
		goto fn
	}
	fu = bU | int64(-9223372036854775807-1)
bC:
	if uint64(aV) <= uint64(fu) {
		g2 = dq
		goto fm
	}
	g4 = dq
	goto bi
fn:
	fu = bU ^ -1
	goto bC
et:
	hF = aW
	goto eu
en:
	fy = bV ^ -1
	goto bl
el:
	fz = bW ^ -1
	goto bj
cj:
	if d < 0 {
		goto fo
	}
	hH = bX
fp:
	if bk != 0 {
		goto fq
	}
	hI = hH
fr:
	h3 = *(*int64)(unsafe.Add(a, uint32(U)))
	bl = T
	hJ = cs
	hK = h3
	du = U
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(bl))) = hK
	*(*int64)(unsafe.Add(a, uint32(du))) = hJ
	if bk != 0 {
		goto ft
	}
	if 0 <= d {
		goto fu
	}
	g7 = bl
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = g7 + 8
	a1 = *(*int64)(unsafe.Add(a, uint32(dx)))
	if 18442240474082181120 < uint64(a1) {
		fC = a1
		goto bD
	}
	if a1 < 0 {
		goto fw
	}
	fC = a1 | int64(-9223372036854775807-1)
bD:
	if uint64(fC) < uint64(bY) {
		g7 = dx
		goto fv
	}
	bm = dx
	fD = a1
bE:
	g8 = du
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = g8 - 8
	a2 = *(*int64)(unsafe.Add(a, uint32(cl)))
	if 18442240474082181120 < uint64(a2) {
		fE = a2
		goto bF
	}
	if a2 < 0 {
		goto fy
	}
	fE = a2 | int64(-9223372036854775807-1)
bF:
	if uint64(hI) <= uint64(fE) {
		g8 = cl
		goto fx
	}
	if uint32(bm) < uint32(cl) {
		bl = bm
		hJ = fD
		hK = a2
		du = cl
		goto fs
	}
	bn = bm
	goto ck
fo:
	hH = bY
	goto fp
fq:
	hI = d
	goto fr
ft:
	g5 = bl
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = g5 + 8
	aZ = *(*int64)(unsafe.Add(a, uint32(dv)))
	if 18442240474082181120 < uint64(aZ) {
		fA = aZ
		goto bG
	}
	if aZ < 0 {
		goto fA
	}
	fA = aZ | int64(-9223372036854775807-1)
bG:
	if uint64(fA) < uint64(d) {
		g5 = dv
		goto fz
	}
	bm = dv
	fD = aZ
	goto bE
fA:
	fA = aZ ^ -1
	goto bG
fu:
	g6 = bl
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = g6 + 8
	a0 = *(*int64)(unsafe.Add(a, uint32(dw)))
	if 18442240474082181120 < uint64(a0) {
		fB = a0
		goto bH
	}
	if a0 < 0 {
		goto fC
	}
	fB = a0 | int64(-9223372036854775807-1)
bH:
	if uint64(fB) < uint64(bX) {
		g6 = dw
		goto fB
	}
	bm = dw
	fD = a0
	goto bE
fC:
	fB = a0 ^ -1
	goto bH
fw:
	fC = a1 ^ -1
	goto bD
fy:
	fE = a2 ^ -1
	goto bF
cl:
	h4 = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(c))) = h4
	goto cm
cn:
	m.StepsLeft = b - 1
	g9 = Fn6391(m, c, af)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hV = Fn6391(m, bn, e)
	a = m.M
	b = m.StepsLeft
	if hV != 0 {
		goto fD
	}
	if g9 != 0 {
		c = bn
		cv = bh
		goto bN
	}
	goto co
fD:
	if g9 == 0 {
		fK = c
		e = af
		fL = bh
		fM = a6
		goto bM
	}
	goto a
b0:
	fF = H ^ -1
	goto s
b1:
	fG = R ^ -1
	goto t
b2:
	if 18442240474082181121 <= uint64(H) {
		goto fE
	}
	if H < 0 {
		goto fF
	}
	co = ag
	hN = R
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(co))) = hN
	a5 = *(*int64)(unsafe.Add(a, uint32(co-16)))
	if 18442240474082181120 < uint64(a5) {
		fJ = a5
		goto bI
	}
	if a5 < 0 {
		goto fH
	}
	fJ = a5 | int64(-9223372036854775807-1)
bI:
	hc = co - 8
	if uint64(H|int64(-9223372036854775807-1)) < uint64(fJ) {
		co = hc
		hN = a5
		goto fG
	}
	dB = hc
bJ:
	*(*int64)(unsafe.Add(a, uint32(dB))) = H
	goto b3
fE:
	cm = ag
	hL = R
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(cm))) = hL
	a3 = *(*int64)(unsafe.Add(a, uint32(cm-16)))
	if 18442240474082181120 < uint64(a3) {
		fH = a3
		goto bK
	}
	if a3 < 0 {
		goto fJ
	}
	fH = a3 | int64(-9223372036854775807-1)
bK:
	ha = cm - 8
	if uint64(H) < uint64(fH) {
		cm = ha
		hL = a3
		goto fI
	}
	dB = ha
	goto bJ
fJ:
	fH = a3 ^ -1
	goto bK
fF:
	cn = ag
	hM = R
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(cn))) = hM
	a4 = *(*int64)(unsafe.Add(a, uint32(cn-16)))
	if 18442240474082181120 < uint64(a4) {
		fI = a4
		goto bL
	}
	if a4 < 0 {
		goto fL
	}
	fI = a4 | int64(-9223372036854775807-1)
bL:
	hb = cn - 8
	if uint64(H^-1) < uint64(fI) {
		cn = hb
		hM = a4
		goto fK
	}
	dB = hb
	goto bJ
fL:
	fI = a4 ^ -1
	goto bL
fH:
	fJ = a5 ^ -1
	goto bI
}
func Fn6834(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var pE, c, eb, w, ct, pF, gG, cu, u, ec, gH, ag, pG, gI, gJ, ed int32
	var ah, cv, gK, pH, ee, gL, gM, pI, gN, gO, cw, bn, bo, gP, ef, eg int32
	var gQ, pJ, d, gR, pK, bp, aY, gS, gT, gU, gV, pL, eh, pM, gW, pN int32
	var pO, gX, pP, gY, cx, gZ, g0, pQ, pR, aZ, D, ei, g1, ai, pS, g2 int32
	var g3, ej, aj, cy, g4, pT, ek, g5, g6, pU, g7, g8, cz, bq, br, g9 int32
	var el, em, ha, pV, e, hb, pW, bs, a0, hc, hd, he, hf, pX, en, pY int32
	var hg, pZ, p0, hh, p1, hi, cA, hj, hk, p2, p3, eo, hl, ak, p4, hm int32
	var hn, ep, al, cB, ho, p5, eq, hp, hq, p6, hr, hs, cC, bt, bu, ht int32
	var er, es, hu, p7, f, hv, p8, bv, a1, hw, hx, hy, hz, p9, et, qa int32
	var hA, qb, qc, hB, qd, hC, cD, hD, hE, qe, qf, qg, qh, qi, eu, hF int32
	var am, qj, hG, hH, ev, an, cE, hI, qk, ew, hJ, hK, ql, hL, hM, cF int32
	var bw, bx, hN, ex, ey, hO, qm, g, hP, qn, by, a2, hQ, hR, hS, hT int32
	var qo, ez, qp, hU, qq, qr, hV, qs, hW, cG, hX, hY, qt, qu, Y, T int32
	var qv, E, F, a3, G, cH, hZ, a4, h0, h1, qw, h2, qx, qy, qz, eA int32
	var eB, h3, h4, eC, h5, h6, qA, h7, h8, h9, cI, qB, ia, ib, ic, id int32
	var ie, ig, qC, qD, ih, qE, ii, qF, qG, cJ, qH, qI, ij, ik, qJ, qK int32
	var qL, il, qM, im, qN, cK, qO, qP, in, qQ, qR, qS, qT, eD, io, ao int32
	var qU, ip, iq, eE, ap, cL, ir, qV, eF, is, it, qW, iu, iv, cM, bz int32
	var bA, iw, eG, eH, ix, qX, h, iy, qY, bB, a5, iz, iA, iB, iC, qZ int32
	var eI, q0, iD, q1, q2, iE, q3, iF, cN, iG, iH, q4, q5, Z, a6, q6 int32
	var H, cO, iI, q7, q8, iJ, iK, q9, ra, rb, iL, rc, iM, rd, cP, re int32
	var rf, iN, rg, rh, ri, eJ, iO, aq, rj, iP, iQ, eK, ar, cQ, iR, rk int32
	var eL, iS, iT, rl, iU, iV, cR, bC, bD, iW, eM, eN, iX, rm, i, iY int32
	var rn, bE, a7, iZ, i0, i1, i2, ro, eO, rp, i3, rq, rr, i4, rs, i5 int32
	var cS, i6, i7, rt, ru, aa, bF, rv, I, cT, i8, rw, rx, i9, ja, ry int32
	var rz, rA, jb, rB, jc, rC, cU, rD, rE, jd, cV, rF, x, je, eP, jf int32
	var as, rG, jg, jh, eQ, at, cW, ji, rH, eR, jj, jk, rI, jl, jm, cX int32
	var bG, bH, jn, eS, eT, jo, rJ, j, jp, rK, bI, a8, jq, jr, js, jt int32
	var rL, eU, rM, ju, rN, rO, jv, rP, jw, cY, jx, jy, rQ, rR, cZ, rS int32
	var c0, rT, c1, B, eV, jz, eW, rU, jA, rV, ab, eX, jB, rW, J, jC int32
	var c2, jD, jE, rX, eY, rY, jF, jG, rZ, r0, r1, jH, r2, jI, r3, c3 int32
	var r4, r5, jJ, jK, bJ, bK, jL, jM, jN, eZ, jO, e0, e1, e2, bL, r6 int32
	var v, jP, c4, e3, r7, jQ, jR, e4, r8, r9, jS, e5, a9, jT, jU, sa int32
	var e6, jV, jW, sb, e7, e8, jX, e9, fa, sc, sd, se, ac, fb, jY, sf int32
	var K, jZ, c5, j0, j1, sg, fc, sh, j2, j3, si, sj, sk, j4, sl, j5 int32
	var sm, c6, sn, so, fd, fe, j6, au, sp, j7, j8, ff, av, c7, j9, sq int32
	var fg, ka, kb, sr, kc, kd, c8, bM, bN, ke, fh, fi, kf, ss, k, kg int32
	var st, bO, ba, kh, ki, kj, kk, su, fj, sv, kl, sw, sx, km, sy, kn int32
	var c9, ko, kp, sz, sA, sB, aQ, sC, ad, sD, da, fk, kq, aw, sE, kr int32
	var ks, fl, ax, db, kt, sF, fm, ku, kv, sG, kw, kx, dc, bP, bQ, ky int32
	var fn, fo, kz, sH, l, kA, sI, bR, bb, kB, kC, kD, kE, sJ, fp, sK int32
	var kF, sL, sM, kG, sN, kH, dd, kI, kJ, sO, sP, fq, de, sQ, kK, kL int32
	var fr, ay, kM, df, sR, fs, kN, kO, sS, kP, kQ, dg, bS, bT, kR, kS int32
	var kT, kU, dh, sT, kV, kW, aR, sU, aS, sV, L, bU, bV, sW, kX, sX int32
	var sY, ft, az, fu, kY, kZ, k0, k1, di, k2, sZ, k3, U, s0, s1, s2 int32
	var s3, s4, s5, s6, s7, s8, ae, fv, k4, s9, N, k5, dj, k6, k7, ta int32
	var fw, tb, k8, k9, tc, td, te, la, tf, lb, tg, dk, th, ti, fx, dl int32
	var tj, lc, ld, fy, aA, le, dm, tk, fz, lf, lg, tl, lh, li, dn, bW int32
	var bX, lj, lk, ll, fA, do, tm, lm, ln, fB, aB, lo, dp, tn, fC, lp int32
	var lq, to, lr, ls, dq, bY, bZ, lt, lu, lv, fD, lw, aC, tp, lx, ly int32
	var fE, aD, dr, lz, tq, fF, lA, lB, tr, lC, lD, ds, b0, b1, lE, fG int32
	var fH, lF, ts, n, lG, tt, b2, bc, lH, lI, lJ, lK, tu, fI, tv, lL int32
	var tw, tx, lM, ty, lN, dt, lO, lP, tz, tA, lQ, aT, lR, fJ, fK, fL int32
	var du, fM, dv, lS, lT, aU, b3, dw, fN, lU, A, aE, O, lV, b4, dx int32
	var lW, bd, lX, lY, tB, lZ, tC, tD, tE, fO, fP, l1, l2, fQ, l3, l4 int32
	var tF, l5, l6, l7, dy, tG, l8, l9, ma, mb, mc, md, tH, tI, me, tJ int32
	var mf, tK, tL, dz, P, Q, aV, dA, mg, be, mh, mi, tM, mj, tN, tO int32
	var tP, fR, fS, mk, ml, fT, mm, mn, tQ, mo, mp, mq, dB, tR, mr, ms int32
	var mt, mu, mv, mw, tS, tT, mx, tU, my, tV, tW, dC, tX, fU, tY, mz int32
	var mA, tZ, t0, t1, mB, t2, t3, dD, t4, t5, fV, mC, aF, t6, mD, mE int32
	var fW, aG, dE, mF, t7, fX, mG, mH, t8, mI, mJ, dF, b5, b6, mK, fY int32
	var fZ, mL, t9, o, mM, ua, b7, bf, mN, mO, mP, mQ, ub, f0, uc, mR int32
	var ud, ue, mS, uf, mT, dG, mU, mV, ug, uh, mW, dH, f1, ui, mX, uj int32
	var f2, mY, bg, mZ, b8, m0, uk, b9, m1, m2, ul, um, un, uo, m3, m4 int32
	var up, uq, m5, ur, f3, us, m6, f4, m7, ut, uu, m8, m9, uv, uw, ca int32
	var ux, uy, z, aH, dI, na, f5, C, nb, nc, uz, uA, uB, uC, cb, uD int32
	var nd, uE, ne, nf, uF, uG, uH, dJ, R, aW, S, aX, dK, ng, bh, nh int32
	var ni, uI, nj, uJ, uK, uL, f6, f7, nk, nl, f8, nm, nn, uM, no, np int32
	var nq, dL, uN, nr, ns, nt, nu, nv, nw, uO, uP, nx, uQ, ny, uR, uS int32
	var dM, uT, f9, uU, nz, nA, uV, uW, uX, nB, uY, uZ, dN, u0, u1, ga int32
	var nC, aI, u2, nD, nE, gb, aJ, dO, nF, u3, gc, nG, nH, u4, nI, nJ int32
	var dP, cc, cd, nK, gd, ge, nL, u5, p, nM, u6, ce, bi, nN, nO, nP int32
	var nQ, u7, gf, u8, nR, u9, va, nS, vb, nT, dQ, nU, nV, vc, vd, cf int32
	var nW, cg, nX, nY, ch, nZ, n0, ci, n1, n2, cj, n3, n4, n5, dR, n6 int32
	var dS, n7, dT, n8, bj, gg, n9, aK, ve, oa, ob, gh, aL, dU, oc, vf int32
	var gi, od, oe, vg, of, og, dV, ck, cl, oh, gj, gk, oi, vh, q, oj int32
	var vi, cm, bk, ok, ol, om, on, vj, gl, vk, oo, vl, vm, op, vn, oq int32
	var dW, or, os, vo, vp, gm, ot, aM, vq, ou, ov, gn, aN, dX, ow, vr int32
	var gp, ox, oy, vs, oz, oA, dY, cn, co, oB, gq, gr, oC, vt, r, oD int32
	var vu, cp, bl, oE, oF, oG, oH, vv, gs, vw, oI, vx, vy, oJ, vz, oK int32
	var dZ, oL, oM, vA, vB, gt, gu, gv, gw, af, vC, oN, vD, vE, vF, oO int32
	var vG, vH, oP, vI, vJ, vK, oQ, vL, vM, d0, d1, d2, gx, d3, d4, gy int32
	var oR, aO, vN, oS, oT, gz, aP, d5, oU, vO, gA, oV, oW, vP, oX, oY int32
	var d6, cq, cr, oZ, gB, gC, o0, vQ, s, o1, vR, cs, bm, o2, o3, o4 int32
	var o5, vS, gD, vT, o6, vU, vV, o7, vW, o8, d7, o9, pa, vX, vY, y int32
	var vZ, pb, pc, pd, t int32
	var pe, pf, pg, ph, pi, pj, pk, pl, pm, gE, gF, pn, po, pp, pq, pr int64
	var ps, pt, pu, pv int64
	var pw, V, px, py, d8, pz, d9, v0, v1, pA, W, pB, v2, pC, ea, X float64
	var pD float64
	_ = sZ
	pE = m.G0
	c = pE - 128
	m.G0 = c
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(w) <= uint32(eb) {
		u = eb
		goto X
	}
	ct = eb
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pF = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	gG = pF - 9
	if base.B2i32(23 < uint32(gG))|base.B2i32(int32(1)<<(uint(gG)%32)&8388627 == 0) != 0 {
		u = ct
		goto X
	}
	cu = ct + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cu
	if uint32(cu) < uint32(w) {
		ct = cu
		goto aS
	}
	u = cu
X:
	if uint32(w) <= uint32(u) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	switch aZ - 34 {
	case 0:
		goto aU
	default:
	case 10:
		goto aV
	case 11, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23:
		goto aW
	case 24:
		goto aX
	case 57:
		goto aY
	case 59:
		goto aZ
	case 68:
		goto a0
	case 76:
		goto a1
	case 82:
		goto a2
	case 89:
		goto a3
	case 91:
		goto a4
	}
	eo = 1
	hl = 12
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p4 = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	if p4 == eo {
		t = hl
		goto a
	}
	hm = 1
	hn = *(*int32)(unsafe.Add(a, uint32(ak)+176))
	ep = *(*int32)(unsafe.Add(a, uint32(ak)+172))
	if uint32(hn) < uint32(ep) {
		goto a5
	}
	er = hm
	es = eo
a6:
	hu = 8459872
	p7 = m.G0
	f = p7 - 224
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = es
	hv = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, f+213, hv, f+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = er
	m.StepsLeft = b - 1
	Fn2728(m, f+202, hv, f+32)
	a = m.M
	b = m.StepsLeft
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if p8 == 1 {
		goto a7
	}
	qf = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hu
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = f + 213
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 202
	m.StepsLeft = b - 1
	Fn1069(m, qf, 87, f+16)
	a = m.M
	b = m.StepsLeft
a8:
	m.G0 = f + 224
	t = hl
a:
	m.G0 = c + 128
	m.StepsLeft = b
	return t
aT:
	ec = 1
	gH = 12
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pG = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if pG == ec {
		t = gH
		goto a
	}
	gI = 1
	gJ = *(*int32)(unsafe.Add(a, uint32(ag)+176))
	ed = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	if uint32(gJ) < uint32(ed) {
		goto a9
	}
	ef = gI
	eg = ec
ba:
	gQ = 8536476
	pJ = m.G0
	d = pJ - 224
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eg
	gR = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, d+213, gR, d+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ef
	m.StepsLeft = b - 1
	Fn2728(m, d+202, gR, d+32)
	a = m.M
	b = m.StepsLeft
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if pK == 1 {
		goto bb
	}
	pR = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = gQ
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 213
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 202
	m.StepsLeft = b - 1
	Fn1069(m, pR, 87, d+16)
	a = m.M
	b = m.StepsLeft
bc:
	m.G0 = d + 224
	t = gH
	goto a
a9:
	ah = gJ
	cv = gI
	gK = ec
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	switch pH - 10 {
	case 0:
		goto be
	default:
	case 3:
		goto bf
	}
	cw = ah
	bn = cv
	bo = gK + 1
p:
	gP = cw + 2
	if uint32(gP) < uint32(ed) {
		ah = gP
		cv = bn
		gK = bo
		goto bd
	}
	ef = bn
	eg = bo
	goto ba
be:
	gO = 1
	cw = ah
	bn = cv + gO
	bo = gO
	goto p
bf:
	ee = 1
	gL = cv + ee
	gM = ah + 2
	if uint32(ed) <= uint32(gM) {
		cw = ah
		bn = gL
		bo = ee
		goto p
	}
	pI = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+2)))
	if pI == 10 {
		goto bg
	}
	gN = ah
bh:
	cw = gN
	bn = gL
	bo = ee
	goto p
bg:
	gN = gM
	goto bh
bb:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = bp
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = aY
	gS = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = gS + 7456
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(bp)
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(d)+172)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = aY + 184
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = d + 88
	gT = *(*int32)(unsafe.Add(a, uint32(aY)+88))
	if gT != 0 {
		goto bi
	}
bj:
	eh = 1
Y:
	pM = *(*int32)(unsafe.Add(a, uint32(aY+eh<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = pM
	gW = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(gW)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = gW
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = eg
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ef
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+12)))
	pO = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = gQ
	if pN != 0 {
		goto bk
	}
	gX = 8637602
bl:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = gX
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 202
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 213
	pP = m.G0
	gY = 16
	cx = pP - gY
	m.G0 = cx
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = d
	m.StepsLeft = b - 1
	Fn6544(m, d+88, d+60, 0, 87, cx+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cx + gY
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if gZ != 0 {
		goto bm
	}
bn:
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if g0 != 0 {
		goto bo
	}
bp:
	m.StepsLeft = b - 1
	Fn3107(m, d+88)
	a = m.M
	b = m.StepsLeft
	goto bc
bi:
	gU = 2
	gV = *(*int32)(unsafe.Add(a, uint32(gS)+568))
	if gV == 0 {
		eh = gU
		goto Y
	}
	pL = *(*int32)(unsafe.Add(a, uint32(gT)+296))
	if pL != gV {
		eh = gU
		goto Y
	}
	goto bj
bk:
	gX = pO
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn1062(m, gZ)
	a = m.M
	b = m.StepsLeft
	goto bn
bo:
	pQ = *(*int32)(unsafe.Add(a, uint32(d)+196))
	m.StepsLeft = b - 1
	Fn3111(m, d+88, g0, pQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	goto bp
bq:
	lQ = w - D
	if uint32(lQ) < 8 {
		aU = D
		goto Z
	}
	aT = u + 8
	lR = int32(uint32(lQ) >> 1)
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if uint32(fJ) < 32 {
		goto j
	}
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(aT-2))))
	if uint32(fK) < 32 {
		goto j
	}
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(aT-4))))
	if uint32(fL) < 32 {
		goto j
	}
	du = 34
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(aT-6))))
	dv = 92
	if base.B2i32(fJ == du)|base.B2i32(uint32(fM) < 32)|(base.B2i32(fK == du)|base.B2i32(fL == du))|(base.B2i32(fM == du)|base.B2i32(fM == dv)|(base.B2i32(fL == dv)|base.B2i32(fK == dv)))|base.B2i32(fJ == dv) != 0 {
		goto j
	}
	lS = aT + 8
	lT = lR - 4
	if 3 < uint32(lT) {
		aT = lS
		lR = lT
		goto br
	}
	aU = lS - 6
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aU
	if uint32(w) <= uint32(aU) {
		f1 = aU
		goto aa
	}
	b3 = aU
	dw = aU - u + 2
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(b3))))
	if fN == 92 {
		f1 = b3
		goto aa
	}
	if fN == 34 {
		goto bt
	}
	if uint32(fN) <= 31 {
		goto bu
	}
	mW = 2
	dH = b3 + mW
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dH
	if uint32(dH) < uint32(w) {
		b3 = dH
		dw = dw + mW
		goto bs
	}
	f1 = dH
aa:
	ui = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mX = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(c))) = mX
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25954168
	uj = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(uj)
	f2 = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 343597383688
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = mX | 1
	mY = c + 4
	bg = f1
	mZ = w
	b8 = D
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b8) < uint32(bg) {
		goto bw
	}
	z = bg
	aH = mZ
bx:
	if uint32(aH) <= uint32(z) {
		goto q
	}
	dI = z + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dI
	na = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if na != 92 {
		goto by
	}
	if uint32(aH) <= uint32(dI) {
		goto q
	}
	cf = z + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cf
	nW = int32(*(*uint16)(unsafe.Add(a, uint32(z)+2)))
	switch nW - 34 {
	case 0, 13, 58:
		af = nW
		goto h
	default:
	case 64:
		goto bz
	case 68:
		goto bA
	case 76:
		goto bB
	case 80:
		goto bC
	case 82:
		goto bD
	case 83:
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dI
	gm = 1
	ot = 12
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	vq = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	if vq == gm {
		y = ot
		goto b
	}
	ou = 1
	ov = *(*int32)(unsafe.Add(a, uint32(aM)+176))
	gn = *(*int32)(unsafe.Add(a, uint32(aM)+172))
	if uint32(ov) < uint32(gn) {
		goto bF
	}
	gq = ou
	gr = gm
bG:
	oC = 8459893
	vt = m.G0
	r = vt - 224
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = gr
	oD = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, r+213, oD, r+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = gq
	m.StepsLeft = b - 1
	Fn2728(m, r+202, oD, r+32)
	a = m.M
	b = m.StepsLeft
	vu = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	if vu == 1 {
		goto bH
	}
	vB = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = oC
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = r + 213
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 202
	m.StepsLeft = b - 1
	Fn1069(m, vB, 87, r+16)
	a = m.M
	b = m.StepsLeft
bI:
	m.G0 = r + 224
	y = ot
b:
	vZ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	switch vZ - 1 {
	case 0:
		goto bJ
	case 1:
		goto bK
	default:
		t = y
		goto a
	}
aW:
	if aZ != 45 {
		goto bL
	}
	cV = u + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cV
	if cV == w {
		goto bM
	}
	rF = int32(*(*uint16)(unsafe.Add(a, uint32(cV))))
	x = cV
	je = rF
bN:
	if 10 <= uint32((je-48)&65535) {
		goto bO
	}
	cZ = x + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cZ
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if base.B2i32(rS == 48)|base.B2i32(uint32(w) <= uint32(cZ)) != 0 {
		B = cZ
		goto ab
	}
	c0 = cZ
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(c0))))
	if 9 < uint32((rT-48)&65535) {
		B = c0
		goto ab
	}
	c1 = c0 + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c1
	if uint32(c1) < uint32(w) {
		c0 = c1
		goto bP
	}
	B = c1
ab:
	if B != w {
		goto bQ
	}
bR:
	jz = B - x
	if uint32(jz) <= 31 {
		goto bS
	}
	jJ = 10
	jK = c + 116
	py = float64(0)
	if uint32(B) <= uint32(x) {
		goto bT
	}
	bJ = x
	d8 = py
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(bJ))))
	jL = bK - 48
	jM = 65535
	jN = jL & jM
	if base.B2i32(uint32(jN) < 10)|base.B2i32(uint32((bK&-33-65)&jM) < 26) == 0 {
		goto bV
	}
	if uint32(jN) <= 9 {
		eZ = jL
		goto ac
	}
	if uint32((bK-65)&65535) <= 25 {
		goto bW
	}
	eZ = bK - 87
ac:
	jO = eZ & 255
	if jJ <= jO {
		e1 = bJ
		d9 = d8
		goto ad
	}
	pz = base.F64_add(base.F64_mul(d8, base.F64_convert_i32_u(jJ)), base.F64_convert_i32_u(jO))
	e0 = bJ + 2
	if uint32(e0) < uint32(B) {
		bJ = e0
		d8 = pz
		goto bU
	}
	e1 = e0
	d9 = pz
ad:
	*(*int32)(unsafe.Add(a, uint32(jK))) = e1
	*(*float64)(unsafe.Add(a, uint32(c))) = d9
	if base.F64_lt(d9, float64(9.007199254740992e+15)) != 0 {
		e2 = 1
		goto ae
	}
	e2 = 0
ae:
	if e2 != 0 {
		goto af
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+116))
	r6 = m.G0
	v = r6 - 96
	m.G0 = v
	jP = 1
	c4 = (bL - x) >> (uint(jP) % 32)
	if x == bL {
		goto ag
	}
	e3 = x
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r7 = int32(*(*uint16)(unsafe.Add(a, uint32(e3))))
	if r7 != 95 {
		goto bY
	}
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 137438953472
	jR = v + 20
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = jR
	e4 = 0
	if 33 <= uint32(c4) {
		goto bZ
	}
	jS = 0
b0:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = jS + c4
	if uint32(x) < uint32(bL) {
		goto b1
	}
	jW = e4
b2:
	sb = *(*int32)(unsafe.Add(a, uint32(v)+8))
	gE = 0
	*(*int64)(unsafe.Add(a, uint32(v)+64)) = gE
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = e7
	*(*int64)(unsafe.Add(a, uint32(v)+72)) = gE
	*(*int64)(unsafe.Add(a, uint32(v)+80)) = gE
	*(*uint16)(unsafe.Add(a, uint32(v)+88)) = uint16(e7)
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = e7
	m.StepsLeft = b - 1
	v0 = Fn10893(m, v+56, sb, jW, v+52)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(c))) = v0
	e8 = 1
b3:
	jX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if jX == jR {
		fa = e8
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, jX)
	a = m.M
	b = m.StepsLeft
	fa = e8
ah:
	m.G0 = v + 96
	if fa != 0 {
		goto af
	}
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	m.StepsLeft = b - 1
	Fn6684(m, sd)
	a = m.M
	b = m.StepsLeft
	t = 11
	goto a
a2:
	if uint32(w-u) < 8 {
		goto r
	}
	rg = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	if rg != 114 {
		goto r
	}
	rh = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if rh != 117 {
		goto r
	}
	ri = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	if ri == 101 {
		goto b4
	}
r:
	eJ = 1
	iO = 12
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rj = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	if rj == eJ {
		t = iO
		goto a
	}
	iP = 1
	iQ = *(*int32)(unsafe.Add(a, uint32(aq)+176))
	eK = *(*int32)(unsafe.Add(a, uint32(aq)+172))
	if uint32(iQ) < uint32(eK) {
		goto b5
	}
	eM = iP
	eN = eJ
b6:
	iX = 8521471
	rm = m.G0
	i = rm - 224
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = eN
	iY = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, i+213, iY, i+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = eM
	m.StepsLeft = b - 1
	Fn2728(m, i+202, iY, i+32)
	a = m.M
	b = m.StepsLeft
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if rn == 1 {
		goto b7
	}
	ru = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = iX
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = i + 213
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 202
	m.StepsLeft = b - 1
	Fn1069(m, ru, 87, i+16)
	a = m.M
	b = m.StepsLeft
b8:
	m.G0 = i + 224
	t = iO
	goto a
a0:
	if uint32(w-u) < 10 {
		goto k
	}
	qQ = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	if qQ != 97 {
		goto k
	}
	qR = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if qR != 108 {
		goto k
	}
	qS = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	if qS != 115 {
		goto k
	}
	qT = int32(*(*uint16)(unsafe.Add(a, uint32(u)+8)))
	if qT == 101 {
		goto b9
	}
k:
	eD = 1
	io = 12
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qU = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	if qU == eD {
		t = io
		goto a
	}
	ip = 1
	iq = *(*int32)(unsafe.Add(a, uint32(ao)+176))
	eE = *(*int32)(unsafe.Add(a, uint32(ao)+172))
	if uint32(iq) < uint32(eE) {
		goto ca
	}
	eG = ip
	eH = eD
cb:
	ix = 8521471
	qX = m.G0
	h = qX - 224
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = eH
	iy = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, h+213, iy, h+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = eG
	m.StepsLeft = b - 1
	Fn2728(m, h+202, iy, h+32)
	a = m.M
	b = m.StepsLeft
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if qY == 1 {
		goto cc
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ix
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = h + 213
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 202
	m.StepsLeft = b - 1
	Fn1069(m, q5, 87, h+16)
	a = m.M
	b = m.StepsLeft
cd:
	m.G0 = h + 224
	t = io
	goto a
a1:
	if uint32(w-u) < 8 {
		goto s
	}
	qg = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	if qg != 117 {
		goto s
	}
	qh = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if qh != 108 {
		goto s
	}
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	if qi == 108 {
		goto ce
	}
s:
	eu = 1
	hF = 12
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qj = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if qj == eu {
		t = hF
		goto a
	}
	hG = 1
	hH = *(*int32)(unsafe.Add(a, uint32(am)+176))
	ev = *(*int32)(unsafe.Add(a, uint32(am)+172))
	if uint32(hH) < uint32(ev) {
		goto cf
	}
	ex = hG
	ey = eu
cg:
	hO = 8521471
	qm = m.G0
	g = qm - 224
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ey
	hP = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, g+213, hP, g+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ex
	m.StepsLeft = b - 1
	Fn2728(m, g+202, hP, g+32)
	a = m.M
	b = m.StepsLeft
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if qn == 1 {
		goto ch
	}
	qu = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = hO
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = g + 213
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 202
	m.StepsLeft = b - 1
	Fn1069(m, qu, 87, g+16)
	a = m.M
	b = m.StepsLeft
ci:
	m.G0 = g + 224
	t = hF
	goto a
aY:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 2
	t = 5
	goto a
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 2
	t = 6
	goto a
a3:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 2
	t = 7
	goto a
a4:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 2
	t = 8
	goto a
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 2
	t = 10
	goto a
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 2
	t = 9
	goto a
aU:
	D = u + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	if w != D {
		goto bq
	}
	ei = 1
	g1 = 12
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pS = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	if pS == ei {
		t = g1
		goto a
	}
	g2 = 1
	g3 = *(*int32)(unsafe.Add(a, uint32(ai)+176))
	ej = *(*int32)(unsafe.Add(a, uint32(ai)+172))
	if uint32(g3) < uint32(ej) {
		goto cj
	}
	el = g2
	em = ei
ck:
	ha = 8482690
	pV = m.G0
	e = pV - 224
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = em
	hb = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, e+213, hb, e+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = el
	m.StepsLeft = b - 1
	Fn2728(m, e+202, hb, e+32)
	a = m.M
	b = m.StepsLeft
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if pW == 1 {
		goto cl
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ha
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 213
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 202
	m.StepsLeft = b - 1
	Fn1069(m, p3, 87, e+16)
	a = m.M
	b = m.StepsLeft
cm:
	m.G0 = e + 224
	t = g1
	goto a
cj:
	aj = g3
	cy = g2
	g4 = ei
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pT = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	switch pT - 10 {
	case 0:
		goto co
	default:
	case 3:
		goto cp
	}
	cz = aj
	bq = cy
	br = g4 + 1
t:
	g9 = cz + 2
	if uint32(g9) < uint32(ej) {
		aj = g9
		cy = bq
		g4 = br
		goto cn
	}
	el = bq
	em = br
	goto ck
co:
	g8 = 1
	cz = aj
	bq = cy + g8
	br = g8
	goto t
cp:
	ek = 1
	g5 = cy + ek
	g6 = aj + 2
	if uint32(ej) <= uint32(g6) {
		cz = aj
		bq = g5
		br = ek
		goto t
	}
	pU = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	if pU == 10 {
		goto cq
	}
	g7 = aj
cr:
	cz = g7
	bq = g5
	br = ek
	goto t
cq:
	g7 = g6
	goto cr
cl:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = bs
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = a0
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = a0
	hc = *(*int32)(unsafe.Add(a, uint32(a0)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = hc + 7456
	*(*uint8)(unsafe.Add(a, uint32(e)+144)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(bs)
	*(*int64)(unsafe.Add(a, uint32(e)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(e)+164)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(e)+172)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = a0 + 184
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = e + 88
	hd = *(*int32)(unsafe.Add(a, uint32(a0)+88))
	if hd != 0 {
		goto cs
	}
ct:
	en = 1
ai:
	pY = *(*int32)(unsafe.Add(a, uint32(a0+en<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = pY
	hg = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+84)) = uint8(hg)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = hg
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = em
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = el
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+12)))
	p0 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = ha
	if pZ != 0 {
		goto cu
	}
	hh = 8637602
cv:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = hh
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 202
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 213
	p1 = m.G0
	hi = 16
	cA = p1 - hi
	m.G0 = cA
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = e
	m.StepsLeft = b - 1
	Fn6544(m, e+88, e+60, 0, 87, cA+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cA + hi
	hj = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if hj != 0 {
		goto cw
	}
cx:
	hk = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if hk != 0 {
		goto cy
	}
cz:
	m.StepsLeft = b - 1
	Fn3107(m, e+88)
	a = m.M
	b = m.StepsLeft
	goto cm
cs:
	he = 2
	hf = *(*int32)(unsafe.Add(a, uint32(hc)+568))
	if hf == 0 {
		en = he
		goto ai
	}
	pX = *(*int32)(unsafe.Add(a, uint32(hd)+296))
	if pX != hf {
		en = he
		goto ai
	}
	goto ct
cu:
	hh = p0
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn1062(m, hj)
	a = m.M
	b = m.StepsLeft
	goto cx
cy:
	p2 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	m.StepsLeft = b - 1
	Fn3111(m, e+88, hk, p2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 0
	goto cz
a5:
	al = hn
	cB = hm
	ho = eo
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p5 = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	switch p5 - 10 {
	case 0:
		goto cB
	default:
	case 3:
		goto cC
	}
	cC = al
	bt = cB
	bu = ho + 1
u:
	ht = cC + 2
	if uint32(ht) < uint32(ep) {
		al = ht
		cB = bt
		ho = bu
		goto cA
	}
	er = bt
	es = bu
	goto a6
cB:
	hs = 1
	cC = al
	bt = cB + hs
	bu = hs
	goto u
cC:
	eq = 1
	hp = cB + eq
	hq = al + 2
	if uint32(ep) <= uint32(hq) {
		cC = al
		bt = hp
		bu = eq
		goto u
	}
	p6 = int32(*(*uint16)(unsafe.Add(a, uint32(al)+2)))
	if p6 == 10 {
		goto cD
	}
	hr = al
cE:
	cC = hr
	bt = hp
	bu = eq
	goto u
cD:
	hr = hq
	goto cE
a7:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = bv
	a1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = a1
	hw = *(*int32)(unsafe.Add(a, uint32(a1)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = hw + 7456
	*(*uint8)(unsafe.Add(a, uint32(f)+144)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(bv)
	*(*int64)(unsafe.Add(a, uint32(f)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(f)+164)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(f)+172)) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = a1 + 184
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = f + 88
	hx = *(*int32)(unsafe.Add(a, uint32(a1)+88))
	if hx != 0 {
		goto cF
	}
cG:
	et = 1
aj:
	qa = *(*int32)(unsafe.Add(a, uint32(a1+et<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = qa
	hA = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+84)) = uint8(hA)
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = hA
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = es
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = er
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+12)))
	qc = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = hu
	if qb != 0 {
		goto cH
	}
	hB = 8637602
cI:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = hB
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 202
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 213
	qd = m.G0
	hC = 16
	cD = qd - hC
	m.G0 = cD
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = f
	m.StepsLeft = b - 1
	Fn6544(m, f+88, f+60, 0, 87, cD+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cD + hC
	hD = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if hD != 0 {
		goto cJ
	}
cK:
	hE = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if hE != 0 {
		goto cL
	}
cM:
	m.StepsLeft = b - 1
	Fn3107(m, f+88)
	a = m.M
	b = m.StepsLeft
	goto a8
cF:
	hy = 2
	hz = *(*int32)(unsafe.Add(a, uint32(hw)+568))
	if hz == 0 {
		et = hy
		goto aj
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(hx)+296))
	if p9 != hz {
		et = hy
		goto aj
	}
	goto cG
cH:
	hB = qc
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn1062(m, hD)
	a = m.M
	b = m.StepsLeft
	goto cK
cL:
	qe = *(*int32)(unsafe.Add(a, uint32(f)+196))
	m.StepsLeft = b - 1
	Fn3111(m, f+88, hE, qe)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = 0
	goto cM
ce:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 8
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	T = 0
	qv = m.G0
	E = qv - 32
	m.G0 = E
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = -532575944704
	F = *(*int32)(unsafe.Add(a, uint32(Y)))
	pe = *(*int64)(unsafe.Add(a, uint32(c)))
	a3 = base.I32_wrap_i64(int64(uint64(pe) >> 32))
	G = base.I32_wrap_i64(pe)
	if a3 != 0 {
		goto cN
	}
	cH = 2
cO:
	if uint32(G) <= 15 {
		goto cP
	}
	m.StepsLeft = b - 1
	qC = Fn330(m, cH, G)
	a = m.M
	b = m.StepsLeft
	if qC != 0 {
		goto v
	}
	if uint32(G) < 1073741823 {
		goto d
	}
	qD = *(*int32)(unsafe.Add(a, uint32(F)+160))
	ih = 1
	*(*int32)(unsafe.Add(a, uint32(F)+160)) = qD + ih
	m.StepsLeft = b - 1
	Fn1069(m, F, 129, 0)
	a = m.M
	b = m.StepsLeft
	qE = *(*int32)(unsafe.Add(a, uint32(F)+160))
	*(*int32)(unsafe.Add(a, uint32(F)+160)) = qE - ih
	ii = T
cQ:
	cJ = ii
ak:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = F + 24
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = cJ
	qH = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = E + 20
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = qH
	if cJ == 0 {
		cK = T
		goto w
	}
	qI = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = b - 1
	ij = Fn1835(m, qI, E+28, E+8)
	a = m.M
	b = m.StepsLeft
	if ij == 0 {
		cK = T
		goto w
	}
	ik = *(*int32)(unsafe.Add(a, uint32(Y)+120))
	qJ = *(*int32)(unsafe.Add(a, uint32(Y)+124))
	if ik == qJ {
		goto cR
	}
	il = ik
cS:
	qM = *(*int32)(unsafe.Add(a, uint32(Y)+116))
	*(*int32)(unsafe.Add(a, uint32(qM+il<<2))) = ij
	im = 1
	qN = *(*int32)(unsafe.Add(a, uint32(Y)+120))
	*(*int32)(unsafe.Add(a, uint32(Y)+120)) = qN + im
	cK = im
w:
	qO = *(*int32)(unsafe.Add(a, uint32(E)+20))
	qP = *(*int32)(unsafe.Add(a, uint32(E)+24))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qP
	m.G0 = E + 32
	if cK != 0 {
		goto cT
	}
	in = 11
cU:
	t = in
	goto a
cf:
	an = hH
	cE = hG
	hI = eu
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qk = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	switch qk - 10 {
	case 0:
		goto cW
	default:
	case 3:
		goto cX
	}
	cF = an
	bw = cE
	bx = hI + 1
x:
	hN = cF + 2
	if uint32(hN) < uint32(ev) {
		an = hN
		cE = bw
		hI = bx
		goto cV
	}
	ex = bw
	ey = bx
	goto cg
cW:
	hM = 1
	cF = an
	bw = cE + hM
	bx = hM
	goto x
cX:
	ew = 1
	hJ = cE + ew
	hK = an + 2
	if uint32(ev) <= uint32(hK) {
		cF = an
		bw = hJ
		bx = ew
		goto x
	}
	ql = int32(*(*uint16)(unsafe.Add(a, uint32(an)+2)))
	if ql == 10 {
		goto cY
	}
	hL = an
cZ:
	cF = hL
	bw = hJ
	bx = ew
	goto x
cY:
	hL = hK
	goto cZ
ch:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	by = 0
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = by
	a2 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = a2
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = a2
	hQ = *(*int32)(unsafe.Add(a, uint32(a2)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = hQ + 7456
	*(*uint8)(unsafe.Add(a, uint32(g)+144)) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(g)+92)) = uint8(by)
	*(*int64)(unsafe.Add(a, uint32(g)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(g)+164)) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(g)+172)) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(g)+168)) = a2 + 184
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = g + 88
	hR = *(*int32)(unsafe.Add(a, uint32(a2)+88))
	if hR != 0 {
		goto c0
	}
c1:
	ez = 1
al:
	qp = *(*int32)(unsafe.Add(a, uint32(a2+ez<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = qp
	hU = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+84)) = uint8(hU)
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = hU
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = ey
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = ex
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(am)+12)))
	qr = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = hO
	if qq != 0 {
		goto c2
	}
	hV = 8637602
c3:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = hV
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 202
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 213
	qs = m.G0
	hW = 16
	cG = qs - hW
	m.G0 = cG
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = g
	m.StepsLeft = b - 1
	Fn6544(m, g+88, g+60, 0, 87, cG+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cG + hW
	hX = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if hX != 0 {
		goto c4
	}
c5:
	hY = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if hY != 0 {
		goto c6
	}
c7:
	m.StepsLeft = b - 1
	Fn3107(m, g+88)
	a = m.M
	b = m.StepsLeft
	goto ci
c0:
	hS = 2
	hT = *(*int32)(unsafe.Add(a, uint32(hQ)+568))
	if hT == 0 {
		ez = hS
		goto al
	}
	qo = *(*int32)(unsafe.Add(a, uint32(hR)+296))
	if qo != hT {
		ez = hS
		goto al
	}
	goto c1
c2:
	hV = qr
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn1062(m, hX)
	a = m.M
	b = m.StepsLeft
	goto c5
c6:
	qt = *(*int32)(unsafe.Add(a, uint32(g)+196))
	m.StepsLeft = b - 1
	Fn3111(m, g+88, hY, qt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 0
	goto c7
cN:
	cH = a3
	goto cO
v:
	m.StepsLeft = b - 1
	qG = Fn5975(m, F, a3, G, T)
	a = m.M
	b = m.StepsLeft
	cJ = qG
	goto ak
d:
	m.StepsLeft = b - 1
	qF = Fn5976(m, F, a3, G, T)
	a = m.M
	b = m.StepsLeft
	cJ = qF
	goto ak
cP:
	if G == 0 {
		goto v
	}
	hZ = G & 3
	if 4 <= uint32(G) {
		goto c8
	}
	h3 = T
	h4 = T
c9:
	eC = cH + h4<<1
	h5 = h3
	h6 = hZ
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qA = int32(*(*uint16)(unsafe.Add(a, uint32(eC))))
	h7 = qA | h5
	h8 = h6 - 1
	if h8 != 0 {
		eC = eC + 2
		h5 = h7
		h6 = h8
		goto da
	}
	h9 = h7
db:
	if uint32(h9&65535) <= 255 {
		goto v
	}
	if 2 < uint32(G) {
		goto d
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	qB = *(*int32)(unsafe.Add(a, uint32(F)+112))
	ia = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[22])))
	if G == 1 {
		goto dc
	}
	if 127 < uint32(cI) {
		goto d
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[23]))))
	if ib == 255 {
		goto d
	}
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+2)))
	if 127 < uint32(ic) {
		goto d
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(ic)+uint32(_consts[23]))))
	if id == 255 {
		goto d
	}
	ie = ia + ib<<8 + id<<2
dd:
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	if ig != 0 {
		ii = ig
		goto cQ
	}
	goto d
c8:
	a4 = cH
	h0 = T
	h1 = T
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qw = int32(*(*uint16)(unsafe.Add(a, uint32(a4+6))))
	h2 = 4
	qx = int32(*(*uint16)(unsafe.Add(a, uint32(a4+h2))))
	qy = int32(*(*uint16)(unsafe.Add(a, uint32(a4+2))))
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	eA = qw | (qx | (qy | (qz | h0)))
	eB = h1 + h2
	if G&12 != eB {
		a4 = a4 + 8
		h0 = eA
		h1 = eB
		goto de
	}
	if hZ == 0 {
		h9 = eA
		goto db
	}
	h3 = eA
	h4 = eB
	goto c9
dc:
	if 255 < uint32(cI) {
		goto d
	}
	ie = ia + cI<<2 + 16384
	goto dd
cR:
	m.StepsLeft = b - 1
	qK = Fn11117(m, Y+112, 16, 64)
	a = m.M
	b = m.StepsLeft
	if qK == 0 {
		cK = T
		goto w
	}
	qL = *(*int32)(unsafe.Add(a, uint32(Y)+120))
	il = qL
	goto cS
cT:
	in = 4
	goto cU
b9:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 10
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	a6 = 0
	q6 = m.G0
	H = q6 - 32
	m.G0 = H
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_u(a6) | -515396075520
	cO = *(*int32)(unsafe.Add(a, uint32(Z)))
	pf = *(*int64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	iI = Fn5981(m, cO, base.I32_wrap_i64(int64(uint64(pf)>>32)), base.I32_wrap_i64(pf), a6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = cO + 24
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = iI
	q7 = *(*int32)(unsafe.Add(a, uint32(cO)+24))
	*(*int32)(unsafe.Add(a, uint32(cO)+24)) = H + 20
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = q7
	if iI == a6 {
		cP = a6
		goto y
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.StepsLeft = b - 1
	iJ = Fn1835(m, q8, H+28, H+8)
	a = m.M
	b = m.StepsLeft
	if iJ == 0 {
		cP = a6
		goto y
	}
	iK = *(*int32)(unsafe.Add(a, uint32(Z)+120))
	q9 = *(*int32)(unsafe.Add(a, uint32(Z)+124))
	if iK == q9 {
		goto df
	}
	iL = iK
dg:
	rc = *(*int32)(unsafe.Add(a, uint32(Z)+116))
	*(*int32)(unsafe.Add(a, uint32(rc+iL<<2))) = iJ
	iM = 1
	rd = *(*int32)(unsafe.Add(a, uint32(Z)+120))
	*(*int32)(unsafe.Add(a, uint32(Z)+120)) = rd + iM
	cP = iM
y:
	re = *(*int32)(unsafe.Add(a, uint32(H)+20))
	rf = *(*int32)(unsafe.Add(a, uint32(H)+24))
	*(*int32)(unsafe.Add(a, uint32(re))) = rf
	m.G0 = H + 32
	if cP != 0 {
		goto dh
	}
	iN = 11
di:
	t = iN
	goto a
ca:
	ap = iq
	cL = ip
	ir = eD
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qV = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	switch qV - 10 {
	case 0:
		goto dk
	default:
	case 3:
		goto dl
	}
	cM = ap
	bz = cL
	bA = ir + 1
z:
	iw = cM + 2
	if uint32(iw) < uint32(eE) {
		ap = iw
		cL = bz
		ir = bA
		goto dj
	}
	eG = bz
	eH = bA
	goto cb
dk:
	iv = 1
	cM = ap
	bz = cL + iv
	bA = iv
	goto z
dl:
	eF = 1
	is = cL + eF
	it = ap + 2
	if uint32(eE) <= uint32(it) {
		cM = ap
		bz = is
		bA = eF
		goto z
	}
	qW = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+2)))
	if qW == 10 {
		goto dm
	}
	iu = ap
dn:
	cM = iu
	bz = is
	bA = eF
	goto z
dm:
	iu = it
	goto dn
cc:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = bB
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = a5
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = a5
	iz = *(*int32)(unsafe.Add(a, uint32(a5)+112))
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = iz + 7456
	*(*uint8)(unsafe.Add(a, uint32(h)+144)) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(h)+92)) = uint8(bB)
	*(*int64)(unsafe.Add(a, uint32(h)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(h)+164)) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(h)+172)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(h)+168)) = a5 + 184
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = h + 88
	iA = *(*int32)(unsafe.Add(a, uint32(a5)+88))
	if iA != 0 {
		goto do
	}
dp:
	eI = 1
am:
	q0 = *(*int32)(unsafe.Add(a, uint32(a5+eI<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = q0
	iD = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+84)) = uint8(iD)
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = iD
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = eH
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = eG
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+12)))
	q2 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = ix
	if q1 != 0 {
		goto dq
	}
	iE = 8637602
dr:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = iE
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 202
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 213
	q3 = m.G0
	iF = 16
	cN = q3 - iF
	m.G0 = cN
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = h
	m.StepsLeft = b - 1
	Fn6544(m, h+88, h+60, 0, 87, cN+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cN + iF
	iG = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if iG != 0 {
		goto ds
	}
dt:
	iH = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if iH != 0 {
		goto du
	}
dv:
	m.StepsLeft = b - 1
	Fn3107(m, h+88)
	a = m.M
	b = m.StepsLeft
	goto cd
do:
	iB = 2
	iC = *(*int32)(unsafe.Add(a, uint32(iz)+568))
	if iC == 0 {
		eI = iB
		goto am
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(iA)+296))
	if qZ != iC {
		eI = iB
		goto am
	}
	goto dp
dq:
	iE = q2
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn1062(m, iG)
	a = m.M
	b = m.StepsLeft
	goto dt
du:
	q4 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	m.StepsLeft = b - 1
	Fn3111(m, h+88, iH, q4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = 0
	goto dv
df:
	m.StepsLeft = b - 1
	ra = Fn5473(m, Z+112)
	a = m.M
	b = m.StepsLeft
	if ra == 0 {
		cP = a6
		goto y
	}
	rb = *(*int32)(unsafe.Add(a, uint32(Z)+120))
	iL = rb
	goto dg
dh:
	iN = 3
	goto di
b4:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 8
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	bF = 0
	rv = m.G0
	I = rv - 32
	m.G0 = I
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = base.I64_extend_i32_u(int32(1)) | -515396075520
	cT = *(*int32)(unsafe.Add(a, uint32(aa)))
	pg = *(*int64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	i8 = Fn5981(m, cT, base.I32_wrap_i64(int64(uint64(pg)>>32)), base.I32_wrap_i64(pg), bF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cT + 24
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = i8
	rw = *(*int32)(unsafe.Add(a, uint32(cT)+24))
	*(*int32)(unsafe.Add(a, uint32(cT)+24)) = I + 20
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = rw
	if i8 == bF {
		cU = bF
		goto A
	}
	rx = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.StepsLeft = b - 1
	i9 = Fn1835(m, rx, I+28, I+8)
	a = m.M
	b = m.StepsLeft
	if i9 == 0 {
		cU = bF
		goto A
	}
	ja = *(*int32)(unsafe.Add(a, uint32(aa)+120))
	ry = *(*int32)(unsafe.Add(a, uint32(aa)+124))
	if ja == ry {
		goto dw
	}
	jb = ja
dx:
	rB = *(*int32)(unsafe.Add(a, uint32(aa)+116))
	*(*int32)(unsafe.Add(a, uint32(rB+jb<<2))) = i9
	jc = 1
	rC = *(*int32)(unsafe.Add(a, uint32(aa)+120))
	*(*int32)(unsafe.Add(a, uint32(aa)+120)) = rC + jc
	cU = jc
A:
	rD = *(*int32)(unsafe.Add(a, uint32(I)+20))
	rE = *(*int32)(unsafe.Add(a, uint32(I)+24))
	*(*int32)(unsafe.Add(a, uint32(rD))) = rE
	m.G0 = I + 32
	if cU != 0 {
		goto dy
	}
	jd = 11
dz:
	t = jd
	goto a
b5:
	ar = iQ
	cQ = iP
	iR = eJ
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rk = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	switch rk - 10 {
	case 0:
		goto dB
	default:
	case 3:
		goto dC
	}
	cR = ar
	bC = cQ
	bD = iR + 1
B:
	iW = cR + 2
	if uint32(iW) < uint32(eK) {
		ar = iW
		cQ = bC
		iR = bD
		goto dA
	}
	eM = bC
	eN = bD
	goto b6
dB:
	iV = 1
	cR = ar
	bC = cQ + iV
	bD = iV
	goto B
dC:
	eL = 1
	iS = cQ + eL
	iT = ar + 2
	if uint32(eK) <= uint32(iT) {
		cR = ar
		bC = iS
		bD = eL
		goto B
	}
	rl = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+2)))
	if rl == 10 {
		goto dD
	}
	iU = ar
dE:
	cR = iU
	bC = iS
	bD = eL
	goto B
dD:
	iU = iT
	goto dE
b7:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = bE
	a7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = a7
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = a7
	iZ = *(*int32)(unsafe.Add(a, uint32(a7)+112))
	*(*int32)(unsafe.Add(a, uint32(i)+176)) = iZ + 7456
	*(*uint8)(unsafe.Add(a, uint32(i)+144)) = uint8(bE)
	*(*uint8)(unsafe.Add(a, uint32(i)+92)) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(i)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(i)+164)) = uint8(bE)
	*(*uint8)(unsafe.Add(a, uint32(i)+172)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(i)+168)) = a7 + 184
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = i + 88
	i0 = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	if i0 != 0 {
		goto dF
	}
dG:
	eO = 1
an:
	rp = *(*int32)(unsafe.Add(a, uint32(a7+eO<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = rp
	i3 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+84)) = uint8(i3)
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = i3
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = eN
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = eM
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+12)))
	rr = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = iX
	if rq != 0 {
		goto dH
	}
	i4 = 8637602
dI:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = i4
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 202
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 213
	rs = m.G0
	i5 = 16
	cS = rs - i5
	m.G0 = cS
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = i
	m.StepsLeft = b - 1
	Fn6544(m, i+88, i+60, 0, 87, cS+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cS + i5
	i6 = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if i6 != 0 {
		goto dJ
	}
dK:
	i7 = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if i7 != 0 {
		goto dL
	}
dM:
	m.StepsLeft = b - 1
	Fn3107(m, i+88)
	a = m.M
	b = m.StepsLeft
	goto b8
dF:
	i1 = 2
	i2 = *(*int32)(unsafe.Add(a, uint32(iZ)+568))
	if i2 == 0 {
		eO = i1
		goto an
	}
	ro = *(*int32)(unsafe.Add(a, uint32(i0)+296))
	if ro != i2 {
		eO = i1
		goto an
	}
	goto dG
dH:
	i4 = rr
	goto dI
dJ:
	m.StepsLeft = b - 1
	Fn1062(m, i6)
	a = m.M
	b = m.StepsLeft
	goto dK
dL:
	rt = *(*int32)(unsafe.Add(a, uint32(i)+196))
	m.StepsLeft = b - 1
	Fn3111(m, i+88, i7, rt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = 0
	goto dM
dw:
	m.StepsLeft = b - 1
	rz = Fn5473(m, aa+112)
	a = m.M
	b = m.StepsLeft
	if rz == 0 {
		cU = bF
		goto A
	}
	rA = *(*int32)(unsafe.Add(a, uint32(aa)+120))
	jb = rA
	goto dx
dy:
	jd = 2
	goto dz
bM:
	fD = 1
	lw = 12
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tp = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	if tp == fD {
		t = lw
		goto a
	}
	lx = 1
	ly = *(*int32)(unsafe.Add(a, uint32(aC)+176))
	fE = *(*int32)(unsafe.Add(a, uint32(aC)+172))
	if uint32(ly) < uint32(fE) {
		goto dN
	}
	fG = lx
	fH = fD
dO:
	lF = 8476654
	ts = m.G0
	n = ts - 224
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = fH
	lG = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, n+213, lG, n+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = fG
	m.StepsLeft = b - 1
	Fn2728(m, n+202, lG, n+32)
	a = m.M
	b = m.StepsLeft
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	if tt == 1 {
		goto dP
	}
	tA = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = lF
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = n + 213
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 202
	m.StepsLeft = b - 1
	Fn1069(m, tA, 87, n+16)
	a = m.M
	b = m.StepsLeft
dQ:
	m.G0 = n + 224
	t = lw
	goto a
bL:
	x = u
	je = aZ
	goto bN
bO:
	eP = 1
	jf = 12
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rG = *(*int32)(unsafe.Add(a, uint32(as)+24))
	if rG == eP {
		t = jf
		goto a
	}
	jg = 1
	jh = *(*int32)(unsafe.Add(a, uint32(as)+176))
	eQ = *(*int32)(unsafe.Add(a, uint32(as)+172))
	if uint32(jh) < uint32(eQ) {
		goto dR
	}
	eS = jg
	eT = eP
dS:
	jo = 8422631
	rJ = m.G0
	j = rJ - 224
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = eT
	jp = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, j+213, jp, j+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = eS
	m.StepsLeft = b - 1
	Fn2728(m, j+202, jp, j+32)
	a = m.M
	b = m.StepsLeft
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if rK == 1 {
		goto dT
	}
	rR = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = jo
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = j + 213
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 202
	m.StepsLeft = b - 1
	Fn1069(m, rR, 87, j+16)
	a = m.M
	b = m.StepsLeft
dU:
	m.G0 = j + 224
	t = jf
	goto a
dR:
	at = jh
	cW = jg
	ji = eP
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rH = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	switch rH - 10 {
	case 0:
		goto dW
	default:
	case 3:
		goto dX
	}
	cX = at
	bG = cW
	bH = ji + 1
C:
	jn = cX + 2
	if uint32(jn) < uint32(eQ) {
		at = jn
		cW = bG
		ji = bH
		goto dV
	}
	eS = bG
	eT = bH
	goto dS
dW:
	jm = 1
	cX = at
	bG = cW + jm
	bH = jm
	goto C
dX:
	eR = 1
	jj = cW + eR
	jk = at + 2
	if uint32(eQ) <= uint32(jk) {
		cX = at
		bG = jj
		bH = eR
		goto C
	}
	rI = int32(*(*uint16)(unsafe.Add(a, uint32(at)+2)))
	if rI == 10 {
		goto dY
	}
	jl = at
dZ:
	cX = jl
	bG = jj
	bH = eR
	goto C
dY:
	jl = jk
	goto dZ
dT:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = bI
	a8 = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = a8
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = a8
	jq = *(*int32)(unsafe.Add(a, uint32(a8)+112))
	*(*int32)(unsafe.Add(a, uint32(j)+176)) = jq + 7456
	*(*uint8)(unsafe.Add(a, uint32(j)+144)) = uint8(bI)
	*(*uint8)(unsafe.Add(a, uint32(j)+92)) = uint8(bI)
	*(*int64)(unsafe.Add(a, uint32(j)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(j)+164)) = uint8(bI)
	*(*uint8)(unsafe.Add(a, uint32(j)+172)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(j)+168)) = a8 + 184
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = j + 88
	jr = *(*int32)(unsafe.Add(a, uint32(a8)+88))
	if jr != 0 {
		goto d0
	}
d1:
	eU = 1
ao:
	rM = *(*int32)(unsafe.Add(a, uint32(a8+eU<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = rM
	ju = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+84)) = uint8(ju)
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = ju
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = eT
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = eS
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(as)+12)))
	rO = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = jo
	if rN != 0 {
		goto d2
	}
	jv = 8637602
d3:
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = jv
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 202
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 213
	rP = m.G0
	jw = 16
	cY = rP - jw
	m.G0 = cY
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = j
	m.StepsLeft = b - 1
	Fn6544(m, j+88, j+60, 0, 87, cY+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cY + jw
	jx = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if jx != 0 {
		goto d4
	}
d5:
	jy = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if jy != 0 {
		goto d6
	}
d7:
	m.StepsLeft = b - 1
	Fn3107(m, j+88)
	a = m.M
	b = m.StepsLeft
	goto dU
d0:
	js = 2
	jt = *(*int32)(unsafe.Add(a, uint32(jq)+568))
	if jt == 0 {
		eU = js
		goto ao
	}
	rL = *(*int32)(unsafe.Add(a, uint32(jr)+296))
	if rL != jt {
		eU = js
		goto ao
	}
	goto d1
d2:
	jv = rO
	goto d3
d4:
	m.StepsLeft = b - 1
	Fn1062(m, jx)
	a = m.M
	b = m.StepsLeft
	goto d5
d6:
	rQ = *(*int32)(unsafe.Add(a, uint32(j)+196))
	m.StepsLeft = b - 1
	Fn3111(m, j+88, jy, rQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = 0
	goto d7
d8:
	fA = 1
	do = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tm = *(*int32)(unsafe.Add(a, uint32(do)+24))
	if tm != fA {
		goto d9
	}
ea:
	t = 12
	goto a
eb:
	fx = 1
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tj = *(*int32)(unsafe.Add(a, uint32(dl)+24))
	if tj != fx {
		goto ec
	}
ed:
	t = 12
	goto a
l:
	sV = m.G0
	L = sV - 48
	m.G0 = L
	if uint32(aS) <= uint32(x) {
		az = x
		goto D
	}
	bU = x
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bU))))
	if uint32(bV) <= 127 {
		goto ef
	}
	if bV == 160 {
		goto ap
	}
	kX = 6
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(kX)%32)))+uint32(_consts[24]))))
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(bV&63|sX<<(uint(kX)%32))+uint32(_consts[25]))))
	if sY != 1 {
		az = bU
		goto D
	}
ap:
	ft = bU + 2
	if uint32(ft) < uint32(aS) {
		bU = ft
		goto ee
	}
	az = ft
D:
	fu = 0
	*(*uint16)(unsafe.Add(a, uint32(L)+40)) = uint16(fu)
	pr = 0
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = pr
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = pr
	kY = 4
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = kY
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = fu
	kZ = (aS - az) >> 1
	m.StepsLeft = b - 1
	v2 = Fn10900(m, L+8, az, kZ, L+kY)
	a = m.M
	b = m.StepsLeft
	k0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if fu < k0 {
		goto eg
	}
	if uint32(kZ) < 8 {
		goto c
	}
	k1 = 2
	di = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if di == 43 {
		goto eh
	}
	k2 = 0
ei:
	sZ = base.B2i32(di == 45)
	if di == 45 {
		goto ej
	}
	k3 = k2
ek:
	U = az + k3
	s0 = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if base.B2i32(s0 != 73)|base.B2i32(uint32(aS-U) < 16) != 0 {
		goto c
	}
	s1 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+2)))
	if s1 != 110 {
		goto c
	}
	s2 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+4)))
	if s2 != 102 {
		goto c
	}
	s3 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+6)))
	if s3 != 105 {
		goto c
	}
	s4 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+8)))
	if s4 != 110 {
		goto c
	}
	s5 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+10)))
	if s5 != 105 {
		goto c
	}
	s6 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+12)))
	if s6 != 116 {
		goto c
	}
	s7 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+14)))
	if s7 != 121 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 16
	if di == 45 {
		goto el
	}
	pC = math.Float64frombits(uint64(0x7ff0000000000000))
em:
	ea = pC
aq:
	m.G0 = L + 48
	if aZ == 45 {
		goto en
	}
	X = ea
eo:
	s8 = m.G0
	ae = s8 - 16
	m.G0 = ae
	fv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fv != 0 {
		goto ep
	}
	k4 = 2
eq:
	s9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if base.F64_ne(X, X) != 0 {
		goto er
	}
	pD = X
es:
	k5 = 0
	ps = base.I64_reinterpret_f64(X)
	pt = ps & 9223372036854775807
	pu = 9218868437227405312
	if base.B2i32(base.F64_ge(X, float64(-2.147483648e+09)) == k5)|(base.B2i32(ps == int64(-9223372036854775807-1))|base.B2i32(pt == pu)|base.B2i32(uint64(pu) < uint64(pt)))|(base.B2i32(base.F64_le(X, float64(2.147483647e+09)) == k5)|base.F64_ne(X, base.F64_trunc(X))) != 0 {
		goto et
	}
	pv = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(X)) | -541165879296
eu:
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = pv
	dj = *(*int32)(unsafe.Add(a, uint32(N)))
	k6 = 0
	m.StepsLeft = b - 1
	k7 = Fn5981(m, dj, k4, (s9-fv)>>1, k6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = dj + 24
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = k7
	ta = *(*int32)(unsafe.Add(a, uint32(dj)+24))
	*(*int32)(unsafe.Add(a, uint32(dj)+24)) = ae + 4
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ta
	fw = 11
	if k7 == k6 {
		dk = fw
		goto E
	}
	tb = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	k8 = Fn1835(m, tb, ae+12, N+16)
	a = m.M
	b = m.StepsLeft
	if k8 == 0 {
		dk = fw
		goto E
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(N)+120))
	tc = *(*int32)(unsafe.Add(a, uint32(N)+124))
	if k9 == tc {
		goto ev
	}
	la = k9
ew:
	tf = *(*int32)(unsafe.Add(a, uint32(N)+116))
	*(*int32)(unsafe.Add(a, uint32(tf+la<<2))) = k8
	lb = 1
	tg = *(*int32)(unsafe.Add(a, uint32(N)+120))
	*(*int32)(unsafe.Add(a, uint32(N)+120)) = tg + lb
	dk = lb
E:
	th = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ti = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(th))) = ti
	m.G0 = ae + 16
	t = dk
	goto a
ex:
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	switch kU - 43 {
	case 0, 2:
		goto ey
	default:
		kV = da
		kW = kU
	}
ez:
	if 9 < uint32((kW-48)&65535) {
		goto d8
	}
	aR = kV + 2
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aR
	if uint32(w) <= uint32(aR) {
		aS = aR
		goto l
	}
	sU = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if uint32((sU-48)&65535) < 10 {
		aR = aR + 2
		goto eA
	}
	aS = aR
	goto l
eB:
	fq = 1
	de = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	sQ = *(*int32)(unsafe.Add(a, uint32(de)+24))
	if sQ != fq {
		goto eC
	}
eD:
	t = 12
	goto a
m:
	if uint32(w) <= uint32(ad) {
		aS = ad
		goto l
	}
	sD = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if sD|32 != 101 {
		aS = ad
		goto l
	}
	da = ad + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = da
	if w != da {
		goto ex
	}
	fk = 1
	kq = 12
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	sE = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	if sE == fk {
		t = kq
		goto a
	}
	kr = 1
	ks = *(*int32)(unsafe.Add(a, uint32(aw)+176))
	fl = *(*int32)(unsafe.Add(a, uint32(aw)+172))
	if uint32(ks) < uint32(fl) {
		goto eE
	}
	fn = kr
	fo = fk
eF:
	kz = 8455634
	sH = m.G0
	l = sH - 224
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = fo
	kA = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, l+213, kA, l+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = fn
	m.StepsLeft = b - 1
	Fn2728(m, l+202, kA, l+32)
	a = m.M
	b = m.StepsLeft
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if sI == 1 {
		goto eG
	}
	sP = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = kz
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = l + 213
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 202
	m.StepsLeft = b - 1
	Fn1069(m, sP, 87, l+16)
	a = m.M
	b = m.StepsLeft
eH:
	m.G0 = l + 224
	t = kq
	goto a
eI:
	if uint32(w) <= uint32(B) {
		ad = B
		goto m
	}
	fd = B + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fd
	if w == fd {
		goto eJ
	}
	sB = int32(*(*uint16)(unsafe.Add(a, uint32(fd))))
	if 9 < uint32((sB-48)&65535) {
		goto eB
	}
	aQ = B + 4
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aQ
	if uint32(w) <= uint32(aQ) {
		ad = aQ
		goto m
	}
	sC = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if uint32((sC-48)&65535) < 10 {
		aQ = aQ + 2
		goto eK
	}
	ad = aQ
	goto m
bQ:
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if eV == 46 {
		goto eI
	}
	if base.B2i32(eV == 69)|base.B2i32(eV == 101) != 0 {
		ad = B
		goto m
	}
	goto bR
bS:
	eW = x
	ph = 0
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rU = int32(*(*uint16)(unsafe.Add(a, uint32(eW))))
	pi = base.I64_extend_i32_u((rU+208)&255) + ph*10
	jA = eW + 2
	if uint32(jA) < uint32(x+jz&-2) {
		eW = jA
		ph = pi
		goto eL
	}
	pw = base.F64_convert_i64_u(pi)
	if aZ == 45 {
		goto eM
	}
	V = pw
eN:
	rV = m.G0
	ab = rV - 16
	m.G0 = ab
	eX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eX != 0 {
		goto eO
	}
	jB = 2
eP:
	rW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if base.F64_ne(V, V) != 0 {
		goto eQ
	}
	px = V
eR:
	jC = 0
	pj = base.I64_reinterpret_f64(V)
	pk = pj & 9223372036854775807
	pl = 9218868437227405312
	if base.B2i32(base.F64_ge(V, float64(-2.147483648e+09)) == jC)|(base.B2i32(pj == int64(-9223372036854775807-1))|base.B2i32(pk == pl)|base.B2i32(uint64(pl) < uint64(pk)))|(base.B2i32(base.F64_le(V, float64(2.147483647e+09)) == jC)|base.F64_ne(V, base.F64_trunc(V))) != 0 {
		goto eS
	}
	pm = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(V)) | -541165879296
eT:
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = pm
	c2 = *(*int32)(unsafe.Add(a, uint32(J)))
	jD = 0
	m.StepsLeft = b - 1
	jE = Fn5981(m, c2, jB, (rW-eX)>>1, jD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = c2 + 24
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = jE
	rX = *(*int32)(unsafe.Add(a, uint32(c2)+24))
	*(*int32)(unsafe.Add(a, uint32(c2)+24)) = ab + 4
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = rX
	eY = 11
	if jE == jD {
		c3 = eY
		goto F
	}
	rY = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	jF = Fn1835(m, rY, ab+12, J+16)
	a = m.M
	b = m.StepsLeft
	if jF == 0 {
		c3 = eY
		goto F
	}
	jG = *(*int32)(unsafe.Add(a, uint32(J)+120))
	rZ = *(*int32)(unsafe.Add(a, uint32(J)+124))
	if jG == rZ {
		goto eU
	}
	jH = jG
eV:
	r2 = *(*int32)(unsafe.Add(a, uint32(J)+116))
	*(*int32)(unsafe.Add(a, uint32(r2+jH<<2))) = jF
	jI = 1
	r3 = *(*int32)(unsafe.Add(a, uint32(J)+120))
	*(*int32)(unsafe.Add(a, uint32(J)+120)) = r3 + jI
	c3 = jI
F:
	r4 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	r5 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(r4))) = r5
	m.G0 = ab + 16
	t = c3
	goto a
eM:
	V = base.F64_neg(pw)
	goto eN
eO:
	jB = eX
	goto eP
eQ:
	px = math.Float64frombits(uint64(0x7ff8000000000000))
	goto eR
eS:
	pm = base.I64_reinterpret_f64(px)
	goto eT
eU:
	m.StepsLeft = b - 1
	r0 = Fn5473(m, J+112)
	a = m.M
	b = m.StepsLeft
	if r0 == 0 {
		c3 = eY
		goto F
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(J)+120))
	jH = r1
	goto eV
af:
	pA = *(*float64)(unsafe.Add(a, uint32(c)))
	if aZ == 45 {
		goto eW
	}
	W = pA
eX:
	se = m.G0
	ac = se - 16
	m.G0 = ac
	fb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fb != 0 {
		goto eY
	}
	jY = 2
eZ:
	sf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if base.F64_ne(W, W) != 0 {
		goto e0
	}
	pB = W
e1:
	jZ = 0
	pn = base.I64_reinterpret_f64(W)
	po = pn & 9223372036854775807
	pp = 9218868437227405312
	if base.B2i32(base.F64_ge(W, float64(-2.147483648e+09)) == jZ)|(base.B2i32(pn == int64(-9223372036854775807-1))|base.B2i32(po == pp)|base.B2i32(uint64(pp) < uint64(po)))|(base.B2i32(base.F64_le(W, float64(2.147483647e+09)) == jZ)|base.F64_ne(W, base.F64_trunc(W))) != 0 {
		goto e2
	}
	pq = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(W)) | -541165879296
e3:
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = pq
	c5 = *(*int32)(unsafe.Add(a, uint32(K)))
	j0 = 0
	m.StepsLeft = b - 1
	j1 = Fn5981(m, c5, jY, (sf-fb)>>1, j0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = c5 + 24
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = j1
	sg = *(*int32)(unsafe.Add(a, uint32(c5)+24))
	*(*int32)(unsafe.Add(a, uint32(c5)+24)) = ac + 4
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = sg
	fc = 11
	if j1 == j0 {
		c6 = fc
		goto G
	}
	sh = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	j2 = Fn1835(m, sh, ac+12, K+16)
	a = m.M
	b = m.StepsLeft
	if j2 == 0 {
		c6 = fc
		goto G
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(K)+120))
	si = *(*int32)(unsafe.Add(a, uint32(K)+124))
	if j3 == si {
		goto e4
	}
	j4 = j3
e5:
	sl = *(*int32)(unsafe.Add(a, uint32(K)+116))
	*(*int32)(unsafe.Add(a, uint32(sl+j4<<2))) = j2
	j5 = 1
	sm = *(*int32)(unsafe.Add(a, uint32(K)+120))
	*(*int32)(unsafe.Add(a, uint32(K)+120)) = sm + j5
	c6 = j5
G:
	sn = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	so = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(sn))) = so
	m.G0 = ac + 16
	t = c6
	goto a
e6:
	*(*float64)(unsafe.Add(a, uint32(c))) = py
	e2 = 1
	goto ae
bT:
	*(*int32)(unsafe.Add(a, uint32(jK))) = x
	goto e6
bV:
	e1 = bJ
	d9 = d8
	goto ad
bW:
	eZ = bK - 55
	goto ac
e7:
	m.StepsLeft = b - 1
	Fn10874(m, a9, jU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	gF = 0
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = gF
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e9
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = gF
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = gF
	*(*uint16)(unsafe.Add(a, uint32(v)+40)) = uint16(e9)
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = e9
	m.StepsLeft = b - 1
	v1 = Fn10900(m, v+8, x, c4, v+56)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(c))) = v1
	fa = jP
	goto ah
bY:
	jQ = e3 + 2
	if bL != jQ {
		e3 = jQ
		goto bX
	}
	goto ag
bZ:
	m.StepsLeft = b - 1
	r8 = Fn1773(m, v+8, c4)
	a = m.M
	b = m.StepsLeft
	if r8 == 0 {
		e8 = e4
		goto b3
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	jS = r9
	goto b0
b1:
	e5 = x
	a9 = e4
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(e5))))
	if jT != 95 {
		goto e9
	}
	e6 = a9
fa:
	jV = e5 + 2
	if uint32(jV) < uint32(bL) {
		e5 = jV
		a9 = e6
		goto e8
	}
	jW = e6
	goto b2
e9:
	jU = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if uint32(jU) <= uint32(a9) {
		goto e7
	}
	sa = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*uint8)(unsafe.Add(a, uint32(sa+a9))) = uint8(jT)
	e6 = a9 + 1
	goto fa
eW:
	W = base.F64_neg(pA)
	goto eX
eY:
	jY = fb
	goto eZ
e0:
	pB = math.Float64frombits(uint64(0x7ff8000000000000))
	goto e1
e2:
	pq = base.I64_reinterpret_f64(pB)
	goto e3
e4:
	m.StepsLeft = b - 1
	sj = Fn5473(m, K+112)
	a = m.M
	b = m.StepsLeft
	if sj == 0 {
		c6 = fc
		goto G
	}
	sk = *(*int32)(unsafe.Add(a, uint32(K)+120))
	j4 = sk
	goto e5
eJ:
	fe = 1
	j6 = 12
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	sp = *(*int32)(unsafe.Add(a, uint32(au)+24))
	if sp == fe {
		t = j6
		goto a
	}
	j7 = 1
	j8 = *(*int32)(unsafe.Add(a, uint32(au)+176))
	ff = *(*int32)(unsafe.Add(a, uint32(au)+172))
	if uint32(j8) < uint32(ff) {
		goto fb
	}
	fh = j7
	fi = fe
fc:
	kf = 8411268
	ss = m.G0
	k = ss - 224
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = fi
	kg = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, k+213, kg, k+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = fh
	m.StepsLeft = b - 1
	Fn2728(m, k+202, kg, k+32)
	a = m.M
	b = m.StepsLeft
	st = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if st == 1 {
		goto fd
	}
	sA = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = kf
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = k + 213
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 202
	m.StepsLeft = b - 1
	Fn1069(m, sA, 87, k+16)
	a = m.M
	b = m.StepsLeft
fe:
	m.G0 = k + 224
	t = j6
	goto a
fb:
	av = j8
	c7 = j7
	j9 = fe
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sq = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	switch sq - 10 {
	case 0:
		goto fg
	default:
	case 3:
		goto fh
	}
	c8 = av
	bM = c7
	bN = j9 + 1
H:
	ke = c8 + 2
	if uint32(ke) < uint32(ff) {
		av = ke
		c7 = bM
		j9 = bN
		goto ff
	}
	fh = bM
	fi = bN
	goto fc
fg:
	kd = 1
	c8 = av
	bM = c7 + kd
	bN = kd
	goto H
fh:
	fg = 1
	ka = c7 + fg
	kb = av + 2
	if uint32(ff) <= uint32(kb) {
		c8 = av
		bM = ka
		bN = fg
		goto H
	}
	sr = int32(*(*uint16)(unsafe.Add(a, uint32(av)+2)))
	if sr == 10 {
		goto fi
	}
	kc = av
fj:
	c8 = kc
	bM = ka
	bN = fg
	goto H
fi:
	kc = kb
	goto fj
fd:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = 1
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(k)+184)) = bO
	ba = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = ba
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = ba
	kh = *(*int32)(unsafe.Add(a, uint32(ba)+112))
	*(*int32)(unsafe.Add(a, uint32(k)+176)) = kh + 7456
	*(*uint8)(unsafe.Add(a, uint32(k)+144)) = uint8(bO)
	*(*uint8)(unsafe.Add(a, uint32(k)+92)) = uint8(bO)
	*(*int64)(unsafe.Add(a, uint32(k)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(k)+164)) = uint8(bO)
	*(*uint8)(unsafe.Add(a, uint32(k)+172)) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(k)+168)) = ba + 184
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = k + 88
	ki = *(*int32)(unsafe.Add(a, uint32(ba)+88))
	if ki != 0 {
		goto fk
	}
fl:
	fj = 1
ar:
	sv = *(*int32)(unsafe.Add(a, uint32(ba+fj<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(k)+180)) = sv
	kl = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+84)) = uint8(kl)
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = kl
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = fi
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = fh
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(au)+12)))
	sx = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = kf
	if sw != 0 {
		goto fm
	}
	km = 8637602
fn:
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = km
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 202
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 213
	sy = m.G0
	kn = 16
	c9 = sy - kn
	m.G0 = c9
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = k
	m.StepsLeft = b - 1
	Fn6544(m, k+88, k+60, 0, 87, c9+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = c9 + kn
	ko = *(*int32)(unsafe.Add(a, uint32(k)+72))
	if ko != 0 {
		goto fo
	}
fp:
	kp = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if kp != 0 {
		goto fq
	}
fr:
	m.StepsLeft = b - 1
	Fn3107(m, k+88)
	a = m.M
	b = m.StepsLeft
	goto fe
fk:
	kj = 2
	kk = *(*int32)(unsafe.Add(a, uint32(kh)+568))
	if kk == 0 {
		fj = kj
		goto ar
	}
	su = *(*int32)(unsafe.Add(a, uint32(ki)+296))
	if su != kk {
		fj = kj
		goto ar
	}
	goto fl
fm:
	km = sx
	goto fn
fo:
	m.StepsLeft = b - 1
	Fn1062(m, ko)
	a = m.M
	b = m.StepsLeft
	goto fp
fq:
	sz = *(*int32)(unsafe.Add(a, uint32(k)+196))
	m.StepsLeft = b - 1
	Fn3111(m, k+88, kp, sz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = 0
	goto fr
eE:
	ax = ks
	db = kr
	kt = fk
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sF = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	switch sF - 10 {
	case 0:
		goto ft
	default:
	case 3:
		goto fu
	}
	dc = ax
	bP = db
	bQ = kt + 1
I:
	ky = dc + 2
	if uint32(ky) < uint32(fl) {
		ax = ky
		db = bP
		kt = bQ
		goto fs
	}
	fn = bP
	fo = bQ
	goto eF
ft:
	kx = 1
	dc = ax
	bP = db + kx
	bQ = kx
	goto I
fu:
	fm = 1
	ku = db + fm
	kv = ax + 2
	if uint32(fl) <= uint32(kv) {
		dc = ax
		bP = ku
		bQ = fm
		goto I
	}
	sG = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+2)))
	if sG == 10 {
		goto fv
	}
	kw = ax
fw:
	dc = kw
	bP = ku
	bQ = fm
	goto I
fv:
	kw = kv
	goto fw
eG:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = 1
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(l)+184)) = bR
	bb = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = bb
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = bb
	kB = *(*int32)(unsafe.Add(a, uint32(bb)+112))
	*(*int32)(unsafe.Add(a, uint32(l)+176)) = kB + 7456
	*(*uint8)(unsafe.Add(a, uint32(l)+144)) = uint8(bR)
	*(*uint8)(unsafe.Add(a, uint32(l)+92)) = uint8(bR)
	*(*int64)(unsafe.Add(a, uint32(l)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(l)+164)) = uint8(bR)
	*(*uint8)(unsafe.Add(a, uint32(l)+172)) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(l)+168)) = bb + 184
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = l + 88
	kC = *(*int32)(unsafe.Add(a, uint32(bb)+88))
	if kC != 0 {
		goto fx
	}
fy:
	fp = 1
as:
	sK = *(*int32)(unsafe.Add(a, uint32(bb+fp<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(l)+180)) = sK
	kF = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+84)) = uint8(kF)
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = kF
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = fo
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = fn
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+12)))
	sM = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = kz
	if sL != 0 {
		goto fz
	}
	kG = 8637602
fA:
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = kG
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l + 202
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 213
	sN = m.G0
	kH = 16
	dd = sN - kH
	m.G0 = dd
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = l
	m.StepsLeft = b - 1
	Fn6544(m, l+88, l+60, 0, 87, dd+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = dd + kH
	kI = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if kI != 0 {
		goto fB
	}
fC:
	kJ = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if kJ != 0 {
		goto fD
	}
fE:
	m.StepsLeft = b - 1
	Fn3107(m, l+88)
	a = m.M
	b = m.StepsLeft
	goto eH
fx:
	kD = 2
	kE = *(*int32)(unsafe.Add(a, uint32(kB)+568))
	if kE == 0 {
		fp = kD
		goto as
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(kC)+296))
	if sJ != kE {
		fp = kD
		goto as
	}
	goto fy
fz:
	kG = sM
	goto fA
fB:
	m.StepsLeft = b - 1
	Fn1062(m, kI)
	a = m.M
	b = m.StepsLeft
	goto fC
fD:
	sO = *(*int32)(unsafe.Add(a, uint32(l)+196))
	m.StepsLeft = b - 1
	Fn3111(m, l+88, kJ, sO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = 0
	goto fE
eC:
	kK = 1
	kL = *(*int32)(unsafe.Add(a, uint32(de)+176))
	fr = *(*int32)(unsafe.Add(a, uint32(de)+172))
	if uint32(kL) < uint32(fr) {
		goto fF
	}
	kS = fq
	kT = kK
fG:
	m.StepsLeft = b - 1
	Fn6818(m, de, 8463657, kT, kS)
	a = m.M
	b = m.StepsLeft
	goto eD
fF:
	ay = kL
	kM = fq
	df = kK
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sR = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	switch sR - 10 {
	case 0:
		goto fI
	default:
	case 3:
		goto fJ
	}
	dg = ay
	bS = kM + 1
	bT = df
J:
	kR = dg + 2
	if uint32(kR) < uint32(fr) {
		ay = kR
		kM = bS
		df = bT
		goto fH
	}
	kS = bS
	kT = bT
	goto fG
fI:
	kQ = 1
	dg = ay
	bS = kQ
	bT = df + kQ
	goto J
fJ:
	fs = 1
	kN = df + fs
	kO = ay + 2
	if uint32(fr) <= uint32(kO) {
		dg = ay
		bS = fs
		bT = kN
		goto J
	}
	sS = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+2)))
	if sS == 10 {
		goto fK
	}
	kP = ay
fL:
	dg = kP
	bS = fs
	bT = kN
	goto J
fK:
	kP = kO
	goto fL
ey:
	dh = ad + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dh
	if w == dh {
		goto eb
	}
	sT = int32(*(*uint16)(unsafe.Add(a, uint32(dh))))
	kV = dh
	kW = sT
	goto ez
ef:
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[26]))))
	if sW != 0 {
		goto ap
	}
	az = bU
	goto D
eg:
	*(*int32)(unsafe.Add(a, uint32(c))) = az + k0<<1
	ea = v2
	goto aq
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	ea = float64(0)
	goto aq
eh:
	k2 = k1
	goto ei
ej:
	k3 = k1
	goto ek
el:
	pC = math.Float64frombits(uint64(0xfff0000000000000))
	goto em
en:
	X = base.F64_neg(ea)
	goto eo
ep:
	k4 = fv
	goto eq
er:
	pD = math.Float64frombits(uint64(0x7ff8000000000000))
	goto es
et:
	pv = base.I64_reinterpret_f64(pD)
	goto eu
ev:
	m.StepsLeft = b - 1
	td = Fn5473(m, N+112)
	a = m.M
	b = m.StepsLeft
	if td == 0 {
		dk = fw
		goto E
	}
	te = *(*int32)(unsafe.Add(a, uint32(N)+120))
	la = te
	goto ew
ec:
	lc = 1
	ld = *(*int32)(unsafe.Add(a, uint32(dl)+176))
	fy = *(*int32)(unsafe.Add(a, uint32(dl)+172))
	if uint32(ld) < uint32(fy) {
		goto fM
	}
	lk = fx
	ll = lc
fN:
	m.StepsLeft = b - 1
	Fn6818(m, dl, 8476619, ll, lk)
	a = m.M
	b = m.StepsLeft
	goto ed
fM:
	aA = ld
	le = fx
	dm = lc
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tk = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	switch tk - 10 {
	case 0:
		goto fP
	default:
	case 3:
		goto fQ
	}
	dn = aA
	bW = le + 1
	bX = dm
K:
	lj = dn + 2
	if uint32(lj) < uint32(fy) {
		aA = lj
		le = bW
		dm = bX
		goto fO
	}
	lk = bW
	ll = bX
	goto fN
fP:
	li = 1
	dn = aA
	bW = li
	bX = dm + li
	goto K
fQ:
	fz = 1
	lf = dm + fz
	lg = aA + 2
	if uint32(fy) <= uint32(lg) {
		dn = aA
		bW = fz
		bX = lf
		goto K
	}
	tl = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+2)))
	if tl == 10 {
		goto fR
	}
	lh = aA
fS:
	dn = lh
	bW = fz
	bX = lf
	goto K
fR:
	lh = lg
	goto fS
d9:
	lm = 1
	ln = *(*int32)(unsafe.Add(a, uint32(do)+176))
	fB = *(*int32)(unsafe.Add(a, uint32(do)+172))
	if uint32(ln) < uint32(fB) {
		goto fT
	}
	lu = fA
	lv = lm
fU:
	m.StepsLeft = b - 1
	Fn6818(m, do, 8463906, lv, lu)
	a = m.M
	b = m.StepsLeft
	goto ea
fT:
	aB = ln
	lo = fA
	dp = lm
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	switch tn - 10 {
	case 0:
		goto fW
	default:
	case 3:
		goto fX
	}
	dq = aB
	bY = lo + 1
	bZ = dp
L:
	lt = dq + 2
	if uint32(lt) < uint32(fB) {
		aB = lt
		lo = bY
		dp = bZ
		goto fV
	}
	lu = bY
	lv = bZ
	goto fU
fW:
	ls = 1
	dq = aB
	bY = ls
	bZ = dp + ls
	goto L
fX:
	fC = 1
	lp = dp + fC
	lq = aB + 2
	if uint32(fB) <= uint32(lq) {
		dq = aB
		bY = fC
		bZ = lp
		goto L
	}
	to = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+2)))
	if to == 10 {
		goto fY
	}
	lr = aB
fZ:
	dq = lr
	bY = fC
	bZ = lp
	goto L
fY:
	lr = lq
	goto fZ
dN:
	aD = ly
	dr = lx
	lz = fD
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tq = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	switch tq - 10 {
	case 0:
		goto f1
	default:
	case 3:
		goto f2
	}
	ds = aD
	b0 = dr
	b1 = lz + 1
M:
	lE = ds + 2
	if uint32(lE) < uint32(fE) {
		aD = lE
		dr = b0
		lz = b1
		goto f0
	}
	fG = b0
	fH = b1
	goto dO
f1:
	lD = 1
	ds = aD
	b0 = dr + lD
	b1 = lD
	goto M
f2:
	fF = 1
	lA = dr + fF
	lB = aD + 2
	if uint32(fE) <= uint32(lB) {
		ds = aD
		b0 = lA
		b1 = fF
		goto M
	}
	tr = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+2)))
	if tr == 10 {
		goto f3
	}
	lC = aD
f4:
	ds = lC
	b0 = lA
	b1 = fF
	goto M
f3:
	lC = lB
	goto f4
dP:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = 1
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+184)) = b2
	bc = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = bc
	*(*int32)(unsafe.Add(a, uint32(n)+188)) = bc
	lH = *(*int32)(unsafe.Add(a, uint32(bc)+112))
	*(*int32)(unsafe.Add(a, uint32(n)+176)) = lH + 7456
	*(*uint8)(unsafe.Add(a, uint32(n)+144)) = uint8(b2)
	*(*uint8)(unsafe.Add(a, uint32(n)+92)) = uint8(b2)
	*(*int64)(unsafe.Add(a, uint32(n)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(n)+164)) = uint8(b2)
	*(*uint8)(unsafe.Add(a, uint32(n)+172)) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(n)+168)) = bc + 184
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = n + 88
	lI = *(*int32)(unsafe.Add(a, uint32(bc)+88))
	if lI != 0 {
		goto f5
	}
f6:
	fI = 1
at:
	tv = *(*int32)(unsafe.Add(a, uint32(bc+fI<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = tv
	lL = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+84)) = uint8(lL)
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = lL
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = fH
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = fG
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+12)))
	tx = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = lF
	if tw != 0 {
		goto f7
	}
	lM = 8637602
f8:
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = lM
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 202
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 213
	ty = m.G0
	lN = 16
	dt = ty - lN
	m.G0 = dt
	*(*int32)(unsafe.Add(a, uint32(dt)+12)) = n
	m.StepsLeft = b - 1
	Fn6544(m, n+88, n+60, 0, 87, dt+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = dt + lN
	lO = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if lO != 0 {
		goto f9
	}
ga:
	lP = *(*int32)(unsafe.Add(a, uint32(n)+192))
	if lP != 0 {
		goto gb
	}
gc:
	m.StepsLeft = b - 1
	Fn3107(m, n+88)
	a = m.M
	b = m.StepsLeft
	goto dQ
f5:
	lJ = 2
	lK = *(*int32)(unsafe.Add(a, uint32(lH)+568))
	if lK == 0 {
		fI = lJ
		goto at
	}
	tu = *(*int32)(unsafe.Add(a, uint32(lI)+296))
	if tu != lK {
		fI = lJ
		goto at
	}
	goto f6
f7:
	lM = tx
	goto f8
f9:
	m.StepsLeft = b - 1
	Fn1062(m, lO)
	a = m.M
	b = m.StepsLeft
	goto ga
gb:
	tz = *(*int32)(unsafe.Add(a, uint32(n)+196))
	m.StepsLeft = b - 1
	Fn3111(m, n+88, lP, tz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = 0
	goto gc
j:
	aU = aT - 6
	goto Z
bt:
	lU = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b3 + lU
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	O = int32(uint32(dw-4) >> 1)
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(A)+36)))
	b4 = 0
	if D != 0 {
		goto gd
	}
	dx = lU
ge:
	if uint32(O) <= 15 {
		goto gf
	}
	m.StepsLeft = b - 1
	tH = Fn330(m, dx, O)
	a = m.M
	b = m.StepsLeft
	if tH != 0 {
		goto N
	}
	if uint32(O) < 1073741823 {
		goto e
	}
	tI = *(*int32)(unsafe.Add(a, uint32(aE)+160))
	me = 1
	*(*int32)(unsafe.Add(a, uint32(aE)+160)) = tI + me
	m.StepsLeft = b - 1
	Fn1069(m, aE, 129, 0)
	a = m.M
	b = m.StepsLeft
	tJ = *(*int32)(unsafe.Add(a, uint32(aE)+160))
	*(*int32)(unsafe.Add(a, uint32(aE)+160)) = tJ - me
	mf = b4
gg:
	dz = mf
au:
	if dz == 0 {
		goto gh
	}
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = base.I64_extend_i32_u(dz) | -489626271744
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	Q = dw >> 1
	aV = 0
	if u != 0 {
		goto gi
	}
	dA = 2
gj:
	if uint32(Q) <= 15 {
		goto gk
	}
	m.StepsLeft = b - 1
	tS = Fn330(m, dA, Q)
	a = m.M
	b = m.StepsLeft
	if tS != 0 {
		goto O
	}
	if uint32(Q) < 1073741823 {
		goto f
	}
	tT = *(*int32)(unsafe.Add(a, uint32(P)+160))
	mx = 1
	*(*int32)(unsafe.Add(a, uint32(P)+160)) = tT + mx
	m.StepsLeft = b - 1
	Fn1069(m, P, 129, 0)
	a = m.M
	b = m.StepsLeft
	tU = *(*int32)(unsafe.Add(a, uint32(P)+160))
	*(*int32)(unsafe.Add(a, uint32(P)+160)) = tU - mx
	my = aV
gl:
	dC = my
av:
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dC
	tX = *(*int32)(unsafe.Add(a, uint32(P)+24))
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = tX
	fU = 11
	if dC == 0 {
		dD = fU
		goto P
	}
	tY = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	mz = Fn1835(m, tY, c+8, A+16)
	a = m.M
	b = m.StepsLeft
	if mz == 0 {
		dD = fU
		goto P
	}
	mA = *(*int32)(unsafe.Add(a, uint32(A)+120))
	tZ = *(*int32)(unsafe.Add(a, uint32(A)+124))
	if mA == tZ {
		goto gm
	}
	mB = mA
gn:
	t2 = *(*int32)(unsafe.Add(a, uint32(A)+116))
	*(*int32)(unsafe.Add(a, uint32(t2+mB<<2))) = mz
	t3 = *(*int32)(unsafe.Add(a, uint32(A)+120))
	*(*int32)(unsafe.Add(a, uint32(A)+120)) = t3 + 1
	dD = 0
P:
	t4 = *(*int32)(unsafe.Add(a, uint32(c)))
	t5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(t4))) = t5
	t = dD
	goto a
gd:
	dx = D
	goto ge
N:
	m.StepsLeft = b - 1
	tL = Fn5975(m, aE, D, O, lV)
	a = m.M
	b = m.StepsLeft
	dz = tL
	goto au
e:
	m.StepsLeft = b - 1
	tK = Fn5976(m, aE, D, O, lV)
	a = m.M
	b = m.StepsLeft
	dz = tK
	goto au
gf:
	if O == 0 {
		goto N
	}
	lW = O & 3
	if 4 <= uint32(O) {
		goto gp
	}
	l1 = b4
	l2 = b4
gq:
	fQ = dx + l2<<1
	l3 = l1
	l4 = lW
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tF = int32(*(*uint16)(unsafe.Add(a, uint32(fQ))))
	l5 = tF | l3
	l6 = l4 - 1
	if l6 != 0 {
		fQ = fQ + 2
		l3 = l5
		l4 = l6
		goto gr
	}
	l7 = l5
gs:
	if uint32(l7&65535) <= 255 {
		goto N
	}
	if 2 < uint32(O) {
		goto e
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	tG = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	l8 = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[22])))
	if O == 1 {
		goto gt
	}
	if 127 < uint32(dy) {
		goto e
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+uint32(_consts[23]))))
	if l9 == 255 {
		goto e
	}
	ma = int32(*(*uint16)(unsafe.Add(a, uint32(D)+2)))
	if 127 < uint32(ma) {
		goto e
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(ma)+uint32(_consts[23]))))
	if mb == 255 {
		goto e
	}
	mc = l8 + l9<<8 + mb<<2
gu:
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	if md != 0 {
		mf = md
		goto gg
	}
	goto e
gp:
	bd = dx
	lX = b4
	lY = b4
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tB = int32(*(*uint16)(unsafe.Add(a, uint32(bd+6))))
	lZ = 4
	tC = int32(*(*uint16)(unsafe.Add(a, uint32(bd+lZ))))
	tD = int32(*(*uint16)(unsafe.Add(a, uint32(bd+2))))
	tE = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	fO = tB | (tC | (tD | (tE | lX)))
	fP = lY + lZ
	if O&12 != fP {
		bd = bd + 8
		lX = fO
		lY = fP
		goto gv
	}
	if lW == 0 {
		l7 = fO
		goto gs
	}
	l1 = fO
	l2 = fP
	goto gq
gt:
	if 255 < uint32(dy) {
		goto e
	}
	mc = l8 + dy<<2 + 16384
	goto gu
gh:
	t = 11
	goto a
gi:
	dA = u
	goto gj
O:
	m.StepsLeft = b - 1
	tW = Fn5975(m, P, u, Q, aV)
	a = m.M
	b = m.StepsLeft
	dC = tW
	goto av
f:
	m.StepsLeft = b - 1
	tV = Fn5976(m, P, u, Q, aV)
	a = m.M
	b = m.StepsLeft
	dC = tV
	goto av
gk:
	if Q == 0 {
		goto O
	}
	mg = Q & 3
	if 4 <= uint32(Q) {
		goto gw
	}
	mk = aV
	ml = aV
gx:
	fT = dA + ml<<1
	mm = mk
	mn = mg
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tQ = int32(*(*uint16)(unsafe.Add(a, uint32(fT))))
	mo = tQ | mm
	mp = mn - 1
	if mp != 0 {
		fT = fT + 2
		mm = mo
		mn = mp
		goto gy
	}
	mq = mo
gz:
	if uint32(mq&65535) <= 255 {
		goto O
	}
	if 2 < uint32(Q) {
		goto f
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	tR = *(*int32)(unsafe.Add(a, uint32(P)+112))
	mr = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[22])))
	if Q == 1 {
		goto gA
	}
	if 127 < uint32(dB) {
		goto f
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(dB)+uint32(_consts[23]))))
	if ms == 255 {
		goto f
	}
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	if 127 < uint32(mt) {
		goto f
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(mt)+uint32(_consts[23]))))
	if mu == 255 {
		goto f
	}
	mv = mr + ms<<8 + mu<<2
gB:
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	if mw != 0 {
		my = mw
		goto gl
	}
	goto f
gw:
	be = dA
	mh = aV
	mi = aV
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tM = int32(*(*uint16)(unsafe.Add(a, uint32(be+6))))
	mj = 4
	tN = int32(*(*uint16)(unsafe.Add(a, uint32(be+mj))))
	tO = int32(*(*uint16)(unsafe.Add(a, uint32(be+2))))
	tP = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	fR = tM | (tN | (tO | (tP | mh)))
	fS = mi + mj
	if Q&12 != fS {
		be = be + 8
		mh = fR
		mi = fS
		goto gC
	}
	if mg == 0 {
		mq = fR
		goto gz
	}
	mk = fR
	ml = fS
	goto gx
gA:
	if 255 < uint32(dB) {
		goto f
	}
	mv = mr + dB<<2 + 16384
	goto gB
gm:
	m.StepsLeft = b - 1
	t0 = Fn11117(m, A+112, 16, 64)
	a = m.M
	b = m.StepsLeft
	if t0 == 0 {
		dD = fU
		goto P
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(A)+120))
	mB = t1
	goto gn
bu:
	fV = 1
	mC = 12
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t6 = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	if t6 == fV {
		t = mC
		goto a
	}
	mD = 1
	mE = *(*int32)(unsafe.Add(a, uint32(aF)+176))
	fW = *(*int32)(unsafe.Add(a, uint32(aF)+172))
	if uint32(mE) < uint32(fW) {
		goto gD
	}
	fY = mD
	fZ = fV
gE:
	mL = 8482594
	t9 = m.G0
	o = t9 - 224
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = fZ
	mM = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, o+213, mM, o+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = fY
	m.StepsLeft = b - 1
	Fn2728(m, o+202, mM, o+32)
	a = m.M
	b = m.StepsLeft
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	if ua == 1 {
		goto gF
	}
	uh = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = mL
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = o + 213
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 202
	m.StepsLeft = b - 1
	Fn1069(m, uh, 87, o+16)
	a = m.M
	b = m.StepsLeft
gG:
	m.G0 = o + 224
	t = mC
	goto a
gD:
	aG = mE
	dE = mD
	mF = fV
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t7 = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	switch t7 - 10 {
	case 0:
		goto gI
	default:
	case 3:
		goto gJ
	}
	dF = aG
	b5 = dE
	b6 = mF + 1
Q:
	mK = dF + 2
	if uint32(mK) < uint32(fW) {
		aG = mK
		dE = b5
		mF = b6
		goto gH
	}
	fY = b5
	fZ = b6
	goto gE
gI:
	mJ = 1
	dF = aG
	b5 = dE + mJ
	b6 = mJ
	goto Q
gJ:
	fX = 1
	mG = dE + fX
	mH = aG + 2
	if uint32(fW) <= uint32(mH) {
		dF = aG
		b5 = mG
		b6 = fX
		goto Q
	}
	t8 = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+2)))
	if t8 == 10 {
		goto gK
	}
	mI = aG
gL:
	dF = mI
	b5 = mG
	b6 = fX
	goto Q
gK:
	mI = mH
	goto gL
gF:
	*(*int32)(unsafe.Add(a, uint32(o)+196)) = 1
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+184)) = b7
	bf = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = bf
	*(*int32)(unsafe.Add(a, uint32(o)+188)) = bf
	mN = *(*int32)(unsafe.Add(a, uint32(bf)+112))
	*(*int32)(unsafe.Add(a, uint32(o)+176)) = mN + 7456
	*(*uint8)(unsafe.Add(a, uint32(o)+144)) = uint8(b7)
	*(*uint8)(unsafe.Add(a, uint32(o)+92)) = uint8(b7)
	*(*int64)(unsafe.Add(a, uint32(o)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(o)+164)) = uint8(b7)
	*(*uint8)(unsafe.Add(a, uint32(o)+172)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(o)+168)) = bf + 184
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = o + 88
	mO = *(*int32)(unsafe.Add(a, uint32(bf)+88))
	if mO != 0 {
		goto gM
	}
gN:
	f0 = 1
aw:
	uc = *(*int32)(unsafe.Add(a, uint32(bf+f0<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = uc
	mR = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+84)) = uint8(mR)
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = mR
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = fZ
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = fY
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+12)))
	ue = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = mL
	if ud != 0 {
		goto gO
	}
	mS = 8637602
gP:
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = mS
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = o + 202
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 213
	uf = m.G0
	mT = 16
	dG = uf - mT
	m.G0 = dG
	*(*int32)(unsafe.Add(a, uint32(dG)+12)) = o
	m.StepsLeft = b - 1
	Fn6544(m, o+88, o+60, 0, 87, dG+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = dG + mT
	mU = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if mU != 0 {
		goto gQ
	}
gR:
	mV = *(*int32)(unsafe.Add(a, uint32(o)+192))
	if mV != 0 {
		goto gS
	}
gT:
	m.StepsLeft = b - 1
	Fn3107(m, o+88)
	a = m.M
	b = m.StepsLeft
	goto gG
gM:
	mP = 2
	mQ = *(*int32)(unsafe.Add(a, uint32(mN)+568))
	if mQ == 0 {
		f0 = mP
		goto aw
	}
	ub = *(*int32)(unsafe.Add(a, uint32(mO)+296))
	if ub != mQ {
		f0 = mP
		goto aw
	}
	goto gN
gO:
	mS = ue
	goto gP
gQ:
	m.StepsLeft = b - 1
	Fn1062(m, mU)
	a = m.M
	b = m.StepsLeft
	goto gR
gS:
	ug = *(*int32)(unsafe.Add(a, uint32(o)+196))
	m.StepsLeft = b - 1
	Fn3111(m, o+88, mV, ug)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = 0
	goto gT
gU:
	gy = 1
	oR = 12
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	vN = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	if vN == gy {
		y = oR
		goto b
	}
	oS = 1
	oT = *(*int32)(unsafe.Add(a, uint32(aO)+176))
	gz = *(*int32)(unsafe.Add(a, uint32(aO)+172))
	if uint32(oT) < uint32(gz) {
		goto gV
	}
	gB = oS
	gC = gy
gW:
	o0 = 8493761
	vQ = m.G0
	s = vQ - 224
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = gC
	o1 = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, s+213, o1, s+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = gB
	m.StepsLeft = b - 1
	Fn2728(m, s+202, o1, s+32)
	a = m.M
	b = m.StepsLeft
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	if vR == 1 {
		goto gX
	}
	vY = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = o0
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = s + 213
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = s + 202
	m.StepsLeft = b - 1
	Fn1069(m, vY, 87, s+16)
	a = m.M
	b = m.StepsLeft
gY:
	m.G0 = s + 224
	y = oR
	goto b
q:
	goto gU
bw:
	m0 = c + 4
	uk = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if uk != 1 {
		f3 = b8
		goto ax
	}
	if uint32(bg) <= uint32(b8) {
		goto gZ
	}
	b9 = b8
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m1 = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	if uint32(m1) <= 255 {
		goto g1
	}
	m.StepsLeft = b - 1
	ur = Fn5134(m, c)
	a = m.M
	b = m.StepsLeft
	if ur != 0 {
		f3 = b9
		goto ax
	}
	ca = 0
n:
	if ca == 0 {
		goto g2
	}
	ux = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	uy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = uy
	aH = ux
	goto bx
ay:
	ca = 1
	goto n
ax:
	us = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m6 = bg - f3
	f4 = int32(uint32(m6) >> 1)
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(us) < uint32(f4+m7) {
		goto g3
	}
	m8 = m7
g4:
	m9 = m6 & -2
	if m9 != 0 {
		goto g5
	}
g6:
	uw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = uw + f4
	goto ay
gZ:
	ca = 1
	goto n
g1:
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ul = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if m2 == ul {
		goto g7
	}
	m3 = m1
	m4 = m2
g8:
	up = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(up+m4))) = uint8(m3)
	uq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = uq + 1
	m5 = b9 + 2
	if uint32(m5) < uint32(bg) {
		b9 = m5
		goto g0
	}
	goto ay
g7:
	m.StepsLeft = b - 1
	um = Fn1105(m, m0, 1)
	a = m.M
	b = m.StepsLeft
	if um != 0 {
		un = *(*int32)(unsafe.Add(a, uint32(c)+16))
		uo = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
		m3 = uo
		m4 = un
		goto g8
	}
	ca = 0
	goto n
g3:
	m.StepsLeft = b - 1
	ut = Fn1106(m, m0, f4)
	a = m.M
	b = m.StepsLeft
	if ut != 0 {
		uu = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m8 = uu
		goto g4
	}
	ca = 0
	goto n
g5:
	uv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, uv+m8<<1, f3, m9)
	goto g6
g2:
	y = 11
	goto b
by:
	if na == 34 {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	ga = 1
	nC = 12
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u2 = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	if u2 == ga {
		y = nC
		goto b
	}
	nD = 1
	nE = *(*int32)(unsafe.Add(a, uint32(aI)+176))
	gb = *(*int32)(unsafe.Add(a, uint32(aI)+172))
	if uint32(nE) < uint32(gb) {
		goto ha
	}
	gd = nD
	ge = ga
hb:
	nL = 8482634
	u5 = m.G0
	p = u5 - 224
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = ge
	nM = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, p+213, nM, p+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = gd
	m.StepsLeft = b - 1
	Fn2728(m, p+202, nM, p+32)
	a = m.M
	b = m.StepsLeft
	u6 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	if u6 == 1 {
		goto hc
	}
	vd = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = nL
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = p + 213
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 202
	m.StepsLeft = b - 1
	Fn1069(m, vd, 87, p+16)
	a = m.M
	b = m.StepsLeft
hd:
	m.G0 = p + 224
	y = nC
	goto b
g9:
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if nb == nc {
		goto he
	}
	if 1073741823 <= uint32(nb-nc) {
		goto hf
	}
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(C)+36)))
	nf = *(*int32)(unsafe.Add(a, uint32(c)))
	uF = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if uF == 1 {
		goto hg
	}
	m.StepsLeft = b - 1
	uH = Fn5138(m, c, nf, ne)
	a = m.M
	b = m.StepsLeft
	dJ = uH
az:
	if dJ == 0 {
		goto hh
	}
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = base.I64_extend_i32_u(dJ) | -489626271744
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if f5 != 0 {
		goto hi
	}
	aW = 2
hj:
	S = (dI - f5) >> 1
	aX = 0
	if aW != 0 {
		goto hk
	}
	dK = 2
hl:
	if uint32(S) <= 15 {
		goto hm
	}
	m.StepsLeft = b - 1
	uO = Fn330(m, dK, S)
	a = m.M
	b = m.StepsLeft
	if uO != 0 {
		goto R
	}
	if uint32(S) < 1073741823 {
		goto g
	}
	uP = *(*int32)(unsafe.Add(a, uint32(R)+160))
	nx = 1
	*(*int32)(unsafe.Add(a, uint32(R)+160)) = uP + nx
	m.StepsLeft = b - 1
	Fn1069(m, R, 129, 0)
	a = m.M
	b = m.StepsLeft
	uQ = *(*int32)(unsafe.Add(a, uint32(R)+160))
	*(*int32)(unsafe.Add(a, uint32(R)+160)) = uQ - nx
	ny = aX
hn:
	dM = ny
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = R + 24
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dM
	uT = *(*int32)(unsafe.Add(a, uint32(R)+24))
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = uT
	f9 = 11
	if dM == 0 {
		dN = f9
		goto S
	}
	uU = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	nz = Fn1835(m, uU, c+124, C+16)
	a = m.M
	b = m.StepsLeft
	if nz == 0 {
		dN = f9
		goto S
	}
	nA = *(*int32)(unsafe.Add(a, uint32(C)+120))
	uV = *(*int32)(unsafe.Add(a, uint32(C)+124))
	if nA == uV {
		goto ho
	}
	nB = nA
hp:
	uY = *(*int32)(unsafe.Add(a, uint32(C)+116))
	*(*int32)(unsafe.Add(a, uint32(uY+nB<<2))) = nz
	uZ = *(*int32)(unsafe.Add(a, uint32(C)+120))
	*(*int32)(unsafe.Add(a, uint32(C)+120)) = uZ + 1
	dN = 0
S:
	u0 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	u1 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(u0))) = u1
	y = dN
	goto b
he:
	uz = *(*int32)(unsafe.Add(a, uint32(c)))
	uA = *(*int32)(unsafe.Add(a, uint32(uz)+112))
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[0])))
	uC = *(*int32)(unsafe.Add(a, uint32(uB)+448))
	dJ = uC
	goto az
hf:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	uD = *(*int32)(unsafe.Add(a, uint32(cb)+160))
	nd = 1
	*(*int32)(unsafe.Add(a, uint32(cb)+160)) = uD + nd
	m.StepsLeft = b - 1
	Fn11038(m, cb, 129, 0, nd)
	a = m.M
	b = m.StepsLeft
	uE = *(*int32)(unsafe.Add(a, uint32(cb)+160))
	*(*int32)(unsafe.Add(a, uint32(cb)+160)) = uE - 1
	y = 11
	goto b
hg:
	m.StepsLeft = b - 1
	uG = Fn5137(m, c, nf, ne)
	a = m.M
	b = m.StepsLeft
	dJ = uG
	goto az
hh:
	y = 11
	goto b
hi:
	aW = f5
	goto hj
hk:
	dK = aW
	goto hl
R:
	m.StepsLeft = b - 1
	uS = Fn5975(m, R, aW, S, aX)
	a = m.M
	b = m.StepsLeft
	dM = uS
	goto aA
g:
	m.StepsLeft = b - 1
	uR = Fn5976(m, R, aW, S, aX)
	a = m.M
	b = m.StepsLeft
	dM = uR
	goto aA
hm:
	if S == 0 {
		goto R
	}
	ng = S & 3
	if 4 <= uint32(S) {
		goto hq
	}
	nk = aX
	nl = aX
hr:
	f8 = dK + nl<<1
	nm = nk
	nn = ng
hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uM = int32(*(*uint16)(unsafe.Add(a, uint32(f8))))
	no = uM | nm
	np = nn - 1
	if np != 0 {
		f8 = f8 + 2
		nm = no
		nn = np
		goto hs
	}
	nq = no
ht:
	if uint32(nq&65535) <= 255 {
		goto R
	}
	if 2 < uint32(S) {
		goto g
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	uN = *(*int32)(unsafe.Add(a, uint32(R)+112))
	nr = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[22])))
	if S == 1 {
		goto hu
	}
	if 127 < uint32(dL) {
		goto g
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+uint32(_consts[23]))))
	if ns == 255 {
		goto g
	}
	nt = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+2)))
	if 127 < uint32(nt) {
		goto g
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(nt)+uint32(_consts[23]))))
	if nu == 255 {
		goto g
	}
	nv = nr + ns<<8 + nu<<2
hv:
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	if nw != 0 {
		ny = nw
		goto hn
	}
	goto g
hq:
	bh = dK
	nh = aX
	ni = aX
hw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uI = int32(*(*uint16)(unsafe.Add(a, uint32(bh+6))))
	nj = 4
	uJ = int32(*(*uint16)(unsafe.Add(a, uint32(bh+nj))))
	uK = int32(*(*uint16)(unsafe.Add(a, uint32(bh+2))))
	uL = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	f6 = uI | (uJ | (uK | (uL | nh)))
	f7 = ni + nj
	if S&12 != f7 {
		bh = bh + 8
		nh = f6
		ni = f7
		goto hw
	}
	if ng == 0 {
		nq = f6
		goto ht
	}
	nk = f6
	nl = f7
	goto hr
hu:
	if 255 < uint32(dL) {
		goto g
	}
	nv = nr + dL<<2 + 16384
	goto hv
ho:
	m.StepsLeft = b - 1
	uW = Fn11117(m, C+112, 16, 64)
	a = m.M
	b = m.StepsLeft
	if uW == 0 {
		dN = f9
		goto S
	}
	uX = *(*int32)(unsafe.Add(a, uint32(C)+120))
	nB = uX
	goto hp
ha:
	aJ = nE
	dO = nD
	nF = ga
hx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u3 = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	switch u3 - 10 {
	case 0:
		goto hy
	default:
	case 3:
		goto hz
	}
	dP = aJ
	cc = dO
	cd = nF + 1
T:
	nK = dP + 2
	if uint32(nK) < uint32(gb) {
		aJ = nK
		dO = cc
		nF = cd
		goto hx
	}
	gd = cc
	ge = cd
	goto hb
hy:
	nJ = 1
	dP = aJ
	cc = dO + nJ
	cd = nJ
	goto T
hz:
	gc = 1
	nG = dO + gc
	nH = aJ + 2
	if uint32(gb) <= uint32(nH) {
		dP = aJ
		cc = nG
		cd = gc
		goto T
	}
	u4 = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+2)))
	if u4 == 10 {
		goto hA
	}
	nI = aJ
hB:
	dP = nI
	cc = nG
	cd = gc
	goto T
hA:
	nI = nH
	goto hB
hc:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = 1
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(p)+184)) = ce
	bi = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = bi
	*(*int32)(unsafe.Add(a, uint32(p)+188)) = bi
	nN = *(*int32)(unsafe.Add(a, uint32(bi)+112))
	*(*int32)(unsafe.Add(a, uint32(p)+176)) = nN + 7456
	*(*uint8)(unsafe.Add(a, uint32(p)+144)) = uint8(ce)
	*(*uint8)(unsafe.Add(a, uint32(p)+92)) = uint8(ce)
	*(*int64)(unsafe.Add(a, uint32(p)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(p)+164)) = uint8(ce)
	*(*uint8)(unsafe.Add(a, uint32(p)+172)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(p)+168)) = bi + 184
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = p + 88
	nO = *(*int32)(unsafe.Add(a, uint32(bi)+88))
	if nO != 0 {
		goto hC
	}
hD:
	gf = 1
aB:
	u8 = *(*int32)(unsafe.Add(a, uint32(bi+gf<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(p)+180)) = u8
	nR = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+84)) = uint8(nR)
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = nR
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = ge
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = gd
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+12)))
	va = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = nL
	if u9 != 0 {
		goto hE
	}
	nS = 8637602
hF:
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = nS
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = p + 202
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p + 213
	vb = m.G0
	nT = 16
	dQ = vb - nT
	m.G0 = dQ
	*(*int32)(unsafe.Add(a, uint32(dQ)+12)) = p
	m.StepsLeft = b - 1
	Fn6544(m, p+88, p+60, 0, 87, dQ+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = dQ + nT
	nU = *(*int32)(unsafe.Add(a, uint32(p)+72))
	if nU != 0 {
		goto hG
	}
hH:
	nV = *(*int32)(unsafe.Add(a, uint32(p)+192))
	if nV != 0 {
		goto hI
	}
hJ:
	m.StepsLeft = b - 1
	Fn3107(m, p+88)
	a = m.M
	b = m.StepsLeft
	goto hd
hC:
	nP = 2
	nQ = *(*int32)(unsafe.Add(a, uint32(nN)+568))
	if nQ == 0 {
		gf = nP
		goto aB
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(nO)+296))
	if u7 != nQ {
		gf = nP
		goto aB
	}
	goto hD
hE:
	nS = va
	goto hF
hG:
	m.StepsLeft = b - 1
	Fn1062(m, nU)
	a = m.M
	b = m.StepsLeft
	goto hH
hI:
	vc = *(*int32)(unsafe.Add(a, uint32(p)+196))
	m.StepsLeft = b - 1
	Fn3111(m, p+88, nV, vc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = 0
	goto hJ
h:
	vC = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if vC != 1 {
		goto aC
	}
	if uint32(af&65535) <= 255 {
		goto hK
	}
	m.StepsLeft = b - 1
	vH = Fn5134(m, c)
	a = m.M
	b = m.StepsLeft
	if vH != 0 {
		goto aC
	}
	y = 11
	goto b
aD:
	if uint32(nY) <= 9 {
		gt = nX
		goto aE
	}
	if uint32((cg-65)&65535) <= 25 {
		goto hL
	}
	gt = cg - 87
aE:
	if uint32(n0) <= 9 {
		gu = nZ
		goto aF
	}
	if uint32((ch-65)&65535) <= 25 {
		goto hM
	}
	gu = ch - 87
aF:
	if uint32(n2) <= 9 {
		gv = n1
		goto aG
	}
	if uint32((ci-65)&65535) <= 25 {
		goto hN
	}
	gv = ci - 87
aG:
	if uint32(n4) <= 9 {
		gw = n3
		goto aH
	}
	if uint32((cj-65)&65535) <= 25 {
		goto hO
	}
	gw = cj - 87
aH:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z + 12
	af = gu<<8 | gt<<12 | gv&255<<4 | gw&255
	goto h
bz:
	af = 8
	goto h
bE:
	if uint32(aH-cf) < 8 {
		goto o
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(cf))))
	nX = cg - 48
	nY = nX & 65535
	if uint32(nY) < 10 {
		goto aI
	}
	switch cg - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aI
	default:
	}
o:
	if aH == cf {
		goto aJ
	}
	n5 = int32(*(*uint16)(unsafe.Add(a, uint32(cf))))
	if uint32((n5-48)&65535) < 10 {
		goto aK
	}
	switch n5 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aK
	default:
	}
aJ:
	gg = 1
	n9 = 12
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ve = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	if ve == gg {
		y = n9
		goto b
	}
	oa = 1
	ob = *(*int32)(unsafe.Add(a, uint32(aK)+176))
	gh = *(*int32)(unsafe.Add(a, uint32(aK)+172))
	if uint32(ob) < uint32(gh) {
		goto hP
	}
	gj = oa
	gk = gg
hQ:
	oi = 8509093
	vh = m.G0
	q = vh - 224
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = gk
	oj = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, q+213, oj, q+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = gj
	m.StepsLeft = b - 1
	Fn2728(m, q+202, oj, q+32)
	a = m.M
	b = m.StepsLeft
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+4)))
	if vi == 1 {
		goto hR
	}
	vp = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = oi
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = q + 213
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 202
	m.StepsLeft = b - 1
	Fn1069(m, vp, 87, q+16)
	a = m.M
	b = m.StepsLeft
hS:
	m.G0 = q + 224
	y = n9
	goto b
bD:
	af = 9
	goto h
bC:
	af = 13
	goto h
bB:
	af = 10
	goto h
bA:
	af = 12
	goto h
aI:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(z)+6)))
	nZ = ch - 48
	n0 = nZ & 65535
	if uint32(n0) < 10 {
		goto hT
	}
	switch ch - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto o
	}
hT:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(z)+8)))
	n1 = ci - 48
	n2 = n1 & 65535
	if uint32(n2) < 10 {
		goto hU
	}
	switch ci - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto o
	}
hU:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(z)+10)))
	n3 = cj - 48
	n4 = n3 & 65535
	if uint32(n4) < 10 {
		goto aD
	}
	switch cj - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aD
	default:
		goto o
	}
aK:
	dR = z + 6
	if dR == aH {
		bj = dR
		goto i
	}
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	if uint32((n6-48)&65535) < 10 {
		goto aL
	}
	switch n6 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aL
	default:
		bj = dR
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bj
	goto aJ
aL:
	dS = z + 8
	if dS == aH {
		bj = dS
		goto i
	}
	n7 = int32(*(*uint16)(unsafe.Add(a, uint32(dS))))
	if uint32((n7-48)&65535) < 10 {
		goto hV
	}
	switch n7 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		bj = dS
		goto i
	}
hV:
	dT = z + 10
	if dT == aH {
		bj = dT
		goto i
	}
	n8 = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	if uint32((n8-48)&65535) < 10 {
		goto hW
	}
	switch n8 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		bj = dT
		goto i
	}
hW:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8591173
	base.Wasm_trap_unreachable()
	for {
	}
hP:
	aL = ob
	dU = oa
	oc = gg
hX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vf = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	switch vf - 10 {
	case 0:
		goto hY
	default:
	case 3:
		goto hZ
	}
	dV = aL
	ck = dU
	cl = oc + 1
U:
	oh = dV + 2
	if uint32(oh) < uint32(gh) {
		aL = oh
		dU = ck
		oc = cl
		goto hX
	}
	gj = ck
	gk = cl
	goto hQ
hY:
	og = 1
	dV = aL
	ck = dU + og
	cl = og
	goto U
hZ:
	gi = 1
	od = dU + gi
	oe = aL + 2
	if uint32(gh) <= uint32(oe) {
		dV = aL
		ck = od
		cl = gi
		goto U
	}
	vg = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+2)))
	if vg == 10 {
		goto h0
	}
	of = aL
h1:
	dV = of
	ck = od
	cl = gi
	goto U
h0:
	of = oe
	goto h1
hR:
	*(*int32)(unsafe.Add(a, uint32(q)+196)) = 1
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(q)+184)) = cm
	bk = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = bk
	*(*int32)(unsafe.Add(a, uint32(q)+188)) = bk
	ok = *(*int32)(unsafe.Add(a, uint32(bk)+112))
	*(*int32)(unsafe.Add(a, uint32(q)+176)) = ok + 7456
	*(*uint8)(unsafe.Add(a, uint32(q)+144)) = uint8(cm)
	*(*uint8)(unsafe.Add(a, uint32(q)+92)) = uint8(cm)
	*(*int64)(unsafe.Add(a, uint32(q)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(q)+164)) = uint8(cm)
	*(*uint8)(unsafe.Add(a, uint32(q)+172)) = uint8(cm)
	*(*int32)(unsafe.Add(a, uint32(q)+168)) = bk + 184
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = q + 88
	ol = *(*int32)(unsafe.Add(a, uint32(bk)+88))
	if ol != 0 {
		goto h2
	}
h3:
	gl = 1
aM:
	vk = *(*int32)(unsafe.Add(a, uint32(bk+gl<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(q)+180)) = vk
	oo = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+84)) = uint8(oo)
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = oo
	*(*int32)(unsafe.Add(a, uint32(q)+68)) = gk
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = gj
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+12)))
	vm = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = oi
	if vl != 0 {
		goto h4
	}
	op = 8637602
h5:
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = op
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = q + 202
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = q + 213
	vn = m.G0
	oq = 16
	dW = vn - oq
	m.G0 = dW
	*(*int32)(unsafe.Add(a, uint32(dW)+12)) = q
	m.StepsLeft = b - 1
	Fn6544(m, q+88, q+60, 0, 87, dW+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = dW + oq
	or = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if or != 0 {
		goto h6
	}
h7:
	os = *(*int32)(unsafe.Add(a, uint32(q)+192))
	if os != 0 {
		goto h8
	}
h9:
	m.StepsLeft = b - 1
	Fn3107(m, q+88)
	a = m.M
	b = m.StepsLeft
	goto hS
h2:
	om = 2
	on = *(*int32)(unsafe.Add(a, uint32(ok)+568))
	if on == 0 {
		gl = om
		goto aM
	}
	vj = *(*int32)(unsafe.Add(a, uint32(ol)+296))
	if vj != on {
		gl = om
		goto aM
	}
	goto h3
h4:
	op = vm
	goto h5
h6:
	m.StepsLeft = b - 1
	Fn1062(m, or)
	a = m.M
	b = m.StepsLeft
	goto h7
h8:
	vo = *(*int32)(unsafe.Add(a, uint32(q)+196))
	m.StepsLeft = b - 1
	Fn3111(m, q+88, os, vo)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = 0
	goto h9
bF:
	aN = ov
	dX = ou
	ow = gm
ia:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vr = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	switch vr - 10 {
	case 0:
		goto ib
	default:
	case 3:
		goto ic
	}
	dY = aN
	cn = dX
	co = ow + 1
V:
	oB = dY + 2
	if uint32(oB) < uint32(gn) {
		aN = oB
		dX = cn
		ow = co
		goto ia
	}
	gq = cn
	gr = co
	goto bG
ib:
	oA = 1
	dY = aN
	cn = dX + oA
	co = oA
	goto V
ic:
	gp = 1
	ox = dX + gp
	oy = aN + 2
	if uint32(gn) <= uint32(oy) {
		dY = aN
		cn = ox
		co = gp
		goto V
	}
	vs = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+2)))
	if vs == 10 {
		goto id
	}
	oz = aN
ie:
	dY = oz
	cn = ox
	co = gp
	goto V
id:
	oz = oy
	goto ie
bH:
	*(*int32)(unsafe.Add(a, uint32(r)+196)) = 1
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(r)+184)) = cp
	bl = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = bl
	*(*int32)(unsafe.Add(a, uint32(r)+188)) = bl
	oE = *(*int32)(unsafe.Add(a, uint32(bl)+112))
	*(*int32)(unsafe.Add(a, uint32(r)+176)) = oE + 7456
	*(*uint8)(unsafe.Add(a, uint32(r)+144)) = uint8(cp)
	*(*uint8)(unsafe.Add(a, uint32(r)+92)) = uint8(cp)
	*(*int64)(unsafe.Add(a, uint32(r)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(r)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(r)+164)) = uint8(cp)
	*(*uint8)(unsafe.Add(a, uint32(r)+172)) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(r)+168)) = bl + 184
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = r + 88
	oF = *(*int32)(unsafe.Add(a, uint32(bl)+88))
	if oF != 0 {
		goto ig
	}
ih:
	gs = 1
aN:
	vw = *(*int32)(unsafe.Add(a, uint32(bl+gs<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(r)+180)) = vw
	oI = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+84)) = uint8(oI)
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = oI
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = gr
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = gq
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+12)))
	vy = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = oC
	if vx != 0 {
		goto ii
	}
	oJ = 8637602
ij:
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = oJ
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = r + 202
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = r + 213
	vz = m.G0
	oK = 16
	dZ = vz - oK
	m.G0 = dZ
	*(*int32)(unsafe.Add(a, uint32(dZ)+12)) = r
	m.StepsLeft = b - 1
	Fn6544(m, r+88, r+60, 0, 87, dZ+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = dZ + oK
	oL = *(*int32)(unsafe.Add(a, uint32(r)+72))
	if oL != 0 {
		goto ik
	}
il:
	oM = *(*int32)(unsafe.Add(a, uint32(r)+192))
	if oM != 0 {
		goto im
	}
in:
	m.StepsLeft = b - 1
	Fn3107(m, r+88)
	a = m.M
	b = m.StepsLeft
	goto bI
ig:
	oG = 2
	oH = *(*int32)(unsafe.Add(a, uint32(oE)+568))
	if oH == 0 {
		gs = oG
		goto aN
	}
	vv = *(*int32)(unsafe.Add(a, uint32(oF)+296))
	if vv != oH {
		gs = oG
		goto aN
	}
	goto ih
ii:
	oJ = vy
	goto ij
ik:
	m.StepsLeft = b - 1
	Fn1062(m, oL)
	a = m.M
	b = m.StepsLeft
	goto il
im:
	vA = *(*int32)(unsafe.Add(a, uint32(r)+196))
	m.StepsLeft = b - 1
	Fn3111(m, r+88, oM, vA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = 0
	goto in
hL:
	gt = cg - 55
	goto aE
hM:
	gu = ch - 55
	goto aF
hN:
	gv = ci - 55
	goto aG
hO:
	gw = cj - 55
	goto aH
aO:
	vM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = vM + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(d1) <= uint32(d0) {
		d4 = d0
		goto aP
	}
	d2 = d0
io:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(d2))))
	if base.B2i32(gx == 34)|base.B2i32(gx == 92)|base.B2i32(uint32(gx) < 32) != 0 {
		d4 = d2
		goto aP
	}
	d3 = d2 + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d3
	if uint32(d3) < uint32(d1) {
		d2 = d3
		goto io
	}
	d4 = d3
aP:
	if uint32(d4) < uint32(d1) {
		bg = d4
		mZ = d1
		b8 = d0
		goto bv
	}
	goto q
aC:
	oP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	vI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if oP == vI {
		goto ip
	}
	oQ = oP
iq:
	vL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint16)(unsafe.Add(a, uint32(vL+oQ<<1))) = uint16(af)
	goto aO
hK:
	oN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	vD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if oN == vD {
		goto ir
	}
	oO = oN
is:
	vG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(oO+vG))) = uint8(af)
	goto aO
ir:
	m.StepsLeft = b - 1
	vE = Fn1105(m, mY, 1)
	a = m.M
	b = m.StepsLeft
	if vE != 0 {
		vF = *(*int32)(unsafe.Add(a, uint32(c)+16))
		oO = vF
		goto is
	}
	y = 11
	goto b
ip:
	m.StepsLeft = b - 1
	vJ = Fn1106(m, mY, 1)
	a = m.M
	b = m.StepsLeft
	if vJ != 0 {
		vK = *(*int32)(unsafe.Add(a, uint32(c)+16))
		oQ = vK
		goto iq
	}
	y = 11
	goto b
gV:
	aP = oT
	d5 = oS
	oU = gy
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vO = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	switch vO - 10 {
	case 0:
		goto iu
	default:
	case 3:
		goto iv
	}
	d6 = aP
	cq = d5
	cr = oU + 1
W:
	oZ = d6 + 2
	if uint32(oZ) < uint32(gz) {
		aP = oZ
		d5 = cq
		oU = cr
		goto it
	}
	gB = cq
	gC = cr
	goto gW
iu:
	oY = 1
	d6 = aP
	cq = d5 + oY
	cr = oY
	goto W
iv:
	gA = 1
	oV = d5 + gA
	oW = aP + 2
	if uint32(gz) <= uint32(oW) {
		d6 = aP
		cq = oV
		cr = gA
		goto W
	}
	vP = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+2)))
	if vP == 10 {
		goto iw
	}
	oX = aP
ix:
	d6 = oX
	cq = oV
	cr = gA
	goto W
iw:
	oX = oW
	goto ix
gX:
	*(*int32)(unsafe.Add(a, uint32(s)+196)) = 1
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(s)+184)) = cs
	bm = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(s)+192)) = bm
	*(*int32)(unsafe.Add(a, uint32(s)+188)) = bm
	o2 = *(*int32)(unsafe.Add(a, uint32(bm)+112))
	*(*int32)(unsafe.Add(a, uint32(s)+176)) = o2 + 7456
	*(*uint8)(unsafe.Add(a, uint32(s)+144)) = uint8(cs)
	*(*uint8)(unsafe.Add(a, uint32(s)+92)) = uint8(cs)
	*(*int64)(unsafe.Add(a, uint32(s)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(s)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(s)+164)) = uint8(cs)
	*(*uint8)(unsafe.Add(a, uint32(s)+172)) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(s)+168)) = bm + 184
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = s + 88
	o3 = *(*int32)(unsafe.Add(a, uint32(bm)+88))
	if o3 != 0 {
		goto iy
	}
iz:
	gD = 1
aQ:
	vT = *(*int32)(unsafe.Add(a, uint32(bm+gD<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(s)+180)) = vT
	o6 = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+84)) = uint8(o6)
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = o6
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = gC
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = gB
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+12)))
	vV = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = o0
	if vU != 0 {
		goto iA
	}
	o7 = 8637602
iB:
	*(*int32)(unsafe.Add(a, uint32(s)+60)) = o7
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = s + 202
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = s + 213
	vW = m.G0
	o8 = 16
	d7 = vW - o8
	m.G0 = d7
	*(*int32)(unsafe.Add(a, uint32(d7)+12)) = s
	m.StepsLeft = b - 1
	Fn6544(m, s+88, s+60, 0, 87, d7+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = d7 + o8
	o9 = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if o9 != 0 {
		goto iC
	}
iD:
	pa = *(*int32)(unsafe.Add(a, uint32(s)+192))
	if pa != 0 {
		goto iE
	}
iF:
	m.StepsLeft = b - 1
	Fn3107(m, s+88)
	a = m.M
	b = m.StepsLeft
	goto gY
iy:
	o4 = 2
	o5 = *(*int32)(unsafe.Add(a, uint32(o2)+568))
	if o5 == 0 {
		gD = o4
		goto aQ
	}
	vS = *(*int32)(unsafe.Add(a, uint32(o3)+296))
	if vS != o5 {
		gD = o4
		goto aQ
	}
	goto iz
iA:
	o7 = vV
	goto iB
iC:
	m.StepsLeft = b - 1
	Fn1062(m, o9)
	a = m.M
	b = m.StepsLeft
	goto iD
iE:
	vX = *(*int32)(unsafe.Add(a, uint32(s)+196))
	m.StepsLeft = b - 1
	Fn3111(m, s+88, pa, vX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+192)) = 0
	goto iF
aR:
	m.StepsLeft = b - 1
	Fn1062(m, pd)
	a = m.M
	b = m.StepsLeft
	t = y
	goto a
bK:
	pc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if pc == f2 {
		t = y
		goto a
	}
	pd = pc
	goto aR
bJ:
	pb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if pb != f2 {
		pd = pb
		goto aR
	}
	t = y
	goto a
}
func Fn7445(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, fw, d, fx, cA, fy, fz, ab, bz, bA, cB, fA, cC, fB, fC, fD int32
	var fE, fF, cD, cE, bB, fG, fH, fI, fJ, bC, fK, cF, cG, aA, cH, bD int32
	var fL, b, cI, fM, aB, bE, bF, bG, cJ, cK, cL, bH, E, L, f, bI int32
	var cM, i, fN, bJ, fO, fP, fQ, cN, cO, fR, cP, cQ, cR, e, fS, Q int32
	var fT, fU, fV, cS, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, gd, ge, gf, gg, cT, cU, gh, cV, cW, cX, R int32
	var gi, bK, gj, gk, gl, gm, gn, g, h, gp, gq, gr, cY, cZ, gs, c0 int32
	var c1, c2, ac, c3, gt, gu, gv, c4, aC, aD, aE, aF, aG, aH, aI, l int32
	var gw, t, S, A, j, bL, c5, bM, c6, bN, bO, c7, bP, c8, c9, da int32
	var db, dc, dd, bQ, de, ad, bR, df, gx, gy, gz, gA, bS, bT, dg, u int32
	var gB, dh, gC, gD, gE, aJ, bU, di, bV, dj, bW, bX, dk, bY, dl, dm int32
	var dn, do, dp, dq, bZ, dr, ae, b0, ds, gF, gG, gH, gI, b1, b2, dt int32
	var T, gJ, gK, du, dv, dw, gL, U, b3, dx, B, b4, V, gM, dy, gN int32
	var gO, dz, v, dA, b5, b6, af, b7, b8, b9, dB, dC, aK, aL, gP, gQ int32
	var gR, dD, gS, dE, dF, ca, dG, gT, gU, cb, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, dH, dI, dJ, g5, g6, g7, g8, cc, g9, ha, dK, dL int32
	var ag, dM, hb, hc, hd, dN, dO, he, hf, hg, hh, hi, hj, dP, dQ, ah int32
	var dR, hk, hl, hm, dS, hn, ho, hp, hq, dT, dU, ai, dV, hr, hs, ht int32
	var dW, hu, aM, hv, N, hw, aj, hx, dX, dY, aN, n, ak, cd, ce, aO int32
	var aP, aQ, aR, dZ, d0, d1, al, k, am, W, an, ao, O, aS, d2, aT int32
	var d3, aU, d4, aV, d5, aW, d6, aX, d7, aY, d8, aZ, d9, hy, F, ea int32
	var hz, eb, a0, ec, hA, P, X, ed, ee, hB, hC, ef, hD, hE, hF, eg int32
	var hG, hH, a1, a2, cf, hI, hJ, hK, eh, ei, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, hT, hU, hV, o, p, hW, ej, ek, hX, hY, hZ, h0, h1, h2 int32
	var h3, h4, h5, h6, h7, Y, h8, el, cg, em, h9, ia, ib, ic, id, ie int32
	var ig, ih, ii, ij, ik, ch, en, eo, ep, ci, il, im, eq, cj, er, es int32
	var et, ck, in, eu, ev, ew, ex, cl, Z, cm, io, ip, iq, ir, is, it int32
	var iu, iv, iw, ix, iy, iz, ey, ez, eA, iA, ap, iB, eB, eC, eD, eE int32
	var a3, eF, aa, iC, eG, a4, iD, iE, iF, iG, iH, iI, iJ, iK, eH, eI int32
	var G, iL, eJ, iM, iN, iO, eK, eL, eM, iP, q, cn, iQ, iR, iS, iT int32
	var iU, iV, iW, iX, iY, iZ, co, i0, eN, eO, eP, eQ, eR, cp, cq, a5 int32
	var a6, eS, eT, a7, a8, eU, w, i1, i2, a9, eV, eW, eX, eY, eZ, e0 int32
	var e1, ba, x, i3, bb, i4, i5, i6, e2, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, i7, r, cr, i8, i9, ja, jb, jc, jd, je, jf, jg int32
	var jh, cs, ji, e3, aq, ar, as, at, au, av, aw, ax, ay, H, jj, e4 int32
	var jk, jl, jm, e5, bn, bo, bp, bq, br, bs, bt, bu, bv, e6, jn, jo int32
	var y, I, jp, jq, jr, js, e7, jt, ju, e8, jv, C, jw, jx, jy, jz int32
	var e9, fa, jA, fb, fc, ct, D, jB, jC, cu, jD, jE, jF, fd, fe, jG int32
	var cv, jH, jI, jJ, ff, bw, jK, fg, cw, fh, cx, fi, cy, fj, jL, fk int32
	var fl, fm, fn, z, jM, J, jN, jO, jP, jQ, jR, jS, jT, fo, jU, jV int32
	var jW, jX, jY, cz, jZ, j0, K, fp int32
	var fq, fr, fs, ft, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc int64
	var kd, ke, kf, kg, kh, ki, kj, kk, kl, km, fu, kn, ko, kp, kq, kr int64
	var ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, fv, bx, az, by int64
	var kE int64
	_, _, _, _, _, _ = jw, jx, jy, jK, jU, jZ
	s = 0
	fw = m.G0
	d = fw - 112
	m.G0 = d
	fx = *(*int32)(unsafe.Add(a, uint32(l1)))
	fq = *(*int64)(unsafe.Add(a, uint32(fx+40)))
	if fq&-4294967296 != -523986010112 {
		goto am
	}
an:
	m.StepsLeft = c - 1
	fy = Fn7446(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if fy == 0 {
		goto ao
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l1)))
	fr = *(*int64)(unsafe.Add(a, uint32(fz+32)))
	if fr&-4294967296 != -523986010112 {
		goto ap
	}
	bA = s
	cB = 1
aq:
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 20
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25524884
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l0 | 1
	cC = d + 44
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cC
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fA
	if cB == 0 {
		goto ar
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = cD + 16
	fs = *(*int64)(unsafe.Add(a, uint32(cD+24)))
	if fs&-4294967296 != -523986010112 {
		goto as
	}
	bB = 0
at:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[0])))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+316))
	if bB == fI {
		bC = cE
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bB
	fJ = 28515
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(fJ)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 1
	bC = cE
C:
	ft = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 24
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fK
	cF = 0
	if ft&-4294967296 != -523986010112 {
		goto au
	}
	cG = cF
av:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cG
	m.StepsLeft = c - 1
	aA = Fn7574(m, l0, d+12, d+28)
	a = m.M
	c = m.StepsLeft
	if aA != 0 {
		goto aw
	}
	I = cF
ax:
	jp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jq
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25524904
	jr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	js = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(jr))) = js
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if cC != e7 {
		goto ay
	}
az:
	if I == 0 {
		goto aA
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(jt+40))) = base.I64_extend_i32_u(I)
	ju = *(*int32)(unsafe.Add(a, uint32(l1)))
	e8 = ju & -1048576
	jv = *(*int32)(unsafe.Add(a, uint32(e8)))
	if jv != 0 {
		K = I
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e8)+32))
	jw = 48
	jx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+48))))
	jy = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(C)+48)), base.Ui32(int32(80))))
	jz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+48))))
	e9 = *(*int32)(unsafe.Add(a, uint32(C)+60))
	if uint32(jz) < uint32(e9) {
		K = I
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(C)))
	jA = *(*int32)(unsafe.Add(a, uint32(fa)+968))
	if jA != 0 {
		K = I
		goto c
	}
	fb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+48))))
	fc = *(*int32)(unsafe.Add(a, uint32(C)+68))
	if fc == -1 {
		goto aB
	}
	ct = fc
aC:
	if uint32(fb) < uint32(ct) {
		K = I
		goto c
	}
	D = fa + 832
	jB = 5
	jC = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(jC+172)))
	jD = *(*int32)(unsafe.Add(a, uint32(cu)+112))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+968))
	if jE != 0 {
		goto n
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	fd = 0
	*(*uint16)(unsafe.Add(a, uint32(D)+2349)) = uint16(fd)
	fe = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+2348)) = uint8(fe)
	*(*uint8)(unsafe.Add(a, uint32(D)+2351)) = uint8(fd)
	*(*int64)(unsafe.Add(a, uint32(D)+2340)) = base.I64_extend_i32_u(fb) | base.I64_extend_i32_u(ct)<<32
	if jF == fe {
		goto aD
	}
	jW = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+2316)) = uint8(jW)
	jX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+3196))))
	if jX != 99 {
		goto n
	}
aE:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(D)+3196)), uint32(jB))
	jY = *(*int32)(unsafe.Add(a, uint32(D)))
	cz = *(*int32)(unsafe.Add(a, uint32(jY)+68))
	jZ = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cz)+1260)), base.Ui32(int32(2))))
	j0 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cz)+1276)), uint32(j0))
	m.StepsLeft = c - 1
	Fn7353(m, cz)
	a = m.M
	c = m.StepsLeft
n:
	K = I
c:
	m.G0 = d + 112
	m.StepsLeft = c
	return K
am:
	cA = base.I32_wrap_i64(fq)
	if cA != 0 {
		K = cA
		goto c
	}
	goto an
ao:
	K = 0
	goto c
ap:
	ab = base.I32_wrap_i64(fr)
	bz = 1
	bA = ab<<13&196608 | int32(uint32(ab)>>(uint(bz)%32))&3 | ab<<19&50331648 | ab<<(uint(bz)%32)&768
	cB = base.B2i32(ab&bz == 0)
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 1
	fB = 28515
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(fB)
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[0])))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+2548))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = fF + 16
	goto C
as:
	bB = base.I32_wrap_i64(fs)
	goto at
au:
	cG = base.I32_wrap_i64(ft)
	goto av
aw:
	m.StepsLeft = c - 1
	cH = Fn1018(m, aA)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bA
	bD = 0
	fL = m.G0
	b = fL - 720
	m.G0 = b
	if cH == bD {
		a9 = bD
		goto o
	}
	cI = b + 408
	m.StepsLeft = c - 1
	Fn271(m, cI, aA, cH)
	a = m.M
	c = m.StepsLeft
	fM = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if fM == -2147483648 {
		a9 = bD
		goto o
	}
	base.MemoryCopy(m, b+40, cI, int32(112))
	aB = 2
	bE = 3
	bF = 15
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	switch bG - aB {
	case 0:
		aG = bF
		aH = bE
		aI = aB
		goto p
	case 1:
		goto aF
	default:
	}
	cL = b + 100
	bH = b + 116
aG:
	E = cL
	L = bF
	f = bE
	bI = aB
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cM = b + 24
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = E + 4
	*(*int32)(unsafe.Add(a, uint32(cM))) = E
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(fN))))
	if bJ != 26219 {
		goto aH
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ge == 1 {
		goto aI
	}
	cT = 1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	gh = base.B2i32(cU == 128)
	if cU == 128 {
		goto aJ
	}
	cV = i + cT
aK:
	cW = gh
	cX = cV
aL:
	if cW != 0 {
		goto aM
	}
	R = cX
aN:
	j5 = *(*int64)(unsafe.Add(a, uint32(R)))
	if base.I64_clz(j5)&120 != 24 {
		goto b
	}
	gi = *(*int32)(unsafe.Add(a, uint32(R)))
	bK = R + 4
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if gi^1701867637|(gj^114) == 0 {
		goto aO
	}
	gk = *(*int32)(unsafe.Add(a, uint32(R)))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if gk^1702326124|(gl^114) == 0 {
		goto aP
	}
	gm = *(*int32)(unsafe.Add(a, uint32(R)))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if gm^1936482662|(gn^101) != 0 {
		goto b
	}
	g = L
	h = 2
a:
	aC = g
	aD = h
	aE = bI
	aF = E + 16
E:
	if bH != aF {
		E = aF
		L = aC
		f = aD
		bI = aE
		goto D
	}
	aG = aC
	aH = aD
	aI = aE
p:
	l = b + 316
	gw = m.G0
	t = gw - 16
	m.G0 = t
	S = 128
	A = b + 40
	fp = 100
	j = b + fp
	bL = 0
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	switch c5 - 2 {
	case 0:
		goto F
	case 1:
		goto aQ
	default:
		ad = bL
		bR = j
	}
G:
	df = bR + ad<<4
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if gx != 115 {
		goto aR
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(df)+1)))
	if gy == 100 {
		goto aS
	}
F:
	u = 0
H:
	if u == 0 {
		aJ = S
		goto q
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if gB == 1 {
		aJ = S
		goto q
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if dh == 128 {
		aJ = S
		goto q
	}
	gC = *(*int32)(unsafe.Add(a, uint32(u)+2))
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(gD)
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	*(*uint8)(unsafe.Add(a, uint32(t)+6)) = uint8(gE)
	*(*int32)(unsafe.Add(a, uint32(t))) = gC
	aJ = dh
q:
	bU = 0
	di = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	switch di - 2 {
	case 0:
		goto I
	case 1:
		goto aT
	default:
		ae = bU
		b0 = j
	}
J:
	ds = b0 + ae<<4
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	if gF != 114 {
		goto aU
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+1)))
	if gG == 103 {
		goto aV
	}
I:
	T = 0
K:
	if T == 0 {
		aK = u
		aL = S
		goto i
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if gJ == 1 {
		aK = u
		aL = S
		goto i
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if gK == 128 {
		aK = u
		aL = S
		goto i
	}
	du = T + 1
	j7 = *(*int64)(unsafe.Add(a, uint32(du)))
	dv = 8 - int32(uint32(base.I32_wrap_i64(base.I64_clz(j7)))>>3)
	dw = 0
	gL = m.G0
	U = gL - 16
	if dv&2147483646 != 2 {
		af = dw
		goto g
	}
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(U)+14)) = uint8(b3)
	*(*uint16)(unsafe.Add(a, uint32(U)+12)) = uint16(b3)
	dx = dv - 1
	B = b3
	b4 = dw
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(du+B))))
	if V != 0 {
		goto aW
	}
	gM = 0
	*(*uint8)(unsafe.Add(a, uint32(U+12+B))) = uint8(gM)
	if B == dx {
		af = V
		goto g
	}
	dy = 1
	B = B + dy
	b4 = dy
	goto L
aX:
	if a9 == 0 {
		goto aY
	}
aZ:
	m.StepsLeft = c - 1
	Fn1062(m, aA)
	a = m.M
	c = m.StepsLeft
	I = a9
	goto ax
j:
	*(*int64)(unsafe.Add(a, uint32(b)+629)) = by
	*(*uint8)(unsafe.Add(a, uint32(b)+628)) = uint8(bn)
	*(*uint16)(unsafe.Add(a, uint32(b)+638)) = uint16(bt)
	*(*uint8)(unsafe.Add(a, uint32(b)+637)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bv
	e6 = 8
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bs<<(uint(e6)%32) | br
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bq
	kE = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = kE
	jn = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = jn
	jo = m.G0
	y = jo - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(y))) = 25338922
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 21519068
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 408
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = base.I64_extend_i32_u(y+e6) | 158913789952
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = base.I64_extend_i32_u(y) | 163208757248
	m.StepsLeft = c - 1
	Fn197(m, 8389312, y+16, 21519084)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if base.B2i32(p == 0)|base.B2i32(p == 25338986) != 0 {
		bn = aq
		bo = ar
		bp = as
		bq = at
		br = au
		bs = av
		bt = aw
		bu = ax
		bv = ay
		by = az
		goto j
	}
	H = p - 8
	jj = *(*int32)(unsafe.Add(a, uint32(H)))
	e4 = jj - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = e4
	if e4 != 0 {
		bn = aq
		bo = ar
		bp = as
		bq = at
		br = au
		bs = av
		bt = aw
		bu = ax
		bv = ay
		by = az
		goto j
	}
	jk = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if jk != 0 {
		goto a0
	}
a1:
	if H == -1 {
		goto M
	}
	jm = *(*int32)(unsafe.Add(a, uint32(H)+4))
	e5 = jm - 1
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = e5
	if e5 != 0 {
		goto M
	}
	m.StepsLeft = c - 1
	Fn1062(m, H)
	a = m.M
	c = m.StepsLeft
M:
	bn = aq
	bo = ar
	bp = as
	bq = at
	br = au
	bs = av
	bt = aw
	bu = ax
	bv = ay
	by = az
	goto j
s:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if i7 == 0 {
		aq = be
		ar = bf
		as = bg
		at = bh
		au = bi
		av = bj
		aw = bk
		ax = bl
		ay = bm
		az = bx
		goto r
	}
	r = b + 320
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if cr == 0 {
		goto t
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(r)+52))
	if i8 != 0 {
		goto a2
	}
a3:
	ja = *(*int32)(unsafe.Add(a, uint32(r)+64))
	if ja != 0 {
		goto a4
	}
a5:
	jc = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if jc != 0 {
		goto a6
	}
a7:
	je = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if je != 0 {
		goto a8
	}
a9:
	jg = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if jg != 0 {
		goto ba
	}
bb:
	if cr == 25338986 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 25338986
	cs = cr - 8
	ji = *(*int32)(unsafe.Add(a, uint32(cs)))
	e3 = ji - 1
	*(*int32)(unsafe.Add(a, uint32(cs))) = e3
	if e3 != 0 {
		goto t
	}
	m.StepsLeft = c - 1
	Fn278(m, cs)
	a = m.M
	c = m.StepsLeft
t:
	aq = be
	ar = bf
	as = bg
	at = bh
	au = bi
	av = bj
	aw = bk
	ax = bl
	ay = bm
	az = bx
	goto r
N:
	if ba == 0 {
		bc = Y
		bd = N
		goto u
	}
	if e0 != 0 {
		goto bc
	}
bd:
	if eZ != 0 {
		goto be
	}
bf:
	if ba == 25338986 {
		bc = Y
		bd = N
		goto u
	}
	x = ba - 8
	i3 = *(*int32)(unsafe.Add(a, uint32(x)))
	bb = i3 - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		bc = x
		bd = bb
		goto u
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if i4 != 0 {
		goto bg
	}
bh:
	if x == -1 {
		goto O
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e2 = i6 - 1
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e2
	if e2 != 0 {
		goto O
	}
	m.StepsLeft = c - 1
	Fn1062(m, x)
	a = m.M
	c = m.StepsLeft
O:
	bc = x
	bd = bb
u:
	be = 1
	bf = 7
	bg = eV
	bh = eW
	bi = eX
	bj = bc
	bk = bd
	bl = aj
	bm = aM
	bx = fv
	goto s
bi:
	m.StepsLeft = c - 1
	Fn193(m, 4, 40)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	m.StepsLeft = c - 1
	Fn301(m, 21519933, 43, 21663768)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = b + 720
	goto aX
aF:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cJ == 0 {
		aG = bF
		aH = bE
		aI = aB
		goto p
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cL = cK
	bH = cK + cJ<<4
	goto aG
bk:
	aC = L
	aD = f
	aE = 0
	aF = E + 16
	goto E
b:
	c4 = E + 16
	if c4 != bH {
		E = c4
		goto D
	}
	aG = L
	aH = f
	aI = bI
	goto p
bl:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if gp == 1 {
		goto bm
	}
	cY = 1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	gs = base.B2i32(cZ == 128)
	if cZ == 128 {
		goto bn
	}
	c0 = i + cY
bo:
	c1 = gs
	c2 = c0
bp:
	if c1 != 0 {
		goto bq
	}
	ac = c2
br:
	j6 = *(*int64)(unsafe.Add(a, uint32(ac)))
	c3 = 3
	switch int32(uint32(base.I32_wrap_i64(base.I64_clz(j6)))>>(uint(c3)%32)) - c3 {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
		goto b
	}
aH:
	if bJ == 28267 {
		goto bl
	}
	if bJ != 28515 {
		goto b
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if fO == 1 {
		goto bu
	}
	cN = 1
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	fR = base.B2i32(cO == 128)
	if cO == 128 {
		goto bv
	}
	cP = i + cN
bw:
	cQ = fR
	cR = cP
bx:
	if cQ != 0 {
		goto by
	}
	e = cR
bz:
	j1 = *(*int64)(unsafe.Add(a, uint32(e)))
	switch int32(uint32(base.I32_wrap_i64(base.I64_clz(j1))) >> 3) {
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
	default:
		goto b
	}
bu:
	fP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cQ = base.B2i32(fQ == 0)
	cR = fP
	goto bx
bv:
	cP = cN
	goto bw
bG:
	ga = *(*int32)(unsafe.Add(a, uint32(e)))
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if ga^1751740021|(gb^28257) == 0 {
		goto bH
	}
	gc = *(*int32)(unsafe.Add(a, uint32(e)))
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if gc^2037737594|(gd^28265) != 0 {
		goto b
	}
	g = 14
	h = f
	goto a
bI:
	f9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if f9 != 1684107892 {
		goto b
	}
	g = 12
	h = f
	goto a
bJ:
	f7 = *(*int32)(unsafe.Add(a, uint32(e)))
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if f7^1869771891|(f8^25963) != 0 {
		goto bG
	}
	g = 11
	h = f
	goto a
bK:
	j3 = *(*int64)(unsafe.Add(a, uint32(e)))
	if j3 == 7812171279957583219 {
		goto bL
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(e)))
	if j4 != 7237954635114312819 {
		goto b
	}
	g = 10
	h = f
	goto a
bM:
	f3 = *(*int32)(unsafe.Add(a, uint32(e)))
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if f3^2037279088|(f4^28265) == 0 {
		goto bN
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(e)))
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if f5^1918985587|(f6^26723) != 0 {
		goto bJ
	}
	g = 8
	h = f
	goto a
bA:
	j2 = *(*int64)(unsafe.Add(a, uint32(e)))
	if j2 != 7163384661302798448 {
		goto bK
	}
	g = 6
	h = f
	goto a
bB:
	f1 = *(*int32)(unsafe.Add(a, uint32(e)))
	f2 = *(*int32)(unsafe.Add(a, uint32(e+3)))
	if f1^1852794992|(f2^1801610606) != 0 {
		goto b
	}
	g = 5
	h = f
	goto a
bF:
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if fZ^28517|(f0^114) != 0 {
		goto b
	}
	g = 4
	h = f
	goto a
bD:
	fV = *(*int32)(unsafe.Add(a, uint32(e)))
	cS = e + 4
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if fV^1701016932|(fW^116) == 0 {
		goto bO
	}
	fX = *(*int32)(unsafe.Add(a, uint32(e)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if fX^1785687397|(fY^105) != 0 {
		goto b
	}
	g = 3
	h = f
	goto a
bE:
	fU = *(*int32)(unsafe.Add(a, uint32(e)))
	if fU != 1952672100 {
		goto bI
	}
	g = 1
	h = f
	goto a
bC:
	fS = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = e + 4
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if fS^1886220131|(fT^29793) != 0 {
		goto bM
	}
	g = 0
	h = f
	goto a
by:
	e = 22688952
	goto bz
bO:
	g = 2
	h = f
	goto a
bN:
	g = 7
	h = f
	goto a
bL:
	g = 9
	h = f
	goto a
bH:
	g = 13
	h = f
	goto a
aI:
	gf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cW = base.B2i32(gg == 0)
	cX = gf
	goto aL
aJ:
	cV = cT
	goto aK
aM:
	R = 22688952
	goto aN
aO:
	g = L
	h = 0
	goto a
aP:
	g = L
	h = 1
	goto a
bm:
	gq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c1 = base.B2i32(gr == 0)
	c2 = gq
	goto bp
bn:
	c0 = cY
	goto bo
bt:
	gv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if gv == 1702195828 {
		goto bk
	}
	goto b
bs:
	gt = *(*int32)(unsafe.Add(a, uint32(ac)))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(ac+4))))
	if gt^1936482662|(gu^101) != 0 {
		goto b
	}
	aC = L
	aD = f
	aE = 1
	aF = E + 16
	goto E
bq:
	ac = 22688952
	goto br
aS:
	switch c5 - 2 {
	case 0:
		goto bP
	case 1:
		goto bQ
	default:
		bS = j
		bT = 1
	}
P:
	if uint32(ad) < uint32(bT) {
		goto bR
	}
	m.StepsLeft = c - 1
	Fn194(m, 22689104)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	switch c6 {
	case 0:
		goto F
	case 1:
		ad = bL
		bR = bM
		goto G
	default:
	}
	bN = c6
	bO = bL
bS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c7 = int32(uint32(bN) >> 1)
	bP = c7 + bO
	c8 = bM + bP<<4
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if c9 != 115 {
		db = 115
		dc = c9
		goto Q
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+1)))
	if da != 100 {
		db = fp
		dc = da
		goto Q
	}
	bQ = bP
bT:
	de = bN - c7
	if 1 < uint32(de) {
		bN = de
		bO = bQ
		goto bS
	}
	ad = bQ
	bR = bM
	goto G
Q:
	if uint32(db&255) < uint32(dc) {
		goto bU
	}
	dd = bP
bV:
	bQ = dd
	goto bT
bU:
	dd = bO
	goto bV
aR:
	u = 0
	goto H
bP:
	bS = 4
	bT = 0
	goto P
bQ:
	gz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bS = gA
	bT = gz
	goto P
bR:
	dg = 4
	u = bS + ad<<(uint(dg)%32) + dg
	goto H
i:
	gP = *(*int32)(unsafe.Add(a, uint32(A)+100))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+88)))
	if gQ != 0 {
		goto bW
	}
	dE = 128
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(A)+89)))
	if dF == dE {
		cb = dE
		goto R
	}
	ca = b + 129
	dG = dF
bX:
	gT = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+11)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(ca)+1))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = gU
	cb = dG
R:
	*(*int32)(unsafe.Add(a, uint32(l)+3)) = gP
	*(*uint8)(unsafe.Add(a, uint32(l)+10)) = uint8(cb)
	gV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+11)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(t)+11))
	*(*int32)(unsafe.Add(a, uint32(l)+14)) = gW
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(aJ)
	gX = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(l)+19)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(t)+3))
	*(*int32)(unsafe.Add(a, uint32(l)+22)) = gY
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+106)))
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(gZ)
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+104)))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(g0)
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+107)))
	*(*uint16)(unsafe.Add(a, uint32(l)+7)) = uint16(g1)
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+109)))
	*(*uint8)(unsafe.Add(a, uint32(l)+9)) = uint8(g2)
	*(*uint16)(unsafe.Add(a, uint32(l)+27)) = uint16(aK)
	*(*uint8)(unsafe.Add(a, uint32(l)+26)) = uint8(aL)
	m.G0 = t + 16
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(g3)
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+316)))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(g4)
	dH = *(*int32)(unsafe.Add(a, uint32(b)+319))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+323)))
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+324)))
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+326))
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+334))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if g5 == 0 {
		cc = bG
		goto S
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if g6 == 0 {
		cc = bG
		goto S
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	m.StepsLeft = c - 1
	Fn1062(m, g7)
	a = m.M
	c = m.StepsLeft
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	cc = g8
S:
	switch cc&255 - 1 {
	case 0:
		goto bY
	default:
	case 2:
		goto bZ
	}
v:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if he == 0 {
		goto T
	}
	hf = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if hf == 0 {
		goto T
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	m.StepsLeft = c - 1
	Fn1062(m, hg)
	a = m.M
	c = m.StepsLeft
T:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if hh != 1 {
		goto U
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if hi == 0 {
		goto U
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.StepsLeft = c - 1
	Fn1062(m, hj)
	a = m.M
	c = m.StepsLeft
U:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dQ != 0 {
		goto b0
	}
b1:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if hn != 0 {
		goto b2
	}
b3:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	if ho == 0 {
		goto V
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if hp == 0 {
		goto V
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	m.StepsLeft = c - 1
	Fn1062(m, hq)
	a = m.M
	c = m.StepsLeft
V:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dU != 0 {
		goto b4
	}
b5:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if hu != 0 {
		goto b6
	}
b7:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch hv - 1 {
	case 0:
		goto b8
	case 1:
		goto b9
	case 2:
		goto ca
	default:
		N = aH
	}
w:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	switch hw - 1 {
	case 0:
		goto cb
	case 1:
		goto cc
	default:
		aj = aI
	}
W:
	hx = *(*int32)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[27])))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	dY = 6
	aN = 1
	n = 0
	switch aG&255 - aN {
	case 0:
		goto cd
	case 1:
		goto ce
	case 2:
		goto cf
	case 3:
		goto cg
	case 4:
		goto ch
	case 5:
		goto ci
	case 6:
		goto cj
	case 7:
		goto ck
	case 8:
		goto cl
	case 9:
		goto cm
	case 10:
		goto cn
	case 11:
		goto co
	case 12:
		goto cp
	case 13:
		goto cq
	case 14:
		a1 = n
		a2 = aN
		cf = s
		goto x
	default:
		al = n
		k = 22689028
		am = aN
		W = dY
		an = n
		ao = s
		O = s
	}
k:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	d2 = 255
	if base.B2i32(base.B2i32(uint32((aS-48)&d2) < 10)|base.B2i32(uint32((aS&223-65)&d2) <= 25)|base.B2i32(aS == 45) == 0)&base.B2i32(aS != 95) != 0 {
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	d3 = 255
	if base.B2i32(base.B2i32(uint32((aT-48)&d3) < 10)|base.B2i32(uint32((aT&223-65)&d3) < 26)|base.B2i32(aT == 95) == 0)&base.B2i32(aT != 45) != 0 {
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	d4 = 255
	if base.B2i32(base.B2i32(uint32((aU-48)&d4) < 10)|base.B2i32(uint32((aU&223-65)&d4) < 26)|base.B2i32(aU == 95) == 0)&base.B2i32(aU != 45) != 0 {
		goto d
	}
	if al != 0 {
		goto e
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	d5 = 255
	if base.B2i32(base.B2i32(uint32((aV-48)&d5) < 10)|base.B2i32(uint32((aV&223-65)&d5) < 26)|base.B2i32(aV == 95) == 0)&base.B2i32(aV != 45) != 0 {
		goto d
	}
	if ao != 0 {
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	d6 = 255
	if base.B2i32(base.B2i32(uint32((aW-48)&d6) < 10)|base.B2i32(uint32((aW&223-65)&d6) < 26)|base.B2i32(aW == 95) == 0)&base.B2i32(aW != 45) != 0 {
		goto d
	}
	if an != 0 {
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	d7 = 255
	if base.B2i32(base.B2i32(uint32((aX-48)&d7) < 10)|base.B2i32(uint32((aX&223-65)&d7) < 26)|base.B2i32(aX == 95) == 0)&base.B2i32(aX != 45) != 0 {
		goto d
	}
	if am != 0 {
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	d8 = 255
	if base.B2i32(base.B2i32(uint32((aY-48)&d8) < 10)|base.B2i32(uint32((aY&223-65)&d8) < 26)|base.B2i32(aY == 95) == 0)&base.B2i32(aY != 45) != 0 {
		goto d
	}
	if O != 0 {
		goto e
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+7)))
	d9 = 255
	if base.B2i32(uint32((aZ-48)&d9) < 10)|base.B2i32(uint32((aZ&223-65)&d9) < 26)|base.B2i32(aZ == 45) != 0 {
		goto e
	}
	if aZ == 95 {
		a1 = W
		a2 = k
		cf = O
		goto x
	}
d:
	hy = m.G0
	F = hy - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 63
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 22761230
	ea = 1
	*(*uint16)(unsafe.Add(a, uint32(F)+28)) = uint16(ea)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 22761264
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = F + 12
	hz = m.G0
	eb = 16
	a0 = hz - eb
	m.G0 = a0
	ec = F + 20
	ka = *(*int64)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = ec
	*(*int64)(unsafe.Add(a, uint32(a0)+4)) = ka
	hA = m.G0
	P = hA - eb
	m.G0 = P
	X = a0 + 4
	ed = *(*int32)(unsafe.Add(a, uint32(X)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if ee&ea != 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = X
	hF = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(X)+8))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+8)))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+9)))
	m.StepsLeft = c - 1
	Fn535(m, P, 25335264, hF, hG, hH)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	switch di - 2 {
	case 0:
		goto cs
	case 1:
		goto ct
	default:
		b1 = j
		b2 = 1
	}
X:
	if uint32(ae) < uint32(b2) {
		goto cu
	}
	m.StepsLeft = c - 1
	Fn194(m, 22689104)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	switch dj {
	case 0:
		goto I
	case 1:
		ae = bU
		b0 = bV
		goto J
	default:
	}
	bW = dj
	bX = bU
cv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dk = int32(uint32(bW) >> 1)
	bY = dk + bX
	dl = bV + bY<<4
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if dm != 114 {
		do = 114
		dp = dm
		goto Y
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+1)))
	if dn != 103 {
		do = 103
		dp = dn
		goto Y
	}
	bZ = bY
cw:
	dr = bW - dk
	if 1 < uint32(dr) {
		bW = dr
		bX = bZ
		goto cv
	}
	ae = bZ
	b0 = bV
	goto J
Y:
	if uint32(do&255) < uint32(dp) {
		goto cx
	}
	dq = bY
cy:
	bZ = dq
	goto cw
cx:
	dq = bX
	goto cy
aU:
	T = 0
	goto K
cs:
	b1 = 4
	b2 = 0
	goto X
ct:
	gH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b1 = gI
	b2 = gH
	goto X
cu:
	dt = 4
	T = b1 + ae<<(uint(dt)%32) + dt
	goto K
cz:
	aK = int32(uint32(dC&16776960) >> 8)
	aL = dC
	goto i
y:
	dB = 255
	dC = b8&dB | (b9&dB<<8 | b7<<16)
	goto cz
g:
	b7 = af
	b8 = 128
	b9 = 1
	goto y
cA:
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(U)+12)))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(U)+14)))
	dz = 16
	v = gN | gO<<(uint(dz)%32)
	dA = (v + 2139062143) & -2139062144
	if base.I32_clz(v)&56 == dz {
		goto cB
	}
	if dA&(v+1179010630|(-1347440721-v)) != 0 {
		af = V
		goto g
	}
	b7 = int32(uint32(v) >> 16)
	b8 = v
	b9 = int32(uint32(v) >> 8)
	goto y
aW:
	if base.B2i32(V < 0)|b4 != 0 {
		af = V
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(U+12+B))) = uint8(V)
	if B == dx {
		goto cA
	}
	B = B + 1
	b4 = 0
	goto L
cB:
	b5 = v | 538976288
	if dA&(-522133280-b5|(b5+84215045)) != 0 {
		af = b5
		goto g
	}
	b6 = (int32(uint32((v+2039583)&(16448250-v)^-1)>>2) | 14671839) & v
	b7 = int32(uint32(b6) >> 16)
	b8 = b6
	b9 = int32(uint32(b6) >> 8)
	goto y
bW:
	gR = *(*int32)(unsafe.Add(a, uint32(A)+96))
	if gR != 0 {
		dD = *(*int32)(unsafe.Add(a, uint32(A)+92))
		gS = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
		ca = dD
		dG = gS
		goto bX
	}
	cb = 128
	goto R
Z:
	m.StepsLeft = c - 1
	Fn1062(m, dO)
	a = m.M
	c = m.StepsLeft
	goto v
bZ:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dK == 0 {
		goto v
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ag = dL + 8
	dM = dK
cC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ag-4))))
	if hb == 0 {
		goto aa
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if hc == 0 {
		goto aa
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = c - 1
	Fn1062(m, hd)
	a = m.M
	c = m.StepsLeft
aa:
	dN = dM - 1
	if dN != 0 {
		ag = ag + 16
		dM = dN
		goto cC
	}
	dO = dL
	goto Z
bY:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if g9 == 0 {
		goto v
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dO = ha
	goto Z
b0:
	ah = dP + 8
	dR = dQ
cD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(ah-4))))
	if hk == 0 {
		goto ab
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if hl == 0 {
		goto ab
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.StepsLeft = c - 1
	Fn1062(m, hm)
	a = m.M
	c = m.StepsLeft
ab:
	dS = dR - 1
	if dS != 0 {
		ah = ah + 16
		dR = dS
		goto cD
	}
	goto b1
b2:
	m.StepsLeft = c - 1
	Fn1062(m, dP)
	a = m.M
	c = m.StepsLeft
	goto b3
b4:
	ai = dT
	dV = dU
cE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if hr == 0 {
		goto ac
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if hs == 0 {
		goto ac
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	m.StepsLeft = c - 1
	Fn1062(m, ht)
	a = m.M
	c = m.StepsLeft
ac:
	dW = dV - 1
	if dW != 0 {
		ai = ai + 16
		dV = dW
		goto cE
	}
	goto b5
b6:
	m.StepsLeft = c - 1
	Fn1062(m, dT)
	a = m.M
	c = m.StepsLeft
	goto b7
ca:
	N = 2
	goto w
b9:
	N = 1
	goto w
b8:
	N = 0
	goto w
cc:
	aj = 1
	goto W
cb:
	aj = 0
	goto W
x:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(hI)
	hJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	*(*uint16)(unsafe.Add(a, uint32(b)+214)) = uint16(hJ)
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j8
	*(*uint16)(unsafe.Add(a, uint32(b)+222)) = uint16(dJ)
	*(*uint8)(unsafe.Add(a, uint32(b)+221)) = uint8(dI)
	*(*int32)(unsafe.Add(a, uint32(b)+217)) = dH
	hK = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+252)) = uint16(hK)
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a2
	eh = b + 214
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eh
	ei = b + 256
	m.StepsLeft = c - 1
	Fn272(m, ei, b+240)
	a = m.M
	c = m.StepsLeft
	kb = *(*int64)(unsafe.Add(a, uint32(b)+256))
	if kb != 2 {
		goto ad
	}
	hL = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+640)) = uint16(hL)
	*(*int64)(unsafe.Add(a, uint32(b)+628)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = eh
	m.StepsLeft = c - 1
	Fn272(m, ei, b+628)
	a = m.M
	c = m.StepsLeft
	kc = *(*int64)(unsafe.Add(a, uint32(b)+256))
	if kc != 2 {
		goto ad
	}
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+273)))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(b+275))))
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+294)))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+293)))
	kd = *(*int64)(unsafe.Add(a, uint32(b)+285))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+284)))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+280))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+276))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+268))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+264))
	bn = hQ
	bo = hU
	bp = hP
	bq = hV
	br = hT
	bs = hM | hN<<16
	bt = hO
	bu = hR
	bv = hS
	by = kd
	goto j
ae:
	al = n
	k = dZ
	am = 0
	W = d0
	an = d1
	ao = s
	O = s
	goto k
l:
	al = aO
	k = aP
	am = 0
	W = aQ
	an = n
	ao = aR
	O = s
	goto k
z:
	aO = n
	aP = cd
	aQ = ce
	aR = 0
	goto l
h:
	al = n
	k = ak
	am = aN
	W = dY
	an = n
	ao = s
	O = s
	goto k
cq:
	ak = 22689086
	goto h
cp:
	ak = 22689080
	goto h
co:
	aO = n
	aP = 22689076
	aQ = 4
	aR = 1
	goto l
cn:
	ak = 22689070
	goto h
cm:
	cd = 22688972
	ce = 8
	goto z
cl:
	cd = 22688988
	ce = 8
	goto z
ck:
	ak = 22689064
	goto h
cj:
	ak = 22689058
	goto h
ci:
	cd = 22688980
	ce = 8
	goto z
ch:
	al = n
	k = 22689051
	am = 0
	W = 7
	an = n
	ao = s
	O = 1
	goto k
cg:
	aO = 1
	aP = 22689048
	aQ = 3
	aR = 0
	goto l
cf:
	dZ = 22689043
	d0 = 5
	d1 = 1
	goto ae
ce:
	dZ = 22689038
	d0 = 5
	d1 = 1
	goto ae
cd:
	aO = n
	aP = 22689034
	aQ = 4
	aR = 1
	goto l
e:
	a1 = W
	a2 = k
	cf = O
	goto x
cr:
	hB = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = int32(uint32(ee) >> 1)
	*(*int32)(unsafe.Add(a, uint32(P))) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(X)+8))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+8)))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+9)))
	m.StepsLeft = c - 1
	Fn535(m, P, 25335236, hC, hD, hE)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	o = *(*int32)(unsafe.Add(a, uint32(b)+308))
	p = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if p != 0 {
		goto cF
	}
	hW = *(*int32)(unsafe.Add(a, uint32(o)))
	ej = hW
cG:
	if ej&8 != 0 {
		goto cH
	}
	Y = 0
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = Y
	if p != 0 {
		goto cJ
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(o)))
	el = h8
cK:
	cg = el & 32
	if cg == 0 {
		cj = dI
		er = dH
		es = dJ
		et = cf
		ck = s
		goto af
	}
	em = b + 544
	m.StepsLeft = c - 1
	Fn11127(m, em, b+240, 22687312, 28, 7193259173812724852, 316, 22679236)
	a = m.M
	c = m.StepsLeft
	kh = *(*int64)(unsafe.Add(a, uint32(b)+544))
	if kh != 2 {
		goto ag
	}
	h9 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+640)) = uint16(h9)
	*(*int64)(unsafe.Add(a, uint32(b)+628)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = b + 214
	m.StepsLeft = c - 1
	Fn11127(m, em, b+628, 22687312, 28, 7193259173812724852, 316, 22679236)
	a = m.M
	c = m.StepsLeft
	ki = *(*int64)(unsafe.Add(a, uint32(b)+544))
	if ki != 2 {
		goto ag
	}
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(b)+561)))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(b+563))))
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(b)+582)))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(b)+581)))
	kj = *(*int64)(unsafe.Add(a, uint32(b)+573))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(b)+572)))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+568))
	ih = *(*int32)(unsafe.Add(a, uint32(b)+564))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(b)+560)))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+556))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+552))
	be = ie
	bf = ij
	bg = id
	bh = ik
	bi = ii
	bj = ia | ib<<16
	bk = ic
	bl = ig
	bm = ih
	bx = kj
	goto s
cF:
	ej = o
	goto cG
cH:
	ek = b + 408
	m.StepsLeft = c - 1
	Fn11127(m, ek, b+240, 22669240, 84, 7764693487234933876, 807, 21664808)
	a = m.M
	c = m.StepsLeft
	ke = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if ke != 2 {
		goto cL
	}
	hX = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+640)) = uint16(hX)
	*(*int64)(unsafe.Add(a, uint32(b)+628)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = b + 214
	m.StepsLeft = c - 1
	Fn11127(m, ek, b+628, 22669240, 84, 7764693487234933876, 807, 21664808)
	a = m.M
	c = m.StepsLeft
	kf = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if kf == 2 {
		hY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+425)))
		hZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+427))))
		h0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+446)))
		h1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+445)))
		kg = *(*int64)(unsafe.Add(a, uint32(b)+437))
		h2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+436)))
		h3 = *(*int32)(unsafe.Add(a, uint32(b)+432))
		h4 = *(*int32)(unsafe.Add(a, uint32(b)+428))
		h5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
		h6 = *(*int32)(unsafe.Add(a, uint32(b)+420))
		h7 = *(*int32)(unsafe.Add(a, uint32(b)+416))
		aq = h2
		ar = h6
		as = h1
		at = h7
		au = h5
		av = hY | hZ<<16
		aw = h0
		ax = h3
		ay = h4
		az = kg
		goto r
	}
cL:
	base.MemoryCopy(m, b+320, b+456, int32(88))
	Y = 1
	goto cI
af:
	if p != 0 {
		goto cM
	}
	in = *(*int32)(unsafe.Add(a, uint32(o)))
	eu = in
cN:
	ev = eu & 16
	if ev == 0 {
		goto cO
	}
	cl = a1
	Z = b + 214
	cm = a2
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = cm
	m.StepsLeft = c - 1
	Fn275(m, b+16, 22688180, 19, b+628, 0)
	a = m.M
	c = m.StepsLeft
	io = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if io == 1 {
		goto cQ
	}
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+24)))
	*(*uint16)(unsafe.Add(a, uint32(b)+712)) = uint16(iq)
	kk = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = km
	m.StepsLeft = c - 1
	Fn276(m, b+628, 22688724, b+688)
	a = m.M
	c = m.StepsLeft
cR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = b + 660
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = cm
	m.StepsLeft = c - 1
	Fn275(m, b+8, 22688180, 19, b+688, 0)
	a = m.M
	c = m.StepsLeft
	ir = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ir == 1 {
		goto cS
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(b)+660)))
	if it != 117 {
		goto f
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+661)))
	if iu != 110 {
		goto f
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+662)))
	if iv != 100 {
		goto f
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+663)))
	if iw != 128 {
		goto f
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(b)+667)))
	if ix != 128 {
		goto f
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	if iy != 128 {
		goto f
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+678)))
	if iz == 128 {
		goto cT
	}
f:
	m.StepsLeft = c - 1
	Fn277(m, b+628)
	a = m.M
	c = m.StepsLeft
	goto cR
cJ:
	el = o
	goto cK
ag:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+596))
	en = *(*int32)(unsafe.Add(a, uint32(b)+616))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+608))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+604))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+592))
	if ci != 0 {
		goto cU
	}
	im = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	eq = im
cV:
	if eq == 256 {
		cj = ch
		er = en
		es = ep
		et = eo
		ck = ci
		goto af
	}
	eV = 0
	eW = 21663816
	eX = 6
	eY = ch
	eZ = en
	e0 = ep
	e1 = eo
	ba = ci
	fv = 7193259173812724852
	goto N
cU:
	il = *(*int32)(unsafe.Add(a, uint32(b)+600))
	eq = il
	goto cV
cM:
	eu = o
	goto cN
cO:
	ew = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+252)) = uint16(ew)
	ex = 22788500
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 1
	cl = ew
	Z = ex
	cm = 1
	goto cP
ah:
	if p == 0 {
		goto cW
	}
	ap = o
cX:
	if p == 0 {
		goto cY
	}
	eB = o
cZ:
	if dX&1 != 0 {
		goto c0
	}
	eC = 536870912
c1:
	if dX != 0 {
		goto c2
	}
	eD = 0
c3:
	if aM == 1 {
		goto c4
	}
	eE = -2147483648
c5:
	a3 = int32(uint32(hx)>>24) | eD | eE
	eF = N & 255
	if eF == 3 {
		goto c6
	}
	switch eF - 1 {
	case 0:
		goto c7
	case 1:
		aa = a3 | 134217728
		goto A
	default:
	}
	aa = a3 | 134218496
A:
	if p == 0 {
		goto c8
	}
	eG = o
c9:
	switch aj & 255 {
	case 0:
		goto da
	default:
	case 2:
		goto db
	}
	a4 = aa&-33558529 | 33554432
ai:
	kn = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kt
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(b+331))))
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+329)))
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+350)))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+349)))
	ku = *(*int64)(unsafe.Add(a, uint32(b)+341))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+340)))
	iI = *(*int32)(unsafe.Add(a, uint32(b)+336))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+328)))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+324))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if base.B2i32(p == 0)|base.B2i32(p == 25338986) != 0 {
		goto m
	}
	G = p - 8
	iL = *(*int32)(unsafe.Add(a, uint32(G)))
	eJ = iL - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = eJ
	if eJ != 0 {
		goto m
	}
	iM = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if iM != 0 {
		goto dc
	}
dd:
	if G == -1 {
		goto m
	}
	iO = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eK = iO - 1
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = eK
	if eK != 0 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, G)
	a = m.M
	c = m.StepsLeft
m:
	if Y != 0 {
		goto de
	}
	eO = 21663684
df:
	eP = 0
	if cg == eP {
		eQ = eP
		goto aj
	}
	if ck == 0 {
		eQ = cj
		goto aj
	}
	m.StepsLeft = c - 1
	Fn301(m, 21519933, 43, 21663784)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eA = ip
	goto ah
cT:
	ey = int32(uint32(ev) >> 4)
	ez = 0
	fu = -3943133318640475020
	if cg != 0 {
		goto dg
	}
	be = 1
	bf = 7
	bg = ey
	bh = ez
	bi = 1
	bj = Y
	bk = N
	bl = aj
	bm = aM
	bx = fu
	goto s
cS:
	is = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eA = is
	goto ah
dg:
	eV = ey
	eW = ez
	eX = 1
	eY = cj
	eZ = er
	e0 = es
	e1 = et
	ba = ck
	fv = fu
	goto N
cW:
	iA = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = iA
	goto cX
cY:
	iB = *(*int32)(unsafe.Add(a, uint32(o)))
	eB = iB
	goto cZ
c0:
	eC = 536870920
	goto c1
c2:
	eD = eC
	goto c3
c4:
	eE = -1879047168
	goto c5
c6:
	aa = a3
	goto A
c7:
	aa = a3 | 134218240
	goto A
c8:
	iC = *(*int32)(unsafe.Add(a, uint32(o)))
	eG = iC
	goto c9
da:
	a4 = aa | 33558528
	goto ai
db:
	a4 = aa & -33558529
	goto ai
dc:
	iN = *(*int32)(unsafe.Add(a, uint32(G)+8))
	m.StepsLeft = c - 1
	Fn1062(m, iN)
	a = m.M
	c = m.StepsLeft
	goto dd
de:
	eL = 16
	eM = iE | iD<<(uint(eL)%32)
	*(*uint16)(unsafe.Add(a, uint32(b)+417)) = uint16(eM)
	iP = int32(uint32(eM) >> (uint(eL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+419))) = uint8(iP)
	*(*uint16)(unsafe.Add(a, uint32(b)+438)) = uint16(iF)
	*(*uint8)(unsafe.Add(a, uint32(b)+437)) = uint8(iG)
	*(*int64)(unsafe.Add(a, uint32(b)+429)) = ku
	*(*uint8)(unsafe.Add(a, uint32(b)+428)) = uint8(iH)
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = iI
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = iJ
	*(*uint8)(unsafe.Add(a, uint32(b)+416)) = uint8(iK)
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = eI
	kv = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kB
	if eI != 0 {
		goto bj
	}
	q = b + 408
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	if cn == 0 {
		goto B
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if iQ != 0 {
		goto dh
	}
di:
	iS = *(*int32)(unsafe.Add(a, uint32(q)+64))
	if iS != 0 {
		goto dj
	}
dk:
	iU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if iU != 0 {
		goto dl
	}
dm:
	iW = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if iW != 0 {
		goto dn
	}
do:
	iY = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if iY != 0 {
		goto dp
	}
dq:
	if cn == 25338986 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 25338986
	co = cn - 8
	i0 = *(*int32)(unsafe.Add(a, uint32(co)))
	eN = i0 - 1
	*(*int32)(unsafe.Add(a, uint32(co))) = eN
	if eN != 0 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn278(m, co)
	a = m.M
	c = m.StepsLeft
B:
	eO = eH
	goto df
dh:
	iR = *(*int32)(unsafe.Add(a, uint32(q)+44))
	m.StepsLeft = c - 1
	Fn1062(m, iR)
	a = m.M
	c = m.StepsLeft
	goto di
dj:
	iT = *(*int32)(unsafe.Add(a, uint32(q)+56))
	m.StepsLeft = c - 1
	Fn1062(m, iT)
	a = m.M
	c = m.StepsLeft
	goto dk
dl:
	iV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = c - 1
	Fn1062(m, iV)
	a = m.M
	c = m.StepsLeft
	goto dm
dn:
	iX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = c - 1
	Fn1062(m, iX)
	a = m.M
	c = m.StepsLeft
	goto do
dp:
	iZ = *(*int32)(unsafe.Add(a, uint32(q)+28))
	m.StepsLeft = c - 1
	Fn1062(m, iZ)
	a = m.M
	c = m.StepsLeft
	goto dq
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = 25241712
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = 25239528
	eR = eB<<5&96 | a4&-1073741921 | 1073741824
	if ap&256 != 0 {
		goto dr
	}
	cp = 2
ds:
	if ap&128 != 0 {
		goto dt
	}
	cq = cp
du:
	if a4&536870912 != 0 {
		goto dv
	}
	a5 = eR&-536870921 | cq&536870920
dw:
	if a5&268435456 != 0 {
		goto dx
	}
	a6 = a5 & -268436481
dy:
	if ap&1024 != 0 {
		goto dz
	}
	eS = 134218240
dA:
	if ap&512 != 0 {
		goto dB
	}
	eT = 134217728
dC:
	if a6&134217728 != 0 {
		goto dD
	}
	a7 = a6&-134218497 | eT
dE:
	if a7&67108864 != 0 {
		goto dF
	}
	a8 = a7&-67110913 | cq&67110912
dG:
	if a8&33554432 != 0 {
		goto dH
	}
	eU = a8 & -33558529
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eU
	kC = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kC
	m.StepsLeft = c - 1
	w = Fn1061(m, 40)
	a = m.M
	c = m.StepsLeft
	if w == 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = eA*12 + 22688676
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 21532192
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = eO
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 21663684
	*(*int32)(unsafe.Add(a, uint32(w))) = 21532276
	kD = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(w)+20)) = kD
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = i1
	i2 = int32(uint32(eG)>>6) & 1
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(i2)
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = eQ
	a9 = w
	goto o
dr:
	cp = 536870922
	goto ds
dt:
	cq = cp | 67110912
	goto du
dv:
	a5 = eR
	goto dw
dx:
	a6 = a5
	goto dy
dz:
	eS = 134218496
	goto dA
dB:
	eT = eS
	goto dC
dD:
	a7 = a6
	goto dE
dF:
	a8 = a7
	goto dG
dH:
	eU = a8
	goto dI
bc:
	m.StepsLeft = c - 1
	Fn1062(m, eY)
	a = m.M
	c = m.StepsLeft
	goto bd
be:
	m.StepsLeft = c - 1
	Fn1062(m, e1)
	a = m.M
	c = m.StepsLeft
	goto bf
bg:
	i5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	m.StepsLeft = c - 1
	Fn1062(m, i5)
	a = m.M
	c = m.StepsLeft
	goto bh
a2:
	i9 = *(*int32)(unsafe.Add(a, uint32(r)+44))
	m.StepsLeft = c - 1
	Fn1062(m, i9)
	a = m.M
	c = m.StepsLeft
	goto a3
a4:
	jb = *(*int32)(unsafe.Add(a, uint32(r)+56))
	m.StepsLeft = c - 1
	Fn1062(m, jb)
	a = m.M
	c = m.StepsLeft
	goto a5
a6:
	jd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = c - 1
	Fn1062(m, jd)
	a = m.M
	c = m.StepsLeft
	goto a7
a8:
	jf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	m.StepsLeft = c - 1
	Fn1062(m, jf)
	a = m.M
	c = m.StepsLeft
	goto a9
ba:
	jh = *(*int32)(unsafe.Add(a, uint32(r)+28))
	m.StepsLeft = c - 1
	Fn1062(m, jh)
	a = m.M
	c = m.StepsLeft
	goto bb
a0:
	jl = *(*int32)(unsafe.Add(a, uint32(H)+8))
	m.StepsLeft = c - 1
	Fn1062(m, jl)
	a = m.M
	c = m.StepsLeft
	goto a1
aY:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto aZ
ay:
	m.StepsLeft = c - 1
	Fn1062(m, e7)
	a = m.M
	c = m.StepsLeft
	goto az
aA:
	K = 0
	goto c
aB:
	ct = e9
	goto aC
aD:
	jG = *(*int32)(unsafe.Add(a, uint32(D)))
	cv = *(*int32)(unsafe.Add(a, uint32(jG)+68))
	if cv != cu {
		goto ak
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cu)+112))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+968))
	if jI&-2 == 2 {
		goto ak
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cv)+112))
	ff = 1
	*(*uint8)(unsafe.Add(a, uint32(jJ)+3668)) = uint8(ff)
	bw = *(*int32)(unsafe.Add(a, uint32(cv)+112))
	jK = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bw)+4020)), base.Ui32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(bw)+944))
	if fg == 0 {
		goto al
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bw)+940))
	fh = fg << 2
	cx = fh - 4
	fi = 28
	if cx&fi != fi {
		goto dJ
	}
	fn = cw
dK:
	if uint32(cx) < 28 {
		goto al
	}
	z = fn
dL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jM = *(*int32)(unsafe.Add(a, uint32(z)))
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(jM)+2316)) = uint8(J)
	jN = *(*int32)(unsafe.Add(a, uint32(z+4)))
	*(*uint8)(unsafe.Add(a, uint32(jN)+2316)) = uint8(J)
	jO = *(*int32)(unsafe.Add(a, uint32(z+8)))
	*(*uint8)(unsafe.Add(a, uint32(jO)+2316)) = uint8(J)
	jP = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*uint8)(unsafe.Add(a, uint32(jP)+2316)) = uint8(J)
	jQ = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*uint8)(unsafe.Add(a, uint32(jQ)+2316)) = uint8(J)
	jR = *(*int32)(unsafe.Add(a, uint32(z+20)))
	*(*uint8)(unsafe.Add(a, uint32(jR)+2316)) = uint8(J)
	jS = *(*int32)(unsafe.Add(a, uint32(z+24)))
	*(*uint8)(unsafe.Add(a, uint32(jS)+2316)) = uint8(J)
	jT = *(*int32)(unsafe.Add(a, uint32(z+28)))
	*(*uint8)(unsafe.Add(a, uint32(jT)+2316)) = uint8(J)
	fo = z + 32
	if fo != cw+fh {
		z = fo
		goto dL
	}
al:
	jU = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bw)+4020)), base.Ui32(int32(1))))
	jV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+3196))))
	if jV == 99 {
		goto aE
	}
	goto n
ak:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	cy = cw
	fj = 0 - (int32(uint32(cx)>>2)+1)&7
dM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cy)))
	fk = 1
	*(*uint8)(unsafe.Add(a, uint32(jL)+2316)) = uint8(fk)
	fl = cy + 4
	fm = fj + fk
	if fm != 0 {
		cy = fl
		fj = fm
		goto dM
	}
	fn = fl
	goto dK
}
