//go:build !arm64 && !amd64

package p62

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p61"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn207(m *base.Module, l0 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y float64
	var z, A, B, C, D, E, F, G, H, I, J, K, L, M, N, O float64
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae float64
	var af, ag, ah, f, g, d, c, ai, aj, h, e, i float64
	b = float64(0.017453292519943295)
	m.StepsLeft = a - 1
	j = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(0.9287892)), float64(270.54861)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	k = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(35999.1376958)), float64(340.19128)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(35999.4089666)), float64(63.91854)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	n = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(35998.7287385)), float64(331.2622)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(71998.20261)), float64(317.843)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	p = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(71998.4403)), float64(86.631)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	q = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(36000.35726)), float64(240.052)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(71997.4812)), float64(310.26)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	s = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(32964.4678)), float64(247.23)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(-19.441)), float64(260.87)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	u = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(445267.1117)), float64(297.82)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	v = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(45036.884)), float64(343.14)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	w = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(3.1008)), float64(166.79)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	x = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(22518.4434)), float64(81.53)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	y = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(-19.9739)), float64(3.5)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	z = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(65928.9345)), float64(132.75)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	A = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(9038.0293)), float64(182.95)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	B = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(3034.7684)), float64(162.03)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	C = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(33718.148)), float64(29.8)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	D = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(3034.448)), float64(266.4)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	E = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(-2280.773)), float64(249.2)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	F = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(29929.992)), float64(157.6)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	G = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(31556.493)), float64(257.8)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	H = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(149.588)), float64(185.1)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	I = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(9037.75)), float64(69.9)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	J = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(107997.405)), float64(8)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	K = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(-4444.176)), float64(197.1)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	L = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(151.771)), float64(250.4)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	M = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(67555.316)), float64(65.3)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	N = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(31556.08)), float64(162.7)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	O = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(-4561.54)), float64(341.5)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	P = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(107996.706)), float64(291.6)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Q = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(1221.655)), float64(98.5)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	R = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(62894.167)), float64(146.7)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	S = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(31437.369)), float64(110)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	T = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(14578.298)), float64(5.2)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	U = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(-31931.757)), float64(342.6)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	V = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(34777.243)), float64(230.9)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	W = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(1221.999)), float64(256.1)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	X = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(62894.511)), float64(45.3)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Y = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(-4442.039)), float64(242.9)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Z = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(107997.909)), float64(115.2)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aa = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(119.066)), float64(151.8)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ab = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(16859.071)), float64(285.3)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ac = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(-4.578)), float64(53.3)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ad = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(26895.292)), float64(126.6)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ae = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(-39.127)), float64(205.7)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	af = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(12297.536)), float64(85.9)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ag = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(90073.778)), float64(146.1)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ah = Fn210(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(35999.01848)), float64(177.63)), b))
	a = m.StepsLeft
	f = float64(27)
	g = float64(21)
	d = float64(13)
	c = float64(10)
	m.StepsLeft = a - 1
	ai = Fn209(m, base.F64_mul(base.F64_add(base.F64_add(base.F64_mul(l0, float64(-1934.134)), float64(124.9)), base.F64_mul(l0, base.F64_mul(l0, float64(0.002063)))), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aj = Fn209(m, base.F64_mul(base.F64_add(base.F64_add(base.F64_mul(l0, float64(72001.5377)), float64(201.11)), base.F64_mul(l0, base.F64_mul(l0, float64(0.00057)))), b))
	a = m.StepsLeft
	h = float64(360)
	m.StepsLeft = a - 1
	e = Fn578(m, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(ah, float64(9.74e-05)), float64(-0.005575)), base.F64_add(base.F64_add(base.F64_mul(l0, float64(36000.76953744)), float64(282.7771834)), base.F64_mul(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(j, float64(403406)), base.F64_mul(k, float64(195207))), base.F64_mul(l, float64(119433))), base.F64_mul(n, float64(112392))), base.F64_mul(o, float64(3891))), base.F64_mul(p, float64(2819))), base.F64_mul(q, float64(1721))), base.F64_mul(r, float64(660))), base.F64_mul(s, float64(350))), base.F64_mul(t, float64(334))), base.F64_mul(u, float64(314))), base.F64_mul(v, float64(268))), base.F64_mul(w, float64(242))), base.F64_mul(x, float64(234))), base.F64_mul(y, float64(158))), base.F64_mul(z, float64(132))), base.F64_mul(A, float64(129))), base.F64_mul(B, float64(114))), base.F64_mul(C, float64(99))), base.F64_mul(D, float64(93))), base.F64_mul(E, float64(86))), base.F64_mul(F, float64(78))), base.F64_mul(G, float64(72))), base.F64_mul(H, float64(68))), base.F64_mul(I, float64(64))), base.F64_mul(J, float64(46))), base.F64_mul(K, float64(38))), base.F64_mul(L, float64(37))), base.F64_mul(M, float64(32))), base.F64_mul(N, float64(29))), base.F64_mul(O, float64(28))), base.F64_mul(P, f)), base.F64_mul(Q, f)), base.F64_mul(R, float64(25))), base.F64_mul(S, float64(24))), base.F64_mul(T, g)), base.F64_mul(U, g)), base.F64_mul(V, float64(20))), base.F64_mul(W, float64(18))), base.F64_mul(X, float64(17))), base.F64_mul(Y, float64(14))), base.F64_mul(Z, d)), base.F64_mul(aa, d)), base.F64_mul(ab, d)), base.F64_mul(ac, float64(12))), base.F64_mul(ad, c)), base.F64_mul(ae, c)), base.F64_mul(af, c)), base.F64_mul(ag, c)), float64(5.729577951308232e-06)))), base.F64_add(base.F64_mul(ai, float64(-0.004778)), base.F64_mul(aj, float64(-0.0003667)))), h)
	a = m.StepsLeft
	if base.F64_lt(e, float64(0)) != 0 {
		i = base.F64_add(e, h)
	} else {
		i = e
	}
	m.StepsLeft = a
	return i
}
func Fn334(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aA, d, b, K, bB, aB, e, L, r, N, O, bC, bD, P, Q, bE int32
	var bF, R, S, bG, bH, T, aC, U, s, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, aD, i, j, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, t, u, v, w, x, y, z, A, B, C, D int32
	var E, aE, aF, aG, aH, aI, aJ, ah, bV, aK, aL, aM, ai, aN, F int32
	var aj, bW, ak, al, am, an, aO, aP, ao, aQ, aR, aS, aT, ap, aU, aV int64
	var aq, aW, aX, aY, G, aZ, a0, a1 int64
	var ar, k, a2, a3, a4, as, a5, a6, o, a7, a8, f, a9, ba, bb, at float64
	var bc, bd, H, au, l, be, bf, bg, av, bh, bi, q, bj, g, bk, bl float64
	var bm, aw, bn, bo, I, ax, n, bp, bq, br, ay, bs, bt, p, bu, bv float64
	var h, bw, bx, by, az, bz, bA, J float64
	_ = bW
	aA = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	K = l1 - 1317
	if base.B2i32(l1 <= K)|base.B2i32(249 < uint32(K)) == aA {
		goto s
	}
	m.StepsLeft = c - 1
	aj = Fn215(m, l1)
	a = m.M
	c = m.StepsLeft
	aB = 1
	m.StepsLeft = c - 1
	bW = Fn215(m, l1+aB)
	a = m.M
	c = m.StepsLeft
	e = d + -32
	ak = *(*int64)(unsafe.Add(a, _consts[1]))
	al = *(*int64)(unsafe.Add(a, _consts[2]))
	am = *(*int64)(unsafe.Add(a, _consts[3]))
	an = *(*int64)(unsafe.Add(a, _consts[4]))
	L = 0
	r = aA
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = L + 1
	ar = base.F64_convert_i64_s(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_s(l1-aB), float64(12)), base.F64_convert_i32_u(N&255)), float64(-0.5)), float64(29.530588861)), float64(227015))))
	m.StepsLeft = c - 1
	k = Fn204(m, ar)
	a = m.M
	c = m.StepsLeft
	if base.F64_eq(k, float64(0)) != 0 {
		o = k
		goto b
	}
	aO = base.I64_reinterpret_f64(k)
	O = base.I32_wrap_i64(int64(uint64(aO)>>52)) & 2047
	if 1074 < uint32(O) {
		o = k
		goto b
	}
	if 0 <= aO {
		goto u
	}
	a3 = base.F64_sub(base.F64_add(base.F64_add(k, float64(-4.503599627370496e+15)), float64(4.503599627370496e+15)), k)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = a3
	if 1023 <= uint32(O) {
		as = a3
		goto j
	}
	a4 = float64(-1)
v:
	o = a4
b:
	if base.F64_le(base.F64_sub(ar, o), float64(3)) != 0 {
		goto w
	}
	a8 = o
x:
	f = a8
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = ak
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = f
	m.StepsLeft = c - 1
	bD = Fn216(m, f, e)
	a = m.M
	c = m.StepsLeft
	if bD == 0 {
		goto z
	}
	if base.F64_eq(f, float64(0)) != 0 {
		H = f
		goto c
	}
	aP = base.I64_reinterpret_f64(f)
	P = base.I32_wrap_i64(int64(uint64(aP)>>52)) & 2047
	if 1074 < uint32(P) {
		H = f
		goto c
	}
	if 0 <= aP {
		goto A
	}
	ba = base.F64_sub(base.F64_add(base.F64_add(f, float64(-4.503599627370496e+15)), float64(4.503599627370496e+15)), f)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = ba
	if 1023 <= uint32(P) {
		at = ba
		goto k
	}
	bb = float64(-1)
B:
	H = bb
c:
	ao = base.I64_trunc_sat_f64_s(H)
	au = base.F64_convert_i64_s(ao + 1)
	m.StepsLeft = c - 1
	l = Fn204(m, au)
	a = m.M
	c = m.StepsLeft
	if base.F64_eq(l, float64(0)) != 0 {
		q = l
		goto d
	}
	aQ = base.I64_reinterpret_f64(l)
	Q = base.I32_wrap_i64(int64(uint64(aQ)>>52)) & 2047
	if 1074 < uint32(Q) {
		q = l
		goto d
	}
	if 0 <= aQ {
		goto C
	}
	bf = base.F64_sub(base.F64_add(base.F64_add(l, float64(-4.503599627370496e+15)), float64(4.503599627370496e+15)), l)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = bf
	if 1023 <= uint32(Q) {
		av = bf
		goto l
	}
	bg = float64(-1)
D:
	q = bg
d:
	if base.F64_le(base.F64_sub(au, q), float64(4)) == 0 {
		goto E
	}
F:
	bj = base.F64_add(q, float64(29))
G:
	g = bj
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = ak
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = g
	m.StepsLeft = c - 1
	bF = Fn216(m, g, e)
	a = m.M
	c = m.StepsLeft
	if bF == 0 {
		goto I
	}
	if base.F64_eq(g, float64(0)) != 0 {
		I = g
		goto e
	}
	aR = base.I64_reinterpret_f64(g)
	R = base.I32_wrap_i64(int64(uint64(aR)>>52)) & 2047
	if 1074 < uint32(R) {
		I = g
		goto e
	}
	if 0 <= aR {
		goto J
	}
	bl = base.F64_sub(base.F64_add(base.F64_add(g, float64(-4.503599627370496e+15)), float64(4.503599627370496e+15)), g)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = bl
	if 1023 <= uint32(R) {
		aw = bl
		goto m
	}
	bm = float64(-1)
K:
	I = bm
e:
	ax = base.F64_convert_i64_s(ao)
	m.StepsLeft = c - 1
	n = Fn204(m, ax)
	a = m.M
	c = m.StepsLeft
	if base.F64_eq(n, float64(0)) != 0 {
		p = n
		goto f
	}
	aS = base.I64_reinterpret_f64(n)
	S = base.I32_wrap_i64(int64(uint64(aS)>>52)) & 2047
	if 1074 < uint32(S) {
		p = n
		goto f
	}
	if 0 <= aS {
		goto L
	}
	bq = base.F64_sub(base.F64_add(base.F64_add(n, float64(-4.503599627370496e+15)), float64(4.503599627370496e+15)), n)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = bq
	if 1023 <= uint32(S) {
		ay = bq
		goto n
	}
	br = float64(-1)
M:
	p = br
f:
	if base.F64_le(base.F64_sub(ax, p), float64(3)) != 0 {
		goto N
	}
	bv = p
O:
	h = bv
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = ak
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = h
	m.StepsLeft = c - 1
	bH = Fn216(m, h, e)
	a = m.M
	c = m.StepsLeft
	if bH == 0 {
		goto Q
	}
	if base.F64_eq(h, float64(0)) != 0 {
		J = h
		goto g
	}
	aT = base.I64_reinterpret_f64(h)
	T = base.I32_wrap_i64(int64(uint64(aT)>>52)) & 2047
	if 1074 < uint32(T) {
		J = h
		goto g
	}
	if 0 <= aT {
		goto R
	}
	bx = base.F64_sub(base.F64_add(base.F64_add(h, float64(-4.503599627370496e+15)), float64(4.503599627370496e+15)), h)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = bx
	if 1023 <= uint32(T) {
		az = bx
		goto o
	}
	by = float64(-1)
S:
	J = by
g:
	switch base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I)-base.I64_trunc_sat_f64_s(J))&255 - 30 {
	case 0:
		goto T
	case 1:
		goto U
	default:
		U = 0
		s = r
	}
p:
	*(*uint8)(unsafe.Add(a, uint32(d+-52+L))) = uint8(U)
	if N != 12 {
		L = N
		r = s
		goto t
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aa)
	if s == 0 {
		goto V
	}
	if V&1 == 0 {
		j = d + -40
		goto a
	}
	if W&1 == 0 {
		j = d + -53
		goto a
	}
	if X&1 == 0 {
		j = d + -54
		goto a
	}
	if Y&1 == 0 {
		j = d + -55
		goto a
	}
	if Z&1 == 0 {
		j = d + -56
		goto a
	}
	if ag&1 == 0 {
		j = d + -52
		goto a
	}
	if af&1 == 0 {
		j = d + -57
		goto a
	}
	if ae&1 == 0 {
		j = d + -58
		goto a
	}
	if ad&1 == 0 {
		j = d + -59
		goto a
	}
	if ac&1 == 0 {
		j = d + -60
		goto a
	}
	aD = 1
	if ab&aD == 0 {
		j = d + -61
		goto a
	}
	i = 1
	if aa&i != 0 {
		t = i
		u = i
		v = i
		w = aD
		x = i
		y = i
		z = i
		A = i
		B = i
		C = i
		D = i
		E = i
		goto q
	}
	j = d + -62
a:
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bI)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	t = bM
	u = bN
	v = bK
	w = bJ
	x = bL
	y = bO
	z = bU
	A = bT
	B = bS
	C = bR
	D = bQ
	E = bP
q:
	ap = base.I64_extend_i32_s(l1)
	aU = 10631
	aV = base.I64_div_s(ap*aU-aU, int64(-30))
	aq = aj + aV - 227015
	if aq <= -8 {
		goto W
	}
	if uint64(aj-3650001) < 18446744073702251615 {
		goto r
	}
	if 7 < aq {
		goto h
	}
r:
	aE = 255
	if (z+A+B+C+D+E+y+u&aE+t+x+v+w&aE+348)&-2 != 354 {
		goto h
	}
	aF = (A<<1|B<<2|C<<3|D<<4|E<<5|y<<6|u<<7|z)&255 | t<<8 | x<<9 | v<<10 | w<<11
	aG = base.I32_wrap_i64(aq)
	aH = base.I32_extend8_s(aG)
	if aH < 0 {
		goto X
	}
	aI = aF
Y:
	aJ = aH >> 7
	F = aI | (aG^aJ-aJ)<<13
i:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.G0 = b - -64
	m.StepsLeft = c
	return
s:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[0]))))
	F = bB
	goto i
j:
	a5 = base.F64_add(k, as)
	if base.F64_gt(as, float64(0)) != 0 {
		goto Z
	}
	a6 = a5
aa:
	o = a6
	goto b
u:
	a2 = base.F64_sub(base.F64_add(base.F64_add(k, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), k)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = a2
	if 1023 <= uint32(O) {
		as = a2
		goto j
	}
	a4 = float64(0)
	goto v
Z:
	a6 = base.F64_add(a5, float64(-1))
	goto aa
w:
	m.StepsLeft = c - 1
	bC = Fn216(m, ar, 21523912)
	a = m.M
	c = m.StepsLeft
	if bC != 0 {
		goto ab
	}
	a7 = base.F64_add(o, float64(-30))
ac:
	a8 = a7
	goto x
ab:
	a7 = o
	goto ac
z:
	f = base.F64_add(f, float64(1))
	goto y
k:
	bc = base.F64_add(f, at)
	if base.F64_gt(at, float64(0)) != 0 {
		goto ad
	}
	bd = bc
ae:
	H = bd
	goto c
A:
	a9 = base.F64_sub(base.F64_add(base.F64_add(f, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), f)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = a9
	if 1023 <= uint32(P) {
		at = a9
		goto k
	}
	bb = float64(0)
	goto B
ad:
	bd = base.F64_add(bc, float64(-1))
	goto ae
l:
	bh = base.F64_add(l, av)
	if base.F64_gt(av, float64(0)) != 0 {
		goto af
	}
	bi = bh
ag:
	q = bi
	goto d
C:
	be = base.F64_sub(base.F64_add(base.F64_add(l, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), l)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = be
	if 1023 <= uint32(Q) {
		av = be
		goto l
	}
	bg = float64(0)
	goto D
af:
	bi = base.F64_add(bh, float64(-1))
	goto ag
E:
	m.StepsLeft = c - 1
	bE = Fn216(m, base.F64_convert_i64_s(ao), 21523912)
	a = m.M
	c = m.StepsLeft
	if bE == 0 {
		bj = au
		goto G
	}
	goto F
I:
	g = base.F64_add(g, float64(1))
	goto H
m:
	bn = base.F64_add(g, aw)
	if base.F64_gt(aw, float64(0)) != 0 {
		goto ah
	}
	bo = bn
ai:
	I = bo
	goto e
J:
	bk = base.F64_sub(base.F64_add(base.F64_add(g, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), g)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = bk
	if 1023 <= uint32(R) {
		aw = bk
		goto m
	}
	bm = float64(0)
	goto K
ah:
	bo = base.F64_add(bn, float64(-1))
	goto ai
n:
	bs = base.F64_add(n, ay)
	if base.F64_gt(ay, float64(0)) != 0 {
		goto aj
	}
	bt = bs
ak:
	p = bt
	goto f
L:
	bp = base.F64_sub(base.F64_add(base.F64_add(n, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), n)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = bp
	if 1023 <= uint32(S) {
		ay = bp
		goto n
	}
	br = float64(0)
	goto M
aj:
	bt = base.F64_add(bs, float64(-1))
	goto ak
N:
	m.StepsLeft = c - 1
	bG = Fn216(m, ax, 21523912)
	a = m.M
	c = m.StepsLeft
	if bG != 0 {
		goto al
	}
	bu = base.F64_add(p, float64(-30))
am:
	bv = bu
	goto O
al:
	bu = p
	goto am
Q:
	h = base.F64_add(h, float64(1))
	goto P
o:
	bz = base.F64_add(h, az)
	if base.F64_gt(az, float64(0)) != 0 {
		goto an
	}
	bA = bz
ao:
	J = bA
	goto g
R:
	bw = base.F64_sub(base.F64_add(base.F64_add(h, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), h)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = bw
	if 1023 <= uint32(T) {
		az = bw
		goto o
	}
	by = float64(0)
	goto S
an:
	bA = base.F64_add(bz, float64(-1))
	goto ao
U:
	aC = 1
	U = aC
	s = r + aC
	goto p
T:
	U = 1
	s = r
	goto p
V:
	t = ad
	u = ae
	v = ab
	w = aa
	x = ac
	y = af
	z = V
	A = W
	B = X
	C = Y
	D = Z
	E = ag
	goto q
h:
	ah = l1 - 1300
	if base.B2i32(l1 <= ah)|base.B2i32(300 < uint32(ah)) == 0 {
		goto ap
	}
	aW = 11
	aX = ap * aW
	aY = aX + 3
	G = 30
	aZ = base.I64_div_s(aY, G)
	a0 = 63
	aK = base.I32_wrap_i64(aV+(aZ+ap*98+(aY-aZ*G)>>(uint(a0)%64))) - 98
	aL = base.I32_extend8_s(aK)
	aM = aL >> 7
	a1 = base.I64_rem_s(aX+14, G)
	if uint64(a1>>(uint(a0)%64)&G+a1) < uint64(aW) {
		goto aq
	}
	ai = 1365
ar:
	if aL < 0 {
		goto as
	}
	aN = ai
at:
	F = (aK^aM-aM)<<13 | aN
	goto i
W:
	if uint64(aj-3650001) < 18446744073702251615 {
		goto r
	}
	goto h
X:
	aI = aF | 4096
	goto Y
ap:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[5]))))
	F = bV
	goto i
aq:
	ai = 3413
	goto ar
as:
	aN = ai | 4096
	goto at
}
func Fn1333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, ci, t, L, z, aN, aO, aP, aQ, aR, aS, k, aT, aU, aV, aW float64
	var o, d, s, cj, ck, cl, aX, cm, cn, co, A, cp, cq, cr, cs, ct int32
	var aY, aZ, cu, cv, B, a0, a1, a2, cw, cx, cy, cz, cA, a3, cB, N int32
	var V, a4, W, cC, O, X, C, cD, cE, cF, a5, a6, cG, cH, cI, cJ int32
	var cK, cL, a7, cM, v, l, Y, f, c, a8, a9, Z, ba, aa, cN, bb int32
	var i, cO, bc, ab, P, cP, cQ, bd, j, cR, cS, cT, cU, D, be, bf int32
	var w, Q, cV, bg, cW, bh, cX, cY, bi, cZ, bj, ac, ad, ae, bk, bl int32
	var bm, bn, c0, af, c1, bo, c2, c3, bp, ag, ah, ai, bq, br, bs, bt int32
	var R, E, bu, aj, bv, bw, ak, bx, by, al, am, bz, bA, an, bB, bC int32
	var ao, bD, c4, bE, ap, bF, bG, S, bH, c5, F, x, bI, c6, c7, bJ int32
	var c8, bK, bL, c9, bM, bN, da, G, H, bO, y, db, dc, dd, de, df int32
	var aq, bP, dg, ar, bQ, as, at, au, bR, bS, bT, bU, g, I, dh, bV int32
	var di, bW, dj, dk, dl, av, dm, J, dn, do, e, dp, dq, aw, ax, ay int32
	var az, dr, ds, dt int32
	var aA, bX, bY, du, h, aB, u, aC, bZ, b0, b1, b2, b3, T, K, p int64
	var q, dv, b4, b5, aD, b6, b7, aE, aF, b8, b9, aG, ca, dw, aH, cb int64
	var cc, aI, U, cd, dx, aJ, aK, r, n, ce, cf, cg, aL, ch int64
	_, _, _, _ = cn, cq, df, dr
	aM = float64(0)
	o = m.G0
	d = o + -64
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = s
	if s != 0 {
		goto B
	}
C:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bX = aA & -4294967296
	if bX == -498216206336 {
		goto D
	}
	if aA&-17179869184 == -532575944704 {
		goto E
	}
	m.StepsLeft = b - 1
	cv = Fn6871(m, l0, l2+8)
	a = m.M
	b = m.StepsLeft
	B = cv
F:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = B
	a0 = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + -16
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = a1
	if B == 0 {
		goto G
	}
	a2 = o + -8
	cw = *(*int32)(unsafe.Add(a, uint32(B)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if cy == 25358736 {
		goto H
	}
	m.StepsLeft = b - 1
	cA = Fn1138(m, l0, a2, o+-24)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		goto I
	}
	du = *(*int64)(unsafe.Add(a, uint32(d)+40))
	h = du
J:
	aB = 0
	if h == aB {
		goto K
	}
	if uint32(l1) < 2 {
		K = aB
		goto f
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	aC = u & -4294967296
	if aC == -523986010112 {
		K = aB
		goto f
	}
	if aC == -541165879296 {
		goto L
	}
	if uint64(u) < 18446743528248705024 {
		goto M
	}
	if aC != -489626271744 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	if a3&2048 == 0 {
		goto l
	}
	z = base.F64_convert_i32_u(int32(uint32(a3) >> 16))
g:
	aN = base.F64_convert_i64_u(h)
	if base.F64_lt(aN, z) != 0 {
		goto N
	}
	aO = z
O:
	aS = aO
P:
	T = base.I64_trunc_sat_f64_u(aS)
m:
	if uint64(T) < uint64(h) {
		K = T
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075520
	e = 1
a:
	dp = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aw = e
	ax = dq
	ay = dp
n:
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax
	az = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if az != 0 {
		goto Q
	}
R:
	m.G0 = d - -64
	m.StepsLeft = b
	return aw
B:
	cj = 8506399
	ck = 8447864
	cl = o + -4
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(cm) <= uint32(aX) {
		goto S
	}
T:
	cn = 4
	co = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+4))))
	A = co + aX*40
	cp = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A))), uint32(cj))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+4)), uint32(ck))
	cq = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+8)), uint32(cl))
	cr = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+32)), uint32(cr))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+24)), uint32(cp))
	cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	ct = cs + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+8)), uint32(ct))
	goto C
S:
	m.StepsLeft = b - 1
	Fn5250(m, s)
	a = m.M
	b = m.StepsLeft
	goto T
D:
	B = base.I32_wrap_i64(aA)
	goto F
E:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8428180
	if bX == -532575944704 {
		goto U
	}
	aY = 8529440
V:
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, d, 1)
	a = m.M
	b = m.StepsLeft
	aZ = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + -16
	aw = 0
	ax = cu
	ay = aZ
	goto n
U:
	aY = 8480040
	goto V
G:
	aw = 0
	ax = a1
	ay = a0
	goto n
H:
	cz = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(cz-4))))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bY
	h = bY
	goto J
I:
	e = 0
	goto a
K:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075520
	e = 1
	goto a
f:
	if l1 != 0 {
		goto W
	}
	N = 8637704
X:
	if 4294967295 < uint64(h) {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+56))
	a4 = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(a4)))
	cC = *(*int32)(unsafe.Add(a, uint32(W)))
	if cC != 25358736 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = O - 16
	C = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if C != cD {
		goto p
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cE&128 != 0 {
		goto p
	}
	if uint64(h) <= uint64(base.I64_extend_i32_u(C)) {
		v = C
		l = O
		goto i
	}
p:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+8)))
	if cF&4 != 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if a5 == 0 {
		v = C
		l = O
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	cH = *(*int32)(unsafe.Add(a, uint32(cG+56)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+36))
	if a5 != cI {
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(a6)+1152))
	if cJ == 0 {
		v = C
		l = O
		goto i
	}
h:
	m.StepsLeft = b - 1
	cK = Fn1136(m, V)
	a = m.M
	b = m.StepsLeft
	if cK != 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(a7-12)))
	v = cM
	l = a7
i:
	Y = base.I32_wrap_i64(h)
	p = *(*int64)(unsafe.Add(a, uint32(N)))
	q = p & -4294967296
	if base.B2i32(uint32(Y) <= uint32(v))|base.B2i32(q != -523986010112) == 0 {
		goto Y
	}
	if uint32(v) < uint32(Y) {
		goto Z
	}
	f = Y
aa:
	c = base.I32_wrap_i64(K)
	if base.B2i32(base.B2i32(q == -498216206336)|base.B2i32(q == -485331304448)|base.B2i32(p&-17179869184 == -532575944704) == 0)&base.B2i32(q != -515396075520)|(base.B2i32(uint32(f) <= uint32(c))|base.B2i32(q == -523986010112)) == 0 {
		goto ab
	}
	if q == -489626271744 {
		goto ac
	}
	if uint64(p) <= 18446743536838639615 {
		goto ad
	}
	if base.B2i32(q == -498216206336)|base.B2i32(q == -485331304448) != 0 {
		goto q
	}
	if base.B2i32(p&-17179869184 != -532575944704)&base.B2i32(q != -515396075520) != 0 {
		goto ae
	}
	if q != -523986010112 {
		goto q
	}
	if uint32(f) <= uint32(c) {
		goto af
	}
	ao = l + c<<3
	bD = f - c
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = -515396075519
	cc = *(*int64)(unsafe.Add(a, uint32(ao)))
	aI = cc & -4294967296
	if aI == -523986010112 {
		U = cb
		goto j
	}
	c4 = base.B2i32(aI == -506806140928)
	if c4&base.B2i32(base.I32_wrap_i64(cc) != 1) != 0 {
		goto ah
	}
	if aI == -506806140928 {
		U = cb
		goto j
	}
	bE = bD - 1
	if bE != 0 {
		ao = ao + 8
		bD = bE
		goto ag
	}
	U = -515396075520
j:
	*(*int64)(unsafe.Add(a, uint32(l2))) = U
	e = 1
	goto a
L:
	if u&2147483648 == 0 {
		goto ai
	}
	b1 = 0
	b2 = h - (b1-u)&4294967295
	if uint64(b2) <= uint64(h) {
		goto aj
	}
	b3 = b1
ak:
	T = b3
	goto m
ai:
	bZ = u & 2147483647
	if uint64(h) < uint64(bZ) {
		goto al
	}
	b0 = bZ
am:
	T = b0
	goto m
al:
	b0 = h
	goto am
aj:
	b3 = b2
	goto ak
an:
	aP = float64(0)
	aQ = base.F64_add(L, base.F64_convert_i64_u(h))
	if base.F64_lt(aQ, aP) != 0 {
		goto ao
	}
	aR = aQ
ap:
	aS = aR
	goto P
aq:
	e = 0
	goto a
M:
	t = base.F64_reinterpret_i64(u)
ar:
	if base.F64_eq(t, float64(0)) != 0 {
		z = aM
		goto g
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(t)&9223372036854775807) {
		goto as
	}
	L = base.F64_add(base.F64_trunc(t), float64(0))
at:
	if base.F64_ge(L, float64(0)) == 0 {
		goto an
	}
	z = L
	goto g
l:
	m.StepsLeft = b - 1
	cB = Fn1672(m, l0, l2+24, o+-40)
	a = m.M
	b = m.StepsLeft
	if cB == 0 {
		goto aq
	}
	ci = *(*float64)(unsafe.Add(a, uint32(d)+24))
	t = ci
	goto ar
as:
	if base.F64_eq(t, t) != 0 {
		L = t
		goto at
	}
	z = aM
	goto g
N:
	aO = aN
	goto O
ao:
	aR = aP
	goto ap
W:
	N = l2 + 16
	goto X
au:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075519
	e = 1
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l0 + 52
	di = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = o + -40
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = di
	if uint64(K) < uint64(h) {
		goto aw
	}
ax:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075520
	J = 1
d:
	dn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	do = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	e = J
	goto a
Y:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075519
	e = 1
	goto a
Z:
	f = v
	goto aa
ab:
	a8 = 3
	a9 = l + c<<(uint(a8)%32)
	Z = a9
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = *(*int64)(unsafe.Add(a, uint32(Z)))
	if dv == p {
		goto av
	}
	ba = Z + 8
	if uint32(ba) < uint32(a9+(f-c)<<(uint(a8)%32)) {
		Z = ba
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075520
	e = 1
	goto a
ac:
	aa = base.I32_wrap_i64(p)
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cN&16 != 0 {
		i = aa
		goto r
	}
	m.StepsLeft = b - 1
	bb = Fn5955(m, aa, l0)
	a = m.M
	b = m.StepsLeft
	if bb != 0 {
		i = bb
		goto r
	}
	e = 0
	goto a
r:
	if uint32(c) < uint32(f) {
		goto az
	}
aA:
	aD = -515396075520
s:
	*(*int64)(unsafe.Add(a, uint32(l2))) = aD
	e = 1
	goto a
az:
	cO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bc = f - c
	ab = l + c<<3
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(ab)))
	if b4&-4294967296 != -489626271744 {
		goto c
	}
	P = base.I32_wrap_i64(b4)
	cP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if cP != cO {
		goto c
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cQ&16 != 0 {
		j = P
		goto t
	}
	m.StepsLeft = b - 1
	bd = Fn5955(m, P, l0)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		j = bd
		goto t
	}
	e = 0
	goto a
c:
	bu = bc - 1
	if bu != 0 {
		bc = bu
		ab = ab + 8
		goto aB
	}
	goto aA
t:
	b5 = -515396075519
	if i == j {
		aD = b5
		goto s
	}
	cR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cR != cS {
		goto c
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cT&8 != 0 {
		goto aC
	}
aD:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	be = 1024
	bf = D & be
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q&be == 0 {
		goto aE
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Q&64 != 0 {
		goto aF
	}
	af = c0
aG:
	if bf != 0 {
		goto aH
	}
	if w == 0 {
		goto aI
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if D&64 != 0 {
		goto aJ
	}
	bp = c3
aK:
	ag = bp
	ah = w - 1
	ai = af
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bs = base.B2i32(bq == br)
	if bq != br {
		R = bs
		goto k
	}
	bt = 1
	if ah != 0 {
		ag = ag + 2
		ah = ah - bt
		ai = ai + bt
		goto aL
	}
	R = bs
k:
	E = R
e:
	if E != 0 {
		aD = b5
		goto s
	}
	goto c
aC:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cU&8 != 0 {
		goto c
	}
	goto aD
aE:
	if bf == 0 {
		goto aM
	}
	if w == 0 {
		goto aN
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if D&64 != 0 {
		goto aO
	}
	bi = cY
aP:
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Q&64 != 0 {
		goto aQ
	}
	bj = cZ
aR:
	ac = bj
	ad = w - 1
	ae = bi
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bm = base.B2i32(bk == bl)
	if bk != bl {
		R = bm
		goto k
	}
	bn = 1
	if ad != 0 {
		ac = ac + 2
		ad = ad - bn
		ae = ae + bn
		goto aS
	}
	R = bm
	goto k
aM:
	cV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Q&64 != 0 {
		goto aT
	}
	bg = cV
aU:
	cW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if D&64 != 0 {
		goto aV
	}
	bh = cW
aW:
	m.StepsLeft = b - 1
	cX = Fn1011(m, bg, bh, w<<1)
	a = m.M
	b = m.StepsLeft
	E = base.B2i32(cX == 0)
	goto e
aT:
	bg = i + 8
	goto aU
aV:
	bh = j + 8
	goto aW
aN:
	E = 1
	goto e
aO:
	bi = j + 8
	goto aP
aQ:
	bj = i + 8
	goto aR
aF:
	af = i + 8
	goto aG
aH:
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if D&64 != 0 {
		goto aX
	}
	bo = c1
aY:
	m.StepsLeft = b - 1
	c2 = Fn1011(m, af, bo, w)
	a = m.M
	b = m.StepsLeft
	E = base.B2i32(c2 == 0)
	goto e
aX:
	bo = j + 8
	goto aY
aI:
	E = 1
	goto e
aJ:
	bp = j + 8
	goto aK
ad:
	if uint64(p) < 18446743528248705024 {
		goto aZ
	}
	k = base.F64_convert_i32_s(base.I32_wrap_i64(p))
a0:
	if base.F64_ne(k, k) != 0 {
		goto a1
	}
	if base.F64_eq(k, float64(0)) != 0 {
		goto a2
	}
	al = 0
	if base.B2i32(base.F64_ge(k, float64(-2.147483648e+09)) == al)|base.F64_eq(base.F64_abs(k), math.Float64frombits(uint64(0x7ff0000000000000)))|(base.B2i32(base.F64_le(k, float64(2.147483647e+09)) == al)|base.F64_ne(k, base.F64_trunc(k))) == al {
		goto a3
	}
	ca = -515396075520
	if uint32(f) <= uint32(c) {
		aH = ca
		goto u
	}
	an = l + c<<3
	bB = f - c
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int64)(unsafe.Add(a, uint32(an)))
	if base.I64_reinterpret_f64(k) != dw {
		goto a5
	}
	aH = -515396075519
u:
	*(*int64)(unsafe.Add(a, uint32(l2))) = aH
	e = 1
	goto a
aZ:
	k = base.F64_reinterpret_i64(p)
	goto a0
a1:
	b6 = -515396075520
	if uint32(f) <= uint32(c) {
		aE = b6
		goto v
	}
	aj = l + c<<3
	bv = f - c
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(aj)))
	if uint64(b7) <= 18446743528248705023 {
		goto a7
	}
a8:
	bw = bv - 1
	if bw != 0 {
		aj = aj + 8
		bv = bw
		goto a6
	}
	aE = b6
v:
	*(*int64)(unsafe.Add(a, uint32(l2))) = aE
	e = 1
	goto a
a9:
	aE = -515396075519
	goto v
a7:
	aT = base.F64_reinterpret_i64(b7)
	if base.F64_ne(aT, aT) != 0 {
		goto a9
	}
	goto a8
a2:
	if uint32(c) < uint32(f) {
		goto ba
	}
bb:
	b8 = -515396075520
bc:
	*(*int64)(unsafe.Add(a, uint32(l2))) = b8
	e = 1
	goto a
ba:
	ak = l + c<<3
	bx = f - c
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int64)(unsafe.Add(a, uint32(ak)))
	if base.B2i32(aF == int64(-9223372036854775807-1))|base.B2i32(aF == -541165879296)|base.B2i32(aF == 0) != 0 {
		b8 = -515396075519
		goto bc
	}
	by = bx - 1
	if by != 0 {
		ak = ak + 8
		bx = by
		goto bd
	}
	goto bb
a3:
	if uint32(f) <= uint32(c) {
		aG = -515396075520
		goto w
	}
	am = l + c<<3
	bz = f - c
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(am)))
	if base.B2i32(base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(k))|-541165879296 == b9)|base.B2i32(base.I64_reinterpret_f64(k) == b9) != 0 {
		aG = -515396075519
		goto w
	}
	bA = bz - 1
	if bA != 0 {
		am = am + 8
		bz = bA
		goto be
	}
	aG = -515396075520
w:
	*(*int64)(unsafe.Add(a, uint32(l2))) = aG
	e = 1
	goto a
a5:
	bC = bB - 1
	if bC != 0 {
		an = an + 8
		bB = bC
		goto a4
	}
	aH = ca
	goto u
ae:
	if uint32(c) < uint32(f) {
		goto bf
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075520
	e = 1
	goto a
q:
	cd = -515396075520
	if uint32(f) <= uint32(c) {
		aJ = cd
		goto x
	}
	ap = l + c<<3
	bF = f - c
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = *(*int64)(unsafe.Add(a, uint32(ap)))
	if dx != p {
		goto bi
	}
	aJ = -515396075519
x:
	*(*int64)(unsafe.Add(a, uint32(l2))) = aJ
	e = 1
	goto a
af:
	U = -515396075520
	goto j
bi:
	bG = bF - 1
	if bG != 0 {
		ap = ap + 8
		bF = bG
		goto bh
	}
	aJ = cd
	goto x
bf:
	S = l + c<<3
	bH = f - c
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int64)(unsafe.Add(a, uint32(S)))
	c5 = base.B2i32(aK&-4294967296 == -506806140928)
	if c5&base.B2i32(base.I32_wrap_i64(aK) != 1) != 0 {
		goto au
	}
	if aK&-4294967296 == -506806140928 {
		goto bk
	}
	r = *(*int64)(unsafe.Add(a, uint32(S)))
	aU = base.F64_reinterpret_i64(r)
	n = *(*int64)(unsafe.Add(a, uint32(N)))
	ce = -549755813889
	if base.B2i32(4294967296 <= uint64(r^n))&(base.B2i32(uint64(ce) < uint64(n))|base.B2i32(uint64(ce) < uint64(r))) == 0 {
		goto bl
	}
	cg = -536870912001
	if base.B2i32(uint64(cg) < uint64(n))|base.B2i32(uint64(cg) < uint64(r)) != 0 {
		g = 0
		goto b
	}
	if uint64(n) < 18446743528248705024 {
		goto bm
	}
	aV = base.F64_convert_i32_s(base.I32_wrap_i64(n))
bn:
	if uint64(r) < 18446743528248705024 {
		goto bo
	}
	aW = base.F64_convert_i32_s(base.I32_wrap_i64(r))
bp:
	g = base.F64_eq(aV, aW)
b:
	*(*uint8)(unsafe.Add(a, uint32(o+-40))) = uint8(g)
	I = 1
y:
	if I == 0 {
		e = I
		goto a
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if dh == 1 {
		*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075519
		e = I
		goto a
	}
bk:
	bV = bH - 1
	if bV != 0 {
		S = S + 8
		bH = bV
		goto bj
	}
	goto bg
bl:
	cf = n & -4294967296
	if cf == -489626271744 {
		goto bq
	}
	if uint64(n) <= 18446743528248705023 {
		goto br
	}
	if cf == -493921239040 {
		goto bs
	}
	g = base.B2i32(n == r)
	goto b
bq:
	F = base.I32_wrap_i64(n)
	x = base.I32_wrap_i64(r)
	if F == x {
		g = 1
		goto b
	}
	bI = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if c6 != c7 {
		g = bI
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if bJ&8 != 0 {
		goto bt
	}
bu:
	if bJ&16 != 0 {
		bL = F
		goto z
	}
	m.StepsLeft = b - 1
	bK = Fn5955(m, F, l0)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		bL = bK
		goto z
	}
	I = 0
	goto y
bt:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if c8&8 != 0 {
		g = bI
		goto b
	}
	goto bu
z:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if c9&16 != 0 {
		bN = x
		goto A
	}
	m.StepsLeft = b - 1
	bM = Fn5955(m, x, l0)
	a = m.M
	b = m.StepsLeft
	if bM != 0 {
		bN = bM
		goto A
	}
	I = 0
	goto y
A:
	m.StepsLeft = b - 1
	da = Fn5958(m, bL, bN)
	a = m.M
	b = m.StepsLeft
	g = da
	goto b
br:
	g = base.F64_eq(aU, base.F64_reinterpret_i64(n))
	goto b
bs:
	G = base.I32_wrap_i64(n)
	H = base.I32_wrap_i64(r)
	if G == H {
		g = 1
		goto b
	}
	bO = 0
	y = *(*int32)(unsafe.Add(a, uint32(G)+4))
	db = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if y != db {
		g = bO
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(H)))
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if (dc^dd)&8 != 0 {
		g = bO
		goto b
	}
	if y == 0 {
		g = 1
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(H)+8))
	df = base.B2i32(uint32(y) < 3)
	if uint32(y) < 3 {
		goto bv
	}
	aq = de
bw:
	if aq != 0 {
		goto bx
	}
	bP = 4
by:
	dg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(y) < 3 {
		goto bz
	}
	ar = dg
bA:
	if ar != 0 {
		goto bB
	}
	bQ = 4
bC:
	as = bQ
	at = bP
	au = y - 1
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(as)))
	bS = *(*int32)(unsafe.Add(a, uint32(at)))
	bT = base.B2i32(bR == bS)
	if bR != bS {
		g = bT
		goto b
	}
	bU = 4
	if au != 0 {
		as = as + bU
		at = at + bU
		au = au - 1
		goto bD
	}
	g = bT
	goto b
bv:
	aq = H + 8
	goto bw
bx:
	bP = aq
	goto by
bz:
	ar = G + 8
	goto bA
bB:
	bQ = ar
	goto bC
bm:
	aV = base.F64_reinterpret_i64(n)
	goto bn
bo:
	aW = aU
	goto bp
aw:
	bW = o + -32
	aL = K
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if dj == 0 {
		goto bF
	}
	m.StepsLeft = b - 1
	dk = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if dk == 0 {
		J = 0
		goto d
	}
bF:
	m.StepsLeft = b - 1
	dl = Fn1160(m, l0, a2, aL, bW)
	a = m.M
	b = m.StepsLeft
	if dl == 0 {
		goto bG
	}
	m.StepsLeft = b - 1
	av = Fn6525(m, l0, bW, N, o+-41)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		J = av
		goto d
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	if dm == 1 {
		goto bH
	}
	ch = aL + 1
	if uint64(ch) < uint64(h) {
		aL = ch
		goto bE
	}
	goto ax
bG:
	J = 0
	goto d
bH:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075519
	J = av
	goto d
Q:
	dr = 8
	ds = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(az)+8))))
	dt = ds - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(az)+8)), uint32(dt))
	goto R
}
func Fn2101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, bE, b, I, bF, bG, ax, bH, bI, J, y, bJ, ay, bK, bL, bM int32
	var bN, K, bO, bP, bQ, s, az, bR, bS, L, aA, bT, aB, bU, bV, N int32
	var aC, bW, bX, O, aD, P, Q, bY, bZ, aE, t, b0, R, b1, S, i int32
	var b2, aF, aG, T, U, V, u, p, aH, aI, j, z, A, W, B, f int32
	var b3, b4, aJ, aK, b5, aL, b6, b7, b8, aM, b9, ca, aN, X, aO, cb int32
	var aP, v, cc, cd, Y, ce, cf, cg, ch, Z, ci, cj, aQ, aR, ck, cl int32
	var cm, aS, aT, aU, cn, co, cp, C, D, E, aV, cq, F, cr, cs, ct int32
	var cu, cv, cw, cx, aW, aX, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var aa, cI, cJ, aY, cK, cL, aZ, cM, cN, a0, cO, a1, cP, cQ, a2, cR int32
	var cS, a3, cT, cU, a4, w, cV, cW, ab, cX, cY, cZ, c0, ac, c1, c2 int32
	var a5, a6, c3, c4, c5, a7, a8, a9, c6, c7, c8, ad, c9, da, db, ba int32
	var ae, dc, dd, de, df, dg, dh, di, dj, bb, bc, dk, bd, k, be, dl int32
	var bf, dm, dn, do, dp, dq, dr, g, af, ds, bg, dt, bh, bi, du, dv int32
	var bj, bk, dw, dx, n, h, bl, bm, dy, dz, bn, bo, dA, x, dB, dC int32
	var bp, dD, dE, dF, dG, ag, bq, ah, br, dH, dI, dJ, dK, dL, dM, dN int32
	var G, ai, q, r, aj, dO, bs, dP, ak, al, am, an, ao, dQ, dR, d int32
	var e, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ap, aq, ar, as int32
	var H, at, bt, ea, bu, bv, eb, ec, au, bw, bx, by, ed, ee, o, ef int64
	var av, eg, bz, bA, eh, ei, ej, aw, bB, bC, bD, ek, el int64
	l = 0
	bE = m.G0
	b = bE - 224
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(l)
	I = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ax = *(*int32)(unsafe.Add(a, uint32(bG)))
	if base.B2i32(ax != 25515568)&base.B2i32(ax != 25515592) != 0 {
		J = l
		goto n
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(I+16))))
	if bH&96 != 0 {
		J = l
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I+24)))
	J = base.B2i32(bI == 1014)
n:
	y = 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if bJ != y {
		s = y
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(ay)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if bM != 25358736 {
		s = y
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	K = bN - 16
	bO = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if bO != bP {
		s = y
		goto h
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	s = int32(uint32(bQ) >> 7)
h:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bR = *(*int32)(unsafe.Add(a, uint32(az)+72))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+56)))
	L = *(*int32)(unsafe.Add(a, uint32(bS)+512))
	if L != 0 {
		goto y
	}
	aB = az + 72
	m.StepsLeft = c - 1
	bU = Fn6632(m, l0, aB, 64, 1)
	a = m.M
	c = m.StepsLeft
	if bU == 0 {
		goto z
	}
	N = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = N
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aC
	bW = *(*int32)(unsafe.Add(a, uint32(aB)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+56)))
	O = *(*int32)(unsafe.Add(a, uint32(bX)+512))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 148
	if O != 0 {
		aD = O
		P = N
		goto o
	}
	ap = b
	aq = N
	ar = aC
	as = l
p:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	m.G0 = ap + 224
	m.StepsLeft = c
	return as
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aD == Q {
		goto A
	}
	aE = l
B:
	t = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(Q) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	H = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 68
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 16
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25380696
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	S = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b1
	i = b + 88
	m.StepsLeft = c - 1
	b2 = Fn6586(m, l1, i, l5)
	a = m.M
	c = m.StepsLeft
	if b2 != 0 {
		goto C
	}
D:
	dR = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(dR)
q:
	d = b
	e = 0
a:
	dS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dV = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dX = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(d)+68))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+96))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+148))
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+152))
	ap = d
	aq = d8
	ar = d9
	as = e
	goto p
y:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = L
	aA = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aA
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bT
	aD = L
	P = aA
	goto o
z:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 148
	ap = b
	aq = l0 + 12
	ar = bV
	as = l
	goto p
A:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+1080)))
	aE = base.B2i32(bZ == 0)
	goto B
C:
	aF = b + 180
	aG = b + 208
	T = b + 168
	U = b + 24
	V = b + 44
	u = b + 56
	p = b + 76
	aH = b + 104
	aI = b + 120
	j = l0 + 12
	z = s
	A = Q
	W = aE
	B = l
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if f != 0 {
		d = b
		e = f
		goto a
	}
	if z&W != 0 {
		goto F
	}
	if W == 0 {
		goto r
	}
G:
	at = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if at&-4294967296 != -498216206336 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(at))))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if b5 != 25380976 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b6 = *(*int32)(unsafe.Add(a, uint32(aL+1080)))
	if b6 != 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+56)))
	aM = *(*int32)(unsafe.Add(a, uint32(b8)+516))
	if aM == 0 {
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if b9 != aM {
		goto b
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+4)))
	if ca&15 != 0 {
		goto b
	}
	C = s
	D = 1
	o = at
	E = 0
i:
	ef = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+4)))
	av = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ef | av
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eg | av
	if o&-4294967296 == av {
		goto H
	}
	if o&-17179869184 == -532575944704 {
		goto I
	}
	m.StepsLeft = c - 1
	cq = Fn6871(m, l0, i)
	a = m.M
	c = m.StepsLeft
	F = cq
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	if F == 0 {
		d = b
		e = f
		goto a
	}
	if E != 0 {
		goto K
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cT
	ba = 1
L:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	if ba&J == 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	if de != 25380976 {
		goto s
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	if df&8 == 0 {
		goto M
	}
s:
	m.StepsLeft = c - 1
	dg = Fn1967(m, l0, V, U, 1)
	a = m.M
	c = m.StepsLeft
	if dg == 0 {
		d = b
		e = f
		goto a
	}
	m.StepsLeft = c - 1
	dh = Fn1969(m, l0, p, aI, aH, U)
	a = m.M
	c = m.StepsLeft
	if dh != 0 {
		goto t
	}
	d = b
	e = f
	goto a
r:
	ea = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+4)))
	if ea<<32 == -523986010112 {
		goto N
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aF
	bv = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = S
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+168)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aG
	eb = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cb
	v = b + 160
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	ec = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(cc-16))) = ec
	cd = *(*int32)(unsafe.Add(a, uint32(v)))
	au = *(*int64)(unsafe.Add(a, uint32(b+136)))
	*(*int64)(unsafe.Add(a, uint32(cd-8))) = au
	if au&-4294967296 != -498216206336 {
		goto j
	}
	Y = base.I32_wrap_i64(au)
	ce = *(*int32)(unsafe.Add(a, uint32(Y)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+6)))
	if ch&2 == 0 {
		goto j
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	if bw&-4294967296 != -498216206336 {
		goto d
	}
	Z = base.I32_wrap_i64(bw)
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aQ = *(*int32)(unsafe.Add(a, uint32(cj)))
	if base.B2i32(aQ != 25515568)&base.B2i32(aQ != 25515592) != 0 {
		goto d
	}
	bx = *(*int64)(unsafe.Add(a, uint32(Z+16)))
	if bx&96 != 0 {
		goto d
	}
	aR = base.I32_wrap_i64(bx)
	if aR&128|base.B2i32(aR&7 == 6) != 0 {
		goto d
	}
	by = int64(*(*uint32)(unsafe.Add(a, uint32(Z+32))))
	if by == 0 {
		goto d
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(by))+8)))
	if ck&14 == 0 {
		goto j
	}
d:
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	cm = *(*int32)(unsafe.Add(a, uint32(Y+56)))
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+840))
	if aS != 0 {
		goto O
	}
	aT = Y
P:
	*(*int64)(unsafe.Add(a, uint32(cl-8))) = base.I64_extend_i32_u(aT) | -498216206336
j:
	m.StepsLeft = c - 1
	aU = Fn5155(m, l0, v, 0, aP)
	a = m.M
	c = m.StepsLeft
	if aU != 0 {
		goto Q
	}
R:
	co = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	if aU == 0 {
		d = b
		e = f
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+88))
	C = z
	D = 0
	o = ee
	E = 1
	goto i
F:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+1080)))
	if b4 == 0 {
		goto G
	}
	goto r
b:
	m.StepsLeft = c - 1
	aN = Fn1976(m, l0, l2, i)
	a = m.M
	c = m.StepsLeft
	if aN == 0 {
		d = b
		e = f
		goto a
	}
	bt = base.I64_extend_i32_u(aN) | -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	X = 1
	C = X
	D = X
	o = bt
	E = X
	goto i
N:
	m.StepsLeft = c - 1
	aO = Fn1976(m, l0, l2, i)
	a = m.M
	c = m.StepsLeft
	if aO == 0 {
		d = b
		e = f
		goto a
	}
	bu = base.I64_extend_i32_u(aO) | -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	C = z
	D = 0
	o = bu
	E = 1
	goto i
O:
	aT = aS
	goto P
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	ed = *(*int64)(unsafe.Add(a, uint32(cn-16)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ed
	goto R
H:
	F = base.I32_wrap_i64(o)
	goto J
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8428180
	if o&-519691042816 == -532575944704 {
		goto S
	}
	aV = 8529440
T:
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	m.StepsLeft = c - 1
	Fn11038(m, l0, 16, b, 1)
	a = m.M
	c = m.StepsLeft
	d = b
	e = 0
	goto a
S:
	aV = 8480040
	goto T
k:
	m.StepsLeft = c - 1
	dQ = Fn6586(m, l1, i, l5)
	a = m.M
	c = m.StepsLeft
	if dQ != 0 {
		z = C
		A = an
		W = D
		B = ao
		goto E
	}
	goto D
t:
	dj = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dj
	bb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	dk = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	bd = dk & 48
	if bd != 0 {
		goto U
	}
	k = bb
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	if dl&48 != 0 {
		goto W
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if dm != 25437567 {
		goto X
	}
	dn = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+4))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+672))
	dp = *(*int32)(unsafe.Add(a, uint32(be)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if do == dq {
		goto Y
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+9)))
	if dr != 0 {
		n = 0
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if g == 0 {
		n = g
		goto c
	}
	af = g & -1048576
	ds = *(*int32)(unsafe.Add(a, uint32(af)))
	if ds != 0 {
		n = g
		goto c
	}
	bg = af - -64
	dt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bg+int32(uint32(g)>>6)&16380-256)))))
	bh = int32(uint32(g) >> 3)
	if int32(uint32(dt)>>(uint(bh)%32))&1 != 0 {
		n = g
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(af)+32))
	du = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)+8))))
	if du != 0 {
		goto Z
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if dv == 1 {
		n = g
		goto c
	}
	bj = 1
	bk = bh&131071 + bj
	dw = 0
	dx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bg+int32(uint32(bk)>>3)&32764-256)))))
	if int32(uint32(dx)>>(uint(bk)%32))&bj == dw {
		n = g
		goto c
	}
	m.StepsLeft = c - 1
	Fn3593(m, g)
	a = m.M
	c = m.StepsLeft
	n = g
c:
	h = n
g:
	if h != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	if h == 0 {
		goto ac
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+4)))
	if dy&48 != 0 {
		goto u
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dz != 25436536 {
		goto u
	}
	bn = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 123, bn, 1)
	a = m.M
	c = m.StepsLeft
	d = b
	e = bn
	goto a
v:
	m.StepsLeft = c - 1
	ad = Fn6881(m, l0, p, T, 1018)
	a = m.M
	c = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	da = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	if ad == 0 {
		d = b
		e = f
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ba = base.B2i32(ad == db)
	goto L
e:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aF
	bA = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = S
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+168)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aG
	eh = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cU
	w = b + 160
	cV = *(*int32)(unsafe.Add(a, uint32(w)))
	ej = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(cV-16))) = ej
	cW = *(*int32)(unsafe.Add(a, uint32(w)))
	aw = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(cW-8))) = aw
	if aw&-4294967296 != -498216206336 {
		goto l
	}
	ab = base.I32_wrap_i64(aw)
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+6)))
	if c0&2 == 0 {
		goto l
	}
	bB = *(*int64)(unsafe.Add(a, uint32(u)))
	if bB&-4294967296 != -498216206336 {
		goto f
	}
	ac = base.I32_wrap_i64(bB)
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if base.B2i32(a5 != 25515568)&base.B2i32(a5 != 25515592) != 0 {
		goto f
	}
	bC = *(*int64)(unsafe.Add(a, uint32(ac+16)))
	if bC&96 != 0 {
		goto f
	}
	a6 = base.I32_wrap_i64(bC)
	if a6&128|base.B2i32(a6&7 == 6) != 0 {
		goto f
	}
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(ac+32))))
	if bD == 0 {
		goto f
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(bD))+8)))
	if c3&14 == 0 {
		goto l
	}
f:
	c4 = *(*int32)(unsafe.Add(a, uint32(w)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ab+56)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c5)+840))
	if a7 != 0 {
		goto ad
	}
	a8 = ab
ae:
	*(*int64)(unsafe.Add(a, uint32(c4-8))) = base.I64_extend_i32_u(a8) | -498216206336
l:
	m.StepsLeft = c - 1
	a9 = Fn5155(m, l0, w, 0, a4)
	a = m.M
	c = m.StepsLeft
	if a9 != 0 {
		goto af
	}
ag:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	if a9 == 0 {
		d = b
		e = f
		goto a
	}
	el = int64(*(*uint32)(unsafe.Add(a, uint32(b)+92)))
	if el<<32 != -498216206336 {
		an = A
		ao = B
		goto k
	}
	goto t
K:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[7])))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+1772))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aW = *(*int32)(unsafe.Add(a, uint32(cx)+20))
	if aW != 0 {
		goto ah
	}
ai:
	m.StepsLeft = c - 1
	cy = Fn6978(m, l0, p, i, T, u)
	a = m.M
	c = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	if cy == 0 {
		d = b
		e = f
		goto a
	}
aj:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if cH != 25380976 {
		goto e
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if bz&-4294967296 != -498216206336 {
		goto e
	}
	aa = base.I32_wrap_i64(bz)
	cI = *(*int32)(unsafe.Add(a, uint32(aa)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aY = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if base.B2i32(aY != 25515568)&base.B2i32(aY != 25515592) != 0 {
		goto e
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aa+16))))
	if cK&96 != 0 {
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aa+24)))
	if cL != 1012 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cM = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+56)))
	a0 = *(*int32)(unsafe.Add(a, uint32(cN)+512))
	if a0 != 0 {
		goto ak
	}
	a1 = aZ + 72
	m.StepsLeft = c - 1
	cP = Fn6632(m, l0, a1, 64, 1)
	a = m.M
	c = m.StepsLeft
	if cP == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a2
	cR = *(*int32)(unsafe.Add(a, uint32(a1)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+56)))
	a3 = *(*int32)(unsafe.Add(a, uint32(cS)+512))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a3
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 160
	if a3 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	goto q
am:
	m.StepsLeft = c - 1
	cB = m.T0[aX].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, p, i, T, u)
	a = m.M
	c = m.StepsLeft
	cC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	if cB == 0 {
		d = b
		e = f
		goto a
	}
	goto aj
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if aX != 0 {
		goto am
	}
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a0
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cO
	goto v
al:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cQ
	goto q
ad:
	a8 = a7
	goto ae
af:
	c6 = *(*int32)(unsafe.Add(a, uint32(w)))
	ek = *(*int64)(unsafe.Add(a, uint32(c6-16)))
	*(*int64)(unsafe.Add(a, uint32(u))) = ek
	goto ag
M:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	m.StepsLeft = c - 1
	di = Fn1969(m, l0, p, aI, aH, U)
	a = m.M
	c = m.StepsLeft
	if di != 0 {
		an = A
		ao = B
		goto k
	}
	d = b
	e = f
	goto a
m:
	if ak == 0 {
		d = b
		e = f
		goto a
	}
	an = al
	ao = am
	goto k
w:
	aj = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = r
	if r != 0 {
		goto an
	}
	bs = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(q)+84)) = bs
	if aj == 0 {
		ak = ai
		al = q
		am = r
		goto m
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aj)+792))
	*(*int32)(unsafe.Add(a, uint32(aj)+792)) = dP - 1
	ak = ai
	al = q
	am = r
	goto m
U:
	ag = B
	bq = bc
	ah = A & -256
ap:
	br = 1
	dH = *(*int32)(unsafe.Add(a, uint32(bq)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if dI != 25380976 {
		G = br
		goto x
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if dM != 25380976 {
		G = br
		goto x
	}
	m.StepsLeft = c - 1
	dN = Fn2106(m, l0, p, V)
	a = m.M
	c = m.StepsLeft
	G = dN
x:
	if bd != 0 {
		ak = G
		al = ah
		am = ag
		goto m
	}
	ai = G
	q = ah
	r = ag
	goto w
W:
	h = k
	goto g
X:
	h = k
	goto g
Y:
	h = k
	goto g
Z:
	m.StepsLeft = c - 1
	Fn3537(m, g)
	a = m.M
	c = m.StepsLeft
	h = g
	goto g
aa:
	if k != h {
		k = h
		goto V
	}
	goto ab
ac:
	bl = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, bl, 1)
	a = m.M
	c = m.StepsLeft
	d = b
	e = bl
	goto a
u:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dA = *(*int32)(unsafe.Add(a, uint32(bm)))
	x = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(x)+792))
	*(*int32)(unsafe.Add(a, uint32(x)+792)) = dB + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = x
	dC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dC
	bp = 0
	dD = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = c - 1
	dE = Fn6436(m, dD, l0, V)
	a = m.M
	c = m.StepsLeft
	if dE != bp {
		dF = *(*int32)(unsafe.Add(a, uint32(b)+76))
		dG = *(*int32)(unsafe.Add(a, uint32(dF)))
		ag = bo
		bq = dG
		ah = l0
		goto ap
	}
	ai = bp
	q = l0
	r = bo
	goto w
an:
	dO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bs = dO
	goto ao
}
func Fn2363(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var W, bv, bw, c5, c6, c7, X, Y, c8, c9, w, x, da, y, bx, db int64
	var dc, dd, Z, aa, de, df, z, A, dg, B, by, dh, di, dj, ab, ac int64
	var dk, dl, C, D, dm, E, bz, dn, do, dp, ad, ae, dq, dr, F, G int64
	var ds, H int64
	var f, I, bA, bB, dt, bC, du, bD, bE, dv, af, dw, bF, dx, bG, J int32
	var ag, dy, dz, bH, bI, dA, dB, bJ, dC, bK, bL, dD, dE, ah, dF, e int32
	var dG, bM, ai, bN, bO, bP, aj, dH, dI, bQ, dJ, dK, bR, dL, dM, dN int32
	var dO, bS, ak, dP, dQ, dR, bT, d, bU, dS, b, n, bV, dT, dU, dV int32
	var bW, bX, dW, al, bY, K, bZ, s, g, L, b0, am, b1, an, b2, b3 int32
	var ao, dX, b4, b5, ap, aq, b6, ar, b7, b8, b9, dY, o, as, at, au int32
	var av, ca, cb, aw, dZ, cc, ax, ay, d0, d1, az, aA, aB, h, d2, cd int32
	var d3, aC, ce, N, cf, t, aD, O, cg, aE, ch, aF, ci, cj, aG, d4 int32
	var ck, cl, aH, aI, cm, aJ, cn, co, cp, d5, p, aK, aL, aM, aN, cq int32
	var cr, aO, d6, cs, aP, aQ, d7, d8, aR, aS, aT, i, d9, ct, ea, P int32
	var cu, eb, ec, ed, ee, cv, Q, ef, cw, cx, eg, aU, cy, R, cz, u int32
	var aV, S, cA, aW, cB, aX, cC, cD, aY, eh, cE, cF, aZ, a0, cG, a1 int32
	var cH, cI, cJ, ei, q, a2, a3, a4, a5, cK, cL, a6, ej, cM, a7, a8 int32
	var ek, el, a9, ba, bb, j, em, cN, en, bc, cO, T, cP, v, bd, U int32
	var cQ, be, cR, bf, cS, cT, bg, eo, cU, cV, bh, bi, cW, bj, cX, cY int32
	var cZ, ep, r, bk, bl, bm, bn, c0, c1, bo, eq, c2, er, k, bp, es int32
	var bq, br, et, eu, bs, bt, bu, l, ev, c3, ew, V, c4, ex int32
	_ = dP
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(W) < 18446743571198377984 {
		goto a
	}
	f = base.I32_wrap_i64(W)
	I = f & -1048576
	bA = 3
	bB = base.I32_wrap_i64(int64(uint64(W)>>32)) & bA
	if bB != bA {
		af = bB
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(I)))
	if dt == 0 {
		goto H
	}
	dv = *(*int32)(unsafe.Add(a, uint32(f-8)))
	af = dv & 3
g:
	dw = *(*int32)(unsafe.Add(a, uint32(I)))
	if dw != 0 {
		goto a
	}
	bF = I - -64
	dx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bF+int32(uint32(f)>>6)&16380-256)))))
	bG = int32(uint32(f) >> 3)
	if int32(uint32(dx)>>(uint(bG)%32))&1 != 0 {
		goto a
	}
	J = f | af
	ag = *(*int32)(unsafe.Add(a, uint32(I)+32))
	dy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)+8))))
	if dy != 0 {
		goto I
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if dC == 1 {
		goto a
	}
	bK = 1
	bL = bG&131071 + bK
	dD = 0
	dE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bF+int32(uint32(bL)>>3)&32764-256)))))
	if int32(uint32(dE)>>(uint(bL)%32))&bK == dD {
		goto a
	}
	ah = 0
	dF = m.G0
	e = dF - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ah)
	dG = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dG+172)))
	if bM != 0 {
		goto J
	}
	bP = ah
K:
	aj = J & -1048576
	dH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dH == 0 {
		goto L
	}
	dI = *(*int32)(unsafe.Add(a, uint32(J&-8-8)))
	bQ = dI & -4
M:
	dJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	if dK != 1 {
		goto N
	}
	bS = bP
O:
	if bS == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ak == 0 {
		goto h
	}
	dP = 8
	dQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)+8))))
	dR = dQ - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ak)+8)), uint32(dR))
h:
	m.G0 = e + 16
a:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	if bv&-4294967296 == -485331304448 {
		goto P
	}
Q:
	m.StepsLeft = c
	return
H:
	bC = 7
	du = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(du<<2)+uint32(_consts[8])))
	if uint32(bC) <= uint32(bD) {
		goto R
	}
	bE = bD
S:
	af = bE
	goto g
R:
	bE = bC
	goto S
I:
	dz = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bH = 7
	bI = J & bH
	if bI == bH {
		goto T
	}
	bJ = bI
U:
	m.StepsLeft = c - 1
	Fn3508(m, dz, f&-8, bJ)
	a = m.M
	c = m.StepsLeft
	goto a
T:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA<<2)+uint32(_consts[9])))
	bJ = dB
	goto U
J:
	ai = *(*int32)(unsafe.Add(a, uint32(bM)+76))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai
	if ai != 0 {
		goto V
	}
W:
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bO)
	bP = bO
	goto K
V:
	bN = 0
	m.StepsLeft = c - 1
	Fn1154(m, ai, 8495374, bN, e+8, 31, bN)
	a = m.M
	c = m.StepsLeft
	goto W
X:
	bT = 0
	m.StepsLeft = c - 1
	Fn10874(m, bT, bT)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bQ = aj + 32
	goto M
N:
	bR = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(bR)+3444))
	if dL == 0 {
		goto X
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bR)+3440))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	m.StepsLeft = c - 1
	Fn3524(m, dN, J)
	a = m.M
	c = m.StepsLeft
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	bS = dO
	goto O
P:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bU = 0
	dS = m.G0
	b = dS - 32
	m.G0 = b
	n = base.I32_wrap_i64(bv)
	bV = n & -1048576
	dT = *(*int32)(unsafe.Add(a, uint32(bV)+32))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+16)))
	if dU != 1 {
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(dV) < 15 {
		goto b
	}
	bW = -2
	bX = int32(uint32(n) >> 3)
	dW = *(*int32)(unsafe.Add(a, uint32(n&-4096)+16))
	al = bX&511 + dW<<5
	bY = 1
	K = int32(uint32(al+bY) >> 15)
	bZ = K * -1640531527
	if uint32(bZ) <= uint32(bY) {
		goto Y
	}
	s = bZ & bW
Z:
	g = d + 1864
	L = *(*int32)(unsafe.Add(a, uint32(d)+1872))
	if L == 0 {
		az = bU
		aA = bU
		goto c
	}
	bw = *(*int64)(unsafe.Add(a, uint32(g)))
	b0 = base.I32_wrap_i64(bw) & 255
	am = int32(uint32(s) >> (uint(b0) % 32))
	b1 = 2
	an = L + am<<(uint(b1)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	b2 = 32 - b0
	b3 = L + int32(1)<<(uint(b2)%32)<<(uint(b1)%32) + am<<3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao == 0 {
		goto aa
	}
	if ao&-2 != s {
		goto i
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b3)))
	if dX != K {
		goto i
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	y = c6
j:
	ax = base.I32_wrap_i64(int64(uint64(y) >> 32))
	ay = base.I32_wrap_i64(y)
	if ay == 0 {
		goto ab
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(d0) < 2 {
		az = ax
		aA = ay
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	aC = d1
k:
	if aC == 0 {
		goto l
	}
	ce = -2
	N = int32(uint32(al) >> 15)
	cf = N * -1640531527
	if uint32(cf) <= 1 {
		goto ac
	}
	t = cf & ce
ad:
	aD = 0
	O = *(*int32)(unsafe.Add(a, uint32(d)+1872))
	if O == aD {
		aR = aD
		aS = aD
		goto d
	}
	bx = *(*int64)(unsafe.Add(a, uint32(g)))
	cg = base.I32_wrap_i64(bx) & 255
	aE = int32(uint32(t) >> (uint(cg) % 32))
	ch = 2
	aF = O + aE<<(uint(ch)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	ci = 32 - cg
	cj = O + int32(1)<<(uint(ci)%32)<<(uint(ch)%32) + aE<<3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cj
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG == 0 {
		goto ae
	}
	if aG&-2 != t {
		goto m
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if d4 != N {
		goto m
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	B = dc
n:
	aP = base.I32_wrap_i64(int64(uint64(B) >> 32))
	aQ = base.I32_wrap_i64(B)
	if aQ == 0 {
		goto af
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(d7) < 2 {
		aR = aP
		aS = aQ
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	P = d8
o:
	if P != 0 {
		goto ag
	}
ah:
	ec = *(*int32)(unsafe.Add(a, uint32(n)))
	ed = *(*int32)(unsafe.Add(a, uint32(bV)+32))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+16)))
	if ee == 1 {
		goto ai
	}
	cv = ec
aj:
	Q = *(*int32)(unsafe.Add(a, uint32(cv)))
	if Q == 0 {
		goto b
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if ef&128 != 0 {
		goto b
	}
	cw = -2
	cx = int32(uint32(Q) >> 3)
	eg = *(*int32)(unsafe.Add(a, uint32(Q&-4096)+16))
	aU = cx&511 + eg<<5
	cy = 1
	R = int32(uint32(aU+cy) >> 15)
	cz = R * -1640531527
	if uint32(cz) <= uint32(cy) {
		goto ak
	}
	u = cz & cw
al:
	aV = 0
	S = *(*int32)(unsafe.Add(a, uint32(d)+1872))
	if S == aV {
		a9 = aV
		ba = aV
		goto e
	}
	by = *(*int64)(unsafe.Add(a, uint32(g)))
	cA = base.I32_wrap_i64(by) & 255
	aW = int32(uint32(u) >> (uint(cA) % 32))
	cB = 2
	aX = S + aW<<(uint(cB)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	cC = 32 - cA
	cD = S + int32(1)<<(uint(cC)%32)<<(uint(cB)%32) + aW<<3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cD
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == 0 {
		goto am
	}
	if aY&-2 != u {
		goto p
	}
	eh = *(*int32)(unsafe.Add(a, uint32(cD)))
	if eh != R {
		goto p
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+16))
	E = di
q:
	a7 = base.I32_wrap_i64(int64(uint64(E) >> 32))
	a8 = base.I32_wrap_i64(E)
	if a8 == 0 {
		goto an
	}
	ek = *(*int32)(unsafe.Add(a, uint32(a7)))
	if uint32(ek) < 2 {
		a9 = a7
		ba = a8
		goto e
	}
	el = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	bc = el
r:
	if bc == 0 {
		goto l
	}
	cO = -2
	T = int32(uint32(aU) >> 15)
	cP = T * -1640531527
	if uint32(cP) <= 1 {
		goto ao
	}
	v = cP & cO
ap:
	bd = 0
	U = *(*int32)(unsafe.Add(a, uint32(d)+1872))
	if U == bd {
		bs = bd
		bt = bd
		goto f
	}
	bz = *(*int64)(unsafe.Add(a, uint32(g)))
	cQ = base.I32_wrap_i64(bz) & 255
	be = int32(uint32(v) >> (uint(cQ) % 32))
	cR = 2
	bf = U + be<<(uint(cR)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bf
	cS = 32 - cQ
	cT = U + int32(1)<<(uint(cS)%32)<<(uint(cR)%32) + be<<3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cT
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg == 0 {
		goto aq
	}
	if bg&-2 != v {
		goto s
	}
	eo = *(*int32)(unsafe.Add(a, uint32(cT)))
	if eo != T {
		goto s
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+16))
	H = do
t:
	bq = base.I32_wrap_i64(int64(uint64(H) >> 32))
	br = base.I32_wrap_i64(H)
	if br == 0 {
		goto ar
	}
	et = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(et) < 2 {
		bs = bq
		bt = br
		goto f
	}
	eu = *(*int32)(unsafe.Add(a, uint32(br)+4))
	V = eu
u:
	if V == 0 {
		goto b
	}
	c4 = V + int32(uint32(aU)>>5)&1023<<2
	ex = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = int32(int64(ex) | int64(int32(1)<<(uint(cx)%32)))
b:
	m.G0 = b + 32
	goto Q
Y:
	s = bW
	goto Z
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	aB = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = c - 1
	h = Fn1061(m, aB)
	a = m.M
	c = m.StepsLeft
	if h == 0 {
		goto v
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	cd = 0
	if base.B2i32(d2&3 == cd)|base.B2i32(aB == cd) != 0 {
		goto v
	}
	base.MemoryFill(m, h, int32(0), aB)
v:
	if h != 0 {
		goto as
	}
at:
	aC = 0
	goto k
aa:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	y = c5
	goto j
i:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(b4)
	b5 = -1
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ap = L
	aq = 1
	b6 = am
	ar = ao
	b7 = b4
	b8 = an
	X = bw
	Y = c7
au:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b9 = b + 8
	if b7 != 0 {
		o = ap
		as = b9
		w = X
		x = Y
		at = 1
		goto w
	}
	if ar == 1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ar | 1
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+1864))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+1872))
	o = dY
	as = b + 16
	w = c9
	x = Y
	at = 0
w:
	au = (aq + b6) & int32(int64(b5<<(uint(b2)%32))^int64(b5))
	av = o + au<<2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	if o != 0 {
		goto aw
	}
	ca = 0
ax:
	cb = o + ca<<2 + au<<3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cb
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw != 0 {
		goto ay
	}
	cc = as
az:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	da = *(*int64)(unsafe.Add(a, uint32(cc)))
	y = da
	goto j
av:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	o = ap
	as = b9
	w = X
	x = c8
	at = 1
	goto w
aw:
	ca = int32(1) << (uint(32-base.I32_wrap_i64(w)&255) % 32)
	goto ax
x:
	ap = o
	aq = aq + 1
	b6 = au
	ar = aw
	b7 = at
	b8 = av
	X = w
	Y = x
	goto au
ay:
	if aw&-2 != s {
		goto x
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if dZ != K {
		goto x
	}
	cc = b + 16
	goto az
ab:
	az = ax
	aA = 0
	goto c
as:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	m.StepsLeft = c - 1
	d3 = Fn2607(m, g, b+16, b+8, b+28)
	a = m.M
	c = m.StepsLeft
	if d3 == 0 {
		m.StepsLeft = c - 1
		Fn1062(m, h)
		a = m.M
		c = m.StepsLeft
		goto at
	}
	base.MemoryFill(m, h, int32(0), int32(4096))
	aC = h
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	bu = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = c - 1
	l = Fn1061(m, bu)
	a = m.M
	c = m.StepsLeft
	if l == 0 {
		goto y
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(l-4))))
	c3 = 0
	if base.B2i32(ev&3 == c3)|base.B2i32(bu == c3) != 0 {
		goto y
	}
	base.MemoryFill(m, l, int32(0), bu)
y:
	if l != 0 {
		goto aA
	}
aB:
	V = 0
	goto u
l:
	er = m.G0
	k = er - 1056
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 8514157
	bp = k + 32
	m.StepsLeft = c - 1
	Fn3720(m, bp, 8452071, k+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	es = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = c - 1
	Fn973(m, es, 8631474, k)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = bp
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	t = ce
	goto ad
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	aT = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = c - 1
	i = Fn1061(m, aT)
	a = m.M
	c = m.StepsLeft
	if i == 0 {
		goto z
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(i-4))))
	ct = 0
	if base.B2i32(d9&3 == ct)|base.B2i32(aT == ct) != 0 {
		goto z
	}
	base.MemoryFill(m, i, int32(0), aT)
z:
	if i != 0 {
		goto aC
	}
aD:
	P = 0
	goto o
ae:
	db = *(*int64)(unsafe.Add(a, uint32(b)+16))
	B = db
	goto n
m:
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ck)
	cl = -1
	dd = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aH = O
	aI = 1
	cm = aE
	aJ = aG
	cn = ck
	co = aF
	Z = bx
	aa = dd
aE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cp = b + 8
	if cn != 0 {
		p = aH
		aK = cp
		z = Z
		A = aa
		aL = 1
		goto A
	}
	if aJ == 1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = aJ | 1
	df = *(*int64)(unsafe.Add(a, uint32(d)+1864))
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+1872))
	p = d5
	aK = b + 16
	z = df
	A = aa
	aL = 0
A:
	aM = (aI + cm) & int32(int64(cl<<(uint(ci)%32))^int64(cl))
	aN = p + aM<<2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	if p != 0 {
		goto aG
	}
	cq = 0
aH:
	cr = p + cq<<2 + aM<<3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cr
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO != 0 {
		goto aI
	}
	cs = aK
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	dg = *(*int64)(unsafe.Add(a, uint32(cs)))
	B = dg
	goto n
aF:
	de = *(*int64)(unsafe.Add(a, uint32(b)+16))
	p = aH
	aK = cp
	z = Z
	A = de
	aL = 1
	goto A
aG:
	cq = int32(1) << (uint(32-base.I32_wrap_i64(z)&255) % 32)
	goto aH
B:
	aH = p
	aI = aI + 1
	cm = aM
	aJ = aO
	cn = aL
	co = aN
	Z = z
	aa = A
	goto aE
aI:
	if aO&-2 != t {
		goto B
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if d6 != N {
		goto B
	}
	cs = b + 16
	goto aJ
af:
	aR = aP
	aS = 0
	goto d
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	m.StepsLeft = c - 1
	ea = Fn2607(m, g, b+16, b+8, b+28)
	a = m.M
	c = m.StepsLeft
	if ea == 0 {
		m.StepsLeft = c - 1
		Fn1062(m, i)
		a = m.M
		c = m.StepsLeft
		goto aD
	}
	base.MemoryFill(m, i, int32(0), int32(4096))
	P = i
	goto o
ag:
	cu = P + int32(uint32(al)>>5)&1023<<2
	eb = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = int32(int64(eb) | int64(int32(1)<<(uint(bX)%32)))
	goto ah
ai:
	cv = n
	goto aj
ak:
	u = cw
	goto al
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	bb = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = c - 1
	j = Fn1061(m, bb)
	a = m.M
	c = m.StepsLeft
	if j == 0 {
		goto C
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(j-4))))
	cN = 0
	if base.B2i32(em&3 == cN)|base.B2i32(bb == cN) != 0 {
		goto C
	}
	base.MemoryFill(m, j, int32(0), bb)
C:
	if j != 0 {
		goto aK
	}
aL:
	bc = 0
	goto r
am:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	E = dh
	goto q
p:
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(cE)
	cF = -1
	dj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aZ = S
	a0 = 1
	cG = aW
	a1 = aY
	cH = aX
	cI = cE
	ab = by
	ac = dj
aM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cJ = b + 8
	if cI != 0 {
		q = aZ
		a2 = cJ
		C = ab
		D = ac
		a3 = 1
		goto D
	}
	if a1 == 1 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = a1 | 1
	dl = *(*int64)(unsafe.Add(a, uint32(d)+1864))
	ei = *(*int32)(unsafe.Add(a, uint32(d)+1872))
	q = ei
	a2 = b + 16
	C = dl
	D = ac
	a3 = 0
D:
	a4 = (a0 + cG) & int32(int64(cF<<(uint(cC)%32))^int64(cF))
	a5 = q + a4<<2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	if q != 0 {
		goto aO
	}
	cK = 0
aP:
	cL = q + cK<<2 + a4<<3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cL
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 != 0 {
		goto aQ
	}
	cM = a2
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	dm = *(*int64)(unsafe.Add(a, uint32(cM)))
	E = dm
	goto q
aN:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+16))
	q = aZ
	a2 = cJ
	C = ab
	D = dk
	a3 = 1
	goto D
aO:
	cK = int32(1) << (uint(32-base.I32_wrap_i64(C)&255) % 32)
	goto aP
E:
	aZ = q
	a0 = a0 + 1
	cG = a4
	a1 = a6
	cH = a5
	cI = a3
	ab = C
	ac = D
	goto aM
aQ:
	if a6&-2 != u {
		goto E
	}
	ej = *(*int32)(unsafe.Add(a, uint32(cL)))
	if ej != R {
		goto E
	}
	cM = b + 16
	goto aR
an:
	a9 = a7
	ba = 0
	goto e
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	m.StepsLeft = c - 1
	en = Fn2607(m, g, b+16, b+8, b+28)
	a = m.M
	c = m.StepsLeft
	if en == 0 {
		m.StepsLeft = c - 1
		Fn1062(m, j)
		a = m.M
		c = m.StepsLeft
		goto aL
	}
	base.MemoryFill(m, j, int32(0), int32(4096))
	bc = j
	goto r
ao:
	v = cO
	goto ap
aq:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+16))
	H = dn
	goto t
s:
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(cU)
	cV = -1
	dp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bh = U
	bi = 1
	cW = be
	bj = bg
	cX = bf
	cY = cU
	ad = bz
	ae = dp
aS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cZ = b + 8
	if cY != 0 {
		r = bh
		bk = cZ
		F = ad
		G = ae
		bl = 1
		goto F
	}
	if bj == 1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = bj | 1
	dr = *(*int64)(unsafe.Add(a, uint32(d)+1864))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+1872))
	r = ep
	bk = b + 16
	F = dr
	G = ae
	bl = 0
F:
	bm = (bi + cW) & int32(int64(cV<<(uint(cS)%32))^int64(cV))
	bn = r + bm<<2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn
	if r != 0 {
		goto aU
	}
	c0 = 0
aV:
	c1 = r + c0<<2 + bm<<3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo != 0 {
		goto aW
	}
	c2 = bk
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	ds = *(*int64)(unsafe.Add(a, uint32(c2)))
	H = ds
	goto t
aT:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	r = bh
	bk = cZ
	F = ad
	G = dq
	bl = 1
	goto F
aU:
	c0 = int32(1) << (uint(32-base.I32_wrap_i64(F)&255) % 32)
	goto aV
G:
	bh = r
	bi = bi + 1
	cW = bm
	bj = bo
	cX = bn
	cY = bl
	ad = F
	ae = G
	goto aS
aW:
	if bo&-2 != v {
		goto G
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c1)))
	if eq != T {
		goto G
	}
	c2 = b + 16
	goto aX
ar:
	bs = bq
	bt = 0
	goto f
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	m.StepsLeft = c - 1
	ew = Fn2607(m, g, b+16, b+8, b+28)
	a = m.M
	c = m.StepsLeft
	if ew == 0 {
		m.StepsLeft = c - 1
		Fn1062(m, l)
		a = m.M
		c = m.StepsLeft
		goto aB
	}
	base.MemoryFill(m, l, int32(0), int32(4096))
	V = l
	goto u
}
func Fn2469(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dJ, bg, n, N, dK, bh, dL, bi, dM, dN, dO, bj, v, O, dP, an int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, o, d0, ao, bk, ap, d1 int32
	var d2, d3, aq, d4, d5, P, d6, d7, bl, d8, bm, bn, d9, bo, ea, bp int32
	var f, bq, br, bs, p, w, Q, eb, ec, ed, bt, R, ee, S, ar, x int32
	var i, T, ef, eg, as, at, eh, ei, U, ej, V, ek, W, au, q, X int32
	var el, av, aw, bu, bv, ax, bw, bx, Y, ay, c, j, em, r, by, bz int32
	var en, eo, ep, az, bA, y, bB, bC, bD, aA, bE, bF, Z, aB, aC, aD int32
	var bG, eq, bH, bI, aE, bJ, aF, bK, bL, aG, aH, bM, bN, er, aI, bO int32
	var aJ, bP, s, k, es, et, bQ, eu, bR, ev, ew, bS, aK, ex, ey, aa int32
	var ez, eA, bT, bU, bV, eB, z, aL, bW, bX, bY, bZ, b0, b1, b2, A int32
	var b3, b4, t, B, eC, b5, eD, C, eE, eF, b6, b7, ab, aM, aN, eG int32
	var b8, b9, aO, aP, aQ, eH, ca, cb, aR, D, cc, E, eI, cd, ce, eJ int32
	var cf, eK, cg, ch, eL, ac, eM, ci, cj, eN, ad, eO, g, e, ae, ck int32
	var eP, cl, cm, cn, aS, co, eQ, eR, cp, cq, eS, eT, eU, cr, cs, eV int32
	var eW, ct, F, cu, cv, cw, aT, cx, cy, af, aU, aV, cz, eX, cA, cB int32
	var aW, cC, cD, aX, cE, aY, cF, eY, aZ, cG, cH, G, eZ, ag, e0, cI int32
	var e1, e2, e3, cJ, e4, cK, e5, cL, cM, cN, e6, e7, e8, h, e9, ah int32
	var fa, H, cO, a0, cP, ai, cQ, a1, cR, a2, cS, cT, cU, cV, fb, cW int32
	var cX, cY, cZ, c0, a3, a4, a5, c1, c2, fc, c3, c4, c5, c6, c7, c8 int32
	var fd, fe, aj, ff, fg, fh, c9, I, ak, fi, a6, fj, fk, fl, fm, fn int32
	var fo, fp, fq, fr, fs, l, J, ft, fu, da, fv, fw, fx, db, fy, fz int32
	var fA, fB, fC, fD, fE, fF, K, u, dc, a7, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, a8, dd, d, fQ, fR, fS, L, de, a9, df, al, dg int32
	var dh, di, dj, ba, dk, dl, dm, fT, dn, do, dp, dq, dr, bb, bc, bd int32
	var ds, fU, dt, du, dv, be, bf, dw, fV, fW, dx, dy, fX, fY, am, fZ int32
	var dz, f0, dA, f1, f2, f3 int32
	var dB, dC, f4, dD, dE, dF, dG, dH, dI int64
	_, _, _, _, _, _, _, _, _, _, _ = dN, dO, ed, eh, ei, el, ez, fg, fZ, f2, f3
	dJ = m.G0
	bg = 16
	n = dJ - bg
	m.G0 = n
	dB = *(*int64)(unsafe.Add(a, uint32(l0+bg)))
	if dB&-4294967296 == -523986010112 {
		goto b
	}
	N = base.I32_wrap_i64(dB)
	if N == 0 {
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(N)+108))
	if dK != 0 {
		goto x
	}
y:
	bh = l0 & -1048576
	dL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if dL == 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	bj = l0 + 16
	dC = *(*int64)(unsafe.Add(a, uint32(bj)))
	if uint64(dC) < 18446743571198377984 {
		goto d
	}
	v = base.I32_wrap_i64(dC)
	O = v & -1048576
	dP = *(*int32)(unsafe.Add(a, uint32(O)))
	if dP != 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(O)+32))
	dQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an)+8))))
	if dQ == 0 {
		goto d
	}
	dR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O+int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(dR)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto d
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if dS == 1 {
		goto B
	}
C:
	dX = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, dX, v, dZ)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(bj))) = -523986010112
	if l2 == 0 {
		goto b
	}
	f4 = int64(*(*uint32)(unsafe.Add(a, uint32(l0+60))))
	if f4<<32 != -523986010112 {
		goto b
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if base.B2i32(dD&-4294967296 == -523986010112)|base.B2i32(dD&4294967295 == 0) != 0 {
		goto b
	}
	o = l2 & -4
	switch l2&3 - 1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	Fn2455(m, d0)
	a = m.M
	b = m.StepsLeft
b:
	dE = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	if dE&-4294967296 == -523986010112 {
		goto n
	}
	g = base.I32_wrap_i64(dE)
	e = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = e & -1048576
	ck = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	eP = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	if eP != 4 {
		goto o
	}
	cl = int32(uint32(e) >> 3)
	cm = cl & 131071
	cn = int32(1) << (uint(cl) % 32)
	aS = ae - -64
	co = aS + int32(uint32(e)>>6)&16380 - 256
	eQ = 0
	eR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(co)))))
	if cn&eR == eQ {
		goto G
	}
H:
	eU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(co)))))
	if eU&cn != 0 {
		goto o
	}
	cr = 1
	cs = cm + cr
	eV = 0
	eW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aS+int32(uint32(cs)>>3)&32764-256)))))
	if int32(uint32(eW)>>(uint(cs)%32))&cr == eV {
		goto e
	}
o:
	ct = *(*int32)(unsafe.Add(a, uint32(ck)+1324))
	F = *(*int32)(unsafe.Add(a, uint32(ct)+48))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+40)))
	cv = 32 - cu
	if F != 0 {
		goto I
	}
	cw = 0
J:
	aT = F + cw<<2
	cx = -2
	cy = e * -480352335
	if uint32(cy) <= 1 {
		goto K
	}
	af = cy & cx
L:
	aU = int32(uint32(af) >> (uint(cu) % 32))
	aV = aT + aU<<3
	cz = *(*int32)(unsafe.Add(a, uint32(F+aU<<2)))
	if cz == 0 {
		G = aV
		goto h
	}
	if af == cz&-2 {
		goto M
	}
N:
	cA = -1
	cB = int32(int64(cA<<(uint(cv)%32)) ^ int64(cA))
	aW = cB & (aU + 1)
	cC = aT + aW<<3
	cD = *(*int32)(unsafe.Add(a, uint32(F+aW<<2)))
	if cD == 0 {
		G = cC
		goto h
	}
	aX = 2
	cE = aW
	aY = cC
	cF = cD
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == cF&-2 {
		goto P
	}
Q:
	aZ = (aX + cE) & cB
	cG = aT + aZ<<3
	cH = *(*int32)(unsafe.Add(a, uint32(F+aZ<<2)))
	if cH != 0 {
		aX = aX + 1
		cE = aZ
		aY = cG
		cF = cH
		goto O
	}
	G = cG
h:
	eZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(eZ+16)))
	e0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	cI = e0 - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cI
	e1 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if cI|e1 != 0 {
		goto e
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if e2 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+45)))
	if e3&8 == 0 {
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	e4 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	if e4 != 4 {
		goto p
	}
	cK = ae - -64
	e5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cK+int32(uint32(e)>>6)&16380-256)))))
	cL = int32(uint32(e) >> 3)
	if int32(uint32(e5)>>(uint(cL)%32))&1 != 0 {
		goto p
	}
	cM = 1
	cN = cL&131071 + cM
	e6 = 0
	e7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cK+int32(uint32(cN)>>3)&32764-256)))))
	if int32(uint32(e7)>>(uint(cN)%32))&cM == e6 {
		goto e
	}
p:
	e8 = *(*int32)(unsafe.Add(a, uint32(cJ)+1324))
	h = e8 + 32
	e9 = m.G0
	ah = e9 - 16
	m.G0 = ah
	fa = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if fa == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cO = -2
	a0 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	cP = a0 * -480352335
	if uint32(cP) <= 1 {
		goto R
	}
	ai = cP & cO
S:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	a1 = int32(uint32(ai) >> (uint(cQ) % 32))
	cR = H + a1<<2
	a2 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if a2 == 0 {
		goto c
	}
	cS = 32 - cQ
	if H != 0 {
		goto T
	}
	cT = 0
U:
	cU = H + cT<<2
	if ai == a2&-2 {
		goto V
	}
W:
	cW = -1
	cX = int32(int64(cW<<(uint(cS)%32)) ^ int64(cW))
	cY = cX & (a1 + 1)
	cZ = H + cY<<2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if c0 == 0 {
		goto c
	}
	a3 = 2
	a4 = cY
	a5 = c0
	c1 = cZ
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == a5&-2 {
		goto Y
	}
Z:
	c3 = (a3 + a4) & cX
	c4 = H + c3<<2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if c5 != 0 {
		a3 = a3 + 1
		a4 = c3
		a5 = c5
		c1 = c4
		goto X
	}
c:
	m.G0 = ah + 16
	fh = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = fh & -2049
e:
	dF = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if base.B2i32(dF&-4294967296 == -523986010112)|base.B2i32(dF&4294967295 == 0) != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn2455(m, e)
	a = m.M
	b = m.StepsLeft
q:
	c9 = l0 + 56
	dG = *(*int64)(unsafe.Add(a, uint32(c9)))
	if uint64(dG) < 18446743571198377984 {
		goto f
	}
	I = base.I32_wrap_i64(dG)
	ak = I & -1048576
	fi = *(*int32)(unsafe.Add(a, uint32(ak)))
	if fi != 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	fj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6)+8))))
	if fj == 0 {
		goto f
	}
	fk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak+int32(uint32(I)>>6)&16380-192)))))
	if int32(uint32(fk)>>(uint(int32(uint32(I)>>3))%32))&1 != 0 {
		goto f
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+16)))
	if fl == 1 {
		goto aa
	}
ab:
	fq = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(I&-4096)+4)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, fq, I, fs)
	a = m.M
	b = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(c9))) = -523986010112
	if g == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if l == 0 {
		goto i
	}
	J = l & -1048576
	ft = *(*int32)(unsafe.Add(a, uint32(J)))
	if ft == 0 {
		goto ac
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l-8)))
	da = fu & -4
ad:
	fv = *(*int32)(unsafe.Add(a, uint32(da)))
	fw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fv)+8))))
	if fw == 0 {
		goto i
	}
	fx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(fx)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(J)+32))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(db)+16)))
	if fy == 1 {
		goto ae
	}
af:
	fD = *(*int32)(unsafe.Add(a, uint32(db)+4))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, fD, l, fF)
	a = m.M
	b = m.StepsLeft
i:
	dH = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(dH) < 18446743571198377984 {
		goto a
	}
	K = base.I32_wrap_i64(dH)
	u = K & -1048576
	dc = *(*int32)(unsafe.Add(a, uint32(u)))
	if dc == 0 {
		goto ag
	}
	d = dc
ah:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if fQ != 1 {
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if g == fR {
		goto ai
	}
	fS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fS == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	de = -2
	a9 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	df = a9 * -480352335
	if uint32(df) <= 1 {
		goto aj
	}
	al = df & de
ak:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dh = int32(uint32(al) >> (uint(dg) % 32))
	di = dh << 2
	dj = L + di
	ba = *(*int32)(unsafe.Add(a, uint32(dj)))
	if ba == 0 {
		goto a
	}
	dk = 32 - dg
	if L != 0 {
		goto al
	}
	dl = 0
am:
	dm = L + dl<<2
	if al == ba&-2 {
		goto an
	}
ao:
	dn = -1
	do = int32(int64(dn<<(uint(dk)%32)) ^ int64(dn))
	dp = do & (dh + 1)
	dq = L + dp<<2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if dr == 0 {
		goto a
	}
	bb = 2
	bc = dr
	bd = dp
	ds = dq
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == bc&-2 {
		goto aq
	}
ar:
	dt = (bb + bd) & do
	du = L + dt<<2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if dv != 0 {
		bb = bb + 1
		bc = dv
		bd = dt
		ds = du
		goto ap
	}
a:
	dz = l0 & -1048576
	f0 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if f0 == 0 {
		goto as
	}
at:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = n + 16
	m.StepsLeft = b
	return
x:
	*(*int32)(unsafe.Add(a, uint32(N)+108)) = 0
	goto y
z:
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+32))
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dM == 5 {
		goto au
	}
av:
	dO = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bi)+48)), base.Ui32(int32(120))))
	goto A
au:
	dN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bi)+56)), base.Ui32(int32(120))))
	goto av
B:
	dT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+68))
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV+172)))
	if dU != dW {
		goto d
	}
	goto C
F:
	bo = 0
	ea = m.G0
	bp = 32
	f = ea - bp
	m.G0 = f
	bq = *(*int32)(unsafe.Add(a, uint32(o)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bo
	br = o + bp
	m.StepsLeft = b - 1
	bs = Fn7352(m, bq, f+8)
	a = m.M
	b = m.StepsLeft
	if bs == bo {
		Y = br
		goto l
	}
	p = bq
	w = bs
	Q = br
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+24)))
	if uint32((ec-1)&255) < 2 {
		Y = Q
		goto l
	}
	ed = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(w)+280)), base.Ui32(int32(1))))
	bt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+276))))
	R = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if R != 0 {
		goto ax
	}
ay:
	eh = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(w)+280)), base.Ui32(int32(1))))
j:
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	bw = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	m.StepsLeft = b - 1
	bx = Fn7352(m, bw, f+8)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		p = bw
		w = bx
		Q = ax
		goto aw
	}
	Y = ax
l:
	ay = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	m.G0 = f + 32
	c = *(*int32)(unsafe.Add(a, uint32(ay)+136))
	j = *(*int32)(unsafe.Add(a, uint32(o)+20))
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(em)+300))
	by = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if uint32(by) <= uint32(j) {
		goto az
	}
aA:
	eo = *(*int32)(unsafe.Add(a, uint32(r)+76))
	ci = eo
	cj = -1
aB:
	eN = m.G0
	ad = eN - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(ad))) = cj
	m.StepsLeft = b - 1
	eO = Fn10873(m, 8584077, ad)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = eO
	base.Wasm_trap_unreachable()
	for {
	}
E:
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	m.StepsLeft = b - 1
	Fn2455(m, d9)
	a = m.M
	b = m.StepsLeft
	goto b
D:
	ao = *(*int32)(unsafe.Add(a, uint32(o)+60))
	bk = ao & 3
	if 2 <= uint32(bk) {
		goto aC
	}
	aq = ao & -4
	d4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)))))
	if d4&1 != 0 {
		goto aD
	}
	P = aq
aE:
	d6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	if d6&1 != 0 {
		goto aF
	}
	bl = P
aG:
	d8 = *(*int32)(unsafe.Add(a, uint32(bl+32)))
	bm = d8
aH:
	bn = bm
aI:
	m.StepsLeft = b - 1
	Fn2455(m, bn)
	a = m.M
	b = m.StepsLeft
	goto b
aJ:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	if bk == 3 {
		goto aJ
	}
	ap = ao & -4
	d1 = 0
	d2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	if d2&1 == d1 {
		bm = ap
		goto aH
	}
	d3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	bn = d3 & -8
	goto aI
aD:
	d5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)))))
	P = d5 & -8
	goto aE
aF:
	d7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	bl = d7 & -8
	goto aG
aK:
	m.StepsLeft = b - 1
	Fn10874(m, q, U)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	m.StepsLeft = b - 1
	Fn10874(m, x, R)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	ei = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(w)+280)), base.Ui32(int32(1))))
	U = *(*int32)(unsafe.Add(a, uint32(i)+132))
	if U == 0 {
		goto j
	}
	ej = *(*int32)(unsafe.Add(a, uint32(i)+16))
	V = p - ej
	ek = *(*int32)(unsafe.Add(a, uint32(i)+128))
	W = 0
	au = U
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(uint32(au-W)>>1) + W
	if uint32(U) <= uint32(q) {
		goto aK
	}
	X = *(*int32)(unsafe.Add(a, uint32(ek+q<<2)))
	if X != V {
		goto aO
	}
	bu = 12
	m.StepsLeft = b - 1
	Fn7090(m, f+bu, i+104, q, i+84)
	a = m.M
	b = m.StepsLeft
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if uint32(bu) < uint32(bv) {
		goto j
	}
	if int32(1)<<(uint(bv)%32)&4246 != 0 {
		Y = Q
		goto l
	}
	goto j
ax:
	ee = *(*int32)(unsafe.Add(a, uint32(bt)))
	S = 0
	ar = R
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(uint32(ar-S)>>1) + S
	if uint32(R) <= uint32(x) {
		goto aL
	}
	i = *(*int32)(unsafe.Add(a, uint32(ee+x<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ef = base.B2i32(uint32(p) < uint32(T))
	if ef == 0 {
		goto aQ
	}
aR:
	if uint32(p) < uint32(T) {
		goto aS
	}
	as = ar
aT:
	if uint32(p) < uint32(T) {
		goto aU
	}
	at = x + 1
aV:
	if as != at {
		S = at
		ar = as
		goto aP
	}
	goto ay
aQ:
	eg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(p) < uint32(T+eg) {
		goto aM
	}
	goto aR
aS:
	as = x
	goto aT
aU:
	at = S
	goto aV
aO:
	el = base.B2i32(uint32(V) < uint32(X))
	if uint32(V) < uint32(X) {
		goto aW
	}
	av = au
aX:
	if uint32(V) < uint32(X) {
		goto aY
	}
	aw = q + 1
aZ:
	if av != aw {
		W = aw
		au = av
		goto aN
	}
	goto j
aW:
	av = q
	goto aX
aY:
	aw = W
	goto aZ
g:
	goto b
a0:
	ep = *(*int32)(unsafe.Add(a, uint32(r)+28))
	az = *(*int32)(unsafe.Add(a, uint32(ep+bz<<2)))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+76))
	if uint32(bA) <= uint32(az) {
		ci = bA
		cj = az
		goto aB
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	bC = 32 - bB
	if y != 0 {
		goto a1
	}
	bD = 0
a2:
	aA = y + bD<<2
	bE = -2
	bF = j * -1640531527
	if uint32(bF) <= 1 {
		goto a3
	}
	Z = bF & bE
a4:
	aB = int32(uint32(Z) >> (uint(bB) % 32))
	aC = aA + aB<<3
	aD = y + aB<<2
	bG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bG == 0 {
		s = aC
		k = aD
		goto k
	}
	if Z == bG&-2 {
		goto a5
	}
a6:
	bH = -1
	bI = int32(int64(bH<<(uint(bC)%32)) ^ int64(bH))
	aE = bI & (aB + 1)
	bJ = aA + aE<<3
	aF = y + aE<<2
	bK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bK == 0 {
		s = bJ
		k = aF
		goto k
	}
	bL = aE
	aG = bJ
	aH = 2
	bM = bK
	bN = aF
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == bM&-2 {
		goto a8
	}
a9:
	aI = (bL + aH) & bI
	bO = aA + aI<<3
	aJ = y + aI<<2
	bP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bP != 0 {
		bL = aI
		aG = bO
		aH = aH + 1
		bM = bP
		bN = aJ
		goto a7
	}
	s = bO
	k = aJ
k:
	es = *(*int32)(unsafe.Add(a, uint32(r)+72))
	et = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bQ = et - 1
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bQ
	if bQ != 0 {
		goto g
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if eu&1 != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
bb:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bS = 1
	aK = ew - bS
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aK
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ey != 0 {
		goto bc
	}
	aa = 0
bd:
	if base.B2i32(uint32(aa) < 5)|base.B2i32(uint32(int32(uint32(aa)>>2)) < uint32(aK)) == 0 {
		goto be
	}
	bT = aK
bf:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eB = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(eB)+300))
	aL = *(*int32)(unsafe.Add(a, uint32(z)+108))
	if aL != 0 {
		goto bg
	}
bh:
	if bU != 0 {
		goto g
	}
bi:
	eJ = *(*int32)(unsafe.Add(a, uint32(ay)+140))
	cf = eJ + int32(uint32(j)>>3)&536870908
	eK = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = eK & base.I32_rotl(int32(-2), j)
	if bT|bV != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 0
	goto g
az:
	bz = j - by
	en = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if uint32(bz) < uint32(en) {
		goto a0
	}
	goto aA
a1:
	bD = int32(1) << (uint(bC) % 32)
	goto a2
a3:
	Z = bE
	goto a4
a5:
	eq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if eq == j {
		s = aC
		k = aD
		goto k
	}
	goto a6
a8:
	er = *(*int32)(unsafe.Add(a, uint32(aG)))
	if er == j {
		s = aG
		k = bN
		goto k
	}
	goto a9
ba:
	bR = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	ev = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ev + bR
	goto bb
bc:
	aa = bS << (uint(32-ex) % 32)
	goto bd
be:
	m.StepsLeft = b - 1
	ez = Fn2608(m, c+40, int32(uint32(aa)>>1))
	a = m.M
	b = m.StepsLeft
	eA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bT = eA
	goto bf
r:
	eL = m.G0
	ac = eL - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(ac))) = cg
	m.StepsLeft = b - 1
	eM = Fn10873(m, 8584077, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = eM
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	bW = *(*int32)(unsafe.Add(a, uint32(z)+104))
	if bV != 0 {
		goto bj
	}
	E = 0
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(E+bW))))
	if eI == 13 {
		goto bl
	}
bm:
	ce = E + 1
	if aL != ce {
		E = ce
		goto bk
	}
	goto bh
bj:
	bX = es + az*28
	bY = -1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	b0 = 32 - bZ
	b1 = int32(int64(bY<<(uint(b0)%32)) ^ int64(bY))
	b2 = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if A != 0 {
		goto bn
	}
	b3 = b2
bo:
	b4 = A + b3<<2
	t = b2
	B = 0
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(t+bW))))
	if eC != 13 {
		D = B
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+132))
	if uint32(b5) <= uint32(t) {
		cg = t
		ch = b5
		goto r
	}
	eD = *(*int32)(unsafe.Add(a, uint32(z)+128))
	C = *(*int32)(unsafe.Add(a, uint32(eD+t<<2)))
	eE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if uint32(C) < uint32(eE) {
		D = B
		goto m
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if (base.B2i32(uint32(eF) < uint32(C))|B)&1 != 0 {
		D = B
		goto m
	}
	b6 = -2
	b7 = C * -1640531527
	if uint32(b7) <= 1 {
		goto bq
	}
	ab = b7 & b6
br:
	aM = int32(uint32(ab) >> (uint(bZ) % 32))
	aN = *(*int32)(unsafe.Add(a, uint32(A+aM<<2)))
	if aN == 0 {
		goto s
	}
	if ab == aN&-2 {
		goto bs
	}
bt:
	b8 = (aM + 1) & b1
	b9 = *(*int32)(unsafe.Add(a, uint32(A+b8<<2)))
	if b9 == 0 {
		goto s
	}
	aO = b9
	aP = 2
	aQ = b8
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == aO&-2 {
		goto bv
	}
bw:
	ca = (aP + aQ) & b1
	cb = *(*int32)(unsafe.Add(a, uint32(A+ca<<2)))
	if cb != 0 {
		aO = cb
		aP = aP + 1
		aQ = ca
		goto bu
	}
s:
	aR = 0
t:
	D = base.B2i32(1 < uint32(aR))
m:
	cc = t + 1
	if cc != aL {
		t = cc
		B = D
		goto bp
	}
	if (D|base.B2i32(bU != 0))&1 != 0 {
		goto g
	}
	goto bi
bn:
	b3 = int32(1) << (uint(b0) % 32)
	goto bo
bq:
	ab = b6
	goto br
bs:
	eG = *(*int32)(unsafe.Add(a, uint32(b4+aM<<3)))
	if eG == C {
		aR = aN
		goto t
	}
	goto bt
bv:
	eH = *(*int32)(unsafe.Add(a, uint32(b4+aQ<<3)))
	if eH == C {
		aR = aO
		goto t
	}
	goto bw
bl:
	cd = *(*int32)(unsafe.Add(a, uint32(z)+132))
	if uint32(cd) <= uint32(E) {
		cg = E
		ch = cd
		goto r
	}
	goto bm
G:
	cp = 1
	cq = cm + cp
	eS = 0
	eT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aS+int32(uint32(cq)>>3)&32764-256)))))
	if int32(uint32(eT)>>(uint(cq)%32))&cp == eS {
		goto q
	}
	goto H
I:
	cw = int32(1) << (uint(cv) % 32)
	goto J
K:
	af = cx
	goto L
M:
	eX = *(*int32)(unsafe.Add(a, uint32(aV)))
	if eX == e {
		G = aV
		goto h
	}
	goto N
P:
	eY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if eY == e {
		G = aY
		goto h
	}
	goto Q
R:
	ai = cO
	goto S
T:
	cT = int32(1) << (uint(cS) % 32)
	goto U
u:
	if uint32(c6) < 2 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = base.I64_extend_i32_u(c8) | base.I64_extend_i32_u(c7)<<32
	m.StepsLeft = b - 1
	Fn2547(m, h, ah+8)
	a = m.M
	b = m.StepsLeft
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	fe = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if fe != 0 {
		goto bx
	}
	aj = 0
by:
	if uint32(aj) < 5 {
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(int32(uint32(aj)>>2)) < uint32(ff) {
		goto c
	}
	m.StepsLeft = b - 1
	fg = Fn2503(m, h, int32(uint32(aj)>>1), 0)
	a = m.M
	b = m.StepsLeft
	goto c
V:
	cV = cU + a1<<3
	fb = *(*int32)(unsafe.Add(a, uint32(cV)))
	if fb == a0 {
		c6 = a2
		c7 = cR
		c8 = cV
		goto u
	}
	goto W
Y:
	c2 = cU + a4<<3
	fc = *(*int32)(unsafe.Add(a, uint32(c2)))
	if fc == a0 {
		c6 = a5
		c7 = c1
		c8 = c2
		goto u
	}
	goto Z
bx:
	aj = int32(1) << (uint(32-fd) % 32)
	goto by
aa:
	fm = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+68))
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo+172)))
	if fn != fp {
		goto f
	}
	goto ab
ac:
	da = J + 32
	goto ad
ae:
	fz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+68))
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB+172)))
	if fA != fC {
		goto i
	}
	goto af
ag:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+32))
	fG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7)+8))))
	if fG == 0 {
		goto a
	}
	fH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(K)>>6)&16380-192)))))
	if int32(uint32(fH)>>(uint(int32(uint32(K)>>3))%32))&1 != 0 {
		a8 = u
		goto v
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+16)))
	if fI == 1 {
		goto bz
	}
bA:
	fN = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(K&-4096)+4)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, fN, K, fP)
	a = m.M
	b = m.StepsLeft
	dI = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(dI) < 18446743571198377984 {
		goto a
	}
	a8 = base.I32_wrap_i64(dI) & -1048576
v:
	dd = *(*int32)(unsafe.Add(a, uint32(a8)))
	if dd == 0 {
		goto a
	}
	d = dd
	goto ah
bz:
	fJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+68))
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL+172)))
	if fK != fM {
		a8 = u
		goto v
	}
	goto bA
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	goto a
aj:
	al = de
	goto ak
al:
	dl = int32(1) << (uint(dk) % 32)
	goto am
w:
	if uint32(be) < 2 {
		goto a
	}
	if be&1 != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
bC:
	fW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dx = 1
	dy = fW - dx
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dy
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	fY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fY != 0 {
		goto bD
	}
	am = 0
bE:
	if base.B2i32(uint32(am) < 5)|base.B2i32(uint32(int32(uint32(am)>>2)) < uint32(dy)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fZ = Fn1135(m, d, int32(uint32(am)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
an:
	fT = *(*int32)(unsafe.Add(a, uint32(di+dm)))
	if fT == a9 {
		be = ba
		bf = dj
		goto w
	}
	goto ao
aq:
	fU = *(*int32)(unsafe.Add(a, uint32(dm+bd<<2)))
	if fU == a9 {
		be = bc
		bf = ds
		goto w
	}
	goto ar
bB:
	dw = 1
	*(*int32)(unsafe.Add(a, uint32(bf))) = dw
	fV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fV + dw
	goto bC
bD:
	am = dx << (uint(32-fX) % 32)
	goto bE
as:
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+32))
	f1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f1 == 5 {
		goto bF
	}
bG:
	f3 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dA)+48)), base.Ui32(int32(16))))
	goto at
bF:
	f2 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dA)+56)), base.Ui32(int32(16))))
	goto bG
}
func Fn2897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, b3, l, b4, b5, b6, b7, a3, a4, b8, z, aa, b9, ca, cb, a5 int32
	var cc, ab, a6, cd, ce, a7, cf, a8, a9, ac, t, ad, cg, ba, ch, ae int32
	var af, ag, ci, cj, r, n, ah, ai, ck, A, cl, cm, B, aj, ak, al int32
	var cn, co, am, cp, cq, h, bb, cr, cs, bc, bd, be, u, ct, C, cu int32
	var cv, D, an, ao, ap, cw, cx, aq, cy, cz, d, cA, cB, cC, cD, E int32
	var cE, cF, F, ar, as, at, cG, cH, au, c, cI, cJ, cK, bf, G, cL int32
	var cM, H, av, aw, ax, cN, cO, ay, f, cP, cQ, cR, cS, bg, cT, bh int32
	var cU, cV, cW, cX, bi, cY, g, bj, cZ, az, bk, c0, I, c1, c2, J int32
	var aA, aB, aC, c3, c4, aD, aE, c5, c6, K, c7, c8, L, aF, aG, aH int32
	var c9, da, aI, v, db, dc, i, dd, de, aJ, df, aK, dg, aL, N, bl int32
	var bm, dh, O, aM, w, aN, P, bn, bo, di, bp, aO, Q, dj, x, R int32
	var S, bq, aP, dk, s, br, bs, aQ, dl, bt, dm, aR, bu, dn, bv, aS int32
	var do, bw, bx, by, bz, aT, dp, bA, dq, bB, bC, bD, o, dr, bE, ds int32
	var bF, dt, aU, bG, du, dv, dw, bH, bI, dx, T, dy, dz, U, aV, aW int32
	var aX, dA, dB, aY, e, dC, bJ, dD, dE, dF, bK, bL, dG, dH, bM, dI int32
	var dJ, dK, p, dL, bN, bO, dM, dN, dO, dP, dQ, dR, bP, dS, q, dT int32
	var y, V, dU, dV, dW, bQ, bR, bS, dX, bT, bU, dY, dZ, bV, d0, W int32
	var d1, d2, bW, X, d3, d4, Y, aZ, a0, a1, d5, d6, a2, d7, d8, j int32
	var d9, ea, eb, ec, k int32
	var ed, ee, ef, bX, bY, bZ, b0, b1, eg, eh, b2, ei, ej, ek int64
	Z = l1
	b3 = m.G0
	l = b3 - 16
	m.G0 = l
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	m.StepsLeft = b - 1
	b6 = m.T0[b5].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+20)))
	if b7 != 1 {
		goto B
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if uint32((a3-1014)&65535) < 4 {
		goto g
	}
	switch a3 - 1018 {
	case 0, 2:
		goto g
	default:
	}
B:
	b8 = base.B2i32(Z != 15)
	if b8|l5 == 0 {
		goto C
	}
	if Z != 15 {
		goto D
	}
	r = 0
	n = 117
c:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+14)) = uint8(ah)
	m.StepsLeft = b - 1
	ai = Fn2898(m, l0, l3, l+14, r)
	a = m.M
	b = m.StepsLeft
	if ai == ah {
		k = ah
		goto a
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cl = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if uint32(cl) <= 27 {
		goto E
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ak = (0-aj)&7 + aj
	al = ak + 28
	cn = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if base.B2i32(uint32(cn) < uint32(al))|base.B2i32(uint32(al) < uint32(aj)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = al
	if ak != 0 {
		h = ak
		goto i
	}
h:
	m.StepsLeft = b - 1
	co = Fn2611(m, A, 28)
	a = m.M
	b = m.StepsLeft
	am = co
F:
	if am != 0 {
		h = am
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(cp)+73)) = uint8(cq)
	k = 0
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return k
g:
	a4 = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 279, a4, 1)
	a = m.M
	b = m.StepsLeft
	k = a4
	goto a
D:
	u = l0 + 628
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ef = *(*int64)(unsafe.Add(a, uint32(u+ct<<5)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cu = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if uint32(cu) <= 31 {
		goto G
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ao = (0-an)&7 + an
	ap = ao + 32
	cw = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if base.B2i32(uint32(cw) < uint32(ap))|base.B2i32(uint32(ap) < uint32(an)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ap
	if ao != 0 {
		d = ao
		goto k
	}
j:
	m.StepsLeft = b - 1
	cx = Fn2611(m, C, 32)
	a = m.M
	b = m.StepsLeft
	aq = cx
H:
	if aq != 0 {
		d = aq
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	cz = 1
	*(*uint8)(unsafe.Add(a, uint32(cy)+73)) = uint8(cz)
	k = 0
	goto a
C:
	z = 0
	aa = 117
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if b9 != 1030 {
		r = z
		n = aa
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if base.B2i32(ca != cb+5)|base.B2i32(a5 != 536870934) == 0 {
		goto I
	}
	if a5 != 536871040 {
		r = z
		n = aa
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = a6 | 4096
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+33)))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = cf | 2048
	if int32(uint32(cd&64)>>6) != 0 {
		goto J
	}
	a8 = 124
K:
	a9 = 256
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if base.B2i32(ad&4 == 0)|ad&a9 != 0 {
		ae = t
		af = ac
		goto l
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(t)+33)))
	if cg&64 != 0 {
		ae = t
		af = ac
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ad | 65536
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	ae = ch
	af = ba
l:
	if int32(uint32(a6&a9)>>8) != 0 {
		goto L
	}
	ag = a8
M:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+33)))
	if ci&2 == 0 {
		r = z
		n = ag
		goto c
	}
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+164)) = uint8(cj)
	r = z
	n = ag
	goto c
I:
	r = l4
	n = aa
	goto c
J:
	a8 = 126
	goto K
L:
	ag = 126
	goto M
i:
	ed = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	ee = int64(*(*uint32)(unsafe.Add(a, uint32(ai)+8)))
	if l5 != 0 {
		goto N
	}
	bb = 1028
O:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bb)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	cs = cr & 248
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(cs)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = ed | ee<<32
	if n == 126 {
		goto P
	}
	bc = 122
Q:
	if n == 124 {
		goto R
	}
	bd = bc
S:
	if ck&1 != 0 {
		goto T
	}
	be = n
U:
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(be)
	k = h
	goto a
E:
	m.StepsLeft = b - 1
	cm = Fn2612(m, A, 28)
	a = m.M
	b = m.StepsLeft
	am = cm
	goto F
N:
	bb = 1022
	goto O
P:
	bc = 127
	goto Q
R:
	bd = 125
	goto S
T:
	be = bd
	goto U
k:
	cA = 1029
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cA)
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bX
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = bX
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = ef
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 16
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cC = cB & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(cC)
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(Z)
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(u+cD<<5))))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cE = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if uint32(cE) <= 31 {
		goto V
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(F)+4))
	as = (0-ar)&7 + ar
	at = as + 32
	cG = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if base.B2i32(uint32(cG) < uint32(at))|base.B2i32(uint32(at) < uint32(ar)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = at
	if as != 0 {
		c = as
		goto W
	}
m:
	m.StepsLeft = b - 1
	cH = Fn2611(m, E, 32)
	a = m.M
	b = m.StepsLeft
	au = cH
X:
	if au == 0 {
		goto d
	}
	c = au
W:
	cI = 1040
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cI)
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bZ
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 16
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cK = cJ & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(cK)
	bf = base.I32_wrap_i64(bY) + 1
	b0 = base.I64_extend_i32_u(bf)<<32 | bY
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = b0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cL = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if uint32(cL) <= 31 {
		goto Y
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aw = (0-av)&7 + av
	ax = aw + 32
	cN = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if base.B2i32(uint32(cN) < uint32(ax))|base.B2i32(uint32(ax) < uint32(av)) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ax
	if aw != 0 {
		f = aw
		goto Z
	}
n:
	m.StepsLeft = b - 1
	cO = Fn2611(m, G, 32)
	a = m.M
	b = m.StepsLeft
	ay = cO
aa:
	if ay == 0 {
		goto d
	}
	f = ay
Z:
	cP = 1023
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cP)
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = b1
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = b1
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 16
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	cR = cQ & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(cR)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bf
	cS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(cS))) = f
	bg = 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f + bg
	cT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cT + bh
	cU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(cV))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c + bg
	cW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cW + bh
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = cY | 8192
	g = l0 + 956
	bj = l0 + 624
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	az = cZ << 5
	bk = bj + az
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+24)))
	if c0 != 0 {
		goto ac
	}
	eh = *(*int64)(unsafe.Add(a, uint32(az+u)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	c7 = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if uint32(c7) <= 23 {
		goto ad
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L == 0 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aG = (0-aF)&7 + aF
	aH = aG + 24
	c9 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if base.B2i32(uint32(c9) < uint32(aH))|base.B2i32(uint32(aH) < uint32(aF)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aH
	if aG != 0 {
		v = aG
		goto ae
	}
o:
	m.StepsLeft = b - 1
	da = Fn2611(m, K, 24)
	a = m.M
	b = m.StepsLeft
	aI = da
af:
	if aI == 0 {
		goto d
	}
	v = aI
ae:
	db = 1038
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(db)
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+20)) = uint8(dc)
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c6
	i = v
	b2 = eh
ag:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = b2
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	de = dd & 248
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(de)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	df = *(*int32)(unsafe.Add(a, uint32(l0+752)))
	aK = bj + df<<5
	dg = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+1044))
	N = 1
	bl = aJ + (dg-aL)<<(uint(N)%32) + 2
	bm = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if dh == 22 {
		goto ah
	}
	O = aJ + bm<<(uint(N)%32) + (aL^-1)<<(uint(N)%32)
ai:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+964)) = aM
	if uint32(bl) < uint32(O) {
		goto aj
	}
	bG = aM
ak:
	du = *(*int32)(unsafe.Add(a, uint32(l0)+1036))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+960))
	m.StepsLeft = b - 1
	bH = Fn3179(m, du, dv, dw, bG)
	a = m.M
	b = m.StepsLeft
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+964)) = bI
	if bH == bI {
		goto e
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ei = *(*int64)(unsafe.Add(a, uint32(u+dx<<5)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	dy = *(*int32)(unsafe.Add(a, uint32(T)+32))
	if uint32(dy) <= 23 {
		goto al
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if U == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aW = (0-aV)&7 + aV
	aX = aW + 24
	dA = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if base.B2i32(uint32(dA) < uint32(aX))|base.B2i32(uint32(aX) < uint32(aV)) != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aX
	if aW != 0 {
		e = aW
		goto am
	}
p:
	m.StepsLeft = b - 1
	dB = Fn2611(m, T, 24)
	a = m.M
	b = m.StepsLeft
	aY = dB
an:
	if aY == 0 {
		goto d
	}
	e = aY
am:
	dC = 1038
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(dC)
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bH
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bJ
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = ei
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	dE = dD & 248
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(dE)
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	bK = dF - 1023
	if 22 < uint32(bK) {
		goto q
	}
	bL = int32(1) << (uint(bK) % 32)
	if bL&7907328 != 0 {
		goto r
	}
	if bL&17 == 0 {
		goto q
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if dG&2 == 0 {
		goto r
	}
q:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dH | 2
r:
	bM = 12
	dI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i + bM
	dK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dK + 1
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	bN = dL - 1023
	if 22 < uint32(bN) {
		goto s
	}
	bO = int32(1) << (uint(bN) % 32)
	if bO&7907328 != 0 {
		goto t
	}
	if bO&17 == 0 {
		goto s
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if dM&2 == 0 {
		goto t
	}
s:
	dN = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = dN | 2
t:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(dP))) = e
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = e + bM
	dQ = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = dQ + 1
	dR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bP
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l)+15)))
	if dS != 22 {
		goto ao
	}
	q = 0
	dT = m.G0
	y = dT - 16
	m.G0 = y
	m.StepsLeft = b - 1
	V = Fn2838(m, l0, q, l3, 1, q, q)
	a = m.M
	b = m.StepsLeft
	if V == q {
		W = q
		goto f
	}
	dU = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(dV))) = V
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = V + 12
	dW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dW + 1
	bQ = l0 + 948
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bR != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	dY = Fn3351(m, bQ, y+15, 1)
	a = m.M
	b = m.StepsLeft
	if dY == 0 {
		W = q
		goto f
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+15)))
	bV = dZ
aq:
	if bV&255 != 14 {
		goto ar
	}
	m.StepsLeft = b - 1
	d0 = Fn3353(m, bQ, 96, l+15)
	a = m.M
	b = m.StepsLeft
	W = d0
f:
	m.G0 = y + 16
	if W != 0 {
		goto ab
	}
e:
	k = 0
	goto a
G:
	m.StepsLeft = b - 1
	cv = Fn2612(m, C, 32)
	a = m.M
	b = m.StepsLeft
	aq = cv
	goto H
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bP
	if l5 != 0 {
		goto as
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	d3 = *(*int32)(unsafe.Add(a, uint32(X)+32))
	if uint32(d3) <= 27 {
		goto at
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	a0 = (0-aZ)&7 + aZ
	a1 = a0 + 28
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if base.B2i32(uint32(d5) < uint32(a1))|base.B2i32(uint32(a1) < uint32(aZ)) != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = a1
	if a0 != 0 {
		j = a0
		goto v
	}
u:
	m.StepsLeft = b - 1
	d6 = Fn2611(m, X, 28)
	a = m.M
	b = m.StepsLeft
	a2 = d6
au:
	if a2 != 0 {
		j = a2
		goto v
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	d8 = 1
	*(*uint8)(unsafe.Add(a, uint32(d7)+73)) = uint8(d8)
	k = 0
	goto a
d:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	d2 = 1
	*(*uint8)(unsafe.Add(a, uint32(d1)+73)) = uint8(d2)
	goto e
V:
	m.StepsLeft = b - 1
	cF = Fn2612(m, E, 32)
	a = m.M
	b = m.StepsLeft
	au = cF
	goto X
Y:
	m.StepsLeft = b - 1
	cM = Fn2612(m, G, 32)
	a = m.M
	b = m.StepsLeft
	ay = cM
	goto aa
ac:
	eg = *(*int64)(unsafe.Add(a, uint32(az+u)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	c1 = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if uint32(c1) <= 15 {
		goto av
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J == 0 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aB = (0-aA)&7 + aA
	aC = aB + 16
	c3 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if base.B2i32(uint32(c3) < uint32(aC))|base.B2i32(uint32(aC) < uint32(aA)) != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aC
	if aB != 0 {
		aE = aB
		goto aw
	}
w:
	m.StepsLeft = b - 1
	c4 = Fn2611(m, I, 16)
	a = m.M
	b = m.StepsLeft
	aD = c4
ax:
	if aD == 0 {
		goto d
	}
	aE = aD
aw:
	c5 = 1045
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(c5)
	i = aE
	b2 = eg
	goto ag
av:
	m.StepsLeft = b - 1
	c2 = Fn2612(m, I, 16)
	a = m.M
	b = m.StepsLeft
	aD = c2
	goto ax
ad:
	m.StepsLeft = b - 1
	c8 = Fn2612(m, K, 24)
	a = m.M
	b = m.StepsLeft
	aI = c8
	goto af
ah:
	O = aJ + (bm-aL)<<(uint(N)%32) - 4
	goto ai
aj:
	w = bl
	aN = aM
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = w + 2
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if bn != 13 {
		aO = bn
		Q = P
		goto x
	}
	bo = 10
	if uint32(O) <= uint32(P) {
		aO = bo
		Q = P
		goto x
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	if di == 10 {
		goto az
	}
	bp = P
aA:
	aO = bo
	Q = bp
x:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+968))
	if dj == aN {
		goto aB
	}
	bE = aN
aC:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+960))
	bF = 1
	*(*uint16)(unsafe.Add(a, uint32(ds+bE<<(uint(bF)%32)))) = uint16(aO)
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+964))
	aU = dt + bF
	*(*int32)(unsafe.Add(a, uint32(l0)+964)) = aU
	if uint32(Q) < uint32(O) {
		w = Q
		aN = aU
		goto ay
	}
	bG = aU
	goto ak
az:
	bp = w + 4
	goto aA
aB:
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if x == l0+972 {
		goto aD
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if R == 0 {
		goto aE
	}
	if 536870911 < uint32(R) {
		goto aF
	}
	S = 1
	bq = R << 2
	s = R<<(uint(S)%32) | base.B2i32(uint32(S) < uint32(S<<(uint(0-base.I32_clz(bq-S))%32)-bq))
y:
	if l0+972 == x {
		goto aG
	}
	bx = 1
	by = s << (uint(bx) % 32)
	m.StepsLeft = b - 1
	bz = Fn1064(m, x, by)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		bC = bz
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT&1 == 0 {
		goto aH
	}
	bA = aT & -2
	dq = *(*int32)(unsafe.Add(a, uint32(bA)+112))
	m.StepsLeft = b - 1
	bB = Fn5610(m, dq, 2, by, x, bA)
	a = m.M
	b = m.StepsLeft
	if bB != 0 {
		bC = bB
		goto z
	}
	o = 0
b:
	if o == 0 {
		goto e
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+964))
	bE = dr
	goto aC
aF:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if aP&1 != 0 {
		goto aI
	}
	dk = 1
	*(*uint8)(unsafe.Add(a, uint32(aP)+74)) = uint8(dk)
	o = 0
	goto b
aD:
	s = 64
	goto y
aE:
	s = 1
	goto y
aI:
	m.StepsLeft = b - 1
	Fn6732(m, aP&-2)
	a = m.M
	b = m.StepsLeft
	o = 0
	goto b
A:
	o = bD
	goto b
aG:
	br = s << 1
	m.StepsLeft = b - 1
	bs = Fn1061(m, br)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		goto aJ
	}
	bv = x
	aS = bs
aK:
	do = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bw = do << 1
	if bw != 0 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aS
	o = 1
	goto b
aJ:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aQ&1 == 0 {
		goto aN
	}
	bt = aQ & -2
	dm = *(*int32)(unsafe.Add(a, uint32(bt)+112))
	aR = 0
	m.StepsLeft = b - 1
	bu = Fn5610(m, dm, aR, br, aR, bt)
	a = m.M
	b = m.StepsLeft
	if bu == aR {
		bD = 0
		goto A
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bv = dn
	aS = bu
	goto aK
aN:
	dl = 1
	*(*uint8)(unsafe.Add(a, uint32(aQ)+73)) = uint8(dl)
	o = 0
	goto b
aL:
	base.MemoryCopy(m, aS, bv, bw)
	goto aM
z:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bC
	bD = bx
	goto A
aH:
	dp = 1
	*(*uint8)(unsafe.Add(a, uint32(aT)+73)) = uint8(dp)
	o = 0
	goto b
al:
	m.StepsLeft = b - 1
	dz = Fn2612(m, T, 24)
	a = m.M
	b = m.StepsLeft
	aY = dz
	goto an
ap:
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bR - bS
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bT = (dX + bS) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bT<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(y)+15)) = uint8(bU)
	bV = bU
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 288, 0)
	a = m.M
	b = m.StepsLeft
	W = q
	goto f
as:
	bW = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 316, bW, 1)
	a = m.M
	b = m.StepsLeft
	k = bW
	goto a
v:
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	ek = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	d9 = 1039
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(d9)
	ea = 117
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(ea)
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	ec = eb & 248
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(ec)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = ej | ek<<32
	k = j
	goto a
at:
	m.StepsLeft = b - 1
	d4 = Fn2612(m, X, 28)
	a = m.M
	b = m.StepsLeft
	a2 = d4
	goto au
}
func Fn2965(m *base.Module, l0 int32, l1 int32) int32 {
	var Z uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, cV, f, D, n, a6, r, a7, s, cW, i, cX, cY, a8, cZ, c0 int32
	var a9, c1, c2, E, j, g, aa, c3, e, F, ba, bb, bc, c4, c5, bd int32
	var be, bf, ab, bg, bh, c6, bi, c7, bj, bk, bl, bm, ac, bn, bo, bp int32
	var ad, bq, br, bs, c8, c9, bt, bu, ae, bv, bw, bx, by, da, bz, G int32
	var x, bA, bB, db, af, ag, H, bC, bD, dc, dd, bE, bF, bG, bH, bI int32
	var A, h, bJ, bK, bL, y, bM, ah, bN, bO, bP, I, bQ, bR, ai, bS int32
	var de, bT, aj, ak, al, bU, bV, bW, am, bX, an, df, bY, bZ, ao, b0 int32
	var b1, ap, aq, b2, dg, B, ar, as, b3, J, b4, b5, at, b6, dh, b7 int32
	var b8, au, av, aw, b9, ca, cb, ax, cc, ay, az, cd, di, dj, dk, K int32
	var L, dl, dm, ce, aA, dn, t, do, k, aB, dp, cf, dq, cg, dr, ch int32
	var aC, ds, aD, N, ci, dt, cj, ck, O, du, cl, cm, cn, co, aE, aF int32
	var aG, aH, aI, dv, aJ, P, dw, aK, aL, dx, aM, dy, aN, dz, cp, dA int32
	var dB, dC, dD, dE, dF, aO, aP, Q, cq, dG, cr, cs, R, dH, ct, cu int32
	var cv, cw, aQ, aR, aS, aT, aU, dI, aV, S, dJ, aW, aX, cx, aY, dK int32
	var dL, cy, dM, aZ, z, dN, dO, o, c, dP, dQ, dR, dS, dT, dU, dV int32
	var T, dW, dX, dY, dZ, cz, d0, cA, d1, d2, d3, d4, cB, d5, a0, u int32
	var d6, d7, p, d8, d, d9, ea, eb, ec, ed, ee, ef, U, eg, cC, eh int32
	var ei, cD, ej, cE, ek, el, em, en, eo, cF, ep, eq, er, es, et, V int32
	var W, eu, l, ev, ew, ex, cG, a1, ey, cH, ez, cI, cJ, eA, eB, cK int32
	var eC, eD, cL, eE, eF, eG, eH, a2, eI, eJ, cM, eK, cN, eL, eM, cO int32
	var eN, eO, cP, eP, eQ, eR, eS, a3, eT, eU, cQ, eV int32
	var cR, eW, eX, eY, a4, a5, eZ, e0, X, Y, e1, C, cS, v, cT, cU int64
	var w int64
	_, _, _, _, _, _, _, _, _, _, _, _ = c1, dw, dA, dC, dD, dE, dF, dJ, eI, eK, eT, eV
	q = 0
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	f = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+2672)) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n = D + 20
	m.StepsLeft = b - 1
	a6 = Fn1044(m, n)
	a = m.M
	b = m.StepsLeft
	if a6 == q {
		goto v
	}
	cH = a6
w:
	ez = m.G1
	cI = 40
	*(*int32)(unsafe.Add(a, uint32(ez+cI))) = cH
	cJ = 8530256
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA+cI)))
	m.StepsLeft = b - 1
	cK = Fn927(m, eB)
	a = m.M
	b = m.StepsLeft
	eC = *(*int32)(unsafe.Add(a, _consts[11]))
	if eC < 0 {
		goto x
	}
	m.StepsLeft = b - 1
	eD = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cL = eD
y:
	eE = *(*int32)(unsafe.Add(a, _consts[12]))
	eF = *(*int32)(unsafe.Add(a, _consts[13]))
	eG = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if eG == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	eH = Fn1018(m, cJ)
	a = m.M
	b = m.StepsLeft
	a2 = 25925896
	m.StepsLeft = b - 1
	eI = Fn985(m, cJ, eH, 1, a2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, a2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, a2)
	a = m.M
	b = m.StepsLeft
z:
	m.StepsLeft = b - 1
	eJ = Fn1018(m, cK)
	a = m.M
	b = m.StepsLeft
	cM = 25925896
	m.StepsLeft = b - 1
	eK = Fn985(m, cK, eJ, 1, cM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = eF
	*(*int32)(unsafe.Add(a, _consts[12])) = eE
	if base.B2i32(cL == 0) == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cN = 8530192
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL+40)))
	m.StepsLeft = b - 1
	cO = Fn927(m, eM)
	a = m.M
	b = m.StepsLeft
	eN = *(*int32)(unsafe.Add(a, _consts[11]))
	if eN < 0 {
		goto C
	}
	m.StepsLeft = b - 1
	eO = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cP = eO
D:
	eP = *(*int32)(unsafe.Add(a, _consts[12]))
	eQ = *(*int32)(unsafe.Add(a, _consts[13]))
	eR = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if eR == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	eS = Fn1018(m, cN)
	a = m.M
	b = m.StepsLeft
	a3 = 25925896
	m.StepsLeft = b - 1
	eT = Fn985(m, cN, eS, 1, a3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, a3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, a3)
	a = m.M
	b = m.StepsLeft
E:
	m.StepsLeft = b - 1
	eU = Fn1018(m, cO)
	a = m.M
	b = m.StepsLeft
	cQ = 25925896
	m.StepsLeft = b - 1
	eV = Fn985(m, cO, eU, 1, cQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = eQ
	*(*int32)(unsafe.Add(a, _consts[12])) = eP
	if base.B2i32(cP == 0) == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ey = m.G1
	*(*int32)(unsafe.Add(a, uint32(ey+40))) = aX
	goto j
v:
	r = D + 8
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	cW = m.G0
	i = cW - 32
	m.G0 = i
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	*(*uint8)(unsafe.Add(a, uint32(a7)+104)) = uint8(cX)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	*(*uint8)(unsafe.Add(a, uint32(a7)+105)) = uint8(cY)
	a8 = 1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	if cZ != 0 {
		aO = a8
		goto b
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	if c0 == 1 {
		goto K
	}
	E = i + 28
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	g = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aa = 0
	c3 = m.G0
	e = c3 - 32
	m.G0 = e
	if 8193 <= uint32(g) {
		goto L
	}
	ac = g & 16380
	if ac != 0 {
		goto M
	}
	G = q
	x = 0
N:
	if uint32(g) <= uint32(x) {
		A = G
		goto c
	}
	bA = 1
	bB = x + bA
	if (g-x)&bA != 0 {
		goto O
	}
	af = x
	ag = G
P:
	if bB == g {
		A = ag
		goto c
	}
	H = af + j
	bC = g - af
	bD = ag
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bE = 5
	bF = -1640531527
	bG = (dc ^ base.I32_rotl((dd^base.I32_rotl(bD, bE))*bF, bE)) * bF
	bH = 2
	bI = bC - bH
	if bI != 0 {
		H = H + bH
		bC = bI
		bD = bG
		goto Q
	}
	A = bG
c:
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	bJ = Fn1044(m, h)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		goto R
	}
	cH = bJ
	goto w
b:
	m.G0 = i + 32
	aP = 0
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	cq = Q & 128
	dG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cr = Q & 15
	if cr == aP {
		aR = aP
		aS = aP
		goto d
	}
	cs = m.G1
	R = cs + 52
	dH = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if dH != ct&1073741823 {
		aW = 63
		goto e
	}
	if Q&3 != 1 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if cu == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = cu - 1
	aX = 0
S:
	if aX != 0 {
		goto J
	}
	cx = 0
	if aO == cx {
		a1 = cx
		goto l
	}
	aY = l0 + 8
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if dK == 1 {
		goto T
	}
U:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2664)))
	if d4 != 0 {
		goto H
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)))
	d5 = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cB)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2672))
	*(*int32)(unsafe.Add(a, uint32(l0)+1612)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+1608)) = 25396200
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(l0)+1616)) = d7
	*(*int32)(unsafe.Add(a, uint32(l0)+1628)) = l0 + 416
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1624)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+1620)) = aY
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1600)))
	d = l0 + 1632
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 1608
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	cU = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = cU
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cU
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = p
	w = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 27
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(f)+56))
	eb = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+592)) = eb
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = l0 + 1712
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = ea
	*(*int64)(unsafe.Add(a, uint32(d)+728)) = w
	*(*uint8)(unsafe.Add(a, uint32(d)+696)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(d)+664)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(d)+632)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(d)+600)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 549755813890
	*(*int64)(unsafe.Add(a, uint32(d)+700)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+668)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+636)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+604)) = w
	ec = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+736)) = ec
	*(*int64)(unsafe.Add(a, uint32(d)+752)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+744)) = -4294967296
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(d)+740)))
	ee = ed & 224
	*(*uint8)(unsafe.Add(a, uint32(d)+740)) = uint8(ee)
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	*(*uint8)(unsafe.Add(a, uint32(d)+760)) = uint8(ef)
	base.MemoryFill(m, l0+2393, p, int32(126))
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+777)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(d)+766)) = uint8(U)
	eg = 257
	*(*uint16)(unsafe.Add(a, uint32(d)+763)) = uint16(eg)
	*(*uint8)(unsafe.Add(a, uint32(d)+775)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(d)+773)) = uint8(U)
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2520)) = cC
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2524)))
	ei = eh & 240
	*(*uint8)(unsafe.Add(a, uint32(l0)+2524)) = uint8(ei)
	cD = 1
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+1612))
	cE = *(*int32)(unsafe.Add(a, uint32(ej)+80))
	ek = *(*int32)(unsafe.Add(a, uint32(cE)+840))
	*(*int32)(unsafe.Add(a, uint32(cE)+840)) = ek + cD
	*(*int32)(unsafe.Add(a, uint32(l0)+1608)) = 25396104
	el = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int64)(unsafe.Add(a, uint32(l0)+2540)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2536)) = l0 + 472
	*(*int32)(unsafe.Add(a, uint32(l0)+2532)) = em
	*(*int32)(unsafe.Add(a, uint32(l0)+2528)) = u
	en = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(l0)+1608)) = 25396128
	if d8 != 0 {
		goto V
	}
	cF = cC
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+2552)) = cF
	*(*uint8)(unsafe.Add(a, uint32(l0)+2548)) = uint8(base.B2i32(eo == 6))
	ep = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+1608)) = 25396224
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2664)) = uint8(eq)
	*(*int32)(unsafe.Add(a, uint32(l0)+2556)) = 25397320
	*(*int32)(unsafe.Add(a, uint32(l0)+2568)) = l0 + 2580
	*(*int32)(unsafe.Add(a, uint32(l0)+2644)) = l0 + 248
	*(*int32)(unsafe.Add(a, uint32(l0)+2648)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+2656)) = d5 + a0
	*(*int32)(unsafe.Add(a, uint32(l0)+2660)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+2564)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+2572)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(l0)+2560)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+2652)) = ep
	er = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+2520)) = er
	es = *(*int32)(unsafe.Add(a, uint32(l0)+1636))
	et = *(*int32)(unsafe.Add(a, uint32(es)+52))
	if uint32(et) < 1073741824 {
		a1 = cD
		goto l
	}
	V = d
X:
	W = 0
	eu = m.G0
	l = eu - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4294967296
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(V)+760)))
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(ev)
	ew = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	Fn6544(m, ex, l+4, W, 312, l)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if cG != 0 {
		goto Y
	}
Z:
	m.G0 = l + 32
	a1 = W
l:
	m.StepsLeft = b
	return a1
K:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if 8 <= uint32(a9) {
		goto aa
	}
	m.StepsLeft = b - 1
	c1 = Fn5928(m, r)
	a = m.M
	b = m.StepsLeft
ab:
	c2 = 8
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(c2)
	aO = a8
	goto b
aa:
	if uint32(a9) < 11 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
L:
	F = aa
	ba = q
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = F + j
	bc = 4
	c4 = *(*int32)(unsafe.Add(a, uint32(bb+bc)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = 5
	be = -1640531527
	bf = (c4 ^ base.I32_rotl((c5^base.I32_rotl(ba, bd))*be, bd)) * be
	if uint32(F+bc) < 4092 {
		F = F + 8
		ba = bf
		goto ac
	}
	ab = -4
	bg = q
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = ab + (g + j)
	c6 = *(*int32)(unsafe.Add(a, uint32(bh-4088)))
	bi = 4092
	c7 = *(*int32)(unsafe.Add(a, uint32(bh-bi)))
	bj = 5
	bk = -1640531527
	bl = (c6 ^ base.I32_rotl((c7^base.I32_rotl(bg, bj))*bk, bj)) * bk
	bm = ab + 8
	if uint32(bm) < uint32(bi) {
		ab = bm
		bg = bl
		goto ad
	}
	A = (bl ^ base.I32_rotl(bf, int32(5))) * -1640531527
	goto c
M:
	bn = int32(uint32(ac-1) >> 2)
	if bn != 0 {
		goto ae
	}
	bx = aa
	by = q
af:
	da = *(*int32)(unsafe.Add(a, uint32(bx+j)))
	bz = (da ^ base.I32_rotl(by, int32(5))) * -1640531527
ag:
	G = bz
	x = (ac-1)&-4 + 4
	goto N
ae:
	bo = 1
	bp = bn + bo
	ad = aa
	bq = bp & 2147483646
	br = q
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = ad + j
	c8 = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = 5
	bu = -1640531527
	ae = (c8 ^ base.I32_rotl((c9^base.I32_rotl(br, bt))*bu, bt)) * bu
	bv = ad + 8
	bw = bq - 2
	if bw != 0 {
		ad = bv
		bq = bw
		br = ae
		goto ah
	}
	if bp&bo == 0 {
		bz = ae
		goto ag
	}
	bx = bv
	by = ae
	goto af
O:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(x+j))))
	af = bB
	ag = (db ^ base.I32_rotl(G, int32(5))) * -1640531527
	goto P
ai:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if aM == 0 {
		goto aj
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aN
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aN
	dz = 3
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(dz)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aN
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if 8 <= uint32(cp) {
		goto ak
	}
	m.StepsLeft = b - 1
	dA = Fn5928(m, r)
	a = m.M
	b = m.StepsLeft
al:
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	dB = 3
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(dB)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	m.StepsLeft = b - 1
	dC = Fn5928(m, i+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dD = Fn5928(m, i+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dE = Fn5928(m, i+8)
	a = m.M
	b = m.StepsLeft
am:
	m.StepsLeft = b - 1
	dF = Fn5928(m, i+28)
	a = m.M
	b = m.StepsLeft
	aO = base.B2i32(aM != 0)
	goto b
an:
	dx = m.G1
	*(*int32)(unsafe.Add(a, uint32(dx+40))) = aL
	goto j
ao:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8623068
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8623068
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aD = 0
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	ci = N & 128
	dt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cj = N & 15
	if cj == aD {
		aF = aD
		aG = aD
		goto f
	}
	ck = m.G1
	O = ck + 52
	du = *(*int32)(unsafe.Add(a, uint32(O)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if du != cl&1073741823 {
		aK = 63
		goto g
	}
	if N&3 != 1 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cm == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cm - 1
	aL = 0
aq:
	if aL != 0 {
		goto an
	}
	m.G0 = e + 32
	goto ai
n:
	aC = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aC
	ds = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = ds + 1
	goto a
o:
	dn = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	t = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	m.StepsLeft = b - 1
	Fn1062(m, aA)
	a = m.M
	b = m.StepsLeft
	goto a
R:
	bK = -2
	bL = A * -1640531527
	if uint32(bL) <= 1 {
		goto as
	}
	y = bL & bK
at:
	bM = h + 24
	ah = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if ah == 0 {
		goto au
	}
	cR = *(*int64)(unsafe.Add(a, uint32(bM)))
	bN = base.I32_wrap_i64(cR) & 255
	bO = int32(uint32(y) >> (uint(bN) % 32))
	bP = 2
	I = ah + bO<<(uint(bP)%32)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	bQ = 32 - bN
	bR = I + int32(1)<<(uint(bQ)%32)<<(uint(bP)%32)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bR
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if ai == 0 {
		goto av
	}
	if ai&-2 != y {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	de = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if de != g {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if j != bT {
		goto aw
	}
ax:
	eX = *(*int64)(unsafe.Add(a, uint32(e)+24))
	C = eX
p:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = C
	cd = base.I32_wrap_i64(C)
	if cd == 0 {
		goto q
	}
	di = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>32)))))
	if 1 < uint32(di) {
		ch = cd
		goto n
	}
q:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if dj == 0 {
		goto ay
	}
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(dm)
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if ce != 0 {
		aA = ce
		goto o
	}
az:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	goto a
as:
	y = bK
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	goto q
av:
	eW = *(*int64)(unsafe.Add(a, uint32(e)+24))
	C = eW
	goto p
h:
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(df)
	bY = -1
	eY = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bZ = I
	ao = 1
	b0 = bO
	b1 = q
	ap = ai
	aq = ah
	a4 = eY
	a5 = cR
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = e + 8
	if b1 != 0 {
		B = aq
		ar = b2
		X = a4
		Y = a5
		as = 1
		goto r
	}
	if ap == 1 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ap | 1
	e0 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(h)+32))
	B = dg
	ar = e + 24
	X = a4
	Y = e0
	as = 0
r:
	b3 = (ao + b0) & int32(int64(bY<<(uint(bQ)%32))^int64(bY))
	J = B + b3<<2
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = J
	if B != 0 {
		goto aC
	}
	b4 = 0
aD:
	b5 = J + b4<<2
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b5
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	if at == 0 {
		az = ar
		goto i
	}
	if at&-2 != y {
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	dh = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if dh != g {
		goto s
	}
	b7 = e + 24
	b8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b8 == j {
		az = b7
		goto i
	}
	au = 0
	if g == au {
		ay = au
		goto t
	}
	av = b8
	aw = j
	b9 = g
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if ca == cb {
		goto aF
	}
	ay = ca - cb
t:
	if ay == 0 {
		az = b7
		goto i
	}
s:
	bZ = J
	ao = ao + 1
	b0 = b3
	b1 = as
	ap = at
	aq = B
	a4 = X
	a5 = Y
	goto aA
aw:
	aj = 0
	if g == aj {
		an = aj
		goto u
	}
	ak = bT
	al = j
	bU = g
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bV == bW {
		goto aH
	}
	an = bV - bW
u:
	if an != 0 {
		goto h
	}
	goto ax
aH:
	am = 1
	bX = bU - am
	if bX != 0 {
		ak = ak + am
		al = al + am
		bU = bX
		goto aG
	}
	an = aj
	goto u
aI:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = X
	e1 = *(*int64)(unsafe.Add(a, uint32(az)))
	C = e1
	goto p
aB:
	eZ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	B = aq
	ar = b2
	X = eZ
	Y = a5
	as = 1
	goto r
aC:
	b4 = int32(1) << (uint(32-base.I32_wrap_i64(Y)&255) % 32)
	goto aD
i:
	goto aI
aF:
	ax = 1
	cc = b9 - ax
	if cc != 0 {
		av = av + ax
		aw = aw + ax
		b9 = cc
		goto aE
	}
	ay = au
	goto t
ay:
	dk = *(*int32)(unsafe.Add(a, uint32(s)))
	K = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	L = Fn1061(m, K+1)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto az
	}
	if K != 0 {
		goto aJ
	}
aK:
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(K+L))) = uint8(dl)
	aA = L
	goto o
aJ:
	base.MemoryCopy(m, L, dk, K)
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	if k != 0 {
		goto aM
	}
aN:
	dr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ch = dr
	goto n
ar:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	m.StepsLeft = b - 1
	do = Fn5931(m, bM, e+8, e+24)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if do != 0 {
		goto aL
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aB
	if k == aB {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if dp != 0 {
		goto ap
	}
	cf = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	if cf != 0 {
		goto aO
	}
aP:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto a
aO:
	m.StepsLeft = b - 1
	Fn1062(m, cf)
	a = m.M
	b = m.StepsLeft
	goto aP
aM:
	dq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if dq != 0 {
		goto ao
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	if cg != 0 {
		goto aQ
	}
aR:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto aN
aQ:
	m.StepsLeft = b - 1
	Fn1062(m, cg)
	a = m.M
	b = m.StepsLeft
	goto aR
g:
	aL = aK
	goto aq
f:
	aH = h + 4
aS:
	Z++
	if Z&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	dv = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aH))), base.Ui32(aI), base.Ui32(aF)))
	if aI != dv {
		goto aS
	}
	aJ = 0
	if base.B2i32(cj == aJ)|base.B2i32(ci == aJ) == aJ {
		goto aT
	}
aU:
	P = 0
	if base.B2i32(dt == P)&base.B2i32(P <= aI) != 0 {
		aK = P
		goto g
	}
	dw = base.AtomicNotify(m, aH, int32(0), int32(1))
	aK = P
	goto g
m:
	if ci != 0 {
		goto aV
	}
aW:
	cn = cl << 1 & (N << 29) >> 31 & 2147483647
	co = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(co))) = aE
	if aE == ck+124 {
		aF = cn
		aG = O
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aE-4))) = co
	aF = cn
	aG = O
	goto f
aV:
	*(*int32)(unsafe.Add(a, uint32(O)+80)) = h + 16
	goto aW
aT:
	*(*int32)(unsafe.Add(a, uint32(aG)+80)) = 0
	goto aU
aj:
	dy = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(dy)
	goto am
ak:
	if uint32(cp) < 11 {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aX = aW
	goto S
d:
	aT = D + 24
aX:
	Z++
	if Z&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	dI = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aT))), base.Ui32(aU), base.Ui32(aR)))
	if aU != dI {
		goto aX
	}
	aV = 0
	if base.B2i32(cr == aV)|base.B2i32(cq == aV) == aV {
		goto aY
	}
aZ:
	S = 0
	if base.B2i32(dG == S)&base.B2i32(S <= aU) != 0 {
		aW = S
		goto e
	}
	dJ = base.AtomicNotify(m, aT, int32(0), int32(1))
	aW = S
	goto e
k:
	if cq != 0 {
		goto a0
	}
a1:
	cv = ct << 1 & (Q << 29) >> 31 & 2147483647
	cw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aQ
	if aQ == cs+124 {
		aR = cv
		aS = R
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aQ-4))) = cw
	aR = cv
	aS = R
	goto d
a0:
	*(*int32)(unsafe.Add(a, uint32(R)+80)) = D + 36
	goto a1
aY:
	*(*int32)(unsafe.Add(a, uint32(aS)+80)) = 0
	goto aZ
T:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1600)))
	if dL != 0 {
		goto I
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	dM = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cy)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2672))
	*(*int32)(unsafe.Add(a, uint32(l0)+556)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+552)) = 25396200
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = dO
	*(*int32)(unsafe.Add(a, uint32(l0)+572)) = l0 + 416
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+568)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+564)) = aY
	c = l0 + 576
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 552
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	dP = *(*int32)(unsafe.Add(a, uint32(f)))
	cS = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cS
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cS
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = o
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 27
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+56))
	dR = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = dR
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0 + 656
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dQ
	*(*int64)(unsafe.Add(a, uint32(c)+728)) = v
	*(*uint8)(unsafe.Add(a, uint32(c)+696)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+664)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+632)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+600)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 549755813890
	*(*int64)(unsafe.Add(a, uint32(c)+700)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+668)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+636)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+604)) = v
	dS = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+736)) = dS
	*(*int64)(unsafe.Add(a, uint32(c)+752)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+744)) = -4294967296
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+740)))
	dU = dT & 224
	*(*uint8)(unsafe.Add(a, uint32(c)+740)) = uint8(dU)
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	*(*uint8)(unsafe.Add(a, uint32(c)+760)) = uint8(dV)
	base.MemoryFill(m, l0+1337, o, int32(126))
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+777)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+766)) = uint8(T)
	dW = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+763)) = uint16(dW)
	*(*uint8)(unsafe.Add(a, uint32(c)+775)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+773)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l0)+1464)) = 0
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1468)))
	dY = dX & 240
	*(*uint8)(unsafe.Add(a, uint32(l0)+1468)) = uint8(dY)
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	cz = *(*int32)(unsafe.Add(a, uint32(dZ)+80))
	d0 = *(*int32)(unsafe.Add(a, uint32(cz)+840))
	cA = 1
	*(*int32)(unsafe.Add(a, uint32(cz)+840)) = d0 + cA
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+1480)) = cT
	*(*int64)(unsafe.Add(a, uint32(l0)+1472)) = cT
	*(*int32)(unsafe.Add(a, uint32(l0)+552)) = 25396152
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+1504)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(l0)+1496)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+1492)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+1592)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+1588)) = dM + aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+1584)) = d1
	*(*int32)(unsafe.Add(a, uint32(l0)+1580)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+1576)) = l0 + 248
	*(*int32)(unsafe.Add(a, uint32(l0)+1500)) = l0 + 1512
	*(*int32)(unsafe.Add(a, uint32(l0)+1488)) = 25397388
	*(*uint8)(unsafe.Add(a, uint32(l0)+1600)) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(l0)+552)) = 25396248
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+52))
	if 1073741823 < uint32(d3) {
		V = c
		goto X
	}
	goto U
V:
	cF = l0 + 552
	goto W
Y:
	m.StepsLeft = b - 1
	Fn1062(m, cG)
	a = m.M
	b = m.StepsLeft
	goto Z
x:
	cL = 0
	goto y
A:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	cP = 0
	goto D
F:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto G
}
func Fn3024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cT, c, a6, P, Q, R, cU, cV, cW, a7, cX, a8, a9, h, g int32
	var f, s, t, cY, ba, u, bb, v, J, D, cZ, c0, K, bc, bd, S int32
	var be, an, ao, bf, bg, bh, bi, c1, bj, bk, bl, bm, ap, aq, ar, bn int32
	var c2, bo, bp, bq, T, br, c3, bs, bt, bu, bv, bw, as, bx, c4, by int32
	var c5, bz, c6, c7, bA, c8, L, bB, bC, at, c9, U, da, bD, db, dc int32
	var l, dd, de, bE, df, E, dg, dh, di, au, bF, dj, dk, dl, dm, dn int32
	var bG, do, dp, bH, bI, dq, z, av, dr, ds, bJ, aw, ax, bK, ay, dt int32
	var du, dv, n, dw, dx, bL, dy, F, dz, dA, dB, az, bM, dC, dD, dE int32
	var dF, dG, bN, dH, dI, bO, bP, dJ, A, V, dK, W, dL, bQ, aA, dM int32
	var dN, bR, bS, dO, dP, aB, dQ, dR, dS, w, dT, aC, bT, dU, dV, aD int32
	var dW, dX, dY, bU, dZ, d0, bV, d1, aE, bW, d2, d3, d4, d5, d6, bX int32
	var d7, d8, d9, aF, ea, bY, bZ, b0, G, x, k, B, y, C, b1, eb int32
	var ec, ed, ee, ef, eg, aG, b2, eh, ei, ej, ek, el, b3, em, b4, en int32
	var aH, eo, ep, b5, eq, er, es, et, eu, ev, ew, X, o, ex, aI, b6 int32
	var ey, ez, eA, eB, eC, b7, eD, eE, b8, eF, Y, p, eG, aJ, b9, eH int32
	var eI, eJ, eK, eL, ca, eM, eN, cb, eO, q, eP, eQ, r, cc, eR, eS int32
	var aK, Z, cd, eT, ce, aa, aL, cf, eU, cg, eV, eW, ch, eX, aM, eY int32
	var aN, eZ, e0, e1, ab, e2, aO, e3, ac, ci, cj, e4, e5, e6, ck, e7 int32
	var e8, e9, aP, fa, fb, cl, fc, cm, aQ, cn, co, fd, fe, ff, cp, fg int32
	var cq, fh, fi, aR, fj, fk, ad, fl, fm, ae, af, ag, cr, fn, fo, fp int32
	var fq, fr, cs, aS, fs, ft, fu, ct, fv, aT, ah, fw, fx, aU, fy, aV int32
	var aW, cu, fz, fA, fB, fC, fD, cv, fE, fF, cw, fG, cx, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, cy, fP, ai, cz, fQ, fR, cA, cB, fS, cC, i int32
	var H, fT, aj, cD, fU, fV, fW, fX, fY, cE, aX, fZ, f0, f1, cF, cG int32
	var f2, aY, ak, f3, f4, aZ, f5, a0, f6, a1, cH, f7, f8, cI, cJ, cK int32
	var j, I, al, cL, f9, ga, gb, gc, gd, cM, a2, ge, gf, gg, cN, gh int32
	var a3, am, gi, gj, a4, gk, a5, gl, gm, N, gn, gp, cO, gq, cP, cQ int32
	var O, gr, gs, d int32
	var gt, gu, gv, gw, gx, cR, gy, gz, cS int64
	e = 0
	cT = m.G0
	c = cT - 128
	m.G0 = c
	switch l1 - 1115 {
	case 0, 33:
		goto D
	default:
	case 34:
		h = e
		g = 40
		f = e
		goto b
	case 35:
		goto E
	case 39:
		goto F
	case 40:
		goto G
	case 41:
		goto H
	case 42:
		goto I
	case 43:
		goto J
	case 44:
		goto K
	case 45:
		goto L
	case 46:
		goto M
	case 47:
		goto N
	case 48:
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8591847
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = s
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = s
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = s
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(s)
	t = 1
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	switch cY - 1014 {
	case 0, 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	default:
		G = t
		x = e
		k = t
		B = e
		y = t
		C = e
	case 14:
		goto S
	case 16:
		goto T
	}
k:
	if f != 0 {
		goto e
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	switch b1 - 1014 {
	case 0, 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	default:
		b5 = b1
	case 14:
		goto X
	}
Y:
	switch b5 - 1014 {
	case 0, 1:
		goto Z
	case 2:
		goto aa
	default:
		q = k
	case 16:
		goto ab
	}
d:
	if l3 != 0 {
		goto ac
	}
	if q&255 == 1 {
		goto f
	}
	m.StepsLeft = b - 1
	e1 = Fn11126(m, l0, (q-1)&255, 232)
	a = m.M
	b = m.StepsLeft
	if e1 != 0 {
		goto f
	}
	d = 0
a:
	m.G0 = c + 128
	m.StepsLeft = b
	return d
D:
	a6 = 1115
	P = base.B2i32(l1 == a6)
	Q = 234
	R = 1
	if base.B2i32(l1 != 1148)&base.B2i32(l1 != a6) != 0 {
		h = P
		g = Q
		f = R
		goto b
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if cU != 1014 {
		h = P
		g = Q
		f = R
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(cV))))
	if cW != 1046 {
		h = P
		g = Q
		f = R
		goto b
	}
	a7 = 255
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+464)))
	a8 = cX + 1
	if uint32(a7) <= uint32(a8) {
		goto ad
	}
	a9 = a8
ae:
	*(*uint8)(unsafe.Add(a, uint32(l0)+464)) = uint8(a9)
	h = P
	g = Q
	f = R
	goto b
O:
	h = e
	g = 47
	f = e
	goto b
N:
	h = e
	g = 46
	f = e
	goto b
M:
	h = e
	g = 45
	f = e
	goto b
L:
	h = e
	g = 44
	f = e
	goto b
K:
	h = e
	g = 39
	f = e
	goto b
J:
	h = e
	g = 38
	f = e
	goto b
I:
	h = e
	g = 37
	f = e
	goto b
H:
	h = e
	g = 24
	f = e
	goto b
G:
	h = e
	g = 23
	f = e
	goto b
F:
	h = e
	g = 22
	f = e
	goto b
E:
	h = e
	g = 41
	f = e
	goto b
ad:
	a9 = a7
	goto ae
c:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
s:
	G = b0
	x = bY
	k = t
	B = bZ
	y = t
	C = e
	goto k
S:
	w = 0
	m.StepsLeft = b - 1
	dT = Fn3021(m, l0, l2, w, w)
	a = m.M
	b = m.StepsLeft
	if dT == w {
		d = w
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bT = aC + 2
	if bT < 0 {
		goto af
	}
	aD = l0 + 12
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(dW-aC) <= 1 {
		goto ag
	}
	bU = bT
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bU
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d0 = 170
	*(*uint16)(unsafe.Add(a, uint32(dZ+aC))) = uint16(d0)
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(d1) < uint32(bV) {
		goto ai
	}
aj:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bW = aE + 1
	if bW < 0 {
		goto ak
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aE == d4 {
		goto al
	}
	bX = bW
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bX
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d8 = 226
	*(*uint8)(unsafe.Add(a, uint32(d7+aE))) = uint8(d8)
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aF = d9 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aF
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ea) < uint32(aF) {
		goto an
	}
ao:
	bY = 0
	bZ = aD
	b0 = 1
	goto s
R:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	dM = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dN
	if h != 0 {
		goto ap
	}
	bR = 7
aq:
	if f != 0 {
		goto ar
	}
	bS = 9
as:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	dO = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(dO)
	dP = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aB = 0
	m.StepsLeft = b - 1
	dQ = Fn3021(m, l0, dP, aB, aB)
	a = m.M
	b = m.StepsLeft
	if dQ == aB {
		d = aA
		goto a
	}
	m.StepsLeft = b - 1
	dR = Fn3189(m, c+4)
	a = m.M
	b = m.StepsLeft
	if dR == 0 {
		d = aA
		goto a
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if dS != 0 {
		goto at
	}
	goto c
Q:
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(ds)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0
	if h != 0 {
		goto au
	}
	bJ = 7
av:
	if f != 0 {
		goto aw
	}
	aw = 9
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	ay = base.B2i32(bK != 1109)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ay
	dt = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if ay == 0 {
		goto ay
	}
	V = 0
	m.StepsLeft = b - 1
	dK = Fn3021(m, l0, ax, V, V)
	a = m.M
	b = m.StepsLeft
	if dK == V {
		d = V
		goto a
	}
az:
	W = 0
	m.StepsLeft = b - 1
	dL = Fn3021(m, l0, dt, W, W)
	a = m.M
	b = m.StepsLeft
	if dL == W {
		goto aA
	}
	if bK != 1109 {
		goto aB
	}
	bQ = 4
aC:
	G = 1
	x = 0
	k = bQ
	B = ay
	y = W
	C = aw
	goto k
P:
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(c8)
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0
	if h != 0 {
		goto aD
	}
	bB = 7
aE:
	if f != 0 {
		goto aF
	}
	bC = 9
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bC
	at = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	U = base.B2i32(c9 != 1109)
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = U
	da = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(da)+16))
	if U == 0 {
		goto aH
	}
	av = 0
	m.StepsLeft = b - 1
	dr = Fn3021(m, l0, at, av, av)
	a = m.M
	b = m.StepsLeft
	if dr == av {
		d = L
		goto a
	}
	G = L
	x = bD
	k = 2
	B = U
	y = t
	C = e
	goto k
T:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ba
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(ba)
	u = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = u
	if f != 0 {
		goto aI
	}
	bb = 7
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l0
	v = c + 112
	J = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	D = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+392)))
	if cZ != 0 {
		goto aK
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if bq == 0 {
		goto g
	}
	T = D + 8
	br = bq << 4
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if c3 == u {
		bw = T
		as = 0
		goto t
	}
	bs = 16
	bt = br - bs
	if bt != 0 {
		T = T + bs
		br = bt
		goto aL
	}
g:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+24)))
	bz = 0
	if base.B2i32(c5 == bz)|base.B2i32(u == 536871015) == bz {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
u:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if c7 != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn3088(m, c+100, J, l0, u)
	a = m.M
	b = m.StepsLeft
aO:
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(bA)
	bY = u
	bZ = e
	b0 = bA
	goto s
aI:
	bb = 6
	goto aJ
t:
	bx = 0
	*(*uint16)(unsafe.Add(a, uint32(v)+9)) = uint16(bx)
	c4 = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(c4)
	*(*uint8)(unsafe.Add(a, uint32(v)+11)) = uint8(bx)
	if as != 0 {
		goto aP
	}
	by = bw
aQ:
	gt = *(*int64)(unsafe.Add(a, uint32(by)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = gt
	goto u
v:
	if uint32(bu) < 2 {
		goto g
	}
	bw = 0
	as = bv
	goto t
aK:
	c0 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if c0 == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bc = -2
	bd = u * -1640531527
	if uint32(bd) <= 1 {
		goto aR
	}
	S = bd & bc
aS:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	an = int32(uint32(S) >> (uint(be) % 32))
	ao = *(*int32)(unsafe.Add(a, uint32(K+an<<2)))
	if ao == 0 {
		goto g
	}
	bf = 32 - be
	if K != 0 {
		goto aT
	}
	bg = 0
aU:
	bh = K + bg<<2
	if S == ao&-2 {
		goto aV
	}
aW:
	bj = -1
	bk = int32(int64(bj<<(uint(bf)%32)) ^ int64(bj))
	bl = bk & (an + 1)
	bm = *(*int32)(unsafe.Add(a, uint32(K+bl<<2)))
	if bm == 0 {
		goto g
	}
	ap = 2
	aq = bl
	ar = bm
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == ar&-2 {
		goto aY
	}
aZ:
	bo = (ap + aq) & bk
	bp = *(*int32)(unsafe.Add(a, uint32(K+bo<<2)))
	if bp != 0 {
		ap = ap + 1
		aq = bo
		ar = bp
		goto aX
	}
	goto g
aR:
	S = bc
	goto aS
aT:
	bg = int32(1) << (uint(bf) % 32)
	goto aU
aV:
	bi = bh + an<<4
	c1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if u == c1 {
		bu = ao
		bv = bi
		goto v
	}
	goto aW
aY:
	bn = bh + aq<<4
	c2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if u == c2 {
		bu = ar
		bv = bn
		goto v
	}
	goto aZ
aP:
	by = as
	goto aQ
aM:
	c6 = *(*int32)(unsafe.Add(a, uint32(J)+24))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c6
	gu = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(v))) = gu
	goto u
aN:
	gv = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = gv
	goto aO
aD:
	bB = 8
	goto aE
aF:
	bC = bB
	goto aG
aH:
	db = *(*int32)(unsafe.Add(a, uint32(at)+16))
	dc = m.G0
	l = dc - 48
	m.G0 = l
	dd = *(*int32)(unsafe.Add(a, uint32(db)+4))
	m.StepsLeft = b - 1
	de = Fn2986(m, l0, dd)
	a = m.M
	b = m.StepsLeft
	if de == 0 {
		goto a0
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	m.StepsLeft = b - 1
	Fn3087(m, l+16, bE, 536871021)
	a = m.M
	b = m.StepsLeft
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if df != 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn3088(m, l+8, bE, l0, 536871021)
	a = m.M
	b = m.StepsLeft
	gx = *(*int64)(unsafe.Add(a, uint32(l)+8))
	cR = gx
a2:
	*(*int64)(unsafe.Add(a, uint32(l)+36)) = cR
	*(*int64)(unsafe.Add(a, uint32(l)+28)) = 536871021
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+24)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = l0
	m.StepsLeft = b - 1
	dg = Fn3141(m, l+16)
	a = m.M
	b = m.StepsLeft
	if dg == E {
		z = E
		goto h
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+32)))
	if di != 3 {
		goto a3
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bF = au + 1
	if bF < 0 {
		goto a4
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if au == dl {
		goto a5
	}
	bG = bF
a6:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bG
	do = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dp = 183
	*(*uint8)(unsafe.Add(a, uint32(do+au))) = uint8(dp)
	bH = 1
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(bI) <= uint32(dq) {
		z = bH
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bI
	z = bH
h:
	m.G0 = l + 48
	if z == 0 {
		d = L
		goto a
	}
	G = L
	x = bD
	k = 3
	B = U
	y = t
	C = e
	goto k
a0:
	z = 0
	goto h
a1:
	gw = *(*int64)(unsafe.Add(a, uint32(l)+16))
	cR = gw
	goto a2
a3:
	z = 1
	goto h
a4:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dk = 1
	*(*uint8)(unsafe.Add(a, uint32(dj)+74)) = uint8(dk)
	z = E
	goto h
a5:
	m.StepsLeft = b - 1
	dm = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if dm == 0 {
		z = E
		goto h
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bG = dn + 1
	goto a6
au:
	bJ = 8
	goto av
aw:
	aw = bJ
	goto ax
ay:
	du = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	dv = m.G0
	n = dv - 48
	m.G0 = n
	dw = *(*int32)(unsafe.Add(a, uint32(du)+4))
	m.StepsLeft = b - 1
	dx = Fn2986(m, l0, dw)
	a = m.M
	b = m.StepsLeft
	if dx == 0 {
		goto a7
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	m.StepsLeft = b - 1
	Fn3087(m, n+16, bL, 536871021)
	a = m.M
	b = m.StepsLeft
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if dy != 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	Fn3088(m, n+8, bL, l0, 536871021)
	a = m.M
	b = m.StepsLeft
	gz = *(*int64)(unsafe.Add(a, uint32(n)+8))
	cS = gz
a9:
	*(*int64)(unsafe.Add(a, uint32(n)+36)) = cS
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = 536871021
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+24)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = l0
	m.StepsLeft = b - 1
	dz = Fn3141(m, n+16)
	a = m.M
	b = m.StepsLeft
	if dz == F {
		A = F
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+32)))
	if dB != 3 {
		goto ba
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bM = az + 1
	if bM < 0 {
		goto bb
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if az == dE {
		goto bc
	}
	bN = bM
bd:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bN
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dI = 183
	*(*uint8)(unsafe.Add(a, uint32(dH+az))) = uint8(dI)
	bO = 1
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(bP) <= uint32(dJ) {
		A = bO
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bP
	A = bO
i:
	m.G0 = n + 48
	if A != 0 {
		goto az
	}
	d = 0
	goto a
a7:
	A = 0
	goto i
a8:
	gy = *(*int64)(unsafe.Add(a, uint32(n)+16))
	cS = gy
	goto a9
ba:
	A = 1
	goto i
bb:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dD = 1
	*(*uint8)(unsafe.Add(a, uint32(dC)+74)) = uint8(dD)
	A = F
	goto i
bc:
	m.StepsLeft = b - 1
	dF = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if dF == 0 {
		A = F
		goto i
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bN = dG + 1
	goto bd
aA:
	d = 0
	goto a
aB:
	bQ = 3
	goto aC
ap:
	bR = 8
	goto aq
ar:
	bS = bR
	goto as
at:
	G = 1
	x = 0
	k = 3
	B = e
	y = t
	C = e
	goto k
af:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dV = 1
	*(*uint8)(unsafe.Add(a, uint32(dU)+74)) = uint8(dV)
	d = w
	goto a
ag:
	m.StepsLeft = b - 1
	dX = Fn11124(m, aD, 2, 128)
	a = m.M
	b = m.StepsLeft
	if dX == 0 {
		d = w
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bU = dY + 2
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bV
	goto aj
ak:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d3 = 1
	*(*uint8)(unsafe.Add(a, uint32(d2)+74)) = uint8(d3)
	d = w
	goto a
al:
	m.StepsLeft = b - 1
	d5 = Fn11124(m, aD, 1, 128)
	a = m.M
	b = m.StepsLeft
	if d5 == 0 {
		d = w
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bX = d6 + 1
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aF
	goto ao
e:
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	b5 = ep
	goto Y
X:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b2 = aG + 1
	if b2 < 0 {
		goto be
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aG == ej {
		goto bf
	}
	b3 = b2
bg:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b3
	em = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(em+aG))) = uint8(b4)
	en = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aH = en + b4
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aH
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(aH) <= uint32(eo) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aH
	goto e
W:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if ef == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	eg = Fn3190(m, c+4)
	a = m.M
	b = m.StepsLeft
	if eg != 0 {
		goto e
	}
	d = 0
	goto a
V:
	if y != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ee = Fn3093(m, c+44)
	a = m.M
	b = m.StepsLeft
	if ee != 0 {
		goto e
	}
	d = 0
	goto a
U:
	if G != 0 {
		goto c
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+16))
	m.StepsLeft = b - 1
	ed = Fn3193(m, c+60, ec)
	a = m.M
	b = m.StepsLeft
	if ed != 0 {
		goto e
	}
	d = 0
	goto a
be:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(eh)+74)) = uint8(ei)
	d = 0
	goto a
bf:
	m.StepsLeft = b - 1
	ek = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ek != 0 {
		el = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		b3 = el + 1
		goto bg
	}
	d = 0
	goto a
aa:
	if y != 0 {
		goto c
	}
	if B|base.B2i32(1 < uint32(C-7)) != 0 {
		q = k
		goto d
	}
	Y = 0
	p = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	eG = Fn3016(m, p)
	a = m.M
	b = m.StepsLeft
	if eG == Y {
		d = Y
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	b9 = aJ + 1
	if b9 < 0 {
		goto bh
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aJ == eJ {
		goto bi
	}
	ca = b9
bj:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ca
	eM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	eN = 89
	*(*uint8)(unsafe.Add(a, uint32(eM+aJ))) = uint8(eN)
	cb = *(*int32)(unsafe.Add(a, uint32(p)+184))
	eO = *(*int32)(unsafe.Add(a, uint32(p)+180))
	if uint32(cb) <= uint32(eO) {
		q = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p)+180)) = cb
	q = k
	goto d
Z:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if eu == 0 {
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if 1 < uint32(ev-7) {
		q = k
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ew != 0 {
		q = k
		goto d
	}
	X = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	ex = Fn3016(m, o)
	a = m.M
	b = m.StepsLeft
	if ex == X {
		d = X
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+20))
	b6 = aI + 1
	if b6 < 0 {
		goto bk
	}
	eA = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if aI == eA {
		goto bl
	}
	b7 = b6
bm:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = b7
	eD = *(*int32)(unsafe.Add(a, uint32(o)+16))
	eE = 89
	*(*uint8)(unsafe.Add(a, uint32(eD+aI))) = uint8(eE)
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+184))
	eF = *(*int32)(unsafe.Add(a, uint32(o)+180))
	if uint32(b8) <= uint32(eF) {
		q = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = b8
	q = k
	goto d
ab:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+108)))
	if eq == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	er = Fn3142(m, c+80)
	a = m.M
	b = m.StepsLeft
	if er == 0 {
		goto bn
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c)+108)))
	if es == 0 {
		goto c
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	q = et + k
	goto d
bn:
	d = 0
	goto a
bk:
	ey = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ez = 1
	*(*uint8)(unsafe.Add(a, uint32(ey)+74)) = uint8(ez)
	d = X
	goto a
bl:
	m.StepsLeft = b - 1
	eB = Fn11124(m, o+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if eB == 0 {
		d = X
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(o)+20))
	b7 = eC + 1
	goto bm
bh:
	eH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eI = 1
	*(*uint8)(unsafe.Add(a, uint32(eH)+74)) = uint8(eI)
	d = Y
	goto a
bi:
	m.StepsLeft = b - 1
	eK = Fn11124(m, p+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if eK == 0 {
		d = Y
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ca = eL + 1
	goto bj
f:
	if f != 0 {
		goto w
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cr = ag + 1
	if cr < af {
		goto bo
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ag == fp {
		goto bp
	}
	cs = cr
bq:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cs
	aS = g << 3
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[17]))))
	if fs&1 != 0 {
		goto br
	}
bs:
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(fu+ag))) = uint8(g)
	ct = int32(*(*int8)(unsafe.Add(a, uint32(aS)+uint32(_consts[18]))))
	if 0 <= ct {
		ah = ct
		goto m
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(fv+ag)+1)))
	if 3 <= uint32(g-131) {
		goto bt
	}
	ah = aT + 3
m:
	fw = int32(*(*int8)(unsafe.Add(a, uint32(aS)+uint32(_consts[19]))))
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aU = fw + (fx - ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aU
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(fy) < uint32(aU) {
		goto bu
	}
bv:
	aV = 1
x:
	if aV == 0 {
		d = af
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cu = aW + 1
	if cu < 0 {
		goto bw
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aW == fB {
		goto bx
	}
	cv = cu
by:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cv
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fF = 48
	*(*uint8)(unsafe.Add(a, uint32(fE+aW))) = uint8(fF)
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(cw) <= uint32(fG) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = cw
w:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	switch cx - 1014 {
	case 0, 1:
		goto bz
	case 2:
		goto bA
	case 3:
		goto bB
	default:
	case 9, 13:
		goto bC
	case 16:
		goto bD
	}
j:
	d = 1
	goto a
bE:
	ab = 0
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if e2 == 1047 {
		goto bF
	}
	m.StepsLeft = b - 1
	fk = Fn3026(m, l0, l3, 2, 0)
	a = m.M
	b = m.StepsLeft
	ad = fk
n:
	ae = ad
o:
	if ae == 0 {
		d = ab
		goto a
	}
	goto f
ac:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+2)))
	if eP&2 != 0 {
		goto bG
	}
	aN = 0
	m.StepsLeft = b - 1
	eZ = Fn3021(m, l0, l3, aN, aN)
	a = m.M
	b = m.StepsLeft
	if eZ != 0 {
		goto f
	}
	d = aN
	goto a
bH:
	m.StepsLeft = b - 1
	e0 = Fn3026(m, l0, l3, 1, x)
	a = m.M
	b = m.StepsLeft
	if e0 != 0 {
		goto f
	}
	d = 0
	goto a
bG:
	if x == 0 {
		goto bE
	}
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if eQ != 1047 {
		goto bH
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(r)+68)))
	if cc&2048 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = x
	eR = cc | 2048
	*(*uint16)(unsafe.Add(a, uint32(r)+68)) = uint16(eR)
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+89)))
	if eS&1 == 0 {
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)+64))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+36))
	cd = *(*int32)(unsafe.Add(a, uint32(Z)+68))
	if uint32(aK) < uint32(cd) {
		goto bI
	}
	m.StepsLeft = b - 1
	Fn10874(m, aK, cd)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aM = 0
	m.StepsLeft = b - 1
	eY = Fn3021(m, l0, l3, aM, aM)
	a = m.M
	b = m.StepsLeft
	if eY != 0 {
		goto f
	}
	d = aM
	goto a
bJ:
	m.StepsLeft = b - 1
	Fn10874(m, aL, cf)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	eT = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	ce = eT + aK*20
	aa = *(*int32)(unsafe.Add(a, uint32(r)+60))
	if aa != 0 {
		goto bK
	}
bL:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(r)+68)))
	*(*uint16)(unsafe.Add(a, uint32(ce)+16)) = uint16(eX)
	goto p
bK:
	if aa&-268435456 == 268435456 {
		goto bM
	}
	ch = aa
bN:
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = ch
	goto bL
bM:
	aL = aa & 268435455
	cf = *(*int32)(unsafe.Add(a, uint32(Z)+276))
	if uint32(cf) <= uint32(aL) {
		goto bJ
	}
	eU = *(*int32)(unsafe.Add(a, uint32(Z)+272))
	cg = *(*int32)(unsafe.Add(a, uint32(eU+aL<<2)))
	eV = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = eV | 6
	eW = *(*int32)(unsafe.Add(a, uint32(r)+60))
	ch = eW
	goto bN
y:
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fm = 1
	*(*uint8)(unsafe.Add(a, uint32(fl)+74)) = uint8(fm)
	ae = 0
	goto o
bF:
	aO = 0
	m.StepsLeft = b - 1
	e3 = Fn3021(m, l0, l3, aO, aO)
	a = m.M
	b = m.StepsLeft
	if e3 == aO {
		ad = ab
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ci = ac + 4
	if ci < 0 {
		goto y
	}
	cj = l0 + 12
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(e4-ac) <= 3 {
		goto bO
	}
	ck = ci
bP:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ck
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e8 = 230
	*(*uint8)(unsafe.Add(a, uint32(e7+ac))) = uint8(e8)
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aP = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aP
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(fa) < uint32(aP) {
		goto bQ
	}
bR:
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cl = fb + ac
	fc = 1
	*(*uint16)(unsafe.Add(a, uint32(cl)+1)) = uint16(fc)
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(cl+3))) = uint8(cm)
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cn = aQ + 2
	if cn < cm {
		goto y
	}
	co = 1
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(fd-aQ) <= uint32(co) {
		goto bS
	}
	cp = cn
bT:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cp
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cq = fg + aQ
	*(*uint8)(unsafe.Add(a, uint32(cq)+1)) = uint8(ab)
	fh = 112
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(fh)
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aR = fi - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aR
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(aR) <= uint32(fj) {
		ad = co
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aR
	ae = 1
	goto o
bO:
	m.StepsLeft = b - 1
	e5 = Fn2959(m, cj, 4)
	a = m.M
	b = m.StepsLeft
	if e5 == 0 {
		ad = ab
		goto n
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ck = e6 + 4
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aP
	goto bR
bS:
	m.StepsLeft = b - 1
	fe = Fn2959(m, cj, 2)
	a = m.M
	b = m.StepsLeft
	if fe != 0 {
		ff = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		cp = ff + 2
		goto bT
	}
	ae = 0
	goto o
bo:
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fo = 1
	*(*uint8)(unsafe.Add(a, uint32(fn)+74)) = uint8(fo)
	aV = 0
	goto x
bp:
	m.StepsLeft = b - 1
	fq = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if fq != 0 {
		fr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		cs = fr + 1
		goto bq
	}
	aV = 0
	goto x
br:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = ft + 1
	goto bs
bt:
	if g == 227 {
		ah = aT
		goto m
	}
	ah = aT + 2
	goto m
bu:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aU
	goto bv
bw:
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fA = 1
	*(*uint8)(unsafe.Add(a, uint32(fz)+74)) = uint8(fA)
	d = af
	goto a
bx:
	m.StepsLeft = b - 1
	fC = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if fC == 0 {
		d = af
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cv = fD + 1
	goto by
bC:
	N = 0
	if l3 == N {
		O = N
		goto l
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	if gn != 1 {
		O = N
		goto l
	}
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if gp != 1028 {
		O = N
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	if gq != 1030 {
		O = N
		goto l
	}
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+16))
	if uint32(cP-536870917) < 3 {
		goto bU
	}
	cQ = 0
bV:
	O = cQ
l:
	if cx == 1023 {
		goto bW
	}
	m.StepsLeft = b - 1
	gs = Fn3045(m, l0, l2, 1)
	a = m.M
	b = m.StepsLeft
	if gs != 0 {
		goto j
	}
	d = 0
	goto a
bB:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if gl == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	gm = Fn3191(m, c+4)
	a = m.M
	b = m.StepsLeft
	if gm != 0 {
		goto j
	}
	d = 0
	goto a
bA:
	if y != 0 {
		goto c
	}
	if C == 8 {
		goto bX
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cH = *(*int32)(unsafe.Add(a, uint32(a1)))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+5)))
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(cH)+33)))
	cI = f7 | int32(uint32(f8&64)>>6)
	if cI&1 != 0 {
		goto bY
	}
	cJ = 94
bZ:
	if B == 0 {
		j = a1
		I = cJ
		goto z
	}
	if cI&1 != 0 {
		goto b0
	}
	cK = 80
b1:
	j = a1
	I = cK
z:
	al = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cL = al + 1
	if cL < 0 {
		goto b2
	}
	gb = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if al == gb {
		goto b3
	}
	cM = cL
b4:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cM
	a2 = I << 3
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[17]))))
	if ge&1 != 0 {
		goto b5
	}
b6:
	gg = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*uint8)(unsafe.Add(a, uint32(gg+al))) = uint8(I)
	cN = int32(*(*int8)(unsafe.Add(a, uint32(a2)+uint32(_consts[18]))))
	if 0 <= cN {
		am = cN
		goto q
	}
	gh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(gh+al)+1)))
	if 3 <= uint32(I-131) {
		goto b7
	}
	am = a3 + 3
q:
	gi = int32(*(*int8)(unsafe.Add(a, uint32(a2)+uint32(_consts[19]))))
	gj = *(*int32)(unsafe.Add(a, uint32(j)+184))
	a4 = gi + (gj - am)
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = a4
	gk = *(*int32)(unsafe.Add(a, uint32(j)+180))
	if uint32(gk) < uint32(a4) {
		goto b8
	}
b9:
	a5 = 1
A:
	if a5 != 0 {
		goto j
	}
	d = 0
	goto a
bz:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if fJ == 0 {
		goto c
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if 2 <= uint32(fK-7) {
		goto ca
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+16))
	m.StepsLeft = b - 1
	fO = Fn3192(m, c+60, fN)
	a = m.M
	b = m.StepsLeft
	if fO == 0 {
		goto cb
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if fP == 8 {
		i = cy
		H = 62
		goto B
	}
	ai = cy
cc:
	cz = *(*int32)(unsafe.Add(a, uint32(ai)))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+5)))
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(cz)+33)))
	cA = fQ | int32(uint32(fR&64)>>6)
	if cA&1 != 0 {
		goto cd
	}
	cB = 92
ce:
	fS = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if fS == 0 {
		i = ai
		H = cB
		goto B
	}
	if cA&1 != 0 {
		goto cf
	}
	cC = 78
cg:
	i = ai
	H = cC
B:
	fT = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cD = aj + 5
	if cD < 0 {
		goto ch
	}
	fW = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(fW-aj) <= 4 {
		goto ci
	}
	cE = cD
cj:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cE
	aX = H << 3
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[17]))))
	if fZ&1 != 0 {
		goto ck
	}
cl:
	f1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cF = f1 + aj
	*(*int32)(unsafe.Add(a, uint32(cF)+1)) = fT
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(H)
	cG = int32(*(*int8)(unsafe.Add(a, uint32(aX)+uint32(_consts[18]))))
	if 0 <= cG {
		ak = cG
		goto r
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(f2+aj)+1)))
	if 3 <= uint32(H-131) {
		goto cm
	}
	ak = aY + 3
r:
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(aX)+uint32(_consts[19]))))
	f4 = *(*int32)(unsafe.Add(a, uint32(i)+184))
	aZ = f3 + (f4 - ak)
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = aZ
	f5 = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if uint32(f5) < uint32(aZ) {
		goto cn
	}
co:
	a0 = 1
C:
	if a0 != 0 {
		goto j
	}
	d = 0
	goto a
bD:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+108)))
	if fH == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	fI = Fn3143(m, c+80)
	a = m.M
	b = m.StepsLeft
	if fI != 0 {
		goto j
	}
	d = 0
	goto a
ca:
	fL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ai = fL
	goto cc
cb:
	d = 0
	goto a
cd:
	cB = 93
	goto ce
cf:
	cC = 79
	goto cg
ch:
	fU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fV = 1
	*(*uint8)(unsafe.Add(a, uint32(fU)+74)) = uint8(fV)
	a0 = 0
	goto C
ci:
	m.StepsLeft = b - 1
	fX = Fn2959(m, i+12, 5)
	a = m.M
	b = m.StepsLeft
	if fX != 0 {
		fY = *(*int32)(unsafe.Add(a, uint32(i)+20))
		cE = fY + 5
		goto cj
	}
	a0 = 0
	goto C
ck:
	f0 = *(*int32)(unsafe.Add(a, uint32(i)+300))
	*(*int32)(unsafe.Add(a, uint32(i)+300)) = f0 + 1
	goto cl
cm:
	if H == 227 {
		ak = aY
		goto r
	}
	ak = aY + 2
	goto r
cn:
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = aZ
	goto co
bX:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	j = f6
	I = 65
	goto z
bY:
	cJ = 95
	goto bZ
b0:
	cK = 81
	goto b1
b2:
	f9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ga = 1
	*(*uint8)(unsafe.Add(a, uint32(f9)+74)) = uint8(ga)
	a5 = 0
	goto A
b3:
	m.StepsLeft = b - 1
	gc = Fn2959(m, j+12, 1)
	a = m.M
	b = m.StepsLeft
	if gc != 0 {
		gd = *(*int32)(unsafe.Add(a, uint32(j)+20))
		cM = gd + 1
		goto b4
	}
	a5 = 0
	goto A
b5:
	gf = *(*int32)(unsafe.Add(a, uint32(j)+300))
	*(*int32)(unsafe.Add(a, uint32(j)+300)) = gf + 1
	goto b6
b7:
	if I == 227 {
		am = a3
		goto q
	}
	am = a3 + 2
	goto q
b8:
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = a4
	goto b9
bU:
	cQ = cP - 536870916
	goto bV
bW:
	m.StepsLeft = b - 1
	gr = Fn3044(m, l0, l2, 1, O)
	a = m.M
	b = m.StepsLeft
	if gr != 0 {
		goto j
	}
	d = 0
	goto a
}
func Fn3403(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cW, b, l, cX, cY, bt, cZ, c0, c1, c2, c3, c4, c5, bu, c6, bv int32
	var bw, bx, c7, c8, by, c9, bz, bA, T, U, da, e, db, bB, V, bC int32
	var bD, bE, W, dc, dd, bF, de, df, bG, dg, dh, di, dj, bH, X, dk int32
	var dl, dm, bI, Y, Z, dn, do, dp, bJ, bK, dq, aa, bL, v, bM, r int32
	var d, f, ab, w, bN, ac, bO, ad, bP, bQ, ae, dr, bR, bS, bT, af int32
	var ag, ah, bU, bV, bW, ds, n, ai, aj, ak, al, bX, bY, am, dt, bZ int32
	var an, ao, du, dv, ap, aq, ar, g, dw, b0, dx, as, b1, x, b2, s int32
	var at, y, b3, au, b4, av, b5, b6, aw, dy, b7, b8, b9, ax, ay, az int32
	var ca, cb, cc, dz, o, aA, aB, aC, aD, cd, ce, aE, dA, cf, aF, aG int32
	var dB, dC, aH, aI, aJ, h, dD, cg, dE, z, ch, dF, dG, dH, dI, ci int32
	var A, dJ, cj, ck, dK, aK, cl, B, cm, t, aL, C, cn, aM, co, aN int32
	var cp, cq, aO, dL, cr, cs, aP, aQ, ct, aR, cu, cv, cw, dM, p, aS int32
	var aT, aU, aV, cx, cy, aW, dN, cz, aX, aY, dO, dP, aZ, a0, a1, i int32
	var dQ, cA, dR, a2, cB, D, cC, u, a3, E, cD, a4, cE, a5, cF, cG int32
	var a6, dS, cH, cI, a7, a8, cJ, a9, cK, cL, cM, dT, q, ba, bb, bc int32
	var bd, cN, cO, be, dU, cP, dV, j, bf, dW, bg, bh, dX, dY, bi, bj int32
	var bk, k, dZ, cQ, d0, F, cR, d1 int32
	var cS, d2, d3, d4, bl, bm, d5, d6, G, H, d7, I, cT, d8, d9, ea int64
	var bn, bo, eb, ec, J, K, ed, L, cU, ee, ef, eg, bp, bq, eh, ei int64
	var N, O, ej, P, cV, ek, el, em, br, bs, en, eo, Q, R, ep, S int64
	_ = dk
	cW = m.G0
	b = cW - 32
	m.G0 = b
	if l1 != 0 {
		goto G
	}
	Y = 0
	Z = 0
H:
	dn = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+16)))
	if do != 1 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(dp) < 15 {
		goto a
	}
	bJ = -2
	bK = int32(uint32(Z) >> 3)
	dq = *(*int32)(unsafe.Add(a, uint32(Z&-4096)+16))
	aa = bK&511 + dq<<5
	bL = 1
	v = int32(uint32(aa+bL) >> 15)
	bM = v * -1640531527
	if uint32(bM) <= uint32(bL) {
		goto I
	}
	r = bM & bJ
J:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	f = d + 1864
	ab = 0
	w = *(*int32)(unsafe.Add(a, uint32(d)+1872))
	if w == ab {
		ap = ab
		aq = ab
		goto c
	}
	cS = *(*int64)(unsafe.Add(a, uint32(f)))
	bN = base.I32_wrap_i64(cS) & 255
	ac = int32(uint32(r) >> (uint(bN) % 32))
	bO = 2
	ad = w + ac<<(uint(bO)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	bP = 32 - bN
	bQ = w + int32(1)<<(uint(bP)%32)<<(uint(bO)%32) + ac<<3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bQ
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == 0 {
		goto K
	}
	if ae&-2 != r {
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if dr != v {
		goto g
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	I = d3
h:
	an = base.I32_wrap_i64(int64(uint64(I) >> 32))
	ao = base.I32_wrap_i64(I)
	if ao == 0 {
		goto L
	}
	du = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(du) < 2 {
		ap = ao
		aq = an
		goto c
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	as = dv
i:
	if as == 0 {
		goto j
	}
	b1 = -2
	x = int32(uint32(aa) >> 15)
	b2 = x * -1640531527
	if uint32(b2) <= 1 {
		goto M
	}
	s = b2 & b1
N:
	at = 0
	y = *(*int32)(unsafe.Add(a, uint32(d)+1872))
	if y == at {
		aH = at
		aI = at
		goto d
	}
	cT = *(*int64)(unsafe.Add(a, uint32(f)))
	b3 = base.I32_wrap_i64(cT) & 255
	au = int32(uint32(s) >> (uint(b3) % 32))
	b4 = 2
	av = y + au<<(uint(b4)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	b5 = 32 - b3
	b6 = y + int32(1)<<(uint(b5)%32)<<(uint(b4)%32) + au<<3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b6
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw == 0 {
		goto O
	}
	if aw&-2 != s {
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b6)))
	if dy != x {
		goto k
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	L = d9
l:
	aF = base.I32_wrap_i64(int64(uint64(L) >> 32))
	aG = base.I32_wrap_i64(L)
	if aG == 0 {
		goto P
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(dB) < 2 {
		aH = aG
		aI = aF
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	z = dC
m:
	if z != 0 {
		goto Q
	}
R:
	dG = *(*int32)(unsafe.Add(a, uint32(l1)))
	dH = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+16)))
	if dI == 1 {
		goto S
	}
	ci = dG
T:
	A = *(*int32)(unsafe.Add(a, uint32(ci)))
	if A == 0 {
		goto a
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if dJ&128 != 0 {
		goto a
	}
	cj = -2
	ck = int32(uint32(A) >> 3)
	dK = *(*int32)(unsafe.Add(a, uint32(A&-4096)+16))
	aK = ck&511 + dK<<5
	cl = 1
	B = int32(uint32(aK+cl) >> 15)
	cm = B * -1640531527
	if uint32(cm) <= uint32(cl) {
		goto U
	}
	t = cm & cj
V:
	aL = 0
	C = *(*int32)(unsafe.Add(a, uint32(d)+1872))
	if C == aL {
		aZ = aL
		a0 = aL
		goto e
	}
	cU = *(*int64)(unsafe.Add(a, uint32(f)))
	cn = base.I32_wrap_i64(cU) & 255
	aM = int32(uint32(t) >> (uint(cn) % 32))
	co = 2
	aN = C + aM<<(uint(co)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	cp = 32 - cn
	cq = C + int32(1)<<(uint(cp)%32)<<(uint(co)%32) + aM<<3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cq
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO == 0 {
		goto W
	}
	if aO&-2 != t {
		goto n
	}
	dL = *(*int32)(unsafe.Add(a, uint32(cq)))
	if dL != B {
		goto n
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+16))
	P = ef
o:
	aX = base.I32_wrap_i64(int64(uint64(P) >> 32))
	aY = base.I32_wrap_i64(P)
	if aY == 0 {
		goto X
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if uint32(dO) < 2 {
		aZ = aX
		a0 = aY
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	a2 = dP
p:
	if a2 == 0 {
		goto j
	}
	cB = -2
	D = int32(uint32(aK) >> 15)
	cC = D * -1640531527
	if uint32(cC) <= 1 {
		goto Y
	}
	u = cC & cB
Z:
	a3 = 0
	E = *(*int32)(unsafe.Add(a, uint32(d)+1872))
	if E == a3 {
		bi = a3
		bj = a3
		goto f
	}
	cV = *(*int64)(unsafe.Add(a, uint32(f)))
	cD = base.I32_wrap_i64(cV) & 255
	a4 = int32(uint32(u) >> (uint(cD) % 32))
	cE = 2
	a5 = E + a4<<(uint(cE)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	cF = 32 - cD
	cG = E + int32(1)<<(uint(cF)%32)<<(uint(cE)%32) + a4<<3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cG
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 == 0 {
		goto aa
	}
	if a6&-2 != u {
		goto q
	}
	dS = *(*int32)(unsafe.Add(a, uint32(cG)))
	if dS != D {
		goto q
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+16))
	S = el
r:
	bg = base.I32_wrap_i64(int64(uint64(S) >> 32))
	bh = base.I32_wrap_i64(S)
	if bh == 0 {
		goto ab
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(dX) < 2 {
		bi = bg
		bj = bh
		goto f
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	F = dY
s:
	if F == 0 {
		goto a
	}
	cR = F + int32(uint32(aK)>>5)&1023<<2
	d1 = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = int32(int64(d1) | int64(int32(1)<<(uint(ck)%32)))
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return
G:
	l = l1 & -1048576
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if cX == 0 {
		goto ac
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l1-8)))
	bt = cY & -4
ad:
	cZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	c0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cZ)+8))))
	if c0 != 0 {
		goto ae
	}
	bu = l - -64
	c6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bu+int32(uint32(l1)>>6)&16380-256)))))
	bv = int32(uint32(l1) >> 3)
	if int32(uint32(c6)>>(uint(bv)%32))&1 != 0 {
		goto b
	}
	bw = 1
	bx = bv&131071 + bw
	c7 = 0
	c8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bu+int32(uint32(bx)>>3)&32764-256)))))
	if int32(uint32(c8)>>(uint(bx)%32))&bw == c7 {
		goto b
	}
	by = 7
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-4096)+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(c9<<2)+uint32(_consts[9])))
	if uint32(by) <= uint32(bz) {
		goto af
	}
	bA = bz
ag:
	T = bA | l1
	U = 0
	da = m.G0
	e = da - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(U)
	db = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(db+172)))
	if bB != 0 {
		goto ah
	}
	bE = U
ai:
	W = T & -1048576
	dc = *(*int32)(unsafe.Add(a, uint32(W)))
	if dc == 0 {
		goto aj
	}
	dd = *(*int32)(unsafe.Add(a, uint32(T&-8-8)))
	bF = dd & -4
ak:
	de = *(*int32)(unsafe.Add(a, uint32(bF)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+12))
	if df != 1 {
		goto al
	}
	bH = bE
am:
	if bH == 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X == 0 {
		goto t
	}
	dk = 8
	dl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	dm = dl - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(X)+8)), uint32(dm))
t:
	m.G0 = e + 16
b:
	Y = l
	Z = l1
	goto H
ac:
	bt = l + 32
	goto ad
ae:
	c1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(l1)>>6)&16380-192)))))
	if int32(uint32(c1)>>(uint(int32(uint32(l1)>>3))%32))&1 != 0 {
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-4096)+4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4<<2)+uint32(_consts[9])))
	m.StepsLeft = c - 1
	Fn3508(m, c3, l1, c5)
	a = m.M
	c = m.StepsLeft
	goto b
af:
	bA = by
	goto ag
ah:
	V = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	if V != 0 {
		goto an
	}
ao:
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bD)
	bE = bD
	goto ai
an:
	bC = 0
	m.StepsLeft = c - 1
	Fn1154(m, V, 8495374, bC, e+8, 31, bC)
	a = m.M
	c = m.StepsLeft
	goto ao
ap:
	bI = 0
	m.StepsLeft = c - 1
	Fn10874(m, bI, bI)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	bF = W + 32
	goto ak
al:
	bG = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(bG)+3444))
	if dg == 0 {
		goto ap
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bG)+3440))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	m.StepsLeft = c - 1
	Fn3524(m, di, T)
	a = m.M
	c = m.StepsLeft
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	bH = dj
	goto am
I:
	r = bJ
	goto J
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	ar = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = c - 1
	g = Fn1061(m, ar)
	a = m.M
	c = m.StepsLeft
	if g == 0 {
		goto u
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(g-4))))
	b0 = 0
	if base.B2i32(dw&3 == b0)|base.B2i32(ar == b0) != 0 {
		goto u
	}
	base.MemoryFill(m, g, int32(0), ar)
u:
	if g != 0 {
		goto aq
	}
ar:
	as = 0
	goto i
K:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	I = d2
	goto h
g:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bR)
	bS = -1
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bT = ac
	af = w
	ag = 1
	ah = ae
	bU = ad
	bV = bR
	bl = cS
	bm = d4
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bW = b + 8
	if bV != 0 {
		n = af
		ai = bW
		G = bl
		H = bm
		aj = 1
		goto v
	}
	if ah == 1 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = ah | 1
	d6 = *(*int64)(unsafe.Add(a, uint32(d)+1864))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+1872))
	n = ds
	ai = b + 16
	G = d6
	H = bm
	aj = 0
v:
	ak = (bT + ag) & int32(int64(bS<<(uint(bP)%32))^int64(bS))
	al = n + ak<<2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	if n != 0 {
		goto au
	}
	bX = 0
av:
	bY = n + bX<<2 + ak<<3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bY
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am != 0 {
		goto aw
	}
	bZ = ai
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	d7 = *(*int64)(unsafe.Add(a, uint32(bZ)))
	I = d7
	goto h
at:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	n = af
	ai = bW
	G = bl
	H = d5
	aj = 1
	goto v
au:
	bX = int32(1) << (uint(32-base.I32_wrap_i64(G)&255) % 32)
	goto av
w:
	bT = ak
	af = n
	ag = ag + 1
	ah = am
	bU = al
	bV = aj
	bl = G
	bm = H
	goto as
aw:
	if am&-2 != r {
		goto w
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bY)))
	if dt != v {
		goto w
	}
	bZ = b + 16
	goto ax
L:
	ap = 0
	aq = an
	goto c
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	m.StepsLeft = c - 1
	dx = Fn2607(m, f, b+16, b+8, b+28)
	a = m.M
	c = m.StepsLeft
	if dx == 0 {
		m.StepsLeft = c - 1
		Fn1062(m, g)
		a = m.M
		c = m.StepsLeft
		goto ar
	}
	base.MemoryFill(m, g, int32(0), int32(4096))
	as = g
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	bk = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = c - 1
	k = Fn1061(m, bk)
	a = m.M
	c = m.StepsLeft
	if k == 0 {
		goto x
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(k-4))))
	cQ = 0
	if base.B2i32(dZ&3 == cQ)|base.B2i32(bk == cQ) != 0 {
		goto x
	}
	base.MemoryFill(m, k, int32(0), bk)
x:
	if k != 0 {
		goto ay
	}
az:
	F = 0
	goto s
j:
	dV = m.G0
	j = dV - 1056
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8514157
	bf = j + 32
	m.StepsLeft = c - 1
	Fn3720(m, bf, 8452071, j+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	dW = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = c - 1
	Fn973(m, dW, 8631474, j)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = bf
	base.Wasm_trap_unreachable()
	for {
	}
M:
	s = b1
	goto N
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	aJ = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = c - 1
	h = Fn1061(m, aJ)
	a = m.M
	c = m.StepsLeft
	if h == 0 {
		goto y
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	cg = 0
	if base.B2i32(dD&3 == cg)|base.B2i32(aJ == cg) != 0 {
		goto y
	}
	base.MemoryFill(m, h, int32(0), aJ)
y:
	if h != 0 {
		goto aA
	}
aB:
	z = 0
	goto m
O:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	L = d8
	goto l
k:
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(b7)
	b8 = -1
	ea = *(*int64)(unsafe.Add(a, uint32(b)+8))
	b9 = au
	ax = y
	ay = 1
	az = aw
	ca = av
	cb = b7
	bn = cT
	bo = ea
aC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cc = b + 8
	if cb != 0 {
		o = ax
		aA = cc
		J = bn
		K = bo
		aB = 1
		goto z
	}
	if az == 1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = az | 1
	ec = *(*int64)(unsafe.Add(a, uint32(d)+1864))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+1872))
	o = dz
	aA = b + 16
	J = ec
	K = bo
	aB = 0
z:
	aC = (b9 + ay) & int32(int64(b8<<(uint(b5)%32))^int64(b8))
	aD = o + aC<<2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	if o != 0 {
		goto aE
	}
	cd = 0
aF:
	ce = o + cd<<2 + aC<<3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ce
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE != 0 {
		goto aG
	}
	cf = aA
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	ed = *(*int64)(unsafe.Add(a, uint32(cf)))
	L = ed
	goto l
aD:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	o = ax
	aA = cc
	J = bn
	K = eb
	aB = 1
	goto z
aE:
	cd = int32(1) << (uint(32-base.I32_wrap_i64(J)&255) % 32)
	goto aF
A:
	b9 = aC
	ax = o
	ay = ay + 1
	az = aE
	ca = aD
	cb = aB
	bn = J
	bo = K
	goto aC
aG:
	if aE&-2 != s {
		goto A
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ce)))
	if dA != x {
		goto A
	}
	cf = b + 16
	goto aH
P:
	aH = 0
	aI = aF
	goto d
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	m.StepsLeft = c - 1
	dE = Fn2607(m, f, b+16, b+8, b+28)
	a = m.M
	c = m.StepsLeft
	if dE == 0 {
		m.StepsLeft = c - 1
		Fn1062(m, h)
		a = m.M
		c = m.StepsLeft
		goto aB
	}
	base.MemoryFill(m, h, int32(0), int32(4096))
	z = h
	goto m
Q:
	ch = z + int32(uint32(aa)>>5)&1023<<2
	dF = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = int32(int64(dF) | int64(int32(1)<<(uint(bK)%32)))
	goto R
S:
	ci = l1
	goto T
U:
	t = cj
	goto V
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	a1 = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = c - 1
	i = Fn1061(m, a1)
	a = m.M
	c = m.StepsLeft
	if i == 0 {
		goto B
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(i-4))))
	cA = 0
	if base.B2i32(dQ&3 == cA)|base.B2i32(a1 == cA) != 0 {
		goto B
	}
	base.MemoryFill(m, i, int32(0), a1)
B:
	if i != 0 {
		goto aI
	}
aJ:
	a2 = 0
	goto p
W:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+16))
	P = ee
	goto o
n:
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(cr)
	cs = -1
	eg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aP = 1
	aQ = C
	ct = aM
	aR = aO
	cu = aN
	cv = cr
	bp = cU
	bq = eg
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cw = b + 8
	if cv != 0 {
		p = aQ
		aS = cw
		N = bp
		O = bq
		aT = 1
		goto C
	}
	if aR == 1 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = aR | 1
	ei = *(*int64)(unsafe.Add(a, uint32(d)+1864))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+1872))
	p = dM
	aS = b + 16
	N = ei
	O = bq
	aT = 0
C:
	aU = (aP + ct) & int32(int64(cs<<(uint(cp)%32))^int64(cs))
	aV = p + aU<<2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	if p != 0 {
		goto aM
	}
	cx = 0
aN:
	cy = p + cx<<2 + aU<<3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cy
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW != 0 {
		goto aO
	}
	cz = aS
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	ej = *(*int64)(unsafe.Add(a, uint32(cz)))
	P = ej
	goto o
aL:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	p = aQ
	aS = cw
	N = bp
	O = eh
	aT = 1
	goto C
aM:
	cx = int32(1) << (uint(32-base.I32_wrap_i64(N)&255) % 32)
	goto aN
D:
	aP = aP + 1
	aQ = p
	ct = aU
	aR = aW
	cu = aV
	cv = aT
	bp = N
	bq = O
	goto aK
aO:
	if aW&-2 != t {
		goto D
	}
	dN = *(*int32)(unsafe.Add(a, uint32(cy)))
	if dN != B {
		goto D
	}
	cz = b + 16
	goto aP
X:
	aZ = aX
	a0 = 0
	goto e
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	m.StepsLeft = c - 1
	dR = Fn2607(m, f, b+16, b+8, b+28)
	a = m.M
	c = m.StepsLeft
	if dR == 0 {
		m.StepsLeft = c - 1
		Fn1062(m, i)
		a = m.M
		c = m.StepsLeft
		goto aJ
	}
	base.MemoryFill(m, i, int32(0), int32(4096))
	a2 = i
	goto p
Y:
	u = cB
	goto Z
aa:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+16))
	S = ek
	goto r
q:
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(cH)
	cI = -1
	em = *(*int64)(unsafe.Add(a, uint32(b)+8))
	a7 = 1
	a8 = E
	cJ = a4
	a9 = a6
	cK = a5
	cL = cH
	br = cV
	bs = em
aQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cM = b + 8
	if cL != 0 {
		q = a8
		ba = cM
		Q = br
		R = bs
		bb = 1
		goto E
	}
	if a9 == 1 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = a9 | 1
	eo = *(*int64)(unsafe.Add(a, uint32(d)+1864))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+1872))
	q = dT
	ba = b + 16
	Q = eo
	R = bs
	bb = 0
E:
	bc = (a7 + cJ) & int32(int64(cI<<(uint(cF)%32))^int64(cI))
	bd = q + bc<<2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	if q != 0 {
		goto aS
	}
	cN = 0
aT:
	cO = q + cN<<2 + bc<<3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cO
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if be != 0 {
		goto aU
	}
	cP = ba
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	ep = *(*int64)(unsafe.Add(a, uint32(cP)))
	S = ep
	goto r
aR:
	en = *(*int64)(unsafe.Add(a, uint32(b)+16))
	q = a8
	ba = cM
	Q = br
	R = en
	bb = 1
	goto E
aS:
	cN = int32(1) << (uint(32-base.I32_wrap_i64(Q)&255) % 32)
	goto aT
F:
	a7 = a7 + 1
	a8 = q
	cJ = bc
	a9 = be
	cK = bd
	cL = bb
	br = Q
	bs = R
	goto aQ
aU:
	if be&-2 != u {
		goto F
	}
	dU = *(*int32)(unsafe.Add(a, uint32(cO)))
	if dU != D {
		goto F
	}
	cP = b + 16
	goto aV
ab:
	bi = bg
	bj = 0
	goto f
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	m.StepsLeft = c - 1
	d0 = Fn2607(m, f, b+16, b+8, b+28)
	a = m.M
	c = m.StepsLeft
	if d0 == 0 {
		m.StepsLeft = c - 1
		Fn1062(m, k)
		a = m.M
		c = m.StepsLeft
		goto az
	}
	base.MemoryFill(m, k, int32(0), int32(4096))
	F = k
	goto s
}
func Fn3417(m *base.Module, l0 int32, l1 int32) {
	var dP uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, dQ, dR, dS, k, bq, aa, N, br, dT, bs, bt, O, dU, bu, bv int32
	var bw, bx, ab, ac, ad, by, ae, dV, af, P, dW, ag, ah, dX, dY, dZ int32
	var d0, ai, aj, j, g, d1, bz, C, ak, bA, al, bB, am, bC, an, bD int32
	var ao, bE, ap, bF, aq, bG, bH, d2, q, r, s, bI, D, bJ, d3, d4 int32
	var bK, bL, bM, d5, bN, bO, d6, bP, d7, bQ, d8, d9, bR, ar, ea, eb int32
	var ec, e, bS, ed, as, bT, ee, Q, bU, ef, eg, eh, bV, bW, bX, bY int32
	var bZ, ei, b0, ej, b1, G, t, at, d, b2, ek, b3, R, el, i, b4 int32
	var em, b5, au, av, en, b6, b7, aw, b8, S, b9, ax, eo, l, ep, ca int32
	var E, ay, cb, az, cc, aA, cd, aB, ce, aC, cf, aD, cg, aE, ch, ci int32
	var eq, u, v, w, h, er, cj, ck, cl, cm, cn, co, I, cp, cq, cr int32
	var cs, J, aF, es, ct, cu, aG, cv, aH, aI, cw, et, eu, ev, cx, cy int32
	var T, cz, aJ, ew, cA, cB, f, aK, n, ex, cC, aL, cD, cE, aM, cF int32
	var aN, cG, aO, cH, aP, cI, aQ, cJ, aR, cK, ey, x, y, cL, cM, cN int32
	var cO, o, ez, cP, F, aS, cQ, aT, cR, aU, cS, aV, cT, aW, cU, aX int32
	var cV, aY, cW, cX, eA, z, A, B, p, eB, cY, eC, cZ, aZ, a0, eD int32
	var c0, c1, a1, a2, eE, c2, c3, a3, c4, a4, a5, c5, eF, eG, eH, c6 int32
	var c7, eI, c8, c9, da, db, dc, dd, K, de, df, dg, dh, L, a6, eJ int32
	var di, dj, a7, dk, a8, a9, dl, eK, eL, eM, dm, dn, U, do, ba, eN int32
	var dp, dq, eO, eP, eQ, dr, V, W, eR, ds, dt, bb, du, bc, dv, dw int32
	var bd, be, eS, eT, bf, bg, eU, dx, bh, dy, dz, bi, eV, eW, eX, bj int32
	var eY, bk, H, eZ, dA, bl, dB, e0, dC, bm, bn, dD, dE, e1, e2, dF int32
	var dG, e3, e4, dH, e5, e6, dI, e7, e8, e9, fa, bo, fb, fc, dJ, fd int32
	var fe, dK, dL, ff, fg, dM, fh, fi, dN, fj, fk, fl, fm, bp, fn, fo int32
	var dO, fp, fq, X, fr, fs, Y, ft, fu, Z, fv int32
	_, _, _, _, _, _, _, _, _, _, _ = dW, d8, d9, ea, eb, ec, ee, fb, fd, fn, fp
	c = l1 & -1048576
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+292)))
	if dQ != 2 {
		goto k
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	if dR != 1 {
		goto k
	}
	dS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+288))))
	if dS == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	bq = Fn1044(m, k+6328)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn3413(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = 0
	N = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	br = N & 128
	dT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	bs = N & 15
	if bs == aa {
		ac = aa
		ad = aa
		goto l
	}
	bt = m.G1
	O = bt + 52
	dU = *(*int32)(unsafe.Add(a, uint32(O)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	if dU != bu&1073741823 {
		ag = 63
		goto m
	}
	if N&3 != 1 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	if bv == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23]))) = bv - 1
	ah = 0
z:
	if ah != 0 {
		goto A
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+292)))
	if dX != 2 {
		goto k
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	if dY != 0 {
		goto i
	}
k:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+293)))
	if dZ == 2 {
		goto B
	}
C:
	ai = int32(uint32(l1) >> 12)
	aj = ai & 255
	j = int32(uint32(aj) >> 5)
	g = c + 84
	d1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+j<<2)))))
	bz = d1 & (int32(-1) << (uint(ai) % 32))
	if bz != 0 {
		q = j
		r = bz
		goto a
	}
	C = 256
	ak = j + 1
	if ak == 8 {
		s = C
		goto b
	}
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+ak<<2)))))
	if bA != 0 {
		q = ak
		r = bA
		goto a
	}
	al = j + 2
	if al == 8 {
		s = C
		goto b
	}
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+al<<2)))))
	if bB != 0 {
		q = al
		r = bB
		goto a
	}
	am = j + 3
	if am == 8 {
		s = C
		goto b
	}
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+am<<2)))))
	if bC != 0 {
		q = am
		r = bC
		goto a
	}
	an = j + 4
	if an == 8 {
		s = C
		goto b
	}
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+an<<2)))))
	if bD != 0 {
		q = an
		r = bD
		goto a
	}
	ao = j + 5
	if ao == 8 {
		s = C
		goto b
	}
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+ao<<2)))))
	if bE != 0 {
		q = ao
		r = bE
		goto a
	}
	ap = j + 6
	if ap == 8 {
		s = C
		goto b
	}
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+ap<<2)))))
	if bF != 0 {
		q = ap
		r = bF
		goto a
	}
	aq = j + 7
	if aq == 8 {
		s = C
		goto b
	}
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+aq<<2)))))
	if bG != 0 {
		q = aq
		r = bG
		goto a
	}
	if j == 0 {
		s = C
		goto b
	}
	bH = j | 8
	d2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+bH<<2)))))
	q = bH
	r = d2
a:
	s = base.I32_ctz(r) | q<<5
b:
	bI = 0
	D = (s-aj)<<12 + 4096
	if D != 0 {
		goto D
	}
	bJ = bI
E:
	if D != 0 {
		goto F
	}
G:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+293)))
	if d3 == 1 {
		goto H
	}
	bK = bI
I:
	bL = int32(uint32(l1)>>17) & 7
	bM = c + bL<<2
	d5 = 116
	bN = ai & 31
	bO = int32(1) << (uint(bN) % 32)
	d6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bM)+116))))
	if bO&d6 != 0 {
		goto J
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bK != 0 {
		goto K
	}
L:
	d9 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bQ)+48)), base.Ui32(D)))
M:
	bR = 2
	ar = int32(int64(bO) ^ int64(int32(-1)))
	ea = 0
	eb = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(c+20+bL<<(uint(bR)%32)))), base.Ui32(ar)))
	ec = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(bM+d5))), base.Ui32(ar)))
	e = c + 52
	bS = e + j<<(uint(bR)%32)
	ed = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ed & ar
	as = aj + int32(uint32(D)>>12) - 1
	bT = int32(uint32(as) >> 5)
	if 256 <= uint32(as) {
		goto N
	}
	ee = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(g+bT<<2))), base.Ui32(base.I32_rotl(int32(-2), as))))
	Q = l1 + D
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+293)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if ef == 1 {
		goto O
	}
	if bU != 1 {
		goto p
	}
	ei = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+152))))
	if ei != 0 {
		goto p
	}
	b0 = 0
	G = -1
	t = b0
	at = 1
	d = b0
q:
	b2 = Q & 1048575
	if b2 != 0 {
		goto P
	}
Q:
	if D == 0 {
		goto R
	}
	R = Q - 16
	el = 0
	*(*uint8)(unsafe.Add(a, uint32(R)+12)) = uint8(el)
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(R))) = 0
	i = R
S:
	if d == 0 {
		f = i
		goto r
	}
	b4 = 16
	em = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b5 = i - em + b4
	if uint32(b5) <= 1044479 {
		goto T
	}
	aw = b4
U:
	b8 = d + aw<<2
	S = *(*int32)(unsafe.Add(a, uint32(b8)))
	if S == 0 {
		goto V
	}
	ax = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(ax&-2))) = ax&1 | i
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = i
W:
	*(*int32)(unsafe.Add(a, uint32(b8))) = i
	eo = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = int32(int64(eo) | int64(int32(1)<<(uint(aw)%32)))
	f = i
r:
	aK = l1 & 1048575
	if aK == 4096 {
		goto j
	}
	n = int32(uint32(aK) >> 17)
	ex = *(*int32)(unsafe.Add(a, uint32(e+n<<2)))
	cC = ex & int32(base.Ui32(int32(-1))>>(uint(bN^31)%32))
	if cC != 0 {
		x = n
		y = cC
		goto c
	}
	if base.B2i32(n == 0)|base.B2i32(uint32(aK) < 131072) != 0 {
		goto d
	}
	aL = n - 1
	cD = *(*int32)(unsafe.Add(a, uint32(e+aL<<2)))
	if cD != 0 {
		goto X
	}
	if aL == 0 {
		goto d
	}
	cE = 2
	aM = n - cE
	cF = *(*int32)(unsafe.Add(a, uint32(e+aM<<(uint(cE)%32))))
	if cF != 0 {
		goto Y
	}
	if aM == 0 {
		goto d
	}
	aN = n - 3
	cG = *(*int32)(unsafe.Add(a, uint32(e+aN<<2)))
	if cG != 0 {
		goto Z
	}
	if aN == 0 {
		goto d
	}
	aO = n - 4
	cH = *(*int32)(unsafe.Add(a, uint32(e+aO<<2)))
	if cH != 0 {
		goto aa
	}
	if aO == 0 {
		goto d
	}
	aP = n - 5
	cI = *(*int32)(unsafe.Add(a, uint32(e+aP<<2)))
	if cI != 0 {
		goto ab
	}
	if aP == 0 {
		goto d
	}
	aQ = n - 6
	cJ = *(*int32)(unsafe.Add(a, uint32(e+aQ<<2)))
	if cJ != 0 {
		goto ac
	}
	if aQ == 0 {
		goto d
	}
	aR = n - 7
	cK = *(*int32)(unsafe.Add(a, uint32(e+aR<<2)))
	if cK != 0 {
		goto ad
	}
	if aR == 0 {
		goto d
	}
	ey = *(*int32)(unsafe.Add(a, uint32(e)))
	x = n | -8
	y = ey
c:
	cL = 12
	cM = base.I32_clz(y)<<(uint(cL)%32) | x<<17 ^ 126976 + c
	cN = int32(uint32(cM) >> (uint(cL) % 32))
	cO = cN & 255
	o = int32(uint32(cO) >> 5)
	ez = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+o<<2)))))
	cP = int32(-1) << (uint(cN) % 32) & ez
	if cP != 0 {
		goto ae
	}
	F = 256
	aS = o + 1
	if aS == 8 {
		B = F
		goto e
	}
	cQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+aS<<2)))))
	if cQ != 0 {
		z = aS
		A = cQ
		goto f
	}
	aT = o + 2
	if aT == 8 {
		B = F
		goto e
	}
	cR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+aT<<2)))))
	if cR != 0 {
		z = aT
		A = cR
		goto f
	}
	aU = o + 3
	if aU == 8 {
		B = F
		goto e
	}
	cS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+aU<<2)))))
	if cS != 0 {
		z = aU
		A = cS
		goto f
	}
	aV = o + 4
	if aV == 8 {
		B = F
		goto e
	}
	cT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+aV<<2)))))
	if cT != 0 {
		z = aV
		A = cT
		goto f
	}
	aW = o + 5
	if aW == 8 {
		B = F
		goto e
	}
	cU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+aW<<2)))))
	if cU != 0 {
		z = aW
		A = cU
		goto f
	}
	aX = o + 6
	if aX == 8 {
		B = F
		goto e
	}
	cV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+aX<<2)))))
	if cV != 0 {
		z = aX
		A = cV
		goto f
	}
	aY = o + 7
	if aY == 8 {
		B = F
		goto e
	}
	cW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+aY<<2)))))
	if cW != 0 {
		z = aY
		A = cW
		goto f
	}
	if o == 0 {
		B = F
		goto e
	}
	cX = o | 8
	eA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+cX<<2)))))
	z = cX
	A = eA
f:
	B = base.I32_ctz(A) | z<<5
e:
	if cM+(B-cO)<<12+4096 == l1 {
		goto j
	}
d:
	p = l1 - 16
	if p == 0 {
		goto j
	}
	if d == 0 {
		goto af
	}
	cY = 16
	eC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cZ = p - eC + cY
	if uint32(cZ) <= 1044479 {
		goto ag
	}
	a1 = cY
ah:
	a2 = d + a1<<2
	eE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if p == eE {
		goto ai
	}
aj:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c4 = -2
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(a3&c4))) = a4 | a3&a5
	*(*int32)(unsafe.Add(a, uint32(a4&c4)+4)) = a3 | a4&a5
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	c5 = a5 << (uint(a1) % 32)
	eF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if eF != 0 {
		goto ak
	}
	eH = *(*int32)(unsafe.Add(a, uint32(d)+68))
	c6 = eH & int32(int64(c5)^int64(int32(-1)))
al:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c7
	if d == 0 {
		goto n
	}
	c8 = 16
	c9 = f + c8
	da = c9 - eI
	if uint32(da) <= 1044479 {
		goto am
	}
	K = c8
an:
	de = c9 - c7
	if uint32(de) <= 1044479 {
		goto ao
	}
	L = 16
ap:
	if K == L {
		goto n
	}
	if 17 <= uint32(K) {
		goto aq
	}
	a6 = d + K<<2
	eJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if eJ == f {
		goto ar
	}
as:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dk = -2
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(a7&dk))) = a8 | a7&a9
	*(*int32)(unsafe.Add(a, uint32(a8&dk)+4)) = a7 | a8&a9
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	dl = a9 << (uint(K) % 32)
	eK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if eK != 0 {
		goto at
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+68))
	dm = eM & int32(int64(dl)^int64(int32(-1)))
au:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = dm
	if 17 <= uint32(L) {
		goto av
	}
	dn = d + L<<2
	U = *(*int32)(unsafe.Add(a, uint32(dn)))
	if U == 0 {
		goto aw
	}
	ba = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(ba&-2))) = ba&1 | f
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = f
ax:
	*(*int32)(unsafe.Add(a, uint32(dn))) = f
	eN = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = int32(int64(eN) | int64(int32(1)<<(uint(L)%32)))
n:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	if eO != 1 {
		goto j
	}
	eP = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(eP)
j:
	if at != 0 {
		goto i
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+268))
	dr = eQ & 131071
	if dr != 0 {
		goto ay
	}
	V = 17
az:
	if V == G {
		goto i
	}
	if uint32(G) < 18 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn10874(m, -1, 18)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	fu = m.G0
	Z = fu - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(Z))) = c1
	m.StepsLeft = b - 1
	fv = Fn10873(m, 8584077, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = fv
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	fs = m.G0
	Y = fs - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(Y))) = b7
	m.StepsLeft = b - 1
	ft = Fn10873(m, 8584077, Y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = ft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	fq = m.G0
	X = fq - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	m.StepsLeft = b - 1
	fr = Fn10873(m, 8584077, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = fr
	base.Wasm_trap_unreachable()
	for {
	}
A:
	fe = m.G1
	dK = 40
	*(*int32)(unsafe.Add(a, uint32(fe+dK))) = ah
	dL = 8530192
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff+dK)))
	m.StepsLeft = b - 1
	dM = Fn927(m, fg)
	a = m.M
	b = m.StepsLeft
	fh = *(*int32)(unsafe.Add(a, _consts[11]))
	if fh < 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	fi = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	dN = fi
aE:
	fj = *(*int32)(unsafe.Add(a, _consts[12]))
	fk = *(*int32)(unsafe.Add(a, _consts[13]))
	fl = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if fl == 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	fm = Fn1018(m, dL)
	a = m.M
	b = m.StepsLeft
	bp = 25925896
	m.StepsLeft = b - 1
	fn = Fn985(m, dL, fm, 1, bp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bp)
	a = m.M
	b = m.StepsLeft
aF:
	m.StepsLeft = b - 1
	fo = Fn1018(m, dM)
	a = m.M
	b = m.StepsLeft
	dO = 25925896
	m.StepsLeft = b - 1
	fp = Fn985(m, dM, fo, 1, dO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, dO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = fk
	*(*int32)(unsafe.Add(a, _consts[12])) = fj
	if base.B2i32(dN == 0) == 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
y:
	e2 = m.G1
	dF = 40
	*(*int32)(unsafe.Add(a, uint32(e2+dF))) = bq
	dG = 8530256
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3+dF)))
	m.StepsLeft = b - 1
	dH = Fn927(m, e4)
	a = m.M
	b = m.StepsLeft
	e5 = *(*int32)(unsafe.Add(a, _consts[11]))
	if e5 < 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	e6 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	dI = e6
aJ:
	e7 = *(*int32)(unsafe.Add(a, _consts[12]))
	e8 = *(*int32)(unsafe.Add(a, _consts[13]))
	e9 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if e9 == 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	fa = Fn1018(m, dG)
	a = m.M
	b = m.StepsLeft
	bo = 25925896
	m.StepsLeft = b - 1
	fb = Fn985(m, dG, fa, 1, bo)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bo)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bo)
	a = m.M
	b = m.StepsLeft
aK:
	m.StepsLeft = b - 1
	fc = Fn1018(m, dH)
	a = m.M
	b = m.StepsLeft
	dJ = 25925896
	m.StepsLeft = b - 1
	fd = Fn985(m, dH, fc, 1, dJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, dJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = e8
	*(*int32)(unsafe.Add(a, _consts[12])) = e7
	if base.B2i32(dI == 0) == 0 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b
	return
m:
	ah = ag
	goto z
l:
	by = k + 6332
aN:
	dP++
	if dP&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	dV = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(by))), base.Ui32(ae), base.Ui32(ac)))
	if ae != dV {
		goto aN
	}
	af = 0
	if base.B2i32(bs == af)|base.B2i32(br == af) == af {
		goto aO
	}
aP:
	P = 0
	if base.B2i32(dT == P)&base.B2i32(P <= ae) != 0 {
		ag = P
		goto m
	}
	dW = base.AtomicNotify(m, by, int32(0), int32(1))
	ag = P
	goto m
o:
	if br != 0 {
		goto aQ
	}
aR:
	bw = bu << 1 & (N << 29) >> 31 & 2147483647
	bx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ab
	if ab == bt+124 {
		ac = bw
		ad = O
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ab-4))) = bx
	ac = bw
	ad = O
	goto l
aQ:
	*(*int32)(unsafe.Add(a, uint32(O)+80)) = k + 6344
	goto aR
aO:
	*(*int32)(unsafe.Add(a, uint32(ad)+80)) = 0
	goto aP
B:
	d0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+152))))
	if d0 == 0 {
		goto i
	}
	goto C
D:
	bJ = 256
	goto E
F:
	base.MemoryFill(m, l1, int32(171), bJ)
	goto G
H:
	d4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+152))))
	bK = base.B2i32(d4 == 0)
	goto I
J:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[26]))) = d7 - D
	goto M
K:
	d8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bQ)+56)), base.Ui32(D)))
	goto L
O:
	if bU != 1 {
		goto s
	}
	eg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+152))))
	if eg != 0 {
		goto s
	}
	bX = -1
	bY = 1
	bZ = 0
aS:
	G = bX
	t = bZ
	at = bY
	d = c + 200
	goto q
s:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+268))
	bV = eh & 131071
	if bV != 0 {
		goto aT
	}
	bW = 17
aU:
	bX = bW
	bY = 0
	bZ = l0 + 184
	goto aS
aT:
	bW = base.I32_clz(bV) ^ 31
	goto aU
p:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	if ej != 0 {
		goto aV
	}
	b1 = l0 + 96
aW:
	G = -1
	t = 0
	at = 1
	d = b1
	goto q
aV:
	b1 = l0 + 24
	goto aW
aX:
	l = int32(uint32(Q)>>17) & 7
	ep = *(*int32)(unsafe.Add(a, uint32(e+l<<2)))
	ca = ep & (int32(-1) << (uint(b3) % 32))
	if ca != 0 {
		goto aY
	}
	E = 1048576
	ay = l + 1
	if ay == 8 {
		w = E
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e+ay<<2)))
	if cb != 0 {
		u = ay
		v = cb
		goto h
	}
	az = l + 2
	if az == 8 {
		w = E
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e+az<<2)))
	if cc != 0 {
		u = az
		v = cc
		goto h
	}
	aA = l + 3
	if aA == 8 {
		w = E
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e+aA<<2)))
	if cd != 0 {
		u = aA
		v = cd
		goto h
	}
	aB = l + 4
	if aB == 8 {
		w = E
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e+aB<<2)))
	if ce != 0 {
		u = aB
		v = ce
		goto h
	}
	aC = l + 5
	if aC == 8 {
		w = E
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e+aC<<2)))
	if cf != 0 {
		u = aC
		v = cf
		goto h
	}
	aD = l + 6
	if aD == 8 {
		w = E
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e+aD<<2)))
	if cg != 0 {
		u = aD
		v = cg
		goto h
	}
	aE = l + 7
	if aE == 8 {
		w = E
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e+aE<<2)))
	if ch != 0 {
		u = aE
		v = ch
		goto h
	}
	if l == 0 {
		w = E
		goto g
	}
	ci = l | 8
	eq = *(*int32)(unsafe.Add(a, uint32(e+ci<<2)))
	u = ci
	v = eq
h:
	w = base.I32_ctz(v)<<12 | u<<17
g:
	h = w + c - 16
	er = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l1
	if d == 0 {
		goto t
	}
	cj = 16
	ck = h + cj
	cl = ck - er
	if uint32(cl) <= 1044479 {
		goto aZ
	}
	I = cj
a0:
	cp = ck - l1
	if uint32(cp) <= 1044479 {
		goto a1
	}
	J = 16
a2:
	if I == J {
		goto t
	}
	if 17 <= uint32(I) {
		goto a3
	}
	aF = d + I<<2
	es = *(*int32)(unsafe.Add(a, uint32(aF)))
	if es == h {
		goto a4
	}
a5:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cv = -2
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(aG&cv))) = aH | aG&aI
	*(*int32)(unsafe.Add(a, uint32(aH&cv)+4)) = aG | aH&aI
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	cw = aI << (uint(I) % 32)
	et = *(*int32)(unsafe.Add(a, uint32(aF)))
	if et != 0 {
		goto a6
	}
	ev = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cx = ev & int32(int64(cw)^int64(int32(-1)))
a7:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = cx
	if 17 <= uint32(J) {
		goto a8
	}
	cy = d + J<<2
	T = *(*int32)(unsafe.Add(a, uint32(cy)))
	if T == 0 {
		goto a9
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ&-2))) = aJ&1 | h
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = h
ba:
	*(*int32)(unsafe.Add(a, uint32(cy))) = h
	ew = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = int32(int64(ew) | int64(int32(1)<<(uint(J)%32)))
t:
	f = h
	goto r
P:
	ek = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(b2)>>15)&28)))
	b3 = int32(uint32(Q) >> 12)
	if int32(uint32(ek)>>(uint(b3)%32))&1 == 0 {
		goto aX
	}
	goto Q
R:
	i = 0
	goto S
T:
	au = 26 - base.I32_clz(b5|1)
	av = 16
	en = base.B2i32(uint32(au) < uint32(av))
	if uint32(au) < uint32(av) {
		goto bb
	}
	b6 = av
bc:
	b7 = b6 + 1
	if en == 0 {
		goto aC
	}
	aw = b7
	goto U
bb:
	b6 = au
	goto bc
V:
	b9 = i | 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	goto W
aY:
	u = l
	v = ca
	goto h
a8:
	cB = 17
	m.StepsLeft = b - 1
	Fn10874(m, cB, cB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	cA = 17
	m.StepsLeft = b - 1
	Fn10874(m, cA, cA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	cm = 16
	cn = 26 - base.I32_clz(cl|1)
	if uint32(cm) <= uint32(cn) {
		goto bd
	}
	co = cn
be:
	I = co + 1
	goto a0
bd:
	co = cm
	goto be
a1:
	cq = 16
	cr = 26 - base.I32_clz(cp|1)
	if uint32(cq) <= uint32(cr) {
		goto bf
	}
	cs = cr
bg:
	J = cs + 1
	goto a2
bf:
	cs = cq
	goto bg
a4:
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if ct&1 != 0 {
		goto bh
	}
	cu = ct & -2
bi:
	*(*int32)(unsafe.Add(a, uint32(aF))) = cu
	goto a5
bh:
	cu = 0
	goto bi
a6:
	eu = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cx = int32(int64(eu) | int64(cw))
	goto a7
a9:
	cz = h | 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	goto ba
X:
	x = aL
	y = cD
	goto c
Y:
	x = aM
	y = cF
	goto c
Z:
	x = aN
	y = cG
	goto c
aa:
	x = aO
	y = cH
	goto c
ab:
	x = aP
	y = cI
	goto c
ac:
	x = aQ
	y = cJ
	goto c
ad:
	x = aR
	y = cK
	goto c
ae:
	z = o
	A = cP
	goto f
af:
	eB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eB
	goto n
ag:
	aZ = 26 - base.I32_clz(cZ|1)
	a0 = 16
	eD = base.B2i32(uint32(aZ) < uint32(a0))
	if uint32(aZ) < uint32(a0) {
		goto bj
	}
	c0 = a0
bk:
	c1 = c0 + 1
	if eD == 0 {
		goto aB
	}
	a1 = c1
	goto ah
bj:
	c0 = aZ
	goto bk
ai:
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c2&1 != 0 {
		goto bl
	}
	c3 = c2 & -2
bm:
	*(*int32)(unsafe.Add(a, uint32(a2))) = c3
	goto aj
bl:
	c3 = 0
	goto bm
ak:
	eG = *(*int32)(unsafe.Add(a, uint32(d)+68))
	c6 = int32(int64(eG) | int64(c5))
	goto al
av:
	dq = 17
	m.StepsLeft = b - 1
	Fn10874(m, dq, dq)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	dp = 17
	m.StepsLeft = b - 1
	Fn10874(m, dp, dp)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	db = 16
	dc = 26 - base.I32_clz(da|1)
	if uint32(db) <= uint32(dc) {
		goto bn
	}
	dd = dc
bo:
	K = dd + 1
	goto an
bn:
	dd = db
	goto bo
ao:
	df = 16
	dg = 26 - base.I32_clz(de|1)
	if uint32(df) <= uint32(dg) {
		goto bp
	}
	dh = dg
bq:
	L = dh + 1
	goto ap
bp:
	dh = df
	goto bq
ar:
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if di&1 != 0 {
		goto br
	}
	dj = di & -2
bs:
	*(*int32)(unsafe.Add(a, uint32(a6))) = dj
	goto as
br:
	dj = 0
	goto bs
at:
	eL = *(*int32)(unsafe.Add(a, uint32(d)+68))
	dm = int32(int64(eL) | int64(dl))
	goto au
aw:
	do = f | 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	goto ax
ay:
	V = base.I32_clz(dr) ^ 31
	goto az
u:
	bk = t + V<<2
	H = *(*int32)(unsafe.Add(a, uint32(bk)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	if eZ != 0 {
		goto bt
	}
	if H == 0 {
		goto bu
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	dC = -2
	bm = e0 & dC
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(bn&dC)+16)) = bn&1 | c
bv:
	dD = 76
bw:
	dE = dD + t
	e1 = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = int32(int64(e1) | int64(int32(1)<<(uint(V)%32)))
	goto i
v:
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(W)))
	if dz == 0 {
		goto bx
	}
	bi = t + 76
	eV = *(*int32)(unsafe.Add(a, uint32(dz)+16))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV&-2)+157)))
	if eW != 0 {
		bj = bi
		goto w
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = eX | bh
	goto u
x:
	eU = *(*int32)(unsafe.Add(a, uint32(bf)))
	dx = bf
	bh = bg
	dy = eU & (bg ^ -1)
	goto v
aA:
	W = t + G<<2
	eR = *(*int32)(unsafe.Add(a, uint32(W)))
	if eR == c {
		goto by
	}
bz:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	du = -2
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dv = 1
	*(*int32)(unsafe.Add(a, uint32(bb&du)+12)) = bc | bb&dv
	*(*int32)(unsafe.Add(a, uint32(bc&du)+16)) = bb | bc&dv
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(W)))
	if dw == 0 {
		goto bA
	}
	bd = int32(1) << (uint(G) % 32)
	be = t + 72
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+157)))
	if eS == 0 {
		bf = be
		bg = bd
		goto x
	}
	eT = *(*int32)(unsafe.Add(a, uint32(be)))
	dx = be
	bh = bd
	dy = int32(int64(eT) | int64(bd))
	goto v
by:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ds&1 != 0 {
		goto bB
	}
	dt = ds & -2
bC:
	*(*int32)(unsafe.Add(a, uint32(W))) = dt
	goto bz
bB:
	dt = 0
	goto bC
bA:
	bf = t + 72
	bg = int32(1) << (uint(G) % 32)
	goto x
w:
	eY = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = eY & (bh ^ -1)
	goto u
bx:
	bj = t + 76
	goto w
bt:
	if H == 0 {
		goto bD
	}
	bl = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(bl&-2)+12)) = bl&1 | c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = c
bE:
	*(*int32)(unsafe.Add(a, uint32(bk))) = c
	dD = 72
	goto bw
bD:
	dA = c | 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dA
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dA
	goto bE
bu:
	dB = c | 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dB
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dB
	*(*int32)(unsafe.Add(a, uint32(bk))) = c
	goto bv
aI:
	dI = 0
	goto aJ
aL:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto aM
aD:
	dN = 0
	goto aE
aG:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto aH
}
func Fn3524(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p0, c, p1, c2, p2, p3, f1, f2, p4, p5, f3, aH, aI, f4, p6, f5 int32
	var f6, c3, f7, cI, p7, c4, p8, p9, qa, f8, f9, qb, qc, qd, qe, qf int32
	var d, ga, qg, qh, qi, gb, qj, qk, ql, qm, aJ, aK, gc, qn, gd, ge int32
	var aL, c5, ai, qo, gf, c6, qp, qq, gg, qr, qs, gh, gi, gj, qt, gk int32
	var c7, gl, qu, qv, qw, qx, gm, gn, qy, qz, qA, qB, qC, e, gp, qD int32
	var qE, qF, gq, qG, qH, qI, qJ, aM, aN, c8, qK, qL, gr, gs, c9, gt int32
	var cJ, qM, da, qN, qO, qP, gu, gv, qQ, qR, qS, qT, qU, f, gw, qV int32
	var qW, qX, gx, qY, qZ, q0, q1, aO, aP, gy, q2, gz, gA, db, gB, cK int32
	var q3, dc, q4, q5, q6, gC, gD, q7, q8, q9, ra, rb, g, gE, rc, rd int32
	var re, gF, rf, rg, rh, ri, aQ, aR, gG, rj, gH, gI, aS, dd, aj, rk int32
	var gJ, de, rl, rm, gK, rn, ro, gL, gM, gN, rp, gO, df, gP, rq, rr int32
	var rs, rt, gQ, gR, ru, rv, rw, rx, ry, h, gS, rz, rA, rB, gT, rC int32
	var rD, rE, rF, aT, aU, gU, rG, gV, gW, dg, gX, cL, rH, dh, rI, rJ int32
	var rK, gY, gZ, rL, rM, rN, rO, rP, i, g0, rQ, rR, rS, g1, rT, rU int32
	var rV, rW, aV, j, di, rX, g2, g3, aW, dj, ak, rY, g4, cM, g5, rZ int32
	var al, r0, r1, g6, g7, g8, r2, g9, dk, ha, r3, r4, r5, r6, r7, r8 int32
	var hb, hc, r9, sa, sb, sc, sd, k, hd, se, sf, sg, he, sh, si, sj int32
	var sk, aX, aY, dl, sl, sm, hf, hg, dm, hh, cN, sn, dn, so, sp, sq int32
	var hi, hj, sr, ss, st, su, sv, l, hk, sw, sx, sy, hl, sz, sA, sB int32
	var sC, aZ, a0, hm, sD, hn, ho, a1, do, am, sE, hp, dp, sF, sG, hq int32
	var sH, sI, hr, hs, ht, sJ, hu, dq, hv, sK, sL, sM, sN, hw, hx, sO int32
	var sP, sQ, sR, sS, n, hy, sT, sU, sV, hz, sW, sX, sY, sZ, a2, an int32
	var hA, s0, hB, hC, a3, dr, ao, s1, hD, ds, s2, s3, dt, s4, s5, hE int32
	var hF, hG, s6, hH, du, hI, s7, s8, s9, ta, hJ, hK, tb, hL, hM, tc int32
	var td, te, tf, tg, o, hN, th, ti, tj, hO, tk, tl, tm, tn, dv, hP int32
	var hQ, dw, dx, to, dy, hR, tp, tq, hS, tr, hT, dz, hU, dA, hV, dB int32
	var dC, hW, hX, ts, hY, tt, dD, tu, tv, hZ, h0, tw, tx, h1, a4, a5 int32
	var h2, ty, h3, h4, dE, h5, cO, tz, dF, tA, tB, tC, h6, h7, tD, tE int32
	var tF, tG, tH, p, h8, tI, tJ, tK, h9, tL, tM, tN, tO, a6, a7, ia int32
	var tP, ib, ic, a8, dG, ap, tQ, id, dH, tR, tS, ie, tT, tU, ig, ih int32
	var ii, tV, ij, dI, ik, tW, tX, tY, tZ, il, im, t0, t1, t2, t3, t4 int32
	var q, in, t5, t6, t7, io, t8, t9, ua, ub, a9, ba, dJ, uc, ud, ip int32
	var iq, dK, ir, cP, ue, dL, uf, ug, uh, is, it, ui, uj, uk, ul, um int32
	var r, iu, un, uo, up, iv, uq, ur, us, ut, bb, bc, iw, uu, ix, iy int32
	var dM, iz, cQ, uv, dN, uw, ux, uy, iA, iB, uz, uA, uB, uC, uD, s int32
	var iC, uE, uF, uG, iD, uH, uI, uJ, uK, bd, be, iE, uL, iF, iG, bf int32
	var dO, aq, uM, iH, dP, uN, uO, iI, uP, uQ, iJ, iK, iL, uR, iM, dQ int32
	var iN, uS, uT, uU, uV, iO, iP, uW, uX, uY, uZ, u0, t, iQ, u1, u2 int32
	var u3, iR, u4, u5, u6, u7, bg, bh, iS, u8, iT, iU, dR, iV, cR, u9 int32
	var dS, va, vb, vc, iW, iX, vd, ve, vf, vg, vh, u, iY, vi, vj, vk int32
	var iZ, vl, vm, vn, vo, bi, v, dT, vp, i0, i1, bj, dU, ar, vq, i2 int32
	var cS, i3, vr, as, vs, vt, i4, i5, i6, vu, i7, dV, i8, vv, vw, vx int32
	var vy, vz, vA, i9, ja, vB, vC, vD, vE, vF, w, jb, vG, vH, vI, jc int32
	var vJ, vK, vL, vM, bk, bl, dW, vN, vO, jd, je, dX, jf, cT, vP, dY int32
	var vQ, vR, vS, jg, jh, vT, vU, vV, vW, vX, x, ji, vY, vZ, v0, jj int32
	var v1, v2, v3, v4, bm, bn, jk, v5, jl, jm, bo, dZ, at, v6, jn, d0 int32
	var v7, v8, jo, v9, wa, jp, jq, jr, wb, js, d1, jt, wc, wd, we, wf int32
	var ju, jv, wg, wh, wi, wj, wk, y, jw, wl, wm, wn, jx, wo, wp, wq int32
	var wr, bp, au, jy, ws, jz, jA, bq, d2, av, wt, jB, d3, wu, wv, d4 int32
	var ww, wx, jC, jD, jE, wy, jF, d5, jG, wz, wA, wB, wC, jH, jI, wD int32
	var jJ, jK, wE, wF, wG, wH, wI, z, jL, wJ, wK, wL, jM, wM, wN, wO int32
	var wP, d6, jN, jO, d7, d8, wQ, d9, jP, wR, wS, jQ, wT, jR, ea, jS int32
	var eb, jT, ec, ed, jU, jV, wU, jW, wV, ee, wW, wX, jX, jY, wY, wZ int32
	var jZ, br, bs, j0, w0, j1, j2, ef, j3, cU, w1, eg, w2, w3, w4, j4 int32
	var j5, w5, w6, w7, w8, w9, A, j6, xa, xb, xc, j7, xd, xe, xf, xg int32
	var bt, bu, j8, xh, j9, ka, bv, eh, aw, xi, kb, ei, xj, xk, kc, xl int32
	var xm, kd, ke, kf, xn, kg, ej, kh, xo, xp, xq, xr, ki, kj, xs, xt int32
	var xu, xv, xw, B, kk, xx, xy, xz, kl, xA, xB, xC, xD, bw, bx, ek int32
	var xE, xF, km, kn, el, ko, cV, xG, em, xH, xI, xJ, kp, kq, xK, xL int32
	var xM, xN, xO, C, kr, xP, xQ, xR, ks, xS, xT, xU, xV, by, bz, kt int32
	var xW, ku, kv, en, kw, cW, xX, eo, xY, xZ, x0, kx, ky, x1, x2, x3 int32
	var x4, x5, D, kz, x6, x7, x8, kA, x9, ya, yb, yc, bA, bB, kB, yd int32
	var kC, kD, bC, ep, ax, ye, kE, eq, yf, yg, kF, yh, yi, kG, kH, kI int32
	var yj, kJ, er, kK, yk, yl, ym, yn, kL, kM, yo, yp, yq, yr, ys, E int32
	var kN, yt, yu, yv, kO, yw, yx, yy, yz, bD, bE, kP, yA, kQ, kR, es int32
	var kS, cX, yB, et, yC, yD, yE, kT, kU, yF, yG, yH, yI, yJ, F, kV int32
	var yK, yL, yM, kW, yN, yO, yP, yQ, bF, G, eu, yR, kX, kY, bG, ev int32
	var ay, yS, kZ, cY, k0, yT, az, yU, yV, k1, k2, k3, yW, k4, ew, k5 int32
	var yX, yY, yZ, y0, y1, y2, k6, k7, y3, y4, y5, y6, y7, H, k8, y8 int32
	var y9, za, k9, zb, zc, zd, ze, bH, bI, ex, zf, zg, la, lb, ey, lc int32
	var cZ, zh, ez, zi, zj, zk, ld, le, zl, zm, zn, zo, zp, I, lf, zq int32
	var zr, zs, lg, zt, zu, zv, zw, bJ, bK, lh, zx, li, lj, bL, eA, aA int32
	var zy, lk, eB, zz, zA, ll, zB, zC, lm, ln, lo, zD, lp, eC, lq, zE int32
	var zF, zG, zH, lr, ls, zI, zJ, zK, zL, zM, J, lt, zN, zO, zP, lu int32
	var zQ, zR, zS, zT, bM, aB, lv, zU, lw, lx, bN, eD, aC, zV, ly, eE int32
	var zW, zX, eF, zY, zZ, lz, lA, lB, z0, lC, eG, lD, z1, z2, z3, z4 int32
	var lE, lF, z5, lG, lH, z6, z7, z8, z9, Aa, K, lI, Ab, Ac, Ad, lJ int32
	var Ae, Af, Ag, Ah, eH, lK, lL, eI, eJ, Ai, eK, lM, Aj, Ak, lN, Al int32
	var lO, eL, lP, eM, lQ, eN, eO, lR, lS, Am, lT, An, eP, Ao, Ap, lU int32
	var lV, Aq, Ar, lW, bO, bP, lX, As, lY, lZ, eQ, l2, eR, At, eS, Au int32
	var Av, Aw, l3, l4, Ax, Ay, Az, L, l5, AA, AB, AC, l6, AD, AE, AF int32
	var AG, bQ, bR, l7, AH, l8, l9, bS, eT, bT, AI, ma, eU, AJ, AK, mb int32
	var AL, AM, mc, md, me, AN, mf, mg, mh, AO, AP, mi, mj, AQ, AR, AS int32
	var N, mk, AT, AU, AV, ml, AW, AX, AY, AZ, bU, bV, eV, A0, A1, mm int32
	var mn, eW, mo, eX, A2, eY, A3, A4, A5, mp, mq, A6, A7, A8, O, mr int32
	var A9, Ba, Bb, ms, Bc, Bd, Be, Bf, bW, bX, mt, Bg, mu, mv, eZ, mw int32
	var e0, Bh, e1, Bi, Bj, Bk, mx, my, Bl, Bm, Bn, P, mz, Bo, Bp, Bq int32
	var mA, Br, Bs, Bt, Bu, bY, bZ, mB, Bv, mC, mD, b0, e2, b1, Bw, mE int32
	var e3, Bx, By, mF, Bz, BA, mG, mH, mI, BB, mJ, mK, mL, BC, BD, mM int32
	var mN, BE, BF, BG, Q, mO, BH, BI, BJ, mP, BK, BL, BM, BN, b2, b3 int32
	var mQ, BO, mR, mS, e4, mT, e5, BP, e6, BQ, BR, BS, mU, mV, BT, BU int32
	var BV, R, mW, BW, BX, BY, mX, BZ, B0, B1, B2, b4, S, e7, B3, mY int32
	var mZ, b5, e8, b6, B4, m0, c0, m1, B5, aD, B6, B7, m2, m3, m4, B8 int32
	var m5, m6, m7, B9, Ca, Cb, Cc, m8, m9, Cd, Ce, Cf, T, na, Cg, Ch int32
	var Ci, nb, Cj, Ck, Cl, Cm, b7, b8, e9, Cn, Co, nc, nd, fa, ne, fb int32
	var Cp, fc, Cq, Cr, Cs, nf, ng, Ct, Cu, Cv, U, nh, Cw, Cx, Cy, ni int32
	var Cz, CA, CB, CC, b9, ca, nj, CD, nk, nl, cb, fd, cc, CE, nm, fe int32
	var CF, CG, nn, CH, CI, no, np, nq, CJ, nr, ns, nt, CK, CL, nu, nv int32
	var CM, CN, CO, V, nw, CP, CQ, CR, nx, CS, CT, CU, CV, cd, aE, ny int32
	var CW, nz, nA, ce, ff, cf, CX, nB, fg, CY, CZ, fh, C0, C1, nC, nD int32
	var nE, C2, nF, nG, nH, C3, C4, nI, nJ, C5, nK, nL, C6, C7, C8, W int32
	var nM, C9, Da, Db, nN, Dc, Dd, De, Df, fi, nO, nP, fj, fk, Dg, fl int32
	var nQ, Dh, Di, nR, Dj, nS, fm, nT, fn, nU, fo, fp, nV, nW, Dk, nX int32
	var Dl, fq, Dm, Dn, nY, nZ, Do, Dp, n0, cg, ch, n1, Dq, n2, n3, fr int32
	var n4, fs, Dr, ft, Ds, Dt, Du, n5, n6, Dv, Dw, Dx, X, n7, Dy, Dz int32
	var DA, n8, DB, DC, DD, DE, ci, cj, n9, DF, oa, ob, ck, fu, cl, DG int32
	var oc, fv, DH, DI, od, DJ, DK, oe, of, og, DL, oh, oi, oj, DM, DN int32
	var ok, ol, DO, DP, DQ, Y, om, DR, DS, DT, on, DU, DV, DW, DX, cm int32
	var cn, fw, DY, DZ, oo, op, fx, oq, fy, D0, fz, D1, D2, D3, or, os int32
	var D4, D5, D6, Z, ot, D7, D8, D9, ou, Ea, Eb, Ec, Ed, co, cp, ov int32
	var Ee, ow, ox, fA, oy, fB, Ef, fC, Eg, Eh, Ei, oz, oA, Ej, Ek, El int32
	var aa, oB, Em, En, Eo, oC, Ep, Eq, Er, Es, cq, cr, oD, Et, oE, oF int32
	var cs, fD, ct, Eu, oG, fE, Ev, Ew, oH, Ex, Ey, oI, oJ, oK, Ez, oL int32
	var oM, oN, EA, EB, oO, oP, EC, ED, EE, ab, oQ, EF, EG, EH, oR, EI int32
	var EJ, EK, EL, cu, cv, oS, EM, oT, oU, fF, oV, fG, EN, fH, EO, EP int32
	var EQ, oW, oX, ER, ES, ET, ac, oY, EU, EV, EW, oZ, EX, EY, EZ, E0 int32
	var cw, ad, fI, E1, o0, o1, cx, fJ, cy, E2, o2, c1, o3, E3, aF, E4 int32
	var E5, o4, o5, o6, E6, o7, o8, o9, E7, E8, E9, Fa, pa, pb, Fb, Fc int32
	var Fd, ae, pc, Fe, Ff, Fg, pd, Fh, Fi, Fj, Fk, cz, cA, fK, Fl, Fm int32
	var pe, pf, fL, pg, fM, Fn, fN, Fo, Fp, Fq, ph, pi, Fr, Fs, Ft, af int32
	var pj, Fu, Fv, Fw, pk, Fx, Fy, Fz, FA, cB, cC, pl, FB, pm, pn, cD int32
	var fO, cE, FC, po, fP, FD, FE, pp, FF, FG, pq, pr, ps, FH, pt, pu int32
	var pv, FI, FJ, pw, px, FK, FL, FM, ag, py, FN, FO, FP, pz, FQ, FR int32
	var FS, FT, cF, aG, pA, FU, pB, pC, cG, fQ, cH, FV, pD, fR, FW, FX int32
	var fS, FY, FZ, pE, pF, pG, F0, pH, pI, pJ, F1, F2, pK, pL, F3, pM int32
	var pN, F4, F5, F6, ah, pO, F7, F8, F9, pP, Ga, Gb, Gc, Gd, fT, pQ int32
	var pR, fU, fV, Ge, fW, pS, Gf, Gg, pT, Gh, pU, fX, pV, fY, pW, fZ int32
	var f0, pX, pY, Gi, pZ, Gj int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qd, qu, qA, qS, q9, rq, rw, rN, r3, sb, st, sK, sQ, s7, te, tt
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tF, tW, t2, uk, uB, uS, uY, vf, vv, vD, vV, wc, wi, wz, wG, wV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w7, xo, xu, xM, x3, yk, yq, yH, yX, y5, zn, zE, zK, z1, z8, An
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Az, AO, AS, A8, Bn, BC, BG, BV, B9, Cf, Cv, CK, CO, C3, C8, Dl
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Dx, DM, DQ, D6, El, EA, EE, ET, E7, Fd, Ft, FI, FM, F1, F6, Gj
	p0 = m.G0
	c = p0 - 48
	m.G0 = c
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	switch p1 {
	case 0:
		goto bx
	case 1:
		goto by
	case 2:
		goto bz
	case 3:
		goto bA
	case 4:
		goto bB
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8610817
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return
bB:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	fq = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(fq)
	Dm = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(Dm)
	*(*int32)(unsafe.Add(a, uint32(c)+29)) = fq
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25400620
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fq
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	Dn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Dn
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0 + 72
	nY = 7
	nZ = l1 & nY
	if nZ == nY {
		goto bC
	}
	n0 = nZ
bD:
	switch n0 {
	case 0:
		goto bE
	case 1, 2:
		goto a
	case 3:
		goto bF
	case 4:
		goto bG
	case 5:
		goto bH
	default:
		goto g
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
	}
bA:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(eP)
	Ao = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(Ao)
	*(*int32)(unsafe.Add(a, uint32(c)+29)) = eP
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25400560
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eP
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	Ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Ap
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0 + 72
	lU = 7
	lV = l1 & lU
	if lV == lU {
		goto bO
	}
	lW = lV
bP:
	switch lW {
	case 0:
		goto bQ
	case 1, 2:
		goto b
	case 3:
		goto bR
	case 4:
		goto bS
	case 5:
		goto bT
	default:
		goto g
	case 7:
		goto bU
	case 8:
		goto bV
	case 9:
		goto bW
	case 10:
		goto bX
	case 11:
		goto bY
	case 12:
		goto bZ
	}
bz:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	ee = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ee)
	wW = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(wW)
	*(*int32)(unsafe.Add(a, uint32(c)+29)) = ee
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25400500
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ee
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	wX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wX
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0 + 72
	jX = 7
	jY = l1 & jX
	if jY == jX {
		goto b0
	}
	jZ = jY
b1:
	switch jZ {
	case 0:
		goto b2
	case 1, 2:
		goto c
	case 3:
		goto b3
	case 4:
		goto b4
	case 5:
		goto b5
	default:
		goto g
	case 7:
		goto b6
	case 8:
		goto b7
	case 9:
		goto b8
	case 10:
		goto b9
	case 11:
		goto ca
	case 12:
		goto cb
	}
by:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	dD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(dD)
	tu = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(tu)
	*(*int32)(unsafe.Add(a, uint32(c)+29)) = dD
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25400440
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dD
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	tv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = tv
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0 + 72
	hZ = 7
	h0 = l1 & hZ
	if h0 == hZ {
		goto cc
	}
	h1 = h0
cd:
	switch h1 {
	case 0:
		goto ce
	case 1, 2:
		goto d
	case 3:
		goto cf
	case 4:
		goto cg
	case 5:
		goto ch
	default:
		goto g
	case 7:
		goto ci
	case 8:
		goto cj
	case 9:
		goto ck
	case 10:
		goto cl
	case 11:
		goto cm
	case 12:
		goto cn
	}
bx:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(c2)
	p2 = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(p2)
	*(*int32)(unsafe.Add(a, uint32(c)+29)) = c2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25400380
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	p3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p3
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0 + 72
	f1 = 7
	f2 = l1 & f1
	if f2 == f1 {
		goto co
	}
	f3 = f2
cp:
	switch f3 {
	case 0:
		goto cq
	case 1, 2:
	case 3:
		goto cr
	case 4:
		goto cs
	case 5:
		goto ct
	default:
		goto g
	case 7:
		goto cu
	case 8:
		goto cv
	case 9:
		goto cw
	case 10:
		goto cx
	case 11:
		goto cy
	case 12:
		goto cz
	}
f:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	hP = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if base.B2i32(hP == 0)|hQ&1 != 0 {
		dB = hQ
		dC = dv + 4
		goto az
	}
	dw = dv
	dx = hP
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	to = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(to+dx<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = dx - 1
	hR = dy & -1048576
	tp = *(*int32)(unsafe.Add(a, uint32(hR)))
	if tp == 0 {
		goto cB
	}
	tq = *(*int32)(unsafe.Add(a, uint32(dy&-8-8)))
	hS = tq & -4
cC:
	tr = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = tr
	hT = 4
	m.StepsLeft = b - 1
	Fn3799(m, c+hT, dy)
	a = m.M
	b = m.StepsLeft
	dz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	hU = dz + hT
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	hV = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	if hV == 0 {
		dB = dA
		dC = hU
		goto az
	}
	if dA&1 == 0 {
		dw = dz
		dx = hV
		goto cA
	}
	dB = dA
	dC = hU
az:
	if dB&1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hX = 3
	ts = *(*int32)(unsafe.Add(a, uint32(hW)+4092))
	if uint32(ts-2) < uint32(hX) {
		goto cD
	}
	hY = 1
cE:
	tt = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(hW)+4024)), base.Ui32(hY)))
	goto e
cu:
	a2 = c + 4
	an = l1 & -8
	hA = an & -1048576
	s0 = *(*int32)(unsafe.Add(a, uint32(hA)+32))
	hB = *(*int32)(unsafe.Add(a, uint32(s0)+12))
	if hB == 1 {
		goto aA
	}
	hC = int32(uint32(an) >> 3)
	a3 = int32(1) << (uint(hC) % 32)
	dr = hA - -64
	ao = dr + int32(uint32(an)>>6)&16380 - 256
	s1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	if a3&s1 != 0 {
		goto aA
	}
	hD = hC & 131071
	if int32(1)<<(uint(hB)%32)&12 != 0 {
		goto cF
	}
	tb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	if tb&a3 != 0 {
		goto m
	}
	hL = 1
	hM = hD + hL
	tc = 0
	td = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dr+int32(uint32(hM)>>3)&32764-256)))))
	if int32(uint32(td)>>(uint(hM)%32))&hL == tc {
		goto m
	}
	te = 0
	tf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	tg = int32(int64(tf) | int64(a3))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ao))), uint32(tg))
	o = *(*int32)(unsafe.Add(a, uint32(a2)+40))
	hN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	th = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if hN == th {
		goto cG
	}
	hO = hN
cH:
	tk = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(tk+hO<<2))) = an | 7
	tl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = tl + 1
m:
	tn = 1
	*(*uint8)(unsafe.Add(a, uint32(a2)+27)) = uint8(tn)
aA:
	goto f
cz:
	aZ = c + 4
	a0 = l1 & -8
	hm = a0 & -1048576
	sD = *(*int32)(unsafe.Add(a, uint32(hm)+32))
	hn = *(*int32)(unsafe.Add(a, uint32(sD)+12))
	if hn == 1 {
		goto aB
	}
	ho = int32(uint32(a0) >> 3)
	a1 = int32(1) << (uint(ho) % 32)
	do = hm - -64
	am = do + int32(uint32(a0)>>6)&16380 - 256
	sE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)))))
	if a1&sE != 0 {
		goto aB
	}
	hp = ho & 131071
	if int32(1)<<(uint(hn)%32)&12 != 0 {
		goto cI
	}
	sN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)))))
	if sN&a1 != 0 {
		goto n
	}
	hw = 1
	hx = hp + hw
	sO = 0
	sP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(do+int32(uint32(hx)>>3)&32764-256)))))
	if int32(uint32(sP)>>(uint(hx)%32))&hw == sO {
		goto n
	}
	sQ = 0
	sR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)))))
	sS = int32(int64(sR) | int64(a1))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(am))), uint32(sS))
	n = *(*int32)(unsafe.Add(a, uint32(aZ)+40))
	hy = *(*int32)(unsafe.Add(a, uint32(n)+4))
	sT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if hy == sT {
		goto cJ
	}
	hz = hy
cK:
	sW = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(sW+hz<<2))) = a0 | 7
	sX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = sX + 1
n:
	sZ = 1
	*(*uint8)(unsafe.Add(a, uint32(aZ)+27)) = uint8(sZ)
aB:
	goto f
cr:
	aX = c + 4
	aY = l1 & -8
	dl = aY & -1048576
	sl = *(*int32)(unsafe.Add(a, uint32(dl)))
	if sl != 0 {
		goto af
	}
	sm = *(*int32)(unsafe.Add(a, uint32(dl)+32))
	hf = *(*int32)(unsafe.Add(a, uint32(sm)+12))
	if hf == 1 {
		goto af
	}
	hg = int32(uint32(aY) >> 3)
	dm = int32(1) << (uint(hg) % 32)
	hh = dl - -64
	cN = hh + int32(uint32(aY)>>6)&16380 - 256
	sn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cN)))))
	if dm&sn != 0 {
		goto af
	}
	if int32(1)<<(uint(hf)%32)&12 != 0 {
		goto cL
	}
	sq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cN)))))
	if sq&dm != 0 {
		goto o
	}
	hi = 1
	hj = hg&131071 + hi
	sr = 0
	ss = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hh+int32(uint32(hj)>>3)&32764-256)))))
	if int32(uint32(ss)>>(uint(hj)%32))&hi == sr {
		goto o
	}
	st = 0
	su = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cN)))))
	sv = int32(int64(su) | int64(dm))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cN))), uint32(sv))
	l = *(*int32)(unsafe.Add(a, uint32(aX)+40))
	hk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	sw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hk == sw {
		goto cM
	}
	hl = hk
cN:
	sz = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(sz+hl<<2))) = aY | 3
	sA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = sA + 1
o:
	sC = 1
	*(*uint8)(unsafe.Add(a, uint32(aX)+27)) = uint8(sC)
af:
	goto f
cy:
	aV = c + 4
	j = l1 & -8
	di = j & -1048576
	rX = *(*int32)(unsafe.Add(a, uint32(di)+32))
	g2 = *(*int32)(unsafe.Add(a, uint32(rX)+12))
	if g2 == 1 {
		goto aC
	}
	g3 = int32(uint32(j) >> 3)
	aW = int32(1) << (uint(g3) % 32)
	dj = di - -64
	ak = dj + int32(uint32(j)>>6)&16380 - 256
	rY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)))))
	if aW&rY != 0 {
		goto aC
	}
	g4 = g3 & 131071
	if int32(1)<<(uint(g2)%32)&12 != 0 {
		goto cO
	}
	r8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)))))
	if r8&aW != 0 {
		goto h
	}
	hb = 1
	hc = g4 + hb
	r9 = 0
	sa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dj+int32(uint32(hc)>>3)&32764-256)))))
	if int32(uint32(sa)>>(uint(hc)%32))&hb == r9 {
		goto h
	}
	sb = 0
	sc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)))))
	sd = int32(int64(sc) | int64(aW))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ak))), uint32(sd))
	k = *(*int32)(unsafe.Add(a, uint32(aV)+40))
	hd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	se = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hd == se {
		goto cP
	}
	he = hd
cQ:
	sh = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(sh+he<<2))) = j | 7
	si = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = si + 1
h:
	sk = 1
	*(*uint8)(unsafe.Add(a, uint32(aV)+27)) = uint8(sk)
aC:
	goto f
cs:
	aT = c + 4
	aU = l1 & -8
	gU = aU & -1048576
	rG = *(*int32)(unsafe.Add(a, uint32(gU)+32))
	gV = *(*int32)(unsafe.Add(a, uint32(rG)+12))
	if gV == 1 {
		goto aD
	}
	gW = int32(uint32(aU) >> 3)
	dg = int32(1) << (uint(gW) % 32)
	gX = gU - -64
	cL = gX + int32(uint32(aU)>>6)&16380 - 256
	rH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cL)))))
	if dg&rH != 0 {
		goto aD
	}
	if int32(1)<<(uint(gV)%32)&12 != 0 {
		goto cR
	}
	rK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cL)))))
	if rK&dg != 0 {
		goto p
	}
	gY = 1
	gZ = gW&131071 + gY
	rL = 0
	rM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gX+int32(uint32(gZ)>>3)&32764-256)))))
	if int32(uint32(rM)>>(uint(gZ)%32))&gY == rL {
		goto p
	}
	rN = 0
	rO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cL)))))
	rP = int32(int64(rO) | int64(dg))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cL))), uint32(rP))
	i = *(*int32)(unsafe.Add(a, uint32(aT)+40))
	g0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g0 == rQ {
		goto cS
	}
	g1 = g0
cT:
	rT = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(rT+g1<<2))) = aU | 4
	rU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = rU + 1
p:
	rW = 1
	*(*uint8)(unsafe.Add(a, uint32(aT)+27)) = uint8(rW)
aD:
	goto f
ct:
	aQ = c + 4
	aR = l1 & -8
	gG = aR & -1048576
	rj = *(*int32)(unsafe.Add(a, uint32(gG)+32))
	gH = *(*int32)(unsafe.Add(a, uint32(rj)+12))
	if gH == 1 {
		goto aE
	}
	gI = int32(uint32(aR) >> 3)
	aS = int32(1) << (uint(gI) % 32)
	dd = gG - -64
	aj = dd + int32(uint32(aR)>>6)&16380 - 256
	rk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)))))
	if aS&rk != 0 {
		goto aE
	}
	gJ = gI & 131071
	if int32(1)<<(uint(gH)%32)&12 != 0 {
		goto cU
	}
	rt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)))))
	if rt&aS != 0 {
		goto q
	}
	gQ = 1
	gR = gJ + gQ
	ru = 0
	rv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dd+int32(uint32(gR)>>3)&32764-256)))))
	if int32(uint32(rv)>>(uint(gR)%32))&gQ == ru {
		goto q
	}
	rw = 0
	rx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)))))
	ry = int32(int64(rx) | int64(aS))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aj))), uint32(ry))
	h = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	gS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gS == rz {
		goto cV
	}
	gT = gS
cW:
	rC = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(rC+gT<<2))) = aR | 5
	rD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = rD + 1
q:
	rF = 1
	*(*uint8)(unsafe.Add(a, uint32(aQ)+27)) = uint8(rF)
aE:
	goto f
cw:
	aO = c + 4
	aP = l1 & -8
	gy = aP & -1048576
	q2 = *(*int32)(unsafe.Add(a, uint32(gy)+32))
	gz = *(*int32)(unsafe.Add(a, uint32(q2)+12))
	if gz == 1 {
		goto aF
	}
	gA = int32(uint32(aP) >> 3)
	db = int32(1) << (uint(gA) % 32)
	gB = gy - -64
	cK = gB + int32(uint32(aP)>>6)&16380 - 256
	q3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cK)))))
	if db&q3 != 0 {
		goto aF
	}
	if int32(1)<<(uint(gz)%32)&12 != 0 {
		goto cX
	}
	q6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cK)))))
	if q6&db != 0 {
		goto r
	}
	gC = 1
	gD = gA&131071 + gC
	q7 = 0
	q8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gB+int32(uint32(gD)>>3)&32764-256)))))
	if int32(uint32(q8)>>(uint(gD)%32))&gC == q7 {
		goto r
	}
	q9 = 0
	ra = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cK)))))
	rb = int32(int64(ra) | int64(db))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cK))), uint32(rb))
	g = *(*int32)(unsafe.Add(a, uint32(aO)+40))
	gE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gE == rc {
		goto cY
	}
	gF = gE
cZ:
	rf = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(rf+gF<<2))) = aP | 7
	rg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = rg + 1
r:
	ri = 1
	*(*uint8)(unsafe.Add(a, uint32(aO)+27)) = uint8(ri)
aF:
	goto f
cq:
	aM = c + 4
	aN = l1 & -8
	c8 = aN & -1048576
	qK = *(*int32)(unsafe.Add(a, uint32(c8)))
	if qK != 0 {
		goto ag
	}
	qL = *(*int32)(unsafe.Add(a, uint32(c8)+32))
	gr = *(*int32)(unsafe.Add(a, uint32(qL)+12))
	if gr == 1 {
		goto ag
	}
	gs = int32(uint32(aN) >> 3)
	c9 = int32(1) << (uint(gs) % 32)
	gt = c8 - -64
	cJ = gt + int32(uint32(aN)>>6)&16380 - 256
	qM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cJ)))))
	if c9&qM != 0 {
		goto ag
	}
	if int32(1)<<(uint(gr)%32)&12 != 0 {
		goto c0
	}
	qP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cJ)))))
	if qP&c9 != 0 {
		goto s
	}
	gu = 1
	gv = gs&131071 + gu
	qQ = 0
	qR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gt+int32(uint32(gv)>>3)&32764-256)))))
	if int32(uint32(qR)>>(uint(gv)%32))&gu == qQ {
		goto s
	}
	qS = 0
	qT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cJ)))))
	qU = int32(int64(qT) | int64(c9))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cJ))), uint32(qU))
	f = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	gw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gw == qV {
		goto c1
	}
	gx = gw
c2:
	qY = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(qY+gx<<2))) = aN
	qZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = qZ + 1
s:
	q1 = 1
	*(*uint8)(unsafe.Add(a, uint32(aM)+27)) = uint8(q1)
ag:
	goto f
cx:
	aJ = c + 4
	aK = l1 & -8
	gc = aK & -1048576
	qn = *(*int32)(unsafe.Add(a, uint32(gc)+32))
	gd = *(*int32)(unsafe.Add(a, uint32(qn)+12))
	if gd == 1 {
		goto aG
	}
	ge = int32(uint32(aK) >> 3)
	aL = int32(1) << (uint(ge) % 32)
	c5 = gc - -64
	ai = c5 + int32(uint32(aK)>>6)&16380 - 256
	qo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	if aL&qo != 0 {
		goto aG
	}
	gf = ge & 131071
	if int32(1)<<(uint(gd)%32)&12 != 0 {
		goto c3
	}
	qx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	if qx&aL != 0 {
		goto t
	}
	gm = 1
	gn = gf + gm
	qy = 0
	qz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c5+int32(uint32(gn)>>3)&32764-256)))))
	if int32(uint32(qz)>>(uint(gn)%32))&gm == qy {
		goto t
	}
	qA = 0
	qB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	qC = int32(int64(qB) | int64(aL))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ai))), uint32(qC))
	e = *(*int32)(unsafe.Add(a, uint32(aJ)+40))
	gp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gp == qD {
		goto c4
	}
	gq = gp
c5:
	qG = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(qG+gq<<2))) = aK | 7
	qH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = qH + 1
t:
	qJ = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ)+27)) = uint8(qJ)
aG:
	goto f
cv:
	aH = c + 4
	aI = l1 & -8
	f4 = aI & -1048576
	p6 = *(*int32)(unsafe.Add(a, uint32(f4)+32))
	f5 = *(*int32)(unsafe.Add(a, uint32(p6)+12))
	if f5 == 1 {
		goto aH
	}
	f6 = int32(uint32(aI) >> 3)
	c3 = int32(1) << (uint(f6) % 32)
	f7 = f4 - -64
	cI = f7 + int32(uint32(aI)>>6)&16380 - 256
	p7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cI)))))
	if c3&p7 != 0 {
		goto aH
	}
	if int32(1)<<(uint(f5)%32)&12 != 0 {
		goto c6
	}
	qa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cI)))))
	if qa&c3 != 0 {
		goto u
	}
	f8 = 1
	f9 = f6&131071 + f8
	qb = 0
	qc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f7+int32(uint32(f9)>>3)&32764-256)))))
	if int32(uint32(qc)>>(uint(f9)%32))&f8 == qb {
		goto u
	}
	qd = 0
	qe = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cI)))))
	qf = int32(int64(qe) | int64(c3))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cI))), uint32(qf))
	d = *(*int32)(unsafe.Add(a, uint32(aH)+40))
	ga = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ga == qg {
		goto c7
	}
	gb = ga
c8:
	qj = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(qj+gb<<2))) = aI | 7
	qk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = qk + 1
u:
	qm = 1
	*(*uint8)(unsafe.Add(a, uint32(aH)+27)) = uint8(qm)
aH:
	goto f
co:
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-4096)+4)))
	p5 = *(*int32)(unsafe.Add(a, uint32(p4<<2)+uint32(_consts[9])))
	f3 = p5
	goto cp
c6:
	c4 = *(*int32)(unsafe.Add(a, uint32(aH)+32))
	p8 = *(*int32)(unsafe.Add(a, uint32(c4)+104))
	*(*int32)(unsafe.Add(a, uint32(c4)+104)) = 0
	p9 = *(*int32)(unsafe.Add(a, uint32(aH)+32))
	m.StepsLeft = b - 1
	Fn3527(m, p9, aI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c4)+104)) = p8
	goto u
c9:
	ql = 1
	*(*uint8)(unsafe.Add(a, uint32(aH)+28)) = uint8(ql)
	goto u
c7:
	m.StepsLeft = b - 1
	qh = Fn3617(m, d)
	a = m.M
	b = m.StepsLeft
	if qh == 0 {
		goto c9
	}
	qi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gb = qi
	goto c8
c3:
	c6 = *(*int32)(unsafe.Add(a, uint32(aJ)+32))
	qp = *(*int32)(unsafe.Add(a, uint32(c6)+104))
	qq = 0
	*(*int32)(unsafe.Add(a, uint32(c6)+104)) = qq
	gg = *(*int32)(unsafe.Add(a, uint32(aJ)+32))
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(gg)+69)))
	qs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	if qs&aL != 0 {
		goto aI
	}
	if qr != 2 {
		goto da
	}
	c7 = ai
	gl = aL
db:
	qu = 0
	qv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c7)))))
	qw = qv | gl
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c7))), uint32(qw))
	m.StepsLeft = b - 1
	Fn3540(m, gg, aK)
	a = m.M
	b = m.StepsLeft
aI:
	*(*int32)(unsafe.Add(a, uint32(c6)+104)) = qp
	goto t
da:
	gh = 1
	gi = gf + gh
	gj = c5 + int32(uint32(gi)>>3)&32764 - 256
	qt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gj)))))
	gk = gh << (uint(gi) % 32)
	if qt&gk != 0 {
		goto aI
	}
	c7 = gj
	gl = gk
	goto db
dc:
	qI = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ)+28)) = uint8(qI)
	goto t
c4:
	m.StepsLeft = b - 1
	qE = Fn3617(m, e)
	a = m.M
	b = m.StepsLeft
	if qE == 0 {
		goto dc
	}
	qF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gq = qF
	goto c5
c0:
	da = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	qN = *(*int32)(unsafe.Add(a, uint32(da)+104))
	*(*int32)(unsafe.Add(a, uint32(da)+104)) = 0
	qO = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	m.StepsLeft = b - 1
	Fn3530(m, qO, aN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(da)+104)) = qN
	goto s
dd:
	q0 = 1
	*(*uint8)(unsafe.Add(a, uint32(aM)+28)) = uint8(q0)
	goto s
c1:
	m.StepsLeft = b - 1
	qW = Fn3617(m, f)
	a = m.M
	b = m.StepsLeft
	if qW == 0 {
		goto dd
	}
	qX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gx = qX
	goto c2
cX:
	dc = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	q4 = *(*int32)(unsafe.Add(a, uint32(dc)+104))
	*(*int32)(unsafe.Add(a, uint32(dc)+104)) = 0
	q5 = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	m.StepsLeft = b - 1
	Fn3531(m, q5, aP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dc)+104)) = q4
	goto r
de:
	rh = 1
	*(*uint8)(unsafe.Add(a, uint32(aO)+28)) = uint8(rh)
	goto r
cY:
	m.StepsLeft = b - 1
	rd = Fn3617(m, g)
	a = m.M
	b = m.StepsLeft
	if rd == 0 {
		goto de
	}
	re = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gF = re
	goto cZ
cU:
	de = *(*int32)(unsafe.Add(a, uint32(aQ)+32))
	rl = *(*int32)(unsafe.Add(a, uint32(de)+104))
	rm = 0
	*(*int32)(unsafe.Add(a, uint32(de)+104)) = rm
	gK = *(*int32)(unsafe.Add(a, uint32(aQ)+32))
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+69)))
	ro = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)))))
	if ro&aS != 0 {
		goto aJ
	}
	if rn != 2 {
		goto df
	}
	df = aj
	gP = aS
dg:
	rq = 0
	rr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(df)))))
	rs = rr | gP
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(df))), uint32(rs))
	m.StepsLeft = b - 1
	Fn3543(m, gK, aR)
	a = m.M
	b = m.StepsLeft
aJ:
	*(*int32)(unsafe.Add(a, uint32(de)+104)) = rl
	goto q
df:
	gL = 1
	gM = gJ + gL
	gN = dd + int32(uint32(gM)>>3)&32764 - 256
	rp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gN)))))
	gO = gL << (uint(gM) % 32)
	if rp&gO != 0 {
		goto aJ
	}
	df = gN
	gP = gO
	goto dg
dh:
	rE = 1
	*(*uint8)(unsafe.Add(a, uint32(aQ)+28)) = uint8(rE)
	goto q
cV:
	m.StepsLeft = b - 1
	rA = Fn3617(m, h)
	a = m.M
	b = m.StepsLeft
	if rA == 0 {
		goto dh
	}
	rB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gT = rB
	goto cW
cR:
	dh = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	rI = *(*int32)(unsafe.Add(a, uint32(dh)+104))
	*(*int32)(unsafe.Add(a, uint32(dh)+104)) = 0
	rJ = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	m.StepsLeft = b - 1
	Fn3534(m, rJ, aU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dh)+104)) = rI
	goto p
di:
	rV = 1
	*(*uint8)(unsafe.Add(a, uint32(aT)+28)) = uint8(rV)
	goto p
cS:
	m.StepsLeft = b - 1
	rR = Fn3617(m, i)
	a = m.M
	b = m.StepsLeft
	if rR == 0 {
		goto di
	}
	rS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g1 = rS
	goto cT
cO:
	cM = *(*int32)(unsafe.Add(a, uint32(aV)+32))
	g5 = *(*int32)(unsafe.Add(a, uint32(cM)+104))
	rZ = 0
	*(*int32)(unsafe.Add(a, uint32(cM)+104)) = rZ
	al = *(*int32)(unsafe.Add(a, uint32(aV)+32))
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+69)))
	r1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)))))
	if r1&aW != 0 {
		goto ah
	}
	if r0 != 2 {
		goto dj
	}
	dk = ak
	ha = aW
dk:
	r3 = 0
	r4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dk)))))
	r5 = r4 | ha
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dk))), uint32(r5))
	if j != 0 {
		goto dl
	}
dm:
	m.StepsLeft = b - 1
	Fn5552(m, j, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cM)+104)) = g5
	goto h
ah:
	*(*int32)(unsafe.Add(a, uint32(cM)+104)) = g5
	goto h
dj:
	g6 = 1
	g7 = g4 + g6
	g8 = dj + int32(uint32(g7)>>3)&32764 - 256
	r2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g8)))))
	g9 = g6 << (uint(g7) % 32)
	if r2&g9 != 0 {
		goto ah
	}
	dk = g8
	ha = g9
	goto dk
dn:
	r7 = *(*int32)(unsafe.Add(a, uint32(di)+32))
	*(*int32)(unsafe.Add(a, uint32(al)+104)) = r7
	m.StepsLeft = b - 1
	Fn5552(m, j, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+104)) = 0
	goto ah
dl:
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+24)))
	if r6 == 0 {
		goto dn
	}
	goto dm
do:
	sj = 1
	*(*uint8)(unsafe.Add(a, uint32(aV)+28)) = uint8(sj)
	goto h
cP:
	m.StepsLeft = b - 1
	sf = Fn3617(m, k)
	a = m.M
	b = m.StepsLeft
	if sf == 0 {
		goto do
	}
	sg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	he = sg
	goto cQ
cL:
	dn = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	so = *(*int32)(unsafe.Add(a, uint32(dn)+104))
	*(*int32)(unsafe.Add(a, uint32(dn)+104)) = 0
	sp = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	m.StepsLeft = b - 1
	Fn3536(m, sp, aY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dn)+104)) = so
	goto o
dp:
	sB = 1
	*(*uint8)(unsafe.Add(a, uint32(aX)+28)) = uint8(sB)
	goto o
cM:
	m.StepsLeft = b - 1
	sx = Fn3617(m, l)
	a = m.M
	b = m.StepsLeft
	if sx == 0 {
		goto dp
	}
	sy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hl = sy
	goto cN
cI:
	dp = *(*int32)(unsafe.Add(a, uint32(aZ)+32))
	sF = *(*int32)(unsafe.Add(a, uint32(dp)+104))
	sG = 0
	*(*int32)(unsafe.Add(a, uint32(dp)+104)) = sG
	hq = *(*int32)(unsafe.Add(a, uint32(aZ)+32))
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+69)))
	sI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)))))
	if sI&a1 != 0 {
		goto aK
	}
	if sH != 2 {
		goto dq
	}
	dq = am
	hv = a1
dr:
	sK = 0
	sL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dq)))))
	sM = sL | hv
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dq))), uint32(sM))
	m.StepsLeft = b - 1
	Fn3548(m, hq, a0)
	a = m.M
	b = m.StepsLeft
aK:
	*(*int32)(unsafe.Add(a, uint32(dp)+104)) = sF
	goto n
dq:
	hr = 1
	hs = hp + hr
	ht = do + int32(uint32(hs)>>3)&32764 - 256
	sJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ht)))))
	hu = hr << (uint(hs) % 32)
	if sJ&hu != 0 {
		goto aK
	}
	dq = ht
	hv = hu
	goto dr
ds:
	sY = 1
	*(*uint8)(unsafe.Add(a, uint32(aZ)+28)) = uint8(sY)
	goto n
cJ:
	m.StepsLeft = b - 1
	sU = Fn3617(m, n)
	a = m.M
	b = m.StepsLeft
	if sU == 0 {
		goto ds
	}
	sV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hz = sV
	goto cK
cF:
	ds = *(*int32)(unsafe.Add(a, uint32(a2)+32))
	s2 = *(*int32)(unsafe.Add(a, uint32(ds)+104))
	s3 = 0
	*(*int32)(unsafe.Add(a, uint32(ds)+104)) = s3
	dt = *(*int32)(unsafe.Add(a, uint32(a2)+32))
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+69)))
	s5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	if s5&a3 != 0 {
		goto ai
	}
	if s4 != 2 {
		goto dt
	}
	du = ao
	hI = a3
du:
	s7 = 0
	s8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(du)))))
	s9 = s8 | hI
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(du))), uint32(s9))
	ta = *(*int32)(unsafe.Add(a, uint32(an)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(ta)+72))
	if hJ != 0 {
		goto dv
	}
dw:
	hK = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(hK) < 2 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn3530(m, dt, hK)
	a = m.M
	b = m.StepsLeft
ai:
	*(*int32)(unsafe.Add(a, uint32(ds)+104)) = s2
	goto m
dt:
	hE = 1
	hF = hD + hE
	hG = dr + int32(uint32(hF)>>3)&32764 - 256
	s6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hG)))))
	hH = hE << (uint(hF) % 32)
	if s6&hH != 0 {
		goto ai
	}
	du = hG
	hI = hH
	goto du
dv:
	m.StepsLeft = b - 1
	Fn3530(m, dt, hJ)
	a = m.M
	b = m.StepsLeft
	goto dw
dx:
	tm = 1
	*(*uint8)(unsafe.Add(a, uint32(a2)+28)) = uint8(tm)
	goto m
cG:
	m.StepsLeft = b - 1
	ti = Fn3617(m, o)
	a = m.M
	b = m.StepsLeft
	if ti == 0 {
		goto dx
	}
	tj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hO = tj
	goto cH
cB:
	hS = hR + 32
	goto cC
cD:
	hY = hX
	goto cE
d:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jN = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if base.B2i32(jN == 0)|jO&1 != 0 {
		ec = jO
		ed = d6 + 4
		goto aL
	}
	d7 = d6
	d8 = jN
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(wQ+d8<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = d8 - 1
	jP = d9 & -1048576
	wR = *(*int32)(unsafe.Add(a, uint32(jP)))
	if wR == 0 {
		goto dz
	}
	wS = *(*int32)(unsafe.Add(a, uint32(d9&-8-8)))
	jQ = wS & -4
dA:
	wT = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = wT
	jR = 4
	m.StepsLeft = b - 1
	Fn3799(m, c+jR, d9)
	a = m.M
	b = m.StepsLeft
	ea = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jS = ea + jR
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	jT = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	if jT == 0 {
		ec = eb
		ed = jS
		goto aL
	}
	if eb&1 == 0 {
		d7 = ea
		d8 = jT
		goto dy
	}
	ec = eb
	ed = jS
aL:
	if ec&1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	jU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jV = 3
	wU = *(*int32)(unsafe.Add(a, uint32(jU)+4092))
	if uint32(wU-2) < uint32(jV) {
		goto dB
	}
	jW = 1
dC:
	wV = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(jU)+4024)), base.Ui32(jW)))
	goto e
ci:
	bp = c + 4
	au = l1 & -8
	jy = au & -1048576
	ws = *(*int32)(unsafe.Add(a, uint32(jy)+32))
	jz = *(*int32)(unsafe.Add(a, uint32(ws)+12))
	if jz == 1 {
		goto aM
	}
	jA = int32(uint32(au) >> 3)
	bq = int32(1) << (uint(jA) % 32)
	d2 = jy - -64
	av = d2 + int32(uint32(au)>>6)&16380 - 256
	wt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av)))))
	if bq&wt != 0 {
		goto aM
	}
	jB = jA & 131071
	if int32(1)<<(uint(jz)%32)&12 != 0 {
		goto dD
	}
	wD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av)))))
	if wD&bq != 0 {
		goto v
	}
	jJ = 1
	jK = jB + jJ
	wE = 0
	wF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d2+int32(uint32(jK)>>3)&32764-256)))))
	if int32(uint32(wF)>>(uint(jK)%32))&jJ == wE {
		goto v
	}
	wG = 0
	wH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av)))))
	wI = int32(int64(wH) | int64(bq))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(av))), uint32(wI))
	z = *(*int32)(unsafe.Add(a, uint32(bp)+40))
	jL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	wJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if jL == wJ {
		goto dE
	}
	jM = jL
dF:
	wM = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(wM+jM<<2))) = au | 7
	wN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = wN + 1
v:
	wP = 1
	*(*uint8)(unsafe.Add(a, uint32(bp)+27)) = uint8(wP)
aM:
	goto d
cn:
	bm = c + 4
	bn = l1 & -8
	jk = bn & -1048576
	v5 = *(*int32)(unsafe.Add(a, uint32(jk)+32))
	jl = *(*int32)(unsafe.Add(a, uint32(v5)+12))
	if jl == 1 {
		goto aN
	}
	jm = int32(uint32(bn) >> 3)
	bo = int32(1) << (uint(jm) % 32)
	dZ = jk - -64
	at = dZ + int32(uint32(bn)>>6)&16380 - 256
	v6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at)))))
	if bo&v6 != 0 {
		goto aN
	}
	jn = jm & 131071
	if int32(1)<<(uint(jl)%32)&12 != 0 {
		goto dG
	}
	wf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at)))))
	if wf&bo != 0 {
		goto w
	}
	ju = 1
	jv = jn + ju
	wg = 0
	wh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dZ+int32(uint32(jv)>>3)&32764-256)))))
	if int32(uint32(wh)>>(uint(jv)%32))&ju == wg {
		goto w
	}
	wi = 0
	wj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at)))))
	wk = int32(int64(wj) | int64(bo))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(at))), uint32(wk))
	y = *(*int32)(unsafe.Add(a, uint32(bm)+40))
	jw = *(*int32)(unsafe.Add(a, uint32(y)+4))
	wl = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if jw == wl {
		goto dH
	}
	jx = jw
dI:
	wo = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(wo+jx<<2))) = bn | 7
	wp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = wp + 1
w:
	wr = 1
	*(*uint8)(unsafe.Add(a, uint32(bm)+27)) = uint8(wr)
aN:
	goto d
cf:
	bk = c + 4
	bl = l1 & -8
	dW = bl & -1048576
	vN = *(*int32)(unsafe.Add(a, uint32(dW)))
	if vN != 0 {
		goto aj
	}
	vO = *(*int32)(unsafe.Add(a, uint32(dW)+32))
	jd = *(*int32)(unsafe.Add(a, uint32(vO)+12))
	if jd == 1 {
		goto aj
	}
	je = int32(uint32(bl) >> 3)
	dX = int32(1) << (uint(je) % 32)
	jf = dW - -64
	cT = jf + int32(uint32(bl)>>6)&16380 - 256
	vP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cT)))))
	if dX&vP != 0 {
		goto aj
	}
	if int32(1)<<(uint(jd)%32)&12 != 0 {
		goto dJ
	}
	vS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cT)))))
	if vS&dX != 0 {
		goto x
	}
	jg = 1
	jh = je&131071 + jg
	vT = 0
	vU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jf+int32(uint32(jh)>>3)&32764-256)))))
	if int32(uint32(vU)>>(uint(jh)%32))&jg == vT {
		goto x
	}
	vV = 0
	vW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cT)))))
	vX = int32(int64(vW) | int64(dX))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cT))), uint32(vX))
	x = *(*int32)(unsafe.Add(a, uint32(bk)+40))
	ji = *(*int32)(unsafe.Add(a, uint32(x)+4))
	vY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ji == vY {
		goto dK
	}
	jj = ji
dL:
	v1 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(v1+jj<<2))) = bl | 3
	v2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v2 + 1
x:
	v4 = 1
	*(*uint8)(unsafe.Add(a, uint32(bk)+27)) = uint8(v4)
aj:
	goto d
cm:
	bi = c + 4
	v = l1 & -8
	dT = v & -1048576
	vp = *(*int32)(unsafe.Add(a, uint32(dT)+32))
	i0 = *(*int32)(unsafe.Add(a, uint32(vp)+12))
	if i0 == 1 {
		goto aO
	}
	i1 = int32(uint32(v) >> 3)
	bj = int32(1) << (uint(i1) % 32)
	dU = dT - -64
	ar = dU + int32(uint32(v)>>6)&16380 - 256
	vq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)))))
	if bj&vq != 0 {
		goto aO
	}
	i2 = i1 & 131071
	if int32(1)<<(uint(i0)%32)&12 != 0 {
		goto dM
	}
	vA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)))))
	if vA&bj != 0 {
		goto i
	}
	i9 = 1
	ja = i2 + i9
	vB = 0
	vC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dU+int32(uint32(ja)>>3)&32764-256)))))
	if int32(uint32(vC)>>(uint(ja)%32))&i9 == vB {
		goto i
	}
	vD = 0
	vE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)))))
	vF = int32(int64(vE) | int64(bj))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ar))), uint32(vF))
	w = *(*int32)(unsafe.Add(a, uint32(bi)+40))
	jb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	vG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if jb == vG {
		goto dN
	}
	jc = jb
dO:
	vJ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(vJ+jc<<2))) = v | 7
	vK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = vK + 1
i:
	vM = 1
	*(*uint8)(unsafe.Add(a, uint32(bi)+27)) = uint8(vM)
aO:
	goto d
cg:
	bg = c + 4
	bh = l1 & -8
	iS = bh & -1048576
	u8 = *(*int32)(unsafe.Add(a, uint32(iS)+32))
	iT = *(*int32)(unsafe.Add(a, uint32(u8)+12))
	if iT == 1 {
		goto aP
	}
	iU = int32(uint32(bh) >> 3)
	dR = int32(1) << (uint(iU) % 32)
	iV = iS - -64
	cR = iV + int32(uint32(bh)>>6)&16380 - 256
	u9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cR)))))
	if dR&u9 != 0 {
		goto aP
	}
	if int32(1)<<(uint(iT)%32)&12 != 0 {
		goto dP
	}
	vc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cR)))))
	if vc&dR != 0 {
		goto y
	}
	iW = 1
	iX = iU&131071 + iW
	vd = 0
	ve = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iV+int32(uint32(iX)>>3)&32764-256)))))
	if int32(uint32(ve)>>(uint(iX)%32))&iW == vd {
		goto y
	}
	vf = 0
	vg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cR)))))
	vh = int32(int64(vg) | int64(dR))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cR))), uint32(vh))
	u = *(*int32)(unsafe.Add(a, uint32(bg)+40))
	iY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	vi = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if iY == vi {
		goto dQ
	}
	iZ = iY
dR:
	vl = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(vl+iZ<<2))) = bh | 4
	vm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = vm + 1
y:
	vo = 1
	*(*uint8)(unsafe.Add(a, uint32(bg)+27)) = uint8(vo)
aP:
	goto d
ch:
	bd = c + 4
	be = l1 & -8
	iE = be & -1048576
	uL = *(*int32)(unsafe.Add(a, uint32(iE)+32))
	iF = *(*int32)(unsafe.Add(a, uint32(uL)+12))
	if iF == 1 {
		goto aQ
	}
	iG = int32(uint32(be) >> 3)
	bf = int32(1) << (uint(iG) % 32)
	dO = iE - -64
	aq = dO + int32(uint32(be)>>6)&16380 - 256
	uM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)))))
	if bf&uM != 0 {
		goto aQ
	}
	iH = iG & 131071
	if int32(1)<<(uint(iF)%32)&12 != 0 {
		goto dS
	}
	uV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)))))
	if uV&bf != 0 {
		goto z
	}
	iO = 1
	iP = iH + iO
	uW = 0
	uX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dO+int32(uint32(iP)>>3)&32764-256)))))
	if int32(uint32(uX)>>(uint(iP)%32))&iO == uW {
		goto z
	}
	uY = 0
	uZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)))))
	u0 = int32(int64(uZ) | int64(bf))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aq))), uint32(u0))
	t = *(*int32)(unsafe.Add(a, uint32(bd)+40))
	iQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if iQ == u1 {
		goto dT
	}
	iR = iQ
dU:
	u4 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(u4+iR<<2))) = be | 5
	u5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = u5 + 1
z:
	u7 = 1
	*(*uint8)(unsafe.Add(a, uint32(bd)+27)) = uint8(u7)
aQ:
	goto d
ck:
	bb = c + 4
	bc = l1 & -8
	iw = bc & -1048576
	uu = *(*int32)(unsafe.Add(a, uint32(iw)+32))
	ix = *(*int32)(unsafe.Add(a, uint32(uu)+12))
	if ix == 1 {
		goto aR
	}
	iy = int32(uint32(bc) >> 3)
	dM = int32(1) << (uint(iy) % 32)
	iz = iw - -64
	cQ = iz + int32(uint32(bc)>>6)&16380 - 256
	uv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cQ)))))
	if dM&uv != 0 {
		goto aR
	}
	if int32(1)<<(uint(ix)%32)&12 != 0 {
		goto dV
	}
	uy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cQ)))))
	if uy&dM != 0 {
		goto A
	}
	iA = 1
	iB = iy&131071 + iA
	uz = 0
	uA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iz+int32(uint32(iB)>>3)&32764-256)))))
	if int32(uint32(uA)>>(uint(iB)%32))&iA == uz {
		goto A
	}
	uB = 0
	uC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cQ)))))
	uD = int32(int64(uC) | int64(dM))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cQ))), uint32(uD))
	s = *(*int32)(unsafe.Add(a, uint32(bb)+40))
	iC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	uE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if iC == uE {
		goto dW
	}
	iD = iC
dX:
	uH = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(uH+iD<<2))) = bc | 7
	uI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = uI + 1
A:
	uK = 1
	*(*uint8)(unsafe.Add(a, uint32(bb)+27)) = uint8(uK)
aR:
	goto d
ce:
	a9 = c + 4
	ba = l1 & -8
	dJ = ba & -1048576
	uc = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if uc != 0 {
		goto ak
	}
	ud = *(*int32)(unsafe.Add(a, uint32(dJ)+32))
	ip = *(*int32)(unsafe.Add(a, uint32(ud)+12))
	if ip == 1 {
		goto ak
	}
	iq = int32(uint32(ba) >> 3)
	dK = int32(1) << (uint(iq) % 32)
	ir = dJ - -64
	cP = ir + int32(uint32(ba)>>6)&16380 - 256
	ue = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cP)))))
	if dK&ue != 0 {
		goto ak
	}
	if int32(1)<<(uint(ip)%32)&12 != 0 {
		goto dY
	}
	uh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cP)))))
	if uh&dK != 0 {
		goto B
	}
	is = 1
	it = iq&131071 + is
	ui = 0
	uj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ir+int32(uint32(it)>>3)&32764-256)))))
	if int32(uint32(uj)>>(uint(it)%32))&is == ui {
		goto B
	}
	uk = 0
	ul = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cP)))))
	um = int32(int64(ul) | int64(dK))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cP))), uint32(um))
	r = *(*int32)(unsafe.Add(a, uint32(a9)+40))
	iu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	un = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if iu == un {
		goto dZ
	}
	iv = iu
d0:
	uq = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(uq+iv<<2))) = ba
	ur = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ur + 1
B:
	ut = 1
	*(*uint8)(unsafe.Add(a, uint32(a9)+27)) = uint8(ut)
ak:
	goto d
cl:
	a6 = c + 4
	a7 = l1 & -8
	ia = a7 & -1048576
	tP = *(*int32)(unsafe.Add(a, uint32(ia)+32))
	ib = *(*int32)(unsafe.Add(a, uint32(tP)+12))
	if ib == 1 {
		goto aS
	}
	ic = int32(uint32(a7) >> 3)
	a8 = int32(1) << (uint(ic) % 32)
	dG = ia - -64
	ap = dG + int32(uint32(a7)>>6)&16380 - 256
	tQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	if a8&tQ != 0 {
		goto aS
	}
	id = ic & 131071
	if int32(1)<<(uint(ib)%32)&12 != 0 {
		goto d1
	}
	tZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	if tZ&a8 != 0 {
		goto C
	}
	il = 1
	im = id + il
	t0 = 0
	t1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dG+int32(uint32(im)>>3)&32764-256)))))
	if int32(uint32(t1)>>(uint(im)%32))&il == t0 {
		goto C
	}
	t2 = 0
	t3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	t4 = int32(int64(t3) | int64(a8))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ap))), uint32(t4))
	q = *(*int32)(unsafe.Add(a, uint32(a6)+40))
	in = *(*int32)(unsafe.Add(a, uint32(q)+4))
	t5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if in == t5 {
		goto d2
	}
	io = in
d3:
	t8 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(t8+io<<2))) = a7 | 7
	t9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = t9 + 1
C:
	ub = 1
	*(*uint8)(unsafe.Add(a, uint32(a6)+27)) = uint8(ub)
aS:
	goto d
cj:
	a4 = c + 4
	a5 = l1 & -8
	h2 = a5 & -1048576
	ty = *(*int32)(unsafe.Add(a, uint32(h2)+32))
	h3 = *(*int32)(unsafe.Add(a, uint32(ty)+12))
	if h3 == 1 {
		goto aT
	}
	h4 = int32(uint32(a5) >> 3)
	dE = int32(1) << (uint(h4) % 32)
	h5 = h2 - -64
	cO = h5 + int32(uint32(a5)>>6)&16380 - 256
	tz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cO)))))
	if dE&tz != 0 {
		goto aT
	}
	if int32(1)<<(uint(h3)%32)&12 != 0 {
		goto d4
	}
	tC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cO)))))
	if tC&dE != 0 {
		goto D
	}
	h6 = 1
	h7 = h4&131071 + h6
	tD = 0
	tE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h5+int32(uint32(h7)>>3)&32764-256)))))
	if int32(uint32(tE)>>(uint(h7)%32))&h6 == tD {
		goto D
	}
	tF = 0
	tG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cO)))))
	tH = int32(int64(tG) | int64(dE))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cO))), uint32(tH))
	p = *(*int32)(unsafe.Add(a, uint32(a4)+40))
	h8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	tI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if h8 == tI {
		goto d5
	}
	h9 = h8
d6:
	tL = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(tL+h9<<2))) = a5 | 7
	tM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = tM + 1
D:
	tO = 1
	*(*uint8)(unsafe.Add(a, uint32(a4)+27)) = uint8(tO)
aT:
	goto d
cc:
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-4096)+4)))
	tx = *(*int32)(unsafe.Add(a, uint32(tw<<2)+uint32(_consts[9])))
	h1 = tx
	goto cd
d4:
	dF = *(*int32)(unsafe.Add(a, uint32(a4)+32))
	tA = *(*int32)(unsafe.Add(a, uint32(dF)+104))
	*(*int32)(unsafe.Add(a, uint32(dF)+104)) = 0
	tB = *(*int32)(unsafe.Add(a, uint32(a4)+32))
	m.StepsLeft = b - 1
	Fn3527(m, tB, a5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dF)+104)) = tA
	goto D
d7:
	tN = 1
	*(*uint8)(unsafe.Add(a, uint32(a4)+28)) = uint8(tN)
	goto D
d5:
	m.StepsLeft = b - 1
	tJ = Fn3617(m, p)
	a = m.M
	b = m.StepsLeft
	if tJ == 0 {
		goto d7
	}
	tK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h9 = tK
	goto d6
d1:
	dH = *(*int32)(unsafe.Add(a, uint32(a6)+32))
	tR = *(*int32)(unsafe.Add(a, uint32(dH)+104))
	tS = 0
	*(*int32)(unsafe.Add(a, uint32(dH)+104)) = tS
	ie = *(*int32)(unsafe.Add(a, uint32(a6)+32))
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(ie)+69)))
	tU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	if tU&a8 != 0 {
		goto aU
	}
	if tT != 2 {
		goto d8
	}
	dI = ap
	ik = a8
d9:
	tW = 0
	tX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dI)))))
	tY = tX | ik
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dI))), uint32(tY))
	m.StepsLeft = b - 1
	Fn3540(m, ie, a7)
	a = m.M
	b = m.StepsLeft
aU:
	*(*int32)(unsafe.Add(a, uint32(dH)+104)) = tR
	goto C
d8:
	ig = 1
	ih = id + ig
	ii = dG + int32(uint32(ih)>>3)&32764 - 256
	tV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ii)))))
	ij = ig << (uint(ih) % 32)
	if tV&ij != 0 {
		goto aU
	}
	dI = ii
	ik = ij
	goto d9
ea:
	ua = 1
	*(*uint8)(unsafe.Add(a, uint32(a6)+28)) = uint8(ua)
	goto C
d2:
	m.StepsLeft = b - 1
	t6 = Fn3617(m, q)
	a = m.M
	b = m.StepsLeft
	if t6 == 0 {
		goto ea
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	io = t7
	goto d3
dY:
	dL = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	uf = *(*int32)(unsafe.Add(a, uint32(dL)+104))
	*(*int32)(unsafe.Add(a, uint32(dL)+104)) = 0
	ug = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	m.StepsLeft = b - 1
	Fn3530(m, ug, ba)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dL)+104)) = uf
	goto B
eb:
	us = 1
	*(*uint8)(unsafe.Add(a, uint32(a9)+28)) = uint8(us)
	goto B
dZ:
	m.StepsLeft = b - 1
	uo = Fn3617(m, r)
	a = m.M
	b = m.StepsLeft
	if uo == 0 {
		goto eb
	}
	up = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iv = up
	goto d0
dV:
	dN = *(*int32)(unsafe.Add(a, uint32(bb)+32))
	uw = *(*int32)(unsafe.Add(a, uint32(dN)+104))
	*(*int32)(unsafe.Add(a, uint32(dN)+104)) = 0
	ux = *(*int32)(unsafe.Add(a, uint32(bb)+32))
	m.StepsLeft = b - 1
	Fn3531(m, ux, bc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dN)+104)) = uw
	goto A
ec:
	uJ = 1
	*(*uint8)(unsafe.Add(a, uint32(bb)+28)) = uint8(uJ)
	goto A
dW:
	m.StepsLeft = b - 1
	uF = Fn3617(m, s)
	a = m.M
	b = m.StepsLeft
	if uF == 0 {
		goto ec
	}
	uG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iD = uG
	goto dX
dS:
	dP = *(*int32)(unsafe.Add(a, uint32(bd)+32))
	uN = *(*int32)(unsafe.Add(a, uint32(dP)+104))
	uO = 0
	*(*int32)(unsafe.Add(a, uint32(dP)+104)) = uO
	iI = *(*int32)(unsafe.Add(a, uint32(bd)+32))
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+69)))
	uQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)))))
	if uQ&bf != 0 {
		goto aV
	}
	if uP != 2 {
		goto ed
	}
	dQ = aq
	iN = bf
ee:
	uS = 0
	uT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dQ)))))
	uU = uT | iN
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dQ))), uint32(uU))
	m.StepsLeft = b - 1
	Fn3543(m, iI, be)
	a = m.M
	b = m.StepsLeft
aV:
	*(*int32)(unsafe.Add(a, uint32(dP)+104)) = uN
	goto z
ed:
	iJ = 1
	iK = iH + iJ
	iL = dO + int32(uint32(iK)>>3)&32764 - 256
	uR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iL)))))
	iM = iJ << (uint(iK) % 32)
	if uR&iM != 0 {
		goto aV
	}
	dQ = iL
	iN = iM
	goto ee
ef:
	u6 = 1
	*(*uint8)(unsafe.Add(a, uint32(bd)+28)) = uint8(u6)
	goto z
dT:
	m.StepsLeft = b - 1
	u2 = Fn3617(m, t)
	a = m.M
	b = m.StepsLeft
	if u2 == 0 {
		goto ef
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	iR = u3
	goto dU
dP:
	dS = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	va = *(*int32)(unsafe.Add(a, uint32(dS)+104))
	*(*int32)(unsafe.Add(a, uint32(dS)+104)) = 0
	vb = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	m.StepsLeft = b - 1
	Fn3534(m, vb, bh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dS)+104)) = va
	goto y
eg:
	vn = 1
	*(*uint8)(unsafe.Add(a, uint32(bg)+28)) = uint8(vn)
	goto y
dQ:
	m.StepsLeft = b - 1
	vj = Fn3617(m, u)
	a = m.M
	b = m.StepsLeft
	if vj == 0 {
		goto eg
	}
	vk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iZ = vk
	goto dR
dM:
	cS = *(*int32)(unsafe.Add(a, uint32(bi)+32))
	i3 = *(*int32)(unsafe.Add(a, uint32(cS)+104))
	vr = 0
	*(*int32)(unsafe.Add(a, uint32(cS)+104)) = vr
	as = *(*int32)(unsafe.Add(a, uint32(bi)+32))
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(as)+69)))
	vt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)))))
	if vt&bj != 0 {
		goto al
	}
	if vs != 2 {
		goto eh
	}
	dV = ar
	i8 = bj
ei:
	vv = 0
	vw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dV)))))
	vx = vw | i8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dV))), uint32(vx))
	if v != 0 {
		goto ej
	}
ek:
	m.StepsLeft = b - 1
	Fn5552(m, v, as)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cS)+104)) = i3
	goto i
al:
	*(*int32)(unsafe.Add(a, uint32(cS)+104)) = i3
	goto i
eh:
	i4 = 1
	i5 = i2 + i4
	i6 = dU + int32(uint32(i5)>>3)&32764 - 256
	vu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i6)))))
	i7 = i4 << (uint(i5) % 32)
	if vu&i7 != 0 {
		goto al
	}
	dV = i6
	i8 = i7
	goto ei
el:
	vz = *(*int32)(unsafe.Add(a, uint32(dT)+32))
	*(*int32)(unsafe.Add(a, uint32(as)+104)) = vz
	m.StepsLeft = b - 1
	Fn5552(m, v, as)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+104)) = 0
	goto al
ej:
	vy = int32(*(*uint8)(unsafe.Add(a, uint32(as)+24)))
	if vy == 0 {
		goto el
	}
	goto ek
em:
	vL = 1
	*(*uint8)(unsafe.Add(a, uint32(bi)+28)) = uint8(vL)
	goto i
dN:
	m.StepsLeft = b - 1
	vH = Fn3617(m, w)
	a = m.M
	b = m.StepsLeft
	if vH == 0 {
		goto em
	}
	vI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jc = vI
	goto dO
dJ:
	dY = *(*int32)(unsafe.Add(a, uint32(bk)+32))
	vQ = *(*int32)(unsafe.Add(a, uint32(dY)+104))
	*(*int32)(unsafe.Add(a, uint32(dY)+104)) = 0
	vR = *(*int32)(unsafe.Add(a, uint32(bk)+32))
	m.StepsLeft = b - 1
	Fn3536(m, vR, bl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dY)+104)) = vQ
	goto x
en:
	v3 = 1
	*(*uint8)(unsafe.Add(a, uint32(bk)+28)) = uint8(v3)
	goto x
dK:
	m.StepsLeft = b - 1
	vZ = Fn3617(m, x)
	a = m.M
	b = m.StepsLeft
	if vZ == 0 {
		goto en
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jj = v0
	goto dL
dG:
	d0 = *(*int32)(unsafe.Add(a, uint32(bm)+32))
	v7 = *(*int32)(unsafe.Add(a, uint32(d0)+104))
	v8 = 0
	*(*int32)(unsafe.Add(a, uint32(d0)+104)) = v8
	jo = *(*int32)(unsafe.Add(a, uint32(bm)+32))
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(jo)+69)))
	wa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at)))))
	if wa&bo != 0 {
		goto aW
	}
	if v9 != 2 {
		goto eo
	}
	d1 = at
	jt = bo
ep:
	wc = 0
	wd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d1)))))
	we = wd | jt
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d1))), uint32(we))
	m.StepsLeft = b - 1
	Fn3548(m, jo, bn)
	a = m.M
	b = m.StepsLeft
aW:
	*(*int32)(unsafe.Add(a, uint32(d0)+104)) = v7
	goto w
eo:
	jp = 1
	jq = jn + jp
	jr = dZ + int32(uint32(jq)>>3)&32764 - 256
	wb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jr)))))
	js = jp << (uint(jq) % 32)
	if wb&js != 0 {
		goto aW
	}
	d1 = jr
	jt = js
	goto ep
eq:
	wq = 1
	*(*uint8)(unsafe.Add(a, uint32(bm)+28)) = uint8(wq)
	goto w
dH:
	m.StepsLeft = b - 1
	wm = Fn3617(m, y)
	a = m.M
	b = m.StepsLeft
	if wm == 0 {
		goto eq
	}
	wn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jx = wn
	goto dI
dD:
	d3 = *(*int32)(unsafe.Add(a, uint32(bp)+32))
	wu = *(*int32)(unsafe.Add(a, uint32(d3)+104))
	wv = 0
	*(*int32)(unsafe.Add(a, uint32(d3)+104)) = wv
	d4 = *(*int32)(unsafe.Add(a, uint32(bp)+32))
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+69)))
	wx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av)))))
	if wx&bq != 0 {
		goto am
	}
	if ww != 2 {
		goto er
	}
	d5 = av
	jG = bq
es:
	wz = 0
	wA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d5)))))
	wB = wA | jG
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d5))), uint32(wB))
	wC = *(*int32)(unsafe.Add(a, uint32(au)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(wC)+72))
	if jH != 0 {
		goto et
	}
eu:
	jI = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if uint32(jI) < 2 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn3530(m, d4, jI)
	a = m.M
	b = m.StepsLeft
am:
	*(*int32)(unsafe.Add(a, uint32(d3)+104)) = wu
	goto v
er:
	jC = 1
	jD = jB + jC
	jE = d2 + int32(uint32(jD)>>3)&32764 - 256
	wy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jE)))))
	jF = jC << (uint(jD) % 32)
	if wy&jF != 0 {
		goto am
	}
	d5 = jE
	jG = jF
	goto es
et:
	m.StepsLeft = b - 1
	Fn3530(m, d4, jH)
	a = m.M
	b = m.StepsLeft
	goto eu
ev:
	wO = 1
	*(*uint8)(unsafe.Add(a, uint32(bp)+28)) = uint8(wO)
	goto v
dE:
	m.StepsLeft = b - 1
	wK = Fn3617(m, z)
	a = m.M
	b = m.StepsLeft
	if wK == 0 {
		goto ev
	}
	wL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jM = wL
	goto dF
dz:
	jQ = jP + 32
	goto dA
dB:
	jW = jV
	goto dC
c:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	lK = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if base.B2i32(lK == 0)|lL&1 != 0 {
		eN = lL
		eO = eH + 4
		goto aX
	}
	eI = eH
	eJ = lK
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(Ai+eJ<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = eJ - 1
	lM = eK & -1048576
	Aj = *(*int32)(unsafe.Add(a, uint32(lM)))
	if Aj == 0 {
		goto ex
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(eK&-8-8)))
	lN = Ak & -4
ey:
	Al = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Al
	lO = 4
	m.StepsLeft = b - 1
	Fn3799(m, c+lO, eK)
	a = m.M
	b = m.StepsLeft
	eL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	lP = eL + lO
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	lQ = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	if lQ == 0 {
		eN = eM
		eO = lP
		goto aX
	}
	if eM&1 == 0 {
		eI = eL
		eJ = lQ
		goto ew
	}
	eN = eM
	eO = lP
aX:
	if eN&1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = 0
	lR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lS = 3
	Am = *(*int32)(unsafe.Add(a, uint32(lR)+4092))
	if uint32(Am-2) < uint32(lS) {
		goto ez
	}
	lT = 1
eA:
	An = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(lR)+4024)), base.Ui32(lT)))
	goto e
b6:
	bM = c + 4
	aB = l1 & -8
	lv = aB & -1048576
	zU = *(*int32)(unsafe.Add(a, uint32(lv)+32))
	lw = *(*int32)(unsafe.Add(a, uint32(zU)+12))
	if lw == 1 {
		goto aY
	}
	lx = int32(uint32(aB) >> 3)
	bN = int32(1) << (uint(lx) % 32)
	eD = lv - -64
	aC = eD + int32(uint32(aB)>>6)&16380 - 256
	zV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC)))))
	if bN&zV != 0 {
		goto aY
	}
	ly = lx & 131071
	if int32(1)<<(uint(lw)%32)&12 != 0 {
		goto eB
	}
	z5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC)))))
	if z5&bN != 0 {
		goto E
	}
	lG = 1
	lH = ly + lG
	z6 = 0
	z7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eD+int32(uint32(lH)>>3)&32764-256)))))
	if int32(uint32(z7)>>(uint(lH)%32))&lG == z6 {
		goto E
	}
	z8 = 0
	z9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC)))))
	Aa = int32(int64(z9) | int64(bN))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aC))), uint32(Aa))
	K = *(*int32)(unsafe.Add(a, uint32(bM)+40))
	lI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Ab = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if lI == Ab {
		goto eC
	}
	lJ = lI
eD:
	Ae = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(Ae+lJ<<2))) = aB | 7
	Af = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = Af + 1
E:
	Ah = 1
	*(*uint8)(unsafe.Add(a, uint32(bM)+27)) = uint8(Ah)
aY:
	goto c
cb:
	bJ = c + 4
	bK = l1 & -8
	lh = bK & -1048576
	zx = *(*int32)(unsafe.Add(a, uint32(lh)+32))
	li = *(*int32)(unsafe.Add(a, uint32(zx)+12))
	if li == 1 {
		goto aZ
	}
	lj = int32(uint32(bK) >> 3)
	bL = int32(1) << (uint(lj) % 32)
	eA = lh - -64
	aA = eA + int32(uint32(bK)>>6)&16380 - 256
	zy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)))))
	if bL&zy != 0 {
		goto aZ
	}
	lk = lj & 131071
	if int32(1)<<(uint(li)%32)&12 != 0 {
		goto eE
	}
	zH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)))))
	if zH&bL != 0 {
		goto F
	}
	lr = 1
	ls = lk + lr
	zI = 0
	zJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eA+int32(uint32(ls)>>3)&32764-256)))))
	if int32(uint32(zJ)>>(uint(ls)%32))&lr == zI {
		goto F
	}
	zK = 0
	zL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)))))
	zM = int32(int64(zL) | int64(bL))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aA))), uint32(zM))
	J = *(*int32)(unsafe.Add(a, uint32(bJ)+40))
	lt = *(*int32)(unsafe.Add(a, uint32(J)+4))
	zN = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if lt == zN {
		goto eF
	}
	lu = lt
eG:
	zQ = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(zQ+lu<<2))) = bK | 7
	zR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = zR + 1
F:
	zT = 1
	*(*uint8)(unsafe.Add(a, uint32(bJ)+27)) = uint8(zT)
aZ:
	goto c
b3:
	bH = c + 4
	bI = l1 & -8
	ex = bI & -1048576
	zf = *(*int32)(unsafe.Add(a, uint32(ex)))
	if zf != 0 {
		goto an
	}
	zg = *(*int32)(unsafe.Add(a, uint32(ex)+32))
	la = *(*int32)(unsafe.Add(a, uint32(zg)+12))
	if la == 1 {
		goto an
	}
	lb = int32(uint32(bI) >> 3)
	ey = int32(1) << (uint(lb) % 32)
	lc = ex - -64
	cZ = lc + int32(uint32(bI)>>6)&16380 - 256
	zh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cZ)))))
	if ey&zh != 0 {
		goto an
	}
	if int32(1)<<(uint(la)%32)&12 != 0 {
		goto eH
	}
	zk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cZ)))))
	if zk&ey != 0 {
		goto G
	}
	ld = 1
	le = lb&131071 + ld
	zl = 0
	zm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(lc+int32(uint32(le)>>3)&32764-256)))))
	if int32(uint32(zm)>>(uint(le)%32))&ld == zl {
		goto G
	}
	zn = 0
	zo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cZ)))))
	zp = int32(int64(zo) | int64(ey))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cZ))), uint32(zp))
	I = *(*int32)(unsafe.Add(a, uint32(bH)+40))
	lf = *(*int32)(unsafe.Add(a, uint32(I)+4))
	zq = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if lf == zq {
		goto eI
	}
	lg = lf
eJ:
	zt = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(zt+lg<<2))) = bI | 3
	zu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = zu + 1
G:
	zw = 1
	*(*uint8)(unsafe.Add(a, uint32(bH)+27)) = uint8(zw)
an:
	goto c
ca:
	bF = c + 4
	G = l1 & -8
	eu = G & -1048576
	yR = *(*int32)(unsafe.Add(a, uint32(eu)+32))
	kX = *(*int32)(unsafe.Add(a, uint32(yR)+12))
	if kX == 1 {
		goto a0
	}
	kY = int32(uint32(G) >> 3)
	bG = int32(1) << (uint(kY) % 32)
	ev = eu - -64
	ay = ev + int32(uint32(G)>>6)&16380 - 256
	yS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)))))
	if bG&yS != 0 {
		goto a0
	}
	kZ = kY & 131071
	if int32(1)<<(uint(kX)%32)&12 != 0 {
		goto eK
	}
	y2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)))))
	if y2&bG != 0 {
		goto j
	}
	k6 = 1
	k7 = kZ + k6
	y3 = 0
	y4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ev+int32(uint32(k7)>>3)&32764-256)))))
	if int32(uint32(y4)>>(uint(k7)%32))&k6 == y3 {
		goto j
	}
	y5 = 0
	y6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)))))
	y7 = int32(int64(y6) | int64(bG))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ay))), uint32(y7))
	H = *(*int32)(unsafe.Add(a, uint32(bF)+40))
	k8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	y8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if k8 == y8 {
		goto eL
	}
	k9 = k8
eM:
	zb = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(zb+k9<<2))) = G | 7
	zc = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = zc + 1
j:
	ze = 1
	*(*uint8)(unsafe.Add(a, uint32(bF)+27)) = uint8(ze)
a0:
	goto c
b4:
	bD = c + 4
	bE = l1 & -8
	kP = bE & -1048576
	yA = *(*int32)(unsafe.Add(a, uint32(kP)+32))
	kQ = *(*int32)(unsafe.Add(a, uint32(yA)+12))
	if kQ == 1 {
		goto a1
	}
	kR = int32(uint32(bE) >> 3)
	es = int32(1) << (uint(kR) % 32)
	kS = kP - -64
	cX = kS + int32(uint32(bE)>>6)&16380 - 256
	yB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cX)))))
	if es&yB != 0 {
		goto a1
	}
	if int32(1)<<(uint(kQ)%32)&12 != 0 {
		goto eN
	}
	yE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cX)))))
	if yE&es != 0 {
		goto H
	}
	kT = 1
	kU = kR&131071 + kT
	yF = 0
	yG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kS+int32(uint32(kU)>>3)&32764-256)))))
	if int32(uint32(yG)>>(uint(kU)%32))&kT == yF {
		goto H
	}
	yH = 0
	yI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cX)))))
	yJ = int32(int64(yI) | int64(es))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cX))), uint32(yJ))
	F = *(*int32)(unsafe.Add(a, uint32(bD)+40))
	kV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	yK = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if kV == yK {
		goto eO
	}
	kW = kV
eP:
	yN = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(yN+kW<<2))) = bE | 4
	yO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = yO + 1
H:
	yQ = 1
	*(*uint8)(unsafe.Add(a, uint32(bD)+27)) = uint8(yQ)
a1:
	goto c
b5:
	bA = c + 4
	bB = l1 & -8
	kB = bB & -1048576
	yd = *(*int32)(unsafe.Add(a, uint32(kB)+32))
	kC = *(*int32)(unsafe.Add(a, uint32(yd)+12))
	if kC == 1 {
		goto a2
	}
	kD = int32(uint32(bB) >> 3)
	bC = int32(1) << (uint(kD) % 32)
	ep = kB - -64
	ax = ep + int32(uint32(bB)>>6)&16380 - 256
	ye = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)))))
	if bC&ye != 0 {
		goto a2
	}
	kE = kD & 131071
	if int32(1)<<(uint(kC)%32)&12 != 0 {
		goto eQ
	}
	yn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)))))
	if yn&bC != 0 {
		goto I
	}
	kL = 1
	kM = kE + kL
	yo = 0
	yp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ep+int32(uint32(kM)>>3)&32764-256)))))
	if int32(uint32(yp)>>(uint(kM)%32))&kL == yo {
		goto I
	}
	yq = 0
	yr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)))))
	ys = int32(int64(yr) | int64(bC))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ax))), uint32(ys))
	E = *(*int32)(unsafe.Add(a, uint32(bA)+40))
	kN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	yt = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if kN == yt {
		goto eR
	}
	kO = kN
eS:
	yw = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(yw+kO<<2))) = bB | 5
	yx = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = yx + 1
I:
	yz = 1
	*(*uint8)(unsafe.Add(a, uint32(bA)+27)) = uint8(yz)
a2:
	goto c
b8:
	by = c + 4
	bz = l1 & -8
	kt = bz & -1048576
	xW = *(*int32)(unsafe.Add(a, uint32(kt)+32))
	ku = *(*int32)(unsafe.Add(a, uint32(xW)+12))
	if ku == 1 {
		goto a3
	}
	kv = int32(uint32(bz) >> 3)
	en = int32(1) << (uint(kv) % 32)
	kw = kt - -64
	cW = kw + int32(uint32(bz)>>6)&16380 - 256
	xX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cW)))))
	if en&xX != 0 {
		goto a3
	}
	if int32(1)<<(uint(ku)%32)&12 != 0 {
		goto eT
	}
	x0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cW)))))
	if x0&en != 0 {
		goto J
	}
	kx = 1
	ky = kv&131071 + kx
	x1 = 0
	x2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kw+int32(uint32(ky)>>3)&32764-256)))))
	if int32(uint32(x2)>>(uint(ky)%32))&kx == x1 {
		goto J
	}
	x3 = 0
	x4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cW)))))
	x5 = int32(int64(x4) | int64(en))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cW))), uint32(x5))
	D = *(*int32)(unsafe.Add(a, uint32(by)+40))
	kz = *(*int32)(unsafe.Add(a, uint32(D)+4))
	x6 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if kz == x6 {
		goto eU
	}
	kA = kz
eV:
	x9 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(x9+kA<<2))) = bz | 7
	ya = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ya + 1
J:
	yc = 1
	*(*uint8)(unsafe.Add(a, uint32(by)+27)) = uint8(yc)
a3:
	goto c
b2:
	bw = c + 4
	bx = l1 & -8
	ek = bx & -1048576
	xE = *(*int32)(unsafe.Add(a, uint32(ek)))
	if xE != 0 {
		goto ao
	}
	xF = *(*int32)(unsafe.Add(a, uint32(ek)+32))
	km = *(*int32)(unsafe.Add(a, uint32(xF)+12))
	if km == 1 {
		goto ao
	}
	kn = int32(uint32(bx) >> 3)
	el = int32(1) << (uint(kn) % 32)
	ko = ek - -64
	cV = ko + int32(uint32(bx)>>6)&16380 - 256
	xG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cV)))))
	if el&xG != 0 {
		goto ao
	}
	if int32(1)<<(uint(km)%32)&12 != 0 {
		goto eW
	}
	xJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cV)))))
	if xJ&el != 0 {
		goto K
	}
	kp = 1
	kq = kn&131071 + kp
	xK = 0
	xL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ko+int32(uint32(kq)>>3)&32764-256)))))
	if int32(uint32(xL)>>(uint(kq)%32))&kp == xK {
		goto K
	}
	xM = 0
	xN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cV)))))
	xO = int32(int64(xN) | int64(el))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cV))), uint32(xO))
	C = *(*int32)(unsafe.Add(a, uint32(bw)+40))
	kr = *(*int32)(unsafe.Add(a, uint32(C)+4))
	xP = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if kr == xP {
		goto eX
	}
	ks = kr
eY:
	xS = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(xS+ks<<2))) = bx
	xT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = xT + 1
K:
	xV = 1
	*(*uint8)(unsafe.Add(a, uint32(bw)+27)) = uint8(xV)
ao:
	goto c
b9:
	bt = c + 4
	bu = l1 & -8
	j8 = bu & -1048576
	xh = *(*int32)(unsafe.Add(a, uint32(j8)+32))
	j9 = *(*int32)(unsafe.Add(a, uint32(xh)+12))
	if j9 == 1 {
		goto a4
	}
	ka = int32(uint32(bu) >> 3)
	bv = int32(1) << (uint(ka) % 32)
	eh = j8 - -64
	aw = eh + int32(uint32(bu)>>6)&16380 - 256
	xi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw)))))
	if bv&xi != 0 {
		goto a4
	}
	kb = ka & 131071
	if int32(1)<<(uint(j9)%32)&12 != 0 {
		goto eZ
	}
	xr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw)))))
	if xr&bv != 0 {
		goto L
	}
	ki = 1
	kj = kb + ki
	xs = 0
	xt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eh+int32(uint32(kj)>>3)&32764-256)))))
	if int32(uint32(xt)>>(uint(kj)%32))&ki == xs {
		goto L
	}
	xu = 0
	xv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw)))))
	xw = int32(int64(xv) | int64(bv))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aw))), uint32(xw))
	B = *(*int32)(unsafe.Add(a, uint32(bt)+40))
	kk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	xx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if kk == xx {
		goto e0
	}
	kl = kk
e1:
	xA = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(xA+kl<<2))) = bu | 7
	xB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = xB + 1
L:
	xD = 1
	*(*uint8)(unsafe.Add(a, uint32(bt)+27)) = uint8(xD)
a4:
	goto c
b7:
	br = c + 4
	bs = l1 & -8
	j0 = bs & -1048576
	w0 = *(*int32)(unsafe.Add(a, uint32(j0)+32))
	j1 = *(*int32)(unsafe.Add(a, uint32(w0)+12))
	if j1 == 1 {
		goto a5
	}
	j2 = int32(uint32(bs) >> 3)
	ef = int32(1) << (uint(j2) % 32)
	j3 = j0 - -64
	cU = j3 + int32(uint32(bs)>>6)&16380 - 256
	w1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cU)))))
	if ef&w1 != 0 {
		goto a5
	}
	if int32(1)<<(uint(j1)%32)&12 != 0 {
		goto e2
	}
	w4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cU)))))
	if w4&ef != 0 {
		goto M
	}
	j4 = 1
	j5 = j2&131071 + j4
	w5 = 0
	w6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j3+int32(uint32(j5)>>3)&32764-256)))))
	if int32(uint32(w6)>>(uint(j5)%32))&j4 == w5 {
		goto M
	}
	w7 = 0
	w8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cU)))))
	w9 = int32(int64(w8) | int64(ef))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cU))), uint32(w9))
	A = *(*int32)(unsafe.Add(a, uint32(br)+40))
	j6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	xa = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if j6 == xa {
		goto e3
	}
	j7 = j6
e4:
	xd = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(xd+j7<<2))) = bs | 7
	xe = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = xe + 1
M:
	xg = 1
	*(*uint8)(unsafe.Add(a, uint32(br)+27)) = uint8(xg)
a5:
	goto c
b0:
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-4096)+4)))
	wZ = *(*int32)(unsafe.Add(a, uint32(wY<<2)+uint32(_consts[9])))
	jZ = wZ
	goto b1
e2:
	eg = *(*int32)(unsafe.Add(a, uint32(br)+32))
	w2 = *(*int32)(unsafe.Add(a, uint32(eg)+104))
	*(*int32)(unsafe.Add(a, uint32(eg)+104)) = 0
	w3 = *(*int32)(unsafe.Add(a, uint32(br)+32))
	m.StepsLeft = b - 1
	Fn3527(m, w3, bs)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eg)+104)) = w2
	goto M
e5:
	xf = 1
	*(*uint8)(unsafe.Add(a, uint32(br)+28)) = uint8(xf)
	goto M
e3:
	m.StepsLeft = b - 1
	xb = Fn3617(m, A)
	a = m.M
	b = m.StepsLeft
	if xb == 0 {
		goto e5
	}
	xc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j7 = xc
	goto e4
eZ:
	ei = *(*int32)(unsafe.Add(a, uint32(bt)+32))
	xj = *(*int32)(unsafe.Add(a, uint32(ei)+104))
	xk = 0
	*(*int32)(unsafe.Add(a, uint32(ei)+104)) = xk
	kc = *(*int32)(unsafe.Add(a, uint32(bt)+32))
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(kc)+69)))
	xm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw)))))
	if xm&bv != 0 {
		goto a6
	}
	if xl != 2 {
		goto e6
	}
	ej = aw
	kh = bv
e7:
	xo = 0
	xp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ej)))))
	xq = xp | kh
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ej))), uint32(xq))
	m.StepsLeft = b - 1
	Fn3556(m, kc, bu)
	a = m.M
	b = m.StepsLeft
a6:
	*(*int32)(unsafe.Add(a, uint32(ei)+104)) = xj
	goto L
e6:
	kd = 1
	ke = kb + kd
	kf = eh + int32(uint32(ke)>>3)&32764 - 256
	xn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kf)))))
	kg = kd << (uint(ke) % 32)
	if xn&kg != 0 {
		goto a6
	}
	ej = kf
	kh = kg
	goto e7
e8:
	xC = 1
	*(*uint8)(unsafe.Add(a, uint32(bt)+28)) = uint8(xC)
	goto L
e0:
	m.StepsLeft = b - 1
	xy = Fn3617(m, B)
	a = m.M
	b = m.StepsLeft
	if xy == 0 {
		goto e8
	}
	xz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	kl = xz
	goto e1
eW:
	em = *(*int32)(unsafe.Add(a, uint32(bw)+32))
	xH = *(*int32)(unsafe.Add(a, uint32(em)+104))
	*(*int32)(unsafe.Add(a, uint32(em)+104)) = 0
	xI = *(*int32)(unsafe.Add(a, uint32(bw)+32))
	m.StepsLeft = b - 1
	Fn3530(m, xI, bx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(em)+104)) = xH
	goto K
e9:
	xU = 1
	*(*uint8)(unsafe.Add(a, uint32(bw)+28)) = uint8(xU)
	goto K
eX:
	m.StepsLeft = b - 1
	xQ = Fn3617(m, C)
	a = m.M
	b = m.StepsLeft
	if xQ == 0 {
		goto e9
	}
	xR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ks = xR
	goto eY
eT:
	eo = *(*int32)(unsafe.Add(a, uint32(by)+32))
	xY = *(*int32)(unsafe.Add(a, uint32(eo)+104))
	*(*int32)(unsafe.Add(a, uint32(eo)+104)) = 0
	xZ = *(*int32)(unsafe.Add(a, uint32(by)+32))
	m.StepsLeft = b - 1
	Fn3531(m, xZ, bz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eo)+104)) = xY
	goto J
fa:
	yb = 1
	*(*uint8)(unsafe.Add(a, uint32(by)+28)) = uint8(yb)
	goto J
eU:
	m.StepsLeft = b - 1
	x7 = Fn3617(m, D)
	a = m.M
	b = m.StepsLeft
	if x7 == 0 {
		goto fa
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kA = x8
	goto eV
eQ:
	eq = *(*int32)(unsafe.Add(a, uint32(bA)+32))
	yf = *(*int32)(unsafe.Add(a, uint32(eq)+104))
	yg = 0
	*(*int32)(unsafe.Add(a, uint32(eq)+104)) = yg
	kF = *(*int32)(unsafe.Add(a, uint32(bA)+32))
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(kF)+69)))
	yi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)))))
	if yi&bC != 0 {
		goto a7
	}
	if yh != 2 {
		goto fb
	}
	er = ax
	kK = bC
fc:
	yk = 0
	yl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(er)))))
	ym = yl | kK
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(er))), uint32(ym))
	m.StepsLeft = b - 1
	Fn3557(m, kF, bB)
	a = m.M
	b = m.StepsLeft
a7:
	*(*int32)(unsafe.Add(a, uint32(eq)+104)) = yf
	goto I
fb:
	kG = 1
	kH = kE + kG
	kI = ep + int32(uint32(kH)>>3)&32764 - 256
	yj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kI)))))
	kJ = kG << (uint(kH) % 32)
	if yj&kJ != 0 {
		goto a7
	}
	er = kI
	kK = kJ
	goto fc
fd:
	yy = 1
	*(*uint8)(unsafe.Add(a, uint32(bA)+28)) = uint8(yy)
	goto I
eR:
	m.StepsLeft = b - 1
	yu = Fn3617(m, E)
	a = m.M
	b = m.StepsLeft
	if yu == 0 {
		goto fd
	}
	yv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kO = yv
	goto eS
eN:
	et = *(*int32)(unsafe.Add(a, uint32(bD)+32))
	yC = *(*int32)(unsafe.Add(a, uint32(et)+104))
	*(*int32)(unsafe.Add(a, uint32(et)+104)) = 0
	yD = *(*int32)(unsafe.Add(a, uint32(bD)+32))
	m.StepsLeft = b - 1
	Fn3535(m, yD, bE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(et)+104)) = yC
	goto H
fe:
	yP = 1
	*(*uint8)(unsafe.Add(a, uint32(bD)+28)) = uint8(yP)
	goto H
eO:
	m.StepsLeft = b - 1
	yL = Fn3617(m, F)
	a = m.M
	b = m.StepsLeft
	if yL == 0 {
		goto fe
	}
	yM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kW = yM
	goto eP
eK:
	cY = *(*int32)(unsafe.Add(a, uint32(bF)+32))
	k0 = *(*int32)(unsafe.Add(a, uint32(cY)+104))
	yT = 0
	*(*int32)(unsafe.Add(a, uint32(cY)+104)) = yT
	az = *(*int32)(unsafe.Add(a, uint32(bF)+32))
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(az)+69)))
	yV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)))))
	if yV&bG != 0 {
		goto ap
	}
	if yU != 2 {
		goto ff
	}
	ew = ay
	k5 = bG
fg:
	yX = 0
	yY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ew)))))
	yZ = yY | k5
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ew))), uint32(yZ))
	if G != 0 {
		goto fh
	}
fi:
	m.StepsLeft = b - 1
	Fn5552(m, G, az)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cY)+104)) = k0
	goto j
ap:
	*(*int32)(unsafe.Add(a, uint32(cY)+104)) = k0
	goto j
ff:
	k1 = 1
	k2 = kZ + k1
	k3 = ev + int32(uint32(k2)>>3)&32764 - 256
	yW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k3)))))
	k4 = k1 << (uint(k2) % 32)
	if yW&k4 != 0 {
		goto ap
	}
	ew = k3
	k5 = k4
	goto fg
fj:
	y1 = *(*int32)(unsafe.Add(a, uint32(eu)+32))
	*(*int32)(unsafe.Add(a, uint32(az)+104)) = y1
	m.StepsLeft = b - 1
	Fn5552(m, G, az)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+104)) = 0
	goto ap
fh:
	y0 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+24)))
	if y0 == 0 {
		goto fj
	}
	goto fi
fk:
	zd = 1
	*(*uint8)(unsafe.Add(a, uint32(bF)+28)) = uint8(zd)
	goto j
eL:
	m.StepsLeft = b - 1
	y9 = Fn3617(m, H)
	a = m.M
	b = m.StepsLeft
	if y9 == 0 {
		goto fk
	}
	za = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k9 = za
	goto eM
eH:
	ez = *(*int32)(unsafe.Add(a, uint32(bH)+32))
	zi = *(*int32)(unsafe.Add(a, uint32(ez)+104))
	*(*int32)(unsafe.Add(a, uint32(ez)+104)) = 0
	zj = *(*int32)(unsafe.Add(a, uint32(bH)+32))
	m.StepsLeft = b - 1
	Fn3536(m, zj, bI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ez)+104)) = zi
	goto G
fl:
	zv = 1
	*(*uint8)(unsafe.Add(a, uint32(bH)+28)) = uint8(zv)
	goto G
eI:
	m.StepsLeft = b - 1
	zr = Fn3617(m, I)
	a = m.M
	b = m.StepsLeft
	if zr == 0 {
		goto fl
	}
	zs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lg = zs
	goto eJ
eE:
	eB = *(*int32)(unsafe.Add(a, uint32(bJ)+32))
	zz = *(*int32)(unsafe.Add(a, uint32(eB)+104))
	zA = 0
	*(*int32)(unsafe.Add(a, uint32(eB)+104)) = zA
	ll = *(*int32)(unsafe.Add(a, uint32(bJ)+32))
	zB = int32(*(*uint8)(unsafe.Add(a, uint32(ll)+69)))
	zC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)))))
	if zC&bL != 0 {
		goto a8
	}
	if zB != 2 {
		goto fm
	}
	eC = aA
	lq = bL
fn:
	zE = 0
	zF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eC)))))
	zG = zF | lq
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(eC))), uint32(zG))
	m.StepsLeft = b - 1
	Fn3558(m, ll, bK)
	a = m.M
	b = m.StepsLeft
a8:
	*(*int32)(unsafe.Add(a, uint32(eB)+104)) = zz
	goto F
fm:
	lm = 1
	ln = lk + lm
	lo = eA + int32(uint32(ln)>>3)&32764 - 256
	zD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(lo)))))
	lp = lm << (uint(ln) % 32)
	if zD&lp != 0 {
		goto a8
	}
	eC = lo
	lq = lp
	goto fn
fo:
	zS = 1
	*(*uint8)(unsafe.Add(a, uint32(bJ)+28)) = uint8(zS)
	goto F
eF:
	m.StepsLeft = b - 1
	zO = Fn3617(m, J)
	a = m.M
	b = m.StepsLeft
	if zO == 0 {
		goto fo
	}
	zP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lu = zP
	goto eG
eB:
	eE = *(*int32)(unsafe.Add(a, uint32(bM)+32))
	zW = *(*int32)(unsafe.Add(a, uint32(eE)+104))
	zX = 0
	*(*int32)(unsafe.Add(a, uint32(eE)+104)) = zX
	eF = *(*int32)(unsafe.Add(a, uint32(bM)+32))
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+69)))
	zZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC)))))
	if zZ&bN != 0 {
		goto aq
	}
	if zY != 2 {
		goto fp
	}
	eG = aC
	lD = bN
fq:
	z1 = 0
	z2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eG)))))
	z3 = z2 | lD
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(eG))), uint32(z3))
	z4 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(z4)+72))
	if lE != 0 {
		goto fr
	}
fs:
	lF = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if uint32(lF) < 2 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn3530(m, eF, lF)
	a = m.M
	b = m.StepsLeft
aq:
	*(*int32)(unsafe.Add(a, uint32(eE)+104)) = zW
	goto E
fp:
	lz = 1
	lA = ly + lz
	lB = eD + int32(uint32(lA)>>3)&32764 - 256
	z0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(lB)))))
	lC = lz << (uint(lA) % 32)
	if z0&lC != 0 {
		goto aq
	}
	eG = lB
	lD = lC
	goto fq
fr:
	m.StepsLeft = b - 1
	Fn3530(m, eF, lE)
	a = m.M
	b = m.StepsLeft
	goto fs
ft:
	Ag = 1
	*(*uint8)(unsafe.Add(a, uint32(bM)+28)) = uint8(Ag)
	goto E
eC:
	m.StepsLeft = b - 1
	Ac = Fn3617(m, K)
	a = m.M
	b = m.StepsLeft
	if Ac == 0 {
		goto ft
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lJ = Ad
	goto eD
ex:
	lN = lM + 32
	goto ey
ez:
	lT = lS
	goto eA
b:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	nO = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if base.B2i32(nO == 0)|nP&1 != 0 {
		fo = nP
		fp = fi + 4
		goto a9
	}
	fj = fi
	fk = nO
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(Dg+fk<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = fk - 1
	nQ = fl & -1048576
	Dh = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if Dh == 0 {
		goto fv
	}
	Di = *(*int32)(unsafe.Add(a, uint32(fl&-8-8)))
	nR = Di & -4
fw:
	Dj = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Dj
	nS = 4
	m.StepsLeft = b - 1
	Fn3799(m, c+nS, fl)
	a = m.M
	b = m.StepsLeft
	fm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	nT = fm + nS
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	nU = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	if nU == 0 {
		fo = fn
		fp = nT
		goto a9
	}
	if fn&1 == 0 {
		fj = fm
		fk = nU
		goto fu
	}
	fo = fn
	fp = nT
a9:
	if fo&1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = 0
	nV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nW = 3
	Dk = *(*int32)(unsafe.Add(a, uint32(nV)+4092))
	if uint32(Dk-2) < uint32(nW) {
		goto fx
	}
	nX = 1
fy:
	Dl = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(nV)+4024)), base.Ui32(nX)))
	goto e
bU:
	cd = c + 4
	aE = l1 & -8
	ny = aE & -1048576
	CW = *(*int32)(unsafe.Add(a, uint32(ny)+32))
	nz = *(*int32)(unsafe.Add(a, uint32(CW)+12))
	if nz == 1 {
		goto ba
	}
	nA = int32(uint32(aE) >> 3)
	ce = int32(1) << (uint(nA) % 32)
	ff = ny - -64
	cf = ff + int32(uint32(aE)>>6)&16380 - 256
	CX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cf)))))
	if ce&CX != 0 {
		goto ba
	}
	nB = nA & 131071
	if int32(1)<<(uint(nz)%32)&12 != 0 {
		goto fz
	}
	C5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cf)))))
	if C5&ce != 0 {
		goto N
	}
	nK = 1
	nL = nB + nK
	C6 = 0
	C7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ff+int32(uint32(nL)>>3)&32764-256)))))
	if int32(uint32(C7)>>(uint(nL)%32))&nK == C6 {
		goto N
	}
	C8 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cf))), base.Ui32(ce)))
	W = *(*int32)(unsafe.Add(a, uint32(cd)+40))
	nM = *(*int32)(unsafe.Add(a, uint32(W)+4))
	C9 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if nM == C9 {
		goto fA
	}
	nN = nM
fB:
	Dc = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(Dc+nN<<2))) = aE | 7
	Dd = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = Dd + 1
N:
	Df = 1
	*(*uint8)(unsafe.Add(a, uint32(cd)+27)) = uint8(Df)
ba:
	goto b
bZ:
	b9 = c + 4
	ca = l1 & -8
	nj = ca & -1048576
	CD = *(*int32)(unsafe.Add(a, uint32(nj)+32))
	nk = *(*int32)(unsafe.Add(a, uint32(CD)+12))
	if nk == 1 {
		goto bb
	}
	nl = int32(uint32(ca) >> 3)
	cb = int32(1) << (uint(nl) % 32)
	fd = nj - -64
	cc = fd + int32(uint32(ca)>>6)&16380 - 256
	CE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cc)))))
	if cb&CE != 0 {
		goto bb
	}
	nm = nl & 131071
	if int32(1)<<(uint(nk)%32)&12 != 0 {
		goto fC
	}
	CL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cc)))))
	if CL&cb != 0 {
		goto O
	}
	nu = 1
	nv = nm + nu
	CM = 0
	CN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fd+int32(uint32(nv)>>3)&32764-256)))))
	if int32(uint32(CN)>>(uint(nv)%32))&nu == CM {
		goto O
	}
	CO = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cc))), base.Ui32(cb)))
	V = *(*int32)(unsafe.Add(a, uint32(b9)+40))
	nw = *(*int32)(unsafe.Add(a, uint32(V)+4))
	CP = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if nw == CP {
		goto fD
	}
	nx = nw
fE:
	CS = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(CS+nx<<2))) = ca | 7
	CT = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = CT + 1
O:
	CV = 1
	*(*uint8)(unsafe.Add(a, uint32(b9)+27)) = uint8(CV)
bb:
	goto b
bR:
	b7 = c + 4
	b8 = l1 & -8
	e9 = b8 & -1048576
	Cn = *(*int32)(unsafe.Add(a, uint32(e9)))
	if Cn != 0 {
		goto ar
	}
	Co = *(*int32)(unsafe.Add(a, uint32(e9)+32))
	nc = *(*int32)(unsafe.Add(a, uint32(Co)+12))
	if nc == 1 {
		goto ar
	}
	nd = int32(uint32(b8) >> 3)
	fa = int32(1) << (uint(nd) % 32)
	ne = e9 - -64
	fb = ne + int32(uint32(b8)>>6)&16380 - 256
	Cp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fb)))))
	if fa&Cp != 0 {
		goto ar
	}
	if int32(1)<<(uint(nc)%32)&12 != 0 {
		goto fF
	}
	Cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fb)))))
	if Cs&fa != 0 {
		goto P
	}
	nf = 1
	ng = nd&131071 + nf
	Ct = 0
	Cu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ne+int32(uint32(ng)>>3)&32764-256)))))
	if int32(uint32(Cu)>>(uint(ng)%32))&nf == Ct {
		goto P
	}
	Cv = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fb))), base.Ui32(fa)))
	U = *(*int32)(unsafe.Add(a, uint32(b7)+40))
	nh = *(*int32)(unsafe.Add(a, uint32(U)+4))
	Cw = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if nh == Cw {
		goto fG
	}
	ni = nh
fH:
	Cz = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(Cz+ni<<2))) = b8 | 3
	CA = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = CA + 1
P:
	CC = 1
	*(*uint8)(unsafe.Add(a, uint32(b7)+27)) = uint8(CC)
ar:
	goto b
bY:
	b4 = c + 4
	S = l1 & -8
	e7 = S & -1048576
	B3 = *(*int32)(unsafe.Add(a, uint32(e7)+32))
	mY = *(*int32)(unsafe.Add(a, uint32(B3)+12))
	if mY == 1 {
		goto bc
	}
	mZ = int32(uint32(S) >> 3)
	b5 = int32(1) << (uint(mZ) % 32)
	e8 = e7 - -64
	b6 = e8 + int32(uint32(S)>>6)&16380 - 256
	B4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b6)))))
	if b5&B4 != 0 {
		goto bc
	}
	m0 = mZ & 131071
	if int32(1)<<(uint(mY)%32)&12 != 0 {
		goto fI
	}
	Cc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b6)))))
	if Cc&b5 != 0 {
		goto k
	}
	m8 = 1
	m9 = m0 + m8
	Cd = 0
	Ce = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e8+int32(uint32(m9)>>3)&32764-256)))))
	if int32(uint32(Ce)>>(uint(m9)%32))&m8 == Cd {
		goto k
	}
	Cf = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(b6))), base.Ui32(b5)))
	T = *(*int32)(unsafe.Add(a, uint32(b4)+40))
	na = *(*int32)(unsafe.Add(a, uint32(T)+4))
	Cg = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if na == Cg {
		goto fJ
	}
	nb = na
fK:
	Cj = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(Cj+nb<<2))) = S | 7
	Ck = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = Ck + 1
k:
	Cm = 1
	*(*uint8)(unsafe.Add(a, uint32(b4)+27)) = uint8(Cm)
bc:
	goto b
bS:
	b2 = c + 4
	b3 = l1 & -8
	mQ = b3 & -1048576
	BO = *(*int32)(unsafe.Add(a, uint32(mQ)+32))
	mR = *(*int32)(unsafe.Add(a, uint32(BO)+12))
	if mR == 1 {
		goto bd
	}
	mS = int32(uint32(b3) >> 3)
	e4 = int32(1) << (uint(mS) % 32)
	mT = mQ - -64
	e5 = mT + int32(uint32(b3)>>6)&16380 - 256
	BP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e5)))))
	if e4&BP != 0 {
		goto bd
	}
	if int32(1)<<(uint(mR)%32)&12 != 0 {
		goto fL
	}
	BS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e5)))))
	if BS&e4 != 0 {
		goto Q
	}
	mU = 1
	mV = mS&131071 + mU
	BT = 0
	BU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mT+int32(uint32(mV)>>3)&32764-256)))))
	if int32(uint32(BU)>>(uint(mV)%32))&mU == BT {
		goto Q
	}
	BV = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(e5))), base.Ui32(e4)))
	R = *(*int32)(unsafe.Add(a, uint32(b2)+40))
	mW = *(*int32)(unsafe.Add(a, uint32(R)+4))
	BW = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if mW == BW {
		goto fM
	}
	mX = mW
fN:
	BZ = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(BZ+mX<<2))) = b3 | 4
	B0 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = B0 + 1
Q:
	B2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b2)+27)) = uint8(B2)
bd:
	goto b
bT:
	bY = c + 4
	bZ = l1 & -8
	mB = bZ & -1048576
	Bv = *(*int32)(unsafe.Add(a, uint32(mB)+32))
	mC = *(*int32)(unsafe.Add(a, uint32(Bv)+12))
	if mC == 1 {
		goto be
	}
	mD = int32(uint32(bZ) >> 3)
	b0 = int32(1) << (uint(mD) % 32)
	e2 = mB - -64
	b1 = e2 + int32(uint32(bZ)>>6)&16380 - 256
	Bw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b1)))))
	if b0&Bw != 0 {
		goto be
	}
	mE = mD & 131071
	if int32(1)<<(uint(mC)%32)&12 != 0 {
		goto fO
	}
	BD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b1)))))
	if BD&b0 != 0 {
		goto R
	}
	mM = 1
	mN = mE + mM
	BE = 0
	BF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e2+int32(uint32(mN)>>3)&32764-256)))))
	if int32(uint32(BF)>>(uint(mN)%32))&mM == BE {
		goto R
	}
	BG = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(b1))), base.Ui32(b0)))
	Q = *(*int32)(unsafe.Add(a, uint32(bY)+40))
	mO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	BH = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if mO == BH {
		goto fP
	}
	mP = mO
fQ:
	BK = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(BK+mP<<2))) = bZ | 5
	BL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = BL + 1
R:
	BN = 1
	*(*uint8)(unsafe.Add(a, uint32(bY)+27)) = uint8(BN)
be:
	goto b
bW:
	bW = c + 4
	bX = l1 & -8
	mt = bX & -1048576
	Bg = *(*int32)(unsafe.Add(a, uint32(mt)+32))
	mu = *(*int32)(unsafe.Add(a, uint32(Bg)+12))
	if mu == 1 {
		goto bf
	}
	mv = int32(uint32(bX) >> 3)
	eZ = int32(1) << (uint(mv) % 32)
	mw = mt - -64
	e0 = mw + int32(uint32(bX)>>6)&16380 - 256
	Bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e0)))))
	if eZ&Bh != 0 {
		goto bf
	}
	if int32(1)<<(uint(mu)%32)&12 != 0 {
		goto fR
	}
	Bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e0)))))
	if Bk&eZ != 0 {
		goto S
	}
	mx = 1
	my = mv&131071 + mx
	Bl = 0
	Bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mw+int32(uint32(my)>>3)&32764-256)))))
	if int32(uint32(Bm)>>(uint(my)%32))&mx == Bl {
		goto S
	}
	Bn = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(e0))), base.Ui32(eZ)))
	P = *(*int32)(unsafe.Add(a, uint32(bW)+40))
	mz = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Bo = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if mz == Bo {
		goto fS
	}
	mA = mz
fT:
	Br = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Br+mA<<2))) = bX | 7
	Bs = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = Bs + 1
S:
	Bu = 1
	*(*uint8)(unsafe.Add(a, uint32(bW)+27)) = uint8(Bu)
bf:
	goto b
bQ:
	bU = c + 4
	bV = l1 & -8
	eV = bV & -1048576
	A0 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if A0 != 0 {
		goto as
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(eV)+32))
	mm = *(*int32)(unsafe.Add(a, uint32(A1)+12))
	if mm == 1 {
		goto as
	}
	mn = int32(uint32(bV) >> 3)
	eW = int32(1) << (uint(mn) % 32)
	mo = eV - -64
	eX = mo + int32(uint32(bV)>>6)&16380 - 256
	A2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eX)))))
	if eW&A2 != 0 {
		goto as
	}
	if int32(1)<<(uint(mm)%32)&12 != 0 {
		goto fU
	}
	A5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eX)))))
	if A5&eW != 0 {
		goto T
	}
	mp = 1
	mq = mn&131071 + mp
	A6 = 0
	A7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mo+int32(uint32(mq)>>3)&32764-256)))))
	if int32(uint32(A7)>>(uint(mq)%32))&mp == A6 {
		goto T
	}
	A8 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(eX))), base.Ui32(eW)))
	O = *(*int32)(unsafe.Add(a, uint32(bU)+40))
	mr = *(*int32)(unsafe.Add(a, uint32(O)+4))
	A9 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if mr == A9 {
		goto fV
	}
	ms = mr
fW:
	Bc = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(Bc+ms<<2))) = bV
	Bd = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = Bd + 1
T:
	Bf = 1
	*(*uint8)(unsafe.Add(a, uint32(bU)+27)) = uint8(Bf)
as:
	goto b
bX:
	bQ = c + 4
	bR = l1 & -8
	l7 = bR & -1048576
	AH = *(*int32)(unsafe.Add(a, uint32(l7)+32))
	l8 = *(*int32)(unsafe.Add(a, uint32(AH)+12))
	if l8 == 1 {
		goto bg
	}
	l9 = int32(uint32(bR) >> 3)
	bS = int32(1) << (uint(l9) % 32)
	eT = l7 - -64
	bT = eT + int32(uint32(bR)>>6)&16380 - 256
	AI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bT)))))
	if bS&AI != 0 {
		goto bg
	}
	ma = l9 & 131071
	if int32(1)<<(uint(l8)%32)&12 != 0 {
		goto fX
	}
	AP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bT)))))
	if AP&bS != 0 {
		goto U
	}
	mi = 1
	mj = ma + mi
	AQ = 0
	AR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eT+int32(uint32(mj)>>3)&32764-256)))))
	if int32(uint32(AR)>>(uint(mj)%32))&mi == AQ {
		goto U
	}
	AS = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bT))), base.Ui32(bS)))
	N = *(*int32)(unsafe.Add(a, uint32(bQ)+40))
	mk = *(*int32)(unsafe.Add(a, uint32(N)+4))
	AT = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if mk == AT {
		goto fY
	}
	ml = mk
fZ:
	AW = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(AW+ml<<2))) = bR | 7
	AX = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = AX + 1
U:
	AZ = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ)+27)) = uint8(AZ)
bg:
	goto b
bV:
	bO = c + 4
	bP = l1 & -8
	lX = bP & -1048576
	As = *(*int32)(unsafe.Add(a, uint32(lX)+32))
	lY = *(*int32)(unsafe.Add(a, uint32(As)+12))
	if lY == 1 {
		goto bh
	}
	lZ = int32(uint32(bP) >> 3)
	eQ = int32(1) << (uint(lZ) % 32)
	l2 = lX - -64
	eR = l2 + int32(uint32(bP)>>6)&16380 - 256
	At = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eR)))))
	if eQ&At != 0 {
		goto bh
	}
	if int32(1)<<(uint(lY)%32)&12 != 0 {
		goto f0
	}
	Aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eR)))))
	if Aw&eQ != 0 {
		goto V
	}
	l3 = 1
	l4 = lZ&131071 + l3
	Ax = 0
	Ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l2+int32(uint32(l4)>>3)&32764-256)))))
	if int32(uint32(Ay)>>(uint(l4)%32))&l3 == Ax {
		goto V
	}
	Az = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(eR))), base.Ui32(eQ)))
	L = *(*int32)(unsafe.Add(a, uint32(bO)+40))
	l5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	AA = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if l5 == AA {
		goto f1
	}
	l6 = l5
f2:
	AD = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(AD+l6<<2))) = bP | 7
	AE = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = AE + 1
V:
	AG = 1
	*(*uint8)(unsafe.Add(a, uint32(bO)+27)) = uint8(AG)
bh:
	goto b
bO:
	Aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-4096)+4)))
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq<<2)+uint32(_consts[9])))
	lW = Ar
	goto bP
f0:
	eS = *(*int32)(unsafe.Add(a, uint32(bO)+32))
	Au = *(*int32)(unsafe.Add(a, uint32(eS)+104))
	*(*int32)(unsafe.Add(a, uint32(eS)+104)) = 0
	Av = *(*int32)(unsafe.Add(a, uint32(bO)+32))
	m.StepsLeft = b - 1
	Fn3539(m, Av, bP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eS)+104)) = Au
	goto V
f3:
	AF = 1
	*(*uint8)(unsafe.Add(a, uint32(bO)+28)) = uint8(AF)
	goto V
f1:
	m.StepsLeft = b - 1
	AB = Fn3617(m, L)
	a = m.M
	b = m.StepsLeft
	if AB == 0 {
		goto f3
	}
	AC = *(*int32)(unsafe.Add(a, uint32(L)+4))
	l6 = AC
	goto f2
fX:
	eU = *(*int32)(unsafe.Add(a, uint32(bQ)+32))
	AJ = *(*int32)(unsafe.Add(a, uint32(eU)+104))
	AK = 0
	*(*int32)(unsafe.Add(a, uint32(eU)+104)) = AK
	mb = *(*int32)(unsafe.Add(a, uint32(bQ)+32))
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(mb)+69)))
	AM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bT)))))
	if AM&bS != 0 {
		goto bi
	}
	if AL != 2 {
		goto f4
	}
	mg = bS
	mh = bT
f5:
	AO = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(mh))), base.Ui32(mg)))
	m.StepsLeft = b - 1
	Fn3541(m, mb, bR)
	a = m.M
	b = m.StepsLeft
bi:
	*(*int32)(unsafe.Add(a, uint32(eU)+104)) = AJ
	goto U
f4:
	mc = 1
	md = ma + mc
	me = eT + int32(uint32(md)>>3)&32764 - 256
	AN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(me)))))
	mf = mc << (uint(md) % 32)
	if AN&mf != 0 {
		goto bi
	}
	mg = mf
	mh = me
	goto f5
f6:
	AY = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ)+28)) = uint8(AY)
	goto U
fY:
	m.StepsLeft = b - 1
	AU = Fn3617(m, N)
	a = m.M
	b = m.StepsLeft
	if AU == 0 {
		goto f6
	}
	AV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ml = AV
	goto fZ
fU:
	eY = *(*int32)(unsafe.Add(a, uint32(bU)+32))
	A3 = *(*int32)(unsafe.Add(a, uint32(eY)+104))
	*(*int32)(unsafe.Add(a, uint32(eY)+104)) = 0
	A4 = *(*int32)(unsafe.Add(a, uint32(bU)+32))
	m.StepsLeft = b - 1
	Fn3538(m, A4, bV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eY)+104)) = A3
	goto T
f7:
	Be = 1
	*(*uint8)(unsafe.Add(a, uint32(bU)+28)) = uint8(Be)
	goto T
fV:
	m.StepsLeft = b - 1
	Ba = Fn3617(m, O)
	a = m.M
	b = m.StepsLeft
	if Ba == 0 {
		goto f7
	}
	Bb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ms = Bb
	goto fW
fR:
	e1 = *(*int32)(unsafe.Add(a, uint32(bW)+32))
	Bi = *(*int32)(unsafe.Add(a, uint32(e1)+104))
	*(*int32)(unsafe.Add(a, uint32(e1)+104)) = 0
	Bj = *(*int32)(unsafe.Add(a, uint32(bW)+32))
	m.StepsLeft = b - 1
	Fn3542(m, Bj, bX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e1)+104)) = Bi
	goto S
f8:
	Bt = 1
	*(*uint8)(unsafe.Add(a, uint32(bW)+28)) = uint8(Bt)
	goto S
fS:
	m.StepsLeft = b - 1
	Bp = Fn3617(m, P)
	a = m.M
	b = m.StepsLeft
	if Bp == 0 {
		goto f8
	}
	Bq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	mA = Bq
	goto fT
fO:
	e3 = *(*int32)(unsafe.Add(a, uint32(bY)+32))
	Bx = *(*int32)(unsafe.Add(a, uint32(e3)+104))
	By = 0
	*(*int32)(unsafe.Add(a, uint32(e3)+104)) = By
	mF = *(*int32)(unsafe.Add(a, uint32(bY)+32))
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(mF)+69)))
	BA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b1)))))
	if BA&b0 != 0 {
		goto bj
	}
	if Bz != 2 {
		goto f9
	}
	mK = b0
	mL = b1
ga:
	BC = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(mL))), base.Ui32(mK)))
	m.StepsLeft = b - 1
	Fn3544(m, mF, bZ)
	a = m.M
	b = m.StepsLeft
bj:
	*(*int32)(unsafe.Add(a, uint32(e3)+104)) = Bx
	goto R
f9:
	mG = 1
	mH = mE + mG
	mI = e2 + int32(uint32(mH)>>3)&32764 - 256
	BB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mI)))))
	mJ = mG << (uint(mH) % 32)
	if BB&mJ != 0 {
		goto bj
	}
	mK = mJ
	mL = mI
	goto ga
gb:
	BM = 1
	*(*uint8)(unsafe.Add(a, uint32(bY)+28)) = uint8(BM)
	goto R
fP:
	m.StepsLeft = b - 1
	BI = Fn3617(m, Q)
	a = m.M
	b = m.StepsLeft
	if BI == 0 {
		goto gb
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	mP = BJ
	goto fQ
fL:
	e6 = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	BQ = *(*int32)(unsafe.Add(a, uint32(e6)+104))
	*(*int32)(unsafe.Add(a, uint32(e6)+104)) = 0
	BR = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	m.StepsLeft = b - 1
	Fn3546(m, BR, b3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e6)+104)) = BQ
	goto Q
gc:
	B1 = 1
	*(*uint8)(unsafe.Add(a, uint32(b2)+28)) = uint8(B1)
	goto Q
fM:
	m.StepsLeft = b - 1
	BX = Fn3617(m, R)
	a = m.M
	b = m.StepsLeft
	if BX == 0 {
		goto gc
	}
	BY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	mX = BY
	goto fN
fI:
	c0 = *(*int32)(unsafe.Add(a, uint32(b4)+32))
	m1 = *(*int32)(unsafe.Add(a, uint32(c0)+104))
	B5 = 0
	*(*int32)(unsafe.Add(a, uint32(c0)+104)) = B5
	aD = *(*int32)(unsafe.Add(a, uint32(b4)+32))
	B6 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+69)))
	B7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b6)))))
	if B7&b5 != 0 {
		goto at
	}
	if B6 != 2 {
		goto gd
	}
	m6 = b6
	m7 = b5
ge:
	B9 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(m6))), base.Ui32(m7)))
	if S != 0 {
		goto gf
	}
gg:
	m.StepsLeft = b - 1
	Fn5552(m, S, aD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c0)+104)) = m1
	goto k
at:
	*(*int32)(unsafe.Add(a, uint32(c0)+104)) = m1
	goto k
gd:
	m2 = 1
	m3 = m0 + m2
	m4 = e8 + int32(uint32(m3)>>3)&32764 - 256
	B8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(m4)))))
	m5 = m2 << (uint(m3) % 32)
	if B8&m5 != 0 {
		goto at
	}
	m6 = m4
	m7 = m5
	goto ge
gh:
	Cb = *(*int32)(unsafe.Add(a, uint32(e7)+32))
	*(*int32)(unsafe.Add(a, uint32(aD)+104)) = Cb
	m.StepsLeft = b - 1
	Fn5552(m, S, aD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+104)) = 0
	goto at
gf:
	Ca = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+24)))
	if Ca == 0 {
		goto gh
	}
	goto gg
gi:
	Cl = 1
	*(*uint8)(unsafe.Add(a, uint32(b4)+28)) = uint8(Cl)
	goto k
fJ:
	m.StepsLeft = b - 1
	Ch = Fn3617(m, T)
	a = m.M
	b = m.StepsLeft
	if Ch == 0 {
		goto gi
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(T)+4))
	nb = Ci
	goto fK
fF:
	fc = *(*int32)(unsafe.Add(a, uint32(b7)+32))
	Cq = *(*int32)(unsafe.Add(a, uint32(fc)+104))
	*(*int32)(unsafe.Add(a, uint32(fc)+104)) = 0
	Cr = *(*int32)(unsafe.Add(a, uint32(b7)+32))
	m.StepsLeft = b - 1
	Fn3547(m, Cr, b8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fc)+104)) = Cq
	goto P
gj:
	CB = 1
	*(*uint8)(unsafe.Add(a, uint32(b7)+28)) = uint8(CB)
	goto P
fG:
	m.StepsLeft = b - 1
	Cx = Fn3617(m, U)
	a = m.M
	b = m.StepsLeft
	if Cx == 0 {
		goto gj
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ni = Cy
	goto fH
fC:
	fe = *(*int32)(unsafe.Add(a, uint32(b9)+32))
	CF = *(*int32)(unsafe.Add(a, uint32(fe)+104))
	CG = 0
	*(*int32)(unsafe.Add(a, uint32(fe)+104)) = CG
	nn = *(*int32)(unsafe.Add(a, uint32(b9)+32))
	CH = int32(*(*uint8)(unsafe.Add(a, uint32(nn)+69)))
	CI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cc)))))
	if CI&cb != 0 {
		goto bk
	}
	if CH != 2 {
		goto gk
	}
	ns = cb
	nt = cc
gl:
	CK = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(nt))), base.Ui32(ns)))
	m.StepsLeft = b - 1
	Fn3549(m, nn, ca)
	a = m.M
	b = m.StepsLeft
bk:
	*(*int32)(unsafe.Add(a, uint32(fe)+104)) = CF
	goto O
gk:
	no = 1
	np = nm + no
	nq = fd + int32(uint32(np)>>3)&32764 - 256
	CJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nq)))))
	nr = no << (uint(np) % 32)
	if CJ&nr != 0 {
		goto bk
	}
	ns = nr
	nt = nq
	goto gl
gm:
	CU = 1
	*(*uint8)(unsafe.Add(a, uint32(b9)+28)) = uint8(CU)
	goto O
fD:
	m.StepsLeft = b - 1
	CQ = Fn3617(m, V)
	a = m.M
	b = m.StepsLeft
	if CQ == 0 {
		goto gm
	}
	CR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	nx = CR
	goto fE
fz:
	fg = *(*int32)(unsafe.Add(a, uint32(cd)+32))
	CY = *(*int32)(unsafe.Add(a, uint32(fg)+104))
	CZ = 0
	*(*int32)(unsafe.Add(a, uint32(fg)+104)) = CZ
	fh = *(*int32)(unsafe.Add(a, uint32(cd)+32))
	C0 = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+69)))
	C1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cf)))))
	if C1&ce != 0 {
		goto au
	}
	if C0 != 2 {
		goto gn
	}
	nG = ce
	nH = cf
gp:
	C3 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(nH))), base.Ui32(nG)))
	C4 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(C4)+72))
	if nI != 0 {
		goto gq
	}
gr:
	nJ = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32(nJ) < 2 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn3538(m, fh, nJ)
	a = m.M
	b = m.StepsLeft
au:
	*(*int32)(unsafe.Add(a, uint32(fg)+104)) = CY
	goto N
gn:
	nC = 1
	nD = nB + nC
	nE = ff + int32(uint32(nD)>>3)&32764 - 256
	C2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nE)))))
	nF = nC << (uint(nD) % 32)
	if C2&nF != 0 {
		goto au
	}
	nG = nF
	nH = nE
	goto gp
gq:
	m.StepsLeft = b - 1
	Fn3538(m, fh, nI)
	a = m.M
	b = m.StepsLeft
	goto gr
gs:
	De = 1
	*(*uint8)(unsafe.Add(a, uint32(cd)+28)) = uint8(De)
	goto N
fA:
	m.StepsLeft = b - 1
	Da = Fn3617(m, W)
	a = m.M
	b = m.StepsLeft
	if Da == 0 {
		goto gs
	}
	Db = *(*int32)(unsafe.Add(a, uint32(W)+4))
	nN = Db
	goto fB
fv:
	nR = nQ + 32
	goto fw
fx:
	nX = nW
	goto fy
a:
	fT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	pQ = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if base.B2i32(pQ == 0)|pR&1 != 0 {
		fZ = pR
		f0 = fT + 4
		goto bl
	}
	fU = fT
	fV = pQ
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ge = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(Ge+fV<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(fU)+4)) = fV - 1
	pS = fW & -1048576
	Gf = *(*int32)(unsafe.Add(a, uint32(pS)))
	if Gf == 0 {
		goto gu
	}
	Gg = *(*int32)(unsafe.Add(a, uint32(fW&-8-8)))
	pT = Gg & -4
gv:
	Gh = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Gh
	pU = 4
	m.StepsLeft = b - 1
	Fn3799(m, c+pU, fW)
	a = m.M
	b = m.StepsLeft
	fX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	pV = fX + pU
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	pW = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	if pW == 0 {
		fZ = fY
		f0 = pV
		goto bl
	}
	if fY&1 == 0 {
		fU = fX
		fV = pW
		goto gt
	}
	fZ = fY
	f0 = pV
bl:
	if fZ&1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = 0
	pX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	pY = 3
	Gi = *(*int32)(unsafe.Add(a, uint32(pX)+4092))
	if uint32(Gi-2) < uint32(pY) {
		goto gw
	}
	pZ = 1
gx:
	Gj = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(pX)+4024)), base.Ui32(pZ)))
	goto e
bI:
	cF = c + 4
	aG = l1 & -8
	pA = aG & -1048576
	FU = *(*int32)(unsafe.Add(a, uint32(pA)+32))
	pB = *(*int32)(unsafe.Add(a, uint32(FU)+12))
	if pB == 1 {
		goto bm
	}
	pC = int32(uint32(aG) >> 3)
	cG = int32(1) << (uint(pC) % 32)
	fQ = pA - -64
	cH = fQ + int32(uint32(aG)>>6)&16380 - 256
	FV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cH)))))
	if cG&FV != 0 {
		goto bm
	}
	pD = pC & 131071
	if int32(1)<<(uint(pB)%32)&12 != 0 {
		goto gy
	}
	F3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cH)))))
	if F3&cG != 0 {
		goto W
	}
	pM = 1
	pN = pD + pM
	F4 = 0
	F5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fQ+int32(uint32(pN)>>3)&32764-256)))))
	if int32(uint32(F5)>>(uint(pN)%32))&pM == F4 {
		goto W
	}
	F6 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cH))), base.Ui32(cG)))
	ah = *(*int32)(unsafe.Add(a, uint32(cF)+40))
	pO = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	F7 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if pO == F7 {
		goto gz
	}
	pP = pO
gA:
	Ga = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(Ga+pP<<2))) = aG | 7
	Gb = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = Gb + 1
W:
	Gd = 1
	*(*uint8)(unsafe.Add(a, uint32(cF)+27)) = uint8(Gd)
bm:
	goto a
bN:
	cB = c + 4
	cC = l1 & -8
	pl = cC & -1048576
	FB = *(*int32)(unsafe.Add(a, uint32(pl)+32))
	pm = *(*int32)(unsafe.Add(a, uint32(FB)+12))
	if pm == 1 {
		goto bn
	}
	pn = int32(uint32(cC) >> 3)
	cD = int32(1) << (uint(pn) % 32)
	fO = pl - -64
	cE = fO + int32(uint32(cC)>>6)&16380 - 256
	FC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cE)))))
	if cD&FC != 0 {
		goto bn
	}
	po = pn & 131071
	if int32(1)<<(uint(pm)%32)&12 != 0 {
		goto gB
	}
	FJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cE)))))
	if FJ&cD != 0 {
		goto X
	}
	pw = 1
	px = po + pw
	FK = 0
	FL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fO+int32(uint32(px)>>3)&32764-256)))))
	if int32(uint32(FL)>>(uint(px)%32))&pw == FK {
		goto X
	}
	FM = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cE))), base.Ui32(cD)))
	ag = *(*int32)(unsafe.Add(a, uint32(cB)+40))
	py = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	FN = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if py == FN {
		goto gC
	}
	pz = py
gD:
	FQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(FQ+pz<<2))) = cC | 7
	FR = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = FR + 1
X:
	FT = 1
	*(*uint8)(unsafe.Add(a, uint32(cB)+27)) = uint8(FT)
bn:
	goto a
bF:
	cz = c + 4
	cA = l1 & -8
	fK = cA & -1048576
	Fl = *(*int32)(unsafe.Add(a, uint32(fK)))
	if Fl != 0 {
		goto av
	}
	Fm = *(*int32)(unsafe.Add(a, uint32(fK)+32))
	pe = *(*int32)(unsafe.Add(a, uint32(Fm)+12))
	if pe == 1 {
		goto av
	}
	pf = int32(uint32(cA) >> 3)
	fL = int32(1) << (uint(pf) % 32)
	pg = fK - -64
	fM = pg + int32(uint32(cA)>>6)&16380 - 256
	Fn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fM)))))
	if fL&Fn != 0 {
		goto av
	}
	if int32(1)<<(uint(pe)%32)&12 != 0 {
		goto gE
	}
	Fq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fM)))))
	if Fq&fL != 0 {
		goto Y
	}
	ph = 1
	pi = pf&131071 + ph
	Fr = 0
	Fs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(pg+int32(uint32(pi)>>3)&32764-256)))))
	if int32(uint32(Fs)>>(uint(pi)%32))&ph == Fr {
		goto Y
	}
	Ft = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fM))), base.Ui32(fL)))
	af = *(*int32)(unsafe.Add(a, uint32(cz)+40))
	pj = *(*int32)(unsafe.Add(a, uint32(af)+4))
	Fu = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if pj == Fu {
		goto gF
	}
	pk = pj
gG:
	Fx = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(Fx+pk<<2))) = cA | 3
	Fy = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = Fy + 1
Y:
	FA = 1
	*(*uint8)(unsafe.Add(a, uint32(cz)+27)) = uint8(FA)
av:
	goto a
bM:
	cw = c + 4
	ad = l1 & -8
	fI = ad & -1048576
	E1 = *(*int32)(unsafe.Add(a, uint32(fI)+32))
	o0 = *(*int32)(unsafe.Add(a, uint32(E1)+12))
	if o0 == 1 {
		goto bo
	}
	o1 = int32(uint32(ad) >> 3)
	cx = int32(1) << (uint(o1) % 32)
	fJ = fI - -64
	cy = fJ + int32(uint32(ad)>>6)&16380 - 256
	E2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cy)))))
	if cx&E2 != 0 {
		goto bo
	}
	o2 = o1 & 131071
	if int32(1)<<(uint(o0)%32)&12 != 0 {
		goto gH
	}
	Fa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cy)))))
	if Fa&cx != 0 {
		goto l
	}
	pa = 1
	pb = o2 + pa
	Fb = 0
	Fc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fJ+int32(uint32(pb)>>3)&32764-256)))))
	if int32(uint32(Fc)>>(uint(pb)%32))&pa == Fb {
		goto l
	}
	Fd = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cy))), base.Ui32(cx)))
	ae = *(*int32)(unsafe.Add(a, uint32(cw)+40))
	pc = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	Fe = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if pc == Fe {
		goto gI
	}
	pd = pc
gJ:
	Fh = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(Fh+pd<<2))) = ad | 7
	Fi = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = Fi + 1
l:
	Fk = 1
	*(*uint8)(unsafe.Add(a, uint32(cw)+27)) = uint8(Fk)
bo:
	goto a
bG:
	cu = c + 4
	cv = l1 & -8
	oS = cv & -1048576
	EM = *(*int32)(unsafe.Add(a, uint32(oS)+32))
	oT = *(*int32)(unsafe.Add(a, uint32(EM)+12))
	if oT == 1 {
		goto bp
	}
	oU = int32(uint32(cv) >> 3)
	fF = int32(1) << (uint(oU) % 32)
	oV = oS - -64
	fG = oV + int32(uint32(cv)>>6)&16380 - 256
	EN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fG)))))
	if fF&EN != 0 {
		goto bp
	}
	if int32(1)<<(uint(oT)%32)&12 != 0 {
		goto gK
	}
	EQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fG)))))
	if EQ&fF != 0 {
		goto Z
	}
	oW = 1
	oX = oU&131071 + oW
	ER = 0
	ES = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(oV+int32(uint32(oX)>>3)&32764-256)))))
	if int32(uint32(ES)>>(uint(oX)%32))&oW == ER {
		goto Z
	}
	ET = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fG))), base.Ui32(fF)))
	ac = *(*int32)(unsafe.Add(a, uint32(cu)+40))
	oY = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	EU = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if oY == EU {
		goto gL
	}
	oZ = oY
gM:
	EX = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(EX+oZ<<2))) = cv | 4
	EY = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = EY + 1
Z:
	E0 = 1
	*(*uint8)(unsafe.Add(a, uint32(cu)+27)) = uint8(E0)
bp:
	goto a
bH:
	cq = c + 4
	cr = l1 & -8
	oD = cr & -1048576
	Et = *(*int32)(unsafe.Add(a, uint32(oD)+32))
	oE = *(*int32)(unsafe.Add(a, uint32(Et)+12))
	if oE == 1 {
		goto bq
	}
	oF = int32(uint32(cr) >> 3)
	cs = int32(1) << (uint(oF) % 32)
	fD = oD - -64
	ct = fD + int32(uint32(cr)>>6)&16380 - 256
	Eu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ct)))))
	if cs&Eu != 0 {
		goto bq
	}
	oG = oF & 131071
	if int32(1)<<(uint(oE)%32)&12 != 0 {
		goto gN
	}
	EB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ct)))))
	if EB&cs != 0 {
		goto aa
	}
	oO = 1
	oP = oG + oO
	EC = 0
	ED = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fD+int32(uint32(oP)>>3)&32764-256)))))
	if int32(uint32(ED)>>(uint(oP)%32))&oO == EC {
		goto aa
	}
	EE = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ct))), base.Ui32(cs)))
	ab = *(*int32)(unsafe.Add(a, uint32(cq)+40))
	oQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	EF = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if oQ == EF {
		goto gO
	}
	oR = oQ
gP:
	EI = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(EI+oR<<2))) = cr | 5
	EJ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = EJ + 1
aa:
	EL = 1
	*(*uint8)(unsafe.Add(a, uint32(cq)+27)) = uint8(EL)
bq:
	goto a
bK:
	co = c + 4
	cp = l1 & -8
	ov = cp & -1048576
	Ee = *(*int32)(unsafe.Add(a, uint32(ov)+32))
	ow = *(*int32)(unsafe.Add(a, uint32(Ee)+12))
	if ow == 1 {
		goto br
	}
	ox = int32(uint32(cp) >> 3)
	fA = int32(1) << (uint(ox) % 32)
	oy = ov - -64
	fB = oy + int32(uint32(cp)>>6)&16380 - 256
	Ef = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fB)))))
	if fA&Ef != 0 {
		goto br
	}
	if int32(1)<<(uint(ow)%32)&12 != 0 {
		goto gQ
	}
	Ei = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fB)))))
	if Ei&fA != 0 {
		goto ab
	}
	oz = 1
	oA = ox&131071 + oz
	Ej = 0
	Ek = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(oy+int32(uint32(oA)>>3)&32764-256)))))
	if int32(uint32(Ek)>>(uint(oA)%32))&oz == Ej {
		goto ab
	}
	El = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fB))), base.Ui32(fA)))
	aa = *(*int32)(unsafe.Add(a, uint32(co)+40))
	oB = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	Em = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if oB == Em {
		goto gR
	}
	oC = oB
gS:
	Ep = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Ep+oC<<2))) = cp | 7
	Eq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Eq + 1
ab:
	Es = 1
	*(*uint8)(unsafe.Add(a, uint32(co)+27)) = uint8(Es)
br:
	goto a
bE:
	cm = c + 4
	cn = l1 & -8
	fw = cn & -1048576
	DY = *(*int32)(unsafe.Add(a, uint32(fw)))
	if DY != 0 {
		goto aw
	}
	DZ = *(*int32)(unsafe.Add(a, uint32(fw)+32))
	oo = *(*int32)(unsafe.Add(a, uint32(DZ)+12))
	if oo == 1 {
		goto aw
	}
	op = int32(uint32(cn) >> 3)
	fx = int32(1) << (uint(op) % 32)
	oq = fw - -64
	fy = oq + int32(uint32(cn)>>6)&16380 - 256
	D0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fy)))))
	if fx&D0 != 0 {
		goto aw
	}
	if int32(1)<<(uint(oo)%32)&12 != 0 {
		goto gT
	}
	D3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fy)))))
	if D3&fx != 0 {
		goto ac
	}
	or = 1
	os = op&131071 + or
	D4 = 0
	D5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(oq+int32(uint32(os)>>3)&32764-256)))))
	if int32(uint32(D5)>>(uint(os)%32))&or == D4 {
		goto ac
	}
	D6 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fy))), base.Ui32(fx)))
	Z = *(*int32)(unsafe.Add(a, uint32(cm)+40))
	ot = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	D7 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if ot == D7 {
		goto gU
	}
	ou = ot
gV:
	Ea = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Ea+ou<<2))) = cn
	Eb = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = Eb + 1
ac:
	Ed = 1
	*(*uint8)(unsafe.Add(a, uint32(cm)+27)) = uint8(Ed)
aw:
	goto a
bL:
	ci = c + 4
	cj = l1 & -8
	n9 = cj & -1048576
	DF = *(*int32)(unsafe.Add(a, uint32(n9)+32))
	oa = *(*int32)(unsafe.Add(a, uint32(DF)+12))
	if oa == 1 {
		goto bs
	}
	ob = int32(uint32(cj) >> 3)
	ck = int32(1) << (uint(ob) % 32)
	fu = n9 - -64
	cl = fu + int32(uint32(cj)>>6)&16380 - 256
	DG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cl)))))
	if ck&DG != 0 {
		goto bs
	}
	oc = ob & 131071
	if int32(1)<<(uint(oa)%32)&12 != 0 {
		goto gW
	}
	DN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cl)))))
	if DN&ck != 0 {
		goto ad
	}
	ok = 1
	ol = oc + ok
	DO = 0
	DP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fu+int32(uint32(ol)>>3)&32764-256)))))
	if int32(uint32(DP)>>(uint(ol)%32))&ok == DO {
		goto ad
	}
	DQ = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cl))), base.Ui32(ck)))
	Y = *(*int32)(unsafe.Add(a, uint32(ci)+40))
	om = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	DR = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if om == DR {
		goto gX
	}
	on = om
gY:
	DU = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(DU+on<<2))) = cj | 7
	DV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = DV + 1
ad:
	DX = 1
	*(*uint8)(unsafe.Add(a, uint32(ci)+27)) = uint8(DX)
bs:
	goto a
bJ:
	cg = c + 4
	ch = l1 & -8
	n1 = ch & -1048576
	Dq = *(*int32)(unsafe.Add(a, uint32(n1)+32))
	n2 = *(*int32)(unsafe.Add(a, uint32(Dq)+12))
	if n2 == 1 {
		goto bt
	}
	n3 = int32(uint32(ch) >> 3)
	fr = int32(1) << (uint(n3) % 32)
	n4 = n1 - -64
	fs = n4 + int32(uint32(ch)>>6)&16380 - 256
	Dr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fs)))))
	if fr&Dr != 0 {
		goto bt
	}
	if int32(1)<<(uint(n2)%32)&12 != 0 {
		goto gZ
	}
	Du = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fs)))))
	if Du&fr != 0 {
		goto ae
	}
	n5 = 1
	n6 = n3&131071 + n5
	Dv = 0
	Dw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n4+int32(uint32(n6)>>3)&32764-256)))))
	if int32(uint32(Dw)>>(uint(n6)%32))&n5 == Dv {
		goto ae
	}
	Dx = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fs))), base.Ui32(fr)))
	X = *(*int32)(unsafe.Add(a, uint32(cg)+40))
	n7 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Dy = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if n7 == Dy {
		goto g0
	}
	n8 = n7
g1:
	DB = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(DB+n8<<2))) = ch | 7
	DC = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = DC + 1
ae:
	DE = 1
	*(*uint8)(unsafe.Add(a, uint32(cg)+27)) = uint8(DE)
bt:
	goto a
bC:
	Do = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-4096)+4)))
	Dp = *(*int32)(unsafe.Add(a, uint32(Do<<2)+uint32(_consts[9])))
	n0 = Dp
	goto bD
gZ:
	ft = *(*int32)(unsafe.Add(a, uint32(cg)+32))
	Ds = *(*int32)(unsafe.Add(a, uint32(ft)+104))
	*(*int32)(unsafe.Add(a, uint32(ft)+104)) = 0
	Dt = *(*int32)(unsafe.Add(a, uint32(cg)+32))
	m.StepsLeft = b - 1
	Fn3539(m, Dt, ch)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ft)+104)) = Ds
	goto ae
g2:
	DD = 1
	*(*uint8)(unsafe.Add(a, uint32(cg)+28)) = uint8(DD)
	goto ae
g0:
	m.StepsLeft = b - 1
	Dz = Fn3617(m, X)
	a = m.M
	b = m.StepsLeft
	if Dz == 0 {
		goto g2
	}
	DA = *(*int32)(unsafe.Add(a, uint32(X)+4))
	n8 = DA
	goto g1
gW:
	fv = *(*int32)(unsafe.Add(a, uint32(ci)+32))
	DH = *(*int32)(unsafe.Add(a, uint32(fv)+104))
	DI = 0
	*(*int32)(unsafe.Add(a, uint32(fv)+104)) = DI
	od = *(*int32)(unsafe.Add(a, uint32(ci)+32))
	DJ = int32(*(*uint8)(unsafe.Add(a, uint32(od)+69)))
	DK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cl)))))
	if DK&ck != 0 {
		goto bu
	}
	if DJ != 2 {
		goto g3
	}
	oi = ck
	oj = cl
g4:
	DM = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(oj))), base.Ui32(oi)))
	m.StepsLeft = b - 1
	Fn3541(m, od, cj)
	a = m.M
	b = m.StepsLeft
bu:
	*(*int32)(unsafe.Add(a, uint32(fv)+104)) = DH
	goto ad
g3:
	oe = 1
	of = oc + oe
	og = fu + int32(uint32(of)>>3)&32764 - 256
	DL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(og)))))
	oh = oe << (uint(of) % 32)
	if DL&oh != 0 {
		goto bu
	}
	oi = oh
	oj = og
	goto g4
g5:
	DW = 1
	*(*uint8)(unsafe.Add(a, uint32(ci)+28)) = uint8(DW)
	goto ad
gX:
	m.StepsLeft = b - 1
	DS = Fn3617(m, Y)
	a = m.M
	b = m.StepsLeft
	if DS == 0 {
		goto g5
	}
	DT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	on = DT
	goto gY
gT:
	fz = *(*int32)(unsafe.Add(a, uint32(cm)+32))
	D1 = *(*int32)(unsafe.Add(a, uint32(fz)+104))
	*(*int32)(unsafe.Add(a, uint32(fz)+104)) = 0
	D2 = *(*int32)(unsafe.Add(a, uint32(cm)+32))
	m.StepsLeft = b - 1
	Fn3538(m, D2, cn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fz)+104)) = D1
	goto ac
g6:
	Ec = 1
	*(*uint8)(unsafe.Add(a, uint32(cm)+28)) = uint8(Ec)
	goto ac
gU:
	m.StepsLeft = b - 1
	D8 = Fn3617(m, Z)
	a = m.M
	b = m.StepsLeft
	if D8 == 0 {
		goto g6
	}
	D9 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ou = D9
	goto gV
gQ:
	fC = *(*int32)(unsafe.Add(a, uint32(co)+32))
	Eg = *(*int32)(unsafe.Add(a, uint32(fC)+104))
	*(*int32)(unsafe.Add(a, uint32(fC)+104)) = 0
	Eh = *(*int32)(unsafe.Add(a, uint32(co)+32))
	m.StepsLeft = b - 1
	Fn3542(m, Eh, cp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fC)+104)) = Eg
	goto ab
g7:
	Er = 1
	*(*uint8)(unsafe.Add(a, uint32(co)+28)) = uint8(Er)
	goto ab
gR:
	m.StepsLeft = b - 1
	En = Fn3617(m, aa)
	a = m.M
	b = m.StepsLeft
	if En == 0 {
		goto g7
	}
	Eo = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	oC = Eo
	goto gS
gN:
	fE = *(*int32)(unsafe.Add(a, uint32(cq)+32))
	Ev = *(*int32)(unsafe.Add(a, uint32(fE)+104))
	Ew = 0
	*(*int32)(unsafe.Add(a, uint32(fE)+104)) = Ew
	oH = *(*int32)(unsafe.Add(a, uint32(cq)+32))
	Ex = int32(*(*uint8)(unsafe.Add(a, uint32(oH)+69)))
	Ey = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ct)))))
	if Ey&cs != 0 {
		goto bv
	}
	if Ex != 2 {
		goto g8
	}
	oM = cs
	oN = ct
g9:
	EA = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(oN))), base.Ui32(oM)))
	m.StepsLeft = b - 1
	Fn3544(m, oH, cr)
	a = m.M
	b = m.StepsLeft
bv:
	*(*int32)(unsafe.Add(a, uint32(fE)+104)) = Ev
	goto aa
g8:
	oI = 1
	oJ = oG + oI
	oK = fD + int32(uint32(oJ)>>3)&32764 - 256
	Ez = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(oK)))))
	oL = oI << (uint(oJ) % 32)
	if Ez&oL != 0 {
		goto bv
	}
	oM = oL
	oN = oK
	goto g9
ha:
	EK = 1
	*(*uint8)(unsafe.Add(a, uint32(cq)+28)) = uint8(EK)
	goto aa
gO:
	m.StepsLeft = b - 1
	EG = Fn3617(m, ab)
	a = m.M
	b = m.StepsLeft
	if EG == 0 {
		goto ha
	}
	EH = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	oR = EH
	goto gP
gK:
	fH = *(*int32)(unsafe.Add(a, uint32(cu)+32))
	EO = *(*int32)(unsafe.Add(a, uint32(fH)+104))
	*(*int32)(unsafe.Add(a, uint32(fH)+104)) = 0
	EP = *(*int32)(unsafe.Add(a, uint32(cu)+32))
	m.StepsLeft = b - 1
	Fn3546(m, EP, cv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fH)+104)) = EO
	goto Z
hb:
	EZ = 1
	*(*uint8)(unsafe.Add(a, uint32(cu)+28)) = uint8(EZ)
	goto Z
gL:
	m.StepsLeft = b - 1
	EV = Fn3617(m, ac)
	a = m.M
	b = m.StepsLeft
	if EV == 0 {
		goto hb
	}
	EW = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	oZ = EW
	goto gM
gH:
	c1 = *(*int32)(unsafe.Add(a, uint32(cw)+32))
	o3 = *(*int32)(unsafe.Add(a, uint32(c1)+104))
	E3 = 0
	*(*int32)(unsafe.Add(a, uint32(c1)+104)) = E3
	aF = *(*int32)(unsafe.Add(a, uint32(cw)+32))
	E4 = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+69)))
	E5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cy)))))
	if E5&cx != 0 {
		goto ax
	}
	if E4 != 2 {
		goto hc
	}
	o8 = cy
	o9 = cx
hd:
	E7 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(o8))), base.Ui32(o9)))
	if ad != 0 {
		goto he
	}
hf:
	m.StepsLeft = b - 1
	Fn5552(m, ad, aF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c1)+104)) = o3
	goto l
ax:
	*(*int32)(unsafe.Add(a, uint32(c1)+104)) = o3
	goto l
hc:
	o4 = 1
	o5 = o2 + o4
	o6 = fJ + int32(uint32(o5)>>3)&32764 - 256
	E6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o6)))))
	o7 = o4 << (uint(o5) % 32)
	if E6&o7 != 0 {
		goto ax
	}
	o8 = o6
	o9 = o7
	goto hd
hg:
	E9 = *(*int32)(unsafe.Add(a, uint32(fI)+32))
	*(*int32)(unsafe.Add(a, uint32(aF)+104)) = E9
	m.StepsLeft = b - 1
	Fn5552(m, ad, aF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF)+104)) = 0
	goto ax
he:
	E8 = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+24)))
	if E8 == 0 {
		goto hg
	}
	goto hf
hh:
	Fj = 1
	*(*uint8)(unsafe.Add(a, uint32(cw)+28)) = uint8(Fj)
	goto l
gI:
	m.StepsLeft = b - 1
	Ff = Fn3617(m, ae)
	a = m.M
	b = m.StepsLeft
	if Ff == 0 {
		goto hh
	}
	Fg = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	pd = Fg
	goto gJ
gE:
	fN = *(*int32)(unsafe.Add(a, uint32(cz)+32))
	Fo = *(*int32)(unsafe.Add(a, uint32(fN)+104))
	*(*int32)(unsafe.Add(a, uint32(fN)+104)) = 0
	Fp = *(*int32)(unsafe.Add(a, uint32(cz)+32))
	m.StepsLeft = b - 1
	Fn3547(m, Fp, cA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fN)+104)) = Fo
	goto Y
hi:
	Fz = 1
	*(*uint8)(unsafe.Add(a, uint32(cz)+28)) = uint8(Fz)
	goto Y
gF:
	m.StepsLeft = b - 1
	Fv = Fn3617(m, af)
	a = m.M
	b = m.StepsLeft
	if Fv == 0 {
		goto hi
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(af)+4))
	pk = Fw
	goto gG
gB:
	fP = *(*int32)(unsafe.Add(a, uint32(cB)+32))
	FD = *(*int32)(unsafe.Add(a, uint32(fP)+104))
	FE = 0
	*(*int32)(unsafe.Add(a, uint32(fP)+104)) = FE
	pp = *(*int32)(unsafe.Add(a, uint32(cB)+32))
	FF = int32(*(*uint8)(unsafe.Add(a, uint32(pp)+69)))
	FG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cE)))))
	if FG&cD != 0 {
		goto bw
	}
	if FF != 2 {
		goto hj
	}
	pu = cD
	pv = cE
hk:
	FI = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(pv))), base.Ui32(pu)))
	m.StepsLeft = b - 1
	Fn3549(m, pp, cC)
	a = m.M
	b = m.StepsLeft
bw:
	*(*int32)(unsafe.Add(a, uint32(fP)+104)) = FD
	goto X
hj:
	pq = 1
	pr = po + pq
	ps = fO + int32(uint32(pr)>>3)&32764 - 256
	FH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ps)))))
	pt = pq << (uint(pr) % 32)
	if FH&pt != 0 {
		goto bw
	}
	pu = pt
	pv = ps
	goto hk
hl:
	FS = 1
	*(*uint8)(unsafe.Add(a, uint32(cB)+28)) = uint8(FS)
	goto X
gC:
	m.StepsLeft = b - 1
	FO = Fn3617(m, ag)
	a = m.M
	b = m.StepsLeft
	if FO == 0 {
		goto hl
	}
	FP = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	pz = FP
	goto gD
gy:
	fR = *(*int32)(unsafe.Add(a, uint32(cF)+32))
	FW = *(*int32)(unsafe.Add(a, uint32(fR)+104))
	FX = 0
	*(*int32)(unsafe.Add(a, uint32(fR)+104)) = FX
	fS = *(*int32)(unsafe.Add(a, uint32(cF)+32))
	FY = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+69)))
	FZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cH)))))
	if FZ&cG != 0 {
		goto ay
	}
	if FY != 2 {
		goto hm
	}
	pI = cG
	pJ = cH
hn:
	F1 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(pJ))), base.Ui32(pI)))
	F2 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	pK = *(*int32)(unsafe.Add(a, uint32(F2)+72))
	if pK != 0 {
		goto ho
	}
hp:
	pL = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(pL) < 2 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn3538(m, fS, pL)
	a = m.M
	b = m.StepsLeft
ay:
	*(*int32)(unsafe.Add(a, uint32(fR)+104)) = FW
	goto W
hm:
	pE = 1
	pF = pD + pE
	pG = fQ + int32(uint32(pF)>>3)&32764 - 256
	F0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(pG)))))
	pH = pE << (uint(pF) % 32)
	if F0&pH != 0 {
		goto ay
	}
	pI = pH
	pJ = pG
	goto hn
ho:
	m.StepsLeft = b - 1
	Fn3538(m, fS, pK)
	a = m.M
	b = m.StepsLeft
	goto hp
hq:
	Gc = 1
	*(*uint8)(unsafe.Add(a, uint32(cF)+28)) = uint8(Gc)
	goto W
gz:
	m.StepsLeft = b - 1
	F8 = Fn3617(m, ah)
	a = m.M
	b = m.StepsLeft
	if F8 == 0 {
		goto hq
	}
	F9 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	pP = F9
	goto gA
gu:
	pT = pS + 32
	goto gv
gw:
	pZ = pY
	goto gx
}
func Fn3749(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bd, O, P, ar float64
	var as, g, c, at, dj, dk, be, dl, dm, dn, bf, o, do, dp, v, dq int32
	var bg, dr, bh, bi, bj, ds, bk, bl, bm, bn, bo, dt, du, dv, dw, dx int32
	var w, bp, dy, dz, bq, dA, x, br, dB, bs, dC, bt, bu, dD, y, dE int32
	var au, dF, dG, s, dH, k, bv, dI, dJ, dK, dL, dM, bw, z, dN, av int32
	var dO, Q, dP, dQ, bx, by, dR, dS, dT, dU, dV, d, dW, aw, dX, R int32
	var dY, bz, dZ, d0, bA, d1, d2, d3, d4, bB, d5, d6, d7, d8, d9, e int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ax, ej, ek, el, em, en, ay int32
	var bC, h, az, eo, bD, S, T, bE, ep, bF, bG, eq, bH, bI, aA, er int32
	var es, et, aB, j, eu, ev, l, ew, bJ, ex, p, ey, bK, A, ez, eA int32
	var eB, eC, bL, bM, aC, eD, eE, q, eF, U, aD, V, eG, B, C, eH int32
	var W, D, bN, r, aE, aF, eI, eJ, bO, eK, bP, bQ, bR, bS, bT, eL int32
	var eM, eN, eO, eP, aG, bU, eQ, eR, bV, aH, bW, X, eS, aI, bX, bY int32
	var eT, eU, eV, eW, eX, Y, eY, bZ, eZ, e0, E, Z, e1, b0, F, e2 int32
	var e3, e4, e5, b1, b2, b3, G, e6, e7, e8, e9, aJ, b4, b5, n, aK int32
	var fa, fb, fc, fd, fe, ff, fg, b6, fh, fi, fj, b7, b8, t, fk, fl int32
	var aL, aM, b9, aN, H, fm, fn, fo, fp, ca, aa, cb, cc, ab, cd, aO int32
	var I, fq, fr, fs, ft, ce, ac, cf, cg, ad, ch, aP, J, fu, fv, fw int32
	var fx, ci, ae, cj, ck, aQ, cl, aR, fy, fz, cm, fA, aS, fB, af, fC int32
	var cn, fD, aT, fE, K, fF, fG, f, fH, fI, fJ, fK, fL, fM, fN, aU int32
	var fO, fP, co, fQ, fR, cp, u, fS, L, fT, cq, fU, cr, cs, ct, fV int32
	var cu, cv, cw, cx, fW, cy, fX, fY, fZ, i, cz, aV, aW, f0, aX, f1 int32
	var cA, f2, f3, f4, f5, f6, N, f7, aY, f8, ag, f9, ga, gb, cB, cC int32
	var cD, cE, gc, ah, gd int32
	var ge, gf, cF, aZ, ai, gg, a0, cG, aj, cH, cI, a1, gh, gi, gj, gk int64
	var gl, gm, a2, cJ, ak, cK, cL, cM, gn, gp, gq, cN, cO, a3, a4, cP int64
	var a5, al, cQ, cR, cS, cT, gr, gs, gt, cU, cV, cW, cX, gu, gv, gw int64
	var gx, cY, cZ, c0, gy, gz, gA, c1, c2, a6, a7, c3, a8, am, c4, c5 int64
	var c6, c7, gB, gC, gD, c8, a9, an, gE, ba, c9, ao, da, db, bb, gF int64
	var gG, dc, gH, dd, gI, gJ, de, ap, df, dg, dh, gK, gL, gM, gN, bc int64
	var di, aq int64
	_, _, _, _, _, _, _, _, _, _, _, _ = dq, dI, dM, eh, eC, e5, e9, fN, fT, f1, f2, f6
	bd = float64(0)
	as = m.G0
	g = as + -64
	m.G0 = g
	c = l0 + 144
	at = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if at == 0 {
		goto h
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(dj+at-1))))
	if dk != 0 {
		goto h
	}
	be = at
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	bf = 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(dn+be-bf))))
	*(*uint8)(unsafe.Add(a, uint32(dl+dm))) = uint8(o)
	do = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = do + bf
	dp = m.G0
	v = dp - 16
	m.G0 = v
	m.StepsLeft = b - 1
	dq = Fn914(m, 25349928, v)
	a = m.M
	b = m.StepsLeft
	if uint32(o) < 127 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn10874(m, o, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dx = m.G0
	w = dx - 16
	m.G0 = w
	switch int32(-43) {
	case 0:
		goto J
	case 1:
		s = 128
		goto i
	default:
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bp != 0 {
		goto K
	}
	bq = 127
L:
	dA = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	x = dA
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(x) {
		goto N
	}
	br = x << 4
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[28]))))
	if dB == bq {
		s = x
		goto i
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[29]))))
	if bs != 127 {
		x = bs
		goto M
	}
	m.StepsLeft = b - 1
	dC = Fn3719(m, 23)
	a = m.M
	b = m.StepsLeft
	bt = 66
	bu = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bu == 0 {
		au = bt
		goto t
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(dD+bu-1))))
	if base.B2i32(y == 0)|base.B2i32(y == 127) != 0 {
		au = bt
		goto t
	}
	if 127 <= uint32(y) {
		goto O
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(y<<4)+uint32(_consts[30]))))
	au = dE
t:
	m.StepsLeft = b - 1
	dF = Fn3719(m, au)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(w))) = dC
	m.StepsLeft = b - 1
	dG = Fn10873(m, 8451942, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = dG
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	du = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	dv = 128
	*(*uint8)(unsafe.Add(a, uint32(dt+du))) = uint8(dv)
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = dw + 1
	goto h
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if bo != 0 {
		be = bo
		goto H
	}
	goto P
R:
	bn = 0
	m.StepsLeft = b - 1
	Fn10874(m, bn, bn)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bm = 0
	m.StepsLeft = b - 1
	Fn10874(m, bm, bm)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ge = int64(*(*int32)(unsafe.Add(a, uint32(v)+8)))
	gf = *(*int64)(unsafe.Add(a, uint32(v)))
	cF = ge + gf*1000000000
	bg = c - -64 + o<<3
	aZ = *(*int64)(unsafe.Add(a, uint32(bg)))
	if uint64(cF) < uint64(aZ) {
		goto T
	}
	ai = cF
U:
	if o != 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = ai
	bi = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bi == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = bi - 1
	gg = *(*int64)(unsafe.Add(a, uint32(c)+64))
	a0 = gg
W:
	cG = 9223372036854775807
	aj = ai - a0
	if uint64(cG) <= uint64(aj) {
		goto X
	}
	cH = aj
Y:
	if 0 < aj {
		goto Z
	}
	cI = aj
aa:
	if uint64(a0) < uint64(ai) {
		goto ab
	}
	a1 = cI
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bj != 0 {
		goto ad
	}
ae:
	*(*int64)(unsafe.Add(a, uint32(bg))) = 0
	bl = c + o<<3
	gi = *(*int64)(unsafe.Add(a, uint32(bl)+1104))
	*(*int64)(unsafe.Add(a, uint32(bl)+1104)) = gi + a1
	m.G0 = v + 16
	goto Q
T:
	dr = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(dr)
	ai = aZ
	goto U
V:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bh == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = bh - 1
	a0 = aZ
	goto W
X:
	cH = cG
	goto Y
Z:
	cI = int64(-9223372036854775807 - 1)
	goto aa
ab:
	a1 = cH
	goto ac
ad:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bk = ds + bj*2176 + o<<3 - 2072
	gh = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(bk))) = gh + a1
	goto ae
af:
	dH = m.G0
	k = dH - 16
	m.G0 = k
	bv = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bv == 0 {
		goto ag
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK+bv-1))))
	m.StepsLeft = b - 1
	dM = Fn914(m, 25349928, k)
	a = m.M
	b = m.StepsLeft
	gl = int64(*(*int32)(unsafe.Add(a, uint32(k)+8)))
	gm = *(*int64)(unsafe.Add(a, uint32(k)))
	a2 = gl + gm*1000000000
	bw = 127
	z = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dL == bw {
		goto ah
	}
	if z == 0 {
		bx = bw
		goto u
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(dN+z-1))))
	if 127 <= uint32(av) {
		bx = av
		goto u
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(c - -64 + av<<3)))
	if uint64(cJ) <= uint64(a2) {
		goto ai
	}
	dO = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(dO)
	Q = z
	ak = cJ
j:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(dP+Q))) = uint8(s)
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = dQ + 1
	if 127 <= uint32(s) {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(c+s<<3)+64)) = ak
	m.G0 = k + 16
	by = 0
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = by
	dR = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(dR)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(g))) = 9223372036854775807
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if dS != 0 {
		goto ak
	}
b:
	cE = 0
	gc = m.G0
	ah = gc - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(ah))) = cE
	m.StepsLeft = b - 1
	gd = Fn10873(m, 8584077, ah)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = gd
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn10874(m, x, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = w + 16
	goto af
J:
	s = 127
	goto i
K:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy+bp-1))))
	bq = dz
	goto L
O:
	m.StepsLeft = b - 1
	Fn10874(m, y, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn10874(m, s, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn10874(m, bx, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	dI = Fn914(m, 25349928, k)
	a = m.M
	b = m.StepsLeft
	gj = int64(*(*int32)(unsafe.Add(a, uint32(k)+8)))
	gk = *(*int64)(unsafe.Add(a, uint32(k)))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	Q = dJ
	ak = gj + gk*1000000000
	goto j
ah:
	Q = z
	ak = a2
	goto j
ai:
	Q = z
	ak = a2
	goto j
f:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if fF != 0 {
		goto al
	}
	goto b
v:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	switch fA {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		ar = bd
		goto l
	default:
		goto f
	}
ak:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+85)))
	if dV != 0 {
		goto ao
	}
	d = g
ap:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	switch dW {
	case 0:
		goto aq
	case 1:
		goto ar
	case 2:
		P = bd
	default:
		goto f
	}
m:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if d8 != 0 {
		goto as
	}
	goto b
w:
	if bA == 0 {
		P = O
		goto m
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2837)))
	if d1&1 == 0 {
		P = O
		goto m
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[31]))
	if d2 == 0 {
		goto e
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[32]))
	if d3 == 0 {
		goto e
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[33]))
	if d4 == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, _consts[34]))
	if bB == 0 {
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[35]))
	d6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d5)))))
	if d6 < 3 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2034(m, 25927184, bB, 3, 8520929, 0)
	a = m.M
	b = m.StepsLeft
e:
	d7 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+43)) = uint8(d7)
	P = O
	goto m
ar:
	cT = *(*int64)(unsafe.Add(a, uint32(d)+16))
	gr = *(*int64)(unsafe.Add(a, uint32(d)))
	O = base.F64_div(base.F64_convert_i64_s(cT-gr), base.F64_convert_i64_s(cT))
	bA = 1
	goto w
aq:
	aw = as + -16
	dX = m.G0
	R = dX - 16
	m.G0 = R
	dY = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	bz = Fn918(m, dY, 1, R+8)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = 0
	cK = *(*int64)(unsafe.Add(a, uint32(R)+8))
	cL = 1000000000
	cM = base.I64_div_u_s(cK, cL)
	*(*int64)(unsafe.Add(a, uint32(aw))) = cM
	gn = cK - cM*cL
	*(*uint32)(unsafe.Add(a, uint32(aw)+8)) = uint32(gn)
au:
	m.G0 = R + 16
	gp = int64(*(*int32)(unsafe.Add(a, uint32(g)+56)))
	gq = *(*int64)(unsafe.Add(a, uint32(g)+48))
	cN = gp + gq*1000000000
	cO = *(*int64)(unsafe.Add(a, uint32(d)+24))
	a3 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	a4 = cO - a3
	if uint64(a4) <= uint64(cO) {
		goto av
	}
	cP = 0
aw:
	if 0 < a3 {
		goto ax
	}
	a5 = a4
ay:
	al = cN - a5
	if 9223372036854775807 <= uint64(al) {
		goto az
	}
	cQ = al
aA:
	if 0 < al {
		goto aB
	}
	cR = al
aC:
	if uint64(a5) < uint64(cN) {
		goto aD
	}
	cS = cR
aE:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	O = base.F64_div(base.F64_convert_i64_s(cS), base.F64_convert_i64_s(a3))
	bA = base.B2i32(d0 != 2)
	goto w
ao:
	d = l1
	goto ap
at:
	dZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(dZ+40))) = bz
	goto au
av:
	cP = a4
	goto aw
ax:
	a5 = cP
	goto ay
az:
	cQ = 9223372036854775807
	goto aA
aB:
	cR = int64(-9223372036854775807 - 1)
	goto aC
aD:
	cS = cQ
	goto aE
as:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	e = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(e)+32))
	eb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ea)+uint32(_consts[37])))))
	if eb == 0 {
		goto c
	}
	ec = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+84)) = uint8(ec)
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if 5 <= uint32(ed) {
		goto k
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+52))
	m.StepsLeft = b - 1
	eh = m.T0[eg].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ee
	ei = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(ei)
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(ax)
	ej = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+25)) = uint16(ej)
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25400952
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if ek == ax {
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em)+85)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+3552))
	bC = 0
	if en|base.B2i32(ay == bC) == bC {
		goto aF
	}
	aB = ay
aG:
	if aB == 0 {
		goto c
	}
	j = aB
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if eu == 0 {
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	l = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l)+84)))
	if ew != 6 {
		goto c
	}
	bJ = 0
	ex = m.G0
	p = ex - 16
	m.G0 = p
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l)+85)))
	if ey == bJ {
		goto aI
	}
	aC = 1
	eD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aC<<(uint(eD)%32)&12 == 0 {
		n = aC
		goto a
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l)+28)))
	if eE == 2 {
		goto aJ
	}
	goto f
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if fc == 0 {
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	m.StepsLeft = b - 1
	ff = Fn3502(m, fe, d, 1)
	a = m.M
	b = m.StepsLeft
	if ff == 0 {
		goto v
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if fg != 0 {
		goto aK
	}
	goto b
aF:
	h = ay
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)+1840))
	if az != 0 {
		goto aM
	}
	bH = 0
aN:
	*(*int64)(unsafe.Add(a, uint32(h)+1844)) = 0
	m.StepsLeft = b - 1
	Fn1062(m, bH)
	a = m.M
	b = m.StepsLeft
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(h)+1848)) = bI
	*(*int32)(unsafe.Add(a, uint32(h)+1840)) = bI
	gs = *(*int64)(unsafe.Add(a, uint32(h)+1832))
	*(*int64)(unsafe.Add(a, uint32(h)+1832)) = gs&-256 + 286
	aA = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if aA != 0 {
		goto aO
	}
aP:
	et = *(*int32)(unsafe.Add(a, uint32(l0)+3552))
	aB = et
	goto aG
aM:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1832)))
	bD = int32(1) << (uint(32-eo) % 32)
	S = az + bD<<2 + 16
	T = az
	bE = bD
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(ep) < 2 {
		goto x
	}
	bF = *(*int32)(unsafe.Add(a, uint32(S-12)))
	if S == bF {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, bF)
	a = m.M
	b = m.StepsLeft
x:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	bG = bE - 1
	if bG != 0 {
		S = S + 24
		T = T + 4
		bE = bG
		goto aQ
	}
	eq = *(*int32)(unsafe.Add(a, uint32(h)+1840))
	bH = eq
	goto aN
aO:
	er = *(*int32)(unsafe.Add(a, uint32(h)+196))
	es = *(*int32)(unsafe.Add(a, uint32(aA)+196))
	if er == es {
		h = aA
		goto aL
	}
	goto aP
a:
	m.G0 = p + 16
	if n == 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if aK == 0 {
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aK)+196))
	fb = *(*int32)(unsafe.Add(a, uint32(j)+196))
	if fa == fb {
		j = aK
		goto aH
	}
	goto c
y:
	n = 1
	goto a
n:
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+1744))
	if b0 == 0 {
		goto z
	}
	F = b0
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)+20))))
	if e2&255 != 0 {
		goto aS
	}
aT:
	b1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if b1&1 != 0 {
		goto z
	}
	b2 = b1 & -2
	if b2 != 0 {
		F = b2
		goto aR
	}
z:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+1748))
	if b3 == 0 {
		goto y
	}
	G = b3
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+20))))
	if e6&255 != 0 {
		goto aV
	}
aW:
	aJ = 1
	b4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if b4&aJ != 0 {
		n = aJ
		goto a
	}
	b5 = b4 & -2
	if b5 != 0 {
		G = b5
		goto aU
	}
	n = aJ
	goto a
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(j)+1740))
	if bK == 0 {
		goto n
	}
	A = bK
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+20))))
	if ez&255 != 0 {
		goto aY
	}
aZ:
	bL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if bL&1 != 0 {
		goto n
	}
	bM = bL & -2
	if bM != 0 {
		A = bM
		goto aX
	}
	goto n
aY:
	eA = *(*int32)(unsafe.Add(a, uint32(A)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+32))
	m.StepsLeft = b - 1
	eC = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, A, l)
	a = m.M
	b = m.StepsLeft
	goto aZ
aJ:
	q = *(*int32)(unsafe.Add(a, uint32(j)+1840))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1832)))
	if q != 0 {
		goto a0
	}
	U = 0
a1:
	aD = q + U<<2
	V = aD + U*24
	if q == 0 {
		W = bJ
		D = aD
		goto o
	}
	eG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1 < uint32(eG) {
		goto a2
	}
	B = q + 4
	C = U<<2 + q + 24
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(V) <= uint32(C) {
		W = B
		D = C
		goto o
	}
	eH = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(eH) < 2 {
		B = B + 4
		C = C + 24
		goto a3
	}
	W = B
	D = C
o:
	if D == V {
		n = aC
		goto a
	}
	bN = W
	r = D
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = aE & -1048576
	eI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if eI != 0 {
		goto p
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aF)+32))
	bO = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+69)))
	if eK == 2 {
		goto a5
	}
	bP = base.B2i32(bO == 3)
a6:
	if bP != 1 {
		goto p
	}
	bQ = int32(uint32(aE) >> 3)
	bR = int32(1) << (uint(bQ) % 32)
	bS = aF - -64
	bT = bS + int32(uint32(aE)>>6)&16380 - 256
	eL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bT)))))
	if bR&eL != 0 {
		goto p
	}
	eM = 0
	eN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bT)))))
	if eN&bR == eM {
		goto a7
	}
	eO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	X = eO
q:
	gt = *(*int64)(unsafe.Add(a, uint32(d)))
	cU = gt - base.I64_extend_i32_u(X+1)
	*(*int64)(unsafe.Add(a, uint32(d))) = cU
	if 0 < cU {
		goto A
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if eS&1 != 0 {
		goto A
	}
	aI = 0
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if bX == 1 {
		n = aI
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bY == 0 {
		goto B
	}
	eT = 0
	eU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bY)))))
	if eU == eT {
		goto B
	}
	eV = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(eV)
B:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if eW != 0 {
		n = aI
		goto a
	}
	if bX == 0 {
		goto a8
	}
a9:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1000
A:
	E = r + 24
	Z = bN + 4
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(V) <= uint32(E) {
		goto bb
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(e1) < 2 {
		E = E + 24
		Z = Z + 4
		goto ba
	}
bb:
	if E != V {
		bN = Z
		r = E
		goto a4
	}
	goto y
a0:
	U = int32(1) << (uint(32-eF) % 32)
	goto a1
a2:
	W = q
	D = aD
	goto o
C:
	if aH == 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn3555(m, l, r+4, bW)
	a = m.M
	b = m.StepsLeft
	X = aH
	goto q
a7:
	aG = 1
	bU = bQ&131071 + aG
	eQ = 0
	eR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bS+int32(uint32(bU)>>3)&32764-256)))))
	bV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if int32(uint32(eR)>>(uint(bU)%32))&aG == eQ {
		X = bV
		goto q
	}
	aH = bV
	bW = aG
	goto C
p:
	eP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aH = eP
	bW = 2
	goto C
a5:
	bP = base.B2i32(int32(1)<<(uint(bO)%32)&140 != 0)
	goto a6
bc:
	X = 0
	goto q
a8:
	eX = m.G0
	Y = eX - 16
	m.G0 = Y
	eY = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	bZ = Fn918(m, eY, 1, Y+8)
	a = m.M
	b = m.StepsLeft
	if bZ != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	cV = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	cW = 1000000000
	cX = base.I64_div_u_s(cV, cW)
	*(*int64)(unsafe.Add(a, uint32(p))) = cX
	gu = cV - cX*cW
	*(*uint32)(unsafe.Add(a, uint32(p)+8)) = uint32(gu)
be:
	m.G0 = Y + 16
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if e0 != 0 {
		goto f
	}
	gv = *(*int64)(unsafe.Add(a, uint32(d)+24))
	gw = int64(*(*int32)(unsafe.Add(a, uint32(p)+8)))
	gx = *(*int64)(unsafe.Add(a, uint32(p)))
	if uint64(gv) <= uint64(gw+gx*1000000000) {
		n = aI
		goto a
	}
	goto a9
bd:
	eZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(eZ+40))) = bZ
	goto be
aS:
	e3 = *(*int32)(unsafe.Add(a, uint32(F)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+32))
	m.StepsLeft = b - 1
	e5 = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, F, l)
	a = m.M
	b = m.StepsLeft
	goto aT
aV:
	e7 = *(*int32)(unsafe.Add(a, uint32(G)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+32))
	m.StepsLeft = b - 1
	e9 = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, G, l)
	a = m.M
	b = m.StepsLeft
	goto aW
aK:
	b6 = 1
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi)+84)))
	if fj == 6 {
		K = b6
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+3552))
	if b7 == 0 {
		K = b6
		goto d
	}
	b8 = 0
	t = b7
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if fk != 0 {
		goto bg
	}
	goto b
bh:
	cm = 1
	if cl&cm != 0 {
		goto c
	}
	K = cm
	goto d
r:
	cd = *(*int32)(unsafe.Add(a, uint32(t)+1744))
	if cd == 0 {
		ad = ab
		goto D
	}
	aO = ab
	I = cd
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)+20))))
	if fq&255 != 0 {
		goto bj
	}
	ac = aO
bk:
	cf = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if cf&1 != 0 {
		ad = ac
		goto D
	}
	cg = cf & -2
	if cg != 0 {
		aO = ac
		I = cg
		goto bi
	}
	ad = ac
D:
	ch = *(*int32)(unsafe.Add(a, uint32(t)+1748))
	if ch == 0 {
		aQ = ad
		goto E
	}
	aP = ad
	J = ch
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+20))))
	if fu&255 != 0 {
		goto bm
	}
	ae = aP
bn:
	cj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if cj&1 != 0 {
		aQ = ae
		goto E
	}
	ck = cj & -2
	if ck != 0 {
		aP = ae
		J = ck
		goto bl
	}
	aQ = ae
E:
	cl = aQ | b8
	aR = *(*int32)(unsafe.Add(a, uint32(t)+192))
	if aR != 0 {
		goto bo
	}
bp:
	goto bh
bg:
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	aL = *(*int32)(unsafe.Add(a, uint32(fl)))
	aM = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+1740))
	if b9 == aM {
		ab = aM
		goto r
	}
	aN = aM
	H = b9
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+20))))
	if fm&255 != 0 {
		goto br
	}
	aa = aN
bs:
	cb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if cb&1 != 0 {
		ab = aa
		goto r
	}
	cc = cb & -2
	if cc != 0 {
		aN = aa
		H = cc
		goto bq
	}
	ab = aa
	goto r
br:
	fn = *(*int32)(unsafe.Add(a, uint32(H)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+32))
	m.StepsLeft = b - 1
	fp = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, H, aL)
	a = m.M
	b = m.StepsLeft
	if fp != 0 {
		goto bt
	}
	ca = aN
bu:
	aa = ca
	goto bs
bt:
	ca = 1
	goto bu
bj:
	fr = *(*int32)(unsafe.Add(a, uint32(I)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+32))
	m.StepsLeft = b - 1
	ft = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, I, aL)
	a = m.M
	b = m.StepsLeft
	if ft != 0 {
		goto bv
	}
	ce = aO
bw:
	ac = ce
	goto bk
bv:
	ce = 1
	goto bw
bm:
	fv = *(*int32)(unsafe.Add(a, uint32(J)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+32))
	m.StepsLeft = b - 1
	fx = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, J, aL)
	a = m.M
	b = m.StepsLeft
	if fx != 0 {
		goto bx
	}
	ci = aP
by:
	ae = ci
	goto bn
bx:
	ci = 1
	goto by
bo:
	fy = *(*int32)(unsafe.Add(a, uint32(t)+196))
	fz = *(*int32)(unsafe.Add(a, uint32(aR)+196))
	if fy == fz {
		b8 = cl
		t = aR
		goto bf
	}
	goto bp
l:
	aT = 0
	if base.F64_gt(base.F64_sub(ar, P), float64(0.8)) == aT {
		K = aT
		goto d
	}
	fE = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2837)) = uint8(fE)
	K = aT
	goto d
an:
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	gB = *(*int64)(unsafe.Add(a, uint32(d)))
	ar = base.F64_div(base.F64_convert_i64_s(c7-gB), base.F64_convert_i64_s(c7))
	goto l
am:
	aS = as + -16
	fB = m.G0
	af = fB - 16
	m.G0 = af
	fC = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	cn = Fn918(m, fC, 1, af+8)
	a = m.M
	b = m.StepsLeft
	if cn != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = 0
	cY = *(*int64)(unsafe.Add(a, uint32(af)+8))
	cZ = 1000000000
	c0 = base.I64_div_u_s(cY, cZ)
	*(*int64)(unsafe.Add(a, uint32(aS))) = c0
	gy = cY - c0*cZ
	*(*uint32)(unsafe.Add(a, uint32(aS)+8)) = uint32(gy)
bA:
	m.G0 = af + 16
	gz = int64(*(*int32)(unsafe.Add(a, uint32(g)+56)))
	gA = *(*int64)(unsafe.Add(a, uint32(g)+48))
	c1 = gz + gA*1000000000
	c2 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	a7 = c2 - a6
	if uint64(a7) <= uint64(c2) {
		goto bB
	}
	c3 = 0
bC:
	if 0 < a6 {
		goto bD
	}
	a8 = a7
bE:
	am = c1 - a8
	if 9223372036854775807 <= uint64(am) {
		goto bF
	}
	c4 = am
bG:
	if 0 < am {
		goto bH
	}
	c5 = am
bI:
	if uint64(a8) < uint64(c1) {
		goto bJ
	}
	c6 = c5
bK:
	ar = base.F64_div(base.F64_convert_i64_s(c6), base.F64_convert_i64_s(a6))
	goto l
bz:
	fD = m.G1
	*(*int32)(unsafe.Add(a, uint32(fD+40))) = cn
	goto bA
bB:
	c3 = a7
	goto bC
bD:
	a8 = c3
	goto bE
bF:
	c4 = 9223372036854775807
	goto bG
bH:
	c5 = int64(-9223372036854775807 - 1)
	goto bI
bJ:
	c6 = c4
	goto bK
al:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	f = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+84)))
	if fH != 2 {
		goto bL
	}
bM:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	if 3 <= uint32(fP) {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if co != 0 {
		goto bN
	}
	cp = 127
bO:
	u = cp & 255
	fS = m.G0
	L = fS - 16
	m.G0 = L
	m.StepsLeft = b - 1
	fT = Fn914(m, 25349928, L)
	a = m.M
	b = m.StepsLeft
	if uint32(u) < 127 {
		goto bP
	}
	m.StepsLeft = b - 1
	Fn10874(m, u, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	fI = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+84)) = uint8(fI)
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if 5 <= uint32(fJ) {
		goto k
	}
	fK = *(*int32)(unsafe.Add(a, uint32(f)+32))
	fL = *(*int32)(unsafe.Add(a, uint32(f)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+52))
	m.StepsLeft = b - 1
	fN = m.T0[fM].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = fK
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aU)
	fO = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+25)) = uint16(fO)
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25400680
	goto bM
bN:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(fQ+co-1))))
	cp = fR
	goto bO
bQ:
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if fW != 0 {
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	if cy == 0 {
		goto g
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX+cy-1))))
	if fY != 128 {
		goto g
	}
	fZ = m.G0
	i = fZ - 16
	m.G0 = i
	cz = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if cz != 0 {
		goto bR
	}
	cC = 0
	m.StepsLeft = b - 1
	Fn10874(m, cC, cC)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	cx = 0
	m.StepsLeft = b - 1
	Fn10874(m, cx, cx)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	cw = 0
	m.StepsLeft = b - 1
	Fn10874(m, cw, cw)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	gC = int64(*(*int32)(unsafe.Add(a, uint32(L)+8)))
	gD = *(*int64)(unsafe.Add(a, uint32(L)))
	c8 = gC + gD*1000000000
	cq = c - -64 + u<<3
	a9 = *(*int64)(unsafe.Add(a, uint32(cq)))
	if uint64(c8) < uint64(a9) {
		goto bU
	}
	an = c8
bV:
	if u != 0 {
		goto bW
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = an
	cs = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cs == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = cs - 1
	gE = *(*int64)(unsafe.Add(a, uint32(c)+64))
	ba = gE
bX:
	c9 = 9223372036854775807
	ao = an - ba
	if uint64(c9) <= uint64(ao) {
		goto bY
	}
	da = ao
bZ:
	if 0 < ao {
		goto b0
	}
	db = ao
b1:
	if uint64(ba) < uint64(an) {
		goto b2
	}
	bb = db
b3:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ct != 0 {
		goto b4
	}
b5:
	*(*int64)(unsafe.Add(a, uint32(cq))) = 0
	cv = c + u<<3
	gG = *(*int64)(unsafe.Add(a, uint32(cv)+1104))
	*(*int64)(unsafe.Add(a, uint32(cv)+1104)) = gG + bb
	m.G0 = L + 16
	goto bQ
bU:
	fU = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(fU)
	an = a9
	goto bV
bW:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cr == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = cr - 1
	ba = a9
	goto bX
bY:
	da = c9
	goto bZ
b0:
	db = int64(-9223372036854775807 - 1)
	goto b1
b2:
	bb = da
	goto b3
b4:
	fV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cu = fV + ct*2176 + u<<3 - 2072
	gF = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(cu))) = gF + bb
	goto b5
g:
	m.G0 = g - -64
	m.StepsLeft = b
	return K
F:
	m.StepsLeft = b - 1
	Fn10874(m, cD, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	aV = cz - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = aV
	if aV == 0 {
		goto G
	}
	aW = aV
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f0+aW-1))))
	if uint32((aX-127)&255) < 2 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = aW - 1
	if aX != 0 {
		goto b7
	}
	dc = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	f1 = Fn914(m, 25349928, i)
	a = m.M
	b = m.StepsLeft
	gH = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	dd = 9223372036854775807
	gI = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
	gJ = *(*int64)(unsafe.Add(a, uint32(i)))
	de = gI + gJ*1000000000
	ap = de - dc
	if uint64(dd) <= uint64(ap) {
		goto b8
	}
	df = ap
b9:
	if 0 < ap {
		goto ca
	}
	dg = ap
cb:
	if uint64(dc) < uint64(de) {
		goto cc
	}
	dh = dg
cd:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = gH + dh
	cA = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cA == 0 {
		goto ce
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4+cA-1))))
	m.StepsLeft = b - 1
	f6 = Fn914(m, 25349928, i)
	a = m.M
	b = m.StepsLeft
	gM = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
	gN = *(*int64)(unsafe.Add(a, uint32(i)))
	bc = gM + gN*1000000000
	N = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if f5 == 127 {
		goto cf
	}
	if N == 0 {
		goto cg
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f7+N-1))))
	if 127 <= uint32(aY) {
		cD = aY
		goto F
	}
	di = *(*int64)(unsafe.Add(a, uint32(c - -64 + aY<<3)))
	if uint64(di) <= uint64(bc) {
		goto ch
	}
	f8 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(f8)
	ag = N
	aq = di
s:
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	ga = 0
	*(*uint8)(unsafe.Add(a, uint32(f9+ag))) = uint8(ga)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aq
	gb = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = gb + 1
ci:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if cB != 0 {
		aW = cB
		goto b6
	}
G:
	m.G0 = i + 16
	goto g
b7:
	m.StepsLeft = b - 1
	Fn3730(m, c, aX)
	a = m.M
	b = m.StepsLeft
	goto ci
b8:
	df = dd
	goto b9
ca:
	dg = int64(-9223372036854775807 - 1)
	goto cb
cc:
	dh = df
	goto cd
ce:
	m.StepsLeft = b - 1
	f2 = Fn914(m, 25349928, i)
	a = m.M
	b = m.StepsLeft
	gK = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
	gL = *(*int64)(unsafe.Add(a, uint32(i)))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	ag = f3
	aq = gK + gL*1000000000
	goto s
cf:
	ag = N
	aq = bc
	goto s
cg:
	cD = 127
	goto F
ch:
	ag = N
	aq = bc
	goto s
}
func Fn4271(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var B, g, h, C, ah, Z, aG, by, bz, aH, aI, aa, ab, aJ, ac, bA int32
	var bB, bC, aK, ad, aL, ae, aM, ai, aj, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, i, D, bM, aN, bN, ak, bO, aO, j, E, bP, aP, bQ, al int32
	var bR, aQ, k, F, bS, aR, bT, am, bU, aS, l, G, bV, aT, bW, an int32
	var bX, aU, n, H, bY, aV, bZ, ao, b0, aW, o, I, b1, aX, b2, ap int32
	var b3, aY, p, J, b4, aZ, b5, aq, b6, a0, q, K, b7, a1, b8, ar int32
	var b9, a2, r, L, ca, a3, cb, as, cc, a4, s, N, cd, a5, ce, at int32
	var cf, a6, t, O, cg, a7, ch, au, ci, a8, u, P, cj, a9, ck, av int32
	var cl, ba, v, Q, cm, bb, cn, aw, co, bc, w, R, cp, bd, cq, ax int32
	var cr, be, x, S, cs, bf, ct, ay, cu, bg, y, T, cv, bh, cw, az int32
	var cx, bi, z, U, cy, bj, cz, aA, cA, bk, A, V, cB, bl, cC, aB int32
	var cD, bm, W, X, cE, bn, cF, aC, cG, bo, d, e, cH, cI, cJ, cK int32
	var b, c, cL, cM, cN, bp, bq, br, bs, cO, cP, bt, aD, af, bu, ag int32
	var bv, aE, aF, cQ, bw, cR, bx, Y int32
	B = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	switch g - 33 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 7, 8, 12, 14, 58, 60, 90, 91, 92:
		goto q
	case 9:
		goto r
	case 10:
		goto s
	case 11:
		goto t
	case 13:
		goto u
	case 25:
		goto v
	case 26:
		goto w
	case 27:
		goto x
	case 28:
		goto y
	case 29:
		goto z
	case 30:
		goto A
	case 31:
		goto B
	case 59:
		goto C
	case 61:
		goto D
	case 63:
		goto E
	case 93:
		goto F
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b = cJ
	c = cK
a:
	if b < c {
		goto G
	}
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(cQ)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
	Y = g
c:
	m.G0 = B
	m.StepsLeft = f
	return Y
d:
	m.G0 = B
	m.StepsLeft = f
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bx - 1
	goto d
g:
	cR = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cR)
	bx = bw
	goto f
e:
	m.G0 = B
	m.StepsLeft = f
	return 8
b:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if cH != 0 {
		goto d
	}
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(cI)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 30
	bw = d
	goto g
F:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if X <= W {
		b = W
		c = X
		goto a
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bn = 0
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	aC = 1
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(cG+W<<(uint(aC)%32)))))
	if base.B2i32(base.B2i32(cE&144 == bn)&(cF^aC)|base.B2i32(X <= W+aC)|base.B2i32(bo&64512 != 55296) == bn)|base.B2i32(bo != 126) != 0 {
		b = W
		c = X
		goto a
	}
	d = W
	e = X
	goto b
E:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if V <= A {
		b = A
		c = V
		goto a
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bl = 0
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	aB = 1
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(cD+A<<(uint(aB)%32)))))
	if base.B2i32(cB&144 == bl)&(cC^aB)|base.B2i32(V <= A+aB)|base.B2i32(bm&64512 != 55296) == bl {
		b = A
		c = V
		goto a
	}
	if bm == 96 {
		d = A
		e = V
		goto b
	}
	b = A
	c = V
	goto a
D:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if U <= z {
		b = z
		c = U
		goto a
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bj = 0
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	aA = 1
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(cA+z<<(uint(aA)%32)))))
	if base.B2i32(cy&144 == bj)&(cz^aA)|base.B2i32(U <= z+aA)|base.B2i32(bk&64512 != 55296) == bj {
		b = z
		c = U
		goto a
	}
	if bk == 94 {
		d = z
		e = U
		goto b
	}
	b = z
	c = U
	goto a
B:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if T <= y {
		b = y
		c = T
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bh = 0
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	az = 1
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(cx+y<<(uint(az)%32)))))
	if base.B2i32(cv&144 == bh)&(cw^az)|base.B2i32(T <= y+az)|base.B2i32(bi&64512 != 55296) == bh {
		b = y
		c = T
		goto a
	}
	if bi == 64 {
		d = y
		e = T
		goto b
	}
	b = y
	c = T
	goto a
A:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if S <= x {
		b = x
		c = S
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bf = 0
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	ay = 1
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(cu+x<<(uint(ay)%32)))))
	if base.B2i32(cs&144 == bf)&(ct^ay)|base.B2i32(S <= x+ay)|base.B2i32(bg&64512 != 55296) == bf {
		b = x
		c = S
		goto a
	}
	if bg == 63 {
		d = x
		e = S
		goto b
	}
	b = x
	c = S
	goto a
z:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if R <= w {
		b = w
		c = R
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bd = 0
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	ax = 1
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(cr+w<<(uint(ax)%32)))))
	if base.B2i32(cp&144 == bd)&(cq^ax)|base.B2i32(R <= w+ax)|base.B2i32(be&64512 != 55296) == bd {
		b = w
		c = R
		goto a
	}
	if be == 62 {
		d = w
		e = R
		goto b
	}
	b = w
	c = R
	goto a
y:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Q <= v {
		b = v
		c = Q
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bb = 0
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	aw = 1
	co = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(co+v<<(uint(aw)%32)))))
	if base.B2i32(cm&144 == bb)&(cn^aw)|base.B2i32(Q <= v+aw)|base.B2i32(bc&64512 != 55296) == bb {
		b = v
		c = Q
		goto a
	}
	if bc == 61 {
		d = v
		e = Q
		goto b
	}
	b = v
	c = Q
	goto a
x:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if P <= u {
		b = u
		c = P
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	a9 = 0
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	av = 1
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(cl+u<<(uint(av)%32)))))
	if base.B2i32(cj&144 == a9)&(ck^av)|base.B2i32(P <= u+av)|base.B2i32(ba&64512 != 55296) == a9 {
		b = u
		c = P
		goto a
	}
	if ba == 60 {
		d = u
		e = P
		goto b
	}
	b = u
	c = P
	goto a
w:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if O <= t {
		b = t
		c = O
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	a7 = 0
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	au = 1
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(ci+t<<(uint(au)%32)))))
	if base.B2i32(cg&144 == a7)&(ch^au)|base.B2i32(O <= t+au)|base.B2i32(a8&64512 != 55296) == a7 {
		b = t
		c = O
		goto a
	}
	if a8 == 59 {
		d = t
		e = O
		goto b
	}
	b = t
	c = O
	goto a
v:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if N <= s {
		b = s
		c = N
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	a5 = 0
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	at = 1
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(cf+s<<(uint(at)%32)))))
	if base.B2i32(cd&144 == a5)&(ce^at)|base.B2i32(N <= s+at)|base.B2i32(a6&64512 != 55296) == a5 {
		b = s
		c = N
		goto a
	}
	if a6 == 58 {
		d = s
		e = N
		goto b
	}
	b = s
	c = N
	goto a
u:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if L <= r {
		b = r
		c = L
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	a3 = 0
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	as = 1
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(cc+r<<(uint(as)%32)))))
	if base.B2i32(ca&144 == a3)&(cb^as)|base.B2i32(L <= r+as)|base.B2i32(a4&64512 != 55296) == a3 {
		b = r
		c = L
		goto a
	}
	if a4 == 46 {
		d = r
		e = L
		goto b
	}
	b = r
	c = L
	goto a
t:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if K <= q {
		b = q
		c = K
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	a1 = 0
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	ar = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b9+q<<(uint(ar)%32)))))
	if base.B2i32(b7&144 == a1)&(b8^ar)|base.B2i32(K <= q+ar)|base.B2i32(a2&64512 != 55296) == a1 {
		b = q
		c = K
		goto a
	}
	if a2 == 44 {
		d = q
		e = K
		goto b
	}
	b = q
	c = K
	goto a
s:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if J <= p {
		b = p
		c = J
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aZ = 0
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	aq = 1
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(b6+p<<(uint(aq)%32)))))
	if base.B2i32(b4&144 == aZ)&(b5^aq)|base.B2i32(J <= p+aq)|base.B2i32(a0&64512 != 55296) == aZ {
		b = p
		c = J
		goto a
	}
	if a0 == 43 {
		d = p
		e = J
		goto b
	}
	b = p
	c = J
	goto a
r:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if I <= o {
		b = o
		c = I
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aX = 0
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	ap = 1
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b3+o<<(uint(ap)%32)))))
	if base.B2i32(b1&144 == aX)&(b2^ap)|base.B2i32(I <= o+ap)|base.B2i32(aY&64512 != 55296) == aX {
		b = o
		c = I
		goto a
	}
	if aY == 42 {
		d = o
		e = I
		goto b
	}
	b = o
	c = I
	goto a
o:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if H <= n {
		b = n
		c = H
		goto a
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aV = 0
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	ao = 1
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b0+n<<(uint(ao)%32)))))
	if base.B2i32(bY&144 == aV)&(bZ^ao)|base.B2i32(H <= n+ao)|base.B2i32(aW&64512 != 55296) == aV {
		b = n
		c = H
		goto a
	}
	if aW == 37 {
		d = n
		e = H
		goto b
	}
	b = n
	c = H
	goto a
n:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if G <= l {
		b = l
		c = G
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aT = 0
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	an = 1
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(bX+l<<(uint(an)%32)))))
	if base.B2i32(bV&144 == aT)&(bW^an)|base.B2i32(G <= l+an)|base.B2i32(aU&64512 != 55296) == aT {
		b = l
		c = G
		goto a
	}
	if aU == 36 {
		d = l
		e = G
		goto b
	}
	b = l
	c = G
	goto a
m:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if F <= k {
		b = k
		c = F
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aR = 0
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	am = 1
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(bU+k<<(uint(am)%32)))))
	if base.B2i32(bS&144 == aR)&(bT^am)|base.B2i32(F <= k+am)|base.B2i32(aS&64512 != 55296) == aR {
		b = k
		c = F
		goto a
	}
	if aS == 35 {
		d = k
		e = F
		goto b
	}
	b = k
	c = F
	goto a
l:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if E <= j {
		b = j
		c = E
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aP = 0
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	al = 1
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(bR+j<<(uint(al)%32)))))
	if base.B2i32(bP&144 == aP)&(bQ^al)|base.B2i32(E <= j+al)|base.B2i32(aQ&64512 != 55296) == aP {
		b = j
		c = E
		goto a
	}
	if aQ == 33 {
		d = j
		e = E
		goto b
	}
	b = j
	c = E
	goto a
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if D <= i {
		b = i
		c = D
		goto a
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aN = 0
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	ak = 1
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(bO+i<<(uint(ak)%32)))))
	if base.B2i32(bM&144 == aN)&(bN^ak)|base.B2i32(D <= i+ak)|base.B2i32(aO&64512 != 55296) == aN {
		b = i
		c = D
		goto a
	}
	if aO == 38 {
		d = i
		e = D
		goto b
	}
	b = i
	c = D
	goto a
q:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if bH != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 31
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bL
	bx = bK
	goto f
C:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if C <= h {
		goto h
	}
	ah = 1
	Z = h + ah
	aG = base.B2i32(C <= Z)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aH = 0
	aI = by | base.B2i32(bz&144 != aH)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa+h<<(uint(ah)%32)))))
	if aG|base.B2i32(aI&ah == aH)|base.B2i32(ab&64512 != 55296) != 0 {
		ac = ab
		goto i
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aa+Z<<1))))
	if aJ&64512 != 56320 {
		ac = ab
		goto i
	}
	ac = ab<<10 + aJ - 56613888
i:
	if ac == 2097152 {
		goto h
	}
	if ac != 98 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = Z
	if aG == 0 {
		goto I
	}
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = C + 1
	goto e
H:
	m.StepsLeft = f - 1
	bG = Fn4263(m, l0, 0)
	a = m.M
	f = m.StepsLeft
	m.G0 = B
	m.StepsLeft = f
	return bG
h:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if bE != 0 {
		goto d
	}
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	bw = h
	goto g
I:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(B) < uint32(bA) {
		goto J
	}
	ad = h + 2
	aL = 1
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(aa+Z<<(uint(aL)%32)))))
	if (aI^-1|base.B2i32(C <= ad))&aL|base.B2i32(ae&64512 != 55296) != 0 {
		ai = ad
		aj = ae
		goto j
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aa+ad<<1))))
	if aM&64512 != 56320 {
		ai = ad
		aj = ae
		goto j
	}
	ai = h + 3
	aj = ae<<10 + aM - 56613888
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ai
	goto e
J:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if bB != 0 {
		Y = 8
		goto c
	}
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aK)
	goto e
G:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(B) < uint32(cL) {
		goto K
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bt = 0
	aD = 1
	af = b + aD
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(bu+b<<(uint(aD)%32)))))
	if base.B2i32((cO|base.B2i32(cP&144 != bt))&aD == bt)|base.B2i32(c <= af)|base.B2i32(ag&64512 != 55296) != 0 {
		aE = af
		aF = ag
		goto k
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(bu+af<<1))))
	if bv&64512 != 56320 {
		aE = af
		aF = ag
		goto k
	}
	aE = b + 2
	aF = ag<<10 + bv - 56613888
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aE
	Y = g
	goto c
K:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if cM != 0 {
		Y = g
		goto c
	}
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(cN)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bp
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bp)
	bq = -1
	if 65535 < uint32(g) {
		goto L
	}
	br = bq
M:
	if g == 2097152 {
		goto N
	}
	bs = br
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + bs
	Y = g
	goto c
L:
	br = -2
	goto M
N:
	bs = bq
	goto O
}
func Fn5233(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, A, af, e, ag, by, ah, ai, s, aj, bz, ak, bA, k, B, bB int32
	var bC, d, bD, al, bE, C, am, D, bF, bG, bH, E, bI, bJ, t, bK int32
	var bL, an, bM, bN, bO, u, ao, bP, ap, F, bQ, bR, bS, bT, G, aq int32
	var H, bU, bV, bW, I, bX, bY, v, bZ, b0, ar, b1, w, b2, b3, as int32
	var b4, at, b5, au, av, aw, b6, b7, b, b8, b9, j, J, ax, ay, az int32
	var aA, ca, cb, cc, aB, aC, cd, ce, cf, aD, cg, ch, ci, aE, cj, ck int32
	var K, cl, cm, cn, aF, co, cp, cq, cr, aG, cs, ct, cu, cv, aH, aI int32
	var cw, cx, cy, aJ, cz, cA, cB, aK, cC, cD, L, cE, cF, cG, aL, cH int32
	var cI, cJ, cK, cL, aM, aN, aO, cM, i, l, g, cN, cO, cP, aP, cQ int32
	var aQ, n, o, N, cR, cS, cT, cU, aR, O, cV, cW, aS, cX, cY, cZ int32
	var c0, x, f, c1, P, c2, Q, aT, R, c3, S, aU, aV, y, aW, c4 int32
	var c5, c6, aX, c7, aY, c8, aZ, c9, da, T, db, dc, dd, a0, de, df int32
	var dg, dh, di, a1, a2, dj, dk, dl, a3, dm, dn, do, a4, dp, dq, U int32
	var dr, ds, dt, a5, du, dv, dw, dx, dy, a6, V, a7, dz, dA, dB, a8 int32
	var dC, dD, dE, a9, dF, dG, W, dH, dI, dJ, ba, dK, bb, dL, dM, bc int32
	var dN, X, bd, be, bf, dO, dP, dQ, bg, dR, dS, dT, bh, dU, dV, Y int32
	var dW, dX, dY, bi, dZ, d0, d1, d2, d3, d4, d5, bj, d6, d7, d8, bk int32
	var bl, bm, d9, ea, eb, ec, ed, p, h, ee, ef, eg, bn, eh, bo, q int32
	var r, Z, ei, ej, ek, el, bp, aa, em, en, bq, eo, ep, eq, er, ab int32
	var br, es, et, eu, ac, ev, ew, bs, ad, ex, ey, bt int32
	var bu, bv, ez, eA, bw, ae, bx, eB int64
	z = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = l0
	af = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = af
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	by = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ah = 8
	*(*int64)(unsafe.Add(a, uint32(z-ah))) = 4294967296
	ai = 12
	s = z - ai
	*(*int32)(unsafe.Add(a, uint32(s))) = by + 48
	*(*int32)(unsafe.Add(a, uint32(ag))) = s
	aj = z - 16
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	bz = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(bz)+36)) = s
	ak = *(*int32)(unsafe.Add(a, uint32(e)+112))
	bA = *(*int32)(unsafe.Add(a, uint32(ak)+60))
	*(*int32)(unsafe.Add(a, uint32(ak)+60)) = aj
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = A + ah
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bC = m.G0
	d = bC - 352
	m.G0 = d
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bD + af
	al = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(al)+92))
	if bE == 0 {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(al)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	u = bO
b:
	ao = l2 + 16
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bP&32 == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ap&3 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	if F == 0 {
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+68)))
	if bQ != 1 {
		goto a
	}
	bR = 2
	*(*uint8)(unsafe.Add(a, uint32(F)+68)) = uint8(bR)
a:
	m.StepsLeft = c - 1
	Fn4321(m, e, l2, 8454543, 0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4323(m, e, k, l2)
	a = m.M
	c = m.StepsLeft
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bS&3 == 2 {
		goto c
	}
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if bT&1 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+60))
	aq = G & 3
	if 2 <= uint32(aq) {
		goto o
	}
	I = G & -4
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	if bX&1 != 0 {
		goto p
	}
	v = I
q:
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if bZ&1 != 0 {
		goto r
	}
	ar = v
s:
	b1 = *(*int32)(unsafe.Add(a, uint32(ar+32)))
	w = b1
d:
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = e + 16
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d + 336
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = b2
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = w
	b3 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	as = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if as != 0 {
		goto t
	}
	at = 0
u:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	au = 17
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l2+au))))
	aw = 16
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aw))))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	b = d + aw
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = b | 4
	b8 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(b8)
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25412100
	bu = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = bu
	b9 = 32
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(b9)
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = j
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = bv
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(d)+248)) = bu
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e + 68
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b7
	ax = d + 44
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ax
	ay = d + 112
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = j
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = at + b3
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = d + 344
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+292)) = bv
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = -64512
	az = d + 256
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = az
	aA = b6 & 3
	*(*uint8)(unsafe.Add(a, uint32(d)+321)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(d)+323)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(d)+322)) = uint8(base.B2i32(av|aA == j))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ca + J
	cb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cb + J
	cc = *(*int32)(unsafe.Add(a, uint32(b)+312))
	ez = int64(*(*uint32)(unsafe.Add(a, uint32(cc)+4)))
	if ez<<32 == -498216206336 {
		goto v
	}
	aN = j
w:
	if aN != 0 {
		goto e
	}
	aO = 0
	cM = *(*int32)(unsafe.Add(a, uint32(b)+312))
	eA = *(*int64)(unsafe.Add(a, uint32(cM)))
	if eA&-17179869184 != -532575944704 {
		X = aO
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+288))
	l = m.G0
	g = l + -64
	m.G0 = g
	cN = *(*int32)(unsafe.Add(a, uint32(i)+88))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+56)))
	aP = *(*int32)(unsafe.Add(a, uint32(cP)+868))
	if aP != 0 {
		x = aP
		goto g
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = l + -60
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(g))) = 25358704
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i | 1
	aQ = l + -36
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + 56
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cQ
	n = 0
	m.StepsLeft = c - 1
	o = Fn6688(m, i, 8637760, l+-52, n, n, n, n)
	a = m.M
	c = m.StepsLeft
	if o == n {
		goto h
	}
	bw = *(*int64)(unsafe.Add(a, uint32(o+16)))
	if bw&-4294967296 != -523986010112 {
		goto x
	}
	N = 0
y:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(N)+38)))
	cS = cR | 8
	*(*uint8)(unsafe.Add(a, uint32(N)+38)) = uint8(cS)
	cT = *(*int32)(unsafe.Add(a, uint32(i)+88))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	aR = *(*int32)(unsafe.Add(a, uint32(cU+56)))
	*(*int32)(unsafe.Add(a, uint32(aR)+868)) = o
	O = *(*int32)(unsafe.Add(a, uint32(o&-1048576)))
	if O == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = aR + 868
	m.StepsLeft = c - 1
	Fn1422(m, O, O+128, l+-4, 20)
	a = m.M
	c = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25358724
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	aS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aQ != aS {
		goto z
	}
A:
	if o == 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(i)+88))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+56)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+868))
	x = c0
g:
	m.G0 = g - -64
	if x == 0 {
		goto C
	}
	y = d + 32
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aW == c4 {
		goto D
	}
	aX = aW
E:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(aX+c7))) = uint8(aY)
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aZ = c8 + aY
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ
	T = aZ
F:
	db = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if db == T {
		goto G
	}
	a0 = T
H:
	de = *(*int32)(unsafe.Add(a, uint32(b)+16))
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(a0+de))) = uint8(df)
	dg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dg + 1
I:
	di = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = di + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	a1 = d + 32
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a2 == dj {
		goto J
	}
	a3 = a2
K:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dn = 101
	*(*uint8)(unsafe.Add(a, uint32(a3+dm))) = uint8(dn)
	do = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a4 = do + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a4
	U = a4
L:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dr == U {
		goto M
	}
	a5 = U
N:
	du = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(a5+du))) = uint8(dv)
	dw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dw + 1
O:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy + a6
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V + a6
	m.StepsLeft = c - 1
	Fn4706(m, b, V)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(x), 5)
	a = m.M
	c = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a7 == dz {
		goto P
	}
	a8 = a7
Q:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dD = 45
	*(*uint8)(unsafe.Add(a, uint32(a8+dC))) = uint8(dD)
	dE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a9 = dE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	W = a9
R:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dH == W {
		goto S
	}
	ba = W
T:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(ba+dK))) = uint8(bb)
	dL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dL + bb
U:
	bc = 1
	dN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN + bc
	m.StepsLeft = c - 1
	Fn4706(m, b, V)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8529566
	X = bc
f:
	bd = X
V:
	if bd != 0 {
		goto e
	}
	be = d + 32
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bf == dO {
		goto W
	}
	bg = bf
X:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dS = 120
	*(*uint8)(unsafe.Add(a, uint32(bg+dR))) = uint8(dS)
	dT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bh = dT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh
	Y = bh
Y:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dW == Y {
		goto Z
	}
	bi = Y
aa:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(bi+dZ))) = uint8(d0)
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d1 + 1
ab:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d3 + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8534065
e:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+344))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+320)))
	bj = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+350)) = uint16(bj)
	m.StepsLeft = c - 1
	d6 = Fn4344(m, e, b, d5, d4, b5, l2, 1, d+350)
	a = m.M
	c = m.StepsLeft
	if d6 == bj {
		goto ac
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	d8 = d7 + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(d8)
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25412100
	bk = *(*int32)(unsafe.Add(a, uint32(d)+244))
	if az != bk {
		goto ae
	}
af:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if ay != bl {
		goto ag
	}
ah:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ax != bm {
		goto ai
	}
aj:
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(d)+336))
	ec = *(*int32)(unsafe.Add(a, uint32(d)+340))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
c:
	ed = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ed
	ae = *(*int64)(unsafe.Add(a, uint32(B)))
	if ae&-4294967296 == -498216206336 {
		goto ak
	}
	if ae&-17179869184 == -532575944704 {
		goto al
	}
	m.StepsLeft = c - 1
	br = Fn6871(m, e, B)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = br
	if br != 0 {
		goto i
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)+16))
	et = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(es))) = et
	ad = 0
j:
	m.G0 = d + 352
	ex = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(ey)+60)) = bA
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = -523986010112
	if ad != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = c
	return -506806140916
n:
	C = *(*int32)(unsafe.Add(a, uint32(k)+60))
	am = C & 3
	if 2 <= uint32(am) {
		goto an
	}
	E = C & -4
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	if bI&1 != 0 {
		goto ao
	}
	t = E
ap:
	bK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	if bK&1 != 0 {
		goto aq
	}
	an = t
ar:
	bM = *(*int32)(unsafe.Add(a, uint32(an+32)))
	u = bM
	goto b
as:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if am == 3 {
		goto as
	}
	D = C & -4
	bF = 0
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	if bG&1 == bF {
		u = D
		goto b
	}
	bH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	u = bH & -8
	goto b
ao:
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	t = bJ & -8
	goto ap
aq:
	bL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	an = bL & -8
	goto ar
k:
	ev = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ew
	bs = 0
	if ac == bs {
		ad = bs
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(bB+72))) = base.I64_extend_i32_u(ac) | -498216206336
	ad = 1
	goto j
i:
	m.StepsLeft = c - 1
	eu = Fn6686(m, e, d+24)
	a = m.M
	c = m.StepsLeft
	ac = eu
	goto k
at:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if aq == 3 {
		goto at
	}
	H = G & -4
	bU = 0
	bV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	if bV&1 == bU {
		w = H
		goto d
	}
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	w = bW & -8
	goto d
p:
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	v = bY & -8
	goto q
r:
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	ar = b0 & -8
	goto s
t:
	b4 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	at = b4 + 33
	goto u
v:
	aB = d + 32
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aC == cd {
		goto au
	}
	aD = aC
av:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(aD+cg))) = uint8(ch)
	ci = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = ci + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	K = aE
aw:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cl == K {
		goto ax
	}
	aF = K
ay:
	co = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(aF+co))) = uint8(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cq + 1
az:
	aG = 1
	cs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cs + aG
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	ct = *(*int32)(unsafe.Add(a, uint32(b)+288))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+88))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aH = d + 32
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aI == cw {
		goto aA
	}
	aJ = aI
aB:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cA = 119
	*(*uint8)(unsafe.Add(a, uint32(aJ+cz))) = uint8(cA)
	cB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aK = cB + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	L = aK
aC:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cE == L {
		goto aD
	}
	aL = L
aE:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+cH))) = uint8(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cJ + 1
aF:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cL + aM
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(cv+92), aM)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8429757
	aN = aG
	goto w
aG:
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cj)
	ck = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = ck
	goto aw
au:
	m.StepsLeft = c - 1
	ce = Fn11088(m, aB, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ce == 0 {
		goto aG
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aD = cf
	goto av
aH:
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cr)
	goto az
ax:
	m.StepsLeft = c - 1
	cm = Fn11088(m, aB, 1, 64)
	a = m.M
	c = m.StepsLeft
	if cm == 0 {
		goto aH
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aF = cn
	goto ay
aI:
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cC)
	cD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = cD
	goto aC
aA:
	m.StepsLeft = c - 1
	cx = Fn11088(m, aH, 1, 64)
	a = m.M
	c = m.StepsLeft
	if cx == 0 {
		goto aI
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aJ = cy
	goto aB
aJ:
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cK)
	goto aF
aD:
	m.StepsLeft = c - 1
	cF = Fn11088(m, aH, 1, 64)
	a = m.M
	c = m.StepsLeft
	if cF == 0 {
		goto aJ
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aL = cG
	goto aE
x:
	N = base.I32_wrap_i64(bw)
	goto y
z:
	m.StepsLeft = c - 1
	Fn1062(m, aS)
	a = m.M
	c = m.StepsLeft
	goto A
B:
	x = 0
	goto g
C:
	f = *(*int32)(unsafe.Add(a, uint32(b)+288))
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+1100))
	if c1 < 2 {
		X = aO
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+1100)) = 0
	P = f + 1104
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+1104))
	if P == c2 {
		goto aK
	}
aL:
	*(*int64)(unsafe.Add(a, uint32(f)+1120)) = -523986010112
	R = f + 1128
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+1128))
	if R == c3 {
		goto aM
	}
aN:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(f)+1140)) = aV
	bd = aV
	goto V
aK:
	*(*int64)(unsafe.Add(a, uint32(f)+1120)) = -523986010112
	Q = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+1104)) = Q + 3936
	aT = *(*int32)(unsafe.Add(a, uint32(Q)+3940))
	*(*int32)(unsafe.Add(a, uint32(f)+1108)) = aT
	*(*int32)(unsafe.Add(a, uint32(aT))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+3940)) = P
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(f)+1140)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+1128)) = S + 3816
	aU = *(*int32)(unsafe.Add(a, uint32(S)+3820))
	*(*int32)(unsafe.Add(a, uint32(f)+1132)) = aU
	*(*int32)(unsafe.Add(a, uint32(aU))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+3820)) = R
	goto aN
aO:
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c9)
	da = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = da
	goto F
D:
	m.StepsLeft = c - 1
	c5 = Fn11088(m, y, 1, 64)
	a = m.M
	c = m.StepsLeft
	if c5 == 0 {
		goto aO
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aX = c6
	goto E
aP:
	dh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dh)
	goto I
G:
	m.StepsLeft = c - 1
	dc = Fn11088(m, y, 1, 64)
	a = m.M
	c = m.StepsLeft
	if dc == 0 {
		goto aP
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a0 = dd
	goto H
aQ:
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dp)
	dq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = dq
	goto L
J:
	m.StepsLeft = c - 1
	dk = Fn1773(m, a1, 1)
	a = m.M
	c = m.StepsLeft
	if dk == 0 {
		goto aQ
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a3 = dl
	goto K
aR:
	dx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dx)
	goto O
M:
	m.StepsLeft = c - 1
	ds = Fn1773(m, a1, 1)
	a = m.M
	c = m.StepsLeft
	if ds == 0 {
		goto aR
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a5 = dt
	goto N
aS:
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dF)
	dG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = dG
	goto R
P:
	m.StepsLeft = c - 1
	dA = Fn11088(m, y, 1, 64)
	a = m.M
	c = m.StepsLeft
	if dA == 0 {
		goto aS
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a8 = dB
	goto Q
aT:
	dM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dM)
	goto U
S:
	m.StepsLeft = c - 1
	dI = Fn11088(m, y, 1, 64)
	a = m.M
	c = m.StepsLeft
	if dI == 0 {
		goto aT
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = dJ
	goto T
aU:
	dU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dU)
	dV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = dV
	goto Y
W:
	m.StepsLeft = c - 1
	dP = Fn11088(m, be, 1, 64)
	a = m.M
	c = m.StepsLeft
	if dP == 0 {
		goto aU
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bg = dQ
	goto X
aV:
	d2 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(d2)
	goto ab
Z:
	m.StepsLeft = c - 1
	dX = Fn11088(m, be, 1, 64)
	a = m.M
	c = m.StepsLeft
	if dX == 0 {
		goto aV
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bi = dY
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8454543
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535008, d)
	a = m.M
	c = m.StepsLeft
	goto ad
ae:
	m.StepsLeft = c - 1
	Fn1062(m, bk)
	a = m.M
	c = m.StepsLeft
	goto af
ag:
	m.StepsLeft = c - 1
	Fn1062(m, bl)
	a = m.M
	c = m.StepsLeft
	goto ah
ai:
	m.StepsLeft = c - 1
	Fn1062(m, bm)
	a = m.M
	c = m.StepsLeft
	goto aj
ak:
	*(*uint32)(unsafe.Add(a, uint32(d)+24)) = uint32(ae)
	goto i
al:
	p = m.G0
	h = p + -64
	m.G0 = h
	ee = *(*int32)(unsafe.Add(a, uint32(e)+88))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	eg = *(*int32)(unsafe.Add(a, uint32(ef+56)))
	bn = *(*int32)(unsafe.Add(a, uint32(eg)+868))
	if bn != 0 {
		ab = bn
		goto l
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = p + -60
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(h))) = 25358704
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e | 1
	bo = p + -36
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e + 56
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = eh
	q = 0
	m.StepsLeft = c - 1
	r = Fn6688(m, e, 8637760, p+-52, q, q, q, q)
	a = m.M
	c = m.StepsLeft
	if r == q {
		goto m
	}
	bx = *(*int64)(unsafe.Add(a, uint32(r+16)))
	if bx&-4294967296 != -523986010112 {
		goto aW
	}
	Z = 0
aX:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+38)))
	ej = ei | 8
	*(*uint8)(unsafe.Add(a, uint32(Z)+38)) = uint8(ej)
	ek = *(*int32)(unsafe.Add(a, uint32(e)+88))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	bp = *(*int32)(unsafe.Add(a, uint32(el+56)))
	*(*int32)(unsafe.Add(a, uint32(bp)+868)) = r
	aa = *(*int32)(unsafe.Add(a, uint32(r&-1048576)))
	if aa == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = bp + 868
	m.StepsLeft = c - 1
	Fn1422(m, aa, aa+128, p+-4, 20)
	a = m.M
	c = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25358724
	em = *(*int32)(unsafe.Add(a, uint32(h)+4))
	en = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(em))) = en
	bq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bo != bq {
		goto aY
	}
aZ:
	if r == 0 {
		goto a0
	}
	eo = *(*int32)(unsafe.Add(a, uint32(e)+88))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	eq = *(*int32)(unsafe.Add(a, uint32(ep+56)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+868))
	ab = er
l:
	m.G0 = h - -64
	ac = ab
	goto k
aW:
	Z = base.I32_wrap_i64(bx)
	goto aX
aY:
	m.StepsLeft = c - 1
	Fn1062(m, bq)
	a = m.M
	c = m.StepsLeft
	goto aZ
a0:
	ab = 0
	goto l
am:
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	eB = *(*int64)(unsafe.Add(a, uint32(bt)+72))
	*(*int64)(unsafe.Add(a, uint32(bt)+72)) = -523986010112
	m.StepsLeft = c
	return eB
}
func Fn5373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cJ, c, A, cK, aU, aa, B, cL, f, C, cM, ab, aV, aW, cN, aX int32
	var aY, cO, ac, cP, D, aZ, ad, a0, a1, cQ, cR, a2, cS, cT, cU, cV int32
	var k, cW, ae, a3, a4, cX, a5, cY, af, a6, a7, cZ, c0, a8, a9, c1 int32
	var Q, ag, ba, c2, ah, c3, l, c4, i, ai, c5, c6, c7, bb, c8, bc int32
	var c9, bd, be, bf, E, da, aj, F, db, ak, bg, bh, dc, bi, bj, dd int32
	var de, df, n, bk, dg, bl, G, bm, al, R, bn, dh, am, bo, di, an int32
	var bp, t, dj, dk, ao, dl, bq, br, dm, H, dn, bs, bt, do, bu, S int32
	var bv, bw, ap, aq, T, dp, dq, bx, by, dr, I, ds, ar, J, dt, as int32
	var bz, bA, du, bB, bC, dv, dw, dx, d, bD, dy, bE, U, x, dz, bF int32
	var bG, dA, bH, bI, dB, bJ, bK, bL, at, bM, o, bN, dC, au, av, aw int32
	var bO, dD, bP, bQ, dE, ax, V, bR, dF, bS, bT, K, ay, bU, dG, L int32
	var dH, bV, bW, dI, N, dJ, az, O, dK, aA, bX, bY, dL, bZ, b0, dM int32
	var dN, dO, e, b1, dP, b2, W, y, dQ, b3, b4, dR, b5, b6, dS, b7 int32
	var b8, b9, aB, ca, h, cb, dT, dU, cc, dV, dW, cd, ce, aC, aD, dX int32
	var cf, cg, p, ch, dY, dZ, ci, d0, d1, cj, d2, ck, cl, q, cm, d3 int32
	var d4, cn, d5, d6, co, cp, aE, X, aF, aG, d7, cq, cr, d8, r, d9 int32
	var ea, eb, ec, g int32
	var cs, ed, u, aH, ct, Y, aI, aJ, aK, cu, cv, aL, ee, ef, cw, aM int64
	var z, aN, j, aO, cx, cy, cz, cA, cB, P, cC, cD, cE, aP, cF, eg int64
	var eh, s, ei, aQ, cG, Z, aR, aS, aT, cH, cI, ej, ek, v, w, el int64
	var em int64
	_, _, _ = dG, dX, d2
	cJ = m.G0
	c = cJ - 80
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if cK&8 != 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if aa == 0 {
		goto y
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ai == 0 {
		g = i
		goto a
	}
	if ai != 1 {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c5 != 1 {
		goto o
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if c6&8 == 0 {
		g = i
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(aa) < 3 {
		goto z
	}
	bb = c7
A:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if c8&1 != 0 {
		g = i
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if c9 == 0 {
		ao = bc
		goto f
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if bf == bd {
		goto B
	}
	dg = *(*int32)(unsafe.Add(a, uint32(be)))
	bl = 0
	m.StepsLeft = b - 1
	G = Fn5350(m, l0, bf, int32(uint32(dg&8)>>3), bl)
	a = m.M
	b = m.StepsLeft
	if G == bl {
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if bm == R {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return g
x:
	aU = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 697, aU, 1)
	a = m.M
	b = m.StepsLeft
	g = aU
	goto a
y:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1313)))
	if cL != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	c3 = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	l = c3
g:
	if l == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	c4 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(c4))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 4294967297
	g = l
	goto a
E:
	f = B + 1424
	C = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	aV = ab + 24
	if uint32(aV) <= uint32(cM) {
		goto G
	}
	ac = 1
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	aZ = Fn3680(m, D)
	a = m.M
	b = m.StepsLeft
	if aZ == 99 {
		goto H
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if cS != 0 {
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, cT+832, aZ)
	a = m.M
	b = m.StepsLeft
	cU = *(*int32)(unsafe.Add(a, _consts[39]))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cP+cU))))
	if cV != 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	a3 = ae + 8
	a4 = ae + 24
	if uint32(a4) <= uint32(cW) {
		goto I
	}
	m.StepsLeft = b - 1
	cY = Fn3680(m, k)
	a = m.M
	b = m.StepsLeft
	if cY != 99 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	a6 = af + 8
	a7 = af + 24
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(cZ) < uint32(a7) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	*(*int32)(unsafe.Add(a, uint32(af))) = ac | f
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a8 = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a8
	if a8 != 200 {
		Q = a6
		goto d
	}
	a9 = a6
J:
	ag = k
	ba = a9
K:
	c2 = *(*int32)(unsafe.Add(a, uint32(ag)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(ag)+156)) = f
	ah = ba
p:
	l = ah
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f | aW
	cN = *(*int32)(unsafe.Add(a, uint32(B)+1440))
	aX = cN + aW
	*(*int32)(unsafe.Add(a, uint32(B)+1440)) = aX
	aY = ab + 8
	if aX != 200 {
		l = aY
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(C)+156))
	*(*int32)(unsafe.Add(a, uint32(B)+1432)) = cO
	*(*int32)(unsafe.Add(a, uint32(C)+156)) = f
	l = aY
	goto g
d:
	ah = Q
	goto p
H:
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	a0 = ad + 8
	a1 = ad + 24
	cQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if uint32(cQ) < uint32(a1) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac | f
	cR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a2 = cR + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a2
	if a2 != 200 {
		Q = a0
		goto d
	}
	ag = D
	ba = a0
	goto K
L:
	ah = 0
	goto p
c:
	m.StepsLeft = b - 1
	c1 = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	Q = c1
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	*(*int32)(unsafe.Add(a, uint32(ae))) = ac | f
	cX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a5 = cX + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a5
	if a5 == 200 {
		a9 = a3
		goto J
	}
	Q = a3
	goto d
F:
	g = 0
	goto a
o:
	if aa != 1 {
		goto M
	}
	H = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if H == 1 {
		g = i
		goto a
	}
	if 1048576 <= uint32(H) {
		goto N
	}
	bu = 1
	S = H & bu
	if ai != bu {
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if base.I32_popcnt(bv) != 1 {
		goto q
	}
	bw = 1
	ap = (base.I32_clz(bv|bw) ^ 31) * H
	aq = int32(uint32(ap) >> 5)
	T = aq + bw
	dp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 32769 <= uint32(T) {
		goto O
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1313)))
	if 0 < uint32(ds) {
		goto P
	}
	m.StepsLeft = b - 1
	dx = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	d = dx
h:
	if d != 0 {
		goto Q
	}
R:
	bM = 0
S:
	o = bM
i:
	if o == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(bN) <= uint32(aq) {
		goto T
	}
	dC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(bN) < 3 {
		goto U
	}
	au = dC
V:
	if au != 0 {
		goto W
	}
	av = 4
X:
	aw = aq << 2
	*(*int32)(unsafe.Add(a, uint32(av+aw))) = int32(1) << (uint(ap) % 32)
	if base.B2i32(aw == 0)|base.B2i32(uint32(ap) < 32) != 0 {
		goto r
	}
	base.MemoryFill(m, av, int32(0), aw)
r:
	g = o
	goto a
z:
	bb = A + 8
	goto A
f:
	g = ao
	goto a
e:
	if t == 0 {
		ao = bd
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(t)))
	dk = dj ^ 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t))), uint32(dk))
	ao = t
	goto f
B:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1313)))
	if da != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	df = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	n = df
j:
	if n == 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	bk = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n))), uint32(bk))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bk
	t = n
	goto e
Y:
	aj = E + 1424
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	db = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	bg = ak + 24
	if !(uint32(bg) <= uint32(db)) {
		m.StepsLeft = b - 1
		de = Fn3395(m, l0, 1, 42, 16, aj)
		a = m.M
		b = m.StepsLeft
		n = de
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj | bh
	dc = *(*int32)(unsafe.Add(a, uint32(E)+1440))
	bi = dc + bh
	*(*int32)(unsafe.Add(a, uint32(E)+1440)) = bi
	bj = ak + 8
	if bi != 200 {
		n = bj
		goto j
	}
	dd = *(*int32)(unsafe.Add(a, uint32(F)+156))
	*(*int32)(unsafe.Add(a, uint32(E)+1432)) = dd
	*(*int32)(unsafe.Add(a, uint32(F)+156)) = aj
	n = bj
	goto j
Z:
	t = 0
	goto e
C:
	t = 0
	goto e
D:
	if R == 0 {
		goto s
	}
	bn = R << 2
	if bn == 0 {
		goto s
	}
	dh = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(bm) < 3 {
		goto aa
	}
	am = dh
ab:
	if am != 0 {
		goto ac
	}
	bo = 4
ad:
	di = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(R) < 3 {
		goto ae
	}
	an = di
af:
	if an != 0 {
		goto ag
	}
	bp = 4
ah:
	base.MemoryCopy(m, bo, bp, bn)
s:
	t = G
	goto e
aa:
	am = G + 8
	goto ab
ac:
	bo = am
	goto ad
ae:
	an = al + 8
	goto af
ag:
	bp = an
	goto ah
M:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dl + bq
	br = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 695, br, bq)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dm - 1
	g = br
	goto a
N:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dn + bs
	bt = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 695, bt, bs)
	a = m.M
	b = m.StepsLeft
	do = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = do - 1
	g = bt
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = i
	bO = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bO
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bP = c + 68
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bP
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dD
	if S != 0 {
		goto ai
	}
	bQ = 25455496
aj:
	dE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dE
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bO
	ax = int32(uint32(H) >> 1)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bP
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if uint32(bR) <= 2 {
		goto ak
	}
	cp = ax
al:
	aE = c + 76
	X = cp
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aF = Fn5370(m, l0, aE, aE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aF
	aG = 0
	if aF == aG {
		r = aG
		goto b
	}
	if X&1 == 0 {
		goto t
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if d7 == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	cq = Fn5370(m, l0, c - -64, aE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cq
	if cq == 0 {
		r = aG
		goto b
	}
t:
	cr = 1
	if uint32(cr) < uint32(X) {
		X = int32(uint32(X) >> (uint(cr) % 32))
		goto am
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	r = d8
b:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	g = r
	goto a
T:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
O:
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dq + bx
	by = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, by)
	a = m.M
	b = m.StepsLeft
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dr - bx
	o = by
	goto i
P:
	ar = I + 1424
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dt = *(*int32)(unsafe.Add(a, uint32(J)+4))
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	bz = as + 24
	if !(uint32(bz) <= uint32(dt)) {
		m.StepsLeft = b - 1
		dw = Fn3395(m, l0, 1, 42, 16, ar)
		a = m.M
		b = m.StepsLeft
		d = dw
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(as))) = ar | bA
	du = *(*int32)(unsafe.Add(a, uint32(I)+1440))
	bB = du + bA
	*(*int32)(unsafe.Add(a, uint32(I)+1440)) = bB
	bC = as + 8
	if bB != 200 {
		d = bC
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(J)+156))
	*(*int32)(unsafe.Add(a, uint32(I)+1432)) = dv
	*(*int32)(unsafe.Add(a, uint32(J)+156)) = ar
	d = bC
	goto h
Q:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	if S&int32(uint32(dp&8)>>3) != 0 {
		goto ao
	}
	bD = 0
ap:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(bD))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	if uint32(T) < 3 {
		bM = d
		goto S
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bE = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	U = (T<<2 + 7) & 524280
	if base.B2i32(bE == 0)|base.B2i32(1024 < uint32(U)) != 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(x)))
	bG = bF + U
	if uint32(dz) < uint32(bG) {
		goto aq
	}
	bJ = bF
	bK = bG
ar:
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bJ
	o = d
	goto i
ao:
	bD = 8
	goto ap
k:
	m.StepsLeft = b - 1
	bL = Fn3406(m, dy+996, U, base.B2i32(bE != 0))
	a = m.M
	b = m.StepsLeft
	if bL != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	at = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(at))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
	goto R
aq:
	m.StepsLeft = b - 1
	dA = Fn3680(m, x)
	a = m.M
	b = m.StepsLeft
	if dA != 99 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	bI = bH + U
	dB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(dB) < uint32(bI) {
		goto k
	}
	bJ = bH
	bK = bI
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bL
	o = d
	goto i
U:
	au = o + 8
	goto V
W:
	av = au
	goto X
ai:
	bQ = l1
	goto aj
ak:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(V)+8)))
	if bR == 2 {
		goto at
	}
	u = cs
au:
	bS = S & int32(uint32(dF&8)>>3)
	bT = c + 32
	aH = u & 4294967295
	ct = aH * aH
	Y = 32
	aI = int64(uint64(u) >> (uint(Y) % 64))
	aJ = aH * aI
	aK = aJ + aJ
	cu = ct + aK<<(uint(Y)%64)
	*(*int64)(unsafe.Add(a, uint32(bT))) = cu
	cv = u * 0
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(cu) < uint64(ct))) + (aI*aI + (base.I64_extend_i32_u(base.B2i32(uint64(aK) < uint64(aJ)))<<(uint(Y)%64) | int64(uint64(aK)>>(uint(Y)%64)))) + (cv + cv)
	if S != 0 {
		goto av
	}
	aL = 1
aw:
	ee = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if base.B2i32(ee == 0) == 0 {
		goto ax
	}
	ef = *(*int64)(unsafe.Add(a, uint32(c)+32))
	ay = ax
	aM = u
	aN = aL
	aO = ef
	K = ay
	cw = aM
	z = aN
	j = aO
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K&1 != 0 {
		goto az
	}
	s = z
aA:
	if uint32(K) <= 1 {
		goto aB
	}
	aQ = j & 4294967295
	cG = aQ * aQ
	Z = 32
	aR = int64(uint64(j) >> (uint(Z) % 64))
	aS = aQ * aR
	aT = aS + aS
	cH = cG + aT<<(uint(Z)%64)
	*(*int64)(unsafe.Add(a, uint32(c))) = cH
	cI = j * 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(cH) < uint64(cG))) + (aR*aR + (base.I64_extend_i32_u(base.B2i32(uint64(aT) < uint64(aS)))<<(uint(Z)%64) | int64(uint64(aT)>>(uint(Z)%64)))) + (cI + cI)
	ce = int32(uint32(K) >> 1)
	ej = *(*int64)(unsafe.Add(a, uint32(c)))
	ek = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if ek == 0 {
		ay = ce
		aM = j
		aN = s
		aO = ej
		K = ay
		cw = aM
		z = aN
		j = aO
		goto ay
	}
	aC = ce
	v = s
	w = j
u:
	aD = 0
	dX = base.B2i32(uint64(w) < 4294967296)
	if uint64(w) < 4294967296 {
		goto aC
	}
	cf = 2
aD:
	cg = 0
	m.StepsLeft = b - 1
	p = Fn5350(m, l0, cf, aD, cg)
	a = m.M
	b = m.StepsLeft
	if p == cg {
		goto v
	}
	ch = p + 8
	dY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(dZ) < 3 {
		goto aE
	}
	ci = dY
aF:
	*(*uint32)(unsafe.Add(a, uint32(ci))) = uint32(w)
	if uint64(w) < 4294967296 {
		goto v
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(d1) < 3 {
		goto aG
	}
	cj = d0
aH:
	el = int64(uint64(w) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(cj)+4)) = uint32(el)
v:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = p
	if p == 0 {
		r = aD
		goto b
	}
	d2 = base.B2i32(uint64(v) < 4294967296)
	if uint64(v) < 4294967296 {
		goto aI
	}
	ck = 2
aJ:
	cl = 0
	m.StepsLeft = b - 1
	q = Fn5350(m, l0, ck, bS, cl)
	a = m.M
	b = m.StepsLeft
	if q == cl {
		goto w
	}
	cm = q + 8
	d3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(d4) < 3 {
		goto aK
	}
	cn = d3
aL:
	*(*uint32)(unsafe.Add(a, uint32(cn))) = uint32(v)
	if uint64(v) < 4294967296 {
		goto w
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(d6) < 3 {
		goto aM
	}
	co = d5
aN:
	em = int64(uint64(v) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(co)+4)) = uint32(em)
w:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = q
	if q == 0 {
		r = aD
		goto b
	}
	cp = aC
	goto al
at:
	ed = int64(*(*uint32)(unsafe.Add(a, uint32(V)+12)))
	u = ed<<32 | cs
	goto au
av:
	aL = u
	goto aw
ax:
	aC = ax
	v = aL
	w = u
	goto u
az:
	bU = c + 16
	cx = 0
	cy = 4294967295
	cz = j & cy
	cA = z & cy
	cB = cz * cA
	P = 32
	cC = int64(uint64(j) >> (uint(P) % 64))
	cD = cA * cC
	cE = int64(uint64(z) >> (uint(P) % 64))
	aP = cD + cz*cE
	cF = cB + aP<<(uint(P)%64)
	*(*int64)(unsafe.Add(a, uint32(bU))) = cF
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(cF) < uint64(cB))) + (cC*cE + (base.I64_extend_i32_u(base.B2i32(uint64(aP) < uint64(cD)))<<(uint(P)%64) | int64(uint64(aP)>>(uint(P)%64)))) + (z*cx + cx*j)
	eg = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if base.B2i32(eg == 0) != 0 {
		eh = *(*int64)(unsafe.Add(a, uint32(c)+16))
		s = eh
		goto aA
	}
	aC = K
	v = z
	w = cw
	goto u
aB:
	dG = base.B2i32(uint64(s) < 4294967296)
	if uint64(s) < 4294967296 {
		goto aO
	}
	L = 2
aP:
	if 32769 <= uint32(L) {
		goto aQ
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1313)))
	if 0 < uint32(dJ) {
		goto aR
	}
	m.StepsLeft = b - 1
	dO = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	e = dO
l:
	if e != 0 {
		goto aS
	}
aT:
	ca = 0
aU:
	h = ca
m:
	if h == 0 {
		r = 0
		goto b
	}
	cb = h + 8
	dT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(dU) < 3 {
		goto aV
	}
	cc = dT
aW:
	*(*uint32)(unsafe.Add(a, uint32(cc))) = uint32(s)
	if uint64(s) < 4294967296 {
		goto aX
	}
	dV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(dW) < 3 {
		goto aY
	}
	cd = dV
aZ:
	ei = int64(uint64(s) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(cd)+4)) = uint32(ei)
	r = h
	goto b
aO:
	L = 1
	goto aP
aQ:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dH + bV
	bW = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, bW)
	a = m.M
	b = m.StepsLeft
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dI - bV
	h = bW
	goto m
aR:
	az = N + 1424
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dK = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	bX = aA + 24
	if !(uint32(bX) <= uint32(dK)) {
		m.StepsLeft = b - 1
		dN = Fn3395(m, l0, 1, 42, 16, az)
		a = m.M
		b = m.StepsLeft
		e = dN
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bX
	bY = 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = az | bY
	dL = *(*int32)(unsafe.Add(a, uint32(N)+1440))
	bZ = dL + bY
	*(*int32)(unsafe.Add(a, uint32(N)+1440)) = bZ
	b0 = aA + 8
	if bZ != 200 {
		e = b0
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(O)+156))
	*(*int32)(unsafe.Add(a, uint32(N)+1432)) = dM
	*(*int32)(unsafe.Add(a, uint32(O)+156)) = az
	e = b0
	goto l
aS:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	if bS != 0 {
		goto a0
	}
	b1 = 0
a1:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(b1))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	if uint32(L) < 3 {
		ca = e
		goto aU
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b2 = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	W = (L<<2 + 7) & 524280
	if base.B2i32(b2 == 0)|base.B2i32(1024 < uint32(W)) != 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dQ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	b4 = b3 + W
	if uint32(dQ) < uint32(b4) {
		goto a2
	}
	b7 = b3
	b8 = b4
a3:
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b7
	h = e
	goto m
a0:
	b1 = 8
	goto a1
n:
	m.StepsLeft = b - 1
	b9 = Fn3406(m, dP+996, W, base.B2i32(b2 != 0))
	a = m.M
	b = m.StepsLeft
	if b9 != 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(aB))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aB
	goto aT
a2:
	m.StepsLeft = b - 1
	dR = Fn3680(m, y)
	a = m.M
	b = m.StepsLeft
	if dR != 99 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(y)))
	b6 = b5 + W
	dS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(dS) < uint32(b6) {
		goto n
	}
	b7 = b5
	b8 = b6
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b9
	h = e
	goto m
aV:
	cc = cb
	goto aW
aX:
	r = h
	goto b
aY:
	cd = cb
	goto aZ
aC:
	cf = 1
	goto aD
aE:
	ci = ch
	goto aF
aG:
	cj = ch
	goto aH
aI:
	ck = 1
	goto aJ
aK:
	cn = cm
	goto aL
aM:
	co = cm
	goto aN
an:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aF
	goto t
}
func Fn5412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, dc, d, bb, dd, e, de, V, df, bc, bd, be, dg, dh, di, ah int32
	var dj, dk, dl, dm, dn, bf, W, bg, ai, do, dp, dq, dr, aj, ak, X int32
	var bh, bi, q, ds, bj, bk, dt, du, Y, dv, al, dw, f, dx, dy, dz int32
	var bl, dA, y, dB, am, bm, dC, an, dD, ao, bn, dE, ap, bo, aq, dF int32
	var dG, dH, dI, H, dJ, dK, dL, dM, dN, ar, bp, dO, as, dP, bq, dQ int32
	var dR, dS, br, dT, at, au, dU, g, dV, dW, dX, bs, dY, z, dZ, av int32
	var bt, d0, aw, d1, ax, bu, d2, ay, bv, az, d3, d4, d5, d6, I, d7 int32
	var d8, d9, ea, eb, bw, ec, bx, J, by, ed, ee, aA, ef, eg, eh, ei int32
	var aB, ej, ek, bz, bA, el, em, en, bB, bC, bD, eo, ep, eq, aC, er int32
	var h, es, et, eu, bE, ev, A, ew, aD, bF, ex, aE, ey, aF, bG, ez int32
	var aG, bH, aH, eA, eB, eC, eD, K, eE, eF, eG, eH, eI, b, eJ, bI int32
	var Z, eK, bJ, eL, v, eM, bK, bL, eN, eO, eP, eQ, aa, eR, eS, bM int32
	var B, eT, eU, bN, eV, eW, bO, eX, eY, s, bP, eZ, bQ, e0, e1, e2 int32
	var e3, e4, e5, p, aI, e6, bR, e7, bS, bT, e8, e9, bU, bV, fa, fb int32
	var w, r, fc, fd, fe, bW, bX, bY, aJ, ff, fg, fh, bZ, b0, fi, fj int32
	var fk, b1, fl, fm, fn, fo, fp, fq, aK, b2, fr, fs, j, b3, b4, aL int32
	var ft, b5, fu, b6, fv, fw, b7, b8, fx, b9, ca, cb, cc, fy, cd, ce int32
	var aM, cf, fz, cg, fA, ch, fB, fC, fD, fE, fF, fG, fH, fI, L, ci int32
	var cj, N, ab, fJ, aN, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, k int32
	var ck, C, cl, fU, fV, cm, aO, aP, aQ, cn, fW, fX, fY, fZ, f0, O int32
	var co, P, ac, f1, aR, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, l int32
	var cp, D, cq, gc, gd, cr, aS, aT, aU, cs, ge, gf, gg, gh, gi, gj int32
	var Q, ct, R, ad, gk, aV, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv int32
	var n, cu, E, cv, gw, gx, cw, aW, aX, aY, cx, gy, gz, gA, gB, gC int32
	var gD, cy, gE, gF, t, gG, o, gH, ae, F, gI, gJ, gK, cz, gL, gM int32
	var gN, cA, cB, cC, af, gO, gP, gQ, gR, S, gS, gT, aZ, gU, i, gV int32
	var gW, gX, cD, gY, G, gZ, a0, cE, g0, a1, g1, a2, cF, g2, a3, cG int32
	var a4, g3, g4, g5, g6, T, g7, g8, g9, ha, a5, hb, hc, U, hd, he int32
	var hf, hg, cH, cI, cJ int32
	var hh, hi, a6, hj, hk, ag, hl, a7, cK, cL, cM, hm, hn, cN, cO, cP int64
	var u, ho, hp, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, hq, hr, hs int64
	var c0, c1, ht, c2, hu, c3, c4, hv, hw, c5, hx, c6, a8, hy, c7, a9 int64
	var hz, c8, c9, da, db, ba, hA, hB, hC, hD, hE, hF, hG, hH, hI int64
	x = 0
	dc = m.G0
	d = dc - 128
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l1
	bb = 16
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l2 + bb
	hh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(base.B2i32(hh == -506806140923))
	dd = m.G0
	e = dd - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = x
	de = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(de)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	m.StepsLeft = c - 1
	V = Fn6851(m, l0, 25380976, 8637760, e+bb)
	a = m.M
	c = m.StepsLeft
	if V == x {
		goto G
	}
	bc = V + 16
	*(*int64)(unsafe.Add(a, uint32(bc))) = -541165879296
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if bd&512 != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 12
	di = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = di
	ai = bc
J:
	do = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(x|do) | -541165879288
	dp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = dq
	ak = dp
	X = dr
y:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	m.G0 = e + 32
	bh = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = X
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 48
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bi
	if X != 0 {
		goto K
	}
	cH = bi
	cI = x
	cJ = bh
L:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cH
	m.G0 = d + 128
	m.StepsLeft = c
	return cI
G:
	df = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
	aj = df
	ak = l0 + 12
	X = x
	goto y
q:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = V
	ah = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dj
	m.StepsLeft = c - 1
	dk = Fn1962(m, l0, e+24)
	a = m.M
	c = m.StepsLeft
	dl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	bf = 0
	if dk != 0 {
		goto M
	}
	W = bf
N:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ah
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bg
	if W == 0 {
		aj = bg
		ak = ah
		X = bf
		goto y
	}
	ai = W + 16
	goto J
H:
	if bd&1024 == 0 {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(be)+832)))
	if dg&1 != 0 {
		goto q
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(be)+961)))
	if dh != 0 {
		goto q
	}
	goto I
M:
	W = dl
	goto N
K:
	q = d + 56
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 32
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -523986010112
	bj = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bj
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ds
	bk = l2 + 8
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[7])))
	Y = d + 40
	m.StepsLeft = c - 1
	dv = Fn5181(m, l0, bk, du+1584, Y)
	a = m.M
	c = m.StepsLeft
	if dv == 0 {
		goto O
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	if a6&-17179869184 == -532575944704 {
		goto P
	}
	if a6&-4294967296 != -498216206336 {
		goto r
	}
	ar = base.I32_wrap_i64(a6)
	bp = *(*int32)(unsafe.Add(a, uint32(ar)))
	dO = *(*int32)(unsafe.Add(a, uint32(bp)))
	as = *(*int32)(unsafe.Add(a, uint32(dO)))
	if base.B2i32(as == 25515568)|base.B2i32(as == 25515592) != 0 {
		goto s
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+4)))
	if dP&48 == 0 {
		goto Q
	}
	br = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if br == 0 {
		goto r
	}
	dT = *(*int32)(unsafe.Add(a, uint32(br)+28))
	if dT != 0 {
		goto s
	}
r:
	m.StepsLeft = c - 1
	at = Fn6416(m, l0, 1, Y, 25355324)
	a = m.M
	c = m.StepsLeft
	if at != 0 {
		goto R
	}
S:
	au = 0
	dU = m.G0
	g = dU - 32
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l0 + 52
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = dV
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = au
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if dX < 2 {
		I = au
		goto j
	}
	bs = g + 24
	m.StepsLeft = c - 1
	dY = Fn6741(m, l0, bs)
	a = m.M
	c = m.StepsLeft
	if dY == 0 {
		I = au
		goto j
	}
	z = l0 + 1128
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if z == dZ {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d0
	aw = l0 + 1104
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aw == d1 {
		goto V
	}
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if z == d2 {
		goto X
	}
Y:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = az
	d3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if d3 != 0 {
		goto Z
	}
aa:
	m.StepsLeft = c - 1
	d5 = Fn1948(m, l0, 8637760, bs, q, g+12, 1)
	a = m.M
	c = m.StepsLeft
	if d5 == 0 {
		I = az
		goto j
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d+60)))
	hk = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	*(*int64)(unsafe.Add(a, uint32(d6-16))) = hk | -498216206336
	I = 1
j:
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	m.G0 = g + 32
	U = I
k:
	hd = *(*int32)(unsafe.Add(a, uint32(d)+32))
	he = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(hd))) = he
	hf = *(*int32)(unsafe.Add(a, uint32(d)+48))
	hg = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cH = hg
	cI = U
	cJ = hf
	goto L
O:
	al = 0
	dw = m.G0
	f = dw - 32
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l0 + 52
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dx
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = al
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if dz < 2 {
		H = al
		goto l
	}
	bl = f + 24
	m.StepsLeft = c - 1
	dA = Fn6741(m, l0, bl)
	a = m.M
	c = m.StepsLeft
	if dA == 0 {
		H = al
		goto l
	}
	y = l0 + 1128
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if y == dB {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dC
	an = l0 + 1104
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if an == dD {
		goto ad
	}
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if y == dE {
		goto af
	}
ag:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = aq
	dF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if dF != 0 {
		goto ah
	}
ai:
	m.StepsLeft = c - 1
	dH = Fn1948(m, l0, 8637760, bl, q, f+12, 1)
	a = m.M
	c = m.StepsLeft
	if dH == 0 {
		H = aq
		goto l
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d+60)))
	hi = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	*(*int64)(unsafe.Add(a, uint32(dI-16))) = hi | -498216206336
	H = 1
l:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM
	m.G0 = f + 32
	U = H
	goto k
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = am + 3816
	bm = *(*int32)(unsafe.Add(a, uint32(am)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bm
	*(*int32)(unsafe.Add(a, uint32(bm))) = y
	*(*int32)(unsafe.Add(a, uint32(am)+3820)) = y
	goto ac
ad:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ao + 3936
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bn
	*(*int32)(unsafe.Add(a, uint32(bn))) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+3940)) = an
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ap + 3816
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bo
	*(*int32)(unsafe.Add(a, uint32(bo))) = y
	*(*int32)(unsafe.Add(a, uint32(ap)+3820)) = y
	goto ag
ah:
	m.StepsLeft = c - 1
	dG = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if dG == 0 {
		H = aq
		goto l
	}
	goto ai
P:
	m.StepsLeft = c - 1
	dN = Fn1963(m, l0, q, 8637704)
	a = m.M
	c = m.StepsLeft
	if dN == 0 {
		U = x
		goto k
	}
	hj = int64(*(*uint32)(unsafe.Add(a, uint32(d)+56)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = hj | -498216206336
	U = 1
	goto k
s:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bj
	ag = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ag
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bw = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + bw
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 92
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = ag
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = ag
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = d + 120
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = ec
	J = d + 72
	by = d + 24
	ed = *(*int32)(unsafe.Add(a, uint32(J)))
	hl = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(ed-bw))) = hl
	ee = *(*int32)(unsafe.Add(a, uint32(J)))
	a7 = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(ee-8))) = a7
	if a7&-4294967296 != -498216206336 {
		goto t
	}
	aA = base.I32_wrap_i64(a7)
	ef = *(*int32)(unsafe.Add(a, uint32(aA)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+6)))
	if ei&2 == 0 {
		goto t
	}
	cK = *(*int64)(unsafe.Add(a, uint32(Y)))
	if cK&-4294967296 != -498216206336 {
		goto f
	}
	aB = base.I32_wrap_i64(cK)
	ej = *(*int32)(unsafe.Add(a, uint32(aB)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bz = *(*int32)(unsafe.Add(a, uint32(ek)))
	if base.B2i32(bz != 25515568)&base.B2i32(bz != 25515592) != 0 {
		goto f
	}
	cL = *(*int64)(unsafe.Add(a, uint32(aB+16)))
	if cL&96 != 0 {
		goto f
	}
	bA = base.I32_wrap_i64(cL)
	if bA&128|base.B2i32(bA&7 == 6) != 0 {
		goto f
	}
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(aB+32))))
	if cM == 0 {
		goto f
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cM))+8)))
	if el&14 == 0 {
		goto t
	}
f:
	em = *(*int32)(unsafe.Add(a, uint32(J)))
	en = *(*int32)(unsafe.Add(a, uint32(aA+56)))
	bB = *(*int32)(unsafe.Add(a, uint32(en)+840))
	if bB != 0 {
		goto aj
	}
	bC = aA
ak:
	*(*int64)(unsafe.Add(a, uint32(em-8))) = base.I64_extend_i32_u(bC) | -498216206336
t:
	m.StepsLeft = c - 1
	bD = Fn5155(m, l0, J, 0, bx)
	a = m.M
	c = m.StepsLeft
	if bD != 0 {
		goto al
	}
am:
	ep = *(*int32)(unsafe.Add(a, uint32(d)+92))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+96))
	*(*int32)(unsafe.Add(a, uint32(ep))) = eq
	if bD == 0 {
		goto an
	}
	eI = m.G0
	b = eI - 192
	m.G0 = b
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 8 | 4
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cN
	cO = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25380736
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bI = 56
	Z = l0 + bI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bJ = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b - -64
	v = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	eM = *(*int32)(unsafe.Add(a, uint32(bJ+bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(eM)+512))
	if bK != 0 {
		aa = bK
		goto z
	}
	bL = 0
	m.StepsLeft = c - 1
	eN = Fn6632(m, l0, b+72, 64, 1)
	a = m.M
	c = m.StepsLeft
	if eN == bL {
		aa = bL
		goto z
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eP = *(*int32)(unsafe.Add(a, uint32(eO+56)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+512))
	aa = eQ
z:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = v
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bM
	if aa == 0 {
		goto ao
	}
	m.StepsLeft = c - 1
	B = Fn1976(m, l0, b+176, by)
	a = m.M
	c = m.StepsLeft
	eT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if B == 0 {
		goto ap
	}
	bN = *(*int32)(unsafe.Add(a, uint32(B)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+4)))
	if eV&48 != 0 {
		goto A
	}
	eW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if eW == 25436536 {
		goto aq
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bN)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	if eY == 25380976 {
		goto A
	}
	s = B
ar:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+4)))
	if eZ&48 != 0 {
		goto as
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if e0 != 25437567 {
		goto at
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(s&-1048576)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+672))
	e3 = *(*int32)(unsafe.Add(a, uint32(bP)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if e2 == e4 {
		goto au
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+9)))
	if e5 != 0 {
		w = 0
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if p == 0 {
		w = p
		goto b
	}
	aI = p & -1048576
	e6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if e6 != 0 {
		w = p
		goto b
	}
	bR = aI - -64
	e7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bR+int32(uint32(p)>>6)&16380-256)))))
	bS = int32(uint32(p) >> 3)
	if int32(uint32(e7)>>(uint(bS)%32))&1 != 0 {
		w = p
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	e8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bT)+8))))
	if e8 != 0 {
		goto av
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	if e9 == 1 {
		w = p
		goto b
	}
	bU = 1
	bV = bS&131071 + bU
	fa = 0
	fb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bR+int32(uint32(bV)>>3)&32764-256)))))
	if int32(uint32(fb)>>(uint(bV)%32))&bU == fa {
		w = p
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, p)
	a = m.M
	c = m.StepsLeft
	w = p
b:
	r = w
m:
	if r != 0 {
		goto aw
	}
ax:
	if r != 0 {
		goto ay
	}
	bW = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, bW, 1)
	a = m.M
	c = m.StepsLeft
	S = bW
n:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gT
	m.G0 = b + 192
	if S == 0 {
		goto az
	}
	hI = int64(*(*uint32)(unsafe.Add(a, uint32(d)+56)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = hI | -498216206336
	a5 = 1
B:
	hb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hc
	U = a5
	goto k
Q:
	bq = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+132))
	m.StepsLeft = c - 1
	dS = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, bq, ar)
	a = m.M
	c = m.StepsLeft
	if dS == 0 {
		goto r
	}
	goto s
R:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	m.StepsLeft = c - 1
	Fn11038(m, l0, 12, d, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, at)
	a = m.M
	c = m.StepsLeft
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = av + 3816
	bt = *(*int32)(unsafe.Add(a, uint32(av)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bt
	*(*int32)(unsafe.Add(a, uint32(bt))) = z
	*(*int32)(unsafe.Add(a, uint32(av)+3820)) = z
	goto U
V:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ax + 3936
	bu = *(*int32)(unsafe.Add(a, uint32(ax)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bu
	*(*int32)(unsafe.Add(a, uint32(bu))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+3940)) = aw
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ay + 3816
	bv = *(*int32)(unsafe.Add(a, uint32(ay)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bv
	*(*int32)(unsafe.Add(a, uint32(bv))) = z
	*(*int32)(unsafe.Add(a, uint32(ay)+3820)) = z
	goto Y
Z:
	m.StepsLeft = c - 1
	d4 = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if d4 == 0 {
		I = az
		goto j
	}
	goto aa
aj:
	bC = bB
	goto ak
al:
	eo = *(*int32)(unsafe.Add(a, uint32(J)))
	hm = *(*int64)(unsafe.Add(a, uint32(eo-16)))
	*(*int64)(unsafe.Add(a, uint32(by))) = hm
	goto am
an:
	aC = 0
	er = m.G0
	h = er - 32
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l0 + 52
	es = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = es
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aC
	et = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if eu < 2 {
		K = aC
		goto o
	}
	bE = h + 24
	m.StepsLeft = c - 1
	ev = Fn6741(m, l0, bE)
	a = m.M
	c = m.StepsLeft
	if ev == 0 {
		K = aC
		goto o
	}
	A = l0 + 1128
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if A == ew {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ex
	aE = l0 + 1104
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aE == ey {
		goto aC
	}
aD:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if A == ez {
		goto aE
	}
aF:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = aH
	eA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if eA != 0 {
		goto aG
	}
aH:
	m.StepsLeft = c - 1
	eC = Fn1948(m, l0, 8637760, bE, q, h+12, 1)
	a = m.M
	c = m.StepsLeft
	if eC == 0 {
		K = aH
		goto o
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d+60)))
	hn = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	*(*int64)(unsafe.Add(a, uint32(eD-16))) = hn | -498216206336
	K = 1
o:
	eE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	eH = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eH
	m.G0 = h + 32
	a5 = K
	goto B
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aD + 3816
	bF = *(*int32)(unsafe.Add(a, uint32(aD)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bF
	*(*int32)(unsafe.Add(a, uint32(bF))) = A
	*(*int32)(unsafe.Add(a, uint32(aD)+3820)) = A
	goto aB
aC:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aF + 3936
	bG = *(*int32)(unsafe.Add(a, uint32(aF)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bG
	*(*int32)(unsafe.Add(a, uint32(bG))) = aE
	*(*int32)(unsafe.Add(a, uint32(aF)+3940)) = aE
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aG + 3816
	bH = *(*int32)(unsafe.Add(a, uint32(aG)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bH
	*(*int32)(unsafe.Add(a, uint32(bH))) = A
	*(*int32)(unsafe.Add(a, uint32(aG)+3820)) = A
	goto aF
aG:
	m.StepsLeft = c - 1
	eB = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if eB == 0 {
		K = aH
		goto o
	}
	goto aH
ao:
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	S = 0
	goto n
ap:
	S = 0
	goto n
C:
	bY = b + 48
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(bY))) = cP
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -541165879295
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -541165879283
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bX
	ff = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ff
	u = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25377980
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 25380848
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b - -64 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Z
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fh
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 25376204
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = cP
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	b0 = b + 180
	fi = *(*int32)(unsafe.Add(a, uint32(bZ)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	m.StepsLeft = c - 1
	fk = m.T0[fj].(func(*base.Module, int32, int32, int32, int32) int32)(m, bZ, l0, b0, b+184)
	a = m.M
	c = m.StepsLeft
	if fk == aJ {
		goto D
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if b1 != 0 {
		goto aI
	}
	aK = 0
aJ:
	b2 = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -541165879296
	ho = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hp
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	if cQ == 0 {
		goto aK
	}
	cR = cQ | -498216206336
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+184)))
	if cS == 0 {
		goto aM
	}
	cT = cS | -498216206336
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cT
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+56)))
	if cU == 0 {
		goto aO
	}
	cV = cU | -498216206336
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cV
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	if cW == 0 {
		goto aQ
	}
	cX = cW | -498216206336
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cX
	if aK != 0 {
		goto aS
	}
	cY = -532575944704
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cY
	fr = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(fr))) = fs
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cZ = *(*int64)(unsafe.Add(a, uint32(j+16)))
	b3 = base.I32_wrap_i64(cZ)
	if b3&1 != 0 {
		goto aU
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fB = *(*int32)(unsafe.Add(a, uint32(j)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	if ch != fD {
		goto a
	}
	ht = int64(*(*uint32)(unsafe.Add(a, uint32(j+28))))
	if ht<<32 != -523986010112 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if base.B2i32(c2&156 == 0) == 0 {
		goto aV
	}
aW:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	c4 = c3 & -4294967296
	if c4 != -532575944704 {
		goto aX
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fH != 0 {
		goto a
	}
aY:
	fI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if fI != 0 {
		goto a
	}
	hw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+148)))
	if hw<<32 != -532575944704 {
		goto a
	}
	if c4 == -532575944704 {
		goto aZ
	}
	c5 = 768
a0:
	*(*int64)(unsafe.Add(a, uint32(j+16))) = (c2<<16|cZ)&4294967039 | c5 | -541165879296
	hx = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hx
	L = 1
	ci = b + 168
	cj = j + 24
	c6 = *(*int64)(unsafe.Add(a, uint32(cj)))
	if uint64(c6) < 18446743571198377984 {
		goto g
	}
	N = base.I32_wrap_i64(c6)
	ab = N & -1048576
	fJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if fJ != 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	fK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)+8))))
	if fK == 0 {
		goto g
	}
	fL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab+int32(uint32(N)>>6)&16380-192)))))
	if int32(uint32(fL)>>(uint(int32(uint32(N)>>3))%32))&1 != 0 {
		goto g
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+16)))
	if fM == 1 {
		goto a1
	}
a2:
	fR = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(N&-4096)+4)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS<<2)+uint32(_consts[9])))
	m.StepsLeft = c - 1
	Fn3508(m, fR, N, fT)
	a = m.M
	c = m.StepsLeft
g:
	a8 = *(*int64)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(cj))) = a8
	if uint64(a8) < 18446743571198377984 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a8)&-1048576)))
	if k == 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(k)+188))
	if ck != j {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if uint32(L) < uint32(C) {
		goto a3
	}
	fV = *(*int32)(unsafe.Add(a, uint32(k)+196))
	cm = fV + C
	if uint32(cm) < uint32(L) {
		goto u
	}
	aO = 2
	aP = cm
a4:
	if uint32(L) < uint32(C) {
		goto a5
	}
	aQ = C
a6:
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = aQ
	if uint32(aO) < uint32(aP) {
		goto a7
	}
	cn = aO
a8:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = cn - aQ
a9:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hy
	O = 4
	co = j + 48
	c7 = *(*int64)(unsafe.Add(a, uint32(co)))
	if uint64(c7) < 18446743571198377984 {
		goto h
	}
	P = base.I32_wrap_i64(c7)
	ac = P & -1048576
	f1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if f1 != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	f2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)+8))))
	if f2 == 0 {
		goto h
	}
	f3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac+int32(uint32(P)>>6)&16380-192)))))
	if int32(uint32(f3)>>(uint(int32(uint32(P)>>3))%32))&1 != 0 {
		goto h
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+16)))
	if f4 == 1 {
		goto ba
	}
bb:
	f9 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(P&-4096)+4)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga<<2)+uint32(_consts[9])))
	m.StepsLeft = c - 1
	Fn3508(m, f9, P, gb)
	a = m.M
	c = m.StepsLeft
h:
	a9 = *(*int64)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(co))) = a9
	if uint64(a9) < 18446743571198377984 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a9)&-1048576)))
	if l == 0 {
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l)+188))
	if cp != j {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if uint32(O) < uint32(D) {
		goto bc
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l)+196))
	cr = gd + D
	if uint32(cr) < uint32(O) {
		goto v
	}
	aS = 5
	aT = cr
bd:
	if uint32(O) < uint32(D) {
		goto be
	}
	aU = D
bf:
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = aU
	if uint32(aS) < uint32(aT) {
		goto bg
	}
	cs = aS
bh:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = cs - aU
bi:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if gj&156 != 0 {
		goto bj
	}
	c8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+80)))
	if c8 == 0 {
		goto bk
	}
	c9 = c8 | -498216206336
bl:
	da = c9
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = da
	Q = 5
	ct = j + 56
	db = *(*int64)(unsafe.Add(a, uint32(ct)))
	if uint64(db) < 18446743571198377984 {
		goto i
	}
	R = base.I32_wrap_i64(db)
	ad = R & -1048576
	gk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if gk != 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	gl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV)+8))))
	if gl == 0 {
		goto i
	}
	gm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad+int32(uint32(R)>>6)&16380-192)))))
	if int32(uint32(gm)>>(uint(int32(uint32(R)>>3))%32))&1 != 0 {
		goto i
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+16)))
	if gn == 1 {
		goto bn
	}
bo:
	gt = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(R&-4096)+4)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu<<2)+uint32(_consts[9])))
	m.StepsLeft = c - 1
	Fn3508(m, gt, R, gv)
	a = m.M
	c = m.StepsLeft
i:
	ba = *(*int64)(unsafe.Add(a, uint32(b+168)))
	*(*int64)(unsafe.Add(a, uint32(ct))) = ba
	if uint64(ba) < 18446743571198377984 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ba)&-1048576)))
	if n == 0 {
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n)+188))
	if cu != j {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+192))
	if uint32(Q) < uint32(E) {
		goto bp
	}
	gx = *(*int32)(unsafe.Add(a, uint32(n)+196))
	cw = gx + E
	if uint32(cw) < uint32(Q) {
		goto w
	}
	aW = 6
	aX = cw
bq:
	if uint32(Q) < uint32(E) {
		goto br
	}
	aY = E
bs:
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = aY
	if uint32(aW) < uint32(aX) {
		goto bt
	}
	cx = aW
bu:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = cx - aY
bv:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cy = gD + 16
	hA = *(*int64)(unsafe.Add(a, uint32(cy)))
	*(*int64)(unsafe.Add(a, uint32(cy))) = hA&4294967291 | -541165879292
	af = 1
x:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	gR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gR
	S = af
	goto n
A:
	bX = B
	goto C
aq:
	bO = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 123, bO, 1)
	a = m.M
	c = m.StepsLeft
	S = bO
	goto n
as:
	r = s
	goto m
at:
	r = s
	goto m
au:
	r = s
	goto m
av:
	m.StepsLeft = c - 1
	Fn3537(m, p)
	a = m.M
	c = m.StepsLeft
	r = p
	goto m
aw:
	if r != s {
		s = r
		goto ar
	}
	goto ax
ay:
	fc = *(*int32)(unsafe.Add(a, uint32(r)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	if fe == 25380976 {
		bX = r
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = b - -64
	gG = m.G0
	o = gG - 48
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = 0
	gH = 45
	*(*uint8)(unsafe.Add(a, uint32(o)+40)) = uint8(gH)
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = 0
	ae = o + 32
	m.StepsLeft = c - 1
	F = Fn6851(m, l0, 25377664, 8637760, ae)
	a = m.M
	c = m.StepsLeft
	if F != 0 {
		goto bw
	}
bx:
	m.G0 = o + 48
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = F
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cz
	if F == 0 {
		goto by
	}
	m.StepsLeft = c - 1
	gL = Fn1971(m, l0, b2, b+176)
	a = m.M
	c = m.StepsLeft
	gM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cA = gN
	cB = gL
	cC = gM
bz:
	*(*int32)(unsafe.Add(a, uint32(cC))) = cA
	af = cB
	goto x
D:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gF
	af = aJ
	goto x
aI:
	fl = *(*int32)(unsafe.Add(a, uint32(b1+56)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	m.StepsLeft = c - 1
	fp = Fn6436(m, fo, l0, b0)
	a = m.M
	c = m.StepsLeft
	if fp == 0 {
		goto D
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aK = fq
	goto aJ
aK:
	cR = -532575944704
	goto aL
aM:
	cT = -532575944704
	goto aN
aO:
	cV = -532575944704
	goto aP
aQ:
	cX = -532575944704
	goto aR
aS:
	cY = base.I64_extend_i32_u(aK) | -498216206336
	goto aT
aU:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	hr = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if base.I32_wrap_i64(hq|hr) != 0 {
		goto a
	}
	hs = int64(*(*uint32)(unsafe.Add(a, uint32(b)+148)))
	if hs<<32 != -532575944704 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aL != 0 {
		goto bA
	}
bB:
	if b3&2 != 0 {
		goto bC
	}
	b7 = 40
bD:
	c1 = *(*int64)(unsafe.Add(a, uint32(b - -64 + b7)))
	if c1&-4294967296 == -498216206336 {
		goto bE
	}
bF:
	m.StepsLeft = c - 1
	fA = Fn1970(m, l0, b2, b - -64)
	a = m.M
	c = m.StepsLeft
	af = fA
	goto x
bA:
	ft = *(*int32)(unsafe.Add(a, uint32(aL)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(b5)))
	if fu != 25380976 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(aL+40)))
	if c0&-4294967296 != -498216206336 {
		goto E
	}
	b6 = base.I32_wrap_i64(c0)
	if b6 == 0 {
		goto E
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b6+16)))
	if fv != 0 {
		goto a
	}
E:
	fw = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if fw != b4 {
		goto a
	}
	goto bB
bC:
	b7 = 32
	goto bD
bE:
	b8 = base.I32_wrap_i64(c1)
	fx = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(fx)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ca == 25455664 {
		goto bG
	}
	aM = ca
	cf = b9
bH:
	if aM != 25515568 {
		goto bI
	}
bJ:
	fz = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	cg = fz
bK:
	if cg != b4 {
		goto a
	}
	goto bF
bG:
	cb = b8
bL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(cb+16)))
	fy = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(fy)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ce == 25455664 {
		cb = cc
		goto bL
	}
	aM = ce
	cf = cd
	goto bH
bI:
	if aM != 25515592 {
		cg = 0
		goto bK
	}
	goto bJ
aV:
	hu = int64(*(*uint32)(unsafe.Add(a, uint32(b)+80)))
	if hu != 0 {
		goto a
	}
	goto aW
aX:
	fE = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	fF = *(*int32)(unsafe.Add(a, uint32(fE+56)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	if fG != base.I32_wrap_i64(c3) {
		goto a
	}
	hv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+112)))
	if hv == 0 {
		goto aY
	}
	goto a
aZ:
	c5 = 256
	goto a0
a1:
	fN = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+68))
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP+172)))
	if fO != fQ {
		goto g
	}
	goto a2
bM:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto a9
u:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if fW != 1 {
		goto c
	}
	fX = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if fX != 0 {
		goto c
	}
	if ck != 0 {
		goto bN
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = j
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+172))
	f0 = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if uint32(fZ) < uint32(f0) {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3388(m, k, 21)
	a = m.M
	c = m.StepsLeft
	goto c
a3:
	cl = 2
	if uint32(cl) < uint32(C) {
		goto u
	}
	fU = *(*int32)(unsafe.Add(a, uint32(k)+196))
	aO = cl
	aP = fU + C
	goto a4
a5:
	aQ = L
	goto a6
a7:
	cn = aP
	goto a8
bN:
	m.StepsLeft = c - 1
	fY = Fn1126(m, k+160, k+188)
	a = m.M
	c = m.StepsLeft
	if fY == 0 {
		goto bM
	}
	goto bO
ba:
	f5 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+68))
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7+172)))
	if f6 != f8 {
		goto h
	}
	goto bb
bP:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto bi
v:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if ge != 1 {
		goto d
	}
	gf = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if gf != 0 {
		goto d
	}
	if cp != 0 {
		goto bQ
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = j
	gh = *(*int32)(unsafe.Add(a, uint32(l)+172))
	gi = *(*int32)(unsafe.Add(a, uint32(l)+184))
	if uint32(gh) < uint32(gi) {
		goto d
	}
	m.StepsLeft = c - 1
	Fn3388(m, l, 21)
	a = m.M
	c = m.StepsLeft
	goto d
bc:
	cq = 5
	if uint32(cq) < uint32(D) {
		goto v
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l)+196))
	aS = cq
	aT = gc + D
	goto bd
be:
	aU = O
	goto bf
bg:
	cs = aT
	goto bh
bQ:
	m.StepsLeft = c - 1
	gg = Fn1126(m, l+160, l+188)
	a = m.M
	c = m.StepsLeft
	if gg == 0 {
		goto bP
	}
	goto bR
bj:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+128))
	da = hz
	goto bm
bk:
	c9 = -532575944704
	goto bl
bn:
	gp = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+68))
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr+172)))
	if gq != gs {
		goto i
	}
	goto bo
bS:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto bv
w:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if gy != 1 {
		goto e
	}
	gz = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if gz != 0 {
		goto e
	}
	if cu != 0 {
		goto bT
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+188)) = j
	gB = *(*int32)(unsafe.Add(a, uint32(n)+172))
	gC = *(*int32)(unsafe.Add(a, uint32(n)+184))
	if uint32(gB) < uint32(gC) {
		goto e
	}
	m.StepsLeft = c - 1
	Fn3388(m, n, 21)
	a = m.M
	c = m.StepsLeft
	goto e
bp:
	cv = 6
	if uint32(cv) < uint32(E) {
		goto w
	}
	gw = *(*int32)(unsafe.Add(a, uint32(n)+196))
	aW = cv
	aX = gw + E
	goto bq
br:
	aY = Q
	goto bs
bt:
	cx = aX
	goto bu
bT:
	m.StepsLeft = c - 1
	gA = Fn1126(m, n+160, n+188)
	a = m.M
	c = m.StepsLeft
	if gA == 0 {
		goto bS
	}
	goto bU
bw:
	gI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	hB = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = hC
	gJ = *(*int32)(unsafe.Add(a, uint32(t)+48))
	gK = *(*int32)(unsafe.Add(a, uint32(t)+56))
	hD = *(*int64)(unsafe.Add(a, uint32(t)+72))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(t)+80))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = hE
	m.StepsLeft = c - 1
	Fn2035(m, F, gI, ae, o+24, gJ, gK, o+16, o+8)
	a = m.M
	c = m.StepsLeft
	hF = int64(*(*uint32)(unsafe.Add(a, uint32(t)+24)))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = hF | -541165879296
	m.StepsLeft = c - 1
	Fn1121(m, F, 9, ae)
	a = m.M
	c = m.StepsLeft
	hG = *(*int64)(unsafe.Add(a, uint32(t)+64))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = hG
	m.StepsLeft = c - 1
	Fn1121(m, F, 10, ae)
	a = m.M
	c = m.StepsLeft
	goto bx
by:
	cA = cz
	cB = 0
	cC = v
	goto bz
az:
	aZ = 0
	gU = m.G0
	i = gU - 32
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l0 + 52
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = gV
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aZ
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if gX < 2 {
		T = aZ
		goto p
	}
	cD = i + 24
	m.StepsLeft = c - 1
	gY = Fn6741(m, l0, cD)
	a = m.M
	c = m.StepsLeft
	if gY == 0 {
		T = aZ
		goto p
	}
	G = l0 + 1128
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if G == gZ {
		goto bV
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g0
	a1 = l0 + 1104
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if a1 == g1 {
		goto bX
	}
bY:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if G == g2 {
		goto bZ
	}
b0:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = a4
	g3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if g3 != 0 {
		goto b1
	}
F:
	m.StepsLeft = c - 1
	g5 = Fn1948(m, l0, 8637760, cD, q, i+12, 1)
	a = m.M
	c = m.StepsLeft
	if g5 == 0 {
		T = a4
		goto p
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(d+60)))
	hH = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	*(*int64)(unsafe.Add(a, uint32(g6-16))) = hH | -498216206336
	T = 1
p:
	g7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ha = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(g9))) = ha
	m.G0 = i + 32
	a5 = T
	goto B
bV:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = a0 + 3816
	cE = *(*int32)(unsafe.Add(a, uint32(a0)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cE
	*(*int32)(unsafe.Add(a, uint32(cE))) = G
	*(*int32)(unsafe.Add(a, uint32(a0)+3820)) = G
	goto bW
bX:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = a2 + 3936
	cF = *(*int32)(unsafe.Add(a, uint32(a2)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cF
	*(*int32)(unsafe.Add(a, uint32(cF))) = a1
	*(*int32)(unsafe.Add(a, uint32(a2)+3940)) = a1
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = a3 + 3816
	cG = *(*int32)(unsafe.Add(a, uint32(a3)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cG
	*(*int32)(unsafe.Add(a, uint32(cG))) = G
	*(*int32)(unsafe.Add(a, uint32(a3)+3820)) = G
	goto b0
b1:
	m.StepsLeft = c - 1
	g4 = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if g4 == 0 {
		T = a4
		goto p
	}
	goto F
	goto F
}
func Fn6149(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var au, cB, u, Q, E, av, aw, ax, ay, az, aA, aB, aC, aD, aE float64
	var cC, g, cD, h, cE, aF, aG, v, cF, cG, aH, cH, cI, cJ, cK, l int32
	var aI, cL, cM, aJ, cN, cO, cP, cQ, cR, cS, cT, aK, cU, cV, F, aL int32
	var aM, aN, S, cW, T, cX, cY, aO, cZ, c0, aP, c1, aQ, j, c2, aR int32
	var G, aS, aT, c3, aU, aV, w, i, aW, k, c4, c5, aX, c6, c7, c8 int32
	var c9, n, aY, da, db, aZ, dc, dd, de, df, dg, dh, di, dj, dk, H int32
	var a0, a1, a2, U, dl, a3, dm, V, x, dn, a4, R, do, d, e, b int32
	var dp, dq, W, a5, a6, a7, dr, ds, dt, a8, du, dv, a9, dw, dx, ba int32
	var dy, dz, bb, dA, dB, bc, dC, dD, bd, dE, dF, be, y, dG, dH, bf int32
	var dI, dJ, dK, dL, o, bg, dM, dN, bh, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, I, bi, bj, bk, X, dX, bl, dY, bm, dZ, Y, Z, bn, bo int32
	var z, d0, d1, bp, d2, d3, d4, d5, p, bq, d6, d7, br, d8, d9, ea int32
	var eb, ec, ed, ee, ef, eg, J, bs, bt, bu, aa, eh, bv, ei, bw, ej int32
	var ab, ac, bx, ek, el, by, em, en, bz, A, eo, ep, bA, eq, er, es int32
	var et, q, bB, eu, ev, bC, ew, ex, ey, ez, eA, eB, eC, eD, eE, K int32
	var bD, bE, bF, ad, eF, bG, eG, bH, eH, ae, af, bI, bJ, B, eI, eJ int32
	var bK, eK, eL, eM, eN, r, bL, eO, eP, bM, eQ, eR, eS, eT, eU, eV int32
	var eW, eX, eY, L, bN, bO, bP, ag, eZ, bQ, e0, bR, e1, ah, ai, bS int32
	var e2, e3, bT, e4, e5, bU, e6, e7, bV, e8, e9, bW, fa, fb, bX, C int32
	var fc, fd, bY, fe, ff, fg, fh, s, bZ, fi, fj, b0, fk, fl, fm, fn int32
	var fo, fp, fq, fr, fs, N, b1, b2, b3, aj, ft, b4, fu, b5, fv, ak int32
	var al, fw, b6, b7, D, fx, fy, b8, fz, fA, fB, fC, t, b9, fD, fE int32
	var ca, fF, fG, fH, fI, fJ, fK, fL, fM, fN, O, cb, cc, cd, am, fO int32
	var ce, fP, cf, fQ, an, ao, fR, cg, fS, fT, ch, fU, ap, fV, fW int32
	var ci, cj, ck, P, aq, cl, cm, fX, fY, fZ, f0, f1, f2, ar, cn, co int64
	var cp, cq, f3, as, cr, cs, ct, cu, f4, f5, f6, f7, f8, f9, at, cv int64
	var cw, cx, cy, ga, gb, f int64
	var cz, cA float32
	au = float64(0)
	cC = m.G0
	g = cC - 32
	m.G0 = g
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(cD-8)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = h
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + aF
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0 + aF
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cE
	aG = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if aG != 0 {
		j = aG
		goto r
	}
	v = 0
	cF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF-16))))
	if cG&8 != 0 {
		l = v
		goto c
	}
	ci = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if ci&-4294967296 == -515396075520 {
		l = v
		goto c
	}
	aH = base.I32_wrap_i64(ci)
	if aH == 0 {
		l = v
		goto c
	}
	cj = *(*int64)(unsafe.Add(a, uint32(aH+40)))
	if base.B2i32(cj&8 == 0) == 0 {
		goto A
	}
	if cj&16 == 0 {
		l = v
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if cH != 0 {
		l = v
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if cI != 0 {
		l = v
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(h+56)))
	if cJ != 0 {
		l = 1
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	l = base.B2i32(cK != 0)
c:
	aI = l
B:
	if aI == 0 {
		goto C
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ-16))))
	if c0&8 != 0 {
		goto n
	}
	ck = *(*int64)(unsafe.Add(a, uint32(aO+16)))
	if ck&-4294967296 == -515396075520 {
		goto n
	}
	aP = base.I32_wrap_i64(ck)
	if aP == 0 {
		goto n
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aP+40))))
	if c1&8 != 0 {
		aQ = 602
		goto D
	}
n:
	aQ = 605
D:
	m.StepsLeft = c - 1
	Fn11038(m, l0, aQ, 0, 1)
	a = m.M
	c = m.StepsLeft
	ap = 0
s:
	fV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fW
	m.G0 = g + 32
	m.StepsLeft = c
	return ap
a:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8593623
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ap = 1
	goto s
r:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(c2) < 2 {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	aq = P & -4294967296
	if aq == -523986010112 {
		goto t
	}
	if aq == -541165879296 {
		goto E
	}
	if uint64(P) < 18446743528248705024 {
		goto F
	}
	if aq != -489626271744 {
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(P))))
	if aT&2048 == 0 {
		goto u
	}
	E = base.F64_convert_i32_u(int32(uint32(aT) >> 16))
o:
	av = base.F64_convert_i32_u(j)
	if base.F64_lt(av, E) != 0 {
		goto G
	}
	aw = E
H:
	w = base.I32_trunc_sat_f64_u(aw)
p:
	i = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if aW == 0 {
		goto I
	}
	V = aW
J:
	if uint32(V) < uint32(j) {
		x = V
		goto l
	}
	R = j
v:
	if uint32(w) < uint32(R) {
		d = R
		e = w
		goto w
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(do-16))) = -515396075520
	goto m
A:
	aI = 1
	goto B
C:
	cL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL-16))))
	if cM&8 == 0 {
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h+16)))
	cN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if cP != 25489056 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if cQ == 0 {
		goto q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aJ+16)))
	cS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cR)+8))))
	cT = *(*int32)(unsafe.Add(a, uint32(h+32)))
	aK = cS - cT
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	F = *(*int32)(unsafe.Add(a, uint32(cV)))
	if base.B2i32(uint32(F) < 25493792)|base.B2i32(25494656 <= uint32(F)) != 0 {
		goto K
	}
	aL = 25494368
	if uint32(F) < uint32(aL) {
		goto L
	}
	aM = aL
M:
	if uint32(F) < 25494080 {
		goto N
	}
	aN = aM
O:
	S = base.I32_div_s(F-aN, int32(24))
	if base.B2i32(14 < uint32(S))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(S)%32))&1 == 0) != 0 {
		goto P
	}
	cW = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[40])))
	T = cW
Q:
	cX = base.I32_div_u_s(aK, T)
	if uint32(T) <= uint32(aK) {
		j = cX
		goto r
	}
q:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(cY-16))) = -515396075520
	goto m
P:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
K:
	T = 1
	goto Q
L:
	aM = 25494080
	goto M
N:
	aN = 25493792
	goto O
w:
	b = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(b)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	W = *(*int32)(unsafe.Add(a, uint32(dq)))
	a5 = 25494368
	if uint32(W) < uint32(a5) {
		goto R
	}
	a6 = a5
S:
	if uint32(W) < 25494080 {
		goto T
	}
	a7 = a6
U:
	dr = base.I32_div_s(W-a7, int32(24))
	switch dr {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	case 7:
		goto ac
	case 8:
		goto ad
	case 9:
		goto ae
	case 10:
		goto af
	case 11:
		goto ag
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
t:
	d = j
	e = 0
	goto w
ah:
	aU = 0
	if uint32(aU-G) <= uint32(j) {
		goto ai
	}
	aV = aU
aj:
	w = aV
	goto p
E:
	G = base.I32_wrap_i64(P)
	if G < 0 {
		goto ah
	}
	if uint32(j) < uint32(G) {
		goto ak
	}
	aS = G
al:
	w = aS
	goto p
ak:
	aS = j
	goto al
am:
	ap = 0
	goto s
an:
	ax = float64(0)
	ay = base.F64_add(Q, base.F64_convert_i32_u(j))
	if base.F64_lt(ay, ax) != 0 {
		goto ao
	}
	az = ay
ap:
	w = base.I32_trunc_sat_f64_u(az)
	goto p
F:
	u = base.F64_reinterpret_i64(P)
aq:
	if base.F64_eq(u, float64(0)) != 0 {
		E = au
		goto o
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(u)&9223372036854775807) {
		goto ar
	}
	Q = base.F64_add(base.F64_trunc(u), float64(0))
as:
	if base.F64_ge(Q, float64(0)) == 0 {
		goto an
	}
	E = Q
	goto o
u:
	m.StepsLeft = c - 1
	c3 = Fn1672(m, l0, aR+8, g+24)
	a = m.M
	c = m.StepsLeft
	if c3 == 0 {
		goto am
	}
	cB = *(*float64)(unsafe.Add(a, uint32(g)+24))
	u = cB
	goto aq
ar:
	if base.F64_eq(u, u) != 0 {
		Q = u
		goto as
	}
	E = au
	goto o
G:
	aw = av
	goto H
ao:
	az = ax
	goto ap
ai:
	aV = G + j
	goto aj
l:
	if uint32(j) <= uint32(w) {
		R = x
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dn != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
I:
	k = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4-16))))
	if c5&8 != 0 {
		n = k
		goto d
	}
	cl = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if cl&-4294967296 == -515396075520 {
		n = k
		goto d
	}
	aX = base.I32_wrap_i64(cl)
	if aX == 0 {
		n = k
		goto d
	}
	cm = *(*int64)(unsafe.Add(a, uint32(aX+40)))
	if base.B2i32(cm&8 == 0) == 0 {
		goto au
	}
	if cm&16 == 0 {
		n = k
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if c6 != 0 {
		n = k
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if c7 != 0 {
		n = k
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i+56)))
	if c8 != 0 {
		n = 1
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	n = base.B2i32(c9 != 0)
d:
	aY = n
av:
	if aY != 0 {
		x = k
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(i)+12))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da-16))))
	if db&8 == 0 {
		x = k
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i+16)))
	dc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	if de != 25489056 {
		x = k
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if df == 0 {
		x = k
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aZ+16)))
	dh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dg)+8))))
	di = *(*int32)(unsafe.Add(a, uint32(i+32)))
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	H = *(*int32)(unsafe.Add(a, uint32(dk)))
	if base.B2i32(uint32(H) < 25493792)|base.B2i32(25494656 <= uint32(H)) != 0 {
		goto aw
	}
	a0 = 25494368
	if uint32(H) < uint32(a0) {
		goto ax
	}
	a1 = a0
ay:
	if uint32(H) < 25494080 {
		goto az
	}
	a2 = a1
aA:
	U = base.I32_div_s(H-a2, int32(24))
	if base.B2i32(14 < uint32(U))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(U)%32))&1 == 0) != 0 {
		goto aB
	}
	dl = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[40])))
	a3 = dl
aC:
	dm = base.I32_div_u_s(dh-di, a3)
	V = dm
	goto J
au:
	aY = 1
	goto av
aB:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	a3 = 1
	goto aC
ax:
	a1 = 25494080
	goto ay
az:
	a2 = 25493792
	goto aA
at:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	fX = int64(*(*uint32)(unsafe.Add(a, uint32(a4)+4)))
	if fX<<32 != -523986010112 {
		R = x
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(a4-16))) = -515396075519
	goto m
b:
	fU = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(fU-16))) = int64(uint64(f^-1)>>63) | -515396075520
	goto m
V:
	fS = *(*int32)(unsafe.Add(a, uint32(l1)))
	fT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if fT != 0 {
		goto aD
	}
	ch = 8637704
aE:
	m.StepsLeft = c - 1
	gb = Fn6324(m, b, e, d, ch)
	a = m.M
	c = m.StepsLeft
	f = gb
	goto b
ag:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e9 != 0 {
		goto aF
	}
	bW = 8637704
aG:
	at = *(*int64)(unsafe.Add(a, uint32(bW)))
	if 18446743528248705023 < uint64(at) {
		goto x
	}
	aE = base.F64_reinterpret_i64(at)
	if base.F64_eq(aE, aE) != 0 {
		goto x
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa-16))))
	if fb&8 != 0 {
		goto aH
	}
	if uint32(d) <= uint32(e) {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if b7 != 0 {
		goto aI
	}
	D = 0
	fx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(fx-16))))
	if fy&8 != 0 {
		t = D
		goto e
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if cx&-4294967296 == -515396075520 {
		t = D
		goto e
	}
	b8 = base.I32_wrap_i64(cx)
	if b8 == 0 {
		t = D
		goto e
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b8+40)))
	if base.B2i32(cy&8 == 0) == 0 {
		goto aJ
	}
	if cy&16 == 0 {
		t = D
		goto e
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if fz != 0 {
		t = D
		goto e
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if fA != 0 {
		t = D
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if fB != 0 {
		t = 1
		goto e
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	t = base.B2i32(fC != 0)
e:
	b9 = t
aK:
	if b9 != 0 {
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD-16))))
	if fE&8 == 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b+16)))
	fF = *(*int32)(unsafe.Add(a, uint32(ca)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if fH != 25489056 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if fI == 0 {
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ca+16)))
	fK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fJ)+8))))
	fL = *(*int32)(unsafe.Add(a, uint32(b+32)))
	fM = *(*int32)(unsafe.Add(a, uint32(b)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	O = *(*int32)(unsafe.Add(a, uint32(fN)))
	if base.B2i32(uint32(O) < 25493792)|base.B2i32(25494656 <= uint32(O)) != 0 {
		goto aL
	}
	cb = 25494368
	if uint32(O) < uint32(cb) {
		goto aM
	}
	cc = cb
aN:
	if uint32(O) < 25494080 {
		goto aO
	}
	cd = cc
aP:
	am = base.I32_div_s(O-cd, int32(24))
	if base.B2i32(14 < uint32(am))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(am)%32))&1 == 0) != 0 {
		goto aQ
	}
	fO = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[40])))
	ce = fO
aR:
	fP = base.I32_div_u_s(fK-fL, ce)
	cf = fP
aS:
	if uint32(cf) < uint32(d) {
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b+40)))
	an = fQ + e<<1
	ao = e
aT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if uint32(fR&32767) <= 31744 {
		goto aU
	}
	f = base.I64_extend_i32_u(ao)
	goto b
af:
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e7 != 0 {
		goto aV
	}
	bV = 8637704
aW:
	f8 = *(*int64)(unsafe.Add(a, uint32(bV)))
	m.StepsLeft = c - 1
	f9 = Fn6322(m, b, e, d, f8)
	a = m.M
	c = m.StepsLeft
	f = f9
	goto b
ae:
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e5 != 0 {
		goto aX
	}
	bU = 8637704
aY:
	f6 = *(*int64)(unsafe.Add(a, uint32(bU)))
	m.StepsLeft = c - 1
	f7 = Fn6321(m, b, e, d, f6)
	a = m.M
	c = m.StepsLeft
	f = f7
	goto b
ad:
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e3 != 0 {
		goto aZ
	}
	bT = 8637704
a0:
	m.StepsLeft = c - 1
	f5 = Fn6314(m, b, e, d, bT)
	a = m.M
	c = m.StepsLeft
	f = f5
	goto b
ac:
	ek = *(*int32)(unsafe.Add(a, uint32(l1)))
	el = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if el != 0 {
		goto a1
	}
	by = 8637704
a2:
	as = *(*int64)(unsafe.Add(a, uint32(by)))
	if 18446743528248705023 < uint64(as) {
		goto y
	}
	aB = base.F64_reinterpret_i64(as)
	if base.F64_eq(aB, aB) != 0 {
		goto y
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+12))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em-16))))
	if en&8 != 0 {
		goto a3
	}
	if uint32(d) <= uint32(e) {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if bJ != 0 {
		goto a4
	}
	B = 0
	eI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(eI-16))))
	if eJ&8 != 0 {
		r = B
		goto f
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if ct&-4294967296 == -515396075520 {
		r = B
		goto f
	}
	bK = base.I32_wrap_i64(ct)
	if bK == 0 {
		r = B
		goto f
	}
	cu = *(*int64)(unsafe.Add(a, uint32(bK+40)))
	if base.B2i32(cu&8 == 0) == 0 {
		goto a5
	}
	if cu&16 == 0 {
		r = B
		goto f
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if eK != 0 {
		r = B
		goto f
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if eL != 0 {
		r = B
		goto f
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if eM != 0 {
		r = 1
		goto f
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	r = base.B2i32(eN != 0)
f:
	bL = r
a6:
	if bL != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO-16))))
	if eP&8 == 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b+16)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if eS != 25489056 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if eT == 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bM+16)))
	eV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eU)+8))))
	eW = *(*int32)(unsafe.Add(a, uint32(b+32)))
	eX = *(*int32)(unsafe.Add(a, uint32(b)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	L = *(*int32)(unsafe.Add(a, uint32(eY)))
	if base.B2i32(uint32(L) < 25493792)|base.B2i32(25494656 <= uint32(L)) != 0 {
		goto a7
	}
	bN = 25494368
	if uint32(L) < uint32(bN) {
		goto a8
	}
	bO = bN
a9:
	if uint32(L) < 25494080 {
		goto ba
	}
	bP = bO
bb:
	ag = base.I32_div_s(L-bP, int32(24))
	if base.B2i32(14 < uint32(ag))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ag)%32))&1 == 0) != 0 {
		goto bc
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[40])))
	bQ = eZ
bd:
	e0 = base.I32_div_u_s(eV-eW, bQ)
	bR = e0
be:
	if uint32(bR) < uint32(d) {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	ah = e1 + e<<3
	ai = e
bf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aD = *(*float64)(unsafe.Add(a, uint32(ah)))
	if base.F64_eq(aD, aD) != 0 {
		goto bg
	}
	f = base.I64_extend_i32_u(ai)
	goto b
ab:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)))
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dD != 0 {
		goto bh
	}
	bd = 8637704
bi:
	ar = *(*int64)(unsafe.Add(a, uint32(bd)))
	if 18446743528248705023 < uint64(ar) {
		goto z
	}
	aA = base.F64_reinterpret_i64(ar)
	if base.F64_eq(aA, aA) != 0 {
		goto z
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE-16))))
	if dF&8 != 0 {
		goto bj
	}
	if uint32(d) <= uint32(e) {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if bo != 0 {
		goto bk
	}
	z = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0-16))))
	if d1&8 != 0 {
		p = z
		goto g
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if cp&-4294967296 == -515396075520 {
		p = z
		goto g
	}
	bp = base.I32_wrap_i64(cp)
	if bp == 0 {
		p = z
		goto g
	}
	cq = *(*int64)(unsafe.Add(a, uint32(bp+40)))
	if base.B2i32(cq&8 == 0) == 0 {
		goto bl
	}
	if cq&16 == 0 {
		p = z
		goto g
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if d2 != 0 {
		p = z
		goto g
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if d3 != 0 {
		p = z
		goto g
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if d4 != 0 {
		p = 1
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	p = base.B2i32(d5 != 0)
g:
	bq = p
bm:
	if bq != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6-16))))
	if d7&8 == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b+16)))
	d8 = *(*int32)(unsafe.Add(a, uint32(br)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	if ea != 25489056 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if eb == 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(br+16)))
	ed = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ec)+8))))
	ee = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ef = *(*int32)(unsafe.Add(a, uint32(b)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	J = *(*int32)(unsafe.Add(a, uint32(eg)))
	if base.B2i32(uint32(J) < 25493792)|base.B2i32(25494656 <= uint32(J)) != 0 {
		goto bn
	}
	bs = 25494368
	if uint32(J) < uint32(bs) {
		goto bo
	}
	bt = bs
bp:
	if uint32(J) < 25494080 {
		goto bq
	}
	bu = bt
br:
	aa = base.I32_div_s(J-bu, int32(24))
	if base.B2i32(14 < uint32(aa))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aa)%32))&1 == 0) != 0 {
		goto bs
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[40])))
	bv = eh
bt:
	ei = base.I32_div_u_s(ed-ee, bv)
	bw = ei
bu:
	if uint32(bw) < uint32(d) {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b+40)))
	ab = ej + e<<2
	ac = e
bv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cA = *(*float32)(unsafe.Add(a, uint32(ab)))
	if base.F32_eq(cA, cA) != 0 {
		goto bw
	}
	f = base.I64_extend_i32_u(ac)
	goto b
aa:
	dA = *(*int32)(unsafe.Add(a, uint32(l1)))
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dB != 0 {
		goto bx
	}
	bc = 8637704
by:
	m.StepsLeft = c - 1
	f2 = Fn6318(m, b, e, d, bc)
	a = m.M
	c = m.StepsLeft
	f = f2
	goto b
Z:
	dy = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dz != 0 {
		goto bz
	}
	bb = 8637704
bA:
	m.StepsLeft = c - 1
	f1 = Fn6317(m, b, e, d, bb)
	a = m.M
	c = m.StepsLeft
	f = f1
	goto b
Y:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)))
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dx != 0 {
		goto bB
	}
	ba = 8637704
bC:
	m.StepsLeft = c - 1
	f0 = Fn6316(m, b, e, d, ba)
	a = m.M
	c = m.StepsLeft
	f = f0
	goto b
X:
	du = *(*int32)(unsafe.Add(a, uint32(l1)))
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dv != 0 {
		goto bD
	}
	a9 = 8637704
bE:
	m.StepsLeft = c - 1
	fZ = Fn6315(m, b, e, d, a9)
	a = m.M
	c = m.StepsLeft
	f = fZ
	goto b
W:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)))
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dt != 0 {
		goto bF
	}
	a8 = 8637704
bG:
	m.StepsLeft = c - 1
	fY = Fn6314(m, b, e, d, a8)
	a = m.M
	c = m.StepsLeft
	f = fY
	goto b
R:
	a6 = 25494080
	goto S
T:
	a7 = 25493792
	goto U
bF:
	a8 = ds
	goto bG
bD:
	a9 = du
	goto bE
bB:
	ba = dw
	goto bC
bz:
	bb = dy
	goto bA
bx:
	bc = dA
	goto by
z:
	m.StepsLeft = c - 1
	f3 = Fn6319(m, b, e, d, ar)
	a = m.M
	c = m.StepsLeft
	f = f3
	goto b
bh:
	bd = dC
	goto bi
bj:
	if uint32(d) <= uint32(e) {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if be != 0 {
		goto bH
	}
	y = 0
	dG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG-16))))
	if dH&8 != 0 {
		o = y
		goto h
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if cn&-4294967296 == -515396075520 {
		o = y
		goto h
	}
	bf = base.I32_wrap_i64(cn)
	if bf == 0 {
		o = y
		goto h
	}
	co = *(*int64)(unsafe.Add(a, uint32(bf+40)))
	if base.B2i32(co&8 == 0) == 0 {
		goto bI
	}
	if co&16 == 0 {
		o = y
		goto h
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if dI != 0 {
		o = y
		goto h
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if dJ != 0 {
		o = y
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if dK != 0 {
		o = 1
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	o = base.B2i32(dL != 0)
h:
	bg = o
bJ:
	if bg != 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(dM-16))))
	if dN&8 == 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b+16)))
	dO = *(*int32)(unsafe.Add(a, uint32(bh)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if dQ != 25489056 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if dR == 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bh+16)))
	dT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dS)+8))))
	dU = *(*int32)(unsafe.Add(a, uint32(b+32)))
	dV = *(*int32)(unsafe.Add(a, uint32(b)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	I = *(*int32)(unsafe.Add(a, uint32(dW)))
	if base.B2i32(uint32(I) < 25493792)|base.B2i32(25494656 <= uint32(I)) != 0 {
		goto bK
	}
	bi = 25494368
	if uint32(I) < uint32(bi) {
		goto bL
	}
	bj = bi
bM:
	if uint32(I) < 25494080 {
		goto bN
	}
	bk = bj
bO:
	X = base.I32_div_s(I-bk, int32(24))
	if base.B2i32(14 < uint32(X))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(X)%32))&1 == 0) != 0 {
		goto bP
	}
	dX = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[40])))
	bl = dX
bQ:
	dY = base.I32_div_u_s(dT-dU, bl)
	bm = dY
bR:
	if uint32(bm) < uint32(d) {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b+40)))
	Y = dZ + e<<2
	Z = e
bS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cz = *(*float32)(unsafe.Add(a, uint32(Y)))
	if base.F32_eq(cz, cz) != 0 {
		goto bT
	}
	f = base.I64_extend_i32_u(Z)
	goto b
bH:
	bm = be
	goto bR
bI:
	bg = 1
	goto bJ
bP:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	bl = 1
	goto bQ
bL:
	bj = 25494080
	goto bM
bN:
	bk = 25493792
	goto bO
bT:
	bn = Z + 1
	if d != bn {
		Y = Y + 4
		Z = bn
		goto bS
	}
	f = -1
	goto b
bk:
	bw = bo
	goto bu
bl:
	bq = 1
	goto bm
bs:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	bv = 1
	goto bt
bo:
	bt = 25494080
	goto bp
bq:
	bu = 25493792
	goto br
bw:
	bx = ac + 1
	if d != bx {
		ab = ab + 4
		ac = bx
		goto bv
	}
	f = -1
	goto b
y:
	m.StepsLeft = c - 1
	f4 = Fn6320(m, b, e, d, as)
	a = m.M
	c = m.StepsLeft
	f = f4
	goto b
a1:
	by = ek
	goto a2
a3:
	if uint32(d) <= uint32(e) {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if bz != 0 {
		goto bU
	}
	A = 0
	eo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo-16))))
	if ep&8 != 0 {
		q = A
		goto i
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if cr&-4294967296 == -515396075520 {
		q = A
		goto i
	}
	bA = base.I32_wrap_i64(cr)
	if bA == 0 {
		q = A
		goto i
	}
	cs = *(*int64)(unsafe.Add(a, uint32(bA+40)))
	if base.B2i32(cs&8 == 0) == 0 {
		goto bV
	}
	if cs&16 == 0 {
		q = A
		goto i
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if eq != 0 {
		q = A
		goto i
	}
	er = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if er != 0 {
		q = A
		goto i
	}
	es = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if es != 0 {
		q = 1
		goto i
	}
	et = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	q = base.B2i32(et != 0)
i:
	bB = q
bW:
	if bB != 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu-16))))
	if ev&8 == 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ew = *(*int32)(unsafe.Add(a, uint32(bC)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	if ey != 25489056 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if ez == 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bC+16)))
	eB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eA)+8))))
	eC = *(*int32)(unsafe.Add(a, uint32(b+32)))
	eD = *(*int32)(unsafe.Add(a, uint32(b)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	K = *(*int32)(unsafe.Add(a, uint32(eE)))
	if base.B2i32(uint32(K) < 25493792)|base.B2i32(25494656 <= uint32(K)) != 0 {
		goto bX
	}
	bD = 25494368
	if uint32(K) < uint32(bD) {
		goto bY
	}
	bE = bD
bZ:
	if uint32(K) < 25494080 {
		goto b0
	}
	bF = bE
b1:
	ad = base.I32_div_s(K-bF, int32(24))
	if base.B2i32(14 < uint32(ad))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ad)%32))&1 == 0) != 0 {
		goto b2
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[40])))
	bG = eF
b3:
	eG = base.I32_div_u_s(eB-eC, bG)
	bH = eG
b4:
	if uint32(bH) < uint32(d) {
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b+40)))
	ae = eH + e<<3
	af = e
b5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aC = *(*float64)(unsafe.Add(a, uint32(ae)))
	if base.F64_eq(aC, aC) != 0 {
		goto b6
	}
	f = base.I64_extend_i32_u(af)
	goto b
bU:
	bH = bz
	goto b4
bV:
	bB = 1
	goto bW
b2:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	bG = 1
	goto b3
bY:
	bE = 25494080
	goto bZ
b0:
	bF = 25493792
	goto b1
b6:
	bI = af + 1
	if d != bI {
		ae = ae + 8
		af = bI
		goto b5
	}
	f = -1
	goto b
a4:
	bR = bJ
	goto be
a5:
	bL = 1
	goto a6
bc:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	bQ = 1
	goto bd
a8:
	bO = 25494080
	goto a9
ba:
	bP = 25493792
	goto bb
bg:
	bS = ai + 1
	if d != bS {
		ah = ah + 8
		ai = bS
		goto bf
	}
	f = -1
	goto b
aZ:
	bT = e2
	goto a0
aX:
	bU = e4
	goto aY
aV:
	bV = e6
	goto aW
x:
	m.StepsLeft = c - 1
	ga = Fn6323(m, b, e, d, at)
	a = m.M
	c = m.StepsLeft
	f = ga
	goto b
aF:
	bW = e8
	goto aG
aH:
	if uint32(d) <= uint32(e) {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if bX != 0 {
		goto b7
	}
	C = 0
	fc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc-16))))
	if fd&8 != 0 {
		s = C
		goto j
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if cv&-4294967296 == -515396075520 {
		s = C
		goto j
	}
	bY = base.I32_wrap_i64(cv)
	if bY == 0 {
		s = C
		goto j
	}
	cw = *(*int64)(unsafe.Add(a, uint32(bY+40)))
	if base.B2i32(cw&8 == 0) == 0 {
		goto b8
	}
	if cw&16 == 0 {
		s = C
		goto j
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if fe != 0 {
		s = C
		goto j
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if ff != 0 {
		s = C
		goto j
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if fg != 0 {
		s = 1
		goto j
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	s = base.B2i32(fh != 0)
j:
	bZ = s
b9:
	if bZ != 0 {
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi-16))))
	if fj&8 == 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	fk = *(*int32)(unsafe.Add(a, uint32(b0)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	if fm != 25489056 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if fn == 0 {
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b0+16)))
	fp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fo)+8))))
	fq = *(*int32)(unsafe.Add(a, uint32(b+32)))
	fr = *(*int32)(unsafe.Add(a, uint32(b)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	N = *(*int32)(unsafe.Add(a, uint32(fs)))
	if base.B2i32(uint32(N) < 25493792)|base.B2i32(25494656 <= uint32(N)) != 0 {
		goto ca
	}
	b1 = 25494368
	if uint32(N) < uint32(b1) {
		goto cb
	}
	b2 = b1
cc:
	if uint32(N) < 25494080 {
		goto cd
	}
	b3 = b2
ce:
	aj = base.I32_div_s(N-b3, int32(24))
	if base.B2i32(14 < uint32(aj))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aj)%32))&1 == 0) != 0 {
		goto cf
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[40])))
	b4 = ft
cg:
	fu = base.I32_div_u_s(fp-fq, b4)
	b5 = fu
ch:
	if uint32(b5) < uint32(d) {
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b+40)))
	ak = fv + e<<1
	al = e
ci:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if uint32(fw&32767) <= 31744 {
		goto cj
	}
	f = base.I64_extend_i32_u(al)
	goto b
b7:
	b5 = bX
	goto ch
b8:
	bZ = 1
	goto b9
cf:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	b4 = 1
	goto cg
cb:
	b2 = 25494080
	goto cc
cd:
	b3 = 25493792
	goto ce
cj:
	b6 = al + 1
	if d != b6 {
		ak = ak + 2
		al = b6
		goto ci
	}
	f = -1
	goto b
aI:
	cf = b7
	goto aS
aJ:
	b9 = 1
	goto aK
aQ:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	ce = 1
	goto aR
aM:
	cc = 25494080
	goto aN
aO:
	cd = 25493792
	goto aP
aU:
	cg = ao + 1
	if d != cg {
		an = an + 2
		ao = cg
		goto aT
	}
	f = -1
	goto b
aD:
	ch = fS
	goto aE
}
func Fn7718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, cR, c, cS, A, aH, aI, aJ, W, aK, aL, aM, aN, cT, cU, cV int32
	var cW, B, C, cX, cY, aO, X, cZ, v, c0, aP, Y, q, u, aQ, c1 int32
	var aR, c2, c3, c4, c5, c6, c7, c8, D, Z, E, aS, aT, aU, c9, g int32
	var da, db, dc, dd, aV, aW, de, aX, aY, aa, h, df, dg, ab, dh, di int32
	var dj, aZ, a0, dk, ac, dl, dm, dn, a1, F, do, a2, ad, a3, ae, a4 int32
	var af, a5, dp, a6, a7, a8, a9, e, dq, l, dr, ds, dt, du, dv, dw int32
	var dx, ba, dy, dz, dA, dB, dC, ag, dD, dE, G, bb, dF, bc, dG, dH int32
	var dI, dJ, dK, dL, dM, H, ah, I, w, bd, be, bf, dN, i, dO, dP int32
	var dQ, dR, bg, bh, dS, bi, bj, ai, j, dT, dU, aj, dV, dW, dX, bk int32
	var bl, dY, ak, dZ, d0, d1, bm, J, d2, bn, al, bo, am, bp, an, bq int32
	var d3, br, bs, bt, bu, f, d4, n, d5, d6, d7, d8, d9, ea, eb, bv int32
	var ec, ed, ee, ef, eg, ao, eh, ei, ej, bw, ek, el, em, en, eo, bx int32
	var d, x, ap, by, bz, bA, ep, eq, bB, bC, bD, er, es, et, bE, bF int32
	var bG, eu, bH, bI, ev, ew, bJ, bK, bL, ex, ey, ez, bM, bN, bO, eA int32
	var bP, bQ, eB, eC, bR, bS, bT, eD, eE, eF, bU, bV, bW, eG, r, bX int32
	var o, s, K, bY, aq, ar, bZ, b0, as, b1, at, k, au, b2, b3, av int32
	var eH, aw, b4, b5, b6, eI, eJ, eK, L, b7, ax, eL, ay, b8, b9, ca int32
	var eM, eN, eO, N, az, aA, cb, cc, aB, cd, aC, O, P, Q, R, S int32
	var ce, aD, p, eP, cf, cg, eQ, aE, ch, eR, y, T, eS, aF, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, ci, e2, cj, e3, e4, e5, U, e6, e7 int32
	var ck, aG, cl, cm, e8, cn, co, cp, z, cq, cr, cs, e9, ct, cu, fa int64
	var cv, cw, fb, cx, cy, fc, cz, cA, fd, cB, cC, fe, cD, t, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	_, _, _, _, _, _, _, _, _, _, _, _ = da, db, dc, do, dy, dD, dO, dP, dQ, d2, ec, eh
	V = 0
	cR = m.G0
	c = cR - 80
	m.G0 = c
	if l1 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8594741
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e7
	m.G0 = c + 80
	m.StepsLeft = b
	return U
q:
	if ck&-4294967296 != -523986010112 {
		goto z
	}
	s = 0
A:
	K = 0
	cE = *(*int64)(unsafe.Add(a, uint32(o)+32))
	if cE&-4294967296 != -523986010112 {
		goto B
	}
	bY = K
C:
	switch bY & 255 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
		Q = K
		R = K
		S = K
	}
f:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cL = base.I64_extend_i32_u(Q) | -541165879296
	*(*int64)(unsafe.Add(a, uint32(ce+40))) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(ce+48)))
	aD = 0
	m.StepsLeft = b - 1
	p = Fn1181(m, l0, 3, aD, aD)
	a = m.M
	b = m.StepsLeft
	if p == aD {
		U = V
		goto d
	}
	eP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cf = eP - 16
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if 4 <= uint32(cg) {
		goto G
	}
	cj = cf
H:
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = 3
	e3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int64)(unsafe.Add(a, uint32(e3))) = base.I64_extend_i32_u(R) | -541165879296
	e4 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int64)(unsafe.Add(a, uint32(e4)+8)) = cL
	e5 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cO = -523986010112
	if cM&255 != 1 {
		goto I
	}
	cP = base.I64_extend_i32_u(S) | -515396075520
J:
	if cM&-4294967296 == -523986010112 {
		goto K
	}
	cQ = cP
L:
	*(*int64)(unsafe.Add(a, uint32(e5)+16)) = cQ
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(p) | -498216206336
	U = 1
	goto d
r:
	ap = x | base.B2i32(z&1 == 0)
	cq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if cq&-4294967296 != -523986010112 {
		goto M
	}
	by = 0
N:
	switch by & 255 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
		goto p
	}
a:
	en = *(*int32)(unsafe.Add(a, uint32(c)+68))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(en))) = eo
	bx = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cp = *(*int64)(unsafe.Add(a, uint32(bx+32)))
	z = cp
	d = bx + 16
	x = base.B2i32(cp&-4294967296 == -523986010112)
	goto r
y:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aH = 56
	aI = c + aH
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = A
	aJ = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cS
	ck = *(*int64)(unsafe.Add(a, uint32(A+40)))
	W = A + 16
	aG = *(*int64)(unsafe.Add(a, uint32(A+aH)))
	if base.B2i32(aG&-4294967296 != -523986010112)&base.B2i32(aG&4294967295 != 0) != 0 {
		t = aG
		o = W
		goto q
	}
	aK = 16
	cl = *(*int64)(unsafe.Add(a, uint32(W)))
	aL = base.I32_wrap_i64(cl)
	cm = cl & -4294967296
	if cm == -523986010112 {
		goto R
	}
	aM = aL + aK
S:
	e8 = int64(*(*uint32)(unsafe.Add(a, uint32(aM)+4)))
	if e8<<32 != -489626271744 {
		goto T
	}
	B = W
U:
	cn = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if cn&-4294967296 != -523986010112 {
		z = cn
		d = B
		x = 0
		goto r
	}
	co = *(*int64)(unsafe.Add(a, uint32(B)+8))
	C = base.I32_wrap_i64(co)
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if cX&16 != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	X = Fn5955(m, C, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = X
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cZ
	if X == 0 {
		goto g
	}
	v = X
W:
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if aP&64 != 0 {
		goto X
	}
	Y = c0
Y:
	q = *(*int32)(unsafe.Add(a, uint32(v)+4))
	u = q + 1
	if aP&1024 != 0 {
		goto Z
	}
	if 0 <= u {
		goto aa
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ej + bw
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ek - bw
g:
	el = *(*int32)(unsafe.Add(a, uint32(c)+68))
	em = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(el))) = em
	U = V
	goto d
R:
	aM = aK
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 68
	if cm != -523986010112 {
		goto ab
	}
	aN = 0
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aI
	m.StepsLeft = b - 1
	cT = Fn7717(m, l0, c+76)
	a = m.M
	b = m.StepsLeft
	cU = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	if cT == 0 {
		U = V
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	B = cW + 16
	goto U
ab:
	aN = aL
	goto ac
V:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0 + 24
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cY
	if co&-4294967296 != -523986010112 {
		goto ad
	}
	aO = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aO
	v = C
	goto W
ad:
	aO = C
	goto ae
X:
	Y = v + 8
	goto Y
Z:
	m.StepsLeft = b - 1
	aQ = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		goto af
	}
	E = aQ
ag:
	if q != 0 {
		goto ah
	}
ai:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(E+q))) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(aT+32))) = base.I64_extend_i32_u(E)
	if q == aS {
		goto a
	}
	aU = aT & -1048576
	c9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if c9 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(aU)+32))
	da = 48
	db = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	dc = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g)+48)), base.Ui32(q)))
	dd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(dd) < uint32(aV) {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	de = *(*int32)(unsafe.Add(a, uint32(aW)+968))
	if de != 0 {
		goto a
	}
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if aY == -1 {
		goto aj
	}
	aa = aY
ak:
	if uint32(aX) < uint32(aa) {
		goto a
	}
	h = aW + 832
	df = 5
	dg = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(dg+172)))
	dh = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+968))
	if di != 0 {
		goto h
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	aZ = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+2349)) = uint16(aZ)
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2348)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(h)+2351)) = uint8(aZ)
	*(*int64)(unsafe.Add(a, uint32(h)+2340)) = base.I64_extend_i32_u(aX) | base.I64_extend_i32_u(aa)<<32
	if dj == a0 {
		goto al
	}
	dA = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2316)) = uint8(dA)
	dB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if dB != 99 {
		goto h
	}
am:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+3196)), uint32(df))
	dC = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(dC)+68))
	dD = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ag)+1260)), base.Ui32(int32(2))))
	dE = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ag)+1276)), uint32(dE))
	m.StepsLeft = b - 1
	Fn7353(m, ag)
	a = m.M
	b = m.StepsLeft
h:
	goto a
af:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aR = 0
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+172)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+112))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+968))
	if c5 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3511(m, c1+832)
	a = m.M
	b = m.StepsLeft
	switch aR {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	if Z == 0 {
		goto g
	}
	E = Z
	goto ag
s:
	goto aq
i:
	Z = 0
	goto s
j:
	if D != 0 {
		Z = D
		goto s
	}
	if l0 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto i
an:
	m.StepsLeft = b - 1
	c8 = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	D = c8
	goto j
ap:
	m.StepsLeft = b - 1
	c7 = Fn1064(m, aR, u)
	a = m.M
	b = m.StepsLeft
	D = c7
	goto j
ao:
	m.StepsLeft = b - 1
	c6 = Fn1063(m, u, 1)
	a = m.M
	b = m.StepsLeft
	D = c6
	goto j
ah:
	base.MemoryCopy(m, E, Y, q)
	goto ai
aj:
	aa = aV
	goto ak
al:
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(dk)+68))
	if ac != ab {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+968))
	if dm&-2 == 2 {
		goto t
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ac)+112))
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(dn)+3668)) = uint8(a1)
	F = *(*int32)(unsafe.Add(a, uint32(ac)+112))
	do = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(F)+4020)), base.Ui32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+944))
	if a2 == 0 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(F)+940))
	a3 = a2 << 2
	ae = a3 - 4
	a4 = 28
	if ae&a4 != a4 {
		goto ar
	}
	a9 = ad
as:
	if uint32(ae) < 28 {
		goto u
	}
	e = a9
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(dq)+2316)) = uint8(l)
	dr = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*uint8)(unsafe.Add(a, uint32(dr)+2316)) = uint8(l)
	ds = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*uint8)(unsafe.Add(a, uint32(ds)+2316)) = uint8(l)
	dt = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*uint8)(unsafe.Add(a, uint32(dt)+2316)) = uint8(l)
	du = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*uint8)(unsafe.Add(a, uint32(du)+2316)) = uint8(l)
	dv = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*uint8)(unsafe.Add(a, uint32(dv)+2316)) = uint8(l)
	dw = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*uint8)(unsafe.Add(a, uint32(dw)+2316)) = uint8(l)
	dx = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*uint8)(unsafe.Add(a, uint32(dx)+2316)) = uint8(l)
	ba = e + 32
	if ba != ad+a3 {
		e = ba
		goto at
	}
u:
	dy = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(F)+4020)), base.Ui32(int32(1))))
	dz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if dz == 99 {
		goto am
	}
	goto h
t:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	af = ad
	a5 = 0 - (int32(uint32(ae)>>2)+1)&7
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(af)))
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(dp)+2316)) = uint8(a6)
	a7 = af + 4
	a8 = a5 + a6
	if a8 != 0 {
		af = a7
		a5 = a8
		goto au
	}
	a9 = a7
	goto as
aa:
	G = u << 1
	m.StepsLeft = b - 1
	bb = Fn1061(m, G)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		goto av
	}
	I = bb
aw:
	w = q << 1
	if w != 0 {
		goto ax
	}
ay:
	bd = 0
	*(*uint16)(unsafe.Add(a, uint32(w+I))) = uint16(bd)
	be = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(be+32))) = base.I64_extend_i32_u(I | 1)
	if w == bd {
		goto a
	}
	bf = be & -1048576
	dN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if dN != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(bf)+32))
	dO = 48
	dP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	dQ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(w)))
	dR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(dR) < uint32(bg) {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	dS = *(*int32)(unsafe.Add(a, uint32(bh)+968))
	if dS != 0 {
		goto a
	}
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if bj == -1 {
		goto az
	}
	ai = bj
aA:
	if uint32(bi) < uint32(ai) {
		goto a
	}
	j = bh + 832
	dT = 5
	dU = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(dU+172)))
	dV = *(*int32)(unsafe.Add(a, uint32(aj)+112))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+968))
	if dW != 0 {
		goto k
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+2349)) = uint16(bk)
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2348)) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(j)+2351)) = uint8(bk)
	*(*int64)(unsafe.Add(a, uint32(j)+2340)) = base.I64_extend_i32_u(bi) | base.I64_extend_i32_u(ai)<<32
	if dX == bl {
		goto aB
	}
	ee = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2316)) = uint8(ee)
	ef = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if ef != 99 {
		goto k
	}
aC:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+3196)), uint32(dT))
	eg = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = *(*int32)(unsafe.Add(a, uint32(eg)+68))
	eh = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ao)+1260)), base.Ui32(int32(2))))
	ei = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ao)+1276)), uint32(ei))
	m.StepsLeft = b - 1
	Fn7353(m, ao)
	a = m.M
	b = m.StepsLeft
k:
	goto a
av:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bc = 0
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG+172)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+112))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+968))
	if dJ != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3511(m, dF+832)
	a = m.M
	b = m.StepsLeft
	switch bc {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2:
		goto aF
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	if ah == 0 {
		goto g
	}
	I = ah
	goto aw
v:
	goto aG
l:
	ah = 0
	goto v
m:
	if H != 0 {
		ah = H
		goto v
	}
	if l0 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto l
aD:
	m.StepsLeft = b - 1
	dM = Fn1061(m, G)
	a = m.M
	b = m.StepsLeft
	H = dM
	goto m
aF:
	m.StepsLeft = b - 1
	dL = Fn1064(m, bc, G)
	a = m.M
	b = m.StepsLeft
	H = dL
	goto m
aE:
	m.StepsLeft = b - 1
	dK = Fn1063(m, G, 1)
	a = m.M
	b = m.StepsLeft
	H = dK
	goto m
ax:
	base.MemoryCopy(m, I, Y, w)
	goto ay
az:
	ai = bg
	goto aA
aB:
	dY = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(dY)+68))
	if ak != aj {
		goto w
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aj)+112))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+968))
	if d0&-2 == 2 {
		goto w
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ak)+112))
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(d1)+3668)) = uint8(bm)
	J = *(*int32)(unsafe.Add(a, uint32(ak)+112))
	d2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(J)+4020)), base.Ui32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(J)+944))
	if bn == 0 {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(J)+940))
	bo = bn << 2
	am = bo - 4
	bp = 28
	if am&bp != bp {
		goto aH
	}
	bu = al
aI:
	if uint32(am) < 28 {
		goto x
	}
	f = bu
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(f)))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(d4)+2316)) = uint8(n)
	d5 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*uint8)(unsafe.Add(a, uint32(d5)+2316)) = uint8(n)
	d6 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*uint8)(unsafe.Add(a, uint32(d6)+2316)) = uint8(n)
	d7 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*uint8)(unsafe.Add(a, uint32(d7)+2316)) = uint8(n)
	d8 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*uint8)(unsafe.Add(a, uint32(d8)+2316)) = uint8(n)
	d9 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*uint8)(unsafe.Add(a, uint32(d9)+2316)) = uint8(n)
	ea = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*uint8)(unsafe.Add(a, uint32(ea)+2316)) = uint8(n)
	eb = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*uint8)(unsafe.Add(a, uint32(eb)+2316)) = uint8(n)
	bv = f + 32
	if bv != al+bo {
		f = bv
		goto aJ
	}
x:
	ec = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(J)+4020)), base.Ui32(int32(1))))
	ed = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if ed == 99 {
		goto aC
	}
	goto k
w:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	an = al
	bq = 0 - (int32(uint32(am)>>2)+1)&7
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(an)))
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(d3)+2316)) = uint8(br)
	bs = an + 4
	bt = bq + br
	if bt != 0 {
		an = bs
		bq = bt
		goto aK
	}
	bu = bs
	goto aI
b:
	if r == 0 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cD = base.I64_extend_i32_u(r)
	*(*int64)(unsafe.Add(a, uint32(bX+56))) = cD
	t = cD
	o = bX + 16
	goto q
Q:
	bP = base.I32_wrap_i64(z) & -2
	if ap != 0 {
		goto aL
	}
	cB = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bP
	eE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eF
	bU = 16
	if cB&-4294967296 == -523986010112 {
		goto aM
	}
	bV = base.I32_wrap_i64(cB) + bU
aN:
	cC = *(*int64)(unsafe.Add(a, uint32(bV)+16))
	fe = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fe
	if cC&-4294967296 != -523986010112 {
		goto aO
	}
	bW = 0
aP:
	m.StepsLeft = b - 1
	eG = Fn11160(m, bW, c+48, 2, 56)
	a = m.M
	b = m.StepsLeft
	r = eG
	goto b
P:
	bH = base.I32_wrap_i64(z) & -2
	if ap != 0 {
		goto aQ
	}
	cx = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bH
	ey = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ez
	bM = 16
	if cx&-4294967296 == -523986010112 {
		goto aR
	}
	bN = base.I32_wrap_i64(cx) + bM
aS:
	cy = *(*int64)(unsafe.Add(a, uint32(bN)+16))
	fc = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fc
	if cy&-4294967296 != -523986010112 {
		goto aT
	}
	bO = 0
aU:
	m.StepsLeft = b - 1
	eA = Fn11163(m, bO, c+32, 2, 57)
	a = m.M
	b = m.StepsLeft
	r = eA
	goto b
O:
	bz = base.I32_wrap_i64(z) & -2
	if ap != 0 {
		goto aV
	}
	ct = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bz
	es = *(*int32)(unsafe.Add(a, uint32(d)+8))
	et = *(*int32)(unsafe.Add(a, uint32(es)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = et
	bE = 16
	if ct&-4294967296 == -523986010112 {
		goto aW
	}
	bF = base.I32_wrap_i64(ct) + bE
aX:
	cu = *(*int64)(unsafe.Add(a, uint32(bF)+16))
	fa = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fa
	if cu&-4294967296 != -523986010112 {
		goto aY
	}
	bG = 0
aZ:
	m.StepsLeft = b - 1
	eu = Fn11150(m, bG, c+16, 2, 56)
	a = m.M
	b = m.StepsLeft
	r = eu
	goto b
M:
	by = base.I32_wrap_i64(cq)
	goto N
aV:
	cr = *(*int64)(unsafe.Add(a, uint32(d)))
	if x != 0 {
		goto a0
	}
	bA = bz
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bA
	ep = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eq
	bB = 16
	if cr&-4294967296 == -523986010112 {
		goto a2
	}
	bC = base.I32_wrap_i64(cr) + bB
a3:
	cs = *(*int64)(unsafe.Add(a, uint32(bC)+16))
	e9 = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e9
	if cs&-4294967296 != -523986010112 {
		goto a4
	}
	bD = 0
a5:
	m.StepsLeft = b - 1
	er = Fn11150(m, bD, c+8, 1, 55)
	a = m.M
	b = m.StepsLeft
	r = er
	goto b
a0:
	bA = 0
	goto a1
a2:
	bC = bB
	goto a3
a4:
	bD = base.I32_wrap_i64(cs)
	goto a5
aW:
	bF = bE
	goto aX
aY:
	bG = base.I32_wrap_i64(cu)
	goto aZ
aQ:
	cv = *(*int64)(unsafe.Add(a, uint32(d)))
	if x != 0 {
		goto a6
	}
	bI = bH
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bI
	ev = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ew
	bJ = 16
	if cv&-4294967296 == -523986010112 {
		goto a8
	}
	bK = base.I32_wrap_i64(cv) + bJ
a9:
	cw = *(*int64)(unsafe.Add(a, uint32(bK)+16))
	fb = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fb
	if cw&-4294967296 != -523986010112 {
		goto ba
	}
	bL = 0
bb:
	m.StepsLeft = b - 1
	ex = Fn11163(m, bL, c+24, 1, 55)
	a = m.M
	b = m.StepsLeft
	r = ex
	goto b
a6:
	bI = 0
	goto a7
a8:
	bK = bJ
	goto a9
ba:
	bL = base.I32_wrap_i64(cw)
	goto bb
aR:
	bN = bM
	goto aS
aT:
	bO = base.I32_wrap_i64(cy)
	goto aU
aL:
	cz = *(*int64)(unsafe.Add(a, uint32(d)))
	if x != 0 {
		goto bc
	}
	bQ = bP
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bQ
	eB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eC
	bR = 16
	if cz&-4294967296 == -523986010112 {
		goto be
	}
	bS = base.I32_wrap_i64(cz) + bR
bf:
	cA = *(*int64)(unsafe.Add(a, uint32(bS)+16))
	fd = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fd
	if cA&-4294967296 != -523986010112 {
		goto bg
	}
	bT = 0
bh:
	m.StepsLeft = b - 1
	eD = Fn11160(m, bT, c+40, 1, 55)
	a = m.M
	b = m.StepsLeft
	r = eD
	goto b
bc:
	bQ = 0
	goto bd
be:
	bS = bR
	goto bf
bg:
	bT = base.I32_wrap_i64(cA)
	goto bh
aM:
	bV = bU
	goto aN
aO:
	bW = base.I32_wrap_i64(cC)
	goto aP
z:
	s = base.I32_wrap_i64(ck)
	goto A
e:
	Q = O
	R = P
	S = 0
	goto f
F:
	if t&-4294967296 != -523986010112 {
		goto bi
	}
	az = 0
bj:
	cJ = *(*int64)(unsafe.Add(a, uint32(o)+24))
	if cJ&-4294967296 != -523986010112 {
		goto bk
	}
	aA = 0
bl:
	cK = *(*int64)(unsafe.Add(a, uint32(o)+16))
	cb = 0
	if base.B2i32(cK&-4294967296 != -523986010112)&base.B2i32(base.B2i32(cK&1 == 0) == cb) == cb {
		goto bm
	}
	cd = aA
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aC = Fn369(m, az)
	a = m.M
	b = m.StepsLeft
	if aC <= s {
		cd = aC
		goto bn
	}
	O = aC
	P = cd
	goto e
E:
	if t&-4294967296 != -523986010112 {
		goto bo
	}
	k = 0
bp:
	cH = *(*int64)(unsafe.Add(a, uint32(o)+24))
	if cH&-4294967296 != -523986010112 {
		goto bq
	}
	au = 0
br:
	cI = *(*int64)(unsafe.Add(a, uint32(o)+16))
	b2 = 0
	if base.B2i32(cI&-4294967296 != -523986010112)&base.B2i32(base.B2i32(cI&1 == 0) == b2) == b2 {
		goto bs
	}
	b7 = au
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ax = Fn369(m, k)
	a = m.M
	b = m.StepsLeft
	if ax <= s {
		b7 = ax
		goto bt
	}
	eL = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if eL != 0 {
		N = 1
		goto n
	}
	ay = 0
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+92)))
	if b8 == ay {
		N = ay
		goto n
	}
	b9 = (b8 - 1) & 255
	ca = *(*int32)(unsafe.Add(a, uint32(k)+76))
	eM = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	if uint32(eM) <= uint32(b9) {
		N = ay
		goto n
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(eN+b9))))
	N = base.B2i32(eO != 0)
n:
	Q = ax
	R = b7
	S = N
	goto f
D:
	if t&-4294967296 != -523986010112 {
		goto bu
	}
	aq = 0
bv:
	cF = *(*int64)(unsafe.Add(a, uint32(o)+24))
	if cF&-4294967296 != -523986010112 {
		goto bw
	}
	ar = 0
bx:
	cG = *(*int64)(unsafe.Add(a, uint32(o)+16))
	bZ = 0
	if base.B2i32(cG&-4294967296 != -523986010112)&base.B2i32(base.B2i32(cG&1 == 0) == bZ) == bZ {
		goto by
	}
	b1 = ar
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	at = Fn369(m, aq)
	a = m.M
	b = m.StepsLeft
	if at <= s {
		b1 = at
		goto bz
	}
	O = at
	P = b1
	goto e
B:
	bY = base.I32_wrap_i64(cE)
	goto C
bu:
	aq = base.I32_wrap_i64(t)
	goto bv
bw:
	ar = base.I32_wrap_i64(cF)
	goto bx
by:
	b0 = ar
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	as = Fn368(m, aq)
	a = m.M
	b = m.StepsLeft
	if as <= s {
		b0 = as
		goto bA
	}
	O = as
	P = b0
	goto e
bo:
	k = base.I32_wrap_i64(t)
	goto bp
bq:
	au = base.I32_wrap_i64(cH)
	goto br
bs:
	b3 = au
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	av = Fn368(m, k)
	a = m.M
	b = m.StepsLeft
	if av <= s {
		b3 = av
		goto bB
	}
	eH = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if eH != 0 {
		L = 1
		goto o
	}
	aw = 0
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+92)))
	if b4 == aw {
		L = aw
		goto o
	}
	b5 = (b4 - 1) & 255
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+76))
	eI = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	if uint32(eI) <= uint32(b5) {
		L = aw
		goto o
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ+b5))))
	L = base.B2i32(eK != 0)
o:
	Q = av
	R = b3
	S = L
	goto f
bi:
	az = base.I32_wrap_i64(t)
	goto bj
bk:
	aA = base.I32_wrap_i64(cJ)
	goto bl
bm:
	cc = aA
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aB = Fn368(m, az)
	a = m.M
	b = m.StepsLeft
	if aB <= s {
		cc = aB
		goto bC
	}
	O = aB
	P = cc
	goto e
G:
	eQ = m.G1
	aE = 24
	ch = cg - 3
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cN = *(*int64)(unsafe.Add(a, uint32(eR+aE)))
	if uint64(cN) < 18446743571198377984 {
		goto c
	}
	y = base.I32_wrap_i64(cN)
	T = y & -1048576
	eS = *(*int32)(unsafe.Add(a, uint32(T)))
	if eS != 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(T)+32))
	eT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aF)+8))))
	if eT == 0 {
		goto c
	}
	eU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(eU)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto c
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+16)))
	if eV == 1 {
		goto bE
	}
bF:
	eZ = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, eZ, y, e1)
	a = m.M
	b = m.StepsLeft
c:
	ci = ch - 1
	if ci != 0 {
		aE = aE + 8
		ch = ci
		goto bD
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cj = e2 - 16
	goto H
bE:
	eW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+68))
	eY = *(*int32)(unsafe.Add(a, uint32(eQ+172)))
	if eX != eY {
		goto c
	}
	goto bF
I:
	cP = cO
	goto J
K:
	cQ = cO
	goto L
}
func Fn8614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bk, iY, c, bZ, eG, b0, b1, b2, bl, eH, b3, b4, eI, eJ, b5, bm int32
	var b6, b7, eK, eL, b8, eM, eN, eO, eP, eQ, eR, iZ, eS, eT, b9, bn int32
	var ca, cb, eU, eV, cc, eW, eX, eY, eZ, e0, e1, i0, aQ, bo, al, bp int32
	var o, aR, aC, cd, B, i1, ce, aS, e2, i2, e3, i3, i4, cf, i5, i6 int32
	var i7, i8, i9, e4, e5, ja, jb, jc, jd, e6, je, jf, jg, cg, e7, e8 int32
	var e9, jh, aT, fa, fb, ji, fc, jj, p, ao, bq, ch, C, jk, fd, fe int32
	var jl, D, ci, aU, ff, jm, fg, jn, jo, cj, jp, jq, jr, js, jt, fh int32
	var fi, ju, jv, jw, jx, fj, jy, jz, q, br, ck, E, jA, fk, fl, jB int32
	var F, cl, aV, fm, jC, fn, jD, jE, cm, jF, jG, jH, jI, jJ, fo, fp int32
	var jK, jL, jM, jN, fq, jO, jP, fr, fs, jQ, bs, r, ap, bt, cn, G int32
	var jR, ft, fu, jS, H, co, aW, fv, jT, fw, jU, jV, cp, jW, jX, jY int32
	var jZ, j0, fx, fy, j1, j2, j3, j4, fz, j5, j6, s, aX, aD, cq, I int32
	var j7, cr, aY, fA, j8, fB, j9, ka, cs, kb, kc, kd, ke, kf, fC, fD int32
	var kg, kh, ki, kj, fE, kk, kl, t, bu, ct, J, km, fF, fG, kn, K int32
	var cu, aZ, fH, ko, fI, kp, kq, cv, kr, ks, kt, ku, kv, fJ, fK, kw int32
	var kx, ky, kz, fL, kA, kB, kC, fM, u, a0, aE, cw, L, kD, cx, a1 int32
	var fN, kE, fO, kF, kG, cy, kH, kI, kJ, kK, kL, fP, fQ, kM, kN, kO int32
	var kP, fR, kQ, kR, v, bv, cz, N, kS, fS, fT, kT, O, cA, a2, fU int32
	var kU, fV, kV, kW, cB, kX, kY, kZ, k0, k1, fW, fX, k2, k3, k4, k5 int32
	var fY, k6, k7, bw, d, ax, bx, cC, P, k8, fZ, f0, k9, Q, cD, a3 int32
	var f1, la, f2, lb, lc, cE, ld, le, lf, lg, lh, f3, f4, li, lj, lk int32
	var ll, f5, lm, ln, w, ay, by, cF, R, lo, f6, f7, lp, S, cG, a4 int32
	var f8, lq, f9, lr, ls, cH, lt, lu, lv, lw, lx, ga, gb, ly, lz, lA int32
	var lB, gc, lC, lD, cI, lE, aq, gd, lF, aF, cJ, bz, aG, cK, cL, cM int32
	var lG, lH, ge, gf, cN, cO, cP, lI, lJ, gg, gh, cQ, cR, gi, lK, lL int32
	var lM, lN, lO, x, az, bA, cS, T, lP, gj, gk, lQ, U, cT, a5, gl int32
	var lR, gm, lS, lT, cU, lU, lV, lW, lX, lY, gn, gp, lZ, l6, l7, l8 int32
	var gq, l9, ma, k, mb, ar, gr, mc, aH, cV, bB, aI, cW, cX, cY, md int32
	var me, gs, gt, cZ, c0, c1, mf, mg, gu, gv, c2, c3, gw, mh, mi, mj int32
	var mk, ml, y, aA, bC, c4, V, mm, gx, gy, mn, W, c5, a6, gz, mo int32
	var gA, mp, mq, c6, mr, ms, mt, mu, mv, gB, gC, mw, mx, my, mz, gD int32
	var mA, mB, mC, gE, as, gF, mD, aJ, c7, bD, aK, c8, c9, da, mE, mF int32
	var gG, gH, db, dc, dd, mG, mH, gI, gJ, de, df, gK, mI, mJ, mK, mL int32
	var mM, z, bE, dg, X, mN, gL, gM, mO, Y, dh, a7, gN, mP, gO, mQ int32
	var mR, di, mS, mT, mU, mV, mW, gP, gQ, mX, mY, mZ, m0, gR, m1, m2 int32
	var l, m3, at, gS, m4, aL, dj, bF, aM, dk, dl, dm, m5, m6, gT, gU int32
	var dn, do, dp, m7, m8, gV, gW, dq, dr, gX, m9, na, nb, nc, nd, e int32
	var bG, ds, Z, ne, gY, gZ, nf, aa, dt, a8, g0, ng, g1, nh, ni, du int32
	var nj, nk, nl, nm, nn, g2, g3, no, np, nq, nr, g4, ns, nt, nu, i int32
	var a9, aN, dv, ab, nv, dw, ba, g5, nw, g6, nx, ny, dx, nz, nA, nB int32
	var dy, nC, g7, g8, nD, nE, nF, nG, g9, nH, nI, f, bH, dz, ac, nJ int32
	var ha, hb, nK, ad, dA, bb, hc, nL, hd, nM, nN, dB, nO, nP, nQ, nR int32
	var nS, he, hf, nT, nU, nV, nW, hg, nX, nY, bc, aO, dC, ae, nZ, dD int32
	var bd, hh, n0, hi, n1, n2, dE, n3, n4, n5, dF, n6, hj, hk, n7, n8 int32
	var n9, oa, hl, ob, oc, g, bI, dG, af, od, hm, hn, oe, ag, dH, be int32
	var ho, of, hp, og, oh, dI, oi, oj, ok, ol, om, hq, hr, on, oo, op int32
	var oq, hs, or, os, dJ, ot, ht, dK, ou, hu, hv, n, ov, ow, hw, hx int32
	var ah, ox, hy, hz, hA, dL, hB, hC, hD, dM, hE, dN, hF, dO, hG, hH int32
	var aB, aP, bJ, hI, hJ, hK, dP, hL, hM, dQ, bK, hN, dR, bL, bM, dS int32
	var hO, hP, hQ, hR, dT, bN, dU, bO, dV, hS, dW, dX, dY, bP, hT, dZ int32
	var d0, d1, hU, d2, d3, d4, bQ, hV, d5, d6, d7, hW, d8, d9, ea, bR int32
	var hX, eb, ec, ed, hY, ee, ef, eg, bS, hZ, eh, ei, ej, h0, ek, el int32
	var em, bT, h1, en, eo, oy, oz, h, h2, ep, h3, h4, am, bU, eq, ai int32
	var oA, h5, h6, oB, aj, er, bf, h7, oC, h8, oD, oE, es, oF, oG, oH int32
	var oI, oJ, h9, ia, oK, oL, oM, oN, ib, oO, oP, oQ, et, oR, ic, oS int32
	var oT, eu, oU, id, ie, ig, oV, oW, ev, oX, ih, ii, oY, ij, oZ, ik int32
	var ew, il, bV, im, in, o0, o1, bg, o2, o3, o4, o5, o6, io, au, ip int32
	var iq, bh, o7, ex, bW, o8, ir, bi, o9, av, pa, pb, pc, is, an, pd int32
	var pe, it, pf, pg, iu, ph, pi, iv, pj, pk, iw, pl, pm, ix, pn, po int32
	var iy, pp, pq, iz, pr, ps, iA, pt, pu, ak, pv, pw, iB, px, py, iC int32
	var pz, bX, pA, j, ey, ez, iD, eA, eB, bY, iE, eC, pB, pC, bj, eD int32
	var iF, pD, iG, iH, A, pE, iI, pF, pG, iJ, pH, pI, iK, pJ, pK, iL int32
	var pL, pM, iM, pN, pO, iN, pP, pQ, iO, pR, pS, iP, pT, pU, iQ, pV int32
	var pW, iR, pX, pY, pZ, p0, eE, p1, iS, iT, aw, p2, iU, p3, iV, p4 int32
	var iW, p5, iX int32
	var p6, p7, p8, p9, qa, eF int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = i5, i8, jp, js, jF, jI, jW, jZ, kb, ke, kr, ku, kH, kK, kX, k0
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ld, lg, lt, lw, lU, lX, mr, mu, mS, mV, nj, nm, nz, nO, nR, n3
	_, _, _, _ = oi, ol, oF, oI
	bk = 0
	iY = m.G0
	c = iY - 272
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = bk
	if l0 == bk {
		goto z
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	eG = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if base.B2i32(bZ == 0)|base.B2i32(bZ != eG) != 0 {
		b3 = bZ
		b4 = eG
		goto K
	}
	b0 = l0 + 1
	b1 = 8572581
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if bl == 0 {
		b3 = bl
		b4 = b2
		goto K
	}
	eH = 1
	if bl == b2 {
		b0 = b0 + eH
		b1 = b1 + eH
		goto a3
	}
	b3 = bl
	b4 = b2
K:
	if b3-b4 == 0 {
		goto z
	}
	eI = 8582277
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if eJ == 0 {
		goto a4
	}
	b5 = l0 + 1
	bm = eI
	b6 = 8
	b7 = eJ
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = 0
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if base.B2i32(b6 == eK)|(base.B2i32(b7 != eL)|base.B2i32(eL == eK)) != 0 {
		eO = bm
		eP = b7
		goto a6
	}
	b8 = 1
	eM = bm + b8
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if eN != 0 {
		b5 = b5 + b8
		bm = eM
		b6 = b6 - b8
		b7 = eN
		goto a5
	}
	eO = eM
	eP = 0
a6:
	eQ = eO
	eR = eP
a7:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if eR-iZ == 0 {
		goto z
	}
	eS = 8582314
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if eT == 0 {
		goto a8
	}
	b9 = l0 + 1
	bn = eS
	ca = 7
	cb = eT
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = 0
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if base.B2i32(ca == eU)|(base.B2i32(cb != eV)|base.B2i32(eV == eU)) != 0 {
		eY = bn
		eZ = cb
		goto ba
	}
	cc = 1
	eW = bn + cc
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if eX != 0 {
		b9 = b9 + cc
		bn = eW
		ca = ca - cc
		cb = eX
		goto a9
	}
	eY = eW
	eZ = 0
ba:
	e0 = eY
	e1 = eZ
bb:
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	if e1-i0 == 0 {
		goto z
	}
	aQ = 1
	bo = 0
bc:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = al
	bp = 40
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = bp
	*(*uint16)(unsafe.Add(a, uint32(c)+188)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = c + 189
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bp
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = c + 133
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bp
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c + 77
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 21
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(al)
	if l0 == al {
		goto bd
	}
	m.StepsLeft = b - 1
	jg = Fn1018(m, l0)
	a = m.M
	b = m.StepsLeft
	cg = jg + 1
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = 0
	if cg == e7 {
		aT = e7
		goto bf
	}
	e8 = cg - 1
	e9 = e8 + l0
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(e9))))
	if jh != 47 {
		cg = e8
		goto be
	}
	aT = e9
bf:
	fa = 47
	m.StepsLeft = b - 1
	fb = Fn1014(m, l0, fa)
	a = m.M
	b = m.StepsLeft
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if ji == fa {
		goto bg
	}
	fc = 0
bh:
	if aT == fc {
		goto bi
	}
bj:
	if aT != 0 {
		goto bk
	}
	q = c + 68
	m.StepsLeft = b - 1
	br = Fn1018(m, l0)
	a = m.M
	b = m.StepsLeft
	ck = m.G0
	E = ck + -64
	m.G0 = E
	jA = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < jA {
		goto c
	}
	fk = 0
	if l0|base.B2i32(br == fk) != 0 {
		goto bl
	}
	fl = fk
bm:
	if fl == 0 {
		goto bn
	}
	if br < 0 {
		goto bo
	}
	F = br
bp:
	if F <= 0 {
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+52))
	fm = cl + aV
	if fm == l0 {
		goto bq
	}
	if base.B2i32(uint32(l0) < uint32(cl))|base.B2i32(uint32(fm) <= uint32(l0)) != 0 {
		goto L
	}
	jE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if F < jE-aV {
		goto L
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(E)+60)) = cm
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(E)+16)) = uint16(cm)
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ck + -47
	m.StepsLeft = b - 1
	jF = Fn8440(m, ck+-56, l0, F, l5)
	a = m.M
	b = m.StepsLeft
	jG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	jH = *(*int32)(unsafe.Add(a, uint32(E)+60))
	m.StepsLeft = b - 1
	jI = Fn8440(m, q, jG, jH, l5)
	a = m.M
	b = m.StepsLeft
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if jJ == cm {
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if fo == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, fo)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = E - -64
A:
	bw = l0
M:
	d = c + 180
	ax = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+120))
	cC = m.G0
	P = cC + -64
	m.G0 = P
	k8 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < k8 {
		goto d
	}
	fZ = 0
	if ax|base.B2i32(bx == fZ) != 0 {
		goto br
	}
	f0 = fZ
bs:
	if f0 == 0 {
		goto bt
	}
	if bx < 0 {
		goto bu
	}
	Q = bx
bv:
	if Q <= 0 {
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	f1 = cD + a3
	if f1 == ax {
		goto bw
	}
	if base.B2i32(uint32(ax) < uint32(cD))|base.B2i32(uint32(f1) <= uint32(ax)) != 0 {
		goto N
	}
	lc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q < lc-a3 {
		goto N
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(P)+60)) = cE
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(P)+16)) = uint16(cE)
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cC + -47
	m.StepsLeft = b - 1
	ld = Fn8440(m, cC+-56, ax, Q, l5)
	a = m.M
	b = m.StepsLeft
	le = *(*int32)(unsafe.Add(a, uint32(P)+8))
	lf = *(*int32)(unsafe.Add(a, uint32(P)+60))
	m.StepsLeft = b - 1
	lg = Fn8440(m, d, le, lf, l5)
	a = m.M
	b = m.StepsLeft
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if lh == cE {
		goto d
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if f3 == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, f3)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = P - -64
	w = c + 124
	ay = *(*int32)(unsafe.Add(a, uint32(c)+68))
	by = *(*int32)(unsafe.Add(a, uint32(c)+120))
	cF = m.G0
	R = cF + -64
	m.G0 = R
	lo = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < lo {
		goto e
	}
	f6 = 0
	if ay|base.B2i32(by == f6) != 0 {
		goto bx
	}
	f7 = f6
by:
	if f7 == 0 {
		goto bz
	}
	if by < 0 {
		goto bA
	}
	S = by
bB:
	if S <= 0 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(w)))
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+52))
	f8 = cG + a4
	if f8 == ay {
		goto bC
	}
	if base.B2i32(uint32(ay) < uint32(cG))|base.B2i32(uint32(f8) <= uint32(ay)) != 0 {
		goto O
	}
	ls = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if S < ls-a4 {
		goto O
	}
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(R)+60)) = cH
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(R)+16)) = uint16(cH)
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cF + -47
	m.StepsLeft = b - 1
	lt = Fn8440(m, cF+-56, ay, S, l5)
	a = m.M
	b = m.StepsLeft
	lu = *(*int32)(unsafe.Add(a, uint32(R)+8))
	lv = *(*int32)(unsafe.Add(a, uint32(R)+60))
	m.StepsLeft = b - 1
	lw = Fn8440(m, w, lu, lv, l5)
	a = m.M
	b = m.StepsLeft
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if lx == cH {
		goto e
	}
	ga = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if ga == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, ga)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = R - -64
	cI = *(*int32)(unsafe.Add(a, uint32(c)+232))
	lE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if lE != 0 {
		goto bD
	}
	gE = cI
bE:
	as = gE + 2
	gF = 0
	mD = *(*int32)(unsafe.Add(a, uint32(l5)))
	if gF < mD {
		de = gF
		goto D
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if as <= aJ {
		de = 1
		goto D
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bD = c7 + 1
	aK = as + aJ
	if base.B2i32(aK <= as)|base.B2i32(aK <= 0) != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	c8 = Fn1061(m, aK)
	a = m.M
	b = m.StepsLeft
	if c8 == 0 {
		goto P
	}
	if c7 < 0 {
		goto Q
	}
	if bD < aJ {
		goto bF
	}
	c9 = aJ
bG:
	if c9 < aK {
		goto bH
	}
	da = aK
bI:
	if da == 0 {
		goto Q
	}
	mE = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, c8, mE, da)
Q:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if mF == 0 {
		goto R
	}
	gG = *(*int32)(unsafe.Add(a, uint32(d)))
	if gG == 25542640 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1062(m, gG)
	a = m.M
	b = m.StepsLeft
R:
	gH = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(gH)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(d))) = c8
	df = gH
S:
	if df != 0 {
		goto bJ
	}
bK:
	z = c + 180
	m.StepsLeft = b - 1
	bE = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	dg = m.G0
	X = dg + -64
	m.G0 = X
	mN = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < mN {
		goto f
	}
	gL = 0
	if l2|base.B2i32(bE == gL) != 0 {
		goto bL
	}
	gM = gL
bM:
	if gM == 0 {
		goto bN
	}
	if bE < 0 {
		goto bO
	}
	Y = bE
bP:
	if Y <= 0 {
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(z)))
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+52))
	gN = dh + a7
	if gN == l2 {
		goto bQ
	}
	if base.B2i32(uint32(l2) < uint32(dh))|base.B2i32(uint32(gN) <= uint32(l2)) != 0 {
		goto T
	}
	mR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if Y < mR-a7 {
		goto T
	}
	di = 0
	*(*int32)(unsafe.Add(a, uint32(X)+60)) = di
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(X)+16)) = uint16(di)
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = dg + -47
	m.StepsLeft = b - 1
	mS = Fn8440(m, dg+-56, l2, Y, l5)
	a = m.M
	b = m.StepsLeft
	mT = *(*int32)(unsafe.Add(a, uint32(X)+8))
	mU = *(*int32)(unsafe.Add(a, uint32(X)+60))
	m.StepsLeft = b - 1
	mV = Fn8440(m, z, mT, mU, l5)
	a = m.M
	b = m.StepsLeft
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if mW == di {
		goto f
	}
	gP = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if gP == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, gP)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = X - -64
	l = c + 124
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	at = m3 + 2
	gS = 0
	m4 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if gS < m4 {
		dq = gS
		goto E
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if at <= aL {
		dq = 1
		goto E
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l)+52))
	bF = dj + 1
	aM = at + aL
	if base.B2i32(aM <= at)|base.B2i32(aM <= 0) != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	dk = Fn1061(m, aM)
	a = m.M
	b = m.StepsLeft
	if dk == 0 {
		goto U
	}
	if dj < 0 {
		goto V
	}
	if bF < aL {
		goto bR
	}
	dl = aL
bS:
	if dl < aM {
		goto bT
	}
	dm = aM
bU:
	if dm == 0 {
		goto V
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, dk, m5, dm)
V:
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if m6 == 0 {
		goto W
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l)))
	if gT == 25542640 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, gT)
	a = m.M
	b = m.StepsLeft
W:
	gU = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(gU)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(l))) = dk
	dr = gU
X:
	if dr != 0 {
		goto bV
	}
bW:
	e = c + 124
	m.StepsLeft = b - 1
	bG = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	ds = m.G0
	Z = ds + -64
	m.G0 = Z
	ne = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < ne {
		goto g
	}
	gY = 0
	if l2|base.B2i32(bG == gY) != 0 {
		goto bX
	}
	gZ = gY
bY:
	if gZ == 0 {
		goto bZ
	}
	if bG < 0 {
		goto b0
	}
	aa = bG
b1:
	if aa <= 0 {
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	g0 = dt + a8
	if g0 == l2 {
		goto b2
	}
	if base.B2i32(uint32(l2) < uint32(dt))|base.B2i32(uint32(g0) <= uint32(l2)) != 0 {
		goto Y
	}
	ni = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aa < ni-a8 {
		goto Y
	}
	du = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+60)) = du
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(Z)+16)) = uint16(du)
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = ds + -47
	m.StepsLeft = b - 1
	nj = Fn8440(m, ds+-56, l2, aa, l5)
	a = m.M
	b = m.StepsLeft
	nk = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	nl = *(*int32)(unsafe.Add(a, uint32(Z)+60))
	m.StepsLeft = b - 1
	nm = Fn8440(m, e, nk, nl, l5)
	a = m.M
	b = m.StepsLeft
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	if nn == du {
		goto g
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if g2 == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, g2)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = Z - -64
	if l1 == 0 {
		goto Z
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if nu == 0 {
		goto Z
	}
	i = c + 180
	a9 = 8582255
	aN = 1
	dv = m.G0
	ab = dv + -64
	m.G0 = ab
	nv = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < nv {
		f = i
		goto s
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i)))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+52))
	g5 = dw + ba
	if g5 == a9 {
		goto b3
	}
	if base.B2i32(uint32(a9) < uint32(dw))|base.B2i32(uint32(g5) <= uint32(a9)) != 0 {
		goto aa
	}
	ny = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aN < ny-ba {
		goto aa
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+60)) = dx
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(ab)+16)) = uint16(dx)
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = dv + -47
	m.StepsLeft = b - 1
	nz = Fn8440(m, dv+-56, a9, aN, l5)
	a = m.M
	b = m.StepsLeft
	nA = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	nB = *(*int32)(unsafe.Add(a, uint32(ab)+60))
	m.StepsLeft = b - 1
	dy = Fn8440(m, i, nA, nB, l5)
	a = m.M
	b = m.StepsLeft
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	if nC == dx {
		f = dy
		goto s
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if g7 == 25542640 {
		f = dy
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, g7)
	a = m.M
	b = m.StepsLeft
	f = dy
s:
	m.G0 = ab - -64
	m.StepsLeft = b - 1
	bH = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	dz = m.G0
	ac = dz + -64
	m.G0 = ac
	nJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < nJ {
		goto h
	}
	ha = 0
	if l1|base.B2i32(bH == ha) != 0 {
		goto b4
	}
	hb = ha
b5:
	if hb == 0 {
		goto b6
	}
	if bH < 0 {
		goto b7
	}
	ad = bH
b8:
	if ad <= 0 {
		goto h
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+52))
	hc = dA + bb
	if hc == l1 {
		goto b9
	}
	if base.B2i32(uint32(l1) < uint32(dA))|base.B2i32(uint32(hc) <= uint32(l1)) != 0 {
		goto ab
	}
	nN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ad < nN-bb {
		goto ab
	}
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+60)) = dB
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(ac)+16)) = uint16(dB)
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = dz + -47
	m.StepsLeft = b - 1
	nO = Fn8440(m, dz+-56, l1, ad, l5)
	a = m.M
	b = m.StepsLeft
	nP = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	nQ = *(*int32)(unsafe.Add(a, uint32(ac)+60))
	m.StepsLeft = b - 1
	nR = Fn8440(m, f, nP, nQ, l5)
	a = m.M
	b = m.StepsLeft
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	if nS == dB {
		goto h
	}
	he = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if he == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, he)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = ac - -64
	bc = 8582255
	aO = 1
	dC = m.G0
	ae = dC + -64
	m.G0 = ae
	nZ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < nZ {
		g = e
		goto t
	}
	dD = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+52))
	hh = dD + bd
	if hh == bc {
		goto ca
	}
	if base.B2i32(uint32(bc) < uint32(dD))|base.B2i32(uint32(hh) <= uint32(bc)) != 0 {
		goto ac
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aO < n2-bd {
		goto ac
	}
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+60)) = dE
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(ae)+16)) = uint16(dE)
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = dC + -47
	m.StepsLeft = b - 1
	n3 = Fn8440(m, dC+-56, bc, aO, l5)
	a = m.M
	b = m.StepsLeft
	n4 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	n5 = *(*int32)(unsafe.Add(a, uint32(ae)+60))
	m.StepsLeft = b - 1
	dF = Fn8440(m, e, n4, n5, l5)
	a = m.M
	b = m.StepsLeft
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if n6 == dE {
		g = dF
		goto t
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if hj == 25542640 {
		g = dF
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, hj)
	a = m.M
	b = m.StepsLeft
	g = dF
t:
	m.G0 = ae - -64
	m.StepsLeft = b - 1
	bI = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	dG = m.G0
	af = dG + -64
	m.G0 = af
	od = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < od {
		goto i
	}
	hm = 0
	if l1|base.B2i32(bI == hm) != 0 {
		goto cb
	}
	hn = hm
cc:
	if hn == 0 {
		goto cd
	}
	if bI < 0 {
		goto ce
	}
	ag = bI
cf:
	if ag <= 0 {
		goto i
	}
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ho = dH + be
	if ho == l1 {
		goto cg
	}
	if base.B2i32(uint32(l1) < uint32(dH))|base.B2i32(uint32(ho) <= uint32(l1)) != 0 {
		goto ad
	}
	oh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ag < oh-be {
		goto ad
	}
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(af)+60)) = dI
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(dI)
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = dG + -47
	m.StepsLeft = b - 1
	oi = Fn8440(m, dG+-56, l1, ag, l5)
	a = m.M
	b = m.StepsLeft
	oj = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ok = *(*int32)(unsafe.Add(a, uint32(af)+60))
	m.StepsLeft = b - 1
	ol = Fn8440(m, g, oj, ok, l5)
	a = m.M
	b = m.StepsLeft
	om = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	if om == dI {
		goto i
	}
	hq = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if hq == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, hq)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = af - -64
Z:
	if bw != 0 {
		goto ch
	}
	dJ = 8483659
ci:
	ot = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ht = ot + cI + 1
	dK = *(*int32)(unsafe.Add(a, _consts[42]))
	ou = *(*int32)(unsafe.Add(a, _consts[43]))
	if ou != 0 {
		bN = dK
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 1
	if dK != 0 {
		bN = dK
		goto ae
	}
	hu = 8637602
	m.StepsLeft = b - 1
	hv = Fn926(m, 8572509)
	a = m.M
	b = m.StepsLeft
	if hv != 0 {
		goto cj
	}
	n = hu
ck:
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ov != 0 {
		goto cl
	}
	dT = hu
cm:
	*(*int32)(unsafe.Add(a, _consts[44])) = 3712
	*(*int32)(unsafe.Add(a, _consts[42])) = dT
	bN = dT
ae:
	if bo != 0 {
		bO = bN
		goto af
	}
	ev = bN
ag:
	oX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	ih = Fn8615(m, oX, ev, ht, dJ, l1, l2, l3, l4, c+236, l5)
	a = m.M
	b = m.StepsLeft
	if ih != 0 {
		aw = ih
		goto u
	}
	ii = 0
	oY = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ii < oY {
		aw = ii
		goto u
	}
ah:
	ij = 0
	oZ = *(*int32)(unsafe.Add(a, uint32(c)+180))
	ik = ij
	ew = ij - aQ
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = c + 236
	m.StepsLeft = b - 1
	bV = Fn8616(m, dJ, ew, il)
	a = m.M
	b = m.StepsLeft
	im = 0
	in = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if base.B2i32(bV == im)|base.B2i32(im < in) != 0 {
		bh = in
		goto B
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(bV)))
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	m.StepsLeft = b - 1
	bg = m.T0[o1].(func(*base.Module, int32, int32, int32, int32) int32)(m, bV, oZ, c+240, il)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		goto cn
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < o3 {
		goto a
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+2)))
	if o4 != 218 {
		goto aj
	}
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+3)))
	if o5 != 39 {
		goto aj
	}
	if l3 != 0 {
		goto co
	}
cp:
	m.StepsLeft = b - 1
	au = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
a:
	eE = 0
	p1 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if eE < p1 {
		aw = eE
		goto u
	}
	iS = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if iS <= 0 {
		goto cr
	}
	iT = iS
cs:
	*(*int32)(unsafe.Add(a, uint32(l5))) = iT
	aw = eE
u:
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if p2 == 0 {
		goto ak
	}
	iU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if iU == 25542640 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn1062(m, iU)
	a = m.M
	b = m.StepsLeft
ak:
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if p3 == 0 {
		goto al
	}
	iV = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if iV == 25542640 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn1062(m, iV)
	a = m.M
	b = m.StepsLeft
al:
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if p4 == 0 {
		goto am
	}
	iW = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if iW == 25542640 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn1062(m, iW)
	a = m.M
	b = m.StepsLeft
am:
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+188)))
	if p5 == 0 {
		goto an
	}
	iX = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if iX == 25542640 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn1062(m, iX)
	a = m.M
	b = m.StepsLeft
an:
	m.G0 = c + 272
	m.StepsLeft = b
	return aw
z:
	aQ = bk
	bo = 1
	goto bc
a4:
	eQ = eI
	eR = 0
	goto a7
a8:
	e0 = eS
	e1 = 0
	goto bb
bd:
	o = c + 68
	aR = 8483659
	aC = 8
	cd = m.G0
	B = cd + -64
	m.G0 = B
	i1 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < i1 {
		goto v
	}
	ce = *(*int32)(unsafe.Add(a, uint32(o)))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+52))
	e2 = ce + aS
	if e2 == aR {
		goto ct
	}
	if base.B2i32(uint32(aR) < uint32(ce))|base.B2i32(uint32(e2) <= uint32(aR)) != 0 {
		goto ao
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aC < i4-aS {
		goto ao
	}
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(B)+60)) = cf
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(B)+16)) = uint16(cf)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = cd + -47
	m.StepsLeft = b - 1
	i5 = Fn8440(m, cd+-56, aR, aC, l5)
	a = m.M
	b = m.StepsLeft
	i6 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(B)+60))
	m.StepsLeft = b - 1
	i8 = Fn8440(m, o, i6, i7, l5)
	a = m.M
	b = m.StepsLeft
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if i9 == cf {
		goto v
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if e4 == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, e4)
	a = m.M
	b = m.StepsLeft
v:
	m.G0 = B - -64
	bw = bk
	goto M
ct:
	i2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if !(i2-aS <= aC) {
		e3 = aC + aS
		*(*int32)(unsafe.Add(a, uint32(o)+52)) = e3
		i3 = 0
		*(*uint8)(unsafe.Add(a, uint32(e3+ce))) = uint8(i3)
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto v
ao:
	e5 = 0
	m.StepsLeft = b - 1
	ja = Fn8438(m, o, aS+9, e5, l5)
	a = m.M
	b = m.StepsLeft
	if ja == e5 {
		goto v
	}
	jb = *(*int32)(unsafe.Add(a, uint32(o)))
	jc = *(*int32)(unsafe.Add(a, uint32(o)+52))
	base.MemoryCopy(m, jb+jc, aR, aC)
	jd = *(*int32)(unsafe.Add(a, uint32(o)+52))
	e6 = jd + aC
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = e6
	je = *(*int32)(unsafe.Add(a, uint32(o)))
	jf = 0
	*(*uint8)(unsafe.Add(a, uint32(je+e6))) = uint8(jf)
	goto v
cu:
	fr = 45
	m.StepsLeft = b - 1
	fs = Fn1014(m, l0, fr)
	a = m.M
	b = m.StepsLeft
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	if jQ == fr {
		goto cv
	}
	bs = 0
cw:
	if bs != 0 {
		goto cx
	}
	if aQ == 0 {
		goto cy
	}
	v = c + 68
	m.StepsLeft = b - 1
	bv = Fn1018(m, l0)
	a = m.M
	b = m.StepsLeft
	cz = m.G0
	N = cz + -64
	m.G0 = N
	kS = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < kS {
		goto j
	}
	fS = 0
	if l0|base.B2i32(bv == fS) != 0 {
		goto cz
	}
	fT = fS
cA:
	if fT == 0 {
		goto cB
	}
	if bv < 0 {
		goto cC
	}
	O = bv
cD:
	if O <= 0 {
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+52))
	fU = cA + a2
	if fU == l0 {
		goto cE
	}
	if base.B2i32(uint32(l0) < uint32(cA))|base.B2i32(uint32(fU) <= uint32(l0)) != 0 {
		goto ap
	}
	kW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if O < kW-a2 {
		goto ap
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(N)+60)) = cB
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(N)+16)) = uint16(cB)
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = cz + -47
	m.StepsLeft = b - 1
	kX = Fn8440(m, cz+-56, l0, O, l5)
	a = m.M
	b = m.StepsLeft
	kY = *(*int32)(unsafe.Add(a, uint32(N)+8))
	kZ = *(*int32)(unsafe.Add(a, uint32(N)+60))
	m.StepsLeft = b - 1
	k0 = Fn8440(m, v, kY, kZ, l5)
	a = m.M
	b = m.StepsLeft
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if k1 == cB {
		goto j
	}
	fW = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if fW == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, fW)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = N - -64
	goto A
bg:
	fc = fb
	goto bh
bi:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if jj != 47 {
		goto cu
	}
	goto bj
bk:
	p = c + 68
	ao = aT + 1
	m.StepsLeft = b - 1
	bq = Fn1018(m, ao)
	a = m.M
	b = m.StepsLeft
	ch = m.G0
	C = ch + -64
	m.G0 = C
	jk = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < jk {
		goto k
	}
	fd = 0
	if ao|base.B2i32(bq == fd) != 0 {
		goto cF
	}
	fe = fd
cG:
	if fe == 0 {
		goto cH
	}
	if bq < 0 {
		goto cI
	}
	D = bq
cJ:
	if D <= 0 {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+52))
	ff = ci + aU
	if ff == ao {
		goto cK
	}
	if base.B2i32(uint32(ao) < uint32(ci))|base.B2i32(uint32(ff) <= uint32(ao)) != 0 {
		goto aq
	}
	jo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if D < jo-aU {
		goto aq
	}
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(C)+60)) = cj
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(C)+16)) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ch + -47
	m.StepsLeft = b - 1
	jp = Fn8440(m, ch+-56, ao, D, l5)
	a = m.M
	b = m.StepsLeft
	jq = *(*int32)(unsafe.Add(a, uint32(C)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(C)+60))
	m.StepsLeft = b - 1
	js = Fn8440(m, p, jq, jr, l5)
	a = m.M
	b = m.StepsLeft
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if jt == cj {
		goto k
	}
	fh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if fh == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, fh)
	a = m.M
	b = m.StepsLeft
k:
	m.G0 = C - -64
	goto A
cF:
	fe = base.B2i32(-1 <= bq)
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto k
cI:
	m.StepsLeft = b - 1
	jl = Fn1018(m, ao)
	a = m.M
	b = m.StepsLeft
	D = jl
	goto cJ
cK:
	jm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if !(jm-aU <= D) {
		fg = D + aU
		*(*int32)(unsafe.Add(a, uint32(p)+52)) = fg
		jn = 0
		*(*uint8)(unsafe.Add(a, uint32(fg+ci))) = uint8(jn)
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto k
aq:
	fi = 0
	m.StepsLeft = b - 1
	ju = Fn8438(m, p, D+aU+1, fi, l5)
	a = m.M
	b = m.StepsLeft
	if ju == fi {
		goto k
	}
	if D != 0 {
		goto cL
	}
cM:
	jx = *(*int32)(unsafe.Add(a, uint32(p)+52))
	fj = jx + D
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = fj
	jy = *(*int32)(unsafe.Add(a, uint32(p)))
	jz = 0
	*(*uint8)(unsafe.Add(a, uint32(jy+fj))) = uint8(jz)
	goto k
cL:
	jv = *(*int32)(unsafe.Add(a, uint32(p)))
	jw = *(*int32)(unsafe.Add(a, uint32(p)+52))
	base.MemoryCopy(m, jv+jw, ao, D)
	goto cM
bl:
	fl = base.B2i32(-1 <= br)
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto c
bo:
	m.StepsLeft = b - 1
	jB = Fn1018(m, l0)
	a = m.M
	b = m.StepsLeft
	F = jB
	goto bp
bq:
	jC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if !(jC-aV <= F) {
		fn = F + aV
		*(*int32)(unsafe.Add(a, uint32(q)+52)) = fn
		jD = 0
		*(*uint8)(unsafe.Add(a, uint32(fn+cl))) = uint8(jD)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto c
L:
	fp = 0
	m.StepsLeft = b - 1
	jK = Fn8438(m, q, F+aV+1, fp, l5)
	a = m.M
	b = m.StepsLeft
	if jK == fp {
		goto c
	}
	if F != 0 {
		goto cN
	}
cO:
	jN = *(*int32)(unsafe.Add(a, uint32(q)+52))
	fq = jN + F
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = fq
	jO = *(*int32)(unsafe.Add(a, uint32(q)))
	jP = 0
	*(*uint8)(unsafe.Add(a, uint32(jO+fq))) = uint8(jP)
	goto c
cN:
	jL = *(*int32)(unsafe.Add(a, uint32(q)))
	jM = *(*int32)(unsafe.Add(a, uint32(q)+52))
	base.MemoryCopy(m, jL+jM, l0, F)
	goto cO
cv:
	bs = fs
	goto cw
cx:
	r = c + 12
	ap = bs + 1
	m.StepsLeft = b - 1
	bt = Fn1018(m, ap)
	a = m.M
	b = m.StepsLeft
	cn = m.G0
	G = cn + -64
	m.G0 = G
	jR = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < jR {
		goto l
	}
	ft = 0
	if ap|base.B2i32(bt == ft) != 0 {
		goto cP
	}
	fu = ft
cQ:
	if fu == 0 {
		goto cR
	}
	if bt < 0 {
		goto cS
	}
	H = bt
cT:
	if H <= 0 {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(r)))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+52))
	fv = co + aW
	if fv == ap {
		goto cU
	}
	if base.B2i32(uint32(ap) < uint32(co))|base.B2i32(uint32(fv) <= uint32(ap)) != 0 {
		goto ar
	}
	jV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if H < jV-aW {
		goto ar
	}
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(G)+60)) = cp
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(G)+16)) = uint16(cp)
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = cn + -47
	m.StepsLeft = b - 1
	jW = Fn8440(m, cn+-56, ap, H, l5)
	a = m.M
	b = m.StepsLeft
	jX = *(*int32)(unsafe.Add(a, uint32(G)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(G)+60))
	m.StepsLeft = b - 1
	jZ = Fn8440(m, r, jX, jY, l5)
	a = m.M
	b = m.StepsLeft
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if j0 == cp {
		goto l
	}
	fx = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if fx == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, fx)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = G - -64
	if aQ == 0 {
		goto cV
	}
	t = c + 68
	bu = bs - l0
	ct = m.G0
	J = ct + -64
	m.G0 = J
	km = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < km {
		goto m
	}
	fF = 0
	if l0|base.B2i32(bu == fF) != 0 {
		goto cW
	}
	fG = fF
cX:
	if fG == 0 {
		goto cY
	}
	if bu < 0 {
		goto cZ
	}
	K = bu
c0:
	if K <= 0 {
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(t)))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+52))
	fH = cu + aZ
	if fH == l0 {
		goto c1
	}
	if base.B2i32(uint32(l0) < uint32(cu))|base.B2i32(uint32(fH) <= uint32(l0)) != 0 {
		goto as
	}
	kq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if K < kq-aZ {
		goto as
	}
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = cv
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(J)+16)) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ct + -47
	m.StepsLeft = b - 1
	kr = Fn8440(m, ct+-56, l0, K, l5)
	a = m.M
	b = m.StepsLeft
	ks = *(*int32)(unsafe.Add(a, uint32(J)+8))
	kt = *(*int32)(unsafe.Add(a, uint32(J)+60))
	m.StepsLeft = b - 1
	ku = Fn8440(m, t, ks, kt, l5)
	a = m.M
	b = m.StepsLeft
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if kv == cv {
		goto m
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if fJ == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, fJ)
	a = m.M
	b = m.StepsLeft
m:
	m.G0 = J - -64
	kC = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if aT != 0 {
		goto c2
	}
	fM = kC
c3:
	bw = fM
	goto M
cP:
	fu = base.B2i32(-1 <= bt)
	goto cQ
cR:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto l
cS:
	m.StepsLeft = b - 1
	jS = Fn1018(m, ap)
	a = m.M
	b = m.StepsLeft
	H = jS
	goto cT
cU:
	jT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if !(jT-aW <= H) {
		fw = H + aW
		*(*int32)(unsafe.Add(a, uint32(r)+52)) = fw
		jU = 0
		*(*uint8)(unsafe.Add(a, uint32(fw+co))) = uint8(jU)
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto l
ar:
	fy = 0
	m.StepsLeft = b - 1
	j1 = Fn8438(m, r, H+aW+1, fy, l5)
	a = m.M
	b = m.StepsLeft
	if j1 == fy {
		goto l
	}
	if H != 0 {
		goto c4
	}
c5:
	j4 = *(*int32)(unsafe.Add(a, uint32(r)+52))
	fz = j4 + H
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = fz
	j5 = *(*int32)(unsafe.Add(a, uint32(r)))
	j6 = 0
	*(*uint8)(unsafe.Add(a, uint32(j5+fz))) = uint8(j6)
	goto l
c4:
	j2 = *(*int32)(unsafe.Add(a, uint32(r)))
	j3 = *(*int32)(unsafe.Add(a, uint32(r)+52))
	base.MemoryCopy(m, j2+j3, ap, H)
	goto c5
cV:
	s = c + 68
	aX = 8483659
	aD = 8
	cq = m.G0
	I = cq + -64
	m.G0 = I
	j7 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < j7 {
		goto w
	}
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+52))
	fA = cr + aY
	if fA == aX {
		goto c6
	}
	if base.B2i32(uint32(aX) < uint32(cr))|base.B2i32(uint32(fA) <= uint32(aX)) != 0 {
		goto at
	}
	ka = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aD < ka-aY {
		goto at
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(I)+60)) = cs
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(I)+16)) = uint16(cs)
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cq + -47
	m.StepsLeft = b - 1
	kb = Fn8440(m, cq+-56, aX, aD, l5)
	a = m.M
	b = m.StepsLeft
	kc = *(*int32)(unsafe.Add(a, uint32(I)+8))
	kd = *(*int32)(unsafe.Add(a, uint32(I)+60))
	m.StepsLeft = b - 1
	ke = Fn8440(m, s, kc, kd, l5)
	a = m.M
	b = m.StepsLeft
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if kf == cs {
		goto w
	}
	fC = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if fC == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, fC)
	a = m.M
	b = m.StepsLeft
w:
	m.G0 = I - -64
	goto A
c6:
	j8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if !(j8-aY <= aD) {
		fB = aD + aY
		*(*int32)(unsafe.Add(a, uint32(s)+52)) = fB
		j9 = 0
		*(*uint8)(unsafe.Add(a, uint32(fB+cr))) = uint8(j9)
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto w
at:
	fD = 0
	m.StepsLeft = b - 1
	kg = Fn8438(m, s, aY+9, fD, l5)
	a = m.M
	b = m.StepsLeft
	if kg == fD {
		goto w
	}
	kh = *(*int32)(unsafe.Add(a, uint32(s)))
	ki = *(*int32)(unsafe.Add(a, uint32(s)+52))
	base.MemoryCopy(m, kh+ki, aX, aD)
	kj = *(*int32)(unsafe.Add(a, uint32(s)+52))
	fE = kj + aD
	*(*int32)(unsafe.Add(a, uint32(s)+52)) = fE
	kk = *(*int32)(unsafe.Add(a, uint32(s)))
	kl = 0
	*(*uint8)(unsafe.Add(a, uint32(kk+fE))) = uint8(kl)
	goto w
cW:
	fG = base.B2i32(-1 <= bu)
	goto cX
cY:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto m
cZ:
	m.StepsLeft = b - 1
	kn = Fn1018(m, l0)
	a = m.M
	b = m.StepsLeft
	K = kn
	goto c0
c1:
	ko = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if !(ko-aZ <= K) {
		fI = K + aZ
		*(*int32)(unsafe.Add(a, uint32(t)+52)) = fI
		kp = 0
		*(*uint8)(unsafe.Add(a, uint32(fI+cu))) = uint8(kp)
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto m
as:
	fK = 0
	m.StepsLeft = b - 1
	kw = Fn8438(m, t, K+aZ+1, fK, l5)
	a = m.M
	b = m.StepsLeft
	if kw == fK {
		goto m
	}
	if K != 0 {
		goto c7
	}
c8:
	kz = *(*int32)(unsafe.Add(a, uint32(t)+52))
	fL = kz + K
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = fL
	kA = *(*int32)(unsafe.Add(a, uint32(t)))
	kB = 0
	*(*uint8)(unsafe.Add(a, uint32(kA+fL))) = uint8(kB)
	goto m
c7:
	kx = *(*int32)(unsafe.Add(a, uint32(t)))
	ky = *(*int32)(unsafe.Add(a, uint32(t)+52))
	base.MemoryCopy(m, kx+ky, l0, K)
	goto c8
c2:
	fM = l0
	goto c3
cy:
	u = c + 68
	a0 = 8483659
	aE = 8
	cw = m.G0
	L = cw + -64
	m.G0 = L
	kD = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < kD {
		goto x
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+52))
	fN = cx + a1
	if fN == a0 {
		goto c9
	}
	if base.B2i32(uint32(a0) < uint32(cx))|base.B2i32(uint32(fN) <= uint32(a0)) != 0 {
		goto au
	}
	kG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aE < kG-a1 {
		goto au
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(L)+60)) = cy
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(L)+16)) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cw + -47
	m.StepsLeft = b - 1
	kH = Fn8440(m, cw+-56, a0, aE, l5)
	a = m.M
	b = m.StepsLeft
	kI = *(*int32)(unsafe.Add(a, uint32(L)+8))
	kJ = *(*int32)(unsafe.Add(a, uint32(L)+60))
	m.StepsLeft = b - 1
	kK = Fn8440(m, u, kI, kJ, l5)
	a = m.M
	b = m.StepsLeft
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if kL == cy {
		goto x
	}
	fP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if fP == 25542640 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, fP)
	a = m.M
	b = m.StepsLeft
x:
	m.G0 = L - -64
	goto A
c9:
	kE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if !(kE-a1 <= aE) {
		fO = aE + a1
		*(*int32)(unsafe.Add(a, uint32(u)+52)) = fO
		kF = 0
		*(*uint8)(unsafe.Add(a, uint32(fO+cx))) = uint8(kF)
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto x
au:
	fQ = 0
	m.StepsLeft = b - 1
	kM = Fn8438(m, u, a1+9, fQ, l5)
	a = m.M
	b = m.StepsLeft
	if kM == fQ {
		goto x
	}
	kN = *(*int32)(unsafe.Add(a, uint32(u)))
	kO = *(*int32)(unsafe.Add(a, uint32(u)+52))
	base.MemoryCopy(m, kN+kO, a0, aE)
	kP = *(*int32)(unsafe.Add(a, uint32(u)+52))
	fR = kP + aE
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = fR
	kQ = *(*int32)(unsafe.Add(a, uint32(u)))
	kR = 0
	*(*uint8)(unsafe.Add(a, uint32(kQ+fR))) = uint8(kR)
	goto x
cz:
	fT = base.B2i32(-1 <= bv)
	goto cA
cB:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto j
cC:
	m.StepsLeft = b - 1
	kT = Fn1018(m, l0)
	a = m.M
	b = m.StepsLeft
	O = kT
	goto cD
cE:
	kU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if !(kU-a2 <= O) {
		fV = O + a2
		*(*int32)(unsafe.Add(a, uint32(v)+52)) = fV
		kV = 0
		*(*uint8)(unsafe.Add(a, uint32(fV+cA))) = uint8(kV)
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto j
ap:
	fX = 0
	m.StepsLeft = b - 1
	k2 = Fn8438(m, v, O+a2+1, fX, l5)
	a = m.M
	b = m.StepsLeft
	if k2 == fX {
		goto j
	}
	if O != 0 {
		goto da
	}
db:
	k5 = *(*int32)(unsafe.Add(a, uint32(v)+52))
	fY = k5 + O
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = fY
	k6 = *(*int32)(unsafe.Add(a, uint32(v)))
	k7 = 0
	*(*uint8)(unsafe.Add(a, uint32(k6+fY))) = uint8(k7)
	goto j
da:
	k3 = *(*int32)(unsafe.Add(a, uint32(v)))
	k4 = *(*int32)(unsafe.Add(a, uint32(v)+52))
	base.MemoryCopy(m, k3+k4, l0, O)
	goto db
br:
	f0 = base.B2i32(-1 <= bx)
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto d
bu:
	m.StepsLeft = b - 1
	k9 = Fn1018(m, ax)
	a = m.M
	b = m.StepsLeft
	Q = k9
	goto bv
bw:
	la = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(la-a3 <= Q) {
		f2 = Q + a3
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = f2
		lb = 0
		*(*uint8)(unsafe.Add(a, uint32(f2+cD))) = uint8(lb)
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto d
N:
	f4 = 0
	m.StepsLeft = b - 1
	li = Fn8438(m, d, Q+a3+1, f4, l5)
	a = m.M
	b = m.StepsLeft
	if li == f4 {
		goto d
	}
	if Q != 0 {
		goto dc
	}
dd:
	ll = *(*int32)(unsafe.Add(a, uint32(d)+52))
	f5 = ll + Q
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f5
	lm = *(*int32)(unsafe.Add(a, uint32(d)))
	ln = 0
	*(*uint8)(unsafe.Add(a, uint32(lm+f5))) = uint8(ln)
	goto d
dc:
	lj = *(*int32)(unsafe.Add(a, uint32(d)))
	lk = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryCopy(m, lj+lk, ax, Q)
	goto dd
bx:
	f7 = base.B2i32(-1 <= by)
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto e
bA:
	m.StepsLeft = b - 1
	lp = Fn1018(m, ay)
	a = m.M
	b = m.StepsLeft
	S = lp
	goto bB
bC:
	lq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if !(lq-a4 <= S) {
		f9 = S + a4
		*(*int32)(unsafe.Add(a, uint32(w)+52)) = f9
		lr = 0
		*(*uint8)(unsafe.Add(a, uint32(f9+cG))) = uint8(lr)
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto e
O:
	gb = 0
	m.StepsLeft = b - 1
	ly = Fn8438(m, w, S+a4+1, gb, l5)
	a = m.M
	b = m.StepsLeft
	if ly == gb {
		goto e
	}
	if S != 0 {
		goto de
	}
df:
	lB = *(*int32)(unsafe.Add(a, uint32(w)+52))
	gc = lB + S
	*(*int32)(unsafe.Add(a, uint32(w)+52)) = gc
	lC = *(*int32)(unsafe.Add(a, uint32(w)))
	lD = 0
	*(*uint8)(unsafe.Add(a, uint32(lC+gc))) = uint8(lD)
	goto e
de:
	lz = *(*int32)(unsafe.Add(a, uint32(w)))
	lA = *(*int32)(unsafe.Add(a, uint32(w)+52))
	base.MemoryCopy(m, lz+lA, ay, S)
	goto df
bD:
	aq = cI + 2
	gd = 0
	lF = *(*int32)(unsafe.Add(a, uint32(l5)))
	if gd < lF {
		cQ = gd
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aq <= aF {
		cQ = 1
		goto F
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bz = cJ + 1
	aG = aq + aF
	if base.B2i32(aG <= aq)|base.B2i32(aG <= 0) != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	cK = Fn1061(m, aG)
	a = m.M
	b = m.StepsLeft
	if cK == 0 {
		goto av
	}
	if cJ < 0 {
		goto aw
	}
	if bz < aF {
		goto dg
	}
	cL = aF
dh:
	if cL < aG {
		goto di
	}
	cM = aG
dj:
	if cM == 0 {
		goto aw
	}
	lG = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, cK, lG, cM)
aw:
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if lH == 0 {
		goto ax
	}
	ge = *(*int32)(unsafe.Add(a, uint32(d)))
	if ge == 25542640 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn1062(m, ge)
	a = m.M
	b = m.StepsLeft
ax:
	gf = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(gf)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(d))) = cK
	cR = gf
ay:
	if cR != 0 {
		goto dk
	}
dl:
	x = c + 180
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cS = m.G0
	T = cS + -64
	m.G0 = T
	lP = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < lP {
		goto n
	}
	gj = 0
	if az|base.B2i32(bA == gj) != 0 {
		goto dm
	}
	gk = gj
dn:
	if gk == 0 {
		goto do
	}
	if bA < 0 {
		goto dp
	}
	U = bA
dq:
	if U <= 0 {
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+52))
	gl = cT + a5
	if gl == az {
		goto dr
	}
	if base.B2i32(uint32(az) < uint32(cT))|base.B2i32(uint32(gl) <= uint32(az)) != 0 {
		goto az
	}
	lT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if U < lT-a5 {
		goto az
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(T)+60)) = cU
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(T)+16)) = uint16(cU)
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = cS + -47
	m.StepsLeft = b - 1
	lU = Fn8440(m, cS+-56, az, U, l5)
	a = m.M
	b = m.StepsLeft
	lV = *(*int32)(unsafe.Add(a, uint32(T)+8))
	lW = *(*int32)(unsafe.Add(a, uint32(T)+60))
	m.StepsLeft = b - 1
	lX = Fn8440(m, x, lV, lW, l5)
	a = m.M
	b = m.StepsLeft
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	if lY == cU {
		goto n
	}
	gn = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if gn == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, gn)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = T - -64
	k = c + 124
	mb = *(*int32)(unsafe.Add(a, uint32(c)+176))
	ar = mb + 2
	gr = 0
	mc = *(*int32)(unsafe.Add(a, uint32(l5)))
	if gr < mc {
		c2 = gr
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ar <= aH {
		c2 = 1
		goto G
	}
	cV = *(*int32)(unsafe.Add(a, uint32(k)+52))
	bB = cV + 1
	aI = ar + aH
	if base.B2i32(aI <= ar)|base.B2i32(aI <= 0) != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	cW = Fn1061(m, aI)
	a = m.M
	b = m.StepsLeft
	if cW == 0 {
		goto aA
	}
	if cV < 0 {
		goto aB
	}
	if bB < aH {
		goto ds
	}
	cX = aH
dt:
	if cX < aI {
		goto du
	}
	cY = aI
dv:
	if cY == 0 {
		goto aB
	}
	md = *(*int32)(unsafe.Add(a, uint32(k)))
	base.MemoryCopy(m, cW, md, cY)
aB:
	me = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if me == 0 {
		goto aC
	}
	gs = *(*int32)(unsafe.Add(a, uint32(k)))
	if gs == 25542640 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn1062(m, gs)
	a = m.M
	b = m.StepsLeft
aC:
	gt = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(gt)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(k))) = cW
	c3 = gt
aD:
	if c3 != 0 {
		goto dw
	}
dx:
	y = c + 124
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	c4 = m.G0
	V = c4 + -64
	m.G0 = V
	mm = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < mm {
		goto o
	}
	gx = 0
	if aA|base.B2i32(bC == gx) != 0 {
		goto dy
	}
	gy = gx
dz:
	if gy == 0 {
		goto dA
	}
	if bC < 0 {
		goto dB
	}
	W = bC
dC:
	if W <= 0 {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+52))
	gz = c5 + a6
	if gz == aA {
		goto dD
	}
	if base.B2i32(uint32(aA) < uint32(c5))|base.B2i32(uint32(gz) <= uint32(aA)) != 0 {
		goto aE
	}
	mq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if W < mq-a6 {
		goto aE
	}
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(V)+60)) = c6
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(V)+16)) = uint16(c6)
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = c4 + -47
	m.StepsLeft = b - 1
	mr = Fn8440(m, c4+-56, aA, W, l5)
	a = m.M
	b = m.StepsLeft
	ms = *(*int32)(unsafe.Add(a, uint32(V)+8))
	mt = *(*int32)(unsafe.Add(a, uint32(V)+60))
	m.StepsLeft = b - 1
	mu = Fn8440(m, y, ms, mt, l5)
	a = m.M
	b = m.StepsLeft
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if mv == c6 {
		goto o
	}
	gB = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if gB == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, gB)
	a = m.M
	b = m.StepsLeft
o:
	m.G0 = V - -64
	mC = *(*int32)(unsafe.Add(a, uint32(c)+232))
	gE = mC
	goto bE
F:
	cR = cQ
	goto ay
av:
	if aq <= 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	cN = Fn1061(m, aq)
	a = m.M
	b = m.StepsLeft
	if cN == 0 {
		goto aF
	}
	if cJ < 0 {
		goto aG
	}
	if bz < aF {
		goto dE
	}
	cO = aF
dF:
	if cO < aq {
		goto dG
	}
	cP = aq
dH:
	if cP == 0 {
		goto aG
	}
	lI = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, cN, lI, cP)
aG:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if lJ == 0 {
		goto aH
	}
	gg = *(*int32)(unsafe.Add(a, uint32(d)))
	if gg == 25542640 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn1062(m, gg)
	a = m.M
	b = m.StepsLeft
aH:
	gh = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(gh)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	cR = gh
	goto ay
dg:
	cL = bz
	goto dh
di:
	cM = cL
	goto dj
aF:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	cQ = 0
	goto F
dE:
	cO = bz
	goto dF
dG:
	cP = cO
	goto dH
dk:
	gi = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = gi + 1
	lK = *(*int32)(unsafe.Add(a, uint32(c)+180))
	lL = 47
	*(*uint8)(unsafe.Add(a, uint32(gi+lK))) = uint8(lL)
	lM = *(*int32)(unsafe.Add(a, uint32(c)+180))
	lN = *(*int32)(unsafe.Add(a, uint32(c)+232))
	lO = 0
	*(*uint8)(unsafe.Add(a, uint32(lM+lN))) = uint8(lO)
	goto dl
dm:
	gk = base.B2i32(-1 <= bA)
	goto dn
do:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto n
dp:
	m.StepsLeft = b - 1
	lQ = Fn1018(m, az)
	a = m.M
	b = m.StepsLeft
	U = lQ
	goto dq
dr:
	lR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if !(lR-a5 <= U) {
		gm = U + a5
		*(*int32)(unsafe.Add(a, uint32(x)+52)) = gm
		lS = 0
		*(*uint8)(unsafe.Add(a, uint32(gm+cT))) = uint8(lS)
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto n
az:
	gp = 0
	m.StepsLeft = b - 1
	lZ = Fn8438(m, x, U+a5+1, gp, l5)
	a = m.M
	b = m.StepsLeft
	if lZ == gp {
		goto n
	}
	if U != 0 {
		goto dI
	}
dJ:
	l8 = *(*int32)(unsafe.Add(a, uint32(x)+52))
	gq = l8 + U
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = gq
	l9 = *(*int32)(unsafe.Add(a, uint32(x)))
	ma = 0
	*(*uint8)(unsafe.Add(a, uint32(l9+gq))) = uint8(ma)
	goto n
dI:
	l6 = *(*int32)(unsafe.Add(a, uint32(x)))
	l7 = *(*int32)(unsafe.Add(a, uint32(x)+52))
	base.MemoryCopy(m, l6+l7, az, U)
	goto dJ
G:
	c3 = c2
	goto aD
aA:
	if ar <= 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	cZ = Fn1061(m, ar)
	a = m.M
	b = m.StepsLeft
	if cZ == 0 {
		goto aI
	}
	if cV < 0 {
		goto aJ
	}
	if bB < aH {
		goto dK
	}
	c0 = aH
dL:
	if c0 < ar {
		goto dM
	}
	c1 = ar
dN:
	if c1 == 0 {
		goto aJ
	}
	mf = *(*int32)(unsafe.Add(a, uint32(k)))
	base.MemoryCopy(m, cZ, mf, c1)
aJ:
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if mg == 0 {
		goto aK
	}
	gu = *(*int32)(unsafe.Add(a, uint32(k)))
	if gu == 25542640 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn1062(m, gu)
	a = m.M
	b = m.StepsLeft
aK:
	gv = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(gv)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(k))) = cZ
	c3 = gv
	goto aD
ds:
	cX = bB
	goto dt
du:
	cY = cX
	goto dv
aI:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	c2 = 0
	goto G
dK:
	c0 = bB
	goto dL
dM:
	c1 = c0
	goto dN
dw:
	gw = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = gw + 1
	mh = *(*int32)(unsafe.Add(a, uint32(c)+124))
	mi = 47
	*(*uint8)(unsafe.Add(a, uint32(gw+mh))) = uint8(mi)
	mj = *(*int32)(unsafe.Add(a, uint32(c)+124))
	mk = *(*int32)(unsafe.Add(a, uint32(c)+176))
	ml = 0
	*(*uint8)(unsafe.Add(a, uint32(mj+mk))) = uint8(ml)
	goto dx
dy:
	gy = base.B2i32(-1 <= bC)
	goto dz
dA:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto o
dB:
	m.StepsLeft = b - 1
	mn = Fn1018(m, aA)
	a = m.M
	b = m.StepsLeft
	W = mn
	goto dC
dD:
	mo = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if !(mo-a6 <= W) {
		gA = W + a6
		*(*int32)(unsafe.Add(a, uint32(y)+52)) = gA
		mp = 0
		*(*uint8)(unsafe.Add(a, uint32(gA+c5))) = uint8(mp)
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto o
aE:
	gC = 0
	m.StepsLeft = b - 1
	mw = Fn8438(m, y, W+a6+1, gC, l5)
	a = m.M
	b = m.StepsLeft
	if mw == gC {
		goto o
	}
	if W != 0 {
		goto dO
	}
dP:
	mz = *(*int32)(unsafe.Add(a, uint32(y)+52))
	gD = mz + W
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = gD
	mA = *(*int32)(unsafe.Add(a, uint32(y)))
	mB = 0
	*(*uint8)(unsafe.Add(a, uint32(mA+gD))) = uint8(mB)
	goto o
dO:
	mx = *(*int32)(unsafe.Add(a, uint32(y)))
	my = *(*int32)(unsafe.Add(a, uint32(y)+52))
	base.MemoryCopy(m, mx+my, aA, W)
	goto dP
D:
	df = de
	goto S
P:
	if as <= 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	db = Fn1061(m, as)
	a = m.M
	b = m.StepsLeft
	if db == 0 {
		goto aL
	}
	if c7 < 0 {
		goto aM
	}
	if bD < aJ {
		goto dQ
	}
	dc = aJ
dR:
	if dc < as {
		goto dS
	}
	dd = as
dT:
	if dd == 0 {
		goto aM
	}
	mG = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, db, mG, dd)
aM:
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if mH == 0 {
		goto aN
	}
	gI = *(*int32)(unsafe.Add(a, uint32(d)))
	if gI == 25542640 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn1062(m, gI)
	a = m.M
	b = m.StepsLeft
aN:
	gJ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(gJ)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	df = gJ
	goto S
bF:
	c9 = bD
	goto bG
bH:
	da = c9
	goto bI
aL:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	de = 0
	goto D
dQ:
	dc = bD
	goto dR
dS:
	dd = dc
	goto dT
bJ:
	gK = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = gK + 1
	mI = *(*int32)(unsafe.Add(a, uint32(c)+180))
	mJ = 47
	*(*uint8)(unsafe.Add(a, uint32(gK+mI))) = uint8(mJ)
	mK = *(*int32)(unsafe.Add(a, uint32(c)+180))
	mL = *(*int32)(unsafe.Add(a, uint32(c)+232))
	mM = 0
	*(*uint8)(unsafe.Add(a, uint32(mK+mL))) = uint8(mM)
	goto bK
bL:
	gM = base.B2i32(-1 <= bE)
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto f
bO:
	m.StepsLeft = b - 1
	mO = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	Y = mO
	goto bP
bQ:
	mP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if !(mP-a7 <= Y) {
		gO = Y + a7
		*(*int32)(unsafe.Add(a, uint32(z)+52)) = gO
		mQ = 0
		*(*uint8)(unsafe.Add(a, uint32(gO+dh))) = uint8(mQ)
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto f
T:
	gQ = 0
	m.StepsLeft = b - 1
	mX = Fn8438(m, z, Y+a7+1, gQ, l5)
	a = m.M
	b = m.StepsLeft
	if mX == gQ {
		goto f
	}
	if Y != 0 {
		goto dU
	}
dV:
	m0 = *(*int32)(unsafe.Add(a, uint32(z)+52))
	gR = m0 + Y
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = gR
	m1 = *(*int32)(unsafe.Add(a, uint32(z)))
	m2 = 0
	*(*uint8)(unsafe.Add(a, uint32(m1+gR))) = uint8(m2)
	goto f
dU:
	mY = *(*int32)(unsafe.Add(a, uint32(z)))
	mZ = *(*int32)(unsafe.Add(a, uint32(z)+52))
	base.MemoryCopy(m, mY+mZ, l2, Y)
	goto dV
E:
	dr = dq
	goto X
U:
	if at <= 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	dn = Fn1061(m, at)
	a = m.M
	b = m.StepsLeft
	if dn == 0 {
		goto aO
	}
	if dj < 0 {
		goto aP
	}
	if bF < aL {
		goto dW
	}
	do = aL
dX:
	if do < at {
		goto dY
	}
	dp = at
dZ:
	if dp == 0 {
		goto aP
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, dn, m7, dp)
aP:
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if m8 == 0 {
		goto aQ
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l)))
	if gV == 25542640 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn1062(m, gV)
	a = m.M
	b = m.StepsLeft
aQ:
	gW = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(gW)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(l))) = dn
	dr = gW
	goto X
bR:
	dl = bF
	goto bS
bT:
	dm = dl
	goto bU
aO:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	dq = 0
	goto E
dW:
	do = bF
	goto dX
dY:
	dp = do
	goto dZ
bV:
	gX = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = gX + 1
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	na = 47
	*(*uint8)(unsafe.Add(a, uint32(gX+m9))) = uint8(na)
	nb = *(*int32)(unsafe.Add(a, uint32(c)+124))
	nc = *(*int32)(unsafe.Add(a, uint32(c)+176))
	nd = 0
	*(*uint8)(unsafe.Add(a, uint32(nb+nc))) = uint8(nd)
	goto bW
bX:
	gZ = base.B2i32(-1 <= bG)
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto g
b0:
	m.StepsLeft = b - 1
	nf = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	aa = nf
	goto b1
b2:
	ng = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(ng-a8 <= aa) {
		g1 = aa + a8
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = g1
		nh = 0
		*(*uint8)(unsafe.Add(a, uint32(g1+dt))) = uint8(nh)
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto g
Y:
	g3 = 0
	m.StepsLeft = b - 1
	no = Fn8438(m, e, aa+a8+1, g3, l5)
	a = m.M
	b = m.StepsLeft
	if no == g3 {
		goto g
	}
	if aa != 0 {
		goto d0
	}
d1:
	nr = *(*int32)(unsafe.Add(a, uint32(e)+52))
	g4 = nr + aa
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = g4
	ns = *(*int32)(unsafe.Add(a, uint32(e)))
	nt = 0
	*(*uint8)(unsafe.Add(a, uint32(ns+g4))) = uint8(nt)
	goto g
d0:
	np = *(*int32)(unsafe.Add(a, uint32(e)))
	nq = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, np+nq, l2, aa)
	goto d1
b3:
	nw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if !(nw-ba <= aN) {
		g6 = aN + ba
		*(*int32)(unsafe.Add(a, uint32(i)+52)) = g6
		nx = 0
		*(*uint8)(unsafe.Add(a, uint32(g6+dw))) = uint8(nx)
		f = i
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	f = i
	goto s
aa:
	g8 = 0
	m.StepsLeft = b - 1
	nD = Fn8438(m, i, ba+2, g8, l5)
	a = m.M
	b = m.StepsLeft
	if nD == g8 {
		f = i
		goto s
	}
	nE = *(*int32)(unsafe.Add(a, uint32(i)))
	nF = *(*int32)(unsafe.Add(a, uint32(i)+52))
	base.MemoryCopy(m, nE+nF, a9, aN)
	nG = *(*int32)(unsafe.Add(a, uint32(i)+52))
	g9 = nG + aN
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = g9
	nH = *(*int32)(unsafe.Add(a, uint32(i)))
	nI = 0
	*(*uint8)(unsafe.Add(a, uint32(nH+g9))) = uint8(nI)
	f = i
	goto s
b4:
	hb = base.B2i32(-1 <= bH)
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto h
b7:
	m.StepsLeft = b - 1
	nK = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	ad = nK
	goto b8
b9:
	nL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(nL-bb <= ad) {
		hd = ad + bb
		*(*int32)(unsafe.Add(a, uint32(f)+52)) = hd
		nM = 0
		*(*uint8)(unsafe.Add(a, uint32(hd+dA))) = uint8(nM)
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto h
ab:
	hf = 0
	m.StepsLeft = b - 1
	nT = Fn8438(m, f, ad+bb+1, hf, l5)
	a = m.M
	b = m.StepsLeft
	if nT == hf {
		goto h
	}
	if ad != 0 {
		goto d2
	}
d3:
	nW = *(*int32)(unsafe.Add(a, uint32(f)+52))
	hg = nW + ad
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = hg
	nX = *(*int32)(unsafe.Add(a, uint32(f)))
	nY = 0
	*(*uint8)(unsafe.Add(a, uint32(nX+hg))) = uint8(nY)
	goto h
d2:
	nU = *(*int32)(unsafe.Add(a, uint32(f)))
	nV = *(*int32)(unsafe.Add(a, uint32(f)+52))
	base.MemoryCopy(m, nU+nV, l1, ad)
	goto d3
ca:
	n0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(n0-bd <= aO) {
		hi = aO + bd
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = hi
		n1 = 0
		*(*uint8)(unsafe.Add(a, uint32(hi+dD))) = uint8(n1)
		g = e
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	g = e
	goto t
ac:
	hk = 0
	m.StepsLeft = b - 1
	n7 = Fn8438(m, e, bd+2, hk, l5)
	a = m.M
	b = m.StepsLeft
	if n7 == hk {
		g = e
		goto t
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(e)))
	n9 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, n8+n9, bc, aO)
	oa = *(*int32)(unsafe.Add(a, uint32(e)+52))
	hl = oa + aO
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = hl
	ob = *(*int32)(unsafe.Add(a, uint32(e)))
	oc = 0
	*(*uint8)(unsafe.Add(a, uint32(ob+hl))) = uint8(oc)
	g = e
	goto t
cb:
	hn = base.B2i32(-1 <= bI)
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto i
ce:
	m.StepsLeft = b - 1
	oe = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	ag = oe
	goto cf
cg:
	of = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if !(of-be <= ag) {
		hp = ag + be
		*(*int32)(unsafe.Add(a, uint32(g)+52)) = hp
		og = 0
		*(*uint8)(unsafe.Add(a, uint32(hp+dH))) = uint8(og)
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto i
ad:
	hr = 0
	m.StepsLeft = b - 1
	on = Fn8438(m, g, ag+be+1, hr, l5)
	a = m.M
	b = m.StepsLeft
	if on == hr {
		goto i
	}
	if ag != 0 {
		goto d4
	}
d5:
	oq = *(*int32)(unsafe.Add(a, uint32(g)+52))
	hs = oq + ag
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = hs
	or = *(*int32)(unsafe.Add(a, uint32(g)))
	os = 0
	*(*uint8)(unsafe.Add(a, uint32(or+hs))) = uint8(os)
	goto i
d4:
	oo = *(*int32)(unsafe.Add(a, uint32(g)))
	op = *(*int32)(unsafe.Add(a, uint32(g)+52))
	base.MemoryCopy(m, oo+op, l1, ag)
	goto d5
ch:
	dJ = bw
	goto ci
af:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	hS = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if base.B2i32(dV == 0)|base.B2i32(dV != hS) != 0 {
		dZ = dV
		d0 = hS
		goto aR
	}
	dW = l1 + 1
	dX = 8445433
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if bP == 0 {
		dZ = bP
		d0 = dY
		goto aR
	}
	hT = 1
	if bP == dY {
		dW = dW + hT
		dX = dX + hT
		goto d6
	}
	dZ = bP
	d0 = dY
aR:
	if dZ-d0 != 0 {
		goto H
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	hU = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if base.B2i32(d1 == 0)|base.B2i32(d1 != hU) != 0 {
		d5 = d1
		d6 = hU
		goto aS
	}
	d2 = l2 + 1
	d3 = 8575779
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	if bQ == 0 {
		d5 = bQ
		d6 = d4
		goto aS
	}
	hV = 1
	if bQ == d4 {
		d2 = d2 + hV
		d3 = d3 + hV
		goto d7
	}
	d5 = bQ
	d6 = d4
aS:
	if d5-d6 == 0 {
		goto I
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	hW = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if base.B2i32(d7 == 0)|base.B2i32(d7 != hW) != 0 {
		eb = d7
		ec = hW
		goto aT
	}
	d8 = l2 + 1
	d9 = 8445638
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	if bR == 0 {
		eb = bR
		ec = ea
		goto aT
	}
	hX = 1
	if bR == ea {
		d8 = d8 + hX
		d9 = d9 + hX
		goto d8
	}
	eb = bR
	ec = ea
aT:
	if eb-ec == 0 {
		goto I
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	hY = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if base.B2i32(ed == 0)|base.B2i32(ed != hY) != 0 {
		eh = ed
		ei = hY
		goto aU
	}
	ee = l2 + 1
	ef = 8445722
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if bS == 0 {
		eh = bS
		ei = eg
		goto aU
	}
	hZ = 1
	if bS == eg {
		ee = ee + hZ
		ef = ef + hZ
		goto d9
	}
	eh = bS
	ei = eg
aU:
	if eh-ei == 0 {
		goto I
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	h0 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if base.B2i32(ej == 0)|base.B2i32(ej != h0) != 0 {
		en = ej
		eo = h0
		goto aV
	}
	ek = l2 + 1
	el = 8445748
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if bT == 0 {
		en = bT
		eo = em
		goto aV
	}
	h1 = 1
	if bT == em {
		ek = ek + h1
		el = el + h1
		goto ea
	}
	en = bT
	eo = em
aV:
	if en-eo != 0 {
		goto H
	}
I:
	oy = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < oy {
		goto aW
	}
	oz = *(*int32)(unsafe.Add(a, _consts[50]))
	if oz == 0 {
		goto eb
	}
	ic = *(*int32)(unsafe.Add(a, _consts[51]))
	if ic <= 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ic
aW:
	eu = 8637602
ec:
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	if oU == 0 {
		goto H
	}
	id = 8637602
	m.StepsLeft = b - 1
	ie = Fn8615(m, id, eu, ht, id, l1, l2, l3, l4, c+236, l5)
	a = m.M
	b = m.StepsLeft
	if ie != 0 {
		aw = ie
		goto u
	}
	ig = 0
	oV = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ig < oV {
		aw = ig
		goto u
	}
H:
	if bO == 0 {
		goto ah
	}
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if bo&base.B2i32(oW == 0) != 0 {
		goto ah
	}
	ev = bO
	goto ag
ed:
	dU = 0
	if bo == dU {
		ev = dU
		goto ag
	}
	bO = dU
	goto af
cj:
	n = hv
	goto ck
cl:
	m.StepsLeft = b - 1
	ow = Fn1018(m, n)
	a = m.M
	b = m.StepsLeft
	hw = ow + 2
	if hw == 0 {
		goto ee
	}
	m.StepsLeft = b - 1
	hx = Fn1061(m, hw)
	a = m.M
	b = m.StepsLeft
	if hx == 0 {
		goto ed
	}
	ah = hx
ef:
	if (n^ah)&3 != 0 {
		goto eg
	}
	if n&3 == 0 {
		aB = n
		aP = ah
		goto C
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(hy)
	if hy == 0 {
		goto y
	}
	hz = 1
	hA = ah + hz
	dL = n + hz
	if dL&3 == 0 {
		goto eh
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(hB)
	if hB == 0 {
		goto y
	}
	hC = 2
	hD = ah + hC
	dM = n + hC
	if dM&3 == 0 {
		goto ei
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	*(*uint8)(unsafe.Add(a, uint32(hD))) = uint8(hE)
	if hE == 0 {
		goto y
	}
	dN = 3
	hF = ah + dN
	dO = n + dN
	if dO&dN == 0 {
		goto ej
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	*(*uint8)(unsafe.Add(a, uint32(hF))) = uint8(hG)
	if hG == 0 {
		goto y
	}
	hH = 4
	aB = n + hH
	aP = ah + hH
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	hI = -2139062144
	if (16843008-bJ|bJ)&hI != hI {
		dR = aB
		bL = bJ
		bM = aP
		goto aY
	}
	hJ = aB
	hK = bJ
	dP = aP
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = hK
	hL = 4
	hM = dP + hL
	dQ = hJ + hL
	bK = *(*int32)(unsafe.Add(a, uint32(dQ)))
	hN = -2139062144
	if (16843008-bK|bK)&hN == hN {
		hJ = dQ
		hK = bK
		dP = hM
		goto ek
	}
	dR = dQ
	bL = bK
	bM = hM
aY:
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(bL)
	if bL&255 == 0 {
		goto y
	}
	dS = dR + 1
	hO = bM
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = 1
	hQ = hO + hP
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	*(*uint8)(unsafe.Add(a, uint32(hQ))) = uint8(hR)
	if hR != 0 {
		dS = dS + hP
		hO = hQ
		goto el
	}
y:
	dT = ah
	goto cm
ee:
	ah = 25542640
	goto ef
eg:
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	dR = n
	bL = ox
	bM = ah
	goto aY
eh:
	aB = dL
	aP = hA
	goto C
ei:
	aB = dM
	aP = hD
	goto C
ej:
	aB = dO
	aP = hF
	goto C
aX:
	oS = *(*int32)(unsafe.Add(a, _consts[52]))
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	eu = oT
	goto ec
eb:
	*(*int32)(unsafe.Add(a, _consts[44])) = 3712
	*(*int32)(unsafe.Add(a, _consts[50])) = 1
	m.StepsLeft = b - 1
	h = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto em
	}
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = ep
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(ep)
	*(*int32)(unsafe.Add(a, _consts[52])) = h
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 9
	m.StepsLeft = b - 1
	h3 = Fn926(m, 8550238)
	a = m.M
	b = m.StepsLeft
	h4 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ep < h4 {
		et = h4
		goto aZ
	}
	if h3 != 0 {
		goto en
	}
	am = 8637602
eo:
	m.StepsLeft = b - 1
	bU = Fn1018(m, am)
	a = m.M
	b = m.StepsLeft
	eq = m.G0
	ai = eq + -64
	m.G0 = ai
	oA = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < oA {
		goto p
	}
	h5 = 0
	if am|base.B2i32(bU == h5) != 0 {
		goto ep
	}
	h6 = h5
eq:
	if h6 == 0 {
		goto er
	}
	if bU < 0 {
		goto es
	}
	aj = bU
et:
	if aj <= 0 {
		goto p
	}
	er = *(*int32)(unsafe.Add(a, uint32(h)))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+52))
	h7 = er + bf
	if h7 == am {
		goto eu
	}
	if base.B2i32(uint32(am) < uint32(er))|base.B2i32(uint32(h7) <= uint32(am)) != 0 {
		goto a0
	}
	oE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aj < oE-bf {
		goto a0
	}
	es = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+60)) = es
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(ai)+16)) = uint16(es)
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = eq + -47
	m.StepsLeft = b - 1
	oF = Fn8440(m, eq+-56, am, aj, l5)
	a = m.M
	b = m.StepsLeft
	oG = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	oH = *(*int32)(unsafe.Add(a, uint32(ai)+60))
	m.StepsLeft = b - 1
	oI = Fn8440(m, h, oG, oH, l5)
	a = m.M
	b = m.StepsLeft
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	if oJ == es {
		goto p
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if h9 == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, h9)
	a = m.M
	b = m.StepsLeft
p:
	m.G0 = ai - -64
	oQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	et = oQ
aZ:
	*(*int32)(unsafe.Add(a, _consts[51])) = et
	oR = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < oR {
		goto aW
	}
	goto aX
em:
	*(*int32)(unsafe.Add(a, _consts[52])) = 0
	h2 = 7
	*(*int32)(unsafe.Add(a, uint32(l5))) = h2
	et = h2
	goto aZ
en:
	am = h3
	goto eo
ep:
	h6 = base.B2i32(-1 <= bU)
	goto eq
er:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto p
es:
	m.StepsLeft = b - 1
	oB = Fn1018(m, am)
	a = m.M
	b = m.StepsLeft
	aj = oB
	goto et
eu:
	oC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(oC-bf <= aj) {
		h8 = aj + bf
		*(*int32)(unsafe.Add(a, uint32(h)+52)) = h8
		oD = 0
		*(*uint8)(unsafe.Add(a, uint32(h8+er))) = uint8(oD)
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto p
a0:
	ia = 0
	m.StepsLeft = b - 1
	oK = Fn8438(m, h, aj+bf+1, ia, l5)
	a = m.M
	b = m.StepsLeft
	if oK == ia {
		goto p
	}
	if aj != 0 {
		goto ev
	}
ew:
	oN = *(*int32)(unsafe.Add(a, uint32(h)+52))
	ib = oN + aj
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = ib
	oO = *(*int32)(unsafe.Add(a, uint32(h)))
	oP = 0
	*(*uint8)(unsafe.Add(a, uint32(oO+ib))) = uint8(oP)
	goto p
ev:
	oL = *(*int32)(unsafe.Add(a, uint32(h)))
	oM = *(*int32)(unsafe.Add(a, uint32(h)+52))
	base.MemoryCopy(m, oL+oM, am, aj)
	goto ew
cq:
	eF = 0
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = eF
	*(*int64)(unsafe.Add(a, uint32(au))) = eF
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = eF
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+240))
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = pZ
	p0 = 1
	*(*uint8)(unsafe.Add(a, uint32(au)+12)) = uint8(p0)
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bg
	aw = au
	goto u
ex:
	*(*int32)(unsafe.Add(a, _consts[53])) = eD
	goto a
ey:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = iF
	goto a
B:
	if bh == 7 {
		goto ez
	}
	if aQ != 0 {
		goto a
	}
	if bV != 0 {
		goto eA
	}
	if ik != 0 {
		goto a
	}
	o7 = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if o7 != 0 {
		goto eB
	}
	ex = c + 236
	m.StepsLeft = b - 1
	bW = Fn8616(m, 8483659, -1, ex)
	a = m.M
	b = m.StepsLeft
	if bW != 0 {
		goto eC
	}
eD:
	pv = 1
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(pv)
	pw = *(*int32)(unsafe.Add(a, uint32(c)+236))
	iB = pw
eE:
	if 0 < iB {
		goto a
	}
	px = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if px == 0 {
		goto eF
	}
	iF = *(*int32)(unsafe.Add(a, _consts[53]))
	if 0 < iF {
		goto ey
	}
	pD = *(*int32)(unsafe.Add(a, _consts[56]))
	iG = pD
eG:
	m.StepsLeft = b - 1
	iH = Fn8593(m, iG, 8483659)
	a = m.M
	b = m.StepsLeft
	if iH == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	if A == 0 {
		goto a
	}
	pE = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if 0 < pE {
		goto a
	}
	iI = *(*int32)(unsafe.Add(a, _consts[57]))
	if iI != 0 {
		goto eH
	}
eI:
	iJ = *(*int32)(unsafe.Add(a, _consts[58]))
	if iJ != 0 {
		goto eJ
	}
eK:
	iK = *(*int32)(unsafe.Add(a, _consts[59]))
	if iK != 0 {
		goto eL
	}
eM:
	iL = *(*int32)(unsafe.Add(a, _consts[60]))
	if iL != 0 {
		goto eN
	}
eO:
	iM = *(*int32)(unsafe.Add(a, _consts[61]))
	if iM != 0 {
		goto eP
	}
eQ:
	iN = *(*int32)(unsafe.Add(a, _consts[62]))
	if iN != 0 {
		goto eR
	}
eS:
	iO = *(*int32)(unsafe.Add(a, _consts[63]))
	if iO != 0 {
		goto eT
	}
eU:
	iP = *(*int32)(unsafe.Add(a, _consts[64]))
	if iP != 0 {
		goto eV
	}
eW:
	iQ = *(*int32)(unsafe.Add(a, _consts[65]))
	if iQ != 0 {
		goto eX
	}
eY:
	iR = *(*int32)(unsafe.Add(a, _consts[66]))
	if iR == 0 {
		goto a
	}
	pX = *(*int32)(unsafe.Add(a, uint32(iR)+4))
	pY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if pX != pY {
		goto a
	}
q:
	ik = 1
	goto ai
cn:
	o2 = *(*int32)(unsafe.Add(a, uint32(c)+236))
	bh = o2
	goto B
eZ:
	iq = 3
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = iq
	if 0 < io {
		goto a
	}
	bh = iq
	goto B
aj:
	ip = 3
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = ip
	bh = ip
	goto B
co:
	m.StepsLeft = b - 1
	o6 = m.T0[l3].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l1, l2, bg+4)
	a = m.M
	b = m.StepsLeft
	io = *(*int32)(unsafe.Add(a, uint32(l5)))
	if o6 == 0 {
		goto eZ
	}
	if 0 < io {
		goto a
	}
	goto cp
ez:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	aw = 0
	goto u
eA:
	ew = ew + 1
	goto ai
eB:
	iB = bh
	goto eE
eC:
	p6 = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = p6
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 0
	o8 = *(*int32)(unsafe.Add(a, uint32(bW)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o8
	p7 = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = p7
	ir = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+252)) = uint8(ir)
	bi = c + 240
	o9 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if o9 <= ir {
		goto e0
	}
J:
	goto eD
e0:
	m.StepsLeft = b - 1
	av = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto e1
	}
	p8 = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = p8
	pa = *(*int32)(unsafe.Add(a, uint32(bi)+24))
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = pa
	p9 = *(*int64)(unsafe.Add(a, uint32(bi)+16))
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(av))) = qa
	pb = 1
	*(*uint8)(unsafe.Add(a, uint32(av)+12)) = uint8(pb)
	pc = 25955488
	is = *(*int32)(unsafe.Add(a, _consts[57]))
	if is == 0 {
		ak = pc
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	pd = *(*int32)(unsafe.Add(a, uint32(is)+4))
	if an == pd {
		goto b
	}
	pe = 25955492
	it = *(*int32)(unsafe.Add(a, _consts[58]))
	if it == 0 {
		ak = pe
		goto r
	}
	pf = *(*int32)(unsafe.Add(a, uint32(it)+4))
	if pf == an {
		goto b
	}
	pg = 25955496
	iu = *(*int32)(unsafe.Add(a, _consts[59]))
	if iu == 0 {
		ak = pg
		goto r
	}
	ph = *(*int32)(unsafe.Add(a, uint32(iu)+4))
	if ph == an {
		goto b
	}
	pi = 25955500
	iv = *(*int32)(unsafe.Add(a, _consts[60]))
	if iv == 0 {
		ak = pi
		goto r
	}
	pj = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	if pj == an {
		goto b
	}
	pk = 25955504
	iw = *(*int32)(unsafe.Add(a, _consts[61]))
	if iw == 0 {
		ak = pk
		goto r
	}
	pl = *(*int32)(unsafe.Add(a, uint32(iw)+4))
	if pl == an {
		goto b
	}
	pm = 25955508
	ix = *(*int32)(unsafe.Add(a, _consts[62]))
	if ix == 0 {
		ak = pm
		goto r
	}
	pn = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	if pn == an {
		goto b
	}
	po = 25955512
	iy = *(*int32)(unsafe.Add(a, _consts[63]))
	if iy == 0 {
		ak = po
		goto r
	}
	pp = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	if pp == an {
		goto b
	}
	pq = 25955516
	iz = *(*int32)(unsafe.Add(a, _consts[64]))
	if iz == 0 {
		ak = pq
		goto r
	}
	pr = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	if pr == an {
		goto b
	}
	ps = 25955520
	iA = *(*int32)(unsafe.Add(a, _consts[65]))
	if iA == 0 {
		ak = ps
		goto r
	}
	pt = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	if pt == an {
		goto b
	}
	pu = *(*int32)(unsafe.Add(a, _consts[66]))
	if pu != 0 {
		goto b
	}
	ak = 25955524
r:
	*(*int32)(unsafe.Add(a, _consts[67])) = 4788
	*(*int32)(unsafe.Add(a, uint32(ak))) = av
	goto J
e1:
	*(*int32)(unsafe.Add(a, uint32(ex))) = 7
	goto J
b:
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
	goto J
eF:
	py = 1
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(py)
	iC = 0
	pz = 4
	bX = c + 236
	pA = *(*int32)(unsafe.Add(a, uint32(bX)))
	if pA <= iC {
		goto e2
	}
e3:
	bj = 0
a1:
	*(*int32)(unsafe.Add(a, _consts[56])) = bj
	eD = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if 0 < eD {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+20)) = 4789
	*(*int32)(unsafe.Add(a, _consts[53])) = eD
	*(*int32)(unsafe.Add(a, _consts[67])) = 4788
	iG = bj
	goto eG
e2:
	m.StepsLeft = b - 1
	j = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto e4
	}
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = iC
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4738
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(j)+48)) = uint8(pz)
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 1056964608
	ey = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ey
	ez = ey * 12
	if ez == 0 {
		goto e5
	}
	m.StepsLeft = b - 1
	eA = Fn1061(m, ez)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = eA
	if eA == 0 {
		goto e6
	}
	eB = eA
e7:
	bY = eB
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(bY))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(bY+8))) = 0
	iE = bY + 12
	if uint32(iE) < uint32(ez+eB) {
		bY = iE
		goto e8
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = eC
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = eC
	pB = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+49)) = uint8(pB)
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(ey), float32(0.5)))
	pC = *(*int32)(unsafe.Add(a, uint32(bX)))
	if eC < pC {
		goto a2
	}
	bj = j
	goto a1
e4:
	*(*int32)(unsafe.Add(a, uint32(bX))) = 7
	bj = 0
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto e3
e6:
	*(*int32)(unsafe.Add(a, uint32(bX))) = 7
	goto a2
e5:
	iD = 25542640
	*(*int32)(unsafe.Add(a, uint32(j))) = iD
	eB = iD
	goto e7
eH:
	pF = *(*int32)(unsafe.Add(a, uint32(iI)+4))
	pG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if pF == pG {
		goto q
	}
	goto eI
eJ:
	pH = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	pI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if pH == pI {
		goto q
	}
	goto eK
eL:
	pJ = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	pK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if pJ == pK {
		goto q
	}
	goto eM
eN:
	pL = *(*int32)(unsafe.Add(a, uint32(iL)+4))
	pM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if pL == pM {
		goto q
	}
	goto eO
eP:
	pN = *(*int32)(unsafe.Add(a, uint32(iM)+4))
	pO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if pN == pO {
		goto q
	}
	goto eQ
eR:
	pP = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	pQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if pP == pQ {
		goto q
	}
	goto eS
eT:
	pR = *(*int32)(unsafe.Add(a, uint32(iO)+4))
	pS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if pR == pS {
		goto q
	}
	goto eU
eV:
	pT = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	pU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if pT == pU {
		goto q
	}
	goto eW
eX:
	pV = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	pW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if pV == pW {
		goto q
	}
	goto eY
cr:
	iT = 4
	goto cs
}
func Fn9199(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, c, s, am, bq, br, E, an, F, bs, u, G, ao, H, ap, bt int32
	var bu, v, I, aq, J, ar, bv, bw, as, K, at, e, f, L, bx, by int32
	var j, au, w, av, aw, bz, N, ax, x, ay, az, bA, O, P, aA, Q int32
	var R, bB, aB, bC, aC, bD, aD, bE, aE, aF, A, aG, aH, bF, bG, aI int32
	var bH, aJ, bI, aK, S, bJ, bK, T, bL, bM, U, bN, bO, V, bP, bQ int32
	var W, bR, bS, X, bT, bU, bV, aL, Y, bW, bX, bY, aM, Z, bZ, b0 int32
	var b1, aN, y, b2, q, k, b3, h, aa, b4, ab, B, r, C, aO, D int32
	var b5, i, b6, ac, aP, b7, ad, aQ, ae, aR, aS, b8, aT, b9, p, d int32
	var l, n, o, aU, ca, cb, cc, cd, ce, cf, cg, ch, aV, ci, t, cj int32
	var ck, cl, cm, aW, cn, aX, co, aY, cp, cq, aZ, cr, cs, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, g, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, z int32
	var af, bk, ag, bl, cW, ah, cX, cY, cZ, bm, ai, c0, c1, c2, bn, aj int32
	var c3, c4, c5, bo, c6 int32
	var ak, bp int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bq, br, ca, cb, cc, cd, ce, cf, cg, ch, ck, cr, ct, cu, cv, cx
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cy, cA, cB, cD, cE, cG, cH, cJ, cK, cM, cN, cP, cQ, cS, cT
	al = 0
	m.StepsLeft = b - 1
	c = Fn1061(m, 1396)
	a = m.M
	b = m.StepsLeft
	if c == al {
		goto c
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(s)
	am = 25543456
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(c))) = 25872636
	m.StepsLeft = b - 1
	bq = Fn8480(m, c+4, s, s)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = am
	m.StepsLeft = b - 1
	br = Fn8480(m, c+40, s, s)
	a = m.M
	b = m.StepsLeft
	if c != l0 {
		goto n
	}
o:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = ak
	*(*int32)(unsafe.Add(a, uint32(c))) = 25867452
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = ak
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 25543456
	as = 96
	K = c + as
	at = l0 + as
	m.StepsLeft = b - 1
	Fn8478(m, K, at)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+1388)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(c)+1380)) = ak
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+1316)) = uint16(e)
	f = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+1312)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+1252)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+1248)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+1184)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+1180)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+1120)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+1052)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+1048)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+988)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+984)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+920)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+856)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+852)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+788)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+784)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+724)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+656)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+592)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+588)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+524)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+460)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+392)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+328)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+260)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+196)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = f
	if l0 == c {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if L != 0 {
		goto p
	}
q:
	j = *(*int32)(unsafe.Add(a, uint32(c+76)))
	if j == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if au == 0 {
		goto a
	}
	w = -1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 12
	aw = *(*int32)(unsafe.Add(a, uint32(au)))
	bz = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	N = w*av + av
	ax = w
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = ax + 1
	if bz <= x {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(aw)))
	az = N + 12
	bA = *(*int32)(unsafe.Add(a, uint32(ay+N)))
	if bA < 0 {
		N = az
		ax = x
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(az+ay-8)))
	if O == 0 {
		w = x
		goto e
	}
	P = O - 4
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	if aA != 0 {
		goto t
	}
u:
	if P == 25542640 {
		w = x
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	w = x
	goto e
c:
	m.StepsLeft = b
	return c
n:
	E = c + 44
	an = 8
	F = c + an
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bs != 2 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if u == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ao = 0
	if base.B2i32(G == ao)|base.B2i32(G == 25542640) == ao {
		goto v
	}
w:
	H = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ap = 0
	if base.B2i32(H == ap)|base.B2i32(H == 25542640) == ap {
		goto x
	}
y:
	if u == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
f:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bt)
	m.StepsLeft = b - 1
	Fn8478(m, F, l0+an)
	a = m.M
	b = m.StepsLeft
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bu != 2 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if v == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aq = 0
	if base.B2i32(I == aq)|base.B2i32(I == 25542640) == aq {
		goto z
	}
A:
	J = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ar = 0
	if base.B2i32(J == ar)|base.B2i32(J == 25542640) == ar {
		goto B
	}
C:
	if v == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
g:
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bv)
	m.StepsLeft = b - 1
	Fn8478(m, E, l0+44)
	a = m.M
	b = m.StepsLeft
	goto o
v:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto C
p:
	bx = *(*int32)(unsafe.Add(a, uint32(L)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	m.StepsLeft = b - 1
	m.T0[by].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	goto q
d:
	S = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if S != 0 {
		goto D
	}
E:
	T = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if T != 0 {
		goto F
	}
G:
	U = *(*int32)(unsafe.Add(a, uint32(c)+1380))
	if U != 0 {
		goto H
	}
I:
	V = *(*int32)(unsafe.Add(a, uint32(c)+1384))
	if V != 0 {
		goto J
	}
K:
	W = *(*int32)(unsafe.Add(a, uint32(c)+1388))
	if W != 0 {
		goto L
	}
M:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if X != 0 {
		goto N
	}
	aL = 0
O:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aL
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if Y != 0 {
		goto P
	}
	aM = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aM
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if Z != 0 {
		goto R
	}
	aN = 0
S:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aN
	y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if y != 0 {
		goto T
	}
	a0 = 0
U:
	a1 = 1312
	a2 = 1248
	a3 = 1180
	a4 = 1116
	a5 = 1048
	a6 = 984
	a7 = 916
	a8 = 852
	a9 = 784
	ba = 720
	bb = 652
	bc = 588
	bd = 520
	be = 456
	bf = 388
	bg = 324
	bh = 256
	bi = 192
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a0
	bj = 128
	g = 0
	m.StepsLeft = b - 1
	ct = Fn8750(m, c+bj, l0+bj, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cu = Fn8750(m, c+bi, l0+bi, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cv = Fn8750(m, c+bh, l0+bh, g)
	a = m.M
	b = m.StepsLeft
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+320)))
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(cw)
	m.StepsLeft = b - 1
	cx = Fn8750(m, c+bg, l0+bg, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cy = Fn8750(m, c+bf, l0+bf, g)
	a = m.M
	b = m.StepsLeft
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+452)))
	*(*uint8)(unsafe.Add(a, uint32(c)+452)) = uint8(cz)
	m.StepsLeft = b - 1
	cA = Fn8750(m, c+be, l0+be, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cB = Fn8750(m, c+bd, l0+bd, g)
	a = m.M
	b = m.StepsLeft
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+584)))
	*(*uint8)(unsafe.Add(a, uint32(c)+584)) = uint8(cC)
	m.StepsLeft = b - 1
	cD = Fn8750(m, c+bc, l0+bc, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cE = Fn8750(m, c+bb, l0+bb, g)
	a = m.M
	b = m.StepsLeft
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+716)))
	*(*uint8)(unsafe.Add(a, uint32(c)+716)) = uint8(cF)
	m.StepsLeft = b - 1
	cG = Fn8750(m, c+ba, l0+ba, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cH = Fn8750(m, c+a9, l0+a9, g)
	a = m.M
	b = m.StepsLeft
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+848)))
	*(*uint8)(unsafe.Add(a, uint32(c)+848)) = uint8(cI)
	m.StepsLeft = b - 1
	cJ = Fn8750(m, c+a8, l0+a8, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cK = Fn8750(m, c+a7, l0+a7, g)
	a = m.M
	b = m.StepsLeft
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+980)))
	*(*uint8)(unsafe.Add(a, uint32(c)+980)) = uint8(cL)
	m.StepsLeft = b - 1
	cM = Fn8750(m, c+a6, l0+a6, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cN = Fn8750(m, c+a5, l0+a5, g)
	a = m.M
	b = m.StepsLeft
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1112)))
	*(*uint8)(unsafe.Add(a, uint32(c)+1112)) = uint8(cO)
	m.StepsLeft = b - 1
	cP = Fn8750(m, c+a4, l0+a4, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cQ = Fn8750(m, c+a3, l0+a3, g)
	a = m.M
	b = m.StepsLeft
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1244)))
	*(*uint8)(unsafe.Add(a, uint32(c)+1244)) = uint8(cR)
	m.StepsLeft = b - 1
	cS = Fn8750(m, c+a2, l0+a2, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cT = Fn8750(m, c+a1, l0+a1, g)
	a = m.M
	b = m.StepsLeft
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1376)))
	*(*uint8)(unsafe.Add(a, uint32(c)+1376)) = uint8(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if cV != 2 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if z == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bk = 0
	if base.B2i32(af == bk)|base.B2i32(af == 25542640) == bk {
		goto V
	}
W:
	ag = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bl = 0
	if base.B2i32(ag == bl)|base.B2i32(ag == 25542640) == bl {
		goto X
	}
Y:
	if z == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
h:
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(cW)
	m.StepsLeft = b - 1
	Fn8478(m, K, at)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	if ah != 0 {
		goto Z
	}
	bm = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+1380)) = bm
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+1384))
	if ai != 0 {
		goto ab
	}
	bn = 0
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+1384)) = bn
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+1388))
	if aj != 0 {
		goto ad
	}
	bo = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+1388)) = bo
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+1392))
	*(*int32)(unsafe.Add(a, uint32(c)+1392)) = c6
	goto c
af:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 25837860
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = aH
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bF&4 == aH {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aI = bG - 4
	bH = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bH - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aK = bI - 4
	if aK == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
i:
	if j == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto d
a:
	goto af
s:
	A = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if A == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if aG != 0 {
		goto ag
	}
ah:
	if A == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto a
t:
	Q = aA << 6
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = Q + O
	*(*int32)(unsafe.Add(a, uint32(R+-64))) = 25837860
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(R-60))))
	if bB&4 == 0 {
		goto j
	}
	aB = R - 48
	bC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bC - 4
	bD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bD - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aB)))
	aE = bE - 4
	if aE == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
j:
	aF = Q + -64
	if aF != 0 {
		Q = aF
		goto ai
	}
	goto u
ag:
	m.StepsLeft = b - 1
	Fn8591(m, aG)
	a = m.M
	b = m.StepsLeft
	goto ah
D:
	bJ = *(*int32)(unsafe.Add(a, uint32(S)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	m.StepsLeft = b - 1
	m.T0[bK].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	m.StepsLeft = b - 1
	m.T0[bM].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	m.StepsLeft = b - 1
	m.T0[bO].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	bP = *(*int32)(unsafe.Add(a, uint32(V)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	m.StepsLeft = b - 1
	m.T0[bQ].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	m.StepsLeft = b - 1
	m.T0[bS].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	m.StepsLeft = b - 1
	bV = m.T0[bU].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	b = m.StepsLeft
	aL = bV
	goto O
P:
	bW = *(*int32)(unsafe.Add(a, uint32(Y)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	m.StepsLeft = b - 1
	bY = m.T0[bX].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	aM = bY
	goto Q
R:
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	m.StepsLeft = b - 1
	b1 = m.T0[b0].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	b = m.StepsLeft
	aN = b1
	goto S
T:
	b2 = m.G0
	q = b2 - 16
	m.G0 = q
	m.StepsLeft = b - 1
	k = Fn1061(m, 76)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = 0
	b3 = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(b3)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(k))) = 25868680
	if k == y {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	m.StepsLeft = b - 1
	h = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 7
	C = 0
m:
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = C
	aO = *(*int32)(unsafe.Add(a, uint32(y)+72))
	D = q + 12
	b5 = m.G0
	i = b5 - 96
	m.G0 = i
	if aO == 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 0 < b6 {
		goto b
	}
	ac = -1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	ad = ac*12 + 8
	aQ = ac
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = aQ + 1
	if b7 <= ae {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aP)))
	aS = ad + 12
	b8 = *(*int32)(unsafe.Add(a, uint32(aR+ad+4)))
	if b8 < 0 {
		ad = aS
		aQ = ae
		goto al
	}
	aT = aS + aR
	b9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	p = *(*int32)(unsafe.Add(a, uint32(aT-4)))
	m.StepsLeft = b - 1
	d = Fn1061(m, 580)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 7
b:
	m.G0 = i + 96
	cq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if 0 < cq {
		goto k
	}
	aZ = 4
	m.StepsLeft = b - 1
	cr = Fn8750(m, k+aZ, y+aZ, 0)
	a = m.M
	b = m.StepsLeft
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(y)+68)))
	*(*uint8)(unsafe.Add(a, uint32(k)+68)) = uint8(cs)
k:
	m.G0 = q + 16
	a0 = k
	goto U
an:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = 63
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 4771
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 5244
	C = h
	goto m
ao:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 7
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	C = 0
	goto m
aj:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 4770
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4776
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	b4 = 4
	*(*uint16)(unsafe.Add(a, uint32(h)+52)) = uint16(b4)
	*(*int64)(unsafe.Add(a, uint32(h)+44)) = 1056964608
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 127
	m.StepsLeft = b - 1
	ab = Fn1061(m, 1524)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ab
	if ab == aa {
		goto ao
	}
	B = al
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = B + ab
	bp = 2147483649
	*(*int64)(unsafe.Add(a, uint32(r))) = bp
	*(*int64)(unsafe.Add(a, uint32(r+8))) = -9223372032559808512
	*(*int64)(unsafe.Add(a, uint32(r+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(r+24))) = bp
	if 1487 < uint32(B) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(r+44))) = 0
	*(*int64)(unsafe.Add(a, uint32(r+36))) = 2147483649
	B = B + 48
	goto ap
am:
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+520)) = uint16(l)
	n = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+516)) = n
	*(*uint16)(unsafe.Add(a, uint32(d)+456)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(d)+452)) = n
	*(*uint16)(unsafe.Add(a, uint32(d)+392)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = n
	*(*uint16)(unsafe.Add(a, uint32(d)+328)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = n
	*(*uint16)(unsafe.Add(a, uint32(d)+264)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = n
	*(*uint16)(unsafe.Add(a, uint32(d)+200)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = n
	*(*uint16)(unsafe.Add(a, uint32(d)+136)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = n
	*(*uint16)(unsafe.Add(a, uint32(d)+72)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = n
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = 9
	o = 0
	m.StepsLeft = b - 1
	aU = Fn8750(m, d+4, p, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ca = Fn8750(m, d+68, p - -64, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cb = Fn8750(m, d+132, p+128, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cc = Fn8750(m, d+196, p+192, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cd = Fn8750(m, d+260, p+256, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ce = Fn8750(m, d+324, p+320, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cf = Fn8750(m, d+388, p+384, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cg = Fn8750(m, d+452, p+448, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ch = Fn8750(m, d+516, p+512, o)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(i)+24)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = n
	m.StepsLeft = b - 1
	aV = Fn8750(m, i+20, b9, o)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	t = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = aU
	m.StepsLeft = b - 1
	Fn8594(m, i+92, ci, i+16, i+12, 3, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aV))) = 25837860
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if cl&4 == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i)+36))
	aW = cm - 4
	cn = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = cn - 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	if aX != 0 {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)+36))
	aY = co - 4
	if aY == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
l:
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if cp <= 0 {
		ac = ae
		goto ak
	}
	goto b
aq:
	cj = 2
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(t))) = 25837860
	m.StepsLeft = b - 1
	ck = Fn8750(m, t, aV, 0)
	a = m.M
	b = m.StepsLeft
	goto ar
V:
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto W
X:
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	cX = *(*int32)(unsafe.Add(a, uint32(ah)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+28))
	m.StepsLeft = b - 1
	cZ = m.T0[cY].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	b = m.StepsLeft
	bm = cZ
	goto aa
ab:
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+28))
	m.StepsLeft = b - 1
	c2 = m.T0[c1].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	b = m.StepsLeft
	bn = c2
	goto ac
ad:
	c3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+28))
	m.StepsLeft = b - 1
	c5 = m.T0[c4].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	b = m.StepsLeft
	bo = c5
	goto ae
}
func Fn9522(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, gj, d, gk, at, au, gl, p, c, cr, v, e, gm, w, av, aw int32
	var cs, ct, cu, gn, gp, gq, cv, g, gr, gs, gt, gu, gv, gw, ax, cw int32
	var gx, cx, a9, ba, gy, cy, cz, gz, X, ay, gA, cA, cB, bb, bc, gB int32
	var cC, cD, bd, cE, gC, be, H, gD, gE, Y, bf, bg, cF, gF, gG, gH int32
	var cG, Z, gI, bh, az, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, E, F int32
	var gS, aA, k, aa, l, cH, cI, I, aB, cJ, cK, G, aC, J, cL, cM int32
	var cN, q, aD, cO, cP, gT, aE, x, bi, bj, cQ, aF, aG, cR, cS, cT int32
	var cU, K, bk, gU, aH, gV, cV, cW, gW, gX, cX, gY, gZ, cY, g0, g1 int32
	var bl, aI, cZ, c0, c1, c2, c3, bm, bn, c4, g2, g3, c5, c6, c7, c8 int32
	var c9, da, db, y, aJ, bo, bp, dc, aK, aL, dd, de, df, L, dg, bq int32
	var g4, aM, g5, dh, di, g6, g7, dj, g8, g9, dk, ha, hb, br, aN, dl int32
	var dm, dn, do, bs, bt, dp, dq, hc, hd, dr, ds, dt, du, dv, dw, dx int32
	var dy, bu, ab, bv, dz, dA, dB, dC, dD, dE, dF, dG, ac, bw, aO, bx int32
	var dH, dI, dJ, dK, dL, N, dM, dN, dO, dP, dQ, dR, n, by, dS, t int32
	var dT, dU, z, he, dV, hf, dW, hg, dX, hh, dY, hi, dZ, hj, d0, hk int32
	var hl, d1, d2, d3, hm, d4, hn, d5, bz, ho, ad, d6, hp, hq, d7, hr int32
	var d8, bA, d9, ea, bB, aP, ae, bC, f, eb, af, ag, hs, ah, ec, bD int32
	var bE, ai, bF, ed, ht, hu, O, ee, hv, ef, eg, hw, aQ, bG, eh, ei int32
	var bH, ej, aR, ek, bI, aS, aj, ak, el, hx, hy, em, en, eo, P, ep int32
	var hz, eq, er, hA, aT, bJ, aU, al, es, et, aV, hB, bK, bL, eu, ev int32
	var bM, ew, aW, ex, ey, ez, bN, hC, bO, eA, eB, eC, am, h, bP, bQ int32
	var bR, eD, an, hD, bS, i, hE, hF, j, aX, Q, bT, eE, bU, bV, eF int32
	var hG, bW, eG, eH, eI, eJ, eK, eL, r, s, eM, hH, eN, hI, eO, hJ int32
	var eP, hK, eQ, hL, eR, hM, eS, hN, eT, hO, aY, eU, hP, hQ, hR, hS int32
	var eV, aZ, a0, eW, eX, eY, bX, eZ, hT, bY, e0, hU, hV, R, e1, e2 int32
	var hW, e3, e4, hX, e5, e6, hY, e7, e8, hZ, e9, a1, fa, fb, fc, fd int32
	var fe, ff, bZ, fg, h0, fh, b0, fi, fj, fk, fl, ao, b1, fm, ap, aq int32
	var b2, fn, fo, fp, S, fq, fr, fs, b3, ft, b4, b5, h1, fu, fv, fw int32
	var fx, fy, fz, a2, A, B, fA, h2, fB, h3, fC, h4, fD, h5, fE, h6 int32
	var fF, h7, fG, h8, a3, h9, fH, fI, ia, b6, ib, fJ, b7, ic, a4, fK int32
	var fL, fM, id, fN, ie, ig, b8, fO, b9, ca, fP, cb, ih, cc, fQ, fR int32
	var ii, ij, ik, cd, ce, cf, T, il, im, cg, in, fS, fT, io, ip, fU int32
	var iq, ar, ir, a5, fV, fW, is, ch, ci, it, iu, iv, iw, C, u, U int32
	var cj, ix, iy, as, fX, ck, cl, fY, fZ, iz, iA, a6, iB, iC, f0, iD int32
	var iE, iF, o, iG, f1, a7 int32
	var iH, iI, iJ, V, f2, cm, iK, f3, f4, f5, iL, cn, a8, f6, f7, W int64
	var f8, f9, iM, iN, ga, iO, iP, co, gb, gc, gd, cp, cq, ge, gf, iQ int64
	var gg, gh, gi int64
	_, _ = gS, hs
	D = 0
	gj = m.G0
	d = gj - 96
	m.G0 = d
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if gk == D {
		a7 = d
		goto g
	}
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = -999999999
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 4294967291705032713
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 34
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 16
	m.StepsLeft = b - 1
	au = Fn9519(m, l0, d+4, l2)
	a = m.M
	b = m.StepsLeft
	gl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if at < gl {
		o = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(au)))
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = cr
	v = d - -64
	e = d + 92
	gm = m.G0
	w = gm - 256
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+252)) = cr
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	cs = (av ^ aw) & 128
	ct = aw | av
	if ct&112 != 0 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	gS = base.B2i32(E < F)
	if E < F {
		goto z
	}
	aA = c
A:
	if F < E {
		goto B
	}
	k = F
C:
	if E < F {
		goto D
	}
	aa = p
E:
	if E < F {
		goto F
	}
	l = F
G:
	if 3 <= l {
		goto H
	}
	if k <= 49 {
		goto I
	}
	d4 = k
J:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[69]))))
	d5 = d4 + hn
	if uint32(d5) < 146 {
		ad = w
		d6 = D
		goto m
	}
	m.StepsLeft = b - 1
	bz = Fn1061(m, d5)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		ad = bz
		d6 = bz
		goto m
	}
	ho = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ho | 16
b:
	m.G0 = w + 256
	T = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if T == 0 {
		goto K
	}
	if T&221 == 0 {
		cg = T
		goto n
	}
	if T&1073741824 != 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	im = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(im)
	cg = T
n:
	in = *(*int32)(unsafe.Add(a, uint32(d)+84))
	fS = in | cg
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = fS
	fT = fS
M:
	if fT != 0 {
		goto N
	}
	io = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < io {
		o = d
		goto a
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ip == 1 {
		goto O
	}
P:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ar
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cn
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cn
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(ar)
	ir = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ar < ir {
		o = d
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(au)))
	fV = int32(*(*int8)(unsafe.Add(a, uint32(a5)+8)))
	if fV < 0 {
		goto Q
	}
	ch = ar
	ci = fV
R:
	if ci&48 != 0 {
		goto S
	}
	if ci&64 != 0 {
		goto T
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+9)))
	if iv == 0 {
		goto U
	}
V:
	a8 = 0
	C = *(*int32)(unsafe.Add(a, uint32(au)))
	u = *(*int32)(unsafe.Add(a, uint32(C)))
	if u <= 16 {
		goto W
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ix == 0 {
		goto X
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u <= as {
		goto Y
	}
	fX = u << 1
	m.StepsLeft = b - 1
	ck = Fn1061(m, fX)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if as != 0 {
		goto Z
	}
aa:
	fY = u - as
	if fY != 0 {
		goto ab
	}
ac:
	if cl != 25542640 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ck
	fZ = fX
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = fZ
Y:
	iz = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(iz)
	iA = *(*int32)(unsafe.Add(a, uint32(C)))
	if iA <= 0 {
		goto h
	}
	a6 = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(a6+C+9))))
	*(*uint8)(unsafe.Add(a, uint32(iB+a6))) = uint8(iC)
	f0 = a6 + 1
	iD = *(*int32)(unsafe.Add(a, uint32(C)))
	if f0 < iD {
		a6 = f0
		goto ag
	}
h:
	iE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = iF
	m.StepsLeft = b - 1
	Fn9517(m, l0)
	a = m.M
	b = m.StepsLeft
	o = d
a:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	if iG == 0 {
		a7 = o
		goto g
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if f1 == 25542640 {
		a7 = o
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, f1)
	a = m.M
	b = m.StepsLeft
	a7 = o
g:
	m.G0 = a7 + 96
	m.StepsLeft = b
	return
y:
	if ct&48 != 0 {
		goto ah
	}
	if aw&64 != 0 {
		goto o
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if gL|aw&48 != 0 {
		goto o
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)))
	if gM == 1 {
		goto ai
	}
o:
	if av&64 != 0 {
		goto i
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if gN|av&48 != 0 {
		goto i
	}
	gO = *(*int32)(unsafe.Add(a, uint32(p)))
	if gO != 1 {
		goto i
	}
ai:
	gP = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = gP | 128
	goto b
ah:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cu&16 != 0 {
		goto aj
	}
	if p == 0 {
		g = c
		goto j
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if gp&16 != 0 {
		goto ak
	}
	if cu&32 != 0 {
		goto al
	}
	cv = p
am:
	g = cv
j:
	gr = *(*int32)(unsafe.Add(a, uint32(g)))
	gs = *(*int32)(unsafe.Add(a, uint32(v)))
	if gr <= gs {
		goto an
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(gz)
	X = c + 9
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if ay <= 49 {
		goto ao
	}
	cA = ay
ap:
	cB = 9
	bb = X
	bc = g + cB
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(gB)
	cC = 1
	cD = bb + cC
	if uint32(cD) < uint32(c+cA+cB) {
		bb = cD
		bc = bc + cC
		goto aq
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 49 < bd {
		be = bd
		goto ar
	}
	cE = bd
as:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[69]))))
	be = gC
ar:
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if be <= H {
		goto d
	}
	if H <= 0 {
		goto at
	}
	if uint32(H) <= 49 {
		goto au
	}
	Y = H
av:
	bf = 1
	bg = Y + X - bf
	cF = H - Y + bf
	if cF != bf {
		goto aw
	}
ax:
	if uint32(bg) < uint32(X) {
		az = Y
		goto k
	}
	cG = c + 8
	Z = Y
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(cG+Z))))
	if gI|base.B2i32(Z == 1) != 0 {
		az = Z
		goto k
	}
	bh = Z - 1
	if uint32(X) <= uint32(cG+bh) {
		Z = bh
		goto ay
	}
	az = bh
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = az
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	gK = gJ&207 | 32
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(gK)
	goto b
aj:
	gn = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = gn | 1073741952
	g = c
	goto j
ak:
	gq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = gq | 1073741952
	g = p
	goto j
al:
	cv = c
	goto am
an:
	if c == g {
		goto d
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(gt)
	gu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gv
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(gw)
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if ax < 2 {
		goto d
	}
	cw = 10
	if uint32(ax) <= 49 {
		goto az
	}
	cx = ax
aA:
	a9 = g + cw
	ba = c + cw
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(gy)
	cy = 1
	cz = a9 + cy
	if uint32(cz) < uint32(cx+g+9) {
		a9 = cz
		ba = ba + cy
		goto aB
	}
	goto d
az:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[69]))))
	cx = gx
	goto aA
aC:
	cE = 0
	goto as
ao:
	if ay == 0 {
		goto aC
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[69]))))
	cA = gA
	goto ap
at:
	gD = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(gD)
	az = 1
	goto k
au:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[69]))))
	Y = gE
	goto av
aw:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	gG = *(*int32)(unsafe.Add(a, uint32(cF<<2)+uint32(_consts[70])))
	gH = base.I32_rem_u_s(gF, gG)
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(gH)
	goto ax
i:
	gQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(gQ)
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	gR = cs | 64
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(gR)
	goto b
z:
	aA = p
	goto A
B:
	k = E
	goto C
D:
	aa = c
	goto E
p:
	if cd != 0 {
		goto aD
	}
aE:
	if cf != 0 {
		goto aF
	}
aG:
	if ce == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, ce)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(cs)
	if uint32(am+h-1) < uint32(h) {
		i = am
		goto q
	}
	eD = h - 1
	an = am
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(eD+an))))
	if hD|base.B2i32(an == 1) != 0 {
		i = an
		goto q
	}
	bS = an - 1
	if uint32(h) <= uint32(eD+bS) {
		an = bS
		goto aH
	}
	i = bS
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	hE = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hE + hF
	j = w + 252
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	Q = i - aX
	if Q <= 0 {
		goto aI
	}
	hR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hR + Q
	hS = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = hS | 2048
	eV = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aZ <= eV {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	if aX < 0 {
		goto e
	}
	a0 = eV
aK:
	if Q == 1 {
		ao = h
		b1 = a0
		fm = 0
		goto aL
	}
	eW = i + (aX ^ -1)
	eX = 3
	eY = eW & eX
	if uint32(eX) <= uint32(Q-2) {
		goto aM
	}
	fd = h
	fe = a0
aN:
	ff = eY
	bZ = fd
	fg = fe
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if h0 != 0 {
		goto aP
	}
	b0 = fg
aQ:
	fi = 1
	fj = ff - fi
	if fj != 0 {
		ff = fj
		bZ = bZ + fi
		fg = b0
		goto aO
	}
	fk = b0
aR:
	fl = Q - 1
	ao = h + fl
	b1 = fk
	fm = fl
aL:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	aq = Q - fm
	b2 = aq - 1
	if b2 == 0 {
		goto aS
	}
	fI = b2 << 2
	ia = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[71])))
	b6 = int32(uint32(ia*int32(uint32(ap)>>(uint(b2)%32))) >> 17)
	ib = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[70])))
	if ap != b6*ib {
		goto aT
	}
	fJ = b1
aU:
	b7 = int32(uint32(b6*6554) >> 16)
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(b6+b7*-10)+uint32(_consts[72]))))
	*(*int32)(unsafe.Add(a, uint32(j))) = fJ + ic
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a4 <= 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	fK = 1 - aq
	if a4-fK <= 0 {
		goto c
	}
	fL = 1
	fM = 2
	id = *(*int32)(unsafe.Add(a, uint32(fK<<(uint(fM)%32))+uint32(_consts[70])))
	fN = aq << (uint(fM) % 32)
	ie = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[70])))
	ig = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[71])))
	b8 = ao + fL
	fO = b7
	b9 = c + 9
	ca = a4 - fL
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	cb = int32(uint32(int32(uint32(fP)>>(uint(aq)%32))*ig) >> 17)
	ih = fO + (fP-cb*ie)*id
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(ih)
	if ca <= 0 {
		goto c
	}
	cc = 1
	fQ = b9 + cc
	*(*uint8)(unsafe.Add(a, uint32(fQ))) = uint8(cb)
	fR = ca - cc
	if 0 < aq+fR {
		b8 = b8 + cc
		fO = cb
		b9 = fQ
		ca = fR
		goto aV
	}
c:
	ij = *(*int32)(unsafe.Add(a, uint32(j)))
	if ij == 0 {
		goto f
	}
	ik = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ik | 32
f:
	m.StepsLeft = b - 1
	Fn9897(m, c, v, j, e)
	a = m.M
	b = m.StepsLeft
	cd = bP
	ce = bQ
	cf = bR
	goto p
F:
	l = E
	goto G
H:
	cH = base.I32_div_s(k+8, int32(9))
	if 91 <= k {
		goto aW
	}
	I = w + 208
	aB = D
aX:
	cJ = base.I32_div_u_s(l+8, int32(9))
	if 91 <= uint32(l) {
		goto aY
	}
	G = w + 160
	aC = D
aZ:
	J = cJ + cH
	cL = base.I32_div_s(J+7, int32(8))
	cM = (J + cL) << 3
	if cM < 161 {
		goto a0
	}
	m.StepsLeft = b - 1
	cN = Fn1061(m, cM)
	a = m.M
	b = m.StepsLeft
	q = cN
	aD = cN
a1:
	cO = 0
	if q != 0 {
		goto a2
	}
	cP = 1
a3:
	if cP != 0 {
		goto a4
	}
	if 0 < k {
		goto a5
	}
	db = I
a6:
	if 0 < l {
		goto a7
	}
	dx = G
a8:
	dy = 3
	bu = cL << (uint(dy) % 32)
	ab = bu + q
	bv = dx - 4
	dz = J << (uint(dy) % 32)
	if J <= 0 {
		goto s
	}
	dA = q + bu
	dB = dA + dz
	dC = dA + 8
	if uint32(dC) < uint32(dB) {
		goto a9
	}
	dD = dC
ba:
	dE = (q^-1-bu+dD)&-8 + 8
	if dE == 0 {
		goto s
	}
	base.MemoryFill(m, ab, int32(0), dE)
s:
	dF = dz + ab
	if uint32(G) <= uint32(bv) {
		goto bb
	}
bc:
	if J <= 0 {
		goto bd
	}
	dR = q
	n = q
	by = ab
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = 8
	t = *(*int32)(unsafe.Add(a, uint32(by)))
	dT = base.I32_div_u_s(t, int32(100000000))
	*(*uint8)(unsafe.Add(a, uint32(n+dS))) = uint8(dT)
	dU = base.I32_div_u_s(t, int32(10000000))
	z = 246
	he = dU + dT*z
	*(*uint8)(unsafe.Add(a, uint32(n+7))) = uint8(he)
	dV = base.I32_div_u_s(t, int32(1000000))
	hf = dV + dU*z
	*(*uint8)(unsafe.Add(a, uint32(n+6))) = uint8(hf)
	dW = base.I32_div_u_s(t, int32(100000))
	hg = dW + dV*z
	*(*uint8)(unsafe.Add(a, uint32(n+5))) = uint8(hg)
	dX = base.I32_div_u_s(t, int32(10000))
	hh = dX + dW*z
	*(*uint8)(unsafe.Add(a, uint32(n+4))) = uint8(hh)
	dY = base.I32_div_u_s(t, int32(1000))
	hi = dY + dX*z
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(hi)
	dZ = base.I32_div_u_s(t, int32(100))
	hj = dZ + dY*z
	*(*uint8)(unsafe.Add(a, uint32(n+2))) = uint8(hj)
	d0 = base.I32_div_u_s(t, int32(10))
	hk = d0 + dZ*z
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(hk)
	hl = t + d0*z
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(hl)
	d1 = 9
	d2 = dR + d1
	d3 = by + dS
	if uint32(d3) < uint32(dF) {
		dR = d2
		n = n + d1
		by = d3
		goto be
	}
	am = d2 - q
	h = q
	bP = aD
	bQ = aB
	bR = aC
	goto l
aW:
	m.StepsLeft = b - 1
	cI = Fn1061(m, cH<<2)
	a = m.M
	b = m.StepsLeft
	I = cI
	aB = cI
	goto aX
aY:
	m.StepsLeft = b - 1
	cK = Fn1061(m, cJ<<2)
	a = m.M
	b = m.StepsLeft
	G = cK
	aC = cK
	goto aZ
a0:
	q = w
	aD = 0
	goto a1
a2:
	cP = base.B2i32(I == cO) | base.B2i32(G == cO)
	goto a3
a4:
	gT = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = gT | 16
	cd = aD
	ce = aB
	cf = aC
	goto p
a5:
	aE = aA + 9
	x = I
	bi = k
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	cQ = 8
	aF = bi - 1
	if uint32(cQ) <= uint32(aF) {
		goto bg
	}
	aG = aF
bh:
	cR = aG + 1
	cS = 3
	cT = cR & cS
	if uint32(aF) < uint32(cS) {
		goto bi
	}
	cU = bj
	K = 25891440
	bk = 0
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(K)))
	aH = aE + bk
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	cV = cU + gU*gV
	*(*int32)(unsafe.Add(a, uint32(x))) = cV
	cW = 4
	gW = *(*int32)(unsafe.Add(a, uint32(K+cW)))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(aH+1))))
	cX = gW*gX + cV
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	gY = *(*int32)(unsafe.Add(a, uint32(K+8)))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(aH+2))))
	cY = gY*gZ + cX
	*(*int32)(unsafe.Add(a, uint32(x))) = cY
	g0 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(aH+3))))
	bl = g0*g1 + cY
	*(*int32)(unsafe.Add(a, uint32(x))) = bl
	aI = bk + cW
	if cR&28 != aI {
		cU = bl
		K = K + 16
		bk = aI
		goto bj
	}
	cZ = aE + aI
	if cT == 0 {
		c9 = cZ
		goto bk
	}
	c0 = bl
	c1 = cZ
	c2 = aI
bl:
	c3 = c0
	bm = c2<<2 + 25891440
	bn = c1
	c4 = cT
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	c5 = g2*g3 + c3
	*(*int32)(unsafe.Add(a, uint32(x))) = c5
	c6 = 1
	c7 = bn + c6
	c8 = c4 - c6
	if c8 != 0 {
		c3 = c5
		bm = bm + 4
		bn = c7
		c4 = c8
		goto bm
	}
	c9 = c7
bk:
	da = x + 4
	if 1 < bi-aG {
		aE = c9
		x = da
		bi = aF - aG
		goto bf
	}
	db = da
	goto a6
bg:
	aG = cQ
	goto bh
bi:
	c0 = bj
	c1 = aE
	c2 = 0
	goto bl
a7:
	y = G
	aJ = aa + 9
	bo = l
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	dc = 8
	aK = bo - 1
	if uint32(dc) <= uint32(aK) {
		goto bo
	}
	aL = aK
bp:
	dd = aL + 1
	de = 3
	df = dd & de
	if uint32(aK) < uint32(de) {
		goto bq
	}
	L = 25891440
	dg = bp
	bq = 0
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(L)))
	aM = aJ + bq
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	dh = dg + g4*g5
	*(*int32)(unsafe.Add(a, uint32(y))) = dh
	di = 4
	g6 = *(*int32)(unsafe.Add(a, uint32(L+di)))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(aM+1))))
	dj = g6*g7 + dh
	*(*int32)(unsafe.Add(a, uint32(y))) = dj
	g8 = *(*int32)(unsafe.Add(a, uint32(L+8)))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(aM+2))))
	dk = g8*g9 + dj
	*(*int32)(unsafe.Add(a, uint32(y))) = dk
	ha = *(*int32)(unsafe.Add(a, uint32(L+12)))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(aM+3))))
	br = ha*hb + dk
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	aN = bq + di
	if dd&28 != aN {
		L = L + 16
		dg = br
		bq = aN
		goto br
	}
	dl = aJ + aN
	if df == 0 {
		dv = dl
		goto bs
	}
	dm = dl
	dn = br
	do = aN
bt:
	bs = do<<2 + 25891440
	bt = dm
	dp = dn
	dq = df
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bs)))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	dr = hc*hd + dp
	*(*int32)(unsafe.Add(a, uint32(y))) = dr
	ds = 1
	dt = bt + ds
	du = dq - ds
	if du != 0 {
		bs = bs + 4
		bt = dt
		dp = dr
		dq = du
		goto bu
	}
	dv = dt
bs:
	dw = y + 4
	if 1 < bo-aL {
		y = dw
		aJ = dv
		bo = aK - aL
		goto bn
	}
	dx = dw
	goto a8
bo:
	aL = dc
	goto bp
bq:
	dm = aJ
	dn = bp
	do = 0
	goto bt
a9:
	dD = dB
	goto ba
bb:
	dG = db - 4
	ac = G
	bw = 18
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(I) <= uint32(dG) {
		goto bw
	}
bx:
	dI = 1
	dJ = base.B2i32(ac != bv) & base.B2i32(dI < bw)
	if dJ != 0 {
		goto by
	}
	dK = 18
bz:
	dL = 0
	if dJ|base.B2i32(J <= dL) == dL {
		goto bA
	}
	dP = dK
bB:
	dQ = ac + 4
	if uint32(dQ) <= uint32(bv) {
		ac = dQ
		bw = dP
		goto bv
	}
	goto bc
bw:
	aO = ab + (ac-G)<<1
	bx = I
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = *(*int64)(unsafe.Add(a, uint32(aO)))
	iI = int64(*(*uint32)(unsafe.Add(a, uint32(ac))))
	iJ = int64(*(*uint32)(unsafe.Add(a, uint32(bx))))
	*(*int64)(unsafe.Add(a, uint32(aO))) = iH + iI*iJ
	dH = bx + 4
	if uint32(dH) <= uint32(dG) {
		aO = aO + 8
		bx = dH
		goto bC
	}
	goto bx
by:
	dK = bw - dI
	goto bz
bA:
	N = ab
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int64)(unsafe.Add(a, uint32(N)))
	if 1000000000 <= uint64(V) {
		goto bE
	}
bF:
	dO = N + 8
	if uint32(dO) < uint32(dF) {
		N = dO
		goto bD
	}
	dP = 18
	goto bB
bE:
	f2 = base.I64_div_u_s(V, int64(1000000000))
	if 1000000000000000000 <= uint64(V) {
		goto bG
	}
	f3 = f2
	f4 = V
bH:
	f5 = f3 & 4294967295
	*(*int64)(unsafe.Add(a, uint32(N))) = f4 + f5*-1000000000
	dN = N + 8
	iL = *(*int64)(unsafe.Add(a, uint32(dN)))
	*(*int64)(unsafe.Add(a, uint32(dN))) = iL + f5
	goto bF
bG:
	dM = N + 16
	cm = base.I64_div_u_s(V, int64(1000000000000000000))
	iK = *(*int64)(unsafe.Add(a, uint32(dM)))
	*(*int64)(unsafe.Add(a, uint32(dM))) = cm + iK
	f3 = cm*3294967296 + f2
	f4 = cm*-1000000000000000000 + V
	goto bH
bd:
	am = 0
	h = q
	bP = aD
	bQ = aB
	bR = aC
	goto l
m:
	hp = 0
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(hp)
	if k <= 49 {
		goto bI
	}
	d7 = k
bJ:
	if l <= 49 {
		goto bK
	}
	d8 = l
bL:
	bA = 9
	d9 = aa + bA
	ea = aA + bA
	bB = 0
	aP = 1
	ae = D
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ae+d9))))
	if bC != 0 {
		goto bN
	}
	hC = 0
	*(*uint8)(unsafe.Add(a, uint32(aP+ad))) = uint8(hC)
	bO = aP + 1
bO:
	eA = 1
	eB = ae + eA
	if uint32(d9+eB) < uint32(d8+aa+bA) {
		bB = bB - eA
		aP = bO
		ae = eB
		goto bM
	}
	eC = bO
bP:
	am = eC
	h = ad
	bP = d6
	bQ = D
	bR = D
	goto l
I:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[69]))))
	d4 = hm
	goto J
bI:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[69]))))
	d7 = hq
	goto bJ
bQ:
	eC = 1
	goto bP
bK:
	if l == 0 {
		goto bQ
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[69]))))
	d8 = hr
	goto bL
bN:
	f = ad + ae
	eb = bB + aP
	af = d7 + f
	ag = eb + f
	hs = base.B2i32(uint32(ag) < uint32(af))
	if uint32(ag) < uint32(af) {
		goto bR
	}
	ah = ag
bS:
	ec = 0
	if uint32(ag) < uint32(af) {
		goto bT
	}
	bD = af
bU:
	if uint32(f) < uint32(bD) {
		goto bV
	}
	ej = ea
	aR = f
	ek = f
	bI = ec
bW:
	if uint32(aR) < uint32(ah) {
		goto bX
	}
	aU = aR
	al = bI
bY:
	if al != 0 {
		goto bZ
	}
	ey = aU
	ez = f
b0:
	bN = ey - ez
t:
	bO = bN + ae
	goto bO
bR:
	ah = af
	goto bS
bT:
	bD = ag
	goto bU
bV:
	bE = ea
	ai = f
	bF = f
	ed = ec
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	O = ed + ht + bC*hu
	if uint32(O) <= 9 {
		goto b2
	}
	if 0 <= O {
		goto b3
	}
	ef = O + 100
	eg = int32(uint32(int32(uint32(ef)>>1)*26215) >> 17)
	hw = eg*246 + ef
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(hw)
	aQ = eg - 10
u:
	bG = 1
	eh = bE + bG
	ei = bF + bG
	bH = ai + bG
	if uint32(bH) < uint32(bD) {
		bE = eh
		ai = bH
		bF = ei
		ed = aQ
		goto b1
	}
	ej = eh
	aR = bH
	ek = ei
	bI = aQ
	goto bW
b2:
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(O)
	aQ = 0
	goto u
b3:
	ee = int32(uint32(int32(uint32(O)>>1)*26215) >> 17)
	hv = O + ee*246
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(hv)
	aQ = ee
	goto u
bX:
	aS = ej
	aj = aR
	ak = ek
	el = bI
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ak) < uint32(f+eb) {
		goto b5
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	em = bC * hy
	en = aS + 1
	eo = ak
b6:
	P = em + el
	if uint32(P) <= 9 {
		goto b7
	}
	if 0 <= P {
		goto b8
	}
	eq = P + 100
	er = int32(uint32(int32(uint32(eq)>>1)*26215) >> 17)
	hA = er*246 + eq
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(hA)
	aT = er - 10
v:
	bJ = aj + 1
	if uint32(bJ) < uint32(ah) {
		aS = en
		aj = bJ
		ak = eo
		el = aT
		goto b4
	}
	aU = bJ
	al = aT
	goto bY
b5:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	em = hx
	en = aS
	eo = ak + 1
	goto b6
b7:
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(P)
	aT = 0
	goto v
b8:
	ep = int32(uint32(int32(uint32(P)>>1)*26215) >> 17)
	hz = ep*246 + P
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(hz)
	aT = ep
	goto v
b9:
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(al)
	bN = aU + 1 - f
	goto t
bZ:
	if 0 < al {
		goto b9
	}
	es = 1
	if uint32(f) < uint32(ah) {
		goto ca
	}
	ew = es
	aW = f
cb:
	ex = ew + (al ^ -1)
	if ex == 0 {
		goto cc
	}
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(ex)
	ey = f
	ez = aW + 1
	goto b0
ca:
	et = es
	aV = f
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	bK = 9
	bL = et - hB + bK
	eu = base.B2i32(bK < bL)
	if bK < bL {
		goto ce
	}
	ev = bL
cf:
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(ev)
	bM = aV + 1
	if uint32(bM) < uint32(ah) {
		et = eu
		aV = bM
		goto cd
	}
	ew = eu
	aW = bM
	goto cb
ce:
	ev = 0
	goto cf
cc:
	bN = f - aW
	goto t
aI:
	bT = c + 9
	if h != bT {
		goto cg
	}
ch:
	hP = *(*int32)(unsafe.Add(a, uint32(j)))
	if hP == 0 {
		goto f
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = hQ | 2080
	goto f
cg:
	if i <= 0 {
		goto w
	}
	eE = i & 7
	if eE == 0 {
		goto ci
	}
	bU = h
	bV = bT
	eF = eE
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(hG)
	bW = 1
	eG = bU + bW
	eH = bV + bW
	eI = eF - bW
	if eI != 0 {
		bU = eG
		bV = eH
		eF = eI
		goto cj
	}
	eJ = eG
	eK = eH
	eL = i & -8
ck:
	if uint32(i) < 8 {
		goto w
	}
	r = eJ
	s = eK
	eM = eL + 8
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(hH)
	eN = 1
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(r+eN))))
	*(*uint8)(unsafe.Add(a, uint32(s+eN))) = uint8(hI)
	eO = 2
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(r+eO))))
	*(*uint8)(unsafe.Add(a, uint32(s+eO))) = uint8(hJ)
	eP = 3
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(r+eP))))
	*(*uint8)(unsafe.Add(a, uint32(s+eP))) = uint8(hK)
	eQ = 4
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(r+eQ))))
	*(*uint8)(unsafe.Add(a, uint32(s+eQ))) = uint8(hL)
	eR = 5
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(r+eR))))
	*(*uint8)(unsafe.Add(a, uint32(s+eR))) = uint8(hM)
	eS = 6
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(r+eS))))
	*(*uint8)(unsafe.Add(a, uint32(s+eS))) = uint8(hN)
	eT = 7
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(r+eT))))
	*(*uint8)(unsafe.Add(a, uint32(s+eT))) = uint8(hO)
	aY = 8
	eU = eM - aY
	if aY < eU {
		r = r + aY
		s = s + aY
		eM = eU
		goto cl
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	goto ch
ci:
	eJ = h
	eK = bT
	eL = i
	goto ck
aM:
	R = h
	e1 = a0
	e2 = eW & -4
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if hW != 0 {
		goto cn
	}
	e4 = e1
co:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(R+1))))
	if hX != 0 {
		goto cp
	}
	e6 = e4
cq:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(R+2))))
	if hY != 0 {
		goto cr
	}
	e8 = e6
cs:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(R+3))))
	if hZ != 0 {
		goto ct
	}
	a1 = e8
cu:
	fa = 4
	fb = R + fa
	fc = e2 - fa
	if fc != 0 {
		R = fb
		e1 = a1
		e2 = fc
		goto cm
	}
	if eY == 0 {
		fk = a1
		goto aR
	}
	fd = fb
	fe = a1
	goto aN
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	hV = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(hV)
	goto f
e:
	hU = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = hU | 32
	goto x
cv:
	if aZ == 1 {
		goto e
	}
	if 0 < i {
		goto cw
	}
cx:
	if aZ == 0 {
		goto x
	}
	goto e
aJ:
	if aX < 0 {
		goto cv
	}
	a0 = aZ
	goto aK
cw:
	bX = h
	eZ = i + 1
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if hT != 0 {
		goto cz
	}
	bY = 1
	e0 = eZ - bY
	if bY < e0 {
		bX = bX + bY
		eZ = e0
		goto cy
	}
	goto cx
cz:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto e
cn:
	e3 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = e3
	e4 = e3
	goto co
cp:
	e5 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = e5
	e6 = e5
	goto cq
cr:
	e7 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = e7
	e8 = e7
	goto cs
ct:
	e9 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = e9
	a1 = e9
	goto cu
aP:
	fh = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = fh
	b0 = fh
	goto aQ
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	ii = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(ii)
	goto c
aS:
	if 5 <= uint32(ap) {
		goto cA
	}
	if ap == 0 {
		goto cB
	}
	fp = 3
cC:
	*(*int32)(unsafe.Add(a, uint32(j))) = fp
cB:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if S <= 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	fq = c + 9
	fr = S & 7
	if fr == 0 {
		goto cD
	}
	fs = ao
	b3 = fq
	ft = fr
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = 1
	b5 = fs + b4
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(h1)
	fu = b3 + b4
	fv = ft - b4
	if fv != 0 {
		fs = b5
		b3 = fu
		ft = fv
		goto cE
	}
	fw = b5
	fx = fu
	fy = S & -8
cF:
	if uint32(S) < 8 {
		goto c
	}
	fz = fy + 8
	a2 = 0
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = fx + a2
	B = fw + a2
	fA = 1
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(B+fA))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(h2)
	fB = 2
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(B+fB))))
	*(*uint8)(unsafe.Add(a, uint32(A+fA))) = uint8(h3)
	fC = 3
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(B+fC))))
	*(*uint8)(unsafe.Add(a, uint32(A+fB))) = uint8(h4)
	fD = 4
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(B+fD))))
	*(*uint8)(unsafe.Add(a, uint32(A+fC))) = uint8(h5)
	fE = 5
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(B+fE))))
	*(*uint8)(unsafe.Add(a, uint32(A+fD))) = uint8(h6)
	fF = 6
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(B+fF))))
	*(*uint8)(unsafe.Add(a, uint32(A+fE))) = uint8(h7)
	fG = 7
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(B+fG))))
	*(*uint8)(unsafe.Add(a, uint32(A+fF))) = uint8(h8)
	a3 = 8
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(B+a3))))
	*(*uint8)(unsafe.Add(a, uint32(A+fG))) = uint8(h9)
	fH = fz - a3
	if a3 < fH {
		fz = fH
		a2 = a2 + a3
		goto cG
	}
	goto c
cA:
	fn = 5
	if ap != fn {
		goto cH
	}
	fo = b1 + fn
cI:
	fp = fo
	goto cC
cH:
	fo = 7
	goto cI
cD:
	fw = ao
	fx = fq
	fy = S
	goto cF
aT:
	fJ = 1
	goto aU
aD:
	m.StepsLeft = b - 1
	Fn1062(m, cd)
	a = m.M
	b = m.StepsLeft
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn1062(m, cf)
	a = m.M
	b = m.StepsLeft
	goto aG
K:
	il = *(*int32)(unsafe.Add(a, uint32(d)+84))
	fT = il
	goto M
L:
	cg = T & -1073741825
	goto n
N:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	o = d
	goto a
O:
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if fU != 25542640 {
		goto cJ
	}
cK:
	iq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(iq)
	goto P
cJ:
	m.StepsLeft = b - 1
	Fn1062(m, fU)
	a = m.M
	b = m.StepsLeft
	goto cK
Q:
	fW = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(fW)
	is = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+8)))
	ch = fW
	ci = is
	goto R
S:
	it = ch | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(it)
	o = d
	goto a
T:
	iu = ch | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(iu)
	o = d
	goto a
U:
	iw = *(*int32)(unsafe.Add(a, uint32(a5)))
	if iw == 1 {
		o = d
		goto a
	}
	goto V
W:
	if u <= 0 {
		goto cL
	}
	f6 = base.I64_extend_i32_u(u)
	f7 = f6 & 3
	if 4 <= uint32(u) {
		goto cM
	}
	gd = a8
	cp = a8
cN:
	cj = base.I32_wrap_i64(cp) + C + 9
	cq = cp << 2
	ge = gd
	gf = f7
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = int64(*(*uint8)(unsafe.Add(a, uint32(cj))))
	gg = iQ<<(uint(cq)%64) | ge
	gh = gf - 1
	if gh != 0 {
		cj = cj + 1
		cq = cq + 4
		ge = gg
		gf = gh
		goto cO
	}
	gi = gg
cP:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = gi
	goto h
cL:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto h
cM:
	U = C + 12
	W = 0
	f8 = a8
	f9 = a8
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = int64(*(*uint8)(unsafe.Add(a, uint32(U-3))))
	iN = int64(*(*uint8)(unsafe.Add(a, uint32(U-2))))
	ga = 4
	iO = int64(*(*uint8)(unsafe.Add(a, uint32(U-1))))
	iP = int64(*(*uint8)(unsafe.Add(a, uint32(U))))
	co = iM<<(uint(W)%64) | f8 | iN<<(uint(W+ga)%64) | iO<<(uint(W+8)%64) | iP<<(uint(W+12)%64)
	gb = f9 + ga
	gc = W + 16
	if f6<<2&8589934576 != gc {
		U = U + 4
		W = gc
		f8 = co
		f9 = gb
		goto cQ
	}
	if f7 == 0 {
		gi = co
		goto cP
	}
	gd = co
	cp = gb
	goto cN
X:
	m.StepsLeft = b - 1
	iy = Fn1063(m, 1, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = iy
	fZ = u
	goto af
Z:
	base.MemoryCopy(m, ck, cl, as)
	goto aa
ab:
	base.MemoryFill(m, as+ck, int32(0), fY)
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1062(m, cl)
	a = m.M
	b = m.StepsLeft
	goto ae
}
func Fn9548(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, A, B, ap, L, aq, e, C, ar, i, bG, as, bH, at, bI, bJ int32
	var bK, au, bL, c, N, av, j, bM, aw, bN, ax, bO, q, bP, O, f int32
	var bQ, bR, bS, bT, r, ay, bU, bV, bW, bX, az, bY, D, aA, bZ, aB int32
	var b0, P, aC, aD, aE, b1, aF, Q, b2, b3, b4, aG, aH, aI, b5, aJ int32
	var s, R, E, aK, b6, b7, S, T, b8, b9, ca, aL, cb, cc, cd, aM int32
	var ce, cf, cg, t, n, U, aN, aO, V, aP, aQ, ch, W, aR, ci, X int32
	var aS, cj, aT, ck, cl, cm, cn, co, aU, o, Y, aV, aW, Z, aX, aY int32
	var cp, aa, aZ, cq, ab, a0, cr, a1, cs, ct, a2, cu, a3, cv, a4, u int32
	var cw, a5, cx, cy, a6, cz, a7, cA, a8, cB, d, ac, a9, h, cC, ba int32
	var cD, bb, cE, F, cF, g, cG, cH, cI, cJ, v, bc, cK, cL, cM, cN int32
	var bd, cO, G, be, cP, bf, cQ, ad, bg, bh, bi, cR, bj, ae, cS, cT int32
	var cU, bk, bl, bm, cV, w, x, af, H, bn, cW, cX, ag, ah, cY, cZ int32
	var c0, bo, c1, c2, c3, bp, c4, c5, c6, y, p, ai, bq, br, aj, bs int32
	var bt, c7, ak, bu, c8, al, bv, c9, bw, da, db, dc, dd, de, df, I int32
	var am, bx, by, bz, dg, dh, bA, bB, di, J, dj, dk, dl, bC, dm, dn int32
	var do, bD, dp, dq int32
	var k, z, an, dr, bE, l, ao, ds, bF int64
	_, _, _, _, _ = ca, cg, c0, c6, de
	K = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if base.B2i32(A < K)|base.B2i32(B < A)|base.B2i32(B <= K) == K {
		goto t
	}
	L = A
u:
	aq = 0
	if base.B2i32(L != B)|base.B2i32(B <= aq) == aq {
		goto v
	}
	if 0 <= L {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	au = bK
w:
	bL = m.G0
	c = bL - 416
	m.G0 = c
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(N)
	av = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = av
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(j)
	bM = 65533
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bM)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25882588
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = -2
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = j
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+408)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = j
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(j)
	aw = 2
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = aw
	bN = 17
	*(*uint8)(unsafe.Add(a, uint32(c)+354)) = uint8(bN)
	*(*uint16)(unsafe.Add(a, uint32(c)+352)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = 25879776
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(c)+316)) = uint16(j)
	*(*uint16)(unsafe.Add(a, uint32(c)+256)) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 25886640
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 25887160
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(N)
	ax = 25882712
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = ax
	*(*uint8)(unsafe.Add(a, uint32(c)+216)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = ax
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 25888440
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = j
	bO = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+156)) = uint16(bO)
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = c + 376
	q = c + 344
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < bP {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(au)))
	if O == 0 {
		goto x
	}
	f = l1 + 288
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	m.StepsLeft = b - 1
	m.T0[bR].(func(*base.Module, int32, int32, int32, int32))(m, O, f, c+8, l2)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bS {
		goto a
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	if bT == 1 {
		goto y
	}
	r = int32(*(*int16)(unsafe.Add(a, uint32(c)+158)))
	if r == -1 {
		goto z
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	if bV != 1 {
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+296))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	if bW+bX-1 <= r {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
h:
	az = int32(*(*int16)(unsafe.Add(a, uint32(c)+156)))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	if bY < az {
		goto A
	}
B:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if r <= aA {
		goto C
	}
	aC = aA + D - 1
	if aC < r {
		goto b
	}
	aD = 1
	aE = aC - r + aD
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if b1 == aD {
		goto D
	}
	dr = *(*int64)(unsafe.Add(a, uint32(f)+48))
	bE = -1
	aH = D - aE
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = dr & (bE<<(uint(base.I64_extend_i32_u(aH<<2))%64) ^ bE)
	aI = aH
E:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aI
	m.StepsLeft = b - 1
	Fn9517(m, f)
	a = m.M
	b = m.StepsLeft
b:
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < b5 {
		goto a
	}
	aJ = 4
	s = l1 + aJ
	R = 0
	m.StepsLeft = b - 1
	E = Fn9554(m, c+8|aJ, f, s, R, l2)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(c)+196))
	b6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	m.StepsLeft = b - 1
	S = m.T0[b7].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aK, s, R, E, l2)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(c)+192))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if R < b8 {
		goto F
	}
	aL = 0
	cb = *(*int32)(unsafe.Add(a, uint32(T)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	m.StepsLeft = b - 1
	cd = m.T0[cc].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, T, s, aL, E+S, l2)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(c)+188))
	ce = *(*int32)(unsafe.Add(a, uint32(aM)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	m.StepsLeft = b - 1
	cg = m.T0[cf].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aM, s, aL, S+cd+E, l2)
	a = m.M
	b = m.StepsLeft
G:
	t = l1 + 352
	if t != q {
		goto H
	}
I:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(l1)+364)) = cn
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25882588
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	if co == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if aU == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(q))) = 25879776
	o = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if o != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 25886640
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	if cs&4 == 0 {
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+268))
	a2 = ct - 4
	cu = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cu - 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	if a3 != 0 {
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+268))
	a4 = cv - 4
	if a4 == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 25887160
	u = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if u == 0 {
		goto j
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if cw == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a5 == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, a5)
	a = m.M
	b = m.StepsLeft
k:
	if u == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25837860
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if cx&4 == 0 {
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a6 = cy - 4
	cz = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = cz - 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	if a7 != 0 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a8 = cA - 4
	if a8 == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, a8)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = c + 416
L:
	df = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < df {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	bx = 0
	if I|base.B2i32(am <= bx) == bx {
		goto M
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if dh != 0 {
		goto N
	}
	bA = 40
O:
	bB = I + am
	if 0 < bA-bB {
		goto P
	}
	m.StepsLeft = b - 1
	di = Fn9499(m, l1+4, I, 1, l2)
	a = m.M
	b = m.StepsLeft
	J = di
m:
	dj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dj {
		goto l
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if dl != 0 {
		goto Q
	}
	bC = l1 + 8
R:
	dm = 0
	*(*uint16)(unsafe.Add(a, uint32(J<<1+bC))) = uint16(dm)
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if do != 0 {
		goto S
	}
	bD = l1 + 88
T:
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(bD+J))) = uint8(dp)
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = dq - 1
l:
	m.StepsLeft = b
	return
t:
	ap = A + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = ap
	L = ap
	goto u
g:
	cB = m.G0
	d = cB - 464
	m.G0 = d
	ac = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(ac)
	a9 = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a9
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(h)
	cC = 65533
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cC)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25882588
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = -2
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = h
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = l
	*(*uint8)(unsafe.Add(a, uint32(d)+408)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d)+392)) = h
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(h)
	ba = 2
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = ba
	cD = 17
	*(*uint8)(unsafe.Add(a, uint32(d)+354)) = uint8(cD)
	*(*uint16)(unsafe.Add(a, uint32(d)+352)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(d)+348)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = 25879776
	*(*int64)(unsafe.Add(a, uint32(d)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(d)+316)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(d)+256)) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = 25886640
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+232)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+228)) = 25887160
	*(*uint8)(unsafe.Add(a, uint32(d)+224)) = uint8(ac)
	bb = 25882712
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = bb
	*(*uint8)(unsafe.Add(a, uint32(d)+216)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = bb
	*(*int64)(unsafe.Add(a, uint32(d)+204)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = 25888440
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = h
	cE = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+156)) = uint16(cE)
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = d + 376
	*(*int64)(unsafe.Add(a, uint32(d)+456)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+448)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+432)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+424)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = l
	m.StepsLeft = b - 1
	F = Fn9553(m, d, l0, h, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	cF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < cF {
		goto c
	}
	if F == 0 {
		goto U
	}
	g = l1 + 288
	cG = *(*int32)(unsafe.Add(a, uint32(F)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	m.StepsLeft = b - 1
	m.T0[cH].(func(*base.Module, int32, int32, int32, int32))(m, F, g, d+8, l2)
	a = m.M
	b = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cI {
		goto c
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+164)))
	if cJ == 1 {
		goto V
	}
	v = int32(*(*int16)(unsafe.Add(a, uint32(d)+158)))
	if v == -1 {
		goto W
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	if cL != 1 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+296))
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	if cM+cN-1 <= v {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
n:
	bd = int32(*(*int16)(unsafe.Add(a, uint32(d)+156)))
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	if cO < bd {
		goto X
	}
Y:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if G == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if v <= be {
		goto Z
	}
	bg = be + G - 1
	if bg < v {
		goto d
	}
	bh = 1
	bi = bg - v + bh
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if cR == bh {
		goto aa
	}
	ds = *(*int64)(unsafe.Add(a, uint32(g)+48))
	bF = -1
	bl = G - bi
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = ds & (bF<<(uint(base.I64_extend_i32_u(bl<<2))%64) ^ bF)
	bm = bl
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bm
	m.StepsLeft = b - 1
	Fn9517(m, g)
	a = m.M
	b = m.StepsLeft
d:
	cV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cV {
		goto c
	}
	w = d + 344
	x = l1 + 4
	af = 0
	m.StepsLeft = b - 1
	H = Fn9554(m, d+12, g, x, af, l2)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(d)+196))
	cW = *(*int32)(unsafe.Add(a, uint32(bn)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	m.StepsLeft = b - 1
	ag = m.T0[cX].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, bn, x, af, H, l2)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(d)+192))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if af < cY {
		goto ac
	}
	bo = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	m.StepsLeft = b - 1
	c3 = m.T0[c2].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ah, x, bo, H+ag, l2)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(d)+188))
	c4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	m.StepsLeft = b - 1
	c6 = m.T0[c5].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, bp, x, bo, ag+c3+H, l2)
	a = m.M
	b = m.StepsLeft
ad:
	y = l1 + 352
	if y != w {
		goto ae
	}
af:
	dd = *(*int32)(unsafe.Add(a, uint32(d)+184))
	*(*int32)(unsafe.Add(a, uint32(l1)+364)) = dd
c:
	m.StepsLeft = b - 1
	de = Fn9543(m, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 464
	goto L
v:
	m.StepsLeft = b - 1
	e = Fn1061(m, 464)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		C = 1
		*(*uint16)(unsafe.Add(a, uint32(e)+40)) = uint16(C)
		ar = 25837860
		*(*int32)(unsafe.Add(a, uint32(e)+36)) = ar
		i = 0
		*(*int32)(unsafe.Add(a, uint32(e)+32)) = i
		*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(i)
		bG = 65533
		*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bG)
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25882588
		*(*int32)(unsafe.Add(a, uint32(e))) = i
		*(*uint8)(unsafe.Add(a, uint32(e)+164)) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(e)+144)) = -2
		*(*uint8)(unsafe.Add(a, uint32(e)+140)) = uint8(C)
		*(*int32)(unsafe.Add(a, uint32(e)+128)) = i
		k = 0
		*(*int64)(unsafe.Add(a, uint32(e)+100)) = k
		*(*int64)(unsafe.Add(a, uint32(e)+48)) = k
		*(*uint8)(unsafe.Add(a, uint32(e)+408)) = uint8(i)
		*(*int64)(unsafe.Add(a, uint32(e)+400)) = 4294967295
		*(*int32)(unsafe.Add(a, uint32(e)+392)) = i
		*(*uint8)(unsafe.Add(a, uint32(e)+368)) = uint8(i)
		as = 2
		*(*int32)(unsafe.Add(a, uint32(e)+364)) = as
		bH = 17
		*(*uint8)(unsafe.Add(a, uint32(e)+354)) = uint8(bH)
		*(*uint16)(unsafe.Add(a, uint32(e)+352)) = uint16(i)
		*(*int32)(unsafe.Add(a, uint32(e)+348)) = i
		*(*int32)(unsafe.Add(a, uint32(e)+344)) = 25879776
		*(*int64)(unsafe.Add(a, uint32(e)+328)) = k
		*(*int64)(unsafe.Add(a, uint32(e)+320)) = -4294967296
		*(*uint16)(unsafe.Add(a, uint32(e)+316)) = uint16(i)
		*(*uint16)(unsafe.Add(a, uint32(e)+256)) = uint16(as)
		*(*int32)(unsafe.Add(a, uint32(e)+252)) = ar
		*(*int32)(unsafe.Add(a, uint32(e)+248)) = 25886640
		*(*int32)(unsafe.Add(a, uint32(e)+240)) = i
		*(*int64)(unsafe.Add(a, uint32(e)+232)) = k
		*(*int32)(unsafe.Add(a, uint32(e)+228)) = 25887160
		*(*uint8)(unsafe.Add(a, uint32(e)+224)) = uint8(C)
		at = 25882712
		*(*int32)(unsafe.Add(a, uint32(e)+220)) = at
		*(*uint8)(unsafe.Add(a, uint32(e)+216)) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(e)+212)) = at
		*(*int64)(unsafe.Add(a, uint32(e)+204)) = k
		*(*int32)(unsafe.Add(a, uint32(e)+200)) = 25888440
		*(*int32)(unsafe.Add(a, uint32(e)+192)) = i
		bI = 65535
		*(*uint16)(unsafe.Add(a, uint32(e)+156)) = uint16(bI)
		*(*int32)(unsafe.Add(a, uint32(e)+360)) = e + 376
		*(*int64)(unsafe.Add(a, uint32(e)+456)) = k
		*(*int64)(unsafe.Add(a, uint32(e)+448)) = k
		*(*int64)(unsafe.Add(a, uint32(e)+440)) = k
		*(*int64)(unsafe.Add(a, uint32(e)+432)) = k
		*(*int64)(unsafe.Add(a, uint32(e)+424)) = k
		*(*int64)(unsafe.Add(a, uint32(e)+416)) = k
		m.StepsLeft = b - 1
		bJ = Fn9553(m, e, l0, C, l2)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+228)) = -2147483648
		*(*int32)(unsafe.Add(a, uint32(l0)+224)) = e
		*(*int32)(unsafe.Add(a, uint32(e))) = bJ
		au = e
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
z:
	ay = int32(*(*int16)(unsafe.Add(a, uint32(c)+156)))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	if ay <= bU {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+324)) = ay
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+324)) = az
	goto B
C:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if bZ == 1 {
		goto ag
	}
ah:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = P
	an = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = an
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = an
	goto b
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if aB != 25542640 {
		goto ai
	}
aj:
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+56)) = uint8(b0)
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
	goto aj
D:
	aF = D
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = aF - 1
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+b2))) = uint8(b3)
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = b4 - aE
	if aG < Q {
		aF = Q
		goto ak
	}
	aI = aG
	goto E
F:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	m.StepsLeft = b - 1
	ca = Fn9782(m, c+144, T, b9, s, E+S, l2)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	n = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if n == 0 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)+52))
	aN = 0
	if base.B2i32(U == aN)|base.B2i32(U == 25542640) == aN {
		goto al
	}
am:
	aO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if 0 < aO {
		goto an
	}
ao:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if cj == 0 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aT == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
p:
	if n == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
o:
	ck = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(q)+10)))
	*(*uint8)(unsafe.Add(a, uint32(t)+10)) = uint8(cl)
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(q)+8)))
	*(*uint16)(unsafe.Add(a, uint32(t)+8)) = uint16(cm)
	goto I
al:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto am
an:
	V = 0
	aP = aO
	aQ = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)+8))
	W = *(*int32)(unsafe.Add(a, uint32(ch+V)))
	aR = 0
	if base.B2i32(W == aR)|base.B2i32(W == 25542640) == aR {
		goto aq
	}
	X = aP
ar:
	aS = aQ + 1
	if aS < X {
		V = V + 4
		aP = X
		aQ = aS
		goto ap
	}
	goto ao
aq:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = ci
	goto ar
J:
	Y = *(*int32)(unsafe.Add(a, uint32(o)+52))
	aV = 0
	if base.B2i32(Y == aV)|base.B2i32(Y == 25542640) == aV {
		goto as
	}
at:
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if 0 < aW {
		goto au
	}
av:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if cr == 0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if a1 == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, a1)
	a = m.M
	b = m.StepsLeft
q:
	if o != 25542640 {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	goto K
as:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	Z = 0
	aX = aW
	aY = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(cp+Z)))
	aZ = 0
	if base.B2i32(aa == aZ)|base.B2i32(aa == 25542640) == aZ {
		goto az
	}
	ab = aX
aA:
	a0 = aY + 1
	if a0 < ab {
		Z = Z + 4
		aX = ab
		aY = a0
		goto ay
	}
	goto av
az:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ab = cq
	goto aA
aw:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto ax
U:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
W:
	bc = int32(*(*int16)(unsafe.Add(a, uint32(d)+156)))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	if bc <= cK {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+324)) = bc
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(l1)+324)) = bd
	goto Y
Z:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if cP == 1 {
		goto aB
	}
aC:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ad
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ao
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = ao
	goto d
aB:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if bf != 25542640 {
		goto aD
	}
aE:
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+56)) = uint8(cQ)
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
	goto aE
aa:
	bj = G
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = bj - 1
	cS = *(*int32)(unsafe.Add(a, uint32(g)+48))
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+cS))) = uint8(cT)
	cU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bk = cU - bi
	if bk < ae {
		bj = ae
		goto aF
	}
	bm = bk
	goto ab
ac:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+188))
	m.StepsLeft = b - 1
	c0 = Fn9782(m, d+144, ah, cZ, x, H+ag, l2)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	p = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if p == 0 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+52))
	bq = 0
	if base.B2i32(ai == bq)|base.B2i32(ai == 25542640) == bq {
		goto aG
	}
aH:
	br = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 0 < br {
		goto aI
	}
aJ:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if c9 == 0 {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bw == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
s:
	if p == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
r:
	da = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	db = int32(*(*uint8)(unsafe.Add(a, uint32(w)+10)))
	*(*uint8)(unsafe.Add(a, uint32(y)+10)) = uint8(db)
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(w)+8)))
	*(*uint16)(unsafe.Add(a, uint32(y)+8)) = uint16(dc)
	goto af
aG:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto aH
aI:
	aj = 0
	bs = br
	bt = 0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c7+aj)))
	bu = 0
	if base.B2i32(ak == bu)|base.B2i32(ak == 25542640) == bu {
		goto aL
	}
	al = bs
aM:
	bv = bt + 1
	if bv < al {
		aj = aj + 4
		bs = al
		bt = bv
		goto aK
	}
	goto aJ
aL:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	al = c8
	goto aM
M:
	by = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = by
	bz = am - by
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = bz
	J = bz
	goto m
N:
	bA = dg
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = I + 1
	J = bB
	goto m
Q:
	bC = dk
	goto R
S:
	bD = dn
	goto T
}
func Fn10363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, d, co, l, cp, cq, cr, aN, Z, cs, n, ct, cu, cv, cw int32
	var Q, aa, aO, cx, cy, cz, E, aP, cA, aQ, cB, cC, cD, h, i, aR int32
	var cE, aS, aT, cF, cG, cH, aU, aV, cI, cJ, cK, aW, aX, j, ab, e int32
	var ac, g, cL, aY, k, ad, F, aZ, cM, a0, cN, cO, ae, cP, cQ, cR int32
	var cS, cT, a1, a2, cU, cV, cW, cX, a3, cY, cZ, c0, G, af, a4, ag int32
	var a5, c1, c2, c3, c4, c5, c6, a6, o, ah, c7, c8, p, c9, da, db int32
	var R, ai, a7, dc, dd, de, H, a8, df, dg, a9, dh, ba, di, bb, aj int32
	var ak, bc, dj, bd, dk, be, dl, bf, dm, dn, bg, q, al, do, dp, r int32
	var dq, dr, ds, S, am, bh, dt, du, dv, I, bi, dw, dx, bj, dy, bk int32
	var dz, bl, an, ao, bm, dA, bn, dB, bo, dC, bp, dD, dE, bq, s, ap int32
	var dF, dG, t, dH, dI, dJ, T, aq, br, dK, dL, dM, J, bs, dN, dO int32
	var bt, dP, bu, dQ, bv, ar, as, bw, dR, bx, dS, by, dT, bz, dU, dV int32
	var bA, u, at, dW, dX, dY, v, dZ, d0, d1, U, au, bB, d2, d3, d4 int32
	var K, bC, d5, d6, bD, d7, bE, d8, bF, av, aw, bG, d9, bH, ea, bI int32
	var eb, bJ, ec, ed, bK, w, ax, ee, ef, x, eg, eh, ei, V, ay, bL int32
	var ej, ek, el, L, bM, em, en, bN, eo, bO, ep, bP, az, aA, bQ, eq int32
	var bR, er, bS, es, bT, et, eu, bU, y, aB, ev, ew, z, ex, ey, ez int32
	var W, aC, bV, eA, eB, eC, N, bW, eD, eE, bX, eF, bY, eG, bZ, aD int32
	var aE, b0, eH, b1, eI, b2, eJ, b3, eK, eL, b4, A, aF, eM, eN, B int32
	var eO, eP, eQ, X, aG, b5, eR, eS, eT, O, b6, eU, eV, b7, eW, b8 int32
	var eX, b9, aH, aI, ca, eY, cb, eZ, cc, e0, cd, e1, e2, ce, C, aJ int32
	var e3, e4, D, e5, e6, e7, Y, aK, cf, e8, e9, fa, P, cg, fb, fc int32
	var ch, fd, ci, fe, cj, aL, aM, ck, ff, cl, fg, cm, fh, cn, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cr, cu, cC, cD, cF, cI, cP, cS, da, dr, dI, d0, eh, ey, eP, e6
	f = m.G0
	b = f + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25899956
	d = l0 + 12
	co = m.G0
	l = co - 16
	m.G0 = l
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if cp&1 == 0 {
		goto V
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aN
	Z = l1 + 16
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = c - 1
	n = Fn8566(m, Z, cs, aN, l+12, l4)
	a = m.M
	c = m.StepsLeft
	if n == Z {
		goto W
	}
	cv = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	if n == 0 {
		goto X
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if -1 <= Q {
		goto Y
	}
Z:
	cz = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cz)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
u:
	m.G0 = l + 16
	cA = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+80)) = uint16(cA)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 25837860
	aQ = l0 + 76
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+148)))
	if cB&1 == 0 {
		goto aa
	}
	m.StepsLeft = c - 1
	cD = Fn8749(m, aQ, l1+16, 0, 3)
	a = m.M
	c = m.StepsLeft
ab:
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+596)) = uint16(h)
	i = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+592)) = i
	*(*uint16)(unsafe.Add(a, uint32(l0)+532)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = i
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = i
	*(*uint16)(unsafe.Add(a, uint32(l0)+404)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = i
	*(*uint16)(unsafe.Add(a, uint32(l0)+340)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = i
	*(*uint16)(unsafe.Add(a, uint32(l0)+276)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = i
	*(*uint16)(unsafe.Add(a, uint32(l0)+212)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = i
	*(*uint16)(unsafe.Add(a, uint32(l0)+148)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = i
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(base.B2i32(l3&8192 == aR))
	cE = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+660)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+656)) = i
	if cE <= aR {
		goto ac
	}
	aS = 1860
ad:
	aT = 0
	m.StepsLeft = c - 1
	cF = Fn8750(m, l0+656, l2+aS, aT)
	a = m.M
	c = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(l4)))
	cH = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+724)) = uint16(cH)
	*(*int32)(unsafe.Add(a, uint32(l0)+720)) = 25837860
	if cG <= aT {
		goto ae
	}
	aU = 1860
af:
	aV = 0
	m.StepsLeft = c - 1
	cI = Fn8750(m, l0+720, l2+aU, aV)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25543456
	m.StepsLeft = c - 1
	Fn8478(m, f+-60, l2+1932)
	a = m.M
	c = m.StepsLeft
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch cJ {
	case 0:
		j = 8637602
		goto j
	case 1:
		goto ag
	case 2:
		goto ah
	default:
	}
	m.StepsLeft = c - 1
	Fn10871(m, 8630079)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cq = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cq)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	m.StepsLeft = c - 1
	cr = Fn8750(m, d, l1+80, 0)
	a = m.M
	c = m.StepsLeft
	goto u
W:
	ct = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ct)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	m.StepsLeft = c - 1
	cu = Fn8749(m, d, Z, 0, 3)
	a = m.M
	c = m.StepsLeft
	goto u
X:
	cw = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cw)
	goto t
v:
	if E <= 1023 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	aP = 65512
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E + 1
	goto t
Y:
	if Q == -1 {
		goto ak
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(n+Q<<1))))
	if cy == 0 {
		E = Q
		goto v
	}
	goto Z
ak:
	aa = 0
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aO = aa + 2
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(aa+n))))
	if cx != 0 {
		aa = aO
		goto al
	}
	E = (aO - 2) >> 1
	goto v
ai:
	aP = E<<5 | 8
	goto aj
aa:
	m.StepsLeft = c - 1
	cC = Fn8750(m, aQ, l1+144, 0)
	a = m.M
	c = m.StepsLeft
	goto ab
ac:
	aS = 2360
	goto ad
ae:
	aU = 2168
	goto af
j:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = 40
	*(*uint16)(unsafe.Add(a, uint32(l0)+792)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(l0)+784)) = l0 + 793
	e = l0 + 784
	ac = m.G0
	g = ac + -64
	m.G0 = g
	cL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ab < cL {
		goto a
	}
	if j|0 != 0 {
		goto am
	}
	aY = 0
an:
	if aY == 0 {
		goto ao
	}
	m.StepsLeft = c - 1
	k = Fn1018(m, j)
	a = m.M
	c = m.StepsLeft
	if k <= 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+52))
	aZ = ad + F
	if aZ == j {
		goto ap
	}
	if base.B2i32(uint32(j) < uint32(ad))|base.B2i32(uint32(aZ) <= uint32(j)) != 0 {
		goto w
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k < cO-F {
		goto w
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ac + -47
	m.StepsLeft = c - 1
	cP = Fn8440(m, ac+-56, j, k, l4)
	a = m.M
	c = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+60))
	m.StepsLeft = c - 1
	cS = Fn8440(m, e, cQ, cR, l4)
	a = m.M
	c = m.StepsLeft
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if cT == ae {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a1 == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, a1)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = g - -64
	*(*int32)(unsafe.Add(a, uint32(b))) = 25543456
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if c0 != 2 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if G == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a4 = 0
	if base.B2i32(af == a4)|base.B2i32(af == 25542640) == a4 {
		goto aq
	}
ar:
	ag = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a5 = 0
	if base.B2i32(ag == a5)|base.B2i32(ag == 25542640) == a5 {
		goto as
	}
at:
	if G == 25542640 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, G)
	a = m.M
	c = m.StepsLeft
k:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(c1)
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c2
	c3 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+10)) = uint16(c3)
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if c4 != 0 {
		goto b
	}
	c5 = 0
	c6 = m.G0
	a6 = 16
	o = c6 - a6
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c5
	ah = l1 + a6
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c8 = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = c - 1
	p = Fn8567(m, ah, c7, c8, o+12, l4)
	a = m.M
	c = m.StepsLeft
	if p == ah {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	if p == 0 {
		goto av
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if -1 <= R {
		goto aw
	}
ax:
	de = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(de)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
x:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
ay:
	m.G0 = o + 16
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	if df&4 == 0 {
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	a9 = dg - 4
	dh = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = dh - 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	if ba != 0 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bb = di - 4
	if bb == 25542640 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, bb)
	a = m.M
	c = m.StepsLeft
l:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+148)) = uint16(aj)
	ak = base.I32_extend16_s(aj)
	if aj&2 != 0 {
		goto az
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+156)) = fj
	if 0 <= ak {
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = dm
c:
	dn = m.G0
	bg = 16
	q = dn - bg
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	al = l1 + bg
	do = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dp = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = c - 1
	r = Fn8567(m, al, do, dp, q+12, l4)
	a = m.M
	c = m.StepsLeft
	if r == al {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	if r == 0 {
		goto aB
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if -1 <= S {
		goto aC
	}
aD:
	dv = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dv)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
y:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
aE:
	m.G0 = q + 16
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+212)))
	if dw&4 == 0 {
		goto m
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	bj = dx - 4
	dy = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = dy - 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	if bk != 0 {
		goto m
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	bl = dz - 4
	if bl == 25542640 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, bl)
	a = m.M
	c = m.StepsLeft
m:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+212)) = uint16(an)
	ao = base.I32_extend16_s(an)
	if an&2 != 0 {
		goto aF
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+220)) = fk
	if 0 <= ao {
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = dD
d:
	dE = m.G0
	bq = 16
	s = dE - bq
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	ap = l1 + bq
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dG = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = c - 1
	t = Fn8567(m, ap, dF, dG, s+12, l4)
	a = m.M
	c = m.StepsLeft
	if t == ap {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	if t == 0 {
		goto aH
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 <= T {
		goto aI
	}
aJ:
	dM = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dM)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
z:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = t
aK:
	m.G0 = s + 16
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if dN&4 == 0 {
		goto n
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	bt = dO - 4
	dP = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = dP - 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	if bu != 0 {
		goto n
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	bv = dQ - 4
	if bv == 25542640 {
		goto n
	}
	m.StepsLeft = c - 1
	Fn1062(m, bv)
	a = m.M
	c = m.StepsLeft
n:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+276)) = uint16(ar)
	as = base.I32_extend16_s(ar)
	if ar&2 != 0 {
		goto aL
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+284)) = fl
	if 0 <= as {
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = dU
e:
	dV = m.G0
	bA = 16
	u = dV - bA
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	at = l1 + bA
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dX = 12
	dY = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = c - 1
	v = Fn8567(m, at, dW, dY, u+dX, l4)
	a = m.M
	c = m.StepsLeft
	if v == at {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	if v == 0 {
		goto aN
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if -1 <= U {
		goto aO
	}
aP:
	d4 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(d4)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
A:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = v
aQ:
	m.G0 = u + 16
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+340)))
	if d5&4 == 0 {
		goto o
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	bD = d6 - 4
	d7 = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = d7 - 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	if bE != 0 {
		goto o
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	bF = d8 - 4
	if bF == 25542640 {
		goto o
	}
	m.StepsLeft = c - 1
	Fn1062(m, bF)
	a = m.M
	c = m.StepsLeft
o:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+340)) = uint16(av)
	aw = base.I32_extend16_s(av)
	if av&2 != 0 {
		goto aR
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+348)) = fm
	if 0 <= aw {
		goto f
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = ec
f:
	ed = m.G0
	bK = 16
	w = ed - bK
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	ax = l1 + bK
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ef = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = c - 1
	x = Fn8567(m, ax, ee, ef, w+12, l4)
	a = m.M
	c = m.StepsLeft
	if x == ax {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	if x == 0 {
		goto aT
	}
	V = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if -1 <= V {
		goto aU
	}
aV:
	el = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(el)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
B:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
aW:
	m.G0 = w + 16
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+404)))
	if em&4 == 0 {
		goto p
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	bN = en - 4
	eo = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = eo - 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	if bO != 0 {
		goto p
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	bP = ep - 4
	if bP == 25542640 {
		goto p
	}
	m.StepsLeft = c - 1
	Fn1062(m, bP)
	a = m.M
	c = m.StepsLeft
p:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+404)) = uint16(az)
	aA = base.I32_extend16_s(az)
	if az&2 != 0 {
		goto aX
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+412)) = fn
	if 0 <= aA {
		goto g
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+408)) = et
g:
	eu = m.G0
	bU = 16
	y = eu - bU
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	aB = l1 + bU
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ew = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = c - 1
	z = Fn8567(m, aB, ev, ew, y+12, l4)
	a = m.M
	c = m.StepsLeft
	if z == aB {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	if z == 0 {
		goto aZ
	}
	W = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if -1 <= W {
		goto a0
	}
a1:
	eC = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(eC)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
C:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = z
a2:
	m.G0 = y + 16
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+468)))
	if eD&4 == 0 {
		goto q
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	bX = eE - 4
	eF = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = eF - 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	if bY != 0 {
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	bZ = eG - 4
	if bZ == 25542640 {
		goto q
	}
	m.StepsLeft = c - 1
	Fn1062(m, bZ)
	a = m.M
	c = m.StepsLeft
q:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(aD)
	aE = base.I32_extend16_s(aD)
	if aD&2 != 0 {
		goto a3
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+476)) = fo
	if 0 <= aE {
		goto h
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = eK
h:
	eL = m.G0
	b4 = 16
	A = eL - b4
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	aF = l1 + b4
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	eN = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = c - 1
	B = Fn8567(m, aF, eM, eN, A+12, l4)
	a = m.M
	c = m.StepsLeft
	if B == aF {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	if B == 0 {
		goto a5
	}
	X = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if -1 <= X {
		goto a6
	}
a7:
	eT = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(eT)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
D:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = B
a8:
	m.G0 = A + 16
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+532)))
	if eU&4 == 0 {
		goto r
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	b7 = eV - 4
	eW = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = eW - 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	if b8 != 0 {
		goto r
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	b9 = eX - 4
	if b9 == 25542640 {
		goto r
	}
	m.StepsLeft = c - 1
	Fn1062(m, b9)
	a = m.M
	c = m.StepsLeft
r:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+532)) = uint16(aH)
	aI = base.I32_extend16_s(aH)
	if aH&2 != 0 {
		goto a9
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+540)) = fp
	if 0 <= aI {
		goto i
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = e1
i:
	e2 = m.G0
	ce = 16
	C = e2 - ce
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 0
	aJ = l1 + ce
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	e4 = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = c - 1
	D = Fn8567(m, aJ, e3, e4, C+12, l4)
	a = m.M
	c = m.StepsLeft
	if D == aJ {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	if D == 0 {
		goto bb
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if -1 <= Y {
		goto bc
	}
bd:
	fa = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(fa)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
E:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = D
be:
	m.G0 = C + 16
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+596)))
	if fb&4 == 0 {
		goto s
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	ch = fc - 4
	fd = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = fd - 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	if ci != 0 {
		goto s
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	cj = fe - 4
	if cj == 25542640 {
		goto s
	}
	m.StepsLeft = c - 1
	Fn1062(m, cj)
	a = m.M
	c = m.StepsLeft
s:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+596)) = uint16(aL)
	aM = base.I32_extend16_s(aL)
	if aL&2 != 0 {
		goto bf
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+604)) = fq
	if 0 <= aM {
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = fi
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return l0
ag:
	j = f + -45
	goto j
ah:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if aW != 0 {
		goto bg
	}
	aX = 8637602
bh:
	j = aX
	goto j
bg:
	aX = aW
	goto bh
am:
	aY = 1
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
ap:
	cM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(cM-F <= k) {
		a0 = k + F
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = a0
		cN = 0
		*(*uint8)(unsafe.Add(a, uint32(a0+ad))) = uint8(cN)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	goto a
w:
	a2 = 0
	m.StepsLeft = c - 1
	cU = Fn8438(m, e, k+F+1, a2, l4)
	a = m.M
	c = m.StepsLeft
	if cU == a2 {
		goto a
	}
	if k != 0 {
		goto bi
	}
bj:
	cX = *(*int32)(unsafe.Add(a, uint32(e)+52))
	a3 = cX + k
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = a3
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(cY+a3))) = uint8(cZ)
	goto a
bi:
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, cV+cW, j, k)
	goto bj
aq:
	m.StepsLeft = c - 1
	Fn1062(m, af)
	a = m.M
	c = m.StepsLeft
	goto ar
as:
	m.StepsLeft = c - 1
	Fn1062(m, ag)
	a = m.M
	c = m.StepsLeft
	goto at
au:
	c9 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(c9)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	m.StepsLeft = c - 1
	da = Fn8749(m, b, ah, 0, 3)
	a = m.M
	c = m.StepsLeft
	goto ay
av:
	db = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(db)
	goto x
F:
	if H <= 1023 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	a8 = 65512
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 1
	goto x
aw:
	if R == -1 {
		goto bm
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(p+R<<1))))
	if dd == 0 {
		H = R
		goto F
	}
	goto ax
bm:
	ai = 0
bn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a7 = ai + 2
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(ai+p))))
	if dc != 0 {
		ai = a7
		goto bn
	}
	H = (a7 - 2) >> 1
	goto F
bk:
	a8 = H<<5 | 8
	goto bl
az:
	if l0+144 == b {
		goto G
	}
	bc = ak >> 5 << 1
	if bc == 0 {
		goto G
	}
	base.MemoryCopy(m, l0+150, f+-58, bc)
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	if ak&4 == 0 {
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bd = dj - 4
	dk = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = dk - 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	if be != 0 {
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bf = dl - 4
	if bf == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, bf)
	a = m.M
	c = m.StepsLeft
	goto c
aA:
	dq = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dq)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	m.StepsLeft = c - 1
	dr = Fn8749(m, b, al, 0, 3)
	a = m.M
	c = m.StepsLeft
	goto aE
aB:
	ds = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ds)
	goto y
H:
	if I <= 1023 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	bi = 65512
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 1
	goto y
aC:
	if S == -1 {
		goto bq
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(r+S<<1))))
	if du == 0 {
		I = S
		goto H
	}
	goto aD
bq:
	am = 0
br:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bh = am + 2
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(am+r))))
	if dt != 0 {
		am = bh
		goto br
	}
	I = (bh - 2) >> 1
	goto H
bo:
	bi = I<<5 | 8
	goto bp
aF:
	if l0+208 == b {
		goto I
	}
	bm = ao >> 5 << 1
	if bm == 0 {
		goto I
	}
	base.MemoryCopy(m, l0+214, f+-58, bm)
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	if ao&4 == 0 {
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bn = dA - 4
	dB = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = dB - 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	if bo != 0 {
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bp = dC - 4
	if bp == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, bp)
	a = m.M
	c = m.StepsLeft
	goto d
aG:
	dH = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dH)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	m.StepsLeft = c - 1
	dI = Fn8749(m, b, ap, 0, 3)
	a = m.M
	c = m.StepsLeft
	goto aK
aH:
	dJ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dJ)
	goto z
J:
	if J <= 1023 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	bs = 65512
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 1
	goto z
aI:
	if T == -1 {
		goto bu
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(t+T<<1))))
	if dL == 0 {
		J = T
		goto J
	}
	goto aJ
bu:
	aq = 0
bv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	br = aq + 2
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(aq+t))))
	if dK != 0 {
		aq = br
		goto bv
	}
	J = (br - 2) >> 1
	goto J
bs:
	bs = J<<5 | 8
	goto bt
aL:
	if l0+272 == b {
		goto K
	}
	bw = as >> 5 << 1
	if bw == 0 {
		goto K
	}
	base.MemoryCopy(m, l0+278, f+-58, bw)
K:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	if as&4 == 0 {
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bx = dR - 4
	dS = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dS - 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	if by != 0 {
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bz = dT - 4
	if bz == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, bz)
	a = m.M
	c = m.StepsLeft
	goto e
aM:
	dZ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dZ)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	m.StepsLeft = c - 1
	d0 = Fn8749(m, b, at, 0, 3)
	a = m.M
	c = m.StepsLeft
	goto aQ
aN:
	d1 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(d1)
	goto A
L:
	if K <= 1023 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	bC = 65512
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 1
	goto A
aO:
	if U == -1 {
		goto by
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(v+U<<1))))
	if d3 == 0 {
		K = U
		goto L
	}
	goto aP
by:
	au = 0
bz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bB = au + 2
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(au+v))))
	if d2 != 0 {
		au = bB
		goto bz
	}
	K = (bB - 2) >> 1
	goto L
bw:
	bC = K<<5 | 8
	goto bx
aR:
	if l0+336 == b {
		goto M
	}
	bG = aw >> 5 << 1
	if bG == 0 {
		goto M
	}
	base.MemoryCopy(m, l0+342, f+-58, bG)
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	if aw&4 == 0 {
		goto f
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bH = d9 - 4
	ea = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = ea - 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	if bI != 0 {
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bJ = eb - 4
	if bJ == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, bJ)
	a = m.M
	c = m.StepsLeft
	goto f
aS:
	eg = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(eg)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	m.StepsLeft = c - 1
	eh = Fn8749(m, b, ax, 0, 3)
	a = m.M
	c = m.StepsLeft
	goto aW
aT:
	ei = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ei)
	goto B
N:
	if L <= 1023 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	bM = 65512
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bM)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 1
	goto B
aU:
	if V == -1 {
		goto bC
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(x+V<<1))))
	if ek == 0 {
		L = V
		goto N
	}
	goto aV
bC:
	ay = 0
bD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bL = ay + 2
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(ay+x))))
	if ej != 0 {
		ay = bL
		goto bD
	}
	L = (bL - 2) >> 1
	goto N
bA:
	bM = L<<5 | 8
	goto bB
aX:
	if l0+400 == b {
		goto O
	}
	bQ = aA >> 5 << 1
	if bQ == 0 {
		goto O
	}
	base.MemoryCopy(m, l0+406, f+-58, bQ)
O:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	if aA&4 == 0 {
		goto g
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bR = eq - 4
	er = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = er - 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	if bS != 0 {
		goto g
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bT = es - 4
	if bT == 25542640 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, bT)
	a = m.M
	c = m.StepsLeft
	goto g
aY:
	ex = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ex)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	m.StepsLeft = c - 1
	ey = Fn8749(m, b, aB, 0, 3)
	a = m.M
	c = m.StepsLeft
	goto a2
aZ:
	ez = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ez)
	goto C
P:
	if N <= 1023 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	bW = 65512
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bW)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 1
	goto C
a0:
	if W == -1 {
		goto bG
	}
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(z+W<<1))))
	if eB == 0 {
		N = W
		goto P
	}
	goto a1
bG:
	aC = 0
bH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bV = aC + 2
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(aC+z))))
	if eA != 0 {
		aC = bV
		goto bH
	}
	N = (bV - 2) >> 1
	goto P
bE:
	bW = N<<5 | 8
	goto bF
a3:
	if l0+464 == b {
		goto Q
	}
	b0 = aE >> 5 << 1
	if b0 == 0 {
		goto Q
	}
	base.MemoryCopy(m, l0+470, f+-58, b0)
Q:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	if aE&4 == 0 {
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b1 = eH - 4
	eI = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = eI - 1
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
	if b2 != 0 {
		goto h
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b3 = eJ - 4
	if b3 == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, b3)
	a = m.M
	c = m.StepsLeft
	goto h
a4:
	eO = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(eO)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	m.StepsLeft = c - 1
	eP = Fn8749(m, b, aF, 0, 3)
	a = m.M
	c = m.StepsLeft
	goto a8
a5:
	eQ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(eQ)
	goto D
R:
	if O <= 1023 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	b6 = 65512
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 1
	goto D
a6:
	if X == -1 {
		goto bK
	}
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(B+X<<1))))
	if eS == 0 {
		O = X
		goto R
	}
	goto a7
bK:
	aG = 0
bL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b5 = aG + 2
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(aG+B))))
	if eR != 0 {
		aG = b5
		goto bL
	}
	O = (b5 - 2) >> 1
	goto R
bI:
	b6 = O<<5 | 8
	goto bJ
a9:
	if l0+528 == b {
		goto S
	}
	ca = aI >> 5 << 1
	if ca == 0 {
		goto S
	}
	base.MemoryCopy(m, l0+534, f+-58, ca)
S:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	if aI&4 == 0 {
		goto i
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cb = eY - 4
	eZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = eZ - 1
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	if cc != 0 {
		goto i
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cd = e0 - 4
	if cd == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, cd)
	a = m.M
	c = m.StepsLeft
	goto i
ba:
	e5 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(e5)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	m.StepsLeft = c - 1
	e6 = Fn8749(m, b, aJ, 0, 3)
	a = m.M
	c = m.StepsLeft
	goto be
bb:
	e7 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(e7)
	goto E
T:
	if P <= 1023 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	cg = 65512
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cg)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 1
	goto E
bc:
	if Y == -1 {
		goto bO
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(D+Y<<1))))
	if e9 == 0 {
		P = Y
		goto T
	}
	goto bd
bO:
	aK = 0
bP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cf = aK + 2
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(aK+D))))
	if e8 != 0 {
		aK = cf
		goto bP
	}
	P = (cf - 2) >> 1
	goto T
bM:
	cg = P<<5 | 8
	goto bN
bf:
	if l0+592 == b {
		goto U
	}
	ck = aM >> 5 << 1
	if ck == 0 {
		goto U
	}
	base.MemoryCopy(m, l0+598, f+-58, ck)
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	if aM&4 == 0 {
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cl = ff - 4
	fg = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = fg - 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	if cm != 0 {
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cn = fh - 4
	if cn == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, cn)
	a = m.M
	c = m.StepsLeft
	goto b
}
func Fn10864(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var aa, c, aC, aD, ab, aE, w, z, aF, cF, cG, aG, cH, cI, A, aH int32
	var aI, aJ, aK, aL, q, aM, aN, B, aO, cJ, C, aP, aQ, cK, cL, cM int32
	var cN, ac, aR, D, ad, E, r, i, ae, aS, aT, j, F, aU, aV, aW int32
	var G, aX, aY, aZ, a0, cO, cP, k, a1, af, a2, cQ, cR, a3, a4, H int32
	var a5, cS, a6, cT, d, g, e, I, h, a7, a8, ag, J, a9, K, l int32
	var ba, bb, bc, L, bd, be, bf, bg, cU, cV, n, bh, ah, bi, cW, cX int32
	var bj, bk, N, s, cY, bl, bm, ai, cZ, bn, bo, bp, c0, bq, c1, c2 int32
	var br, bs, bt, bu, bv, c3, bw, O, o, bx, by, bz, P, bA, bB, bC int32
	var bD, c4, c5, p, bE, aj, bF, c6, c7, bG, bH, Q, bI, bJ, c8, bK int32
	var ak, c9, bL, R, t, bM, da, bN, S, db, dc, dd, al, am, an, bO int32
	var bP, T, bQ, bR, ao, de, ap, df, U, bS, bT, dg, dh, di, aq, dj int32
	var bU, dk, dl, ar, bV, bW, bX, as, at, V, bY, W, bZ, dm, dn, do int32
	var dp, dq, au, u, b0, av, b1, aw, b2, ax, b3, ay, b4, dr, ds, b5 int32
	var b6, b7, dt, du, f, b8, b9, dv, ca, dw, cb, dx, cc, dy, cd, dz int32
	var ce, dA, cf, dB, cg, dC, ch, dD, ci, dE, cj, dF, ck, dG, cl, dH int32
	var dI, X, cm, x, cn, co, az, dJ, cp, cq, cr, v, cs, y, aA, ct int32
	var cu, cv, cw, cx, cy, cz, aB, cA, cB, Y, cC, cD, cE int32
	var Z int64
	_ = cJ
	aa = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	ab = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))) = 2461016260608
	aE = -1
	if aa < ab {
		goto l
	}
	aJ = aa
	aK = aE
m:
	aL = aJ
	q = aK
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 1
	aN = aL + aM
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))) = aN
	B = 2
	aO = q + aM
	cJ = base.B2i32(q < B)
	if q < B {
		goto o
	}
	C = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+aN<<(uint(B)%32)))) = C
	aP = C << 2
	aQ = 1
	*(*uint16)(unsafe.Add(a, uint32(c+aP))) = uint16(aQ)
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(C+(l0+5208)))) = uint8(cK)
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[82]))) = cL - aQ
	if aD != 0 {
		goto q
	}
r:
	if q < B {
		goto s
	}
	ac = q
t:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	if aR < 2 {
		aL = aR
		q = ac
		goto n
	}
	D = ac
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = D
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	if 2 <= ad {
		goto v
	}
	a6 = ad
w:
	cT = m.G0
	d = cT - 32
	g = l0 + 5208
	e = l0 + 2908
	I = a6
	h = ab
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 1
	a8 = I - a7
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))) = a8
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	J = *(*int32)(unsafe.Add(a, uint32(e+I<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = J
	if I < 3 {
		N = a7
		goto a
	}
	a9 = 2
	K = 1
	l = a9
	ba = a8
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+J<<(uint(a9)%32)))))
	if ba <= l {
		n = l
		goto b
	}
	bc = l | 1
	L = 2
	bd = *(*int32)(unsafe.Add(a, uint32(e+bc<<(uint(L)%32))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+bd<<(uint(L)%32)))))
	bf = *(*int32)(unsafe.Add(a, uint32(e+l<<(uint(L)%32))))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+bf<<(uint(L)%32)))))
	if uint32(bg) <= uint32(be) {
		goto z
	}
A:
	n = bc
b:
	bh = 2
	ah = *(*int32)(unsafe.Add(a, uint32(e+n<<(uint(bh)%32))))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c+ah<<(uint(bh)%32)))))
	if uint32(bb) < uint32(bi) {
		goto B
	}
	if bi != bb {
		goto h
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g+J))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ah+g))))
	if uint32(cX) < uint32(cW) {
		goto h
	}
	N = K
a:
	s = 2
	*(*int32)(unsafe.Add(a, uint32(e+N<<(uint(s)%32)))) = J
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83])))
	bl = 1
	bm = cY - bl
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83]))) = bm
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(e+bm<<(uint(s)%32)))) = ag
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83])))
	bn = cZ - bl
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83]))) = bn
	*(*int32)(unsafe.Add(a, uint32(e+bn<<(uint(s)%32)))) = ai
	bo = c + h<<(uint(s)%32)
	bp = c + ai<<(uint(s)%32)
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	bq = c + ag<<(uint(s)%32)
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	c2 = c0 + c1
	*(*uint16)(unsafe.Add(a, uint32(bo))) = uint16(c2)
	br = h + g
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(g+ag))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ai+g))))
	if uint32(bt) < uint32(bs) {
		goto C
	}
	bu = bt
D:
	bv = 1
	c3 = bu + bv
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(c3)
	*(*uint16)(unsafe.Add(a, uint32(bp)+2)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(bq)+2)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = h
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	if bw < 2 {
		Q = bv
		goto c
	}
	O = 1
	o = 2
	bx = bw
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	if bx <= o {
		p = o
		goto d
	}
	bz = o | 1
	P = 2
	bA = *(*int32)(unsafe.Add(a, uint32(e+bz<<(uint(P)%32))))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+bA<<(uint(P)%32)))))
	bC = *(*int32)(unsafe.Add(a, uint32(e+o<<(uint(P)%32))))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+bC<<(uint(P)%32)))))
	if uint32(bD) <= uint32(bB) {
		goto F
	}
G:
	p = bz
d:
	bE = 2
	aj = *(*int32)(unsafe.Add(a, uint32(e+p<<(uint(bE)%32))))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+aj<<(uint(bE)%32)))))
	if uint32(by) < uint32(bF) {
		goto H
	}
	if bF != by {
		goto i
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+g))))
	if uint32(c7) < uint32(c6) {
		goto i
	}
	Q = O
c:
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(e+Q<<2))) = h
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	if bI < bJ {
		I = bJ
		h = h + bI
		goto x
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83])))
	bK = c8 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83]))) = bK
	ak = 2
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(e+bK<<(uint(ak)%32)))) = c9
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(R)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(R)+8))
	da = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = Z
	db = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83])))
	dc = *(*int32)(unsafe.Add(a, uint32(e+db<<(uint(ak)%32))))
	dd = 0
	*(*uint16)(unsafe.Add(a, uint32(S+dc<<(uint(ak)%32))+2)) = uint16(dd)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83])))
	if 571 < al {
		goto e
	}
	am = l0 + 2876
	an = al<<2 + l0 + 2912
	bO = 0
	bP = al - 572
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(an)))
	bQ = 2
	bR = T << (uint(bQ) % 32)
	ao = S + bR
	de = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+2)))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(S+de<<(uint(bQ)%32))+2)))
	df = base.B2i32(t <= ap)
	if t <= ap {
		goto J
	}
	U = ap + 1
K:
	*(*uint16)(unsafe.Add(a, uint32(ao)+2)) = uint16(U)
	if bL < T {
		goto j
	}
	bS = 1
	bT = am + U<<(uint(bS)%32)
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	dh = dg + bS
	*(*uint16)(unsafe.Add(a, uint32(bT))) = uint16(dh)
	if bM <= T {
		goto L
	}
	aq = 0
M:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[82])))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[82]))) = dj + bU*(aq+U)
	if bN == 0 {
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[84])))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(bN+bR)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[84]))) = dk + (aq+dl)*bU
j:
	ar = bO + df
	bV = bP + 1
	if bV != 0 {
		an = an + 4
		bO = ar
		bP = bV
		goto I
	}
	if ar == 0 {
		goto e
	}
	bW = t << 1
	bX = am + bW
	as = ar
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = l0 + bW + 2878
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = at - 2
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(at-4))))
	if bY == 0 {
		at = V
		goto O
	}
	W = 2
	bZ = 1
	dm = bY - bZ
	*(*uint16)(unsafe.Add(a, uint32(V-W))) = uint16(dm)
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	do = dn + W
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(do)
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	dq = dp - bZ
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(dq)
	if W < as {
		as = as - W
		goto N
	}
	if t == 0 {
		goto e
	}
	au = 573
	u = t
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(am+u<<1))))
	if b0 != 0 {
		goto Q
	}
	b6 = au
R:
	b7 = u - 1
	if b7 != 0 {
		au = b6
		u = b7
		goto P
	}
e:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	f = 1
	b8 = du << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(b8)
	b9 = (dt + b8) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(b9)
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	ca = (b9 + dv) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(ca)
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	cb = (ca + dw) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(cb)
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	cc = (cb + dx) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(cc)
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	cd = (cc + dy) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(cd)
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	ce = (cd + dz) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(ce)
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	cf = (ce + dA) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cf)
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	cg = (cf + dB) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(cg)
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	ch = (cg + dC) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(ch)
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	ci = (dD + ch) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+22)) = uint16(ci)
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	cj = (dE + ci) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(cj)
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	ck = (cj + dF) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+26)) = uint16(ck)
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	cl = (ck + dG) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(cl)
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	dI = (cl + dH) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(dI)
	if 0 <= D {
		goto S
	}
T:
	m.StepsLeft = b
	return
l:
	w = aa
	z = c
	aF = aE
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if cF != 0 {
		goto V
	}
	cI = 0
	*(*uint16)(unsafe.Add(a, uint32(z+2))) = uint16(cI)
	A = aF
W:
	aH = w + 1
	if ab != aH {
		w = aH
		z = z + 4
		aF = A
		goto U
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	if 1 < aI {
		D = A
		goto u
	}
	aJ = aI
	aK = A
	goto m
V:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	aG = cG + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))) = aG
	*(*int32)(unsafe.Add(a, uint32(l0+2908+aG<<2))) = w
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(w+(l0+5208)))) = uint8(cH)
	A = w
	goto W
o:
	C = aO
	goto p
q:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[84])))
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(aD+aP)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[84]))) = cM - cN
	goto r
s:
	ac = aO
	goto t
v:
	E = l0 + 5208
	r = l0 + 2908
	i = int32(uint32(ad) >> 1)
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r+i<<2)))
	aS = i << 1
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	if aT < aS {
		H = i
		goto f
	}
	j = aS
	F = i
	aU = aT
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+ae<<2))))
	if aU <= j {
		k = j
		goto g
	}
	aW = j | 1
	G = 2
	aX = *(*int32)(unsafe.Add(a, uint32(r+aW<<(uint(G)%32))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+aX<<(uint(G)%32)))))
	aZ = *(*int32)(unsafe.Add(a, uint32(r+j<<(uint(G)%32))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+aZ<<(uint(G)%32)))))
	if uint32(a0) <= uint32(aY) {
		goto Z
	}
aa:
	k = aW
g:
	a1 = 2
	af = *(*int32)(unsafe.Add(a, uint32(r+k<<(uint(a1)%32))))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+af<<(uint(a1)%32)))))
	if uint32(aV) < uint32(a2) {
		goto ab
	}
	if a2 != aV {
		goto k
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(E+ae))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(af+E))))
	if uint32(cR) < uint32(cQ) {
		goto k
	}
	H = F
f:
	*(*int32)(unsafe.Add(a, uint32(r+H<<2))) = ae
	a5 = 1
	if a5 < i {
		i = i - a5
		goto X
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	a6 = cS
	goto w
ac:
	H = k
	goto f
Z:
	if aY != a0 {
		k = j
		goto g
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aX+E))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(E+aZ))))
	if uint32(cP) < uint32(cO) {
		k = j
		goto g
	}
	goto aa
ab:
	H = F
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(r+F<<2))) = af
	a3 = k << 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	if a3 <= a4 {
		j = a3
		F = k
		aU = a4
		goto Y
	}
	goto ac
ad:
	N = n
	goto a
z:
	if be != bg {
		n = l
		goto b
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bd+g))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(g+bf))))
	if uint32(cV) < uint32(cU) {
		n = l
		goto b
	}
	goto A
B:
	N = K
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(e+K<<2))) = ah
	bj = n << 1
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	if bj <= bk {
		K = n
		l = bj
		ba = bk
		goto y
	}
	goto ad
C:
	bu = bs
	goto D
ae:
	Q = p
	goto c
F:
	if bB != bD {
		p = o
		goto d
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bA+g))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(g+bC))))
	if uint32(c5) < uint32(c4) {
		p = o
		goto d
	}
	goto G
H:
	Q = O
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(e+O<<2))) = aj
	bG = p << 1
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	if bG <= bH {
		O = p
		o = bG
		bx = bH
		goto E
	}
	goto ae
J:
	U = t
	goto K
L:
	di = *(*int32)(unsafe.Add(a, uint32(da+(T-bM)<<2)))
	aq = di
	goto M
Q:
	av = au
	b1 = b0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = l0 + 2904 + av<<2
	b2 = av
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = b2 - 1
	b3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bL < b3 {
		aw = aw - 4
		b2 = ax
		goto ag
	}
	ay = S + b3<<2
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+2)))
	if b4 != u {
		goto ah
	}
ai:
	b5 = b1 - 1
	if b5 != 0 {
		av = ax
		b1 = b5
		goto af
	}
	b6 = ax
	goto R
ah:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[82])))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[82]))) = dr + ds*(u-b4)
	*(*uint16)(unsafe.Add(a, uint32(ay)+2)) = uint16(u)
	goto ai
S:
	X = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = c + X<<2
	x = int32(*(*uint16)(unsafe.Add(a, uint32(cm)+2)))
	if x != 0 {
		goto ak
	}
al:
	if X != D {
		X = X + 1
		goto aj
	}
	goto T
ak:
	cn = 1
	co = d + x<<(uint(cn)%32)
	az = int32(*(*uint16)(unsafe.Add(a, uint32(co))))
	dJ = az + cn
	*(*uint16)(unsafe.Add(a, uint32(co))) = uint16(dJ)
	cp = x & 3
	cq = 0
	if 4 <= uint32(x) {
		goto am
	}
	cy = az
	cz = cq
an:
	aB = cy
	cA = cz
	cB = cp
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 1
	cC = cA | aB&Y
	cD = cB - Y
	if cD != 0 {
		aB = int32(uint32(aB) >> (uint(Y) % 32))
		cA = cC << (uint(Y) % 32)
		cB = cD
		goto ao
	}
	cE = cC
ap:
	*(*uint16)(unsafe.Add(a, uint32(cm))) = uint16(cE)
	goto al
am:
	cr = x & 65532
	v = az
	cs = cq
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	aA = 2
	ct = int32(uint32(v)>>3)&y | (int32(uint32(v)>>(uint(aA)%32))&y|(v&aA|(cs|v&y)<<(uint(aA)%32)))<<(uint(y)%32)
	cu = ct << (uint(y) % 32)
	cv = 4
	cw = int32(uint32(v) >> (uint(cv) % 32))
	cx = cr - cv
	if cx != 0 {
		cr = cx
		v = cw
		cs = cu
		goto aq
	}
	if cp == 0 {
		cE = ct
		goto ap
	}
	cy = cw
	cz = cu
	goto an
}
