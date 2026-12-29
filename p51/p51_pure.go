//go:build !arm64 && !amd64

package p51

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p50"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn78(m *base.Module) {
	return
}
func Fn216(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var fr, u, a2, a3, a4, fs, a5, ft, a6, n, fu, a7, cu, cv, cw, o int32
	var fv, a8, cx, cy, cz, a9, cA, fw, F, ad, cB, cC, aw, ae, ax, fx int32
	var G, af, cD, ay, cE, L, cF, az, cG, ba, cH, cI, cJ, cK, cL, aA int32
	var bb, cM, cN, ag, cO, aB, cP, cQ, cR, cS, cT, bc, cU, N, bd, be int32
	var ah, cV, O, fy, bf, cW, cX, cY, cZ, c0, aC, c1, ai, aD, P, aj int32
	var bg, bh, aE, c2, c3, c4, c5, bi, c6, Q, c7, bj, c8, c9, da, bk int32
	var aF, db, dc, R, dd, aG, de, bl, df, dg, dh, di, dj, aH, bm, dk int32
	var dl, ak, dm, aI, dn, do, dp, dq, dr, bn, ds, S, bo, bp, al, dt int32
	var T, fz, bq, du, dv, dw, dx, dy, aJ, dz, am, aK, U, an, br, bs int32
	var aL, dA, dB, dC, dD, bt, dE, V, dF, bu, dG, dH, dI, bv, aM, dJ int32
	var D, dK, dL, dM, bw, dN, dO, aN, aO, dP, bx, q, dQ, dR, dS, by float64
	var dT, dU, aP, H, dV, dW, dX, bz, dY, dZ, W, bA, bB, d0, fA, ao float64
	var fB, bC, d1, fC, fD, fE, fF, bD, d2, fG, d3, d4, fH, fI, fJ, d5 float64
	var bE, bF, d6, fK, ap, fL, bG, d7, fM, fN, fO, fP, bH, d8, fQ, d9 float64
	var ea, fR, fS, fT, eb, ec, fU, ed, bI, ee, bJ, bK, ef, eg, eh, bL float64
	var ei, i, c, ej, e, X, Y, f, v, s, aQ, aq, ek, bM, el, fV float64
	var bN, em, fW, fX, aR, ar, fY, en, fZ, f0, aS, eo, bO, aT, ep, eq float64
	var bP, er, f1, es, et, eu, Z, bQ, f2, bR, ev, j, d, ew, g, aa float64
	var ab, h, w, t, bS, ex, bT, K, bU, f3, f4, f5, f6, f7, bV, bW float64
	var f8, aU, f9, bX, ga, gb, as, k, I, x, bY, y, ey, ez, gc, gd float64
	var eA, eB, bZ, aV, ge, z, J, A, b0, B, eC, eD, gf, gg, eE, eF float64
	var b1, aW, at, gh, r, aX, eG, eH, b2, eI, eJ, b3, eK, b4, b5, gi float64
	var gj, gk, gl, gm, gn, b6, eL, gp, eM, eN, gq, gr, gs, eO, eP, gt float64
	var gu, gv, gw, b7, gx, gy, gz, b8, b9, eQ, ca, eR, cb, cc, eS, gA float64
	var E, eT, l, eU, eV, au, aY, eW, p, eX, eY, aZ, eZ, C, e0, ac float64
	var e1, cd, e2, ce, e3, cf, cg, e4, e5, e6, ch, ci, e7, e8 float64
	var e9, fa, fb, cj, fc, ck, gB, gC, fd, fe, cl, gD, gE, ff, av, cm int64
	var a0, cn, fg, fh, co, fi, fj, fk, cp, fl, cq, fm, fn, cr, fo, a1 int64
	var cs, fp, ct, fq int64
	_, _ = fy, fz
	fr = m.G0
	u = fr - 16
	m.G0 = u
	D = base.F64_add(l0, float64(-1))
	if base.F64_eq(D, float64(0)) != 0 {
		aN = D
		goto g
	}
	e9 = base.I64_reinterpret_f64(D)
	a2 = base.I32_wrap_i64(int64(uint64(e9)>>52)) & 2047
	if 1074 < uint32(a2) {
		aN = D
		goto g
	}
	if 0 <= e9 {
		goto y
	}
	dL = base.F64_sub(base.F64_add(base.F64_add(D, float64(-4.503599627370496e+15)), float64(4.503599627370496e+15)), D)
	*(*float64)(unsafe.Add(b, uint32(u)+8)) = dL
	if 1023 <= uint32(a2) {
		bw = dL
		goto n
	}
	dM = float64(-1)
z:
	aN = dM
g:
	aO = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	dP = base.F64_div(aO, float64(360))
	fa = base.I64_trunc_sat_f64_s(aN)
	bx = *(*float64)(unsafe.Add(b, uint32(l1)))
	q = base.F64_add(base.F64_convert_i64_s(fa), float64(0.75))
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.F64_eq(q, float64(0)) != 0 {
		aP = q
		goto h
	}
	fb = base.I64_reinterpret_f64(q)
	a3 = base.I32_wrap_i64(int64(uint64(fb)>>52)) & 2047
	if 1074 < uint32(a3) {
		aP = q
		goto h
	}
	if 0 <= fb {
		goto B
	}
	dR = base.F64_sub(base.F64_add(base.F64_add(q, float64(-4.503599627370496e+15)), float64(4.503599627370496e+15)), q)
	*(*float64)(unsafe.Add(b, uint32(u)+8)) = dR
	if 1023 <= uint32(a3) {
		by = dR
		goto o
	}
	dS = float64(-1)
C:
	aP = dS
h:
	cj = base.I64_trunc_sat_f64_s(aP)
	H = base.F64_convert_i64_s(cj)
	if cj == 0 {
		W = H
		goto i
	}
	a4 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(H))>>52)) & 2047
	if 1074 < uint32(a4) {
		W = H
		goto i
	}
	if 0 <= cj {
		goto D
	}
	dW = base.F64_sub(base.F64_add(base.F64_add(H, float64(-4.503599627370496e+15)), float64(4.503599627370496e+15)), H)
	*(*float64)(unsafe.Add(b, uint32(u)+8)) = dW
	if 1023 <= uint32(a4) {
		bz = dW
		goto p
	}
	dX = float64(-1)
E:
	W = dX
i:
	bA = float64(0)
	fs = m.G0
	a5 = fs - 16
	m.G0 = a5
	bB = float64(360)
	d0 = base.F64_sub(q, base.F64_div(aO, bB))
	m.StepsLeft = a - 1
	fA = Fn205(m, d0)
	b = m.M
	a = m.StepsLeft
	ao = base.F64_div(base.F64_add(base.F64_add(fA, d0), float64(-730120.5)), float64(36525))
	m.StepsLeft = a - 1
	fB = Fn207(m, ao)
	b = m.M
	a = m.StepsLeft
	*(*int64)(unsafe.Add(b, uint32(a5)+8)) = 0
	bC = float64(0.017453292519943295)
	d1 = base.F64_mul(base.F64_add(base.F64_mul(ao, base.F64_add(base.F64_mul(ao, base.F64_add(base.F64_mul(ao, base.F64_add(base.F64_mul(ao, bA), float64(5.036111111111111e-07))), float64(-1.638888888888889e-07))), float64(-0.013004166666666666))), float64(23.43929111111111)), bC)
	m.StepsLeft = a - 1
	fC = Fn210(m, d1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fD = Fn209(m, d1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fE = Fn209(m, base.F64_mul(fB, bC))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fF = Fn213(m, base.F64_add(base.F64_mul(fC, bA), base.F64_mul(fD, fE)))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bD = Fn578(m, base.F64_mul(fF, float64(57.29577951308232)), bB)
	b = m.M
	a = m.StepsLeft
	d2 = base.F64_mul(bx, bC)
	m.StepsLeft = a - 1
	fG = Fn214(m, d2)
	b = m.M
	a = m.StepsLeft
	if base.F64_lt(bD, bA) != 0 {
		goto F
	}
	d3 = bD
G:
	d4 = base.F64_mul(d3, float64(0.017453292519943295))
	m.StepsLeft = a - 1
	fH = Fn214(m, d4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fI = Fn210(m, d4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fJ = Fn210(m, d2)
	b = m.M
	a = m.StepsLeft
	m.G0 = a5 + 16
	if base.F64_gt(base.F64_abs(base.F64_add(base.F64_mul(fG, fH), base.F64_div(float64(0.07845909572784494), base.F64_mul(fI, fJ)))), float64(1)) != 0 {
		goto H
	}
	d5 = q
I:
	bE = float64(0)
	ft = m.G0
	a6 = ft - 16
	m.G0 = a6
	bF = float64(360)
	d6 = base.F64_sub(d5, base.F64_div(aO, bF))
	m.StepsLeft = a - 1
	fK = Fn205(m, d6)
	b = m.M
	a = m.StepsLeft
	ap = base.F64_div(base.F64_add(base.F64_add(fK, d6), float64(-730120.5)), float64(36525))
	m.StepsLeft = a - 1
	fL = Fn207(m, ap)
	b = m.M
	a = m.StepsLeft
	*(*int64)(unsafe.Add(b, uint32(a6)+8)) = 0
	bG = float64(0.017453292519943295)
	d7 = base.F64_mul(base.F64_add(base.F64_mul(ap, base.F64_add(base.F64_mul(ap, base.F64_add(base.F64_mul(ap, base.F64_add(base.F64_mul(ap, bE), float64(5.036111111111111e-07))), float64(-1.638888888888889e-07))), float64(-0.013004166666666666))), float64(23.43929111111111)), bG)
	m.StepsLeft = a - 1
	fM = Fn210(m, d7)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fN = Fn209(m, d7)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fO = Fn209(m, base.F64_mul(fL, bG))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fP = Fn213(m, base.F64_add(base.F64_mul(fM, bE), base.F64_mul(fN, fO)))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bH = Fn578(m, base.F64_mul(fP, float64(57.29577951308232)), bF)
	b = m.M
	a = m.StepsLeft
	d8 = base.F64_mul(bx, bG)
	m.StepsLeft = a - 1
	fQ = Fn214(m, d8)
	b = m.M
	a = m.StepsLeft
	if base.F64_lt(bH, bE) != 0 {
		goto J
	}
	d9 = bH
K:
	ea = base.F64_mul(d9, float64(0.017453292519943295))
	m.StepsLeft = a - 1
	fR = Fn214(m, ea)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fS = Fn210(m, ea)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fT = Fn210(m, d8)
	b = m.M
	a = m.StepsLeft
	m.G0 = a6 + 16
	eb = base.F64_add(base.F64_mul(fQ, fR), base.F64_div(float64(0.07845909572784494), base.F64_mul(fS, fT)))
	ec = base.F64_abs(eb)
	if base.F64_le(ec, float64(1)) == 0 {
		goto L
	}
	m.StepsLeft = a - 1
	fU = Fn213(m, eb)
	b = m.M
	a = m.StepsLeft
	ed = float64(360)
	m.StepsLeft = a - 1
	bI = Fn578(m, base.F64_mul(fU, float64(57.29577951308232)), ed)
	b = m.M
	a = m.StepsLeft
	if base.F64_lt(bI, float64(0)) != 0 {
		goto M
	}
	ee = bI
N:
	bJ = base.F64_add(base.F64_div(ee, float64(360)), float64(0.5))
	bK = base.F64_copysign(base.F64_sub(bJ, base.F64_trunc(bJ)), bJ)
	if base.F64_lt(bK, float64(0)) != 0 {
		goto O
	}
	ef = bK
P:
	eg = base.F64_add(W, base.F64_add(base.F64_add(ef, float64(-0.5)), float64(0.75)))
	eh = base.F64_sub(eg, dP)
	bL = base.F64_div(eh, float64(365.2425))
	if base.F64_gt(bL, float64(0)) != 0 {
		goto Q
	}
	ei = bL
R:
	n = base.I32_trunc_sat_f64_s(ei)
	fu = base.I32_rem_s(n, int32(25))
	fc = base.I64_extend_i32_s(n)
	ck = fc + 2147483999
	gB = base.I64_div_u_s(ck, int64(100))
	gC = base.I64_div_u_s(ck, int64(400))
	a7 = n - 1820
	if 100 <= uint32(n-2051) {
		goto S
	}
	v = base.F64_div(base.F64_add(base.F64_mul(base.F64_convert_i32_u(2150-n), float64(0.5628)), base.F64_add(base.F64_mul(base.F64_div(base.F64_convert_i32_u(a7*a7), float64(10000)), float64(32)), float64(-20))), float64(86400))
b:
	s = base.F64_div(base.F64_add(base.F64_add(v, eh), float64(-730120.5)), float64(36525))
	aQ = base.F64_mul(s, float64(0))
	aq = float64(0.017453292519943295)
	m.StepsLeft = a - 1
	ek = Fn214(m, base.F64_mul(base.F64_mul(base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(aQ, float64(5.036111111111111e-07))), float64(-1.638888888888889e-07))), float64(-0.013004166666666666))), float64(23.43929111111111)), float64(0.5)), aq))
	b = m.M
	a = m.StepsLeft
	bM = base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(aQ, float64(0.0003032))), float64(36000.76983))), float64(280.46645))
	el = base.F64_mul(base.F64_add(bM, bM), aq)
	m.StepsLeft = a - 1
	fV = Fn209(m, el)
	b = m.M
	a = m.StepsLeft
	bN = base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(aQ, float64(-4.8e-07))), float64(-0.0001559))), float64(35999.0503))), float64(357.5291))
	em = base.F64_mul(bN, aq)
	m.StepsLeft = a - 1
	fW = Fn209(m, em)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fX = Fn209(m, em)
	b = m.M
	a = m.StepsLeft
	aR = base.F64_mul(ek, ek)
	ar = base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(aQ, float64(-1.236e-07))), float64(-4.2037e-05))), float64(0.016708617))
	m.StepsLeft = a - 1
	fY = Fn210(m, el)
	b = m.M
	a = m.StepsLeft
	en = float64(4)
	m.StepsLeft = a - 1
	fZ = Fn209(m, base.F64_mul(base.F64_mul(bM, en), aq))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f0 = Fn209(m, base.F64_mul(base.F64_add(bN, bN), aq))
	b = m.M
	a = m.StepsLeft
	aS = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_sub(base.F64_mul(fV, aR), base.F64_mul(fW, base.F64_add(ar, ar))), base.F64_mul(fY, base.F64_mul(fX, base.F64_mul(aR, base.F64_mul(ar, en))))), base.F64_mul(base.F64_mul(aR, base.F64_mul(aR, float64(-0.5))), fZ)), base.F64_mul(f0, base.F64_mul(ar, base.F64_mul(ar, float64(-1.25))))), float64(6.283185307179586))
	if base.F64_ne(aS, aS) != 0 {
		goto T
	}
	eo = base.F64_copysign(float64(1), aS)
U:
	bO = base.F64_abs(aS)
	aT = float64(0.5)
	if base.F64_lt(bO, aT) != 0 {
		goto V
	}
	ep = aT
W:
	if base.F64_ne(aT, aT) != 0 {
		goto X
	}
	eq = ep
Y:
	bP = base.F64_sub(eg, base.F64_mul(eo, eq))
	if base.F64_lt(base.F64_abs(base.F64_sub(q, bP)), float64(30)) == 0 {
		q = bP
		goto A
	}
	er = *(*float64)(unsafe.Add(b, uint32(l1)+24))
	es = base.F64_add(er, base.F64_sub(bP, dP))
	et = er
Z:
	if base.F64_le(ec, float64(1)) != 0 {
		goto aa
	}
	eu = base.F64_convert_i64_s(fa + 1)
ab:
	Z = base.F64_sub(eu, et)
	bQ = base.F64_add(Z, float64(-11.458922815770109))
	m.StepsLeft = a - 1
	f2 = Fn578(m, bQ, float64(29.530588861))
	b = m.M
	a = m.StepsLeft
	bR = base.F64_div(Z, float64(365.2425))
	if base.F64_gt(bR, float64(0)) != 0 {
		goto ac
	}
	ev = bR
ad:
	o = base.I32_trunc_sat_f64_s(ev)
	fv = base.I32_rem_s(o, int32(25))
	fe = base.I64_extend_i32_s(o)
	cl = fe + 2147483999
	gD = base.I64_div_u_s(cl, int64(100))
	gE = base.I64_div_u_s(cl, int64(400))
	a8 = o - 1820
	if 100 <= uint32(o-2051) {
		goto ae
	}
	w = base.F64_div(base.F64_add(base.F64_mul(base.F64_convert_i32_u(2150-o), float64(0.5628)), base.F64_add(base.F64_mul(base.F64_div(base.F64_convert_i32_u(a8*a8), float64(10000)), float64(32)), float64(-20))), float64(86400))
c:
	t = base.F64_div(base.F64_add(base.F64_add(Z, w), float64(-730120.5)), float64(36525))
	bS = base.F64_div(bQ, float64(29.530588861))
	if base.F64_eq(f2, float64(0)) != 0 {
		goto af
	}
	ex = base.F64_add(bS, float64(-1))
ag:
	if base.F64_ge(bQ, float64(0)) != 0 {
		goto ah
	}
	bT = ex
ai:
	K = base.F64_add(bT, base.F64_copysign(float64(0.49999999999999994), bT))
	av = base.I64_reinterpret_f64(K)
	cm = int64(uint64(av) >> 52)
	a0 = cm & 2047
	if 1074 < uint64(a0) {
		bU = K
		goto q
	}
	if uint64(a0) < 1023 {
		goto aj
	}
	cn = int64(base.Ui64(int64(-1)) >> (uint(cm+13) % 64))
ak:
	if cn&av == 0 {
		bU = K
		goto q
	}
	*(*float64)(unsafe.Add(b, uint32(u)+8)) = base.F64_add(K, float64(1.329227995784916e+36))
	bU = base.F64_reinterpret_i64((cn ^ -1) & av)
q:
	m.StepsLeft = a - 1
	f3 = Fn206(m, t)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f4 = Fn207(m, t)
	b = m.M
	a = m.StepsLeft
	fg = -2147483648
	fh = base.I64_trunc_sat_f64_s(bU)
	if fh <= fg {
		goto al
	}
	co = fh
am:
	if 2147483647 <= co {
		goto an
	}
	fi = co
ao:
	m.StepsLeft = a - 1
	f5 = Fn208(m, base.I32_wrap_i64(fi))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f6 = Fn206(m, t)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f7 = Fn211(m, t)
	b = m.M
	a = m.StepsLeft
	bV = float64(0.017453292519943295)
	bW = base.F64_mul(f6, bV)
	m.StepsLeft = a - 1
	f8 = Fn209(m, bW)
	b = m.M
	a = m.StepsLeft
	aU = base.F64_mul(base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, float64(0)), float64(5.036111111111111e-07))), float64(-1.638888888888889e-07))), float64(-0.013004166666666666))), float64(23.43929111111111)), bV)
	m.StepsLeft = a - 1
	f9 = Fn210(m, aU)
	b = m.M
	a = m.StepsLeft
	bX = base.F64_mul(f7, bV)
	m.StepsLeft = a - 1
	ga = Fn214(m, bX)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	gb = Fn209(m, aU)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	as = Fn210(m, bW)
	b = m.M
	a = m.StepsLeft
	k = base.F64_sub(base.F64_mul(f8, f9), base.F64_mul(ga, gb))
	if base.F64_ne(as, as)|base.F64_ne(k, k) == 0 {
		goto ap
	}
	r = base.F64_add(k, as)
a:
	aX = base.F64_div(base.F64_add(Z, float64(-730120.5)), float64(36525))
	eG = float64(0)
	eH = float64(360)
	m.StepsLeft = a - 1
	b2 = Fn578(m, base.F64_add(base.F64_mul(aX, base.F64_add(base.F64_mul(aX, base.F64_add(base.F64_mul(aX, base.F64_add(base.F64_mul(aX, eG), float64(-2.5833118057349522e-08))), float64(0.000387933))), float64(1.3185000770053742e+07))), float64(280.46061837)), eH)
	b = m.M
	a = m.StepsLeft
	if base.F64_lt(b2, eG) != 0 {
		goto aq
	}
	eI = b2
ar:
	eJ = float64(360)
	m.StepsLeft = a - 1
	b3 = Fn578(m, base.F64_mul(r, float64(57.29577951308232)), eJ)
	b = m.M
	a = m.StepsLeft
	if base.F64_lt(b3, float64(0)) != 0 {
		goto as
	}
	eK = b3
at:
	b4 = float64(360)
	m.StepsLeft = a - 1
	b5 = Fn578(m, base.F64_sub(base.F64_add(eI, aO), eK), b4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	gi = Fn209(m, bX)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	gj = Fn210(m, aU)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	gk = Fn210(m, bX)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	gl = Fn209(m, aU)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	gm = Fn209(m, bW)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	gn = Fn213(m, base.F64_add(base.F64_mul(gi, gj), base.F64_mul(base.F64_mul(gk, gl), gm)))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	b6 = Fn578(m, base.F64_mul(gn, float64(57.29577951308232)), b4)
	b = m.M
	a = m.StepsLeft
	eL = base.F64_mul(bx, float64(0.017453292519943295))
	m.StepsLeft = a - 1
	gp = Fn209(m, eL)
	b = m.M
	a = m.StepsLeft
	if base.F64_lt(b6, float64(0)) != 0 {
		goto au
	}
	eM = b6
av:
	eN = base.F64_mul(eM, float64(0.017453292519943295))
	m.StepsLeft = a - 1
	gq = Fn209(m, eN)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	gr = Fn210(m, eL)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	gs = Fn210(m, eN)
	b = m.M
	a = m.StepsLeft
	if base.F64_lt(b5, float64(0)) != 0 {
		goto aw
	}
	eO = b5
ax:
	eP = float64(0.017453292519943295)
	m.StepsLeft = a - 1
	gt = Fn210(m, base.F64_mul(eO, eP))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	gu = Fn213(m, base.F64_add(base.F64_mul(gp, gq), base.F64_mul(base.F64_mul(gr, gs), gt)))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	gv = Fn211(m, t)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	gw = Fn210(m, base.F64_mul(gv, eP))
	b = m.M
	a = m.StepsLeft
	if 1074 < uint64(a0) {
		b7 = K
		goto r
	}
	if uint64(a0) < 1023 {
		goto ay
	}
	cq = int64(base.Ui64(int64(-1)) >> (uint(cm+13) % 64))
az:
	if cq&av == 0 {
		b7 = K
		goto r
	}
	*(*float64)(unsafe.Add(b, uint32(u)+8)) = base.F64_add(K, float64(1.329227995784916e+36))
	b7 = base.F64_reinterpret_i64((cq ^ -1) & av)
r:
	m.StepsLeft = a - 1
	gx = Fn206(m, t)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	gy = Fn207(m, t)
	b = m.M
	a = m.StepsLeft
	fm = -2147483648
	fn = base.I64_trunc_sat_f64_s(b7)
	if fn <= fm {
		goto aA
	}
	cr = fn
aB:
	if 2147483647 <= cr {
		goto aC
	}
	fo = cr
aD:
	m.StepsLeft = a - 1
	gz = Fn208(m, base.I32_wrap_i64(fo))
	b = m.M
	a = m.StepsLeft
	b8 = base.F64_div(base.F64_sub(Z, gz), float64(29.530588861))
	b9 = base.F64_copysign(base.F64_sub(b8, base.F64_trunc(b8)), b8)
	if base.F64_lt(b9, float64(0)) != 0 {
		goto aE
	}
	eQ = b9
aF:
	ca = float64(360)
	eR = base.F64_mul(eQ, ca)
	m.StepsLeft = a - 1
	cb = Fn578(m, base.F64_sub(gx, gy), ca)
	b = m.M
	a = m.StepsLeft
	if base.F64_lt(cb, float64(0)) != 0 {
		goto aG
	}
	cc = cb
aH:
	if base.F64_gt(base.F64_abs(base.F64_sub(cc, eR)), float64(180)) != 0 {
		goto aI
	}
	eS = cc
aJ:
	m.StepsLeft = a - 1
	gA = Fn210(m, base.F64_mul(eS, float64(0.017453292519943295)))
	b = m.M
	a = m.StepsLeft
	E = base.F64_mul(gw, gA)
	a1 = base.I64_reinterpret_f64(E)
	ay = base.I32_wrap_i64(int64(uint64(a1)>>32)) & 2147483647
	if uint32(ay) <= 1072693247 {
		goto aK
	}
	if base.I32_wrap_i64(a1)|(ay-1072693248) != 0 {
		ac = base.F64_div(float64(0), base.F64_sub(E, E))
		goto d
	}
	if 0 <= a1 {
		goto aL
	}
	e0 = float64(3.141592653589793)
aM:
	ac = e0
d:
	e1 = float64(360)
	m.StepsLeft = a - 1
	cd = Fn578(m, base.F64_sub(f3, f4), e1)
	b = m.M
	a = m.StepsLeft
	e2 = float64(57.29577951308232)
	m.StepsLeft = a - 1
	ce = Fn578(m, base.F64_add(base.F64_mul(gu, e2), float64(180)), e1)
	b = m.M
	a = m.StepsLeft
	m.G0 = u + 16
	e3 = base.F64_mul(ac, e2)
	cf = base.F64_div(base.F64_sub(Z, f5), float64(29.530588861))
	cg = base.F64_copysign(base.F64_sub(cf, base.F64_trunc(cf)), cf)
	if base.F64_lt(cg, float64(0)) != 0 {
		goto aN
	}
	e4 = cg
aO:
	e5 = float64(360)
	e6 = base.F64_mul(e4, e5)
	if base.F64_lt(cd, float64(0)) != 0 {
		goto aP
	}
	ch = cd
aQ:
	if base.F64_gt(base.F64_abs(base.F64_sub(ch, e6)), float64(180)) != 0 {
		goto aR
	}
	ci = ch
aS:
	e7 = float64(0)
	if base.F64_lt(ce, e7) != 0 {
		goto aT
	}
	e8 = ce
aU:
	m.StepsLeft = a
	return base.F64_le(e3, float64(90)) & (base.F64_gt(ci, e7) & base.F64_lt(ci, float64(90)) & base.F64_ge(e3, float64(10.6))) & base.F64_gt(base.F64_add(e8, float64(-180)), float64(4.1))
n:
	dN = base.F64_add(D, bw)
	if base.F64_gt(bw, float64(0)) != 0 {
		goto aV
	}
	dO = dN
aW:
	aN = dO
	goto g
y:
	dK = base.F64_sub(base.F64_add(base.F64_add(D, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), D)
	*(*float64)(unsafe.Add(b, uint32(u)+8)) = dK
	if 1023 <= uint32(a2) {
		bw = dK
		goto n
	}
	dM = float64(0)
	goto z
aV:
	dO = base.F64_add(dN, float64(-1))
	goto aW
L:
	f1 = *(*float64)(unsafe.Add(b, uint32(l1)+24))
	es = W
	et = f1
	goto Z
o:
	dT = base.F64_add(q, by)
	if base.F64_gt(by, float64(0)) != 0 {
		goto aX
	}
	dU = dT
aY:
	aP = dU
	goto h
B:
	dQ = base.F64_sub(base.F64_add(base.F64_add(q, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), q)
	*(*float64)(unsafe.Add(b, uint32(u)+8)) = dQ
	if 1023 <= uint32(a3) {
		by = dQ
		goto o
	}
	dS = float64(0)
	goto C
aX:
	dU = base.F64_add(dT, float64(-1))
	goto aY
p:
	dY = base.F64_add(bz, H)
	if base.F64_gt(bz, float64(0)) != 0 {
		goto aZ
	}
	dZ = dY
a0:
	W = dZ
	goto i
D:
	dV = base.F64_sub(base.F64_add(base.F64_add(H, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), H)
	*(*float64)(unsafe.Add(b, uint32(u)+8)) = dV
	if 1023 <= uint32(a4) {
		bz = dV
		goto p
	}
	dX = float64(0)
	goto E
aZ:
	dZ = base.F64_add(dY, float64(-1))
	goto a0
F:
	d3 = base.F64_add(bD, bB)
	goto G
H:
	d5 = base.F64_add(W, float64(1))
	goto I
J:
	d9 = base.F64_add(bH, bF)
	goto K
M:
	ee = base.F64_add(bI, ed)
	goto N
O:
	ef = base.F64_add(bK, float64(1))
	goto P
Q:
	ei = base.F64_add(bL, float64(1))
	goto R
a1:
	f = base.F64_div(base.F64_convert_i32_s(n-1000), float64(100))
	v = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(f, float64(-556.01)), float64(1574.2)), base.F64_mul(f, base.F64_mul(f, float64(71.23472)))), base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, float64(0.319781))))), base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, float64(-0.8503463)))))), base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, float64(-0.005050998))))))), base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, float64(0.0083572073)))))))), float64(86400))
	goto b
a2:
	Y = base.F64_convert_i32_s(cw)
	v = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(Y, float64(-0.9808)), float64(120)), base.F64_mul(base.F64_mul(Y, float64(-0.01532)), Y)), base.F64_mul(base.F64_mul(base.F64_mul(Y, float64(0.000140272128)), Y), Y)), float64(86400))
	goto b
a3:
	X = base.F64_convert_i32_s(cv)
	v = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(X, float64(-0.005092142)), float64(8.118780842)), base.F64_mul(base.F64_mul(X, float64(0.003336121)), X)), base.F64_mul(base.F64_mul(base.F64_mul(X, float64(-2.66484e-05)), X), X)), float64(86400))
	goto b
a4:
	v = base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(c, float64(0.003844)), float64(-9e-06)), base.F64_mul(c, base.F64_mul(c, float64(0.083563)))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(0.865736))))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(4.867575)))))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(15.845535))))))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(31.332267)))))))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(38.291999))))))))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(28.316289)))))))))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(11.636204))))))))))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(2.043794))))))))))))
	goto b
a5:
	v = base.F64_sub(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(c, float64(0.000297)), float64(-2e-05)), base.F64_mul(c, base.F64_mul(c, float64(0.025184)))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(-0.181133))))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(0.55304)))))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(-0.861938))))))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(0.677066)))))))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(0.212591)))))))))
	goto b
a6:
	v = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(i, float64(0.3345)), float64(63.86)), base.F64_mul(base.F64_mul(i, float64(-0.060374)), i)), base.F64_mul(base.F64_mul(base.F64_mul(i, float64(0.0017275)), i), i)), base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(i, float64(0.000651814)), i), i), i)), base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(i, float64(2.373599e-05)), i), i), i), i)), float64(86400))
	goto b
a7:
	v = base.F64_div(base.F64_add(base.F64_add(base.F64_mul(i, float64(0.32217)), float64(62.92)), base.F64_mul(base.F64_mul(i, float64(0.005589)), i)), float64(86400))
	goto b
S:
	i = base.F64_convert_i32_s(n - 2000)
	if uint32(n-2006) < 45 {
		goto a7
	}
	if uint32(n-1987) < 19 {
		goto a6
	}
	if fu != 0 {
		goto a8
	}
	cu = 15
a9:
	if cu&n != 0 {
		goto ba
	}
	fd = 182
bb:
	c = base.F64_div(base.F64_add(base.F64_convert_i64_s(fc*365-gB+int64(uint64(ck)>>2)+gC+fd-520765234), float64(-693596)), float64(36525))
	if uint32(n-1900) < 87 {
		goto a5
	}
	if uint32(n-1800) < 100 {
		goto a4
	}
	cv = n - 1700
	if uint32(cv) < 100 {
		goto a3
	}
	cw = n - 1600
	if uint32(cw) < 100 {
		goto a2
	}
	if uint32(n-500) < 1100 {
		goto a1
	}
	if 999 <= uint32(n+499) {
		goto bc
	}
	e = base.F64_div(base.F64_convert_i32_s(n), float64(100))
	v = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(e, float64(-1014.41)), float64(10583.6)), base.F64_mul(e, base.F64_mul(e, float64(33.78311)))), base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, float64(-5.952053))))), base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, float64(-0.1798452)))))), base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, float64(0.022174192))))))), base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, float64(0.0090316521)))))))), float64(86400))
	goto b
a8:
	cu = 3
	goto a9
ba:
	fd = 181
	goto bb
bc:
	ej = base.F64_div(base.F64_convert_i32_s(a7), float64(100))
	v = base.F64_div(base.F64_add(base.F64_mul(ej, base.F64_mul(ej, float64(32))), float64(-20)), float64(86400))
	goto b
T:
	eo = math.Float64frombits(uint64(0x7ff8000000000000))
	goto U
V:
	ep = bO
	goto W
X:
	eq = bO
	goto Y
aa:
	eu = es
	goto ab
ac:
	ev = base.F64_add(bR, float64(1))
	goto ad
bd:
	h = base.F64_div(base.F64_convert_i32_s(o-1000), float64(100))
	w = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(h, float64(-556.01)), float64(1574.2)), base.F64_mul(h, base.F64_mul(h, float64(71.23472)))), base.F64_mul(h, base.F64_mul(h, base.F64_mul(h, float64(0.319781))))), base.F64_mul(h, base.F64_mul(h, base.F64_mul(h, base.F64_mul(h, float64(-0.8503463)))))), base.F64_mul(h, base.F64_mul(h, base.F64_mul(h, base.F64_mul(h, base.F64_mul(h, float64(-0.005050998))))))), base.F64_mul(h, base.F64_mul(h, base.F64_mul(h, base.F64_mul(h, base.F64_mul(h, base.F64_mul(h, float64(0.0083572073)))))))), float64(86400))
	goto c
be:
	ab = base.F64_convert_i32_s(cz)
	w = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(ab, float64(-0.9808)), float64(120)), base.F64_mul(base.F64_mul(ab, float64(-0.01532)), ab)), base.F64_mul(base.F64_mul(base.F64_mul(ab, float64(0.000140272128)), ab), ab)), float64(86400))
	goto c
bf:
	aa = base.F64_convert_i32_s(cy)
	w = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(aa, float64(-0.005092142)), float64(8.118780842)), base.F64_mul(base.F64_mul(aa, float64(0.003336121)), aa)), base.F64_mul(base.F64_mul(base.F64_mul(aa, float64(-2.66484e-05)), aa), aa)), float64(86400))
	goto c
bg:
	w = base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(d, float64(0.003844)), float64(-9e-06)), base.F64_mul(d, base.F64_mul(d, float64(0.083563)))), base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, float64(0.865736))))), base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, float64(4.867575)))))), base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, float64(15.845535))))))), base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, float64(31.332267)))))))), base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, float64(38.291999))))))))), base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, float64(28.316289)))))))))), base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, float64(11.636204))))))))))), base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, float64(2.043794))))))))))))
	goto c
bh:
	w = base.F64_sub(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(d, float64(0.000297)), float64(-2e-05)), base.F64_mul(d, base.F64_mul(d, float64(0.025184)))), base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, float64(-0.181133))))), base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, float64(0.55304)))))), base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, float64(-0.861938))))))), base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, float64(0.677066)))))))), base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, float64(0.212591)))))))))
	goto c
bi:
	w = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(j, float64(0.3345)), float64(63.86)), base.F64_mul(base.F64_mul(j, float64(-0.060374)), j)), base.F64_mul(base.F64_mul(base.F64_mul(j, float64(0.0017275)), j), j)), base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(j, float64(0.000651814)), j), j), j)), base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(j, float64(2.373599e-05)), j), j), j), j)), float64(86400))
	goto c
bj:
	w = base.F64_div(base.F64_add(base.F64_add(base.F64_mul(j, float64(0.32217)), float64(62.92)), base.F64_mul(base.F64_mul(j, float64(0.005589)), j)), float64(86400))
	goto c
ae:
	j = base.F64_convert_i32_s(o - 2000)
	if uint32(o-2006) < 45 {
		goto bj
	}
	if uint32(o-1987) < 19 {
		goto bi
	}
	if fv != 0 {
		goto bk
	}
	cx = 15
bl:
	if cx&o != 0 {
		goto bm
	}
	ff = 182
bn:
	d = base.F64_div(base.F64_add(base.F64_convert_i64_s(fe*365-gD+int64(uint64(cl)>>2)+gE+ff-520765234), float64(-693596)), float64(36525))
	if uint32(o-1900) < 87 {
		goto bh
	}
	if uint32(o-1800) < 100 {
		goto bg
	}
	cy = o - 1700
	if uint32(cy) < 100 {
		goto bf
	}
	cz = o - 1600
	if uint32(cz) < 100 {
		goto be
	}
	if uint32(o-500) < 1100 {
		goto bd
	}
	if 999 <= uint32(o+499) {
		goto bo
	}
	g = base.F64_div(base.F64_convert_i32_s(o), float64(100))
	w = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(g, float64(-1014.41)), float64(10583.6)), base.F64_mul(g, base.F64_mul(g, float64(33.78311)))), base.F64_mul(g, base.F64_mul(g, base.F64_mul(g, float64(-5.952053))))), base.F64_mul(g, base.F64_mul(g, base.F64_mul(g, base.F64_mul(g, float64(-0.1798452)))))), base.F64_mul(g, base.F64_mul(g, base.F64_mul(g, base.F64_mul(g, base.F64_mul(g, float64(0.022174192))))))), base.F64_mul(g, base.F64_mul(g, base.F64_mul(g, base.F64_mul(g, base.F64_mul(g, base.F64_mul(g, float64(0.0090316521)))))))), float64(86400))
	goto c
bk:
	cx = 3
	goto bl
bm:
	ff = 181
	goto bn
bo:
	ew = base.F64_div(base.F64_convert_i32_s(a8), float64(100))
	w = base.F64_div(base.F64_add(base.F64_mul(ew, base.F64_mul(ew, float64(32))), float64(-20)), float64(86400))
	goto c
af:
	ex = bS
	goto ag
ah:
	bT = bS
	goto ai
aj:
	cn = 9223372036854775807
	goto ak
al:
	co = fg
	goto am
an:
	fi = 2147483647
	goto ao
bp:
	r = base.F64_copysign(float64(1.5707963267948966), k)
	goto a
bq:
	r = base.F64_copysign(float64(1.5707963267948966), k)
	goto a
br:
	gh = *(*float64)(unsafe.Add(b, uint32(aw<<3)+uint32(_consts[0])))
	r = gh
	goto a
ap:
	fj = base.I64_reinterpret_f64(as)
	a9 = base.I32_wrap_i64(int64(uint64(fj) >> 32))
	cA = base.I32_wrap_i64(fj)
	if a9-1072693248|cA == 0 {
		goto bs
	}
	cC = int32(uint32(a9)>>30) & 2
	cp = base.I64_reinterpret_f64(k)
	aw = cC | base.I32_wrap_i64(int64(uint64(cp)>>63))
	ae = base.I32_wrap_i64(int64(uint64(cp)>>32)) & 2147483647
	if ae|base.I32_wrap_i64(cp) == 0 {
		goto bt
	}
	ax = a9 & 2147483647
	if ax|cA == 0 {
		goto bp
	}
	if ax == 2146435072 {
		goto bu
	}
	if base.B2i32(ae == 2146435072)|base.B2i32(uint32(ax+67108864) < uint32(ae)) != 0 {
		goto bq
	}
	if cC != 0 {
		goto bv
	}
bw:
	z = base.F64_abs(base.F64_div(k, as))
	fx = m.G0
	fl = base.I64_reinterpret_f64(z)
	G = base.I32_wrap_i64(int64(uint64(fl)>>32)) & 2147483647
	if uint32(G) <= 1141899263 {
		goto bx
	}
	if base.F64_ne(z, z) != 0 {
		b1 = z
		goto j
	}
	aW = base.F64_copysign(float64(1.5707963267948966), z)
k:
	at = aW
by:
	switch aw - 1 {
	case 0:
		goto bz
	case 1:
		goto bA
	case 2:
		goto bB
	default:
		r = at
		goto a
	}
bs:
	fw = m.G0
	fk = base.I64_reinterpret_f64(k)
	F = base.I32_wrap_i64(int64(uint64(fk)>>32)) & 2147483647
	if uint32(F) <= 1141899263 {
		goto bC
	}
	if base.F64_ne(k, k) != 0 {
		bZ = k
		goto l
	}
	aV = base.F64_copysign(float64(1.5707963267948966), k)
m:
	r = aV
	goto a
l:
	aV = bZ
	goto m
e:
	bY = base.F64_mul(x, x)
	y = base.F64_mul(bY, bY)
	ey = base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	ez = base.F64_mul(bY, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if 1071382528 <= uint32(F) {
		goto bD
	}
	bZ = base.F64_sub(x, base.F64_mul(x, base.F64_add(ey, ez)))
	goto l
bE:
	if 1072037888 <= uint32(F) {
		goto bF
	}
	x = base.F64_div(base.F64_add(base.F64_add(I, I), float64(-1)), base.F64_add(I, float64(2)))
	ad = 0
	goto e
bG:
	x = base.F64_div(base.F64_add(I, float64(-1.5)), base.F64_add(base.F64_mul(I, float64(1.5)), float64(1)))
	ad = 2
	goto e
bH:
	if 1044381696 <= uint32(F) {
		x = k
		ad = -1
		goto e
	}
	if 1048576 <= uint32(F) {
		bZ = k
		goto l
	}
	*(*float32)(unsafe.Add(b, uint32(fw-16)+12)) = base.F32_demote_f64(k)
	aV = k
	goto m
bC:
	if uint32(F) < 1071382528 {
		goto bH
	}
	I = base.F64_abs(k)
	if uint32(F) < 1072889856 {
		goto bE
	}
	if uint32(F) < 1073971200 {
		goto bG
	}
	x = base.F64_div(float64(-1), I)
	ad = 3
	goto e
bF:
	x = base.F64_div(base.F64_add(I, float64(-1)), base.F64_add(I, float64(1)))
	ad = 1
	goto e
bD:
	cB = ad << 3
	gc = *(*float64)(unsafe.Add(b, uint32(cB)+uint32(_consts[1])))
	gd = *(*float64)(unsafe.Add(b, uint32(cB)+uint32(_consts[2])))
	eA = base.F64_sub(gc, base.F64_sub(base.F64_sub(base.F64_mul(x, base.F64_add(ey, ez)), gd), x))
	if fk < 0 {
		goto bI
	}
	eB = eA
bJ:
	aV = eB
	goto m
bI:
	eB = base.F64_neg(eA)
	goto bJ
bt:
	switch aw - 2 {
	case 0:
		goto bK
	case 1:
		r = float64(-3.141592653589793)
		goto a
	default:
	}
	r = k
	goto a
bK:
	r = float64(3.141592653589793)
	goto a
bu:
	if ae != 2146435072 {
		goto br
	}
	ge = *(*float64)(unsafe.Add(b, uint32(aw<<3)+uint32(_consts[3])))
	r = ge
	goto a
bv:
	if uint32(ae+67108864) < uint32(ax) {
		at = float64(0)
		goto by
	}
	goto bw
j:
	aW = b1
	goto k
f:
	b0 = base.F64_mul(A, A)
	B = base.F64_mul(b0, b0)
	eC = base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	eD = base.F64_mul(b0, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if 1071382528 <= uint32(G) {
		goto bL
	}
	b1 = base.F64_sub(A, base.F64_mul(A, base.F64_add(eC, eD)))
	goto j
bM:
	if 1072037888 <= uint32(G) {
		goto bN
	}
	A = base.F64_div(base.F64_add(base.F64_add(J, J), float64(-1)), base.F64_add(J, float64(2)))
	af = 0
	goto f
bO:
	A = base.F64_div(base.F64_add(J, float64(-1.5)), base.F64_add(base.F64_mul(J, float64(1.5)), float64(1)))
	af = 2
	goto f
bP:
	if 1044381696 <= uint32(G) {
		A = z
		af = -1
		goto f
	}
	if 1048576 <= uint32(G) {
		b1 = z
		goto j
	}
	*(*float32)(unsafe.Add(b, uint32(fx-16)+12)) = base.F32_demote_f64(z)
	aW = z
	goto k
bx:
	if uint32(G) < 1071382528 {
		goto bP
	}
	J = base.F64_abs(z)
	if uint32(G) < 1072889856 {
		goto bM
	}
	if uint32(G) < 1073971200 {
		goto bO
	}
	A = base.F64_div(float64(-1), J)
	af = 3
	goto f
bN:
	A = base.F64_div(base.F64_add(J, float64(-1)), base.F64_add(J, float64(1)))
	af = 1
	goto f
bL:
	cD = af << 3
	gf = *(*float64)(unsafe.Add(b, uint32(cD)+uint32(_consts[1])))
	gg = *(*float64)(unsafe.Add(b, uint32(cD)+uint32(_consts[2])))
	eE = base.F64_sub(gf, base.F64_sub(base.F64_sub(base.F64_mul(A, base.F64_add(eC, eD)), gg), A))
	if fl < 0 {
		goto bQ
	}
	eF = eE
bR:
	aW = eF
	goto k
bQ:
	eF = base.F64_neg(eE)
	goto bR
bA:
	r = base.F64_sub(float64(3.141592653589793), base.F64_add(at, float64(-1.2246467991473532e-16)))
	goto a
bz:
	r = base.F64_neg(at)
	goto a
bB:
	r = base.F64_add(base.F64_add(at, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
aq:
	eI = base.F64_add(b2, eH)
	goto ar
as:
	eK = base.F64_add(b3, eJ)
	goto at
au:
	eM = base.F64_add(b6, b4)
	goto av
aw:
	eO = base.F64_add(b5, float64(360))
	goto ax
ay:
	cq = 9223372036854775807
	goto az
aA:
	cr = fm
	goto aB
aC:
	fo = 2147483647
	goto aD
aE:
	eQ = base.F64_add(b9, float64(1))
	goto aF
aG:
	cc = base.F64_add(cb, ca)
	goto aH
aI:
	eS = eR
	goto aJ
aK:
	if 1071644672 <= uint32(ay) {
		goto bS
	}
	if uint32(ay) < 1012924417 {
		ac = float64(1.5707963267948966)
		goto d
	}
	C = base.F64_mul(E, E)
	ac = base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(E, base.F64_div(base.F64_mul(C, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), E), float64(1.5707963267948966))
	goto d
bS:
	if 0 <= a1 {
		goto bT
	}
	p = base.F64_mul(base.F64_add(E, float64(1)), float64(0.5))
	dc = 0
	ct = base.I64_reinterpret_f64(p)
	fq = int64(uint64(ct) >> 32)
	R = base.I32_wrap_i64(fq)
	dd = 2146435072
	if R&dd == dd {
		goto bU
	}
	aG = base.I32_wrap_i64(ct)
	if R <= 0 {
		goto bV
	}
bW:
	de = R >> 20
	if de == 0 {
		goto bX
	}
	dm = R
	aI = aG
	dn = de
bY:
	do = dm&1048575 | 1048576
	dp = dn - 1023
	if dp&1 != 0 {
		goto bZ
	}
	dr = do
	bn = aI
b0:
	ds = 1
	S = dr<<(uint(ds)%32) | int32(uint32(bn)>>31)
	bo = bn << (uint(ds) % 32)
	bp = 0
	al = 2097152
	dt = dc
b1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = bp + al
	fz = base.B2i32(S < T)
	if S < T {
		goto b2
	}
	bq = T + al
b3:
	if S < T {
		goto b4
	}
	du = T
b5:
	dv = 1
	dw = (S-du)<<(uint(dv)%32) | int32(uint32(bo)>>31)
	dx = bo << (uint(dv) % 32)
	if S < T {
		goto b6
	}
	dy = al
b7:
	aJ = dy + dt
	dz = int32(uint32(al) >> 1)
	if dz != 0 {
		S = dw
		bo = dx
		bp = bq
		al = dz
		dt = aJ
		goto b1
	}
	am = dw
	aK = dx
	U = bq
	an = -2147483648
	br = 0
	bs = dc
b8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = an + bs
	dA = base.B2i32(uint32(aK) < uint32(aL))
	if (dA|base.B2i32(am != U))&base.B2i32(am <= U) == 0 {
		goto b9
	}
	dD = am
	bt = aK
	dE = U
	V = br
	dF = bs
ca:
	bu = 1
	dG = dD<<(uint(bu)%32) | int32(uint32(bt)>>31)
	dH = bt << (uint(bu) % 32)
	dI = int32(uint32(an) >> (uint(bu) % 32))
	if dI != 0 {
		am = dG
		aK = dH
		U = dE
		an = dI
		br = V
		bs = dF
		goto b8
	}
	if dG|dH == 0 {
		bv = V
		aM = aJ
		goto s
	}
	if V == -1 {
		goto cb
	}
	bv = V&1 + V
	aM = aJ
s:
	dJ = 1
	aZ = base.F64_reinterpret_i64(base.I64_extend_i32_u(aM<<31|int32(uint32(bv)>>(uint(dJ)%32))) | base.I64_extend_i32_u(dp<<19&-1048576+aM>>(uint(dJ)%32)+1071644672)<<32)
t:
	eZ = base.F64_sub(float64(1.5707963267948966), base.F64_add(aZ, base.F64_add(base.F64_mul(aZ, base.F64_div(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))), float64(-6.123233995736766e-17))))
	ac = base.F64_add(eZ, eZ)
	goto d
bT:
	eT = float64(1)
	l = base.F64_mul(base.F64_sub(eT, E), float64(0.5))
	cE = 0
	cs = base.I64_reinterpret_f64(l)
	fp = int64(uint64(cs) >> 32)
	L = base.I32_wrap_i64(fp)
	cF = 2146435072
	if L&cF == cF {
		goto cc
	}
	az = base.I32_wrap_i64(cs)
	if L <= 0 {
		goto cd
	}
ce:
	cG = L >> 20
	if cG == 0 {
		goto cf
	}
	cO = L
	aB = az
	cP = cG
cg:
	cQ = cO&1048575 | 1048576
	cR = cP - 1023
	if cR&1 != 0 {
		goto ch
	}
	cT = cQ
	bc = aB
ci:
	cU = 1
	N = cT<<(uint(cU)%32) | int32(uint32(bc)>>31)
	bd = bc << (uint(cU) % 32)
	be = 0
	ah = 2097152
	cV = cE
cj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = be + ah
	fy = base.B2i32(N < O)
	if N < O {
		goto ck
	}
	bf = O + ah
cl:
	if N < O {
		goto cm
	}
	cW = O
cn:
	cX = 1
	cY = (N-cW)<<(uint(cX)%32) | int32(uint32(bd)>>31)
	cZ = bd << (uint(cX) % 32)
	if N < O {
		goto co
	}
	c0 = ah
cp:
	aC = c0 + cV
	c1 = int32(uint32(ah) >> 1)
	if c1 != 0 {
		N = cY
		bd = cZ
		be = bf
		ah = c1
		cV = aC
		goto cj
	}
	ai = cY
	aD = cZ
	P = bf
	aj = -2147483648
	bg = 0
	bh = cE
cq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = aj + bh
	c2 = base.B2i32(uint32(aD) < uint32(aE))
	if (c2|base.B2i32(ai != P))&base.B2i32(ai <= P) == 0 {
		goto cr
	}
	c5 = ai
	bi = aD
	c6 = P
	Q = bg
	c7 = bh
cs:
	bj = 1
	c8 = c5<<(uint(bj)%32) | int32(uint32(bi)>>31)
	c9 = bi << (uint(bj) % 32)
	da = int32(uint32(aj) >> (uint(bj) % 32))
	if da != 0 {
		ai = c8
		aD = c9
		P = c6
		aj = da
		bg = Q
		bh = c7
		goto cq
	}
	if c8|c9 == 0 {
		bk = Q
		aF = aC
		goto u
	}
	if Q == -1 {
		goto ct
	}
	bk = Q&1 + Q
	aF = aC
u:
	db = 1
	au = base.F64_reinterpret_i64(base.I64_extend_i32_u(aF<<31|int32(uint32(bk)>>(uint(db)%32))) | base.I64_extend_i32_u(cR<<19&-1048576+aF>>(uint(db)%32)+1071644672)<<32)
v:
	aY = base.F64_reinterpret_i64(base.I64_reinterpret_f64(au) & -4294967296)
	eW = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), eT)), au), base.F64_div(base.F64_sub(l, base.F64_mul(aY, aY)), base.F64_add(au, aY))), aY)
	ac = base.F64_add(eW, eW)
	goto d
cc:
	au = base.F64_add(l, base.F64_mul(l, l))
	goto v
w:
	au = eV
	goto v
cu:
	eU = base.F64_sub(l, l)
	eV = base.F64_div(eU, eU)
	goto w
cd:
	if L&2147483647|az == 0 {
		eV = l
		goto w
	}
	if cs < 0 {
		goto cu
	}
	goto ce
cf:
	if fp == 0 {
		goto cv
	}
	aA = L
	bb = az
	cM = 1
cw:
	cN = 0
	if uint32(aA) < 1048576 {
		goto cx
	}
	ag = cN
cy:
	cO = int32(int64(int32(uint32(bb)>>(uint(cN-ag)%32))) | int64(aA<<(uint(ag)%32)))
	aB = bb << (uint(ag) % 32)
	cP = cM - ag
	goto cg
cv:
	ba = az
	cH = 21
cz:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cI = 21
	cJ = cH - cI
	cK = ba << (uint(cI) % 32)
	cL = int32(uint32(ba) >> 11)
	if cL == 0 {
		ba = cK
		cH = cJ
		goto cz
	}
	aA = cL
	bb = cK
	cM = cJ - 20
	goto cw
cx:
	ag = 20 - (base.I32_clz(aA) ^ 31)
	goto cy
ch:
	cS = 1
	cT = cQ<<(uint(cS)%32) | int32(uint32(aB)>>31)
	bc = aB << (uint(cS) % 32)
	goto ci
ck:
	bf = be
	goto cl
cm:
	cW = 0
	goto cn
co:
	c0 = 0
	goto cp
cr:
	c3 = 0
	c4 = aj + aE
	c5 = ai - P - c2
	bi = aD - aE
	c6 = P + base.B2i32(aE < c3)&base.B2i32(c3 <= c4)
	Q = aj + bg
	c7 = c4
	goto cs
ct:
	bk = 0
	aF = aC + 1
	goto u
bU:
	aZ = base.F64_add(p, base.F64_mul(p, p))
	goto t
x:
	aZ = eY
	goto t
cA:
	eX = base.F64_sub(p, p)
	eY = base.F64_div(eX, eX)
	goto x
bV:
	if R&2147483647|aG == 0 {
		eY = p
		goto x
	}
	if ct < 0 {
		goto cA
	}
	goto bW
bX:
	if fq == 0 {
		goto cB
	}
	aH = R
	bm = aG
	dk = 1
cC:
	dl = 0
	if uint32(aH) < 1048576 {
		goto cD
	}
	ak = dl
cE:
	dm = int32(int64(int32(uint32(bm)>>(uint(dl-ak)%32))) | int64(aH<<(uint(ak)%32)))
	aI = bm << (uint(ak) % 32)
	dn = dk - ak
	goto bY
cB:
	bl = aG
	df = 21
cF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dg = 21
	dh = df - dg
	di = bl << (uint(dg) % 32)
	dj = int32(uint32(bl) >> 11)
	if dj == 0 {
		bl = di
		df = dh
		goto cF
	}
	aH = dj
	bm = di
	dk = dh - 20
	goto cC
cD:
	ak = 20 - (base.I32_clz(aH) ^ 31)
	goto cE
bZ:
	dq = 1
	dr = do<<(uint(dq)%32) | int32(uint32(aI)>>31)
	bn = aI << (uint(dq) % 32)
	goto b0
b2:
	bq = bp
	goto b3
b4:
	du = 0
	goto b5
b6:
	dy = 0
	goto b7
b9:
	dB = 0
	dC = an + aL
	dD = am - U - dA
	bt = aK - aL
	dE = U + base.B2i32(aL < dB)&base.B2i32(dB <= dC)
	V = an + br
	dF = dC
	goto ca
cb:
	bv = 0
	aM = aJ + 1
	goto s
aL:
	e0 = float64(0)
	goto aM
aN:
	e4 = base.F64_add(cg, float64(1))
	goto aO
aP:
	ch = base.F64_add(cd, e5)
	goto aQ
aR:
	ci = e6
	goto aS
aT:
	e8 = base.F64_add(ce, float64(360))
	goto aU
}
func Fn1329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bk, dF, s, ad, I, bl, bm, bn, bo, bp, bq, dG, t, br, u, bs float64
	var bt, bu float64
	var dH, c, o, dI, dJ, dK, bv, dL, dM, dN, J, dO, dP, dQ, dR, dS int32
	var bw, dT, dU, K, L, bx, e, dV, dW, dX, dY, by, dZ, aA, bz, d0 int32
	var bA, bB, B, aB, d1, ae, bC, d2, bD, d3, aC, C, aD, bE, bF, d4 int32
	var bG, d5, d6, aE, d7, d8, bH, d9, ea, eb, ec, ed, ee, N, ef, eg int32
	var eh, af, ag, ei, p, ej, ek, ah, O, el, em, aF, en, eo, bI, ep int32
	var bJ, ai, aj, eq, bK, bL, er, es, et, eu, ev, ew, ex, P, ey, q int32
	var ez, eA, bM, aG, aH, eB, eC, bN, eD, bO, eE, eF, bP, aI, eG, eH int32
	var bQ, aJ, aK, aL, eI, eJ, eK, bR, bS, bT, bU, aM, eL, eM, ak, eN int32
	var Q, eO, eP, bV, eQ, g, eR, bW, eS, eT, al, eU, bX, eV, eW, aN int32
	var eX, eY, bY, eZ, bZ, b0, e0, e1, b1, e2, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, fb, fc, b2, aO, b3, aP, fd, fe, ff, fg, fh, fi, v, fj int32
	var b4, fk, w, R, fl, b5, b6, b7, fm, b8, b9, ca, fn, cb, cc, cd int32
	var ce, fo, fp, cf, cg, aQ, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var ch, S, aR, ci, aS, fA, fB, aT, cj, fC, fD, fE, ck, cl, fF, fG int32
	var fH, fI, fJ, fK, fL, cm, aU, cn, co, am, aV, T, fM, fN, fO, U int32
	var cp, fP, V, cq, cr, fQ, fR, aW, aX, fS, fT, cs, aY, ct, fU, fV int32
	var cu, fW, cv, aZ, fX, fY, a0, cw, cx, fZ, f0, f1, f2, f3, a1, D int32
	var an, i, f4, a2, f5, cy, f6, n, f7, cz, a3, f8, W, ao, f9, a4 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, cA, gj, gk, gl, gm, cB, cC int32
	var ap, cD, gn, aq, E, gp, cE, cF, gq, a5, cG, gr, X, ar, gs, a6 int32
	var gt, gu, gv, gw, gx, gy, gz, gA, gB, cH, gC, gD, cI, gE, gF, gG int32
	var gH, gI, gJ, cJ, cK, gK, gL, gM, gN, cL, gO, cM, cN, cO, gP, gQ int32
	var gR, gS, gT, gU, cP, as, x, at, cQ, a7, gV, gW, cR, cS, gX, gY int32
	var gZ, g0, g1, g2, F, g3, cT, cU, g4, g5, g6, cV, a8, cW, g7, g8 int32
	var g9, ha, hb, hc, r, cX, cY, cZ, hd, he, hf, hg, hh, hi, hj, hk int32
	var c0, c1, hl, c2, c3, au, G, hm, c4, c5, hn, a9, c6, ho, Y, av int32
	var hp, ba, hq, hr, hs, ht, hu, hv, hw, hx, hy, c7, hz, hA, c8, c9 int32
	var hB, hC, hD, hE, h, hF, hG, aw, hH, hI, bb, bc, bd, be, hJ, hK int32
	var hL int32
	var bf, da, hM, hN, j, y, bg, db, dc, dd, de, df, d, f, Z, dg int64
	var dh, di, hO, hP, dj, dk, dl, dm, z, dn, hQ, do, dp, hR, hS, k int64
	var dq, dr, bh, ds, dt, du, A, dv, l, dw, aa, H, bi, ab, dx, hT int64
	var hU, dy, bj, ax, dz, dA, ay, ac, dB, hV, dC, az, dD, dE, hW int64
	_, _, _, _ = dM, dP, gP, hJ
	bk = float64(0)
	dH = m.G0
	c = dH - 144
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o
	if o != 0 {
		goto R
	}
S:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	da = bf & -4294967296
	if da == -498216206336 {
		goto T
	}
	if bf&-17179869184 == -532575944704 {
		goto U
	}
	m.StepsLeft = b - 1
	dU = Fn6871(m, l0, l2+8)
	a = m.M
	b = m.StepsLeft
	K = dU
V:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = K
	L = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bx
	if K == 0 {
		goto W
	}
	e = c + 56
	dV = *(*int32)(unsafe.Add(a, uint32(K)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	if dX == 25358736 {
		goto X
	}
	by = 0
	m.StepsLeft = b - 1
	dZ = Fn1138(m, l0, e, c+40)
	a = m.M
	b = m.StepsLeft
	if dZ == by {
		aw = by
		goto q
	}
Y:
	aA = l2 + 16
	if l1 == 0 {
		goto Z
	}
	j = *(*int64)(unsafe.Add(a, uint32(c)+40))
	y = *(*int64)(unsafe.Add(a, uint32(aA)))
	bg = y & -4294967296
	if bg == -523986010112 {
		d = j
		f = 0
		goto i
	}
	if bg == -541165879296 {
		goto aa
	}
	if uint64(y) < 18446743528248705024 {
		goto ab
	}
	if bg != -489626271744 {
		goto B
	}
	bz = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(y))))
	if bz&2048 == 0 {
		goto B
	}
	I = base.F64_convert_i32_u(int32(uint32(bz) >> 16))
r:
	bl = base.F64_convert_i64_u(j)
	if base.F64_lt(bl, I) != 0 {
		goto ac
	}
	bm = I
ad:
	bq = bm
ae:
	d = j
	f = base.I64_trunc_sat_f64_u(bq)
i:
	bA = 0
	bB = l1 - 2
	if uint32(bB) <= uint32(l1) {
		goto af
	}
	B = bA
ag:
	aB = c + 32
	d1 = m.G0
	ae = d1 - 16
	m.G0 = ae
	switch l1 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
	Z = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	dg = Z & -4294967296
	if dg == -541165879296 {
		goto aj
	}
	if uint64(Z) < 18446743528248705024 {
		goto ak
	}
	if dg != -489626271744 {
		goto C
	}
	bC = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Z))))
	if bC&2048 == 0 {
		goto C
	}
	u = base.F64_convert_i32_u(int32(uint32(bC) >> 16))
j:
	bs = base.F64_convert_i64_u(d - f)
	if base.F64_gt(u, bs) != 0 {
		goto al
	}
	bt = u
am:
	if base.F64_lt(u, float64(0)) != 0 {
		goto an
	}
	bu = bt
ao:
	dh = base.I64_trunc_sat_f64_u(bu)
	*(*int64)(unsafe.Add(a, uint32(aB))) = dh
	if uint64(d+base.I64_extend_i32_u(B)-dh) < 9007199254740992 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1069(m, l0, 595, 0)
	a = m.M
	b = m.StepsLeft
ap:
	bD = 0
aq:
	m.G0 = ae + 16
	if bD == 0 {
		aw = bA
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d3
	aC = c + 28
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	bE = *(*int32)(unsafe.Add(a, uint32(aD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if d4&48 != 0 {
		goto ar
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+4)))
	if eL&16 == 0 {
		goto b
	}
e:
	A = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if 4294967296 <= uint64(A) {
		goto as
	}
	S = base.I32_wrap_i64(A)
	dv = A + f
	if 4294967295 < uint64(dv) {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ci = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(ci)))
	fA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if fA != 25358736 {
		goto t
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aT = fB - 16
	cj = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if cj != fC {
		goto E
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if fD&128 != 0 {
		goto E
	}
	if uint64(dv) <= uint64(base.I64_extend_i32_u(cj)) {
		goto u
	}
E:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+8)))
	if fE&4 != 0 {
		goto t
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if ck == 0 {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	fG = *(*int32)(unsafe.Add(a, uint32(fF+56)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+36))
	if ck != fH {
		goto t
	}
	fI = *(*int32)(unsafe.Add(a, uint32(cl)+1152))
	if fI == 0 {
		goto u
	}
t:
	m.StepsLeft = b - 1
	fJ = Fn1136(m, aR)
	a = m.M
	b = m.StepsLeft
	if fJ != 0 {
		goto D
	}
u:
	if l3 == 0 {
		l = A
		goto k
	}
	fK = *(*int32)(unsafe.Add(a, uint32(e)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(fL-12)))
	aU = base.I32_wrap_i64(f)
	cn = cm - aU
	if uint32(S) < uint32(cn) {
		goto at
	}
	co = cn
au:
	if uint32(aU) < uint32(cm) {
		goto av
	}
	am = 0
aw:
	aV = 0
	m.StepsLeft = b - 1
	T = Fn1181(m, l0, am, aV, aV)
	a = m.M
	b = m.StepsLeft
	if T == aV {
		goto F
	}
	if S < 0 {
		goto ax
	}
ay:
	fN = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(fN-4))) = S
	if am == 0 {
		goto F
	}
	fO = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn1182(m, T, fO, aU, am)
	a = m.M
	b = m.StepsLeft
F:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = T
	if T != 0 {
		l = A
		goto k
	}
	h = 0
a:
	hF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hG
	aw = h
q:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bb = aw
	bc = hH
	bd = hI
G:
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if be != 0 {
		goto az
	}
aA:
	m.G0 = c + 144
	m.StepsLeft = b
	return bb
R:
	dI = 8506399
	dJ = 8520982
	dK = c + 60
	bv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	dL = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(dL) <= uint32(bv) {
		goto aB
	}
aC:
	dM = 4
	dN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+4))))
	J = dN + bv*40
	dO = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J))), uint32(dI))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J)+4)), uint32(dJ))
	dP = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J)+8)), uint32(dK))
	dQ = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J)+32)), uint32(dQ))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J)+24)), uint32(dO))
	dR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	dS = dR + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+8)), uint32(dS))
	goto S
aB:
	m.StepsLeft = b - 1
	Fn5250(m, o)
	a = m.M
	b = m.StepsLeft
	goto aC
T:
	K = base.I32_wrap_i64(bf)
	goto V
U:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8428180
	if da == -532575944704 {
		goto aD
	}
	bw = 8529440
aE:
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c, 1)
	a = m.M
	b = m.StepsLeft
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 48
	bb = 0
	bc = l0 + 12
	bd = dT
	goto G
aD:
	bw = 8480040
	goto aE
W:
	bb = 0
	bc = L
	bd = bx
	goto G
X:
	dY = *(*int32)(unsafe.Add(a, uint32(K)+12))
	hM = int64(*(*uint32)(unsafe.Add(a, uint32(dY-4))))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = hM
	goto Y
Z:
	hN = *(*int64)(unsafe.Add(a, uint32(c)+40))
	d = hN
	f = 0
	goto i
aa:
	if y&2147483648 == 0 {
		goto aF
	}
	dd = 0
	de = j - (dd-y)&4294967295
	if uint64(de) <= uint64(j) {
		goto aG
	}
	df = dd
aH:
	d = j
	f = df
	goto i
aF:
	db = y & 2147483647
	if uint64(j) < uint64(db) {
		goto aI
	}
	dc = db
aJ:
	d = j
	f = dc
	goto i
aI:
	dc = j
	goto aJ
aG:
	df = de
	goto aH
aK:
	bn = float64(0)
	bo = base.F64_add(ad, base.F64_convert_i64_u(j))
	if base.F64_lt(bo, bn) != 0 {
		goto aL
	}
	bp = bo
aM:
	bq = bp
	goto ae
aN:
	aw = 0
	goto q
ab:
	s = base.F64_reinterpret_i64(y)
aO:
	if base.F64_eq(s, float64(0)) != 0 {
		I = bk
		goto r
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(s)&9223372036854775807) {
		goto aP
	}
	ad = base.F64_add(base.F64_trunc(s), float64(0))
aQ:
	if base.F64_ge(ad, float64(0)) == 0 {
		goto aK
	}
	I = ad
	goto r
B:
	m.StepsLeft = b - 1
	d0 = Fn1672(m, l0, aA, c+80)
	a = m.M
	b = m.StepsLeft
	if d0 == 0 {
		goto aN
	}
	dF = *(*float64)(unsafe.Add(a, uint32(c)+80))
	s = dF
	goto aO
aP:
	if base.F64_eq(s, s) != 0 {
		ad = s
		goto aQ
	}
	I = bk
	goto r
ac:
	bm = bl
	goto ad
aL:
	bp = bn
	goto aM
af:
	B = bB
	goto ag
s:
	bD = 1
	goto aq
ah:
	*(*int64)(unsafe.Add(a, uint32(aB))) = 0
	goto s
ai:
	*(*int64)(unsafe.Add(a, uint32(aB))) = d - f
	goto s
aj:
	u = base.F64_convert_i32_s(base.I32_wrap_i64(Z))
	goto j
ak:
	t = base.F64_reinterpret_i64(Z)
aR:
	if base.F64_eq(t, float64(0)) != 0 {
		u = float64(0)
		goto j
	}
	if base.F64_eq(t, t) != 0 {
		goto aS
	}
	br = float64(0)
aT:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(t)&9223372036854775807) {
		u = br
		goto j
	}
	u = base.F64_add(base.F64_trunc(t), float64(0))
	goto j
C:
	m.StepsLeft = b - 1
	d2 = Fn1672(m, l0, l2+24, ae+8)
	a = m.M
	b = m.StepsLeft
	if d2 == 0 {
		goto ap
	}
	dG = *(*float64)(unsafe.Add(a, uint32(ae)+8))
	t = dG
	goto aR
aS:
	br = t
	goto aT
al:
	bt = bs
	goto am
an:
	bu = float64(0)
	goto ao
k:
	dw = d - l
	aa = base.I64_extend_i32_u(B)
	H = dw + aa
	if uint64(aa) < uint64(l) {
		goto aU
	}
	if uint64(aa) <= uint64(l) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = d
	cP = base.I32_wrap_i64(l)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = cP
	as = c + 80
	x = 2
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	cQ = *(*int32)(unsafe.Add(a, uint32(at)))
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	gV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if gV != 25358736 {
		r = x
		goto d
	}
	hV = *(*int64)(unsafe.Add(a, uint32(as)))
	if 4294967295 < uint64(hV) {
		r = x
		goto d
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+8)))
	if gW&4 != 0 {
		goto H
	}
	cR = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if cR == 0 {
		F = at
		goto I
	}
	cS = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	gY = *(*int32)(unsafe.Add(a, uint32(gX+56)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+36))
	if cR != gZ {
		goto H
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cS)+1152))
	if g0 == 0 {
		F = at
		goto I
	}
H:
	m.StepsLeft = b - 1
	g1 = Fn1136(m, at)
	a = m.M
	b = m.StepsLeft
	if g1 != 0 {
		r = x
		goto d
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(e)))
	F = g2
I:
	g3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(g3-16)))
	if cT&2 != 0 {
		r = x
		goto d
	}
	cU = *(*int32)(unsafe.Add(a, uint32(F)))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+8)))
	if g4&2 != 0 {
		r = x
		goto d
	}
	if cT&256 == 0 {
		goto J
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(cU)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(g6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(cV)+96))
	cW = cV + 92
	if a8 == cW {
		goto J
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if g7 != cW {
		r = x
		goto d
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if g8 == F {
		r = x
		goto d
	}
J:
	g9 = *(*int32)(unsafe.Add(a, uint32(as)))
	ha = *(*int32)(unsafe.Add(a, uint32(as)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(as)+12))
	m.StepsLeft = b - 1
	hc = Fn1141(m, F, l0, g9, ha-hb)
	a = m.M
	b = m.StepsLeft
	r = hc
d:
	switch r {
	case 0:
		goto K
	case 1:
		goto aV
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = -523986010112
	cX = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cY
	if uint64(f) < uint64(dw) {
		goto aW
	}
	c0 = cY
	c1 = cX
aX:
	*(*int32)(unsafe.Add(a, uint32(c1))) = c0
l:
	m.StepsLeft = b - 1
	hA = Fn1163(m, l0, e, f, B, l2+32)
	a = m.M
	b = m.StepsLeft
	if hA == 0 {
		goto aY
	}
	c8 = 0
	m.StepsLeft = b - 1
	c9 = Fn1146(m, l0, e, H)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(l3 == c8)|base.B2i32(c9 == c8) != 0 {
		h = c9
		goto a
	}
	hW = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = hW | -498216206336
	h = 1
	goto a
b:
	z = *(*int64)(unsafe.Add(a, uint32(c)+32))
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 100
	dn = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = dn
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = dn
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l0 + 56
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c + 128
	hQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+56)))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = hQ | -498216206336
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = eM
	if uint64(z) < 2147483648 {
		goto aZ
	}
	do = base.I64_reinterpret_f64(base.F64_convert_i64_u(z))
a0:
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = do
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c - -64
	Q = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Q
	dp = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = dp
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[4])))
	bV = eP + 68
	eQ = m.G0
	g = eQ - 32
	m.G0 = g
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g + 8
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dp
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eR
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eS = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	eT = *(*int32)(unsafe.Add(a, uint32(eS+56)))
	al = *(*int32)(unsafe.Add(a, uint32(eT)+844))
	eU = *(*int32)(unsafe.Add(a, uint32(bV)))
	m.StepsLeft = b - 1
	Fn6985(m, g+24, al, l0, eU)
	a = m.M
	b = m.StepsLeft
	bX = g + 16
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if eV != 0 {
		goto a1
	}
	b0 = 0
	m.StepsLeft = b - 1
	e0 = Fn6640(m, l0, bW+72, bV, bX)
	a = m.M
	b = m.StepsLeft
	if e0 == b0 {
		b1 = b0
		goto a2
	}
a3:
	m.StepsLeft = b - 1
	e1 = Fn5157(m, l0, bX, 8637704, c+80, c+72, 0)
	a = m.M
	b = m.StepsLeft
	b1 = e1
a2:
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e3
	m.G0 = g + 32
	if b1 == 0 {
		goto a4
	}
	hS = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(hS)
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(e8))) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(c)+100))
	fb = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fb
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = -523986010112
	fc = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fc
	if base.B2i32(z == 0) == 0 {
		goto a5
	}
a6:
	m.StepsLeft = b - 1
	fv = Fn1146(m, l0, aC, z)
	a = m.M
	b = m.StepsLeft
	fw = *(*int32)(unsafe.Add(a, uint32(c)+80))
	fx = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fx
	if fv != 0 {
		l = z
		goto k
	}
	h = ak
	goto a
a7:
	if dk == -523986010112 {
		goto e
	}
	goto b
ar:
	if bF != 25358736 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d5 = *(*int32)(unsafe.Add(a, uint32(bG)+1048))
	if d5 != 0 {
		N = C
		goto m
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	aE = *(*int32)(unsafe.Add(a, uint32(d6+56)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aE)+872))
	if aD == d7 {
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aE)+32))
	if d8 == 0 {
		N = C
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aE)+36))
	if bH == 0 {
		N = C
		goto m
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if d9 != bH {
		N = C
		goto m
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[4])))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+236))
	m.StepsLeft = b - 1
	Fn6986(m, c+80, C, ec)
	a = m.M
	b = m.StepsLeft
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if ed == 0 {
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+56))
	N = ee
m:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = -523986010112
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[4])))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+236))
	af = c + 80
	ag = 0
	ei = m.G0
	p = ei - 16
	m.G0 = p
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(ag)
	m.StepsLeft = b - 1
	ej = Fn6859(m, l0, N, eh, p+12, p)
	a = m.M
	b = m.StepsLeft
	if ej == ag {
		ai = ag
		goto v
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if ek == 0 {
		goto a8
	}
	di = *(*int64)(unsafe.Add(a, uint32(p)))
	ah = base.I32_wrap_i64(di)
	O = *(*int32)(unsafe.Add(a, uint32(p)+12))
	switch base.I32_wrap_i64(int64(uint64(di)>>32))&255 - 3 {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
	}
	if ah&24 != 0 {
		ai = ag
		goto v
	}
	aF = int32(uint32(ah) >> 8)
	en = *(*int32)(unsafe.Add(a, uint32(O)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+4))
	bI = int32(uint32(eo)>>6) & 31
	if uint32(aF) < uint32(bI) {
		goto bb
	}
	ep = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bJ = ep + (aF-bI)<<3
bc:
	hP = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(af))) = hP
L:
	ai = 1
v:
	m.G0 = p + 16
	if ai == 0 {
		goto b
	}
	dj = *(*int64)(unsafe.Add(a, uint32(c)+80))
	dk = dj & -4294967296
	if dk != -498216206336 {
		goto a7
	}
	aj = base.I32_wrap_i64(dj)
	eq = *(*int32)(unsafe.Add(a, uint32(aj)))
	bK = *(*int32)(unsafe.Add(a, uint32(eq)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if base.B2i32(bL != 25515568)&base.B2i32(bL != 25515592) != 0 {
		goto b
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aj+16))))
	if er&96 != 0 {
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(aj+24)))
	if es != 483 {
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eu = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if et != eu {
		goto e
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[5])))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+20))
	P = 0
	ey = m.G0
	q = ey - 16
	m.G0 = q
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(P)
	m.StepsLeft = b - 1
	ez = Fn6859(m, l0, aj, ex|4, q+12, q)
	a = m.M
	b = m.StepsLeft
	if ez == P {
		aK = P
		goto M
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	switch eA {
	case 0:
		aJ = P
		goto w
	case 1:
		goto bd
	default:
		aK = P
	}
M:
	m.G0 = q + 16
	if aK == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aL == 0 {
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[4])))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+368))
	bR = 0
	dl = *(*int64)(unsafe.Add(a, uint32(aL+16)))
	if dl&8 == 0 {
		aM = bR
		goto N
	}
	bS = base.I32_wrap_i64(dl)
	bT = 0
	if base.B2i32(bS&16 == bT)|base.B2i32(bS&96 == bT) != 0 {
		aM = bR
		goto N
	}
	dm = *(*int64)(unsafe.Add(a, uint32(aL+48)))
	if dm&-4294967296 == -489626271744 {
		goto be
	}
	bU = 0
bf:
	aM = base.B2i32(bU == eK)
N:
	if aM != 0 {
		goto e
	}
	goto b
a8:
	*(*int64)(unsafe.Add(a, uint32(af))) = -523986010112
	goto L
ba:
	m.StepsLeft = b - 1
	em = Fn6155(m, O, ah, af)
	a = m.M
	b = m.StepsLeft
	ai = em
	goto v
a9:
	el = *(*int32)(unsafe.Add(a, uint32(O)+12))
	hO = *(*int64)(unsafe.Add(a, uint32(el+ah<<3)))
	*(*int64)(unsafe.Add(a, uint32(af))) = hO
	goto L
bb:
	bJ = O + aF<<3 + 16
	goto bc
w:
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = aJ
	aK = 1
	goto M
bd:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if bM&8 == 0 {
		goto x
	}
	aG = int32(uint32(bM) >> 8)
	aH = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(aH)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	bN = int32(uint32(eC)>>6) & 31
	if uint32(aG) < uint32(bN) {
		goto bg
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(eE+(aG-bN)<<3)))
	bP = *(*int32)(unsafe.Add(a, uint32(eF)))
	if bP == 0 {
		goto x
	}
	aI = bP
bh:
	eG = *(*int32)(unsafe.Add(a, uint32(aI)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	bQ = *(*int32)(unsafe.Add(a, uint32(eH)))
	if base.B2i32(bQ == 25515568)|base.B2i32(bQ == 25515592) != 0 {
		aJ = aI
		goto w
	}
x:
	aJ = 0
	goto w
bg:
	eD = *(*int32)(unsafe.Add(a, uint32(aH+aG<<3+16)))
	bO = *(*int32)(unsafe.Add(a, uint32(eD)))
	if bO != 0 {
		aI = bO
		goto bh
	}
	goto x
be:
	bU = base.I32_wrap_i64(dm)
	goto bf
aZ:
	do = z | -541165879296
	goto a0
a1:
	eW = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aN = int32(uint32(eW) >> 8)
	eX = *(*int32)(unsafe.Add(a, uint32(al)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	bY = int32(uint32(eY)>>6) & 31
	if uint32(aN) < uint32(bY) {
		goto bi
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	bZ = eZ + (aN-bY)<<3
bj:
	hR = *(*int64)(unsafe.Add(a, uint32(bZ)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = hR
	goto a3
bi:
	bZ = al + aN<<3 + 16
	goto bj
a4:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e7
	h = ak
	goto a
n:
	fy = *(*int32)(unsafe.Add(a, uint32(c)+80))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fz
	h = ak
	goto a
a5:
	b2 = c + 88
	aO = l0 + 48
	b3 = c + 72
	aP = 1
	k = 0
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if fd != 0 {
		goto bl
	}
bm:
	m.StepsLeft = b - 1
	ff = Fn1139(m, l0, e, e, k+f, c+19, b2)
	a = m.M
	b = m.StepsLeft
	if ff == 0 {
		goto n
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if fg == 0 {
		goto bn
	}
bo:
	du = k + 1
	if z != du {
		aP = aP + 2
		k = du
		goto bk
	}
	goto a6
bl:
	m.StepsLeft = b - 1
	fe = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if fe == 0 {
		goto n
	}
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 2
	fh = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fh
	if uint64(k) <= 2147483647 {
		goto bp
	}
	fi = m.G0
	v = fi - 48
	m.G0 = v
	if uint64(k) <= 4294967295 {
		goto bq
	}
	b4 = v + 16
	if 10000000000 <= uint64(k) {
		goto br
	}
	bh = k
	w = b4
bs:
	ds = 100000000
	dt = base.I64_div_u_s(bh, ds)
	R = 1
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(dt)<<(uint(R)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(fl)
	b5 = base.I32_wrap_i64(bh - dt*ds)
	b6 = 1000000
	b7 = base.I32_div_u_s(b5, b6)
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(b7<<(uint(R)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(fm)
	b8 = b5 - b7*b6
	b9 = 10000
	ca = base.I32_div_u_s(b8, b9)
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(ca<<(uint(R)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(fn)
	cb = b8 - ca*b9
	cc = 65535
	cd = 100
	ce = base.I32_div_u_s(cb&cc, cd)
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(ce<<(uint(R)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(fo)
	fp = int32(*(*uint16)(unsafe.Add(a, uint32((cb-ce*cd)&cc<<(uint(R)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+8)) = uint16(fp)
	cf = w + 10
bt:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	cg = v + 16
	m.StepsLeft = b - 1
	aQ = Fn6707(m, l0, cg, cf-cg, v+8)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto bu
	}
bv:
	m.G0 = v + 48
	if aQ == 0 {
		fq = *(*int32)(unsafe.Add(a, uint32(c)+64))
		fr = *(*int32)(unsafe.Add(a, uint32(c)+68))
		*(*int32)(unsafe.Add(a, uint32(fq))) = fr
		goto n
	}
bw:
	m.StepsLeft = b - 1
	fs = Fn6838(m, l0, aC, b3, b2, 1)
	a = m.M
	b = m.StepsLeft
	ft = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fu
	if fs == 0 {
		goto n
	}
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aP
	goto bw
bq:
	m.StepsLeft = b - 1
	fj = Fn622(m, v+16, base.I32_wrap_i64(k))
	a = m.M
	b = m.StepsLeft
	cf = fj
	goto bt
br:
	dq = 10000000000
	dr = base.I64_div_u_s(k, dq)
	m.StepsLeft = b - 1
	fk = Fn622(m, b4, base.I32_wrap_i64(dr))
	a = m.M
	b = m.StepsLeft
	bh = k - dr*dq
	w = fk
	goto bs
bu:
	*(*int32)(unsafe.Add(a, uint32(b3))) = aQ
	goto bv
as:
	ch = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, ch, 1)
	a = m.M
	b = m.StepsLeft
	h = ch
	goto a
D:
	U = 0
	m.StepsLeft = b - 1
	cp = Fn1181(m, l0, S, U, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cp
	if cp == U {
		h = U
		goto a
	}
	m.StepsLeft = b - 1
	fP = Fn1184(m, l0, e, f, A, aC)
	a = m.M
	b = m.StepsLeft
	if fP == 0 {
		h = U
		goto a
	}
	l = A
	goto k
at:
	co = S
	goto au
av:
	am = co
	goto aw
ax:
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn6676(m, fM+24248, l0)
	a = m.M
	b = m.StepsLeft
	goto ay
o:
	hD = *(*int32)(unsafe.Add(a, uint32(c)+80))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hE
	h = 0
	goto a
K:
	h = 0
	goto a
p:
	hB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hC = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hC
	goto K
aU:
	bi = aa + f
	ab = l + f
	if 4294967295 < uint64(d) {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cq = *(*int32)(unsafe.Add(a, uint32(V)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if fQ != 25358736 {
		goto c
	}
	fR = *(*int32)(unsafe.Add(a, uint32(V)+12))
	aW = fR - 16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX&2 != 0 {
		goto c
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+8)))
	if fS&2 != 0 {
		goto c
	}
	if aX&256 == 0 {
		goto O
	}
	fT = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fT)))
	aY = *(*int32)(unsafe.Add(a, uint32(cs)+96))
	ct = cs + 92
	if aY == ct {
		goto O
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if fU != ct {
		goto c
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if fV == V {
		goto c
	}
O:
	cu = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if uint64(base.I64_extend_i32_u(cu)) < uint64(d) {
		goto c
	}
	if aX&128 == 0 {
		goto bx
	}
by:
	cv = *(*int32)(unsafe.Add(a, uint32(V)))
	aZ = *(*int32)(unsafe.Add(a, uint32(cv)))
	fX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if fX != 25358736 {
		goto y
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+8)))
	if fY&4 != 0 {
		goto y
	}
	a0 = 0
	cw = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if cw == a0 {
		a1 = a0
		goto P
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ+56)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+36))
	if cw != f1 {
		goto y
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(cx)+1152))
	if f2 == 0 {
		a1 = a0
		goto P
	}
y:
	m.StepsLeft = b - 1
	f3 = Fn1136(m, V)
	a = m.M
	b = m.StepsLeft
	a1 = f3
P:
	if a1 != 0 {
		goto c
	}
bz:
	if base.B2i32(bi == 0) == 0 {
		goto bA
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+56))
	an = 0
	i = base.I32_wrap_i64(ab)
	if 2047 < uint32(i) {
		ap = an
		goto z
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	a2 = f4 - 16
	f5 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if f5 == i {
		ap = an
		goto z
	}
	cy = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cy&2 != 0 {
		ap = an
		goto z
	}
	if 2048 <= uint32(int32(uint32(cy)>>21)+i) {
		goto bB
	}
	n = a2
bC:
	if i != 0 {
		goto bD
	}
bE:
	gj = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = gj + i<<21
	gk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = gk - i
	gl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = gl - i
	gm = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cB = gm + i<<3
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cB
	hT = *(*int64)(unsafe.Add(a, uint32(n)))
	cC = cB - 16
	hU = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = hU
	*(*int64)(unsafe.Add(a, uint32(cC))) = hT
	ap = 1
z:
	if ap != 0 {
		goto bF
	}
	cD = i
bG:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn1177(m, gn, base.I32_wrap_i64(bi), cD, base.I32_wrap_i64(d-ab))
	a = m.M
	b = m.StepsLeft
bF:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	E = base.I32_wrap_i64(H)
	gp = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	cE = gp - 16
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if uint32(E) < uint32(cF) {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = E
bI:
	goto l
c:
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l0 + 52
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = gD
	if uint64(ab) < uint64(d) {
		goto bJ
	}
bK:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(cK)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	if gL != 25358736 {
		ay = d
		goto A
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+8)))
	if gM&4|base.B2i32(4294967295 < uint64(d)) != 0 {
		ay = d
		goto A
	}
	gN = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	cL = gN - 16
	gO = *(*int32)(unsafe.Add(a, uint32(cL)))
	if gO&32 != 0 {
		ay = d
		goto A
	}
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	cN = base.I32_wrap_i64(d)
	if uint32(cM) < uint32(cN) {
		goto bL
	}
	cO = cN
bM:
	ay = base.I64_extend_i32_u(cO)
A:
	ac = ay
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = base.B2i32(uint64(ac) <= uint64(H))
	if uint64(ac) <= uint64(H) {
		goto Q
	}
	gQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if gQ != 0 {
		goto bO
	}
bP:
	dB = ac - 1
	m.StepsLeft = b - 1
	gS = Fn1164(m, l0, e, dB)
	a = m.M
	b = m.StepsLeft
	if gS != 0 {
		ac = dB
		goto bN
	}
Q:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gU = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gU
	if uint64(ac) <= uint64(H) {
		goto l
	}
	h = 0
	goto a
bx:
	fW = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if cu == fW {
		goto bz
	}
	goto by
bA:
	cD = base.I32_wrap_i64(ab)
	goto bG
bB:
	m.StepsLeft = b - 1
	Fn6982(m, D)
	a = m.M
	b = m.StepsLeft
	f6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	n = f6 - 16
	goto bC
bD:
	f7 = m.G1
	cz = i
	a3 = an
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dx = *(*int64)(unsafe.Add(a, uint32(f8+a3)))
	if uint64(dx) < 18446743571198377984 {
		goto f
	}
	W = base.I32_wrap_i64(dx)
	ao = W & -1048576
	f9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if f9 != 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	ga = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4)+8))))
	if ga == 0 {
		goto f
	}
	gb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao+int32(uint32(W)>>6)&16380-192)))))
	if int32(uint32(gb)>>(uint(int32(uint32(W)>>3))%32))&1 != 0 {
		goto f
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+16)))
	if gc == 1 {
		goto bR
	}
bS:
	gg = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(W&-4096)+4)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, gg, W, gi)
	a = m.M
	b = m.StepsLeft
f:
	cA = cz - 1
	if cA != 0 {
		cz = cA
		a3 = a3 + 8
		goto bQ
	}
	goto bE
bR:
	gd = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+68))
	gf = *(*int32)(unsafe.Add(a, uint32(f7+172)))
	if ge != gf {
		goto f
	}
	goto bS
bH:
	gq = m.G1
	a5 = E << 3
	cG = cF
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	dy = *(*int64)(unsafe.Add(a, uint32(gr+a5)))
	if uint64(dy) < 18446743571198377984 {
		goto g
	}
	X = base.I32_wrap_i64(dy)
	ar = X & -1048576
	gs = *(*int32)(unsafe.Add(a, uint32(ar)))
	if gs != 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	gt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6)+8))))
	if gt == 0 {
		goto g
	}
	gu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar+int32(uint32(X)>>6)&16380-192)))))
	if int32(uint32(gu)>>(uint(int32(uint32(X)>>3))%32))&1 != 0 {
		goto g
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+16)))
	if gv == 1 {
		goto bU
	}
bV:
	gz = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(X&-4096)+4)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, gz, X, gB)
	a = m.M
	b = m.StepsLeft
g:
	cH = cG - 1
	if E != cH {
		a5 = a5 + 8
		cG = cH
		goto bT
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(gC-12))) = E
	m.StepsLeft = b - 1
	Fn6983(m, aq, l0, E)
	a = m.M
	b = m.StepsLeft
	goto bI
bU:
	gw = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+68))
	gy = *(*int32)(unsafe.Add(a, uint32(gq+172)))
	if gx != gy {
		goto g
	}
	goto bV
bJ:
	cI = c + 88
	bj = ab
	ax = bi
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if gE != 0 {
		goto bX
	}
bY:
	m.StepsLeft = b - 1
	gG = Fn1139(m, l0, e, e, bj, c - -64, cI)
	a = m.M
	b = m.StepsLeft
	if gG == 0 {
		goto o
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if gH == 1 {
		goto bZ
	}
	m.StepsLeft = b - 1
	gJ = Fn1170(m, l0, e, ax, cI)
	a = m.M
	b = m.StepsLeft
	if gJ == 0 {
		goto o
	}
b0:
	dz = 1
	dA = bj + dz
	if uint64(dA) < uint64(d) {
		bj = dA
		ax = ax + dz
		goto bW
	}
	goto bK
bX:
	m.StepsLeft = b - 1
	gF = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if gF == 0 {
		goto o
	}
	goto bY
bZ:
	m.StepsLeft = b - 1
	gI = Fn1164(m, l0, e, ax)
	a = m.M
	b = m.StepsLeft
	if gI != 0 {
		goto b0
	}
	goto o
bL:
	cO = cM
	goto bM
bO:
	m.StepsLeft = b - 1
	gR = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if gR == 0 {
		goto Q
	}
	goto bP
aV:
	hl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	c2 = base.I32_wrap_i64(f)
	c3 = c2 + cP
	m.StepsLeft = b - 1
	Fn1177(m, hl, B+c2, c3, base.I32_wrap_i64(d)-c3)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(c)+56))
	G = base.I32_wrap_i64(H)
	hm = *(*int32)(unsafe.Add(a, uint32(au)+12))
	c4 = hm - 16
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if uint32(G) < uint32(c5) {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = G
b2:
	goto l
aW:
	cZ = c + 72
	dC = d
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if hd != 0 {
		goto b4
	}
b5:
	az = dC - 1
	m.StepsLeft = b - 1
	hf = Fn1139(m, l0, e, e, az, c+19, cZ)
	a = m.M
	b = m.StepsLeft
	if hf == 0 {
		goto p
	}
	dD = az + (aa - l)
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if hg == 1 {
		goto b6
	}
	m.StepsLeft = b - 1
	hi = Fn1170(m, l0, e, dD, cZ)
	a = m.M
	b = m.StepsLeft
	if hi == 0 {
		goto p
	}
b7:
	if uint64(f) < uint64(az+(0-l)) {
		dC = az
		goto b3
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+64))
	c0 = hj
	c1 = hk
	goto aX
b4:
	m.StepsLeft = b - 1
	he = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if he == 0 {
		goto p
	}
	goto b5
b6:
	m.StepsLeft = b - 1
	hh = Fn1164(m, l0, e, dD)
	a = m.M
	b = m.StepsLeft
	if hh != 0 {
		goto b7
	}
	goto p
b1:
	hn = m.G1
	a9 = G << 3
	c6 = c5
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = *(*int32)(unsafe.Add(a, uint32(au)+12))
	dE = *(*int64)(unsafe.Add(a, uint32(ho+a9)))
	if uint64(dE) < 18446743571198377984 {
		goto h
	}
	Y = base.I32_wrap_i64(dE)
	av = Y & -1048576
	hp = *(*int32)(unsafe.Add(a, uint32(av)))
	if hp != 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(av)+32))
	hq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba)+8))))
	if hq == 0 {
		goto h
	}
	hr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av+int32(uint32(Y)>>6)&16380-192)))))
	if int32(uint32(hr)>>(uint(int32(uint32(Y)>>3))%32))&1 != 0 {
		goto h
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+16)))
	if hs == 1 {
		goto b9
	}
ca:
	hw = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(Y&-4096)+4)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, hw, Y, hy)
	a = m.M
	b = m.StepsLeft
h:
	c7 = c6 - 1
	if G != c7 {
		a9 = a9 + 8
		c6 = c7
		goto b8
	}
	hz = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(hz-12))) = G
	m.StepsLeft = b - 1
	Fn6983(m, au, l0, G)
	a = m.M
	b = m.StepsLeft
	goto b2
b9:
	ht = *(*int32)(unsafe.Add(a, uint32(av)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+68))
	hv = *(*int32)(unsafe.Add(a, uint32(hn+172)))
	if hu != hv {
		goto h
	}
	goto ca
aY:
	h = 0
	goto a
az:
	hJ = 8
	hK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(be)+8))))
	hL = hK - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(be)+8)), uint32(hL))
	goto aA
}
func Fn1344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, eA, c, eB, bf, bg, bh, N, T, eC, as, eD, eE, eF, az, O int32
	var bi, eG, eH, aA, at, aB, au, aC, eI, eJ, bj, eK, bk, eL, bl, bm int32
	var eM, aD, bn, bo, bp, bq, br, bs, U, aE, eN, av, C, bt, eO, aw int32
	var eP, eQ, bu, eR, eS, eT, eU, eV, eW, eX, eY, eZ, V, bv, e0, bw int32
	var bx, ax, e1, e2, e3, aF, by, bz, bA, e4, bB, aG, bC, e5, aH, bD int32
	var W, aI, bE, bF, bG, bH, aJ, bI, bJ, bK, o, u, bL, bM, e6, e7 int32
	var e8, e9, bN, fa, fb, fc, fd, fe, ff, fg, fh, bO, fi, fj, fk, fl int32
	var bP, bQ, bR, bS, bT, aK, bU, fm, aL, bV, X, aM, bW, bX, bY, bZ int32
	var aN, b0, b1, b2, p, v, b3, b4, fn, fo, fp, fq, b5, fr, fs, ft int32
	var fu, fv, fw, fx, fy, b6, fz, fA, fB, fC, b7, b8, b9, ca, cb, aO int32
	var cc, fD, aP, cd, Y, aQ, ce, cf, cg, ch, aR, ci, cj, ck, q, w int32
	var cl, cm, fE, fF, fG, fH, cn, fI, fJ, fK, fL, fM, fN, fO, fP, co int32
	var fQ, fR, fS, fT, cp, cq, cr, cs, ct, cu, aS, cv, fU, aT, cw, Z int32
	var aU, cx, cy, cz, cA, aV, cB, cC, cD, r, x, cE, cF, fV, fW, fX int32
	var fY, cG, fZ, f0, f1, f2, f3, f4, f5, f6, cH, f7, f8, f9, ga, cI int32
	var cJ, cK, cL, cM, cN, aW, cO, gb, aX, cP, aa, aY, cQ, cR, cS, cT int32
	var aZ, cU, cV, cW, s, y, cX, cY, gc, gd, ge, gf, cZ, gg, gh, gi int32
	var gj, gk, gl, gm, gn, c0, gp, gq, gr, gs, c1, c2, c3, c4, c5, a0 int32
	var c6, gt, a1, c7, ab, a2, c8, c9, da, db, a3, dc, dd, de, t, z int32
	var df, dg, gu, gv, gw, gx, dh, gy, gz, gA, gB, gC, gD, gE, gF, di int32
	var gG, gH, gI, gJ, dj, dk, dl, dm, dn, do, P, a4, gK, a5, gL, f int32
	var dp, Q, gM, gN, dq, gO, gP, gQ, gR, A, dr, a6, gS, gT, ds, gU int32
	var gV, gW, gX, gY, gZ, g0, g1, g2, ac, dt, du, dv, a7, g3, dw, g4 int32
	var dx, ad, dy, dz, dA, R, a8, g5, a9, g6, g, dB, S, g7, g8, dC int32
	var g9, ha, hb, hc, B, dD, ba, hd, he, dE, hf, hg, hh, hi, hj, hk int32
	var hl, hm, hn, ae, dF, dG, dH, bb, ho, dI, hp, dJ, af, dK, d, hq int32
	var hr int32
	var dL, dM, D, bc, ay, ag, dN, dO, ah, dP, dQ, dR, ai, dS, dT, aj int64
	var dU, dV, dW, ak, dX, dY, al, dZ, d0, d1, am, d2, d3, an, d4, d5 int64
	var d6, ao, d7, d8, ap, d9, ea, eb, aq, ec, ed, ar, ee, ef, eg, eh int64
	var hs, bd, ei, ej, ek, el, em, en, ht, be, eo, ep, eq, er, es int64
	var hu, E, et, F, hv, G, eu, h, hw, H, ev, i, hx, I, ew, j float64
	var hy, J, ex, k, hz, K, ey, l, hA, L, ez, n float64
	e = 0
	eA = m.G0
	c = eA - 32
	m.G0 = c
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bf = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + bf
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + bf
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eB
	if l1 != 0 {
		goto O
	}
	bg = 8637704
P:
	dL = *(*int64)(unsafe.Add(a, uint32(bg)))
	bh = c + 20
	if dL&-4294967296 != -498216206336 {
		goto q
	}
	N = base.I32_wrap_i64(dL)
	T = *(*int32)(unsafe.Add(a, uint32(N)))
	eC = *(*int32)(unsafe.Add(a, uint32(T)))
	as = *(*int32)(unsafe.Add(a, uint32(eC)))
	if base.B2i32(25493792 <= uint32(as))&base.B2i32(uint32(as) < 25494656) != 0 {
		au = N
		aC = T
		goto F
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if eD&48 != 0 {
		aA = N
		at = as
		aB = T
		goto G
	}
	eE = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	if eF != 25437567 {
		aA = N
		at = as
		aB = T
		goto G
	}
	az = N
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	O = Fn5120(m, az)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto R
	}
S:
	if O == 0 {
		goto T
	}
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	eG = *(*int32)(unsafe.Add(a, uint32(bi)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	aA = O
	at = eH
	aB = bi
G:
	if uint32(at) < 25493792 {
		goto q
	}
	if uint32(at) < 25494656 {
		au = aA
		aC = aB
		goto F
	}
q:
	bs = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 636, bs)
	a = m.M
	b = m.StepsLeft
	U = bs
e:
	if U == 0 {
		d = e
		goto a
	}
	if uint32(l1) <= 1 {
		goto U
	}
	aE = l2 + 24
V:
	eN = m.G0
	av = eN - 16
	m.G0 = av
	C = *(*int32)(unsafe.Add(a, uint32(bh)))
	bt = *(*int32)(unsafe.Add(a, uint32(C+24)))
	if bt != 0 {
		V = bt
		goto f
	}
	m.StepsLeft = b - 1
	eO = Fn5319(m, C)
	a = m.M
	b = m.StepsLeft
	if eO != 0 {
		goto W
	}
	aw = 0
	eP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP-16))))
	if eQ&8 == aw {
		V = aw
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C+16)))
	eR = *(*int32)(unsafe.Add(a, uint32(bu)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	if eT != 25489056 {
		V = aw
		goto f
	}
	eU = *(*int32)(unsafe.Add(a, uint32(C+48)))
	if eU == 0 {
		V = aw
		goto f
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bu+16)))
	eW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eV)+8))))
	eX = *(*int32)(unsafe.Add(a, uint32(C+32)))
	m.StepsLeft = b - 1
	eY = Fn5317(m, C)
	a = m.M
	b = m.StepsLeft
	eZ = base.I32_div_u_s(eW-eX, eY)
	V = eZ
f:
	D = *(*int64)(unsafe.Add(a, uint32(aE)))
	if D&-2147483648 == -541165879296 {
		goto X
	}
	bc = D & -4294967296
	if bc == -523986010112 {
		ay = 0
		goto r
	}
	if bc == -541165879296 {
		F = base.F64_convert_i32_s(base.I32_wrap_i64(D))
		goto g
	}
	if uint64(D) < 18446743528248705024 {
		goto Y
	}
	if bc != -489626271744 {
		goto H
	}
	bv = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(D))))
	if bv&2048 == 0 {
		goto H
	}
	F = base.F64_convert_i32_u(int32(uint32(bv) >> 16))
g:
	if base.F64_lt(F, float64(0))|base.F64_ge(F, float64(9.007199254740992e+15)) == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, 0)
	a = m.M
	b = m.StepsLeft
aa:
	ax = 0
s:
	m.G0 = av + 16
	if ax == 0 {
		d = e
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	aF = *(*int32)(unsafe.Add(a, uint32(e3)))
	by = 25494368
	if uint32(aF) < uint32(by) {
		goto ab
	}
	bz = by
ac:
	if uint32(aF) < 25494080 {
		goto ad
	}
	bA = bz
ae:
	e4 = base.I32_div_s(aF-bA, int32(24))
	switch e4 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto aj
	case 5:
		goto ak
	default:
	case 9:
		goto al
	case 10:
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
a:
	hq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hr
	m.G0 = c + 32
	m.StepsLeft = b
	return d
O:
	bg = l2 + 16
	goto P
T:
	br = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 124, br)
	a = m.M
	b = m.StepsLeft
	U = br
	goto e
F:
	eI = *(*int32)(unsafe.Add(a, uint32(au)+12))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(eI-16))))
	if eJ&8 != 0 {
		goto h
	}
	dM = *(*int64)(unsafe.Add(a, uint32(au+16)))
	if dM&-4294967296 == -515396075520 {
		goto h
	}
	bj = base.I32_wrap_i64(dM)
	if bj == 0 {
		goto h
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(bj+40))))
	if eK&8 == 0 {
		goto h
	}
	bk = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 602, bk)
	a = m.M
	b = m.StepsLeft
	U = bk
	goto e
R:
	if az != O {
		az = O
		goto Q
	}
	goto S
h:
	eL = *(*int32)(unsafe.Add(a, uint32(aC)))
	bl = *(*int32)(unsafe.Add(a, uint32(eL)))
	if base.B2i32(uint32(bl) < 25494080)|base.B2i32(25494368 <= uint32(bl)) == 0 {
		bm = 0
		m.StepsLeft = b - 1
		Fn1069(m, l0, 603, bm)
		a = m.M
		b = m.StepsLeft
		U = bm
		goto e
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(eM)))
	bn = 25494368
	if uint32(aD) < uint32(bn) {
		goto an
	}
	bo = bn
ao:
	if uint32(aD) < 25494080 {
		goto ap
	}
	bp = bo
aq:
	bq = base.I32_div_s(aD-bp, int32(24))
	if base.B2i32(uint32(bq) < 6)|base.B2i32(uint32(bq-9) < 2) != 0 {
		goto ar
	}
	goto q
an:
	bo = 25494080
	goto ao
ap:
	bp = 25493792
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(bh))) = au
	U = 1
	goto e
U:
	aE = 8637704
	goto V
W:
	bx = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 605, bx)
	a = m.M
	b = m.StepsLeft
	ax = bx
	goto s
r:
	if uint64(base.I64_extend_i32_u(V)) <= uint64(ay) {
		goto as
	}
	*(*uint32)(unsafe.Add(a, uint32(c+8))) = uint32(ay)
	ax = 1
	goto s
X:
	ay = D & 2147483647
	goto r
Z:
	ay = base.I64_trunc_sat_f64_u(F)
	goto r
Y:
	E = base.F64_reinterpret_i64(D)
at:
	if base.F64_eq(E, float64(0)) != 0 {
		F = float64(0)
		goto g
	}
	if base.F64_eq(E, E) != 0 {
		goto au
	}
	et = float64(0)
av:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(E)&9223372036854775807) {
		F = et
		goto g
	}
	F = base.F64_add(base.F64_trunc(E), float64(0))
	goto g
H:
	m.StepsLeft = b - 1
	e0 = Fn1672(m, l0, aE, av+8)
	a = m.M
	b = m.StepsLeft
	if e0 == 0 {
		goto aa
	}
	hu = *(*float64)(unsafe.Add(a, uint32(av)+8))
	E = hu
	goto at
au:
	et = E
	goto av
as:
	bw = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bw)
	a = m.M
	b = m.StepsLeft
	ax = bw
	goto s
d:
	d = 1
	goto a
am:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l1) <= 2 {
		goto aw
	}
	dA = l2 + 32
ax:
	m.StepsLeft = b - 1
	R = Fn5385(m, l0, dA)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		d = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(R) | -493921239040
	a8 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if a8 == 0 {
		goto ay
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(a8) < 3 {
		goto az
	}
	a9 = g5
aA:
	en = int64(*(*uint32)(unsafe.Add(a, uint32(a9))))
	if a8 != 1 {
		goto aB
	}
	be = en
aC:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if g6&8 != 0 {
		goto aD
	}
	eo = be
aE:
	ep = eo
aF:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if dB != 0 {
		goto aG
	}
	S = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7-16))))
	if g8&8 != 0 {
		B = S
		goto b
	}
	eq = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if eq&-4294967296 == -515396075520 {
		B = S
		goto b
	}
	dC = base.I32_wrap_i64(eq)
	if dC == 0 {
		B = S
		goto b
	}
	er = *(*int64)(unsafe.Add(a, uint32(dC+40)))
	if base.B2i32(er&8 == 0) == 0 {
		goto aH
	}
	if er&16 == 0 {
		B = S
		goto b
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if g9 != 0 {
		B = S
		goto b
	}
	ha = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if ha != 0 {
		B = S
		goto b
	}
	hb = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if hb != 0 {
		B = 1
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	B = base.B2i32(hc != 0)
b:
	dD = B
aI:
	if dD != 0 {
		goto aJ
	}
	ba = 596
	hd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(hd-16))))
	if he&8 == 0 {
		af = ba
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(g+16)))
	hf = *(*int32)(unsafe.Add(a, uint32(dE)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	if hh != 25489056 {
		af = ba
		goto i
	}
	hi = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if hi == 0 {
		af = ba
		goto i
	}
	hj = *(*int32)(unsafe.Add(a, uint32(dE+16)))
	hk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hj)+8))))
	hl = *(*int32)(unsafe.Add(a, uint32(g+32)))
	hm = *(*int32)(unsafe.Add(a, uint32(g)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ae = *(*int32)(unsafe.Add(a, uint32(hn)))
	if base.B2i32(uint32(ae) < 25493792)|base.B2i32(25494656 <= uint32(ae)) != 0 {
		goto aK
	}
	dF = 25494368
	if uint32(ae) < uint32(dF) {
		goto aL
	}
	dG = dF
aM:
	if uint32(ae) < 25494080 {
		goto aN
	}
	dH = dG
aO:
	bb = base.I32_div_s(ae-dH, int32(24))
	if base.B2i32(14 < uint32(bb))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bb)%32))&1 == 0) != 0 {
		goto aP
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bb<<2)+uint32(_consts[9])))
	dI = ho
aQ:
	hp = base.I32_div_u_s(hk-hl, dI)
	dJ = hp
aR:
	if uint32(dz) < uint32(dJ) {
		goto aS
	}
	af = 596
i:
	m.StepsLeft = b - 1
	Fn11038(m, l0, af, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
al:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l1) <= 2 {
		goto aT
	}
	do = l2 + 32
aU:
	m.StepsLeft = b - 1
	P = Fn5385(m, l0, do)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		d = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(P) | -493921239040
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if a4 == 0 {
		goto aV
	}
	gK = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(a4) < 3 {
		goto aW
	}
	a5 = gK
aX:
	eh = int64(*(*uint32)(unsafe.Add(a, uint32(a5))))
	if a4 != 1 {
		goto aY
	}
	bd = eh
aZ:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if gL&8 != 0 {
		goto a0
	}
	ei = bd
a1:
	ej = ei
a2:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if dp != 0 {
		goto a3
	}
	Q = 0
	gM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(gM-16))))
	if gN&8 != 0 {
		A = Q
		goto c
	}
	ek = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if ek&-4294967296 == -515396075520 {
		A = Q
		goto c
	}
	dq = base.I32_wrap_i64(ek)
	if dq == 0 {
		A = Q
		goto c
	}
	el = *(*int64)(unsafe.Add(a, uint32(dq+40)))
	if base.B2i32(el&8 == 0) == 0 {
		goto a4
	}
	if el&16 == 0 {
		A = Q
		goto c
	}
	gO = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if gO != 0 {
		A = Q
		goto c
	}
	gP = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if gP != 0 {
		A = Q
		goto c
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if gQ != 0 {
		A = 1
		goto c
	}
	gR = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	A = base.B2i32(gR != 0)
c:
	dr = A
a5:
	if dr != 0 {
		goto a6
	}
	a6 = 596
	gS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(gS-16))))
	if gT&8 == 0 {
		ad = a6
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f+16)))
	gU = *(*int32)(unsafe.Add(a, uint32(ds)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	if gW != 25489056 {
		ad = a6
		goto j
	}
	gX = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if gX == 0 {
		ad = a6
		goto j
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ds+16)))
	gZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gY)+8))))
	g0 = *(*int32)(unsafe.Add(a, uint32(f+32)))
	g1 = *(*int32)(unsafe.Add(a, uint32(f)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	ac = *(*int32)(unsafe.Add(a, uint32(g2)))
	if base.B2i32(uint32(ac) < 25493792)|base.B2i32(25494656 <= uint32(ac)) != 0 {
		goto a7
	}
	dt = 25494368
	if uint32(ac) < uint32(dt) {
		goto a8
	}
	du = dt
a9:
	if uint32(ac) < 25494080 {
		goto ba
	}
	dv = du
bb:
	a7 = base.I32_div_s(ac-dv, int32(24))
	if base.B2i32(14 < uint32(a7))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(a7)%32))&1 == 0) != 0 {
		goto bc
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[9])))
	dw = g3
bd:
	g4 = base.I32_div_u_s(gZ-g0, dw)
	dx = g4
be:
	if uint32(dn) < uint32(dx) {
		goto bf
	}
	ad = 596
j:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ad, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ak:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l1) <= 2 {
		goto bg
	}
	a0 = l2 + 32
bh:
	aq = *(*int64)(unsafe.Add(a, uint32(a0)))
	ec = aq & -4294967296
	if ec == -541165879296 {
		goto bi
	}
	if uint64(aq) < 18446743528248705024 {
		goto bj
	}
	if ec != -489626271744 {
		goto I
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aq))))
	if c6&2048 == 0 {
		goto I
	}
	n = base.F64_convert_i32_u(int32(uint32(c6) >> 16))
k:
	a1 = 0
	if base.B2i32(base.F64_ge(n, float64(-2.147483648e+09)) == a1)|base.F64_eq(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000)))|(base.B2i32(base.F64_le(n, float64(2.147483647e+09)) == a1)|base.F64_ne(n, base.F64_trunc(n))) == a1 {
		goto bk
	}
	ed = base.I64_reinterpret_f64(n)
	ar = ed
	ee = ed
bl:
	*(*int64)(unsafe.Add(a, uint32(l2))) = ee
	c7 = 0
	ab = base.I32_wrap_i64(int64(uint64(ar)>>52)) & 2047
	if base.B2i32(uint32(ab) < 1023)|base.B2i32(1106 < uint32(ab)) == c7 {
		goto bm
	}
	dd = c7
bn:
	de = 24
	t = c + de
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	df = *(*int32)(unsafe.Add(a, uint32(z+de)))
	if df != 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	gv = Fn5319(m, z)
	a = m.M
	b = m.StepsLeft
	if gv != 0 {
		goto bp
	}
	gw = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(gw-16))))
	if gx&8 == 0 {
		goto t
	}
	dh = *(*int32)(unsafe.Add(a, uint32(z+16)))
	gy = *(*int32)(unsafe.Add(a, uint32(dh)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	if gA != 25489056 {
		goto t
	}
	gB = *(*int32)(unsafe.Add(a, uint32(z+48)))
	if gB == 0 {
		goto t
	}
	gC = *(*int32)(unsafe.Add(a, uint32(dh+16)))
	gD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gC)+8))))
	gE = *(*int32)(unsafe.Add(a, uint32(z+32)))
	m.StepsLeft = b - 1
	gF = Fn5317(m, z)
	a = m.M
	b = m.StepsLeft
	di = 0
	*(*uint16)(unsafe.Add(a, uint32(t)+5)) = uint16(di)
	gG = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(gG)
	*(*uint8)(unsafe.Add(a, uint32(t)+7)) = uint8(di)
	gH = base.I32_div_u_s(gD-gE, gF)
	*(*int32)(unsafe.Add(a, uint32(t))) = gH
u:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if gI != 0 {
		goto bq
	}
	dj = 602
br:
	dk = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, dj, dk, 1)
	a = m.M
	b = m.StepsLeft
	d = dk
	goto a
aj:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l1) <= 2 {
		goto bs
	}
	aW = l2 + 32
bt:
	ao = *(*int64)(unsafe.Add(a, uint32(aW)))
	d7 = ao & -4294967296
	if d7 == -541165879296 {
		goto bu
	}
	if uint64(ao) < 18446743528248705024 {
		goto bv
	}
	if d7 != -489626271744 {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ao))))
	if cO&2048 == 0 {
		goto J
	}
	l = base.F64_convert_i32_u(int32(uint32(cO) >> 16))
l:
	aX = 0
	if base.B2i32(base.F64_ge(l, float64(-2.147483648e+09)) == aX)|base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000)))|(base.B2i32(base.F64_le(l, float64(2.147483647e+09)) == aX)|base.F64_ne(l, base.F64_trunc(l))) == aX {
		goto bw
	}
	d8 = base.I64_reinterpret_f64(l)
	ap = d8
	d9 = d8
bx:
	*(*int64)(unsafe.Add(a, uint32(l2))) = d9
	cP = 0
	aa = base.I32_wrap_i64(int64(uint64(ap)>>52)) & 2047
	if base.B2i32(uint32(aa) < 1023)|base.B2i32(1106 < uint32(aa)) == cP {
		goto by
	}
	cV = cP
bz:
	cW = 24
	s = c + cW
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(y+cW)))
	if cX != 0 {
		goto bA
	}
	m.StepsLeft = b - 1
	gd = Fn5319(m, y)
	a = m.M
	b = m.StepsLeft
	if gd != 0 {
		goto bB
	}
	ge = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge-16))))
	if gf&8 == 0 {
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(y+16)))
	gg = *(*int32)(unsafe.Add(a, uint32(cZ)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	if gi != 25489056 {
		goto v
	}
	gj = *(*int32)(unsafe.Add(a, uint32(y+48)))
	if gj == 0 {
		goto v
	}
	gk = *(*int32)(unsafe.Add(a, uint32(cZ+16)))
	gl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gk)+8))))
	gm = *(*int32)(unsafe.Add(a, uint32(y+32)))
	m.StepsLeft = b - 1
	gn = Fn5317(m, y)
	a = m.M
	b = m.StepsLeft
	c0 = 0
	*(*uint16)(unsafe.Add(a, uint32(s)+5)) = uint16(c0)
	gp = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(gp)
	*(*uint8)(unsafe.Add(a, uint32(s)+7)) = uint8(c0)
	gq = base.I32_div_u_s(gl-gm, gn)
	*(*int32)(unsafe.Add(a, uint32(s))) = gq
w:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if gr != 0 {
		goto bC
	}
	c1 = 602
bD:
	c2 = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, c1, c2, 1)
	a = m.M
	b = m.StepsLeft
	d = c2
	goto a
ai:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l1) <= 2 {
		goto bE
	}
	aS = l2 + 32
bF:
	am = *(*int64)(unsafe.Add(a, uint32(aS)))
	d2 = am & -4294967296
	if d2 == -541165879296 {
		goto bG
	}
	if uint64(am) < 18446743528248705024 {
		goto bH
	}
	if d2 != -489626271744 {
		goto K
	}
	cv = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(am))))
	if cv&2048 == 0 {
		goto K
	}
	k = base.F64_convert_i32_u(int32(uint32(cv) >> 16))
m:
	aT = 0
	if base.B2i32(base.F64_ge(k, float64(-2.147483648e+09)) == aT)|base.F64_eq(base.F64_abs(k), math.Float64frombits(uint64(0x7ff0000000000000)))|(base.B2i32(base.F64_le(k, float64(2.147483647e+09)) == aT)|base.F64_ne(k, base.F64_trunc(k))) == aT {
		goto bI
	}
	d3 = base.I64_reinterpret_f64(k)
	an = d3
	d4 = d3
bJ:
	*(*int64)(unsafe.Add(a, uint32(l2))) = d4
	cw = 0
	Z = base.I32_wrap_i64(int64(uint64(an)>>52)) & 2047
	if base.B2i32(uint32(Z) < 1023)|base.B2i32(1106 < uint32(Z)) == cw {
		goto bK
	}
	cC = cw
bL:
	cD = 24
	r = c + cD
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(x+cD)))
	if cE != 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	fW = Fn5319(m, x)
	a = m.M
	b = m.StepsLeft
	if fW != 0 {
		goto bN
	}
	fX = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX-16))))
	if fY&8 == 0 {
		goto x
	}
	cG = *(*int32)(unsafe.Add(a, uint32(x+16)))
	fZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if f1 != 25489056 {
		goto x
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(x+48)))
	if f2 == 0 {
		goto x
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(cG+16)))
	f4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f3)+8))))
	f5 = *(*int32)(unsafe.Add(a, uint32(x+32)))
	m.StepsLeft = b - 1
	f6 = Fn5317(m, x)
	a = m.M
	b = m.StepsLeft
	cH = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+5)) = uint16(cH)
	f7 = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(f7)
	*(*uint8)(unsafe.Add(a, uint32(r)+7)) = uint8(cH)
	f8 = base.I32_div_u_s(f4-f5, f6)
	*(*int32)(unsafe.Add(a, uint32(r))) = f8
y:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if f9 != 0 {
		goto bO
	}
	cI = 602
bP:
	cJ = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, cI, cJ, 1)
	a = m.M
	b = m.StepsLeft
	d = cJ
	goto a
ah:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l1) <= 2 {
		goto bQ
	}
	aO = l2 + 32
bR:
	ak = *(*int64)(unsafe.Add(a, uint32(aO)))
	dX = ak & -4294967296
	if dX == -541165879296 {
		goto bS
	}
	if uint64(ak) < 18446743528248705024 {
		goto bT
	}
	if dX != -489626271744 {
		goto L
	}
	cc = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ak))))
	if cc&2048 == 0 {
		goto L
	}
	j = base.F64_convert_i32_u(int32(uint32(cc) >> 16))
n:
	aP = 0
	if base.B2i32(base.F64_ge(j, float64(-2.147483648e+09)) == aP)|base.F64_eq(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000)))|(base.B2i32(base.F64_le(j, float64(2.147483647e+09)) == aP)|base.F64_ne(j, base.F64_trunc(j))) == aP {
		goto bU
	}
	dY = base.I64_reinterpret_f64(j)
	al = dY
	dZ = dY
bV:
	*(*int64)(unsafe.Add(a, uint32(l2))) = dZ
	cd = 0
	Y = base.I32_wrap_i64(int64(uint64(al)>>52)) & 2047
	if base.B2i32(uint32(Y) < 1023)|base.B2i32(1106 < uint32(Y)) == cd {
		goto bW
	}
	cj = cd
bX:
	ck = 24
	q = c + ck
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(w+ck)))
	if cl != 0 {
		goto bY
	}
	m.StepsLeft = b - 1
	fF = Fn5319(m, w)
	a = m.M
	b = m.StepsLeft
	if fF != 0 {
		goto bZ
	}
	fG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(fG-16))))
	if fH&8 == 0 {
		goto z
	}
	cn = *(*int32)(unsafe.Add(a, uint32(w+16)))
	fI = *(*int32)(unsafe.Add(a, uint32(cn)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if fK != 25489056 {
		goto z
	}
	fL = *(*int32)(unsafe.Add(a, uint32(w+48)))
	if fL == 0 {
		goto z
	}
	fM = *(*int32)(unsafe.Add(a, uint32(cn+16)))
	fN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fM)+8))))
	fO = *(*int32)(unsafe.Add(a, uint32(w+32)))
	m.StepsLeft = b - 1
	fP = Fn5317(m, w)
	a = m.M
	b = m.StepsLeft
	co = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+5)) = uint16(co)
	fQ = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(fQ)
	*(*uint8)(unsafe.Add(a, uint32(q)+7)) = uint8(co)
	fR = base.I32_div_u_s(fN-fO, fP)
	*(*int32)(unsafe.Add(a, uint32(q))) = fR
A:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if fS != 0 {
		goto b0
	}
	cp = 602
b1:
	cq = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, cp, cq, 1)
	a = m.M
	b = m.StepsLeft
	d = cq
	goto a
ag:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l1) <= 2 {
		goto b2
	}
	aK = l2 + 32
b3:
	ai = *(*int64)(unsafe.Add(a, uint32(aK)))
	dS = ai & -4294967296
	if dS == -541165879296 {
		goto b4
	}
	if uint64(ai) < 18446743528248705024 {
		goto b5
	}
	if dS != -489626271744 {
		goto M
	}
	bU = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ai))))
	if bU&2048 == 0 {
		goto M
	}
	i = base.F64_convert_i32_u(int32(uint32(bU) >> 16))
o:
	aL = 0
	if base.B2i32(base.F64_ge(i, float64(-2.147483648e+09)) == aL)|base.F64_eq(base.F64_abs(i), math.Float64frombits(uint64(0x7ff0000000000000)))|(base.B2i32(base.F64_le(i, float64(2.147483647e+09)) == aL)|base.F64_ne(i, base.F64_trunc(i))) == aL {
		goto b6
	}
	dT = base.I64_reinterpret_f64(i)
	aj = dT
	dU = dT
b7:
	*(*int64)(unsafe.Add(a, uint32(l2))) = dU
	bV = 0
	X = base.I32_wrap_i64(int64(uint64(aj)>>52)) & 2047
	if base.B2i32(uint32(X) < 1023)|base.B2i32(1106 < uint32(X)) == bV {
		goto b8
	}
	b1 = bV
b9:
	b2 = 24
	p = c + b2
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(v+b2)))
	if b3 != 0 {
		goto ca
	}
	m.StepsLeft = b - 1
	fo = Fn5319(m, v)
	a = m.M
	b = m.StepsLeft
	if fo != 0 {
		goto cb
	}
	fp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp-16))))
	if fq&8 == 0 {
		goto B
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(v+16)))
	fr = *(*int32)(unsafe.Add(a, uint32(b5)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if ft != 25489056 {
		goto B
	}
	fu = *(*int32)(unsafe.Add(a, uint32(v+48)))
	if fu == 0 {
		goto B
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b5+16)))
	fw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fv)+8))))
	fx = *(*int32)(unsafe.Add(a, uint32(v+32)))
	m.StepsLeft = b - 1
	fy = Fn5317(m, v)
	a = m.M
	b = m.StepsLeft
	b6 = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+5)) = uint16(b6)
	fz = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(fz)
	*(*uint8)(unsafe.Add(a, uint32(p)+7)) = uint8(b6)
	fA = base.I32_div_u_s(fw-fx, fy)
	*(*int32)(unsafe.Add(a, uint32(p))) = fA
C:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if fB != 0 {
		goto cc
	}
	b7 = 602
cd:
	b8 = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, b7, b8, 1)
	a = m.M
	b = m.StepsLeft
	d = b8
	goto a
af:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l1) <= 2 {
		goto ce
	}
	aG = l2 + 32
cf:
	ag = *(*int64)(unsafe.Add(a, uint32(aG)))
	dN = ag & -4294967296
	if dN == -541165879296 {
		goto cg
	}
	if uint64(ag) < 18446743528248705024 {
		goto ch
	}
	if dN != -489626271744 {
		goto N
	}
	bC = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ag))))
	if bC&2048 == 0 {
		goto N
	}
	h = base.F64_convert_i32_u(int32(uint32(bC) >> 16))
p:
	aH = 0
	if base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == aH)|base.F64_eq(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000)))|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == aH)|base.F64_ne(h, base.F64_trunc(h))) == aH {
		goto ci
	}
	dO = base.I64_reinterpret_f64(h)
	ah = dO
	dP = dO
cj:
	*(*int64)(unsafe.Add(a, uint32(l2))) = dP
	bD = 0
	W = base.I32_wrap_i64(int64(uint64(ah)>>52)) & 2047
	if base.B2i32(uint32(W) < 1023)|base.B2i32(1106 < uint32(W)) == bD {
		goto ck
	}
	bJ = bD
cl:
	bK = 24
	o = c + bK
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(u+bK)))
	if bL != 0 {
		goto cm
	}
	m.StepsLeft = b - 1
	e7 = Fn5319(m, u)
	a = m.M
	b = m.StepsLeft
	if e7 != 0 {
		goto cn
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8-16))))
	if e9&8 == 0 {
		goto D
	}
	bN = *(*int32)(unsafe.Add(a, uint32(u+16)))
	fa = *(*int32)(unsafe.Add(a, uint32(bN)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	if fc != 25489056 {
		goto D
	}
	fd = *(*int32)(unsafe.Add(a, uint32(u+48)))
	if fd == 0 {
		goto D
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bN+16)))
	ff = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fe)+8))))
	fg = *(*int32)(unsafe.Add(a, uint32(u+32)))
	m.StepsLeft = b - 1
	fh = Fn5317(m, u)
	a = m.M
	b = m.StepsLeft
	bO = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+5)) = uint16(bO)
	fi = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(fi)
	*(*uint8)(unsafe.Add(a, uint32(o)+7)) = uint8(bO)
	fj = base.I32_div_u_s(ff-fg, fh)
	*(*int32)(unsafe.Add(a, uint32(o))) = fj
E:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if fk != 0 {
		goto co
	}
	bP = 602
cp:
	bQ = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, bP, bQ, 1)
	a = m.M
	b = m.StepsLeft
	d = bQ
	goto a
ab:
	bz = 25494080
	goto ac
ad:
	bA = 25493792
	goto ae
ce:
	aG = 8637704
	goto cf
cg:
	h = base.F64_convert_i32_s(base.I32_wrap_i64(ag))
	goto p
ch:
	G = base.F64_reinterpret_i64(ag)
cq:
	if base.F64_eq(G, float64(0)) != 0 {
		h = float64(0)
		goto p
	}
	if base.F64_eq(G, G) != 0 {
		goto cr
	}
	eu = float64(0)
cs:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(G)&9223372036854775807) {
		h = eu
		goto p
	}
	h = base.F64_add(base.F64_trunc(G), float64(0))
	goto p
N:
	m.StepsLeft = b - 1
	e5 = Fn1672(m, l0, aG, c+24)
	a = m.M
	b = m.StepsLeft
	if e5 == 0 {
		d = e
		goto a
	}
	hv = *(*float64)(unsafe.Add(a, uint32(c)+24))
	G = hv
	goto cq
cr:
	eu = G
	goto cs
ci:
	ah = base.I64_reinterpret_f64(h)
	dP = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(h)) | -541165879296
	goto cj
ck:
	aI = (W - 1023) & 65535
	bE = 52
	if 1076 <= uint32(W) {
		goto ct
	}
	dQ = int64(uint64(ah) >> (uint(base.I64_extend_i32_u(bE-aI)) % 64))
cu:
	bF = base.I32_wrap_i64(dQ)
	bG = 1
	bH = bG << (uint(aI) % 32)
	if uint32(W) < 1055 {
		goto cv
	}
	aJ = bF
cw:
	if ah < 0 {
		goto cx
	}
	bI = aJ
cy:
	bJ = bI
	goto cl
ct:
	dQ = ah << (uint(base.I64_extend_i32_u(aI-bE)) % 64)
	goto cu
cv:
	aJ = int32(int64(bF&(bH-bG)) + int64(bH))
	goto cw
cx:
	bI = 0 - aJ
	goto cy
cm:
	bM = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+5)) = uint16(bM)
	e6 = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(e6)
	*(*int32)(unsafe.Add(a, uint32(o))) = bL
	*(*uint8)(unsafe.Add(a, uint32(o)+7)) = uint8(bM)
	goto E
cn:
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto E
D:
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967296
	goto E
cz:
	bR = 0
	dR = *(*int64)(unsafe.Add(a, uint32(u+40)))
	if dR&-4294967296 == -523986010112 {
		d = bR
		goto a
	}
	bS = base.I32_wrap_i64(dR)
	if bS == 0 {
		d = bR
		goto a
	}
	base.AtomicStore32_8(m, bS+bB, int32(0), bJ)
	goto d
co:
	fl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(bB) < uint32(fl) {
		goto cz
	}
	bP = 596
	goto cp
b2:
	aK = 8637704
	goto b3
b4:
	i = base.F64_convert_i32_s(base.I32_wrap_i64(ai))
	goto o
b5:
	H = base.F64_reinterpret_i64(ai)
cA:
	if base.F64_eq(H, float64(0)) != 0 {
		i = float64(0)
		goto o
	}
	if base.F64_eq(H, H) != 0 {
		goto cB
	}
	ev = float64(0)
cC:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(H)&9223372036854775807) {
		i = ev
		goto o
	}
	i = base.F64_add(base.F64_trunc(H), float64(0))
	goto o
M:
	m.StepsLeft = b - 1
	fm = Fn1672(m, l0, aK, c+24)
	a = m.M
	b = m.StepsLeft
	if fm == 0 {
		d = e
		goto a
	}
	hw = *(*float64)(unsafe.Add(a, uint32(c)+24))
	H = hw
	goto cA
cB:
	ev = H
	goto cC
b6:
	aj = base.I64_reinterpret_f64(i)
	dU = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(i)) | -541165879296
	goto b7
b8:
	aM = (X - 1023) & 65535
	bW = 52
	if 1076 <= uint32(X) {
		goto cD
	}
	dV = int64(uint64(aj) >> (uint(base.I64_extend_i32_u(bW-aM)) % 64))
cE:
	bX = base.I32_wrap_i64(dV)
	bY = 1
	bZ = bY << (uint(aM) % 32)
	if uint32(X) < 1055 {
		goto cF
	}
	aN = bX
cG:
	if aj < 0 {
		goto cH
	}
	b0 = aN
cI:
	b1 = b0
	goto b9
cD:
	dV = aj << (uint(base.I64_extend_i32_u(aM-bW)) % 64)
	goto cE
cF:
	aN = int32(int64(bX&(bZ-bY)) + int64(bZ))
	goto cG
cH:
	b0 = 0 - aN
	goto cI
ca:
	b4 = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+5)) = uint16(b4)
	fn = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(fn)
	*(*int32)(unsafe.Add(a, uint32(p))) = b3
	*(*uint8)(unsafe.Add(a, uint32(p)+7)) = uint8(b4)
	goto C
cb:
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	goto C
B:
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967296
	goto C
cJ:
	b9 = 0
	dW = *(*int64)(unsafe.Add(a, uint32(v+40)))
	if dW&-4294967296 == -523986010112 {
		d = b9
		goto a
	}
	ca = base.I32_wrap_i64(dW)
	if ca == 0 {
		d = b9
		goto a
	}
	base.AtomicStore32_8(m, ca+bT, int32(0), b1)
	goto d
cc:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(bT) < uint32(fC) {
		goto cJ
	}
	b7 = 596
	goto cd
bQ:
	aO = 8637704
	goto bR
bS:
	j = base.F64_convert_i32_s(base.I32_wrap_i64(ak))
	goto n
bT:
	I = base.F64_reinterpret_i64(ak)
cK:
	if base.F64_eq(I, float64(0)) != 0 {
		j = float64(0)
		goto n
	}
	if base.F64_eq(I, I) != 0 {
		goto cL
	}
	ew = float64(0)
cM:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(I)&9223372036854775807) {
		j = ew
		goto n
	}
	j = base.F64_add(base.F64_trunc(I), float64(0))
	goto n
L:
	m.StepsLeft = b - 1
	fD = Fn1672(m, l0, aO, c+24)
	a = m.M
	b = m.StepsLeft
	if fD == 0 {
		d = e
		goto a
	}
	hx = *(*float64)(unsafe.Add(a, uint32(c)+24))
	I = hx
	goto cK
cL:
	ew = I
	goto cM
bU:
	al = base.I64_reinterpret_f64(j)
	dZ = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(j)) | -541165879296
	goto bV
bW:
	aQ = (Y - 1023) & 65535
	ce = 52
	if 1076 <= uint32(Y) {
		goto cN
	}
	d0 = int64(uint64(al) >> (uint(base.I64_extend_i32_u(ce-aQ)) % 64))
cO:
	cf = base.I32_wrap_i64(d0)
	cg = 1
	ch = cg << (uint(aQ) % 32)
	if uint32(Y) < 1055 {
		goto cP
	}
	aR = cf
cQ:
	if al < 0 {
		goto cR
	}
	ci = aR
cS:
	cj = ci
	goto bX
cN:
	d0 = al << (uint(base.I64_extend_i32_u(aQ-ce)) % 64)
	goto cO
cP:
	aR = int32(int64(cf&(ch-cg)) + int64(ch))
	goto cQ
cR:
	ci = 0 - aR
	goto cS
bY:
	cm = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+5)) = uint16(cm)
	fE = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(fE)
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	*(*uint8)(unsafe.Add(a, uint32(q)+7)) = uint8(cm)
	goto A
bZ:
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto A
z:
	*(*int64)(unsafe.Add(a, uint32(q))) = 4294967296
	goto A
cT:
	cr = 0
	d1 = *(*int64)(unsafe.Add(a, uint32(w+40)))
	if d1&-4294967296 == -523986010112 {
		d = cr
		goto a
	}
	cs = base.I32_wrap_i64(d1)
	if cs == 0 {
		d = cr
		goto a
	}
	ct = 1
	base.AtomicStore32_16(m, cs+cb<<(uint(ct)%32), int32(0), cj)
	d = ct
	goto a
b0:
	fT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(cb) < uint32(fT) {
		goto cT
	}
	cp = 596
	goto b1
bE:
	aS = 8637704
	goto bF
bG:
	k = base.F64_convert_i32_s(base.I32_wrap_i64(am))
	goto m
bH:
	J = base.F64_reinterpret_i64(am)
cU:
	if base.F64_eq(J, float64(0)) != 0 {
		k = float64(0)
		goto m
	}
	if base.F64_eq(J, J) != 0 {
		goto cV
	}
	ex = float64(0)
cW:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(J)&9223372036854775807) {
		k = ex
		goto m
	}
	k = base.F64_add(base.F64_trunc(J), float64(0))
	goto m
K:
	m.StepsLeft = b - 1
	fU = Fn1672(m, l0, aS, c+24)
	a = m.M
	b = m.StepsLeft
	if fU == 0 {
		d = e
		goto a
	}
	hy = *(*float64)(unsafe.Add(a, uint32(c)+24))
	J = hy
	goto cU
cV:
	ex = J
	goto cW
bI:
	an = base.I64_reinterpret_f64(k)
	d4 = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(k)) | -541165879296
	goto bJ
bK:
	aU = (Z - 1023) & 65535
	cx = 52
	if 1076 <= uint32(Z) {
		goto cX
	}
	d5 = int64(uint64(an) >> (uint(base.I64_extend_i32_u(cx-aU)) % 64))
cY:
	cy = base.I32_wrap_i64(d5)
	cz = 1
	cA = cz << (uint(aU) % 32)
	if uint32(Z) < 1055 {
		goto cZ
	}
	aV = cy
c0:
	if an < 0 {
		goto c1
	}
	cB = aV
c2:
	cC = cB
	goto bL
cX:
	d5 = an << (uint(base.I64_extend_i32_u(aU-cx)) % 64)
	goto cY
cZ:
	aV = int32(int64(cy&(cA-cz)) + int64(cA))
	goto c0
c1:
	cB = 0 - aV
	goto c2
bM:
	cF = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+5)) = uint16(cF)
	fV = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(fV)
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	*(*uint8)(unsafe.Add(a, uint32(r)+7)) = uint8(cF)
	goto y
bN:
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	goto y
x:
	*(*int64)(unsafe.Add(a, uint32(r))) = 4294967296
	goto y
c3:
	cK = 0
	d6 = *(*int64)(unsafe.Add(a, uint32(x+40)))
	if d6&-4294967296 == -523986010112 {
		d = cK
		goto a
	}
	cL = base.I32_wrap_i64(d6)
	if cL == 0 {
		d = cK
		goto a
	}
	cM = 1
	base.AtomicStore32_16(m, cL+cu<<(uint(cM)%32), int32(0), cC)
	d = cM
	goto a
bO:
	ga = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(cu) < uint32(ga) {
		goto c3
	}
	cI = 596
	goto bP
bs:
	aW = 8637704
	goto bt
bu:
	l = base.F64_convert_i32_s(base.I32_wrap_i64(ao))
	goto l
bv:
	K = base.F64_reinterpret_i64(ao)
c4:
	if base.F64_eq(K, float64(0)) != 0 {
		l = float64(0)
		goto l
	}
	if base.F64_eq(K, K) != 0 {
		goto c5
	}
	ey = float64(0)
c6:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(K)&9223372036854775807) {
		l = ey
		goto l
	}
	l = base.F64_add(base.F64_trunc(K), float64(0))
	goto l
J:
	m.StepsLeft = b - 1
	gb = Fn1672(m, l0, aW, c+24)
	a = m.M
	b = m.StepsLeft
	if gb == 0 {
		d = e
		goto a
	}
	hz = *(*float64)(unsafe.Add(a, uint32(c)+24))
	K = hz
	goto c4
c5:
	ey = K
	goto c6
bw:
	ap = base.I64_reinterpret_f64(l)
	d9 = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(l)) | -541165879296
	goto bx
by:
	aY = (aa - 1023) & 65535
	cQ = 52
	if 1076 <= uint32(aa) {
		goto c7
	}
	ea = int64(uint64(ap) >> (uint(base.I64_extend_i32_u(cQ-aY)) % 64))
c8:
	cR = base.I32_wrap_i64(ea)
	cS = 1
	cT = cS << (uint(aY) % 32)
	if uint32(aa) < 1055 {
		goto c9
	}
	aZ = cR
da:
	if ap < 0 {
		goto db
	}
	cU = aZ
dc:
	cV = cU
	goto bz
c7:
	ea = ap << (uint(base.I64_extend_i32_u(aY-cQ)) % 64)
	goto c8
c9:
	aZ = int32(int64(cR&(cT-cS)) + int64(cT))
	goto da
db:
	cU = 0 - aZ
	goto dc
bA:
	cY = 0
	*(*uint16)(unsafe.Add(a, uint32(s)+5)) = uint16(cY)
	gc = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(gc)
	*(*int32)(unsafe.Add(a, uint32(s))) = cX
	*(*uint8)(unsafe.Add(a, uint32(s)+7)) = uint8(cY)
	goto w
bB:
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	goto w
v:
	*(*int64)(unsafe.Add(a, uint32(s))) = 4294967296
	goto w
dd:
	c3 = 0
	eb = *(*int64)(unsafe.Add(a, uint32(y+40)))
	if eb&-4294967296 == -523986010112 {
		d = c3
		goto a
	}
	c4 = base.I32_wrap_i64(eb)
	if c4 == 0 {
		d = c3
		goto a
	}
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c4+cN<<2))), uint32(cV))
	goto d
bC:
	gs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(cN) < uint32(gs) {
		goto dd
	}
	c1 = 596
	goto bD
bg:
	a0 = 8637704
	goto bh
bi:
	n = base.F64_convert_i32_s(base.I32_wrap_i64(aq))
	goto k
bj:
	L = base.F64_reinterpret_i64(aq)
de:
	if base.F64_eq(L, float64(0)) != 0 {
		n = float64(0)
		goto k
	}
	if base.F64_eq(L, L) != 0 {
		goto df
	}
	ez = float64(0)
dg:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(L)&9223372036854775807) {
		n = ez
		goto k
	}
	n = base.F64_add(base.F64_trunc(L), float64(0))
	goto k
I:
	m.StepsLeft = b - 1
	gt = Fn1672(m, l0, a0, c+24)
	a = m.M
	b = m.StepsLeft
	if gt == 0 {
		d = e
		goto a
	}
	hA = *(*float64)(unsafe.Add(a, uint32(c)+24))
	L = hA
	goto de
df:
	ez = L
	goto dg
bk:
	ar = base.I64_reinterpret_f64(n)
	ee = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(n)) | -541165879296
	goto bl
bm:
	a2 = (ab - 1023) & 65535
	c8 = 52
	if 1076 <= uint32(ab) {
		goto dh
	}
	ef = int64(uint64(ar) >> (uint(base.I64_extend_i32_u(c8-a2)) % 64))
di:
	c9 = base.I32_wrap_i64(ef)
	da = 1
	db = da << (uint(a2) % 32)
	if uint32(ab) < 1055 {
		goto dj
	}
	a3 = c9
dk:
	if ar < 0 {
		goto dl
	}
	dc = a3
dm:
	dd = dc
	goto bn
dh:
	ef = ar << (uint(base.I64_extend_i32_u(a2-c8)) % 64)
	goto di
dj:
	a3 = int32(int64(c9&(db-da)) + int64(db))
	goto dk
dl:
	dc = 0 - a3
	goto dm
bo:
	dg = 0
	*(*uint16)(unsafe.Add(a, uint32(t)+5)) = uint16(dg)
	gu = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(gu)
	*(*int32)(unsafe.Add(a, uint32(t))) = df
	*(*uint8)(unsafe.Add(a, uint32(t)+7)) = uint8(dg)
	goto u
bp:
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	goto u
t:
	*(*int64)(unsafe.Add(a, uint32(t))) = 4294967296
	goto u
dn:
	dl = 0
	eg = *(*int64)(unsafe.Add(a, uint32(z+40)))
	if eg&-4294967296 == -523986010112 {
		d = dl
		goto a
	}
	dm = base.I32_wrap_i64(eg)
	if dm == 0 {
		d = dl
		goto a
	}
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dm+c5<<2))), uint32(dd))
	goto d
bq:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(c5) < uint32(gJ) {
		goto dn
	}
	dj = 596
	goto br
aT:
	do = 8637704
	goto aU
aV:
	ej = 0
	goto a2
aW:
	a5 = P + 8
	goto aX
aY:
	hs = int64(*(*uint32)(unsafe.Add(a, uint32(a5)+4)))
	bd = hs<<32 | eh
	goto aZ
a0:
	ei = 0 - bd
	goto a1
bf:
	em = *(*int64)(unsafe.Add(a, uint32(f+40)))
	if em&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dy = base.I32_wrap_i64(em)
	if dy == 0 {
		d = e
		goto a
	}
	atomic.StoreUint64((*uint64)(unsafe.Add(a, uint32(dy+dn<<3))), uint64(ej))
	goto d
a3:
	dx = dp
	goto be
a4:
	dr = 1
	goto a5
a6:
	ad = 602
	goto j
bc:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	dw = 1
	goto bd
a8:
	du = 25494080
	goto a9
ba:
	dv = 25493792
	goto bb
aw:
	dA = 8637704
	goto ax
ay:
	ep = 0
	goto aF
az:
	a9 = R + 8
	goto aA
aB:
	ht = int64(*(*uint32)(unsafe.Add(a, uint32(a9)+4)))
	be = ht<<32 | en
	goto aC
aD:
	eo = 0 - be
	goto aE
aS:
	es = *(*int64)(unsafe.Add(a, uint32(g+40)))
	if es&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dK = base.I32_wrap_i64(es)
	if dK == 0 {
		d = e
		goto a
	}
	atomic.StoreUint64((*uint64)(unsafe.Add(a, uint32(dK+dz<<3))), uint64(ep))
	goto d
aG:
	dJ = dB
	goto aR
aH:
	dD = 1
	goto aI
aJ:
	af = 602
	goto i
aP:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	dI = 1
	goto aQ
aL:
	dG = 25494080
	goto aM
aN:
	dH = 25493792
	goto aO
}
func Fn2171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bV, b, n, bW, bX, bY, aN, bZ, b0, b1, y, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, aO, ca, g, cb, cc, cd, ce, cf, cg, ch, ci, aP, cj int32
	var aQ, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, l, r, cw int32
	var cx, cy, cz, Q, aR, aS, ao, cA, ap, aT, cB, aU, cC, aq, R, i int32
	var cD, j, d, cE, aV, e, s, k, aW, cF, z, A, B, C, S, cG int32
	var T, cH, U, cI, V, cJ, ar, as, at, au, cK, W, cL, cM, D, X int32
	var aX, cN, cO, cP, aY, cQ, aZ, cR, cS, Y, a0, a1, a2, a3, av, aw int32
	var cT, a4, Z, a5, E, F, aa, cU, ab, cV, ax, ay, cW, ac, cX, cY int32
	var G, ad, a6, cZ, c0, c1, a7, c2, a8, c3, c4, ae, a9, ba, bb, bc int32
	var az, aA, c5, bd, be, af, t, c6, bf, c7, c8, c9, bg, da, db, bh int32
	var dc, dd, de, bi, df, dg, bj, ag, ah, bk, u, dh, bl, di, bm, dj int32
	var h, v, H, o, bn, dk, I, J, K, L, bo, bp, bq, br, bs, bt int32
	var bu, bv, aB, aC, aD, aE, dl, dm, ai, bw, dn, do, dp, dq, dr, ds int32
	var dt, du, aj, bx, N, O, by, bz, bA, bB, aF, aG, dv, dw, ak, bC int32
	var dx, dy, dz, dA, dB, dC, dD, dE, bD, al, w, dF, bE, dG, dH, dI int32
	var bF, dJ, dK, bG, dL, dM, dN, bH, dO, dP, bI, am, an, bJ, bK, bL int32
	var P, dQ, bM, bN, dR, bO, dS, dT, dU, aH, dV, bP, x, dW, bQ, dX int32
	var f, dY, bR, bS, bT, dZ, d0, aI, aJ, aK, aL, d1, d2, d3 int32
	var bU, aM, d4, p, q int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = b0, b3, cE, cG, cH, cI, cJ, cL, cU, cV, cX, dj, d1
	bV = m.G0
	b = bV - 144
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if n != 0 {
		goto aa
	}
ab:
	if l1 == 0 {
		goto ac
	}
	aO = l2 + 16
	bU = *(*int64)(unsafe.Add(a, uint32(aO)))
	if bU&-4294967296 == -489626271744 {
		goto ad
	}
	ca = m.G0
	g = ca - 16
	m.G0 = g
	aM = *(*int64)(unsafe.Add(a, uint32(aO)))
	if aM&-4294967296 == -498216206336 {
		goto ae
	}
	p = aM
af:
	q = p & -4294967296
	if q != -541165879296 {
		goto ag
	}
	m.StepsLeft = c - 1
	cf = Fn1778(m, l0, base.I32_wrap_i64(p), 0)
	a = m.M
	c = m.StepsLeft
	l = cf
b:
	m.G0 = g + 16
	r = l
ah:
	if r == 0 {
		goto ai
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if cx&16 != 0 {
		goto aj
	}
	m.StepsLeft = c - 1
	cz = Fn5955(m, r, l0)
	a = m.M
	c = m.StepsLeft
	Q = cz
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	aR = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	if Q != 0 {
		ao = Q
		goto t
	}
	aI = 0
	aJ = aS
	aK = aR
u:
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ
	aL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aL != 0 {
		goto al
	}
am:
	m.G0 = b + 144
	m.StepsLeft = c
	return aI
aa:
	bW = 8509084
	bX = 0
	bY = b + 140
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bZ) <= uint32(aN) {
		goto an
	}
ao:
	b0 = 4
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+4))))
	y = b1 + aN*40
	b2 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(bW))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y)+4)), uint32(bX))
	b3 = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y)+8)), uint32(bY))
	b4 = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y)+32)), uint32(b4))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y)+24)), uint32(b2))
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	b6 = b5 + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+8)), uint32(b6))
	goto ab
an:
	m.StepsLeft = c - 1
	Fn5250(m, n)
	a = m.M
	c = m.StepsLeft
	goto ao
t:
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25954168
	cA = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(cA)
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 343597383688
	ap = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 | 1
	aT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aT&1024 == 0 {
		goto ap
	}
	aq = aT
	R = ao
aq:
	i = b + 16
	cD = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if aq&64 != 0 {
		goto ar
	}
	j = cD
as:
	d = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aq&1024 != 0 {
		goto at
	}
	if d == 0 {
		goto j
	}
	bm = 0
	dj = base.B2i32(d == 1073741823)
	h = bm
	v = bm
au:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	H = h << 1
	o = j + H
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if bn != 37 {
		goto v
	}
	if uint32(d) < uint32(h+6) {
		goto w
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(o+2))))
	if dk != 117 {
		goto w
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(o)+10)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(o)+8)))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	bo = L - 48
	bp = bo & 65535
	if uint32(bp) < 10 {
		goto x
	}
	switch L - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto x
	default:
	}
k:
	if v&1 != 0 {
		goto y
	}
	am = h
	an = 0
l:
	bJ = am + 1
	if uint32(bJ) < uint32(d) {
		h = bJ
		v = an
		goto au
	}
j:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if bK != bL {
		goto av
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bP = dV
aw:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(bP) | -489626271744
	f = 1
a:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	switch dY - 1 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
m:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aI = f
	aJ = d0
	aK = dZ
	goto u
ac:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[4])))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+2112))
	Q = b9
	goto ak
ad:
	r = base.I32_wrap_i64(bU)
	goto ah
az:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[4])))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+1300))
	l = cv
	goto b
aA:
	cr = *(*int32)(unsafe.Add(a, uint32(g)))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	l = 0
	goto b
ae:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 52
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cb
	m.StepsLeft = c - 1
	cc = Fn6869(m, l0, 3, g+8)
	a = m.M
	c = m.StepsLeft
	if cc == 0 {
		goto aA
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	p = d4
	goto af
aB:
	if uint64(p) <= 18446743528248705023 {
		goto aC
	}
	if q <= -493921239041 {
		goto aD
	}
	if q != -493921239040 {
		goto aE
	}
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(p)
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 32
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ck
	m.StepsLeft = c - 1
	cl = Fn5390(m, l0, g+8, 10)
	a = m.M
	c = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	l = cl
	goto b
ag:
	if q != -489626271744 {
		goto aB
	}
	l = base.I32_wrap_i64(p)
	goto b
aC:
	m.StepsLeft = c - 1
	cg = Fn1790(m, l0, base.F64_reinterpret_i64(p), 10)
	a = m.M
	c = m.StepsLeft
	l = cg
	goto b
z:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[4])))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+2112))
	l = cq
	goto b
aD:
	if q == -532575944704 {
		goto az
	}
	if q != -515396075520 {
		goto z
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[4])))
	if base.I32_wrap_i64(p) != 0 {
		goto aF
	}
	aP = 544
aG:
	cj = *(*int32)(unsafe.Add(a, uint32(ci+aP)))
	l = cj
	goto b
aF:
	aP = 1876
	goto aG
aE:
	if q != -485331304448 {
		goto z
	}
	aQ = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, aQ)
	a = m.M
	c = m.StepsLeft
	l = aQ
	goto b
ai:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 128
	aI = 0
	aJ = cw
	aK = l0 + 24
	goto u
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l0 + 24
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy
	ao = r
	goto t
ap:
	m.StepsLeft = c - 1
	cB = Fn5134(m, b+12)
	a = m.M
	c = m.StepsLeft
	if cB != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(b)+136))
		cC = *(*int32)(unsafe.Add(a, uint32(aU)))
		aq = cC
		R = aU
		goto aq
	}
	f = 0
	goto a
ar:
	j = R + 8
	goto as
A:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x != 0 {
		goto aH
	}
aI:
	f = 0
	goto a
aJ:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if d == 0 {
		goto j
	}
	cE = base.B2i32(1073741822 < uint32(d))
	aV = 0
	e = aV
	s = aV
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k = e + j
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aW != 37 {
		goto B
	}
	if uint32(d) < uint32(e+6) {
		goto C
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if cF != 117 {
		goto C
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	S = C - 48
	cG = base.B2i32(uint32(S&255) < 10)
	if uint32(S&255) < 10 {
		goto D
	}
	switch C - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto D
	default:
	}
n:
	if s&1 != 0 {
		goto E
	}
	ag = e
	ah = 0
o:
	bk = ag + 1
	if uint32(bk) < uint32(d) {
		e = bk
		s = ah
		goto aL
	}
	goto j
aM:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u != 0 {
		goto aN
	}
aO:
	f = 0
	goto a
e:
	goto aM
f:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c6 != 1 {
		goto F
	}
	if uint32(t&65535) <= 255 {
		goto aP
	}
	m.StepsLeft = c - 1
	db = Fn5134(m, b+12)
	a = m.M
	c = m.StepsLeft
	if db != 0 {
		goto F
	}
	f = 0
	goto a
E:
	af = e
	t = 37
	goto f
B:
	if s&1 != 0 {
		af = e
		t = aW
		goto f
	}
	ag = e
	ah = 0
	goto o
C:
	if uint32(d) < uint32(e+3) {
		goto B
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	aa = F - 48
	cU = base.B2i32(uint32(aa&255) < 10)
	if uint32(aa&255) < 10 {
		goto G
	}
	switch F - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto G
	default:
	}
aQ:
	if s&1 != 0 {
		goto E
	}
	ag = e
	ah = 0
	goto o
p:
	if s&1 != 0 {
		goto c
	}
	if 1073741822 < uint32(d) {
		goto e
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	W = d + cK
	cL = base.B2i32(uint32(W) < uint32(d))
	if uint32(W) < uint32(d) {
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(cM) < uint32(d) {
		goto aR
	}
aS:
	if uint32(W) < uint32(d) {
		goto aT
	}
	D = W
aU:
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cN == 1 {
		goto aV
	}
	if uint32(D) <= uint32(aX) {
		Y = X
		goto H
	}
	m.StepsLeft = c - 1
	cP = Fn1106(m, i, D-X)
	a = m.M
	c = m.StepsLeft
	if cP != 0 {
		goto I
	}
	f = 0
	goto a
aW:
	au = z - 87
	goto p
D:
	T = B - 48
	cH = base.B2i32(uint32(T&255) < 10)
	if uint32(T&255) < 10 {
		goto aX
	}
	switch B - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto n
	}
aX:
	U = A - 48
	cI = base.B2i32(uint32(U&255) < 10)
	if uint32(U&255) < 10 {
		goto aY
	}
	switch A - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto n
	}
aY:
	V = z - 48
	cJ = base.B2i32(uint32(V&255) < 10)
	if uint32(V&255) < 10 {
		goto aZ
	}
	switch z - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto n
	}
aZ:
	if uint32(S&255) < 10 {
		ar = S
		goto J
	}
	if uint32((C-65)&255) <= 25 {
		goto a0
	}
	ar = C - 87
J:
	if uint32(T&255) < 10 {
		as = T
		goto K
	}
	if uint32((B-65)&255) <= 25 {
		goto a1
	}
	as = B - 87
K:
	if uint32(U&255) < 10 {
		at = U
		goto L
	}
	if uint32((A-65)&255) <= 25 {
		goto a2
	}
	at = A - 87
L:
	if uint32(V&255) < 10 {
		au = V
		goto p
	}
	if 25 < uint32((z-65)&255) {
		goto aW
	}
	au = z - 55
	goto p
a0:
	ar = C - 55
	goto J
a1:
	as = B - 55
	goto K
a2:
	at = A - 55
	goto L
c:
	Z = 255
	a5 = 4
	af = e + 5
	t = au&Z + (as&Z<<(uint(a5)%32)+ar&Z<<8+at&Z)<<(uint(a5)%32)
	goto f
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	goto aS
aT:
	D = 0
	goto aU
H:
	a0 = e + Y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	if uint32(a0) < uint32(Y) {
		goto aK
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a1 != 0 {
		goto a3
	}
	a2 = 2
a4:
	a3 = Y<<1 + a2
	if uint32(e) <= 15 {
		goto a5
	}
	m.StepsLeft = c - 1
	Fn316(m, j, e, a3, e)
	a = m.M
	c = m.StepsLeft
	goto c
M:
	if e != 0 {
		goto a6
	}
a7:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cS + e
	goto c
I:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cQ != 1 {
		Y = aY
		goto H
	}
	aZ = aY
	goto M
aV:
	if uint32(D) <= uint32(aX) {
		aZ = X
		goto M
	}
	m.StepsLeft = c - 1
	cO = Fn1105(m, i, D-X)
	a = m.M
	c = m.StepsLeft
	if cO != 0 {
		goto I
	}
	f = 0
	goto a
a6:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, cR+aZ, j, e)
	goto a7
a3:
	a2 = a1
	goto a4
a5:
	if e == 0 {
		goto c
	}
	av = a3
	aw = j
a8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(cT)
	a4 = aw + 1
	if uint32(a4) < uint32(k) {
		av = av + 2
		aw = a4
		goto a8
	}
	goto c
q:
	if s&1 != 0 {
		goto d
	}
	if 1073741822 < uint32(d) {
		goto e
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	ac = d + cW
	cX = base.B2i32(uint32(ac) < uint32(d))
	if uint32(ac) < uint32(d) {
		goto e
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(cY) < uint32(d) {
		goto a9
	}
ba:
	if uint32(ac) < uint32(d) {
		goto bb
	}
	G = ac
bc:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cZ == 1 {
		goto bd
	}
	if uint32(G) <= uint32(a6) {
		ae = ad
		goto N
	}
	m.StepsLeft = c - 1
	c1 = Fn1106(m, i, G-ad)
	a = m.M
	c = m.StepsLeft
	if c1 != 0 {
		goto O
	}
	f = 0
	goto a
be:
	ay = E - 87
	goto q
G:
	ab = E - 48
	cV = base.B2i32(uint32(ab&255) < 10)
	if uint32(ab&255) < 10 {
		goto bf
	}
	switch E - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto aQ
	}
bf:
	if uint32(aa&255) < 10 {
		ax = aa
		goto P
	}
	if uint32((F-65)&255) <= 25 {
		goto bg
	}
	ax = F - 87
P:
	if uint32(ab&255) < 10 {
		ay = ab
		goto q
	}
	if 25 < uint32((E-65)&255) {
		goto be
	}
	ay = E - 55
	goto q
bg:
	ax = F - 55
	goto P
d:
	be = 255
	af = e + 2
	t = ay&be + ax&be<<4
	goto f
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	goto ba
bb:
	G = 0
	goto bc
N:
	a9 = e + ae
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a9
	if uint32(a9) < uint32(ae) {
		goto aJ
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ba != 0 {
		goto bh
	}
	bb = 2
bi:
	bc = ae<<1 + bb
	if uint32(e) <= 15 {
		goto bj
	}
	m.StepsLeft = c - 1
	Fn316(m, j, e, bc, e)
	a = m.M
	c = m.StepsLeft
	goto d
Q:
	if e != 0 {
		goto bk
	}
bl:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c4 + e
	goto d
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c2 != 1 {
		ae = a7
		goto N
	}
	a8 = a7
	goto Q
bd:
	if uint32(G) <= uint32(a6) {
		a8 = ad
		goto Q
	}
	m.StepsLeft = c - 1
	c0 = Fn1105(m, i, G-ad)
	a = m.M
	c = m.StepsLeft
	if c0 != 0 {
		goto O
	}
	f = 0
	goto a
bk:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, c3+a8, j, e)
	goto bl
bh:
	bb = ba
	goto bi
bj:
	if e == 0 {
		goto d
	}
	az = bc
	aA = j
bm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(c5)
	bd = aA + 1
	if uint32(bd) < uint32(k) {
		az = az + 2
		aA = bd
		goto bm
	}
	goto d
R:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dg + bj
	ag = af
	ah = bj
	goto o
F:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bh == dc {
		goto bn
	}
	bi = bh
bo:
	df = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*uint16)(unsafe.Add(a, uint32(df+bi<<1))) = uint16(t)
	goto R
aP:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bf == c7 {
		goto bp
	}
	bg = bf
bq:
	da = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*uint8)(unsafe.Add(a, uint32(bg+da))) = uint8(t)
	goto R
bp:
	m.StepsLeft = c - 1
	c8 = Fn1105(m, i, 1)
	a = m.M
	c = m.StepsLeft
	if c8 != 0 {
		c9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
		bg = c9
		goto bq
	}
	f = 0
	goto a
bn:
	m.StepsLeft = c - 1
	dd = Fn1106(m, i, 1)
	a = m.M
	c = m.StepsLeft
	if dd != 0 {
		de = *(*int32)(unsafe.Add(a, uint32(b)+28))
		bi = de
		goto bo
	}
	f = 0
	goto a
aN:
	dh = *(*int32)(unsafe.Add(a, uint32(u)+160))
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(u)+160)) = dh + bl
	m.StepsLeft = c - 1
	Fn1069(m, u, 129, 0)
	a = m.M
	c = m.StepsLeft
	di = *(*int32)(unsafe.Add(a, uint32(u)+160))
	*(*int32)(unsafe.Add(a, uint32(u)+160)) = di - bl
	goto aO
g:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dF != 1 {
		goto S
	}
	if uint32(w&65535) <= 255 {
		goto br
	}
	m.StepsLeft = c - 1
	dK = Fn5134(m, b+12)
	a = m.M
	c = m.StepsLeft
	if dK != 0 {
		goto S
	}
	f = 0
	goto a
y:
	al = h
	w = 37
	goto g
v:
	if v&1 != 0 {
		al = h
		w = bn
		goto g
	}
	am = h
	an = 0
	goto l
w:
	if uint32(d) < uint32(h+3) {
		goto v
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(o+4))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	by = O - 48
	bz = by & 65535
	if uint32(bz) < 10 {
		goto T
	}
	switch O - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto T
	default:
	}
bs:
	if v&1 != 0 {
		goto y
	}
	am = h
	an = 0
	goto l
r:
	if v&1 == 0 {
		goto bt
	}
bu:
	aj = 255
	bx = 4
	al = h + 5
	w = aE&aj + (aC&aj<<(uint(bx)%32)+aB&aj<<8+aD&aj)<<(uint(bx)%32)
	goto g
bv:
	aE = I - 87
	goto r
x:
	bq = K - 48
	br = bq & 65535
	if uint32(br) < 10 {
		goto bw
	}
	switch K - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto k
	}
bw:
	bs = J - 48
	bt = bs & 65535
	if uint32(bt) < 10 {
		goto bx
	}
	switch J - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto k
	}
bx:
	bu = I - 48
	bv = bu & 65535
	if uint32(bv) < 10 {
		goto by
	}
	switch I - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto k
	}
by:
	if uint32(bp) <= 9 {
		aB = bo
		goto U
	}
	if uint32((L-65)&65535) <= 25 {
		goto bz
	}
	aB = L - 87
U:
	if uint32(br) <= 9 {
		aC = bq
		goto V
	}
	if uint32((K-65)&65535) <= 25 {
		goto bA
	}
	aC = K - 87
V:
	if uint32(bt) <= 9 {
		aD = bs
		goto W
	}
	if uint32((J-65)&65535) <= 25 {
		goto bB
	}
	aD = J - 87
W:
	if uint32(bv) <= 9 {
		aE = bu
		goto r
	}
	if 25 < uint32((I-65)&65535) {
		goto bv
	}
	aE = I - 55
	goto r
bz:
	aB = L - 55
	goto U
bA:
	aC = K - 55
	goto V
bB:
	aD = J - 55
	goto W
bt:
	if d == 1073741823 {
		goto A
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(dl) < uint32(d) {
		goto bC
	}
bD:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	ai = d + dm
	bw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dn == 1 {
		goto bE
	}
	if uint32(ai) <= uint32(bw) {
		goto h
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	dr = Fn1106(m, i, ai-dq)
	a = m.M
	c = m.StepsLeft
	if dr != 0 {
		goto h
	}
	f = 0
	goto a
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	goto bD
h:
	if H != 0 {
		goto bF
	}
bG:
	du = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = du + h
	goto bu
bE:
	if uint32(ai) <= uint32(bw) {
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	dp = Fn1105(m, i, ai-do)
	a = m.M
	c = m.StepsLeft
	if dp != 0 {
		goto h
	}
	f = 0
	goto a
bF:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, ds+dt<<1, j, H)
	goto bG
s:
	if v&1 == 0 {
		goto bH
	}
bI:
	bD = 255
	al = h + 2
	w = aG&bD + aF&bD<<4
	goto g
bJ:
	aG = N - 87
	goto s
T:
	bA = N - 48
	bB = bA & 65535
	if uint32(bB) < 10 {
		goto bK
	}
	switch N - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto bs
	}
bK:
	if uint32(bz) <= 9 {
		aF = by
		goto X
	}
	if uint32((O-65)&65535) <= 25 {
		goto bL
	}
	aF = O - 87
X:
	if uint32(bB) <= 9 {
		aG = bA
		goto s
	}
	if 25 < uint32((N-65)&65535) {
		goto bJ
	}
	aG = N - 55
	goto s
bL:
	aF = O - 55
	goto X
bH:
	if d == 1073741823 {
		goto A
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(dv) < uint32(d) {
		goto bM
	}
bN:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	ak = d + dw
	bC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dx == 1 {
		goto bO
	}
	if uint32(ak) <= uint32(bC) {
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	dB = Fn1106(m, i, ak-dA)
	a = m.M
	c = m.StepsLeft
	if dB != 0 {
		goto i
	}
	f = 0
	goto a
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	goto bN
i:
	if H != 0 {
		goto bP
	}
bQ:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dE + h
	goto bI
bO:
	if uint32(ak) <= uint32(bC) {
		goto i
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	dz = Fn1105(m, i, ak-dy)
	a = m.M
	c = m.StepsLeft
	if dz != 0 {
		goto i
	}
	f = 0
	goto a
bP:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, dC+dD<<1, j, H)
	goto bQ
Y:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dP + bI
	am = al
	an = bI
	goto l
S:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bG == dL {
		goto bR
	}
	bH = bG
bS:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*uint16)(unsafe.Add(a, uint32(dO+bH<<1))) = uint16(w)
	goto Y
br:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bE == dG {
		goto bT
	}
	bF = bE
bU:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*uint8)(unsafe.Add(a, uint32(bF+dJ))) = uint8(w)
	goto Y
bT:
	m.StepsLeft = c - 1
	dH = Fn1105(m, i, 1)
	a = m.M
	c = m.StepsLeft
	if dH != 0 {
		dI = *(*int32)(unsafe.Add(a, uint32(b)+28))
		bF = dI
		goto bU
	}
	f = 0
	goto a
bR:
	m.StepsLeft = c - 1
	dM = Fn1106(m, i, 1)
	a = m.M
	c = m.StepsLeft
	if dM != 0 {
		dN = *(*int32)(unsafe.Add(a, uint32(b)+28))
		bH = dN
		goto bS
	}
	f = 0
	goto a
av:
	if 1073741823 <= uint32(bK-bL) {
		goto bV
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dS == 1 {
		goto bW
	}
	m.StepsLeft = c - 1
	dU = Fn5138(m, b+12, bO, 0)
	a = m.M
	c = m.StepsLeft
	aH = dU
bX:
	if aH != 0 {
		bP = aH
		goto aw
	}
	f = 0
	goto a
bV:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(P)+160))
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(P)+160)) = dQ + bM
	bN = 0
	m.StepsLeft = c - 1
	Fn11038(m, P, 129, bN, bM)
	a = m.M
	c = m.StepsLeft
	dR = *(*int32)(unsafe.Add(a, uint32(P)+160))
	*(*int32)(unsafe.Add(a, uint32(P)+160)) = dR - 1
	f = bN
	goto a
bW:
	m.StepsLeft = c - 1
	dT = Fn5137(m, b+12, bO, 0)
	a = m.M
	c = m.StepsLeft
	aH = dT
	goto bX
aH:
	dW = *(*int32)(unsafe.Add(a, uint32(x)+160))
	bQ = 1
	*(*int32)(unsafe.Add(a, uint32(x)+160)) = dW + bQ
	m.StepsLeft = c - 1
	Fn1069(m, x, 129, 0)
	a = m.M
	c = m.StepsLeft
	dX = *(*int32)(unsafe.Add(a, uint32(x)+160))
	*(*int32)(unsafe.Add(a, uint32(x)+160)) = dX - bQ
	goto aI
Z:
	m.StepsLeft = c - 1
	Fn1062(m, bT)
	a = m.M
	c = m.StepsLeft
	goto m
ay:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bS == ap {
		goto m
	}
	bT = bS
	goto Z
ax:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bR != ap {
		bT = bR
		goto Z
	}
	goto m
al:
	d1 = 8
	d2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL)+8))))
	d3 = d2 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aL)+8)), uint32(d3))
	goto am
}
func Fn3053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, fG, d, a1, U, P, V, ce, fH, fI, fJ, fK, fL, W, X, cf int32
	var ao, ap, fM, fN, aq, cg, a2, a3, a4, fO, fP, fQ, fR, s, fS, ch int32
	var K, a5, ae, Y, fT, fU, af, ci, cj, ar, ck, a6, a7, cl, cm, cn int32
	var co, fV, cp, cq, cr, cs, a8, a9, ba, ct, fW, cu, cv, cw, as, cx int32
	var fX, cy, cz, cA, cB, cC, bb, cD, fY, cE, fZ, cF, f0, cG, f1, f2 int32
	var at, f3, k, au, cH, f4, f5, f6, f7, f8, cI, bc, f9, ga, gb, gc int32
	var bd, gd, ge, av, aw, be, cJ, y, gf, gg, cK, gh, cL, gi, ax, gj int32
	var gk, gl, G, cM, Z, gm, gn, gp, gq, cN, gr, cO, gs, gt, gu, gv int32
	var gw, gx, cP, cQ, cR, cS, Q, gy, gz, gA, gB, gC, gD, gE, ay, cT int32
	var az, cU, gF, cV, cW, cX, gG, gH, gI, cY, gJ, i, gK, gL, gM, gN int32
	var gO, gP, gQ, cZ, gR, z, bf, c0, gS, gT, gU, gV, gW, c1, gX, gY int32
	var gZ, bg, g0, aA, g1, t, R, bh, ag, aa, g2, g3, ah, c2, c3, aB int32
	var c4, bi, bj, c5, c6, c7, c8, g4, c9, da, db, dc, bk, bl, bm, dd int32
	var g5, de, df, dg, aC, dh, g6, di, dj, dk, dl, dm, bn, dn, g7, do int32
	var g8, dp, g9, dq, ha, hb, hc, bo, dr, hd, he, hf, hg, hh, ds, hi int32
	var hj, hk, bp, hl, bq, hm, c, br, aD, hn, u, dt, ho, hp, hq, du int32
	var bs, dv, dw, hr, dx, hs, ht, A, dy, dz, hu, dA, bt, aE, l, dB int32
	var hv, dC, hw, bu, g, bv, hx, bw, hy, hz, hA, hB, hC, aF, hD, hE int32
	var hF, hG, hH, aG, hI, dD, aH, hJ, B, dE, dF, hK, hL, hM, bx, dG int32
	var hN, hO, hP, hQ, hR, dH, hS, hT, hU, by, hV, L, ai, S, ab, hW int32
	var hX, aj, dI, dJ, aI, dK, bz, bA, dL, dM, dN, dO, hY, dP, dQ, dR int32
	var dS, bB, bC, bD, dT, hZ, dU, dV, dW, aJ, dX, h0, dY, dZ, d0, d1 int32
	var d2, bE, d3, h1, d4, h2, d5, h3, h4, aK, I, h5, ak, ac, h6, h7 int32
	var al, d6, d7, aL, d8, bF, bG, d9, ea, eb, ec, h8, ed, ee, ef, eg int32
	var bH, bI, bJ, eh, h9, ei, ej, ek, aM, el, ia, em, en, eo, ep, eq int32
	var bK, er, ib, es, ic, et, id, ie, aN, ig, ih, f, ii, aO, eu, ij int32
	var ik, il, im, in, ev, io, ip, iq, ir, ew, is, it, ex, iu, iv, bL int32
	var iw, bM, ix, n, ey, bN, iy, bO, iz, iA, iB, aP, ez, iC, iD, iE int32
	var iF, iG, eA, iH, iI, iJ, iK, eB, iL, iM, eC, iN, iO, bP, iP, bQ int32
	var iQ, o, iR, aQ, eD, iS, iT, iU, iV, iW, eE, iX, iY, iZ, i0, eF int32
	var i1, i2, eG, i3, i4, bR, i5, bS, p, i6, aR, eH, i7, i8, i9, ja int32
	var jb, eI, jc, jd, je, jf, eJ, jg, jh, eK, ji, jj, bT, jk, bU, q int32
	var jl, aS, eL, jm, jn, jo, jp, jq, eM, jr, js, jt, ju, eN, jv, jw int32
	var eO, jx, jy, bV, jz, bW, jA, jB, jC, jD, jE, jF, h, eP, C, eQ int32
	var aT, jG, jH, jI, eR, eS, eT, eU, eV, eW, eX, eY, jJ, aU, jK, v int32
	var aV, eZ, jL, jM, jN, jO, jP, jQ, e0, jR, jS, jT, bX, jU, jV, jW int32
	var e1, bY, H, jX, e2, e3, e4, e5, e6, am, jY, jZ, J, e7, j0, j1 int32
	var j2, e, j3, ad, bZ, e8, j4, j5, j6, e9, j7, j8, j9, b0, ka, b1 int32
	var fa, kb, kc, kd, fb, ke, kf, kg, b2, kh, ki, fc, aW, fd, kj, kk int32
	var kl, fe, km, kn, ko, b3, kp, kq, ff, fg, b4, kr, ks, N, D, b5 int32
	var fh, kt, ku, kv, kw, kx, fi, ky, kz, kA, b6, kB, w, aX, fj, kC int32
	var kD, kE, kF, kG, kH, fk, kI, kJ, kK, b7, kL, kM, kN, fl, an, kO int32
	var kP, fm, T, fn, kQ, kR, kS, kT, kU, E, b8, fo, kV, kW, kX, kY int32
	var kZ, fp, k0, k1, k2, b9, k3, aY, x, aZ, fq, k4, k5, k6, k7, k8 int32
	var k9, fr, la, lb, lc, ca, ld, le, lf, fs, ft, lg, lh, li, lj, F int32
	var cb, fu, lk, ll, lm, ln, lo, fv, lp, lq, lr, cc, cd, ls, a0, fw int32
	var j int32
	var lt, lu, lv, lw, lx, ly, lz, fx, r, fy, fz, fA, fB, fC, lA, lB int64
	var lC, lD, fD, lE, lF, lG, lH, fE, lI, lJ, fF int64
	_, _, _, _, _ = io, iH, iX, jc, jr
	O = 0
	fG = m.G0
	d = fG - 144
	m.G0 = d
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if a1 == O {
		a2 = O
		a3 = O
		goto t
	}
	if l3 != 2 {
		goto Z
	}
	ao = a1
	ap = O
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	switch fM - 1103 {
	case 0:
		goto u
	case 1:
		goto ab
	default:
		aq = ap
	}
v:
	cg = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if cg != 0 {
		ao = cg
		ap = aq
		goto aa
	}
	a2 = O
	a3 = aq
t:
	a4 = a2 + a3
	if 1073741823 < uint32(a4) {
		goto ac
	}
	if a4 == 0 {
		goto ad
	}
	fQ = base.B2i32(l3 == 2)
	fR = m.G0
	s = fR - 16
	m.G0 = s
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+232)))
	if fS == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	U = O
	P = a1
	V = O
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if ce == 1104 {
		goto ag
	}
	if ce&65533 != 1100 {
		W = U
		X = V
		goto j
	}
	fI = *(*int32)(unsafe.Add(a, uint32(P)+16))
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(fI))))
	if fJ != 1032 {
		W = U
		X = V
		goto j
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(P)+24)))
	if fK != 0 {
		W = U
		X = V
		goto j
	}
	fL = *(*int32)(unsafe.Add(a, uint32(P)+28))
	W = U + base.B2i32(fL != 0)
	X = V
j:
	cf = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if cf != 0 {
		U = W
		P = cf
		V = X
		goto af
	}
	a2 = W
	a3 = X
	goto t
ag:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(P)+24)))
	W = U
	X = V + (fH ^ 1)
	goto j
u:
	aq = ap + 1
	goto v
ab:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+24)))
	if fN != 1 {
		aq = ap
		goto v
	}
	goto u
b:
	m.G0 = d + 144
	m.StepsLeft = b
	return j
ac:
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fP = 1
	*(*uint8)(unsafe.Add(a, uint32(fO)+74)) = uint8(fP)
	j = 0
	goto b
ad:
	j = 1
	goto b
ah:
	if av == 0 {
		goto ai
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if fQ == 0 {
		goto aj
	}
	if aw == 0 {
		goto k
	}
	an = aw
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	switch kO - 1103 {
	case 0:
		fm = 16
		goto w
	case 1:
		goto al
	default:
	}
x:
	fs = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if fs != 0 {
		an = fs
		goto ak
	}
k:
	ft = 0
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+232)))
	if lg != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+220)) = ch
	*(*uint8)(unsafe.Add(a, uint32(l1)+212)) = uint8(ch)
	*(*int32)(unsafe.Add(a, uint32(l1)+208)) = 8
	if l3 == 2 {
		goto an
	}
	K = 536871016
ao:
	*(*int32)(unsafe.Add(a, uint32(l1)+216)) = K
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+204)) = a5
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+420))
	Y = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+392)))
	if fT != 0 {
		goto ap
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cw == 0 {
		goto e
	}
	as = Y + 8
	cx = cw << 4
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = *(*int32)(unsafe.Add(a, uint32(as)))
	if fX == K {
		cC = as
		bb = 0
		goto y
	}
	cy = 16
	cz = cx - cy
	if cz != 0 {
		as = as + cy
		cx = cz
		goto aq
	}
e:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+24)))
	cF = 0
	if base.B2i32(fZ == cF)|base.B2i32(K == 536871015) == cF {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
z:
	cG = l1 + 224
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if f1 != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn3088(m, cG, ae, a5, K)
	a = m.M
	b = m.StepsLeft
at:
	f2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+232)) = uint8(f2)
	at = 0
	m.StepsLeft = b - 1
	f3 = Fn3142(m, l1+204)
	a = m.M
	b = m.StepsLeft
	if f3 == at {
		av = at
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cH = au + 5
	if cH < 0 {
		goto au
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if uint32(f6-au) <= 4 {
		goto av
	}
	cI = cH
aw:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cI
	bc = 1
	f9 = *(*int32)(unsafe.Add(a, uint32(k)+300))
	*(*int32)(unsafe.Add(a, uint32(k)+300)) = f9 + bc
	ga = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gb = 106
	*(*uint8)(unsafe.Add(a, uint32(ga+au))) = uint8(gb)
	gc = *(*int32)(unsafe.Add(a, uint32(k)+184))
	bd = gc + bc
	*(*int32)(unsafe.Add(a, uint32(k)+184)) = bd
	gd = *(*int32)(unsafe.Add(a, uint32(k)+180))
	if uint32(gd) < uint32(bd) {
		goto ax
	}
ay:
	ge = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(ge+au)+1)) = a4
	*(*int32)(unsafe.Add(a, uint32(l1)+236)) = 0
	av = bc
m:
	m.G0 = s + 16
	goto ah
an:
	K = 536871020
	goto ao
y:
	cD = 0
	*(*uint16)(unsafe.Add(a, uint32(s)+9)) = uint16(cD)
	fY = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(fY)
	*(*uint8)(unsafe.Add(a, uint32(s)+11)) = uint8(cD)
	if bb != 0 {
		goto az
	}
	cE = cC
aA:
	lt = *(*int64)(unsafe.Add(a, uint32(cE)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = lt
	goto z
A:
	if uint32(cA) < 2 {
		goto e
	}
	cC = 0
	bb = cB
	goto y
ap:
	fU = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if fU == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ci = -2
	cj = K * -1640531527
	if uint32(cj) <= 1 {
		goto aB
	}
	ar = cj & ci
aC:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	a6 = int32(uint32(ar) >> (uint(ck) % 32))
	a7 = *(*int32)(unsafe.Add(a, uint32(af+a6<<2)))
	if a7 == 0 {
		goto e
	}
	cl = 32 - ck
	if af != 0 {
		goto aD
	}
	cm = 0
aE:
	cn = af + cm<<2
	if ar == a7&-2 {
		goto aF
	}
aG:
	cp = -1
	cq = int32(int64(cp<<(uint(cl)%32)) ^ int64(cp))
	cr = cq & (a6 + 1)
	cs = *(*int32)(unsafe.Add(a, uint32(af+cr<<2)))
	if cs == 0 {
		goto e
	}
	a8 = 2
	a9 = cr
	ba = cs
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == ba&-2 {
		goto aI
	}
aJ:
	cu = (a8 + a9) & cq
	cv = *(*int32)(unsafe.Add(a, uint32(af+cu<<2)))
	if cv != 0 {
		a8 = a8 + 1
		a9 = cu
		ba = cv
		goto aH
	}
	goto e
aB:
	ar = ci
	goto aC
aD:
	cm = int32(1) << (uint(cl) % 32)
	goto aE
aF:
	co = cn + a6<<4
	fV = *(*int32)(unsafe.Add(a, uint32(co)))
	if K == fV {
		cA = a7
		cB = co
		goto A
	}
	goto aG
aI:
	ct = cn + a9<<4
	fW = *(*int32)(unsafe.Add(a, uint32(ct)))
	if K == fW {
		cA = ba
		cB = ct
		goto A
	}
	goto aJ
az:
	cE = bb
	goto aA
ar:
	f0 = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = f0
	lu = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	*(*int64)(unsafe.Add(a, uint32(s))) = lu
	goto z
as:
	lv = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(cG))) = lv
	goto at
au:
	f4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f5 = 1
	*(*uint8)(unsafe.Add(a, uint32(f4)+74)) = uint8(f5)
	av = at
	goto m
av:
	m.StepsLeft = b - 1
	f7 = Fn11124(m, k+12, 5, 128)
	a = m.M
	b = m.StepsLeft
	if f7 == 0 {
		av = at
		goto m
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cI = f8 + 5
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(k)+180)) = bd
	goto ay
ai:
	j = 0
	goto b
aj:
	if aw == 0 {
		goto k
	}
	be = d + 24
	cJ = d + 108
	y = aw
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if gf&65533 != 1100 {
		goto i
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(y)+24)))
	if gg != 0 {
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(y)+16))
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(cK))))
	if gh != 1032 {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if cL == 0 {
		goto i
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cK)+16))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ax
	*(*uint8)(unsafe.Add(a, uint32(cJ)+4)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25954156
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = be
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	m.StepsLeft = b - 1
	gl = Fn3185(m, gk+240, d, gi)
	a = m.M
	b = m.StepsLeft
	if gl == ax {
		goto aL
	}
	if cL == 1 {
		goto aM
	}
	G = 8457218
aN:
	cM = d + 4
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gm = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if gm == 1 {
		goto aO
	}
	gv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(gv-Z) <= 6 {
		goto aP
	}
	cP = Z
aQ:
	cQ = cP + 7
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cQ
	if uint32(Z) <= uint32(cQ) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	e6 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if e6 == 0 {
		goto k
	}
	am = e6
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if jY != 1104 {
		goto B
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(am)+24)))
	if jZ != 0 {
		goto B
	}
	J = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(am)+20))
	m.StepsLeft = b - 1
	j0 = Fn3021(m, l0, e7, J, J)
	a = m.M
	b = m.StepsLeft
	if j0 == J {
		j = J
		goto b
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(e7)+16))
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(j1)+6)))
	if j2&4 == 0 {
		goto C
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if j3 != 0 {
		goto aU
	}
	ad = 2
aV:
	if ad|0 == 0 {
		goto aW
	}
	if base.B2i32(ad != 1)|1 == 0 {
		goto aX
	}
	if 16777215 < uint32(ad) {
		goto aY
	}
	ki = int32(uint32(ad) >> 16)
	fc = 1
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fd = aW + 4
	if fd < 0 {
		goto n
	}
	kj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(kj-aW) <= 3 {
		goto a0
	}
	fe = fd
a1:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fe
	km = *(*int32)(unsafe.Add(a, uint32(e)+16))
	kn = 230
	*(*uint8)(unsafe.Add(a, uint32(km+aW))) = uint8(kn)
	ko = *(*int32)(unsafe.Add(a, uint32(e)+184))
	b3 = ko + 1
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = b3
	kp = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(kp) < uint32(b3) {
		goto a2
	}
a3:
	kq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ff = kq + aW
	*(*uint16)(unsafe.Add(a, uint32(ff)+1)) = uint16(ad)
	*(*uint8)(unsafe.Add(a, uint32(ff+3))) = uint8(ki)
	fg = fc - 1
	if fg != 0 {
		fc = fg
		goto aZ
	}
D:
	N = 1
d:
	if N == 0 {
		j = J
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	fh = b5 + 1
	if fh < 0 {
		goto a4
	}
	kv = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if b5 == kv {
		goto a5
	}
	fi = fh
a6:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = fi
	ky = *(*int32)(unsafe.Add(a, uint32(D)+16))
	kz = 113
	*(*uint8)(unsafe.Add(a, uint32(ky+b5))) = uint8(kz)
	kA = *(*int32)(unsafe.Add(a, uint32(D)+184))
	b6 = kA - 1
	*(*int32)(unsafe.Add(a, uint32(D)+184)) = b6
	kB = *(*int32)(unsafe.Add(a, uint32(D)+180))
	if uint32(b6) <= uint32(kB) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D)+180)) = b6
C:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(w)+20))
	fj = aX + 5
	if fj < 0 {
		goto a7
	}
	kE = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	kF = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if uint32(kF-aX) <= 4 {
		goto a8
	}
	fk = fj
a9:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = fk
	kI = *(*int32)(unsafe.Add(a, uint32(w)+16))
	kJ = 107
	*(*uint8)(unsafe.Add(a, uint32(kI+aX))) = uint8(kJ)
	kK = *(*int32)(unsafe.Add(a, uint32(w)+184))
	b7 = kK - 1
	*(*int32)(unsafe.Add(a, uint32(w)+184)) = b7
	kL = *(*int32)(unsafe.Add(a, uint32(w)+180))
	if uint32(kL) < uint32(b7) {
		goto ba
	}
bb:
	kM = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(kM+aX)+1)) = kE
	kN = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	*(*int32)(unsafe.Add(a, uint32(l1)+236)) = kN + 1
B:
	fl = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if fl != 0 {
		am = fl
		goto aT
	}
	goto k
i:
	e5 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if e5 != 0 {
		y = e5
		goto aK
	}
	goto aS
c:
	jX = *(*int32)(unsafe.Add(a, uint32(d)+104))
	switch jX - 1 {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
	}
o:
	if H != 0 {
		goto i
	}
	j = 0
	goto b
aL:
	H = 0
	goto c
aM:
	G = 8457673
	goto aN
l:
	if ay == 0 {
		goto be
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	if cT != az {
		goto bf
	}
	i = 536871024
bg:
	gK = *(*int32)(unsafe.Add(a, uint32(y)+20))
	m.StepsLeft = b - 1
	gL = Fn3022(m, l0, gK)
	a = m.M
	b = m.StepsLeft
	if gL == 0 {
		goto bh
	}
	gM = *(*int32)(unsafe.Add(a, uint32(y)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+16))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(gN)+6)))
	if gO&4 != 0 {
		goto bi
	}
bj:
	g1 = m.G0
	t = g1 - 16
	m.G0 = t
	R = d + 116
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = i
	*(*uint8)(unsafe.Add(a, uint32(R)+8)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(R))) = l0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	aa = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+392)))
	if g2 != 0 {
		goto bk
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if dg == 0 {
		goto f
	}
	aC = aa + 8
	dh = dg << 4
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if g6 == i {
		dm = aC
		bn = bh
		goto E
	}
	di = 16
	dj = dh - di
	if dj != 0 {
		aC = aC + di
		dh = dj
		goto bl
	}
f:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+24)))
	dp = 0
	if base.B2i32(g8 == dp)|base.B2i32(i == 536871015) == dp {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
F:
	dq = d + 136
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if ha != 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	Fn3088(m, dq, ag, l0, i)
	a = m.M
	b = m.StepsLeft
bo:
	m.G0 = t + 16
	m.StepsLeft = b - 1
	hb = Fn3142(m, R)
	a = m.M
	b = m.StepsLeft
	if hb == 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	hc = Fn3143(m, R)
	a = m.M
	b = m.StepsLeft
	if hc == 0 {
		goto bq
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dr = bo + 1
	if dr < 0 {
		goto br
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bo == hf {
		goto bs
	}
	ds = dr
bt:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ds
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hj = 226
	*(*uint8)(unsafe.Add(a, uint32(hi+bo))) = uint8(hj)
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bp = hk - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = bp
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(hl) < uint32(bp) {
		goto bu
	}
bv:
	bq = 0
	hm = m.G0
	c = hm - 832
	m.G0 = c
	br = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(y)+32))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+24)))
	u = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(u)+88)))
	ho = dt | 2
	*(*uint16)(unsafe.Add(a, uint32(u)+88)) = uint16(ho)
	*(*int32)(unsafe.Add(a, uint32(c)+776)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+772)) = l0
	*(*uint8)(unsafe.Add(a, uint32(c)+784)) = uint8(hn)
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(u)+68)))
	*(*int32)(unsafe.Add(a, uint32(c)+788)) = bq
	hq = *(*int32)(unsafe.Add(a, uint32(u)+60))
	if hp&6144 != 0 {
		goto bw
	}
	du = hq
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+780)) = du
	if dt&256 != 0 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = c + 332
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = l0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = u
	lz = *(*int64)(unsafe.Add(a, uint32(u)+24))
	fx = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+324)) = fx
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+404)) = fx
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = A
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+500)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+484)) = r
	fy = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+476)) = fy
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = c + 412
	*(*int64)(unsafe.Add(a, uint32(c)+516)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = A
	dy = 16
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	*(*int64)(unsafe.Add(a, uint32(c)+532)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+524)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = dy
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+548)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+556)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+564)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = bt
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = aE
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = lz
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+612)) = dA
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+668)) = aE
	*(*uint8)(unsafe.Add(a, uint32(c)+664)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(c)+620)) = c + 632
	l = *(*int32)(unsafe.Add(a, uint32(A)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+676)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+684)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+692)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+716)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+708)) = fy
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = dA
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = hu
	*(*int64)(unsafe.Add(a, uint32(c)+724)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = aE
	dB = 1
	if dz == dB {
		bu = dB
		goto G
	}
	hv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dC = 1048580
	if hv&dC != dC {
		bu = 0
		goto G
	}
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(u)+68)))
	bu = base.B2i32(hw&7 == 3)
G:
	fz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+744)) = fz
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = dz
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+737)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+736)) = uint8(bu)
	*(*int64)(unsafe.Add(a, uint32(c)+752)) = fz
	*(*uint8)(unsafe.Add(a, uint32(c)+768)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(c)+760)) = -1
	fA = *(*int64)(unsafe.Add(a, uint32(aD)+4))
	fB = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+752)) = int64(uint64(fA)>>32) | fB
	*(*int64)(unsafe.Add(a, uint32(c)+744)) = fA&4294967295 | fB
	bv = *(*int32)(unsafe.Add(a, uint32(l)+144))
	if bv == g {
		goto bA
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l)+140))
	aG = *(*int32)(unsafe.Add(a, uint32(hH+bv<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l)+144)) = bv - 1
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+392)))
	if hI == 0 {
		goto H
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if dD == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, dD)
	a = m.M
	b = m.StepsLeft
H:
	base.MemoryFill(m, aG, int32(0), int32(393))
	aH = aG
I:
	*(*int32)(unsafe.Add(a, uint32(c)+676)) = aH
	if aH != 0 {
		goto bB
	}
	eP = g
bC:
	C = c + 304
	eQ = *(*int32)(unsafe.Add(a, uint32(C)+372))
	if eQ != 0 {
		goto bD
	}
bE:
	eR = *(*int32)(unsafe.Add(a, uint32(C)+316))
	if eR != c+632 {
		goto bF
	}
bG:
	eS = *(*int32)(unsafe.Add(a, uint32(C)+256))
	if eS != 4 {
		goto bH
	}
bI:
	eT = *(*int32)(unsafe.Add(a, uint32(C)+240))
	if eT != 4 {
		goto bJ
	}
bK:
	eU = *(*int32)(unsafe.Add(a, uint32(C)+224))
	if eU != 4 {
		goto bL
	}
bM:
	eV = *(*int32)(unsafe.Add(a, uint32(C)+208))
	if eV != 16 {
		goto bN
	}
bO:
	eW = *(*int32)(unsafe.Add(a, uint32(C)+192))
	if eW != 16 {
		goto bP
	}
bQ:
	eX = *(*int32)(unsafe.Add(a, uint32(C)+96))
	if eX != c+412 {
		goto bR
	}
bS:
	eY = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if eY != c+332 {
		goto bT
	}
bU:
	m.G0 = c + 832
	if eP == 0 {
		H = bq
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+20))
	eZ = aV + 5
	if eZ < 0 {
		goto bV
	}
	jN = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	jO = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if uint32(jO-aV) <= 4 {
		goto bW
	}
	e0 = eZ
bX:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = e0
	jR = *(*int32)(unsafe.Add(a, uint32(v)+16))
	jS = 107
	*(*uint8)(unsafe.Add(a, uint32(jR+aV))) = uint8(jS)
	jT = *(*int32)(unsafe.Add(a, uint32(v)+184))
	bX = jT - 1
	*(*int32)(unsafe.Add(a, uint32(v)+184)) = bX
	jU = *(*int32)(unsafe.Add(a, uint32(v)+180))
	if uint32(jU) < uint32(bX) {
		goto bY
	}
bZ:
	jV = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(jV+aV)+1)) = jN
	jW = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	e1 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+236)) = jW + e1
	bY = e1
J:
	H = bY
	goto c
aO:
	gn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(gn) < uint32(Z+7) {
		goto b0
	}
	cN = Z
b1:
	gr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cO = cN + gr
	gs = *(*int32)(unsafe.Add(a, uint32(G)+3))
	*(*int32)(unsafe.Add(a, uint32(cO)+3)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = gu + 7
	ay = 1
	goto l
b0:
	m.StepsLeft = b - 1
	gp = Fn1105(m, cM, 7)
	a = m.M
	b = m.StepsLeft
	if gp != 0 {
		gq = *(*int32)(unsafe.Add(a, uint32(d)+16))
		cN = gq
		goto b1
	}
	ay = 0
	goto l
aP:
	m.StepsLeft = b - 1
	gw = Fn1106(m, cM, 7)
	a = m.M
	b = m.StepsLeft
	if gw != 0 {
		gx = *(*int32)(unsafe.Add(a, uint32(d)+16))
		cP = gx
		goto aQ
	}
	ay = 0
	goto l
aR:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cR != 0 {
		goto b2
	}
	cS = 2
b3:
	Q = Z<<1 + cS
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(gy)
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(gz)
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(gA)
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	*(*uint16)(unsafe.Add(a, uint32(Q)+6)) = uint16(gB)
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	*(*uint16)(unsafe.Add(a, uint32(Q)+8)) = uint16(gC)
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	*(*uint16)(unsafe.Add(a, uint32(Q)+10)) = uint16(gD)
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(G)+6)))
	*(*uint16)(unsafe.Add(a, uint32(Q)+12)) = uint16(gE)
	ay = 1
	goto l
b2:
	cS = cR
	goto b3
be:
	H = 0
	goto c
bf:
	cU = cT - az
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	cV = gF + 240
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if gG == 1 {
		goto b4
	}
	m.StepsLeft = b - 1
	gI = Fn3179(m, cV, cW, cX+az<<1, cU)
	a = m.M
	b = m.StepsLeft
	cY = gI
b5:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = gJ
	i = cY
	goto bg
b4:
	m.StepsLeft = b - 1
	gH = Fn3173(m, cV, cW, az+cX, cU)
	a = m.M
	b = m.StepsLeft
	cY = gH
	goto b5
bh:
	H = 0
	goto c
bi:
	gP = *(*int32)(unsafe.Add(a, uint32(l1)))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if gQ != 0 {
		goto b6
	}
	cZ = 2
b7:
	m.StepsLeft = b - 1
	gR = Fn3006(m, gP, cZ, 1)
	a = m.M
	b = m.StepsLeft
	if gR != 0 {
		goto b8
	}
	aA = 0
p:
	if aA == 0 {
		H = 0
		goto c
	}
	goto bj
b8:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(z)+20))
	c0 = bf + 1
	if c0 < 0 {
		goto b9
	}
	gU = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if bf == gU {
		goto ca
	}
	c1 = c0
cb:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = c1
	gX = *(*int32)(unsafe.Add(a, uint32(z)+16))
	gY = 113
	*(*uint8)(unsafe.Add(a, uint32(gX+bf))) = uint8(gY)
	gZ = *(*int32)(unsafe.Add(a, uint32(z)+184))
	bg = gZ - 1
	*(*int32)(unsafe.Add(a, uint32(z)+184)) = bg
	g0 = *(*int32)(unsafe.Add(a, uint32(z)+180))
	if uint32(g0) < uint32(bg) {
		goto cc
	}
cd:
	aA = 1
	goto p
b6:
	cZ = 3
	goto b7
b9:
	gS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gT = 1
	*(*uint8)(unsafe.Add(a, uint32(gS)+74)) = uint8(gT)
	aA = 0
	goto p
ca:
	m.StepsLeft = b - 1
	gV = Fn2959(m, z+12, 1)
	a = m.M
	b = m.StepsLeft
	if gV != 0 {
		gW = *(*int32)(unsafe.Add(a, uint32(z)+20))
		c1 = gW + 1
		goto cb
	}
	aA = 0
	goto p
cc:
	*(*int32)(unsafe.Add(a, uint32(z)+180)) = bg
	goto cd
E:
	dn = 0
	*(*uint16)(unsafe.Add(a, uint32(t)+9)) = uint16(dn)
	g7 = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(g7)
	*(*uint8)(unsafe.Add(a, uint32(t)+11)) = uint8(dn)
	if bn != 0 {
		goto ce
	}
	do = dm
cf:
	lw = *(*int64)(unsafe.Add(a, uint32(do)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = lw
	goto F
K:
	if uint32(dk) < 2 {
		goto f
	}
	dm = 0
	bn = dl
	goto E
bk:
	g3 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if g3 == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	c2 = -2
	c3 = i * -1640531527
	if uint32(c3) <= 1 {
		goto cg
	}
	aB = c3 & c2
ch:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bi = int32(uint32(aB) >> (uint(c4) % 32))
	bj = *(*int32)(unsafe.Add(a, uint32(ah+bi<<2)))
	if bj == 0 {
		goto f
	}
	c5 = 32 - c4
	if ah != 0 {
		goto ci
	}
	c6 = 0
cj:
	c7 = ah + c6<<2
	if aB == bj&-2 {
		goto ck
	}
cl:
	c9 = -1
	da = int32(int64(c9<<(uint(c5)%32)) ^ int64(c9))
	db = da & (bi + 1)
	dc = *(*int32)(unsafe.Add(a, uint32(ah+db<<2)))
	if dc == 0 {
		goto f
	}
	bk = 2
	bl = db
	bm = dc
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB == bm&-2 {
		goto cn
	}
co:
	de = (bk + bl) & da
	df = *(*int32)(unsafe.Add(a, uint32(ah+de<<2)))
	if df != 0 {
		bk = bk + 1
		bl = de
		bm = df
		goto cm
	}
	goto f
cg:
	aB = c2
	goto ch
ci:
	c6 = int32(1) << (uint(c5) % 32)
	goto cj
ck:
	c8 = c7 + bi<<4
	g4 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if i == g4 {
		dk = bj
		dl = c8
		goto K
	}
	goto cl
cn:
	dd = c7 + bl<<4
	g5 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if i == g5 {
		dk = bm
		dl = dd
		goto K
	}
	goto co
ce:
	do = bn
	goto cf
bm:
	g9 = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = g9
	lx = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(t))) = lx
	goto F
bn:
	ly = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(dq))) = ly
	goto bo
bp:
	H = 0
	goto c
bq:
	H = 0
	goto c
br:
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	he = 1
	*(*uint8)(unsafe.Add(a, uint32(hd)+74)) = uint8(he)
	H = 0
	goto c
bs:
	m.StepsLeft = b - 1
	hg = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if hg != 0 {
		hh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		ds = hh + 1
		goto bt
	}
	H = 0
	goto c
bu:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bp
	goto bv
bw:
	du = bq
	goto bx
cp:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8591987
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	jJ = m.G0
	aU = jJ - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(aU))) = bs
	m.StepsLeft = b - 1
	jK = Fn10873(m, 8584077, aU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = jK
	base.Wasm_trap_unreachable()
	for {
	}
by:
	bs = *(*int32)(unsafe.Add(a, uint32(u)+64))
	dv = *(*int32)(unsafe.Add(a, uint32(u)+36))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+68))
	if uint32(dw) <= uint32(bs) {
		goto cq
	}
	hr = *(*int32)(unsafe.Add(a, uint32(dv)+64))
	dx = hr + bs*20
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(dx)+18)))
	ht = hs | 1
	*(*uint16)(unsafe.Add(a, uint32(dx)+18)) = uint16(ht)
	goto bz
bA:
	hx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bw = hx + 1
	hy = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(hy) < uint32(bw) {
		goto cr
	}
cs:
	hA = *(*int32)(unsafe.Add(a, uint32(l)+148))
	if uint32(hA) < uint32(bw) {
		goto ct
	}
cu:
	m.StepsLeft = b - 1
	aF = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		base.MemoryFill(m, aF, int32(0), int32(400))
		hD = *(*int32)(unsafe.Add(a, uint32(l)))
		hE = *(*int32)(unsafe.Add(a, uint32(l)+4))
		*(*int32)(unsafe.Add(a, uint32(hD+hE<<2))) = aF
		hF = *(*int32)(unsafe.Add(a, uint32(l)+4))
		*(*int32)(unsafe.Add(a, uint32(l)+4)) = hF + 1
		aH = aF
		goto I
	}
L:
	hG = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+73)) = uint8(hG)
	aH = 0
	goto I
cr:
	m.StepsLeft = b - 1
	hz = Fn2953(m, l, 1)
	a = m.M
	b = m.StepsLeft
	if hz == 0 {
		goto L
	}
	goto cs
ct:
	hB = *(*int32)(unsafe.Add(a, uint32(l)+144))
	m.StepsLeft = b - 1
	hC = Fn2953(m, l+140, bw-hB)
	a = m.M
	b = m.StepsLeft
	if hC == 0 {
		goto L
	}
	goto cu
bB:
	hJ = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	fC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = fC
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+284)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+236)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+220)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+216)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+152)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = fC
	dE = c + 304
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dE
	dF = c + 8
	m.StepsLeft = b - 1
	hK = Fn3122(m, dF)
	a = m.M
	b = m.StepsLeft
	if hK == B {
		h = g
		goto a
	}
	m.StepsLeft = b - 1
	hL = Fn3042(m, dE, hJ)
	a = m.M
	b = m.StepsLeft
	if hL == 0 {
		h = g
		goto a
	}
	m.StepsLeft = b - 1
	hM = Fn3123(m, dF)
	a = m.M
	b = m.StepsLeft
	if hM == 0 {
		h = g
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+324))
	dG = bx + 1
	if dG < 0 {
		goto cv
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c)+328))
	if bx == hP {
		goto cw
	}
	dH = dG
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = dH
	hS = *(*int32)(unsafe.Add(a, uint32(c)+320))
	hT = 225
	*(*uint8)(unsafe.Add(a, uint32(hS+bx))) = uint8(hT)
	hU = *(*int32)(unsafe.Add(a, uint32(c)+488))
	by = hU + 1
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = by
	hV = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if uint32(hV) < uint32(by) {
		goto cy
	}
cz:
	L = c + 800
	ai = *(*int32)(unsafe.Add(a, uint32(c)+724))
	S = *(*int32)(unsafe.Add(a, uint32(br)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+392)))
	if hW != 0 {
		goto cA
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if dW == 0 {
		goto g
	}
	aJ = ab + 8
	dX = dW << 4
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if h0 == S {
		d2 = aJ
		bE = 0
		goto M
	}
	dY = 16
	dZ = dX - dY
	if dZ != 0 {
		aJ = aJ + dY
		dX = dZ
		goto cB
	}
g:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+24)))
	d5 = 0
	if base.B2i32(h2 == d5)|base.B2i32(S == 536871015) == d5 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
N:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+808)))
	if h4 != 0 {
		goto cD
	}
	m.StepsLeft = b - 1
	Fn3088(m, c+792, ai, c+304, S)
	a = m.M
	b = m.StepsLeft
	lD = *(*int64)(unsafe.Add(a, uint32(c)+792))
	fD = lD
cE:
	*(*int64)(unsafe.Add(a, uint32(c)+820)) = fD
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+816)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+812)) = S
	*(*uint8)(unsafe.Add(a, uint32(c)+808)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+800)) = c + 304
	I = c + 800
	m.StepsLeft = b - 1
	h5 = Fn3141(m, I)
	a = m.M
	b = m.StepsLeft
	if h5 == aK {
		h = g
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+724))
	ac = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+392)))
	if h6 != 0 {
		goto cF
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ek == 0 {
		goto h
	}
	aM = ac + 8
	el = ek << 4
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ia == i {
		eq = aM
		bK = 0
		goto O
	}
	em = 16
	en = el - em
	if en != 0 {
		aM = aM + em
		el = en
		goto cG
	}
h:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+24)))
	et = 0
	if base.B2i32(ic == et)|base.B2i32(i == 536871015) == et {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = 0
P:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(c)+808)))
	if ie != 0 {
		goto cI
	}
	m.StepsLeft = b - 1
	Fn3088(m, c+792, ak, c+304, i)
	a = m.M
	b = m.StepsLeft
	lH = *(*int64)(unsafe.Add(a, uint32(c)+792))
	fE = lH
cJ:
	*(*int64)(unsafe.Add(a, uint32(c)+820)) = fE
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+816)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+812)) = i
	*(*uint8)(unsafe.Add(a, uint32(c)+808)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+800)) = c + 304
	m.StepsLeft = b - 1
	ig = Fn3141(m, c+800)
	a = m.M
	b = m.StepsLeft
	if ig == aN {
		h = g
		goto a
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(br)+20)))
	switch ih - 3 {
	case 0, 2:
		goto cK
	case 1:
		goto cL
	default:
		goto cp
	}
a:
	m.StepsLeft = b - 1
	Fn3043(m, c+8)
	a = m.M
	b = m.StepsLeft
	eP = h
	goto bC
cv:
	hN = *(*int32)(unsafe.Add(a, uint32(c)+308))
	hO = 1
	*(*uint8)(unsafe.Add(a, uint32(hN)+74)) = uint8(hO)
	h = g
	goto a
cw:
	m.StepsLeft = b - 1
	hQ = Fn11124(m, c+316, 1, 128)
	a = m.M
	b = m.StepsLeft
	if hQ == 0 {
		h = g
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(c)+324))
	dH = hR + 1
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = by
	goto cz
M:
	d3 = 0
	*(*uint16)(unsafe.Add(a, uint32(L)+9)) = uint16(d3)
	h1 = 1
	*(*uint8)(unsafe.Add(a, uint32(L)+8)) = uint8(h1)
	*(*uint8)(unsafe.Add(a, uint32(L)+11)) = uint8(d3)
	if bE != 0 {
		goto cM
	}
	d4 = d2
cN:
	lA = *(*int64)(unsafe.Add(a, uint32(d4)+8))
	*(*int64)(unsafe.Add(a, uint32(L))) = lA
	goto N
Q:
	if uint32(d0) < 2 {
		goto g
	}
	d2 = 0
	bE = d1
	goto M
cA:
	hX = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if hX == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dI = -2
	dJ = S * -1640531527
	if uint32(dJ) <= 1 {
		goto cO
	}
	aI = dJ & dI
cP:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bz = int32(uint32(aI) >> (uint(dK) % 32))
	bA = *(*int32)(unsafe.Add(a, uint32(aj+bz<<2)))
	if bA == 0 {
		goto g
	}
	dL = 32 - dK
	if aj != 0 {
		goto cQ
	}
	dM = 0
cR:
	dN = aj + dM<<2
	if aI == bA&-2 {
		goto cS
	}
cT:
	dP = -1
	dQ = int32(int64(dP<<(uint(dL)%32)) ^ int64(dP))
	dR = dQ & (bz + 1)
	dS = *(*int32)(unsafe.Add(a, uint32(aj+dR<<2)))
	if dS == 0 {
		goto g
	}
	bB = 2
	bC = dR
	bD = dS
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI == bD&-2 {
		goto cV
	}
cW:
	dU = (bB + bC) & dQ
	dV = *(*int32)(unsafe.Add(a, uint32(aj+dU<<2)))
	if dV != 0 {
		bB = bB + 1
		bC = dU
		bD = dV
		goto cU
	}
	goto g
cO:
	aI = dI
	goto cP
cQ:
	dM = int32(1) << (uint(dL) % 32)
	goto cR
cS:
	dO = dN + bz<<4
	hY = *(*int32)(unsafe.Add(a, uint32(dO)))
	if S == hY {
		d0 = bA
		d1 = dO
		goto Q
	}
	goto cT
cV:
	dT = dN + bC<<4
	hZ = *(*int32)(unsafe.Add(a, uint32(dT)))
	if S == hZ {
		d0 = bD
		d1 = dT
		goto Q
	}
	goto cW
cM:
	d4 = bE
	goto cN
cC:
	h3 = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = h3
	lB = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	*(*int64)(unsafe.Add(a, uint32(L))) = lB
	goto N
cD:
	lC = *(*int64)(unsafe.Add(a, uint32(c)+800))
	fD = lC
	goto cE
O:
	er = 0
	*(*uint16)(unsafe.Add(a, uint32(I)+9)) = uint16(er)
	ib = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+8)) = uint8(ib)
	*(*uint8)(unsafe.Add(a, uint32(I)+11)) = uint8(er)
	if bK != 0 {
		goto cX
	}
	es = eq
cY:
	lE = *(*int64)(unsafe.Add(a, uint32(es)+8))
	*(*int64)(unsafe.Add(a, uint32(I))) = lE
	goto P
R:
	if uint32(eo) < 2 {
		goto h
	}
	eq = 0
	bK = ep
	goto O
cF:
	h7 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if h7 == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	d6 = -2
	d7 = i * -1640531527
	if uint32(d7) <= 1 {
		goto cZ
	}
	aL = d7 & d6
c0:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bF = int32(uint32(aL) >> (uint(d8) % 32))
	bG = *(*int32)(unsafe.Add(a, uint32(al+bF<<2)))
	if bG == 0 {
		goto h
	}
	d9 = 32 - d8
	if al != 0 {
		goto c1
	}
	ea = 0
c2:
	eb = al + ea<<2
	if aL == bG&-2 {
		goto c3
	}
c4:
	ed = -1
	ee = int32(int64(ed<<(uint(d9)%32)) ^ int64(ed))
	ef = ee & (bF + 1)
	eg = *(*int32)(unsafe.Add(a, uint32(al+ef<<2)))
	if eg == 0 {
		goto h
	}
	bH = 2
	bI = ef
	bJ = eg
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == bJ&-2 {
		goto c6
	}
c7:
	ei = (bH + bI) & ee
	ej = *(*int32)(unsafe.Add(a, uint32(al+ei<<2)))
	if ej != 0 {
		bH = bH + 1
		bI = ei
		bJ = ej
		goto c5
	}
	goto h
cZ:
	aL = d6
	goto c0
c1:
	ea = int32(1) << (uint(d9) % 32)
	goto c2
c3:
	ec = eb + bF<<4
	h8 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if i == h8 {
		eo = bG
		ep = ec
		goto R
	}
	goto c4
c6:
	eh = eb + bI<<4
	h9 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if i == h9 {
		eo = bJ
		ep = eh
		goto R
	}
	goto c7
cX:
	es = bK
	goto cY
cH:
	id = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = id
	lF = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	*(*int64)(unsafe.Add(a, uint32(I))) = lF
	goto P
cI:
	lG = *(*int64)(unsafe.Add(a, uint32(c)+800))
	fE = lG
	goto cJ
q:
	q = c + 304
	jl = 226
	aS = *(*int32)(unsafe.Add(a, uint32(q)+20))
	eL = aS + 1
	if eL < 0 {
		goto c8
	}
	jo = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if aS == jo {
		goto c9
	}
	eM = eL
da:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = eM
	jr = 25498768
	js = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if js&1 != 0 {
		goto db
	}
dc:
	ju = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*uint8)(unsafe.Add(a, uint32(ju+aS))) = uint8(jl)
	eN = int32(*(*int8)(unsafe.Add(a, _consts[11])))
	if 0 <= eN {
		eO = eN
		goto dd
	}
	jv = *(*int32)(unsafe.Add(a, uint32(q)+16))
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(jv+aS)+1)))
	eO = jw + 2
dd:
	jx = int32(*(*int8)(unsafe.Add(a, _consts[12])))
	jy = *(*int32)(unsafe.Add(a, uint32(q)+184))
	bV = jx + (jy - eO)
	*(*int32)(unsafe.Add(a, uint32(q)+184)) = bV
	jz = *(*int32)(unsafe.Add(a, uint32(q)+180))
	if uint32(jz) < uint32(bV) {
		goto de
	}
df:
	bW = 1
S:
	if bW == 0 {
		h = g
		goto a
	}
	m.StepsLeft = b - 1
	jA = Fn3124(m, c+8)
	a = m.M
	b = m.StepsLeft
	if jA == 0 {
		h = g
		goto a
	}
	jB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+64))
	m.StepsLeft = b - 1
	jE = Fn3041(m, jB, jD)
	a = m.M
	b = m.StepsLeft
	if jE == 0 {
		h = g
		goto a
	}
	m.StepsLeft = b - 1
	jF = Fn3121(m, c+772)
	a = m.M
	b = m.StepsLeft
	h = jF
	goto a
cK:
	iQ = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if iQ == 1 {
		goto dg
	}
	p = c + 304
	i6 = 75
	aR = *(*int32)(unsafe.Add(a, uint32(p)+20))
	eH = aR + 1
	if eH < 0 {
		goto dh
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aR == i9 {
		goto di
	}
	eI = eH
dj:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = eI
	jc = 25497560
	jd = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if jd&1 != 0 {
		goto dk
	}
dl:
	jf = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*uint8)(unsafe.Add(a, uint32(jf+aR))) = uint8(i6)
	eJ = int32(*(*int8)(unsafe.Add(a, _consts[14])))
	if 0 <= eJ {
		eK = eJ
		goto dm
	}
	jg = *(*int32)(unsafe.Add(a, uint32(p)+16))
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(jg+aR)+1)))
	eK = jh + 2
dm:
	ji = int32(*(*int8)(unsafe.Add(a, _consts[15])))
	jj = *(*int32)(unsafe.Add(a, uint32(p)+184))
	bT = ji + (jj - eK)
	*(*int32)(unsafe.Add(a, uint32(p)+184)) = bT
	jk = *(*int32)(unsafe.Add(a, uint32(p)+180))
	if uint32(jk) < uint32(bT) {
		goto dn
	}
do:
	bU = 1
T:
	if bU == 0 {
		h = g
		goto a
	}
	goto q
cL:
	f = c + 304
	ii = 75
	aO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	eu = aO + 1
	if eu < 0 {
		goto dp
	}
	il = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aO == il {
		goto dq
	}
	ev = eu
dr:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ev
	io = 25497560
	ip = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if ip&1 != 0 {
		goto ds
	}
dt:
	ir = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*uint8)(unsafe.Add(a, uint32(ir+aO))) = uint8(ii)
	ew = int32(*(*int8)(unsafe.Add(a, _consts[14])))
	if 0 <= ew {
		ex = ew
		goto du
	}
	is = *(*int32)(unsafe.Add(a, uint32(f)+16))
	it = int32(*(*uint16)(unsafe.Add(a, uint32(is+aO)+1)))
	ex = it + 2
du:
	iu = int32(*(*int8)(unsafe.Add(a, _consts[15])))
	iv = *(*int32)(unsafe.Add(a, uint32(f)+184))
	bL = iu + (iv - ex)
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = bL
	iw = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(iw) < uint32(bL) {
		goto dv
	}
dw:
	bM = 1
U:
	if bM == 0 {
		h = g
		goto a
	}
	ix = m.G0
	n = ix - 48
	m.G0 = n
	ey = *(*int32)(unsafe.Add(a, uint32(f)+420))
	bN = *(*int32)(unsafe.Add(a, uint32(br)+16))
	m.StepsLeft = b - 1
	Fn3087(m, n+16, ey, bN)
	a = m.M
	b = m.StepsLeft
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if iy != 0 {
		goto dx
	}
	m.StepsLeft = b - 1
	Fn3088(m, n+8, ey, f, bN)
	a = m.M
	b = m.StepsLeft
	lJ = *(*int64)(unsafe.Add(a, uint32(n)+8))
	fF = lJ
dy:
	*(*int64)(unsafe.Add(a, uint32(n)+36)) = fF
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = bO
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bN
	*(*uint8)(unsafe.Add(a, uint32(n)+24)) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bO
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = f
	m.StepsLeft = b - 1
	iz = Fn3141(m, n+16)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + 48
	if iz == 0 {
		h = g
		goto a
	}
	m.StepsLeft = b - 1
	iA = Fn3011(m, f, 198, 536871231)
	a = m.M
	b = m.StepsLeft
	if iA == 0 {
		h = g
		goto a
	}
	iB = 71
	aP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ez = aP + 1
	if ez < 0 {
		goto dz
	}
	iE = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aP == iE {
		goto dA
	}
	eA = ez
dB:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = eA
	iH = 25497528
	iI = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if iI&1 != 0 {
		goto dC
	}
dD:
	iK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*uint8)(unsafe.Add(a, uint32(iK+aP))) = uint8(iB)
	eB = int32(*(*int8)(unsafe.Add(a, _consts[17])))
	if 0 <= eB {
		eC = eB
		goto dE
	}
	iL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(iL+aP)+1)))
	eC = iM + 2
dE:
	iN = int32(*(*int8)(unsafe.Add(a, _consts[18])))
	iO = *(*int32)(unsafe.Add(a, uint32(f)+184))
	bP = iN + (iO - eC)
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = bP
	iP = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(iP) < uint32(bP) {
		goto dF
	}
dG:
	bQ = 1
V:
	if bQ != 0 {
		goto q
	}
	h = g
	goto a
dp:
	ij = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ik = 1
	*(*uint8)(unsafe.Add(a, uint32(ij)+74)) = uint8(ik)
	bM = 0
	goto U
dq:
	m.StepsLeft = b - 1
	im = Fn2959(m, c+316, 1)
	a = m.M
	b = m.StepsLeft
	if im != 0 {
		in = *(*int32)(unsafe.Add(a, uint32(f)+20))
		ev = in + 1
		goto dr
	}
	bM = 0
	goto U
ds:
	iq = *(*int32)(unsafe.Add(a, uint32(f)+300))
	*(*int32)(unsafe.Add(a, uint32(f)+300)) = iq + 1
	goto dt
dv:
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = bL
	goto dw
dx:
	lI = *(*int64)(unsafe.Add(a, uint32(n)+16))
	fF = lI
	goto dy
dz:
	iC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iD = 1
	*(*uint8)(unsafe.Add(a, uint32(iC)+74)) = uint8(iD)
	bQ = 0
	goto V
dA:
	m.StepsLeft = b - 1
	iF = Fn2959(m, c+316, 1)
	a = m.M
	b = m.StepsLeft
	if iF != 0 {
		iG = *(*int32)(unsafe.Add(a, uint32(f)+20))
		eA = iG + 1
		goto dB
	}
	bQ = 0
	goto V
dC:
	iJ = *(*int32)(unsafe.Add(a, uint32(f)+300))
	*(*int32)(unsafe.Add(a, uint32(f)+300)) = iJ + 1
	goto dD
dF:
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = bP
	goto dG
dg:
	o = c + 304
	iR = 71
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+20))
	eD = aQ + 1
	if eD < 0 {
		goto dH
	}
	iU = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if aQ == iU {
		goto dI
	}
	eE = eD
dJ:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = eE
	iX = 25497528
	iY = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if iY&1 != 0 {
		goto dK
	}
dL:
	i0 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*uint8)(unsafe.Add(a, uint32(i0+aQ))) = uint8(iR)
	eF = int32(*(*int8)(unsafe.Add(a, _consts[17])))
	if 0 <= eF {
		eG = eF
		goto dM
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(i1+aQ)+1)))
	eG = i2 + 2
dM:
	i3 = int32(*(*int8)(unsafe.Add(a, _consts[18])))
	i4 = *(*int32)(unsafe.Add(a, uint32(o)+184))
	bR = i3 + (i4 - eG)
	*(*int32)(unsafe.Add(a, uint32(o)+184)) = bR
	i5 = *(*int32)(unsafe.Add(a, uint32(o)+180))
	if uint32(i5) < uint32(bR) {
		goto dN
	}
dO:
	bS = 1
W:
	if bS != 0 {
		goto q
	}
	h = g
	goto a
dH:
	iS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iT = 1
	*(*uint8)(unsafe.Add(a, uint32(iS)+74)) = uint8(iT)
	bS = 0
	goto W
dI:
	m.StepsLeft = b - 1
	iV = Fn2959(m, c+316, 1)
	a = m.M
	b = m.StepsLeft
	if iV != 0 {
		iW = *(*int32)(unsafe.Add(a, uint32(o)+20))
		eE = iW + 1
		goto dJ
	}
	bS = 0
	goto W
dK:
	iZ = *(*int32)(unsafe.Add(a, uint32(o)+300))
	*(*int32)(unsafe.Add(a, uint32(o)+300)) = iZ + 1
	goto dL
dN:
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = bR
	goto dO
dh:
	i7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i8 = 1
	*(*uint8)(unsafe.Add(a, uint32(i7)+74)) = uint8(i8)
	bU = 0
	goto T
di:
	m.StepsLeft = b - 1
	ja = Fn2959(m, c+316, 1)
	a = m.M
	b = m.StepsLeft
	if ja != 0 {
		jb = *(*int32)(unsafe.Add(a, uint32(p)+20))
		eI = jb + 1
		goto dj
	}
	bU = 0
	goto T
dk:
	je = *(*int32)(unsafe.Add(a, uint32(p)+300))
	*(*int32)(unsafe.Add(a, uint32(p)+300)) = je + 1
	goto dl
dn:
	*(*int32)(unsafe.Add(a, uint32(p)+180)) = bT
	goto do
c8:
	jm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jn = 1
	*(*uint8)(unsafe.Add(a, uint32(jm)+74)) = uint8(jn)
	bW = 0
	goto S
c9:
	m.StepsLeft = b - 1
	jp = Fn2959(m, c+316, 1)
	a = m.M
	b = m.StepsLeft
	if jp != 0 {
		jq = *(*int32)(unsafe.Add(a, uint32(q)+20))
		eM = jq + 1
		goto da
	}
	bW = 0
	goto S
db:
	jt = *(*int32)(unsafe.Add(a, uint32(q)+300))
	*(*int32)(unsafe.Add(a, uint32(q)+300)) = jt + 1
	goto dc
de:
	*(*int32)(unsafe.Add(a, uint32(q)+180)) = bV
	goto df
bD:
	aT = *(*int32)(unsafe.Add(a, uint32(C)+368))
	jG = *(*int32)(unsafe.Add(a, uint32(aT)+140))
	jH = *(*int32)(unsafe.Add(a, uint32(aT)+144))
	*(*int32)(unsafe.Add(a, uint32(jG+jH<<2))) = eQ
	jI = *(*int32)(unsafe.Add(a, uint32(aT)+144))
	*(*int32)(unsafe.Add(a, uint32(aT)+144)) = jI + 1
	*(*int32)(unsafe.Add(a, uint32(C)+372)) = 0
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn1062(m, eR)
	a = m.M
	b = m.StepsLeft
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn1062(m, eS)
	a = m.M
	b = m.StepsLeft
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn1062(m, eT)
	a = m.M
	b = m.StepsLeft
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn1062(m, eU)
	a = m.M
	b = m.StepsLeft
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn1062(m, eV)
	a = m.M
	b = m.StepsLeft
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn1062(m, eW)
	a = m.M
	b = m.StepsLeft
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn1062(m, eX)
	a = m.M
	b = m.StepsLeft
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn1062(m, eY)
	a = m.M
	b = m.StepsLeft
	goto bU
bV:
	jL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jM = 1
	*(*uint8)(unsafe.Add(a, uint32(jL)+74)) = uint8(jM)
	bY = 0
	goto J
bW:
	m.StepsLeft = b - 1
	jP = Fn11124(m, v+12, 5, 128)
	a = m.M
	b = m.StepsLeft
	if jP == 0 {
		bY = 0
		goto J
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(v)+20))
	e0 = jQ + 5
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(v)+180)) = bX
	goto bZ
X:
	m.StepsLeft = b - 1
	Fn1062(m, e4)
	a = m.M
	b = m.StepsLeft
	goto o
bd:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e3 == be {
		goto o
	}
	e4 = e3
	goto X
bc:
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e2 != be {
		e4 = e2
		goto X
	}
	goto o
aU:
	ad = 3
	goto aV
n:
	kr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ks = 1
	*(*uint8)(unsafe.Add(a, uint32(kr)+74)) = uint8(ks)
	N = 0
	goto d
aY:
	b4 = 0
	m.StepsLeft = b - 1
	Fn2962(m, e, b4, 293, b4)
	a = m.M
	b = m.StepsLeft
	N = b4
	goto d
aW:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	e8 = bZ + 1
	if e8 < 0 {
		goto n
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bZ == j4 {
		goto dP
	}
	e9 = e8
dQ:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e9
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j8 = 228
	*(*uint8)(unsafe.Add(a, uint32(j7+bZ))) = uint8(j8)
	j9 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	b0 = j9 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = b0
	ka = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(b0) <= uint32(ka) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = b0
	N = 1
	goto d
dP:
	m.StepsLeft = b - 1
	j5 = Fn2959(m, e+12, 1)
	a = m.M
	b = m.StepsLeft
	if j5 != 0 {
		j6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
		e9 = j6 + 1
		goto dQ
	}
	N = 0
	goto d
aX:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fa = b1 + 1
	if fa < 0 {
		goto n
	}
	kb = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if b1 == kb {
		goto dR
	}
	fb = fa
dS:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fb
	ke = *(*int32)(unsafe.Add(a, uint32(e)+16))
	kf = 229
	*(*uint8)(unsafe.Add(a, uint32(ke+b1))) = uint8(kf)
	kg = *(*int32)(unsafe.Add(a, uint32(e)+184))
	b2 = kg + 2
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = b2
	kh = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(b2) <= uint32(kh) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = b2
	N = 1
	goto d
dR:
	m.StepsLeft = b - 1
	kc = Fn2959(m, e+12, 1)
	a = m.M
	b = m.StepsLeft
	if kc != 0 {
		kd = *(*int32)(unsafe.Add(a, uint32(e)+20))
		fb = kd + 1
		goto dS
	}
	N = 0
	goto d
a0:
	m.StepsLeft = b - 1
	kk = Fn2959(m, e+12, 4)
	a = m.M
	b = m.StepsLeft
	if kk != 0 {
		kl = *(*int32)(unsafe.Add(a, uint32(e)+20))
		fe = kl + 4
		goto a1
	}
	N = 0
	goto d
a2:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = b3
	goto a3
a4:
	kt = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ku = 1
	*(*uint8)(unsafe.Add(a, uint32(kt)+74)) = uint8(ku)
	j = J
	goto b
a5:
	m.StepsLeft = b - 1
	kw = Fn11124(m, D+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if kw == 0 {
		j = J
		goto b
	}
	kx = *(*int32)(unsafe.Add(a, uint32(D)+20))
	fi = kx + 1
	goto a6
a7:
	kC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kD = 1
	*(*uint8)(unsafe.Add(a, uint32(kC)+74)) = uint8(kD)
	j = J
	goto b
a8:
	m.StepsLeft = b - 1
	kG = Fn11124(m, w+12, 5, 128)
	a = m.M
	b = m.StepsLeft
	if kG == 0 {
		j = J
		goto b
	}
	kH = *(*int32)(unsafe.Add(a, uint32(w)+20))
	fk = kH + 5
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(w)+180)) = b7
	goto bb
w:
	T = 0
	fn = *(*int32)(unsafe.Add(a, uint32(fm+an)))
	m.StepsLeft = b - 1
	kQ = Fn3021(m, l0, fn, T, T)
	a = m.M
	b = m.StepsLeft
	if kQ == T {
		j = T
		goto b
	}
	kR = *(*int32)(unsafe.Add(a, uint32(fn)+16))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(kR)+6)))
	if kS&4 != 0 {
		goto dT
	}
dU:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+20))
	fq = aZ + 5
	if fq < 0 {
		goto dV
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	k7 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if uint32(k7-aZ) <= 4 {
		goto dW
	}
	fr = fq
dX:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = fr
	la = *(*int32)(unsafe.Add(a, uint32(x)+16))
	lb = 107
	*(*uint8)(unsafe.Add(a, uint32(la+aZ))) = uint8(lb)
	lc = *(*int32)(unsafe.Add(a, uint32(x)+184))
	ca = lc - 1
	*(*int32)(unsafe.Add(a, uint32(x)+184)) = ca
	ld = *(*int32)(unsafe.Add(a, uint32(x)+180))
	if uint32(ld) < uint32(ca) {
		goto dY
	}
dZ:
	le = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(le+aZ)+1)) = k6
	lf = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	*(*int32)(unsafe.Add(a, uint32(l1)+236)) = lf + 1
	goto x
al:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(an)+24)))
	if kP != 1 {
		goto x
	}
	fm = 20
	goto w
dT:
	kT = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	kU = Fn3006(m, kT, 3, 1)
	a = m.M
	b = m.StepsLeft
	if kU != 0 {
		goto d0
	}
	aY = 0
r:
	if aY == 0 {
		j = T
		goto b
	}
	goto dU
d0:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	fo = b8 + 1
	if fo < 0 {
		goto d1
	}
	kX = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if b8 == kX {
		goto d2
	}
	fp = fo
d3:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = fp
	k0 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	k1 = 113
	*(*uint8)(unsafe.Add(a, uint32(k0+b8))) = uint8(k1)
	k2 = *(*int32)(unsafe.Add(a, uint32(E)+184))
	b9 = k2 - 1
	*(*int32)(unsafe.Add(a, uint32(E)+184)) = b9
	k3 = *(*int32)(unsafe.Add(a, uint32(E)+180))
	if uint32(k3) < uint32(b9) {
		goto d4
	}
d5:
	aY = 1
	goto r
d1:
	kV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kW = 1
	*(*uint8)(unsafe.Add(a, uint32(kV)+74)) = uint8(kW)
	aY = 0
	goto r
d2:
	m.StepsLeft = b - 1
	kY = Fn2959(m, E+12, 1)
	a = m.M
	b = m.StepsLeft
	if kY != 0 {
		kZ = *(*int32)(unsafe.Add(a, uint32(E)+20))
		fp = kZ + 1
		goto d3
	}
	aY = 0
	goto r
d4:
	*(*int32)(unsafe.Add(a, uint32(E)+180)) = b9
	goto d5
dV:
	k4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k5 = 1
	*(*uint8)(unsafe.Add(a, uint32(k4)+74)) = uint8(k5)
	j = T
	goto b
dW:
	m.StepsLeft = b - 1
	k8 = Fn11124(m, x+12, 5, 128)
	a = m.M
	b = m.StepsLeft
	if k8 == 0 {
		j = T
		goto b
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	fr = k9 + 5
	goto dX
dY:
	*(*int32)(unsafe.Add(a, uint32(x)+180)) = ca
	goto dZ
Y:
	j = fw
	goto b
am:
	m.StepsLeft = b - 1
	lh = Fn3143(m, l1+204)
	a = m.M
	b = m.StepsLeft
	if lh == 0 {
		a0 = ft
		goto s
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+232)))
	if li != 0 {
		goto d6
	}
d7:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(F)+20))
	fu = cb + 1
	if fu < 0 {
		goto d8
	}
	lm = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if cb == lm {
		goto d9
	}
	fv = fu
ea:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = fv
	lp = *(*int32)(unsafe.Add(a, uint32(F)+16))
	lq = 226
	*(*uint8)(unsafe.Add(a, uint32(lp+cb))) = uint8(lq)
	lr = *(*int32)(unsafe.Add(a, uint32(F)+184))
	cc = 1
	cd = lr - cc
	*(*int32)(unsafe.Add(a, uint32(F)+184)) = cd
	ls = *(*int32)(unsafe.Add(a, uint32(F)+180))
	if uint32(cd) <= uint32(ls) {
		a0 = cc
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F)+180)) = cd
	a0 = cc
s:
	fw = a0
	goto Y
d6:
	lj = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+232)) = uint8(lj)
	goto d7
d8:
	lk = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ll = 1
	*(*uint8)(unsafe.Add(a, uint32(lk)+74)) = uint8(ll)
	fw = 0
	goto Y
d9:
	m.StepsLeft = b - 1
	ln = Fn11124(m, F+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ln == 0 {
		a0 = ft
		goto s
	}
	lo = *(*int32)(unsafe.Add(a, uint32(F)+20))
	fv = lo + 1
	goto ea
}
func Fn3123(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ch, lq, lr, ls, lt, lu, lv, e, fs, lw, lx, ly, aF, lz, g, lA int32
	var lB, ft, F, c, aG, lC, d, t, lD, ci, lE, cj, lF, lG, lH, lI int32
	var lJ, aH, lK, lL, lM, lN, lO, aI, lP, fu, aJ, fv, lQ, I, aK, O int32
	var aL, lR, h, ai, x, P, aj, fw, ck, lS, cl, fx, aM, fy, cm, cn int32
	var aN, co, cp, fz, fA, lT, fB, fC, fD, fE, cq, fF, cr, cs, fG, fH int32
	var fI, ct, fJ, cu, aO, aP, aQ, aR, fK, aS, fL, fM, fN, fO, fP, fQ int32
	var cv, cw, cx, cy, cz, cA, aT, aU, fR, fS, fT, cB, cC, cD, fU, lU int32
	var y, ak, fV, fW, fX, lV, lW, lX, fY, lY, lZ, l1, l2, fZ, l3, l4 int32
	var f0, H, cE, l5, l6, cF, l7, l8, f1, l9, Q, J, ma, mb, mc, aV int32
	var md, f2, R, f3, me, mf, mg, f4, mh, cG, mi, aW, i, al, z, S int32
	var am, f5, cH, mj, cI, f6, aX, f7, cJ, cK, aY, cL, cM, f8, f9, mk int32
	var ga, gb, gc, gd, cN, ge, cO, cP, gf, gg, gh, cQ, gi, cR, aZ, a0 int32
	var a1, a2, gj, a3, gk, gl, gm, gn, gp, gq, cS, cT, cU, cV, cW, cX int32
	var a4, a5, gr, gs, gt, cY, cZ, c0, gu, ml, gv, a6, mm, mn, c1, c2 int32
	var c3, gw, c4, mo, mp, mq, gx, mr, ms, mt, c5, mu, a7, a8, gy, mv int32
	var mw, mx, gz, my, mz, gA, mA, mB, gB, mC, gC, c6, gD, mD, mE, mF int32
	var gE, mG, mH, mI, c7, mJ, mK, mL, mM, gF, gG, mN, gH, gI, an, o int32
	var a9, gJ, c8, gK, c9, gL, da, gM, mO, gN, gO, mP, ba, mQ, u, mR int32
	var gP, db, gQ, gR, dc, gS, mS, gT, mT, gU, gV, mU, mV, bb, dd, de int32
	var df, mW, mX, dg, mY, dh, T, U, di, f, mZ, V, j, ao, A, W int32
	var ap, gW, dj, m0, dk, gX, bc, gY, dl, dm, bd, dn, do, gZ, g0, m1 int32
	var g1, g2, g3, g4, dp, g5, dq, dr, g6, g7, g8, ds, g9, dt, be, bf int32
	var bg, bh, ha, bi, hb, hc, hd, he, hf, hg, du, dv, dw, dx, dy, dz int32
	var bj, bk, hh, hi, hj, dA, dB, dC, hk, m2, aq, bl, hl, hm, m3, m4 int32
	var m5, hn, m6, dD, m7, k, ar, B, X, as, ho, dE, m8, dF, hp, bm int32
	var hq, dG, dH, bn, dI, dJ, hr, hs, m9, ht, hu, hv, hw, dK, hx, dL int32
	var dM, hy, hz, hA, dN, hB, dO, bo, bp, bq, br, hC, bs, hD, hE, hF int32
	var hG, hH, hI, dP, dQ, dR, dS, dT, dU, bt, bu, hJ, hK, hL, dV, dW int32
	var dX, hM, na, nb, nc, hN, hO, hP, hQ, nd, bv, ne, nf, ng, nh, hR int32
	var dY, hS, ni, nj, nk, nl, K, dZ, nm, hT, hU, hV, hW, hX, nn, hY int32
	var no, np, nq, hZ, nr, ns, h0, h1, h2, h3, bw, h4, nt, bx, nu, by int32
	var h5, h6, nv, h7, h8, h9, nw, ia, d0, nx, ny, nz, ib, d1, nA, nB int32
	var nC, nD, ic, id, nE, nF, nG, bz, ie, nH, nI, nJ, nK, nL, ig, nM int32
	var nN, nO, nP, ih, ii, nQ, nR, ij, nS, nT, d2, nU, d3, d4, ik, nV int32
	var il, nW, nX, nY, v, im, in, io, ip, d5, nZ, at, d6, iq, ir, d7 int32
	var is, it, d8, n0, d9, n1, bA, iu, n2, iv, n3, ea, eb, iw, bB, bC int32
	var ix, iy, bD, iz, n4, iA, n5, n6, iB, ec, ed, bE, bF, iC, iD, iE int32
	var n7, iF, iG, iH, ee, au, n8, iI, n9, bG, oa, iJ, bH, iK, iL, iM int32
	var ob, ef, iN, eg, oc, od, oe, of, iO, eh, iP, og, bI, oh, iQ, iR int32
	var oi, G, iS, oj, ei, av, ok, ol, Y, iT, bJ, om, l, aw, C, Z int32
	var ax, iU, ej, on, ek, iV, bK, iW, el, em, bL, en, eo, iX, iY, oo int32
	var iZ, i0, i1, i2, ep, i3, eq, er, i4, i5, i6, es, i7, et, bM, bN int32
	var bO, bP, i8, bQ, i9, ja, jb, jc, jd, je, eu, ev, ew, ex, ey, ez int32
	var bR, bS, jf, jg, jh, eA, eB, eC, ji, op, eD, jj, oq, r, or, jk int32
	var os, ot, p, eE, eF, jl, ou, jm, jn, jo, jp, aa, ov, ow, ay, jq int32
	var jr, bT, js, eG, eH, jt, ju, jv, jw, ox, jx, jy, jz, jA, eI, eJ int32
	var eK, jB, oy, jC, jD, jE, bU, jF, oz, jG, jH, jI, jJ, jK, eL, jL int32
	var jM, oA, oB, eM, eN, az, ab, oC, oD, aA, jN, jO, bV, jP, eO, eP int32
	var jQ, jR, jS, jT, oE, jU, jV, jW, jX, eQ, eR, eS, jY, oF, jZ, j0 int32
	var j1, bW, j2, oG, j3, j4, j5, j6, j7, eT, j8, oH, j9, oI, ka, oJ int32
	var oK, kb, oL, oM, L, oN, kc, eU, eV, kd, oO, ke, kf, kg, kh, ac int32
	var oP, oQ, aB, ki, kj, bX, kk, eW, eX, kl, km, kn, ko, oR, kp, kq int32
	var kr, ks, eY, eZ, e0, kt, oS, ku, kv, kw, bY, kx, oT, ky, kz, kA int32
	var kB, kC, e1, kD, kE, oU, oV, oW, bZ, oX, oY, D, e2, kF, oZ, o0 int32
	var o1, o2, o3, kG, o4, o5, o6, e3, o7, b0, o8, kH, ad, kI, o9, pa int32
	var pb, kJ, pc, e4, pd, b1, n, aC, E, ae, aD, kK, e5, pe, e6, kL int32
	var b2, kM, e7, e8, b3, e9, fa, kN, kO, pf, kP, kQ, kR, kS, fb, kT int32
	var fc, fd, kU, kV, kW, fe, kX, ff, b4, b5, b6, b7, kY, b8, kZ, k0 int32
	var k1, k2, k3, k4, fg, fh, fi, fj, fk, fl, b9, ca, k5, k6, k7, fm int32
	var fn, fo, k8, pg, N, ph, pi, pj, pk, pl, pm, s, pn, po, aE, pp int32
	var q, pq, pr, ps, k9, pt, fp, af, la, pu, pv, pw, fq, lb, lc, fr int32
	var ld, le, lf, lg, lh, px, li, py, w, cb, lj, pz, pA, pB, pC, pD int32
	var lk, pE, pF, ll, pG, cc, cd int32
	var ag, ah, lm, pH, ln, ce, pI, pJ, pK, pL, cf, lo, pM, pN, pO, cg int64
	var lp, pP int64
	_, _ = nm, nM
	ch = 0
	lq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+4))
	if lr&49152 != 16384 {
		goto D
	}
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if ls == 0 {
		goto s
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	if lt == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	lu = Fn2957(m, l0+232)
	a = m.M
	b = m.StepsLeft
	if lu == 0 {
		cd = ch
		goto o
	}
D:
	lv = m.G0
	e = lv - 128
	m.G0 = e
	fs = 1
	lw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(lw)+7)))
	if lx&fs == 0 {
		N = fs
		goto h
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	if ly == 0 {
		goto ax
	}
E:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b
	return cd
ay:
	if N == 0 {
		cd = ch
		goto o
	}
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+4))
	if pi&49152 == 16384 {
		goto az
	}
aA:
	cd = 1
	goto o
t:
	goto s
h:
	m.G0 = e + 128
	goto ay
l:
	N = 0
	goto h
ax:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = aF + 420
	lz = *(*int32)(unsafe.Add(a, uint32(aF)+420))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = lz
	g = l0 + 144
	*(*int32)(unsafe.Add(a, uint32(aF)+420)) = g
	lA = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+80))
	ft = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+208)) = uint8(ft)
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+196)) = -4294967296
	F = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+194)) = uint16(F)
	*(*uint8)(unsafe.Add(a, uint32(l0)+192)) = uint8(ft)
	*(*uint8)(unsafe.Add(a, uint32(l0)+188)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(l0)+176)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = F
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = lB
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lC = m.G0
	d = lC - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(c)+412)) = g
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(t)+144))
	if ci == F {
		goto aB
	}
	lO = *(*int32)(unsafe.Add(a, uint32(t)+140))
	aI = *(*int32)(unsafe.Add(a, uint32(lO+ci<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(t)+144)) = ci - 1
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+392)))
	if lP == 0 {
		goto F
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if fu == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, fu)
	a = m.M
	b = m.StepsLeft
F:
	base.MemoryFill(m, aI, int32(0), int32(393))
	aJ = aI
G:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aJ
	if aJ == 0 {
		goto aC
	}
	fv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if fv != 0 {
		goto aD
	}
	I = 0
aE:
	aK = *(*int32)(unsafe.Add(a, uint32(aG)+56))
	if aK != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = I
u:
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+6)))
	if mM&1 != 0 {
		goto aG
	}
	gH = 0
aH:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = gI
	an = *(*int32)(unsafe.Add(a, uint32(aG)+56))
	o = *(*int32)(unsafe.Add(a, uint32(c)+400))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if gJ == gI {
		goto aI
	}
	c9 = c
	gL = gJ
aJ:
	da = *(*int32)(unsafe.Add(a, uint32(gL)+56))
	gM = *(*int32)(unsafe.Add(a, uint32(c9)+320))
	if uint32(gM) <= uint32(da) {
		goto aK
	}
	mO = *(*int32)(unsafe.Add(a, uint32(c9)+316))
	gN = *(*int32)(unsafe.Add(a, uint32(mO+da<<2)))
	if gN <= -1879048193 {
		goto aL
	}
	gO = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+29)) = uint16(gO)
	mP = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(mP)
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(gO)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = gN & 268435455
H:
	pH = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = pH
	ba = 0
	mQ = m.G0
	u = mQ - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = I
	mR = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+15)) = uint8(mR)
	if an != 0 {
		goto aM
	}
	gV = o + 8
	mU = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if uint32(mU) <= 7 {
		goto aN
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bb == 0 {
		goto I
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	de = (0-dd)&7 + dd
	df = de + 8
	mW = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if base.B2i32(uint32(mW) < uint32(df))|base.B2i32(uint32(df) < uint32(dd)) != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = df
	if de != 0 {
		dh = de
		goto J
	}
I:
	m.StepsLeft = b - 1
	mX = Fn2611(m, gV, 8)
	a = m.M
	b = m.StepsLeft
	dg = mX
aO:
	if dg != 0 {
		dh = dg
		goto J
	}
	mY = 1
	*(*uint8)(unsafe.Add(a, uint32(a9)+73)) = uint8(mY)
	h4 = 0
aP:
	m.G0 = u + 16
	if h4 == 0 {
		G = ba
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+40))
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+400))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+156))
	if uint32(by) < uint32(h6) {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn10874(m, by, h6)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	lE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cj = lE + 1
	lF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(lF) < uint32(cj) {
		goto aR
	}
aS:
	lH = *(*int32)(unsafe.Add(a, uint32(t)+148))
	if uint32(lH) < uint32(cj) {
		goto aT
	}
aU:
	m.StepsLeft = b - 1
	aH = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		base.MemoryFill(m, aH, int32(0), int32(400))
		lK = *(*int32)(unsafe.Add(a, uint32(t)))
		lL = *(*int32)(unsafe.Add(a, uint32(t)+4))
		*(*int32)(unsafe.Add(a, uint32(lK+lL<<2))) = aH
		lM = *(*int32)(unsafe.Add(a, uint32(t)+4))
		*(*int32)(unsafe.Add(a, uint32(t)+4)) = lM + 1
		aJ = aH
		goto G
	}
K:
	lN = 1
	*(*uint8)(unsafe.Add(a, uint32(lD)+73)) = uint8(lN)
	aJ = 0
	goto G
aR:
	m.StepsLeft = b - 1
	lG = Fn2953(m, t, 1)
	a = m.M
	b = m.StepsLeft
	if lG == 0 {
		goto K
	}
	goto aS
aT:
	lI = *(*int32)(unsafe.Add(a, uint32(t)+144))
	m.StepsLeft = b - 1
	lJ = Fn2953(m, t+140, cj-lI)
	a = m.M
	b = m.StepsLeft
	if lJ == 0 {
		goto K
	}
	goto aU
g:
	m.G0 = d + 96
	if G == 0 {
		N = F
		goto h
	}
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(iS)+56))
	if oj == 0 {
		goto aV
	}
	ei = 1
	av = *(*int32)(unsafe.Add(a, uint32(iS)+52))
	if av == 0 {
		N = ei
		goto h
	}
	ok = int32(*(*uint16)(unsafe.Add(a, uint32(av)+12)))
	ol = int32(*(*uint16)(unsafe.Add(a, uint32(av)+14)))
	Y = *(*int32)(unsafe.Add(a, uint32(av)))
	iT = 16
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = av + iT
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = 8589934592
	bJ = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+82)) = uint16(bJ)
	om = 30
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(om)
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = bJ
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ol
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ok
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bJ
	l = e + 40
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+40)))
	if aw&iT == bJ {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if C == Z {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if aw&7 == 0 {
		goto aW
	}
	iV = aw & 1
	bK = *(*int32)(unsafe.Add(a, uint32(l)+48))
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(l)+42)))
	el = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aw&2 == 0 {
		goto aX
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if iV != 0 {
		goto aY
	}
	ey = C
	ez = ax + C<<2
	bR = bK
	bS = i7
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = *(*int32)(unsafe.Add(a, uint32(ez)))
	if jf&1073741823 != 0 {
		goto a
	}
	if jf&1073741824 != 0 {
		goto a0
	}
	if uint32(ey) < uint32(el) {
		eA = bR
		eB = bS
		goto L
	}
	jh = bS + 1
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = jh
	eA = bR
	eB = jh
L:
	eC = ey + 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = eC
	if eC != Z {
		ey = eC
		ez = ez + 4
		bR = eA
		bS = eB
		goto aZ
	}
a:
	ji = *(*int32)(unsafe.Add(a, uint32(e)+76))
	op = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if ji == op {
		N = ei
		goto h
	}
	eD = l0 + 76
	jj = ji
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	if oq == 0 {
		goto t
	}
	r = e + 96
	or = *(*int32)(unsafe.Add(a, uint32(l0)))
	jk = *(*int32)(unsafe.Add(a, uint32(or)+420))
	os = *(*int32)(unsafe.Add(a, uint32(e)+92))
	ot = *(*int32)(unsafe.Add(a, uint32(os+jj<<2)))
	p = ot & 1073741823
	eE = 0
	if jk != g {
		goto a2
	}
	jo = eE
a3:
	jp = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = jp
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(jp)
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+392)))
	if ov != 0 {
		goto a4
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if jE == 0 {
		goto i
	}
	bU = aa + 8
	jF = jE << 4
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if oz == p {
		jK = bU
		eL = eE
		goto M
	}
	jG = 16
	jH = jF - jG
	if jH != 0 {
		bU = bU + jG
		jF = jH
		goto a5
	}
i:
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+104)))
	if oB == 0 {
		goto N
	}
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = eM
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(eM)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8
	eN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = eN
	az = *(*int32)(unsafe.Add(a, uint32(eN)+420))
	ab = *(*int32)(unsafe.Add(a, uint32(az)+12))
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+392)))
	if oC != 0 {
		goto a6
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if j1 == 0 {
		goto k
	}
	bW = ab + 8
	j2 = j1 << 4
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oG = *(*int32)(unsafe.Add(a, uint32(bW)))
	if oG == p {
		j7 = bW
		eT = eM
		goto O
	}
	j3 = 16
	j4 = j2 - j3
	if j4 != 0 {
		bW = bW + j3
		j2 = j4
		goto a7
	}
k:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(az)+24)))
	ka = 0
	if base.B2i32(oI == ka)|base.B2i32(p == 536871015) == ka {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
P:
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+104)))
	if oK != 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	Fn3088(m, e+32, az, eN, p)
	a = m.M
	b = m.StepsLeft
ba:
	kb = e + 12
	m.StepsLeft = b - 1
	oL = Fn3142(m, kb)
	a = m.M
	b = m.StepsLeft
	if oL == 0 {
		goto l
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if oM == 0 {
		goto t
	}
	L = e + 96
	oN = *(*int32)(unsafe.Add(a, uint32(l0)))
	kc = *(*int32)(unsafe.Add(a, uint32(oN)+420))
	eU = 0
	if kc != eD {
		goto bb
	}
	kg = eU
bc:
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = kh
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(kh)
	ac = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+392)))
	if oP != 0 {
		goto bd
	}
	kw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if kw == 0 {
		goto j
	}
	bY = ac + 8
	kx = kw << 4
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oT = *(*int32)(unsafe.Add(a, uint32(bY)))
	if oT == p {
		kC = bY
		e1 = eU
		goto Q
	}
	ky = 16
	kz = kx - ky
	if kz != 0 {
		bY = bY + ky
		kx = kz
		goto be
	}
j:
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+104)))
	if oV == 0 {
		goto t
	}
	oW = *(*int32)(unsafe.Add(a, uint32(l0)))
	pP = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+116)) = pP
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = bZ
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = p
	*(*uint8)(unsafe.Add(a, uint32(e)+104)) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = bZ
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = oW
	m.StepsLeft = b - 1
	oX = Fn3141(m, L)
	a = m.M
	b = m.StepsLeft
	if oX == bZ {
		goto l
	}
	m.StepsLeft = b - 1
	oY = Fn3143(m, kb)
	a = m.M
	b = m.StepsLeft
	if oY == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	kF = e2 + 1
	if kF < 0 {
		goto bf
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if e2 == o1 {
		goto bg
	}
	kG = kF
bh:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = kG
	o4 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	o5 = 226
	*(*uint8)(unsafe.Add(a, uint32(o4+e2))) = uint8(o5)
	o6 = *(*int32)(unsafe.Add(a, uint32(D)+184))
	e3 = o6 - 1
	*(*int32)(unsafe.Add(a, uint32(D)+184)) = e3
	o7 = *(*int32)(unsafe.Add(a, uint32(D)+180))
	if uint32(e3) <= uint32(o7) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D)+180)) = e3
N:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if b0&7 == 0 {
		goto bi
	}
	kH = 0
	ad = *(*int32)(unsafe.Add(a, uint32(e)+76))
	kI = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if base.B2i32(b0&1 == kH)|base.B2i32(uint32(kI) <= uint32(ad)) == kH {
		goto bj
	}
bk:
	pb = *(*int32)(unsafe.Add(a, uint32(e)+92))
	kJ = *(*int32)(unsafe.Add(a, uint32(pb+ad<<2)))
	if kJ&1073741824 != 0 {
		goto bl
	}
	e4 = 0
	if base.B2i32(b0&2 == e4)|(base.B2i32(b0&8 == e4)|base.B2i32(kJ&1073741823 == e4))&base.B2i32(uint32(ad) < uint32(kI)) != 0 {
		b1 = ad
		goto v
	}
	pd = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = pd + 1
	b1 = ad
v:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = b1 + 1
	n = e + 40
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+40)))
	if aC&16 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if E == ae {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if aC&7 == 0 {
		goto bm
	}
	kL = aC & 1
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+48))
	kM = int32(*(*uint16)(unsafe.Add(a, uint32(n)+42)))
	e7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aC&2 == 0 {
		goto bn
	}
	kX = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if kL != 0 {
		goto bo
	}
	fk = E
	fl = aD + E<<2
	b9 = b2
	ca = kX
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(fl)))
	if k5&1073741823 != 0 {
		goto b
	}
	if k5&1073741824 != 0 {
		goto bq
	}
	if uint32(fk) < uint32(e7) {
		fm = b9
		fn = ca
		goto R
	}
	k7 = ca + 1
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = k7
	fm = b9
	fn = k7
R:
	fo = fk + 1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = fo
	if fo != ae {
		fk = fo
		fl = fl + 4
		b9 = fm
		ca = fn
		goto bp
	}
b:
	k8 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	pg = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if k8 != pg {
		jj = k8
		goto a1
	}
	N = ei
	goto h
aC:
	G = 0
	goto g
aD:
	lQ = *(*int32)(unsafe.Add(a, uint32(fv)+52))
	I = lQ
	goto aE
S:
	G = 0
	goto g
aF:
	O = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aK + 8
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = I
	aL = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+82)) = uint16(aL)
	lR = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(lR)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aL
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	h = d + 40
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	if ai&16 == aL {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+36))
	P = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if x == P {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if ai&7 == 0 {
		goto br
	}
	fx = ai & 1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+48))
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(h)+42)))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ai&2 == 0 {
		goto bs
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if fx != 0 {
		goto bt
	}
	cz = x
	cA = aj + x<<2
	aT = aM
	aU = fJ
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = *(*int32)(unsafe.Add(a, uint32(cA)))
	if fR&1073741823 != 0 {
		goto c
	}
	if fR&1073741824 != 0 {
		goto bv
	}
	if uint32(cz) < uint32(cm) {
		cB = aT
		cC = aU
		goto T
	}
	fT = aU + 1
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = fT
	cB = aT
	cC = fT
T:
	cD = cz + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = cD
	if cD != P {
		cz = cD
		cA = cA + 4
		aT = cB
		aU = cC
		goto bu
	}
c:
	fU = *(*int32)(unsafe.Add(a, uint32(d)+76))
	lU = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if fU != lU {
		goto bw
	}
bx:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+404))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = a6
	mm = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if uint32(mm) < uint32(a6) {
		goto by
	}
	c1 = a6
bz:
	if uint32(c1) < uint32(gv) {
		goto bA
	}
	c2 = gv
bB:
	if uint32(c2) <= uint32(I) {
		goto u
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gw = c3 + 1
	if gw < 0 {
		goto w
	}
	c4 = c + 12
	mo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if c3 == mo {
		goto bC
	}
	gx = gw
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gx
	mr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ms = 0
	*(*uint8)(unsafe.Add(a, uint32(mr+c3))) = uint8(ms)
	mt = *(*int32)(unsafe.Add(a, uint32(c)+184))
	c5 = mt + 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = c5
	mu = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(mu) < uint32(c5) {
		goto bE
	}
bF:
	a7 = I
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gy = a8 + 4
	if gy < 0 {
		goto w
	}
	mv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(mv-a8) <= 3 {
		goto bH
	}
	gz = gy
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gz
	my = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mz = 178
	*(*uint8)(unsafe.Add(a, uint32(my+a8))) = uint8(mz)
	gA = *(*int32)(unsafe.Add(a, uint32(c)+184))
	mA = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(mA) < uint32(gA) {
		goto bJ
	}
bK:
	mB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gB = mB + a8
	*(*uint16)(unsafe.Add(a, uint32(gB)+1)) = uint16(a7)
	mC = int32(uint32(a7) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(gB+3))) = uint8(mC)
	gC = a7 + 1
	if c2 != gC {
		a7 = gC
		goto bG
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gD = c6 + 1
	if gD < 0 {
		goto w
	}
	mD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if c6 == mD {
		goto bL
	}
	gE = gD
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gE
	mG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mH = 226
	*(*uint8)(unsafe.Add(a, uint32(mG+c6))) = uint8(mH)
	mI = *(*int32)(unsafe.Add(a, uint32(c)+184))
	c7 = mI - 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = c7
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(c7) <= uint32(mJ) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = c7
	goto u
br:
	fw = x
	ck = aj + x<<2
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lS = *(*int32)(unsafe.Add(a, uint32(ck)))
	if lS&1073741823 != 0 {
		goto c
	}
	cl = fw + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = cl
	if cl != P {
		fw = cl
		ck = ck + 4
		goto bN
	}
	goto c
bs:
	if fx != 0 {
		goto bO
	}
	fF = x
	cr = aj + x<<2
	cs = aM
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = *(*int32)(unsafe.Add(a, uint32(cr)))
	if fG&1073741823 != 0 {
		goto c
	}
	if fG&1073741824 != 0 {
		goto bQ
	}
	fI = cs
bR:
	ct = fF + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ct
	if ct != P {
		fF = ct
		cr = cr + 4
		cs = fI
		goto bP
	}
	goto c
bO:
	cn = x
	aN = aj + x<<2
	co = aM
	cp = fy
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if fz&1073741823 != 0 {
		goto c
	}
	if uint32(cn) < uint32(cm) {
		goto bT
	}
	fB = cp
	fC = fz
bU:
	if fC&1073741824 != 0 {
		goto bV
	}
	fE = co
bW:
	cq = cn + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = cq
	if cq != P {
		cn = cq
		aN = aN + 4
		co = fE
		cp = fB
		goto bS
	}
	goto c
bT:
	fA = cp + 1
	*(*uint16)(unsafe.Add(a, uint32(h)+42)) = uint16(fA)
	lT = *(*int32)(unsafe.Add(a, uint32(aN)))
	fB = fA
	fC = lT
	goto bU
bV:
	fD = co + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = fD
	fE = fD
	goto bW
bQ:
	fH = cs + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = fH
	fI = fH
	goto bR
bt:
	cu = x
	aO = aj + x<<2
	aP = aM
	aQ = fy
	aR = fJ
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if fK&1073741823 != 0 {
		goto c
	}
	if uint32(cu) < uint32(cm) {
		goto bY
	}
	if fK&1073741824 == 0 {
		fP = aQ
		goto U
	}
	fN = aQ
bZ:
	fO = aP + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = fO
	cv = fO
	cw = fN
	cx = aR
V:
	cy = cu + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = cy
	if cy != P {
		cu = cy
		aO = aO + 4
		aP = cv
		aQ = cw
		aR = cx
		goto bX
	}
	goto c
U:
	fQ = aR + 1
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = fQ
	cv = aP
	cw = fP
	cx = fQ
	goto V
bY:
	aS = aQ + 1
	*(*uint16)(unsafe.Add(a, uint32(h)+42)) = uint16(aS)
	fL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if fL&1073741824 != 0 {
		fN = aS
		goto bZ
	}
	fM = 0
	if base.B2i32(ai&8 == fM)|base.B2i32(fL&1073741823 == fM) != 0 {
		cv = aP
		cw = aS
		cx = aR
		goto V
	}
	fP = aS
	goto U
bv:
	fS = aT + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = fS
	cB = fS
	cC = aU
	goto T
bw:
	y = fU
	ak = aK
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if uint32(fV) <= 16777215 {
		goto b1
	}
b2:
	fX = 0
	m.StepsLeft = b - 1
	Fn2962(m, c, fX, 293, fX)
	a = m.M
	b = m.StepsLeft
	goto S
b3:
	lV = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if uint32(lV) <= uint32(y) {
		goto b4
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if l8&7 != 0 {
		goto b5
	}
	f1 = 0
b6:
	Q = f1
	J = ak & -16777216
	ag = 1
	ah = 4294901760
m:
	lm = base.I64_extend_i32_u(J)<<32 | ah | base.I64_extend_i32_u(Q)<<8 | ag
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = lm
	ma = *(*int32)(unsafe.Add(a, uint32(d)+92))
	mb = *(*int32)(unsafe.Add(a, uint32(ma+y<<2)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = lm
	m.StepsLeft = b - 1
	mc = Fn3096(m, g, c, mb&1073741823, d+16)
	a = m.M
	b = m.StepsLeft
	if mc == 0 {
		goto S
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if aV&7 == 0 {
		goto b7
	}
	f2 = 0
	R = *(*int32)(unsafe.Add(a, uint32(d)+76))
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if base.B2i32(aV&1 == f2)|base.B2i32(uint32(f3) <= uint32(R)) == f2 {
		goto b8
	}
b9:
	mg = *(*int32)(unsafe.Add(a, uint32(d)+92))
	f4 = *(*int32)(unsafe.Add(a, uint32(mg+R<<2)))
	if f4&1073741824 != 0 {
		goto ca
	}
	cG = 0
	if base.B2i32(aV&2 == cG)|(base.B2i32(aV&8 == cG)|base.B2i32(f4&1073741823 == cG))&base.B2i32(uint32(R) < uint32(f3)) != 0 {
		aW = R
		goto x
	}
	mi = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = mi + 1
	aW = R
x:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aW + 1
	i = d + 40
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i)+40)))
	if al&16 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+36))
	S = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if z == S {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if al&7 == 0 {
		goto cb
	}
	f6 = al & 1
	aX = *(*int32)(unsafe.Add(a, uint32(i)+48))
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+42)))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if al&2 == 0 {
		goto cc
	}
	gi = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if f6 != 0 {
		goto cd
	}
	cW = z
	cX = am + z<<2
	a4 = aX
	a5 = gi
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cX)))
	if gr&1073741823 != 0 {
		goto d
	}
	if gr&1073741824 != 0 {
		goto cf
	}
	if uint32(cW) < uint32(cJ) {
		cY = a4
		cZ = a5
		goto W
	}
	gt = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = gt
	cY = a4
	cZ = gt
W:
	c0 = cW + 1
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = c0
	if c0 != S {
		cW = c0
		cX = cX + 4
		a4 = cY
		a5 = cZ
		goto ce
	}
d:
	gu = *(*int32)(unsafe.Add(a, uint32(d)+76))
	ml = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if gu != ml {
		y = gu
		ak = J
		goto b0
	}
	goto bx
b1:
	fW = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if uint32(fW) < 16777216 {
		goto b3
	}
	goto b2
b5:
	Q = 0
	J = ak & -16777216
	ag = 8
	ah = 4294901760
	goto m
cg:
	Q = H
	J = fW | ak&-16777216
	ag = 6
	ah = 0
	goto m
ch:
	Q = H
	J = cF | fV
	ag = 5
	ah = 0
	goto m
ci:
	l9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+82)))
	Q = 1
	J = cF | l9
	ag = 4
	ah = 0
	goto m
b4:
	lW = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if uint32(y) < uint32(lW) {
		goto cj
	}
	lY = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if uint32(y) < uint32(lY) {
		H = 2
		goto n
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(y) < uint32(lZ) {
		H = 3
		goto n
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(y) < uint32(l1) {
		goto ck
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if uint32(y) < uint32(l3) {
		H = 5
		goto n
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if uint32(y) < uint32(l4) {
		goto cl
	}
	f0 = 8
cm:
	H = f0
n:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if cE&7 == 0 {
		f1 = H
		goto b6
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(l5+y<<2)+3)))
	if l6&64 != 0 {
		goto cg
	}
	cF = ak & -16777216
	if cE&1 != 0 {
		goto cn
	}
co:
	if cE&2 != 0 {
		goto ch
	}
	Q = 6
	J = cF
	ag = 3
	ah = 4294901760
	goto m
cj:
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if lX&8 != 0 {
		goto cp
	}
	fY = 1
cq:
	H = fY
	goto n
cp:
	fY = 3
	goto cq
ck:
	l2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if l2&32 != 0 {
		goto cr
	}
	fZ = 4
cs:
	H = fZ
	goto n
cr:
	fZ = 6
	goto cs
cl:
	f0 = 7
	goto cm
cn:
	l7 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if uint32(y) < uint32(l7) {
		goto ci
	}
	goto co
b7:
	md = *(*int32)(unsafe.Add(a, uint32(d)+76))
	aW = md
	goto x
b8:
	me = int32(*(*uint16)(unsafe.Add(a, uint32(d)+82)))
	mf = me + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+82)) = uint16(mf)
	goto b9
ca:
	mh = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = mh + 1
	aW = R
	goto x
cb:
	f5 = z
	cH = am + z<<2
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mj = *(*int32)(unsafe.Add(a, uint32(cH)))
	if mj&1073741823 != 0 {
		goto d
	}
	cI = f5 + 1
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = cI
	if cI != S {
		f5 = cI
		cH = cH + 4
		goto ct
	}
	goto d
cc:
	if f6 != 0 {
		goto cu
	}
	ge = z
	cO = am + z<<2
	cP = aX
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = *(*int32)(unsafe.Add(a, uint32(cO)))
	if gf&1073741823 != 0 {
		goto d
	}
	if gf&1073741824 != 0 {
		goto cw
	}
	gh = cP
cx:
	cQ = ge + 1
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = cQ
	if cQ != S {
		ge = cQ
		cO = cO + 4
		cP = gh
		goto cv
	}
	goto d
cu:
	cK = z
	aY = am + z<<2
	cL = aX
	cM = f7
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if f8&1073741823 != 0 {
		goto d
	}
	if uint32(cK) < uint32(cJ) {
		goto cz
	}
	ga = cM
	gb = f8
cA:
	if gb&1073741824 != 0 {
		goto cB
	}
	gd = cL
cC:
	cN = cK + 1
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = cN
	if cN != S {
		cK = cN
		aY = aY + 4
		cL = gd
		cM = ga
		goto cy
	}
	goto d
cz:
	f9 = cM + 1
	*(*uint16)(unsafe.Add(a, uint32(i)+42)) = uint16(f9)
	mk = *(*int32)(unsafe.Add(a, uint32(aY)))
	ga = f9
	gb = mk
	goto cA
cB:
	gc = cL + 1
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = gc
	gd = gc
	goto cC
cw:
	gg = cP + 1
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = gg
	gh = gg
	goto cx
cd:
	cR = z
	aZ = am + z<<2
	a0 = aX
	a1 = f7
	a2 = gi
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if gj&1073741823 != 0 {
		goto d
	}
	if uint32(cR) < uint32(cJ) {
		goto cE
	}
	if gj&1073741824 == 0 {
		gp = a1
		goto X
	}
	gm = a1
cF:
	gn = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = gn
	cS = gn
	cT = gm
	cU = a2
Y:
	cV = cR + 1
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = cV
	if cV != S {
		cR = cV
		aZ = aZ + 4
		a0 = cS
		a1 = cT
		a2 = cU
		goto cD
	}
	goto d
X:
	gq = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = gq
	cS = a0
	cT = gp
	cU = gq
	goto Y
cE:
	a3 = a1 + 1
	*(*uint16)(unsafe.Add(a, uint32(i)+42)) = uint16(a3)
	gk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if gk&1073741824 != 0 {
		gm = a3
		goto cF
	}
	gl = 0
	if base.B2i32(al&8 == gl)|base.B2i32(gk&1073741823 == gl) != 0 {
		cS = a0
		cT = a3
		cU = a2
		goto Y
	}
	gp = a3
	goto X
cf:
	gs = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = gs
	cY = gs
	cZ = a5
	goto W
by:
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = a6
	mn = *(*int32)(unsafe.Add(a, uint32(g)+52))
	c1 = mn
	goto bz
bA:
	c2 = c1
	goto bB
p:
	G = 0
	goto g
w:
	mK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mL = 1
	*(*uint8)(unsafe.Add(a, uint32(mK)+74)) = uint8(mL)
	goto p
bC:
	m.StepsLeft = b - 1
	mp = Fn11124(m, c4, 1, 128)
	a = m.M
	b = m.StepsLeft
	if mp == 0 {
		goto p
	}
	mq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gx = mq + 1
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = c5
	goto bF
bH:
	m.StepsLeft = b - 1
	mw = Fn11124(m, c4, 4, 128)
	a = m.M
	b = m.StepsLeft
	if mw == 0 {
		goto p
	}
	mx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gz = mx + 4
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = gA
	goto bK
bL:
	m.StepsLeft = b - 1
	mE = Fn11124(m, c4, 1, 128)
	a = m.M
	b = m.StepsLeft
	if mE == 0 {
		goto p
	}
	mF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gE = mF + 1
	goto bM
aG:
	gF = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+25)) = uint16(gF)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 4294901760
	*(*uint8)(unsafe.Add(a, uint32(g)+27)) = uint8(gF)
	gG = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(gG)
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+6)))
	gH = mN & gG
	goto aH
Z:
	iR = 1
	oi = iQ + iR
	*(*uint16)(unsafe.Add(a, uint32(g)+50)) = uint16(oi)
	G = iR
	goto g
aa:
	iQ = 1
	goto Z
aK:
	og = m.G0
	bI = og - 16
	m.G0 = bI
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = gM
	*(*int32)(unsafe.Add(a, uint32(bI))) = da
	m.StepsLeft = b - 1
	oh = Fn10873(m, 8584077, bI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = oh
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	goto H
aI:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c8 == 0 {
		goto ab
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c8)+420))
	if gK == 0 {
		goto ab
	}
	c9 = c8
	gL = gK
	goto aJ
aL:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	goto H
cG:
	nt = m.G0
	bx = nt - 16
	m.G0 = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = gS
	*(*int32)(unsafe.Add(a, uint32(bx))) = dc
	m.StepsLeft = b - 1
	nu = Fn10873(m, 8584077, bx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = nu
	base.Wasm_trap_unreachable()
	for {
	}
y:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = U
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(U)
	di = m.G0
	f = di + -64
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = I
	*(*uint16)(unsafe.Add(a, uint32(f)+50)) = uint16(U)
	mZ = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(mZ)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = T + 8
	V = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = V
	j = di + -56
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if ao&16 == U {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+36))
	W = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if A == W {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if ao&7 == 0 {
		goto cH
	}
	gX = ao & 1
	bc = *(*int32)(unsafe.Add(a, uint32(j)+48))
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(j)+42)))
	dl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ao&2 == 0 {
		goto cI
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if gX != 0 {
		goto cJ
	}
	dy = A
	dz = ap + A<<2
	bj = bc
	bk = g9
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = *(*int32)(unsafe.Add(a, uint32(dz)))
	if hh&1073741823 != 0 {
		goto e
	}
	if hh&1073741824 != 0 {
		goto cL
	}
	if uint32(dy) < uint32(dl) {
		dA = bj
		dB = bk
		goto ac
	}
	hj = bk + 1
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = hj
	dA = bj
	dB = hj
ac:
	dC = dy + 1
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = dC
	if dC != W {
		dy = dC
		dz = dz + 4
		bj = dA
		bk = dB
		goto cK
	}
e:
	hk = *(*int32)(unsafe.Add(a, uint32(f)+44))
	m2 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if hk != m2 {
		goto cM
	}
cN:
	nb = *(*int32)(unsafe.Add(a, uint32(f)+52))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	if nc&2 != 0 {
		goto cO
	}
	hN = 16777216
cP:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = hN
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	hP = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if hP != 2 {
		goto cQ
	}
	if gH == 0 {
		goto ad
	}
	if hO != 0 {
		goto ad
	}
	hQ = 0
cR:
	nd = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(nd)
	*(*int32)(unsafe.Add(a, uint32(u))) = hQ
ad:
	m.G0 = f - -64
	bv = *(*int32)(unsafe.Add(a, uint32(o)+156))
	*(*int32)(unsafe.Add(a, uint32(d+40))) = bv
	if 268435456 <= uint32(bv) {
		goto cS
	}
	nf = *(*int32)(unsafe.Add(a, uint32(o)+160))
	if bv == nf {
		goto cT
	}
	hR = bv
cU:
	dY = hR + 1
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = dY
	if dY != 0 {
		goto cV
	}
	hS = 0
	m.StepsLeft = b - 1
	Fn10874(m, hS, hS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	gP = *(*int32)(unsafe.Add(a, uint32(an)))
	if gP == 0 {
		T = an
		goto y
	}
	db = an + 8
	gQ = gP
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = *(*int32)(unsafe.Add(a, uint32(db)))
	if gR&805306368 == 268435456 {
		goto cX
	}
cY:
	gU = gQ - 1
	if gU != 0 {
		db = db + 4
		gQ = gU
		goto cW
	}
	T = an
	goto y
cX:
	dc = gR & 268435455
	gS = *(*int32)(unsafe.Add(a, uint32(o)+276))
	if uint32(gS) <= uint32(dc) {
		goto cG
	}
	mS = *(*int32)(unsafe.Add(a, uint32(o)+272))
	gT = *(*int32)(unsafe.Add(a, uint32(mS+dc<<2)))
	mT = *(*int32)(unsafe.Add(a, uint32(gT)+8))
	*(*int32)(unsafe.Add(a, uint32(gT)+8)) = mT | 6
	goto cY
J:
	*(*int64)(unsafe.Add(a, uint32(dh))) = 0
	T = dh
	goto y
aN:
	m.StepsLeft = b - 1
	mV = Fn2612(m, gV, 8)
	a = m.M
	b = m.StepsLeft
	dg = mV
	goto aO
cH:
	gW = A
	dj = ap + A<<2
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if m0&1073741823 != 0 {
		goto e
	}
	dk = gW + 1
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = dk
	if dk != W {
		gW = dk
		dj = dj + 4
		goto cZ
	}
	goto e
cI:
	if gX != 0 {
		goto c0
	}
	g5 = A
	dq = ap + A<<2
	dr = bc
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if g6&1073741823 != 0 {
		goto e
	}
	if g6&1073741824 != 0 {
		goto c2
	}
	g8 = dr
c3:
	ds = g5 + 1
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = ds
	if ds != W {
		g5 = ds
		dq = dq + 4
		dr = g8
		goto c1
	}
	goto e
c0:
	dm = A
	bd = ap + A<<2
	dn = bc
	do = gY
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if gZ&1073741823 != 0 {
		goto e
	}
	if uint32(dm) < uint32(dl) {
		goto c5
	}
	g1 = do
	g2 = gZ
c6:
	if g2&1073741824 != 0 {
		goto c7
	}
	g4 = dn
c8:
	dp = dm + 1
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = dp
	if dp != W {
		dm = dp
		bd = bd + 4
		dn = g4
		do = g1
		goto c4
	}
	goto e
c5:
	g0 = do + 1
	*(*uint16)(unsafe.Add(a, uint32(j)+42)) = uint16(g0)
	m1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	g1 = g0
	g2 = m1
	goto c6
c7:
	g3 = dn + 1
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = g3
	g4 = g3
	goto c8
c2:
	g7 = dr + 1
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = g7
	g8 = g7
	goto c3
cJ:
	dt = A
	be = ap + A<<2
	bf = bc
	bg = gY
	bh = g9
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ha = *(*int32)(unsafe.Add(a, uint32(be)))
	if ha&1073741823 != 0 {
		goto e
	}
	if uint32(dt) < uint32(dl) {
		goto da
	}
	if ha&1073741824 == 0 {
		hf = bg
		goto ae
	}
	hd = bg
db:
	he = bf + 1
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = he
	du = he
	dv = hd
	dw = bh
af:
	dx = dt + 1
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = dx
	if dx != W {
		dt = dx
		be = be + 4
		bf = du
		bg = dv
		bh = dw
		goto c9
	}
	goto e
ae:
	hg = bh + 1
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = hg
	du = bf
	dv = hf
	dw = hg
	goto af
da:
	bi = bg + 1
	*(*uint16)(unsafe.Add(a, uint32(j)+42)) = uint16(bi)
	hb = *(*int32)(unsafe.Add(a, uint32(be)))
	if hb&1073741824 != 0 {
		hd = bi
		goto db
	}
	hc = 0
	if base.B2i32(ao&8 == hc)|base.B2i32(hb&1073741823 == hc) != 0 {
		du = bf
		dv = bi
		dw = bh
		goto af
	}
	hf = bi
	goto ae
cL:
	hi = bj + 1
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = hi
	dA = hi
	dB = bk
	goto ac
cM:
	aq = hk
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	if bl&7 == 0 {
		goto z
	}
	hl = 0
	hm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.B2i32(bl&1 == hl)|base.B2i32(uint32(hm) <= uint32(aq)) == hl {
		goto dd
	}
de:
	m5 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	hn = *(*int32)(unsafe.Add(a, uint32(m5+aq<<2)))
	if hn&1073741824 != 0 {
		goto df
	}
	dD = 0
	if base.B2i32(bl&2 == dD)|(base.B2i32(bl&8 == dD)|base.B2i32(hn&1073741823 == dD))&base.B2i32(uint32(aq) < uint32(hm)) != 0 {
		goto z
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = m7 + 1
z:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aq + 1
	k = di + -56
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	if ar&16 == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)+36))
	X = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if B == X {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if ar&7 == 0 {
		goto dg
	}
	hp = ar & 1
	bm = *(*int32)(unsafe.Add(a, uint32(k)+48))
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(k)+42)))
	dG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ar&2 == 0 {
		goto dh
	}
	hB = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if hp != 0 {
		goto di
	}
	dT = B
	dU = as + B<<2
	bt = bm
	bu = hB
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(dU)))
	if hJ&1073741823 != 0 {
		goto f
	}
	if hJ&1073741824 != 0 {
		goto dk
	}
	if uint32(dT) < uint32(dG) {
		dV = bt
		dW = bu
		goto ag
	}
	hL = bu + 1
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = hL
	dV = bt
	dW = hL
ag:
	dX = dT + 1
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = dX
	if dX != X {
		dT = dX
		dU = dU + 4
		bt = dV
		bu = dW
		goto dj
	}
f:
	hM = *(*int32)(unsafe.Add(a, uint32(f)+44))
	na = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if hM != na {
		aq = hM
		goto dc
	}
	goto cN
dd:
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	m4 = m3 + 1
	*(*uint16)(unsafe.Add(a, uint32(f)+50)) = uint16(m4)
	goto de
df:
	m6 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = m6 + 1
	goto z
dg:
	ho = B
	dE = as + B<<2
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if m8&1073741823 != 0 {
		goto f
	}
	dF = ho + 1
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = dF
	if dF != X {
		ho = dF
		dE = dE + 4
		goto dl
	}
	goto f
dh:
	if hp != 0 {
		goto dm
	}
	hx = B
	dL = as + B<<2
	dM = bm
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = *(*int32)(unsafe.Add(a, uint32(dL)))
	if hy&1073741823 != 0 {
		goto f
	}
	if hy&1073741824 != 0 {
		goto do
	}
	hA = dM
dp:
	dN = hx + 1
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = dN
	if dN != X {
		hx = dN
		dL = dL + 4
		dM = hA
		goto dn
	}
	goto f
dm:
	dH = B
	bn = as + B<<2
	dI = bm
	dJ = hq
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if hr&1073741823 != 0 {
		goto f
	}
	if uint32(dH) < uint32(dG) {
		goto dr
	}
	ht = dJ
	hu = hr
ds:
	if hu&1073741824 != 0 {
		goto dt
	}
	hw = dI
du:
	dK = dH + 1
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = dK
	if dK != X {
		dH = dK
		bn = bn + 4
		dI = hw
		dJ = ht
		goto dq
	}
	goto f
dr:
	hs = dJ + 1
	*(*uint16)(unsafe.Add(a, uint32(k)+42)) = uint16(hs)
	m9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	ht = hs
	hu = m9
	goto ds
dt:
	hv = dI + 1
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = hv
	hw = hv
	goto du
do:
	hz = dM + 1
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = hz
	hA = hz
	goto dp
di:
	dO = B
	bo = as + B<<2
	bp = bm
	bq = hq
	br = hB
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bo)))
	if hC&1073741823 != 0 {
		goto f
	}
	if uint32(dO) < uint32(dG) {
		goto dw
	}
	if hC&1073741824 == 0 {
		hH = bq
		goto ah
	}
	hF = bq
dx:
	hG = bp + 1
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = hG
	dP = hG
	dQ = hF
	dR = br
ai:
	dS = dO + 1
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = dS
	if dS != X {
		dO = dS
		bo = bo + 4
		bp = dP
		bq = dQ
		br = dR
		goto dv
	}
	goto f
ah:
	hI = br + 1
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = hI
	dP = bp
	dQ = hH
	dR = hI
	goto ai
dw:
	bs = bq + 1
	*(*uint16)(unsafe.Add(a, uint32(k)+42)) = uint16(bs)
	hD = *(*int32)(unsafe.Add(a, uint32(bo)))
	if hD&1073741824 != 0 {
		hF = bs
		goto dx
	}
	hE = 0
	if base.B2i32(ar&8 == hE)|base.B2i32(hD&1073741823 == hE) != 0 {
		dP = bp
		dQ = bs
		dR = br
		goto ai
	}
	hH = bs
	goto ah
dk:
	hK = bt + 1
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = hK
	dV = hK
	dW = bu
	goto ag
cO:
	hN = nb
	goto cP
cQ:
	if hO == 0 {
		hQ = hP
		goto cR
	}
	goto E
q:
	h4 = bw
	goto aP
cS:
	ne = 1
	*(*uint8)(unsafe.Add(a, uint32(a9)+74)) = uint8(ne)
	bw = 0
	goto q
cV:
	ln = *(*int64)(unsafe.Add(a, uint32(d+8)))
	ce = *(*int64)(unsafe.Add(a, uint32(u)))
	nj = *(*int32)(unsafe.Add(a, uint32(u+8)))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(u+15))))
	nl = *(*int32)(unsafe.Add(a, uint32(o)+152))
	K = nl + dY*20
	dZ = 0
	*(*uint16)(unsafe.Add(a, uint32(K-2))) = uint16(dZ)
	*(*uint8)(unsafe.Add(a, uint32(K-4))) = uint8(nk)
	*(*int32)(unsafe.Add(a, uint32(K-8))) = dZ
	*(*int32)(unsafe.Add(a, uint32(K-16))) = nj
	nm = base.B2i32(ce&1095216660480 == 0)
	if ce&1095216660480 == 0 {
		goto dy
	}
	hT = base.I32_wrap_i64(ce)
dz:
	*(*int32)(unsafe.Add(a, uint32(K-12))) = hT
	hU = base.I32_wrap_i64(int64(uint64(ln)>>32)) & 255
	if hU != 0 {
		goto dA
	}
	hV = 0
dB:
	*(*int32)(unsafe.Add(a, uint32(K-20))) = hV
	hW = 0
	if ce&1095216660480 == 0 {
		goto dC
	}
	hX = 2
dD:
	nn = base.B2i32(hU != hW) | hX
	*(*uint8)(unsafe.Add(a, uint32(K-3))) = uint8(nn)
	hY = *(*int32)(unsafe.Add(a, uint32(o)+188))
	no = *(*int32)(unsafe.Add(a, uint32(o)+192))
	if hY == no {
		goto dE
	}
	hZ = hY
dF:
	nr = *(*int32)(unsafe.Add(a, uint32(o)+184))
	*(*int32)(unsafe.Add(a, uint32(nr+hZ<<2))) = T
	ns = *(*int32)(unsafe.Add(a, uint32(o)+188))
	h0 = 1
	*(*int32)(unsafe.Add(a, uint32(o)+188)) = ns + h0
	bw = h0
	goto q
dG:
	ni = 1
	*(*uint8)(unsafe.Add(a, uint32(a9)+73)) = uint8(ni)
	bw = 0
	goto q
cT:
	m.StepsLeft = b - 1
	ng = Fn3253(m, o+152)
	a = m.M
	b = m.StepsLeft
	if ng == 0 {
		goto dG
	}
	nh = *(*int32)(unsafe.Add(a, uint32(o)+156))
	hR = nh
	goto cU
dy:
	hT = dZ
	goto dz
dA:
	hV = base.I32_wrap_i64(ln)
	goto dB
dC:
	hX = hW
	goto dD
dH:
	h1 = *(*int32)(unsafe.Add(a, uint32(o)+156))
	if h1 != 0 {
		goto dI
	}
	h3 = 0
	m.StepsLeft = b - 1
	Fn10874(m, h3, h3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	m.StepsLeft = b - 1
	np = Fn3372(m, o+184)
	a = m.M
	b = m.StepsLeft
	if np == 0 {
		goto dH
	}
	nq = *(*int32)(unsafe.Add(a, uint32(o)+188))
	hZ = nq
	goto dF
dI:
	h2 = 1
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = h1 - h2
	*(*uint8)(unsafe.Add(a, uint32(a9)+73)) = uint8(h2)
	bw = 0
	goto q
aj:
	if id == 0 {
		G = ba
		goto g
	}
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if nE == 1 {
		goto dJ
	}
dK:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = d4
	ik = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ik != 0 {
		goto dL
	}
	il = -1
dM:
	nW = *(*int32)(unsafe.Add(a, uint32(g)+56))
	nX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nY = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if nY == d4 {
		goto dN
	}
	iI = d4
dO:
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	bG = n9 + iI<<4
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = il
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = nX
	*(*int32)(unsafe.Add(a, uint32(bG))) = nW
	oa = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = oa + 1
	iJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if iJ != 0 {
		goto dP
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bH == 0 {
		ef = c
		goto ak
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bH)+420))
	if iK == 0 {
		ef = bH
		goto ak
	}
	iL = bH
	iM = iK
dQ:
	ob = int32(*(*uint16)(unsafe.Add(a, uint32(iM)+50)))
	iO = iL
	eh = ob
dR:
	if uint32(eh) < 65535 {
		iQ = eh
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8471142
	iP = 0
	m.StepsLeft = b - 1
	Fn2962(m, iO, iP, 136, d)
	a = m.M
	b = m.StepsLeft
	G = iP
	goto g
dS:
	ic = 0
	m.StepsLeft = b - 1
	Fn10874(m, ic, ic)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	nv = *(*int32)(unsafe.Add(a, uint32(h5)+152))
	h7 = nv + by*20
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(h7)+16)))
	if uint32(h8) <= 13 {
		goto dT
	}
dU:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(h7)+17)))
	ia = int32(uint32(nw&2) >> 1)
dV:
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(ia)
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+320))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = d0
	nx = *(*int32)(unsafe.Add(a, uint32(c)+324))
	if nx == d0 {
		goto dW
	}
	ib = d0
dX:
	d1 = ib + 1
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = d1
	if d1 == 0 {
		goto dS
	}
	nA = *(*int32)(unsafe.Add(a, uint32(c)+316))
	*(*int32)(unsafe.Add(a, uint32(nA+d1<<2-4))) = by | 1610612736
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+364)))
	if nB == 0 {
		goto dY
	}
dZ:
	id = 1
	goto aj
dT:
	h9 = 1
	if h9<<(uint(h8)%32)&12800 != 0 {
		ia = h9
		goto dV
	}
	goto dU
dW:
	m.StepsLeft = b - 1
	ny = Fn1084(m, c+312, 1)
	a = m.M
	b = m.StepsLeft
	if ny != 0 {
		nz = *(*int32)(unsafe.Add(a, uint32(c)+320))
		ib = nz
		goto dX
	}
	id = 0
	goto aj
dY:
	nC = *(*int32)(unsafe.Add(a, uint32(g)+56))
	nD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+364)) = uint8(nD)
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = nC
	goto dZ
dJ:
	nF = 215
	nG = *(*int32)(unsafe.Add(a, uint32(g)+56))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ie = bz + 5
	if ie < 0 {
		goto d0
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(nJ-bz) <= 4 {
		goto d1
	}
	ig = ie
d2:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ig
	nM = 25498680
	nN = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if nN&1 != 0 {
		goto d3
	}
d4:
	nP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ih = nP + bz
	*(*int32)(unsafe.Add(a, uint32(ih)+1)) = nG
	*(*uint8)(unsafe.Add(a, uint32(ih))) = uint8(nF)
	ii = int32(*(*int8)(unsafe.Add(a, _consts[20])))
	if 0 <= ii {
		ij = ii
		goto d5
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nR = int32(*(*uint16)(unsafe.Add(a, uint32(nQ+bz)+1)))
	ij = nR + 2
d5:
	nS = int32(*(*int8)(unsafe.Add(a, _consts[21])))
	nT = *(*int32)(unsafe.Add(a, uint32(c)+184))
	d2 = nS + (nT - ij)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = d2
	nU = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(nU) < uint32(d2) {
		goto d6
	}
d7:
	d3 = 1
al:
	if d3 == 0 {
		G = ba
		goto g
	}
	goto dK
d0:
	nH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nI = 1
	*(*uint8)(unsafe.Add(a, uint32(nH)+74)) = uint8(nI)
	d3 = 0
	goto al
d1:
	m.StepsLeft = b - 1
	nK = Fn2959(m, c+12, 5)
	a = m.M
	b = m.StepsLeft
	if nK != 0 {
		nL = *(*int32)(unsafe.Add(a, uint32(c)+20))
		ig = nL + 5
		goto d2
	}
	d3 = 0
	goto al
d3:
	nO = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = nO + 1
	goto d4
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = d2
	goto d7
dL:
	nV = *(*int32)(unsafe.Add(a, uint32(ik)+60))
	il = nV
	goto dM
dN:
	v = c + 204
	im = 1
	in = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if in == 16 {
		goto d8
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if at == 0 {
		goto d9
	}
	if 67108863 < uint32(at) {
		goto ea
	}
	d6 = 1
	iq = at << 5
	ir = at
	d7 = at<<(uint(d6)%32) | base.B2i32(15 < uint32(d6<<(uint(0-base.I32_clz(iq-d6))%32)-iq))
eb:
	is = d7 << 4
	m.StepsLeft = b - 1
	it = Fn1061(m, is)
	a = m.M
	b = m.StepsLeft
	if it != 0 {
		iB = ir
		ec = in
		ed = it
		goto am
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if d8&1 != 0 {
		goto ec
	}
	n0 = 1
	*(*uint8)(unsafe.Add(a, uint32(d8)+73)) = uint8(n0)
	au = 0
r:
	if au == 0 {
		G = ba
		goto g
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+212))
	iI = n8
	goto dO
A:
	au = ee
	goto r
an:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = iH
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = iG
	ee = 1
	goto A
am:
	if iB == 0 {
		goto ed
	}
	bE = ed
	bF = ec
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pK = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(bE))) = pL
	iC = 16
	iD = bF + iC
	iE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(iD) < uint32(iE+n7<<4) {
		bE = bE + iC
		bF = iD
		goto ee
	}
	iF = iE
ef:
	m.StepsLeft = b - 1
	Fn1062(m, iF)
	a = m.M
	b = m.StepsLeft
	iG = ed
	iH = d7
	goto an
ec:
	bD = 0
	iz = d8 & -2
	n4 = *(*int32)(unsafe.Add(a, uint32(iz)+112))
	m.StepsLeft = b - 1
	iA = Fn5610(m, n4, bD, is, bD, iz)
	a = m.M
	b = m.StepsLeft
	if iA == bD {
		ee = bD
		goto A
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	n6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iB = n5
	ec = n6
	ed = iA
	goto am
ao:
	iw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if iw != 0 {
		goto eg
	}
eh:
	iG = eb
	iH = im
	goto an
ei:
	bA = 0
	iu = d5 & -2
	n2 = *(*int32)(unsafe.Add(a, uint32(iu)+112))
	m.StepsLeft = b - 1
	iv = Fn5610(m, n2, bA, 16, bA, iu)
	a = m.M
	b = m.StepsLeft
	if iv == bA {
		ee = bA
		goto A
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(c+208)))
	ea = n3
	eb = iv
	goto ao
d8:
	io = 16
	m.StepsLeft = b - 1
	ip = Fn1061(m, io)
	a = m.M
	b = m.StepsLeft
	if ip != 0 {
		ea = io
		eb = ip
		goto ao
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if d5&1 != 0 {
		goto ei
	}
	nZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d5)+73)) = uint8(nZ)
	au = 0
	goto r
ea:
	d9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if d9&1 != 0 {
		goto ej
	}
	n1 = 1
	*(*uint8)(unsafe.Add(a, uint32(d9)+74)) = uint8(n1)
	au = 0
	goto r
d9:
	ir = 0
	d7 = im
	goto eb
ej:
	m.StepsLeft = b - 1
	Fn6732(m, d9&-2)
	a = m.M
	b = m.StepsLeft
	au = 0
	goto r
eg:
	bB = eb
	bC = ea
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pI = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = pJ
	ix = 16
	iy = bC + ix
	if uint32(iy) < uint32(ea+iw<<4) {
		bB = bB + ix
		bC = iy
		goto ek
	}
	goto eh
ed:
	iF = ec
	goto ef
ak:
	iN = *(*int32)(unsafe.Add(a, uint32(ef)+400))
	eg = *(*int32)(unsafe.Add(a, uint32(iN)+460))
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+52)))
	switch oc {
	case 0:
		goto el
	case 1:
		goto em
	case 2:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	iL = c
	iM = iJ
	goto dQ
B:
	of = *(*int32)(unsafe.Add(a, uint32(iN)+388))
	iO = ef
	eh = of
	goto dR
em:
	oe = *(*int32)(unsafe.Add(a, uint32(eg)+48))
	if oe == -1 {
		goto aa
	}
	goto B
el:
	od = *(*int32)(unsafe.Add(a, uint32(eg)+40))
	if od != 0 {
		goto B
	}
	goto aa
aV:
	N = 1
	goto h
aW:
	iU = C
	ej = ax + C<<2
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	on = *(*int32)(unsafe.Add(a, uint32(ej)))
	if on&1073741823 != 0 {
		goto a
	}
	ek = iU + 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = ek
	if ek != Z {
		iU = ek
		ej = ej + 4
		goto en
	}
	goto a
aX:
	if iV != 0 {
		goto eo
	}
	i3 = C
	eq = ax + C<<2
	er = bK
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if i4&1073741823 != 0 {
		goto a
	}
	if i4&1073741824 != 0 {
		goto eq
	}
	i6 = er
er:
	es = i3 + 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = es
	if es != Z {
		i3 = es
		eq = eq + 4
		er = i6
		goto ep
	}
	goto a
eo:
	em = C
	bL = ax + C<<2
	en = bK
	eo = iW
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bL)))
	if iX&1073741823 != 0 {
		goto a
	}
	if uint32(em) < uint32(el) {
		goto et
	}
	iZ = eo
	i0 = iX
eu:
	if i0&1073741824 != 0 {
		goto ev
	}
	i2 = en
ew:
	ep = em + 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = ep
	if ep != Z {
		em = ep
		bL = bL + 4
		en = i2
		eo = iZ
		goto es
	}
	goto a
et:
	iY = eo + 1
	*(*uint16)(unsafe.Add(a, uint32(l)+42)) = uint16(iY)
	oo = *(*int32)(unsafe.Add(a, uint32(bL)))
	iZ = iY
	i0 = oo
	goto eu
ev:
	i1 = en + 1
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = i1
	i2 = i1
	goto ew
eq:
	i5 = er + 1
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = i5
	i6 = i5
	goto er
aY:
	et = C
	bM = ax + C<<2
	bN = bK
	bO = iW
	bP = i7
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if i8&1073741823 != 0 {
		goto a
	}
	if uint32(et) < uint32(el) {
		goto ey
	}
	if i8&1073741824 == 0 {
		jd = bO
		goto ap
	}
	jb = bO
ez:
	jc = bN + 1
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = jc
	eu = jc
	ev = jb
	ew = bP
aq:
	ex = et + 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = ex
	if ex != Z {
		et = ex
		bM = bM + 4
		bN = eu
		bO = ev
		bP = ew
		goto ex
	}
	goto a
ap:
	je = bP + 1
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = je
	eu = bN
	ev = jd
	ew = je
	goto aq
ey:
	bQ = bO + 1
	*(*uint16)(unsafe.Add(a, uint32(l)+42)) = uint16(bQ)
	i9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if i9&1073741824 != 0 {
		jb = bQ
		goto ez
	}
	ja = 0
	if base.B2i32(aw&8 == ja)|base.B2i32(i9&1073741823 == ja) != 0 {
		eu = bN
		ev = bQ
		ew = bP
		goto aq
	}
	jd = bQ
	goto ap
a0:
	jg = bR + 1
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = jg
	eA = jg
	eB = bS
	goto L
a2:
	eF = jk
	jl = eE
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+28)))
	jm = jl + ou
	jn = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	if jn != g {
		eF = jn
		jl = jm
		goto eA
	}
	jo = jm
	goto a3
M:
	if eL != 0 {
		goto eB
	}
	jL = jK
eC:
	cf = *(*int64)(unsafe.Add(a, uint32(jL)+8))
	if cf&255 == 6 {
		goto eD
	}
	lo = cf
eE:
	jM = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+11)) = uint8(jM)
	*(*uint16)(unsafe.Add(a, uint32(r)+9)) = uint16(jM)
	oA = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(oA)
	*(*int64)(unsafe.Add(a, uint32(r))) = lo
	goto i
ar:
	if uint32(jI) <= 1 {
		goto i
	}
	jK = 0
	eL = jJ
	goto M
a4:
	ow = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if ow == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	jq = -2
	jr = p * -1640531527
	if uint32(jr) <= 1 {
		goto eF
	}
	bT = jr & jq
eG:
	js = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	eG = int32(uint32(bT) >> (uint(js) % 32))
	eH = *(*int32)(unsafe.Add(a, uint32(ay+eG<<2)))
	if eH == 0 {
		goto i
	}
	jt = 32 - js
	if ay != 0 {
		goto eH
	}
	ju = 0
eI:
	jv = ay + ju<<2
	if bT == eH&-2 {
		goto eJ
	}
eK:
	jx = -1
	jy = int32(int64(jx<<(uint(jt)%32)) ^ int64(jx))
	jz = jy & (eG + 1)
	jA = *(*int32)(unsafe.Add(a, uint32(ay+jz<<2)))
	if jA == 0 {
		goto i
	}
	eI = 2
	eJ = jz
	eK = jA
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bT == eK&-2 {
		goto eM
	}
eN:
	jC = (eI + eJ) & jy
	jD = *(*int32)(unsafe.Add(a, uint32(ay+jC<<2)))
	if jD != 0 {
		eI = eI + 1
		eJ = jC
		eK = jD
		goto eL
	}
	goto i
eF:
	bT = jq
	goto eG
eH:
	ju = int32(1) << (uint(jt) % 32)
	goto eI
eJ:
	jw = jv + eG<<4
	ox = *(*int32)(unsafe.Add(a, uint32(jw)))
	if p == ox {
		jI = eH
		jJ = jw
		goto ar
	}
	goto eK
eM:
	jB = jv + eJ<<4
	oy = *(*int32)(unsafe.Add(a, uint32(jB)))
	if p == oy {
		jI = eK
		jJ = jB
		goto ar
	}
	goto eN
eB:
	jL = eL
	goto eC
eD:
	lo = cf&72057589743025920 | base.I64_extend_i32_u(jo+int32(uint32(base.I32_wrap_i64(cf))>>16))&65535<<16 | 6
	goto eE
O:
	j8 = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+9)) = uint16(j8)
	oH = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(oH)
	*(*uint8)(unsafe.Add(a, uint32(r)+11)) = uint8(j8)
	if eT != 0 {
		goto eO
	}
	j9 = j7
eP:
	pM = *(*int64)(unsafe.Add(a, uint32(j9)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = pM
	goto P
as:
	if uint32(j5) < 2 {
		goto k
	}
	j7 = 0
	eT = j6
	goto O
a6:
	oD = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if oD == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	jN = -2
	jO = p * -1640531527
	if uint32(jO) <= 1 {
		goto eQ
	}
	bV = jO & jN
eR:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	eO = int32(uint32(bV) >> (uint(jP) % 32))
	eP = *(*int32)(unsafe.Add(a, uint32(aA+eO<<2)))
	if eP == 0 {
		goto k
	}
	jQ = 32 - jP
	if aA != 0 {
		goto eS
	}
	jR = 0
eT:
	jS = aA + jR<<2
	if bV == eP&-2 {
		goto eU
	}
eV:
	jU = -1
	jV = int32(int64(jU<<(uint(jQ)%32)) ^ int64(jU))
	jW = jV & (eO + 1)
	jX = *(*int32)(unsafe.Add(a, uint32(aA+jW<<2)))
	if jX == 0 {
		goto k
	}
	eQ = 2
	eR = jW
	eS = jX
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bV == eS&-2 {
		goto eX
	}
eY:
	jZ = (eQ + eR) & jV
	j0 = *(*int32)(unsafe.Add(a, uint32(aA+jZ<<2)))
	if j0 != 0 {
		eQ = eQ + 1
		eR = jZ
		eS = j0
		goto eW
	}
	goto k
eQ:
	bV = jN
	goto eR
eS:
	jR = int32(1) << (uint(jQ) % 32)
	goto eT
eU:
	jT = jS + eO<<4
	oE = *(*int32)(unsafe.Add(a, uint32(jT)))
	if p == oE {
		j5 = eP
		j6 = jT
		goto as
	}
	goto eV
eX:
	jY = jS + eR<<4
	oF = *(*int32)(unsafe.Add(a, uint32(jY)))
	if p == oF {
		j5 = eS
		j6 = jY
		goto as
	}
	goto eY
eO:
	j9 = eT
	goto eP
a8:
	oJ = *(*int32)(unsafe.Add(a, uint32(az)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = oJ
	pN = *(*int64)(unsafe.Add(a, uint32(az)+16))
	*(*int64)(unsafe.Add(a, uint32(r))) = pN
	goto P
a9:
	pO = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = pO
	goto ba
bb:
	eV = kc
	kd = eU
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+28)))
	ke = kd + oO
	kf = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	if kf != eD {
		eV = kf
		kd = ke
		goto eZ
	}
	kg = ke
	goto bc
Q:
	if e1 != 0 {
		goto e0
	}
	kD = kC
e1:
	cg = *(*int64)(unsafe.Add(a, uint32(kD)+8))
	if cg&255 == 6 {
		goto e2
	}
	lp = cg
e3:
	kE = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+11)) = uint8(kE)
	*(*uint16)(unsafe.Add(a, uint32(L)+9)) = uint16(kE)
	oU = 1
	*(*uint8)(unsafe.Add(a, uint32(L)+8)) = uint8(oU)
	*(*int64)(unsafe.Add(a, uint32(L))) = lp
	goto j
at:
	if uint32(kA) <= 1 {
		goto j
	}
	kC = 0
	e1 = kB
	goto Q
bd:
	oQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if oQ == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ki = -2
	kj = p * -1640531527
	if uint32(kj) <= 1 {
		goto e4
	}
	bX = kj & ki
e5:
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	eW = int32(uint32(bX) >> (uint(kk) % 32))
	eX = *(*int32)(unsafe.Add(a, uint32(aB+eW<<2)))
	if eX == 0 {
		goto j
	}
	kl = 32 - kk
	if aB != 0 {
		goto e6
	}
	km = 0
e7:
	kn = aB + km<<2
	if bX == eX&-2 {
		goto e8
	}
e9:
	kp = -1
	kq = int32(int64(kp<<(uint(kl)%32)) ^ int64(kp))
	kr = kq & (eW + 1)
	ks = *(*int32)(unsafe.Add(a, uint32(aB+kr<<2)))
	if ks == 0 {
		goto j
	}
	eY = 2
	eZ = kr
	e0 = ks
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bX == e0&-2 {
		goto fb
	}
fc:
	ku = (eY + eZ) & kq
	kv = *(*int32)(unsafe.Add(a, uint32(aB+ku<<2)))
	if kv != 0 {
		eY = eY + 1
		eZ = ku
		e0 = kv
		goto fa
	}
	goto j
e4:
	bX = ki
	goto e5
e6:
	km = int32(1) << (uint(kl) % 32)
	goto e7
e8:
	ko = kn + eW<<4
	oR = *(*int32)(unsafe.Add(a, uint32(ko)))
	if p == oR {
		kA = eX
		kB = ko
		goto at
	}
	goto e9
fb:
	kt = kn + eZ<<4
	oS = *(*int32)(unsafe.Add(a, uint32(kt)))
	if p == oS {
		kA = e0
		kB = kt
		goto at
	}
	goto fc
e0:
	kD = e1
	goto e1
e2:
	lp = cg&72057589743025920 | base.I64_extend_i32_u(kg+int32(uint32(base.I32_wrap_i64(cg))>>16))&65535<<16 | 6
	goto e3
bf:
	oZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	o0 = 1
	*(*uint8)(unsafe.Add(a, uint32(oZ)+74)) = uint8(o0)
	goto l
bg:
	m.StepsLeft = b - 1
	o2 = Fn11124(m, D+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if o2 == 0 {
		goto l
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	kG = o3 + 1
	goto bh
bi:
	o8 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	b1 = o8
	goto v
bj:
	o9 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+82)))
	pa = o9 + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+82)) = uint16(pa)
	goto bk
bl:
	pc = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = pc + 1
	b1 = ad
	goto v
bm:
	kK = E
	e5 = aD + E<<2
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pe = *(*int32)(unsafe.Add(a, uint32(e5)))
	if pe&1073741823 != 0 {
		goto b
	}
	e6 = kK + 1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = e6
	if e6 != ae {
		kK = e6
		e5 = e5 + 4
		goto fd
	}
	goto b
bn:
	if kL != 0 {
		goto fe
	}
	kT = E
	fc = aD + E<<2
	fd = b2
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kU = *(*int32)(unsafe.Add(a, uint32(fc)))
	if kU&1073741823 != 0 {
		goto b
	}
	if kU&1073741824 != 0 {
		goto fg
	}
	kW = fd
fh:
	fe = kT + 1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = fe
	if fe != ae {
		kT = fe
		fc = fc + 4
		fd = kW
		goto ff
	}
	goto b
fe:
	e8 = E
	b3 = aD + E<<2
	e9 = b2
	fa = kM
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kN = *(*int32)(unsafe.Add(a, uint32(b3)))
	if kN&1073741823 != 0 {
		goto b
	}
	if uint32(e8) < uint32(e7) {
		goto fj
	}
	kP = fa
	kQ = kN
fk:
	if kQ&1073741824 != 0 {
		goto fl
	}
	kS = e9
fm:
	fb = e8 + 1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = fb
	if fb != ae {
		e8 = fb
		b3 = b3 + 4
		e9 = kS
		fa = kP
		goto fi
	}
	goto b
fj:
	kO = fa + 1
	*(*uint16)(unsafe.Add(a, uint32(n)+42)) = uint16(kO)
	pf = *(*int32)(unsafe.Add(a, uint32(b3)))
	kP = kO
	kQ = pf
	goto fk
fl:
	kR = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kR
	kS = kR
	goto fm
fg:
	kV = fd + 1
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kV
	kW = kV
	goto fh
bo:
	ff = E
	b4 = aD + E<<2
	b5 = b2
	b6 = kM
	b7 = kX
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = *(*int32)(unsafe.Add(a, uint32(b4)))
	if kY&1073741823 != 0 {
		goto b
	}
	if uint32(ff) < uint32(e7) {
		goto fo
	}
	if kY&1073741824 == 0 {
		k3 = b6
		goto au
	}
	k1 = b6
fp:
	k2 = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = k2
	fg = k2
	fh = k1
	fi = b7
av:
	fj = ff + 1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = fj
	if fj != ae {
		ff = fj
		b4 = b4 + 4
		b5 = fg
		b6 = fh
		b7 = fi
		goto fn
	}
	goto b
au:
	k4 = b7 + 1
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = k4
	fg = b5
	fh = k3
	fi = k4
	goto av
fo:
	b8 = b6 + 1
	*(*uint16)(unsafe.Add(a, uint32(n)+42)) = uint16(b8)
	kZ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if kZ&1073741824 != 0 {
		k1 = b8
		goto fp
	}
	k0 = 0
	if base.B2i32(aC&8 == k0)|base.B2i32(kZ&1073741823 == k0) != 0 {
		fg = b5
		fh = b8
		fi = b7
		goto av
	}
	k3 = b8
	goto au
bq:
	k6 = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = k6
	fm = k6
	fn = ca
	goto R
az:
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if pj == 0 {
		goto s
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	if pk != 0 {
		goto E
	}
	pl = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+272)) = uint8(pl)
	*(*int64)(unsafe.Add(a, uint32(l0)+264)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+256)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = 4294967296
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = pm
	s = l0 + 236
	pn = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if pn&-3 == 0 {
		goto fq
	}
	fr = *(*int32)(unsafe.Add(a, uint32(s)))
	ld = *(*int32)(unsafe.Add(a, uint32(fr)+184))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if le == 0 {
		w = fr
		goto aw
	}
	lf = fr
	lg = le
	lh = ld
fr:
	px = *(*int32)(unsafe.Add(a, uint32(s)+4))
	li = 1
	if uint32(li) < uint32(px-li) {
		w = lf
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(lg)+16)) = base.I64_extend_i32_u(lh) | 4294967296
	py = *(*int32)(unsafe.Add(a, uint32(s)))
	w = py
aw:
	cb = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = cb
	lj = cb + 1
	if lj < 0 {
		goto fs
	}
	pB = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if cb == pB {
		goto ft
	}
	lk = lj
fu:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = lk
	pE = *(*int32)(unsafe.Add(a, uint32(w)+16))
	pF = 172
	*(*uint8)(unsafe.Add(a, uint32(pE+cb))) = uint8(pF)
	ll = *(*int32)(unsafe.Add(a, uint32(w)+184))
	pG = *(*int32)(unsafe.Add(a, uint32(w)+180))
	if uint32(pG) < uint32(ll) {
		goto fv
	}
fw:
	cc = 1
C:
	if cc == 0 {
		cd = ch
		goto o
	}
	goto aA
fq:
	po = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	pp = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	m.StepsLeft = b - 1
	q = Fn1061(m, 76)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aE + 416
	ps = *(*int32)(unsafe.Add(a, uint32(aE)+416))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ps
	*(*int32)(unsafe.Add(a, uint32(aE)+416)) = q
	if uint32(po-1) < 2 {
		goto fy
	}
	k9 = 6
fz:
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(k9)
	pt = *(*int32)(unsafe.Add(a, uint32(aE)+420))
	*(*int64)(unsafe.Add(a, uint32(q)+36)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = -1
	fp = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+24)) = uint8(fp)
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = fp
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(fp)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = pt
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = q + 44
fA:
	af = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	if af != 0 {
		goto fB
	}
	fq = q
fC:
	if fq == 0 {
		goto fD
	}
	lb = *(*int32)(unsafe.Add(a, uint32(s)))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+184))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = lc
	lf = lb
	lg = fq
	lh = lc
	goto fr
fx:
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = 1
	*(*uint8)(unsafe.Add(a, uint32(pq)+73)) = uint8(pr)
	goto fA
fy:
	k9 = 7
	goto fz
fB:
	la = *(*int32)(unsafe.Add(a, uint32(af)+32))
	if la != af+44 {
		goto fE
	}
fF:
	pu = *(*int32)(unsafe.Add(a, uint32(af)))
	pv = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pv
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	pw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fq = pw
	goto fC
fE:
	m.StepsLeft = b - 1
	Fn1062(m, la)
	a = m.M
	b = m.StepsLeft
	goto fF
fD:
	cc = 0
	goto C
fs:
	pz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	pA = 1
	*(*uint8)(unsafe.Add(a, uint32(pz)+74)) = uint8(pA)
	cc = 0
	goto C
ft:
	m.StepsLeft = b - 1
	pC = Fn2959(m, w+12, 1)
	a = m.M
	b = m.StepsLeft
	if pC != 0 {
		pD = *(*int32)(unsafe.Add(a, uint32(w)+20))
		lk = pD + 1
		goto fu
	}
	cc = 0
	goto C
fv:
	*(*int32)(unsafe.Add(a, uint32(w)+180)) = ll
	goto fw
}
func Fn4263(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var hk, F, X, d, hl, r, hm, hn, dF, dG, dH, dI, dJ, dK, cm, Y int32
	var Z, ho, hp, dL, dM, aa, ab, cn, c, co, hq, s, cp, dN, dO, hr int32
	var hs, cq, ht, hu, dP, cr, aY, dQ, aZ, dR, cs, ct, hv, dS, hw, hx int32
	var cu, hy, hz, dT, cv, a0, dU, a1, dV, cw, cx, hA, dW, hB, hC, cy int32
	var hD, hE, dX, cz, a2, dY, a3, dZ, cA, cB, hF, d0, hG, hH, cC, hI int32
	var hJ, d1, cD, a4, d2, a5, d3, cE, cF, hK, d4, hL, hM, cG, hN, hO int32
	var d5, cH, a6, d6, a7, d7, cI, cJ, hP, hQ, hR, d8, d9, ea, eb, cK int32
	var as, a8, a9, ec, at, hS, hT, ed, ba, ee, bb, ef, cL, cM, hU, hV int32
	var hW, eg, cN, cO, ac, eh, w, ei, hX, ej, cP, ek, cQ, cR, el, hY int32
	var hZ, h0, em, en, h1, bc, bd, ad, l, h2, cS, h3, h4, eo, ep, eq int32
	var er, h5, h6, es, cT, be, et, bf, eu, bg, bh, bi, G, au, h7, h8 int32
	var cU, h9, ia, ev, cV, bj, ew, bk, ex, bl, bm, cW, ae, bn, ib, ic int32
	var cX, id, ie, ey, cY, bo, ez, bp, eA, cZ, c0, ig, bq, ih, ii, af int32
	var eB, ij, ik, c1, il, im, eC, c2, br, eD, bs, eE, c3, c4, in, eF int32
	var bt, x, H, i, eG, ag, ah, ai, bu, io, ip, eH, eI, aj, I, av int32
	var bv, eJ, c5, eK, eL, iq, c6, eM, eN, eO, eP, aw, ax, eQ, ay, az int32
	var ir, eR, bw, bx, by, bz, eS, eT, c7, eU, eV, is, eW, eX, eY, eZ int32
	var e0, it, e1, e2, e3, e4, e5, J, K, aA, c8, e6, e7, iu, e8, iv int32
	var iw, e9, fa, fb, fc, fd, bA, c9, fe, ff, fg, L, ix, iy, fh, fi int32
	var fj, fk, fl, bB, bC, fm, da, db, fn, fo, bD, iz, iA, iB, iC, iD int32
	var fp, fq, iE, iF, fr, fs, ft, iG, iH, dc, iI, iJ, fu, dd, bE, fv int32
	var bF, fw, de, df, iK, iL, iM, iN, iO, iP, iQ, fx, fy, iR, iS, fz int32
	var fA, fB, iT, aB, bG, iU, iV, fC, iW, fD, fE, fF, fG, iX, iY, fH int32
	var dg, bH, fI, bI, fJ, dh, di, iZ, i0, i1, i2, i3, fK, fL, fM, i4 int32
	var aC, bJ, i5, i6, fN, i7, fO, fP, fQ, fR, i8, i9, fS, dj, bK, fT int32
	var bL, fU, dk, dl, ja, jb, fV, fW, jc, aD, bM, jd, je, fX, jf, fY int32
	var fZ, f0, f1, jg, jh, f2, dm, bN, f3, bO, f4, dn, do, ji, f5, jj int32
	var y, dp, f6, ak, f7, jk, f8, N, f9, z, dq, jl, jm, ga, jn, bP int32
	var gb, bQ, O, bR, jo, gc, dr, gd, ge, aE, aF, gf, aG, aH, jp, gg int32
	var A, p, al, gh, aI, aJ, gi, aK, aL, bS, ds, dt, gj, gk, gl, gm int32
	var gn, du, gp, gq, e, P, jq, am, jr, n, aM, aN, Q, bT, h, js int32
	var gr, dv, gs, gt, bU, bV, gu, bW, bX, jt, gv, o, g, j, gw, R int32
	var bY, gx, bZ, b0, S, ju, dw, gy, gz, b1, b2, gA, aO, aP, jv, gB int32
	var gC, gD, gE, gF, gG, T, q, B, U, aQ, V, gH, gI, gJ, gK, gL int32
	var b3, b4, gM, aR, aS, an, aT, ao, ap, aU, aV, dx, gN, W, aq, b5 int32
	var jw, dy, dz, b6, b7, gO, C, ar, jx, gP, gQ, gR, jy, gS, gT, gU int32
	var gV, gW, gX, gY, b8, b9, gZ, ca, cb, cc, cd, ce, t, D, E, u int32
	var jz, k, v, jA, jB, jC, jD, jE, dA, jF, jG, g0, dB, cf, g1, cg int32
	var g2, dC, dD, jH, jI, jJ, jK, g3, g4, jL, jM, g5, g6, g7, g8, ch int32
	var g9, jN, ha, hb, jO, dE, ci, cj, jP, jQ, hc, jR, hd, he, hf, hg int32
	var hh, aW, aX, jS, jT, hi, hj, ck, cl, jU, b int32
	_, _ = jk, jw
	hk = m.G0
	F = hk - 16
	m.G0 = F
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if X < d {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	co = d + 1
al:
	hq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(hq)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = co
	s = 2097152
	cp = co
am:
	dN = int32(*(*int8)(unsafe.Add(a, uint32(l0)+40)))
	if l1|base.B2i32(0 <= dN) != 0 {
		goto an
	}
	switch s - 33 {
	case 0, 2, 4, 5, 11, 12, 25, 26, 27, 28, 29, 31, 63, 93:
		goto ao
	default:
	}
an:
	if dN&-112 == 0 {
		goto ap
	}
aq:
	switch s - 36 {
	case 0, 4, 5, 6, 7, 10, 11, 27, 55, 56, 57, 58, 87, 88, 89:
		goto ar
	default:
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if i1 != 0 {
		goto as
	}
	i2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(i2)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	i3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(i3)
	fK = -1
	if 65535 < uint32(s) {
		goto at
	}
	fL = fK
au:
	if s == 2097152 {
		goto av
	}
	fM = fL
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fM + cp
	b = 0
a:
	m.G0 = F + 16
	m.StepsLeft = f
	return b
C:
	if g8&144|g9&1 != 0 {
		goto ax
	}
	if base.B2i32(ch != 95)&base.B2i32(9 < uint32(ch-48))|l1 != 0 {
		b = 92
		goto a
	}
	jO = m.G0
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ci = dE + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ci < cj {
		goto ay
	}
	jU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(jU)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cj + 1
g:
	b = ch & 31
	goto a
ao:
	iT = m.G0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aB < bG {
		goto az
	}
	iZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(iZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bG + 1
h:
	b = s
	goto a
aA:
	if c < d {
		goto aB
	}
	iK = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(iK)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
i:
	m.StepsLeft = f - 1
	iL = Fn4270(m, l0, F+8)
	a = m.M
	f = m.StepsLeft
	if iL != 0 {
		goto aC
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if iN&144 != 0 {
		goto D
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if iO&1 != 0 {
		goto D
	}
	b = 117
	goto a
aD:
	if c < d {
		goto aE
	}
	in = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(in)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
j:
	eF = 0
	bt = m.G0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	eG = 1
	ag = i + eG
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	eH = io | base.B2i32(ip&144 != eF)
	if eH&eG != 0 {
		goto aF
	}
	c7 = x - 48
	if 10 <= uint32(c7) {
		goto aG
	}
	eV = c7
aH:
	if i <= H {
		goto aI
	}
	if uint32(bu) <= uint32(bt) {
		goto aJ
	}
	e0 = 1
	if ah&e0 != 0 {
		J = x
		K = H
		aA = e0
		goto k
	}
	it = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(it)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = i
	e1 = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e1
	e2 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e2
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(e2)
	e3 = -1
	if 65535 < uint32(x) {
		goto aK
	}
	e4 = e3
aL:
	if x == 2097152 {
		goto aM
	}
	e5 = e4
aN:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e5 + H
	J = e1
	K = i
	aA = 1
k:
	c8 = J - 48
	if 10 <= uint32(c8) {
		goto aO
	}
	e7 = c8
aP:
	if i <= K {
		goto aQ
	}
	if uint32(bu) <= uint32(bt) {
		goto aR
	}
	if aA&1 != 0 {
		goto l
	}
	iw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(iw)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	e9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e9
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(e9)
	fa = -1
	if 65535 < uint32(J) {
		goto aS
	}
	fb = fa
aT:
	if J == 2097152 {
		goto aU
	}
	fc = fb
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fc + K
l:
	fd = eV<<4 + e7
aW:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = fd
	fo = 1
aX:
	bD = fo
m:
	if bD != 0 {
		goto aY
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if iA&144 != 0 {
		goto E
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if iB&1 != 0 {
		goto E
	}
	b = 120
	goto a
F:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if hY&144 == 0 {
		goto aZ
	}
a0:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if h0 != 0 {
		goto a1
	}
	em = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(em)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 9
	en = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(en)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - en
	b = em
	goto a
a2:
	if c < d {
		goto a3
	}
	el = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(el)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
	b = el
	goto a
a4:
	if d <= c {
		goto a5
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	ea = 0
	eb = d8 | base.B2i32(d9&144 != ea)
	cK = 1
	as = c + cK
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a8+c<<(uint(cK)%32)))))
	if base.B2i32(eb&cK == ea)|base.B2i32(d <= as)|base.B2i32(a9&64512 != 55296) != 0 {
		at = a9
		goto G
	}
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(a8+as<<1))))
	if ec&64512 != 56320 {
		at = a9
		goto G
	}
	at = a9<<10 + ec - 56613888
G:
	if 25 < uint32(at&-33-65) {
		g8 = d9
		ch = at
		g9 = d8
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = as
	if as < d {
		goto a6
	}
	hU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(hU)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
n:
	b = at & 31
	goto a
a7:
	if c < d {
		goto a8
	}
	hP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(hP)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
	b = 11
	goto a
a9:
	if c < d {
		goto ba
	}
	hK = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(hK)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
	b = 9
	goto a
bb:
	if c < d {
		goto bc
	}
	hF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(hF)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
	b = 13
	goto a
bd:
	if c < d {
		goto be
	}
	hA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(hA)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
	b = 10
	goto a
bf:
	if c < d {
		goto bg
	}
	hv = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(hv)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
	b = 12
	goto a
ak:
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	r = base.B2i32(uint32(hl) <= uint32(F))
	if r == 0 {
		goto bh
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cm = 1
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(dK+X<<(uint(cm)%32)))))
	Z = X + cm
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	dL = 0
	if (ho|base.B2i32(hp&144 != dL))&cm == dL {
		aa = Y
		ab = Z
		goto e
	}
	if d <= Z {
		aa = Y
		ab = Z
		goto e
	}
	if Y&64512 != 55296 {
		aa = Y
		ab = Z
		goto e
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(dK+Z<<1))))
	if dM&64512 != 56320 {
		aa = Y
		ab = Z
		goto e
	}
	aa = Y<<10 + dM - 56613888
	ab = X + 2
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ab
	cn = aa
	c = ab
bi:
	switch cn - 48 {
	case 0:
		goto a2
	case 1, 2, 3, 4, 5, 6, 7:
		goto F
	default:
		s = cn
		cp = c
		goto am
	case 51:
		goto a4
	case 54:
		goto bf
	case 62:
		goto bd
	case 66:
		goto bb
	case 68:
		goto a9
	case 69:
		goto aA
	case 70:
		goto a7
	case 72:
		goto aD
	}
bh:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if hm == 1 {
		goto bj
	}
	dF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dF
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(dF)
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	dH = -1
	if 65535 < uint32(dG) {
		goto bk
	}
	dI = dH
bl:
	if dG == 2097152 {
		goto bm
	}
	dJ = dI
bn:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dJ + X
	co = d
	goto al
bj:
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cn = hn
	c = X
	goto bi
bk:
	dI = -2
	goto bl
bm:
	dJ = dH
	goto bn
bg:
	if r == 0 {
		goto bo
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	dP = 0
	cr = 1
	aY = c + cr
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(dQ+c<<(uint(cr)%32)))))
	if base.B2i32((ht|base.B2i32(hu&144 != dP))&cr == dP)|base.B2i32(d <= aY)|base.B2i32(aZ&64512 != 55296) != 0 {
		cs = aZ
		ct = aY
		goto H
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(dQ+aY<<1))))
	if dR&64512 != 56320 {
		cs = aZ
		ct = aY
		goto H
	}
	cs = aZ<<10 + dR - 56613888
	ct = c + 2
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cs
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ct
	b = 12
	goto a
bo:
	dO = 12
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if hr != 0 {
		b = dO
		goto a
	}
	hs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(hs)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cq
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cq)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - cq
	b = dO
	goto a
be:
	if r == 0 {
		goto bp
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	dT = 0
	cv = 1
	a0 = c + cv
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(dU+c<<(uint(cv)%32)))))
	if base.B2i32((hy|base.B2i32(hz&144 != dT))&cv == dT)|base.B2i32(d <= a0)|base.B2i32(a1&64512 != 55296) != 0 {
		cw = a1
		cx = a0
		goto I
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(dU+a0<<1))))
	if dV&64512 != 56320 {
		cw = a1
		cx = a0
		goto I
	}
	cw = a1<<10 + dV - 56613888
	cx = c + 2
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cw
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cx
	b = 10
	goto a
bp:
	dS = 10
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if hw != 0 {
		b = dS
		goto a
	}
	hx = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(hx)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	cu = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cu
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cu)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - cu
	b = dS
	goto a
bc:
	if r == 0 {
		goto bq
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	dX = 0
	cz = 1
	a2 = c + cz
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(dY+c<<(uint(cz)%32)))))
	if base.B2i32((hD|base.B2i32(hE&144 != dX))&cz == dX)|base.B2i32(d <= a2)|base.B2i32(a3&64512 != 55296) != 0 {
		cA = a3
		cB = a2
		goto J
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(dY+a2<<1))))
	if dZ&64512 != 56320 {
		cA = a3
		cB = a2
		goto J
	}
	cA = a3<<10 + dZ - 56613888
	cB = c + 2
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cA
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cB
	b = 13
	goto a
bq:
	dW = 13
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if hB != 0 {
		b = dW
		goto a
	}
	hC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(hC)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	cy = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cy
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cy)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - cy
	b = dW
	goto a
ba:
	if r == 0 {
		goto br
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	d1 = 0
	cD = 1
	a4 = c + cD
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(d2+c<<(uint(cD)%32)))))
	if base.B2i32((hI|base.B2i32(hJ&144 != d1))&cD == d1)|base.B2i32(d <= a4)|base.B2i32(a5&64512 != 55296) != 0 {
		cE = a5
		cF = a4
		goto K
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(d2+a4<<1))))
	if d3&64512 != 56320 {
		cE = a5
		cF = a4
		goto K
	}
	cE = a5<<10 + d3 - 56613888
	cF = c + 2
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cE
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cF
	b = 9
	goto a
br:
	d0 = 9
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if hG != 0 {
		b = d0
		goto a
	}
	hH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(hH)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	cC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cC
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cC)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - cC
	b = d0
	goto a
a8:
	if r == 0 {
		goto bs
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	d5 = 0
	cH = 1
	a6 = c + cH
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(d6+c<<(uint(cH)%32)))))
	if base.B2i32((hN|base.B2i32(hO&144 != d5))&cH == d5)|base.B2i32(d <= a6)|base.B2i32(a7&64512 != 55296) != 0 {
		cI = a7
		cJ = a6
		goto L
	}
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(d6+a6<<1))))
	if d7&64512 != 56320 {
		cI = a7
		cJ = a6
		goto L
	}
	cI = a7<<10 + d7 - 56613888
	cJ = c + 2
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cI
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cJ
	b = 11
	goto a
bs:
	d4 = 11
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if hL != 0 {
		b = d4
		goto a
	}
	hM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(hM)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	cG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cG
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cG)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - cG
	b = d4
	goto a
a5:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	g8 = hR
	ch = 2097152
	g9 = hQ
	goto C
a6:
	if r == 0 {
		goto bt
	}
	ba = c + 2
	ee = 1
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(a8+as<<(uint(ee)%32)))))
	if (eb^-1|base.B2i32(d <= ba))&ee|base.B2i32(bb&64512 != 55296) != 0 {
		cL = ba
		cM = bb
		goto M
	}
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(a8+ba<<1))))
	if ef&64512 != 56320 {
		cL = ba
		cM = bb
		goto M
	}
	cL = c + 3
	cM = bb<<10 + ef - 56613888
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cM
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cL
	goto n
bt:
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if hS != 0 {
		goto n
	}
	hT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(hT)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	ed = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ed
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(ed)
	goto n
a3:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	eg = 0
	cN = hV | base.B2i32(hW&144 != eg)
	cO = 1
	ac = c + cO
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(eh+c<<(uint(cO)%32)))))
	ei = 55296
	if base.B2i32((cN^-1|base.B2i32(d <= ac)|base.B2i32(w&64512 != ei))&cO&base.B2i32(uint32(w) < 48)|cN&base.B2i32(ac < d)&base.B2i32(w&-1024 == ei) == eg)&base.B2i32(uint32(w) < 58) != 0 {
		goto F
	}
	if r == 0 {
		goto bu
	}
	if base.B2i32(cN&base.B2i32(ac < d) == 0)|base.B2i32(w&64512 != 55296) != 0 {
		cQ = ac
		cR = w
		goto N
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(eh+ac<<1))))
	if ek&64512 != 56320 {
		cQ = ac
		cR = w
		goto N
	}
	cQ = c + 2
	cR = w<<10 + ek - 56613888
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cR
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cQ
	b = 0
	goto a
bu:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if hX == 0 {
		ej = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ej)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		cP = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cP
		*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cP)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - cP
		b = ej
		goto a
	}
	b = 0
	goto a
bv:
	h1 = m.G0
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bd = bc - 48
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ad < l {
		goto bw
	}
	ih = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ih)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l + 1
	af = bd
d:
	eB = af
bx:
	b = eB
	goto a
aZ:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if hZ&1 == 0 {
		goto bv
	}
	goto a0
a1:
	b = 0
	goto a
by:
	ii = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ii)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l + 1
	eB = au
	goto bx
bw:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cS = base.B2i32(uint32(h2) <= uint32(h1))
	if cS == 0 {
		goto bz
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	es = 0
	cT = 1
	be = ad + cT
	et = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(et+ad<<(uint(cT)%32)))))
	if base.B2i32((h5|base.B2i32(h6&144 != es))&cT == es)|base.B2i32(l <= be)|base.B2i32(bf&64512 != 55296) != 0 {
		bg = bf
		bh = be
		goto O
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(et+be<<1))))
	if eu&64512 != 56320 {
		bg = bf
		bh = be
		goto O
	}
	bg = bf<<10 + eu - 56613888
	bh = ad + 2
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bh
	bi = bg
	G = bh
bA:
	if bi&-8 != 48 {
		bq = bd
		goto o
	}
	au = bd<<3 + bi - 48
	if l <= G {
		goto by
	}
	if cS == 0 {
		goto bB
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	ev = 0
	cV = 1
	bj = G + cV
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(ew+G<<(uint(cV)%32)))))
	if base.B2i32((h9|base.B2i32(ia&144 != ev))&cV == ev)|base.B2i32(l <= bj)|base.B2i32(bk&64512 != 55296) != 0 {
		bl = bk
		bm = bj
		goto P
	}
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(ew+bj<<1))))
	if ex&64512 != 56320 {
		bl = bk
		bm = bj
		goto P
	}
	bl = bk<<10 + ex - 56613888
	bm = G + 2
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bm
	cW = bl
	ae = bm
bC:
	if base.B2i32(cW&-8 != 48)|base.B2i32(31 < uint32(au)) != 0 {
		bq = au
		goto o
	}
	bn = au<<3 + cW - 48
	if ae < l {
		goto bD
	}
	ig = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ig)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l + 1
	bq = bn
o:
	af = bq
	goto d
bz:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if h3 != 0 {
		goto bE
	}
	h4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(h4)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	eo = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eo
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(eo)
	ep = -1
	if 65535 < uint32(bc) {
		goto bF
	}
	eq = ep
bG:
	if bc == 2097152 {
		goto bH
	}
	er = eq
bI:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = er + ad
	af = bd
	goto d
bE:
	bi = bc
	G = ad
	goto bA
bF:
	eq = -2
	goto bG
bH:
	er = ep
	goto bI
bB:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if h7 == 0 {
		h8 = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(h8)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		cU = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cU
		*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cU)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G - cU
		af = au
		goto d
	}
	cW = bi
	ae = G
	goto bC
bD:
	if cS == 0 {
		goto bJ
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	ey = 0
	cY = 1
	bo = ae + cY
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(ez+ae<<(uint(cY)%32)))))
	if base.B2i32((id|base.B2i32(ie&144 != ey))&cY == ey)|base.B2i32(l <= bo)|base.B2i32(bp&64512 != 55296) != 0 {
		cZ = bo
		c0 = bp
		goto Q
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ez+bo<<1))))
	if eA&64512 != 56320 {
		cZ = bo
		c0 = bp
		goto Q
	}
	cZ = ae + 2
	c0 = bp<<10 + eA - 56613888
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cZ
	af = bn
	goto d
bJ:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ib != 0 {
		bq = bn
		goto o
	}
	ic = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ic)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	cX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cX
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cX)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ae - cX
	af = bn
	goto d
aE:
	if r == 0 {
		goto bK
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	eC = 0
	c2 = 1
	br = c + c2
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(eD+c<<(uint(c2)%32)))))
	if base.B2i32((il|base.B2i32(im&144 != eC))&c2 == eC)|base.B2i32(d <= br)|base.B2i32(bs&64512 != 55296) != 0 {
		c3 = bs
		c4 = br
		goto R
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(eD+br<<1))))
	if eE&64512 != 56320 {
		c3 = bs
		c4 = br
		goto R
	}
	c3 = bs<<10 + eE - 56613888
	c4 = c + 2
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c3
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c4
	goto j
bK:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ij != 0 {
		goto j
	}
	ik = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ik)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	c1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(c1)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - c1
	goto j
p:
	fe = -1
	if 65535 < uint32(x) {
		goto bL
	}
	ff = fe
bM:
	if x == 2097152 {
		goto bN
	}
	fg = ff
bO:
	L = fg + H
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = L
	ix = base.B2i32(L < i)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ix)
	if L < i {
		goto bP
	}
	fn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fn)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	bD = fn
	goto m
aF:
	eI = 2
	aj = x
	I = H
	av = ah
	bv = ah
	eJ = eF
bQ:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	c5 = aj - 48
	if 10 <= uint32(c5) {
		goto bR
	}
	eL = c5
bS:
	if I < i {
		goto bT
	}
	ir = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ir)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ag
	eR = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eR
	bw = eR
	bx = ag
	by = av
	bz = bv
q:
	eS = eL + eJ<<4
	eT = eI - 1
	if eT != 0 {
		eI = eT
		aj = bw
		I = bx
		av = by
		bv = bz
		eJ = eS
		goto bQ
	}
	fd = eS
	goto aW
bR:
	eK = c5 | 32
	if 6 <= uint32(eK-49) {
		bA = aj
		c9 = av
		goto p
	}
	eL = eK - 39
	goto bS
bT:
	if uint32(bt) < uint32(bu) {
		goto bU
	}
	eP = 1
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(ai+I<<(uint(eP)%32)))))
	ax = I + eP
	if i <= ax {
		goto bV
	}
	if aw&64512 != 55296 {
		ay = aw
		az = ax
		goto r
	}
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(ai+ax<<1))))
	if eQ&64512 != 56320 {
		ay = aw
		az = ax
		goto r
	}
	ay = aw<<10 + eQ - 56613888
	az = I + 2
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = az
	bw = ay
	bx = az
	by = av
	bz = bv
	goto q
bU:
	if bv&1 != 0 {
		goto bW
	}
	iq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(iq)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	c6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c6
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(c6)
	eM = -1
	if 65535 < uint32(aj) {
		goto bX
	}
	eN = eM
bY:
	if aj == 2097152 {
		goto bZ
	}
	eO = eN
b0:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eO + I
	bw = 2097152
	bx = i
	by = c6
	bz = 1
	goto q
bW:
	bw = aj
	bx = I
	by = av
	bz = 1
	goto q
bX:
	eN = -2
	goto bY
bZ:
	eO = eM
	goto b0
bV:
	ay = aw
	az = ax
	goto r
aG:
	eU = c7 | 32
	if 5 < uint32(eU-49) {
		bA = x
		c9 = ah
		goto p
	}
	eV = eU - 39
	goto aH
aI:
	is = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(is)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ag
	eW = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eW
	J = eW
	K = ag
	aA = ah
	goto k
aJ:
	eX = 1
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(ai+H<<(uint(eX)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eY
	eZ = H + eX
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = eZ
	J = eY
	K = eZ
	aA = ah
	goto k
aK:
	e4 = -2
	goto aL
aM:
	e5 = e3
	goto aN
aO:
	e6 = c8 | 32
	if 5 < uint32(e6-49) {
		bA = J
		c9 = aA
		goto p
	}
	e7 = e6 - 39
	goto aP
aQ:
	iu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(iu)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	goto l
aR:
	e8 = 1
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(ai+K<<(uint(e8)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = iv
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = K + e8
	goto l
aS:
	fb = -2
	goto aT
aU:
	fc = fa
	goto aV
bL:
	ff = -2
	goto bM
bN:
	fg = fe
	goto bO
bP:
	if uint32(bt) < uint32(bu) {
		goto b1
	}
	fl = 1
	bB = L + fl
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(ai+L<<(uint(fl)%32)))))
	if base.B2i32(eH&base.B2i32(bB < i) == 0)|base.B2i32(bC&64512 != 55296) != 0 {
		da = bC
		db = bB
		goto S
	}
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(ai+bB<<1))))
	if fm&64512 != 56320 {
		da = bC
		db = bB
		goto S
	}
	da = bC<<10 + fm - 56613888
	db = L + 2
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = da
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = db
	bD = 0
	goto m
b1:
	if c9&1 != 0 {
		fo = 0
		goto aX
	}
	iy = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(iy)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	fh = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fh
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(fh)
	fi = -1
	if 65535 < uint32(bA) {
		goto b2
	}
	fj = fi
b3:
	if bA == 2097152 {
		goto b4
	}
	fk = fj
b5:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fk + L
	bD = 0
	goto m
b2:
	fj = -2
	goto b3
b4:
	fk = fi
	goto b5
aY:
	iz = *(*int32)(unsafe.Add(a, uint32(F)+12))
	b = iz
	goto a
E:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if iC != 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	iD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(iD)
	fp = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fp)
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = iF
	fr = -1
	if 65535 < uint32(fq) {
		goto b7
	}
	fs = fr
b8:
	if fq == 2097152 {
		goto b9
	}
	ft = fs
ca:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = iE + ft
	b = fp
	goto a
b6:
	b = 0
	goto a
b7:
	fs = -2
	goto b8
b9:
	ft = fr
	goto ca
aB:
	if r == 0 {
		goto cb
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	fu = 0
	dd = 1
	bE = c + dd
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(fv+c<<(uint(dd)%32)))))
	if base.B2i32((iI|base.B2i32(iJ&144 != fu))&dd == fu)|base.B2i32(d <= bE)|base.B2i32(bF&64512 != 55296) != 0 {
		de = bF
		df = bE
		goto T
	}
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(fv+bE<<1))))
	if fw&64512 != 56320 {
		de = bF
		df = bE
		goto T
	}
	de = bF<<10 + fw - 56613888
	df = c + 2
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = de
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = df
	goto i
cb:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if iG != 0 {
		goto i
	}
	iH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(iH)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	dc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dc
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(dc)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - dc
	goto i
aC:
	iM = *(*int32)(unsafe.Add(a, uint32(F)+8))
	b = iM
	goto a
D:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if iP != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	iQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(iQ)
	fx = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fx)
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	iR = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = iS
	fz = -1
	if 65535 < uint32(fy) {
		goto cd
	}
	fA = fz
ce:
	if fy == 2097152 {
		goto cf
	}
	fB = fA
cg:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = iR + fB
	b = fx
	goto a
cc:
	b = 0
	goto a
cd:
	fA = -2
	goto ce
cf:
	fB = fz
	goto cg
az:
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(iT) < uint32(iU) {
		goto ch
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	fH = 0
	dg = 1
	bH = aB + dg
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(fI+aB<<(uint(dg)%32)))))
	if base.B2i32((iX|base.B2i32(iY&144 != fH))&dg == fH)|base.B2i32(bG <= bH)|base.B2i32(bI&64512 != 55296) != 0 {
		dh = bI
		di = bH
		goto U
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(fI+bH<<1))))
	if fJ&64512 != 56320 {
		dh = bI
		di = bH
		goto U
	}
	dh = bI<<10 + fJ - 56613888
	di = aB + 2
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dh
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = di
	goto h
ch:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if iV != 0 {
		goto h
	}
	fC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fC
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(fC)
	iW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(iW)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bG
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	fE = -1
	if 65535 < uint32(fD) {
		goto ci
	}
	fF = fE
cj:
	if fD == 2097152 {
		goto ck
	}
	fG = fF
cl:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fG + aB
	goto h
ci:
	fF = -2
	goto cj
ck:
	fG = fE
	goto cl
cm:
	if s == 99 {
		goto cn
	}
	jc = m.G0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aD < bM {
		goto co
	}
	ji = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ji)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bM + 1
s:
	if s != 107 {
		b = s
		goto a
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if f5 != 0 {
		goto V
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+67)))
	if jj&1 != 0 {
		goto V
	}
	y = m.G0
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f6 = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 65535 < uint32(ak) {
		goto cp
	}
	f7 = f6
cq:
	jk = base.B2i32(ak == 2097152)
	if ak == 2097152 {
		goto cr
	}
	f8 = f7
cs:
	N = dp + f8
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 != 0 {
		du = ak
		gp = dp
		goto W
	}
	if ak == 2097152 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dq = z + 1
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	ga = jl | base.B2i32(jm&144 != 0)
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bQ = ak
	O = dp
	bR = jn
ct:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if O < z {
		goto cu
	}
	jp = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(jp)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dq
	gg = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gg
	A = gg
	p = dq
	al = bR
u:
	switch bQ - 92 {
	case 0:
		goto cv
	case 1:
		du = A
		gp = p
		goto W
	default:
		bS = A
		ds = p
		dt = al
	}
X:
	if bS != 2097152 {
		bQ = bS
		O = ds
		bR = dt
		goto ct
	}
t:
	jz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = jz
	v = f9
b:
	jA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+67)) = uint8(jA)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = N
	jB = base.B2i32(N < k)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(jB)
	if N < k {
		goto cw
	}
	jH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(jH)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k + 1
v:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if jI != 0 {
		goto Y
	}
	b = 107
	goto a
ap:
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if i0&1 == 0 {
		goto cm
	}
	goto aq
ar:
	i4 = m.G0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aC < bJ {
		goto cx
	}
	ja = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ja)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bJ + 1
w:
	b = s
	goto a
as:
	b = 0
	goto a
at:
	fL = -2
	goto au
av:
	fM = fK
	goto aw
cx:
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(i4) < uint32(i5) {
		goto cy
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	fS = 0
	dj = 1
	bK = aC + dj
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(fT+aC<<(uint(dj)%32)))))
	if base.B2i32((i8|base.B2i32(i9&144 != fS))&dj == fS)|base.B2i32(bJ <= bK)|base.B2i32(bL&64512 != 55296) != 0 {
		dk = bL
		dl = bK
		goto Z
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(fT+bK<<1))))
	if fU&64512 != 56320 {
		dk = bL
		dl = bK
		goto Z
	}
	dk = bL<<10 + fU - 56613888
	dl = aC + 2
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dk
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dl
	goto w
cy:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if i6 != 0 {
		goto w
	}
	fN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fN
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(fN)
	i7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(i7)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bJ
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	fP = -1
	if 65535 < uint32(fO) {
		goto cz
	}
	fQ = fP
cA:
	if fO == 2097152 {
		goto cB
	}
	fR = fQ
cC:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fR + aC
	goto w
cz:
	fQ = -2
	goto cA
cB:
	fR = fP
	goto cC
cn:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if jb == 0 {
		fV = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fV)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
		fW = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(fW)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cp - fW
		b = fV
		goto a
	}
	b = 0
	goto a
co:
	jd = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(jc) < uint32(jd) {
		goto cD
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	f2 = 0
	dm = 1
	bN = aD + dm
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(f3+aD<<(uint(dm)%32)))))
	if base.B2i32((jg|base.B2i32(jh&144 != f2))&dm == f2)|base.B2i32(bM <= bN)|base.B2i32(bO&64512 != 55296) != 0 {
		dn = bO
		do = bN
		goto aa
	}
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(f3+bN<<1))))
	if f4&64512 != 56320 {
		dn = bO
		do = bN
		goto aa
	}
	dn = bO<<10 + f4 - 56613888
	do = aD + 2
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dn
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = do
	goto s
cD:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if je != 0 {
		goto s
	}
	fX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fX
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(fX)
	jf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(jf)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bM
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	fZ = -1
	if 65535 < uint32(fY) {
		goto cE
	}
	f0 = fZ
cF:
	if fY == 2097152 {
		goto cG
	}
	f1 = f0
cH:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f1 + aD
	goto s
cE:
	f0 = -2
	goto cF
cG:
	f1 = fZ
	goto cH
Y:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if jJ != 0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	jK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(jK)
	g3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(g3)
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	jL = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = jM
	g5 = -1
	if 65535 < uint32(g4) {
		goto cJ
	}
	g6 = g5
cK:
	if g4 == 2097152 {
		goto cL
	}
	g7 = g6
cM:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = jL + g7
	b = g3
	goto a
V:
	if f5 != 0 {
		goto Y
	}
	b = 107
	goto a
cp:
	f7 = -2
	goto cq
cr:
	f8 = f6
	goto cs
W:
	if du == 2097152 {
		goto t
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = e + 1
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	am = jq | base.B2i32(gq&144 != 0)
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aN = du
	Q = gp
	bT = jr
	h = f9
cN:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if Q < e {
		goto cO
	}
	jt = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(jt)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = P
	gv = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gv
	o = gv
	g = P
	j = bT
x:
	switch aN - 91 {
	case 0:
		goto cP
	case 1:
		goto cQ
	default:
	}
	if aN == 40 {
		goto cR
	}
	cc = o
	cd = g
	ce = j
y:
	t = cc
	D = cd
	E = ce
	u = h
c:
	if t != 2097152 {
		aN = t
		Q = D
		bT = E
		h = u
		goto cN
	}
	k = e
	v = u
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = gn
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	goto t
cS:
	gj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gj
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(gj)
	gk = -1
	if 65535 < uint32(A) {
		goto cT
	}
	gl = gk
cU:
	if A == 2097152 {
		goto cV
	}
	gm = gl
cW:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gm + p
	gn = z
	goto ab
cu:
	if uint32(y) < uint32(gb) {
		goto cX
	}
	ge = 1
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(bP+O<<(uint(ge)%32)))))
	aF = O + ge
	if base.B2i32(aF < z)&ga == 0 {
		goto cY
	}
	if aE&64512 != 55296 {
		aG = aE
		aH = aF
		goto z
	}
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(bP+aF<<1))))
	if gf&64512 != 56320 {
		aG = aE
		aH = aF
		goto z
	}
	aG = aE<<10 + gf - 56613888
	aH = O + 2
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aH
	A = aG
	p = aH
	al = bR
	goto u
cX:
	if bR&1 != 0 {
		goto cZ
	}
	jo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(jo)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = z
	gc = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gc
	dr = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dr
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(dr)
	if 65535 < uint32(bQ) {
		goto c0
	}
	gd = -1
c1:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gd + O
	A = gc
	p = z
	al = dr
	goto u
cZ:
	A = bQ
	p = O
	al = 1
	goto u
c0:
	gd = -2
	goto c1
cY:
	aG = aE
	aH = aF
	goto z
cv:
	if z <= p {
		goto c2
	}
	if uint32(y) < uint32(gb) {
		goto c3
	}
	gh = 1
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(bP+p<<(uint(gh)%32)))))
	aJ = p + gh
	if base.B2i32(aJ < z)&ga == 0 {
		goto c4
	}
	if aI&64512 != 55296 {
		aK = aI
		aL = aJ
		goto A
	}
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(bP+aJ<<1))))
	if gi&64512 != 56320 {
		aK = aI
		aL = aJ
		goto A
	}
	aK = aI<<10 + gi - 56613888
	aL = p + 2
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aL
	bS = aK
	ds = aL
	dt = al
	goto X
c2:
	gn = dq
	goto ab
c3:
	if al&1 == 0 {
		goto cS
	}
	bS = A
	ds = p
	dt = 1
	goto X
c4:
	aK = aI
	aL = aJ
	goto A
cT:
	gl = -2
	goto cU
cV:
	gm = gk
	goto cW
cO:
	if uint32(y) < uint32(aM) {
		goto c5
	}
	gt = 1
	bU = Q + gt
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(n+Q<<(uint(gt)%32)))))
	if base.B2i32(am&base.B2i32(bU < e) == 0)|base.B2i32(bV&64512 != 55296) != 0 {
		bW = bV
		bX = bU
		goto ac
	}
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(n+bU<<1))))
	if gu&64512 != 56320 {
		bW = bV
		bX = bU
		goto ac
	}
	bW = bV<<10 + gu - 56613888
	bX = Q + 2
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bW
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bX
	o = bW
	g = bX
	j = bT
	goto x
c5:
	if bT&1 != 0 {
		goto c6
	}
	js = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(js)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	gr = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gr
	dv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dv
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(dv)
	if 65535 < uint32(aN) {
		goto c7
	}
	gs = -1
c8:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gs + Q
	o = gr
	g = e
	j = dv
	goto x
c6:
	o = aN
	g = Q
	j = 1
	goto x
c7:
	gs = -2
	goto c8
cQ:
	if g < e {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	k = e
	v = h
	goto b
cR:
	if o != 63 {
		goto da
	}
	if g < e {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	k = e
	v = h
	goto b
cP:
	if o == 2097152 {
		k = e
		v = h
		goto b
	}
	gw = o
	R = g
	bY = o
	gx = g
	bZ = j
	b0 = j
	S = 0
dc:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if R < e {
		goto dd
	}
	jv = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(jv)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = P
	gB = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gB
	gC = P
	gD = P
	gE = bZ
	gF = b0
	gG = gB
de:
	T = gG
	q = gC
	B = 2097152
	U = gD
	aQ = gE
	V = gF
ad:
	switch bY - 91 {
	case 0:
		goto df
	case 1:
		goto dg
	case 2:
		goto dh
	default:
		an = T
		aT = q
		ao = B
		ap = U
		aU = V
		aV = S
	}
f:
	if ao != 2097152 {
		gw = an
		R = aT
		bY = ao
		gx = ap
		bZ = aQ
		b0 = aU
		S = aV
		goto dc
	}
	cc = an
	cd = ap
	ce = aQ
	goto y
dd:
	if uint32(y) < uint32(aM) {
		goto di
	}
	gz = 1
	b1 = R + gz
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(n+R<<(uint(gz)%32)))))
	if base.B2i32(am&base.B2i32(b1 < e) == 0)|base.B2i32(b2&64512 != 55296) != 0 {
		aO = b2
		aP = b1
		goto ae
	}
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(n+b1<<1))))
	if gA&64512 != 56320 {
		aO = b2
		aP = b1
		goto ae
	}
	aO = b2<<10 + gA - 56613888
	aP = R + 2
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aP
	T = aO
	q = aP
	B = aO
	U = aP
	aQ = bZ
	V = b0
	goto ad
di:
	if b0&1 != 0 {
		goto dj
	}
	ju = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ju)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	dw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dw
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(dw)
	if 65535 < uint32(bY) {
		goto dk
	}
	gy = -1
dl:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gy + R
	gC = e
	gD = e
	gE = dw
	gF = 1
	gG = 2097152
	goto de
dj:
	T = gw
	q = R
	B = bY
	U = gx
	aQ = bZ
	V = 1
	goto ad
dk:
	gy = -2
	goto dl
dh:
	if S == 0 {
		cc = T
		cd = U
		ce = aQ
		goto y
	}
	an = T
	aT = q
	ao = B
	ap = U
	aU = V
	aV = S - 1
	goto f
df:
	an = T
	aT = q
	ao = B
	ap = U
	aU = V
	aV = S + int32(uint32(gq)>>7)
	goto f
dg:
	if !(q < e) {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		k = e
		v = h
		goto b
	}
	if uint32(y) < uint32(aM) {
		goto dm
	}
	gL = 1
	b3 = q + gL
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(n+q<<(uint(gL)%32)))))
	if base.B2i32(am&base.B2i32(b3 < e) == 0)|base.B2i32(b4&64512 != 55296) != 0 {
		aR = b4
		aS = b3
		goto af
	}
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(n+b3<<1))))
	if gM&64512 != 56320 {
		aR = b4
		aS = b3
		goto af
	}
	aR = b4<<10 + gM - 56613888
	aS = q + 2
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aS
	an = aR
	aT = aS
	ao = aR
	ap = aS
	aU = V
	aV = S
	goto f
dm:
	if V&1 != 0 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	gH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gH
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(gH)
	gI = -1
	if 65535 < uint32(B) {
		goto do
	}
	gJ = gI
dp:
	if B == 2097152 {
		goto dq
	}
	gK = gJ
dr:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gK + q
	k = e
	v = h
	goto b
dn:
	an = T
	aT = q
	ao = B
	ap = U
	aU = 1
	aV = S
	goto f
do:
	gJ = -2
	goto dp
dq:
	gK = gI
	goto dr
ag:
	t = gS
	D = gT
	E = j
	u = h + 1
	goto c
da:
	gS = o
	gT = g
	goto ag
ds:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = W
	if aq != 60 {
		t = aq
		D = W
		E = j
		u = h
		goto c
	}
	if W < e {
		goto dt
	}
	jx = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(jx)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = P
	gP = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gP
	gQ = gP
	gR = P
du:
	jy = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(jy)
	gS = gQ
	gT = gR
	goto ag
db:
	if uint32(y) < uint32(aM) {
		goto dv
	}
	gN = 1
	W = g + gN
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(n+g<<(uint(gN)%32)))))
	if base.B2i32(am&base.B2i32(W < e) == 0)|base.B2i32(aq&64512 != 55296) != 0 {
		goto ds
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(n+W<<1))))
	jw = base.B2i32(b5&64512 == 56320)
	if b5&64512 == 56320 {
		goto dw
	}
	dy = aq
dx:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dy
	if b5&64512 == 56320 {
		goto dy
	}
	dz = W
dz:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dz
	t = dy
	D = dz
	E = j
	u = h
	goto c
dv:
	if j&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		dx = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dx
		*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(dx)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g - dx
		k = e
		v = h
		goto b
	}
	t = 63
	D = g
	E = 1
	u = h
	goto c
dw:
	dy = b5 + aq<<10 - 56613888
	goto dx
dy:
	dz = g + 2
	goto dz
dt:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(n+W<<1))))
	b7 = g + 2
	if base.B2i32(am&base.B2i32(b7 < e) == 0)|base.B2i32(b6&64512 != 55296) != 0 {
		C = b6
		ar = b7
		goto ah
	}
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(n+b7<<1))))
	if gO&64512 != 56320 {
		C = b6
		ar = b7
		goto ah
	}
	C = b6<<10 + gO - 56613888
	ar = g + 3
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ar
	if C == 33 {
		t = C
		D = ar
		E = j
		u = h
		goto c
	}
	if C != 61 {
		gQ = C
		gR = ar
		goto du
	}
	t = C
	D = ar
	E = j
	u = h
	goto c
c9:
	if uint32(y) < uint32(aM) {
		goto dA
	}
	gY = 1
	b8 = g + gY
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(n+g<<(uint(gY)%32)))))
	if base.B2i32(am&base.B2i32(b8 < e) == 0)|base.B2i32(b9&64512 != 55296) != 0 {
		ca = b9
		cb = b8
		goto ai
	}
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(n+b8<<1))))
	if gZ&64512 != 56320 {
		ca = b9
		cb = b8
		goto ai
	}
	ca = b9<<10 + gZ - 56613888
	cb = g + 2
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ca
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cb
	t = ca
	D = cb
	E = j
	u = h
	goto c
dA:
	if j&1 != 0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	gU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gU
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(gU)
	gV = -1
	if 65535 < uint32(o) {
		goto dC
	}
	gW = gV
dD:
	if o == 2097152 {
		goto dE
	}
	gX = gW
dF:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gX + g
	k = e
	v = h
	goto b
dB:
	cc = o
	cd = g
	ce = 1
	goto y
dC:
	gW = -2
	goto dD
dE:
	gX = gV
	goto dF
cw:
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(y) < uint32(jC) {
		goto dG
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	g0 = 0
	dB = 1
	cf = N + dB
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(g1+N<<(uint(dB)%32)))))
	if base.B2i32((jF|base.B2i32(jG&144 != g0))&dB == g0)|base.B2i32(k <= cf)|base.B2i32(cg&64512 != 55296) != 0 {
		dC = cf
		dD = cg
		goto aj
	}
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(g1+cf<<1))))
	if g2&64512 != 56320 {
		dC = cf
		dD = cg
		goto aj
	}
	dC = N + 2
	dD = cg<<10 + g2 - 56613888
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dD
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dC
	goto v
dG:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if jD != 0 {
		goto v
	}
	jE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(jE)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	dA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dA
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(dA)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N - dA
	goto v
cI:
	b = 0
	goto a
cJ:
	g6 = -2
	goto cK
cL:
	g7 = g5
	goto cM
ax:
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if jN == 0 {
		ha = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ha)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
		hb = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(hb)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - hb
		b = ha
		goto a
	}
	b = 0
	goto a
ay:
	jP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(jO) < uint32(jP) {
		goto dH
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(hh+ci<<1))))
	aX = dE + 2
	if cj <= aX {
		ck = aW
		cl = aX
		goto B
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	hi = 0
	if base.B2i32((jS|base.B2i32(jT&144 != hi))&1 == hi)|base.B2i32(aW&64512 != 55296) != 0 {
		ck = aW
		cl = aX
		goto B
	}
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(hh+aX<<1))))
	if hj&64512 != 56320 {
		ck = aW
		cl = aX
		goto B
	}
	ck = aW<<10 + hj - 56613888
	cl = dE + 3
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ck
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cl
	goto g
dH:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if jQ != 0 {
		goto g
	}
	hc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hc
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(hc)
	jR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(jR)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cj
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	he = -1
	if 65535 < uint32(hd) {
		goto dI
	}
	hf = he
dJ:
	if hd == 2097152 {
		goto dK
	}
	hg = hf
dL:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = hg + ci
	goto g
dI:
	hf = -2
	goto dJ
dK:
	hg = he
	goto dL
}
func Fn6331(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f1, f2, aX, by, bz, bA, f3, bB, d, f4, f5, bC, f6, f7, f8, f9 int32
	var C, bD, ga, gb, bE, gc, gd, ge, gf, gg, gh, gi, gj, gk, az, bF int32
	var bG, bH, aY, gl, bI, gm, ab, bJ, e, gn, gp, bK, gq, gr, gs, gt int32
	var D, bL, gu, gv, bM, gw, gx, gy, gz, gA, gB, gC, gD, gE, aA, bN int32
	var bO, bP, aZ, gF, bQ, gG, ac, a0, gH, gI, bR, f, gJ, gK, bS, gL int32
	var gM, gN, gO, E, bT, gP, gQ, bU, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, aB, bV, bW, bX, a1, g0, bY, g1, ad, bZ, g, g2, g3, b0, g4 int32
	var g5, g6, g7, F, b1, g8, g9, b2, ha, hb, hc, hd, he, hf, hg, hh int32
	var hi, aC, b3, b4, b5, a2, hj, b6, hk, ae, a3, hl, hm, b7, h, hn int32
	var ho, b8, hp, hq, hr, hs, G, b9, ht, hu, ca, hv, hw, hx, hy, hz int32
	var hA, hB, hC, hD, aD, cb, cc, cd, a4, hE, ce, hF, af, cf, i, hG int32
	var hH, cg, hI, hJ, hK, hL, H, ch, hM, hN, ci, hO, hP, hQ, hR, hS int32
	var hT, hU, hV, hW, aE, cj, ck, cl, a5, hX, cm, hY, ag, a6, hZ, h0 int32
	var cn, co, cp, j, h1, h2, cq, h3, h4, h5, h6, I, cr, h7, h8, cs int32
	var h9, ia, ib, ic, id, ie, ig, ih, ii, aF, ct, cu, cv, a7, ij, cw int32
	var ik, ah, cx, k, il, im, cy, in, io, ip, iq, J, cz, ir, is, cA int32
	var it, iu, iv, iw, ix, iy, iz, iA, iB, aG, cB, cC, cD, a8, iC, cE int32
	var iD, ai, a9, iE, iF, cF, cG, cH, l, iG, iH, cI, iI, iJ, iK, iL int32
	var K, cJ, iM, iN, cK, iO, iP, iQ, iR, iS, iT, iU, iV, iW, aH, cL int32
	var cM, cN, ba, iX, cO, iY, aj, cP, n, iZ, i0, cQ, i1, i2, i3, i4 int32
	var L, cR, i5, i6, cS, i7, i8, i9, ja, jb, jc, jd, je, jf, aI, cT int32
	var cU, cV, bb, jg, cW, jh, ak, bc, ji, jj, cX, cY, cZ, o, jk, jl int32
	var c0, jm, jn, jo, jp, N, c1, jq, jr, c2, js, jt, ju, jv, jw, jx int32
	var jy, jz, jA, aJ, c3, c4, c5, bd, jB, c6, jC, al, c7, p, jD, jE int32
	var c8, jF, jG, jH, jI, O, c9, jJ, jK, da, jL, jM, jN, jO, jP, jQ int32
	var jR, jS, jT, aK, db, dc, dd, be, jU, de, jV, am, bf, jW, jX, df int32
	var dg, dh, q, jY, jZ, di, j0, j1, j2, j3, P, dj, j4, j5, dk, j6 int32
	var j7, j8, j9, ka, kb, kc, kd, ke, aL, dl, dm, dn, bg, kf, do, kg int32
	var an, dp, r, kh, ki, dq, kj, kk, kl, km, Q, dr, kn, ko, ds, kp int32
	var kq, kr, ks, kt, ku, kv, kw, kx, aM, dt, du, dv, bh, ky, dw, kz int32
	var ao, bi, kA, kB, dx, dy, dz, s, kC, kD, dA, kE, kF, kG, kH, R int32
	var dB, kI, kJ, dC, kK, kL, kM, kN, kO, kP, kQ, kR, kS, aN, dD, dE int32
	var dF, bj, kT, dG, kU, ap, dH, t, kV, kW, dI, kX, kY, kZ, k0, S int32
	var dJ, k1, k2, dK, k3, k4, k5, k6, k7, k8, k9, la, lb, aO, dL, dM int32
	var dN, bk, lc, dO, ld, aq, bl, le, lf, dP, dQ, dR, u, lg, lh, dS int32
	var li, lj, lk, ll, T, dT, lm, ln, dU, lo, lp, lq, lr, ls, lt, lu int32
	var lv, lw, aP, dV, dW, dX, bm, lx, dY, ly, ar, dZ, v, lz, lA, d0 int32
	var lB, lC, lD, lE, U, d1, lF, lG, d2, lH, lI, lJ, lK, lL, lM, lN int32
	var lO, lP, aQ, d3, d4, d5, bn, lQ, d6, lR, as, bo, lS, lT, d7, w int32
	var lU, lV, d8, lW, lX, lY, lZ, V, d9, l3, l4, ea, l5, l6, l7, l8 int32
	var l9, ma, mb, mc, md, aR, eb, ec, ed, bp, me, ee, mf, at, ef, x int32
	var mg, mh, eg, mi, mj, mk, ml, W, eh, mm, mn, ei, mo, mp, mq, mr int32
	var ms, mt, mu, mv, mw, aS, ej, ek, el, bq, mx, em, my, au, br, mz int32
	var mA, en, eo, ep, y, mB, mC, eq, mD, mE, mF, mG, X, er, mH, mI int32
	var es, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, aT, et, eu, ev, bs, mS int32
	var ew, mT, av, ex, z, mU, mV, ey, mW, mX, mY, mZ, Y, ez, m0, m1 int32
	var eA, m2, m3, m4, m5, m6, m7, m8, m9, na, aU, eB, eC, eD, bt, nb int32
	var eE, nc, aw, bu, nd, ne, eF, eG, eH, A, nf, ng, eI, nh, ni, nj int32
	var nk, Z, eJ, nl, nm, eK, nn, no, np, nq, nr, ns, nt, nu, nv, aV int32
	var eL, eM, eN, bv, nw, eO, nx, ax, eP, B, ny, nz, eQ, nA, nB, nC int32
	var nD, aa, eR, nE, nF, eS, nG, nH, nI, nJ, nK, nL, nM, nN, nO, aW int32
	var eT, eU, eV, bw, nP, eW, nQ, ay, bx, nR, nS, eX, eY, eZ, b, c int32
	var e0 int32
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg int64
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw int64
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int64
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int64
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	aX = *(*int32)(unsafe.Add(a, uint32(f2)))
	by = 25494368
	if uint32(aX) < uint32(by) {
		goto aa
	}
	bz = by
ab:
	if uint32(aX) < 25494080 {
		goto ac
	}
	bA = bz
ad:
	f3 = base.I32_div_s(aX-bA, int32(24))
	switch f3 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	case 5:
		goto aj
	case 6:
		goto ak
	case 7:
		goto al
	case 8:
		goto am
	case 9:
		goto an
	case 10:
		goto ao
	case 11:
		goto ap
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f0 = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if f0&-4294967296 != -523986010112 {
		goto aq
	}
	e0 = 0
ar:
	base.MemoryCopy(m, b, e0, c)
	return
c:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8614166
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8614303
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
ap:
	eH = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if eH != 0 {
		ax = eH
		goto C
	}
	A = 0
	nf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(nf-16))))
	if ng&8 != 0 {
		Z = A
		goto e
	}
	fU = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if fU&-4294967296 == -515396075520 {
		Z = A
		goto e
	}
	eI = base.I32_wrap_i64(fU)
	if eI == 0 {
		Z = A
		goto e
	}
	fV = *(*int64)(unsafe.Add(a, uint32(eI+40)))
	if base.B2i32(fV&8 == 0) == 0 {
		goto as
	}
	if fV&16 == 0 {
		Z = A
		goto e
	}
	nh = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if nh != 0 {
		Z = A
		goto e
	}
	ni = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if ni != 0 {
		Z = A
		goto e
	}
	nj = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if nj != 0 {
		Z = 1
		goto e
	}
	nk = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	Z = base.B2i32(nk != 0)
e:
	eJ = Z
at:
	if eJ != 0 {
		ax = A
		goto C
	}
	nl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(nl-16))))
	if nm&8 == 0 {
		ax = A
		goto C
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	nn = *(*int32)(unsafe.Add(a, uint32(eK)))
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	if np != 25489056 {
		ax = A
		goto C
	}
	nq = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if nq == 0 {
		ax = A
		goto C
	}
	nr = *(*int32)(unsafe.Add(a, uint32(eK+16)))
	ns = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nr)+8))))
	nt = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	nu = *(*int32)(unsafe.Add(a, uint32(l0)))
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	aV = *(*int32)(unsafe.Add(a, uint32(nv)))
	if base.B2i32(uint32(aV) < 25493792)|base.B2i32(25494656 <= uint32(aV)) != 0 {
		goto au
	}
	eL = 25494368
	if uint32(aV) < uint32(eL) {
		goto av
	}
	eM = eL
aw:
	if uint32(aV) < 25494080 {
		goto ax
	}
	eN = eM
ay:
	bv = base.I32_div_s(aV-eN, int32(24))
	if base.B2i32(14 < uint32(bv))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bv)%32))&1 == 0) != 0 {
		goto az
	}
	nw = *(*int32)(unsafe.Add(a, uint32(bv<<2)+uint32(_consts[9])))
	eO = nw
aA:
	nx = base.I32_div_u_s(ns-nt, eO)
	ax = nx
C:
	if uint32(ax) < uint32(l2) {
		goto d
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if eP != 0 {
		ay = eP
		goto D
	}
	B = 0
	ny = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(ny-16))))
	if nz&8 != 0 {
		aa = B
		goto f
	}
	fW = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if fW&-4294967296 == -515396075520 {
		aa = B
		goto f
	}
	eQ = base.I32_wrap_i64(fW)
	if eQ == 0 {
		aa = B
		goto f
	}
	fX = *(*int64)(unsafe.Add(a, uint32(eQ+40)))
	if base.B2i32(fX&8 == 0) == 0 {
		goto aB
	}
	if fX&16 == 0 {
		aa = B
		goto f
	}
	nA = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if nA != 0 {
		aa = B
		goto f
	}
	nB = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if nB != 0 {
		aa = B
		goto f
	}
	nC = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if nC != 0 {
		aa = 1
		goto f
	}
	nD = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	aa = base.B2i32(nD != 0)
f:
	eR = aa
aC:
	if eR != 0 {
		ay = B
		goto D
	}
	nE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(nE-16))))
	if nF&8 == 0 {
		ay = B
		goto D
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	nG = *(*int32)(unsafe.Add(a, uint32(eS)))
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	if nI != 25489056 {
		ay = B
		goto D
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if nJ == 0 {
		ay = B
		goto D
	}
	nK = *(*int32)(unsafe.Add(a, uint32(eS+16)))
	nL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nK)+8))))
	nM = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	nN = *(*int32)(unsafe.Add(a, uint32(l1)))
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	aW = *(*int32)(unsafe.Add(a, uint32(nO)))
	if base.B2i32(uint32(aW) < 25493792)|base.B2i32(25494656 <= uint32(aW)) != 0 {
		goto aD
	}
	eT = 25494368
	if uint32(aW) < uint32(eT) {
		goto aE
	}
	eU = eT
aF:
	if uint32(aW) < 25494080 {
		goto aG
	}
	eV = eU
aH:
	bw = base.I32_div_s(aW-eV, int32(24))
	if base.B2i32(14 < uint32(bw))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bw)%32))&1 == 0) != 0 {
		goto aI
	}
	nP = *(*int32)(unsafe.Add(a, uint32(bw<<2)+uint32(_consts[9])))
	eW = nP
aJ:
	nQ = base.I32_div_u_s(nL-nM, eW)
	ay = nQ
D:
	if uint32(ay) < uint32(l2) {
		goto c
	}
	fY = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if fY&-4294967296 != -523986010112 {
		goto aK
	}
	bx = 0
aL:
	nR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(nR-16))))
	if nS&8 != 0 {
		goto aM
	}
	if l2 == 0 {
		goto a
	}
	eY = l2 << 1
	if eY == 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if fZ&-4294967296 != -523986010112 {
		goto aN
	}
	eZ = 0
aO:
	base.MemoryCopy(m, bx, eZ, eY)
	goto a
ao:
	ep = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ep != 0 {
		av = ep
		goto E
	}
	y = 0
	mB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(mB-16))))
	if mC&8 != 0 {
		X = y
		goto g
	}
	fP = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if fP&-4294967296 == -515396075520 {
		X = y
		goto g
	}
	eq = base.I32_wrap_i64(fP)
	if eq == 0 {
		X = y
		goto g
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(eq+40)))
	if base.B2i32(fQ&8 == 0) == 0 {
		goto aP
	}
	if fQ&16 == 0 {
		X = y
		goto g
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if mD != 0 {
		X = y
		goto g
	}
	mE = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if mE != 0 {
		X = y
		goto g
	}
	mF = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if mF != 0 {
		X = 1
		goto g
	}
	mG = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	X = base.B2i32(mG != 0)
g:
	er = X
aQ:
	if er != 0 {
		av = y
		goto E
	}
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(mH-16))))
	if mI&8 == 0 {
		av = y
		goto E
	}
	es = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	mJ = *(*int32)(unsafe.Add(a, uint32(es)))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	if mL != 25489056 {
		av = y
		goto E
	}
	mM = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if mM == 0 {
		av = y
		goto E
	}
	mN = *(*int32)(unsafe.Add(a, uint32(es+16)))
	mO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mN)+8))))
	mP = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	mQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	aT = *(*int32)(unsafe.Add(a, uint32(mR)))
	if base.B2i32(uint32(aT) < 25493792)|base.B2i32(25494656 <= uint32(aT)) != 0 {
		goto aR
	}
	et = 25494368
	if uint32(aT) < uint32(et) {
		goto aS
	}
	eu = et
aT:
	if uint32(aT) < 25494080 {
		goto aU
	}
	ev = eu
aV:
	bs = base.I32_div_s(aT-ev, int32(24))
	if base.B2i32(14 < uint32(bs))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bs)%32))&1 == 0) != 0 {
		goto aW
	}
	mS = *(*int32)(unsafe.Add(a, uint32(bs<<2)+uint32(_consts[9])))
	ew = mS
aX:
	mT = base.I32_div_u_s(mO-mP, ew)
	av = mT
E:
	if uint32(av) < uint32(l2) {
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if ex != 0 {
		aw = ex
		goto F
	}
	z = 0
	mU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(mU-16))))
	if mV&8 != 0 {
		Y = z
		goto h
	}
	fR = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if fR&-4294967296 == -515396075520 {
		Y = z
		goto h
	}
	ey = base.I32_wrap_i64(fR)
	if ey == 0 {
		Y = z
		goto h
	}
	fS = *(*int64)(unsafe.Add(a, uint32(ey+40)))
	if base.B2i32(fS&8 == 0) == 0 {
		goto aY
	}
	if fS&16 == 0 {
		Y = z
		goto h
	}
	mW = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if mW != 0 {
		Y = z
		goto h
	}
	mX = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if mX != 0 {
		Y = z
		goto h
	}
	mY = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if mY != 0 {
		Y = 1
		goto h
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	Y = base.B2i32(mZ != 0)
h:
	ez = Y
aZ:
	if ez != 0 {
		aw = z
		goto F
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(m0-16))))
	if m1&8 == 0 {
		aw = z
		goto F
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	m2 = *(*int32)(unsafe.Add(a, uint32(eA)))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	if m4 != 25489056 {
		aw = z
		goto F
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if m5 == 0 {
		aw = z
		goto F
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(eA+16)))
	m7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(m6)+8))))
	m8 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	m9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	aU = *(*int32)(unsafe.Add(a, uint32(na)))
	if base.B2i32(uint32(aU) < 25493792)|base.B2i32(25494656 <= uint32(aU)) != 0 {
		goto a0
	}
	eB = 25494368
	if uint32(aU) < uint32(eB) {
		goto a1
	}
	eC = eB
a2:
	if uint32(aU) < 25494080 {
		goto a3
	}
	eD = eC
a4:
	bt = base.I32_div_s(aU-eD, int32(24))
	if base.B2i32(14 < uint32(bt))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bt)%32))&1 == 0) != 0 {
		goto a5
	}
	nb = *(*int32)(unsafe.Add(a, uint32(bt<<2)+uint32(_consts[9])))
	eE = nb
a6:
	nc = base.I32_div_u_s(m7-m8, eE)
	aw = nc
F:
	if uint32(aw) < uint32(l2) {
		goto c
	}
	fT = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if fT&-4294967296 != -523986010112 {
		goto a7
	}
	bu = 0
a8:
	nd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(nd-16))))
	if ne&8 != 0 {
		goto a9
	}
	if l2 == 0 {
		goto a
	}
	eG = l2 << 3
	if eG == 0 {
		goto a
	}
	b = bu
	c = eG
	goto b
an:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if d7 != 0 {
		at = d7
		goto G
	}
	w = 0
	lU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(lU-16))))
	if lV&8 != 0 {
		V = w
		goto i
	}
	fK = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if fK&-4294967296 == -515396075520 {
		V = w
		goto i
	}
	d8 = base.I32_wrap_i64(fK)
	if d8 == 0 {
		V = w
		goto i
	}
	fL = *(*int64)(unsafe.Add(a, uint32(d8+40)))
	if base.B2i32(fL&8 == 0) == 0 {
		goto ba
	}
	if fL&16 == 0 {
		V = w
		goto i
	}
	lW = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if lW != 0 {
		V = w
		goto i
	}
	lX = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if lX != 0 {
		V = w
		goto i
	}
	lY = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if lY != 0 {
		V = 1
		goto i
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	V = base.B2i32(lZ != 0)
i:
	d9 = V
bb:
	if d9 != 0 {
		at = w
		goto G
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3-16))))
	if l4&8 == 0 {
		at = w
		goto G
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	l5 = *(*int32)(unsafe.Add(a, uint32(ea)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if l7 != 25489056 {
		at = w
		goto G
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if l8 == 0 {
		at = w
		goto G
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(ea+16)))
	ma = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l9)+8))))
	mb = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	mc = *(*int32)(unsafe.Add(a, uint32(l0)))
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	aR = *(*int32)(unsafe.Add(a, uint32(md)))
	if base.B2i32(uint32(aR) < 25493792)|base.B2i32(25494656 <= uint32(aR)) != 0 {
		goto bc
	}
	eb = 25494368
	if uint32(aR) < uint32(eb) {
		goto bd
	}
	ec = eb
be:
	if uint32(aR) < 25494080 {
		goto bf
	}
	ed = ec
bg:
	bp = base.I32_div_s(aR-ed, int32(24))
	if base.B2i32(14 < uint32(bp))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bp)%32))&1 == 0) != 0 {
		goto bh
	}
	me = *(*int32)(unsafe.Add(a, uint32(bp<<2)+uint32(_consts[9])))
	ee = me
bi:
	mf = base.I32_div_u_s(ma-mb, ee)
	at = mf
G:
	if uint32(at) < uint32(l2) {
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if ef != 0 {
		au = ef
		goto H
	}
	x = 0
	mg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(mg-16))))
	if mh&8 != 0 {
		W = x
		goto j
	}
	fM = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if fM&-4294967296 == -515396075520 {
		W = x
		goto j
	}
	eg = base.I32_wrap_i64(fM)
	if eg == 0 {
		W = x
		goto j
	}
	fN = *(*int64)(unsafe.Add(a, uint32(eg+40)))
	if base.B2i32(fN&8 == 0) == 0 {
		goto bj
	}
	if fN&16 == 0 {
		W = x
		goto j
	}
	mi = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if mi != 0 {
		W = x
		goto j
	}
	mj = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if mj != 0 {
		W = x
		goto j
	}
	mk = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if mk != 0 {
		W = 1
		goto j
	}
	ml = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	W = base.B2i32(ml != 0)
j:
	eh = W
bk:
	if eh != 0 {
		au = x
		goto H
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(mm-16))))
	if mn&8 == 0 {
		au = x
		goto H
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	mo = *(*int32)(unsafe.Add(a, uint32(ei)))
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	if mq != 25489056 {
		au = x
		goto H
	}
	mr = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if mr == 0 {
		au = x
		goto H
	}
	ms = *(*int32)(unsafe.Add(a, uint32(ei+16)))
	mt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ms)+8))))
	mu = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	mv = *(*int32)(unsafe.Add(a, uint32(l1)))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	aS = *(*int32)(unsafe.Add(a, uint32(mw)))
	if base.B2i32(uint32(aS) < 25493792)|base.B2i32(25494656 <= uint32(aS)) != 0 {
		goto bl
	}
	ej = 25494368
	if uint32(aS) < uint32(ej) {
		goto bm
	}
	ek = ej
bn:
	if uint32(aS) < 25494080 {
		goto bo
	}
	el = ek
bp:
	bq = base.I32_div_s(aS-el, int32(24))
	if base.B2i32(14 < uint32(bq))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bq)%32))&1 == 0) != 0 {
		goto bq
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bq<<2)+uint32(_consts[9])))
	em = mx
br:
	my = base.I32_div_u_s(mt-mu, em)
	au = my
H:
	if uint32(au) < uint32(l2) {
		goto c
	}
	fO = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if fO&-4294967296 != -523986010112 {
		goto bs
	}
	br = 0
bt:
	mz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(mz-16))))
	if mA&8 != 0 {
		goto bu
	}
	if l2 == 0 {
		goto a
	}
	eo = l2 << 3
	if eo == 0 {
		goto a
	}
	b = br
	c = eo
	goto b
am:
	dR = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if dR != 0 {
		ar = dR
		goto I
	}
	u = 0
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(lg-16))))
	if lh&8 != 0 {
		T = u
		goto k
	}
	fF = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if fF&-4294967296 == -515396075520 {
		T = u
		goto k
	}
	dS = base.I32_wrap_i64(fF)
	if dS == 0 {
		T = u
		goto k
	}
	fG = *(*int64)(unsafe.Add(a, uint32(dS+40)))
	if base.B2i32(fG&8 == 0) == 0 {
		goto bv
	}
	if fG&16 == 0 {
		T = u
		goto k
	}
	li = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if li != 0 {
		T = u
		goto k
	}
	lj = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if lj != 0 {
		T = u
		goto k
	}
	lk = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if lk != 0 {
		T = 1
		goto k
	}
	ll = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	T = base.B2i32(ll != 0)
k:
	dT = T
bw:
	if dT != 0 {
		ar = u
		goto I
	}
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(lm-16))))
	if ln&8 == 0 {
		ar = u
		goto I
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	lo = *(*int32)(unsafe.Add(a, uint32(dU)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	if lq != 25489056 {
		ar = u
		goto I
	}
	lr = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if lr == 0 {
		ar = u
		goto I
	}
	ls = *(*int32)(unsafe.Add(a, uint32(dU+16)))
	lt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ls)+8))))
	lu = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	lv = *(*int32)(unsafe.Add(a, uint32(l0)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	aP = *(*int32)(unsafe.Add(a, uint32(lw)))
	if base.B2i32(uint32(aP) < 25493792)|base.B2i32(25494656 <= uint32(aP)) != 0 {
		goto bx
	}
	dV = 25494368
	if uint32(aP) < uint32(dV) {
		goto by
	}
	dW = dV
bz:
	if uint32(aP) < 25494080 {
		goto bA
	}
	dX = dW
bB:
	bm = base.I32_div_s(aP-dX, int32(24))
	if base.B2i32(14 < uint32(bm))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bm)%32))&1 == 0) != 0 {
		goto bC
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bm<<2)+uint32(_consts[9])))
	dY = lx
bD:
	ly = base.I32_div_u_s(lt-lu, dY)
	ar = ly
I:
	if uint32(ar) < uint32(l2) {
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if dZ != 0 {
		as = dZ
		goto J
	}
	v = 0
	lz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(lz-16))))
	if lA&8 != 0 {
		U = v
		goto l
	}
	fH = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if fH&-4294967296 == -515396075520 {
		U = v
		goto l
	}
	d0 = base.I32_wrap_i64(fH)
	if d0 == 0 {
		U = v
		goto l
	}
	fI = *(*int64)(unsafe.Add(a, uint32(d0+40)))
	if base.B2i32(fI&8 == 0) == 0 {
		goto bE
	}
	if fI&16 == 0 {
		U = v
		goto l
	}
	lB = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if lB != 0 {
		U = v
		goto l
	}
	lC = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if lC != 0 {
		U = v
		goto l
	}
	lD = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if lD != 0 {
		U = 1
		goto l
	}
	lE = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	U = base.B2i32(lE != 0)
l:
	d1 = U
bF:
	if d1 != 0 {
		as = v
		goto J
	}
	lF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(lF-16))))
	if lG&8 == 0 {
		as = v
		goto J
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	lH = *(*int32)(unsafe.Add(a, uint32(d2)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	if lJ != 25489056 {
		as = v
		goto J
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if lK == 0 {
		as = v
		goto J
	}
	lL = *(*int32)(unsafe.Add(a, uint32(d2+16)))
	lM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(lL)+8))))
	lN = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	lO = *(*int32)(unsafe.Add(a, uint32(l1)))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	if base.B2i32(uint32(aQ) < 25493792)|base.B2i32(25494656 <= uint32(aQ)) != 0 {
		goto bG
	}
	d3 = 25494368
	if uint32(aQ) < uint32(d3) {
		goto bH
	}
	d4 = d3
bI:
	if uint32(aQ) < 25494080 {
		goto bJ
	}
	d5 = d4
bK:
	bn = base.I32_div_s(aQ-d5, int32(24))
	if base.B2i32(14 < uint32(bn))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bn)%32))&1 == 0) != 0 {
		goto bL
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(bn<<2)+uint32(_consts[9])))
	d6 = lQ
bM:
	lR = base.I32_div_u_s(lM-lN, d6)
	as = lR
J:
	if uint32(as) < uint32(l2) {
		goto c
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if fJ&-4294967296 != -523986010112 {
		goto bN
	}
	bo = 0
bO:
	lS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(lS-16))))
	if lT&8 != 0 {
		goto bP
	}
	if l2 == 0 {
		goto a
	}
	b = bo
	c = l2
	goto b
al:
	dz = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if dz != 0 {
		ap = dz
		goto K
	}
	s = 0
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(kC-16))))
	if kD&8 != 0 {
		R = s
		goto m
	}
	fA = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if fA&-4294967296 == -515396075520 {
		R = s
		goto m
	}
	dA = base.I32_wrap_i64(fA)
	if dA == 0 {
		R = s
		goto m
	}
	fB = *(*int64)(unsafe.Add(a, uint32(dA+40)))
	if base.B2i32(fB&8 == 0) == 0 {
		goto bQ
	}
	if fB&16 == 0 {
		R = s
		goto m
	}
	kE = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if kE != 0 {
		R = s
		goto m
	}
	kF = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if kF != 0 {
		R = s
		goto m
	}
	kG = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if kG != 0 {
		R = 1
		goto m
	}
	kH = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	R = base.B2i32(kH != 0)
m:
	dB = R
bR:
	if dB != 0 {
		ap = s
		goto K
	}
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(kI-16))))
	if kJ&8 == 0 {
		ap = s
		goto K
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	kK = *(*int32)(unsafe.Add(a, uint32(dC)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	if kM != 25489056 {
		ap = s
		goto K
	}
	kN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if kN == 0 {
		ap = s
		goto K
	}
	kO = *(*int32)(unsafe.Add(a, uint32(dC+16)))
	kP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kO)+8))))
	kQ = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	kR = *(*int32)(unsafe.Add(a, uint32(l0)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	aN = *(*int32)(unsafe.Add(a, uint32(kS)))
	if base.B2i32(uint32(aN) < 25493792)|base.B2i32(25494656 <= uint32(aN)) != 0 {
		goto bS
	}
	dD = 25494368
	if uint32(aN) < uint32(dD) {
		goto bT
	}
	dE = dD
bU:
	if uint32(aN) < 25494080 {
		goto bV
	}
	dF = dE
bW:
	bj = base.I32_div_s(aN-dF, int32(24))
	if base.B2i32(14 < uint32(bj))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bj)%32))&1 == 0) != 0 {
		goto bX
	}
	kT = *(*int32)(unsafe.Add(a, uint32(bj<<2)+uint32(_consts[9])))
	dG = kT
bY:
	kU = base.I32_div_u_s(kP-kQ, dG)
	ap = kU
K:
	if uint32(ap) < uint32(l2) {
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if dH != 0 {
		aq = dH
		goto L
	}
	t = 0
	kV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(kV-16))))
	if kW&8 != 0 {
		S = t
		goto n
	}
	fC = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if fC&-4294967296 == -515396075520 {
		S = t
		goto n
	}
	dI = base.I32_wrap_i64(fC)
	if dI == 0 {
		S = t
		goto n
	}
	fD = *(*int64)(unsafe.Add(a, uint32(dI+40)))
	if base.B2i32(fD&8 == 0) == 0 {
		goto bZ
	}
	if fD&16 == 0 {
		S = t
		goto n
	}
	kX = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if kX != 0 {
		S = t
		goto n
	}
	kY = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if kY != 0 {
		S = t
		goto n
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if kZ != 0 {
		S = 1
		goto n
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	S = base.B2i32(k0 != 0)
n:
	dJ = S
b0:
	if dJ != 0 {
		aq = t
		goto L
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(k1-16))))
	if k2&8 == 0 {
		aq = t
		goto L
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	k3 = *(*int32)(unsafe.Add(a, uint32(dK)))
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	if k5 != 25489056 {
		aq = t
		goto L
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if k6 == 0 {
		aq = t
		goto L
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(dK+16)))
	k8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k7)+8))))
	k9 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	la = *(*int32)(unsafe.Add(a, uint32(l1)))
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	aO = *(*int32)(unsafe.Add(a, uint32(lb)))
	if base.B2i32(uint32(aO) < 25493792)|base.B2i32(25494656 <= uint32(aO)) != 0 {
		goto b1
	}
	dL = 25494368
	if uint32(aO) < uint32(dL) {
		goto b2
	}
	dM = dL
b3:
	if uint32(aO) < 25494080 {
		goto b4
	}
	dN = dM
b5:
	bk = base.I32_div_s(aO-dN, int32(24))
	if base.B2i32(14 < uint32(bk))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bk)%32))&1 == 0) != 0 {
		goto b6
	}
	lc = *(*int32)(unsafe.Add(a, uint32(bk<<2)+uint32(_consts[9])))
	dO = lc
b7:
	ld = base.I32_div_u_s(k8-k9, dO)
	aq = ld
L:
	if uint32(aq) < uint32(l2) {
		goto c
	}
	fE = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if fE&-4294967296 != -523986010112 {
		goto b8
	}
	bl = 0
b9:
	le = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(le-16))))
	if lf&8 != 0 {
		goto ca
	}
	if l2 == 0 {
		goto a
	}
	dQ = l2 << 3
	if dQ == 0 {
		goto a
	}
	b = bl
	c = dQ
	goto b
ak:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if dh != 0 {
		an = dh
		goto M
	}
	q = 0
	jY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(jY-16))))
	if jZ&8 != 0 {
		P = q
		goto o
	}
	fv = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if fv&-4294967296 == -515396075520 {
		P = q
		goto o
	}
	di = base.I32_wrap_i64(fv)
	if di == 0 {
		P = q
		goto o
	}
	fw = *(*int64)(unsafe.Add(a, uint32(di+40)))
	if base.B2i32(fw&8 == 0) == 0 {
		goto cb
	}
	if fw&16 == 0 {
		P = q
		goto o
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if j0 != 0 {
		P = q
		goto o
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if j1 != 0 {
		P = q
		goto o
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if j2 != 0 {
		P = 1
		goto o
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	P = base.B2i32(j3 != 0)
o:
	dj = P
cc:
	if dj != 0 {
		an = q
		goto M
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(j4-16))))
	if j5&8 == 0 {
		an = q
		goto M
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	j6 = *(*int32)(unsafe.Add(a, uint32(dk)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	if j8 != 25489056 {
		an = q
		goto M
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if j9 == 0 {
		an = q
		goto M
	}
	ka = *(*int32)(unsafe.Add(a, uint32(dk+16)))
	kb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ka)+8))))
	kc = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	kd = *(*int32)(unsafe.Add(a, uint32(l0)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	aL = *(*int32)(unsafe.Add(a, uint32(ke)))
	if base.B2i32(uint32(aL) < 25493792)|base.B2i32(25494656 <= uint32(aL)) != 0 {
		goto cd
	}
	dl = 25494368
	if uint32(aL) < uint32(dl) {
		goto ce
	}
	dm = dl
cf:
	if uint32(aL) < 25494080 {
		goto cg
	}
	dn = dm
ch:
	bg = base.I32_div_s(aL-dn, int32(24))
	if base.B2i32(14 < uint32(bg))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bg)%32))&1 == 0) != 0 {
		goto ci
	}
	kf = *(*int32)(unsafe.Add(a, uint32(bg<<2)+uint32(_consts[9])))
	do = kf
cj:
	kg = base.I32_div_u_s(kb-kc, do)
	an = kg
M:
	if uint32(an) < uint32(l2) {
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if dp != 0 {
		ao = dp
		goto N
	}
	r = 0
	kh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(kh-16))))
	if ki&8 != 0 {
		Q = r
		goto p
	}
	fx = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if fx&-4294967296 == -515396075520 {
		Q = r
		goto p
	}
	dq = base.I32_wrap_i64(fx)
	if dq == 0 {
		Q = r
		goto p
	}
	fy = *(*int64)(unsafe.Add(a, uint32(dq+40)))
	if base.B2i32(fy&8 == 0) == 0 {
		goto ck
	}
	if fy&16 == 0 {
		Q = r
		goto p
	}
	kj = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if kj != 0 {
		Q = r
		goto p
	}
	kk = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if kk != 0 {
		Q = r
		goto p
	}
	kl = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if kl != 0 {
		Q = 1
		goto p
	}
	km = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	Q = base.B2i32(km != 0)
p:
	dr = Q
cl:
	if dr != 0 {
		ao = r
		goto N
	}
	kn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(kn-16))))
	if ko&8 == 0 {
		ao = r
		goto N
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	kp = *(*int32)(unsafe.Add(a, uint32(ds)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	if kr != 25489056 {
		ao = r
		goto N
	}
	ks = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if ks == 0 {
		ao = r
		goto N
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ds+16)))
	ku = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kt)+8))))
	kv = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	kw = *(*int32)(unsafe.Add(a, uint32(l1)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	aM = *(*int32)(unsafe.Add(a, uint32(kx)))
	if base.B2i32(uint32(aM) < 25493792)|base.B2i32(25494656 <= uint32(aM)) != 0 {
		goto cm
	}
	dt = 25494368
	if uint32(aM) < uint32(dt) {
		goto cn
	}
	du = dt
co:
	if uint32(aM) < 25494080 {
		goto cp
	}
	dv = du
cq:
	bh = base.I32_div_s(aM-dv, int32(24))
	if base.B2i32(14 < uint32(bh))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bh)%32))&1 == 0) != 0 {
		goto cr
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bh<<2)+uint32(_consts[9])))
	dw = ky
cs:
	kz = base.I32_div_u_s(ku-kv, dw)
	ao = kz
N:
	if uint32(ao) < uint32(l2) {
		goto c
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if fz&-4294967296 != -523986010112 {
		goto ct
	}
	bi = 0
cu:
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(kA-16))))
	if kB&8 != 0 {
		goto cv
	}
	if l2 == 0 {
		goto a
	}
	dy = l2 << 2
	if dy == 0 {
		goto a
	}
	b = bi
	c = dy
	goto b
aj:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if cZ != 0 {
		al = cZ
		goto O
	}
	o = 0
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(jk-16))))
	if jl&8 != 0 {
		N = o
		goto q
	}
	fq = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if fq&-4294967296 == -515396075520 {
		N = o
		goto q
	}
	c0 = base.I32_wrap_i64(fq)
	if c0 == 0 {
		N = o
		goto q
	}
	fr = *(*int64)(unsafe.Add(a, uint32(c0+40)))
	if base.B2i32(fr&8 == 0) == 0 {
		goto cw
	}
	if fr&16 == 0 {
		N = o
		goto q
	}
	jm = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if jm != 0 {
		N = o
		goto q
	}
	jn = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if jn != 0 {
		N = o
		goto q
	}
	jo = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if jo != 0 {
		N = 1
		goto q
	}
	jp = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	N = base.B2i32(jp != 0)
q:
	c1 = N
cx:
	if c1 != 0 {
		al = o
		goto O
	}
	jq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jq-16))))
	if jr&8 == 0 {
		al = o
		goto O
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	js = *(*int32)(unsafe.Add(a, uint32(c2)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	if ju != 25489056 {
		al = o
		goto O
	}
	jv = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if jv == 0 {
		al = o
		goto O
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c2+16)))
	jx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jw)+8))))
	jy = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	jz = *(*int32)(unsafe.Add(a, uint32(l0)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	aJ = *(*int32)(unsafe.Add(a, uint32(jA)))
	if base.B2i32(uint32(aJ) < 25493792)|base.B2i32(25494656 <= uint32(aJ)) != 0 {
		goto cy
	}
	c3 = 25494368
	if uint32(aJ) < uint32(c3) {
		goto cz
	}
	c4 = c3
cA:
	if uint32(aJ) < 25494080 {
		goto cB
	}
	c5 = c4
cC:
	bd = base.I32_div_s(aJ-c5, int32(24))
	if base.B2i32(14 < uint32(bd))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bd)%32))&1 == 0) != 0 {
		goto cD
	}
	jB = *(*int32)(unsafe.Add(a, uint32(bd<<2)+uint32(_consts[9])))
	c6 = jB
cE:
	jC = base.I32_div_u_s(jx-jy, c6)
	al = jC
O:
	if uint32(al) < uint32(l2) {
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if c7 != 0 {
		am = c7
		goto P
	}
	p = 0
	jD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(jD-16))))
	if jE&8 != 0 {
		O = p
		goto r
	}
	fs = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if fs&-4294967296 == -515396075520 {
		O = p
		goto r
	}
	c8 = base.I32_wrap_i64(fs)
	if c8 == 0 {
		O = p
		goto r
	}
	ft = *(*int64)(unsafe.Add(a, uint32(c8+40)))
	if base.B2i32(ft&8 == 0) == 0 {
		goto cF
	}
	if ft&16 == 0 {
		O = p
		goto r
	}
	jF = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if jF != 0 {
		O = p
		goto r
	}
	jG = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if jG != 0 {
		O = p
		goto r
	}
	jH = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if jH != 0 {
		O = 1
		goto r
	}
	jI = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	O = base.B2i32(jI != 0)
r:
	c9 = O
cG:
	if c9 != 0 {
		am = p
		goto P
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(jJ-16))))
	if jK&8 == 0 {
		am = p
		goto P
	}
	da = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	jL = *(*int32)(unsafe.Add(a, uint32(da)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	if jN != 25489056 {
		am = p
		goto P
	}
	jO = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if jO == 0 {
		am = p
		goto P
	}
	jP = *(*int32)(unsafe.Add(a, uint32(da+16)))
	jQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jP)+8))))
	jR = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	jS = *(*int32)(unsafe.Add(a, uint32(l1)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	aK = *(*int32)(unsafe.Add(a, uint32(jT)))
	if base.B2i32(uint32(aK) < 25493792)|base.B2i32(25494656 <= uint32(aK)) != 0 {
		goto cH
	}
	db = 25494368
	if uint32(aK) < uint32(db) {
		goto cI
	}
	dc = db
cJ:
	if uint32(aK) < 25494080 {
		goto cK
	}
	dd = dc
cL:
	be = base.I32_div_s(aK-dd, int32(24))
	if base.B2i32(14 < uint32(be))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(be)%32))&1 == 0) != 0 {
		goto cM
	}
	jU = *(*int32)(unsafe.Add(a, uint32(be<<2)+uint32(_consts[9])))
	de = jU
cN:
	jV = base.I32_div_u_s(jQ-jR, de)
	am = jV
P:
	if uint32(am) < uint32(l2) {
		goto c
	}
	fu = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if fu&-4294967296 != -523986010112 {
		goto cO
	}
	bf = 0
cP:
	jW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(jW-16))))
	if jX&8 != 0 {
		goto cQ
	}
	if l2 == 0 {
		goto a
	}
	dg = l2 << 2
	if dg == 0 {
		goto a
	}
	b = bf
	c = dg
	goto b
ai:
	cH = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if cH != 0 {
		aj = cH
		goto Q
	}
	l = 0
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(iG-16))))
	if iH&8 != 0 {
		K = l
		goto s
	}
	fl = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if fl&-4294967296 == -515396075520 {
		K = l
		goto s
	}
	cI = base.I32_wrap_i64(fl)
	if cI == 0 {
		K = l
		goto s
	}
	fm = *(*int64)(unsafe.Add(a, uint32(cI+40)))
	if base.B2i32(fm&8 == 0) == 0 {
		goto cR
	}
	if fm&16 == 0 {
		K = l
		goto s
	}
	iI = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if iI != 0 {
		K = l
		goto s
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if iJ != 0 {
		K = l
		goto s
	}
	iK = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if iK != 0 {
		K = 1
		goto s
	}
	iL = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	K = base.B2i32(iL != 0)
s:
	cJ = K
cS:
	if cJ != 0 {
		aj = l
		goto Q
	}
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(iM-16))))
	if iN&8 == 0 {
		aj = l
		goto Q
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	iO = *(*int32)(unsafe.Add(a, uint32(cK)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	if iQ != 25489056 {
		aj = l
		goto Q
	}
	iR = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if iR == 0 {
		aj = l
		goto Q
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cK+16)))
	iT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iS)+8))))
	iU = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	iV = *(*int32)(unsafe.Add(a, uint32(l0)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	aH = *(*int32)(unsafe.Add(a, uint32(iW)))
	if base.B2i32(uint32(aH) < 25493792)|base.B2i32(25494656 <= uint32(aH)) != 0 {
		goto cT
	}
	cL = 25494368
	if uint32(aH) < uint32(cL) {
		goto cU
	}
	cM = cL
cV:
	if uint32(aH) < 25494080 {
		goto cW
	}
	cN = cM
cX:
	ba = base.I32_div_s(aH-cN, int32(24))
	if base.B2i32(14 < uint32(ba))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ba)%32))&1 == 0) != 0 {
		goto cY
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ba<<2)+uint32(_consts[9])))
	cO = iX
cZ:
	iY = base.I32_div_u_s(iT-iU, cO)
	aj = iY
Q:
	if uint32(aj) < uint32(l2) {
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if cP != 0 {
		ak = cP
		goto R
	}
	n = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(iZ-16))))
	if i0&8 != 0 {
		L = n
		goto t
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if fn&-4294967296 == -515396075520 {
		L = n
		goto t
	}
	cQ = base.I32_wrap_i64(fn)
	if cQ == 0 {
		L = n
		goto t
	}
	fo = *(*int64)(unsafe.Add(a, uint32(cQ+40)))
	if base.B2i32(fo&8 == 0) == 0 {
		goto c0
	}
	if fo&16 == 0 {
		L = n
		goto t
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if i1 != 0 {
		L = n
		goto t
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if i2 != 0 {
		L = n
		goto t
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if i3 != 0 {
		L = 1
		goto t
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	L = base.B2i32(i4 != 0)
t:
	cR = L
c1:
	if cR != 0 {
		ak = n
		goto R
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(i5-16))))
	if i6&8 == 0 {
		ak = n
		goto R
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	i7 = *(*int32)(unsafe.Add(a, uint32(cS)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	if i9 != 25489056 {
		ak = n
		goto R
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if ja == 0 {
		ak = n
		goto R
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cS+16)))
	jc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jb)+8))))
	jd = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	je = *(*int32)(unsafe.Add(a, uint32(l1)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	aI = *(*int32)(unsafe.Add(a, uint32(jf)))
	if base.B2i32(uint32(aI) < 25493792)|base.B2i32(25494656 <= uint32(aI)) != 0 {
		goto c2
	}
	cT = 25494368
	if uint32(aI) < uint32(cT) {
		goto c3
	}
	cU = cT
c4:
	if uint32(aI) < 25494080 {
		goto c5
	}
	cV = cU
c6:
	bb = base.I32_div_s(aI-cV, int32(24))
	if base.B2i32(14 < uint32(bb))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bb)%32))&1 == 0) != 0 {
		goto c7
	}
	jg = *(*int32)(unsafe.Add(a, uint32(bb<<2)+uint32(_consts[9])))
	cW = jg
c8:
	jh = base.I32_div_u_s(jc-jd, cW)
	ak = jh
R:
	if uint32(ak) < uint32(l2) {
		goto c
	}
	fp = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if fp&-4294967296 != -523986010112 {
		goto c9
	}
	bc = 0
da:
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ji-16))))
	if jj&8 != 0 {
		goto db
	}
	if l2 == 0 {
		goto a
	}
	cY = l2 << 2
	if cY == 0 {
		goto a
	}
	b = bc
	c = cY
	goto b
ah:
	cp = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if cp != 0 {
		ah = cp
		goto S
	}
	j = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h1-16))))
	if h2&8 != 0 {
		I = j
		goto u
	}
	fg = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if fg&-4294967296 == -515396075520 {
		I = j
		goto u
	}
	cq = base.I32_wrap_i64(fg)
	if cq == 0 {
		I = j
		goto u
	}
	fh = *(*int64)(unsafe.Add(a, uint32(cq+40)))
	if base.B2i32(fh&8 == 0) == 0 {
		goto dc
	}
	if fh&16 == 0 {
		I = j
		goto u
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if h3 != 0 {
		I = j
		goto u
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if h4 != 0 {
		I = j
		goto u
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if h5 != 0 {
		I = 1
		goto u
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	I = base.B2i32(h6 != 0)
u:
	cr = I
dd:
	if cr != 0 {
		ah = j
		goto S
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(h7-16))))
	if h8&8 == 0 {
		ah = j
		goto S
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	h9 = *(*int32)(unsafe.Add(a, uint32(cs)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	if ib != 25489056 {
		ah = j
		goto S
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ic == 0 {
		ah = j
		goto S
	}
	id = *(*int32)(unsafe.Add(a, uint32(cs+16)))
	ie = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(id)+8))))
	ig = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	ih = *(*int32)(unsafe.Add(a, uint32(l0)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	aF = *(*int32)(unsafe.Add(a, uint32(ii)))
	if base.B2i32(uint32(aF) < 25493792)|base.B2i32(25494656 <= uint32(aF)) != 0 {
		goto de
	}
	ct = 25494368
	if uint32(aF) < uint32(ct) {
		goto df
	}
	cu = ct
dg:
	if uint32(aF) < 25494080 {
		goto dh
	}
	cv = cu
di:
	a7 = base.I32_div_s(aF-cv, int32(24))
	if base.B2i32(14 < uint32(a7))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(a7)%32))&1 == 0) != 0 {
		goto dj
	}
	ij = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[9])))
	cw = ij
dk:
	ik = base.I32_div_u_s(ie-ig, cw)
	ah = ik
S:
	if uint32(ah) < uint32(l2) {
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if cx != 0 {
		ai = cx
		goto T
	}
	k = 0
	il = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(il-16))))
	if im&8 != 0 {
		J = k
		goto v
	}
	fi = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if fi&-4294967296 == -515396075520 {
		J = k
		goto v
	}
	cy = base.I32_wrap_i64(fi)
	if cy == 0 {
		J = k
		goto v
	}
	fj = *(*int64)(unsafe.Add(a, uint32(cy+40)))
	if base.B2i32(fj&8 == 0) == 0 {
		goto dl
	}
	if fj&16 == 0 {
		J = k
		goto v
	}
	in = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if in != 0 {
		J = k
		goto v
	}
	io = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if io != 0 {
		J = k
		goto v
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if ip != 0 {
		J = 1
		goto v
	}
	iq = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	J = base.B2i32(iq != 0)
v:
	cz = J
dm:
	if cz != 0 {
		ai = k
		goto T
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(ir-16))))
	if is&8 == 0 {
		ai = k
		goto T
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	it = *(*int32)(unsafe.Add(a, uint32(cA)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	if iv != 25489056 {
		ai = k
		goto T
	}
	iw = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if iw == 0 {
		ai = k
		goto T
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cA+16)))
	iy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ix)+8))))
	iz = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	iA = *(*int32)(unsafe.Add(a, uint32(l1)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	aG = *(*int32)(unsafe.Add(a, uint32(iB)))
	if base.B2i32(uint32(aG) < 25493792)|base.B2i32(25494656 <= uint32(aG)) != 0 {
		goto dn
	}
	cB = 25494368
	if uint32(aG) < uint32(cB) {
		goto do
	}
	cC = cB
dp:
	if uint32(aG) < 25494080 {
		goto dq
	}
	cD = cC
dr:
	a8 = base.I32_div_s(aG-cD, int32(24))
	if base.B2i32(14 < uint32(a8))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(a8)%32))&1 == 0) != 0 {
		goto ds
	}
	iC = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[9])))
	cE = iC
dt:
	iD = base.I32_div_u_s(iy-iz, cE)
	ai = iD
T:
	if uint32(ai) < uint32(l2) {
		goto c
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if fk&-4294967296 != -523986010112 {
		goto du
	}
	a9 = 0
dv:
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(iE-16))))
	if iF&8 != 0 {
		goto dw
	}
	if l2 == 0 {
		goto a
	}
	cG = l2 << 1
	if cG == 0 {
		goto a
	}
	b = a9
	c = cG
	goto b
ag:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if b7 != 0 {
		af = b7
		goto U
	}
	h = 0
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(hn-16))))
	if ho&8 != 0 {
		G = h
		goto w
	}
	fb = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if fb&-4294967296 == -515396075520 {
		G = h
		goto w
	}
	b8 = base.I32_wrap_i64(fb)
	if b8 == 0 {
		G = h
		goto w
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b8+40)))
	if base.B2i32(fc&8 == 0) == 0 {
		goto dx
	}
	if fc&16 == 0 {
		G = h
		goto w
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if hp != 0 {
		G = h
		goto w
	}
	hq = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if hq != 0 {
		G = h
		goto w
	}
	hr = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if hr != 0 {
		G = 1
		goto w
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	G = base.B2i32(hs != 0)
w:
	b9 = G
dy:
	if b9 != 0 {
		af = h
		goto U
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(ht-16))))
	if hu&8 == 0 {
		af = h
		goto U
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	hv = *(*int32)(unsafe.Add(a, uint32(ca)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	if hx != 25489056 {
		af = h
		goto U
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if hy == 0 {
		af = h
		goto U
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ca+16)))
	hA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hz)+8))))
	hB = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	hC = *(*int32)(unsafe.Add(a, uint32(l0)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	aD = *(*int32)(unsafe.Add(a, uint32(hD)))
	if base.B2i32(uint32(aD) < 25493792)|base.B2i32(25494656 <= uint32(aD)) != 0 {
		goto dz
	}
	cb = 25494368
	if uint32(aD) < uint32(cb) {
		goto dA
	}
	cc = cb
dB:
	if uint32(aD) < 25494080 {
		goto dC
	}
	cd = cc
dD:
	a4 = base.I32_div_s(aD-cd, int32(24))
	if base.B2i32(14 < uint32(a4))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(a4)%32))&1 == 0) != 0 {
		goto dE
	}
	hE = *(*int32)(unsafe.Add(a, uint32(a4<<2)+uint32(_consts[9])))
	ce = hE
dF:
	hF = base.I32_div_u_s(hA-hB, ce)
	af = hF
U:
	if uint32(af) < uint32(l2) {
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if cf != 0 {
		ag = cf
		goto V
	}
	i = 0
	hG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(hG-16))))
	if hH&8 != 0 {
		H = i
		goto x
	}
	fd = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if fd&-4294967296 == -515396075520 {
		H = i
		goto x
	}
	cg = base.I32_wrap_i64(fd)
	if cg == 0 {
		H = i
		goto x
	}
	fe = *(*int64)(unsafe.Add(a, uint32(cg+40)))
	if base.B2i32(fe&8 == 0) == 0 {
		goto dG
	}
	if fe&16 == 0 {
		H = i
		goto x
	}
	hI = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if hI != 0 {
		H = i
		goto x
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if hJ != 0 {
		H = i
		goto x
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if hK != 0 {
		H = 1
		goto x
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	H = base.B2i32(hL != 0)
x:
	ch = H
dH:
	if ch != 0 {
		ag = i
		goto V
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(hM-16))))
	if hN&8 == 0 {
		ag = i
		goto V
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	hO = *(*int32)(unsafe.Add(a, uint32(ci)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	if hQ != 25489056 {
		ag = i
		goto V
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if hR == 0 {
		ag = i
		goto V
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ci+16)))
	hT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hS)+8))))
	hU = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	hV = *(*int32)(unsafe.Add(a, uint32(l1)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	aE = *(*int32)(unsafe.Add(a, uint32(hW)))
	if base.B2i32(uint32(aE) < 25493792)|base.B2i32(25494656 <= uint32(aE)) != 0 {
		goto dI
	}
	cj = 25494368
	if uint32(aE) < uint32(cj) {
		goto dJ
	}
	ck = cj
dK:
	if uint32(aE) < 25494080 {
		goto dL
	}
	cl = ck
dM:
	a5 = base.I32_div_s(aE-cl, int32(24))
	if base.B2i32(14 < uint32(a5))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(a5)%32))&1 == 0) != 0 {
		goto dN
	}
	hX = *(*int32)(unsafe.Add(a, uint32(a5<<2)+uint32(_consts[9])))
	cm = hX
dO:
	hY = base.I32_div_u_s(hT-hU, cm)
	ag = hY
V:
	if uint32(ag) < uint32(l2) {
		goto c
	}
	ff = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if ff&-4294967296 != -523986010112 {
		goto dP
	}
	a6 = 0
dQ:
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ-16))))
	if h0&8 != 0 {
		goto dR
	}
	if l2 == 0 {
		goto a
	}
	co = l2 << 1
	if co == 0 {
		goto a
	}
	b = a6
	c = co
	goto b
af:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bR != 0 {
		ad = bR
		goto W
	}
	f = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(gJ-16))))
	if gK&8 != 0 {
		E = f
		goto y
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if e6&-4294967296 == -515396075520 {
		E = f
		goto y
	}
	bS = base.I32_wrap_i64(e6)
	if bS == 0 {
		E = f
		goto y
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(bS+40)))
	if base.B2i32(e7&8 == 0) == 0 {
		goto dS
	}
	if e7&16 == 0 {
		E = f
		goto y
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if gL != 0 {
		E = f
		goto y
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if gM != 0 {
		E = f
		goto y
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if gN != 0 {
		E = 1
		goto y
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	E = base.B2i32(gO != 0)
y:
	bT = E
dT:
	if bT != 0 {
		ad = f
		goto W
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(gP-16))))
	if gQ&8 == 0 {
		ad = f
		goto W
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	gR = *(*int32)(unsafe.Add(a, uint32(bU)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	if gT != 25489056 {
		ad = f
		goto W
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if gU == 0 {
		ad = f
		goto W
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bU+16)))
	gW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gV)+8))))
	gX = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	gY = *(*int32)(unsafe.Add(a, uint32(l0)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	aB = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if base.B2i32(uint32(aB) < 25493792)|base.B2i32(25494656 <= uint32(aB)) != 0 {
		goto dU
	}
	bV = 25494368
	if uint32(aB) < uint32(bV) {
		goto dV
	}
	bW = bV
dW:
	if uint32(aB) < 25494080 {
		goto dX
	}
	bX = bW
dY:
	a1 = base.I32_div_s(aB-bX, int32(24))
	if base.B2i32(14 < uint32(a1))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(a1)%32))&1 == 0) != 0 {
		goto dZ
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(a1<<2)+uint32(_consts[9])))
	bY = g0
d0:
	g1 = base.I32_div_u_s(gW-gX, bY)
	ad = g1
W:
	if uint32(ad) < uint32(l2) {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if bZ != 0 {
		ae = bZ
		goto X
	}
	g = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g2-16))))
	if g3&8 != 0 {
		F = g
		goto z
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if e8&-4294967296 == -515396075520 {
		F = g
		goto z
	}
	b0 = base.I32_wrap_i64(e8)
	if b0 == 0 {
		F = g
		goto z
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b0+40)))
	if base.B2i32(e9&8 == 0) == 0 {
		goto d1
	}
	if e9&16 == 0 {
		F = g
		goto z
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if g4 != 0 {
		F = g
		goto z
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if g5 != 0 {
		F = g
		goto z
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if g6 != 0 {
		F = 1
		goto z
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	F = base.B2i32(g7 != 0)
z:
	b1 = F
d2:
	if b1 != 0 {
		ae = g
		goto X
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g8-16))))
	if g9&8 == 0 {
		ae = g
		goto X
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ha = *(*int32)(unsafe.Add(a, uint32(b2)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	if hc != 25489056 {
		ae = g
		goto X
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if hd == 0 {
		ae = g
		goto X
	}
	he = *(*int32)(unsafe.Add(a, uint32(b2+16)))
	hf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(he)+8))))
	hg = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	hh = *(*int32)(unsafe.Add(a, uint32(l1)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	aC = *(*int32)(unsafe.Add(a, uint32(hi)))
	if base.B2i32(uint32(aC) < 25493792)|base.B2i32(25494656 <= uint32(aC)) != 0 {
		goto d3
	}
	b3 = 25494368
	if uint32(aC) < uint32(b3) {
		goto d4
	}
	b4 = b3
d5:
	if uint32(aC) < 25494080 {
		goto d6
	}
	b5 = b4
d7:
	a2 = base.I32_div_s(aC-b5, int32(24))
	if base.B2i32(14 < uint32(a2))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(a2)%32))&1 == 0) != 0 {
		goto d8
	}
	hj = *(*int32)(unsafe.Add(a, uint32(a2<<2)+uint32(_consts[9])))
	b6 = hj
d9:
	hk = base.I32_div_u_s(hf-hg, b6)
	ae = hk
X:
	if uint32(ae) < uint32(l2) {
		goto c
	}
	fa = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if fa&-4294967296 != -523986010112 {
		goto ea
	}
	a3 = 0
eb:
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(hl-16))))
	if hm&8 != 0 {
		goto ec
	}
	if l2 == 0 {
		goto a
	}
	b = a3
	c = l2
	goto b
ae:
	bB = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bB != 0 {
		ab = bB
		goto Y
	}
	d = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4-16))))
	if f5&8 != 0 {
		C = d
		goto A
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if e1&-4294967296 == -515396075520 {
		C = d
		goto A
	}
	bC = base.I32_wrap_i64(e1)
	if bC == 0 {
		C = d
		goto A
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(bC+40)))
	if base.B2i32(e2&8 == 0) == 0 {
		goto ed
	}
	if e2&16 == 0 {
		C = d
		goto A
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if f6 != 0 {
		C = d
		goto A
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if f7 != 0 {
		C = d
		goto A
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if f8 != 0 {
		C = 1
		goto A
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	C = base.B2i32(f9 != 0)
A:
	bD = C
ee:
	if bD != 0 {
		ab = d
		goto Y
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga-16))))
	if gb&8 == 0 {
		ab = d
		goto Y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	gc = *(*int32)(unsafe.Add(a, uint32(bE)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	if ge != 25489056 {
		ab = d
		goto Y
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if gf == 0 {
		ab = d
		goto Y
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bE+16)))
	gh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gg)+8))))
	gi = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	gj = *(*int32)(unsafe.Add(a, uint32(l0)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	az = *(*int32)(unsafe.Add(a, uint32(gk)))
	if base.B2i32(uint32(az) < 25493792)|base.B2i32(25494656 <= uint32(az)) != 0 {
		goto ef
	}
	bF = 25494368
	if uint32(az) < uint32(bF) {
		goto eg
	}
	bG = bF
eh:
	if uint32(az) < 25494080 {
		goto ei
	}
	bH = bG
ej:
	aY = base.I32_div_s(az-bH, int32(24))
	if base.B2i32(14 < uint32(aY))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aY)%32))&1 == 0) != 0 {
		goto ek
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aY<<2)+uint32(_consts[9])))
	bI = gl
el:
	gm = base.I32_div_u_s(gh-gi, bI)
	ab = gm
Y:
	if uint32(ab) < uint32(l2) {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if bJ != 0 {
		ac = bJ
		goto Z
	}
	e = 0
	gn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(gn-16))))
	if gp&8 != 0 {
		D = e
		goto B
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if e3&-4294967296 == -515396075520 {
		D = e
		goto B
	}
	bK = base.I32_wrap_i64(e3)
	if bK == 0 {
		D = e
		goto B
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(bK+40)))
	if base.B2i32(e4&8 == 0) == 0 {
		goto em
	}
	if e4&16 == 0 {
		D = e
		goto B
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if gq != 0 {
		D = e
		goto B
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if gr != 0 {
		D = e
		goto B
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if gs != 0 {
		D = 1
		goto B
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	D = base.B2i32(gt != 0)
B:
	bL = D
en:
	if bL != 0 {
		ac = e
		goto Z
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(gu-16))))
	if gv&8 == 0 {
		ac = e
		goto Z
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	gw = *(*int32)(unsafe.Add(a, uint32(bM)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	if gy != 25489056 {
		ac = e
		goto Z
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if gz == 0 {
		ac = e
		goto Z
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bM+16)))
	gB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gA)+8))))
	gC = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	gD = *(*int32)(unsafe.Add(a, uint32(l1)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	aA = *(*int32)(unsafe.Add(a, uint32(gE)))
	if base.B2i32(uint32(aA) < 25493792)|base.B2i32(25494656 <= uint32(aA)) != 0 {
		goto eo
	}
	bN = 25494368
	if uint32(aA) < uint32(bN) {
		goto ep
	}
	bO = bN
eq:
	if uint32(aA) < 25494080 {
		goto er
	}
	bP = bO
es:
	aZ = base.I32_div_s(aA-bP, int32(24))
	if base.B2i32(14 < uint32(aZ))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aZ)%32))&1 == 0) != 0 {
		goto et
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aZ<<2)+uint32(_consts[9])))
	bQ = gF
eu:
	gG = base.I32_div_u_s(gB-gC, bQ)
	ac = gG
Z:
	if uint32(ac) < uint32(l2) {
		goto c
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if e5&-4294967296 != -523986010112 {
		goto ev
	}
	a0 = 0
ew:
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH-16))))
	if gI&8 != 0 {
		goto ex
	}
	if l2 == 0 {
		goto a
	}
	b = a0
	c = l2
	goto b
aa:
	bz = 25494080
	goto ab
ac:
	bA = 25493792
	goto ad
ed:
	bD = 1
	goto ee
ek:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	bI = 1
	goto el
eg:
	bG = 25494080
	goto eh
ei:
	bH = 25493792
	goto ej
em:
	bL = 1
	goto en
et:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	bQ = 1
	goto eu
ep:
	bO = 25494080
	goto eq
er:
	bP = 25493792
	goto es
ev:
	a0 = base.I32_wrap_i64(e5)
	goto ew
ex:
	if l2 == 0 {
		goto a
	}
	b = a0
	c = l2
	goto b
dS:
	bT = 1
	goto dT
dZ:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	bY = 1
	goto d0
dV:
	bW = 25494080
	goto dW
dX:
	bX = 25493792
	goto dY
d1:
	b1 = 1
	goto d2
d8:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	b6 = 1
	goto d9
d4:
	b4 = 25494080
	goto d5
d6:
	b5 = 25493792
	goto d7
ea:
	a3 = base.I32_wrap_i64(fa)
	goto eb
ec:
	if l2 == 0 {
		goto a
	}
	b = a3
	c = l2
	goto b
dx:
	b9 = 1
	goto dy
dE:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	ce = 1
	goto dF
dA:
	cc = 25494080
	goto dB
dC:
	cd = 25493792
	goto dD
dG:
	ch = 1
	goto dH
dN:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	cm = 1
	goto dO
dJ:
	ck = 25494080
	goto dK
dL:
	cl = 25493792
	goto dM
dP:
	a6 = base.I32_wrap_i64(ff)
	goto dQ
dR:
	cn = l2 << 1
	if cn == 0 {
		goto a
	}
	b = a6
	c = cn
	goto b
dc:
	cr = 1
	goto dd
dj:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
de:
	cw = 1
	goto dk
df:
	cu = 25494080
	goto dg
dh:
	cv = 25493792
	goto di
dl:
	cz = 1
	goto dm
ds:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	cE = 1
	goto dt
do:
	cC = 25494080
	goto dp
dq:
	cD = 25493792
	goto dr
du:
	a9 = base.I32_wrap_i64(fk)
	goto dv
dw:
	cF = l2 << 1
	if cF == 0 {
		goto a
	}
	b = a9
	c = cF
	goto b
cR:
	cJ = 1
	goto cS
cY:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	cO = 1
	goto cZ
cU:
	cM = 25494080
	goto cV
cW:
	cN = 25493792
	goto cX
c0:
	cR = 1
	goto c1
c7:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	cW = 1
	goto c8
c3:
	cU = 25494080
	goto c4
c5:
	cV = 25493792
	goto c6
c9:
	bc = base.I32_wrap_i64(fp)
	goto da
db:
	cX = l2 << 2
	if cX == 0 {
		goto a
	}
	b = bc
	c = cX
	goto b
cw:
	c1 = 1
	goto cx
cD:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	c6 = 1
	goto cE
cz:
	c4 = 25494080
	goto cA
cB:
	c5 = 25493792
	goto cC
cF:
	c9 = 1
	goto cG
cM:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	de = 1
	goto cN
cI:
	dc = 25494080
	goto cJ
cK:
	dd = 25493792
	goto cL
cO:
	bf = base.I32_wrap_i64(fu)
	goto cP
cQ:
	df = l2 << 2
	if df == 0 {
		goto a
	}
	b = bf
	c = df
	goto b
cb:
	dj = 1
	goto cc
ci:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	do = 1
	goto cj
ce:
	dm = 25494080
	goto cf
cg:
	dn = 25493792
	goto ch
ck:
	dr = 1
	goto cl
cr:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	dw = 1
	goto cs
cn:
	du = 25494080
	goto co
cp:
	dv = 25493792
	goto cq
ct:
	bi = base.I32_wrap_i64(fz)
	goto cu
cv:
	dx = l2 << 2
	if dx == 0 {
		goto a
	}
	b = bi
	c = dx
	goto b
bQ:
	dB = 1
	goto bR
bX:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	dG = 1
	goto bY
bT:
	dE = 25494080
	goto bU
bV:
	dF = 25493792
	goto bW
bZ:
	dJ = 1
	goto b0
b6:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	dO = 1
	goto b7
b2:
	dM = 25494080
	goto b3
b4:
	dN = 25493792
	goto b5
b8:
	bl = base.I32_wrap_i64(fE)
	goto b9
ca:
	dP = l2 << 3
	if dP == 0 {
		goto a
	}
	b = bl
	c = dP
	goto b
bv:
	dT = 1
	goto bw
bC:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	dY = 1
	goto bD
by:
	dW = 25494080
	goto bz
bA:
	dX = 25493792
	goto bB
bE:
	d1 = 1
	goto bF
bL:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	d6 = 1
	goto bM
bH:
	d4 = 25494080
	goto bI
bJ:
	d5 = 25493792
	goto bK
bN:
	bo = base.I32_wrap_i64(fJ)
	goto bO
bP:
	if l2 == 0 {
		goto a
	}
	b = bo
	c = l2
	goto b
ba:
	d9 = 1
	goto bb
bh:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	ee = 1
	goto bi
bd:
	ec = 25494080
	goto be
bf:
	ed = 25493792
	goto bg
bj:
	eh = 1
	goto bk
bq:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	em = 1
	goto br
bm:
	ek = 25494080
	goto bn
bo:
	el = 25493792
	goto bp
bs:
	br = base.I32_wrap_i64(fO)
	goto bt
bu:
	en = l2 << 3
	if en == 0 {
		goto a
	}
	b = br
	c = en
	goto b
aP:
	er = 1
	goto aQ
aW:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	ew = 1
	goto aX
aS:
	eu = 25494080
	goto aT
aU:
	ev = 25493792
	goto aV
aY:
	ez = 1
	goto aZ
a5:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	eE = 1
	goto a6
a1:
	eC = 25494080
	goto a2
a3:
	eD = 25493792
	goto a4
a7:
	bu = base.I32_wrap_i64(fT)
	goto a8
a9:
	eF = l2 << 3
	if eF == 0 {
		goto a
	}
	b = bu
	c = eF
	goto b
as:
	eJ = 1
	goto at
az:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
au:
	eO = 1
	goto aA
av:
	eM = 25494080
	goto aw
ax:
	eN = 25493792
	goto ay
aB:
	eR = 1
	goto aC
aI:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	eW = 1
	goto aJ
aE:
	eU = 25494080
	goto aF
aG:
	eV = 25493792
	goto aH
aK:
	bx = base.I32_wrap_i64(fY)
	goto aL
aM:
	eX = l2 << 1
	if eX == 0 {
		goto a
	}
	b = bx
	c = eX
	goto b
aN:
	eZ = base.I32_wrap_i64(fZ)
	goto aO
aq:
	e0 = base.I32_wrap_i64(f0)
	goto ar
}
func Fn6686(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, fo, c, R, ap, bQ, bR, fp, fq, fr, aq, G, ar, as, bS, fs int32
	var bT, bU, bV, bW, at, bX, ft, bY, au, fu, fv, fw, fx, bZ, b0, fy int32
	var av, f, b1, aw, S, b2, H, ax, fz, fA, fB, fC, b3, fD, fE, b4 int32
	var b5, b6, ay, fF, I, q, fG, fH, b7, fI, fJ, az, fK, J, b8, b9 int32
	var T, ca, cb, cc, aA, cd, ce, cf, cg, ch, ci, cj, fL, r, fM, fN int32
	var fO, ck, cl, fP, cm, cn, co, cp, aB, aC, aD, cq, cr, cs, aE, ct int32
	var aF, cu, cv, cw, cx, cy, cz, aG, aH, aI, cA, fQ, s, fR, fS, fT int32
	var cB, cC, fU, cD, cE, cF, aJ, aK, aL, cG, cH, cI, aM, cJ, aN, cK int32
	var cL, cM, cN, cO, fV, fW, fX, aO, fY, aP, cP, aQ, fZ, aR, cQ, cR int32
	var f0, U, f1, t, u, cS, j, V, W, cT, cU, K, f2, cV, f3, cW int32
	var aS, aT, f4, f5, cX, cY, v, f6, cZ, aU, c0, c1, c2, aV, c3, f7 int32
	var f8, c4, f9, k, ga, c5, c6, c7, c8, c9, aW, da, gb, gc, gd, db int32
	var dc, ge, dd, gf, X, Y, Z, gg, gh, de, gi, gj, aX, df, dg, dh int32
	var di, g, aY, l, dj, w, x, dk, gk, dl, aa, dm, gl, aZ, dn, gm int32
	var do, dp, dq, gn, a0, dr, gp, ds, dt, gq, gr, gs, gt, gu, gv, a1 int32
	var du, gw, gx, dv, y, a2, dw, dx, n, dy, gy, dz, gz, gA, dA, gB int32
	var gC, ab, a3, a4, dB, dC, gD, dD, dE, dF, a5, dG, dH, z, gE, gF int32
	var L, e, a6, dI, dJ, dK, ac, dL, dM, a7, gG, A, gH, dN, gI, dO int32
	var dP, gJ, dQ, dR, dS, dT, a8, a9, ba, dU, dV, dW, bb, dX, bc, dY int32
	var dZ, bd, d0, be, d1, bf, d2, d3, gK, bg, N, bh, d4, ad, d5, d6 int32
	var bi, gL, B, gM, d7, gN, d8, d9, gO, ea, eb, ec, ed, bj, bk, bl int32
	var ee, ef, eg, bm, eh, bn, ei, gP, gQ, bo, gR, ej, gS, gT, ek, el int32
	var gU, gV, ae, gW, em, h, en, gX, d, af, ag, bp, eo, ep, eq, ah int32
	var er, es, bq, gY, C, gZ, g0, et, g1, g2, g3, eu, ev, g4, ew, ex int32
	var ey, g5, ez, br, bs, bt, eA, eB, eC, bu, eD, bv, g6, eE, bw, eF int32
	var bx, by, eG, eH, g7, bz, O, bA, eI, ai, eJ, eK, bB, g8, D, g9 int32
	var ha, eL, hb, hc, hd, eM, eN, he, eO, eP, eQ, hf, eR, bC, bD, bE int32
	var eS, eT, eU, bF, eV, bG, eW, hg, hh, bH, aj, P, eX, hi, hj, eY int32
	var o, eZ, E, F, e0, hk, e1, ak, e2, hl, bI, e3, hm, e4, e5, e6 int32
	var hn, bJ, e7, ho, e8, e9, hp, hq, hr, hs, ht, hu, bK, fa, hv, hw int32
	var bL int32
	var fb, fc, fd, fe, ff, fg, fh, fi, hx, fj, hy, hz, bM, bN, hA, hB int64
	var al, am, fk, hC, p, fl, hD, fm, hE, hF, bO, bP, hG, hH, an, ao int64
	var fn, hI, Q int64
	_ = gW
	i = 0
	fo = m.G0
	c = fo - 240
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bR = 3
	if bQ&bR != bR {
		f = i
		goto a
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if fp&16 == 0 {
		f = i
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(fq-12)))
	if fr != 0 {
		f = i
		goto a
	}
	aq = bQ & -4
	fb = *(*int64)(unsafe.Add(a, uint32(aq+16)))
	G = base.I32_wrap_i64(fb)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(G)+38)))
	if ar&3 != 1 {
		f = i
		goto a
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(G)+36)))
	if as == 0 {
		goto q
	}
	if ar&1 != 0 {
		goto I
	}
	bS = 24
J:
	fs = *(*int32)(unsafe.Add(a, uint32(G+bS)))
	bT = fs << 2
	bU = 40
	if fb&-4294967296 == -523986010112 {
		goto K
	}
	bV = G + bU
L:
	bW = ap
	at = bT + bV + ar<<26>>31&bT
	bX = as << 2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	au = *(*int32)(unsafe.Add(a, uint32(bY)))
	fu = *(*int32)(unsafe.Add(a, uint32(at)))
	if au != fu {
		goto N
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if fv&16 == 0 {
		goto O
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(fw-12)))
	if fx == 0 {
		goto P
	}
	f = 0
a:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 | 1
	b1 = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b1
	aw = i
	S = R
	b2 = i
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 0
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	if fz&16 == H {
		goto R
	}
	fA = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(fA-12)))
	if fB != 0 {
		goto S
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if fC == aw {
		goto T
	}
	b4 = aw
U:
	b5 = -1640531527
	b6 = ax*b5 ^ base.I32_rotl(b2, int32(5))
	ay = b6 * b5
	fF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(fF+b4<<2))) = ax
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	q = I + 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	fG = *(*int32)(unsafe.Add(a, uint32(S)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	b7 = *(*int32)(unsafe.Add(a, uint32(fH)+8))
	if b7 != 0 {
		aw = q
		S = b7
		b2 = ay
		goto Q
	}
	if q == 0 {
		goto V
	}
	fI = *(*int32)(unsafe.Add(a, uint32(R)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	az = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(az)+236))
	if fK == 0 {
		t = q
		u = H
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(az)+232))
	b8 = -2
	b9 = b6 * -480352335
	if uint32(b9) <= 1 {
		goto W
	}
	T = b9 & b8
X:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(az)+224)))
	cb = int32(uint32(T) >> (uint(ca) % 32))
	cc = cb << 2
	aA = *(*int32)(unsafe.Add(a, uint32(J+cc)))
	if aA == 0 {
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ce = cd + 4
	cf = *(*int32)(unsafe.Add(a, uint32(cd)))
	cg = 32 - ca
	if J != 0 {
		goto Y
	}
	ch = 0
Z:
	ci = J + ch<<2
	if aA&-2 != T {
		goto h
	}
	cj = cc + ci
	fL = *(*int32)(unsafe.Add(a, uint32(cj)))
	fc = *(*int64)(unsafe.Add(a, uint32(fL+16)))
	r = base.I32_wrap_i64(fc)
	fM = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if fM != ay {
		goto h
	}
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(r)+36)))
	if I != fN {
		goto h
	}
	fO = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if fO != cf {
		goto h
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(r)+38)))
	if ck&1 != 0 {
		goto aa
	}
	cl = 24
ab:
	fP = *(*int32)(unsafe.Add(a, uint32(r+cl)))
	cm = fP << 2
	cn = 40
	if fc&-4294967296 == -523986010112 {
		goto ac
	}
	co = r + cn
ad:
	cp = I << 2
	aB = 0
	if cp == aB {
		aF = aB
		goto r
	}
	aC = cm + co + ck<<26>>31&cm
	aD = ce
	cq = cp
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if cr == cs {
		goto af
	}
	aF = cr - cs
r:
	if aF == 0 {
		cM = aA
		cN = cj
		goto s
	}
h:
	cu = -1
	cv = int32(int64(cu<<(uint(cg)%32)) ^ int64(cu))
	cw = cv & (cb + 1)
	cx = *(*int32)(unsafe.Add(a, uint32(J+cw<<2)))
	if cx == 0 {
		goto g
	}
	cy = 2
	cz = I << (uint(cy) % 32)
	aG = cy
	aH = cw
	aI = cx
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI&-2 != T {
		goto i
	}
	cA = ci + aH<<2
	fQ = *(*int32)(unsafe.Add(a, uint32(cA)))
	fd = *(*int64)(unsafe.Add(a, uint32(fQ+16)))
	s = base.I32_wrap_i64(fd)
	fR = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if fR != ay {
		goto i
	}
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(s)+36)))
	if I != fS {
		goto i
	}
	fT = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if fT != cf {
		goto i
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(s)+38)))
	if cB&1 != 0 {
		goto ah
	}
	cC = 24
ai:
	fU = *(*int32)(unsafe.Add(a, uint32(s+cC)))
	cD = fU << 2
	cE = 40
	if fd&-4294967296 == -523986010112 {
		goto aj
	}
	cF = s + cE
ak:
	aJ = 0
	if cz == aJ {
		aN = aJ
		goto t
	}
	aK = cD + cF + cB<<26>>31&cD
	aL = ce
	cG = cz
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if cH == cI {
		goto am
	}
	aN = cH - cI
t:
	if aN == 0 {
		cM = aI
		cN = cA
		goto s
	}
i:
	cK = (aG + aH) & cv
	cL = *(*int32)(unsafe.Add(a, uint32(J+cK<<2)))
	if cL != 0 {
		aG = aG + 1
		aH = cK
		aI = cL
		goto ag
	}
g:
	t = q
	u = 0
b:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if b1 != cS {
		goto an
	}
ao:
	j = u
	V = t
ap:
	if j != 0 {
		goto aq
	}
	cU = i
ar:
	K = 0
	if V == K {
		v = K
		goto j
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = f2
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(f3)))
	aS = *(*int32)(unsafe.Add(a, uint32(cW)))
	if base.B2i32(25493792 <= uint32(aS))&base.B2i32(uint32(aS) < 25494656) != 0 {
		v = K
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if aT != 0 {
		goto at
	}
au:
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if cX != 0 {
		cV = cX
		goto as
	}
	if uint32(V) <= 65536 {
		goto av
	}
	cY = 0
aw:
	v = cY
j:
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cZ = c + 160
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cZ
	ff = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = ff
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 25358704
	aU = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = aU
	c0 = c + 184
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = c0
	c1 = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = c1
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = f6
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = ff
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aU
	c2 = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = c2
	aV = c + 168
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	f7 = *(*int32)(unsafe.Add(a, uint32(c3)))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+4)))
	if f8&48 == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 44
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+91)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 27
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25361960
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cZ
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 12
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c5 = c + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ga
	*(*uint8)(unsafe.Add(a, uint32(c)+93)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 108
	m.StepsLeft = b - 1
	c6 = Fn6680(m, c5, l0)
	a = m.M
	b = m.StepsLeft
	if c6 == k {
		goto ay
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	c9 = base.B2i32(c8 != 2)
	aW = *(*int32)(unsafe.Add(a, uint32(c)+88))
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	gb = *(*int32)(unsafe.Add(a, uint32(da)))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+4)))
	if gc&16 == 0 {
		X = c9
		Y = j
		Z = aW
		goto m
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+94)))
	db = 1
	dc = gd ^ db
	if dc&db != 0 {
		goto az
	}
	ge = *(*int32)(unsafe.Add(a, uint32(da)+12))
	dd = ge - 16
	gf = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = gf | 256
	X = c9
	Y = j
	Z = aW
m:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25361960
	gg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gh
	de = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if de != 0 {
		goto aA
	}
aB:
	gi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gj
	if c6 == 0 {
		P = Y
		goto n
	}
	aX = X
	df = Z
aC:
	dg = 0
	if aX != 0 {
		goto aD
	}
	dh = dg
aE:
	if cU != 0 {
		goto aF
	}
	di = 0
aG:
	m.StepsLeft = b - 1
	g = Fn6688(m, l0, l1, aV, aX, di, v, df)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		P = dg
		goto n
	}
	fg = *(*int64)(unsafe.Add(a, uint32(g+16)))
	aY = base.I32_wrap_i64(fg)
	if fg&-4294967296 != -523986010112 {
		goto aH
	}
	l = 0
aI:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dj
	w = *(*int32)(unsafe.Add(a, uint32(dj&-1048576)))
	if w != 0 {
		goto aJ
	}
aK:
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a1 = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = a1 + 92
	du = *(*int32)(unsafe.Add(a, uint32(a1)+92))
	*(*int32)(unsafe.Add(a, uint32(aY))) = du
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(a1)+92)) = l
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+38)))
	gx = gw | 2
	*(*uint8)(unsafe.Add(a, uint32(l)+38)) = uint8(gx)
	if v == 0 {
		aj = g
		goto o
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = g
	fh = *(*int64)(unsafe.Add(a, uint32(g+16)))
	y = base.I32_wrap_i64(fh)
	a2 = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if dw != 0 {
		goto aL
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dy = *(*int32)(unsafe.Add(a, uint32(n)+2292))
	gy = *(*int32)(unsafe.Add(a, uint32(n)+2296))
	if dy == gy {
		goto aM
	}
	dA = dy
aN:
	gB = *(*int32)(unsafe.Add(a, uint32(n)+2288))
	*(*int32)(unsafe.Add(a, uint32(gB+dA<<2))) = a2
	gC = *(*int32)(unsafe.Add(a, uint32(n)+2292))
	*(*int32)(unsafe.Add(a, uint32(n)+2292)) = gC + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = g | 3
u:
	ab = *(*int32)(unsafe.Add(a, uint32(y)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ab
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(y)+36)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a4
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(y)+38)))
	if dB&1 != 0 {
		goto aP
	}
	dC = 24
aQ:
	gD = *(*int32)(unsafe.Add(a, uint32(y+dC)))
	dD = gD << 2
	dE = 40
	if fh&-4294967296 == -523986010112 {
		goto aR
	}
	dF = y + dE
aS:
	a5 = dD + dF + dB<<26>>31&dD
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a5
	dG = -2
	dH = ab * -1640531527
	if uint32(dH) <= 1 {
		goto aT
	}
	z = dH & dG
aU:
	gE = *(*int32)(unsafe.Add(a, uint32(dv)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	L = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	e = L + 216
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+232))
	if a6 == 0 {
		goto aV
	}
	fi = *(*int64)(unsafe.Add(a, uint32(L)+224))
	dI = base.I32_wrap_i64(fi) & 255
	dJ = int32(uint32(z) >> (uint(dI) % 32))
	dK = 2
	ac = a6 + dJ<<(uint(dK)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = ac
	dL = 32 - dI
	dM = ac + int32(1)<<(uint(dL)%32)<<(uint(dK)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = dM
	a7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if a7 == 0 {
		goto aW
	}
	if a7&-2 != z {
		goto c
	}
	gG = *(*int32)(unsafe.Add(a, uint32(dM)))
	fj = *(*int64)(unsafe.Add(a, uint32(gG+16)))
	A = base.I32_wrap_i64(fj)
	gH = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if gH != ab {
		goto c
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(A)+36)))
	if a3 != dN {
		goto c
	}
	gI = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if gI != a4 {
		goto c
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(A)+38)))
	if dO&1 != 0 {
		goto aX
	}
	dP = 24
aY:
	gJ = *(*int32)(unsafe.Add(a, uint32(A+dP)))
	dQ = gJ << 2
	dR = 40
	if fj&-4294967296 == -523986010112 {
		goto aZ
	}
	dS = A + dR
a0:
	dT = dN << 2
	a8 = 0
	if dT == a8 {
		bc = a8
		goto v
	}
	a9 = dQ + dS + dO<<26>>31&dQ
	ba = a5
	dU = dT
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if dV == dW {
		goto a2
	}
	bc = dV - dW
v:
	if bc != 0 {
		goto c
	}
	hy = *(*int64)(unsafe.Add(a, uint32(c)+232))
	p = hy
w:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = p
	if base.I32_wrap_i64(p) == 0 {
		goto x
	}
	gP = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>32)))))
	if 1 < uint32(gP) {
		goto a3
	}
x:
	m.StepsLeft = b - 1
	gQ = Fn6689(m, e, c+216, c+228)
	a = m.M
	b = m.StepsLeft
	if gQ == 0 {
		goto y
	}
	aj = g
o:
	P = aj
n:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if c2 != eX {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 25358724
	hi = *(*int32)(unsafe.Add(a, uint32(c)+160))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hj
	eY = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if eY == c0 {
		bL = P
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, eY)
	a = m.M
	b = m.StepsLeft
	bL = P
z:
	m.G0 = c + 240
	m.StepsLeft = b
	return bL
q:
	fy = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if fy != 0 {
		goto a6
	}
	av = 0
a7:
	if aq != 0 {
		j = aq
		V = av
		goto ap
	}
	f = av
	goto a
I:
	bS = 20
	goto J
K:
	bV = bU
	goto L
N:
	f = 0
	goto a
O:
	f = 0
	goto a
P:
	bZ = 4
	b0 = bX - bZ
	if b0 == 0 {
		goto q
	}
	bW = au
	at = at + bZ
	bX = b0
	goto M
a6:
	av = as + 1
	goto a7
V:
	cR = 0
	f0 = m.G0
	U = f0 - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(U))) = cR
	m.StepsLeft = b - 1
	f1 = Fn10873(m, 8584077, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = f1
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= fX {
		goto a9
	}
ba:
	t = f
	u = H
	goto b
R:
	t = f
	u = H
	goto b
S:
	t = f
	u = H
	goto b
T:
	b3 = 16
	m.StepsLeft = b - 1
	fD = Fn11117(m, c+b3, b3, 64)
	a = m.M
	b = m.StepsLeft
	if fD == 0 {
		goto a8
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b4 = fE
	goto U
W:
	T = b8
	goto X
Y:
	ch = int32(1) << (uint(cg) % 32)
	goto Z
s:
	if uint32(cM) < 2 {
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	fV = *(*int32)(unsafe.Add(a, uint32(cO+16)))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV)+38)))
	if fW&3 == 1 {
		t = q
		u = cO
		goto b
	}
	goto g
aa:
	cl = 20
	goto ab
ac:
	co = cn
	goto ad
af:
	aE = 1
	ct = cq - aE
	if ct != 0 {
		aC = aC + aE
		aD = aD + aE
		cq = ct
		goto ae
	}
	aF = aB
	goto r
ah:
	cC = 20
	goto ai
aj:
	cF = cE
	goto ak
am:
	aM = 1
	cJ = cG - aM
	if cJ != 0 {
		aK = aK + aM
		aL = aL + aM
		cG = cJ
		goto al
	}
	aN = aJ
	goto t
a9:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aO = l0 + 1104
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aO == fY {
		goto bb
	}
bc:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aQ = l0 + 1128
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aQ == fZ {
		goto bd
	}
be:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto ba
bb:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aP + 3936
	cP = *(*int32)(unsafe.Add(a, uint32(aP)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cP
	*(*int32)(unsafe.Add(a, uint32(cP))) = aO
	*(*int32)(unsafe.Add(a, uint32(aP)+3940)) = aO
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aR + 3816
	cQ = *(*int32)(unsafe.Add(a, uint32(aR)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aR)+3820)) = aQ
	goto be
an:
	m.StepsLeft = b - 1
	Fn1062(m, cS)
	a = m.M
	b = m.StepsLeft
	goto ao
bf:
	if fe&-4294967296 != -523986010112 {
		goto bg
	}
	o = 0
bh:
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = eZ
	E = *(*int32)(unsafe.Add(a, uint32(eZ&-1048576)))
	if E != 0 {
		goto bi
	}
bj:
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bK = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bK + 92
	fa = *(*int32)(unsafe.Add(a, uint32(bK)+92))
	*(*int32)(unsafe.Add(a, uint32(W))) = fa
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(bK)+92)) = o
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(o)+38)))
	hw = hv | 2
	*(*uint8)(unsafe.Add(a, uint32(o)+38)) = uint8(hw)
	bL = j
	goto z
aq:
	fe = *(*int64)(unsafe.Add(a, uint32(j+16)))
	W = base.I32_wrap_i64(fe)
	cT = int32(*(*int8)(unsafe.Add(a, uint32(W)+38)))
	if 0 <= cT {
		goto bf
	}
	cU = int32(uint32(cT&64) >> 6)
	goto ar
at:
	f4 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if f4 != 0 {
		v = K
		goto j
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if f5 != 0 {
		v = K
		goto j
	}
	goto au
av:
	cY = V
	goto aw
ax:
	c4 = 0
	m.StepsLeft = b - 1
	f9 = Fn5064(m, l0, l1, aV)
	a = m.M
	b = m.StepsLeft
	if f9 != c4 {
		aX = 0
		df = c4
		goto aC
	}
	P = 0
	goto n
ay:
	c7 = 0
	X = c7
	Y = c7
	Z = k
	goto m
az:
	X = dc & base.B2i32(c8 != 2)
	Y = j
	Z = aW
	goto m
aA:
	m.StepsLeft = b - 1
	Fn1062(m, de)
	a = m.M
	b = m.StepsLeft
	goto aB
aD:
	dh = c + 108
	goto aE
aF:
	di = dh
	goto aG
aH:
	l = aY
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l + 8
	x = w + 128
	dk = c + 16
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(w)+273)))
	if gk != 1 {
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	aa = *(*int32)(unsafe.Add(a, uint32(w)+256))
	dm = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if dm != 0 {
		goto bk
	}
bl:
	dq = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	if dq != 0 {
		goto bm
	}
bn:
	gq = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if gq != 0 {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = 0
	gs = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if uint32(gt) < uint32(gu) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3388(m, w, 20)
	a = m.M
	b = m.StepsLeft
k:
	goto aK
bq:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	gl = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	aZ = gl
	dn = dm << 2
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if uint32(dl-gm) <= 1048575 {
		goto k
	}
	do = 4
	dp = dn - do
	if dp != 0 {
		aZ = aZ + do
		dn = dp
		goto br
	}
	goto bl
bm:
	gn = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	a0 = gn
	dr = dq << 2
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(dl-gp) <= 1048575 {
		goto k
	}
	ds = 4
	dt = dr - ds
	if dt != 0 {
		a0 = a0 + ds
		dr = dt
		goto bs
	}
	goto bn
bo:
	m.StepsLeft = b - 1
	gr = Fn1535(m, x, w+156)
	a = m.M
	b = m.StepsLeft
	if gr == 0 {
		goto bq
	}
	goto bp
aL:
	dx = 3
	if dw&dx == dx {
		goto aO
	}
	goto u
aM:
	dz = 3
	m.StepsLeft = b - 1
	gz = Fn11080(m, n+2288, 1, 4, 2, dz, dz, 268435455)
	a = m.M
	b = m.StepsLeft
	if gz == 0 {
		goto u
	}
	gA = *(*int32)(unsafe.Add(a, uint32(n)+2292))
	dA = gA
	goto aN
aP:
	dC = 20
	goto aQ
aR:
	dF = dE
	goto aS
aT:
	z = dG
	goto aU
y:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = 0
	goto o
a3:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = p
	bo = *(*int32)(unsafe.Add(a, uint32(c+8)+4))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if gR&1 != 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
bu:
	gT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ek = 1
	el = gT - ek
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = el
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	gV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if gV != 0 {
		goto bv
	}
	ae = 0
bw:
	if base.B2i32(uint32(ae) < 5)|base.B2i32(uint32(int32(uint32(ae)>>2)) < uint32(el)) == 0 {
		goto bx
	}
by:
	em = 16
	h = c + em
	en = 0
	gX = m.G0
	d = gX - em
	m.G0 = d
	af = c + 216
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if uint32(ag) < 2 {
		bH = en
		goto A
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bp != 0 {
		goto bz
	}
	*(*int64)(unsafe.Add(a, uint32(af))) = 0
B:
	m.StepsLeft = b - 1
	hh = Fn6689(m, e, af, c+228)
	a = m.M
	b = m.StepsLeft
	bH = hh
A:
	m.G0 = d + 16
	if bH != 0 {
		aj = g
		goto o
	}
	goto y
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 0
	goto x
aW:
	hx = *(*int64)(unsafe.Add(a, uint32(c)+232))
	p = hx
	goto w
c:
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+216)) = uint8(dY)
	dZ = -1
	hz = *(*int64)(unsafe.Add(a, uint32(c)+216))
	bd = 1
	d0 = ac
	be = a7
	d1 = dJ
	bf = a6
	d2 = dY
	bM = fi
	bN = hz
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = c + 216
	if d2 != 0 {
		bg = d3
		N = bf
		al = bM
		am = bN
		bh = 1
		goto C
	}
	if be == 1 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = be | 1
	hB = *(*int64)(unsafe.Add(a, uint32(L)+224))
	gK = *(*int32)(unsafe.Add(a, uint32(L)+232))
	bg = c + 232
	N = gK
	al = hB
	am = bN
	bh = 0
C:
	d4 = (bd + d1) & int32(int64(dZ<<(uint(dL)%32))^int64(dZ))
	ad = N + d4<<2
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = ad
	if N != 0 {
		goto bC
	}
	d5 = 0
bD:
	d6 = ad + d5<<2
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = d6
	bi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bi != 0 {
		goto bE
	}
	ei = bg
bF:
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = am
	hC = *(*int64)(unsafe.Add(a, uint32(ei)))
	p = hC
	goto w
aX:
	dP = 20
	goto aY
aZ:
	dS = dR
	goto a0
a2:
	bb = 1
	dX = dU - bb
	if dX != 0 {
		a9 = a9 + bb
		ba = ba + bb
		dU = dX
		goto a1
	}
	bc = a8
	goto v
bB:
	hA = *(*int64)(unsafe.Add(a, uint32(c)+232))
	bg = d3
	N = bf
	al = bM
	am = hA
	bh = 1
	goto C
bC:
	d5 = int32(1) << (uint(32-base.I32_wrap_i64(al)&255) % 32)
	goto bD
d:
	bd = bd + 1
	d0 = ad
	be = bi
	d1 = d4
	bf = N
	d2 = bh
	bM = al
	bN = am
	goto bA
bE:
	if bi&-2 != z {
		goto d
	}
	gL = *(*int32)(unsafe.Add(a, uint32(d6)))
	fk = *(*int64)(unsafe.Add(a, uint32(gL+16)))
	B = base.I32_wrap_i64(fk)
	gM = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if gM != ab {
		goto d
	}
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(B)+36)))
	if a3 != d7 {
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if gN != a4 {
		goto d
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+38)))
	if d8&1 != 0 {
		goto bG
	}
	d9 = 24
bH:
	gO = *(*int32)(unsafe.Add(a, uint32(B+d9)))
	ea = gO << 2
	eb = 40
	if fk&-4294967296 == -523986010112 {
		goto bI
	}
	ec = B + eb
bJ:
	ed = d7 << 2
	bj = 0
	if ed == bj {
		bn = bj
		goto D
	}
	bk = ea + ec + d8<<26>>31&ea
	bl = a5
	ee = ed
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if ef == eg {
		goto bL
	}
	bn = ef - eg
D:
	if bn != 0 {
		goto d
	}
	ei = c + 232
	goto bF
bG:
	d9 = 20
	goto bH
bI:
	ec = eb
	goto bJ
bL:
	bm = 1
	eh = ee - bm
	if eh != 0 {
		bk = bk + bm
		bl = bl + bm
		ee = eh
		goto bK
	}
	bn = bj
	goto D
bt:
	ej = 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ej
	gS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = gS + ej
	goto bu
bv:
	ae = ek << (uint(32-gU) % 32)
	goto bw
bx:
	m.StepsLeft = b - 1
	gW = Fn5600(m, e, int32(uint32(ae)>>1), 0)
	a = m.M
	b = m.StepsLeft
	goto by
p:
	*(*int64)(unsafe.Add(a, uint32(af))) = Q
	if base.I32_wrap_i64(Q) == 0 {
		goto B
	}
	hg = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>32)))))
	if uint32(hg) < 2 {
		goto B
	}
	bH = 1
	goto A
bz:
	fl = *(*int64)(unsafe.Add(a, uint32(e)+8))
	eo = base.I32_wrap_i64(fl) & 255
	ep = int32(uint32(ag) >> (uint(eo) % 32))
	eq = 2
	ah = bp + ep<<(uint(eq)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	er = 32 - eo
	es = ah + int32(1)<<(uint(er)%32)<<(uint(eq)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = es
	bq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bq == 0 {
		goto bM
	}
	if bq&-2 != ag {
		goto e
	}
	gY = *(*int32)(unsafe.Add(a, uint32(es)))
	fm = *(*int64)(unsafe.Add(a, uint32(gY+16)))
	C = base.I32_wrap_i64(fm)
	gZ = *(*int32)(unsafe.Add(a, uint32(C)+32))
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if gZ != g0 {
		goto e
	}
	et = int32(*(*uint16)(unsafe.Add(a, uint32(C)+36)))
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if et != g1 {
		goto e
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	g3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if g2 != g3 {
		goto e
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(C)+38)))
	if eu&1 != 0 {
		goto bN
	}
	ev = 24
bO:
	g4 = *(*int32)(unsafe.Add(a, uint32(C+ev)))
	ew = g4 << 2
	ex = 40
	if fm&-4294967296 == -523986010112 {
		goto bP
	}
	ey = C + ex
bQ:
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ez = et << 2
	br = 0
	if ez == br {
		bv = br
		goto E
	}
	bs = ew + ey + eu<<26>>31&ew
	bt = g5
	eA = ez
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if eB == eC {
		goto bS
	}
	bv = eB - eC
E:
	if bv != 0 {
		goto e
	}
	hE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	Q = hE
	goto p
bM:
	hD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	Q = hD
	goto p
e:
	g6 = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(g6)
	eE = -1
	hF = *(*int64)(unsafe.Add(a, uint32(d)))
	bw = bp
	eF = ah
	bx = bq
	by = 1
	eG = ep
	eH = en
	bO = fl
	bP = hF
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eH != 0 {
		bz = d
		O = bw
		an = bO
		ao = bP
		bA = 1
		goto F
	}
	if bx == 1 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = bx | 1
	hH = *(*int64)(unsafe.Add(a, uint32(e)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bz = d + 8
	O = g7
	an = hH
	ao = bP
	bA = 0
F:
	eI = (by + eG) & int32(int64(eE<<(uint(er)%32))^int64(eE))
	ai = O + eI<<2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	if O != 0 {
		goto bV
	}
	eJ = 0
bW:
	eK = ai + eJ<<2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eK
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bB != 0 {
		goto bX
	}
	eW = bz
bY:
	*(*int64)(unsafe.Add(a, uint32(d))) = ao
	hI = *(*int64)(unsafe.Add(a, uint32(eW)))
	Q = hI
	goto p
bN:
	ev = 20
	goto bO
bP:
	ey = ex
	goto bQ
bS:
	bu = 1
	eD = eA - bu
	if eD != 0 {
		bs = bs + bu
		bt = bt + bu
		eA = eD
		goto bR
	}
	bv = br
	goto E
bU:
	hG = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bz = d
	O = bw
	an = bO
	ao = hG
	bA = 1
	goto F
bV:
	eJ = int32(1) << (uint(32-base.I32_wrap_i64(an)&255) % 32)
	goto bW
f:
	bw = O
	eF = ai
	bx = bB
	by = by + 1
	eG = eI
	eH = bA
	bO = an
	bP = ao
	goto bT
bX:
	if bB&-2 != ag {
		goto f
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(eK)))
	fn = *(*int64)(unsafe.Add(a, uint32(g8+16)))
	D = base.I32_wrap_i64(fn)
	g9 = *(*int32)(unsafe.Add(a, uint32(D)+32))
	ha = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if g9 != ha {
		goto f
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(D)+36)))
	hb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eL != hb {
		goto f
	}
	hc = *(*int32)(unsafe.Add(a, uint32(D)+16))
	hd = *(*int32)(unsafe.Add(a, uint32(h)))
	if hc != hd {
		goto f
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(D)+38)))
	if eM&1 != 0 {
		goto bZ
	}
	eN = 24
b0:
	he = *(*int32)(unsafe.Add(a, uint32(D+eN)))
	eO = he << 2
	eP = 40
	if fn&-4294967296 == -523986010112 {
		goto b1
	}
	eQ = D + eP
b2:
	hf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eR = eL << 2
	bC = 0
	if eR == bC {
		bG = bC
		goto G
	}
	bD = eO + eQ + eM<<26>>31&eO
	bE = hf
	eS = eR
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if eT == eU {
		goto b4
	}
	bG = eT - eU
G:
	if bG != 0 {
		goto f
	}
	eW = d + 8
	goto bY
bZ:
	eN = 20
	goto b0
b1:
	eQ = eP
	goto b2
b4:
	bF = 1
	eV = eS - bF
	if eV != 0 {
		bD = bD + bF
		bE = bE + bF
		eS = eV
		goto b3
	}
	bG = bC
	goto G
a4:
	m.StepsLeft = b - 1
	Fn1062(m, eX)
	a = m.M
	b = m.StepsLeft
	goto a5
bg:
	o = W
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o + 8
	F = E + 128
	e0 = c + 16
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(E)+273)))
	if hk != 1 {
		goto l
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	ak = *(*int32)(unsafe.Add(a, uint32(E)+256))
	e2 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if e2 != 0 {
		goto b5
	}
b6:
	e6 = *(*int32)(unsafe.Add(a, uint32(ak)+84))
	if e6 != 0 {
		goto b7
	}
b8:
	hp = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if hp != 0 {
		goto b9
	}
H:
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = 0
	hr = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if uint32(hs) < uint32(ht) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3388(m, E, 20)
	a = m.M
	b = m.StepsLeft
l:
	goto bj
ca:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	hl = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	bI = hl
	e3 = e2 << 2
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(e1-hm) <= 1048575 {
		goto l
	}
	e4 = 4
	e5 = e3 - e4
	if e5 != 0 {
		bI = bI + e4
		e3 = e5
		goto cb
	}
	goto b6
b7:
	hn = *(*int32)(unsafe.Add(a, uint32(ak)+80))
	bJ = hn
	e7 = e6 << 2
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if uint32(e1-ho) <= 1048575 {
		goto l
	}
	e8 = 4
	e9 = e7 - e8
	if e9 != 0 {
		bJ = bJ + e8
		e7 = e9
		goto cc
	}
	goto b8
b9:
	m.StepsLeft = b - 1
	hq = Fn1535(m, F, E+156)
	a = m.M
	b = m.StepsLeft
	if hq == 0 {
		goto ca
	}
	goto H
	goto H
}
func Fn6950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var fm, b, fn, bN, fo, bO, fp, bP, bQ, fq, bR, fr, an, fs, ao, ft int32
	var bS, bT, bU, fu, ap, bV, fv, aq, fw, f, fx, bW, fy, fz, p, fA int32
	var ar, bX, fB, fC, fD, fE, as, fF, at, bY, fG, au, bZ, fH, b0, fI int32
	var fJ, fK, fL, fM, fN, fO, av, fP, fQ, fR, fS, d, fT, fU, o, fV int32
	var x, b1, b2, fW, fX, fY, b3, fZ, f0, f1, f2, b4, aw, f3, y, b5 int32
	var b6, O, b7, P, ax, b8, b9, ay, f4, ca, cb, cc, cd, Q, az, aA int32
	var f5, ce, cf, cg, ch, z, aB, ci, cj, ck, R, cl, cm, cn, S, co int32
	var cp, i, cq, A, cr, cs, f6, f7, f8, ct, f9, ga, gb, gc, cu, aC int32
	var gd, B, cv, cw, T, cx, U, aD, cy, cz, aE, ge, cA, cB, cC, cD int32
	var V, aF, aG, gf, cE, cF, cG, cH, C, aH, gg, cI, cJ, gh, cK, cL int32
	var cM, cN, cO, cP, cQ, aI, aJ, cR, cS, cT, j, cU, D, cV, cW, gi int32
	var gj, gk, cX, gl, gm, gn, gp, cY, aK, gq, E, cZ, c0, W, c1, X int32
	var aL, c2, c3, aM, gr, c4, c5, c6, c7, Y, aN, aO, gs, c8, c9, da int32
	var db, F, aP, gt, dc, dd, aQ, gu, de, df, Z, gv, gw, e, dg, gx int32
	var dh, di, dj, aa, dk, gy, dl, aR, aS, dm, aT, dn, do, gz, dp, dq int32
	var gA, dr, aU, ds, dt, du, dv, ab, aV, dw, gB, aW, aX, gC, aY, gD int32
	var g, gE, dx, gF, gG, q, gH, aZ, dy, gI, gJ, gK, gL, a0, gM, a1 int32
	var dz, gN, a2, dA, gO, dB, gP, gQ, gR, gS, gT, gU, gV, a3, gW, gX int32
	var gY, gZ, dC, dD, a4, dE, dF, a5, dG, a6, a7, a8, g0, dH, dI, dJ int32
	var a9, g1, dK, dL, ba, r, s, dM, g2, dN, ac, dO, g3, bb, dP, g4 int32
	var dQ, dR, dS, g5, bc, dT, g6, dU, dV, g7, g8, g9, ha, hb, dW, hc int32
	var hd, dX, dY, he, dZ, hf, hg, hh, bd, ad, hi, d0, d1, hj, be, d2 int32
	var d3, d4, G, d5, d6, bf, bg, H, d7, I, d8, hk, d9, hl, bh, hm int32
	var h, hn, ea, ho, hp, t, hq, bi, eb, hr, hs, ht, hu, bj, hv, bk int32
	var ec, hw, bl, ed, hx, ee, hy, hz, hA, hB, hC, hD, hE, bm, hF, hG int32
	var hH, hI, ef, bn, hJ, u, hK, ae, bo, bp, hL, eg, eh, hM, ei, ej int32
	var af, ek, bq, br, el, em, en, eo, bs, ep, bt, eq, hN, hO, er, es int32
	var bu, et, eu, ev, bv, bw, bx, by, ew, hP, hQ, bz, ex, ey, ez, hR int32
	var J, hS, hT, eA, hU, eB, hV, hW, eC, hX, hY, hZ, h0, h1, h2, bA int32
	var h3, h4, eD, eE, h5, l, bB, h6, h7, n, bC, h8, eF, ag, ah, h9 int32
	var ia, eG, eH, eI, eJ, ib, ic, id, ie, ig, eK, eL, eM, ih, eN, ii int32
	var eO, eP, v, ij, eQ, bD, bE, ai, ik, w, bF, il, K, aj, bG, eR int32
	var eS, eT, im, in, eU, L, ak, eV, io, ip, eW, iq, eX, ir, k, is int32
	var eY, al, it, eZ, iu, e0, bH, e1, iv, iw, bI, ix, bJ, e2, bK, iy int32
	var bL, e3, iz, am, iA, iB, iC, iD, iE, e4, iF, iG, e5, N, iH, e6 int32
	var e7, iI, iJ, e8, iK, e9, iL, fa, iM, fb, iN, fc, iO, iP, fd, iQ int64
	var fe, iR, iS, iT, ff, iU, iV, fg, fh, iW, iX, fi, fj, fk, fl, iY int64
	var iZ, i0, i1, i2, bM int64
	fm = m.G0
	b = fm - 112
	m.G0 = b
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bN = fn + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bN
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bO = base.B2i32(uint32(fo) <= uint32(bN))
	if bO == 0 {
		goto M
	}
N:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bP != 0 {
		goto O
	}
P:
	an = 1
q:
	if bO == 0 {
		goto Q
	}
R:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1304)))
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(ao)+1304)) = uint8(bS)
	bT = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 135, bT, bS)
	a = m.M
	c = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(bU < 2)|base.B2i32(bU == 3) == 0 {
		goto S
	}
T:
	*(*uint8)(unsafe.Add(a, uint32(ao)+1304)) = uint8(ft)
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 80
	ap = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	e7 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e7
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 12
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aq = b - -64
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fu
	fw = m.G0
	f = fw - 16
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = fx
	m.StepsLeft = c - 1
	bW = Fn6741(m, l0, f+8)
	a = m.M
	c = m.StepsLeft
	if bW == bV {
		goto U
	}
	p = l0 + 1128
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if p == fA {
		goto V
	}
W:
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = fC
	iI = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = iI
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fB
	fD = *(*int32)(unsafe.Add(a, uint32(f)))
	fE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fE
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	as = l0 + 1104
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if as == fF {
		goto X
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if p == fG {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
ab:
	m.G0 = f + 16
	if bW == 0 {
		av = bT
		goto r
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = fH + 32
	fI = *(*int32)(unsafe.Add(a, uint32(b0)))
	if fI == 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b0))) = -541165879296
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	iJ = *(*int64)(unsafe.Add(a, uint32(fJ+48)))
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iJ
	fL = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	fM = Fn1743(m, fL, l0, b+104, b+72)
	a = m.M
	c = m.StepsLeft
	fN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fO
	av = fM
r:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fS
	N = av
g:
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	e6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = iH - e6
	m.G0 = b + 112
	m.StepsLeft = c
	return N & e6
s:
	if l3 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	e8 = *(*int64)(unsafe.Add(a, uint32(d+48)))
	if e8&-4294967296 == -523986010112 {
		goto b
	}
	iK = int64(*(*uint32)(unsafe.Add(a, uint32(d+60))))
	if iK<<32 != -523986010112 {
		goto b
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(e8)))))
	if fT != 0 {
		goto b
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(fU+16)))
	fV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if fV == 0 {
		goto c
	}
	if d != 0 {
		goto ad
	}
	R = -2
ae:
	cl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	cn = int32(uint32(R) >> (uint(cm) % 32))
	S = cl + cn<<2
	co = *(*int32)(unsafe.Add(a, uint32(S)))
	if co == 0 {
		goto c
	}
	if co&-2 != R {
		goto j
	}
	if cl != 0 {
		goto af
	}
	cp = 0
ag:
	i = *(*int32)(unsafe.Add(a, uint32(S+cp<<2)))
	if i == d {
		Z = S
		goto h
	}
	cq = 0
	if base.B2i32(d == cq)|base.B2i32(i == cq) != 0 {
		goto j
	}
	A = 0
	cr = i & -1048576
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if cs == A {
		goto ah
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(i-8)))
	ct = f8 & 3
ai:
	if ct != 0 {
		goto t
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(i)))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9)+4)))
	if ga&16 == 0 {
		goto t
	}
	gb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fb = *(*int64)(unsafe.Add(a, uint32(gb-8)))
	if 1 < uint64(fb) {
		fc = fb
		goto u
	}
	aH = 0
v:
	if aH == 0 {
		goto j
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+96))
	m.StepsLeft = c - 1
	gg = Fn1423(m, d, b - -64)
	a = m.M
	c = m.StepsLeft
	if gg == 0 {
		goto aj
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if iO == iP {
		Z = S
		goto h
	}
j:
	cI = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cJ = -1
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	cK = 32 - gh
	cL = int32(int64(cJ<<(uint(cK)%32)) ^ int64(cJ))
	cM = cL & (cn + 1)
	cN = cM << 2
	cO = cI + cN
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if cP == 0 {
		goto c
	}
	cQ = 2
	aI = cQ
	aJ = cO
	cR = cP
	cS = cI + int32(1)<<(uint(cK)%32)<<(uint(cQ)%32) + cN
	cT = cM
ak:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cR&-2 != R {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(cS)))
	if j == d {
		Z = aJ
		goto h
	}
	cU = 0
	if base.B2i32(d == cU)|base.B2i32(j == cU) != 0 {
		goto k
	}
	D = 0
	cV = j & -1048576
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	if cW == D {
		goto al
	}
	gk = *(*int32)(unsafe.Add(a, uint32(j-8)))
	cX = gk & 3
am:
	if cX != 0 {
		goto w
	}
	gl = *(*int32)(unsafe.Add(a, uint32(j)))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+4)))
	if gm&16 == 0 {
		goto w
	}
	gn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fd = *(*int64)(unsafe.Add(a, uint32(gn-8)))
	if 1 < uint64(fd) {
		fe = fd
		goto x
	}
	aP = 0
y:
	if aP == 0 {
		goto k
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	m.StepsLeft = c - 1
	gt = Fn1423(m, d, b - -64)
	a = m.M
	c = m.StepsLeft
	if gt == 0 {
		goto an
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if iR == iS {
		Z = aJ
		goto h
	}
k:
	dc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dd = (aI + cT) & cL
	aQ = dc + dd<<2
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if dc != 0 {
		goto ao
	}
	de = 0
ap:
	df = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if df != 0 {
		aI = aI + 1
		aJ = aQ
		cR = df
		cS = aQ + de<<2
		cT = dd
		goto ak
	}
c:
	gw = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(gw+16)))
	dg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dg != 0 {
		goto aq
	}
	aa = -2
ar:
	dk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aR = 32 - dl
	aS = int32(1) << (uint(aR) % 32)
	dm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dm != 0 {
		goto as
	}
	aT = 0
at:
	if uint32(int32(uint32(aT*3)>>2)) <= uint32(dk+gy) {
		goto au
	}
	dr = dl
	aU = dm
	ds = aS
	dt = aR
av:
	du = int32(uint32(aa) >> (uint(dr) % 32))
	dv = 2
	ab = aU + du<<(uint(dv)%32)
	aV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(dv) <= uint32(aV) {
		goto aw
	}
	if aU != 0 {
		goto ax
	}
	dw = 0
ay:
	dI = ab
	dJ = aV
	a9 = ab + dw<<2
az:
	if dJ == 1 {
		goto aA
	}
	dL = aa
aB:
	*(*int32)(unsafe.Add(a, uint32(dI))) = dL
	ba = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	if ba == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(ba&-1048576)))
	if r == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	s = r + 128
	dM = b - -64
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	if g2 != 1 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+256))
	dO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if dO != 0 {
		goto aC
	}
aD:
	dS = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	if dS != 0 {
		goto aE
	}
aF:
	g7 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if g7 != 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(s)+12))
	hb = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if uint32(ha) < uint32(hb) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, r, 20)
	a = m.M
	c = m.StepsLeft
a:
	dW = 1
	hc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = hc + dW
	hd = *(*int32)(unsafe.Add(a, uint32(l1)))
	dX = 40
	dY = hd + dX
	he = *(*int32)(unsafe.Add(a, uint32(l2)))
	dZ = 48
	hf = *(*int32)(unsafe.Add(a, uint32(he+dZ)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+44))
	hh = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int64)(unsafe.Add(a, uint32(dY))) = base.I64_extend_i32_u(hg+hh) | -541165879296
	bd = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bd
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + dX
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 52
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 28
	d1 = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d0
	hj = *(*int32)(unsafe.Add(a, uint32(l2)))
	be = *(*int32)(unsafe.Add(a, uint32(hj+dZ)))
	d2 = *(*int32)(unsafe.Add(a, uint32(be)+44))
	if d2 == ad {
		eG = dW
		eH = be
		eI = d0
		eJ = d1
		goto aI
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(be)+40))
	if d3 != 0 {
		goto aJ
	}
	d4 = 4
aK:
	G = l0 + 52
	d5 = b + 104
	d6 = b + 72
	bf = 0
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bg = d4 + bf*12
	H = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	fg = *(*int64)(unsafe.Add(a, uint32(H+24)))
	if fg&-17179869184 != -532575944704 {
		goto aM
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l2)))
	bn = *(*int32)(unsafe.Add(a, uint32(ef+48)))
	hJ = *(*int32)(unsafe.Add(a, uint32(bn)+68))
	if hJ == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(bn)+64))
	hK = *(*int32)(unsafe.Add(a, uint32(H+40)))
	ae = hK & 255
	bo = *(*int32)(unsafe.Add(a, uint32(H+32)))
	fi = *(*int64)(unsafe.Add(a, uint32(H+16)))
	bp = base.I32_wrap_i64(fi)
	hL = *(*int32)(unsafe.Add(a, uint32(bp)))
	eg = 192
	if hL&eg == eg {
		goto aN
	}
	eh = 20
aO:
	hM = *(*int32)(unsafe.Add(a, uint32(bp+eh)))
	ei = 5
	ej = (ae ^ base.I32_rotl((bo^base.I32_rotl(hM, ei))*-1640531527, ei)) * -480352335
	if uint32(ej) <= 1 {
		goto aP
	}
	af = ej & -2
aQ:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+56)))
	bq = int32(uint32(af) >> (uint(ek) % 32))
	br = *(*int32)(unsafe.Add(a, uint32(u+bq<<2)))
	if br == 0 {
		goto i
	}
	el = 32 - ek
	em = int32(1) << (uint(el) % 32)
	if u != 0 {
		goto aR
	}
	en = 0
aS:
	eo = u + en<<2
	if fi&-4294967296 != -532575944704 {
		goto aT
	}
	bs = 0
aU:
	if br&-2 != af {
		goto l
	}
	ep = eo + bq<<3
	bt = *(*int32)(unsafe.Add(a, uint32(ep)))
	fj = *(*int64)(unsafe.Add(a, uint32(bt+16)))
	if fj&-4294967296 != -532575944704 {
		goto aV
	}
	eq = 0
aW:
	if eq != bs {
		goto l
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bt+32)))
	if hN != bo {
		goto l
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(bt+40))))
	if hO == ae {
		ey = br
		ez = ep
		goto z
	}
l:
	er = -1
	es = int32(int64(er<<(uint(el)%32)) ^ int64(er))
	bu = es & (bq + 1)
	et = *(*int32)(unsafe.Add(a, uint32(u+bu<<2)))
	if et == 0 {
		goto i
	}
	eu = 2
	ev = bu
	bv = et
	bw = eu
	bx = u + em<<(uint(eu)%32) + bu<<3
aX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bv&-2 != af {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	fk = *(*int64)(unsafe.Add(a, uint32(by+16)))
	if fk&-4294967296 != -532575944704 {
		goto aY
	}
	ew = 0
aZ:
	if ew != bs {
		goto m
	}
	hP = *(*int32)(unsafe.Add(a, uint32(by+32)))
	if hP != bo {
		goto m
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(by+40))))
	if hQ == ae {
		ey = bv
		ez = bx
		goto z
	}
m:
	bz = (bw + ev) & es
	ex = *(*int32)(unsafe.Add(a, uint32(u+bz<<2)))
	if ex != 0 {
		ev = bz
		bv = ex
		bw = bw + 1
		bx = eo + bz<<3
		goto aX
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	eA = b - -64
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hT
	fl = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(ef) | fl
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	hU = *(*int32)(unsafe.Add(a, uint32(l1)))
	iY = *(*int64)(unsafe.Add(a, uint32(hU+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iY
	eB = b + 96
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	iZ = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iZ | fl
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eB
	hV = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	m.StepsLeft = c - 1
	eC = Fn6969(m, l0, d6, b+60, d5, b+16, hV, hW)
	a = m.M
	c = m.StepsLeft
	hX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h2
	if eC == 0 {
		goto A
	}
	bA = eC
B:
	h3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3+32)))
	if h4 != 0 {
		goto a0
	}
	ag = 0
	ah = 1
n:
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eG = ag
	eH = ah
	eI = ia
	eJ = h9
aI:
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eI
	ib = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ic = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(ib))) = ic
	id = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ie = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(id))) = ie
	if eG == 0 {
		N = eH
		goto g
	}
b:
	ig = *(*int32)(unsafe.Add(a, uint32(l1)))
	eK = 40
	eL = ig + eK
	i0 = *(*int64)(unsafe.Add(a, uint32(eL)))
	*(*int64)(unsafe.Add(a, uint32(eL))) = (i0-1)&4294967295 | -541165879296
	eM = *(*int32)(unsafe.Add(a, uint32(l1)))
	ih = *(*int32)(unsafe.Add(a, uint32(eM+eK)))
	if ih == 0 {
		goto a1
	}
a2:
	N = 1
	goto g
M:
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(fp) < uint32(b) {
		goto s
	}
	goto N
O:
	bQ = 2
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bR = *(*int32)(unsafe.Add(a, uint32(fq)+568))
	if bR == 0 {
		an = bQ
		goto q
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bP)+296))
	if fr != bR {
		an = bQ
		goto q
	}
	goto P
Q:
	fs = *(*int32)(unsafe.Add(a, uint32(l0+92+an<<2)))
	if uint32(fs) < uint32(b) {
		goto s
	}
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto T
U:
	fy = *(*int32)(unsafe.Add(a, uint32(f)))
	fz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fz
	goto ab
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ar + 3816
	bX = *(*int32)(unsafe.Add(a, uint32(ar)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bX
	*(*int32)(unsafe.Add(a, uint32(bX))) = p
	*(*int32)(unsafe.Add(a, uint32(ar)+3820)) = p
	goto W
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = at + 3936
	bY = *(*int32)(unsafe.Add(a, uint32(at)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bY
	*(*int32)(unsafe.Add(a, uint32(bY))) = as
	*(*int32)(unsafe.Add(a, uint32(at)+3940)) = as
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = au + 3816
	bZ = *(*int32)(unsafe.Add(a, uint32(au)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bZ
	*(*int32)(unsafe.Add(a, uint32(bZ))) = p
	*(*int32)(unsafe.Add(a, uint32(au)+3820)) = p
	goto aa
ac:
	av = 1
	goto r
A:
	eF = 0
	ag = eF
	ah = eF
	goto n
aj:
	h7 = m.G0
	n = h7 - 1056
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 8524949
	bC = n + 32
	m.StepsLeft = c - 1
	Fn3720(m, bC, 8452071, n+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	h8 = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = c - 1
	Fn973(m, h8, 8631474, n)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = bC
	base.Wasm_trap_unreachable()
	for {
	}
an:
	h5 = m.G0
	l = h5 - 1056
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 8524949
	bB = l + 32
	m.StepsLeft = c - 1
	Fn3720(m, bB, 8452071, l+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	h6 = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = c - 1
	Fn973(m, h6, 8631474, l)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = bB
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	x = 0
	b1 = d & -1048576
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if b2 == x {
		goto a3
	}
	fY = *(*int32)(unsafe.Add(a, uint32(d-8)))
	b3 = fY & 3
a4:
	if b3 != 0 {
		goto C
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(d)))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+4)))
	if f0&16 == 0 {
		goto C
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e9 = *(*int64)(unsafe.Add(a, uint32(f1-8)))
	if 1 < uint64(e9) {
		fa = e9
		goto D
	}
	aB = 0
E:
	if aB == 0 {
		goto c
	}
	ci = -2
	iM = *(*int64)(unsafe.Add(a, uint32(b)+64))
	cj = base.I32_wrap_i64(iM) * -1640531527
	if uint32(cj) <= 1 {
		goto a5
	}
	ck = cj & ci
a6:
	R = ck
	goto ae
d:
	aB = z
	goto E
D:
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = fa
	z = 1
	goto d
C:
	if b2 != 0 {
		goto a7
	}
	b4 = b1 + 32
a8:
	aw = *(*int32)(unsafe.Add(a, uint32(b4)))
	f3 = *(*int32)(unsafe.Add(a, uint32(aw)+1724))
	if f3 == 0 {
		goto a9
	}
	y = *(*int32)(unsafe.Add(a, uint32(aw)+1720))
	b5 = -2
	b6 = d * -480352335
	if uint32(b6) <= 1 {
		goto ba
	}
	O = b6 & b5
bb:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+1712)))
	P = int32(uint32(O) >> (uint(b7) % 32))
	ax = *(*int32)(unsafe.Add(a, uint32(y+P<<2)))
	if ax == 0 {
		z = x
		goto d
	}
	b8 = 32 - b7
	if y != 0 {
		goto bc
	}
	b9 = 0
bd:
	ay = y + b9<<2
	if O == ax&-2 {
		goto be
	}
bf:
	ca = -1
	cb = int32(int64(ca<<(uint(b8)%32)) ^ int64(ca))
	cc = cb & (P + 1)
	cd = *(*int32)(unsafe.Add(a, uint32(y+cc<<2)))
	if cd == 0 {
		z = x
		goto d
	}
	Q = cc
	az = cd
	aA = 2
bg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if O == az&-2 {
		goto bh
	}
bi:
	ce = (Q + aA) & cb
	cf = *(*int32)(unsafe.Add(a, uint32(y+ce<<2)))
	if cf != 0 {
		Q = ce
		az = cf
		aA = aA + 1
		goto bg
	}
	z = x
	goto d
a3:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW<<2)+uint32(_consts[23])))
	b3 = fX
	goto a4
a7:
	f2 = *(*int32)(unsafe.Add(a, uint32(d-8)))
	b4 = f2 & -4
	goto a8
a9:
	aB = 0
	goto E
ba:
	O = b5
	goto bb
bc:
	b9 = int32(1) << (uint(b8) % 32)
	goto bd
F:
	if uint32(ch) < 2 {
		z = x
		goto d
	}
	iL = *(*int64)(unsafe.Add(a, uint32(ay+cg<<4)+8))
	fa = iL
	goto D
be:
	f4 = *(*int32)(unsafe.Add(a, uint32(ay+P<<4)))
	if f4 == d {
		cg = P
		ch = ax
		goto F
	}
	goto bf
bh:
	f5 = *(*int32)(unsafe.Add(a, uint32(ay+Q<<4)))
	if f5 == d {
		cg = Q
		ch = az
		goto F
	}
	goto bi
a5:
	ck = ci
	goto a6
h:
	gv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1 < uint32(gv) {
		goto b
	}
	goto c
af:
	cp = int32(1) << (uint(32-cm) % 32)
	goto ag
e:
	aH = C
	goto v
u:
	*(*int64)(unsafe.Add(a, uint32(b+96))) = fc
	C = 1
	goto e
t:
	if cs != 0 {
		goto bj
	}
	cu = cr + 32
bk:
	aC = *(*int32)(unsafe.Add(a, uint32(cu)))
	gd = *(*int32)(unsafe.Add(a, uint32(aC)+1724))
	if gd == 0 {
		goto bl
	}
	B = *(*int32)(unsafe.Add(a, uint32(aC)+1720))
	cv = -2
	cw = i * -480352335
	if uint32(cw) <= 1 {
		goto bm
	}
	T = cw & cv
bn:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1712)))
	U = int32(uint32(T) >> (uint(cx) % 32))
	aD = *(*int32)(unsafe.Add(a, uint32(B+U<<2)))
	if aD == 0 {
		C = A
		goto e
	}
	cy = 32 - cx
	if B != 0 {
		goto bo
	}
	cz = 0
bp:
	aE = B + cz<<2
	if T == aD&-2 {
		goto bq
	}
br:
	cA = -1
	cB = int32(int64(cA<<(uint(cy)%32)) ^ int64(cA))
	cC = cB & (U + 1)
	cD = *(*int32)(unsafe.Add(a, uint32(B+cC<<2)))
	if cD == 0 {
		C = A
		goto e
	}
	V = cC
	aF = cD
	aG = 2
bs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if T == aF&-2 {
		goto bt
	}
bu:
	cE = (V + aG) & cB
	cF = *(*int32)(unsafe.Add(a, uint32(B+cE<<2)))
	if cF != 0 {
		V = cE
		aF = cF
		aG = aG + 1
		goto bs
	}
	C = A
	goto e
ah:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6<<2)+uint32(_consts[23])))
	ct = f7
	goto ai
bj:
	gc = *(*int32)(unsafe.Add(a, uint32(i-8)))
	cu = gc & -4
	goto bk
bl:
	aH = 0
	goto v
bm:
	T = cv
	goto bn
bo:
	cz = int32(1) << (uint(cy) % 32)
	goto bp
G:
	if uint32(cH) < 2 {
		C = A
		goto e
	}
	iN = *(*int64)(unsafe.Add(a, uint32(aE+cG<<4)+8))
	fc = iN
	goto u
bq:
	ge = *(*int32)(unsafe.Add(a, uint32(aE+U<<4)))
	if ge == i {
		cG = U
		cH = aD
		goto G
	}
	goto br
bt:
	gf = *(*int32)(unsafe.Add(a, uint32(aE+V<<4)))
	if gf == i {
		cG = V
		cH = aF
		goto G
	}
	goto bu
f:
	aP = F
	goto y
x:
	*(*int64)(unsafe.Add(a, uint32(b+96))) = fe
	F = 1
	goto f
w:
	if cW != 0 {
		goto bv
	}
	cY = cV + 32
bw:
	aK = *(*int32)(unsafe.Add(a, uint32(cY)))
	gq = *(*int32)(unsafe.Add(a, uint32(aK)+1724))
	if gq == 0 {
		goto bx
	}
	E = *(*int32)(unsafe.Add(a, uint32(aK)+1720))
	cZ = -2
	c0 = j * -480352335
	if uint32(c0) <= 1 {
		goto by
	}
	W = c0 & cZ
bz:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+1712)))
	X = int32(uint32(W) >> (uint(c1) % 32))
	aL = *(*int32)(unsafe.Add(a, uint32(E+X<<2)))
	if aL == 0 {
		F = D
		goto f
	}
	c2 = 32 - c1
	if E != 0 {
		goto bA
	}
	c3 = 0
bB:
	aM = E + c3<<2
	if W == aL&-2 {
		goto bC
	}
bD:
	c4 = -1
	c5 = int32(int64(c4<<(uint(c2)%32)) ^ int64(c4))
	c6 = c5 & (X + 1)
	c7 = *(*int32)(unsafe.Add(a, uint32(E+c6<<2)))
	if c7 == 0 {
		F = D
		goto f
	}
	Y = c6
	aN = c7
	aO = 2
bE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if W == aN&-2 {
		goto bF
	}
bG:
	c8 = (Y + aO) & c5
	c9 = *(*int32)(unsafe.Add(a, uint32(E+c8<<2)))
	if c9 != 0 {
		Y = c8
		aN = c9
		aO = aO + 1
		goto bE
	}
	F = D
	goto f
al:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi<<2)+uint32(_consts[23])))
	cX = gj
	goto am
bv:
	gp = *(*int32)(unsafe.Add(a, uint32(j-8)))
	cY = gp & -4
	goto bw
bx:
	aP = 0
	goto y
by:
	W = cZ
	goto bz
bA:
	c3 = int32(1) << (uint(c2) % 32)
	goto bB
H:
	if uint32(db) < 2 {
		F = D
		goto f
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(aM+da<<4)+8))
	fe = iQ
	goto x
bC:
	gr = *(*int32)(unsafe.Add(a, uint32(aM+X<<4)))
	if gr == j {
		da = X
		db = aL
		goto H
	}
	goto bD
bF:
	gs = *(*int32)(unsafe.Add(a, uint32(aM+Y<<4)))
	if gs == j {
		da = Y
		db = aN
		goto H
	}
	goto bG
ao:
	de = int32(1) << (uint(32-gu) % 32)
	goto ap
aw:
	dC = -1
	dD = ab
	a4 = 1
	dE = aV
	dF = du
bH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(dD))) = dE | a5
	dG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a6 = (a4 + dF) & int32(int64(dC<<(uint(dt)%32))^int64(dC))
	a7 = dG + a6<<2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if uint32(a5) < uint32(a8) {
		dD = a7
		a4 = a4 + a5
		dE = a8
		dF = a6
		goto bH
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dH = 2
	dI = a7
	dJ = a8
	a9 = dG + int32(1)<<(uint(32-g0)%32)<<(uint(dH)%32) + a6<<(uint(dH)%32)
	goto az
I:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 80
	aW = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	ff = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ff
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 12
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aY = b - -64
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gB
	gD = m.G0
	g = gD - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ff
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = gE
	m.StepsLeft = c - 1
	dx = Fn6741(m, l0, g+8)
	a = m.M
	c = m.StepsLeft
	if dx == aX {
		goto bI
	}
	q = l0 + 1128
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if q == gH {
		goto bJ
	}
bK:
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(aY)+24)) = gJ
	iU = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = iU
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gI
	gK = *(*int32)(unsafe.Add(a, uint32(g)))
	gL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gL
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	a0 = l0 + 1104
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if a0 == gM {
		goto bL
	}
bM:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if q == gN {
		goto bN
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
bP:
	m.G0 = g + 16
	if dx == 0 {
		a3 = aX
		goto J
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l1)))
	dB = gO + 32
	gP = *(*int32)(unsafe.Add(a, uint32(dB)))
	if gP == 0 {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(dB))) = -541165879296
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	iV = *(*int64)(unsafe.Add(a, uint32(gQ+48)))
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iV
	gS = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	gT = Fn1743(m, gS, l0, b+104, b+72)
	a = m.M
	c = m.StepsLeft
	gU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gV
	a3 = gT
J:
	gW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(gY))) = gZ
	N = a3
	goto g
aq:
	m.StepsLeft = c - 1
	gx = Fn1423(m, dg, b - -64)
	a = m.M
	c = m.StepsLeft
	if gx == 0 {
		goto I
	}
	dh = -2
	iT = *(*int64)(unsafe.Add(a, uint32(b)+64))
	di = base.I32_wrap_i64(iT) * -1640531527
	if uint32(di) <= 1 {
		goto bR
	}
	dj = di & dh
bS:
	aa = dj
	goto ar
bR:
	dj = dh
	goto bS
as:
	aT = aS
	goto at
au:
	dn = 2
	if uint32(dk) < uint32(int32(uint32(aT)>>(uint(dn)%32))) {
		goto bT
	}
	do = aS
bU:
	m.StepsLeft = c - 1
	gz = Fn1934(m, e, do)
	a = m.M
	c = m.StepsLeft
	if gz == 2 {
		goto I
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dq = 32 - dp
	gA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dr = dp
	aU = gA
	ds = int32(1) << (uint(dq) % 32)
	dt = dq
	goto av
bT:
	do = dn << (uint(aR) % 32)
	goto bU
ax:
	dw = ds
	goto ay
bI:
	gF = *(*int32)(unsafe.Add(a, uint32(g)))
	gG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gG
	goto bP
bJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aZ + 3816
	dy = *(*int32)(unsafe.Add(a, uint32(aZ)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dy
	*(*int32)(unsafe.Add(a, uint32(dy))) = q
	*(*int32)(unsafe.Add(a, uint32(aZ)+3820)) = q
	goto bK
bL:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = a1 + 3936
	dz = *(*int32)(unsafe.Add(a, uint32(a1)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = dz
	*(*int32)(unsafe.Add(a, uint32(dz))) = a0
	*(*int32)(unsafe.Add(a, uint32(a1)+3940)) = a0
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = a2 + 3816
	dA = *(*int32)(unsafe.Add(a, uint32(a2)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dA
	*(*int32)(unsafe.Add(a, uint32(dA))) = q
	*(*int32)(unsafe.Add(a, uint32(a2)+3820)) = q
	goto bO
bQ:
	a3 = 1
	goto J
aA:
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dK = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g1 - dK
	dL = aa | dK
	goto aB
bV:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	g3 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	bb = g3
	dP = dO << 2
bW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if uint32(dN-g4) <= 1048575 {
		goto a
	}
	dQ = 4
	dR = dP - dQ
	if dR != 0 {
		bb = bb + dQ
		dP = dR
		goto bW
	}
	goto aD
aE:
	g5 = *(*int32)(unsafe.Add(a, uint32(ac)+80))
	bc = g5
	dT = dS << 2
bX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(dN-g6) <= 1048575 {
		goto a
	}
	dU = 4
	dV = dT - dU
	if dV != 0 {
		bc = bc + dU
		dT = dV
		goto bX
	}
	goto aF
aG:
	m.StepsLeft = c - 1
	g8 = Fn1535(m, s, r+156)
	a = m.M
	c = m.StepsLeft
	if g8 == 0 {
		goto bV
	}
	goto aH
aJ:
	d4 = d3
	goto aK
aM:
	d7 = 0
	m.StepsLeft = c - 1
	I = Fn5450(m, l0, base.I32_wrap_i64(fg), d7)
	a = m.M
	c = m.StepsLeft
	if I != 0 {
		goto bY
	}
	d8 = 8637602
bZ:
	*(*int32)(unsafe.Add(a, uint32(b))) = d8
	m.StepsLeft = c - 1
	Fn11038(m, l0, 671, b, 1)
	a = m.M
	c = m.StepsLeft
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	fh = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fh
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bh = b - -64
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hk
	hm = m.G0
	h = hm - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = fh
	*(*int32)(unsafe.Add(a, uint32(h))) = l0 + 52
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = hn
	m.StepsLeft = c - 1
	ea = Fn6741(m, l0, h+8)
	a = m.M
	c = m.StepsLeft
	if ea == d9 {
		goto b0
	}
	t = l0 + 1128
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if t == hq {
		goto b1
	}
b2:
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(bh)+24)) = hs
	iW = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = iW
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = hr
	ht = *(*int32)(unsafe.Add(a, uint32(h)))
	hu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hu
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	bj = l0 + 1104
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bj == hv {
		goto b3
	}
b4:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if t == hw {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
b7:
	m.G0 = h + 16
	if ea == 0 {
		bm = d7
		goto K
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l1)))
	ee = hx + 32
	hy = *(*int32)(unsafe.Add(a, uint32(ee)))
	if hy == 0 {
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(ee))) = -541165879296
	hz = *(*int32)(unsafe.Add(a, uint32(l1)))
	iX = *(*int64)(unsafe.Add(a, uint32(hz+48)))
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iX
	hB = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	hC = Fn1743(m, hB, l0, d5, d6)
	a = m.M
	c = m.StepsLeft
	hD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	hE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hE
	bm = hC
K:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	hG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hI
	if I != 0 {
		goto b9
	}
ca:
	if bm != 0 {
		bA = I
		goto B
	}
	goto A
bY:
	d8 = I
	goto bZ
b0:
	ho = *(*int32)(unsafe.Add(a, uint32(h)))
	hp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hp
	goto b7
b1:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bi + 3816
	eb = *(*int32)(unsafe.Add(a, uint32(bi)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = eb
	*(*int32)(unsafe.Add(a, uint32(eb))) = t
	*(*int32)(unsafe.Add(a, uint32(bi)+3820)) = t
	goto b2
b3:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bk + 3936
	ec = *(*int32)(unsafe.Add(a, uint32(bk)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = ec
	*(*int32)(unsafe.Add(a, uint32(ec))) = bj
	*(*int32)(unsafe.Add(a, uint32(bk)+3940)) = bj
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bl + 3816
	ed = *(*int32)(unsafe.Add(a, uint32(bl)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ed
	*(*int32)(unsafe.Add(a, uint32(ed))) = t
	*(*int32)(unsafe.Add(a, uint32(bl)+3820)) = t
	goto b6
b8:
	bm = 1
	goto K
b9:
	m.StepsLeft = c - 1
	Fn1062(m, I)
	a = m.M
	c = m.StepsLeft
	goto ca
aN:
	eh = 28
	goto aO
aP:
	af = -2
	goto aQ
aR:
	en = em
	goto aS
aT:
	bs = bp
	goto aU
z:
	if uint32(ey) < 2 {
		goto i
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hR
	J = 0
	m.StepsLeft = c - 1
	hS = Fn6950(m, l0, l1, b+48, base.B2i32(ae != J))
	a = m.M
	c = m.StepsLeft
	if hS == J {
		ag = J
		ah = J
		goto n
	}
	bA = J
	goto B
aV:
	eq = base.I32_wrap_i64(fj)
	goto aW
aY:
	ew = base.I32_wrap_i64(fk)
	goto aZ
a0:
	eD = 1
	eE = bf + eD
	if eE == d2 {
		ag = eD
		ah = bA
		goto n
	}
	bf = eE
	goto aL
a1:
	eN = 32
	*(*int64)(unsafe.Add(a, uint32(eM+eN))) = -541165879296
	ii = *(*int32)(unsafe.Add(a, uint32(l1)))
	eO = ii + 16
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	v = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	if v != 0 {
		goto cb
	}
	eQ = 0
cc:
	bD = eQ << 2
	bE = v + bD
	ai = bE + bD
	if v == 0 {
		goto cd
	}
	ik = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1 < uint32(ik) {
		K = bE
		aj = v
		goto o
	}
	w = v + 4
ce:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bF = w + bD
	if uint32(ai) <= uint32(bF) {
		K = bF
		aj = w
		goto o
	}
	il = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(il) < 2 {
		w = w + 4
		goto ce
	}
	K = bF
	aj = w
o:
	if K != ai {
		goto cf
	}
	eW = eO
cg:
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i2 = *(*int64)(unsafe.Add(a, uint32(eW)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b - -64
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iq
	eX = *(*int32)(unsafe.Add(a, uint32(l1)))
	ir = m.G0
	k = ir - 16
	m.G0 = k
	bM = *(*int64)(unsafe.Add(a, uint32(eX+24)))
	if base.B2i32(bM&-4294967296 == -523986010112)|base.B2i32(bM&4294967295 == 0) == 0 {
		goto ch
	}
	iC = *(*int32)(unsafe.Add(a, uint32(eX+16)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+24))
	m.StepsLeft = c - 1
	iE = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, l0, b+72)
	a = m.M
	c = m.StepsLeft
	e4 = iE
ci:
	m.G0 = k + 16
	iF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	iG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iG
	e5 = 0
	if e4 == e5 {
		N = e5
		goto g
	}
	goto a2
cb:
	eQ = int32(1) << (uint(eN-ij) % 32)
	goto cc
cd:
	K = bE
	aj = 0
	goto o
cf:
	bG = K
	eR = aj
cj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bG)))
	i1 = int64(*(*uint32)(unsafe.Add(a, uint32(eS+60))))
	if i1<<32 != -523986010112 {
		goto L
	}
	eT = *(*int32)(unsafe.Add(a, uint32(eS+48)))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	if im != 0 {
		goto L
	}
	in = 1
	*(*uint8)(unsafe.Add(a, uint32(eT))) = uint8(in)
L:
	eU = 4
	L = bG + eU
	ak = eR + eU
ck:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ai) <= uint32(L) {
		goto cl
	}
	eV = 4
	io = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(io) < 2 {
		L = L + eV
		ak = ak + eV
		goto ck
	}
cl:
	if L != ai {
		bG = L
		eR = ak
		goto cj
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l1)))
	eW = ip + 16
	goto cg
ch:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l0 + 12
	is = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = is
	eY = base.I32_wrap_i64(bM)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = eY
	al = 1
	it = int32(*(*uint8)(unsafe.Add(a, uint32(eY+16))))
	if it&al != 0 {
		goto cm
	}
	m.StepsLeft = c - 1
	iz = Fn1951(m, l0, k+12, 8637704)
	a = m.M
	c = m.StepsLeft
	am = iz
p:
	iA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iB
	e4 = am
	goto ci
cm:
	eZ = 0
	iu = m.G0
	e0 = 16
	bH = iu - e0
	m.G0 = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = eZ
	e1 = 1
	m.StepsLeft = c - 1
	iv = Fn6547(m, l0, e1, 682, e1, eZ)
	a = m.M
	c = m.StepsLeft
	m.G0 = bH + e0
	if iv != 0 {
		am = al
		goto p
	}
	iw = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if iw < 2 {
		am = al
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	bI = l0 + 1104
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bI == ix {
		goto cn
	}
co:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bK = l0 + 1128
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if bK == iy {
		goto cp
	}
cq:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	am = al
	goto p
cn:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bJ + 3936
	e2 = *(*int32)(unsafe.Add(a, uint32(bJ)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = e2
	*(*int32)(unsafe.Add(a, uint32(e2))) = bI
	*(*int32)(unsafe.Add(a, uint32(bJ)+3940)) = bI
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bL + 3816
	e3 = *(*int32)(unsafe.Add(a, uint32(bL)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = e3
	*(*int32)(unsafe.Add(a, uint32(e3))) = bK
	*(*int32)(unsafe.Add(a, uint32(bL)+3820)) = bK
	goto cq
}
func Fn7593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, fB, b, fC, fD, a6, cu, fE, fF, fG, fH, bC, fI, fJ, fK, fL int32
	var fM, r, ap, fN, h, fO, fP, fQ, fR, fS, T, U, a7, cv, fT, fU int32
	var fV, aq, fW, cw, ar, fX, fY, cx, cy, bD, fZ, f0, a8, f1, bE, f2 int32
	var f3, aO, f4, f5, f6, cz, aP, cA, cB, s, V, bF, f7, W, as, af int32
	var f8, cC, cD, aQ, bG, f9, cE, cF, ga, cG, aR, bH, gb, cH, cI, cJ int32
	var N, n, gc, gd, ge, gf, gg, cK, a9, cL, o, e, cM, gh, gi, gj int32
	var cN, gk, gl, gm, cO, cP, cQ, gn, cR, ba, cS, O, gp, cT, gq, cU int32
	var P, X, bI, gr, k, at, v, gs, cV, cW, bJ, bK, bL, gt, cX, bM int32
	var cY, cZ, bN, bO, c0, gu, c1, c2, c3, c4, c5, c6, y, z, gv, c7 int32
	var gw, c8, gx, c9, gy, da, gz, gA, gB, gC, db, dc, gD, dd, bP, bQ int32
	var bR, gE, de, bS, df, dg, bT, bU, dh, gF, di, dj, dk, dl, dm, dn int32
	var A, B, gG, do, gH, dp, gI, dq, gJ, dr, gK, gL, gM, gN, ds, dt int32
	var du, Q, i, gO, gP, gQ, gR, gS, dv, dw, bV, dx, bW, dy, dz, bX int32
	var bY, dA, gT, dB, dC, dD, dE, dF, dG, C, D, gU, dH, gV, dI, gW int32
	var dJ, gX, dK, gY, gZ, g0, g1, dL, dM, g, f, dN, g2, g3, g4, g5 int32
	var dO, dP, g6, g7, dQ, dR, dS, g8, g9, ha, hb, dT, dU, w, hc, dV int32
	var hd, he, dW, hf, hg, hh, hi, hj, hk, hl, dX, hm, hn, dY, dZ, ho int32
	var hp, d0, hq, hr, aS, t, hs, d1, Y, bb, p, aT, ht, hu, d2, d3 int32
	var hv, hw, d4, d5, aU, hx, d6, hy, d7, d8, bZ, bc, d9, ea, eb, au int32
	var ec, ed, ee, aV, bd, E, aW, Z, be, hz, bf, b0, bg, hA, bh, b1 int32
	var bi, hB, ef, bj, b2, bk, hC, eg, ag, ah, aX, hD, bl, b3, hE, eh int32
	var ei, ej, ek, b4, el, b5, av, aw, bm, em, hF, en, eo, bn, ep, b6 int32
	var b7, u, hG, eq, hH, er, hI, hJ, hK, hL, R, b8, hM, es, et, eu int32
	var ev, F, G, ew, ex, b9, H, ax, hN, hO, ey, ez, hP, hQ, eA, eB int32
	var aY, hR, eC, hS, eD, eE, ca, cb, aZ, a0, hT, bo, eF, eG, bp, eH int32
	var bq, eI, ay, eJ, br, bs, hU, eK, eL, eM, cc, cd, ce, q, hV, eN int32
	var hW, eO, hX, hY, hZ, eP, h0, S, cf, h1, eQ, eR, eS, eT, I, J int32
	var eU, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih int32
	var ii, cg, eV, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, ij, eW, ik, eX, ai, eY, aa, eZ, ch, e0, il, e1, im, in, io int32
	var e2, ip, iq, ir, aj, e3, is, bt, it, l, x, iu, iv, iw, ix, a1 int32
	var e4, e5, aN, bu, iy, e6, iz, e7, iA, iB, e8, iC, e9, ci, cj, ck int32
	var fa, fb, fc, fd, iD, cl, iE, fe, iF, iG, ff, cm, cn, co, fg, fh int32
	var fi, fj, bv, a2, ak, bw, fk, iH, fl, iI, fm, iJ, cp, iK, fn, fo int32
	var iL, fp, fq, a3, cq, fr, iM, bx, iN, iO, iP, iQ, iR, iS, by, iT int32
	var iU, fs, iV, bz, iW, ft int32
	var iX, iY, iZ, i0, i1, fu, i2, i3, i4, i5, i6, a4, bA, K, ab, cr int64
	var fv, al, ac, i7, fw, fx, i8, a5, bB, L, ad, cs, fy, am, ae, i9 int64
	var fz, fA, ja, jb, jc, jd, je, j, jf, jg, jh, ji, an, ao, ct, jj int64
	var jk, jl int64
	_, _, _ = gh, gl, hT
	d = 0
	fB = m.G0
	b = fB - 304
	m.G0 = b
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 184
	*(*uint16)(unsafe.Add(a, uint32(b)+202)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 25529624
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	fD = int32(*(*uint16)(unsafe.Add(a, _consts[24])))
	*(*uint16)(unsafe.Add(a, uint32(b)+200)) = uint16(fD)
	iX = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iX
	a6 = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fC
	cu = *(*int32)(unsafe.Add(a, uint32(l2)))
	fE = *(*int32)(unsafe.Add(a, uint32(cu)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	if fG != 25358736 {
		goto s
	}
	fH = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	bC = fH - 16
	fI = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if fI != fJ {
		goto s
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if fK&128 != 0 {
		goto s
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	r = *(*int32)(unsafe.Add(a, uint32(fM+56)))
	ap = r + 936
	fN = m.G0
	h = fN - 16
	m.G0 = h
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	Fn5502(m, h+2, fO)
	a = m.M
	c = m.StepsLeft
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(r+944))))
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(h+10))))
	iY = *(*int64)(unsafe.Add(a, uint32(ap)))
	iZ = *(*int64)(unsafe.Add(a, uint32(h)+2))
	if base.B2i32(base.I64_extend_i32_u(fP^fQ)&65535|(iY^iZ) == 0) == 0 {
		goto M
	}
N:
	m.G0 = h + 16
	a7 = r + 946
	cv = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(r+954))))
	fu = *(*int64)(unsafe.Add(a, _consts[27]))
	i2 = *(*int64)(unsafe.Add(a, uint32(r)+946))
	if base.I64_extend_i32_u(cv^fT)&65535|(fu^i2) == 0 {
		goto O
	}
P:
	aq = b + 192
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+8)))
	*(*uint16)(unsafe.Add(a, uint32(b)+216)) = uint16(fW)
	i4 = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i4
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 112
	ar = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cw
	fX = *(*int32)(unsafe.Add(a, uint32(l2)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(fY-4)))
	if cx != 0 {
		goto Q
	}
	dY = cw
	dZ = ar
R:
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(b)+216)))
	*(*uint16)(unsafe.Add(a, uint32(aq)+8)) = uint16(ho)
	jc = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(aq))) = jc
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(dZ))) = dY
S:
	jd = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jd
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+8)))
	*(*uint16)(unsafe.Add(a, uint32(b)+176)) = uint16(hp)
	d0 = 0
	je = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(l6))) = je
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+266)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+258)) = j
	hq = int32(*(*uint16)(unsafe.Add(a, _consts[24])))
	*(*uint16)(unsafe.Add(a, uint32(b)+256)) = uint16(hq)
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = j
	jf = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+274)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = j
	jg = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l6)+16)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+282)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = j
	jh = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l6)+24)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+281)) = j
	ji = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l6)+32)) = ji
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	*(*uint8)(unsafe.Add(a, uint32(l6)+40)) = uint8(hr)
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	aS = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if aS == d0 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if uint32(t) < 7 {
		goto t
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if d1&64 != 0 {
		goto T
	}
	Y = hs
U:
	bb = t - 5
	if d1&1024 != 0 {
		goto V
	}
	ex = 0
	b9 = ex
	H = ex
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ax = b9 + Y
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(ax+4))))
	if hN != 45 {
		goto x
	}
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(ax+6))))
	switch hO - 117 {
	case 0:
		goto X
	default:
	case 3:
		goto Y
	}
x:
	if uint32(bb) < uint32(H+3) {
		goto n
	}
Z:
	b9 = b9 + 2
	H = H + 1
	goto W
y:
	iV = m.G0
	bz = iV - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(bz))) = fs
	m.StepsLeft = c - 1
	iW = Fn10873(m, 8584077, bz)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = iW
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+184))
	iU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iU
	m.G0 = b + 304
	m.StepsLeft = c
	return by
t:
	ij = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = b + 252
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 25529644
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ij
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eW
	ik = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ik
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eW
	*(*int32)(unsafe.Add(a, uint32(ar))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 96
	if l4&1 != 0 {
		ai = d0
		goto e
	}
	if l4&2 != 0 {
		ai = 1
		goto e
	}
	if l4&4 != 0 {
		ai = 2
		goto e
	}
	if l4&8 != 0 {
		goto aa
	}
	if l4&16 != 0 {
		goto ab
	}
	if l4&32 != 0 {
		goto ac
	}
	if l4&64 != 0 {
		goto ad
	}
	eX = 0
	if l4&255 == eX {
		fr = eX
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = 0
	fs = 7
	goto y
h:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	goto t
u:
	eV = 0
	az = cg
	aA = eV
	aB = d
	aC = d
	aD = d
	aE = d
	aF = d
	aG = d
	aH = d
	aI = d
	aJ = d
	aK = d
	aL = d
	aM = eV
	goto h
A:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+272))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+268))
	ic = *(*int32)(unsafe.Add(a, uint32(b)+264))
	id = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ie = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ih = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ii = *(*int32)(unsafe.Add(a, uint32(b)+292))
	az = h4
	aA = h6
	aB = h5
	aC = h7
	aD = h8
	aE = h9
	aF = ia
	aG = ib
	aH = ic
	aI = id
	aJ = ie
	aK = ig
	aL = ih
	aM = ii
	goto h
s:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8612917
	base.Wasm_trap_unreachable()
	for {
	}
M:
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	*(*uint16)(unsafe.Add(a, uint32(ap)+8)) = uint16(fR)
	i0 = *(*int64)(unsafe.Add(a, uint32(h)+2))
	*(*int64)(unsafe.Add(a, uint32(ap))) = i0
	i1 = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(ap)+10)) = i1
	fS = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(ap)+18)) = uint16(fS)
	T = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	U = h + 12
	m.StepsLeft = c - 1
	Fn2303(m, r+972, U)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	m.StepsLeft = c - 1
	Fn1585(m, r+976, U)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	m.StepsLeft = c - 1
	Fn2303(m, r+980, U)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	m.StepsLeft = c - 1
	Fn1585(m, r+984, U)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	m.StepsLeft = c - 1
	Fn2303(m, r+988, U)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	m.StepsLeft = c - 1
	Fn1585(m, r+992, U)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	m.StepsLeft = c - 1
	Fn1585(m, r+996, U)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	m.StepsLeft = c - 1
	Fn1585(m, ap - -64, U)
	a = m.M
	c = m.StepsLeft
	goto N
ae:
	by = d
	goto o
O:
	*(*uint16)(unsafe.Add(a, uint32(b)+256)) = uint16(cv)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fu
	m.StepsLeft = c - 1
	fU = Fn7586(m, l0, b+248)
	a = m.M
	c = m.StepsLeft
	if fU == 0 {
		goto ae
	}
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+256)))
	*(*uint16)(unsafe.Add(a, uint32(a7)+8)) = uint16(fV)
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(a7))) = i3
	goto P
af:
	m.StepsLeft = c - 1
	Fn11063(m, 8452682, 8627577)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = c - 1
	Fn11063(m, 8452682, 8627577)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h3
	by = 0
	goto o
Q:
	cy = cx
	bD = 0
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(f0+bD)))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if f1&16 != 0 {
		goto aj
	}
	m.StepsLeft = c - 1
	bE = Fn5955(m, a8, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bE
	if bE != 0 {
		aO = bE
		goto B
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3
	by = 0
	goto o
ak:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dY = hm
	dZ = hn
	goto R
B:
	*(*int32)(unsafe.Add(a, uint32(b)+87)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+216)))
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(f4)
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i5
	f5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+106)) = uint8(f5)
	f6 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if cz&64 != 0 {
		goto al
	}
	aP = f6
am:
	cA = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if cz&1024 != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cA
	if aP != 0 {
		goto ao
	}
	cU = 2
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cU
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i8
	P = b + 248
	X = b - -64
	bI = 0
	gr = m.G0
	k = gr - 16
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(bI)
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	a5 = *(*int64)(unsafe.Add(a, uint32(X)))
	bB = int64(uint64(a5) >> 32)
	at = base.I32_wrap_i64(bB)
	v = base.I32_wrap_i64(a5)
	if bB != 2 {
		goto aq
	}
	if uint64(a5) < 8589934592 {
		goto l
	}
	bJ = 2
ar:
	bK = bJ << 1
	bL = bI
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(bL+v))))
	if 26 <= uint32((gt-97)&65535) {
		goto l
	}
	cX = bL + 2
	if bK != cX {
		bL = cX
		goto as
	}
	bM = bK - 2
	cY = 14
	if bM&cY == cY {
		goto at
	}
	cZ = 1
	bN = v
	bO = k
	c0 = 0 - (int32(uint32(bM)>>(uint(cZ)%32))+cZ)&7
au:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(gu)
	c1 = 1
	c2 = bO + c1
	c3 = bN + 2
	c4 = c0 + c1
	if c4 != 0 {
		bN = c3
		bO = c2
		c0 = c4
		goto au
	}
	c5 = c3
	c6 = c2
av:
	if 14 <= uint32(bM) {
		goto aw
	}
ax:
	dc = bJ + base.B2i32(bB != 2)
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = at - dc
	du = dc
ay:
	*(*int32)(unsafe.Add(a, uint32(X))) = v + du<<1
	L = *(*int64)(unsafe.Add(a, uint32(X)))
	ad = int64(uint64(L) >> 32)
	Q = base.I32_wrap_i64(ad)
	i = base.I32_wrap_i64(L)
	if L&-4294967296 != 17179869184 {
		goto az
	}
aA:
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if 25 < uint32((gP-65)&65535) {
		g = i
		f = Q
		am = L
		ae = ad
		goto i
	}
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if 25 < uint32((gQ-97)&65535) {
		g = i
		f = Q
		am = L
		ae = ad
		goto i
	}
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if 25 < uint32((gR-97)&65535) {
		g = i
		f = Q
		am = L
		ae = ad
		goto i
	}
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if 25 < uint32((gS-97)&65535) {
		g = i
		f = Q
		am = L
		ae = ad
		goto i
	}
	dv = k | 3
	dw = 4
	if uint32(dw) <= uint32(Q) {
		goto aB
	}
	bV = Q
aC:
	dx = bV << 1
	bW = dx - 2
	dy = 14
	if bW&dy == dy {
		goto aD
	}
	dz = 1
	bX = i
	bY = dv
	dA = (int32(uint32(bW)>>(uint(dz)%32)) + dz) & 7
aE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(gT)
	dB = 1
	dC = bY + dB
	dD = bX + 2
	dE = dA - dB
	if dE != 0 {
		bX = dD
		bY = dC
		dA = dE
		goto aE
	}
	dF = dD
	dG = dC
aF:
	if 14 <= uint32(bW) {
		goto aG
	}
aH:
	dM = bV + base.B2i32(ad != 4)
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = Q - dM
	*(*int32)(unsafe.Add(a, uint32(X))) = i + dM<<1
	cs = *(*int64)(unsafe.Add(a, uint32(X)))
	fy = int64(uint64(cs) >> 32)
	g = base.I32_wrap_i64(cs)
	f = base.I32_wrap_i64(fy)
	am = cs
	ae = fy
i:
	if ae != 2 {
		goto aI
	}
aJ:
	if uint32(f) < 2 {
		w = f
		goto a
	}
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if 25 < uint32((g2-65)&65535) {
		w = f
		goto a
	}
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if 25 < uint32((g3-65)&65535) {
		w = f
		goto a
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(k)+7)) = uint8(g4)
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(g5)
	dO = f - 2
	if uint32(dO) <= uint32(f) {
		goto aK
	}
	dP = 0
aL:
	w = dP - base.B2i32(f != 2)
a:
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(k)+8)))
	*(*uint16)(unsafe.Add(a, uint32(P)+8)) = uint16(hc)
	i9 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(P))) = i9
	dV = 0
	*(*uint16)(unsafe.Add(a, uint32(P)+17)) = uint16(dV)
	hd = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+16)) = uint8(hd)
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = w
	*(*uint8)(unsafe.Add(a, uint32(P)+19)) = uint8(dV)
C:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(b)+264)))
	if he == 0 {
		goto D
	}
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+256)))
	*(*uint16)(unsafe.Add(a, uint32(b)+232)) = uint16(dW)
	fA = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fA
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(dW)
	ja = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ja
	hf = *(*int32)(unsafe.Add(a, uint32(b)+103))
	*(*int32)(unsafe.Add(a, uint32(b)+39)) = hf
	m.StepsLeft = c - 1
	hg = Fn7587(m, l0, l1, b+48, b+32, b+80)
	a = m.M
	c = m.StepsLeft
	if hg == 0 {
		goto ah
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+90)))
	if hh == 0 {
		goto D
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(aq))) = jb
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(b)+88)))
	*(*uint16)(unsafe.Add(a, uint32(aq)+8)) = uint16(hi)
	hj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hl
	goto S
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	aO = a8
	goto B
al:
	aP = aO + 8
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cA
	if aP != 0 {
		goto aM
	}
	cB = 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cB
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i6
	s = b + 248
	V = b + 72
	bF = 0
	f7 = m.G0
	W = f7 - 16
	*(*uint16)(unsafe.Add(a, uint32(W)+8)) = uint16(bF)
	*(*int64)(unsafe.Add(a, uint32(W))) = 0
	a4 = *(*int64)(unsafe.Add(a, uint32(V)))
	bA = int64(uint64(a4) >> 32)
	as = base.I32_wrap_i64(bA)
	af = base.I32_wrap_i64(a4)
	if bA != 2 {
		goto aO
	}
	if uint64(a4) < 8589934592 {
		goto v
	}
	aQ = 2
aP:
	bG = bF
aQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(af+bG))))
	if 26 <= uint32((f9-97)&255) {
		goto v
	}
	cE = bG + 1
	if cE != aQ {
		bG = cE
		goto aQ
	}
	if aQ != 0 {
		goto aR
	}
aS:
	cF = aQ + base.B2i32(bA != 2)
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = as - cF
	cJ = cF
aT:
	*(*int32)(unsafe.Add(a, uint32(V))) = af + cJ
	K = *(*int64)(unsafe.Add(a, uint32(V)))
	ab = int64(uint64(K) >> 32)
	N = base.I32_wrap_i64(ab)
	n = base.I32_wrap_i64(K)
	if K&-4294967296 != 17179869184 {
		goto aU
	}
aV:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if 25 < uint32((gd-65)&255) {
		o = n
		e = N
		al = K
		ac = ab
		goto j
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if 25 < uint32((ge-97)&255) {
		o = n
		e = N
		al = K
		ac = ab
		goto j
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if 25 < uint32((gf-97)&255) {
		o = n
		e = N
		al = K
		ac = ab
		goto j
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	if 25 < uint32((gg-97)&255) {
		o = n
		e = N
		al = K
		ac = ab
		goto j
	}
	cK = 4
	if uint32(cK) <= uint32(N) {
		goto aW
	}
	a9 = N
aX:
	if a9 != 0 {
		goto aY
	}
aZ:
	cL = a9 + base.B2i32(ab != 4)
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = N - cL
	*(*int32)(unsafe.Add(a, uint32(V))) = n + cL
	cr = *(*int64)(unsafe.Add(a, uint32(V)))
	fv = int64(uint64(cr) >> 32)
	o = base.I32_wrap_i64(cr)
	e = base.I32_wrap_i64(fv)
	al = cr
	ac = fv
j:
	if ac != 2 {
		goto a0
	}
a1:
	gh = base.B2i32(uint32(e) < 2)
	if uint32(e) < 2 {
		O = e
		goto d
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 25 < uint32((gi-65)&255) {
		O = e
		goto d
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if 26 <= uint32((gj-65)&255) {
		O = e
		goto d
	}
	if uint32(e) < 2 {
		goto a2
	}
	cN = 2
a3:
	ba = cN
	cS = 2
a4:
	if ba != 0 {
		goto a5
	}
a6:
	O = e - ba - base.B2i32(cS != e)
d:
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(W)+8)))
	*(*uint16)(unsafe.Add(a, uint32(s)+8)) = uint16(gp)
	i7 = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(s))) = i7
	cT = 0
	*(*uint16)(unsafe.Add(a, uint32(s)+17)) = uint16(cT)
	gq = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(gq)
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = O
	*(*uint8)(unsafe.Add(a, uint32(s)+19)) = uint8(cT)
E:
	goto C
aM:
	cB = aP
	goto aN
v:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	fx = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = fx
	*(*int64)(unsafe.Add(a, uint32(s))) = fx
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	fw = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = fw
	*(*int64)(unsafe.Add(a, uint32(s))) = fw
	goto E
a7:
	if bA != 3 {
		goto a8
	}
a9:
	cG = 3
	if uint32(cG) <= uint32(as) {
		goto ba
	}
	aR = as
bb:
	bH = bF
bc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(af+bH))))
	if uint32((gb-97)&255) < 26 {
		goto bd
	}
	goto v
aO:
	if uint64(a4) < 12884901888 {
		goto F
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	if f8 != 45 {
		goto a7
	}
	cC = 2
	if uint32(cC) <= uint32(as) {
		goto be
	}
	cD = as
bf:
	aQ = cD
	goto aP
be:
	cD = cC
	goto bf
aR:
	base.MemoryCopy(m, W, af, aQ)
	goto aS
a8:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	if ga != 45 {
		goto F
	}
	goto a9
ba:
	aR = cG
	goto bb
bg:
	if aR != 0 {
		goto bh
	}
bi:
	cI = aR + base.B2i32(17179869183 < uint64(a4))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = as - cI
	cJ = cI
	goto aT
bd:
	cH = bH + 1
	if cH != aR {
		bH = cH
		goto bc
	}
	goto bg
bh:
	base.MemoryCopy(m, W, af, aR)
	goto bi
aU:
	if uint64(K) < 21474836480 {
		o = n
		e = N
		al = K
		ac = ab
		goto j
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if gc != 45 {
		o = n
		e = N
		al = K
		ac = ab
		goto j
	}
	goto aV
aW:
	a9 = cK
	goto aX
aY:
	base.MemoryCopy(m, W|3, n, a9)
	goto aZ
bj:
	if ac != 3 {
		goto bk
	}
bl:
	gl = base.B2i32(uint32(e) < 3)
	if uint32(e) < 3 {
		O = e
		goto d
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	cO = 48
	cP = 255
	cQ = 9
	if base.B2i32(uint32(cQ) < uint32((gm-cO)&cP))|base.B2i32(uint32(cQ) < uint32((cM-cO)&cP)) != 0 {
		O = e
		goto d
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if 9 < uint32((gn-48)&255) {
		O = e
		goto d
	}
	if uint32(e) < 3 {
		goto bm
	}
	cR = 3
bn:
	ba = cR
	cS = 3
	goto a4
a0:
	if uint64(al) < 12884901888 {
		O = e
		goto d
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if cM != 45 {
		goto bj
	}
	goto a1
a2:
	cN = e
	goto a3
bk:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	if gk != 45 {
		O = e
		goto d
	}
	goto bl
bm:
	cR = e
	goto bn
a5:
	base.MemoryCopy(m, W|7, o, ba)
	goto a6
ao:
	cU = aP
	goto ap
l:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 0
	fz = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = fz
	*(*int64)(unsafe.Add(a, uint32(P))) = fz
	goto C
bo:
	if bB != 3 {
		goto bp
	}
bq:
	dd = 3
	if uint32(dd) <= uint32(at) {
		goto br
	}
	bP = at
bs:
	bQ = bP << 1
	bR = bI
bt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(bR+v))))
	if 26 <= uint32((gE-97)&65535) {
		goto l
	}
	de = bR + 2
	if bQ != de {
		bR = de
		goto bt
	}
	bS = bQ - 2
	df = 14
	if bS&df == df {
		goto bu
	}
	dg = 1
	bT = v
	bU = k
	dh = (int32(uint32(bS)>>(uint(dg)%32)) + dg) & 7
bv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(gF)
	di = 1
	dj = bU + di
	dk = bT + 2
	dl = dh - di
	if dl != 0 {
		bT = dk
		bU = dj
		dh = dl
		goto bv
	}
	dm = dk
	dn = dj
bw:
	if 14 <= uint32(bS) {
		goto bx
	}
by:
	dt = bP + base.B2i32(17179869183 < uint64(a5))
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = at - dt
	du = dt
	goto ay
aq:
	if uint64(a5) < 12884901888 {
		goto l
	}
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if gs != 45 {
		goto bo
	}
	cV = 2
	if uint32(cV) <= uint32(at) {
		goto bz
	}
	cW = at
bA:
	bJ = cW
	goto ar
bz:
	cW = cV
	goto bA
at:
	c5 = v
	c6 = k
	goto av
aw:
	y = c5
	z = c6
bB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(gv)
	c7 = 2
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(y+c7))))
	*(*uint8)(unsafe.Add(a, uint32(z+1))) = uint8(gw)
	c8 = 4
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(y+c8))))
	*(*uint8)(unsafe.Add(a, uint32(z+c7))) = uint8(gx)
	c9 = 6
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(y+c9))))
	*(*uint8)(unsafe.Add(a, uint32(z+3))) = uint8(gy)
	da = 8
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(y+da))))
	*(*uint8)(unsafe.Add(a, uint32(z+c8))) = uint8(gz)
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(y+10))))
	*(*uint8)(unsafe.Add(a, uint32(z+5))) = uint8(gA)
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(y+12))))
	*(*uint8)(unsafe.Add(a, uint32(z+c9))) = uint8(gB)
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(y+14))))
	*(*uint8)(unsafe.Add(a, uint32(z+7))) = uint8(gC)
	db = y + 16
	if db != v+bK {
		y = db
		z = z + da
		goto bB
	}
	goto ax
bp:
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(v)+6)))
	if gD != 45 {
		goto l
	}
	goto bq
br:
	bP = dd
	goto bs
bu:
	dm = v
	dn = k
	goto bw
bx:
	A = dm
	B = dn
bC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(gG)
	do = 2
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(A+do))))
	*(*uint8)(unsafe.Add(a, uint32(B+1))) = uint8(gH)
	dp = 4
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(A+dp))))
	*(*uint8)(unsafe.Add(a, uint32(B+do))) = uint8(gI)
	dq = 6
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(A+dq))))
	*(*uint8)(unsafe.Add(a, uint32(B+3))) = uint8(gJ)
	dr = 8
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(A+dr))))
	*(*uint8)(unsafe.Add(a, uint32(B+dp))) = uint8(gK)
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(A+10))))
	*(*uint8)(unsafe.Add(a, uint32(B+5))) = uint8(gL)
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(A+12))))
	*(*uint8)(unsafe.Add(a, uint32(B+dq))) = uint8(gM)
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(A+14))))
	*(*uint8)(unsafe.Add(a, uint32(B+7))) = uint8(gN)
	ds = A + 16
	if ds != v+bQ {
		A = ds
		B = B + dr
		goto bC
	}
	goto by
az:
	if uint64(L) < 21474836480 {
		g = i
		f = Q
		am = L
		ae = ad
		goto i
	}
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	if gO != 45 {
		g = i
		f = Q
		am = L
		ae = ad
		goto i
	}
	goto aA
aB:
	bV = dw
	goto aC
aD:
	dF = i
	dG = dv
	goto aF
aG:
	C = dF
	D = dG
bD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(gU)
	dH = 2
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(C+dH))))
	*(*uint8)(unsafe.Add(a, uint32(D+1))) = uint8(gV)
	dI = 4
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(C+dI))))
	*(*uint8)(unsafe.Add(a, uint32(D+dH))) = uint8(gW)
	dJ = 6
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(C+dJ))))
	*(*uint8)(unsafe.Add(a, uint32(D+3))) = uint8(gX)
	dK = 8
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(C+dK))))
	*(*uint8)(unsafe.Add(a, uint32(D+dI))) = uint8(gY)
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(C+10))))
	*(*uint8)(unsafe.Add(a, uint32(D+5))) = uint8(gZ)
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(C+12))))
	*(*uint8)(unsafe.Add(a, uint32(D+dJ))) = uint8(g0)
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(C+14))))
	*(*uint8)(unsafe.Add(a, uint32(D+7))) = uint8(g1)
	dL = C + 16
	if dL != i+dx {
		C = dL
		D = D + dK
		goto bD
	}
	goto aH
bE:
	if ae != 3 {
		goto bF
	}
	if uint32(f) < 3 {
		w = f
		goto a
	}
bG:
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	dQ = 48
	dR = 65535
	dS = 9
	if base.B2i32(uint32(dS) < uint32((g7-dQ)&dR))|base.B2i32(uint32(dS) < uint32((dN-dQ)&dR)) != 0 {
		w = f
		goto a
	}
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if 9 < uint32((g8-48)&65535) {
		w = f
		goto a
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(k)+7)) = uint8(g9)
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(ha)
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+9)) = uint8(hb)
	dT = f - 3
	if uint32(dT) <= uint32(f) {
		goto bH
	}
	dU = 0
bI:
	w = dU - base.B2i32(f != 3)
	goto a
aI:
	if uint64(am) < 12884901888 {
		w = f
		goto a
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if dN != 45 {
		goto bE
	}
	goto aJ
aK:
	dP = dO
	goto aL
bF:
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if g6 != 45 {
		w = f
		goto a
	}
	if 2 < uint32(f) {
		goto bG
	}
	w = f
	goto a
bH:
	dU = dT
	goto bI
D:
	dX = cy - 1
	if dX != 0 {
		cy = dX
		bD = bD + 8
		goto ai
	}
	goto ak
T:
	Y = aS + 8
	goto U
bJ:
	eA = H + 7
	eB = t - 4
	if uint32(eB) < uint32(eA) {
		ca = t
		goto G
	}
	aY = eA
bK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(Y+aY<<1))))
	if hR != 45 {
		goto bL
	}
	eC = aY + 2
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(Y+eC<<1))))
	if hS == 45 {
		ca = aY
		goto G
	}
	eD = eC
bM:
	eE = eD + 1
	if uint32(eE) <= uint32(eB) {
		aY = eE
		goto bK
	}
	ca = t
G:
	if uint32(t) < uint32(H+2) {
		goto af
	}
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	cb = 0
	aZ = t - 2 - H
	a0 = ca - H - 2
	hT = base.B2i32(uint32(aZ) < uint32(a0))
	if uint32(aZ) < uint32(a0) {
		goto bN
	}
	bo = a0
bO:
	if uint32(bo) < 4 {
		az = cb
		aA = cb
		aB = d
		aC = d
		aD = d
		aE = d
		aF = d
		aG = d
		aH = d
		aI = d
		aJ = d
		aK = d
		aL = d
		aM = cb
		goto h
	}
	if uint32(aZ) < uint32(a0) {
		goto bP
	}
	eF = a0
bQ:
	eG = 0
	bp = eG
	eH = eG
	bq = 3
bR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eI = bq << 1
	ay = eI + ax
	eJ = ay + 4
	br = eJ
	bs = eF<<1 - eI
bS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	if hU != 45 {
		goto bT
	}
	if bs != 0 {
		goto bU
	}
	eM = 0
bV:
	if bs != 0 {
		goto bW
	}
	cc = -1
bX:
	if cc != -1 {
		cd = cc
		goto bY
	}
bZ:
	cd = bo
bY:
	ce = cd - bq
	if ce == 2 {
		goto b0
	}
	if eH&255 == 0 {
		goto b1
	}
	eQ = 1
	eR = b + 248 + bp&255<<3
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	if eS != 0 {
		goto b2
	}
	eT = ce
b3:
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = eT
	I = bp
	J = eQ
b:
	eU = cd + 1
	if uint32(eU) < uint32(bo) {
		bp = I
		eH = J
		bq = eU
		goto bR
	}
	goto A
n:
	cg = 0
	goto u
V:
	p = 0
b4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aT = p + Y
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(aT+2))))
	if ht != 45 {
		goto H
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(aT+3))))
	switch hu - 117 {
	case 0:
		goto b5
	default:
	case 3:
		goto b6
	}
H:
	if uint32(bb) < uint32(p+3) {
		goto n
	}
b7:
	p = p + 1
	goto b4
b8:
	if p == -2 {
		goto n
	}
	d4 = p + 7
	d5 = t - 4
	if uint32(d5) < uint32(d4) {
		bZ = t
		goto I
	}
	aU = d4
b9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(aU+Y))))
	if hx != 45 {
		goto ca
	}
	d6 = aU + 2
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(Y+d6))))
	if hy == 45 {
		bZ = aU
		goto I
	}
	d7 = d6
cb:
	d8 = d7 + 1
	if uint32(d8) <= uint32(d5) {
		aU = d8
		goto b9
	}
	bZ = t
I:
	if uint32(t) < uint32(p+2) {
		goto ag
	}
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	bc = 0
	d9 = 2
	ea = t - p - d9
	eb = bZ - p - d9
	if uint32(ea) < uint32(eb) {
		goto cc
	}
	au = eb
cd:
	if uint32(au) < 4 {
		az = bc
		aA = bc
		aB = d
		aC = d
		aD = d
		aE = d
		aF = d
		aG = d
		aH = d
		aI = d
		aJ = d
		aK = d
		aL = d
		aM = bc
		goto h
	}
	ec = 0
	ed = ec - Y
	ee = ec
	aV = 3
	bd = bc
ce:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = aV + aT
	aW = E + 2
	Z = au - aV
	be = 0
	if base.B2i32(aW&3 == be)|base.B2i32(Z == be) == be {
		goto cf
	}
	ag = aW
	ah = Z
	aX = base.B2i32(Z != be)
p:
	if aX == 0 {
		goto J
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if base.B2i32(45 == hD)|base.B2i32(uint32(ah) < 4) == 0 {
		goto cg
	}
	el = ag
	b5 = ah
ch:
	if b5 == 0 {
		goto J
	}
	av = el
	aw = b5
m:
	bm = av
	em = aw
ci:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if 45 == hF {
		goto cj
	}
	en = 1
	eo = em - en
	if eo != 0 {
		bm = bm + en
		em = eo
		goto ci
	}
J:
	bn = 0
ck:
	if bn+ed-1 == p {
		goto cl
	}
	ep = ed - p + bn - 2
cm:
	if bn != 0 {
		goto cn
	}
	b6 = au
co:
	b7 = b6 - aV
	if b7 == 2 {
		goto cp
	}
	if ee&255 == 0 {
		goto cq
	}
	es = 1
	et = b + 248 + bd&255<<3
	eu = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if eu != 0 {
		goto cr
	}
	ev = b7
cs:
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = ev
	F = es
	G = bd
c:
	ew = b6 + 1
	if uint32(ew) < uint32(au) {
		ee = F
		aV = ew
		bd = G
		goto ce
	}
	goto A
b5:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(aT+4))))
	if hw == 45 {
		goto b8
	}
	goto H
b6:
	d2 = 0
	if uint32(bb) < uint32(p+3) {
		cg = d2
		goto u
	}
	d3 = 0
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(aT+4))))
	if hv == 45 {
		az = d2
		aA = d3
		aB = d
		aC = d
		aD = d
		aE = d
		aF = d
		aG = d
		aH = d
		aI = d
		aJ = d
		aK = d
		aL = d
		aM = d3
		goto h
	}
	goto b7
ca:
	d7 = aU
	goto cb
cc:
	au = ea
	goto cd
cf:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if hz == 45 {
		goto ct
	}
	bf = Z - 1
	b0 = 0
	ft = 3
	bg = E + ft
	if base.B2i32(bg&ft == b0)|base.B2i32(bf == b0) != 0 {
		ag = bg
		ah = bf
		aX = base.B2i32(bf != b0)
		goto p
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if hA == 45 {
		av = bg
		aw = bf
		goto m
	}
	bh = Z - 2
	b1 = 0
	bi = E + 4
	if base.B2i32(bi&3 == b1)|base.B2i32(bh == b1) != 0 {
		ag = bi
		ah = bh
		aX = base.B2i32(bh != b1)
		goto p
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if hB == 45 {
		av = bi
		aw = bh
		goto m
	}
	ef = 3
	bj = Z - ef
	b2 = 0
	bk = E + 5
	if base.B2i32(bk&ef == b2)|base.B2i32(bj == b2) != 0 {
		ag = bk
		ah = bj
		aX = base.B2i32(bj != b2)
		goto p
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if hC == 45 {
		av = bk
		aw = bj
		goto m
	}
	eg = Z - 4
	ag = E + 6
	ah = eg
	aX = base.B2i32(eg != 0)
	goto p
ct:
	av = aW
	aw = Z
	goto m
cg:
	bl = ag
	b3 = ah
cu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bl)))
	eh = hE ^ 757935405
	ei = -2139062144
	if (16843008-eh|eh)&ei != ei {
		av = bl
		aw = b3
		goto m
	}
	ej = 4
	ek = bl + ej
	b4 = b3 - ej
	if 3 < uint32(b4) {
		bl = ek
		b3 = b4
		goto cu
	}
	el = ek
	b5 = b4
	goto ch
cj:
	bn = bm
	goto ck
cl:
	ep = au
	goto cm
cn:
	b6 = ep
	goto co
cp:
	u = 0
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	switch hG - 99 {
	case 0:
		goto cv
	default:
		F = u
		G = u
		goto c
	case 3:
		goto cw
	case 5:
		goto cx
	case 8:
		goto cy
	case 11:
		goto cz
	}
f:
	b8 = b + 248 + R<<3
	hM = *(*int32)(unsafe.Add(a, uint32(b8)))
	if hM != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b8))) = aV + p + 5
	F = 1
	G = R
	goto c
cB:
	R = 3
	goto f
cC:
	R = 1
	goto f
cz:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	if hL != 117 {
		F = u
		G = u
		goto c
	}
	R = 6
	goto f
cx:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	if hK != 99 {
		F = u
		G = u
		goto c
	}
	R = 5
	goto f
cw:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	if hJ != 119 {
		F = u
		G = u
		goto c
	}
	R = 4
	goto f
cy:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	switch hI - 102 {
	case 0:
		R = 2
		goto f
	default:
		F = u
		G = u
		goto c
	case 8:
		goto cB
	}
cv:
	eq = 0
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	er = hH - 97
	if er == eq {
		R = eq
		goto f
	}
	if er == 14 {
		goto cC
	}
	F = u
	G = u
	goto c
cA:
	F = 0
	G = R
	goto c
cq:
	F = 0
	G = bd
	goto c
cr:
	ev = b7 + eu + es
	goto cs
cD:
	if H != -2 {
		goto bJ
	}
	goto n
X:
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(ax+8))))
	if hQ == 45 {
		goto cD
	}
	goto x
Y:
	ey = 0
	if uint32(bb) < uint32(H+3) {
		cg = ey
		goto u
	}
	ez = 0
	hP = int32(*(*uint16)(unsafe.Add(a, uint32(ax+8))))
	if hP == 45 {
		az = ey
		aA = ez
		aB = d
		aC = d
		aD = d
		aE = d
		aF = d
		aG = d
		aH = d
		aI = d
		aJ = d
		aK = d
		aL = d
		aM = ez
		goto h
	}
	goto Z
bL:
	eD = aY
	goto bM
bN:
	bo = aZ
	goto bO
bP:
	eF = aZ
	goto bQ
bT:
	eK = 2
	eL = bs - eK
	if eL != 0 {
		br = br + eK
		bs = eL
		goto bS
	}
	goto bZ
bU:
	eM = br
	goto bV
bW:
	cc = (-4 - ax + eM) >> 1
	goto bX
b0:
	q = 0
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(eJ))))
	switch hV - 99 {
	case 0:
		goto cE
	default:
		I = q
		J = q
		goto b
	case 3:
		goto cF
	case 5:
		goto cG
	case 8:
		goto cH
	case 11:
		goto cI
	}
g:
	cf = b + 248 + S<<3
	h1 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if h1 != 0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(cf))) = H + bq + 5
	I = S
	J = 1
	goto b
cK:
	S = 3
	goto g
cL:
	S = 1
	goto g
cI:
	eP = 6
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(ay+eP))))
	if h0 == 117 {
		S = eP
		goto g
	}
	I = q
	J = q
	goto b
cG:
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(ay+6))))
	if hZ != 99 {
		I = q
		J = q
		goto b
	}
	S = 5
	goto g
cF:
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(ay+6))))
	if hY != 119 {
		I = q
		J = q
		goto b
	}
	S = 4
	goto g
cH:
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(ay+6))))
	switch hX - 102 {
	case 0:
		S = 2
		goto g
	default:
		I = q
		J = q
		goto b
	case 8:
		goto cK
	}
cE:
	eN = 0
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(ay+6))))
	eO = hW - 97
	if eO == eN {
		S = eN
		goto g
	}
	if eO == 14 {
		goto cL
	}
	I = q
	J = q
	goto b
cJ:
	I = S
	J = q
	goto b
b1:
	I = bp
	J = 0
	goto b
b2:
	eT = ce + eS + eQ
	goto b3
q:
	iN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	iO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(b)+252))
	iS = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iS
	by = bx
	goto o
z:
	*(*uint8)(unsafe.Add(a, uint32(l6)+40)) = uint8(fr)
	jl = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l6))) = jl
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+176)))
	*(*uint16)(unsafe.Add(a, uint32(l6)+8)) = uint16(iM)
	bx = 1
	goto q
e:
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = 0
	eY = 0
	aa = ai
cM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eZ = b + 112 + aa<<3
	ch = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if ch == 0 {
		goto K
	}
	ct = *(*int64)(unsafe.Add(a, uint32(eZ)))
	if 4294967296 <= uint64(ct) {
		goto cN
	}
	im = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[4])))
	io = *(*int32)(unsafe.Add(a, uint32(in)+1876))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = io
K:
	e2 = int32(1) << (uint(aa) % 32)
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if e2&ip == 0 {
		goto cO
	}
	iq = *(*int32)(unsafe.Add(a, uint32(l3+aa<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iq
	jj = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jj
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(b)+176)))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(ir)
	aj = 0
	m.StepsLeft = c - 1
	e3 = Fn7594(m, l0, l5, b+16, aa, b+88, b+224)
	a = m.M
	c = m.StepsLeft
	if e3 == aj {
		ak = aj
		goto k
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if is&1 == 0 {
		ak = aj
		goto k
	}
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(b+267))) = uint8(bt)
	*(*uint16)(unsafe.Add(a, uint32(b)+265)) = uint16(bt)
	it = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+264)) = uint8(it)
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l
	if base.B2i32(ch == bt)|base.B2i32(l == bt) != 0 {
		ak = aj
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == x {
		goto cP
	}
	iu = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if iu != iv {
		ak = aj
		goto k
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if iw&8 != 0 {
		goto cQ
	}
cR:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	e4 = 1024
	e5 = a1 & e4
	aN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if bu&e4 == 0 {
		goto cS
	}
	iD = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bu&64 != 0 {
		goto cT
	}
	cl = iD
cU:
	if e5 != 0 {
		goto cV
	}
	if aN == 0 {
		goto cW
	}
	iG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a1&64 != 0 {
		goto cX
	}
	ff = iG
cY:
	cm = ff
	cn = aN - 1
	co = cl
cZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	fi = base.B2i32(fg == fh)
	if fg != fh {
		bv = fi
		goto w
	}
	fj = 1
	if cn != 0 {
		cm = cm + 2
		cn = cn - fj
		co = co + fj
		goto cZ
	}
	bv = fi
w:
	a2 = bv
r:
	ak = a2
k:
	if e3 == 0 {
		bx = aj
		goto q
	}
	bw = ak
c0:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+264)))
	if fk|base.B2i32(ch == 0) != 0 {
		goto c1
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b))) = jk
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+176)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(iH)
	m.StepsLeft = c - 1
	fl = Fn7594(m, l0, l5, b, aa, b+104, b+224)
	a = m.M
	c = m.StepsLeft
	if fl == 0 {
		cp = bw
		goto L
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if iI&1 == 0 {
		cp = bw
		goto L
	}
	fm = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+264)) = uint8(fm)
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iJ
	cp = fm
L:
	if fl == 0 {
		goto c2
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+264)))
	fn = cp
	fo = iK
c3:
	if fo&255 != 0 {
		goto c4
	}
c5:
	if fn != 0 {
		goto c6
	}
	fp = 0
c7:
	fq = fp | eY
	a3 = aa
c8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if a3 == 7 {
		fr = fq
		goto z
	}
	cq = a3 + 1
	if l4&(int32(2)<<(uint(a3)%32))&254 == 0 {
		a3 = cq
		goto c8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = 0
	if uint32(a3) <= 5 {
		eY = fq
		aa = cq
		goto cM
	}
	fs = cq
	goto y
aa:
	ai = 3
	goto e
ab:
	ai = 4
	goto e
ac:
	ai = 5
	goto e
ad:
	ai = 6
	goto e
cN:
	e0 = 0
	il = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.StepsLeft = c - 1
	e1 = Fn5972(m, l0, il, base.I32_wrap_i64(ct), base.I32_wrap_i64(int64(uint64(ct)>>32)), e0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e1
	if e1 != 0 {
		goto K
	}
	bx = e0
	goto q
cO:
	bw = 0
	goto c0
cP:
	ak = 1
	goto k
cQ:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ix&8 != 0 {
		ak = aj
		goto k
	}
	goto cR
cS:
	if e5 == 0 {
		goto c9
	}
	if aN == 0 {
		goto da
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a1&64 != 0 {
		goto db
	}
	e8 = iB
dc:
	iC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bu&64 != 0 {
		goto dd
	}
	e9 = iC
de:
	ci = e9
	cj = aN - 1
	ck = e8
df:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	fc = base.B2i32(fa == fb)
	if fa != fb {
		bv = fc
		goto w
	}
	fd = 1
	if cj != 0 {
		ci = ci + 2
		cj = cj - fd
		ck = ck + fd
		goto df
	}
	bv = fc
	goto w
c9:
	iy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bu&64 != 0 {
		goto dg
	}
	e6 = iy
dh:
	iz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a1&64 != 0 {
		goto di
	}
	e7 = iz
dj:
	m.StepsLeft = c - 1
	iA = Fn1011(m, e6, e7, aN<<1)
	a = m.M
	c = m.StepsLeft
	a2 = base.B2i32(iA == 0)
	goto r
dg:
	e6 = x + 8
	goto dh
di:
	e7 = l + 8
	goto dj
da:
	a2 = 1
	goto r
db:
	e8 = l + 8
	goto dc
dd:
	e9 = x + 8
	goto de
cT:
	cl = x + 8
	goto cU
cV:
	iE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a1&64 != 0 {
		goto dk
	}
	fe = iE
dl:
	m.StepsLeft = c - 1
	iF = Fn1011(m, cl, fe, aN)
	a = m.M
	c = m.StepsLeft
	a2 = base.B2i32(iF == 0)
	goto r
dk:
	fe = l + 8
	goto dl
cW:
	a2 = 1
	goto r
cX:
	ff = l + 8
	goto cY
c1:
	fn = bw
	fo = fk
	goto c3
c2:
	bx = 0
	goto q
c4:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l6+12+aa<<2))) = iL
	goto c5
c6:
	fp = e2
	goto c7
}
func Fn7827(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, f5, c, y, s, r, cJ, ag, ah, f6, D, cK, br, f7, ai, bs int32
	var cL, cM, cN, f8, f9, cO, ga, gb, gc, gd, ge, gf, gg, cP, aj, ak int32
	var gh, E, cQ, bt, gi, al, bu, cR, cS, cT, gj, gk, cU, gl, gm, gn int32
	var gp, gq, gr, gs, t, am, an, gt, F, cV, bv, gu, ao, bw, cW, cX int32
	var cY, gv, gw, cZ, gx, gy, gz, gA, gB, gC, gD, W, ap, aq, gE, G int32
	var c0, bx, gF, ar, by, c1, c2, c3, gG, gH, c4, gI, gJ, gK, gL, gM int32
	var gN, gO, as, at, gP, H, c5, bz, gQ, au, bA, c6, c7, c8, gR, gS int32
	var c9, gT, gU, gV, gW, gX, gY, gZ, l, av, bB, g0, I, da, bC, g1 int32
	var aw, bD, db, dc, dd, g2, g3, de, g4, g5, g6, g7, g8, g9, ha, ax int32
	var bE, hb, J, df, bF, hc, ay, bG, dg, dh, di, hd, he, dj, hf, hg int32
	var hh, hi, hj, hk, hl, dk, az, bH, hm, K, dl, bI, hn, aA, bJ, dm int32
	var dn, do, ho, hp, dp, hq, hr, hs, ht, hu, hv, hw, aB, bK, hx, L int32
	var dq, bL, hy, aC, bM, dr, ds, dt, hz, hA, du, hB, hC, hD, hE, hF int32
	var hG, hH, dv, aD, bN, hI, N, dw, bO, hJ, aE, bP, dx, dy, dz, hK int32
	var hL, dA, hM, hN, hO, hP, hQ, hR, hS, aF, bQ, hT, O, dB, bR, hU int32
	var aG, bS, dC, dD, dE, hV, hW, dF, hX, hY, hZ, h0, h1, h2, h3, dG int32
	var aH, bT, h4, P, dH, bU, h5, aI, bV, dI, dJ, dK, h6, h7, dL, h8 int32
	var h9, ia, ib, ic, id, ie, u, z, dM, aJ, n, ig, ih, ii, dN, ij int32
	var ik, dO, il, aK, dP, aL, o, im, in, io, dQ, ip, iq, dR, ir, aM int32
	var dS, aN, p, is, it, iu, dT, iv, iw, dU, ix, aO, dV, aP, q, iy int32
	var iz, iA, dW, iB, iC, dX, iD, aQ, iE, v, dY, iF, iG, iH, w, dZ int32
	var iI, iJ, iK, x, d0, iL, iM, A, iN, d, bW, d1, d2, bX, d3, d4 int32
	var d5, bY, iO, bZ, d6, d7, d8, d9, ea, eb, ec, ed, iP, ee, b0, aR int32
	var ef, eg, b1, eh, ei, ej, b2, iQ, b3, ek, el, em, en, eo, ep, eq int32
	var er, b4, aS, iR, es, et, eu, ev, ew, iS, ex, iT, ey, ez, eA, eB int32
	var eC, b5, eD, aT, eE, eF, eG, eH, aU, b6, iU, eI, eJ, eK, eL, eM int32
	var aV, b7, iV, eN, iW, eO, eP, iX, iY, eQ, e int32
	var Q, f, g, h, i, j, k, eR, eS, eT, eU, eV, eW, eX, eY, X float64
	var Y, Z, eZ, e0, e1, B, C, R, S, T, U, V float64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, b8, b9, e2, e3, e4, e5, e6, iZ, ca int64
	var i0, e7, cb, bj, e8, e9, fa, cc, fb, cd, ce, cf, fc, fd, fe, ff int64
	var fg, i1, cg, i2, fh, ch, bk, fi, fj, fk, ci, fl, cj, bl, ck, cl int64
	var fm, fn, bm, fo, fp, cm, fq, cn, fr, co, fs, aa, cp, cq, ft, fu int64
	var bn, fv, fw, cr, fx, fy, cs, fz, fA, ct, fB, ab, cu, cv, fC, fD int64
	var bo, fE, fF, cw, fG, fH, fI, i3, cx, fJ, ac, cy, cz, fK, fL, bp int64
	var fM, fN, cA, fO, fP, cB, fQ, i4, cC, cD, fR, fS, cE, bq, fT, fU int64
	var fV, ad, cF, fW, fX, fY, fZ, f0, ae, cG, f1, f2, f3, cH, f4, i5 int64
	var i6, cI int64
	af = 0
	f5 = m.G0
	c = f5 - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = l0
	Q = *(*float64)(unsafe.Add(a, uint32(l1)+48))
	f = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	g = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	h = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	i = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	j = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_lt(k, float64(0)) == af {
		goto C
	}
	cP = -1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = cP
	if uint64(base.I64_reinterpret_f64(k)&9223372036854775807) < 9218868437227405312 {
		t = cP
		goto i
	}
D:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = aX
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = aX
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = aX
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = aX
	aj = 0
	ak = c + 192
	gh = m.G0
	E = gh - 16
	m.G0 = E
	if base.B2i32(base.F64_ge(k, float64(-2.147483648e+09)) == aj)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(k)&9223372036854775807))|(base.B2i32(base.F64_le(k, float64(2.147483647e+09)) == aj)|base.F64_ne(k, base.F64_trunc(k))) == aj {
		goto E
	}
	gm = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if gm&1 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	gn = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if gn == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	gp = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(gp)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
j:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ak
	m.StepsLeft = b - 1
	Fn10886(m, k, E+4)
	a = m.M
	b = m.StepsLeft
	gq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gs = 0
	*(*uint8)(unsafe.Add(a, uint32(gq+gr))) = uint8(gs)
F:
	m.G0 = E + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(c))) = 8436308
	m.StepsLeft = b - 1
	Fn11038(m, l0, 738, c, 1)
	a = m.M
	b = m.StepsLeft
	e = aj
a:
	m.G0 = c + 224
	m.StepsLeft = b
	return e
i:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(j)&9223372036854775807) {
		goto G
	}
	W = 0
	eU = float64(0)
	if base.B2i32(base.B2i32(W < t)&base.F64_lt(j, eU) == W)&(base.B2i32(base.F64_gt(j, eU) == W)|base.B2i32(W <= t)) == W {
		goto H
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(i)&9223372036854775807) {
		goto I
	}
	l = 0
	eV = float64(0)
	if base.B2i32(l < t)&base.F64_lt(i, eV)|base.B2i32(t < l)&base.F64_gt(i, eV) != 0 {
		goto J
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(h)&9223372036854775807) {
		goto K
	}
	dk = 0
	eW = float64(0)
	if base.B2i32(dk < t)&base.F64_lt(h, eW)|base.B2i32(t < dk)&base.F64_gt(h, eW) != 0 {
		goto L
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(g)&9223372036854775807) {
		goto M
	}
	dv = 0
	eX = float64(0)
	if base.B2i32(dv < t)&base.F64_lt(g, eX)|base.B2i32(t < dv)&base.F64_gt(g, eX) != 0 {
		goto N
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(f)&9223372036854775807) {
		goto O
	}
	dG = 0
	eY = float64(0)
	if base.B2i32(dG < t)&base.F64_lt(f, eY)|base.B2i32(t < dG)&base.F64_gt(f, eY) != 0 {
		goto P
	}
	u = c + 188
	z = c + 184
	dM = 8448937
	aJ = m.G0
	n = aJ + -64
	m.G0 = n
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(Q)&9223372036854775807) {
		goto Q
	}
	if base.F64_lt(Q, float64(0)) != 0 {
		goto R
	}
S:
	dN = 1
	if base.F64_gt(Q, float64(0)) == 0 {
		aK = dN
		goto e
	}
	ij = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 <= ij {
		aK = dN
		goto e
	}
T:
	ik = *(*int32)(unsafe.Add(a, uint32(u)))
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = a9
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = a9
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = a9
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = a9
	dO = 0
	m.StepsLeft = b - 1
	il = Fn1788(m, aJ+-32, Q, dO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = il
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = dM
	m.StepsLeft = b - 1
	Fn1069(m, ik, 737, aJ+-48)
	a = m.M
	b = m.StepsLeft
	aK = dO
e:
	m.G0 = n - -64
	if aK == 0 {
		e = l
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	dP = 8448689
	aL = m.G0
	o = aL + -64
	m.G0 = o
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(X)&9223372036854775807) {
		goto U
	}
	if base.F64_lt(X, float64(0)) != 0 {
		goto V
	}
W:
	dQ = 1
	if base.F64_gt(X, float64(0)) == 0 {
		aM = dQ
		goto f
	}
	ip = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 <= ip {
		aM = dQ
		goto f
	}
X:
	iq = *(*int32)(unsafe.Add(a, uint32(u)))
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(o)+56)) = bb
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = bb
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = bb
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = bb
	dR = 0
	m.StepsLeft = b - 1
	ir = Fn1788(m, aL+-32, X, dR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ir
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = dP
	m.StepsLeft = b - 1
	Fn1069(m, iq, 737, aL+-48)
	a = m.M
	b = m.StepsLeft
	aM = dR
f:
	m.G0 = o - -64
	if aM == 0 {
		e = l
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l1)+64))
	dS = 8448567
	aN = m.G0
	p = aN + -64
	m.G0 = p
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(Y)&9223372036854775807) {
		goto Y
	}
	if base.F64_lt(Y, float64(0)) != 0 {
		goto Z
	}
aa:
	dT = 1
	if base.F64_gt(Y, float64(0)) == 0 {
		aO = dT
		goto g
	}
	iv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 <= iv {
		aO = dT
		goto g
	}
ab:
	iw = *(*int32)(unsafe.Add(a, uint32(u)))
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(p)+56)) = bd
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = bd
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = bd
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = bd
	dU = 0
	m.StepsLeft = b - 1
	ix = Fn1788(m, aN+-32, Y, dU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ix
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = dS
	m.StepsLeft = b - 1
	Fn1069(m, iw, 737, aN+-48)
	a = m.M
	b = m.StepsLeft
	aO = dU
g:
	m.G0 = p - -64
	if aO == 0 {
		e = l
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l1)+72))
	dV = 8448601
	aP = m.G0
	q = aP + -64
	m.G0 = q
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(Z)&9223372036854775807) {
		goto ac
	}
	if base.F64_lt(Z, float64(0)) != 0 {
		goto ad
	}
ae:
	dW = 1
	if base.F64_gt(Z, float64(0)) == 0 {
		aQ = dW
		goto h
	}
	iB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 <= iB {
		aQ = dW
		goto h
	}
af:
	iC = *(*int32)(unsafe.Add(a, uint32(u)))
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(q)+56)) = bf
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = bf
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = bf
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = bf
	dX = 0
	m.StepsLeft = b - 1
	iD = Fn1788(m, aP+-32, Z, dX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = iD
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = dV
	m.StepsLeft = b - 1
	Fn1069(m, iC, 737, aP+-48)
	a = m.M
	b = m.StepsLeft
	aQ = dX
h:
	m.G0 = q - -64
	if aQ == 0 {
		e = l
		goto a
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	iE = m.G0
	v = iE - 48
	m.G0 = v
	dY = base.F64_ge(base.F64_abs(eZ), float64(4.294967296e+09))
	if dY != 0 {
		goto ag
	}
ah:
	m.G0 = v + 48
	if base.B2i32(dY == 0) == 0 {
		e = l
		goto a
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	iH = m.G0
	w = iH - 48
	m.G0 = w
	dZ = base.F64_ge(base.F64_abs(e0), float64(4.294967296e+09))
	if dZ != 0 {
		goto ai
	}
aj:
	m.G0 = w + 48
	if base.B2i32(dZ == 0) == 0 {
		e = l
		goto a
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	iK = m.G0
	x = iK - 48
	m.G0 = x
	d0 = base.F64_ge(base.F64_abs(e1), float64(4.294967296e+09))
	if d0 != 0 {
		goto ak
	}
al:
	m.G0 = x + 48
	if base.B2i32(d0 == 0) == 0 {
		e = l
		goto a
	}
	A = c + 192
	iN = m.G0
	d = iN - 160
	m.G0 = d
	B = *(*float64)(unsafe.Add(a, uint32(l1)+72))
	b8 = base.I64_reinterpret_f64(B)
	bW = 0
	if base.B2i32(9218868437227405311 < uint64(b8&9223372036854775807))|base.B2i32(base.F64_ge(B, float64(-9.223372036854776e+18)) == bW)|(base.B2i32(base.F64_le(B, float64(9.223372036854775e+18)) == bW)|base.F64_ne(B, base.F64_trunc(B))) == bW {
		goto am
	}
	if base.F64_ge(base.F64_abs(B), float64(7.922816251426434e+28)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = 0
	e5 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = e5
	d1 = base.I32_wrap_i64(int64(uint64(b8)>>52))&2047 - 1023
	d2 = base.I32_div_s(d1, int32(32))
	bX = d + 112 + base.I32_extend16_s(d2)<<2
	e6 = b8&4503599627370495 | 4503599627370496
	d3 = base.I32_extend16_s(d1 - d2<<5)
	iZ = int64(uint64(e6) >> (uint(base.I64_extend_i32_u(52-d3)) % 64))
	*(*uint32)(unsafe.Add(a, uint32(bX))) = uint32(iZ)
	ca = e6 << (uint(base.I64_extend_i32_u(d3+12)) % 64)
	if ca == e5 {
		goto k
	}
	i0 = int64(uint64(ca) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(bX-4))) = uint32(i0)
	d4 = base.I32_wrap_i64(ca)
	if d4 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bX-8))) = d4
k:
	d5 = 488281
	bY = *(*int32)(unsafe.Add(a, uint32(d)+116))
	iO = *(*int32)(unsafe.Add(a, uint32(d)+112))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if bZ == d5 {
		goto an
	}
	d7 = bZ
	d8 = d5
ao:
	if uint32(d8) <= uint32(d7) {
		goto b
	}
	d9 = bY
	ea = bZ
	eb = iO
	ec = base.F64_lt(B, float64(0))
ap:
	e7 = base.I64_extend_i32_u(d9)
	cb = 32
	bj = 1000000000
	e8 = base.I64_div_u_s(e7|base.I64_extend_i32_u(ea)<<(uint(cb)%64), bj)
	e9 = base.I64_extend_i32_u(eb) | (e7-e8*bj)<<(uint(cb)%64)
	fa = base.I64_div_u_s(e9, bj)
	cc = fa + e8<<(uint(cb)%64)
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(d)+153)) = ed
	iP = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+152)) = uint8(iP)
	fb = e9 - fa*bj
	ee = base.I32_wrap_i64(fb)
	if ec == ed {
		cd = cc
		b0 = ee
		goto l
	}
	if fb == 0 {
		goto aq
	}
	cd = cc ^ -1
	b0 = 1000000000 - ee
l:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = b0
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = cd
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = aR
	C = *(*float64)(unsafe.Add(a, uint32(l1)+64))
	ce = base.I64_reinterpret_f64(C)
	if base.B2i32(9218868437227405311 < uint64(ce&9223372036854775807))|base.B2i32(base.F64_ge(C, float64(-9.223372036854776e+18)) == aR)|(base.B2i32(base.F64_le(C, float64(9.223372036854775e+18)) == aR)|base.F64_ne(C, base.F64_trunc(C))) == aR {
		goto ar
	}
	if base.F64_ge(base.F64_abs(C), float64(7.922816251426434e+28)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	ff = 0
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = ff
	ef = base.I32_wrap_i64(int64(uint64(ce)>>52))&2047 - 1023
	eg = base.I32_div_s(ef, int32(32))
	b1 = d + 96 + base.I32_extend16_s(eg)<<2
	fg = ce&4503599627370495 | 4503599627370496
	eh = base.I32_extend16_s(ef - eg<<5)
	i1 = int64(uint64(fg) >> (uint(base.I64_extend_i32_u(52-eh)) % 64))
	*(*uint32)(unsafe.Add(a, uint32(b1))) = uint32(i1)
	cg = fg << (uint(base.I64_extend_i32_u(eh+12)) % 64)
	if cg == ff {
		goto m
	}
	i2 = int64(uint64(cg) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(b1-4))) = uint32(i2)
	ei = base.I32_wrap_i64(cg)
	if ei == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b1-8))) = ei
m:
	ej = 488
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+100))
	iQ = *(*int32)(unsafe.Add(a, uint32(d)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if b3 == ej {
		goto as
	}
	el = b3
	em = ej
at:
	if uint32(em) <= uint32(el) {
		goto b
	}
	en = b2
	eo = b3
	ep = iQ
	eq = base.F64_lt(C, float64(0))
au:
	fh = base.I64_extend_i32_u(en)
	ch = 32
	bk = 1000000
	fi = base.I64_div_u_s(fh|base.I64_extend_i32_u(eo)<<(uint(ch)%64), bk)
	fj = base.I64_extend_i32_u(ep) | (fh-fi*bk)<<(uint(ch)%64)
	fk = base.I64_div_u_s(fj, bk)
	ci = fk + fi<<(uint(ch)%64)
	fl = fj - fk*bk
	er = base.I32_wrap_i64(fl)
	if eq == 0 {
		cj = ci
		b4 = er
		goto n
	}
	if fl == 0 {
		goto av
	}
	cj = ci ^ -1
	b4 = 1000000 - er
n:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(d)+129)) = aS
	iR = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(iR)
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = cj
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = b4 * 1000
	R = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(R)&9223372036854775807))|base.B2i32(base.F64_ge(R, float64(-9.223372036854776e+18)) == aS)|(base.B2i32(base.F64_le(R, float64(9.223372036854775e+18)) == aS)|base.F64_ne(R, base.F64_trunc(R))) != 0 {
		goto b
	}
	S = *(*float64)(unsafe.Add(a, uint32(l1)+48))
	es = 0
	if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(S)&9223372036854775807))|base.B2i32(base.F64_ge(S, float64(-9.223372036854776e+18)) == es)|(base.B2i32(base.F64_le(S, float64(9.223372036854775e+18)) == es)|base.F64_ne(S, base.F64_trunc(S))) != 0 {
		goto b
	}
	T = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	et = 0
	if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(T)&9223372036854775807))|base.B2i32(base.F64_ge(T, float64(-9.223372036854776e+18)) == et)|(base.B2i32(base.F64_le(T, float64(9.223372036854775e+18)) == et)|base.F64_ne(T, base.F64_trunc(T))) != 0 {
		goto b
	}
	U = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	eu = 0
	if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(U)&9223372036854775807))|base.B2i32(base.F64_ge(U, float64(-9.223372036854776e+18)) == eu)|(base.B2i32(base.F64_le(U, float64(9.223372036854775e+18)) == eu)|base.F64_ne(U, base.F64_trunc(U))) != 0 {
		goto b
	}
	V = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	ev = 0
	if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(V)&9223372036854775807))|base.B2i32(base.F64_ge(V, float64(-9.223372036854776e+18)) == ev)|(base.B2i32(base.F64_le(V, float64(9.223372036854775e+18)) == ev)|base.F64_ne(V, base.F64_trunc(V))) != 0 {
		goto b
	}
	bl = base.I64_trunc_sat_f64_s(V)
	ck = 24
	cl = 0
	fm = bl & 4294967295
	fn = ck * fm
	bm = 32
	fo = fm * cl
	fp = int64(uint64(bl) >> (uint(bm) % 64))
	cm = fo + ck*fp
	fq = fn + cm<<(uint(bm)%64)
	*(*int64)(unsafe.Add(a, uint32(d))) = fq
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(fq) < uint64(fn))) + (cl*fp + (base.I64_extend_i32_u(base.B2i32(uint64(cm) < uint64(fo)))<<(uint(bm)%64) | int64(uint64(cm)>>(uint(bm)%64)))) + (bl*cl + bl>>63*ck)
	ew = d + 16
	cn = *(*int64)(unsafe.Add(a, uint32(d)))
	fr = *(*int64)(unsafe.Add(a, uint32(d)+8))
	iS = base.B2i32(fr != cn>>63)
	if fr != cn>>63 {
		goto aw
	}
	co = cn
ax:
	fs = base.I64_trunc_sat_f64_s(U)
	aa = co + fs
	cp = 60
	cq = 0
	ft = aa & 4294967295
	fu = cp * ft
	bn = 32
	fv = ft * cq
	fw = int64(uint64(aa) >> (uint(bn) % 64))
	cr = fv + cp*fw
	fx = fu + cr<<(uint(bn)%64)
	*(*int64)(unsafe.Add(a, uint32(ew))) = fx
	*(*int64)(unsafe.Add(a, uint32(ew)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(fx) < uint64(fu))) + (cq*fw + (base.I64_extend_i32_u(base.B2i32(uint64(cr) < uint64(fv)))<<(uint(bn)%64) | int64(uint64(cr)>>(uint(bn)%64)))) + (aa*cq + aa>>63*cp)
	ex = d + 32
	fy = 0
	cs = *(*int64)(unsafe.Add(a, uint32(d)+16))
	fz = *(*int64)(unsafe.Add(a, uint32(d)+24))
	iT = base.B2i32(fz != cs>>63)
	if fz != cs>>63 {
		goto ay
	}
	fA = cs
az:
	ey = base.B2i32(fs < 0) ^ base.B2i32(aa < co)
	if ey != 0 {
		goto aA
	}
	ct = fA
aB:
	fB = base.I64_trunc_sat_f64_s(T)
	ab = ct + fB
	cu = 60
	cv = 0
	fC = ab & 4294967295
	fD = cu * fC
	bo = 32
	fE = fC * cv
	fF = int64(uint64(ab) >> (uint(bo) % 64))
	cw = fE + cu*fF
	fG = fD + cw<<(uint(bo)%64)
	*(*int64)(unsafe.Add(a, uint32(ex))) = fG
	*(*int64)(unsafe.Add(a, uint32(ex)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(fG) < uint64(fD))) + (cv*fF + (base.I64_extend_i32_u(base.B2i32(uint64(cw) < uint64(fE)))<<(uint(bo)%64) | int64(uint64(cw)>>(uint(bo)%64)))) + (ab*cv + ab>>63*cu)
	ez = d + 48
	fH = 0
	fI = *(*int64)(unsafe.Add(a, uint32(d)+32))
	i3 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	eA = base.B2i32(fB < fH) ^ base.B2i32(ab < ct) | base.B2i32(i3 != fI>>63)
	if eA != 0 {
		goto aC
	}
	cx = fI
aD:
	fJ = base.I64_trunc_sat_f64_s(S)
	ac = cx + fJ
	cy = 1000
	cz = 0
	fK = ac & 4294967295
	fL = cy * fK
	bp = 32
	fM = fK * cz
	fN = int64(uint64(ac) >> (uint(bp) % 64))
	cA = fM + cy*fN
	fO = fL + cA<<(uint(bp)%64)
	*(*int64)(unsafe.Add(a, uint32(ez))) = fO
	*(*int64)(unsafe.Add(a, uint32(ez)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(fO) < uint64(fL))) + (cz*fN + (base.I64_extend_i32_u(base.B2i32(uint64(cA) < uint64(fM)))<<(uint(bp)%64) | int64(uint64(cA)>>(uint(bp)%64)))) + (ac*cz + ac>>63*cy)
	fP = base.I64_trunc_sat_f64_s(R)
	cB = 0
	fQ = *(*int64)(unsafe.Add(a, uint32(d)+48))
	i4 = *(*int64)(unsafe.Add(a, uint32(d)+56))
	eB = base.B2i32(fJ < cB) ^ base.B2i32(ac < cx) | base.B2i32(i4 != fQ>>63)
	if eB != 0 {
		goto aE
	}
	cC = fQ
aF:
	cD = fP + cC
	if base.B2i32(fP < cB)^base.B2i32(cD < cC)|eB|(iS|eA)|(iT|ey) != 0 {
		goto b
	}
	fR = 1000
	fS = base.I64_div_s(cD, fR)
	cE = cD - fS*fR
	eC = base.I32_wrap_i64(cE)
	if cE < 0 {
		goto aG
	}
	b5 = eC
aH:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = b5 * 1000000
	bq = cE>>63 + fS
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = bq
	fT = -9007199254740992
	if bq == fT {
		goto aI
	}
	eD = base.B2i32(fT < bq)
aJ:
	if base.B2i32(eD == 0)|base.B2i32(9007199254740991 < bq) != 0 {
		goto b
	}
	aT = d - -64
	eE = d + 96
	eF = d + 112
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	aU = eH + eG
	if base.B2i32(eG < 0) == base.B2i32(aU < eH) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if base.F64_gt(k, float64(0)) != 0 {
		goto c
	}
	y = -1
	if base.F64_lt(j, float64(0)) != 0 {
		goto aL
	}
	if base.F64_gt(j, float64(0)) != 0 {
		goto c
	}
	if base.F64_lt(i, float64(0)) != 0 {
		goto aM
	}
	if base.F64_gt(i, float64(0)) != 0 {
		goto c
	}
	if base.F64_lt(h, float64(0)) != 0 {
		goto aN
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto c
	}
	if base.F64_lt(g, float64(0)) != 0 {
		goto aO
	}
	if base.F64_gt(g, float64(0)) != 0 {
		goto c
	}
	if base.F64_lt(f, float64(0)) != 0 {
		goto aP
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto c
	}
	if base.F64_lt(Q, float64(0)) != 0 {
		goto aQ
	}
	if base.F64_gt(Q, float64(0)) != 0 {
		goto c
	}
	eR = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	if base.F64_lt(eR, float64(0)) != 0 {
		goto aR
	}
	if base.F64_gt(eR, float64(0)) != 0 {
		goto c
	}
	eS = *(*float64)(unsafe.Add(a, uint32(l1)+64))
	if base.F64_lt(eS, float64(0)) != 0 {
		goto aS
	}
	if base.F64_gt(eS, float64(0)) != 0 {
		goto c
	}
	eT = *(*float64)(unsafe.Add(a, uint32(l1)+72))
	if base.F64_lt(eT, float64(0)) != 0 {
		goto aT
	}
	if base.F64_gt(eT, float64(0)) != 0 {
		goto c
	}
	s = af
	r = 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = r
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(k)&9223372036854775807) {
		goto D
	}
	cJ = 0
	if base.B2i32(base.F64_gt(k, float64(0)) == cJ)|base.B2i32(s == cJ) != 0 {
		t = r
		goto i
	}
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = aW
	ag = 0
	ah = c + 192
	f6 = m.G0
	D = f6 - 16
	m.G0 = D
	if base.B2i32(base.F64_ge(k, float64(-2.147483648e+09)) == ag)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(k)&9223372036854775807))|(base.B2i32(base.F64_le(k, float64(2.147483647e+09)) == ag)|base.F64_ne(k, base.F64_trunc(k))) == ag {
		goto aU
	}
	gb = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if gb&1 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	gc = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if gc == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	gd = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(gd)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
o:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ah
	m.StepsLeft = b - 1
	Fn10886(m, k, D+4)
	a = m.M
	b = m.StepsLeft
	ge = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gg = 0
	*(*uint8)(unsafe.Add(a, uint32(ge+gf))) = uint8(gg)
aV:
	m.G0 = D + 16
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 8436308
	m.StepsLeft = b - 1
	Fn11038(m, l0, 737, c+176, 1)
	a = m.M
	b = m.StepsLeft
	e = ag
	goto a
c:
	s = af
	r = 1
	goto d
aL:
	s = 1
	r = y
	goto d
aM:
	s = 1
	r = y
	goto d
aN:
	s = 1
	r = y
	goto d
aO:
	s = 1
	r = y
	goto d
aP:
	s = 1
	r = y
	goto d
aQ:
	s = 1
	r = y
	goto d
aR:
	s = 1
	r = y
	goto d
aS:
	s = 1
	r = y
	goto d
aT:
	s = 1
	r = y
	goto d
aU:
	cK = c + 223
	br = base.I32_trunc_sat_f64_s(k)
	if 0 <= br {
		goto aW
	}
	f7 = 45
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(f7)
	ai = 0 - br
	bs = c + 193
aX:
	cL = cK - bs
	if cL <= 9 {
		goto aY
	}
aZ:
	m.StepsLeft = b - 1
	f9 = Fn622(m, bs, ai)
	a = m.M
	b = m.StepsLeft
	cO = f9
a0:
	ga = 0
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(ga)
	goto aV
aW:
	ai = br
	bs = ah
	goto aX
aY:
	cM = 1
	cN = int32(uint32((32-base.I32_clz(ai|cM))*1233) >> 12)
	f8 = *(*int32)(unsafe.Add(a, uint32(cN<<2)+uint32(_consts[35])))
	if cL < cN-base.B2i32(uint32(ai) < uint32(f8))+cM {
		cO = cK
		goto a0
	}
	goto aZ
E:
	cQ = c + 223
	bt = base.I32_trunc_sat_f64_s(k)
	if 0 <= bt {
		goto a1
	}
	gi = 45
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(gi)
	al = 0 - bt
	bu = c + 193
a2:
	cR = cQ - bu
	if cR <= 9 {
		goto a3
	}
a4:
	m.StepsLeft = b - 1
	gk = Fn622(m, bu, al)
	a = m.M
	b = m.StepsLeft
	cU = gk
a5:
	gl = 0
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(gl)
	goto F
a1:
	al = bt
	bu = ak
	goto a2
a3:
	cS = 1
	cT = int32(uint32((32-base.I32_clz(al|cS))*1233) >> 12)
	gj = *(*int32)(unsafe.Add(a, uint32(cT<<2)+uint32(_consts[35])))
	if cR < cT-base.B2i32(uint32(al) < uint32(gj))+cS {
		cU = cQ
		goto a5
	}
	goto a4
G:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = aY
	am = 0
	an = c + 192
	gt = m.G0
	F = gt - 16
	m.G0 = F
	if base.B2i32(base.F64_ge(j, float64(-2.147483648e+09)) == am)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(j)&9223372036854775807))|(base.B2i32(base.F64_le(j, float64(2.147483647e+09)) == am)|base.F64_ne(j, base.F64_trunc(j))) == am {
		goto a6
	}
	gy = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if gy&1 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	gz = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if gz == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	gA = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(gA)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
p:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = an
	m.StepsLeft = b - 1
	Fn10886(m, j, F+4)
	a = m.M
	b = m.StepsLeft
	gB = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gD = 0
	*(*uint8)(unsafe.Add(a, uint32(gB+gC))) = uint8(gD)
a7:
	m.G0 = F + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8443357
	m.StepsLeft = b - 1
	Fn11038(m, l0, 738, c+16, 1)
	a = m.M
	b = m.StepsLeft
	e = am
	goto a
a6:
	cV = c + 223
	bv = base.I32_trunc_sat_f64_s(j)
	if 0 <= bv {
		goto a8
	}
	gu = 45
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(gu)
	ao = 0 - bv
	bw = c + 193
a9:
	cW = cV - bw
	if cW <= 9 {
		goto ba
	}
bb:
	m.StepsLeft = b - 1
	gw = Fn622(m, bw, ao)
	a = m.M
	b = m.StepsLeft
	cZ = gw
bc:
	gx = 0
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(gx)
	goto a7
a8:
	ao = bv
	bw = an
	goto a9
ba:
	cX = 1
	cY = int32(uint32((32-base.I32_clz(ao|cX))*1233) >> 12)
	gv = *(*int32)(unsafe.Add(a, uint32(cY<<2)+uint32(_consts[35])))
	if cW < cY-base.B2i32(uint32(ao) < uint32(gv))+cX {
		cZ = cV
		goto bc
	}
	goto bb
H:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = aZ
	ap = 0
	aq = c + 192
	gE = m.G0
	G = gE - 16
	m.G0 = G
	if base.B2i32(base.F64_ge(j, float64(-2.147483648e+09)) == ap)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(j)&9223372036854775807))|(base.B2i32(base.F64_le(j, float64(2.147483647e+09)) == ap)|base.F64_ne(j, base.F64_trunc(j))) == ap {
		goto bd
	}
	gJ = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if gJ&1 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	gK = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if gK == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	gL = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(gL)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
q:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aq
	m.StepsLeft = b - 1
	Fn10886(m, j, G+4)
	a = m.M
	b = m.StepsLeft
	gM = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gO = 0
	*(*uint8)(unsafe.Add(a, uint32(gM+gN))) = uint8(gO)
be:
	m.G0 = G + 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8443357
	m.StepsLeft = b - 1
	Fn11038(m, l0, 737, c+32, 1)
	a = m.M
	b = m.StepsLeft
	e = ap
	goto a
bd:
	c0 = c + 223
	bx = base.I32_trunc_sat_f64_s(j)
	if 0 <= bx {
		goto bf
	}
	gF = 45
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(gF)
	ar = 0 - bx
	by = c + 193
bg:
	c1 = c0 - by
	if c1 <= 9 {
		goto bh
	}
bi:
	m.StepsLeft = b - 1
	gH = Fn622(m, by, ar)
	a = m.M
	b = m.StepsLeft
	c4 = gH
bj:
	gI = 0
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(gI)
	goto be
bf:
	ar = bx
	by = aq
	goto bg
bh:
	c2 = 1
	c3 = int32(uint32((32-base.I32_clz(ar|c2))*1233) >> 12)
	gG = *(*int32)(unsafe.Add(a, uint32(c3<<2)+uint32(_consts[35])))
	if c1 < c3-base.B2i32(uint32(ar) < uint32(gG))+c2 {
		c4 = c0
		goto bj
	}
	goto bi
I:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = a0
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = a0
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = a0
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = a0
	as = 0
	at = c + 192
	gP = m.G0
	H = gP - 16
	m.G0 = H
	if base.B2i32(base.F64_ge(i, float64(-2.147483648e+09)) == as)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(i)&9223372036854775807))|(base.B2i32(base.F64_le(i, float64(2.147483647e+09)) == as)|base.F64_ne(i, base.F64_trunc(i))) == as {
		goto bk
	}
	gU = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if gU&1 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	gV = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if gV == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	gW = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(gW)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
r:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = at
	m.StepsLeft = b - 1
	Fn10886(m, i, H+4)
	a = m.M
	b = m.StepsLeft
	gX = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gZ = 0
	*(*uint8)(unsafe.Add(a, uint32(gX+gY))) = uint8(gZ)
bl:
	m.G0 = H + 16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8442439
	m.StepsLeft = b - 1
	Fn11038(m, l0, 738, c+48, 1)
	a = m.M
	b = m.StepsLeft
	e = as
	goto a
bk:
	c5 = c + 223
	bz = base.I32_trunc_sat_f64_s(i)
	if 0 <= bz {
		goto bm
	}
	gQ = 45
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(gQ)
	au = 0 - bz
	bA = c + 193
bn:
	c6 = c5 - bA
	if c6 <= 9 {
		goto bo
	}
bp:
	m.StepsLeft = b - 1
	gS = Fn622(m, bA, au)
	a = m.M
	b = m.StepsLeft
	c9 = gS
bq:
	gT = 0
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(gT)
	goto bl
bm:
	au = bz
	bA = at
	goto bn
bo:
	c7 = 1
	c8 = int32(uint32((32-base.I32_clz(au|c7))*1233) >> 12)
	gR = *(*int32)(unsafe.Add(a, uint32(c8<<2)+uint32(_consts[35])))
	if c6 < c8-base.B2i32(uint32(au) < uint32(gR))+c7 {
		c9 = c5
		goto bq
	}
	goto bp
J:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = a1
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = a1
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = a1
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = a1
	av = c + 192
	bB = 0
	g0 = m.G0
	I = g0 - 16
	m.G0 = I
	if base.B2i32(base.F64_ge(i, float64(-2.147483648e+09)) == bB)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(i)&9223372036854775807))|(base.B2i32(base.F64_le(i, float64(2.147483647e+09)) == bB)|base.F64_ne(i, base.F64_trunc(i))) == bB {
		goto br
	}
	g5 = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if g5&1 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	g6 = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if g6 == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	g7 = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(g7)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
s:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = av
	m.StepsLeft = b - 1
	Fn10886(m, i, I+4)
	a = m.M
	b = m.StepsLeft
	g8 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ha = 0
	*(*uint8)(unsafe.Add(a, uint32(g8+g9))) = uint8(ha)
bs:
	m.G0 = I + 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8442439
	m.StepsLeft = b - 1
	Fn11038(m, l0, 737, c - -64, 1)
	a = m.M
	b = m.StepsLeft
	e = l
	goto a
br:
	da = c + 223
	bC = base.I32_trunc_sat_f64_s(i)
	if 0 <= bC {
		goto bt
	}
	g1 = 45
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(g1)
	aw = 0 - bC
	bD = c + 193
bu:
	db = da - bD
	if db <= 9 {
		goto bv
	}
bw:
	m.StepsLeft = b - 1
	g3 = Fn622(m, bD, aw)
	a = m.M
	b = m.StepsLeft
	de = g3
bx:
	g4 = 0
	*(*uint8)(unsafe.Add(a, uint32(de))) = uint8(g4)
	goto bs
bt:
	aw = bC
	bD = av
	goto bu
bv:
	dc = 1
	dd = int32(uint32((32-base.I32_clz(aw|dc))*1233) >> 12)
	g2 = *(*int32)(unsafe.Add(a, uint32(dd<<2)+uint32(_consts[35])))
	if db < dd-base.B2i32(uint32(aw) < uint32(g2))+dc {
		de = da
		goto bx
	}
	goto bw
K:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = a2
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = a2
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = a2
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = a2
	ax = c + 192
	bE = 0
	hb = m.G0
	J = hb - 16
	m.G0 = J
	if base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == bE)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(h)&9223372036854775807))|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == bE)|base.F64_ne(h, base.F64_trunc(h))) == bE {
		goto by
	}
	hg = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if hg&1 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	hh = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if hh == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	hi = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(hi)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
t:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ax
	m.StepsLeft = b - 1
	Fn10886(m, h, J+4)
	a = m.M
	b = m.StepsLeft
	hj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hl = 0
	*(*uint8)(unsafe.Add(a, uint32(hj+hk))) = uint8(hl)
bz:
	m.G0 = J + 16
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8431063
	m.StepsLeft = b - 1
	Fn11038(m, l0, 738, c+80, 1)
	a = m.M
	b = m.StepsLeft
	e = l
	goto a
by:
	df = c + 223
	bF = base.I32_trunc_sat_f64_s(h)
	if 0 <= bF {
		goto bA
	}
	hc = 45
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(hc)
	ay = 0 - bF
	bG = c + 193
bB:
	dg = df - bG
	if dg <= 9 {
		goto bC
	}
bD:
	m.StepsLeft = b - 1
	he = Fn622(m, bG, ay)
	a = m.M
	b = m.StepsLeft
	dj = he
bE:
	hf = 0
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(hf)
	goto bz
bA:
	ay = bF
	bG = ax
	goto bB
bC:
	dh = 1
	di = int32(uint32((32-base.I32_clz(ay|dh))*1233) >> 12)
	hd = *(*int32)(unsafe.Add(a, uint32(di<<2)+uint32(_consts[35])))
	if dg < di-base.B2i32(uint32(ay) < uint32(hd))+dh {
		dj = df
		goto bE
	}
	goto bD
L:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = a3
	az = c + 192
	bH = 0
	hm = m.G0
	K = hm - 16
	m.G0 = K
	if base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == bH)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(h)&9223372036854775807))|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == bH)|base.F64_ne(h, base.F64_trunc(h))) == bH {
		goto bF
	}
	hr = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if hr&1 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	hs = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if hs == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	ht = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(ht)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
u:
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = az
	m.StepsLeft = b - 1
	Fn10886(m, h, K+4)
	a = m.M
	b = m.StepsLeft
	hu = *(*int32)(unsafe.Add(a, uint32(K)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hw = 0
	*(*uint8)(unsafe.Add(a, uint32(hu+hv))) = uint8(hw)
bG:
	m.G0 = K + 16
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8431063
	m.StepsLeft = b - 1
	Fn11038(m, l0, 737, c+96, 1)
	a = m.M
	b = m.StepsLeft
	e = l
	goto a
bF:
	dl = c + 223
	bI = base.I32_trunc_sat_f64_s(h)
	if 0 <= bI {
		goto bH
	}
	hn = 45
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(hn)
	aA = 0 - bI
	bJ = c + 193
bI:
	dm = dl - bJ
	if dm <= 9 {
		goto bJ
	}
bK:
	m.StepsLeft = b - 1
	hp = Fn622(m, bJ, aA)
	a = m.M
	b = m.StepsLeft
	dp = hp
bL:
	hq = 0
	*(*uint8)(unsafe.Add(a, uint32(dp))) = uint8(hq)
	goto bG
bH:
	aA = bI
	bJ = az
	goto bI
bJ:
	dn = 1
	do = int32(uint32((32-base.I32_clz(aA|dn))*1233) >> 12)
	ho = *(*int32)(unsafe.Add(a, uint32(do<<2)+uint32(_consts[35])))
	if dm < do-base.B2i32(uint32(aA) < uint32(ho))+dn {
		dp = dl
		goto bL
	}
	goto bK
M:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = a4
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = a4
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = a4
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = a4
	aB = c + 192
	bK = 0
	hx = m.G0
	L = hx - 16
	m.G0 = L
	if base.B2i32(base.F64_ge(g, float64(-2.147483648e+09)) == bK)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(g)&9223372036854775807))|(base.B2i32(base.F64_le(g, float64(2.147483647e+09)) == bK)|base.F64_ne(g, base.F64_trunc(g))) == bK {
		goto bM
	}
	hC = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if hC&1 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	hD = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if hD == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	hE = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(hE)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
v:
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aB
	m.StepsLeft = b - 1
	Fn10886(m, g, L+4)
	a = m.M
	b = m.StepsLeft
	hF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	hG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hH = 0
	*(*uint8)(unsafe.Add(a, uint32(hF+hG))) = uint8(hH)
bN:
	m.G0 = L + 16
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 8435058
	m.StepsLeft = b - 1
	Fn11038(m, l0, 738, c+112, 1)
	a = m.M
	b = m.StepsLeft
	e = l
	goto a
bM:
	dq = c + 223
	bL = base.I32_trunc_sat_f64_s(g)
	if 0 <= bL {
		goto bO
	}
	hy = 45
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(hy)
	aC = 0 - bL
	bM = c + 193
bP:
	dr = dq - bM
	if dr <= 9 {
		goto bQ
	}
bR:
	m.StepsLeft = b - 1
	hA = Fn622(m, bM, aC)
	a = m.M
	b = m.StepsLeft
	du = hA
bS:
	hB = 0
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(hB)
	goto bN
bO:
	aC = bL
	bM = aB
	goto bP
bQ:
	ds = 1
	dt = int32(uint32((32-base.I32_clz(aC|ds))*1233) >> 12)
	hz = *(*int32)(unsafe.Add(a, uint32(dt<<2)+uint32(_consts[35])))
	if dr < dt-base.B2i32(uint32(aC) < uint32(hz))+ds {
		du = dq
		goto bS
	}
	goto bR
N:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = a5
	aD = c + 192
	bN = 0
	hI = m.G0
	N = hI - 16
	m.G0 = N
	if base.B2i32(base.F64_ge(g, float64(-2.147483648e+09)) == bN)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(g)&9223372036854775807))|(base.B2i32(base.F64_le(g, float64(2.147483647e+09)) == bN)|base.F64_ne(g, base.F64_trunc(g))) == bN {
		goto bT
	}
	hN = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if hN&1 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	hO = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if hO == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	hP = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(hP)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
w:
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aD
	m.StepsLeft = b - 1
	Fn10886(m, g, N+4)
	a = m.M
	b = m.StepsLeft
	hQ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hS = 0
	*(*uint8)(unsafe.Add(a, uint32(hQ+hR))) = uint8(hS)
bU:
	m.G0 = N + 16
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 8435058
	m.StepsLeft = b - 1
	Fn11038(m, l0, 737, c+128, 1)
	a = m.M
	b = m.StepsLeft
	e = l
	goto a
bT:
	dw = c + 223
	bO = base.I32_trunc_sat_f64_s(g)
	if 0 <= bO {
		goto bV
	}
	hJ = 45
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(hJ)
	aE = 0 - bO
	bP = c + 193
bW:
	dx = dw - bP
	if dx <= 9 {
		goto bX
	}
bY:
	m.StepsLeft = b - 1
	hL = Fn622(m, bP, aE)
	a = m.M
	b = m.StepsLeft
	dA = hL
bZ:
	hM = 0
	*(*uint8)(unsafe.Add(a, uint32(dA))) = uint8(hM)
	goto bU
bV:
	aE = bO
	bP = aD
	goto bW
bX:
	dy = 1
	dz = int32(uint32((32-base.I32_clz(aE|dy))*1233) >> 12)
	hK = *(*int32)(unsafe.Add(a, uint32(dz<<2)+uint32(_consts[35])))
	if dx < dz-base.B2i32(uint32(aE) < uint32(hK))+dy {
		dA = dw
		goto bZ
	}
	goto bY
O:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = a6
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = a6
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = a6
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = a6
	aF = c + 192
	bQ = 0
	hT = m.G0
	O = hT - 16
	m.G0 = O
	if base.B2i32(base.F64_ge(f, float64(-2.147483648e+09)) == bQ)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(f)&9223372036854775807))|(base.B2i32(base.F64_le(f, float64(2.147483647e+09)) == bQ)|base.F64_ne(f, base.F64_trunc(f))) == bQ {
		goto b0
	}
	hY = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if hY&1 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	hZ = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if hZ == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	h0 = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(h0)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
x:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aF
	m.StepsLeft = b - 1
	Fn10886(m, f, O+4)
	a = m.M
	b = m.StepsLeft
	h1 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h3 = 0
	*(*uint8)(unsafe.Add(a, uint32(h1+h2))) = uint8(h3)
b1:
	m.G0 = O + 16
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8444921
	m.StepsLeft = b - 1
	Fn11038(m, l0, 738, c+144, 1)
	a = m.M
	b = m.StepsLeft
	e = l
	goto a
b0:
	dB = c + 223
	bR = base.I32_trunc_sat_f64_s(f)
	if 0 <= bR {
		goto b2
	}
	hU = 45
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(hU)
	aG = 0 - bR
	bS = c + 193
b3:
	dC = dB - bS
	if dC <= 9 {
		goto b4
	}
b5:
	m.StepsLeft = b - 1
	hW = Fn622(m, bS, aG)
	a = m.M
	b = m.StepsLeft
	dF = hW
b6:
	hX = 0
	*(*uint8)(unsafe.Add(a, uint32(dF))) = uint8(hX)
	goto b1
b2:
	aG = bR
	bS = aF
	goto b3
b4:
	dD = 1
	dE = int32(uint32((32-base.I32_clz(aG|dD))*1233) >> 12)
	hV = *(*int32)(unsafe.Add(a, uint32(dE<<2)+uint32(_consts[35])))
	if dC < dE-base.B2i32(uint32(aG) < uint32(hV))+dD {
		dF = dB
		goto b6
	}
	goto b5
P:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = a7
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = a7
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = a7
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = a7
	aH = c + 192
	bT = 0
	h4 = m.G0
	P = h4 - 16
	m.G0 = P
	if base.B2i32(base.F64_ge(f, float64(-2.147483648e+09)) == bT)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(f)&9223372036854775807))|(base.B2i32(base.F64_le(f, float64(2.147483647e+09)) == bT)|base.F64_ne(f, base.F64_trunc(f))) == bT {
		goto b7
	}
	h9 = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if h9&1 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	ia = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if ia == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	ib = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(ib)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
y:
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aH
	m.StepsLeft = b - 1
	Fn10886(m, f, P+4)
	a = m.M
	b = m.StepsLeft
	ic = *(*int32)(unsafe.Add(a, uint32(P)+12))
	id = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ie = 0
	*(*uint8)(unsafe.Add(a, uint32(ic+id))) = uint8(ie)
b8:
	m.G0 = P + 16
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 8444921
	m.StepsLeft = b - 1
	Fn11038(m, l0, 737, c+160, 1)
	a = m.M
	b = m.StepsLeft
	e = l
	goto a
b7:
	dH = c + 223
	bU = base.I32_trunc_sat_f64_s(f)
	if 0 <= bU {
		goto b9
	}
	h5 = 45
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(h5)
	aI = 0 - bU
	bV = c + 193
ca:
	dI = dH - bV
	if dI <= 9 {
		goto cb
	}
cc:
	m.StepsLeft = b - 1
	h7 = Fn622(m, bV, aI)
	a = m.M
	b = m.StepsLeft
	dL = h7
cd:
	h8 = 0
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(h8)
	goto b8
b9:
	aI = bU
	bV = aH
	goto ca
cb:
	dJ = 1
	dK = int32(uint32((32-base.I32_clz(aI|dJ))*1233) >> 12)
	h6 = *(*int32)(unsafe.Add(a, uint32(dK<<2)+uint32(_consts[35])))
	if dI < dK-base.B2i32(uint32(aI) < uint32(h6))+dJ {
		dL = dH
		goto cd
	}
	goto cc
Q:
	ig = *(*int32)(unsafe.Add(a, uint32(u)))
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = a8
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = a8
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = a8
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = a8
	m.StepsLeft = b - 1
	ih = Fn1788(m, aJ+-32, Q, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ih
	*(*int32)(unsafe.Add(a, uint32(n))) = dM
	m.StepsLeft = b - 1
	Fn1069(m, ig, 738, n)
	a = m.M
	b = m.StepsLeft
	aK = 0
	goto e
R:
	ii = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 < ii {
		goto T
	}
	goto S
U:
	im = *(*int32)(unsafe.Add(a, uint32(u)))
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(o)+56)) = ba
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = ba
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = ba
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = ba
	m.StepsLeft = b - 1
	in = Fn1788(m, aL+-32, X, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = in
	*(*int32)(unsafe.Add(a, uint32(o))) = dP
	m.StepsLeft = b - 1
	Fn1069(m, im, 738, o)
	a = m.M
	b = m.StepsLeft
	aM = 0
	goto f
V:
	io = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 < io {
		goto X
	}
	goto W
Y:
	is = *(*int32)(unsafe.Add(a, uint32(u)))
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(p)+56)) = bc
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = bc
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = bc
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = bc
	m.StepsLeft = b - 1
	it = Fn1788(m, aN+-32, Y, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = it
	*(*int32)(unsafe.Add(a, uint32(p))) = dS
	m.StepsLeft = b - 1
	Fn1069(m, is, 738, p)
	a = m.M
	b = m.StepsLeft
	aO = 0
	goto g
Z:
	iu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 < iu {
		goto ab
	}
	goto aa
ac:
	iy = *(*int32)(unsafe.Add(a, uint32(u)))
	be = 0
	*(*int64)(unsafe.Add(a, uint32(q)+56)) = be
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = be
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = be
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = be
	m.StepsLeft = b - 1
	iz = Fn1788(m, aP+-32, Z, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = iz
	*(*int32)(unsafe.Add(a, uint32(q))) = dV
	m.StepsLeft = b - 1
	Fn1069(m, iy, 738, q)
	a = m.M
	b = m.StepsLeft
	aQ = 0
	goto h
ad:
	iA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 < iA {
		goto af
	}
	goto ae
ag:
	iF = *(*int32)(unsafe.Add(a, uint32(u)))
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = bg
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = bg
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bg
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bg
	m.StepsLeft = b - 1
	iG = Fn1788(m, v+16, eZ, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = iG
	*(*int32)(unsafe.Add(a, uint32(v))) = 8436308
	m.StepsLeft = b - 1
	Fn1069(m, iF, 738, v)
	a = m.M
	b = m.StepsLeft
	goto ah
ai:
	iI = *(*int32)(unsafe.Add(a, uint32(u)))
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = bh
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = bh
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bh
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bh
	m.StepsLeft = b - 1
	iJ = Fn1788(m, w+16, e0, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = iJ
	*(*int32)(unsafe.Add(a, uint32(w))) = 8443357
	m.StepsLeft = b - 1
	Fn1069(m, iI, 738, w)
	a = m.M
	b = m.StepsLeft
	goto aj
ak:
	iL = *(*int32)(unsafe.Add(a, uint32(u)))
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = bi
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = bi
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bi
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = bi
	m.StepsLeft = b - 1
	iM = Fn1788(m, x+16, e1, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = iM
	*(*int32)(unsafe.Add(a, uint32(x))) = 8442439
	m.StepsLeft = b - 1
	Fn1069(m, iL, 738, x)
	a = m.M
	b = m.StepsLeft
	goto al
z:
	m.G0 = d + 160
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	if iY != 0 {
		e = 1
		goto a
	}
	eQ = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 739, eQ, 1)
	a = m.M
	b = m.StepsLeft
	e = eQ
	goto a
b:
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cI
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = cI
	*(*int64)(unsafe.Add(a, uint32(A))) = cI
	goto z
am:
	b9 = base.I64_trunc_sat_f64_s(B)
	e2 = 63
	e3 = b9 >> (uint(e2) % 64)
	e4 = b9 ^ e3 - e3
	d9 = base.I32_wrap_i64(int64(uint64(e4) >> 32))
	ea = af
	eb = base.I32_wrap_i64(e4)
	ec = base.I32_wrap_i64(int64(uint64(b9) >> (uint(e2) % 64)))
	goto ap
an:
	d6 = 1073741824
	if bY == d6 {
		goto b
	}
	d7 = bY
	d8 = d6
	goto ao
aq:
	cd = 0 - cc
	b0 = 0
	goto l
ar:
	cf = base.I64_trunc_sat_f64_s(C)
	fc = 63
	fd = cf >> (uint(fc) % 64)
	fe = cf ^ fd - fd
	en = base.I32_wrap_i64(int64(uint64(fe) >> 32))
	eo = 0
	ep = base.I32_wrap_i64(fe)
	eq = base.I32_wrap_i64(int64(uint64(cf) >> (uint(fc) % 64)))
	goto au
as:
	ek = 1207959552
	if b2 == ek {
		goto b
	}
	el = b2
	em = ek
	goto at
av:
	cj = 0 - ci
	b4 = 0
	goto n
aw:
	co = 0
	goto ax
ay:
	fA = fy
	goto az
aA:
	ct = fy
	goto aB
aC:
	cx = fH
	goto aD
aE:
	cC = cB
	goto aF
aG:
	b5 = eC + 1000
	goto aH
aI:
	eD = base.B2i32(b5 != 0)
	goto aJ
ce:
	eJ = d + 80
	eK = d + 136
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aV = eM + eL
	if base.B2i32(eL < 0) == base.B2i32(aV < eM) {
		goto cf
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	fU = *(*int64)(unsafe.Add(a, uint32(eF)))
	fV = *(*int64)(unsafe.Add(a, uint32(eE)))
	ad = fV + fU
	b6 = base.B2i32(fU < 0) ^ base.B2i32(ad < fV)
	if 1000000000 <= aU {
		goto cg
	}
	if b6 != 0 {
		goto A
	}
	eI = aU
	fY = ad
ch:
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = eI
	*(*int64)(unsafe.Add(a, uint32(aT))) = fY
	goto ce
cg:
	cF = ad + 1
	iU = base.B2i32(cF < ad)
	if b6|iU != 0 {
		goto A
	}
	if cF < ad {
		goto ci
	}
	fW = cF
cj:
	if b6 != 0 {
		goto ck
	}
	fX = fW
cl:
	eI = aU - 1000000000
	fY = fX
	goto ch
ci:
	fW = 0
	goto cj
ck:
	fX = 1
	goto cl
cm:
	cH = *(*int64)(unsafe.Add(a, uint32(d)+80))
	if 9007199254740991 < cH {
		goto b
	}
	iW = *(*int32)(unsafe.Add(a, uint32(d)+88))
	f4 = -9007199254740992
	if cH == f4 {
		goto cn
	}
	eO = base.B2i32(f4 < cH)
co:
	if eO == 0 {
		goto b
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(A))) = i6
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(A)+17)) = eP
	iX = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(iX)
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = eP
	goto z
B:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	fZ = *(*int64)(unsafe.Add(a, uint32(eK)))
	f0 = *(*int64)(unsafe.Add(a, uint32(aT)))
	ae = f0 + fZ
	b7 = base.B2i32(fZ < 0) ^ base.B2i32(ae < f0)
	if 1000000000 <= aV {
		goto cp
	}
	if b7 != 0 {
		goto B
	}
	eN = aV
	f3 = ae
cq:
	*(*int32)(unsafe.Add(a, uint32(eJ)+8)) = eN
	*(*int64)(unsafe.Add(a, uint32(eJ))) = f3
	goto cm
cp:
	cG = ae + 1
	iV = base.B2i32(cG < ae)
	if b7|iV != 0 {
		goto B
	}
	if cG < ae {
		goto cr
	}
	f1 = cG
cs:
	if b7 != 0 {
		goto ct
	}
	f2 = f1
cu:
	eN = aV - 1000000000
	f3 = f2
	goto cq
cr:
	f1 = 0
	goto cs
ct:
	f2 = 1
	goto cu
cn:
	eO = base.B2i32(iW != 0)
	goto co
}
func Fn7842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, dj, b, aM, dk, af, aN, dl, I, bC, aO, dm, ag, aP, bD, bE int32
	var bF, dn, do, bG, dp, dq, dr, ds, dt, du, dv, dw, ah, aQ, dx, J int32
	var bH, aR, dy, ai, aS, bI, bJ, bK, dz, dA, bL, dB, dC, dD, dE, dF int32
	var dG, dH, dI, aj, aT, dJ, K, bM, aU, dK, ak, aV, bN, bO, bP, dL int32
	var dM, bQ, dN, dO, dP, dQ, dR, dS, dT, dU, al, aW, dV, L, bR, aX int32
	var dW, am, aY, bS, bT, bU, dX, dY, bV, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, an, aZ, d7, N, bW, a0, d8, ao, a1, bX, bY, bZ, d9, ea, b0 int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ap, a2, ej, O, b1, a3, ek, aq int32
	var a4, b2, b3, b4, el, em, b5, en, eo, ep, eq, er, es, et, eu, ar int32
	var a5, ev, P, b6, a6, ew, as, a7, b7, b8, b9, ex, ey, ca, ez, eA int32
	var eB, eC, eD, eE, eF, eG, at, a8, eH, Q, cb, a9, eI, au, ba, cc int32
	var cd, ce, eJ, eK, cf, eL, eM, eN, eO, eP, eQ, eR, eS, av, bb, eT int32
	var R, cg, bc, eU, aw, bd, ch, ci, cj, eV, eW, ck, eX, eY, eZ, e0 int32
	var e1, e2, e3, e4, q, cl, e5, ax, be, e6, S, cm, bf, e7, ay, bg int32
	var cn, co, cp, e8, e9, cq, fa, fb, fc, fd, fe, ff, fg, bh, fh, fi int32
	var cr, cs, ct, cu, fj, fk, fl, fm, cv, fn, C, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, bi, fo, fp, fq, fr, r int32
	var d, cF, fs, s, bj, cG, D, cH, ft, t, bk, cI, E, cJ, fu, u float64
	var bl, cK, F, cL, fv, v, bm, cM, G, cN, fw, w, bn, cO, H, cP float64
	var fx, x, bo, cQ, T, cR, fy, y, bp, cS, U, cT, fz, z, bq, cU float64
	var V, cV, fA, A, br, cW, az, cX, fB, B, bs, cY, fC, f, e, g float64
	var h, i, j, k, l, n, o, bt, bu, bv, bw, bx, by, bz, bA, bB float64
	var aA, cZ float64
	var fD, W, aB, X, aC, Y, aD, Z, aE, aa, aF, ab, aG, ac, aH, ad int64
	var aI, ae, aJ, fE, aK, aL, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int64
	var da, db, dc, dd, de, df, dg, dh, di int64
	p = 0
	d = float64(0)
	dj = m.G0
	b = dj - 272
	m.G0 = b
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fD != -506806140923 {
		goto x
	}
	aM = l2 + 16
	if l1 == 0 {
		f = d
		e = d
		g = d
		h = d
		i = d
		j = d
		k = d
		l = d
		n = d
		o = d
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(aM)))
	if W&-4294967296 == -523986010112 {
		D = d
		goto c
	}
	if uint64(W) <= 18446743536838639615 {
		goto y
	}
	m.StepsLeft = c - 1
	dk = Fn1672(m, l0, aM, b+240)
	a = m.M
	c = m.StepsLeft
	if dk == 0 {
		goto z
	}
	fs = *(*float64)(unsafe.Add(a, uint32(b)+240))
	s = fs
A:
	bj = float64(0)
	if base.F64_eq(s, bj) != 0 {
		goto B
	}
	cG = base.F64_add(base.F64_trunc(s), bj)
C:
	if base.B2i32(uint64(base.I64_reinterpret_f64(s)&9223372036854775807) <= 9218868437227405311)&base.F64_eq(cG, s) != 0 {
		D = s
		goto c
	}
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	af = b + 152
	aN = 0
	dl = m.G0
	I = dl - 16
	m.G0 = I
	if base.B2i32(base.F64_ge(s, float64(-2.147483648e+09)) == aN)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(s)&9223372036854775807))|(base.B2i32(base.F64_le(s, float64(2.147483647e+09)) == aN)|base.F64_ne(s, base.F64_trunc(s))) == aN {
		goto D
	}
	dq = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if dq&1 != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	dr = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if dr == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	ds = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(ds)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = af
	m.StepsLeft = c - 1
	Fn10886(m, s, I+4)
	a = m.M
	c = m.StepsLeft
	dt = *(*int32)(unsafe.Add(a, uint32(I)+12))
	du = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(dt+du))) = uint8(dv)
E:
	m.G0 = I + 16
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 8436308
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af
	m.StepsLeft = c - 1
	Fn11038(m, l0, 741, b+128, 1)
	a = m.M
	c = m.StepsLeft
z:
	r = p
a:
	m.G0 = b + 272
	m.StepsLeft = c
	return r
x:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8472893
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b+144, 1)
	a = m.M
	c = m.StepsLeft
	r = p
	goto a
b:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+152)) = f
	m.StepsLeft = c - 1
	fh = Fn7827(m, l0, b+152)
	a = m.M
	c = m.StepsLeft
	if fh == 0 {
		r = p
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cr = b + 260
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	cs = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fi
	ct = b + 268
	cu = *(*int32)(unsafe.Add(a, uint32(aM+l1<<3)))
	fj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cu != fj {
		goto F
	}
G:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cv
	fn = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+248)) = uint8(fn)
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 0
	m.StepsLeft = c - 1
	C = Fn6851(m, l0, 25536272, ct, b+240)
	a = m.M
	c = m.StepsLeft
	if C == cv {
		goto e
	}
	cw = 0
	bt = base.F64_add(f, float64(0))
	c0 = base.I64_reinterpret_f64(bt)
	if base.B2i32(base.F64_ge(f, float64(-2.147483648e+09)) == cw)|base.B2i32(9218868437227405311 < uint64(c0&9223372036854775807))|(base.B2i32(base.F64_le(f, float64(2.147483647e+09)) == cw)|base.F64_ne(f, base.F64_trunc(bt))) != 0 {
		goto H
	}
	c1 = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(bt)) | -541165879296
I:
	*(*int64)(unsafe.Add(a, uint32(C+16))) = c1
	cx = 0
	bu = base.F64_add(g, float64(0))
	c2 = base.I64_reinterpret_f64(bu)
	if base.B2i32(base.F64_ge(g, float64(-2.147483648e+09)) == cx)|base.B2i32(9218868437227405311 < uint64(c2&9223372036854775807))|(base.B2i32(base.F64_le(g, float64(2.147483647e+09)) == cx)|base.F64_ne(g, base.F64_trunc(bu))) != 0 {
		goto J
	}
	c3 = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(bu)) | -541165879296
K:
	*(*int64)(unsafe.Add(a, uint32(C+24))) = c3
	cy = 0
	bv = base.F64_add(h, float64(0))
	c4 = base.I64_reinterpret_f64(bv)
	if base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == cy)|base.B2i32(9218868437227405311 < uint64(c4&9223372036854775807))|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == cy)|base.F64_ne(h, base.F64_trunc(bv))) != 0 {
		goto L
	}
	c5 = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(bv)) | -541165879296
M:
	*(*int64)(unsafe.Add(a, uint32(C+32))) = c5
	cz = 0
	bw = base.F64_add(i, float64(0))
	c6 = base.I64_reinterpret_f64(bw)
	if base.B2i32(base.F64_ge(i, float64(-2.147483648e+09)) == cz)|base.B2i32(9218868437227405311 < uint64(c6&9223372036854775807))|(base.B2i32(base.F64_le(i, float64(2.147483647e+09)) == cz)|base.F64_ne(i, base.F64_trunc(bw))) != 0 {
		goto N
	}
	c7 = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(bw)) | -541165879296
O:
	*(*int64)(unsafe.Add(a, uint32(C+40))) = c7
	cA = 0
	bx = base.F64_add(j, float64(0))
	c8 = base.I64_reinterpret_f64(bx)
	if base.B2i32(base.F64_ge(j, float64(-2.147483648e+09)) == cA)|base.B2i32(9218868437227405311 < uint64(c8&9223372036854775807))|(base.B2i32(base.F64_le(j, float64(2.147483647e+09)) == cA)|base.F64_ne(j, base.F64_trunc(bx))) != 0 {
		goto P
	}
	c9 = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(bx)) | -541165879296
Q:
	*(*int64)(unsafe.Add(a, uint32(C+48))) = c9
	cB = 0
	by = base.F64_add(k, float64(0))
	da = base.I64_reinterpret_f64(by)
	if base.B2i32(base.F64_ge(k, float64(-2.147483648e+09)) == cB)|base.B2i32(9218868437227405311 < uint64(da&9223372036854775807))|(base.B2i32(base.F64_le(k, float64(2.147483647e+09)) == cB)|base.F64_ne(k, base.F64_trunc(by))) != 0 {
		goto R
	}
	db = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(by)) | -541165879296
S:
	*(*int64)(unsafe.Add(a, uint32(C+56))) = db
	cC = 0
	bz = base.F64_add(l, float64(0))
	dc = base.I64_reinterpret_f64(bz)
	if base.B2i32(base.F64_ge(l, float64(-2.147483648e+09)) == cC)|base.B2i32(9218868437227405311 < uint64(dc&9223372036854775807))|(base.B2i32(base.F64_le(l, float64(2.147483647e+09)) == cC)|base.F64_ne(l, base.F64_trunc(bz))) != 0 {
		goto T
	}
	dd = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(bz)) | -541165879296
U:
	*(*int64)(unsafe.Add(a, uint32(C - -64))) = dd
	cD = 0
	bA = base.F64_add(n, float64(0))
	de = base.I64_reinterpret_f64(bA)
	if base.B2i32(base.F64_ge(n, float64(-2.147483648e+09)) == cD)|base.B2i32(9218868437227405311 < uint64(de&9223372036854775807))|(base.B2i32(base.F64_le(n, float64(2.147483647e+09)) == cD)|base.F64_ne(n, base.F64_trunc(bA))) != 0 {
		goto V
	}
	df = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(bA)) | -541165879296
W:
	*(*int64)(unsafe.Add(a, uint32(C+72))) = df
	cE = 0
	bB = base.F64_add(o, float64(0))
	dg = base.I64_reinterpret_f64(bB)
	if base.B2i32(base.F64_ge(o, float64(-2.147483648e+09)) == cE)|base.B2i32(9218868437227405311 < uint64(dg&9223372036854775807))|(base.B2i32(base.F64_le(o, float64(2.147483647e+09)) == cE)|base.F64_ne(o, base.F64_trunc(bB))) != 0 {
		goto X
	}
	dh = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(bB)) | -541165879296
Y:
	*(*int64)(unsafe.Add(a, uint32(C+80))) = dh
	bi = 0
	aA = base.F64_add(e, float64(0))
	if base.B2i32(base.F64_ge(e, float64(-2.147483648e+09)) == bi)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(aA)&9223372036854775807))|(base.B2i32(base.F64_le(e, float64(2.147483647e+09)) == bi)|base.F64_ne(e, base.F64_trunc(aA))) == bi {
		goto Z
	}
	if base.F64_ne(e, e) != 0 {
		goto aa
	}
	cZ = aA
ab:
	di = base.I64_reinterpret_f64(cZ)
ac:
	*(*int64)(unsafe.Add(a, uint32(C+88))) = di
	fo = *(*int32)(unsafe.Add(a, uint32(b)+260))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fp
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(C) | -498216206336
	r = 1
	goto a
c:
	if l1 == 1 {
		f = D
		e = d
		g = d
		h = d
		i = d
		j = d
		k = d
		l = d
		n = d
		o = d
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if X&-4294967296 == -523986010112 {
		E = d
		goto f
	}
	if uint64(X) <= 18446743536838639615 {
		goto ad
	}
	m.StepsLeft = c - 1
	dw = Fn1672(m, l0, l2+24, b+240)
	a = m.M
	c = m.StepsLeft
	if dw == 0 {
		goto ae
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+240))
	t = ft
af:
	bk = float64(0)
	if base.F64_eq(t, bk) != 0 {
		goto ag
	}
	cI = base.F64_add(base.F64_trunc(t), bk)
ah:
	if base.B2i32(uint64(base.I64_reinterpret_f64(t)&9223372036854775807) <= 9218868437227405311)&base.F64_eq(cI, t) != 0 {
		E = t
		goto f
	}
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	ah = b + 152
	aQ = 0
	dx = m.G0
	J = dx - 16
	m.G0 = J
	if base.B2i32(base.F64_ge(t, float64(-2.147483648e+09)) == aQ)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(t)&9223372036854775807))|(base.B2i32(base.F64_le(t, float64(2.147483647e+09)) == aQ)|base.F64_ne(t, base.F64_trunc(t))) == aQ {
		goto ai
	}
	dC = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if dC&1 != 0 {
		goto g
	}
	m.StepsLeft = c - 1
	dD = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if dD == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	dE = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(dE)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
g:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ah
	m.StepsLeft = c - 1
	Fn10886(m, t, J+4)
	a = m.M
	c = m.StepsLeft
	dF = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(dF+dG))) = uint8(dH)
aj:
	m.G0 = J + 16
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 8443357
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	m.StepsLeft = c - 1
	Fn11038(m, l0, 741, b+112, 1)
	a = m.M
	c = m.StepsLeft
ae:
	r = p
	goto a
y:
	if uint64(W) < 18446743528248705024 {
		goto ak
	}
	cF = base.F64_convert_i32_s(base.I32_wrap_i64(W))
al:
	s = cF
	goto A
ak:
	cF = base.F64_reinterpret_i64(W)
	goto al
B:
	cG = bj
	goto C
D:
	bC = b + 183
	aO = base.I32_trunc_sat_f64_s(s)
	if 0 <= aO {
		goto am
	}
	dm = 45
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(dm)
	ag = 0 - aO
	aP = b + 153
an:
	bD = bC - aP
	if bD <= 9 {
		goto ao
	}
ap:
	m.StepsLeft = c - 1
	do = Fn622(m, aP, ag)
	a = m.M
	c = m.StepsLeft
	bG = do
aq:
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(dp)
	goto E
am:
	ag = aO
	aP = af
	goto an
ao:
	bE = 1
	bF = int32(uint32((32-base.I32_clz(ag|bE))*1233) >> 12)
	dn = *(*int32)(unsafe.Add(a, uint32(bF<<2)+uint32(_consts[35])))
	if bD < bF-base.B2i32(uint32(ag) < uint32(dn))+bE {
		bG = bC
		goto aq
	}
	goto ap
f:
	if uint32(l1) < 3 {
		f = D
		e = d
		g = E
		h = d
		i = d
		j = d
		k = d
		l = d
		n = d
		o = d
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	if Y&-4294967296 == -523986010112 {
		F = d
		goto h
	}
	if uint64(Y) <= 18446743536838639615 {
		goto ar
	}
	m.StepsLeft = c - 1
	dI = Fn1672(m, l0, l2+32, b+240)
	a = m.M
	c = m.StepsLeft
	if dI == 0 {
		goto as
	}
	fu = *(*float64)(unsafe.Add(a, uint32(b)+240))
	u = fu
at:
	bl = float64(0)
	if base.F64_eq(u, bl) != 0 {
		goto au
	}
	cK = base.F64_add(base.F64_trunc(u), bl)
av:
	if base.B2i32(uint64(base.I64_reinterpret_f64(u)&9223372036854775807) <= 9218868437227405311)&base.F64_eq(cK, u) != 0 {
		F = u
		goto h
	}
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	aj = b + 152
	aT = 0
	dJ = m.G0
	K = dJ - 16
	m.G0 = K
	if base.B2i32(base.F64_ge(u, float64(-2.147483648e+09)) == aT)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(u)&9223372036854775807))|(base.B2i32(base.F64_le(u, float64(2.147483647e+09)) == aT)|base.F64_ne(u, base.F64_trunc(u))) == aT {
		goto aw
	}
	dO = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if dO&1 != 0 {
		goto i
	}
	m.StepsLeft = c - 1
	dP = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if dP == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	dQ = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(dQ)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
i:
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aj
	m.StepsLeft = c - 1
	Fn10886(m, u, K+4)
	a = m.M
	c = m.StepsLeft
	dR = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(dR+dS))) = uint8(dT)
ax:
	m.G0 = K + 16
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 8442439
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	m.StepsLeft = c - 1
	Fn11038(m, l0, 741, b+96, 1)
	a = m.M
	c = m.StepsLeft
as:
	r = p
	goto a
ad:
	if uint64(X) < 18446743528248705024 {
		goto ay
	}
	cH = base.F64_convert_i32_s(base.I32_wrap_i64(X))
az:
	t = cH
	goto af
ay:
	cH = base.F64_reinterpret_i64(X)
	goto az
ag:
	cI = bk
	goto ah
ai:
	bH = b + 183
	aR = base.I32_trunc_sat_f64_s(t)
	if 0 <= aR {
		goto aA
	}
	dy = 45
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(dy)
	ai = 0 - aR
	aS = b + 153
aB:
	bI = bH - aS
	if bI <= 9 {
		goto aC
	}
aD:
	m.StepsLeft = c - 1
	dA = Fn622(m, aS, ai)
	a = m.M
	c = m.StepsLeft
	bL = dA
aE:
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(dB)
	goto aj
aA:
	ai = aR
	aS = ah
	goto aB
aC:
	bJ = 1
	bK = int32(uint32((32-base.I32_clz(ai|bJ))*1233) >> 12)
	dz = *(*int32)(unsafe.Add(a, uint32(bK<<2)+uint32(_consts[35])))
	if bI < bK-base.B2i32(uint32(ai) < uint32(dz))+bJ {
		bL = bH
		goto aE
	}
	goto aD
h:
	if l1 == 3 {
		f = D
		e = d
		g = E
		h = F
		i = d
		j = d
		k = d
		l = d
		n = d
		o = d
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	if Z&-4294967296 == -523986010112 {
		G = d
		goto j
	}
	if uint64(Z) <= 18446743536838639615 {
		goto aF
	}
	m.StepsLeft = c - 1
	dU = Fn1672(m, l0, l2+40, b+240)
	a = m.M
	c = m.StepsLeft
	if dU == 0 {
		goto aG
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+240))
	v = fv
aH:
	bm = float64(0)
	if base.F64_eq(v, bm) != 0 {
		goto aI
	}
	cM = base.F64_add(base.F64_trunc(v), bm)
aJ:
	if base.B2i32(uint64(base.I64_reinterpret_f64(v)&9223372036854775807) <= 9218868437227405311)&base.F64_eq(cM, v) != 0 {
		G = v
		goto j
	}
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	al = b + 152
	aW = 0
	dV = m.G0
	L = dV - 16
	m.G0 = L
	if base.B2i32(base.F64_ge(v, float64(-2.147483648e+09)) == aW)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(v)&9223372036854775807))|(base.B2i32(base.F64_le(v, float64(2.147483647e+09)) == aW)|base.F64_ne(v, base.F64_trunc(v))) == aW {
		goto aK
	}
	d0 = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if d0&1 != 0 {
		goto k
	}
	m.StepsLeft = c - 1
	d1 = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if d1 == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	d2 = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(d2)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
k:
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = al
	m.StepsLeft = c - 1
	Fn10886(m, v, L+4)
	a = m.M
	c = m.StepsLeft
	d3 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(d3+d4))) = uint8(d5)
aL:
	m.G0 = L + 16
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8431063
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	m.StepsLeft = c - 1
	Fn11038(m, l0, 741, b+80, 1)
	a = m.M
	c = m.StepsLeft
aG:
	r = p
	goto a
ar:
	if uint64(Y) < 18446743528248705024 {
		goto aM
	}
	cJ = base.F64_convert_i32_s(base.I32_wrap_i64(Y))
aN:
	u = cJ
	goto at
aM:
	cJ = base.F64_reinterpret_i64(Y)
	goto aN
au:
	cK = bl
	goto av
aw:
	bM = b + 183
	aU = base.I32_trunc_sat_f64_s(u)
	if 0 <= aU {
		goto aO
	}
	dK = 45
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(dK)
	ak = 0 - aU
	aV = b + 153
aP:
	bN = bM - aV
	if bN <= 9 {
		goto aQ
	}
aR:
	m.StepsLeft = c - 1
	dM = Fn622(m, aV, ak)
	a = m.M
	c = m.StepsLeft
	bQ = dM
aS:
	dN = 0
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(dN)
	goto ax
aO:
	ak = aU
	aV = aj
	goto aP
aQ:
	bO = 1
	bP = int32(uint32((32-base.I32_clz(ak|bO))*1233) >> 12)
	dL = *(*int32)(unsafe.Add(a, uint32(bP<<2)+uint32(_consts[35])))
	if bN < bP-base.B2i32(uint32(ak) < uint32(dL))+bO {
		bQ = bM
		goto aS
	}
	goto aR
j:
	if uint32(l1) < 5 {
		f = D
		e = d
		g = E
		h = F
		i = G
		j = d
		k = d
		l = d
		n = d
		o = d
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	if aa&-4294967296 == -523986010112 {
		H = d
		goto l
	}
	if uint64(aa) <= 18446743536838639615 {
		goto aT
	}
	m.StepsLeft = c - 1
	d6 = Fn1672(m, l0, l2+48, b+240)
	a = m.M
	c = m.StepsLeft
	if d6 == 0 {
		goto aU
	}
	fw = *(*float64)(unsafe.Add(a, uint32(b)+240))
	w = fw
aV:
	bn = float64(0)
	if base.F64_eq(w, bn) != 0 {
		goto aW
	}
	cO = base.F64_add(base.F64_trunc(w), bn)
aX:
	if base.B2i32(uint64(base.I64_reinterpret_f64(w)&9223372036854775807) <= 9218868437227405311)&base.F64_eq(cO, w) != 0 {
		H = w
		goto l
	}
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	an = b + 152
	aZ = 0
	d7 = m.G0
	N = d7 - 16
	m.G0 = N
	if base.B2i32(base.F64_ge(w, float64(-2.147483648e+09)) == aZ)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(w)&9223372036854775807))|(base.B2i32(base.F64_le(w, float64(2.147483647e+09)) == aZ)|base.F64_ne(w, base.F64_trunc(w))) == aZ {
		goto aY
	}
	ec = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if ec&1 != 0 {
		goto m
	}
	m.StepsLeft = c - 1
	ed = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if ed == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	ee = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(ee)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
m:
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = an
	m.StepsLeft = c - 1
	Fn10886(m, w, N+4)
	a = m.M
	c = m.StepsLeft
	ef = *(*int32)(unsafe.Add(a, uint32(N)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eh = 0
	*(*uint8)(unsafe.Add(a, uint32(ef+eg))) = uint8(eh)
aZ:
	m.G0 = N + 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8435058
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	m.StepsLeft = c - 1
	Fn11038(m, l0, 741, b - -64, 1)
	a = m.M
	c = m.StepsLeft
aU:
	r = p
	goto a
aF:
	if uint64(Z) < 18446743528248705024 {
		goto a0
	}
	cL = base.F64_convert_i32_s(base.I32_wrap_i64(Z))
a1:
	v = cL
	goto aH
a0:
	cL = base.F64_reinterpret_i64(Z)
	goto a1
aI:
	cM = bm
	goto aJ
aK:
	bR = b + 183
	aX = base.I32_trunc_sat_f64_s(v)
	if 0 <= aX {
		goto a2
	}
	dW = 45
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(dW)
	am = 0 - aX
	aY = b + 153
a3:
	bS = bR - aY
	if bS <= 9 {
		goto a4
	}
a5:
	m.StepsLeft = c - 1
	dY = Fn622(m, aY, am)
	a = m.M
	c = m.StepsLeft
	bV = dY
a6:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(dZ)
	goto aL
a2:
	am = aX
	aY = al
	goto a3
a4:
	bT = 1
	bU = int32(uint32((32-base.I32_clz(am|bT))*1233) >> 12)
	dX = *(*int32)(unsafe.Add(a, uint32(bU<<2)+uint32(_consts[35])))
	if bS < bU-base.B2i32(uint32(am) < uint32(dX))+bT {
		bV = bR
		goto a6
	}
	goto a5
l:
	if l1 == 5 {
		f = D
		e = d
		g = E
		h = F
		i = G
		j = H
		k = d
		l = d
		n = d
		o = d
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	if ab&-4294967296 == -523986010112 {
		T = d
		goto n
	}
	if uint64(ab) <= 18446743536838639615 {
		goto a7
	}
	m.StepsLeft = c - 1
	ei = Fn1672(m, l0, l2+56, b+240)
	a = m.M
	c = m.StepsLeft
	if ei == 0 {
		goto a8
	}
	fx = *(*float64)(unsafe.Add(a, uint32(b)+240))
	x = fx
a9:
	bo = float64(0)
	if base.F64_eq(x, bo) != 0 {
		goto ba
	}
	cQ = base.F64_add(base.F64_trunc(x), bo)
bb:
	if base.B2i32(uint64(base.I64_reinterpret_f64(x)&9223372036854775807) <= 9218868437227405311)&base.F64_eq(cQ, x) != 0 {
		T = x
		goto n
	}
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	ap = b + 152
	a2 = 0
	ej = m.G0
	O = ej - 16
	m.G0 = O
	if base.B2i32(base.F64_ge(x, float64(-2.147483648e+09)) == a2)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(x)&9223372036854775807))|(base.B2i32(base.F64_le(x, float64(2.147483647e+09)) == a2)|base.F64_ne(x, base.F64_trunc(x))) == a2 {
		goto bc
	}
	eo = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if eo&1 != 0 {
		goto o
	}
	m.StepsLeft = c - 1
	ep = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if ep == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	eq = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(eq)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
o:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ap
	m.StepsLeft = c - 1
	Fn10886(m, x, O+4)
	a = m.M
	c = m.StepsLeft
	er = *(*int32)(unsafe.Add(a, uint32(O)+12))
	es = *(*int32)(unsafe.Add(a, uint32(O)+4))
	et = 0
	*(*uint8)(unsafe.Add(a, uint32(er+es))) = uint8(et)
bd:
	m.G0 = O + 16
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8444921
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	m.StepsLeft = c - 1
	Fn11038(m, l0, 741, b+48, 1)
	a = m.M
	c = m.StepsLeft
a8:
	r = p
	goto a
aT:
	if uint64(aa) < 18446743528248705024 {
		goto be
	}
	cN = base.F64_convert_i32_s(base.I32_wrap_i64(aa))
bf:
	w = cN
	goto aV
be:
	cN = base.F64_reinterpret_i64(aa)
	goto bf
aW:
	cO = bn
	goto aX
aY:
	bW = b + 183
	a0 = base.I32_trunc_sat_f64_s(w)
	if 0 <= a0 {
		goto bg
	}
	d8 = 45
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(d8)
	ao = 0 - a0
	a1 = b + 153
bh:
	bX = bW - a1
	if bX <= 9 {
		goto bi
	}
bj:
	m.StepsLeft = c - 1
	ea = Fn622(m, a1, ao)
	a = m.M
	c = m.StepsLeft
	b0 = ea
bk:
	eb = 0
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(eb)
	goto aZ
bg:
	ao = a0
	a1 = an
	goto bh
bi:
	bY = 1
	bZ = int32(uint32((32-base.I32_clz(ao|bY))*1233) >> 12)
	d9 = *(*int32)(unsafe.Add(a, uint32(bZ<<2)+uint32(_consts[35])))
	if bX < bZ-base.B2i32(uint32(ao) < uint32(d9))+bY {
		b0 = bW
		goto bk
	}
	goto bj
n:
	if uint32(l1) < 7 {
		f = D
		e = d
		g = E
		h = F
		i = G
		j = H
		k = T
		l = d
		n = d
		o = d
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	if ac&-4294967296 == -523986010112 {
		U = d
		goto p
	}
	if uint64(ac) <= 18446743536838639615 {
		goto bl
	}
	m.StepsLeft = c - 1
	eu = Fn1672(m, l0, l2 - -64, b+240)
	a = m.M
	c = m.StepsLeft
	if eu == 0 {
		goto bm
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+240))
	y = fy
bn:
	bp = float64(0)
	if base.F64_eq(y, bp) != 0 {
		goto bo
	}
	cS = base.F64_add(base.F64_trunc(y), bp)
bp:
	if base.B2i32(uint64(base.I64_reinterpret_f64(y)&9223372036854775807) <= 9218868437227405311)&base.F64_eq(cS, y) != 0 {
		U = y
		goto p
	}
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	ar = b + 152
	a5 = 0
	ev = m.G0
	P = ev - 16
	m.G0 = P
	if base.B2i32(base.F64_ge(y, float64(-2.147483648e+09)) == a5)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(y)&9223372036854775807))|(base.B2i32(base.F64_le(y, float64(2.147483647e+09)) == a5)|base.F64_ne(y, base.F64_trunc(y))) == a5 {
		goto bq
	}
	eA = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if eA&1 != 0 {
		goto q
	}
	m.StepsLeft = c - 1
	eB = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if eB == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	eC = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(eC)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
q:
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ar
	m.StepsLeft = c - 1
	Fn10886(m, y, P+4)
	a = m.M
	c = m.StepsLeft
	eD = *(*int32)(unsafe.Add(a, uint32(P)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eF = 0
	*(*uint8)(unsafe.Add(a, uint32(eD+eE))) = uint8(eF)
br:
	m.G0 = P + 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8448937
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar
	m.StepsLeft = c - 1
	Fn11038(m, l0, 741, b+32, 1)
	a = m.M
	c = m.StepsLeft
bm:
	r = p
	goto a
a7:
	if uint64(ab) < 18446743528248705024 {
		goto bs
	}
	cP = base.F64_convert_i32_s(base.I32_wrap_i64(ab))
bt:
	x = cP
	goto a9
bs:
	cP = base.F64_reinterpret_i64(ab)
	goto bt
ba:
	cQ = bo
	goto bb
bc:
	b1 = b + 183
	a3 = base.I32_trunc_sat_f64_s(x)
	if 0 <= a3 {
		goto bu
	}
	ek = 45
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(ek)
	aq = 0 - a3
	a4 = b + 153
bv:
	b2 = b1 - a4
	if b2 <= 9 {
		goto bw
	}
bx:
	m.StepsLeft = c - 1
	em = Fn622(m, a4, aq)
	a = m.M
	c = m.StepsLeft
	b5 = em
by:
	en = 0
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(en)
	goto bd
bu:
	aq = a3
	a4 = ap
	goto bv
bw:
	b3 = 1
	b4 = int32(uint32((32-base.I32_clz(aq|b3))*1233) >> 12)
	el = *(*int32)(unsafe.Add(a, uint32(b4<<2)+uint32(_consts[35])))
	if b2 < b4-base.B2i32(uint32(aq) < uint32(el))+b3 {
		b5 = b1
		goto by
	}
	goto bx
p:
	if l1 == 7 {
		f = D
		e = d
		g = E
		h = F
		i = G
		j = H
		k = T
		l = U
		n = d
		o = d
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	if ad&-4294967296 == -523986010112 {
		V = d
		goto r
	}
	if uint64(ad) <= 18446743536838639615 {
		goto bz
	}
	m.StepsLeft = c - 1
	eG = Fn1672(m, l0, l2+72, b+240)
	a = m.M
	c = m.StepsLeft
	if eG == 0 {
		goto bA
	}
	fz = *(*float64)(unsafe.Add(a, uint32(b)+240))
	z = fz
bB:
	bq = float64(0)
	if base.F64_eq(z, bq) != 0 {
		goto bC
	}
	cU = base.F64_add(base.F64_trunc(z), bq)
bD:
	if base.B2i32(uint64(base.I64_reinterpret_f64(z)&9223372036854775807) <= 9218868437227405311)&base.F64_eq(cU, z) != 0 {
		V = z
		goto r
	}
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	at = b + 152
	a8 = 0
	eH = m.G0
	Q = eH - 16
	m.G0 = Q
	if base.B2i32(base.F64_ge(z, float64(-2.147483648e+09)) == a8)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(z)&9223372036854775807))|(base.B2i32(base.F64_le(z, float64(2.147483647e+09)) == a8)|base.F64_ne(z, base.F64_trunc(z))) == a8 {
		goto bE
	}
	eM = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if eM&1 != 0 {
		goto s
	}
	m.StepsLeft = c - 1
	eN = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if eN == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	eO = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(eO)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
s:
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = at
	m.StepsLeft = c - 1
	Fn10886(m, z, Q+4)
	a = m.M
	c = m.StepsLeft
	eP = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(eP+eQ))) = uint8(eR)
bF:
	m.G0 = Q + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8448689
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	m.StepsLeft = c - 1
	Fn11038(m, l0, 741, b+16, 1)
	a = m.M
	c = m.StepsLeft
bA:
	r = p
	goto a
bl:
	if uint64(ac) < 18446743528248705024 {
		goto bG
	}
	cR = base.F64_convert_i32_s(base.I32_wrap_i64(ac))
bH:
	y = cR
	goto bn
bG:
	cR = base.F64_reinterpret_i64(ac)
	goto bH
bo:
	cS = bp
	goto bp
bq:
	b6 = b + 183
	a6 = base.I32_trunc_sat_f64_s(y)
	if 0 <= a6 {
		goto bI
	}
	ew = 45
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(ew)
	as = 0 - a6
	a7 = b + 153
bJ:
	b7 = b6 - a7
	if b7 <= 9 {
		goto bK
	}
bL:
	m.StepsLeft = c - 1
	ey = Fn622(m, a7, as)
	a = m.M
	c = m.StepsLeft
	ca = ey
bM:
	ez = 0
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(ez)
	goto br
bI:
	as = a6
	a7 = ar
	goto bJ
bK:
	b8 = 1
	b9 = int32(uint32((32-base.I32_clz(as|b8))*1233) >> 12)
	ex = *(*int32)(unsafe.Add(a, uint32(b9<<2)+uint32(_consts[35])))
	if b7 < b9-base.B2i32(uint32(as) < uint32(ex))+b8 {
		ca = b6
		goto bM
	}
	goto bL
r:
	if uint32(l1) < 9 {
		f = D
		e = d
		g = E
		h = F
		i = G
		j = H
		k = T
		l = U
		n = V
		o = d
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+80))
	if ae&-4294967296 == -523986010112 {
		az = d
		goto t
	}
	if uint64(ae) <= 18446743536838639615 {
		goto bN
	}
	m.StepsLeft = c - 1
	eS = Fn1672(m, l0, l2+80, b+240)
	a = m.M
	c = m.StepsLeft
	if eS == 0 {
		goto bO
	}
	fA = *(*float64)(unsafe.Add(a, uint32(b)+240))
	A = fA
bP:
	br = float64(0)
	if base.F64_eq(A, br) != 0 {
		goto bQ
	}
	cW = base.F64_add(base.F64_trunc(A), br)
bR:
	if base.B2i32(uint64(base.I64_reinterpret_f64(A)&9223372036854775807) <= 9218868437227405311)&base.F64_eq(cW, A) != 0 {
		az = A
		goto t
	}
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	av = b + 152
	bb = 0
	eT = m.G0
	R = eT - 16
	m.G0 = R
	if base.B2i32(base.F64_ge(A, float64(-2.147483648e+09)) == bb)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(A)&9223372036854775807))|(base.B2i32(base.F64_le(A, float64(2.147483647e+09)) == bb)|base.F64_ne(A, base.F64_trunc(A))) == bb {
		goto bS
	}
	eY = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if eY&1 != 0 {
		goto u
	}
	m.StepsLeft = c - 1
	eZ = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if eZ == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	e0 = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(e0)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
u:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = av
	m.StepsLeft = c - 1
	Fn10886(m, A, R+4)
	a = m.M
	c = m.StepsLeft
	e1 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	e3 = 0
	*(*uint8)(unsafe.Add(a, uint32(e1+e2))) = uint8(e3)
bT:
	m.G0 = R + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8448567
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	m.StepsLeft = c - 1
	Fn11038(m, l0, 741, b, 1)
	a = m.M
	c = m.StepsLeft
bO:
	r = p
	goto a
bz:
	if uint64(ad) < 18446743528248705024 {
		goto bU
	}
	cT = base.F64_convert_i32_s(base.I32_wrap_i64(ad))
bV:
	z = cT
	goto bB
bU:
	cT = base.F64_reinterpret_i64(ad)
	goto bV
bC:
	cU = bq
	goto bD
bE:
	cb = b + 183
	a9 = base.I32_trunc_sat_f64_s(z)
	if 0 <= a9 {
		goto bW
	}
	eI = 45
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(eI)
	au = 0 - a9
	ba = b + 153
bX:
	cc = cb - ba
	if cc <= 9 {
		goto bY
	}
bZ:
	m.StepsLeft = c - 1
	eK = Fn622(m, ba, au)
	a = m.M
	c = m.StepsLeft
	cf = eK
b0:
	eL = 0
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(eL)
	goto bF
bW:
	au = a9
	ba = at
	goto bX
bY:
	cd = 1
	ce = int32(uint32((32-base.I32_clz(au|cd))*1233) >> 12)
	eJ = *(*int32)(unsafe.Add(a, uint32(ce<<2)+uint32(_consts[35])))
	if cc < ce-base.B2i32(uint32(au) < uint32(eJ))+cd {
		cf = cb
		goto b0
	}
	goto bZ
t:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 0
	if l1 == 9 {
		f = D
		e = d
		g = E
		h = F
		i = G
		j = H
		k = T
		l = U
		n = V
		o = az
		goto b
	}
	fE = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+92)))
	if fE<<32 == -523986010112 {
		f = D
		e = d
		g = E
		h = F
		i = G
		j = H
		k = T
		l = U
		n = V
		o = az
		goto b
	}
	e4 = m.G0
	q = e4 - 48
	m.G0 = q
	cl = l2 + 88
	aK = *(*int64)(unsafe.Add(a, uint32(cl)))
	if uint64(aK) <= 18446743536838639615 {
		goto b1
	}
	m.StepsLeft = c - 1
	e5 = Fn1672(m, l0, cl, q+40)
	a = m.M
	c = m.StepsLeft
	if e5 == 0 {
		bh = p
		goto v
	}
	fB = *(*float64)(unsafe.Add(a, uint32(q)+40))
	B = fB
b2:
	bs = float64(0)
	if base.F64_eq(B, bs) != 0 {
		goto b3
	}
	cY = base.F64_add(base.F64_trunc(B), bs)
b4:
	if base.B2i32(uint64(base.I64_reinterpret_f64(B)&9223372036854775807) <= 9218868437227405311)&base.F64_eq(cY, B) == 0 {
		goto b5
	}
	*(*float64)(unsafe.Add(a, uint32(b+232))) = B
	bh = 1
v:
	m.G0 = q + 48
	if bh == 0 {
		r = p
		goto a
	}
	fC = *(*float64)(unsafe.Add(a, uint32(b)+232))
	f = D
	e = fC
	g = E
	h = F
	i = G
	j = H
	k = T
	l = U
	n = V
	o = az
	goto b
bN:
	if uint64(ae) < 18446743528248705024 {
		goto b6
	}
	cV = base.F64_convert_i32_s(base.I32_wrap_i64(ae))
b7:
	A = cV
	goto bP
b6:
	cV = base.F64_reinterpret_i64(ae)
	goto b7
bQ:
	cW = br
	goto bR
bS:
	cg = b + 183
	bc = base.I32_trunc_sat_f64_s(A)
	if 0 <= bc {
		goto b8
	}
	eU = 45
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(eU)
	aw = 0 - bc
	bd = b + 153
b9:
	ch = cg - bd
	if ch <= 9 {
		goto ca
	}
cb:
	m.StepsLeft = c - 1
	eW = Fn622(m, bd, aw)
	a = m.M
	c = m.StepsLeft
	ck = eW
cc:
	eX = 0
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(eX)
	goto bT
b8:
	aw = bc
	bd = av
	goto b9
ca:
	ci = 1
	cj = int32(uint32((32-base.I32_clz(aw|ci))*1233) >> 12)
	eV = *(*int32)(unsafe.Add(a, uint32(cj<<2)+uint32(_consts[35])))
	if ch < cj-base.B2i32(uint32(aw) < uint32(eV))+ci {
		ck = cg
		goto cc
	}
	goto cb
b1:
	if uint64(aK) < 18446743528248705024 {
		goto cd
	}
	cX = base.F64_convert_i32_s(base.I32_wrap_i64(aK))
ce:
	B = cX
	goto b2
cd:
	cX = base.F64_reinterpret_i64(aK)
	goto ce
b3:
	cY = bs
	goto b4
b5:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = aL
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aL
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aL
	ax = q + 8
	be = 0
	e6 = m.G0
	S = e6 - 16
	m.G0 = S
	if base.B2i32(base.F64_ge(B, float64(-2.147483648e+09)) == be)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(B)&9223372036854775807))|(base.B2i32(base.F64_le(B, float64(2.147483647e+09)) == be)|base.F64_ne(B, base.F64_trunc(B))) == be {
		goto cf
	}
	fb = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if fb&1 != 0 {
		goto w
	}
	m.StepsLeft = c - 1
	fc = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if fc == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	fd = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(fd)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
w:
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ax
	m.StepsLeft = c - 1
	Fn10886(m, B, S+4)
	a = m.M
	c = m.StepsLeft
	fe = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fg = 0
	*(*uint8)(unsafe.Add(a, uint32(fe+ff))) = uint8(fg)
cg:
	m.G0 = S + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 8448601
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	m.StepsLeft = c - 1
	Fn11038(m, l0, 741, q, 1)
	a = m.M
	c = m.StepsLeft
	bh = p
	goto v
cf:
	cm = q + 39
	bf = base.I32_trunc_sat_f64_s(B)
	if 0 <= bf {
		goto ch
	}
	e7 = 45
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(e7)
	ay = 0 - bf
	bg = q + 9
ci:
	cn = cm - bg
	if cn <= 9 {
		goto cj
	}
ck:
	m.StepsLeft = c - 1
	e9 = Fn622(m, bg, ay)
	a = m.M
	c = m.StepsLeft
	cq = e9
cl:
	fa = 0
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(fa)
	goto cg
ch:
	ay = bf
	bg = ax
	goto ci
cj:
	co = 1
	cp = int32(uint32((32-base.I32_clz(ay|co))*1233) >> 12)
	e8 = *(*int32)(unsafe.Add(a, uint32(cp<<2)+uint32(_consts[35])))
	if cn < cp-base.B2i32(uint32(ay) < uint32(e8))+co {
		cq = cm
		goto cl
	}
	goto ck
e:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+260))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fr
	r = 0
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cu
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 240
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cr
	m.StepsLeft = c - 1
	fk = Fn6852(m, l0, b+248, 88, ct)
	a = m.M
	c = m.StepsLeft
	fl = *(*int32)(unsafe.Add(a, uint32(b)+240))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fm
	if fk == 0 {
		goto e
	}
	goto G
H:
	c1 = c0
	goto I
J:
	c3 = c2
	goto K
L:
	c5 = c4
	goto M
N:
	c7 = c6
	goto O
P:
	c9 = c8
	goto Q
R:
	db = da
	goto S
T:
	dd = dc
	goto U
V:
	df = de
	goto W
X:
	dh = dg
	goto Y
Z:
	di = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(aA)) | -541165879296
	goto ac
aa:
	cZ = math.Float64frombits(uint64(0x7ff8000000000000))
	goto ab
}
func Fn8288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, fi, e, bd, fj, fk, fl, D, ca, fm, cb, fn, fo, fp, fq, fr int32
	var fs, n, be, ft, cc, fu, cd, ce, fv, fw, cf, cg, fx, fy, K, t int32
	var fz, fA, fB, ch, fC, az, bf, ci, fD, fE, E, fF, b, aA, fG, fH int32
	var bg, cj, ck, ag, fI, cl, ah, aB, cm, bh, fJ, bi, i, L, fK, aC int32
	var ai, aj, k, ak, cn, fL, bj, fM, bk, U, co, fN, cp, cq, cr, fO int32
	var cs, ct, aD, cu, bl, fP, N, bm, aE, cv, fQ, cw, cx, cy, fR, cz int32
	var bn, cA, cB, fS, bo, cC, fT, cD, V, bp, aF, cE, H, bq, br, al int32
	var bs, cF, O, aG, aH, cG, cH, cI, cJ, aI, am, fU, cK, aJ, fV, cL int32
	var fW, cM, fX, cN, bt, fY, bu, j, P, fZ, aK, an, ao, l, ap, cO int32
	var f0, bv, f1, bw, W, cP, cQ, cR, cS, cT, cU, aL, f2, aM, bx, f3 int32
	var Q, by, aN, cV, cW, cX, cY, cZ, c0, bz, c1, c2, f4, bA, c3, c4 int32
	var c5, f5, c6, X, bB, aO, c7, I, bC, bD, Y, bE, c8, bF, Z, aP int32
	var aQ, c9, da, db, dc, dd, aR, aq, f6, de, aS, f7, df, f8, dg, f9 int32
	var dh, ga, gb, di, dj, dk, dl, dm, gc, bG, dn, u, F, gd, f, do int32
	var ge, R, aT, aa, gf, dp, gg, dq, bH, dr, ds, dt, gh, du, gi, ar int32
	var as, aU, gj, gk, dv, bI, dw, gl, gm, gn, gp, gq, gr, gs, gt, gu int32
	var gv, at, bJ, dx, dy, gw, bK, dz, gx, bL, dA, gy, dB, bM, gz, gA int32
	var dC, dD, aV, dE, dF, gB, bN, dG, dH, gC, dI, aW, dJ, aX, dK, gD int32
	var dL, dM, S, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, dN, gO, gP int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, gQ, bO, dZ, v, G int32
	var gR, g, d0, gS, ab, au, ac, d1, gT, aY, d2, d3, gU, d4, gV, av int32
	var aw, aZ, gW, gX, d5, bP, d6, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int32
	var g7, ax, bQ, d7, g8, d8, d9, g9, ha, hb, hc, hd, he, hf, hg, bR int32
	var ea, hh, bS, eb, hi, ec, bT, hj, hk, ed, ee, a0, ef, hl, eg, eh int32
	var hm, hn, ho, hp, hq, hr, hs, ht, bU, ei, ej, hu, ek, el, em, hv int32
	var hw, hx, hy, hz, hA, hB, hC, en, a1, eo, a2, ep, hD, eq, er, hE int32
	var hF, hG, hH, hI, hJ, hK, hL, hM, hN, es, et, eu, T, q, o, r int32
	var s, w, x, y, z, A, B, C, ev, ew, ex, ey, ez, bV, eA, eB int32
	var eC, eD, eE, bW, hO, d, bX, ay, eF, hP, eG, hQ, hR, bY, eH, hS int32
	var eI, eJ, eK, ad, eL, hT, eM, hU, hV, bZ, hW, eN, eO, eP, eQ, b0 int32
	var hX, hY, hZ, J, h0, h1, eR, eS, eT, a3, h2, h, h3, h4, eU, b1 int32
	var eV, h5, eW, eX, h6, h7, h8, h9, eY, b2, ia, ib, ic, id, b3, eZ int32
	var ie, ig, ih, ii, a4 int32
	var e0, ij, e1, a5, b4, a6, ik, b5, a7, il, e2, b6, a8, e3, im, in int64
	var io, b7, ip, iq, ir, is, e4, it, iu, iv, iw, e5, ix, iy, iz, iA int64
	var e6, iB, iC, iD, iE, e7, a9, iF, iG, iH, iI, e8, iJ, iK, iL, iM int64
	var e9, b8, ba, fa, iN, iO, iP, b9, iQ, iR, iS, iT, fb, iU, iV, iW int64
	var iX, fc, iY, iZ, i0, i1, fd, i2, i3, i4, i5, fe, bb, i6, i7, i8 int64
	var i9, ff, ja, jb, jc, jd, bc, fg, fh, je, jf, ae, af int64
	_ = f2
	p = 0
	fi = m.G0
	e = fi - 48
	m.G0 = e
	e0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	if e0&-4294967296 != -498216206336 {
		goto i
	}
	bd = base.I32_wrap_i64(e0)
	fj = *(*int32)(unsafe.Add(a, uint32(bd)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	if fl == 25542440 {
		goto ag
	}
	D = bd
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(D)))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+4)))
	if fm&48 != 0 {
		goto ai
	}
	cb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if fn != 25437567 {
		goto aj
	}
	fo = *(*int32)(unsafe.Add(a, uint32(D&-1048576)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+672))
	fq = *(*int32)(unsafe.Add(a, uint32(ca)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	if fp == fr {
		goto ak
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+9)))
	if fs != 0 {
		K = 0
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(D+16)))
	if n == 0 {
		K = n
		goto e
	}
	be = n & -1048576
	ft = *(*int32)(unsafe.Add(a, uint32(be)))
	if ft != 0 {
		K = n
		goto e
	}
	cc = be - -64
	fu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cc+int32(uint32(n)>>6)&16380-256)))))
	cd = int32(uint32(n) >> 3)
	if int32(uint32(fu)>>(uint(cd)%32))&1 != 0 {
		K = n
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(be)+32))
	fv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ce)+8))))
	if fv != 0 {
		goto al
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if fw == 1 {
		K = n
		goto e
	}
	cf = 1
	cg = cd&131071 + cf
	fx = 0
	fy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cc+int32(uint32(cg)>>3)&32764-256)))))
	if int32(uint32(fy)>>(uint(cg)%32))&cf == fx {
		K = n
		goto e
	}
	m.StepsLeft = c - 1
	Fn3593(m, n)
	a = m.M
	c = m.StepsLeft
	K = n
e:
	t = K
f:
	if t != 0 {
		goto am
	}
an:
	if t == 0 {
		goto i
	}
	fz = *(*int32)(unsafe.Add(a, uint32(t)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	if fB != 25542440 {
		goto i
	}
	ch = t
ao:
	ij = *(*int64)(unsafe.Add(a, uint32(ch+32)))
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(ij)
	m.StepsLeft = c - 1
	fC = Fn8289(m, l0, l2)
	a = m.M
	c = m.StepsLeft
	a4 = fC
j:
	m.G0 = e + 48
	m.StepsLeft = c
	return a4
i:
	e1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	if e1&-4294967296 != -489626271744 {
		goto ap
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+44)) = uint32(e1)
	ci = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ci
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e + 36
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + 20
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25542424
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = fE
	E = e + 28
	a5 = 0
	fF = m.G0
	b = fF - 448
	m.G0 = b
	aA = *(*int32)(unsafe.Add(a, uint32(e+44)))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if fG&16 != 0 {
		goto aq
	}
	m.StepsLeft = c - 1
	bg = Fn5955(m, aA, l0)
	a = m.M
	c = m.StepsLeft
	cj = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ck
	if bg != 0 {
		ag = bg
		goto E
	}
	eR = 0
	eS = ck
	eT = cj
ar:
	*(*int32)(unsafe.Add(a, uint32(eT))) = eS
	m.G0 = b + 448
	if eR != 0 {
		goto as
	}
	eZ = 0
at:
	ie = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ig = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ii = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ii
	a4 = eZ
	goto j
ag:
	ch = bd
	goto ao
ai:
	t = D
	goto f
aj:
	t = D
	goto f
ak:
	t = D
	goto f
al:
	m.StepsLeft = c - 1
	Fn3537(m, n)
	a = m.M
	c = m.StepsLeft
	t = n
	goto f
am:
	if D != t {
		D = t
		goto ah
	}
	goto an
ap:
	az = 0
	m.StepsLeft = c - 1
	bf = Fn6416(m, l0, az, l1, 25355324)
	a = m.M
	c = m.StepsLeft
	if bf == az {
		a4 = az
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	m.StepsLeft = c - 1
	Fn11038(m, l0, 53, e, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, bf)
	a = m.M
	c = m.StepsLeft
	a4 = az
	goto j
E:
	fI = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cl&64 != 0 {
		goto au
	}
	ah = fI
av:
	aB = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if cl&1024 != 0 {
		goto aw
	}
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	if ah != 0 {
		goto ax
	}
	bt = 2
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	if aB == 0 {
		es = cN
		goto F
	}
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	switch fY - 43 {
	case 0:
		bu = b + 344
		goto G
	default:
	case 2:
		goto az
	}
	bu = b + 346
G:
	j = b + 344
	if bu-j != 2 {
		goto aA
	}
	c6 = b + 344
	X = b + 104
	b5 = 0
	bB = 782
	aO = *(*int32)(unsafe.Add(a, uint32(X)+8))
	c7 = aO + 1
	I = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(I) < uint32(c7) {
		aS = bB
		a7 = b5
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bD = aO
	Y = c7
aB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(I) <= uint32(bD) {
		goto l
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(bC+bD<<1))))
	if base.B2i32(base.B2i32(uint32((bE&65503-65)&65535) < 26)|base.B2i32(bE == 95) == 0)&base.B2i32(bE != 46) != 0 {
		aS = bB
		a7 = b5
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = Y
	c8 = Y + 1
	if uint32(c8) <= uint32(I) {
		goto aC
	}
	dc = c8
	dd = Y
aD:
	aR = dc
	aq = dd
aE:
	if uint32(I) < uint32(aR) {
		goto H
	}
	if uint32(I) <= uint32(aq) {
		goto l
	}
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(bC+aq<<1))))
	if f6 != 47 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aR
	de = aq + 2
	if uint32(de) <= uint32(I) {
		bD = aR
		Y = de
		goto aB
	}
	aS = bB
	a7 = b5
k:
	*(*int32)(unsafe.Add(a, uint32(c6)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(c6))) = a7
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if f7 != 0 {
		goto I
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if df != f8 {
		bG = df
		goto m
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+344))
	e2 = il
aF:
	di = 0
	dj = di
	dk = p
	b6 = e2
	dl = di
aG:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dm
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	dT = dj
	dU = base.I32_wrap_i64(int64(uint64(b6) >> 32))
	dV = dl
	dW = dk
	dX = base.I32_wrap_i64(b6)
	dY = dm
aH:
	q = 0
	o = dT
	r = dU
	s = dY
	w = dV
	x = dW
	y = dX
	z = p
	A = p
	B = p
	C = p
a:
	if q != 0 {
		goto aI
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fh
	je = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = jf
	ev = 1
	ew = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(ew) <= uint32(ev) {
		goto aJ
	}
	ex = ew
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ex
	ey = base.I32_wrap_i64(fg)
	if ey == 60 {
		goto aL
	}
	ez = ey
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ez
	bV = 0
	eA = base.I32_wrap_i64(fh)
	if eA != 2147483647 {
		goto aN
	}
	eB = bV
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eB
	eC = 1
	eD = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(eD) <= uint32(eC) {
		goto aP
	}
	eE = eD
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = eE
	bW = b + 344
	hO = m.G0
	d = hO - 96
	m.G0 = d
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if 12 <= uint32(bX-1) {
		goto aR
	}
	bY = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(bW)))
	hS = base.I32_rem_s(eH, int32(100))
	if hS != 0 {
		goto aS
	}
	eI = 15
aT:
	if eI&eH != 0 {
		goto aU
	}
	eJ = 25534637
aV:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(bX+eJ))))
	if base.B2i32(0 < bY)&base.B2i32(bY <= eK) != 0 {
		bZ = 1
		goto J
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ad
	af = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = af
	eL = d + 80
	m.StepsLeft = c - 1
	hT = Fn622(m, eL, 1)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(hT))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ad
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = af
	eM = d - -64
	m.StepsLeft = c - 1
	hU = Fn622(m, eM, eK)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(hU))) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = af
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = af
	m.StepsLeft = c - 1
	hV = Fn1788(m, d+32, base.F64_convert_i32_s(bY), ad)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = hV
	*(*int32)(unsafe.Add(a, uint32(d))) = 8399302
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eM
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eL
	m.StepsLeft = c - 1
	Fn1069(m, l0, 754, d)
	a = m.M
	c = m.StepsLeft
	bZ = ad
J:
	m.G0 = d + 96
	if bZ == 0 {
		J = bV
		goto b
	}
	if o|r != 0 {
		goto aW
	}
	b0 = 1
	if A&b0 != 0 {
		goto aX
	}
	if s != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8509369
	m.StepsLeft = c - 1
	Fn11038(m, l0, 781, b, 1)
	a = m.M
	c = m.StepsLeft
	J = 0
b:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eR = J
	eS = h1
	eT = h0
	goto ar
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fH
	ag = aA
	goto E
au:
	ah = ag + 8
	goto av
K:
	T = 0
	q = et
	o = T
	r = T
	s = eu
	w = T
	x = T
	y = T
	z = T
	A = T
	B = p
	C = p
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	et = 806
	eu = es
	goto K
L:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hE
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i9
	hF = *(*int32)(unsafe.Add(a, uint32(b)+380))
	hG = *(*int32)(unsafe.Add(a, uint32(b)+384))
	hH = *(*int32)(unsafe.Add(a, uint32(b)+388))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+404))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+408))
	hK = *(*int32)(unsafe.Add(a, uint32(b)+412))
	ff = *(*int64)(unsafe.Add(a, uint32(b)+416))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+400)))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hN
	ja = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jd
	q = 0
	o = hI
	r = base.I32_wrap_i64(int64(uint64(ff) >> 32))
	s = hF
	w = hJ
	x = hK
	y = base.I32_wrap_i64(ff)
	z = hG
	A = hL
	B = hH
	C = hM
	goto a
aZ:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if uint32(bR) < uint32(ax) {
		goto a0
	}
	en = d7
a1:
	if uint32(ax) < uint32(bR) {
		goto a2
	}
	a1 = ax
a3:
	if uint32(a0) < uint32(a1) {
		goto a4
	}
	eo = ee
a5:
	if uint32(a1) < uint32(a0) {
		goto a6
	}
	a2 = a1
a7:
	if uint32(bU) < uint32(a2) {
		goto a8
	}
	ep = ef
a9:
	hD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if uint32(a2) < uint32(bU) {
		goto ba
	}
	eq = a2
bb:
	if uint32(hD) < uint32(eq) {
		goto bc
	}
	er = ej
bd:
	et = er
	eu = 0
	goto K
M:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+212))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+208))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+204))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+188))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+184))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	q = ek
	o = hz
	r = el
	s = hC
	w = hy
	x = hx
	y = em
	z = hB
	A = hv
	B = hA
	C = hw
	goto a
be:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ei
	m.StepsLeft = c - 1
	Fn8262(m, b+144, b+92)
	a = m.M
	c = m.StepsLeft
	ej = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ej != 0 {
		goto aZ
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hu
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i5
	fe = *(*int64)(unsafe.Add(a, uint32(b)+216))
	ek = ei
	el = base.I32_wrap_i64(int64(uint64(fe) >> 32))
	em = base.I32_wrap_i64(fe)
	goto M
N:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+400)))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+412))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+408))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+404))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+388))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+384))
	ht = *(*int32)(unsafe.Add(a, uint32(b)+380))
	q = 0
	o = hq
	r = eg
	s = ht
	w = hp
	x = ho
	y = eh
	z = hs
	A = hm
	B = hr
	C = hn
	goto a
bf:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ea
	hh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if hh == ea {
		goto bg
	}
	m.StepsLeft = c - 1
	Fn8259(m, b+344, b+92)
	a = m.M
	c = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if eb != 0 {
		ec = eb
		goto O
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bS != hi {
		ec = 783
		goto O
	}
	goto L
P:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+300)))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(b)+324)))
	hb = *(*int32)(unsafe.Add(a, uint32(b)+312))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+308))
	hd = *(*int32)(unsafe.Add(a, uint32(b)+304))
	he = *(*int32)(unsafe.Add(a, uint32(b)+288))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+284))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+280))
	q = 0
	o = hd
	r = d8
	s = hg
	w = hc
	x = hb
	y = d9
	z = hf
	A = ha
	B = he
	C = g9
	goto a
n:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dZ
	if bO == dZ {
		goto bh
	}
	v = b + 344
	G = b + 92
	gR = m.G0
	g = gR - 208
	m.G0 = g
	m.StepsLeft = c - 1
	Fn8274(m, g+24, G, 0)
	a = m.M
	c = m.StepsLeft
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+120))
	if d0 != 0 {
		goto bi
	}
	base.MemoryCopy(m, g+124, g+24, int32(84))
	gS = *(*int32)(unsafe.Add(a, uint32(g)+116))
	fa = *(*int64)(unsafe.Add(a, uint32(g)+108))
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	au = ab + 1
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(ac) < uint32(au) {
		av = ab
		aw = ac
		aZ = au
		goto o
	}
	if uint32(ac) <= uint32(ab) {
		goto bj
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(d1+ab))))
	if gT != 91 {
		av = ab
		aw = ac
		aZ = au
		goto o
	}
	aY = au
bk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aY != ac {
		goto bl
	}
bm:
	m.StepsLeft = c - 1
	Fn8275(m, g+24, G)
	a = m.M
	c = m.StepsLeft
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if d3 != 0 {
		goto bn
	}
	iN = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+184)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+192)) = iO
	gU = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+200)) = gU
	d4 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(G)))
	av = d4
	aw = gV
	aZ = d4 + 1
o:
	if uint32(aw) < uint32(aZ) {
		b9 = fa
		goto Q
	}
	if uint32(aw) <= uint32(av) {
		goto bo
	}
	gW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW+av))))
	if gX != 91 {
		b9 = fa
		goto Q
	}
	m.StepsLeft = c - 1
	Fn8276(m, g+24, G)
	a = m.M
	c = m.StepsLeft
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if d5 != 0 {
		goto bp
	}
	iP = *(*int64)(unsafe.Add(a, uint32(g)+24))
	b9 = iP
Q:
	base.MemoryCopy(m, v, g+124, int32(84))
	*(*int32)(unsafe.Add(a, uint32(v)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+92)) = gS
	*(*int64)(unsafe.Add(a, uint32(v)+84)) = b9
p:
	m.G0 = g + 208
	bP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if d6 != 0 {
		ax = bP
		bQ = d6
		goto q
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bP != gY {
		ax = bP
		bQ = 783
		goto q
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gZ
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iT
	fb = *(*int64)(unsafe.Add(a, uint32(b)+416))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+404))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+400)))
	q = 0
	o = g3
	r = base.I32_wrap_i64(int64(uint64(fb) >> 32))
	s = g0
	w = g4
	x = g5
	y = base.I32_wrap_i64(fb)
	z = g1
	A = g6
	B = g2
	C = g7
	goto a
R:
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bO = gQ
	goto n
S:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dS
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	dT = dP
	dU = base.I32_wrap_i64(int64(uint64(b8) >> 32))
	dV = dR
	dW = dQ
	dX = base.I32_wrap_i64(b8)
	dY = dS
	goto aH
T:
	dO = 0
	dP = dO
	dQ = p
	b8 = e9
	dR = dO
	goto S
bq:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if dN == 0 {
		e9 = a5
		goto T
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+352))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+348))
	dP = dN
	dQ = gO
	b8 = a5
	dR = gP
	goto S
aw:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	if ah != 0 {
		goto br
	}
	bh = 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	if aB == 0 {
		es = cm
		goto F
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	switch fJ - 43 {
	case 0:
		bi = b + 344
		goto U
	default:
	case 2:
		goto bt
	}
	bi = b + 346
U:
	i = b + 344
	if bi-i != 2 {
		goto bu
	}
	cD = b + 344
	V = b + 92
	b4 = 0
	bp = 782
	aF = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cE = aF + 1
	H = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(H) < uint32(cE) {
		aJ = bp
		a6 = b4
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(V)+4))
	br = aF
	al = cE
bv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(H) <= uint32(br) {
		goto s
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br+bq))))
	if base.B2i32(base.B2i32(uint32((bs&223-65)&255) < 26)|base.B2i32(bs == 95) == 0)&base.B2i32(bs != 46) != 0 {
		aJ = bp
		a6 = b4
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = al
	cF = al + 1
	if uint32(cF) <= uint32(H) {
		goto bw
	}
	cI = cF
	cJ = al
bx:
	aI = cI
	am = cJ
by:
	if uint32(H) < uint32(aI) {
		goto V
	}
	if uint32(H) <= uint32(am) {
		goto s
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(am+bq))))
	if fU != 47 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aI
	cK = am + 2
	if uint32(cK) <= uint32(H) {
		br = aI
		al = cK
		goto bv
	}
	aJ = bp
	a6 = b4
r:
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(cD))) = a6
	fV = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if fV != 0 {
		goto R
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cL != fW {
		bO = cL
		goto n
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+344))
	e9 = ik
	goto T
br:
	bh = ah
	goto bs
bt:
	bi = b + 345
	goto U
bz:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cM == fX {
		goto bq
	}
	bO = cM
	goto n
bu:
	L = b + 92
	fK = m.G0
	aC = fK - 16
	ai = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aj = ai + 1
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(aj) <= uint32(k) {
		goto bA
	}
bB:
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 3315714752512
g:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if fT == 0 {
		goto bz
	}
	goto R
c:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aj
	bk = 769
	U = ai + 3
	if uint32(k) < uint32(U) {
		aD = bk
		goto t
	}
	if uint32(k) <= uint32(aj) {
		goto c
	}
	co = aj + ak
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	cp = fN - 48
	if 9 < uint32(cp&255) {
		aD = bk
		goto t
	}
	cq = k - aj
	if uint32(cq) <= uint32(k) {
		goto bD
	}
	cr = 0
bE:
	if cr == 1 {
		goto c
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(co+1))))
	cs = fO - 48
	if 9 < uint32(cs&255) {
		aD = bk
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = U
	ct = cs + cp*10
	if uint32(ct&255) < 24 {
		goto bF
	}
	aD = 775
t:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aD
	goto g
bA:
	if uint32(k) <= uint32(ai) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cn = ak + ai
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	switch fL - 43 {
	case 0:
		bj = aC + 14
		goto W
	default:
	case 2:
		goto bG
	}
	bj = aC + 16
W:
	if bj-(aC+14) != 2 {
		goto bC
	}
	goto bB
bG:
	bj = aC + 15
	goto W
bF:
	cu = 0
	bl = ai + 4
	if uint32(k) < uint32(bl) {
		N = U
		bm = cu
		goto X
	}
	if uint32(k) <= uint32(U) {
		goto c
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(U+ak))))
	if fP != 58 {
		N = U
		bm = cu
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bl
	N = bl
	bm = 1
X:
	aE = N + 2
	if uint32(k) < uint32(aE) {
		goto u
	}
	if uint32(k) <= uint32(N) {
		goto c
	}
	cv = N + ak
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	cw = fQ - 48
	if 9 < uint32(cw&255) {
		goto u
	}
	cx = k - N
	if uint32(cx) <= uint32(k) {
		goto bH
	}
	cy = 0
bI:
	if cy == 1 {
		goto c
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(cv+1))))
	cz = fR - 48
	if 9 < uint32(cz&255) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aE
	bn = cz + cw*10
	if uint32(bn&255) < 60 {
		goto bJ
	}
	cB = 776
bK:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cB
	goto g
bD:
	cr = cq
	goto bE
v:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ct & 255
	if fM == 43 {
		goto bL
	}
	cC = -1
bM:
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bo & 255
	goto g
bJ:
	if uint32(k) < uint32(N+3) {
		bo = bn
		goto v
	}
	if uint32(k) <= uint32(aE) {
		goto c
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(aE+ak))))
	if fS != 58 {
		bo = bn
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 3448858738688
	goto g
u:
	cA = 0
	if bm == cA {
		bo = cA
		goto v
	}
	cB = 770
	goto bK
bH:
	cy = cx
	goto bI
bL:
	cC = 1
	goto bM
s:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	aJ = 0
	a6 = base.I64_extend_i32_u(aF) | base.I64_extend_i32_u(am-aF)<<32
	goto r
bw:
	O = al
bO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(O) < uint32(H) {
		goto bP
	}
	goto s
bQ:
	cI = O + 2
	cJ = aG
	goto bx
w:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aG
	if uint32(O+2) <= uint32(H) {
		O = aG
		goto bO
	}
	goto bQ
bR:
	if aH == 95 {
		goto w
	}
	aI = aG
	am = O
	goto by
bP:
	aG = O + 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(O+bq))))
	cG = 255
	if base.B2i32(uint32((aH-48)&cG) < 10)|base.B2i32(uint32((aH&223-65)&cG) < 26) != 0 {
		goto w
	}
	cH = aH - 43
	if base.B2i32(3 < uint32(cH))|base.B2i32(cH == 1) != 0 {
		goto bR
	}
	goto w
V:
	goto bN
ax:
	bt = ah
	goto ay
az:
	bu = b + 345
	goto G
m:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dn
	if bG == dn {
		goto bS
	}
	u = b + 344
	F = b + 104
	gd = m.G0
	f = gd - 208
	m.G0 = f
	m.StepsLeft = c - 1
	Fn8277(m, f+24, F, 0)
	a = m.M
	c = m.StepsLeft
	do = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if do != 0 {
		goto bT
	}
	base.MemoryCopy(m, f+124, f+24, int32(84))
	ge = *(*int32)(unsafe.Add(a, uint32(f)+116))
	e3 = *(*int64)(unsafe.Add(a, uint32(f)+108))
	R = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aT = R + 1
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(aa) < uint32(aT) {
		ar = aa
		as = R
		aU = aT
		goto x
	}
	if uint32(aa) <= uint32(R) {
		goto bU
	}
	gf = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dp = gf + R<<1
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(dp))))
	if gg != 91 {
		ar = aa
		as = R
		aU = aT
		goto x
	}
	dq = aa
	bH = dp + 2
bV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dr = dq - 1
	if dr != R {
		goto bW
	}
bX:
	m.StepsLeft = c - 1
	Fn8278(m, f+24, F)
	a = m.M
	c = m.StepsLeft
	dt = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if dt != 0 {
		goto bY
	}
	im = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+184)) = im
	in = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+192)) = in
	gh = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+200)) = gh
	du = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(F)))
	ar = gi
	as = du
	aU = du + 1
x:
	if uint32(ar) < uint32(aU) {
		b7 = e3
		goto Y
	}
	if uint32(ar) <= uint32(as) {
		goto bZ
	}
	gj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(gj+as<<1))))
	if gk != 91 {
		b7 = e3
		goto Y
	}
	m.StepsLeft = c - 1
	Fn8279(m, f+24, F)
	a = m.M
	c = m.StepsLeft
	dv = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if dv != 0 {
		goto b0
	}
	io = *(*int64)(unsafe.Add(a, uint32(f)+24))
	b7 = io
Y:
	base.MemoryCopy(m, u, f+124, int32(84))
	*(*int32)(unsafe.Add(a, uint32(u)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+92)) = ge
	*(*int64)(unsafe.Add(a, uint32(u)+84)) = b7
y:
	m.G0 = f + 208
	bI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if dw != 0 {
		at = bI
		bJ = dw
		goto z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bI != gl {
		at = bI
		bJ = 783
		goto z
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gm
	ip = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = is
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+380))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+384))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+388))
	gr = *(*int32)(unsafe.Add(a, uint32(b)+404))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+408))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+412))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+400)))
	q = 0
	o = gr
	r = base.I32_wrap_i64(int64(uint64(e4) >> 32))
	s = gn
	w = gs
	x = gt
	y = base.I32_wrap_i64(e4)
	z = gp
	A = gu
	B = gq
	C = gv
	goto a
I:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bG = gc
	goto m
b1:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dg != f9 {
		bG = dg
		goto m
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if dh == 0 {
		e2 = a5
		goto aF
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+352))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+348))
	dj = dh
	dk = ga
	b6 = a5
	dl = gb
	goto aG
aA:
	P = b + 104
	fZ = m.G0
	aK = fZ - 16
	an = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ao = an + 1
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(ao) <= uint32(l) {
		goto b2
	}
b3:
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 3315714752512
h:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if f5 == 0 {
		goto b1
	}
	goto I
d:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ao
	bw = 769
	W = an + 3
	if uint32(l) < uint32(W) {
		aM = bw
		goto A
	}
	if uint32(l) <= uint32(ao) {
		goto d
	}
	cP = ap + ao<<1
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(cP))))
	if 9 < uint32((cQ-48)&65535) {
		aM = bw
		goto A
	}
	cR = l - ao
	if uint32(cR) <= uint32(l) {
		goto b5
	}
	cS = 0
b6:
	if cS == 1 {
		goto d
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(cP+2))))
	if 9 < uint32((cT-48)&65535) {
		aM = bw
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = W
	cU = 15
	aL = cQ&cU*10 + cT&cU
	f2 = base.B2i32(uint32(aL) < 24)
	if uint32(aL) < 24 {
		goto b7
	}
	aM = 775
A:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aM
	goto h
b2:
	if uint32(l) <= uint32(an) {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cO = ap + an<<1
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	switch f0 - 43 {
	case 0:
		bv = aK + 14
		goto Z
	default:
	case 2:
		goto b8
	}
	bv = aK + 16
Z:
	if bv-(aK+14) != 2 {
		goto b4
	}
	goto b3
b8:
	bv = aK + 15
	goto Z
b7:
	bx = an + 4
	if uint32(l) < uint32(bx) {
		Q = W
		by = 0
		goto aa
	}
	if uint32(l) <= uint32(W) {
		goto d
	}
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+W<<1))))
	if f3 != 58 {
		Q = W
		by = 0
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bx
	Q = bx
	by = 1
aa:
	aN = Q + 2
	if uint32(l) < uint32(aN) {
		goto B
	}
	if uint32(l) <= uint32(Q) {
		goto d
	}
	cV = ap + Q<<1
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(cV))))
	if 9 < uint32((cW-48)&65535) {
		goto B
	}
	cX = l - Q
	if uint32(cX) <= uint32(l) {
		goto b9
	}
	cY = 0
ca:
	if cY == 1 {
		goto d
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(cV+2))))
	if 9 < uint32((cZ-48)&65535) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aN
	c0 = 15
	bz = cW&c0*10 + cZ&c0
	if uint32(bz) < 60 {
		goto cb
	}
	c2 = 776
cc:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c2
	goto h
b5:
	cS = cR
	goto b6
C:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c3
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bA
	if uint32(aL) < 24 {
		goto cd
	}
	c4 = c3
ce:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c4
	if f1 == 43 {
		goto cf
	}
	c5 = -1
cg:
	*(*int32)(unsafe.Add(a, uint32(j))) = c5
	goto h
cb:
	if uint32(l) < uint32(Q+3) {
		bA = bz
		goto C
	}
	if uint32(l) <= uint32(aN) {
		goto d
	}
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+aN<<1))))
	if f4 != 58 {
		bA = bz
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 3448858738688
	goto h
B:
	c1 = 0
	if by == c1 {
		bA = c1
		goto C
	}
	c2 = 770
	goto cc
b9:
	cY = cX
	goto ca
cd:
	c4 = aL
	goto ce
cf:
	c5 = 1
	goto cg
l:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	aS = 0
	a7 = base.I64_extend_i32_u(aO) | base.I64_extend_i32_u(aq-aO)<<32
	goto k
aC:
	bF = bC + Y<<1
	Z = Y
ci:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(Z) < uint32(I) {
		goto cj
	}
	goto l
ck:
	dc = Z + 2
	dd = aP
	goto aD
D:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aP
	db = 2
	if uint32(Z+db) <= uint32(I) {
		bF = bF + db
		Z = aP
		goto ci
	}
	goto ck
cl:
	if aQ == 95 {
		goto D
	}
	aR = aP
	aq = Z
	goto aE
cj:
	aP = Z + 1
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	c9 = 65535
	if base.B2i32(uint32((aQ-48)&c9) < 10)|base.B2i32(uint32((aQ&65503-65)&c9) < 26) != 0 {
		goto D
	}
	da = aQ - 43
	if base.B2i32(3 < uint32(da))|base.B2i32(da == 1) != 0 {
		goto cl
	}
	goto D
H:
	goto ch
z:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dx
	m.StepsLeft = c - 1
	Fn8248(m, b+244, b+104)
	a = m.M
	c = m.StepsLeft
	dy = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if dy == dx {
		goto cm
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dz
	gx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if gx == dz {
		goto cn
	}
	m.StepsLeft = c - 1
	Fn8254(m, b+344, b+104)
	a = m.M
	c = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if dA != 0 {
		dB = dA
		goto ab
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bL != gy {
		dB = 783
		goto ab
	}
co:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iI
	gF = *(*int32)(unsafe.Add(a, uint32(b)+380))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+384))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+388))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+404))
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+408))
	gK = *(*int32)(unsafe.Add(a, uint32(b)+412))
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+400)))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gN
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iM
	q = 0
	o = gI
	r = base.I32_wrap_i64(int64(uint64(e8) >> 32))
	s = gF
	w = gJ
	x = gK
	y = base.I32_wrap_i64(e8)
	z = gG
	A = gL
	B = gH
	C = gM
	goto a
bS:
	at = 0
	bJ = 806
	goto z
bZ:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	base.MemoryFill(m, u, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(u)+96)) = do
	goto y
b0:
	base.MemoryFill(m, u, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(u)+96)) = dv
	goto y
bY:
	base.MemoryFill(m, u, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(u)+96)) = dt
	goto y
bW:
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	if ds == 61 {
		ar = aa
		as = R
		aU = aT
		goto x
	}
	if ds != 93 {
		dq = dr
		bH = bH + 2
		goto bV
	}
	goto bX
cm:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gw
	it = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+260))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iw
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+316))
	d8 = base.I32_wrap_i64(int64(uint64(e5) >> 32))
	d9 = base.I32_wrap_i64(e5)
	goto P
ac:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dE
	m.StepsLeft = c - 1
	Fn8256(m, b+344, b+104)
	a = m.M
	c = m.StepsLeft
	dF = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if dF == dE {
		goto cp
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dG
	m.StepsLeft = c - 1
	Fn8257(m, b+144, b+104)
	a = m.M
	c = m.StepsLeft
	dH = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dH == dG {
		goto cq
	}
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if uint32(bK) < uint32(at) {
		goto cr
	}
	dI = dy
cs:
	if uint32(at) < uint32(bK) {
		goto ct
	}
	aW = at
cu:
	if uint32(aV) < uint32(aW) {
		goto cv
	}
	dJ = dD
cw:
	if uint32(aW) < uint32(aV) {
		goto cx
	}
	aX = aW
cy:
	if uint32(bN) < uint32(aX) {
		goto cz
	}
	dK = dF
cA:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uint32(aX) < uint32(bN) {
		goto cB
	}
	dL = aX
cC:
	if uint32(gD) < uint32(dL) {
		goto cD
	}
	dM = dH
cE:
	S = 0
	q = dM
	o = S
	r = S
	s = S
	w = S
	x = S
	y = S
	z = S
	A = p
	B = p
	C = p
	goto a
cn:
	dD = 806
	aV = 0
	goto ac
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	m.StepsLeft = c - 1
	Fn8255(m, b+344, b+104)
	a = m.M
	c = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if gz != 0 {
		goto cF
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bM == gA {
		goto co
	}
cF:
	if uint32(bL) < uint32(bM) {
		goto cG
	}
	dC = bL
cH:
	dD = dB
	aV = dC
	goto ac
cG:
	dC = bM
	goto cH
cp:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gB
	ix = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iA
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	eg = base.I32_wrap_i64(int64(uint64(e6) >> 32))
	eh = base.I32_wrap_i64(e6)
	goto N
cq:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gC
	iB = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iE
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	ek = 0
	el = base.I32_wrap_i64(int64(uint64(e7) >> 32))
	em = base.I32_wrap_i64(e7)
	goto M
cr:
	dI = bJ
	goto cs
ct:
	aW = bK
	goto cu
cv:
	dJ = dI
	goto cw
cx:
	aX = aV
	goto cy
cz:
	dK = dJ
	goto cA
cB:
	dL = bN
	goto cC
cD:
	dM = dK
	goto cE
q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	m.StepsLeft = c - 1
	Fn8247(m, b+244, b+92)
	a = m.M
	c = m.StepsLeft
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if d7 != 0 {
		goto bf
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g8
	iU = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+260))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iX
	fc = *(*int64)(unsafe.Add(a, uint32(b)+316))
	d8 = base.I32_wrap_i64(int64(uint64(fc) >> 32))
	d9 = base.I32_wrap_i64(fc)
	goto P
bh:
	ax = 0
	bQ = 806
	goto q
bo:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	base.MemoryFill(m, v, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(v)+96)) = d0
	goto p
bp:
	base.MemoryFill(m, v, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(v)+96)) = d5
	goto p
bn:
	base.MemoryFill(m, v, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(v)+96)) = d3
	goto p
bl:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+d1))))
	if d2 == 61 {
		av = ab
		aw = ac
		aZ = au
		goto o
	}
	if d2 != 93 {
		aY = aY + 1
		goto bk
	}
	goto bm
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	m.StepsLeft = c - 1
	Fn8261(m, b+344, b+92)
	a = m.M
	c = m.StepsLeft
	ef = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if ef != 0 {
		goto be
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hl
	iY = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i1
	fd = *(*int64)(unsafe.Add(a, uint32(b)+416))
	eg = base.I32_wrap_i64(int64(uint64(fd) >> 32))
	eh = base.I32_wrap_i64(fd)
	goto N
bg:
	ee = 806
	a0 = 0
	goto ad
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	m.StepsLeft = c - 1
	Fn8260(m, b+344, b+92)
	a = m.M
	c = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hj = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if hj != 0 {
		goto cI
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bT == hk {
		goto L
	}
cI:
	if uint32(bS) < uint32(bT) {
		goto cJ
	}
	ed = bS
cK:
	ee = ec
	a0 = ed
	goto ad
cJ:
	ed = bT
	goto cK
a0:
	en = bQ
	goto a1
a2:
	a1 = bR
	goto a3
a4:
	eo = en
	goto a5
a6:
	a2 = a0
	goto a7
a8:
	ep = eo
	goto a9
ba:
	eq = bU
	goto bb
bc:
	er = ep
	goto bd
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8509369
	m.StepsLeft = c - 1
	Fn11038(m, l0, q, b+32, 1)
	a = m.M
	c = m.StepsLeft
	J = 0
	goto b
aJ:
	ex = ev
	goto aK
aL:
	ez = 59
	goto aM
aN:
	eB = eA
	goto aO
aP:
	eE = eC
	goto aQ
aR:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ay
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = ae
	eF = d + 80
	m.StepsLeft = c - 1
	hP = Fn622(m, eF, 1)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(hP))) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ay
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ae
	eG = d - -64
	m.StepsLeft = c - 1
	hQ = Fn622(m, eG, 12)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(hQ))) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ae
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ae
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ae
	m.StepsLeft = c - 1
	hR = Fn1788(m, d+32, base.F64_convert_i32_s(bX), ay)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = hR
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8488334
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eG
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eF
	m.StepsLeft = c - 1
	Fn1069(m, l0, 754, d+16)
	a = m.M
	c = m.StepsLeft
	bZ = 0
	goto J
aS:
	eI = 3
	goto aT
aU:
	eJ = 25534624
	goto aV
aW:
	if o != 0 {
		goto cL
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eN = 0
	m.StepsLeft = c - 1
	eO = Fn5972(m, l0, hW, y, r, eN)
	a = m.M
	c = m.StepsLeft
	if eO == eN {
		J = bV
		goto b
	}
	eP = eO
	eQ = 0
cM:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = eQ
	*(*int32)(unsafe.Add(a, uint32(E))) = eP
	J = 1
	goto b
cL:
	eP = 0
	eQ = (w*60 + x) * o
	goto cM
aX:
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[4])))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+1972))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = hZ
	J = b0
	goto b
aY:
	if C&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(E))) = 0
		*(*int32)(unsafe.Add(a, uint32(E)+4)) = (z*60 + B) * s
		J = b0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8509369
	m.StepsLeft = c - 1
	Fn11038(m, l0, 803, b+16, 1)
	a = m.M
	c = m.StepsLeft
	J = 0
	goto b
as:
	a3 = 0
	h2 = m.G0
	h = h2 - 32
	m.G0 = h
	h3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if h3 == a3 {
		goto cN
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = b1
	eV = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = eV
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = h5
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = eV
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h + 8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = h + 20
	eW = h + 28
	eX = h + 16
	m.StepsLeft = c - 1
	h6 = Fn8287(m, l0, E, eW, eX)
	a = m.M
	c = m.StepsLeft
	if h6 == b1 {
		b2 = a3
		goto ae
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8+56)))
	m.StepsLeft = c - 1
	eY = Fn7483(m, h9+936, l0, eW, eX)
	a = m.M
	c = m.StepsLeft
	if eY == 0 {
		b2 = a3
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eY
	b2 = 1
ae:
	ia = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(h)+20))
	id = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(ic))) = id
	b3 = b2
af:
	m.G0 = h + 32
	eZ = b3
	goto at
cN:
	h4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = c - 1
	eU = Fn8286(m, l0, h4)
	a = m.M
	c = m.StepsLeft
	if eU == 0 {
		b3 = a3
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eU
	b3 = 1
	goto af
}
func Fn9286(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bO, bP, c, bQ, d, bR, e, bS, bT, f, bU, g, bV, h, bW, bX int32
	var i, bY, j, bZ, k, b0, b1, l, b2, n, b3, o, b4, b5, p, b6 int32
	var q, b7, r, b8, b9, s, ca, t, cb, u, cc, cd, v, ce, w, cf int32
	var x, cg, ch, y, ci, z, cj, A, ck, cl, B, cm, C, cn, D, co int32
	var cp, E, cq, F, cr, G, cs, ct, H, cu, I, cv, J, cw, cx, K int32
	var cy, L, cz, N, cA, cB, O, cC, P, cD, Q, cE, cF, R, cG, S int32
	var cH, T, cI, cJ, U, cK, V, cL, W, cM, cN, X, cO, Y, cP, Z int32
	var cQ, cR, aa, cS, ab, cT, ac, cU, cV, ad, cW, ae, cX, af, cY, cZ int32
	var ag, c0, ah, c1, ai, c2, c3, aj, c4, ak, c5, al, c6, c7, am, c8 int32
	var an, c9, ao, da, db, ap, dc, aq, dd, ar, de, df, as, dg, at, dh int32
	var au, di, dj, av, dk, aw, dl, ax, dm, dn, ay, do, az, dp, aA, dq int32
	var dr, aB, ds, aC, dt, aD, du, dv, aE, dw, aF, dx, aG, dy, dz, aH int32
	var dA, aI, dB, aJ, dC, dD, aK, dE, aL, dF, aM, dG, dH, aN, dI, aO int32
	var dJ, aP, dK, dL, aQ, dM, aR, dN, aS, dO, dP, aT, dQ, aU, dR, aV int32
	var dS, dT, aW, dU, aX, dV, aY, dW, dX, aZ, dY, a0, dZ, a1, d0, d1 int32
	var a2, d2, a3, d3, a4, d4, d5, a5, d6, a6, d7, a7, d8, d9, a8, ea int32
	var a9, eb, ba, ec, ed, bb, ee, bc, ef, bd, eg, eh, be, ei, bf, ej int32
	var bg, ek, el, bh, em, bi, en, bj, eo, ep, bk, eq, bl, er, bm, es int32
	var et, bn, eu, bo, ev, bp, ew, ex, bq, ey, br, ez, bs, eA, eB, bt int32
	var eC, bu, eD, bv, eE, eF, bw, eG, bx, eH, by, eI, eJ, bz, eK, bA int32
	var eL, bB, eM, eN, bC, eO, bD, eP, bE, eQ, eR, bF, eS, bG, eT, bH int32
	var eU, eV, bI, eW, bJ, eX, bK, eY, eZ, bL, e0, bM, e1, bN int32
	*(*int32)(unsafe.Add(a, uint32(l0)+3140)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25870760
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3144)))
	if bO&4 == 0 {
	} else {
		bP = *(*int32)(unsafe.Add(a, uint32(l0)+3156))
		c = bP - 4
		bQ = *(*int32)(unsafe.Add(a, uint32(c)))
		d = bQ - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			bR = *(*int32)(unsafe.Add(a, uint32(l0)+3156))
			e = bR - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3076)) = 25837860
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3080)))
	if bS&4 == 0 {
	} else {
		bT = *(*int32)(unsafe.Add(a, uint32(l0)+3092))
		f = bT - 4
		bU = *(*int32)(unsafe.Add(a, uint32(f)))
		g = bU - 1
		*(*int32)(unsafe.Add(a, uint32(f))) = g
		if g != 0 {
		} else {
			bV = *(*int32)(unsafe.Add(a, uint32(l0)+3092))
			h = bV - 4
			if h == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3012)) = 25837860
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3016)))
	if bW&4 == 0 {
	} else {
		bX = *(*int32)(unsafe.Add(a, uint32(l0)+3028))
		i = bX - 4
		bY = *(*int32)(unsafe.Add(a, uint32(i)))
		j = bY - 1
		*(*int32)(unsafe.Add(a, uint32(i))) = j
		if j != 0 {
		} else {
			bZ = *(*int32)(unsafe.Add(a, uint32(l0)+3028))
			k = bZ - 4
			if k == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2948)) = 25837860
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2952)))
	if b0&4 == 0 {
	} else {
		b1 = *(*int32)(unsafe.Add(a, uint32(l0)+2964))
		l = b1 - 4
		b2 = *(*int32)(unsafe.Add(a, uint32(l)))
		n = b2 - 1
		*(*int32)(unsafe.Add(a, uint32(l))) = n
		if n != 0 {
		} else {
			b3 = *(*int32)(unsafe.Add(a, uint32(l0)+2964))
			o = b3 - 4
			if o == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2884)) = 25837860
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2888)))
	if b4&4 == 0 {
	} else {
		b5 = *(*int32)(unsafe.Add(a, uint32(l0)+2900))
		p = b5 - 4
		b6 = *(*int32)(unsafe.Add(a, uint32(p)))
		q = b6 - 1
		*(*int32)(unsafe.Add(a, uint32(p))) = q
		if q != 0 {
		} else {
			b7 = *(*int32)(unsafe.Add(a, uint32(l0)+2900))
			r = b7 - 4
			if r == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, r)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2820)) = 25837860
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2824)))
	if b8&4 == 0 {
	} else {
		b9 = *(*int32)(unsafe.Add(a, uint32(l0)+2836))
		s = b9 - 4
		ca = *(*int32)(unsafe.Add(a, uint32(s)))
		t = ca - 1
		*(*int32)(unsafe.Add(a, uint32(s))) = t
		if t != 0 {
		} else {
			cb = *(*int32)(unsafe.Add(a, uint32(l0)+2836))
			u = cb - 4
			if u == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, u)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2756)) = 25837860
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2760)))
	if cc&4 == 0 {
	} else {
		cd = *(*int32)(unsafe.Add(a, uint32(l0)+2772))
		v = cd - 4
		ce = *(*int32)(unsafe.Add(a, uint32(v)))
		w = ce - 1
		*(*int32)(unsafe.Add(a, uint32(v))) = w
		if w != 0 {
		} else {
			cf = *(*int32)(unsafe.Add(a, uint32(l0)+2772))
			x = cf - 4
			if x == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, x)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2692)) = 25837860
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2696)))
	if cg&4 == 0 {
	} else {
		ch = *(*int32)(unsafe.Add(a, uint32(l0)+2708))
		y = ch - 4
		ci = *(*int32)(unsafe.Add(a, uint32(y)))
		z = ci - 1
		*(*int32)(unsafe.Add(a, uint32(y))) = z
		if z != 0 {
		} else {
			cj = *(*int32)(unsafe.Add(a, uint32(l0)+2708))
			A = cj - 4
			if A == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, A)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2628)) = 25837860
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2632)))
	if ck&4 == 0 {
	} else {
		cl = *(*int32)(unsafe.Add(a, uint32(l0)+2644))
		B = cl - 4
		cm = *(*int32)(unsafe.Add(a, uint32(B)))
		C = cm - 1
		*(*int32)(unsafe.Add(a, uint32(B))) = C
		if C != 0 {
		} else {
			cn = *(*int32)(unsafe.Add(a, uint32(l0)+2644))
			D = cn - 4
			if D == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, D)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2564)) = 25837860
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2568)))
	if co&4 == 0 {
	} else {
		cp = *(*int32)(unsafe.Add(a, uint32(l0)+2580))
		E = cp - 4
		cq = *(*int32)(unsafe.Add(a, uint32(E)))
		F = cq - 1
		*(*int32)(unsafe.Add(a, uint32(E))) = F
		if F != 0 {
		} else {
			cr = *(*int32)(unsafe.Add(a, uint32(l0)+2580))
			G = cr - 4
			if G == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, G)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2500)) = 25837860
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2504)))
	if cs&4 == 0 {
	} else {
		ct = *(*int32)(unsafe.Add(a, uint32(l0)+2516))
		H = ct - 4
		cu = *(*int32)(unsafe.Add(a, uint32(H)))
		I = cu - 1
		*(*int32)(unsafe.Add(a, uint32(H))) = I
		if I != 0 {
		} else {
			cv = *(*int32)(unsafe.Add(a, uint32(l0)+2516))
			J = cv - 4
			if J == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, J)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2436)) = 25837860
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2440)))
	if cw&4 == 0 {
	} else {
		cx = *(*int32)(unsafe.Add(a, uint32(l0)+2452))
		K = cx - 4
		cy = *(*int32)(unsafe.Add(a, uint32(K)))
		L = cy - 1
		*(*int32)(unsafe.Add(a, uint32(K))) = L
		if L != 0 {
		} else {
			cz = *(*int32)(unsafe.Add(a, uint32(l0)+2452))
			N = cz - 4
			if N == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, N)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2372)) = 25837860
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2376)))
	if cA&4 == 0 {
	} else {
		cB = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
		O = cB - 4
		cC = *(*int32)(unsafe.Add(a, uint32(O)))
		P = cC - 1
		*(*int32)(unsafe.Add(a, uint32(O))) = P
		if P != 0 {
		} else {
			cD = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
			Q = cD - 4
			if Q == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, Q)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2308)) = 25837860
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2312)))
	if cE&4 == 0 {
	} else {
		cF = *(*int32)(unsafe.Add(a, uint32(l0)+2324))
		R = cF - 4
		cG = *(*int32)(unsafe.Add(a, uint32(R)))
		S = cG - 1
		*(*int32)(unsafe.Add(a, uint32(R))) = S
		if S != 0 {
		} else {
			cH = *(*int32)(unsafe.Add(a, uint32(l0)+2324))
			T = cH - 4
			if T == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, T)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2244)) = 25837860
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2248)))
	if cI&4 == 0 {
	} else {
		cJ = *(*int32)(unsafe.Add(a, uint32(l0)+2260))
		U = cJ - 4
		cK = *(*int32)(unsafe.Add(a, uint32(U)))
		V = cK - 1
		*(*int32)(unsafe.Add(a, uint32(U))) = V
		if V != 0 {
		} else {
			cL = *(*int32)(unsafe.Add(a, uint32(l0)+2260))
			W = cL - 4
			if W == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, W)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2180)) = 25837860
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2184)))
	if cM&4 == 0 {
	} else {
		cN = *(*int32)(unsafe.Add(a, uint32(l0)+2196))
		X = cN - 4
		cO = *(*int32)(unsafe.Add(a, uint32(X)))
		Y = cO - 1
		*(*int32)(unsafe.Add(a, uint32(X))) = Y
		if Y != 0 {
		} else {
			cP = *(*int32)(unsafe.Add(a, uint32(l0)+2196))
			Z = cP - 4
			if Z == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, Z)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2116)) = 25837860
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2120)))
	if cQ&4 == 0 {
	} else {
		cR = *(*int32)(unsafe.Add(a, uint32(l0)+2132))
		aa = cR - 4
		cS = *(*int32)(unsafe.Add(a, uint32(aa)))
		ab = cS - 1
		*(*int32)(unsafe.Add(a, uint32(aa))) = ab
		if ab != 0 {
		} else {
			cT = *(*int32)(unsafe.Add(a, uint32(l0)+2132))
			ac = cT - 4
			if ac == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ac)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2052)) = 25837860
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2056)))
	if cU&4 == 0 {
	} else {
		cV = *(*int32)(unsafe.Add(a, uint32(l0)+2068))
		ad = cV - 4
		cW = *(*int32)(unsafe.Add(a, uint32(ad)))
		ae = cW - 1
		*(*int32)(unsafe.Add(a, uint32(ad))) = ae
		if ae != 0 {
		} else {
			cX = *(*int32)(unsafe.Add(a, uint32(l0)+2068))
			af = cX - 4
			if af == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, af)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1988)) = 25837860
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1992)))
	if cY&4 == 0 {
	} else {
		cZ = *(*int32)(unsafe.Add(a, uint32(l0)+2004))
		ag = cZ - 4
		c0 = *(*int32)(unsafe.Add(a, uint32(ag)))
		ah = c0 - 1
		*(*int32)(unsafe.Add(a, uint32(ag))) = ah
		if ah != 0 {
		} else {
			c1 = *(*int32)(unsafe.Add(a, uint32(l0)+2004))
			ai = c1 - 4
			if ai == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ai)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1924)) = 25837860
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1928)))
	if c2&4 == 0 {
	} else {
		c3 = *(*int32)(unsafe.Add(a, uint32(l0)+1940))
		aj = c3 - 4
		c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
		ak = c4 - 1
		*(*int32)(unsafe.Add(a, uint32(aj))) = ak
		if ak != 0 {
		} else {
			c5 = *(*int32)(unsafe.Add(a, uint32(l0)+1940))
			al = c5 - 4
			if al == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, al)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1860)) = 25837860
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1864)))
	if c6&4 == 0 {
	} else {
		c7 = *(*int32)(unsafe.Add(a, uint32(l0)+1876))
		am = c7 - 4
		c8 = *(*int32)(unsafe.Add(a, uint32(am)))
		an = c8 - 1
		*(*int32)(unsafe.Add(a, uint32(am))) = an
		if an != 0 {
		} else {
			c9 = *(*int32)(unsafe.Add(a, uint32(l0)+1876))
			ao = c9 - 4
			if ao == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ao)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1796)) = 25837860
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1800)))
	if da&4 == 0 {
	} else {
		db = *(*int32)(unsafe.Add(a, uint32(l0)+1812))
		ap = db - 4
		dc = *(*int32)(unsafe.Add(a, uint32(ap)))
		aq = dc - 1
		*(*int32)(unsafe.Add(a, uint32(ap))) = aq
		if aq != 0 {
		} else {
			dd = *(*int32)(unsafe.Add(a, uint32(l0)+1812))
			ar = dd - 4
			if ar == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ar)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1732)) = 25837860
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1736)))
	if de&4 == 0 {
	} else {
		df = *(*int32)(unsafe.Add(a, uint32(l0)+1748))
		as = df - 4
		dg = *(*int32)(unsafe.Add(a, uint32(as)))
		at = dg - 1
		*(*int32)(unsafe.Add(a, uint32(as))) = at
		if at != 0 {
		} else {
			dh = *(*int32)(unsafe.Add(a, uint32(l0)+1748))
			au = dh - 4
			if au == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, au)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1668)) = 25837860
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1672)))
	if di&4 == 0 {
	} else {
		dj = *(*int32)(unsafe.Add(a, uint32(l0)+1684))
		av = dj - 4
		dk = *(*int32)(unsafe.Add(a, uint32(av)))
		aw = dk - 1
		*(*int32)(unsafe.Add(a, uint32(av))) = aw
		if aw != 0 {
		} else {
			dl = *(*int32)(unsafe.Add(a, uint32(l0)+1684))
			ax = dl - 4
			if ax == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ax)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1604)) = 25837860
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1608)))
	if dm&4 == 0 {
	} else {
		dn = *(*int32)(unsafe.Add(a, uint32(l0)+1620))
		ay = dn - 4
		do = *(*int32)(unsafe.Add(a, uint32(ay)))
		az = do - 1
		*(*int32)(unsafe.Add(a, uint32(ay))) = az
		if az != 0 {
		} else {
			dp = *(*int32)(unsafe.Add(a, uint32(l0)+1620))
			aA = dp - 4
			if aA == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aA)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1540)) = 25837860
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1544)))
	if dq&4 == 0 {
	} else {
		dr = *(*int32)(unsafe.Add(a, uint32(l0)+1556))
		aB = dr - 4
		ds = *(*int32)(unsafe.Add(a, uint32(aB)))
		aC = ds - 1
		*(*int32)(unsafe.Add(a, uint32(aB))) = aC
		if aC != 0 {
		} else {
			dt = *(*int32)(unsafe.Add(a, uint32(l0)+1556))
			aD = dt - 4
			if aD == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aD)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1476)) = 25837860
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1480)))
	if du&4 == 0 {
	} else {
		dv = *(*int32)(unsafe.Add(a, uint32(l0)+1492))
		aE = dv - 4
		dw = *(*int32)(unsafe.Add(a, uint32(aE)))
		aF = dw - 1
		*(*int32)(unsafe.Add(a, uint32(aE))) = aF
		if aF != 0 {
		} else {
			dx = *(*int32)(unsafe.Add(a, uint32(l0)+1492))
			aG = dx - 4
			if aG == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aG)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1412)) = 25837860
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1416)))
	if dy&4 == 0 {
	} else {
		dz = *(*int32)(unsafe.Add(a, uint32(l0)+1428))
		aH = dz - 4
		dA = *(*int32)(unsafe.Add(a, uint32(aH)))
		aI = dA - 1
		*(*int32)(unsafe.Add(a, uint32(aH))) = aI
		if aI != 0 {
		} else {
			dB = *(*int32)(unsafe.Add(a, uint32(l0)+1428))
			aJ = dB - 4
			if aJ == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aJ)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1348)) = 25837860
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1352)))
	if dC&4 == 0 {
	} else {
		dD = *(*int32)(unsafe.Add(a, uint32(l0)+1364))
		aK = dD - 4
		dE = *(*int32)(unsafe.Add(a, uint32(aK)))
		aL = dE - 1
		*(*int32)(unsafe.Add(a, uint32(aK))) = aL
		if aL != 0 {
		} else {
			dF = *(*int32)(unsafe.Add(a, uint32(l0)+1364))
			aM = dF - 4
			if aM == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aM)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1284)) = 25837860
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1288)))
	if dG&4 == 0 {
	} else {
		dH = *(*int32)(unsafe.Add(a, uint32(l0)+1300))
		aN = dH - 4
		dI = *(*int32)(unsafe.Add(a, uint32(aN)))
		aO = dI - 1
		*(*int32)(unsafe.Add(a, uint32(aN))) = aO
		if aO != 0 {
		} else {
			dJ = *(*int32)(unsafe.Add(a, uint32(l0)+1300))
			aP = dJ - 4
			if aP == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aP)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1220)) = 25837860
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1224)))
	if dK&4 == 0 {
	} else {
		dL = *(*int32)(unsafe.Add(a, uint32(l0)+1236))
		aQ = dL - 4
		dM = *(*int32)(unsafe.Add(a, uint32(aQ)))
		aR = dM - 1
		*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
		if aR != 0 {
		} else {
			dN = *(*int32)(unsafe.Add(a, uint32(l0)+1236))
			aS = dN - 4
			if aS == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aS)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1156)) = 25837860
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1160)))
	if dO&4 == 0 {
	} else {
		dP = *(*int32)(unsafe.Add(a, uint32(l0)+1172))
		aT = dP - 4
		dQ = *(*int32)(unsafe.Add(a, uint32(aT)))
		aU = dQ - 1
		*(*int32)(unsafe.Add(a, uint32(aT))) = aU
		if aU != 0 {
		} else {
			dR = *(*int32)(unsafe.Add(a, uint32(l0)+1172))
			aV = dR - 4
			if aV == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aV)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1092)) = 25837860
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1096)))
	if dS&4 == 0 {
	} else {
		dT = *(*int32)(unsafe.Add(a, uint32(l0)+1108))
		aW = dT - 4
		dU = *(*int32)(unsafe.Add(a, uint32(aW)))
		aX = dU - 1
		*(*int32)(unsafe.Add(a, uint32(aW))) = aX
		if aX != 0 {
		} else {
			dV = *(*int32)(unsafe.Add(a, uint32(l0)+1108))
			aY = dV - 4
			if aY == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aY)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1028)) = 25837860
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if dW&4 == 0 {
	} else {
		dX = *(*int32)(unsafe.Add(a, uint32(l0)+1044))
		aZ = dX - 4
		dY = *(*int32)(unsafe.Add(a, uint32(aZ)))
		a0 = dY - 1
		*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
		if a0 != 0 {
		} else {
			dZ = *(*int32)(unsafe.Add(a, uint32(l0)+1044))
			a1 = dZ - 4
			if a1 == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, a1)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+964)) = 25837860
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+968)))
	if d0&4 == 0 {
	} else {
		d1 = *(*int32)(unsafe.Add(a, uint32(l0)+980))
		a2 = d1 - 4
		d2 = *(*int32)(unsafe.Add(a, uint32(a2)))
		a3 = d2 - 1
		*(*int32)(unsafe.Add(a, uint32(a2))) = a3
		if a3 != 0 {
		} else {
			d3 = *(*int32)(unsafe.Add(a, uint32(l0)+980))
			a4 = d3 - 4
			if a4 == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, a4)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+900)) = 25837860
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+904)))
	if d4&4 == 0 {
	} else {
		d5 = *(*int32)(unsafe.Add(a, uint32(l0)+916))
		a5 = d5 - 4
		d6 = *(*int32)(unsafe.Add(a, uint32(a5)))
		a6 = d6 - 1
		*(*int32)(unsafe.Add(a, uint32(a5))) = a6
		if a6 != 0 {
		} else {
			d7 = *(*int32)(unsafe.Add(a, uint32(l0)+916))
			a7 = d7 - 4
			if a7 == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, a7)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = 25837860
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+840)))
	if d8&4 == 0 {
	} else {
		d9 = *(*int32)(unsafe.Add(a, uint32(l0)+852))
		a8 = d9 - 4
		ea = *(*int32)(unsafe.Add(a, uint32(a8)))
		a9 = ea - 1
		*(*int32)(unsafe.Add(a, uint32(a8))) = a9
		if a9 != 0 {
		} else {
			eb = *(*int32)(unsafe.Add(a, uint32(l0)+852))
			ba = eb - 4
			if ba == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ba)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+772)) = 25837860
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+776)))
	if ec&4 == 0 {
	} else {
		ed = *(*int32)(unsafe.Add(a, uint32(l0)+788))
		bb = ed - 4
		ee = *(*int32)(unsafe.Add(a, uint32(bb)))
		bc = ee - 1
		*(*int32)(unsafe.Add(a, uint32(bb))) = bc
		if bc != 0 {
		} else {
			ef = *(*int32)(unsafe.Add(a, uint32(l0)+788))
			bd = ef - 4
			if bd == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bd)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+708)) = 25837860
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+712)))
	if eg&4 == 0 {
	} else {
		eh = *(*int32)(unsafe.Add(a, uint32(l0)+724))
		be = eh - 4
		ei = *(*int32)(unsafe.Add(a, uint32(be)))
		bf = ei - 1
		*(*int32)(unsafe.Add(a, uint32(be))) = bf
		if bf != 0 {
		} else {
			ej = *(*int32)(unsafe.Add(a, uint32(l0)+724))
			bg = ej - 4
			if bg == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bg)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = 25837860
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+648)))
	if ek&4 == 0 {
	} else {
		el = *(*int32)(unsafe.Add(a, uint32(l0)+660))
		bh = el - 4
		em = *(*int32)(unsafe.Add(a, uint32(bh)))
		bi = em - 1
		*(*int32)(unsafe.Add(a, uint32(bh))) = bi
		if bi != 0 {
		} else {
			en = *(*int32)(unsafe.Add(a, uint32(l0)+660))
			bj = en - 4
			if bj == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bj)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+580)) = 25837860
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+584)))
	if eo&4 == 0 {
	} else {
		ep = *(*int32)(unsafe.Add(a, uint32(l0)+596))
		bk = ep - 4
		eq = *(*int32)(unsafe.Add(a, uint32(bk)))
		bl = eq - 1
		*(*int32)(unsafe.Add(a, uint32(bk))) = bl
		if bl != 0 {
		} else {
			er = *(*int32)(unsafe.Add(a, uint32(l0)+596))
			bm = er - 4
			if bm == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bm)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = 25837860
	es = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+520)))
	if es&4 == 0 {
	} else {
		et = *(*int32)(unsafe.Add(a, uint32(l0)+532))
		bn = et - 4
		eu = *(*int32)(unsafe.Add(a, uint32(bn)))
		bo = eu - 1
		*(*int32)(unsafe.Add(a, uint32(bn))) = bo
		if bo != 0 {
		} else {
			ev = *(*int32)(unsafe.Add(a, uint32(l0)+532))
			bp = ev - 4
			if bp == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bp)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = 25837860
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+456)))
	if ew&4 == 0 {
	} else {
		ex = *(*int32)(unsafe.Add(a, uint32(l0)+468))
		bq = ex - 4
		ey = *(*int32)(unsafe.Add(a, uint32(bq)))
		br = ey - 1
		*(*int32)(unsafe.Add(a, uint32(bq))) = br
		if br != 0 {
		} else {
			ez = *(*int32)(unsafe.Add(a, uint32(l0)+468))
			bs = ez - 4
			if bs == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bs)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 25837860
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+392)))
	if eA&4 == 0 {
	} else {
		eB = *(*int32)(unsafe.Add(a, uint32(l0)+404))
		bt = eB - 4
		eC = *(*int32)(unsafe.Add(a, uint32(bt)))
		bu = eC - 1
		*(*int32)(unsafe.Add(a, uint32(bt))) = bu
		if bu != 0 {
		} else {
			eD = *(*int32)(unsafe.Add(a, uint32(l0)+404))
			bv = eD - 4
			if bv == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bv)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = 25837860
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+328)))
	if eE&4 == 0 {
	} else {
		eF = *(*int32)(unsafe.Add(a, uint32(l0)+340))
		bw = eF - 4
		eG = *(*int32)(unsafe.Add(a, uint32(bw)))
		bx = eG - 1
		*(*int32)(unsafe.Add(a, uint32(bw))) = bx
		if bx != 0 {
		} else {
			eH = *(*int32)(unsafe.Add(a, uint32(l0)+340))
			by = eH - 4
			if by == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, by)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 25837860
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+264)))
	if eI&4 == 0 {
	} else {
		eJ = *(*int32)(unsafe.Add(a, uint32(l0)+276))
		bz = eJ - 4
		eK = *(*int32)(unsafe.Add(a, uint32(bz)))
		bA = eK - 1
		*(*int32)(unsafe.Add(a, uint32(bz))) = bA
		if bA != 0 {
		} else {
			eL = *(*int32)(unsafe.Add(a, uint32(l0)+276))
			bB = eL - 4
			if bB == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bB)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = 25837860
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	if eM&4 == 0 {
	} else {
		eN = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		bC = eN - 4
		eO = *(*int32)(unsafe.Add(a, uint32(bC)))
		bD = eO - 1
		*(*int32)(unsafe.Add(a, uint32(bC))) = bD
		if bD != 0 {
		} else {
			eP = *(*int32)(unsafe.Add(a, uint32(l0)+212))
			bE = eP - 4
			if bE == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bE)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 25837860
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if eQ&4 == 0 {
	} else {
		eR = *(*int32)(unsafe.Add(a, uint32(l0)+148))
		bF = eR - 4
		eS = *(*int32)(unsafe.Add(a, uint32(bF)))
		bG = eS - 1
		*(*int32)(unsafe.Add(a, uint32(bF))) = bG
		if bG != 0 {
		} else {
			eT = *(*int32)(unsafe.Add(a, uint32(l0)+148))
			bH = eT - 4
			if bH == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bH)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 25837860
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if eU&4 == 0 {
	} else {
		eV = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		bI = eV - 4
		eW = *(*int32)(unsafe.Add(a, uint32(bI)))
		bJ = eW - 1
		*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
		if bJ != 0 {
		} else {
			eX = *(*int32)(unsafe.Add(a, uint32(l0)+84))
			bK = eX - 4
			if bK == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bK)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if eY&4 == 0 {
	} else {
		eZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bL = eZ - 4
		e0 = *(*int32)(unsafe.Add(a, uint32(bL)))
		bM = e0 - 1
		*(*int32)(unsafe.Add(a, uint32(bL))) = bM
		if bM != 0 {
		} else {
			e1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			bN = e1 - 4
			if bN == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bN)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, e8, c, e9, fa, fb, b6, b7, s, af, aS, d, aT, t, fc, b8 int32
	var b9, fd, u, aU, ab, ca, fe, cb, ff, fg, aV, fh, fi, fj, fk, fl int32
	var cc, cd, fm, fn, fo, fp, ce, fq, fr, fs, F, cf, ft, V, aW, ag int32
	var W, aX, aY, aZ, fu, fv, cg, ch, a0, a1, a2, fw, fx, ci, cj, a3 int32
	var a4, ck, fy, fz, fA, fB, fC, r, fD, ac, a5, v, fE, cl, cm, fF int32
	var w, a6, ad, cn, fG, co, fH, fI, a7, fJ, fK, fL, fM, fN, cp, cq int32
	var fO, fP, fQ, fR, cr, fS, fT, cs, h, ah, fU, x, a8, fV, a9, fW int32
	var ba, ct, bb, bc, cu, fX, cv, cw, cx, cy, cz, cA, cB, y, z, cC int32
	var fY, cD, fZ, cE, f0, cF, f1, ai, f2, f3, f4, f5, cG, cH, cI, f6 int32
	var f7, f8, cJ, f9, cK, ga, cL, gb, cM, gc, gd, n, cN, cO, cP, aj int32
	var K, bd, ge, cQ, cR, gf, gg, cS, cT, be, C, cU, e, gh, cV, ak int32
	var gi, cW, bf, cX, al, cY, cZ, gj, gk, am, an, gl, k, bg, c0, bh int32
	var c1, c2, bi, c3, bj, c4, c5, bk, c6, c7, bl, c8, c9, bm, da, G int32
	var L, H, ae, gm, bn, ao, ap, bo, db, bp, dc, dd, bq, aq, br, ar int32
	var de, df, dg, bs, bt, as, dh, bu, di, dj, bv, I, N, dk, gn, o int32
	var gp, dl, gq, gr, gs, dm, dn, at, gt, do, bw, dp, au, dq, gu, gv int32
	var gw, gx, O, bx, dr, by, bz, bA, av, ds, bB, bC, gy, dt, du, bD int32
	var dv, dw, bE, dx, dy, bF, dz, P, X, aw, dA, dB, dC, bG, dD, dE int32
	var bH, ax, dF, bI, ay, az, bJ, dG, dH, dI, dJ, gz, p, gA, dK, gB int32
	var gC, gD, dL, dM, aA, gE, dN, bK, dO, aB, dP, gF, gG, gH, gI, dQ int32
	var aC, gJ, dR, bL, dS, aD, dT, dU, gK, gL, gM, gN, gO, gP, gQ, i int32
	var Y, dV, gR, D, Q, R, gS, gT, gU, bM, dW, dX, gV, bN, dY, gW int32
	var aE, aF, dZ, gX, bO, d0, gY, aG, aH, d1, gZ, f, S, bP, d2, d3 int32
	var bQ, d4, d5, g0, g1, d6, g2, d7, g3, d8, bR, d9, ea, g4, bS, eb int32
	var g5, aI, aJ, ec, g6, bT, ed, g7, aK, aL, ee, g8, l, T, bU, ef int32
	var eg, bV, eh, ei, aM, g9, ha, ej, hb, ek, hc, el, hd, he, hf, hg int32
	var bW, em, en, hh, bX, eo, hi, bY, aN, ep, hj, bZ, eq, hk, b0, aO int32
	var er, hl, g, U, b1, es, et, b2, eu, ev, hm, hn, ew, ho, ex, hp int32
	var ey, A, q, ez, Z, eA, hq, eB, aP, hr, hs, ht, hu, eC, hv, eD int32
	var hw, eE, hx, hy, eF, hz, eG, hA, eH, J, hB, hC, eI, hD, eJ, hE int32
	var eK, hF, hG, eL, hH, eM, hI, eN, hJ, hK, eO, hL, eP, hM, eQ, hN int32
	var hO, eR, hP, eS, hQ, eT, j, eU, hR, hS, hT, b3, b4, hU, hV, hW int32
	var hX, eV, hY, eW, hZ, eX, h0, h1, eY, h2, eZ, h3, e0, h4, h5, E int32
	var h6, aa, h7, h8, e1, h9, e2, B, ia, ib, e3, ic, e4, id, e5, ie int32
	var e6, aQ int32
	var e7, b5, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it int64
	var iu, iv int64
	_, _, _, _, _ = fh, fk, fJ, fM, h8
	aR = 0
	e8 = m.G0
	c = e8 - 528
	m.G0 = c
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aR < e9 {
		aQ = aR
		goto j
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch fa {
	case 0:
		s = 8637602
		goto p
	case 1:
		goto af
	case 2:
		goto ag
	default:
	}
H:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = c + 528
	m.StepsLeft = b
	return aQ
d:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25837860
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ia&4 == 0 {
		goto q
	}
	ib = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e3 = ib - 4
	ic = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = ic - 1
	*(*int32)(unsafe.Add(a, uint32(e3))) = e4
	if e4 != 0 {
		goto q
	}
	id = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e5 = id - 4
	if e5 == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, e5)
	a = m.M
	b = m.StepsLeft
q:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if ie == 0 {
		aQ = B
		goto j
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if e6 == 25542640 {
		aQ = B
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, e6)
	a = m.M
	b = m.StepsLeft
	aQ = B
	goto j
g:
	eU = 0
	hR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if eU < hR {
		B = eU
		goto d
	}
	hS = *(*int32)(unsafe.Add(a, _consts[36]))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	m.StepsLeft = b - 1
	b3 = Fn8593(m, hT, h)
	a = m.M
	b = m.StepsLeft
	if b3 != 0 {
		goto ah
	}
	h4 = *(*int32)(unsafe.Add(a, _consts[36]))
	h5 = m.G0
	E = h5 - 32
	m.G0 = E
	h6 = *(*int32)(unsafe.Add(a, uint32(h4)))
	m.StepsLeft = b - 1
	aa = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = j
	m.StepsLeft = b - 1
	Fn8594(m, E+28, h6, E+16, E+12, 3, l2)
	a = m.M
	b = m.StepsLeft
	m.G0 = E + 32
	e1 = 0
	h9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h9 <= e1 {
		goto ak
	}
	e2 = e1
al:
	B = e2
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 25885372
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+376)))
	if hB&4 == 0 {
		goto r
	}
	hC = *(*int32)(unsafe.Add(a, uint32(c)+388))
	eI = hC - 4
	hD = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = hD - 1
	*(*int32)(unsafe.Add(a, uint32(eI))) = eJ
	if eJ != 0 {
		goto r
	}
	hE = *(*int32)(unsafe.Add(a, uint32(c)+388))
	eK = hE - 4
	if eK == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, eK)
	a = m.M
	b = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = 25837860
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+312)))
	if hF&4 == 0 {
		goto s
	}
	hG = *(*int32)(unsafe.Add(a, uint32(c)+324))
	eL = hG - 4
	hH = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = hH - 1
	*(*int32)(unsafe.Add(a, uint32(eL))) = eM
	if eM != 0 {
		goto s
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)+324))
	eN = hI - 4
	if eN == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, eN)
	a = m.M
	b = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 25837860
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+248)))
	if hJ&4 == 0 {
		goto t
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c)+260))
	eO = hK - 4
	hL = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = hL - 1
	*(*int32)(unsafe.Add(a, uint32(eO))) = eP
	if eP != 0 {
		goto t
	}
	hM = *(*int32)(unsafe.Add(a, uint32(c)+260))
	eQ = hM - 4
	if eQ == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, eQ)
	a = m.M
	b = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 25837860
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+184)))
	if hN&4 == 0 {
		j = J
		goto g
	}
	hO = *(*int32)(unsafe.Add(a, uint32(c)+196))
	eR = hO - 4
	hP = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = hP - 1
	*(*int32)(unsafe.Add(a, uint32(eR))) = eS
	if eS != 0 {
		j = J
		goto g
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+196))
	eT = hQ - 4
	if eT == 25542640 {
		j = J
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, eT)
	a = m.M
	b = m.StepsLeft
	j = J
	goto g
u:
	Q = c + 372
	R = c + 180
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch gS - 101 {
	case 0:
		goto am
	default:
	case 3:
		goto an
	case 4:
		goto ao
	}
e:
	m.StepsLeft = b - 1
	A = Fn1061(m, 140)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto ap
	}
	q = 0
a:
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = q
	ez = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q|base.B2i32(0 < ez) != 0 {
		eB = ez
		aP = q
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
J:
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = 25837860
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(i)+80)))
	if ht&4 == 0 {
		goto v
	}
	hu = *(*int32)(unsafe.Add(a, uint32(i)+92))
	eC = hu - 4
	hv = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = hv - 1
	*(*int32)(unsafe.Add(a, uint32(eC))) = eD
	if eD != 0 {
		goto v
	}
	hw = *(*int32)(unsafe.Add(a, uint32(i)+92))
	eE = hw - 4
	if eE == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, eE)
	a = m.M
	b = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 25837860
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if hx&4 == 0 {
		goto w
	}
	hy = *(*int32)(unsafe.Add(a, uint32(i)+24))
	eF = hy - 4
	hz = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = hz - 1
	*(*int32)(unsafe.Add(a, uint32(eF))) = eG
	if eG != 0 {
		goto w
	}
	hA = *(*int32)(unsafe.Add(a, uint32(i)+24))
	eH = hA - 4
	if eH == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, eH)
	a = m.M
	b = m.StepsLeft
w:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	J = C
	goto h
aq:
	D = l0 + 5
	goto u
p:
	m.StepsLeft = b - 1
	af = Fn1018(m, s)
	a = m.M
	b = m.StepsLeft
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 97
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(aS)
	d = c + 88
	aT = m.G0
	t = aT + -64
	m.G0 = t
	fc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aS < fc {
		goto b
	}
	b8 = 0
	if s|base.B2i32(af == b8) != 0 {
		goto ar
	}
	b9 = b8
as:
	if b9 == 0 {
		goto at
	}
	if af < 0 {
		goto au
	}
	u = af
av:
	if u <= 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ca = aU + ab
	if ca == s {
		goto aw
	}
	if base.B2i32(uint32(s) < uint32(aU))|base.B2i32(uint32(ca) <= uint32(s)) != 0 {
		goto K
	}
	fg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u < fg-ab {
		goto K
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(t)+60)) = aV
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aT + -47
	m.StepsLeft = b - 1
	fh = Fn8440(m, aT+-56, s, u, l2)
	a = m.M
	b = m.StepsLeft
	fi = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(t)+60))
	m.StepsLeft = b - 1
	fk = Fn8440(m, d, fi, fj, l2)
	a = m.M
	b = m.StepsLeft
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if fl == aV {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if cc == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, cc)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = t - -64
	fs = *(*int32)(unsafe.Add(a, uint32(c)+140))
	F = fs + 2
	cf = 0
	ft = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cf < ft {
		a3 = cf
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F <= V {
		a3 = 1
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ag = aW + 1
	W = F + V
	if base.B2i32(W <= F)|base.B2i32(W <= 0) != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	aX = Fn1061(m, W)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		goto L
	}
	if aW < 0 {
		goto M
	}
	if ag < V {
		goto ax
	}
	aY = V
ay:
	if aY < W {
		goto az
	}
	aZ = W
aA:
	if aZ == 0 {
		goto M
	}
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, aX, fu, aZ)
M:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if fv == 0 {
		goto N
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if cg == 25542640 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, cg)
	a = m.M
	b = m.StepsLeft
N:
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ch)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	a4 = ch
O:
	if a4 != 0 {
		goto aB
	}
aC:
	r = c + 88
	if l1 != 0 {
		goto aD
	}
	ac = 0
aE:
	a5 = m.G0
	v = a5 + -64
	m.G0 = v
	fE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < fE {
		goto c
	}
	cl = 0
	if l1|base.B2i32(ac == cl) != 0 {
		goto aF
	}
	cm = cl
aG:
	if cm == 0 {
		goto aH
	}
	if ac < 0 {
		goto aI
	}
	w = ac
aJ:
	if w <= 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+52))
	cn = a6 + ad
	if cn == l1 {
		goto aK
	}
	if base.B2i32(uint32(l1) < uint32(a6))|base.B2i32(uint32(cn) <= uint32(l1)) != 0 {
		goto P
	}
	fI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if w < fI-ad {
		goto P
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(v)+60)) = a7
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = a5 + -47
	m.StepsLeft = b - 1
	fJ = Fn8440(m, a5+-56, l1, w, l2)
	a = m.M
	b = m.StepsLeft
	fK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(v)+60))
	m.StepsLeft = b - 1
	fM = Fn8440(m, r, fK, fL, l2)
	a = m.M
	b = m.StepsLeft
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if fN == a7 {
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if cp == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, cp)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = v - -64
	cs = 0
	h = c + 24
	ah = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fU = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(fU)
	*(*int32)(unsafe.Add(a, uint32(h))) = 25837860
	if ah != 0 {
		goto aL
	}
y:
	cM = *(*int32)(unsafe.Add(a, _consts[36]))
	if cM != 0 {
		goto aM
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gd {
		B = cs
		goto d
	}
	m.StepsLeft = b - 1
	n = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	B = cs
	goto d
af:
	s = l0 + 19
	goto p
ag:
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	if b6 != 0 {
		goto aO
	}
	b7 = 8637602
aP:
	s = b7
	goto p
aO:
	b7 = b6
	goto aP
ar:
	b9 = base.B2i32(-1 <= af)
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
au:
	m.StepsLeft = b - 1
	fd = Fn1018(m, s)
	a = m.M
	b = m.StepsLeft
	u = fd
	goto av
aw:
	fe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(fe-ab <= u) {
		cb = u + ab
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = cb
		ff = 0
		*(*uint8)(unsafe.Add(a, uint32(cb+aU))) = uint8(ff)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto b
K:
	cd = 0
	m.StepsLeft = b - 1
	fm = Fn8438(m, d, u+ab+1, cd, l2)
	a = m.M
	b = m.StepsLeft
	if fm == cd {
		goto b
	}
	if u != 0 {
		goto aQ
	}
aR:
	fp = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ce = fp + u
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ce
	fq = *(*int32)(unsafe.Add(a, uint32(d)))
	fr = 0
	*(*uint8)(unsafe.Add(a, uint32(fq+ce))) = uint8(fr)
	goto b
aQ:
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	fo = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryCopy(m, fn+fo, s, u)
	goto aR
x:
	a4 = a3
	goto O
L:
	if F <= 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	a0 = Fn1061(m, F)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		goto Q
	}
	if aW < 0 {
		goto R
	}
	if ag < V {
		goto aS
	}
	a1 = V
aT:
	if a1 < F {
		goto aU
	}
	a2 = F
aV:
	if a2 == 0 {
		goto R
	}
	fw = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, a0, fw, a2)
R:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if fx == 0 {
		goto S
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if ci == 25542640 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, ci)
	a = m.M
	b = m.StepsLeft
S:
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(cj)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	a4 = cj
	goto O
ax:
	aY = ag
	goto ay
az:
	aZ = aY
	goto aA
Q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	a3 = 0
	goto x
aS:
	a1 = ag
	goto aT
aU:
	a2 = a1
	goto aV
aB:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ck + 1
	fy = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fz = 58
	*(*uint8)(unsafe.Add(a, uint32(ck+fy))) = uint8(fz)
	fA = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+140))
	fC = 0
	*(*uint8)(unsafe.Add(a, uint32(fA+fB))) = uint8(fC)
	goto aC
aD:
	m.StepsLeft = b - 1
	fD = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	ac = fD
	goto aE
aF:
	cm = base.B2i32(-1 <= ac)
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
aI:
	m.StepsLeft = b - 1
	fF = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	w = fF
	goto aJ
aK:
	fG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if !(fG-ad <= w) {
		co = w + ad
		*(*int32)(unsafe.Add(a, uint32(r)+52)) = co
		fH = 0
		*(*uint8)(unsafe.Add(a, uint32(co+a6))) = uint8(fH)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto c
P:
	cq = 0
	m.StepsLeft = b - 1
	fO = Fn8438(m, r, w+ad+1, cq, l2)
	a = m.M
	b = m.StepsLeft
	if fO == cq {
		goto c
	}
	if w != 0 {
		goto aW
	}
aX:
	fR = *(*int32)(unsafe.Add(a, uint32(r)+52))
	cr = fR + w
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = cr
	fS = *(*int32)(unsafe.Add(a, uint32(r)))
	fT = 0
	*(*uint8)(unsafe.Add(a, uint32(fS+cr))) = uint8(fT)
	goto c
aW:
	fP = *(*int32)(unsafe.Add(a, uint32(r)))
	fQ = *(*int32)(unsafe.Add(a, uint32(r)+52))
	base.MemoryCopy(m, fP+fQ, l1, w)
	goto aX
aL:
	m.StepsLeft = b - 1
	x = Fn1018(m, ah)
	a = m.M
	b = m.StepsLeft
	a8 = 0
	m.StepsLeft = b - 1
	fV = Fn8754(m, h, x, x, a8, a8, a8)
	a = m.M
	b = m.StepsLeft
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if fV != 0 {
		goto aY
	}
	if a9&4 == 0 {
		goto z
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cJ = f8 - 4
	f9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = f9 - 1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	if cK != 0 {
		goto z
	}
	ga = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cL = ga - 4
	if cL == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, cL)
	a = m.M
	b = m.StepsLeft
z:
	gb = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(gb)
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	goto y
aY:
	if 0 < x {
		goto aZ
	}
	cI = a9
a0:
	f6 = cI&31 | x<<5
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(f6)
	goto y
a1:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	f7 = cH | 65504
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(f7)
	goto y
aZ:
	fW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if a9&2 != 0 {
		goto a2
	}
	ba = fW
a3:
	ct = x & 7
	if ct == 0 {
		goto a4
	}
	bb = ah
	bc = ba
	cu = ct
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	*(*uint16)(unsafe.Add(a, uint32(bc))) = uint16(fX)
	cv = bc + 2
	cw = 1
	cx = bb + cw
	cy = cu - cw
	if cy != 0 {
		bb = cx
		bc = cv
		cu = cy
		goto a5
	}
	cz = cx
	cA = cv
	cB = x & -8
a6:
	if 8 <= uint32(x) {
		goto a7
	}
a8:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if 1023 < uint32(x) {
		goto a1
	}
	cI = cH
	goto a0
a2:
	ba = c + 30
	goto a3
a4:
	cz = ah
	cA = ba
	cB = x
	goto a6
a7:
	y = cz
	z = cA
	cC = cB + 8
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(fY)
	cD = 2
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	*(*uint16)(unsafe.Add(a, uint32(z+cD))) = uint16(fZ)
	cE = 4
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(y+cD))))
	*(*uint16)(unsafe.Add(a, uint32(z+cE))) = uint16(f0)
	cF = 6
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	*(*uint16)(unsafe.Add(a, uint32(z+cF))) = uint16(f1)
	ai = 8
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(y+cE))))
	*(*uint16)(unsafe.Add(a, uint32(z+ai))) = uint16(f2)
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	*(*uint16)(unsafe.Add(a, uint32(z+10))) = uint16(f3)
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(y+cF))))
	*(*uint16)(unsafe.Add(a, uint32(z+12))) = uint16(f4)
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(y+7))))
	*(*uint16)(unsafe.Add(a, uint32(z+14))) = uint16(f5)
	cG = cC - ai
	if ai < cG {
		y = y + ai
		z = z + 16
		cC = cG
		goto a9
	}
	goto a8
T:
	m.StepsLeft = b - 1
	cR = Fn8593(m, cQ, h)
	a = m.M
	b = m.StepsLeft
	if cR != 0 {
		B = cR
		goto d
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch gf {
	case 0:
		be = 8637602
		goto A
	case 1:
		goto ba
	case 2:
		goto bb
	default:
		goto H
	}
aM:
	gc = *(*int32)(unsafe.Add(a, uint32(cM)))
	cQ = gc
	goto T
bc:
	bd = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = 1363
	*(*int32)(unsafe.Add(a, _consts[36])) = n
	*(*int32)(unsafe.Add(a, _consts[38])) = 5581
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bd
	*(*int64)(unsafe.Add(a, uint32(n)+36)) = 63
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 4771
	*(*int32)(unsafe.Add(a, uint32(n))) = cP
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 5582
	ge = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bd < ge {
		B = bd
		goto d
	}
	cQ = cP
	goto T
aN:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 4770
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4776
	cN = 4
	*(*uint16)(unsafe.Add(a, uint32(n)+52)) = uint16(cN)
	*(*int64)(unsafe.Add(a, uint32(n)+44)) = 1056964608
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 127
	m.StepsLeft = b - 1
	cO = Fn1061(m, 1524)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cO
	cP = n + cN
	aj = aR
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = aj + cO
	e7 = 2147483649
	*(*int64)(unsafe.Add(a, uint32(K))) = e7
	*(*int64)(unsafe.Add(a, uint32(K+8))) = -9223372032559808512
	*(*int64)(unsafe.Add(a, uint32(K+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(K+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(K+24))) = e7
	if 1487 < uint32(aj) {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(K+44))) = 0
	*(*int64)(unsafe.Add(a, uint32(K+36))) = 2147483649
	aj = aj + 48
	goto bd
A:
	C = 0
	m.StepsLeft = b - 1
	cU = Fn8848(m, C, C, be, C, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn8850(m, cU, 8469857, cU, l2)
	a = m.M
	b = m.StepsLeft
	gh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if C < gh {
		goto be
	}
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+436)) = b5
	am = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+376)) = uint16(am)
	an = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = an
	*(*uint16)(unsafe.Add(a, uint32(c)+312)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = an
	*(*uint16)(unsafe.Add(a, uint32(c)+248)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = an
	*(*uint16)(unsafe.Add(a, uint32(c)+184)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 25885372
	*(*int64)(unsafe.Add(a, uint32(c)+444)) = b5
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = b5
	gl = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+460)) = uint8(gl)
	k = c + 144
	bg = 24
	if (k^l1)&3 != 0 {
		goto bf
	}
	if l1&3 == 0 {
		goto bg
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(c0)
	if c0 == 0 {
		goto bh
	}
	bh = c + 145
	c1 = 23
	c2 = 0
	bi = l1 + 1
	if base.B2i32(bi&3 == c2)|0 == c2 {
		goto bi
	}
	G = c1
	L = bi
	H = bh
	ae = 1
k:
	if ae == 0 {
		bv = H
		goto U
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if gm == 0 {
		goto bj
	}
	if uint32(G) < 4 {
		aq = G
		br = L
		ar = H
		goto V
	}
	bn = G
	ao = L
	ap = H
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ao)))
	db = -2139062144
	if (16843008-bo|bo)&db != db {
		de = bn
		df = ao
		dg = ap
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bo
	bp = 4
	dc = ap + bp
	dd = ao + bp
	bq = bn - bp
	if 3 < uint32(bq) {
		bn = bq
		ao = dd
		ap = dc
		goto bk
	}
	aq = bq
	br = dd
	ar = dc
V:
	if aq == 0 {
		bv = ar
		goto U
	}
	de = aq
	df = br
	dg = ar
bl:
	bs = de
	bt = df
	as = dg
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(dh)
	if dh == 0 {
		goto bn
	}
	bu = 1
	di = as + bu
	dj = bs - bu
	if dj != 0 {
		bs = dj
		bt = bt + bu
		as = di
		goto bm
	}
	bv = di
U:
	I = 0
	N = bv
f:
	if I != 0 {
		goto bo
	}
bp:
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+24)) = uint8(dk)
	gn = m.G0
	o = gn - 144
	m.G0 = o
	gp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dk < gp {
		goto l
	}
	if k == 0 {
		goto bq
	}
	dl = o + 32
	base.MemoryFill(m, dl, int32(0), int32(112))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if gq != 0 {
		goto br
	}
	dm = e
bs:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, dm, o+12, c+176, l2)
	a = m.M
	b = m.StepsLeft
bt:
	dn = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if dn != 0 {
		goto bu
	}
bv:
	bw = *(*int32)(unsafe.Add(a, uint32(o)+40))
	dp = 0
	if base.B2i32(bw == dp)|base.B2i32(bw == 25542640) == dp {
		goto bw
	}
bx:
	au = *(*int32)(unsafe.Add(a, uint32(o)+48))
	dq = 0
	if base.B2i32(au == 25542640)|base.B2i32(au == dq)|base.B2i32(au == o+52) == dq {
		goto by
	}
bz:
	gu = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if gu != 19700503 {
		goto l
	}
	gv = *(*int32)(unsafe.Add(a, uint32(o)+132))
	if gv != 19641227 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, o+32)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = o + 144
	gw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gw {
		goto m
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+436)))
	if gx == 0 {
		goto m
	}
	O = c + 436
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if base.B2i32(bx == 0)|base.B2i32(bx != dr) != 0 {
		bB = bx
		bC = dr
		goto W
	}
	by = c + 145
	bz = c + 437
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if av == 0 {
		bB = av
		bC = bA
		goto W
	}
	ds = 1
	if av == bA {
		by = by + ds
		bz = bz + ds
		goto bB
	}
	bB = av
	bC = bA
W:
	if bB-bC == 0 {
		goto m
	}
	if (O^k)&3 != 0 {
		goto bC
	}
	if O&3 == 0 {
		P = O
		X = k
		goto n
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(dt)
	if dt == 0 {
		goto i
	}
	du = c + 145
	bD = c + 437
	if bD&3 == 0 {
		goto bD
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(dv)
	if dv == 0 {
		goto i
	}
	dw = c + 146
	bE = c + 438
	if bE&3 == 0 {
		goto bE
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	*(*uint8)(unsafe.Add(a, uint32(dw))) = uint8(dx)
	if dx == 0 {
		goto i
	}
	dy = c + 147
	bF = c + 439
	if bF&3 == 0 {
		goto bF
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(dz)
	if dz == 0 {
		goto i
	}
	P = c + 440
	X = c + 148
n:
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	dA = -2139062144
	if (16843008-aw|aw)&dA != dA {
		bI = P
		ay = aw
		az = X
		goto X
	}
	dB = P
	dC = aw
	bG = X
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dC
	dD = 4
	dE = bG + dD
	bH = dB + dD
	ax = *(*int32)(unsafe.Add(a, uint32(bH)))
	dF = -2139062144
	if (16843008-ax|ax)&dF == dF {
		dB = bH
		dC = ax
		bG = dE
		goto bG
	}
	bI = bH
	ay = ax
	az = dE
X:
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(ay)
	if ay&255 == 0 {
		goto i
	}
	bJ = bI + 1
	dG = az
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = 1
	dI = dG + dH
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	*(*uint8)(unsafe.Add(a, uint32(dI))) = uint8(dJ)
	if dJ != 0 {
		bJ = bJ + dH
		dG = dI
		goto bH
	}
i:
	gz = m.G0
	p = gz - 144
	m.G0 = p
	gA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gA {
		goto o
	}
	if k == 0 {
		goto bI
	}
	dK = p + 32
	base.MemoryFill(m, dK, int32(0), int32(112))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if gB != 0 {
		goto bJ
	}
	dL = e
bK:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, dL, p+12, c+176, l2)
	a = m.M
	b = m.StepsLeft
bL:
	dM = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if dM != 0 {
		goto bM
	}
bN:
	bK = *(*int32)(unsafe.Add(a, uint32(p)+40))
	dO = 0
	if base.B2i32(bK == dO)|base.B2i32(bK == 25542640) == dO {
		goto bO
	}
bP:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+48))
	dP = 0
	if base.B2i32(aB == 25542640)|base.B2i32(aB == dP)|base.B2i32(aB == p+52) == dP {
		goto bQ
	}
bR:
	gF = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if gF != 19700503 {
		goto o
	}
	gG = *(*int32)(unsafe.Add(a, uint32(p)+132))
	if gG != 19641227 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, p+32)
	a = m.M
	b = m.StepsLeft
o:
	m.G0 = p + 144
	gH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gH {
		goto m
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+436)))
	if gI != 0 {
		goto bA
	}
m:
	if e == 0 {
		goto B
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dQ != 0 {
		goto bS
	}
bT:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dS = 0
	if base.B2i32(bL == dS)|base.B2i32(bL == 25542640) == dS {
		goto bU
	}
bV:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dT = 0
	if base.B2i32(aD == 25542640)|base.B2i32(aD == dT)|base.B2i32(aD == e+20) == dT {
		goto bW
	}
bX:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = dU
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dU
	gK = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(e == 25542640)|base.B2i32(gK != 19700503) != 0 {
		goto B
	}
	gL = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if gL != 19641227 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
B:
	gM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gM {
		J = C
		goto h
	}
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+184)))
	if uint32(gN) < 32 {
		goto C
	}
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+248)))
	if uint32(gO) < 32 {
		goto C
	}
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+312)))
	if uint32(gP) < 32 {
		goto C
	}
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+376)))
	if 31 < uint32(gQ) {
		goto bY
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	J = C
	goto h
ba:
	be = l0 + 19
	goto A
bb:
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	if cS != 0 {
		goto bZ
	}
	cT = 8637602
b0:
	be = cT
	goto A
bZ:
	cT = cS
	goto b0
be:
	if e == 0 {
		goto D
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cV != 0 {
		goto b1
	}
b2:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cX = 0
	if base.B2i32(bf == cX)|base.B2i32(bf == 25542640) == cX {
		goto b3
	}
b4:
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cY = 0
	if base.B2i32(al == 25542640)|base.B2i32(al == cY)|base.B2i32(al == e+20) == cY {
		goto b5
	}
b6:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = cZ
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cZ
	gj = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(e == 25542640)|base.B2i32(gj != 19700503) != 0 {
		goto D
	}
	gk = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if gk != 19641227 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
D:
	j = C
	goto g
b1:
	ak = cV
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ak)+64))
	*(*int32)(unsafe.Add(a, uint32(ak)+64)) = gi - 1
	cW = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if cW != 0 {
		ak = cW
		goto b7
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
	goto b6
bf:
	aq = bg
	br = l1
	ar = k
	goto V
bg:
	G = bg
	L = l1
	H = k
	ae = 1
	goto k
bh:
	I = bg
	N = k
	goto f
bi:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(c3)
	if c3 == 0 {
		I = c1
		N = bh
		goto f
	}
	bj = c + 146
	c4 = 22
	c5 = 0
	bk = l1 + 2
	if base.B2i32(bk&3 == c5)|0 != c5 {
		G = c4
		L = bk
		H = bj
		ae = 1
		goto k
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(c6)
	if c6 == 0 {
		I = c4
		N = bj
		goto f
	}
	c7 = 3
	bl = c + 147
	c8 = 21
	c9 = 0
	bm = l1 + c7
	if base.B2i32(bm&c7 == c9)|0 != c9 {
		G = c8
		L = bm
		H = bl
		ae = 1
		goto k
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(da)
	if da == 0 {
		I = c8
		N = bl
		goto f
	}
	G = 20
	L = l1 + 4
	H = c + 148
	ae = 1
	goto k
bj:
	I = G
	N = H
	goto f
bn:
	I = bs
	N = as
	goto f
bo:
	base.MemoryFill(m, N, int32(0), I)
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto l
br:
	m.StepsLeft = b - 1
	gr = Fn8850(m, e, k, dl, l2)
	a = m.M
	b = m.StepsLeft
	gs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gs {
		goto bt
	}
	dm = gr
	goto bs
bu:
	at = dn
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = *(*int32)(unsafe.Add(a, uint32(at)+64))
	*(*int32)(unsafe.Add(a, uint32(at)+64)) = gt - 1
	do = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if do != 0 {
		at = do
		goto b8
	}
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
	goto bx
by:
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
	goto bz
bC:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bI = O
	ay = gy
	az = k
	goto X
bD:
	P = bD
	X = du
	goto n
bE:
	P = bE
	X = dw
	goto n
bF:
	P = bF
	X = dy
	goto n
bI:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto o
bJ:
	m.StepsLeft = b - 1
	gC = Fn8850(m, e, k, dK, l2)
	a = m.M
	b = m.StepsLeft
	gD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gD {
		goto bL
	}
	dL = gC
	goto bK
bM:
	aA = dM
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = gE - 1
	dN = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if dN != 0 {
		aA = dN
		goto b9
	}
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn1062(m, bK)
	a = m.M
	b = m.StepsLeft
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
	goto bR
bS:
	aC = dQ
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aC)+64))
	*(*int32)(unsafe.Add(a, uint32(aC)+64)) = gJ - 1
	dR = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if dR != 0 {
		aC = dR
		goto ca
	}
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn1062(m, bL)
	a = m.M
	b = m.StepsLeft
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	goto bX
bY:
	m.StepsLeft = b - 1
	i = Fn1061(m, 144)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto cb
	}
	Y = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(Y)
	dV = 25837860
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dV
	m.StepsLeft = b - 1
	Fn8545(m, i+4, c+244, Y, Y, l2)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(i)+80)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = dV
	m.StepsLeft = b - 1
	Fn8545(m, i+72, c+308, Y, Y, l2)
	a = m.M
	b = m.StepsLeft
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch gR {
	case 0:
		D = 8637602
		goto u
	case 1:
		goto aq
	case 2:
		goto cc
	default:
		goto H
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	J = C
	goto h
cc:
	D = l0 + 5
	goto u
I:
	if eB <= 0 {
		goto cd
	}
	if aP == 0 {
		goto J
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aP)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+4))
	m.StepsLeft = b - 1
	m.T0[hs].(func(*base.Module, int32))(m, aP)
	a = m.M
	b = m.StepsLeft
	goto J
ap:
	Z = 2
	*(*uint16)(unsafe.Add(a, uint32(A)+12)) = uint16(Z)
	eA = 25837860
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(A))) = 25885808
	m.StepsLeft = b - 1
	Fn8545(m, A+4, R, Z, Z, l2)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(A)+80)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = eA
	m.StepsLeft = b - 1
	Fn8545(m, A+72, Q, Z, Z, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = A
	hq = *(*int32)(unsafe.Add(a, uint32(l2)))
	eB = hq
	aP = A
	goto I
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25885872
	bW = 0
	em = int32(*(*uint16)(unsafe.Add(a, uint32(c)+184)))
	if em&1 != 0 {
		aN = bW
		goto Z
	}
	en = 0
	hh = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bX = base.I32_extend16_s(em)
	if bX < en {
		goto ce
	}
	eo = bX >> 5
cf:
	if eo != 8 {
		aN = en
		goto Z
	}
	hi = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if bX&2 != 0 {
		goto cg
	}
	bY = hi
ch:
	is = *(*int64)(unsafe.Add(a, uint32(bY)))
	it = *(*int64)(unsafe.Add(a, uint32(bY+8)))
	aN = base.B2i32(is^9007736128798843|(it^35184582550291925) == 0)
Z:
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(c)+376)))
	if ep&1 != 0 {
		aO = bW
		goto aa
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c)+380))
	bZ = base.I32_extend16_s(ep)
	if bZ < 0 {
		goto ci
	}
	eq = bZ >> 5
cj:
	if eq != 8 {
		aO = bW
		goto aa
	}
	hk = *(*int32)(unsafe.Add(a, uint32(c)+388))
	if bZ&2 != 0 {
		goto ck
	}
	b0 = hk
cl:
	iu = *(*int64)(unsafe.Add(a, uint32(b0)))
	iv = *(*int64)(unsafe.Add(a, uint32(b0+8)))
	aO = base.B2i32(iu^9007736128798843|(iv^35184582550291925) == 0)
aa:
	if aO|aN == 0 {
		goto e
	}
	er = 25885890
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = er
	hl = 296
	*(*uint16)(unsafe.Add(a, uint32(c)+468)) = uint16(hl)
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+476)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = er
	m.StepsLeft = b - 1
	g = Fn1061(m, 280)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		q = g
		goto a
	}
	U = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(U)
	b1 = 25837860
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(g))) = 25885808
	m.StepsLeft = b - 1
	Fn8545(m, g+4, R, U, U, l2)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(g)+80)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = b1
	m.StepsLeft = b - 1
	Fn8545(m, g+72, Q, U, U, l2)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(g)+152)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(g)+148)) = b1
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = 5585
	*(*int32)(unsafe.Add(a, uint32(g))) = 25885668
	es = c + 464
	if aN != 0 {
		goto cm
	}
	et = R
cn:
	b2 = 2
	m.StepsLeft = b - 1
	Fn8545(m, g+144, et, b2, b2, l2)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(g)+220)) = uint16(b2)
	*(*int32)(unsafe.Add(a, uint32(g)+216)) = 25837860
	if aO != 0 {
		goto co
	}
	eu = Q
cp:
	ev = 2
	m.StepsLeft = b - 1
	Fn8545(m, g+212, eu, ev, ev, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 25837860
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+468)))
	if hm&4 == 0 {
		q = g
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(c)+480))
	ew = hn - 4
	ho = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = ho - 1
	*(*int32)(unsafe.Add(a, uint32(ew))) = ex
	if ex != 0 {
		q = g
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c)+480))
	ey = hp - 4
	if ey == 25542640 {
		q = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, ey)
	a = m.M
	b = m.StepsLeft
	q = g
	goto a
ao:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if hf != 119 {
		goto e
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	if hg != 0 {
		goto e
	}
	goto Y
an:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if hd != 101 {
		goto e
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	if he == 0 {
		goto Y
	}
	goto e
am:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if gT != 115 {
		goto e
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	if gU != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25885620
	bM = 0
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+184)))
	if dW&1 != 0 {
		aF = bM
		goto ab
	}
	dX = 0
	gV = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bN = base.I32_extend16_s(dW)
	if bN < dX {
		goto cq
	}
	dY = bN >> 5
cr:
	if dY != 9 {
		aF = dX
		goto ab
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if bN&2 != 0 {
		goto cs
	}
	aE = gW
ct:
	ig = *(*int64)(unsafe.Add(a, uint32(aE)))
	ih = *(*int64)(unsafe.Add(a, uint32(aE+8)))
	ii = int64(*(*uint16)(unsafe.Add(a, uint32(aE+16))))
	aF = base.B2i32(ig^9007736128798843|(ih^13792802141896825)|(ii^125) == 0)
ab:
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+376)))
	if dZ&1 != 0 {
		aH = bM
		goto ac
	}
	gX = *(*int32)(unsafe.Add(a, uint32(c)+380))
	bO = base.I32_extend16_s(dZ)
	if bO < 0 {
		goto cu
	}
	d0 = bO >> 5
cv:
	if d0 != 9 {
		aH = bM
		goto ac
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)+388))
	if bO&2 != 0 {
		goto cw
	}
	aG = gY
cx:
	ij = *(*int64)(unsafe.Add(a, uint32(aG)))
	ik = *(*int64)(unsafe.Add(a, uint32(aG+8)))
	il = int64(*(*uint16)(unsafe.Add(a, uint32(aG+16))))
	aH = base.B2i32(ij^9007736128798843|(ik^13792802141896825)|(il^125) == 0)
ac:
	if aH|aF != 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25885832
	bR = 0
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+184)))
	if d9&1 != 0 {
		aJ = bR
		goto ad
	}
	ea = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bS = base.I32_extend16_s(d9)
	if bS < ea {
		goto cz
	}
	eb = bS >> 5
cA:
	if eb != 9 {
		aJ = ea
		goto ad
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if bS&2 != 0 {
		goto cB
	}
	aI = g5
cC:
	im = *(*int64)(unsafe.Add(a, uint32(aI)))
	in = *(*int64)(unsafe.Add(a, uint32(aI+8)))
	io = int64(*(*uint16)(unsafe.Add(a, uint32(aI+16))))
	aJ = base.B2i32(im^9007736128798843|(in^13792802141896815)|(io^125) == 0)
ad:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(c)+376)))
	if ec&1 != 0 {
		aL = bR
		goto ae
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+380))
	bT = base.I32_extend16_s(ec)
	if bT < 0 {
		goto cD
	}
	ed = bT >> 5
cE:
	if ed != 9 {
		aL = bR
		goto ae
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+388))
	if bT&2 != 0 {
		goto cF
	}
	aK = g7
cG:
	ip = *(*int64)(unsafe.Add(a, uint32(aK)))
	iq = *(*int64)(unsafe.Add(a, uint32(aK+8)))
	ir = int64(*(*uint16)(unsafe.Add(a, uint32(aK+16))))
	aL = base.B2i32(ip^9007736128798843|(iq^13792802141896815)|(ir^125) == 0)
ae:
	if aL|aJ == 0 {
		goto e
	}
	ee = 25885852
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = ee
	g8 = 296
	*(*uint16)(unsafe.Add(a, uint32(c)+468)) = uint16(g8)
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+476)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ee
	m.StepsLeft = b - 1
	l = Fn1061(m, 280)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto cH
	}
cI:
	aM = c + 464
	*(*int32)(unsafe.Add(a, uint32(aM))) = 25837860
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	if g9&4 == 0 {
		goto E
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	ej = ha - 4
	hb = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = hb - 1
	*(*int32)(unsafe.Add(a, uint32(ej))) = ek
	if ek != 0 {
		goto E
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	el = hc - 4
	if el == 25542640 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn1062(m, el)
	a = m.M
	b = m.StepsLeft
E:
	q = l
	goto a
cq:
	dY = gV
	goto cr
cs:
	aE = c + 186
	goto ct
cu:
	d0 = gX
	goto cv
cw:
	aG = c + 378
	goto cx
cy:
	d1 = 25885640
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = d1
	gZ = 296
	*(*uint16)(unsafe.Add(a, uint32(c)+468)) = uint16(gZ)
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+476)) = 10
	*(*int32)(unsafe.Add(a, uint32(c))) = d1
	m.StepsLeft = b - 1
	f = Fn1061(m, 280)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		q = f
		goto a
	}
	S = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(S)
	bP = 25837860
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(f))) = 25885808
	m.StepsLeft = b - 1
	Fn8545(m, f+4, R, S, S, l2)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(f)+80)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = bP
	m.StepsLeft = b - 1
	Fn8545(m, f+72, Q, S, S, l2)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(f)+152)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(f)+148)) = bP
	*(*int32)(unsafe.Add(a, uint32(f)+140)) = 5583
	*(*int32)(unsafe.Add(a, uint32(f))) = 25885668
	d2 = c + 464
	if aF != 0 {
		goto cJ
	}
	d3 = R
cK:
	bQ = 2
	m.StepsLeft = b - 1
	Fn8545(m, f+144, d3, bQ, bQ, l2)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(f)+220)) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(f)+216)) = 25837860
	if aH != 0 {
		goto cL
	}
	d4 = Q
cM:
	d5 = 2
	m.StepsLeft = b - 1
	Fn8545(m, f+212, d4, d5, d5, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 25837860
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+468)))
	if g0&4 == 0 {
		q = f
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+480))
	d6 = g1 - 4
	g2 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = g2 - 1
	*(*int32)(unsafe.Add(a, uint32(d6))) = d7
	if d7 != 0 {
		q = f
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+480))
	d8 = g3 - 4
	if d8 == 25542640 {
		q = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, d8)
	a = m.M
	b = m.StepsLeft
	q = f
	goto a
cJ:
	d3 = d2
	goto cK
cL:
	d4 = d2
	goto cM
cz:
	eb = g4
	goto cA
cB:
	aI = c + 186
	goto cC
cD:
	ed = g6
	goto cE
cF:
	aK = c + 378
	goto cG
cH:
	T = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+12)) = uint16(T)
	bU = 25837860
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(l))) = 25885808
	m.StepsLeft = b - 1
	Fn8545(m, l+4, R, T, T, l2)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(l)+80)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = bU
	m.StepsLeft = b - 1
	Fn8545(m, l+72, Q, T, T, l2)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(l)+152)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(l)+148)) = bU
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = 5584
	*(*int32)(unsafe.Add(a, uint32(l))) = 25885668
	ef = c + 464
	if aJ != 0 {
		goto cN
	}
	eg = R
cO:
	bV = 2
	m.StepsLeft = b - 1
	Fn8545(m, l+144, eg, bV, bV, l2)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(l)+220)) = uint16(bV)
	*(*int32)(unsafe.Add(a, uint32(l)+216)) = 25837860
	if aL != 0 {
		goto cP
	}
	eh = Q
cQ:
	ei = 2
	m.StepsLeft = b - 1
	Fn8545(m, l+212, eh, ei, ei, l2)
	a = m.M
	b = m.StepsLeft
	goto cI
cN:
	eg = ef
	goto cO
cP:
	eh = ef
	goto cQ
ce:
	eo = hh
	goto cf
cg:
	bY = c + 186
	goto ch
ci:
	eq = hj
	goto cj
ck:
	b0 = c + 378
	goto cl
cm:
	et = es
	goto cn
co:
	eu = es
	goto cp
cd:
	J = i
	goto h
ah:
	if j == 0 {
		B = b3
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+140))
	if b4 != 0 {
		goto cR
	}
cS:
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = 25837860
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+80)))
	if hW&4 == 0 {
		goto F
	}
	hX = *(*int32)(unsafe.Add(a, uint32(j)+92))
	eV = hX - 4
	hY = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = hY - 1
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW
	if eW != 0 {
		goto F
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(j)+92))
	eX = hZ - 4
	if eX == 25542640 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, eX)
	a = m.M
	b = m.StepsLeft
F:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 25837860
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if h0&4 == 0 {
		goto G
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	eY = h1 - 4
	h2 = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = h2 - 1
	*(*int32)(unsafe.Add(a, uint32(eY))) = eZ
	if eZ != 0 {
		goto G
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	e0 = h3 - 4
	if e0 == 25542640 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, e0)
	a = m.M
	b = m.StepsLeft
G:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	B = b3
	goto d
cR:
	hU = *(*int32)(unsafe.Add(a, uint32(b4)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	m.StepsLeft = b - 1
	m.T0[hV].(func(*base.Module, int32))(m, b4)
	a = m.M
	b = m.StepsLeft
	goto cS
ai:
	h7 = 2
	*(*uint16)(unsafe.Add(a, uint32(aa)+4)) = uint16(h7)
	*(*int32)(unsafe.Add(a, uint32(aa))) = 25837860
	m.StepsLeft = b - 1
	h8 = Fn8750(m, aa, h, 0)
	a = m.M
	b = m.StepsLeft
	goto aj
ak:
	e2 = j
	goto al
}
func Fn10552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, bf, d, bg, aj, bh, bi, bj, bk, bl, bm, ak, bn, i, bo, al int32
	var bp, bq, br, O, am, bs, an, w, P, x, Q, bt, y, ao, R, ap int32
	var aq, S, ar, g, j, bu, bv, bw, bx, by, bz, z, as, at, au, A int32
	var k, B, av, n, aw, l, T, bA, bB, C, bC, ax, ay, az, bD, U int32
	var D, V, aA, aB, W, aC, o, bE, X, bF, aD, p, aE, E, Y, bG int32
	var aF, aG, aH, Z, aI, aa, bH, bI, aJ, aK, aL, aM, aN, bJ, aO, bK int32
	var bL, q, aP, r, aQ, bM, aR, bN, bO, aS, bP, aT, ab, ac, bQ, aU int32
	var bR, h, bS, bT, bU, aV, bV, F, bW, ad, G, s, aW, ae, bX, af int32
	var H, aX, bY, aY, ag, bZ, b0, b1, b2, ah, aZ, ai, I, e, b3, c int32
	var b4, b5, f, b6, a0, b7, b8, a1, b9, ca, cb, a2, cc, cd, ce, cf int32
	var a3, a4, cg, a5, ch, a6, a7, ci, a8, cj, ck, t, cl, J, a9, ba int32
	var cm, cn, co, cp, cq, cr, cs, K, ct, cu, bb, bc, cv, cw, cx, cy int32
	var bd, cz int32
	var be, cA, L, cB float64
	var cC, u, v, cD, cE, cF, cG, cH int64
	_, _, _ = b1, ce, cx
	N = 0
	be = float64(0)
	bf = m.G0
	d = bf - 96
	m.G0 = d
	bg = *(*int32)(unsafe.Add(a, uint32(l4)))
	if N < bg {
		goto s
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bi != 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	bl = Fn9975(m, bj+76, bk, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bm <= 0 {
		goto k
	}
	ak = 25904956
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ak
	bn = 168
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bn)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ak
b:
	m.G0 = d + 96
	m.StepsLeft = b
	return
s:
	aj = 25904956
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aj
	bh = 168
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aj
	goto b
k:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(i)+188))
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+al<<4)))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+192))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 25904956
	br = *(*int32)(unsafe.Add(a, uint32(i)+136))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(i)+124)))
	if O&2 != 0 {
		goto t
	}
	am = br
u:
	bs = *(*int32)(unsafe.Add(a, uint32(i)+128))
	an = base.I32_extend16_s(O)
	if an < 0 {
		goto v
	}
	w = an >> 5
w:
	P = *(*int32)(unsafe.Add(a, uint32(i)+188))
	x = al + base.B2i32(bp&-2 == 12)
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = P + x<<4
	bt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bt == 6 {
		A = N
		goto g
	}
	y = x + 1
	if O&1 != 0 {
		goto a
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+8)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R < w {
		goto y
	}
	ap = w
z:
	aq = 0
	if aq <= R {
		goto A
	}
	S = aq
B:
	ar = w - S
	if ao < ar {
		goto C
	}
	g = ar
D:
	if g <= 0 {
		goto e
	}
	j = am + S<<1
	if j == 25904956 {
		goto e
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if bu != 111 {
		goto a
	}
	if uint32(g) < 2 {
		goto e
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	if base.B2i32(g == 2)|base.B2i32(bv != 116) != 0 {
		goto a
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if bw != 104 {
		goto a
	}
	if uint32(g) < 4 {
		goto e
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if base.B2i32(g == 4)|base.B2i32(bx != 101) != 0 {
		goto a
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(j)+8)))
	if base.B2i32(by != 114)|base.B2i32(g != 5) != 0 {
		goto a
	}
	A = y
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = *(*int32)(unsafe.Add(a, uint32(k)+188))
	n = A
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 1
	l = n + aw
	T = av + l<<4
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	switch bA - aw {
	case 0:
		goto E
	default:
		n = l
		goto l
	case 3:
		goto F
	case 4:
		goto G
	}
t:
	am = i + 126
	goto u
v:
	w = bs
	goto w
a:
	bz = *(*int32)(unsafe.Add(a, uint32(P+y<<4)))
	if bz&-2 == 12 {
		goto H
	}
	z = y
I:
	as = *(*int32)(unsafe.Add(a, uint32(P+z<<4)+12))
	if z < as {
		goto J
	}
	at = z
K:
	au = at + 1
	if au < bq {
		x = au
		goto x
	}
	A = N
	goto g
e:
	if g != 5 {
		goto a
	}
	A = y
	goto g
y:
	ap = R
	goto z
A:
	S = ap
	goto B
C:
	g = ao
	goto D
H:
	z = x + 2
	goto I
J:
	at = as
	goto K
d:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	if bL == 0 {
		goto L
	}
M:
	ad = l2 + 8
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < G {
		H = G
		L = be
		goto h
	}
	s = ad
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aW != 6 {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ae == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	bX = Fn899(m, ae, 25838104, 25879644, 0)
	a = m.M
	b = m.StepsLeft
	if bX != 0 {
		s = ae + 8
		goto N
	}
Q:
	af = 3
R:
	*(*int32)(unsafe.Add(a, uint32(l4))) = af
	H = af
	L = be
h:
	if base.F64_ne(l3, L) != 0 {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	if H <= 0 {
		goto T
	}
	ah = ag
U:
	if ah == 0 {
		goto m
	}
	aZ = 0
	m.StepsLeft = b - 1
	ai = Fn899(m, ah, 25872728, 25895488, aZ)
	a = m.M
	b = m.StepsLeft
	if ai == aZ {
		goto m
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = u
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25882208
	*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(I)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = u
	*(*uint16)(unsafe.Add(a, uint32(d)+88)) = uint16(I)
	e = d + 32
	b3 = m.G0
	c = b3 - 368
	m.G0 = c
	b4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if I < b4 {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ai)+112))
	if b5 == 0 {
		goto V
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 20
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(f)
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = v
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(c))) = 25887292
	*(*uint16)(unsafe.Add(a, uint32(c)+304)) = uint16(f)
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = v
	*(*uint16)(unsafe.Add(a, uint32(c)+344)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 25879776
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+360)) = uint16(f)
	b6 = 17
	*(*uint8)(unsafe.Add(a, uint32(c)+362)) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = c + 152
	a0 = c + 288
	m.StepsLeft = b - 1
	Fn9336(m, ad, a0, l4)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(ai)+112))
	m.StepsLeft = b - 1
	Fn9548(m, b7+752, c, l4)
	a = m.M
	b = m.StepsLeft
	if a0 != e {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25887292
	m.StepsLeft = b - 1
	ce = Fn9506(m, c+352)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 25882208
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+344)))
	if cf == 1 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25879664
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+148)))
	if cg == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if a5 == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, a5)
	a = m.M
	b = m.StepsLeft
n:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ch != 1 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a6 != 25542640 {
		goto aa
	}
ab:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if a7 == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = c + 368
	ci = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ci {
		goto ac
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = d + 32
	cl = m.G0
	J = cl - 16
	m.G0 = J
	a9 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if a9 == 0 {
		goto ad
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	m.StepsLeft = b - 1
	cp = m.T0[co].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	if cp != 0 {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	m.StepsLeft = b - 1
	cs = m.T0[cr].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	if cs != 0 {
		goto o
	}
	K = a9
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = *(*int32)(unsafe.Add(a, uint32(K)+72))
	m.StepsLeft = b - 1
	cu = Fn9976(m, ct, t)
	a = m.M
	b = m.StepsLeft
	if cu != 0 {
		goto af
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)+68))
	if bb != 0 {
		K = bb
		goto ae
	}
o:
	bc = 25893106
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bc
	cv = 168
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bc
p:
	m.G0 = J + 16
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25882208
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+88)))
	if cy != 1 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if bd == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = l
	if n < 0 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(bJ)+244))
	if aO == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bK = Fn8593(m, aO, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l2)+116)) = bK
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = -1
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = 0
	goto d
G:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(T)+10)))
	if 1 < uint32(bB) {
		goto c
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if uint32(C) < 32 {
		goto c
	}
	if C&1 != 0 {
		goto ah
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(k)+124)))
	if ax&1 != 0 {
		goto c
	}
	ay = av + n<<4
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay+40))))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+128))
	U = base.I32_extend16_s(ax)
	if U < 0 {
		goto ai
	}
	D = U >> 5
aj:
	V = *(*int32)(unsafe.Add(a, uint32(ay+36)))
	if V < D {
		goto ak
	}
	aA = D
al:
	aB = 0
	if aB <= V {
		goto am
	}
	W = aB
an:
	aC = D - W
	if az < aC {
		goto ao
	}
	o = aC
ap:
	bE = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if C&2 != 0 {
		goto aq
	}
	X = bE
ar:
	if X == 0 {
		goto as
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aD = base.I32_extend16_s(C)
	if aD < 0 {
		goto at
	}
	p = aD >> 5
au:
	aE = 0
	if aE < p {
		goto av
	}
	E = aE
aw:
	if o < E {
		goto ax
	}
	Y = E
ay:
	if Y <= 0 {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)+136))
	if U&2 != 0 {
		goto az
	}
	aF = bG
aA:
	aG = W<<1 + aF
	aH = X + p>>31&p<<1
	if aG == aH {
		goto q
	}
	Z = aH
	aI = Y + 1
	aa = aG
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if bH != bI {
		goto c
	}
	aJ = 2
	aK = 1
	aL = aI - aK
	if aK < aL {
		Z = Z + aJ
		aI = aL
		aa = aa + aJ
		goto aB
	}
q:
	if E == o {
		goto i
	}
c:
	aM = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if l < aM {
		goto aC
	}
	aN = l
aD:
	n = aN
	goto l
ah:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+124)))
	if bC&1 == 0 {
		goto c
	}
	goto i
ai:
	D = bD
	goto aj
ak:
	aA = V
	goto al
am:
	W = aA
	goto an
ao:
	o = az
	goto ap
aq:
	X = B + 6
	goto ar
as:
	if o == 0 {
		goto i
	}
	goto c
at:
	p = bF
	goto au
av:
	E = p
	goto aw
ax:
	Y = o
	goto ay
az:
	aF = k + 126
	goto aA
aC:
	aN = aM
	goto aD
L:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(q)+236))
	if aP != 0 {
		F = aP
		goto j
	}
	m.StepsLeft = b - 1
	r = Fn11024(m, q+76, l4, 25895896)
	a = m.M
	b = m.StepsLeft
	aQ = 0
	bM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aQ < bM {
		h = aQ
		goto r
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(aR)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	m.StepsLeft = b - 1
	aS = m.T0[bO].(func(*base.Module, int32) int32)(m, aR)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aT = bP - 1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aT
	if aT == 0 {
		goto aE
	}
aF:
	if aS != 0 {
		h = aS
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	h = 0
r:
	*(*int32)(unsafe.Add(a, uint32(q)+236)) = h
	bS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bS {
		goto aG
	}
	if h != 0 {
		F = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	bV = *(*int32)(unsafe.Add(a, uint32(q)+236))
	F = bV
j:
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+184)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(l2)+116)) = F
	goto M
aE:
	ab = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ab != 0 {
		goto aH
	}
	ac = r
aI:
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ab != 0 {
		goto aJ
	}
	aU = 4
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+aU)))
	m.StepsLeft = b - 1
	m.T0[bR].(func(*base.Module, int32))(m, ac)
	a = m.M
	b = m.StepsLeft
	goto aF
aH:
	ac = ab
	goto aI
aJ:
	aU = 12
	goto aK
aG:
	if h != 0 {
		goto aL
	}
aM:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(q)+236)) = aV
	F = aV
	goto j
aL:
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	m.StepsLeft = b - 1
	m.T0[bU].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	goto aM
P:
	af = 7
	goto R
aN:
	cA = *(*float64)(unsafe.Add(a, uint32(s)+8))
	H = G
	L = cA
	goto h
aO:
	cC = *(*int64)(unsafe.Add(a, uint32(s)+8))
	H = G
	L = base.F64_convert_i64_s(cC)
	goto h
O:
	switch aW - 1 {
	case 0:
		goto aN
	case 1, 4:
		goto aO
	default:
		goto Q
	}
S:
	aX = 25904956
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aX
	bY = 168
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bY)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	aY = 5
	*(*int32)(unsafe.Add(a, uint32(l4))) = aY
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aX
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25872676
	bZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	m.StepsLeft = b - 1
	b1 = m.T0[b0].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ag, ad, l2+120, d+32, l4)
	a = m.M
	b = m.StepsLeft
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	ah = b2
	goto U
m:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn9977(m, l0, cz, l3)
	a = m.M
	b = m.StepsLeft
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto f
W:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if b8 == 1 {
		goto aP
	}
aQ:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+344)))
	if ca == 1 {
		goto aR
	}
	cE = *(*int64)(unsafe.Add(a, uint32(c)+336))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = cE
aS:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+292)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(cc)
	cF = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cF
	cB = *(*float64)(unsafe.Add(a, uint32(c)+312))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = cB
	cG = *(*int64)(unsafe.Add(a, uint32(c)+320))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cG
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+304)))
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(cd)
	cH = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cH
	goto X
aP:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if a1 != 25542640 {
		goto aT
	}
aU:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(b9)
	goto aQ
aT:
	m.StepsLeft = b - 1
	Fn1062(m, a1)
	a = m.M
	b = m.StepsLeft
	goto aU
aR:
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(cb)
	cD = *(*int64)(unsafe.Add(a, uint32(c)+336))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = cD
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = a2
	*(*uint8)(unsafe.Add(a, uint32(c)+344)) = uint8(a2)
	goto aS
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if a3 != 25542640 {
		goto aV
	}
aW:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+344)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = a4
	goto Z
aV:
	m.StepsLeft = b - 1
	Fn1062(m, a3)
	a = m.M
	b = m.StepsLeft
	goto aW
aa:
	m.StepsLeft = b - 1
	Fn1062(m, a6)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	a8 = 25904956
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a8
	cj = 168
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a8
	goto ag
ad:
	ba = 25893088
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ba
	cm = 264
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cm)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 9
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ba
	goto p
af:
	cw = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cw)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	m.StepsLeft = b - 1
	cx = Fn8750(m, l0, K+4, 0)
	a = m.M
	b = m.StepsLeft
	goto p
}
